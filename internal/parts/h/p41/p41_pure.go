//go:build !arm64 && !amd64

package p41

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p40"
	"math"
	"unsafe"
)

func Fn100(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, y, q, z, k, A, B, C, D, af, E, F, ag, G, r, s int32
	var H, I, J, ah, K, g, ai, aj, t, ak, u, b, al, h, L, am int32
	var N, c, an, v, i, O, P, w, d, ao, l, n, Q, R, e, S int32
	var T, U, ap, V, W, aq, ar, as, at, au, o, X, x, Y, Z, av int32
	var aa, aw, ax, p, ab, ay, ac, f, az, ad, ae int32
	_, _, _, _, _ = aj, ak, al, an, az
	if l1 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	q = 0
	if j == 1 {
		H = q
		I = q
		goto g
	}
	z = 0
	k = y
	A = z
	B = z
h:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if D == C {
		E = C
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	E = af
i:
	F = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if F != 0 {
		goto j
	}
	G = 0
k:
	r = G + (E + A)
	s = B + 2
	if j&2147483646 != s {
		k = k + 8
		A = r
		B = s
		goto h
	}
	if j&1 == 0 {
		g = r
		goto l
	}
	H = r
	I = s
g:
	J = *(*int32)(unsafe.Add(a, uint32(y+I<<2)))
	if J == 0 {
		K = q
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ah
m:
	g = K + H
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(g) < 1073741825 {
		goto n
	}
	aj = Fn4493(m)
	a = m.M
	h = 0
a:
	if h != 0 {
		i = h
		goto c
	}
	return 0
d:
	return ae
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ac = 12
	f = Fn5197(m, ay, ac)
	a = m.M
	if f != 0 {
		goto o
	}
	az = Fn4493(m)
	a = m.M
	ad = 0
p:
	ae = ad
	goto d
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1 <= O {
		goto q
	}
	return i
f:
	L = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = 12
	c = Fn5197(m, am, N)
	a = m.M
	if c != 0 {
		goto r
	}
	an = Fn4493(m)
	a = m.M
	v = 0
s:
	if v == 0 {
		ae = L
		goto d
	}
	i = v
	goto c
j:
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ag
	goto k
n:
	if g != 0 {
		goto t
	}
	t = 0
u:
	if !(uint32(t) < 4294967284) {
		ak = Fn4493(m)
		a = m.M
		h = 0
		goto a
	}
	u = t + 12
	b = Fn5197(m, ai, u)
	a = m.M
	if b != 0 {
		goto v
	}
	al = Fn4493(m)
	a = m.M
	h = 0
	goto a
t:
	t = g<<2 + -4
	goto u
v:
	if u == 0 {
		goto w
	}
	base.MemoryFill(m, b, int32(0), u)
w:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b
	goto a
r:
	base.MemoryFill(m, c, int32(0), N)
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	v = c
	goto s
q:
	P = 0
	w = P
	d = P
x:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	l = *(*int32)(unsafe.Add(a, uint32(ao+w<<2)))
	if l == 0 {
		p = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n < 1 {
		p = d
		goto b
	}
	if n == 1 {
		x = d
		Y = 0
		goto y
	}
	Q = d << 2
	R = 0
	e = 4
	S = R
z:
	T = 4
	U = i + T
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	V = -4
	W = l + T
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+e+V)))
	*(*int32)(unsafe.Add(a, uint32(ap+Q+e+V))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	au = *(*int32)(unsafe.Add(a, uint32(at+e)))
	*(*int32)(unsafe.Add(a, uint32(as+Q+e))) = au
	o = S + -2
	if R-n&2147483646 != o {
		e = e + 8
		S = o
		goto z
	}
	X = d - o
	if n&1 == 0 {
		p = X
		goto b
	}
	x = X
	Y = 0 - o
y:
	Z = 4
	av = *(*int32)(unsafe.Add(a, uint32(i+Z)))
	aa = 2
	aw = *(*int32)(unsafe.Add(a, uint32(l+Z)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+Y<<(uint(aa)%32))))
	*(*int32)(unsafe.Add(a, uint32(av+x<<(uint(aa)%32)))) = ax
	p = x + 1
b:
	ab = w + 1
	if ab != O {
		w = ab
		d = p
		goto x
	}
	return i
o:
	base.MemoryFill(m, f, int32(0), ac)
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	ad = f
	goto p
}
func Fn138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, d, j, ac, s, k, ad, t, ae, u, v, af, ag, w, ah, ai int32
	var x, y, aj, l, z, A, B, C, ak, b, e, n, D, al, am, an int32
	var E, ao, ap, aq, F, ar, G, as, f, at, H, I, au, J, av, aw int32
	var K, ax, ay, az, o, L, N, O, P, aA, aB, p, Q, R, g, S int32
	var T, aC, aD, c, U, q, r, V, W, X, Y, Z, aE, aF, aa, h int32
	var i int32
	_, _ = ak, aA
	ab = m.G0
	d = ab - 32
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if j != ac {
		goto d
	}
	s = 24
	k = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	ad = *(*int32)(unsafe.Add(a, uint32(l2+s)))
	if k == ad {
		goto e
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	ae = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	u = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	ag = *(*int32)(unsafe.Add(a, uint32(v+af<<6+2816)))
	if ag == 1 {
		goto f
	}
	w = 102
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	x = 16
	y = d + x
	aj = m.G0
	l = aj - x
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	z = -5
	if u == z {
		goto h
	}
	A = u + 1
i:
	B = -5
	if t == B {
		goto j
	}
	C = t + 1
k:
	ak = Fn89(m, l0, ai, j, A, ae, C, 16871078, y)
	a = m.M
	m.G0 = l + 16
	i = ah
b:
	m.G0 = d + 32
	return i
e:
	b = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	n = e & 32
	switch int32(uint32(e)>>2)&7 + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if n == 0 {
		goto n
	}
	if e&64 != 0 {
		goto o
	}
	F = 28
p:
	G = b + F
q:
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	f = as
a:
	at = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 1 < at {
		goto c
	}
	H = f + -97
	if 18 < uint32(H) {
		goto c
	}
	if int32(1)<<(uint(H)%32)&393217 != 0 {
		goto r
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	au = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	aw = *(*int32)(unsafe.Add(a, uint32(J+av<<6+2816)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	if aw == 1 {
		goto s
	}
	K = 102
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	az = m.G0
	o = az - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	L = -5
	if k == L {
		goto u
	}
	N = k + 1
v:
	O = -5
	if I == O {
		goto w
	}
	P = I + 1
x:
	aA = Fn89(m, l0, ay, j, N, au, P, 17029157, d)
	a = m.M
	m.G0 = o + 16
	i = ax
	goto b
f:
	w = 116
	goto g
h:
	A = z
	goto i
j:
	C = B
	goto k
m:
	if n == 0 {
		goto y
	}
	if e&64 != 0 {
		goto z
	}
	E = 28
A:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b+E))))
	f = ao
	goto a
l:
	if n == 0 {
		goto B
	}
	if e&64 != 0 {
		goto C
	}
	D = 28
D:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+D))))
	f = al
	goto a
B:
	am = *(*int32)(unsafe.Add(a, uint32(b+28)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	f = an
	goto a
C:
	D = 20
	goto D
y:
	ap = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	f = aq
	goto a
z:
	E = 20
	goto A
n:
	ar = *(*int32)(unsafe.Add(a, uint32(b+28)))
	G = ar
	goto q
o:
	F = 20
	goto p
r:
	aB = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Q = 8
	R = 4
	g = *(*int32)(unsafe.Add(a, uint32(p+R)))
	S = *(*int32)(unsafe.Add(a, uint32(g+R)))
	T = S + Q
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(aC) < uint32(T) {
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+12)))
	V = g
	W = S
	X = T
	Y = aD
F:
	*(*int32)(unsafe.Add(a, uint32(V+4))) = X
	Z = Y + W
	if Z != 0 {
		goto G
	}
H:
	aE = Fn4493(m)
	a = m.M
	h = aE
I:
	if h != 0 {
		goto J
	}
	i = 0
	goto b
s:
	K = 116
	goto t
u:
	N = L
	goto v
w:
	P = O
	goto x
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	*(*int32)(unsafe.Add(a, uint32(h+4))) = aB
	i = h
	goto b
G:
	aF = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	if aa == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = aa
K:
	h = Z
	goto I
E:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto H
	}
	U = 8
	*(*int32)(unsafe.Add(a, uint32(c+U))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	q = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = q
	*(*int32)(unsafe.Add(a, uint32(g+U))) = c
	r = (c+23)&-8 - q
	*(*int32)(unsafe.Add(a, uint32(c+4))) = r
	V = c
	W = r
	X = r + Q
	Y = q
	goto F
}
func Fn230(m *base.Module, l0 int32) {
	a := m.M
	var t, u, c, e, v, w, aE, x, y, z, A, aF, aG, aH, B, aI int32
	var aJ, C, D, d, f, E, F, aK, G, H, I, J, aL, aM, K, b int32
	var aN, aO, aP, i, aQ, L, aR, N, O, aS, P, aT, aU, aV, j, aW int32
	var Q, aX, R, S, aY, T, aZ, a0, a1, k, a2, U, a3, V, W, a4 int32
	var X, a5, a6, a7, l, a8, Y, a9, Z, aa, ba, ab, bb, bc, bd, n int32
	var be, ac, bf, ad, ae, bg, af, bh, bi, bj, o, bk, ag, bl, ah, ai int32
	var bm, aj, bn, bo, bp, p, bq, ak, br, al, am, an, bs, ao, bt, ap int32
	var bu, bv, bw, q, bx, aq, by, ar, g, r, as, bz, bA, at, au, bB int32
	var av, bC, s, aw, ax, ay, az, bD, aA, bE, aB, bF, aC, aD, bG, h int32
	_ = bD
	t = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if u == 4000 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	if c != 0 {
		goto i
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	h = aH
d:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = h + -1
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aF, 16891482)
	a = m.M
	goto f
i:
	e = m.G0
	v = *(*int32)(unsafe.Add(a, uint32(c+788)))
	w = 8192
	if uint32(v+w) < uint32(e) {
		A = 0
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if aE != 0 {
		y = 1
		z = v
		goto l
	}
	Fn4007(m, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c+788)))
	y = base.B2i32(uint32(e) <= uint32(x+w))
	z = x
l:
	A = y & base.B2i32(uint32(z+-16384) <= uint32(e))
k:
	m.G0 = e
	if A == 0 {
		goto f
	}
	goto e
j:
	B = l0 + 8
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	aJ = Fn229(m, l0)
	a = m.M
	if aJ == 0 {
		goto c
	}
	C = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
	if D == 4000 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	if d != 0 {
		goto m
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	bG = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	h = bG
	goto d
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM != 0 {
		goto a
	}
	K = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(K)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != aN {
		i = b
		goto n
	}
	aO = Fn64(m, l0)
	a = m.M
	if aO < 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = aP
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(aQ+i<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	if aR != 14 {
		N = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	N = L
p:
	O = N
q:
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if P != aT {
		j = P
		goto r
	}
	aU = Fn64(m, l0)
	a = m.M
	if aU < 0 {
		goto s
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = aV
r:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(aW+j<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aX != 15 {
		R = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	R = Q
t:
	S = R
u:
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if T != aZ {
		k = T
		goto v
	}
	a0 = Fn64(m, l0)
	a = m.M
	if a0 < 0 {
		goto w
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = a1
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(a2+k<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a3 != 16 {
		V = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	V = U
x:
	W = V
y:
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if X != a5 {
		l = X
		goto z
	}
	a6 = Fn64(m, l0)
	a = m.M
	if a6 < 0 {
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = a7
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(a8+l<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a9 != 17 {
		Z = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	Z = Y
B:
	aa = Z
C:
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ab != bb {
		n = ab
		goto D
	}
	bc = Fn64(m, l0)
	a = m.M
	if bc < 0 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = bd
D:
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(be+n<<2)))
	bf = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bf != 24 {
		ad = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	ad = ac
F:
	ae = ad
G:
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if af != bh {
		o = af
		goto H
	}
	bi = Fn64(m, l0)
	a = m.M
	if bi < 0 {
		goto I
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = bj
H:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(bk+o<<2)))
	bl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bl != 47 {
		ah = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o + 1
	ah = ag
J:
	ai = ah
K:
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	bm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bm != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aj != bn {
		p = aj
		goto L
	}
	bo = Fn64(m, l0)
	a = m.M
	if bo < 0 {
		goto M
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = bp
L:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(bq+p<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(ak)))
	if br != 49 {
		al = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	al = ak
N:
	am = al
O:
	if am != 0 {
		goto b
	}
a:
	an = l0 + 88
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bs + -1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aL, 16891482)
	a = m.M
	goto h
m:
	f = m.G0
	E = *(*int32)(unsafe.Add(a, uint32(d+788)))
	F = 8192
	if uint32(E+F) < uint32(f) {
		J = 0
		goto P
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if aK != 0 {
		H = 1
		I = E
		goto Q
	}
	Fn4007(m, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d+788)))
	H = base.B2i32(uint32(f) <= uint32(G+F))
	I = G
Q:
	J = H & base.B2i32(uint32(I+-16384) <= uint32(f))
P:
	m.G0 = f
	if J == 0 {
		goto h
	}
	goto g
b:
	ao = l0 + 88
	bt = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bt + -1
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ap != bu {
		q = ap
		goto R
	}
	bv = Fn64(m, l0)
	a = m.M
	if bv < 0 {
		goto S
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = bw
R:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(bx+q<<2)))
	by = *(*int32)(unsafe.Add(a, uint32(aq)))
	if by != 721 {
		ar = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	ar = aq
T:
	g = ar
U:
	if g == 0 {
		goto c
	}
	r = Fn232(m, l0)
	a = m.M
	if r == 0 {
		goto c
	}
	as = 0
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = *(*int32)(unsafe.Add(a, uint32(g+12)))
	at = 16
	au = *(*int32)(unsafe.Add(a, uint32(g+at)))
	bB = *(*int32)(unsafe.Add(a, uint32(r+28)))
	av = *(*int32)(unsafe.Add(a, uint32(r+32)))
	bC = m.G0
	s = bC - at
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = as
	aw = -5
	if au == aw {
		goto V
	}
	ax = au + 1
W:
	ay = -5
	if av == ay {
		goto X
	}
	az = av + 1
Y:
	bD = Fn89(m, l0, bz, bA, ax, bB, az, 16923472, as)
	a = m.M
	m.G0 = s + 16
	aA = 0
	bE = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, uint32(bE+88)))
	if aB == aA {
		aC = aA
		goto Z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aC = bF
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if aC == 0 {
		h = aD
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = aD
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	O = 0
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	S = 0
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	W = 0
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aa = 0
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ae = 0
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ai = 0
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = 0
	goto O
S:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto U
V:
	ax = aw
	goto W
X:
	az = ay
	goto Y
}
func Fn345(m *base.Module, l0 int32) int32 {
	a := m.M
	var a1, c, J, K, n, u, L, N, a2, O, P, Q, R, a3, S, T int32
	var a4, a5, a6, U, a7, a8, V, o, a9, W, ba, bb, X, C, Y, bc int32
	var f, g, Z, aa, bd, be, ab, p, bf, ac, bg, h, ad, bh, ae, bi int32
	var af, bj, ag, bk, bl, ah, bm, D, i, v, E, ai, q, w, aj, ak int32
	var bn, al, am, an, ao, bo, bp, ap, x, aq, bq, br, bs, F, bt, ar int32
	var bu, as, at, au, bv, bw, bx, G, by, j, bz, bA, av, aw, bB, bC int32
	var ax, bD, bE, bF, bG, ay, d, r, bH, b, az, bI, bJ, aA, bK, aB int32
	var bL, bM, bN, y, aC, aD, bO, bP, bQ, bR, bS, bT, e, bU, bV, aE int32
	var aF, bW, aG, bX, aH, bY, aI, bZ, b0, b1, H, b2, k, b3, b4, aJ int32
	var aK, b5, b6, aL, b7, b8, b9, ca, aM, s, z, cb, A, cc, B, aN int32
	var aO, aP, cd, ce, aQ, t, cf, aR, cg, l, aS, ch, aT, ci, aU, cj int32
	var aV, ck, cl, aW, cm, I, aX, cn, aY, co, cp, aZ, a0 int32
	a1 = m.G0
	c = a1 - 16
	m.G0 = c
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if n != 0 {
		goto v
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	S = 12
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	if T != a4 {
		U = T
		goto w
	}
	a5 = Fn64(m, l0)
	a = m.M
	if a5 < 0 {
		goto x
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = a6
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+U<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	if V == 0 {
		goto i
	}
	o = V
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a9 != 1032 {
		goto z
	}
	W = 8
	ba = *(*int32)(unsafe.Add(a, uint32(o+W)))
	*(*int32)(unsafe.Add(a, uint32(l0+W))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(c+S))) = bb
	C = 1
j:
	if C == 0 {
		goto A
	}
	Y = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bc + -1
k:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = co
B:
	m.G0 = c + 16
	return a0
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a3, 16891482)
	a = m.M
	goto h
v:
	u = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(n+788)))
	N = 8192
	if uint32(L+N) < uint32(u) {
		R = 0
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if a2 != 0 {
		P = 1
		Q = L
		goto D
	}
	Fn4007(m, n)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(n+788)))
	P = base.B2i32(uint32(u) <= uint32(O+N))
	Q = O
D:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(u))
C:
	m.G0 = u
	if R == 0 {
		goto h
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aZ + -1
	a0 = 0
	goto B
b:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aZ = cp + -1
	goto l
A:
	f = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = 1032
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+g<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(be+28)))
	if ab == 0 {
		goto E
	}
	p = ab
F:
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if bf == Z {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if ac != 0 {
		p = ac
		goto F
	}
E:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn5197(m, bg, 16)
	a = m.M
	if h != 0 {
		goto H
	}
	D = -1
m:
	if D != 0 {
		goto n
	}
	i = l0 + 88
	v = l0 + 60
	E = g
I:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ai + 1
	if ai == 4000 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if q != 0 {
		goto J
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = -1
	goto j
i:
	C = 0
	goto j
z:
	X = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if X != 0 {
		o = X
		goto y
	}
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	goto k
n:
	aX = l0 + 88
	cn = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cn + -1
	goto k
G:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = aa
	ah = 8
	bm = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	*(*int32)(unsafe.Add(a, uint32(p+ah))) = bm
	D = 0
	goto m
H:
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(h+ad))) = aa
	bh = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	ae = bh + g<<2
	bi = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = 28
	bj = *(*int32)(unsafe.Add(a, uint32(bi+af)))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bj
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	ag = 8
	bk = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	*(*int32)(unsafe.Add(a, uint32(h+ag))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(bl+af))) = h
	D = 0
	goto m
q:
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if bp != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	x = Fn345(m, l0)
	a = m.M
	if x == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aq != bq {
		F = aq
		goto K
	}
	br = Fn64(m, l0)
	a = m.M
	if br < 0 {
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = bs
K:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(bt+F<<2)))
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bu != 23 {
		as = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + 1
	as = ar
M:
	at = as
N:
	if at == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if au != bv {
		G = au
		goto O
	}
	bw = Fn64(m, l0)
	a = m.M
	if bw < 0 {
		goto P
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = bx
O:
	by = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(by+G<<2)))
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if bz != 1 {
		ay = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	bA = *(*int32)(unsafe.Add(a, uint32(j+4)))
	av = Fn793(m, bA)
	a = m.M
	if av != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
d:
	if d == 0 {
		goto c
	}
	r = 0
	bH = m.G0
	b = bH - 16
	m.G0 = b
	az = 4
	bI = *(*int32)(unsafe.Add(a, uint32(x+az)))
	bJ = *(*int32)(unsafe.Add(a, uint32(d+az)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	aA = Fn3330(m, 16946424, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	if aA == r {
		e = r
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn3313(m, bK, b+12)
	a = m.M
	aB = l0 + 20
	bL = *(*int32)(unsafe.Add(a, uint32(aB)))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = Fn5198(m, bL, bM)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < bN {
		goto R
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		e = r
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		e = r
		goto a
	}
	Fn2323(m, y)
	a = m.M
	e = r
a:
	m.G0 = b + 16
	if e == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if bU != 0 {
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = bV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	B = e
	aN = aE
S:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO <= E {
		aY = aN
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	aP = 1032
	cd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+g<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ce+28)))
	if aQ == 0 {
		goto T
	}
	t = aQ
U:
	cf = *(*int32)(unsafe.Add(a, uint32(t)))
	if cf == aP {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if aR != 0 {
		t = aR
		goto U
	}
T:
	cg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn5197(m, cg, 16)
	a = m.M
	if l != 0 {
		goto W
	}
	I = -1
t:
	if I == 0 {
		E = aO
		goto I
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bo, 16891482)
	a = m.M
	goto q
J:
	w = m.G0
	aj = *(*int32)(unsafe.Add(a, uint32(q+788)))
	ak = 8192
	if uint32(aj+ak) < uint32(w) {
		ao = 0
		goto X
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if bn != 0 {
		am = 1
		an = aj
		goto Y
	}
	Fn4007(m, q)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(q+788)))
	am = base.B2i32(uint32(w) <= uint32(al+ak))
	an = al
Y:
	ao = am & base.B2i32(uint32(an+-16384) <= uint32(w))
X:
	m.G0 = w
	if ao == 0 {
		goto q
	}
	goto o
e:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	A = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	if cc != 0 {
		aZ = A
		goto l
	}
	if z == 0 {
		aY = A
		goto p
	}
	B = z
	aN = A
	goto S
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	if bY != 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aI != bZ {
		H = aI
		goto Z
	}
	b0 = Fn64(m, l0)
	a = m.M
	if b0 < 0 {
		goto aa
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = b1
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(b2+H<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b3 != 1 {
		aM = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aJ = Fn793(m, b4)
	a = m.M
	if aJ != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	s = 0
f:
	if s != 0 {
		z = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	z = 0
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	at = 0
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto d
r:
	d = ay
	goto d
Q:
	aw = Fn75(m, l0, av)
	a = m.M
	if aw == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		d = 0
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bC = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ax = 20
	bD = *(*int32)(unsafe.Add(a, uint32(j+ax)))
	bE = *(*int32)(unsafe.Add(a, uint32(j+24)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0+ax)))
	bG = Fn3795(m, aw, 1, bB, bC, bD, bE, bF)
	a = m.M
	ay = bG
	goto r
s:
	aF = 0
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = *(*int32)(unsafe.Add(a, uint32(bW+88)))
	if aG == aF {
		aH = aF
		goto ac
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	aH = bX
ac:
	if aH == 0 {
		z = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
R:
	bO = *(*int32)(unsafe.Add(a, uint32(x+20)))
	bP = *(*int32)(unsafe.Add(a, uint32(x+24)))
	bQ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bR = *(*int32)(unsafe.Add(a, uint32(d+32)))
	bS = *(*int32)(unsafe.Add(a, uint32(aB)))
	bT = Fn3795(m, y, 1, bO, bP, bQ, bR, bS)
	a = m.M
	e = bT
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	s = 0
	goto f
u:
	s = aM
	goto f
ab:
	aK = Fn75(m, l0, aJ)
	a = m.M
	if aK == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		s = 0
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aL = 20
	b7 = *(*int32)(unsafe.Add(a, uint32(k+aL)))
	b8 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	ca = Fn3795(m, aK, 1, b5, b6, b7, b8, b9)
	a = m.M
	aM = ca
	goto u
V:
	*(*int32)(unsafe.Add(a, uint32(t+4))) = B
	aW = 8
	cm = *(*int32)(unsafe.Add(a, uint32(l0+aW)))
	*(*int32)(unsafe.Add(a, uint32(t+aW))) = cm
	I = 0
	goto t
W:
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(l+aS))) = B
	ch = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	aT = ch + g<<2
	ci = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = 28
	cj = *(*int32)(unsafe.Add(a, uint32(ci+aU)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = cj
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	aV = 8
	ck = *(*int32)(unsafe.Add(a, uint32(l0+aV)))
	*(*int32)(unsafe.Add(a, uint32(l+aV))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(cl+aU))) = l
	I = 0
	goto t
}
func Fn352(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, D, h, n, E, F, aA, G, H, I, J, aB, i, aC, o, aD int32
	var aE, aF, aG, K, L, N, p, O, aH, aI, aJ, q, aK, P, aL, Q int32
	var R, S, aM, aN, aO, r, aP, e, aQ, aR, T, U, aS, aT, V, aU int32
	var aV, aW, aX, W, j, X, aY, Y, s, aZ, t, Z, u, aa, ab, k int32
	var ac, ad, a0, a1, a2, a3, a4, a5, a6, c, f, a7, ae, a8, af, a9 int32
	var ag, ba, v, ah, bb, bc, bd, w, be, ai, bf, aj, ak, x, al, bg int32
	var bh, bi, y, bj, am, bk, an, ao, ap, bl, aq, z, bm, A, ar, B int32
	var as, at, l, au, bn, bo, bp, bq, br, bs, bt, d, av, g, bu, aw int32
	var bv, ax, bw, ay, b, az, bx int32
	C = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
	if D == 4000 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	if h != 0 {
		goto m
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	i = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		b = i
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o != aD {
		goto i
	}
	aE = Fn64(m, l0)
	a = m.M
	if -1 < aE {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = i
a:
	az = l0 + 88
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bx + -1
	return b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aB, 16891482)
	a = m.M
	goto h
m:
	n = m.G0
	E = *(*int32)(unsafe.Add(a, uint32(h+788)))
	F = 8192
	if uint32(E+F) < uint32(n) {
		J = 0
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aA != 0 {
		H = 1
		I = E
		goto p
	}
	Fn4007(m, h)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(h+788)))
	H = base.B2i32(uint32(n) <= uint32(G+F))
	I = G
p:
	J = H & base.B2i32(uint32(I+-16384) <= uint32(n))
o:
	m.G0 = n
	if J == 0 {
		goto h
	}
	goto g
i:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(aG+o<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(K+16)))
	N = *(*int32)(unsafe.Add(a, uint32(K+12)))
	p = Fn264(m, l0)
	a = m.M
	if p == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if O != aH {
		q = O
		goto q
	}
	aI = Fn64(m, l0)
	a = m.M
	if aI < 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aJ
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aK+q<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	if aL != 23 {
		Q = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	Q = P
s:
	R = Q
t:
	if R == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != aM {
		r = S
		goto u
	}
	aN = Fn64(m, l0)
	a = m.M
	if aN < 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = aO
u:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(aP+r<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aQ != 1 {
		W = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	aR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	T = Fn793(m, aR)
	a = m.M
	if T != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
d:
	if j == 0 {
		goto c
	}
	X = 0
	aY = Fn66(m, X, 21, l0)
	a = m.M
	if aY == X {
		goto c
	}
	Y = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s+-1 < Y {
		k = Y
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = s<<2 + aZ + -4
	Z = s
x:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(aa+-4) < 3 {
		goto y
	}
	if aa != 0 {
		k = u
		goto k
	}
y:
	ab = Z + -1
	if 0 < ab {
		t = t + -4
		Z = ab
		goto x
	}
	k = u
k:
	if k != 0 {
		goto z
	}
	b = 0
	goto a
n:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		b = i
		goto a
	}
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba != 0 {
		b = i
		goto a
	}
	v = Fn264(m, l0)
	a = m.M
	if v == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ah != bb {
		w = ah
		goto A
	}
	bc = Fn64(m, l0)
	a = m.M
	if bc < 0 {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = bd
A:
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(be+w<<2)))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bf != 9 {
		aj = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w + 1
	aj = ai
C:
	ak = aj
D:
	if ak == 0 {
		goto b
	}
	x = Fn239(m, l0)
	a = m.M
	if x == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if al != bg {
		y = al
		goto E
	}
	bh = Fn64(m, l0)
	a = m.M
	if bh < 0 {
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = bi
E:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(bj+y<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	if bk != 10 {
		an = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y + 1
	an = am
G:
	ao = an
H:
	if ao == 0 {
		goto b
	}
	ap = 0
	bl = Fn66(m, ap, 21, l0)
	a = m.M
	if bl == ap {
		goto b
	}
	aq = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z+-1 < aq {
		l = aq
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = z<<2 + bm + -4
	ar = z
I:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(as+-4) < 3 {
		goto J
	}
	if as != 0 {
		l = B
		goto l
	}
J:
	at = ar + -1
	if 0 < at {
		A = A + -4
		ar = at
		goto I
	}
	l = B
l:
	if l != 0 {
		goto K
	}
	b = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	R = 0
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto d
j:
	j = W
	goto d
w:
	U = Fn75(m, l0, T)
	a = m.M
	if U == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		j = 0
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	V = 20
	aU = *(*int32)(unsafe.Add(a, uint32(e+V)))
	aV = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	aX = Fn3795(m, U, 1, aS, aT, aU, aV, aW)
	a = m.M
	W = aX
	goto j
z:
	ac = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ad = 20
	a0 = *(*int32)(unsafe.Add(a, uint32(k+ad)))
	a1 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	if p != 0 {
		goto L
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, a4, 16889630)
	a = m.M
	f = a3
e:
	if f == 0 {
		goto M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 == 0 {
		b = f
		goto a
	}
M:
	ae = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	af = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if af == ae {
		ag = ae
		goto N
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = a9
N:
	if ag == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
L:
	if ac == 0 {
		a5 = 0
		a6 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, a6, 16889591)
		a = m.M
		f = a5
		goto e
	}
	c = Fn5197(m, a2, 36)
	a = m.M
	if c == 0 {
		f = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	*(*int32)(unsafe.Add(a, uint32(c+32))) = a1
	*(*int32)(unsafe.Add(a, uint32(c+28))) = a0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = L
	*(*int32)(unsafe.Add(a, uint32(c+20))) = N
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 2
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ac
	*(*int32)(unsafe.Add(a, uint32(c+4))) = p
	f = c
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	b = i
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = 0
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ao = 0
	goto H
K:
	au = 20
	bn = *(*int32)(unsafe.Add(a, uint32(l+au)))
	bo = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	if v != 0 {
		goto O
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, br, 16786829)
	a = m.M
	g = bq
f:
	if g == 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu == 0 {
		b = g
		goto a
	}
P:
	aw = 0
	bv = *(*int32)(unsafe.Add(a, _consts[3]))
	ax = *(*int32)(unsafe.Add(a, uint32(bv+88)))
	if ax == aw {
		ay = aw
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = bw
Q:
	if ay == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
O:
	if x == 0 {
		bs = 0
		bt = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, bt, 16786869)
		a = m.M
		g = bs
		goto f
	}
	d = Fn5197(m, bp, 36)
	a = m.M
	if d == 0 {
		g = 0
		goto f
	}
	av = 24
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	*(*int32)(unsafe.Add(a, uint32(d+32))) = bo
	*(*int32)(unsafe.Add(a, uint32(d+28))) = bn
	*(*int32)(unsafe.Add(a, uint32(d+av))) = L
	*(*int32)(unsafe.Add(a, uint32(d+20))) = N
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 2
	*(*int32)(unsafe.Add(a, uint32(d+8))) = x
	*(*int32)(unsafe.Add(a, uint32(d+4))) = v
	g = d
	goto f
}
func Fn361(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, B, f, i, C, D, av, E, F, G, H, aw, ax, c, ay, az int32
	var aA, aB, I, aC, J, aD, K, aE, aF, aG, n, aH, L, aI, N, O int32
	var o, P, Q, aJ, aK, aL, p, aM, aN, aO, aP, R, S, aQ, aR, aS int32
	var q, aT, T, aU, U, V, aV, W, aW, X, aX, Y, aY, Z, aZ, a0 int32
	var aa, a1, a2, a3, r, a4, ab, a5, ac, ad, ae, s, a6, t, af, u int32
	var ag, ah, g, ai, a7, a8, a9, j, e, ba, bb, aj, ak, bc, k, v int32
	var bd, h, be, bf, al, bg, am, bh, an, bi, bj, ao, ap, bk, bl, w int32
	var bm, aq, ar, bn, bo, bp, x, bq, y, br, bs, bt, z, l, bu, bv int32
	var bw, as, bx, b, at, by, d, au, bz int32
	A = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	if B == 4000 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	if f != 0 {
		goto l
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ax != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != ay {
		goto i
	}
	az = Fn64(m, l0)
	a = m.M
	if -1 < az {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	d = 0
c:
	au = l0 + 88
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bz + -1
	return d
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aw, 16891482)
	a = m.M
	goto h
l:
	i = m.G0
	C = *(*int32)(unsafe.Add(a, uint32(f+788)))
	D = 8192
	if uint32(C+D) < uint32(i) {
		H = 0
		goto n
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if av != 0 {
		F = 1
		G = C
		goto o
	}
	Fn4007(m, f)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(f+788)))
	F = base.B2i32(uint32(i) <= uint32(E+D))
	G = E
o:
	H = F & base.B2i32(uint32(G+-16384) <= uint32(i))
n:
	m.G0 = i
	if H == 0 {
		goto h
	}
	goto g
i:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(aB+c<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(I+16)))
	J = 12
	aD = *(*int32)(unsafe.Add(a, uint32(I+J)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	if K != aE {
		n = K
		goto p
	}
	aF = Fn64(m, l0)
	a = m.M
	if aF < 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aG
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(aH+n<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	if aI != 7 {
		N = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	N = L
r:
	O = N
s:
	if O == 0 {
		goto e
	}
	o = Fn366(m, l0)
	a = m.M
	if o == 0 {
		goto e
	}
	P = 12
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	if Q != aJ {
		p = Q
		goto t
	}
	aK = Fn64(m, l0)
	a = m.M
	if aK < 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = aL
t:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+p<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO != P {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
j:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA != 0 {
		goto a
	}
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY != 0 {
		goto a
	}
	Z = Fn366(m, l0)
	a = m.M
	if Z == 0 {
		goto w
	}
	aZ = Fn68(m, 0, 5, l0, 12)
	a = m.M
	if aZ != 0 {
		d = Z
		goto c
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa != a1 {
		r = aa
		goto x
	}
	a2 = Fn64(m, l0)
	a = m.M
	if a2 < 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = a3
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(a4+r<<2)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a5 != 16 {
		ac = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	ac = ab
z:
	ad = ac
A:
	if ad == 0 {
		goto B
	}
	ae = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s+-1 < ae {
		g = ae
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = s<<2 + a6 + -4
	af = s
C:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ag+-4) < 3 {
		goto D
	}
	if ag != 0 {
		g = u
		goto k
	}
D:
	ah = af + -1
	if 0 < ah {
		t = t + -4
		af = ah
		goto C
	}
	g = u
k:
	if g == 0 {
		goto a
	}
	ai = 20
	a7 = *(*int32)(unsafe.Add(a, uint32(g+ai)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	j = 0
	e = Fn3490(m, 17003215)
	a = m.M
	if e == j {
		k = j
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bb = Fn5198(m, ba, e)
	a = m.M
	if -1 < bb {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		k = j
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		k = j
		goto d
	}
	Fn2323(m, e)
	a = m.M
	v = 0
F:
	if v != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
G:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn3888(m, 1, bd)
	a = m.M
	if h == 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(be))) = v
H:
	if h == 0 {
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf == 0 {
		d = h
		goto c
	}
I:
	al = 0
	bg = *(*int32)(unsafe.Add(a, _consts[3]))
	am = *(*int32)(unsafe.Add(a, uint32(bg+88)))
	if am == al {
		an = al
		goto J
	}
	bh = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = bh
J:
	if an == 0 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	O = 0
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto j
v:
	R = 8
	S = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != aQ {
		q = S
		goto K
	}
	aR = Fn64(m, l0)
	a = m.M
	if aR < 0 {
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aS
K:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(aT+q<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(T)))
	if aU != R {
		U = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	U = T
M:
	V = U
N:
	if V == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV == 0 {
		d = o
		goto c
	}
	W = 0
	aW = *(*int32)(unsafe.Add(a, _consts[3]))
	X = *(*int32)(unsafe.Add(a, uint32(aW+88)))
	if X == W {
		Y = W
		goto O
	}
	aX = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aX
O:
	if Y == 0 {
		d = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = 0
	goto N
B:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	bi = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bi == 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bj != 0 {
		goto a
	}
	ao = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	if ap == 4000 {
		goto P
	}
	bk = Fn5331(m)
	a = m.M
	bl = Fn4006(m, bk, 1)
	a = m.M
	if bl == 0 {
		goto Q
	}
P:
	Fn95(m, l0)
	a = m.M
Q:
	w = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bm != 0 {
		b = w
		goto b
	}
	aq = l0 + 8
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	bn = Fn366(m, l0)
	a = m.M
	if bn == 0 {
		goto f
	}
	bo = Fn70(m, l0, 12)
	a = m.M
	if bo == 0 {
		goto f
	}
	bp = Fn70(m, l0, 4)
	a = m.M
	if bp == 0 {
		goto f
	}
	x = 0
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	y = Fn88(m, l0, bq, x, 16817960, x)
	a = m.M
	if y == x {
		goto R
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if br == 0 {
		b = y
		goto b
	}
R:
	bs = Fn4469(m)
	a = m.M
	if bs == 0 {
		b = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
b:
	at = l0 + 88
	by = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = by + -1
	if b != 0 {
		d = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ad = 0
	goto A
d:
	v = k
	goto F
E:
	bc = Fn3804(m, e, 0, aD, aC, a7, a8, a9)
	a = m.M
	k = bc
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bt != 0 {
		b = w
		goto b
	}
	z = Fn70(m, l0, 4)
	a = m.M
	if z == 0 {
		goto S
	}
	l = 0
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*int32)(unsafe.Add(a, uint32(z+12)))
	bw = *(*int32)(unsafe.Add(a, uint32(z+16)))
	as = -5
	Fn198(m, l0, bu, bv, bw, as, as, 17022471, l)
	a = m.M
	bx = Fn4469(m)
	a = m.M
	if bx == l {
		b = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = l
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ar
	b = w
	goto b
}
func Fn537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, p, H, I, J, K, L, N, q, r, O, s, j, e, f int32
	var t, k, u, P, Q, R, l, S, T, n, v, i, w, x, g, y int32
	var z, c, A, B, U, V, o, W, X, C, D, d, E, F, h int32
	_, _ = L, X
	G = m.G0
	b = G - 48
	m.G0 = b
	if l1 == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if H&16 != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = Fn4454(m, K, 16825678, b+32)
	a = m.M
	h = J
b:
	m.G0 = b + 48
	return h
c:
	f = Fn2867(m, l0, 19700448)
	a = m.M
	if f != 0 {
		goto j
	}
	t = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if u == t {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if P != 0 {
		d = t
		goto a
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	l = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	T = m.G0
	n = T - 16
	m.G0 = n
	v = k + 88
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	if i == l {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	if x != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	g = Fn3324(m, 16940969, b)
	a = m.M
	if g == 0 {
		goto e
	}
	Fn4458(m, k, S, g)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	m.G0 = n + 16
	d = l
a:
	if e == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
f:
	h = d
	goto b
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q != 19646544 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		h = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
	h = l0
	goto b
i:
	N = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if N == 0 {
		goto g
	}
	j = l1
	e = 0
	goto c
l:
	if q == 19610276 {
		O = Fn2333(m, l0)
		a = m.M
		h = O
		goto b
	}
	if l1 != 0 {
		j = l1
		e = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	j = s
	e = s
	goto c
j:
	c = Fn903(m, f, j)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto h
	}
	Fn2323(m, f)
	a = m.M
h:
	if c == 0 {
		d = 0
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&16 != 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	o = 0
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	X = Fn4454(m, W, 16951481, b+16)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		d = o
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		d = o
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = o
	goto a
}
func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, ag, r, w, ah, i, x, ai, y, z, aj, c, ak, p, al, am int32
	var an, ao, ap, A, aq, B, ar, as, C, at, D, s, E, au, F, G int32
	var f, H, I, av, d, aw, q, ax, ay, az, aA, aB, J, aC, K, aD int32
	var aE, L, aF, N, O, P, l, Q, R, t, S, T, U, aG, g, aH int32
	var h, V, aI, aJ, W, X, aK, aL, j, Y, aM, aN, aO, aP, aQ, n int32
	var o, Z, aa, aR, aS, ab, u, v, ac, ad, ae, af, e, k int32
	_, _, _, _ = ap, at, aB, aF
	b = m.G0
	ag = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ag == l2 {
		m.G0 = b
		return 1
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if r == 19638356 {
		g = l2
		goto c
	}
	if r != 19648964 {
		i = l2
		x = r
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(w+4)))
	i = w
	x = ah
i:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(x+87))))
	if ai&4 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(y) <= uint32(b) {
		goto d
	}
	if uint32(b) < uint32(y+-16384) {
		goto d
	}
	z = 16942555
	aj = m.G0
	c = aj - 112
	m.G0 = c
	ak = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(c) < uint32(ak) {
		goto k
	}
	p = l0 + 44
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if al != 0 {
		B = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	am = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	an = base.I32_div_s(am-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[9]))
	ap = Fn4459(m, l0, ao, 16832682, c+16)
	a = m.M
	A = -1
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + A
	B = A
l:
	m.G0 = c + 112
	if B == 0 {
		goto d
	}
	m.G0 = b
	return -1
b:
	m.G0 = b
	return k
c:
	aH = m.G0
	h = aH - 16
	m.G0 = h
	V = -1
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+84)))
	if V < aJ {
		goto m
	}
	W = 1
	X = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if X == g {
		e = W
		goto a
	}
	aK = Fn2866(m, X, g)
	a = m.M
	if aK != 0 {
		e = W
		goto a
	}
	aL = Fn2340(m, l1, 19699560, h+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if j == 0 {
		e = aL
		goto a
	}
	Y = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == aM {
		n = Y
		o = j
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+84)))
	if -1 < aO {
		n = Y
		o = j
		goto f
	}
	aP = Fn2866(m, j, g)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = aP
	o = aQ
f:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		e = n
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa == 0 {
		ae = n
		af = o
		goto g
	}
	e = n
a:
	m.G0 = h + 16
	k = e
	goto b
j:
	f = Fn2867(m, i, 19701244)
	a = m.M
	if f == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(H) <= uint32(b) {
		goto e
	}
	if uint32(b) < uint32(H+-16384) {
		goto e
	}
	I = 16942555
	av = m.G0
	d = av - 112
	m.G0 = d
	aw = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(d) < uint32(aw) {
		goto o
	}
	q = l0 + 44
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if ax != 0 {
		K = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	az = base.I32_div_s(ay-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	aB = Fn4459(m, l0, aA, 16832682, d+16)
	a = m.M
	J = -1
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + J
	K = J
p:
	m.G0 = d + 112
	if K == 0 {
		goto e
	}
	N = -1
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		k = N
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		k = N
		goto b
	}
	Fn2323(m, f)
	a = m.M
	m.G0 = b
	return -1
d:
	D = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if 1 <= D {
		goto q
	}
	m.G0 = b
	return 0
k:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	as = base.I32_div_s(ar-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	C = c + 32
	at = Fn9512(m, C, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	s = i + 16
	E = D
r:
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	F = Fn614(m, l0, l1, au)
	a = m.M
	if F != 0 {
		k = F
		goto b
	}
	G = E + -1
	if G != 0 {
		s = s + 4
		E = G
		goto r
	}
	m.G0 = b
	return 0
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if U == 0 {
		g = i
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if aG == 0 {
		g = i
		goto c
	}
	m.G0 = b
	return -1
e:
	l = Fn903(m, f, l1)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto h
	}
	Fn2323(m, f)
	a = m.M
h:
	if l != 0 {
		goto s
	}
	m.G0 = b
	return -1
o:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	aE = base.I32_div_s(aD-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	L = d + 32
	aF = Fn9512(m, L, 80, 16832638, d)
	a = m.M
	Fn5245(m, 16868904, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = Fn2345(m, l)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		k = t
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		k = t
		goto b
	}
	Fn2323(m, l)
	a = m.M
	m.G0 = b
	return t
g:
	Fn2323(m, af)
	a = m.M
	e = ae
	goto a
m:
	aR = Fn618(m, g, 16863687)
	a = m.M
	if aR == 0 {
		e = V
		goto a
	}
	aS = Fn2340(m, l1, 19699560, h+12)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ab == 0 {
		e = aS
		goto a
	}
	u = Fn619(m, ab, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		e = u
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		e = u
		goto a
	}
	ae = u
	af = v
	goto g
}
func Fn619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, e, s, h, V, t, f, u, W, X, v, w, b, x, y, n int32
	var Y, z, Z, A, B, j, C, o, D, E, p, F, G, g, H, I int32
	var aa, c, ab, k, ac, ad, ae, af, ag, J, ah, K, ai, aj, L, ak int32
	var q, N, O, r, P, al, Q, R, i, S, T, l, d int32
	_, _, _ = V, ag, ak
	U = m.G0
	e = U - 16
	m.G0 = e
	if l0 != l1 {
		goto g
	}
	d = 1
a:
	m.G0 = e + 16
	return d
g:
	s = l0
	h = 0
h:
	V = Fn2340(m, s, 19699260, e+12)
	a = m.M
	t = 0
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == t {
		b = t
		goto b
	}
	u = 4
	W = *(*int32)(unsafe.Add(a, uint32(f+u)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&u == 0 {
		goto i
	}
	b = f
b:
	if h == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	if b != 0 {
		goto j
	}
	n = 0
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if z == n {
		A = n
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = Z
k:
	if A != 0 {
		goto l
	}
	B = n
m:
	d = B
	goto a
c:
	Fn2323(m, b)
	a = m.M
	d = l
	goto a
n:
	if j != 0 {
		goto o
	}
	p = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		d = p
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G == 0 {
		l = p
		goto c
	}
	d = p
	goto a
p:
	o = 1
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		d = o
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E == 0 {
		l = o
		goto c
	}
	d = o
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		b = 0
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		b = 0
		goto b
	}
	Fn2323(m, f)
	a = m.M
	b = 0
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if j != 1 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if C != l1 {
		s = C
		h = b
		goto h
	}
	goto p
l:
	B = -1
	goto m
o:
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(g+788)))
	if uint32(H) <= uint32(e) {
		goto e
	}
	if uint32(e) < uint32(H+-16384) {
		goto e
	}
	I = 16941078
	aa = m.G0
	c = aa - 112
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if uint32(c) < uint32(ab) {
		goto q
	}
	k = g + 44
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if ac != 0 {
		K = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	ad = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	ae = base.I32_div_s(ad-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = Fn4459(m, g, af, 16832682, c+16)
	a = m.M
	J = -1
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + J
	K = J
r:
	m.G0 = c + 112
	if K == 0 {
		goto e
	}
	q = -1
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		d = q
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O == 0 {
		l = q
		goto c
	}
	d = q
	goto a
e:
	if 1 <= j {
		goto s
	}
	i = 0
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		d = i
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		d = i
		goto a
	}
	l = i
	goto c
q:
	ai = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	aj = base.I32_div_s(ai-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	L = c + 32
	ak = Fn9512(m, L, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = b + 16
	P = j
t:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = Fn619(m, al, l1)
	a = m.M
	if Q != 0 {
		i = Q
		goto f
	}
	R = P + -1
	if R != 0 {
		r = r + 4
		P = R
		goto t
	}
	i = 0
	goto f
}
func Fn776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, N, O, P, u, d, g, v, Q, R, S, j, w, x, T, U int32
	var b, y, k, z, A, B, r, C, V, e, W, X, Y, Z, aa, c int32
	var D, ab, E, h, s, f, F, ac, ad, l, G, H, ae, n, af, ag int32
	var o, i, p, I, J, q, ah, ai, K, L int32
	_ = ad
	t = 0
	if l1 < t {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if l1 <= N {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, O, 16883844)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if l == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto f
	}
	Fn2323(m, l)
	a = m.M
f:
	ae = 0
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	if af != 0 {
		K = ae
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11]))) = l0
	return 0
k:
	return L
j:
	Fn2582(m, l0)
	a = m.M
	L = K
	goto k
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if p == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	if J != 0 {
		goto g
	}
	Fn2323(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	if ah != 0 {
		K = i
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10]))) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11]))) = l0
	return i
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	i = o
	goto d
l:
	F = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = Fn4454(m, ac, 16884468, F)
	a = m.M
	if l0 == F {
		L = t
		goto k
	}
	goto a
m:
	if l1 != 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if P == 0 {
		i = 19690960
		goto d
	}
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	d = l0 + 256
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if u == 0 {
		goto p
	}
	if l1 == v {
		o = g
		goto e
	}
	Q = Fn674(m, g, l1)
	a = m.M
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	o = R
	goto e
o:
	if u == 0 {
		goto q
	}
	if -1 < l1 {
		goto r
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, U, 16883941)
	a = m.M
	e = T
b:
	i = e
	goto d
p:
	if l1 == v {
		o = g
		goto e
	}
	S = Fn816(m, d, l1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < S {
		o = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	if x != 0 {
		goto a
	}
	Fn2323(m, j)
	a = m.M
	goto a
q:
	if -1 < l1 {
		goto s
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, X, 16883995)
	a = m.M
	f = W
c:
	i = f
	goto d
r:
	b = Fn2328(m, 19573120)
	a = m.M
	if b == 0 {
		e = 0
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = y
	k = Fn770(m, y, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	if k != 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z <= 1073741823 {
		goto u
	}
	e = 0
	goto b
t:
	B = 16
	r = k + B
	*(*int32)(unsafe.Add(a, uint32(b+20))) = r
	*(*int32)(unsafe.Add(a, uint32(b+B))) = r
	C = 8
	V = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = V
	*(*int32)(unsafe.Add(a, uint32(b+C))) = l1
	if l0 == 0 {
		goto h
	}
	if l1 == 0 {
		goto h
	}
	if l1 == 0 {
		goto h
	}
	base.MemoryCopy(m, r, l0, l1)
h:
	e = b
	goto b
u:
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		e = 0
		goto b
	}
	Fn2323(m, b)
	a = m.M
	e = 0
	goto b
s:
	if l0 == 0 {
		goto v
	}
	if l1 == 1 {
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		f = Y*24 + 19690980
		goto c
	}
v:
	if l1 == 0 {
		f = 19690960
		goto c
	}
	if !(uint32(l1) < 2147483631) {
		Z = 0
		aa = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, aa, 16905618)
		a = m.M
		f = Z
		goto c
	}
	c = Fn2589(m, l1+17)
	a = m.M
	if c == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = D + 1
x:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l1+16))) = uint8(ab)
	h = c
y:
	if l0 == 0 {
		s = h
		goto i
	}
	if l1 == 0 {
		s = h
		goto i
	}
	base.MemoryCopy(m, h+16, l0, l1)
	f = h
	goto c
i:
	f = s
	goto c
w:
	E = Fn4493(m)
	a = m.M
	if E != 0 {
		h = E
		goto y
	}
	s = 0
	goto i
}
func Fn815(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, d, c, p, q, Q, R, r, S, T, s, U, t, V, W, X int32
	var Y, Z, aa, f, u, v, ab, i, w, ac, ad, ae, g, x, y, h int32
	var z, A, B, af, C, ag, b, D, ah, E, ai, F, aj, G, ak, al int32
	var am, an, ao, j, ap, H, k, aq, I, ar, l, n, J, K, as, L int32
	var at, au, e, av, aw, o, N, O int32
	_, _, _, _ = aa, ad, ao, ar
	P = m.G0
	d = P - 64
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	if l1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	m.G0 = d + 64
	return
g:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q != 1 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if R != 19575216 {
		goto d
	}
	r = 0
	S = Fn524(m, l1, d+20, r)
	a = m.M
	if S == r {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 4
	U = *(*int32)(unsafe.Add(a, uint32(T+s)))
	t = 12
	V = *(*int32)(unsafe.Add(a, uint32(U+t)))
	W = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	X = *(*int32)(unsafe.Add(a, uint32(W+t)))
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = Fn4454(m, Z, 16831523, d)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == Y {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
	goto a
d:
	C = 0
	ag = m.G0
	b = ag - 96
	m.G0 = b
	D = -1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	ah = Fn524(m, c, b+52, C)
	a = m.M
	if ah != 0 {
		goto i
	}
	E = 0
	ai = Fn524(m, l1, b+8, E)
	a = m.M
	if ai == E {
		goto j
	}
i:
	F = 4
	aj = *(*int32)(unsafe.Add(a, uint32(c+F)))
	G = 12
	ak = *(*int32)(unsafe.Add(a, uint32(aj+G)))
	al = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	am = *(*int32)(unsafe.Add(a, uint32(al+G)))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	ao = Fn4454(m, an, 16831523, b)
	a = m.M
	e = C
b:
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if av == -1 {
		goto k
	}
	Fn519(m, b+52)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aw == -1 {
		goto l
	}
	Fn519(m, b+8)
	a = m.M
l:
	m.G0 = b + 96
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto a
	}
	Fn2323(m, o)
	a = m.M
	goto a
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	w = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if i <= w^2147483647 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = Fn1228(m, ac)
	a = m.M
c:
	Fn519(m, d+20)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
	goto a
n:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if B == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	base.MemoryCopy(m, g+i+16, af, B)
o:
	Fn519(m, d+20)
	a = m.M
	goto a
m:
	ae = Fn816(m, l0, w+i)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if -1 < ae {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
	goto c
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if j != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ap != 19575216 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H <= 1073741823 {
		goto p
	}
	e = l1
	goto b
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aq != 19575216 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I <= 1073741823 {
		goto q
	}
	e = c
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + 1
	e = l1
	goto b
f:
	if j <= k^2147483647 {
		goto r
	}
	ar = Fn4493(m)
	a = m.M
	e = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	e = c
	goto b
r:
	l = 0
	n = Fn770(m, l, k+j)
	a = m.M
	if n == l {
		e = l
		goto b
	}
	J = n + 16
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	base.MemoryCopy(m, J, as, K)
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if L == 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, J+at, au, L)
t:
	e = n
	goto b
}
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, t, u, an, a7, ao, ap, b, c, T, l, aq, a8, C, ar, as int32
	var D, a9, E, at, au, F, ba, G, av, aw, ax, H, bb, ay, j, d int32
	var e, bc, U, af, bd, az, aA, aB, ag, ah, V, v, w, W, aC, be int32
	var aD, aE, aF, n, I, aG, o, aH, bf, J, aI, aJ, K, bg, L, aK int32
	var aL, N, bh, O, aM, aN, aO, P, bi, aP, k, f, g, bj, X, ai int32
	var bk, aQ, aR, aS, aj, ak, Y, x, y, Z, aT, bl, aU, aV, aa, bm int32
	var aW, ab, h, bn, bo, bp, bq, br, p, aX, bs, aY, Q, al, z, aZ int32
	var A, a0, ac, bt, bu, a1, q, R, a2, bv, bw, ad, bx, a3, ae, i int32
	var by, bz, bA, bB, bC, r, a4, bD, a5, S, am, B, s int32
	a6 = m.G0
	t = a6 - 48
	m.G0 = t
	if l2 == 19619644 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = 0
	a7 = Fn524(m, l2, t+4, an)
	a = m.M
	if a7 != 0 {
		s = an
		goto c
	}
	ao = l0 + 16
	ap = 0
	b = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if l1 == 1 {
		n = ap
		goto h
	}
	if u < 1 {
		n = ap
		goto h
	}
	T = 0
w:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(ao+T))))
	aq = 0
	if c&3 == aq {
		goto p
	}
	if b == 0 {
		goto p
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a8 != l&255 {
		goto x
	}
	v = c
	w = b
d:
	W = v
	aC = w
y:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if be != l&255 {
		goto z
	}
	aE = W
A:
	if aE == 0 {
		n = T
		goto h
	}
	aF = T + 1
	if u != aF {
		T = aF
		goto w
	}
	n = u
h:
	if l1 == 0 {
		aa = u
		goto q
	}
	I = u
B:
	aG = I + -1
	if aG < n {
		aa = I
		goto q
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15+I))))
	aH = 0
	if c&3 == aH {
		goto r
	}
	if b == 0 {
		goto r
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bf != o&255 {
		goto C
	}
	x = c
	y = b
e:
	Z = x
	aT = y
D:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bl != o&255 {
		goto E
	}
	aV = Z
F:
	if aV != 0 {
		I = aG
		goto B
	}
	aa = I
q:
	Fn519(m, t+4)
	a = m.M
	if n != 0 {
		goto i
	}
	if aa != u {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bm != 19575216 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aW <= 1073741823 {
		goto G
	}
	s = l0
c:
	m.G0 = t + 48
	return s
v:
	aZ = l0 + 16
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a0 = 0
	if l1 == 1 {
		q = a0
		goto j
	}
	if A < 1 {
		q = a0
		goto j
	}
	ac = 0
H:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+ac))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt<<2)+uint32(_consts[14]))))
	if bu&8 == 0 {
		q = ac
		goto j
	}
	a1 = ac + 1
	if A != a1 {
		ac = a1
		goto H
	}
	q = A
j:
	if l1 == 0 {
		ad = A
		goto s
	}
	R = A
I:
	a2 = R + -1
	if a2 < q {
		ad = R
		goto s
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15+R))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv<<2)+uint32(_consts[14]))))
	if bw&8 != 0 {
		R = a2
		goto I
	}
	ad = R
s:
	if q != 0 {
		goto k
	}
	if ad != A {
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bx != 19575216 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a3 <= 1073741823 {
		goto J
	}
	s = l0
	goto c
l:
	aE = 0
	goto A
a:
	if j == 0 {
		goto l
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bc == l&255 {
		ah = d
		V = e
		goto t
	}
	if uint32(e) < 4 {
		ah = d
		V = e
		goto t
	}
	U = d
	af = e
K:
	bd = *(*int32)(unsafe.Add(a, uint32(U)))
	az = bd ^ l&255*16843009
	aA = -2139062144
	if (16843008-az|az)&aA != aA {
		v = U
		w = af
		goto d
	}
	aB = U + 4
	ag = af + -4
	if 3 < uint32(ag) {
		U = aB
		af = ag
		goto K
	}
	ah = aB
	V = ag
t:
	if V == 0 {
		goto l
	}
	v = ah
	w = V
	goto d
p:
	j = base.B2i32(b != aq)
	d = c
	e = b
	goto a
x:
	C = b + -1
	ar = 0
	as = base.B2i32(C != ar)
	D = c + 1
	if D&3 == ar {
		j = as
		d = D
		e = C
		goto a
	}
	if C == 0 {
		j = as
		d = D
		e = C
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a9 == l&255 {
		v = D
		w = C
		goto d
	}
	E = b + -2
	at = 0
	au = base.B2i32(E != at)
	F = c + 2
	if F&3 == at {
		j = au
		d = F
		e = E
		goto a
	}
	if E == 0 {
		j = au
		d = F
		e = E
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ba == l&255 {
		v = F
		w = E
		goto d
	}
	G = b + -3
	av = 0
	aw = base.B2i32(G != av)
	ax = 3
	H = c + ax
	if H&ax == av {
		j = aw
		d = H
		e = G
		goto a
	}
	if G == 0 {
		j = aw
		d = H
		e = G
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bb == l&255 {
		v = H
		w = G
		goto d
	}
	ay = b + -4
	j = base.B2i32(ay != 0)
	d = c + 4
	e = ay
	goto a
z:
	aD = aC + -1
	if aD != 0 {
		W = W + 1
		aC = aD
		goto y
	}
	goto l
m:
	aV = 0
	goto F
b:
	if k == 0 {
		goto m
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bj == o&255 {
		ak = f
		Y = g
		goto u
	}
	if uint32(g) < 4 {
		ak = f
		Y = g
		goto u
	}
	X = f
	ai = g
L:
	bk = *(*int32)(unsafe.Add(a, uint32(X)))
	aQ = bk ^ o&255*16843009
	aR = -2139062144
	if (16843008-aQ|aQ)&aR != aR {
		x = X
		y = ai
		goto e
	}
	aS = X + 4
	aj = ai + -4
	if 3 < uint32(aj) {
		X = aS
		ai = aj
		goto L
	}
	ak = aS
	Y = aj
u:
	if Y == 0 {
		goto m
	}
	x = ak
	y = Y
	goto e
r:
	k = base.B2i32(b != aH)
	f = c
	g = b
	goto b
C:
	J = b + -1
	aI = 0
	aJ = base.B2i32(J != aI)
	K = c + 1
	if K&3 == aI {
		k = aJ
		f = K
		g = J
		goto b
	}
	if J == 0 {
		k = aJ
		f = K
		g = J
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bg == o&255 {
		x = K
		y = J
		goto e
	}
	L = b + -2
	aK = 0
	aL = base.B2i32(L != aK)
	N = c + 2
	if N&3 == aK {
		k = aL
		f = N
		g = L
		goto b
	}
	if L == 0 {
		k = aL
		f = N
		g = L
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bh == o&255 {
		x = N
		y = L
		goto e
	}
	O = b + -3
	aM = 0
	aN = base.B2i32(O != aM)
	aO = 3
	P = c + aO
	if P&aO == aM {
		k = aN
		f = P
		g = O
		goto b
	}
	if O == 0 {
		k = aN
		f = P
		g = O
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bi == o&255 {
		x = P
		y = O
		goto e
	}
	aP = b + -4
	k = base.B2i32(aP != 0)
	f = c + 4
	g = aP
	goto b
E:
	aU = aT + -1
	if aU != 0 {
		Z = Z + 1
		aT = aU
		goto D
	}
	goto m
i:
	ab = ao + n
	h = aa - n
	if -1 < h {
		goto M
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bo, 16883995)
	a = m.M
	z = bn
f:
	s = z
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW + 1
	s = l0
	goto c
M:
	if ab == 0 {
		goto N
	}
	if h == 1 {
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
		z = bp*24 + 19690980
		goto f
	}
N:
	if h == 0 {
		z = 19690960
		goto f
	}
	if !(uint32(h) < 2147483631) {
		bq = 0
		br = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, br, 16905618)
		a = m.M
		z = bq
		goto f
	}
	p = Fn2589(m, h+17)
	a = m.M
	if p == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19575216
	aX = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < aX {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = aX + 1
P:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(p+8))) = h
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(p+h+16))) = uint8(bs)
	Q = p
Q:
	if ab == 0 {
		al = Q
		goto n
	}
	if h == 0 {
		al = Q
		goto n
	}
	base.MemoryCopy(m, Q+16, ab, h)
	z = Q
	goto f
n:
	z = al
	goto f
O:
	aY = Fn4493(m)
	a = m.M
	if aY != 0 {
		Q = aY
		goto Q
	}
	al = 0
	goto n
k:
	ae = aZ + q
	i = ad - q
	if -1 < i {
		goto R
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bz, 16883995)
	a = m.M
	B = by
g:
	s = B
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3 + 1
	s = l0
	goto c
R:
	if ae == 0 {
		goto S
	}
	if i == 1 {
		bA = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		B = bA*24 + 19690980
		goto g
	}
S:
	if i == 0 {
		B = 19690960
		goto g
	}
	if !(uint32(i) < 2147483631) {
		bB = 0
		bC = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, bC, 16905618)
		a = m.M
		B = bB
		goto g
	}
	r = Fn2589(m, i+17)
	a = m.M
	if r == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 19575216
	a4 = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < a4 {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = a4 + 1
U:
	Fn2386(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(r+8))) = i
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(r+i+16))) = uint8(bD)
	S = r
V:
	if ae == 0 {
		am = S
		goto o
	}
	if i == 0 {
		am = S
		goto o
	}
	base.MemoryCopy(m, S+16, ae, i)
	B = S
	goto g
o:
	B = am
	goto g
T:
	a5 = Fn4493(m)
	a = m.M
	if a5 != 0 {
		S = a5
		goto V
	}
	am = 0
	goto o
}
func Fn1009(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, W, X, c, i, j, k, l, n, o, p, q, d, e, f, g int32
	var h, G, Q, R, Y, P, I, H, S, Z, aa, J, K, L, N, O int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, am, an, ao, T, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, U, aB, V int32
	var aA int64
	b = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	X = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if X < 1 {
		an = b
		ao = b
		T = b
		ap = b
		aq = b
		ar = b
		as = b
		at = b
		au = b
		av = b
		aw = b
		ax = b
		ay = b
		az = b
		U = b
		goto c
	}
	c = 0
	i = c
	j = c
	k = c
	l = c
	n = c
	o = c
	p = c
	q = c
	d = c
	e = c
	f = c
	g = c
	h = c
	G = c
	Q = c
	R = W + 16
	Y = X
d:
	P = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if -1 < P {
		goto e
	}
	r = i
	s = j
	t = k + 1
	u = l
	v = n
	w = o
	x = p
	y = q
	z = d
	A = e
	B = f
	C = g
	D = h
	E = G
	F = Q
a:
	am = Y + -1
	if am != 0 {
		i = r
		j = s
		k = t
		l = u
		n = v
		o = w
		p = x
		q = y
		d = z
		e = A
		f = B
		g = C
		h = D
		G = E
		Q = F
		R = R + 1
		Y = am
		goto d
	}
	an = r
	ao = s
	T = t
	ap = u
	aq = v
	ar = w
	as = x
	at = y
	au = z
	av = A
	aw = B
	ax = C
	ay = D
	az = E
	U = F
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = as
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = U
	aB = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	V = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = V
	*(*int64)(unsafe.Add(a, uint32(l1)+76)) = aA
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = V + (U + T)
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = V
	return
e:
	I = Q + 1
	H = P & 255
	if H&14 == 0 {
		goto f
	}
	S = H & 2
	if H&8 == 0 {
		goto g
	}
	if S != 0 {
		goto h
	}
	Z = e
i:
	if S != 0 {
		goto j
	}
	aa = 1
k:
	J = aa
	K = Z
	L = f
	N = g
	O = h
b:
	ab = G + 1
	if uint32(P) < 64 {
		r = i
		s = j
		t = k
		u = l
		v = n
		w = o
		x = p
		y = q
		z = J
		A = K
		B = L
		C = N
		D = O
		E = ab
		F = I
		goto a
	}
	ac = 1
	r = i
	s = j
	t = k
	u = l
	v = n
	w = o + ac
	x = p + ac
	y = q
	z = J
	A = K
	B = L
	C = N
	D = O
	E = ab
	F = I
	goto a
f:
	if uint32(P) < 64 {
		goto l
	}
	ad = 1
	ae = n + ad
	af = p + ad
	if H&16 == 0 {
		r = i
		s = j
		t = k
		u = l
		v = ae
		w = o
		x = af
		y = q
		z = d
		A = e
		B = f
		C = g
		D = h
		E = G
		F = I
		goto a
	}
	ah = i
	ai = j + 1
	aj = ae
	ak = af
	al = q
m:
	r = ah
	s = ai
	t = k
	u = l + 1
	v = aj
	w = o
	x = ak
	y = al
	z = d
	A = e
	B = f
	C = g
	D = h
	E = G
	F = I
	goto a
g:
	if S == 0 {
		goto n
	}
	if H&4 == 0 {
		goto o
	}
	J = d
	K = e
	L = f
	N = g + 1
	O = h
	goto b
h:
	Z = 1
	goto i
j:
	aa = d
	goto k
n:
	J = d
	K = e
	L = f + 1
	N = g
	O = h
	goto b
o:
	J = d
	K = e
	L = f
	N = g
	O = h + 1
	goto b
l:
	ag = q + 1
	if H&16 == 0 {
		r = i
		s = j
		t = k
		u = l
		v = n
		w = o
		x = p
		y = ag
		z = d
		A = e
		B = f
		C = g
		D = h
		E = G
		F = I
		goto a
	}
	ah = i + 1
	ai = j
	aj = n
	ak = p
	al = ag
	goto m
}
func Fn1046(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.M
	var h, f, q, i, g, r, o, s, t, p, u, v, w, x, a, d float64
	var b, c, y, z, A, B, C, D, E, F, j, k, l, n, G float64
	var H int32
	h = *(*float64)(unsafe.Add(e, uint32(l1)+8))
	f = *(*float64)(unsafe.Add(e, uint32(l2)))
	q = base.F64_mul(h, f)
	i = *(*float64)(unsafe.Add(e, uint32(l1)))
	g = *(*float64)(unsafe.Add(e, uint32(l2)+8))
	r = base.F64_mul(i, g)
	o = base.F64_add(q, r)
	*(*float64)(unsafe.Add(e, uint32(l0)+8)) = o
	s = base.F64_mul(i, f)
	t = base.F64_mul(h, g)
	p = base.F64_sub(s, t)
	*(*float64)(unsafe.Add(e, uint32(l0))) = p
	if base.F64_eq(p, p) != 0 {
		goto a
	}
	if base.F64_eq(o, o) != 0 {
		goto a
	}
	if base.F64_eq(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		u = float64(1)
		goto d
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		H = 1
		a = h
		d = f
		b = i
		c = g
		goto e
	}
	u = float64(0)
d:
	if base.F64_ne(g, g) != 0 {
		goto f
	}
	v = g
g:
	if base.F64_ne(f, f) != 0 {
		goto h
	}
	w = f
i:
	if base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	x = float64(0)
k:
	H = 0
	a = base.F64_copysign(x, h)
	d = w
	b = base.F64_copysign(u, i)
	c = v
e:
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		y = float64(1)
		goto l
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto m
	}
	y = float64(0)
l:
	if base.F64_ne(a, a) != 0 {
		goto n
	}
	z = a
o:
	if base.F64_ne(b, b) != 0 {
		goto p
	}
	A = b
q:
	if base.F64_eq(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	B = float64(0)
s:
	j = z
	k = base.F64_copysign(y, d)
	l = A
	n = base.F64_copysign(B, c)
c:
	G = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(e, uint32(l0)+8)) = base.F64_mul(base.F64_add(base.F64_mul(l, n), base.F64_mul(k, j)), G)
	*(*float64)(unsafe.Add(e, uint32(l0))) = base.F64_mul(base.F64_sub(base.F64_mul(l, k), base.F64_mul(j, n)), G)
a:
	return
f:
	v = base.F64_copysign(float64(0), g)
	goto g
h:
	w = base.F64_copysign(float64(0), f)
	goto i
j:
	x = float64(1)
	goto k
m:
	if H == 0 {
		j = a
		k = d
		l = b
		n = c
		goto c
	}
	if base.F64_eq(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	if base.F64_eq(base.F64_abs(r), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	if base.F64_eq(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto a
	}
b:
	if base.F64_ne(c, c) != 0 {
		goto t
	}
	C = c
u:
	if base.F64_ne(d, d) != 0 {
		goto v
	}
	D = d
w:
	if base.F64_ne(a, a) != 0 {
		goto x
	}
	E = a
y:
	if base.F64_ne(b, b) != 0 {
		goto z
	}
	F = b
A:
	j = E
	k = D
	l = F
	n = C
	goto c
n:
	z = base.F64_copysign(float64(0), a)
	goto o
p:
	A = base.F64_copysign(float64(0), b)
	goto q
r:
	B = float64(1)
	goto s
t:
	C = base.F64_copysign(float64(0), c)
	goto u
v:
	D = base.F64_copysign(float64(0), d)
	goto w
x:
	E = base.F64_copysign(float64(0), a)
	goto y
z:
	F = base.F64_copysign(float64(0), b)
	goto A
}
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, F, b, i, G, H, j, I, J, t, K, L, N, g, u, h int32
	var e, k, O, P, Q, R, S, T, U, V, W, l, v, n, X, o int32
	var Y, Z, w, aa, x, ab, ac, ad, ae, p, y, af, ag, z, q, A int32
	var ah, c, B, r, C, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, f, D, E, d int32
	_, _, _ = N, ae, ar
	s = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if s < i {
		goto f
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j == G {
		t = s
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(j+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I+84)))
	t = J << 3 >> 31 & j
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	N = Fn4454(m, H, 16788696, b)
	a = m.M
	d = 0
a:
	m.G0 = b + 48
	return d
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	u = 4
	h = *(*int32)(unsafe.Add(a, uint32(g+u)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = -1
	O = *(*int32)(unsafe.Add(a, uint32(e+u)))
	P = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if k < P {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	if -1 < R {
		goto b
	}
	S = Fn2866(m, h, e)
	a = m.M
	v = S
h:
	if v != 0 {
		goto i
	}
	n = 0
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o == n {
		w = n
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	w = Z << 3 >> 31 & o
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = 12
	ab = *(*int32)(unsafe.Add(a, uint32(aa+x)))
	ac = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+x)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	ae = Fn4454(m, X, 17025966, b+16)
	a = m.M
	d = n
	goto a
i:
	p = 1
	if l1 == 0 {
		goto k
	}
	y = 4
	af = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+87))))
	if ag&y != 0 {
		goto l
	}
k:
	Fn4503(m, 16937735, 557)
	a = m.M
	c = 0
m:
	if c != 0 {
		goto n
	}
	d = 0
	goto a
b:
	T = Fn618(m, h, 16807187)
	a = m.M
	if T == 0 {
		l = k
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if U == 19648964 {
		goto o
	}
	V = Fn618(m, e, 16863620)
	a = m.M
	if V == 0 {
		l = k
		goto c
	}
o:
	W = Fn619(m, h, e)
	a = m.M
	l = W
c:
	v = l
	goto h
n:
	B = 20
	r = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	C = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r+B))))
	if ai&1 == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	ak = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, c, aj, l2)
	a = m.M
	f = ak
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		d = f
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		d = f
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = f
	goto a
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if i < z {
		goto q
	}
	q = z
r:
	if p < q {
		goto s
	}
	A = p
t:
	ah = Fn2802(m, l1+20, A-p)
	a = m.M
	c = ah
	goto m
q:
	q = i
	goto r
s:
	A = q
	goto t
p:
	if l2 == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&32 == 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if an == 0 {
		goto e
	}
u:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	ar = Fn4454(m, aq, 16804541, b+32)
	a = m.M
	f = ap
	goto d
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	at = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, g, c, as)
	a = m.M
	f = at
	goto d
}
func Fn1197(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, s, t, u, c, v, w, x, d, y, z, A, e, B, C int32
	var D, f, E, F, G, g, H, I, J, h, K, L, N, i, O, P int32
	var Q, j, R, S, T, k, U, V, W, l, X, Y, Z, n, aa, ab int32
	var ac, o, ad, ae, af, p, ag, ah, ai, q, aj, ak int32
	r = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = t
			if t != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	u = l0 + 40
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = w
			if w != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	x = l0 + 44
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = z
			if z != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	A = l0 + 48
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = C
			if C != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	D = l0 + 52
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = F
			if F != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	G = l0 + 56
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = I
			if I != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	J = l0 + 60
	h = *(*int32)(unsafe.Add(a, uint32(J)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = L
			if L != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	N = l0 + 64
	i = *(*int32)(unsafe.Add(a, uint32(N)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(N))) = 0
		O = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < O {
		} else {
			P = O + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = P
			if P != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	Q = l0 + 68
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Q))) = 0
		R = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = S
			if S != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	T = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(T))) = 0
		U = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = V
			if V != 0 {
			} else {
				Fn2323(m, k)
				a = m.M
			}
		}
	}
	W = l0 + 12
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(W))) = 0
		X = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = Y
			if Y != 0 {
			} else {
				Fn2323(m, l)
				a = m.M
			}
		}
	}
	Z = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Z))) = 0
		aa = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < aa {
		} else {
			ab = aa + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = ab
			if ab != 0 {
			} else {
				Fn2323(m, n)
				a = m.M
			}
		}
	}
	ac = l0 + 20
	o = *(*int32)(unsafe.Add(a, uint32(ac)))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ac))) = 0
		ad = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ae
			if ae != 0 {
			} else {
				Fn2323(m, o)
				a = m.M
			}
		}
	}
	af = l0 + 28
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(af))) = 0
		ag = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = ah
			if ah != 0 {
			} else {
				Fn2323(m, p)
				a = m.M
			}
		}
	}
	ai = l0 + 24
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	if q == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ai))) = 0
		aj = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < aj {
		} else {
			ak = aj + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = ak
			if ak != 0 {
			} else {
				Fn2323(m, q)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aO, h, d, aP, aQ, aR, aS, aT, x, o, Q, R, S, T, y, U int32
	var aU, V, aV, W, X, aW, p, q, aX, aY, Y, e, Z, aa, ab, ac int32
	var ad, z, ae, aZ, af, a0, ag, b, i, r, a1, A, a2, a3, a4, ah int32
	var ai, a5, B, aj, ak, C, s, a6, D, a7, a8, a9, al, am, ba, E int32
	var an, ao, F, t, bb, G, bc, bd, be, ap, aq, bf, H, ar, as, I int32
	var at, f, J, K, au, av, L, aw, ax, bg, bh, ay, bi, j, bj, u int32
	var v, bk, bl, az, g, aA, N, aB, aC, aD, w, bm, bn, O, aE, aF int32
	var aG, aH, aI, aJ, P, aK, bo, aL, bp, k, aM, aN, l, n, c int32
	aO = m.G0
	h = aO - 16
	m.G0 = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if aP != 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if aQ != 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aR == 0 {
		goto m
	}
d:
	if d == 0 {
		goto n
	}
	if d == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if aT&32 != 0 {
		goto p
	}
o:
	Fn4503(m, 16937485, 4552)
	a = m.M
	X = 0
q:
	b = X
r:
	i = 0
	if b == i {
		c = i
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if r == 0 {
		goto e
	}
	a1 = 19717060
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if a2&32 != 0 {
		goto s
	}
	if A == 19614240 {
		goto t
	}
	a3 = Fn2866(m, A, 19614240)
	a = m.M
	if a3 == 0 {
		goto u
	}
t:
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a4, 16789825)
	a = m.M
	B = -1
f:
	if -1 < B {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		c = i
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	C = 0
	if ak == C {
		l = b
		n = C
		goto b
	}
	c = C
a:
	m.G0 = h + 16
	return c
b:
	Fn2323(m, l)
	a = m.M
	c = n
	goto a
v:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	ay = 3
	bi = m.G0
	j = bi - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	bj = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	if v == bj {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18]))) = bl + -1
	Fn2386(m, v)
	a = m.M
	g = v
x:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	aA = ay
	N = g + 16
	aB = 0
y:
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aC + 4
	aD = 1
	w = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB&aD != 0 {
		O = aD
		goto z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+85))))
	O = int32(uint32(bn&64) >> 6)
z:
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
A:
	*(*int32)(unsafe.Add(a, uint32(N))) = w
	aF = aA + -1
	if aF != 0 {
		aA = aF
		N = N + 4
		aB = O
		goto y
	}
	if O == 0 {
		k = g
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+3836)))
	aI = aH + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	P = g + -8
	*(*int32)(unsafe.Add(a, uint32(aJ))) = P
	aK = g + -4
	bo = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ | bo&3
	aL = aG + 3824
	bp = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bp + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI))) = P
	k = g
g:
	m.G0 = j + 16
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		c = k
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		c = k
		goto a
	}
	l = f
	n = k
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < au {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = au + 1
B:
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < av {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = av + 1
C:
	L = Fn2800(m, J, K)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aw {
		c = L
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ax
	if ax != 0 {
		c = L
		goto a
	}
	l = 19619644
	n = L
	goto b
c:
	if f != 19619644 {
		goto v
	}
	goto h
m:
	if d == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
	f = d
	goto c
n:
	aW = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	if q == aW {
		goto D
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15]))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16]))) = aY + -1
	Fn2386(m, q)
	a = m.M
	e = q
E:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	z = e + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	ae = e + -4
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | aZ&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = Z
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = Z
	af = aa + 3824
	a0 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	ag = e
F:
	b = ag
	goto r
p:
	x = 0
	o = Fn2003(m, d, x)
	a = m.M
	if o == x {
		W = x
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	y = o + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = y
	U = o + -4
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | aU&3
	V = Q + 3824
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aV + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = y
	W = o
G:
	X = W
	goto q
D:
	Y = Fn4588(m, 19611248)
	a = m.M
	if Y != 0 {
		e = Y
		goto E
	}
	Fn1928(m, 19614452)
	a = m.M
	ag = 0
	goto F
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if s == 0 {
		goto i
	}
	a6 = 19718580
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if a7&32 != 0 {
		goto H
	}
	if D == 19614240 {
		goto I
	}
	a8 = Fn2866(m, D, 19614240)
	a = m.M
	if a8 == 0 {
		goto J
	}
I:
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a9, 16789825)
	a = m.M
	E = -1
j:
	if -1 < E {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		c = i
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	F = 0
	if ao == F {
		l = b
		n = F
		goto b
	}
	c = F
	goto a
s:
	ah = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = ah + 1
K:
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ai + 1
L:
	a5 = Fn1946(m, b, a1, r)
	a = m.M
	B = a5
	goto f
u:
	Fn4503(m, 16937485, 2799)
	a = m.M
	B = -1
	goto f
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if t == 0 {
		f = b
		goto c
	}
	bb = 19717088
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if bc&32 != 0 {
		goto M
	}
	if G == 19614240 {
		goto N
	}
	bd = Fn2866(m, G, 19614240)
	a = m.M
	if bd == 0 {
		goto O
	}
N:
	be = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, be, 16789825)
	a = m.M
	H = -1
k:
	if -1 < H {
		f = b
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		c = i
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	I = 0
	if as == I {
		l = b
		n = I
		goto b
	}
	c = I
	goto a
H:
	al = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = al + 1
P:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
Q:
	ba = Fn1946(m, b, a6, s)
	a = m.M
	E = ba
	goto j
J:
	Fn4503(m, 16937485, 2799)
	a = m.M
	E = -1
	goto j
M:
	ap = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = ap + 1
R:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
S:
	bf = Fn1946(m, b, bb, t)
	a = m.M
	H = bf
	goto k
O:
	Fn4503(m, 16937485, 2799)
	a = m.M
	H = -1
	goto k
l:
	k = 0
	goto g
w:
	az = Fn4590(m, 19637168, ay)
	a = m.M
	if az != 0 {
		g = az
		goto x
	}
	goto l
	goto l
}
func Fn1425(m *base.Module, l0 int32) int32 {
	a := m.M
	var ab, c, A, ac, B, k, u, ad, C, D, n, E, F, o, G, H int32
	var I, ae, p, af, ag, ah, J, q, ai, f, aj, i, K, ak, al, L int32
	var v, am, l, j, an, d, r, ao, w, N, ap, aq, ar, O, P, x int32
	var Q, as, at, g, b, y, R, S, au, av, aw, s, ax, ay, az, t int32
	var T, U, aA, aB, V, z, W, aC, h, X, Y, aD, Z, aE, aa, aF int32
	var aG, e int32
	_, _, _, _, _, _ = ap, aq, as, at, aB, aG
	ab = m.G0
	c = ab - 32
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if ac&1 == 0 {
		goto h
	}
	if A != 19571784 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, _consts[23]))
	k = Fn3310(m, 16836346)
	a = m.M
	if k != 0 {
		goto j
	}
	I = -1
k:
	if I != 0 {
		e = -1
		goto a
	}
i:
	ae = m.G0
	p = ae - 16
	m.G0 = p
	af = Fn1789(m, l0, p+12)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ag == 0 {
		J = af
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ah, 16788227)
	a = m.M
	J = -1
l:
	m.G0 = p + 16
	h = J
c:
	X = -1
	if h != X {
		goto m
	}
	Y = 0
	aD = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, uint32(aD+88)))
	if Z == Y {
		aa = Y
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aE
n:
	if aa != 0 {
		e = X
		goto a
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = Fn4454(m, aF, 17010849, c+16)
	a = m.M
	e = -1
a:
	m.G0 = c + 32
	return e
h:
	q = -1
	ai = Fn2340(m, l0, 19711984, c+28)
	a = m.M
	if ai < 0 {
		e = q
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if f == 0 {
		goto p
	}
	aj = 0
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	K = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K+85))))
	if ak&8 == aj {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(K+28)))
	L = *(*int32)(unsafe.Add(a, uint32(f+al)))
	if L != 0 {
		goto r
	}
q:
	v = 0
	am = Fn889(m, i, f, v, v, v)
	a = m.M
	b = am
s:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, y)
	a = m.M
e:
	if b == 0 {
		e = q
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+87))))
	if av&1 == 0 {
		goto t
	}
	aw = m.G0
	s = aw - 16
	m.G0 = s
	ax = Fn1789(m, b, s+12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ay == 0 {
		t = ax
		goto u
	}
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, az, 16788227)
	a = m.M
	t = -1
u:
	m.G0 = s + 16
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		h = t
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		h = t
		goto c
	}
	Fn2323(m, b)
	a = m.M
	h = t
	goto c
j:
	u = 0
	ad = *(*int32)(unsafe.Add(a, _consts[23]))
	if B != 0 {
		goto v
	}
	C = ad
w:
	D = 0
	n = Fn3700(m, k, C, 1, D, D)
	a = m.M
	if n != 0 {
		goto x
	}
	o = -1
d:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto f
	}
	Fn2323(m, k)
	a = m.M
f:
	I = o
	goto k
x:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < E {
		o = u
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	if F != 0 {
		o = u
		goto d
	}
	Fn2323(m, n)
	a = m.M
	o = u
	goto d
v:
	C = B
	goto w
p:
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aC, 16997611)
	a = m.M
	e = q
	goto a
r:
	l = 0
	j = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l, l, l)
	a = m.M
	an = m.G0
	d = an - 64
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if j != 0 {
		goto y
	}
	if r == 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ao != 0 {
		g = 0
		goto b
	}
z:
	w = 0
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	if f == w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	ap = Fn4459(m, i, N, 16854222, d+16)
	a = m.M
	g = w
b:
	m.G0 = d + 64
	b = g
	goto s
y:
	if r == 0 {
		g = j
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ar == 0 {
		g = j
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto g
	}
	Fn2323(m, j)
	a = m.M
g:
	x = 0
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	if f == x {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f
	as = Fn4489(m, i, Q, 16794399, d+48)
	a = m.M
	g = x
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	aq = Fn4459(m, i, N, 16854176, d)
	a = m.M
	g = w
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	at = Fn4489(m, i, Q, 16794356, d+32)
	a = m.M
	g = x
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	aB = Fn4454(m, aA, 16950299, c)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		e = q
		goto a
	}
	z = -1
	W = V + z
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		e = z
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = z
	goto a
m:
	if h <= -1 {
		goto o
	}
	e = h
	goto a
}
func Fn1450(m *base.Module, l0 int32) float64 {
	a := m.M
	var ao, d, ap, aq, ar, i, F, G, o, H, p, q, I, J, K, r int32
	var L, as, N, s, t, O, u, P, at, e, au, k, av, aw, ax, Q int32
	var ay, az, R, S, aA, aB, aC, c, v, T, w, x, U, V, W, y int32
	var X, aD, Y, z, A, aE, aF, Z, aa, ab, ac, aG, B, j, C, aH int32
	var ad, ae, l, af, ag, h, ah, ai, n, aj, ak, al, am int32
	var aI, aJ, aK, f, g, D, E, b float64
	var an int64
	_, _ = aC, aF
	ao = m.G0
	d = ao - 48
	m.G0 = d
	if l0 != 0 {
		goto m
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	i = Fn3310(m, 16861263)
	a = m.M
	if i == ap {
		goto c
	}
	Fn4458(m, ar, aq, i)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	b = float64(-1)
a:
	m.G0 = d + 48
	return b
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o == 19603868 {
		goto n
	}
	H = 19603868
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto o
	}
	q = o
p:
	if q != H {
		goto q
	}
	t = 1
i:
	if t == 0 {
		goto r
	}
n:
	aI = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	b = aI
	goto a
r:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(O+48)))
	if u == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+72)))
	if P != 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(u+132)))
	if at == 0 {
		goto j
	}
	e = Fn509(m, l0)
	a = m.M
	if e != 0 {
		goto t
	}
	b = float64(-1)
	goto a
d:
	t = s
	goto i
o:
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if K < 1 {
		s = J
		goto d
	}
	r = p + 16
	L = K
u:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if as == H {
		goto v
	}
	N = L + -1
	if N == 0 {
		s = J
		goto d
	}
	r = r + 4
	L = N
	goto u
w:
	s = 0
	goto d
q:
	I = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if I != 0 {
		q = I
		goto p
	}
	goto w
v:
	t = 1
	goto i
s:
	g = float64(-1)
	c = m.T0[P].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c == 0 {
		b = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if v == 19603868 {
		goto k
	}
	T = 19603868
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto x
	}
	x = v
y:
	if x != T {
		goto z
	}
	A = 1
l:
	if A != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	aF = Fn4454(m, aE, 16950921, d+16)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		b = g
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa == 0 {
		E = g
		goto e
	}
	b = g
	goto a
j:
	aA = *(*int32)(unsafe.Add(a, uint32(O+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	aB = *(*int32)(unsafe.Add(a, _consts[7]))
	aC = Fn4454(m, aB, 16823444, d)
	a = m.M
	b = float64(-1)
	goto a
t:
	au = m.G0
	k = au - 16
	m.G0 = k
	if e != 0 {
		goto B
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	f = float64(-1)
b:
	m.G0 = k + 16
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		b = f
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		b = f
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = f
	goto a
B:
	av = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&1 == 0 {
		ax = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, ax, 16928100)
		a = m.M
		f = float64(-1)
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(Q)) {
		ay = *(*int32)(unsafe.Add(a, uint32(e+12)))
		f = base.F64_convert_i32_s(ay * (1 - Q&3))
		goto b
	}
	aJ = Fn1840(m, e, k+8)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if !(an < 1025) {
		az = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, az, 16799542)
		a = m.M
		f = float64(-1)
		goto b
	}
	aK = Fn9437(m, aJ, base.I32_wrap_i64(an))
	a = m.M
	f = aK
	goto b
e:
	Fn2323(m, c)
	a = m.M
	b = E
	goto a
k:
	D = *(*float64)(unsafe.Add(a, uint32(c+8)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		b = D
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		b = D
		goto a
	}
	E = D
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	ab = *(*int32)(unsafe.Add(a, _consts[24]))
	ac = d + 32
	aG = m.G0
	B = aG - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ac
	j = Fn3324(m, 16991933, ac)
	a = m.M
	if j != 0 {
		goto C
	}
	n = -1
f:
	m.G0 = B + 16
	if n == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		b = g
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		E = g
		goto e
	}
	b = g
	goto a
g:
	A = z
	goto l
x:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if W < 1 {
		z = V
		goto g
	}
	y = w + 16
	X = W
D:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if aD == T {
		goto E
	}
	Y = X + -1
	if Y == 0 {
		z = V
		goto g
	}
	y = y + 4
	X = Y
	goto D
F:
	z = 0
	goto g
z:
	U = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if U != 0 {
		x = U
		goto y
	}
	goto F
E:
	A = 1
	goto l
C:
	C = 0
	aH = *(*int32)(unsafe.Add(a, _consts[23]))
	if ab != 0 {
		goto G
	}
	ad = aH
H:
	ae = 0
	l = Fn3700(m, j, ad, 1, ae, ae)
	a = m.M
	if l != 0 {
		goto I
	}
	h = -1
h:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		n = h
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		n = h
		goto f
	}
	Fn2323(m, j)
	a = m.M
	n = h
	goto f
I:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		h = C
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		h = C
		goto h
	}
	Fn2323(m, l)
	a = m.M
	h = C
	goto h
G:
	ad = ab
	goto H
}
func Fn1864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, I, J, K, L, u, aK, h, N, O, aL, P, Q, R, S int32
	var aM, aN, aO, aP, T, i, U, aQ, V, W, X, aR, aS, aT, aU, Y int32
	var l, Z, aa, b, ab, aV, ac, aW, ad, ae, aX, aY, r, aZ, v, a0 int32
	var d, c, af, g, ag, ah, ai, a1, aj, ak, al, am, an, ao, ap, a2 int32
	var a3, a4, n, aq, w, x, ar, as, at, y, au, a5, av, z, A, s int32
	var a6, aw, B, C, ax, ay, az, D, aA, a7, aB, E, F, a8, t, G int32
	var aC, a9, f, j, aD, aE, aF, aG, aH, o, H, ba, bb, aI, aJ, k int32
	var bc, bd, p int32
	_, _ = a4, bb
	if l0 == 19610276 {
		goto q
	}
	q = 0
	e = Fn1864(m, 19610276, l1, l2)
	a = m.M
	if e == q {
		p = q
		goto a
	}
	I = e + 8
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = int32(uint32(J) >> 3)
	L = 1
	if uint32(L) < uint32(K) {
		goto r
	}
	u = L
s:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	h = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	if h != 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		p = q
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		p = q
		goto a
	}
	Fn2323(m, e)
	a = m.M
	return 0
a:
	return p
q:
	if l1 != 0 {
		goto u
	}
	if l2 != 0 {
		goto v
	}
	return 19674560
t:
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aL&3 | J&-8
	P = u << 2
	if P == 0 {
		goto w
	}
	Q = 12
	base.MemoryCopy(m, h+Q, e+Q, P)
w:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R <= 1073741823 {
		goto x
	}
	return h
r:
	u = K
	goto s
x:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		return h
	}
	Fn2323(m, e)
	a = m.M
	return h
u:
	if l2 != 0 {
		goto y
	}
	aO = Fn577(m, l1)
	a = m.M
	return aO
v:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aN, 16788830)
	a = m.M
	return aM
y:
	aP = m.G0
	T = aP - 16
	m.G0 = T
	i = Fn509(m, l2)
	a = m.M
	if i != 0 {
		goto z
	}
	b = -1
e:
	m.G0 = T + 16
	if b != -1 {
		goto A
	}
	ab = 0
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = *(*int32)(unsafe.Add(a, uint32(aV+88)))
	if ac == ab {
		ad = ab
		goto B
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = aW
B:
	if ad != 0 {
		p = 0
		goto a
	}
A:
	if 36 < b {
		goto C
	}
	ae = 0
	if base.B2i32(b != ae)&base.B2i32(b < 2) == ae {
		goto D
	}
C:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aY, 16984134)
	a = m.M
	return aX
z:
	U = Fn1792(m, i)
	a = m.M
	if U != -1 {
		l = U
		goto j
	}
	aQ = 0
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if W == aQ {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if X == 0 {
		goto f
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[12]))
	aT = Fn4470(m, X, aS)
	a = m.M
	if aT == aR {
		goto f
	}
	Fn4460(m, V)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aU&3 == 2 {
		goto E
	}
	Y = 2147483647
F:
	l = Y
j:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		b = l
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		b = l
		goto e
	}
	Fn2323(m, i)
	a = m.M
	b = l
	goto e
f:
	l = -1
	goto j
E:
	Y = -2147483648
	goto F
D:
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if aZ&16 == 0 {
		goto G
	}
	v = 0
	a0 = m.G0
	d = a0 - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	c = Fn3423(m, l1)
	a = m.M
	if c == v {
		n = v
		goto c
	}
	af = Fn3380(m, c, d+8)
	a = m.M
	g = Fn1831(m, af, d+12, b)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ag == 0 {
		goto k
	}
	if g != 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai == 0 {
		an = c
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	a4 = Fn4454(m, a3, 16958333, d)
	a = m.M
	n = a2
c:
	m.G0 = d + 16
	return n
G:
	if r == 19573120 {
		goto m
	}
	aq = 19573120
	w = *(*int32)(unsafe.Add(a, uint32(r+172)))
	if w != 0 {
		goto I
	}
	x = r
J:
	if x != aq {
		goto K
	}
	A = 1
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A != 0 {
		goto L
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if a6&8 == 0 {
		goto M
	}
L:
	if s == 19573120 {
		goto m
	}
	aw = 19573120
	B = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if B != 0 {
		goto N
	}
	C = s
O:
	if C != aw {
		goto P
	}
	F = 1
o:
	if F == 0 {
		goto Q
	}
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	t = a8
R:
	G = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aC = 0
	a9 = m.G0
	f = a9 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aC
	j = Fn1831(m, t, f+12, b)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aD == aC {
		k = j
		goto b
	}
	if j == 0 {
		goto g
	}
	if aD == t+G {
		k = j
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto g
	}
	Fn2323(m, j)
	a = m.M
g:
	aG = 200
	if G < aG {
		goto S
	}
	aH = aG
T:
	o = Fn770(m, t, aH)
	a = m.M
	if o != 0 {
		goto U
	}
	k = 0
b:
	m.G0 = f + 16
	return k
k:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		n = g
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		n = g
		goto c
	}
	Fn2323(m, c)
	a = m.M
	n = g
	goto c
l:
	Fn2323(m, an)
	a = m.M
	goto d
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ag == af+a1 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto p
	}
	Fn2323(m, c)
	a = m.M
p:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto d
	}
	an = g
	goto l
M:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bd, 16892007)
	a = m.M
	p = bc
	goto a
Q:
	t = l1 + 16
	goto R
h:
	A = z
	goto n
I:
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if at < 1 {
		z = as
		goto h
	}
	y = w + 16
	au = at
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a5 == aq {
		goto W
	}
	av = au + -1
	if av == 0 {
		z = as
		goto h
	}
	y = y + 4
	au = av
	goto V
X:
	z = 0
	goto h
K:
	ar = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if ar != 0 {
		x = ar
		goto J
	}
	goto X
W:
	A = 1
	goto n
i:
	F = E
	goto o
N:
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if az < 1 {
		E = ay
		goto i
	}
	D = B + 16
	aA = az
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a7 == aw {
		goto Z
	}
	aB = aA + -1
	if aB == 0 {
		E = ay
		goto i
	}
	D = D + 4
	aA = aB
	goto Y
aa:
	E = 0
	goto i
P:
	ax = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if ax != 0 {
		C = ax
		goto O
	}
	goto aa
Z:
	F = 1
	goto o
U:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	H = 0
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	bb = Fn4454(m, ba, 16958333, f)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		k = H
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		k = H
		goto b
	}
	Fn2323(m, o)
	a = m.M
	k = H
	goto b
S:
	aH = G
	goto T
}
func Fn1961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, d, f, g, l, D, E, n, o, p, q, r, F, G, h, b int32
	var s, H, c, t, u, i, v, w, I, J, K, j, x, y, z, L int32
	var A, B, N, C, O, k int32
	_ = E
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 19646544 {
		goto e
	}
	g = 60
f:
	l = Fn2579(m, g+28)
	a = m.M
	if l != 0 {
		h = g
		b = l
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = Fn1228(m, D)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if o != 0 {
		goto c
	}
	Fn2323(m, l1)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < p {
		k = -1
		goto a
	}
	q = -1
	r = p + q
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	if r != 0 {
		k = q
		goto a
	}
	Fn2323(m, l3)
	a = m.M
	return -1
a:
	return k
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(base.B2i32(e == 19646544))
	H = 771
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(H)
	c = b + 20
	*(*int64)(unsafe.Add(a, uint32(c))) = -1
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 21474836480
	if h == s {
		goto g
	}
	base.MemoryFill(m, b+28, int32(0), h)
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if t != 0 {
		goto h
	}
	w = l2 & 7
i:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c+w))) = uint8(I)
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	j = int32(int64(c) + int64(int32(1)<<(uint(K)%32)))
	if e != 19646544 {
		goto j
	}
	x = l1
	y = 4
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	z = l0 + 8
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = L + A
	*(*int32)(unsafe.Add(a, uint32(j+y))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = b
	B = b + 16
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = N + A
	C = b + 12
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = O + -1
	k = 0
	goto a
l:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = G + -1
	h = 40
	b = f
	goto b
e:
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if f != 0 {
		goto l
	}
	g = 40
	goto f
m:
	if 15 < uint32(v) {
		goto n
	}
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(c+i<<1))) = uint16(J)
	goto d
h:
	Fn1942(m, t, 0, l0, l1, l3)
	a = m.M
	u = 7
	i = l2 & u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if uint32(u) < uint32(v) {
		goto m
	}
	w = i
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(c+i<<2))) = 0
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = l1
	x = l2
	y = 8
	goto k
}
func Fn2137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, X, p, k, q, r, d, i, f, s, g, t, Y, u, Z int32
	var v, w, aa, j, x, ab, y, ac, z, ad, ae, l, A, B, af, C int32
	var ag, D, ah, E, ai, e, b, c, F, G, H, I, J, K, L, N int32
	var O, aj, P, ak, Q, R, S, T, n, al, U, am, V, W int32
	h = Fn591(m, l1)
	a = m.M
	if h == 0 {
		return -1
	}
	o = 0
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	p = X + 88
	k = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if k == o {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	if r != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
b:
	d = 0
i:
	i = Fn592(m, h)
	a = m.M
	if i == 0 {
		R = d
		goto j
	}
	f = Fn591(m, i)
	a = m.M
	if f != 0 {
		goto k
	}
	s = 0
	e = d
	b = s
	c = s
a:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	if f == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	if c == 0 {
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
	Fn2323(m, c)
	a = m.M
d:
	if b == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	O = 0
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if P == O {
		Q = O
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = ak
l:
	if Q == 0 {
		d = e
		goto i
	}
	R = e
j:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	if 0 <= R {
		goto m
	}
	return -1
k:
	g = Fn592(m, f)
	a = m.M
	if g != 0 {
		goto n
	}
	t = 0
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if u == t {
		v = t
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = Z
o:
	if v == 0 {
		goto p
	}
	e = d
	b = 0
	c = 0
	goto a
n:
	j = Fn592(m, f)
	a = m.M
	if j != 0 {
		goto q
	}
	x = 0
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if y == x {
		z = x
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = ac
r:
	if z == 0 {
		goto s
	}
	e = d
	b = 0
	c = g
	goto a
p:
	w = 0
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aa, 16872613)
	a = m.M
	e = d
	b = w
	c = w
	goto a
q:
	l = Fn592(m, f)
	a = m.M
	if l == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		goto h
	}
	Fn2323(m, l)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, af, 17018836)
	a = m.M
	e = d
	b = j
	c = g
	goto a
s:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ae, 16872647)
	a = m.M
	e = d
	b = ad
	c = g
	goto a
t:
	C = 0
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if D == C {
		E = C
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = ah
u:
	if E != 0 {
		e = d
		b = j
		c = g
		goto a
	}
	ai = Fn512(m, l0, g, j)
	a = m.M
	e = ai
	b = j
	c = g
	goto a
m:
	n = 0
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if U == n {
		V = n
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = am
v:
	if V != 0 {
		goto w
	}
	W = n
x:
	return W
w:
	W = -1
	goto x
}
func Fn2176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bI, H, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, aN int32
	var n, bW, I, J, bX, bY, o, bZ, aO, K, aP, f, b0, aQ, ao, ap int32
	var aR, p, b1, L, N, b2, b3, q, b4, aS, O, aq, aT, aU, ar, P int32
	var as, r, b5, Q, R, b6, b7, s, b8, aV, S, aW, aX, at, au, t int32
	var c, b9, T, U, ca, cb, u, cc, aY, V, aZ, a0, g, cd, a1, a2 int32
	var av, aw, a3, v, w, ce, W, X, cf, cg, x, ch, a4, Y, a5, h int32
	var ci, a6, ax, ay, a7, y, cj, Z, az, ck, cl, aa, cm, a8, z, a9 int32
	var aA, cn, aB, aC, ba, ab, bb, co, ac, aD, cp, cq, ad, cr, bc, A int32
	var bd, cs, ct, ae, aE, cu, cv, af, cw, be, i, bf, cx, cy, cz, cA int32
	var B, cB, ag, ah, cC, cD, C, cE, bg, ai, bh, j, cF, bi, aF, aG int32
	var bj, D, cG, aj, aH, cH, cI, ak, cJ, bk, E, bl, cK, al, aI, cL int32
	var cM, am, cN, bm, k, bn, bo, cO, d, bp, cP, bq, an, br, aJ, cQ int32
	var cR, cS, b int32
	var e, bs, bt, aK, bu, l, aL, bv, bw int64
	var cT, bx, by, bz, bA, bB, aM, cU, cV, bC, bD, bE, bF, bG, bH float64
	var cW, F, G float32
	_, _, _, _, _, _, _, _, _, _, _ = bZ, b0, b4, b8, cc, cd, ch, ci, cE, cF, cS
	bI = m.G0
	H = bI - 16
	m.G0 = H
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if bJ&1 != 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+8))))
	if bL&1 == 0 {
		goto q
	}
p:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bN, 16795957)
	a = m.M
	b = bM
a:
	m.G0 = H + 16
	return b
q:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch bO + -63 {
	case 0:
		goto r
	default:
	case 3:
		goto s
	case 9:
		goto t
	case 10, 13:
		goto u
	case 15:
		goto v
	case 17:
		goto w
	case 18:
		goto x
	case 27:
		goto y
	case 35:
		goto z
	case 36:
		goto A
	case 37:
		goto B
	case 38:
		goto C
	case 39:
		goto D
	case 41:
		goto E
	case 42, 45:
		goto F
	case 47:
		goto G
	case 50:
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(H))) = l2
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[27]))
	cS = Fn4454(m, cR, 16925106, H)
	a = m.M
	b = cQ
	goto a
A:
	bo = 1
	if l1 == 0 {
		goto J
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	aJ = cO*24 + 19690980
h:
	b = aJ
	goto a
K:
	F = *(*float32)(unsafe.Add(a, uint32(l1)))
	if base.F32_ne(F, F) != 0 {
		goto L
	}
	bE = base.F64_promote_f32(F)
M:
	G = *(*float32)(unsafe.Add(a, uint32(l1+4)))
	if base.F32_ne(G, G) != 0 {
		goto N
	}
	bH = base.F64_promote_f32(G)
O:
	cK = 0
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[31])))
	if aI == cK {
		goto P
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[31]))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[32]))) = cM + -1
	k = aI
i:
	Fn2386(m, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k+16))) = bH
	*(*float64)(unsafe.Add(a, uint32(k+8))) = bE
	bn = k
Q:
	b = bn
	goto a
D:
	cW = *(*float32)(unsafe.Add(a, uint32(l1)))
	cG = 0
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	aH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[33])))
	if aH == cG {
		goto R
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[33]))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34]))) = cI + -1
	E = aH
j:
	Fn2386(m, E)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(E+8))) = base.F64_promote_f32(cW)
	bl = E
S:
	b = bl
	goto a
t:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if 1024 < uint32(B) {
		goto T
	}
	D = B<<4 + 19674560
b:
	b = D
	goto a
z:
	cz = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	cA = Fn1784(m, cz)
	a = m.M
	b = cA
	goto a
w:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = Fn1785(m, cx)
	a = m.M
	b = cy
	goto a
y:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
	switch cs + -100 {
	case 0:
		goto U
	default:
		goto I
	case 2:
		goto K
	}
C:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1+0))))
	aB = aA<<8&768 | cn
	aC = base.I32_extend8_s(aA)
	ba = 31
	ab = int32(uint32(aA)>>2) & ba
	if ab != ba {
		goto V
	}
	if aB != 0 {
		goto W
	}
	if -1 < aC {
		goto X
	}
	bx = math.Float64frombits(uint64(0xfff0000000000000))
Y:
	aM = bx
k:
	co = 0
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[33])))
	if aD == co {
		goto Z
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[33]))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[34]))) = cq + -1
	A = aD
l:
	Fn2386(m, A)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(A+8))) = aM
	bd = A
aa:
	b = bd
	goto a
B:
	cT = *(*float64)(unsafe.Add(a, uint32(l1)))
	cj = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	az = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[33])))
	if az == cj {
		goto ab
	}
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[33]))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[34]))) = cl + -1
	z = az
m:
	Fn2386(m, z)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(z+8))) = cT
	a9 = z
ac:
	b = a9
	goto a
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1024 < uint32(w) {
		goto ad
	}
	y = w<<4 + 19674560
c:
	b = y
	goto a
G:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1029 < uint32(c+5) {
		goto ae
	}
	v = c<<4 + 19674560
d:
	b = v
	goto a
x:
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 1024 < uint64(l) {
		goto af
	}
	t = base.I32_wrap_i64(l)<<4 + 19674560
e:
	b = t
	goto a
H:
	e = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 1029 < uint64(e+5) {
		goto ag
	}
	r = base.I32_wrap_i64(e)<<4 + 19674560
f:
	b = r
	goto a
u:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1024 < uint32(n) {
		goto ah
	}
	p = n<<4 + 19674560
g:
	b = p
	goto a
r:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bV != 0 {
		goto ai
	}
	aN = 19571624
aj:
	b = aN
	goto a
F:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = Fn1784(m, bT)
	a = m.M
	b = bU
	goto a
E:
	bR = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	bS = Fn1784(m, bR)
	a = m.M
	b = bS
	goto a
s:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bQ = Fn1784(m, bP)
	a = m.M
	b = bQ
	goto a
ai:
	aN = 19571608
	goto aj
ah:
	if 1073741823 < uint32(n) {
		goto ak
	}
	bW = 0
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[29])))
	if J == bW {
		goto al
	}
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[29]))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[30]))) = bY + -1
	Fn2386(m, J)
	a = m.M
	K = J
am:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = n
	aP = 8
	*(*int32)(unsafe.Add(a, uint32(K+aP))) = aP
	p = K
	goto g
ak:
	f = Fn2589(m, 20)
	a = m.M
	if f != 0 {
		goto an
	}
	b0 = Fn4493(m)
	a = m.M
	p = 0
	goto g
al:
	o = Fn2589(m, 16)
	a = m.M
	if o == 0 {
		bZ = Fn4493(m)
		a = m.M
		p = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19610276
	aO = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aO + 1
ao:
	Fn2386(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	K = o
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	aQ = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < aQ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aQ + 1
ap:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 16
	ao = n
	ap = f + 12
aq:
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao & 1073741823
	aR = int32(uint32(ao) >> 30)
	if aR != 0 {
		ao = aR
		ap = ap + 4
		goto aq
	}
	p = f
	goto g
ag:
	if 2147483646 < uint64(e+1073741823) {
		goto ar
	}
	b1 = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[29])))
	if N == b1 {
		goto as
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[29]))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30]))) = b3 + -1
	Fn2386(m, N)
	a = m.M
	O = N
at:
	aq = base.I32_wrap_i64(e)
	aT = aq >> 31
	*(*int32)(unsafe.Add(a, uint32(O+12))) = aq ^ aT - aT
	aU = 8
	*(*int32)(unsafe.Add(a, uint32(O+aU))) = int32(uint32(aq)>>30)&2 | aU
	r = O
	goto f
ar:
	bs = e >> 63
	bt = e ^ bs - bs
	if uint64(bt) < 1152921504606846976 {
		goto au
	}
	ar = 3
av:
	P = Fn1781(m, ar)
	a = m.M
	if P != 0 {
		goto aw
	}
	r = 0
	goto f
as:
	q = Fn2589(m, 16)
	a = m.M
	if q == 0 {
		b4 = Fn4493(m)
		a = m.M
		r = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19610276
	aS = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aS + 1
ax:
	Fn2386(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 1
	O = q
	goto at
aw:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = ar<<3 | base.I32_wrap_i64(int64(uint64(e)>>62))&2
	as = P + 12
	aK = bt
ay:
	*(*int32)(unsafe.Add(a, uint32(as))) = base.I32_wrap_i64(aK) & 1073741823
	bu = int64(uint64(aK) >> 30)
	if bu != 0 {
		as = as + 4
		aK = bu
		goto ay
	}
	r = P
	goto f
au:
	ar = 2
	goto av
af:
	if 1073741823 < uint64(l) {
		goto az
	}
	b5 = 0
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[29])))
	if R == b5 {
		goto aA
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[29]))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[30]))) = b7 + -1
	Fn2386(m, R)
	a = m.M
	S = R
aB:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = base.I32_wrap_i64(l)
	aW = 8
	*(*int32)(unsafe.Add(a, uint32(S+aW))) = aW
	t = S
	goto e
az:
	if uint64(l) < 1152921504606846976 {
		goto aC
	}
	aX = 3
aD:
	at = Fn1781(m, aX)
	a = m.M
	if at != 0 {
		goto aE
	}
	t = 0
	goto e
aA:
	s = Fn2589(m, 16)
	a = m.M
	if s == 0 {
		b8 = Fn4493(m)
		a = m.M
		t = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 19610276
	aV = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < aV {
		goto aF
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aV + 1
aF:
	Fn2386(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 1
	S = s
	goto aB
aE:
	aL = l
	au = at + 12
aG:
	*(*int32)(unsafe.Add(a, uint32(au))) = base.I32_wrap_i64(aL) & 1073741823
	bv = int64(uint64(aL) >> 30)
	if bv != 0 {
		aL = bv
		au = au + 4
		goto aG
	}
	t = at
	goto e
aC:
	aX = 2
	goto aD
ae:
	if 2147483646 < uint32(c+1073741823) {
		goto aH
	}
	b9 = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[29])))
	if U == b9 {
		goto aI
	}
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[29]))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[30]))) = cb + -1
	Fn2386(m, U)
	a = m.M
	V = U
aJ:
	aZ = c >> 31
	*(*int32)(unsafe.Add(a, uint32(V+12))) = c ^ aZ - aZ
	a0 = 8
	*(*int32)(unsafe.Add(a, uint32(V+a0))) = int32(uint32(c)>>30)&2 | a0
	v = V
	goto d
aH:
	g = Fn2589(m, 20)
	a = m.M
	if g != 0 {
		goto aK
	}
	cd = Fn4493(m)
	a = m.M
	v = 0
	goto d
aI:
	u = Fn2589(m, 16)
	a = m.M
	if u == 0 {
		cc = Fn4493(m)
		a = m.M
		v = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19610276
	aY = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < aY {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aY + 1
aL:
	Fn2386(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	V = u
	goto aJ
aK:
	a1 = c >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	a2 = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < a2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = a2 + 1
aM:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(c)>>30)&2 | 16
	av = g + 12
	aw = c ^ a1 - a1
aN:
	*(*int32)(unsafe.Add(a, uint32(av))) = aw & 1073741823
	a3 = int32(uint32(aw) >> 30)
	if a3 != 0 {
		av = av + 4
		aw = a3
		goto aN
	}
	v = g
	goto d
ad:
	if 1073741823 < uint32(w) {
		goto aO
	}
	ce = 0
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[29])))
	if X == ce {
		goto aP
	}
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[29]))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[30]))) = cg + -1
	Fn2386(m, X)
	a = m.M
	Y = X
aQ:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = w
	a5 = 8
	*(*int32)(unsafe.Add(a, uint32(Y+a5))) = a5
	y = Y
	goto c
aO:
	h = Fn2589(m, 20)
	a = m.M
	if h != 0 {
		goto aR
	}
	ci = Fn4493(m)
	a = m.M
	y = 0
	goto c
aP:
	x = Fn2589(m, 16)
	a = m.M
	if x == 0 {
		ch = Fn4493(m)
		a = m.M
		y = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 19610276
	a4 = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < a4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = a4 + 1
aS:
	Fn2386(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 1
	Y = x
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	a6 = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < a6 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = a6 + 1
aT:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 16
	ax = w
	ay = h + 12
aU:
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax & 1073741823
	a7 = int32(uint32(ax) >> 30)
	if a7 != 0 {
		ax = a7
		ay = ay + 4
		goto aU
	}
	y = h
	goto c
ab:
	aa = Fn2589(m, 16)
	a = m.M
	if aa == 0 {
		cm = Fn4493(m)
		a = m.M
		a9 = cm
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = 19603868
	a8 = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < a8 {
		z = aa
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = a8 + 1
	z = aa
	goto m
V:
	by = base.F64_mul(base.F64_convert_i32_u(aB), float64(0.0009765625))
	if ab != 0 {
		goto aV
	}
	bz = by
aW:
	if ab != 0 {
		goto aX
	}
	bb = -14
aY:
	bA = Fn9437(m, bz, bb)
	a = m.M
	if aC < 0 {
		goto aZ
	}
	bB = bA
a0:
	aM = bB
	goto k
W:
	if -1 < aC {
		goto a1
	}
	bw = -4503599627370496
a2:
	aM = base.F64_reinterpret_i64(base.I64_extend_i32_u(aB)<<42 | bw)
	goto k
X:
	bx = math.Float64frombits(uint64(0x7ff0000000000000))
	goto Y
a1:
	bw = 9218868437227405312
	goto a2
aV:
	bz = base.F64_add(by, float64(1))
	goto aW
aX:
	bb = ab + -15
	goto aY
aZ:
	bB = base.F64_neg(bA)
	goto a0
Z:
	ad = Fn2589(m, 16)
	a = m.M
	if ad == 0 {
		cr = Fn4493(m)
		a = m.M
		bd = cr
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = 19603868
	bc = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < bc {
		A = ad
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = bc + 1
	A = ad
	goto l
U:
	cU = *(*float64)(unsafe.Add(a, uint32(l1)))
	cV = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	ct = 0
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[31])))
	if aE == ct {
		goto a3
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[31]))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[32]))) = cv + -1
	i = aE
n:
	Fn2386(m, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i+16))) = cV
	*(*float64)(unsafe.Add(a, uint32(i+8))) = cU
	bf = i
a4:
	b = bf
	goto a
a3:
	af = Fn2589(m, 24)
	a = m.M
	if af == 0 {
		cw = Fn4493(m)
		a = m.M
		bf = cw
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(af+4))) = 19579228
	be = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < be {
		i = af
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = be + 1
	i = af
	goto n
T:
	if 1073741823 < uint32(B) {
		goto a5
	}
	cB = 0
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[29])))
	if ah == cB {
		goto a6
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[29]))) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[30]))) = cD + -1
	Fn2386(m, ah)
	a = m.M
	ai = ah
a7:
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = B
	bh = 8
	*(*int32)(unsafe.Add(a, uint32(ai+bh))) = bh
	D = ai
	goto b
a5:
	j = Fn2589(m, 20)
	a = m.M
	if j != 0 {
		goto a8
	}
	cF = Fn4493(m)
	a = m.M
	D = 0
	goto b
a6:
	C = Fn2589(m, 16)
	a = m.M
	if C == 0 {
		cE = Fn4493(m)
		a = m.M
		D = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C+4))) = 19610276
	bg = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < bg {
		goto a9
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = bg + 1
a9:
	Fn2386(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+8))) = 1
	ai = C
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19610276
	bi = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < bi {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = bi + 1
ba:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 16
	aF = B
	aG = j + 12
bb:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF & 1073741823
	bj = int32(uint32(aF) >> 30)
	if bj != 0 {
		aF = bj
		aG = aG + 4
		goto bb
	}
	D = j
	goto b
R:
	ak = Fn2589(m, 16)
	a = m.M
	if ak == 0 {
		cJ = Fn4493(m)
		a = m.M
		bl = cJ
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ak+4))) = 19603868
	bk = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < bk {
		E = ak
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = bk + 1
	E = ak
	goto j
L:
	bC = base.F64_promote_f32(F)
	if base.I32_reinterpret_f32(F)&4194304 != 0 {
		goto bc
	}
	bD = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bC) & -2251799813685249)
bd:
	bE = bD
	goto M
bc:
	bD = bC
	goto bd
N:
	bF = base.F64_promote_f32(G)
	if base.I32_reinterpret_f32(G)&4194304 != 0 {
		goto be
	}
	bG = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bF) & -2251799813685249)
bf:
	bH = bG
	goto O
be:
	bG = bF
	goto bf
P:
	am = Fn2589(m, 24)
	a = m.M
	if am == 0 {
		cN = Fn4493(m)
		a = m.M
		bn = cN
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(am+4))) = 19579228
	bm = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < bm {
		k = am
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = bm + 1
	k = am
	goto i
J:
	d = Fn2589(m, 18)
	a = m.M
	if d == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19575216
	bp = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < bp {
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = bp + 1
bh:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bo
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(d+17))) = uint8(cP)
	an = d
bi:
	if l1 == 0 {
		br = an
		goto o
	}
	base.MemoryCopy(m, an+16, l1, bo)
	aJ = an
	goto h
o:
	aJ = br
	goto h
bg:
	bq = Fn4493(m)
	a = m.M
	if bq != 0 {
		an = bq
		goto bi
	}
	br = 0
	goto o
}
func Fn2188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var D, aC, r, s, d, t, e, f, g, h, u, v, i, E, F, aD int32
	var G, H, aE, aF, I, J, aG, w, x, K, L, aH, aI, N, O, aJ int32
	var j, k, P, Q, aK, R, S, aL, T, U, aM, aN, V, W, aO, l int32
	var y, X, Y, aP, Z, aa, aQ, aR, ab, ac, aS, ad, aT, z, n, ae int32
	var af, aU, ag, ah, aV, aW, ai, aj, aX, A, B, ak, al, aY, aZ, am int32
	var an, a0, o, p, ao, ap, a1, aq, ar, a2, as, at, a3, a4, au, av int32
	var a5, q, C, aw, ax, a6, ay, az, a7, a8, aA, aB, a9, c, b int32
	D = 1
	if l2 == D {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aC < 1 {
		b = D
		goto a
	}
	r = l7 + 4
	if l7 != 0 {
		goto d
	}
	s = 0
e:
	d = 4
	t = l5 + d
	e = l6 + d
	f = l4 + d
	g = l3 + d
	h = l2 + -1
	if l5 != 0 {
		goto f
	}
	if l5 != 0 {
		goto g
	}
	u = 0
h:
	if l7 == 0 {
		goto i
	}
	v = l0
	i = l1
	E = 0
j:
	F = *(*int32)(unsafe.Add(a, uint32(l7)))
	if F < 0 {
		G = i
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	G = aD + F
k:
	H = Fn2188(m, v, G, h, g, f, u, e, r, l8, l9, l10)
	a = m.M
	if H < 1 {
		b = H
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l6)))
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	I = 1
	J = E + I
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J < aG {
		v = v + aF
		i = i + aE
		E = J
		goto j
	}
	b = I
a:
	return b
c:
	ad = 1
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aT < ad {
		c = ad
		goto b
	}
	if l5 != 0 {
		goto l
	}
	if l7 == 0 {
		goto m
	}
	z = l0
	n = l1
	ae = 0
n:
	af = *(*int32)(unsafe.Add(a, uint32(l7)))
	if af < 0 {
		ag = n
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	ag = aU + af
o:
	ah = Fn2186(m, z, ag, l8, l9, l10)
	a = m.M
	if ah < 1 {
		c = ah
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l6)))
	aW = *(*int32)(unsafe.Add(a, uint32(l4)))
	ai = 1
	aj = ae + ai
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aj < aX {
		z = z + aW
		n = n + aV
		ae = aj
		goto n
	}
	c = ai
b:
	b = c
	goto a
d:
	s = r
	goto e
f:
	if l7 == 0 {
		goto p
	}
	j = l0
	k = l1
	P = 0
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l5)))
	if Q < 0 {
		R = j
		goto r
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	R = aK + Q
r:
	S = *(*int32)(unsafe.Add(a, uint32(l7)))
	if S < 0 {
		T = k
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	T = aL + S
s:
	U = Fn2188(m, R, T, h, g, f, t, e, r, l8, l9, l10)
	a = m.M
	if U < 1 {
		b = U
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l6)))
	aN = *(*int32)(unsafe.Add(a, uint32(l4)))
	V = 1
	W = P + V
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if W < aO {
		j = j + aN
		k = k + aM
		P = W
		goto q
	}
	b = V
	goto a
g:
	u = t
	goto h
i:
	w = l0
	x = l1
	K = 0
t:
	L = Fn2188(m, w, x, h, g, f, u, e, s, l8, l9, l10)
	a = m.M
	if L < 1 {
		b = L
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l6)))
	aI = *(*int32)(unsafe.Add(a, uint32(l4)))
	N = 1
	O = K + N
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if O < aJ {
		w = w + aI
		x = x + aH
		K = O
		goto t
	}
	b = N
	goto a
p:
	l = l0
	y = l1
	X = 0
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l5)))
	if Y < 0 {
		Z = l
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = aP + Y
v:
	aa = Fn2188(m, Z, y, h, g, f, t, e, s, l8, l9, l10)
	a = m.M
	if aa < 1 {
		b = aa
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	aR = *(*int32)(unsafe.Add(a, uint32(l4)))
	ab = 1
	ac = X + ab
	aS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ac < aS {
		l = l + aR
		y = y + aQ
		X = ac
		goto u
	}
	b = ab
	goto a
l:
	if l7 == 0 {
		goto w
	}
	o = l0
	p = l1
	ao = 0
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ap < 0 {
		aq = o
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = a1 + ap
y:
	ar = *(*int32)(unsafe.Add(a, uint32(l7)))
	if ar < 0 {
		as = p
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	as = a2 + ar
z:
	at = Fn2186(m, aq, as, l8, l9, l10)
	a = m.M
	if at < 1 {
		c = at
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	au = 1
	av = ao + au
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if av < a5 {
		o = o + a4
		p = p + a3
		ao = av
		goto x
	}
	c = au
	goto b
m:
	A = l0
	B = l1
	ak = 0
A:
	al = Fn2186(m, A, B, l8, l9, l10)
	a = m.M
	if al < 1 {
		c = al
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l6)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	am = 1
	an = ak + am
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if an < a0 {
		A = A + aZ
		B = B + aY
		ak = an
		goto A
	}
	c = am
	goto b
w:
	q = l0
	C = l1
	aw = 0
B:
	ax = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ax < 0 {
		ay = q
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = a6 + ax
C:
	az = Fn2186(m, ay, C, l8, l9, l10)
	a = m.M
	if az < 1 {
		c = az
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	aA = 1
	aB = aw + aA
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aB < a9 {
		q = q + a8
		C = C + a7
		aw = aB
		goto B
	}
	c = aA
	goto b
}
func Fn2220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, aN, e, B, aO, R, S, r, T, U, V, W, aP, X, Y, aQ int32
	var Z, aa, aR, ab, aS, aT, C, ac, s, ad, ae, af, ag, aU, ah, ai int32
	var aV, aj, ak, aW, al, aX, aY, D, aZ, i, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, j, a8, t, E, am, an, F, ao, ap, aq, G, H, b, a9 int32
	var f, ba, bb, bc, bd, be, I, bf, k, ar, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, J, bp, as, K, bq, br, bs, bt, bu, L, at, au, bv int32
	var u, bw, bx, by, c, av, aw, bz, v, w, bA, bB, l, bC, ax, x int32
	var ay, az, g, bD, aA, aB, N, O, aC, n, aD, aE, aF, bE, y, z int32
	var bF, bG, o, bH, aG, A, aH, aI, h, bI, aJ, aK, P, Q, aL, p int32
	var aM, bJ, bK, bL, d int32
	_, _, _, _, _, _ = bl, br, bC, bD, bH, bI
	q = 0
	aN = m.G0
	e = aN - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	B = 2147483647
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	if uint32(l2+-1) < 3 {
		goto t
	}
	aO = Fn4626(m, 16781838, l2, 1, 3)
	a = m.M
	if aO == 0 {
		d = q
		goto a
	}
t:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		i = B
		goto f
	}
	S = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	T = e + 12
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, uint32(r+S)))
	if V != 19610276 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if 15 < uint32(W) {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r+12)))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aP * (X - W&3)
	C = X
h:
	if C == 0 {
		d = q
		goto a
	}
	if l2 == 2 {
		i = B
		goto f
	}
	ac = 8
	s = *(*int32)(unsafe.Add(a, uint32(l1+ac)))
	ad = e + ac
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	af = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if af != 19610276 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if 15 < uint32(ag) {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s+12)))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aU * (ah - ag&3)
	D = ah
j:
	if D == 0 {
		d = q
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = aZ
f:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if a0&1 != 0 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+8))))
	if a2&1 == 0 {
		goto v
	}
u:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, a4, 16795957)
	a = m.M
	d = a3
a:
	m.G0 = e + 16
	return d
g:
	Y = *(*int32)(unsafe.Add(a, uint32(V+48)))
	if Y == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Y+132)))
	if aQ == 0 {
		goto k
	}
	Z = Fn507(m, r, 0)
	a = m.M
	if Z != -1 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if aa == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if aR != 0 {
		ab = 0
		goto w
	}
l:
	*(*int32)(unsafe.Add(a, uint32(T))) = Z
	ab = 1
w:
	C = ab
	goto h
k:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4466(m, U, aT, 16920040)
	a = m.M
	C = aS
	goto h
i:
	ai = *(*int32)(unsafe.Add(a, uint32(af+48)))
	if ai == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ai+132)))
	if aV == 0 {
		goto m
	}
	aj = Fn507(m, s, 0)
	a = m.M
	if aj != -1 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if ak == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if aW != 0 {
		al = 0
		goto x
	}
n:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aj
	al = 1
x:
	D = al
	goto j
m:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4466(m, ae, aY, 16920040)
	a = m.M
	D = aX
	goto j
v:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	switch a5 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, bL, 16925576)
	a = m.M
	d = bK
	goto a
z:
	j = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	t = *(*int32)(unsafe.Add(a, uint32(a8)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = t + E
	if j < am {
		goto A
	}
	an = j
B:
	if E < 0 {
		goto C
	}
	F = E
D:
	ao = t + i
	ap = 0
	if ap < ao {
		goto E
	}
	aq = ap
F:
	if i < 0 {
		goto G
	}
	G = i
H:
	if G < t {
		goto I
	}
	H = t
J:
	if H <= F {
		goto o
	}
	b = F
K:
	a9 = m.G0
	f = a9 - 32
	m.G0 = f
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if ba&1 != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+8))))
	if bc&1 == 0 {
		goto M
	}
L:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, be, 16795957)
	a = m.M
	c = bd
b:
	m.G0 = f + 32
	if c == 0 {
		d = j
		goto a
	}
	if c != R {
		goto N
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto p
	}
	Fn2323(m, c)
	a = m.M
p:
	if 1029 < uint32(b+5) {
		goto O
	}
	n = b<<4 + 19674560
c:
	d = n
	goto a
y:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a7, 16779008)
	a = m.M
	d = a6
	goto a
o:
	bJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bJ, 16920348)
	a = m.M
	d = j
	goto a
A:
	an = am
	goto B
C:
	F = an
	goto D
E:
	aq = ao
	goto F
G:
	G = aq
	goto H
I:
	H = G
	goto J
M:
	I = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	k = I + base.B2i32(bf == 64)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ar == 0 {
		goto e
	}
	if ar != 90 {
		goto P
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if bg == 0 {
		goto q
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if bh != 0 {
		goto e
	}
q:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	switch bm {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, by, 16925710)
	a = m.M
	c = bx
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[27]))
	bl = Fn4454(m, bk, 16834027, f+16)
	a = m.M
	c = bj
	goto b
P:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if bi == 0 {
		goto q
	}
	goto e
R:
	J = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	as = *(*int32)(unsafe.Add(a, uint32(bp)))
	K = b>>31&as + b
	if K < J {
		goto S
	}
	if K < as {
		goto T
	}
S:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	bq = *(*int32)(unsafe.Add(a, _consts[37]))
	br = Fn4454(m, bq, 16933664, f)
	a = m.M
	c = J
	goto b
Q:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bo, 16779039)
	a = m.M
	c = bn
	goto b
T:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	L = bs + bu*K
	at = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if at == 0 {
		u = L
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au < 0 {
		u = L
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	u = bv + au
r:
	if u == 0 {
		c = J
		goto b
	}
	bw = Fn2176(m, l0, u, k)
	a = m.M
	c = bw
	goto b
N:
	aD = Fn2344(m, c, R, 2)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto s
	}
	Fn2323(m, c)
	a = m.M
s:
	if aD < 1 {
		goto U
	}
	if 1029 < uint32(b+5) {
		goto V
	}
	p = b<<4 + 19674560
d:
	d = p
	goto a
O:
	if 2147483646 < uint32(b+1073741823) {
		goto W
	}
	bz = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	if w == bz {
		goto X
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29]))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30]))) = bB + -1
	Fn2386(m, w)
	a = m.M
	x = w
Y:
	ay = b >> 31
	*(*int32)(unsafe.Add(a, uint32(x+12))) = b ^ ay - ay
	az = 8
	*(*int32)(unsafe.Add(a, uint32(x+az))) = int32(uint32(b)>>30)&2 | az
	n = x
	goto c
W:
	g = Fn2589(m, 20)
	a = m.M
	if g != 0 {
		goto Z
	}
	bD = Fn4493(m)
	a = m.M
	n = 0
	goto c
X:
	l = Fn2589(m, 16)
	a = m.M
	if l == 0 {
		bC = Fn4493(m)
		a = m.M
		n = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19610276
	ax = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < ax {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = ax + 1
aa:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	x = l
	goto Y
Z:
	aA = b >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	aB = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < aB {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aB + 1
ab:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(b)>>30)&2 | 16
	N = g + 12
	O = b ^ aA - aA
ac:
	*(*int32)(unsafe.Add(a, uint32(N))) = O & 1073741823
	aC = int32(uint32(O) >> 30)
	if aC != 0 {
		N = N + 4
		O = aC
		goto ac
	}
	n = g
	goto c
U:
	if aD != 0 {
		d = j
		goto a
	}
	aM = b + 1
	if H != aM {
		b = aM
		goto K
	}
	goto o
V:
	if 2147483646 < uint32(b+1073741823) {
		goto ad
	}
	bE = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	if z == bE {
		goto ae
	}
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29]))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30]))) = bG + -1
	Fn2386(m, z)
	a = m.M
	A = z
af:
	aH = b >> 31
	*(*int32)(unsafe.Add(a, uint32(A+12))) = b ^ aH - aH
	aI = 8
	*(*int32)(unsafe.Add(a, uint32(A+aI))) = int32(uint32(b)>>30)&2 | aI
	p = A
	goto d
ad:
	h = Fn2589(m, 20)
	a = m.M
	if h != 0 {
		goto ag
	}
	bI = Fn4493(m)
	a = m.M
	p = 0
	goto d
ae:
	o = Fn2589(m, 16)
	a = m.M
	if o == 0 {
		bH = Fn4493(m)
		a = m.M
		p = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19610276
	aG = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aG + 1
ah:
	Fn2386(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	A = o
	goto af
ag:
	aJ = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	aK = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = aK + 1
ai:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = int32(uint32(b)>>30)&2 | 16
	P = h + 12
	Q = b ^ aJ - aJ
aj:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q & 1073741823
	aL = int32(uint32(Q) >> 30)
	if aL != 0 {
		P = P + 4
		Q = aL
		goto aj
	}
	p = h
	goto d
}
func Fn2471(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, Y, Z, aa, ab, ac, ad, j, ae, af, g, ag, t, u, v int32
	var ah, ai, aj, ak, w, d, al, am, an, x, ao, y, z, e, k, ap int32
	var l, A, B, n, f, o, C, D, p, E, F, G, H, q, I, c int32
	var J, K, h, aq, L, N, r, O, ar int32
	var P, Q, R, as, at, au, av, aw, S, T, s, U, V, W, i int64
	_, _, _, _ = Z, aj, al, ao
	X = m.G0
	b = X - 16
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, _consts[38]))
	if Y != 0 {
		goto d
	}
	Fn2428(m, 19626700)
	a = m.M
d:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[39]))
	ab = *(*int32)(unsafe.Add(a, _consts[40]))
	if ab != 0 {
		goto e
	}
	Fn2428(m, 19626880)
	a = m.M
e:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[41]))
	j = ad * aa
	if j < ac {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if j == 0 {
		goto f
	}
	if (ae^-1)&1 == 0 {
		goto g
	}
f:
	Fn2473(m, l0, l1, l2)
	a = m.M
a:
	m.G0 = b + 16
	return
g:
	af = m.G0
	g = af - 16
	m.G0 = g
	ag = *(*int32)(unsafe.Add(a, _consts[43]))
	t = Fn9195(m, ag, 1, g+8)
	a = m.M
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = t
	v = -1
i:
	m.G0 = g + 16
	if v != 0 {
		goto j
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = base.I32_div_s(ah, int32(1000000))
	S = at*1000 + base.I64_extend_i32_s(ai)
k:
	x = l0 + 80
	T = S + base.I64_extend_i32_u(j)
	s = *(*int64)(unsafe.Add(a, uint32(x)))
	if s == 0 {
		goto l
	}
	U = s
m:
	*(*int64)(unsafe.Add(a, uint32(x))) = U
	if s != 0 {
		goto n
	}
	ao = 0
	V = *(*int64)(unsafe.Add(a, _consts[47]))
	if V == 0 {
		goto o
	}
	W = V
p:
	*(*int64)(unsafe.Add(a, _consts[47])) = W
n:
	y = int32(uint32(l1) >> 5)
	z = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	e = l1 & 31
	if 32 < uint32(e+l2) {
		goto q
	}
	if uint32(l2) <= 31 {
		goto r
	}
	r = -1
b:
	O = z + y<<2
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ar | r
	goto a
j:
	aj = 0
	ak = m.G0
	w = 16
	d = ak - w
	m.G0 = d
	al = Fn9177(m, 19551284, d)
	a = m.M
	au = *(*int64)(unsafe.Add(a, _consts[45]))
	av = *(*int64)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, _consts[46]))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + w
	aw = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(av-au), float64(1e+09)), base.F64_convert_i32_s(am)), base.F64_convert_i32_s(an))), int64(1000000))
	S = aw
	goto k
h:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	P = *(*int64)(unsafe.Add(a, uint32(g)+8))
	Q = 1000000000
	R = base.I64_div_u_s(P, Q)
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	as = P - R*Q
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(as)
	v = u
	goto i
l:
	U = T
	goto m
o:
	W = T
	goto p
s:
	N = -1
	r = int32(int64(N<<(uint(l2)%32))^int64(N)) << (uint(e) % 32)
	goto b
q:
	k = z + y<<2
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	l = -1
	A = 32 - e
	if e != 0 {
		goto t
	}
	B = l
u:
	*(*int32)(unsafe.Add(a, uint32(k))) = ap | B
	n = k + 4
	f = l2 - A
	o = int32(uint32(f) >> 5)
	if o == 0 {
		h = n
		goto c
	}
	C = o & 7
	if C == 0 {
		H = o
		q = n
		goto v
	}
	D = C
	p = n
w:
	E = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	F = p + 4
	G = D + E
	if G != 0 {
		D = G
		p = F
		goto w
	}
	H = int32(uint32(f)>>5) & 134217720
	q = F
v:
	if uint32(f) < 256 {
		h = q
		goto c
	}
	I = H
	c = q
x:
	i = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	*(*int64)(unsafe.Add(a, uint32(c+8))) = i
	*(*int64)(unsafe.Add(a, uint32(c+16))) = i
	*(*int64)(unsafe.Add(a, uint32(c+24))) = i
	J = c + 32
	K = I + -8
	if K != 0 {
		I = K
		c = J
		goto x
	}
	h = J
c:
	if f&31 == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	L = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq | int32(int64(L<<(uint(f)%32))^int64(L))
	goto a
r:
	if l2 != 0 {
		goto s
	}
	r = 0
	goto b
t:
	B = int32(int64(l<<(uint(A)%32))^int64(l)) << (uint(e) % 32)
	goto u
}
func Fn2506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, b, aj, L, i, q, ak, al, r, N, s, t, am, O, an, P int32
	var e, u, v, c, j, ao, ap, aq, ar, Q, f, R, g, k, S, T int32
	var w, U, V, x, W, y, z, A, X, B, as, Y, l, C, at, au int32
	var D, Z, E, F, av, aa, aw, ab, h, G, n, o, ax, ac, ad, ae int32
	var af, H, I, J, K, ag, ah, p, ay, d int32
	ai = m.G0
	b = ai - 80
	m.G0 = b
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if (aj^-1)&1 == 0 {
		goto g
	}
	d = -1
a:
	m.G0 = b + 80
	return d
g:
	Fn9261(m)
	a = m.M
	L = Fn9533(m, l0, 61)
	a = m.M
	if L != l0 {
		goto h
	}
	u = 0
i:
	if u != 0 {
		n = u
		goto j
	}
	v = 0
	if l0 == v {
		B = v
		goto f
	}
	c = 3
k:
	j = l0 + c
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j+-3))))
	if ao == 0 {
		goto l
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j+-2))))
	if ap == 0 {
		goto m
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j+-1))))
	if aq == 0 {
		goto n
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ar == 0 {
		f = c
		goto b
	}
	Q = c + 4
	if Q != 67 {
		c = Q
		goto k
	}
	g = 64
o:
	if g == 1 {
		z = 0
		goto p
	}
	k = 0
q:
	S = b + k
	T = l0 + k
	w = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32((w+-97)&255) < 26 {
		goto r
	}
	U = w
s:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(U)
	V = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(T+V))))
	if uint32((x+-97)&255) < 26 {
		goto t
	}
	W = x
u:
	*(*uint8)(unsafe.Add(a, uint32(S+V))) = uint8(W)
	y = k + 2
	if g&-2 != y {
		k = y
		goto q
	}
	if g&1 == 0 {
		goto v
	}
	z = y
p:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+z))))
	if uint32((A+-97)&255) < 26 {
		goto w
	}
	X = A
x:
	*(*uint8)(unsafe.Add(a, uint32(b+z))) = uint8(X)
v:
	B = g
f:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(b+B))) = uint8(as)
	Fn9261(m)
	a = m.M
	Y = Fn9533(m, b, 61)
	a = m.M
	if Y != b {
		goto y
	}
	G = 0
z:
	if G == 0 {
		d = v
		goto a
	}
	n = G
j:
	if l2 != 0 {
		goto A
	}
	d = 0
	goto a
h:
	i = 0
	q = L - l0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+q))))
	if ak != 0 {
		e = i
		goto c
	}
	al = 0
	r = *(*int32)(unsafe.Add(a, _consts[48]))
	if r == al {
		e = i
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if N == 0 {
		e = i
		goto c
	}
	s = N
	t = r + 4
B:
	am = Fn9542(m, l0, s, q)
	a = m.M
	if am != 0 {
		goto C
	}
	O = s + q
	an = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if an == 61 {
		goto D
	}
C:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	if P != 0 {
		s = P
		t = t + 4
		goto B
	}
	e = i
c:
	u = e
	goto i
D:
	e = O + 1
	goto c
b:
	R = 0
	if f == R {
		B = R
		goto f
	}
	g = f
	goto o
n:
	f = c + -1
	goto b
m:
	f = c + -2
	goto b
l:
	f = c + -3
	goto b
r:
	U = w + -32
	goto s
t:
	W = x + -32
	goto u
w:
	X = A + -32
	goto x
y:
	l = 0
	C = Y - b
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+C))))
	if at != 0 {
		h = l
		goto d
	}
	au = 0
	D = *(*int32)(unsafe.Add(a, _consts[48]))
	if D == au {
		h = l
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if Z == 0 {
		h = l
		goto d
	}
	E = Z
	F = D + 4
E:
	av = Fn9542(m, b, E, C)
	a = m.M
	if av != 0 {
		goto F
	}
	aa = E + C
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aw == 61 {
		goto G
	}
F:
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab != 0 {
		E = ab
		F = F + 4
		goto E
	}
	h = l
d:
	G = h
	goto z
G:
	h = aa + 1
	goto d
A:
	o = 0
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n+o))))
	if ax == 0 {
		goto I
	}
	ac = o + 1
	if l2 != ac {
		o = ac
		goto H
	}
	d = 0
	goto a
I:
	if !(uint32(o) < uint32(l2)) {
		d = 0
		goto a
	}
	ad = 1
	if l1 == 0 {
		d = ad
		goto a
	}
	if l2 == 1 {
		p = l1
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ae&255 == 0 {
		p = l1
		goto e
	}
	af = ae
	H = l1
	I = l2 + -1
	J = n + 1
J:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(af)
	K = H + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ag == 0 {
		p = K
		goto e
	}
	ah = 1
	if uint32(ah) < uint32(I) {
		af = ag
		H = K
		I = I + -1
		J = J + ah
		goto J
	}
	p = K
e:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ay)
	d = ad
	goto a
}
func Fn2647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, Z, aa, q, ab, b, r, ac, ad, s, ae, g, t, u, h, d int32
	var v, af, ag, w, ah, i, x, y, j, z, A, B, f, C, D, k int32
	var E, F, ai, aj, G, H, c, I, ak, J, K, L, N, O, P, Q int32
	var l, R, al, S, am, T, U, V, W, X, Y, n, o, e int32
	p = Fn9540(m, l0)
	a = m.M
	if -1 < p {
		goto h
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aa, 16876201)
	a = m.M
	b = Z
i:
	if b == 0 {
		return 0
	}
	if l2 != 0 {
		goto j
	}
	d = 0
k:
	if l1 != 0 {
		goto l
	}
	f = 19619644
m:
	C = 19633548
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[49]))
	E = *(*int32)(unsafe.Add(a, _consts[50]))
	if k&4 == D {
		H = E
		goto n
	}
	F = *(*int32)(unsafe.Add(a, _consts[51]))
	ai = *(*int32)(unsafe.Add(a, uint32(F+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = ai + aj
	H = E + G<<2 + (G+3)&-4 + 4
n:
	c = Fn4589(m, H, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != D))<<3)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = C
	I = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < I {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = I + 1
o:
	Fn2386(m, c)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ak&4 == 0 {
		goto b
	}
	Fn2054(m, c, C)
	a = m.M
b:
	if c == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	if d == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
c:
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	l = c + -8
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	R = c + -4
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | al&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d
	S = N + 3824
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = l
p:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	if d == 0 {
		e = c
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		e = c
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		e = c
		goto a
	}
	n = d
	o = c
f:
	Fn2323(m, n)
	a = m.M
	e = o
a:
	return e
h:
	q = 0
	ab = Fn3308(m, l0, p, 1, q, q)
	a = m.M
	b = ab
	goto i
j:
	r = Fn9540(m, l2)
	a = m.M
	if -1 < r {
		goto s
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ad, 16876201)
	a = m.M
	g = ac
t:
	if g != 0 {
		d = g
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t <= 1073741823 {
		goto u
	}
	return 0
s:
	s = 0
	ae = Fn3308(m, l2, r, 1, s, s)
	a = m.M
	g = ae
	goto t
u:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	h = 0
	if u == h {
		n = b
		o = h
		goto f
	}
	e = h
	goto a
l:
	v = Fn9540(m, l1)
	a = m.M
	if -1 < v {
		goto v
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ag, 16876201)
	a = m.M
	i = af
w:
	if i != 0 {
		f = i
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	j = 0
	if d == j {
		e = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		e = j
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	B = 0
	if A != 0 {
		e = B
		goto a
	}
	n = d
	o = B
	goto f
v:
	w = 0
	ah = Fn3308(m, l1, v, 1, w, w)
	a = m.M
	i = ah
	goto w
}
func Fn2672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, ad, b, ae, q, H, af, ag, ah, ai, aj, r, v, ak, I, al int32
	var am, w, an, ao, ap, aq, l, ar, s, J, K, h, i, as, at, L int32
	var au, av, aw, ax, ay, az, N, O, x, P, Q, R, y, z, aA, aB int32
	var S, T, n, A, aC, g, B, aD, U, aE, aF, aG, V, aH, aI, aJ int32
	var t, W, X, c, d, Y, C, D, u, o, E, Z, aa, j, f, F int32
	var aK, ab, aL, aM, aN, ac, aO, aP, aQ, p, k int32
	var aR, aS, aT, aU, aV, aW, aX, aY, e int64
	_ = aj
	G = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if l2 == G {
		goto j
	}
	ae = m.G0
	q = ae - 16
	m.G0 = q
	H = 1
	if l2 == 0 {
		r = H
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if af == 19611248 {
		goto l
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	r = 0
e:
	m.G0 = q + 16
	if r != 0 {
		goto j
	}
	k = -1
a:
	m.G0 = b + 80
	return k
j:
	v = 4
	ak = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	I = 12
	al = *(*int32)(unsafe.Add(a, uint32(ak+I)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + I
	am = m.G0
	w = am - 16
	m.G0 = w
	an = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&v != 0 {
		goto m
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aq, 16900653)
	a = m.M
	n = ap
b:
	m.G0 = w + 16
	if n != 0 {
		goto n
	}
	k = -1
	goto a
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ag == 0 {
		r = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 16794619
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	aj = Fn4454(m, ai, 16804505, q)
	a = m.M
	r = ah
	goto e
n:
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC != 1 {
		goto o
	}
	if A != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto p
	}
	k = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	l = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ar = Fn4626(m, al, l, 0, 1)
	a = m.M
	if ar == 0 {
		n = 0
		goto b
	}
	s = 1
	if l < s {
		n = s
		goto b
	}
	J = l & 3
	if uint32(l) < 4 {
		P = 0
		Q = b
		goto q
	}
	K = 0
	h = l1 + 28
	i = b
r:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	at = *(*int32)(unsafe.Add(a, uint32(h+-12)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	L = 4
	au = *(*int32)(unsafe.Add(a, uint32(i+L)))
	av = *(*int32)(unsafe.Add(a, uint32(h+-8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i+12)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	N = 16
	O = i + N
	x = K + L
	if l&2147483644 != x {
		K = x
		h = h + N
		i = O
		goto r
	}
	if J == 0 {
		n = s
		goto b
	}
	P = x
	Q = O
q:
	R = J
	y = P<<2 + l1 + 16
	z = Q
s:
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	S = 4
	T = R + -1
	if T != 0 {
		R = T
		y = y + S
		z = z + S
		goto s
	}
	n = s
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto t
	}
	k = 0
	goto a
k:
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = l0 + 20
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	d = l0 + 32
	if c != d {
		Y = c
		goto u
	}
	if A < 1 {
		C = c
		goto v
	}
	aR = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	Y = b + 16
u:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = e
	*(*int32)(unsafe.Add(a, uint32(X))) = d
	C = Y
v:
	if W < 1 {
		goto w
	}
	D = C
	u = W
x:
	o = *(*int32)(unsafe.Add(a, uint32(D)))
	if o == 0 {
		j = u
		goto c
	}
	if o == 19635428 {
		j = u
		goto c
	}
	E = u + -1
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		j = E
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		j = E
		goto c
	}
	Fn2323(m, o)
	a = m.M
	j = E
c:
	if 0 < j {
		D = D + 8
		u = j
		goto x
	}
w:
	if c == d {
		goto f
	}
	Fn2582(m, C)
	a = m.M
	goto f
o:
	if A == 0 {
		goto f
	}
	goto k
p:
	B = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if B == 19634640 {
		goto g
	}
	if B == 19635216 {
		goto g
	}
	aD = Fn2866(m, B, 19634640)
	a = m.M
	if aD != 0 {
		goto g
	}
	U = g + 4
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	aF = Fn2866(m, aE, 19635216)
	a = m.M
	if aF == 0 {
		goto y
	}
g:
	aG = Fn2697(m, l0, g)
	a = m.M
	t = aG
h:
	k = t
	goto a
y:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V == 19611248 {
		aH = Fn2698(m, l0, g)
		a = m.M
		t = aH
		goto h
	}
	if V == 19614240 {
		aI = Fn2698(m, l0, g)
		a = m.M
		t = aI
		goto h
	}
	aJ = Fn2699(m, l0, g)
	a = m.M
	t = aJ
	goto h
t:
	F = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if F == 19634640 {
		goto i
	}
	if F == 19635216 {
		goto i
	}
	aK = Fn2866(m, F, 19634640)
	a = m.M
	if aK != 0 {
		goto i
	}
	ab = f + 4
	aL = *(*int32)(unsafe.Add(a, uint32(ab)))
	aM = Fn2866(m, aL, 19635216)
	a = m.M
	if aM == 0 {
		goto z
	}
i:
	if l0 != f {
		goto A
	}
	p = 0
d:
	k = p
	goto a
z:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 19611248 {
		goto B
	}
	aO = Fn2698(m, l0, f)
	a = m.M
	p = aO
	goto d
A:
	aN = Fn2697(m, l0, f)
	a = m.M
	p = aN
	goto d
B:
	if ac == 19614240 {
		aP = Fn2698(m, l0, f)
		a = m.M
		p = aP
		goto d
	}
	aQ = Fn2699(m, l0, f)
	a = m.M
	p = aQ
	goto d
}
func Fn2815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, I, b, d, J, c, o, e, f, p, i, q, j, r, s, k int32
	var t, u, v, l, w, x, y, g, K, z, A, B, C, D, L, E int32
	var N, F, G, H, h int32
	if l0 == 19637168 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	b = 19731580
f:
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if c == 0 {
		goto g
	}
	if d < 1 {
		goto b
	}
	if d == 1 {
		t = 0
		goto h
	}
	o = 20
	e = c + o
	f = b + o
	p = 0
i:
	i = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(e+-4))) = i
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	s = 8
	k = p + 2
	if d&2147483646 != k {
		e = e + s
		f = f + s
		p = k
		goto i
	}
	if d&1 == 0 {
		goto b
	}
	t = k
h:
	u = 16
	v = t << 2
	l = *(*int32)(unsafe.Add(a, uint32(b+u+v)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c+u+v))) = l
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
	Fn2323(m, b)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	g = c + -8
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K != 0 {
		h = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	D = c + -4
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | L&3
	E = z + 3824
	N = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	return c
a:
	return h
d:
	if l1 != 0 {
		goto m
	}
	return 19731580
e:
	n = Fn590(m, l1)
	a = m.M
	if n != 0 {
		b = n
		goto f
	}
	return 0
m:
	I = Fn590(m, l1)
	a = m.M
	h = I
	goto a
g:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		h = F
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		h = F
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn2871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, r, s, t, af, u, h, v, w, x, y, c, ag, ah, z, n int32
	var A, B, ai, C, aj, D, E, F, ak, al, G, H, am, I, an, J int32
	var i, K, L, N, b, O, e, P, Q, o, j, ao, ap, aq, R, p int32
	var S, T, ar, U, V, as, at, k, au, f, W, q, X, av, Y, l int32
	var Z, aa, ab, aw, ac, d, ax, ad, g int32
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ae != 19646544 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if r != -1 {
		x = r
		goto g
	}
j:
	s = Fn2347(m, l1)
	a = m.M
	if s != -1 {
		x = s
		goto g
	}
	t = 0
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	u = af + 88
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	if h == t {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto b
	}
	Fn2323(m, h)
	a = m.M
b:
	return -1
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if y != 0 {
		b = y
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if c&2 == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	z = ah + -1
	n = ag + z*28
	A = n + 91548
	if 10 < uint32(z) {
		goto l
	}
	B = n + 97240
m:
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	if ai == l0 {
		goto n
	}
	C = B
o:
	aj = *(*int32)(unsafe.Add(a, uint32(C+8)))
	D = aj
p:
	E = -1
	if D != 0 {
		g = E
		goto a
	}
	if c&4096 != 0 {
		goto c
	}
	if c&512 != 0 {
		G = c
		goto q
	}
	F = l0 + 84
	*(*int32)(unsafe.Add(a, uint32(F))) = c | 256
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ak {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
r:
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	G = al
q:
	if G&4096 != 0 {
		goto c
	}
	H = 1
	am = Fn2917(m, l0, H, H)
	a = m.M
	if -1 < am {
		goto c
	}
	I = 0
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	J = an + 88
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	if i == I {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	return -1
a:
	return g
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O < 1073741824 {
		goto s
	}
	e = b | 1
t:
	P = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 1 <= P {
		goto u
	}
	d = 0
e:
	if e&1 != 0 {
		g = d
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		g = d
		goto a
	}
	Fn2323(m, e)
	a = m.M
	g = d
	goto a
k:
	D = int32(uint32(c)>>13) & 1
	goto p
l:
	B = A
	goto m
n:
	C = A
	goto o
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if N == 0 {
		g = E
		goto a
	}
	b = N
	goto h
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 1
	e = b
	goto t
u:
	Q = P
	o = b + 16
v:
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if ao&2 == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = *(*int32)(unsafe.Add(a, uint32(j+180)))
	R = aq + -1
	p = ap + R*28
	S = p + 91548
	if 10 < uint32(R) {
		goto x
	}
	T = p + 97240
y:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	if ar == j {
		goto z
	}
	U = T
A:
	V = U + 16
B:
	as = *(*int32)(unsafe.Add(a, uint32(V)))
	at = m.G0
	k = at - 16
	m.G0 = k
	au = Fn1934(m, as, l1, x, k+12)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto C
	}
	q = 1
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	m.G0 = k + 16
	if au != -3 {
		goto D
	}
	X = 0
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = av + 88
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	if l == X {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto f
	}
	Fn2323(m, l)
	a = m.M
f:
	d = -1
	goto e
E:
	d = 0
	goto e
w:
	V = j + 132
	goto B
x:
	T = S
	goto y
z:
	U = S
	goto A
D:
	ab = 1
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aw != ab {
		d = ab
		goto e
	}
	ac = Q + -1
	if ac != 0 {
		Q = ac
		o = o + 4
		goto v
	}
	goto E
C:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(W < 1073741824) {
		q = f | 1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
	q = f
	goto i
}
func Fn2929(m *base.Module, l0 int32) {
	a := m.M
	var l, b, n, c, o, d, p, e, q, f, r, g, s, h, t, i int32
	var u, j, v, k int32
	var w, x, y, z, A, B, C, D, E, F int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	if l == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
		if b == 0 {
		} else {
			w = *(*int64)(unsafe.Add(a, _consts[56]))
			Fn2930(m, l0, b, 0, base.B2i32(w == 1))
			a = m.M
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
		if n == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[57])))
			if c == 0 {
			} else {
				x = *(*int64)(unsafe.Add(a, _consts[58]))
				Fn2930(m, l0, c, 0, base.B2i32(x == 1))
				a = m.M
			}
			o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
			if o == 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
				if d == 0 {
				} else {
					y = *(*int64)(unsafe.Add(a, _consts[60]))
					Fn2930(m, l0, d, 0, base.B2i32(y == 1))
					a = m.M
				}
				p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
				if p == 0 {
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
					if e == 0 {
					} else {
						z = *(*int64)(unsafe.Add(a, _consts[62]))
						Fn2930(m, l0, e, 0, base.B2i32(z == 1))
						a = m.M
					}
					q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
					if q == 0 {
					} else {
						f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
						if f == 0 {
						} else {
							A = *(*int64)(unsafe.Add(a, _consts[64]))
							Fn2930(m, l0, f, 0, base.B2i32(A == 1))
							a = m.M
						}
						r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
						if r == 0 {
						} else {
							g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
							if g == 0 {
							} else {
								B = *(*int64)(unsafe.Add(a, _consts[66]))
								Fn2930(m, l0, g, 0, base.B2i32(B == 1))
								a = m.M
							}
							s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
							if s == 0 {
							} else {
								h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
								if h == 0 {
								} else {
									C = *(*int64)(unsafe.Add(a, _consts[68]))
									Fn2930(m, l0, h, 0, base.B2i32(C == 1))
									a = m.M
								}
								t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
								if t == 0 {
								} else {
									i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[69])))
									if i == 0 {
									} else {
										D = *(*int64)(unsafe.Add(a, _consts[70]))
										Fn2930(m, l0, i, 0, base.B2i32(D == 1))
										a = m.M
									}
									u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
									if u == 0 {
									} else {
										j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
										if j == 0 {
										} else {
											E = *(*int64)(unsafe.Add(a, _consts[72]))
											Fn2930(m, l0, j, 0, base.B2i32(E == 1))
											a = m.M
										}
										v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
										if v == 0 {
										} else {
											k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
											if k == 0 {
											} else {
												F = *(*int64)(unsafe.Add(a, _consts[74]))
												Fn2930(m, l0, k, 0, base.B2i32(F == 1))
												a = m.M
											}
										}
									}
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
func Fn2935(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, c, aB, aC, g, B, aD, aE, C, aF, f, D, aG, aH, E, s int32
	var F, G, aI, H, I, aJ, aK, aL, aM, aN, t, J, K, aO, h, L int32
	var aP, N, o, O, P, aQ, aR, u, Q, R, b, aS, p, S, v, aT int32
	var T, w, U, aU, aV, V, aW, x, n, W, X, i, Y, aX, Z, aY int32
	var j, aa, aZ, a0, ab, ac, ad, a1, ae, y, af, ag, z, ah, ai, a2 int32
	var aj, ak, a3, al, a4, A, am, an, a5, k, ao, a6, a7, q, ap, aq int32
	var ar, a8, as, at, a9, l, au, ba, bb, r, av, aw, ax, d, ay, az int32
	var e int32
	_ = aN
	aA = m.G0
	c = aA - 64
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aB != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	aC = m.G0
	g = aC - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	B = g + 12
	Fn3245(m, B)
	a = m.M
	aD = Fn3325(m, B, 16978672, c)
	a = m.M
	if -1 < aD {
		goto j
	}
	Fn3249(m, g+12)
	a = m.M
	C = 0
k:
	m.G0 = g + 48
	e = C
a:
	m.G0 = c + 64
	return e
i:
	aF = m.G0
	f = aF - 16
	m.G0 = f
	D = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if D&512 == 0 {
		goto l
	}
	if D&2 == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	E = aH + -1
	s = aG + E*28
	F = s + 91548
	if 10 < uint32(E) {
		goto n
	}
	G = s + 97240
o:
	aI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	if aI == l0 {
		goto p
	}
	H = G
q:
	I = H + 16
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	aK = Fn1954(m, aJ, 19702064, f+12)
	a = m.M
	if aK != 0 {
		goto c
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[75]))
	aN = Fn4454(m, aM, 16943095, aL)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = f + 16
	if h != 0 {
		goto s
	}
	L = 0
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	N = aP + 88
	o = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if o == L {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto e
	}
	Fn2323(m, o)
	a = m.M
e:
	b = 0
d:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aS&2 == 0 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+440)))
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		i = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = S + 1
	i = p
f:
	if b != 0 {
		goto u
	}
	Y = 12
	aX = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aX
	Z = c + 16
	aY = m.G0
	j = aY - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	aa = j + Y
	Fn3245(m, aa)
	a = m.M
	aZ = Fn3325(m, aa, 16980023, Z)
	a = m.M
	if -1 < aZ {
		goto v
	}
	Fn3249(m, j+12)
	a = m.M
	ab = 0
w:
	m.G0 = j + 48
	d = ab
b:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		e = d
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		e = d
		goto a
	}
	Fn2323(m, i)
	a = m.M
	e = d
	goto a
j:
	aE = Fn3264(m, g+12)
	a = m.M
	C = aE
	goto k
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+87))))
	if aR&16 == 0 {
		goto x
	}
	b = h
	goto d
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = Fn9547(m, t, 46)
	a = m.M
	if J == 0 {
		goto y
	}
	K = Fn3307(m, t, J-t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	if K == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn3486(m, aO, f+12)
	a = m.M
	goto c
m:
	I = l0 + 132
	goto r
n:
	G = F
	goto o
p:
	H = F
	goto q
y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19707264
	goto c
x:
	u = 0
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		b = u
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		b = u
		goto d
	}
	Fn2323(m, h)
	a = m.M
	b = u
	goto d
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aT = Fn9540(m, v)
	a = m.M
	T = Fn9531(m, v, 46, aT+1)
	a = m.M
	if T != 0 {
		goto z
	}
	w = v
A:
	U = Fn9540(m, w)
	a = m.M
	if -1 < U {
		goto B
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aV, 16876201)
	a = m.M
	x = aU
C:
	if x != 0 {
		i = x
		goto f
	}
	n = 0
	if b == n {
		e = n
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		e = n
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		e = n
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = n
	goto a
z:
	w = T + 1
	goto A
B:
	V = 0
	aW = Fn3308(m, w, U, 1, V, V)
	a = m.M
	x = aW
	goto C
u:
	ac = 19707264
	if b != ac {
		goto D
	}
	am = 1
E:
	if am != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	an = c + 32
	a5 = m.G0
	k = a5 - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = an
	ao = k + 12
	Fn3245(m, ao)
	a = m.M
	a6 = Fn3325(m, ao, 16980046, an)
	a = m.M
	if -1 < a6 {
		goto G
	}
	Fn3249(m, k+12)
	a = m.M
	q = 0
H:
	m.G0 = k + 48
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		d = q
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	if aq == 0 {
		ax = q
		goto g
	}
	d = q
	goto b
v:
	a0 = Fn3264(m, j+12)
	a = m.M
	ab = a0
	goto w
g:
	Fn2323(m, b)
	a = m.M
	d = ax
	goto b
F:
	ar = 12
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+ar)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a8
	as = 48
	at = c + as
	a9 = m.G0
	l = a9 - as
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = at
	au = l + ar
	Fn3245(m, au)
	a = m.M
	ba = Fn3325(m, au, 16980023, at)
	a = m.M
	if -1 < ba {
		goto I
	}
	Fn3249(m, l+12)
	a = m.M
	r = 0
J:
	m.G0 = l + 48
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < av {
		d = r
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw != 0 {
		d = r
		goto b
	}
	ax = r
	goto g
D:
	ad = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[76]))
	ae = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if a1 != ae {
		A = ad
		goto h
	}
	y = *(*int32)(unsafe.Add(a, _consts[77]))
	af = 2
	ag = 7
	z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ah = int32(uint32(z)>>(uint(af)%32)) & ag
	if int32(uint32(y)>>(uint(af)%32))&ag != ah {
		A = ad
		goto h
	}
	if z&32 == 0 {
		goto K
	}
	if z&64 != 0 {
		goto L
	}
	ai = 28
M:
	aj = b + ai
N:
	if y&32 == 0 {
		goto O
	}
	if y&64 != 0 {
		goto P
	}
	ak = 28
Q:
	al = ac + ak
R:
	a4 = Fn9530(m, aj, al, ah*ae)
	a = m.M
	A = base.B2i32(a4 == 0)
h:
	am = A
	goto E
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aj = a2
	goto N
L:
	ai = 20
	goto M
O:
	a3 = *(*int32)(unsafe.Add(a, _consts[78]))
	al = a3
	goto R
P:
	ak = 20
	goto Q
G:
	a7 = Fn3264(m, k+12)
	a = m.M
	q = a7
	goto H
I:
	bb = Fn3264(m, l+12)
	a = m.M
	r = bb
	goto J
}
func Fn2957(m *base.Module, l0 int32) int32 {
	a := m.M
	var az, c, d, aA, f, C, aB, aC, D, r, E, F, aD, G, H, aE int32
	var aF, aG, aH, aI, s, I, J, aJ, g, K, aK, L, n, N, O, aL int32
	var aM, t, P, Q, b, aN, o, R, u, aO, S, v, T, aP, aQ, U int32
	var aR, w, x, V, W, y, h, X, aS, aT, i, Y, aU, aV, Z, aa int32
	var ab, aW, ac, z, ad, ae, A, af, ag, aX, ah, ai, aY, aj, aZ, B int32
	var ak, al, a0, j, am, a1, a2, p, an, ao, ap, a3, aq, a4, k, ar int32
	var a5, a6, q, as, at, au, e, av, aw, ax, ay, l int32
	_ = aI
	az = m.G0
	c = az - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aA = m.G0
	f = aA - 16
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if C&512 == 0 {
		goto i
	}
	if C&2 == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = *(*int32)(unsafe.Add(a, uint32(d+180)))
	D = aC + -1
	r = aB + D*28
	E = r + 91548
	if 10 < uint32(D) {
		goto k
	}
	F = r + 97240
l:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	if aD == d {
		goto m
	}
	G = F
n:
	H = G + 16
o:
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	aF = Fn1954(m, aE, 19702064, f+12)
	a = m.M
	if aF != 0 {
		goto c
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[75]))
	aI = Fn4454(m, aH, 16943095, aG)
	a = m.M
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = f + 16
	if g != 0 {
		goto p
	}
	K = 0
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	L = aK + 88
	n = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if n == K {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto e
	}
	Fn2323(m, n)
	a = m.M
e:
	b = 0
d:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if aN&2 == 0 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+440)))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		h = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = R + 1
	h = o
f:
	if b != 0 {
		goto r
	}
	X = 12
	aS = *(*int32)(unsafe.Add(a, uint32(d+X)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	aT = m.G0
	i = aT - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	Y = i + X
	Fn3245(m, Y)
	a = m.M
	aU = Fn3325(m, Y, 16978498, c)
	a = m.M
	if -1 < aU {
		goto s
	}
	Fn3249(m, i+12)
	a = m.M
	Z = 0
t:
	m.G0 = i + 48
	e = Z
a:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		l = e
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		l = e
		goto b
	}
	ax = e
	ay = h
u:
	Fn2323(m, ay)
	a = m.M
	l = ax
b:
	m.G0 = c + 48
	return l
p:
	aL = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+87))))
	if aM&16 == 0 {
		goto v
	}
	b = g
	goto d
i:
	s = *(*int32)(unsafe.Add(a, uint32(d+12)))
	I = Fn9547(m, s, 46)
	a = m.M
	if I == 0 {
		goto w
	}
	J = Fn3307(m, s, I-s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	if J == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn3486(m, aJ, f+12)
	a = m.M
	goto c
j:
	H = d + 132
	goto o
k:
	F = E
	goto l
m:
	G = E
	goto n
w:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19707264
	goto c
v:
	t = 0
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		b = t
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		b = t
		goto d
	}
	Fn2323(m, g)
	a = m.M
	b = t
	goto d
q:
	u = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aO = Fn9540(m, u)
	a = m.M
	S = Fn9531(m, u, 46, aO+1)
	a = m.M
	if S != 0 {
		goto x
	}
	v = u
y:
	T = Fn9540(m, v)
	a = m.M
	if -1 < T {
		goto z
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aQ, 16876201)
	a = m.M
	w = aP
A:
	if w != 0 {
		h = w
		goto f
	}
	x = 0
	if b == x {
		l = x
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		l = x
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	y = 0
	if W == y {
		ax = y
		ay = b
		goto u
	}
	l = y
	goto b
x:
	v = S + 1
	goto y
z:
	U = 0
	aR = Fn3308(m, v, T, 1, U, U)
	a = m.M
	w = aR
	goto A
r:
	aa = 19707264
	if b != aa {
		goto B
	}
	ak = 1
C:
	if ak != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	al = c + 16
	a0 = m.G0
	j = a0 - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = al
	am = j + 12
	Fn3245(m, am)
	a = m.M
	a1 = Fn3325(m, am, 16978618, al)
	a = m.M
	if -1 < a1 {
		goto E
	}
	Fn3249(m, j+12)
	a = m.M
	p = 0
F:
	m.G0 = j + 48
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		e = p
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao == 0 {
		au = p
		goto g
	}
	e = p
	goto a
s:
	aV = Fn3264(m, i+12)
	a = m.M
	Z = aV
	goto t
g:
	Fn2323(m, b)
	a = m.M
	e = au
	goto a
D:
	ap = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(d+ap)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a3
	aq = c + 32
	a4 = m.G0
	k = a4 - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aq
	ar = k + ap
	Fn3245(m, ar)
	a = m.M
	a5 = Fn3325(m, ar, 16978498, aq)
	a = m.M
	if -1 < a5 {
		goto G
	}
	Fn3249(m, k+12)
	a = m.M
	q = 0
H:
	m.G0 = k + 48
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		e = q
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		e = q
		goto a
	}
	au = q
	goto g
B:
	ab = 0
	aW = *(*int32)(unsafe.Add(a, _consts[76]))
	ac = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aW != ac {
		B = ab
		goto h
	}
	z = *(*int32)(unsafe.Add(a, _consts[77]))
	ad = 2
	ae = 7
	A = *(*int32)(unsafe.Add(a, uint32(b+16)))
	af = int32(uint32(A)>>(uint(ad)%32)) & ae
	if int32(uint32(z)>>(uint(ad)%32))&ae != af {
		B = ab
		goto h
	}
	if A&32 == 0 {
		goto I
	}
	if A&64 != 0 {
		goto J
	}
	ag = 28
K:
	ah = b + ag
L:
	if z&32 == 0 {
		goto M
	}
	if z&64 != 0 {
		goto N
	}
	ai = 28
O:
	aj = aa + ai
P:
	aZ = Fn9530(m, ah, aj, af*ac)
	a = m.M
	B = base.B2i32(aZ == 0)
h:
	ak = B
	goto C
I:
	aX = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ah = aX
	goto L
J:
	ag = 20
	goto K
M:
	aY = *(*int32)(unsafe.Add(a, _consts[78]))
	aj = aY
	goto P
N:
	ai = 20
	goto O
E:
	a2 = Fn3264(m, j+12)
	a = m.M
	p = a2
	goto F
G:
	a6 = Fn3264(m, k+12)
	a = m.M
	q = a6
	goto H
}
func Fn3022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, g, U, p, V, W, X, Y, Z, q, aa, r, ab, ac, s, h int32
	var t, u, ad, v, w, b, x, ae, i, af, ag, ah, y, z, ai, j int32
	var A, k, B, l, aj, e, n, ak, al, am, an, ao, C, D, d, ap int32
	var E, F, aq, G, ar, H, I, as, J, K, L, at, f, N, O, P int32
	var au, Q, R, o, av, S, aw, c int32
	_, _ = X, as
	T = m.G0
	g = T - 16
	m.G0 = g
	if l1 != 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, U, 16889260)
	a = m.M
	c = -1
a:
	m.G0 = g + 16
	return c
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if p&256 != 0 {
		V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(g))) = V
		W = *(*int32)(unsafe.Add(a, _consts[7]))
		X = Fn4454(m, W, 17027185, g)
		a = m.M
		c = -1
		goto a
	}
	if l1 == 19619644 {
		r = p
		goto l
	}
	if l1 != 0 {
		goto m
	}
	q = 0
n:
	if q == 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	r = aa
l:
	if r&2 == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	s = ac + -1
	h = ab + s*28
	t = h + 91548
	if 10 < uint32(s) {
		goto q
	}
	u = h + 97240
r:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	if ad == l0 {
		goto s
	}
	v = u
t:
	w = v + 16
u:
	b = *(*int32)(unsafe.Add(a, uint32(w)))
	if b == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
d:
	ae = 19699076
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if af&32 != 0 {
		goto v
	}
	if i == 19614240 {
		goto w
	}
	ag = Fn2866(m, i, 19614240)
	a = m.M
	if ag == 0 {
		goto x
	}
w:
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ah, 16789825)
	a = m.M
	j = -1
e:
	if -1 < j {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = -1
		goto a
	}
	k = -1
	B = A + k
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		c = k
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = k
	goto a
o:
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aw, 16895810)
	a = m.M
	c = -1
	goto a
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+64)))
	q = base.B2i32(Z != 0)
	goto n
p:
	w = l0 + 132
	goto u
q:
	u = t
	goto r
s:
	v = t
	goto t
y:
	if l1 == 19619644 {
		goto f
	}
	l = 19699152
	aj = m.G0
	e = aj - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if ak&32 != 0 {
		goto z
	}
	if n == 19614240 {
		goto A
	}
	al = Fn2866(m, n, 19614240)
	a = m.M
	if al == 0 {
		goto B
	}
A:
	am = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, am, 16855102)
	a = m.M
	f = -1
b:
	m.G0 = e + 16
	if f != -1 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	P = -1
	au = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if au != 0 {
		S = P
		goto h
	}
	c = P
	goto a
v:
	y = *(*int32)(unsafe.Add(a, _consts[79]))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = y + 1
C:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
D:
	ai = Fn1946(m, b, ae, l1)
	a = m.M
	j = ai
	goto e
x:
	Fn4503(m, 16937485, 2799)
	a = m.M
	j = -1
	goto e
h:
	Fn2854(m, l0)
	a = m.M
	c = S
	goto a
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	o = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if av == o {
		c = o
		goto a
	}
	S = o
	goto h
z:
	an = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if an != 0 {
		goto E
	}
	f = 0
	goto b
B:
	Fn4503(m, 16937485, 3288)
	a = m.M
	f = -1
	goto b
E:
	ao = *(*int32)(unsafe.Add(a, _consts[80]))
	if ao != 19646544 {
		goto F
	}
	C = *(*int32)(unsafe.Add(a, _consts[81]))
	if C != -1 {
		L = C
		goto j
	}
F:
	D = Fn2347(m, l)
	a = m.M
	if D != -1 {
		L = D
		goto j
	}
	d = Fn4477(m)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d+4)))
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	if ap == E {
		goto G
	}
	Fn4456(m, d)
	a = m.M
c:
	f = -1
	goto b
j:
	at = Fn1978(m, b, l, L, 0)
	a = m.M
	f = at
	goto b
G:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if F != 19614240 {
		goto H
	}
	H = 17017318
	I = E
I:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	as = Fn4454(m, I, H, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
	goto c
H:
	aq = Fn2866(m, F, 19614240)
	a = m.M
	if aq != 0 {
		goto J
	}
	G = 17017359
K:
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	H = G
	I = ar
	goto I
J:
	G = 17017318
	goto K
}
func Fn3168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, g, af, w, x, c, d, h, e, ag, ah, j, k, ai, aj, y int32
	var z, p, i, A, B, C, D, E, q, F, ak, G, al, b, H, I int32
	var J, l, n, K, r, L, s, N, O, t, P, Q, u, R, am, v int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, f int32
	o = 0
	g = Fn3310(m, 16879333)
	a = m.M
	if g != 0 {
		goto l
	}
	c = 0
m:
	if c == 0 {
		f = o
		goto a
	}
	d = Fn2348(m, c, l0)
	a = m.M
	if d == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	e = h + 1
	if e != 0 {
		goto n
	}
	b = 19731580
b:
	if b == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < H {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + 1
o:
	I = b + 16
	*(*int32)(unsafe.Add(a, uint32(I))) = l1
	if h < 1 {
		goto e
	}
	if h == 1 {
		P = 0
		goto p
	}
	J = 20
	l = b + J
	n = l2 + J
	K = 0
q:
	r = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
r:
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
s:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = s
	O = 8
	t = K + 2
	if h&2147483646 != t {
		l = l + O
		n = n + O
		K = t
		goto q
	}
	if h&1 == 0 {
		goto e
	}
	P = t
p:
	Q = P << 2
	u = *(*int32)(unsafe.Add(a, uint32(l2+16+Q)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R + 1
t:
	*(*int32)(unsafe.Add(a, uint32(I+Q+4))) = u
e:
	am = *(*int32)(unsafe.Add(a, _consts[3]))
	v = Fn900(m, am, d, b, l3)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		f = v
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X == 0 {
		ad = v
		ae = b
		goto h
	}
	f = v
a:
	return f
l:
	af = Fn4799(m, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto i
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto i
	}
	Fn2323(m, g)
	a = m.M
i:
	c = af
	goto m
h:
	Fn2323(m, ae)
	a = m.M
	f = ad
	goto a
d:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	if d == 0 {
		f = o
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		f = o
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	ac = 0
	if ab != 0 {
		f = ac
		goto a
	}
	ad = ac
	ae = d
	goto h
n:
	if !(-1 < e) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto b
	}
	if 20 < uint32(e) {
		goto u
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	j = ah + e<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	if k == ag {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = aj + -1
	Fn2386(m, k)
	a = m.M
	p = k
v:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	i = p
w:
	A = e << 2
	if A == 0 {
		goto x
	}
	base.MemoryFill(m, i+16, int32(0), A)
x:
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	q = i + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	F = i + -4
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | ak&3
	G = B + 3824
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	b = i
	goto b
k:
	b = 0
	goto b
y:
	z = Fn4493(m)
	a = m.M
	if z != 0 {
		i = z
		goto w
	}
	goto k
c:
	y = Fn4590(m, 19637168, e)
	a = m.M
	if y != 0 {
		p = y
		goto v
	}
	goto k
u:
	if 536870907 < uint32(e) {
		goto y
	}
	goto c
	goto c
}
func Fn3172(m *base.Module, l0 int32) {
	a := m.M
	var k, l, i, J, n, o, p, q, r, K, L, s, N, O, j, b int32
	var t, u, c, v, w, d, x, y, e, z, A, f, B, C, g, D int32
	var E, h, F, G, P, Q, H, I int32
	k = 0
	l = -4
	i = l0 + l
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	n = J & l
	o = l0 + -8
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	q = 4
	r = p + q
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K&3 | n
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	s = L + 3824
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = N + -1
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = O & 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == k {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = u
			if u != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = w
			if w != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = y
			if y != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = A
			if A != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if f == 0 {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = C
			if C != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if g == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = E
			if E != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if h == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = G
			if G != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	Fn2068(m, l0)
	a = m.M
	Fn3649(m, l0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+160)))
	m.T0[Q].(func(*base.Module, int32))(m, l0)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
	} else {
		I = H + -1
		*(*int32)(unsafe.Add(a, uint32(j))) = I
		if I != 0 {
		} else {
			Fn2323(m, j)
			a = m.M
		}
	}
	return
}
func Fn3239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, t, C, b, i, f, D, E, u, j, k, F, G, v, l, n int32
	var H, I, w, d, J, K, L, o, x, y, c, g, N, O, z, p int32
	var q, P, Q, A, r, s, R, S, B, e int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h&32 == 0 {
		goto h
	}
	if h&64 != 0 {
		goto i
	}
	t = 28
j:
	b = l0 + t
k:
	i = int32(uint32(h)>>2) & 7
	if l2 <= l1 {
		y = l1
		goto e
	}
	switch i + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	l = b + l1<<2
	n = l1
n:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[14]))))
	if I&4 == 0 {
		d = n
		goto b
	}
	w = n + 1
	if l2 == w {
		goto c
	}
	l = l + 4
	n = w
	goto n
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = C
	goto k
i:
	t = 20
	goto j
f:
	if l2 <= c {
		e = c
		goto a
	}
	switch i + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	r = c
	s = b + c<<2
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[14]))))
	if S&4 == 0 {
		e = r
		goto a
	}
	B = r + 1
	if l2 != B {
		r = B
		s = s + 4
		goto q
	}
d:
	e = l2
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e - c
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2 - e
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	c = y
	goto f
c:
	y = l2
	goto e
b:
	switch i + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+d<<2)))
	o = L
g:
	x = base.B2i32(o == 46)
	*(*int32)(unsafe.Add(a, uint32(l5))) = x
	c = d + x
	goto f
m:
	j = b + l1<<1
	k = l1
t:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[14]))))
	if G&4 == 0 {
		d = k
		goto b
	}
	v = k + 1
	if l2 != v {
		j = j + 2
		k = v
		goto t
	}
	goto c
l:
	f = l1
u:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[14]))))
	if E&4 == 0 {
		d = f
		goto b
	}
	u = f + 1
	if l2 != u {
		f = u
		goto u
	}
	goto c
s:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b+d<<1))))
	o = K
	goto g
r:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b+d))))
	o = J
	goto g
p:
	p = c
	q = b + c<<1
v:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[14]))))
	if Q&4 == 0 {
		e = p
		goto a
	}
	A = p + 1
	if l2 != A {
		p = A
		q = q + 2
		goto v
	}
	goto d
o:
	g = c
w:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+g))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[14]))))
	if O&4 == 0 {
		e = g
		goto a
	}
	z = g + 1
	if l2 != z {
		g = z
		goto w
	}
	goto d
	goto d
}
func Fn3296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cz, cA, cB, H, aB, aC, aD, aE, aF, q, aG, V, aH, aI, aJ, W int32
	var I, Q, R, S, r, cC, cD, cE, d, cF, aK, aL, cG, cH, X, cI int32
	var cJ, cK, cL, b, n, aM, c, i, o, aN, cM, aO, aP, j, k, s int32
	var p, aQ, cN, aR, aS, aT, cO, aU, cP, aV, aW, aX, cQ, Y, aY, J int32
	var aZ, a0, t, u, cR, a1, cS, a2, cT, cU, a3, Z, aa, v, a4, a5 int32
	var ab, ac, a6, cV, a7, a8, a9, ba, bb, e, f, cW, bc, cX, bd, cY int32
	var be, cZ, bf, c0, c1, c2, c3, bg, bh, c4, bi, bj, bk, c5, ad, bl int32
	var K, bm, bn, w, x, c6, bo, c7, c8, c9, bp, ae, af, y, bq, br int32
	var ag, ah, bs, da, bt, bu, bv, bw, bx, g, h, db, by, dc, bz, dd int32
	var de, df, dg, dh, di, bA, bB, dj, bC, bD, bE, dk, bF, bG, bH, L int32
	var bI, bJ, z, A, dl, bK, dm, bL, dn, do, bM, ai, bN, aj, ak, al int32
	var dp, bO, bP, dq, bQ, bR, dr, bS, bT, bU, N, bV, bW, B, C, ds int32
	var bX, dt, bY, du, dv, bZ, am, b0, an, ao, ap, dw, b1, b2, dx, b3 int32
	var b4, dy, b5, b6, b7, O, b8, b9, D, E, dz, ca, dA, dB, dC, cb int32
	var aq, cc, ar, as, at, dD, cd, ce, dE, cf, cg, ch, dF, ci, cj, ck int32
	var P, cl, cm, F, G, dG, cn, dH, co, dI, dJ, cp, au, cq, av, aw int32
	var ax, dK, cr, cs, ct, T, cu, dL, dM, dN, cv, ay, dO, cw, cx, dP int32
	var dQ, l, dR, dS, az, cy, dT, U, dU, dV, aA int32
	_, _, _, _ = cO, dN, dQ, dS
	cz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cz != 19646544 {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cA != 1 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cB != -1 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if H&3 == 0 {
		goto m
	}
c:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aB&64 != 0 {
		q = 127
		goto n
	}
	aC = 2
	aD = int32(uint32(aB)>>(uint(aC)%32)) & 7
	if aD == aC {
		goto o
	}
	aE = 1114111
p:
	if aD == 1 {
		goto q
	}
	aF = aE
r:
	q = aF
n:
	if l1 != 0 {
		goto s
	}
	b = 19697544
b:
	if b != 0 {
		goto t
	}
	return 0
d:
	return aA
m:
	if H&64 != 0 {
		goto u
	}
	T = 28
v:
	cu = int32(uint32(H)>>2) & 7
	dL = base.I32_div_u_s(T^2147483647, cu)
	if l1 < dL {
		goto w
	}
	dM = *(*int32)(unsafe.Add(a, _consts[3]))
	dN = Fn1228(m, dM)
	a = m.M
	return 0
o:
	aE = 65535
	goto p
q:
	aF = 255
	goto r
t:
	n = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < aM {
		goto x
	}
	c = aM
y:
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	o = i & 32
	if o == 0 {
		goto z
	}
	if i&64 != 0 {
		goto A
	}
	aN = 28
B:
	aO = l0 + aN
C:
	aP = 7
	j = int32(uint32(i)>>2) & aP
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	s = int32(uint32(k)>>2) & aP
	p = k & 32
	if p == 0 {
		goto D
	}
	if k&64 != 0 {
		goto E
	}
	aQ = 28
F:
	aR = b + aQ
G:
	if j != s {
		goto H
	}
	aS = j * c
	if aS == 0 {
		goto g
	}
	aT = j * n
	base.MemoryCopy(m, aR+aT, aO+aT, aS)
g:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cs {
		aA = b
		goto d
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ct
	if ct != 0 {
		aA = b
		goto d
	}
	Fn2323(m, l0)
	a = m.M
	return b
s:
	if 128 <= uint32(q) {
		goto I
	}
	aG = 1
	I = 20
	Q = aG
	R = 0
	S = 64
	r = aG
e:
	if -1 < l1 {
		goto J
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, cD, 16782917)
	a = m.M
	b = cC
	goto b
K:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, cL, 16782867)
	a = m.M
	b = cK
	goto b
I:
	V = 28
	if !(256 <= uint32(q)) {
		aH = 1
		aI = 0
		I = V
		Q = aH
		R = aI
		S = aI
		r = aH
		goto e
	}
	if !(65536 <= uint32(q)) {
		aJ = 0
		I = V
		Q = aJ
		R = 1
		S = aJ
		r = 2
		goto e
	}
	if 1114112 <= uint32(q) {
		goto K
	}
	W = 0
	I = V
	Q = W
	R = W
	S = W
	r = 4
	goto e
J:
	if !(uint32(l1) < uint32(int32(uint32(I^2147483647)>>(uint(base.I32_ctz(r))%32)))) {
		cE = Fn4493(m)
		a = m.M
		b = cE
		goto b
	}
	d = Fn2589(m, I+r*(l1+1))
	a = m.M
	if d == 0 {
		cF = Fn4493(m)
		a = m.M
		b = cF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19646544
	aK = *(*int32)(unsafe.Add(a, _consts[82]))
	if 1073741823 < aK {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = aK + 1
L:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l1
	aL = d + 16
	cG = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cG&-256 | r<<2 | S | 32
	if !(127 < uint32(q)) {
		cH = 0
		*(*uint8)(unsafe.Add(a, uint32(d+20+l1))) = uint8(cH)
		b = d
		goto b
	}
	X = d + 28
	if Q != 0 {
		cI = 0
		*(*uint8)(unsafe.Add(a, uint32(X+l1))) = uint8(cI)
		*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
		b = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
	if R != 0 {
		cJ = 0
		*(*uint16)(unsafe.Add(a, uint32(X+l1<<1))) = uint16(cJ)
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(X+l1<<2))) = 0
	b = d
	goto b
x:
	c = l1
	goto y
a:
	goto g
z:
	cM = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aO = cM
	goto C
A:
	aN = 20
	goto B
D:
	cN = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aR = cN
	goto G
E:
	aQ = 20
	goto F
H:
	cO = base.B2i32(j != 1)
	if j != 1 {
		goto h
	}
	if s != 2 {
		goto h
	}
	if p == 0 {
		goto M
	}
	if k&64 != 0 {
		goto N
	}
	aU = 28
O:
	aV = b + aU
P:
	aW = 0
	if o == aW {
		goto Q
	}
	if i&64 != 0 {
		goto R
	}
	aX = 28
S:
	Y = l0 + aX
T:
	aY = aV + aW
	J = Y + n
	aZ = J + c
	a0 = J + c&-4
	if uint32(a0) <= uint32(J) {
		aa = aY
		v = J
		goto U
	}
	t = aY
	u = J
V:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(cR)
	a1 = 2
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	*(*uint16)(unsafe.Add(a, uint32(t+a1))) = uint16(cS)
	a2 = 4
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(u+a1))))
	*(*uint16)(unsafe.Add(a, uint32(t+a2))) = uint16(cT)
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	*(*uint16)(unsafe.Add(a, uint32(t+6))) = uint16(cU)
	a3 = t + 8
	Z = u + a2
	if uint32(Z) < uint32(a0) {
		t = a3
		u = Z
		goto V
	}
	aa = a3
	v = Z
U:
	if uint32(aZ) <= uint32(v) {
		goto a
	}
	a4 = c + n + Y
	a5 = (a4 - v) & 7
	if a5 != 0 {
		goto W
	}
	ba = v
	bb = aa
X:
	if 4294967288 < uint32(v-a4) {
		goto a
	}
	e = ba
	f = bb
Y:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cW)
	bc = 2
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	*(*uint16)(unsafe.Add(a, uint32(f+bc))) = uint16(cX)
	bd = 4
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(e+bc))))
	*(*uint16)(unsafe.Add(a, uint32(f+bd))) = uint16(cY)
	be = 6
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	*(*uint16)(unsafe.Add(a, uint32(f+be))) = uint16(cZ)
	bf = 8
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+bd))))
	*(*uint16)(unsafe.Add(a, uint32(f+bf))) = uint16(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	*(*uint16)(unsafe.Add(a, uint32(f+10))) = uint16(c1)
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+be))))
	*(*uint16)(unsafe.Add(a, uint32(f+12))) = uint16(c2)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	*(*uint16)(unsafe.Add(a, uint32(f+14))) = uint16(c3)
	bg = e + bf
	if uint32(bg) < uint32(aZ) {
		e = bg
		f = f + 16
		goto Y
	}
	goto a
h:
	if j != 1 {
		goto i
	}
	if s != 4 {
		goto i
	}
	if p == 0 {
		goto Z
	}
	if k&64 != 0 {
		goto aa
	}
	bh = 28
ab:
	bi = b + bh
ac:
	bj = 0
	if o == bj {
		goto ad
	}
	if i&64 != 0 {
		goto ae
	}
	bk = 28
af:
	ad = l0 + bk
ag:
	bl = bi + bj
	K = ad + n
	bm = K + c
	bn = K + c&-4
	if uint32(bn) <= uint32(K) {
		af = bl
		y = K
		goto ah
	}
	w = bl
	x = K
ai:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*int32)(unsafe.Add(a, uint32(w))) = c6
	bo = 4
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	*(*int32)(unsafe.Add(a, uint32(w+bo))) = c7
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	*(*int32)(unsafe.Add(a, uint32(w+8))) = c8
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(x+3))))
	*(*int32)(unsafe.Add(a, uint32(w+12))) = c9
	bp = w + 16
	ae = x + bo
	if uint32(ae) < uint32(bn) {
		w = bp
		x = ae
		goto ai
	}
	af = bp
	y = ae
ah:
	if uint32(bm) <= uint32(y) {
		goto a
	}
	bq = c + n + ad
	br = (bq - y) & 7
	if br != 0 {
		goto aj
	}
	bw = y
	bx = af
ak:
	if 4294967288 < uint32(y-bq) {
		goto a
	}
	g = bw
	h = bx
al:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(h))) = db
	by = 4
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	*(*int32)(unsafe.Add(a, uint32(h+by))) = dc
	bz = 8
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	*(*int32)(unsafe.Add(a, uint32(h+bz))) = dd
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = de
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g+by))))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = df
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	*(*int32)(unsafe.Add(a, uint32(h+20))) = dg
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = dh
	di = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	*(*int32)(unsafe.Add(a, uint32(h+28))) = di
	bA = g + bz
	if uint32(bA) < uint32(bm) {
		g = bA
		h = h + 32
		goto al
	}
	goto a
M:
	cP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aV = cP
	goto P
N:
	aU = 20
	goto O
Q:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	Y = cQ
	goto T
R:
	aX = 20
	goto S
W:
	ab = v
	ac = aa
	a6 = a5
am:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(cV)
	a7 = ac + 2
	a8 = ab + 1
	a9 = a6 + -1
	if a9 != 0 {
		ab = a8
		ac = a7
		a6 = a9
		goto am
	}
	ba = a8
	bb = a7
	goto X
i:
	if j != 2 {
		goto j
	}
	if s != 4 {
		goto j
	}
	if p == 0 {
		goto an
	}
	if k&64 != 0 {
		goto ao
	}
	bB = 28
ap:
	bC = b + bB
aq:
	bD = 0
	if o == bD {
		goto ar
	}
	if i&64 != 0 {
		goto as
	}
	bE = 28
at:
	bF = l0 + bE
au:
	bG = bC + bD
	bH = 1
	L = bF + 0
	bI = L + c<<(uint(bH)%32)
	bJ = L + c&2147483644<<(uint(bH)%32)
	if uint32(bJ) <= uint32(L) {
		bN = bG
		aj = L
		goto av
	}
	z = bG
	A = L
aw:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	*(*int32)(unsafe.Add(a, uint32(z))) = dl
	bK = 4
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	*(*int32)(unsafe.Add(a, uint32(z+bK))) = dm
	bL = 8
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(A+bK))))
	*(*int32)(unsafe.Add(a, uint32(z+bL))) = dn
	do = int32(*(*uint16)(unsafe.Add(a, uint32(A+6))))
	*(*int32)(unsafe.Add(a, uint32(z+12))) = do
	bM = z + 16
	ai = A + bL
	if uint32(ai) < uint32(bJ) {
		z = bM
		A = ai
		goto aw
	}
	bN = bM
	aj = ai
av:
	if uint32(bI) <= uint32(aj) {
		goto a
	}
	ak = bN
	al = aj
ax:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	*(*int32)(unsafe.Add(a, uint32(ak))) = dp
	bO = al + 2
	if uint32(bO) < uint32(bI) {
		ak = ak + 4
		al = bO
		goto ax
	}
	goto a
Z:
	c4 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bi = c4
	goto ac
aa:
	bh = 20
	goto ab
ad:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ad = c5
	goto ag
ae:
	bk = 20
	goto af
aj:
	ag = y
	ah = af
	bs = br
ay:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*int32)(unsafe.Add(a, uint32(ah))) = da
	bt = ah + 4
	bu = ag + 1
	bv = bs + -1
	if bv != 0 {
		ag = bu
		ah = bt
		bs = bv
		goto ay
	}
	bw = bu
	bx = bt
	goto ak
j:
	if j != 2 {
		goto k
	}
	if s != 1 {
		goto k
	}
	if p == 0 {
		goto az
	}
	if k&64 != 0 {
		goto aA
	}
	bP = 28
aB:
	bQ = b + bP
aC:
	if o == 0 {
		goto aD
	}
	if i&64 != 0 {
		goto aE
	}
	bR = 28
aF:
	bS = l0 + bR
aG:
	bT = bQ + n
	bU = 1
	N = bS + 0
	bV = N + c<<(uint(bU)%32)
	bW = N + c&2147483644<<(uint(bU)%32)
	if uint32(bW) <= uint32(N) {
		b0 = bT
		an = N
		goto aH
	}
	B = bT
	C = N
aI:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ds)
	bX = 2
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(C+bX))))
	*(*uint8)(unsafe.Add(a, uint32(B+1))) = uint8(dt)
	bY = 4
	du = int32(*(*uint8)(unsafe.Add(a, uint32(C+bY))))
	*(*uint8)(unsafe.Add(a, uint32(B+bX))) = uint8(du)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(C+6))))
	*(*uint8)(unsafe.Add(a, uint32(B+3))) = uint8(dv)
	bZ = B + bY
	am = C + 8
	if uint32(am) < uint32(bW) {
		B = bZ
		C = am
		goto aI
	}
	b0 = bZ
	an = am
aH:
	if uint32(bV) <= uint32(an) {
		goto a
	}
	ao = b0
	ap = an
aJ:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(dw)
	b1 = ap + 2
	if uint32(b1) < uint32(bV) {
		ao = ao + 1
		ap = b1
		goto aJ
	}
	goto a
an:
	dj = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bC = dj
	goto aq
ao:
	bB = 20
	goto ap
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bF = dk
	goto au
as:
	bE = 20
	goto at
k:
	if j != 4 {
		goto l
	}
	if s != 1 {
		goto l
	}
	if p == 0 {
		goto aK
	}
	if k&64 != 0 {
		goto aL
	}
	b2 = 28
aM:
	b3 = b + b2
aN:
	if o == 0 {
		goto aO
	}
	if i&64 != 0 {
		goto aP
	}
	b4 = 28
aQ:
	b5 = l0 + b4
aR:
	b6 = b3 + n
	b7 = 2
	O = b5 + 0
	b8 = O + c<<(uint(b7)%32)
	b9 = O + c&1073741820<<(uint(b7)%32)
	if uint32(b9) <= uint32(O) {
		cc = b6
		ar = O
		goto aS
	}
	D = b6
	E = O
aT:
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(dz)
	ca = 4
	dA = *(*int32)(unsafe.Add(a, uint32(E+ca)))
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(dA)
	dB = *(*int32)(unsafe.Add(a, uint32(E+8)))
	*(*uint8)(unsafe.Add(a, uint32(D+2))) = uint8(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*uint8)(unsafe.Add(a, uint32(D+3))) = uint8(dC)
	cb = D + ca
	aq = E + 16
	if uint32(aq) < uint32(b9) {
		D = cb
		E = aq
		goto aT
	}
	cc = cb
	ar = aq
aS:
	if uint32(b8) <= uint32(ar) {
		goto a
	}
	as = cc
	at = ar
aU:
	dD = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(dD)
	cd = at + 4
	if uint32(cd) < uint32(b8) {
		as = as + 1
		at = cd
		goto aU
	}
	goto a
az:
	dq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bQ = dq
	goto aC
aA:
	bP = 20
	goto aB
aD:
	dr = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bS = dr
	goto aG
aE:
	bR = 20
	goto aF
l:
	if p == 0 {
		goto aV
	}
	if k&64 != 0 {
		goto aW
	}
	ce = 28
aX:
	cf = b + ce
aY:
	cg = 0
	if o == cg {
		goto aZ
	}
	if i&64 != 0 {
		goto a0
	}
	ch = 28
a1:
	ci = l0 + ch
a2:
	cj = cf + cg
	ck = 2
	P = ci + 0
	cl = P + c<<(uint(ck)%32)
	cm = P + c&1073741820<<(uint(ck)%32)
	if uint32(cm) <= uint32(P) {
		cq = cj
		av = P
		goto a3
	}
	F = cj
	G = P
a4:
	dG = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(dG)
	cn = 4
	dH = *(*int32)(unsafe.Add(a, uint32(G+cn)))
	*(*uint16)(unsafe.Add(a, uint32(F+2))) = uint16(dH)
	co = 8
	dI = *(*int32)(unsafe.Add(a, uint32(G+co)))
	*(*uint16)(unsafe.Add(a, uint32(F+cn))) = uint16(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*uint16)(unsafe.Add(a, uint32(F+6))) = uint16(dJ)
	cp = F + co
	au = G + 16
	if uint32(au) < uint32(cm) {
		F = cp
		G = au
		goto a4
	}
	cq = cp
	av = au
a3:
	if uint32(cl) <= uint32(av) {
		goto a
	}
	aw = cq
	ax = av
a5:
	dK = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(dK)
	cr = ax + 4
	if uint32(cr) < uint32(cl) {
		aw = aw + 2
		ax = cr
		goto a5
	}
	goto a
aK:
	dx = *(*int32)(unsafe.Add(a, uint32(b+28)))
	b3 = dx
	goto aN
aL:
	b2 = 20
	goto aM
aO:
	dy = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b5 = dy
	goto aR
aP:
	b4 = 20
	goto aQ
aV:
	dE = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cf = dE
	goto aY
aW:
	ce = 20
	goto aX
aZ:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ci = dF
	goto a2
a0:
	ch = 20
	goto a1
w:
	cv = 96
	if H&cv == cv {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ay == 0 {
		goto f
	}
	if H&32 == 0 {
		goto a6
	}
	cw = l0 + T
a7:
	if ay == cw {
		goto f
	}
	Fn2582(m, ay)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 0
f:
	cx = *(*int32)(unsafe.Add(a, _consts[83]))
	if cx == 0 {
		goto a8
	}
	dP = *(*int32)(unsafe.Add(a, _consts[84]))
	dQ = m.T0[cx].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, dP)
	a = m.M
a8:
	l = Fn2591(m, l0, T+cu*(l1+1))
	a = m.M
	if l != 0 {
		goto a9
	}
	Fn2387(m, l0)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, _consts[3]))
	dS = Fn1228(m, dR)
	a = m.M
	return 0
u:
	T = 20
	goto v
a6:
	dO = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cw = dO
	goto a7
a9:
	Fn2387(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = l1
	az = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if az&32 == 0 {
		goto ba
	}
	if az&64 != 0 {
		goto bb
	}
	cy = 28
bc:
	U = l + cy
bd:
	switch int32(uint32(az)>>2)&7 + -1 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(U+l1<<2))) = 0
	aA = l
	goto d
ba:
	dT = *(*int32)(unsafe.Add(a, uint32(l+28)))
	U = dT
	goto bd
bb:
	cy = 20
	goto bc
bf:
	dV = 0
	*(*uint16)(unsafe.Add(a, uint32(U+l1<<1))) = uint16(dV)
	return l
be:
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(U+l1))) = uint8(dU)
	return l
}
func Fn3540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, t, c1, c2, aN, aO, c3, aP, aQ, aR, aS, aT, aU, aV, O, aW int32
	var aX, c4, aY, aa, aZ, c5, a0, a1, P, d, a2, q, a3, c6, c7, a4 int32
	var a5, a6, a7, a8, ab, l, u, a9, ac, ba, bb, bc, ad, Q, X, Y int32
	var Z, v, c8, c9, da, e, db, bd, be, dc, dd, ae, de, df, dg, dh int32
	var b, af, bf, di, f, bg, bh, ag, bi, bj, ah, bk, w, ai, dj, bl int32
	var aj, bm, ak, bn, bo, al, bp, am, bq, c, x, n, r, br, dk, bs int32
	var bt, g, o, y, s, bu, dl, bv, bw, dm, bx, dn, by, bz, do, an int32
	var bA, R, bB, bC, z, A, dp, bD, dq, bE, dr, ds, bF, ao, ap, B int32
	var bG, bH, aq, ar, bI, dt, bJ, bK, bL, bM, bN, h, i, du, bO, dv int32
	var bP, dw, bQ, dx, bR, dy, dz, dA, dB, bS, bT, dC, bU, bV, dD, as int32
	var bW, S, bX, bY, C, D, dE, bZ, dF, dG, dH, b0, at, au, E, b1 int32
	var b2, av, aw, b3, dI, b4, b5, b6, b7, b8, j, k, dJ, b9, dK, ca int32
	var dL, dM, dN, dO, dP, dQ, cb, cc, dR, cd, ce, dS, cf, cg, ch, T int32
	var ci, cj, F, G, dT, ck, dU, cl, dV, dW, cm, ax, cn, ay, az, aA int32
	var dX, co, cp, dY, cq, cr, dZ, cs, ct, cu, U, cv, cw, H, I, d0 int32
	var cx, d1, cy, d2, d3, cz, aB, cA, aC, aD, aE, d4, cB, cC, d5, cD int32
	var cE, d6, cF, cG, cH, V, cI, cJ, J, K, d7, cK, d8, d9, ea, cL int32
	var aF, cM, aG, aH, aI, eb, cN, cO, ec, cP, cQ, ed, cR, cS, cT, W int32
	var cU, cV, L, N, ee, cW, ef, cX, eg, eh, cY, aJ, cZ, aK, aL, aM int32
	var ei, c0 int32
	_, _, _ = c1, c2, dm
	p = l3
	t = 0
	c1 = base.B2i32(t < l2)
	c2 = base.B2i32(t < l1)
	if t < l1 {
		goto g
	}
	if t < l2 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aN != 19646544 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO <= 1073741823 {
		goto p
	}
	P = l0
e:
	return P
g:
	if t < l1 {
		goto q
	}
	d = 0
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a2^2147483647 < d {
		goto s
	}
	if t < l2 {
		goto t
	}
	q = 0
u:
	a3 = a2 + d
	if q <= a3^2147483647 {
		goto v
	}
s:
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, c7, 16876386)
	a = m.M
	return c6
o:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if c3&16 != 0 {
		goto w
	}
	Fn4503(m, 16937790, 2441)
	a = m.M
	P = 0
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO + 1
	P = l0
	goto e
w:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aQ&64 != 0 {
		aV = 127
		goto x
	}
	aR = 2
	aS = int32(uint32(aQ)>>(uint(aR)%32)) & 7
	if aS == aR {
		goto y
	}
	aT = 1114111
z:
	if aS == 1 {
		goto A
	}
	aU = aT
B:
	aV = aU
x:
	O = Fn3297(m, aP, aV)
	a = m.M
	if O != 0 {
		goto C
	}
	P = 0
	goto e
y:
	aT = 65535
	goto z
A:
	aU = 255
	goto B
C:
	aW = *(*int32)(unsafe.Add(a, uint32(O+16)))
	if aW&32 == 0 {
		goto D
	}
	if aW&64 != 0 {
		goto E
	}
	aX = 28
F:
	aY = O + aX
G:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aa&32 == 0 {
		goto H
	}
	if aa&64 != 0 {
		goto I
	}
	aZ = 28
J:
	a0 = l0 + aZ
K:
	a1 = int32(uint32(aa)>>2) & 7 * aP
	if a1 == 0 {
		goto L
	}
	base.MemoryCopy(m, aY, a0, a1)
L:
	P = O
	goto e
D:
	c4 = *(*int32)(unsafe.Add(a, uint32(O+28)))
	aY = c4
	goto G
E:
	aX = 20
	goto F
H:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	a0 = c5
	goto K
I:
	aZ = 20
	goto J
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if a4&64 != 0 {
		ab = 127
		goto M
	}
	a5 = 2
	a6 = int32(uint32(a4)>>(uint(a5)%32)) & 7
	if a6 == a5 {
		goto N
	}
	a7 = 1114111
O:
	if a6 == 1 {
		goto P
	}
	a8 = a7
Q:
	ab = a8
M:
	l = a3 + q
	if uint32(p) < uint32(ab) {
		goto R
	}
	u = p
S:
	if l != 0 {
		goto T
	}
	b = 19697544
b:
	if b != 0 {
		goto U
	}
	return 0
q:
	d = l1
	goto r
t:
	q = l2
	goto u
N:
	a7 = 65535
	goto O
P:
	a8 = 255
	goto Q
U:
	af = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if af&32 == 0 {
		goto V
	}
	if af&64 != 0 {
		goto W
	}
	bf = 28
X:
	f = b + bf
Y:
	bg = int32(uint32(af)>>2) & 7
	if l1 < 1 {
		goto c
	}
	switch bg + -1 {
	default:
	case 1:
		goto Z
	case 2:
		goto h
	case 3:
		goto aa
	}
	if d == 0 {
		goto c
	}
	base.MemoryFill(m, f, p, d)
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l2 < 1 {
		c = w
		goto d
	}
	ai = w + d
	switch bg + -1 {
	default:
	case 1:
		goto ab
	case 2:
		goto h
	case 3:
		goto ac
	}
	if q == 0 {
		goto ad
	}
	base.MemoryFill(m, f+ai, p, q)
ad:
	dj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = dj
d:
	x = 0
	if c == x {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = n & 32
	if r == 0 {
		goto ae
	}
	if n&64 != 0 {
		goto af
	}
	br = 28
ag:
	bs = l0 + br
ah:
	bt = 7
	g = int32(uint32(n)>>2) & bt
	o = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = int32(uint32(o)>>2) & bt
	s = o & 32
	if s == 0 {
		goto ai
	}
	if o&64 != 0 {
		goto aj
	}
	bu = 28
ak:
	bv = b + bu
al:
	if g != y {
		goto am
	}
	bw = g * c
	if bw == 0 {
		goto i
	}
	base.MemoryCopy(m, bv+g*d, bs+g*x, bw)
i:
	return b
R:
	u = ab
	goto S
T:
	if 128 <= uint32(u) {
		goto an
	}
	a9 = 1
	Q = 20
	X = a9
	Y = 0
	Z = 64
	v = a9
f:
	if -1 < l {
		goto ao
	}
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, c9, 16782917)
	a = m.M
	b = c8
	goto b
ap:
	dg = 0
	dh = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, dh, 16782867)
	a = m.M
	b = dg
	goto b
an:
	ac = 28
	if !(256 <= uint32(u)) {
		ba = 1
		bb = 0
		Q = ac
		X = ba
		Y = bb
		Z = bb
		v = ba
		goto f
	}
	if !(65536 <= uint32(u)) {
		bc = 0
		Q = ac
		X = bc
		Y = 1
		Z = bc
		v = 2
		goto f
	}
	if 1114112 <= uint32(u) {
		goto ap
	}
	ad = 0
	Q = ac
	X = ad
	Y = ad
	Z = ad
	v = 4
	goto f
ao:
	if !(uint32(l) < uint32(int32(uint32(Q^2147483647)>>(uint(base.I32_ctz(v))%32)))) {
		da = Fn4493(m)
		a = m.M
		b = da
		goto b
	}
	e = Fn2589(m, Q+v*(l+1))
	a = m.M
	if e == 0 {
		db = Fn4493(m)
		a = m.M
		b = db
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19646544
	bd = *(*int32)(unsafe.Add(a, _consts[82]))
	if 1073741823 < bd {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = bd + 1
aq:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l
	be = e + 16
	dc = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = dc&-256 | v<<2 | Z | 32
	if !(127 < uint32(u)) {
		dd = 0
		*(*uint8)(unsafe.Add(a, uint32(e+20+l))) = uint8(dd)
		b = e
		goto b
	}
	ae = e + 28
	if X != 0 {
		de = 0
		*(*uint8)(unsafe.Add(a, uint32(ae+l))) = uint8(de)
		*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
		b = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	if Y != 0 {
		df = 0
		*(*uint16)(unsafe.Add(a, uint32(ae+l<<1))) = uint16(df)
		b = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ae+l<<2))) = 0
	b = e
	goto b
V:
	di = *(*int32)(unsafe.Add(a, uint32(b+28)))
	f = di
	goto Y
W:
	bf = 20
	goto X
h:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bj = f + d<<2
	if uint32(bj) <= uint32(f) {
		goto c
	}
	ah = f
ar:
	*(*int32)(unsafe.Add(a, uint32(ah))) = p
	bk = ah + 4
	if uint32(bk) < uint32(bj) {
		ah = bk
		goto ar
	}
	goto c
Z:
	bh = f + d<<1
	if uint32(bh) <= uint32(f) {
		goto c
	}
	ag = f
as:
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(p)
	bi = ag + 2
	if uint32(bi) < uint32(bh) {
		ag = bi
		goto as
	}
	goto c
ac:
	bo = 2
	al = f + ai<<(uint(bo)%32)
	bp = al + q<<(uint(bo)%32)
	if uint32(bp) <= uint32(al) {
		c = w
		goto d
	}
	am = al
at:
	*(*int32)(unsafe.Add(a, uint32(am))) = p
	bq = am + 4
	if uint32(bq) < uint32(bp) {
		am = bq
		goto at
	}
	c = w
	goto d
ab:
	bl = 1
	aj = f + ai<<(uint(bl)%32)
	bm = aj + q<<(uint(bl)%32)
	if uint32(bm) <= uint32(aj) {
		c = w
		goto d
	}
	ak = aj
au:
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(p)
	bn = ak + 2
	if uint32(bn) < uint32(bm) {
		ak = bn
		goto au
	}
	c = w
	goto d
a:
	goto i
ae:
	dk = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bs = dk
	goto ah
af:
	br = 20
	goto ag
ai:
	dl = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bv = dl
	goto al
aj:
	bu = 20
	goto ak
am:
	dm = base.B2i32(g != 1)
	if g != 1 {
		goto j
	}
	if y != 2 {
		goto j
	}
	if s == 0 {
		goto av
	}
	if o&64 != 0 {
		goto aw
	}
	bx = 28
ax:
	by = b + bx
ay:
	if r == 0 {
		goto az
	}
	if n&64 != 0 {
		goto aA
	}
	bz = 28
aB:
	an = l0 + bz
aC:
	bA = by + d<<1
	R = an + x
	bB = R + c
	bC = R + c&-4
	if uint32(bC) <= uint32(R) {
		ap = bA
		B = R
		goto aD
	}
	z = bA
	A = R
aE:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(dp)
	bD = 2
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	*(*uint16)(unsafe.Add(a, uint32(z+bD))) = uint16(dq)
	bE = 4
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(A+bD))))
	*(*uint16)(unsafe.Add(a, uint32(z+bE))) = uint16(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(A+3))))
	*(*uint16)(unsafe.Add(a, uint32(z+6))) = uint16(ds)
	bF = z + 8
	ao = A + bE
	if uint32(ao) < uint32(bC) {
		z = bF
		A = ao
		goto aE
	}
	ap = bF
	B = ao
aD:
	if uint32(bB) <= uint32(B) {
		goto a
	}
	bG = c + x + an
	bH = (bG - B) & 7
	if bH != 0 {
		goto aF
	}
	bM = B
	bN = ap
aG:
	if 4294967288 < uint32(B-bG) {
		goto a
	}
	h = bM
	i = bN
aH:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(du)
	bO = 2
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*uint16)(unsafe.Add(a, uint32(i+bO))) = uint16(dv)
	bP = 4
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(h+bO))))
	*(*uint16)(unsafe.Add(a, uint32(i+bP))) = uint16(dw)
	bQ = 6
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*uint16)(unsafe.Add(a, uint32(i+bQ))) = uint16(dx)
	bR = 8
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(h+bP))))
	*(*uint16)(unsafe.Add(a, uint32(i+bR))) = uint16(dy)
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	*(*uint16)(unsafe.Add(a, uint32(i+10))) = uint16(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(h+bQ))))
	*(*uint16)(unsafe.Add(a, uint32(i+12))) = uint16(dA)
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	*(*uint16)(unsafe.Add(a, uint32(i+14))) = uint16(dB)
	bS = h + bR
	if uint32(bS) < uint32(bB) {
		h = bS
		i = i + 16
		goto aH
	}
	goto a
j:
	if g != 1 {
		goto k
	}
	if y != 4 {
		goto k
	}
	if s == 0 {
		goto aI
	}
	if o&64 != 0 {
		goto aJ
	}
	bT = 28
aK:
	bU = b + bT
aL:
	if r == 0 {
		goto aM
	}
	if n&64 != 0 {
		goto aN
	}
	bV = 28
aO:
	as = l0 + bV
aP:
	bW = bU + d<<2
	S = as + x
	bX = S + c
	bY = S + c&-4
	if uint32(bY) <= uint32(S) {
		au = bW
		E = S
		goto aQ
	}
	C = bW
	D = S
aR:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*int32)(unsafe.Add(a, uint32(C))) = dE
	bZ = 4
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	*(*int32)(unsafe.Add(a, uint32(C+bZ))) = dF
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = dG
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(D+3))))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = dH
	b0 = C + 16
	at = D + bZ
	if uint32(at) < uint32(bY) {
		C = b0
		D = at
		goto aR
	}
	au = b0
	E = at
aQ:
	if uint32(bX) <= uint32(E) {
		goto a
	}
	b1 = c + x + as
	b2 = (b1 - E) & 7
	if b2 != 0 {
		goto aS
	}
	b7 = E
	b8 = au
aT:
	if 4294967288 < uint32(E-b1) {
		goto a
	}
	j = b7
	k = b8
aU:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(k))) = dJ
	b9 = 4
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	*(*int32)(unsafe.Add(a, uint32(k+b9))) = dK
	ca = 8
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	*(*int32)(unsafe.Add(a, uint32(k+ca))) = dL
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = dM
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(j+b9))))
	*(*int32)(unsafe.Add(a, uint32(k+16))) = dN
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	*(*int32)(unsafe.Add(a, uint32(k+20))) = dO
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(j+6))))
	*(*int32)(unsafe.Add(a, uint32(k+24))) = dP
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	*(*int32)(unsafe.Add(a, uint32(k+28))) = dQ
	cb = j + ca
	if uint32(cb) < uint32(bX) {
		j = cb
		k = k + 32
		goto aU
	}
	goto a
av:
	dn = *(*int32)(unsafe.Add(a, uint32(b+28)))
	by = dn
	goto ay
aw:
	bx = 20
	goto ax
az:
	do = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	an = do
	goto aC
aA:
	bz = 20
	goto aB
aF:
	aq = B
	ar = ap
	bI = bH
aV:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(dt)
	bJ = ar + 2
	bK = aq + 1
	bL = bI + -1
	if bL != 0 {
		aq = bK
		ar = bJ
		bI = bL
		goto aV
	}
	bM = bK
	bN = bJ
	goto aG
k:
	if g != 2 {
		goto l
	}
	if y != 4 {
		goto l
	}
	if s == 0 {
		goto aW
	}
	if o&64 != 0 {
		goto aX
	}
	cc = 28
aY:
	cd = b + cc
aZ:
	if r == 0 {
		goto a0
	}
	if n&64 != 0 {
		goto a1
	}
	ce = 28
a2:
	cf = l0 + ce
a3:
	cg = cd + d<<2
	ch = 1
	T = cf + 0
	ci = T + c<<(uint(ch)%32)
	cj = T + c&2147483644<<(uint(ch)%32)
	if uint32(cj) <= uint32(T) {
		cn = cg
		ay = T
		goto a4
	}
	F = cg
	G = T
a5:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	ck = 4
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(G+2))))
	*(*int32)(unsafe.Add(a, uint32(F+ck))) = dU
	cl = 8
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(G+ck))))
	*(*int32)(unsafe.Add(a, uint32(F+cl))) = dV
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(G+6))))
	*(*int32)(unsafe.Add(a, uint32(F+12))) = dW
	cm = F + 16
	ax = G + cl
	if uint32(ax) < uint32(cj) {
		F = cm
		G = ax
		goto a5
	}
	cn = cm
	ay = ax
a4:
	if uint32(ci) <= uint32(ay) {
		goto a
	}
	az = cn
	aA = ay
a6:
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	*(*int32)(unsafe.Add(a, uint32(az))) = dX
	co = aA + 2
	if uint32(co) < uint32(ci) {
		az = az + 4
		aA = co
		goto a6
	}
	goto a
aI:
	dC = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bU = dC
	goto aL
aJ:
	bT = 20
	goto aK
aM:
	dD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	as = dD
	goto aP
aN:
	bV = 20
	goto aO
aS:
	av = E
	aw = au
	b3 = b2
a7:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dI
	b4 = aw + 4
	b5 = av + 1
	b6 = b3 + -1
	if b6 != 0 {
		av = b5
		aw = b4
		b3 = b6
		goto a7
	}
	b7 = b5
	b8 = b4
	goto aT
l:
	if g != 2 {
		goto m
	}
	if y != 1 {
		goto m
	}
	if s == 0 {
		goto a8
	}
	if o&64 != 0 {
		goto a9
	}
	cp = 28
ba:
	cq = b + cp
bb:
	if r == 0 {
		goto bc
	}
	if n&64 != 0 {
		goto bd
	}
	cr = 28
be:
	cs = l0 + cr
bf:
	ct = cq + d
	cu = 1
	U = cs + 0
	cv = U + c<<(uint(cu)%32)
	cw = U + c&2147483644<<(uint(cu)%32)
	if uint32(cw) <= uint32(U) {
		cA = ct
		aC = U
		goto bg
	}
	H = ct
	I = U
bh:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(d0)
	cx = 2
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(I+cx))))
	*(*uint8)(unsafe.Add(a, uint32(H+1))) = uint8(d1)
	cy = 4
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(I+cy))))
	*(*uint8)(unsafe.Add(a, uint32(H+cx))) = uint8(d2)
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(I+6))))
	*(*uint8)(unsafe.Add(a, uint32(H+3))) = uint8(d3)
	cz = H + cy
	aB = I + 8
	if uint32(aB) < uint32(cw) {
		H = cz
		I = aB
		goto bh
	}
	cA = cz
	aC = aB
bg:
	if uint32(cv) <= uint32(aC) {
		goto a
	}
	aD = cA
	aE = aC
bi:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(d4)
	cB = aE + 2
	if uint32(cB) < uint32(cv) {
		aD = aD + 1
		aE = cB
		goto bi
	}
	goto a
aW:
	dR = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cd = dR
	goto aZ
aX:
	cc = 20
	goto aY
a0:
	dS = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cf = dS
	goto a3
a1:
	ce = 20
	goto a2
m:
	if g != 4 {
		goto n
	}
	if y != 1 {
		goto n
	}
	if s == 0 {
		goto bj
	}
	if o&64 != 0 {
		goto bk
	}
	cC = 28
bl:
	cD = b + cC
bm:
	if r == 0 {
		goto bn
	}
	if n&64 != 0 {
		goto bo
	}
	cE = 28
bp:
	cF = l0 + cE
bq:
	cG = cD + d
	cH = 2
	V = cF + 0
	cI = V + c<<(uint(cH)%32)
	cJ = V + c&1073741820<<(uint(cH)%32)
	if uint32(cJ) <= uint32(V) {
		cM = cG
		aG = V
		goto br
	}
	J = cG
	K = V
bs:
	d7 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(d7)
	cK = 4
	d8 = *(*int32)(unsafe.Add(a, uint32(K+cK)))
	*(*uint8)(unsafe.Add(a, uint32(J+1))) = uint8(d8)
	d9 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	*(*uint8)(unsafe.Add(a, uint32(J+2))) = uint8(d9)
	ea = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*uint8)(unsafe.Add(a, uint32(J+3))) = uint8(ea)
	cL = J + cK
	aF = K + 16
	if uint32(aF) < uint32(cJ) {
		J = cL
		K = aF
		goto bs
	}
	cM = cL
	aG = aF
br:
	if uint32(cI) <= uint32(aG) {
		goto a
	}
	aH = cM
	aI = aG
bt:
	eb = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(eb)
	cN = aI + 4
	if uint32(cN) < uint32(cI) {
		aH = aH + 1
		aI = cN
		goto bt
	}
	goto a
a8:
	dY = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cq = dY
	goto bb
a9:
	cp = 20
	goto ba
bc:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cs = dZ
	goto bf
bd:
	cr = 20
	goto be
n:
	if s == 0 {
		goto bu
	}
	if o&64 != 0 {
		goto bv
	}
	cO = 28
bw:
	cP = b + cO
bx:
	if r == 0 {
		goto by
	}
	if n&64 != 0 {
		goto bz
	}
	cQ = 28
bA:
	cR = l0 + cQ
bB:
	cS = cP + d<<1
	cT = 2
	W = cR + 0
	cU = W + c<<(uint(cT)%32)
	cV = W + c&1073741820<<(uint(cT)%32)
	if uint32(cV) <= uint32(W) {
		cZ = cS
		aK = W
		goto bC
	}
	L = cS
	N = W
bD:
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(ee)
	cW = 4
	ef = *(*int32)(unsafe.Add(a, uint32(N+cW)))
	*(*uint16)(unsafe.Add(a, uint32(L+2))) = uint16(ef)
	cX = 8
	eg = *(*int32)(unsafe.Add(a, uint32(N+cX)))
	*(*uint16)(unsafe.Add(a, uint32(L+cW))) = uint16(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*uint16)(unsafe.Add(a, uint32(L+6))) = uint16(eh)
	cY = L + cX
	aJ = N + 16
	if uint32(aJ) < uint32(cV) {
		L = cY
		N = aJ
		goto bD
	}
	cZ = cY
	aK = aJ
bC:
	if uint32(cU) <= uint32(aK) {
		goto a
	}
	aL = cZ
	aM = aK
bE:
	ei = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(ei)
	c0 = aM + 4
	if uint32(c0) < uint32(cU) {
		aL = aL + 2
		aM = c0
		goto bE
	}
	goto a
bj:
	d5 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cD = d5
	goto bm
bk:
	cC = 20
	goto bl
bn:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cF = d6
	goto bq
bo:
	cE = 20
	goto bp
bu:
	ec = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cP = ec
	goto bx
bv:
	cO = 20
	goto bw
by:
	ed = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cR = ed
	goto bB
bz:
	cQ = 20
	goto bA
}
func Fn3854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, ap, b, i, B, aq, n, C, ar, as, at, au, av, t, aw int32
	var ax, D, ay, az, u, e, aA, j, aB, aC, E, F, aD, k, aE, aF int32
	var G, H, v, f, I, o, p, aG, aH, J, c, K, L, N, aI, O int32
	var P, Q, R, S, w, T, aJ, U, aK, d, q, V, aL, aM, W, X int32
	var Y, aN, Z, aa, ab, r, s, aO, aP, ac, g, ad, ae, af, ag, x int32
	var ah, aQ, ai, aR, y, h, aS, aT, aj, ak, l, al, am, an, ao int32
	_, _ = au, ay
	if l1 == 0 {
		return 19619644
	}
	z = 16855291
	A = 0
	ap = m.G0
	b = ap - 112
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(i+788)))
	if uint32(B) <= uint32(b) {
		t = A
		goto e
	}
	if uint32(b) < uint32(B+-16384) {
		t = A
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if uint32(b) < uint32(aq) {
		goto l
	}
	n = i + 44
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	ar = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	as = base.I32_div_s(ar-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int32)(unsafe.Add(a, _consts[9]))
	au = Fn4459(m, i, at, 16832682, b+16)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = av + -1
m:
	t = base.B2i32(C == 0)
e:
	m.G0 = b + 112
	if t != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+836)))
	u = 0
	e = Fn2865(m, az, u, u)
	a = m.M
	if e == u {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn3862(m, l0, aA)
	a = m.M
	if j == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+884)))
	aC = Fn2355(m, e, aB, j)
	a = m.M
	if aC == -1 {
		l = j
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto f
	}
	Fn2323(m, j)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = Fn3825(m, l0, aD)
	a = m.M
	if k == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+748)))
	aF = Fn2355(m, e, aE, k)
	a = m.M
	if aF == -1 {
		l = k
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto g
	}
	Fn2323(m, k)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if v == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < f {
		goto o
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	d = 0
h:
	if d == 0 {
		goto a
	}
	if f < 1 {
		h = d
		goto d
	}
	q = 0
	V = f
p:
	aL = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+q)))
	W = Fn3822(m, l0, aM)
	a = m.M
	if W != 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	return 0
l:
	aw = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	ax = base.I32_div_s(aw-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	D = b + 32
	ay = Fn9512(m, D, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto a
	}
	Fn2323(m, l)
	a = m.M
	goto a
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	aT = Fn2355(m, e, aS, h)
	a = m.M
	if aT == -1 {
		l = h
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto i
	}
	Fn2323(m, h)
	a = m.M
i:
	return e
n:
	aa = 0
	ab = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	if s == ab {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86]))) = aP + -1
	Fn2386(m, s)
	a = m.M
	g = s
s:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+3836)))
	af = ae + 4
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	x = g + -8
	*(*int32)(unsafe.Add(a, uint32(ag))) = x
	ah = g + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag | aQ&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aa
	*(*int32)(unsafe.Add(a, uint32(g+8))) = aa
	ai = ad + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = x
	y = g
t:
	if y == 0 {
		goto a
	}
	h = y
	goto d
o:
	I = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	if p == I {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85]))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86]))) = aH + -1
	Fn2386(m, p)
	a = m.M
	c = p
v:
	if f != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
x:
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	w = c + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = w
	T = c + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | aJ&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	U = P + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = w
	d = c
	goto h
j:
	d = O
	goto h
u:
	J = Fn4588(m, 19608672)
	a = m.M
	if J == 0 {
		O = I
		goto j
	}
	c = J
	goto v
w:
	K = Fn2580(m, f, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = K
	if K != 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto k
	}
	Fn2323(m, c)
	a = m.M
k:
	aI = Fn4493(m)
	a = m.M
	O = aI
	goto j
q:
	aN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(aN+q))) = W
	Z = V + -1
	if Z != 0 {
		q = q + 4
		V = Z
		goto p
	}
	h = d
	goto d
y:
	y = ab
	goto t
r:
	ac = Fn4588(m, 19608672)
	a = m.M
	if ac == 0 {
		goto y
	}
	g = ac
	goto s
}
func Fn3906(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, i, e, f, o, p, N, c, h, q, O, j, r, P, Q, R int32
	var S, T, l, U, V, s, W, d, t, g, X, u, v, w, x, y int32
	var z, A, n, Y, B, Z, C, aa, ab, ac, D, E, F, ad, G, ae int32
	var H, af, I, k, J, K, b int32
	_, _, _ = S, W, ad
	L = m.G0
	i = L - 16
	m.G0 = i
	e = 1
	if l0 == 19619644 {
		b = e
		goto a
	}
	if l0 == 19635908 {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 19575216 {
		b = e
		goto a
	}
	if f == 19646544 {
		b = e
		goto a
	}
	if f == 19571784 {
		b = e
		goto a
	}
	if f == 19579228 {
		b = e
		goto a
	}
	if f == 19610276 {
		b = e
		goto a
	}
	if f == 19603868 {
		b = e
		goto a
	}
	if f == 19637168 {
		goto g
	}
	if f != 19635216 {
		goto h
	}
g:
	o = 16861844
	p = 0
	N = m.G0
	c = N - 112
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(h+788)))
	if uint32(q) <= uint32(c) {
		l = p
		goto b
	}
	if uint32(c) < uint32(q+-16384) {
		l = p
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if uint32(c) < uint32(O) {
		goto i
	}
	j = h + 44
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if r != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	P = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	Q = base.I32_div_s(P-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = Fn4459(m, h, R, 16832682, c+16)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = T + -1
j:
	l = base.B2i32(r == 0)
b:
	m.G0 = c + 112
	if l == 0 {
		goto k
	}
	b = 0
a:
	m.G0 = i + 16
	return b
c:
	G = 0
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if H == G {
		I = G
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = af
l:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if I == 0 {
		goto m
	}
	if k <= 1073741823 {
		goto n
	}
	b = 0
	goto a
h:
	n = 0
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if B == n {
		C = n
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = Z
o:
	if C != 0 {
		b = n
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	E = Fn9547(m, D, 46)
	a = m.M
	if E != 0 {
		goto p
	}
	F = D
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	ad = Fn4454(m, ab, 16834806, i)
	a = m.M
	b = aa
	goto a
k:
	d = Fn591(m, l0)
	a = m.M
	if d != 0 {
		goto r
	}
	b = 0
	goto a
i:
	U = *(*int32)(unsafe.Add(a, uint32(h+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	V = base.I32_div_s(U-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	s = c + 32
	W = Fn9512(m, s, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	t = Fn592(m, d)
	a = m.M
	if t == 0 {
		goto c
	}
	g = t
s:
	X = Fn3906(m, g)
	a = m.M
	if X != 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w <= 1073741823 {
		goto u
	}
	b = 0
	goto a
t:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	A = Fn592(m, d)
	a = m.M
	if A != 0 {
		g = A
		goto s
	}
	goto c
u:
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		b = 0
		goto a
	}
	Fn2323(m, g)
	a = m.M
	b = 0
	goto a
p:
	F = E + 1
	goto q
m:
	if 1073741823 < k {
		goto f
	}
	K = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	b = e
	goto a
n:
	J = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		b = 0
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = 0
	goto a
}
func Fn4117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, f, d, aq, ar, l, n, as, at, w, x, q, h, y, z, A int32
	var B, C, r, D, au, E, av, b, F, G, aw, ax, H, ay, s, I int32
	var J, az, aA, c, K, aB, aC, aD, i, L, N, O, P, Q, R, S int32
	var aE, T, U, V, aF, t, aG, W, g, j, aH, X, Y, aI, aJ, Z int32
	var o, aa, ab, u, ac, e, aK, v, ad, p, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, k int32
	ap = m.G0
	f = ap - 16
	m.G0 = f
	if l3 != 0 {
		goto o
	}
	d = 1
p:
	if d != 0 {
		goto q
	}
	b = 19731580
e:
	if b == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l0
	if l3 == 0 {
		goto f
	}
	G = Fn9540(m, l3)
	a = m.M
	if -1 < G {
		goto s
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ax, 16876201)
	a = m.M
	s = aw
t:
	if s != 0 {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J == 0 {
		goto g
	}
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ak {
		k = 0
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	am = 0
	if al != 0 {
		k = am
		goto c
	}
	an = l1
	ao = am
v:
	Fn2323(m, an)
	a = m.M
	k = ao
c:
	m.G0 = f + 16
	return k
o:
	d = 2
	goto p
q:
	if !(-1 < d) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto e
	}
	if 20 < uint32(d) {
		goto w
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	l = ar + d<<3
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	if n == aq {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30]))) = at + -1
	Fn2386(m, n)
	a = m.M
	q = n
x:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	h = q
y:
	y = d << 2
	if y == 0 {
		goto z
	}
	base.MemoryFill(m, h+16, int32(0), y)
z:
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	r = h + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = r
	D = h + -4
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | au&3
	E = z + 3824
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	b = h
	goto e
i:
	b = 0
	goto e
A:
	x = Fn4493(m)
	a = m.M
	if x != 0 {
		h = x
		goto y
	}
	goto i
h:
	w = Fn4590(m, 19637168, d)
	a = m.M
	if w != 0 {
		q = w
		goto x
	}
	goto i
w:
	if 536870907 < uint32(d) {
		goto A
	}
	goto h
g:
	Fn2323(m, b)
	a = m.M
	goto b
f:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	c = Fn900(m, aA, l1, b, az)
	a = m.M
	if c == 0 {
		goto B
	}
	K = 4
	aB = *(*int32)(unsafe.Add(a, uint32(c+K)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if aC&K == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aD != 2 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
C:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	if Q != 0 {
		goto l
	}
	Fn2323(m, l1)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		k = i
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S == 0 {
		an = c
		ao = i
		goto v
	}
	k = i
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = s
	goto f
s:
	H = 0
	ay = Fn3308(m, l3, G, 1, H, H)
	a = m.M
	s = ay
	goto t
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto b
	}
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = 16880858
	V = 0
	aF = m.G0
	t = aF - 16
	m.G0 = t
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	W = aG + 88
	g = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	if g == V {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f
	j = Fn3324(m, 16929651, f)
	a = m.M
	if j == 0 {
		goto m
	}
	aH = Fn1241(m, g, j)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto n
	}
	Fn2323(m, j)
	a = m.M
n:
	if aH < 0 {
		goto m
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = aJ + 88
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	if o == aI {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto a
	}
	Fn2323(m, o)
	a = m.M
a:
	m.G0 = t + 16
	goto d
j:
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aE, 17008298)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
	goto d
m:
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = u + 88
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(ac))) = g
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aK == 0 {
		goto D
	}
	v = u + 88
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	Fn1187(m, e, g)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	if p == ad {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto a
	}
	Fn2323(m, p)
	a = m.M
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(u+88))) = g
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
	goto a
}
func Fn4119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, au, g, e, av, aw, n, o, ax, ay, z, A, r, j, B, C int32
	var D, E, F, s, G, az, H, aA, b, I, J, aB, aC, K, aD, t int32
	var L, N, O, aE, aF, c, P, aG, u, aH, Q, h, k, aI, R, S int32
	var aJ, aK, T, p, U, V, v, W, f, aL, w, X, q, Y, Z, aa int32
	var ab, ac, aM, aN, aO, aP, ad, ae, l, af, ag, ah, ai, aj, ak, al int32
	var am, d, an, ao, x, ap, aq, ar, as, at, i int32
	y = 0
	au = m.G0
	g = au - 16
	m.G0 = g
	if l3 != 0 {
		goto m
	}
	e = 1
n:
	if e != 0 {
		goto o
	}
	b = 19731580
d:
	if b == 0 {
		d = y
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < I {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l0
	if l3 == 0 {
		goto e
	}
	J = Fn9540(m, l3)
	a = m.M
	if -1 < J {
		goto q
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aC, 16876201)
	a = m.M
	t = aB
r:
	if t != 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = y
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = 0
	if N != 0 {
		d = O
		goto b
	}
	am = O
t:
	Fn2323(m, b)
	a = m.M
	d = am
b:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao
	if ao != 0 {
		goto f
	}
	Fn2323(m, l1)
	a = m.M
f:
	x = 0
	if d == x {
		i = x
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		i = x
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	ar = 0
	if aq != 0 {
		i = ar
		goto c
	}
	as = ar
	at = d
u:
	Fn2323(m, at)
	a = m.M
	i = as
c:
	m.G0 = g + 16
	return i
m:
	e = 2
	goto n
o:
	if !(-1 < e) {
		Fn4503(m, 16937735, 40)
		a = m.M
		b = 0
		goto d
	}
	if 20 < uint32(e) {
		goto v
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	n = aw + e<<3
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	if o == av {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30]))) = ay + -1
	Fn2386(m, o)
	a = m.M
	r = o
w:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = -1
	j = r
x:
	B = e << 2
	if B == 0 {
		goto y
	}
	base.MemoryFill(m, j+16, int32(0), B)
y:
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	s = j + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	G = j + -4
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | az&3
	H = C + 3824
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = s
	b = j
	goto d
h:
	b = 0
	goto d
z:
	A = Fn4493(m)
	a = m.M
	if A != 0 {
		j = A
		goto x
	}
	goto h
g:
	z = Fn4590(m, 19637168, e)
	a = m.M
	if z != 0 {
		r = z
		goto w
	}
	goto h
v:
	if 536870907 < uint32(e) {
		goto z
	}
	goto g
e:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	c = Fn900(m, aF, l1, b, aE)
	a = m.M
	if c != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = 16880928
	P = 0
	aG = m.G0
	u = aG - 16
	m.G0 = u
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = aH + 88
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if h == P {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	k = Fn3324(m, 16929651, g)
	a = m.M
	if k == 0 {
		goto i
	}
	aI = Fn1241(m, h, k)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto j
	}
	Fn2323(m, k)
	a = m.M
j:
	if aI < 0 {
		goto i
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	T = aK + 88
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	if p == aJ {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto a
	}
	Fn2323(m, p)
	a = m.M
a:
	m.G0 = u + 16
B:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		d = c
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae == 0 {
		am = c
		goto t
	}
	d = c
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = t
	goto e
q:
	K = 0
	aD = Fn3308(m, l3, J, 1, K, K)
	a = m.M
	t = aD
	goto r
C:
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
D:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	if aj != 0 {
		goto l
	}
	Fn2323(m, l1)
	a = m.M
l:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		i = l
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		i = l
		goto c
	}
	as = l
	at = c
	goto u
A:
	ac = 4
	aM = *(*int32)(unsafe.Add(a, uint32(c+ac)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+87))))
	if aN&ac == 0 {
		goto E
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aO == 2 {
		goto C
	}
E:
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aP, 17008253)
	a = m.M
	goto B
i:
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	W = v + 88
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(W))) = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aL == 0 {
		goto F
	}
	w = v + 88
	X = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	Fn1187(m, f, h)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f
	if q == X {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto a
	}
	Fn2323(m, q)
	a = m.M
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(v+88))) = h
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
	goto a
}
func Fn4180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, A, f, bi, c, bj, bk, bl, bm, bn, aj, bo, bp, ak, bq int32
	var br, B, bs, C, o, bt, D, al, bu, am, g, an, E, F, bv, bw int32
	var ao, bx, ap, aq, r, G, by, p, bz, bA, bB, ar, as, H, bC, I int32
	var at, bD, au, h, av, J, K, bE, bF, aw, bG, ax, ay, s, L, az int32
	var aA, aB, bH, N, aC, bI, aD, i, aE, O, P, bJ, bK, aF, bL, aG int32
	var aH, t, Q, bM, bN, aI, bO, q, bP, R, aJ, bQ, aK, j, aL, S int32
	var T, bR, bS, aM, bT, aN, aO, u, U, bU, V, aP, W, aQ, bV, k int32
	var aR, X, Y, bW, bX, aS, bY, aT, aU, v, Z, bZ, aa, aV, b0, aW int32
	var l, aX, ab, ac, b1, b2, aY, b3, aZ, a0, w, ad, b4, x, b5, d int32
	var a1, y, a2, b6, a3, b7, ae, a4, a5, af, a6, b8, b9, a7, ca, cb int32
	var cc, z, a8, e, ag, cd, a9, ba, ce, ah, cf, cg, ch, ci, cj, ck int32
	var cl, cm, bb, bc, bd, ai int32
	var n, be, cn, bf, co, bg, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT int64
	bh = m.G0
	b = bh - 144
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 1
	A = -1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = m.G0
	c = bi - 80
	m.G0 = c
	bj = Fn4237(m, l0, l3, 6, l2, f, 0, b+96)
	a = m.M
	if bj == A {
		C = A
		goto e
	}
	bk = Fn4233(m, l0)
	a = m.M
	if bk < 0 {
		goto b
	}
	bl = Fn4266(m, l0)
	a = m.M
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+52))))
	if bm&3 == 0 {
		goto p
	}
	bn = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	be = -1
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = be
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = be
	cn = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cn
	aj = 0
	bo = Fn5004(m, bn, 32, aj, c+48)
	a = m.M
	if bo < aj {
		goto b
	}
	bp = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	bf = -1
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bf
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bf
	co = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = co
	ak = 0
	bq = Fn5004(m, bp, 29, ak, c+32)
	a = m.M
	if bq < ak {
		goto b
	}
p:
	br = Fn4261(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bg
	cp = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cp
	B = 0
	bs = Fn5004(m, br, 128, B, c+16)
	a = m.M
	if bs < B {
		goto b
	}
	C = B
e:
	m.G0 = c + 80
	if C == -1 {
		ai = A
		goto f
	}
	o = Fn1784(m, 2)
	a = m.M
	if o == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	D = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	cq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
	al = b + 80
	bu = m.G0
	am = 16
	g = bu - am
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	an = D + 8
	cs = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cs
	E = -1
	F = D + am
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	bw = Fn4148(m, g, bv+1)
	a = m.M
	if bw == E {
		G = E
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(D+12))) = bx
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = aq
	if aq == 0 {
		G = E
		goto g
	}
	r = ao + ap*44
	*(*int32)(unsafe.Add(a, uint32(r))) = 83
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 0
	ct = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(r+8))) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(r+16))) = cu
	G = 0
g:
	m.G0 = g + 16
	if G == -1 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	p = Fn4236(m, by, o, 1)
	a = m.M
	if p != 0 {
		goto q
	}
	H = -1
r:
	if 0 <= H {
		goto s
	}
	az = 1
t:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto h
	}
	Fn2323(m, o)
	a = m.M
h:
	if az != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	N = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	cA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cB
	aC = b + 48
	bI = m.G0
	aD = 16
	i = bI - aD
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	aE = N + 8
	cC = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cC
	O = -1
	P = N + aD
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	bK = Fn4148(m, i, bJ+1)
	a = m.M
	if bK == O {
		Q = O
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(N+12))) = bL
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	aH = aG + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aH
	if aH == 0 {
		Q = O
		goto i
	}
	t = aF + aG*44
	*(*int32)(unsafe.Add(a, uint32(t))) = 54
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 132
	cD = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(t+8))) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(t+16))) = cE
	Q = 0
i:
	m.G0 = i + 16
	if Q == -1 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+28)))
	aI = bN + 20
	bO = *(*int32)(unsafe.Add(a, uint32(aI)))
	q = bO + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = q
	if q == -1 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	R = *(*int32)(unsafe.Add(a, uint32(bP+28)))
	cF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cG
	aJ = b + 32
	bQ = m.G0
	aK = 16
	j = bQ - aK
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	aL = R + 8
	cH = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cH
	S = -1
	T = R + aK
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	bS = Fn4148(m, j, bR+1)
	a = m.M
	if bS == S {
		U = S
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(R+12))) = bT
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	if aO == 0 {
		U = S
		goto j
	}
	u = aM + aN*44
	*(*int32)(unsafe.Add(a, uint32(u))) = 99
	*(*int32)(unsafe.Add(a, uint32(u+4))) = q
	cI = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(u+8))) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(u+16))) = cJ
	U = 0
j:
	m.G0 = j + 16
	if U == -1 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	V = *(*int32)(unsafe.Add(a, uint32(bU+28)))
	cK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cL
	aP = 1
	W = 16
	aQ = b + W
	bV = m.G0
	k = bV - W
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	aR = V + 8
	cM = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(k))) = cM
	X = -1
	Y = V + W
	bW = *(*int32)(unsafe.Add(a, uint32(Y)))
	bX = Fn4148(m, k, bW+aP)
	a = m.M
	if bX == X {
		Z = X
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(V+12))) = bY
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	aU = aT + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU
	if aU == 0 {
		Z = X
		goto k
	}
	v = aS + aT*44
	*(*int32)(unsafe.Add(a, uint32(v))) = 80
	*(*int32)(unsafe.Add(a, uint32(v+4))) = aP
	cN = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(v+8))) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(v+16))) = cO
	Z = 0
k:
	m.G0 = k + 16
	if Z == -1 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aa = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cQ
	aV = 1
	b0 = m.G0
	aW = 16
	l = b0 - aW
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	aX = aa + 8
	cR = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cR
	ab = -1
	ac = aa + aW
	b1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	b2 = Fn4148(m, l, b1+aV)
	a = m.M
	if b2 == ab {
		ad = ab
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = b3
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	a0 = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a0
	if a0 == 0 {
		ad = ab
		goto l
	}
	w = aY + aZ*44
	*(*int32)(unsafe.Add(a, uint32(w))) = 103
	*(*int32)(unsafe.Add(a, uint32(w+4))) = aV
	cS = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(w+8))) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = cT
	ad = 0
l:
	m.G0 = l + 16
	if ad == -1 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	x = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	b5 = m.G0
	d = b5 - 16
	m.G0 = d
	a1 = x + 28
	y = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	a2 = x + 24
	b6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	a3 = -1
	b7 = Fn4148(m, d, q)
	a = m.M
	if b7 == a3 {
		a7 = a3
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ae
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a4
	if a4 <= y {
		goto v
	}
	a5 = y
	af = ae + y<<2
w:
	*(*int32)(unsafe.Add(a, uint32(af))) = -111
	a6 = a5 + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if a6 < b8 {
		a5 = a6
		af = af + 4
		goto w
	}
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(ae+q<<2))) = b9
	a7 = 0
u:
	m.G0 = d + 16
	if a7 != -1 {
		ai = 0
		goto f
	}
a:
	ca = Fn4477(m)
	a = m.M
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if cb != 1 {
		e = 0
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	z = *(*int32)(unsafe.Add(a, uint32(cc+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		e = z
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a8 + 1
	e = z
m:
	ag = l0 + 48
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	Fn4239(m, cd)
	a = m.M
	a9 = l0 + 52
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ce = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	ah = ce + -1
	if ah < 0 {
		goto x
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+ah<<2)))
	ch = Fn928(m, cg, 16792353)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(a9)))
	cj = Fn515(m, ci, ah)
	a = m.M
	if -1 < cj {
		goto y
	}
	Fn4471(m, 16867495, 0)
	a = m.M
y:
	if e == 0 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+28)))
	cm = Fn5008(m, cl, e)
	a = m.M
	if -1 < cm {
		goto d
	}
	Fn4471(m, 16912141, 0)
	a = m.M
d:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	Fn4456(m, ca)
	a = m.M
	ai = -1
f:
	m.G0 = b + 144
	return ai
b:
	Fn4241(m, l0)
	a = m.M
	C = -1
	goto e
s:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	I = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	cv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	at = b + 64
	bD = m.G0
	au = 16
	h = bD - au
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	av = I + 8
	cx = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cx
	J = -1
	K = I + au
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	bF = Fn4148(m, h, bE+1)
	a = m.M
	if bF == J {
		L = J
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	bG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(I+12))) = bG
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = ay
	if ay == 0 {
		L = J
		goto n
	}
	s = aw + ax*44
	*(*int32)(unsafe.Add(a, uint32(s))) = 81
	*(*int32)(unsafe.Add(a, uint32(s+4))) = H
	cy = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(s+8))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(s+16))) = cz
	L = 0
n:
	m.G0 = h + 16
	az = base.B2i32(L == -1)
	goto t
q:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+728)))
	bB = Fn4234(m, bA, p)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto o
	}
	Fn2323(m, p)
	a = m.M
o:
	H = bB
	goto r
x:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = bb
	if e == bb {
		goto c
	}
	goto d
	goto d
}
func Fn4385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aR, w, J, K, A, g, p, L, N, B, q, C, O, P, k, Q int32
	var R, S, T, U, e, V, h, W, i, X, Y, aS, aT, Z, aU, l int32
	var x, aa, r, aV, aW, y, ab, ac, ad, ae, D, af, ag, aX, aY, aZ int32
	var a0, a1, ah, a2, a3, n, ai, aj, ak, E, a4, a5, o, al, a6, s int32
	var a7, am, an, ao, a8, a9, ap, b, ba, bb, bc, aq, t, bd, ar, F int32
	var as, u, G, at, au, av, be, d, aw, bf, bg, ax, ay, c, bh, bi int32
	var az, aA, aB, aC, aD, aE, aF, H, aG, bj, bk, bl, aH, aI, aJ, bm int32
	var f, aK, aL, aM, v, aN, bn, aO, z, aP, aQ, I, j int32
	_, _, _, _, _, _ = a1, a7, bb, bd, bg, bl
	aR = m.G0
	w = aR - 16
	m.G0 = w
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[87])))
	if K != 0 {
		V = K
		goto v
	}
	A = 0
	g = Fn3310(m, 16901728)
	a = m.M
	if g == A {
		e = A
		goto b
	}
	p = Fn3310(m, 16809891)
	a = m.M
	if p != 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		e = A
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	B = 0
	if N == B {
		U = B
		goto m
	}
	e = B
b:
	if e == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[87]))) = e
	V = e
v:
	h = Fn903(m, V, l1)
	a = m.M
	if h != 0 {
		goto y
	}
x:
	W = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = 16929282
	Y = Fn9540(m, X)
	a = m.M
	if -1 < Y {
		goto z
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aT, 16876201)
	a = m.M
	l = aS
A:
	if l == 0 {
		goto g
	}
	x = Fn4461(m, l0)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aa != -5524 {
		goto B
	}
	Fn4479(m)
	a = m.M
C:
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	y = aW
h:
	Fn4458(m, l0, y, l)
	a = m.M
	Fn4486(m, l0, x)
	a = m.M
	if i == 0 {
		goto D
	}
	ab = Fn4461(m, l0)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
E:
	Fn1185(m, ab, i)
	a = m.M
	Fn4451(m, l0, ab)
	a = m.M
D:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto g
	}
	Fn2323(m, l)
	a = m.M
g:
	D = -1
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		j = D
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		j = D
		goto a
	}
	Fn2323(m, i)
	a = m.M
	j = D
a:
	m.G0 = w + 16
	return j
y:
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if aY&8 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[7]))
	a1 = Fn4454(m, a0, 16959418, w)
	a = m.M
	n = aZ
n:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto o
	}
	Fn2323(m, h)
	a = m.M
o:
	if n != 0 {
		goto G
	}
	j = -1
	goto a
m:
	Fn2323(m, g)
	a = m.M
	e = U
	goto b
w:
	q = Fn4799(m, g)
	a = m.M
	if q != 0 {
		goto H
	}
	k = 0
i:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto p
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto p
	}
	Fn2323(m, p)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		e = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		e = k
		goto b
	}
	U = k
	goto m
H:
	C = Fn2349(m, q, p)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		k = C
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		k = C
		goto i
	}
	Fn2323(m, q)
	a = m.M
	k = C
	goto i
z:
	Z = 0
	aU = Fn3308(m, X, Y, 1, Z, Z)
	a = m.M
	l = aU
	goto A
B:
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[88])))
	if r == 0 {
		goto C
	}
	if x == 0 {
		y = r
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if aV != r {
		y = r
		goto h
	}
	Fn4451(m, l0, x)
	a = m.M
	y = r
	goto h
F:
	ah = 0
	a2 = Fn4364(m, l0, h, 4116, 1761, l2)
	a = m.M
	if a2 < ah {
		n = ah
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = a3
	goto n
G:
	ak = 16
	E = n + ak
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	a5 = m.G0
	o = a5 - ak
	m.G0 = o
	al = 19619644
	a6 = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	s = Fn4733(m, a6)
	a = m.M
	if s == al {
		b = al
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	a7 = Fn510(m, s, 19701904, o+12)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto r
	}
	Fn2323(m, s)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ao != 0 {
		b = ao
		goto q
	}
	a8 = Fn4469(m)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if a8 != 0 {
		goto I
	}
	ap = 19619644
J:
	b = ap
q:
	m.G0 = o + 16
	if b == 0 {
		goto K
	}
	if b != 19619644 {
		goto L
	}
K:
	ba = Fn4469(m)
	a = m.M
	if ba != 0 {
		u = -1
		goto c
	}
	bb = Fn4502(m, 19701904)
	a = m.M
	G = -1
s:
	if -1 < G {
		goto M
	}
	if b == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto j
	}
	au = -1
	av = at + au
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av == 0 {
		aM = au
		goto t
	}
j:
	aN = 0
	bn = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = bn + 88
	z = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	if z == aN {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto k
	}
	Fn2323(m, z)
	a = m.M
k:
	j = 0
	goto a
N:
	I = 0
	if v == I {
		j = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n+12))) = v
	*(*int32)(unsafe.Add(a, uint32(n+8))) = E
	j = I
	goto a
l:
	if -1 < v {
		goto N
	}
	goto j
t:
	Fn2323(m, b)
	a = m.M
	v = aM
	goto l
M:
	be = m.G0
	d = be - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	aw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aw == 19619052 {
		goto u
	}
	bf = Fn2866(m, aw, 19619052)
	a = m.M
	if bf != 0 {
		goto u
	}
	bg = Fn4492(m)
	a = m.M
	f = -1
d:
	m.G0 = d + 16
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		v = f
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	if aL != 0 {
		v = f
		goto l
	}
	aM = f
	goto t
I:
	ap = a9
	goto J
c:
	G = u
	goto s
L:
	bc = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bc == 19619052 {
		G = 0
		goto s
	}
	aq = -1
	t = Fn3310(m, 16899910)
	a = m.M
	if t == 0 {
		u = aq
		goto c
	}
	bd = Fn4501(m, t, 19701904, 0)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		u = aq
		goto c
	}
	F = -1
	as = ar + F
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		u = F
		goto c
	}
	Fn2323(m, t)
	a = m.M
	u = F
	goto c
u:
	ax = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ax == 0 {
		goto e
	}
	ay = Fn1954(m, ax, 19700280, d+12)
	a = m.M
	if ay < 0 {
		goto O
	}
	if ay == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+87))))
	if bi&16 != 0 {
		goto P
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = aD
	if aD != 0 {
		goto f
	}
	aJ = 19619644
Q:
	Fn2323(m, aJ)
	a = m.M
f:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = bm
	goto d
O:
	f = -1
	goto d
R:
	aE = Fn3380(m, c, d+8)
	a = m.M
	if aE != 0 {
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		f = -1
		goto d
	}
	H = -1
	aG = aF + H
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		f = H
		goto d
	}
	Fn2323(m, c)
	a = m.M
	f = H
	goto d
P:
	if c != 19619644 {
		goto R
	}
	goto e
S:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bj <= 4096 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bk, 16876529)
	a = m.M
U:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto f
	}
	aJ = c
	goto Q
T:
	bl = Fn9536(m, E, aE)
	a = m.M
	goto U
}
func Fn4520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, aN, d, U, G, aO, e, aP, aQ, aR, aS, p, aT, V, W, X int32
	var aU, aV, aW, Y, Z, H, aa, ab, aX, aY, aZ, I, ac, J, ad, a0 int32
	var a1, a2, a3, b, h, a4, ae, t, af, ag, ah, a5, a6, a7, ai, u int32
	var K, v, a8, i, q, c, r, a9, ba, aj, ak, al, bb, L, am, bc int32
	var bd, N, be, bf, bg, an, bh, ao, bi, bj, w, j, ap, bk, aq, x int32
	var y, ar, as, s, O, bl, z, P, at, bm, au, av, Q, aw, A, ax int32
	var f, R, ay, bn, bo, az, aA, k, aB, aC, B, bp, aD, l, aE, S int32
	var T, bq, br, aF, C, D, aG, n, bs, aH, E, aI, aJ, o, bt, aK int32
	var aL, g int32
	var bu, bv, bw, aM int64
	_, _, _, _, _, _, _, _, _, _, _ = aZ, a2, a3, a9, ba, bb, be, bg, bm, bn, bt
	F = 0
	aN = m.G0
	d = aN - 1024
	m.G0 = d
	if l0 == F {
		g = F
		goto a
	}
	if l1 < 1 {
		g = F
		goto a
	}
	U = 16938474
	G = 0
	aO = m.G0
	e = aO - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l0
	aP = Fn5583(m, 16865454, 16873410, e+16)
	a = m.M
	if aP < G {
		b = G
		goto b
	}
	aQ = Fn3376(m, l0, e+28)
	a = m.M
	if aQ != 0 {
		goto n
	}
	b = 0
b:
	m.G0 = e + 32
	if b != 0 {
		goto o
	}
	h = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = a4 + 88
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = h
	if t == h {
		g = h
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		g = h
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		g = h
		goto a
	}
	Fn2323(m, t)
	a = m.M
	g = h
a:
	m.G0 = d + 1024
	return g
o:
	ah = 0
	if l2 != 0 {
		au = l2
		av = ah
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if -1 < a5 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	u = a6
i:
	if -1 < u {
		K = u
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 8
	K = -1
q:
	v = 0
	a8 = m.G0
	i = a8 - 48
	m.G0 = i
	bu = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(i))) = bv
	q = Fn9484(m, K, 16848548, i)
	a = m.M
	if q == v {
		j = v
		goto j
	}
	c = Fn460(m)
	a = m.M
	if c == 0 {
		goto r
	}
	r = Fn2579(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto s
	}
	Fn461(m, c)
	a = m.M
	a9 = Fn4493(m)
	a = m.M
r:
	ba = Fn9472(m, q)
	a = m.M
	j = v
j:
	m.G0 = i + 48
	if j != 0 {
		s = j
		goto d
	}
	ap = 0
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = bk + 88
	x = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	y = 16980459
	if x == ap {
		s = y
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		s = y
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		s = y
		goto d
	}
	Fn2323(m, x)
	a = m.M
	s = y
d:
	O = 0
	bl = m.G0
	z = bl - 16
	m.G0 = z
	P = Fn9210(m, K, 0, O, z+8)
	a = m.M
	if P == O {
		goto t
	}
	if P == 76 {
		goto u
	}
	at = P
v:
	*(*int32)(unsafe.Add(a, _consts[44])) = at
	aM = -1
w:
	m.G0 = z + 16
	if aM != -1 {
		au = s
		av = j
		goto h
	}
	bm = Fn9472(m, b)
	a = m.M
	aK = O
	aL = j
x:
	Fn2582(m, aL)
	a = m.M
	g = aK
	goto a
n:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+28))
y:
	aS = Fn4657(m)
	a = m.M
	p = Fn9483(m, aR+16, U)
	a = m.M
	Fn4658(m, aS)
	a = m.M
	aT = 0
	V = base.B2i32(p != aT)
	W = *(*int32)(unsafe.Add(a, _consts[44]))
	X = V | base.B2i32(W != 27)
	if X != 0 {
		Y = V
		Z = W
		goto z
	}
	aU = Fn7545(m)
	a = m.M
	if aU == 0 {
		goto y
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[44]))
	Y = aV
	Z = aW
z:
	H = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	if ab != 0 {
		goto k
	}
	Fn2323(m, H)
	a = m.M
k:
	if X == 0 {
		b = 0
		goto b
	}
	if Y == 0 {
		aX = 0
		*(*int32)(unsafe.Add(a, _consts[44])) = Z
		aY = *(*int32)(unsafe.Add(a, _consts[91]))
		aZ = Fn4494(m, aY, l0)
		a = m.M
		b = aX
		goto b
	}
	I = 0
	ac = Fn9480(m, p)
	a = m.M
	J = Fn9165(m, ac, 1, I)
	a = m.M
	if J < I {
		goto l
	}
	ad = J | 1
	if ad != J {
		goto A
	}
	b = p
	goto b
l:
	a1 = *(*int32)(unsafe.Add(a, _consts[91]))
	a2 = Fn4497(m, a1)
	a = m.M
	a3 = Fn9472(m, p)
	a = m.M
	b = I
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	a0 = Fn9165(m, ac, 2, e)
	a = m.M
	if a0 <= -1 {
		goto l
	}
	b = p
	goto b
h:
	Q = ah
B:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	A = d + 16
	Fn9481(m, b)
	a = m.M
	ax = 1000
	f = A
C:
	R = Fn9503(m, b)
	a = m.M
	switch R + 1 {
	case 0:
		k = f
		goto e
	default:
	case 14:
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(R)
	if R == 10 {
		goto E
	}
	az = f + 1
	aA = ax + -1
	if aA < 2 {
		k = az
		goto e
	}
	ax = aA
	f = az
	goto C
p:
	a7 = Fn9469(m, b)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a7 == 0 {
		u = ai
		goto i
	}
	Fn9470(m, b)
	a = m.M
	u = ai
	goto i
s:
	aj = 36
	*(*int32)(unsafe.Add(a, uint32(c+2748))) = aj
	*(*int64)(unsafe.Add(a, uint32(c+456))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+aj))) = q
	*(*int32)(unsafe.Add(a, uint32(c+24))) = r + 1024
	*(*int32)(unsafe.Add(a, uint32(c+4))) = r
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	if l0 == 0 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ak {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c+2284))) = l0
H:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c+2752))) = L
	am = c + 464
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1 < bc {
		goto m
	}
I:
	bd = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if bd != 10 {
		goto m
	}
	N = i + 16
	Fn463(m, N)
	a = m.M
	be = Fn451(m, c, N)
	a = m.M
	Fn462(m, N)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(am)))
	if bf < 2 {
		goto I
	}
m:
	bg = Fn9472(m, q)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c+2700)))
	if an == 0 {
		w = L
		goto f
	}
	bh = Fn9540(m, an)
	a = m.M
	ao = Fn2579(m, bh+1)
	a = m.M
	if ao == 0 {
		w = L
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+2700)))
	bj = Fn9536(m, ao, bi)
	a = m.M
	w = bj
f:
	Fn461(m, c)
	a = m.M
	j = w
	goto j
F:
	al = Fn3310(m, 16979106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+2284))) = al
	if al != 0 {
		goto H
	}
	bb = Fn9472(m, q)
	a = m.M
	w = v
	goto f
t:
	bw = *(*int64)(unsafe.Add(a, uint32(z)+8))
	aM = bw
	goto w
u:
	at = 70
	goto v
c:
	bt = Fn9472(m, b)
	a = m.M
	aK = o
	aL = av
	goto x
J:
	T = d + 16
	if l1 != 1 {
		C = l
		D = T
		goto g
	}
	if uint32(l) < 3 {
		C = l
		D = T
		goto g
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if (bq^48111|(br^191))&65535 != 0 {
		C = l
		D = T
		goto g
	}
	aF = l + -3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aF
	C = aF
	D = d + 16 | 3
g:
	aG = Fn3339(m, D, C, au, 16913575)
	a = m.M
	if aG != 0 {
		o = aG
		goto c
	}
	n = 0
	bs = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = bs + 88
	E = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = n
	if E == n {
		o = n
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aI {
		o = n
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aJ
	if aJ != 0 {
		o = n
		goto c
	}
	Fn2323(m, E)
	a = m.M
	o = n
	goto c
K:
	if aC == 0 {
		o = aw
		goto c
	}
	B = Q + 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1014)))
	if bp != 10 {
		goto L
	}
	aD = B
M:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 999 {
		goto N
	}
	aE = B
O:
	if B < l1 {
		goto P
	}
	S = B
Q:
	if S < l1 {
		Q = S
		goto B
	}
	goto J
e:
	Fn9499(m, b)
	a = m.M
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aB)
	if k == A {
		aC = aB
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d+12))) = k - A
	aC = A
R:
	goto K
E:
	k = f + 1
	goto e
D:
	ay = Fn9503(m, b)
	a = m.M
	if ay == 10 {
		goto S
	}
	bn = Fn9515(m, ay, b)
	a = m.M
S:
	bo = 10
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bo)
	k = f + 1
	goto e
L:
	aD = Q
	goto M
N:
	aE = aD
	goto O
P:
	S = aE
	goto Q
}
func Fn4558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, ap, b, I, J, e, n, u, aq, c, ar, as, at, au, av, v int32
	var aw, K, L, ax, i, ay, az, aA, w, aB, aC, x, y, aD, f, N int32
	var d, aE, aF, O, P, aG, aH, Q, R, S, aI, aJ, aK, o, z, aL int32
	var T, p, U, V, aM, aN, g, aO, aP, aQ, aR, aS, aT, aU, W, A int32
	var aV, j, aW, X, Y, B, aX, C, h, aY, aZ, a0, Z, q, aa, a1 int32
	var k, ab, ac, a2, a3, D, a4, ad, ae, l, a5, r, af, ag, a6, ah int32
	var ai, E, F, a7, aj, s, a8, a9, ba, bb, ak, bc, bd, t, be, bf int32
	var bg, bh, al, bi, bj, bk, bl, bm int32
	var G, am, an, ao, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	_, _, _, _ = aH, aK, aS, aV
	H = 0
	ap = m.G0
	b = ap - 416
	m.G0 = b
	I = 268
	base.MemoryFill(m, b+136, H, I)
	G = -1
	*(*int64)(unsafe.Add(a, uint32(b+140))) = G
	J = -1
	*(*int32)(unsafe.Add(a, uint32(b+132))) = J
	am = 8589934591
	*(*int64)(unsafe.Add(a, uint32(b+124))) = am
	*(*int64)(unsafe.Add(a, uint32(b+148))) = G
	*(*int64)(unsafe.Add(a, uint32(b+404))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b+412))) = H
	*(*int32)(unsafe.Add(a, uint32(b+304))) = J
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b+296))) = e
	*(*int64)(unsafe.Add(a, uint32(b+316))) = G
	*(*int64)(unsafe.Add(a, uint32(b+156))) = am
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b+244))) = an
	*(*int32)(unsafe.Add(a, uint32(b+232))) = e
	ao = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b+116))) = ao
	*(*int64)(unsafe.Add(a, uint32(b+252))) = an
	*(*int64)(unsafe.Add(a, uint32(b+I))) = ao
	*(*int32)(unsafe.Add(a, uint32(b+324))) = e
	*(*int32)(unsafe.Add(a, uint32(b+280))) = e
	*(*int32)(unsafe.Add(a, uint32(b+260))) = e
	*(*int32)(unsafe.Add(a, uint32(b+276))) = e
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 2
	*(*int32)(unsafe.Add(a, uint32(b+196))) = e
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	u = b + 96
	aq = m.G0
	c = aq - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	Fn5221(m, c+16, b+112, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ar == n {
		goto m
	}
	bn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u))) = bo
n:
	m.G0 = c + 32
	bp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	as = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if as != 0 {
		goto o
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[93]))
	if au != 0 {
		v = at
		goto p
	}
	av = Fn9306(m, 16949708)
	a = m.M
	v = av
p:
	if v != 0 {
		goto q
	}
	K = 1
r:
	L = b + 112
	Fn5222(m, b+80, L)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	Fn4878(m, L)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	ax = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if ax != 0 {
		goto s
	}
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	if i != 0 {
		goto t
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn5178(m, u, c, b+208)
	a = m.M
	goto n
u:
	bl = *(*int32)(unsafe.Add(a, _consts[92]))
	bm = Fn9480(m, bl)
	a = m.M
	Fn5228(m, bm, 1, 16864203, 16864937, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bk = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn5378(m, bk, 1)
	a = m.M
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = by
	t = b + 16
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	switch be + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	Fn5229(m, 16806656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn4878(m, b+112)
	a = m.M
	bv = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bw
	s = b + 48
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	switch a8 + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	Fn5229(m, 16806656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	K = base.B2i32(aw == 0)
	goto r
t:
	ay = *(*int32)(unsafe.Add(a, uint32(i+3704)))
	if ay == 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, _consts[95]))
	Fn4467(m, az, 16879812)
	a = m.M
	x = -1
e:
	if x <= -1 {
		goto v
	}
	y = 16891564
	aD = m.G0
	f = aD - 32
	m.G0 = f
	N = -1
	d = Fn4922(m, y)
	a = m.M
	if d == 0 {
		o = N
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if aF&1 != 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	aH = Fn4454(m, aG, 16787952, f)
	a = m.M
	o = N
b:
	m.G0 = f + 32
	if -1 < o {
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	T = aL + 88
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = z
	if p == z {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto a
	}
	Fn2323(m, p)
	a = m.M
a:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aM == 0 {
		goto C
	}
	aN = m.G0
	g = aN - 16
	m.G0 = g
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if aO != 0 {
		goto D
	}
	aP = 1
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(aP)
	aQ = Fn51(m)
	a = m.M
	aR = Fn4637(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(g))) = 16982804
	aS = Fn5146(m, 19947808, 300, 16823383, g)
	a = m.M
D:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17252848
	*(*int32)(unsafe.Add(a, uint32(b))) = 19947808
	aT = *(*int32)(unsafe.Add(a, _consts[92]))
	aU = m.G0
	W = 16
	A = aU - W
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b
	aV = Fn9572(m, aT, 17033862, b)
	a = m.M
	m.G0 = A + W
C:
	j = Fn3490(m, 16942191)
	a = m.M
	if j != 0 {
		goto E
	}
	B = -1
F:
	if B == 0 {
		goto u
	}
	if -1 < B {
		C = 0
		goto G
	}
	aX = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn5378(m, aX, 1)
	a = m.M
	C = 1
G:
	if K != 0 {
		F = C
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[97]))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if -1 < aY {
		goto H
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+56))
	q = aZ
h:
	if -1 < q {
		aa = q
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 8
	aa = -1
I:
	a1 = m.G0
	k = a1 - 32
	m.G0 = k
	ab = Fn9199(m, aa, k+8)
	a = m.M
	if ab != 0 {
		D = ab
		goto c
	}
	ac = 59
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if a2 != 2 {
		D = ac
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if a3&36 != 0 {
		D = ac
		goto c
	}
	ad = 1
J:
	m.G0 = k + 32
	if ad == 0 {
		F = C
		goto g
	}
	ae = 0
	l = Fn3373(m, 16978997)
	a = m.M
	if l != 0 {
		goto K
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn5378(m, a5, 1)
	a = m.M
	E = -1
i:
	F = base.B2i32(E != 0)
g:
	*(*int32)(unsafe.Add(a, uint32(i+3704))) = 0
	a7 = Fn5233(m)
	a = m.M
	m.G0 = b + 416
	if a7 < 0 {
		goto L
	}
	aj = F
M:
	return aj
A:
	aA = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if w == aA {
		goto N
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if aB == i {
		goto O
	}
	aC = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4467(m, aC, 16841921)
	a = m.M
	x = -1
	goto e
N:
	Fn5245(m, 16864217, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(i+3704))) = w
	x = 0
	goto e
B:
	Q = Fn1791(m, d)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto j
	}
	Fn2323(m, d)
	a = m.M
j:
	if Q != -1 {
		goto P
	}
	aI = Fn4469(m)
	a = m.M
	if aI != 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
		aJ = *(*int32)(unsafe.Add(a, _consts[12]))
		aK = Fn4454(m, aJ, 16788268, f+16)
		a = m.M
		o = -1
		goto b
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = Q
	o = 0
	goto b
E:
	aW = Fn4786(m, j)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto k
	}
	Fn2323(m, j)
	a = m.M
k:
	B = aW
	goto F
H:
	a0 = Fn9469(m, h)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if a0 == 0 {
		q = Z
		goto h
	}
	Fn9470(m, h)
	a = m.M
	q = Z
	goto h
c:
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = D
	ad = a4
	goto J
d:
	if r != 0 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn5378(m, a6, 1)
	a = m.M
	E = -1
	goto i
K:
	r = Fn5374(m, h, l, ae, ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
	goto d
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto l
	}
	Fn2323(m, r)
	a = m.M
l:
	E = 0
	goto i
L:
	aj = 120
	goto M
y:
	ba = *(*int32)(unsafe.Add(a, _consts[92]))
	bb = Fn9480(m, ba)
	a = m.M
	ak = 1
	bc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Fn5228(m, bb, ak, bc, bd, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn9315(m, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bg = *(*int32)(unsafe.Add(a, _consts[92]))
	bh = Fn9480(m, bg)
	a = m.M
	al = 1
	bi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Fn5228(m, bh, al, bi, bj, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn9315(m, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, g, c, h, r, s, t, d, u, i, v, j, w, k, x int32
	var y, z, l, n, o, p, b, e int32
	q = m.G0
	f = q - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = g + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch h + -40 {
	case 0:
		goto c
	case 1:
		e = 16877614
		goto b
	default:
	case 26, 27, 28, 32, 33, 35, 36, 43, 45, 49, 58, 59, 60, 62, 64, 65, 67, 68, 70, 72:
		goto g
	case 39:
		goto h
	case 61:
		goto i
	case 75, 79, 81, 82:
		d = c
		goto d
	}
e:
	e = 16978252
b:
	m.G0 = f + 16
	return e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	e = 0
	goto b
c:
	l = 16877653
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch o + -41 {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto k
	case 17, 18:
		e = l
		goto b
	default:
	}
	if o == 0 {
		e = l
		goto b
	}
k:
	p = Fn4611(m, f+12, l1)
	a = m.M
	if p == 0 {
		goto c
	}
	e = p
	goto b
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch w + -33 {
	case 0:
		goto l
	default:
	case 5:
		goto m
	}
	if l1 == 0 {
		b = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 4
	b = c
	goto a
f:
	b = d + 1
	goto a
n:
	if i&255 != 35 {
		goto o
	}
	if l1 == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 4
p:
	b = d + 1
	goto a
d:
	if l1 == 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 4
q:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != 119 {
		goto n
	}
	if i&255 == 42 {
		goto f
	}
	goto e
i:
	if l1 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 4
r:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((t+-115)&255) {
		goto e
	}
	d = g + 2
	goto d
g:
	if l1 == 0 {
		b = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 4
	b = c
	goto a
o:
	j = h + -115
	if 7 < uint32(j) {
		b = d
		goto a
	}
	if int32(1)<<(uint(j)%32)&209 == 0 {
		b = d
		goto a
	}
	if i&255 != 42 {
		b = d
		goto a
	}
	goto f
m:
	if l1 == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 8
s:
	b = g + 2
	goto a
l:
	k = g + 2
	if l1 == 0 {
		b = k
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 8
	b = k
	goto a
j:
	b = n + 1
	goto a
}
func Fn4787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, ao, a6, e, E, a7, a8, a9, ba, b, ap, bb, aq, f, ar, as int32
	var bc, at, au, F, G, H, g, av, I, J, K, h, aw, i, j, ax int32
	var ay, bd, L, az, N, O, P, k, aA, Q, R, S, l, aB, n, o int32
	var aC, aD, be, aE, aF, aG, bf, bg, aH, aI, T, U, V, p, aJ, W int32
	var X, Y, q, aK, r, s, aL, aM, aN, bh, aO, aP, Z, aa, ab, t int32
	var aQ, ac, ad, ae, u, aR, v, w, aS, aT, c, aU, af, aV, aW, x int32
	var ag, aX, aY, bi, bj, bk, aZ, a0, ah, y, ai, z, a1, aj, ak, al int32
	var A, a2, B, C, bl, bm, a3, D, am, bn, a4, d int32
	var a5 int64
	an = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = an
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(l1))) = a5
	ao = 1
	if l0 == an {
		d = ao
		goto a
	}
	if l0 == 19619644 {
		d = ao
		goto a
	}
	a6 = m.G0
	e = a6 - 16
	m.G0 = e
	E = Fn3380(m, l0, e+12)
	a = m.M
	if E != 0 {
		goto l
	}
	b = 0
i:
	m.G0 = e + 16
	if b != 0 {
		goto m
	}
	ap = 0
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = bb + 88
	f = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	if f == ap {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	return 1
a:
	return d
m:
	bc = 0
	at = *(*int32)(unsafe.Add(a, _consts[98]))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == bc {
		goto n
	}
	F = au
	G = at
o:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g == 0 {
		i = H
		j = g
		goto d
	}
	if g != H&255 {
		i = H
		j = g
		goto d
	}
	av = 1
	I = b + av
	J = F + av
p:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if h == 0 {
		i = K
		j = h
		goto d
	}
	aw = 1
	if h == K&255 {
		I = I + aw
		J = J + aw
		goto p
	}
	i = K
	j = h
d:
	if j-i&255 == 0 {
		c = G
		goto b
	}
	ax = G + 16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay != 0 {
		F = ay
		G = ax
		goto o
	}
n:
	bd = 0
	L = *(*int32)(unsafe.Add(a, _consts[99]))
	if L == bd {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if az == 0 {
		goto j
	}
	N = az
	O = L
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k == 0 {
		n = P
		o = k
		goto e
	}
	if k != P&255 {
		n = P
		o = k
		goto e
	}
	aA = 1
	Q = b + aA
	R = N + aA
r:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if l == 0 {
		n = S
		o = l
		goto e
	}
	aB = 1
	if l == S&255 {
		Q = Q + aB
		R = R + aB
		goto r
	}
	n = S
	o = l
e:
	if o-n&255 == 0 {
		c = O
		goto b
	}
	aC = O + 16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD != 0 {
		N = aD
		O = aC
		goto q
	}
j:
	be = 0
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+3860)))
	if be < aF {
		goto s
	}
	aG = 2
	if aF < 0 {
		d = aG
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[100])))
	if bf == 0 {
		d = aG
		goto a
	}
s:
	bg = 0
	aH = *(*int32)(unsafe.Add(a, _consts[101]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == bg {
		goto t
	}
	T = aI
	U = aH
u:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if p == 0 {
		r = V
		s = p
		goto f
	}
	if p != V&255 {
		r = V
		s = p
		goto f
	}
	aJ = 1
	W = b + aJ
	X = T + aJ
v:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if q == 0 {
		r = Y
		s = q
		goto f
	}
	aK = 1
	if q == Y&255 {
		W = W + aK
		X = X + aK
		goto v
	}
	r = Y
	s = q
f:
	if s-r&255 == 0 {
		c = U
		goto b
	}
	aL = U + 16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM != 0 {
		T = aM
		U = aL
		goto u
	}
t:
	aN = 2
	bh = 0
	aO = *(*int32)(unsafe.Add(a, _consts[102]))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP == bh {
		d = aN
		goto a
	}
	Z = aO
	aa = aP
w:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t == 0 {
		v = ab
		w = t
		goto g
	}
	if t != ab&255 {
		v = ab
		w = t
		goto g
	}
	aQ = 1
	ac = b + aQ
	ad = aa + aQ
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if u == 0 {
		v = ae
		w = u
		goto g
	}
	aR = 1
	if u == ae&255 {
		ac = ac + aR
		ad = ad + aR
		goto x
	}
	v = ae
	w = u
g:
	if w-v&255 == 0 {
		c = Z
		goto b
	}
	aS = Z + 16
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT != 0 {
		Z = aS
		aa = aT
		goto w
	}
	d = aN
	goto a
l:
	a7 = Fn9540(m, E)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a7 == a8 {
		b = E
		goto i
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ba, 16842662)
	a = m.M
	b = a9
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	aU = 4
	af = *(*int32)(unsafe.Add(a, uint32(c+aU)))
	*(*int32)(unsafe.Add(a, uint32(l1+aU))) = af
	aV = 8
	aW = l1 + aV
	x = *(*int32)(unsafe.Add(a, uint32(c+aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = x
	ag = 0
	aX = 12
	aY = l1 + aX
	bi = *(*int32)(unsafe.Add(a, uint32(c+aX)))
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(base.B2i32(bi != ag))
	if -1 < x {
		goto y
	}
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0 - x
y:
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = b
	bk = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[103]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 == bk {
		D = af
		am = ag
		goto k
	}
	ah = a0
	y = aZ + 4
z:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if z == 0 {
		B = ai
		C = z
		goto h
	}
	if z != ai&255 {
		B = ai
		C = z
		goto h
	}
	a1 = 1
	aj = b + a1
	ak = ah + a1
A:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if A == 0 {
		B = al
		C = A
		goto h
	}
	a2 = 1
	if A == al&255 {
		aj = aj + a2
		ak = ak + a2
		goto A
	}
	B = al
	C = A
h:
	if C-B&255 != 0 {
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c+4)))
	D = bm
	am = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(l1+13))) = uint8(am)
	if D != 0 {
		goto C
	}
	return 4
D:
	D = af
	am = ag
	goto k
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if a3 != 0 {
		ah = a3
		y = y + 8
		goto z
	}
	goto D
C:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bn == 0 {
		return 5
	}
	if x != 0 {
		goto E
	}
	a4 = 5
F:
	d = a4
	goto a
E:
	a4 = 0
	goto F
}
func Fn4955(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, b, k, q, f, r, s, t, u, J, K, g, L, N, O, v int32
	var w, P, x, Q, R, l, n, y, S, z, A, o, B, h, T, U int32
	var V, C, W, X, D, E, i, Y, c, j, Z, F, G, e, d, aa int32
	var H, p int32
	_, _, _, _ = O, S, Z, aa
	I = 0
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	k = I
g:
	q = 0
	f = Fn4956(m, l0, k, q)
	a = m.M
	if f == q {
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
	Fn2323(m, f)
	a = m.M
a:
	t = k + 1
	if t != 19 {
		k = t
		goto g
	}
	u = 0
	J = Fn4952(m, l0, u)
	a = m.M
	if J < u {
		p = -1
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	g = K + 256
	if g != 0 {
		goto h
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	O = Fn4454(m, N, 16819743, L)
	a = m.M
	return -1
b:
	return p
h:
	*(*int32)(unsafe.Add(a, uint32(b+l0<<2)+uint32(_consts[104]))) = g
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(v+8)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = P&255 | g
	x = v + 12
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q&255 | g
	R = *(*int32)(unsafe.Add(a, uint32(b+3720)))
	l = R + 920
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n != 0 {
		goto i
	}
	y = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(y)
	if n == 0 {
		goto k
	}
	S = Fn5057(m, l, -1, 0)
	a = m.M
k:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(b+3696)))
	if A == z {
		i = z
		goto d
	}
	o = A
l:
	B = *(*int32)(unsafe.Add(a, uint32(o+56)))
	if B == 0 {
		goto e
	}
	h = B
m:
	T = int32(*(*int8)(unsafe.Add(a, uint32(h+38))))
	if 2 < T {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	C = V & -2
	W = *(*int32)(unsafe.Add(a, uint32(C+108)))
	if U == W {
		goto c
	}
	X = Fn4951(m, C, b)
	a = m.M
	if X == 0 {
		goto c
	}
	i = -1
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b+3720)))
	c = Y + 920
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = base.B2i32(j == 1)
	if j == 1 {
		goto n
	}
	F = j
o:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	if j == 1 {
		p = i
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if G&1 == 0 {
		goto f
	}
	e = G
p:
	if e&2 == 0 {
		goto q
	}
	Fn5157(m, c, 1905, c)
	a = m.M
r:
	p = i
	goto b
i:
	y = n
	goto j
s:
	i = 0
	goto d
e:
	E = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if E != 0 {
		o = E
		goto l
	}
	goto s
c:
	D = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if D != 0 {
		h = D
		goto m
	}
	goto e
n:
	F = 0
	goto o
f:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto f
q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aa = base.B2i32(d == e&255)
	if d == e&255 {
		goto u
	}
	H = d
v:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(H)
	if d == e&255 {
		goto r
	}
	if d&1 != 0 {
		e = d
		goto p
	}
	goto t
u:
	H = 0
	goto v
}
func Fn4956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, c, n, C, d, o, D, p, q, E, g, h, i, r, s int32
	var t, u, l, F, v, G, w, b, H, f, x, y, z, A, B, e int32
	if l1 != 18 {
		goto e
	}
	j = 0
	if l2 == j {
		p = j
		q = j
		goto f
	}
	k = 0
	c = Fn2328(m, 19659344)
	a = m.M
	if c == k {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1846
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = n + 1
g:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l0
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l2
	d = Fn2328(m, 19659344)
	a = m.M
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1846
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o + 1
i:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = l0
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(d+16))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(d+12))) = l2
	p = c
	q = d
f:
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	g = E + l0*76
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106]))) = p
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107]))) = q
	if h == 0 {
		b = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		b = i
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		b = i
		goto b
	}
	Fn2323(m, h)
	a = m.M
	b = i
b:
	if b != 0 {
		goto j
	}
	return 0
a:
	return e
c:
	Fn2323(m, A)
	a = m.M
	e = B
	goto a
e:
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	v = F + l0*76 + l1<<2
	G = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105])))
	if l2 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + 1
d:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105]))) = l2
	b = G
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		e = k
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	l = 0
	if u == l {
		A = c
		B = l
		goto c
	}
	e = l
	goto a
j:
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if H != 19659344 {
		return b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+12)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		e = f
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		e = f
		goto a
	}
	A = b
	B = f
	goto c
}
func Fn4962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, c, j, s, G, k, l, d, e, t, u, n, f, v, H, I int32
	var g, w, x, J, K, L, N, y, h, z, o, A, B, C, p, i int32
	var O, D, P, q, r, E, Q, R, b int32
	_ = N
	F = m.G0
	c = F - 16
	m.G0 = c
	j = l3 + 4
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	s = -1
	if s < l2 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, G, 16884651)
	a = m.M
	b = s
a:
	m.G0 = c + 16
	return b
e:
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(k+8)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l5 == 5 {
		goto f
	}
	e = -1
	t = Fn1784(m, l2)
	a = m.M
	if t == 0 {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = t
	if d&255 == 0 {
		goto b
	}
	u = l4 | -2147483648
	if l5 < 11 {
		C = u
		goto c
	}
	n = d
g:
	f = n & 255
	if uint32(f) < 16 {
		goto h
	}
	v = 4
	H = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(v)%32)))+uint32(_consts[108]))))
	g = H + v
i:
	w = Fn4942(m, l, k, j, u, base.I32_extend8_s(g), l5)
	a = m.M
	if w == 0 {
		goto j
	}
	if w < 0 {
		b = e
		goto a
	}
	x = l5 << 2
	J = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	N = Fn4454(m, L, 16998060, c)
	a = m.M
	y = l + g*76 + x
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
	if h == K {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105]))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		b = e
		goto a
	}
	o = -1
	A = z + o
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		b = o
		goto a
	}
	Fn2323(m, h)
	a = m.M
	b = o
	goto a
b:
	b = 0
	goto a
c:
	p = d
k:
	i = p & 255
	if 15 < uint32(i) {
		goto l
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[108]))))
	q = O
m:
	r = int32(1) << (uint(q) % 32)
	E = Fn4942(m, l, k, j, C, base.I32_extend8_s(q), l5)
	a = m.M
	if E == 0 {
		goto d
	}
	if 0 <= E {
		goto n
	}
	b = -1
	goto a
f:
	if d&255 == 0 {
		goto b
	}
	C = l4 | -2147483648
	goto c
h:
	I = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[108]))))
	g = I
	goto i
j:
	B = int32(1) << (uint(g) % 32)
	if f != B&255 {
		n = int32(int64(n) ^ int64(B))
		goto g
	}
	goto b
l:
	D = 4
	P = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(D)%32)))+uint32(_consts[108]))))
	q = P + D
	goto m
d:
	if i != r&255 {
		p = int32(int64(p) ^ int64(r))
		goto k
	}
	goto b
n:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	R = Q & int32(int64(r)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(R)
	goto d
}
func Fn5042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, v, k, l, w, x, y, n, z, Z, A, o, p, q, aa int32
	var r, ab, B, d, C, ac, ad, D, ae, E, F, G, b, af, ag, H int32
	var ah, ai, aj, ak, I, J, K, L, al, s, am, an, f, t, ao, u int32
	var ap, N, e, O, aq, ar, P, as, Q, R, S, c, at, au, T, av int32
	var aw, ax, ay, U, V, W, g, X, Y, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	j = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if j == 19618264 {
		goto k
	}
	v = 19618264
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto l
	}
	l = j
m:
	if l != v {
		goto n
	}
	p = 1
e:
	if p == 0 {
		goto o
	}
k:
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = *(*int32)(unsafe.Add(a, uint32(q+72)))
	if aa != 0 {
		goto p
	}
	return 19619644
o:
	L = 19619644
	al = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if al != 19579712 {
		h = L
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if s == 19659088 {
		h = L
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(s+4)))
	an = *(*int32)(unsafe.Add(a, _consts[110]))
	f = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, i, s, am)
	a = m.M
	if f != 0 {
		goto q
	}
	return 0
d:
	p = o
	goto e
l:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if y < 1 {
		o = x
		goto d
	}
	n = k + 16
	z = y
r:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if Z == v {
		goto s
	}
	A = z + -1
	if A == 0 {
		o = x
		goto d
	}
	n = n + 4
	z = A
	goto r
t:
	o = 0
	goto d
n:
	w = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if w != 0 {
		l = w
		goto m
	}
	goto t
s:
	p = 1
	goto e
p:
	r = 0
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(ab+56)))
	if B == r {
		b = r
		goto b
	}
	d = B
u:
	C = int32(*(*int8)(unsafe.Add(a, uint32(d+38))))
	if 2 < C {
		goto v
	}
	if C == 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ad & -2
	ae = *(*int32)(unsafe.Add(a, uint32(D+120)))
	if uint32(D+ae<<1+128) <= uint32(ac) {
		goto f
	}
v:
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if E != 0 {
		d = E
		goto u
	}
	b = r
b:
	if b == 0 {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, ag, 16990587)
		a = m.M
		return af
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
w:
	ah = *(*int32)(unsafe.Add(a, uint32(q+80)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(q+72)))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, ah, b, ai, i)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	if ak != 0 {
		goto x
	}
	K = 19619644
y:
	return K
f:
	F = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if F != 0 {
		b = F
		goto b
	}
	G = Fn4552(m, d)
	a = m.M
	if G != 0 {
		b = G
		goto b
	}
	Fn4479(m)
	a = m.M
	b = 0
	goto b
x:
	K = 0
	goto y
a:
	return h
q:
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = *(*int32)(unsafe.Add(a, uint32(t+72)))
	if ao != 0 {
		goto z
	}
	g = 19619644
h:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		h = g
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		h = g
		goto a
	}
	Fn2323(m, f)
	a = m.M
	h = g
	goto a
z:
	u = 0
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(ap+56)))
	if N == u {
		c = u
		goto c
	}
	e = N
A:
	O = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < O {
		goto B
	}
	if O == 1 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	P = ar & -2
	as = *(*int32)(unsafe.Add(a, uint32(P+120)))
	if uint32(P+as<<1+128) <= uint32(aq) {
		goto i
	}
B:
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if Q != 0 {
		e = Q
		goto A
	}
	c = u
c:
	if c == 0 {
		at = 0
		au = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, au, 16990587)
		a = m.M
		g = at
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
C:
	av = *(*int32)(unsafe.Add(a, uint32(t+80)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(t+72)))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, av, c, aw, f)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	if ay != 0 {
		goto D
	}
	W = 19619644
E:
	g = W
	goto h
i:
	R = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if R != 0 {
		c = R
		goto c
	}
	S = Fn4552(m, e)
	a = m.M
	if S != 0 {
		c = S
		goto c
	}
	Fn4479(m)
	a = m.M
	c = 0
	goto c
D:
	W = 0
	goto E
}
func Fn5045(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, l, z, c, n, A, B, o, C, D, E, F, G, e, H, p int32
	var I, J, K, L, f, q, N, O, P, Q, g, R, r, S, T, U int32
	var V, W, d, s, X, Y, t, Z, aa, ab, ac, ad, h, u, ae, af int32
	var ag, ah, ai, i, v, aj, ak, al, am, an, ao, j, w, ap, aq, ar int32
	var as, at, au, k, x, av, aw, ax, ay, az, aA, b int32
	y = 0
	l = -1
	z = 7
	c = Fn2328(m, 19660336)
	a = m.M
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = y
		*(*int32)(unsafe.Add(a, uint32(c+8))) = 1896
		n = Fn4956(m, z, y, c)
		a = m.M
		if n == 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(n)))
			if 1073741823 < A {
			} else {
				B = A + -1
				*(*int32)(unsafe.Add(a, uint32(n))) = B
				if B != 0 {
				} else {
					Fn2323(m, n)
					a = m.M
				}
			}
		}
		o = Fn4956(m, z, 1, c)
		a = m.M
		if o == 0 {
		} else {
			C = *(*int32)(unsafe.Add(a, uint32(o)))
			if 1073741823 < C {
			} else {
				D = C + -1
				*(*int32)(unsafe.Add(a, uint32(o))) = D
				if D != 0 {
				} else {
					Fn2323(m, o)
					a = m.M
				}
			}
		}
		E = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = F
			if F != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
		G = 0
	} else {
		G = -1
	}
	if G != 0 {
		b = l
	} else {
		e = Fn2328(m, 19660336)
		a = m.M
		if e == 0 {
			b = l
		} else {
			H = 0
			*(*int32)(unsafe.Add(a, uint32(e+12))) = H
			*(*int32)(unsafe.Add(a, uint32(e+8))) = 1897
			p = Fn4956(m, 7, 14, e)
			a = m.M
			if p == H {
			} else {
				I = *(*int32)(unsafe.Add(a, uint32(p)))
				if 1073741823 < I {
				} else {
					J = I + -1
					*(*int32)(unsafe.Add(a, uint32(p))) = J
					if J != 0 {
					} else {
						Fn2323(m, p)
						a = m.M
					}
				}
			}
			K = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < K {
			} else {
				L = K + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = L
				if L != 0 {
				} else {
					Fn2323(m, e)
					a = m.M
				}
			}
			f = Fn2328(m, 19660336)
			a = m.M
			if f == 0 {
				b = l
			} else {
				*(*int32)(unsafe.Add(a, uint32(f+12))) = 3
				*(*int32)(unsafe.Add(a, uint32(f+8))) = 1898
				q = Fn4956(m, 7, 2, f)
				a = m.M
				if q == 0 {
				} else {
					N = *(*int32)(unsafe.Add(a, uint32(q)))
					if 1073741823 < N {
					} else {
						O = N + -1
						*(*int32)(unsafe.Add(a, uint32(q))) = O
						if O != 0 {
						} else {
							Fn2323(m, q)
							a = m.M
						}
					}
				}
				P = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < P {
				} else {
					Q = P + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = Q
					if Q != 0 {
					} else {
						Fn2323(m, f)
						a = m.M
					}
				}
				g = Fn2328(m, 19660336)
				a = m.M
				if g == 0 {
					b = l
				} else {
					R = 3
					*(*int32)(unsafe.Add(a, uint32(g+12))) = R
					*(*int32)(unsafe.Add(a, uint32(g+8))) = 1899
					r = Fn4956(m, 7, R, g)
					a = m.M
					if r == 0 {
					} else {
						S = *(*int32)(unsafe.Add(a, uint32(r)))
						if 1073741823 < S {
						} else {
							T = S + -1
							*(*int32)(unsafe.Add(a, uint32(r))) = T
							if T != 0 {
							} else {
								Fn2323(m, r)
								a = m.M
							}
						}
					}
					U = *(*int32)(unsafe.Add(a, uint32(g)))
					if 1073741823 < U {
					} else {
						V = U + -1
						*(*int32)(unsafe.Add(a, uint32(g))) = V
						if V != 0 {
						} else {
							Fn2323(m, g)
							a = m.M
						}
					}
					W = 7
					d = Fn2328(m, 19660336)
					a = m.M
					if d != 0 {
						*(*int32)(unsafe.Add(a, uint32(d+12))) = 1
						*(*int32)(unsafe.Add(a, uint32(d+8))) = 1900
						s = Fn4956(m, W, 11, d)
						a = m.M
						if s == 0 {
						} else {
							X = *(*int32)(unsafe.Add(a, uint32(s)))
							if 1073741823 < X {
							} else {
								Y = X + -1
								*(*int32)(unsafe.Add(a, uint32(s))) = Y
								if Y != 0 {
								} else {
									Fn2323(m, s)
									a = m.M
								}
							}
						}
						t = Fn4956(m, W, 10, d)
						a = m.M
						if t == 0 {
						} else {
							Z = *(*int32)(unsafe.Add(a, uint32(t)))
							if 1073741823 < Z {
							} else {
								aa = Z + -1
								*(*int32)(unsafe.Add(a, uint32(t))) = aa
								if aa != 0 {
								} else {
									Fn2323(m, t)
									a = m.M
								}
							}
						}
						ab = *(*int32)(unsafe.Add(a, uint32(d)))
						if 1073741823 < ab {
						} else {
							ac = ab + -1
							*(*int32)(unsafe.Add(a, uint32(d))) = ac
							if ac != 0 {
							} else {
								Fn2323(m, d)
								a = m.M
							}
						}
						ad = 0
					} else {
						ad = -1
					}
					if ad != 0 {
						b = l
					} else {
						h = Fn2328(m, 19660336)
						a = m.M
						if h != 0 {
							*(*int32)(unsafe.Add(a, uint32(h+12))) = 2
							*(*int32)(unsafe.Add(a, uint32(h+8))) = 1901
							u = Fn4956(m, 7, 5, h)
							a = m.M
							if u == 0 {
							} else {
								ae = *(*int32)(unsafe.Add(a, uint32(u)))
								if 1073741823 < ae {
								} else {
									af = ae + -1
									*(*int32)(unsafe.Add(a, uint32(u))) = af
									if af != 0 {
									} else {
										Fn2323(m, u)
										a = m.M
									}
								}
							}
							ag = *(*int32)(unsafe.Add(a, uint32(h)))
							if 1073741823 < ag {
							} else {
								ah = ag + -1
								*(*int32)(unsafe.Add(a, uint32(h))) = ah
								if ah != 0 {
								} else {
									Fn2323(m, h)
									a = m.M
								}
							}
							ai = 0
						} else {
							ai = -1
						}
						if ai != 0 {
							b = -1
						} else {
							i = Fn2328(m, 19660336)
							a = m.M
							if i != 0 {
								*(*int32)(unsafe.Add(a, uint32(i+12))) = 3
								*(*int32)(unsafe.Add(a, uint32(i+8))) = 1902
								v = Fn4956(m, 7, 13, i)
								a = m.M
								if v == 0 {
								} else {
									aj = *(*int32)(unsafe.Add(a, uint32(v)))
									if 1073741823 < aj {
									} else {
										ak = aj + -1
										*(*int32)(unsafe.Add(a, uint32(v))) = ak
										if ak != 0 {
										} else {
											Fn2323(m, v)
											a = m.M
										}
									}
								}
								al = *(*int32)(unsafe.Add(a, uint32(i)))
								if 1073741823 < al {
								} else {
									am = al + -1
									*(*int32)(unsafe.Add(a, uint32(i))) = am
									if am != 0 {
									} else {
										Fn2323(m, i)
										a = m.M
									}
								}
								an = 0
							} else {
								an = -1
							}
							if an != 0 {
								b = -1
							} else {
								ao = 7
								j = Fn2328(m, 19660336)
								a = m.M
								if j != 0 {
									*(*int32)(unsafe.Add(a, uint32(j+12))) = 2
									*(*int32)(unsafe.Add(a, uint32(j+8))) = 1903
									w = Fn4956(m, ao, ao, j)
									a = m.M
									if w == 0 {
									} else {
										ap = *(*int32)(unsafe.Add(a, uint32(w)))
										if 1073741823 < ap {
										} else {
											aq = ap + -1
											*(*int32)(unsafe.Add(a, uint32(w))) = aq
											if aq != 0 {
											} else {
												Fn2323(m, w)
												a = m.M
											}
										}
									}
									ar = *(*int32)(unsafe.Add(a, uint32(j)))
									if 1073741823 < ar {
									} else {
										as = ar + -1
										*(*int32)(unsafe.Add(a, uint32(j))) = as
										if as != 0 {
										} else {
											Fn2323(m, j)
											a = m.M
										}
									}
									at = 0
								} else {
									at = -1
								}
								if at != 0 {
									b = -1
								} else {
									au = 7
									k = Fn2328(m, 19660336)
									a = m.M
									if k != 0 {
										*(*int32)(unsafe.Add(a, uint32(k+12))) = au
										*(*int32)(unsafe.Add(a, uint32(k+8))) = 1904
										x = Fn4956(m, au, 6, k)
										a = m.M
										if x == 0 {
										} else {
											av = *(*int32)(unsafe.Add(a, uint32(x)))
											if 1073741823 < av {
											} else {
												aw = av + -1
												*(*int32)(unsafe.Add(a, uint32(x))) = aw
												if aw != 0 {
												} else {
													Fn2323(m, x)
													a = m.M
												}
											}
										}
										ax = *(*int32)(unsafe.Add(a, uint32(k)))
										if 1073741823 < ax {
										} else {
											ay = ax + -1
											*(*int32)(unsafe.Add(a, uint32(k))) = ay
											if ay != 0 {
											} else {
												Fn2323(m, k)
												a = m.M
											}
										}
										az = 0
									} else {
										az = -1
									}
									if az != 0 {
										aA = -1
									} else {
										aA = 0
									}
									b = aA
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn5105(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, k, b, x, V, y, z, A, B, e, W, c, l, C, n, D int32
	var E, o, F, G, X, p, H, Y, f, I, g, Z, aa, h, q, J int32
	var K, L, N, O, i, ab, d, r, P, s, Q, R, t, S, T, ac int32
	var u, U, ad, v, ae, j, af int32
	_, _ = Y, ad
	w = l0
	k = l1 + 16
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	x = l1 + 20
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if b == V {
		goto f
	}
	g = b
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(w)
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	h = Z
	q = aa
g:
	if q != h {
		j = q
		goto b
	}
	if h == 0 {
		goto a
	}
	J = h
h:
	K = l1 + 24
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = J - L
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O != 0 {
		goto i
	}
	i = l1 + 12
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	d = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if 16777216 < d {
		goto j
	}
	r = d + 1024
k:
	P = 1
	if P < r {
		goto l
	}
	s = P
m:
	if s <= d^2147483647 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = 3
	return
o:
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = 0
	return
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = j + 1
	af = int32(uint32(w) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(af)
	goto a
f:
	if b == 0 {
		goto a
	}
	y = l1 + 24
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = b - z
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B != 0 {
		goto p
	}
	e = l1 + 12
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if 16777216 < c {
		goto q
	}
	l = c + 1024
r:
	C = 1
	if C < l {
		goto s
	}
	n = C
t:
	if n <= c^2147483647 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = 3
	J = b
	goto h
p:
	H = 1
	Y = Fn9501(m, z, H, A, B)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = f
	I = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if I-f < H {
		h = I
		q = f
		goto g
	}
	g = f
	goto e
u:
	D = n + c
	E = Fn816(m, e, D)
	a = m.M
	if -1 < E {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	if G != 0 {
		goto c
	}
	Fn2323(m, o)
	a = m.M
c:
	if E != 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	p = X + 16
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = p
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = p + D
	g = p + A
	goto e
q:
	l = int32(uint32(c) >> 3)
	goto r
s:
	n = l
	goto t
i:
	U = 1
	ad = Fn9501(m, L, U, N, O)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = v
	ae = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if ae-v < U {
		goto a
	}
	j = v
	goto b
n:
	Q = s + d
	R = Fn816(m, i, Q)
	a = m.M
	if -1 < R {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	if T != 0 {
		goto d
	}
	Fn2323(m, t)
	a = m.M
d:
	if R == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = 0
	return
j:
	r = int32(uint32(d) >> 3)
	goto k
l:
	s = r
	goto m
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	u = ac + 16
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = u
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = u + Q
	j = u + N
	goto b
}
func Fn5526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, g, b, D, E, F, r, s, G, aw, t, H, ax, I, u, ay int32
	var J, az, K, h, L, aA, aB, N, aC, i, j, aD, aE, O, c, P int32
	var Q, R, S, T, v, U, aF, V, aG, W, k, X, Y, l, n, aH int32
	var aI, Z, d, aa, ab, ac, ad, w, ae, aJ, af, aK, ag, ah, ai, o int32
	var p, aL, aM, aj, e, ak, al, am, an, x, ao, aN, ap, aO, y, aP int32
	var aQ, aq, z, A, aR, aS, aT, ar, as, aU, B, at, au, av, f int32
	var aV, aW, C int64
	q = 0
	g = Fn1785(m, l3)
	a = m.M
	if g == 0 {
		f = q
		goto a
	}
	b = Fn2328(m, 19848644)
	a = m.M
	if b != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		f = q
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E == 0 {
		av = g
		goto d
	}
	f = q
a:
	return f
d:
	Fn2323(m, av)
	a = m.M
	f = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g
	*(*int32)(unsafe.Add(a, uint32(b+88))) = l0
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < F {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + 1
i:
	aV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b+76))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b+68))) = aW
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b+20))) = C
	*(*int64)(unsafe.Add(a, uint32(b+28))) = C
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = r
	*(*int64)(unsafe.Add(a, uint32(b+44))) = C
	s = b + 60
	G = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	aw = G & 65532
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aw)
	t = b + 52
	H = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ax = H & 251
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l2
	I = l0 + 4
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	if u == r {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u+48)))
	if ay != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+40)))
	if uint32(J+-3) < 4 {
		goto f
	}
	if J != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 1
e:
	az = H & 248
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(az)
	K = G & 49152
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(K)
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b+84))) = h
	*(*int32)(unsafe.Add(a, uint32(b+64))) = h
	*(*int32)(unsafe.Add(a, uint32(b+56))) = h
	L = *(*int32)(unsafe.Add(a, uint32(I)))
	if L == h {
		goto c
	}
	if l2 != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(L+40)))
	if aA != 1 {
		goto c
	}
	aB = K | 512
	*(*uint16)(unsafe.Add(a, uint32(b+60))) = uint16(aB)
c:
	N = b + 12
	aC = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	if j == aC {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16]))) = aE + -1
	Fn2386(m, j)
	a = m.M
	c = j
k:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	v = c + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = v
	U = c + -4
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | aF&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = P
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = P
	V = Q + 3824
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = v
	W = c
l:
	*(*int32)(unsafe.Add(a, uint32(N))) = W
	k = 0
	X = b + 24
	Y = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	if n == Y {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86]))) = aI + -1
	Fn2386(m, n)
	a = m.M
	d = n
n:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	w = d + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	ae = d + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | aJ&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = k
	*(*int32)(unsafe.Add(a, uint32(d+8))) = k
	af = aa + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = w
	ag = d
o:
	*(*int32)(unsafe.Add(a, uint32(X))) = ag
	ah = 0
	ai = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	if p == ai {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86]))) = aM + -1
	Fn2386(m, p)
	a = m.M
	e = p
q:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+3836)))
	am = al + 4
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	x = e + -8
	*(*int32)(unsafe.Add(a, uint32(an))) = x
	ao = e + -4
	aN = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an | aN&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ah
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ah
	ap = ak + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = al
	*(*int32)(unsafe.Add(a, uint32(am))) = x
	y = e
r:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = y
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	if aP == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if aQ == 0 {
		goto b
	}
	if y == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	A = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if aR&32 != 0 {
		goto s
	}
	if A == 19614240 {
		goto t
	}
	aS = Fn2866(m, A, 19614240)
	a = m.M
	if aS == 0 {
		goto u
	}
t:
	aT = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aT, 16789825)
	a = m.M
	B = -1
g:
	if B <= -1 {
		goto b
	}
	return b
j:
	O = Fn4588(m, 19611248)
	a = m.M
	if O != 0 {
		c = O
		goto k
	}
	Fn1928(m, 19614452)
	a = m.M
	W = 0
	goto l
v:
	ag = Y
	goto o
m:
	Z = Fn4588(m, 19608672)
	a = m.M
	if Z == 0 {
		goto v
	}
	d = Z
	goto n
w:
	y = ai
	goto r
p:
	aj = Fn4588(m, 19608672)
	a = m.M
	if aj == 0 {
		goto w
	}
	e = aj
	goto q
b:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		f = k
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		f = k
		goto a
	}
	av = b
	goto d
s:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
x:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
y:
	aU = Fn1946(m, aq, z, b)
	a = m.M
	B = aU
	goto g
u:
	Fn4503(m, 16937485, 2799)
	a = m.M
	B = -1
	goto g
}
func Fn5544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var av, d, A, aw, b, l, f, B, C, D, r, E, s, F, G, ax int32
	var H, I, J, K, h, j, n, ay, t, az, aA, L, k, o, aB, N int32
	var O, P, Q, R, i, S, T, aC, U, V, W, aD, X, aE, p, g int32
	var Y, c, Z, u, aa, aF, ab, aG, ac, aH, v, ad, ae, af, ag, ah int32
	var ai, w, aj, aI, ak, aJ, al, aK, x, aL, aM, aN, am, aO, aP, q int32
	var an, ao, aQ, aR, aS, aT, aU, aV, aW, ap, aX, aY, aq, ar, y, as int32
	var at, au, z, e int32
	var aZ, a0 int64
	av = m.G0
	d = av - 32
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A != 0 {
		b = A
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = aw
i:
	l = 0
	f = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if f < f {
		r = f
		goto f
	}
	if f <= -1 {
		goto j
	}
	r = f
f:
	E = r - l
	if 1 <= E {
		goto k
	}
	h = -1
l:
	if h == -1 {
		goto m
	}
	j = 0
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h < n {
		goto n
	}
	ay = Fn3457(m, b)
	a = m.M
	g = ay
b:
	if g != 0 {
		c = g
		goto d
	}
	e = l
a:
	m.G0 = d + 32
	return e
d:
	Z = 17003215
	u = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aa&64 == u {
		v = u
		goto g
	}
	aF = Fn9540(m, Z)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aF != ab {
		v = u
		goto g
	}
	if aa&32 == 0 {
		goto o
	}
	ac = b + 20
p:
	aH = Fn9530(m, ac, Z, ab)
	a = m.M
	v = base.B2i32(aH == 0)
g:
	if v != 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ae = 16
	af = *(*int32)(unsafe.Add(a, uint32(l1+ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	ai = 16942755
	w = 0
	aj = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	if aj&64 == w {
		x = w
		goto h
	}
	aI = Fn9540(m, ai)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aI != ak {
		x = w
		goto h
	}
	if aj&32 == 0 {
		goto r
	}
	al = c + 20
s:
	aK = Fn9530(m, al, ai, ak)
	a = m.M
	x = base.B2i32(aK == 0)
h:
	if x == 0 {
		goto t
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aM, 16942714)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = 1
	Fn4518(m, aN, ad, ag+am, af, ah+am)
	a = m.M
	q = aL
u:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		e = q
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao == 0 {
		z = q
		goto e
	}
	e = q
	goto a
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		c = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 1
	c = b
	goto d
j:
	B = f + f
	C = 0
	if C < B {
		goto v
	}
	D = C
w:
	r = D
	goto f
v:
	D = B
	goto w
k:
	s = *(*int32)(unsafe.Add(a, uint32(b+16)))
	F = int32(uint32(s)>>2) & 7
	if s&32 == 0 {
		goto x
	}
	if s&64 != 0 {
		goto y
	}
	G = 28
z:
	H = b + G
A:
	I = -1
	J = Fn3378(m, H+F*l, F, E, 46, 1)
	a = m.M
	if J == I {
		goto B
	}
	K = J + l
C:
	h = K
	goto l
x:
	ax = *(*int32)(unsafe.Add(a, uint32(b+28)))
	H = ax
	goto A
y:
	G = 20
	goto z
B:
	K = I
	goto C
n:
	if h < n {
		goto D
	}
	t = n
E:
	if !(-1 < t) {
		az = 0
		aA = *(*int32)(unsafe.Add(a, _consts[37]))
		Fn4467(m, aA, 16906276)
		a = m.M
		g = az
		goto b
	}
	L = 19697544
	if h < j {
		p = L
		goto c
	}
	if n <= j {
		p = L
		goto c
	}
	k = t - j
	o = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if o&64 == 0 {
		goto F
	}
	if o&32 == 0 {
		goto G
	}
	N = b + 20
H:
	O = N + j
	if k != 1 {
		goto I
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	Q = P & 255
	if P < 0 {
		goto J
	}
	R = Q*24 + 19724404
K:
	g = R
	goto b
D:
	t = h
	goto E
c:
	g = p
	goto b
F:
	V = b + 28
	W = int32(uint32(o)>>2) & 7
	if o&32 != 0 {
		X = V
		goto L
	}
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	X = aD
L:
	aE = Fn3316(m, W, X+W*j, k)
	a = m.M
	p = aE
	goto c
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b+28)))
	N = aB
	goto H
I:
	i = Fn3297(m, k, 127)
	a = m.M
	if i != 0 {
		goto M
	}
	g = 0
	goto b
J:
	R = Q<<5 + 19723380
	goto K
M:
	S = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if S&32 == 0 {
		goto N
	}
	if S&64 != 0 {
		goto O
	}
	T = 28
P:
	U = i + T
Q:
	if k == 0 {
		p = i
		goto c
	}
	base.MemoryCopy(m, U, O, k)
	g = i
	goto b
N:
	aC = *(*int32)(unsafe.Add(a, uint32(i+28)))
	U = aC
	goto Q
O:
	T = 20
	goto P
e:
	Fn2323(m, c)
	a = m.M
	e = z
	goto a
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+40)))
	if aR == 2 {
		goto R
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aT, 16869418)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ap = 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	Fn4518(m, aU, aV, aW+ap, aX, aY+ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		e = aS
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	y = 0
	if ar == y {
		z = y
		goto e
	}
	e = y
	goto a
o:
	aG = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ac = aG
	goto p
t:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aZ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = a0
	aP = Fn5532(m, l0, c, 128, aO, d)
	a = m.M
	q = aP
	goto u
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	al = aJ
	goto s
R:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		e = 1
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	au = 1
	if at != 0 {
		e = au
		goto a
	}
	z = au
	goto e
}
func Fn5598(m *base.Module, l0 int32) {
	a := m.M
	var ak, g, p, al, am, an, h, B, C, q, r, k, ao, D, s, E int32
	var ap, F, c, aq, ar, as, at, au, i, av, aw, G, ax, f, ay, az int32
	var H, I, t, aA, J, aB, aC, aD, u, K, L, b, N, v, w, l int32
	var x, O, P, y, Q, d, e, z, aE, aF, aG, R, S, aH, A, T int32
	var U, V, W, X, Y, n, j, Z, aa, ab, ac, ad, ae, af, ag, o int32
	var ah, ai int32
	var aj int64
	_ = au
	ak = m.G0
	g = ak - 16
	m.G0 = g
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if p != 0 {
		goto n
	}
	al = 0
	am = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if am == al {
		goto o
	}
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(g))) = aj
p:
	h = Fn9582(m, 1, 8)
	a = m.M
	if h == 0 {
		goto a
	}
	B = 0
	C = Fn9555(m, l0)
	a = m.M
	if 536870910 < uint32(C) {
		k = B
		goto h
	}
	q = C<<2 + 4
	r = Fn9577(m, q)
	a = m.M
	if r == 0 {
		k = B
		goto h
	}
	if q == 0 {
		goto q
	}
	base.MemoryCopy(m, r, l0, q)
q:
	k = r
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	if k != 0 {
		goto r
	}
	Fn9580(m, h)
	a = m.M
a:
	m.G0 = g + 16
	return
d:
	af = 0
	ag = p + 88
	o = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	if o == af {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto f
	}
	Fn2323(m, o)
	a = m.M
f:
	goto a
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
	goto d
i:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto j
	}
	Fn2323(m, n)
	a = m.M
j:
	if j == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto c
	}
	Fn2323(m, j)
	a = m.M
	goto c
g:
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if aE&32 != 0 {
		goto s
	}
	if z == 19614240 {
		goto t
	}
	aF = Fn2866(m, z, 19614240)
	a = m.M
	if aF == 0 {
		goto u
	}
t:
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aG, 16789825)
	a = m.M
	A = -1
k:
	if A < 0 {
		n = d
		j = e
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	Fn2323(m, d)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto m
	}
	Fn2323(m, e)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, _consts[112])) = h
	goto a
n:
	ap = m.G0
	F = 16
	c = ap - F
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, _consts[113]))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if ar&F != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 19705912
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	au = Fn4454(m, at, 17030080, c)
	a = m.M
	b = as
b:
	m.G0 = c + 16
	if b == 0 {
		goto d
	}
	N = l0 + -4
x:
	v = N + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto y
	}
	if w != 61 {
		N = v
		goto x
	}
y:
	if w != 0 {
		goto z
	}
	l = 0
A:
	if l != 0 {
		goto B
	}
	x = Fn3305(m, l0, -1)
	a = m.M
	if x == 0 {
		goto c
	}
	O = 19571608
	P = *(*int32)(unsafe.Add(a, _consts[114]))
	if 1073741823 < P {
		d = x
		e = O
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = P + 1
	d = x
	e = O
	goto g
o:
	an = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(an)
	Fn5269(m, g, 19665168)
	a = m.M
	goto p
r:
	ao = 0
	D = *(*int32)(unsafe.Add(a, _consts[112]))
	if D == ao {
		goto v
	}
	s = D
C:
	E = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if E != 0 {
		s = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = h
	goto a
w:
	i = 0
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+8)))
	G = *(*int32)(unsafe.Add(a, uint32(aw+3840)))
	if G != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
e:
	t = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if t == 0 {
		b = i
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p+8)))
	J = *(*int32)(unsafe.Add(a, uint32(aA+3840)))
	if J != 0 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4467(m, aB, 16899179)
	a = m.M
F:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		b = i
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	if L != 0 {
		b = i
		goto b
	}
	Fn2323(m, u)
	a = m.M
	b = i
	goto b
D:
	ax = Fn1954(m, G, 19705912, c+12)
	a = m.M
	if ax < 0 {
		b = i
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&32 != 0 {
		b = f
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
	goto e
E:
	aC = Fn1964(m, J, 19705912, t)
	a = m.M
	if aC != 0 {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = aD
	goto b
B:
	y = Fn3305(m, l0, (l-l0)>>2)
	a = m.M
	if y == 0 {
		goto c
	}
	Q = Fn3305(m, l+4, -1)
	a = m.M
	if Q != 0 {
		d = y
		e = Q
		goto g
	}
	n = y
	j = 0
	goto i
z:
	l = v
	goto A
s:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
G:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
H:
	aH = Fn1946(m, b, d, e)
	a = m.M
	A = aH
	goto k
u:
	Fn4503(m, 16937485, 2799)
	a = m.M
	A = -1
	goto k
}
func Fn5946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, A, aM, p, B, g, I, J, K, L, N, aN, O, P, Q, R int32
	var q, r, aO, aP, S, h, T, U, V, W, C, X, aQ, Y, aR, b int32
	var D, o, aS, aT, c, aU, i, aV, s, t, aW, aX, Z, aa, ab, E int32
	var ac, ad, d, aY, aZ, a0, a1, ae, af, ag, ah, F, ai, a2, aj, a3 int32
	var u, j, a4, a5, a6, ak, al, am, an, v, a7, e, a8, k, a9, w int32
	var x, ba, bb, ao, ap, aq, G, ar, as, f, bc, bd, be, bf, at, au int32
	var av, aw, H, ax, bg, ay, bh, y, l, bi, bj, bk, az, aA, aB, aC int32
	var aD, aE, z, aF, aG, aH, aI, n int32
	var aJ, aK int64
	aL = m.G0
	A = aL - 16
	m.G0 = A
	if l3 == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	B = aM
f:
	g = 0
	I = Fn4625(m, l1, l2, g, l3, 19854908, g, g, g, g, A+12)
	a = m.M
	if I == g {
		n = g
		goto c
	}
	J = I
	K = B
o:
	L = 0
	if l2 == L-K {
		P = L
		goto p
	}
	N = 0
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	O = Fn2345(m, aN)
	a = m.M
	if O < N {
		n = N
		goto c
	}
	P = O
p:
	Q = 0
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	if r == R {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86]))) = aP + -1
	Fn2386(m, r)
	a = m.M
	h = r
r:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = *(*int32)(unsafe.Add(a, uint32(T+3836)))
	V = U + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	C = h + -8
	*(*int32)(unsafe.Add(a, uint32(W))) = C
	X = h + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W | aQ&3
	*(*int32)(unsafe.Add(a, uint32(h+16))) = Q
	*(*int32)(unsafe.Add(a, uint32(h+8))) = Q
	Y = T + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	*(*int32)(unsafe.Add(a, uint32(V))) = C
	b = h
s:
	if b == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[115]))
	if D == 0 {
		n = b
		goto c
	}
	if P == 0 {
		goto t
	}
	o = D
u:
	aS = *(*int32)(unsafe.Add(a, uint32(o+3672)))
	if aS == 0 {
		goto v
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(o+3648)))
	if 0 <= aJ {
		goto w
	}
	c = 0
x:
	if c == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o+3664)))
	i = Fn1784(m, aU)
	a = m.M
	if i == 0 {
		z = c
		goto g
	}
	aV = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	if t == aV {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116]))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117]))) = aX + -1
	Fn2386(m, t)
	a = m.M
	d = t
z:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = i
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	aY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+85))))
	if aZ&64 != 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+85))))
	if a1&64 == 0 {
		u = d
		goto d
	}
A:
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	F = d + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = F
	ai = d + -4
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | a2&3
	aj = ae + 3824
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = F
	j = d
B:
	if j == 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+87))))
	if a5&2 != 0 {
		goto C
	}
	Fn4503(m, 16937432, 534)
	a = m.M
	ak = -1
D:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	if ak <= -1 {
		goto i
	}
v:
	an = *(*int32)(unsafe.Add(a, uint32(o+3644)))
	if an != 0 {
		o = an
		goto u
	}
	n = b
c:
	m.G0 = A + 16
	return n
n:
	p = 0
	if l1 == p {
		B = p
		goto f
	}
	if l2 == 0 {
		J = l1
		K = p
		goto o
	}
	B = p
	goto f
b:
	n = 0
	goto c
E:
	b = R
	goto s
q:
	S = Fn4588(m, 19608672)
	a = m.M
	if S == 0 {
		goto E
	}
	h = S
	goto r
j:
	Fn2323(m, b)
	a = m.M
	goto b
a:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI != 0 {
		goto b
	}
	goto j
g:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto a
	}
	Fn2323(m, z)
	a = m.M
	goto a
i:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE != 0 {
		goto b
	}
	goto j
t:
	v = D
F:
	aK = *(*int64)(unsafe.Add(a, uint32(v+3648)))
	if 0 <= aK {
		goto G
	}
	e = 0
H:
	if e == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v+3664)))
	k = Fn1784(m, a8)
	a = m.M
	if k == 0 {
		z = e
		goto g
	}
	a9 = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[116])))
	if x == a9 {
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[116]))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[117]))) = bb + -1
	Fn2386(m, x)
	a = m.M
	f = x
J:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = k
	*(*int32)(unsafe.Add(a, uint32(f+16))) = e
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	bc = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+85))))
	if bd&64 != 0 {
		goto K
	}
	be = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+85))))
	if bf&64 == 0 {
		y = f
		goto e
	}
K:
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	au = *(*int32)(unsafe.Add(a, uint32(at+3836)))
	av = au + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	H = f + -8
	*(*int32)(unsafe.Add(a, uint32(aw))) = H
	ax = f + -4
	bg = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw | bg&3
	ay = at + 3824
	bh = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bh + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(av))) = H
	l = f
L:
	if l == 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if bj&2 != 0 {
		goto M
	}
	Fn4503(m, 16937432, 534)
	a = m.M
	az = -1
N:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto k
	}
	Fn2323(m, l)
	a = m.M
k:
	if az < 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v+3644)))
	if aC != 0 {
		v = aC
		goto F
	}
	n = b
	goto c
w:
	aT = Fn1811(m, aJ)
	a = m.M
	c = aT
	goto x
d:
	j = u
	goto B
y:
	Z = Fn4590(m, 19637168, 2)
	a = m.M
	if Z != 0 {
		d = Z
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	E = 0
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		u = E
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		u = E
		goto d
	}
	Fn2323(m, i)
	a = m.M
	u = E
	goto d
C:
	a6 = Fn1699(m, b, 0, j)
	a = m.M
	ak = a6
	goto D
G:
	a7 = Fn1811(m, aK)
	a = m.M
	e = a7
	goto H
e:
	l = y
	goto L
I:
	ao = Fn4590(m, 19637168, 2)
	a = m.M
	if ao != 0 {
		f = ao
		goto J
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto m
	}
	Fn2323(m, e)
	a = m.M
m:
	G = 0
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		y = G
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		y = G
		goto e
	}
	Fn2323(m, k)
	a = m.M
	y = G
	goto e
M:
	bk = Fn1699(m, b, 0, l)
	a = m.M
	az = bk
	goto N
}
func Fn5956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, c, ad, v, n, A, o, w, B, f, ae, af, ag, g, ah, ai int32
	var aj, C, ak, k, D, l, al, am, an, h, ao, ap, aq, E, ar, F int32
	var as, G, x, y, i, r, at, b, au, H, p, av, aw, I, J, ax int32
	var K, L, ay, az, aA, e, N, aB, j, aC, aD, aE, O, aF, aG, P int32
	var Q, aH, R, aI, q, s, S, T, t, U, V, W, u, X, Y, Z int32
	var aa, aJ, aK, aL, ab, d int32
	var z int64
	_, _, _, _, _, _, _, _ = ak, ar, ax, ay, az, aA, aF, aK
	ac = m.G0
	c = ac - 48
	m.G0 = c
	if l3 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	v = ad + l2
f:
	n = 0
	A = Fn4625(m, l1, l2, n, l3, 19855392, 2, 3, n, n, c)
	a = m.M
	if A == n {
		d = n
		goto a
	}
	o = A
	w = v
i:
	B = 4
	f = *(*int32)(unsafe.Add(a, uint32(o+B)))
	ae = *(*int32)(unsafe.Add(a, uint32(f+B)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 != 0 {
		goto j
	}
	ag = m.G0
	g = ag - 16
	m.G0 = g
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	if f != 19619644 {
		goto k
	}
	C = 16896318
l:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17022568
	*(*int32)(unsafe.Add(a, uint32(g))) = 16877320
	ak = Fn4454(m, ah, 16823403, g)
	a = m.M
	m.G0 = g + 16
	d = 0
a:
	m.G0 = c + 48
	return d
h:
	if l1 == 0 {
		v = l2
		goto f
	}
	if l2&-2 != 2 {
		v = l2
		goto f
	}
	o = l1
	w = l2
	goto i
j:
	k = *(*int32)(unsafe.Add(a, uint32(o)))
	D = 0
	if w == 2 {
		x = D
		y = D
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if l == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&32 != 0 {
		goto m
	}
	an = m.G0
	h = an - 16
	m.G0 = h
	ao = *(*int32)(unsafe.Add(a, _consts[7]))
	if l != 19619644 {
		goto n
	}
	E = 16896318
o:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16795654
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17028745
	*(*int32)(unsafe.Add(a, uint32(h))) = 16877320
	ar = Fn4454(m, ao, 16823403, h)
	a = m.M
	m.G0 = h + 16
	d = 0
	goto a
k:
	ai = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	C = aj
	goto l
c:
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	r = 16864285
	at = m.G0
	b = at - 64
	m.G0 = b
	if k != 0 {
		goto p
	}
	au = Fn5303(m)
	a = m.M
	p = au
q:
	av = Fn5287(m, p)
	a = m.M
	if av == 0 {
		goto r
	}
	if y == 0 {
		e = p
		goto b
	}
	aw = Fn5288(m, p)
	a = m.M
	if aw == 5 {
		e = p
		goto b
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[95]))
	if k != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	ax = Fn4454(m, J, 16841643, b)
	a = m.M
	e = I
b:
	m.G0 = b + 64
	if e != 0 {
		goto t
	}
	d = 0
	goto a
g:
	F = 0
	as = *(*int32)(unsafe.Add(a, uint32(o+12)))
	G = Fn2345(m, as)
	a = m.M
	if G < F {
		d = F
		goto a
	}
	x = l
	y = G
	goto c
m:
	if w != 3 {
		goto g
	}
	x = l
	y = 0
	goto c
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	E = aq
	goto o
t:
	N = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if N == 19605664 {
		goto u
	}
	if N != 19578504 {
		goto v
	}
u:
	aB = m.G0
	j = aB - 16
	m.G0 = j
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	if f != 19619644 {
		goto w
	}
	O = 16896318
x:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16878775
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(j))) = 16877306
	aF = Fn4454(m, aC, 16823403, j)
	a = m.M
	m.G0 = j + 16
	d = 0
	goto a
p:
	H = Fn5305(m, k)
	a = m.M
	if H != 0 {
		p = H
		goto q
	}
	e = 0
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	aA = Fn4454(m, J, 16960397, b+16)
	a = m.M
	e = I
	goto b
r:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[95]))
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
		ay = Fn4454(m, L, 17003731, b+32)
		a = m.M
		e = K
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	az = Fn4454(m, L, 17003773, b+48)
	a = m.M
	e = K
	goto b
v:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	aG = Fn4391(m, i, f, 0, c+24)
	a = m.M
	if -1 < aG {
		goto y
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if Q != -5524 {
		goto z
	}
	Fn4479(m)
	a = m.M
	R = 0
A:
	aI = Fn4473(m, i, R)
	a = m.M
	if aI == 0 {
		U = -1
		goto B
	}
	q = Fn4461(m, i)
	a = m.M
	s = Fn1184(m, q)
	a = m.M
	if s != 0 {
		goto C
	}
	t = q
d:
	Fn4451(m, i, t)
	a = m.M
	U = 0
B:
	if -1 < U {
		d = P
		goto a
	}
	V = 0
	W = i + 88
	u = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	if u == V {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	if Y != 0 {
		goto e
	}
	Fn2323(m, u)
	a = m.M
e:
	d = P
	goto a
w:
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	O = aE
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	Z = c + 24
	aa = 0
	aJ = Fn5954(m, i, e, Z, aa, x, c+16)
	a = m.M
	aK = Fn4383(m, Z, aa)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aJ < 0 {
		goto D
	}
	ab = 19619644
E:
	d = ab
	goto a
z:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[88])))
	R = aH
	goto A
C:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		t = s
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		t = s
		goto d
	}
	Fn2323(m, q)
	a = m.M
	t = s
	goto d
D:
	ab = aL
	goto E
}
func Fn6085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var am, h, j, E, F, v, G, an, f, ao, ap, aq, n, ar, H, I int32
	var J, K, as, w, x, L, at, o, N, O, au, P, i, Q, R, y int32
	var av, S, aw, T, ax, ay, az, U, aA, aB, aC, aD, p, aE, V, W int32
	var aF, aG, aH, aI, X, Y, aJ, Z, aa, z, aK, k, q, ab, aL, aM int32
	var aN, g, aO, aP, aQ, aR, aS, aT, aU, r, ac, ad, c, aV, aW, A int32
	var aX, ae, af, aY, s, aZ, b, a0, a1, a2, a3, ag, a4, t, u, B int32
	var a5, a6, C, ah, a7, a8, a9, ba, bb, e, bc, ai, aj, D, bd, ak int32
	var al, d int32
	var l int64
	_, _, _ = aC, aI, aT
	am = m.G0
	h = am - 16
	m.G0 = h
	if l2 == 0 {
		goto f
	}
	if l3 != 2 {
		goto f
	}
	if l4 == 0 {
		v = l2
		goto m
	}
f:
	j = 0
	E = 2
	F = Fn4625(m, l2, l3, j, l4, 19858040, E, E, j, j, h+8)
	a = m.M
	if F == j {
		d = j
		goto a
	}
	v = F
m:
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	an = *(*int32)(unsafe.Add(a, uint32(v+4)))
	f = Fn509(m, an)
	a = m.M
	if f == 0 {
		goto n
	}
	if f != 0 {
		goto o
	}
	Fn4503(m, 16937622, 714)
	a = m.M
g:
	P = -1
p:
	i = P
h:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	Fn2323(m, f)
	a = m.M
i:
	if i != -1 {
		goto q
	}
n:
	y = 0
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(av+88)))
	if S == y {
		T = y
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = aw
r:
	if T == 0 {
		goto j
	}
	d = y
a:
	m.G0 = h + 16
	return d
s:
	az = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	U = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = base.I32_div_s(int32(2147483647), U)
	if i <= aA {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = Fn1228(m, aB)
	a = m.M
	d = 0
	goto a
j:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ay, 16884970)
	a = m.M
	d = ax
	goto a
q:
	if -1 < i {
		goto s
	}
	goto j
o:
	ao = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&1 == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aq, 16928100)
		a = m.M
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(15 < uint32(n)) {
		ar = *(*int32)(unsafe.Add(a, uint32(f+12)))
		i = ar * (1 - n&3)
		goto h
	}
	H = 3
	I = int32(uint32(n) >> (uint(H) % 32))
	J = n & H
	K = I<<2 + f
	as = *(*int32)(unsafe.Add(a, uint32(K+8)))
	w = as
	x = K + 4
	L = I + -1
u:
	if 3 < uint32(w) {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	o = at | w<<30
	N = L + -1
	if 0 < N {
		w = o
		x = x + -4
		L = N
		goto u
	}
	if o < 0 {
		goto v
	}
	i = o * (1 - J)
	goto h
d:
	au = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, au, 16800745)
	a = m.M
	goto g
v:
	if uint32(J) < 2 {
		goto d
	}
	O = -2147483648
	if o == O {
		P = O
		goto p
	}
	goto d
t:
	aD = m.G0
	p = aD - 16
	m.G0 = p
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aE&2 != 0 {
		goto w
	}
	W = 16893528
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	aI = Fn4454(m, aH, W, p)
	a = m.M
	X = aG
y:
	m.G0 = p + 16
	Y = 12
	aJ = *(*int32)(unsafe.Add(a, uint32(X+Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(aJ+Y)))
	aa = U * i
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	z = 0
	aK = m.G0
	k = aK - 16
	m.G0 = k
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if G == z {
		goto z
	}
	if Z != 0 {
		goto A
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if ab == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if aL == 0 {
		goto k
	}
	c = 0
b:
	m.G0 = k + 16
	if c == 0 {
		d = z
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if aW&8 != 0 {
		goto B
	}
	A = 0
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aX, 16816576)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = A
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		d = A
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = A
	goto a
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if V != 0 {
		X = V
		goto y
	}
	W = 16899772
	goto x
A:
	g = Fn2349(m, G, Z)
	a = m.M
	if g != 0 {
		goto C
	}
	c = 0
	goto b
k:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, q, aN, 16896653)
	a = m.M
	c = aM
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	aO = Fn2373(m, g)
	a = m.M
	if aO != 0 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = Fn4459(m, q, aS, 16904163, k)
	a = m.M
	r = aR
E:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		c = r
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		c = r
		goto b
	}
	Fn2323(m, g)
	a = m.M
	c = r
	goto b
D:
	aU = Fn910(m, q, g, 16866201, h)
	a = m.M
	r = aU
	goto E
B:
	aY = *(*int32)(unsafe.Add(a, uint32(c+8)))
	s = 0
	aZ = m.G0
	b = aZ - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	a0 = Fn524(m, c, b, s)
	a = m.M
	if a0 != 0 {
		e = s
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a1 == 1 {
		goto F
	}
	Fn519(m, b)
	a = m.M
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a3, 16928068)
	a = m.M
	e = a2
c:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bc == 0 {
		goto G
	}
	Fn519(m, b)
	a = m.M
G:
	m.G0 = b + 48
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	if e == 0 {
		d = z
		goto a
	}
	if aY != aa {
		goto H
	}
	d = e
	goto a
F:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	u = base.I32_div_s(ag, t)
	B = u * t
	if ag-B != 0 {
		Fn519(m, b)
		a = m.M
		a5 = 0
		a6 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, a6, 16883683)
		a = m.M
		e = a5
		goto c
	}
	if u < 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if C^2147483647 < u {
		goto I
	}
	ah = C + u
	a7 = base.I32_div_s(int32(2147483647), t)
	if ah <= a7 {
		goto J
	}
I:
	Fn519(m, b)
	a = m.M
	a8 = Fn4493(m)
	a = m.M
	e = a8
	goto c
e:
	Fn519(m, b)
	a = m.M
	e = 19619644
	goto c
J:
	a9 = Fn6058(m, l0, ah)
	a = m.M
	if a9 == -1 {
		Fn519(m, b)
		a = m.M
		e = s
		goto c
	}
	if B == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, ba+C*t, bb, B)
	goto e
H:
	D = 0
	bd = *(*int32)(unsafe.Add(a, _consts[118]))
	Fn4467(m, bd, 16816884)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		d = D
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		d = D
		goto a
	}
	Fn2323(m, e)
	a = m.M
	d = D
	goto a
}
func Fn6235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, p, x, V, y, W, X, z, q, Y, i, Z, A, B, C, f int32
	var c, aa, D, d, j, E, F, G, ab, r, b, ac, s, H, ad, I int32
	var ae, af, J, t, ag, k, l, ah, K, L, N, g, e, ai, O, P int32
	var aj, Q, n, R, ak, S, o, T, al, u, v, h, am, w int32
	_, _, _, _, _, _, _, _, _, _ = U, V, W, Z, aa, ac, ad, ae, ah, ai
	U = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if p != 0 {
		goto h
	}
	x = 1
i:
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(x)
	if p != 0 {
		V = Fn5057(m, 19949520, -1, 1)
		a = m.M
	}
	y = *(*int32)(unsafe.Add(a, _consts[120]))
	if 7 < uint32(y) {
		q = y
		goto j
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[121]))
	z = X * 1082527
	*(*int32)(unsafe.Add(a, _consts[121])) = z
	q = z
j:
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[120])) = int32(uint32(q) >> 3)
	i = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	Z = base.B2i32(i == 1)
	if i == 1 {
		goto k
	}
	A = i
l:
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(A)
	if i == 1 {
		goto c
	}
	B = 19949520
	C = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if C&1 == 0 {
		goto d
	}
	f = C
m:
	if f&2 == 0 {
		goto n
	}
	Fn5157(m, B, 1905, B)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&7 == 4 {
		goto o
	}
	if d != 0 {
		goto p
	}
	return 0
h:
	x = p
	goto i
k:
	A = Y
	goto l
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto d
n:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	aa = base.B2i32(c == f&255)
	if c == f&255 {
		goto r
	}
	D = c
s:
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(D)
	if c == f&255 {
		goto c
	}
	if c&1 != 0 {
		f = c
		goto m
	}
	goto q
r:
	D = 0
	goto s
a:
	return w
o:
	if d != 0 {
		goto t
	}
	return 0
p:
	j = d
u:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if E == l1 {
		w = j
		goto a
	}
	if uint32(l1) < uint32(E) {
		goto v
	}
	F = 8
w:
	G = *(*int32)(unsafe.Add(a, uint32(j+F)))
	if G != 0 {
		j = G
		goto u
	}
	return 0
v:
	F = 4
	goto w
t:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab == l1 {
		w = d
		goto a
	}
	r = l0
	b = d
x:
	ac = 0
	s = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if s != 0 {
		goto y
	}
	H = 1
z:
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(H)
	if s != 0 {
		ad = Fn5057(m, 19949520, -1, 1)
		a = m.M
	}
	I = *(*int32)(unsafe.Add(a, _consts[120]))
	if 1 < uint32(I) {
		t = I
		goto A
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[121]))
	J = af * 1082527
	*(*int32)(unsafe.Add(a, _consts[121])) = J
	t = J
A:
	ag = 0
	k = 1
	*(*int32)(unsafe.Add(a, _consts[120])) = int32(uint32(t) >> (uint(k) % 32))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	ah = base.B2i32(l == k)
	if l == k {
		goto B
	}
	K = l
C:
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(K)
	if l == k {
		goto e
	}
	L = 19949520
	N = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if N&1 == 0 {
		goto f
	}
	g = N
D:
	if g&2 == 0 {
		goto E
	}
	Fn5157(m, L, 1905, L)
	a = m.M
e:
	P = t & 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(aj) <= uint32(l1) {
		goto F
	}
	Q = b + 4
	n = *(*int32)(unsafe.Add(a, uint32(Q)))
	if n != 0 {
		goto G
	}
	return 0
H:
	w = h
	goto a
y:
	H = s
	goto z
B:
	K = ag
	goto C
f:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	goto f
E:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	ai = base.B2i32(e == g&255)
	if e == g&255 {
		goto J
	}
	O = e
K:
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(O)
	if e == g&255 {
		goto e
	}
	if e&1 != 0 {
		g = e
		goto D
	}
	goto I
J:
	O = 0
	goto K
b:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if am != l1 {
		r = v
		b = h
		goto x
	}
	goto H
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = u
	v = r
	h = u
	goto b
F:
	S = b + 8
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	if o != 0 {
		goto L
	}
	return 0
G:
	if P != 0 {
		v = Q
		h = n
		goto b
	}
	R = n + 8
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ak
	*(*int32)(unsafe.Add(a, uint32(R))) = b
	u = n
	goto g
L:
	if P != 0 {
		v = S
		h = o
		goto b
	}
	T = o + 4
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = al
	*(*int32)(unsafe.Add(a, uint32(T))) = b
	u = o
	goto g
}
func Fn6295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, z, A, B, k, g, l, C, D, n, h, c, i, E, F int32
	var G, W, d, X, H, I, b, o, p, q, r, Y, Z, J, j, s int32
	var e, K, L, N, O, P, t, Q, u, R, S, v, T, f, U, aa int32
	var w, V, ab, ac int32
	_, _ = Z, ac
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 3
	A = l1 >> (uint(z) % 32)
	B = y & A
	k = x + B<<(uint(z)%32)
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
		c = k
		i = g
		goto a
	}
	if g == l1 {
		c = k
		i = g
		goto a
	}
	l = A
	C = B
c:
	D = l + C*5 + 1
	n = x + D&y<<3
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	if h == 0 {
		c = n
		i = h
		goto a
	}
	if h != l1 {
		l = int32(uint32(l) >> 5)
		C = D
		goto c
	}
	c = n
	i = h
a:
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l2
e:
	V = 0
f:
	return V
g:
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = Fn1228(m, ab)
	a = m.M
	return -1
d:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < E {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	F = 4
	*(*int32)(unsafe.Add(a, uint32(c+F))) = l2
	G = l0 + F
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	d = W + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	if 1431655765 < uint32(d) {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(d*3) < uint32(X<<1) {
		V = 0
		goto f
	}
i:
	if 50000 < uint32(d) {
		goto j
	}
	H = 2
k:
	I = d << (uint(H) % 32)
	if I < 0 {
		goto g
	}
	b = 8
l:
	if uint32(b) < uint32(I) {
		b = b << 1
		goto l
	}
	o = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 268435455 < uint32(b) {
		goto m
	}
	q = b << 3
	r = Fn2579(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	if r != 0 {
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = Fn1228(m, Y)
	a = m.M
	return -1
j:
	H = 1
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + -1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	if q == 0 {
		goto o
	}
	base.MemoryFill(m, r, int32(0), q)
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if J == 0 {
		goto p
	}
	j = p
	s = J
q:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		w = s
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = 3
	O = e >> (uint(N) % 32)
	P = L & O
	t = K + P<<(uint(N)%32)
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if Q == 0 {
		f = t
		goto b
	}
	if Q == e {
		f = t
		goto b
	}
	u = O
	R = P
s:
	S = u + R*5 + 1
	v = K + S&L<<3
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if T == 0 {
		f = v
		goto b
	}
	if T != e {
		u = int32(uint32(u) >> 5)
		R = S
		goto s
	}
	f = v
b:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	U = 4
	aa = *(*int32)(unsafe.Add(a, uint32(j+U)))
	*(*int32)(unsafe.Add(a, uint32(f+U))) = aa
	w = s + -1
r:
	if w != 0 {
		j = j + 8
		s = w
		goto q
	}
p:
	Fn2582(m, p)
	a = m.M
	goto e
}
func Fn6301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, c, af, I, u, ag, v, j, ah, J, ai, K, aj, ak, al, L int32
	var am, an, d, ao, k, N, ap, O, aq, P, ar, b, Q, as, at, R int32
	var w, au, x, l, av, S, aw, T, ax, ay, az, U, aA, aB, e, n int32
	var y, z, q, A, B, C, r, V, s, t, aC, aD, aE, aF, aG, f int32
	var W, aH, X, o, D, g, aI, aJ, E, Y, Z, h, aa, ab, p, aK int32
	var ac, F, G, aL, ad, H, aM, aN, i int32
	_ = aN
	ae = m.G0
	c = ae - 16
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	I = l1 + 92
	u = *(*int32)(unsafe.Add(a, uint32(I)))
	if af-u < l2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = u + l2
	ag = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	k = ag + u
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l2 == 1 {
		b = N
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	O = ap<<8 | N
	if l2 == 2 {
		b = O
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	P = aq<<16 | O
	if l2 == 3 {
		b = P
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	b = ar<<24 | P
e:
	Q = -1
	if Q < b {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, as, 16787740)
	a = m.M
	i = Q
c:
	m.G0 = c + 16
	return i
k:
	v = c + 12
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if j <= l2^2147483647 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, ah, 17013340)
	a = m.M
	d = -1
a:
	if !(0 <= d) {
		i = -1
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = ao
	goto l
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if J < 0 {
		goto i
	}
	if J <= j {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, ai, 16897631)
	a = m.M
	d = -1
	goto a
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if ak != 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, al, 16927231)
	a = m.M
	d = -1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = K
	if K-j < l2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = j + l2
	aj = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aj + j
	d = l2
	goto a
p:
	L = Fn6311(m, l0, l1, l2)
	a = m.M
	if !(0 <= L) {
		d = -1
		goto a
	}
	if !(uint32(l2) <= uint32(L)) {
		am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, am, 16927231)
		a = m.M
		d = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = l2
	an = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	d = l2
	goto a
m:
	at = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	R = l1 + 92
	w = *(*int32)(unsafe.Add(a, uint32(R)))
	if at-w < b {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = w + b
	au = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au + w
r:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1+128)))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if q == 0 {
		s = z
		t = q
		goto f
	}
	if q != z&255 {
		s = z
		t = q
		goto f
	}
	A = y + 1
	B = 16817290
s:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if r == 0 {
		s = C
		t = r
		goto f
	}
	V = 1
	if r == C&255 {
		A = A + V
		B = B + V
		goto s
	}
	s = C
	t = r
f:
	if t-s&255 != 0 {
		goto t
	}
	if -1 < b {
		goto u
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aD, 16883995)
	a = m.M
	g = aC
d:
	E = g
v:
	Y = -1
	if E == 0 {
		i = Y
		goto c
	}
	Z = 8
	h = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ab = h + Z
	p = *(*int32)(unsafe.Add(a, uint32(ab)))
	aK = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if p != aK {
		ad = aa
		H = p
		goto w
	}
	ac = int32(uint32(p)>>3) + 6
	if uint32(p^2147483647) < uint32(ac) {
		goto g
	}
	F = ac + p
	if 536870911 < uint32(F) {
		goto g
	}
	G = Fn2581(m, aa, F<<2)
	a = m.M
	if G == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h+24))) = F
	*(*int32)(unsafe.Add(a, uint32(h+12))) = G
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ad = G
	H = aL
w:
	*(*int32)(unsafe.Add(a, uint32(ab))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(ad+H<<2))) = E
	i = 0
	goto c
q:
	x = c + 12
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if l <= b^2147483647 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, av, 17013340)
	a = m.M
	e = -1
b:
	if 0 <= e {
		goto r
	}
	i = -1
	goto c
x:
	S = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if S < 0 {
		goto j
	}
	if S <= l {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, aw, 16897631)
	a = m.M
	e = -1
	goto b
j:
	ay = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if ay != 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, az, 16927231)
	a = m.M
	e = -1
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	T = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = T
	if T-l < b {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = l + b
	ax = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + l
	e = b
	goto b
z:
	U = Fn6311(m, l0, l1, b)
	a = m.M
	if !(0 <= U) {
		e = -1
		goto b
	}
	if !(uint32(b) <= uint32(U)) {
		aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, aA, 16927231)
		a = m.M
		e = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = b
	aB = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	e = b
	goto b
t:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+132)))
	aJ = Fn3339(m, n, b, y, aI)
	a = m.M
	E = aJ
	goto v
u:
	if n == 0 {
		goto A
	}
	if b == 1 {
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		g = aE*24 + 19690980
		goto d
	}
A:
	if b == 0 {
		g = 19690960
		goto d
	}
	if !(uint32(b) < 2147483631) {
		aF = 0
		aG = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, aG, 16905618)
		a = m.M
		g = aF
		goto d
	}
	f = Fn2589(m, b+17)
	a = m.M
	if f == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = W + 1
C:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = b
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b+16))) = uint8(aH)
	o = f
D:
	if n == 0 {
		D = o
		goto h
	}
	if b == 0 {
		D = o
		goto h
	}
	base.MemoryCopy(m, o+16, n, b)
	g = o
	goto d
h:
	g = D
	goto d
B:
	X = Fn4493(m)
	a = m.M
	if X != 0 {
		o = X
		goto D
	}
	D = 0
	goto h
g:
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	aN = Fn1228(m, aM)
	a = m.M
	i = Y
	goto c
}
func Fn6658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, ag, b, ah, ai, aj, ak, t, u, al, d, v, am, an, ao, D int32
	var E, g, ap, F, G, aq, H, ar, I, J, as, K, L, N, at, j int32
	var O, P, Q, k, l, w, n, R, e, S, o, p, au, av, aw, ax int32
	var ay, az, aA, q, r, T, aB, aC, U, x, V, f, W, aD, X, s int32
	var Y, h, Z, y, aE, aF, aG, aa, ab, aH, z, A, ac, ad, aI, aJ int32
	var aK, aL, B, aM, C, ae, af, c int32
	_, _ = ak, as
	i = l2
	ag = m.G0
	b = ag - 288
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ah == i {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = Fn4454(m, aj, 16933734, b)
	a = m.M
	c = ai
a:
	m.G0 = b + 288
	return c
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if aK&8 == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aL == 256 {
		c = n
		goto a
	}
l:
	B = 0
	aM = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4467(m, aM, 16905501)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		c = B
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = af
	if af != 0 {
		c = B
		goto a
	}
	Fn2323(m, C)
	a = m.M
	c = B
	goto a
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+284))
	c = aI
	goto a
b:
	c = 0
	goto a
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = b + 284
	al = m.G0
	d = al - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if v == 19614240 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if am&536870912 != 0 {
		goto c
	}
	an = Fn2866(m, v, 19614240)
	a = m.M
	if an != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
f:
	m.G0 = d + 16
	if w < 0 {
		c = 0
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if n != 0 {
		goto k
	}
	base.MemoryFill(m, b+16, int32(255), int32(256))
	R = i & 3
	e = 0
n:
	S = 16
	o = b + S
	p = l1 + e
	au = int32(*(*uint8)(unsafe.Add(a, uint32(p+S))))
	*(*uint8)(unsafe.Add(a, uint32(o+au))) = uint8(e)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p+17))))
	aw = e + 1
	*(*uint8)(unsafe.Add(a, uint32(o+av))) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p+18))))
	ay = e + 2
	*(*uint8)(unsafe.Add(a, uint32(o+ax))) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p+19))))
	aA = e + 3
	*(*uint8)(unsafe.Add(a, uint32(o+az))) = uint8(aA)
	q = e + 4
	if i&124 != q {
		e = q
		goto n
	}
	if R == 0 {
		goto o
	}
	r = 0
p:
	T = 16
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q+r+T))))
	aC = q + r
	*(*uint8)(unsafe.Add(a, uint32(b+T+aB))) = uint8(aC)
	U = r + 1
	if R != U {
		r = U
		goto p
	}
o:
	if l3 <= -1 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(b+16+l3))) = uint8(i)
q:
	x = b + 16
	V = 256
	if x != 0 {
	}
	f = Fn2589(m, 273)
	a = m.M
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < W {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = W + 1
s:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = V
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(f+272))) = uint8(aD)
	s = f
t:
	if x == 0 {
		Y = s
		goto g
	}
	base.MemoryCopy(m, s+16, x, V)
	h = s
u:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h
	if h == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if aE&32 != 0 {
		goto v
	}
	if y == 19614240 {
		goto w
	}
	aF = Fn2866(m, y, 19614240)
	a = m.M
	if aF == 0 {
		goto x
	}
w:
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aG, 16789825)
	a = m.M
	z = -1
h:
	if -1 < z {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	if ad != 0 {
		goto b
	}
	Fn2323(m, A)
	a = m.M
	goto b
c:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ao != 19646544 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if D != -1 {
		N = D
		goto i
	}
y:
	E = Fn2347(m, l1)
	a = m.M
	if E != -1 {
		N = E
		goto i
	}
	g = Fn4477(m)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(g+4)))
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	if ap == F {
		goto z
	}
	Fn4456(m, g)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
	goto f
i:
	at = Fn1934(m, t, l1, N, d+12)
	a = m.M
	if at != -3 {
		goto A
	}
	k = 0
	l = -1
e:
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	w = l
	goto f
z:
	G = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if G != 19614240 {
		goto B
	}
	I = 17017318
	J = F
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	as = Fn4454(m, J, I, d)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
	goto d
B:
	aq = Fn2866(m, G, 19614240)
	a = m.M
	if aq != 0 {
		goto D
	}
	H = 17017359
E:
	ar = *(*int32)(unsafe.Add(a, _consts[7]))
	I = H
	J = ar
	goto C
D:
	H = 17017318
	goto E
A:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 0 {
		O = 0
		k = O
		l = O
		goto e
	}
	P = 1
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		k = j
		l = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
	k = j
	l = P
	goto e
g:
	h = Y
	goto u
r:
	X = Fn4493(m)
	a = m.M
	if X != 0 {
		s = X
		goto t
	}
	Y = 0
	goto g
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa + 1
F:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
G:
	aH = Fn1946(m, Z, l1, h)
	a = m.M
	z = aH
	goto h
x:
	Fn4503(m, 16937485, 2799)
	a = m.M
	z = -1
	goto h
}
func Fn6877(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, r, y, aK, e, f, G, H, aL, I, J, K, L, N, O, P int32
	var aM, Q, n, k, aN, s, t, aO, aP, R, g, S, T, U, V, W int32
	var z, X, aQ, Y, aR, d, aS, u, v, aT, aU, Z, h, aa, ab, ac int32
	var ad, ae, A, af, aV, ag, aW, b, w, x, aX, ah, aY, B, aZ, o int32
	var p, a0, ai, aj, c, a1, ak, al, am, a2, a3, an, a4, i, ao, ap int32
	var C, a5, a6, a7, aq, ar, a8, D, as, at, au, av, aw, q, a9, ax int32
	var ay, ba, az, aA, aB, E, aC, bb, aD, aE, aF, aG, aH, F, aI, aJ int32
	var j int32
	l = 0
	r = -1
	y = 16807675
	aK = Fn9547(m, y, 46)
	a = m.M
	e = Fn2265(m, y)
	a = m.M
	if e == l {
		n = l
		goto c
	}
	f = Fn3310(m, y)
	a = m.M
	if f != 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		n = l
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		n = l
		goto c
	}
	Fn2323(m, e)
	a = m.M
	k = 0
h:
	if k == 0 {
		j = r
		goto b
	}
	aN = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	if t == aN {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16]))) = aP + -1
	Fn2386(m, t)
	a = m.M
	g = t
r:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = *(*int32)(unsafe.Add(a, uint32(T+3836)))
	V = U + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	z = g + -8
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	X = g + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W | aQ&3
	*(*int32)(unsafe.Add(a, uint32(g+28))) = S
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = S
	Y = T + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = U
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	d = g
s:
	if d == 0 {
		j = r
		goto b
	}
	aS = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	if v == aS {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16]))) = aU + -1
	Fn2386(m, v)
	a = m.M
	h = v
u:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	A = h + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = A
	af = h + -4
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | aV&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = aa
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aa
	ag = ab + 3824
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = A
	b = h
v:
	if b == 0 {
		goto a
	}
	w = 17579468
	x = 1
w:
	aX = *(*int32)(unsafe.Add(a, uint32(w+-4)))
	ah = x + -1
	if 43 < uint32(ah) {
		B = 0
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[123])))
	B = aY
x:
	if B != 0 {
		o = B
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	o = aZ
y:
	p = Fn3310(m, o)
	a = m.M
	a0 = Fn5134(m, k, aX, p)
	a = m.M
	if p == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto d
	}
	Fn2323(m, p)
	a = m.M
d:
	if a0 < 0 {
		goto a
	}
	c = Fn1784(m, x)
	a = m.M
	if c == 0 {
		goto a
	}
	a1 = Fn2031(m, d, o, c)
	a = m.M
	if -1 < a1 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al == 0 {
		goto i
	}
a:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto j
	}
	Fn2323(m, d)
	a = m.M
j:
	if b == 0 {
		j = r
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		j = r
		goto b
	}
	F = -1
	aI = aH + F
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI != 0 {
		j = F
		goto b
	}
	aJ = F
A:
	Fn2323(m, b)
	a = m.M
	return aJ
b:
	return j
c:
	k = n
	goto h
p:
	aL = Fn4736(m, f, e)
	a = m.M
	if -1 < aL {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto k
	}
	Fn2323(m, e)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		n = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		n = l
		goto c
	}
	Fn2323(m, f)
	a = m.M
	k = 0
	goto h
B:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto l
	}
	Fn2323(m, f)
	a = m.M
l:
	P = 0
	aM = Fn5135(m, l0, aK+1, e)
	a = m.M
	if aM < P {
		goto C
	}
	Q = e
D:
	n = Q
	goto c
C:
	Q = P
	goto D
q:
	R = Fn4588(m, 19611248)
	a = m.M
	if R != 0 {
		g = R
		goto r
	}
	Fn1928(m, 19614452)
	a = m.M
	d = 0
	goto s
t:
	Z = Fn4588(m, 19611248)
	a = m.M
	if Z != 0 {
		h = Z
		goto u
	}
	Fn1928(m, 19614452)
	a = m.M
	b = 0
	goto v
E:
	q = Fn3310(m, 16987256)
	a = m.M
	a9 = Fn5134(m, k, 16943370, q)
	a = m.M
	if q == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto e
	}
	Fn2323(m, q)
	a = m.M
e:
	if a9 < 0 {
		goto a
	}
	ba = Fn5134(m, k, 16821085, d)
	a = m.M
	if d == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	if -1 < ba {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		j = -1
		goto b
	}
	E = -1
	aC = aB + E
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC == 0 {
		aJ = E
		goto A
	}
	j = E
	goto b
G:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if a5&32 != 0 {
		goto H
	}
	if C == 19614240 {
		goto I
	}
	a6 = Fn2866(m, C, 19614240)
	a = m.M
	if a6 == 0 {
		goto J
	}
I:
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a7, 16789825)
	a = m.M
	D = -1
m:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto n
	}
	Fn2323(m, i)
	a = m.M
n:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto o
	}
	Fn2323(m, c)
	a = m.M
o:
	if D < 0 {
		goto a
	}
	aw = x + 1
	if aw != 45 {
		w = w + 8
		x = aw
		goto w
	}
	goto E
i:
	Fn2323(m, c)
	a = m.M
	goto a
z:
	am = Fn9540(m, o)
	a = m.M
	if -1 < am {
		goto K
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, a3, 16876201)
	a = m.M
	i = a2
L:
	if i != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	goto i
K:
	an = 0
	a4 = Fn3308(m, o, am, 1, an, an)
	a = m.M
	i = a4
	goto L
H:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
M:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ar + 1
N:
	a8 = Fn1946(m, b, c, i)
	a = m.M
	D = a8
	goto m
J:
	Fn4503(m, 16937485, 2799)
	a = m.M
	D = -1
	goto m
F:
	bb = Fn5134(m, k, 16820960, b)
	a = m.M
	if b == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	j = bb >> 31
	goto b
}
func Fn6923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a2, b, X, a3, a4, a5, n, a6, Y, a7, o, Z, a8, a9, ba, bb int32
	var bc, bd, aa, p, be, bf, B, q, ab, ac, ad, ae, C, af, bg, ag int32
	var bh, ah, h, D, bi, bj, bk, bl, E, r, ai, aj, k, bm, d, bn int32
	var s, F, bo, bp, ak, al, bq, br, G, am, an, j, ao, ap, aq, bs int32
	var ar, t, bt, u, as, at, au, f, g, bu, H, c, av, aw, ax, ay int32
	var bv, bw, I, az, bx, l, by, aA, aB, J, e, v, aC, aD, w, K int32
	var x, L, N, aE, aF, aG, O, aH, bz, aI, P, Q, bA, bB, bC, bD int32
	var aJ, y, bE, bF, i, bG, aK, aL, R, aM, z, aN, aO, S, aP, T int32
	var aQ, aR, aS, A, aT, bH, aU, bI, U, aV, bJ, V, aW, aX, aY, aZ int32
	var bK, a0, a1, W int32
	_, _, _, _, _, _ = a4, br, by, bD, bG, bJ
	a2 = m.G0
	b = a2 - 48
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if X == 19619052 {
		goto k
	}
	a3 = Fn2866(m, X, 19619052)
	a = m.M
	if a3 != 0 {
		goto k
	}
	a4 = Fn4492(m)
	a = m.M
	n = 0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(n+52)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19611248
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 40
	Y = 16
	a7 = m.G0
	o = a7 - Y
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b + Y
	Z = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+87))))
	if a9&Z != 0 {
		goto v
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bb, 16900702)
	a = m.M
	aa = ba
w:
	m.G0 = o + 16
	if aa == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto x
	}
	if p == 0 {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+87))))
	if bf&32 != 0 {
		goto z
	}
y:
	Fn4503(m, 16937485, 4552)
	a = m.M
	h = 0
A:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	if h == 0 {
		goto a
	}
	if l2 == 0 {
		g = h
		goto c
	}
	if h == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if l2 == 0 {
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if bi&536870912 != 0 {
		goto C
	}
B:
	if D == 19614240 {
		goto D
	}
	bj = Fn2866(m, D, 19614240)
	a = m.M
	if bj == 0 {
		goto l
	}
D:
	bk = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bk, 16789825)
	a = m.M
	E = -1
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if -1 < E {
		g = r
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto a
	}
	Fn2323(m, r)
	a = m.M
	W = 0
n:
	m.G0 = b + 48
	return W
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = a5
	goto u
a:
	W = 0
	goto n
v:
	bc = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bd = Fn4600(m, l1, l1+16, bc, 16791250, o+12, 0)
	a = m.M
	aa = bd
	goto w
c:
	bu = *(*int32)(unsafe.Add(a, uint32(n+52)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = Fn4588(m, bu)
	a = m.M
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = av + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = H
	aw = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aw {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = aw + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 19619644
	ax = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ax {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ax + 1
G:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ay
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 19619644
	Fn4583(m, c)
	a = m.M
	if g == ay {
		J = c
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bv != 19611248 {
		goto H
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bw == 0 {
		J = c
		goto e
	}
H:
	I = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+20))) = I
	if I == 0 {
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		l = I
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
	bx = *(*int32)(unsafe.Add(a, uint32(c+20)))
	l = bx
J:
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	*(*int32)(unsafe.Add(a, uint32(l+12))) = l + 16
	*(*int64)(unsafe.Add(a, uint32(l+4))) = 17179869184
	e = c
K:
	v = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if v == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto f
	}
	Fn2323(m, v)
	a = m.M
f:
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if K == x {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(K+172)))
	if L != 0 {
		goto L
	}
	N = K
M:
	if N != x {
		goto N
	}
	Q = 1
p:
	if Q != 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	bC = *(*int32)(unsafe.Add(a, _consts[7]))
	bD = Fn4454(m, bC, 17031177, b)
	a = m.M
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
	goto a
x:
	if l2 != 0 {
		goto P
	}
	g = 0
	goto c
z:
	B = 0
	q = Fn2003(m, p, B)
	a = m.M
	if q == B {
		ah = B
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	C = q + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = C
	af = q + -4
	bg = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | bg&3
	ag = ab + 3824
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bh + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = C
	ah = q
Q:
	h = ah
	goto A
C:
	bl = Fn1983(m, h, l2, 1, 0)
	a = m.M
	E = bl
	goto m
l:
	Fn4503(m, 16937485, 4369)
	a = m.M
	E = -1
	goto m
P:
	k = 0
	bm = m.G0
	d = bm - 16
	m.G0 = d
	bn = Fn1980(m, l2, 16938492, d+12)
	a = m.M
	if bn < k {
		f = k
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s == 0 {
		goto R
	}
	F = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if F == 19614240 {
		j = s
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(F+84)))
	if bo&536870912 != 0 {
		j = s
		goto g
	}
	bp = Fn2866(m, F, 19614240)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bp != 0 {
		j = ak
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	al = 0
	bq = *(*int32)(unsafe.Add(a, _consts[7]))
	br = Fn4454(m, bq, 16950497, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < am {
		f = al
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = an
	if an == 0 {
		au = G
		goto q
	}
	f = al
b:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto a
	}
	g = f
	goto c
q:
	Fn2323(m, au)
	a = m.M
	f = 0
	goto b
h:
	if t == 0 {
		f = k
		goto b
	}
	bt = Fn1999(m, t, l2)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bt <= -1 {
		goto S
	}
	f = u
	goto b
R:
	ar = Fn1927(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	t = ar
	goto h
g:
	ao = Fn2006(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		t = ao
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto T
	}
	Fn2323(m, j)
	a = m.M
T:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = bs
	goto h
S:
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		f = k
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		f = k
		goto b
	}
	au = u
	goto q
e:
	e = J
	goto K
d:
	J = 0
	goto e
I:
	by = Fn4493(m)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
	goto d
o:
	aJ = w + 20
	y = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if y == 0 {
		goto U
	}
	bE = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aL = bE
	R = y
	aM = bF
V:
	z = aM + 1
	if z <= aL {
		goto r
	}
	aN = 3
	if z < 9 {
		goto W
	}
	aO = 6
X:
	S = z>>(uint(aN)%32) + z + aO
	if 536870911 < uint32(S) {
		goto s
	}
	aP = 1
	if uint32(aP) < uint32(S) {
		goto Y
	}
	T = aP
Z:
	aQ = T << 2
	aR = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if aR == R+16 {
		goto aa
	}
	aS = Fn2581(m, aR, aQ)
	a = m.M
	if aS != 0 {
		U = aS
		goto i
	}
s:
	bJ = Fn4493(m)
	a = m.M
	V = -1
t:
	if V < 0 {
		goto O
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aW + 1
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(w+20)))
	aY = aX + 4
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ + 1
	bK = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	*(*int32)(unsafe.Add(a, uint32(bK+aZ<<2))) = e
	W = e
	goto n
j:
	Q = P
	goto p
L:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if aG < 1 {
		P = aF
		goto j
	}
	O = L + 16
	aH = aG
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if bz == x {
		goto ad
	}
	aI = aH + -1
	if aI == 0 {
		P = aF
		goto j
	}
	O = O + 4
	aH = aI
	goto ac
ae:
	P = base.B2i32(x == 19638760)
	goto j
N:
	aE = *(*int32)(unsafe.Add(a, uint32(N+128)))
	if aE != 0 {
		N = aE
		goto M
	}
	goto ae
ad:
	Q = 1
	goto p
U:
	i = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i
	if i == 0 {
		bG = Fn4493(m)
		a = m.M
		V = -1
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+12))) = i + 16
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aK
	aL = aK
	R = i
	aM = 0
	goto V
r:
	V = 0
	goto t
W:
	aO = aN
	goto X
Y:
	T = S
	goto Z
i:
	aV = *(*int32)(unsafe.Add(a, uint32(w+20)))
	*(*int32)(unsafe.Add(a, uint32(aV+12))) = U
	*(*int32)(unsafe.Add(a, uint32(aV+8))) = T
	goto r
aa:
	A = Fn2579(m, aQ)
	a = m.M
	if A == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w+20)))
	bH = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = bH << 2
	if aU == 0 {
		U = A
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	base.MemoryCopy(m, A, bI, aU)
	U = A
	goto i
}
func Fn7011(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, a4, h, a5, U, a6, V, i, a7, W, a8, a9, ba, bb, bc, bd int32
	var q, be, r, bf, X, s, bg, F, b, Y, Z, aa, ab, G, ac, ad int32
	var ae, H, af, ag, bh, j, ah, c, bi, t, bj, u, bk, ai, v, bl int32
	var I, d, aj, ak, al, am, J, an, ao, ap, K, aq, ar, bm, k, as int32
	var l, w, at, au, av, aw, ax, ay, bn, bo, x, bp, y, bq, az, z int32
	var br, L, e, aA, aB, aC, aD, N, aE, aF, aG, O, aH, aI, bs, n int32
	var aJ, f, bt, A, bu, B, bv, aK, C, bw, P, g, aL, aM, aN, aO int32
	var Q, aP, aQ, aR, R, aS, aT, bx, o, aU, p, by, aV, D, aW, aX int32
	var aY, aZ, a0, a1, E, a2, a3, S int32
	T = 0
	a4 = m.G0
	h = a4 - 16
	m.G0 = h
	a5 = *(*int32)(unsafe.Add(a, _consts[3]))
	U = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if U == T {
		V = T
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = a6
p:
	if V != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	W = 60
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+W)))
	if a7 != a9 {
		goto q
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if ba == 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+72)))
	if bb != 0 {
		goto s
	}
r:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i+77))))
	if bc == 0 {
		goto a
	}
s:
	if l1&3 == 0 {
		b = l1
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bd != 0 {
		goto t
	}
	ah = l1 - l1
u:
	c = Fn3308(m, l1, ah, 0, 16795051, 0)
	a = m.M
	if c == 0 {
		goto a
	}
	if l2&3 == 0 {
		d = l2
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bi != 0 {
		goto v
	}
	as = l2 - l2
w:
	l = Fn3308(m, l2, as, 0, 16795051, 0)
	a = m.M
	if l == 0 {
		E = c
		goto m
	}
	w = Fn6949(m, i, c, l)
	a = m.M
	if w == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto j
	}
	Fn2323(m, w)
	a = m.M
j:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto n
	}
	Fn2323(m, l)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay == 0 {
		S = c
		goto k
	}
a:
	m.G0 = h + 16
	return
k:
	Fn2323(m, S)
	a = m.M
	goto a
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto a
	}
	S = E
	goto k
q:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bn == 0 {
		goto a
	}
	if l1&3 == 0 {
		e = l1
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bo != 0 {
		goto x
	}
	aJ = l1 - l1
y:
	f = Fn3308(m, l1, aJ, 0, 16795051, 0)
	a = m.M
	if f == 0 {
		goto a
	}
	if l2&3 == 0 {
		g = l2
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bt != 0 {
		goto z
	}
	aU = l2 - l2
A:
	p = Fn3308(m, l2, aU, 0, 16795051, 0)
	a = m.M
	if p == 0 {
		E = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	by = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aV = 0
	D = Fn899(m, by, h+8, 2, aV)
	a = m.M
	if D == aV {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto l
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto l
	}
	Fn2323(m, D)
	a = m.M
l:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto o
	}
	Fn2323(m, p)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 == 0 {
		S = f
		goto k
	}
	goto a
f:
	ah = j - l1
	goto u
b:
	Y = b + -5
	Z = b + -4
B:
	aa = 4
	ab = Y + aa
	G = Z + aa
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	ad = -2139062144
	if (16843008-ac|ac)&ad == ad {
		Y = ab
		Z = G
		goto B
	}
	ae = ab
	H = G
C:
	af = 1
	ag = ae + af
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bh != 0 {
		ae = ag
		H = H + af
		goto C
	}
	j = ag
	goto f
t:
	q = l1 + 1
	if q&3 == 0 {
		b = q
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if be == 0 {
		j = q
		goto f
	}
	r = l1 + 2
	if r&3 == 0 {
		b = r
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bf == 0 {
		j = r
		goto f
	}
	X = 3
	s = l1 + X
	if s&X == 0 {
		b = s
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bg == 0 {
		j = s
		goto f
	}
	F = l1 + 4
	if F&3 != 0 {
		j = F
		goto f
	}
	b = F
	goto b
g:
	as = k - l2
	goto w
c:
	aj = d + -5
	ak = d + -4
D:
	al = 4
	am = aj + al
	J = ak + al
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	ao = -2139062144
	if (16843008-an|an)&ao == ao {
		aj = am
		ak = J
		goto D
	}
	ap = am
	K = J
E:
	aq = 1
	ar = ap + aq
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bm != 0 {
		ap = ar
		K = K + aq
		goto E
	}
	k = ar
	goto g
v:
	t = l2 + 1
	if t&3 == 0 {
		d = t
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bj == 0 {
		k = t
		goto g
	}
	u = l2 + 2
	if u&3 == 0 {
		d = u
		goto c
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bk == 0 {
		k = u
		goto g
	}
	ai = 3
	v = l2 + ai
	if v&ai == 0 {
		d = v
		goto c
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bl == 0 {
		k = v
		goto g
	}
	I = l2 + 4
	if I&3 != 0 {
		k = I
		goto g
	}
	d = I
	goto c
h:
	aJ = n - l1
	goto y
d:
	aA = e + -5
	aB = e + -4
F:
	aC = 4
	aD = aA + aC
	N = aB + aC
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	aF = -2139062144
	if (16843008-aE|aE)&aF == aF {
		aA = aD
		aB = N
		goto F
	}
	aG = aD
	O = N
G:
	aH = 1
	aI = aG + aH
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bs != 0 {
		aG = aI
		O = O + aH
		goto G
	}
	n = aI
	goto h
x:
	x = l1 + 1
	if x&3 == 0 {
		e = x
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bp == 0 {
		n = x
		goto h
	}
	y = l1 + 2
	if y&3 == 0 {
		e = y
		goto d
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bq == 0 {
		n = y
		goto h
	}
	az = 3
	z = l1 + az
	if z&az == 0 {
		e = z
		goto d
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if br == 0 {
		n = z
		goto h
	}
	L = l1 + 4
	if L&3 != 0 {
		n = L
		goto h
	}
	e = L
	goto d
i:
	aU = o - l2
	goto A
e:
	aL = g + -5
	aM = g + -4
H:
	aN = 4
	aO = aL + aN
	Q = aM + aN
	aP = *(*int32)(unsafe.Add(a, uint32(Q)))
	aQ = -2139062144
	if (16843008-aP|aP)&aQ == aQ {
		aL = aO
		aM = Q
		goto H
	}
	aR = aO
	R = Q
I:
	aS = 1
	aT = aR + aS
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bx != 0 {
		aR = aT
		R = R + aS
		goto I
	}
	o = aT
	goto i
z:
	A = l2 + 1
	if A&3 == 0 {
		g = A
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bu == 0 {
		o = A
		goto i
	}
	B = l2 + 2
	if B&3 == 0 {
		g = B
		goto e
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bv == 0 {
		o = B
		goto i
	}
	aK = 3
	C = l2 + aK
	if C&aK == 0 {
		g = C
		goto e
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bw == 0 {
		o = C
		goto i
	}
	P = l2 + 4
	if P&3 != 0 {
		o = P
		goto i
	}
	g = P
	goto e
}
func Fn7012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, X, d, Y, o, Z, p, b, q, r, s, t, u, c, v, w int32
	var x, y, z, A, B, e, C, D, aa, E, k, ab, g, F, G, ac int32
	var ad, ae, h, af, i, H, I, J, f, ag, K, L, j, N, O, P int32
	var Q, R, S, T, U, V, W, l int32
	n = 0
	X = m.G0
	d = X - 16
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if o == n {
		p = n
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = Z
l:
	if p != 0 {
		goto a
	}
	b = Fn7022(m, l0, l1)
	a = m.M
	if b == 0 {
		goto a
	}
	if l2 == 0 {
		goto m
	}
	q = Fn7022(m, l0, l2)
	a = m.M
	if q != 0 {
		c = q
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s == 0 {
		l = b
		goto d
	}
a:
	m.G0 = d + 16
	return
d:
	Fn2323(m, l)
	a = m.M
	goto a
c:
	if l3 == 0 {
		goto n
	}
	v = Fn7022(m, l0, l3)
	a = m.M
	if v != 0 {
		e = v
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		l = c
		goto d
	}
	goto a
m:
	t = 19619644
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < u {
		c = t
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = u + 1
	c = t
	goto c
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if C == 0 {
		goto o
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	aa = m.G0
	E = 16
	k = aa - E
	m.G0 = k
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	g = Fn922(m, ab, D, C, d)
	a = m.M
	m.G0 = k + E
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	Fn2323(m, g)
	a = m.M
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto j
	}
	Fn2323(m, e)
	a = m.M
j:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto a
	}
	l = c
	goto d
n:
	A = 19619644
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < B {
		e = A
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = B + 1
	e = A
	goto e
o:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+48)))
	ae = m.G0
	h = ae - 16
	m.G0 = h
	af = Fn2340(m, l0, ad, h+12)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	m.G0 = h + 16
	if af < 1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[23]))
	f = Fn3310(m, 16986031)
	a = m.M
	if f != 0 {
		goto p
	}
q:
	goto b
p:
	ag = *(*int32)(unsafe.Add(a, _consts[23]))
	if J != 0 {
		goto r
	}
	K = ag
s:
	L = 0
	j = Fn3700(m, f, K, 1, L, L)
	a = m.M
	if j != 0 {
		goto t
	}
g:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto k
	}
	Fn2323(m, f)
	a = m.M
k:
	goto q
t:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto g
	}
	Fn2323(m, j)
	a = m.M
	goto g
r:
	K = J
	goto s
}
func Fn7022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, s, aK, t, aL, L, u, aM, z, l, N, O, P, Q, A, R int32
	var S, T, B, U, V, aN, q, c, aO, aP, aQ, aR, aS, g, W, aT int32
	var X, r, C, b, D, aU, h, E, aV, aW, aX, Y, Z, v, n, aY int32
	var aa, ab, aZ, ac, a0, ad, ae, a1, af, ag, ah, a2, a3, d, ai, F int32
	var a4, aj, a5, ak, al, w, a6, am, an, i, a7, a8, a9, ba, j, ao int32
	var bb, ap, aq, ar, e, as, at, G, au, bc, H, o, f, av, aw, ax int32
	var ay, I, az, J, bd, be, bf, aA, aB, bg, K, aC, aD, aE, aF, aG int32
	var p, aH, aI, x, y, k int32
	_, _ = a1, a2
	if l1&3 == 0 {
		l = l1
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aJ != 0 {
		goto q
	}
	c = l1 - l1
r:
	if -1 < c {
		goto s
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aP, 16883995)
	a = m.M
	b = aO
c:
	if b == 0 {
		return 0
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aU = m.G0
	h = aU - 16
	m.G0 = h
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if E == 19614240 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if aV&536870912 != 0 {
		goto f
	}
	aW = Fn2866(m, E, 19614240)
	a = m.M
	if aW != 0 {
		goto f
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	d = 0
d:
	m.G0 = h + 16
	if d == 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		p = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai + 1
	p = d
g:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		k = p
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI != 0 {
		k = p
		goto a
	}
	x = b
	y = p
h:
	Fn2323(m, x)
	a = m.M
	k = y
a:
	return k
e:
	c = q - l1
	goto r
b:
	N = l + -5
	O = l + -4
u:
	P = 4
	Q = N + P
	A = O + P
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	S = -2139062144
	if (16843008-R|R)&S == S {
		N = Q
		O = A
		goto u
	}
	T = Q
	B = A
v:
	U = 1
	V = T + U
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aN != 0 {
		T = V
		B = B + U
		goto v
	}
	q = V
	goto e
q:
	s = l1 + 1
	if s&3 == 0 {
		l = s
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aK == 0 {
		q = s
		goto e
	}
	t = l1 + 2
	if t&3 == 0 {
		l = t
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aL == 0 {
		q = t
		goto e
	}
	L = 3
	u = l1 + L
	if u&L == 0 {
		l = u
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aM == 0 {
		q = u
		goto e
	}
	z = l1 + 4
	if z&3 != 0 {
		q = z
		goto e
	}
	l = z
	goto b
s:
	if l1 == 0 {
		goto w
	}
	if c == 1 {
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		b = aQ*24 + 19690980
		goto c
	}
w:
	if c == 0 {
		b = 19690960
		goto c
	}
	if !(uint32(c) < 2147483631) {
		aR = 0
		aS = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, aS, 16905618)
		a = m.M
		b = aR
		goto c
	}
	g = Fn2589(m, c+17)
	a = m.M
	if g == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < W {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = W + 1
y:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = c
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(g+c+16))) = uint8(aT)
	r = g
z:
	if l1 == 0 {
		C = r
		goto i
	}
	if c == 0 {
		C = r
		goto i
	}
	base.MemoryCopy(m, r+16, l1, c)
	b = r
	goto c
i:
	b = C
	goto c
x:
	X = Fn4493(m)
	a = m.M
	if X != 0 {
		r = X
		goto z
	}
	C = 0
	goto i
t:
	F = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if aj == F {
		ak = F
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = a5
A:
	if ak != 0 {
		p = F
		goto g
	}
	al = 0
	if c < 1 {
		an = al
		goto k
	}
	w = al
B:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w))))
	if a6 == 125 {
		an = w
		goto k
	}
	am = w + 1
	if c != am {
		w = am
		goto B
	}
C:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
D:
	H = c
	o = b
l:
	f = Fn3308(m, o+16, H, 0, 16795051, 0)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto m
	}
	Fn2323(m, o)
	a = m.M
m:
	if f != 0 {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if ax <= 1073741823 {
		goto F
	}
	return 0
f:
	aX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aX != 19646544 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if Y != -1 {
		ah = Y
		goto n
	}
G:
	Z = Fn2347(m, b)
	a = m.M
	if Z != -1 {
		ah = Z
		goto n
	}
	v = 0
	n = Fn4477(m)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	if aY == aa {
		goto H
	}
	Fn4456(m, n)
	a = m.M
	d = v
	goto d
n:
	a2 = Fn1934(m, D, b, ah, h+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = a3
	goto d
H:
	ab = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ab != 19614240 {
		goto I
	}
	ad = 17017318
	ae = aa
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
	a1 = Fn4454(m, ae, ad, h)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		d = v
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		d = v
		goto d
	}
	Fn2323(m, n)
	a = m.M
	d = v
	goto d
I:
	aZ = Fn2866(m, ab, 19614240)
	a = m.M
	if aZ != 0 {
		goto K
	}
	ac = 17017359
L:
	a0 = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = ac
	ae = a0
	goto J
K:
	ac = 17017318
	goto L
M:
	bc = 123
	*(*uint8)(unsafe.Add(a, uint32(e+16))) = uint8(bc)
	if c == 0 {
		H = i
		o = e
		goto l
	}
	base.MemoryCopy(m, e+17, l1, c)
	H = i
	o = e
	goto l
k:
	if an == c {
		goto C
	}
	i = c + 1
	if -1 < i {
		goto N
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, a8, 16883995)
	a = m.M
	e = a7
j:
	if e != 0 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		k = 0
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	G = 0
	if at == G {
		x = b
		y = G
		goto h
	}
	k = G
	goto a
N:
	if i == 0 {
		e = 19690960
		goto j
	}
	if !(uint32(i) < 2147483631) {
		a9 = 0
		ba = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, ba, 16905618)
		a = m.M
		e = a9
		goto j
	}
	j = Fn2589(m, c+18)
	a = m.M
	if j == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19575216
	ao = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < ao {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = ao + 1
P:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = i
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(j+i+16))) = uint8(bb)
	aq = j
Q:
	ar = aq
R:
	e = ar
	goto j
O:
	ap = Fn4493(m)
	a = m.M
	if ap != 0 {
		aq = ap
		goto Q
	}
	ar = 0
	goto R
E:
	az = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	J = *(*int32)(unsafe.Add(a, uint32(az+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if bd&32 != 0 {
		goto S
	}
	if J == 19614240 {
		goto T
	}
	be = Fn2866(m, J, 19614240)
	a = m.M
	if be == 0 {
		goto U
	}
T:
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bf, 16789825)
	a = m.M
	K = -1
o:
	if K <= -1 {
		goto V
	}
	p = f
	goto g
F:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	I = 0
	if ay == I {
		x = b
		y = I
		goto h
	}
	k = I
	goto a
V:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		goto p
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		goto p
	}
	Fn2323(m, b)
	a = m.M
p:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE <= 1073741823 {
		goto W
	}
	return 0
S:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 1
X:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aB + 1
Y:
	bg = Fn1946(m, az, b, f)
	a = m.M
	K = bg
	goto o
U:
	Fn4503(m, 16937485, 2799)
	a = m.M
	K = -1
	goto o
W:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	aG = 0
	if aF != 0 {
		k = aG
		goto a
	}
	x = f
	y = aG
	goto h
}
func Fn7039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var n, b, g, x, y, z, c, A, B, C, D, E, F, G, e, o int32
	var H, I, p, J, q, K, L, h, i, r, j, s, N, t, f, O int32
	var P, Q, R, k, S, T, U, V, W, X, Y, Z, aa, u, ab, ac int32
	var v, l, w, d int32
	n = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= n {
		goto c
	}
	b = l7
	g = n
g:
	switch l2 + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3+g<<2)))
	c = z
d:
	if 127 < uint32(c) {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A == 0 {
		e = b
		goto e
	}
	if 2 <= b {
		goto k
	}
	return -1
a:
	return d
c:
	d = 0
	goto a
i:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l3+g<<1))))
	c = y
	goto d
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l3+g))))
	c = x
	goto d
b:
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if w < l5 {
		b = l
		g = w
		goto g
	}
	goto c
f:
	l = v + -2
	goto b
j:
	h = 1
	if 65535 < uint32(c) {
		d = h
		goto a
	}
	i = int32(uint32(c)>>5) & 134217720
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	if r == 0 {
		d = h
		goto a
	}
	j = c & 255
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[125]))))
	if uint32(j) < uint32(s) {
		d = h
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[126]))))
	if uint32(N) < uint32(j) {
		d = h
		goto a
	}
	t = 1
	f = int32(*(*int16)(unsafe.Add(a, uint32(r+(j-s)<<(uint(t)%32)))))
	if f < 0 {
		d = t
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if O != 0 {
		goto l
	}
	if 4 <= b {
		goto m
	}
	return -1
e:
	o = -1
	if e < 1 {
		d = o
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(c)
	I = *(*int32)(unsafe.Add(a, uint32(l4)))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = I + p
	J = *(*int32)(unsafe.Add(a, uint32(l6)))
	q = J + p
	*(*int32)(unsafe.Add(a, uint32(l6))) = q
	if c == 126 {
		goto n
	}
	l = e + -1
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(l6)))
	C = 126
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	E = 125
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = F + 2
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	e = b + -2
	goto e
n:
	if e == 1 {
		d = o
		goto a
	}
	K = 126
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = L + 1
	v = e
	goto f
l:
	if 2 <= b {
		goto o
	}
	return -1
m:
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	Q = 126
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l6)))
	k = 1
	S = 123
	*(*uint8)(unsafe.Add(a, uint32(R+k))) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l6)))
	U = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(V+3))) = uint8(f)
	W = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = W + k
	X = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = X + 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	l = b + -4
	goto b
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l6)))
	Z = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l6)))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+u))) = uint8(f)
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ab + u
	ac = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = ac + 2
	v = b
	goto f
}
func Fn7084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, F, G, H, I, J, o, p, d, K, q, e, r, f, s, L int32
	var t, N, g, u, h, v, O, w, P, x, i, y, j, z, Q, A int32
	var k, R, S, l, B, n, C, T, D, E, b int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch c + -33 {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto a
	case 13:
		goto g
	case 14:
		goto h
	default:
	}
	switch c + -116 {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto a
	case 10:
		goto j
	default:
	}
	if c != 79 {
		goto a
	}
	o = 65535
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if p == 84 {
		b = o
		goto b
	}
	if p == 126 {
		b = o
		goto b
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	K = *(*int32)(unsafe.Add(a, uint32(d+28)))
	q = c << 3
	e = K + q
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if uint32(f) < uint32(s) {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	if uint32(L) < uint32(f) {
		goto d
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r+(f-s)<<1))))
	if t != 65534 {
		b = t
		goto b
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(d+40)))
	g = N + q
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == 0 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if uint32(h) < uint32(v) {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	if uint32(O) < uint32(h) {
		goto e
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(u+(h-v)<<1))))
	if w != 65534 {
		b = w
		goto b
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(d+52)))
	x = c << 3
	i = P + x
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if uint32(j) < uint32(z) {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	if uint32(Q) < uint32(j) {
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(y+(j-z)<<1))))
	if A == 65534 {
		goto c
	}
	return A | 131072
b:
	return b
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if J != 64 {
		goto a
	}
	return 65340
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if 5 <= uint32((I+-122)&255) {
		goto a
	}
	return 65535
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if H != 39 {
		goto a
	}
	return 65535
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if G != 126 {
		goto a
	}
	return 65535
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if F != 33 {
		goto a
	}
	return 65535
c:
	k = 65535
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[127]))
	l = S + x
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if B == R {
		b = k
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	if uint32(n) < uint32(C) {
		b = k
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	if uint32(T) < uint32(n) {
		b = k
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(B+(n-C)<<2)))
	if D == 65534 {
		goto k
	}
	E = D
l:
	b = E
	goto b
k:
	E = 65535
	goto l
}
func Fn7101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var l, c, e, u, v, w, b, x, n, f, o, g, p, y, d, z int32
	var A, B, C, D, E, F, G, q, H, I, J, K, L, r, s, N int32
	var t, O, P, Q, h, i, R, j, S, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= l {
		goto e
	}
	c = l7
	e = l
i:
	switch l2 + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3+e<<2)))
	b = w
f:
	if 127 < uint32(b) {
		goto l
	}
	if 1 <= c {
		goto m
	}
	return -1
a:
	return k
e:
	k = 0
	goto a
k:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l3+e<<1))))
	b = v
	goto f
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	b = u
	goto f
b:
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = R + 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = S + i
	if j < l5 {
		c = c + h
		e = j
		goto i
	}
	goto e
c:
	h = -1
	i = 1
	goto b
l:
	n = 1
	if 65535 < uint32(b) {
		k = n
		goto a
	}
	f = int32(uint32(b)>>5) & 134217720
	o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128])))
	if o == 0 {
		goto d
	}
	g = b & 255
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[129]))))
	if uint32(g) < uint32(p) {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))))
	if uint32(y) < uint32(g) {
		goto d
	}
	d = int32(*(*int16)(unsafe.Add(a, uint32(o+(g-p)<<1))))
	if d != -1 {
		goto n
	}
d:
	if 62 < uint32(b+-65377) {
		goto o
	}
	if 2 <= c {
		goto p
	}
	return -1
m:
	x = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(b)
	goto c
g:
	h = -2
	i = 2
	goto b
h:
	if 2 <= c {
		goto q
	}
	return -1
n:
	q = int32(uint32(d&65280) >> 8)
	if -1 < d {
		r = d
		s = q
		goto h
	}
	if 3 <= c {
		goto r
	}
	return -1
o:
	if b != 65340 {
		goto s
	}
	r = 64
	s = 33
	goto h
p:
	z = *(*int32)(unsafe.Add(a, uint32(l6)))
	A = 142
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l6)))
	C = b + 64
	*(*uint8)(unsafe.Add(a, uint32(B+1))) = uint8(C)
	goto g
s:
	if b == 8254 {
		goto t
	}
	if b != 165 {
		k = n
		goto a
	}
	if 1 <= c {
		goto u
	}
	return -1
t:
	if 1 <= c {
		goto v
	}
	return -1
u:
	D = *(*int32)(unsafe.Add(a, uint32(l6)))
	E = 92
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	goto c
v:
	F = *(*int32)(unsafe.Add(a, uint32(l6)))
	G = 126
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(G)
	goto c
r:
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	I = 143
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(J+1))) = uint8(q)
	K = *(*int32)(unsafe.Add(a, uint32(l6)))
	L = d | 128
	*(*uint8)(unsafe.Add(a, uint32(K+2))) = uint8(L)
	h = -3
	i = 3
	goto b
q:
	N = *(*int32)(unsafe.Add(a, uint32(l6)))
	t = 128
	O = s | t
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	Q = r | t
	*(*uint8)(unsafe.Add(a, uint32(P+1))) = uint8(Q)
	goto g
}
func Fn7164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, au, Q, c, av, g, R, aw, ax, ay, az, aA, aB, S, aC, b int32
	var d, T, aD, h, aE, y, aF, U, V, z, W, X, aG, A, aH, Y int32
	var aI, aJ, aK, aL, i, Z, aM, aN, aO, aa, aP, aQ, aR, ab, aS, B int32
	var ac, ad, ae, e, C, j, D, E, F, k, af, l, n, G, o, H int32
	var I, J, p, ag, q, r, K, s, L, N, O, t, ah, u, v, w int32
	var ai, aT, aU, aj, aV, P, ak, al, aW, am, an, ao, ap, aq, ar, as int32
	var at, f int32
	_, _ = aL, aN
	x = 0
	au = m.G0
	Q = 16
	c = au - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	av = m.G0
	g = av - Q
	m.G0 = g
	if l1 == x {
		goto b
	}
	R = 4
	aw = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if ax&R == 0 {
		goto b
	}
	if l2 == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	if az&536870912 == 0 {
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	aA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aB = Fn4610(m, l1+16, aA, l2, 0, 16847523, 19883432, g+12)
	a = m.M
	S = aB
o:
	m.G0 = g + 16
	if S == 0 {
		f = x
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if b != 0 {
		goto p
	}
	f = 0
a:
	m.G0 = c + 16
	return f
b:
	Fn4503(m, 16938006, 1435)
	a = m.M
	S = 0
	goto o
p:
	d = Fn2348(m, l0, 16937230)
	a = m.M
	if d == 0 {
		goto c
	}
	T = 19882228
	aD = m.G0
	h = aD - 16
	m.G0 = h
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aE&2 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if y == 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if aF == T {
		i = y
		goto i
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	V = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if V < 2 {
		goto h
	}
	z = U + 20
	W = V + -1
r:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(X+85))))
	if aG&2 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(X+448)))
	if A == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A+44)))
	if aH == T {
		i = A
		goto i
	}
j:
	Y = W + -1
	if Y != 0 {
		z = z + 4
		W = Y
		goto r
	}
h:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
	aL = Fn4454(m, aK, 16899538, h)
	a = m.M
	i = aJ
i:
	m.G0 = h + 16
	Z = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Z == 19619052 {
		goto k
	}
	aM = Fn2866(m, Z, 19619052)
	a = m.M
	if aM != 0 {
		goto k
	}
	aN = Fn4492(m)
	a = m.M
	aa = 0
s:
	aP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	if aP == aQ {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aR, 16893935)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	if d != 0 {
		goto u
	}
	f = 0
	goto a
m:
	Fn2323(m, d)
	a = m.M
	f = at
	goto a
k:
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aa = aO
	goto s
t:
	ab = 8
	aS = *(*int32)(unsafe.Add(a, uint32(d+ab)))
	*(*int32)(unsafe.Add(a, uint32(b+ab))) = aS
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
v:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+36))) = B
	ae = 1
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == ad {
		w = ae
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j == 0 {
		l = C
		n = j
		goto e
	}
	if j != C&255 {
		l = C
		n = j
		goto e
	}
	D = e + 1
	E = 16795052
w:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if k == 0 {
		l = F
		n = k
		goto e
	}
	af = 1
	if k == F&255 {
		D = D + af
		E = E + af
		goto w
	}
	l = F
	n = k
e:
	if n-l&255 == 0 {
		w = ae
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o == 0 {
		q = G
		r = o
		goto f
	}
	if o != G&255 {
		q = G
		r = o
		goto f
	}
	H = e + 1
	I = 16892376
x:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if p == 0 {
		q = J
		r = p
		goto f
	}
	ag = 1
	if p == J&255 {
		H = H + ag
		I = I + ag
		goto x
	}
	q = J
	r = p
f:
	if r-q&255 != 0 {
		goto y
	}
	w = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w
z:
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if al == 0 {
		goto A
	}
	aW = m.T0[al].(func(*base.Module, int32, int32) int32)(m, b+12, ak)
	a = m.M
	if aW != 0 {
		goto c
	}
A:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		f = b
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an == 0 {
		at = b
		goto m
	}
	f = b
	goto a
B:
	ai = Fn9540(m, e)
	a = m.M
	if -1 < ai {
		goto C
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aU, 16876201)
	a = m.M
	P = aT
D:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = P
	if P == 0 {
		goto c
	}
	goto z
y:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s == 0 {
		u = K
		v = s
		goto g
	}
	if s != K&255 {
		u = K
		v = s
		goto g
	}
	L = e + 1
	N = 16913576
E:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if t == 0 {
		u = O
		v = t
		goto g
	}
	ah = 1
	if t == O&255 {
		L = L + ah
		N = N + ah
		goto E
	}
	u = O
	v = t
g:
	if v-u&255 != 0 {
		goto B
	}
	w = 3
	goto d
C:
	aj = 0
	aV = Fn3308(m, e, ai, 1, aj, aj)
	a = m.M
	P = aV
	goto D
u:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		f = 0
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 0
	if ar != 0 {
		f = as
		goto a
	}
	at = as
	goto m
}
func Fn7173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, au, Q, c, av, g, R, aw, ax, ay, az, aA, aB, S, aC, b int32
	var d, T, aD, h, aE, y, aF, U, V, z, W, X, aG, A, aH, Y int32
	var aI, aJ, aK, aL, i, Z, aM, aN, aO, aa, aP, aQ, aR, ab, aS, B int32
	var ac, ad, ae, e, C, j, D, E, F, k, af, l, n, G, o, H int32
	var I, J, p, ag, q, r, K, s, L, N, O, t, ah, u, v, w int32
	var ai, aT, aU, aj, aV, P, ak, al, aW, am, an, ao, ap, aq, ar, as int32
	var at, f int32
	_, _ = aL, aN
	x = 0
	au = m.G0
	Q = 16
	c = au - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	av = m.G0
	g = av - Q
	m.G0 = g
	if l1 == x {
		goto b
	}
	R = 4
	aw = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if ax&R == 0 {
		goto b
	}
	if l2 == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	if az&536870912 == 0 {
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	aA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aB = Fn4610(m, l1+16, aA, l2, 0, 16841229, 19883432, g+12)
	a = m.M
	S = aB
o:
	m.G0 = g + 16
	if S == 0 {
		f = x
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if b != 0 {
		goto p
	}
	f = 0
a:
	m.G0 = c + 16
	return f
b:
	Fn4503(m, 16938006, 1435)
	a = m.M
	S = 0
	goto o
p:
	d = Fn2348(m, l0, 16937230)
	a = m.M
	if d == 0 {
		goto c
	}
	T = 19882228
	aD = m.G0
	h = aD - 16
	m.G0 = h
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aE&2 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if y == 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if aF == T {
		i = y
		goto i
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	V = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if V < 2 {
		goto h
	}
	z = U + 20
	W = V + -1
r:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(X+85))))
	if aG&2 == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(X+448)))
	if A == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A+44)))
	if aH == T {
		i = A
		goto i
	}
j:
	Y = W + -1
	if Y != 0 {
		z = z + 4
		W = Y
		goto r
	}
h:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
	aL = Fn4454(m, aK, 16899538, h)
	a = m.M
	i = aJ
i:
	m.G0 = h + 16
	Z = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Z == 19619052 {
		goto k
	}
	aM = Fn2866(m, Z, 19619052)
	a = m.M
	if aM != 0 {
		goto k
	}
	aN = Fn4492(m)
	a = m.M
	aa = 0
s:
	aP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	if aP == aQ {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aR, 16893935)
	a = m.M
c:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	if d != 0 {
		goto u
	}
	f = 0
	goto a
m:
	Fn2323(m, d)
	a = m.M
	f = at
	goto a
k:
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aa = aO
	goto s
t:
	ab = 8
	aS = *(*int32)(unsafe.Add(a, uint32(d+ab)))
	*(*int32)(unsafe.Add(a, uint32(b+ab))) = aS
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
v:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ad
	*(*int32)(unsafe.Add(a, uint32(b+28))) = B
	ae = 1
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == ad {
		w = ae
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j == 0 {
		l = C
		n = j
		goto e
	}
	if j != C&255 {
		l = C
		n = j
		goto e
	}
	D = e + 1
	E = 16795052
w:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if k == 0 {
		l = F
		n = k
		goto e
	}
	af = 1
	if k == F&255 {
		D = D + af
		E = E + af
		goto w
	}
	l = F
	n = k
e:
	if n-l&255 == 0 {
		w = ae
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o == 0 {
		q = G
		r = o
		goto f
	}
	if o != G&255 {
		q = G
		r = o
		goto f
	}
	H = e + 1
	I = 16892376
x:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if p == 0 {
		q = J
		r = p
		goto f
	}
	ag = 1
	if p == J&255 {
		H = H + ag
		I = I + ag
		goto x
	}
	q = J
	r = p
f:
	if r-q&255 != 0 {
		goto y
	}
	w = 2
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w
z:
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	if al == 0 {
		goto A
	}
	aW = m.T0[al].(func(*base.Module, int32, int32) int32)(m, b+12, ak)
	a = m.M
	if aW != 0 {
		goto c
	}
A:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		f = b
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an == 0 {
		at = b
		goto m
	}
	f = b
	goto a
B:
	ai = Fn9540(m, e)
	a = m.M
	if -1 < ai {
		goto C
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aU, 16876201)
	a = m.M
	P = aT
D:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = P
	if P == 0 {
		goto c
	}
	goto z
y:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s == 0 {
		u = K
		v = s
		goto g
	}
	if s != K&255 {
		u = K
		v = s
		goto g
	}
	L = e + 1
	N = 16913576
E:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if t == 0 {
		u = O
		v = t
		goto g
	}
	ah = 1
	if t == O&255 {
		L = L + ah
		N = N + ah
		goto E
	}
	u = O
	v = t
g:
	if v-u&255 != 0 {
		goto B
	}
	w = 3
	goto d
C:
	aj = 0
	aV = Fn3308(m, e, ai, 1, aj, aj)
	a = m.M
	P = aV
	goto D
u:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		f = 0
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 0
	if ar != 0 {
		f = as
		goto a
	}
	at = as
	goto m
}
func Fn7188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, h, K, b, L, N, O, d, P, Q, R, r, S, s, T, U int32
	var V, g, j, t, W, X, Y, u, Z, aa, ab, v, ac, w, ad, c int32
	var ae, f, k, x, l, n, y, z, A, o, B, af, C, p, q, ag int32
	var D, ah, E, F, ai, G, aj, i, ak, al, H, I, am, e int32
	_, _ = S, V
	J = m.G0
	h = J - 16
	m.G0 = h
	if uint32(l2+-1) < 2 {
		goto e
	}
	K = Fn4626(m, 16870443, l2, 1, 2)
	a = m.M
	if K != 0 {
		goto e
	}
	e = 0
a:
	m.G0 = h + 16
	return e
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&16 != 0 {
		goto i
	}
	O = m.G0
	d = O - 16
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	if b != 19619644 {
		goto j
	}
	r = 16896318
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(d))) = 16870443
	S = Fn4454(m, P, 16823403, d)
	a = m.M
	m.G0 = d + 16
	e = 0
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if s == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	V = Fn4454(m, U, 16918488, h)
	a = m.M
	e = T
	goto a
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	r = R
	goto k
l:
	g = *(*int32)(unsafe.Add(a, uint32(b+16)))
	j = g & 32
	switch int32(uint32(g)>>2)&7 + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if j == 0 {
		goto o
	}
	if g&64 != 0 {
		goto p
	}
	v = 28
q:
	w = b + v
r:
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	c = ad
b:
	if l2 < 2 {
		f = 0
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = ae
s:
	if l0 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 19619052 {
		goto c
	}
	x = 19619052
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto t
	}
	n = k
u:
	if n != x {
		goto v
	}
	q = 1
f:
	if q != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	D = m.T0[ag].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	if ah == 0 {
		goto w
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	if E != 255 {
		I = E
		goto g
	}
c:
	F = -1
	if 1114111 < uint32(c) {
		i = F
		goto h
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>6)&67108862)+uint32(_consts[134]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<8|c&127<<1)+uint32(_consts[135]))))
	if uint32((G+-16)&65535) < 65526 {
		i = F
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G<<4)+uint32(_consts[136]))))
	i = aj
h:
	if -1 < i {
		I = i
		goto g
	}
w:
	if f != 0 {
		goto x
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, al, 16870437)
	a = m.M
	e = ak
	goto a
n:
	if j == 0 {
		goto y
	}
	if g&64 != 0 {
		goto z
	}
	u = 28
A:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(b+u))))
	c = Z
	goto b
m:
	if j == 0 {
		goto B
	}
	if g&64 != 0 {
		goto C
	}
	t = 28
D:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
	c = W
	goto b
B:
	X = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	c = Y
	goto b
C:
	t = 20
	goto D
y:
	aa = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	c = ab
	goto b
z:
	u = 20
	goto A
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b+28)))
	w = ac
	goto r
p:
	v = 20
	goto q
g:
	am = Fn1784(m, I)
	a = m.M
	e = am
	goto a
d:
	q = p
	goto f
t:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if A < 1 {
		p = z
		goto d
	}
	o = l + 16
	B = A
E:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if af == x {
		goto F
	}
	C = B + -1
	if C == 0 {
		p = z
		goto d
	}
	o = o + 4
	B = C
	goto E
G:
	p = 0
	goto d
v:
	y = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if y != 0 {
		n = y
		goto u
	}
	goto G
F:
	q = 1
	goto f
x:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	e = f
	goto a
}
func Fn7190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, i, O, b, P, Q, R, c, S, T, U, v, V, w, W, X int32
	var Y, g, l, x, Z, aa, ab, y, ac, ad, ae, z, af, A, ag, e int32
	var ah, f, n, B, o, p, C, D, E, q, F, ai, G, r, s, aj int32
	var H, ak, al, am, I, an, j, t, ao, ap, k, aq, J, h, K, d int32
	var L, ar, u float64
	_, _ = V, Y
	N = m.G0
	i = N - 16
	m.G0 = i
	if uint32(l2+-1) < 2 {
		goto e
	}
	O = Fn4626(m, 16936507, l2, 1, 2)
	a = m.M
	if O != 0 {
		goto e
	}
	d = 0
a:
	m.G0 = i + 16
	return d
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&16 != 0 {
		goto h
	}
	R = m.G0
	c = R - 16
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	if b != 19619644 {
		goto i
	}
	v = 16896318
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16842761
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(c))) = 16936507
	V = Fn4454(m, S, 16823403, c)
	a = m.M
	m.G0 = c + 16
	d = 0
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if w == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = Fn4454(m, X, 16918641, i)
	a = m.M
	d = W
	goto a
i:
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+12)))
	v = U
	goto j
k:
	g = *(*int32)(unsafe.Add(a, uint32(b+16)))
	l = g & 32
	switch int32(uint32(g)>>2)&7 + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if l == 0 {
		goto n
	}
	if g&64 != 0 {
		goto o
	}
	z = 28
p:
	A = b + z
q:
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	e = ag
b:
	if l2 < 2 {
		f = 0
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = ah
r:
	if l0 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19619052 {
		goto c
	}
	B = 19619052
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto s
	}
	p = n
t:
	if p != B {
		goto u
	}
	s = 1
f:
	if s != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	H = m.T0[aj].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	if ak == 0 {
		goto v
	}
	L = *(*float64)(unsafe.Add(a, uint32(H+8)))
	if base.F64_ne(L, float64(0)) != 0 {
		u = L
		goto w
	}
c:
	ar = Fn3266(m, e)
	a = m.M
	u = ar
w:
	if base.F64_ne(u, float64(-1)) != 0 {
		goto x
	}
v:
	if f != 0 {
		goto y
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, am, 16842807)
	a = m.M
	d = al
	goto a
m:
	if l == 0 {
		goto z
	}
	if g&64 != 0 {
		goto A
	}
	y = 28
B:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b+y))))
	e = ac
	goto b
l:
	if l == 0 {
		goto C
	}
	if g&64 != 0 {
		goto D
	}
	x = 28
E:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b+x))))
	e = Z
	goto b
C:
	aa = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	e = ab
	goto b
D:
	x = 20
	goto E
z:
	ad = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	e = ae
	goto b
A:
	y = 20
	goto B
n:
	af = *(*int32)(unsafe.Add(a, uint32(b+28)))
	A = af
	goto q
o:
	z = 20
	goto p
x:
	an = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	if t == an {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34]))) = ap + -1
	h = t
g:
	Fn2386(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = u
	K = h
G:
	d = K
	goto a
d:
	s = r
	goto f
s:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if E < 1 {
		r = D
		goto d
	}
	q = o + 16
	F = E
H:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if ai == B {
		goto I
	}
	G = F + -1
	if G == 0 {
		r = D
		goto d
	}
	q = q + 4
	F = G
	goto H
J:
	r = 0
	goto d
u:
	C = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if C != 0 {
		p = C
		goto t
	}
	goto J
I:
	s = 1
	goto f
y:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
	d = f
	goto a
F:
	k = Fn2589(m, 16)
	a = m.M
	if k == 0 {
		aq = Fn4493(m)
		a = m.M
		K = aq
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19603868
	J = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < J {
		h = k
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = J + 1
	h = k
	goto g
}
func Fn7315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, c, k, S, T, U, V, W, X, g, l, r, s, Y, Z, t int32
	var u, v, w, b, x, f, aa, ab, y, ac, z, n, ad, ae, o, A int32
	var B, p, C, h, i, af, ag, D, d, E, F, G, ah, H, I, J int32
	var K, L, q, N, ai, O, aj, j, P, Q, ak, e int32
	R = m.G0
	c = R - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if k != 0 {
		goto h
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4467(m, T, 16797258)
	a = m.M
	e = S
a:
	m.G0 = c + 16
	return e
h:
	U = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if U == 0 {
		goto i
	}
	if l3 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	V = Fn920(m, 19707864, c, -2147483645, 0)
	a = m.M
	g = V
k:
	if g == 0 {
		goto b
	}
	l = 19619644
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		e = l
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		e = l
		goto a
	}
	Fn2323(m, g)
	a = m.M
	e = l
	goto a
l:
	ak = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = b
	e = 19619644
	goto a
b:
	e = 0
	goto a
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if Y != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if Z != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < t {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = t + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = l2
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < u {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = u + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = l3
	e = 19619644
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	W = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	X = Fn920(m, 19707864, c, -2147483645, W)
	a = m.M
	g = X
	goto k
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < v {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = v + 1
o:
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = w + 1
p:
	b = Fn2800(m, l2, l3)
	a = m.M
	if b == 0 {
		goto b
	}
	x = l1 + 20
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f == 0 {
		goto q
	}
	if b == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+84)))
	if ab&33554432 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 1
r:
	ac = *(*int32)(unsafe.Add(a, uint32(f+16)))
	z = f + 8
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	if ac <= n {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = n + 1
	ad = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(ad+n<<2))) = b
	o = 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	if o != 0 {
		goto b
	}
	e = 19619644
	goto a
q:
	p = 1
	C = 0
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	if i == C {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = ag + -1
	Fn2386(m, i)
	a = m.M
	d = i
u:
	E = Fn2580(m, p, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = E
	if E != 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	ah = Fn4493(m)
	a = m.M
	H = ah
w:
	j = H
x:
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	if j != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
	goto b
d:
	Fn4503(m, 16937432, 569)
	a = m.M
	o = -1
	goto e
s:
	ae = Fn1700(m, f, b)
	a = m.M
	o = ae
	goto e
v:
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(I+3836)))
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	q = d + -8
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	N = d + -4
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | ai&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = p
	*(*int32)(unsafe.Add(a, uint32(d+8))) = p
	O = I + 3824
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	j = d
	goto x
t:
	D = Fn4588(m, 19608672)
	a = m.M
	if D == 0 {
		H = C
		goto w
	}
	d = D
	goto u
}
func Fn7430(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, l, n, o, d, p, q, r, e, s, t, u, f, v, w int32
	var x, g, y, z, A, h, B, C, D, i, E, F, G, j, H, I int32
	var J, k, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	o = b + 4
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	r = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	u = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = w
			if w != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	x = b + 20
	g = *(*int32)(unsafe.Add(a, uint32(x)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	A = b + 24
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = C
			if C != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	D = b + 28
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = F
			if F != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	G = b + 32
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = I
			if I != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	J = b + 36
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = L
			if L != 0 {
			} else {
				Fn2323(m, k)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, Q, b, R, t, S, T, h, u, v, l, r, U, V, w, e int32
	var W, x, X, y, Y, Z, aa, z, A, B, ab, C, ac, n, ad, ae int32
	var af, ag, i, ah, D, E, F, ai, aj, ak, al, j, G, H, am, I int32
	var f, d, an, c, ao, ap, aq, ar, as, at, au, av, aw, ax, J, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, K, aJ, aK, o, aL, aM int32
	var aN, aO, aP, k, g, aQ, p, L, N, q, O, P int32
	var aR, aS, aT, aU, aV, aW, aX int64
	_, _, _, _, _, _ = ab, ao, at, ax, aB, aG
	s = 0
	Q = m.G0
	b = Q - 80
	m.G0 = b
	if l3 == s {
		t = s
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	t = R
k:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	aR = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -2
	if l1 == S {
		goto h
	}
	if l2 != 1 {
		goto h
	}
	if l3 == 0 {
		l = l1
		goto l
	}
h:
	h = 0
	u = 1
	v = Fn4625(m, l1, l2, h, l3, 19891452, u, u, h, h, b+68)
	a = m.M
	if v == h {
		g = h
		goto a
	}
	l = v
l:
	r = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	V = Fn7433(m, U, b+8)
	a = m.M
	if V == r {
		g = r
		goto a
	}
	w = l2 + t + -1
	if w != 0 {
		goto m
	}
	f = 1
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = m.G0
	c = an - 192
	m.G0 = c
	ao = base.B2i32(d == -2)
	if d == -2 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if ap != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if aq != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16799446
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	at = Fn4454(m, as, 16875144, c)
	a = m.M
	k = ar
b:
	m.G0 = c + 192
	g = k
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2582(m, aQ)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto e
	}
	Fn2323(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		goto f
	}
	Fn2323(m, q)
	a = m.M
f:
	m.G0 = b + 80
	return g
m:
	e = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if e == 0 {
		goto n
	}
	if e != 19619644 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -2
p:
	G = 1
	if w == G {
		f = G
		goto i
	}
n:
	H = 0
	am = *(*int32)(unsafe.Add(a, uint32(l+8)))
	I = Fn2345(m, am)
	a = m.M
	if I < H {
		g = H
		goto a
	}
	f = I
	goto i
o:
	W = *(*int32)(unsafe.Add(a, uint32(e+4)))
	x = *(*int32)(unsafe.Add(a, uint32(W+48)))
	if x != 0 {
		goto q
	}
	y = 0
r:
	if y != 0 {
		goto s
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	z = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	A = Fn9547(m, z, 46)
	a = m.M
	if A != 0 {
		goto t
	}
	B = z
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	ab = Fn4454(m, Z, 16826114, b)
	a = m.M
	g = Y
	goto a
s:
	C = 4
	ac = m.G0
	n = ac - 16
	m.G0 = n
	ad = *(*int32)(unsafe.Add(a, uint32(e+C)))
	if ad != 19571784 {
		goto v
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[23]))
	ag = Fn3702(m, af, 16836346, 1)
	a = m.M
	if ag != 0 {
		j = ae
		goto c
	}
v:
	i = Fn509(m, e)
	a = m.M
	if i != 0 {
		goto w
	}
	j = 0
c:
	m.G0 = n + 16
	if j == 0 {
		g = r
		goto a
	}
	goto p
q:
	X = *(*int32)(unsafe.Add(a, uint32(x+132)))
	y = base.B2i32(X != 0)
	goto r
t:
	B = A + 1
	goto u
w:
	ah = Fn1789(m, i, n+12)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto j
	}
	Fn2323(m, i)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if !(F < 1) {
		ai = 0
		aj = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, aj, 16866506)
		a = m.M
		j = ai
		goto c
	}
	if !(-1 < F) {
		ak = 0
		al = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, al, 16866737)
		a = m.M
		j = ak
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+C))) = ah
	j = 1
	goto c
d:
	if d == -2 {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if au != -1 {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16799446
		av = 0
		aw = *(*int32)(unsafe.Add(a, _consts[5]))
		ax = Fn4454(m, aw, 16923435, c+16)
		a = m.M
		k = av
		goto b
	}
x:
	J = b + 48
	if f != 0 {
		goto y
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ay&255 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16799446
		az = 0
		aA = *(*int32)(unsafe.Add(a, _consts[5]))
		aB = Fn4454(m, aA, 16845422, c+32)
		a = m.M
		k = az
		goto b
	}
y:
	aC = Fn4657(m)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aD != 1 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aF = Fn9173(m, aE, c+48)
	a = m.M
	o = aF
g:
	Fn4658(m, aC)
	a = m.M
	if o == 0 {
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, _consts[91]))
	aM = *(*int32)(unsafe.Add(a, uint32(b+60)))
	aN = Fn4494(m, aL, aM)
	a = m.M
	k = aN
	goto b
z:
	aG = base.B2i32(d != -2)
	if d != -2 {
		goto B
	}
	if f == 0 {
		aH = *(*int32)(unsafe.Add(a, uint32(b+40)))
		aI = Fn9278(m, aH, c+48)
		a = m.M
		o = aI
		goto g
	}
B:
	K = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if d != -2 {
		goto C
	}
	if f != 0 {
		goto D
	}
C:
	aJ = Fn9252(m, d, K, c+48, base.B2i32(f == 0))
	a = m.M
	o = aJ
	goto g
D:
	aK = Fn9277(m, K, c+48)
	a = m.M
	o = aK
	goto g
A:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aP = Fn7477(m, aO, c+48)
	a = m.M
	k = aP
	goto b
}
func Fn7583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, g, h, e, i, A, b, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, j, q, k, l, r, s, t, n, u, R int32
	var v, o, p, S, T, U, V, W, X, c, w, Y, x, Z, y, z int32
	var d int32
	_, _, _, _, _, _ = D, G, J, N, Q, W
	f = l0
	g = l1
	h = l2
	e = l3
	i = l5
	A = m.G0
	b = A - 96
	m.G0 = b
	if uint32(f) < 24 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = Fn4454(m, C, 16873966, b)
	a = m.M
	d = B
a:
	m.G0 = b + 96
	return d
e:
	if !(uint32(g) < 60) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[5]))
		G = Fn4454(m, F, 16873902, b+16)
		a = m.M
		d = E
		goto a
	}
	if !(uint32(h) < 60) {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[5]))
		J = Fn4454(m, I, 16873934, b+32)
		a = m.M
		d = H
		goto a
	}
	if !(uint32(e) < 1000000) {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
		K = 0
		L = *(*int32)(unsafe.Add(a, _consts[5]))
		N = Fn4454(m, L, 16873861, b+48)
		a = m.M
		d = K
		goto a
	}
	if !(uint32(i) < 2) {
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[5]))
		Q = Fn4454(m, P, 16873996, b+64)
		a = m.M
		d = O
		goto a
	}
	if l4 == 19619644 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	if j == 19896592 {
		goto c
	}
	q = 19896592
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto f
	}
	l = j
g:
	if l != q {
		goto h
	}
	p = 1
d:
	if p == 0 {
		S = *(*int32)(unsafe.Add(a, uint32(l4+4)))
		T = *(*int32)(unsafe.Add(a, uint32(S+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
		U = 0
		V = *(*int32)(unsafe.Add(a, _consts[7]))
		W = Fn4454(m, V, 17026917, b+80)
		a = m.M
		d = U
		goto a
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l6+152)))
	c = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l6, base.B2i32(l4 != 19619644))
	a = m.M
	if c != 0 {
		goto i
	}
	d = 0
	goto a
b:
	p = o
	goto d
f:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if t < 1 {
		o = s
		goto b
	}
	n = k + 16
	u = t
j:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if R == q {
		goto k
	}
	v = u + -1
	if v == 0 {
		o = s
		goto b
	}
	n = n + 4
	u = v
	goto j
l:
	o = 0
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if r != 0 {
		l = r
		goto g
	}
	goto l
k:
	p = 1
	goto d
i:
	*(*uint8)(unsafe.Add(a, uint32(c+18))) = uint8(e)
	w = 8
	Y = int32(uint32(e) >> (uint(w) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c+17))) = uint8(Y)
	x = 16
	Z = int32(uint32(e) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c+x))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c+15))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c+14))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c+13))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(c+w))) = -1
	y = 19619644
	*(*uint8)(unsafe.Add(a, uint32(c+12))) = uint8(base.B2i32(l4 != y))
	if l4 == y {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < z {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = z + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l4
m:
	*(*uint8)(unsafe.Add(a, uint32(c+19))) = uint8(i)
	d = c
	goto a
}
func Fn7647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, j, at, A, B, c, e, au, av, aw, o, C, D, E, ax, F int32
	var f, ay, az, g, k, G, H, I, J, l, n, aA, aB, aC, K, L int32
	var N, O, P, Q, R, S, T, U, aD, aE, p, V, q, r, aF, W int32
	var s, t, u, X, Y, Z, aa, aG, b, ab, ac, aH, v, aI, w, ad int32
	var ae, aJ, aK, af, ag, x, ah, ai, aj, ak, al, h, aL, am, an, y int32
	var i, ao, aM, ap, z, aq, ar, d int32
	as = m.G0
	j = as - 16
	m.G0 = j
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	A = 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	c = at<<(uint(A)%32) | B
	e = c + -1
	au = base.I32_div_s(e, int32(4))
	av = base.I32_div_s(e, int32(-100))
	aw = base.I32_div_s(e, int32(400))
	o = e*365 + au + av + aw
	C = 7
	D = base.I32_rem_s(o+C, C)
	if 3 < D {
		goto h
	}
	E = 1
i:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	f = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[145])))
	if uint32(F) < 3 {
		g = f
		goto c
	}
	if B&3 != 0 {
		g = f
		goto c
	}
	ay = base.I32_rem_u_s(c, int32(100))
	if ay == 0 {
		goto j
	}
	g = f + 1
c:
	k = o + ax + g
	G = k - (o - D + E)
	H = base.I32_div_s(G, int32(7))
	I = H*-7 + G
	J = I >> 31
	l = J + H
	if -1 < l {
		goto k
	}
	n = c + -2
	aA = base.I32_div_s(n, int32(4))
	aB = base.I32_div_s(n, int32(-100))
	aC = base.I32_div_s(n, int32(400))
	K = n*365 + aA + aB + aC
	L = 7
	N = base.I32_rem_s(K+L, L)
	if 3 < N {
		goto l
	}
	O = 1
m:
	P = k - (K - N + O)
	Q = 7
	R = base.I32_div_s(P, Q)
	S = R*-7 + P
	T = S >> 31
	s = T + R
	t = e
	u = T&Q + S
f:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	if Y != 0 {
		goto n
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	E = A
	goto i
j:
	az = base.I32_rem_u_s(c, int32(400))
	if az != 0 {
		g = f
		goto c
	}
	g = f + 1
	goto c
k:
	U = J&7 + I
	if 52 <= uint32(l) {
		goto o
	}
	s = l
	t = c
	u = U
	goto f
l:
	O = 8
	goto m
o:
	aD = base.I32_div_u_s(c, int32(100))
	aE = base.I32_div_u_s(c, int32(400))
	p = c*365 + int32(uint32(c)>>2) - aD + aE
	V = 7
	q = base.I32_rem_s(p+V, V)
	if 3 < q {
		goto p
	}
	r = 1
q:
	aF = base.B2i32(p-q+r <= k)
	if p-q+r <= k {
		goto r
	}
	W = l
s:
	s = W
	t = c + aF
	u = U
	goto f
p:
	r = 8
	goto q
r:
	W = 0
	goto s
a:
	m.G0 = j + 16
	return d
n:
	Z = j + 12
	aa = 0
	aG = m.G0
	b = aG - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	ab = Fn5292(m, Y)
	a = m.M
	if ab == aa {
		goto d
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	aH = Fn1954(m, ab, 19707652, b+8)
	a = m.M
	if aH < ac {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == 0 {
		goto b
	}
	if v == 19619644 {
		goto b
	}
	aI = Fn3647(m, v, b+12)
	a = m.M
	if -1 < aI {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	if ae != 0 {
		goto d
	}
	Fn2323(m, w)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	ak = -1
u:
	m.G0 = b + 16
	if ak < 0 {
		d = X
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if al != 0 {
		i = al
		goto v
	}
	h = Fn3310(m, 16897147)
	a = m.M
	if h != 0 {
		goto w
	}
	y = 0
x:
	if y == 0 {
		d = X
		goto a
	}
	i = y
v:
	ao = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if ao != 0 {
		goto y
	}
	d = 0
	goto a
b:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aj
	ak = base.B2i32(aj != 0)
	goto u
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aJ != 19619644 {
		goto e
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	af = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = ag
	if ag != 0 {
		goto e
	}
	Fn2323(m, 19619644)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	if ai != 0 {
		goto b
	}
	Fn2323(m, x)
	a = m.M
	goto b
w:
	aL = Fn4799(m, h)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	y = aL
	goto x
y:
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = 1
	z = Fn7648(m, aM, t, s+ap, u+ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		d = z
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		d = z
		goto a
	}
	Fn2323(m, i)
	a = m.M
	d = z
	goto a
}
func Fn7749(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, n, c, o, p, q, d, r, s, t, e, u, v, w int32
	var f, x, y, z, g, A, B, C, h, D, E, F, i, G, H, I int32
	var j, J, K int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	n = l0 + 4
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
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	q = l0 + 8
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
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	t = l0 + 12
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
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	w = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(w))) = 0
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = y
			if y != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	z = l0 + 20
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = B
			if B != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	C = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = E
			if E != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	F = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = H
			if H != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	I = l0 + 32
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(I))) = 0
		J = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = K
			if K != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn7870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, ag, c, ah, ai, aj, ak, i, w, al, am, an, ao, ap, aq, x int32
	var d, j, y, ar, k, as, p, at, z, A, q, B, C, au, r, av int32
	var D, aw, ax, ay, az, s, aA, e, E, t, F, G, aB, aC, H, I int32
	var b, J, aD, K, aE, aF, L, N, aG, u, aH, l, aI, O, P, Q int32
	var R, S, aJ, T, aK, aL, v, U, V, aM, aN, aO, W, X, Y, Z int32
	var aa, ab, n, aP, g, ac, aQ, h, ad, aR, aS, ae, af, f int32
	_ = az
	o = 0
	ag = m.G0
	c = ag - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	ah = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	ak = m.G0
	i = ak - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	w = 4
	al = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&w != 0 {
		goto i
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ao, 16900702)
	a = m.M
	x = an
j:
	m.G0 = i + 16
	if x == 0 {
		f = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = 19902644
	ar = m.G0
	k = ar - 16
	m.G0 = k
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if as&2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(j+448)))
	if p == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if at == y {
		s = p
		goto e
	}
k:
	z = *(*int32)(unsafe.Add(a, uint32(j+172)))
	A = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if A < 2 {
		goto d
	}
	q = z + 20
	B = A + -1
l:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(C+85))))
	if au&2 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(C+448)))
	if r == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if av == y {
		s = r
		goto e
	}
f:
	D = B + -1
	if D != 0 {
		q = q + 4
		B = D
		goto l
	}
d:
	aw = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	az = Fn4454(m, ay, 16899538, k)
	a = m.M
	s = ax
e:
	m.G0 = k + 16
	aA = *(*int32)(unsafe.Add(a, uint32(s+12)))
	e = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	E = 0
	t = *(*int32)(unsafe.Add(a, uint32(e+84)))
	F = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if t&4 == E {
		I = F
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+444)))
	aB = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(G+12)))
	H = aB + aC
	I = F + H<<2 + (H+3)&-4 + 4
m:
	b = Fn4589(m, I, (int32(uint32(t)>>14)&1+base.B2i32(t&24 != E))<<3)
	a = m.M
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
n:
	Fn2386(m, b)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aD&4 == 0 {
		goto g
	}
	Fn2054(m, b, e)
	a = m.M
g:
	if b == 0 {
		f = o
		goto a
	}
	K = 12
	aE = *(*int32)(unsafe.Add(a, uint32(d+K)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(b+K))) = aF
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
o:
	N = b + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	aG = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aG
	u = b + 24
	aH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	l = b + -8
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if aI == 0 {
		goto p
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return f
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aq = Fn4600(m, l1, l1+16, ap, 16852034, i+12, 0)
	a = m.M
	x = aq
	goto j
q:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aL < 1 {
		goto b
	}
	v = b + 12
	U = b + 8
	V = 0
r:
	aM = *(*int32)(unsafe.Add(a, uint32(N)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if aN != aO {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if W == 0 {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = 1
	aa = Y + Z
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(U)))
	n = *(*int32)(unsafe.Add(a, uint32(ab+Y<<2+4)))
	if X < Z {
		goto h
	}
	if aa != 64 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(ab+260)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aP
h:
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g + 1
	if g == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	if g != 0 {
		goto c
	}
	Fn2323(m, n)
	a = m.M
c:
	ac = V + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ac < aQ {
		V = ac
		goto r
	}
b:
	f = b
	goto a
p:
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = l
	S = b + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | aJ&3
	T = O + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	goto q
s:
	h = 0
	ad = b + 24
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	aR = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4467(m, aR, 16860992)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aS == h {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		f = h
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		f = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = h
	goto a
}
func Fn7874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, ag, c, ah, ai, aj, ak, i, v, al, am, an, ao, ap, aq, w int32
	var d, j, x, ar, k, as, p, at, y, z, q, A, B, au, r, av int32
	var C, aw, ax, ay, az, s, D, aA, e, E, t, F, G, aB, aC, H int32
	var I, b, J, aD, aE, aF, K, L, aG, aH, l, aI, N, O, P, Q int32
	var R, aJ, S, aK, aL, T, u, U, V, W, aM, aN, aO, X, Y, Z int32
	var aa, ab, n, aP, g, ac, aQ, h, ad, aR, aS, ae, af, f int32
	_ = az
	o = 0
	ag = m.G0
	c = ag - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	ah = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	ak = m.G0
	i = ak - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	v = 4
	al = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&v != 0 {
		goto j
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ao, 16900702)
	a = m.M
	w = an
k:
	m.G0 = i + 16
	if w == 0 {
		f = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	x = 19902644
	ar = m.G0
	k = ar - 16
	m.G0 = k
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if as&2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(j+448)))
	if p == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if at == x {
		s = p
		goto e
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(j+172)))
	z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if z < 2 {
		goto d
	}
	q = y + 20
	A = z + -1
m:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(B+85))))
	if au&2 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(B+448)))
	if r == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if av == x {
		s = r
		goto e
	}
f:
	C = A + -1
	if C != 0 {
		q = q + 4
		A = C
		goto m
	}
d:
	aw = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	az = Fn4454(m, ay, 16899538, k)
	a = m.M
	s = ax
e:
	m.G0 = k + 16
	D = 12
	aA = *(*int32)(unsafe.Add(a, uint32(s+D)))
	e = *(*int32)(unsafe.Add(a, uint32(aA+D)))
	E = 0
	t = *(*int32)(unsafe.Add(a, uint32(e+84)))
	F = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if t&4 == E {
		I = F
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(e+444)))
	aB = *(*int32)(unsafe.Add(a, uint32(G+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(G+12)))
	H = aB + aC
	I = F + H<<2 + (H+3)&-4 + 4
n:
	b = Fn4589(m, I, (int32(uint32(t)>>14)&1+base.B2i32(t&24 != E))<<3)
	a = m.M
	if b == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
o:
	Fn2386(m, b)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aD&4 == 0 {
		goto g
	}
	Fn2054(m, b, e)
	a = m.M
g:
	if b == 0 {
		f = o
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aF
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	L = b + 20
	aG = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aH
	l = b + -8
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if aI == 0 {
		goto q
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return f
j:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aq = Fn4600(m, l1, l1+16, ap, 16852034, i+12, 0)
	a = m.M
	w = aq
	goto k
r:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aL < 1 {
		goto b
	}
	T = b + 24
	u = b + 12
	U = b + 8
	V = 0
s:
	W = *(*int32)(unsafe.Add(a, uint32(T)))
	if W == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(L)))
	if aN != aO {
		goto h
	}
	X = -1
	Y = W + X
	*(*int32)(unsafe.Add(a, uint32(T))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	aa = Z + X
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(U)))
	n = *(*int32)(unsafe.Add(a, uint32(ab+Z<<2+4)))
	if Y < 1 {
		goto i
	}
	if -1 < aa {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 63
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aP
i:
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g + 1
	if g == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	if g != 0 {
		goto c
	}
	Fn2323(m, n)
	a = m.M
c:
	ac = V + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ac < aQ {
		V = ac
		goto s
	}
b:
	f = b
	goto a
q:
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	R = b + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | aJ&3
	S = N + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = l
	goto r
h:
	h = 0
	ad = b + 24
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	aR = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4467(m, aR, 16860992)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aS == h {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		f = h
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		f = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = h
	goto a
	goto h
}
func Fn7887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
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
	f = *(*int32)(unsafe.Add(a, uint32(c+8)))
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
	h = *(*int32)(unsafe.Add(a, uint32(c+12)))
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
	j = *(*int32)(unsafe.Add(a, uint32(c+16)))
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
	l = *(*int32)(unsafe.Add(a, uint32(c+20)))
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
	o = *(*int32)(unsafe.Add(a, uint32(c+24)))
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
	q = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if q == 0 {
		goto h
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if s == 0 {
		goto i
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if u == 0 {
		goto j
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if w == 0 {
		goto k
	}
	x = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	if x != 0 {
		b = x
		goto a
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if y == 0 {
		goto l
	}
	z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, y, l2)
	a = m.M
	if z != 0 {
		b = z
		goto a
	}
l:
	A = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if A == 0 {
		goto m
	}
	B = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, A, l2)
	a = m.M
	if B != 0 {
		b = B
		goto a
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if C == 0 {
		goto n
	}
	D = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, C, l2)
	a = m.M
	if D != 0 {
		b = D
		goto a
	}
n:
	E = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if E == 0 {
		goto o
	}
	F = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, E, l2)
	a = m.M
	if F != 0 {
		b = F
		goto a
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if G == 0 {
		goto p
	}
	H = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, G, l2)
	a = m.M
	if H != 0 {
		b = H
		goto a
	}
p:
	b = 0
a:
	return b
}
func Fn7923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, g, y, aJ, z, aK, o, O, P, aL, aM, aN, Q, aO, aP, aQ int32
	var aR, aS, p, A, R, q, r, aT, aU, S, i, T, U, V, W, B int32
	var X, aV, Y, aW, C, D, Z, aa, s, t, aX, aY, ab, j, ac, ad int32
	var ae, af, E, ag, aZ, ah, a0, b, k, ai, a1, d, u, aj, a2, a3 int32
	var a4, ak, a5, n, a6, al, F, v, a7, am, a8, an, G, w, a9, ao int32
	var x, ba, ap, e, aq, ar, h, H, c, as, bb, at, bc, au, bd, be int32
	var av, bf, aw, I, bg, bh, J, ax, ay, K, az, aA, aB, aC, aD, aE int32
	var l, aF, aG, aH, L, N, f int32
	_ = aS
	aI = m.G0
	g = aI - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = -1
	if uint32(l2) < 2 {
		goto n
	}
	y = 0
	aJ = Fn4626(m, 16819588, l2, y, 1)
	a = m.M
	if aJ == y {
		f = y
		goto a
	}
n:
	if l2 < 1 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = m.G0
	o = aK - 16
	m.G0 = o
	if z == 19619644 {
		p = 1
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(z+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O+48)))
	if P == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(P+132)))
	if aL == 0 {
		goto g
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = Fn507(m, z, aN)
	a = m.M
	if Q != -1 {
		goto p
	}
	aO = Fn4469(m)
	a = m.M
	if aO != 0 {
		p = aM
		goto e
	}
p:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = Q
	p = 1
e:
	m.G0 = o + 16
	if p != 0 {
		goto q
	}
	f = 0
a:
	m.G0 = g + 16
	return f
f:
	Fn2323(m, N)
	a = m.M
	f = L
	goto a
c:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF <= 1073741823 {
		goto r
	}
	f = 0
	goto a
s:
	h = Fn591(m, l0)
	a = m.M
	if h == 0 {
		l = b
		goto c
	}
	H = 0
t:
	c = Fn592(m, h)
	a = m.M
	if c != 0 {
		goto u
	}
	as = 0
	bb = *(*int32)(unsafe.Add(a, _consts[3]))
	at = *(*int32)(unsafe.Add(a, uint32(bb+88)))
	if at == as {
		au = as
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bc
v:
	if au != 0 {
		goto d
	}
w:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if aB <= 1073741823 {
		goto x
	}
	f = b
	goto a
h:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	a1 = m.G0
	d = a1 - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if k == ai {
		goto y
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k | ak
	a5 = Fn2368(m, u, d+12, 19711516, d+8)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if -1 < a5 {
		goto z
	}
	if n&1 != 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	al = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto i
	}
	Fn2323(m, n)
	a = m.M
i:
	F = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v&1 != 0 {
		e = F
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	am = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		e = F
		goto b
	}
	Fn2323(m, v)
	a = m.M
	e = F
b:
	m.G0 = d + 16
	if e == 0 {
		l = k
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq <= 1073741823 {
		goto A
	}
	f = k
	goto a
q:
	D = 0
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	if t == aa {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85]))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86]))) = aY + -1
	Fn2386(m, t)
	a = m.M
	j = t
C:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	E = j + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	ag = j + -4
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | aZ&3
	*(*int32)(unsafe.Add(a, uint32(j+16))) = D
	*(*int32)(unsafe.Add(a, uint32(j+8))) = D
	ah = ac + 3824
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = E
	b = j
D:
	if b == 0 {
		f = D
		goto a
	}
	if 0 < Z {
		goto s
	}
	k = b
	goto h
o:
	A = 0
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85])))
	if r == R {
		goto E
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86]))) = aU + -1
	Fn2386(m, r)
	a = m.M
	i = r
F:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = *(*int32)(unsafe.Add(a, uint32(T+3836)))
	V = U + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	B = i + -8
	*(*int32)(unsafe.Add(a, uint32(W))) = B
	X = i + -4
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W | aV&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = A
	*(*int32)(unsafe.Add(a, uint32(i+8))) = A
	Y = T + 3824
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = U
	*(*int32)(unsafe.Add(a, uint32(V))) = B
	C = i
G:
	if C != 0 {
		k = C
		goto h
	}
	f = A
	goto a
g:
	aP = *(*int32)(unsafe.Add(a, uint32(O+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	aS = Fn4454(m, aR, 17024217, o)
	a = m.M
	p = aQ
	goto e
H:
	C = R
	goto G
E:
	S = Fn4588(m, 19608672)
	a = m.M
	if S == 0 {
		goto H
	}
	i = S
	goto F
I:
	b = aa
	goto D
B:
	ab = Fn4588(m, 19608672)
	a = m.M
	if ab == 0 {
		goto I
	}
	j = ab
	goto C
y:
	aj = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if aj == 0 {
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if a2 != 0 {
		e = 0
		goto b
	}
J:
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, u, a4, 16896653)
	a = m.M
	e = a3
	goto b
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	an = -2
	G = Fn922(m, u, a8&an, n&an, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w&1 != 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ao = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto j
	}
	Fn2323(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x&1 != 0 {
		e = G
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		e = G
		goto b
	}
	Fn2323(m, x)
	a = m.M
	e = G
	goto b
A:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar == 0 {
		L = k
		N = e
		goto f
	}
	f = k
	goto a
d:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		l = b
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		l = b
		goto c
	}
	Fn2323(m, h)
	a = m.M
	l = b
	goto c
u:
	if c == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+84)))
	if be&33554432 == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
K:
	bf = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aw = b + 8
	I = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bf <= I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = I + 1
	bg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bg+I<<2))) = c
	J = 0
l:
	if -1 < J {
		goto M
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
	goto d
M:
	K = Fn501(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	if K < 0 {
		goto d
	}
	if K <= Z-H {
		H = K + H
		goto t
	}
	goto w
k:
	Fn4503(m, 16937432, 569)
	a = m.M
	J = -1
	goto l
L:
	bh = Fn1700(m, b, c)
	a = m.M
	J = bh
	goto l
x:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC == 0 {
		L = b
		N = h
		goto f
	}
	f = b
	goto a
r:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	aH = 0
	if aG != 0 {
		f = aH
		goto a
	}
	L = aH
	N = l
	goto f
}
func Fn7946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var af, b, ag, ah, ai, aj, u, ak, al, n, c, am, an, ao, v, ap int32
	var f, aq, ar, as, at, au, w, av, x, y, aw, o, z, g, ax, A int32
	var h, p, B, C, e, D, E, i, F, ay, az, G, aA, H, aB, aC int32
	var I, q, aD, aE, J, j, K, L, N, O, P, Q, r, R, S, aF int32
	var T, aG, U, V, aH, aI, W, X, Y, aJ, s, Z, d, aK, t, aa int32
	var k, ab, ac, ad, ae, l int32
	_ = aI
	af = m.G0
	b = af - 32
	m.G0 = b
	if l3 != 0 {
		goto l
	}
	if l4 == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if ag == 0 {
		goto h
	}
l:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ai, 16803759)
	a = m.M
	l = ah
d:
	m.G0 = b + 32
	return l
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	u = 12
	ak = *(*int32)(unsafe.Add(a, uint32(aj+u)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	n = 0
	c = Fn920(m, 19708336, b+24, -2147483646, n)
	a = m.M
	am = int32(*(*int8)(unsafe.Add(a, uint32(l0+u))))
	if !(am < n) {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = -1
		l = c
		goto d
	}
	if c != 0 {
		f = n
		goto m
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	v = ao + 88
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	f = ap
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	if aq == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar < 0 {
		goto b
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(l0+12))))
	if -1 < as {
		goto b
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	w = au + 88
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	x = 16
	y = b + x
	aw = m.G0
	o = aw - x
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	z = *(*int32)(unsafe.Add(a, _consts[146]))
	g = Fn3324(m, 16961511, y)
	a = m.M
	if g != 0 {
		goto n
	}
	i = -1
f:
	m.G0 = o + 16
	if i == 0 {
		goto o
	}
	F = 0
	ay = *(*int32)(unsafe.Add(a, _consts[147]))
	az = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(az+88)))
	if G == F {
		H = F
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = aA
p:
	aB = Fn4470(m, H, ay)
	a = m.M
	if aB != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		aC = m.G0
		I = 16
		q = aC - I
		m.G0 = q
		*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
		Fn4472(m, 16961468, b, 0)
		a = m.M
		m.G0 = q + I
	}
o:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	J = aE + 88
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = av
	if j == aD {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto b
	}
	Fn2323(m, j)
	a = m.M
b:
	N = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = O
	if O != 0 {
		goto e
	}
	Fn2323(m, 19619644)
	a = m.M
e:
	P = l0 + 8
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = -1
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn5281(m, r)
	a = m.M
	Fn9293(m)
	a = m.M
	R = Fn9197(m, Q)
	a = m.M
	if R != 0 {
		goto r
	}
	S = 0
s:
	aF = *(*int32)(unsafe.Add(a, _consts[44]))
	if r != 0 {
		goto t
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ax = *(*int32)(unsafe.Add(a, _consts[23]))
	if z != 0 {
		goto u
	}
	A = ax
v:
	h = Fn3700(m, g, A, 1, l0, 0)
	a = m.M
	if h != 0 {
		goto w
	}
	e = -1
g:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		i = e
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		i = e
		goto f
	}
	Fn2323(m, g)
	a = m.M
	i = e
	goto f
w:
	p = 0
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		e = p
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		e = p
		goto g
	}
	Fn2323(m, h)
	a = m.M
	e = p
	goto g
u:
	A = z
	goto v
c:
	l = 0
	goto d
i:
	if f == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = s + 88
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	if d != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = f
j:
	goto c
k:
	if c != 0 {
		l = c
		goto d
	}
	goto i
q:
	Y = l0 + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn2582(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	goto k
r:
	*(*int32)(unsafe.Add(a, _consts[44])) = R
	S = -1
	goto s
y:
	T = l0 + 16
	aG = *(*int32)(unsafe.Add(a, uint32(T)))
	Fn2582(m, aG)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U <= S {
		goto k
	}
	V = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = aF
	aH = *(*int32)(unsafe.Add(a, _consts[91]))
	aI = Fn4495(m, aH, V, V)
	a = m.M
	if c == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
	goto c
t:
	Fn5299(m, r)
	a = m.M
	goto y
a:
	goto j
x:
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aK == 0 {
		goto z
	}
	t = s + 88
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	Fn1187(m, d, f)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	if k == aa {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto a
	}
	Fn2323(m, k)
	a = m.M
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(s+88))) = f
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
	goto a
}
func Fn8012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, ar, b, n, y, as, z, A, B, C, g, at, au, av, c, o int32
	var D, E, F, G, p, H, aw, I, J, ax, ay, az, K, L, e, N int32
	var aA, O, P, q, aB, r, aC, aD, j, Q, aE, R, S, s, aF, T int32
	var U, h, V, W, t, X, Y, Z, u, aa, ab, aG, l, i, ac, aH int32
	var v, ad, ae, aI, aJ, aK, aL, af, aM, aN, aO, k, ag, ah, f, ai int32
	var aj, ak, aP, al, aQ, am, an, aR, aS, ao, w, aT, aU, aV, ap, d int32
	var aW, aX, aY, aZ, a0, aq int64
	_, _ = aO, aV
	x = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	n = -1
	y = b + 12
	if y != 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, _consts[148]))
	Fn4467(m, as, 16890042)
	a = m.M
	C = -1
n:
	if C == -1 {
		d = n
		goto a
	}
	g = b + 12
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at != 0 {
		goto o
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, av, 16965505)
	a = m.M
	e = au
e:
	if e == 0 {
		d = n
		goto a
	}
	N = l0 + 8
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	O = 19719636
	P = Fn920(m, O, b+56, -2147483646, 0)
	a = m.M
	if P != 0 {
		h = P
		goto p
	}
q:
	q = 0
	aB = m.G0
	r = aB - 16
	m.G0 = r
	aC = *(*int32)(unsafe.Add(a, _consts[91]))
	aD = Fn4474(m, aC)
	a = m.M
	if aD == q {
		s = q
		goto f
	}
	j = Fn4477(m)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if Q == 0 {
		goto g
	}
	aE = Fn1789(m, Q, r+12)
	a = m.M
	Fn4479(m)
	a = m.M
	if aE != 27 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	s = 1
f:
	m.G0 = r + 16
	if s == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	T = 0
	U = Fn920(m, O, b+56, -2147483646, T)
	a = m.M
	if U == T {
		goto q
	}
	h = U
p:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	if h != 19619644 {
		goto s
	}
	t = -2
	X = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < X {
		d = t
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = Y
	if Y != 0 {
		d = t
		goto a
	}
	Fn2323(m, 19619644)
	a = m.M
	d = t
a:
	m.G0 = b + 64
	return d
m:
	*(*int32)(unsafe.Add(a, uint32(y))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = x
	z = b + 20
	*(*int32)(unsafe.Add(a, uint32(z))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+16))) = x
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b+24))) = A
	*(*int64)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = A
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = B
	*(*int32)(unsafe.Add(a, uint32(b+44))) = B
	*(*int32)(unsafe.Add(a, uint32(b+40))) = -1 & z
	C = 0
	goto n
o:
	c = Fn4588(m, 19616524)
	a = m.M
	if c == 0 {
		e = 0
		goto e
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	p = c + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	H = c + -4
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | aw&3
	I = c + 20
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	J = D + 3824
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	aW = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c+40))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = a0
	ay = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(c+56))) = ay
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	az = Fn2162(m, c, o)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	e = az
	goto e
s:
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	aG = m.G0
	l = aG - 16
	m.G0 = l
	i = Fn509(m, h)
	a = m.M
	if i != 0 {
		goto t
	}
	f = -1
c:
	m.G0 = l + 16
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto k
	}
	Fn2323(m, h)
	a = m.M
k:
	if f != -1 {
		goto u
	}
	ak = 0
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	al = *(*int32)(unsafe.Add(a, uint32(aP+88)))
	if al == ak {
		am = ak
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = aQ
v:
	if am == 0 {
		goto d
	}
	an = 0
	aR = *(*int32)(unsafe.Add(a, _consts[91]))
	aS = m.G0
	ao = 16
	w = aS - ao
	m.G0 = w
	aT = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = an
	Fn4490(m, aT, aR, 16930237, an)
	a = m.M
	m.G0 = w + ao
	d = -1
	goto a
r:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		d = n
		goto a
	}
	u = -1
	aa = Z + u
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		d = u
		goto a
	}
	Fn2323(m, e)
	a = m.M
	d = u
	goto a
g:
	Fn4456(m, j)
	a = m.M
	s = q
	goto f
t:
	ac = Fn1792(m, i)
	a = m.M
	if ac != -1 {
		k = ac
		goto l
	}
	aH = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if ad == aH {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	if ae == 0 {
		goto b
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = Fn4470(m, ae, aJ)
	a = m.M
	if aK == aI {
		goto b
	}
	Fn4460(m, v)
	a = m.M
	if ab != 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aL&3 == 2 {
		goto x
	}
	af = 2147483647
y:
	k = af
l:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		f = k
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		f = k
		goto c
	}
	Fn2323(m, i)
	a = m.M
	f = k
	goto c
b:
	k = -1
	goto l
w:
	aM = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	aO = Fn4459(m, v, ab, 16846570, l)
	a = m.M
	goto b
x:
	af = -2147483648
	goto y
z:
	if f != 0 {
		goto A
	}
	d = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	aU = *(*int32)(unsafe.Add(a, _consts[91]))
	aV = Fn4454(m, aU, 17014555, b)
	a = m.M
	d = -1
	goto a
u:
	if f < 0 {
		goto d
	}
	if f <= l2 {
		goto z
	}
	goto d
A:
	ap = l0 + 40
	aq = *(*int64)(unsafe.Add(a, uint32(ap)))
	if aq == -1 {
		d = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ap))) = aq + base.I64_extend_i32_u(f)
	d = f
	goto a
}
func Fn8015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, b, l, w, al, x, y, z, A, g, am, an, ao, c, o, B int32
	var C, D, E, p, F, ap, G, H, aq, ar, as, I, J, d, K, L int32
	var at, N, O, q, au, r, av, aw, j, P, ax, Q, R, s, t, ay int32
	var S, h, az, T, U, V, W, X, u, Y, Z, aA, n, i, aa, aB int32
	var v, ab, ac, aC, aD, aE, aF, ad, aG, aH, aI, k, ae, af, e, ag int32
	var ah, aJ, aK, ai, f int32
	var aL, aM, aN, aO, aP, aj int64
	_, _ = aI, aK
	ak = m.G0
	b = ak - 64
	m.G0 = b
	l = -1
	w = b + 12
	if w != 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, _consts[148]))
	Fn4467(m, al, 16890042)
	a = m.M
	A = -1
n:
	if A == -1 {
		f = l
		goto a
	}
	g = b + 12
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am != 0 {
		goto o
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ao, 16965505)
	a = m.M
	d = an
d:
	if d == 0 {
		f = l
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = K
	L = l0 + 8
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	N = 19724252
	O = Fn920(m, N, b+56, -2147483646, K)
	a = m.M
	if O != 0 {
		h = O
		goto p
	}
q:
	q = 0
	au = m.G0
	r = au - 16
	m.G0 = r
	av = *(*int32)(unsafe.Add(a, _consts[91]))
	aw = Fn4474(m, av)
	a = m.M
	if aw == q {
		s = q
		goto e
	}
	j = Fn4477(m)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if P == 0 {
		goto f
	}
	ax = Fn1789(m, P, r+12)
	a = m.M
	Fn4479(m)
	a = m.M
	if ax != 27 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto g
	}
	Fn2323(m, j)
	a = m.M
g:
	s = 1
e:
	m.G0 = r + 16
	if s == 0 {
		goto r
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = t
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	S = Fn920(m, N, b+56, -2147483646, t)
	a = m.M
	if S == t {
		goto q
	}
	h = S
p:
	az = *(*int32)(unsafe.Add(a, _consts[44]))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	if h != 19619644 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, _consts[19])) = W
	if W != 0 {
		goto i
	}
	Fn2323(m, 19619644)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, _consts[44])) = az
	f = -2
a:
	m.G0 = b + 64
	return f
m:
	*(*int32)(unsafe.Add(a, uint32(w))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 1
	x = b + 20
	*(*int32)(unsafe.Add(a, uint32(x))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b+24))) = y
	*(*int64)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = y
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = z
	*(*int32)(unsafe.Add(a, uint32(b+44))) = z
	*(*int32)(unsafe.Add(a, uint32(b+40))) = -1 & x
	A = 0
	goto n
o:
	c = Fn4588(m, 19616524)
	a = m.M
	if c == 0 {
		d = 0
		goto d
	}
	o = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	p = c + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	F = c + -4
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | ap&3
	G = c + 20
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	H = B + 3824
	aq = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	aL = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c+40))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = aP
	ar = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(c+56))) = ar
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	as = Fn2162(m, c, o)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	d = as
	goto d
s:
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = m.G0
	n = aA - 16
	m.G0 = n
	i = Fn509(m, h)
	a = m.M
	if i != 0 {
		goto t
	}
	e = -1
c:
	m.G0 = n + 16
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto k
	}
	Fn2323(m, h)
	a = m.M
k:
	if e < 0 {
		goto u
	}
	if e <= l2 {
		goto v
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	aJ = *(*int32)(unsafe.Add(a, _consts[91]))
	aK = Fn4454(m, aJ, 17014635, b)
	a = m.M
	f = l
	goto a
r:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		f = l
		goto a
	}
	u = -1
	Y = X + u
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		f = u
		goto a
	}
	Fn2323(m, d)
	a = m.M
	f = u
	goto a
f:
	Fn4456(m, j)
	a = m.M
	s = q
	goto e
t:
	aa = Fn1792(m, i)
	a = m.M
	if aa != -1 {
		k = aa
		goto l
	}
	aB = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if ab == aB {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if ac == 0 {
		goto b
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	aE = Fn4470(m, ac, aD)
	a = m.M
	if aE == aC {
		goto b
	}
	Fn4460(m, v)
	a = m.M
	if Z != 0 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aF&3 == 2 {
		goto x
	}
	ad = 2147483647
y:
	k = ad
l:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		e = k
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		e = k
		goto c
	}
	Fn2323(m, i)
	a = m.M
	e = k
	goto c
b:
	k = -1
	goto l
w:
	aG = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	aI = Fn4459(m, v, Z, 16846570, n)
	a = m.M
	goto b
x:
	ad = -2147483648
	goto y
v:
	if e == 0 {
		f = 0
		goto a
	}
	ai = l0 + 40
	aj = *(*int64)(unsafe.Add(a, uint32(ai)))
	if aj == -1 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(ai))) = aj + base.I64_extend_i32_u(e)
z:
	f = e
	goto a
}
func Fn8040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, t, c, aE, h, u, v, w, G, x, H, d, aF, b, aG, aH int32
	var aI, i, aJ, I, J, K, L, aK, y, z, N, aL, j, O, P, aM int32
	var Q, k, R, S, T, U, aN, V, aO, W, A, X, l, Y, aP, n int32
	var aQ, B, aR, Z, aa, C, ab, ac, aS, D, aT, ad, aU, aV, aW, aX int32
	var E, ae, F, o, aY, p, e, af, ag, aZ, ah, ai, aj, f, ak, al int32
	var q, am, an, ao, ap, aq, a0, ar, as, a1, at, au, a2, av, aw, ax int32
	var a3, a4, ay, r, az, aA, s, a5, a6, a7, a8, aB, g int32
	var a9, aC int64
	_, _ = aX, a2
	aD = m.G0
	t = aD - 16
	m.G0 = t
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	u = l1 + 16
	v = aE + c
f:
	w = 0
	G = Fn4625(m, u, c, l2, w, 19908832, 1, 2, w, w, t+8)
	a = m.M
	if G != 0 {
		x = G
		H = v
		goto g
	}
	g = -1
a:
	m.G0 = t + 16
	return g
g:
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	if H == 1 {
		A = 131072
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x+4)))
	b = Fn509(m, aF)
	a = m.M
	if b == 0 {
		goto q
	}
	if b != 0 {
		goto r
	}
	Fn4503(m, 16937622, 714)
	a = m.M
i:
	Q = -1
s:
	k = Q
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	if k != -1 {
		A = k
		goto h
	}
q:
	T = -1
	U = 0
	aN = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, uint32(aN+88)))
	if V == U {
		W = U
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aO
t:
	if W != 0 {
		g = T
		goto a
	}
	A = T
h:
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	X = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = 19904408
	aP = m.G0
	n = aP - 16
	m.G0 = n
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if aQ&2 == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l+448)))
	if B == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if aR == Y {
		E = B
		goto m
	}
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l+172)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aa < 2 {
		goto l
	}
	C = Z + 20
	ab = aa + -1
v:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ac+85))))
	if aS&2 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(ac+448)))
	if D == 0 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D+44)))
	if aT == Y {
		E = D
		goto m
	}
n:
	ad = ab + -1
	if ad != 0 {
		C = C + 4
		ab = ad
		goto v
	}
l:
	aU = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[7]))
	aX = Fn4454(m, aW, 16899538, n)
	a = m.M
	E = aV
m:
	m.G0 = n + 16
	ae = 12
	F = *(*int32)(unsafe.Add(a, uint32(E+ae)))
	o = 0
	aY = m.G0
	p = aY - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	e = Fn920(m, 19724220, p+ae, -2147483647, o)
	a = m.M
	if e == o {
		f = o
		goto b
	}
	if e == 19571608 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto o
	}
	Fn2323(m, e)
	a = m.M
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(F+4)))
	Fn4467(m, aZ, 16996793)
	a = m.M
	f = o
b:
	m.G0 = p + 16
	if f == 0 {
		g = X
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
x:
	al = l0 + 8
	q = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = d
	if q == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto c
	}
	Fn2323(m, q)
	a = m.M
c:
	ao = l0 + 104
	*(*int32)(unsafe.Add(a, uint32(ao))) = A
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 4294967296
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap < aq {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, a0, 16884299)
	a = m.M
	s = -1
d:
	if s < 0 {
		g = X
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = aC
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = aC
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(F+36)))
	if a5 != a6 {
		aB = ap
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(F+48)))
	aB = base.B2i32(a7 == a8)
z:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = aB
	g = 0
	goto a
p:
	h = l1 + 16
	if h == 0 {
		u = h
		v = c
		goto f
	}
	if 2 <= uint32(c+-1) {
		u = h
		v = c
		goto f
	}
	x = h
	H = c
	goto g
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&1 == 0 {
		aI = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aI, 16928100)
		a = m.M
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(i)) {
		aJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
		k = aJ * (1 - i&3)
		goto j
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = i & I
	L = J<<2 + b
	aK = *(*int32)(unsafe.Add(a, uint32(L+8)))
	y = aK
	z = L + 4
	N = J + -1
A:
	if 3 < uint32(y) {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	j = aL | y<<30
	O = N + -1
	if 0 < O {
		y = j
		z = z + -4
		N = O
		goto A
	}
	if j < 0 {
		goto B
	}
	k = j * (1 - K)
	goto j
e:
	aM = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, aM, 16800745)
	a = m.M
	goto i
B:
	if uint32(K) < 2 {
		goto e
	}
	P = -2147483648
	if j == P {
		Q = P
		goto s
	}
	goto e
w:
	ah = *(*int32)(unsafe.Add(a, _consts[114]))
	if !(ah <= 1073741823) {
		f = 19571608
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, _consts[114])) = ai
	if ai != 0 {
		f = 19571608
		goto b
	}
	aj = 19571608
	Fn2323(m, aj)
	a = m.M
	f = aj
	goto b
y:
	ar = l0 + 48
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 0 {
		at = aq
		goto C
	}
	Fn2582(m, as)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	at = a1
C:
	au = Fn2579(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar))) = au
	if au == 0 {
		a2 = Fn4493(m)
		a = m.M
		s = -1
		goto d
	}
	av = l0 + 96
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == 0 {
		goto D
	}
	Fn5712(m, aw)
	a = m.M
D:
	ax = Fn5711(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av))) = ax
	if ax == 0 {
		a3 = *(*int32)(unsafe.Add(a, _consts[94]))
		Fn4467(m, a3, 16872276)
		a = m.M
		s = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	ay = a4 + -1
	r = ay
E:
	az = 1
	if r&az != 0 {
		r = r >> (uint(az) % 32)
		goto E
	}
	if r != 0 {
		goto F
	}
	aA = ay
G:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = aA
	a9 = Fn8033(m, l0)
	a = m.M
	if a9 != -1 {
		goto H
	}
	Fn4479(m)
	a = m.M
H:
	s = 0
	goto d
F:
	aA = 0
	goto G
}
func Fn8043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var az, aA, D, aB, aC, E, aD, aE, h, r, F, G, i, H, aF, aG int32
	var aH, I, aI, aJ, aK, f, aL, aM, aN, aO, aP, aQ, aR, J, K, L int32
	var aS, aT, N, O, aU, P, s, Q, aV, t, aW, aX, aY, u, aZ, a0 int32
	var R, a1, g, a2, S, T, v, a3, U, w, a4, a5, j, x, a6, V int32
	var W, X, a7, b, Y, Z, a8, a9, ba, c, d, k, aa, ab, bb, l int32
	var ac, ad, ae, af, bc, ag, ah, bd, be, bf, y, ai, z, o, bg, aj int32
	var ak int32
	var al, bh, bi, am, an, ao, ap, aq, ar, A, as, bj, bk, at, B, bl int64
	var au, bm, av, bn, aw, ax, bo, p, n, q, C, e, ay int64
	_, _, _, _, _ = aP, aS, aZ, bf, bg
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < az {
		goto r
	}
	aA = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	aB = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aB == aA {
		goto s
	}
	Fn4467(m, D, 16930740)
	a = m.M
	return 0
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aC == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aD == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(E+8)))
	i = int32(uint32(aE) >> 31)
d:
	H = 0
	if i < H {
		ak = H
		goto f
	}
	if i == 0 {
		goto g
	}
t:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aF == 0 {
		goto h
	}
	al = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if al == -1 {
		goto h
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if base.I32_wrap_i64(al-bh) != 0 {
		goto g
	}
h:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aH, 16902253)
	a = m.M
	return aG
s:
	Fn4467(m, D, 16798682)
	a = m.M
	return 0
f:
	return ak
g:
	I = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	bi = Fn5433(m, 0)
	a = m.M
	aJ = Fn5057(m, aI, bi, 0)
	a = m.M
	if aJ != 0 {
		goto i
	}
	aK = m.G0
	f = aK - 32
	m.G0 = f
	aL = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	aM = Fn5698(m)
	a = m.M
	if aL != aM {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[94]))
	aP = Fn4454(m, aO, 16961528, f)
	a = m.M
	s = aN
j:
	m.G0 = f + 32
	if s != 0 {
		goto i
	}
	return 0
u:
	h = Fn2349(m, E, 19708364)
	a = m.M
	if h == 0 {
		return 0
	}
	r = Fn2345(m, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		i = r
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		i = r
		goto d
	}
	Fn2323(m, h)
	a = m.M
	i = r
	goto d
i:
	Q = l0 + 100
	aV = m.G0
	t = aV - 16
	m.G0 = t
	aW = *(*int32)(unsafe.Add(a, _consts[149]))
	if aW != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = 1
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if aX != 0 {
		goto w
	}
	aY = 1
	*(*uint8)(unsafe.Add(a, _consts[150])) = uint8(aY)
w:
	u = 19666336
	aZ = Fn9331(m, u)
	a = m.M
	a0 = Fn9332(m, u, 19551284)
	a = m.M
	if a0 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[151])) = u
k:
	R = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = R
	m.G0 = t + 16
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	a1 = m.G0
	g = a1 - 16
	m.G0 = g
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a2 == 0 {
		goto c
	}
	am = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if am == -1 {
		goto c
	}
	an = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if an == am {
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	ap = 0
	S = l0 + 64
	aq = *(*int64)(unsafe.Add(a, uint32(S)))
	if aq < ap {
		goto x
	}
	ar = aq - ao
y:
	A = ao - an + ar
	if A == 0 {
		goto l
	}
	as = 0
	bj = Fn8014(m, l0, as-A, 1)
	a = m.M
	if as <= bj {
		goto z
	}
	b = 0
a:
	m.G0 = g + 16
	if b == 0 {
		y = I
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto n
	}
	Fn2323(m, b)
	a = m.M
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if a8 == 0 {
		goto A
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if bm != -1 {
		goto B
	}
	av = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a9 == 0 {
		p = av
		goto e
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if bn == -1 {
		p = av
		goto e
	}
B:
	aw = 0
	ax = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if ax < aw {
		p = aw
		goto e
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	p = bo - ax
e:
	ba = m.G0
	c = ba - 32
	m.G0 = c
	n = -1
	d = Fn1811(m, p)
	a = m.M
	if d == 0 {
		e = n
		goto b
	}
	k = Fn1784(m, 1)
	a = m.M
	if k != 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		e = n
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		e = n
		goto b
	}
	Fn2323(m, d)
	a = m.M
	e = n
b:
	m.G0 = c + 32
	ay = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = ay
	if e == ay {
		y = I
		goto m
	}
A:
	y = 19619644
m:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai
	z = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bg = base.B2i32(o == 1)
	if o == 1 {
		goto D
	}
	aj = o
E:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aj)
	if o == 1 {
		goto F
	}
	Fn5083(m, z)
	a = m.M
F:
	ak = y
	goto f
v:
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	aR = Fn5246(m, aQ)
	a = m.M
	J = Fn4657(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if aR == 0 {
		L = 1
		aS = Fn5715(m, K, L)
		a = m.M
		Fn4658(m, J)
		a = m.M
		s = L
		goto j
	}
	aT = Fn5713(m, K, 1000000, 0)
	a = m.M
	Fn4658(m, J)
	a = m.M
	N = 1
	if aT == N {
		s = N
		goto j
	}
	O = Fn2336(m, l0)
	a = m.M
	if O == 0 {
		P = 16979303
		goto G
	}
	aU = Fn3381(m, O)
	a = m.M
	P = aU
G:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	Fn5249(m, 16778512, 16822115, f+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	b = 19619644
	goto a
l:
	v = l0 + 80
H:
	at = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	B = *(*int64)(unsafe.Add(a, uint32(v)))
	if at <= B {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	U = Fn8015(m, l0, a3+base.I32_wrap_i64(B), base.I32_wrap_i64(at-B))
	a = m.M
	switch U + 2 {
	case 0:
		goto I
	case 1:
		b = 0
		goto a
	default:
	}
	bl = *(*int64)(unsafe.Add(a, uint32(v)))
	au = bl + base.I64_extend_i32_u(U)
	*(*int64)(unsafe.Add(a, uint32(S))) = au
	*(*int64)(unsafe.Add(a, uint32(v))) = au
	X = 0
	a7 = Fn7545(m)
	a = m.M
	if X <= a7 {
		goto H
	}
	b = X
	goto a
x:
	ar = ap
	goto y
z:
	T = l0 + 64
	bk = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(T))) = bk - A
	goto l
I:
	Fn4479(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 16880008
	w = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	a4 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	a5 = *(*int32)(unsafe.Add(a, _consts[152]))
	j = Fn909(m, a5, 16852402, g)
	a = m.M
	if j == w {
		b = w
		goto a
	}
	x = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[152]))
	Fn4462(m, a6, j)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		b = x
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		b = x
		goto a
	}
	Fn2323(m, j)
	a = m.M
	b = x
	goto a
C:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	l = Fn921(m, bb, 19720692, c+16)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto o
	}
	Fn2323(m, d)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto p
	}
	Fn2323(m, k)
	a = m.M
p:
	if l == 0 {
		e = n
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	q = Fn7886(m, l, bc)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto q
	}
	Fn2323(m, l)
	a = m.M
q:
	C = -1
	if C < q {
		goto J
	}
	bd = Fn4469(m)
	a = m.M
	if bd != 0 {
		e = C
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	be = *(*int32)(unsafe.Add(a, _consts[91]))
	bf = Fn4454(m, be, 16922022, c)
	a = m.M
	e = C
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = q
	e = q
	goto b
D:
	aj = ai
	goto E
}
func Fn8219(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, N, O, P, b, n, o, p, q, r, s, l, t, h, u int32
	var i, v, w, x, y, e, z, f, A, Q, B, C, D, E, F, j int32
	var G, H, k, I, J, K, L, d int32
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if N != l0 {
		d = g
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b = Fn592(m, P)
	a = m.M
	if b == 0 {
		d = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if n != 19619644 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		l = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	l = b
d:
	t = c + 24
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = b
	u = c + 20
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	if i == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	if h == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto b
	}
	Fn2323(m, h)
	a = m.M
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
h:
	f = *(*int32)(unsafe.Add(a, uint32(c+20)))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
i:
	Q = Fn2344(m, e, f, 2)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	if Q < 1 {
		d = g
		goto a
	}
	F = c + 24
	j = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	H = c + 20
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	if k == G {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		d = j
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		d = j
		goto a
	}
	K = j
	L = k
j:
	Fn2323(m, L)
	a = m.M
	d = K
a:
	return d
g:
	p = Fn903(m, n, b)
	a = m.M
	if p != 0 {
		l = p
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		d = g
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = 0
	if r != 0 {
		d = s
		goto a
	}
	K = s
	L = b
	goto j
}
func Fn8287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aZ, b, a0, k, y, h, S, l, z, i, T, U, c, a1, a2, a3 int32
	var n, a4, V, W, X, Y, a5, A, B, Z, a6, o, aa, ab, a7, ac int32
	var p, ad, ae, af, a8, ag, a9, ah, C, D, ba, d, bb, bc, bd, q int32
	var be, ai, aj, ak, al, bf, E, F, am, bg, r, an, ao, bh, ap, s int32
	var aq, ar, as, bi, at, bj, au, f, g, bk, t, bl, av, aw, bm, bn int32
	var bo, bp, ax, G, bq, br, e, ay, az, bs, aA, aB, u, aC, aD, bt int32
	var bu, H, bv, v, aE, I, aF, J, aG, aH, bw, w, aI, bx, K, by int32
	var L, bz, bA, bB, bC, N, O, bD, aJ, bE, aK, bF, aL, aM, bG, x int32
	var aN, aO, aP, aQ, aR, bH, P, aS, aT, Q, aU, aV, aW, aX, R, aY int32
	var j int32
	_, _ = bp, bs
	aZ = m.G0
	b = aZ - 144
	m.G0 = b
	if l4 == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	y = l3 + a0 + -1
g:
	h = 0
	S = Fn4625(m, l2, l3, h, l4, 19916156, 1, 3, h, h, b)
	a = m.M
	if S == h {
		j = h
		goto a
	}
	l = S
	z = y
r:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	T = 2147483647
	if z != 0 {
		goto s
	}
	f = 0
	g = T
b:
	bk = m.G0
	t = bk - 16
	m.G0 = t
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bl&2 != 0 {
		goto t
	}
	aw = 16893528
u:
	bm = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	bp = Fn4454(m, bo, aw, t)
	a = m.M
	ax = bn
v:
	m.G0 = t + 16
	G = 12
	bq = *(*int32)(unsafe.Add(a, uint32(ax+G)))
	br = m.G0
	e = br - 16
	m.G0 = e
	base.MemoryFill(m, b+G, int32(0), int32(132))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if ay&1879048192 != 0 {
		goto w
	}
	az = Fn2579(m, ay<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+112))) = az
	if az != 0 {
		goto x
	}
w:
	bs = Fn4493(m)
	a = m.M
c:
	aH = b + 112
	bw = *(*int32)(unsafe.Add(a, uint32(aH)))
	Fn2582(m, bw)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = w
	aI = b + 32
	bx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bx == w {
		K = w
		goto h
	}
	Fn519(m, aI)
	a = m.M
	K = w
h:
	m.G0 = e + 16
	if K == 0 {
		j = 0
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	L = l0 + 44
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	switch bz + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	bC = Fn8291(m, b+12, L, 1)
	a = m.M
	N = bC
i:
	O = 0
	bD = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bD+88)))
	if aJ == O {
		aK = O
		goto A
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = bE
A:
	if aK != 0 {
		aL = O
		goto B
	}
	bF = Fn8292(m, bq, l0, b+12, N)
	a = m.M
	aL = bF
B:
	aM = b + 32
	bG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bG == 0 {
		goto C
	}
	Fn519(m, aM)
	a = m.M
C:
	x = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if x == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto d
	}
	Fn2323(m, x)
	a = m.M
d:
	aP = b + 116
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 0 {
		goto D
	}
	Fn2582(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
D:
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 0
	aR = b + 112
	bH = *(*int32)(unsafe.Add(a, uint32(aR)))
	Fn2582(m, bH)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = P
	aS = b + 132
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = P
	if aT == P {
		goto E
	}
	Q = aT
F:
	aU = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	Fn2582(m, Q)
	a = m.M
	if aU != 0 {
		Q = aU
		goto F
	}
E:
	aV = b + 136
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX
	if aW == aX {
		goto G
	}
	R = aW
H:
	aY = *(*int32)(unsafe.Add(a, uint32(R+20)))
	Fn2582(m, R)
	a = m.M
	if aY != 0 {
		R = aY
		goto H
	}
G:
	j = aL
a:
	m.G0 = b + 144
	return j
q:
	k = l3 + -1
	if l2 == 0 {
		y = k
		goto g
	}
	if uint32(k) < 3 {
		l = l2
		z = k
		goto r
	}
	y = k
	goto g
s:
	U = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if U != 0 {
		goto I
	}
	D = 0
J:
	ba = *(*int32)(unsafe.Add(a, uint32(l+8)))
	d = Fn509(m, ba)
	a = m.M
	if d == 0 {
		goto K
	}
	if d != 0 {
		goto L
	}
	Fn4503(m, 16937622, 714)
	a = m.M
j:
	ap = -1
M:
	s = ap
k:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto l
	}
	Fn2323(m, d)
	a = m.M
l:
	if s != -1 {
		f = D
		g = s
		goto b
	}
K:
	as = 0
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	at = *(*int32)(unsafe.Add(a, uint32(bi+88)))
	if at == as {
		au = as
		goto N
	}
	bj = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bj
N:
	if au == 0 {
		goto O
	}
	j = 0
	goto a
I:
	c = Fn509(m, U)
	a = m.M
	if c == 0 {
		goto P
	}
	if c != 0 {
		goto Q
	}
	Fn4503(m, 16937622, 714)
	a = m.M
m:
	ac = -1
R:
	p = ac
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	Fn2323(m, c)
	a = m.M
o:
	if p != -1 {
		C = p
		goto p
	}
P:
	af = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if ag == af {
		ah = af
		goto S
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = a9
S:
	if ah == 0 {
		goto T
	}
	j = 0
	goto a
p:
	if z == 1 {
		f = C
		g = T
		goto b
	}
	D = C
	goto J
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if a2&1 == 0 {
		a3 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, a3, 16928100)
		a = m.M
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(n)) {
		a4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
		p = a4 * (1 - n&3)
		goto n
	}
	V = 3
	W = int32(uint32(n) >> (uint(V) % 32))
	X = n & V
	Y = W<<2 + c
	a5 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	A = a5
	B = Y + 4
	Z = W + -1
U:
	if 3 < uint32(A) {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	o = a6 | A<<30
	aa = Z + -1
	if 0 < aa {
		A = o
		B = B + -4
		Z = aa
		goto U
	}
	if o < 0 {
		goto V
	}
	p = o * (1 - X)
	goto n
e:
	a7 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, a7, 16800745)
	a = m.M
	goto m
V:
	if uint32(X) < 2 {
		goto e
	}
	ab = -2147483648
	if o == ab {
		ac = ab
		goto R
	}
	goto e
T:
	C = -1
	goto p
L:
	bb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&1 == 0 {
		bd = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bd, 16928100)
		a = m.M
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(q)) {
		be = *(*int32)(unsafe.Add(a, uint32(d+12)))
		s = be * (1 - q&3)
		goto k
	}
	ai = 3
	aj = int32(uint32(q) >> (uint(ai) % 32))
	ak = q & ai
	al = aj<<2 + d
	bf = *(*int32)(unsafe.Add(a, uint32(al+8)))
	E = bf
	F = al + 4
	am = aj + -1
W:
	if 3 < uint32(E) {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	r = bg | E<<30
	an = am + -1
	if 0 < an {
		E = r
		F = F + -4
		am = an
		goto W
	}
	if r < 0 {
		goto X
	}
	s = r * (1 - ak)
	goto k
f:
	bh = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, bh, 16800745)
	a = m.M
	goto j
X:
	if uint32(ak) < 2 {
		goto f
	}
	ao = -2147483648
	if r == ao {
		ap = ao
		goto M
	}
	goto f
O:
	f = D
	g = -1
	goto b
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if av != 0 {
		ax = av
		goto v
	}
	aw = 16899772
	goto u
x:
	aA = b + 32
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int64)(unsafe.Add(a, uint32(b+104))) = -1
	u = Fn8271(m, i, e+12, e+8, e+4, aA)
	a = m.M
	if u == aB {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD == 0 {
		goto Y
	}
	if aC == 0 {
		bt = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bt, 16798079)
		a = m.M
		goto c
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = aD
	*(*int64)(unsafe.Add(a, uint32(b+92))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = H
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	bv = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = int32(uint32(bv)>>7) & 1
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g < v {
		goto aa
	}
	aE = v
ab:
	if g < 0 {
		goto ac
	}
	I = aE
ad:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = u + H*I
	if f < v {
		goto ae
	}
	aF = v
af:
	if f < 0 {
		goto ag
	}
	J = aF
ah:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u + H*J
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = I
	*(*int32)(unsafe.Add(a, uint32(b+76))) = J
	*(*int32)(unsafe.Add(a, uint32(b+28))) = i
	K = i
	goto h
Y:
	if aC < 1 {
		goto Z
	}
	bu = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bu, 16798130)
	a = m.M
	goto c
aa:
	aE = g
	goto ab
ac:
	I = 0
	goto ad
ae:
	aF = f
	goto af
ag:
	J = 0
	goto ah
z:
	bB = Fn8290(m, b+12, L, 1)
	a = m.M
	N = bB
	goto i
y:
	bA = Fn8289(m, b+12, L, 1)
	a = m.M
	N = bA
	goto i
}
func Fn8294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aZ, b, a0, k, y, h, S, l, z, i, T, U, c, a1, a2, a3 int32
	var n, a4, V, W, X, Y, a5, A, B, Z, a6, o, aa, ab, a7, ac int32
	var p, ad, ae, af, a8, ag, a9, ah, C, D, ba, d, bb, bc, bd, q int32
	var be, ai, aj, ak, al, bf, E, F, am, bg, r, an, ao, bh, ap, s int32
	var aq, ar, as, bi, at, bj, au, f, g, bk, t, bl, av, aw, bm, bn int32
	var bo, bp, ax, G, bq, br, e, ay, az, bs, aA, aB, u, aC, aD, bt int32
	var bu, H, bv, v, aE, I, aF, J, aG, aH, bw, w, aI, bx, K, by int32
	var bz, L, bA, bB, bC, N, O, bD, aJ, bE, aK, bF, aL, aM, bG, x int32
	var aN, aO, aP, aQ, aR, bH, P, aS, aT, Q, aU, aV, aW, aX, R, aY int32
	var j int32
	_, _ = bp, bs
	aZ = m.G0
	b = aZ - 144
	m.G0 = b
	if l4 == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	y = l3 + a0 + -1
g:
	h = 0
	S = Fn4625(m, l2, l3, h, l4, 19916236, 1, 3, h, h, b)
	a = m.M
	if S == h {
		j = h
		goto a
	}
	l = S
	z = y
r:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	T = 2147483647
	if z != 0 {
		goto s
	}
	f = 0
	g = T
b:
	bk = m.G0
	t = bk - 16
	m.G0 = t
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bl&2 != 0 {
		goto t
	}
	aw = 16893528
u:
	bm = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	bp = Fn4454(m, bo, aw, t)
	a = m.M
	ax = bn
v:
	m.G0 = t + 16
	G = 12
	bq = *(*int32)(unsafe.Add(a, uint32(ax+G)))
	br = m.G0
	e = br - 16
	m.G0 = e
	base.MemoryFill(m, b+G, int32(0), int32(132))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if ay&1879048192 != 0 {
		goto w
	}
	az = Fn2579(m, ay<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+112))) = az
	if az != 0 {
		goto x
	}
w:
	bs = Fn4493(m)
	a = m.M
c:
	aH = b + 112
	bw = *(*int32)(unsafe.Add(a, uint32(aH)))
	Fn2582(m, bw)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = w
	aI = b + 32
	bx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bx == w {
		K = w
		goto h
	}
	Fn519(m, aI)
	a = m.M
	K = w
h:
	m.G0 = e + 16
	if K == 0 {
		j = 0
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 1
	L = l0 + 44
	switch bz + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	bC = Fn8291(m, b+12, L, 1)
	a = m.M
	N = bC
i:
	O = 0
	bD = *(*int32)(unsafe.Add(a, _consts[3]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bD+88)))
	if aJ == O {
		aK = O
		goto A
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = bE
A:
	if aK != 0 {
		aL = O
		goto B
	}
	bF = Fn8292(m, bq, l0, b+12, N)
	a = m.M
	aL = bF
B:
	aM = b + 32
	bG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bG == 0 {
		goto C
	}
	Fn519(m, aM)
	a = m.M
C:
	x = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if x == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto d
	}
	Fn2323(m, x)
	a = m.M
d:
	aP = b + 116
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ == 0 {
		goto D
	}
	Fn2582(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
D:
	*(*int64)(unsafe.Add(a, uint32(b+120))) = 0
	aR = b + 112
	bH = *(*int32)(unsafe.Add(a, uint32(aR)))
	Fn2582(m, bH)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = P
	aS = b + 132
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = P
	if aT == P {
		goto E
	}
	Q = aT
F:
	aU = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	Fn2582(m, Q)
	a = m.M
	if aU != 0 {
		Q = aU
		goto F
	}
E:
	aV = b + 136
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX
	if aW == aX {
		goto G
	}
	R = aW
H:
	aY = *(*int32)(unsafe.Add(a, uint32(R+20)))
	Fn2582(m, R)
	a = m.M
	if aY != 0 {
		R = aY
		goto H
	}
G:
	j = aL
a:
	m.G0 = b + 144
	return j
q:
	k = l3 + -1
	if l2 == 0 {
		y = k
		goto g
	}
	if uint32(k) < 3 {
		l = l2
		z = k
		goto r
	}
	y = k
	goto g
s:
	U = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if U != 0 {
		goto I
	}
	D = 0
J:
	ba = *(*int32)(unsafe.Add(a, uint32(l+8)))
	d = Fn509(m, ba)
	a = m.M
	if d == 0 {
		goto K
	}
	if d != 0 {
		goto L
	}
	Fn4503(m, 16937622, 714)
	a = m.M
j:
	ap = -1
M:
	s = ap
k:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto l
	}
	Fn2323(m, d)
	a = m.M
l:
	if s != -1 {
		f = D
		g = s
		goto b
	}
K:
	as = 0
	bi = *(*int32)(unsafe.Add(a, _consts[3]))
	at = *(*int32)(unsafe.Add(a, uint32(bi+88)))
	if at == as {
		au = as
		goto N
	}
	bj = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bj
N:
	if au == 0 {
		goto O
	}
	j = 0
	goto a
I:
	c = Fn509(m, U)
	a = m.M
	if c == 0 {
		goto P
	}
	if c != 0 {
		goto Q
	}
	Fn4503(m, 16937622, 714)
	a = m.M
m:
	ac = -1
R:
	p = ac
n:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	Fn2323(m, c)
	a = m.M
o:
	if p != -1 {
		C = p
		goto p
	}
P:
	af = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if ag == af {
		ah = af
		goto S
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = a9
S:
	if ah == 0 {
		goto T
	}
	j = 0
	goto a
p:
	if z == 1 {
		f = C
		g = T
		goto b
	}
	D = C
	goto J
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if a2&1 == 0 {
		a3 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, a3, 16928100)
		a = m.M
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(n)) {
		a4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
		p = a4 * (1 - n&3)
		goto n
	}
	V = 3
	W = int32(uint32(n) >> (uint(V) % 32))
	X = n & V
	Y = W<<2 + c
	a5 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	A = a5
	B = Y + 4
	Z = W + -1
U:
	if 3 < uint32(A) {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	o = a6 | A<<30
	aa = Z + -1
	if 0 < aa {
		A = o
		B = B + -4
		Z = aa
		goto U
	}
	if o < 0 {
		goto V
	}
	p = o * (1 - X)
	goto n
e:
	a7 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, a7, 16800745)
	a = m.M
	goto m
V:
	if uint32(X) < 2 {
		goto e
	}
	ab = -2147483648
	if o == ab {
		ac = ab
		goto R
	}
	goto e
T:
	C = -1
	goto p
L:
	bb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&1 == 0 {
		bd = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bd, 16928100)
		a = m.M
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(q)) {
		be = *(*int32)(unsafe.Add(a, uint32(d+12)))
		s = be * (1 - q&3)
		goto k
	}
	ai = 3
	aj = int32(uint32(q) >> (uint(ai) % 32))
	ak = q & ai
	al = aj<<2 + d
	bf = *(*int32)(unsafe.Add(a, uint32(al+8)))
	E = bf
	F = al + 4
	am = aj + -1
W:
	if 3 < uint32(E) {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	r = bg | E<<30
	an = am + -1
	if 0 < an {
		E = r
		F = F + -4
		am = an
		goto W
	}
	if r < 0 {
		goto X
	}
	s = r * (1 - ak)
	goto k
f:
	bh = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, bh, 16800745)
	a = m.M
	goto j
X:
	if uint32(ak) < 2 {
		goto f
	}
	ao = -2147483648
	if r == ao {
		ap = ao
		goto M
	}
	goto f
O:
	f = D
	g = -1
	goto b
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if av != 0 {
		ax = av
		goto v
	}
	aw = 16899772
	goto u
x:
	aA = b + 32
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int64)(unsafe.Add(a, uint32(b+104))) = -1
	u = Fn8271(m, i, e+12, e+8, e+4, aA)
	a = m.M
	if u == aB {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD == 0 {
		goto Y
	}
	if aC == 0 {
		bt = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bt, 16798079)
		a = m.M
		goto c
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = aD
	*(*int64)(unsafe.Add(a, uint32(b+92))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = H
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	bv = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b+100))) = int32(uint32(bv)>>7) & 1
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g < v {
		goto aa
	}
	aE = v
ab:
	if g < 0 {
		goto ac
	}
	I = aE
ad:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = u + H*I
	if f < v {
		goto ae
	}
	aF = v
af:
	if f < 0 {
		goto ag
	}
	J = aF
ah:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = u + H*J
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = I
	*(*int32)(unsafe.Add(a, uint32(b+76))) = J
	*(*int32)(unsafe.Add(a, uint32(b+28))) = i
	K = i
	goto h
Y:
	if aC < 1 {
		goto Z
	}
	bu = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bu, 16798130)
	a = m.M
	goto c
aa:
	aE = g
	goto ab
ac:
	I = 0
	goto ad
ae:
	aF = f
	goto af
ag:
	J = 0
	goto ah
z:
	bB = Fn8290(m, b+12, L, 1)
	a = m.M
	N = bB
	goto i
y:
	bA = Fn8289(m, b+12, L, 1)
	a = m.M
	N = bA
	goto i
}
func Fn8308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, G, n, H, I, J, K, L, o, N, O, p, q, P, Q int32
	var r, R, d, s, b, S, e, t, c, k, T, U, u, V, v, W int32
	var X, w, Y, Z, x, aa, ab, ac, y, ad, h, i, ae, af, z, ag int32
	var A, ah, ai, B, aj, ak, C, al, am, an, D, ao, j, E, F, f int32
	g = 0
	switch l0 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	case 15:
		goto B
	case 16:
		goto C
	case 17:
		goto D
	default:
		f = g
	}
c:
	return f
D:
	if 30 < uint32(l1) {
		goto E
	}
	if int32(1)<<(uint(l1)%32)&1879063552 != 0 {
		goto d
	}
E:
	if uint32(l1+-8232) < 2 {
		goto d
	}
	if l1 == 133 {
		goto d
	}
	F = 0
F:
	f = base.B2i32(F == 0)
	goto c
C:
	if 30 < uint32(l1) {
		goto G
	}
	if int32(1)<<(uint(l1)%32)&1879063552 != 0 {
		goto e
	}
G:
	if uint32(l1+-8232) < 2 {
		goto e
	}
	if l1 == 133 {
		goto e
	}
	E = 0
H:
	return E
B:
	i = 0
	if 1114111 < uint32(l1) {
		z = i
		goto I
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[134]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<8|l1&127<<1)+uint32(_consts[135]))))
	z = af
I:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(z<<4)+uint32(_consts[153]))))
	if ag&1 != 0 {
		j = i
		goto f
	}
	if 1114111 < uint32(l1) {
		goto J
	}
	A = 1
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[134]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<8|l1&127<<(uint(A)%32))+uint32(_consts[135]))))
	if 65525 < uint32((ai+-16)&65535) {
		B = A
		goto K
	}
J:
	B = 0
K:
	if B != 0 {
		j = i
		goto f
	}
	if 1114111 < uint32(l1) {
		C = 0
		goto L
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[134]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<8|l1&127<<1)+uint32(_consts[135]))))
	C = ak
L:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(C<<4)+uint32(_consts[153]))))
	if int32(uint32(al)>>2)&1 != 0 {
		j = i
		goto f
	}
	if 1114111 < uint32(l1) {
		D = 0
		goto M
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[134]))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(am<<8|l1&127<<1)+uint32(_consts[135]))))
	D = an
M:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[153]))))
	j = base.B2i32(int32(uint32(ao)>>11)&1 == 0)
f:
	return base.B2i32(l1 != 95) & j
A:
	k = 1
	if 1114111 < uint32(l1) {
		u = 0
		goto N
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[134]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<8|l1&127<<1)+uint32(_consts[135]))))
	u = U
N:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(u<<4)+uint32(_consts[153]))))
	if V&1 != 0 {
		h = k
		goto g
	}
	if 1114111 < uint32(l1) {
		goto O
	}
	v = 1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[134]))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W<<8|l1&127<<(uint(v)%32))+uint32(_consts[135]))))
	if 65525 < uint32((X+-16)&65535) {
		w = v
		goto P
	}
O:
	w = 0
P:
	if w != 0 {
		h = k
		goto g
	}
	if 1114111 < uint32(l1) {
		x = 0
		goto Q
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[134]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<8|l1&127<<1)+uint32(_consts[135]))))
	x = Z
Q:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(x<<4)+uint32(_consts[153]))))
	if int32(uint32(aa)>>2)&1 != 0 {
		h = k
		goto g
	}
	if 1114111 < uint32(l1) {
		y = 0
		goto R
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[134]))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<8|l1&127<<1)+uint32(_consts[135]))))
	y = ac
R:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(y<<4)+uint32(_consts[153]))))
	h = base.B2i32(int32(uint32(ad)>>11)&1 != 0)
g:
	return base.B2i32(l1 == 95) | h
z:
	if 127 < uint32(l1) {
		goto S
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[154]))))
	return base.B2i32(S == 0)
y:
	if 127 < uint32(l1) {
		goto T
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[154]))))
	return R
x:
	if 1114111 < uint32(l1) {
		goto U
	}
	q = 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[134]))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<8|l1&127<<(uint(q)%32))+uint32(_consts[135]))))
	if 65525 < uint32((Q+-16)&65535) {
		r = q
		goto V
	}
U:
	r = 0
V:
	return base.B2i32(r == 0)
w:
	if 1114111 < uint32(l1) {
		goto W
	}
	o = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>6)&67108862)+uint32(_consts[134]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<8|l1&127<<(uint(o)%32))+uint32(_consts[135]))))
	if 65525 < uint32((O+-16)&65535) {
		p = o
		goto X
	}
W:
	p = 0
X:
	return p
v:
	if 255 < uint32(l1) {
		goto Y
	}
	if base.B2i32(uint32(l1+-48) < 10)|base.B2i32(uint32(l1|32+-97) < 26) != 0 {
		f = g
		goto c
	}
Y:
	return base.B2i32(l1 != 95)
u:
	if 255 < uint32(l1) {
		goto j
	}
	if base.B2i32(uint32(l1+-48) < 10)|base.B2i32(uint32(l1|32+-97) < 26) == 0 {
		goto j
	}
	return 1
t:
	return base.B2i32(l1 != 10)
s:
	return base.B2i32(l1 == 10)
r:
	if uint32(l1) <= 122 {
		goto Z
	}
	return 1
q:
	if 122 < uint32(l1) {
		f = g
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[14]))))
	return base.B2i32(l1 == 95) | base.B2i32(K&7 != 0)
p:
	if uint32(l1) <= 32 {
		goto aa
	}
	return 1
o:
	if 32 < uint32(l1) {
		f = g
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[14])))
	return int32(uint32(I)>>3) & 1
n:
	if uint32(l1) <= 57 {
		goto ab
	}
	return 1
m:
	if 57 < uint32(l1) {
		f = g
		goto c
	}
	l = 2
	G = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(l)%32))+uint32(_consts[14])))
	return int32(uint32(G)>>(uint(l)%32)) & 1
ab:
	n = 2
	H = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(n)%32))+uint32(_consts[14])))
	return int32(uint32(H^-1)>>(uint(n)%32)) & 1
aa:
	J = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[14])))
	return int32(uint32(J^-1)>>3) & 1
Z:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[14]))))
	return base.B2i32(l1 != 95) & base.B2i32(L&7 == 0)
j:
	return base.B2i32(l1 == 95)
T:
	d = 1
	if 5759 < l1 {
		goto ac
	}
	s = l1 + -9
	if 23 < uint32(s) {
		goto k
	}
	if int32(1)<<(uint(s)%32)&16252959 == 0 {
		goto k
	}
	b = d
a:
	return b
h:
	b = 0
	goto a
k:
	if l1 == 133 {
		b = d
		goto a
	}
	if l1 == 160 {
		b = d
		goto a
	}
	goto h
ac:
	switch l1 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		b = d
		goto a
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto h
	default:
	}
	if l1 == 5760 {
		b = d
		goto a
	}
	if l1 == 12288 {
		b = d
		goto a
	}
	goto h
S:
	e = 1
	if 5759 < l1 {
		goto ad
	}
	t = l1 + -9
	if 23 < uint32(t) {
		goto l
	}
	if int32(1)<<(uint(t)%32)&16252959 == 0 {
		goto l
	}
	c = e
b:
	return base.B2i32(c == 0)
i:
	c = 0
	goto b
l:
	if l1 == 133 {
		c = e
		goto b
	}
	if l1 == 160 {
		c = e
		goto b
	}
	goto i
ad:
	switch l1 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		c = e
		goto b
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto i
	default:
	}
	if l1 == 5760 {
		c = e
		goto b
	}
	if l1 == 12288 {
		c = e
		goto b
	}
	goto i
e:
	E = 1
	goto H
d:
	F = 1
	goto F
}
func Fn8332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, a4, u, F, l, aa, ab, ac, j, a5, n, ad, v, w, a6 int32
	var a7, ae, h, af, ag, ah, ai, aj, G, ak, a8, al, a9, c, am, ba int32
	var bb, bc, an, o, ao, ap, aq, ar, H, bd, be, e, I, J, bf, as int32
	var bg, at, bh, au, av, aw, bi, p, x, K, bj, ax, bk, y, L, ay int32
	var az, aA, q, N, aB, aC, bl, O, P, Q, R, bm, aD, i, aE, S int32
	var aF, bn, r, bo, bp, bq, aG, T, br, bs, bt, z, bu, aH, bv, bw int32
	var U, V, bx, f, aI, aJ, aK, by, aL, aM, aN, A, B, aO, s, k int32
	var bz, bA, bB, aP, bC, bD, C, bE, d, W, aQ, aR, aS, aT, t, aU int32
	var X, bF, bG, bH, D, bI, aV, bJ, aW, bK, E, Y, aX, aY, Z, aZ int32
	var a0, a1, a2, g int32
	a3 = m.G0
	b = a3 - 32
	m.G0 = b
	if l3 == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	F = a4
h:
	l = 0
	aa = Fn4625(m, l1, l2, l, l3, 19917396, l, 1, l, l, b+12)
	a = m.M
	if aa == l {
		g = l
		goto a
	}
	ab = aa
	ac = F
r:
	j = 0
	if l2 == j-ac {
		n = 19619644
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	n = a5
s:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	if w == ad {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15]))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16]))) = a7 + -1
	Fn2386(m, w)
	a = m.M
	h = w
u:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+3836)))
	ai = ah + 4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	G = h + -8
	*(*int32)(unsafe.Add(a, uint32(aj))) = G
	ak = h + -4
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj | a8&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = af
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = af
	al = ag + 3824
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = G
	c = h
v:
	if c == 0 {
		g = j
		goto a
	}
	am = l0 + 20
	ba = *(*int32)(unsafe.Add(a, uint32(am)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+16)))
	if bb != 0 {
		goto i
	}
	g = c
a:
	m.G0 = b + 32
	return g
q:
	u = 0
	if l1 == u {
		F = u
		goto h
	}
	if uint32(l2) < 2 {
		ab = l1
		ac = u
		goto r
	}
	F = u
	goto h
t:
	ae = Fn4588(m, 19611248)
	a = m.M
	if ae != 0 {
		h = ae
		goto u
	}
	Fn1928(m, 19614452)
	a = m.M
	c = 0
	goto v
i:
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 16
	o = *(*int32)(unsafe.Add(a, uint32(bc+an)))
	ao = b + 20
	ap = b + 28
	aq = b + 24
	ar = b + an
	H = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if H == 19614240 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H+84)))
	if bd&536870912 != 0 {
		goto e
	}
	be = Fn2866(m, H, 19614240)
	a = m.M
	if be != 0 {
		goto e
	}
	aE = 0
w:
	if aE != 0 {
		goto x
	}
	g = c
	goto a
j:
	Fn2323(m, c)
	a = m.M
	g = j
	goto a
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		g = j
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		g = j
		goto a
	}
	goto j
x:
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aF {
		r = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = bn
z:
	if r != 0 {
		goto A
	}
	V = 0
B:
	if -1 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
D:
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aR
	if aR != 0 {
		goto k
	}
	Fn2323(m, W)
	a = m.M
k:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		g = j
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT == 0 {
		goto j
	}
	g = j
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(ao)))
	I = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if I == 0 {
		goto E
	}
	J = 0
	if e < J {
		i = J
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bf <= e {
		i = J
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(o+24)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(as+5))))
	at = I + 4
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	au = 2
	av = int32(*(*uint8)(unsafe.Add(a, uint32(at+bh<<(uint(au)%32)+e))))
	aw = *(*int32)(unsafe.Add(a, uint32(int32(int64(as)+int64(int32(1)<<(uint(bg)%32)))+av<<3+20)))
	bi = *(*int32)(unsafe.Add(a, uint32(at+av<<(uint(au)%32))))
	O = aw + 12
	P = e
	Q = bi
	R = aw
l:
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = P + 1
	if ap == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = R
F:
	if aq == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = Q
G:
	aD = 1
	if ar == 0 {
		i = aD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm
	i = aD
b:
	aE = i
	goto w
E:
	p = 0
	if e < p {
		i = p
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(o+24)))
	K = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if K <= e {
		i = p
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	ax = int32(int64(x)+int64(int32(1)<<(uint(bj)%32))) + 20
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(x+6))))
	if bk == 0 {
		goto H
	}
	y = ax + e<<3
	L = e
I:
	ay = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if ay != 0 {
		goto J
	}
	az = L + 1
	if K != az {
		y = y + 8
		L = az
		goto I
	}
	i = p
	goto b
H:
	q = ax + e*12
	N = e
K:
	aB = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if aB != 0 {
		goto L
	}
	aC = N + 1
	if K != aC {
		q = q + 12
		N = aC
		goto K
	}
	i = p
	goto b
J:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	O = aA + 12
	P = L
	Q = ay
	R = aA
	goto l
L:
	bl = *(*int32)(unsafe.Add(a, uint32(q+4)))
	O = q
	P = N
	Q = aB
	R = bl
	goto l
M:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if bF&32 != 0 {
		goto N
	}
	if X == 19614240 {
		goto O
	}
	bG = Fn2866(m, X, 19614240)
	a = m.M
	if bG == 0 {
		goto P
	}
O:
	bH = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bH, 16789825)
	a = m.M
	E = -1
f:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aY
	if aY != 0 {
		goto m
	}
	Fn2323(m, Y)
	a = m.M
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a0
	if a0 != 0 {
		goto n
	}
	Fn2323(m, Z)
	a = m.M
n:
	if -1 < E {
		goto i
	}
	goto y
C:
	bx = m.G0
	f = bx - 64
	m.G0 = f
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aI == 19619644 {
		goto Q
	}
	aJ = l0 + V<<3
	aK = aJ + 40
	by = *(*int32)(unsafe.Add(a, uint32(aK)))
	if -1 < by {
		goto R
	}
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		d = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aL + 1
	d = n
c:
	m.G0 = f + 64
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d != 0 {
		goto M
	}
	goto D
A:
	bo = Fn575(m, r)
	a = m.M
	if bo == 0 {
		goto S
	}
	bp = Fn507(m, r, 0)
	a = m.M
	z = bp
T:
	if z < 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if z < bu {
		U = z
		goto o
	}
d:
	aH = -1
	bv = Fn4469(m)
	a = m.M
	if bv != 0 {
		U = aH
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4467(m, bw, 16849013)
	a = m.M
	U = aH
o:
	V = U
	goto B
S:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aG = *(*int32)(unsafe.Add(a, uint32(bq+16)))
	if aG == 0 {
		goto d
	}
	T = Fn1956(m, aG, r)
	a = m.M
	if T == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(T+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+87))))
	if bs&1 == 0 {
		goto d
	}
	bt = Fn1792(m, T)
	a = m.M
	z = bt
	goto T
R:
	aM = Fn8271(m, aI, f+60, f+56, f+52, f+8)
	a = m.M
	if aM == 0 {
		d = 0
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aJ+44)))
	A = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if aN < A {
		goto U
	}
	B = A
V:
	aO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aO < A {
		goto W
	}
	s = A
X:
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if bz == 0 {
		goto Y
	}
	if s != 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bA != 19575216 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if B != bB {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		C = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aP + 1
	C = k
p:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bE == 0 {
		d = C
		goto c
	}
	Fn519(m, f+8)
	a = m.M
	d = C
	goto c
U:
	B = aN
	goto V
W:
	s = aO
	goto X
g:
	bD = Fn770(m, aM+s, B-s)
	a = m.M
	C = bD
	goto p
Y:
	bC = Fn3456(m, k, s, B)
	a = m.M
	d = bC
	goto c
N:
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	bI = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if bI != 19614452 {
		goto Z
	}
	if 1073741823 < D {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV + 1
ab:
	bJ = Fn1961(m, c, t, aU, d)
	a = m.M
	E = bJ
	goto f
P:
	Fn4503(m, 16937485, 2852)
	a = m.M
	E = -1
	goto f
Z:
	if 1073741823 < D {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
ac:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aW + 1
ad:
	bK = Fn1962(m, c, t, aU, d)
	a = m.M
	E = bK
	goto f
}
func Fn8351(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, q, r, s, f, t, u, v, g, w, x, y, h, z, A int32
	var B, i, C, D, E, j, F, G, S, o, H, T, p, I, k, l int32
	var J, K, L, N, U, n, V, O, P, Q, d, c, W, R int32
	_, _, _, _, _ = S, T, U, V, W
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
a:
	s = b + 4
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	v = b + 8
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	y = b + 12
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto d
	}
	Fn2323(m, h)
	a = m.M
d:
	B = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto e
	}
	Fn2323(m, i)
	a = m.M
e:
	E = b + 20
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto f
	}
	Fn2323(m, j)
	a = m.M
f:
	S = 920
	o = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if o != 0 {
		goto i
	}
	H = 1
j:
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(H)
	if o == 0 {
		goto k
	}
	T = Fn5057(m, 19666088, -1, 0)
	a = m.M
k:
	p = b + 24
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if I == p {
		goto l
	}
	k = I
m:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	J = 4
	K = k + J
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(l+J))) = L
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	N = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if l != p {
		k = l
		goto m
	}
l:
	U = 920
	n = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	V = base.B2i32(n == 1)
	if n == 1 {
		goto n
	}
	O = n
o:
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(O)
	if n == 1 {
		goto g
	}
	P = 19666088
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if Q&1 == 0 {
		goto h
	}
	d = Q
p:
	if d&2 == 0 {
		goto q
	}
	Fn5157(m, P, 1905, P)
	a = m.M
g:
	return 0
i:
	H = o
	goto j
n:
	O = 0
	goto o
h:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	goto h
q:
	c = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	W = base.B2i32(c == d&255)
	if c == d&255 {
		goto s
	}
	R = c
t:
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(R)
	if c == d&255 {
		goto g
	}
	if c&1 != 0 {
		d = c
		goto p
	}
	goto r
s:
	R = 0
	goto t
}
func Fn8643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, b, I, av, aw, j, f, ax, ay, p, q, az, aA, J, K, w int32
	var k, L, N, O, P, Q, x, R, aB, S, aC, g, y, T, U, V int32
	var l, W, aD, z, X, Y, Z, aE, A, aa, ab, B, ac, aF, ad, C int32
	var ae, aG, af, D, aH, c, r, aI, aJ, aK, s, E, h, n, ag, ah int32
	var F, o, G, ai, aj, i, ak, al, am, an, ao, e, aL, aM, aN, ap int32
	var aq, aO, ar, as, at, H, aP, d, t, aQ, aR, aS, u, v int32
	var aT int64
	au = m.G0
	b = au - 32
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if I == 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if av != 0 {
		goto n
	}
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	f = j + 1
	if f != 0 {
		goto o
	}
	g = 19731580
b:
	if g != 0 {
		goto p
	}
	v = 0
c:
	m.G0 = b + 32
	return v
n:
	E = 0
	h = Fn3310(m, 16811858)
	a = m.M
	if h == E {
		e = E
		goto a
	}
	n = Fn3310(m, 16870461)
	a = m.M
	if n != 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		e = E
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	F = 0
	if ah == F {
		ao = F
		goto g
	}
	e = F
a:
	if e != 0 {
		goto r
	}
	v = 0
	goto c
p:
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
s:
	U = g + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = y
	if j < 1 {
		goto h
	}
	if j == 1 {
		ac = 0
		goto t
	}
	V = l0 + 12
	l = 16
	W = 0
u:
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	z = *(*int32)(unsafe.Add(a, uint32(aD+l)))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
v:
	Y = g + l
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(Y+Z))) = z
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	A = *(*int32)(unsafe.Add(a, uint32(aE+l+Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aa {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aa + 1
w:
	ab = 8
	*(*int32)(unsafe.Add(a, uint32(Y+ab))) = A
	B = W + 2
	if j&2147483646 != B {
		l = l + ab
		W = B
		goto u
	}
	if j&1 == 0 {
		goto h
	}
	ac = B
t:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ad = ac << 2
	C = *(*int32)(unsafe.Add(a, uint32(aF+ad+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ae + 1
x:
	*(*int32)(unsafe.Add(a, uint32(U+ad+4))) = C
h:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	af = 16964219
	D = 0
	aH = m.G0
	c = aH - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	r = Fn5126(m, af, D)
	a = m.M
	if r < D {
		s = D
		goto d
	}
	if r != 0 {
		goto y
	}
	s = 19619644
d:
	m.G0 = c + 16
	v = s
	goto c
o:
	if !(-1 < f) {
		Fn4503(m, 16937735, 40)
		a = m.M
		g = 0
		goto b
	}
	if 20 < uint32(f) {
		goto z
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	p = ay + f<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	if q == ax {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30]))) = aA + -1
	Fn2386(m, q)
	a = m.M
	w = q
A:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = -1
	k = w
B:
	L = f << 2
	if L == 0 {
		goto C
	}
	base.MemoryFill(m, k+16, int32(0), L)
C:
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	x = k + -8
	*(*int32)(unsafe.Add(a, uint32(Q))) = x
	R = k + -4
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | aB&3
	S = N + 3824
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = x
	g = k
	goto b
j:
	g = 0
	goto b
D:
	K = Fn4493(m)
	a = m.M
	if K != 0 {
		k = K
		goto B
	}
	goto j
i:
	J = Fn4590(m, 19637168, f)
	a = m.M
	if J != 0 {
		w = J
		goto A
	}
	goto j
z:
	if 536870907 < uint32(f) {
		goto D
	}
	goto i
y:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aI
	if r == 1 {
		aJ = Fn5127(m, c+8, c+4)
		a = m.M
		s = aJ
		goto d
	}
	aK = Fn5128(m, c+8, c+4, 0, r)
	a = m.M
	s = aK
	goto d
r:
	aT = *(*int64)(unsafe.Add(a, uint32(l0+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	aL = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	aN = Fn890(m, aM, e, b+24, 2, aL)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto k
	}
	Fn2323(m, e)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	ar = 16963349
	as = 16
	at = b + as
	H = 0
	aP = m.G0
	d = aP - as
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	t = Fn5126(m, ar, H)
	a = m.M
	if t < H {
		u = H
		goto e
	}
	if t != 0 {
		goto E
	}
	u = 19619644
e:
	m.G0 = d + 16
	v = u
	goto c
g:
	Fn2323(m, h)
	a = m.M
	e = ao
	goto a
q:
	o = Fn4799(m, h)
	a = m.M
	if o != 0 {
		goto F
	}
	i = 0
f:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto l
	}
	Fn2323(m, n)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		e = i
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		e = i
		goto a
	}
	ao = i
	goto g
F:
	G = Fn2349(m, o, n)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		i = G
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		i = G
		goto f
	}
	Fn2323(m, o)
	a = m.M
	i = G
	goto f
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aQ
	if t == 1 {
		aR = Fn5127(m, d+8, d+4)
		a = m.M
		u = aR
		goto e
	}
	aS = Fn5128(m, d+8, d+4, 0, t)
	a = m.M
	u = aS
	goto e
}
func Fn8776(m *base.Module, l0 int32, l1 int32) {
	h := m.M
	var i, j, k, l, n, o, a, b, c, d, e, f, g int64
	i = *(*int64)(unsafe.Add(h, uint32(l0+8)))
	j = *(*int64)(unsafe.Add(h, uint32(l0+16)))
	k = *(*int64)(unsafe.Add(h, uint32(l0+24)))
	l = *(*int64)(unsafe.Add(h, uint32(l0+32)))
	n = *(*int64)(unsafe.Add(h, uint32(l0+40)))
	o = *(*int64)(unsafe.Add(h, uint32(l0)))
	a = 56
	b = 65280
	c = 40
	d = 16711680
	e = 24
	f = 4278190080
	g = 8
	*(*int64)(unsafe.Add(h, uint32(l1))) = o<<(uint(a)%64) | o&b<<(uint(c)%64) | (o&d<<(uint(e)%64) | o&f<<(uint(g)%64)) | (int64(uint64(o)>>(uint(g)%64))&f | int64(uint64(o)>>(uint(e)%64))&d | (int64(uint64(o)>>(uint(c)%64))&b | int64(uint64(o)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+40)) = n<<(uint(a)%64) | n&b<<(uint(c)%64) | (n&d<<(uint(e)%64) | n&f<<(uint(g)%64)) | (int64(uint64(n)>>(uint(g)%64))&f | int64(uint64(n)>>(uint(e)%64))&d | (int64(uint64(n)>>(uint(c)%64))&b | int64(uint64(n)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+32)) = l<<(uint(a)%64) | l&b<<(uint(c)%64) | (l&d<<(uint(e)%64) | l&f<<(uint(g)%64)) | (int64(uint64(l)>>(uint(g)%64))&f | int64(uint64(l)>>(uint(e)%64))&d | (int64(uint64(l)>>(uint(c)%64))&b | int64(uint64(l)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+24)) = k<<(uint(a)%64) | k&b<<(uint(c)%64) | (k&d<<(uint(e)%64) | k&f<<(uint(g)%64)) | (int64(uint64(k)>>(uint(g)%64))&f | int64(uint64(k)>>(uint(e)%64))&d | (int64(uint64(k)>>(uint(c)%64))&b | int64(uint64(k)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+16)) = j<<(uint(a)%64) | j&b<<(uint(c)%64) | (j&d<<(uint(e)%64) | j&f<<(uint(g)%64)) | (int64(uint64(j)>>(uint(g)%64))&f | int64(uint64(j)>>(uint(e)%64))&d | (int64(uint64(j)>>(uint(c)%64))&b | int64(uint64(j)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+8)) = i<<(uint(a)%64) | i&b<<(uint(c)%64) | (i&d<<(uint(e)%64) | i&f<<(uint(g)%64)) | (int64(uint64(i)>>(uint(g)%64))&f | int64(uint64(i)>>(uint(e)%64))&d | (int64(uint64(i)>>(uint(c)%64))&b | int64(uint64(i)>>(uint(a)%64))))
	return
}
func Fn8781(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, g, u, v, d, k, w, x, y, H, z, h, A, B int32
	var i, C, D, l, e, f, c, n, o, p, q, r, s, t int32
	var j, I, J, K, L, E int64
	F = m.G0
	b = F - 160
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	base.MemoryFill(m, b+32, int32(0), int32(128))
	E = j & 63
	u = base.I32_wrap_i64(E)
	if E == 0 {
		v = 64
	} else {
		v = u
	}
	if j != 0 {
		d = v
	} else {
		d = u
	}
	if d == 0 {
	} else {
		k = d & 63
		if k != 0 {
			w = k
		} else {
			w = 64
		}
		if d != 0 {
			x = w
		} else {
			x = k
		}
		base.MemoryCopy(m, b+32, G+d-x, d)
	}
	y = b + 32
	H = 128
	*(*uint8)(unsafe.Add(a, uint32(y+d))) = uint8(H)
	if 55 < uint32(d) {
		z = 120
	} else {
		z = 56
	}
	h = base.I32_wrap_i64(j)
	A = 65280
	B = 16711680
	i = base.I32_wrap_i64(int64(uint64(j) >> 29))
	C = 24
	D = 8
	*(*int64)(unsafe.Add(a, uint32(y+z))) = base.I64_extend_i32_u(h<<27|int32(uint32(h)>>21)&255|int32(uint32(h)>>5)&A|h<<11&B)<<32 | base.I64_extend_i32_u(i<<(uint(C)%32)|int32(uint32(i)>>(uint(C)%32))|int32(uint32(i)>>(uint(D)%32))&A|i<<(uint(D)%32)&B)
	Fn8761(m, b+32, b)
	a = m.M
	if uint32(d) < 56 {
	} else {
		Fn8761(m, b+96, b)
		a = m.M
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = 16
	f = -16711936
	c = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = int32(uint32((l^base.I32_rotr(l, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(l, c)
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = int32(uint32((n^base.I32_rotr(n, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(n, c)
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = int32(uint32((o^base.I32_rotr(o, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(o, c)
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = int32(uint32((p^base.I32_rotr(p, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(p, c)
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = int32(uint32((q^base.I32_rotr(q, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(q, c)
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = int32(uint32((r^base.I32_rotr(r, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(r, c)
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = int32(uint32((s^base.I32_rotr(s, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(s, c)
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32((t^base.I32_rotr(t, e))&f)>>(uint(c)%32)) ^ base.I32_rotr(t, c)
	m.G0 = b + 160
	return
}
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, f, q, r, g, s, t, u, y, v, w, h, d, e, c int32
	var i, j, k, l, n, o, p int32
	x = m.G0
	b = x - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(b))) = -4942790177982912921
	f = l2 & 63
	q = int32(uint32(l2) >> 6)
	if q == 0 {
	} else {
		r = q
		g = l1
		for {
			Fn8761(m, g, b)
			a = m.M
			s = r + -1
			if s != 0 {
				r = s
				g = g + 64
				continue
			}
			break
			break
		}
	}
	t = 0
	base.MemoryFill(m, b+32, t, int32(128))
	if f == t {
	} else {
		base.MemoryCopy(m, b+32, l1+l2-f, f)
	}
	u = b + 32
	y = 128
	*(*uint8)(unsafe.Add(a, uint32(u+f))) = uint8(y)
	if 55 < uint32(f) {
		v = 120
	} else {
		v = 56
	}
	w = int32(uint32(l2) >> 5)
	*(*int64)(unsafe.Add(a, uint32(u+v))) = base.I64_extend_i32_u(int32(uint32(l2)>>21)&255|l2<<27|w&65280|l2<<11&16711680)<<32 | base.I64_extend_i32_u(w&117440512)
	Fn8761(m, b+32, b)
	a = m.M
	if uint32(f) < 56 {
	} else {
		Fn8761(m, b+96, b)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = 16
	e = -16711936
	c = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = int32(uint32((h^base.I32_rotr(h, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(h, c)
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = int32(uint32((i^base.I32_rotr(i, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(i, c)
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32((j^base.I32_rotr(j, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(j, c)
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((k^base.I32_rotr(k, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(k, c)
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((l^base.I32_rotr(l, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(l, c)
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((n^base.I32_rotr(n, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(n, c)
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((o^base.I32_rotr(o, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(o, c)
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((p^base.I32_rotr(p, d))&e)>>(uint(c)%32)) ^ base.I32_rotr(p, c)
	m.G0 = b + 160
	return
}
func Fn8827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var al, b, t, u, am, e, k, H, f, an, l, ao, ap, aq, v, I int32
	var w, J, ar, as, K, L, N, x, O, P, y, Q, n, R, at, g int32
	var o, S, h, au, p, av, aw, ax, z, T, A, U, ay, az, V, W int32
	var X, B, Y, Z, C, aa, q, ab, aA, i, r, ac, j, aB, s, aC int32
	var aD, aE, D, ad, E, ae, aF, aG, af int32
	var ag, ah, ai, F, c, aj, ak, G, d int64
	al = m.G0
	b = al - 64
	m.G0 = b
	if l2 == 0 {
		goto d
	}
	if 63 < uint32(l2) {
		goto e
	}
	t = 64 - l2
f:
	if t == 0 {
		goto g
	}
	base.MemoryFill(m, b+l2, int32(0), t)
g:
	if l2 == 0 {
		goto h
	}
	base.MemoryCopy(m, b, l3, l2)
h:
	u = 0
	ag = 64
	Fn8817(m, l0, l1, base.B2i32(l4 == u), u, ag, b)
	a = m.M
	am = m.G0
	e = am - 16
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	k = base.I32_wrap_i64(ag)
	if k == u {
		goto b
	}
	H = k & 3
	if uint32(k) < 4 {
		I = 0
		goto i
	}
	f = 0
j:
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(an+f))) = uint8(l)
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(ao+f+1))) = uint8(l)
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(ap+f+2))) = uint8(l)
	aq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*uint8)(unsafe.Add(a, uint32(aq+f+3))) = uint8(l)
	v = f + 4
	if k&-4 != v {
		f = v
		goto j
	}
	if H == 0 {
		goto b
	}
	I = v
i:
	w = I
	J = H
k:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+w))) = uint8(as)
	K = J + -1
	if K != 0 {
		w = w + 1
		J = K
		goto k
	}
b:
	if l4 == 0 {
		goto a
	}
	L = int32(uint32(l4) >> 6)
	N = l4 & 63
	x = 0
	O = base.B2i32(N == x) & base.B2i32(L != x)
	P = L - O
	if P == x {
		goto l
	}
	y = l5
	ah = 0
m:
	Q = 0
	ai = 64
	F = ah + ai
	Fn8817(m, l0, l1, Q, Q, F&4294967232+ai, y)
	a = m.M
	if base.I64_extend_i32_u(P)<<6 != F {
		y = y + 64
		ah = F
		goto m
	}
l:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	if O != 0 {
		goto n
	}
	n = N
o:
	if n == 0 {
		goto p
	}
	base.MemoryCopy(m, b, l5+l4-n, n)
p:
	R = 0
	aj = 64
	Fn8817(m, l0, l1, 1, R, base.I64_extend_i32_u(l4)+aj, b)
	a = m.M
	at = m.G0
	g = at - 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	o = base.I32_wrap_i64(aj)
	if o == R {
		goto a
	}
	S = o & 3
	if uint32(o) < 4 {
		T = 0
		goto q
	}
	h = 0
r:
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(au+h))) = uint8(p)
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(av+h+1))) = uint8(p)
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(aw+h+2))) = uint8(p)
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(ax+h+3))) = uint8(p)
	z = h + 4
	if o&-4 != z {
		h = z
		goto r
	}
	if S == 0 {
		goto a
	}
	T = z
q:
	A = T
	U = S
s:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+A))) = uint8(az)
	V = U + -1
	if V != 0 {
		A = A + 1
		U = V
		goto s
	}
a:
	m.G0 = b + 64
	return
d:
	W = int32(uint32(l4) >> 6)
	X = l4 & 63
	B = 0
	Y = base.B2i32(X == B) & base.B2i32(W != B)
	Z = W - Y
	if Z == B {
		goto t
	}
	C = l5
	ak = 0
u:
	aa = 0
	G = ak + 64
	Fn8817(m, l0, l1, aa, aa, G&4294967232, C)
	a = m.M
	if base.I64_extend_i32_u(Z)<<6 != G {
		C = C + 64
		ak = G
		goto u
	}
t:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	if Y != 0 {
		goto v
	}
	q = X
w:
	if q == 0 {
		goto x
	}
	base.MemoryCopy(m, b, l5+l4-q, q)
x:
	ab = 0
	Fn8817(m, l0, l1, 1, ab, base.I64_extend_i32_u(l4), b)
	a = m.M
	aA = m.G0
	i = aA - 16
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	r = base.I32_wrap_i64(int64(64))
	if r == ab {
		goto c
	}
	ac = r & 3
	if uint32(r) < 4 {
		ad = 0
		goto y
	}
	j = 0
z:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+j))) = uint8(s)
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aC+j+1))) = uint8(s)
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aD+j+2))) = uint8(s)
	aE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aE+j+3))) = uint8(s)
	D = j + 4
	if r&-4 != D {
		j = D
		goto z
	}
	if ac == 0 {
		goto c
	}
	ad = D
y:
	E = ad
	ae = ac
A:
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+E))) = uint8(aG)
	af = ae + -1
	if af != 0 {
		E = E + 1
		ae = af
		goto A
	}
c:
	goto a
e:
	t = 0
	goto f
n:
	n = 64
	goto o
v:
	q = 64
	goto w
}
func Fn8861(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var aT, b, J, aU, K, k, r, L, aV, N, o, p, O, P, s, Q int32
	var R, S, aW, T, i, aX, U, V, t, W, X, u, Y, Z, aa, aY int32
	var ab, j, aZ, ac, ad, v, ae, af, w, ag, ah, ai, aj, a0, ak, e int32
	var a1, x, a2, al, am, an, ao, a3, ap, f, a4, y, a5, aq, ar, as int32
	var a6, d, at, z, F, au, a7, l, a8, a9, av, G, ba, aw, bb, ax int32
	var n, A, ay, bc, az, q int32
	var aA, aB, aC, H, aD, B, g, aE, C, aF, aG, aH, aI, I, aJ, D int64
	var h, aK, E, aL, aM, aN, aO, c, aP, aQ, aR, bd, aS int64
	_, _, _ = a2, a5, ba
	aT = m.G0
	b = aT - 240
	m.G0 = b
	switch l0 & 255 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11, 13:
		goto a
	case 12:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 934
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938287
	a8 = *(*int32)(unsafe.Add(a, _consts[92]))
	a9 = m.G0
	av = 16
	G = a9 - av
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b
	ba = Fn9572(m, a8, 17033876, b)
	a = m.M
	m.G0 = G + av
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 240
	return
d:
	aw = 0
	bb = m.G0
	ax = 128
	n = bb - ax
	m.G0 = n
	Fn8741(m, l1, l3, int32(uint32(l4)>>6))
	a = m.M
	base.MemoryFill(m, n, aw, ax)
	A = l4 & 63
	if A == aw {
		goto p
	}
	base.MemoryCopy(m, n, l3+l4&-64, A)
p:
	ay = n + A
	bc = 128
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(bc)
	az = ay + 1
	aS = l2 + base.I64_extend_i32_u(l4)
	q = (55 - base.I32_wrap_i64(aS)) & 63
	if q == 0 {
		goto b
	}
	if q == 0 {
		goto b
	}
	base.MemoryFill(m, az, int32(0), q)
b:
	*(*int64)(unsafe.Add(a, uint32(az+q))) = aS << 3
	Fn8741(m, l1, n, int32(uint32(A+q+9)>>6))
	a = m.M
	m.G0 = n + 128
	goto a
o:
	at = b + 80
	z = 0
	F = 128
	base.MemoryFill(m, at, z, F)
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	au = b + 48
	a7 = m.G0
	l = a7 - F
	m.G0 = l
	base.MemoryFill(m, l, z, F)
	if l4 == z {
		goto q
	}
	base.MemoryCopy(m, l, l3+l4-l4, l4)
q:
	aQ = *(*int64)(unsafe.Add(a, uint32(au)))
	aR = aQ + base.I64_extend_i32_u(l4)
	bd = *(*int64)(unsafe.Add(a, uint32(au)+8))
	Fn8830(m, at, l1, 1, z, aR, int64(uint64(aQ&(aR^-1))>>63)+bd, l)
	a = m.M
	Fn8841(m, l, 128)
	a = m.M
	m.G0 = l + 128
	goto a
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	as = 0
	a6 = m.G0
	d = a6 - 64
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(d))) = c
	if l4 == as {
		goto r
	}
	base.MemoryCopy(m, d, l3+l4-l4, l4)
r:
	Fn8817(m, b+80, l1, 1, as, l2+base.I64_extend_i32_u(l4), d)
	a = m.M
	Fn8841(m, d, 64)
	a = m.M
	m.G0 = d + 64
	goto a
m:
	Fn8798(m, 11, l1, l3, l4)
	a = m.M
	goto a
l:
	Fn8798(m, 10, l1, l3, l4)
	a = m.M
	goto a
k:
	Fn8798(m, 8, l1, l3, l4)
	a = m.M
	goto a
j:
	Fn8798(m, 9, l1, l3, l4)
	a = m.M
	goto a
i:
	I = l2 + base.I64_extend_i32_u(l4)
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	aJ = int64(uint64(l2&(I^-1)) >> 63)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aJ
	an = b + 32
	ao = 0
	a3 = m.G0
	ap = 256
	f = a3 - ap
	m.G0 = f
	base.MemoryFill(m, f, ao, ap)
	D = *(*int64)(unsafe.Add(a, uint32(an)+8))
	h = *(*int64)(unsafe.Add(a, uint32(an)))
	if l4 == ao {
		goto s
	}
	base.MemoryCopy(m, f, l3, l4)
s:
	a4 = 128
	*(*uint8)(unsafe.Add(a, uint32(f+l4))) = uint8(a4)
	y = l4 + -112
	a5 = base.B2i32(uint32(y) < 4294967167)
	if uint32(y) < 4294967167 {
		goto t
	}
	aq = 112
u:
	aK = D << 3
	E = aK | int64(uint64(h)>>61)
	aL = 56
	aM = 65280
	aN = 16711680
	aO = 4278190080
	*(*int64)(unsafe.Add(a, uint32(f+aq))) = E<<(uint(aL)%64) | E&aM<<40 | (E&aN<<24 | E&aO<<8) | (int64(uint64(D)>>5)&aO | int64(uint64(D)>>21)&aN | (int64(uint64(D)>>37)&aM | int64(uint64(aK)>>(uint(aL)%64))))
	if uint32(y) < 4294967167 {
		goto v
	}
	ar = 120
w:
	*(*int64)(unsafe.Add(a, uint32(f+ar))) = h<<59 | h<<43&71776119061217280 | (h<<27&280375465082880 | h<<11&1095216660480) | (int64(uint64(h)>>5)&4278190080 | int64(uint64(h)>>21)&16711680 | (int64(uint64(h)>>37)&65280 | int64(uint64(h<<3)>>56)))
	Fn8770(m, f, l1)
	a = m.M
	if 4294967166 < uint32(y) {
		goto x
	}
	Fn8770(m, f+128, l1)
	a = m.M
x:
	m.G0 = f + 256
	goto a
h:
	H = l2 + base.I64_extend_i32_u(l4)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	aD = int64(uint64(l2&(H^-1)) >> 63)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	ai = b + 16
	aj = 0
	a0 = m.G0
	ak = 256
	e = a0 - ak
	m.G0 = e
	B = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	g = *(*int64)(unsafe.Add(a, uint32(ai)))
	base.MemoryFill(m, e, aj, ak)
	if l4 == aj {
		goto y
	}
	base.MemoryCopy(m, e, l3, l4)
y:
	a1 = 128
	*(*uint8)(unsafe.Add(a, uint32(e+l4))) = uint8(a1)
	x = l4 + -112
	a2 = base.B2i32(uint32(x) < 4294967167)
	if uint32(x) < 4294967167 {
		goto z
	}
	al = 112
A:
	aE = B << 3
	C = aE | int64(uint64(g)>>61)
	aF = 56
	aG = 65280
	aH = 16711680
	aI = 4278190080
	*(*int64)(unsafe.Add(a, uint32(e+al))) = C<<(uint(aF)%64) | C&aG<<40 | (C&aH<<24 | C&aI<<8) | (int64(uint64(B)>>5)&aI | int64(uint64(B)>>21)&aH | (int64(uint64(B)>>37)&aG | int64(uint64(aE)>>(uint(aF)%64))))
	if uint32(x) < 4294967167 {
		goto B
	}
	am = 120
C:
	*(*int64)(unsafe.Add(a, uint32(e+am))) = g<<59 | g<<43&71776119061217280 | (g<<27&280375465082880 | g<<11&1095216660480) | (int64(uint64(g)>>5)&4278190080 | int64(uint64(g)>>21)&16711680 | (int64(uint64(g)>>37)&65280 | int64(uint64(g<<3)>>56)))
	Fn8770(m, e, l1)
	a = m.M
	if 4294967166 < uint32(x) {
		goto D
	}
	Fn8770(m, e+128, l1)
	a = m.M
D:
	m.G0 = e + 256
	goto a
g:
	aC = l2 + base.I64_extend_i32_u(l4)
	aa = 0
	aY = m.G0
	ab = 128
	j = aY - ab
	m.G0 = j
	base.MemoryFill(m, j, aa, ab)
	if l4 == aa {
		goto E
	}
	base.MemoryCopy(m, j, l3, l4)
E:
	aZ = 128
	*(*uint8)(unsafe.Add(a, uint32(j+l4))) = uint8(aZ)
	ac = l4 + -56
	if uint32(ac) < 4294967231 {
		goto F
	}
	ad = 56
G:
	v = base.I32_wrap_i64(aC)
	ae = 65280
	af = 16711680
	w = base.I32_wrap_i64(int64(uint64(aC) >> 29))
	ag = 24
	ah = 8
	*(*int64)(unsafe.Add(a, uint32(j+ad))) = base.I64_extend_i32_u(v<<27|int32(uint32(v)>>21)&255|int32(uint32(v)>>5)&ae|v<<11&af)<<32 | base.I64_extend_i32_u(w<<(uint(ag)%32)|int32(uint32(w)>>(uint(ag)%32))|int32(uint32(w)>>(uint(ah)%32))&ae|w<<(uint(ah)%32)&af)
	Fn8761(m, j, l1)
	a = m.M
	if 4294967230 < uint32(ac) {
		goto H
	}
	Fn8761(m, j+64, l1)
	a = m.M
H:
	m.G0 = j + 128
	goto a
f:
	aB = l2 + base.I64_extend_i32_u(l4)
	S = 0
	aW = m.G0
	T = 128
	i = aW - T
	m.G0 = i
	base.MemoryFill(m, i, S, T)
	if l4 == S {
		goto I
	}
	base.MemoryCopy(m, i, l3, l4)
I:
	aX = 128
	*(*uint8)(unsafe.Add(a, uint32(i+l4))) = uint8(aX)
	U = l4 + -56
	if uint32(U) < 4294967231 {
		goto J
	}
	V = 56
K:
	t = base.I32_wrap_i64(aB)
	W = 65280
	X = 16711680
	u = base.I32_wrap_i64(int64(uint64(aB) >> 29))
	Y = 24
	Z = 8
	*(*int64)(unsafe.Add(a, uint32(i+V))) = base.I64_extend_i32_u(t<<27|int32(uint32(t)>>21)&255|int32(uint32(t)>>5)&W|t<<11&X)<<32 | base.I64_extend_i32_u(u<<(uint(Y)%32)|int32(uint32(u)>>(uint(Y)%32))|int32(uint32(u)>>(uint(Z)%32))&W|u<<(uint(Z)%32)&X)
	Fn8761(m, i, l1)
	a = m.M
	if 4294967230 < uint32(U) {
		goto L
	}
	Fn8761(m, i+64, l1)
	a = m.M
L:
	m.G0 = i + 128
	goto a
e:
	J = 0
	aU = m.G0
	K = 128
	k = aU - K
	m.G0 = k
	Fn8751(m, l1, l3, int32(uint32(l4)>>6))
	a = m.M
	base.MemoryFill(m, k, J, K)
	r = l4 & 63
	if r == J {
		goto M
	}
	base.MemoryCopy(m, k, l3+l4&-64, r)
M:
	L = k + r
	aV = 128
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aV)
	N = L + 1
	aA = l2 + base.I64_extend_i32_u(l4)
	o = base.I32_wrap_i64(aA)
	p = (55 - o) & 63
	if p == 0 {
		goto c
	}
	if p == 0 {
		goto c
	}
	base.MemoryFill(m, N, int32(0), p)
c:
	O = 65280
	P = 16711680
	s = base.I32_wrap_i64(int64(uint64(aA) >> 29))
	Q = 24
	R = 8
	*(*int64)(unsafe.Add(a, uint32(N+p))) = base.I64_extend_i32_u(o<<27|int32(uint32(o)>>21)&255|int32(uint32(o)>>5)&O|o<<11&P)<<32 | base.I64_extend_i32_u(s<<(uint(Q)%32)|int32(uint32(s)>>(uint(Q)%32))|int32(uint32(s)>>(uint(R)%32))&O|s<<(uint(R)%32)&P)
	Fn8751(m, l1, k, int32(uint32(r+p+9)>>6))
	a = m.M
	m.G0 = k + 128
	goto a
J:
	V = 120
	goto K
F:
	ad = 120
	goto G
z:
	al = 240
	goto A
B:
	am = 248
	goto C
t:
	aq = 240
	goto u
v:
	ar = 248
	goto w
}
func Fn8864(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, b, j, f, D, i, E, q, F, r, s, t, u, h, c, G int32
	var v, d, g, H, w, I, J, K, e, L, N, O, P, k, Q, x int32
	var R, y, l, S, T, n, z, U, o, V, W, X, A, p, Y int32
	var Z, B int64
	_, _, _ = S, V, Y
	C = m.G0
	b = C - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 14 <= uint32(f) {
		goto e
	}
	if f&14 == 4 {
		i = 128
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[156]))))
	i = D
f:
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 0
	s = 1
	if i != 0 {
		goto g
	}
	h = 0
c:
	c = Fn9578(m, h)
	a = m.M
	if c == 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if G&3 == 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), h)
a:
	if c == 0 {
		k = r
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[156]))))
	if v == 0 {
		goto h
	}
	base.MemoryCopy(m, c, E, v)
h:
	d = Fn8855(m, f)
	a = m.M
	if d == 0 {
		goto b
	}
	g = Fn8855(m, f)
	a = m.M
	if g != 0 {
		goto i
	}
	Fn9581(m, d)
	a = m.M
b:
	Fn9581(m, c)
	a = m.M
	k = r
d:
	m.G0 = b + 48
	return k
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1152
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938287
	W = *(*int32)(unsafe.Add(a, _consts[92]))
	X = m.G0
	A = 16
	p = X - A
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	Y = Fn9572(m, W, 17033876, b)
	a = m.M
	m.G0 = p + A
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1152
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16938287
	T = *(*int32)(unsafe.Add(a, _consts[92]))
	n = 16
	z = b + n
	U = m.G0
	o = U - n
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = z
	V = Fn9572(m, T, 17033876, z)
	a = m.M
	m.G0 = o + n
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 175
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16938287
	Q = *(*int32)(unsafe.Add(a, _consts[92]))
	x = b + 32
	R = m.G0
	y = 16
	l = R - y
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	S = Fn9572(m, Q, 17033876, x)
	a = m.M
	m.G0 = l + y
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = base.I64_extend_i32_u(i) * base.I64_extend_i32_u(s)
	t = base.I32_wrap_i64(B)
	if uint32(s|i) < 65536 {
		h = t
		goto c
	}
	if base.I32_wrap_i64(int64(uint64(B)>>32)) != 0 {
		goto l
	}
	u = t
m:
	h = u
	goto c
l:
	u = -1
	goto m
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	w = 4
	I = *(*int32)(unsafe.Add(a, uint32(j+w)))
	Fn8860(m, H, I, d)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	K = *(*int32)(unsafe.Add(a, uint32(q+w)))
	Fn8860(m, J, K, g)
	a = m.M
	e = Fn9578(m, 24)
	a = m.M
	if e != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = Z
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(e))) = F
		k = e
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 14 <= uint32(L) {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn9581(m, N)
	a = m.M
	Fn9581(m, d)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 14 <= uint32(O) {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn9581(m, P)
	a = m.M
	Fn9581(m, g)
	a = m.M
	goto b
	goto b
}
func Fn8969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, H, b, e, n, f, I, o, c, p, J, d, q, r, K, s int32
	var t, u, g, h, v, i, w, x, y, L, N, O, z, A, B, C int32
	var D, P, Q, E, j, R, S, k, F, T, U, l int32
	_ = R
	G = l2
	H = m.G0
	b = H - 48
	m.G0 = b
	switch l3 {
	default:
	case 1:
		e = 324
		goto a
	case 2:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4474
	e = 320
a:
	n = l0 + 332
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	if f == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	c = f
e:
	p = l0 + e
	J = 257
	*(*uint16)(unsafe.Add(a, uint32(l1+32))) = uint16(J)
	d = l0
f:
	q = *(*int32)(unsafe.Add(a, uint32(d+516)))
	if q != 0 {
		d = q
		goto f
	}
	r = d + 616
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 1
	t = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	u = d + 620
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	h = g + s
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	v = d + 624
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(h) <= uint32(i) {
		x = i
		goto g
	}
	w = i + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	x = w
g:
	y = *(*int32)(unsafe.Add(a, uint32(d+628)))
	if y == 0 {
		goto h
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+34))))
	N = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 6726
	*(*int32)(unsafe.Add(a, uint32(b+40))) = N
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 17031713
	*(*int32)(unsafe.Add(a, uint32(b+32))) = O
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 17038680
	if L != 0 {
		goto i
	}
	z = 17031053
j:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = z
	A = base.B2i32(10 < g) & base.B2i32(y == 1)
	if A != 0 {
		goto k
	}
	B = 17038680
l:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = B
	C = 16
	if A != 0 {
		goto m
	}
	D = g << 1
n:
	*(*int32)(unsafe.Add(a, uint32(b+C))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	P = *(*int32)(unsafe.Add(a, _consts[92]))
	Q = m.G0
	E = 16
	j = Q - E
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	R = Fn9572(m, P, 17038006, b)
	a = m.M
	m.G0 = j + E
h:
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = S
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	k = 0
	F = 12
	*(*int32)(unsafe.Add(a, uint32(l1+F))) = k
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+F))) = l1
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	T = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = T
	if l3 != 0 {
		l = k
		goto b
	}
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+632))) = uint8(U)
	l = k
b:
	m.G0 = b + 48
	return l
c:
	e = 328
	goto a
d:
	o = Fn8870(m, l0, 28, 6719)
	a = m.M
	if o != 0 {
		c = o
		goto e
	}
	l = 1
	goto b
i:
	z = 17031056
	goto j
k:
	B = 17031706
	goto l
m:
	D = C
	goto n
}
func Fn9081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, k, w, x, p, q, h, y, r, z, s, l, A, B, t, C int32
	var D, E, F, G, H, f, e, u, d, i, I, J, K, L, N, O int32
	var P, Q, j, n, v, b, c, o int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	g = 0
	k = l0 + 72
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k+w))))
	switch x {
	case 0, 1, 8:
		b = l1
		c = g
		goto a
	default:
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
	f = l1 + 1
b:
	e = 6
	u = l2 - f
	if 1 <= u {
		goto k
	}
	b = f
	c = e
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	o = c
d:
	return o
h:
	if 4 <= l2-l1 {
		goto l
	}
	return -2
g:
	if 3 <= l2-l1 {
		goto m
	}
	return -2
f:
	if 2 <= l2-l1 {
		goto n
	}
	return -2
j:
	b = l1 + 1
	c = 7
	goto a
i:
	s = 1
	l = l1 + s
	if s <= l2-l {
		goto o
	}
	return -1
e:
	p = -1
	q = 1
	h = l1 + q
	if l2-h < q {
		o = p
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if y != 93 {
		f = h
		goto b
	}
	r = l1 + 2
	if l2-r < 1 {
		o = p
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if z != 62 {
		f = h
		goto b
	}
	b = l1 + 3
	c = 40
	goto a
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k+A))))
	if B == 10 {
		goto p
	}
	t = l
q:
	b = t
	c = 7
	goto a
p:
	t = l1 + 2
	goto q
n:
	C = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != 0 {
		b = l1
		c = g
		goto a
	}
	f = l1 + 2
	goto b
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if F != 0 {
		b = l1
		c = g
		goto a
	}
	f = l1 + 3
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if H != 0 {
		b = l1
		c = g
		goto a
	}
	f = l1 + 4
	goto b
k:
	d = f
	i = u
r:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k+I))))
	switch J {
	case 0, 1, 4, 8, 9, 10:
		b = d
		c = e
		goto a
	default:
		j = 1
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	}
c:
	n = d + j
	v = l2 - n
	if 0 < v {
		d = n
		i = v
		goto r
	}
	b = n
	c = e
	goto a
u:
	if uint32(i) < 4 {
		b = d
		c = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if Q != 0 {
		b = d
		c = e
		goto a
	}
	j = 4
	goto c
t:
	if uint32(i) < 3 {
		b = d
		c = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if O != 0 {
		b = d
		c = e
		goto a
	}
	j = 3
	goto c
s:
	if i == 1 {
		b = d
		c = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if L != 0 {
		b = d
		c = e
		goto a
	}
	j = 2
	goto c
}
func Fn9139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, s, t, u, v, j, k, w, l, n, o, b, f, e, i int32
	var x, y, z, A, p, q, B, r, c, d int32
	g = l2 - l1
	if !(2 <= g) {
		return -1
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch h + -216 {
	case 0, 1, 2, 3:
		goto e
	case 4, 5, 6, 7:
		goto c
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto d
	case 39:
		goto i
	default:
	}
	if h == 0 {
		goto j
	}
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[157]))))
	j = 1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	w = *(*int32)(unsafe.Add(a, uint32(v<<5|int32(uint32(k)>>3)&28)+uint32(_consts[158])))
	if int32(uint32(w)>>(uint(k)%32))&j != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return d
k:
	b = n
	f = o
l:
	e = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch i + -216 {
	case 0, 1, 2, 3:
		goto g
	case 4, 5, 6, 7:
		c = b
		d = e
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto b
	case 39:
		goto m
	default:
	}
	if i != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+y))))
	switch z + -6 {
	case 0:
		goto n
	case 1:
		goto g
	default:
		c = b
		d = e
		goto a
	case 12:
		goto o
	case 16, 18, 19, 20, 21:
		goto h
	case 23:
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
e:
	if uint32(g) < 4 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
q:
	if g != 2 {
		goto r
	}
	return -2
f:
	l = 2
	n = l1 + l
	o = l2 - n
	if l <= o {
		goto k
	}
	return -1
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+t+72))))
	switch u + -6 {
	case 0:
		goto q
	case 1:
		goto e
	default:
		goto c
	case 3, 4, 15, 24:
		c = l1
		d = 22
		goto a
	case 16, 18:
		goto f
	case 23:
		goto d
	}
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if uint32(s) <= 253 {
		goto d
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
p:
	return -2
o:
	c = b + 2
	d = 28
	goto a
g:
	if 4 <= uint32(f) {
		c = b
		d = e
		goto a
	}
	return -2
n:
	if f != 2 {
		c = b
		d = e
		goto a
	}
	return -2
s:
	return -1
h:
	r = f + -2
	if 1 < r {
		b = b + 2
		f = r
		goto l
	}
	goto s
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[159]))))
	p = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	B = *(*int32)(unsafe.Add(a, uint32(A<<5|int32(uint32(q)>>3)&28)+uint32(_consts[158])))
	if int32(uint32(B)>>(uint(q)%32))&p == 0 {
		c = b
		d = e
		goto a
	}
	goto h
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32(x) <= 253 {
		goto b
	}
	c = b
	d = e
	goto a
}
func Fn9409(m *base.Module, l0 float64) float64 {
	var f int64
	var d int32
	var b, h, a, i, c, j, k, e, l, g, n, o float64
	f = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(f)>>32)) & 2147483647
	if uint32(d) < 1072693248 {
		goto b
	}
	if d+-1072693248|base.I32_wrap_i64(f) != 0 {
		goto c
	}
	return base.F64_add(base.F64_mul(l0, float64(1.5707963267948966)), float64(7.52316384526264e-37))
b:
	if 1071644671 < uint32(d) {
		goto d
	}
	if uint32(d+-1048576) < 1044381696 {
		o = l0
		goto a
	}
	b = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_mul(l0, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), l0)
c:
	return base.F64_div(float64(0), base.F64_sub(l0, l0))
a:
	return o
d:
	h = float64(1)
	a = base.F64_mul(base.F64_sub(h, base.F64_abs(l0)), float64(0.5))
	i = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), h))
	c = base.F64_sqrt(a)
	if uint32(d) < 1072640819 {
		goto e
	}
	j = base.F64_add(base.F64_mul(c, i), c)
	g = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(j, j), float64(-6.123233995736766e-17)))
f:
	if f < 0 {
		goto g
	}
	n = g
h:
	o = n
	goto a
e:
	k = float64(0.7853981633974483)
	e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	l = base.F64_div(base.F64_sub(a, base.F64_mul(e, e)), base.F64_add(c, e))
	g = base.F64_add(base.F64_sub(base.F64_sub(k, base.F64_add(e, e)), base.F64_sub(base.F64_mul(base.F64_add(c, c), i), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(l, l)))), k)
	goto f
g:
	n = base.F64_neg(g)
	goto h
}
func Fn9440(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, i, j int64
	var b, l, e, n, o, p, f, g, x, y, z, A, B, C, D, E float64
	var F, G, q, r, H, I, s, J, K, L, c, t, k, N, O, P float64
	var Q, R, S, u float64
	var T, v, w, U, h int32
	_, _ = T, U
	d = base.I64_reinterpret_f64(l0)
	if !(854320534781951 < uint64(d+-4606619468846596096)) {
		b = base.F64_add(l0, float64(-1))
		l = base.F64_mul(b, float64(1.34217728e+08))
		e = base.F64_sub(base.F64_add(b, l), l)
		T = 0
		n = *(*float64)(unsafe.Add(a, _consts[171]))
		o = base.F64_mul(base.F64_mul(e, e), n)
		p = base.F64_add(b, o)
		f = base.F64_mul(b, b)
		g = base.F64_mul(b, f)
		x = *(*float64)(unsafe.Add(a, _consts[172]))
		y = *(*float64)(unsafe.Add(a, _consts[173]))
		z = *(*float64)(unsafe.Add(a, _consts[174]))
		A = *(*float64)(unsafe.Add(a, _consts[175]))
		B = *(*float64)(unsafe.Add(a, _consts[176]))
		C = *(*float64)(unsafe.Add(a, _consts[177]))
		D = *(*float64)(unsafe.Add(a, _consts[178]))
		E = *(*float64)(unsafe.Add(a, _consts[179]))
		F = *(*float64)(unsafe.Add(a, _consts[180]))
		G = *(*float64)(unsafe.Add(a, _consts[181]))
		return base.F64_add(p, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, x), base.F64_add(base.F64_mul(f, y), base.F64_add(base.F64_mul(b, z), A)))), base.F64_add(base.F64_mul(f, B), base.F64_add(base.F64_mul(b, C), D)))), base.F64_add(base.F64_mul(f, E), base.F64_add(base.F64_mul(b, F), G)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(b, e), n), base.F64_add(b, e)), base.F64_add(o, base.F64_sub(b, p)))))
	}
	v = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if 4294934559 < uint32(v+-32752) {
		i = d
		goto a
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto c
	}
	return math.Float64frombits(uint64(0xfff0000000000000))
b:
	return u
a:
	j = i + -4604367669032910848
	r = base.F64_convert_i64_s(j >> 52)
	U = 0
	H = *(*float64)(unsafe.Add(a, _consts[160]))
	h = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	I = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	s = base.F64_add(base.F64_mul(r, H), I)
	J = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	L = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	c = base.F64_mul(J, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), K), L))
	t = base.F64_add(s, c)
	k = base.F64_mul(c, c)
	N = *(*float64)(unsafe.Add(a, _consts[165]))
	O = *(*float64)(unsafe.Add(a, _consts[166]))
	P = *(*float64)(unsafe.Add(a, _consts[167]))
	Q = *(*float64)(unsafe.Add(a, _consts[168]))
	R = *(*float64)(unsafe.Add(a, _consts[169]))
	S = *(*float64)(unsafe.Add(a, _consts[170]))
	u = base.F64_add(t, base.F64_add(base.F64_mul(base.F64_mul(c, k), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(c, N), O)), base.F64_add(base.F64_mul(c, P), Q))), base.F64_add(base.F64_mul(k, R), base.F64_add(base.F64_mul(r, S), base.F64_add(c, base.F64_sub(s, t))))))
	goto b
c:
	if d == 9218868437227405312 {
		u = l0
		goto b
	}
	if d < 0 {
		goto d
	}
	w = 32752
	if v&w != w {
		goto e
	}
d:
	q = base.F64_sub(l0, l0)
	return base.F64_div(q, q)
e:
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) + -234187180623265792
	goto a
}
func Fn9470(m *base.Module, l0 int32) {
	c := m.M
	var b, a, d, e int32
	_ = e
	b = l0 + 68
	for {
		a = *(*int32)(unsafe.Add(c, uint32(b)))
		if a == a {
			d = 0
		} else {
			d = a
		}
		*(*int32)(unsafe.Add(c, uint32(b))) = d
		if a != a {
			continue
		}
		break
		break
	}
	if a&1073741824 == 0 {
	} else {
		e = Fn9567(m, b, 1, 0)
		c = m.M
	}
	return
}
