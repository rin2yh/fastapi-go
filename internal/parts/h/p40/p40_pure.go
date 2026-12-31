//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p39"
	"math"
	"unsafe"
)

func Fn45(m *base.Module, l0 int32) int32 {
	var a, b, c int32
	a = 1
	if a < l0 {
		b = l0
	} else {
		b = a
	}
	c = Fn9578(m, b)
	return c
}
func Fn163(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, H, g, i, I, J, al, K, L, N, O, am, r, an, ao, s int32
	var ap, aq, ar, P, as, at, au, t, av, Q, aw, R, u, j, v, S int32
	var w, x, y, z, k, T, l, U, V, W, X, A, ax, ay, az, B int32
	var aA, Y, aB, Z, C, h, aa, b, aC, aD, D, aE, E, e, aF, c int32
	var ab, ac, ad, d, n, o, aG, p, aH, aI, aJ, aK, ae, aL, aM, af int32
	var aN, F, ag, q, ah, ai, aO, aP, aj, aQ, aR, aS, aT, f, ak, aU int32
	_, _, _, _, _, _ = aq, aD, aE, aF, aR, aT
	G = l0 + 88
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H + 1
	if H == 4000 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto f
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an != 0 {
		f = r
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn2579(m, 4)
	a = m.M
	if s != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = Fn1228(m, ap)
	a = m.M
	f = r
a:
	ak = l0 + 88
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aU + -1
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, am, 16891482)
	a = m.M
	goto d
f:
	i = m.G0
	I = *(*int32)(unsafe.Add(a, uint32(g+788)))
	J = 8192
	if uint32(I+J) < uint32(i) {
		O = 0
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if al != 0 {
		L = 1
		N = I
		goto i
	}
	Fn4007(m, g)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(g+788)))
	L = base.B2i32(uint32(i) <= uint32(K+J))
	N = K
i:
	O = L & base.B2i32(uint32(N+-16384) <= uint32(i))
h:
	m.G0 = i
	if O == 0 {
		goto d
	}
	goto c
g:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		f = r
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if P != as {
		t = P
		goto j
	}
	at = Fn64(m, l0)
	a = m.M
	if at < 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = au
j:
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(av+t<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aw != 4 {
		R = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	R = Q
l:
	u = R
m:
	if u != 0 {
		goto n
	}
	h = s
	aa = ao
	b = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aa
	aC = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto p
	}
	aD = Fn4493(m)
	a = m.M
	c = 0
b:
	if c == 0 {
		goto q
	}
	if b < 1 {
		goto e
	}
	ab = b & 3
	if uint32(b) < 4 {
		ag = 0
		goto r
	}
	ac = 0
	ad = ac
	d = ac
s:
	n = 4
	o = c + n
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	p = h + d
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(aG+d))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(p+n)))
	*(*int32)(unsafe.Add(a, uint32(aI+d+n))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = 8
	aL = *(*int32)(unsafe.Add(a, uint32(p+ae)))
	*(*int32)(unsafe.Add(a, uint32(aK+d+ae))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	af = 12
	aN = *(*int32)(unsafe.Add(a, uint32(p+af)))
	*(*int32)(unsafe.Add(a, uint32(aM+d+af))) = aN
	F = ad + n
	if b&2147483644 != F {
		ad = F
		d = d + 16
		goto s
	}
	if ab == 0 {
		goto e
	}
	ag = F
r:
	q = ag << 2
	ah = ab
t:
	ai = 4
	aO = *(*int32)(unsafe.Add(a, uint32(c+ai)))
	aP = *(*int32)(unsafe.Add(a, uint32(h+q)))
	*(*int32)(unsafe.Add(a, uint32(aO+q))) = aP
	aj = ah + -1
	if aj != 0 {
		q = q + ai
		ah = aj
		goto t
	}
e:
	Fn2582(m, h)
	a = m.M
	f = c
	goto a
q:
	Fn2582(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = Fn1228(m, aS)
	a = m.M
	f = c
	goto a
u:
	Fn2582(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = Fn1228(m, aQ)
	a = m.M
	f = 0
	goto a
n:
	j = 0
	v = j
	S = u
	w = j
	x = j
	y = j
	z = 1
	k = s
v:
	if w == z {
		goto w
	}
	l = k
	U = z
x:
	*(*int32)(unsafe.Add(a, uint32(l+v))) = S
	V = 4
	W = 8
	X = w + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != ax {
		B = A
		goto y
	}
	ay = Fn64(m, l0)
	a = m.M
	if ay < 0 {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = az
y:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(aA+B<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aB != V {
		Z = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	Z = Y
A:
	C = Z
B:
	if C != 0 {
		v = v + V
		S = C
		w = X
		x = x + 2
		y = y + W
		z = U
		k = l
		goto v
	}
	h = l
	aa = A
	b = X
	goto o
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
	goto m
w:
	T = Fn2581(m, k, y)
	a = m.M
	if T == 0 {
		goto u
	}
	l = T
	U = x
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = 0
	goto B
p:
	if b != 0 {
		goto C
	}
	D = 0
D:
	if !(uint32(D) < 4294967284) {
		aE = Fn4493(m)
		a = m.M
		c = 0
		goto b
	}
	E = D + 12
	e = Fn5197(m, aC, E)
	a = m.M
	if e != 0 {
		goto E
	}
	aF = Fn4493(m)
	a = m.M
	c = 0
	goto b
C:
	D = b<<2 + -4
	goto D
E:
	if E == 0 {
		goto F
	}
	base.MemoryFill(m, e, int32(0), E)
F:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	c = e
	goto b
}
func Fn225(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, h, l, F, G, aW, H, I, J, K, aX, q, aY, r, aZ int32
	var a0, a1, a2, L, a3, N, a4, O, a5, a6, a7, s, a8, P, a9, Q int32
	var R, S, T, i, n, U, V, ba, W, X, Y, Z, bb, bc, aa, bd int32
	var ab, ac, be, bf, ad, bg, ae, bh, af, ag, bi, bj, bk, ah, bl, j int32
	var bm, ai, bn, bo, bp, bq, br, bs, bt, bu, aj, bv, bw, t, ak, bx int32
	var al, c, am, by, an, ao, bz, bA, bB, u, bC, ap, bD, aq, ar, o int32
	var bE, bF, v, bG, bH, bI, d, bJ, w, as, e, x, y, at, bK, au int32
	var bL, bM, bN, bO, bP, av, aw, ax, bQ, ay, bR, bS, f, bT, az, bU int32
	var aA, bV, aB, bW, aC, aD, bX, aE, aF, bY, bZ, aG, aH, aI, b0, b1 int32
	var b2, z, b3, aJ, b4, aK, aL, aM, A, b5, B, aN, C, aO, aP, k int32
	var aQ, b6, b7, b8, b, aR, p, b9, aS, ca, aT, cb, aU, g, aV, cc int32
	D = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E == 4000 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto u
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY != 0 {
		g = q
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if r != aZ {
		goto i
	}
	a0 = Fn64(m, l0)
	a = m.M
	if -1 < a0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
j:
	g = 0
a:
	aV = l0 + 88
	cc = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cc + -1
	return g
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aX, 16891482)
	a = m.M
	goto h
u:
	l = m.G0
	F = *(*int32)(unsafe.Add(a, uint32(h+788)))
	G = 8192
	if uint32(F+G) < uint32(l) {
		K = 0
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aW != 0 {
		I = 1
		J = F
		goto x
	}
	Fn4007(m, h)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(h+788)))
	I = base.B2i32(uint32(l) <= uint32(H+G))
	J = H
x:
	K = I & base.B2i32(uint32(J+-16384) <= uint32(l))
w:
	m.G0 = l
	if K == 0 {
		goto h
	}
	goto g
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = *(*int32)(unsafe.Add(a, uint32(a2+r<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(L+16)))
	N = 12
	a4 = *(*int32)(unsafe.Add(a, uint32(L+N)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	if O != a5 {
		s = O
		goto y
	}
	a6 = Fn64(m, l0)
	a = m.M
	if a6 < 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = a7
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = *(*int32)(unsafe.Add(a, uint32(a8+s<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a9 != 7 {
		Q = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	Q = P
A:
	R = Q
B:
	if R == 0 {
		goto b
	}
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto C
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		g = q
		goto a
	}
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r
	goto j
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	R = 0
	goto B
l:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc != 0 {
		goto m
	}
	aa = l0 + 8
	bd = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = l0 + 88
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + 1
	if ac == 4000 {
		goto D
	}
	be = Fn5331(m)
	a = m.M
	bf = Fn4006(m, be, 1)
	a = m.M
	if bf == 0 {
		goto E
	}
D:
	Fn95(m, l0)
	a = m.M
E:
	ad = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		c = ad
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bh == 0 {
		goto n
	}
	af = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag + 1
	if ag == 4000 {
		goto F
	}
	bi = Fn5331(m)
	a = m.M
	bj = Fn4006(m, bi, 1)
	a = m.M
	if bj == 0 {
		goto G
	}
F:
	Fn95(m, l0)
	a = m.M
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bk != 0 {
		goto o
	}
	ah = l0 + 8
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = Fn70(m, l0, 35)
	a = m.M
	if j == 0 {
		goto p
	}
	bm = Fn210(m, l0)
	a = m.M
	if bm == 0 {
		goto p
	}
	ai = 0
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	bo = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bp = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(j+20)))
	br = *(*int32)(unsafe.Add(a, uint32(j+24)))
	Fn198(m, l0, bn, bo, bp, bq, br, 16892801, ai)
	a = m.M
	bs = Fn4469(m)
	a = m.M
	if bs == ai {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
o:
	ak = l0 + 88
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx + -1
	al = 0
H:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae
	c = al
c:
	am = l0 + 88
	by = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = by + -1
	if c == 0 {
		goto e
	}
	an = 12
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bz = *(*int32)(unsafe.Add(a, uint32(l0+an)))
	if ao != bz {
		u = ao
		goto I
	}
	bA = Fn64(m, l0)
	a = m.M
	if bA < 0 {
		goto J
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bB
I:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(bC+u<<2)))
	bD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bD != an {
		aq = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	aq = ap
K:
	ar = aq
L:
	if ar == 0 {
		goto e
	}
	o = Fn307(m, l0)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bE != 0 {
		goto e
	}
	if o != 0 {
		goto M
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = Fn3888(m, 1, bF)
	a = m.M
	if v != 0 {
		goto N
	}
	f = 0
f:
	if f == 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bT != 0 {
		goto q
	}
	az = l0 + 88
	bU = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bU + -1
	aG = f
O:
	aH = 8
	aI = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aI != b0 {
		z = aI
		goto P
	}
	b1 = Fn64(m, l0)
	a = m.M
	if b1 < 0 {
		goto Q
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = b2
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b3+z<<2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if b4 != aH {
		aK = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	aK = aJ
R:
	aL = aK
S:
	if aL == 0 {
		goto b
	}
	aM = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if A+-1 < aM {
		k = aM
		goto r
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = A<<2 + b5 + -4
	aN = A
T:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(aO+-4) < 3 {
		goto U
	}
	if aO != 0 {
		k = C
		goto r
	}
U:
	aP = aN + -1
	if 0 < aP {
		B = B + -4
		aN = aP
		goto T
	}
	k = C
r:
	if k == 0 {
		g = q
		goto a
	}
	aQ = 20
	b6 = *(*int32)(unsafe.Add(a, uint32(k+aQ)))
	b7 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+aQ)))
	b = Fn5197(m, b8, 36)
	a = m.M
	if b != 0 {
		goto V
	}
	p = 0
W:
	if p == 0 {
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b9 == 0 {
		g = p
		goto a
	}
X:
	aS = 0
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = *(*int32)(unsafe.Add(a, uint32(ca+88)))
	if aT == aS {
		aU = aS
		goto Y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aU = cb
Y:
	if aU == 0 {
		g = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bb, 16891482)
	a = m.M
	goto l
C:
	n = m.G0
	U = *(*int32)(unsafe.Add(a, uint32(i+788)))
	V = 8192
	if uint32(U+V) < uint32(n) {
		Z = 0
		goto Z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if ba != 0 {
		X = 1
		Y = U
		goto aa
	}
	Fn4007(m, i)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i+788)))
	X = base.B2i32(uint32(n) <= uint32(W+V))
	Y = W
aa:
	Z = X & base.B2i32(uint32(Y+-16384) <= uint32(n))
Z:
	m.G0 = n
	if Z == 0 {
		goto l
	}
	goto k
s:
	aF = l0 + 88
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bY + -1
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bZ != 0 {
		goto b
	}
	aG = aE
	goto O
e:
	*(*int32)(unsafe.Add(a, uint32(aa))) = bd
	aE = 0
	goto s
m:
	aD = l0 + 88
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bX + -1
	goto b
n:
	t = Fn255(m, l0)
	a = m.M
	if t != 0 {
		c = t
		goto c
	}
	al = t
	goto H
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae
	aj = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv + -1
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw != 0 {
		c = ad
		goto c
	}
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(ah))) = bl
	bt = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bt == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu != 0 {
		goto o
	}
	Fn257(m, l0)
	a = m.M
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = 0
	goto L
q:
	aA = 0
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*int32)(unsafe.Add(a, uint32(bV+88)))
	if aB == aA {
		aC = aA
		goto ab
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aC = bW
ab:
	if aC == 0 {
		aE = f
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto m
M:
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = Fn3888(m, bH+1, bI)
	a = m.M
	if d != 0 {
		goto ac
	}
	f = 0
	goto f
N:
	bG = *(*int32)(unsafe.Add(a, uint32(v+4)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = c
	f = v
	goto f
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w < 2 {
		goto t
	}
	if w == 2 {
		aw = 1
		goto ad
	}
	as = w + -1
	e = 4
	x = 0
ae:
	y = 4
	at = d + y
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	au = o + y
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+e+-4)))
	*(*int32)(unsafe.Add(a, uint32(bK+e))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	bO = *(*int32)(unsafe.Add(a, uint32(au)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+e)))
	*(*int32)(unsafe.Add(a, uint32(bN+e+y))) = bP
	av = x + 2
	if as&-2 != av {
		e = e + 8
		x = av
		goto ae
	}
	if as&1 == 0 {
		goto t
	}
	aw = x + 3
ad:
	ax = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(d+ax)))
	ay = aw << 2
	bR = *(*int32)(unsafe.Add(a, uint32(o+ax)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+ay+-4)))
	*(*int32)(unsafe.Add(a, uint32(bQ+ay))) = bS
t:
	f = d
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = 0
	goto S
V:
	aR = 28
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b7
	*(*int32)(unsafe.Add(a, uint32(b+aR))) = b6
	*(*int32)(unsafe.Add(a, uint32(b+24))) = a3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = a4
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aG
	p = b
	goto W
}
func Fn226(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, f, k, A, B, az, C, D, E, F, aA, e, aB, l, aC int32
	var aD, aE, aF, G, aG, H, aH, I, aI, aJ, aK, q, aL, J, aM, K int32
	var L, N, O, g, n, P, Q, aN, R, S, T, U, aO, aP, V, W int32
	var X, aQ, Y, aR, aS, Z, aa, aT, aU, aV, h, aW, ab, aX, aY, r int32
	var aZ, ac, a0, a1, a2, a3, ad, o, a4, ae, s, af, a5, a6, a7, t int32
	var a8, a9, ba, bb, ag, b, ah, bc, p, ai, bd, aj, ak, al, be, bf int32
	var bg, u, bh, am, bi, an, ao, ap, v, bj, w, aq, x, ar, as, i int32
	var at, bk, bl, bm, bn, bo, d, j, bp, au, bq, av, br, aw, ax, bs int32
	var bt, bu, c, ay, bv int32
	y = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	if z == 4000 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 0 {
		goto o
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aB != 0 {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != aC {
		goto h
	}
	aD = Fn64(m, l0)
	a = m.M
	if -1 < aD {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
a:
	ay = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bv + -1
	return c
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aA, 16891482)
	a = m.M
	goto g
o:
	k = m.G0
	A = *(*int32)(unsafe.Add(a, uint32(f+788)))
	B = 8192
	if uint32(A+B) < uint32(k) {
		F = 0
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if az != 0 {
		D = 1
		E = A
		goto r
	}
	Fn4007(m, f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f+788)))
	D = base.B2i32(uint32(k) <= uint32(C+B))
	E = C
r:
	F = D & base.B2i32(uint32(E+-16384) <= uint32(k))
q:
	m.G0 = k
	if F == 0 {
		goto g
	}
	goto f
h:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aF+l<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(G+16)))
	H = 12
	aH = *(*int32)(unsafe.Add(a, uint32(G+H)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	if I != aI {
		q = I
		goto s
	}
	aJ = Fn64(m, l0)
	a = m.M
	if aJ < 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aK
s:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(aL+q<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(J)))
	if aM != 7 {
		K = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	K = J
u:
	L = K
v:
	if L == 0 {
		goto c
	}
	N = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
	if O == 4000 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto w
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aE != 0 {
		c = e
		goto a
	}
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	bt = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bt == 0 {
		c = e
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu != 0 {
		c = e
		goto a
	}
	Fn243(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	c = e
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = 0
	goto v
j:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aP != 0 {
		goto d
	}
	V = l0 + 8
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = Fn209(m, l0)
	a = m.M
	if X != 0 {
		p = X
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		goto d
	}
	Y = Fn165(m, l0)
	a = m.M
	if Y == 0 {
		goto x
	}
	aR = Fn68(m, 0, 5, l0, 53)
	a = m.M
	if aR != 0 {
		p = Y
		goto k
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		goto d
	}
	Z = l0 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
	if aa == 4000 {
		goto y
	}
	aT = Fn5331(m)
	a = m.M
	aU = Fn4006(m, aT, 1)
	a = m.M
	if aU == 0 {
		goto z
	}
y:
	Fn95(m, l0)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != aW {
		r = 0
		goto A
	}
	ab = 0
	aX = Fn64(m, l0)
	a = m.M
	if aX < ab {
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	r = aY
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ+h<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if a2 == 0 {
		ad = r
		goto C
	}
	if r != 0 {
		goto e
	}
	Fn257(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	ad = a3
C:
	o = 0
	if ad != 0 {
		b = o
		goto b
	}
	a4 = Fn70(m, l0, 16)
	a = m.M
	if a4 == 0 {
		goto l
	}
	ae = Fn165(m, l0)
	a = m.M
	if ae == 0 {
		goto l
	}
	s = Fn76(m, l0)
	a = m.M
	if s == 0 {
		b = o
		goto b
	}
	af = 20
	a5 = *(*int32)(unsafe.Add(a, uint32(s+af)))
	a6 = *(*int32)(unsafe.Add(a, uint32(s+24)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	t = Fn3794(m, ae, 1, a1, a0, a5, a6, a7)
	a = m.M
	if t == 0 {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 == 0 {
		b = t
		goto b
	}
D:
	a9 = Fn4469(m)
	a = m.M
	if a9 == 0 {
		b = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	b = 0
b:
	ah = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc + -1
	if b == 0 {
		goto d
	}
	p = b
k:
	ai = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bd + -1
	aj = Fn242(m, l0)
	a = m.M
	if aj == 0 {
		goto c
	}
	ak = 8
	al = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if al != be {
		u = al
		goto E
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bg
E:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(bh+u<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if bi != ak {
		an = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	an = am
G:
	ao = an
H:
	if ao == 0 {
		goto c
	}
	ap = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v+-1 < ap {
		i = ap
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = v<<2 + bj + -4
	aq = v
I:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(ar+-4) < 3 {
		goto J
	}
	if ar != 0 {
		i = x
		goto m
	}
J:
	as = aq + -1
	if 0 < as {
		w = w + -4
		aq = as
		goto I
	}
	i = x
m:
	if i == 0 {
		c = e
		goto a
	}
	at = 20
	bk = *(*int32)(unsafe.Add(a, uint32(i+at)))
	bl = *(*int32)(unsafe.Add(a, uint32(i+24)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if p != 0 {
		goto K
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bo, 16848629)
	a = m.M
	j = bn
n:
	if j == 0 {
		goto L
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bp == 0 {
		c = j
		goto a
	}
L:
	au = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(bq+88)))
	if av == au {
		aw = au
		goto M
	}
	br = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = br
M:
	if aw == 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aO, 16891482)
	a = m.M
	goto j
w:
	n = m.G0
	P = *(*int32)(unsafe.Add(a, uint32(g+788)))
	Q = 8192
	if uint32(P+Q) < uint32(n) {
		U = 0
		goto N
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if aN != 0 {
		S = 1
		T = P
		goto O
	}
	Fn4007(m, g)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g+788)))
	S = base.B2i32(uint32(n) <= uint32(R+Q))
	T = R
O:
	U = S & base.B2i32(uint32(T+-16384) <= uint32(n))
N:
	m.G0 = n
	if U == 0 {
		goto j
	}
	goto i
d:
	ax = l0 + 88
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs + -1
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = ab
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	ba = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if ba == 0 {
		b = o
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bb != 0 {
		b = o
		goto b
	}
	ag = Fn258(m, l0)
	a = m.M
	if ag != 0 {
		b = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ao = 0
	goto H
K:
	d = Fn5197(m, bm, 36)
	a = m.M
	if d == 0 {
		j = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 12
	*(*int32)(unsafe.Add(a, uint32(d+32))) = bl
	*(*int32)(unsafe.Add(a, uint32(d+28))) = bk
	*(*int32)(unsafe.Add(a, uint32(d+24))) = aG
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aH
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aj
	*(*int32)(unsafe.Add(a, uint32(d+4))) = p
	j = d
	goto n
}
func Fn251(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, f, i, F, G, aH, H, I, J, K, aI, aJ, aK, L, N int32
	var o, g, j, O, P, aL, Q, R, S, T, aM, aN, p, aO, aP, aQ int32
	var aR, U, aS, V, aT, W, aU, aV, aW, q, aX, X, aY, Y, Z, aa int32
	var ab, aZ, a0, k, a1, l, a2, a3, a4, a5, ac, ad, a6, a7, a8, ae int32
	var r, af, a9, ba, bb, s, bc, bd, be, ag, b, ah, bf, ai, aj, bg int32
	var bh, bi, t, bj, ak, bk, al, am, an, u, bl, v, ao, w, ap, aq int32
	var h, ar, bm, bn, bo, bp, bq, c, e, br, as, bs, bt, bu, at, bv int32
	var au, av, bw, aw, bx, ax, by, ay, az, bz, aA, aB, bA, aC, aD, bB int32
	var bC, x, bD, y, bE, bF, bG, bH, aE, bI, bJ, bK, bL, bM, bN, z int32
	var aF, bO, bP, bQ, A, bR, bS, d, aG, bT, n, bU, B, C int32
	D = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E == 4000 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 0 {
		goto v
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ == 0 {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ay = aK
x:
	B = 0
	C = ay
i:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = C + -1
	return B
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aI, 16891482)
	a = m.M
	goto h
v:
	i = m.G0
	F = *(*int32)(unsafe.Add(a, uint32(f+788)))
	G = 8192
	if uint32(F+G) < uint32(i) {
		K = 0
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if aH != 0 {
		I = 1
		J = F
		goto z
	}
	Fn4007(m, f)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(f+788)))
	I = base.B2i32(uint32(i) <= uint32(H+G))
	J = H
z:
	K = I & base.B2i32(uint32(J+-16384) <= uint32(i))
y:
	m.G0 = i
	if K == 0 {
		goto h
	}
	goto g
d:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	B = n
	C = bU
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	bA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bA != 0 {
		B = 0
		C = aB
		goto i
	}
	aC = l0 + 88
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD + 1
	if aD == 4000 {
		goto A
	}
	bB = Fn5331(m)
	a = m.M
	bC = Fn4006(m, bB, 1)
	a = m.M
	if bC == 0 {
		goto B
	}
A:
	Fn95(m, l0)
	a = m.M
B:
	x = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bD != 0 {
		d = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if y != bE {
		goto k
	}
	bF = Fn64(m, l0)
	a = m.M
	if -1 < bF {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
l:
	d = 0
c:
	aG = l0 + 88
	bT = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bT + -1
	if d != 0 {
		n = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	n = 0
	goto d
D:
	az = l0 + 88
	bz = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	if e != 0 {
		n = e
		goto d
	}
	aB = aA
	goto j
w:
	L = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if N == 4000 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto E
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != aO {
		goto F
	}
	aP = Fn64(m, l0)
	a = m.M
	if aP < 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		goto b
	}
F:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(aR+p<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(U+16)))
	V = 12
	aT = *(*int32)(unsafe.Add(a, uint32(U+V)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	if W != aU {
		q = W
		goto G
	}
	aV = Fn64(m, l0)
	a = m.M
	if aV < 0 {
		goto H
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aW
G:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(aX+q<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(X)))
	if aY != 9 {
		Y = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	Y = X
I:
	Z = Y
J:
	if Z == 0 {
		goto e
	}
	aa = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	if ab == 4000 {
		goto K
	}
	aZ = Fn5331(m)
	a = m.M
	a0 = Fn4006(m, aZ, 1)
	a = m.M
	if a0 == 0 {
		goto L
	}
K:
	Fn95(m, l0)
	a = m.M
L:
	k = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		b = k
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != a2 {
		goto p
	}
	a3 = Fn64(m, l0)
	a = m.M
	if -1 < a3 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
q:
	b = 0
a:
	ah = l0 + 88
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bf + -1
	if b == 0 {
		goto e
	}
	ai = Fn242(m, l0)
	a = m.M
	if ai == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aj != bg {
		t = aj
		goto N
	}
	bh = Fn64(m, l0)
	a = m.M
	if bh < 0 {
		goto O
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = bi
N:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(bj+t<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bk != 10 {
		al = 0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	al = ak
P:
	am = al
Q:
	if am == 0 {
		goto e
	}
	an = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if u+-1 < an {
		h = an
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = u<<2 + bl + -4
	ao = u
R:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(ap+-4) < 3 {
		goto S
	}
	if ap != 0 {
		h = w
		goto r
	}
S:
	aq = ao + -1
	if 0 < aq {
		v = v + -4
		ao = aq
		goto R
	}
	h = w
r:
	if h == 0 {
		goto b
	}
	ar = 20
	bm = *(*int32)(unsafe.Add(a, uint32(h+ar)))
	bn = *(*int32)(unsafe.Add(a, uint32(h+24)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+ar)))
	if b != 0 {
		goto T
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bq, 16849652)
	a = m.M
	e = bp
s:
	if e == 0 {
		goto t
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if br != 0 {
		goto t
	}
	as = l0 + 88
	bs = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bs + -1
	n = e
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aM, 16891482)
	a = m.M
	goto n
E:
	j = m.G0
	O = *(*int32)(unsafe.Add(a, uint32(g+788)))
	P = 8192
	if uint32(O+P) < uint32(j) {
		T = 0
		goto U
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if aL != 0 {
		R = 1
		S = O
		goto V
	}
	Fn4007(m, g)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(g+788)))
	R = base.B2i32(uint32(j) <= uint32(Q+P))
	S = Q
V:
	T = R & base.B2i32(uint32(S+-16384) <= uint32(j))
U:
	m.G0 = j
	if T == 0 {
		goto n
	}
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	by = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ay = by + -1
	goto x
t:
	av = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(bw+88)))
	if aw == av {
		ax = av
		goto W
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bx
W:
	if ax == 0 {
		goto D
	}
	goto o
b:
	at = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(at)))
	au = bv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	aB = au
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	bt = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bt == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu != 0 {
		goto b
	}
	Fn243(m, l0)
	a = m.M
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Z = 0
	goto J
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(a5+l<<2)))
	ad = 16
	a6 = *(*int32)(unsafe.Add(a, uint32(ac+ad)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	a8 = Fn70(m, l0, ad)
	a = m.M
	if a8 == 0 {
		goto u
	}
	ae = Fn210(m, l0)
	a = m.M
	if ae == 0 {
		goto u
	}
	r = Fn76(m, l0)
	a = m.M
	if r == 0 {
		b = k
		goto a
	}
	af = 20
	a9 = *(*int32)(unsafe.Add(a, uint32(r+af)))
	ba = *(*int32)(unsafe.Add(a, uint32(r+24)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	s = Fn3794(m, ae, 1, a7, a6, a9, ba, bb)
	a = m.M
	if s == 0 {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bc == 0 {
		b = s
		goto a
	}
X:
	bd = Fn4469(m)
	a = m.M
	if bd == 0 {
		b = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto q
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		b = k
		goto a
	}
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	be = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if be != 0 {
		b = k
		goto a
	}
	ag = Fn171(m, l0)
	a = m.M
	if ag != 0 {
		b = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	goto q
O:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = 0
	goto Q
T:
	c = Fn5197(m, bo, 36)
	a = m.M
	if c == 0 {
		e = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 9
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bn
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bm
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aS
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aT
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ai
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	e = c
	goto s
k:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(bH+y<<2)))
	bI = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	bK = Fn70(m, l0, 9)
	a = m.M
	if bK == 0 {
		goto f
	}
	bL = Fn307(m, l0)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bM != 0 {
		goto f
	}
	bN = Fn70(m, l0, 10)
	a = m.M
	if bN == 0 {
		goto f
	}
	z = Fn76(m, l0)
	a = m.M
	if z == 0 {
		d = x
		goto c
	}
	aF = 20
	bO = *(*int32)(unsafe.Add(a, uint32(z+aF)))
	bP = *(*int32)(unsafe.Add(a, uint32(z+24)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+aF)))
	A = Fn3796(m, bL, 1, bJ, bI, bO, bP, bQ)
	a = m.M
	if A == 0 {
		goto Y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR == 0 {
		d = A
		goto c
	}
Y:
	bS = Fn4469(m)
	a = m.M
	if bS == 0 {
		d = A
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto l
C:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bG != 0 {
		d = x
		goto c
	}
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	goto l
}
func Fn280(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, h, n, G, H, av, I, J, K, L, aw, ax, i, ay, N int32
	var az, aA, q, aB, O, P, Q, aC, aD, R, r, S, aE, aF, aG, s int32
	var aH, e, aI, aJ, T, U, aK, aL, V, aM, aN, aO, aP, W, j, X int32
	var aQ, aR, aS, t, aT, Y, aU, Z, aa, u, ab, v, aV, w, ac, x int32
	var ad, ae, k, aW, af, aX, aY, aZ, a0, a1, c, o, a2, f, a3, ag int32
	var a4, ah, a5, ai, a6, aj, a7, a8, a9, y, ba, ak, bb, al, am, z int32
	var A, B, bc, C, an, D, ao, ap, l, aq, bd, be, bf, bg, bh, d int32
	var p, bi, g, bj, ar, bk, as, bl, at, b, au, bm int32
	E = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	if F == 4000 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto m
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ax != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != ay {
		q = 0
		goto n
	}
	N = 0
	az = Fn64(m, l0)
	a = m.M
	if az < N {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	q = aA
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aB+i<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(O+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aC == 0 {
		R = q
		goto p
	}
	if q != 0 {
		goto b
	}
	Fn281(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	R = aD
p:
	r = 0
	if R != 0 {
		b = r
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != aE {
		s = S
		goto q
	}
	aF = Fn64(m, l0)
	a = m.M
	if aF < 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = aG
q:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(aH+s<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI != 1 {
		W = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	T = Fn793(m, aJ)
	a = m.M
	if T != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
c:
	if j == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if X != aQ {
		t = X
		goto t
	}
	aR = Fn64(m, l0)
	a = m.M
	if aR < 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = aS
t:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(aT+t<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aU != 22 {
		Z = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	Z = Y
v:
	aa = Z
w:
	if aa == 0 {
		goto d
	}
	u = Fn165(m, l0)
	a = m.M
	if u == 0 {
		goto d
	}
	ab = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v+-1 < ab {
		k = ab
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = v<<2 + aV + -4
	ac = v
x:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(ad+-4) < 3 {
		goto y
	}
	if ad != 0 {
		k = x
		goto h
	}
y:
	ae = ac + -1
	if 0 < ae {
		w = w + -4
		ac = ae
		goto x
	}
	k = x
h:
	if k == 0 {
		b = r
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+4)))
	af = 20
	aX = *(*int32)(unsafe.Add(a, uint32(k+af)))
	aY = *(*int32)(unsafe.Add(a, uint32(k+24)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	if u != 0 {
		goto z
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, a1, 16919598)
	a = m.M
	o = a0
i:
	if o != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn5197(m, a2, 8)
	a = m.M
	if f == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 1
B:
	if f == 0 {
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 == 0 {
		b = f
		goto a
	}
C:
	ag = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if ah == ag {
		ai = ag
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = a5
D:
	if ai == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	b = 0
a:
	au = l0 + 88
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bm + -1
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aw, 16891482)
	a = m.M
	goto f
m:
	n = m.G0
	G = *(*int32)(unsafe.Add(a, uint32(h+788)))
	H = 8192
	if uint32(G+H) < uint32(n) {
		L = 0
		goto E
	}
	av = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if av != 0 {
		J = 1
		K = G
		goto F
	}
	Fn4007(m, h)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h+788)))
	J = base.B2i32(uint32(n) <= uint32(I+H))
	K = I
F:
	L = J & base.B2i32(uint32(K+-16384) <= uint32(n))
E:
	m.G0 = n
	if L == 0 {
		goto f
	}
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = N
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 != 0 {
		b = r
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aj != a7 {
		y = aj
		goto G
	}
	a8 = Fn64(m, l0)
	a = m.M
	if a8 < 0 {
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = a9
G:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(ba+y<<2)))
	bb = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bb != 35 {
		al = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y + 1
	al = ak
I:
	am = al
J:
	if am == 0 {
		goto j
	}
	z = Fn165(m, l0)
	a = m.M
	if z == 0 {
		goto j
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B+-1 < A {
		l = A
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = B<<2 + bc + -4
	an = B
K:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(ao+-4) < 3 {
		goto L
	}
	if ao != 0 {
		l = D
		goto k
	}
L:
	ap = an + -1
	if 0 < ap {
		C = C + -4
		an = ap
		goto K
	}
	l = D
k:
	if l == 0 {
		b = A
		goto a
	}
	aq = 20
	bd = *(*int32)(unsafe.Add(a, uint32(l+aq)))
	be = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+aq)))
	if z != 0 {
		goto M
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bh, 16919598)
	a = m.M
	p = bg
l:
	if p != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
N:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn5197(m, bi, 8)
	a = m.M
	if g == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 1
O:
	if g == 0 {
		goto P
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bj == 0 {
		b = g
		goto a
	}
P:
	ar = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bk+88)))
	if as == ar {
		at = ar
		goto Q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bl
Q:
	if at == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto c
g:
	j = W
	goto c
s:
	U = Fn75(m, l0, T)
	a = m.M
	if U == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		j = 0
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aL = *(*int32)(unsafe.Add(a, uint32(e+16)))
	V = 20
	aM = *(*int32)(unsafe.Add(a, uint32(e+V)))
	aN = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	aP = Fn3795(m, U, 1, aK, aL, aM, aN, aO)
	a = m.M
	W = aP
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aa = 0
	goto w
z:
	c = Fn5197(m, aZ, 24)
	a = m.M
	if c == 0 {
		o = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aY
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aX
	*(*int32)(unsafe.Add(a, uint32(c+12))) = P
	*(*int32)(unsafe.Add(a, uint32(c+8))) = Q
	*(*int32)(unsafe.Add(a, uint32(c+4))) = u
	o = c
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = 0
	goto J
M:
	d = Fn5197(m, bf, 24)
	a = m.M
	if d == 0 {
		p = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = be
	*(*int32)(unsafe.Add(a, uint32(d+16))) = bd
	*(*int32)(unsafe.Add(a, uint32(d+12))) = P
	*(*int32)(unsafe.Add(a, uint32(d+8))) = Q
	*(*int32)(unsafe.Add(a, uint32(d+4))) = z
	p = d
	goto l
}
func Fn332(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, i, k, O, P, aB, Q, R, S, T, aC, v, aD, aE, w int32
	var aF, aG, aH, U, V, aI, aJ, l, aK, W, x, X, aL, aM, aN, Y int32
	var y, aO, aP, aQ, Z, aR, aS, aT, aa, z, aU, aV, b, ab, aW, n int32
	var A, ac, B, C, D, E, o, ad, p, ae, af, ag, ah, aX, ai, aj int32
	var aY, aZ, q, a0, ak, F, al, a1, a2, a3, am, G, a4, a5, a6, an int32
	var a7, a8, a9, ao, H, ba, bb, c, ap, bc, j, aq, d, bd, be, I int32
	var bf, J, g, bg, e, ar, as, at, f, r, s, bh, t, bi, bj, bk int32
	var bl, au, bm, bn, av, bo, K, aw, u, ax, ay, bp, bq, az, br, bs int32
	var bt, bu, h, aA, bv int32
	_, _, _, _, _, _ = aG, be, bf, bg, bs, bu
	L = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	if N == 4000 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto l
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		h = v
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = Fn2579(m, 4)
	a = m.M
	if w != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = Fn1228(m, aF)
	a = m.M
	h = v
c:
	aA = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bv + -1
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aC, 16891482)
	a = m.M
	goto h
l:
	k = m.G0
	O = *(*int32)(unsafe.Add(a, uint32(i+788)))
	P = 8192
	if uint32(O+P) < uint32(k) {
		T = 0
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aB != 0 {
		R = 1
		S = O
		goto o
	}
	Fn4007(m, i)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(i+788)))
	R = base.B2i32(uint32(k) <= uint32(Q+P))
	S = Q
o:
	T = R & base.B2i32(uint32(S+-16384) <= uint32(k))
n:
	m.G0 = k
	if T == 0 {
		goto h
	}
	goto g
m:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH != 0 {
		h = v
		goto c
	}
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto p
	}
	aI = Fn5331(m)
	a = m.M
	aJ = Fn4006(m, aI, 1)
	a = m.M
	if aJ == 0 {
		goto q
	}
p:
	Fn95(m, l0)
	a = m.M
q:
	l = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK != 0 {
		b = l
		goto a
	}
	W = l0 + 8
	x = *(*int32)(unsafe.Add(a, uint32(W)))
	X = Fn372(m, l0)
	a = m.M
	if X == 0 {
		goto i
	}
	aL = Fn374(m, l0)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	b = l
a:
	ab = l0 + 88
	aW = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW + -1
	if b != 0 {
		goto s
	}
	j = w
	aq = aE
	d = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aq
	bd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto u
	}
	be = Fn4493(m)
	a = m.M
	e = 0
d:
	if e == 0 {
		goto v
	}
	if d < 1 {
		goto j
	}
	ar = d & 3
	if uint32(d) < 4 {
		aw = 0
		goto w
	}
	as = 0
	at = as
	f = as
x:
	r = 4
	s = e + r
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	t = j + f
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(bh+f))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	bk = *(*int32)(unsafe.Add(a, uint32(t+r)))
	*(*int32)(unsafe.Add(a, uint32(bj+f+r))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	au = 8
	bm = *(*int32)(unsafe.Add(a, uint32(t+au)))
	*(*int32)(unsafe.Add(a, uint32(bl+f+au))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	av = 12
	bo = *(*int32)(unsafe.Add(a, uint32(t+av)))
	*(*int32)(unsafe.Add(a, uint32(bn+f+av))) = bo
	K = at + r
	if d&2147483644 != K {
		at = K
		f = f + 16
		goto x
	}
	if ar == 0 {
		goto j
	}
	aw = K
w:
	u = aw << 2
	ax = ar
y:
	ay = 4
	bp = *(*int32)(unsafe.Add(a, uint32(e+ay)))
	bq = *(*int32)(unsafe.Add(a, uint32(j+u)))
	*(*int32)(unsafe.Add(a, uint32(bp+u))) = bq
	az = ax + -1
	if az != 0 {
		u = u + ay
		ax = az
		goto y
	}
j:
	Fn2582(m, j)
	a = m.M
	h = e
	goto c
v:
	Fn2582(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = Fn1228(m, bt)
	a = m.M
	h = e
	goto c
z:
	Fn2582(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = Fn1228(m, br)
	a = m.M
	h = 0
	goto c
s:
	n = 0
	A = n
	ac = b
	B = n
	C = n
	D = n
	E = 1
	o = w
A:
	if B == E {
		goto B
	}
	p = o
	ae = E
C:
	*(*int32)(unsafe.Add(a, uint32(p+A))) = ac
	af = 8
	ag = 1
	ah = B + ag
	aX = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	ai = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + ag
	if aj == 4000 {
		goto D
	}
	aY = Fn5331(m)
	a = m.M
	aZ = Fn4006(m, aY, 1)
	a = m.M
	if aZ == 0 {
		goto E
	}
D:
	Fn95(m, l0)
	a = m.M
E:
	q = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		c = q
		goto b
	}
	ak = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = Fn372(m, l0)
	a = m.M
	if al == 0 {
		goto k
	}
	a1 = Fn374(m, l0)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F
	c = q
b:
	ap = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bc + -1
	if c != 0 {
		A = A + 4
		ac = c
		B = ah
		C = C + 2
		D = D + af
		E = ae
		o = p
		goto A
	}
	j = p
	aq = aX
	d = ah
	goto t
i:
	*(*int32)(unsafe.Add(a, uint32(W))) = x
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		b = l
		goto a
	}
	Z = Fn372(m, l0)
	a = m.M
	if Z == 0 {
		goto e
	}
	aR = Fn374(m, l0)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		goto e
	}
	aT = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if aT == 0 {
		goto e
	}
	aa = 0
	z = Fn117(m, l0, Z, aR, aa)
	a = m.M
	if z == aa {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		b = z
		goto a
	}
G:
	aV = Fn4469(m)
	a = m.M
	if aV == 0 {
		b = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
r:
	aN = Fn70(m, l0, 12)
	a = m.M
	if aN == 0 {
		goto i
	}
	Y = 0
	y = Fn117(m, l0, X, aL, Y)
	a = m.M
	if y == Y {
		goto H
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO == 0 {
		b = y
		goto a
	}
H:
	aP = Fn4469(m)
	a = m.M
	if aP == 0 {
		b = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	b = l
	goto a
B:
	ad = Fn2581(m, o, D)
	a = m.M
	if ad == 0 {
		goto z
	}
	p = ad
	ae = C
	goto C
k:
	*(*int32)(unsafe.Add(a, uint32(ak))) = F
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 != 0 {
		c = q
		goto b
	}
	an = Fn372(m, l0)
	a = m.M
	if an == 0 {
		goto f
	}
	a7 = Fn374(m, l0)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 != 0 {
		goto f
	}
	a9 = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if a9 == 0 {
		goto f
	}
	ao = 0
	H = Fn117(m, l0, an, a7, ao)
	a = m.M
	if H == ao {
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba == 0 {
		c = H
		goto b
	}
I:
	bb = Fn4469(m)
	a = m.M
	if bb == 0 {
		c = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
F:
	a3 = Fn70(m, l0, 12)
	a = m.M
	if a3 == 0 {
		goto k
	}
	am = 0
	G = Fn117(m, l0, al, a1, am)
	a = m.M
	if G == am {
		goto J
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 == 0 {
		c = G
		goto b
	}
J:
	a5 = Fn4469(m)
	a = m.M
	if a5 == 0 {
		c = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F
	c = q
	goto b
u:
	if d != 0 {
		goto K
	}
	I = 0
L:
	if !(uint32(I) < 4294967284) {
		bf = Fn4493(m)
		a = m.M
		e = 0
		goto d
	}
	J = I + 12
	g = Fn5197(m, bd, J)
	a = m.M
	if g != 0 {
		goto M
	}
	bg = Fn4493(m)
	a = m.M
	e = 0
	goto d
K:
	I = d<<2 + -4
	goto L
M:
	if J == 0 {
		goto N
	}
	base.MemoryFill(m, g, int32(0), J)
N:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	e = g
	goto d
}
func Fn334(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, I, i, k, J, K, ar, L, N, O, P, as, t, at, au, u int32
	var av, aw, ax, Q, R, ay, az, aA, S, T, v, aB, aC, aD, aE, w int32
	var aF, aG, aH, e, U, aI, l, x, V, y, z, A, B, n, W, o int32
	var X, Y, Z, aa, aJ, ab, ac, aK, aL, aM, ad, ae, C, aN, aO, aP int32
	var aQ, D, aR, aS, aT, f, af, aU, j, ag, b, aV, aW, E, aX, F int32
	var g, aY, c, ah, ai, aj, d, p, q, aZ, r, a0, a1, a2, a3, ak int32
	var a4, a5, al, a6, G, am, s, an, ao, a7, a8, ap, a9, ba, bb, bc int32
	var h, aq, bd int32
	_, _, _, _, _, _ = aw, aW, aX, aY, ba, bc
	H = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	if I == 4000 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	t = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at != 0 {
		h = t
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2579(m, 4)
	a = m.M
	if u != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = Fn1228(m, av)
	a = m.M
	h = t
a:
	aq = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bd + -1
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, as, 16891482)
	a = m.M
	goto h
n:
	k = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(i+788)))
	K = 8192
	if uint32(J+K) < uint32(k) {
		P = 0
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if ar != 0 {
		N = 1
		O = J
		goto q
	}
	Fn4007(m, i)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(i+788)))
	N = base.B2i32(uint32(k) <= uint32(L+K))
	O = L
q:
	P = N & base.B2i32(uint32(O+-16384) <= uint32(k))
p:
	m.G0 = k
	if P == 0 {
		goto h
	}
	goto g
o:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ax != 0 {
		h = t
		goto a
	}
	Q = l0 + 88
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	if R == 4000 {
		goto r
	}
	ay = Fn5331(m)
	a = m.M
	az = Fn4006(m, ay, 1)
	a = m.M
	if az == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA != 0 {
		goto b
	}
	S = l0 + 8
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	v = Fn372(m, l0)
	a = m.M
	if v == 0 {
		goto i
	}
	aB = Fn70(m, l0, 12)
	a = m.M
	if aB == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC == 0 {
		e = v
		goto c
	}
	aD = Fn4469(m)
	a = m.M
	if aD == 0 {
		e = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	e = 0
c:
	U = l0 + 88
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aI + -1
	if e != 0 {
		goto t
	}
	j = u
	ag = au
	b = 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ag
	aV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto v
	}
	aW = Fn4493(m)
	a = m.M
	c = 0
f:
	if c == 0 {
		goto w
	}
	if b < 1 {
		goto j
	}
	ah = b & 3
	if uint32(b) < 4 {
		am = 0
		goto x
	}
	ai = 0
	aj = ai
	d = ai
y:
	p = 4
	q = c + p
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	r = j + d
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(aZ+d))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	a2 = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(a1+d+p))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = 8
	a4 = *(*int32)(unsafe.Add(a, uint32(r+ak)))
	*(*int32)(unsafe.Add(a, uint32(a3+d+ak))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	al = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(r+al)))
	*(*int32)(unsafe.Add(a, uint32(a5+d+al))) = a6
	G = aj + p
	if b&2147483644 != G {
		aj = G
		d = d + 16
		goto y
	}
	if ah == 0 {
		goto j
	}
	am = G
x:
	s = am << 2
	an = ah
z:
	ao = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(c+ao)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j+s)))
	*(*int32)(unsafe.Add(a, uint32(a7+s))) = a8
	ap = an + -1
	if ap != 0 {
		s = s + ao
		an = ap
		goto z
	}
j:
	Fn2582(m, j)
	a = m.M
	h = c
	goto a
w:
	Fn2582(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	bc = Fn1228(m, bb)
	a = m.M
	h = c
	goto a
A:
	Fn2582(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = Fn1228(m, a9)
	a = m.M
	h = 0
	goto a
t:
	l = 0
	x = l
	V = e
	y = l
	z = l
	A = l
	B = 1
	n = u
B:
	if y == B {
		goto C
	}
	o = n
	X = B
D:
	*(*int32)(unsafe.Add(a, uint32(o+x))) = V
	Y = 8
	Z = 1
	aa = y + Z
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+Y)))
	ab = l0 + 88
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac + Z
	if ac == 4000 {
		goto E
	}
	aK = Fn5331(m)
	a = m.M
	aL = Fn4006(m, aK, 1)
	a = m.M
	if aL == 0 {
		goto F
	}
E:
	Fn95(m, l0)
	a = m.M
F:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM != 0 {
		goto d
	}
	ad = l0 + 8
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	C = Fn372(m, l0)
	a = m.M
	if C == 0 {
		goto k
	}
	aN = Fn70(m, l0, 12)
	a = m.M
	if aN == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO == 0 {
		f = C
		goto e
	}
	aP = Fn4469(m)
	a = m.M
	if aP == 0 {
		f = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
d:
	f = 0
e:
	af = l0 + 88
	aU = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aU + -1
	if f != 0 {
		x = x + 4
		V = f
		y = aa
		z = z + 2
		A = A + Y
		B = X
		n = o
		goto B
	}
	j = o
	ag = aJ
	b = aa
	goto u
i:
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	aE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aE != 0 {
		goto b
	}
	w = Fn372(m, l0)
	a = m.M
	if w == 0 {
		goto l
	}
	aF = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if aF == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG == 0 {
		e = w
		goto c
	}
	aH = Fn4469(m)
	a = m.M
	if aH == 0 {
		e = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T
	goto b
C:
	W = Fn2581(m, n, A)
	a = m.M
	if W == 0 {
		goto A
	}
	o = W
	X = z
	goto D
k:
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		goto d
	}
	D = Fn372(m, l0)
	a = m.M
	if D == 0 {
		goto m
	}
	aR = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if aR == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS == 0 {
		f = D
		goto e
	}
	aT = Fn4469(m)
	a = m.M
	if aT == 0 {
		f = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae
	goto d
v:
	if b != 0 {
		goto G
	}
	E = 0
H:
	if !(uint32(E) < 4294967284) {
		aX = Fn4493(m)
		a = m.M
		c = 0
		goto f
	}
	F = E + 12
	g = Fn5197(m, aV, F)
	a = m.M
	if g != 0 {
		goto I
	}
	aY = Fn4493(m)
	a = m.M
	c = 0
	goto f
G:
	E = b<<2 + -4
	goto H
I:
	if F == 0 {
		goto J
	}
	base.MemoryFill(m, g, int32(0), F)
J:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	c = g
	goto f
}
func Fn340(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, i, k, L, N, aF, O, P, Q, R, aG, t, aH, aI, u int32
	var aJ, aK, aL, S, T, aM, aN, v, aO, U, V, W, X, aP, Y, w int32
	var aQ, aR, aS, Z, aa, aT, ab, x, aU, aV, b, ac, aW, l, y, ad int32
	var z, A, B, C, n, ae, o, af, ag, ah, ai, aX, aj, ak, aY, aZ int32
	var D, a0, al, am, an, ao, a1, ap, E, a2, a3, a4, aq, ar, a5, as int32
	var F, a6, a7, c, at, a8, j, au, d, a9, ba, G, bb, H, g, bc int32
	var e, av, aw, ax, f, p, q, bd, r, be, bf, bg, bh, ay, bi, bj int32
	var az, bk, I, aA, s, aB, aC, bl, bm, aD, bn, bo, bp, bq, h, aE int32
	var br int32
	_, _, _, _, _, _ = aK, ba, bb, bc, bo, bq
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto l
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	t = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH != 0 {
		h = t
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2579(m, 4)
	a = m.M
	if u != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = Fn1228(m, aJ)
	a = m.M
	h = t
c:
	aE = l0 + 88
	br = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = br + -1
	return h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aG, 16891482)
	a = m.M
	goto j
l:
	k = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(i+788)))
	N = 8192
	if uint32(L+N) < uint32(k) {
		R = 0
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aF != 0 {
		P = 1
		Q = L
		goto o
	}
	Fn4007(m, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i+788)))
	P = base.B2i32(uint32(k) <= uint32(O+N))
	Q = O
o:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(k))
n:
	m.G0 = k
	if R == 0 {
		goto j
	}
	goto i
m:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aL != 0 {
		h = t
		goto c
	}
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto p
	}
	aM = Fn5331(m)
	a = m.M
	aN = Fn4006(m, aM, 1)
	a = m.M
	if aN == 0 {
		goto q
	}
p:
	Fn95(m, l0)
	a = m.M
q:
	v = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		b = v
		goto a
	}
	U = l0 + 8
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = Fn372(m, l0)
	a = m.M
	if W == 0 {
		goto d
	}
	X = Fn374(m, l0)
	a = m.M
	if X == 0 {
		goto d
	}
	aP = Fn70(m, l0, 12)
	a = m.M
	if aP == 0 {
		goto d
	}
	Y = 0
	w = Fn117(m, l0, W, X, Y)
	a = m.M
	if w == Y {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ == 0 {
		b = w
		goto a
	}
r:
	aR = Fn4469(m)
	a = m.M
	if aR == 0 {
		b = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	ac = l0 + 88
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aW + -1
	if b != 0 {
		goto s
	}
	j = u
	au = aI
	d = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = au
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto u
	}
	ba = Fn4493(m)
	a = m.M
	e = 0
e:
	if e == 0 {
		goto v
	}
	if d < 1 {
		goto k
	}
	av = d & 3
	if uint32(d) < 4 {
		aA = 0
		goto w
	}
	aw = 0
	ax = aw
	f = aw
x:
	p = 4
	q = e + p
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	r = j + f
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(bd+f))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	bg = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(bf+f+p))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = 8
	bi = *(*int32)(unsafe.Add(a, uint32(r+ay)))
	*(*int32)(unsafe.Add(a, uint32(bh+f+ay))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	az = 12
	bk = *(*int32)(unsafe.Add(a, uint32(r+az)))
	*(*int32)(unsafe.Add(a, uint32(bj+f+az))) = bk
	I = ax + p
	if d&2147483644 != I {
		ax = I
		f = f + 16
		goto x
	}
	if av == 0 {
		goto k
	}
	aA = I
w:
	s = aA << 2
	aB = av
y:
	aC = 4
	bl = *(*int32)(unsafe.Add(a, uint32(e+aC)))
	bm = *(*int32)(unsafe.Add(a, uint32(j+s)))
	*(*int32)(unsafe.Add(a, uint32(bl+s))) = bm
	aD = aB + -1
	if aD != 0 {
		s = s + aC
		aB = aD
		goto y
	}
k:
	Fn2582(m, j)
	a = m.M
	h = e
	goto c
v:
	Fn2582(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = Fn1228(m, bp)
	a = m.M
	h = e
	goto c
z:
	Fn2582(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = Fn1228(m, bn)
	a = m.M
	h = 0
	goto c
s:
	l = 0
	y = l
	ad = b
	z = l
	A = l
	B = l
	C = 1
	n = u
A:
	if z == C {
		goto B
	}
	o = n
	af = C
C:
	*(*int32)(unsafe.Add(a, uint32(o+y))) = ad
	ag = 8
	ah = 1
	ai = z + ah
	aX = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	aj = l0 + 88
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak + ah
	if ak == 4000 {
		goto D
	}
	aY = Fn5331(m)
	a = m.M
	aZ = Fn4006(m, aY, 1)
	a = m.M
	if aZ == 0 {
		goto E
	}
D:
	Fn95(m, l0)
	a = m.M
E:
	D = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		c = D
		goto b
	}
	al = l0 + 8
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = Fn372(m, l0)
	a = m.M
	if an == 0 {
		goto f
	}
	ao = Fn374(m, l0)
	a = m.M
	if ao == 0 {
		goto f
	}
	a1 = Fn70(m, l0, 12)
	a = m.M
	if a1 == 0 {
		goto f
	}
	ap = 0
	E = Fn117(m, l0, an, ao, ap)
	a = m.M
	if E == ap {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		c = E
		goto b
	}
F:
	a3 = Fn4469(m)
	a = m.M
	if a3 == 0 {
		c = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
b:
	at = l0 + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a8 + -1
	if c != 0 {
		y = y + 4
		ad = c
		z = ai
		A = A + 2
		B = B + ag
		C = af
		n = o
		goto A
	}
	j = o
	au = aX
	d = ai
	goto t
d:
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		b = v
		goto a
	}
	Z = Fn372(m, l0)
	a = m.M
	if Z == 0 {
		goto g
	}
	aa = Fn374(m, l0)
	a = m.M
	if aa == 0 {
		goto g
	}
	aT = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if aT == 0 {
		goto g
	}
	ab = 0
	x = Fn117(m, l0, Z, aa, ab)
	a = m.M
	if x == ab {
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		b = x
		goto a
	}
G:
	aV = Fn4469(m)
	a = m.M
	if aV == 0 {
		b = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = V
	b = v
	goto a
B:
	ae = Fn2581(m, n, B)
	a = m.M
	if ae == 0 {
		goto z
	}
	o = ae
	af = A
	goto C
f:
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		c = D
		goto b
	}
	aq = Fn372(m, l0)
	a = m.M
	if aq == 0 {
		goto h
	}
	ar = Fn374(m, l0)
	a = m.M
	if ar == 0 {
		goto h
	}
	a5 = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if a5 == 0 {
		goto h
	}
	as = 0
	F = Fn117(m, l0, aq, ar, as)
	a = m.M
	if F == as {
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 == 0 {
		c = F
		goto b
	}
H:
	a7 = Fn4469(m)
	a = m.M
	if a7 == 0 {
		c = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = am
	c = D
	goto b
u:
	if d != 0 {
		goto I
	}
	G = 0
J:
	if !(uint32(G) < 4294967284) {
		bb = Fn4493(m)
		a = m.M
		e = 0
		goto e
	}
	H = G + 12
	g = Fn5197(m, a9, H)
	a = m.M
	if g != 0 {
		goto K
	}
	bc = Fn4493(m)
	a = m.M
	e = 0
	goto e
I:
	G = d<<2 + -4
	goto J
K:
	if H == 0 {
		goto L
	}
	base.MemoryFill(m, g, int32(0), H)
L:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	e = g
	goto e
}
func Fn355(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, G, g, k, H, I, an, J, K, L, N, ao, t, ap, aq, u int32
	var ar, as, at, O, P, au, av, aw, Q, ax, v, ay, az, aA, h, R int32
	var aB, l, w, S, x, y, z, A, n, T, o, U, V, W, X, aC int32
	var Y, Z, aD, aE, aF, aa, aG, B, aH, aI, aJ, i, ab, aK, j, ac int32
	var b, aL, aM, C, aN, D, e, aO, c, ad, ae, af, d, p, q, aP int32
	var r, aQ, aR, aS, aT, ag, aU, aV, ah, aW, E, ai, s, aj, ak, aX int32
	var aY, al, aZ, a0, a1, a2, f, am, a3 int32
	_, _, _, _, _, _ = as, aM, aN, aO, a0, a2
	F = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
	if G == 4000 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto j
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ap != 0 {
		f = t
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2579(m, 4)
	a = m.M
	if u != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	as = Fn1228(m, ar)
	a = m.M
	f = t
a:
	am = l0 + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a3 + -1
	return f
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ao, 16891482)
	a = m.M
	goto f
j:
	k = m.G0
	H = *(*int32)(unsafe.Add(a, uint32(g+788)))
	I = 8192
	if uint32(H+I) < uint32(k) {
		N = 0
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if an != 0 {
		K = 1
		L = H
		goto m
	}
	Fn4007(m, g)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(g+788)))
	K = base.B2i32(uint32(k) <= uint32(J+I))
	L = J
m:
	N = K & base.B2i32(uint32(L+-16384) <= uint32(k))
l:
	m.G0 = k
	if N == 0 {
		goto f
	}
	goto e
k:
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at != 0 {
		f = t
		goto a
	}
	O = l0 + 88
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
	if P == 4000 {
		goto n
	}
	au = Fn5331(m)
	a = m.M
	av = Fn4006(m, au, 1)
	a = m.M
	if av == 0 {
		goto o
	}
n:
	Fn95(m, l0)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aw != 0 {
		h = 0
		goto b
	}
	Q = l0 + 8
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	v = Fn191(m, l0)
	a = m.M
	if v == 0 {
		goto g
	}
	ay = Fn70(m, l0, 22)
	a = m.M
	if ay == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if az == 0 {
		h = v
		goto b
	}
	aA = Fn4469(m)
	a = m.M
	if aA == 0 {
		h = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	h = 0
b:
	R = l0 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aB + -1
	if h != 0 {
		goto q
	}
	j = u
	ac = aq
	b = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac
	aL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto s
	}
	aM = Fn4493(m)
	a = m.M
	c = 0
c:
	if c == 0 {
		goto t
	}
	if b < 1 {
		goto h
	}
	ad = b & 3
	if uint32(b) < 4 {
		ai = 0
		goto u
	}
	ae = 0
	af = ae
	d = ae
v:
	p = 4
	q = c + p
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	r = j + d
	aQ = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(aP+d))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	aS = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(aR+d+p))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = 8
	aU = *(*int32)(unsafe.Add(a, uint32(r+ag)))
	*(*int32)(unsafe.Add(a, uint32(aT+d+ag))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = 12
	aW = *(*int32)(unsafe.Add(a, uint32(r+ah)))
	*(*int32)(unsafe.Add(a, uint32(aV+d+ah))) = aW
	E = af + p
	if b&2147483644 != E {
		af = E
		d = d + 16
		goto v
	}
	if ad == 0 {
		goto h
	}
	ai = E
u:
	s = ai << 2
	aj = ad
w:
	ak = 4
	aX = *(*int32)(unsafe.Add(a, uint32(c+ak)))
	aY = *(*int32)(unsafe.Add(a, uint32(j+s)))
	*(*int32)(unsafe.Add(a, uint32(aX+s))) = aY
	al = aj + -1
	if al != 0 {
		s = s + ak
		aj = al
		goto w
	}
h:
	Fn2582(m, j)
	a = m.M
	f = c
	goto a
t:
	Fn2582(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = Fn1228(m, a1)
	a = m.M
	f = c
	goto a
x:
	Fn2582(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = Fn1228(m, aZ)
	a = m.M
	f = 0
	goto a
q:
	l = 0
	w = l
	S = h
	x = l
	y = l
	z = l
	A = 1
	n = u
y:
	if x == A {
		goto z
	}
	o = n
	U = A
A:
	*(*int32)(unsafe.Add(a, uint32(o+w))) = S
	V = 8
	W = 1
	X = x + W
	aC = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	Y = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + W
	if Z == 4000 {
		goto B
	}
	aD = Fn5331(m)
	a = m.M
	aE = Fn4006(m, aD, 1)
	a = m.M
	if aE == 0 {
		goto C
	}
B:
	Fn95(m, l0)
	a = m.M
C:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		i = 0
		goto d
	}
	aa = l0 + 8
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	B = Fn191(m, l0)
	a = m.M
	if B == 0 {
		goto i
	}
	aH = Fn70(m, l0, 22)
	a = m.M
	if aH == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI == 0 {
		i = B
		goto d
	}
	aJ = Fn4469(m)
	a = m.M
	if aJ == 0 {
		i = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
D:
	i = 0
d:
	ab = l0 + 88
	aK = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK + -1
	if i != 0 {
		w = w + 4
		S = i
		x = X
		y = y + 2
		z = z + V
		A = U
		n = o
		goto y
	}
	j = o
	ac = aC
	b = X
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax
	goto p
z:
	T = Fn2581(m, n, z)
	a = m.M
	if T == 0 {
		goto x
	}
	o = T
	U = y
	goto A
i:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG
	goto D
s:
	if b != 0 {
		goto E
	}
	C = 0
F:
	if !(uint32(C) < 4294967284) {
		aN = Fn4493(m)
		a = m.M
		c = 0
		goto c
	}
	D = C + 12
	e = Fn5197(m, aL, D)
	a = m.M
	if e != 0 {
		goto G
	}
	aO = Fn4493(m)
	a = m.M
	c = 0
	goto c
E:
	C = b<<2 + -4
	goto F
G:
	if D == 0 {
		goto H
	}
	base.MemoryFill(m, e, int32(0), D)
H:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	c = e
	goto c
}
func Fn360(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, g, i, F, G, ar, H, I, J, K, as, t, at, au, u int32
	var av, aw, ax, L, N, ay, az, aA, O, P, Q, aB, R, j, S, aC int32
	var k, v, T, w, x, y, z, l, U, n, V, W, X, Y, aD, Z int32
	var aa, aE, aF, aG, ab, ac, ad, aH, ae, o, af, aI, h, ag, b, aJ int32
	var aK, A, aL, B, e, aM, c, ah, ai, aj, d, p, q, aN, r, aO int32
	var aP, aQ, aR, ak, aS, aT, al, aU, C, am, s, an, ao, aV, aW, ap int32
	var aX, aY, aZ, a0, f, aq, a1 int32
	_, _, _, _, _, _ = aw, aK, aL, aM, aY, a0
	D = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E == 4000 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto j
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if at != 0 {
		f = t
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2579(m, 4)
	a = m.M
	if u != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = Fn1228(m, av)
	a = m.M
	f = t
a:
	aq = l0 + 88
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a1 + -1
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, as, 16891482)
	a = m.M
	goto d
j:
	i = m.G0
	F = *(*int32)(unsafe.Add(a, uint32(g+788)))
	G = 8192
	if uint32(F+G) < uint32(i) {
		K = 0
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if ar != 0 {
		I = 1
		J = F
		goto m
	}
	Fn4007(m, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g+788)))
	I = base.B2i32(uint32(i) <= uint32(H+G))
	J = H
m:
	K = I & base.B2i32(uint32(J+-16384) <= uint32(i))
l:
	m.G0 = i
	if K == 0 {
		goto d
	}
	goto c
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ax != 0 {
		f = t
		goto a
	}
	L = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	if N == 4000 {
		goto n
	}
	ay = Fn5331(m)
	a = m.M
	az = Fn4006(m, ay, 1)
	a = m.M
	if az == 0 {
		goto o
	}
n:
	Fn95(m, l0)
	a = m.M
o:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aA != 0 {
		goto e
	}
	O = l0 + 8
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = Fn70(m, l0, 23)
	a = m.M
	if Q != 0 {
		j = Q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	aB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aB != 0 {
		goto e
	}
	R = Fn70(m, l0, 52)
	a = m.M
	if R != 0 {
		j = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P
e:
	j = 0
f:
	S = l0 + 88
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + -1
	if j != 0 {
		goto p
	}
	h = u
	ag = au
	b = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ag
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto r
	}
	aK = Fn4493(m)
	a = m.M
	c = 0
b:
	if c == 0 {
		goto s
	}
	if b < 1 {
		goto g
	}
	ah = b & 3
	if uint32(b) < 4 {
		am = 0
		goto t
	}
	ai = 0
	aj = ai
	d = ai
u:
	p = 4
	q = c + p
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	r = h + d
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(aN+d))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	aQ = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(aP+d+p))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = 8
	aS = *(*int32)(unsafe.Add(a, uint32(r+ak)))
	*(*int32)(unsafe.Add(a, uint32(aR+d+ak))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	al = 12
	aU = *(*int32)(unsafe.Add(a, uint32(r+al)))
	*(*int32)(unsafe.Add(a, uint32(aT+d+al))) = aU
	C = aj + p
	if b&2147483644 != C {
		aj = C
		d = d + 16
		goto u
	}
	if ah == 0 {
		goto g
	}
	am = C
t:
	s = am << 2
	an = ah
v:
	ao = 4
	aV = *(*int32)(unsafe.Add(a, uint32(c+ao)))
	aW = *(*int32)(unsafe.Add(a, uint32(h+s)))
	*(*int32)(unsafe.Add(a, uint32(aV+s))) = aW
	ap = an + -1
	if ap != 0 {
		s = s + ao
		an = ap
		goto v
	}
g:
	Fn2582(m, h)
	a = m.M
	f = c
	goto a
s:
	Fn2582(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = Fn1228(m, aZ)
	a = m.M
	f = c
	goto a
w:
	Fn2582(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = Fn1228(m, aX)
	a = m.M
	f = 0
	goto a
p:
	k = 0
	v = k
	T = j
	w = k
	x = k
	y = k
	z = 1
	l = u
x:
	if w == z {
		goto y
	}
	n = l
	V = z
z:
	*(*int32)(unsafe.Add(a, uint32(n+v))) = T
	W = 8
	X = 1
	Y = w + X
	aD = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	Z = l0 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + X
	if aa == 4000 {
		goto A
	}
	aE = Fn5331(m)
	a = m.M
	aF = Fn4006(m, aE, 1)
	a = m.M
	if aF == 0 {
		goto B
	}
A:
	Fn95(m, l0)
	a = m.M
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		goto h
	}
	ab = l0 + 8
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = Fn70(m, l0, 23)
	a = m.M
	if ad != 0 {
		o = ad
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH != 0 {
		goto h
	}
	ae = Fn70(m, l0, 52)
	a = m.M
	if ae != 0 {
		o = ae
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac
h:
	o = 0
i:
	af = l0 + 88
	aI = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aI + -1
	if o != 0 {
		v = v + 4
		T = o
		w = Y
		x = x + 2
		y = y + W
		z = V
		l = n
		goto x
	}
	h = n
	ag = aD
	b = Y
	goto q
y:
	U = Fn2581(m, l, y)
	a = m.M
	if U == 0 {
		goto w
	}
	n = U
	V = x
	goto z
r:
	if b != 0 {
		goto C
	}
	A = 0
D:
	if !(uint32(A) < 4294967284) {
		aL = Fn4493(m)
		a = m.M
		c = 0
		goto b
	}
	B = A + 12
	e = Fn5197(m, aJ, B)
	a = m.M
	if e != 0 {
		goto E
	}
	aM = Fn4493(m)
	a = m.M
	c = 0
	goto b
C:
	A = b<<2 + -4
	goto D
E:
	if B == 0 {
		goto F
	}
	base.MemoryFill(m, e, int32(0), B)
F:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	c = e
	goto b
}
func Fn380(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, i, k, L, N, az, O, P, Q, R, aA, t, aB, aC, u int32
	var aD, aE, aF, S, T, aG, aH, U, aI, V, v, W, aJ, aK, aL, aM int32
	var aN, w, aO, aP, aQ, X, aR, Y, aS, aT, aU, aV, x, aW, aX, c int32
	var Z, aY, l, y, aa, z, A, B, C, n, ab, o, ac, ad, ae, af int32
	var aZ, ag, ah, a0, a1, ai, a2, aj, D, ak, a3, a4, a5, a6, a7, E int32
	var a8, a9, ba, al, bb, am, bc, bd, be, bf, F, bg, bh, d, an, bi int32
	var j, ao, b, bj, bk, G, bl, H, g, bm, e, ap, aq, ar, f, p int32
	var q, bn, r, bo, bp, bq, br, as, bs, bt, at, bu, I, au, s, av int32
	var aw, bv, bw, ax, bx, by, bz, bA, h, ay, bB int32
	_, _, _, _, _, _ = aE, bk, bl, bm, by, bA
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto p
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	t = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aB != 0 {
		h = t
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2579(m, 4)
	a = m.M
	if u != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = Fn1228(m, aD)
	a = m.M
	h = t
c:
	ay = l0 + 88
	bB = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bB + -1
	return h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aA, 16891482)
	a = m.M
	goto j
p:
	k = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(i+788)))
	N = 8192
	if uint32(L+N) < uint32(k) {
		R = 0
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if az != 0 {
		P = 1
		Q = L
		goto s
	}
	Fn4007(m, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i+788)))
	P = base.B2i32(uint32(k) <= uint32(O+N))
	Q = O
s:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(k))
r:
	m.G0 = k
	if R == 0 {
		goto j
	}
	goto i
q:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		h = t
		goto c
	}
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto t
	}
	aG = Fn5331(m)
	a = m.M
	aH = Fn4006(m, aG, 1)
	a = m.M
	if aH == 0 {
		goto u
	}
t:
	Fn95(m, l0)
	a = m.M
u:
	U = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI != 0 {
		c = U
		goto a
	}
	V = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	W = Fn395(m, l0)
	a = m.M
	if W == 0 {
		goto k
	}
	aJ = Fn374(m, l0)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK != 0 {
		goto l
	}
	aL = Fn70(m, l0, 12)
	a = m.M
	if aL == 0 {
		goto k
	}
	aM = Fn70(m, l0, 57)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN != 0 {
		goto l
	}
	w = Fn117(m, l0, W, aJ, aM)
	a = m.M
	if w == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO == 0 {
		c = w
		goto a
	}
v:
	aP = Fn4469(m)
	a = m.M
	if aP == 0 {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	c = 0
a:
	Z = l0 + 88
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aY + -1
	if c != 0 {
		goto w
	}
	j = u
	ao = aC
	b = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ao
	bj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto y
	}
	bk = Fn4493(m)
	a = m.M
	e = 0
g:
	if e == 0 {
		goto z
	}
	if b < 1 {
		goto m
	}
	ap = b & 3
	if uint32(b) < 4 {
		au = 0
		goto A
	}
	aq = 0
	ar = aq
	f = aq
B:
	p = 4
	q = e + p
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	r = j + f
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(bn+f))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	bq = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(bp+f+p))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	as = 8
	bs = *(*int32)(unsafe.Add(a, uint32(r+as)))
	*(*int32)(unsafe.Add(a, uint32(br+f+as))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	at = 12
	bu = *(*int32)(unsafe.Add(a, uint32(r+at)))
	*(*int32)(unsafe.Add(a, uint32(bt+f+at))) = bu
	I = ar + p
	if b&2147483644 != I {
		ar = I
		f = f + 16
		goto B
	}
	if ap == 0 {
		goto m
	}
	au = I
A:
	s = au << 2
	av = ap
C:
	aw = 4
	bv = *(*int32)(unsafe.Add(a, uint32(e+aw)))
	bw = *(*int32)(unsafe.Add(a, uint32(j+s)))
	*(*int32)(unsafe.Add(a, uint32(bv+s))) = bw
	ax = av + -1
	if ax != 0 {
		s = s + aw
		av = ax
		goto C
	}
m:
	Fn2582(m, j)
	a = m.M
	h = e
	goto c
z:
	Fn2582(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = Fn1228(m, bz)
	a = m.M
	h = e
	goto c
D:
	Fn2582(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bx = *(*int32)(unsafe.Add(a, _consts[0]))
	by = Fn1228(m, bx)
	a = m.M
	h = 0
	goto c
w:
	l = 0
	y = l
	aa = c
	z = l
	A = l
	B = l
	C = 1
	n = u
E:
	if z == C {
		goto F
	}
	o = n
	ac = C
G:
	*(*int32)(unsafe.Add(a, uint32(o+y))) = aa
	ad = 8
	ae = 1
	af = z + ae
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+ad)))
	ag = l0 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + ae
	if ah == 4000 {
		goto H
	}
	a0 = Fn5331(m)
	a = m.M
	a1 = Fn4006(m, a0, 1)
	a = m.M
	if a1 == 0 {
		goto I
	}
H:
	Fn95(m, l0)
	a = m.M
I:
	ai = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 != 0 {
		d = ai
		goto b
	}
	aj = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = Fn395(m, l0)
	a = m.M
	if ak == 0 {
		goto n
	}
	a3 = Fn374(m, l0)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		goto o
	}
	a5 = Fn70(m, l0, 12)
	a = m.M
	if a5 == 0 {
		goto n
	}
	a6 = Fn70(m, l0, 57)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 != 0 {
		goto o
	}
	E = Fn117(m, l0, ak, a3, a6)
	a = m.M
	if E == 0 {
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 == 0 {
		d = E
		goto b
	}
J:
	a9 = Fn4469(m)
	a = m.M
	if a9 == 0 {
		d = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
h:
	d = 0
b:
	an = l0 + 88
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bi + -1
	if d != 0 {
		y = y + 4
		aa = d
		z = af
		A = A + 2
		B = B + ad
		C = ac
		n = o
		goto E
	}
	j = o
	ao = aZ
	b = af
	goto x
k:
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		c = U
		goto a
	}
	X = Fn395(m, l0)
	a = m.M
	if X == 0 {
		goto d
	}
	aR = Fn374(m, l0)
	a = m.M
	Y = l0 + 60
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aS != 0 {
		goto d
	}
	aT = Fn70(m, l0, 57)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aU != 0 {
		goto d
	}
	aV = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if aV == 0 {
		goto d
	}
	x = Fn117(m, l0, X, aR, aT)
	a = m.M
	if x == 0 {
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aW == 0 {
		c = x
		goto a
	}
K:
	aX = Fn4469(m)
	a = m.M
	if aX == 0 {
		c = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto f
F:
	ab = Fn2581(m, n, B)
	a = m.M
	if ab == 0 {
		goto D
	}
	o = ab
	ac = A
	goto G
n:
	*(*int32)(unsafe.Add(a, uint32(aj))) = D
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba != 0 {
		d = ai
		goto b
	}
	al = Fn395(m, l0)
	a = m.M
	if al == 0 {
		goto e
	}
	bb = Fn374(m, l0)
	a = m.M
	am = l0 + 60
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	if bc != 0 {
		goto e
	}
	bd = Fn70(m, l0, 57)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if be != 0 {
		goto e
	}
	bf = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if bf == 0 {
		goto e
	}
	F = Fn117(m, l0, al, bb, bd)
	a = m.M
	if F == 0 {
		goto L
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg == 0 {
		d = F
		goto b
	}
L:
	bh = Fn4469(m)
	a = m.M
	if bh == 0 {
		d = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	goto h
y:
	if b != 0 {
		goto M
	}
	G = 0
N:
	if !(uint32(G) < 4294967284) {
		bl = Fn4493(m)
		a = m.M
		e = 0
		goto g
	}
	H = G + 12
	g = Fn5197(m, bj, H)
	a = m.M
	if g != 0 {
		goto O
	}
	bm = Fn4493(m)
	a = m.M
	e = 0
	goto g
M:
	G = b<<2 + -4
	goto N
O:
	if H == 0 {
		goto P
	}
	base.MemoryFill(m, g, int32(0), H)
P:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	e = g
	goto g
}
func Fn382(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, i, k, L, N, ax, O, P, Q, R, ay, t, az, aA, u int32
	var aB, aC, aD, S, T, aE, aF, U, aG, V, v, W, aH, aI, aJ, w int32
	var aK, aL, aM, X, aN, aO, aP, x, aQ, aR, c, Y, aS, l, y, Z int32
	var z, A, B, C, n, aa, o, ab, ac, ad, ae, aT, af, ag, aU, aV int32
	var ah, aW, ai, D, aj, aX, aY, aZ, E, a0, a1, a2, ak, a3, a4, a5 int32
	var F, a6, a7, d, al, a8, j, am, b, a9, ba, G, bb, H, g, bc int32
	var e, an, ao, ap, f, p, q, bd, r, be, bf, bg, bh, aq, bi, bj int32
	var ar, bk, I, as, s, at, au, bl, bm, av, bn, bo, bp, bq, h, aw int32
	var br int32
	_, _, _, _, _, _ = aC, ba, bb, bc, bo, bq
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	t = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if az != 0 {
		h = t
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2579(m, 4)
	a = m.M
	if u != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = Fn1228(m, aB)
	a = m.M
	h = t
c:
	aw = l0 + 88
	br = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = br + -1
	return h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, ay, 16891482)
	a = m.M
	goto j
n:
	k = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(i+788)))
	N = 8192
	if uint32(L+N) < uint32(k) {
		R = 0
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if ax != 0 {
		P = 1
		Q = L
		goto q
	}
	Fn4007(m, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i+788)))
	P = base.B2i32(uint32(k) <= uint32(O+N))
	Q = O
q:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(k))
p:
	m.G0 = k
	if R == 0 {
		goto j
	}
	goto i
o:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		h = t
		goto c
	}
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto r
	}
	aE = Fn5331(m)
	a = m.M
	aF = Fn4006(m, aE, 1)
	a = m.M
	if aF == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	U = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aG != 0 {
		c = U
		goto a
	}
	V = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	W = Fn395(m, l0)
	a = m.M
	if W == 0 {
		goto k
	}
	aH = Fn70(m, l0, 12)
	a = m.M
	if aH == 0 {
		goto k
	}
	aI = Fn70(m, l0, 57)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aJ == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
d:
	c = 0
a:
	Y = l0 + 88
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS + -1
	if c != 0 {
		goto u
	}
	j = u
	am = aA
	b = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = am
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto w
	}
	ba = Fn4493(m)
	a = m.M
	e = 0
e:
	if e == 0 {
		goto x
	}
	if b < 1 {
		goto l
	}
	an = b & 3
	if uint32(b) < 4 {
		as = 0
		goto y
	}
	ao = 0
	ap = ao
	f = ao
z:
	p = 4
	q = e + p
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	r = j + f
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(bd+f))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	bg = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(bf+f+p))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = 8
	bi = *(*int32)(unsafe.Add(a, uint32(r+aq)))
	*(*int32)(unsafe.Add(a, uint32(bh+f+aq))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	ar = 12
	bk = *(*int32)(unsafe.Add(a, uint32(r+ar)))
	*(*int32)(unsafe.Add(a, uint32(bj+f+ar))) = bk
	I = ap + p
	if b&2147483644 != I {
		ap = I
		f = f + 16
		goto z
	}
	if an == 0 {
		goto l
	}
	as = I
y:
	s = as << 2
	at = an
A:
	au = 4
	bl = *(*int32)(unsafe.Add(a, uint32(e+au)))
	bm = *(*int32)(unsafe.Add(a, uint32(j+s)))
	*(*int32)(unsafe.Add(a, uint32(bl+s))) = bm
	av = at + -1
	if av != 0 {
		s = s + au
		at = av
		goto A
	}
l:
	Fn2582(m, j)
	a = m.M
	h = e
	goto c
x:
	Fn2582(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	bq = Fn1228(m, bp)
	a = m.M
	h = e
	goto c
B:
	Fn2582(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = Fn1228(m, bn)
	a = m.M
	h = 0
	goto c
u:
	l = 0
	y = l
	Z = c
	z = l
	A = l
	B = l
	C = 1
	n = u
C:
	if z == C {
		goto D
	}
	o = n
	ab = C
E:
	*(*int32)(unsafe.Add(a, uint32(o+y))) = Z
	ac = 8
	ad = 1
	ae = z + ad
	aT = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	af = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag + ad
	if ag == 4000 {
		goto F
	}
	aU = Fn5331(m)
	a = m.M
	aV = Fn4006(m, aU, 1)
	a = m.M
	if aV == 0 {
		goto G
	}
F:
	Fn95(m, l0)
	a = m.M
G:
	ah = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aW != 0 {
		d = ah
		goto b
	}
	ai = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = Fn395(m, l0)
	a = m.M
	if aj == 0 {
		goto m
	}
	aX = Fn70(m, l0, 12)
	a = m.M
	if aX == 0 {
		goto m
	}
	aY = Fn70(m, l0, 57)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
f:
	d = 0
b:
	al = l0 + 88
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a8 + -1
	if d != 0 {
		y = y + 4
		Z = d
		z = ae
		A = A + 2
		B = B + ac
		C = ab
		n = o
		goto C
	}
	j = o
	am = aT
	b = ae
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM != 0 {
		c = U
		goto a
	}
	X = Fn395(m, l0)
	a = m.M
	if X == 0 {
		goto g
	}
	aN = Fn70(m, l0, 57)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO != 0 {
		goto g
	}
	aP = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if aP == 0 {
		goto g
	}
	x = Fn118(m, l0, X, aN)
	a = m.M
	if x == 0 {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ == 0 {
		c = x
		goto a
	}
I:
	aR = Fn4469(m)
	a = m.M
	if aR == 0 {
		c = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
t:
	w = Fn118(m, l0, W, aI)
	a = m.M
	if w == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK == 0 {
		c = w
		goto a
	}
J:
	aL = Fn4469(m)
	a = m.M
	if aL == 0 {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto d
D:
	aa = Fn2581(m, n, B)
	a = m.M
	if aa == 0 {
		goto B
	}
	o = aa
	ab = A
	goto E
m:
	*(*int32)(unsafe.Add(a, uint32(ai))) = D
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 != 0 {
		d = ah
		goto b
	}
	ak = Fn395(m, l0)
	a = m.M
	if ak == 0 {
		goto h
	}
	a3 = Fn70(m, l0, 57)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		goto h
	}
	a5 = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if a5 == 0 {
		goto h
	}
	F = Fn118(m, l0, ak, a3)
	a = m.M
	if F == 0 {
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 == 0 {
		d = F
		goto b
	}
K:
	a7 = Fn4469(m)
	a = m.M
	if a7 == 0 {
		d = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
H:
	E = Fn118(m, l0, aj, aY)
	a = m.M
	if E == 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 == 0 {
		d = E
		goto b
	}
L:
	a1 = Fn4469(m)
	a = m.M
	if a1 == 0 {
		d = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	goto f
w:
	if b != 0 {
		goto M
	}
	G = 0
N:
	if !(uint32(G) < 4294967284) {
		bb = Fn4493(m)
		a = m.M
		e = 0
		goto e
	}
	H = G + 12
	g = Fn5197(m, a9, H)
	a = m.M
	if g != 0 {
		goto O
	}
	bc = Fn4493(m)
	a = m.M
	e = 0
	goto e
M:
	G = b<<2 + -4
	goto N
O:
	if H == 0 {
		goto P
	}
	base.MemoryFill(m, g, int32(0), H)
P:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	e = g
	goto e
}
func Fn388(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, i, k, L, N, aB, O, P, Q, R, aC, t, aD, aE, u int32
	var aF, aG, aH, S, T, aI, aJ, U, aK, V, v, W, X, aL, aM, aN int32
	var w, aO, aP, aQ, Y, Z, aR, aS, aT, x, aU, aV, c, aa, aW, l int32
	var y, ab, z, A, B, C, n, ac, o, ad, ae, af, ag, aX, ah, ai int32
	var aY, aZ, aj, a0, ak, D, al, am, a1, a2, a3, E, a4, a5, a6, an int32
	var ao, a7, a8, a9, F, ba, bb, d, ap, bc, j, aq, b, bd, be, G int32
	var bf, H, g, bg, e, ar, as, at, f, p, q, bh, r, bi, bj, bk int32
	var bl, au, bm, bn, av, bo, I, aw, s, ax, ay, bp, bq, az, br, bs int32
	var bt, bu, h, aA, bv int32
	_, _, _, _, _, _ = aG, be, bf, bg, bs, bu
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	t = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		h = t
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn2579(m, 4)
	a = m.M
	if u != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = Fn1228(m, aF)
	a = m.M
	h = t
c:
	aA = l0 + 88
	bv = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bv + -1
	return h
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aC, 16891482)
	a = m.M
	goto l
n:
	k = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(i+788)))
	N = 8192
	if uint32(L+N) < uint32(k) {
		R = 0
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aB != 0 {
		P = 1
		Q = L
		goto q
	}
	Fn4007(m, i)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i+788)))
	P = base.B2i32(uint32(k) <= uint32(O+N))
	Q = O
q:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(k))
p:
	m.G0 = k
	if R == 0 {
		goto l
	}
	goto k
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aH != 0 {
		h = t
		goto c
	}
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto r
	}
	aI = Fn5331(m)
	a = m.M
	aJ = Fn4006(m, aI, 1)
	a = m.M
	if aJ == 0 {
		goto s
	}
r:
	Fn95(m, l0)
	a = m.M
s:
	U = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aK != 0 {
		c = U
		goto a
	}
	V = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	W = Fn395(m, l0)
	a = m.M
	if W == 0 {
		goto f
	}
	X = Fn374(m, l0)
	a = m.M
	if X == 0 {
		goto f
	}
	aL = Fn70(m, l0, 12)
	a = m.M
	if aL == 0 {
		goto f
	}
	aM = Fn70(m, l0, 57)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aN == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
g:
	c = 0
a:
	aa = l0 + 88
	aW = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW + -1
	if c != 0 {
		goto u
	}
	j = u
	aq = aE
	b = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aq
	bd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto w
	}
	be = Fn4493(m)
	a = m.M
	e = 0
h:
	if e == 0 {
		goto x
	}
	if b < 1 {
		goto m
	}
	ar = b & 3
	if uint32(b) < 4 {
		aw = 0
		goto y
	}
	as = 0
	at = as
	f = as
z:
	p = 4
	q = e + p
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	r = j + f
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(bh+f))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(bj+f+p))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	au = 8
	bm = *(*int32)(unsafe.Add(a, uint32(r+au)))
	*(*int32)(unsafe.Add(a, uint32(bl+f+au))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	av = 12
	bo = *(*int32)(unsafe.Add(a, uint32(r+av)))
	*(*int32)(unsafe.Add(a, uint32(bn+f+av))) = bo
	I = at + p
	if b&2147483644 != I {
		at = I
		f = f + 16
		goto z
	}
	if ar == 0 {
		goto m
	}
	aw = I
y:
	s = aw << 2
	ax = ar
A:
	ay = 4
	bp = *(*int32)(unsafe.Add(a, uint32(e+ay)))
	bq = *(*int32)(unsafe.Add(a, uint32(j+s)))
	*(*int32)(unsafe.Add(a, uint32(bp+s))) = bq
	az = ax + -1
	if az != 0 {
		s = s + ay
		ax = az
		goto A
	}
m:
	Fn2582(m, j)
	a = m.M
	h = e
	goto c
x:
	Fn2582(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = Fn1228(m, bt)
	a = m.M
	h = e
	goto c
B:
	Fn2582(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = Fn1228(m, br)
	a = m.M
	h = 0
	goto c
u:
	l = 0
	y = l
	ab = c
	z = l
	A = l
	B = l
	C = 1
	n = u
C:
	if z == C {
		goto D
	}
	o = n
	ad = C
E:
	*(*int32)(unsafe.Add(a, uint32(o+y))) = ab
	ae = 8
	af = 1
	ag = z + af
	aX = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	ah = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + af
	if ai == 4000 {
		goto F
	}
	aY = Fn5331(m)
	a = m.M
	aZ = Fn4006(m, aY, 1)
	a = m.M
	if aZ == 0 {
		goto G
	}
F:
	Fn95(m, l0)
	a = m.M
G:
	aj = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		d = aj
		goto b
	}
	ak = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = Fn395(m, l0)
	a = m.M
	if al == 0 {
		goto i
	}
	am = Fn374(m, l0)
	a = m.M
	if am == 0 {
		goto i
	}
	a1 = Fn70(m, l0, 12)
	a = m.M
	if a1 == 0 {
		goto i
	}
	a2 = Fn70(m, l0, 57)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
j:
	d = 0
b:
	ap = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bc + -1
	if d != 0 {
		y = y + 4
		ab = d
		z = ag
		A = A + 2
		B = B + ae
		C = ad
		n = o
		goto C
	}
	j = o
	aq = aX
	b = ag
	goto v
f:
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ != 0 {
		c = U
		goto a
	}
	Y = Fn395(m, l0)
	a = m.M
	if Y == 0 {
		goto d
	}
	Z = Fn374(m, l0)
	a = m.M
	if Z == 0 {
		goto d
	}
	aR = Fn70(m, l0, 57)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		goto d
	}
	aT = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if aT == 0 {
		goto d
	}
	x = Fn117(m, l0, Y, Z, aR)
	a = m.M
	if x == 0 {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		c = x
		goto a
	}
I:
	aV = Fn4469(m)
	a = m.M
	if aV == 0 {
		c = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
t:
	w = Fn117(m, l0, W, X, aM)
	a = m.M
	if w == 0 {
		goto J
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aO == 0 {
		c = w
		goto a
	}
J:
	aP = Fn4469(m)
	a = m.M
	if aP == 0 {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	goto g
D:
	ac = Fn2581(m, n, B)
	a = m.M
	if ac == 0 {
		goto B
	}
	o = ac
	ad = A
	goto E
i:
	*(*int32)(unsafe.Add(a, uint32(ak))) = D
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 != 0 {
		d = aj
		goto b
	}
	an = Fn395(m, l0)
	a = m.M
	if an == 0 {
		goto e
	}
	ao = Fn374(m, l0)
	a = m.M
	if ao == 0 {
		goto e
	}
	a7 = Fn70(m, l0, 57)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 != 0 {
		goto e
	}
	a9 = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if a9 == 0 {
		goto e
	}
	F = Fn117(m, l0, an, ao, a7)
	a = m.M
	if F == 0 {
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba == 0 {
		d = F
		goto b
	}
K:
	bb = Fn4469(m)
	a = m.M
	if bb == 0 {
		d = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto j
H:
	E = Fn117(m, l0, al, am, a2)
	a = m.M
	if E == 0 {
		goto L
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 == 0 {
		d = E
		goto b
	}
L:
	a5 = Fn4469(m)
	a = m.M
	if a5 == 0 {
		d = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	goto j
w:
	if b != 0 {
		goto M
	}
	G = 0
N:
	if !(uint32(G) < 4294967284) {
		bf = Fn4493(m)
		a = m.M
		e = 0
		goto h
	}
	H = G + 12
	g = Fn5197(m, bd, H)
	a = m.M
	if g != 0 {
		goto O
	}
	bg = Fn4493(m)
	a = m.M
	e = 0
	goto h
M:
	G = b<<2 + -4
	goto N
O:
	if H == 0 {
		goto P
	}
	base.MemoryFill(m, g, int32(0), H)
P:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	e = g
	goto h
}
func Fn442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, T, aO, w, U, aP, aQ, aR, aS, aT, o, H, aU, V, W, x int32
	var y, p, z, X, Y, A, B, C, I, Z, aa, ab, ac, ad, e, f int32
	var ae, af, aV, aW, ag, q, aX, aY, aZ, d, a0, D, a1, E, a2, F int32
	var a3, J, h, ah, ai, aj, ak, K, al, am, an, L, ao, ap, a4, r int32
	var i, a5, a6, a7, a8, a9, aq, s, ba, bb, bc, G, bd, be, N, bf int32
	var ar, bg, bh, bi, as, t, bj, bk, bl, c, b, at, au, bm, av, O int32
	var aw, ax, P, ay, az, bn, bo, aA, aB, bp, aC, bq, Q, aD, aE, aF int32
	var aG, br, bs, bt, bu, bv, bw, g, aH, bx, aI, u, R, j, k, by int32
	var v, l, aJ, bz, aK, aL, n, bA, aM, aN int32
	_, _, _, _, _, _, _, _ = aT, aV, aZ, a8, bc, bh, bl, br
	S = 4
	T = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	aO = m.G0
	w = aO - 16
	m.G0 = w
	U = *(*int32)(unsafe.Add(a, uint32(T+S)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if aP&8 != 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	aT = Fn4454(m, aS, 16920993, w)
	a = m.M
	o = aR
m:
	m.G0 = w + 16
	if o == 0 {
		aM = 0
		goto g
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[5]))))
	if aU&3 != 0 {
		goto n
	}
	V = 1
	e = o
	f = H
	ae = V
	af = V
o:
	switch f + -34 {
	case 0, 5:
		goto p
	default:
	}
	aV = 0
	aW = m.G0
	ag = 16
	q = aW - ag
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q))) = 16938029
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 286
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	aZ = Fn4459(m, aX, aY, 16855515, q)
	a = m.M
	m.G0 = q + ag
	return 0
g:
	return aM
l:
	o = T + 16
	goto m
n:
	W = 0
	x = o
	y = H
	p = W
	z = W
h:
	X = 1
	switch y&223 + -66 {
	case 0:
		A = X
		B = p
		goto i
	default:
	case 16:
		goto q
	case 19:
		Y = p
		goto j
	}
	Z = p
	aa = x
	ab = y
	ac = z
r:
	ad = 0
	e = aa
	f = ab
	ae = base.B2i32(ac == ad)
	af = base.B2i32(Z == ad)
	goto o
i:
	C = x + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if A == 0 {
		x = C
		y = I
		p = B
		z = A
		goto h
	}
	if B == 0 {
		x = C
		y = I
		p = B
		z = A
		goto h
	}
	Z = 1
	aa = C
	ab = I
	ac = X
	goto r
j:
	A = z
	B = Y
	goto i
q:
	Y = 1
	goto j
p:
	d = e + 1
	if d&3 == 0 {
		h = d
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a0 != 0 {
		goto s
	}
	i = d - d
t:
	if !(-1 < i) {
		a5 = 0
		a6 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, a6, 16876412)
		a = m.M
		return a5
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(e+i))))
	if f == a7 {
		goto u
	}
	a8 = 0
	a9 = m.G0
	aq = 16
	s = a9 - aq
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s))) = 16938029
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 303
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	bc = Fn4459(m, ba, bb, 16855515, s)
	a = m.M
	m.G0 = s + aq
	return 0
b:
	i = r - d
	goto t
a:
	ah = h + -5
	ai = h + -4
v:
	aj = 4
	ak = ah + aj
	K = ai + aj
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	am = -2139062144
	if (16843008-al|al)&am == am {
		ah = ak
		ai = K
		goto v
	}
	an = ak
	L = K
w:
	ao = 1
	ap = an + ao
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a4 != 0 {
		an = ap
		L = L + ao
		goto w
	}
	r = ap
	goto b
s:
	D = e + 2
	if D&3 == 0 {
		h = D
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a1 == 0 {
		r = D
		goto b
	}
	aN = 3
	E = e + aN
	if E&aN == 0 {
		h = E
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a2 == 0 {
		r = E
		goto b
	}
	F = e + 4
	if F&3 == 0 {
		h = F
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a3 == 0 {
		r = F
		goto b
	}
	J = e + 5
	if J&3 != 0 {
		r = J
		goto b
	}
	h = J
	goto a
u:
	G = i + -1
	if uint32(G) < 4 {
		c = d
		b = G
		goto e
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if f != bd {
		c = d
		b = G
		goto e
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	if f != be {
		c = d
		b = G
		goto e
	}
	N = e + 3
	bf = int32(*(*int8)(unsafe.Add(a, uint32(N+i+-4))))
	if f != bf {
		goto x
	}
	ar = i + -5
	bg = int32(*(*int8)(unsafe.Add(a, uint32(N+ar))))
	if f == bg {
		c = N
		b = ar
		goto e
	}
x:
	bh = 0
	bi = m.G0
	as = 16
	t = bi - as
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t))) = 16938029
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 314
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	bl = Fn4459(m, bj, bk, 16855515, t)
	a = m.M
	m.G0 = t + as
	return 0
e:
	if af == 0 {
		O = 1
		goto y
	}
	at = 92
	au = Fn9533(m, c, at)
	a = m.M
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bm == at {
		goto z
	}
	av = 0
A:
	O = base.B2i32(av == 0)
y:
	if ae != 0 {
		goto B
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aw == 0 {
		goto k
	}
	ax = aw
	P = c + 1
C:
	if base.I32_extend8_s(ax) <= -1 {
		goto D
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ay == 0 {
		goto k
	}
	ax = ay
	P = P + 1
	goto C
z:
	av = au
	goto A
B:
	bA = Fn440(m, l0, O, c, b, l1)
	a = m.M
	aM = bA
	goto g
k:
	if O == 0 {
		goto E
	}
	if -1 < b {
		goto F
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bt, 16883995)
	a = m.M
	j = bs
c:
	return j
D:
	az = 0
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	bo = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aA = 16
	aB = *(*int32)(unsafe.Add(a, uint32(l1+aA)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bq = m.G0
	Q = bq - aA
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = az
	aD = -5
	if aB == aD {
		goto G
	}
	aE = aB + 1
H:
	aF = -5
	if aC == aF {
		goto I
	}
	aG = aC + 1
J:
	br = Fn89(m, l0, bn, bo, aE, bp, aG, 16808448, az)
	a = m.M
	m.G0 = Q + 16
	return 0
G:
	aE = aD
	goto H
I:
	aG = aF
	goto J
E:
	k = 0
	by = m.G0
	v = by - 16
	m.G0 = v
	l = Fn790(m, c, b, k, v+12, v+8)
	a = m.M
	if l == k {
		n = k
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aJ != 0 {
		goto K
	}
	n = l
d:
	m.G0 = v + 16
	return n
F:
	if c == 0 {
		goto L
	}
	if b == 1 {
		bu = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		j = bu*24 + 19690980
		goto c
	}
L:
	if b == 0 {
		j = 19690960
		goto c
	}
	if !(uint32(b) < 2147483631) {
		bv = 0
		bw = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bw, 16905618)
		a = m.M
		j = bv
		goto c
	}
	g = Fn2589(m, b+17)
	a = m.M
	if g == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < aH {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aH + 1
N:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(g+b+16))) = uint8(bx)
	u = g
O:
	if c == 0 {
		R = u
		goto f
	}
	if b == 0 {
		R = u
		goto f
	}
	base.MemoryCopy(m, u+16, c, b)
	j = u
	goto c
f:
	j = R
	goto c
M:
	aI = Fn4493(m)
	a = m.M
	if aI != 0 {
		u = aI
		goto O
	}
	R = 0
	goto f
K:
	bz = Fn441(m, l0, c, aJ, l1)
	a = m.M
	if !(bz <= -1) {
		n = l
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		n = k
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		n = k
		goto d
	}
	Fn2323(m, l)
	a = m.M
	n = k
	goto d
}
func Fn457(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, ba, n, bb, O, ak, al, P, o, h, am, an, ao, bc, ap, bd int32
	var be, bf, b, aq, ar, i, bg, x, as, at, y, bh, z, au, av, A int32
	var bi, B, aw, ax, ay, C, bj, az, j, c, d, bk, Q, X, bl, aA int32
	var aB, aC, Y, Z, R, p, q, S, aD, bm, aE, aF, aG, bn, aH, aa int32
	var aI, ab, D, E, r, bo, F, s, aJ, aK, aL, bp, aM, bq, br, bs int32
	var e, aN, aO, k, bt, G, aP, aQ, H, bu, I, aR, aS, J, bv, K int32
	var aT, aU, aV, L, bw, aW, l, f, g, bx, T, ac, by, aX, aY, aZ int32
	var ad, ae, U, t, u, V, a0, bz, a1, a2, a3, bA, a4, af, a5, ag int32
	var W, N, v, bB, ah, bC, bD, a6, bE, ai, bF, a7, aj, a8, a9, bG int32
	var bH, bI, bJ int32
	w = l0 + 8
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	n = l0 + 4
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	O = l0 + 32
	ak = l0 + 2748
	al = l0 + 2708
	P = l0 + 476
	o = ba
	h = bb
f:
	if h == o {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(am) < 2147483647 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 29
	D = o
	E = h
	r = -1
g:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(r&255<<2)+uint32(_consts[5]))))
	if bo&4 != 0 {
		o = D
		h = E
		goto f
	}
	if r != 95 {
		a9 = r
		goto q
	}
	F = D
	s = E
r:
	if s == F {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(aJ) < 2147483647 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 29
	W = F
	N = s
	v = -1
h:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(v&255<<2)+uint32(_consts[5]))))
	if bB&4 != 0 {
		o = W
		h = N
		goto f
	}
	if v == -1 {
		goto u
	}
	ah = N + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ah
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(ah) < uint32(bC) {
		goto v
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bD != v&255 {
		goto w
	}
	a6 = l0 + 476
	bE = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = bE + -1
u:
	ai = 0
	bF = m.G0
	a7 = 16
	aj = bF - a7
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ai
	a8 = -1
	Fn485(m, l0, 16870135, a8, a8, ai)
	a = m.M
	m.G0 = aj + a7
	a9 = ai
q:
	return a9
w:
	bI = *(*int32)(unsafe.Add(a, _consts[9]))
	bJ = Fn9480(m, bI)
	a = m.M
	Fn5228(m, bJ, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bG = *(*int32)(unsafe.Add(a, _consts[9]))
	bH = Fn9480(m, bG)
	a = m.M
	Fn5228(m, bH, 1, 16849211, 16846863, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ap = -1
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if bd != 10 {
		D = o
		E = h
		r = ap
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(ak)))
	bf = m.T0[be].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if bf == 0 {
		goto x
	}
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(al))) = b
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	i = ar - b
	if b&3 == aq {
		goto j
	}
	if i == 0 {
		goto j
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bg != 0 {
		goto y
	}
	p = b
	q = i
c:
	S = p
	aD = q
z:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bm != 0 {
		goto A
	}
	aF = S
B:
	if aF == 0 {
		o = ar
		h = b
		goto f
	}
	aG = 0
	bn = m.G0
	aH = 16
	aa = bn - aH
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aG
	aI = -1
	Fn485(m, l0, 16816814, aI, aI, aG)
	a = m.M
	m.G0 = aa + aH
x:
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	D = ab
	E = ab
	r = ap
	goto g
p:
	an = 1
	ao = h + an
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	*(*int32)(unsafe.Add(a, uint32(P))) = am + an
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	D = o
	E = ao
	r = bc
	goto g
i:
	aF = 0
	goto B
a:
	if j == 0 {
		goto i
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bk == 0 {
		Z = c
		R = d
		goto k
	}
	if uint32(d) < 4 {
		Z = c
		R = d
		goto k
	}
	Q = c
	X = d
C:
	bl = *(*int32)(unsafe.Add(a, uint32(Q)))
	aA = bl ^ 0
	aB = -2139062144
	if (16843008-aA|aA)&aB != aB {
		p = Q
		q = X
		goto c
	}
	aC = Q + 4
	Y = X + -4
	if 3 < uint32(Y) {
		Q = aC
		X = Y
		goto C
	}
	Z = aC
	R = Y
k:
	if R == 0 {
		goto i
	}
	p = Z
	q = R
	goto c
j:
	j = base.B2i32(i != aq)
	c = b
	d = i
	goto a
y:
	x = i + -1
	as = 0
	at = base.B2i32(x != as)
	y = b + 1
	if y&3 == as {
		j = at
		c = y
		d = x
		goto a
	}
	if x == 0 {
		j = at
		c = y
		d = x
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bh == 0 {
		p = y
		q = x
		goto c
	}
	z = i + -2
	au = 0
	av = base.B2i32(z != au)
	A = b + 2
	if A&3 == au {
		j = av
		c = A
		d = z
		goto a
	}
	if z == 0 {
		j = av
		c = A
		d = z
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bi == 0 {
		p = A
		q = z
		goto c
	}
	B = i + -3
	aw = 0
	ax = base.B2i32(B != aw)
	ay = 3
	C = b + ay
	if C&ay == aw {
		j = ax
		c = C
		d = B
		goto a
	}
	if B == 0 {
		j = ax
		c = C
		d = B
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bj == 0 {
		p = C
		q = B
		goto c
	}
	az = i + -4
	j = base.B2i32(az != 0)
	c = b + 4
	d = az
	goto a
A:
	aE = aD + -1
	if aE != 0 {
		S = S + 1
		aD = aE
		goto z
	}
	goto i
l:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	W = ag
	N = ag
	v = aM
	goto h
D:
	a3 = 0
	bA = m.G0
	a4 = 16
	af = bA - a4
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = a3
	a5 = -1
	Fn485(m, l0, 16816814, a5, a5, a3)
	a = m.M
	m.G0 = af + a4
	goto l
s:
	aM = -1
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	if bq != 10 {
		W = F
		N = s
		v = aM
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(ak)))
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if bs == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(al))) = e
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	k = aO - e
	if e&3 == aN {
		goto m
	}
	if k == 0 {
		goto m
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bt != 0 {
		goto E
	}
	t = e
	u = k
d:
	V = t
	a0 = u
F:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bz != 0 {
		goto G
	}
	a2 = V
H:
	if a2 == 0 {
		F = aO
		s = e
		goto r
	}
	goto D
t:
	aK = 1
	aL = s + aK
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	*(*int32)(unsafe.Add(a, uint32(P))) = aJ + aK
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = F
	N = aL
	v = bp
	goto h
e:
	a2 = 0
	goto H
b:
	if l == 0 {
		goto e
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bx == 0 {
		ae = f
		U = g
		goto n
	}
	if uint32(g) < 4 {
		ae = f
		U = g
		goto n
	}
	T = f
	ac = g
I:
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	aX = by ^ 0
	aY = -2139062144
	if (16843008-aX|aX)&aY != aY {
		t = T
		u = ac
		goto d
	}
	aZ = T + 4
	ad = ac + -4
	if 3 < uint32(ad) {
		T = aZ
		ac = ad
		goto I
	}
	ae = aZ
	U = ad
n:
	if U == 0 {
		goto e
	}
	t = ae
	u = U
	goto d
m:
	l = base.B2i32(k != aN)
	f = e
	g = k
	goto b
E:
	G = k + -1
	aP = 0
	aQ = base.B2i32(G != aP)
	H = e + 1
	if H&3 == aP {
		l = aQ
		f = H
		g = G
		goto b
	}
	if G == 0 {
		l = aQ
		f = H
		g = G
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bu == 0 {
		t = H
		u = G
		goto d
	}
	I = k + -2
	aR = 0
	aS = base.B2i32(I != aR)
	J = e + 2
	if J&3 == aR {
		l = aS
		f = J
		g = I
		goto b
	}
	if I == 0 {
		l = aS
		f = J
		g = I
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bv == 0 {
		t = J
		u = I
		goto d
	}
	K = k + -3
	aT = 0
	aU = base.B2i32(K != aT)
	aV = 3
	L = e + aV
	if L&aV == aT {
		l = aU
		f = L
		g = K
		goto b
	}
	if K == 0 {
		l = aU
		f = L
		g = K
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bw == 0 {
		t = L
		u = K
		goto d
	}
	aW = k + -4
	l = base.B2i32(aW != 0)
	f = e + 4
	g = aW
	goto b
G:
	a1 = a0 + -1
	if a1 != 0 {
		V = V + 1
		a0 = a1
		goto F
	}
	goto e
	goto e
}
func Fn458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, E, U, V, W, X, i, d, F, h, j, k, o, p, q, r int32
	var J, K, Y, l, y, e, f, b, c, g, Z, L, N, z, O, P int32
	var G, A, Q, aa, R, ab, s, t, u, v, w, x, B, C, n, D int32
	var S, H, ac, I int32
	T = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	E = l0 + T<<6
	U = *(*int32)(unsafe.Add(a, uint32(E+2808)))
	if U != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(E+2816)))
	if V != 1 {
		return 0
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if W != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i = *(*int32)(unsafe.Add(a, uint32(E+2800)))
	d = X - i
	if d < 1 {
		goto h
	}
	F = 0
	h = F
	j = F
	k = F
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i+h))))
	switch o + -34 {
	case 0, 5:
		goto j
	case 1, 2, 3, 4:
		goto e
	default:
	}
	if o != 92 {
		goto e
	}
	p = h + 1
	q = j
	r = k
b:
	J = p + 1
	if J < d {
		h = J
		j = q
		k = r
		goto i
	}
h:
	K = 0
	Y = Fn3308(m, i, d, 1, K, K)
	a = m.M
	I = Y
k:
	if I != 0 {
		goto l
	}
	return -1
d:
	return 0
m:
	l = Fn2579(m, d+1)
	a = m.M
	if l != 0 {
		goto n
	}
	return -1
e:
	if o != 35 {
		p = h
		q = j
		r = k
		goto b
	}
	if k == 0 {
		goto m
	}
	p = h
	q = j
	r = k
	goto b
j:
	if k == 0 {
		p = h
		q = o
		r = 1
		goto b
	}
	p = h
	q = j
	r = base.B2i32(o != j&255)
	goto b
n:
	y = 0
	e = y
	f = y
	b = y
	c = y
o:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(i+e))))
	switch g + -34 {
	case 0, 5:
		goto p
	case 1, 2, 3, 4:
		goto f
	default:
	}
	if g != 92 {
		goto f
	}
	Z = 92
	*(*uint8)(unsafe.Add(a, uint32(l+b))) = uint8(Z)
	L = 1
	N = b + L
	z = e + L
	if z < d {
		goto q
	}
	B = z
	C = f
	n = N
	D = c
c:
	S = B + 1
	if S < d {
		e = S
		f = C
		b = n
		c = D
		goto o
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l+n))) = uint8(H)
	ac = Fn3308(m, l, n, 1, H, H)
	a = m.M
	Fn2582(m, l)
	a = m.M
	I = ac
	goto k
a:
	*(*uint8)(unsafe.Add(a, uint32(l+w))) = uint8(t)
	B = s
	C = u
	n = b + x
	D = v
	goto c
q:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	s = z
	t = ab
	u = f
	v = c
	w = N
	x = 2
	goto a
f:
	G = 1
	if g == 35 {
		goto r
	}
	s = e
	t = g
	u = f
	v = c
	w = b
	x = G
	goto a
p:
	if f != 0 {
		goto s
	}
	O = g
t:
	P = 255
	s = e
	t = g
	u = base.B2i32(f == 0) | base.B2i32(g&P != c&P)
	v = O
	w = b
	x = 1
	goto a
s:
	O = c
	goto t
r:
	if f != 0 {
		s = e
		t = g
		u = f
		v = c
		w = b
		x = G
		goto a
	}
	if !(e < d) {
		B = e
		C = 0
		n = b
		D = c
		goto c
	}
	A = e
u:
	Q = 10
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i+A))))
	if aa != Q {
		goto v
	}
	s = A
	t = Q
	u = 0
	v = c
	w = b
	x = G
	goto a
w:
	B = d
	C = 0
	n = b
	D = c
	goto c
v:
	R = A + 1
	if R < d {
		A = R
		goto u
	}
	goto w
l:
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = I
	goto d
}
func Fn459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, aw, t, ax, O, P, i, h, D, u, Q, R, S, ay, T, az int32
	var aA, aB, b, U, V, f, aC, n, W, X, o, aD, p, Y, Z, q int32
	var aE, r, aa, ab, ac, s, aF, ad, g, c, d, aG, v, E, aH, ae int32
	var af, ag, F, G, w, j, k, x, ah, aI, ai, aj, ak, aJ, al, H int32
	var am, I, y, l, e, an, J, K, z, A, aK, aL, ao, aM, ap, aq int32
	var ar, L, N, as, B, aN, aO, aP, at, au, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, av int32
	C = l0 + 8
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	t = l0 + 4
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	O = l0 + 32
	P = l0 + 476
	i = aw
	h = ax
	D = 0
	u = l1
f:
	if h == i {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(Q) < 2147483647 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 29
	y = i
	l = h
	e = -1
c:
	an = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if an != 0 {
		goto k
	}
	J = 0
	if uint32(e&-33+-65) < 26 {
		z = J
		goto d
	}
	if e == 95 {
		z = J
		goto d
	}
	if uint32(e+-48) < 10 {
		z = J
		goto d
	}
	K = base.B2i32(e < 128)
l:
	if e == -1 {
		ap = K
		aq = l
		goto m
	}
	z = K
d:
	A = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = A
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(A) < uint32(aK) {
		goto n
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aL != e&255 {
		goto o
	}
	ao = l0 + 476
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aM + -1
	ap = z
	aq = A
m:
	if u == l1 {
		goto p
	}
	ar = l0 + 476
	L = aq
	N = D
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+N))))
	if as == 255 {
		at = L
		goto r
	}
	B = L + -1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = B
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(B) < uint32(aN) {
		goto s
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aO != as {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aP + -1
	at = B
r:
	au = N + -1
	if au != 0 {
		L = at
		N = au
		goto q
	}
p:
	return ap
i:
	T = -1
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if az != 10 {
		y = i
		l = h
		e = T
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+2748)))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if aB == 0 {
		goto u
	}
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = b
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	f = V - b
	if b&3 == U {
		goto g
	}
	if f == 0 {
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aC != 0 {
		goto v
	}
	j = b
	k = f
b:
	x = j
	ah = k
w:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aI != 0 {
		goto x
	}
	aj = x
y:
	if aj == 0 {
		i = V
		h = b
		goto f
	}
	ak = 0
	aJ = m.G0
	al = 16
	H = aJ - al
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ak
	am = -1
	Fn485(m, l0, 16816814, am, am, ak)
	a = m.M
	m.G0 = H + al
u:
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(t))) = I
	y = I
	l = I
	e = T
	goto c
j:
	R = 1
	S = h + R
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + R
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	y = i
	l = S
	e = ay
	goto c
e:
	aj = 0
	goto y
a:
	if g == 0 {
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aG == 0 {
		G = c
		w = d
		goto h
	}
	if uint32(d) < 4 {
		G = c
		w = d
		goto h
	}
	v = c
	E = d
z:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	ae = aH ^ 0
	af = -2139062144
	if (16843008-ae|ae)&af != af {
		j = v
		k = E
		goto b
	}
	ag = v + 4
	F = E + -4
	if 3 < uint32(F) {
		v = ag
		E = F
		goto z
	}
	G = ag
	w = F
h:
	if w == 0 {
		goto e
	}
	j = G
	k = w
	goto b
g:
	g = base.B2i32(f != U)
	c = b
	d = f
	goto a
v:
	n = f + -1
	W = 0
	X = base.B2i32(n != W)
	o = b + 1
	if o&3 == W {
		g = X
		c = o
		d = n
		goto a
	}
	if n == 0 {
		g = X
		c = o
		d = n
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aD == 0 {
		j = o
		k = n
		goto b
	}
	p = f + -2
	Y = 0
	Z = base.B2i32(p != Y)
	q = b + 2
	if q&3 == Y {
		g = Z
		c = q
		d = p
		goto a
	}
	if p == 0 {
		g = Z
		c = q
		d = p
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aE == 0 {
		j = q
		k = p
		goto b
	}
	r = f + -3
	aa = 0
	ab = base.B2i32(r != aa)
	ac = 3
	s = b + ac
	if s&ac == aa {
		g = ab
		c = s
		d = r
		goto a
	}
	if r == 0 {
		g = ab
		c = s
		d = r
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aF == 0 {
		j = s
		k = r
		goto b
	}
	ad = f + -4
	g = base.B2i32(ad != 0)
	c = b + 4
	d = ad
	goto a
x:
	ai = ah + -1
	if ai != 0 {
		x = x + 1
		ah = ai
		goto w
	}
	goto e
A:
	av = 1
	i = y
	h = l
	D = D + av
	u = u + av
	goto f
t:
	aW = *(*int32)(unsafe.Add(a, _consts[9]))
	aX = Fn9480(m, aW)
	a = m.M
	Fn5228(m, aX, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	aV = Fn9480(m, aU)
	a = m.M
	Fn5228(m, aV, 1, 16849211, 16846863, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aS = *(*int32)(unsafe.Add(a, _consts[9]))
	aT = Fn9480(m, aS)
	a = m.M
	Fn5228(m, aT, 1, 16849211, 16842733, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	aR = Fn9480(m, aQ)
	a = m.M
	Fn5228(m, aR, 1, 16849211, 16846863, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if e == an {
		goto A
	}
	K = 0
	goto l
}
func Fn472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ao, b, J, n, ap, aq, ar, K, u, z, as, v, i, at, w, A int32
	var L, au, av, N, aw, B, g, o, O, P, C, p, D, Q, R, j int32
	var S, T, U, V, W, c, X, E, ax, F, ay, q, Y, Z, d, aa int32
	var ab, ac, x, ad, ae, r, az, k, af, aA, aB, ag, G, aC, s, l int32
	var aD, e, y, aE, H, ah, aF, aG, aH, ai, aj, I, ak, aI, aJ, h int32
	var t, al, am, f int32
	var aK, an int64
	_, _, _, _, _ = aw, aF, aG, aI, aJ
	ao = m.G0
	b = ao - 32
	m.G0 = b
	J = l0 + 36
	n = *(*int32)(unsafe.Add(a, uint32(J)))
	ap = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if -1 < ap {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+56))
	u = aq
f:
	if -1 < u {
		z = u
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 8
	z = -1
m:
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	v = Fn9495(m, as)
	a = m.M
	if v == -1 {
		goto n
	}
	i = 0
	at = m.G0
	w = at - 16
	m.G0 = w
	A = Fn9210(m, z, base.I64_extend_i32_s(v-base.B2i32(i < v)), i, w+8)
	a = m.M
	if A == i {
		goto o
	}
	if A == 76 {
		goto p
	}
	L = A
q:
	*(*int32)(unsafe.Add(a, _consts[11])) = L
	an = -1
r:
	m.G0 = w + 16
	if an != -1 {
		goto s
	}
n:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	N = 0
	aw = Fn4495(m, av, N, N)
	a = m.M
	f = au
a:
	m.G0 = b + 32
	return f
l:
	ar = Fn9469(m, n)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if ar == 0 {
		u = K
		goto f
	}
	Fn9470(m, n)
	a = m.M
	u = K
	goto f
s:
	B = 0
	g = Fn3310(m, 16851754)
	a = m.M
	if g == B {
		c = B
		goto c
	}
	o = Fn3310(m, 16865454)
	a = m.M
	if o != 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		c = B
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	C = 0
	if P == C {
		W = C
		goto g
	}
	c = C
c:
	if c == 0 {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19571624
	X = 19619644
	*(*int32)(unsafe.Add(a, uint32(b+20))) = X
	E = 16
	*(*int32)(unsafe.Add(a, uint32(b+E))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16848548
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	ax = m.G0
	F = ax - E
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = b
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn910(m, ay, c, 16963296, b)
	a = m.M
	m.G0 = F + E
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	if q == 0 {
		f = i
		goto a
	}
	d = Fn2349(m, q, 19719700)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto i
	}
	Fn2323(m, q)
	a = m.M
i:
	if d == 0 {
		f = i
		goto a
	}
	ac = l0 + 2716
	x = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = d
	if x == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ae
	if ae != 0 {
		goto d
	}
	Fn2323(m, x)
	a = m.M
d:
	r = 1
	if v < r {
		f = r
		goto a
	}
	az = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(af+85))))
	if aA&8 == az {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(af+28)))
	ag = *(*int32)(unsafe.Add(a, uint32(d+aB)))
	if ag != 0 {
		goto v
	}
u:
	G = 0
	aC = Fn889(m, k, d, G, G, G)
	a = m.M
	t = aC
w:
	if t != 0 {
		goto x
	}
	f = 0
	goto a
o:
	aK = *(*int64)(unsafe.Add(a, uint32(w)+8))
	an = aK
	goto r
p:
	L = 70
	goto q
g:
	Fn2323(m, g)
	a = m.M
	c = W
	goto c
t:
	p = Fn4799(m, g)
	a = m.M
	if p != 0 {
		goto y
	}
	j = 0
e:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto j
	}
	Fn2323(m, o)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		c = j
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		c = j
		goto c
	}
	W = j
	goto g
y:
	D = Fn2349(m, p, o)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		j = D
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		j = D
		goto e
	}
	Fn2323(m, p)
	a = m.M
	j = D
	goto e
v:
	s = 0
	l = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, s, s, s)
	a = m.M
	aD = m.G0
	e = aD - 64
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if l != 0 {
		goto z
	}
	if y == 0 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if aE != 0 {
		h = 0
		goto b
	}
A:
	H = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	if d == H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	aF = Fn4459(m, k, ah, 16854222, e+16)
	a = m.M
	h = H
b:
	m.G0 = e + 64
	t = h
	goto w
z:
	if y == 0 {
		h = l
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if aH == 0 {
		h = l
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto k
	}
	Fn2323(m, l)
	a = m.M
k:
	I = 0
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	if d == I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = d
	aI = Fn4489(m, k, ak, 16794399, e+48)
	a = m.M
	h = I
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	aG = Fn4459(m, k, ah, 16854176, e)
	a = m.M
	h = H
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	aJ = Fn4489(m, k, ak, 16794356, e+32)
	a = m.M
	h = I
	goto b
x:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		f = r
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		f = r
		goto a
	}
	Fn2323(m, t)
	a = m.M
	f = r
	goto a
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, K, d, L, N, O, r, c, p, P, Q, R, S, f, s, T int32
	var t, u, v, g, w, x, y, q, z, U, n, k, e, V, W, b int32
	var X, Y, Z, aa, h, A, ab, B, C, D, i, E, F, G, o, H int32
	var ac, ad, I, J, ae, af, ag, l int32
	_, _ = K, L
	j = 0
	K = base.B2i32(j < l2)
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = base.B2i32(j < l1)
	if j < l1 {
		goto d
	}
	if j < l2 {
		goto d
	}
	if -1 < d {
		goto e
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, O, 16883941)
	a = m.M
	return N
a:
	return l
d:
	if j < l2 {
		goto f
	}
	n = 0
g:
	if j < l1 {
		goto h
	}
	k = 0
i:
	e = n + k + d
	if -1 < e {
		goto j
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, W, 16883941)
	a = m.M
	return V
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn2328(m, 19573120)
	a = m.M
	if c == 0 {
		return 0
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = p
	if -1 < d {
		goto k
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, Q, 16883995)
	a = m.M
	g = P
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = g
	if g != 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		l = p
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		l = p
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
k:
	if d == 0 {
		g = 19690960
		goto b
	}
	if !(uint32(d) < 2147483631) {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, S, 16905618)
		a = m.M
		g = R
		goto b
	}
	f = Fn2589(m, d+17)
	a = m.M
	if f == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = s + 1
n:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = d
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d+16))) = uint8(T)
	u = f
o:
	v = u
p:
	g = v
	goto b
m:
	t = Fn4493(m)
	a = m.M
	if t != 0 {
		u = t
		goto o
	}
	v = 0
	goto p
l:
	y = 16
	q = g + y
	*(*int32)(unsafe.Add(a, uint32(c+20))) = q
	*(*int32)(unsafe.Add(a, uint32(c+y))) = q
	z = 8
	U = *(*int32)(unsafe.Add(a, uint32(g+z)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = U
	*(*int32)(unsafe.Add(a, uint32(c+z))) = d
	if d == 0 {
		return c
	}
	if r == 0 {
		return c
	}
	if d == 0 {
		return c
	}
	base.MemoryCopy(m, q, r, d)
	return c
j:
	b = Fn2328(m, 19573120)
	a = m.M
	if b != 0 {
		goto q
	}
	return 0
f:
	n = l2
	goto g
h:
	k = l1
	goto i
q:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	if -1 < e {
		goto r
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, Y, 16883995)
	a = m.M
	i = X
c:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = i
	if i != 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E <= 1073741823 {
		goto t
	}
	return 0
r:
	if e == 0 {
		i = 19690960
		goto c
	}
	if !(uint32(e) < 2147483631) {
		Z = 0
		aa = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aa, 16905618)
		a = m.M
		i = Z
		goto c
	}
	h = Fn2589(m, e+17)
	a = m.M
	if h == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = A + 1
v:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = e
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(h+e+16))) = uint8(ab)
	C = h
w:
	D = C
x:
	i = D
	goto c
u:
	B = Fn4493(m)
	a = m.M
	if B != 0 {
		C = B
		goto w
	}
	D = 0
	goto x
s:
	G = 16
	o = i + G
	*(*int32)(unsafe.Add(a, uint32(b+20))) = o
	*(*int32)(unsafe.Add(a, uint32(b+G))) = o
	H = 8
	ac = *(*int32)(unsafe.Add(a, uint32(i+H)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = ac
	*(*int32)(unsafe.Add(a, uint32(b+H))) = e
	if l1 < 1 {
		I = o
		goto y
	}
	if k == 0 {
		goto z
	}
	base.MemoryFill(m, o, l3, k)
z:
	ad = *(*int32)(unsafe.Add(a, uint32(b+20)))
	I = ad
y:
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if J == 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryCopy(m, I+k, ae, J)
A:
	if l2 < 1 {
		l = b
		goto a
	}
	if n == 0 {
		l = b
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	base.MemoryFill(m, af+k+ag, l3, n)
	l = b
	goto a
t:
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		return 0
	}
	Fn2323(m, b)
	a = m.M
	return 0
}
func Fn981(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, c, l, n, o, I, h, d, J, K, p, q, L, N, r, s int32
	var O, P, i, t, Q, R, e, S, T, u, j, U, v, V, W, w int32
	var X, Y, x, Z, aa, y, ab, ac, z, ad, ae, af, ag, A, b, ah int32
	var ai, aj, ak, al, B, k, f, C, g, D, E, F, am, an, G int32
	_, _ = af, aj
	H = m.G0
	c = H - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if l < n {
		goto a
	}
	if n < 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if o < 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if I < 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&8 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if p == 0 {
		goto a
	}
	q = 4
	L = *(*int32)(unsafe.Add(a, uint32(p+q)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if r == 0 {
		goto a
	}
	s = 4
	O = *(*int32)(unsafe.Add(a, uint32(r+s)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&s == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if i == 0 {
		goto a
	}
	t = 4
	Q = *(*int32)(unsafe.Add(a, uint32(i+t)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&t == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if e == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&8 == 0 {
		goto a
	}
	u = 8
	j = *(*int32)(unsafe.Add(a, uint32(i+u)))
	U = *(*int32)(unsafe.Add(a, uint32(e+u)))
	if j != U {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(v+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&16 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if w == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(w+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&16 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&16 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if y == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&8 == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if z == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&8 != 0 {
		goto d
	}
a:
	af = 0
	ag = m.G0
	A = 16
	b = ag - A
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 465
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, _consts[6]))
	aj = Fn4459(m, ah, ai, 16855515, b)
	a = m.M
	m.G0 = b + A
b:
	G = -1
e:
	m.G0 = c + 16
	return G
d:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if (ak|(d+16))&1 != 0 {
		al = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, al, 16928918)
		a = m.M
		goto b
	}
	if 1 <= j {
		goto f
	}
	E = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = E
	F = 31
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < h<<29>>(uint(F)%32)-(o+l)+h<<28>>(uint(F)%32)+am {
		G = 0
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, an, 16868599)
	a = m.M
	goto b
f:
	B = j
	k = e + 16
	f = 0
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if C&32 == 0 {
		goto i
	}
	g = f + 1
c:
	D = B + -1
	if D != 0 {
		B = D
		k = k + 1
		f = g
		goto h
	}
	E = g
	goto g
i:
	if C&64 != 0 {
		g = f
		goto c
	}
	g = f
	goto c
}
func Fn984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, F, d, G, l, H, e, g, b, h, n, I, o, p, q, i int32
	var r, J, s, t, K, c, L, u, v, N, j, w, x, y, z, A int32
	var B, C, O, P, D, E, f int32
	k = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = G + -1
	if l < k {
		f = k
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[13]))
	e = l
h:
	g = l0 + 16 + e<<2
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h != 19646544 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if n&64 == 0 {
		goto a
	}
	if n&32 == 0 {
		goto j
	}
	o = b + 20
k:
	p = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if p == 0 {
		goto e
	}
	q = p
	i = o
l:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r == 95 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[5])))
	if J&7 == 0 {
		goto a
	}
m:
	s = q + -1
	if s == 0 {
		goto e
	}
	q = s
	i = i + 1
	goto l
c:
	m.G0 = d + 16
	return f
n:
	f = E
	goto c
a:
	E = 0
	if E < e {
		e = e + -1
		goto h
	}
	goto n
e:
	C = d + 12
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	P = Fn3312(m, H, O, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = P
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == D {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if l1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
i:
	if h != 19637168 {
		goto o
	}
	t = 0
	K = Fn984(m, b, t)
	a = m.M
	if t <= K {
		goto a
	}
b:
	f = -1
	goto c
j:
	I = *(*int32)(unsafe.Add(a, uint32(b+28)))
	o = I
	goto k
o:
	if h != 19635216 {
		goto a
	}
	c = Fn590(m, b)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	L = Fn984(m, c, d+8)
	a = m.M
	if -1 < L {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto b
	}
f:
	Fn2323(m, c)
	a = m.M
	f = -1
	goto c
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto d
p:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto d
	}
	j = Fn2682(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	if j != 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn1309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, b, N, O, P, e, r, Q, R, S, T, U, f, s, g, t int32
	var u, v, l, n, w, V, h, x, W, X, Y, Z, aa, ab, y, z int32
	var i, o, A, B, C, D, j, p, E, F, G, ac, ad, H, k, q int32
	var I, d, J, K, c int32
	_ = U
	L = m.G0
	b = L - 48
	m.G0 = b
	if l2 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	P = m.G0
	e = P - 16
	m.G0 = e
	r = 1
	if l2 == 0 {
		f = r
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Q == 19611248 {
		goto g
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	f = 0
b:
	m.G0 = e + 16
	if f != 0 {
		goto f
	}
	c = -1
a:
	m.G0 = b + 48
	return c
f:
	s = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
h:
	*(*int32)(unsafe.Add(a, uint32(s))) = l1
	if g == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	n = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	w = 16
	*(*int32)(unsafe.Add(a, uint32(b+w))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	V = m.G0
	h = V - w
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	x = 4
	W = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&x != 0 {
		goto i
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, Z, 16900702)
	a = m.M
	y = Y
j:
	m.G0 = h + 16
	if y == 0 {
		c = n
		goto a
	}
	z = l0 + 36
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	if i == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	D = l0 + 40
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
l:
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	if j == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto e
	}
	Fn2323(m, j)
	a = m.M
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = ad
	H = l0 + 52
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
m:
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	d = 0
	if k == d {
		c = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		c = d
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		c = d
		goto a
	}
	Fn2323(m, k)
	a = m.M
	c = d
	goto a
g:
	R = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if R == 0 {
		f = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = Fn4454(m, T, 16804505, e)
	a = m.M
	f = S
	goto b
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ab = Fn4600(m, l1, l1+16, aa, 16946327, h+12, 0)
	a = m.M
	y = ab
	goto j
}
func Fn1351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, y, i, j, k, z, l, n, o, A, B, C, c, d, p int32
	var q, r, f, D, s, E, F, G, t, H, I, e, J, K, L, u int32
	var v, w, b, x int32
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	if l1 == g {
		goto b
	}
	if l1 == 19619644 {
		goto b
	}
	if h != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19602000 {
		goto c
	}
	j = 16837474
d:
	if i == 19601172 {
		goto e
	}
	k = j
f:
	Fn4467(m, y, k)
	a = m.M
	return -1
b:
	switch h + -4 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	C = 4
	*(*uint8)(unsafe.Add(a, uint32(l0+35))) = uint8(C)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 != 0 {
		goto i
	}
	d = 19619644
j:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p < 1073741824 {
		goto k
	}
	q = d | 1
l:
	r = l0 + 36
	f = l0 + 68
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	s = c + 92
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 4
	G = *(*int32)(unsafe.Add(a, uint32(c+8)))
	t = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	if t != 0 {
		goto m
	}
	H = Fn4015(m, c, r, 0)
	a = m.M
	e = H
n:
	J = *(*int32)(unsafe.Add(a, uint32(c+812)))
	if J != 1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	return 1
c:
	j = 16837634
	goto d
e:
	k = 16896560
	goto f
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A != 19601172 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, B, 16896614)
	a = m.M
	return -1
g:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19602000 {
		goto q
	}
	n = 16876846
r:
	if l == 19601172 {
		goto s
	}
	o = n
t:
	Fn4467(m, z, o)
	a = m.M
	return -1
q:
	n = 16876840
	goto r
s:
	o = 16876919
	goto t
p:
	if l1 == 0 {
		return -1
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 19619644
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	q = d
	goto l
i:
	d = l1
	goto j
m:
	I = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, c, r, 0)
	a = m.M
	e = I
	goto n
o:
	if e != 19619644 {
		b = e
		goto a
	}
	if l1 == 0 {
		goto u
	}
	b = 19619644
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b != 0 {
		goto v
	}
	x = -1
w:
	return x
u:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if K == 19602000 {
		b = 19619644
		goto a
	}
	L = 0
	u = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < u {
		b = L
		goto a
	}
	v = 0
	w = u + -1
	*(*int32)(unsafe.Add(a, _consts[16])) = w
	if w != 0 {
		b = v
		goto a
	}
	Fn2323(m, 19619644)
	a = m.M
	b = v
	goto a
v:
	x = 0
	goto w
}
func Fn1419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, X, Y, Z, n, o, aa, p, ab, q, r, ac, ad, s, c, g int32
	var ae, t, u, d, v, w, e, x, y, z, af, h, ag, ah, ai, i int32
	var j, aj, b, ak, A, B, al, am, an, ao, ap, aq, ar, as, at, C int32
	var D, au, av, k, E, F, G, l, aw, H, ax, ay, az, I, J, aA int32
	var aB, aC, aD, K, aE, aF, L, aG, N, aH, O, aI, aJ, P, aK, Q int32
	var aL, R, aM, S, f, T, U, aN, aO, aP, V int32
	W = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	switch W {
	case 0:
		goto k
	default:
	case 2:
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = X
m:
	if uint32(l2+-1) < 3 {
		goto d
	}
	ac = Fn4626(m, 16782473, l2, 1, 3)
	a = m.M
	if ac != 0 {
		goto d
	}
	b = 0
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ak == 0 {
		goto n
	}
	A = l0 + 8
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if b != 0 {
		goto o
	}
	al = Fn4469(m)
	a = m.M
	if al != 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4465(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, _consts[19]))
	ao = Fn4474(m, an)
	a = m.M
	if ao != 0 {
		goto q
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[20]))
	ar = Fn4474(m, aq)
	a = m.M
	if ar == ap {
		goto a
	}
q:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(B+33))) = uint8(as)
a:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(B+34))) = uint8(G)
	l = G
r:
	if l != 0 {
		V = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+34))) = uint8(H)
	return H
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = n + 34
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ab != 0 {
		goto t
	}
	Fn4467(m, p, 16879760)
	a = m.M
	return 0
l:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, Z, 17019543)
	a = m.M
	return Y
s:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = q
	r = n
	goto m
t:
	Fn4467(m, p, 16879657)
	a = m.M
	return 0
d:
	if l2 < 2 {
		goto u
	}
	ad = 0
	s = *(*int32)(unsafe.Add(a, _consts[17]))
	c = Fn3310(m, 16999617)
	a = m.M
	if c != 0 {
		goto v
	}
	z = -1
w:
	if z < 0 {
		b = ad
		goto e
	}
u:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 0
	switch l2 + -2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		i = h
		j = h
	}
g:
	aj = Fn1387(m, r, 1, af, i, j)
	a = m.M
	b = aj
	goto e
v:
	g = 0
	ae = *(*int32)(unsafe.Add(a, _consts[18]))
	if s != 0 {
		goto z
	}
	t = ae
A:
	u = 0
	d = Fn3700(m, c, t, 1, u, u)
	a = m.M
	if d != 0 {
		goto B
	}
	e = -1
b:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	z = e
	goto w
B:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		e = g
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		e = g
		goto b
	}
	Fn2323(m, d)
	a = m.M
	e = g
	goto b
z:
	t = s
	goto A
x:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	i = ai
	j = h
	goto g
y:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	i = ah
	j = ag
	goto g
f:
	return V
n:
	if b == 0 {
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ax != 19602516 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+34))) = uint8(az)
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto j
	}
	Fn2323(m, b)
	a = m.M
j:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, aB, 16792250)
	a = m.M
	return aA
o:
	at = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if at != 19602516 {
		l = b
		goto r
	}
	C = *(*int32)(unsafe.Add(a, _consts[21]))
	D = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if D != 0 {
		goto D
	}
	au = Fn888(m, C)
	a = m.M
	k = au
E:
	if k == 0 {
		goto F
	}
	Fn4456(m, k)
	a = m.M
F:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
D:
	av = Fn903(m, C, D)
	a = m.M
	k = av
	goto E
i:
	K = 0
	aE = *(*int32)(unsafe.Add(a, _consts[19]))
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if L == K {
		N = K
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = aG
G:
	aH = Fn4470(m, N, aE)
	a = m.M
	if aH != 0 {
		goto H
	}
	O = 0
	aI = *(*int32)(unsafe.Add(a, _consts[20]))
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if P == O {
		Q = O
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aK
I:
	aL = Fn4470(m, Q, aI)
	a = m.M
	if aL == 0 {
		goto J
	}
H:
	R = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	S = aM + 88
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	if f == R {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[21]))
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, aP, aO, aN)
	a = m.M
J:
	V = b
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+34))) = uint8(aD)
	goto i
}
func Fn1471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, V, t, u, W, X, Y, v, Z, aW, aa, w, x, aX, aY, aZ int32
	var j, a0, a1, a2, ab, a3, a4, ac, a5, ad, a6, ae, af, y, ag, z int32
	var A, ah, ai, aj, B, ak, a7, al, C, D, a8, a9, ba, k, bb, bc int32
	var bd, am, be, bf, an, bg, ao, bh, ap, aq, bi, bj, ar, E, as, at int32
	var au, av, F, l, aw, ax, ay, G, n, az, aA, H, aB, aC, o, bk int32
	var p, I, bl, bm, q, bn, bo, aD, h, J int32
	var bp, bq, br, e, b, bs, bt, bu, f, K, c, aE, aF, d, aG, aH float64
	var aI float64
	var aJ, aK, i, L, g, aL, aM, aN, aO, N, aP, aQ, aR, O, P, Q int64
	var aS, aT, R, S, r, T, aU, U, aV int64
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s == 19603868 {
		goto p
	}
	V = 19603868
	t = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if t != 0 {
		goto q
	}
	u = s
r:
	if u != V {
		goto s
	}
	x = 1
g:
	if x == 0 {
		goto t
	}
p:
	bp = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	b = bp
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if y == 19603868 {
		goto u
	}
	ag = 19603868
	z = *(*int32)(unsafe.Add(a, uint32(y+172)))
	if z != 0 {
		goto v
	}
	A = y
w:
	if A != ag {
		goto x
	}
	D = 1
i:
	if D == 0 {
		goto y
	}
u:
	bs = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	K = bs
z:
	if base.F64_ne(K, float64(0)) != 0 {
		c = K
		goto j
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bj, 16851257)
	a = m.M
	return bi
d:
	return J
t:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if aY&1 == 0 {
		goto A
	}
	aZ = m.G0
	j = aZ - 16
	m.G0 = j
	if l0 != 0 {
		goto B
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	e = float64(-1)
a:
	m.G0 = j + 16
	if base.F64_ne(e, float64(-1)) != 0 {
		b = e
		goto h
	}
	ac = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if ad == ac {
		ae = ac
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = a6
C:
	if ae == 0 {
		b = float64(-1)
		goto h
	}
	return 0
e:
	x = w
	goto g
q:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if Y < 1 {
		w = X
		goto e
	}
	v = t + 16
	Z = Y
D:
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	if aW == V {
		goto E
	}
	aa = Z + -1
	if aa == 0 {
		w = X
		goto e
	}
	v = v + 4
	Z = aa
	goto D
F:
	w = 0
	goto e
s:
	W = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if W != 0 {
		u = W
		goto r
	}
	goto F
E:
	x = 1
	goto g
A:
	af = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < af {
		J = 19620436
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = af + 1
	return 19620436
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+87))))
	if a1&1 == 0 {
		a2 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, a2, 16928100)
		a = m.M
		e = float64(-1)
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(ab)) {
		a3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		e = base.F64_convert_i32_s(a3 * (1 - ab&3))
		goto a
	}
	bq = Fn1840(m, l0, j+8)
	a = m.M
	aJ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if !(aJ < 1025) {
		a4 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, a4, 16799542)
		a = m.M
		e = float64(-1)
		goto a
	}
	br = Fn9437(m, bq, base.I32_wrap_i64(aJ))
	a = m.M
	e = br
	goto a
j:
	i = base.I64_reinterpret_f64(c)
	L = i << 1
	if L == 0 {
		goto k
	}
	if base.F64_ne(c, c) != 0 {
		goto k
	}
	g = base.I64_reinterpret_f64(b)
	ar = 2047
	E = base.I32_wrap_i64(int64(uint64(g)>>52)) & ar
	if E != ar {
		goto G
	}
k:
	aE = base.F64_mul(b, c)
	d = base.F64_div(aE, aE)
b:
	if base.F64_eq(d, float64(0)) != 0 {
		goto H
	}
	aG = float64(0)
	if base.F64_lt(d, aG)^base.F64_lt(c, aG) != 0 {
		goto I
	}
	aH = d
J:
	aI = aH
K:
	bk = 0
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	I = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	if I == bk {
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24]))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25]))) = bm + -1
	h = I
l:
	Fn2386(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = aI
	J = h
	goto d
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8+87))))
	if a9&1 == 0 {
		goto M
	}
	ba = m.G0
	k = ba - 16
	m.G0 = k
	if l1 != 0 {
		goto N
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	f = float64(-1)
c:
	m.G0 = k + 16
	if base.F64_ne(f, float64(-1)) != 0 {
		K = f
		goto z
	}
	an = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(bg+88)))
	if ao == an {
		ap = an
		goto O
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = bh
O:
	if ap == 0 {
		c = float64(-1)
		goto j
	}
	return 0
f:
	D = C
	goto i
v:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if aj < 1 {
		C = ai
		goto f
	}
	B = z + 16
	ak = aj
P:
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a7 == ag {
		goto Q
	}
	al = ak + -1
	if al == 0 {
		C = ai
		goto f
	}
	B = B + 4
	ak = al
	goto P
R:
	C = 0
	goto f
x:
	ah = *(*int32)(unsafe.Add(a, uint32(A+128)))
	if ah != 0 {
		A = ah
		goto w
	}
	goto R
Q:
	D = 1
	goto i
M:
	aq = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < aq {
		J = 19620436
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = aq + 1
	return 19620436
N:
	bb = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&1 == 0 {
		bd = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, bd, 16928100)
		a = m.M
		f = float64(-1)
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(am)) {
		be = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		f = base.F64_convert_i32_s(be * (1 - am&3))
		goto c
	}
	bt = Fn1840(m, l1, k+8)
	a = m.M
	aK = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if !(aK < 1025) {
		bf = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bf, 16799542)
		a = m.M
		f = float64(-1)
		goto c
	}
	bu = Fn9437(m, bt, base.I32_wrap_i64(aK))
	a = m.M
	f = bu
	goto c
H:
	aI = base.F64_copysign(float64(0), c)
	goto K
G:
	aL = g << 1
	if uint64(L) < uint64(aL) {
		goto S
	}
	if aL == L {
		goto T
	}
	aF = b
U:
	d = aF
	goto b
S:
	as = base.I32_wrap_i64(int64(uint64(i)>>52)) & 2047
	if E != 0 {
		goto V
	}
	at = 0
	aM = g << 12
	if aM < 0 {
		F = at
		goto W
	}
	aN = aM
	au = at
X:
	av = au + -1
	aO = aN << 1
	if -1 < aO {
		aN = aO
		au = av
		goto X
	}
	F = av
W:
	N = g << (uint(base.I64_extend_i32_u(1-F)) % 64)
	l = F
Y:
	if as != 0 {
		goto Z
	}
	aw = 0
	aP = i << 12
	if aP < 0 {
		G = aw
		goto aa
	}
	aQ = aP
	ax = aw
ab:
	ay = ax + -1
	aR = aQ << 1
	if -1 < aR {
		aQ = aR
		ax = ay
		goto ab
	}
	G = ay
aa:
	O = i << (uint(base.I64_extend_i32_u(1-G)) % 64)
	n = G
ac:
	if l <= n {
		R = N
		H = l
		goto m
	}
	P = N
	az = l
ad:
	Q = P - O
	if Q < 0 {
		aS = P
		goto n
	}
	if Q != 0 {
		aS = Q
		goto n
	}
	d = base.F64_mul(b, float64(0))
	goto b
T:
	aF = base.F64_mul(b, float64(0))
	goto U
V:
	N = g&4503599627370495 | 4503599627370496
	l = E
	goto Y
Z:
	O = i&4503599627370495 | 4503599627370496
	n = as
	goto ac
m:
	S = R - O
	if S < 0 {
		r = R
		goto o
	}
	if S != 0 {
		r = S
		goto o
	}
	d = base.F64_mul(b, float64(0))
	goto b
ae:
	R = aT
	H = n
	goto m
n:
	aT = aS << 1
	aA = az + -1
	if n < aA {
		P = aT
		az = aA
		goto ad
	}
	goto ae
o:
	if 4503599627370495 < uint64(r) {
		U = r
		o = H
		goto af
	}
	T = r
	aB = H
ag:
	aC = aB + -1
	aU = T << 1
	if uint64(T) < 2251799813685248 {
		T = aU
		aB = aC
		goto ag
	}
	U = aU
	o = aC
af:
	if o < 1 {
		goto ah
	}
	aV = U + -4503599627370496 | base.I64_extend_i32_u(o)<<52
ai:
	d = base.F64_reinterpret_i64(aV | g&int64(-9223372036854775807-1))
	goto b
ah:
	aV = int64(uint64(U) >> (uint(base.I64_extend_i32_u(1-o)) % 64))
	goto ai
I:
	aH = base.F64_add(c, d)
	goto J
L:
	q = Fn2589(m, 16)
	a = m.M
	if q == 0 {
		bn = *(*int32)(unsafe.Add(a, _consts[0]))
		bo = Fn1228(m, bn)
		a = m.M
		return bo
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 19603868
	aD = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < aD {
		h = q
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = aD + 1
	h = q
	goto l
}
func Fn1472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a2, g, v, ab, w, x, ac, ad, ae, y, af, a3, ag, z, A, a4 int32
	var a5, a6, n, a7, a8, a9, ah, ba, bb, ai, bc, aj, bd, ak, al, am int32
	var B, an, C, D, ao, ap, aq, E, ar, be, as, F, G, bf, bg, bh int32
	var o, bi, bj, bk, at, bl, bm, au, bn, av, bo, aw, ax, ay, bp, bq int32
	var az, H, aA, aB, aC, aD, I, p, aE, aF, aG, J, q, aH, aI, K int32
	var aJ, aK, r, aL, L, br, b, s, bs, bt, bu, t, f int32
	var bv, bw, bx, h, c, by, bz, bA, i, N, d, aM, aN, e, O, aO float64
	var P, k, Q, R float64
	var aP, aQ, l, S, j, aR, aS, aT, aU, T, aV, aW, aX, U, V, W int64
	var aY, aZ, X, Y, u, Z, a0, aa, a1 int64
	a2 = m.G0
	g = a2 - 16
	m.G0 = g
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v == 19603868 {
		goto r
	}
	ab = 19603868
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto s
	}
	x = v
t:
	if x != ab {
		goto u
	}
	A = 1
h:
	if A == 0 {
		goto v
	}
r:
	bv = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	c = bv
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B == 19603868 {
		goto w
	}
	an = 19603868
	C = *(*int32)(unsafe.Add(a, uint32(B+172)))
	if C != 0 {
		goto x
	}
	D = B
y:
	if D != an {
		goto z
	}
	G = 1
j:
	if G == 0 {
		goto A
	}
w:
	by = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	N = by
B:
	if base.F64_ne(N, float64(0)) != 0 {
		d = N
		goto k
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4467(m, bq, 16851257)
	a = m.M
	f = bp
a:
	m.G0 = g + 16
	return f
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+87))))
	if a5&1 == 0 {
		goto C
	}
	a6 = m.G0
	n = a6 - 16
	m.G0 = n
	if l0 != 0 {
		goto D
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	h = float64(-1)
b:
	m.G0 = n + 16
	if base.F64_ne(h, float64(-1)) != 0 {
		c = h
		goto i
	}
	ai = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(bc+88)))
	if aj == ai {
		ak = ai
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = bd
E:
	if ak == 0 {
		c = float64(-1)
		goto i
	}
	f = 0
	goto a
e:
	A = z
	goto h
s:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ae < 1 {
		z = ad
		goto e
	}
	y = w + 16
	af = ae
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a3 == ab {
		goto G
	}
	ag = af + -1
	if ag == 0 {
		z = ad
		goto e
	}
	y = y + 4
	af = ag
	goto F
H:
	z = 0
	goto e
u:
	ac = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if ac != 0 {
		x = ac
		goto t
	}
	goto H
G:
	A = 1
	goto h
C:
	al = 19620436
	am = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < am {
		f = al
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = am + 1
	f = al
	goto a
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+87))))
	if a8&1 == 0 {
		a9 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, a9, 16928100)
		a = m.M
		h = float64(-1)
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(ah)) {
		ba = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		h = base.F64_convert_i32_s(ba * (1 - ah&3))
		goto b
	}
	bw = Fn1840(m, l0, n+8)
	a = m.M
	aP = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if !(aP < 1025) {
		bb = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bb, 16799542)
		a = m.M
		h = float64(-1)
		goto b
	}
	bx = Fn9437(m, bw, base.I32_wrap_i64(aP))
	a = m.M
	h = bx
	goto b
k:
	l = base.I64_reinterpret_f64(d)
	S = l << 1
	if S == 0 {
		goto l
	}
	if base.F64_ne(d, d) != 0 {
		goto l
	}
	j = base.I64_reinterpret_f64(c)
	az = 2047
	H = base.I32_wrap_i64(int64(uint64(j)>>52)) & az
	if H != az {
		goto I
	}
l:
	aM = base.F64_mul(c, d)
	e = base.F64_div(aM, aM)
c:
	O = base.F64_div(base.F64_sub(c, e), d)
	if base.F64_eq(e, float64(0)) != 0 {
		goto J
	}
	aO = float64(0)
	if base.F64_lt(e, aO) == base.F64_lt(d, aO) {
		P = e
		k = O
		goto m
	}
	P = base.F64_add(d, e)
	k = base.F64_add(O, float64(-1))
m:
	if base.F64_eq(k, float64(0)) != 0 {
		goto K
	}
	Q = base.F64_floor(k)
	if base.F64_gt(base.F64_sub(k, Q), float64(0.5)) == 0 {
		R = Q
		goto n
	}
	R = base.F64_add(Q, float64(1))
n:
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(g))) = R
	aL = 17015497
	L = 0
	br = m.G0
	b = br - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	s = Fn5126(m, aL, L)
	a = m.M
	if s < L {
		t = L
		goto f
	}
	if s != 0 {
		goto L
	}
	t = 19619644
f:
	m.G0 = b + 16
	f = t
	goto a
A:
	bf = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf+87))))
	if bg&1 == 0 {
		goto M
	}
	bh = m.G0
	o = bh - 16
	m.G0 = o
	if l1 != 0 {
		goto N
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	i = float64(-1)
d:
	m.G0 = o + 16
	if base.F64_ne(i, float64(-1)) != 0 {
		N = i
		goto B
	}
	au = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(bn+88)))
	if av == au {
		aw = au
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = bo
O:
	if aw == 0 {
		d = float64(-1)
		goto k
	}
	f = 0
	goto a
g:
	G = F
	goto j
x:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aq < 1 {
		F = ap
		goto g
	}
	E = C + 16
	ar = aq
P:
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if be == an {
		goto Q
	}
	as = ar + -1
	if as == 0 {
		F = ap
		goto g
	}
	E = E + 4
	ar = as
	goto P
R:
	F = 0
	goto g
z:
	ao = *(*int32)(unsafe.Add(a, uint32(D+128)))
	if ao != 0 {
		D = ao
		goto y
	}
	goto R
Q:
	G = 1
	goto j
M:
	ax = 19620436
	ay = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < ay {
		f = ax
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = ay + 1
	f = ax
	goto a
N:
	bi = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if bj&1 == 0 {
		bk = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, bk, 16928100)
		a = m.M
		i = float64(-1)
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(at)) {
		bl = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		i = base.F64_convert_i32_s(bl * (1 - at&3))
		goto d
	}
	bz = Fn1840(m, l1, o+8)
	a = m.M
	aQ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if !(aQ < 1025) {
		bm = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bm, 16799542)
		a = m.M
		i = float64(-1)
		goto d
	}
	bA = Fn9437(m, bz, base.I32_wrap_i64(aQ))
	a = m.M
	i = bA
	goto d
I:
	aR = j << 1
	if uint64(S) < uint64(aR) {
		goto S
	}
	if aR == S {
		goto T
	}
	aN = c
U:
	e = aN
	goto c
S:
	aA = base.I32_wrap_i64(int64(uint64(l)>>52)) & 2047
	if H != 0 {
		goto V
	}
	aB = 0
	aS = j << 12
	if aS < 0 {
		I = aB
		goto W
	}
	aT = aS
	aC = aB
X:
	aD = aC + -1
	aU = aT << 1
	if -1 < aU {
		aT = aU
		aC = aD
		goto X
	}
	I = aD
W:
	T = j << (uint(base.I64_extend_i32_u(1-I)) % 64)
	p = I
Y:
	if aA != 0 {
		goto Z
	}
	aE = 0
	aV = l << 12
	if aV < 0 {
		J = aE
		goto aa
	}
	aW = aV
	aF = aE
ab:
	aG = aF + -1
	aX = aW << 1
	if -1 < aX {
		aW = aX
		aF = aG
		goto ab
	}
	J = aG
aa:
	U = l << (uint(base.I64_extend_i32_u(1-J)) % 64)
	q = J
ac:
	if p <= q {
		X = T
		K = p
		goto o
	}
	V = T
	aH = p
ad:
	W = V - U
	if W < 0 {
		aY = V
		goto p
	}
	if W != 0 {
		aY = W
		goto p
	}
	e = base.F64_mul(c, float64(0))
	goto c
T:
	aN = base.F64_mul(c, float64(0))
	goto U
V:
	T = j&4503599627370495 | 4503599627370496
	p = H
	goto Y
Z:
	U = l&4503599627370495 | 4503599627370496
	q = aA
	goto ac
o:
	Y = X - U
	if Y < 0 {
		u = X
		goto q
	}
	if Y != 0 {
		u = Y
		goto q
	}
	e = base.F64_mul(c, float64(0))
	goto c
ae:
	X = aZ
	K = q
	goto o
p:
	aZ = aY << 1
	aI = aH + -1
	if q < aI {
		V = aZ
		aH = aI
		goto ad
	}
	goto ae
q:
	if 4503599627370495 < uint64(u) {
		aa = u
		r = K
		goto af
	}
	Z = u
	aJ = K
ag:
	aK = aJ + -1
	a0 = Z << 1
	if uint64(Z) < 2251799813685248 {
		Z = a0
		aJ = aK
		goto ag
	}
	aa = a0
	r = aK
af:
	if r < 1 {
		goto ah
	}
	a1 = aa + -4503599627370496 | base.I64_extend_i32_u(r)<<52
ai:
	e = base.F64_reinterpret_i64(a1 | j&int64(-9223372036854775807-1))
	goto c
ah:
	a1 = int64(uint64(aa) >> (uint(base.I64_extend_i32_u(1-r)) % 64))
	goto ai
J:
	P = base.F64_copysign(float64(0), d)
	k = O
	goto m
K:
	R = base.F64_copysign(float64(0), base.F64_div(c, d))
	goto n
L:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	if s == 1 {
		bt = Fn5127(m, b+8, b+4)
		a = m.M
		t = bt
		goto f
	}
	bu = Fn5128(m, b+8, b+4, 0, s)
	a = m.M
	t = bu
	goto f
}
func Fn1545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, az, c, t, aA, aB, K, k, l, aC, aD, L, g, N, O, P int32
	var Q, u, R, aE, S, aF, b, v, T, U, n, w, x, aG, aH, j int32
	var aI, h, aJ, V, aK, o, W, X, y, Y, i, Z, aL, p, q, aM int32
	var aN, aa, ab, ac, z, ad, ae, f, aO, aP, aQ, aR, af, ag, ah, ai int32
	var A, aj, aS, ak, aT, r, d, aU, aV, al, aW, am, B, aX, aY, C int32
	var an, ao, aZ, s, ap, aq, a0, D, a1, a2, E, F, ar, as, e, a3 int32
	var a4, at, a5, au, G, a6, a7, H, av, aw, ax, ay, I int32
	J = 0
	az = m.G0
	c = az - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(t+12)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	K = 0
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	if l == K {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27]))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28]))) = aD + -1
	Fn2386(m, l)
	a = m.M
	g = l
q:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	N = *(*int32)(unsafe.Add(a, _consts[13]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	u = g + -8
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	R = g + -4
	aE = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | aE&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = J
	*(*int32)(unsafe.Add(a, uint32(g+8))) = J
	S = N + 3824
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	b = g
r:
	if b == 0 {
		goto b
	}
	v = aB & -2
	T = v + 48
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U < 1 {
		goto s
	}
	n = 40
	w = U
	x = 0
t:
	aG = *(*int32)(unsafe.Add(a, uint32(t+12)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+n)))
	j = aH & -2
	if j == 0 {
		s = w
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v+72)))
	h = *(*int32)(unsafe.Add(a, uint32(aI+n+-24)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v+76)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+x+16))))
	if V == 128 {
		goto u
	}
	if V&64 == 0 {
		goto e
	}
u:
	aK = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aK != 19576648 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if o == 0 {
		s = w
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if W < 1073741824 {
		y = o
		Y = W
		goto f
	}
	i = o
g:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Z + 1
v:
	aL = 0
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	if q == aL {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30]))) = aN + -1
	Fn2386(m, q)
	a = m.M
	f = q
x:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = i
	*(*int32)(unsafe.Add(a, uint32(f+16))) = h
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	aO = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+85))))
	if aP&64 != 0 {
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+85))))
	if aR&64 == 0 {
		r = f
		goto a
	}
y:
	af = *(*int32)(unsafe.Add(a, _consts[13]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	A = f + -8
	*(*int32)(unsafe.Add(a, uint32(ai))) = A
	aj = f + -4
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | aS&3
	ak = af + 3824
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = A
	d = f
z:
	if d == 0 {
		goto c
	}
	if d == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+84)))
	if aV&33554432 == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
A:
	aW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	am = b + 8
	B = *(*int32)(unsafe.Add(a, uint32(am)))
	if aW <= B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = B + 1
	aX = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(aX+B<<2))) = d
	C = 0
i:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto j
	}
	Fn2323(m, d)
	a = m.M
j:
	if C < 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(T)))
	s = aZ
d:
	ap = x + 1
	if ap < s {
		n = n + 4
		w = s
		x = ap
		goto t
	}
s:
	aq = t + 28
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if a0 == 0 {
		I = b
		goto k
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	a2 = Fn1938(m, a1, c+12, c+8, c+4, 0)
	a = m.M
	if a2 == 0 {
		I = b
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ar + 1
D:
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < as {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = as + 1
E:
	e = Fn2800(m, E, F)
	a = m.M
	if e == 0 {
		goto c
	}
	if e == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+84)))
	if a4&33554432 == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	au = b + 8
	G = *(*int32)(unsafe.Add(a, uint32(au)))
	if a5 <= G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = G + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(a6+G<<2))) = e
	H = 0
m:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto n
	}
	Fn2323(m, e)
	a = m.M
n:
	if -1 < H {
		goto C
	}
c:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if ay != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	I = 0
k:
	m.G0 = c + 16
	return I
H:
	b = K
	goto r
p:
	L = Fn4588(m, 19608672)
	a = m.M
	if L == 0 {
		goto H
	}
	g = L
	goto q
f:
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
	i = y
	goto g
e:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		i = j
		goto g
	}
	y = j
	Y = X
	goto f
a:
	d = r
	goto z
w:
	aa = Fn4590(m, 19637168, 2)
	a = m.M
	if aa != 0 {
		f = aa
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto o
	}
	Fn2323(m, h)
	a = m.M
o:
	z = 0
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		r = z
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		r = z
		goto a
	}
	Fn2323(m, i)
	a = m.M
	r = z
	goto a
h:
	Fn4503(m, 16937432, 569)
	a = m.M
	C = -1
	goto i
B:
	aY = Fn1700(m, b, d)
	a = m.M
	C = aY
	goto i
l:
	Fn4503(m, 16937432, 569)
	a = m.M
	H = -1
	goto m
G:
	a7 = Fn1700(m, b, e)
	a = m.M
	H = a7
	goto m
}
func Fn1675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, aG, b, aH, c, F, G, H, aI, I, aJ, aK, l, J, t, K int32
	var u, v, L, N, O, w, P, aL, Q, x, y, aM, z, R, A, aN int32
	var S, aO, g, T, aP, B, C, U, V, h, aQ, aR, W, X, Y, aS int32
	var Z, aT, aU, n, aa, aV, aW, d, D, aX, aY, aZ, ab, ac, e, a0 int32
	var ad, ae, a1, af, a2, ag, ah, a3, ai, aj, ak, a4, i, al, am, an int32
	var o, p, E, j, a5, ao, ap, a6, k, aq, ar, q, as, at, r, au int32
	var av, aw, ax, ay, a7, a8, az, a9, aA, ba, aB, bb, aC, s, aD, aE int32
	var bc, aF int32
	_ = a3
	f = 0
	aG = m.G0
	b = aG - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(aH+3848)))
	if c == 0 {
		aF = f
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
r:
	G = b + 12
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if H == 19611248 {
		goto s
	}
	if H != 19614240 {
		goto t
	}
s:
	aI = Fn1954(m, c, l1, G)
	a = m.M
	l = aI
d:
	if l < 1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if t == 19619052 {
		z = J
		goto u
	}
	K = 19619052
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto v
	}
	v = t
w:
	if v != K {
		goto x
	}
	y = 1
m:
	if y == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = aM
u:
	R = 8
	A = *(*int32)(unsafe.Add(a, uint32(z+R)))
	aN = Fn2340(m, z, 19703684, b+R)
	a = m.M
	if aN < 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aO = m.G0
	g = aO - 16
	m.G0 = g
	if S != 0 {
		goto y
	}
	h = 0
b:
	m.G0 = g + 16
	if h != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+3848)))
	if c != aR {
		goto a
	}
	W = 4
	X = b + W
	Y = *(*int32)(unsafe.Add(a, uint32(c+W)))
	if Y == 19611248 {
		goto z
	}
	if Y != 19614240 {
		goto A
	}
z:
	aS = Fn1954(m, c, l1, X)
	a = m.M
	n = aS
e:
	if n < 1 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa != aV {
		k = aa
		goto B
	}
	aW = m.G0
	d = aW - 16
	m.G0 = d
	D = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if D == 19614240 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if aX&536870912 != 0 {
		goto f
	}
	aY = Fn2866(m, D, 19614240)
	a = m.M
	if aY != 0 {
		goto f
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	E = -1
n:
	m.G0 = d + 16
	if E < 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a5 != 19608144 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto a
	}
	Fn2323(m, j)
	a = m.M
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = a6
B:
	if k == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto g
	}
	Fn2323(m, k)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto h
	}
	Fn2323(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto i
	}
	Fn2323(m, r)
	a = m.M
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto o
	}
	Fn2323(m, c)
	a = m.M
o:
	ay = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[31]))
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	az = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if az == ay {
		aA = ay
		goto C
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	aA = a9
C:
	ba = Fn4470(m, aA, a7)
	a = m.M
	if ba == 0 {
		goto c
	}
	aB = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bb + 88
	s = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	if s == aB {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto c
	}
	Fn2323(m, s)
	a = m.M
c:
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = bc
q:
	m.G0 = b + 16
	return aF
t:
	I = Fn506(m, c, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = I
	if I != 0 {
		l = 1
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[32]))
	aK = Fn4474(m, aJ)
	a = m.M
	if aK == 0 {
		l = -1
		goto d
	}
	Fn4479(m)
	a = m.M
	l = 0
	goto d
j:
	y = x
	goto m
v:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if O < 1 {
		x = N
		goto j
	}
	w = u + 16
	P = O
D:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if aL == K {
		goto E
	}
	Q = P + -1
	if Q == 0 {
		x = N
		goto j
	}
	w = w + 4
	P = Q
	goto D
F:
	x = 0
	goto j
x:
	L = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if L != 0 {
		v = L
		goto w
	}
	goto F
E:
	y = 1
	goto m
y:
	T = Fn2340(m, S, 19705108, g+12)
	a = m.M
	if T < 1 {
		h = T
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = Fn2345(m, aP)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		h = B
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = V
	if V != 0 {
		h = B
		goto b
	}
	Fn2323(m, C)
	a = m.M
	h = B
	goto b
A:
	Z = Fn506(m, c, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X))) = Z
	if Z != 0 {
		n = 1
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, _consts[32]))
	aU = Fn4474(m, aT)
	a = m.M
	if aU == 0 {
		n = -1
		goto e
	}
	Fn4479(m)
	a = m.M
	n = 0
	goto e
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aZ != 19646544 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if ab != -1 {
		ak = ab
		goto p
	}
G:
	ac = Fn2347(m, l2)
	a = m.M
	if ac != -1 {
		ak = ac
		goto p
	}
	e = Fn4477(m)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	if a0 == ad {
		goto H
	}
	Fn4456(m, e)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	E = -1
	goto n
p:
	a4 = Fn1934(m, A, l2, ak, d+12)
	a = m.M
	if a4 != -3 {
		goto I
	}
	o = 0
	p = -1
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	E = p
	goto n
H:
	ae = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if ae != 19614240 {
		goto J
	}
	ag = 17017318
	ah = ad
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	a3 = Fn4454(m, ah, ag, d)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto k
	}
	Fn2323(m, e)
	a = m.M
	goto k
J:
	a1 = Fn2866(m, ae, 19614240)
	a = m.M
	if a1 != 0 {
		goto L
	}
	af = 17017359
M:
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = af
	ah = a2
	goto K
L:
	af = 17017318
	goto M
I:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		al = 0
		o = al
		p = al
		goto l
	}
	am = 1
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		o = i
		p = am
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
	o = i
	p = am
	goto l
}
func Fn1706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, h, z, as, at, au, av, aw, A, ax, ay, f, B, i, j, az int32
	var aA, C, D, o, E, F, aB, aC, G, H, c, I, aD, d, aE, J int32
	var K, L, N, p, O, aF, P, aG, Q, k, l, aH, aI, R, b, aJ int32
	var S, T, U, V, q, W, aK, X, aL, Y, Z, aa, aM, ab, e, ac int32
	var ad, r, aN, s, t, ae, af, u, ag, aO, n, ah, ai, aP, aj, ak int32
	var al, aQ, v, w, am, an, x, ao, aR, y, ap, aq, g int32
	_ = aw
	ar = m.G0
	h = ar - 16
	m.G0 = h
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if as&2 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	aw = Fn4454(m, av, 16784819, h)
	a = m.M
	g = au
a:
	m.G0 = h + 16
	return g
e:
	A = 8
	ax = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	f = ax + ay
	if f != 0 {
		goto f
	}
	B = 0
	i = *(*int32)(unsafe.Add(a, _consts[13]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if j == B {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = aA + -1
	Fn2386(m, j)
	a = m.M
	d = j
h:
	aE = 0
	J = *(*int32)(unsafe.Add(a, _consts[13]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	p = d + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	O = d + -4
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | aF&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aE
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	P = J + 3824
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	g = d
	goto a
f:
	Q = 0
	k = *(*int32)(unsafe.Add(a, _consts[13]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	if l == Q {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28]))) = aI + -1
	Fn2386(m, l)
	a = m.M
	b = l
j:
	aJ = 0
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	q = b + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	W = b + -4
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aK&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	X = S + 3824
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = q
	if 536870911 < uint32(f) {
		goto k
	}
	Y = Fn2579(m, f<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = Y
	if Y != 0 {
		goto l
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	aM = Fn4493(m)
	a = m.M
	e = aM
m:
	if e != 0 {
		goto n
	}
	g = 0
	goto a
g:
	C = 19608672
	D = 0
	o = *(*int32)(unsafe.Add(a, _consts[33]))
	E = *(*int32)(unsafe.Add(a, _consts[34]))
	if o&4 == D {
		H = E
		goto o
	}
	F = *(*int32)(unsafe.Add(a, _consts[35]))
	aB = *(*int32)(unsafe.Add(a, uint32(F+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = aB + aC
	H = E + G<<2 + (G+3)&-4 + 4
o:
	c = Fn4589(m, H, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != D))<<3)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = C
	I = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < I {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = I + 1
p:
	Fn2386(m, c)
	a = m.M
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if aD&4 == 0 {
		goto c
	}
	Fn2054(m, c, C)
	a = m.M
c:
	if c == 0 {
		g = B
		goto a
	}
	d = c
	goto h
n:
	ac = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ad = l0 + 8
	r = *(*int32)(unsafe.Add(a, uint32(ad)))
	if r < 1 {
		aj = ac
		ak = r
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = aN
	t = ac
	ae = 0
	af = r
r:
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		n = af
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	n = aO
s:
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	ah = 4
	ai = ae + 1
	if ai < n {
		s = s + ah
		t = t + ah
		ae = ai
		af = n
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aj = aP
	ak = n
q:
	al = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if al < 1 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	v = aQ
	w = aj + ak<<2
	am = 0
	an = al
u:
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		y = an
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	y = aR
v:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	ap = 4
	aq = am + 1
	if aq < y {
		v = v + ap
		w = w + ap
		am = aq
		an = y
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = f
	g = e
	goto a
d:
	e = ab
	goto m
i:
	R = Fn4588(m, 19608672)
	a = m.M
	if R == 0 {
		ab = Q
		goto d
	}
	b = R
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = f
	ab = b
	goto d
}
func Fn1752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, B, j, k, as, at, C, D, r, E, F, au, av, G, H, c int32
	var I, aw, d, ax, J, K, L, N, s, O, ay, P, az, aA, aB, aC int32
	var e, Q, l, n, aD, aE, R, b, aF, S, T, U, V, t, W, aG int32
	var X, aH, Y, Z, aa, aI, ab, f, ac, o, i, u, ad, ae, af, ag int32
	var v, ah, w, ai, x, p, y, aj, ak, al, aJ, am, an, ao, aK, z int32
	var A, g, ap, q, aq, ar int32
	if l1 < 1 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h != 0 {
		goto g
	}
f:
	B = 0
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	if k == B {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = at + -1
	Fn2386(m, k)
	a = m.M
	d = k
i:
	ax = 0
	J = *(*int32)(unsafe.Add(a, _consts[13]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	s = d + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	O = d + -4
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | ay&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ax
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	P = J + 3824
	az = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = az + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	return d
b:
	return ar
g:
	aA = base.I32_div_u_s(int32(2147483647), l1)
	if h <= aA {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = Fn1228(m, aB)
	a = m.M
	return aC
h:
	C = 19608672
	D = 0
	r = *(*int32)(unsafe.Add(a, _consts[33]))
	E = *(*int32)(unsafe.Add(a, _consts[34]))
	if r&4 == D {
		H = E
		goto k
	}
	F = *(*int32)(unsafe.Add(a, _consts[35]))
	au = *(*int32)(unsafe.Add(a, uint32(F+16)))
	av = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = au + av
	H = E + G<<2 + (G+3)&-4 + 4
k:
	c = Fn4589(m, H, (int32(uint32(r)>>14)&1+base.B2i32(r&24 != D))<<3)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = C
	I = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < I {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = I + 1
l:
	Fn2386(m, c)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if aw&4 == 0 {
		goto c
	}
	Fn2054(m, c, C)
	a = m.M
c:
	if c == 0 {
		ar = B
		goto b
	}
	d = c
	goto i
j:
	e = h * l1
	Q = 0
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	if n == Q {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28]))) = aE + -1
	Fn2386(m, n)
	a = m.M
	b = n
n:
	aF = 0
	S = *(*int32)(unsafe.Add(a, _consts[13]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	t = b + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	W = b + -4
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aG&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aF
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	X = S + 3824
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aH + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = t
	if 536870911 < uint32(e) {
		goto o
	}
	Y = Fn2579(m, e<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = Y
	if Y != 0 {
		goto p
	}
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	aI = Fn4493(m)
	a = m.M
	f = aI
q:
	if f == 0 {
		return 0
	}
	ac = 12
	o = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	i = *(*int32)(unsafe.Add(a, uint32(f+ac)))
	if h != 1 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + l1
	if 1073741823 < ae {
		goto t
	}
	af = ae
u:
	*(*int32)(unsafe.Add(a, uint32(u))) = af
s:
	ag = i + e<<2
	if uint32(ag) <= uint32(i) {
		goto a
	}
	v = i
v:
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	ah = v + 4
	if uint32(ah) < uint32(ag) {
		v = ah
		goto v
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e
	ar = f
	goto b
e:
	f = ab
	goto q
m:
	R = Fn4588(m, 19608672)
	a = m.M
	if R == 0 {
		ab = Q
		goto e
	}
	b = R
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	ab = b
	goto e
r:
	w = h << 2
	ai = o + w
	if uint32(ai) <= uint32(o) {
		z = i
		goto w
	}
	x = i
	p = o
x:
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		am = y
		goto y
	}
	ak = aj + l1
	if 1073741823 < ak {
		goto z
	}
	al = ak
A:
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	am = aJ
y:
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	an = 4
	ao = p + an
	if uint32(ao) < uint32(ai) {
		x = x + an
		p = ao
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+12)))
	z = aK
w:
	A = e << 2
	if A <= w {
		goto a
	}
	g = w
B:
	ap = A - g
	if g < ap {
		goto C
	}
	q = ap
D:
	if q == 0 {
		goto E
	}
	base.MemoryCopy(m, z+g, z, q)
E:
	aq = q + g
	if aq < A {
		g = aq
		goto B
	}
	goto a
t:
	af = 1342177280
	goto u
z:
	al = 1342177280
	goto A
C:
	q = g
	goto D
}
func Fn1795(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, ae, u, c, af, ag, ah, ai, aj, g, e, ak, v, h, i, w int32
	var x, al, y, j, z, A, B, C, am, D, E, F, k, G, l, H int32
	var I, an, ao, J, b, ap, aq, ar, as, K, d, at, au, av, n, f int32
	var aw, L, o, p, N, O, ax, P, q, Q, R, S, T, ay, U, V int32
	var W, r, X, s, Y, Z, az, aA, aa, t, ab, ac int32
	_, _, _, _ = ad, ah, ar, av
	if l0 != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
		if aj&1 == 0 {
			b = Fn509(m, l0)
			a = m.M
			if b != 0 {
				ap = *(*int32)(unsafe.Add(a, uint32(b+4)))
				aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
				if aq&1 != 0 {
					n = b + 12
					f = *(*int32)(unsafe.Add(a, uint32(b+8)))
					if 15 < uint32(f) {
						L = 3
						o = int32(uint32(f) >> (uint(L) % 32))
						p = o + -2
						N = (o + -1) & L
						if N != 0 {
							O = o << 2
							ax = *(*int32)(unsafe.Add(a, uint32(n+O+-4)))
							P = ax
							q = O + b + 4
							Q = N
							R = p
							for {
								S = -1
								T = R + S
								ay = *(*int32)(unsafe.Add(a, uint32(q)))
								U = ay | P<<30
								V = Q + S
								if V != 0 {
									P = U
									q = q + -4
									Q = V
									R = T
									continue
								}
								break
								break
							}
							W = U
							r = T
						} else {
							W = n
							r = p
						}
						if uint32(p) < 3 {
							aa = W
						} else {
							X = r + 1
							s = r<<2 + b + 16
							for {
								Y = s + -16
								Z = X + -4
								if Z != 0 {
									X = Z
									s = Y
									continue
								}
								break
								break
							}
							az = *(*int32)(unsafe.Add(a, uint32(Y)))
							aA = *(*int32)(unsafe.Add(a, uint32(s+-12)))
							aa = az | aA<<30
						}
						t = aa * (1 - f&3)
					} else {
						aw = *(*int32)(unsafe.Add(a, uint32(n)))
						t = aw * (1 - f&3)
					}
				} else {
					ar = 0
					as = m.G0
					K = 16
					d = as - K
					m.G0 = d
					*(*int32)(unsafe.Add(a, uint32(d))) = 16937622
					*(*int32)(unsafe.Add(a, uint32(d)+4)) = 857
					at = *(*int32)(unsafe.Add(a, _consts[0]))
					au = *(*int32)(unsafe.Add(a, _consts[6]))
					av = Fn4459(m, at, au, 16855515, d)
					a = m.M
					m.G0 = d + K
					t = -1
				}
				ab = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < ab {
				} else {
					ac = ab + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = ac
					if ac != 0 {
					} else {
						Fn2323(m, b)
						a = m.M
					}
				}
				return t
			}
			return -1
		}
		g = l0 + 12
		e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if 15 < uint32(e) {
			v = 3
			h = int32(uint32(e) >> (uint(v) % 32))
			i = h + -2
			w = (h + -1) & v
			if w != 0 {
				x = h << 2
				al = *(*int32)(unsafe.Add(a, uint32(g+x+-4)))
				y = al
				j = x + l0 + 4
				z = w
				A = i
				for {
					B = -1
					C = A + B
					am = *(*int32)(unsafe.Add(a, uint32(j)))
					D = am | y<<30
					E = z + B
					if E != 0 {
						y = D
						j = j + -4
						z = E
						A = C
						continue
					}
					break
					break
				}
				F = D
				k = C
			} else {
				F = g
				k = i
			}
			if uint32(i) < 3 {
				J = F
			} else {
				G = k + 1
				l = k<<2 + l0 + 16
				for {
					H = l + -16
					I = G + -4
					if I != 0 {
						G = I
						l = H
						continue
					}
					break
					break
				}
				an = *(*int32)(unsafe.Add(a, uint32(H)))
				ao = *(*int32)(unsafe.Add(a, uint32(l+-12)))
				J = an | ao<<30
			}
			return J * (1 - e&3)
		}
		ak = *(*int32)(unsafe.Add(a, uint32(g)))
		return ak * (1 - e&3)
	}
	ad = 0
	ae = m.G0
	u = 16
	c = ae - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16937622
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 884
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = Fn4459(m, af, ag, 16855515, c)
	a = m.M
	m.G0 = c + u
	return -1
}
func Fn1962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aA, g, aB, aC, b, A, aD, B, C, p, j, c, f, aE, D int32
	var E, F, G, H, q, aF, I, J, aG, K, L, N, O, r, aH, P int32
	var Q, s, aI, R, S, T, U, t, aJ, V, W, k, aK, X, Y, aL int32
	var Z, aM, e, l, aN, n, aa, u, ab, ac, aO, v, ad, ae, aP, af int32
	var aQ, ag, aR, ah, ai, aj, ak, w, al, am, o, h, an, aS, ao, aT int32
	var ap, i, aU, aq, aV, aW, ar, as, x, at, au, av, aw, ax, y, ay int32
	var az, d int32
	z = 0
	aA = m.G0
	g = aA - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = z
	aB = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aB == z {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aC != 19646544 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	A = Fn1930(m, b, l1, l2)
	a = m.M
	if A != -1 {
		e = A
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aD < 1 {
		e = -1
		goto d
	}
	B = 8
	*(*int32)(unsafe.Add(a, uint32(b+B))) = 0
	C = -1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	j = int32(int64(C<<(uint(p)%32)) ^ int64(C))
	c = l2 & j
	if uint32(p) < uint32(B) {
		goto m
	}
	f = b + 20
	if 15 < uint32(p) {
		goto n
	}
	aE = int32(*(*int16)(unsafe.Add(a, uint32(f+c<<1))))
	if aE < 0 {
		I = c
		goto o
	}
	D = l2
	E = c
p:
	F = 5
	G = int32(uint32(D) >> (uint(F) % 32))
	H = 1
	q = (G + E*F + H) & j
	aF = int32(*(*int16)(unsafe.Add(a, uint32(f+q<<(uint(H)%32)))))
	if 0 <= aF {
		D = G
		E = q
		goto p
	}
	I = q
o:
	J = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint16)(unsafe.Add(a, uint32(f+I<<1))) = uint16(J)
	k = J
e:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < X {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + 1
q:
	*(*int32)(unsafe.Add(a, uint32(int32(int64(b)+int64(int32(1)<<(uint(aK)%32)))+k<<3+20))) = l1
	Y = b + 12
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL + -1
	Z = b + 16
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM + 1
	e = k
d:
	if e == -1 {
		goto f
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	n = *(*int32)(unsafe.Add(a, uint32(aN+e<<2+4)))
	if n != 0 {
		goto r
	}
	if l == 0 {
		goto s
	}
	Fn1942(m, l, 0, l0, l1, l3)
	a = m.M
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aa {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aa + 1
t:
	u = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ab = u + 4
	ac = 2
	*(*int32)(unsafe.Add(a, uint32(ab+e<<(uint(ac)%32)))) = l3
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = 1
	ad = u + v
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(ab+aO<<(uint(ac)%32)+ae))) = uint8(e)
	aP = ae + v
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aP)
	af = l0 + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aQ + v
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	if ak != 0 {
		goto g
	}
	Fn2323(m, l1)
	a = m.M
g:
	w = 0
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < al {
		d = w
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = am
	if am != 0 {
		d = w
		goto a
	}
	Fn2323(m, l3)
	a = m.M
	d = w
a:
	m.G0 = g + 16
	return d
h:
	Fn2323(m, l1)
	a = m.M
	d = az
	goto a
i:
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aw
	if aw != 0 {
		goto j
	}
	Fn2323(m, l3)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ax {
		d = -1
		goto a
	}
	y = -1
	ay = ax + y
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	if ay != 0 {
		d = y
		goto a
	}
	az = y
	goto h
v:
	if h == l3 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if ap == 0 {
		goto w
	}
	Fn1942(m, ap, 1, l0, l1, l3)
	a = m.M
w:
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	if aU == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aq == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aq+o<<2+4))) = l3
b:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto k
	}
	Fn2323(m, h)
	a = m.M
k:
	x = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < at {
		d = x
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	if au == 0 {
		az = x
		goto h
	}
	d = x
	goto a
f:
	an = 0
	aS = Fn1967(m, l0, l2, l1, l3)
	a = m.M
	if aS < an {
		goto i
	}
	ao = l0 + 8
	aT = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aT + 1
	d = an
	goto a
c:
	o = Fn1934(m, l0, l1, l2, g+12)
	a = m.M
	if o == -3 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h != 0 {
		goto v
	}
	goto f
m:
	s = b + 20
	aI = int32(*(*int8)(unsafe.Add(a, uint32(s+c))))
	if aI < 0 {
		V = c
		goto z
	}
	R = l2
	S = c
A:
	T = 5
	U = int32(uint32(R) >> (uint(T) % 32))
	t = (U + S*T + 1) & j
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(s+t))))
	if 0 <= aJ {
		R = U
		S = t
		goto A
	}
	V = t
z:
	W = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint8)(unsafe.Add(a, uint32(s+V))) = uint8(W)
	k = W
	goto e
n:
	aG = *(*int32)(unsafe.Add(a, uint32(f+c<<2)))
	if aG < 0 {
		P = c
		goto B
	}
	K = l2
	L = c
C:
	N = 5
	O = int32(uint32(K) >> (uint(N) % 32))
	r = (O + L*N + 1) & j
	aH = *(*int32)(unsafe.Add(a, uint32(f+r<<2)))
	if 0 <= aH {
		K = O
		L = r
		goto C
	}
	P = r
B:
	Q = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(f+P<<2))) = Q
	k = Q
	goto e
r:
	if l == 0 {
		goto D
	}
	Fn1942(m, l, 1, l0, l1, l3)
	a = m.M
D:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag + 1
E:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(aR+e<<2+4))) = l3
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto l
	}
	Fn2323(m, n)
	a = m.M
l:
	goto u
x:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*int32)(unsafe.Add(a, uint32(int32(int64(i)+int64(int32(1)<<(uint(aW)%32)))+o*12+28))) = l3
	goto b
y:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*int32)(unsafe.Add(a, uint32(int32(int64(i)+int64(int32(1)<<(uint(aV)%32)))+o<<3+24))) = l3
	goto b
}
func Fn1976(m *base.Module, l0 int32) {
	a := m.M
	var am, d, an, ao, b, c, x, y, ap, e, z, A, f, B, C, D int32
	var E, F, G, t, H, I, g, u, J, aq, K, L, ar, v, N, h int32
	var O, P, Q, R, i, S, j, T, U, V, W, w, as, X, k, at int32
	var l, Y, n, Z, aa, o, ab, ac, ad, p, ae, q, af, ag, r, ah int32
	var ai, aj, au, av, s, ak, aw, ax int32
	var ay, al, az int64
	am = m.G0
	d = am - 128
	m.G0 = d
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&32 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if b == 19614452 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if x == 0 {
		goto k
	}
	y = 0
	Fn1942(m, x, 4, l0, y, y)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	if c != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 19614452
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w + -1
	if w != 1 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	X = int32(1) << (uint(as) % 32)
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if at == 0 {
		goto n
	}
	if k < 1 {
		goto c
	}
	l = int32(int64(X)+int64(b)) + 24
	Y = k
o:
	n = *(*int32)(unsafe.Add(a, uint32(l+-4)))
	if n == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto d
	}
	Fn2323(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto e
	}
	Fn2323(m, o)
	a = m.M
e:
	ad = Y + -1
	if ad != 0 {
		l = l + 8
		Y = ad
		goto o
	}
c:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if au != 3 {
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if av != 1 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[13]))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37])))
	if 79 < uint32(ak) {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37]))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38]))) = b
a:
	m.G0 = d + 128
	return
p:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(ax)
	goto a
l:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if ap == 0 {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e < 1 {
		goto p
	}
	z = e & 3
	if uint32(e) < 4 {
		H = 0
		goto r
	}
	A = 0
	f = A
	B = A
s:
	C = c + f
	D = 4
	E = C + D
	ay = *(*int64)(unsafe.Add(a, uint32(E)))
	al = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = al
	F = d + f
	*(*int64)(unsafe.Add(a, uint32(F))) = ay
	G = C + 12
	az = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(G))) = al
	*(*int64)(unsafe.Add(a, uint32(F+8))) = az
	t = B + D
	if e&2147483644 != t {
		f = f + 16
		B = t
		goto s
	}
	if z == 0 {
		goto t
	}
	H = t
r:
	I = H << 2
	g = I + c + 4
	u = d + I
	J = z
u:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	K = 4
	L = J + -1
	if L != 0 {
		g = g + K
		u = u + K
		J = L
		goto u
	}
t:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(ar)
	v = d
	N = e
v:
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	if h == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	Q = N + -1
	if Q != 0 {
		v = v + 4
		N = Q
		goto v
	}
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 19614452
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if R < 1 {
		goto w
	}
	i = c + 4
	S = R
x:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if j == T {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	W = S + -1
	if W != 0 {
		i = i + 4
		S = W
		goto x
	}
w:
	Fn2582(m, c)
	a = m.M
	goto m
b:
	goto a
n:
	if k < 1 {
		goto c
	}
	p = int32(int64(X)+int64(b)) + 28
	ae = k
y:
	q = *(*int32)(unsafe.Add(a, uint32(p+-4)))
	if q == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto i
	}
	Fn2323(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if r == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto j
	}
	Fn2323(m, r)
	a = m.M
j:
	aj = ae + -1
	if aj != 0 {
		p = p + 12
		ae = aj
		goto y
	}
	goto c
f:
	Fn2582(m, b)
	a = m.M
	goto b
}
func Fn2192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var N, q, r, g, c, d, s, t, O, h, u, P, i, Q, R, v int32
	var S, w, j, e, x, y, T, z, U, A, B, k, l, C, V, D int32
	var E, F, G, f, n, H, W, I, X, J, Y, b, o, K, p, Z int32
	var L, aa int32
	if l1 == 1 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N < 1 {
		goto a
	}
	if l8 != 0 {
		goto e
	}
	q = 0
f:
	if l5 != 0 {
		goto g
	}
	r = 0
h:
	g = 4
	c = l3
	d = l6
	s = 0
i:
	if l5 == 0 {
		h = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l5)))
	if t < 0 {
		h = c
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	h = O + t
b:
	if l8 == 0 {
		i = d
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l8)))
	if u < 0 {
		i = d
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	i = P + u
c:
	Fn2192(m, l0+g, l1+-1, l2, h, l4+g, r, i, l7+g, q, l9)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l7)))
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	v = s + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v < S {
		c = c + R
		d = d + Q
		s = v
		goto i
	}
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l9 == 0 {
		goto j
	}
	if w < 1 {
		goto a
	}
	if l8 == 0 {
		goto k
	}
	j = l9
	e = l6
	x = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(l8)))
	if y < 0 {
		z = e
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	z = T + y
m:
	if l2 == 0 {
		goto n
	}
	base.MemoryCopy(m, j, z, l2)
n:
	U = *(*int32)(unsafe.Add(a, uint32(l7)))
	A = x + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A < B {
		j = j + l2
		e = e + U
		x = A
		goto l
	}
	F = B
o:
	if F < 1 {
		goto a
	}
	if l5 == 0 {
		goto p
	}
	G = 0
	f = l3
	n = l9
q:
	H = *(*int32)(unsafe.Add(a, uint32(l5)))
	if H < 0 {
		I = f
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	I = W + H
r:
	if l2 == 0 {
		goto s
	}
	base.MemoryCopy(m, I, n, l2)
s:
	X = *(*int32)(unsafe.Add(a, uint32(l4)))
	J = G + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J < Y {
		G = J
		f = f + X
		n = n + l2
		goto q
	}
	goto a
e:
	q = l8 + 4
	goto f
g:
	r = l5 + 4
	goto h
p:
	o = l3
	K = 0
	p = l9
t:
	if l2 == 0 {
		goto u
	}
	base.MemoryCopy(m, o, p, l2)
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	L = K + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L < aa {
		o = o + Z
		K = L
		p = p + l2
		goto t
	}
	goto a
j:
	b = w * l2
	if uint32(l3+b) < uint32(l6) {
		goto v
	}
	if uint32(l3) <= uint32(l6+b) {
		goto w
	}
v:
	if b == 0 {
		goto a
	}
	base.MemoryCopy(m, l3, l6, b)
	return
k:
	k = l9
	l = l6
	C = 0
x:
	if l2 == 0 {
		goto y
	}
	base.MemoryCopy(m, k, l, l2)
y:
	V = *(*int32)(unsafe.Add(a, uint32(l7)))
	D = C + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D < E {
		k = k + l2
		l = l + V
		C = D
		goto x
	}
	F = E
	goto o
w:
	if b == 0 {
		goto a
	}
	base.MemoryCopy(m, l3, l6, b)
	return
}
func Fn2205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, n, o, p, q, c, r, d, s, t, e, f, u, g, v, h int32
	var w, i, x, j, y, z, A, B, C, k, l, D int32
	var E, F, G, H, I int64
	_ = C
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b&1 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if o&1 == 0 {
		goto d
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, p, 16795957)
	a = m.M
	return -1
d:
	if b&32 != 0 {
		q = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, q, 16782719)
		a = m.M
		return -1
	}
	c = l0 + 28
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = E
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = r
	F = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = I
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = d
	if l2&1 == d {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, t, 16903530)
		a = m.M
		return -1
	}
e:
	if l2&4 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = 0
f:
	e = b & 10
	f = 56
	if l2&f != f {
		goto g
	}
	if e == 0 {
		u = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, u, 16801646)
		a = m.M
		return -1
	}
g:
	g = 88
	if l2&g != g {
		goto h
	}
	if b&12 == 0 {
		v = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, v, 16801744)
		a = m.M
		return -1
	}
h:
	h = 152
	if l2&h != h {
		goto i
	}
	if b&14 == 0 {
		w = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, w, 16801696)
		a = m.M
		return -1
	}
i:
	i = 280
	if l2&i == i {
		goto j
	}
	if b&16 != 0 {
		x = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, x, 16805871)
		a = m.M
		return -1
	}
j:
	j = 24
	if l2&j == j {
		goto a
	}
	if e != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn4467(m, y, 16801646)
	a = m.M
	return -1
a:
	if l2&8 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if z == 0 {
		goto l
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[39]))
	C = Fn4454(m, B, 16788394, A)
	a = m.M
	return -1
k:
	*(*int32)(unsafe.Add(a, uint32(l1+32))) = 0
	goto a
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = l0
	l = l0 + 24
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = 1
	goto b
}
func Fn2339(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, P, g, n, Q, R, d, o, c, k, p, q, r, s, t int32
	var u, v, l, w, x, y, f, z, A, B, C, D, S, h, E, T int32
	var U, F, G, V, i, H, W, X, I, e, J, K, L, N, j int32
	O = m.G0
	b = O - 32
	m.G0 = b
	P = Fn2340(m, l0, 19702692, b+28)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g != 0 {
		goto i
	}
	n = 0
	if P < n {
		j = n
		goto a
	}
	Q = Fn2333(m, l0)
	a = m.M
	j = Q
a:
	m.G0 = b + 32
	return j
i:
	R = Fn2340(m, l0, 19702064, b+24)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		goto f
	}
	if d == 19619644 {
		goto f
	}
	o = 19707264
	if d == o {
		goto d
	}
	c = Fn2341(m, d, o, 3)
	a = m.M
	if c != 0 {
		goto j
	}
	e = 0
c:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	if d == 0 {
		j = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		j = e
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		j = e
		goto a
	}
	Fn2323(m, d)
	a = m.M
	j = e
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	V = m.G0
	i = V - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	H = i + 12
	Fn3245(m, H)
	a = m.M
	W = Fn3325(m, H, 17021311, b)
	a = m.M
	if -1 < W {
		goto k
	}
	Fn3249(m, i+12)
	a = m.M
	I = 0
l:
	m.G0 = i + 48
	e = I
	goto c
f:
	G = 0
	if R < G {
		e = G
		goto c
	}
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if k != 19571784 {
		goto m
	}
	C = base.B2i32(c == 19571608)
n:
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	D = b + 16
	S = m.G0
	h = S - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	E = h + 12
	Fn3245(m, E)
	a = m.M
	T = Fn3325(m, E, 17021308, D)
	a = m.M
	if -1 < T {
		goto o
	}
	Fn3249(m, h+12)
	a = m.M
	F = 0
p:
	m.G0 = h + 48
	e = F
	goto c
m:
	if c != 19571608 {
		goto q
	}
	f = 1
b:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	B = 0
	if f < B {
		e = B
		goto c
	}
	C = f
	goto n
q:
	p = 0
	if c == 19571624 {
		f = p
		goto b
	}
	if c == 19619644 {
		f = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if q == 0 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(q+36)))
	if r != 0 {
		l = r
		goto e
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(k+56)))
	if s == 0 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		l = t
		goto e
	}
s:
	u = *(*int32)(unsafe.Add(a, uint32(k+52)))
	if u != 0 {
		goto t
	}
	f = 1
	goto b
e:
	w = m.T0[l].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = 1
	if w < x {
		goto u
	}
	y = x
v:
	f = y
	goto b
t:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v == 0 {
		f = 1
		goto b
	}
	l = v
	goto e
u:
	y = w
	goto v
o:
	U = Fn3264(m, h+12)
	a = m.M
	F = U
	goto p
k:
	X = Fn3264(m, i+12)
	a = m.M
	I = X
	goto l
}
func Fn2517(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aD, b, aE, j, d, aF, c, aG, aH, y, z, A, aI, B, J, f int32
	var K, k, L, q, N, g, r, O, P, Q, s, R, S, C, l, T int32
	var U, D, V, W, n, o, p, aJ, t, e, aK, aL, aM, X, aN, i int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, Y, Z, E, aa, ab, aX, ac int32
	var F, ad, ae, aY, h, af, aZ, ag, ah, ai, aj, ak, al, G, am, an int32
	var ao, a0, a1, a2, a3, a4, a5, a6, ap, aq, ar, as, u, H, at, a7 int32
	var v, au, a8, av, a9, aw, ba int32
	var ax, ay, az, aA, bb, bc, bd, be, bf, aB, I, bg, w, x, aC, bh int64
	_, _, _, _ = aS, a0, a1, a2
	aD = m.G0
	b = aD - 32
	m.G0 = b
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	if aE != 1 {
		goto c
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	d = b + 8
	aF = m.G0
	c = aF - 32
	m.G0 = c
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
	if uint32(l2+-4194305) < 4290772992 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if aG == 1 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	y = aH << 15
	if uint32(l0+y) <= uint32(l1) {
		goto a
	}
	z = l1 - l0
	A = (z + 32767) & -32768
	aI = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	B = aI << 15
	if uint32(B) < uint32(A) {
		goto h
	}
	J = B
i:
	if uint32(z) < uint32(B) {
		goto j
	}
	f = J
k:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l0 + f
	K = (z + l2) & -32768
	if uint32(K) < uint32(y) {
		goto l
	}
	k = y
m:
	L = k - f
	if uint32(k) < uint32(L) {
		goto n
	}
	q = L
o:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = q
	if uint32(k) <= uint32(f) {
		goto a
	}
	N = 15
	g = int32(uint32(q) >> (uint(N) % 32))
	r = int32(uint32(f) >> (uint(N) % 32))
	if uint32(g+r) < 129 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c+24))) = q
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	Fn2466(m, 17032831, c)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	if g != 128 {
		goto r
	}
	ay = -1
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(d))) = ay
a:
	m.G0 = c + 32
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		t = j
		goto d
	}
	if o != 0 {
		t = j
		goto d
	}
	if n != 0 {
		t = j
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = base.B2i32(aJ == 0)
d:
	if t != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aK&p != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if o&aL != 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if n&aM != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if X&aN == 0 {
		H = X
		goto f
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[40]))
	if aP != 0 {
		goto s
	}
	Fn2428(m, 19626700)
	a = m.M
s:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[41]))
	if aR < aQ {
		h = aO
		goto b
	}
	aS = 0
	bb = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, _consts[42])) = bb + 1
	bc = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, _consts[43])) = bc + base.I64_extend_i32_u(e)
	aT = *(*int32)(unsafe.Add(a, _consts[44]))
	if aT != 0 {
		goto t
	}
	Fn2428(m, 19626500)
	a = m.M
t:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[45]))
	if aV == aU {
		goto g
	}
	aW = Fn2459(m)
	a = m.M
	if aW != 0 {
		goto g
	}
	Y = 1
	if i == 0 {
		h = Y
		goto b
	}
	if e == 0 {
		h = Y
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if Z != 0 {
		goto u
	}
	E = -4096
v:
	if Z != 0 {
		goto w
	}
	aa = 4096
x:
	af = base.B2i32(E&(i+e)-(i+aa+-1)&E < 1)
y:
	if af != 0 {
		goto z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = aZ
f:
	at = l0 + 40
	a7 = *(*int32)(unsafe.Add(a, uint32(at)))
	v = -1
	*(*int32)(unsafe.Add(a, uint32(at))) = a7 & (p ^ v)
	au = l0 + 44
	a8 = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a8 & (o ^ v)
	av = l0 + 48
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a9 & (n ^ v)
	aw = l0 + 52
	ba = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ba & (H ^ v)
c:
	m.G0 = b + 32
	return
h:
	J = A
	goto i
j:
	f = A
	goto k
l:
	k = K
	goto m
n:
	q = 0
	goto o
r:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(d))) = aA
	O = d + int32(uint32(f)>>20)<<2
	P = -1
	Q = 32 - r&31
	if uint32(g) < uint32(Q) {
		goto A
	}
	s = Q
B:
	if 31 < uint32(s) {
		goto C
	}
	R = int32(int64(P<<(uint(s)%32))^int64(int32(-1))) << (uint(r) % 32)
D:
	*(*int32)(unsafe.Add(a, uint32(O))) = R
	S = g - s
	if S == 0 {
		goto a
	}
	C = O + 4
	l = S
E:
	T = -1
	U = 32
	if uint32(l) < uint32(U) {
		goto F
	}
	D = U
G:
	if 31 < uint32(l) {
		goto H
	}
	V = int32(int64(T<<(uint(D)%32)) ^ int64(int32(-1)))
I:
	*(*int32)(unsafe.Add(a, uint32(C))) = V
	W = l - D
	if W != 0 {
		C = C + 4
		l = W
		goto E
	}
	goto a
q:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(d))) = az
	goto a
A:
	s = g
	goto B
C:
	R = P
	goto D
F:
	D = l
	goto G
H:
	V = T
	goto I
z:
	ag = l0 + 60
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = l0 + 56
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = l0 + 64
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = l0 + 68
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = (base.I32_popcnt(o&ah) + base.I32_popcnt(aj&p) + base.I32_popcnt(n&al) + base.I32_popcnt(G&an)) << 15
	if e == ao {
		ap = ah
		aq = aj
		ar = al
		as = an
		goto J
	}
	a0 = 0
	bf = *(*int64)(unsafe.Add(a, _consts[47]))
	aB = base.I64_extend_i32_u(e - ao)
	I = bf + aB
	*(*int64)(unsafe.Add(a, _consts[47])) = I
	bg = *(*int64)(unsafe.Add(a, _consts[48]))
	w = bg
K:
	if I <= w {
		goto L
	}
	a1 = 0
	x = *(*int64)(unsafe.Add(a, _consts[48]))
	if x == w {
		goto M
	}
	aC = x
N:
	*(*int64)(unsafe.Add(a, _consts[48])) = aC
	if x != w {
		w = x
		goto K
	}
L:
	a2 = 0
	bh = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, _consts[49])) = bh + aB
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	ap = a5
	aq = a6
	ar = a4
	as = a3
J:
	u = -1
	*(*int32)(unsafe.Add(a, uint32(am))) = as & (G ^ u)
	*(*int32)(unsafe.Add(a, uint32(ak))) = ar & (n ^ u)
	*(*int32)(unsafe.Add(a, uint32(ag))) = ap & (o ^ u)
	*(*int32)(unsafe.Add(a, uint32(ai))) = aq & (p ^ u)
	H = G
	goto f
b:
	af = h
	goto y
g:
	ab = 0
	if i == 0 {
		h = ab
		goto b
	}
	if e == 0 {
		h = ab
		goto b
	}
	aX = 0
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if ac != 0 {
		goto O
	}
	F = -4096
P:
	if ac != 0 {
		goto Q
	}
	ad = 4096
R:
	ae = F&(i+e) - (i+ad+-1)&F
	if ae < 1 {
		h = aX
		goto b
	}
	aY = 0
	bd = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, _consts[50])) = bd + base.I64_extend_i32_u(ae)
	be = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, _consts[51])) = be + 1
	h = aY
	goto b
u:
	E = -65536
	goto v
w:
	aa = 65536
	goto x
O:
	F = -65536
	goto P
Q:
	ad = 65536
	goto R
M:
	aC = I
	goto N
}
func Fn2518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, K, o, v, i, w, b, x, L, N, g, y, z, A, B, p int32
	var q, j, r, O, C, P, Q, d, D, c, e, R, S, E, F, k int32
	var G, H, I, s, t, l, u, T, J, U, V, n, f, W int32
	h = (l0 + -1) & -4194304
	K = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if K != 1 {
		if l0 != 0 {
			o = h
		} else {
			o = 0
		}
		v = *(*int32)(unsafe.Add(a, uint32(o+120)))
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		w = 60
		b = l0 + i*w
		x = o + 124
		L = *(*int32)(unsafe.Add(a, uint32(h+116)))
		if uint32(x+L*w) <= uint32(b) {
			d = i
		} else {
			N = *(*int32)(unsafe.Add(a, uint32(b+32)))
			if N != 0 {
				d = i
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				y = g + i
				if v == 0 {
					d = y
				} else {
					if uint32(g) < 2 {
						p = g
					} else {
						z = g + -1
						A = base.I32_clz(z)
						B = A ^ 31
						if uint32(B) < 3 {
							p = g
						} else {
							p = int32(uint32(z)>>(uint(29-A)%32)) | -4 + B<<2
						}
					}
					q = l1 + p*12
					j = *(*int32)(unsafe.Add(a, uint32(b+48)))
					r = *(*int32)(unsafe.Add(a, uint32(b+52)))
					if r == 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(r+48))) = j
					}
					O = *(*int32)(unsafe.Add(a, uint32(q)))
					if b != O {
					} else {
						*(*int32)(unsafe.Add(a, uint32(q))) = j
					}
					if j == 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(j+52))) = r
					}
					C = q + 4
					P = *(*int32)(unsafe.Add(a, uint32(C)))
					if b != P {
					} else {
						Q = *(*int32)(unsafe.Add(a, uint32(b+52)))
						*(*int32)(unsafe.Add(a, uint32(C))) = Q
					}
					*(*int64)(unsafe.Add(a, uint32(b+48))) = 0
					*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
					d = y
				}
			}
		}
		if uint32(x) < uint32(l0) {
			D = *(*int32)(unsafe.Add(a, uint32(l0+-56)))
			c = l0 - D
			e = c + -60
			R = *(*int32)(unsafe.Add(a, uint32(c+-28)))
			if R == 0 {
				*(*int32)(unsafe.Add(a, uint32(l0+4))) = D + 60
				S = *(*int32)(unsafe.Add(a, uint32(e)))
				E = 0
				*(*int32)(unsafe.Add(a, uint32(l0))) = E
				F = S + d
				if v == E {
					n = F
					f = e
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(e)))
					if uint32(k) < 2 {
						s = k
					} else {
						G = k + -1
						H = base.I32_clz(G)
						I = H ^ 31
						if uint32(I) < 3 {
							s = k
						} else {
							s = int32(uint32(G)>>(uint(29-H)%32)) | -4 + I<<2
						}
					}
					t = l1 + s*12
					l = *(*int32)(unsafe.Add(a, uint32(c+-12)))
					u = *(*int32)(unsafe.Add(a, uint32(c+-8)))
					if u == 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(u+48))) = l
					}
					T = *(*int32)(unsafe.Add(a, uint32(t)))
					if e != T {
					} else {
						*(*int32)(unsafe.Add(a, uint32(t))) = l
					}
					if l == 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(l+52))) = u
					}
					J = t + 4
					U = *(*int32)(unsafe.Add(a, uint32(J)))
					if e != U {
					} else {
						V = *(*int32)(unsafe.Add(a, uint32(c+-8)))
						*(*int32)(unsafe.Add(a, uint32(J))) = V
					}
					*(*int64)(unsafe.Add(a, uint32(c+-12))) = 0
					*(*int32)(unsafe.Add(a, uint32(c+-28))) = 1
					n = F
					f = e
				}
			} else {
				n = d
				f = l0
			}
		} else {
			n = d
			f = l0
		}
		W = base.I32_div_s(f-(f+-1)&-4194304+-124, int32(60))
		Fn2603(m, h, W, n, 1, l1)
		a = m.M
		return f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 0
	return l0
}
func Fn2568(m *base.Module) {
	a := m.M
	var l, f, g, n, o, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, d, E, e, F, h, i, j, c, b, G, k int32
	var H, I, J, K, L, N int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = l, n, p, r, s, u, w, x, A, C, D, E, F, G
	l = 968
	f = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if f != 0 {
		goto c
	}
	g = 1
d:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(g)
	if f != 0 {
		n = Fn5057(m, 19666136, -1, 1)
		a = m.M
	}
	o = *(*int32)(unsafe.Add(a, _consts[53]))
	if o == 1001 {
		goto e
	}
	p = 988
	q = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[55])) = q
	r = 980
	H = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[57])) = H
	s = 972
	I = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, _consts[59])) = I
	*(*int32)(unsafe.Add(a, _consts[54])) = 998
	*(*int32)(unsafe.Add(a, _consts[60])) = 1000
	*(*int32)(unsafe.Add(a, _consts[56])) = 999
	*(*int32)(unsafe.Add(a, _consts[53])) = 1001
	*(*int32)(unsafe.Add(a, _consts[58])) = 19666200
e:
	t = *(*int32)(unsafe.Add(a, _consts[61]))
	if t == 1002 {
		goto f
	}
	u = 1008
	v = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[63])) = v
	w = 1000
	J = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, _consts[65])) = J
	x = 992
	K = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, _consts[67])) = K
	*(*int32)(unsafe.Add(a, _consts[62])) = 1005
	y = 1004
	*(*int32)(unsafe.Add(a, _consts[68])) = 1003
	*(*int32)(unsafe.Add(a, _consts[64])) = y
	*(*int32)(unsafe.Add(a, _consts[61])) = 1002
	*(*int32)(unsafe.Add(a, _consts[66])) = 19666224
f:
	z = *(*int32)(unsafe.Add(a, _consts[69]))
	if z == 1002 {
		goto g
	}
	A = 1028
	B = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[71])) = B
	C = 1020
	L = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, _consts[73])) = L
	D = 1012
	N = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, _consts[75])) = N
	*(*int32)(unsafe.Add(a, _consts[70])) = 1005
	*(*int32)(unsafe.Add(a, _consts[76])) = 1003
	*(*int32)(unsafe.Add(a, _consts[72])) = 1004
	*(*int32)(unsafe.Add(a, _consts[69])) = 1002
	*(*int32)(unsafe.Add(a, _consts[74])) = 19666248
g:
	d = 1
	*(*int32)(unsafe.Add(a, _consts[77])) = d
	E = 968
	e = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	F = base.B2i32(e == d)
	if e == d {
		goto h
	}
	h = e
i:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(h)
	if e == d {
		goto a
	}
	i = 19666136
	j = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if j&1 == 0 {
		goto b
	}
	c = j
j:
	if c&2 == 0 {
		goto k
	}
	Fn5157(m, i, 1905, i)
	a = m.M
a:
	return
c:
	g = f
	goto d
h:
	h = 0
	goto i
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto b
k:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	G = base.B2i32(b == c&255)
	if b == c&255 {
		goto m
	}
	k = b
n:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(k)
	if b == c&255 {
		goto a
	}
	if b&1 != 0 {
		c = b
		goto j
	}
	goto l
m:
	k = 0
	goto n
}
func Fn2623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, Q, o, R, q, S, f, T, U, r, s, b, V, g, W, X int32
	var t, u, d, v, w, h, Y, Z, x, y, e, aa, ab, z, A, B int32
	var C, D, E, F, ac, i, ad, ae, G, H, p, j, k, l, I, J int32
	var K, L, N, O, P, af, ag, ah, ai, aj, c int32
	_ = aj
	n = 0
	Q = m.G0
	o = Q - 16
	m.G0 = o
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		q = n
		goto e
	case 3:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = l2
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	aj = Fn4454(m, ai, 16914261, o)
	a = m.M
	c = ah
a:
	m.G0 = o + 16
	return c
q:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ag, 16984053)
	a = m.M
	c = af
	goto a
b:
	c = 0
	goto a
d:
	I = Fn2636(m, l0, k, j, l)
	a = m.M
	if I != 0 {
		c = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto f
	}
	Fn2323(m, k)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto g
	}
	Fn2323(m, j)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto b
	}
	Fn2323(m, l)
	a = m.M
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn509(m, ac)
	a = m.M
	if i != 0 {
		goto t
	}
	p = 0
h:
	if p == 0 {
		goto b
	}
	j = p
	k = 19674560
	l = 19674576
	goto d
e:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn509(m, S)
	a = m.M
	if f != 0 {
		goto u
	}
	b = 0
i:
	if b == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = Fn509(m, V)
	a = m.M
	if g != 0 {
		goto v
	}
	d = 0
j:
	if d != 0 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		c = n
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		c = n
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = 0
	goto a
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	q = R
	goto e
u:
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if T == 19610276 {
		b = f
		goto i
	}
	U = Fn1783(m, f)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto k
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto k
	}
	Fn2323(m, f)
	a = m.M
k:
	b = U
	goto i
w:
	if q == 0 {
		goto x
	}
	h = Fn509(m, q)
	a = m.M
	if h != 0 {
		goto y
	}
	e = 0
l:
	if e == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aa&3 != 1 {
		j = d
		k = b
		l = e
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ab, 16851371)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto m
	}
	Fn2323(m, b)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		c = n
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		c = n
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = 0
	goto a
v:
	W = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if W == 19610276 {
		d = g
		goto j
	}
	X = Fn1783(m, g)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto n
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto n
	}
	Fn2323(m, g)
	a = m.M
n:
	d = X
	goto j
x:
	B = Fn1784(m, 1)
	a = m.M
	if B != 0 {
		j = d
		k = b
		l = B
		goto d
	}
	goto c
y:
	Y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if Y == 19610276 {
		e = h
		goto l
	}
	Z = Fn1783(m, h)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto o
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto o
	}
	Fn2323(m, h)
	a = m.M
o:
	e = Z
	goto l
t:
	ad = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ad == 19610276 {
		p = i
		goto h
	}
	ae = Fn1783(m, i)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto p
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto p
	}
	Fn2323(m, i)
	a = m.M
p:
	p = ae
	goto h
}
func Fn2713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, ad, d, s, t, u, v, w, x, y, ae, z, af, A, B, ag int32
	var C, ah, D, E, ai, F, aj, G, b, c, e, f, H, I, g, h int32
	var J, K, L, i, N, ak, O, j, k, P, Q, l, n, R, S, T int32
	var o, U, al, V, p, q, W, X, am, Y, an, Z, aa, ab int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, ac, aC int64
	var aD, aE, aF, aG, aH, aI, aJ int64
	r = 0
	ad = m.G0
	d = ad - 64
	m.G0 = d
	s = 20
	t = l1 + s
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = l0 + s
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	x = 8
	y = l0 + x
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	z = l1 + x
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = af
	A = 12
	B = l0 + A
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	C = l1 + A
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ah
	D = 16
	E = l0 + D
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	F = l1 + D
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aj
	*(*int32)(unsafe.Add(a, uint32(t))) = r
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	G = 32
	b = l1 + G
	c = l0 + G
	if w == c {
		goto f
	}
	e = w
g:
	if u == b {
		goto h
	}
	f = u
i:
	if f == c {
		goto j
	}
	if e != b {
		goto k
	}
j:
	ao = *(*int64)(unsafe.Add(a, uint32(c)+56))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+40))
	at = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+32))
	av = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(c)+16))
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aB
	ac = *(*int64)(unsafe.Add(a, uint32(c)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aC
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ao
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aw
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(d))) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	aD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = 19635216
	g = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if g != 0 {
		goto l
	}
	h = H
m:
	if h != I {
		goto n
	}
	k = 1
c:
	if k == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = 19635216
	l = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if l != 0 {
		goto o
	}
	n = P
p:
	if n != Q {
		goto q
	}
	q = 1
e:
	if q == 0 {
		goto d
	}
	W = 24
	X = l0 + W
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = l1 + W
	an = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = an
	*(*int32)(unsafe.Add(a, uint32(Y))) = am
r:
	ab = 20
	*(*int32)(unsafe.Add(a, uint32(l0+ab))) = f
	*(*int32)(unsafe.Add(a, uint32(l1+ab))) = e
	m.G0 = d + 64
	return
f:
	e = b
	goto g
h:
	f = c
	goto i
d:
	Z = 24
	aa = -1
	*(*int32)(unsafe.Add(a, uint32(l0+Z))) = aa
	*(*int32)(unsafe.Add(a, uint32(l1+Z))) = aa
	goto r
a:
	k = j
	goto c
l:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if L < 1 {
		j = K
		goto a
	}
	i = g + 16
	N = L
s:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if ak == I {
		goto t
	}
	O = N + -1
	if O == 0 {
		j = K
		goto a
	}
	i = i + 4
	N = O
	goto s
u:
	j = 0
	goto a
n:
	J = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if J != 0 {
		h = J
		goto m
	}
	goto u
t:
	k = 1
	goto c
b:
	q = p
	goto e
o:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if T < 1 {
		p = S
		goto b
	}
	o = l + 16
	U = T
v:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if al == Q {
		goto w
	}
	V = U + -1
	if V == 0 {
		p = S
		goto b
	}
	o = o + 4
	U = V
	goto v
x:
	p = 0
	goto b
q:
	R = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if R != 0 {
		n = R
		goto p
	}
	goto x
w:
	q = 1
	goto e
}
func Fn3010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, f, J, h, b, K, aK, n, aL, p, q, aM, aN, L, i, N int32
	var s, O, P, Q, r, aO, aP, t, R, S, T, U, V, W, u, X int32
	var aQ, Y, aR, v, Z, aa, aS, d, aT, aU, ab, aV, ac, w, aW, aX int32
	var l, ad, ae, aY, aZ, af, x, ag, y, a0, ah, ai, a1, a2, a3, aj int32
	var a4, a5, a6, z, ak, al, am, an, a7, a8, a9, ao, A, ap, aq, ba int32
	var B, ar, bb, C, bc, g, j, bd, be, bf, as, D, at, au, bg, av int32
	var aw, E, F, bh, bi, k, G, bj, ax, ay, bk, H, az, aA, c, aB int32
	var I, aC, bl, bm, aD, aE, o, aF, aG, aH, aI, e int32
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	J = Fn2962(m, l0, f+12)
	a = m.M
	if J < 1 {
		e = J
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	b = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	K = 3
	aK = m.G0
	n = aK - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	aL = 0
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	if q == aL {
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79]))) = aN + -1
	Fn2386(m, q)
	a = m.M
	i = q
p:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	N = K
	s = i + 16
	O = 0
q:
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P + 4
	Q = 1
	r = *(*int32)(unsafe.Add(a, uint32(P)))
	if O&Q != 0 {
		t = Q
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+85))))
	t = int32(uint32(aP&64) >> 6)
r:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
s:
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	S = N + -1
	if S != 0 {
		N = S
		s = s + 4
		O = t
		goto q
	}
	if t == 0 {
		v = i
		goto f
	}
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	U = *(*int32)(unsafe.Add(a, uint32(T+3836)))
	V = U + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	u = i + -8
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	X = i + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W | aQ&3
	Y = T + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	v = i
f:
	m.G0 = n + 16
	d = v
t:
	if d == 0 {
		goto u
	}
	if d == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+84)))
	if aU&33554432 == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
v:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ac = l1 + 8
	w = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aV <= w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = w + 1
	aW = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(aW+w<<2))) = d
	l = 0
h:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	if -1 < l {
		goto x
	}
u:
	if b == 0 {
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aY&2 == 0 {
		goto c
	}
	aZ = Fn4585(m, b)
	a = m.M
	if aZ == 0 {
		goto j
	}
	af = b + -8
	x = *(*int32)(unsafe.Add(a, uint32(af)))
	if x == 0 {
		goto j
	}
	ag = -4
	y = b + ag
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	ah = a0 & ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = x
	ai = x + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a1&3 | ah
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[13]))
	aj = a3 + 3824
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a4 + -1
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 & 1
j:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a6 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1342177280
c:
	*(*int32)(unsafe.Add(a, uint32(l0+172))) = b
	z = -1
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		e = z
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al == 0 {
		aH = z
		aI = h
		goto k
	}
	e = z
a:
	m.G0 = f + 16
	return e
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z + 1
y:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
z:
	aS = Fn2800(m, l0, h)
	a = m.M
	d = aS
	goto t
A:
	v = 0
	goto f
o:
	L = Fn4590(m, 19637168, K)
	a = m.M
	if L != 0 {
		i = L
		goto p
	}
	goto A
k:
	Fn2323(m, aI)
	a = m.M
	e = aH
	goto a
x:
	if b == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if a7&2 == 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[13]))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	ao = a9 + -1
	A = a8 + ao*28
	ap = A + 91548
	if 10 < uint32(ao) {
		goto C
	}
	aq = A + 97240
D:
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	if ba == l0 {
		goto E
	}
	B = aq
F:
	if B == 0 {
		e = l
		goto a
	}
	ar = B + 20
G:
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bb == 0 {
		e = l
		goto a
	}
	C = 0
	bc = m.G0
	g = bc - 16
	m.G0 = g
	j = Fn1692(m, C)
	a = m.M
	if j == C {
		c = C
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if bd&2 == 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, _consts[13]))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	as = bf + -1
	D = be + as*28
	at = D + 91548
	if 10 < uint32(as) {
		goto I
	}
	au = D + 97240
J:
	bg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[80])))
	if bg == l0 {
		goto K
	}
	av = au
L:
	aw = av + 20
M:
	E = *(*int32)(unsafe.Add(a, uint32(aw)))
	if E != 0 {
		goto N
	}
	c = j
b:
	m.G0 = g + 16
	if c != 0 {
		goto O
	}
	e = -1
	goto a
g:
	Fn4503(m, 16937432, 569)
	a = m.M
	l = -1
	goto h
w:
	aX = Fn1700(m, l1, d)
	a = m.M
	l = aX
	goto h
B:
	ar = l0 + 180
	goto G
C:
	aq = ap
	goto D
E:
	B = ap
	goto F
O:
	aB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aB < 1 {
		o = l
		goto e
	}
	I = 0
	aC = aB
P:
	bl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+I)))
	aD = Fn3010(m, bm, l1)
	a = m.M
	if aD <= -1 {
		goto Q
	}
	aE = aC + -1
	if aE == 0 {
		o = aD
		goto e
	}
	I = I + 4
	aC = aE
	goto P
H:
	aw = l0 + 180
	goto M
I:
	au = at
	goto J
K:
	av = at
	goto L
N:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	bh = Fn1939(m, E, g+12, F, g+8)
	a = m.M
	if bh == F {
		goto R
	}
S:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	k = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	if k == 19619644 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G < 1 {
		goto l
	}
	if 1073741823 < uint32(G) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
T:
	bj = Fn1701(m, j, k)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto m
	}
	Fn2323(m, k)
	a = m.M
m:
	if bj < 0 {
		goto U
	}
l:
	bk = Fn1939(m, E, g+12, 0, g+8)
	a = m.M
	if bk != 0 {
		goto S
	}
R:
	c = j
	goto b
U:
	H = 0
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		c = H
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		c = H
		goto b
	}
	Fn2323(m, j)
	a = m.M
	c = H
	goto b
e:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		e = o
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		e = o
		goto a
	}
	aH = o
	aI = c
	goto k
Q:
	o = -1
	goto e
}
func Fn3021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, c, F, aE, aF, aG, aH, aI, aJ, G, q, H, I, aK, J, K int32
	var b, L, r, s, aL, e, t, aM, aN, aO, N, O, g, aP, P, Q int32
	var aQ, R, aR, S, T, aS, U, V, W, aT, j, X, Y, Z, l, n int32
	var u, v, aa, ab, ac, w, x, aU, f, y, aV, aW, aX, ad, ae, h int32
	var aY, af, ag, aZ, ah, a0, ai, aj, a1, ak, al, am, a2, k, an, ao int32
	var ap, o, p, z, A, aq, ar, as, i, a3, at, a4, au, av, aw, a5 int32
	var B, a6, a7, a8, ax, ay, a9, C, D, az, aA, E, aB, aC, ba, d int32
	_, _, _ = aH, aS, a1
	aD = m.G0
	c = aD - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if F&512 != 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[83]))
	aH = Fn4454(m, aG, 17029279, c)
	a = m.M
	d = aF
a:
	m.G0 = c + 16
	return d
r:
	if F&2 == 0 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, _consts[13]))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	G = aJ + -1
	q = aI + G*28
	H = q + 91548
	if 10 < uint32(G) {
		goto t
	}
	I = q + 97240
u:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[80])))
	if aK == l0 {
		goto v
	}
	J = I
w:
	K = J + 16
x:
	b = *(*int32)(unsafe.Add(a, uint32(K)))
	if b == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 1
j:
	r = 19699040
	s = c + 12
	aL = m.G0
	e = aL - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if t == 19614240 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aM&536870912 != 0 {
		goto c
	}
	aN = Fn2866(m, t, 19614240)
	a = m.M
	if aN != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
k:
	m.G0 = e + 16
	if -1 < u {
		goto y
	}
	v = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		d = v
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab == 0 {
		E = v
		goto d
	}
	d = v
	goto a
s:
	K = l0 + 132
	goto x
t:
	I = H
	goto u
v:
	J = H
	goto w
b:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
l:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = ba
	goto a
d:
	Fn2323(m, b)
	a = m.M
	d = E
	goto a
y:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac != 0 {
		i = ac
		goto m
	}
	w = 19699076
	x = c + 12
	aU = m.G0
	f = aU - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if y == 19614240 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if aV&536870912 != 0 {
		goto e
	}
	aW = Fn2866(m, y, 19614240)
	a = m.M
	if aW != 0 {
		goto e
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	z = -1
n:
	m.G0 = f + 16
	if -1 < z {
		goto z
	}
	A = 0
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		d = A
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar == 0 {
		E = A
		goto d
	}
	d = A
	goto a
c:
	aO = *(*int32)(unsafe.Add(a, _consts[81]))
	if aO != 19646544 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, _consts[82]))
	if N != -1 {
		W = N
		goto o
	}
A:
	O = Fn2347(m, r)
	a = m.M
	if O != -1 {
		W = O
		goto o
	}
	g = Fn4477(m)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	if aP == P {
		goto B
	}
	Fn4456(m, g)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
	goto k
o:
	aT = Fn1934(m, b, r, W, e+12)
	a = m.M
	if aT != -3 {
		goto C
	}
	l = 0
	n = -1
g:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	u = n
	goto k
B:
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if Q != 19614240 {
		goto D
	}
	S = 17017318
	T = P
E:
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	aS = Fn4454(m, T, S, e)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
	goto f
D:
	aQ = Fn2866(m, Q, 19614240)
	a = m.M
	if aQ != 0 {
		goto F
	}
	R = 17017359
G:
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	S = R
	T = aR
	goto E
F:
	R = 17017318
	goto G
C:
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == 0 {
		X = 0
		l = X
		n = X
		goto g
	}
	Y = 1
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = j
		n = Y
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
	l = j
	n = Y
	goto g
H:
	aw = 19619644
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	a5 = 19699076
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if a6&32 != 0 {
		goto I
	}
	if B == 19614240 {
		goto J
	}
	a7 = Fn2866(m, B, 19614240)
	a = m.M
	if a7 == 0 {
		goto K
	}
J:
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, a8, 16789825)
	a = m.M
	C = -1
p:
	if -1 < C {
		goto b
	}
	D = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < az {
		d = D
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	if aA != 0 {
		d = D
		goto a
	}
	E = D
	goto d
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	at = *(*int32)(unsafe.Add(a, uint32(a3+136)))
	if at == 0 {
		goto b
	}
	a4 = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, i, 0, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a4
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
	goto b
z:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if as == 0 {
		goto H
	}
	i = as
	goto m
e:
	aX = *(*int32)(unsafe.Add(a, _consts[84]))
	if aX != 19646544 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, _consts[85]))
	if ad != -1 {
		am = ad
		goto q
	}
L:
	ae = Fn2347(m, w)
	a = m.M
	if ae != -1 {
		am = ae
		goto q
	}
	h = Fn4477(m)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(h+4)))
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	if aY == af {
		goto M
	}
	Fn4456(m, h)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	z = -1
	goto n
q:
	a2 = Fn1934(m, b, w, am, f+12)
	a = m.M
	if a2 != -3 {
		goto N
	}
	o = 0
	p = -1
i:
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	z = p
	goto n
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ag != 19614240 {
		goto O
	}
	ai = 17017318
	aj = af
P:
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	a1 = Fn4454(m, aj, ai, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	Fn2323(m, h)
	a = m.M
	goto h
O:
	aZ = Fn2866(m, ag, 19614240)
	a = m.M
	if aZ != 0 {
		goto Q
	}
	ah = 17017359
R:
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	ai = ah
	aj = a0
	goto P
Q:
	ah = 17017318
	goto R
N:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k == 0 {
		an = 0
		o = an
		p = an
		goto i
	}
	ao = 1
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		o = k
		p = ao
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + 1
	o = k
	p = ao
	goto i
I:
	ax = *(*int32)(unsafe.Add(a, _consts[86]))
	if 1073741823 < ax {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = ax + 1
S:
	ay = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = ay + 1
T:
	a9 = Fn1946(m, b, a5, aw)
	a = m.M
	C = a9
	goto p
K:
	Fn4503(m, 16937485, 2799)
	a = m.M
	C = -1
	goto p
}
func Fn3077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	f = base.B2i32(ae == 1183)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 19620436
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if af != 1183 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 19638760 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn3079(m, l, 19698828, b+8, 2)
	a = m.M
	if Z != 19620436 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 19620436
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 19702728
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2340(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn3079(m, l, 19702728, b+8, 2)
	a = m.M
	if V != 19620436 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2340(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2323(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2344(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn3079(m, l, 19702728, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn3085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+16)))
	f = base.B2i32(ae == 1187)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 19620436
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if af != 1187 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 19638760 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn3079(m, l, 19700128, b+8, 2)
	a = m.M
	if Z != 19620436 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 19620436
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 19702792
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2340(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn3079(m, l, 19702792, b+8, 2)
	a = m.M
	if V != 19620436 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2340(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2323(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2344(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn3079(m, l, 19702792, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn3095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+44)))
	f = base.B2i32(ae == 1189)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 19620436
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if af != 1189 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 19638760 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn3079(m, l, 19701844, b+8, 2)
	a = m.M
	if Z != 19620436 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 19620436
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 19703036
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2340(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn3079(m, l, 19703036, b+8, 2)
	a = m.M
	if V != 19620436 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2340(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2323(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2344(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn3079(m, l, 19703036, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn3096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+48)))
	f = base.B2i32(ae == 1190)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 19620436
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+48)))
	if af != 1190 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 19638760 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn3079(m, l, 19703288, b+8, 2)
	a = m.M
	if Z != 19620436 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 19620436
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 19703256
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2340(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn3079(m, l, 19703256, b+8, 2)
	a = m.M
	if V != 19620436 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2340(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2323(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2344(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn3079(m, l, 19703256, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn3097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+52)))
	f = base.B2i32(ae == 1191)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 19620436
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if af != 1191 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 19638760 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn3079(m, l, 19698980, b+8, 2)
	a = m.M
	if Z != 19620436 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 19620436
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 19702760
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2340(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn3079(m, l, 19702760, b+8, 2)
	a = m.M
	if V != 19620436 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2340(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2323(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2344(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn3079(m, l, 19702760, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn3098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+56)))
	f = base.B2i32(ae == 1192)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 19620436
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if af != 1192 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 19638760 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn3079(m, l, 19704304, b+8, 2)
	a = m.M
	if Z != 19620436 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 19620436
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 19703388
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2340(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn3079(m, l, 19703388, b+8, 2)
	a = m.M
	if V != 19620436 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2340(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2323(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2344(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn3079(m, l, 19703388, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn3099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, b, y, h, i, z, A, ae, f, l, B, af, C, n, o, D int32
	var E, F, p, G, ag, H, q, I, ah, c, ai, aj, J, ak, al, r int32
	var K, s, L, k, N, O, P, Q, t, u, R, S, v, T, U, w int32
	var x, d, V, am, W, X, Y, e, Z, aa, an, ao, ab, ac, j, ap int32
	var g int32
	ad = m.G0
	b = ad - 16
	m.G0 = b
	y = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	if h == i {
		f = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if A == z {
		f = z
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+60)))
	f = base.B2i32(ae == 1193)
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if B != 0 {
		goto i
	}
	j = f
d:
	if j != 0 {
		goto j
	}
	g = 19620436
c:
	m.G0 = b + 16
	return g
i:
	af = *(*int32)(unsafe.Add(a, uint32(B+60)))
	if af != 1193 {
		j = f
		goto d
	}
	C = 0
	if f == C {
		e = C
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if n != 0 {
		goto k
	}
	o = i
l:
	if o == h {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if D != 0 {
		o = D
		goto l
	}
	if h == 19638760 {
		goto e
	}
	e = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Z = Fn3079(m, l, 19702408, b+8, 2)
	a = m.M
	if Z != 19620436 {
		g = Z
		goto c
	}
	aa = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if an == ao {
		g = 19620436
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < ab {
		j = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = ac
	if ac != 0 {
		j = e
		goto d
	}
	Fn2323(m, 19620436)
	a = m.M
	j = e
	goto d
e:
	q = 0
	I = 19703164
	ah = m.G0
	c = ah - 16
	m.G0 = c
	ai = Fn2340(m, i, I, c+8)
	a = m.M
	if q <= ai {
		goto m
	}
	d = -1
a:
	m.G0 = c + 16
	if d < 0 {
		g = q
		goto c
	}
	if d == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	V = Fn3079(m, l, 19703164, b+8, 2)
	a = m.M
	if V != 19620436 {
		g = V
		goto c
	}
	am = 0
	W = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < W {
		e = am
		goto b
	}
	X = 0
	Y = W + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = Y
	if Y != 0 {
		e = X
		goto b
	}
	Fn2323(m, 19620436)
	a = m.M
	e = X
	goto b
k:
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if F < E {
		e = E
		goto b
	}
	p = n + 16
	G = F
n:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if ag == h {
		goto e
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto n
	}
	e = f
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj == 0 {
		d = q
		goto a
	}
	J = -1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = Fn2340(m, ak, I, c+12)
	a = m.M
	if J < al {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		d = J
		goto a
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L == 0 {
		w = r
		x = s
		goto f
	}
	d = s
	goto a
f:
	Fn2323(m, w)
	a = m.M
	d = x
	goto a
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N != 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O <= 1073741823 {
		goto q
	}
	d = 1
	goto a
p:
	t = Fn2344(m, N, k, 3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = S
	if S != 0 {
		goto h
	}
	Fn2323(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < T {
		d = t
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	if U != 0 {
		d = t
		goto a
	}
	w = v
	x = t
	goto f
q:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	Q = 1
	if P == 0 {
		w = k
		x = Q
		goto f
	}
	d = Q
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	ap = Fn3079(m, l, 19703164, b+8, 2)
	a = m.M
	g = ap
	goto c
}
func Fn3243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.M
	var ao, b, L, N, e, ap, O, P, Q, f, t, o, R, u, S, v int32
	var g, T, p, U, V, w, W, X, Y, Z, h, a, x, y, i, j int32
	var z, aa, ab, q, A, B, ac, C, ad, k, ae, r, af, ag, D, E int32
	var F, G, s, d, l, n, ah, H, I, ai, aj, ak, al, J, am, an int32
	var K int32
	ao = m.G0
	b = ao - 16
	m.G0 = b
	if l9 != 0 {
		goto e
	}
	L = l4
f:
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = L + l3
	N = 0
	e = *(*int32)(unsafe.Add(c, uint32(l7+8)))
	if l0 == N {
		goto g
	}
	ap = *(*int32)(unsafe.Add(c, uint32(l0+20)))
	if l9 != 0 {
		goto h
	}
	O = l1
i:
	Q = ap + O
j:
	if N < l5 {
		goto k
	}
	f = 0
l:
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = Q
	t = int32(*(*int8)(unsafe.Add(c, uint32(l6))))
	o = t & 255
	if o == 0 {
		goto b
	}
	if o == 127 {
		goto b
	}
	R = 1
	if R <= t {
		goto m
	}
	s = 0
	d = l4
	l = f
	n = R
a:
	ah = 0
	if ah < d {
		goto n
	}
	H = ah
o:
	if l < d {
		goto p
	}
	I = l
q:
	ai = 1
	if ai < I {
		goto r
	}
	aj = ai
s:
	ak = aj - d
	al = 0
	if al < ak {
		goto t
	}
	J = al
u:
	if n != 0 {
		goto v
	}
	am = l7
w:
	Fn3244(m, l0, b+12, l2, b+8, H, J, am, e, l8, l9)
	c = m.M
	if n != 0 {
		goto x
	}
	an = e
y:
	K = an + s + J + H
c:
	m.G0 = b + 16
	return K
e:
	L = 0
	goto f
g:
	*(*int32)(unsafe.Add(c, uint32(l8))) = 127
	if l9 != 0 {
		goto z
	}
	P = l1
A:
	Q = P
	goto j
h:
	O = 0
	goto i
z:
	P = 0
	goto A
k:
	f = l5
	goto l
b:
	s = 0
	d = l4
	l = f
	n = 1
	goto a
m:
	if f < l4 {
		goto B
	}
	u = f
C:
	S = 1
	if uint32(S) < uint32(u) {
		goto D
	}
	v = S
E:
	if uint32(v) < uint32(o) {
		goto F
	}
	g = o
G:
	if uint32(l4) < uint32(g) {
		goto H
	}
	T = g
I:
	if l4 < 0 {
		goto J
	}
	p = T
K:
	U = g - l4
	V = 0
	if V < U {
		goto L
	}
	w = V
M:
	W = 0
	Fn3244(m, l0, b+12, l2, b+8, p, w, W, e, l8, l9)
	c = m.M
	X = w + p
	Y = f - g
	Z = l4 - p
	if W < Z {
		goto N
	}
	if Y < 1 {
		K = X
		goto c
	}
N:
	h = X
	a = Z
	x = Y
	y = t
	i = 1
d:
	j = x - e
	z = int32(*(*uint8)(unsafe.Add(c, uint32(l6+i))))
	if z == 0 {
		q = y
		A = i
		goto O
	}
	aa = 0
	if z == 127 {
		s = h
		d = a
		l = j
		n = aa
		goto a
	}
	ab = base.I32_extend8_s(z)
	if ab < 1 {
		s = h
		d = a
		l = j
		n = aa
		goto a
	}
	q = ab
	A = i + 1
O:
	if j < a {
		goto P
	}
	B = j
Q:
	ac = 1
	if ac < B {
		goto R
	}
	C = ac
S:
	ad = q & 255
	if C < ad {
		goto T
	}
	k = ad
U:
	if a < k {
		goto V
	}
	ae = k
W:
	if a < 0 {
		goto X
	}
	r = ae
Y:
	af = k - a
	ag = 0
	if ag < af {
		goto Z
	}
	D = ag
aa:
	Fn3244(m, l0, b+12, l2, b+8, r, D, l7, e, l8, l9)
	c = m.M
	E = e + h + D + r
	F = j - k
	G = a - r
	if 0 < G {
		h = E
		a = G
		x = F
		y = q
		i = A
		goto d
	}
	if 1 <= F {
		h = E
		a = G
		x = F
		y = q
		i = A
		goto d
	}
	K = E
	goto c
B:
	u = l4
	goto C
D:
	v = u
	goto E
F:
	g = v
	goto G
H:
	T = l4
	goto I
J:
	p = 0
	goto K
L:
	w = U
	goto M
P:
	B = a
	goto Q
R:
	C = B
	goto S
T:
	k = C
	goto U
V:
	ae = a
	goto W
X:
	r = 0
	goto Y
Z:
	D = af
	goto aa
n:
	H = d
	goto o
p:
	I = d
	goto q
r:
	aj = I
	goto s
t:
	J = ak
	goto u
v:
	am = 0
	goto w
x:
	an = 0
	goto y
}
func Fn3286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, l, n, F, g, b, o, d, G, H, I, J, K, L, N int32
	var O, P, p, q, h, Q, e, r, s, t, f, u, v, w, x, i int32
	var y, z, j, k, A, R, B, C, c int32
	var S, T int64
	if 1114111 < uint32(l0) {
		l = 0
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[87]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<8|l0&127<<1)+uint32(_consts[88]))))
	l = E
c:
	n = l << 4
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[89]))))
	if F&64 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	b = int32(uint32(g)>>20) & 7
	if b == 0 {
		goto b
	}
	o = 2
	d = g&65535<<(uint(o)%32) + g>>24<<(uint(o)%32)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if b == 1 {
		c = b
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = H
	if b == 2 {
		c = b
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = I
	if b == 3 {
		c = b
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = J
	if b == 4 {
		c = b
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = K
	if b == 5 {
		c = b
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = L
	if b == 6 {
		c = b
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = N
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + l0
	return 1
a:
	return c
b:
	if 1114111 < uint32(l0) {
		p = 0
		goto e
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[87]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<8|l0&127<<1)+uint32(_consts[88]))))
	p = P
e:
	q = p << 4
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[90])))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[89]))))
	if Q&64 == 0 {
		goto d
	}
	e = h >> 24
	if e < 1 {
		c = e
		goto a
	}
	r = e & 3
	s = h & 65535 << 2
	if uint32(e) < 4 {
		y = 0
		goto f
	}
	t = 0
	f = t
	u = t
g:
	v = l1 + f
	w = s + 17119552 + f
	S = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(v))) = S
	x = 8
	T = *(*int64)(unsafe.Add(a, uint32(w+x)))
	*(*int64)(unsafe.Add(a, uint32(v+x))) = T
	i = u + 4
	if e&2147483644 != i {
		f = f + 16
		u = i
		goto g
	}
	if r == 0 {
		c = e
		goto a
	}
	y = i
f:
	z = y << 2
	j = z + s + 17119552
	k = l1 + z
	A = r
h:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	B = 4
	C = A + -1
	if C != 0 {
		j = j + B
		k = k + B
		A = C
		goto h
	}
	c = e
	goto a
}
func Fn3304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, cC, aE, aF, cD, cE, cF, W, aG, aH, aI, aJ, aK, r, aL int32
	var X, aM, aN, aO, Y, I, R, S, T, s, cG, cH, cI, e, cJ, aP int32
	var aQ, cK, cL, Z, cM, cN, cO, cP, c, j, aR, d, k, o, aS, cQ int32
	var aT, aU, l, n, t, p, aV, cR, aW, aX, aY, cS, aZ, cT, a0, a1 int32
	var a2, cU, aa, a3, J, a4, a5, u, v, cV, a6, cW, a7, cX, cY, a8 int32
	var ab, ac, w, a9, ba, ad, ae, bb, cZ, bc, bd, be, bf, bg, f, g int32
	var c0, bh, c1, bi, c2, bj, c3, bk, c4, c5, c6, c7, bl, bm, c8, bn int32
	var bo, bp, c9, af, bq, K, br, bs, x, y, da, bt, db, dc, dd, bu int32
	var ag, ah, z, bv, bw, ai, aj, bx, de, by, bz, bA, bB, bC, h, i int32
	var df, bD, dg, bE, dh, di, dj, dk, dl, dm, bF, bG, dn, bH, bI, bJ int32
	var do, bK, bL, bM, L, bN, bO, A, B, dp, bP, dq, bQ, dr, ds, bR int32
	var ak, bS, al, am, an, dt, bT, bU, du, bV, bW, dv, bX, bY, bZ, N int32
	var b0, b1, C, D, dw, b2, dx, b3, dy, dz, b4, ao, b5, ap, aq, ar int32
	var dA, b6, b7, dB, b8, b9, dC, ca, cb, cc, O, cd, ce, E, F, dD int32
	var cf, dE, dF, dG, cg, as, ch, at, au, av, dH, ci, cj, dI, ck, cl int32
	var cm, dJ, cn, co, cp, P, cq, cr, G, H, dK, cs, dL, ct, dM, dN int32
	var cu, aw, cv, ax, ay, az, dO, cw, aA, cx, cy, cz, cA, dP, cB, aB int32
	var aC, aD, U, V, dQ, dR, dS, dT, dU, q int32
	_, _ = cS, dU
	Q = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cC == l1 {
		q = Q
		goto c
	}
	if l1 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 19697544
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		q = Q
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF != 0 {
		q = Q
		goto c
	}
	Fn2323(m, b)
	a = m.M
	return 0
c:
	return q
o:
	cD = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cD != 19646544 {
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)))
	if cE != 1 {
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if cF != -1 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if W&3 == 0 {
		goto p
	}
d:
	aG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aG&64 != 0 {
		r = 127
		goto q
	}
	aH = 2
	aI = int32(uint32(aG)>>(uint(aH)%32)) & 7
	if aI == aH {
		goto r
	}
	aJ = 1114111
s:
	if aI == 1 {
		goto t
	}
	aK = aJ
u:
	r = aK
q:
	if l1 != 0 {
		goto v
	}
	c = 19697544
b:
	if c == 0 {
		goto e
	}
	j = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if l1 < aR {
		goto w
	}
	d = aR
x:
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	o = k & 32
	if o == 0 {
		goto y
	}
	if k&64 != 0 {
		goto z
	}
	aS = 28
A:
	aT = b + aS
B:
	aU = 7
	l = int32(uint32(k)>>2) & aU
	n = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = int32(uint32(n)>>2) & aU
	p = n & 32
	if p == 0 {
		goto C
	}
	if n&64 != 0 {
		goto D
	}
	aV = 28
E:
	aW = c + aV
F:
	if l != t {
		goto G
	}
	aX = l * d
	if aX == 0 {
		goto h
	}
	aY = l * j
	base.MemoryCopy(m, aW+aY, aT+aY, aX)
h:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	cx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cx {
		q = j
		goto c
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cy
	if cy != 0 {
		q = j
		goto c
	}
	Fn2323(m, aA)
	a = m.M
	return 0
e:
	q = -1
	goto c
p:
	if W&32 == 0 {
		goto H
	}
	cz = Fn3296(m, b, l1)
	a = m.M
	if cz == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cz
	return 0
r:
	aJ = 65535
	goto s
t:
	aK = 255
	goto u
v:
	if 128 <= uint32(r) {
		goto I
	}
	aL = 1
	I = 20
	R = aL
	S = 0
	T = 64
	s = aL
f:
	if -1 < l1 {
		goto J
	}
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cH, 16782917)
	a = m.M
	c = cG
	goto b
K:
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cP, 16782867)
	a = m.M
	c = cO
	goto b
I:
	X = 28
	if !(256 <= uint32(r)) {
		aM = 1
		aN = 0
		I = X
		R = aM
		S = aN
		T = aN
		s = aM
		goto f
	}
	if !(65536 <= uint32(r)) {
		aO = 0
		I = X
		R = aO
		S = 1
		T = aO
		s = 2
		goto f
	}
	if 1114112 <= uint32(r) {
		goto K
	}
	Y = 0
	I = X
	R = Y
	S = Y
	T = Y
	s = 4
	goto f
J:
	if !(uint32(l1) < uint32(int32(uint32(I^2147483647)>>(uint(base.I32_ctz(s))%32)))) {
		cI = Fn4493(m)
		a = m.M
		c = cI
		goto b
	}
	e = Fn2589(m, I+s*(l1+1))
	a = m.M
	if e == 0 {
		cJ = Fn4493(m)
		a = m.M
		c = cJ
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19646544
	aP = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < aP {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = aP + 1
L:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l1
	aQ = e + 16
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cK&-256 | s<<2 | T | 32
	if !(127 < uint32(r)) {
		cL = 0
		*(*uint8)(unsafe.Add(a, uint32(e+20+l1))) = uint8(cL)
		c = e
		goto b
	}
	Z = e + 28
	if R != 0 {
		cM = 0
		*(*uint8)(unsafe.Add(a, uint32(Z+l1))) = uint8(cM)
		*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
		c = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	if S != 0 {
		cN = 0
		*(*uint16)(unsafe.Add(a, uint32(Z+l1<<1))) = uint16(cN)
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Z+l1<<2))) = 0
	c = e
	goto b
w:
	d = l1
	goto x
a:
	goto h
y:
	cQ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aT = cQ
	goto B
z:
	aS = 20
	goto A
C:
	cR = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aW = cR
	goto F
D:
	aV = 20
	goto E
G:
	cS = base.B2i32(l != 1)
	if l != 1 {
		goto i
	}
	if t != 2 {
		goto i
	}
	if p == 0 {
		goto M
	}
	if n&64 != 0 {
		goto N
	}
	aZ = 28
O:
	a0 = c + aZ
P:
	a1 = 0
	if o == a1 {
		goto Q
	}
	if k&64 != 0 {
		goto R
	}
	a2 = 28
S:
	aa = b + a2
T:
	a3 = a0 + a1
	J = aa + j
	a4 = J + d
	a5 = J + d&-4
	if uint32(a5) <= uint32(J) {
		ac = a3
		w = J
		goto U
	}
	u = a3
	v = J
V:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(cV)
	a6 = 2
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	*(*uint16)(unsafe.Add(a, uint32(u+a6))) = uint16(cW)
	a7 = 4
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(v+a6))))
	*(*uint16)(unsafe.Add(a, uint32(u+a7))) = uint16(cX)
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	*(*uint16)(unsafe.Add(a, uint32(u+6))) = uint16(cY)
	a8 = u + 8
	ab = v + a7
	if uint32(ab) < uint32(a5) {
		u = a8
		v = ab
		goto V
	}
	ac = a8
	w = ab
U:
	if uint32(a4) <= uint32(w) {
		goto a
	}
	a9 = d + j + aa
	ba = (a9 - w) & 7
	if ba != 0 {
		goto W
	}
	bf = w
	bg = ac
X:
	if 4294967288 < uint32(w-a9) {
		goto a
	}
	f = bf
	g = bg
Y:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(c0)
	bh = 2
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+bh))) = uint16(c1)
	bi = 4
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bh))))
	*(*uint16)(unsafe.Add(a, uint32(g+bi))) = uint16(c2)
	bj = 6
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+bj))) = uint16(c3)
	bk = 8
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bi))))
	*(*uint16)(unsafe.Add(a, uint32(g+bk))) = uint16(c4)
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(c5)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bj))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(c6)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(c7)
	bl = f + bk
	if uint32(bl) < uint32(a4) {
		f = bl
		g = g + 16
		goto Y
	}
	goto a
i:
	if l != 1 {
		goto j
	}
	if t != 4 {
		goto j
	}
	if p == 0 {
		goto Z
	}
	if n&64 != 0 {
		goto aa
	}
	bm = 28
ab:
	bn = c + bm
ac:
	bo = 0
	if o == bo {
		goto ad
	}
	if k&64 != 0 {
		goto ae
	}
	bp = 28
af:
	af = b + bp
ag:
	bq = bn + bo
	K = af + j
	br = K + d
	bs = K + d&-4
	if uint32(bs) <= uint32(K) {
		ah = bq
		z = K
		goto ah
	}
	x = bq
	y = K
ai:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*int32)(unsafe.Add(a, uint32(x))) = da
	bt = 4
	db = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	*(*int32)(unsafe.Add(a, uint32(x+bt))) = db
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = dc
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	*(*int32)(unsafe.Add(a, uint32(x+12))) = dd
	bu = x + 16
	ag = y + bt
	if uint32(ag) < uint32(bs) {
		x = bu
		y = ag
		goto ai
	}
	ah = bu
	z = ag
ah:
	if uint32(br) <= uint32(z) {
		goto a
	}
	bv = d + j + af
	bw = (bv - z) & 7
	if bw != 0 {
		goto aj
	}
	bB = z
	bC = ah
ak:
	if 4294967288 < uint32(z-bv) {
		goto a
	}
	h = bB
	i = bC
al:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	bD = 4
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*int32)(unsafe.Add(a, uint32(i+bD))) = dg
	bE = 8
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	*(*int32)(unsafe.Add(a, uint32(i+bE))) = dh
	di = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = di
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(h+bD))))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = dj
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = dk
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	*(*int32)(unsafe.Add(a, uint32(i+24))) = dl
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	*(*int32)(unsafe.Add(a, uint32(i+28))) = dm
	bF = h + bE
	if uint32(bF) < uint32(br) {
		h = bF
		i = i + 32
		goto al
	}
	goto a
M:
	cT = *(*int32)(unsafe.Add(a, uint32(c+28)))
	a0 = cT
	goto P
N:
	aZ = 20
	goto O
Q:
	cU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aa = cU
	goto T
R:
	a2 = 20
	goto S
W:
	ad = w
	ae = ac
	bb = ba
am:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(cZ)
	bc = ae + 2
	bd = ad + 1
	be = bb + -1
	if be != 0 {
		ad = bd
		ae = bc
		bb = be
		goto am
	}
	bf = bd
	bg = bc
	goto X
j:
	if l != 2 {
		goto k
	}
	if t != 4 {
		goto k
	}
	if p == 0 {
		goto an
	}
	if n&64 != 0 {
		goto ao
	}
	bG = 28
ap:
	bH = c + bG
aq:
	bI = 0
	if o == bI {
		goto ar
	}
	if k&64 != 0 {
		goto as
	}
	bJ = 28
at:
	bK = b + bJ
au:
	bL = bH + bI
	bM = 1
	L = bK + 0
	bN = L + d<<(uint(bM)%32)
	bO = L + d&2147483644<<(uint(bM)%32)
	if uint32(bO) <= uint32(L) {
		bS = bL
		al = L
		goto av
	}
	A = bL
	B = L
aw:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	bP = 4
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(B+2))))
	*(*int32)(unsafe.Add(a, uint32(A+bP))) = dq
	bQ = 8
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(B+bP))))
	*(*int32)(unsafe.Add(a, uint32(A+bQ))) = dr
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(B+6))))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = ds
	bR = A + 16
	ak = B + bQ
	if uint32(ak) < uint32(bO) {
		A = bR
		B = ak
		goto aw
	}
	bS = bR
	al = ak
av:
	if uint32(bN) <= uint32(al) {
		goto a
	}
	am = bS
	an = al
ax:
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	*(*int32)(unsafe.Add(a, uint32(am))) = dt
	bT = an + 2
	if uint32(bT) < uint32(bN) {
		am = am + 4
		an = bT
		goto ax
	}
	goto a
Z:
	c8 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bn = c8
	goto ac
aa:
	bm = 20
	goto ab
ad:
	c9 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	af = c9
	goto ag
ae:
	bp = 20
	goto af
aj:
	ai = z
	aj = ah
	bx = bw
ay:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	*(*int32)(unsafe.Add(a, uint32(aj))) = de
	by = aj + 4
	bz = ai + 1
	bA = bx + -1
	if bA != 0 {
		ai = bz
		aj = by
		bx = bA
		goto ay
	}
	bB = bz
	bC = by
	goto ak
k:
	if l != 2 {
		goto l
	}
	if t != 1 {
		goto l
	}
	if p == 0 {
		goto az
	}
	if n&64 != 0 {
		goto aA
	}
	bU = 28
aB:
	bV = c + bU
aC:
	if o == 0 {
		goto aD
	}
	if k&64 != 0 {
		goto aE
	}
	bW = 28
aF:
	bX = b + bW
aG:
	bY = bV + j
	bZ = 1
	N = bX + 0
	b0 = N + d<<(uint(bZ)%32)
	b1 = N + d&2147483644<<(uint(bZ)%32)
	if uint32(b1) <= uint32(N) {
		b5 = bY
		ap = N
		goto aH
	}
	C = bY
	D = N
aI:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(dw)
	b2 = 2
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(D+b2))))
	*(*uint8)(unsafe.Add(a, uint32(C+1))) = uint8(dx)
	b3 = 4
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(D+b3))))
	*(*uint8)(unsafe.Add(a, uint32(C+b2))) = uint8(dy)
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(D+6))))
	*(*uint8)(unsafe.Add(a, uint32(C+3))) = uint8(dz)
	b4 = C + b3
	ao = D + 8
	if uint32(ao) < uint32(b1) {
		C = b4
		D = ao
		goto aI
	}
	b5 = b4
	ap = ao
aH:
	if uint32(b0) <= uint32(ap) {
		goto a
	}
	aq = b5
	ar = ap
aJ:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(dA)
	b6 = ar + 2
	if uint32(b6) < uint32(b0) {
		aq = aq + 1
		ar = b6
		goto aJ
	}
	goto a
an:
	dn = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bH = dn
	goto aq
ao:
	bG = 20
	goto ap
ar:
	do = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bK = do
	goto au
as:
	bJ = 20
	goto at
l:
	if l != 4 {
		goto m
	}
	if t != 1 {
		goto m
	}
	if p == 0 {
		goto aK
	}
	if n&64 != 0 {
		goto aL
	}
	b7 = 28
aM:
	b8 = c + b7
aN:
	if o == 0 {
		goto aO
	}
	if k&64 != 0 {
		goto aP
	}
	b9 = 28
aQ:
	ca = b + b9
aR:
	cb = b8 + j
	cc = 2
	O = ca + 0
	cd = O + d<<(uint(cc)%32)
	ce = O + d&1073741820<<(uint(cc)%32)
	if uint32(ce) <= uint32(O) {
		ch = cb
		at = O
		goto aS
	}
	E = cb
	F = O
aT:
	dD = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dD)
	cf = 4
	dE = *(*int32)(unsafe.Add(a, uint32(F+cf)))
	*(*uint8)(unsafe.Add(a, uint32(E+1))) = uint8(dE)
	dF = *(*int32)(unsafe.Add(a, uint32(F+8)))
	*(*uint8)(unsafe.Add(a, uint32(E+2))) = uint8(dF)
	dG = *(*int32)(unsafe.Add(a, uint32(F+12)))
	*(*uint8)(unsafe.Add(a, uint32(E+3))) = uint8(dG)
	cg = E + cf
	as = F + 16
	if uint32(as) < uint32(ce) {
		E = cg
		F = as
		goto aT
	}
	ch = cg
	at = as
aS:
	if uint32(cd) <= uint32(at) {
		goto a
	}
	au = ch
	av = at
aU:
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(dH)
	ci = av + 4
	if uint32(ci) < uint32(cd) {
		au = au + 1
		av = ci
		goto aU
	}
	goto a
az:
	du = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bV = du
	goto aC
aA:
	bU = 20
	goto aB
aD:
	dv = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bX = dv
	goto aG
aE:
	bW = 20
	goto aF
m:
	if p == 0 {
		goto aV
	}
	if n&64 != 0 {
		goto aW
	}
	cj = 28
aX:
	ck = c + cj
aY:
	cl = 0
	if o == cl {
		goto aZ
	}
	if k&64 != 0 {
		goto a0
	}
	cm = 28
a1:
	cn = b + cm
a2:
	co = ck + cl
	cp = 2
	P = cn + 0
	cq = P + d<<(uint(cp)%32)
	cr = P + d&1073741820<<(uint(cp)%32)
	if uint32(cr) <= uint32(P) {
		cv = co
		ax = P
		goto a3
	}
	G = co
	H = P
a4:
	dK = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(dK)
	cs = 4
	dL = *(*int32)(unsafe.Add(a, uint32(H+cs)))
	*(*uint16)(unsafe.Add(a, uint32(G+2))) = uint16(dL)
	ct = 8
	dM = *(*int32)(unsafe.Add(a, uint32(H+ct)))
	*(*uint16)(unsafe.Add(a, uint32(G+cs))) = uint16(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(H+12)))
	*(*uint16)(unsafe.Add(a, uint32(G+6))) = uint16(dN)
	cu = G + ct
	aw = H + 16
	if uint32(aw) < uint32(cr) {
		G = cu
		H = aw
		goto a4
	}
	cv = cu
	ax = aw
a3:
	if uint32(cq) <= uint32(ax) {
		goto a
	}
	ay = cv
	az = ax
a5:
	dO = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(dO)
	cw = az + 4
	if uint32(cw) < uint32(cq) {
		ay = ay + 2
		az = cw
		goto a5
	}
	goto a
aK:
	dB = *(*int32)(unsafe.Add(a, uint32(c+28)))
	b8 = dB
	goto aN
aL:
	b7 = 20
	goto aM
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ca = dC
	goto aR
aP:
	b9 = 20
	goto aQ
aV:
	dI = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ck = dI
	goto aY
aW:
	cj = 20
	goto aX
aZ:
	dJ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	cn = dJ
	goto a2
a0:
	cm = 20
	goto a1
H:
	cA = int32(uint32(W)>>2) & 7
	dP = base.I32_div_u_s(int32(2147483647), cA)
	if dP <= l1 {
		goto g
	}
	cB = cA * (l1 + 1)
	aB = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aC = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aB == aC {
		goto a6
	}
	if aB == 0 {
		goto a7
	}
	Fn2582(m, aB)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
a7:
	aD = Fn2591(m, aC, cB)
	a = m.M
	if aD == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aD
	V = aD
a8:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	dQ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	switch int32(uint32(dQ)>>2)&7 + -1 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(V+l1<<2))) = 0
n:
	if l1 < 536870911 {
		q = Q
		goto c
	}
g:
	dT = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = Fn1228(m, dT)
	a = m.M
	goto e
a6:
	U = Fn2591(m, aC, cB)
	a = m.M
	if U == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = U
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = U
	V = U
	goto a8
ba:
	dS = 0
	*(*uint16)(unsafe.Add(a, uint32(V+l1<<1))) = uint16(dS)
	goto n
a9:
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(V+l1))) = uint8(dR)
	goto n
}
func Fn3365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var P, d, Q, R, S, f, T, U, n, V, s, W, X, Y, h, t int32
	var Z, e, u, aa, ab, ac, ad, ae, af, ag, i, v, w, g, x, ah int32
	var b, y, ai, aj, o, ak, z, A, B, al, j, C, am, an, ao, ap int32
	var aq, ar, D, E, F, p, as, at, q, au, G, H, r, I, k, l int32
	var av, aw, J, K, L, N, O, ax, c int32
	_, _ = Y, aw
	P = m.G0
	d = P - 32
	m.G0 = d
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q != 0 {
		goto c
	}
	R = 0
	S = m.G0
	f = S - 16
	m.G0 = f
	T = *(*int32)(unsafe.Add(a, _consts[13]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99])))
	if l0 != 0 {
		goto g
	}
	n = 16795051
h:
	V = Fn2030(m, U, n, f+12)
	a = m.M
	if V < 0 {
		h = R
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s != 0 {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[100]))
	Y = Fn4454(m, X, 17023042, f)
	a = m.M
	h = W
d:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if h != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = d + 32
	return c
c:
	t = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	Z = m.G0
	e = Z - 32
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(l5)))
	if u != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l7
	aa = *(*int32)(unsafe.Add(a, _consts[101]))
	ab = Fn909(m, aa, 16811062, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l5))) = ab
b:
	m.G0 = e + 32
	g = 0
	x = *(*int32)(unsafe.Add(a, uint32(l5)))
	if x == g {
		c = g
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn903(m, ah, x)
	a = m.M
	if b == 0 {
		c = g
		goto a
	}
	y = 4
	ai = *(*int32)(unsafe.Add(a, uint32(b+y)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&y != 0 {
		goto j
	}
	o = 0
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ak, 16901110)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		c = o
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		c = o
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = o
	goto a
g:
	n = l0
	goto h
i:
	ac = Fn1211(m, u, l6)
	a = m.M
	if ac != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l5)))
	ae = Fn1217(m, ad, l7)
	a = m.M
	if ae != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l5)))
	ag = Fn1223(m, af, l3)
	a = m.M
	if ag == 0 {
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l5)))
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 28
	B = 16
	al = m.G0
	j = al - B
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d + B
	C = 4
	am = *(*int32)(unsafe.Add(a, uint32(b+C)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&C != 0 {
		goto k
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ap, 16900702)
	a = m.M
	D = ao
l:
	m.G0 = j + 16
	if D != 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = g
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = g
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(d)+28))
	as = *(*int32)(unsafe.Add(a, uint32(p+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&24 != 0 {
		goto n
	}
	q = 0
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, au, 16901110)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		c = q
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		c = q
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = q
	goto a
k:
	aq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ar = Fn4600(m, b, b+16, aq, 16901107, j+12, 0)
	a = m.M
	D = ar
	goto l
n:
	r = *(*int32)(unsafe.Add(a, uint32(l8)))
	if -1 < r {
		k = r
		goto o
	}
	I = r + t
	*(*int32)(unsafe.Add(a, uint32(l8))) = I
	k = I
o:
	l = 0
	if k < l {
		goto p
	}
	if k <= t {
		goto q
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	av = *(*int32)(unsafe.Add(a, _consts[102]))
	aw = Fn4454(m, av, 16821597, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = l
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = l
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = l
	goto a
q:
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
r:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c = ax
	goto a
}
func Fn3394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b7, s, aL, aM, am, an, w, e, aN, aO, b8, aP, ao, O, y, aQ int32
	var aR, B, P, Q, ap, aq, aS, aT, aU, aV, R, C, aW, aX, ar, aY int32
	var aZ, f, b, t, a0, a1, ad, a2, as, ae, a3, at, a4, a5, b9, a6 int32
	var au, af, a7, a8, a9, S, I, k, l, n, av, ba, ca, bb, bc, bd int32
	var be, cb, bf, aw, T, z, bg, bh, D, U, V, ax, ay, bi, bj, bk int32
	var bl, W, E, bm, bn, az, bo, bp, g, c, u, bq, br, ag, bs, aA int32
	var ah, bt, aB, bu, bv, cc, bw, aC, ai, bx, by, bz, X, J, o, p int32
	var h, x, bA, bB, bC, bD, bE, bF, bG, cd, bH, aD, Y, A, bI, bJ int32
	var F, Z, aa, aE, aF, bK, bL, bM, bN, ab, G, bO, bP, aG, bQ, bR int32
	var i, d, v, bS, bT, aj, bU, aH, ak, bV, aI, bW, bX, ce, bY, aJ int32
	var al, bZ, b0, b1, ac, K, q, r, j, aK, L, H, b2, b3, b4, b5 int32
	var b6, N int32
	b7 = m.G0
	s = b7 - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l0
	switch l5 + -1 {
	case 0:
		am = 0
		an = 1
		goto j
	case 1:
		goto w
	default:
		N = -3
	case 5:
		goto x
	}
e:
	m.G0 = s + 16
	return N
j:
	if l1 <= 536870910 {
		goto y
	}
	N = -1
	goto e
x:
	aM = 1
	am = aM
	an = aM
	goto j
w:
	aL = 0
	am = aL
	an = aL
	goto j
y:
	w = Fn2575(m, l1<<2+4)
	a = m.M
	if w == 0 {
		N = -1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	e = l0 + l1
	if uint32(e) <= uint32(l0) {
		goto f
	}
	if an != 0 {
		goto z
	}
A:
	aN = s + 12
	aO = s + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = w + b8<<2
	ao = *(*int32)(unsafe.Add(a, uint32(aN)))
	if uint32(ao) < uint32(e) {
		goto B
	}
	k = aP
	l = ao
	n = 0
a:
	*(*int32)(unsafe.Add(a, uint32(aN))) = l
	*(*int32)(unsafe.Add(a, uint32(aO))) = (k - w) >> 2
	av = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if n != 0 {
		goto C
	}
	if av == e {
		goto f
	}
C:
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	*(*int32)(unsafe.Add(a, uint32(w+ba<<2))) = ca | 56320
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ba + bb
	bc = av + bb
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bc
	if uint32(bc) < uint32(e) {
		goto A
	}
f:
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(w+b5<<2))) = b6
	if l3 == b6 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b5
D:
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	N = 0
	goto e
z:
	if am == 0 {
		goto E
	}
F:
	bd = s + 12
	be = s + 8
	cb = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = w + cb<<2
	aw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(aw) < uint32(e) {
		goto G
	}
	o = bf
	p = aw
	h = 0
b:
	*(*int32)(unsafe.Add(a, uint32(bd))) = p
	*(*int32)(unsafe.Add(a, uint32(be))) = (o - w) >> 2
	x = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if h != 0 {
		goto H
	}
	if x == e {
		goto f
	}
H:
	if e-x < 3 {
		L = x
		H = h
		goto d
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if bA&240 != 224 {
		L = x
		H = h
		goto d
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(x+1))))
	if bB&192 != 128 {
		L = x
		H = h
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	if bC&192 != 128 {
		L = x
		H = h
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(w+bD<<2))) = bB<<6&4032 | bA<<12&61440 | bC&63
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bD + 1
	bE = x + 3
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bE
	if uint32(e) <= uint32(bE) {
		goto f
	}
	goto F
B:
	O = aP
	y = ao
I:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	aR = aQ & 255
	if 0 <= aQ {
		goto J
	}
	f = O
	b = y
	t = aR
K:
	if 223 < uint32(t) {
		goto L
	}
	if 194 <= uint32(t) {
		goto M
	}
	k = f
	l = b
	n = 1
	goto a
N:
	k = S
	l = I
	n = 0
	goto a
g:
	if uint32(I) < uint32(e) {
		O = S
		y = I
		goto I
	}
	goto N
J:
	if y&3 == 0 {
		goto O
	}
	ar = O
	aY = y
	aZ = aR
P:
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ
	S = ar + 4
	I = aY + 1
	goto g
O:
	if uint32(y+4) <= uint32(e) {
		goto Q
	}
	R = O
	C = y
t:
	if C != e {
		goto R
	}
	k = R
	l = C
	n = 0
	goto a
Q:
	B = O
	P = y
S:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q&-2139062144 == 0 {
		goto T
	}
	R = B
	C = P
	goto t
U:
	R = aU
	C = aV
	goto t
T:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = int32(uint32(Q) >> 24)
	ap = 127
	*(*int32)(unsafe.Add(a, uint32(B))) = Q & ap
	aq = 8
	aS = 16
	*(*int32)(unsafe.Add(a, uint32(B+aq))) = int32(uint32(Q)>>(uint(aS)%32)) & ap
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(B+aT))) = int32(uint32(Q)>>(uint(aq)%32)) & ap
	aU = B + aS
	aV = P + aT
	if uint32(P+aq) <= uint32(e) {
		B = aU
		P = aV
		goto S
	}
	goto U
R:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	aX = aW & 255
	if aW < 0 {
		f = R
		b = C
		t = aX
		goto K
	}
	ar = R
	aY = C
	aZ = aX
	goto P
L:
	if 239 < uint32(t) {
		goto V
	}
	a1 = e - b
	if 2 < a1 {
		goto W
	}
	ad = 2
	if a1 != ad {
		goto k
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < a2 {
		k = f
		l = b
		n = ad
		goto a
	}
	if 4294967199 < uint32(a2) {
		goto X
	}
	if t != 224 {
		goto k
	}
	k = f
	l = b
	n = ad
	goto a
M:
	if !(2 <= e-b) {
		k = f
		l = b
		n = 0
		goto a
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if !(a0 <= -65) {
		k = f
		l = b
		n = 2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t<<6 + a0&255 + -12416
	S = f + 4
	I = b + 2
	goto g
V:
	if uint32(t) <= 244 {
		goto Y
	}
	k = f
	l = b
	n = 1
	goto a
W:
	as = 2
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < ae {
		k = f
		l = b
		n = as
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if t != 224 {
		goto Z
	}
	if 4294967200 <= uint32(ae) {
		goto l
	}
	k = f
	l = b
	n = as
	goto a
k:
	k = f
	l = b
	n = 0
	goto a
X:
	if t == 237 {
		k = f
		l = b
		n = ad
		goto a
	}
	goto k
l:
	if base.I32_extend8_s(a3) < -64 {
		goto aa
	}
	k = f
	l = b
	n = 3
	goto a
Z:
	if t != 237 {
		goto l
	}
	if 4294967199 < uint32(ae) {
		k = f
		l = b
		n = as
		goto a
	}
	goto l
aa:
	*(*int32)(unsafe.Add(a, uint32(f))) = t<<12 + ae&255<<6 + a3 + -925824
	S = f + 4
	I = b + 3
	goto g
Y:
	at = e - b
	if 3 < at {
		goto ab
	}
	a4 = 0
	if at < 2 {
		k = f
		l = b
		n = a4
		goto a
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if a5 <= -65 {
		goto ac
	}
	k = f
	l = b
	n = 2
	goto a
ab:
	au = 2
	af = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < af {
		k = f
		l = b
		n = au
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if t != 240 {
		goto ad
	}
	if 4294967184 <= uint32(af) {
		goto m
	}
	k = f
	l = b
	n = au
	goto a
ac:
	if 4294967183 < uint32(a5) {
		goto ae
	}
	if t == 240 {
		k = f
		l = b
		n = 2
		goto a
	}
af:
	if at != 3 {
		k = f
		l = b
		n = a4
		goto a
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if b9 < -64 {
		goto ag
	}
	a6 = 3
ah:
	k = f
	l = b
	n = a6
	goto a
ae:
	if t != 244 {
		goto af
	}
	k = f
	l = b
	n = 2
	goto a
ag:
	a6 = 0
	goto ah
m:
	if base.I32_extend8_s(a8) <= -65 {
		goto ai
	}
	k = f
	l = b
	n = 3
	goto a
ad:
	if t != 244 {
		goto m
	}
	if 4294967183 < uint32(af) {
		k = f
		l = b
		n = au
		goto a
	}
	goto m
ai:
	if !(base.I32_extend8_s(a7) <= -65) {
		k = f
		l = b
		n = 4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t<<18 + af&255<<12 + a8<<6 + a7 + -63447168
	a9 = 4
	S = f + a9
	I = b + a9
	goto g
d:
	Fn2578(m, w)
	a = m.M
	if l4 == 0 {
		goto aj
	}
	if H == 1 {
		goto ak
	}
	b2 = 16888753
al:
	if H != 0 {
		goto am
	}
	b3 = 16939387
an:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b3
aj:
	b4 = -2
	if l3 == 0 {
		N = b4
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = L - l0
	N = b4
	goto e
E:
	bF = s + 12
	bG = s + 8
	cd = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = w + cd<<2
	aD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(aD) < uint32(e) {
		goto ao
	}
	q = bH
	r = aD
	j = 0
c:
	*(*int32)(unsafe.Add(a, uint32(bF))) = r
	*(*int32)(unsafe.Add(a, uint32(bG))) = (q - w) >> 2
	aK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if j != 0 {
		L = aK
		H = j
		goto d
	}
	if aK == e {
		goto f
	}
	L = aK
	H = j
	goto d
G:
	T = bf
	z = aw
ap:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	bh = bg & 255
	if 0 <= bg {
		goto aq
	}
	g = T
	c = z
	u = bh
ar:
	if 223 < uint32(u) {
		goto as
	}
	if 194 <= uint32(u) {
		goto at
	}
	o = g
	p = c
	h = 1
	goto b
au:
	o = X
	p = J
	h = 0
	goto b
h:
	if uint32(J) < uint32(e) {
		T = X
		z = J
		goto ap
	}
	goto au
aq:
	if z&3 == 0 {
		goto av
	}
	az = T
	bo = z
	bp = bh
aw:
	*(*int32)(unsafe.Add(a, uint32(az))) = bp
	X = az + 4
	J = bo + 1
	goto h
av:
	if uint32(z+4) <= uint32(e) {
		goto ax
	}
	W = T
	E = z
u:
	if E != e {
		goto ay
	}
	o = W
	p = E
	h = 0
	goto b
ax:
	D = T
	U = z
az:
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V&-2139062144 == 0 {
		goto aA
	}
	W = D
	E = U
	goto u
aB:
	W = bk
	E = bl
	goto u
aA:
	*(*int32)(unsafe.Add(a, uint32(D+12))) = int32(uint32(V) >> 24)
	ax = 127
	*(*int32)(unsafe.Add(a, uint32(D))) = V & ax
	ay = 8
	bi = 16
	*(*int32)(unsafe.Add(a, uint32(D+ay))) = int32(uint32(V)>>(uint(bi)%32)) & ax
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(D+bj))) = int32(uint32(V)>>(uint(ay)%32)) & ax
	bk = D + bi
	bl = U + bj
	if uint32(U+ay) <= uint32(e) {
		D = bk
		U = bl
		goto az
	}
	goto aB
ay:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	bn = bm & 255
	if bm < 0 {
		g = W
		c = E
		u = bn
		goto ar
	}
	az = W
	bo = E
	bp = bn
	goto aw
as:
	if 239 < uint32(u) {
		goto aC
	}
	br = e - c
	if 2 < br {
		goto aD
	}
	ag = 2
	if br != ag {
		goto n
	}
	bs = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if -65 < bs {
		o = g
		p = c
		h = ag
		goto b
	}
	if 4294967199 < uint32(bs) {
		goto aE
	}
	if u != 224 {
		goto n
	}
	o = g
	p = c
	h = ag
	goto b
at:
	if !(2 <= e-c) {
		o = g
		p = c
		h = 0
		goto b
	}
	bq = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if !(bq <= -65) {
		o = g
		p = c
		h = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u<<6 + bq&255 + -12416
	X = g + 4
	J = c + 2
	goto h
aC:
	if uint32(u) <= 244 {
		goto aF
	}
	o = g
	p = c
	h = 1
	goto b
aD:
	aA = 2
	ah = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if -65 < ah {
		o = g
		p = c
		h = aA
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if u != 224 {
		goto aG
	}
	if 4294967200 <= uint32(ah) {
		goto o
	}
	o = g
	p = c
	h = aA
	goto b
n:
	o = g
	p = c
	h = 0
	goto b
aE:
	if u == 237 {
		o = g
		p = c
		h = ag
		goto b
	}
	goto n
o:
	if base.I32_extend8_s(bt) < -64 {
		goto aH
	}
	o = g
	p = c
	h = 3
	goto b
aG:
	if u != 237 {
		goto o
	}
	if 4294967199 < uint32(ah) {
		o = g
		p = c
		h = aA
		goto b
	}
	goto o
aH:
	*(*int32)(unsafe.Add(a, uint32(g))) = u<<12 + ah&255<<6 + bt + -925824
	X = g + 4
	J = c + 3
	goto h
aF:
	aB = e - c
	if 3 < aB {
		goto aI
	}
	bu = 0
	if aB < 2 {
		o = g
		p = c
		h = bu
		goto b
	}
	bv = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if bv <= -65 {
		goto aJ
	}
	o = g
	p = c
	h = 2
	goto b
aI:
	aC = 2
	ai = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if -65 < ai {
		o = g
		p = c
		h = aC
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if u != 240 {
		goto aK
	}
	if 4294967184 <= uint32(ai) {
		goto p
	}
	o = g
	p = c
	h = aC
	goto b
aJ:
	if 4294967183 < uint32(bv) {
		goto aL
	}
	if u == 240 {
		o = g
		p = c
		h = 2
		goto b
	}
aM:
	if aB != 3 {
		o = g
		p = c
		h = bu
		goto b
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	if cc < -64 {
		goto aN
	}
	bw = 3
aO:
	o = g
	p = c
	h = bw
	goto b
aL:
	if u != 244 {
		goto aM
	}
	o = g
	p = c
	h = 2
	goto b
aN:
	bw = 0
	goto aO
p:
	if base.I32_extend8_s(by) <= -65 {
		goto aP
	}
	o = g
	p = c
	h = 3
	goto b
aK:
	if u != 244 {
		goto p
	}
	if 4294967183 < uint32(ai) {
		o = g
		p = c
		h = aC
		goto b
	}
	goto p
aP:
	if !(base.I32_extend8_s(bx) <= -65) {
		o = g
		p = c
		h = 4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u<<18 + ai&255<<12 + by<<6 + bx + -63447168
	bz = 4
	X = g + bz
	J = c + bz
	goto h
ao:
	Y = bH
	A = aD
aQ:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	bJ = bI & 255
	if 0 <= bI {
		goto aR
	}
	i = Y
	d = A
	v = bJ
aS:
	if 223 < uint32(v) {
		goto aT
	}
	if 194 <= uint32(v) {
		goto aU
	}
	q = i
	r = d
	j = 1
	goto c
aV:
	q = ac
	r = K
	j = 0
	goto c
i:
	if uint32(K) < uint32(e) {
		Y = ac
		A = K
		goto aQ
	}
	goto aV
aR:
	if A&3 == 0 {
		goto aW
	}
	aG = Y
	bQ = A
	bR = bJ
aX:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bR
	ac = aG + 4
	K = bQ + 1
	goto i
aW:
	if uint32(A+4) <= uint32(e) {
		goto aY
	}
	ab = Y
	G = A
v:
	if G != e {
		goto aZ
	}
	q = ab
	r = G
	j = 0
	goto c
aY:
	F = Y
	Z = A
a0:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa&-2139062144 == 0 {
		goto a1
	}
	ab = F
	G = Z
	goto v
a2:
	ab = bM
	G = bN
	goto v
a1:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = int32(uint32(aa) >> 24)
	aE = 127
	*(*int32)(unsafe.Add(a, uint32(F))) = aa & aE
	aF = 8
	bK = 16
	*(*int32)(unsafe.Add(a, uint32(F+aF))) = int32(uint32(aa)>>(uint(bK)%32)) & aE
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(F+bL))) = int32(uint32(aa)>>(uint(aF)%32)) & aE
	bM = F + bK
	bN = Z + bL
	if uint32(Z+aF) <= uint32(e) {
		F = bM
		Z = bN
		goto a0
	}
	goto a2
aZ:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	bP = bO & 255
	if bO < 0 {
		i = ab
		d = G
		v = bP
		goto aS
	}
	aG = ab
	bQ = G
	bR = bP
	goto aX
aT:
	if 239 < uint32(v) {
		goto a3
	}
	bT = e - d
	if 2 < bT {
		goto a4
	}
	aj = 2
	if bT != aj {
		goto q
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -65 < bU {
		q = i
		r = d
		j = aj
		goto c
	}
	if 4294967199 < uint32(bU) {
		goto a5
	}
	if v != 224 {
		goto q
	}
	q = i
	r = d
	j = aj
	goto c
aU:
	if !(2 <= e-d) {
		q = i
		r = d
		j = 0
		goto c
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if !(bS <= -65) {
		q = i
		r = d
		j = 2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v<<6 + bS&255 + -12416
	ac = i + 4
	K = d + 2
	goto i
a3:
	if uint32(v) <= 244 {
		goto a6
	}
	q = i
	r = d
	j = 1
	goto c
a4:
	aH = 2
	ak = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -65 < ak {
		q = i
		r = d
		j = aH
		goto c
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if v != 224 {
		goto a7
	}
	if 4294967200 <= uint32(ak) {
		goto r
	}
	q = i
	r = d
	j = aH
	goto c
q:
	q = i
	r = d
	j = 0
	goto c
a5:
	if v == 237 {
		q = i
		r = d
		j = aj
		goto c
	}
	goto q
r:
	if base.I32_extend8_s(bV) < -64 {
		goto a8
	}
	q = i
	r = d
	j = 3
	goto c
a7:
	if v != 237 {
		goto r
	}
	if 4294967199 < uint32(ak) {
		q = i
		r = d
		j = aH
		goto c
	}
	goto r
a8:
	*(*int32)(unsafe.Add(a, uint32(i))) = v<<12 + ak&255<<6 + bV + -925824
	ac = i + 4
	K = d + 3
	goto i
a6:
	aI = e - d
	if 3 < aI {
		goto a9
	}
	bW = 0
	if aI < 2 {
		q = i
		r = d
		j = bW
		goto c
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if bX <= -65 {
		goto ba
	}
	q = i
	r = d
	j = 2
	goto c
a9:
	aJ = 2
	al = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -65 < al {
		q = i
		r = d
		j = aJ
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if v != 240 {
		goto bb
	}
	if 4294967184 <= uint32(al) {
		goto s
	}
	q = i
	r = d
	j = aJ
	goto c
ba:
	if 4294967183 < uint32(bX) {
		goto bc
	}
	if v == 240 {
		q = i
		r = d
		j = 2
		goto c
	}
bd:
	if aI != 3 {
		q = i
		r = d
		j = bW
		goto c
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	if ce < -64 {
		goto be
	}
	bY = 3
bf:
	q = i
	r = d
	j = bY
	goto c
bc:
	if v != 244 {
		goto bd
	}
	q = i
	r = d
	j = 2
	goto c
be:
	bY = 0
	goto bf
s:
	if base.I32_extend8_s(b0) <= -65 {
		goto bg
	}
	q = i
	r = d
	j = 3
	goto c
bb:
	if v != 244 {
		goto s
	}
	if 4294967183 < uint32(al) {
		q = i
		r = d
		j = aJ
		goto c
	}
	goto s
bg:
	if !(base.I32_extend8_s(bZ) <= -65) {
		q = i
		r = d
		j = 4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v<<18 + al&255<<12 + b0<<6 + bZ + -63447168
	b1 = 4
	ac = i + b1
	K = d + b1
	goto i
ak:
	b2 = 16888734
	goto al
am:
	b3 = b2
	goto an
}
func Fn3396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, f, y, g, i, j, r, z, A, d, k, b, l, c, B, C int32
	var s, t, D, E, F, n, o, G, H, I, J, e, u, p, v, w int32
	var K, L, q, x int32
	h = 0
	f = h
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	if y != 0 {
		f = f + 4
		goto d
	}
	g = (f + 0) >> 2
	switch l5 + -1 {
	case 0:
		i = h
		j = 0
		goto a
	case 1:
		goto e
	default:
		x = -3
	case 5:
		goto f
	}
g:
	return x
a:
	if g <= 536870910 {
		goto h
	}
	return -1
f:
	i = h
	j = 1
	goto a
e:
	i = 1
	j = 0
	goto a
h:
	r = g<<2 + 4
	if l4 == 0 {
		goto i
	}
	z = Fn2575(m, r)
	a = m.M
	d = z
j:
	if d != 0 {
		goto k
	}
	return -1
i:
	A = Fn2579(m, r)
	a = m.M
	d = A
	goto j
k:
	if g < 1 {
		p = d
		goto l
	}
	k = l0
	b = d
	l = 0
m:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(c) <= 127 {
		goto c
	}
	if 2047 < uint32(c) {
		goto n
	}
	B = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(B)
	C = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	e = b + 2
b:
	u = l + 1
	if g != u {
		k = k + 4
		b = e
		l = u
		goto m
	}
	p = e
l:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(v)
	w = p - d + 1
	if l4 == v {
		goto o
	}
	K = Fn2577(m, d, w)
	a = m.M
	q = K
p:
	if q != 0 {
		goto q
	}
	if l2 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
r:
	if l4 == 0 {
		goto s
	}
	Fn2578(m, d)
	a = m.M
	return -1
c:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c)
	e = b + 1
	goto b
n:
	if j|base.B2i32(c&-2048 != 55296) != 0 {
		goto t
	}
	if i&base.B2i32(c&57216 == 56448) != 0 {
		goto c
	}
	if l2 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
u:
	if l3 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16838304
v:
	if l4 == 0 {
		goto w
	}
	Fn2578(m, d)
	a = m.M
	return -2
t:
	if 65535 < uint32(c) {
		goto x
	}
	s = 63
	t = 128
	D = c&s | t
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(D)
	E = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	F = int32(uint32(c)>>6)&s | t
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(F)
	e = b + 3
	goto b
w:
	Fn2582(m, d)
	a = m.M
	return -2
x:
	n = 63
	o = 128
	G = c&n | o
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(G)
	H = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
	I = int32(uint32(c)>>6)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(I)
	J = int32(uint32(c)>>12)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(J)
	e = b + 4
	goto b
o:
	L = Fn2581(m, d, w)
	a = m.M
	q = L
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	x = 0
	goto g
s:
	Fn2582(m, d)
	a = m.M
	return -1
}
func Fn3847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, b, aL, t, P, aM, aN, aO, aP, aQ, u, aR, n, Q, aS, aT int32
	var o, A, aU, aV, R, aW, aX, S, aY, aZ, T, a0, v, w, a1, a2 int32
	var U, i, V, W, X, Y, Z, B, aa, a3, ab, a4, e, ac, C, D int32
	var a5, p, ad, E, q, F, c, a6, ae, af, ag, ah, ai, a7, aj, ak int32
	var G, al, am, an, f, H, I, a8, a9, r, ao, J, s, K, d, ba int32
	var ap, aq, ar, as, at, bb, au, av, L, aw, ax, ay, g, az, N, bc int32
	var bd, be, bf, O, bg, bh, j, aA, aB, k, aC, aD, h, x, aE, aF int32
	var y, aG, aH, z, aI, aJ, l int32
	_ = aQ
	aK = m.G0
	b = aK - 16
	m.G0 = b
	if l1 == 0 {
		goto l
	}
	aL = m.G0
	t = aL - 16
	m.G0 = t
	P = 1
	if l1 == 0 {
		u = P
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aM == 19637168 {
		goto s
	}
	Fn4503(m, 16938006, 2967)
	a = m.M
	u = 0
e:
	m.G0 = t + 16
	if u != 0 {
		goto l
	}
	l = 0
c:
	m.G0 = b + 16
	return l
l:
	aR = 0
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = n + 41388
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[103]))))
	if aS == 4 {
		goto t
	}
	aT = Fn5066(m, Q, 1589, Q)
	a = m.M
	if aT < 0 {
		l = aR
		goto c
	}
t:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	aV = Fn2340(m, A, aU, b+12)
	a = m.M
	if aV < o {
		h = o
		goto d
	}
	R = 0
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	aX = Fn2340(m, A, aW, b+8)
	a = m.M
	if aX < R {
		h = R
		goto d
	}
	S = 0
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	aZ = Fn2340(m, l0, aY, b+4)
	a = m.M
	if aZ < S {
		h = S
		goto d
	}
	T = 19731580
	a0 = 0
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	if w == a0 {
		goto u
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107]))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108]))) = a2 + -1
	Fn2386(m, w)
	a = m.M
	i = w
v:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	X = *(*int32)(unsafe.Add(a, uint32(W+3836)))
	Y = X + 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	B = i + -8
	*(*int32)(unsafe.Add(a, uint32(Z))) = B
	aa = i + -4
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z | a3&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = V
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = V
	ab = W + 3824
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = X
	*(*int32)(unsafe.Add(a, uint32(Y))) = B
	e = i
w:
	if e != 0 {
		goto x
	}
	k = 0
f:
	aC = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < aC {
		h = k
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, _consts[109])) = aD
	if aD != 0 {
		h = k
		goto d
	}
	Fn2323(m, T)
	a = m.M
	h = k
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto g
	}
	Fn2323(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto h
	}
	Fn2323(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == 0 {
		l = h
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		l = h
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		l = h
		goto c
	}
	Fn2323(m, z)
	a = m.M
	l = h
	goto c
s:
	aN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aN == 0 {
		u = P
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 16943168
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	aQ = Fn4454(m, aP, 16804087, t)
	a = m.M
	u = aO
	goto e
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac == 0 {
		goto y
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = m.G0
	p = a5 - 16
	m.G0 = p
	if D == C {
		f = C
		goto a
	}
	ad = -1
	E = Fn581(m, D)
	a = m.M
	if E == ad {
		f = ad
		goto a
	}
	if E < 1 {
		f = 0
		goto a
	}
	q = -1
	F = 0
z:
	c = Fn508(m, D, F)
	a = m.M
	if c == 0 {
		f = q
		goto a
	}
	a6 = Fn1954(m, ac, c, p+12)
	a = m.M
	if -1 < a6 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		f = q
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		f = q
		goto a
	}
	Fn2323(m, c)
	a = m.M
	f = q
a:
	m.G0 = p + 16
	if f < 0 {
		j = C
		goto i
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = m.G0
	r = a9 - 16
	m.G0 = r
	if I == H {
		g = H
		goto b
	}
	ao = -1
	J = Fn581(m, I)
	a = m.M
	if J == ao {
		g = ao
		goto b
	}
	if J < 1 {
		g = 0
		goto b
	}
	s = -1
	K = 0
B:
	d = Fn508(m, I, K)
	a = m.M
	if d == 0 {
		g = s
		goto b
	}
	ba = Fn1954(m, a8, d, r+12)
	a = m.M
	if -1 < ba {
		goto C
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		g = s
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		g = s
		goto b
	}
	Fn2323(m, d)
	a = m.M
	g = s
b:
	m.G0 = r + 16
	if g < 0 {
		j = H
		goto i
	}
y:
	if l2 == 0 {
		goto D
	}
	az = 0
	if e == az {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if l2 == 0 {
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if bc&536870912 != 0 {
		goto F
	}
E:
	if N == 19614240 {
		goto G
	}
	bd = Fn2866(m, N, 19614240)
	a = m.M
	if bd == 0 {
		goto m
	}
G:
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, be, 16789825)
	a = m.M
	O = -1
n:
	if O < 0 {
		j = az
		goto i
	}
D:
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = Fn900(m, bg, A, T, e)
	a = m.M
	j = bh
i:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		k = j
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		k = j
		goto f
	}
	Fn2323(m, e)
	a = m.M
	k = j
	goto f
u:
	U = Fn4588(m, 19611248)
	a = m.M
	if U != 0 {
		i = U
		goto v
	}
	Fn1928(m, 19614452)
	a = m.M
	e = 0
	goto w
H:
	f = 0
	goto a
A:
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ag != 0 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	an = F + 1
	if E != an {
		F = an
		goto z
	}
	goto H
I:
	a7 = Fn1964(m, e, c, ag)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto o
	}
	Fn2323(m, c)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(p)+12))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = am
	if am != 0 {
		goto p
	}
	Fn2323(m, G)
	a = m.M
p:
	if a7 <= -1 {
		f = q
		goto a
	}
	goto j
J:
	g = 0
	goto b
C:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ar != 0 {
		goto K
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto k
	}
	Fn2323(m, d)
	a = m.M
k:
	ay = K + 1
	if J != ay {
		K = ay
		goto B
	}
	goto J
K:
	bb = Fn1964(m, e, d, ar)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto q
	}
	Fn2323(m, d)
	a = m.M
q:
	L = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ax
	if ax != 0 {
		goto r
	}
	Fn2323(m, L)
	a = m.M
r:
	if bb <= -1 {
		g = s
		goto b
	}
	goto k
F:
	bf = Fn1983(m, e, l2, 1, 0)
	a = m.M
	O = bf
	goto n
m:
	Fn4503(m, 16937485, 4369)
	a = m.M
	O = -1
	goto n
}
func Fn4035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, D, E, F, G, o, H, I, J, K, e, p, L, N, f, q int32
	var r, s, O, P, t, Q, R, g, S, au, h, i, u, b, j, T int32
	var U, V, W, v, X, Y, w, k, Z, aa, x, ab, ac, ad, ae, af int32
	var ag, c, ah, ai, aj, ak, y, al, am, an, z, ao, ap, A, aq, ar int32
	var as, B, C, l, av, at, n int32
	_ = au
	d = l0 + 16
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = d + D
	if D < 41 {
		u = d
		b = E
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = F & 63
	if F&64 == 0 {
		K = G
		goto d
	}
	o = l0 + 17
	H = G
e:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	J = H<<6 | I&63
	if I&64 != 0 {
		o = o + 1
		H = J
		goto e
	}
	K = J
d:
	if K <= l1 {
		goto f
	}
	return 0
b:
	if uint32(u) < uint32(b) {
		goto g
	}
	return 0
f:
	e = d
	p = E
h:
	L = 1
	N = e + (p-e)>>(uint(L)%32)
	f = N
	q = N + L
i:
	r = -1
	s = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if r < s {
		f = f + r
		q = q + r
		goto i
	}
	O = s & 63
	if s&64 == 0 {
		g = O
		goto j
	}
	P = O
	t = q
k:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	R = P<<6 | Q&63
	if Q&64 != 0 {
		P = R
		t = t + 1
		goto k
	}
	g = R
j:
	S = f + 0
	au = base.B2i32(l1 < g)
	if l1 < g {
		goto l
	}
	h = p
m:
	if l1 < g {
		goto n
	}
	i = S
o:
	if 40 < h-i {
		e = i
		p = h
		goto h
	}
	u = i
	b = h
	goto b
l:
	h = S
	goto m
n:
	i = e
	goto o
g:
	j = u
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	U = T & 63
	if T&64 == 0 {
		w = U
		k = j
		goto q
	}
	V = U
	W = j
r:
	v = W + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Y = V<<6 | X&63
	if X&64 != 0 {
		V = Y
		W = v
		goto r
	}
	w = Y
	k = v
q:
	if l1 < w {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	aa = Z & 63
	if Z&64 == 0 {
		af = k
		ag = aa
		goto s
	}
	x = k
	ab = aa
t:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	ad = ab<<6 | ac&63
	ae = x + 1
	if ac&64 != 0 {
		x = ae
		ab = ad
		goto t
	}
	af = ae
	ag = ad
s:
	c = af + 2
	if ag+w <= l1 {
		goto u
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ai = ah & 63
	if ah&64 == 0 {
		an = ai
		z = c
		goto v
	}
	aj = ai
	ak = c
w:
	y = ak + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	am = aj<<6 | al&63
	if al&64 != 0 {
		aj = am
		ak = y
		goto w
	}
	an = am
	z = y
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	ap = ao & 63
	if ao&64 == 0 {
		B = ap
		goto x
	}
	A = z + 2
	aq = ap
y:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	as = aq<<6 | ar&63
	if ar&64 != 0 {
		A = A + 1
		aq = as
		goto y
	}
	B = as
x:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = B >> (uint(C) % 32)
	*(*int32)(unsafe.Add(a, uint32(l4))) = B & C
	return C
z:
	return 0
a:
	goto z
u:
	if uint32(b) <= uint32(c) {
		n = c
		goto c
	}
	l = c
A:
	av = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if av < 0 {
		n = l
		goto c
	}
	at = l + 1
	if at != b {
		l = at
		goto A
	}
	n = b
c:
	if uint32(n) < uint32(b) {
		j = n
		goto p
	}
	goto a
	goto a
}
func Fn4088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, f, j, aA, I, o, p, J, K, L, q, N, aB, O, r, s int32
	var t, u, aC, e, v, aD, aE, aF, P, Q, g, aG, R, S, aH, T int32
	var aI, U, V, aJ, W, X, Y, aK, i, Z, aa, ab, k, l, w, ac int32
	var ad, ae, aL, af, aM, aN, n, ag, ah, aO, ai, x, h, aP, aj, ak int32
	var b, aQ, aR, aS, y, aT, aU, aV, al, am, aW, z, aX, A, an, B int32
	var C, ao, ap, aq, D, ar, aY, as, E, F, aZ, at, G, au, av, a0 int32
	var a1, a2, a3, d, H, aw, ax, ay, a4, a5, a6, a7, c int32
	_, _, _ = aJ, a1, a5
	az = m.G0
	f = az - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19614240 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if aA&536870912 != 0 {
		goto i
	}
	I = 19614240
	o = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if o != 0 {
		goto s
	}
	p = j
t:
	if p != I {
		goto u
	}
	s = 1
j:
	if s == 0 {
		goto v
	}
i:
	t = 19699392
	u = f + 12
	aC = m.G0
	e = aC - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if v == 19614240 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if aD&536870912 != 0 {
		goto b
	}
	aE = Fn2866(m, v, 19614240)
	a = m.M
	if aE != 0 {
		goto b
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
k:
	m.G0 = e + 16
	if 0 <= w {
		goto l
	}
m:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ah == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if aO != 0 {
		c = -1
		goto a
	}
w:
	ai = -1
	x = 0
	h = Fn3310(m, 16811200)
	a = m.M
	if h != 0 {
		goto x
	}
	b = 0
y:
	if b == 0 {
		c = ai
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+87))))
	if aR&32 == 0 {
		goto z
	}
	aS = 19699392
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if aT&32 != 0 {
		goto A
	}
	if y == 19614240 {
		goto B
	}
	aU = Fn2866(m, y, 19614240)
	a = m.M
	if aU == 0 {
		goto C
	}
B:
	aV = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aV, 16789825)
	a = m.M
	z = -1
n:
	if z < 0 {
		goto c
	}
	d = b
o:
	if l2 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	c = 0
a:
	m.G0 = f + 16
	return c
l:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ag != 0 {
		d = ag
		goto o
	}
	goto m
v:
	ac = 19699392
	ad = f + 12
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ae == 19611248 {
		goto E
	}
	if ae != 19614240 {
		goto F
	}
E:
	aL = Fn1954(m, l1, ac, ad)
	a = m.M
	n = aL
d:
	if n <= -1 {
		goto m
	}
	goto l
e:
	s = r
	goto j
s:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if L < 1 {
		r = K
		goto e
	}
	q = o + 16
	N = L
G:
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if aB == I {
		goto H
	}
	O = N + -1
	if O == 0 {
		r = K
		goto e
	}
	q = q + 4
	N = O
	goto G
I:
	r = 0
	goto e
u:
	J = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if J != 0 {
		p = J
		goto t
	}
	goto I
H:
	s = 1
	goto j
b:
	aF = *(*int32)(unsafe.Add(a, _consts[110]))
	if aF != 19646544 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, _consts[111]))
	if P != -1 {
		Y = P
		goto p
	}
J:
	Q = Fn2347(m, t)
	a = m.M
	if Q != -1 {
		Y = Q
		goto p
	}
	g = Fn4477(m)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	if aG == R {
		goto K
	}
	Fn4456(m, g)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
	goto k
p:
	aK = Fn1934(m, l1, t, Y, e+12)
	a = m.M
	if aK != -3 {
		goto L
	}
	k = 0
	l = -1
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	w = l
	goto k
K:
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if S != 19614240 {
		goto M
	}
	U = 17017318
	V = R
N:
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	aJ = Fn4454(m, V, U, e)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
	goto f
M:
	aH = Fn2866(m, S, 19614240)
	a = m.M
	if aH != 0 {
		goto O
	}
	T = 17017359
P:
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	U = T
	V = aI
	goto N
O:
	T = 17017318
	goto P
L:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		Z = 0
		k = Z
		l = Z
		goto g
	}
	aa = 1
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		k = i
		l = aa
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
	k = i
	l = aa
	goto g
F:
	af = Fn506(m, l1, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad))) = af
	if af != 0 {
		n = 1
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, _consts[32]))
	aN = Fn4474(m, aM)
	a = m.M
	if aN == 0 {
		n = -1
		goto d
	}
	Fn4479(m)
	a = m.M
	n = 0
	goto d
x:
	aP = Fn4802(m, h, x, h, x, x)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto q
	}
	Fn2323(m, h)
	a = m.M
q:
	b = aP
	goto y
c:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		c = ai
		goto a
	}
	G = -1
	au = at + G
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		c = G
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[112]))
	if av == 0 {
		goto Q
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[113]))
	a1 = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, a0)
	a = m.M
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+24)))
	m.T0[a3].(func(*base.Module, int32))(m, b)
	a = m.M
	c = G
	goto a
z:
	aX = Fn512(m, l1, 19699392, b)
	a = m.M
	if -1 < aX {
		d = b
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A == 19614240 {
		goto R
	}
	an = 19614240
	B = *(*int32)(unsafe.Add(a, uint32(A+172)))
	if B != 0 {
		goto S
	}
	C = A
T:
	if C != an {
		goto U
	}
	F = 1
r:
	if F == 0 {
		goto c
	}
R:
	aZ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aZ, 16812892)
	a = m.M
	goto c
A:
	al = *(*int32)(unsafe.Add(a, _consts[114]))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 1
W:
	aW = Fn1946(m, l1, aS, b)
	a = m.M
	z = aW
	goto n
C:
	Fn4503(m, 16937485, 2799)
	a = m.M
	z = -1
	goto n
h:
	F = E
	goto r
S:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if aq < 1 {
		E = ap
		goto h
	}
	D = B + 16
	ar = aq
X:
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if aY == an {
		goto Y
	}
	as = ar + -1
	if as == 0 {
		E = ap
		goto h
	}
	D = D + 4
	ar = as
	goto X
Z:
	E = 0
	goto h
U:
	ao = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if ao != 0 {
		C = ao
		goto T
	}
	goto Z
Y:
	F = 1
	goto r
D:
	H = 0
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		c = H
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		c = H
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[112]))
	if ay == 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[113]))
	a5 = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, a4)
	a = m.M
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+24)))
	m.T0[a7].(func(*base.Module, int32))(m, d)
	a = m.M
	c = H
	goto a
}
func Fn4130(m *base.Module, l0 int32) int32 {
	a := m.M
	var aS, b, w, n, x, y, Z, aa, ab, z, ac, aT, ad, A, B, aU int32
	var o, C, p, D, E, ae, af, ag, F, ah, aV, ai, G, H, aj, ak int32
	var al, I, am, J, q, aW, h, d, aX, aY, aZ, a0, a1, a2, an, i int32
	var ao, ap, K, r, L, aq, ar, N, O, as, at, au, P, av, aw, j int32
	var a3, k, ax, a4, a5, a6, f, a7, ay, az, a8, a9, e, Q, aA, aB int32
	var aC, aD, ba, aE, aF, aG, bb, l, R, aH, bc, bd, be, aI, bf, bg int32
	var bh, aJ, bi, bj, s, aK, aL, bk, aM, S, bl, c, t, bm, bn, bo int32
	var u, T, v, U, V, aN, aO, aP, W, aQ, bp, aR, X, Y, bq, br int32
	var bs, bt, g int32
	_, _, _, _ = aY, a2, bd, bt
	aS = m.G0
	b = aS - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, _consts[101]))
	if w == n {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(w+172)))
	if x != 0 {
		goto o
	}
	y = w
p:
	if y != n {
		goto q
	}
	B = 1
h:
	if B == 0 {
		goto r
	}
n:
	aU = Fn4131(m, l0)
	a = m.M
	g = aU
a:
	m.G0 = b + 48
	return g
r:
	o = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, _consts[115]))
	if C == p {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(C+172)))
	if D != 0 {
		goto t
	}
	E = C
u:
	if E != p {
		goto v
	}
	H = 1
i:
	if H == 0 {
		goto w
	}
s:
	aj = b + 44
	ak = 40
	al = b + ak
	I = b + 36
	am = 32
	J = b + am
	q = b + 28
	aW = m.G0
	h = aW - am
	m.G0 = h
	d = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	if d != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16799253
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	aY = Fn4454(m, aX, 16793923, h)
	a = m.M
	j = -1
b:
	m.G0 = h + 32
	if j < 0 {
		g = o
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = a3 << 2
	if k != 0 {
		goto y
	}
	e = 19697544
c:
	if e != 0 {
		goto z
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aA {
		g = o
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB
	if aB != 0 {
		g = o
		goto a
	}
	Fn2323(m, Q)
	a = m.M
	g = o
	goto a
d:
	B = A
	goto h
o:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if ab < 1 {
		A = aa
		goto d
	}
	z = x + 16
	ac = ab
A:
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if aT == n {
		goto B
	}
	ad = ac + -1
	if ad == 0 {
		A = aa
		goto d
	}
	z = z + 4
	ac = ad
	goto A
C:
	A = base.B2i32(n == 19638760)
	goto d
q:
	Z = *(*int32)(unsafe.Add(a, uint32(y+128)))
	if Z != 0 {
		y = Z
		goto p
	}
	goto C
B:
	B = 1
	goto h
w:
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, _consts[116]))
	if T == v {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(T+172)))
	if U != 0 {
		goto E
	}
	V = T
F:
	if V != v {
		goto G
	}
	Y = 1
j:
	if Y == 0 {
		goto H
	}
D:
	bq = Fn4131(m, l0)
	a = m.M
	g = bq
	goto a
e:
	H = G
	goto i
t:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if ag < 1 {
		G = af
		goto e
	}
	F = D + 16
	ah = ag
I:
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if aV == p {
		goto J
	}
	ai = ah + -1
	if ai == 0 {
		G = af
		goto e
	}
	F = F + 4
	ah = ai
	goto I
K:
	G = base.B2i32(p == 19638760)
	goto e
v:
	ae = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if ae != 0 {
		E = ae
		goto u
	}
	goto K
J:
	H = 1
	goto i
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+84)))
	if a0&134217728 == 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(h)+20)) = 16817289
		a1 = *(*int32)(unsafe.Add(a, _consts[4]))
		a2 = Fn4454(m, a1, 16834694, h+16)
		a = m.M
		j = -1
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
L:
	i = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if al == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = i
M:
	if I|q == 0 {
		L = -1
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	ap = 0
	if ap < ao {
		goto N
	}
	K = ap
O:
	if K < i {
		goto P
	}
	r = i - base.B2i32(i != 0)
Q:
	if I == 0 {
		L = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	L = r
k:
	if J|q == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ar = 1
	if ar < aq {
		goto R
	}
	N = ar
S:
	if N < i {
		goto T
	}
	O = i
U:
	if J == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = O
V:
	if q == 0 {
		goto l
	}
	as = O - L
	at = 0
	if at < as {
		goto W
	}
	au = at
X:
	*(*int32)(unsafe.Add(a, uint32(q))) = au
l:
	if aj == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = d
	j = 0
	goto b
N:
	K = ao
	goto O
P:
	r = K
	goto Q
R:
	N = aq
	goto S
T:
	O = N
	goto U
W:
	au = as
	goto X
Y:
	P = 0
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		j = P
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		j = P
		goto b
	}
	Fn2323(m, d)
	a = m.M
	j = P
	goto b
z:
	aC = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if aC&32 == 0 {
		goto Z
	}
	if aC&64 != 0 {
		goto aa
	}
	aD = 28
ab:
	aE = e + aD
ac:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bb <= aG {
		s = aF
		goto ad
	}
	l = aE
	R = aG
ae:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aF+16+R))))
	bc = 30812
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bc)
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[117]))
	aI = 4
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(aH)>>(uint(aI)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, _consts[117]))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+aH&15))))
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(bh)
	aJ = R + 1
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aJ < bi {
		l = l + aI
		R = aJ
		goto ae
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = bj
ad:
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto m
	}
	Fn2323(m, s)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk
	aM = 17010674
	S = 0
	bl = m.G0
	c = bl - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	t = Fn5126(m, aM, S)
	a = m.M
	if t < S {
		u = S
		goto f
	}
	if t != 0 {
		goto af
	}
	u = 19619644
f:
	m.G0 = c + 16
	g = u
	goto a
y:
	ax = 1
	if !(-1 < k) {
		a4 = 0
		a5 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, a5, 16782917)
		a = m.M
		e = a4
		goto c
	}
	if !(uint32(k) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(ax))%32)))) {
		a6 = Fn4493(m)
		a = m.M
		e = a6
		goto c
	}
	f = Fn2589(m, 20+ax*(k+1))
	a = m.M
	if f == 0 {
		a7 = Fn4493(m)
		a = m.M
		e = a7
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19646544
	ay = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = ay + 1
ag:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = k
	az = f + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = a8&-256 | 4 | 64 | 32
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+20+k))) = uint8(a9)
	e = f
	goto c
Z:
	ba = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aE = ba
	goto ac
aa:
	aD = 20
	goto ab
af:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bm
	if t == 1 {
		bn = Fn5127(m, c+8, c+4)
		a = m.M
		u = bn
		goto f
	}
	bo = Fn5128(m, c+8, c+4, 0, t)
	a = m.M
	u = bo
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[4]))
	bt = Fn4454(m, bs, 16872883, b+16)
	a = m.M
	g = br
	goto a
g:
	Y = X
	goto j
E:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if aP < 1 {
		X = aO
		goto g
	}
	W = U + 16
	aQ = aP
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if bp == v {
		goto ai
	}
	aR = aQ + -1
	if aR == 0 {
		X = aO
		goto g
	}
	W = W + 4
	aQ = aR
	goto ah
aj:
	X = base.B2i32(v == 19638760)
	goto g
G:
	aN = *(*int32)(unsafe.Add(a, uint32(V+128)))
	if aN != 0 {
		V = aN
		goto F
	}
	goto aj
ai:
	Y = 1
	goto j
}
func Fn4141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, K, L, N, O, P, Q, v, k, w, R, d, x, S, T, l int32
	var y, e, z, U, n, o, V, W, X, A, B, C, Y, D, E, f int32
	var F, Z, p, q, aa, ab, ac, G, H, I, r, g, s, t, u, h int32
	var J, i, j, b int32
	c = Fn3380(m, l0, 0)
	a = m.M
	if c == 0 {
		return -1
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[118]))))
	if L != 117 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[118]))))
	if O != 116 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[118]))))
	if Q != 102 {
		goto b
	}
	v = c + 3
	k = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if k == 95 {
		goto e
	}
	if k != 45 {
		d = v
		x = k
		goto f
	}
e:
	w = c + 4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	d = w
	x = R
f:
	switch x&255 + -49 {
	case 0:
		goto g
	default:
		b = -1
	case 2:
		goto h
	case 7:
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 0
d:
	b = 0
	goto a
b:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g == 0 {
		i = r
		j = g
		goto c
	}
	if g != r&255 {
		i = r
		j = g
		goto c
	}
	s = c + 1
	t = 16983210
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if h == 0 {
		i = u
		j = h
		goto c
	}
	J = 1
	if h == u&255 {
		s = s + J
		t = t + J
		goto j
	}
	i = u
	j = h
c:
	if j-i&255 != 0 {
		b = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto d
h:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if Y == 50 {
		goto k
	}
	b = -1
	goto a
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if T == 54 {
		goto l
	}
	b = -1
	goto a
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if S != 0 {
		b = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto d
l:
	l = 2
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	y = d + l
	e = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if e == 0 {
		b = l
		goto a
	}
	if e == 95 {
		goto m
	}
	if e != 45 {
		n = e
		o = y
		goto n
	}
m:
	z = d + 3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	n = U
	o = z
n:
	if n&255 == 0 {
		b = -1
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[118]))))
	if W != 101 {
		b = -1
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if X != 0 {
		b = -1
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n&255)+uint32(_consts[118]))))
	if A == 108 {
		goto o
	}
	B = -1
p:
	if A == 98 {
		goto q
	}
	C = B
r:
	b = C
	goto a
o:
	B = 2
	goto p
q:
	C = 1
	goto r
k:
	D = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	E = d + 2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if f == 0 {
		b = D
		goto a
	}
	if f == 95 {
		goto s
	}
	if f != 45 {
		p = f
		q = E
		goto t
	}
s:
	F = d + 3
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	p = Z
	q = F
t:
	if p&255 == 0 {
		b = -1
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[118]))))
	if ab != 101 {
		b = -1
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	if ac != 0 {
		b = -1
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p&255)+uint32(_consts[118]))))
	if G == 108 {
		goto u
	}
	H = -1
v:
	if G == 98 {
		goto w
	}
	I = H
x:
	b = I
	goto a
u:
	H = 4
	goto v
w:
	I = 3
	goto x
}
func Fn4144(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	switch l0 {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		a = 0
		goto a
	case 1, 10, 36, 95, 98, 105, 157, 158, 166, 167, 168, 198, 199, 202, 203, 204, 208, 209, 233, 235, 248:
		goto b
	case 2, 3, 5, 6, 8, 13, 22, 28, 42, 52, 54, 55, 66, 68, 72, 73, 107, 109, 113, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 205, 206, 207, 234, 236, 247:
		goto c
	case 4, 7, 35, 151, 152, 153, 251:
		goto d
	case 9, 11, 12, 14, 15, 16, 18, 21, 23, 24, 27, 29, 30, 33, 37, 38, 39, 40, 51, 56, 59, 69, 70, 71, 79, 89, 90, 94, 99, 100, 101, 102, 110, 111, 112, 114, 115, 117, 118, 119, 179, 180, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 210, 211, 212, 213, 214, 215, 216, 217, 218, 240, 241, 242, 243, 245, 246, 258, 259, 266:
		goto e
	case 41:
		goto f
	case 43:
		goto g
	case 44, 46, 47, 48, 49, 57, 103, 116:
		goto h
	case 45:
		goto i
	case 50:
		goto j
	case 53:
		goto k
	case 64:
		goto l
	case 65:
		goto m
	case 77:
		goto n
	case 78:
		goto o
	case 97:
		goto p
	case 104:
		goto q
	case 106:
		goto r
	case 108:
		goto s
	default:
	case 144:
		goto t
	case 145:
		goto u
	case 146:
		goto v
	case 147:
		goto w
	case 148:
		goto x
	case 149:
		goto y
	case 150:
		goto z
	case 154:
		goto A
	case 155:
		goto B
	case 156:
		goto C
	case 159:
		goto D
	case 160:
		goto E
	case 161:
		goto F
	case 162:
		goto G
	case 163:
		goto H
	case 164:
		goto I
	case 165:
		goto J
	case 249:
		goto K
	case 250:
		goto L
	}
	a = -1
a:
	return a
f:
	return 5
s:
	return l1 + 1
r:
	return l1 + 1
q:
	return l1 + 1
p:
	return l1 + 2
o:
	return l1 + 1
n:
	return l1 + 1
L:
	return l1 + 3
K:
	return l1 + 2
m:
	return l1 + 1
l:
	return l1 + 4
J:
	return l1 + 2
I:
	return l1 + 2
H:
	return l1 + 2
G:
	return l1 + 2
F:
	return l1 + 2
E:
	return l1 + 2
D:
	return l1 + 2
C:
	return l1 + 3
B:
	return l1 + 3
A:
	return l1 + 3
k:
	return l1 + 3
e:
	return 1
d:
	return 4
z:
	return l1 + 2
y:
	return l1 + 2
x:
	return l1 + 2
w:
	return l1 + 2
v:
	return l1 + 2
u:
	return l1 + 2
t:
	return l1 + 2
j:
	return l1 + 2
i:
	return l1 << 1
h:
	return l1
g:
	return l1&1 | 2
b:
	return 3
c:
	return 2
}
func Fn4359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, g, x, y, R, z, A, S, d, T, q, r, B, U, s, C int32
	var D, b, h, t, l, E, V, W, i, u, F, G, v, H, X, I int32
	var J, n, w, o, K, L, e, Y, c, p, Z, N, O, j, f, aa int32
	var P, k int32
	_, _, _ = U, Z, aa
	Q = m.G0
	g = Q - 16
	m.G0 = g
	x = -1
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = *(*int32)(unsafe.Add(a, uint32(y+3720)))
	z = R + 952
	if z == 0 {
		k = x
		goto a
	}
	A = y + 5524
	if A == 0 {
		k = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = z
	S = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	d = *(*int32)(unsafe.Add(a, uint32(g+8+int32(uint32(S)>>7)&4)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T == 0 {
		goto h
	}
	q = d + 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if r != 0 {
		goto i
	}
	B = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(B)
	if r != 0 {
		U = Fn5057(m, q, -1, 1)
		a = m.M
	}
h:
	s = 0
	C = d + 12
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == s {
		e = s
		goto b
	}
	b = D
k:
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if h == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if t == 19619644 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	if l < 1 {
		goto e
	}
	if 1073741824 <= uint32(l) {
		goto d
	}
	if l == 1073741823 {
		goto l
	}
	E = l
m:
	*(*int32)(unsafe.Add(a, uint32(t))) = E
d:
	V = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if V == l1 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	v = W
o:
	if v != 0 {
		b = v
		goto k
	}
	e = s
b:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y == 0 {
		k = e
		goto a
	}
	c = d + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = base.B2i32(p == 1)
	if p == 1 {
		goto p
	}
	N = p
q:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(N)
	if p == 1 {
		k = e
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if O&1 == 0 {
		goto f
	}
	j = O
r:
	if j&2 == 0 {
		goto s
	}
	Fn5157(m, c, 1905, c)
	a = m.M
t:
	k = e
a:
	m.G0 = g + 16
	return k
i:
	B = r
	goto j
n:
	H = b + 16
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	I = X + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	J = 1
	if I != 0 {
		e = J
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = n
v:
	if n == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w
w:
	o = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if o == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto c
	}
	Fn2323(m, o)
	a = m.M
c:
	Fn2578(m, b)
	a = m.M
	e = J
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = i
y:
	if i == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = u
z:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	Fn2578(m, b)
	a = m.M
	v = i
	goto o
l:
	E = 1073741824
	goto m
x:
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	goto y
u:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = n
	goto v
p:
	N = 0
	goto q
f:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto f
s:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aa = base.B2i32(f == j&255)
	if f == j&255 {
		goto B
	}
	P = f
C:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(P)
	if f == j&255 {
		goto t
	}
	if f&1 != 0 {
		j = f
		goto r
	}
	goto A
B:
	P = 0
	goto C
}
func Fn4410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, a7, b, W, E, a8, a9, ba, F, d, X, Y, Z, bb, bc, h int32
	var u, bd, aa, ab, be, bf, bg, bh, bi, bj, ac, ad, bk, G, ae, H int32
	var af, ag, bl, ah, ai, aj, bm, ak, al, bn, am, an, ao, bo, ap, I int32
	var bp, bq, br, aq, c, v, ar, j, bs, w, bt, bu, bv, bw, k, bx int32
	var as, by, x, bz, at, J, au, bA, bB, bC, K, bD, bE, L, l, av int32
	var bF, bG, f, bH, aw, ax, y, ay, az, aA, z, N, bI, bJ, aB, n int32
	var O, bK, aC, o, g, bL, P, aD, aE, p, aF, bM, bN, bO, aG, aH int32
	var aI, bP, i, aJ, aK, bQ, Q, aL, A, aM, aN, aO, B, aP, aQ, aR int32
	var bR, bS, aS, bT, bU, bV, bW, bX, aT, R, bY, bZ, b0, q, aU, r int32
	var aV, b1, aW, aX, s, aY, aZ, a0, S, a1, T, a2, b2, a3, U, b3 int32
	var b4, b5, e int32
	var b6, a4, t, a5, b7, C, b8, a6, V, b9 int64
	_, _, _, _, _ = be, br, bW, b0, b5
	D = 0
	a7 = m.G0
	b = a7 - 64
	m.G0 = b
	if l2 == D {
		c = D
		goto g
	}
	W = -1
	if l2 == 0 {
		goto z
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if E == 19614240 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if a8&536870912 != 0 {
		goto h
	}
	a9 = Fn2866(m, E, 19614240)
	a = m.M
	if a9 != 0 {
		goto h
	}
z:
	Fn4503(m, 16937485, 4611)
	a = m.M
	F = -1
A:
	if -1 < F {
		goto B
	}
	if l3 == 0 {
		e = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = -6
	e = W
a:
	m.G0 = b + 64
	return e
g:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v != 0 {
		goto C
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if F == 0 {
		c = D
		goto g
	}
	d = Fn4411(m, l2)
	a = m.M
	if d != 0 {
		goto D
	}
	X = -1
	if l3 == 0 {
		e = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = -6
	e = X
	goto a
h:
	ba = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	F = ba
	goto A
D:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	Z = b + 48
	bb = Fn5331(m)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc < 1 {
		goto l
	}
	h = d + 16
	u = 0
E:
	bd = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	aa = Fn2029(m, l2, bd)
	a = m.M
	if aa == 0 {
		goto F
	}
	ab = Fn2576(m, 1, 24)
	a = m.M
	if ab != 0 {
		goto G
	}
	be = Fn4493(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
m:
	ac = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	if ac != -5524 {
		goto H
	}
	Fn4479(m)
	a = m.M
I:
	Fn4471(m, 16838379, 0)
	a = m.M
n:
	if u != 0 {
		goto J
	}
	an = -1
K:
	if -1 < an {
		c = d
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bo = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bo != 0 {
		goto L
	}
	Fn4421(m, d)
	a = m.M
d:
	if l3 == 0 {
		goto M
	}
	if ao != 0 {
		goto N
	}
	aq = -1
O:
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = aq
M:
	e = -1
	goto a
o:
	an = am
	goto K
l:
	am = 0
	goto o
p:
	ai = 8
	aj = d + ai
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bm + ak
	al = u + ak
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if al < bn {
		h = h + ai
		u = al
		goto E
	}
	goto l
F:
	bj = Fn4469(m)
	a = m.M
	if bj == 0 {
		goto p
	}
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	bf = Fn5331(m)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	bh = Fn4384(m, bf, aa, Y, bg)
	a = m.M
	if -1 < bh {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn2578(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto m
P:
	bk = Fn4474(m, ad)
	a = m.M
	if bk == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4294967287
	goto n
H:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[120])))
	if ad != 0 {
		goto P
	}
	goto I
J:
	G = d + 12
	ae = u
Q:
	Fn4422(m, G)
	a = m.M
	H = -1
	af = 8
	ag = d + af
	bl = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bl + H
	ah = ae + H
	if ah != 0 {
		G = G + af
		ae = ah
		goto Q
	}
	am = H
	goto o
L:
	ap = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if ap == 0 {
		Fn4421(m, d)
		a = m.M
		goto d
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(ap+8)))
	I = Fn5304(m, b6)
	a = m.M
	bp = Fn5303(m)
	a = m.M
	if I == bp {
		Fn4421(m, d)
		a = m.M
		goto d
	}
	bq = Fn5303(m)
	a = m.M
	if I == bq {
		Fn4421(m, d)
		a = m.M
		goto d
	}
	br = Fn4660(m, I, 1762, d, 0)
	a = m.M
	goto d
N:
	aq = ao
	goto O
C:
	ar = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if l1 == ar {
		at = v
		goto R
	}
	j = Fn5298(m, l1, 5)
	a = m.M
	if j == 0 {
		goto q
	}
	bs = Fn5698(m)
	a = m.M
	w = j + 16
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bt | 2
	*(*int32)(unsafe.Add(a, uint32(j+108))) = bs
	bu = *(*int32)(unsafe.Add(a, _consts[121]))
	if bu != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = j
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bv | 8
q:
	bw = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k == bw {
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k+120)))
	if bx == 0 {
		goto T
	}
	Fn4341(m, k)
	a = m.M
T:
	as = k + 16
	by = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = by & -17
	x = 0
	*(*int32)(unsafe.Add(a, uint32(k+32))) = x
	*(*int32)(unsafe.Add(a, _consts[13])) = x
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	bz = *(*int32)(unsafe.Add(a, uint32(k+8)))
	Fn4654(m, bz, k, x)
	a = m.M
S:
	if j == 0 {
		goto U
	}
	Fn5299(m, j)
	a = m.M
U:
	at = j
R:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	au = base.B2i32(l1 != ar)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = a4
	bA = *(*int32)(unsafe.Add(a, uint32(l1+3704)))
	if bA == J {
		goto V
	}
	bB = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn4467(m, bB, 16879812)
	a = m.M
	L = -1
r:
	if 0 <= L {
		goto W
	}
	aB = -4
X:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = b + 48
	if O != 0 {
		goto Z
	}
	o = 0
aa:
	g = Fn4461(m, n)
	a = m.M
	if o == 0 {
		goto s
	}
	if g == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if bL != -4 {
		goto t
	}
	P = 0
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		i = P
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		i = P
		goto b
	}
	Fn2323(m, g)
	a = m.M
	i = P
b:
	if o == 0 {
		goto u
	}
	if i != 0 {
		goto u
	}
	aJ = 8
	aK = b + aJ
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aK
	b7 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = b7
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(n+aJ)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aL = l0 + 24
	A = *(*int32)(unsafe.Add(a, uint32(aL)))
	if A == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto i
	}
	Fn2323(m, A)
	a = m.M
i:
	aO = l0 + 28
	B = *(*int32)(unsafe.Add(a, uint32(aO)))
	if B == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto j
	}
	Fn2323(m, B)
	a = m.M
j:
	aR = l0 + 20
	bR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if bR == 0 {
		goto ab
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	Fn5284(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
ab:
	aS = l0 + 8
	bT = *(*int32)(unsafe.Add(a, uint32(aS)))
	bU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bT == bU {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
	Fn5277(m, Q)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(aS)))
	bW = Fn5332(m, bV)
	a = m.M
	Fn5312(m, Q)
	a = m.M
ac:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	if c == 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bX != 0 {
		goto ad
	}
	Fn4421(m, c)
	a = m.M
c:
	q = Fn4418(m, b, i)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if r == aU {
		goto ae
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if aV == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if b1 == 0 {
		goto v
	}
	Fn2578(m, aV)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if aW == 0 {
		goto af
	}
	Fn2578(m, aW)
	a = m.M
af:
	aX = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aX == 0 {
		goto ag
	}
	Fn2578(m, aX)
	a = m.M
ag:
	s = b + 20
	aY = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if aY == 0 {
		goto ah
	}
	Fn2578(m, aY)
	a = m.M
ah:
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(s))) = a6
	aZ = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aZ == 0 {
		goto ai
	}
	Fn2578(m, aZ)
	a = m.M
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if a0 == 0 {
		goto aj
	}
	Fn2578(m, a0)
	a = m.M
aj:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(s))) = V
	S = -1
	if q == 0 {
		e = S
		goto a
	}
	if l3 == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = q
	e = S
	goto a
al:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if b2 != 0 {
		goto am
	}
	Fn4421(m, c)
	a = m.M
e:
	e = 0
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	if c == 0 {
		e = J
		goto a
	}
	l = b + 48
	av = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bF != 0 {
		z = av
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = Fn5290(m, bG)
	a = m.M
	bH = Fn5291(m, f)
	a = m.M
	if -1 < bH {
		goto an
	}
	if f == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto k
	}
	Fn2323(m, f)
	a = m.M
k:
	if l == 0 {
		z = -1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967291
	N = -1
w:
	if N < 0 {
		goto Y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bJ = Fn4415(m, c, bI)
	a = m.M
	if 0 <= bJ {
		goto al
	}
	aB = -6
	goto X
V:
	bC = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if K == bC {
		goto ao
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if bD == l1 {
		goto ap
	}
	bE = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, bE, 16841921)
	a = m.M
	L = -1
	goto r
ao:
	Fn5245(m, 16864217, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(l1+3704))) = K
	L = 0
	goto r
f:
	N = z
	goto w
an:
	y = Fn2277(m, f)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto x
	}
	Fn2323(m, f)
	a = m.M
x:
	if y != 0 {
		goto aq
	}
	if l == 0 {
		z = -1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 4294967291
	N = -1
	goto w
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = y
	z = av
	goto f
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(O)))
	if bK == -1 {
		goto as
	}
	aC = O
at:
	o = aC
	goto aa
as:
	aC = 0
	goto at
t:
	p = Fn4399(m, b+20, g)
	a = m.M
	if p == 0 {
		goto au
	}
	aF = b + 8
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = Fn4473(m, n, bM)
	a = m.M
	if bN != 0 {
		goto av
	}
	a5 = 4294967294
aw:
	*(*int64)(unsafe.Add(a, uint32(aF))) = a5
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aF
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	bO = *(*int32)(unsafe.Add(a, uint32(n+8)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	Fn4479(m)
	a = m.M
au:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto y
	}
	Fn2323(m, g)
	a = m.M
y:
	aI = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if aI == 0 {
		i = p
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	if bP == 0 {
		i = p
		goto b
	}
	Fn4471(m, p, 0)
	a = m.M
	i = p
	goto b
s:
	if g != 0 {
		goto t
	}
	i = 0
	goto b
av:
	a5 = 4294967293
	goto aw
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aT == 0 {
		Fn4421(m, c)
		a = m.M
		goto c
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(aT+8)))
	R = Fn5304(m, b8)
	a = m.M
	bY = Fn5303(m)
	a = m.M
	if R == bY {
		Fn4421(m, c)
		a = m.M
		goto c
	}
	bZ = Fn5303(m)
	a = m.M
	if R == bZ {
		Fn4421(m, c)
		a = m.M
		goto c
	}
	b0 = Fn4660(m, R, 1762, c, 0)
	a = m.M
	goto c
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		e = S
		goto a
	}
	T = -1
	a2 = a1 + T
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		e = T
		goto a
	}
	Fn2323(m, q)
	a = m.M
	e = T
	goto a
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if a3 == 0 {
		Fn4421(m, c)
		a = m.M
		goto e
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(a3+8)))
	U = Fn5304(m, b9)
	a = m.M
	b3 = Fn5303(m)
	a = m.M
	if U == b3 {
		Fn4421(m, c)
		a = m.M
		goto e
	}
	b4 = Fn5303(m)
	a = m.M
	if U == b4 {
		Fn4421(m, c)
		a = m.M
		goto e
	}
	b5 = Fn4660(m, U, 1762, c, 0)
	a = m.M
	goto e
}
func Fn4436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, ab, ac, u, v, ad, w, k, x, d, ae, af, i, y int32
	var z, ag, c, ah, l, ai, aj, ak, al, am, A, an, B, ao, ap, C int32
	var aq, ar, g, as, e, at, au, D, E, av, F, G, aw, h, n, p int32
	var H, I, J, q, j, K, L, N, O, ax, ay, az, P, aA, r, s int32
	var Q, R, S, aB, T, aC, U, t, V, aD, W, aE, aF int32
	var X, Y, aG, Z, aa int64
	_, _, _, _, _, _ = ac, af, am, aq, ax, aF
	f = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o < 0 {
		W = -1
		goto c
	}
	b = Fn2575(m, 8)
	a = m.M
	if b != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = Fn1228(m, ab)
	a = m.M
	m.G0 = f
	return -1
h:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = Fn1228(m, aE)
	a = m.M
	Fn2578(m, b)
	a = m.M
	m.G0 = f
	return -1
c:
	m.G0 = f
	return W
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	u = 4
	v = Fn2580(m, o, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+u))) = v
	if v == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad < 1 {
		goto d
	}
	w = 0
	k = w
	x = w
i:
	d = Fn2576(m, 1, 24)
	a = m.M
	if d != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = Fn1228(m, ae)
	a = m.M
k:
	p = b + 4
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I < 1 {
		R = H
		goto l
	}
	J = 0
	q = H
	j = J
	K = I
	L = J
m:
	N = *(*int32)(unsafe.Add(a, uint32(q+j)))
	if N == 0 {
		r = q
		s = K
		goto n
	}
	O = 0
	ax = Fn4383(m, N, O)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+j)))
	Fn2578(m, az)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(P+j))) = O
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	r = P
	s = aA
n:
	Q = L + 1
	if Q < s {
		q = r
		j = j + 4
		K = s
		L = Q
		goto m
	}
	R = r
l:
	Fn2582(m, R)
	a = m.M
	Fn2578(m, b)
	a = m.M
	m.G0 = f
	return -1
d:
	U = 8
	t = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	X = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = X
	Y = -1
	*(*int64)(unsafe.Add(a, uint32(l3+U))) = Y
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < V {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = V + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l3+4))) = l1
	if t == 0 {
		aa = Y
		goto p
	}
	if t != 0 {
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, aD, 16931478)
	a = m.M
	Z = -1
r:
	aa = Z
p:
	*(*int32)(unsafe.Add(a, uint32(l3+20))) = 1775
	*(*int32)(unsafe.Add(a, uint32(l3+16))) = 1776
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = aa
	W = 0
	goto c
s:
	S = 4
	aB = *(*int32)(unsafe.Add(a, uint32(b+S)))
	*(*int32)(unsafe.Add(a, uint32(aB+k))) = d
	T = x + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if T < aC {
		k = k + S
		x = T
		goto i
	}
	goto d
j:
	i = *(*int32)(unsafe.Add(a, uint32(l1+16+k)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(y) <= uint32(f) {
		goto e
	}
	if uint32(f) < uint32(y+-16384) {
		goto e
	}
	z = 16900919
	ag = m.G0
	c = ag - 112
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(c) < uint32(ah) {
		goto t
	}
	l = l0 + 44
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if ai != 0 {
		B = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	ak = base.I32_div_s(aj-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[123]))
	am = Fn4459(m, l0, al, 16832682, c+16)
	a = m.M
	A = -1
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an + A
	B = A
u:
	m.G0 = c + 112
	if B != 0 {
		goto v
	}
e:
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, l0, aw, 16853582)
	a = m.M
y:
	h = -1
a:
	n = h
b:
	if -1 < n {
		goto s
	}
v:
	Fn2578(m, d)
	a = m.M
	goto k
t:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	ap = base.I32_div_s(ao-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	C = c + 32
	aq = Fn9512(m, C, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	g = 0
	as = Fn4382(m, l0, i, 1, d)
	a = m.M
	if as == g {
		h = g
		goto a
	}
	e = Fn4461(m, l0)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if at != 19605664 {
		goto f
	}
	au = Fn4372(m, l0, i, d)
	a = m.M
	if au != 0 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		h = g
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		h = g
		goto a
	}
	Fn2323(m, e)
	a = m.M
	n = 0
	goto b
w:
	ar = Fn4382(m, l0, i, 0, d)
	a = m.M
	n = ar
	goto b
f:
	av = Fn4385(m, l0, i, d)
	a = m.M
	if av != 0 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		h = g
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		h = g
		goto a
	}
	Fn2323(m, e)
	a = m.M
	n = 0
	goto b
z:
	Fn4460(m, l0)
	a = m.M
	goto f
A:
	Fn4451(m, l0, e)
	a = m.M
	goto y
q:
	aG = *(*int64)(unsafe.Add(a, uint32(t+3648)))
	Z = aG
	goto r
}
func Fn4623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, z, ao, o, A, p, q, ap, aq, B, ar, C, as, D, at int32
	var au, E, F, av, G, H, aw, ax, I, J, K, L, ay, az, aA, i int32
	var f, n, N, O, P, Q, j, d, R, aB, g, r, S, k, T, aC int32
	var U, s, l, V, h, aD, t, aE, W, X, Y, Z, aa, ab, u, v int32
	var ac, ad, ae, e, w, af, ag, c, ah, ai, x, y, aF, aj, ak, aG int32
	var al, am, aH, aI int32
	_, _, _ = ax, aG, aH
	an = m.G0
	b = an - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if l0 != 0 {
		goto k
	}
	z = l1 + 8
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if ao < 1 {
		goto d
	}
	o = l1 + 16
	A = 0
l:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	q = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	ap = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if aq&16 == 0 {
		goto e
	}
	B = Fn597(m, l2, p)
	a = m.M
	if B < 1 {
		I = B
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if q < ar {
		o = o + 4
		A = q
		goto l
	}
d:
	if l3 != 0 {
		goto m
	}
	G = 16855501
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	if l3 != 0 {
		goto o
	}
	H = 17038680
p:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	ax = Fn4454(m, aw, 16832049, b+32)
	a = m.M
a:
	m.G0 = b + 48
	return
e:
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aI, 16814689)
	a = m.M
	goto a
f:
	if I != 0 {
		goto a
	}
	if l2 != 0 {
		goto q
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if L == J {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if ay != 0 {
		j = J
		goto c
	}
r:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, K, aA, 16896653)
	a = m.M
	d = az
g:
	if d == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aB = m.G0
	g = aB - 16
	m.G0 = g
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 749 < r {
		c = 0
		goto b
	}
	S = Fn3380(m, R, g+12)
	a = m.M
	if S != 0 {
		goto s
	}
	c = 0
b:
	m.G0 = g + 16
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	if l3 != 0 {
		goto t
	}
	x = 17038680
u:
	if l3 != 0 {
		goto v
	}
	y = 16855501
w:
	aF = 0
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == aF {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	aG = Fn4454(m, aj, 16977258, b+16)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
k:
	C = 0
	as = Fn1938(m, l0, b+44, b+40, C, C)
	a = m.M
	if as == 0 {
		goto d
	}
y:
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	at = *(*int32)(unsafe.Add(a, uint32(D+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if au&16 == 0 {
		goto e
	}
	E = Fn597(m, l2, D)
	a = m.M
	if E <= 0 {
		I = E
		goto f
	}
	F = 0
	av = Fn1938(m, l0, b+44, b+40, F, F)
	a = m.M
	if av != 0 {
		goto y
	}
	goto d
m:
	G = l3
	goto n
o:
	H = 17021373
	goto p
c:
	d = j
	goto g
q:
	i = 0
	f = Fn1692(m, i)
	a = m.M
	if f == i {
		j = i
		goto c
	}
	n = Fn1709(m, f, l2)
	a = m.M
	if n != 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		j = i
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		j = i
		goto c
	}
	Fn2323(m, f)
	a = m.M
	d = 0
	goto g
z:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto i
	}
	Fn2323(m, n)
	a = m.M
i:
	j = f
	goto c
s:
	k = Fn2579(m, 160)
	a = m.M
	if k == 0 {
		goto A
	}
	T = 0
	if !(T < r) {
		Fn2582(m, k)
		a = m.M
		c = T
		goto b
	}
	U = 0
	s = U
	l = U
	V = r
	h = 2147483647
B:
	aD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = *(*int32)(unsafe.Add(a, uint32(aD+s)))
	aE = Fn3440(m, R, t)
	a = m.M
	if aE != 0 {
		e = l
		w = h
		goto j
	}
	W = Fn3380(m, t, g+8)
	a = m.M
	if W == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = 6
	aa = base.I32_div_s((Y+X)<<1+Z, Z)
	ab = h + -1
	if aa < ab {
		goto D
	}
	u = ab
E:
	v = Fn5864(m, S, X, W, Y, u, k)
	a = m.M
	if u < v {
		e = l
		w = h
		goto j
	}
	ac = base.B2i32(l == 0) | base.B2i32(v < h)
	if ac != 0 {
		goto F
	}
	ad = h
G:
	if ac != 0 {
		goto H
	}
	ae = l
I:
	e = ae
	w = ad
j:
	af = V + -1
	if af != 0 {
		s = s + 4
		l = e
		V = af
		h = w
		goto B
	}
	Fn2582(m, k)
	a = m.M
	if e != 0 {
		goto J
	}
	c = 0
	goto b
A:
	aC = Fn4493(m)
	a = m.M
	c = aC
	goto b
C:
	Fn2582(m, k)
	a = m.M
	c = 0
	goto b
D:
	u = aa
	goto E
F:
	ad = v
	goto G
H:
	ae = t
	goto I
J:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
	c = e
	goto b
t:
	x = 17021373
	goto u
v:
	y = l3
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	aH = Fn4454(m, aj, 17030273, b)
	a = m.M
	goto a
}
func Fn4682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aL, b, L, aM, aN, N, O, aO, v, w, P, p, Q, q, n, x int32
	var f, R, y, r, z, aP, A, S, B, C, T, aQ, D, g, E, F int32
	var U, V, W, aR, X, Y, aS, Z, aa, ab, aT, G, ac, ad, s, H int32
	var c, aU, I, aV, e, t, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, aW, u, ar, aX, as, at, aY, aZ, au, h, av, i, aw int32
	var j, ax, k, ay, J, az, aA, aB, aC, aD, aE, aF, aG, K, l, aH int32
	var aI, aJ, aK, o int32
	var d int64
	aL = m.G0
	b = aL - 80
	m.G0 = b
	if l0 != l1 {
		goto o
	}
	o = 1
b:
	m.G0 = b + 80
	return o
o:
	L = 16
	aM = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	aN = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	if aM != aN {
		o = 0
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < N {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + 1
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = O + 1
q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+69)) = d
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	v = 1
r:
	w = b + 12
	P = b + 8
	p = b + 76
	Q = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 0 <= Q {
		goto s
	}
	H = 1
f:
	if H != 0 {
		l = v
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aU != 0 {
		goto t
	}
	i = 1
c:
	if i == 2 {
		goto u
	}
	switch i {
	default:
	case 1:
		l = 0
		goto e
	}
	l = -1
e:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	if aI != 0 {
		goto g
	}
	Fn2323(m, l0)
	a = m.M
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aJ {
		o = l
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK
	if aK != 0 {
		o = l
		goto b
	}
	Fn2323(m, l1)
	a = m.M
	o = l
	goto b
s:
	q = b + 44
	n = Q
v:
	x = n & 255 << 2
	f = *(*int32)(unsafe.Add(a, uint32(w+x)))
	R = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if R != 19658056 {
		goto w
	}
	y = q + x
	r = *(*int32)(unsafe.Add(a, uint32(y)))
	z = r + 1
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP <= z {
		goto d
	}
	A = f + 16
	S = *(*int32)(unsafe.Add(a, uint32(A+r<<2)))
	if S != 0 {
		goto x
	}
	B = n + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(B)
	C = 2
	*(*int32)(unsafe.Add(a, uint32(y))) = r + C
	T = base.I32_extend8_s(B) << (uint(C) % 32)
	*(*int32)(unsafe.Add(a, uint32(q+T))) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(A+z<<(uint(C)%32))))
	*(*int32)(unsafe.Add(a, uint32(w+T))) = aQ
	s = B
h:
	if 0 <= base.I32_extend8_s(s) {
		n = s
		goto v
	}
	H = 1
	goto f
d:
	ad = n + -1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ad)
	s = ad
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(D))) = F
	G = n + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(G)
	ac = base.I32_extend8_s(G) << 2
	*(*int32)(unsafe.Add(a, uint32(q+ac))) = 0
	*(*int32)(unsafe.Add(a, uint32(w+ac))) = U
	s = G
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 2
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aT
	H = 0
	goto f
w:
	D = q + x
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	if R != 19657844 {
		goto z
	}
	if 31 < g {
		goto d
	}
	E = f + g<<2 + 8
	F = g + 1
A:
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if U != 0 {
		goto y
	}
	V = F + 1
	if V == 33 {
		goto d
	}
	E = E + 4
	F = V
	goto A
x:
	*(*int32)(unsafe.Add(a, uint32(P))) = S
	Z = A + z<<2
	aa = r
	ab = y
	goto i
z:
	W = g + 1
	aR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aR <= W {
		goto d
	}
	X = f + 16
	Y = 2
	aS = *(*int32)(unsafe.Add(a, uint32(X+g<<(uint(Y)%32))))
	*(*int32)(unsafe.Add(a, uint32(P))) = aS
	Z = X + W<<(uint(Y)%32)
	aa = g
	ab = D
	goto i
u:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
B:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
C:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ay + 1
D:
	J = Fn2344(m, j, k, 2)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto k
	}
	Fn2323(m, j)
	a = m.M
k:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto l
	}
	Fn2323(m, k)
	a = m.M
l:
	if J != 0 {
		goto E
	}
	aF = 0
F:
	aG = -1
	if aG < J {
		goto G
	}
	K = aG
H:
	if 0 < J {
		v = K
		goto r
	}
	l = K
	goto e
t:
	I = Fn2347(m, c)
	a = m.M
	if I == -1 {
		i = 0
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	e = aV
	t = 0
I:
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ae != 19658056 {
		goto J
	}
	af = 1
	ag = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ah = af << (uint(int32(uint32(I)>>(uint(t)%32))) % 32)
	if ag&ah == 0 {
		h = af
		goto a
	}
	ai = e + base.I32_popcnt(ag&int32(int64(ah)+int64(int32(-1))))<<3
	aj = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	if ak == 0 {
		av = aj
		goto m
	}
	al = 0
	am = Fn2344(m, c, ak, 2)
	a = m.M
	if am < al {
		h = al
		goto a
	}
	an = 1
	if am == an {
		au = aj
		goto n
	}
	h = an
a:
	i = h
	goto c
m:
	e = av
	t = t + 5
	goto I
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	h = 2
	goto a
J:
	if ae != 19657844 {
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(I)>>(uint(t)%32))&31<<2+8)))
	if ao != 0 {
		av = ao
		goto m
	}
	i = 1
	goto c
K:
	ap = 1
	aq = e + 8
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if aW < ap {
		h = ap
		goto a
	}
	u = e + 20
	ar = 0
L:
	aX = *(*int32)(unsafe.Add(a, uint32(u+-4)))
	as = Fn2344(m, c, aX, 2)
	a = m.M
	if 0 <= as {
		goto M
	}
	i = 0
	goto c
N:
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	au = aZ
	goto n
M:
	if as == 1 {
		goto N
	}
	at = ar + 2
	aY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if at < aY {
		u = u + 8
		ar = at
		goto L
	}
	h = 1
	goto a
E:
	aF = v
	goto F
G:
	K = aF
	goto H
}
func Fn5316(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, t, f, T, u, p, q, v, U, d, w, x, V, y, z, A int32
	var l, W, B, C, j, h, X, D, E, b, n, g, Y, F, r, s int32
	var G, Z, e, H, I, aa, J, K, L, o, ab, N, O, k, i, ac int32
	var P, Q, R, S int32
	_, _, _, _, _, _ = U, W, X, Z, ab, ac
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto h
	}
	c = l0
i:
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Fn5277(m, c)
	a = m.M
	f = c + 816
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if T == f {
		goto b
	}
	u = c + 8
	p = *(*int32)(unsafe.Add(a, uint32(u)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[124]))))
	if q != 0 {
		goto j
	}
	v = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[124]))) = uint8(v)
	if q != 0 {
		U = Fn5057(m, p+5680, -1, 1)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == f {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(V+4))) = x
	y = c + 820
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125]))) = z
	*(*int32)(unsafe.Add(a, uint32(z))) = d + 5672
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = f
l:
	A = d + 5680
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[124]))))
	W = base.B2i32(l == 1)
	if l == 1 {
		goto m
	}
	B = l
n:
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[124]))) = uint8(B)
	if l == 1 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[124]))))
	if C&1 == 0 {
		goto d
	}
	j = C
o:
	if j&2 == 0 {
		goto p
	}
	Fn5157(m, A, 1905, A)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if c != E+114856 {
		goto q
	}
	base.MemoryCopy(m, c, int32(17459824), int32(840))
	*(*int32)(unsafe.Add(a, uint32(E+3700))) = c
r:
	if t != 0 {
		c = t
		goto i
	}
a:
	return
h:
	b = l0
e:
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn5277(m, b)
	a = m.M
	g = b + 816
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if Y == g {
		goto c
	}
	F = b + 8
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[124]))))
	if s != 0 {
		goto s
	}
	G = 1
t:
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[124]))) = uint8(G)
	if s != 0 {
		Z = Fn5057(m, r+5680, -1, 1)
		a = m.M
	}
	e = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H == g {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = I
	J = b + 820
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125]))) = K
	*(*int32)(unsafe.Add(a, uint32(K))) = e + 5672
	*(*int32)(unsafe.Add(a, uint32(J))) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = g
u:
	L = e + 5680
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))))
	ab = base.B2i32(o == 1)
	if o == 1 {
		goto v
	}
	N = o
w:
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))) = uint8(N)
	if o == 1 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))))
	if O&1 == 0 {
		goto f
	}
	k = O
x:
	if k&2 == 0 {
		goto y
	}
	Fn5157(m, L, 1905, L)
	a = m.M
c:
	Q = b + 780
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + -1
	if R != 1 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if b == S+114856 {
		goto z
	}
	Fn2578(m, b)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
	goto a
j:
	v = q
	goto k
m:
	B = 0
	goto n
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto d
p:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[124]))))
	X = base.B2i32(h == j&255)
	if h == j&255 {
		goto B
	}
	D = h
C:
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[124]))) = uint8(D)
	if h == j&255 {
		goto b
	}
	if h&1 != 0 {
		j = h
		goto o
	}
	goto A
B:
	D = 0
	goto C
q:
	Fn2578(m, c)
	a = m.M
	goto r
s:
	G = s
	goto t
v:
	N = 0
	goto w
f:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	goto f
y:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))))
	ac = base.B2i32(i == k&255)
	if i == k&255 {
		goto E
	}
	P = i
F:
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))) = uint8(P)
	if i == k&255 {
		goto c
	}
	if i&1 != 0 {
		k = i
		goto x
	}
	goto D
E:
	P = 0
	goto F
g:
	if n != 0 {
		b = n
		goto e
	}
	goto a
z:
	base.MemoryCopy(m, b, int32(17459824), int32(840))
	*(*int32)(unsafe.Add(a, uint32(S+3700))) = b
	goto g
}
func Fn5531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, aa, d, b, B, ab, ac, C, j, D, ad, q, ae, E, r, F int32
	var af, ag, ah, ai, aj, t, G, k, u, ak, al, am, an, e, H, I int32
	var J, ao, ap, aq, ar, K, v, L, as, N, at, O, au, w, av, aw int32
	var P, Q, R, ax, ay, x, f, h, y, S, az, aA, aB, l, T, U int32
	var V, aC, n, aD, aE, aF, aG, aH, z, g, i, A, W, aI, aJ, aK int32
	var o, X, Y, Z, aL, p, aM, aN, aO, c int32
	var aP, aQ, aR, aS, aT, aU int64
	s = 0
	aa = m.G0
	d = aa - 48
	m.G0 = d
	aP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aQ
	b = Fn5526(m, l0, l1, l2, l3, d+32)
	a = m.M
	if b == s {
		c = s
		goto a
	}
	B = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ac = Fn1701(m, ab, b)
	a = m.M
	if ac < B {
		e = B
		goto b
	}
	C = l0 + 4
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	if j == 0 {
		goto e
	}
	D = 64
	ad = *(*int32)(unsafe.Add(a, uint32(j+D)))
	*(*int32)(unsafe.Add(a, uint32(b+D))) = ad
	q = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if q == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if ae == 1 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = q
e:
	*(*int32)(unsafe.Add(a, uint32(C))) = b
	r = 1
	F = *(*int32)(unsafe.Add(a, uint32(b+40)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	if ag&r == 0 {
		goto k
	}
	if F == 3 {
		e = r
		goto b
	}
k:
	if F != 2 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ah
l:
	if j == 0 {
		e = r
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aj = Fn1701(m, ai, b)
	a = m.M
	if -1 < aj {
		e = r
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = t
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	k = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if k == t {
		e = t
		goto b
	}
	u = 0
	ak = Fn1707(m, G, k+-1, k, u)
	a = m.M
	if k == 1 {
		e = u
		goto b
	}
	if ak < 0 {
		e = u
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	an = *(*int32)(unsafe.Add(a, uint32(am+k<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = an
	e = 0
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	if e == 0 {
		c = s
		goto a
	}
	J = 1
	if 6 < uint32(l2) {
		c = J
		goto a
	}
	if int32(1)<<(uint(l2)%32)&88 == 0 {
		c = J
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l4)))
	K = 16942755
	v = 0
	L = *(*int32)(unsafe.Add(a, _consts[126]))
	if L&64 == v {
		w = v
		goto g
	}
	as = Fn9540(m, K)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[127]))
	if as != N {
		w = v
		goto g
	}
	if L&32 == 0 {
		goto m
	}
	O = 19697588
n:
	au = Fn9530(m, O, K, N)
	a = m.M
	w = base.B2i32(au == 0)
g:
	if w == 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, av, 16942714)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = 1
	Fn4518(m, aw, ar, ap+P, aq, ao+P)
	a = m.M
p:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = x
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if h == x {
		c = x
		goto a
	}
	y = 0
	S = h + -1
	az = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if aA&2 != 0 {
		goto q
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	n = -1
c:
	if h == 1 {
		c = y
		goto a
	}
	if n < 0 {
		c = y
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+h<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aF
r:
	c = 0
a:
	m.G0 = d + 48
	return c
s:
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	aT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aU
	aH = Fn5532(m, l0, 19697568, 16, aG, d)
	a = m.M
	if aH != 0 {
		c = 1
		goto a
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = z
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	i = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if i == z {
		c = z
		goto a
	}
	A = 0
	W = i + -1
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+87))))
	if aJ&2 != 0 {
		goto t
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	p = -1
d:
	if i == 1 {
		c = A
		goto a
	}
	if p < 0 {
		c = A
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+i<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aO
	goto r
o:
	Q = 4
	R = l0 + Q
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	aR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aS
	ay = Fn5532(m, l0, 19697568, Q, ax, d+16)
	a = m.M
	if ay != 0 {
		goto s
	}
	goto p
m:
	at = *(*int32)(unsafe.Add(a, _consts[128]))
	O = at
	goto n
q:
	if f != y {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f+8)))
	l = Fn1703(m, f, 0, aB)
	a = m.M
	if l != 0 {
		goto v
	}
	n = -1
	goto c
h:
	n = T
	goto c
u:
	aC = Fn1708(m, f, S, h, 0)
	a = m.M
	n = aC
	goto c
v:
	T = Fn1708(m, f, S, h, l)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto h
	}
	Fn2323(m, l)
	a = m.M
	n = T
	goto c
t:
	if g != A {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	o = Fn1703(m, g, 0, aK)
	a = m.M
	if o != 0 {
		goto x
	}
	p = -1
	goto d
i:
	p = X
	goto d
w:
	aL = Fn1708(m, g, W, i, 0)
	a = m.M
	p = aL
	goto d
x:
	X = Fn1708(m, g, W, i, o)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto i
	}
	Fn2323(m, o)
	a = m.M
	p = X
	goto d
}
func Fn5537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aK, b, o, aL, c, B, aM, u, C, i, D, E, F, G, H, aN int32
	var aO, aP, aQ, I, J, aR, aS, K, L, aT, p, q, aU, d, N, aV int32
	var v, O, j, P, Q, R, S, T, aW, aX, aY, aZ, U, V, a0, a1 int32
	var W, X, a2, r, s, a3, e, Y, a4, w, Z, k, aa, ab, ac, ad int32
	var ae, a5, a6, a7, a8, af, ag, a9, ba, ah, ai, bb, t, g, aj, ak int32
	var al, am, l, an, ao, x, ap, bc, aq, bd, ar, be, y, bf, bg, bh int32
	var as, at, au, bi, bj, bk, av, bl, bm, aw, h, ax, ay, az, aA, n int32
	var aB, aC, z, aD, bn, aE, bo, aF, bp, A, bq, br, bs, aG, aH, aI int32
	var bt, bu, bv, aJ, bw, bx, f int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH int64
	aK = m.G0
	b = aK - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		goto e
	}
	aL = m.G0
	c = aL - 32
	m.G0 = c
	B = 1
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if aM < B {
		p = B
		goto b
	}
	u = o + 8
	C = 0
k:
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	D = *(*int32)(unsafe.Add(a, uint32(i+12)))
	E = *(*int32)(unsafe.Add(a, uint32(i+20)))
	F = *(*int32)(unsafe.Add(a, uint32(i+16)))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(i+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	aN = Fn3447(m, G, 16942755)
	a = m.M
	if aN == 0 {
		goto l
	}
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aP, 16942714)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = 1
	Fn4521(m, aQ, D, F+I, E, H+I)
	a = m.M
	p = aO
b:
	m.G0 = c + 32
	if p != 0 {
		goto e
	}
	f = 0
a:
	m.G0 = b + 48
	return f
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if q == 0 {
		goto f
	}
	aU = m.G0
	d = aU - 32
	m.G0 = d
	N = 1
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if aV < N {
		r = N
		goto c
	}
	v = q + 8
	O = 0
m:
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	P = *(*int32)(unsafe.Add(a, uint32(j+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(j+20)))
	R = *(*int32)(unsafe.Add(a, uint32(j+16)))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = P
	aW = Fn3447(m, S, 16942755)
	a = m.M
	if aW == 0 {
		goto n
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aY, 16942714)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = 1
	Fn4521(m, aZ, P, R+U, Q, T+U)
	a = m.M
	r = aX
c:
	m.G0 = d + 32
	if r != 0 {
		goto f
	}
	f = 0
	goto a
o:
	p = 0
	goto b
l:
	J = 4
	aR = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	by = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bz
	aS = Fn5532(m, l0, G, J, aR, c)
	a = m.M
	if aS == 0 {
		goto o
	}
	K = 1
	L = C + K
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if aT <= L {
		p = K
		goto b
	}
	u = u + 4
	C = L
	goto k
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if s == 0 {
		goto g
	}
	a3 = m.G0
	e = a3 - 32
	m.G0 = e
	Y = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a4 < Y {
		t = Y
		goto d
	}
	w = s + 8
	Z = 0
p:
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(k+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	a5 = Fn3447(m, ad, 16942755)
	a = m.M
	if a5 == 0 {
		goto q
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a7, 16942714)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = 1
	Fn4521(m, a8, aa, ac+af, ab, ae+af)
	a = m.M
	t = a6
d:
	m.G0 = e + 32
	if t != 0 {
		goto g
	}
	f = 0
	goto a
r:
	r = 0
	goto c
n:
	V = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	bA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bB
	a1 = Fn5532(m, l0, S, V, a0, d)
	a = m.M
	if a1 == 0 {
		goto r
	}
	W = 1
	X = O + W
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a2 <= X {
		r = W
		goto c
	}
	v = v + 4
	O = X
	goto m
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(g+20)))
	al = 16
	am = *(*int32)(unsafe.Add(a, uint32(g+al)))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	ao = 16942755
	x = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l+al)))
	if ap&64 == x {
		y = x
		goto i
	}
	bc = Fn9540(m, ao)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bc != aq {
		y = x
		goto i
	}
	if ap&32 == 0 {
		goto s
	}
	ar = l + 20
t:
	be = Fn9530(m, ar, ao, aq)
	a = m.M
	y = base.B2i32(be == 0)
i:
	if y == 0 {
		goto u
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bg, 16942714)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = 1
	Fn4518(m, bh, aj, am+as, ak, an+as)
	a = m.M
	f = bf
	goto a
v:
	t = 0
	goto d
q:
	ag = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	bC = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bD
	ba = Fn5532(m, l0, ad, ag, a9, e)
	a = m.M
	if ba == 0 {
		goto v
	}
	ah = 1
	ai = Z + ah
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	if bb <= ai {
		t = ah
		goto d
	}
	w = w + 4
	Z = ai
	goto p
h:
	aw = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if h == 0 {
		f = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(h+20)))
	az = 16
	aA = *(*int32)(unsafe.Add(a, uint32(h+az)))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	aC = 16942755
	z = 0
	aD = *(*int32)(unsafe.Add(a, uint32(n+az)))
	if aD&64 == z {
		A = z
		goto j
	}
	bn = Fn9540(m, aC)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bn != aE {
		A = z
		goto j
	}
	if aD&32 == 0 {
		goto w
	}
	aF = n + 20
x:
	bp = Fn9530(m, aF, aC, aE)
	a = m.M
	A = base.B2i32(bp == 0)
j:
	if A == 0 {
		goto y
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, br, 16942714)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = 1
	Fn4518(m, bs, ax, aA+aG, ay, aB+aG)
	a = m.M
	f = bq
	goto a
u:
	at = 4
	au = l0 + at
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bF
	bj = Fn5532(m, l0, l, at, bi, b+16)
	a = m.M
	if bj != 0 {
		goto z
	}
	f = 0
	goto a
s:
	bd = *(*int32)(unsafe.Add(a, uint32(l+28)))
	ar = bd
	goto t
z:
	bk = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bk + 60
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	bm = bl | 1
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(bm)
	goto h
y:
	aH = 4
	aI = l0 + aH
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bH
	bu = Fn5532(m, l0, n, aH, bt, b)
	a = m.M
	if bu != 0 {
		goto A
	}
	f = 0
	goto a
w:
	bo = *(*int32)(unsafe.Add(a, uint32(n+28)))
	aF = bo
	goto x
A:
	bv = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bv + 60
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	bx = bw | 2
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(bx)
	f = aw
	goto a
}
func Fn5750(m *base.Module, l0 int32) {
	a := m.M
	var x, b, y, z, h, k, A, B, C, D, e, E, l, F, G, n int32
	var H, i, d, I, j, f, J, K, o, L, p, N, O, P, Q, R int32
	var c, q, r, s, t, u, S, T, U int32
	var V, W, X, Y, Z, aa, v, g, w int64
	_, _, _, _, _, _ = y, z, D, E, F, I
	x = m.G0
	b = x - 16
	m.G0 = b
	y = 19670872
	z = 968
	h = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if h != 0 {
		goto e
	}
	k = 1
f:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(k)
	if h == 0 {
		goto g
	}
	Fn5082(m, 19666136)
	a = m.M
g:
	switch int32(0) {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = 0
	v = 0
	*(*int64)(unsafe.Add(a, _consts[130])) = v
	*(*int64)(unsafe.Add(a, _consts[131])) = v
a:
	D = 968
	e = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	E = base.B2i32(e == 1)
	if e == 1 {
		goto k
	}
	l = e
l:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(l)
	if e == 1 {
		goto m
	}
	Fn5083(m, 19666136)
	a = m.M
m:
	F = 19670948
	G = *(*int32)(unsafe.Add(a, _consts[132]))
	if G == 0 {
		goto n
	}
	i = 0
d:
	if i == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16792569
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 16
	return
e:
	k = h
	goto f
j:
	C = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[129])) = C
	Z = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, _consts[130])) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, _consts[131])) = aa
	goto a
i:
	B = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[129])) = B
	X = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, _consts[130])) = X
	Y = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, _consts[131])) = Y
	goto a
h:
	A = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[129])) = A
	V = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[130])) = V
	W = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, _consts[131])) = W
	goto a
k:
	l = 0
	goto l
o:
	d = 0
	g = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	I = 5756
	j = 2019
	f = b + 8
	J = Fn4726(m, 2017, 2018, j, d, f)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[134])) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	K = Fn4726(m, 2020, 2021, j, d, f)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[135])) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	o = 1778
	L = Fn4726(m, 1777, o, d, j, f)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[136])) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	p = Fn4726(m, 2022, o, d, 2023, f)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[137])) = p
	N = *(*int32)(unsafe.Add(a, _consts[134]))
	if N == d {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[135]))
	if O == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[136]))
	if P == 0 {
		goto c
	}
	if p != 0 {
		goto p
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16792569
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
n:
	n = 0
	H = Fn9337(m, 19670952, n)
	a = m.M
	if H != n {
		i = -1
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = 1
	i = 0
	goto d
p:
	Q = *(*int32)(unsafe.Add(a, _consts[131]))
	R = *(*int32)(unsafe.Add(a, _consts[138]))
	c = m.T0[R].(func(*base.Module, int32, int32) int32)(m, Q, 16)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[139])) = c
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16929571
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16792569
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto b
	}
	q = c + 12
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = 17479300
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 65537
	s = base.I32_rotl(r, int32(28))
	t = -2
	if uint32(s) < uint32(t) {
		goto q
	}
	u = t
r:
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	S = *(*int32)(unsafe.Add(a, _consts[139]))
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	*(*int32)(unsafe.Add(a, uint32(S))) = (u^T^3430008)*1000003 ^ U + 97531
	goto b
q:
	u = s
	goto r
}
func Fn5758(m *base.Module, l0 int32) int32 {
	a := m.M
	var aj, b, D, ak, al, am, u, E, an, F, ao, k, ap, G, aq, H int32
	var I, i, f, ar, J, as, at, K, au, av, aw, ax, v, L, ay, az int32
	var aA, aB, l, aC, N, c, aD, w, O, aE, aF, aG, aH, n, aI, P int32
	var aJ, Q, aK, x, R, aL, aM, aN, aO, o, aP, S, T, d, aQ, y int32
	var U, aR, aS, aT, aU, p, aV, V, aW, aX, z, W, aY, aZ, a0, a1 int32
	var q, a2, X, e, a3, A, Y, a4, a5, a6, a7, r, a8, Z, aa, a9 int32
	var ba, B, ab, bb, s, C, bc, t, bd, ac, ad, ae, j, g, be, af int32
	var h int32
	var bf, bg, bh, bi, bj, bk, ag, bl, bm, bn, bo, bp, bq, br, bs, bt int64
	var bu, bv, bw, ah, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int64
	var ai, bJ, bK, bL, bM, bN, bO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = al, am, an, ao, ap, ar, av, ax, aB, aC, aD, aH, aI, aK, aO, aP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aQ, aU, aV, aX, a1, a2, a3, a7, a8, ba, bb, bc, bd, be
	aj = m.G0
	b = aj - 32
	m.G0 = b
	D = -65536
	if uint32(D) < uint32(l0+D) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 65535
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	al = Fn4454(m, ak, 16943683, b)
	a = m.M
	h = -1
a:
	m.G0 = b + 32
	return h
k:
	am = 5744
	u = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if u != 0 {
		goto l
	}
	E = 1
m:
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(E)
	if u == 0 {
		goto n
	}
	an = Fn5057(m, 19670912, -1, 0)
	a = m.M
n:
	F = 0
	ao = 5744
	k = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	ap = base.B2i32(k == 1)
	if k == 1 {
		goto o
	}
	G = k
p:
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(G)
	aq = *(*int32)(unsafe.Add(a, _consts[142]))
	if k == 1 {
		goto h
	}
	H = 19670912
	I = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if I&1 == 0 {
		goto i
	}
	i = I
q:
	if i&2 == 0 {
		goto r
	}
	Fn5157(m, H, 1905, H)
	a = m.M
h:
	if aq != 0 {
		h = F
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = l0
	as = *(*int32)(unsafe.Add(a, _consts[131]))
	at = *(*int32)(unsafe.Add(a, _consts[138]))
	K = m.T0[at].(func(*base.Module, int32, int32) int32)(m, as, l0<<3+8)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[144])) = K
	if K != 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	av = Fn1228(m, au)
	a = m.M
	h = -1
	goto a
l:
	E = u
	goto m
o:
	G = F
	goto p
i:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto i
r:
	f = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	ar = base.B2i32(f == i&255)
	if f == i&255 {
		goto u
	}
	J = f
v:
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(J)
	if f == i&255 {
		goto h
	}
	if f&1 != 0 {
		i = f
		goto q
	}
	goto t
u:
	J = 0
	goto v
s:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2024
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2025
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2026
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2027
	aw = 19670872
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	ax = 968
	v = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if v != 0 {
		goto w
	}
	L = 1
x:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(L)
	if v == 0 {
		goto y
	}
	Fn5082(m, 19666136)
	a = m.M
y:
	switch int32(0) {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = 0
	ag = 0
	*(*int64)(unsafe.Add(a, _consts[130])) = ag
	*(*int64)(unsafe.Add(a, _consts[131])) = ag
b:
	aB = 968
	l = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	aC = base.B2i32(l == 1)
	if l == 1 {
		goto C
	}
	N = l
D:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(N)
	if l == 1 {
		goto E
	}
	Fn5083(m, 19666136)
	a = m.M
E:
	c = b + 12
	aD = 968
	w = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if w != 0 {
		goto F
	}
	O = 1
G:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(O)
	if w == 0 {
		goto H
	}
	Fn5082(m, 19666136)
	a = m.M
H:
	switch int32(0) {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
c:
	aH = 968
	n = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	aI = base.B2i32(n == 1)
	if n == 1 {
		goto L
	}
	P = n
M:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(P)
	if n == 1 {
		goto N
	}
	Fn5083(m, 19666136)
	a = m.M
N:
	aJ = 19670852
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	Q = 1
	aK = 968
	x = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if x != 0 {
		goto O
	}
	R = Q
P:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(R)
	if x == 0 {
		goto Q
	}
	Fn5082(m, 19666136)
	a = m.M
Q:
	switch Q {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 0
	ah = 0
	*(*int64)(unsafe.Add(a, _consts[146])) = ah
	*(*int64)(unsafe.Add(a, _consts[147])) = ah
d:
	aO = 968
	o = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	aP = base.B2i32(o == 1)
	if o == 1 {
		goto U
	}
	S = o
V:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(S)
	if o == 1 {
		goto W
	}
	Fn5083(m, 19666136)
	a = m.M
W:
	T = 1
	d = b + 12
	aQ = 968
	y = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if y != 0 {
		goto X
	}
	U = T
Y:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(U)
	if y == 0 {
		goto Z
	}
	Fn5082(m, 19666136)
	a = m.M
Z:
	switch T {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	default:
	}
e:
	aU = 968
	p = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	aV = base.B2i32(p == 1)
	if p == 1 {
		goto ad
	}
	V = p
ae:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(V)
	if p == 1 {
		goto af
	}
	Fn5083(m, 19666136)
	a = m.M
af:
	aW = 19670892
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	aX = 968
	z = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if z != 0 {
		goto ag
	}
	W = 1
ah:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(W)
	if z == 0 {
		goto ai
	}
	Fn5082(m, 19666136)
	a = m.M
ai:
	switch int32(2) {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = 0
	ai = 0
	*(*int64)(unsafe.Add(a, _consts[149])) = ai
	*(*int64)(unsafe.Add(a, _consts[150])) = ai
f:
	a1 = 968
	q = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	a2 = base.B2i32(q == 1)
	if q == 1 {
		goto am
	}
	X = q
an:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(X)
	if q == 1 {
		goto ao
	}
	Fn5083(m, 19666136)
	a = m.M
ao:
	e = b + 12
	a3 = 968
	A = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if A != 0 {
		goto ap
	}
	Y = 1
aq:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(Y)
	if A == 0 {
		goto ar
	}
	Fn5082(m, 19666136)
	a = m.M
ar:
	switch int32(2) {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	default:
	}
g:
	a7 = 968
	r = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	a8 = base.B2i32(r == 1)
	if r == 1 {
		goto av
	}
	Z = r
aw:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(Z)
	if r == 1 {
		goto ax
	}
	Fn5083(m, 19666136)
	a = m.M
ax:
	aa = 0
	a9 = Fn2411(m, 2028, aa)
	a = m.M
	if aa <= a9 {
		goto ay
	}
	h = -1
	goto a
w:
	L = v
	goto x
B:
	aA = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[129])) = aA
	bj = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, _consts[130])) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, _consts[131])) = bk
	goto b
A:
	az = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[129])) = az
	bh = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, _consts[130])) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, _consts[131])) = bi
	goto b
z:
	ay = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[129])) = ay
	bf = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[130])) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, _consts[131])) = bg
	goto b
C:
	N = 0
	goto D
F:
	O = w
	goto G
K:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, _consts[70])) = aG
	bp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[72])) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[74])) = bq
	goto c
J:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, _consts[62])) = aF
	bn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[64])) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[66])) = bo
	goto c
I:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, _consts[54])) = aE
	bl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, _consts[56])) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, _consts[58])) = bm
	goto c
L:
	P = 0
	goto M
O:
	R = x
	goto P
T:
	aN = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[145])) = aN
	bv = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, _consts[146])) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, _consts[147])) = bw
	goto d
S:
	aM = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[145])) = aM
	bt = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, _consts[146])) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, _consts[147])) = bu
	goto d
R:
	aL = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[145])) = aL
	br = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[146])) = br
	bs = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, _consts[147])) = bs
	goto d
U:
	S = 0
	goto V
X:
	U = y
	goto Y
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, _consts[70])) = aT
	bB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[72])) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[74])) = bC
	goto e
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, _consts[62])) = aS
	bz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[64])) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[66])) = bA
	goto e
aa:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, _consts[54])) = aR
	bx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[56])) = bx
	by = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[58])) = by
	goto e
ad:
	V = 0
	goto ae
ag:
	W = z
	goto ah
al:
	a0 = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[148])) = a0
	bH = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, _consts[149])) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, _consts[150])) = bI
	goto f
ak:
	aZ = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[148])) = aZ
	bF = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, _consts[149])) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, _consts[150])) = bG
	goto f
aj:
	aY = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[148])) = aY
	bD = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[149])) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, _consts[150])) = bE
	goto f
am:
	X = 0
	goto an
ap:
	Y = A
	goto aq
au:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, _consts[70])) = a6
	bN = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[72])) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[74])) = bO
	goto g
at:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, _consts[62])) = a5
	bL = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[64])) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[66])) = bM
	goto g
as:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, _consts[54])) = a4
	bJ = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[56])) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[58])) = bK
	goto g
av:
	Z = 0
	goto aw
ay:
	ba = 5744
	B = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if B != 0 {
		goto az
	}
	ab = 1
aA:
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(ab)
	if B == 0 {
		goto aB
	}
	bb = Fn5057(m, 19670912, -1, 0)
	a = m.M
aB:
	s = 1
	*(*int32)(unsafe.Add(a, _consts[142])) = s
	C = 0
	bc = 5744
	t = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	bd = base.B2i32(t == s)
	if t == s {
		goto aC
	}
	ac = t
aD:
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(ac)
	if t == s {
		h = C
		goto a
	}
	ad = 19670912
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	if ae&1 == 0 {
		goto j
	}
	j = ae
aE:
	if j&2 == 0 {
		goto aF
	}
	Fn5157(m, ad, 1905, ad)
	a = m.M
aG:
	h = C
	goto a
az:
	ab = B
	goto aA
aC:
	ac = C
	goto aD
j:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	goto j
aF:
	g = int32(*(*uint8)(unsafe.Add(a, _consts[141])))
	be = base.B2i32(g == j&255)
	if g == j&255 {
		goto aI
	}
	af = g
aJ:
	*(*uint8)(unsafe.Add(a, _consts[141])) = uint8(af)
	if g == j&255 {
		goto aG
	}
	if g&1 != 0 {
		j = g
		goto aE
	}
	goto aH
aI:
	af = 0
	goto aJ
}
func Fn5804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, d, aa, v, h, i, j, w, x, y, z, A, B, b, ab, e int32
	var C, k, ac, D, l, E, F, G, H, I, J, K, f, L, ad, ae int32
	var N, af, c, O, n, o, ag, P, p, q, r, ah, Q, R, S, g int32
	var s, ai, T, U, aj, t, V, W, X, Y, ak, Z, al int32
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = l0 + 20
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa != 0 {
		goto c
	}
	if u == 1 {
		return l0
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = int32(uint32(l1) >> 5)
	i = u + h
	j = i + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j <= w {
		b = v
		goto d
	}
	x = w
	y = v
e:
	z = 1
	A = y + z
	B = x << (uint(z) % 32)
	if B < j {
		x = B
		y = A
		goto e
	}
	b = A
d:
	if 7 < b {
		goto f
	}
	ab = 0
	e = *(*int32)(unsafe.Add(a, _consts[13]))
	C = e + b<<2
	k = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	if k == ab {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151]))) = ac
	c = k
h:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	O = c + 20
	if h == 0 {
		o = O
		goto i
	}
	n = h << 2
	if n == 0 {
		goto j
	}
	base.MemoryFill(m, O, int32(0), n)
j:
	o = c + n + 20
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	P = d + ag<<2
	p = l1 & 31
	if p != 0 {
		goto k
	}
	q = d
	r = o
l:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	Q = 4
	R = q + Q
	if uint32(R) < uint32(P) {
		q = R
		r = r + Q
		goto l
	}
	X = i
m:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Y < 8 {
		goto n
	}
	Fn2582(m, l0)
	a = m.M
	return c
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if L < 8 {
		goto p
	}
	Fn2582(m, l0)
	a = m.M
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = K
	*(*int32)(unsafe.Add(a, uint32(f+4))) = b
	c = f
	goto h
b:
	J = Fn2579(m, H&-8)
	a = m.M
	if J == 0 {
		goto o
	}
	K = I
	f = J
	goto a
f:
	H = int32(int64(int32(4)<<(uint(b)%32)) + int64(int32(24)))
	I = int32(1) << (uint(b) % 32)
	goto b
g:
	D = int32(1) << (uint(b) % 32)
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	E = 3
	F = int32(int64(int32(4)<<(uint(b)%32)) + int64(int32(24)))
	G = int32(uint32(F) >> (uint(E) % 32))
	if 288 < uint32((l-e+-6224)>>(uint(E)%32)+G) {
		H = F
		I = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152]))) = l + G<<3
	K = D
	f = l
	goto a
p:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	N = ae + L<<2
	af = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[151]))) = l0
	return ad
k:
	S = 0
	g = d
	s = o
q:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(s))) = int32(int64(ai<<(uint(p)%32)) | int64(S))
	T = 4
	U = s + T
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	t = int32(uint32(aj) >> (uint(32-p) % 32))
	V = g + T
	if uint32(V) < uint32(P) {
		S = t
		g = V
		s = U
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = t
	if t != 0 {
		goto r
	}
	W = i
s:
	X = W
	goto m
r:
	W = j
	goto s
n:
	ak = *(*int32)(unsafe.Add(a, _consts[13]))
	Z = ak + Y<<2
	al = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[151]))) = l0
	return c
}
func Fn5818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a6, k, ab, E, a7, ac, u, F, ad, ae, o, a8, af, v, w, ag int32
	var G, ah, ai, H, aj, a9, x, ba, y, bb, ak, z, bc, I, l, al int32
	var am, an, ao, J, ap, aq, ar, K, as, at, bd, p, au, q, h, g int32
	var i, b, av, r, L, N, O, aw, ax, ay, be, az, aA, aB, P, Q int32
	var aC, aD, aE, A, aF, aG, R, B, aH, aI, bf, S, aJ, e, aK, bg int32
	var aL, T, aM, n, c, j, aN, s, U, V, W, aO, aP, aQ, bh, aR int32
	var aS, aT, X, Y, aU, aV, aW, C, aX, aY, Z, D, aZ, a0, bi, aa int32
	var a1, f, a2, a3, a4, t, a5, d int32
	a6 = m.G0
	k = a6 - 16
	m.G0 = k
	switch l4 + -1 {
	case 0:
		goto r
	case 1:
		ab = 0
		goto n
	default:
		d = -3
	}
a:
	m.G0 = k + 16
	return d
n:
	E = 0
	a7 = m.G0
	ac = 16
	u = a7 - ac
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l0
	F = Fn9457(m, E, u+12, E, E)
	a = m.M
	m.G0 = u + ac
	if F == -1 {
		goto o
	}
	ad = -1
	if 536870910 < uint32(F) {
		d = ad
		goto a
	}
	ae = F + 1
	o = Fn2575(m, ae<<2)
	a = m.M
	if o == 0 {
		d = ad
		goto a
	}
	a8 = m.G0
	af = 16
	v = a8 - af
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l0
	w = Fn9457(m, o, v+12, ae, 0)
	a = m.M
	m.G0 = v + af
	if 4294967293 < uint32(w+-1) {
		goto s
	}
	ag = w
	G = o
t:
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1114111 < ah {
		goto i
	}
	if ah&-2048 == 55296 {
		goto i
	}
	ai = ag + -1
	if ai != 0 {
		ag = ai
		G = G + 4
		goto t
	}
s:
	if w == -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	H = 0
	if l2 == H {
		d = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	d = H
	goto a
r:
	ab = 1
	goto n
o:
	aj = -1
	if l0&3 == 0 {
		l = l0
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a9 != 0 {
		goto u
	}
	au = l0 - l0
v:
	q = au + 1
	if 536870911 < uint32(q) {
		d = aj
		goto a
	}
	h = Fn2575(m, q<<2)
	a = m.M
	if h == 0 {
		d = aj
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	if q == 0 {
		t = h
		goto g
	}
	if ab != 0 {
		goto w
	}
	g = l0
	i = q
	b = h
x:
	av = k + 8
	if av != 0 {
		goto y
	}
	r = 19951728
z:
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if g != 0 {
		goto A
	}
	if L != 0 {
		goto h
	}
	e = 0
c:
	if 4294967292 < uint32(e+-1) {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1114111 < aK {
		goto j
	}
	if aK&-2048 == 55296 {
		goto j
	}
	aL = g + e
	T = i - e
C:
	aM = b + 4
	if T != 0 {
		g = aL
		i = T
		b = aM
		goto x
	}
	t = aM
g:
	if l2 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = (t - h) >> 2
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	d = 0
	goto a
i:
	Fn2578(m, o)
	a = m.M
	goto o
d:
	au = p - l0
	goto v
b:
	al = l + -5
	am = l + -4
E:
	an = 4
	ao = al + an
	J = am + an
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		al = ao
		am = J
		goto E
	}
	ar = ao
	K = J
F:
	as = 1
	at = ar + as
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bd != 0 {
		ar = at
		K = K + as
		goto F
	}
	p = at
	goto d
u:
	x = l0 + 1
	if x&3 == 0 {
		l = x
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ba == 0 {
		p = x
		goto d
	}
	y = l0 + 2
	if y&3 == 0 {
		l = y
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bb == 0 {
		p = y
		goto d
	}
	ak = 3
	z = l0 + ak
	if z&ak == 0 {
		l = z
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bc == 0 {
		p = z
		goto d
	}
	I = l0 + 4
	if I&3 != 0 {
		p = I
		goto d
	}
	l = I
	goto b
k:
	Fn2578(m, h)
	a = m.M
	if l2 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j - l0
G:
	a5 = -2
	if l3 == 0 {
		d = a5
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16838319
	d = a5
	goto a
w:
	n = q
	c = h
	j = l0
H:
	aN = k + 8
	if aN != 0 {
		goto I
	}
	s = 19951728
J:
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if j != 0 {
		goto K
	}
	if U != 0 {
		goto e
	}
	f = 0
f:
	if uint32(f+-1) < 4294967293 {
		goto L
	}
	if f == 0 {
		t = c
		goto g
	}
	goto k
j:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg | 56320
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	aL = g + 1
	T = i + -1
	goto C
B:
	if e == 0 {
		t = b
		goto g
	}
	goto j
y:
	r = av
	goto z
p:
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	e = -2
	goto c
l:
	e = S
	goto c
h:
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = 25
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	S = -1
	goto l
A:
	if i == 0 {
		S = -2
		goto l
	}
	if L == 0 {
		goto M
	}
	P = g
	Q = L
	aC = i
N:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aE = int32(uint32(aD) >> 3)
	if 7 < uint32(aE+-16|(Q>>26+aE)) {
		goto h
	}
	A = aC + -1
	aF = Q
	aG = aD
	R = P + 1
O:
	B = aG&255 + -128 | aF<<6
	if B < 0 {
		goto P
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if b == aH {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B
Q:
	e = i - A
	goto c
M:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	O = base.I32_extend8_s(N)
	if O < 0 {
		goto R
	}
	if b == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N
S:
	e = base.B2i32(O != 0)
	goto c
R:
	aw = *(*int32)(unsafe.Add(a, _consts[153]))
	if aw != 0 {
		ay = aw
		goto T
	}
	ax = 19950300
	*(*int32)(unsafe.Add(a, _consts[153])) = ax
	ay = ax
T:
	be = *(*int32)(unsafe.Add(a, uint32(ay)))
	if be != 0 {
		goto U
	}
	if b == 0 {
		S = 1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = O & 57343
	e = 1
	goto c
U:
	az = N + -194
	if 50 < uint32(az) {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az<<2)+uint32(_consts[154])))
	aB = i + -1
	if aB == 0 {
		aJ = aA
		goto p
	}
	P = g + 1
	Q = aA
	aC = aB
	goto N
P:
	if A == 0 {
		aJ = B
		goto p
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if aI < -64 {
		A = A + -1
		aF = B
		aG = aI
		R = R + 1
		goto O
	}
	goto h
V:
	t = a3
	goto g
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1114111 < a2 {
		goto k
	}
	if a2&-2048 == 55296 {
		goto k
	}
	a3 = c + 4
	a4 = n - f
	if a4 != 0 {
		n = a4
		c = a3
		j = j + f
		goto H
	}
	goto V
I:
	s = aN
	goto J
q:
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	f = -2
	goto f
m:
	f = aa
	goto f
e:
	bi = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = 25
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	aa = -1
	goto m
K:
	if n == 0 {
		aa = -2
		goto m
	}
	if U == 0 {
		goto W
	}
	X = j
	Y = U
	aU = n
X:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aW = int32(uint32(aV) >> 3)
	if 7 < uint32(aW+-16|(Y>>26+aW)) {
		goto e
	}
	C = aU + -1
	aX = Y
	aY = aV
	Z = X + 1
Y:
	D = aY&255 + -128 | aX<<6
	if D < 0 {
		goto Z
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if c == aZ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D
aa:
	f = n - C
	goto f
W:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	W = base.I32_extend8_s(V)
	if W < 0 {
		goto ab
	}
	if c == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V
ac:
	f = base.B2i32(W != 0)
	goto f
ab:
	aO = *(*int32)(unsafe.Add(a, _consts[153]))
	if aO != 0 {
		aQ = aO
		goto ad
	}
	aP = 19950300
	*(*int32)(unsafe.Add(a, _consts[153])) = aP
	aQ = aP
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if bh != 0 {
		goto ae
	}
	if c == 0 {
		aa = 1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W & 57343
	f = 1
	goto f
ae:
	aR = V + -194
	if 50 < uint32(aR) {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[154])))
	aT = n + -1
	if aT == 0 {
		a1 = aS
		goto q
	}
	X = j + 1
	Y = aS
	aU = aT
	goto X
Z:
	if C == 0 {
		a1 = D
		goto q
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if a0 < -64 {
		C = C + -1
		aX = D
		aY = a0
		Z = Z + 1
		goto Y
	}
	goto e
	goto e
}
func Fn5820(m *base.Module) int32 {
	a := m.M
	var n, Q, b, o, e, R, S, p, g, q, r, s, h, z, i, j int32
	var A, B, C, k, T, t, D, E, c, u, F, G, v, U, V, f int32
	var W, w, H, I, J, X, x, K, Y, Z, aa, ab, ac, ad, ae, y int32
	var af, L, l, N, O, P, d int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	n = 0
	Q = m.G0
	b = Q - 48
	m.G0 = b
	o = 1
	e = Fn9404(m, n, n)
	a = m.M
	if e == n {
		d = o
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if R != 67 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if S == 0 {
		goto j
	}
i:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g == 0 {
		i = p
		j = g
		goto c
	}
	if g != p&255 {
		i = p
		j = g
		goto c
	}
	q = e + 1
	r = 16945010
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if h == 0 {
		i = s
		j = h
		goto c
	}
	z = 1
	if h == s&255 {
		q = q + z
		r = r + z
		goto k
	}
	i = s
	j = h
c:
	if j-i&255 != 0 {
		goto d
	}
j:
	A = *(*int32)(unsafe.Add(a, _consts[153]))
	if A != 0 {
		C = A
		goto l
	}
	B = 19950300
	*(*int32)(unsafe.Add(a, _consts[153])) = B
	C = B
l:
	k = Fn9398(m, 14, C)
	a = m.M
	if k == 0 {
		d = o
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if T == 0 {
		d = o
		goto b
	}
	t = b + 16
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if D != 0 {
		goto m
	}
	J = t
n:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(X)
	x = 1
g:
	if x == 0 {
		d = 1
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	if K^1768125281|(Y^105) == 0 {
		goto a
	}
	if K == 3552310 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+23))
	if ag^3329136900743327329|(ah^15822217965155374) == 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+23))
	if ai^3329136900743327329|(aj^15261467034989614) == 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	al = *(*int64)(unsafe.Add(a, uint32(b)+23))
	if ak^6859959008601796193|(al^15822217965155423) == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	if Z^909340771|(aa^55) == 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if am == 29670748413064035 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+19))
	if ab^862806633|(ac^3618355) == 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ao = int64(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	if an^8457538223104553833|(ao^115) == 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(b+32))))
	if ap^3329906382621078377|(aq^3546929065748755049)|ar == 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	at = int64(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if as^3917975997733892969|at == 0 {
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if (ad^29557|ae)&65535 == 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	av = int64(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if au^7595711593743086453|av != 0 {
		goto d
	}
a:
	y = 128
o:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(y)
	af = m.G0
	L = 16
	l = af - L
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b + 15
	N = Fn9457(m, b+8, l+12, 1, 0)
	a = m.M
	m.G0 = l + L
	if 4294967293 < uint32(N+-1) {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1114111 < O {
		goto e
	}
	if O&-2048 == 55296 {
		goto e
	}
	d = 1
b:
	m.G0 = b + 48
	return d
d:
	d = 0
	goto b
m:
	E = b + 35
	c = t
	u = k + 1
	F = 0
	G = D
q:
	v = G & 255
	if v == 46 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[5])))
	if U&7 != 0 {
		goto h
	}
	w = c
	H = 1
r:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if I != 0 {
		c = w
		u = u + 1
		F = H
		G = I
		goto q
	}
	J = w
	goto n
h:
	if F == 0 {
		f = c
		goto f
	}
	if c == t {
		f = c
		goto f
	}
	if c != E {
		goto s
	}
	x = 0
	goto g
f:
	if f != E {
		goto t
	}
	x = 0
	goto g
s:
	V = 95
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(V)
	f = c + 1
	goto f
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[118]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(W)
	w = f + 1
	H = 0
	goto r
e:
	P = y + 1
	if P != 256 {
		y = P
		goto o
	}
	goto d
p:
	if N == -1 {
		goto e
	}
	d = 1
	goto b
}
func Fn5977(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var Y, b, Z, aa, r, ab, ac, ad, e, ae, s, af, f, t, ag, ah int32
	var u, v, ai, k, aj, w, x, l, y, z, ak, A, al, g, B, am int32
	var an, C, ao, n, ap, D, E, o, F, G, aq, H, I, ar, h, J int32
	var as, at, K, au, L, av, i, N, aw, ax, O, ay, az, aA, P, Q int32
	var aB, aC, R, aD, S, d, j, T, p, U, V, aE, q, W, X, c int32
	_, _, _ = aa, ac, az
	Y = m.G0
	b = Y - 80
	m.G0 = b
	switch l0 + 12 {
	case 0, 1:
		goto i
	default:
	case 11, 12:
		c = l0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if r == 19619052 {
		goto e
	}
	ab = Fn2866(m, r, 19619052)
	a = m.M
	if ab != 0 {
		goto e
	}
	ac = Fn4492(m)
	a = m.M
	e = 0
j:
	switch l0 + 23 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	case 9:
		goto n
	case 10:
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	ay = *(*int32)(unsafe.Add(a, _consts[3]))
	az = Fn4454(m, ay, 16934954, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 80
	return c
i:
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = Fn1228(m, Z)
	a = m.M
	c = 1
	goto a
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	e = ad
	goto j
b:
	T = -1
	if d == 0 {
		c = T
		goto a
	}
	p = Fn903(m, j, d)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	if p == 0 {
		c = T
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, aE, j, p)
	a = m.M
	q = 1
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		c = q
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		c = q
		goto a
	}
	Fn2323(m, p)
	a = m.M
	c = q
	goto a
o:
	aA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	P = 16823182
	Q = Fn9540(m, P)
	a = m.M
	if -1 < Q {
		goto p
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aC, 16876201)
	a = m.M
	S = aB
q:
	d = S
	j = aA
	goto b
k:
	au = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l2
	L = b + 64
	av = m.G0
	i = av - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	N = i + 12
	Fn3245(m, N)
	a = m.M
	aw = Fn3325(m, N, 16921260, L)
	a = m.M
	if -1 < aw {
		goto r
	}
	Fn3249(m, i+12)
	a = m.M
	O = 0
s:
	m.G0 = i + 48
	d = O
	j = au
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ao != 0 {
		goto c
	}
	n = Fn3310(m, 16816359)
	a = m.M
	if n != 0 {
		goto t
	}
	o = 0
u:
	if o != 0 {
		goto v
	}
	c = -1
	goto a
m:
	v = e + 12
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if ai != 0 {
		goto d
	}
	k = Fn3310(m, 16816359)
	a = m.M
	if k != 0 {
		goto w
	}
	l = 0
x:
	if l != 0 {
		goto y
	}
	c = -1
	goto a
n:
	ae = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l2
	s = b + 16
	af = m.G0
	f = af - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	t = f + 12
	Fn3245(m, t)
	a = m.M
	ag = Fn3325(m, t, 16920531, s)
	a = m.M
	if -1 < ag {
		goto z
	}
	Fn3249(m, f+12)
	a = m.M
	u = 0
A:
	m.G0 = f + 48
	d = u
	j = ae
	goto b
z:
	ah = Fn3264(m, f+12)
	a = m.M
	u = ah
	goto A
d:
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l2
	A = b + 32
	al = m.G0
	g = al - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	B = g + 12
	Fn3245(m, B)
	a = m.M
	am = Fn3325(m, B, 16778045, A)
	a = m.M
	if -1 < am {
		goto B
	}
	Fn3249(m, g+12)
	a = m.M
	C = 0
C:
	m.G0 = g + 48
	d = C
	j = ak
	goto b
y:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if z != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
	goto d
w:
	aj = Fn4799(m, k)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	if x != 0 {
		goto g
	}
	Fn2323(m, k)
	a = m.M
g:
	l = aj
	goto x
B:
	an = Fn3264(m, g+12)
	a = m.M
	C = an
	goto C
c:
	aq = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l2
	H = 48
	I = b + H
	ar = m.G0
	h = ar - H
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	J = h + 12
	Fn3245(m, J)
	a = m.M
	as = Fn3325(m, J, 16868436, I)
	a = m.M
	if -1 < as {
		goto D
	}
	Fn3249(m, h+12)
	a = m.M
	K = 0
E:
	m.G0 = h + 48
	d = K
	j = aq
	goto b
v:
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
	goto c
t:
	ap = Fn4799(m, n)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E != 0 {
		goto h
	}
	Fn2323(m, n)
	a = m.M
h:
	o = ap
	goto u
D:
	at = Fn3264(m, h+12)
	a = m.M
	K = at
	goto E
r:
	ax = Fn3264(m, i+12)
	a = m.M
	O = ax
	goto s
p:
	R = 0
	aD = Fn3308(m, P, Q, 1, R, R)
	a = m.M
	S = aD
	goto q
}
func Fn6246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, e, at, y, z, au, f, g, av, aw, A, B, b, h, ax, ay int32
	var C, D, c, E, F, az, aA, aB, aC, G, H, aD, I, aE, aF, J int32
	var K, i, n, aG, L, N, O, P, Q, t, R, S, T, U, aH, aI int32
	var aJ, V, W, X, Y, Z, aK, aL, aa, ab, j, o, aM, ac, ad, ae int32
	var af, ag, u, ah, ai, aj, ak, aN, aO, aP, k, al, am, an, ao, ap int32
	var d int32
	var aQ, v, aR, p, aq, q, l, aS, w, aT, r, ar, s, x int64
	_ = aJ
	as = m.G0
	e = as - 16
	m.G0 = e
	if uint32(l2+-1) < 2 {
		goto j
	}
	at = Fn4626(m, 16866914, l2, 1, 2)
	a = m.M
	if at != 0 {
		goto j
	}
	d = 0
a:
	m.G0 = e + 16
	return d
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 <= 1 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z != 19619644 {
		goto x
	}
w:
	au = Fn6241(m, l2, y)
	a = m.M
	d = au
	goto a
x:
	f = 0
	g = Fn509(m, y)
	a = m.M
	if g != 0 {
		goto y
	}
	b = 0
k:
	if b == 0 {
		d = f
		goto a
	}
	h = Fn509(m, z)
	a = m.M
	if h != 0 {
		goto z
	}
	c = 0
l:
	if c != 0 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		d = f
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		d = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = f
	goto a
y:
	av = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if av == 19610276 {
		b = g
		goto k
	}
	aw = Fn1783(m, g)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto m
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto m
	}
	Fn2323(m, g)
	a = m.M
m:
	b = aw
	goto k
A:
	az = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if az&3 != 2 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aA, 16846359)
	a = m.M
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto n
	}
	Fn2323(m, b)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		d = f
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y == 0 {
		ap = f
		goto o
	}
	d = f
	goto a
z:
	ax = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ax == 19610276 {
		c = h
		goto l
	}
	ay = Fn1783(m, h)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto p
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto p
	}
	Fn2323(m, h)
	a = m.M
p:
	c = ay
	goto l
o:
	Fn2323(m, c)
	a = m.M
	d = ap
	goto a
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto q
	}
	Fn2323(m, b)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		d = k
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		d = k
		goto a
	}
	ap = k
	goto o
C:
	Z = e + 12
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	if b != 0 {
		goto D
	}
	Fn4503(m, 16937622, 1748)
	a = m.M
	x = -1
r:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aN != 0 {
		goto s
	}
	if l < 2 {
		goto s
	}
	aO = Fn6239(m, x, l, 0)
	a = m.M
	k = aO
	goto c
B:
	aB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aB&3 == 2 {
		aC = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, aC, 16846392)
		a = m.M
		goto b
	}
	G = 0
	H = Fn2344(m, b, c, G)
	a = m.M
	if H == G {
		goto E
	}
	if H < 1 {
		goto b
	}
	aD = Fn1784(m, 0)
	a = m.M
	k = aD
	goto c
E:
	I = e + 12
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	if c != 0 {
		goto F
	}
	Fn4503(m, 16937622, 1748)
	a = m.M
	l = -1
t:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aH < 1 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 9223372036854775807
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	aJ = Fn4454(m, aI, 16922064, e)
	a = m.M
	goto b
F:
	aE = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+84)))
	J = aF & 16777216
	if J != 0 {
		i = c
		goto u
	}
	K = Fn509(m, c)
	a = m.M
	if K != 0 {
		i = K
		goto u
	}
	l = -1
	goto t
u:
	n = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if 15 < uint32(n) {
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+12)))
	q = base.I64_extend_i32_s(aG * (1 - n&3))
d:
	if J != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto e
	}
	Fn2323(m, i)
	a = m.M
e:
	l = q
	goto t
G:
	L = 3
	N = int32(uint32(n) >> (uint(L) % 32))
	O = n & L
	P = 1 - O
	Q = N<<2 + i
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(Q+8))))
	t = Q + 4
	R = N + -1
	v = aQ
H:
	if 17179869184 <= uint64(v) {
		goto f
	}
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
	p = v<<30 + aR
	S = R + -1
	if 0 < S {
		t = t + -4
		R = S
		v = p
		goto H
	}
	if p < 0 {
		goto I
	}
	q = p * base.I64_extend_i32_s(P)
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(I))) = P
	q = -1
	goto d
I:
	if uint32(O) < 2 {
		goto f
	}
	aq = int64(-9223372036854775807 - 1)
	if p == aq {
		q = aq
		goto d
	}
	goto f
D:
	aK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+84)))
	aa = aL & 16777216
	if aa != 0 {
		j = b
		goto v
	}
	ab = Fn509(m, b)
	a = m.M
	if ab != 0 {
		j = ab
		goto v
	}
	x = -1
	goto r
v:
	o = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if 15 < uint32(o) {
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j+12)))
	s = base.I64_extend_i32_s(aM * (1 - o&3))
g:
	if aa != 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	x = s
	goto r
J:
	ac = 3
	ad = int32(uint32(o) >> (uint(ac) % 32))
	ae = o & ac
	af = 1 - ae
	ag = ad<<2 + j
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(ag+8))))
	u = ag + 4
	ah = ad + -1
	w = aS
K:
	if 17179869184 <= uint64(w) {
		goto i
	}
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	r = w<<30 + aT
	ai = ah + -1
	if 0 < ai {
		u = u + -4
		ah = ai
		w = r
		goto K
	}
	if r < 0 {
		goto L
	}
	s = r * base.I64_extend_i32_s(af)
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(Z))) = af
	s = -1
	goto g
L:
	if uint32(ae) < 2 {
		goto i
	}
	ar = int64(-9223372036854775807 - 1)
	if r == ar {
		s = ar
		goto g
	}
	goto i
s:
	aP = Fn6240(m, b, l, 0)
	a = m.M
	k = aP
	goto c
}
func Fn6313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, j, ap, k, aq, l, n, ar, as, i, at, A, o, B, C, g int32
	var au, D, E, s, t, F, e, av, c, G, H, I, aw, ax, ay, J int32
	var u, K, az, L, N, aA, O, P, Q, d, v, R, S, T, U, w int32
	var V, aB, W, aC, aD, aE, X, Y, h, aF, f, Z, aa, aG, aH, aI int32
	var p, aJ, ab, ac, ad, ae, aK, x, y, af, aL, q, ag, ah, aM, ai int32
	var r, aj, ak, z, al, aN, am, aO, an, aP, aQ, b int32
	_, _, _, _ = at, au, ay, aD
	ao = m.G0
	j = ao - 16
	m.G0 = j
	ap = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	if ap != 0 {
		goto k
	}
	k = -1
	if 1029 < uint32(l3+5) {
		goto l
	}
	e = l3<<4 + 19674560
b:
	if e == 0 {
		b = k
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	c = Fn903(m, av, e)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	if c == 0 {
		b = k
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if aw&8 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	ay = Fn4454(m, ax, 17017738, j)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		b = k
		goto a
	}
	u = -1
	K = J + u
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		b = u
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = u
a:
	m.G0 = j + 16
	return b
k:
	Q = -1
	d = Fn4588(m, 19616524)
	a = m.M
	if d != 0 {
		goto n
	}
	h = 0
o:
	if h == 0 {
		b = Q
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	f = Fn903(m, aF, h)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	if f == 0 {
		b = Q
		goto a
	}
	if f != 0 {
		goto p
	}
	Fn4503(m, 16937622, 714)
	a = m.M
f:
	ai = -1
q:
	r = ai
g:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto h
	}
	Fn2323(m, f)
	a = m.M
h:
	z = -1
	if z < r {
		goto r
	}
	al = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, uint32(aN+88)))
	if am == al {
		an = al
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = aO
s:
	if an != 0 {
		b = z
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aP, 16883797)
	a = m.M
	b = z
	goto a
l:
	if 2147483646 < uint32(l3+1073741823) {
		goto t
	}
	aq = 0
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	if n == aq {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156]))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157]))) = as + -1
	Fn2386(m, n)
	a = m.M
	o = n
v:
	B = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(o+12))) = l3 ^ B - B
	C = 8
	*(*int32)(unsafe.Add(a, uint32(o+C))) = int32(uint32(l3)>>30)&2 | C
	e = o
	goto b
t:
	g = Fn2589(m, 20)
	a = m.M
	if g != 0 {
		goto w
	}
	au = Fn4493(m)
	a = m.M
	e = 0
	goto b
u:
	i = Fn2589(m, 16)
	a = m.M
	if i == 0 {
		at = Fn4493(m)
		a = m.M
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	A = *(*int32)(unsafe.Add(a, _consts[158]))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = A + 1
x:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	o = i
	goto v
w:
	D = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	E = *(*int32)(unsafe.Add(a, _consts[158]))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = E + 1
y:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = int32(uint32(l3)>>30)&2 | 16
	s = g + 12
	t = l3 ^ D - D
z:
	*(*int32)(unsafe.Add(a, uint32(s))) = t & 1073741823
	F = int32(uint32(t) >> 30)
	if F != 0 {
		s = s + 4
		t = F
		goto z
	}
	e = g
	goto b
m:
	az = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l3 <= az {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, aA, 16927231)
	a = m.M
	b = k
	goto a
A:
	if l3 == 0 {
		goto B
	}
	base.MemoryCopy(m, l2, c+16, l3)
B:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(O <= 1073741823) {
		b = l3
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		b = l3
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = l3
	goto a
n:
	v = 0
	R = *(*int32)(unsafe.Add(a, _consts[13]))
	S = *(*int32)(unsafe.Add(a, uint32(R+3836)))
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	w = d + -8
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	V = d + -4
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aB&3
	*(*int32)(unsafe.Add(a, uint32(d+20))) = v
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	W = R + 3824
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = w
	aD = Fn533(m, d+16, v, l2, l3, 0, 284)
	a = m.M
	aE = Fn2162(m, d, v)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto j
	}
	Fn2323(m, d)
	a = m.M
j:
	h = aE
	goto o
p:
	aG = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&1 == 0 {
		aI = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, aI, 16928100)
		a = m.M
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(15 < uint32(p)) {
		aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
		r = aJ * (1 - p&3)
		goto g
	}
	ab = 3
	ac = int32(uint32(p) >> (uint(ab) % 32))
	ad = p & ab
	ae = ac<<2 + f
	aK = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	x = aK
	y = ae + 4
	af = ac + -1
C:
	if 3 < uint32(x) {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	q = aL | x<<30
	ag = af + -1
	if 0 < ag {
		x = q
		y = y + -4
		af = ag
		goto C
	}
	if q < 0 {
		goto D
	}
	r = q * (1 - ad)
	goto g
c:
	aM = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aM, 16800745)
	a = m.M
	goto f
D:
	if uint32(ad) < 2 {
		goto c
	}
	ah = -2147483648
	if q == ah {
		ai = ah
		goto q
	}
	goto c
r:
	if l3 <= r {
		b = l3
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, aQ, 16927231)
	a = m.M
	b = -1
	goto a
}
func Fn6403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, A, B, C, c, f, g, D, ao, l, d, E, F, b, n, ap int32
	var aq, h, ar, G, o, p, H, I, J, q, K, as, L, r, s, at int32
	var N, O, P, Q, i, au, j, av, R, t, u, S, T, U, v, V int32
	var aw, W, w, x, ax, X, Y, Z, aa, ab, ac, e, ad, ae, ay, az int32
	var af, aA, aB, ag, aC, aD, ah, aE, ai, aF, y, aG, aj, aH, ak, al int32
	var am, an, k int32
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if A == z {
		goto n
	}
	base.MemoryFill(m, l2, int32(0), A)
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		k = z
		goto b
	}
	c = B
	f = C
	g = 0
o:
	D = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if D == 0 {
		al = g
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+4)))
	l = l1 + g<<2
	d = l2 + ao
	E = g
	F = D
p:
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch ap + -112 {
	case 0:
		goto q
	default:
	case 3:
		goto r
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(f+16)))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32, int32) int32)(m, l3, d, b, f)
	a = m.M
	if -1 < az {
		goto a
	}
	af = -1
	aA = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if aB&1 == 0 {
		k = af
		goto b
	}
	ag = 0
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(aD+88)))
	if ah == ag {
		ai = ag
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = aE
s:
	aF = Fn4470(m, ai, aC)
	a = m.M
	if aF == 0 {
		k = af
		goto b
	}
	y = 16786446
g:
	aG = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	Fn4467(m, aG, y)
	a = m.M
	k = -1
b:
	return k
t:
	return 0
e:
	am = c + 16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != 0 {
		c = am
		f = an
		g = al
		goto o
	}
	goto t
u:
	al = aj
	goto e
a:
	aj = E + 1
	aH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ak = F + -1
	if ak != 0 {
		l = l + 4
		d = d + aH
		E = aj
		F = ak
		goto p
	}
	goto u
q:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if au != 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if av&8 != 0 {
		goto v
	}
	if j == 19573120 {
		goto h
	}
	R = 19573120
	t = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if t != 0 {
		goto w
	}
	u = j
x:
	if u != R {
		goto y
	}
	x = 1
i:
	if x != 0 {
		goto h
	}
	y = 16796315
	goto g
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if aq != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if ar&8 != 0 {
		goto z
	}
	if h == 19573120 {
		goto j
	}
	G = 19573120
	o = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if o != 0 {
		goto A
	}
	p = h
B:
	if p != G {
		goto C
	}
	s = 1
k:
	if s != 0 {
		goto j
	}
	y = 16796275
	goto g
l:
	O = 8
	P = *(*int32)(unsafe.Add(a, uint32(b+O)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+O)))
	if P < Q {
		goto D
	}
	i = Q
E:
	if i < 1 {
		goto a
	}
	if i == 0 {
		goto a
	}
	base.MemoryCopy(m, d, N, i)
	goto a
j:
	at = *(*int32)(unsafe.Add(a, uint32(b+20)))
	N = at
	goto l
z:
	N = b + 16
	goto l
c:
	s = r
	goto k
A:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if J < 1 {
		r = I
		goto c
	}
	q = o + 16
	K = J
F:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if as == G {
		goto G
	}
	L = K + -1
	if L == 0 {
		r = I
		goto c
	}
	q = q + 4
	K = L
	goto F
H:
	r = 0
	goto c
C:
	H = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if H != 0 {
		p = H
		goto B
	}
	goto H
G:
	s = 1
	goto k
D:
	i = P
	goto E
m:
	Y = 8
	Z = *(*int32)(unsafe.Add(a, uint32(b+Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+Y)))
	ab = aa + -1
	if Z < ab {
		goto I
	}
	ac = ab
J:
	if aa != 0 {
		goto K
	}
	e = 0
L:
	if e < 1 {
		goto a
	}
	if e == 0 {
		goto M
	}
	base.MemoryCopy(m, d+1, X, e)
M:
	ad = 255
	if uint32(e) < uint32(ad) {
		goto N
	}
	ae = ad
O:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ae)
	goto a
h:
	ax = *(*int32)(unsafe.Add(a, uint32(b+20)))
	X = ax
	goto m
v:
	X = b + 16
	goto m
d:
	x = w
	goto i
w:
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if U < 1 {
		w = T
		goto d
	}
	v = t + 16
	V = U
P:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if aw == R {
		goto Q
	}
	W = V + -1
	if W == 0 {
		w = T
		goto d
	}
	v = v + 4
	V = W
	goto P
R:
	w = 0
	goto d
y:
	S = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if S != 0 {
		u = S
		goto x
	}
	goto R
Q:
	x = 1
	goto i
I:
	ac = Z
	goto J
K:
	e = ac
	goto L
N:
	ae = e
	goto O
}
func Fn6618(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var ax, H, I, ay, J, t, K, L, N, u, O, az, aA, P, aB int32
	var Q, R, S, T, v, y, U, aC, h, i, j, b, V, W, c, d float64
	var z, X, Y, Z, aa, o, A, ab, p, B, ac, w, aD, ad, ae, k float64
	var l, n, e, af, ag, f, g, C, ah, ai, aj, ak, q, D, al, r float64
	var E, am, x, an, s, ao, ap, aq float64
	var aE, aF, F, ar, as, at, G, au, av, aw int64
	_, _ = az, aA
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l1)<<1) {
		goto k
	}
	if uint64(base.I64_reinterpret_f64(l2)<<1) < 18437736874454810624 {
		goto l
	}
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = ax
	Q = base.F64_copysign(float64(1), l1)
	if base.F64_eq(l1, float64(0)) != 0 {
		goto m
	}
	if base.F64_eq(Q, float64(1)) != 0 {
		goto n
	}
	H = 1
o:
	t = H
a:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l2)<<1) {
		goto p
	}
	S = base.F64_copysign(float64(1), l2)
	if base.F64_eq(l2, float64(0)) != 0 {
		goto q
	}
	if base.F64_eq(S, float64(1)) != 0 {
		goto r
	}
	K = 1
s:
	u = K
b:
	O = t*112 + 17551136 + u<<4
	aE = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	return
l:
	if base.F64_ne(l1, float64(0)) != 0 {
		goto e
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return
k:
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = ay
	if base.F64_eq(l1, l1) != 0 {
		goto t
	}
	t = 6
	goto a
m:
	if base.F64_eq(Q, float64(1)) != 0 {
		goto u
	}
	I = 2
v:
	t = I
	goto a
n:
	H = 4
	goto o
u:
	I = 3
	goto v
t:
	R = float64(1)
	if base.F64_eq(base.F64_copysign(R, l1), R) != 0 {
		goto w
	}
	J = 0
x:
	t = J
	goto a
w:
	J = 5
	goto x
p:
	if base.F64_eq(l2, l2) != 0 {
		goto y
	}
	u = 6
	goto b
q:
	if base.F64_eq(S, float64(1)) != 0 {
		goto z
	}
	L = 2
A:
	u = L
	goto b
r:
	K = 4
	goto s
z:
	L = 3
	goto A
y:
	T = float64(1)
	if base.F64_eq(base.F64_copysign(T, l2), T) != 0 {
		goto B
	}
	N = 0
C:
	u = N
	goto b
B:
	N = 5
	goto C
e:
	v = base.F64_abs(l2)
	y = base.F64_abs(l1)
	if base.F64_lt(y, float64(2.2250738585072014e-308)) == 0 {
		goto f
	}
	if base.F64_lt(v, float64(2.2250738585072014e-308)) == 0 {
		goto f
	}
	U = Fn9450(m, y, 53)
	a = m.M
	aC = Fn9450(m, v, 53)
	a = m.M
	h = base.F64_abs(U)
	i = base.F64_abs(aC)
	az = base.B2i32(uint64(base.I64_reinterpret_f64(h)) < uint64(base.I64_reinterpret_f64(i)))
	if uint64(base.I64_reinterpret_f64(h)) < uint64(base.I64_reinterpret_f64(i)) {
		goto D
	}
	j = i
E:
	F = base.I64_reinterpret_f64(j)
	ar = int64(uint64(F) >> 52)
	if ar == 2047 {
		ac = j
		goto g
	}
	if uint64(base.I64_reinterpret_f64(h)) < uint64(base.I64_reinterpret_f64(i)) {
		goto F
	}
	b = h
G:
	if base.B2i32(F == 0) == 0 {
		goto H
	}
	w = b
c:
	aD = Fn9450(m, base.F64_sqrt(base.F64_add(U, w)), -27)
	a = m.M
	s = aD
I:
	ao = base.F64_div(v, base.F64_add(s, s))
	P = base.F64_ge(l1, float64(0))
	if P != 0 {
		goto J
	}
	ap = ao
K:
	*(*float64)(unsafe.Add(a, uint32(l0))) = ap
	if P != 0 {
		goto L
	}
	aq = base.F64_copysign(s, l2)
M:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aq
	aB = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = aB
	return
f:
	ad = float64(0.125)
	ae = base.F64_mul(y, ad)
	k = base.F64_abs(ae)
	l = base.F64_abs(base.F64_mul(v, ad))
	aA = base.B2i32(uint64(base.I64_reinterpret_f64(k)) < uint64(base.I64_reinterpret_f64(l)))
	if uint64(base.I64_reinterpret_f64(k)) < uint64(base.I64_reinterpret_f64(l)) {
		goto N
	}
	n = l
O:
	G = base.I64_reinterpret_f64(n)
	au = int64(uint64(G) >> 52)
	if au == 2047 {
		am = n
		goto h
	}
	if uint64(base.I64_reinterpret_f64(k)) < uint64(base.I64_reinterpret_f64(l)) {
		goto P
	}
	e = k
Q:
	if base.B2i32(G == 0) == 0 {
		goto R
	}
	x = e
d:
	an = base.F64_sqrt(base.F64_add(ae, x))
	s = base.F64_add(an, an)
	goto I
g:
	w = ac
	goto c
D:
	j = h
	goto E
F:
	b = i
	goto G
H:
	as = base.I64_reinterpret_f64(b)
	at = int64(uint64(as) >> 52)
	if at == 2047 {
		w = b
		goto c
	}
	if !(base.I32_wrap_i64(at)-base.I32_wrap_i64(ar) < 65) {
		w = base.F64_add(h, i)
		goto c
	}
	if uint64(as) < 6908521828386340864 {
		goto S
	}
	V = float64(1.90109156629516e-211)
	c = base.F64_mul(j, V)
	d = base.F64_mul(b, V)
	z = float64(5.260135901548374e+210)
i:
	X = base.F64_mul(d, d)
	Y = base.F64_mul(c, c)
	Z = float64(1.34217729e+08)
	aa = base.F64_mul(c, Z)
	o = base.F64_add(aa, base.F64_sub(c, aa))
	A = base.F64_sub(c, o)
	ab = base.F64_mul(d, Z)
	p = base.F64_add(ab, base.F64_sub(d, ab))
	B = base.F64_sub(d, p)
	ac = base.F64_mul(z, base.F64_sqrt(base.F64_add(X, base.F64_add(Y, base.F64_add(base.F64_add(base.F64_mul(A, A), base.F64_add(base.F64_mul(base.F64_add(o, o), A), base.F64_sub(base.F64_mul(o, o), Y))), base.F64_add(base.F64_mul(B, B), base.F64_add(base.F64_mul(base.F64_add(p, p), B), base.F64_sub(base.F64_mul(p, p), X))))))))
	goto g
S:
	if 2580562586483294207 < uint64(F) {
		c = j
		d = b
		z = float64(1)
		goto i
	}
	W = float64(5.260135901548374e+210)
	c = base.F64_mul(j, W)
	d = base.F64_mul(b, W)
	z = float64(1.90109156629516e-211)
	goto i
h:
	x = am
	goto d
N:
	n = k
	goto O
P:
	e = l
	goto Q
R:
	av = base.I64_reinterpret_f64(e)
	aw = int64(uint64(av) >> 52)
	if aw == 2047 {
		x = e
		goto d
	}
	if !(base.I32_wrap_i64(aw)-base.I32_wrap_i64(au) < 65) {
		x = base.F64_add(k, l)
		goto d
	}
	if uint64(av) < 6908521828386340864 {
		goto T
	}
	af = float64(1.90109156629516e-211)
	f = base.F64_mul(n, af)
	g = base.F64_mul(e, af)
	C = float64(5.260135901548374e+210)
j:
	ah = base.F64_mul(g, g)
	ai = base.F64_mul(f, f)
	aj = float64(1.34217729e+08)
	ak = base.F64_mul(f, aj)
	q = base.F64_add(ak, base.F64_sub(f, ak))
	D = base.F64_sub(f, q)
	al = base.F64_mul(g, aj)
	r = base.F64_add(al, base.F64_sub(g, al))
	E = base.F64_sub(g, r)
	am = base.F64_mul(C, base.F64_sqrt(base.F64_add(ah, base.F64_add(ai, base.F64_add(base.F64_add(base.F64_mul(D, D), base.F64_add(base.F64_mul(base.F64_add(q, q), D), base.F64_sub(base.F64_mul(q, q), ai))), base.F64_add(base.F64_mul(E, E), base.F64_add(base.F64_mul(base.F64_add(r, r), E), base.F64_sub(base.F64_mul(r, r), ah))))))))
	goto h
T:
	if 2580562586483294207 < uint64(G) {
		f = n
		g = e
		C = float64(1)
		goto j
	}
	ag = float64(5.260135901548374e+210)
	f = base.F64_mul(n, ag)
	g = base.F64_mul(e, ag)
	C = float64(1.90109156629516e-211)
	goto j
J:
	ap = s
	goto K
L:
	aq = base.F64_copysign(ao, l2)
	goto M
}
func Fn6801(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, N, O, P, d, q, c, w, Q, R, e, l, b, S, T, i int32
	var U, V, W, X, Y, Z, aa, n, ab, ac, ad, ae, af, ag, ah, r int32
	var x, ai, aj, y, ak, s, z, A, B, al, o, g, am, p, C, an int32
	var ao, D, ap, aq, E, ar, as, at, au, j, t, h, av, aw, ax, ay int32
	var F, G, H, az, aA, I, aB, u, k, aC, J, K, L, f int32
	var aD, aE, aF, aG int64
	_, _, _, _, _, _ = O, R, T, Y, af, at
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v == 19619052 {
		goto e
	}
	N = Fn2866(m, v, 19619052)
	a = m.M
	if N != 0 {
		goto e
	}
	O = Fn4492(m)
	a = m.M
	d = 0
k:
	q = 0
	c = Fn4726(m, 2810, 2811, q, 2812, q)
	a = m.M
	if c == q {
		goto l
	}
	w = c + 12
	e = 17573104
	l = 16981241
m:
	b = Fn2579(m, 36)
	a = m.M
	if b != 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = Fn1228(m, S)
	a = m.M
b:
	Fn4730(m, c)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	return -1
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = P
	goto k
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	B = 0
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	o = Fn4508(m, 16839086, al, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+4))) = o
	g = -1
	if o == B {
		f = g
		goto a
	}
	am = m.G0
	p = am - 16
	m.G0 = p
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C == 19619052 {
		goto f
	}
	an = Fn2866(m, C, 19619052)
	a = m.M
	if an != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ao, 16899825)
	a = m.M
	j = -1
c:
	m.G0 = p + 16
	if j < 0 {
		f = g
		goto a
	}
	t = 0
	h = Fn2882(m, t, 19875476, t, l0, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = h
	if h == 0 {
		f = g
		goto a
	}
	av = Fn2836(m, h)
	a = m.M
	if av != 0 {
		goto g
	}
	aw = Fn2928(m, h)
	a = m.M
	if 0 <= aw {
		goto g
	}
	F = -1
q:
	if F < 0 {
		f = g
		goto a
	}
	G = 16840572
	H = Fn9540(m, G)
	a = m.M
	if -1 < H {
		goto r
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aA, 16876201)
	a = m.M
	u = az
s:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = u
	if u == 0 {
		f = g
		goto a
	}
	k = Fn1784(m, 2048)
	a = m.M
	aC = Fn5134(m, l0, 16969488, k)
	a = m.M
	if k == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
d:
	if aC < 0 {
		f = g
		goto a
	}
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(d+16))) = uint16(L)
	f = L
a:
	return f
l:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Fn1228(m, Q)
	a = m.M
	goto o
n:
	aD = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	i = b + 32
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	if V != 0 {
		goto h
	}
	W = Fn4723(m, c, l, b)
	a = m.M
	if -1 < W {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = Fn1228(m, X)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if Z != 0 {
		goto b
	}
	Fn2582(m, b)
	a = m.M
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if n == 0 {
		r = l
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	if ac != 0 {
		goto j
	}
	ad = Fn4723(m, c, n, b)
	a = m.M
	if -1 < ad {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	af = Fn1228(m, ae)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if ag != 0 {
		goto b
	}
	Fn2582(m, b)
	a = m.M
	goto b
t:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	goto h
i:
	x = Fn9540(m, r)
	a = m.M
	if -1 < x {
		goto v
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aj, 16876201)
	a = m.M
	s = ai
w:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = s
	if s == 0 {
		goto b
	}
	z = e + 36
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto p
	}
	e = z
	l = A
	goto m
j:
	r = n
	goto i
u:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
	goto j
v:
	y = 0
	ak = Fn3308(m, r, x, 1, y, y)
	a = m.M
	s = ak
	goto w
f:
	if o != 0 {
		goto x
	}
	D = -1
	ap = Fn4469(m)
	a = m.M
	if ap != 0 {
		j = D
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aq, 16965334)
	a = m.M
	j = D
	goto c
x:
	E = Fn2277(m, l0)
	a = m.M
	if E == 0 {
		ar = *(*int32)(unsafe.Add(a, _consts[6]))
		as = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(p))) = as
		at = Fn4454(m, ar, 16940840, p)
		a = m.M
		j = -1
		goto c
	}
	au = Fn2031(m, E, 16839092, o)
	a = m.M
	j = au
	goto c
g:
	ax = Fn2857(m, h)
	a = m.M
	ay = Fn5134(m, l0, ax, h)
	a = m.M
	F = ay
	goto q
r:
	I = 0
	aB = Fn3308(m, G, H, 1, I, I)
	a = m.M
	u = aB
	goto s
}
func Fn6927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, i, l, H, c, n, d, o, I, J, K, e, L, N, p, O int32
	var P, Q, R, S, T, U, q, V, W, X, Y, Z, r, s, j, t int32
	var k, u, v, f, g, w, x, y, z, A, h, B, C, D, E, F int32
	var b int32
	_, _, _ = J, S, Z
	G = m.G0
	i = G - 32
	m.G0 = i
	if l2 == 2 {
		goto d
	}
	l = 2
	H = Fn4626(m, 16820862, l2, l, l)
	a = m.M
	if H != 0 {
		goto d
	}
	b = 0
a:
	m.G0 = i + 32
	return b
d:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	if o == 19619052 {
		goto e
	}
	I = Fn2866(m, o, 19619052)
	a = m.M
	if I != 0 {
		goto e
	}
	J = Fn4492(m)
	a = m.M
	e = 0
i:
	if c != 0 {
		goto j
	}
	p = 0
k:
	if c == 19619644 {
		goto f
	}
	if p != 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	S = Fn4454(m, R, 16831176, i)
	a = m.M
	b = Q
	goto a
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = K
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+64)))
	p = base.B2i32(N != 0)
	goto k
f:
	if d != 0 {
		goto l
	}
	q = 0
m:
	if d == 19619644 {
		goto g
	}
	if q != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = W
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = Fn4454(m, Y, 16831221, i+16)
	a = m.M
	b = X
	goto a
l:
	T = *(*int32)(unsafe.Add(a, uint32(d+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+64)))
	q = base.B2i32(U != 0)
	goto m
g:
	r = e + 12
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		goto n
	}
	j = 19619644
o:
	t = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if t != 0 {
		goto p
	}
	k = 19619644
q:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
r:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
s:
	f = Fn2800(m, j, k)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if c != 19619644 {
		goto t
	}
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x == 0 {
		goto h
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if d != 19619644 {
		goto u
	}
	if h == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		b = f
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C == 0 {
		goto c
	}
	b = f
	goto a
n:
	j = s
	goto o
p:
	k = t
	goto q
h:
	Fn2323(m, g)
	a = m.M
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
	if g == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto b
	}
	goto h
c:
	Fn2323(m, h)
	a = m.M
	b = f
	goto a
u:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
w:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	if h == 0 {
		b = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		b = f
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		b = f
		goto a
	}
	goto c
	goto c
}
func Fn6949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, g, r, Z, k, s, aa, w, ab, ac, ad, ae, af, x, y, z int32
	var t, b, ag, h, A, ah, e, ai, u, B, aj, ak, al, am, an, ao int32
	var C, D, E, F, ap, aq, l, n, G, H, f, I, o, J, K, L int32
	var N, O, P, c, ar, p, Q, R, i, as, q, S, T, U, V, j int32
	var v, W, X, d int32
	_ = an
	Y = m.G0
	g = Y - 16
	m.G0 = g
	r = l0 + 24
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if Z == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if s != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k+52)))
	w = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(k+20)))
	ac = Fn6951(m, aa, w, r, w+12, ab)
	a = m.M
	x = ac
i:
	y = 0
	if x < y {
		d = y
		goto a
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if z == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	t = 0
	b = Fn899(m, z, g+8, 2, t)
	a = m.M
	if b == t {
		d = t
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0+77))))
	if ag == 0 {
		c = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h == 19619644 {
		c = b
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	ah = m.G0
	e = ah - 16
	m.G0 = e
	ai = *(*int32)(unsafe.Add(a, uint32(h+4)))
	u = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if ai != u {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if B == u {
		goto e
	}
	aj = Fn2866(m, B, u)
	a = m.M
	if aj != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	am = *(*int32)(unsafe.Add(a, _consts[4]))
	an = Fn4454(m, am, 17031177, e)
	a = m.M
	f = -1
c:
	m.G0 = e + 16
	if f < 0 {
		j = b
		goto d
	}
	I = l0 + 20
	o = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 1
l:
	*(*int32)(unsafe.Add(a, uint32(I))) = b
	if o == 0 {
		c = b
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		c = b
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		c = b
		goto b
	}
	Fn2323(m, o)
	a = m.M
	c = b
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ar != 0 {
		goto m
	}
	d = c
a:
	m.G0 = g + 16
	return d
h:
	ad = *(*int32)(unsafe.Add(a, uint32(k+52)))
	ae = *(*int32)(unsafe.Add(a, uint32(k+24)))
	af = Fn6951(m, ad, s, r, s+16, ae)
	a = m.M
	x = af
	goto i
d:
	v = 0
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		d = v
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		d = v
		goto a
	}
	Fn2323(m, j)
	a = m.M
	d = v
	goto a
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < N {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
n:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < O {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = O + 1
o:
	P = Fn2800(m, l1, l2)
	a = m.M
	if P != 0 {
		c = P
		goto b
	}
	d = 0
	goto a
k:
	aq = *(*int32)(unsafe.Add(a, uint32(A+28)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	l = 0
	n = Fn920(m, aq, e+8, -2147483646, l)
	a = m.M
	if n != 0 {
		goto p
	}
	f = -1
	goto c
e:
	ao = Fn6926(m, h, 1)
	a = m.M
	if !(0 <= ao) {
		f = -1
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
q:
	D = *(*int32)(unsafe.Add(a, uint32(h+20)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	ap = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(ap+F<<2))) = b
	f = 0
	goto c
p:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		f = l
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		f = l
		goto c
	}
	Fn2323(m, n)
	a = m.M
	f = l
	goto c
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if p == 0 {
		d = c
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
r:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
s:
	i = Fn2800(m, p, c)
	a = m.M
	if i == 0 {
		j = c
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	q = Fn903(m, as, i)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	if q == 0 {
		j = c
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(U <= 1073741823) {
		d = c
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		d = c
		goto a
	}
	Fn2323(m, q)
	a = m.M
	d = c
	goto a
}
func Fn6984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aG, aH, aI, aJ, g, aK, C, D, aL, aM, aN, aO, aP, E, o, p int32
	var F, aQ, d, aR, b, G, H, I, J, aS, aT, q, K, aU, f, aV int32
	var L, N, r, c, O, P, Q, R, aW, S, T, aX, s, U, V, W int32
	var X, Y, Z, aY, aa, ab, aZ, t, ac, ad, ae, h, a0, af, i, a1 int32
	var a2, e, a3, ag, ah, u, ai, j, aj, ak, v, al, w, am, an, ao int32
	var k, ap, a4, aq, a5, x, ar, a6, y, as, at, au, av, z, aw, l int32
	var a7, A, ax, a8, B, ay, a9, az, aA, aB, ba, aC, aD, aE, aF, n int32
	_, _, _, _ = aO, aV, a3, a6
	if l3 != 0 {
		goto k
	}
	if l4 == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if aG == 0 {
		goto e
	}
k:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aI, 16803812)
	a = m.M
	return aH
e:
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aK&2 != 0 {
		goto l
	}
	D = 16893528
m:
	aL = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = Fn4454(m, aN, D, g)
	a = m.M
	E = aM
n:
	m.G0 = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if F == p {
		d = p
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	d = aQ
o:
	aR = *(*int32)(unsafe.Add(a, uint32(E+52)))
	b = Fn4588(m, aR)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = o
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 19619644
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < I {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = I + 1
r:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = J
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 19619644
	Fn4583(m, b)
	a = m.M
	if d == J {
		r = b
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aS != 19611248 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aT == 0 {
		r = b
		goto c
	}
s:
	q = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+20))) = q
	if q == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		f = q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b+20)))
	f = aU
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f+12))) = f + 16
	*(*int64)(unsafe.Add(a, uint32(f+4))) = 17179869184
	c = b
v:
	if c == 0 {
		n = p
		goto b
	}
	O = l0 + 12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = P & -2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		S = P
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	S = aW
w:
	T = c + 12
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	s = aX & -2
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	if V != 0 {
		goto f
	}
	Fn2323(m, s)
	a = m.M
f:
	W = l0 + 16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = X & -2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		aa = X
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	aY = *(*int32)(unsafe.Add(a, uint32(W)))
	aa = aY
x:
	ab = c + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	t = aZ & -2
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto g
	}
	Fn2323(m, t)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ae == 0 {
		goto y
	}
	h = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = c + 20
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	if i == h {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ah = a1
	u = i
	ai = a2
A:
	j = ai + a0
	if j <= ah {
		goto h
	}
	aj = 3
	if j < 9 {
		goto B
	}
	ak = 6
C:
	v = j>>(uint(aj)%32) + j + ak
	if 536870911 < uint32(v) {
		goto i
	}
	al = 1
	if uint32(al) < uint32(v) {
		goto D
	}
	w = al
E:
	am = w << 2
	an = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if an == u+16 {
		goto F
	}
	ao = Fn2581(m, an, am)
	a = m.M
	if ao != 0 {
		x = ao
		goto d
	}
i:
	a6 = Fn4493(m)
	a = m.M
	y = -1
j:
	if y < 0 {
		goto G
	}
	as = l0 + 20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if au < 1 {
		goto H
	}
	av = 0
	z = at
	aw = av
	l = av
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	A = *(*int32)(unsafe.Add(a, uint32(a7+l)))
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		B = z
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ax + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(as)))
	B = a8
J:
	ay = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	*(*int32)(unsafe.Add(a, uint32(a9+l))) = A
	az = 4
	aA = aw + 1
	aB = *(*int32)(unsafe.Add(a, uint32(B+az)))
	if aA < aB {
		z = B
		aw = aA
		l = l + az
		goto I
	}
	aC = aB
	aD = ay
K:
	*(*int32)(unsafe.Add(a, uint32(aD+4))) = aC
y:
	return c
L:
	aP = *(*int32)(unsafe.Add(a, uint32(C+12)))
	E = aP
	goto n
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if C != 0 {
		goto L
	}
	D = 16899772
	goto m
b:
	return n
c:
	c = r
	goto v
a:
	r = 0
	goto c
t:
	aV = Fn4493(m)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
G:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		n = h
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		n = h
		goto b
	}
	Fn2323(m, c)
	a = m.M
	n = h
	goto b
z:
	e = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af))) = e
	if e == 0 {
		a3 = Fn4493(m)
		a = m.M
		y = -1
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = e + 16
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ag
	ah = ag
	u = e
	ai = 0
	goto A
h:
	y = 0
	goto j
B:
	ak = aj
	goto C
D:
	w = v
	goto E
d:
	ar = *(*int32)(unsafe.Add(a, uint32(c+20)))
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = x
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = w
	goto h
F:
	k = Fn2579(m, am)
	a = m.M
	if k == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = a4 << 2
	if aq == 0 {
		x = k
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	base.MemoryCopy(m, k, a5, aq)
	x = k
	goto d
H:
	ba = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aC = au
	aD = ba
	goto K
}
func Fn7275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, am, b, an, Q, ao, ap, aq, ar, n, as, at, au, r, s, av int32
	var R, aw, S, f, t, u, T, v, w, ax, U, ay, g, x, V, az int32
	var aA, aB, aC, aD, aE, y, W, aF, h, aG, z, A, aH, X, aI, i int32
	var B, Y, aJ, aK, aL, aM, aN, aO, C, Z, D, E, aP, j, aQ, F int32
	var G, aR, aa, aS, k, H, ab, aT, aU, aV, aW, aX, aY, I, ac, aZ int32
	var a0, ad, ae, c, a1 int32
	var l, d, af, J, o, K, ag, e, ah, ai, L, aj, N, p, O, ak int64
	var q, al int64
	P = 0
	l = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	if uint32(l2+-1) < 2 {
		goto s
	}
	an = Fn4626(m, 16868649, l2, 1, 2)
	a = m.M
	if an == 0 {
		c = P
		goto a
	}
s:
	Q = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = Fn524(m, ao, b, Q)
	a = m.M
	if ap != 0 {
		c = Q
		goto a
	}
	if l2 < 2 {
		f = 0
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ar = m.G0
	n = ar - 16
	m.G0 = n
	as = Fn1789(m, aq, n+12)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if at == 0 {
		r = as
		goto t
	}
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, au, 16788227)
	a = m.M
	r = -1
t:
	m.G0 = n + 16
	if r != -1 {
		f = r
		goto g
	}
	s = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(av+88)))
	if R == s {
		S = s
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = aw
u:
	if S != 0 {
		c = s
		goto a
	}
	f = -1
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	if 0 < d {
		goto v
	}
	T = 0
	v = u
	w = t
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	ax = Fn7265(m, l0, 1, 3255, b+48, d)
	a = m.M
	if ax < 0 {
		c = T
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ay = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	x = g + 12
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if V&16 == ay {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = az & -17
	Fn4587(m, g)
	a = m.M
x:
	if V&8 == 0 {
		goto h
	}
	aA = Fn4669(m, g)
	a = m.M
	if 0 <= aA {
		goto h
	}
	y = -1
i:
	if y != 0 {
		c = T
		goto a
	}
	W = w - U
	if 0 < W {
		v = v + U
		w = W
		goto w
	}
j:
	ad = 19619644
	ae = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < ae {
		c = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = ae + 1
	c = ad
a:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a1 == 0 {
		goto y
	}
	Fn519(m, b)
	a = m.M
y:
	m.G0 = b + 64
	return c
v:
	aF = m.G0
	h = aF - 16
	m.G0 = h
	aG = Fn9177(m, 19551284, h)
	a = m.M
	if aG != 0 {
		e = 0
		goto b
	}
	af = 9223372036854775807
	J = *(*int64)(unsafe.Add(a, uint32(h)))
	if uint64(J+9223372036) < 18446744073 {
		goto z
	}
	o = J>>63 ^ af
A:
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	K = base.I64_extend_i32_s(z)
	if z < 1 {
		goto B
	}
	if o <= K^9223372036854775807 {
		goto c
	}
	e = af
b:
	if d < 1 {
		goto C
	}
	ah = 9223372036854775807
	if e <= d^ah {
		goto d
	}
	L = ah
k:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	A = 0
	aH = Fn7265(m, l0, 1, 3255, b+48, d)
	a = m.M
	if aH < A {
		c = A
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	B = i + 12
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if Y&16 == aI {
		goto D
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ & -17
	Fn4587(m, i)
	a = m.M
D:
	if Y&8 == 0 {
		goto l
	}
	aK = Fn4669(m, i)
	a = m.M
	if 0 <= aK {
		goto l
	}
	C = -1
m:
	if C != 0 {
		c = A
		goto a
	}
	Z = t - X
	if Z < 1 {
		goto j
	}
	D = u + X
	E = Z
E:
	aP = m.G0
	j = aP - 16
	m.G0 = j
	aQ = Fn9177(m, 19551284, j)
	a = m.M
	if aQ != 0 {
		q = 0
		goto e
	}
	aj = 9223372036854775807
	N = *(*int64)(unsafe.Add(a, uint32(j)))
	if uint64(N+9223372036) < 18446744073 {
		goto F
	}
	p = N>>63 ^ aj
G:
	F = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = base.I64_extend_i32_s(F)
	if F < 1 {
		goto H
	}
	if p <= O^9223372036854775807 {
		goto f
	}
	q = aj
e:
	m.G0 = j + 16
	al = L - q
	if al < 1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	G = 0
	aR = Fn7265(m, l0, 1, 3255, b+48, al)
	a = m.M
	if aR < G {
		c = G
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aS = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	H = k + 12
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab&16 == aS {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aT & -17
	Fn4587(m, k)
	a = m.M
J:
	if ab&8 == 0 {
		goto n
	}
	aU = Fn4669(m, k)
	a = m.M
	if 0 <= aU {
		goto n
	}
	I = -1
o:
	if I != 0 {
		c = G
		goto a
	}
	ac = E - aa
	if ac <= 0 {
		goto j
	}
	D = D + aa
	E = ac
	goto E
h:
	aB = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aC = Fn5362(m)
	a = m.M
	if aC == 0 {
		goto p
	}
	aD = Fn5336(m)
	a = m.M
	if aB != aD {
		goto p
	}
	aE = Fn7546(m, g)
	a = m.M
	if !(0 <= aE) {
		y = -1
		goto i
	}
p:
	y = 0
	goto i
z:
	o = J * 1000000000
	goto A
c:
	e = o + K
	goto b
B:
	if z == 0 {
		goto c
	}
	ag = int64(-9223372036854775807 - 1)
	if o < ag-K {
		e = ag
		goto b
	}
	goto c
d:
	L = e + d
	goto k
C:
	if d == 0 {
		goto d
	}
	ai = int64(-9223372036854775807 - 1)
	if e < ai-d {
		L = ai
		goto k
	}
	goto d
l:
	aL = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aM = Fn5362(m)
	a = m.M
	if aM == 0 {
		goto q
	}
	aN = Fn5336(m)
	a = m.M
	if aL != aN {
		goto q
	}
	aO = Fn7546(m, i)
	a = m.M
	if !(0 <= aO) {
		C = -1
		goto m
	}
q:
	C = 0
	goto m
I:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[159]))
	Fn4467(m, a0, 16784465)
	a = m.M
	c = aZ
	goto a
F:
	p = N * 1000000000
	goto G
f:
	q = p + O
	goto e
H:
	if F == 0 {
		goto f
	}
	ak = int64(-9223372036854775807 - 1)
	if p < ak-O {
		q = ak
		goto e
	}
	goto f
n:
	aV = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aW = Fn5362(m)
	a = m.M
	if aW == 0 {
		goto r
	}
	aX = Fn5336(m)
	a = m.M
	if aV != aX {
		goto r
	}
	aY = Fn7546(m, k)
	a = m.M
	if !(0 <= aY) {
		I = -1
		goto o
	}
r:
	I = 0
	goto o
}
func Fn7318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, V, h, l, W, aV, n, aW, x, aX, X, Y, y, Z, aa, aY int32
	var z, aZ, ab, a0, a1, a2, a3, A, o, ac, b, a4, p, B, C, ad int32
	var ae, af, D, ag, a5, ah, E, F, G, q, H, I, ai, aj, ak, J int32
	var al, a6, am, K, L, e, an, ao, a7, ap, a8, a9, aq, ar, ba, bb int32
	var as, bc, at, au, av, N, bd, be, O, bf, aw, bg, bh, ax, ay, az int32
	var bi, P, aA, Q, aB, r, aC, aD, R, aE, i, bj, aF, aG, aH, j int32
	var f, S, aI, aJ, bk, s, T, aK, aL, t, bl, k, u, aM, bm, bn int32
	var bo, g, bp, bq, br, bs, bt, bu, bv, v, aN, aO, c, aP, aQ, bw int32
	var bx, by, aR, w, U, aS, aT, d int32
	_, _ = a3, bu
	aU = m.G0
	V = 16
	h = aU - V
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	W = 19886096
	aV = m.G0
	n = aV - V
	m.G0 = n
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if aW&2 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l+448)))
	if x == 0 {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x+44)))
	if aX == W {
		A = x
		goto j
	}
s:
	X = *(*int32)(unsafe.Add(a, uint32(l+172)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if Y < 2 {
		goto i
	}
	y = X + 20
	Z = Y + -1
t:
	aa = *(*int32)(unsafe.Add(a, uint32(y)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aa+85))))
	if aY&2 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(aa+448)))
	if z == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z+44)))
	if aZ == W {
		A = z
		goto j
	}
k:
	ab = Z + -1
	if ab != 0 {
		y = y + 4
		Z = ab
		goto t
	}
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	a3 = Fn4454(m, a2, 16899538, n)
	a = m.M
	A = a1
j:
	m.G0 = n + 16
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ac = 12
	b = *(*int32)(unsafe.Add(a, uint32(A+ac)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+ac)))
	if o == a4 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if o == p {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if B != 0 {
		goto u
	}
	C = o
v:
	if C != p {
		goto w
	}
	F = 1
l:
	if F != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if G == q {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if H != 0 {
		goto x
	}
	I = G
y:
	if I != q {
		goto z
	}
	L = 1
m:
	if L == 0 {
		goto b
	}
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if e == 0 {
		goto b
	}
	if e != l0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1+48))) = 0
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
	ar = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ar == ba {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if ar != bb {
		goto C
	}
B:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	as = h + 12
	bc = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	switch bc + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+48)))
	Fn4467(m, bf, 16985990)
	a = m.M
	f = -1
c:
	switch f + 1 {
	case 0:
		goto n
	case 1:
		goto F
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = Fn7308(m, b, l0, s)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		d = T
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		d = T
		goto a
	}
	Fn2323(m, s)
	a = m.M
	d = T
a:
	m.G0 = h + 16
	return d
g:
	F = E
	goto l
u:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if af < 1 {
		E = ae
		goto g
	}
	D = B + 16
	ag = af
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a5 == p {
		goto H
	}
	ah = ag + -1
	if ah == 0 {
		E = ae
		goto g
	}
	D = D + 4
	ag = ah
	goto G
I:
	E = base.B2i32(p == 19638760)
	goto g
w:
	ad = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if ad != 0 {
		C = ad
		goto v
	}
	goto I
H:
	F = 1
	goto l
h:
	L = K
	goto m
x:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if ak < 1 {
		K = aj
		goto h
	}
	J = H + 16
	al = ak
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a6 == q {
		goto K
	}
	am = al + -1
	if am == 0 {
		K = aj
		goto h
	}
	J = J + 4
	al = am
	goto J
L:
	K = base.B2i32(q == 19638760)
	goto h
z:
	ai = *(*int32)(unsafe.Add(a, uint32(I+128)))
	if ai != 0 {
		I = ai
		goto y
	}
	goto L
K:
	L = 1
	goto m
A:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+57))))
	if a7 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ap == 19634640 {
		goto o
	}
	a8 = Fn2866(m, ap, 19634640)
	a = m.M
	if a8 != 0 {
		goto o
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	aq = -1
M:
	if aq < 0 {
		d = 0
		goto a
	}
	goto b
o:
	a9 = Fn2689(m, e, l0)
	a = m.M
	aq = a9
	goto M
n:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = by + 88
	w = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bx
	U = Fn7308(m, b, l0, w)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		d = U
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		d = U
		goto a
	}
	Fn2323(m, w)
	a = m.M
	d = U
	goto a
C:
	t = 0
	bl = m.G0
	k = bl - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == t {
		goto N
	}
	g = Fn2348(m, l1, 16791945)
	a = m.M
	if g != 0 {
		goto O
	}
	c = 0
d:
	m.G0 = k + 16
	if c == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto p
	}
	Fn2323(m, c)
	a = m.M
p:
	bw = Fn7308(m, b, l0, 0)
	a = m.M
	d = bw
	goto a
F:
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ
	if aJ != 0 {
		goto q
	}
	Fn2323(m, S)
	a = m.M
q:
	bk = Fn7308(m, b, l0, 0)
	a = m.M
	d = bk
	goto a
e:
	f = j
	goto c
r:
	bj = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Fn4462(m, bj, i)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF <= 1073741823 {
		goto P
	}
	f = -1
	goto c
E:
	aw = l1 + 58
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	bh = bg & 254
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bh)
	ax = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if ax == 0 {
		goto Q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if ay != 0 {
		goto R
	}
	az = 19619644
S:
	bi = Fn1182(m, ax, az)
	a = m.M
	if 0 <= bi {
		goto T
	}
	f = -1
	goto c
D:
	at = l1 + 44
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au != 0 {
		*(*int32)(unsafe.Add(a, uint32(at))) = 0
		i = au
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+44)))
	N = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if N == 0 {
		goto U
	}
	if N != 19619644 {
		goto V
	}
U:
	bd = Fn888(m, av)
	a = m.M
	O = bd
W:
	if O != 0 {
		i = O
		goto r
	}
	f = -1
	goto c
V:
	be = Fn903(m, av, N)
	a = m.M
	O = be
	goto W
Q:
	R = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aE + 1
X:
	*(*int32)(unsafe.Add(a, uint32(as))) = R
	j = 0
	goto e
T:
	P = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(as))) = P
	Q = 1
	aB = l1 + 28
	r = *(*int32)(unsafe.Add(a, uint32(aB)))
	if r == 0 {
		j = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		j = Q
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		j = Q
		goto e
	}
	Fn2323(m, r)
	a = m.M
	f = 1
	goto c
R:
	az = ay
	goto S
P:
	aG = -1
	aH = aF + aG
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		j = aG
		goto e
	}
	Fn2323(m, i)
	a = m.M
	f = -1
	goto c
N:
	aM = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if aM == 0 {
		goto Z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if bm != 0 {
		c = 0
		goto d
	}
Z:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, u, bo, 16896653)
	a = m.M
	c = bn
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	bp = Fn2373(m, g)
	a = m.M
	if bp != 0 {
		goto aa
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	br = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	bu = Fn4459(m, u, bt, 16904163, k)
	a = m.M
	v = bs
ab:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		c = v
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		c = v
		goto d
	}
	Fn2323(m, g)
	a = m.M
	c = v
	goto d
aa:
	bv = Fn910(m, u, g, t, t)
	a = m.M
	v = bv
	goto ab
}
func Fn7364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, b int32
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+76)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+68)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+72)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+64)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = Fn2065(m, l0, l1, l2)
	a = m.M
	b = J
a:
	return b
}
func Fn7546(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, e, Q, o, t, f, u, R, S, v, T, w, c, j, k, x int32
	var U, y, g, z, V, W, A, X, Y, p, Z, aa, ab, B, q, C int32
	var h, ac, i, D, E, r, F, G, H, s, ad, b, l, ae, af, ag int32
	var d, n, I, J, K, L, N, O int32
	_ = aa
	P = m.G0
	e = P - 32
	m.G0 = e
	Q = *(*int32)(unsafe.Add(a, _consts[160]))
	if Q == 0 {
		goto l
	}
	o = 0
	*(*int32)(unsafe.Add(a, _consts[160])) = o
	t = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if t == o {
		c = o
		goto c
	}
	f = t
m:
	u = int32(*(*int8)(unsafe.Add(a, uint32(f+38))))
	if 2 < u {
		goto h
	}
	if u != 1 {
		goto n
	}
	c = f
c:
	j = 19666360
	k = 1
o:
	x = j + -4
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if U == 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == y {
		goto d
	}
	if g == 19619644 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[161]))
	if z == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if V != 19610276 {
		goto i
	}
	W = Fn2344(m, g, z, 2)
	a = m.M
	if W == 1 {
		goto d
	}
i:
	A = *(*int32)(unsafe.Add(a, _consts[162]))
	if A == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if X != 19610276 {
		goto e
	}
	Y = Fn2344(m, g, A, 2)
	a = m.M
	if Y != 1 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	p = 0
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	aa = Fn4454(m, Z, 16855062, e)
	a = m.M
	ab = m.G0
	B = 16
	q = ab - B
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	Fn4472(m, 16844093, p, p)
	a = m.M
	m.G0 = q + B
a:
	N = k + 1
	if N != 65 {
		j = j + 8
		k = N
		goto o
	}
l:
	O = 0
p:
	m.G0 = e + 32
	return O
f:
	*(*int32)(unsafe.Add(a, _consts[160])) = 1
	O = -1
	goto p
q:
	c = 0
	goto c
h:
	w = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if w != 0 {
		f = w
		goto m
	}
	goto q
n:
	R = *(*int32)(unsafe.Add(a, uint32(f+28)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	v = S & -2
	T = *(*int32)(unsafe.Add(a, uint32(v+120)))
	if uint32(R) < uint32(v+T<<1+128) {
		goto h
	}
	c = f
	goto c
e:
	if c != 0 {
		goto r
	}
	r = 19619644
j:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	F = 17017967
	G = 16
	H = e + G
	s = 0
	ad = m.G0
	b = ad - G
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	l = Fn5126(m, F, s)
	a = m.M
	if l < s {
		d = s
		goto g
	}
	if l != 0 {
		goto s
	}
	d = 19619644
g:
	m.G0 = b + 16
	if d == 0 {
		goto f
	}
	n = Fn900(m, l0, g, d, 0)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto k
	}
	Fn2323(m, d)
	a = m.M
k:
	if n == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto a
	}
	Fn2323(m, n)
	a = m.M
	goto a
r:
	C = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if C != 0 {
		r = C
		goto j
	}
	h = Fn4477(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	i = Fn1510(m, ac&-2)
	a = m.M
	if i != 0 {
		goto t
	}
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto b
	}
	Fn2323(m, h)
	a = m.M
u:
	if i == 0 {
		goto f
	}
	r = i
	goto j
b:
	goto u
t:
	Fn4456(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+24))) = i
	*(*int32)(unsafe.Add(a, uint32(i+12))) = c
	goto b
s:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l == 1 {
		af = Fn5127(m, b+8, b+4)
		a = m.M
		d = af
		goto g
	}
	ag = Fn5128(m, b+8, b+4, 0, l)
	a = m.M
	d = ag
	goto g
}
func Fn7591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, b, ar, D, as, at, au, t, av, E, aw, ax, F, G, H, ay int32
	var I, az, aA, aB, p, J, K, L, N, u, g, O, P, Q, R, v int32
	var h, S, T, U, V, w, i, W, X, Y, Z, x, c, d, j, e int32
	var aa, f, aC, ab, aD, aE, q, k, r, s, aF, ac, aG, aH, y, ad int32
	var aI, ae, aJ, l, aK, aL, n, z, aM, aN, aO, af, aP, aQ, ag, ah int32
	var aR, aS, A, ai, aj, ak, al, aT, am, aU, B, o, aV, an, ao, ap int32
	var C int32
	aq = m.G0
	b = aq - 48
	m.G0 = b
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	D = 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar<<(uint(D)%32) | as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	t = 16
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0+t))))
	E = au*l2 + av
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	aw = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	F = aw*l2 + ax
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	I = 20
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0+I))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	aB = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	p = ay<<(uint(D)%32) | az<<(uint(t)%32) | aA + aB*l2
	if uint32(p) < 1000000 {
		u = p
		g = F
		goto i
	}
	J = 1000000
	K = base.I32_div_s(p, J)
	L = K*-1000000 + p
	N = L >> 31
	u = N&J + L
	g = K + F + N
i:
	if uint32(g) < 60 {
		v = g
		h = G
		goto j
	}
	O = 60
	P = base.I32_div_s(g, O)
	Q = P*-60 + g
	R = Q >> 31
	v = R&O + Q
	h = P + G + R
j:
	if uint32(h) < 60 {
		w = h
		i = H
		goto k
	}
	S = 60
	T = base.I32_div_s(h, S)
	U = T*-60 + h
	V = U >> 31
	w = V&S + U
	i = T + H + V
k:
	if uint32(i) < 24 {
		x = i
		goto l
	}
	W = 24
	X = base.I32_div_s(i, W)
	Y = X*-24 + i
	Z = Y >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + E + Z
	x = Z&W + Y
l:
	c = b + 44
	d = b + 40
	j = b + 36
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = e & 3
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 2 {
		goto c
	}
	if aa != 0 {
		goto c
	}
	aC = base.I32_rem_u_s(e, int32(400))
	ab = 29
	aD = base.I32_rem_u_s(e, int32(100))
	if aD != 0 {
		q = ab
		goto d
	}
	if aC == 0 {
		q = ab
		goto d
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[163])))
	q = aE
d:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k < 1 {
		goto m
	}
	if k <= q {
		goto a
	}
m:
	if k != 0 {
		goto n
	}
	r = f + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if r < 1 {
		goto o
	}
	if r != 2 {
		goto e
	}
	if s&3 != 0 {
		goto e
	}
	aF = base.I32_rem_u_s(s, int32(400))
	ac = 29
	aG = base.I32_rem_u_s(s, int32(100))
	if aG != 0 {
		y = ac
		goto f
	}
	if aF == 0 {
		y = ac
		goto f
	}
e:
	aH = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[163])))
	y = aH
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = y
a:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(aP+-1) < 9999 {
		ag = 0
		goto p
	}
q:
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aQ, 16906739)
	a = m.M
	ag = -1
p:
	ah = ag
r:
	if ah < 0 {
		C = 0
		goto g
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aR != 0 {
		goto s
	}
	A = 19619644
t:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if al != 19900044 {
		goto u
	}
	aT = Fn7580(m, ak, aj, ai, x, w, v, u, A, 0, 19900044)
	a = m.M
	C = aT
g:
	m.G0 = b + 48
	return C
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 12
	*(*int32)(unsafe.Add(a, uint32(j))) = 31
	goto a
n:
	if k != q+1 {
		goto v
	}
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f + ad
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if aI < 13 {
		goto a
	}
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + ae
	goto a
v:
	l = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[164])))
	if f < 3 {
		n = l
		goto b
	}
	if aa != 0 {
		n = l
		goto b
	}
	aK = base.I32_rem_u_s(e, int32(100))
	if aK == 0 {
		goto w
	}
	n = l + 1
b:
	z = e + -1
	aM = base.I32_div_s(z, int32(4))
	aN = base.I32_div_s(z, int32(-100))
	aO = base.I32_div_s(z, int32(400))
	af = e*365 + aM + aN + aO + k + n
	if uint32(af+-3652425) < 4291315237 {
		goto q
	}
	Fn7598(m, af+-365, c, d, j)
	a = m.M
	ah = 0
	goto r
w:
	aL = base.I32_rem_u_s(e, int32(400))
	if aL != 0 {
		n = l
		goto b
	}
	n = l + 1
	goto b
s:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	A = aS
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = A
	*(*int32)(unsafe.Add(a, uint32(b+24))) = u
	*(*int32)(unsafe.Add(a, uint32(b+20))) = v
	am = 16
	*(*int32)(unsafe.Add(a, uint32(b+am))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	aU = m.G0
	B = aU - am
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b
	o = Fn5130(m, 16963165, b)
	a = m.M
	if o != 0 {
		goto x
	}
	ap = 0
y:
	m.G0 = B + 16
	C = ap
	goto g
x:
	aV = Fn901(m, al, o, 0)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto h
	}
	Fn2323(m, o)
	a = m.M
h:
	ap = aV
	goto y
}
func Fn7619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, H, n, o, I, J, K, p, L, aw, N, q, r, s, O, t int32
	var u, P, Q, R, v, S, ax, T, w, x, y, b, e, U, V, z int32
	var ay, f, W, az, X, Y, Z, aA, aa, aB, aC, aD, aE, aF, k, ab int32
	var ac, ad, ae, af, ag, A, ah, B, C, ai, aj, ak, D, al, aG, am int32
	var E, F, aH, aI, aJ, h, i, j, an, ao, ap, c, aq, ar, G, as int32
	var at, d, au, av, g int32
	_ = aF
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 19897088 {
		goto o
	}
	H = 19897088
	n = *(*int32)(unsafe.Add(a, uint32(l+172)))
	if n != 0 {
		goto p
	}
	o = l
q:
	if o != H {
		goto r
	}
	r = 1
h:
	if r == 0 {
		goto c
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if s == 19897088 {
		goto s
	}
	O = 19897088
	t = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if t != 0 {
		goto t
	}
	u = s
u:
	if u != O {
		goto v
	}
	x = 1
i:
	if x == 0 {
		goto w
	}
s:
	y = 0
	b = Fn7609(m, l0)
	a = m.M
	if b == y {
		g = y
		goto b
	}
	e = Fn7609(m, l1)
	a = m.M
	if e != 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		g = y
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	z = 0
	if V == z {
		af = b
		ag = z
		goto j
	}
	g = z
b:
	return g
c:
	au = 19620436
	av = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < av {
		g = au
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = av + 1
	g = au
	goto b
d:
	r = q
	goto h
p:
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if K < 1 {
		q = J
		goto d
	}
	p = n + 16
	L = K
y:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if aw == H {
		goto z
	}
	N = L + -1
	if N == 0 {
		q = J
		goto d
	}
	p = p + 4
	L = N
	goto y
A:
	q = 0
	goto d
r:
	I = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if I != 0 {
		o = I
		goto q
	}
	goto A
z:
	r = 1
	goto h
a:
	if d != 19620436 {
		g = d
		goto b
	}
	goto c
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A == 19603868 {
		goto B
	}
	ah = 19603868
	B = *(*int32)(unsafe.Add(a, uint32(A+172)))
	if B != 0 {
		goto C
	}
	C = A
D:
	if C != ah {
		goto E
	}
	F = 1
k:
	if F == 0 {
		goto F
	}
B:
	aH = Fn7610(m, l0, l1, 1)
	a = m.M
	d = aH
	goto a
e:
	x = w
	goto i
t:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if R < 1 {
		w = Q
		goto e
	}
	v = t + 16
	S = R
G:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if ax == O {
		goto H
	}
	T = S + -1
	if T == 0 {
		w = Q
		goto e
	}
	v = v + 4
	S = T
	goto G
I:
	w = 0
	goto e
v:
	P = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if P != 0 {
		u = P
		goto u
	}
	goto I
H:
	x = 1
	goto i
j:
	Fn2323(m, af)
	a = m.M
	d = ag
	goto a
x:
	ay = m.G0
	f = ay - 16
	m.G0 = f
	W = Fn540(m, b, e, 120)
	a = m.M
	if W != 19620436 {
		k = W
		goto J
	}
	az = 0
	X = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, _consts[23])) = Y
	if Y != 0 {
		goto l
	}
	Fn2323(m, 19620436)
	a = m.M
l:
	Z = 4
	aA = *(*int32)(unsafe.Add(a, uint32(e+Z)))
	aa = 12
	aB = *(*int32)(unsafe.Add(a, uint32(aA+aa)))
	aC = *(*int32)(unsafe.Add(a, uint32(b+Z)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+aa)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 16984865
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	aF = Fn4454(m, aE, 17025835, f)
	a = m.M
	k = az
J:
	m.G0 = f + 16
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto m
	}
	Fn2323(m, b)
	a = m.M
m:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		d = k
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		d = k
		goto a
	}
	af = e
	ag = k
	goto j
F:
	aI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+87))))
	if aJ&1 == 0 {
		goto c
	}
	h = Fn7609(m, l0)
	a = m.M
	if h != 0 {
		goto K
	}
	return 0
f:
	F = E
	goto k
C:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if ak < 1 {
		E = aj
		goto f
	}
	D = B + 16
	al = ak
L:
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if aG == ah {
		goto M
	}
	am = al + -1
	if am == 0 {
		E = aj
		goto f
	}
	D = D + 4
	al = am
	goto L
N:
	E = 0
	goto f
E:
	ai = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if ai != 0 {
		C = ai
		goto D
	}
	goto N
M:
	F = 1
	goto k
K:
	i = Fn1854(m, h, l1)
	a = m.M
	if i != 0 {
		goto O
	}
	c = 0
g:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto n
	}
	Fn2323(m, h)
	a = m.M
n:
	if c != 0 {
		goto P
	}
	return 0
O:
	j = *(*int32)(unsafe.Add(a, uint32(i+16)))
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 1
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		c = j
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		c = j
		goto g
	}
	Fn2323(m, i)
	a = m.M
	c = j
	goto g
P:
	G = Fn7606(m, c, 19897088)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = G
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		d = G
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = G
	goto a
}
func Fn7657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, q, V, e, r, c, s, W, t, X, Y, u, Z, aa, v int32
	var w, ab, ac, x, ad, ae, y, z, d, af, A, B, ag, ah, C, D int32
	var E, f, g, F, G, H, I, h, J, K, L, N, O, P, Q, R int32
	var S, n, o, p, ai, i, aj, ak, al, T, am, j, an, ao, ap, aq int32
	var k, ar, as, at, l int32
	_, _, _, _, _ = aa, ae, ak, ao, as
	U = m.G0
	b = U - 80
	m.G0 = b
	q = 16793667
	V = m.G0
	e = V - 48
	m.G0 = e
	r = 19619644
	if l2 == r {
		d = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l3
	c = Fn913(m, l2, q, 16963679, e+32)
	a = m.M
	if c != 19619644 {
		goto i
	}
	d = c
a:
	m.G0 = e + 48
	if d != 0 {
		goto j
	}
	l = -1
b:
	m.G0 = b + 80
	return l
j:
	if d != 19619644 {
		goto k
	}
	af = 0
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, _consts[16])) = B
	if B != 0 {
		goto d
	}
	Fn2323(m, 19619644)
	a = m.M
d:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
	l = af
	goto b
i:
	if c == 0 {
		d = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if s == 19897088 {
		goto l
	}
	W = Fn2866(m, s, 19897088)
	a = m.M
	if W == 0 {
		goto m
	}
l:
	t = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if t != -1 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if X == 0 {
		goto o
	}
	d = c
	goto a
e:
	Fn2323(m, c)
	a = m.M
	d = 0
	goto a
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	x = 0
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = Fn4454(m, ad, 17024634, e+16)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		d = x
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		d = x
		goto a
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	u = 0
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = Fn4454(m, Z, 16958723, e)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		d = u
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w == 0 {
		goto e
	}
	d = u
	goto a
n:
	if uint32(t+-1) <= 4294967293 {
		goto f
	}
	d = c
	goto a
o:
	Y = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if Y < 1 {
		goto f
	}
	d = c
	goto a
k:
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah <= -1 {
		goto p
	}
	f = d
	g = 43
q:
	F = *(*int32)(unsafe.Add(a, uint32(f+16)))
	G = *(*int32)(unsafe.Add(a, uint32(f+20)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	h = 60
	J = base.I32_div_s(F, h)
	K = -60
	L = J*K + F
	N = 31
	O = L >> (uint(N) % 32)
	P = O + J
	Q = base.I32_div_s(P, h)
	R = Q*K + P
	S = R >> (uint(N) % 32)
	n = S&h + R
	o = S + Q
	p = O&h + L
	if G == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+72))) = G
	*(*int32)(unsafe.Add(a, uint32(b+68))) = p
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	ai = m.G0
	i = ai - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b + 48
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = Fn9516(m, l0, 100, 16932831, aj)
	a = m.M
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+99))) = uint8(al)
	m.G0 = i + 16
c:
	l = 0
	goto b
s:
	l = -1
	goto b
p:
	C = Fn7614(m, d)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	if C == 0 {
		goto s
	}
	f = C
	g = 45
	goto q
r:
	if p != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+36))) = p
		*(*int32)(unsafe.Add(a, uint32(b+32))) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
		T = 16
		am = m.G0
		j = am - T
		m.G0 = j
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = b + T
		an = *(*int32)(unsafe.Add(a, uint32(j)+12))
		ao = Fn9516(m, l0, 100, 16933023, an)
		a = m.M
		ap = 0
		*(*uint8)(unsafe.Add(a, uint32(l0+99))) = uint8(ap)
		m.G0 = j + 16
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aq = m.G0
	k = aq - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	as = Fn9516(m, l0, 100, 16933042, ar)
	a = m.M
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+99))) = uint8(at)
	m.G0 = k + 16
	goto c
	goto c
}
func Fn7704(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var as, b, at, K, L, t, au, u, v, w, N, B, C, D, av, aw int32
	var i, O, ax, ay, j, E, P, az, aA, Q, aB, R, aC, S, aD, c int32
	var aE, x, T, aF, aG, aH, aI, U, k, V, aJ, aK, l, F, W, aL int32
	var aM, aN, d, aO, y, X, aP, aQ, aR, aS, Y, n, Z, aT, aU, o int32
	var G, aa, aV, aW, g, aX, ab, aY, H, p, ac, q, r, aZ, ad, ae int32
	var af, I, a0, e, f, ag, ah, ai, aj, s, h int32
	var ak, al, J, am, an, a1, a2, a3, ao, z, ap, aq, a4, a5, a6, ar int64
	var A int64
	_, _, _ = aw, aG, aQ
	as = m.G0
	b = as - 96
	m.G0 = b
	at = m.T0[l1].(func(*base.Module, int64, int32) int32)(m, l2, b+48)
	a = m.M
	if at == 0 {
		goto m
	}
	h = 0
a:
	m.G0 = b + 96
	return h
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	L = 59
	if K < L {
		goto n
	}
	t = L
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+64))
	u = au + 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w = v + 1900
	N = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l1 != 3519 {
		g = N
		goto b
	}
	if l4 != 19619644 {
		g = N
		goto b
	}
	if 4294957296 < uint32(v+-8100) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	aw = Fn4454(m, av, 16933465, b+32)
	a = m.M
q:
	Q = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if R == Q {
		S = Q
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = aC
r:
	if S == 0 {
		goto s
	}
	h = 0
	goto a
n:
	t = K
	goto o
b:
	if l0 != 19900044 {
		goto t
	}
	aX = Fn7580(m, w, u, D, C, B, t, l3, l4, g, 19900044)
	a = m.M
	h = aX
	goto a
h:
	am = l2 + 62135596800
	aD = m.G0
	c = aD - 64
	m.G0 = c
	an = -1
	aE = Fn5457(m, am+-62135683200, c+16)
	a = m.M
	if aE != 0 {
		z = an
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+36))
	T = x + 1900
	if 4294957296 < uint32(x+-8100) {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = Fn4454(m, aF, 16933465, c)
	a = m.M
	z = an
i:
	m.G0 = c + 64
	if z != -1 {
		goto v
	}
	h = 0
	goto a
p:
	i = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[164])))
	if u < 3 {
		j = i
		goto c
	}
	if v&3 != 0 {
		j = i
		goto c
	}
	O = w & 65535
	ax = base.I32_rem_u_s(O, int32(100))
	if ax == 0 {
		goto w
	}
	j = i + 1
c:
	E = v + 1899
	P = E & 65535
	az = base.I32_div_u_s(P, int32(100))
	aA = base.I32_div_u_s(P, int32(400))
	ak = 60
	al = ((base.I64_extend_i32_s(D+E*365+int32(uint32(E)>>2)-az+aA+j)*24+base.I64_extend_i32_s(C))*ak+base.I64_extend_i32_s(B))*ak + base.I64_extend_i32_s(t)
	if al != -1 {
		J = al
		goto h
	}
	goto q
w:
	ay = base.I32_rem_u_s(O, int32(400))
	if ay != 0 {
		j = i
		goto c
	}
	j = i + 1
	goto c
s:
	J = -1
	goto h
v:
	ap = J - z
	if 86399 < ap {
		g = 0
		goto b
	}
	aN = m.G0
	d = aN - 64
	m.G0 = d
	aq = -1
	aO = Fn5457(m, am+ap+-62135683200, d+16)
	a = m.M
	if aO != 0 {
		A = aq
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+36))
	X = y + 1900
	if 4294957296 < uint32(y+-8100) {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	aP = *(*int32)(unsafe.Add(a, _consts[3]))
	aQ = Fn4454(m, aP, 16933465, d)
	a = m.M
	A = aq
j:
	m.G0 = d + 64
	if A != -1 {
		goto y
	}
	h = 0
	goto a
u:
	a1 = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	a2 = int64(*(*int32)(unsafe.Add(a, uint32(c)+20)))
	a3 = int64(*(*int32)(unsafe.Add(a, uint32(c)+24)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	U = aI + 1
	k = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[164])))
	if U < 3 {
		l = k
		goto d
	}
	if x&3 != 0 {
		l = k
		goto d
	}
	V = T & 65535
	aJ = base.I32_rem_u_s(V, int32(100))
	if aJ == 0 {
		goto z
	}
	l = k + 1
d:
	F = x + 1899
	W = F & 65535
	aL = base.I32_div_u_s(W, int32(100))
	aM = base.I32_div_u_s(W, int32(400))
	ao = 60
	z = ((base.I64_extend_i32_s(F*365+aH+int32(uint32(F)>>2)-aL+aM+l)*24+a3)*ao+a2)*ao + a1
	goto i
z:
	aK = base.I32_rem_u_s(V, int32(400))
	if aK != 0 {
		l = k
		goto d
	}
	l = k + 1
	goto d
y:
	g = base.B2i32(A == J)
	goto b
x:
	a4 = int64(*(*int32)(unsafe.Add(a, uint32(d)+16)))
	a5 = int64(*(*int32)(unsafe.Add(a, uint32(d)+20)))
	a6 = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Y = aS + 1
	n = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[164])))
	if Y < 3 {
		o = n
		goto e
	}
	if y&3 != 0 {
		o = n
		goto e
	}
	Z = X & 65535
	aT = base.I32_rem_u_s(Z, int32(100))
	if aT == 0 {
		goto A
	}
	o = n + 1
e:
	G = y + 1899
	aa = G & 65535
	aV = base.I32_div_u_s(aa, int32(100))
	aW = base.I32_div_u_s(aa, int32(400))
	ar = 60
	A = ((base.I64_extend_i32_s(G*365+aR+int32(uint32(G)>>2)-aV+aW+o)*24+a6)*ar+a5)*ar + a4
	goto j
A:
	aU = base.I32_rem_u_s(Z, int32(400))
	if aU != 0 {
		o = n
		goto e
	}
	o = n + 1
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = t
	ab = 16
	*(*int32)(unsafe.Add(a, uint32(b+ab))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	aY = m.G0
	H = aY - ab
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b
	p = Fn5130(m, 16963165, b)
	a = m.M
	if p != 0 {
		goto B
	}
	s = 0
f:
	m.G0 = H + 16
	h = s
	goto a
B:
	if g != 0 {
		goto C
	}
	I = 0
D:
	a0 = Fn901(m, l0, p, I)
	a = m.M
	e = I
	f = a0
g:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto k
	}
	Fn2323(m, p)
	a = m.M
k:
	if e == 0 {
		s = f
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		s = f
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		s = f
		goto f
	}
	Fn2323(m, e)
	a = m.M
	s = f
	goto f
C:
	ac = 0
	q = Fn1927(m)
	a = m.M
	if q == 0 {
		e = 0
		f = ac
		goto g
	}
	r = Fn1784(m, g)
	a = m.M
	if r == 0 {
		e = q
		f = ac
		goto g
	}
	aZ = Fn2031(m, q, 16921998, r)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto l
	}
	Fn2323(m, r)
	a = m.M
l:
	af = 0
	if aZ < af {
		e = q
		f = af
		goto g
	}
	I = q
	goto D
}
func Fn7710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, aA, r, i, K, h, L, N, s, O, t, u, P, Q, R int32
	var v, S, aB, T, w, x, y, aC, aD, aE, d, aF, aG, aH, U, aI int32
	var j, V, W, z, X, A, B, Y, Z, aa, C, ab, aJ, ac, D, E int32
	var F, aK, aL, aM, e, aN, aO, aP, ad, aQ, c, ae, aR, aS, q, af int32
	var aT, ag, ah, aU, ai, aV, G, aW, aX, aj, H, ak, al, am, an, ao int32
	var ap, aY, aq, aZ, I, k, ar, l, n, a0, as, at, au, J, a1, f int32
	var g, av, aw, ax, ay, o, p int32
	_, _ = aI, aQ
	az = m.G0
	b = az - 48
	m.G0 = b
	if l3 == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	r = aA + l2
f:
	i = 0
	K = Fn4625(m, l1, l2, i, l3, 19900440, 2, 3, i, i, b+36)
	a = m.M
	if K == i {
		p = i
		goto a
	}
	h = K
	L = r
o:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if s == 19897952 {
		j = N
		goto g
	}
	O = 19897952
	t = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if t != 0 {
		goto p
	}
	u = s
q:
	if u != O {
		goto r
	}
	x = 1
h:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 0 {
		j = y
		goto g
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[165]))
	aE = m.G0
	d = aE - 16
	m.G0 = d
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	if y != 19619644 {
		goto s
	}
	U = 16896318
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17028186
	*(*int32)(unsafe.Add(a, uint32(d))) = 16896980
	aI = Fn4454(m, aF, 16823403, d)
	a = m.M
	m.G0 = d + 16
	p = aC
a:
	m.G0 = b + 48
	return p
n:
	if l1 == 0 {
		r = l2
		goto f
	}
	if l2&-2 != 2 {
		r = l2
		goto f
	}
	h = l1
	L = l2
	goto o
g:
	V = 4
	W = *(*int32)(unsafe.Add(a, uint32(h+V)))
	z = *(*int32)(unsafe.Add(a, uint32(W+V)))
	if z == 19898828 {
		c = W
		goto i
	}
	X = 19898828
	A = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if A != 0 {
		goto u
	}
	B = z
v:
	if B != X {
		goto w
	}
	E = 1
j:
	F = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if E != 0 {
		c = F
		goto i
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[166]))
	aM = m.G0
	e = aM - 16
	m.G0 = e
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	if F != 19619644 {
		goto x
	}
	ad = 16896318
y:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17028305
	*(*int32)(unsafe.Add(a, uint32(e))) = 16896980
	aQ = Fn4454(m, aN, 16823403, e)
	a = m.M
	m.G0 = e + 16
	p = aK
	goto a
c:
	x = w
	goto h
p:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if R < 1 {
		w = Q
		goto c
	}
	v = t + 16
	S = R
z:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if aB == O {
		goto A
	}
	T = S + -1
	if T == 0 {
		w = Q
		goto c
	}
	v = v + 4
	S = T
	goto z
B:
	w = 0
	goto c
r:
	P = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if P != 0 {
		u = P
		goto q
	}
	goto B
A:
	x = 1
	goto h
s:
	aG = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	U = aH
	goto t
i:
	if L == 2 {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ae != 0 {
		q = ae
		goto k
	}
C:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if aR != 0 {
		goto D
	}
	q = 19619644
k:
	af = 13
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j+af))))
	ag = 8
	ah = 14
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j+ah))))
	ai = aT<<(uint(ag)%32) | aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	G = 16
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+G))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	aj = aV<<(uint(ag)%32) | aW<<(uint(G)%32) | aX
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+19))))
	ak = 15
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+ak))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+ah))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+af))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j+G))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j+ak))))
	if l0 != 19900044 {
		goto E
	}
	aY = Fn7580(m, ai, ap, ao, an, am, al, aj, q, H, 19900044)
	a = m.M
	p = aY
	goto a
d:
	E = D
	goto j
u:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if aa < 1 {
		D = Z
		goto d
	}
	C = A + 16
	ab = aa
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ == X {
		goto G
	}
	ac = ab + -1
	if ac == 0 {
		D = Z
		goto d
	}
	C = C + 4
	ab = ac
	goto F
H:
	D = 0
	goto d
w:
	Y = *(*int32)(unsafe.Add(a, uint32(B+128)))
	if Y != 0 {
		B = Y
		goto v
	}
	goto H
G:
	E = 1
	goto j
x:
	aO = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	ad = aP
	goto y
D:
	aS = *(*int32)(unsafe.Add(a, uint32(c+20)))
	q = aS
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = q
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aj
	*(*int32)(unsafe.Add(a, uint32(b+20))) = al
	aq = 16
	*(*int32)(unsafe.Add(a, uint32(b+aq))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aZ = m.G0
	I = aZ - aq
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b
	k = Fn5130(m, 16963165, b)
	a = m.M
	if k != 0 {
		goto I
	}
	o = 0
b:
	m.G0 = I + 16
	p = o
	goto a
I:
	if H != 0 {
		goto J
	}
	J = 0
K:
	a1 = Fn901(m, l0, k, J)
	a = m.M
	f = J
	g = a1
e:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto l
	}
	Fn2323(m, k)
	a = m.M
l:
	if f == 0 {
		o = g
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		o = g
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		o = g
		goto b
	}
	Fn2323(m, f)
	a = m.M
	o = g
	goto b
J:
	ar = 0
	l = Fn1927(m)
	a = m.M
	if l == 0 {
		f = 0
		g = ar
		goto e
	}
	n = Fn1784(m, H)
	a = m.M
	if n == 0 {
		f = l
		g = ar
		goto e
	}
	a0 = Fn2031(m, l, 16921998, n)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto m
	}
	Fn2323(m, n)
	a = m.M
m:
	au = 0
	if a0 < au {
		f = l
		g = au
		goto e
	}
	J = l
	goto K
}
func Fn7945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ao, h, f, F, G, ap, g, s, aq, ar, as, at, au, av, aw, t int32
	var ax, l, u, H, I, J, K, ay, v, az, aA, aB, n, o, aC, aD int32
	var i, aE, L, p, w, N, O, x, q, y, j, z, P, b, aF, k int32
	var aG, aH, Q, R, e, S, aI, T, A, aJ, U, V, W, X, aK, Y int32
	var aL, Z, B, aa, ab, C, D, aM, ac, ad, ae, af, aN, aO, ag, ah int32
	var ai, aj, c int32
	var aP, d, ak, al, E, am, aQ, an, r int64
	_, _, _ = aA, aE, aO
	ao = m.G0
	h = ao - 16
	m.G0 = h
	if l2 == 0 {
		goto e
	}
	if 1 < uint32(l3) {
		goto e
	}
	if l4 == 0 {
		G = l2
		goto h
	}
e:
	f = 0
	F = Fn4625(m, l2, l3, f, l4, 19906136, f, 1, f, f, h+12)
	a = m.M
	if F == f {
		c = f
		goto a
	}
	G = F
h:
	if 1 <= l3 {
		goto i
	}
	g = 19619644
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < s {
		goto k
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ar, 16902160)
	a = m.M
	c = aq
a:
	m.G0 = h + 16
	return c
i:
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	g = ap
	goto j
k:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if as&4 == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(l1+448)))
		au = *(*int32)(unsafe.Add(a, uint32(at+12)))
		av = *(*int32)(unsafe.Add(a, uint32(au+4)))
		*(*int32)(unsafe.Add(a, uint32(h))) = 16877087
		aw = Fn4454(m, av, 16834061, h)
		a = m.M
		c = aw
		goto a
	}
	if g != 19619644 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, t)
	a = m.M
	ax = m.G0
	l = ax - 16
	m.G0 = l
	u = Fn9212(m, s, l+8)
	a = m.M
	if u == 0 {
		goto m
	}
	if u == 76 {
		goto n
	}
	H = u
o:
	*(*int32)(unsafe.Add(a, _consts[11])) = H
	d = -1
p:
	m.G0 = l + 16
	if t != 0 {
		goto q
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = m.G0
	k = aF - 16
	m.G0 = k
	if b != 0 {
		goto r
	}
	Fn4503(m, 16937622, 1591)
	a = m.M
	r = -1
f:
	m.G0 = k + 16
	X = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if Y == X {
		Z = X
		goto s
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aL
s:
	if Z == 0 {
		goto t
	}
	B = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		c = B
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		c = B
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = B
	goto a
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		b = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	b = g
	goto c
m:
	aP = *(*int64)(unsafe.Add(a, uint32(l)+8))
	d = aP
	goto p
n:
	H = 70
	goto o
u:
	I = l0 + 12
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J&32 == 0 {
		goto v
	}
	if -1 < d {
		goto w
	}
	K = 0
x:
	ay = J&207 | K
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ay)
v:
	if -1 < d {
		goto y
	}
	v = 0
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	aA = Fn4495(m, az, v, v)
	a = m.M
	z = v
z:
	if z != 0 {
		b = z
		goto c
	}
	c = 0
	goto a
q:
	Fn5299(m, t)
	a = m.M
	goto u
w:
	K = 16
	goto x
y:
	if 1029 < uint64(d+5) {
		goto A
	}
	j = base.I32_wrap_i64(d)<<4 + 19674560
b:
	z = j
	goto z
A:
	if 2147483646 < uint64(d+1073741823) {
		goto B
	}
	aB = 0
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	if o == aB {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156]))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157]))) = aD + -1
	Fn2386(m, o)
	a = m.M
	p = o
D:
	w = base.I32_wrap_i64(d)
	N = w >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = w ^ N - N
	O = 8
	*(*int32)(unsafe.Add(a, uint32(p+O))) = int32(uint32(w)>>30)&2 | O
	j = p
	goto b
B:
	ak = d >> 63
	al = d ^ ak - ak
	if uint64(al) < 1152921504606846976 {
		goto E
	}
	x = 3
F:
	q = Fn1781(m, x)
	a = m.M
	if q != 0 {
		goto G
	}
	j = 0
	goto b
C:
	i = Fn2589(m, 16)
	a = m.M
	if i == 0 {
		aE = Fn4493(m)
		a = m.M
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19610276
	L = *(*int32)(unsafe.Add(a, _consts[158]))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = L + 1
H:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	p = i
	goto D
G:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = x<<3 | base.I32_wrap_i64(int64(uint64(d)>>62))&2
	y = q + 12
	E = al
I:
	*(*int32)(unsafe.Add(a, uint32(y))) = base.I32_wrap_i64(E) & 1073741823
	am = int64(uint64(E) >> 30)
	if am != 0 {
		y = y + 4
		E = am
		goto I
	}
	j = q
	goto b
E:
	x = 2
	goto F
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+84)))
	Q = aH & 16777216
	if Q != 0 {
		e = b
		goto g
	}
	R = Fn509(m, b)
	a = m.M
	if R != 0 {
		e = R
		goto g
	}
	r = -1
	goto f
g:
	S = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(S) {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_s(aI * (1 - S&3))
	U = 0
K:
	if Q != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if U != 0 {
		goto L
	}
	an = aQ
M:
	r = an
	goto f
J:
	T = 8
	A = 1
	aJ = Fn1805(m, e, k+T, T, A, A, A)
	a = m.M
	U = int32(uint32(aJ) >> 31)
	goto K
L:
	an = -1
	goto M
t:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, D)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = aM
	if 0 <= r {
		goto N
	}
	ad = 28
O:
	*(*int32)(unsafe.Add(a, _consts[11])) = ad
	ae = -1
P:
	if D != 0 {
		goto Q
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ac = Fn9202(m, s, r)
	a = m.M
	if ac != 0 {
		ad = ac
		goto O
	}
	ae = 0
	goto P
R:
	if ae == 0 {
		goto S
	}
	af = 0
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	aO = Fn4495(m, aN, af, af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		c = C
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		c = C
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = C
	goto a
Q:
	Fn5299(m, D)
	a = m.M
	goto R
S:
	ai = l0 + 16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 0 {
		goto T
	}
	Fn2582(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
T:
	c = b
	goto a
}
func Fn7986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, d, F, G, ao, ap, H, aq, ar, as, at, au, av, aw, ax, ay int32
	var p, az, aA, i, aB, w, aC, aD, aE, j, aF, f, aG, aH, aI, I int32
	var J, aJ, K, x, L, y, N, aK, aL, O, P, aM, aN, g, b, aO int32
	var q, r, aP, aQ, n, aR, Q, s, R, S, k, aS, T, U, z, A int32
	var V, e, W, X, l, Y, aT, aU, aV, aW, aX, aY, aZ, a0, t, a1 int32
	var Z, aa, ab, ac, a2, B, C, ad, a3, u, ae, af, a4, ag, o, ah int32
	var a5, ai, a6, aj, a7, a8, h, ak, a9, ba, bb, bc, bd, v, al, D int32
	var be, bf, bg, bh, E, am, c int32
	_, _, _, _, _ = av, aR, aS, aX, bd
	an = m.G0
	d = an - 48
	m.G0 = d
	F = 4
	G = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if ao&F == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 2 < ap {
		goto n
	}
m:
	H = 12
	aq = *(*int32)(unsafe.Add(a, uint32(G+H)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+H)))
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = Fn4454(m, au, 16826659, d)
	a = m.M
	c = at
a:
	m.G0 = d + 48
	return c
n:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if !(aw < 1) {
		ax = 0
		ay = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, ay, 16923658)
		a = m.M
		c = ax
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	p = 0
	az = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aA = m.G0
	i = aA - 48
	m.G0 = i
	aB = Fn524(m, az, i+4, 8)
	a = m.M
	if p <= aB {
		goto o
	}
	b = -1
p:
	m.G0 = i + 48
	if b < 0 {
		c = p
		goto a
	}
	if 1029 < uint32(b+5) {
		goto q
	}
	e = b<<4 + 19674560
c:
	if e == 0 {
		c = p
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	Y = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if aT&1 != 0 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aU
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[4]))
	aX = Fn4454(m, aW, 16825387, d+16)
	a = m.M
	c = aV
	goto a
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if w != 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aC, 16996673)
	a = m.M
	g = -1
b:
	Fn519(m, i+4)
	a = m.M
	b = g
	goto p
s:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if !(aD < 1) {
		aE = *(*int32)(unsafe.Add(a, _consts[39]))
		Fn4467(m, aE, 16923658)
		a = m.M
		g = -1
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j == 0 {
		g = 0
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = aF + j
	aG = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if uint32(f) <= uint32(aG) {
		goto t
	}
	aH = Fn7984(m, l0, f)
	a = m.M
	if !(0 <= aH) {
		g = -1
		goto b
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	L = l0 + 16
	y = *(*int32)(unsafe.Add(a, uint32(L)))
	if x <= y {
		O = x
		P = K
		goto u
	}
	N = x - y
	if N == 0 {
		goto v
	}
	base.MemoryFill(m, K+y+16, int32(0), N)
v:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = aK
	P = aL
u:
	if j == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	base.MemoryCopy(m, P+O+16, aM, j)
w:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
	aN = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(f) <= uint32(aN) {
		g = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f
	g = j
	goto b
t:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if aI == 1 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(I) < uint32(f) {
		goto x
	}
	J = I
y:
	aJ = Fn7988(m, l0, J)
	a = m.M
	if 0 <= aJ {
		goto g
	}
	g = -1
	goto b
x:
	J = f
	goto y
q:
	if 2147483646 < uint32(b+1073741823) {
		goto z
	}
	aO = 0
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156])))
	if r == aO {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[156]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157]))) = aQ + -1
	Fn2386(m, r)
	a = m.M
	s = r
B:
	R = b >> 31
	*(*int32)(unsafe.Add(a, uint32(s+12))) = b ^ R - R
	S = 8
	*(*int32)(unsafe.Add(a, uint32(s+S))) = int32(uint32(b)>>30)&2 | S
	e = s
	goto c
z:
	k = Fn2589(m, 20)
	a = m.M
	if k != 0 {
		goto C
	}
	aS = Fn4493(m)
	a = m.M
	e = 0
	goto c
A:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		aR = Fn4493(m)
		a = m.M
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19610276
	Q = *(*int32)(unsafe.Add(a, _consts[158]))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = Q + 1
D:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	s = n
	goto B
C:
	T = b >> 31
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	U = *(*int32)(unsafe.Add(a, _consts[158]))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[158])) = U + 1
E:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = int32(uint32(b)>>30)&2 | 16
	z = k + 12
	A = b ^ T - T
F:
	*(*int32)(unsafe.Add(a, uint32(z))) = A & 1073741823
	V = int32(uint32(A) >> 30)
	if V != 0 {
		z = z + 4
		A = V
		goto F
	}
	e = k
	goto c
r:
	if l != 0 {
		goto G
	}
	Fn4503(m, 16937622, 714)
	a = m.M
h:
	ag = -1
H:
	o = ag
i:
	if o != -1 {
		goto I
	}
	ah = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if ai == ah {
		aj = ah
		goto J
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = a6
J:
	if aj == 0 {
		goto j
	}
	c = p
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = o
	h = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if h == 19619644 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h+4)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if a9&32 != 0 {
		goto L
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ba
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[4]))
	bd = Fn4454(m, bc, 16830504, d+32)
	a = m.M
	c = bb
	goto a
j:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, a8, 16885048)
	a = m.M
	c = a7
	goto a
I:
	if -1 < o {
		goto K
	}
	goto j
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+87))))
	if aZ&1 == 0 {
		a0 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, a0, 16928100)
		a = m.M
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if !(15 < uint32(t)) {
		a1 = *(*int32)(unsafe.Add(a, uint32(l+12)))
		o = a1 * (1 - t&3)
		goto i
	}
	Z = 3
	aa = int32(uint32(t) >> (uint(Z) % 32))
	ab = t & Z
	ac = aa<<2 + l
	a2 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	B = a2
	C = ac + 4
	ad = aa + -1
M:
	if 3 < uint32(B) {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	u = a3 | B<<30
	ae = ad + -1
	if 0 < ae {
		B = u
		C = C + -4
		ad = ae
		goto M
	}
	if u < 0 {
		goto N
	}
	o = u * (1 - ab)
	goto i
e:
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a4, 16800745)
	a = m.M
	goto h
N:
	if uint32(ab) < 2 {
		goto e
	}
	af = -2147483648
	if u == af {
		ag = af
		goto H
	}
	goto e
d:
	c = 19619644
	goto a
L:
	v = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if v == 0 {
		goto O
	}
	al = 0
	if v == al {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if h == 0 {
		goto P
	}
	be = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if be&536870912 != 0 {
		goto Q
	}
P:
	if D == 19614240 {
		goto R
	}
	bf = Fn2866(m, D, 19614240)
	a = m.M
	if bf == 0 {
		goto k
	}
R:
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bg, 16789825)
	a = m.M
	E = -1
l:
	if 0 <= E {
		goto d
	}
	c = al
	goto a
O:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = am + 1
S:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = h
	goto d
Q:
	bh = Fn1983(m, v, h, 1, 0)
	a = m.M
	E = bh
	goto l
k:
	Fn4503(m, 16937485, 4369)
	a = m.M
	E = -1
	goto l
}
func Fn8047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, c, P, i, Q, aQ, j, aR, z, aS, R, S, A, T, U, aT int32
	var B, aU, V, aV, aW, aX, aY, C, W, aZ, X, Y, a0, a1, a2, k int32
	var Z, a3, a4, a5, a6, a7, l, D, a8, a9, aa, ab, ac, ba, d, bb int32
	var bc, bd, n, be, ad, ae, af, ag, bf, E, F, ah, bg, o, ai, aj int32
	var bh, ak, p, al, am, an, ao, bi, ap, bj, aq, q, r, ar, bk, s int32
	var bl, G, bm, as, at, H, au, av, bn, I, bo, aw, bp, bq, br, bs int32
	var J, ax, t, u, bt, v, e, ay, az, bu, aA, aB, aC, f, w, bv int32
	var x, g, aD, aE, bw, aF, aG, aH, h, bx, K, aI, by, L, bz, aJ int32
	var bA, bB, aK, N, bC, aL, aM, y, aN, O, aO, b int32
	_, _, _ = aY, a7, bs
	aP = m.G0
	c = aP - 32
	m.G0 = c
	P = l0 + 4
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 19904408
	aQ = m.G0
	j = aQ - 16
	m.G0 = j
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(i+85))))
	if aR&2 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(i+448)))
	if z == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z+44)))
	if aS == Q {
		C = z
		goto h
	}
u:
	R = *(*int32)(unsafe.Add(a, uint32(i+172)))
	S = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if S < 2 {
		goto g
	}
	A = R + 20
	T = S + -1
v:
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(U+85))))
	if aT&2 == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(U+448)))
	if B == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if aU == Q {
		C = B
		goto h
	}
i:
	V = T + -1
	if V != 0 {
		A = A + 4
		T = V
		goto v
	}
g:
	aV = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	aY = Fn4454(m, aX, 16899538, j)
	a = m.M
	C = aW
h:
	m.G0 = j + 16
	W = *(*int32)(unsafe.Add(a, uint32(P)))
	aZ = *(*int32)(unsafe.Add(a, uint32(C+12)))
	X = *(*int32)(unsafe.Add(a, uint32(aZ+24)))
	if W == X {
		goto w
	}
	if l2 == 0 {
		goto d
	}
	Y = 156
	a0 = *(*int32)(unsafe.Add(a, uint32(W+Y)))
	a1 = *(*int32)(unsafe.Add(a, uint32(X+Y)))
	if a0 == a1 {
		goto j
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if D&-2 == 2 {
		aa = D
		goto k
	}
	a8 = Fn4626(m, 16840396, D, 2, 3)
	a = m.M
	if a8 != 0 {
		goto x
	}
	b = -1
a:
	m.G0 = c + 32
	return b
j:
	a2 = m.G0
	k = a2 - 16
	m.G0 = k
	Z = 1
	if l2 == 0 {
		l = Z
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if a3 == 19611248 {
		goto y
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	l = 0
e:
	m.G0 = k + 16
	if l != 0 {
		goto d
	}
	b = -1
	goto a
w:
	if l2 == 0 {
		goto d
	}
	goto j
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if a4 == 0 {
		l = Z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 16840396
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[4]))
	a7 = Fn4454(m, a6, 16804505, k)
	a = m.M
	l = a5
	goto e
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aa < 3 {
		q = 131072
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	d = Fn509(m, ba)
	a = m.M
	if d == 0 {
		goto z
	}
	if d != 0 {
		goto A
	}
	Fn4503(m, 16937622, 714)
	a = m.M
m:
	ak = -1
B:
	p = ak
n:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto o
	}
	Fn2323(m, d)
	a = m.M
o:
	if p != -1 {
		q = p
		goto l
	}
z:
	an = -1
	ao = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(bi+88)))
	if ap == ao {
		aq = ao
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bj
C:
	if aq != 0 {
		b = an
		goto a
	}
	q = an
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = 19904408
	bk = m.G0
	s = bk - 16
	m.G0 = s
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if bl&2 == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+448)))
	if G == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G+44)))
	if bm == ar {
		J = G
		goto q
	}
D:
	as = *(*int32)(unsafe.Add(a, uint32(r+172)))
	at = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if at < 2 {
		goto p
	}
	H = as + 20
	au = at + -1
E:
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(av+85))))
	if bn&2 == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(av+448)))
	if I == 0 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(I+44)))
	if bo == ar {
		J = I
		goto q
	}
r:
	aw = au + -1
	if aw != 0 {
		H = H + 4
		au = aw
		goto E
	}
p:
	bp = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	bs = Fn4454(m, br, 16899538, s)
	a = m.M
	J = bq
q:
	m.G0 = s + 16
	ax = 12
	t = *(*int32)(unsafe.Add(a, uint32(J+ax)))
	u = 0
	bt = m.G0
	v = bt - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ac
	e = Fn920(m, 19719576, v+ax, -2147483647, u)
	a = m.M
	if e == u {
		f = u
		goto b
	}
	if e == 19571608 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto s
	}
	Fn2323(m, e)
	a = m.M
s:
	bu = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Fn4467(m, bu, 16996857)
	a = m.M
	f = u
b:
	m.G0 = v + 16
	if f != 0 {
		goto G
	}
	b = -1
	goto a
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aa = a9
	goto k
A:
	bb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+87))))
	if bc&1 == 0 {
		bd = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, bd, 16928100)
		a = m.M
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(n)) {
		be = *(*int32)(unsafe.Add(a, uint32(d+12)))
		p = be * (1 - n&3)
		goto n
	}
	ad = 3
	ae = int32(uint32(n) >> (uint(ad) % 32))
	af = n & ad
	ag = ae<<2 + d
	bf = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	E = bf
	F = ag + 4
	ah = ae + -1
H:
	if 3 < uint32(E) {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	o = bg | E<<30
	ai = ah + -1
	if 0 < ai {
		E = o
		F = F + -4
		ah = ai
		goto H
	}
	if o < 0 {
		goto I
	}
	p = o * (1 - af)
	goto n
f:
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bh, 16800745)
	a = m.M
	goto m
I:
	if uint32(af) < 2 {
		goto f
	}
	aj = -2147483648
	if o == aj {
		ak = aj
		goto B
	}
	goto f
G:
	w = 0
	bv = m.G0
	x = bv - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ab
	g = Fn920(m, 19724220, x+12, -2147483647, w)
	a = m.M
	if g == w {
		h = w
		goto c
	}
	if g == 19571608 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto t
	}
	Fn2323(m, g)
	a = m.M
t:
	bw = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Fn4467(m, bw, 16996793)
	a = m.M
	h = w
c:
	m.G0 = x + 16
	if h != 0 {
		goto K
	}
	b = -1
	goto a
F:
	aA = *(*int32)(unsafe.Add(a, _consts[167]))
	if !(aA <= 1073741823) {
		f = 19571608
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, _consts[167])) = aB
	if aB != 0 {
		f = 19571608
		goto b
	}
	aC = 19571608
	Fn2323(m, aC)
	a = m.M
	f = aC
	goto b
K:
	bx = *(*int32)(unsafe.Add(a, uint32(t+32)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ac
	K = 16
	aI = c + K
	by = m.G0
	L = by - K
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aI
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = Fn910(m, bz, bx, 16866109, aI)
	a = m.M
	m.G0 = L + K
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aJ
	if aJ != 0 {
		goto L
	}
	b = -1
	goto a
J:
	aF = *(*int32)(unsafe.Add(a, _consts[167]))
	if !(aF <= 1073741823) {
		h = 19571608
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, _consts[167])) = aG
	if aG != 0 {
		h = 19571608
		goto c
	}
	aH = 19571608
	Fn2323(m, aH)
	a = m.M
	h = aH
	goto c
L:
	bA = *(*int32)(unsafe.Add(a, uint32(t+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	bB = m.G0
	aK = 16
	N = bB - aK
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = c
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = Fn910(m, bC, bA, 16866109, c)
	a = m.M
	m.G0 = N + aK
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aL
	if aL != 0 {
		b = 0
		goto a
	}
	aM = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(aM)))
	if y == 0 {
		b = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		b = -1
		goto a
	}
	O = -1
	aO = aN + O
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		b = O
		goto a
	}
	Fn2323(m, y)
	a = m.M
	b = O
	goto a
}
func Fn8060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, E, e, aV, o, F, G, H, Q, I, R, c, aW, b, aX, aY int32
	var aZ, p, a0, S, T, U, V, a1, J, K, W, a2, q, X, Y, a3 int32
	var Z, r, aa, ab, ac, ad, a4, ae, a5, af, f, s, t, ag, a6, u int32
	var a7, L, a8, ah, ai, N, aj, ak, a9, O, ba, al, bb, bc, bd, be int32
	var P, am, g, v, bf, w, h, an, ao, bg, ap, aq, ar, i, x, bh int32
	var y, j, as, at, bi, au, av, aw, k, z, bj, A, l, ax, ay, bk int32
	var az, aA, aB, n, aC, aD, B, aE, aF, aG, bl, aH, aI, bm, aJ, aK int32
	var bn, aL, aM, aN, bo, bp, aO, C, aP, aQ, D, bq, br, bs, bt, aR int32
	var d int32
	var bu, aS, aT int64
	_, _ = be, bn
	aU = m.G0
	E = aU - 16
	m.G0 = E
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	F = l1 + 16
	G = aV + e
h:
	H = 0
	Q = Fn4625(m, F, e, l2, H, 19909760, 1, 2, H, H, E+8)
	a = m.M
	if Q != 0 {
		I = Q
		R = G
		goto i
	}
	d = -1
a:
	m.G0 = E + 16
	return d
i:
	c = *(*int32)(unsafe.Add(a, uint32(I)))
	if R == 1 {
		f = 131072
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I+4)))
	b = Fn509(m, aW)
	a = m.M
	if b == 0 {
		goto u
	}
	if b != 0 {
		goto v
	}
	Fn4503(m, 16937622, 714)
	a = m.M
k:
	Z = -1
w:
	r = Z
l:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto m
	}
	Fn2323(m, b)
	a = m.M
m:
	if r != -1 {
		f = r
		goto j
	}
u:
	ac = -1
	ad = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if ae == ad {
		af = ad
		goto x
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = a5
x:
	if af != 0 {
		d = ac
		goto a
	}
	f = ac
j:
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	s = -1
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = 19904408
	a6 = m.G0
	u = a6 - 16
	m.G0 = u
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+85))))
	if a7&2 == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(t+448)))
	if L == 0 {
		goto y
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(L+44)))
	if a8 == ag {
		P = L
		goto o
	}
y:
	ah = *(*int32)(unsafe.Add(a, uint32(t+172)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if ai < 2 {
		goto n
	}
	N = ah + 20
	aj = ai + -1
z:
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak+85))))
	if a9&2 == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(ak+448)))
	if O == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O+44)))
	if ba == ag {
		P = O
		goto o
	}
p:
	al = aj + -1
	if al != 0 {
		N = N + 4
		aj = al
		goto z
	}
n:
	bb = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[4]))
	be = Fn4454(m, bd, 16899538, u)
	a = m.M
	P = bc
o:
	m.G0 = u + 16
	am = 12
	g = *(*int32)(unsafe.Add(a, uint32(P+am)))
	v = 0
	bf = m.G0
	w = bf - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	h = Fn920(m, 19720720, w+am, -2147483647, v)
	a = m.M
	if h == v {
		i = v
		goto b
	}
	if h == 19571608 {
		goto A
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto q
	}
	Fn2323(m, h)
	a = m.M
q:
	bg = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Fn4467(m, bg, 16996825)
	a = m.M
	i = v
b:
	m.G0 = w + 16
	if i == 0 {
		d = s
		goto a
	}
	x = 0
	bh = m.G0
	y = bh - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	j = Fn920(m, 19719576, y+12, -2147483647, x)
	a = m.M
	if j == x {
		k = x
		goto c
	}
	if j == 19571608 {
		goto B
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto r
	}
	Fn2323(m, j)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Fn4467(m, bi, 16996857)
	a = m.M
	k = x
c:
	m.G0 = y + 16
	if k == 0 {
		d = s
		goto a
	}
	z = 0
	bj = m.G0
	A = bj - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	l = Fn920(m, 19724220, A+12, -2147483647, z)
	a = m.M
	if l == z {
		n = z
		goto d
	}
	if l == 19571608 {
		goto C
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto s
	}
	Fn2323(m, l)
	a = m.M
s:
	bk = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Fn4467(m, bk, 16996793)
	a = m.M
	n = z
d:
	m.G0 = A + 16
	if n == 0 {
		d = s
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
D:
	aD = l0 + 8
	B = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = c
	if B == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aF
	if aF != 0 {
		goto e
	}
	Fn2323(m, B)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = f
	aG = 0
	if aG < f {
		goto E
	}
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bl, 16884299)
	a = m.M
	D = -1
f:
	if D < 0 {
		d = s
		goto a
	}
	aS = -1
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = aS
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = aT
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = aS
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = aT
	bq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	br = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if bq != br {
		aR = aG
		goto F
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(g+48)))
	aR = base.B2i32(bs == bt)
F:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = aR
	d = 0
	goto a
t:
	o = l1 + 16
	if o == 0 {
		F = o
		G = e
		goto h
	}
	if 2 <= uint32(e+-1) {
		F = o
		G = e
		goto h
	}
	I = o
	R = e
	goto i
v:
	aX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if aY&1 == 0 {
		aZ = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, aZ, 16928100)
		a = m.M
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(p)) {
		a0 = *(*int32)(unsafe.Add(a, uint32(b+12)))
		r = a0 * (1 - p&3)
		goto l
	}
	S = 3
	T = int32(uint32(p) >> (uint(S) % 32))
	U = p & S
	V = T<<2 + b
	a1 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	J = a1
	K = V + 4
	W = T + -1
G:
	if 3 < uint32(J) {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	q = a2 | J<<30
	X = W + -1
	if 0 < X {
		J = q
		K = K + -4
		W = X
		goto G
	}
	if q < 0 {
		goto H
	}
	r = q * (1 - U)
	goto l
g:
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a3, 16800745)
	a = m.M
	goto k
H:
	if uint32(U) < 2 {
		goto g
	}
	Y = -2147483648
	if q == Y {
		Z = Y
		goto w
	}
	goto g
A:
	ap = *(*int32)(unsafe.Add(a, _consts[167]))
	if !(ap <= 1073741823) {
		i = 19571608
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, _consts[167])) = aq
	if aq != 0 {
		i = 19571608
		goto b
	}
	ar = 19571608
	Fn2323(m, ar)
	a = m.M
	i = ar
	goto b
B:
	au = *(*int32)(unsafe.Add(a, _consts[167]))
	if !(au <= 1073741823) {
		k = 19571608
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, _consts[167])) = av
	if av != 0 {
		k = 19571608
		goto c
	}
	aw = 19571608
	Fn2323(m, aw)
	a = m.M
	k = aw
	goto c
C:
	az = *(*int32)(unsafe.Add(a, _consts[167]))
	if !(az <= 1073741823) {
		n = 19571608
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, _consts[167])) = aA
	if aA != 0 {
		n = 19571608
		goto d
	}
	aB = 19571608
	Fn2323(m, aB)
	a = m.M
	n = aB
	goto d
E:
	aH = l0 + 48
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == 0 {
		aJ = f
		goto I
	}
	Fn2582(m, aI)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	aJ = bm
I:
	aK = Fn2579(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH))) = aK
	if aK == 0 {
		bn = Fn4493(m)
		a = m.M
		D = -1
		goto f
	}
	aL = l0 + 96
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == 0 {
		goto J
	}
	Fn5712(m, aM)
	a = m.M
J:
	aN = Fn5711(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN
	if aN == 0 {
		bo = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4467(m, bo, 16872276)
		a = m.M
		D = -1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	aO = bp + -1
	C = aO
K:
	aP = 1
	if C&aP != 0 {
		C = C >> (uint(aP) % 32)
		goto K
	}
	if C != 0 {
		goto L
	}
	aQ = aO
M:
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = aQ
	bu = Fn8033(m, l0)
	a = m.M
	if bu != -1 {
		goto N
	}
	Fn4479(m)
	a = m.M
N:
	D = 0
	goto f
L:
	aQ = 0
	goto M
}
func Fn8273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, aj, x, e, ak, al, am, c, an, ao, ap, y, aq, l, ar, as int32
	var z, at, f, g, r, au, av, A, B, h, C, D, b, E, aw, s int32
	var F, G, H, i, n, ax, j, ay, az, aA, o, aB, I, J, K, L int32
	var aC, t, u, N, aD, p, O, P, aE, Q, k, R, aF, S, aG, T int32
	var U, V, W, aH, d, aI, X, aJ, aK, Y, aL, Z, v, aa, q, aM int32
	var ab, ac, ad, ae, af, aN, ag, aO, aP, ah, ai int32
	_ = aq
	if l2 == 2 {
		goto j
	}
	w = 2
	aj = Fn4626(m, 16890917, l2, w, w)
	a = m.M
	if aj == 0 {
		goto a
	}
j:
	x = 4
	e = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	ak = *(*int32)(unsafe.Add(a, uint32(e+x)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&2 != 0 {
		goto k
	}
	am = m.G0
	c = am - 16
	m.G0 = c
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	if e != 19619644 {
		goto l
	}
	y = 16896318
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16785353
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(c))) = 16890917
	aq = Fn4454(m, an, 16823403, c)
	a = m.M
	m.G0 = c + 16
	return 0
a:
	return 0
k:
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if l < 1 {
		goto n
	}
	if l&1 != 0 {
		goto o
	}
n:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, as, 16890909)
	a = m.M
	return ar
l:
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	y = ap
	goto m
o:
	z = 12
	at = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	f = *(*int32)(unsafe.Add(a, uint32(at+z)))
	g = int32(uint32(l) >> 1)
	if -1 < g {
		goto p
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	b = 0
q:
	if b == 0 {
		goto a
	}
	E = 12
	*(*int32)(unsafe.Add(a, uint32(b+E))) = l
	aw = *(*int32)(unsafe.Add(a, uint32(e+E)))
	s = *(*int32)(unsafe.Add(a, uint32(aw)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	if g == 0 {
		goto c
	}
	G = e + 12
	H = 0
	i = H
	n = H
s:
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	j = *(*int32)(unsafe.Add(a, uint32(ax+i+4)))
	if j != 0 {
		goto t
	}
	Fn4503(m, 16937622, 714)
	a = m.M
d:
	Q = -1
u:
	k = Q
e:
	if k != -1 {
		goto v
	}
	R = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if S == R {
		T = R
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = aG
w:
	if T == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V == 0 {
		goto g
	}
	goto a
p:
	r = 0
	au = *(*int32)(unsafe.Add(a, uint32(f+16)))
	av = *(*int32)(unsafe.Add(a, uint32(f+20)))
	A = 3
	B = *(*int32)(unsafe.Add(a, uint32(f+84)))
	h = Fn4589(m, (au+av*g+A)&-4, (int32(uint32(B)>>14)&1+base.B2i32(B&24 != r))<<(uint(A)%32))
	a = m.M
	if h == r {
		D = r
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = f
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
y:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = g
	D = h
x:
	b = D
	goto q
g:
	Fn2323(m, b)
	a = m.M
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	aP = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aP, 16890909)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		goto a
	}
	goto g
c:
	q = b + -8
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if aM == 0 {
		goto z
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto c
v:
	if k < 0 {
		goto f
	}
	W = b + i
	*(*int32)(unsafe.Add(a, uint32(W+20))) = k
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	d = *(*int32)(unsafe.Add(a, uint32(aH+i+8)))
	aI = *(*int32)(unsafe.Add(a, uint32(d+4)))
	X = *(*int32)(unsafe.Add(a, uint32(aI+84)))
	if X&268435456 == 0 {
		goto B
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aJ == 0 {
		goto C
	}
B:
	if X&134217728 == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aK != 0 {
		goto h
	}
C:
	Y = b + 12
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aL + -1
	v = 0
i:
	*(*int32)(unsafe.Add(a, uint32(W+24))) = v
	aa = n + 1
	if g != aa {
		i = i + 8
		n = aa
		goto s
	}
	goto A
t:
	ay = *(*int32)(unsafe.Add(a, uint32(j+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&1 == 0 {
		aA = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, aA, 16928100)
		a = m.M
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if !(15 < uint32(o)) {
		aB = *(*int32)(unsafe.Add(a, uint32(j+12)))
		k = aB * (1 - o&3)
		goto e
	}
	I = 3
	J = int32(uint32(o) >> (uint(I) % 32))
	K = o & I
	L = J<<2 + j
	aC = *(*int32)(unsafe.Add(a, uint32(L+8)))
	t = aC
	u = L + 4
	N = J + -1
D:
	if 3 < uint32(t) {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	p = aD | t<<30
	O = N + -1
	if 0 < O {
		t = p
		u = u + -4
		N = O
		goto D
	}
	if p < 0 {
		goto E
	}
	k = p * (1 - K)
	goto e
b:
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aE, 16800745)
	a = m.M
	goto d
E:
	if uint32(K) < 2 {
		goto b
	}
	P = -2147483648
	if p == P {
		Q = P
		goto u
	}
	goto b
h:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		v = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
	v = d
	goto i
F:
	return b
z:
	ab = *(*int32)(unsafe.Add(a, _consts[13]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	af = b + -4
	aN = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | aN&3
	ag = ab + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = q
	goto F
}
func Fn8292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, Q, i, j, R, S, o, p, d, q, r, b, s, k, t, u int32
	var l, T, U, f, g, V, W, X, v, w, Y, Z, x, y, e, n int32
	var aa, z, A, B, C, D, E, ab, F, G, H, ac, ad, h, ae, I int32
	var J, K, L, N, af, O, ag, ah, ai, aj, ak, al, am, P int32
	var an int64
	_ = am
	if l3 < 1 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	i = Q<<1 + 2
	if -1 < i {
		goto f
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	b = 0
g:
	if b == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < s {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < t {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
i:
	u = 12
	l = l1 + u
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	U = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	g = *(*int32)(unsafe.Add(a, uint32(l2+76)))
	V = base.I32_div_s(U-f, g)
	*(*int32)(unsafe.Add(a, uint32(b+40))) = V
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = base.I32_div_s(W-f, g)
	*(*int32)(unsafe.Add(a, uint32(b+44))) = X
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = v
	*(*int32)(unsafe.Add(a, uint32(b+u))) = k
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b+36))) = T + w
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y < w {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2+92)))
	x = 0
	y = x
	e = v
	n = x
j:
	if Z <= n {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2+100)))
	z = aa + e
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if B == 0 {
		goto b
	}
	C = b + e
	D = base.I32_div_s(B-f, g)
	*(*int32)(unsafe.Add(a, uint32(C+52))) = D
	E = base.I32_div_s(A-f, g)
	*(*int32)(unsafe.Add(a, uint32(C+48))) = E
	if E <= D {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ab, 16996486)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	P = 0
k:
	return P
e:
	switch l3 + 10 {
	case 0:
		goto a
	case 1:
		goto l
	default:
	case 7:
		goto m
	case 10:
		P = 19619644
		goto k
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4467(m, ak, 16896914)
	a = m.M
	return aj
f:
	j = 0
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	S = *(*int32)(unsafe.Add(a, uint32(c+20)))
	o = 3
	p = *(*int32)(unsafe.Add(a, uint32(c+84)))
	d = Fn4589(m, (R+S*i+o)&-4, (int32(uint32(p)>>14)&1+base.B2i32(p&24 != j))<<(uint(o)%32))
	a = m.M
	if d == j {
		r = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
o:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = i
	r = d
n:
	b = r
	goto g
c:
	an = *(*int64)(unsafe.Add(a, uint32(l2+64)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = an
	ad = *(*int32)(unsafe.Add(a, uint32(l2+96)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ad
	h = b + -8
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if ae == 0 {
		goto p
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto c
d:
	H = y + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if H < ac {
		y = H
		e = e + 8
		n = n + 2
		goto j
	}
	goto q
b:
	*(*int64)(unsafe.Add(a, uint32(b+e+48))) = -1
	goto d
r:
	return b
p:
	I = *(*int32)(unsafe.Add(a, _consts[13]))
	J = *(*int32)(unsafe.Add(a, uint32(I+3836)))
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = h
	N = b + -4
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | af&3
	O = I + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	goto r
l:
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	am = Fn1228(m, al)
	a = m.M
	goto a
m:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[123]))
	Fn4467(m, ai, 16931502)
	a = m.M
	return ah
}
func Fn8488(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, e, l, C, X, Y, D, s, Z, t, u, f, aa, g, n, ab int32
	var ac, ad, ae, af, E, F, ag, ah, ai, j, v, o, w, h, aj, ak int32
	var al, am, G, an, d, ao, p, H, ap, aq, I, ar, as, J, at, au int32
	var av, aw, k, q, K, L, N, x, i, y, ax, ay, az, aA, O, z int32
	var c, aB, aC, aD, aE, P, r, Q, R, S, A, T, B, U, V, b int32
	_, _, _ = ae, ai, av
	W = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, _consts[168]))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C+85))))
	if X&8 == W {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C+28)))
	D = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[169])))
	if D != 0 {
		goto l
	}
k:
	s = 0
	Z = Fn889(m, l, 19638760, s, s, s)
	a = m.M
	v = Z
m:
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	o = -1
	if v == 0 {
		b = o
		goto a
	}
	w = 0
	h = Fn2882(m, w, 19921188, w, l0, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+4))) = h
	if h == 0 {
		b = o
		goto a
	}
	aj = Fn2836(m, h)
	a = m.M
	if aj != 0 {
		goto d
	}
	ak = Fn2928(m, h)
	a = m.M
	if 0 <= ak {
		goto d
	}
	G = -1
n:
	if G < 0 {
		b = o
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	d = Fn888(m, an)
	a = m.M
	if d == 0 {
		b = o
		goto a
	}
	ao = m.G0
	p = ao - 16
	m.G0 = p
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H == 19619052 {
		goto e
	}
	ap = Fn2866(m, H, 19619052)
	a = m.M
	if ap != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aq, 16899825)
	a = m.M
	k = -1
b:
	m.G0 = p + 16
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < k {
		goto o
	}
	if 1073741823 < q {
		b = -1
		goto a
	}
	K = -1
	L = q + K
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = K
		goto a
	}
	Fn2323(m, d)
	a = m.M
	return -1
l:
	t = 19638760
	u = 0
	f = m.T0[D].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, u, u, u)
	a = m.M
	aa = m.G0
	g = aa - 64
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if f != 0 {
		goto p
	}
	if n == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ab != 0 {
		j = 0
		goto c
	}
q:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	ae = Fn4459(m, l, ad, 16854222, g+16)
	a = m.M
	j = ac
c:
	m.G0 = g + 64
	v = j
	goto m
p:
	if n == 0 {
		j = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if af == 0 {
		j = f
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = t
	ai = Fn4489(m, l, ah, 16794399, g+48)
	a = m.M
	j = ag
	goto c
a:
	return b
d:
	al = Fn2857(m, h)
	a = m.M
	am = Fn5134(m, l0, al, h)
	a = m.M
	G = am
	goto n
e:
	if d != 0 {
		goto r
	}
	I = -1
	ar = Fn4469(m)
	a = m.M
	if ar != 0 {
		k = I
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, as, 16965334)
	a = m.M
	k = I
	goto b
r:
	J = Fn2277(m, l0)
	a = m.M
	if J == 0 {
		at = *(*int32)(unsafe.Add(a, _consts[6]))
		au = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(p))) = au
		av = Fn4454(m, at, 16940840, p)
		a = m.M
		k = -1
		goto b
	}
	aw = Fn2031(m, J, 16847324, d)
	a = m.M
	k = aw
	goto b
o:
	if 1073741823 < q {
		goto g
	}
	N = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	x = 0
	i = Fn2882(m, x, 19921208, x, l0, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = i
	y = -1
	if i == 0 {
		b = y
		goto a
	}
	ax = Fn2836(m, i)
	a = m.M
	if ax != 0 {
		goto h
	}
	ay = Fn2928(m, i)
	a = m.M
	if 0 <= ay {
		goto h
	}
	O = -1
s:
	if O < 0 {
		b = y
		goto a
	}
	z = 0
	c = Fn2882(m, z, 19921228, z, l0, z)
	a = m.M
	if c == 0 {
		b = y
		goto a
	}
	aB = Fn2836(m, c)
	a = m.M
	if aB != 0 {
		goto i
	}
	aC = Fn2928(m, c)
	a = m.M
	if 0 <= aC {
		goto i
	}
	P = -1
t:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < P {
		goto u
	}
	if 1073741823 < r {
		b = -1
		goto a
	}
	Q = -1
	R = r + Q
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		b = Q
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return -1
h:
	az = Fn2857(m, i)
	a = m.M
	aA = Fn5134(m, l0, az, i)
	a = m.M
	O = aA
	goto s
i:
	aD = Fn2857(m, c)
	a = m.M
	aE = Fn5134(m, l0, aD, c)
	a = m.M
	P = aE
	goto t
u:
	if 1073741823 < r {
		goto j
	}
	S = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	A = 0
	T = Fn2882(m, A, 19921248, A, l0, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+16))) = T
	if T == 0 {
		return -1
	}
	B = 0
	U = Fn2882(m, B, 19921268, B, l0, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+20))) = U
	if U != 0 {
		goto v
	}
	V = -1
w:
	b = V
	goto a
v:
	V = 0
	goto w
}
func Fn8927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, F, G, i, e, t, j, H, k, l, u, n, o, p, f, v int32
	var b, w, c, x, g, q, y, r, z, A, I, B, J, C, D, d int32
	var K, E, L, s int32
	h = 0
	if l0 == h {
		s = h
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	if F != 0 {
		s = h
		goto a
	}
	if -1 < l1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 1
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 1
	return 0
a:
	return s
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	switch G + -2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = l1
	i = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if e == i {
		j = i
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if t == 0 {
		j = i
		goto c
	}
	j = e - t
c:
	if j < l1 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if H != 0 {
		goto d
	}
n:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if l == k {
		n = k
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if u == 0 {
		n = k
		goto e
	}
	n = l - u
e:
	o = n + l1
	if -1 < o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 1
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 36
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 33
	return 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	s = L
	goto a
o:
	p = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if f == p {
		b = p
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v == 0 {
		b = p
		goto f
	}
	b = f - v
f:
	w = 1024
	if b < w {
		goto p
	}
	c = w
q:
	if !(c <= o^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l0+304))) = 1
		return 0
	}
	x = c + o
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == 0 {
		goto b
	}
	q = e - g
	if f == 0 {
		goto g
	}
	if e != 0 {
		goto r
	}
	y = 0
s:
	if y < x {
		goto g
	}
	if b < 1025 {
		goto h
	}
	r = b - c
	z = l - f + c
	if z == 0 {
		goto t
	}
	base.MemoryCopy(m, g, g+r, z)
t:
	A = l0 + 28
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = I - r
	B = l0 + 24
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = J - r
h:
	*(*int32)(unsafe.Add(a, uint32(l0+316))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+308))) = 0
	goto d
p:
	c = b
	goto q
i:
	D = C
u:
	d = D << 1
	if x <= d {
		goto v
	}
	if 0 < d {
		D = d
		goto u
	}
v:
	if 0 < d {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 1
	return 0
b:
	C = 1024
	goto i
g:
	if e == 0 {
		goto b
	}
	if q != 0 {
		C = q
		goto i
	}
	goto b
r:
	y = q
	goto s
w:
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	E = m.T0[K].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if E == 0 {
		goto k
	}
	Fn8929(m, l0, E, d, c)
	a = m.M
	goto h
}
func Fn8981(m *base.Module, l0 int32) int64 {
	a := m.M
	var au, c, av, j, aw, k, ax, l, ay, n, az, o, aA, p, aB, h int64
	var aC, aD, q, r, aE, s, t, d, u, v, b, e, w, f, x, y int64
	var z, g, A, B, C, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, ah, ai, aj, i, ak, al, am, an, ao int64
	var aF, ap, aq, ar, as, at int32
	au = *(*int64)(unsafe.Add(a, uint32(l0+48)))
	aF = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ap = l0 + 32
	aq = aF - ap
	c = (au + base.I64_extend_i32_u(aq)) << 56
	switch base.I32_extend8_s(aq) + -1 {
	case 0:
		p = c
		goto a
	case 1:
		o = c
		goto b
	case 2:
		n = c
		goto c
	case 3:
		l = c
		goto d
	case 4:
		k = c
		goto e
	case 5:
		j = c
		goto f
	case 6:
		goto g
	default:
		h = c
	}
h:
	ar = l0 + 16
	aC = *(*int64)(unsafe.Add(a, uint32(ar)))
	as = l0 + 24
	aD = *(*int64)(unsafe.Add(a, uint32(as)))
	q = aD ^ h
	r = aC + q
	aE = *(*int64)(unsafe.Add(a, uint32(l0)))
	at = l0 + 8
	s = *(*int64)(unsafe.Add(a, uint32(at)))
	t = aE + s
	d = 13
	u = t ^ base.I64_rotl(s, d)
	v = r + u
	b = 32
	e = 16
	w = r ^ base.I64_rotl(q, e)
	f = 21
	x = w + base.I64_rotl(t, b)
	y = base.I64_rotl(w, f) ^ x
	z = base.I64_rotl(v, b) + y
	g = 17
	A = v ^ base.I64_rotl(u, g)
	B = x + A
	C = B ^ base.I64_rotl(A, d)
	D = z + C
	E = z ^ base.I64_rotl(y, e)
	F = E + base.I64_rotl(B, b)
	G = base.I64_rotl(E, f) ^ F
	H = base.I64_rotl(D, b) ^ 255 + G
	I = D ^ base.I64_rotl(C, g)
	J = F ^ h + I
	K = J ^ base.I64_rotl(I, d)
	L = H + K
	N = H ^ base.I64_rotl(G, e)
	O = N + base.I64_rotl(J, b)
	P = base.I64_rotl(N, f) ^ O
	Q = base.I64_rotl(L, b) + P
	R = L ^ base.I64_rotl(K, g)
	S = O + R
	T = S ^ base.I64_rotl(R, d)
	U = Q + T
	V = Q ^ base.I64_rotl(P, e)
	W = V + base.I64_rotl(S, b)
	X = base.I64_rotl(V, f) ^ W
	Y = base.I64_rotl(U, b) + X
	Z = U ^ base.I64_rotl(T, g)
	aa = W + Z
	ab = aa ^ base.I64_rotl(Z, d)
	ac = Y + ab
	ad = Y ^ base.I64_rotl(X, e)
	ae = ad + base.I64_rotl(aa, b)
	af = base.I64_rotl(ad, f) ^ ae
	ag = base.I64_rotl(ac, b) + af
	ah = ag ^ base.I64_rotl(af, e)
	ai = ac ^ base.I64_rotl(ab, g)
	aj = ae + ai
	i = ah + base.I64_rotl(aj, b)
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	ak = aj ^ base.I64_rotl(ai, d)
	al = ag + ak
	am = al ^ base.I64_rotl(ak, g)
	*(*int64)(unsafe.Add(a, uint32(at))) = am
	an = base.I64_rotl(ah, f) ^ i
	*(*int64)(unsafe.Add(a, uint32(as))) = an
	ao = base.I64_rotl(al, b)
	*(*int64)(unsafe.Add(a, uint32(ar))) = ao
	return i ^ am ^ ao ^ an
a:
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(ap))))
	h = p | aB
	goto h
b:
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	p = aA<<8 | o
	goto a
c:
	az = int64(*(*uint8)(unsafe.Add(a, uint32(l0+34))))
	o = az<<16 | n
	goto b
d:
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	n = ay<<24 | l
	goto c
e:
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
	l = ax<<32 | k
	goto d
f:
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(l0+37))))
	k = aw<<40 | j
	goto e
g:
	av = int64(*(*uint8)(unsafe.Add(a, uint32(l0+38))))
	j = av<<48 | c
	goto f
}
func Fn9128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, i, b, j, c, d, k, s, l, t, L, u, N, n, o, O int32
	var v, w, P, x, Q, p, f, g, y, z, A, R, B, C, D, q int32
	var S, T, E, F, G, U, H, V, h, r, I, J, K int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = e + (l2-e)&-2
	if uint32(i) <= uint32(e) {
		I = e
		goto b
	}
	b = e
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = base.I32_extend8_s(j)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	switch d {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6, 7:
		goto c
	default:
	}
	if uint32(d+-216) < 4 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 3 <= l4-n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	return K
b:
	J = I
	K = 0
	goto d
i:
	I = r
	goto b
a:
	r = h + 2
	if uint32(r) < uint32(i) {
		b = r
		goto e
	}
	goto i
c:
	s = 2
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l4-l < s {
		J = b
		K = s
		goto d
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = l + t
	L = d<<2 | int32(uint32(c)>>6)&3 | 192
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(L)
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = u + t
	N = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(N)
	h = b
	goto a
f:
	if c < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k == l4 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		return 2
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k + 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(c)
	h = b
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 4 <= l4-p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 2
h:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + o
	O = int32(uint32(d)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(O)
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = v + o
	w = 128
	P = int32(uint32(c&192)>>6) | d<<2&60 | w
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(P)
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x + o
	Q = c&63 | w
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Q)
	h = b
	goto a
j:
	if !(4 <= i-b) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		return 1
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = p + f
	g = 2
	y = 12
	z = 6
	A = d<<(uint(g)%32)&y | int32(uint32(j)>>(uint(z)%32)) + f
	R = int32(uint32(A)>>(uint(g)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(R)
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = B + f
	C = 4
	D = 48
	q = 128
	S = A<<(uint(C)%32)&D | int32(uint32(j)>>(uint(g)%32))&15 | q
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	E = b + g
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G + f
	U = c<<(uint(C)%32)&D | int32(uint32(F)>>(uint(z)%32)) | T<<(uint(g)%32)&y | q
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(U)
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = H + f
	V = F&63 | q
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(V)
	h = E
	goto a
}
func Fn9156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, i, b, j, c, d, k, s, l, t, L, u, N, n, o, O int32
	var v, w, P, x, Q, p, f, g, y, z, A, R, B, C, D, q int32
	var S, E, T, F, G, U, H, V, h, r, I, J, K int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = e + (l2-e)&-2
	if uint32(i) <= uint32(e) {
		I = e
		goto b
	}
	b = e
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	c = base.I32_extend8_s(j)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch d {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6, 7:
		goto c
	default:
	}
	if uint32(d+-216) < 4 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 3 <= l4-n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 2
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	return K
b:
	J = I
	K = 0
	goto d
i:
	I = r
	goto b
a:
	r = h + 2
	if uint32(r) < uint32(i) {
		b = r
		goto e
	}
	goto i
c:
	s = 2
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l4-l < s {
		J = b
		K = s
		goto d
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = l + t
	L = d<<2 | int32(uint32(c)>>6)&3 | 192
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(L)
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = u + t
	N = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(N)
	h = b
	goto a
f:
	if c < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if k == l4 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		return 2
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = k + 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(c)
	h = b
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 4 <= l4-p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 2
h:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + o
	O = int32(uint32(d)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(O)
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = v + o
	w = 128
	P = int32(uint32(c&192)>>6) | d<<2&60 | w
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(P)
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x + o
	Q = c&63 | w
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(Q)
	h = b
	goto a
j:
	if !(4 <= i-b) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		return 1
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = p + f
	g = 2
	y = 12
	z = 6
	A = d<<(uint(g)%32)&y | int32(uint32(j)>>(uint(z)%32)) + f
	R = int32(uint32(A)>>(uint(g)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(R)
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = B + f
	C = 4
	D = 48
	q = 128
	S = A<<(uint(C)%32)&D | int32(uint32(j)>>(uint(g)%32))&15 | q
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(S)
	E = b + g
	T = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G + f
	U = c<<(uint(C)%32)&D | int32(uint32(F)>>(uint(z)%32)) | T<<(uint(g)%32)&y | q
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(U)
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = H + f
	V = F&63 | q
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(V)
	h = E
	goto a
}
func Fn9443(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, h, i int64
	var z, j, k, f, A int32
	var l, b, n, o, e, B, C, p, q, r, D, E, F, G, H, I float64
	var J, K, L, s, N, t, u, O, P, Q, c, v, w, x, g, R float64
	var S, T, U, V, W, X, y float64
	_, _ = z, A
	d = base.I64_reinterpret_f64(l0)
	if !(581272283906047 < uint64(d+-4606800540372828160)) {
		z = 0
		l = *(*float64)(unsafe.Add(a, _consts[171]))
		b = base.F64_add(l0, float64(-1))
		n = base.F64_reinterpret_i64(base.I64_reinterpret_f64(b) & -4294967296)
		o = base.F64_mul(l, n)
		e = base.F64_mul(b, b)
		B = *(*float64)(unsafe.Add(a, _consts[182]))
		C = *(*float64)(unsafe.Add(a, _consts[183]))
		p = base.F64_mul(e, base.F64_add(base.F64_mul(b, B), C))
		q = base.F64_add(o, p)
		r = base.F64_mul(e, e)
		D = *(*float64)(unsafe.Add(a, _consts[184]))
		E = *(*float64)(unsafe.Add(a, _consts[185]))
		F = *(*float64)(unsafe.Add(a, _consts[186]))
		G = *(*float64)(unsafe.Add(a, _consts[187]))
		H = *(*float64)(unsafe.Add(a, _consts[188]))
		I = *(*float64)(unsafe.Add(a, _consts[189]))
		J = *(*float64)(unsafe.Add(a, _consts[190]))
		K = *(*float64)(unsafe.Add(a, _consts[191]))
		L = *(*float64)(unsafe.Add(a, _consts[181]))
		return base.F64_add(q, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, D), E)), base.F64_add(base.F64_mul(b, F), G))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, H), I)), base.F64_add(base.F64_mul(b, J), K)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(b, n), l), base.F64_mul(b, L)), base.F64_add(p, base.F64_sub(o, q)))))
	}
	j = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if 4294934559 < uint32(j+-32752) {
		h = d
		goto a
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto c
	}
	return math.Float64frombits(uint64(0xfff0000000000000))
b:
	return y
a:
	i = h + -4604367669032910848
	f = base.I32_wrap_i64(int64(uint64(i)>>46)) & 63 << 4
	N = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	t = base.F64_add(N, base.F64_convert_i64_s(i>>52))
	A = 0
	u = *(*float64)(unsafe.Add(a, _consts[171]))
	O = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	P = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	Q = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	c = base.F64_mul(O, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(h-i&-4503599627370496), P), Q))
	v = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	w = base.F64_mul(u, v)
	x = base.F64_add(t, w)
	g = base.F64_mul(c, c)
	R = *(*float64)(unsafe.Add(a, _consts[175]))
	S = *(*float64)(unsafe.Add(a, _consts[176]))
	T = *(*float64)(unsafe.Add(a, _consts[177]))
	U = *(*float64)(unsafe.Add(a, _consts[178]))
	V = *(*float64)(unsafe.Add(a, _consts[179]))
	W = *(*float64)(unsafe.Add(a, _consts[180]))
	X = *(*float64)(unsafe.Add(a, _consts[181]))
	y = base.F64_add(x, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(base.F64_mul(g, g), base.F64_add(base.F64_mul(c, R), S)), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(c, T), U)), base.F64_add(base.F64_mul(c, V), W)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(c, v), u), base.F64_mul(X, c)), base.F64_add(w, base.F64_sub(t, x)))))
	goto b
c:
	if d == 9218868437227405312 {
		y = l0
		goto b
	}
	if d < 0 {
		goto d
	}
	k = 32752
	if j&k != k {
		goto e
	}
d:
	s = base.F64_sub(l0, l0)
	return base.F64_div(s, s)
e:
	h = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) + -234187180623265792
	goto a
}
