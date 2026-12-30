//go:build !arm64 && !amd64

package p55

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p54"
	"unsafe"
)

func Fn214(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, x, y, z, d, h, A, j, k, B, C, p, D, i, l int32
	var n, E, F, e, G, q, H, f, T, g, r, I, J, U, K, s int32
	var L, t, V, W, X, Y, Z, aa, u, o, N, v, O, ab, ac, ad int32
	var w, ae, c, P, Q, af int32
	var ag, R int64
	S = m.G0
	b = S - 16
	m.G0 = b
	x = l2 & 1
	if x == 0 {
		goto g
	}
	e = int32(uint32(l2) >> 1)
b:
	if e != 0 {
		goto h
	}
	q = 1
i:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if x == H {
		goto c
	}
	f = int32(uint32(l2) >> 1)
	if uint32(f) <= uint32(e) {
		goto j
	}
	T = m.G0
	g = T - 16
	m.G0 = g
	r = f + 0
	if uint32(f) <= uint32(r) {
		goto k
	}
	I = 0
	Fn257(m, I, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = m.G1
	ae = m.G0
	c = ae - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 86
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 474384
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w + 521524
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 15
	P = m.G2
	R = 32
	Q = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(P+28)<<(uint(R)%64) | base.I64_extend_i32_u(c+Q)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(P+Q)<<(uint(R)%64) | base.I64_extend_i32_u(c)
	af = m.G1
	Fn217(m, af+3518, c+16, w+521540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = b + 16
	return
c:
	ab = m.G1
	ac = Fn306(m, b, ab+521556, l1, l2)
	a = m.M
	if ac != 0 {
		goto l
	}
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	goto c
n:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	O = m.G1
	Fn217(m, O+202154, 35, O+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y == 0 {
		goto m
	}
	z = 0
	d = y
	h = z
	A = l1
	j = z
p:
	k = A + 1
	if -1 < base.I32_extend8_s(d) {
		goto q
	}
	if d&255 != 128 {
		goto r
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	i = h + B
	l = k + B + 2
	n = j
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if E != 0 {
		d = E
		h = i
		A = l
		j = n
		goto p
	}
	if n&base.B2i32(uint32(i) < 16) != 0 {
		e = 0
		goto b
	}
	F = i << 1
	if F <= -1 {
		goto o
	}
	e = F
	goto b
q:
	D = d & 255
	i = h + D
	l = k + D
	n = j
	goto e
r:
	C = base.I32_rotr(d&3, int32(8))
	p = 2
	i = h
	l = k + int32(uint32(C<<5&1073741824|C<<7)>>29) + int32(uint32(d)>>1)&p + int32(uint32(d)>>(uint(p)%32))&p
	n = base.B2i32(h == 0) | j
	goto e
h:
	G = m.Env.Malloc(m, e)
	a = m.M
	if G == 0 {
		goto n
	}
	q = G
	goto i
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v + f
	goto d
f:
	if f == 0 {
		v = o
		goto a
	}
	base.MemoryCopy(m, N+o, l1, f)
	v = o
	goto a
j:
	u = 0
	if f == u {
		v = u
		goto a
	}
	o = u
	N = q
	goto f
s:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = aa
	N = Z
	goto f
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = J << 1
	if uint32(r) < uint32(K) {
		goto t
	}
	s = r
u:
	L = 8
	if uint32(L) < uint32(s) {
		goto v
	}
	t = L
w:
	Fn2750(m, g+4, J, U, t)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if V != 1 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, W, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	s = K
	goto u
v:
	t = s
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	m.G0 = g + 16
	goto s
}
func Fn216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var O, al, b, P, Q, w, k, R, d, c, l, am, an, S, h, x int32
	var n, T, ao, e, y, U, V, ap, W, X, z, A, aq, ar, as, at int32
	var au, av, aw, o, B, p, C, D, q, j, r, Y, ax, f, E, Z int32
	var aa, ay, ab, ac, F, G, az, aA, aB, aC, aD, aE, s, t, H, I int32
	var ad, i, aF, u, ae, aG, g, J, af, ag, aH, ah, ai, K, L, aI int32
	var aJ, aK, aL, aM, aN, v, aj, N, ak int32
	var aO int64
	O = 0
	al = m.G0
	b = al - 96
	m.G0 = b
	if uint32(l6) < uint32(l4) {
		w = O
		k = 1
		goto d
	}
	if l2 <= -1 {
		goto h
	}
	P = 0
	if l2 == P {
		w = P
		k = 1
		goto d
	}
	Q = Fn252(m, l2, 1)
	a = m.M
	if Q == 0 {
		goto i
	}
	w = l2
	k = Q
d:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	Fn253(m, b+16, l1, l2, l3, l4)
	a = m.M
	d = R
	c = O
	l = k
j:
	Fn254(m, b+84, b+16)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if am != 1 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = S - d
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(h) <= uint32(x-c) {
		goto l
	}
	n = b + 4
	T = 1
	ao = m.G0
	e = ao - 16
	m.G0 = e
	y = h + c
	if uint32(h) <= uint32(y) {
		goto m
	}
	U = 0
	Fn257(m, U, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ak = m.G1
	Fn217(m, ak+202154, 35, ak+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	i = l2 - d
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(i) <= uint32(aF-c) {
		goto n
	}
	u = b + 4
	ae = 1
	aG = m.G0
	g = aG - 16
	m.G0 = g
	J = i + c
	if uint32(i) <= uint32(J) {
		goto o
	}
	af = 0
	Fn257(m, af, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = C + h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	if uint32(l6) <= uint32(D-j) {
		goto p
	}
	r = b + 4
	Y = 1
	ax = m.G0
	f = ax - 16
	m.G0 = f
	E = l6 + j
	if uint32(l6) <= uint32(E) {
		goto q
	}
	Z = 0
	Fn257(m, Z, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if h == 0 {
		C = o
		D = B
		q = p
		goto a
	}
	base.MemoryCopy(m, p+o, l1+d, h)
	C = o
	D = B
	q = p
	goto a
l:
	if S == d {
		C = c
		D = x
		q = l
		goto a
	}
	o = c
	B = x
	p = l
	goto e
r:
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = aw
	B = au
	p = av
	goto e
m:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+4))
	W = 8
	X = V << 1
	if uint32(y) < uint32(X) {
		goto s
	}
	z = y
t:
	if uint32(z) < uint32(W) {
		goto u
	}
	A = z
v:
	Fn259(m, e+4, V, ap, A, T, T)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aq != 1 {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, ar, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	z = X
	goto t
u:
	A = W
	goto v
w:
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = at
	m.G0 = e + 16
	goto r
b:
	ad = H + l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	d = an
	c = ad
	l = I
	goto j
f:
	if l6 == 0 {
		H = s
		I = t
		goto b
	}
	base.MemoryCopy(m, t+s, l5, l6)
	H = s
	I = t
	goto b
p:
	if l6 == 0 {
		H = j
		I = q
		goto b
	}
	s = j
	t = q
	goto f
x:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = aE
	t = aD
	goto f
q:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = 8
	ac = aa << 1
	if uint32(E) < uint32(ac) {
		goto y
	}
	F = E
z:
	if uint32(F) < uint32(ab) {
		goto A
	}
	G = F
B:
	Fn259(m, f+4, aa, ay, G, Y, Y)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if az != 1 {
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aA, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	F = ac
	goto z
A:
	G = ab
	goto B
C:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aC
	m.G0 = f + 16
	goto x
c:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N + i
	m.G0 = b + 96
	return
g:
	if i == 0 {
		N = v
		goto c
	}
	base.MemoryCopy(m, aj+v, l1+d, i)
	N = v
	goto c
n:
	if l2 == d {
		N = c
		goto c
	}
	v = c
	aj = l
	goto g
D:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = aN
	aj = aM
	goto g
o:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ah = 8
	ai = ag << 1
	if uint32(J) < uint32(ai) {
		goto E
	}
	K = J
F:
	if uint32(K) < uint32(ah) {
		goto G
	}
	L = K
H:
	Fn259(m, g+4, ag, aH, L, ae, ae)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aI != 1 {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aJ, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	K = ai
	goto F
G:
	L = ah
	goto H
I:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aL
	m.G0 = g + 16
	goto D
}
func Fn242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, A, B, T, C, U, j, k, l, g, n, D, E, p, q int32
	var V, r, F, W, h, G, i, c, e, f, H, s, t, X, u, I int32
	var Y, Z, J, o, K, aa, d, v, L, w, N, ab, O, x, y, ac int32
	var ad, ae, af, ag, z, P, Q, ah, ai, aj, R int32
	S = m.G0
	b = S - 16
	m.G0 = b
	A = l3 << 2
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = T << 3
	U = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	j = l2
	k = U
	l = A
	g = B
	n = C
e:
	if k == 0 {
		goto a
	}
	if n == 0 {
		goto a
	}
	if l == 0 {
		goto a
	}
	D = n + -8
	E = l + -4
	p = g + 8
	q = k + -1
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	r = j + 4
	if V != 0 {
		j = r
		k = q
		l = E
		g = p
		n = D
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == 0 {
		j = r
		k = q
		l = E
		g = p
		n = D
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = m.Env.Malloc(m, int32(32))
	a = m.M
	if h == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	i = q
	c = p
	e = G
	f = r
	H = h
b:
	if i == 0 {
		goto c
	}
	if c == B+C {
		goto c
	}
	if f == l2+A {
		goto c
	}
	s = c + 8
	t = i + -1
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	u = f + 4
	if X != 0 {
		i = t
		c = s
		f = u
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I == 0 {
		i = t
		c = s
		f = u
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != Z {
		z = H
		goto f
	}
	J = 4
	o = b + J
	K = 1
	aa = m.G0
	d = aa - 16
	m.G0 = d
	v = K + e
	if uint32(K) <= uint32(v) {
		goto h
	}
	L = 0
	Fn257(m, L, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn194(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 16
	return
c:
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn3080(m, l0, l1, ai+205589, 10, R, e)
	a = m.M
	if aj == 0 {
		goto d
	}
	m.Env.Free(m, R)
	a = m.M
	goto d
a:
	ah = m.G1
	Fn3080(m, l0, l1, ah+205589, 10, 4, 0)
	a = m.M
	goto d
f:
	P = z + e<<3
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(P))) = I
	Q = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	i = t
	c = s
	e = Q
	f = u
	H = z
	goto b
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = ag
	goto f
h:
	w = 4
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = N << 1
	if uint32(v) < uint32(O) {
		goto j
	}
	x = v
k:
	if uint32(x) < uint32(w) {
		goto l
	}
	y = x
m:
	Fn3040(m, d+w, N, ab, y, J, 8)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ac != 1 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, ad, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	x = O
	goto k
l:
	y = w
	goto m
n:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = af
	m.G0 = d + 16
	goto i
}
func Fn243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, b, w, i, x, j, f, k, T, y, z, A, p, U, V, B int32
	var W, X, g, C, d, D, e, E, l, n, h, F, G, H, q, Y int32
	var Z, I, aa, ab, ac, J, o, K, ad, c, r, L, s, N, ae, O int32
	var t, u, af, ag, ah, ai, aj, v, P, Q, ak, al, R int32
	S = m.G0
	b = S - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(w) < uint32(l3) {
		goto e
	}
	i = l3
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = 0
	f = x + 8
	k = l2
a:
	if i != j {
		goto g
	}
	T = m.G1
	Fn3080(m, l0, l1, T+205582, 7, 4, 0)
	a = m.M
b:
	m.G0 = b + 16
	return
e:
	i = w
	goto f
h:
	Fn194(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	B = f + -8
	W = *(*int32)(unsafe.Add(a, uint32(B)+4))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	g = m.Env.Malloc(m, int32(32))
	a = m.M
	if g == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	C = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	d = p
	D = g
	e = C
j:
	if uint32(i) < uint32(d) {
		goto k
	}
	E = i
l:
	l = d
	n = l2 + d<<2
	h = x + 8 + d*12
c:
	if E == l {
		goto m
	}
	F = n + 4
	G = h + 12
	H = 1
	q = l + H
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Y != H {
		l = q
		n = F
		h = G
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z != 0 {
		l = q
		n = F
		h = G
		goto c
	}
	I = h + -8
	aa = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != ac {
		v = D
		goto d
	}
	J = 4
	o = b + J
	K = 1
	ad = m.G0
	c = ad - 16
	m.G0 = c
	r = K + e
	if uint32(K) <= uint32(r) {
		goto n
	}
	L = 0
	Fn257(m, L, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = k + 4
	z = f + 12
	A = 1
	p = j + A
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if U != A {
		j = p
		f = z
		k = y
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V != 0 {
		j = p
		f = z
		k = y
		goto a
	}
	goto i
m:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn3080(m, l0, l1, ak+205582, 7, R, e)
	a = m.M
	if al == 0 {
		goto b
	}
	m.Env.Free(m, R)
	a = m.M
	goto b
k:
	E = d
	goto l
d:
	P = v + e<<3
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(P))) = ab
	Q = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	d = q
	D = v
	e = Q
	goto j
o:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = aj
	goto d
n:
	s = 4
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = N << 1
	if uint32(r) < uint32(O) {
		goto p
	}
	t = r
q:
	if uint32(t) < uint32(s) {
		goto r
	}
	u = t
s:
	Fn3040(m, c+s, N, ae, u, J, 8)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af != 1 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	t = O
	goto q
r:
	u = s
	goto s
t:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ai
	m.G0 = c + 16
	goto o
}
func Fn295(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, i, E, b, F, f, G, t, j, g, h, k, u, v, w, x int32
	var o, p, H, c, y, I, l, z, n, A, q, B, r, s, d, e int32
	var C int64
	_ = F
	D = m.G0
	i = D - 16
	m.G0 = i
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	F = base.B2i32(8 < uint32(b))
	if 8 < uint32(b) {
		goto e
	}
	f = b
f:
	if uint32(l2) < uint32(f) {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l1 + 4
	if 8 < uint32(b) {
		goto h
	}
	j = t
i:
	if 8 < uint32(b) {
		goto j
	}
	g = 8
k:
	if uint32(l2) < 9 {
		goto l
	}
	if b == l2 {
		q = -1
		goto b
	}
	h = l2 << 2
	k = 0
	if uint32(l2) <= 1073741823 {
		goto m
	}
	d = k
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = i + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = -1
	e = s
	goto a
g:
	B = m.G1
	Fn217(m, B+202760, 65, B+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = E
	goto f
h:
	j = G
	goto i
j:
	g = b
	goto k
b:
	d = q
	e = g
	goto a
n:
	m.Env.Free(m, j)
	a = m.M
	q = u
	goto b
m:
	if uint32(h) <= 2147483644 {
		goto o
	}
	d = k
	e = h
	goto a
l:
	u = -1
	if uint32(b) < 9 {
		q = u
		goto b
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	w = f << 2
	if w == v {
		goto p
	}
	base.MemoryCopy(m, t, j, w)
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = f
	x = g << 2
	if 1073741823 < uint32(b) {
		goto q
	}
	if uint32(x) < 2147483645 {
		goto n
	}
q:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	o = m.G1
	p = 8
	H = m.G0
	c = H - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 492704
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + p
	y = m.G2
	C = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(y+28)<<(uint(C)%64) | base.I64_extend_i32_u(c+p)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(y+p)<<(uint(C)%64) | base.I64_extend_i32_u(c)
	I = m.G1
	Fn217(m, I+3518, c+16, o+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if uint32(b) < 9 {
		goto r
	}
	l = g << 2
	if 1073741823 < uint32(b) {
		d = k
		e = l
		goto a
	}
	if 2147483645 <= uint32(l) {
		d = k
		e = l
		goto a
	}
	z = m.Env.Realloc(m, j, h)
	a = m.M
	if z == 0 {
		goto d
	}
	r = z
	s = l
	goto c
s:
	A = f << 2
	if A == 0 {
		r = n
		s = g
		goto c
	}
	base.MemoryCopy(m, n, j, A)
	r = n
	s = g
	goto c
d:
	d = 4
	e = h
	goto a
r:
	n = m.Env.Malloc(m, h)
	a = m.M
	if n != 0 {
		goto s
	}
	goto d
	goto d
}
func Fn311(m *base.Module, l0 int32) {
	a := m.M
	var F, g, k, l, G, H, I, n, f, o, p, J, b, q, e, K int32
	var r, s, t, L, c, N, u, O, v, w, P, d, Q, x, R, S int32
	var h, T, y, i, z, U, j, A, B, C, D, E, V int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	F = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if g <= -1 {
		goto e
	}
	k = m.G1
	l = g + 1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = l
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[1]))))
	if G == 0 {
		n = l
		goto f
	}
	H = m.G1
	Fn186(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	n = I
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < n {
		goto g
	}
	Fn224(m, f)
	a = m.M
a:
	J = m.G13
	b = *(*int32)(unsafe.Add(a, uint32(J)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto i
	}
	K = m.G8
	if b == K {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r != 0 {
		j = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if s != 0 {
		j = s
		goto b
	}
	t = m.G1
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 206097
	N = m.G2
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(N+u)<<32 | base.I64_extend_i32_u(c)
	O = m.G1
	Fn217(m, O+3861, c+u, t+526332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	E = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0]))) = V + -1
	return
i:
	U = m.G1
	Fn167(m, U+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = m.G0
	h = S - 16
	m.G0 = h
	if g != -1 {
		goto k
	}
	T = m.G2
	y = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(T+y)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+y, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if v != 0 {
		j = v
		goto b
	}
	w = m.G1
	P = m.G0
	d = P - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 206117
	Q = m.G2
	x = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(Q+x)<<32 | base.I64_extend_i32_u(d)
	R = m.G1
	Fn217(m, R+3861, d+x, w+526348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	z = m.G1
	Fn217(m, z+205496, 125, z+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, C, l, q, D, E, F, c, r, G, H, I, J, i, j int32
	var k, K, s, t, L, N, O, e, f, h, P, Q, u, R, g, S int32
	var v, T, w, n, x, U, V, o, W, y, p, z, A, X, d, Y int32
	B = m.G0
	b = B - 48
	m.G0 = b
	C = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	if l <= -1 {
		goto c
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))) = l + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[1]))))
	if D == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	E = m.G1
	Fn232(m, b+8, E+495932, l1, l2, b+4, 1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
g:
	G = m.G13
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn222(m, b+8, H, l0)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I != 1 {
		goto h
	}
	J = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	if 0 < K {
		goto i
	}
	Fn224(m, c)
	a = m.M
	e = i
	f = j
	h = k
a:
	if h != 1 {
		goto j
	}
	if f != 0 {
		goto k
	}
	m.Env.PyErr_SetRaisedException(m, e)
	a = m.M
	n = 0
b:
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0]))) = U + -1
	m.G0 = b + 48
	return n
f:
	A = m.G1
	X = m.G0
	d = X - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A + 202413
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A + 523828
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	V = m.G0
	o = V - 16
	m.G0 = o
	if l != -1 {
		goto l
	}
	W = m.G2
	y = 8
	p = m.G1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(W+y)<<32 | base.I64_extend_i32_u(p+525876)
	Fn217(m, p+3861, o+y, p+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = c
	n = w
	goto b
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = L
	f = N
	h = O
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		e = i
		f = j
		h = k
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		e = i
		f = j
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
	f = j
	h = k
	goto a
j:
	u = m.G1
	R = m.G0
	g = R - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 205295
	S = m.G2
	v = 8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(S+v)<<32 | base.I64_extend_i32_u(g)
	T = m.G1
	Fn217(m, T+3861, g+v, u+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn190(m, f, P, Q)
	a = m.M
	n = 0
	goto b
l:
	z = m.G1
	Fn217(m, z+205496, 125, z+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn391(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, k, s, t, u, l, v, w, e, h, x, y, z, A, B int32
	var i, n, C, o, b, D, j, d, f, g, p, q int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	r = m.G0
	c = r - 112
	m.G0 = c
	k = m.G1
	E = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	s = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 111
	if s != 2 {
		goto c
	}
	l = k + 503532
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	e = m.Env.PyObject_GetAttr(m, v, w)
	a = m.M
	if e != 0 {
		goto e
	}
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto f
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	z = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if z == 2 {
		goto g
	}
	Fn187(m, c+111)
	a = m.M
g:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if y == B {
		goto h
	}
	i = c + 32
	n = 0
	C = m.G0
	o = 48
	b = C - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(D)
	Fn3039(m, b+36, b+47)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = I
	m.G0 = b + o
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = c + 32
	J = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
b:
	m.G0 = c + 112
	return
c:
	t = m.G1
	u = Fn272(m, t+503528, c+12)
	a = m.M
	l = u
	goto d
h:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = m.Env.PyObject_Str(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	f = c + 72
	Fn239(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	O = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
a:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
f:
	Fn189(m, c+32)
	a = m.M
	goto i
j:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(g < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	if g == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn398(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, d, e, f, w, x, y, z, A, g, n, B, o, b, C, h int32
	var i, l, p, D, E, j, F, G, H, I, J, k, q, K, r, c int32
	var L, s, t, u int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	v = m.G0
	d = v - 96
	m.G0 = d
	e = m.Env.PySet_New(m, int32(0))
	a = m.M
	if e != 0 {
		goto c
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto d
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if y == 2 {
		goto e
	}
	Fn187(m, d+95)
	a = m.M
e:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if x == A {
		goto f
	}
	g = d + 56
	n = 0
	B = m.G0
	o = 48
	b = B - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(C)
	Fn3039(m, b+36, b+47)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	m.G0 = b + o
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = d + 56
	R = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
a:
	m.G0 = d + 96
	return
h:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l2 == 0 {
		goto b
	}
	i = d + 16
	l = l1
	p = l2 << 2
i:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	E = m.Env.PySet_Add(m, e, D)
	a = m.M
	if -1 < E {
		goto j
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto k
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	if H == 2 {
		goto l
	}
	Fn187(m, d+95)
	a = m.M
l:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	if G == J {
		goto h
	}
	k = d + 16
	q = 0
	K = m.G0
	r = 48
	c = K - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(L)
	Fn3039(m, c+36, c+47)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = Y
	m.G0 = c + r
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Z = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	Fn189(m, d+56)
	a = m.M
	goto g
k:
	Fn189(m, d+16)
	a = m.M
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
j:
	s = p + -4
	if s != 0 {
		l = l + 4
		p = s
		goto i
	}
	goto b
	goto b
}
func Fn400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, d, e, f, w, x, y, z, A, g, n, B, o, b, C, h int32
	var i, l, p, D, E, j, F, G, H, I, J, k, q, K, r, c int32
	var L, s, t, u int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	v = m.G0
	d = v - 96
	m.G0 = d
	e = m.Env.PyFrozenSet_New(m, int32(0))
	a = m.M
	if e != 0 {
		goto c
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto d
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if y == 2 {
		goto e
	}
	Fn187(m, d+95)
	a = m.M
e:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if x == A {
		goto f
	}
	g = d + 56
	n = 0
	B = m.G0
	o = 48
	b = B - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(C)
	Fn3039(m, b+36, b+47)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	m.G0 = b + o
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = d + 56
	R = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
a:
	m.G0 = d + 96
	return
h:
	Fn193(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if l2 == 0 {
		goto b
	}
	i = d + 16
	l = l1
	p = l2 << 2
i:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	E = m.Env.PySet_Add(m, e, D)
	a = m.M
	if -1 < E {
		goto j
	}
	j = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if j == 0 {
		goto k
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	if H == 2 {
		goto l
	}
	Fn187(m, d+95)
	a = m.M
l:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	if G == J {
		goto h
	}
	k = d + 16
	q = 0
	K = m.G0
	r = 48
	c = K - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(L)
	Fn3039(m, c+36, c+47)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = Y
	m.G0 = c + r
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Z = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	Fn189(m, d+56)
	a = m.M
	goto g
k:
	Fn189(m, d+16)
	a = m.M
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto a
j:
	s = p + -4
	if s != 0 {
		l = l + 4
		p = s
		goto i
	}
	goto b
	goto b
}
func Fn412(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, h, q, r, s, i, t, u, d, e, v, w, x, y, z int32
	var f, j, A, k, c, B, g, C, D, E, l, n, o int32
	var F, G, H, I, J, K, L, N, O, P, Q, R, S int64
	p = m.G0
	b = p - 96
	m.G0 = b
	h = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = F
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 95
	if q != 2 {
		goto c
	}
	i = h + 504236
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	d = m.Env.PyObject_GetAttr(m, t, u)
	a = m.M
	if d != 0 {
		goto e
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto f
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if x == 2 {
		goto g
	}
	Fn187(m, b+95)
	a = m.M
g:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if w == z {
		goto h
	}
	f = b + 16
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
	G = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = J
	m.G0 = c + k
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = b + 16
	K = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
a:
	m.G0 = b + 96
	return
c:
	r = m.G1
	s = Fn272(m, r+504232, b+48)
	a = m.M
	i = s
	goto d
b:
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
j:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	C = m.G15
	if d == C {
		goto j
	}
	Fn484(m, b+48, d)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D == 0 {
		goto k
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	l = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto b
f:
	Fn189(m, b+16)
	a = m.M
	goto i
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	l = 0
	goto l
}
func Fn428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, h, i, q, r, s, t, d, u, g, j, e, v, w int32
	var x, y, f, c, z, A, k, B, C, D, l int32
	var n int64
	o = m.G0
	b = o - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if 50 < uint32(l2) {
		goto d
	}
	p = m.G2
	h = 8
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(p+h)<<32 | base.I64_extend_i32_u(b+h)
	i = m.G1
	q = Fn306(m, l0, i+518148, i+3861, b+32)
	a = m.M
	l = q
e:
	m.G0 = b + 48
	return l
d:
	r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+25)))
	if r <= -65 {
		goto f
	}
	g = 25
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	j = l2 + -24
	e = l1 + j
	v = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if v <= -65 {
		goto g
	}
	f = 0
a:
	c = f + j
h:
	if uint32(c) < uint32(l2) {
		goto i
	}
	if l2 == c {
		goto b
	}
j:
	D = m.G1
	Fn2785(m, l1, l2, c, l2, D+493744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	C = m.G1
	Fn2785(m, l1, l2, 0, d, C+493728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = int32(*(*int8)(unsafe.Add(a, uint32(l1)+24)))
	if !(s <= -65) {
		g = 24
		goto c
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(l1)+23)))
	if -65 < t {
		goto l
	}
	d = 22
m:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l1+d))))
	if u <= -65 {
		goto k
	}
	g = d
	goto c
l:
	d = 23
	goto m
g:
	w = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if !(w <= -65) {
		f = 1
		goto a
	}
	x = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if !(x <= -65) {
		f = 2
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if !(-64 <= y) {
		c = l2 + -20
		goto h
	}
	f = 3
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2 - c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1 + c
	A = m.G2
	n = base.I64_extend_i32_u(A+8) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n | base.I64_extend_i32_u(b+16)
	k = m.G1
	B = Fn306(m, l0, k+518148, k+431, b+32)
	a = m.M
	l = B
	goto e
i:
	z = int32(*(*int8)(unsafe.Add(a, uint32(l1+c))))
	if z < -64 {
		goto j
	}
	goto b
	goto b
}
func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, d, k, c, x, l, n, y, z, i, o, p, e, q, r, s int32
	var t, A, f, B, C, D, E, F, g, u, G, v, b, H, h, j int32
	var I, J, K, L, N, O, P, Q int64
	w = m.G0
	d = w - 48
	m.G0 = d
	k = m.G1
	c = m.Env.PyUnicodeDecodeError_Create(m, k+31091, l1, l2, l3, l4, k+31083)
	a = m.M
	if c == 0 {
		goto e
	}
	x = m.G32
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	if l == n {
		goto a
	}
	y = m.Env.PyType_IsSubtype(m, l, n)
	a = m.M
	if y != 0 {
		goto a
	}
	z = m.G32
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o + 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
g:
	e = m.Env.Malloc(m, int32(8))
	a = m.M
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = c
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
b:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(s)
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A + 526564
	j = t
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = d + 48
	return
h:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = d + 8
	N = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	j = 1
	goto c
i:
	Fn189(m, d+8)
	a = m.M
	goto d
j:
	g = d + 8
	u = 0
	G = m.G0
	v = 48
	b = G - v
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(u)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	Fn3039(m, b+36, b+47)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = L
	m.G0 = b + v
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	j = 0
	goto c
e:
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto i
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if D == 2 {
		goto k
	}
	Fn187(m, d+47)
	a = m.M
k:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	if C != F {
		goto j
	}
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn471(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, e, k, l, n, o, A, c, f, p, q, B, C, D, r int32
	var E, F, g, d, G, s, t, H, u, h, v, i, w, j, x, y int32
	var I, J, K, L, N int64
	z = m.G0
	b = z - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(k) < uint32(n) {
		goto c
	}
	o = n
d:
	if uint32(o) <= uint32(e) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+12))
	c = *(*int32)(unsafe.Add(a, uint32(A+e<<2)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		q = f
		goto f
	}
	p = f + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	q = p
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e + 1
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if C&4 != 0 {
		goto g
	}
	D = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < r {
		g = q
		goto h
	}
	E = m.G16
	*(*int32)(unsafe.Add(a, uint32(E))) = r + 1
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	g = F
h:
	if 1073741823 < g {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
i:
	d = m.Env.Malloc(m, int32(8))
	a = m.M
	if d == 0 {
		goto j
	}
	G = m.G16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(s)
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H + 526564
	j = t
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	I = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
k:
	m.G0 = b + 48
	return
l:
	Fn589(m, b+16, u, 2)
	a = m.M
	j = 1
	goto a
j:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto k
c:
	o = k
	goto d
g:
	u = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if u != 2 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
m:
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	j = 0
	goto a
}
func Fn516(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, i, n, A, B, d, e, o, f, C, p, q, r, D int32
	var E, g, F, G, h, s, H, I, j, J, t, k, u, l, K, c int32
	var v, w, L int32
	var N, O, x int64
	y = m.G0
	b = y - 48
	m.G0 = b
	z = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	if i <= -1 {
		goto c
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0]))) = i + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[1]))))
	if A == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	d = B
e:
	if d == -1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if e == d {
		goto g
	}
	o = e
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = o
	if e != d {
		d = e
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	if f == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 2
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = C + -1
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		h = l0
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		h = l0
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	h = l0
a:
	s = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0]))) = H + -1
	m.G0 = b + 48
	return h
i:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	l = m.G1
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	v = m.G2
	x = 32
	w = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(v+28)<<(uint(x)%64) | base.I64_extend_i32_u(c+w)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(v+w)<<(uint(x)%64) | base.I64_extend_i32_u(c)
	L = m.G1
	Fn217(m, L+3518, c+16, l+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G0
	j = I - 16
	m.G0 = j
	if i != -1 {
		goto k
	}
	J = m.G2
	t = 8
	k = m.G1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(J+t)<<32 | base.I64_extend_i32_u(k+525876)
	Fn217(m, k+3861, j+t, k+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	D = Fn439(m, b+28, r+206518, 24)
	a = m.M
	if D != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	G = m.G2
	Fn190(m, g, 12, G+59)
	a = m.M
	h = 0
	goto a
g:
	o = d + 1
	goto h
k:
	u = m.G1
	Fn217(m, u+205496, 125, u+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn521(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, c, w, k, l, x, y, z, g, A, b, n, B, C, D, h int32
	var o, p, E, d, F, q, r, i, s, t, j, G, e, H, u, f int32
	var I, J, K, L, N, O, P, Q int64
	v = m.G0
	c = v - 80
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if w != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1 + 24
a:
	m.G0 = c + 80
	return
f:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l == k {
		b = k
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn465(m, c, l, x, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&1 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = c + 8
	I = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n == 0 {
		d = k
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn465(m, c+40, n, B, C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if D&1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = c + 48
	N = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	if b == 0 {
		goto a
	}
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
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = A
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if F != 1 {
		goto i
	}
	if b == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	i = l1 + 24
	if d == 0 {
		f = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		f = i
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		f = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = i
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	d = E
	goto e
i:
	j = l1 + 20
	G = m.G0
	e = G - 16
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if H != 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1 + 24
	u = m.G1
	Fn1245(m, e+4)
	a = m.M
	Fn217(m, u+39092, 29, u+492944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = l1 + 24
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	m.G0 = e + 16
	goto k
}
func Fn613(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, c, d, o, p, j, A, q, e, B, C, D, E, F, g, r int32
	var G, s, b, H, h, t, u, i, I, J, k, f, l, v, w, x int32
	var y, n int32
	var K, L, N, O, P, Q, R, S int64
	z = m.G0
	c = z - 64
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
e:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	j = m.Env.PyDict_GetItemRef(m, l2, d, c+12)
	a = m.M
	if j < p {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto g
	}
	q = 0
h:
	h = q
a:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	if -1 < j {
		goto i
	}
	i = c + 24
	P = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	n = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = c + 64
	return
f:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto j
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	if D == 2 {
		goto k
	}
	Fn187(m, c+63)
	a = m.M
k:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	if C == F {
		goto l
	}
	g = c + 24
	r = 0
	G = m.G0
	s = 48
	b = G - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(r)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	Fn3039(m, b+36, b+47)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	m.G0 = b + s
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
	h = e
	goto a
g:
	q = A
	goto h
l:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	Fn189(m, c+24)
	a = m.M
	h = e
	goto a
i:
	if h == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = J
	f = h
	l = I << 4
n:
	if l == 0 {
		goto o
	}
	v = Fn617(m, k, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if v != 0 {
		k = k + 16
		f = v
		l = l + -16
		goto n
	}
m:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	n = y
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	n = 0
	goto c
}
func Fn617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, w, x, e, y, z, A, B, g, l, n, C, o, d int32
	var f, h, D, E, F, G, H, i, p, I, q, b, J, j, K, r int32
	var s, t, k int32
	var L, N, O, P, Q, R, S, T, U, V int64
	u = m.G0
	c = u - 96
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if w&16 != 0 {
		k = 0
		goto c
	}
	x = m.G6
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e {
		goto a
	}
	y = m.G6
	*(*int32)(unsafe.Add(a, uint32(y))) = e + 1
	if e == 1073741823 {
		goto a
	}
	z = m.G6
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	if e != 0 {
		goto a
	}
	A = m.G6
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch B {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	d = g
b:
	f = m.Env.PyObject_GetItem(m, l1, d)
	a = m.M
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	r = 0
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if f != 0 {
		k = f
		goto c
	}
	Fn440(m, c+8)
	a = m.M
	k = f
c:
	m.G0 = c + 96
	return k
i:
	Fn193(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = m.G1
	Fn167(m, K+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	o = m.Env.PyLong_FromLongLong(m, 0-N)
	a = m.M
	if o == 0 {
		goto j
	}
	d = o
	goto b
e:
	L = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	n = m.Env.PyLong_FromUnsignedLongLong(m, L)
	a = m.M
	if n != 0 {
		d = n
		goto b
	}
	C = m.G1
	Fn167(m, C+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if h == 0 {
		goto k
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	if F == 2 {
		goto l
	}
	Fn187(m, c+95)
	a = m.M
l:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	if E == H {
		goto i
	}
	i = c + 56
	p = 0
	I = m.G0
	q = 48
	b = I - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(J)
	Fn3039(m, b+36, b+47)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = R
	m.G0 = b + q
m:
	j = c + 56
	S = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V
	r = 1
	goto h
k:
	Fn189(m, c+56)
	a = m.M
	goto m
}
func Fn648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, am, q, r, s, t, an, ao, ap, H, aq, u, ar int32
	var f, I, as, d, at, v, J, au, w, av, K, L, N, g, aw, l int32
	var O, ax, n, ay, x, az, y, P, aA, z, aB, Q, R, aC, aD, A int32
	var aE, h, S, aF, e, aG, B, T, aH, C, aI, U, V, W, i, aJ int32
	var o, X, aK, p, aL, D, aM, E, Y, aN, F, aO, Z, aa, aP, aQ int32
	var G, aR, c, ab, ac, aS int32
	var aT, aU, aV, aW, aX, aY, j, ad, k, ae, af int64
	var ag, ah, ai float64
	_, _ = as, aF
	aj = m.G0
	b = aj - 96
	m.G0 = b
	Fn477(m, b+8, l2)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ak != 1 {
		goto h
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	Fn623(m, b+80, b+48)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
a:
	m.G0 = b + 96
	return
i:
	G = m.G1
	aR = m.G0
	c = aR - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	ab = m.G2
	af = 32
	ac = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ab+28)<<(uint(af)%64) | base.I64_extend_i32_u(c+ac)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ab+ac)<<(uint(af)%64) | base.I64_extend_i32_u(c)
	aS = m.G1
	Fn217(m, aS+3518, c+16, G+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(am)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aY = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	switch l1 & 255 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 80
	ao = Fn474(m, b+48, b+8)
	a = m.M
	if ao != 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn647(m, l0, l3, H, aq)
	a = m.M
	if ap == 0 {
		goto a
	}
	m.Env.Free(m, H)
	a = m.M
	goto a
k:
	ah = float64(1000)
	A = 255
	ai = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), ah), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&A), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_u(r&A), float64(60000))), base.F64_mul(base.F64_convert_i32_u(q&A), ah)))
	aE = m.G0
	h = aE - 32
	m.G0 = h
	k = base.I64_reinterpret_f64(ai)
	ae = k & 9218868437227405312
	if k&4503599627370495 != 0 {
		goto l
	}
	if ae != 9218868437227405312 {
		goto b
	}
	S = m.G1
	aF = base.B2i32(-1 < k)
	if -1 < k {
		goto m
	}
	e = 9
n:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(aG-B) {
		C = B
		goto o
	}
	T = 1
	Fn255(m, l3, B, e, T, T)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = aH
o:
	if e == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < k {
		goto q
	}
	U = S + 42092
r:
	base.MemoryCopy(m, aI+C, U, e)
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto a
j:
	u = 255
	ag = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), float64(1e+06)), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&u), float64(3600)), base.F64_mul(base.F64_convert_i32_u(r&u), float64(60))), base.F64_convert_i32_u(q&u)))
	ar = m.G0
	f = ar - 32
	m.G0 = f
	j = base.I64_reinterpret_f64(ag)
	ad = j & 9218868437227405312
	if j&4503599627370495 != 0 {
		goto s
	}
	if ad != 9218868437227405312 {
		goto d
	}
	I = m.G1
	as = base.B2i32(-1 < j)
	if -1 < j {
		goto t
	}
	d = 9
u:
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(at-v) {
		w = v
		goto v
	}
	J = 1
	Fn255(m, l3, v, d, J, J)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = au
v:
	if d == 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < j {
		goto x
	}
	K = I + 42092
y:
	base.MemoryCopy(m, av+w, K, d)
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w + d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = f + 32
	goto a
z:
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(az-y) {
		z = y
		goto A
	}
	P = 1
	Fn255(m, l3, y, 3, P, P)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = aA
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + 3
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Q = aB + z
	R = m.G1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(R)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(aD)
	goto e
d:
	L = f + 8
	N = Fn823(m, ag, L)
	a = m.M
	g = N - L
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(g) <= uint32(aw-l) {
		goto B
	}
	O = 1
	Fn255(m, l3, l, g, O, O)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = ax
C:
	if g == 0 {
		x = n
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, ay+n, f+8, g)
	x = n
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + g
	goto e
s:
	if ad == 9218868437227405312 {
		goto z
	}
	goto d
t:
	d = 8
	goto u
x:
	K = I + 42101
	goto y
B:
	if N == f+8 {
		x = l
		goto f
	}
	n = l
	goto C
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aM-E) {
		F = E
		goto E
	}
	Y = 1
	Fn255(m, l3, E, 3, Y, Y)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = aN
E:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = F + 3
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Z = aO + F
	aa = m.G1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+2)) = uint8(aQ)
	goto c
b:
	V = h + 8
	W = Fn823(m, ai, V)
	a = m.M
	i = W - V
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aJ-o) {
		goto F
	}
	X = 1
	Fn255(m, l3, o, i, X, X)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aK
G:
	if i == 0 {
		D = p
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aL+p, h+8, i)
	D = p
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = D + i
	goto c
l:
	if ae == 9218868437227405312 {
		goto D
	}
	goto b
m:
	e = 8
	goto n
q:
	U = S + 42101
	goto r
F:
	if W == h+8 {
		D = o
		goto g
	}
	p = o
	goto G
}
func Fn678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, am, q, r, s, t, an, ao, ap, H, aq, u, ar int32
	var f, I, as, d, at, v, J, au, w, av, K, L, N, g, aw, l int32
	var O, ax, n, ay, x, az, y, P, aA, z, aB, Q, R, aC, aD, A int32
	var aE, h, S, aF, e, aG, B, T, aH, C, aI, U, V, W, i, aJ int32
	var o, X, aK, p, aL, D, aM, E, Y, aN, F, aO, Z, aa, aP, aQ int32
	var G, aR, c, ab, ac, aS int32
	var aT, aU, aV, aW, aX, aY, j, ad, k, ae, af int64
	var ag, ah, ai float64
	_, _ = as, aF
	aj = m.G0
	b = aj - 96
	m.G0 = b
	Fn477(m, b+8, l2)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ak != 1 {
		goto h
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	Fn623(m, b+80, b+48)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
a:
	m.G0 = b + 96
	return
i:
	G = m.G1
	aR = m.G0
	c = aR - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	ab = m.G2
	af = 32
	ac = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ab+28)<<(uint(af)%64) | base.I64_extend_i32_u(c+ac)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ab+ac)<<(uint(af)%64) | base.I64_extend_i32_u(c)
	aS = m.G1
	Fn217(m, aS+3518, c+16, G+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(am)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aY = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	switch l1 & 255 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 80
	ao = Fn474(m, b+48, b+8)
	a = m.M
	if ao != 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn676(m, l0, l3, H, aq)
	a = m.M
	if ap == 0 {
		goto a
	}
	m.Env.Free(m, H)
	a = m.M
	goto a
k:
	ah = float64(1000)
	A = 255
	ai = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), ah), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&A), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_u(r&A), float64(60000))), base.F64_mul(base.F64_convert_i32_u(q&A), ah)))
	aE = m.G0
	h = aE - 32
	m.G0 = h
	k = base.I64_reinterpret_f64(ai)
	ae = k & 9218868437227405312
	if k&4503599627370495 != 0 {
		goto l
	}
	if ae != 9218868437227405312 {
		goto b
	}
	S = m.G1
	aF = base.B2i32(-1 < k)
	if -1 < k {
		goto m
	}
	e = 9
n:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(aG-B) {
		C = B
		goto o
	}
	T = 1
	Fn255(m, l3, B, e, T, T)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = aH
o:
	if e == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < k {
		goto q
	}
	U = S + 42092
r:
	base.MemoryCopy(m, aI+C, U, e)
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto a
j:
	u = 255
	ag = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), float64(1e+06)), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&u), float64(3600)), base.F64_mul(base.F64_convert_i32_u(r&u), float64(60))), base.F64_convert_i32_u(q&u)))
	ar = m.G0
	f = ar - 32
	m.G0 = f
	j = base.I64_reinterpret_f64(ag)
	ad = j & 9218868437227405312
	if j&4503599627370495 != 0 {
		goto s
	}
	if ad != 9218868437227405312 {
		goto d
	}
	I = m.G1
	as = base.B2i32(-1 < j)
	if -1 < j {
		goto t
	}
	d = 9
u:
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(at-v) {
		w = v
		goto v
	}
	J = 1
	Fn255(m, l3, v, d, J, J)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = au
v:
	if d == 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < j {
		goto x
	}
	K = I + 42092
y:
	base.MemoryCopy(m, av+w, K, d)
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w + d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = f + 32
	goto a
z:
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(az-y) {
		z = y
		goto A
	}
	P = 1
	Fn255(m, l3, y, 3, P, P)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = aA
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + 3
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Q = aB + z
	R = m.G1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(R)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(aD)
	goto e
d:
	L = f + 8
	N = Fn823(m, ag, L)
	a = m.M
	g = N - L
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(g) <= uint32(aw-l) {
		goto B
	}
	O = 1
	Fn255(m, l3, l, g, O, O)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = ax
C:
	if g == 0 {
		x = n
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, ay+n, f+8, g)
	x = n
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + g
	goto e
s:
	if ad == 9218868437227405312 {
		goto z
	}
	goto d
t:
	d = 8
	goto u
x:
	K = I + 42101
	goto y
B:
	if N == f+8 {
		x = l
		goto f
	}
	n = l
	goto C
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aM-E) {
		F = E
		goto E
	}
	Y = 1
	Fn255(m, l3, E, 3, Y, Y)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = aN
E:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = F + 3
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Z = aO + F
	aa = m.G1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+2)) = uint8(aQ)
	goto c
b:
	V = h + 8
	W = Fn823(m, ai, V)
	a = m.M
	i = W - V
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aJ-o) {
		goto F
	}
	X = 1
	Fn255(m, l3, o, i, X, X)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aK
G:
	if i == 0 {
		D = p
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aL+p, h+8, i)
	D = p
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = D + i
	goto c
l:
	if ae == 9218868437227405312 {
		goto D
	}
	goto b
m:
	e = 8
	goto n
q:
	U = S + 42101
	goto r
F:
	if W == h+8 {
		D = o
		goto g
	}
	p = o
	goto G
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, am, q, r, s, t, an, ao, ap, H, aq, u, ar int32
	var f, I, as, d, at, v, J, au, w, av, K, L, N, g, aw, l int32
	var O, ax, n, ay, x, az, y, P, aA, z, aB, Q, R, aC, aD, A int32
	var aE, h, S, aF, e, aG, B, T, aH, C, aI, U, V, W, i, aJ int32
	var o, X, aK, p, aL, D, aM, E, Y, aN, F, aO, Z, aa, aP, aQ int32
	var G, aR, c, ab, ac, aS int32
	var aT, aU, aV, aW, aX, aY, j, ad, k, ae, af int64
	var ag, ah, ai float64
	_, _ = as, aF
	aj = m.G0
	b = aj - 96
	m.G0 = b
	Fn477(m, b+8, l2)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ak != 1 {
		goto h
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	Fn623(m, b+80, b+48)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
a:
	m.G0 = b + 96
	return
i:
	G = m.G1
	aR = m.G0
	c = aR - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	ab = m.G2
	af = 32
	ac = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ab+28)<<(uint(af)%64) | base.I64_extend_i32_u(c+ac)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ab+ac)<<(uint(af)%64) | base.I64_extend_i32_u(c)
	aS = m.G1
	Fn217(m, aS+3518, c+16, G+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(am)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aY = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	switch l1 & 255 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 80
	ao = Fn474(m, b+48, b+8)
	a = m.M
	if ao != 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn718(m, l0, l3, H, aq)
	a = m.M
	if ap == 0 {
		goto a
	}
	m.Env.Free(m, H)
	a = m.M
	goto a
k:
	ah = float64(1000)
	A = 255
	ai = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), ah), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&A), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_u(r&A), float64(60000))), base.F64_mul(base.F64_convert_i32_u(q&A), ah)))
	aE = m.G0
	h = aE - 32
	m.G0 = h
	k = base.I64_reinterpret_f64(ai)
	ae = k & 9218868437227405312
	if k&4503599627370495 != 0 {
		goto l
	}
	if ae != 9218868437227405312 {
		goto b
	}
	S = m.G1
	aF = base.B2i32(-1 < k)
	if -1 < k {
		goto m
	}
	e = 9
n:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(aG-B) {
		C = B
		goto o
	}
	T = 1
	Fn255(m, l3, B, e, T, T)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = aH
o:
	if e == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < k {
		goto q
	}
	U = S + 42092
r:
	base.MemoryCopy(m, aI+C, U, e)
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto a
j:
	u = 255
	ag = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), float64(1e+06)), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&u), float64(3600)), base.F64_mul(base.F64_convert_i32_u(r&u), float64(60))), base.F64_convert_i32_u(q&u)))
	ar = m.G0
	f = ar - 32
	m.G0 = f
	j = base.I64_reinterpret_f64(ag)
	ad = j & 9218868437227405312
	if j&4503599627370495 != 0 {
		goto s
	}
	if ad != 9218868437227405312 {
		goto d
	}
	I = m.G1
	as = base.B2i32(-1 < j)
	if -1 < j {
		goto t
	}
	d = 9
u:
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(at-v) {
		w = v
		goto v
	}
	J = 1
	Fn255(m, l3, v, d, J, J)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = au
v:
	if d == 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < j {
		goto x
	}
	K = I + 42092
y:
	base.MemoryCopy(m, av+w, K, d)
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w + d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = f + 32
	goto a
z:
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(az-y) {
		z = y
		goto A
	}
	P = 1
	Fn255(m, l3, y, 3, P, P)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = aA
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + 3
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Q = aB + z
	R = m.G1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(R)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(aD)
	goto e
d:
	L = f + 8
	N = Fn823(m, ag, L)
	a = m.M
	g = N - L
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(g) <= uint32(aw-l) {
		goto B
	}
	O = 1
	Fn255(m, l3, l, g, O, O)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = ax
C:
	if g == 0 {
		x = n
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, ay+n, f+8, g)
	x = n
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + g
	goto e
s:
	if ad == 9218868437227405312 {
		goto z
	}
	goto d
t:
	d = 8
	goto u
x:
	K = I + 42101
	goto y
B:
	if N == f+8 {
		x = l
		goto f
	}
	n = l
	goto C
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aM-E) {
		F = E
		goto E
	}
	Y = 1
	Fn255(m, l3, E, 3, Y, Y)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = aN
E:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = F + 3
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Z = aO + F
	aa = m.G1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+2)) = uint8(aQ)
	goto c
b:
	V = h + 8
	W = Fn823(m, ai, V)
	a = m.M
	i = W - V
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aJ-o) {
		goto F
	}
	X = 1
	Fn255(m, l3, o, i, X, X)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aK
G:
	if i == 0 {
		D = p
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aL+p, h+8, i)
	D = p
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = D + i
	goto c
l:
	if ae == 9218868437227405312 {
		goto D
	}
	goto b
m:
	e = 8
	goto n
q:
	U = S + 42101
	goto r
F:
	if W == h+8 {
		D = o
		goto g
	}
	p = o
	goto G
}
func Fn738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, b, ak, al, am, q, r, s, t, an, ao, ap, H, aq, u, ar int32
	var f, I, as, d, at, v, J, au, w, av, K, L, N, g, aw, l int32
	var O, ax, n, ay, x, az, y, P, aA, z, aB, Q, R, aC, aD, A int32
	var aE, h, S, aF, e, aG, B, T, aH, C, aI, U, V, W, i, aJ int32
	var o, X, aK, p, aL, D, aM, E, Y, aN, F, aO, Z, aa, aP, aQ int32
	var G, aR, c, ab, ac, aS int32
	var aT, aU, aV, aW, aX, aY, j, ad, k, ae, af int64
	var ag, ah, ai float64
	_, _ = as, aF
	aj = m.G0
	b = aj - 96
	m.G0 = b
	Fn477(m, b+8, l2)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ak != 1 {
		goto h
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	Fn623(m, b+80, b+48)
	a = m.M
	aX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
a:
	m.G0 = b + 96
	return
i:
	G = m.G1
	aR = m.G0
	c = aR - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	ab = m.G2
	af = 32
	ac = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ab+28)<<(uint(af)%64) | base.I64_extend_i32_u(c+ac)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ab+ac)<<(uint(af)%64) | base.I64_extend_i32_u(c)
	aS = m.G1
	Fn217(m, aS+3518, c+16, G+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(am)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aY = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	switch l1 & 255 {
	default:
	case 1:
		goto j
	case 2:
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 80
	ao = Fn474(m, b+48, b+8)
	a = m.M
	if ao != 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn745(m, l0, l3, H, aq)
	a = m.M
	if ap == 0 {
		goto a
	}
	m.Env.Free(m, H)
	a = m.M
	goto a
k:
	ah = float64(1000)
	A = 255
	ai = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), ah), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&A), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_u(r&A), float64(60000))), base.F64_mul(base.F64_convert_i32_u(q&A), ah)))
	aE = m.G0
	h = aE - 32
	m.G0 = h
	k = base.I64_reinterpret_f64(ai)
	ae = k & 9218868437227405312
	if k&4503599627370495 != 0 {
		goto l
	}
	if ae != 9218868437227405312 {
		goto b
	}
	S = m.G1
	aF = base.B2i32(-1 < k)
	if -1 < k {
		goto m
	}
	e = 9
n:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(e) <= uint32(aG-B) {
		C = B
		goto o
	}
	T = 1
	Fn255(m, l3, B, e, T, T)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = aH
o:
	if e == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < k {
		goto q
	}
	U = S + 42092
r:
	base.MemoryCopy(m, aI+C, U, e)
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = h + 32
	goto a
j:
	u = 255
	ag = base.F64_add(base.F64_div(base.F64_convert_i32_u(t), float64(1e+06)), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(s&u), float64(3600)), base.F64_mul(base.F64_convert_i32_u(r&u), float64(60))), base.F64_convert_i32_u(q&u)))
	ar = m.G0
	f = ar - 32
	m.G0 = f
	j = base.I64_reinterpret_f64(ag)
	ad = j & 9218868437227405312
	if j&4503599627370495 != 0 {
		goto s
	}
	if ad != 9218868437227405312 {
		goto d
	}
	I = m.G1
	as = base.B2i32(-1 < j)
	if -1 < j {
		goto t
	}
	d = 9
u:
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(d) <= uint32(at-v) {
		w = v
		goto v
	}
	J = 1
	Fn255(m, l3, v, d, J, J)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = au
v:
	if d == 0 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < j {
		goto x
	}
	K = I + 42092
y:
	base.MemoryCopy(m, av+w, K, d)
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w + d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = f + 32
	goto a
z:
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(az-y) {
		z = y
		goto A
	}
	P = 1
	Fn255(m, l3, y, 3, P, P)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	z = aA
A:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = z + 3
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Q = aB + z
	R = m.G1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(R)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(aD)
	goto e
d:
	L = f + 8
	N = Fn823(m, ag, L)
	a = m.M
	g = N - L
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(g) <= uint32(aw-l) {
		goto B
	}
	O = 1
	Fn255(m, l3, l, g, O, O)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = ax
C:
	if g == 0 {
		x = n
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, ay+n, f+8, g)
	x = n
f:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = x + g
	goto e
s:
	if ad == 9218868437227405312 {
		goto z
	}
	goto d
t:
	d = 8
	goto u
x:
	K = I + 42101
	goto y
B:
	if N == f+8 {
		x = l
		goto f
	}
	n = l
	goto C
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(aM-E) {
		F = E
		goto E
	}
	Y = 1
	Fn255(m, l3, E, 3, Y, Y)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = aN
E:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = F + 3
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Z = aO + F
	aa = m.G1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(Z)+2)) = uint8(aQ)
	goto c
b:
	V = h + 8
	W = Fn823(m, ai, V)
	a = m.M
	i = W - V
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(i) <= uint32(aJ-o) {
		goto F
	}
	X = 1
	Fn255(m, l3, o, i, X, X)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = aK
G:
	if i == 0 {
		D = p
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, aL+p, h+8, i)
	D = p
g:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = D + i
	goto c
l:
	if ae == 9218868437227405312 {
		goto D
	}
	goto b
m:
	e = 8
	goto n
q:
	U = S + 42101
	goto r
F:
	if W == h+8 {
		D = o
		goto g
	}
	p = o
	goto G
}
func Fn866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, f, d, h, e, p, q, r, s, t, u, v, w, i int32
	var j, x, y, z, A, B, C, D, g, E, F, G, H, k, l, I int32
	var J, K, L, N, O, P, b int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = m.G1
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+63848, 15)
	a = m.M
	if p != 0 {
		b = f
	} else {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if q&128 != 0 {
			C = m.G1
			D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, C+75296, 3)
			a = m.M
			if D != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				E = m.G1
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				F = Fn840(m, c, E+54218, 12)
				a = m.M
				if F != 0 {
					b = g
				} else {
					G = m.G1
					H = Fn840(m, c, G+209496, 2)
					a = m.M
					if H != 0 {
						b = g
					} else {
						k = m.G1
						l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						I = *(*int32)(unsafe.Add(a, uint32(k+597492+l<<2)))
						J = int32(*(*uint8)(unsafe.Add(a, uint32(k+490200+l))))
						K = Fn840(m, c, I, J)
						a = m.M
						if K != 0 {
							b = g
						} else {
							L = m.G1
							N = Fn840(m, c, L+75299, 2)
							a = m.M
							if N != 0 {
								b = 1
							} else {
								O = m.G1
								P = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, O+208778, 1)
								a = m.M
								b = P
							}
						}
					}
				}
			}
		} else {
			r = m.G1
			s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75293, 3)
			a = m.M
			if s != 0 {
				b = f
			} else {
				t = m.G1
				u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+54218, 12)
				a = m.M
				if u != 0 {
					b = f
				} else {
					v = m.G1
					w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, v+209496, 2)
					a = m.M
					if w != 0 {
						b = f
					} else {
						i = m.G1
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						x = *(*int32)(unsafe.Add(a, uint32(i+597480+j<<2)))
						y = int32(*(*uint8)(unsafe.Add(a, uint32(i+490196+j))))
						z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x, y)
						a = m.M
						if z != 0 {
							b = f
						} else {
							A = m.G1
							B = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, A+75474, 2)
							a = m.M
							b = B
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, f, d, h, e, p, q, r, s, t, u, v, w, i int32
	var j, x, y, z, A, B, C, D, g, E, F, G, H, k, l, I int32
	var J, K, L, N, O, P, b int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = m.G1
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+63323, 15)
	a = m.M
	if p != 0 {
		b = f
	} else {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if q&128 != 0 {
			C = m.G1
			D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, C+75296, 3)
			a = m.M
			if D != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				E = m.G1
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				F = Fn840(m, c, E+54208, 10)
				a = m.M
				if F != 0 {
					b = g
				} else {
					G = m.G1
					H = Fn840(m, c, G+209496, 2)
					a = m.M
					if H != 0 {
						b = g
					} else {
						k = m.G1
						l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						I = *(*int32)(unsafe.Add(a, uint32(k+597468+l<<2)))
						J = int32(*(*uint8)(unsafe.Add(a, uint32(k+490192+l))))
						K = Fn840(m, c, I, J)
						a = m.M
						if K != 0 {
							b = g
						} else {
							L = m.G1
							N = Fn840(m, c, L+75299, 2)
							a = m.M
							if N != 0 {
								b = 1
							} else {
								O = m.G1
								P = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, O+208778, 1)
								a = m.M
								b = P
							}
						}
					}
				}
			}
		} else {
			r = m.G1
			s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75293, 3)
			a = m.M
			if s != 0 {
				b = f
			} else {
				t = m.G1
				u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+54208, 10)
				a = m.M
				if u != 0 {
					b = f
				} else {
					v = m.G1
					w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, v+209496, 2)
					a = m.M
					if w != 0 {
						b = f
					} else {
						i = m.G1
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						x = *(*int32)(unsafe.Add(a, uint32(i+597456+j<<2)))
						y = int32(*(*uint8)(unsafe.Add(a, uint32(i+490188+j))))
						z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x, y)
						a = m.M
						if z != 0 {
							b = f
						} else {
							A = m.G1
							B = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, A+75474, 2)
							a = m.M
							b = B
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, f, d, h, e, p, q, r, s, t, u, v, w, i int32
	var j, x, y, z, A, B, C, D, g, E, F, G, H, k, l, I int32
	var J, K, L, N, O, P, b int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = m.G1
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+63119, 18)
	a = m.M
	if p != 0 {
		b = f
	} else {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if q&128 != 0 {
			C = m.G1
			D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, C+75296, 3)
			a = m.M
			if D != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				E = m.G1
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				F = Fn840(m, c, E+54195, 13)
				a = m.M
				if F != 0 {
					b = g
				} else {
					G = m.G1
					H = Fn840(m, c, G+209496, 2)
					a = m.M
					if H != 0 {
						b = g
					} else {
						k = m.G1
						l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						I = *(*int32)(unsafe.Add(a, uint32(k+597444+l<<2)))
						J = int32(*(*uint8)(unsafe.Add(a, uint32(k+490184+l))))
						K = Fn840(m, c, I, J)
						a = m.M
						if K != 0 {
							b = g
						} else {
							L = m.G1
							N = Fn840(m, c, L+75299, 2)
							a = m.M
							if N != 0 {
								b = 1
							} else {
								O = m.G1
								P = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, O+208778, 1)
								a = m.M
								b = P
							}
						}
					}
				}
			}
		} else {
			r = m.G1
			s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75293, 3)
			a = m.M
			if s != 0 {
				b = f
			} else {
				t = m.G1
				u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+54195, 13)
				a = m.M
				if u != 0 {
					b = f
				} else {
					v = m.G1
					w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, v+209496, 2)
					a = m.M
					if w != 0 {
						b = f
					} else {
						i = m.G1
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						x = *(*int32)(unsafe.Add(a, uint32(i+597432+j<<2)))
						y = int32(*(*uint8)(unsafe.Add(a, uint32(i+490180+j))))
						z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x, y)
						a = m.M
						if z != 0 {
							b = f
						} else {
							A = m.G1
							B = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, A+75474, 2)
							a = m.M
							b = B
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, f, d, h, e, p, q, r, s, t, u, v, w, i int32
	var j, x, y, z, A, B, C, D, g, E, F, G, H, k, l, I int32
	var J, K, L, N, O, P, b int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = m.G1
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+63486, 19)
	a = m.M
	if p != 0 {
		b = f
	} else {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if q&128 != 0 {
			C = m.G1
			D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, C+75296, 3)
			a = m.M
			if D != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				E = m.G1
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				F = Fn840(m, c, E+54195, 13)
				a = m.M
				if F != 0 {
					b = g
				} else {
					G = m.G1
					H = Fn840(m, c, G+209496, 2)
					a = m.M
					if H != 0 {
						b = g
					} else {
						k = m.G1
						l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						I = *(*int32)(unsafe.Add(a, uint32(k+597420+l<<2)))
						J = int32(*(*uint8)(unsafe.Add(a, uint32(k+490176+l))))
						K = Fn840(m, c, I, J)
						a = m.M
						if K != 0 {
							b = g
						} else {
							L = m.G1
							N = Fn840(m, c, L+75299, 2)
							a = m.M
							if N != 0 {
								b = 1
							} else {
								O = m.G1
								P = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, O+208778, 1)
								a = m.M
								b = P
							}
						}
					}
				}
			}
		} else {
			r = m.G1
			s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75293, 3)
			a = m.M
			if s != 0 {
				b = f
			} else {
				t = m.G1
				u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+54195, 13)
				a = m.M
				if u != 0 {
					b = f
				} else {
					v = m.G1
					w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, v+209496, 2)
					a = m.M
					if w != 0 {
						b = f
					} else {
						i = m.G1
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						x = *(*int32)(unsafe.Add(a, uint32(i+597408+j<<2)))
						y = int32(*(*uint8)(unsafe.Add(a, uint32(i+490172+j))))
						z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x, y)
						a = m.M
						if z != 0 {
							b = f
						} else {
							A = m.G1
							B = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, A+75474, 2)
							a = m.M
							b = B
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, f, d, h, e, p, q, r, s, t, u, v, w, i int32
	var j, x, y, z, A, B, C, D, g, E, F, G, H, k, l, I int32
	var J, K, L, N, O, P, b int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = m.G1
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+64899, 14)
	a = m.M
	if p != 0 {
		b = f
	} else {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if q&128 != 0 {
			C = m.G1
			D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, C+75296, 3)
			a = m.M
			if D != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				E = m.G1
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				F = Fn840(m, c, E+54195, 13)
				a = m.M
				if F != 0 {
					b = g
				} else {
					G = m.G1
					H = Fn840(m, c, G+209496, 2)
					a = m.M
					if H != 0 {
						b = g
					} else {
						k = m.G1
						l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						I = *(*int32)(unsafe.Add(a, uint32(k+597396+l<<2)))
						J = int32(*(*uint8)(unsafe.Add(a, uint32(k+490168+l))))
						K = Fn840(m, c, I, J)
						a = m.M
						if K != 0 {
							b = g
						} else {
							L = m.G1
							N = Fn840(m, c, L+75299, 2)
							a = m.M
							if N != 0 {
								b = 1
							} else {
								O = m.G1
								P = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, O+208778, 1)
								a = m.M
								b = P
							}
						}
					}
				}
			}
		} else {
			r = m.G1
			s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75293, 3)
			a = m.M
			if s != 0 {
				b = f
			} else {
				t = m.G1
				u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+54195, 13)
				a = m.M
				if u != 0 {
					b = f
				} else {
					v = m.G1
					w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, v+209496, 2)
					a = m.M
					if w != 0 {
						b = f
					} else {
						i = m.G1
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						x = *(*int32)(unsafe.Add(a, uint32(i+597384+j<<2)))
						y = int32(*(*uint8)(unsafe.Add(a, uint32(i+490164+j))))
						z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x, y)
						a = m.M
						if z != 0 {
							b = f
						} else {
							A = m.G1
							B = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, A+75474, 2)
							a = m.M
							b = B
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, f, d, h, e, p, q, r, s, t, u, v, w, i int32
	var j, x, y, z, A, B, C, D, g, E, F, G, H, k, l, I int32
	var J, K, L, N, O, P, b int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = m.G1
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+65635, 14)
	a = m.M
	if p != 0 {
		b = f
	} else {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if q&128 != 0 {
			C = m.G1
			D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, C+75296, 3)
			a = m.M
			if D != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				E = m.G1
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				F = Fn840(m, c, E+54195, 13)
				a = m.M
				if F != 0 {
					b = g
				} else {
					G = m.G1
					H = Fn840(m, c, G+209496, 2)
					a = m.M
					if H != 0 {
						b = g
					} else {
						k = m.G1
						l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						I = *(*int32)(unsafe.Add(a, uint32(k+597372+l<<2)))
						J = int32(*(*uint8)(unsafe.Add(a, uint32(k+490160+l))))
						K = Fn840(m, c, I, J)
						a = m.M
						if K != 0 {
							b = g
						} else {
							L = m.G1
							N = Fn840(m, c, L+75299, 2)
							a = m.M
							if N != 0 {
								b = 1
							} else {
								O = m.G1
								P = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, O+208778, 1)
								a = m.M
								b = P
							}
						}
					}
				}
			}
		} else {
			r = m.G1
			s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75293, 3)
			a = m.M
			if s != 0 {
				b = f
			} else {
				t = m.G1
				u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+54195, 13)
				a = m.M
				if u != 0 {
					b = f
				} else {
					v = m.G1
					w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, v+209496, 2)
					a = m.M
					if w != 0 {
						b = f
					} else {
						i = m.G1
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						x = *(*int32)(unsafe.Add(a, uint32(i+597360+j<<2)))
						y = int32(*(*uint8)(unsafe.Add(a, uint32(i+490156+j))))
						z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x, y)
						a = m.M
						if z != 0 {
							b = f
						} else {
							A = m.G1
							B = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, A+75474, 2)
							a = m.M
							b = B
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, p, h, d, i, e, q, r, f, s, t, u, v, w int32
	var x, y, z, A, B, g, j, C, D, E, F, G, H, I, k, l int32
	var J, K, L, N, O, P, Q, c int32
	var R int64
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == -1 {
		goto b
	}
	p = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+474120, 4)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	u = m.G2
	v = m.G1
	w = Fn951(m, l1, v+63741, 14, b+28, u+118)
	a = m.M
	if w != 0 {
		c = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = z
	l = x
d:
	J = m.G1
	K = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, J+209296, 1)
	a = m.M
	c = K
a:
	m.G0 = b + 48
	return c
b:
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, L+474116, 4)
	a = m.M
	c = Q
	goto a
c:
	A = m.G1
	B = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, A+75302, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 521948
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	C = m.G2
	D = Fn951(m, b+28, j+63741, 14, b+44, C+118)
	a = m.M
	if D != 0 {
		c = g
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+75299, 2)
	a = m.M
	if I != 0 {
		c = g
		goto a
	}
	k = e
	l = d
	goto d
}
func Fn953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, f, n, h, d, i, e, o, p, j, q, r, g, s, t int32
	var u, v, w, k, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, c int32
	var N int64
	l = m.G0
	b = l - 32
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f == 2 {
		goto e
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
		goto f
	}
	j = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, j)
	a = m.M
	if r != 0 {
		c = j
		goto a
	}
	g = 1
	if f&g == 0 {
		goto g
	}
	s = m.G1
	t = Fn439(m, l1, s+86089, 4)
	a = m.M
	if t == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
b:
	K = m.G1
	L = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, K+209296, 1)
	a = m.M
	c = L
	goto a
c:
	I = m.G1
	J = Fn840(m, b, I+75299, 2)
	a = m.M
	if J != 0 {
		c = 1
		goto a
	}
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+474116, 4)
	a = m.M
	c = H
	goto a
g:
	B = m.G1
	C = Fn439(m, l1, B+86084, 5)
	a = m.M
	if C != 0 {
		c = g
		goto a
	}
	goto b
f:
	u = m.G1
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, u+75302, 2)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	w = m.G1
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 521948
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	if f&k == 0 {
		goto h
	}
	x = m.G1
	y = Fn439(m, b+16, x+86089, 4)
	a = m.M
	if y == 0 {
		goto c
	}
d:
	c = 1
	goto a
h:
	z = m.G1
	A = Fn439(m, b+16, z+86084, 5)
	a = m.M
	if A == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, w, d, l, e, x, y, z, A, B, f, n, C, o, b, D int32
	var g, c, E, F, G, p, H, q, h, I, r, s, J, K, i, t int32
	var u, j, v int32
	var L, N, O, P, Q, R, S, T int64
	k = 0
	w = m.G0
	d = w - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	l = m.Env.PyDict_GetItemRef(m, l1, l2, d+12)
	a = m.M
	if l < k {
		goto b
	}
	if l != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = d + 64
	return
d:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if F&32 != 0 {
		goto f
	}
	G = m.G14
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < p {
		goto g
	}
	H = m.G14
	*(*int32)(unsafe.Add(a, uint32(H))) = p + 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
h:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto d
	}
	I = m.G14
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J + 526564
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	j = K
i:
	if 1073741823 < j {
		goto a
	}
	v = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto j
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if z == 2 {
		goto k
	}
	Fn187(m, d+63)
	a = m.M
k:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if y == B {
		goto e
	}
	f = d + 24
	n = 0
	C = m.G0
	o = 48
	b = C - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(D)
	Fn3039(m, b+36, b+47)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	m.G0 = b + o
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = d + 24
	Q = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	goto a
j:
	Fn189(m, d+24)
	a = m.M
	goto l
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		u = i
		goto m
	}
	t = i + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	u = t
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	j = u
	goto i
}
func Fn963(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, w, d, l, e, x, y, z, A, B, f, n, C, o, b, D int32
	var g, c, E, F, G, p, H, q, h, I, r, s, J, K, i, t int32
	var u, j, v int32
	var L, N, O, P, Q, R, S, T int64
	k = 0
	w = m.G0
	d = w - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	l = m.Env.PyDict_GetItemRef(m, l1, l2, d+12)
	a = m.M
	if l < k {
		goto b
	}
	if l != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = d + 64
	return
d:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if F&16 != 0 {
		goto f
	}
	G = m.G6
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < p {
		goto g
	}
	H = m.G6
	*(*int32)(unsafe.Add(a, uint32(H))) = p + 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
h:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto d
	}
	I = m.G6
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J + 526564
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	j = K
i:
	if 1073741823 < j {
		goto a
	}
	v = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto j
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if z == 2 {
		goto k
	}
	Fn187(m, d+63)
	a = m.M
k:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if y == B {
		goto e
	}
	f = d + 24
	n = 0
	C = m.G0
	o = 48
	b = C - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(D)
	Fn3039(m, b+36, b+47)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	m.G0 = b + o
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = d + 24
	Q = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	goto a
j:
	Fn189(m, d+24)
	a = m.M
	goto l
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		u = i
		goto m
	}
	t = i + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	u = t
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	j = u
	goto i
}
func Fn978(m *base.Module, l0 int32) {
	a := m.M
	var D, g, k, E, F, G, H, I, f, J, l, n, K, b, o, e int32
	var L, p, q, r, N, c, O, s, P, t, u, Q, d, R, v, S int32
	var T, h, U, w, i, x, V, j, y, z, A, B, C, W int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	if g <= -1 {
		goto e
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = g + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[1]))))
	if E == 0 {
		goto f
	}
	Fn186(m)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if F != -1 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if G == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.Env.Free(m, H)
	a = m.M
a:
	K = m.G36
	b = *(*int32)(unsafe.Add(a, uint32(K)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto i
	}
	L = m.G8
	if b == L {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		j = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if q != 0 {
		j = q
		goto b
	}
	r = m.G1
	N = m.G0
	c = N - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 206097
	O = m.G2
	s = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(O+s)<<32 | base.I64_extend_i32_u(c)
	P = m.G1
	Fn217(m, P+3861, c+s, r+526332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	C = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0]))) = W + -1
	return
i:
	V = m.G1
	Fn167(m, V+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G0
	h = T - 16
	m.G0 = h
	if g != -1 {
		goto k
	}
	U = m.G2
	w = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(U+w)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+w, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn980(m, l0+36)
	a = m.M
	I = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	if !(0 < J) {
		Fn224(m, f)
		a = m.M
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
j:
	t = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if t != 0 {
		j = t
		goto b
	}
	u = m.G1
	Q = m.G0
	d = Q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 206117
	R = m.G2
	v = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(R+v)<<32 | base.I64_extend_i32_u(d)
	S = m.G1
	Fn217(m, S+3861, d+v, u+526348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	x = m.G1
	Fn217(m, x+205496, 125, x+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, g, k, z, A, d, e, l, B, n, C, o, D, E int32
	var f, F, G, p, q, H, I, h, J, r, i, s, K, j, L, c int32
	var t, u, N int32
	var O, v, P, Q, w int64
	x = m.G0
	b = x - 48
	m.G0 = b
	y = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	if g <= -1 {
		goto a
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = g + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[1]))))
	if z == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = A
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l
	if e != d {
		d = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if B != -1 {
		goto g
	}
	v = 0
h:
	n = m.Env.PyLong_FromUnsignedLongLong(m, v)
	a = m.M
	if n == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = C + -1
	p = n
j:
	q = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))) = H + -1
	m.G0 = b + 48
	return p
k:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j = m.G1
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	t = m.G2
	w = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(t+28)<<(uint(w)%64) | base.I64_extend_i32_u(c+u)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(t+u)<<(uint(w)%64) | base.I64_extend_i32_u(c)
	N = m.G1
	Fn217(m, N+3518, c+16, j+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = m.G1
	Fn167(m, K+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	I = m.G0
	h = I - 16
	m.G0 = h
	if g != -1 {
		goto m
	}
	J = m.G2
	r = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(J+r)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+r, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	D = Fn439(m, b+28, o+206518, 24)
	a = m.M
	if D != 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = Q
	G = m.G2
	Fn190(m, f, 12, G+59)
	a = m.M
	p = 0
	goto j
e:
	l = d + 1
	goto f
g:
	O = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+44)))
	v = O
	goto h
m:
	s = m.G1
	Fn217(m, s+205496, 125, s+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, d, s, t, u, v, e, w, f, g, h, x, y, z, A int32
	var i, B, j, k, l, C, D, E, F, n, G, o, p, q, H, I int32
	var c int32
	var J, K, L, N int64
	r = m.G0
	b = r - 48
	m.G0 = b
	Fn854(m, b, l1)
	a = m.M
	d = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s != d {
		goto c
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 48
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch t {
	default:
	case 1:
		goto d
	case 2:
		goto e
	}
	u = m.G1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))))
	if v == 3 {
		goto f
	}
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 500824
	Fn1058(m, e+500828, b+44)
	a = m.M
f:
	w = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[11])))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
	h = 0
	if g < h {
		goto b
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	c = h
	goto a
e:
	E = m.G1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[14]))))
	if F == 3 {
		goto g
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 500816
	Fn1058(m, n+500820, b+44)
	a = m.M
g:
	G = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	q = 0
	if p < q {
		goto b
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	c = q
	goto a
d:
	z = m.G1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[12]))))
	if A == 3 {
		goto h
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 500832
	Fn1058(m, i+500836, b+44)
	a = m.M
h:
	B = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13])))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	l = 0
	if k < l {
		goto b
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	c = l
	goto a
}
func Fn1111(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, n, o, p, y, c, g, q, r, b, z, A, B, s, C int32
	var D, h, e, E, t, u, F, d, i, v, G, H, I, w, x, j int32
	var J, k int32
	var K int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(l) < uint32(o) {
		goto d
	}
	p = o
e:
	if uint32(p) <= uint32(f) {
		k = 0
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = *(*int32)(unsafe.Add(a, uint32(y+f<<2)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		r = g
		goto f
	}
	q = g + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	r = q
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if A&16 != 0 {
		k = c
		goto b
	}
	B = m.G6
	s = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < s {
		h = r
		goto g
	}
	C = m.G6
	*(*int32)(unsafe.Add(a, uint32(C))) = s + 1
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	h = D
g:
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	e = m.Env.Malloc(m, int32(8))
	a = m.M
	if e == 0 {
		goto i
	}
	E = m.G6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	K = *(*int64)(unsafe.Add(a, uint32(b)))
	if K == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 0 {
		goto k
	}
	m.T0[v].(func(*base.Module, int32))(m, i)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == 0 {
		goto a
	}
	m.Env.Free(m, i)
	a = m.M
a:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b))) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 526564
	k = j
b:
	return k
i:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = l
	goto e
j:
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	if !(0 < I) {
		Fn224(m, d)
		a = m.M
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, w, d, l, e, x, y, z, A, B, f, n, C, o, b, D int32
	var g, c, E, F, G, p, H, q, h, I, r, s, J, K, i, t int32
	var u, j, v int32
	var L, N, O, P, Q, R, S, T int64
	k = 0
	w = m.G0
	d = w - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	l = m.Env.PyDict_GetItemRef(m, l1, l2, d+12)
	a = m.M
	if l < k {
		goto b
	}
	if l != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = d + 64
	return
d:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if F&2 != 0 {
		goto f
	}
	G = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < p {
		goto g
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = p + 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
h:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto d
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J + 526564
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	j = K
i:
	if 1073741823 < j {
		goto a
	}
	v = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto j
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if z == 2 {
		goto k
	}
	Fn187(m, d+63)
	a = m.M
k:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if y == B {
		goto e
	}
	f = d + 24
	n = 0
	C = m.G0
	o = 48
	b = C - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(D)
	Fn3039(m, b+36, b+47)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	m.G0 = b + o
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = d + 24
	Q = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	goto a
j:
	Fn189(m, d+24)
	a = m.M
	goto l
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		u = i
		goto m
	}
	t = i + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	u = t
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	j = u
	goto i
}
func Fn1177(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, i, j, F, b, G, f, H, u, k, g, h, l, v, w, x int32
	var y, p, q, I, c, z, J, n, A, o, B, r, C, s, t, d int32
	var e int32
	var D int64
	_ = G
	E = m.G0
	i = 16
	j = E - i
	m.G0 = j
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	G = base.B2i32(uint32(i) < uint32(b))
	if uint32(i) < uint32(b) {
		goto e
	}
	f = b
f:
	if uint32(l2) < uint32(f) {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l1 + 4
	if uint32(i) < uint32(b) {
		goto h
	}
	k = u
i:
	if uint32(i) < uint32(b) {
		goto j
	}
	g = 16
k:
	if uint32(l2) < 17 {
		goto l
	}
	if b == l2 {
		r = -1
		goto b
	}
	h = l2 << 3
	l = 0
	if uint32(l2) <= 536870911 {
		goto m
	}
	d = l
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = j + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = -1
	e = t
	goto a
g:
	C = m.G1
	Fn217(m, C+202760, 65, C+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = F
	goto f
h:
	k = H
	goto i
j:
	g = b
	goto k
b:
	d = r
	e = g
	goto a
n:
	m.Env.Free(m, k)
	a = m.M
	r = v
	goto b
m:
	if uint32(h) <= 2147483644 {
		goto o
	}
	d = l
	e = h
	goto a
l:
	v = -1
	if uint32(b) < 17 {
		r = v
		goto b
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	x = f << 3
	if x == w {
		goto p
	}
	base.MemoryCopy(m, u, k, x)
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = f
	y = g << 3
	if 536870911 < uint32(b) {
		goto q
	}
	if uint32(y) < 2147483645 {
		goto n
	}
q:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	p = m.G1
	q = 8
	I = m.G0
	c = I - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 492704
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + q
	z = m.G2
	D = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(z+28)<<(uint(D)%64) | base.I64_extend_i32_u(c+q)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(z+q)<<(uint(D)%64) | base.I64_extend_i32_u(c)
	J = m.G1
	Fn217(m, J+3518, c+16, p+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if uint32(b) < 17 {
		goto r
	}
	n = g << 3
	if 536870911 < uint32(b) {
		d = l
		e = n
		goto a
	}
	if 2147483645 <= uint32(n) {
		d = l
		e = n
		goto a
	}
	A = m.Env.Realloc(m, k, h)
	a = m.M
	if A == 0 {
		goto d
	}
	s = A
	t = n
	goto c
s:
	B = f << 3
	if B == 0 {
		s = o
		t = g
		goto c
	}
	base.MemoryCopy(m, o, k, B)
	s = o
	t = g
	goto c
d:
	d = 4
	e = h
	goto a
r:
	o = m.Env.Malloc(m, h)
	a = m.M
	if o != 0 {
		goto s
	}
	goto d
	goto d
}
func Fn1189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, h, l, z, A, d, e, n, B, C, D, f, o, E int32
	var p, F, G, g, H, I, q, r, J, K, i, L, s, j, t, k int32
	var N, c, u, v, O int32
	var P, Q, w int64
	x = m.G0
	b = x - 48
	m.G0 = b
	y = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	if h <= -1 {
		goto a
	}
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0]))) = h + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[1]))))
	if z == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = A
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == d {
		goto e
	}
	n = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n
	if e != d {
		d = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = m.G31
	D = m.G19
	if B == -2147483647 {
		goto g
	}
	f = C
h:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = E + -1
	q = f
j:
	r = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0]))) = J + -1
	m.G0 = b + 48
	return q
k:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = m.G1
	N = m.G0
	c = N - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	u = m.G2
	w = 32
	v = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(u+28)<<(uint(w)%64) | base.I64_extend_i32_u(c+v)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(u+v)<<(uint(w)%64) | base.I64_extend_i32_u(c)
	O = m.G1
	Fn217(m, O+3518, c+16, k+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	K = m.G0
	i = K - 16
	m.G0 = i
	if h != -1 {
		goto m
	}
	L = m.G2
	s = 8
	j = m.G1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(L+s)<<32 | base.I64_extend_i32_u(j+525876)
	Fn217(m, j+3861, i+s, j+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	F = Fn439(m, b+28, p+206518, 24)
	a = m.M
	if F != 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	P = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = Q
	I = m.G2
	Fn190(m, g, 12, I+59)
	a = m.M
	q = 0
	goto j
e:
	n = d + 1
	goto f
g:
	f = D
	goto h
m:
	t = m.G1
	Fn217(m, t+205496, 125, t+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, d, e, x, i, y, f, j, k, l, n, z, A, g int32
	var B, o, C, p, D, E, q, r, F, h, G, c, s, t, H, I int32
	var J, K, u int64
	v = m.G0
	b = v - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = w
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	x = base.B2i32(e == d)
	if e == d {
		goto c
	}
	i = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = i
	if x == 0 {
		d = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != -1 {
		goto e
	}
	f = m.Env.Malloc(m, int32(8))
	a = m.M
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 31
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 53971
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l + 499196
	r = k
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	F = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = F + -1
h:
	m.G0 = b + 48
	return
i:
	I = m.G1
	Fn167(m, I+525588)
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
j:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h = m.G1
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	s = m.G2
	u = 32
	t = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(s+28)<<(uint(u)%64) | base.I64_extend_i32_u(c+t)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(s+t)<<(uint(u)%64) | base.I64_extend_i32_u(c)
	H = m.G1
	Fn217(m, H+3518, c+16, h+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = m.Env.PyUnicode_FromStringAndSize(m, D, E)
	a = m.M
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	r = 0
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	z = Fn439(m, b+28, n+206518, 24)
	a = m.M
	if z != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	K = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = K
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(o)
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C + 526220
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto h
c:
	i = d + 1
	goto d
}
func Fn1208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, C, l, e, D, E, n, F, f, G, c, H, o, p, i, q int32
	var I, g, r, J, d, h, s, t, u, v, w, x, y, z, A, B int32
	var K, b, L, j, N int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l
f:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if E != D+141 {
		goto g
	}
	n = e
h:
	F = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if f != 0 {
		goto i
	}
	o = 0
	p = F + 141
j:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if o != 0 {
		g = i
		goto b
	}
	if i == 0 {
		q = p
		goto c
	}
	g = i
b:
	if g != 0 {
		j = g
		goto d
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	d = J
k:
	if d != -1 {
		goto l
	}
	j = 0
d:
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0]))) = C
	return j
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if r != 0 {
		e = r
		goto f
	}
	goto e
c:
	I = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	g = I
	goto b
m:
	if c == 0 {
		goto e
	}
	q = c
	goto c
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if H&2 != 0 {
		goto m
	}
	o = base.B2i32(c == 0)
	p = c
	goto j
i:
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if c == G+141 {
		n = f
		goto h
	}
	goto n
o:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if t == 0 {
		goto p
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if v == 0 {
		goto q
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if x == 0 {
		goto r
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if z == 0 {
		goto s
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
s:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if B != 0 {
		goto t
	}
	b = 0
a:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = L + -1
	j = b
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if h == d {
		goto u
	}
	s = h
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = s
	if h != d {
		d = h
		goto k
	}
	goto o
u:
	s = d + 1
	goto v
t:
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	b = K
	goto a
}
func Fn1218(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, g, k, y, z, d, e, l, A, n, B, o, C, D int32
	var f, E, F, p, q, G, H, h, I, r, i, s, J, j, K, c int32
	var t, u, L int32
	var N, O, v int64
	w = m.G0
	b = w - 48
	m.G0 = b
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = z
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
	if e != d {
		d = e
		goto c
	}
	A = m.G1
	n = m.Env.PyUnicode_FromStringAndSize(m, A+53192, int32(14))
	a = m.M
	if n == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B + -1
	p = n
h:
	q = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))) = G + -1
	m.G0 = b + 48
	return p
i:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = m.G1
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	t = m.G2
	v = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(t+28)<<(uint(v)%64) | base.I64_extend_i32_u(c+u)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(t+u)<<(uint(v)%64) | base.I64_extend_i32_u(c)
	L = m.G1
	Fn217(m, L+3518, c+16, j+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = m.G1
	Fn167(m, J+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = m.G0
	h = H - 16
	m.G0 = h
	if g != -1 {
		goto k
	}
	I = m.G2
	r = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(I+r)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+r, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	C = Fn439(m, b+28, o+206518, 24)
	a = m.M
	if C != 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = O
	F = m.G2
	Fn190(m, f, 12, F+59)
	a = m.M
	p = 0
	goto h
e:
	l = d + 1
	goto f
k:
	s = m.G1
	Fn217(m, s+205496, 125, s+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1280(m *base.Module, l0 int32) {
	a := m.M
	var D, g, k, E, F, f, G, l, n, H, b, o, e, I, p, q int32
	var r, J, c, K, s, L, t, u, N, d, O, v, P, Q, h, R int32
	var w, i, x, S, j, y, z, A, B, C, T int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	if g <= -1 {
		goto e
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = g + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[1]))))
	if E == 0 {
		goto f
	}
	Fn186(m)
	a = m.M
f:
	Fn980(m, l0+36)
	a = m.M
	F = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if 0 < G {
		goto g
	}
	Fn224(m, f)
	a = m.M
a:
	H = m.G9
	b = *(*int32)(unsafe.Add(a, uint32(H)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto i
	}
	I = m.G8
	if b == I {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		j = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if q != 0 {
		j = q
		goto b
	}
	r = m.G1
	J = m.G0
	c = J - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 206097
	K = m.G2
	s = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(K+s)<<32 | base.I64_extend_i32_u(c)
	L = m.G1
	Fn217(m, L+3861, c+s, r+526332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	C = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0]))) = T + -1
	return
i:
	S = m.G1
	Fn167(m, S+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = m.G0
	h = Q - 16
	m.G0 = h
	if g != -1 {
		goto k
	}
	R = m.G2
	w = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(R+w)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+w, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
j:
	t = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if t != 0 {
		j = t
		goto b
	}
	u = m.G1
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 206117
	O = m.G2
	v = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(O+v)<<32 | base.I64_extend_i32_u(d)
	P = m.G1
	Fn217(m, P+3861, d+v, u+526348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	x = m.G1
	Fn217(m, x+205496, 125, x+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1298(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, g, p, q, h, d, f, i, r, s, t, j, u, v, w int32
	var x, y, e, z, k, l, c, n, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	var S, T int64
	o = m.G0
	b = o - 96
	m.G0 = b
	B = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	g = m.G1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))))
	if p != 3 {
		goto b
	}
	j = g + 513024
c:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = m.G8
	Fn222(m, b+56, v, u)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w != 1 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn981(m, b)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if x == -1 {
		goto e
	}
	Fn982(m, b+44)
	a = m.M
e:
	y = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	if 0 < z {
		goto f
	}
	Fn224(m, e)
	a = m.M
a:
	m.G0 = b + 96
	return
g:
	A = m.G1
	Fn225(m, b+64, A+42007, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G0
	h = 16
	d = q - h
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	f = m.G1
	i = f + 68004
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	r = m.G2
	Fn196(m, b+56, f+512984, r+153, f+42007, 11, d+4)
	a = m.M
	m.G0 = d + h
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s != 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = t
	goto c
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	N = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	goto a
f:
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
	goto a
}
func Fn1335(m *base.Module, l0 int32) {
	a := m.M
	var G, b, H, h, n, I, J, K, d, o, g, L, p, q, r, N int32
	var e, O, s, P, t, u, Q, f, R, v, S, T, i, U, w, j int32
	var x, k, V, c, y, z, W, X, l, A, B, C, D, E, Y int32
	var Z, aa, ab, ac, F int64
	G = m.G0
	b = G - 80
	m.G0 = b
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	H = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	if h <= -1 {
		goto d
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0]))) = h + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[1]))))
	if I == 0 {
		goto e
	}
	Fn186(m)
	a = m.M
e:
	Fn450(m, b+8)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == 1 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(K)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto h
	}
	L = m.G8
	if d == L {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if p != 0 {
		l = p
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if q != 0 {
		l = q
		goto a
	}
	r = m.G1
	N = m.G0
	e = N - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 206097
	O = m.G2
	s = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(O+s)<<32 | base.I64_extend_i32_u(e)
	P = m.G1
	Fn217(m, P+3861, e+s, r+526332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.T0[l].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	E = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0]))) = Y + -1
	m.G0 = b + 80
	return
h:
	X = m.G1
	Fn167(m, X+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	k = m.G1
	V = m.G0
	c = V - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 206064
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 525636
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	y = m.G2
	F = 32
	z = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(y+28)<<(uint(F)%64) | base.I64_extend_i32_u(c+z)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(y+z)<<(uint(F)%64) | base.I64_extend_i32_u(c)
	W = m.G1
	Fn217(m, W+3518, c+16, k+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G0
	i = T - 16
	m.G0 = i
	if h != -1 {
		goto j
	}
	U = m.G2
	w = 8
	j = m.G1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(U+w)<<32 | base.I64_extend_i32_u(j+525876)
	Fn217(m, j+3861, i+w, j+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(g)+160))
	if t != 0 {
		l = t
		goto a
	}
	u = m.G1
	Q = m.G0
	f = Q - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(f))) = u + 206117
	R = m.G2
	v = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(R+v)<<32 | base.I64_extend_i32_u(f)
	S = m.G1
	Fn217(m, S+3861, f+v, u+526348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	x = m.G1
	Fn217(m, x+205496, 125, x+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1410(m *base.Module, l0 int32) {
	a := m.M
	var c, h, b, i, j, k, v, l, n, d, e, o, p, f, q, r int32
	var s, w, t, x, y, g, u, z int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + -1
	if h != 1 {
	} else {
		Fn1414(m, c)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)+752))
	j = *(*int32)(unsafe.Add(a, uint32(b)+756))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
	} else {
		m.T0[k].(func(*base.Module, int32))(m, i)
		a = m.M
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if v == 0 {
	} else {
		m.Env.Free(m, i)
		a = m.M
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+768))
	n = *(*int32)(unsafe.Add(a, uint32(b)+772))
	if n == 0 {
	} else {
		d = 0
		for {
			e = l + d<<6
			o = *(*int32)(unsafe.Add(a, uint32(e)+8))
			p = *(*int32)(unsafe.Add(a, uint32(e)+12))
			if p == 0 {
			} else {
				f = o
				q = p
				for {
					r = *(*int32)(unsafe.Add(a, uint32(f)))
					Fn1415(m, r)
					a = m.M
					m.Env.Free(m, r)
					a = m.M
					s = q + -1
					if s != 0 {
						f = f + 4
						q = s
						continue
					}
					break
					break
				}
			}
			w = *(*int32)(unsafe.Add(a, uint32(e)+4))
			if w == 0 {
			} else {
				m.Env.Free(m, o)
				a = m.M
			}
			t = d + 1
			if t != n {
				d = t
				continue
			}
			break
			break
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+764))
	if x == 0 {
	} else {
		m.Env.Free(m, l)
		a = m.M
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y == 2 {
	} else {
		Fn1415(m, b)
		a = m.M
	}
	m.Env.Free(m, b)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = u + -1
	if u != 1 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		Fn1416(m, g, z)
		a = m.M
	}
	return
}
func Fn1421(m *base.Module, l0 int32) {
	a := m.M
	var j, k, h, D, b, c, E, l, n, o, p, q, i, F, d, e int32
	var G, r, s, t, u, v, f, H, g, I, J, w, x, y, K, z int32
	var A, B, C, L int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
	} else {
		h = 0
		for {
			D = m.G1
			b = j + h*72
			c = *(*int32)(unsafe.Add(a, uint32(b)+56))
			E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
			if 0 < E {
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
			} else {
				Fn224(m, c)
				a = m.M
			}
			Fn510(m, b+32)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+28))
			if 1 < uint32(o) {
				p = *(*int32)(unsafe.Add(a, uint32(b)+8))
				q = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if q == 0 {
				} else {
					i = 0
					for {
						F = m.G1
						d = p + i*24
						e = *(*int32)(unsafe.Add(a, uint32(d)+12))
						G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
						if 0 < G {
							r = *(*int32)(unsafe.Add(a, uint32(e)))
							if 1073741823 < r {
							} else {
								s = r + -1
								*(*int32)(unsafe.Add(a, uint32(e))) = s
								if s != 0 {
								} else {
									m.Env.X_Py_Dealloc(m, e)
									a = m.M
								}
							}
						} else {
							Fn224(m, e)
							a = m.M
						}
						t = *(*int32)(unsafe.Add(a, uint32(d)+4))
						u = *(*int32)(unsafe.Add(a, uint32(d)+8))
						if u == 0 {
						} else {
							v = u
							f = t
							for {
								H = *(*int32)(unsafe.Add(a, uint32(f)))
								if H != 0 {
								} else {
									g = *(*int32)(unsafe.Add(a, uint32(f+4)))
									I = m.G1
									J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
									if 0 < J {
										w = *(*int32)(unsafe.Add(a, uint32(g)))
										if 1073741823 < w {
										} else {
											x = w + -1
											*(*int32)(unsafe.Add(a, uint32(g))) = x
											if x != 0 {
											} else {
												m.Env.X_Py_Dealloc(m, g)
												a = m.M
											}
										}
									} else {
										Fn224(m, g)
										a = m.M
									}
								}
								y = v + -1
								if y != 0 {
									v = y
									f = f + 16
									continue
								}
								break
								break
							}
						}
						K = *(*int32)(unsafe.Add(a, uint32(d)))
						if K == 0 {
						} else {
							m.Env.Free(m, t)
							a = m.M
						}
						z = i + 1
						if z != q {
							i = z
							continue
						}
						break
						break
					}
				}
				m.Env.Free(m, p)
				a = m.M
			} else {
				if o == 0 {
				} else {
					Fn510(m, b+4)
					a = m.M
				}
			}
			A = *(*int32)(unsafe.Add(a, uint32(b)+68))
			B = *(*int32)(unsafe.Add(a, uint32(A)))
			*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
			if B != 1 {
			} else {
				Fn1374(m, b+68)
				a = m.M
			}
			C = h + 1
			if C != k {
				h = C
				continue
			}
			break
			break
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
	} else {
		m.Env.Free(m, j)
		a = m.M
	}
	return
}
func Fn1426(m *base.Module, l0 int32) {
	a := m.M
	var j, k, h, D, b, c, E, l, n, o, p, q, i, F, d, e int32
	var G, r, s, t, u, v, f, H, g, I, J, w, x, y, K, z int32
	var A, B, C, L int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
	} else {
		h = 0
		for {
			D = m.G1
			b = j + h*76
			c = *(*int32)(unsafe.Add(a, uint32(b)+56))
			E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
			if 0 < E {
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
			} else {
				Fn224(m, c)
				a = m.M
			}
			Fn510(m, b+32)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+28))
			if 1 < uint32(o) {
				p = *(*int32)(unsafe.Add(a, uint32(b)+8))
				q = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if q == 0 {
				} else {
					i = 0
					for {
						F = m.G1
						d = p + i*24
						e = *(*int32)(unsafe.Add(a, uint32(d)+12))
						G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
						if 0 < G {
							r = *(*int32)(unsafe.Add(a, uint32(e)))
							if 1073741823 < r {
							} else {
								s = r + -1
								*(*int32)(unsafe.Add(a, uint32(e))) = s
								if s != 0 {
								} else {
									m.Env.X_Py_Dealloc(m, e)
									a = m.M
								}
							}
						} else {
							Fn224(m, e)
							a = m.M
						}
						t = *(*int32)(unsafe.Add(a, uint32(d)+4))
						u = *(*int32)(unsafe.Add(a, uint32(d)+8))
						if u == 0 {
						} else {
							v = u
							f = t
							for {
								H = *(*int32)(unsafe.Add(a, uint32(f)))
								if H != 0 {
								} else {
									g = *(*int32)(unsafe.Add(a, uint32(f+4)))
									I = m.G1
									J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
									if 0 < J {
										w = *(*int32)(unsafe.Add(a, uint32(g)))
										if 1073741823 < w {
										} else {
											x = w + -1
											*(*int32)(unsafe.Add(a, uint32(g))) = x
											if x != 0 {
											} else {
												m.Env.X_Py_Dealloc(m, g)
												a = m.M
											}
										}
									} else {
										Fn224(m, g)
										a = m.M
									}
								}
								y = v + -1
								if y != 0 {
									v = y
									f = f + 16
									continue
								}
								break
								break
							}
						}
						K = *(*int32)(unsafe.Add(a, uint32(d)))
						if K == 0 {
						} else {
							m.Env.Free(m, t)
							a = m.M
						}
						z = i + 1
						if z != q {
							i = z
							continue
						}
						break
						break
					}
				}
				m.Env.Free(m, p)
				a = m.M
			} else {
				if o == 0 {
				} else {
					Fn510(m, b+4)
					a = m.M
				}
			}
			A = *(*int32)(unsafe.Add(a, uint32(b)+68))
			B = *(*int32)(unsafe.Add(a, uint32(A)))
			*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
			if B != 1 {
			} else {
				Fn1374(m, b+68)
				a = m.M
			}
			C = h + 1
			if C != k {
				h = C
				continue
			}
			break
			break
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
	} else {
		m.Env.Free(m, j)
		a = m.M
	}
	return
}
func Fn1430(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, f, l, y, z, A, g, n, B, C, d, h, o, D int32
	var p, E, q, F, G, i, H, r, j, s, k, I, c, t, u, J int32
	var K int32
	var L, e, N, O, P, Q, v int64
	w = m.G0
	b = w - 96
	m.G0 = b
	x = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	if f <= -1 {
		G = m.G0
		i = G - 16
		m.G0 = i
		if f != -1 {
			s = m.G1
			Fn217(m, s+205496, 125, s+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			H = m.G2
			r = 8
			j = m.G1
			*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(H+r)<<32 | base.I64_extend_i32_u(j+525876)
			Fn217(m, j+3861, i+r, j+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		l = m.G1
		*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0]))) = f + 1
		y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[1]))))
		if y == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		Fn315(m, b+16, z)
		a = m.M
		A = *(*int32)(unsafe.Add(a, uint32(b)+16))
		if A == 1 {
			N = *(*int64)(unsafe.Add(a, uint32(b)+48))
			*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
			O = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
			P = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
			Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
			k = m.G1
			I = m.G0
			c = I - 32
			m.G0 = c
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
			*(*int32)(unsafe.Add(a, uint32(c))) = k + 475994
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 492800
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 64
			t = m.G2
			v = 32
			u = 8
			*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(t+28)<<(uint(v)%64) | base.I64_extend_i32_u(c+u)
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(t+u)<<(uint(v)%64) | base.I64_extend_i32_u(c)
			J = m.G1
			Fn217(m, J+3518, c+16, k+497544)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			L = *(*int64)(unsafe.Add(a, uint32(b)+20))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
			g = m.G1
			n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
			B = int32(*(*uint8)(unsafe.Add(a, uint32(g+490212+n))))
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
			C = *(*int32)(unsafe.Add(a, uint32(g+597532+n<<2)))
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
			d = m.G2
			h = 8
			e = 32
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(d+h)<<(uint(e)%64) | base.I64_extend_i32_u(b+56)
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(d+167)<<(uint(e)%64) | base.I64_extend_i32_u(l0+h)
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(d+168)<<(uint(e)%64) | base.I64_extend_i32_u(l0+60)
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(d+132)<<(uint(e)%64) | base.I64_extend_i32_u(b+h)
			Fn214(m, b+64, g+53587, b+16)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+68))
			D = *(*int32)(unsafe.Add(a, uint32(b)+72))
			p = m.Env.PyUnicode_FromStringAndSize(m, o, D)
			a = m.M
			if p == 0 {
				K = m.G1
				Fn167(m, K+525588)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				E = *(*int32)(unsafe.Add(a, uint32(b)+64))
				if E == 0 {
				} else {
					m.Env.Free(m, o)
					a = m.M
				}
				q = m.G1
				F = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
				*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))) = F + -1
				m.G0 = b + 96
				return p
			}
		}
	}
}
func Fn1508(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, o, b, d, f, e, p, k, g, q, r, s, t, u, h, v int32
	var w, x, y, l, z, A, B, C, D, E, F, i, G, H, I, J int32
	var K, L, c int32
	var n int64
	j = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, j)
	a = m.M
	if p == j {
		goto d
	}
	c = 1
a:
	m.G0 = b + 32
	return c
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k&8388608 != 0 {
		goto e
	}
	g = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn1509(m, l0, l1)
	a = m.M
	if s == 0 {
		l = k
		goto b
	}
	c = g
	goto a
b:
	if l&8388608 != 0 {
		goto f
	}
	z = m.G1
	A = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, z+208740, 2)
	a = m.M
	if A == 0 {
		goto g
	}
	c = 1
	goto a
e:
	t = m.G1
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+75302, 2)
	a = m.M
	if u != 0 {
		c = 1
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 521948
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn1509(m, l0, b+16)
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
	l = base.I32_wrap_i64(n)
	goto b
c:
	K = m.G1
	L = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, K+209296, 1)
	a = m.M
	c = L
	goto a
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b
	H = Fn786(m, F, E, b+16, G+521948)
	a = m.M
	if H != 0 {
		c = i
		goto a
	}
	I = m.G1
	J = Fn840(m, b+16, I+75299, 2)
	a = m.M
	if J != 0 {
		c = i
		goto a
	}
	goto c
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = Fn786(m, B, C, d, f)
	a = m.M
	if D == 0 {
		goto c
	}
	c = 1
	goto a
}
func Fn1560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, f, d, h, e, p, q, r, s, t, u, v, w, i int32
	var j, x, y, z, A, B, C, D, g, E, F, G, H, k, l, I int32
	var J, K, L, N, O, P, b int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = m.G1
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+67126, 12)
	a = m.M
	if p != 0 {
		b = f
	} else {
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if q&128 != 0 {
			C = m.G1
			D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, C+75296, 3)
			a = m.M
			if D != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				E = m.G1
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				F = Fn840(m, c, E+67138, 3)
				a = m.M
				if F != 0 {
					b = g
				} else {
					G = m.G1
					H = Fn840(m, c, G+209496, 2)
					a = m.M
					if H != 0 {
						b = g
					} else {
						k = m.G1
						l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						I = *(*int32)(unsafe.Add(a, uint32(k+597640+l<<2)))
						J = int32(*(*uint8)(unsafe.Add(a, uint32(k+490248+l))))
						K = Fn840(m, c, I, J)
						a = m.M
						if K != 0 {
							b = g
						} else {
							L = m.G1
							N = Fn840(m, c, L+75299, 2)
							a = m.M
							if N != 0 {
								b = 1
							} else {
								O = m.G1
								P = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, O+208778, 1)
								a = m.M
								b = P
							}
						}
					}
				}
			}
		} else {
			r = m.G1
			s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75293, 3)
			a = m.M
			if s != 0 {
				b = f
			} else {
				t = m.G1
				u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+67138, 3)
				a = m.M
				if u != 0 {
					b = f
				} else {
					v = m.G1
					w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, v+209496, 2)
					a = m.M
					if w != 0 {
						b = f
					} else {
						i = m.G1
						j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
						x = *(*int32)(unsafe.Add(a, uint32(i+597628+j<<2)))
						y = int32(*(*uint8)(unsafe.Add(a, uint32(i+490244+j))))
						z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x, y)
						a = m.M
						if z != 0 {
							b = f
						} else {
							A = m.G1
							B = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, A+75474, 2)
							a = m.M
							b = B
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn1561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, p, h, f, d, i, e, q, r, s, t, u, v, w, x int32
	var j, k, y, z, A, B, C, D, E, g, F, G, H, I, l, n int32
	var J, K, L, N, O, P, Q, b int32
	o = m.G0
	c = o - 16
	m.G0 = c
	p = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+67126, 12)
	a = m.M
	if q != 0 {
		b = f
	} else {
		r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if r&128 != 0 {
			D = m.G1
			E = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, D+75296, 3)
			a = m.M
			if E != 0 {
				b = f
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
				*(*int32)(unsafe.Add(a, uint32(c))) = d
				g = 1
				*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(g)
				F = m.G1
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
				G = Fn840(m, c, F+67138, 3)
				a = m.M
				if G != 0 {
					b = g
				} else {
					H = m.G1
					I = Fn840(m, c, H+209496, 2)
					a = m.M
					if I != 0 {
						b = g
					} else {
						l = m.G1
						n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
						J = *(*int32)(unsafe.Add(a, uint32(l+597664+n<<2)))
						K = int32(*(*uint8)(unsafe.Add(a, uint32(l+490256+n))))
						L = Fn840(m, c, J, K)
						a = m.M
						if L != 0 {
							b = g
						} else {
							N = m.G1
							O = Fn840(m, c, N+75299, 2)
							a = m.M
							if O != 0 {
								b = 1
							} else {
								P = m.G1
								Q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, P+208778, 1)
								a = m.M
								b = Q
							}
						}
					}
				}
			}
		} else {
			s = m.G1
			t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75293, 3)
			a = m.M
			if t != 0 {
				b = f
			} else {
				u = m.G1
				v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, u+67138, 3)
				a = m.M
				if v != 0 {
					b = f
				} else {
					w = m.G1
					x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+209496, 2)
					a = m.M
					if x != 0 {
						b = f
					} else {
						j = m.G1
						k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
						y = *(*int32)(unsafe.Add(a, uint32(j+597652+k<<2)))
						z = int32(*(*uint8)(unsafe.Add(a, uint32(j+490252+k))))
						A = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y, z)
						a = m.M
						if A != 0 {
							b = f
						} else {
							B = m.G1
							C = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, B+75474, 2)
							a = m.M
							b = C
						}
					}
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn1704(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, w, d, l, e, x, y, z, A, B, f, n, C, o, b, D int32
	var g, c, E, F, G, p, H, q, h, I, r, s, J, K, i, t int32
	var u, j, v int32
	var L, N, O, P, Q, R, S, T int64
	k = 0
	w = m.G0
	d = w - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	l = m.Env.PyDict_GetItemRef(m, l1, l2, d+12)
	a = m.M
	if l < k {
		goto b
	}
	if l != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = d + 64
	return
d:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if F < 0 {
		goto f
	}
	G = m.G35
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < p {
		goto g
	}
	H = m.G35
	*(*int32)(unsafe.Add(a, uint32(H))) = p + 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
h:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto d
	}
	I = m.G35
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J + 526564
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	j = K
i:
	if 1073741823 < j {
		goto a
	}
	v = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto j
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if z == 2 {
		goto k
	}
	Fn187(m, d+63)
	a = m.M
k:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if y == B {
		goto e
	}
	f = d + 24
	n = 0
	C = m.G0
	o = 48
	b = C - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(D)
	Fn3039(m, b+36, b+47)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	m.G0 = b + o
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = d + 24
	Q = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	goto a
j:
	Fn189(m, d+24)
	a = m.M
	goto l
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		u = i
		goto m
	}
	t = i + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	u = t
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	j = u
	goto i
}
func Fn1707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, w, d, l, e, x, y, z, A, B, f, n, C, o, b, D int32
	var g, c, E, F, G, p, H, q, h, I, r, s, J, K, i, t int32
	var u, j, v int32
	var L, N, O, P, Q, R, S, T int64
	k = 0
	w = m.G0
	d = w - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	l = m.Env.PyDict_GetItemRef(m, l1, l2, d+12)
	a = m.M
	if l < k {
		goto b
	}
	if l != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = d + 64
	return
d:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if F&16 != 0 {
		goto f
	}
	G = m.G6
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < p {
		goto g
	}
	H = m.G6
	*(*int32)(unsafe.Add(a, uint32(H))) = p + 1
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
h:
	h = m.Env.Malloc(m, int32(8))
	a = m.M
	if h == 0 {
		goto d
	}
	I = m.G6
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J + 526564
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	j = K
i:
	if 1073741823 < j {
		goto a
	}
	v = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto j
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if z == 2 {
		goto k
	}
	Fn187(m, d+63)
	a = m.M
k:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if y == B {
		goto e
	}
	f = d + 24
	n = 0
	C = m.G0
	o = 48
	b = C - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(D)
	Fn3039(m, b+36, b+47)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	m.G0 = b + o
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = d + 24
	Q = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	goto a
j:
	Fn189(m, d+24)
	a = m.M
	goto l
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		u = i
		goto m
	}
	t = i + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	u = t
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	j = u
	goto i
}
func Fn1731(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, d, j, o, p, q, r, B, e, s, c, k, g, C, D, E int32
	var F, G, h, t, H, u, b, I, v, w, i, J, f, l, x, K int32
	var L, N, y, z, n int32
	var O, P, Q, R, S, T, U, V, W int64
	A = m.G0
	d = A - 48
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(o) < uint32(q) {
		goto e
	}
	r = q
f:
	if uint32(r) <= uint32(j) {
		n = 0
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)+12))
	e = *(*int32)(unsafe.Add(a, uint32(B+j<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + 1
	k = m.Env.PyObject_Repr(m, e)
	a = m.M
	if k != 0 {
		goto c
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto h
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	if E == 2 {
		goto i
	}
	Fn187(m, d+47)
	a = m.M
i:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	if D == G {
		goto j
	}
	h = d + 8
	t = 0
	H = m.G0
	u = 48
	b = H - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(t)
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(I)
	Fn3039(m, b+36, b+47)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = R
	m.G0 = b + u
c:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if k != 0 {
		n = k
		goto b
	}
	i = d + 8
	S = *(*int64)(unsafe.Add(a, uint32(c)))
	if S == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if J == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x == 0 {
		goto l
	}
	m.T0[x].(func(*base.Module, int32))(m, l)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if K == 0 {
		goto a
	}
	m.Env.Free(m, l)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	T = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = W
	n = 0
b:
	m.G0 = d + 48
	return n
j:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = o
	goto f
h:
	Fn189(m, d+8)
	a = m.M
	goto c
k:
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	if !(0 < N) {
		Fn224(m, f)
		a = m.M
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn1739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, g, v, w, x, k, y, z, A, h, c, d, B, i, l int32
	var n, f, o, C, e, D, E, F, G, H, I, J, K, p, L, N int32
	var O, q, r, P, Q, s, t, j int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	u = m.G0
	b = u - 144
	m.G0 = b
	if l1 == 0 {
		goto f
	}
	g = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if v != 2 {
		goto g
	}
	k = g + 501708
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn963(m, b, y, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A == 0 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
j:
	j = 1
d:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	m.G0 = b + 144
	return
f:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(t)
	j = t
	goto d
g:
	w = m.G1
	x = Fn272(m, w+501704, b+84)
	a = m.M
	k = x
	goto h
i:
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == h {
		s = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = m.Env.PyUnicode_AsUTF8AndSize(m, c, b)
	a = m.M
	if d != 0 {
		goto l
	}
	Fn239(m, b+104)
	a = m.M
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(B)
	W = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	i = b + 112
	X = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n == 0 {
		goto e
	}
a:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if P != 0 {
		goto m
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	s = Q
k:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(s)
	j = h
	goto d
m:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	goto j
e:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
l:
	f = b + 40
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	C = m.G0
	e = C - 16
	m.G0 = e
	switch o + -3 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	case 3:
		goto p
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	K = m.G2
	p = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(K+p)<<32 | base.I64_extend_i32_u(e)
	L = m.G1
	Fn975(m, b+48, L+33930, e+p)
	a = m.M
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(N)
c:
	m.G0 = e + 16
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	goto e
q:
	O = 512
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(O)
	goto c
n:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if (I^25960|(J^120))&65535 == 0 {
		goto q
	}
	goto b
p:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if F^1702060386|(G^13366) != 0 {
		goto b
	}
	H = 256
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(H)
	goto c
o:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D != 946238581 {
		goto b
	}
	E = 0
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	goto c
}
func Fn1775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aQ, c, aR, aS, h, aT, aa, aU, aV, A, aW, ab, ac, ad, ae, af int32
	var B, g, ag, C, b, r, D, f, ah, aX, aY, ai, aZ, a0, a1, aj int32
	var a2, a3, ak, a4, a5, al, am, s, an, a6, a7, ao, a8, ap, aq, a9 int32
	var ba, ar, as, bb, bc, at, E, au, t, bd, F, av, aw, be, u, G int32
	var j, bf, ax, H, I, bg, ay, J, K, bh, az, L, N, bi, aA, O int32
	var P, bj, aB, aC, Q, bk, aD, bl, v, i, bm, aE, R, bn, aF, S int32
	var bo, aG, T, bp, aH, U, bq, aI, V, w, br, aJ, x, d, e, y int32
	var z, W, aK, aL, k, l, n, o, p, aM, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, q, bD, aN, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, X, bT int32
	var aO, aP, Y, Z, bU, bV, bW int64
	aQ = m.G0
	c = aQ - 32
	m.G0 = c
	if 4 < uint32(l2) {
		goto h
	}
	aR = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aR)
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aS)
c:
	m.G0 = c + 32
	return
h:
	h = 0
i:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	if aT == 58 {
		goto j
	}
	aa = h + 1
	if l2 != aa {
		h = aa
		goto i
	}
	aU = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aU)
	aV = 9
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aV)
	goto c
j:
	if 10 < uint32(h) {
		goto k
	}
	aO = 0
	if h == 0 {
		Z = aO
		goto l
	}
	aP = aO
	A = 0
m:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	ab = aW + -48
	if 9 < uint32(ab&255) {
		goto n
	}
	Y = aP*10 + base.I64_extend_i32_u(ab)&255
	ac = A + 1
	if h != ac {
		aP = Y
		A = ac
		goto m
	}
	if 2400000000 < Y {
		goto o
	}
	Z = Y
l:
	ad = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(c)+7)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(c))) = bV
	ae = 12
	af = h + 1
	B = l2 - af
	if uint32(B) <= uint32(ae) {
		goto p
	}
	if l3&1 != 0 {
		X = 25
		goto g
	}
	g = 15
	ag = 0
	C = ae
q:
	if C == 0 {
		goto r
	}
	base.MemoryCopy(m, c|3, l1+af, C)
r:
	b = c + 16
	r = 0
	D = g - r
	if uint32(D) < 5 {
		goto s
	}
	f = c + r
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((ah+-48)&255) < 10 {
		goto t
	}
	aX = 9
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aX)
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aY)
b:
	aN = 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bE != aN {
		goto u
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	X = bF
g:
	bT = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(X)
	goto c
k:
	bR = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bR)
	bS = 35
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bS)
	goto c
o:
	bP = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bP)
	bQ = 35
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bQ)
	goto c
n:
	bN = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bN)
	bO = 9
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bO)
	goto c
p:
	g = B + 3
	ag = l3
	C = B
	goto q
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(q)
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bD)
	goto b
v:
	bB = 24
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bB)
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bC)
	goto b
w:
	bz = 22
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bz)
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bA)
	goto b
x:
	bx = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bx)
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(by)
	goto b
s:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bv)
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bw)
	goto b
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if !(uint32((ai+-48)&255) < 10) {
		aZ = 9
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aZ)
		a0 = 1
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a0)
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if a1 != 58 {
		goto x
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if !(uint32((aj+-48)&255) < 10) {
		a2 = 10
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a2)
		a3 = 1
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a3)
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if !(uint32((ak+-48)&255) < 10) {
		a4 = 10
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a4)
		a5 = 1
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a5)
		goto b
	}
	al = ai + ah*10
	if 39 < uint32(al&255) {
		goto w
	}
	am = ak + aj*10
	if 75 < uint32(am&255) {
		goto y
	}
	s = 5
	if uint32(s) < uint32(g) {
		goto z
	}
	an = 0
	n = s
	o = an
	p = an
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(p)
	aM = -16
	bs = am + aM
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bs)
	bt = al + aM
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bu)
	goto b
z:
	ao = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+s))))
	if a8 != 58 {
		n = s
		o = ao
		p = ao
		goto f
	}
	ap = 6
	if uint32(g) <= uint32(ap) {
		goto A
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+ap))))
	if uint32((aq+-48)&255) < 10 {
		goto B
	}
A:
	a9 = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a9)
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ba)
	goto b
y:
	a6 = 23
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a6)
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a7)
	goto b
B:
	ar = 7
	if uint32(g) <= uint32(ar) {
		goto C
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c+ar))))
	if uint32((as+-48)&255) < 10 {
		goto D
	}
C:
	bb = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bb)
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bc)
	goto b
D:
	at = as + aq*10
	if 75 < uint32(at&255) {
		goto v
	}
	E = at + -16
	au = 0
	t = 8
	if uint32(g) <= uint32(t) {
		n = t
		o = au
		p = E
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c+t))))
	if bd&253 != 44 {
		n = t
		o = au
		p = E
		goto f
	}
	F = 9
	if ag&1 == 0 {
		goto E
	}
	av = 26
	aw = g + -9
	if aw == r {
		q = av
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c+F))))
	u = (be + -48) & 255
	if 9 < uint32(u) {
		q = av
		goto d
	}
	G = 1
	j = aw - r
	if j == G {
		d = G
		e = u
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	ax = (bf + -48) & 255
	if 9 < uint32(ax) {
		d = G
		e = u
		goto a
	}
	H = u*10 + ax
	I = 2
	if j == I {
		d = I
		e = H
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	ay = (bg + -48) & 255
	if 9 < uint32(ay) {
		d = I
		e = H
		goto a
	}
	J = H*10 + ay
	K = 3
	if j == K {
		d = K
		e = J
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	az = (bh + -48) & 255
	if 9 < uint32(az) {
		d = K
		e = J
		goto a
	}
	L = J*10 + az
	N = 4
	if j == N {
		d = N
		e = L
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	aA = (bi + -48) & 255
	if 9 < uint32(aA) {
		d = N
		e = L
		goto a
	}
	O = L*10 + aA
	P = 5
	if j == P {
		d = P
		e = O
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	aB = (bj + -48) & 255
	if 9 < uint32(aB) {
		d = P
		e = O
		goto a
	}
	aC = O*10 + aB
	Q = 6
	if j == Q {
		k = Q
		l = aC
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if 10 <= uint32((bk+-48)&255) {
		k = Q
		l = aC
		goto e
	}
	q = 25
	goto d
e:
	n = k + 9
	o = l
	p = E
	goto f
a:
	y = 10
	z = 6 - d
	W = 1
F:
	if z&1 == 0 {
		aL = W
		goto G
	}
	aK = W * y
	if z == 1 {
		goto H
	}
	aL = aK
G:
	y = y * y
	z = int32(uint32(z) >> 1)
	W = aL
	goto F
E:
	aD = 26
	if uint32(g) <= uint32(F) {
		q = aD
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c+F))))
	v = (bl + -48) & 255
	if 9 < uint32(v) {
		q = aD
		goto d
	}
	i = D + -9
	if i == 1 {
		d = 1
		e = v
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	aE = (bm + -48) & 255
	if !(uint32(aE) <= 9) {
		d = 1
		e = v
		goto a
	}
	R = v*10 + aE
	if i == 2 {
		d = 2
		e = R
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aF = (bn + -48) & 255
	if !(uint32(aF) <= 9) {
		d = 2
		e = R
		goto a
	}
	S = R*10 + aF
	if i == 3 {
		d = 3
		e = S
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	aG = (bo + -48) & 255
	if !(uint32(aG) <= 9) {
		d = 3
		e = S
		goto a
	}
	T = S*10 + aG
	if i == 4 {
		d = 4
		e = T
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aH = (bp + -48) & 255
	if !(uint32(aH) <= 9) {
		d = 4
		e = T
		goto a
	}
	U = T*10 + aH
	if i == 5 {
		d = 5
		e = U
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aI = (bq + -48) & 255
	if !(uint32(aI) <= 9) {
		d = 5
		e = U
		goto a
	}
	V = U*10 + aI
	if i == 6 {
		k = 6
		l = V
		goto e
	}
	w = 15
I:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	if 9 < uint32((br+-48)&255) {
		goto J
	}
	aJ = w + 1
	if D != aJ {
		w = aJ
		goto I
	}
	x = i
K:
	if 6 <= uint32(x) {
		k = x
		l = V
		goto e
	}
	d = x
	e = V
	goto a
J:
	x = w + -9
	goto K
H:
	k = d
	l = aK * e
	goto e
u:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(bG) < uint32(g) {
		X = aN
		goto g
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bK
	bM = base.I32_div_u_s(base.I32_wrap_i64(Z), int32(24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bM
	bW = base.I64_rem_s(Z, int64(24))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bH + bI*60 + (bJ+base.I32_wrap_i64(bW))*3600
	goto c
}
func Fn1781(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var am, e, u, v, w, an, x, y, i, j, ao, z, A, f, ap, B int32
	var k, C, aq, ar, D, E, F, G, l, H, as, at, o, I, p, au int32
	var av, aw, ax, J, K, a, L, N, O, P, Q, R, S, T, U, V int32
	var W, c, d, ay, az, aA, n, X, aB, Y, aC, Z, aa, aD, aE int32
	var ab, ac, ad, q, r, aF, g, ae, af, h, ag, ah, aG, ai, s, aH int64
	var aI, aj, ak, t, al int64
	am = m.G0
	e = am - 16
	m.G0 = e
	u = l3 & 255
	switch u {
	default:
		g = l1
		i = u
	case 1:
		goto f
	case 2:
		goto g
	}
c:
	j = i + l2
	if uint32(j) < uint32(i) {
		goto h
	}
	if 999999 < uint32(j) {
		goto i
	}
	A = j
	h = g
j:
	f = e + 4
	if h < -62167219200 {
		goto k
	}
	if 253402300799 < h {
		goto l
	}
	ag = h + 62167219200
	ah = base.I64_div_u_s(ag, int64(31536000))
	aG = base.I64_div_u_s(ag, int64(86400))
	if h < -62135683200 {
		aj = 0
		goto m
	}
	ai = -1
	s = ah + ai
	aH = base.I64_div_u_s(s, int64(100))
	aI = base.I64_div_u_s(s, int64(400))
	aj = int64(uint64(s)>>2) - aH + aI ^ ai
m:
	ap = base.I32_rem_u_s(base.I32_wrap_i64(aG), int32(365))
	B = base.I32_wrap_i64(aj + base.I64_extend_i32_u(ap))
	k = base.I32_wrap_i64(ah)
	C = k & 65535
	aq = base.I32_rem_u_s(C, int32(100))
	if aq == 0 {
		goto n
	}
	D = k & 3
o:
	E = B + 1
	if 32767 <= uint32(B&65535) {
		goto p
	}
	J = base.B2i32(D == 0)
	K = k
	a = E
q:
	if J != 0 {
		goto r
	}
	L = a & 65535
	if uint32(L) < 32 {
		goto s
	}
	if uint32(L) < 60 {
		goto t
	}
	N = a & 65535
	if uint32(N) < 91 {
		goto u
	}
	if uint32(N) < 121 {
		goto v
	}
	O = a & 65535
	if uint32(O) < 152 {
		goto w
	}
	if uint32(O) < 182 {
		goto x
	}
	P = a & 65535
	if uint32(P) < 213 {
		goto y
	}
	if uint32(P) < 244 {
		goto z
	}
	Q = a & 65535
	if uint32(Q) < 274 {
		goto A
	}
	if uint32(Q) < 305 {
		goto B
	}
	if uint32(a&65535) < 335 {
		goto C
	}
	c = 786432
	d = a + -78
a:
	ak = 86400
	t = base.I64_rem_s(h, ak)
	if t < 0 {
		goto D
	}
	al = t
E:
	*(*uint32)(unsafe.Add(b, uint32(f)+8)) = uint32(al)
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = d<<24 | c | K&65535
	ay = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(ay)
d:
	az = int32(*(*uint8)(unsafe.Add(b, uint32(e)+4)))
	if az == 0 {
		goto F
	}
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(e)+5)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(aA)
b:
	m.G0 = e + 16
	return
f:
	r = base.I64_rem_s(l1, int64(1000))
	x = base.I32_wrap_i64(r) * 1000
	if r < 0 {
		goto G
	}
	y = x
H:
	aF = base.I64_div_s(l1, int64(1000))
	g = r>>63 + aF
	i = y
	goto c
g:
	if -1 < l1 {
		ab = l1
		goto I
	}
	if l1 == int64(-9223372036854775807-1) {
		goto J
	}
	ab = 0 - l1
I:
	if uint64(ab) < 20000000001 {
		g = l1
		i = 0
		goto c
	}
	ac = 1000
	ad = base.I64_div_s(l1, ac)
	q = l1 - ad*ac
	v = base.I32_wrap_i64(q) * 1000
	if q < 0 {
		goto K
	}
	w = v
L:
	g = q>>63 + ad
	i = w
	goto c
J:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	an = 37
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(an)
	goto b
K:
	w = v + 1000000
	goto L
G:
	y = x + 1000000
	goto H
M:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	aE = 39
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(aE)
	goto b
i:
	z = base.I32_div_u_s(j, int32(1000000))
	ae = base.I64_extend_i32_u(z)
	af = g + ae
	if base.B2i32(ae < 0)^base.B2i32(af < g) != 0 {
		goto M
	}
	A = j - z*1000000
	h = af
	goto j
h:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	ao = 39
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(ao)
	goto b
l:
	aw = 38
	*(*uint8)(unsafe.Add(b, uint32(f)+1)) = uint8(aw)
	ax = 1
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(ax)
	goto d
k:
	au = 37
	*(*uint8)(unsafe.Add(b, uint32(f)+1)) = uint8(au)
	av = 1
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(av)
	goto d
n:
	ar = base.I32_rem_u_s(C, int32(400))
	D = ar
	goto o
p:
	F = k
	G = E
N:
	l = F + -1
	H = l & 65535
	as = base.I32_rem_u_s(H, int32(100))
	if as == 0 {
		goto O
	}
	o = l & 3
P:
	if o != 0 {
		goto Q
	}
	I = 366
R:
	p = base.I32_extend16_s(I + G)
	if p < 1 {
		F = l
		G = p
		goto N
	}
	J = base.B2i32(o == 0)
	K = l
	a = p
	goto q
O:
	at = base.I32_rem_u_s(H, int32(400))
	o = at
	goto P
Q:
	I = 365
	goto R
S:
	c = 655360
	d = a + -18
	goto a
T:
	c = 589824
	d = a + 12
	goto a
U:
	c = 524288
	d = a + 43
	goto a
V:
	c = 458752
	d = a + 74
	goto a
W:
	c = 393216
	d = a + 104
	goto a
X:
	c = 327680
	d = a + -121
	goto a
Y:
	c = 262144
	d = a + -91
	goto a
Z:
	c = 196608
	d = a + -60
	goto a
aa:
	c = 131072
	d = a + -31
	goto a
ab:
	c = 65536
	d = a
	goto a
B:
	c = 655360
	d = a + -17
	goto a
A:
	c = 589824
	d = a + 13
	goto a
z:
	c = 524288
	d = a + 44
	goto a
y:
	c = 458752
	d = a + 75
	goto a
x:
	c = 393216
	d = a + 105
	goto a
w:
	c = 327680
	d = a + -120
	goto a
v:
	c = 262144
	d = a + -90
	goto a
u:
	c = 196608
	d = a + -59
	goto a
t:
	c = 131072
	d = a + -31
	goto a
s:
	c = 65536
	d = a
	goto a
e:
	c = 720896
	d = W
	goto a
r:
	R = a & 65535
	if uint32(R) < 32 {
		goto ab
	}
	if uint32(R) < 61 {
		goto aa
	}
	S = a & 65535
	if uint32(S) < 92 {
		goto Z
	}
	if uint32(S) < 122 {
		goto Y
	}
	T = a & 65535
	if uint32(T) < 153 {
		goto X
	}
	if uint32(T) < 183 {
		goto W
	}
	U = a & 65535
	if uint32(U) < 214 {
		goto V
	}
	if uint32(U) < 245 {
		goto U
	}
	V = a & 65535
	if uint32(V) < 275 {
		goto T
	}
	if uint32(V) < 306 {
		goto S
	}
	if uint32(a&65535) < 336 {
		goto ac
	}
	c = 786432
	d = a + -79
	goto a
C:
	W = a + -48
	goto e
ac:
	W = a + -49
	goto e
D:
	al = t + ak
	goto E
F:
	n = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if 86399 < uint32(n) {
		X = 39
		goto ad
	}
	if l4 != 2 {
		goto ae
	}
	X = l5
ad:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(b, uint32(l0)+4)) = uint8(X)
	goto b
ae:
	aB = *(*int32)(unsafe.Add(b, uint32(e)+8))
	*(*int32)(unsafe.Add(b, uint32(l0)+16)) = aB
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l5
	*(*int32)(unsafe.Add(b, uint32(l0))) = l4
	Y = 60
	aC = base.I32_rem_u_s(n, Y)
	*(*uint8)(unsafe.Add(b, uint32(l0)+14)) = uint8(aC)
	Z = 3600
	aa = base.I32_div_u_s(n, Z)
	*(*uint8)(unsafe.Add(b, uint32(l0)+12)) = uint8(aa)
	aD = base.I32_div_u_s((n-aa*Z)&65535, Y)
	*(*uint8)(unsafe.Add(b, uint32(l0)+13)) = uint8(aD)
	goto b
}
func Fn1795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var I, e, J, l, n, o, p, q, r, c, g, K, s, L, h, i int32
	var t, N, u, v, w, x, y, j, k, O, z int32
	var A, B, C, D, d, f, P, E, F, G, H, a int64
	_ = L
	I = m.G0
	e = I - 16
	m.G0 = e
	if 1 < uint32(l2) {
		goto g
	}
	if l2 != 0 {
		goto b
	}
	a = 0
a:
	*(*int64)(unsafe.Add(b, uint32(l0))) = a
	m.G0 = e + 16
	return
c:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	s = K + -48
	if uint32(s&255) <= 9 {
		goto h
	}
	a = 0
	goto a
d:
	q = n
	r = 0
	c = o
	g = p
	goto c
b:
	n = l1
	o = l2 + -1
	p = l1 + 1
	goto d
g:
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	switch J + -43 {
	case 0:
	default:
		goto b
	case 2:
		goto i
	}
	n = l1 + 1
	o = l2 + -2
	p = l1 + 2
	goto d
i:
	l = 1
	q = l1 + l
	r = l
	c = l2 + -2
	g = l1 + 2
	goto c
h:
	A = base.I64_extend_i32_u(s) & 255
	L = base.B2i32(17 < uint32(c))
	if 17 < uint32(c) {
		goto j
	}
	h = c
k:
	if h == 0 {
		D = A
		goto e
	}
	i = g
	t = h
	B = A
l:
	N = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	u = N + -48
	if uint32(u&255) <= 9 {
		goto m
	}
	a = 0
	goto a
e:
	if 17 < uint32(c) {
		goto n
	}
	w = 1
o:
	x = c + -18
	if uint32(c) < uint32(x) {
		goto p
	}
	y = x
q:
	j = y
	k = w
	d = D
r:
	if j == 0 {
		goto s
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	z = O + -48
	if uint32(z&255) <= 9 {
		goto t
	}
	a = 0
	goto a
j:
	h = 18
	goto k
u:
	D = C
	goto e
m:
	C = B*10 + base.I64_extend_i32_u(u)&255
	v = t + -1
	if v != 0 {
		i = i + 1
		t = v
		B = C
		goto l
	}
	goto u
n:
	w = g + 18
	goto o
p:
	y = 0
	goto q
s:
	if r != 0 {
		goto v
	}
	G = 0
	if G <= d {
		H = d
		goto f
	}
	a = G
	goto a
t:
	f = 0
	m.Env.X__multi3(m, e, d, f, int64(10), f)
	b = m.M
	P = *(*int64)(unsafe.Add(b, uint32(e)+8))
	if P != f {
		a = f
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(e)))
	F = E + base.I64_extend_i32_u(z)&255
	if uint64(E) <= uint64(F) {
		j = j + -1
		k = k + 1
		d = F
		goto r
	}
	a = f
	goto a
f:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = H
	a = 1
	goto a
v:
	if 9223372036854775808 < uint64(d) {
		a = 0
		goto a
	}
	H = 0 - d
	goto f
}
func Fn1903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, g, h, t, i, c, u, j, e, k, l, v, n, w, x int32
	var y, d, z int32
	var A, B, C, D, E, f, o, p, q, r, F, G, H, I int64
	s = m.G0
	b = s - 112
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if g == 2 {
		goto e
	}
	h = g
f:
	Fn1814(m, b, l2, h&1)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == -1 {
		goto g
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
b:
	m.G0 = b + 112
	return
e:
	h = l1
	goto f
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch u {
	default:
	case 1:
		goto h
	case 2:
		j = i
		goto c
	}
d:
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c < 0 {
		goto i
	}
	k = 2
j:
	switch k {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		d = e
		goto a
	}
	l = m.Env.PyLong_FromLongLong(m, f)
	a = m.M
	if l != 0 {
		d = l
		goto a
	}
	v = m.G1
	Fn167(m, v+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(j)
	goto d
h:
	if i&255 != 0 {
		goto d
	}
	j = 0
	goto c
m:
	o = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = r
	F = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = q
	G = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = p
	H = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = o
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = I
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn459(m, b+72, b+40)
	a = m.M
	if c == 0 {
		goto n
	}
	m.Env.Free(m, e)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x != 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = y
	goto a
k:
	n = m.Env.PyLong_FromUnsignedLongLong(m, f)
	a = m.M
	if n != 0 {
		d = n
		goto a
	}
	w = m.G1
	Fn167(m, w+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k = c ^ -2147483648
	goto j
}
func Fn1925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, e, q, r, s, t, u, f, c, v, g, h, d, i, j int32
	var w int32
	var k, l, n, o, x, y, z, A int64
	p = m.G0
	b = p - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 13
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 55250
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e + 55263
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 95
	if q != 2 {
		goto b
	}
	r = m.G1
	f = r + 604600
c:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == v {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g == 0 {
		goto e
	}
	Fn1891(m, l0, g+8, l2, l3)
	a = m.M
a:
	m.G0 = b + 96
	return
f:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = o
	x = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = k
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = A
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	goto a
b:
	s = m.G1
	Fn453(m, b+48, s+604596, b)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = u
	goto c
e:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
h:
	j = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 2147483710
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto a
}
func Fn1938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, k, f, u, v, w, x, y, g, l, z, n, c, A int32
	var h, B, o, e, C, i, j, d, p, q, r int32
	var D, E, F, G, H, I, J, K, L, N, O, P int64
	s = m.G0
	b = s - 96
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = m.Env.PyObject_IsInstance(m, l2, t)
	a = m.M
	if -1 < k {
		goto c
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto d
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	if w == 2 {
		goto e
	}
	Fn187(m, b+95)
	a = m.M
e:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if v == y {
		goto f
	}
	g = b + 56
	l = 0
	z = m.G0
	n = 48
	c = z - n
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(l)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(A)
	Fn3039(m, c+36, c+47)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	m.G0 = c + n
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = b + 56
	H = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = I
	J = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = K
	L = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = N
	O = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = P
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B
a:
	m.G0 = b + 96
	return
h:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = 1
	if k == o {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		j = o
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = m.Env.Malloc(m, e)
	a = m.M
	if i == 0 {
		goto i
	}
	if e == 0 {
		j = i
		goto b
	}
	base.MemoryCopy(m, i, C, e)
	j = i
b:
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 1
k:
	q = -1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
d:
	Fn189(m, b+56)
	a = m.M
	goto g
j:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	goto a
}
func Fn2048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, x, y, i, o, z, j, b, p, f, g, q, r, k, A, c int32
	var l, s, B, t, n, C, D, E, F, u, G, h, d, v, w int32
	var H, I, J, K, L, N, O, P, Q, R int64
	if l3 == 0 {
		goto g
	}
	e = m.Env.Malloc(m, l3)
	a = m.M
	if e != 0 {
		goto h
	}
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.Env.Free(m, e)
	a = m.M
	return
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	if l3 == w {
		goto a
	}
	m.Env.Free(m, i)
	a = m.M
	return
j:
	Fn194(m, 8, 48)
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
l:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j == 0 {
		goto b
	}
	b = o + 56
	p = j * 72
m:
	if l3 == 0 {
		g = 1
		goto d
	}
	f = m.Env.Malloc(m, l3)
	a = m.M
	if f == 0 {
		goto k
	}
	if l3 == 0 {
		g = f
		goto d
	}
	base.MemoryCopy(m, f, i, l3)
	g = f
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == -1 {
		goto n
	}
	r = b + 8
	k = *(*int32)(unsafe.Add(a, uint32(r)))
	if k != q {
		goto e
	}
	A = m.G0
	c = A - 16
	m.G0 = c
	l = 4
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = s << 1
	if uint32(l) < uint32(t) {
		goto o
	}
	n = l
p:
	Fn259(m, c+l, s, B, n, 8, 16)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != 1 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, D, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if l3 == 0 {
		goto r
	}
	base.MemoryCopy(m, e, l2, l3)
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y != 0 {
		goto i
	}
	i = e
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x != 0 {
		goto l
	}
	i = 1
	goto c
f:
	v = p + -72
	if v != 0 {
		b = b + 72
		p = v
		goto m
	}
	goto b
n:
	d = m.Env.Malloc(m, int32(48))
	a = m.M
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(r))) = k + 1
	u = 4
	G = *(*int32)(unsafe.Add(a, uint32(b+u)))
	h = G + k<<(uint(u)%32)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto f
o:
	n = t
	goto p
q:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	m.G0 = c + 16
	goto e
}
func Fn2090(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, i, h, u, j, k, l, n, v, w, o, e, g, x, p int32
	var y, z, q, A, B, C, r, D, d, E, b, f, s, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U int64
	t = m.G0
	c = t - 48
	m.G0 = c
	i = m.G1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))))
	if v != 3 {
		goto b
	}
	q = i + 511776
c:
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	B = m.G8
	Fn222(m, c+8, B, A)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if C != 1 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if n == 0 {
		goto e
	}
	m.Env.Free(m, l)
	a = m.M
e:
	if uint32(h) < 2 {
		goto a
	}
	switch h + -2 {
	default:
	case 1:
		goto f
	}
	r = m.G1
	D = m.G0
	d = D - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 474617
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r + 595524
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	H = m.G1
	Fn225(m, c+16, H+41794, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G0
	o = 16
	e = w - o
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g + 512628
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g + 68004
	x = m.G2
	p = 4
	Fn196(m, c+8, g+511736, x+p, g+41794, 3, e+p)
	a = m.M
	m.G0 = e + o
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = z
	goto c
a:
	m.G0 = c + 48
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	f = l1 + 24
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	s = l1 + 85
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = F
	G = *(*int32)(unsafe.Add(a, uint32(s)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto a
f:
	if k == 0 {
		goto a
	}
	m.Env.Free(m, j)
	a = m.M
	goto a
}
func Fn2130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, g, h, t, i, c, u, j, e, k, l, v, n, w, x int32
	var y, d, z int32
	var A, B, C, D, E, f, o, p, q, r, F, G, H, I int64
	s = m.G0
	b = s - 112
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if g == 2 {
		goto e
	}
	h = g
f:
	Fn2205(m, b, l2, h&1)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == -1 {
		goto g
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
b:
	m.G0 = b + 112
	return
e:
	h = l1
	goto f
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch u {
	default:
	case 1:
		goto h
	case 2:
		j = i
		goto c
	}
d:
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c < 0 {
		goto i
	}
	k = 2
j:
	switch k {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		d = e
		goto a
	}
	l = m.Env.PyLong_FromLongLong(m, f)
	a = m.M
	if l != 0 {
		d = l
		goto a
	}
	v = m.G1
	Fn167(m, v+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(j)
	goto d
h:
	if i&255 != 0 {
		goto d
	}
	j = 0
	goto c
m:
	o = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = r
	F = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = q
	G = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = p
	H = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = o
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = I
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn459(m, b+72, b+40)
	a = m.M
	if c == 0 {
		goto n
	}
	m.Env.Free(m, e)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x != 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = y
	goto a
k:
	n = m.Env.PyLong_FromUnsignedLongLong(m, f)
	a = m.M
	if n != 0 {
		d = n
		goto a
	}
	w = m.G1
	Fn167(m, w+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k = c ^ -2147483648
	goto j
}
func Fn2171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, c, e, k, d, f int32
	var l, n, o, p, g, q, r, s, t, u, v, w, x, y, z, A int64
	var B, C int64
	h = m.G0
	b = h - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1873(m, l0, i+8, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == -1 {
	} else {
		l = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
		o = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
		p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
		g = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
		if base.I32_wrap_i64(g) != 3 {
			u = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
			v = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
			w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
			x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
			y = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
			k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
			switch k {
			default:
			case 1:
				*(*int32)(unsafe.Add(a, uint32(l0))) = 2
				Fn1261(m, b+48)
				a = m.M
			case 2:
				Fn2080(m, b+88, l1, 0, l0, l3)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+92))
				f = *(*int32)(unsafe.Add(a, uint32(b)+88))
				if f == -1 {
					if d == 0 {
					} else {
						Fn1261(m, l0)
						a = m.M
						*(*int32)(unsafe.Add(a, uint32(l0))) = -1
						*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
					}
				} else {
					z = *(*int64)(unsafe.Add(a, uint32(b)+120))
					*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
					A = *(*int64)(unsafe.Add(a, uint32(b)+112))
					*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
					B = *(*int64)(unsafe.Add(a, uint32(b)+104))
					*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
					C = *(*int64)(unsafe.Add(a, uint32(b)+96))
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
					*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
					*(*int32)(unsafe.Add(a, uint32(l0))) = f
					Fn1261(m, b+48)
					a = m.M
				}
			}
		} else {
			Fn2080(m, b+88, l1, 0, l0, l3)
			a = m.M
			c = *(*int32)(unsafe.Add(a, uint32(b)+92))
			e = *(*int32)(unsafe.Add(a, uint32(b)+88))
			if e == -1 {
				if c == 0 {
				} else {
					Fn1261(m, l0)
					a = m.M
					*(*int32)(unsafe.Add(a, uint32(l0))) = -1
					*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				}
			} else {
				q = *(*int64)(unsafe.Add(a, uint32(b)+120))
				*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
				r = *(*int64)(unsafe.Add(a, uint32(b)+112))
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
				s = *(*int64)(unsafe.Add(a, uint32(b)+104))
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
				t = *(*int64)(unsafe.Add(a, uint32(b)+96))
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				*(*int32)(unsafe.Add(a, uint32(l0))) = e
				Fn1261(m, b+8)
				a = m.M
			}
		}
	}
	m.G0 = b + 128
	return
}
func Fn2230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, Q, r, s, t, u, i, v, w, x, g, y, z, e, A int32
	var B, f, j, k, R, S, h, T, U, C, D, E, V, c, l, F int32
	var n, G, W, H, o, p, X, Y, Z, aa, ab, q, I, J, ac, K int32
	var L, N, d, O int32
	var ad, ae, af, ag int64
	P = m.G0
	b = P - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + l1
	Fn2246(m, b+24, b+4)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q != -1 {
		goto c
	}
	r = 0
	K = r
	L = 8
	N = r
d:
	d = m.Env.Malloc(m, int32(20))
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
		*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
		m.G0 = b + 64
		return d
	}
	Fn2748(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn194(m, 8, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	O = m.G1
	Fn217(m, O+202154, 35, O+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = s - t
	i = int32(uint32(u)>>2) + base.B2i32(u&3 != 0)
	if 268435454 < uint32(i) {
		goto a
	}
	v = 3
	if uint32(v) < uint32(i) {
		goto f
	}
	w = v
g:
	x = w + 1
	g = x << 4
	if 2147483641 <= uint32(g) {
		goto a
	}
	y = 0
	if g == y {
		e = 8
		A = y
		goto h
	}
	z = m.Env.Malloc(m, g)
	a = m.M
	if z == 0 {
		goto e
	}
	e = z
	A = x
h:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e))) = ae
	B = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	f = B
	j = 16
	k = e
i:
	Fn2246(m, b+48, b+40)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if R == -1 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != S {
		q = k
		goto b
	}
	h = b + 12
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	C = T - U
	D = int32(uint32(C)>>2) + base.B2i32(C&3 != 0) + 1
	E = 16
	V = m.G0
	c = V - E
	m.G0 = c
	l = D + f
	if uint32(D) <= uint32(l) {
		goto k
	}
	F = 0
	Fn257(m, F, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = i
	goto g
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = f
	L = k
	N = ac
	goto d
b:
	I = q + j
	af = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(I))) = ag
	J = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	f = J
	j = j + 16
	k = q
	goto i
l:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = ab
	goto b
k:
	n = 4
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = G << 1
	if uint32(l) < uint32(H) {
		goto m
	}
	o = l
n:
	if uint32(o) < uint32(n) {
		goto o
	}
	p = o
p:
	Fn259(m, c+n, G, W, p, 8, E)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X != 1 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, Y, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	o = H
	goto n
o:
	p = n
	goto p
q:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
	m.G0 = c + 16
	goto l
}
func Fn2238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, C, l, e, D, E, n, F, f, G, c, H, o, p, i, q int32
	var I, g, r, J, d, h, s, t, u, K, v, L, w, x, y, z int32
	var A, B, N, b, O, j, P int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l
f:
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if E != D+304 {
		goto g
	}
	n = e
h:
	F = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if f != 0 {
		goto i
	}
	o = 0
	p = F + 304
j:
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if o != 0 {
		g = i
		goto b
	}
	if i == 0 {
		q = p
		goto c
	}
	g = i
b:
	if g != 0 {
		j = g
		goto d
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	d = J
k:
	if d != -1 {
		goto l
	}
	j = 0
d:
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0]))) = C
	return j
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if r != 0 {
		e = r
		goto f
	}
	goto e
c:
	I = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	g = I
	goto b
m:
	if c == 0 {
		goto e
	}
	q = c
	goto c
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if H&2 != 0 {
		goto m
	}
	o = base.B2i32(c == 0)
	p = c
	goto j
i:
	G = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(f)+92))
	if c == G+304 {
		n = f
		goto h
	}
	goto n
o:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if t == 0 {
		goto p
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, K, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if L == 2 {
		b = 0
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if w == 0 {
		goto q
	}
	x = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	if x != 0 {
		b = x
		goto a
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if y == 0 {
		goto r
	}
	z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, y, l2)
	a = m.M
	if z != 0 {
		b = z
		goto a
	}
r:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if B == A {
		b = A
		goto a
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	b = N
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = O + -1
	j = b
	goto d
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if h == d {
		goto s
	}
	s = h
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = s
	if h != d {
		d = h
		goto k
	}
	goto o
s:
	s = d + 1
	goto t
}
func Fn2239(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, z, i, n, A, B, d, e, o, f, C, p, q, r, D int32
	var E, g, F, G, h, s, H, I, j, J, t, k, u, l, K, c int32
	var v, w, L int32
	var N, O, x int64
	y = m.G0
	b = y - 48
	m.G0 = b
	z = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	if i <= -1 {
		goto c
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0]))) = i + 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[1]))))
	if A == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	d = B
e:
	if d == -1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if e == d {
		goto g
	}
	o = e
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = o
	if e != d {
		d = e
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	if f == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 2
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = C + -1
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		h = l0
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		h = l0
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	h = l0
a:
	s = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0]))) = H + -1
	m.G0 = b + 48
	return h
i:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	l = m.G1
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	v = m.G2
	x = 32
	w = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(v+28)<<(uint(x)%64) | base.I64_extend_i32_u(c+w)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(v+w)<<(uint(x)%64) | base.I64_extend_i32_u(c)
	L = m.G1
	Fn217(m, L+3518, c+16, l+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G0
	j = I - 16
	m.G0 = j
	if i != -1 {
		goto k
	}
	J = m.G2
	t = 8
	k = m.G1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(J+t)<<32 | base.I64_extend_i32_u(k+525876)
	Fn217(m, k+3861, j+t, k+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	D = Fn439(m, b+28, r+206518, 24)
	a = m.M
	if D != 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	G = m.G2
	Fn190(m, g, 12, G+59)
	a = m.M
	h = 0
	goto a
g:
	o = d + 1
	goto h
k:
	u = m.G1
	Fn217(m, u+205496, 125, u+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, d, r, f, s, j, g, t, k, u, c, h, l, v, n int32
	var o, p, w, x, y, e, i int32
	q = m.G0
	b = q - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == r {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if -1 < base.I32_extend8_s(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	j = s & 63
	g = f & 31
	if 223 < uint32(f) {
		goto f
	}
	c = g<<6 | j
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(c) < 128 {
		n = c
		goto c
	}
	h = c&63 | -128
	l = int32(uint32(c) >> 6)
	if 2048 <= uint32(c) {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	v = l | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(v)
	e = 2
a:
	i = m.Env.Malloc(m, e)
	a = m.M
	if i == 0 {
		goto h
	}
	if e == 0 {
		goto i
	}
	base.MemoryCopy(m, i, b+12, e)
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483643
j:
	m.G0 = b + 16
	return
h:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto j
g:
	o = int32(uint32(c) >> 12)
	p = l&63 | -128
	if 65535 < uint32(c) {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(p)
	w = o | 224
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(w)
	e = 3
	goto a
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	e = 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	n = f
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 3
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	k = j<<6 | t&63
	if !(240 <= uint32(f)) {
		c = k | g<<12
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	c = k<<6 | u&63 | g<<18&1835008
	goto b
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(p)
	x = o&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(x)
	y = int32(uint32(c)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(y)
	e = 4
	goto a
}
func Fn2262(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, d, e, h, x, j, i, k, l, y, f, b, c, n, z, A int32
	var o, p, q, r, s, B, g, C, t, u, v int32
	var D, E, F, G, H, I, J, K, L, N, O, P int64
	w = m.G0
	d = w - 48
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 29826162 <= uint32(e) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		goto c
	}
	q = 0
	r = 8
d:
	if x == 0 {
		goto e
	}
	m.Env.Free(m, h)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	B = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	if s < C {
		goto f
	}
	Fn224(m, g)
	a = m.M
a:
	m.G0 = d + 48
	return
g:
	Fn194(m, 8, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	v = m.G1
	Fn217(m, v+202154, 35, v+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = e * 72
	i = m.Env.Malloc(m, j)
	a = m.M
	if i == 0 {
		goto g
	}
	k = 56
	l = e * k
	y = base.I32_div_u_s(l+-56, k)
	f = d + 8
	b = i
	c = h
h:
	D = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	n = 40
	z = *(*int32)(unsafe.Add(a, uint32(c+n)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	I = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b+8))) = I
	J = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = J
	K = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b+n))) = K
	L = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = L
	N = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = N
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = O
	A = *(*int32)(unsafe.Add(a, uint32(c+52)))
	*(*int32)(unsafe.Add(a, uint32(b+64))) = A
	o = 56
	P = *(*int64)(unsafe.Add(a, uint32(c+44)))
	*(*int64)(unsafe.Add(a, uint32(b+o))) = P
	p = c + o
	if p != h+l {
		b = b + 72
		c = p
		goto h
	}
	q = y + 1
	r = i
	goto d
f:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
}
func Fn2265(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, g, k, y, z, d, e, l, A, n, B, o, C, D int32
	var f, E, F, p, q, G, H, h, I, r, i, s, J, j, K, c int32
	var t, u, L int32
	var N, O, v int64
	w = m.G0
	b = w - 48
	m.G0 = b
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = z
c:
	if d == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == d {
		goto e
	}
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
	if e != d {
		d = e
		goto c
	}
	A = m.G1
	n = m.Env.PyUnicode_FromStringAndSize(m, A+53552, int32(20))
	a = m.M
	if n == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B + -1
	p = n
h:
	q = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))) = G + -1
	m.G0 = b + 48
	return p
i:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = m.G1
	K = m.G0
	c = K - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	t = m.G2
	v = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(t+28)<<(uint(v)%64) | base.I64_extend_i32_u(c+u)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(t+u)<<(uint(v)%64) | base.I64_extend_i32_u(c)
	L = m.G1
	Fn217(m, L+3518, c+16, j+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = m.G1
	Fn167(m, J+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = m.G0
	h = H - 16
	m.G0 = h
	if g != -1 {
		goto k
	}
	I = m.G2
	r = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(I+r)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+r, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	C = Fn439(m, b+28, o+206518, 24)
	a = m.M
	if C != 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = O
	F = m.G2
	Fn190(m, f, 12, F+59)
	a = m.M
	p = 0
	goto h
e:
	l = d + 1
	goto f
k:
	s = m.G1
	Fn217(m, s+205496, 125, s+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, g, c, s, h, e, i, j, t, k, u, v, w, d int32
	var x int32
	var y, z, A, B, C, f, l, n, o, p, D, E, F, G int64
	q = m.G0
	b = q - 112
	m.G0 = b
	Fn2348(m, b, l2, l3)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == -1 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
b:
	m.G0 = b + 112
	return
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch s {
	default:
	case 1:
		goto f
	case 2:
		h = g
		goto c
	}
d:
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c < 0 {
		goto g
	}
	i = 2
h:
	switch i {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		d = e
		goto a
	}
	j = m.Env.PyLong_FromLongLong(m, f)
	a = m.M
	if j != 0 {
		d = j
		goto a
	}
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(h)
	goto d
f:
	if g&255 != 0 {
		goto d
	}
	h = 0
	goto c
k:
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = o
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = l
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = G
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn459(m, b+72, b+40)
	a = m.M
	if c == 0 {
		goto l
	}
	m.Env.Free(m, e)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v != 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = w
	goto a
i:
	k = m.Env.PyLong_FromUnsignedLongLong(m, f)
	a = m.M
	if k != 0 {
		d = k
		goto a
	}
	u = m.G1
	Fn167(m, u+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = c ^ -2147483648
	goto h
}
func Fn2310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, c, q, j, k, l, r, s, t, u, d, v, e, g, b, f int32
	var h, i, n, w, o int32
	var x, y, z, A int64
	p = m.G0
	c = p - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn2352(m, c+8, q, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == -1 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
a:
	m.G0 = c + 48
	return
e:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2748(m, 72, 8)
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
d:
	if j == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	if 0 < s {
		goto i
	}
	t = m.G1
	u = m.G1
	Fn217(m, u+206209, 145, t+494256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		o = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	o = w
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	goto a
h:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto k
	}
	g = 1
b:
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto f
	}
	if l3 == 0 {
		h = 1
		goto c
	}
	f = m.Env.Malloc(m, l3)
	a = m.M
	if f == 0 {
		goto e
	}
	if l3 == 0 {
		h = f
		goto c
	}
	base.MemoryCopy(m, f, l2, l3)
	h = f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483587
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = m.Env.Malloc(m, d)
	a = m.M
	if e == 0 {
		goto g
	}
	if d == 0 {
		g = e
		goto b
	}
	base.MemoryCopy(m, e, v, d)
	g = e
	goto b
}
func Fn2311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, e, n, o, p, q, g, c, d, f int32
	var h, i, j, k, r, s, t, u int64
	l = m.G0
	b = l - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 13
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 55250
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e + 55263
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 95
	if n == 2 {
		goto a
	}
	o = m.G1
	Fn453(m, b+48, o+604596, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if p != 1 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = k
	r = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = j
	s = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = h
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = u
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
b:
	m.G0 = b + 96
	return
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		Fn2216(m, l0, g+8, l2, l3, l4)
		a = m.M
		goto b
	}
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto d
	}
	if l3 == 0 {
		f = 1
		goto c
	}
	d = m.Env.Malloc(m, l3)
	a = m.M
	if d == 0 {
		goto e
	}
	if l3 == 0 {
		f = d
		goto c
	}
	base.MemoryCopy(m, d, l2, l3)
	f = d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 2147483710
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
e:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, c, e, k, d, f int32
	var l, n, o, p, g, q, r, s, t, u, v, w, x, y, z, A int64
	var B, C int64
	h = m.G0
	b = h - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn2216(m, l0, i+8, l2, l3, l4)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == -1 {
	} else {
		l = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
		o = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
		p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
		g = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
		if base.I32_wrap_i64(g) != 3 {
			u = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
			v = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
			w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
			x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
			y = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
			k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
			switch k {
			default:
			case 1:
				*(*int32)(unsafe.Add(a, uint32(l0))) = 2
				Fn1261(m, b+48)
				a = m.M
			case 2:
				Fn2080(m, b+88, l1, 0, l0, l4)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+92))
				f = *(*int32)(unsafe.Add(a, uint32(b)+88))
				if f == -1 {
					if d == 0 {
					} else {
						Fn1261(m, l0)
						a = m.M
						*(*int32)(unsafe.Add(a, uint32(l0))) = -1
						*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
					}
				} else {
					z = *(*int64)(unsafe.Add(a, uint32(b)+120))
					*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
					A = *(*int64)(unsafe.Add(a, uint32(b)+112))
					*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
					B = *(*int64)(unsafe.Add(a, uint32(b)+104))
					*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
					C = *(*int64)(unsafe.Add(a, uint32(b)+96))
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
					*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
					*(*int32)(unsafe.Add(a, uint32(l0))) = f
					Fn1261(m, b+48)
					a = m.M
				}
			}
		} else {
			Fn2080(m, b+88, l1, 0, l0, l4)
			a = m.M
			c = *(*int32)(unsafe.Add(a, uint32(b)+92))
			e = *(*int32)(unsafe.Add(a, uint32(b)+88))
			if e == -1 {
				if c == 0 {
				} else {
					Fn1261(m, l0)
					a = m.M
					*(*int32)(unsafe.Add(a, uint32(l0))) = -1
					*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				}
			} else {
				q = *(*int64)(unsafe.Add(a, uint32(b)+120))
				*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
				r = *(*int64)(unsafe.Add(a, uint32(b)+112))
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
				s = *(*int64)(unsafe.Add(a, uint32(b)+104))
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
				t = *(*int64)(unsafe.Add(a, uint32(b)+96))
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				*(*int32)(unsafe.Add(a, uint32(l0))) = e
				Fn1261(m, b+8)
				a = m.M
			}
		}
	}
	m.G0 = b + 128
	return
}
func Fn2366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, d, h, i, p, q, r, s, t, u, v, w, x, c, y int32
	var z, j, k, A, B, C, e, l, n, f, D, E, F, G, H, g int32
	var I int32
	o = m.G0
	b = o - 752
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+760))
	if d != 0 {
		goto d
	}
	h = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+760)) = h
	if d == 0 {
		goto f
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+772))
	if i != 0 {
		goto g
	}
	p = m.G1
	q = m.G1
	Fn217(m, q+76658, 115, p+495732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 752
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+768))
	x = base.I32_rem_u_s(l2, i)
	c = w + x<<6
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(z)
	if y != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto i
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
	A = *(*int32)(unsafe.Add(a, uint32(l1)+752))
	B = *(*int32)(unsafe.Add(a, uint32(l1+756)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	m.T0[C].(func(*base.Module, int32, int32))(m, b, A)
	a = m.M
	e = m.Env.Malloc(m, int32(752))
	a = m.M
	if e == k {
		goto j
	}
	base.MemoryCopy(m, e, b, int32(752))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+752))
	s = *(*int32)(unsafe.Add(a, uint32(l1+756)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.T0[t].(func(*base.Module, int32, int32))(m, b, r)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 2 {
		goto k
	}
	Fn1415(m, l1)
	a = m.M
k:
	base.MemoryCopy(m, l1, b, int32(752))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
d:
	h = d
	goto e
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+752))
	G = *(*int32)(unsafe.Add(a, uint32(l1+756)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	m.T0[H].(func(*base.Module, int32, int32))(m, b, F)
	a = m.M
	g = m.Env.Malloc(m, int32(752))
	a = m.M
	if g == 0 {
		goto l
	}
	base.MemoryCopy(m, g, b, int32(752))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	Fn2748(m, 752, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	n = j + -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D+n<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	goto b
l:
	Fn2748(m, 752, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, d, e, f, w, x, y, z, A, g, n, B, o, b, C, h int32
	var l, p, i, D, E, F, G, H, j, q, I, r, c, J, k, s int32
	var t, u int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	v = m.G0
	d = v - 96
	m.G0 = d
	e = m.Env.PyObject_GetAttr(m, l1, l2)
	a = m.M
	if e != 0 {
		goto b
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto c
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	if y == 2 {
		goto d
	}
	Fn187(m, d+95)
	a = m.M
d:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	if x == A {
		goto e
	}
	g = d + 16
	n = 0
	B = m.G0
	o = 48
	b = B - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(C)
	Fn3039(m, b+36, b+47)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	m.G0 = b + o
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = d + 16
	P = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
a:
	m.G0 = d + 96
	return
g:
	Fn193(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	l = 0
	p = m.Env.PyObject_Call(m, e, l3, l)
	a = m.M
	if p == l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	s = l
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	Fn189(m, d+16)
	a = m.M
	goto f
h:
	i = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if i == 0 {
		goto j
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	if F == 2 {
		goto k
	}
	Fn187(m, d+95)
	a = m.M
k:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	if E == H {
		goto g
	}
	j = d + 56
	q = 0
	I = m.G0
	r = 48
	c = I - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(q)
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(J)
	Fn3039(m, c+36, c+47)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = W
	m.G0 = c + r
l:
	k = d + 56
	X = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	s = 1
	goto i
j:
	Fn189(m, d+56)
	a = m.M
	goto l
}
func Fn2370(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, c, v, g, w, x, l, y, z, d, A, h, q, i int32
	var n, j, B, e, o, r, C, s, p, D, E, F, G, H, k, f int32
	var I int32
	var J, K, L, N, O, P, Q, R int64
	t = m.G0
	b = t - 80
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c + 72
	g = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if g == -2 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = R
	w = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1429(m, b, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != 0 {
		goto h
	}
	d = z
i:
	if d != 0 {
		goto j
	}
	i = 1
c:
	if g == -1 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n != g {
		goto d
	}
	j = b + 64
	B = m.G0
	e = B - 16
	m.G0 = e
	o = 4
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	s = r << 1
	if uint32(o) < uint32(s) {
		goto l
	}
	p = o
m:
	Fn259(m, e+o, r, C, p, 8, 16)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D != 1 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, E, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return
o:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1887(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -2
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -2
	goto a
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	h = m.Env.Malloc(m, d)
	a = m.M
	if h == 0 {
		goto p
	}
	if d == 0 {
		i = h
		goto c
	}
	if l != 0 {
		goto q
	}
	q = A
r:
	base.MemoryCopy(m, h, q, d)
	i = h
	goto c
h:
	d = x
	goto i
q:
	q = l
	goto r
f:
	base.MemoryCopy(m, l0, b+8, int32(72))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if I != -2 {
		goto a
	}
	goto e
k:
	f = m.Env.Malloc(m, int32(48))
	a = m.M
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	goto f
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	k = H + n<<4
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n + 1
	goto f
l:
	p = s
	goto m
n:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	m.G0 = e + 16
	goto d
}
func Fn2379(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, i, j, F, b, G, f, H, u, k, g, h, l, v, w, x int32
	var y, p, q, I, c, z, J, n, A, o, B, r, C, s, t, d int32
	var e int32
	var D int64
	_ = G
	E = m.G0
	i = 16
	j = E - i
	m.G0 = j
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	G = base.B2i32(uint32(i) < uint32(b))
	if uint32(i) < uint32(b) {
		goto e
	}
	f = b
f:
	if uint32(l2) < uint32(f) {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l1 + 4
	if uint32(i) < uint32(b) {
		goto h
	}
	k = u
i:
	if uint32(i) < uint32(b) {
		goto j
	}
	g = 16
k:
	if uint32(l2) < 17 {
		goto l
	}
	if b == l2 {
		r = -1
		goto b
	}
	h = l2 << 4
	l = 0
	if uint32(l2) <= 268435455 {
		goto m
	}
	d = l
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = j + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+260)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = -1
	e = t
	goto a
g:
	C = m.G1
	Fn217(m, C+202760, 65, C+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = F
	goto f
h:
	k = H
	goto i
j:
	g = b
	goto k
b:
	d = r
	e = g
	goto a
n:
	m.Env.Free(m, k)
	a = m.M
	r = v
	goto b
m:
	if uint32(h) <= 2147483644 {
		goto o
	}
	d = l
	e = h
	goto a
l:
	v = -1
	if uint32(b) < 17 {
		r = v
		goto b
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	x = f << 4
	if x == w {
		goto p
	}
	base.MemoryCopy(m, u, k, x)
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+260)) = f
	y = g << 4
	if 268435455 < uint32(b) {
		goto q
	}
	if uint32(y) < 2147483645 {
		goto n
	}
q:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	p = m.G1
	q = 8
	I = m.G0
	c = I - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 492704
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + q
	z = m.G2
	D = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(z+28)<<(uint(D)%64) | base.I64_extend_i32_u(c+q)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(z+q)<<(uint(D)%64) | base.I64_extend_i32_u(c)
	J = m.G1
	Fn217(m, J+3518, c+16, p+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if uint32(b) < 17 {
		goto r
	}
	n = g << 4
	if 268435455 < uint32(b) {
		d = l
		e = n
		goto a
	}
	if 2147483645 <= uint32(n) {
		d = l
		e = n
		goto a
	}
	A = m.Env.Realloc(m, k, h)
	a = m.M
	if A == 0 {
		goto d
	}
	s = A
	t = n
	goto c
s:
	B = f << 4
	if B == 0 {
		s = o
		t = g
		goto c
	}
	base.MemoryCopy(m, o, k, B)
	s = o
	t = g
	goto c
d:
	d = 4
	e = h
	goto a
r:
	o = m.Env.Malloc(m, h)
	a = m.M
	if o != 0 {
		goto s
	}
	goto d
	goto d
}
func Fn2389(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, g, v, e, h, i, w, d, x, j, y, k, l, n int32
	var o, p, f, z, c, q, r, A int32
	var B, C, s int64
	t = m.G0
	b = t - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 56
	v = Fn780(m, b+16, b+40)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	if v != 0 {
		f = m.G1
		z = m.G0
		c = z - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = f + 461977
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 495508
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
		q = m.G2
		s = 32
		r = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(q+28)<<(uint(s)%64) | base.I64_extend_i32_u(c+r)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(q+r)<<(uint(s)%64) | base.I64_extend_i32_u(c)
		A = m.G1
		Fn217(m, A+3518, c+16, f+594668)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
		B = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
		d = m.Env.Malloc(m, int32(12))
		a = m.M
		if d == 0 {
			Fn2748(m, 12, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(b)+24))
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
			C = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(d))) = C
			j = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
			y = m.G1
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y + 493136
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
			k = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
			*(*int32)(unsafe.Add(a, uint32(l0))) = k
			l = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < l {
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(l1))) = n
				if n != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, l1)
					a = m.M
				}
			}
			o = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < o {
			} else {
				p = o + -1
				*(*int32)(unsafe.Add(a, uint32(l2))) = p
				if p != 0 {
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
func Fn2391(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, h, d, u, v, i, w, x, j, k, y, g, c, l, e int32
	var n, z, A, f int32
	var B, C, D, E, F, o, p, q, r, s int64
	t = m.G0
	b = t - 160
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h + 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u != -1 {
		f = 0
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = v + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn297(m, b, w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	switch x {
	case 0:
		goto b
	default:
	case 2:
		f = 0
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	j = 72
	Fn2024(m, b+j|4, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483620
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	c = m.Env.Malloc(m, j)
	a = m.M
	if c == k {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
d:
	e = m.Env.Malloc(m, int32(48))
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	n = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	o = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == n {
		goto f
	}
	Fn1261(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	f = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 160
	return
e:
	Fn194(m, 8, 48)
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
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = A
	goto a
}
func Fn2468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, g, c, s, h, e, i, j, t, k, u, v, w, d int32
	var x int32
	var y, z, A, B, C, f, l, n, o, p, D, E, F, G int64
	q = m.G0
	b = q - 112
	m.G0 = b
	Fn2528(m, b, l2, l3)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r == -1 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
b:
	m.G0 = b + 112
	return
e:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch s {
	default:
	case 1:
		goto f
	case 2:
		h = g
		goto c
	}
d:
	f = *(*int64)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c < 0 {
		goto g
	}
	i = 2
h:
	switch i {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		d = e
		goto a
	}
	j = m.Env.PyLong_FromLongLong(m, f)
	a = m.M
	if j != 0 {
		d = j
		goto a
	}
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(h)
	goto d
f:
	if g&255 != 0 {
		goto d
	}
	h = 0
	goto c
k:
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = o
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = l
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = G
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	Fn459(m, b+72, b+40)
	a = m.M
	if c == 0 {
		goto l
	}
	m.Env.Free(m, e)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v != 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = w
	goto a
i:
	k = m.Env.PyLong_FromUnsignedLongLong(m, f)
	a = m.M
	if k != 0 {
		d = k
		goto a
	}
	u = m.G1
	Fn167(m, u+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = c ^ -2147483648
	goto h
}
func Fn2508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, c, e, k, d, f int32
	var l, n, o, p, g, q, r, s, t, u, v, w, x, y, z, A int64
	var B, C int64
	h = m.G0
	b = h - 128
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1876(m, l0, i+8, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == -1 {
	} else {
		l = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
		o = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
		p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
		g = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
		if base.I32_wrap_i64(g) != 3 {
			u = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
			v = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
			w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
			x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
			y = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
			k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
			switch k {
			default:
			case 1:
				*(*int32)(unsafe.Add(a, uint32(l0))) = 2
				Fn1261(m, b+48)
				a = m.M
			case 2:
				Fn2080(m, b+88, l1, 0, l0, l3)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+92))
				f = *(*int32)(unsafe.Add(a, uint32(b)+88))
				if f == -1 {
					if d == 0 {
					} else {
						Fn1261(m, l0)
						a = m.M
						*(*int32)(unsafe.Add(a, uint32(l0))) = -1
						*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
					}
				} else {
					z = *(*int64)(unsafe.Add(a, uint32(b)+120))
					*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
					A = *(*int64)(unsafe.Add(a, uint32(b)+112))
					*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
					B = *(*int64)(unsafe.Add(a, uint32(b)+104))
					*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
					C = *(*int64)(unsafe.Add(a, uint32(b)+96))
					*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
					*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
					*(*int32)(unsafe.Add(a, uint32(l0))) = f
					Fn1261(m, b+48)
					a = m.M
				}
			}
		} else {
			Fn2080(m, b+88, l1, 0, l0, l3)
			a = m.M
			c = *(*int32)(unsafe.Add(a, uint32(b)+92))
			e = *(*int32)(unsafe.Add(a, uint32(b)+88))
			if e == -1 {
				if c == 0 {
				} else {
					Fn1261(m, l0)
					a = m.M
					*(*int32)(unsafe.Add(a, uint32(l0))) = -1
					*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				}
			} else {
				q = *(*int64)(unsafe.Add(a, uint32(b)+120))
				*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
				r = *(*int64)(unsafe.Add(a, uint32(b)+112))
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
				s = *(*int64)(unsafe.Add(a, uint32(b)+104))
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
				t = *(*int64)(unsafe.Add(a, uint32(b)+96))
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				*(*int32)(unsafe.Add(a, uint32(l0))) = e
				Fn1261(m, b+8)
				a = m.M
			}
		}
	}
	m.G0 = b + 128
	return
}
func Fn2551(m *base.Module, l0 int32) {
	a := m.M
	var D, g, k, E, F, G, H, I, e, J, K, l, n, L, b, o int32
	var f, N, p, q, r, O, c, P, s, Q, t, u, R, d, S, v int32
	var T, U, h, V, w, i, x, W, j, y, z, A, B, C, X int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	if g <= -1 {
		goto e
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = g + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[1]))))
	if E == 0 {
		goto f
	}
	Fn186(m)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if F == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.Env.Free(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if H == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.Env.Free(m, I)
	a = m.M
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if e == 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	if 0 < K {
		goto i
	}
	Fn224(m, e)
	a = m.M
a:
	L = m.G9
	b = *(*int32)(unsafe.Add(a, uint32(L)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto k
	}
	N = m.G8
	if b == N {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		j = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if q != 0 {
		j = q
		goto b
	}
	r = m.G1
	O = m.G0
	c = O - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 206097
	P = m.G2
	s = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(P+s)<<32 | base.I64_extend_i32_u(c)
	Q = m.G1
	Fn217(m, Q+3861, c+s, r+526332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	C = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0]))) = X + -1
	return
k:
	W = m.G1
	Fn167(m, W+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = m.G0
	h = U - 16
	m.G0 = h
	if g != -1 {
		goto m
	}
	V = m.G2
	w = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(V+w)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+w, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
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
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if t != 0 {
		j = t
		goto b
	}
	u = m.G1
	R = m.G0
	d = R - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 206117
	S = m.G2
	v = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(S+v)<<32 | base.I64_extend_i32_u(d)
	T = m.G1
	Fn217(m, T+3861, d+v, u+526348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	x = m.G1
	Fn217(m, x+205496, 125, x+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, C, l, r, D, E, F, c, s, G, H, I, i, j, k int32
	var J, t, u, K, L, N, e, f, h, O, P, v, Q, g, R, w int32
	var S, n, o, x, T, U, p, V, y, q, z, A, W, d, X int32
	B = m.G0
	b = B - 48
	m.G0 = b
	C = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	if l <= -1 {
		goto c
	}
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0]))) = l + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[1]))))
	if D == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	E = m.G1
	Fn232(m, b+8, E+496784, l1, l2, b+4, 1)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
g:
	G = m.G8
	Fn222(m, b+8, G, l0)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H != 1 {
		goto h
	}
	I = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	if 0 < J {
		goto i
	}
	Fn224(m, c)
	a = m.M
	e = i
	f = j
	h = k
a:
	if h != 1 {
		goto j
	}
	if f != 0 {
		goto k
	}
	m.Env.PyErr_SetRaisedException(m, e)
	a = m.M
	o = 0
b:
	x = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0]))) = T + -1
	m.G0 = b + 48
	return o
f:
	A = m.G1
	W = m.G0
	d = W - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A + 202413
	X = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A + 523828
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G0
	p = U - 16
	m.G0 = p
	if l != -1 {
		goto l
	}
	V = m.G2
	y = 8
	q = m.G1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(V+y)<<32 | base.I64_extend_i32_u(q+525876)
	Fn217(m, q+3861, p+y, q+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c
	o = n
	goto b
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = K
	f = L
	h = N
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		e = i
		f = j
		h = k
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		e = i
		f = j
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
	f = j
	h = k
	goto a
j:
	v = m.G1
	Q = m.G0
	g = Q - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 205295
	R = m.G2
	w = 8
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(R+w)<<32 | base.I64_extend_i32_u(g)
	S = m.G1
	Fn217(m, S+3861, g+w, v+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(e+4)))
	P = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn190(m, f, O, P)
	a = m.M
	o = 0
	goto b
l:
	z = m.G1
	Fn217(m, z+205496, 125, z+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2622(m *base.Module, l0 int32) {
	a := m.M
	var B, f, i, j, C, D, E, k, c, e, l, n, F, G, o, p int32
	var H, q, I, d, r, s, t, J, u, K, v, L, w, N, O, g int32
	var P, x, h, y, Q, z, R, b, S, A, T int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	B = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	if f <= -1 {
		O = m.G0
		g = O - 16
		m.G0 = g
		if f != -1 {
			y = m.G1
			Fn217(m, y+205496, 125, y+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			P = m.G2
			x = 8
			h = m.G1
			*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(P+x)<<32 | base.I64_extend_i32_u(h+525876)
			Fn217(m, h+3861, g+x, h+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		i = m.G1
		j = f + 1
		*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))) = j
		C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[1]))))
		if C == 0 {
			k = j
		} else {
			D = m.G1
			Fn186(m)
			a = m.M
			E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
			k = E
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if 0 < k {
			l = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < l {
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = n
				if n != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, e)
					a = m.M
				}
			}
		} else {
			Fn224(m, e)
			a = m.M
		}
		if c == 0 {
		} else {
			F = m.G1
			G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
			if 0 < G {
				o = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < o {
				} else {
					p = o + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = p
					if p != 0 {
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
		H = m.G8
		q = *(*int32)(unsafe.Add(a, uint32(H)))
		if 1073741823 < q {
		} else {
			I = m.G8
			*(*int32)(unsafe.Add(a, uint32(I))) = q + 1
		}
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if d == 0 {
			Q = m.G1
			Fn167(m, Q+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(d)+160))
			if r == 0 {
				z = m.G1
				R = m.G0
				b = R - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = z + 206117
				S = m.G2
				A = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(S+A)<<32 | base.I64_extend_i32_u(b)
				T = m.G1
				Fn217(m, T+3861, b+A, z+526348)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[r].(func(*base.Module, int32))(m, l0)
				a = m.M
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
				J = m.G8
				u = *(*int32)(unsafe.Add(a, uint32(J)))
				if 1073741823 < u {
				} else {
					K = m.G8
					v = u + -1
					*(*int32)(unsafe.Add(a, uint32(K))) = v
					if v != 0 {
					} else {
						L = m.G8
						m.Env.X_Py_Dealloc(m, L)
						a = m.M
					}
				}
				w = m.G1
				N = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
				*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0]))) = N + -1
				return
			}
		}
	}
}
func Fn2624(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, w, e, h, x, i, y, j, z, A, c, B, k, l, C int32
	var D, d, E, n, o, p, F, q, G, r, H, I, f, J, s, g int32
	var t, K int32
	var u int64
	v = m.G0
	b = v - 64
	m.G0 = b
	w = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	if e <= -1 {
		I = m.G0
		f = I - 16
		m.G0 = f
		if e != -1 {
			t = m.G1
			Fn217(m, t+205496, 125, t+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			J = m.G2
			s = 8
			g = m.G1
			*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(J+s)<<32 | base.I64_extend_i32_u(g+525876)
			Fn217(m, g+3861, f+s, g+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		h = m.G1
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0]))) = e + 1
		x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[1]))))
		if x == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn349(m, b+24, y)
		a = m.M
		if i == 0 {
			C = m.G2
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(C+43)<<32 | base.I64_extend_i32_u(b+24)
			D = m.G1
			Fn214(m, b+12, D+32777, b+48)
			a = m.M
		} else {
			j = b + 36
			Fn349(m, j, i)
			a = m.M
			z = m.G2
			u = base.I64_extend_i32_u(z+43) << 32
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = u | base.I64_extend_i32_u(j)
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = u | base.I64_extend_i32_u(b+24)
			A = m.G1
			Fn214(m, b+12, A+33422, b+48)
			a = m.M
			c = *(*int32)(unsafe.Add(a, uint32(b)+40))
			B = *(*int32)(unsafe.Add(a, uint32(b)+36))
			switch B + 1 {
			case 0:
				k = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < k {
				} else {
					l = k + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = l
					if l != 0 {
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
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+28))
		E = *(*int32)(unsafe.Add(a, uint32(b)+24))
		switch E + 1 {
		case 0:
			n = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < n {
			} else {
				o = n + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = o
				if o != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		case 1:
		default:
			m.Env.Free(m, d)
			a = m.M
		}
		p = *(*int32)(unsafe.Add(a, uint32(b)+16))
		F = *(*int32)(unsafe.Add(a, uint32(b)+20))
		q = m.Env.PyUnicode_FromStringAndSize(m, p, F)
		a = m.M
		if q == 0 {
			K = m.G1
			Fn167(m, K+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if G == 0 {
			} else {
				m.Env.Free(m, p)
				a = m.M
			}
			r = m.G1
			H = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
			*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0]))) = H + -1
			m.G0 = b + 64
			return q
		}
	}
}
func Fn2674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, T, i, U, j, V, k, l, e, n, y, o, z, A, B, C int32
	var D, E, F, G, H, p, f, q, I, J, r, K, g, s, L, N int32
	var O, P, Q, R, t, d, u, h, v, S, w, b, c int32
	x = 0
	if uint32(l2) < uint32(l3) {
		goto e
	}
	b = l2
	c = x
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
e:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 3 < uint32(l3-l2) {
		goto f
	}
	l = 1
	e = l2
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i == n {
		b = e
		c = l
		goto a
	}
	if k == n {
		b = e
		c = l
		goto a
	}
	if j == n {
		b = e
		c = l
		goto a
	}
	y = e + 1
	if y != l3 {
		e = y
		goto g
	}
	w = l3 + -1
c:
	b = w
	c = 0
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = k * 16843009
	A = o ^ z
	B = -2139062144
	if (16843008-A|A)&B != B {
		goto d
	}
	C = j * 16843009
	D = o ^ C
	E = -2139062144
	if (16843008-D|D)&E != E {
		goto d
	}
	F = i * 16843009
	G = o ^ F
	H = -2139062144
	if (16843008-G|G)&H == H {
		goto h
	}
d:
	p = 1
	f = l2
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i == q {
		b = f
		c = p
		goto a
	}
	if k == q {
		b = f
		c = p
		goto a
	}
	if j == q {
		b = f
		c = p
		goto a
	}
	I = f + 1
	if I != l3 {
		f = I
		goto i
	}
	w = l3 + -1
	goto c
h:
	J = -4
	r = l2&J + 4
	K = l3 + J
	if uint32(K) < uint32(r) {
		d = r
		goto b
	}
	g = r
j:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	L = s ^ z
	N = -2139062144
	if (16843008-L|L)&N != N {
		d = g
		goto b
	}
	O = s ^ C
	P = -2139062144
	if (16843008-O|O)&P != P {
		d = g
		goto b
	}
	Q = s ^ F
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		d = g
		goto b
	}
	t = g + 4
	if uint32(t) <= uint32(K) {
		g = t
		goto j
	}
	d = t
b:
	if !(uint32(d) < uint32(l3)) {
		b = d
		c = x
		goto a
	}
	u = 1
	h = d
k:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i == v {
		b = h
		c = u
		goto a
	}
	if k == v {
		b = h
		c = u
		goto a
	}
	if j == v {
		b = h
		c = u
		goto a
	}
	S = h + 1
	if S != l3 {
		h = S
		goto k
	}
	w = l3 + -1
	goto c
}
func Fn2677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, o, p, d, s, w, h, x, y, z, A, B, C, D, E, F int32
	var t, G, H, i, I, J, K, L, N, u, Z, q, aa, b, ab, ac int32
	var ad, ae, af, ag, ah, j, k, O, P, Q, l, R, S, e, n, ai int32
	var aj, T, v, U, f, ak, al, V, c, am, an int32
	var r, W, X, Y int64
	if uint32(l5) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	g = 0
	if uint32(l5) <= uint32(l4) {
		f = g
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+257)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+256)))
	d = l2 + l4
	s = l5 - l4
	if 3 < uint32(s) {
		goto f
	}
	w = s
	h = d
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == x {
		e = h
		goto a
	}
	if o == x {
		e = h
		goto a
	}
	y = w + -1
	if y != 0 {
		w = y
		h = h + 1
		goto g
	}
	f = g
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return
h:
	ak = m.G1
	al = m.G0
	V = 32
	c = al - V
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	am = m.G2
	Y = base.I64_extend_i32_u(am+V) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y | base.I64_extend_i32_u(c+12)
	an = m.G1
	Fn217(m, an+1375, c+16, ak+519156)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = e - d + l4
	if uint32(l3) <= uint32(n) {
		goto h
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ai))))
	T = n - aj
	if uint32(n) < uint32(T) {
		goto i
	}
	v = T
j:
	if uint32(v) < uint32(l4) {
		goto k
	}
	U = v
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	f = 2
	goto b
e:
	Q = s
	l = d
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if p == R {
		e = l
		goto a
	}
	if o == R {
		e = l
		goto a
	}
	S = Q + -1
	if S != 0 {
		Q = S
		l = l + 1
		goto m
	}
	f = g
	goto b
c:
	if uint32(t) <= uint32(j) {
		f = g
		goto b
	}
	k = j
n:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if p == O {
		e = k
		goto a
	}
	if o == O {
		e = k
		goto a
	}
	P = k + 1
	if P != t {
		k = P
		goto n
	}
	f = g
	goto b
d:
	Z = m.G1
	q = Z + 521380
	aa = m.G0
	b = aa - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto o
	}
	if uint32(l3) < uint32(l5) {
		goto p
	}
	ab = m.G2
	r = base.I64_extend_i32_u(ab+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	ac = m.G1
	Fn217(m, ac+1206, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = p * 16843009
	B = z ^ A
	C = -2139062144
	if (16843008-B|B)&C != C {
		goto e
	}
	D = o * 16843009
	E = z ^ D
	F = -2139062144
	if (16843008-E|E)&F != F {
		goto e
	}
	t = l2 + l5
	G = 4 - d&3
	H = d + G
	if l5+-4 < G+l4 {
		j = H
		goto c
	}
	i = H
r:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = I ^ A
	K = -2139062144
	if (16843008-J|J)&K != K {
		j = i
		goto c
	}
	L = I ^ D
	N = -2139062144
	if (16843008-L|L)&N != N {
		j = i
		goto c
	}
	u = i + 4
	if uint32(u) <= uint32(t+-4) {
		i = u
		goto r
	}
	j = u
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	ah = m.G1
	Fn217(m, ah+1881, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	af = m.G2
	X = base.I64_extend_i32_u(af+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X | base.I64_extend_i32_u(b+8)
	ag = m.G1
	Fn217(m, ag+1881, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	ad = m.G2
	W = base.I64_extend_i32_u(ad+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W | base.I64_extend_i32_u(b+8)
	ae = m.G1
	Fn217(m, ae+1824, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	v = 0
	goto j
k:
	U = l4
	goto l
}
func Fn2680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, g, e, i, j, x, R, y, S, r, z, A, k, B, T, C int32
	var D, s, t, u, f, U, E, F, V, G, H, v, W, l, X, b int32
	var Y, Z, aa, ab, ac, ad, ae, n, I, af, J, h, o, ag, K, p int32
	var L, ah, N, w, O, c int32
	var q, P, Q int64
	if uint32(l5) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	d = 0
	if uint32(l5) <= uint32(l4) {
		c = d
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = l2 + l4
	i = l5 - l4
	if 3 < uint32(i) {
		goto e
	}
	j = e
	x = i
f:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if g == R {
		p = j
		goto b
	}
	y = x + -1
	if y != 0 {
		j = j + 1
		x = y
		goto f
	}
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
b:
	L = p - e + l4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	N = L - ah
	if uint32(L) < uint32(N) {
		goto g
	}
	w = N
h:
	if uint32(w) < uint32(l4) {
		goto i
	}
	O = w
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	c = 2
	goto a
c:
	if uint32(u) <= uint32(h) {
		c = d
		goto a
	}
	o = h
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if g == ag {
		p = o
		goto b
	}
	K = o + 1
	if K != u {
		o = K
		goto k
	}
	c = d
	goto a
l:
	if uint32(l5) <= uint32(s+l4) {
		c = d
		goto a
	}
	n = t
	I = l5 + D - l4 + -4
m:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if g == af {
		p = n
		goto b
	}
	J = I + -1
	if J != 0 {
		n = n + 1
		I = J
		goto m
	}
	c = d
	goto a
d:
	W = m.G1
	l = W + 521364
	X = m.G0
	b = X - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto n
	}
	if uint32(l3) < uint32(l5) {
		goto o
	}
	Y = m.G2
	q = base.I64_extend_i32_u(Y+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	Z = m.G1
	Fn217(m, Z+1206, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	r = g * 16843009
	z = S ^ r
	A = -2139062144
	if (16843008-z|z)&A == A {
		goto q
	}
	k = e
	B = i
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if g == T {
		p = k
		goto b
	}
	C = B + -1
	if C != 0 {
		k = k + 1
		B = C
		goto r
	}
	c = d
	goto a
q:
	D = e & 3
	s = 4 - D
	t = e + s
	if uint32(i) < 9 {
		goto l
	}
	u = l2 + l5
	if l5+-8 < s+l4 {
		h = t
		goto c
	}
	f = t
s:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	E = U ^ r
	F = -2139062144
	if (16843008-E|E)&F != F {
		h = f
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f+4)))
	G = V ^ r
	H = -2139062144
	if (16843008-G|G)&H != H {
		h = f
		goto c
	}
	v = f + 8
	if uint32(v) <= uint32(u+-8) {
		f = v
		goto s
	}
	h = v
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	ae = m.G1
	Fn217(m, ae+1881, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	ac = m.G2
	Q = base.I64_extend_i32_u(ac+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q | base.I64_extend_i32_u(b+8)
	ad = m.G1
	Fn217(m, ad+1881, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	aa = m.G2
	P = base.I64_extend_i32_u(aa+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P | base.I64_extend_i32_u(b+8)
	ab = m.G1
	Fn217(m, ab+1824, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	w = 0
	goto h
i:
	O = l4
	goto j
}
func Fn2715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, Y, Z, n, i, w, aa, ab, ac, o, x, ad, ae, j, af, ag int32
	var y, b, ah, ai, aj, ak, z, c, al, am, h, p, q, an, A, r int32
	var B, C, D, k, ao, s, E, F, ap, t, G, aq, H, I, u, J int32
	var ar, as, K, d, at, au, av, aw, L, e, ax, ay, az, aA, N, f int32
	var aB, aC, O, aD, aE, v, P, Q, aF, aG, aH, R, g, aI, aJ int32
	var S, T, U, V, W, X int64
	l = l2 & 255
	if l3 == 1 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	n = Z + l
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(w) <= uint32(n) {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(aa+n<<2))) = l3
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	o = ac + l
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(x) <= uint32(o) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(ad+o<<2))) = l3
	return
b:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	v = aE + l
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(Q) <= uint32(v) {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(aF+v<<2))) = O
	return
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(p) <= uint32(j) {
		J = j
		goto i
	}
	q = l1 & 255
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = j
j:
	r = an + A*20
	B = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if B != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+20))
	k = C
l:
	if uint32(D) <= uint32(k) {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = ao + k*9
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if uint32(q) <= uint32(E) {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+5))
	if F != 0 {
		k = F
		goto l
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(u) < uint32(p) {
		A = u
		goto j
	}
	J = u
i:
	ar = m.G1
	as = m.G0
	K = 32
	d = as - K
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	at = m.G2
	U = base.I64_extend_i32_u(at+K) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U | base.I64_extend_i32_u(d+12)
	au = m.G1
	Fn217(m, au+1375, d+16, ar+531560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aj = m.G1
	ak = m.G0
	z = 32
	c = ak - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	al = m.G2
	T = base.I64_extend_i32_u(al+z) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T | base.I64_extend_i32_u(c+12)
	am = m.G1
	Fn217(m, am+1375, c+16, aj+519060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G1
	ag = m.G0
	y = 32
	b = ag - y
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	ah = m.G2
	S = base.I64_extend_i32_u(ah+y) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S | base.I64_extend_i32_u(b+12)
	ai = m.G1
	Fn217(m, ai+1375, b+16, af+519044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if j != 0 {
		goto h
	}
	O = 0
	goto b
o:
	az = m.G1
	aA = m.G0
	N = 32
	f = aA - N
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	aB = m.G2
	W = base.I64_extend_i32_u(aB+N) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = W | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = W | base.I64_extend_i32_u(f+12)
	aC = m.G1
	Fn217(m, aC+1375, f+16, az+531576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	av = m.G1
	aw = m.G0
	L = 32
	e = aw - L
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	ax = m.G2
	V = base.I64_extend_i32_u(ax+L) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = V | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = V | base.I64_extend_i32_u(e+12)
	ay = m.G1
	Fn217(m, ay+1375, e+16, av+531592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 1 {
		O = I
		goto b
	}
	goto a
k:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h+q+72))))
	t = B + ap
	G = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if uint32(G) <= uint32(t) {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)+28))
	H = aq + t<<2
	goto c
n:
	if q != E {
		goto a
	}
	H = s + 1
	goto c
g:
	aG = m.G1
	aH = m.G0
	R = 32
	g = aH - R
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	aI = m.G2
	X = base.I64_extend_i32_u(aI+R) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = X | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = X | base.I64_extend_i32_u(g+12)
	aJ = m.G1
	Fn217(m, aJ+1375, g+16, aG+519076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, b, l, X, Y, Z, aa, ab, ac, ad, E, n, ae, F, G, t int32
	var H, u, I, d, i, f, J, v, e, o, p, q, K, af, ag, w int32
	var ah, ai, x, L, N, aj, r, y, O, ak, z, al, A, am, B, j int32
	var s, an, P, k, ao, ap, aq, ar, as, at, Q, C, au, h, R, S int32
	var av int32
	var aw, ax, D, T, U, g, c, ay, az, V int64
	W = m.G0
	b = W - 48
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != 32 {
		goto i
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, X+459980, 3)
	a = m.M
	Q = ab
j:
	m.G0 = b + 48
	return Q
k:
	az = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	C = m.G1
	au = m.G0
	h = au - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 475994
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C + 521252
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 40
	R = m.G2
	V = 32
	S = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(R+28)<<(uint(V)%64) | base.I64_extend_i32_u(h+S)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(R+S)<<(uint(V)%64) | base.I64_extend_i32_u(h)
	av = m.G1
	Fn217(m, av+3518, h+16, C+521268)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	ad = m.G1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ad+74968+l))))
	n = E & 127
	if -1 < base.I32_extend8_s(E) {
		goto l
	}
	if n == 0 {
		goto m
	}
	G = 1
	D = base.I64_extend_i32_u(n)<<8 | 92
	T = 2199023255552
n:
	U = T | D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(U)
	if G != 0 {
		d = 2
		goto f
	}
	t = base.I32_wrap_i64(int64(uint64(D) >> 24))
	if uint32((t+-97)&255) < 6 {
		goto o
	}
	H = t
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(H)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if uint32((u+-97)&255) < 6 {
		goto q
	}
	I = u
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(I)
	d = 4
f:
	i = b + 24
	f = b + 8
	if d == 0 {
		goto g
	}
	J = d + -7
	if uint32(d) < uint32(J) {
		goto s
	}
	v = J
t:
	e = 0
u:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	p = base.I32_extend8_s(o)
	if p < 0 {
		goto v
	}
	if ((b+11)&-4-f-e)&3 != 0 {
		goto w
	}
	if uint32(v) <= uint32(e) {
		j = e
		goto h
	}
	q = e
x:
	K = f + q
	af = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if (af|ag)&-2139062144 != 0 {
		j = q
		goto h
	}
	w = q + 8
	if uint32(w) < uint32(v) {
		q = w
		goto x
	}
	j = w
h:
	if uint32(d) <= uint32(j) {
		k = j
		goto b
	}
	s = j
y:
	an = int32(*(*int8)(unsafe.Add(a, uint32(f+s))))
	if an < 0 {
		k = s
		goto b
	}
	P = s + 1
	if d != P {
		s = P
		goto y
	}
g:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
z:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao == 1 {
		goto k
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	ap = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(ap+8)<<32 | base.I64_extend_i32_u(b+40)
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = Fn306(m, ar, as, aq+3861, b+24)
	a = m.M
	Q = at
	goto j
m:
	ae = m.G1
	F = ae + 477204
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(l)>>4)))))
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(F+l&15))))
	G = 0
	D = aw<<16 | ax<<24 | 30812
	T = 4398046511104
	goto n
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(n) | 1099511627776
	d = 1
	goto f
o:
	H = t + -32
	goto p
q:
	I = u + -32
	goto r
s:
	v = 0
	goto t
b:
	if uint32(k) < uint32(d) {
		e = k
		goto u
	}
	goto g
w:
	k = e + 1
	goto b
v:
	g = 1103806595072
	ah = m.G1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+76402+o))))
	switch ai + -2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		c = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto z
d:
	k = B + 1
	goto b
c:
	A = e + 2
	if uint32(d) <= uint32(A) {
		c = 0
		goto a
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(f+A))))
	if am <= -65 {
		B = A
		goto d
	}
	c = 2203318222848
	goto a
D:
	y = int32(*(*int8)(unsafe.Add(a, uint32(f+N))))
	switch o + -240 {
	case 0:
		goto E
	default:
	case 4:
		goto F
	}
	if 2 < uint32((p+15)&255) {
		c = g
		goto a
	}
	if y < -64 {
		goto e
	}
	c = g
	goto a
G:
	r = int32(*(*int8)(unsafe.Add(a, uint32(f+L))))
	switch o + -224 {
	case 0:
		goto H
	default:
	case 13:
		goto I
	}
	if uint32((p+31)&255) < 12 {
		goto J
	}
	if p&-2 != -18 {
		c = g
		goto a
	}
	if r < -64 {
		goto c
	}
	c = g
	goto a
K:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(f+x))))
	if -65 < aj {
		c = g
		goto a
	}
	B = x
	goto d
C:
	N = e + 1
	if uint32(N) < uint32(d) {
		goto D
	}
	c = 0
	goto a
B:
	L = e + 1
	if uint32(L) < uint32(d) {
		goto G
	}
	c = 0
	goto a
A:
	x = e + 1
	if uint32(x) < uint32(d) {
		goto K
	}
	c = 0
	goto a
I:
	if -97 < r {
		c = g
		goto a
	}
	goto c
H:
	if r&-32 == -96 {
		goto c
	}
	c = g
	goto a
J:
	if r < -64 {
		goto c
	}
	c = g
	goto a
e:
	O = e + 2
	if uint32(O) < uint32(d) {
		goto L
	}
	c = 0
	goto a
F:
	if -113 < y {
		c = g
		goto a
	}
	goto e
E:
	if uint32((y+112)&255) < 48 {
		goto e
	}
	c = g
	goto a
L:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(f+O))))
	if !(ak <= -65) {
		c = 2203318222848
		goto a
	}
	z = e + 3
	if uint32(d) <= uint32(z) {
		c = 0
		goto a
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(f+z))))
	if al < -64 {
		B = z
		goto d
	}
	c = 3302829850624
	goto a
}
func Fn2740(m *base.Module, l0 int32) {
	a := m.M
	var h, x, Q, R, S, p, T, b, i, c, q, y, U, n, j, z int32
	var V, A, W, r, s, X, Y, Z, t, aa, ab, B, d, ac, ad, C int32
	var D, u, k, E, l, v, ae, F, af, ag, w, o, ah, ai, G, e int32
	var aj, ak, H, al, am, I, f, an, ao, J, ap, aq, K, g, ar, as int32
	var L, N, O, P int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if uint32(x) <= uint32(h) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if R == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	p = S + h*20
	T = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if T == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q != 0 {
		goto i
	}
	if b == 0 {
		goto a
	}
	if uint32(c) <= uint32(b) {
		o = b
		goto b
	}
	y = i + b*9
	U = *(*int32)(unsafe.Add(a, uint32(y)+1))
	if U != h {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(y)+1)) = 0
j:
	n = b
c:
	if uint32(c) <= uint32(n) {
		H = n
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+n*9)+5))
	if j == 0 {
		goto a
	}
	if uint32(c) <= uint32(j) {
		o = j
		goto b
	}
	z = i + j*9
	V = *(*int32)(unsafe.Add(a, uint32(z)+1))
	if V != h {
		n = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z)+1)) = 0
	n = j
	goto c
e:
	ap = m.G1
	aq = m.G0
	K = 32
	g = aq - K
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	ar = m.G2
	P = base.I64_extend_i32_u(ar+K) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = P | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = P | base.I64_extend_i32_u(g+12)
	as = m.G1
	Fn217(m, as+1375, g+16, ap+520392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	al = m.G1
	am = m.G0
	I = 32
	f = am - I
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	an = m.G2
	O = base.I64_extend_i32_u(an+I) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = O | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = O | base.I64_extend_i32_u(f+12)
	ao = m.G1
	Fn217(m, ao+1375, f+16, al+520984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ah = m.G1
	ai = m.G0
	G = 32
	e = ai - G
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	aj = m.G2
	N = base.I64_extend_i32_u(aj+G) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = N | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = N | base.I64_extend_i32_u(e+12)
	ak = m.G1
	Fn217(m, ak+1375, e+16, ah+520376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = C
	k = b
	E = D
g:
	switch u {
	case 0:
		goto k
	default:
	}
	if uint32(c) <= uint32(k) {
		H = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(i+k*9)+5))
	if l == 0 {
		goto a
	}
	if uint32(c) <= uint32(l) {
		o = l
		goto b
	}
	v = i + l*9
	ae = *(*int32)(unsafe.Add(a, uint32(v)+1))
	if ae == h {
		goto l
	}
	F = l
m:
	u = 1
	k = F
	goto g
n:
	C = 1
	D = 0
	goto f
h:
	aa = m.G1
	ab = m.G0
	B = 32
	d = ab - B
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	ac = m.G2
	L = base.I64_extend_i32_u(ac+B) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = L | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = L | base.I64_extend_i32_u(d+12)
	ad = m.G1
	Fn217(m, ad+1375, d+16, aa+520360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if b == 0 {
		goto a
	}
	if uint32(c) <= uint32(b) {
		o = b
		goto b
	}
	A = l0 + 508
	W = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	s = i + b*9
	X = *(*int32)(unsafe.Add(a, uint32(s)+1))
	if X != h {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s)+1)) = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A+Y))))
	t = q + Z
	if uint32(r) <= uint32(t) {
		J = t
		goto e
	}
	C = 0
	D = t
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(v)+1)) = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A+af))))
	w = q + ag
	if uint32(r) <= uint32(w) {
		J = w
		goto e
	}
	u = 0
	k = l
	E = w
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(W+E<<2))) = 0
	F = k
	goto m
}
func Fn2754(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, o, p, f, g, q, r, E, h, s, t, d, i, u, F, G int32
	var H, v, w, j, k, x, y, I, l, z, A, e, J, B, K, n int32
	var L, N, O, c, C, P, D, Q int32
	var R int64
	if !(uint32(l1) < 131072) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		return
	}
	b = l2 + int32(uint32(l1)>>16)*24
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch p {
	case 0:
		goto a
	case 1:
		t = 0
		goto c
	default:
	}
	f = 0
	g = p
d:
	q = int32(uint32(g) >> 1)
	r = q + f
	E = int32(*(*uint16)(unsafe.Add(a, uint32(o+r*6))))
	if uint32(l1&65535) < uint32(E) {
		goto e
	}
	h = r
f:
	s = g - q
	if 1 < uint32(s) {
		f = h
		g = s
		goto d
	}
	t = h
c:
	d = o + t*6
	i = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	u = l1 & 65535
	if uint32(u) < uint32(i) {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if uint32((i+F)&65535) < uint32(u) {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if (i^l1)&G&1 == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
		H = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = l1&65536 | (H+l1)&65535
		return
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch w {
	case 0:
		goto g
	case 1:
		A = 0
		goto h
	default:
	}
	j = 0
	k = w
i:
	x = int32(uint32(k) >> 1)
	y = x + j
	I = int32(*(*uint16)(unsafe.Add(a, uint32(v+y<<3))))
	if uint32(l1&65535) < uint32(I) {
		goto j
	}
	l = y
k:
	z = k - x
	if 1 < uint32(z) {
		j = l
		k = z
		goto i
	}
	A = l
h:
	e = v + A<<3
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if J == l1&65535 {
		goto l
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = K
	C = B << 4
m:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if P == l1&65535 {
		goto n
	}
	D = C + -16
	if D == 0 {
		goto b
	}
	c = c + 16
	C = D
	goto m
e:
	h = f
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
l:
	n = l1 & 65536
	L = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n | L
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n | N
	O = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n | O
	return
j:
	l = j
	goto k
n:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	return
}
func Fn2853(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, i, E, b, F, f, G, t, j, g, h, k, u, v, w, x int32
	var o, p, H, c, y, I, l, z, n, A, q, B, r, s, d, e int32
	var C int64
	_ = F
	D = m.G0
	i = D - 16
	m.G0 = i
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	F = base.B2i32(59 < uint32(b))
	if 59 < uint32(b) {
		goto e
	}
	f = b
f:
	if uint32(l2) < uint32(f) {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l1 + 4
	if 59 < uint32(b) {
		goto h
	}
	j = t
i:
	if 59 < uint32(b) {
		goto j
	}
	g = 59
k:
	if uint32(l2) < 60 {
		goto l
	}
	if b == l2 {
		q = -1
		goto b
	}
	h = l2 << 2
	k = 0
	if uint32(l2) <= 1073741823 {
		goto m
	}
	d = k
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = i + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = -1
	e = s
	goto a
g:
	B = m.G1
	Fn217(m, B+202760, 65, B+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = E
	goto f
h:
	j = G
	goto i
j:
	g = b
	goto k
b:
	d = q
	e = g
	goto a
n:
	m.Env.Free(m, j)
	a = m.M
	q = u
	goto b
m:
	if uint32(h) <= 2147483644 {
		goto o
	}
	d = k
	e = h
	goto a
l:
	u = -1
	if uint32(b) < 60 {
		q = u
		goto b
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	w = f << 2
	if w == v {
		goto p
	}
	base.MemoryCopy(m, t, j, w)
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = f
	x = g << 2
	if 1073741823 < uint32(b) {
		goto q
	}
	if uint32(x) < 2147483645 {
		goto n
	}
q:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	o = m.G1
	p = 8
	H = m.G0
	c = H - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 523144
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + p
	y = m.G2
	C = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(y+28)<<(uint(C)%64) | base.I64_extend_i32_u(c+p)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(y+p)<<(uint(C)%64) | base.I64_extend_i32_u(c)
	I = m.G1
	Fn217(m, I+3518, c+16, o+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if uint32(b) < 60 {
		goto r
	}
	l = g << 2
	if 1073741823 < uint32(b) {
		d = k
		e = l
		goto a
	}
	if 2147483645 <= uint32(l) {
		d = k
		e = l
		goto a
	}
	z = m.Env.Realloc(m, j, h)
	a = m.M
	if z == 0 {
		goto d
	}
	r = z
	s = l
	goto c
s:
	A = f << 2
	if A == 0 {
		r = n
		s = g
		goto c
	}
	base.MemoryCopy(m, n, j, A)
	r = n
	s = g
	goto c
d:
	d = 4
	e = h
	goto a
r:
	n = m.Env.Malloc(m, h)
	a = m.M
	if n != 0 {
		goto s
	}
	goto d
	goto d
}
func Fn2870(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, i, E, b, F, f, G, t, j, g, h, k, u, v, w, x int32
	var o, p, H, c, y, I, l, z, n, A, q, B, r, s, d, e int32
	var C int64
	_ = F
	D = m.G0
	i = D - 16
	m.G0 = i
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	F = base.B2i32(17 < uint32(b))
	if 17 < uint32(b) {
		goto e
	}
	f = b
f:
	if uint32(l2) < uint32(f) {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l1 + 4
	if 17 < uint32(b) {
		goto h
	}
	j = t
i:
	if 17 < uint32(b) {
		goto j
	}
	g = 17
k:
	if uint32(l2) < 18 {
		goto l
	}
	if b == l2 {
		q = -1
		goto b
	}
	h = l2 << 2
	k = 0
	if uint32(l2) <= 1073741823 {
		goto m
	}
	d = k
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = i + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = -1
	e = s
	goto a
g:
	B = m.G1
	Fn217(m, B+202760, 65, B+524004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = E
	goto f
h:
	j = G
	goto i
j:
	g = b
	goto k
b:
	d = q
	e = g
	goto a
n:
	m.Env.Free(m, j)
	a = m.M
	q = u
	goto b
m:
	if uint32(h) <= 2147483644 {
		goto o
	}
	d = k
	e = h
	goto a
l:
	u = -1
	if uint32(b) < 18 {
		q = u
		goto b
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	w = f << 2
	if w == v {
		goto p
	}
	base.MemoryCopy(m, t, j, w)
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = f
	x = g << 2
	if 1073741823 < uint32(b) {
		goto q
	}
	if uint32(x) < 2147483645 {
		goto n
	}
q:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	o = m.G1
	p = 8
	H = m.G0
	c = H - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 523144
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + p
	y = m.G2
	C = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(y+28)<<(uint(C)%64) | base.I64_extend_i32_u(c+p)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(y+p)<<(uint(C)%64) | base.I64_extend_i32_u(c)
	I = m.G1
	Fn217(m, I+3518, c+16, o+523712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if uint32(b) < 18 {
		goto r
	}
	l = g << 2
	if 1073741823 < uint32(b) {
		d = k
		e = l
		goto a
	}
	if 2147483645 <= uint32(l) {
		d = k
		e = l
		goto a
	}
	z = m.Env.Realloc(m, j, h)
	a = m.M
	if z == 0 {
		goto d
	}
	r = z
	s = l
	goto c
s:
	A = f << 2
	if A == 0 {
		r = n
		s = g
		goto c
	}
	base.MemoryCopy(m, n, j, A)
	r = n
	s = g
	goto c
d:
	d = 4
	e = h
	goto a
r:
	n = m.Env.Malloc(m, h)
	a = m.M
	if n != 0 {
		goto s
	}
	goto d
	goto d
}
func Fn2884(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var i, N, c, O, j, p, q, r, g, P, s, t, u, d int32
	var k, Q, v, w, x, y, l, z, R, A, B, C, f, n, D, E int64
	var b, F, G, H, o, h, I, J, K, L, e int64
	_ = P
	i = 0
	k = 0
	N = m.G0
	c = N - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2047
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	if l1 < -342 {
		e = k
		d = i
		goto a
	}
	if l2 == 0 {
		e = k
		d = i
		goto a
	}
	if 308 < l1 {
		goto b
	}
	O = m.G1
	j = base.I32_wrap_i64(l1)
	p = O + 463600 + j<<4
	Q = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[23])))
	v = 0
	w = base.I64_clz(l2)
	x = l2 << (uint(w) % 64)
	m.Env.X__multi3(m, c+16, Q, v, x, v)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(c)+16))
	l = *(*int64)(unsafe.Add(a, uint32(c)+24))
	z = 511
	if l&z != z {
		f = l
		n = y
		goto c
	}
	R = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	A = 0
	m.Env.X__multi3(m, c, R, A, x, A)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(c)+8))
	C = B + y
	f = base.I64_extend_i32_u(base.B2i32(uint64(C) < uint64(B))) + l
	n = C
c:
	q = base.I32_wrap_i64(w)
	D = int64(uint64(f) >> 63)
	r = base.I32_wrap_i64(D)
	if n != -1 {
		goto d
	}
	if 82 < uint64(l1+27) {
		goto e
	}
d:
	E = D + 9
	b = int64(uint64(f) >> (uint(E) % 64))
	g = j*217706>>16 - q + r + 63
	if g < -1022 {
		goto f
	}
	if b<<(uint(E)%64) == f {
		goto g
	}
	F = b
h:
	if b&3 == 1 {
		goto i
	}
	G = b
j:
	if uint64(n) < 2 {
		goto k
	}
	H = b
l:
	if uint64(l1+4) < 28 {
		goto m
	}
	o = b
n:
	h = o&1 + o
	P = base.B2i32(18014398509481983 < uint64(h))
	if 18014398509481983 < uint64(h) {
		goto o
	}
	s = 1023
p:
	t = s + g
	if 2046 < uint32(t) {
		goto b
	}
	if 18014398509481983 < uint64(h) {
		goto q
	}
	I = int64(uint64(h)>>1) & 9218868437227405311
r:
	e = I
	d = t
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
b:
	m.G0 = c + 32
	return
e:
	u = r ^ 1
	e = f << (uint(base.I64_extend_i32_u(u)) % 64)
	d = j*217706>>16 - (u + q) + -31692
	goto a
f:
	if uint32(g) < 4294966211 {
		e = 0
		d = i
		goto a
	}
	J = int64(uint64(b) >> (uint(base.I64_extend_i32_u(-1022-g)) % 64))
	K = 1
	L = J&K + J
	e = int64(uint64(L) >> (uint(K) % 64))
	d = base.B2i32(9007199254740991 < uint64(L))
	goto a
g:
	F = b & 72057594037927932
	goto h
i:
	G = F
	goto j
k:
	H = G
	goto l
m:
	o = H
	goto n
o:
	s = 1024
	goto p
q:
	I = 0
	goto r
}
func Fn2896(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, e, o, p, q, r, i, c, s, t, u, v, w, x, y int32
	var g, z, A, P, Q, d, j, B, R, C, k, S, T, U, V, W int32
	var D, X, Y, Z, aa, ab, ac int32
	var f, E, ad, F, ae, h, G, af, H, ag, I, l, J, K, ah, L int64
	var N, n, ai, aj int64
	O = m.G0
	b = O - 16
	m.G0 = b
	switch l1 {
	case 0:
		goto e
	case 1:
		goto a
	default:
	}
	if base.I32_popcnt(l1) == 1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto a
	}
	o = (e + -1) & 1073741823
	p = o + 1
	q = 3
	r = p & q
	f = base.I64_extend_i32_u(l1)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(q) {
		y = i
		J = 0
		goto g
	}
	c = i
	s = p & 2147483644
	E = 0
h:
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	F = ad*f + E
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(F)
	t = c + 4
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	h = 32
	G = ae*f + int64(uint64(F)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(G)
	u = c + 8
	af = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	H = af*f + int64(uint64(G)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(H)
	v = c + 12
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	I = ag*f + int64(uint64(H)>>(uint(h)%64))
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(I)
	l = int64(uint64(I) >> (uint(h) % 64))
	w = c + 16
	x = s + -4
	if x != 0 {
		c = w
		s = x
		E = l
		goto h
	}
	if r == 0 {
		n = l
		goto i
	}
	y = w
	J = l
g:
	g = y
	z = r
	K = J
j:
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	L = ah*f + K
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(L)
	N = int64(uint64(L) >> 32)
	A = z + -1
	if A != 0 {
		g = g + 4
		z = A
		K = N
		goto j
	}
	n = N
i:
	if n == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != P {
		D = i
		goto b
	}
	Q = m.G0
	d = Q - 16
	m.G0 = d
	j = 4
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = B << 1
	if uint32(j) < uint32(C) {
		goto k
	}
	k = j
l:
	Fn2992(m, d+j, B, R, k)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if S != 1 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, T, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto a
f:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == -1 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
d:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	aj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 1
	*(*int32)(unsafe.Add(a, uint32(D+e<<2))) = base.I32_wrap_i64(n)
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = W
	goto b
k:
	k = C
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	m.G0 = d + 16
	goto o
c:
	Fn2996(m, b, l0, 0, base.I32_ctz(l1))
	a = m.M
	goto d
n:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ab != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	goto d
}
func Fn2900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, r, d, h, s, i, t, j, u, k, v, l, w, n, x int32
	var o, y, p, z, f, e, A, B, C, q, c int32
	if !(uint32(l3) < uint32(l2)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
		*(*int32)(unsafe.Add(a, uint32(l0))) = 6
		return
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l3))))
	switch g + -43 {
	case 0, 2:
		goto d
	default:
	}
	if uint32((g+-48)&255) < 10 {
		b = l3
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	return
c:
	if uint32(b) < uint32(l2) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 6
	return
d:
	b = l3 + 1
	goto c
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b))))
	if 9 < uint32((r+-48)&255) {
		goto f
	}
	d = l2 + (b ^ -1)
	if d == 0 {
		goto b
	}
	h = b + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	if 9 < uint32((s+-48)&255) {
		c = h
		goto a
	}
	if d == 1 {
		goto b
	}
	i = b + 2
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	if 9 < uint32((t+-48)&255) {
		c = i
		goto a
	}
	if d == 2 {
		goto b
	}
	j = b + 3
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	if 9 < uint32((u+-48)&255) {
		c = j
		goto a
	}
	if d == 3 {
		goto b
	}
	k = b + 4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	if 9 < uint32((v+-48)&255) {
		c = k
		goto a
	}
	if d == 4 {
		goto b
	}
	l = b + 5
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l))))
	if 9 < uint32((w+-48)&255) {
		c = l
		goto a
	}
	if d == 5 {
		goto b
	}
	n = b + 6
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	if 9 < uint32((x+-48)&255) {
		c = n
		goto a
	}
	if d == 6 {
		goto b
	}
	o = b + 7
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	if 9 < uint32((y+-48)&255) {
		c = o
		goto a
	}
	if d == 7 {
		goto b
	}
	p = b + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p))))
	if 10 <= uint32((z+-48)&255) {
		c = p
		goto a
	}
	f = b + 9
	if uint32(l2) <= uint32(f) {
		c = f
		goto a
	}
	e = f
g:
	A = m.G1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A+201386+B))))
	if C != 1 {
		c = e
		goto a
	}
	q = e + 1
	if l2 != q {
		e = q
		goto g
	}
b:
	c = l2
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	return
}
func Fn2929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, c, i, E, e, j, F, k, G, H, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, f, b, D, I int32
	var g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c+-2) < 62 {
		goto c
	}
	if h&1 != 0 {
		goto d
	}
	i = m.Env.PyUnicode_FromStringAndSize(m, d, c)
	a = m.M
	if i != 0 {
		g = i
		goto b
	}
	E = m.G1
	Fn167(m, E+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2748(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return g
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		D = l
		goto f
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25]))) = 0
	if o != 0 {
		b = o
		goto a
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26]))) = 0
	if q != 0 {
		b = q
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))) = 0
	if s != 0 {
		b = s
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28]))) = 0
	if u != 0 {
		b = u
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29]))) = 0
	if w != 0 {
		b = w
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30]))) = 0
	if y != 0 {
		b = y
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31]))) = 0
	if A != 0 {
		b = A
		goto a
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[32]))) = 0
	if C != 0 {
		b = C
		goto a
	}
	f = m.Env.Malloc(m, int32(40))
	a = m.M
	if f == 0 {
		goto e
	}
	Fn2974(m, f)
	a = m.M
	b = f
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	D = b
f:
	I = Fn2975(m, D, d, c, h&1)
	a = m.M
	g = I
	goto b
d:
	if uint32(c) < 2 {
		goto g
	}
	e = m.Env.PyUnicode_New(m, c, int32(127))
	a = m.M
	if e == 0 {
		goto h
	}
	j = m.Env.PyUnicode_DATA(m, e)
	a = m.M
	if c == 0 {
		goto i
	}
	base.MemoryCopy(m, j, d, c)
i:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(j+c))) = uint8(F)
	return e
h:
	H = m.G1
	Fn167(m, H+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	k = m.Env.PyUnicode_FromStringAndSize(m, d, c)
	a = m.M
	if k != 0 {
		g = k
		goto b
	}
	G = m.G1
	Fn167(m, G+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, f, g, h, i, q, r, s, t, u, j, v, w, x int32
	var c, y, k, z int32
	var d, l, e, n, A int64
	_ = p
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	p = base.B2i32(l5 == 1)
	if l5 == 1 {
		f = 8
	} else {
		f = 9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	g = m.G1
	if l5 == 1 {
		h = g + 205558
	} else {
		h = g + 205566
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if i == 0 {
		t = m.G2
		l = base.I64_extend_i32_u(t+8) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = l | base.I64_extend_i32_u(l1)
		u = m.G1
		Fn214(m, b+28, u+32302, b+40)
		a = m.M
		e = l
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
		q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
		r = m.G2
		d = base.I64_extend_i32_u(r+8) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = d | base.I64_extend_i32_u(l1)
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = d | base.I64_extend_i32_u(b+88)
		s = m.G1
		Fn214(m, b+28, s+32299, b+40)
		a = m.M
		e = d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e | base.I64_extend_i32_u(b+20)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e | base.I64_extend_i32_u(b+12)
	j = m.G2
	n = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(j+32)<<(uint(n)%64) | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(j+33)<<(uint(n)%64) | base.I64_extend_i32_u(b+28)
	v = m.G1
	Fn214(m, b+76, v+34341, b+40)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(b)+32))
		m.Env.Free(m, x)
		a = m.M
	}
	Fn3079(m, b+76, l4, l5)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
		A = *(*int64)(unsafe.Add(a, uint32(b)+76))
		*(*int64)(unsafe.Add(a, uint32(c))) = A
		k = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
		z = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z + 525828
		m.G0 = b + 96
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3125(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, aa, b, ab, L, f, u, q, ac, ad, g, v, N, O, P, r int32
	var w, ae, Q, s, R, x, S, e, c, y, T, af, z, ag, k, A int32
	var B, C, U, ah, h, D, ai, aj, E, l, V, ak, t, i, d, W int32
	var al, F, am, n, G, H, I, X, an, j, J, ao, ap, K, o, Y int32
	var aq, ar int32
	var Z, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	var aH, aI, aJ, aK, aL, aM, aN int64
	p = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(ab)
	L = 10
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	q = p
f:
	Fn3816(m, b+8, b+16)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac != 0 {
		q = q + 1
		goto f
	}
	if f == 0 {
		g = q
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u+f+-1))))
	g = q + base.B2i32(ad == 10)
g:
	if uint32(g) < 2 {
		x = 0
		goto e
	}
	if uint32(g) < 1000 {
		r = g
		w = 10
		goto h
	}
	v = g
	N = 10
i:
	O = base.I32_div_u_s(v, int32(10000))
	P = N + -4
	if 9999999 < uint32(v) {
		v = O
		N = P
		goto i
	}
	r = O
	w = P
h:
	if uint32(r) <= 9 {
		Q = r
		s = w
		goto j
	}
	ae = base.I32_div_u_s(r&65535, int32(100))
	Q = ae
	s = w + -2
j:
	if Q == 0 {
		goto k
	}
	R = s + -1
l:
	x = 10 - R
e:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	Z = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	e = b + 16
	c = b + 56
	Fn3817(m, e, c, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = Z
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T == af {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != ag {
		goto n
	}
	Fn3221(m, b+28)
	a = m.M
n:
	k = z + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = A + z*24
	av = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(B))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = ax
	if uint32(k) < 2 {
		goto b
	}
	if uint32(k) < 21 {
		goto o
	}
	Fn3678(m, A, k)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t == 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	i = b + 16
	d = b + 56
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if W == al {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F != am {
		goto q
	}
	Fn3221(m, b+28)
	a = m.M
q:
	n = F + 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = n
	G = *(*int32)(unsafe.Add(a, uint32(i)+16))
	H = G + F*24
	aE = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(H))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = aG
	if uint32(n) < 2 {
		goto d
	}
	if uint32(n) < 21 {
		goto r
	}
	Fn3678(m, G, n)
	a = m.M
a:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ar
	aK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aN
	m.G0 = b + 80
	return
k:
	if s == 10 {
		x = 0
		goto e
	}
	R = s
	goto l
b:
	goto c
m:
	C = T + -1
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(U) <= uint32(C) {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = ah + C*12
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if D != ai {
		goto t
	}
	Fn3221(m, h)
	a = m.M
t:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = aj + D*24
	ay = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(E))) = aA
	l = D + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	if uint32(l) < 2 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(l) < 21 {
		goto u
	}
	Fn3678(m, V, l)
	a = m.M
	goto c
o:
	Fn3815(m, A, k)
	a = m.M
	goto b
s:
	ak = m.G1
	Fn234(m, C, U, ak+571796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn3815(m, V, l)
	a = m.M
	goto c
d:
	goto a
p:
	I = W + -1
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(X) <= uint32(I) {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = an + I*12
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if J != ao {
		goto w
	}
	Fn3221(m, j)
	a = m.M
w:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = ap + J*24
	aH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(K))) = aJ
	o = J + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	if uint32(o) < 2 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(o) < 21 {
		goto x
	}
	Fn3678(m, Y, o)
	a = m.M
	goto a
r:
	Fn3815(m, G, n)
	a = m.M
	goto d
v:
	aq = m.G1
	Fn234(m, I, X, aq+571796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn3815(m, Y, o)
	a = m.M
	goto a
}
func Fn3129(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, c, d, z, A, B, aa, C, ab, p, b, q, D, E, F, ac int32
	var h, ad, G, ae, H, j, r, k, I, af, g, s, J, K, ag, L int32
	var N, t, u, ah, ai, aj, ak, al, am, l, n, v, w, O, P, x int32
	var Q, o, y, an, i, ao, R, S, T, U, V, W, X, ap, e, aq int32
	var Y, ar, f, as int32
	var at int64
	Z = m.G0
	c = Z - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	z = 12
	A = l2 * z
	B = A + -12
	aa = base.I32_div_u_s(B, z)
	C = d + aa
	if uint32(C) < uint32(d) {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = B
	b = C
	q = l1 + 12
d:
	if p == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+8)))
	E = D + b
	if uint32(D) <= uint32(E) {
		p = p + -12
		b = E
		q = q + 12
		goto d
	}
c:
	F = m.G1
	ac = m.G0
	h = ac - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 53
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 211029
	ad = m.G2
	G = 8
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(ad+G)<<32 | base.I64_extend_i32_u(h)
	ae = m.G1
	Fn217(m, ae+3861, h+G, F+534492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if b <= -1 {
		goto f
	}
	if b != 0 {
		goto g
	}
	j = 1
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	if uint32(d) <= uint32(b) {
		goto i
	}
	k = c + 4
	I = 1
	af = m.G0
	g = af - 16
	m.G0 = g
	s = d + 0
	if uint32(d) <= uint32(s) {
		goto j
	}
	J = 0
	Fn257(m, J, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Y = m.G1
	ar = m.G0
	f = ar - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y + 211082
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y + 534476
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	X = m.G1
	ap = m.G0
	e = ap - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X + 211082
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X + 534476
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn194(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = m.G1
	Fn217(m, W+202154, 35, W+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	H = m.Env.Malloc(m, b)
	a = m.M
	if H == 0 {
		goto m
	}
	j = H
	goto h
a:
	O = w + d
	P = b - O
	if l2 == 1 {
		V = P
		goto n
	}
	x = v + O
	Q = A + -12
	o = l1 + 20
	y = P
o:
	if y == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(o+-4)))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = 10
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ao)
	R = y + -1
	if uint32(R) < uint32(i) {
		goto k
	}
	S = x + 1
	if i == 0 {
		goto p
	}
	base.MemoryCopy(m, S, an, i)
p:
	T = R - i
	U = Q + -12
	if U != 0 {
		x = S + i
		Q = U
		o = o + 12
		y = T
		goto o
	}
	V = T
n:
	at = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b - V
	m.G0 = c + 16
	return
b:
	if d == 0 {
		v = l
		w = n
		goto a
	}
	base.MemoryCopy(m, l+n, ab, d)
	v = l
	w = n
	goto a
i:
	if d == 0 {
		v = j
		w = r
		goto a
	}
	l = j
	n = r
	goto b
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = al
	n = am
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	L = 8
	N = K << 1
	if uint32(s) < uint32(N) {
		goto r
	}
	t = s
s:
	if uint32(t) < uint32(L) {
		goto t
	}
	u = t
u:
	Fn3691(m, g+4, K, ag, u, I, I)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ah != 1 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, ai, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	t = N
	goto s
t:
	u = L
	goto u
v:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ak
	m.G0 = g + 16
	goto q
}
func Fn3193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, X, j, k, G, H, Y, Z, l, n, I, J, o, aa, ab, p int32
	var K, b, L, f, q, ac, ad, r, N, c, ae, g, af, s, t, O int32
	var P, u, ag, ah, h, Q, ai, aj, v, w, R, S, x, ak, al, i int32
	var d, am, T, e, an, y, z, U, V, ao, ap, A, B, C, D, E int32
	var F int32
	var aq, ar, as, at, au, av, aw, ax int64
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(j) < uint32(k) {
		G = j
	} else {
		G = k
	}
	H = m.Env.Memcmp(m, W, X, G)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(l) < uint32(n) {
		I = l
	} else {
		I = n
	}
	J = m.Env.Memcmp(m, Y, Z, I)
	a = m.M
	if J != 0 {
		o = J
	} else {
		o = l - n
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if o != 0 {
		p = base.B2i32(o < 0)
	} else {
		p = base.B2i32(uint32(aa) < uint32(ab))
	}
	if p != 0 {
		K = 48
	} else {
		K = 32
	}
	b = l0 + K
	if p != 0 {
		L = 32
	} else {
		L = 48
	}
	f = l0 + L
	if H != 0 {
		q = H
	} else {
		q = j - k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if q != 0 {
		r = base.B2i32(q < 0)
	} else {
		r = base.B2i32(uint32(ac) < uint32(ad))
	}
	N = 4
	c = l0 + (r^1)<<(uint(N)%32)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = l0 + r<<(uint(N)%32)
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(s) < uint32(t) {
		O = s
	} else {
		O = t
	}
	P = m.Env.Memcmp(m, ae, af, O)
	a = m.M
	if P != 0 {
		u = P
	} else {
		u = s - t
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if u != 0 {
		h = base.B2i32(u < 0)
	} else {
		h = base.B2i32(uint32(ag) < uint32(ah))
	}
	if h != 0 {
		Q = c
	} else {
		Q = b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(v) < uint32(w) {
		R = v
	} else {
		R = w
	}
	S = m.Env.Memcmp(m, ai, aj, R)
	a = m.M
	if S != 0 {
		x = S
	} else {
		x = v - w
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if x != 0 {
		i = base.B2i32(x < 0)
	} else {
		i = base.B2i32(uint32(ak) < uint32(al))
	}
	if i != 0 {
		d = f
	} else {
		d = Q
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i != 0 {
		T = b
	} else {
		T = c
	}
	if h != 0 {
		e = g
	} else {
		e = T
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(y) < uint32(z) {
		U = y
	} else {
		U = z
	}
	V = m.Env.Memcmp(m, am, an, U)
	a = m.M
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if h != 0 {
		A = b
	} else {
		A = g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ar
	if V != 0 {
		B = V
	} else {
		B = y - z
	}
	if B != 0 {
		C = base.B2i32(B < 0)
	} else {
		C = base.B2i32(uint32(ap) < uint32(ao))
	}
	if C != 0 {
		D = d
	} else {
		D = e
	}
	as = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = at
	if C != 0 {
		E = e
	} else {
		E = d
	}
	au = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = au
	av = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = av
	if i != 0 {
		F = c
	} else {
		F = f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = ax
	return
}
func Fn3216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, h, c, l, aj, B, C, i, j, n, o, k, r, D, E, F int32
	var G, H, I, s, J, K, L, N, t, ak, al, g, u, O, am, P int32
	var v, an, ao, ap, aq, ar, w, Q, R, b, p, x, y, as, z, S int32
	var T, U, at, au, V, W, q, X, Y, Z, av, aw, aa, d, ax, ay int32
	var az, aA, aB, ab, e, aC, aD, aE, aF, ac, f, aG, aH, A, aI, ad int32
	var ae, aJ, aK int32
	var af, ag, ah int64
	ai = m.G0
	h = ai - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = 0
	C = 1
	i = B
	j = c
	n = C
	o = C
	k = B
e:
	if uint32(l) <= uint32(k) {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = 3
	E = i << (uint(D) % 32)
	F = r + E
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = aj + k<<(uint(D)%32)
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(I) < uint32(G) {
		goto g
	}
	s = I
h:
	J = 4
	K = *(*int32)(unsafe.Add(a, uint32(F+J)))
	L = H + J
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(K) < uint32(N) {
		goto i
	}
	t = N
j:
	if uint32(t) < uint32(s) {
		b = j
		p = r
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != ak {
		w = r
		goto c
	}
	al = m.G0
	g = al - 16
	m.G0 = g
	u = 4
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = O << 1
	if uint32(u) < uint32(P) {
		goto k
	}
	v = u
l:
	Fn3691(m, g+u, O, am, v, 4, 8)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if an != 1 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, ao, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	A = h + 4
	aI = m.G1
	ad = aI + 534444
	ae = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if aJ != 1 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Fn241(m, ae, aK, b, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aE = m.G1
	aF = m.G0
	ac = 32
	f = aF - ac
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	aG = m.G2
	ah = base.I64_extend_i32_u(aG+ac) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ah | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ah | base.I64_extend_i32_u(f+12)
	aH = m.G1
	Fn217(m, aH+1375, f+16, aE+534812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G1
	aB = m.G0
	ab = 32
	e = aB - ab
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	aC = m.G2
	ag = base.I64_extend_i32_u(aC+ab) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ag | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ag | base.I64_extend_i32_u(e+12)
	aD = m.G1
	Fn217(m, aD+1375, e+16, aA+534796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = h + 16
	return
d:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto a
q:
	av = m.G1
	aw = m.G0
	aa = 32
	d = aw - aa
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	ax = m.G2
	af = base.I64_extend_i32_u(ax+aa) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = af | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = af | base.I64_extend_i32_u(d+12)
	ay = m.G1
	Fn217(m, ay+1375, d+16, av+534780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(b) <= uint32(i) {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(p+E+4)))
	y = *(*int32)(unsafe.Add(a, uint32(L)))
	as = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto r
	}
	z = o
s:
	if uint32(x) < uint32(y) {
		goto t
	}
	S = l
u:
	if uint32(z) < uint32(S) {
		goto v
	}
	if uint32(b) < uint32(c) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if b == c {
		goto w
	}
	T = b - c
	U = T << 3
	if U == 0 {
		goto x
	}
	base.MemoryCopy(m, p, p+c<<3, U)
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
w:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if au != 0 {
		goto y
	}
	V = 0
z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(V)
	goto a
g:
	s = G
	goto h
i:
	t = K
	goto j
c:
	Q = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = w + j<<3
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(R))) = s
	b = Q
	p = w
	goto b
A:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = ar
	goto c
k:
	v = P
	goto l
m:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	m.G0 = g + 16
	goto A
v:
	W = z + 1
	if as == 0 {
		goto B
	}
	q = n
	X = W
	Y = o
	Z = k
C:
	if uint32(q) < uint32(b) {
		i = q
		j = b
		n = X
		o = Y
		k = Z
		goto e
	}
	goto q
r:
	z = n
	goto s
t:
	S = c
	goto u
y:
	V = at
	goto z
B:
	q = i
	X = n
	Y = W
	Z = o
	goto C
o:
	Fn241(m, 0, ae, b, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, h, c, l, al, B, C, i, j, n, o, k, r, D, E, F int32
	var G, H, I, s, J, K, L, N, t, am, an, g, u, O, ao, P int32
	var v, Q, ap, aq, ar, as, at, w, R, S, T, b, p, x, y, au int32
	var z, U, V, W, av, aw, X, Y, q, Z, aa, ab, ax, ay, ac, d int32
	var az, aA, aB, aC, aD, ad, e, aE, aF, aG, aH, ae, f, aI, aJ, A int32
	var aK, af, ag, aL, aM int32
	var ah, ai, aj int64
	ak = m.G0
	h = ak - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = 0
	C = 1
	i = B
	j = c
	n = C
	o = C
	k = B
e:
	if uint32(l) <= uint32(k) {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = 1
	E = i << (uint(D) % 32)
	F = r + E
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	H = al + k<<(uint(D)%32)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if uint32(I) < uint32(G) {
		goto g
	}
	s = I
h:
	J = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(F+J))))
	L = H + J
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32(K) < uint32(N) {
		goto i
	}
	t = N
j:
	if uint32(t) < uint32(s) {
		b = j
		p = r
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != am {
		w = r
		goto c
	}
	an = m.G0
	g = an - 16
	m.G0 = g
	u = 4
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = O << 1
	if uint32(u) < uint32(P) {
		goto k
	}
	v = u
l:
	Q = 1
	Fn3691(m, g+u, O, ao, v, Q, 2)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ap != Q {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aq, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	A = h + 4
	aK = m.G1
	af = aK + 534444
	ag = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if aL != 1 {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	Fn241(m, ag, aM, b, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aG = m.G1
	aH = m.G0
	ae = 32
	f = aH - ae
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	aI = m.G2
	aj = base.I64_extend_i32_u(aI+ae) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aj | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aj | base.I64_extend_i32_u(f+12)
	aJ = m.G1
	Fn217(m, aJ+1375, f+16, aG+534812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G1
	aD = m.G0
	ad = 32
	e = aD - ad
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	aE = m.G2
	ai = base.I64_extend_i32_u(aE+ad) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai | base.I64_extend_i32_u(e+12)
	aF = m.G1
	Fn217(m, aF+1375, e+16, aC+534796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = h + 16
	return
d:
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto a
q:
	ax = m.G1
	ay = m.G0
	ac = 32
	d = ay - ac
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	az = m.G2
	ah = base.I64_extend_i32_u(az+ac) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ah | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ah | base.I64_extend_i32_u(d+12)
	aA = m.G1
	Fn217(m, aA+1375, d+16, ax+534780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(b) <= uint32(i) {
		goto p
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p+E+1))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	au = base.B2i32(uint32(x) < uint32(y))
	if uint32(x) < uint32(y) {
		goto r
	}
	z = o
s:
	if uint32(x) < uint32(y) {
		goto t
	}
	U = l
u:
	if uint32(z) < uint32(U) {
		goto v
	}
	if uint32(b) < uint32(c) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if b == c {
		goto w
	}
	V = b - c
	W = V << 1
	if W == 0 {
		goto x
	}
	base.MemoryCopy(m, p, p+c<<1, W)
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
w:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aw != 0 {
		goto y
	}
	X = 0
z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(X)
	goto a
g:
	s = G
	goto h
i:
	t = K
	goto j
c:
	R = 1
	S = j + R
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	T = w + j<<(uint(R)%32)
	*(*uint8)(unsafe.Add(a, uint32(T)+1)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(s)
	b = S
	p = w
	goto b
A:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = at
	goto c
k:
	v = P
	goto l
m:
	as = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = as
	m.G0 = g + 16
	goto A
v:
	Y = z + 1
	if au == 0 {
		goto B
	}
	q = n
	Z = Y
	aa = o
	ab = k
C:
	if uint32(q) < uint32(b) {
		i = q
		j = b
		n = Z
		o = aa
		k = ab
		goto e
	}
	goto q
r:
	z = n
	goto s
t:
	U = c
	goto u
y:
	X = av
	goto z
B:
	q = i
	Z = n
	aa = Y
	ab = o
	goto C
o:
	Fn241(m, 0, ag, b, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3234(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, t, R, b, j, u, f, v, S, T, w, x, y, z, g, A int32
	var U, V, B, h, C, W, c, k, D, l, E, X, F, n, o, Y int32
	var Z, aa, ab, ac, p, G, q, ad, d, r, e, H, I, ae, J, s int32
	var K, L, N, i, O, af, ag, P, ah int32
	var ai int64
	Q = m.G0
	t = Q - 16
	m.G0 = t
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if R == -1 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != -1 {
		goto g
	}
	if b == 0 {
		goto a
	}
	f = j
	v = b
h:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.Env.Free(m, T)
	a = m.M
i:
	w = v + -1
	if w != 0 {
		f = f + 16
		v = w
		goto h
	}
a:
	m.G0 = t + 16
	return
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(u-h) {
		goto j
	}
	C = 16
	W = m.G0
	c = W - C
	m.G0 = c
	k = b + h
	if uint32(b) <= uint32(k) {
		goto k
	}
	D = 0
	Fn257(m, D, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == -1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		goto l
	}
	g = y
	A = z
m:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.Env.Free(m, V)
	a = m.M
n:
	B = A + -1
	if B != 0 {
		g = g + 16
		A = B
		goto m
	}
l:
	if x == 0 {
		goto c
	}
	m.Env.Free(m, y)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ah == -1 {
		goto a
	}
	Fn3237(m, l0)
	a = m.M
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	if j+q == e+16 {
		goto b
	}
	i = e + 20
	O = int32(uint32(q-d+-16) >> 4)
p:
	af = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	if af == 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.Free(m, ag)
	a = m.M
q:
	P = O + -1
	if P != 0 {
		i = i + 16
		O = P
		goto p
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	goto b
e:
	G = 4
	q = b << (uint(G) % 32)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = 0
	r = p
r:
	e = j + d
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if H == -1 {
		goto o
	}
	I = 12
	ae = *(*int32)(unsafe.Add(a, uint32(e+I)))
	J = 4
	ai = *(*int64)(unsafe.Add(a, uint32(e+J)))
	s = ad + p<<(uint(G)%32) + d
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	*(*int64)(unsafe.Add(a, uint32(s+J))) = ai
	*(*int32)(unsafe.Add(a, uint32(s+I))) = ae
	K = r + 1
	L = d + 16
	if q != L {
		d = L
		r = K
		goto r
	}
	N = K
	goto d
j:
	if b == 0 {
		N = h
		goto d
	}
	p = h
	goto e
s:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = ac
	goto e
k:
	l = 4
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = E << 1
	if uint32(k) < uint32(F) {
		goto t
	}
	n = k
u:
	if uint32(n) < uint32(l) {
		goto v
	}
	o = n
w:
	Fn3157(m, c+l, E, X, o, 4, C)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y != 1 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, Z, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	n = F
	goto u
v:
	o = l
	goto w
x:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	m.G0 = c + 16
	goto s
}
func Fn3267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, E, b, F, G, H, I, s, J, t, g, K, L, N, O, h int32
	var P, u, v, c, w, e, k, x, y, l, i, z, Q, R, A, n int32
	var j, o, B, S, T, U, V, W, X, Y, Z, p, q, r, aa, ab int32
	var C, ac, D, ad, d int32
	var ae, af, ag, ah, ai, aj, ak, al, am int64
	f = 0
	E = m.G0
	b = E - 96
	m.G0 = b
	if l1 != 1 {
		d = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3307(m, b+64, F, l2, l3, l3)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == -1 {
		d = f
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	ae = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	I = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I == 0 {
		goto g
	}
	s = b + 32
	Fn3227(m, s)
	a = m.M
	Fn3228(m, s)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.Env.Free(m, J)
	a = m.M
	d = f
a:
	m.G0 = b + 96
	return d
h:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if t == -1 {
		d = f
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = am
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if L != 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if N == O {
		goto d
	}
c:
	h = m.Env.Malloc(m, l3)
	a = m.M
	if h == 0 {
		goto h
	}
	if l3 == 0 {
		goto i
	}
	base.MemoryCopy(m, h, l2, l3)
i:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	u = b + 32
	v = 1
	c = b + 64
j:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == 5 {
		goto k
	}
	if w != 6 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < 2 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = e * 28
	y = 0
	l = y
	i = y
l:
	z = *(*int32)(unsafe.Add(a, uint32(k+l+24)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if Q != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if R != 0 {
		goto e
	}
	A = l + 28
	if x != A {
		l = A
		i = i + 1
		goto l
	}
b:
	p = 0
f:
	m.Env.Free(m, h)
	a = m.M
	if p != 0 {
		goto d
	}
	q = l2
	r = l3
m:
	if r == 0 {
		goto n
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ab = Fn3273(m, b+64, aa)
	a = m.M
	if ab != 0 {
		q = q + 1
		r = r + -1
		goto m
	}
d:
	C = b + 64
	Fn3227(m, C)
	a = m.M
	Fn3228(m, C)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.Env.Free(m, ac)
	a = m.M
	d = 1
	goto a
n:
	D = b + 64
	Fn3227(m, D)
	a = m.M
	Fn3228(m, D)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.Env.Free(m, ad)
	a = m.M
	d = 0
	goto a
k:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c = Z
	goto j
e:
	n = k + x
	j = e + -1
	o = e * -28
o:
	if o == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	S = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if S != 1 {
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if T == 0 {
		n = n + -28
		j = j + -1
		o = o + 28
		goto o
	}
q:
	U = Fn3310(m, k, e, j, u, v)
	a = m.M
	if U != 0 {
		p = 1
		goto f
	}
	if i == j {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = Fn3310(m, W, X, i, u, v)
	a = m.M
	p = Y
	goto f
p:
	V = m.G1
	Fn247(m, V+532288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3296(m *base.Module, l0 int32) {
	a := m.M
	var Q, R, q, r, e, c, f, s, g, t, h, i, u, j, v, w int32
	var k, x, y, z, A, B, S, T, C, D, U, E, V, F, G, l int32
	var n, H, I, b, J, o, K, W, X, L, Y, N, Z int32
	var aa, p, ab, O, P, d int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == 0 {
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, R)
		a = m.M
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if r == 0 {
	} else {
		e = 0
		for {
			c = q + e<<5
			f = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if f == 0 {
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)+12))
				if s == 0 {
				} else {
					g = *(*int32)(unsafe.Add(a, uint32(c)))
					aa = *(*int64)(unsafe.Add(a, uint32(g)))
					t = s
					h = g
					i = g + 8
					p = (aa ^ -1) & -9187201950435737472
					for {
						if p != 0 {
							k = h
							x = i
							d = p
						} else {
							u = h
							j = i
							for {
								v = j + 8
								w = u + -96
								ab = *(*int64)(unsafe.Add(a, uint32(j)))
								O = -9187201950435737472
								P = ab & O
								if P == O {
									u = w
									j = v
									continue
								}
								break
								break
							}
							k = w
							x = v
							d = P ^ -9187201950435737472
						}
						y = k + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(d)))>>3))*12
						z = y + -12
						A = *(*int32)(unsafe.Add(a, uint32(z)))
						B = *(*int32)(unsafe.Add(a, uint32(A)))
						*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
						if B != 1 {
						} else {
							S = *(*int32)(unsafe.Add(a, uint32(z)))
							T = *(*int32)(unsafe.Add(a, uint32(y+-8)))
							Fn1416(m, S, T)
							a = m.M
						}
						C = t + -1
						if C != 0 {
							t = C
							h = k
							i = x
							p = (d + -1) & d
							continue
						}
						break
						break
					}
				}
				D = f * 12 & -8
				if D+f == -25 {
				} else {
					U = *(*int32)(unsafe.Add(a, uint32(c)))
					m.Env.Free(m, U-D+-16)
					a = m.M
				}
			}
			E = e + 1
			if E != r {
				e = E
				continue
			}
			break
			break
		}
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if V == 0 {
	} else {
		m.Env.Free(m, q)
		a = m.M
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if G == 0 {
	} else {
		l = 0
		for {
			n = F + l*12
			H = *(*int32)(unsafe.Add(a, uint32(n)+4))
			I = *(*int32)(unsafe.Add(a, uint32(n)+8))
			if I == 0 {
			} else {
				b = H
				J = I
				for {
					o = *(*int32)(unsafe.Add(a, uint32(b)))
					if o == 0 {
					} else {
						K = *(*int32)(unsafe.Add(a, uint32(o)))
						*(*int32)(unsafe.Add(a, uint32(o))) = K + -1
						if K != 1 {
						} else {
							W = *(*int32)(unsafe.Add(a, uint32(b)))
							X = *(*int32)(unsafe.Add(a, uint32(b+4)))
							Fn1416(m, W, X)
							a = m.M
						}
					}
					L = J + -1
					if L != 0 {
						b = b + 8
						J = L
						continue
					}
					break
					break
				}
			}
			Y = *(*int32)(unsafe.Add(a, uint32(n)))
			if Y == 0 {
			} else {
				m.Env.Free(m, H)
				a = m.M
			}
			N = l + 1
			if N != G {
				l = N
				continue
			}
			break
			break
		}
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Z == 0 {
	} else {
		m.Env.Free(m, F)
		a = m.M
	}
	return
}
func Fn3312(m *base.Module, l0 int32) {
	a := m.M
	var c, p, G, d, q, H, e, r, b, s, t, f, u, I, g, v int32
	var J, w, h, x, K, i, y, L, j, z, N, O, P, Q, A, k int32
	var B, R, l, C, D, n, E, S, o, F int32
	var T, U int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1696))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p + -1
	if p != 1 {
	} else {
		Fn1418(m, c)
		a = m.M
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1324)))
	if G == 2 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+1312))
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = q + -1
		if q != 1 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(l0)+1316))
			Fn3133(m, d, H)
			a = m.M
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+1700))
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r + -1
	if r != 1 {
	} else {
		Fn3263(m, e)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1704))
	if b == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = s + -1
		if s != 1 {
		} else {
			Fn3263(m, b)
			a = m.M
		}
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1344)))
	if t == 255 {
	} else {
		if t == 2 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+1332))
			u = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = u + -1
			if u != 1 {
			} else {
				I = *(*int32)(unsafe.Add(a, uint32(l0)+1336))
				Fn3133(m, f, I)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v + -1
	if v != 1 {
	} else {
		Fn3263(m, g)
		a = m.M
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	if J == 2 {
	} else {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1372)))
		if w == 255 {
		} else {
			if w == 2 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(l0)+1360))
				x = *(*int32)(unsafe.Add(a, uint32(h)))
				*(*int32)(unsafe.Add(a, uint32(h))) = x + -1
				if x != 1 {
				} else {
					K = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
					Fn3133(m, h, K)
					a = m.M
				}
			}
		}
		i = *(*int32)(unsafe.Add(a, uint32(l0)+1376))
		y = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = y + -1
		if y != 1 {
		} else {
			Fn3263(m, i)
			a = m.M
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if L == -1 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
		z = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = z + -1
		if z != 1 {
		} else {
			Fn3263(m, j)
			a = m.M
		}
		N = *(*int32)(unsafe.Add(a, uint32(l0)+1392))
		if N == 0 {
		} else {
			O = *(*int32)(unsafe.Add(a, uint32(l0)+1396))
			m.Env.Free(m, O)
			a = m.M
		}
		P = *(*int32)(unsafe.Add(a, uint32(l0)+1404))
		if P == 0 {
		} else {
			Q = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
			m.Env.Free(m, Q)
			a = m.M
		}
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if T^2|U == 0 {
	} else {
		A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
		if A == 255 {
		} else {
			if A == 2 {
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
				B = *(*int32)(unsafe.Add(a, uint32(k)))
				*(*int32)(unsafe.Add(a, uint32(k))) = B + -1
				if B != 1 {
				} else {
					R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
					Fn3133(m, k, R)
					a = m.M
				}
			}
		}
		l = *(*int32)(unsafe.Add(a, uint32(l0)+640))
		C = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = C + -1
		if C != 1 {
		} else {
			Fn3263(m, l)
			a = m.M
		}
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+716)))
		if D == 255 {
		} else {
			if D == 2 {
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(l0)+704))
				E = *(*int32)(unsafe.Add(a, uint32(n)))
				*(*int32)(unsafe.Add(a, uint32(n))) = E + -1
				if E != 1 {
				} else {
					S = *(*int32)(unsafe.Add(a, uint32(l0)+708))
					Fn3133(m, n, S)
					a = m.M
				}
			}
		}
		o = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
		F = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = F + -1
		if F != 1 {
		} else {
			Fn3263(m, o)
			a = m.M
		}
	}
	return
}
func Fn3333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, e, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, d int32
	var f int64
	g = m.G0
	b = g - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch h {
	default:
		w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
		x = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
		*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(w)
		e = m.G2
		f = 32
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(e+32)<<(uint(f)%64) | base.I64_extend_i32_u(b+28)
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(e+370)<<(uint(f)%64) | base.I64_extend_i32_u(b+7)
		y = m.G1
		z = *(*int32)(unsafe.Add(a, uint32(l1)))
		A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		B = Fn306(m, z, A, y+1157, b+8)
		a = m.M
		d = B
	case 1:
		i = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
		j = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(j+32)<<32 | base.I64_extend_i32_u(b+28)
		k = m.G1
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		o = Fn306(m, l, n, k+1126, b+8)
		a = m.M
		d = o
	case 2:
		p = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
		q = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(q+32)<<32 | base.I64_extend_i32_u(b+28)
		r = m.G1
		s = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		u = Fn306(m, s, t, r+28975, b+8)
		a = m.M
		d = u
	case 3:
		v = *(*int32)(unsafe.Add(a, uint32(c)+4))
		switch v {
		default:
			C = m.G1
			D = *(*int32)(unsafe.Add(a, uint32(l1)))
			E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			F = *(*int32)(unsafe.Add(a, uint32(E)+12))
			G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+210518, 48)
			a = m.M
			d = G
		case 1:
			H = m.G1
			I = *(*int32)(unsafe.Add(a, uint32(l1)))
			J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			K = *(*int32)(unsafe.Add(a, uint32(J)+12))
			L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, H+210566, 46)
			a = m.M
			d = L
		case 2:
			N = *(*int32)(unsafe.Add(a, uint32(c)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
			O = m.G2
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(O+32)<<32 | base.I64_extend_i32_u(b+28)
			P = m.G1
			Q = *(*int32)(unsafe.Add(a, uint32(l1)))
			R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			S = Fn306(m, Q, R, P+29614, b+8)
			a = m.M
			d = S
		}
	}
	m.G0 = b + 32
	return d
}
func Fn3345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, b, l, X, Y, Z, aa, ab, ac, ad, E, n, ae, F, G, t int32
	var H, u, I, d, i, f, J, v, e, o, p, q, K, af, ag, w int32
	var ah, ai, x, L, N, aj, r, y, O, ak, z, al, A, am, B, j int32
	var s, an, P, k, ao, ap, aq, ar, as, at, Q, C, au, h, R, S int32
	var av int32
	var aw, ax, D, T, U, g, c, ay, az, V int64
	W = m.G0
	b = W - 48
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != 32 {
		goto i
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, X+459980, 3)
	a = m.M
	Q = ab
j:
	m.G0 = b + 48
	return Q
k:
	az = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	C = m.G1
	au = m.G0
	h = au - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 475994
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C + 532704
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 40
	R = m.G2
	V = 32
	S = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(R+28)<<(uint(V)%64) | base.I64_extend_i32_u(h+S)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(R+S)<<(uint(V)%64) | base.I64_extend_i32_u(h)
	av = m.G1
	Fn217(m, av+3518, h+16, C+532996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	ad = m.G1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ad+74968+l))))
	n = E & 127
	if -1 < base.I32_extend8_s(E) {
		goto l
	}
	if n == 0 {
		goto m
	}
	G = 1
	D = base.I64_extend_i32_u(n)<<8 | 92
	T = 2199023255552
n:
	U = T | D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(U)
	if G != 0 {
		d = 2
		goto f
	}
	t = base.I32_wrap_i64(int64(uint64(D) >> 24))
	if uint32((t+-97)&255) < 6 {
		goto o
	}
	H = t
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(H)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if uint32((u+-97)&255) < 6 {
		goto q
	}
	I = u
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(I)
	d = 4
f:
	i = b + 24
	f = b + 8
	if d == 0 {
		goto g
	}
	J = d + -7
	if uint32(d) < uint32(J) {
		goto s
	}
	v = J
t:
	e = 0
u:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	p = base.I32_extend8_s(o)
	if p < 0 {
		goto v
	}
	if ((b+11)&-4-f-e)&3 != 0 {
		goto w
	}
	if uint32(v) <= uint32(e) {
		j = e
		goto h
	}
	q = e
x:
	K = f + q
	af = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if (af|ag)&-2139062144 != 0 {
		j = q
		goto h
	}
	w = q + 8
	if uint32(w) < uint32(v) {
		q = w
		goto x
	}
	j = w
h:
	if uint32(d) <= uint32(j) {
		k = j
		goto b
	}
	s = j
y:
	an = int32(*(*int8)(unsafe.Add(a, uint32(f+s))))
	if an < 0 {
		k = s
		goto b
	}
	P = s + 1
	if d != P {
		s = P
		goto y
	}
g:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
z:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao == 1 {
		goto k
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	ap = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(ap+8)<<32 | base.I64_extend_i32_u(b+40)
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = Fn306(m, ar, as, aq+3861, b+24)
	a = m.M
	Q = at
	goto j
m:
	ae = m.G1
	F = ae + 477204
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(l)>>4)))))
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(F+l&15))))
	G = 0
	D = aw<<16 | ax<<24 | 30812
	T = 4398046511104
	goto n
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(n) | 1099511627776
	d = 1
	goto f
o:
	H = t + -32
	goto p
q:
	I = u + -32
	goto r
s:
	v = 0
	goto t
b:
	if uint32(k) < uint32(d) {
		e = k
		goto u
	}
	goto g
w:
	k = e + 1
	goto b
v:
	g = 1103806595072
	ah = m.G1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+76402+o))))
	switch ai + -2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		c = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto z
d:
	k = B + 1
	goto b
c:
	A = e + 2
	if uint32(d) <= uint32(A) {
		c = 0
		goto a
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(f+A))))
	if am <= -65 {
		B = A
		goto d
	}
	c = 2203318222848
	goto a
D:
	y = int32(*(*int8)(unsafe.Add(a, uint32(f+N))))
	switch o + -240 {
	case 0:
		goto E
	default:
	case 4:
		goto F
	}
	if 2 < uint32((p+15)&255) {
		c = g
		goto a
	}
	if y < -64 {
		goto e
	}
	c = g
	goto a
G:
	r = int32(*(*int8)(unsafe.Add(a, uint32(f+L))))
	switch o + -224 {
	case 0:
		goto H
	default:
	case 13:
		goto I
	}
	if uint32((p+31)&255) < 12 {
		goto J
	}
	if p&-2 != -18 {
		c = g
		goto a
	}
	if r < -64 {
		goto c
	}
	c = g
	goto a
K:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(f+x))))
	if -65 < aj {
		c = g
		goto a
	}
	B = x
	goto d
C:
	N = e + 1
	if uint32(N) < uint32(d) {
		goto D
	}
	c = 0
	goto a
B:
	L = e + 1
	if uint32(L) < uint32(d) {
		goto G
	}
	c = 0
	goto a
A:
	x = e + 1
	if uint32(x) < uint32(d) {
		goto K
	}
	c = 0
	goto a
I:
	if -97 < r {
		c = g
		goto a
	}
	goto c
H:
	if r&-32 == -96 {
		goto c
	}
	c = g
	goto a
J:
	if r < -64 {
		goto c
	}
	c = g
	goto a
e:
	O = e + 2
	if uint32(O) < uint32(d) {
		goto L
	}
	c = 0
	goto a
F:
	if -113 < y {
		c = g
		goto a
	}
	goto e
E:
	if uint32((y+112)&255) < 48 {
		goto e
	}
	c = g
	goto a
L:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(f+O))))
	if !(ak <= -65) {
		c = 2203318222848
		goto a
	}
	z = e + 3
	if uint32(d) <= uint32(z) {
		c = 0
		goto a
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(f+z))))
	if al < -64 {
		B = z
		goto d
	}
	c = 3302829850624
	goto a
}
func Fn3355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, h, o, p, q, r, s, t, u, v, w, x, y, z, i int32
	var d, j, e, A, B, f, C, D, E, F, G, H, I, J, g, K int32
	var L, N, O, P, Q, R, k, l, S, T, c int32
	var U int64
	n = m.G0
	b = n - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	switch o {
	default:
	case 1:
		goto b
	case 2:
		goto c
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, p+209895, 2)
	a = m.M
	c = t
a:
	m.G0 = b + 48
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 4
	z = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	A = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, z+209900, 7)
	a = m.M
	if A != 0 {
		c = i
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if B&128 != 0 {
		goto d
	}
	f = 1
	C = m.G1
	D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, C+75301, f)
	a = m.M
	if D != 0 {
		c = f
		goto a
	}
	E = Fn3356(m, b+12, l1)
	a = m.M
	if E != 0 {
		c = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = H
	l = F
e:
	S = m.G1
	T = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, S+209296, 1)
	a = m.M
	c = T
	goto a
b:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+209897, 3)
	a = m.M
	c = y
	goto a
d:
	I = m.G1
	J = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, I+75302, 2)
	a = m.M
	if J != 0 {
		c = i
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 521948
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	L = Fn3356(m, b+12, b+32)
	a = m.M
	if L != 0 {
		c = g
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, O, N+75299, 2)
	a = m.M
	if R != 0 {
		c = g
		goto a
	}
	k = e
	l = d
	goto e
}
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, h, i, x, y, j, e, f, g, k, z, d, A int32
	var B, l, n, C, c, D, o, E, p, F, G, H, q, r, s, t int32
	var I, J int32
	var K, L, N, O int64
	u = m.G0
	b = u - 32
	m.G0 = b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if v == 1 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K^2|L == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if w == 2 {
		goto e
	}
	h = l2 + 216
	i = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+354)))
	if x != 1 {
		j = 0
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+355)))
	j = y
f:
	Fn3162(m, b+16, l1, h, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f == 2 {
		d = e
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f&j&1 == 0 {
		q = e
		r = f
		s = g
		goto b
	}
	Fn3161(m, b, l3, e, g, g, l1, h)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 2 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(A) < 2 {
		goto i
	}
	B = m.G2
	l = 12
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(B+369)<<32 | base.I64_extend_i32_u(b+l)
	n = m.G1
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n + 3000
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n + 534108
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + l
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
e:
	I = m.G1
	J = m.G1
	Fn296(m, J+76355, 43, I+531288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = m.G1
	Fn217(m, t+211340, 81, t+530792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto a
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = H
	r = k
	s = G
	goto b
i:
	m.Env.Free(m, d)
	a = m.M
	Fn3334(m, b+16, l1, l2, l3)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F != 1 {
		goto j
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(O, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
d:
	Fn3334(m, b+16, l1, l2, l3)
	a = m.M
	o = 1
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E != o {
		goto k
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(N, int64(32))
	p = o
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto a
k:
	p = 0
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn3452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, f, G, Z, aa, ab, x, H, ac, I, q, g, J, K, ad, ae int32
	var h, L, y, c, r, s, t, N, af, ag, z, ah, ai, A, O, P int32
	var aj, u, B, Q, ak, C, al, D, am, E, i, v, an, R, j, ao int32
	var S, T, ap, aq, e, k, ar, U, F, as, V, at, l, n, w, o int32
	var W, X, au, av, p int32
	var d, b int64
	Y = m.G0
	f = Y - 16
	m.G0 = f
	G = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z != G {
		goto m
	}
	if l2 == 0 {
		p = G
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = l1
n:
	H = x + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	I = ac & 255
	q = aa << 1
	g = ab
h:
	if q == 0 {
		goto o
	}
	J = q + -2
	K = g + 2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(I) < uint32(ad) {
		q = J
		g = K
		goto h
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if uint32(ae&255) < uint32(I) {
		q = J
		g = K
		goto h
	}
i:
	p = 0
b:
	m.G0 = f + 16
	return p
m:
	h = f + 4
	if l2 == 0 {
		goto j
	}
	L = l2 + -7
	if uint32(l2) < uint32(L) {
		goto p
	}
	y = L
q:
	c = 0
r:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	s = base.I32_extend8_s(r)
	if s < 0 {
		goto s
	}
	if ((l1+3)&-4-l1-c)&3 != 0 {
		goto t
	}
	if uint32(y) <= uint32(c) {
		i = c
		goto k
	}
	t = c
u:
	N = l1 + t
	af = *(*int32)(unsafe.Add(a, uint32(N+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if (af|ag)&-2139062144 != 0 {
		i = t
		goto k
	}
	z = t + 8
	if uint32(z) < uint32(y) {
		t = z
		goto u
	}
	i = z
k:
	if uint32(l2) <= uint32(i) {
		j = i
		goto c
	}
	v = i
v:
	an = int32(*(*int8)(unsafe.Add(a, uint32(l1+v))))
	if an < 0 {
		j = v
		goto c
	}
	R = v + 1
	if l2 != R {
		v = R
		goto v
	}
j:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
w:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ao != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if S != 0 {
		goto x
	}
	p = 1
	goto b
o:
	if H == l1+l2 {
		p = 1
		goto b
	}
	x = H
	goto n
p:
	y = 0
	goto q
c:
	if uint32(j) < uint32(l2) {
		c = j
		goto r
	}
	goto j
t:
	j = c + 1
	goto c
s:
	d = 1103806595072
	ah = m.G1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+76402+r))))
	switch ai + -2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		b = d
	}
a:
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = b | base.I64_extend_i32_u(c)
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto w
e:
	j = E + 1
	goto c
d:
	D = c + 2
	if uint32(l2) <= uint32(D) {
		b = 0
		goto a
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(l1+D))))
	if am <= -65 {
		E = D
		goto e
	}
	b = 2203318222848
	goto a
B:
	B = int32(*(*int8)(unsafe.Add(a, uint32(l1+P))))
	switch r + -240 {
	case 0:
		goto C
	default:
	case 4:
		goto D
	}
	if 2 < uint32((s+15)&255) {
		b = d
		goto a
	}
	if B < -64 {
		goto f
	}
	b = d
	goto a
E:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l1+O))))
	switch r + -224 {
	case 0:
		goto F
	default:
	case 13:
		goto G
	}
	if uint32((s+31)&255) < 12 {
		goto H
	}
	if s&-2 != -18 {
		b = d
		goto a
	}
	if u < -64 {
		goto d
	}
	b = d
	goto a
I:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(l1+A))))
	if -65 < aj {
		b = d
		goto a
	}
	E = A
	goto e
A:
	P = c + 1
	if uint32(P) < uint32(l2) {
		goto B
	}
	b = 0
	goto a
z:
	O = c + 1
	if uint32(O) < uint32(l2) {
		goto E
	}
	b = 0
	goto a
y:
	A = c + 1
	if uint32(A) < uint32(l2) {
		goto I
	}
	b = 0
	goto a
G:
	if -97 < u {
		b = d
		goto a
	}
	goto d
F:
	if u&-32 == -96 {
		goto d
	}
	b = d
	goto a
H:
	if u < -64 {
		goto d
	}
	b = d
	goto a
f:
	Q = c + 2
	if uint32(Q) < uint32(l2) {
		goto J
	}
	b = 0
	goto a
D:
	if -113 < B {
		b = d
		goto a
	}
	goto f
C:
	if uint32((B+112)&255) < 48 {
		goto f
	}
	b = d
	goto a
J:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(l1+Q))))
	if !(ak <= -65) {
		b = 2203318222848
		goto a
	}
	C = c + 3
	if uint32(l2) <= uint32(C) {
		b = 0
		goto a
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(l1+C))))
	if al < -64 {
		E = C
		goto e
	}
	b = 3302829850624
	goto a
x:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = T
K:
	k = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if k <= -1 {
		goto L
	}
	l = e + 1
	n = k & 255
g:
	w = aq << 3
	o = ap
l:
	if w == 0 {
		goto M
	}
	W = w + -8
	X = o + 8
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(n) < uint32(au) {
		w = W
		o = X
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if uint32(av) < uint32(n) {
		w = W
		o = X
		goto l
	}
	goto i
L:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	U = ar & 63
	F = k & 31
	if !(4294967263 < uint32(k)) {
		l = e + 2
		n = F<<6 | U
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	V = U<<6 | as&63
	if !(4294967280 <= uint32(k)) {
		l = e + 3
		n = V | F<<12
		goto g
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	l = e + 4
	n = V<<6 | at&63 | F<<18&1835008
	goto g
M:
	if l == T+S {
		p = 1
		goto b
	}
	e = l
	goto K
}
func Fn3499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, l, n, c, q, t, g, u, v, w, x, y, z, A, B, C int32
	var r, D, E, h, F, G, H, I, J, s, U, o, V, b, W, X int32
	var Y, Z, aa, ab, ac, i, j, K, L, N, k, O, P, d, Q, R int32
	var e int32
	var p, S, T int64
	if uint32(l5) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	f = 0
	if uint32(l5) <= uint32(l4) {
		e = f
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c = l2 + l4
	q = l5 - l4
	if 3 < uint32(q) {
		goto f
	}
	t = q
	g = c
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n == u {
		d = g
		goto a
	}
	if l == u {
		d = g
		goto a
	}
	v = t + -1
	if v != 0 {
		t = v
		g = g + 1
		goto g
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return
a:
	Q = d - c + l4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q + R
	e = R
	goto b
e:
	N = q
	k = c
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if n == O {
		d = k
		goto a
	}
	if l == O {
		d = k
		goto a
	}
	P = N + -1
	if P != 0 {
		N = P
		k = k + 1
		goto h
	}
	e = f
	goto b
c:
	if uint32(r) <= uint32(i) {
		e = f
		goto b
	}
	j = i
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if n == K {
		d = j
		goto a
	}
	if l == K {
		d = j
		goto a
	}
	L = j + 1
	if L != r {
		j = L
		goto i
	}
	e = f
	goto b
d:
	U = m.G1
	o = U + 533476
	V = m.G0
	b = V - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto j
	}
	if uint32(l3) < uint32(l5) {
		goto k
	}
	W = m.G2
	p = base.I64_extend_i32_u(W+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	X = m.G1
	Fn217(m, X+1206, b+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = n * 16843009
	y = w ^ x
	z = -2139062144
	if (16843008-y|y)&z != z {
		goto e
	}
	A = l * 16843009
	B = w ^ A
	C = -2139062144
	if (16843008-B|B)&C != C {
		goto e
	}
	r = l2 + l5
	D = 4 - c&3
	E = c + D
	if l5+-4 < D+l4 {
		i = E
		goto c
	}
	h = E
m:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = F ^ x
	H = -2139062144
	if (16843008-G|G)&H != H {
		i = h
		goto c
	}
	I = F ^ A
	J = -2139062144
	if (16843008-I|I)&J != J {
		i = h
		goto c
	}
	s = h + 4
	if uint32(s) <= uint32(r+-4) {
		h = s
		goto m
	}
	i = s
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	ac = m.G1
	Fn217(m, ac+1881, b+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	aa = m.G2
	T = base.I64_extend_i32_u(aa+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T | base.I64_extend_i32_u(b+8)
	ab = m.G1
	Fn217(m, ab+1881, b+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	Y = m.G2
	S = base.I64_extend_i32_u(Y+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S | base.I64_extend_i32_u(b+8)
	Z = m.G1
	Fn217(m, Z+1824, b+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3700(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, l, v, w, d, x, y, z, f, c, n, A, h, o, p int32
	var q, r, B, s, g, e, C, i, j, D, k, t int32
	var E, F, G, H, I, J, K, L, N, O, P, Q int64
	u = m.G0
	b = u - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if v == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = w
a:
	if uint32(g) < 128 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto h
	}
	j = 1
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	k = l2 + 4
	O = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = O
	P = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = Q
c:
	m.G0 = b + 32
	return
i:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(t)
	goto c
f:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if x != 4 {
		g = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+29)))
	if y&255 != 0 {
		g = d
		goto a
	}
	if 255 < uint32(d) {
		g = d
		goto a
	}
	if uint32(d) < 128 {
		g = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+23)))
	if z == 0 {
		s = d
		goto e
	}
	f = l2 + 4
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		goto j
	}
	E = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	n = 0
	p = 1
	q = n
	r = n
k:
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = N
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r<<8&65280 | q | p&255
	goto c
l:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	t = s
	goto d
j:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = m.Env.Malloc(m, c)
	a = m.M
	if h == 0 {
		goto l
	}
	if c == 0 {
		goto m
	}
	base.MemoryCopy(m, h, A, c)
m:
	H = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	o = int32(uint32(h) >> 8)
	if c == -1 {
		s = o
		goto e
	}
	p = h
	q = h & -65536
	r = o
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	t = g
	goto d
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = m.Env.Malloc(m, e)
	a = m.M
	if i == 0 {
		goto i
	}
	if e == 0 {
		j = i
		goto b
	}
	base.MemoryCopy(m, i, C, e)
	j = i
	goto b
}
func Fn3715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, I, b, n, x, J, y, z, K, L, N, c, O, A, P, h int32
	var Q, o, p, R, i, j, S, e, B, T, C, q, U, V, W, X int32
	var Y, k, g, Z, r, s, D, aa, f, t, E, F, ab, G, H, u int32
	var v, ac, ad, ae, af, ag, w, ah, ai, aj, ak, l, al, am int32
	d = l1
	I = m.G0
	b = I - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(d) < 128 {
		goto e
	}
	n = d&63 | -128
	x = int32(uint32(d) >> 6)
	if 2048 <= uint32(d) {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	J = x | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(J)
	c = 2
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if A == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = P + A*28
	Q = *(*int32)(unsafe.Add(a, uint32(h+-28)))
	if Q == 8 {
		goto i
	}
h:
	o = m.Env.Malloc(m, c)
	a = m.M
	if o == 0 {
		goto j
	}
	if c == 0 {
		goto k
	}
	base.MemoryCopy(m, o, b+12, c)
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != R {
		goto b
	}
	i = 4
	j = l0 + i
	S = m.G0
	e = S - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(j)+4))
	C = B << 1
	if uint32(i) < uint32(C) {
		goto l
	}
	q = i
m:
	Fn3691(m, e+i, B, T, q, 4, 28)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U != 1 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, V, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	c = 1
	goto a
f:
	y = int32(uint32(d) >> 12)
	z = x&63 | -128
	if !(65535 < uint32(d)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(n)
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(z)
		K = y | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(K)
		c = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(z)
	L = y&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(L)
	N = int32(uint32(d)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(N)
	c = 4
	goto a
j:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = m.G1
	ak = m.G0
	l = ak - 16
	m.G0 = l
	al = m.G2
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(al+69)<<32 | base.I64_extend_i32_u(l+15)
	am = m.G1
	Fn217(m, am+3861, l, aj+571748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai + 1
	m.G0 = b + 16
	return
i:
	g = h + -24
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	r = h + -16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(c) <= uint32(Z-s) {
		w = s
		goto d
	}
	D = 1
	aa = m.G0
	f = aa - 16
	m.G0 = f
	t = c + s
	if uint32(c) <= uint32(t) {
		goto o
	}
	E = 0
	Fn257(m, E, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = Y + p*28
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + 1
	goto c
l:
	q = C
	goto m
n:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = X
	m.G0 = e + 16
	goto b
d:
	if c == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h+-20)))
	base.MemoryCopy(m, ah+w, b+12, c)
p:
	*(*int32)(unsafe.Add(a, uint32(r))) = w + c
	goto c
q:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	w = ag
	goto d
o:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = 8
	H = F << 1
	if uint32(t) < uint32(H) {
		goto r
	}
	u = t
s:
	if uint32(u) < uint32(G) {
		goto t
	}
	v = u
u:
	Fn3691(m, f+4, F, ab, v, D, D)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ac != 1 {
		goto v
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, ad, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	u = H
	goto s
t:
	v = G
	goto u
v:
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = af
	m.G0 = f + 16
	goto q
}
func Fn3721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, f, n, o, h, d, i, e, p, q, j, r, s, g, t int32
	var u, v, w, x, y, k, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, c int32
	var Q int64
	l = m.G0
	b = l - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n == 2 {
		goto e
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
		goto f
	}
	j = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, j)
	a = m.M
	if s != 0 {
		c = j
		goto a
	}
	g = 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if t != g {
		goto g
	}
	u = m.G1
	v = Fn439(m, l1, u+86089, 4)
	a = m.M
	if v == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
b:
	O = m.G1
	P = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, O+209296, 1)
	a = m.M
	c = P
	goto a
c:
	L = m.G1
	N = Fn840(m, b, L+75299, 2)
	a = m.M
	if N != 0 {
		c = 1
		goto a
	}
	goto b
e:
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, G+474116, 4)
	a = m.M
	c = K
	goto a
g:
	E = m.G1
	F = Fn439(m, l1, E+86084, 5)
	a = m.M
	if F != 0 {
		c = g
		goto a
	}
	goto b
f:
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75302, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = m.G1
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 521948
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	if z != k {
		goto h
	}
	A = m.G1
	B = Fn439(m, b+16, A+86089, 4)
	a = m.M
	if B == 0 {
		goto c
	}
d:
	c = 1
	goto a
h:
	C = m.G1
	D = Fn439(m, b+16, C+86084, 5)
	a = m.M
	if D == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn3725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, b, l, X, Y, Z, aa, ab, ac, ad, E, n, ae, F, G, t int32
	var H, u, I, d, i, f, J, v, e, o, p, q, K, af, ag, w int32
	var ah, ai, x, L, N, aj, r, y, O, ak, z, al, A, am, B, j int32
	var s, an, P, k, ao, ap, aq, ar, as, at, Q, C, au, h, R, S int32
	var av int32
	var aw, ax, D, T, U, g, c, ay, az, V int64
	W = m.G0
	b = W - 48
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != 32 {
		goto i
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, X+459980, 3)
	a = m.M
	Q = ab
j:
	m.G0 = b + 48
	return Q
k:
	az = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	C = m.G1
	au = m.G0
	h = au - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 475994
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C + 594036
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 40
	R = m.G2
	V = 32
	S = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(R+28)<<(uint(V)%64) | base.I64_extend_i32_u(h+S)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(R+S)<<(uint(V)%64) | base.I64_extend_i32_u(h)
	av = m.G1
	Fn217(m, av+3518, h+16, C+594052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	ad = m.G1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ad+74968+l))))
	n = E & 127
	if -1 < base.I32_extend8_s(E) {
		goto l
	}
	if n == 0 {
		goto m
	}
	G = 1
	D = base.I64_extend_i32_u(n)<<8 | 92
	T = 2199023255552
n:
	U = T | D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(U)
	if G != 0 {
		d = 2
		goto f
	}
	t = base.I32_wrap_i64(int64(uint64(D) >> 24))
	if uint32((t+-97)&255) < 6 {
		goto o
	}
	H = t
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(H)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if uint32((u+-97)&255) < 6 {
		goto q
	}
	I = u
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(I)
	d = 4
f:
	i = b + 24
	f = b + 8
	if d == 0 {
		goto g
	}
	J = d + -7
	if uint32(d) < uint32(J) {
		goto s
	}
	v = J
t:
	e = 0
u:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+e))))
	p = base.I32_extend8_s(o)
	if p < 0 {
		goto v
	}
	if ((b+11)&-4-f-e)&3 != 0 {
		goto w
	}
	if uint32(v) <= uint32(e) {
		j = e
		goto h
	}
	q = e
x:
	K = f + q
	af = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if (af|ag)&-2139062144 != 0 {
		j = q
		goto h
	}
	w = q + 8
	if uint32(w) < uint32(v) {
		q = w
		goto x
	}
	j = w
h:
	if uint32(d) <= uint32(j) {
		k = j
		goto b
	}
	s = j
y:
	an = int32(*(*int8)(unsafe.Add(a, uint32(f+s))))
	if an < 0 {
		k = s
		goto b
	}
	P = s + 1
	if d != P {
		s = P
		goto y
	}
g:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
z:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao == 1 {
		goto k
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	ap = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(ap+8)<<32 | base.I64_extend_i32_u(b+40)
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = Fn306(m, ar, as, aq+3861, b+24)
	a = m.M
	Q = at
	goto j
m:
	ae = m.G1
	F = ae + 477204
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(l)>>4)))))
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(F+l&15))))
	G = 0
	D = aw<<16 | ax<<24 | 30812
	T = 4398046511104
	goto n
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(n) | 1099511627776
	d = 1
	goto f
o:
	H = t + -32
	goto p
q:
	I = u + -32
	goto r
s:
	v = 0
	goto t
b:
	if uint32(k) < uint32(d) {
		e = k
		goto u
	}
	goto g
w:
	k = e + 1
	goto b
v:
	g = 1103806595072
	ah = m.G1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+76402+o))))
	switch ai + -2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		c = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto z
d:
	k = B + 1
	goto b
c:
	A = e + 2
	if uint32(d) <= uint32(A) {
		c = 0
		goto a
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(f+A))))
	if am <= -65 {
		B = A
		goto d
	}
	c = 2203318222848
	goto a
D:
	y = int32(*(*int8)(unsafe.Add(a, uint32(f+N))))
	switch o + -240 {
	case 0:
		goto E
	default:
	case 4:
		goto F
	}
	if 2 < uint32((p+15)&255) {
		c = g
		goto a
	}
	if y < -64 {
		goto e
	}
	c = g
	goto a
G:
	r = int32(*(*int8)(unsafe.Add(a, uint32(f+L))))
	switch o + -224 {
	case 0:
		goto H
	default:
	case 13:
		goto I
	}
	if uint32((p+31)&255) < 12 {
		goto J
	}
	if p&-2 != -18 {
		c = g
		goto a
	}
	if r < -64 {
		goto c
	}
	c = g
	goto a
K:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(f+x))))
	if -65 < aj {
		c = g
		goto a
	}
	B = x
	goto d
C:
	N = e + 1
	if uint32(N) < uint32(d) {
		goto D
	}
	c = 0
	goto a
B:
	L = e + 1
	if uint32(L) < uint32(d) {
		goto G
	}
	c = 0
	goto a
A:
	x = e + 1
	if uint32(x) < uint32(d) {
		goto K
	}
	c = 0
	goto a
I:
	if -97 < r {
		c = g
		goto a
	}
	goto c
H:
	if r&-32 == -96 {
		goto c
	}
	c = g
	goto a
J:
	if r < -64 {
		goto c
	}
	c = g
	goto a
e:
	O = e + 2
	if uint32(O) < uint32(d) {
		goto L
	}
	c = 0
	goto a
F:
	if -113 < y {
		c = g
		goto a
	}
	goto e
E:
	if uint32((y+112)&255) < 48 {
		goto e
	}
	c = g
	goto a
L:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(f+O))))
	if !(ak <= -65) {
		c = 2203318222848
		goto a
	}
	z = e + 3
	if uint32(d) <= uint32(z) {
		c = 0
		goto a
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(f+z))))
	if al < -64 {
		B = z
		goto d
	}
	c = 3302829850624
	goto a
}
func Fn3750(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, c, e, t, u, v, i, w, x, j, y, f, z, d, A int32
	var B, C, D, E, F, G, H, k, I, J, l, K, L, N, g, h int32
	var n, O, P, Q, o, R, S, T, p, U, q, V, r, W, X, Y int32
	var Z, aa int32
	var ab int64
	s = m.G0
	b = s - 32
	m.G0 = b
	Fn3744(m, b+8, l1, l2)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != 2 {
		i = e
		goto g
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if t == 26211 {
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if u == 25459 {
		goto b
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if v == 25452 {
		goto b
	}
	i = 2
g:
	Fn3745(m, b+20, c, i)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if w != 1 {
		goto h
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(x)
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Y != 0 {
		goto d
	}
f:
	m.G0 = b + 32
	return
d:
	m.Env.Free(m, c)
	a = m.M
	goto f
i:
	Z = m.G1
	aa = m.G1
	Fn296(m, aa+76355, 43, Z+572084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = b + 20
	z = m.G0
	d = z - 32
	m.G0 = d
	switch e + -3 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	case 5:
		goto l
	}
e:
	H = m.G1
	Fn3747(m, d+20, H+211784, 16)
	a = m.M
	k = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if I != k {
		goto m
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(J)
	n = k
n:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(n)
	m.G0 = d + 32
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if P == 0 {
		goto o
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(Q)
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
p:
	O = m.G1
	Fn247(m, O+572068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	n = 0
	goto n
k:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	G = m.G1
	if E^1768125281|(F^105) != 0 {
		goto e
	}
	g = G + 225603
	h = 5
	goto c
l:
	D = m.G1
	ab = *(*int64)(unsafe.Add(a, uint32(c)))
	if ab != 7234309766870430561 {
		goto e
	}
	g = D + 225608
	h = 8
	goto c
j:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	C = m.G1
	if (A^28257|(B^121))&65535 != 0 {
		goto e
	}
	g = C + 225616
	h = 3
	goto c
m:
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Fn3748(m, d+8, l, K, c, e)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = N
	h = L
	goto c
o:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != 0 {
		R = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	S = m.G1
	Fn3747(m, b+20, S+211800, 6)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if T != 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn3748(m, b, p, U, c, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	goto a
q:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(X)
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(r)
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W == r {
		goto f
	}
	goto d
	goto d
}
func Fn3806(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, G, f, Y, g, k, z, Z, c, aa, s, l, ab, H, A, ac int32
	var I, ad, J, ae, t, af, u, b, ag, h, n, B, ah, v, o, ai int32
	var K, C, aj, L, ak, N, al, i, am, O, w, P, Q, an, ao, j int32
	var p, D, ap, d, aq, x, q, ar, R, E, as, S, at, T, au, r int32
	var av, U, aw, e, ax, y, F, ay, V, az, W, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK int32
	var aL, aM int64
	X = m.G0
	G = 16
	f = X - G
	m.G0 = f
	Y = m.G0
	g = Y - G
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(Z)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(k) {
		goto j
	}
	if c == k {
		goto b
	}
k:
	af = m.G1
	Fn258(m, z, k, c, k, af+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aJ = m.G1
	aK = m.G1
	Fn296(m, aK+76355, 43, aJ+535484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aH = m.G1
	aI = m.G1
	Fn296(m, aI+76355, 43, aH+535500)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = f + 16
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aG = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aG)
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aF = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aF)
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aE = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aE)
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aD = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aD)
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aC = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aC)
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aB)
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aA)
	goto a
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(u)+80))
	ag = m.G0
	h = ag - 16
	m.G0 = h
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	if b == 0 {
		goto c
	}
	if uint32(b) < uint32(n) {
		goto w
	}
	if b == n {
		goto c
	}
x:
	am = m.G1
	Fn258(m, B, n, b, n, am+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	switch t + -82 {
	case 0:
		goto p
	default:
		goto v
	case 3:
		goto r
	case 23:
		goto u
	case 27:
		goto t
	case 33:
		goto s
	case 35:
		goto q
	case 38:
		goto o
	}
b:
	if c == k {
		goto z
	}
	s = z + c
	l = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if l <= -1 {
		goto A
	}
	t = l & 255
d:
	m.G0 = g + 16
	goto y
j:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(z+c))))
	if aa < -64 {
		goto k
	}
	goto b
B:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	t = I<<6 | ae&63 | A<<18&1835008
	goto d
z:
	ad = m.G2
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(ad+32)<<32 | base.I64_extend_i32_u(g+4)
	J = m.G1
	Fn217(m, J+1099, g+8, J+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	H = ab & 63
	A = l & 31
	if !(4294967263 < uint32(l)) {
		t = A<<6 | H
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	I = H<<6 | ac&63
	if 4294967280 <= uint32(l) {
		goto B
	}
	t = I | A<<12
	goto d
e:
	P = w + b
	if uint32(P) < uint32(w) {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)+88))
	if Q == -1 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)+84))
	ao = m.G0
	j = ao - 16
	m.G0 = j
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(ap)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	if d == 0 {
		goto f
	}
	if uint32(d) < uint32(p) {
		goto C
	}
	if d == p {
		goto f
	}
D:
	av = m.G1
	Fn258(m, D, p, d, p, av+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if 2048 <= uint32(i) {
		goto F
	}
	w = 2
	goto e
G:
	if 128 <= uint32(i) {
		goto E
	}
	w = 1
	goto e
c:
	if b == n {
		goto H
	}
	v = B + b
	o = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if o <= -1 {
		goto I
	}
	i = o & 255
g:
	m.G0 = h + 16
	goto G
w:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(B+b))))
	if ah < -64 {
		goto x
	}
	goto c
J:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	i = L<<6 | al&63 | C<<18&1835008
	goto g
H:
	ak = m.G2
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(ak+32)<<32 | base.I64_extend_i32_u(h+4)
	N = m.G1
	Fn217(m, N+1099, h+8, N+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	K = ai & 63
	C = o & 31
	if !(4294967263 < uint32(o)) {
		i = C<<6 | K
		goto g
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	L = K<<6 | aj&63
	if 4294967280 <= uint32(o) {
		goto J
	}
	i = L | C<<12
	goto g
F:
	if uint32(i) < 65536 {
		goto K
	}
	O = 4
L:
	w = O
	goto e
K:
	O = 3
	goto L
M:
	U = u + 80
	aw = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aw
	aL = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aL
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		F = 1
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = m.Env.Malloc(m, e)
	a = m.M
	if y == 0 {
		goto l
	}
	if e == 0 {
		F = y
		goto i
	}
	base.MemoryCopy(m, y, ax, e)
	F = y
i:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ay
	aM = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aM
	V = 1
	az = base.B2i32(r == 10)
	if r == 10 {
		goto N
	}
	W = Q + V
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = an + az
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 16
	goto a
f:
	if d == p {
		goto P
	}
	x = D + d
	q = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if q <= -1 {
		goto Q
	}
	r = q & 255
h:
	m.G0 = j + 16
	goto M
C:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(D+d))))
	if aq < -64 {
		goto D
	}
	goto f
R:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	r = S<<6 | au&63 | E<<18&1835008
	goto h
P:
	at = m.G2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(at+32)<<32 | base.I64_extend_i32_u(j+4)
	T = m.G1
	Fn217(m, T+1099, j+8, T+535372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	R = ar & 63
	E = q & 31
	if !(4294967263 < uint32(q)) {
		r = E<<6 | R
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	S = R<<6 | as&63
	if 4294967280 <= uint32(q) {
		goto R
	}
	r = S | E<<12
	goto h
N:
	W = V
	goto O
}
func Fn3904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, e, G, f, H, g, c, d, u, I, J, v, w, n, K, L int32
	var N, O, P, Q, x, h, R, S, i, T, U, V, j, W, b, X int32
	var Y, Z, aa, ab, ac, ad, y, o, p, ae, z, q, k, af, A, ag int32
	var B, ah, r int32
	var l, C, D, s, E, t int64
	F = m.G0
	e = F - 16
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if H != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	if l2 == 0 {
		z = l2
		goto b
	}
	g = l1
	c = l2
f:
	d = m.Env.Write(m, int32(2), g, c)
	a = m.M
	if d != -1 {
		goto g
	}
	u = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[33])))
	J = m.G45
	v = *(*int32)(unsafe.Add(a, uint32(J)))
	if I == u+595508 {
		goto h
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[33]))) = w + 595508
h:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(n)
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33])))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if O != 0 {
		x = g
		h = c
		goto c
	}
	y = e + 8
i:
	s = *(*int64)(unsafe.Add(a, uint32(y)))
	E = s & 4294967040
	o = base.I32_wrap_i64(int64(uint64(s) >> 32))
	p = base.I32_wrap_i64(s)
	if p&255 != 0 {
		q = o
		t = E
		k = p
		goto a
	}
	if o != 8 {
		q = o
		t = E
		k = p
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ae + 1
	r = 0
d:
	m.G0 = e + 16
	return r
a:
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = af + 1
	A = 255
	if k&A != A {
		goto j
	}
	r = 0
	goto d
b:
	q = z
	t = 0
	k = 255
	goto a
k:
	V = m.G1
	j = V + 596008
	W = m.G0
	b = W - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto l
	}
	if uint32(c) < uint32(c) {
		goto m
	}
	X = m.G2
	l = base.I64_extend_i32_u(X+32) << 32
	if uint32(d) <= uint32(c) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l | base.I64_extend_i32_u(b+8)
	Y = m.G1
	Fn217(m, Y+1206, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = m.G1
	S = m.G0
	i = S - 16
	m.G0 = i
	T = m.G2
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(T+69)<<32 | base.I64_extend_i32_u(i+15)
	U = m.G1
	Fn217(m, U+3861, i, R+595992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if h == 0 {
		z = h
		goto b
	}
	g = x
	c = h
	goto f
g:
	P = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	Q = m.G1
	if d == 0 {
		y = Q + 595808
		goto i
	}
	if uint32(c) < uint32(d) {
		goto k
	}
	x = g + d
	h = c - d
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l | base.I64_extend_i32_u(b+8)
	ad = m.G1
	Fn217(m, ad+1881, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	ab = m.G2
	D = base.I64_extend_i32_u(ab+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D | base.I64_extend_i32_u(b+8)
	ac = m.G1
	Fn217(m, ac+1881, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Z = m.G2
	C = base.I64_extend_i32_u(Z+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C | base.I64_extend_i32_u(b+8)
	aa = m.G1
	Fn217(m, aa+1824, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ag != 3 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(B)+12))
	m.T0[ah].(func(*base.Module, int32))(m, B)
	a = m.M
o:
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(q)<<32 | t | base.I64_extend_i32_u(k)&255
	r = 1
	goto d
}
func Fn3921(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, q, r, j, s, d, h, F, t, k, G, u, H, e, b, I int32
	var v, g, J, i, w, K, f, l, x, y, L, z, A, n, o, N int32
	var O, P, Q, R, c, p, B, S, C, D, T, U, V int32
	if l2 == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l2
	j = E
g:
	if j == q {
		goto a
	}
	s = r + -1
	d = j
h:
	h = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if h <= -1 {
		goto i
	}
	e = d + 1
	b = h & 255
b:
	if 13 < uint32(b) {
		goto d
	}
	if int32(1)<<(uint(b)%32)&9728 == 0 {
		goto d
	}
	if e != q {
		d = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = base.B2i32(uint32(b) < 128)
	if I == 0 {
		goto j
	}
	g = 1
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) <= uint32(J-i) {
		goto f
	}
	w = 1
	K = m.G0
	f = K - 16
	m.G0 = f
	l = g + i
	if uint32(g) <= uint32(l) {
		goto k
	}
	x = 0
	Fn257(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	t = F & 63
	k = h & 31
	if !(4294967263 < uint32(h)) {
		e = d + 2
		b = k<<6 | t
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	u = t<<6 | G&63
	if !(4294967280 <= uint32(h)) {
		e = d + 3
		b = u | k<<12
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	e = d + 4
	b = u<<6 | H&63 | k<<18&1835008
	goto b
j:
	if !(2048 <= uint32(b)) {
		g = 2
		goto e
	}
	if uint32(b) < 65536 {
		goto l
	}
	v = 4
m:
	g = v
	goto e
l:
	v = 3
	goto m
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = R + i
	if uint32(b) < 128 {
		goto n
	}
	p = b&63 | -128
	B = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(p)
	S = B | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(S)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + i
	if s != 0 {
		r = s
		j = e
		goto g
	}
	goto a
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = 8
	A = y << 1
	if uint32(l) < uint32(A) {
		goto p
	}
	n = l
q:
	if uint32(n) < uint32(z) {
		goto r
	}
	o = n
s:
	Fn3910(m, f+4, y, L, o, w, w)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if N != 1 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, O, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	n = A
	goto q
r:
	o = z
	goto s
t:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	m.G0 = f + 16
	goto f
n:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto c
o:
	C = int32(uint32(b) >> 12)
	D = B&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(p)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(D)
		T = C | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(D)
	U = C&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(U)
	V = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(V)
	goto c
}
