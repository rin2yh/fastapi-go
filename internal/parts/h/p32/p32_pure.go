//go:build !arm64 && !amd64

package p32

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p31"
	"math"
	"unsafe"
)

func Fn168(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, I, g, k, J, K, aK, L, N, O, P, aL, aM, aN, Q, R int32
	var aO, h, l, S, T, aP, U, V, W, X, aQ, aR, aS, Y, aT, aU int32
	var t, aV, u, n, Z, c, b, v, w, i, aa, j, o, ab, ac, aW int32
	var ad, ae, af, ag, aX, aY, ah, aZ, a0, a1, x, a2, ai, a3, aj, ak int32
	var al, am, a4, a5, a6, y, a7, an, a8, ao, ap, a9, aq, ba, ar, bb int32
	var as, at, bc, bd, be, au, z, av, aw, bf, bg, bh, A, bi, B, f int32
	var bj, d, ax, e, ay, p, q, bk, r, bl, bm, bn, bo, az, bp, bq int32
	var aA, br, C, aB, s, aC, aD, bs, bt, aE, D, bu, aF, bv, aG, bw int32
	var aH, bx, aI, aJ, by, bz, bA, bB, bC, E, F, G int32
	_, _, _, _, _, _ = aU, bh, bi, bj, bz, bB
	H = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	if I == 4000 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if g != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aM == 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	E = aN
f:
	F = 0
	G = E
g:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = G + -1
	return F
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aL, 16891482)
	a = m.M
	goto e
n:
	k = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(g+788)))
	K = 8192
	if uint32(J+K) < uint32(k) {
		P = 0
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if aK != 0 {
		N = 1
		O = J
		goto q
	}
	Fn4007(m, g)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(g+788)))
	N = base.B2i32(uint32(k) <= uint32(L+K))
	O = L
q:
	P = N & base.B2i32(uint32(O+-16384) <= uint32(k))
p:
	m.G0 = k
	if P == 0 {
		goto e
	}
	goto d
o:
	Q = l0 + 88
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R == 4000 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 0 {
		goto r
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = Fn2579(m, 4)
	a = m.M
	if Y != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = Fn1228(m, aT)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aO
	bC = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	E = bC + -1
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aQ, 16891482)
	a = m.M
	goto i
r:
	l = m.G0
	S = *(*int32)(unsafe.Add(a, uint32(h+788)))
	T = 8192
	if uint32(S+T) < uint32(l) {
		X = 0
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aP != 0 {
		V = 1
		W = S
		goto u
	}
	Fn4007(m, h)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(h+788)))
	V = base.B2i32(uint32(l) <= uint32(U+T))
	W = U
u:
	X = V & base.B2i32(uint32(W+-16384) <= uint32(l))
t:
	m.G0 = l
	if X == 0 {
		goto i
	}
	goto h
s:
	t = l0 + 60
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if aV != 0 {
		goto a
	}
	u = 0
	n = l0 + 88
	Z = aS
	c = Y
	b = u
	v = u
	w = u
	i = 1
v:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	if aa == 4000 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto w
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2582(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = Fn1228(m, bA)
	a = m.M
	goto a
y:
	Fn2582(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = Fn1228(m, by)
	a = m.M
	goto a
z:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto A
	}
	bh = Fn4493(m)
	a = m.M
	d = 0
c:
	if d == 0 {
		goto x
	}
	if b < 1 {
		goto k
	}
	if uint32(b) < 4 {
		aB = 0
		goto B
	}
	ax = 0
	e = ax
	ay = ax
C:
	p = 4
	q = d + p
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	r = c + e
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(bk+e))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	bn = *(*int32)(unsafe.Add(a, uint32(r+p)))
	*(*int32)(unsafe.Add(a, uint32(bm+e+p))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	az = 8
	bp = *(*int32)(unsafe.Add(a, uint32(r+az)))
	*(*int32)(unsafe.Add(a, uint32(bo+e+az))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = 12
	br = *(*int32)(unsafe.Add(a, uint32(r+aA)))
	*(*int32)(unsafe.Add(a, uint32(bq+e+aA))) = br
	C = ay + p
	if b&2147483644 != C {
		e = e + 16
		ay = C
		goto C
	}
	if b&3 == 0 {
		goto k
	}
	aB = C
B:
	s = aB << 2
	aC = w & 3
D:
	aD = 4
	bs = *(*int32)(unsafe.Add(a, uint32(d+aD)))
	bt = *(*int32)(unsafe.Add(a, uint32(c+s)))
	*(*int32)(unsafe.Add(a, uint32(bs+s))) = bt
	aE = aC + -1
	if aE != 0 {
		s = s + aD
		aC = aE
		goto D
	}
k:
	Fn2582(m, c)
	a = m.M
	D = l0 + 88
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	aF = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	bv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bv == 0 {
		F = d
		G = aF
		goto g
	}
	aG = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*int32)(unsafe.Add(a, uint32(bw+88)))
	if aH == aG {
		aI = aG
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	aI = bx
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		F = d
		G = aJ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	E = aJ
	goto f
l:
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if aY != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ah != aZ {
		x = ah
		goto F
	}
	a0 = Fn64(m, l0)
	a = m.M
	if a0 < 0 {
		goto G
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = a1
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(a2+x<<2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a3 != 49 {
		aj = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	aj = ai
H:
	ak = aj
I:
	if ak == 0 {
		goto b
	}
	al = Fn171(m, l0)
	a = m.M
	if al == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if am != a4 {
		y = am
		goto J
	}
	a5 = Fn64(m, l0)
	a = m.M
	if a5 < 0 {
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = a6
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(a7+y<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if a8 != 4 {
		ao = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y + 1
	ao = an
L:
	ap = ao
M:
	if ap == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a9 == 0 {
		goto m
	}
	aq = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if ar == aq {
		as = aq
		goto N
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = bb
N:
	if as == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Z
	at = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bc + -1
	if b == 0 {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bd == 0 {
		goto z
	}
O:
	Fn2582(m, c)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aX, 16891482)
	a = m.M
	goto l
w:
	o = m.G0
	ab = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ac = 8192
	if uint32(ab+ac) < uint32(o) {
		ag = 0
		goto P
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aW != 0 {
		ae = 1
		af = ab
		goto Q
	}
	Fn4007(m, j)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ae = base.B2i32(uint32(o) <= uint32(ad+ac))
	af = ad
Q:
	ag = ae & base.B2i32(uint32(af+-16384) <= uint32(o))
P:
	m.G0 = o
	if ag == 0 {
		goto l
	}
	goto j
m:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = be + -1
	if b != i {
		z = c
		av = i
		goto R
	}
	au = Fn2581(m, c, i<<3)
	a = m.M
	if au == 0 {
		goto y
	}
	z = au
	av = i << 1
R:
	*(*int32)(unsafe.Add(a, uint32(z+v))) = al
	aw = 1
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = bf
	c = z
	b = b + aw
	v = v + 4
	w = w + aw
	i = av
	goto v
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = 0
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = 0
	goto M
A:
	if b != 0 {
		goto S
	}
	A = 0
T:
	if !(uint32(A) < 4294967284) {
		bi = Fn4493(m)
		a = m.M
		d = 0
		goto c
	}
	B = A + 12
	f = Fn5197(m, bg, B)
	a = m.M
	if f != 0 {
		goto U
	}
	bj = Fn4493(m)
	a = m.M
	d = 0
	goto c
S:
	A = b<<2 + -4
	goto T
U:
	if B == 0 {
		goto V
	}
	base.MemoryFill(m, f, int32(0), B)
V:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	d = f
	goto c
}
func Fn263(m *base.Module, l0 int32) int32 {
	a := m.M
	var aZ, e, F, G, i, q, H, I, a0, J, K, L, N, a1, a2, O int32
	var a3, P, Q, a4, a5, a6, R, a7, a8, S, j, a9, T, ba, bb, U int32
	var r, V, bc, f, bd, be, W, bf, bg, X, bh, bi, Y, Z, aa, s int32
	var ab, bj, bk, bl, t, bm, ac, bn, ad, ae, af, bo, bp, bq, u, br int32
	var g, bs, bt, ag, ah, bu, bv, ai, bw, bx, by, bz, aj, k, ak, bA int32
	var al, v, bB, w, am, x, an, ao, l, ap, bC, aq, ar, bD, bE, bF int32
	var bG, bH, bI, bJ, b, n, bK, as, bL, at, bM, au, av, bN, bO, aw int32
	var bP, y, ax, bQ, bR, bS, z, bT, ay, bU, az, aA, A, aB, bV, bW int32
	var bX, B, bY, aC, bZ, aD, aE, aF, b0, aG, C, b1, D, aH, E, aI int32
	var aJ, o, aK, b2, aL, b3, b4, b5, b6, b7, b8, b9, c, aM, p, ca int32
	var aN, cb, aO, cc, aP, aQ, cd, ce, aR, cf, aS, aT, cg, ch, h, aU int32
	var ci, aV, cj, aW, ck, aX, cl, cm, aY, cn, co, d int32
	aZ = m.G0
	e = aZ - 16
	m.G0 = e
	F = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
	if G == 4000 {
		goto h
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
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		goto q
	}
	O = l0 + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a3 + -1
	d = 0
a:
	m.G0 = e + 16
	return d
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, a1, 16891482)
	a = m.M
	goto i
p:
	q = m.G0
	H = *(*int32)(unsafe.Add(a, uint32(i+788)))
	I = 8192
	if uint32(H+I) < uint32(q) {
		N = 0
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if a0 != 0 {
		K = 1
		L = H
		goto s
	}
	Fn4007(m, i)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(i+788)))
	K = base.B2i32(uint32(q) <= uint32(J+I))
	L = J
s:
	N = K & base.B2i32(uint32(L+-16384) <= uint32(q))
r:
	m.G0 = q
	if N == 0 {
		goto i
	}
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	P = 12
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	if Q != a4 {
		R = Q
		goto t
	}
	a5 = Fn64(m, l0)
	a = m.M
	if a5 < 0 {
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = a6
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+R<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	if S == 0 {
		goto j
	}
	j = S
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 != 1197 {
		goto w
	}
	T = 8
	ba = *(*int32)(unsafe.Add(a, uint32(j+T)))
	*(*int32)(unsafe.Add(a, uint32(l0+T))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(e+P))) = bb
	r = 1
k:
	if r == 0 {
		goto x
	}
	V = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bc + -1
y:
	co = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = co
	goto a
x:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != bd {
		goto l
	}
	be = Fn64(m, l0)
	a = m.M
	if -1 < be {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	W = l0 + 88
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bf + -1
	d = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = -1
	goto k
j:
	r = 0
	goto k
w:
	U = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if U != 0 {
		j = U
		goto v
	}
	goto j
l:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		X = l0 + 88
		bh = *(*int32)(unsafe.Add(a, uint32(X)))
		*(*int32)(unsafe.Add(a, uint32(X))) = bh + -1
		d = 0
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(bi+f<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	s = Fn264(m, l0)
	a = m.M
	if s == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ab != bj {
		t = ab
		goto z
	}
	bk = Fn64(m, l0)
	a = m.M
	if bk < 0 {
		goto A
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = bl
z:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(bm+t<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bn != 23 {
		ad = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	ad = ac
B:
	ae = ad
C:
	if ae == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if af != bo {
		u = af
		goto D
	}
	bp = Fn64(m, l0)
	a = m.M
	if bp < 0 {
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bq
D:
	br = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(br+u<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if bs != 1 {
		aj = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	bt = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ag = Fn793(m, bt)
	a = m.M
	if ag != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = 0
e:
	if k == 0 {
		goto d
	}
	ak = 0
	bA = Fn66(m, ak, 21, l0)
	a = m.M
	if bA == ak {
		goto d
	}
	al = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v+-1 < al {
		l = al
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = v<<2 + bB + -4
	am = v
G:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(an+-4) < 3 {
		goto H
	}
	if an != 0 {
		l = x
		goto n
	}
H:
	ao = am + -1
	if 0 < ao {
		w = w + -4
		am = ao
		goto G
	}
	l = x
n:
	if l != 0 {
		goto I
	}
	ap = l0 + 88
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + -1
	d = 0
	goto a
b:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn5197(m, ch, 16)
	a = m.M
	if h != 0 {
		goto J
	}
K:
	aY = l0 + 88
	cn = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cn + -1
	goto y
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	bO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bO == 0 {
		goto L
	}
	aw = l0 + 88
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bP + -1
	d = 0
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ae = 0
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = 0
	goto e
m:
	k = aj
	goto e
F:
	ah = Fn75(m, l0, ag)
	a = m.M
	if ah == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		k = 0
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bv = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ai = 20
	bw = *(*int32)(unsafe.Add(a, uint32(g+ai)))
	bx = *(*int32)(unsafe.Add(a, uint32(g+24)))
	by = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	bz = Fn3795(m, ah, 1, bu, bv, bw, bx, by)
	a = m.M
	aj = bz
	goto m
I:
	aq = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ar = 20
	bD = *(*int32)(unsafe.Add(a, uint32(l+ar)))
	bE = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0+ar)))
	if s != 0 {
		goto M
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bH, 16889630)
	a = m.M
	n = bG
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	if n == 0 {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bK == 0 {
		goto b
	}
N:
	as = 0
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(bL+88)))
	if at == as {
		au = as
		goto O
	}
	bM = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bM
O:
	if au == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = l0 + 88
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bN + -1
	d = 0
	goto a
M:
	if aq == 0 {
		bI = 0
		bJ = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, bJ, 16889591)
		a = m.M
		n = bI
		goto f
	}
	b = Fn5197(m, bF, 36)
	a = m.M
	if b == 0 {
		n = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bE
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bD
	*(*int32)(unsafe.Add(a, uint32(b+24))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aq
	*(*int32)(unsafe.Add(a, uint32(b+4))) = s
	n = b
	goto f
L:
	y = Fn264(m, l0)
	a = m.M
	if y == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ax != bQ {
		z = ax
		goto P
	}
	bR = Fn64(m, l0)
	a = m.M
	if bR < 0 {
		goto Q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = bS
P:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(bT+z<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bU != 9 {
		az = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	az = ay
R:
	aA = az
S:
	if aA == 0 {
		goto c
	}
	A = Fn239(m, l0)
	a = m.M
	if A == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aB != bV {
		B = aB
		goto T
	}
	bW = Fn64(m, l0)
	a = m.M
	if bW < 0 {
		goto U
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = bX
T:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(bY+B<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bZ != 10 {
		aD = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aD = aC
V:
	aE = aD
W:
	if aE == 0 {
		goto c
	}
	aF = 0
	b0 = Fn66(m, aF, 21, l0)
	a = m.M
	if b0 == aF {
		goto c
	}
	aG = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if C+-1 < aG {
		o = aG
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = C<<2 + b1 + -4
	aH = C
X:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(aI+-4) < 3 {
		goto Y
	}
	if aI != 0 {
		o = E
		goto o
	}
Y:
	aJ = aH + -1
	if 0 < aJ {
		D = D + -4
		aH = aJ
		goto X
	}
	o = E
o:
	if o != 0 {
		goto Z
	}
	aK = l0 + 88
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = b2 + -1
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	ce = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ce == 0 {
		goto aa
	}
	aR = l0 + 88
	cf = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cf + -1
	d = 0
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = 0
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aE = 0
	goto W
Z:
	aL = 20
	b3 = *(*int32)(unsafe.Add(a, uint32(o+aL)))
	b4 = *(*int32)(unsafe.Add(a, uint32(o+24)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	if y != 0 {
		goto ab
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, b7, 16786829)
	a = m.M
	p = b6
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	if p == 0 {
		goto ac
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ca == 0 {
		goto b
	}
ac:
	aN = 0
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*int32)(unsafe.Add(a, uint32(cb+88)))
	if aO == aN {
		aP = aN
		goto ad
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aP = cc
ad:
	if aP == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aQ = l0 + 88
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cd + -1
	d = 0
	goto a
ab:
	if A == 0 {
		b8 = 0
		b9 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, b9, 16786869)
		a = m.M
		p = b8
		goto g
	}
	c = Fn5197(m, b5, 36)
	a = m.M
	if c == 0 {
		p = 0
		goto g
	}
	aM = 24
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	*(*int32)(unsafe.Add(a, uint32(c+32))) = b4
	*(*int32)(unsafe.Add(a, uint32(c+28))) = b3
	*(*int32)(unsafe.Add(a, uint32(c+aM))) = Z
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aa
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 2
	*(*int32)(unsafe.Add(a, uint32(c+8))) = A
	*(*int32)(unsafe.Add(a, uint32(c+4))) = y
	p = c
	goto g
aa:
	aS = Fn266(m, l0)
	a = m.M
	if aS != 0 {
		aT = aS
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	aT = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	goto b
J:
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(h+aU))) = cg
	ci = *(*int32)(unsafe.Add(a, uint32(l0+aU)))
	aV = ci + f<<2
	cj = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = 28
	ck = *(*int32)(unsafe.Add(a, uint32(cj+aW)))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = ck
	*(*int32)(unsafe.Add(a, uint32(h))) = 1197
	aX = 8
	cl = *(*int32)(unsafe.Add(a, uint32(l0+aX)))
	*(*int32)(unsafe.Add(a, uint32(h+aX))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(cm+aW))) = h
	goto K
}
func Fn281(m *base.Module, l0 int32) {
	a := m.M
	var bq, d, J, K, e, h, L, N, br, O, P, Q, R, bs, bt, S int32
	var T, i, f, j, U, V, bu, W, X, Y, Z, bv, bw, aa, k, bx int32
	var by, bz, q, bA, ab, bB, ac, r, bC, ad, bD, bE, bF, s, bG, ae int32
	var bH, af, t, bI, ag, bJ, bK, bL, u, bM, ah, bN, ai, v, aj, bO int32
	var g, ak, bP, al, bQ, bR, bS, w, bT, am, bU, an, l, ao, bV, x int32
	var ap, bW, bX, bY, bZ, y, aq, ar, as, at, b0, au, b1, av, b2, aw int32
	var b3, ax, b4, b5, b6, z, b7, b, b8, b9, ay, az, ca, cb, aA, cc int32
	var cd, ce, cf, aB, c, aC, cg, ch, ci, A, cj, aD, ck, aE, n, cl int32
	var cm, aF, cn, aG, co, aH, aI, cp, aJ, cq, B, aK, aL, aM, aN, cr int32
	var aO, cs, aP, ct, aQ, cu, aR, cv, C, aS, cw, cx, cy, D, cz, aT int32
	var cA, aU, o, aV, cB, aW, cC, aX, aY, cD, aZ, cE, E, a0, a1, a2 int32
	var a3, cF, a4, cG, a5, cH, a6, cI, a7, cJ, cK, cL, F, cM, a8, cN int32
	var a9, p, cO, ba, cP, cQ, cR, G, cS, bb, cT, bc, bd, H, be, cU int32
	var cV, bf, bg, cW, bh, cX, I, bi, bj, bk, bl, cY, bm, cZ, bn, c0 int32
	var bo, bp, c1 int32
	_, _, _, _ = b0, cr, cF, cY
	bq = m.G0
	d = bq - 16
	m.G0 = d
	J = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	if K == 4000 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto m
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bt != 0 {
		goto a
	}
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if T == 4000 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f != 0 {
		goto n
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bs, 16891482)
	a = m.M
	goto i
m:
	h = m.G0
	L = *(*int32)(unsafe.Add(a, uint32(e+788)))
	N = 8192
	if uint32(L+N) < uint32(h) {
		R = 0
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if br != 0 {
		P = 1
		Q = L
		goto p
	}
	Fn4007(m, e)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(e+788)))
	P = base.B2i32(uint32(h) <= uint32(O+N))
	Q = O
p:
	R = P & base.B2i32(uint32(Q+-16384) <= uint32(h))
o:
	m.G0 = h
	if R == 0 {
		goto i
	}
	goto h
a:
	bp = l0 + 88
	c1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = c1 + -1
	m.G0 = d + 16
	return
k:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw != 0 {
		goto d
	}
	aa = l0 + 8
	k = *(*int32)(unsafe.Add(a, uint32(aa)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != bx {
		q = k
		goto q
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto r
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = bz
q:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(bA+q<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bB != 627 {
		ac = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	ac = ab
s:
	r = ac
t:
	if r != 0 {
		g = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = k
	bC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bC != 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ad != bD {
		s = ad
		goto u
	}
	bE = Fn64(m, l0)
	a = m.M
	if bE < 0 {
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = bF
u:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(bG+s<<2)))
	bH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bH != 629 {
		af = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	af = ae
w:
	t = af
x:
	if t != 0 {
		g = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	bI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bI != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ag != bJ {
		u = ag
		goto y
	}
	bK = Fn64(m, l0)
	a = m.M
	if bK < 0 {
		goto z
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bL
y:
	bM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(bM+u<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bN != 628 {
		ai = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	ai = ah
A:
	v = ai
B:
	if v != 0 {
		g = v
		goto e
	}
d:
	aj = l0 + 88
	bO = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bO + -1
C:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b3 != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ax != b4 {
		z = ax
		goto D
	}
	b5 = Fn64(m, l0)
	a = m.M
	if b5 < 0 {
		goto E
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = b6
D:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(b7+z<<2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b8 != 1 {
		aB = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ay = Fn793(m, b9)
	a = m.M
	if ay != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
f:
	if c == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aC != cg {
		A = aC
		goto G
	}
	ch = Fn64(m, l0)
	a = m.M
	if ch < 0 {
		goto H
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = ci
G:
	cj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(cj+A<<2)))
	ck = *(*int32)(unsafe.Add(a, uint32(aD)))
	if ck != 22 {
		aE = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	aE = aD
I:
	n = aE
J:
	if n == 0 {
		goto b
	}
	cl = Fn165(m, l0)
	a = m.M
	if cl == 0 {
		goto b
	}
	cm = Fn242(m, l0)
	a = m.M
	if cm == 0 {
		goto b
	}
	aF = 0
	cn = *(*int32)(unsafe.Add(a, _consts[3]))
	aG = 20
	co = *(*int32)(unsafe.Add(a, uint32(c+aG)))
	aH = 24
	aI = *(*int32)(unsafe.Add(a, uint32(c+aH)))
	cp = *(*int32)(unsafe.Add(a, uint32(n+aG)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n+aH)))
	cq = m.G0
	B = cq - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aF
	aK = -5
	if aI == aK {
		goto K
	}
	aL = aI + 1
L:
	aM = -5
	if aJ == aM {
		goto M
	}
	aN = aJ + 1
N:
	cr = Fn89(m, l0, cn, co, aL, cp, aN, 16977510, aF)
	a = m.M
	m.G0 = B + 16
	aO = 0
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*int32)(unsafe.Add(a, uint32(cs+88)))
	if aP == aO {
		aQ = aO
		goto O
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = ct
O:
	if aQ == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bv, 16891482)
	a = m.M
	goto k
n:
	j = m.G0
	U = *(*int32)(unsafe.Add(a, uint32(f+788)))
	V = 8192
	if uint32(U+V) < uint32(j) {
		Z = 0
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if bu != 0 {
		X = 1
		Y = U
		goto Q
	}
	Fn4007(m, f)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f+788)))
	X = base.B2i32(uint32(j) <= uint32(W+V))
	Y = W
Q:
	Z = X & base.B2i32(uint32(Y+-16384) <= uint32(j))
P:
	m.G0 = j
	if Z == 0 {
		goto k
	}
	goto j
e:
	ak = l0 + 88
	bP = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bP + -1
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if al != bQ {
		w = al
		goto R
	}
	bR = Fn64(m, l0)
	a = m.M
	if bR < 0 {
		goto S
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = bS
R:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(bT+w<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(am)))
	if bU != 22 {
		an = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w + 1
	an = am
T:
	l = an
U:
	if l == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bV = *(*int32)(unsafe.Add(a, uint32(l+20)))
	x = 16
	ap = *(*int32)(unsafe.Add(a, uint32(g+x)))
	bW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bX = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bX + x
	bY = *(*int32)(unsafe.Add(a, _consts[3]))
	bZ = m.G0
	y = bZ - x
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	aq = -5
	if ap == aq {
		goto V
	}
	ar = ap + 1
W:
	as = -5
	if ao == as {
		goto X
	}
	at = ao + 1
Y:
	b0 = Fn89(m, l0, bY, bW, ar, bV, at, 16834110, d)
	a = m.M
	m.G0 = y + 16
	au = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(b1+88)))
	if av == au {
		aw = au
		goto Z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = b2
Z:
	if aw == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = 0
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = 0
	goto B
S:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	l = 0
	goto U
V:
	ar = aq
	goto W
X:
	at = as
	goto Y
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	cu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cu != 0 {
		goto a
	}
	aR = 0
	cv = Fn66(m, aR, 22, l0)
	a = m.M
	if cv == aR {
		goto g
	}
	C = Fn165(m, l0)
	a = m.M
	if C == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aS != cw {
		D = aS
		goto aa
	}
	cx = Fn64(m, l0)
	a = m.M
	if cx < 0 {
		goto ab
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = cy
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(cz+D<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cA != 22 {
		aU = 0
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aU = aT
ac:
	o = aU
ad:
	if o == 0 {
		goto g
	}
	aV = 0
	cB = *(*int32)(unsafe.Add(a, _consts[3]))
	aW = 20
	cC = *(*int32)(unsafe.Add(a, uint32(C+aW)))
	aX = 24
	aY = *(*int32)(unsafe.Add(a, uint32(C+aX)))
	cD = *(*int32)(unsafe.Add(a, uint32(o+aW)))
	aZ = *(*int32)(unsafe.Add(a, uint32(o+aX)))
	cE = m.G0
	E = cE - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aV
	a0 = -5
	if aY == a0 {
		goto ae
	}
	a1 = aY + 1
af:
	a2 = -5
	if aZ == a2 {
		goto ag
	}
	a3 = aZ + 1
ah:
	cF = Fn89(m, l0, cB, cC, a1, cD, a3, 16977722, aV)
	a = m.M
	m.G0 = E + 16
	a4 = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*int32)(unsafe.Add(a, uint32(cG+88)))
	if a5 == a4 {
		a6 = a4
		goto ai
	}
	cH = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	a6 = cH
ai:
	if a6 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto f
l:
	c = aB
	goto f
F:
	az = Fn75(m, l0, ay)
	a = m.M
	if az == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		c = 0
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cb = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aA = 20
	cc = *(*int32)(unsafe.Add(a, uint32(b+aA)))
	cd = *(*int32)(unsafe.Add(a, uint32(b+24)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	cf = Fn3795(m, az, 1, ca, cb, cc, cd, ce)
	a = m.M
	aB = cf
	goto l
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	n = 0
	goto J
K:
	aL = aK
	goto L
M:
	aN = aM
	goto N
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	cI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cI != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a7 != cJ {
		F = a7
		goto aj
	}
	cK = Fn64(m, l0)
	a = m.M
	if cK < 0 {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = cL
aj:
	cM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cM+F<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cN != 35 {
		a9 = 0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + 1
	a9 = a8
al:
	p = a9
am:
	if p == 0 {
		goto c
	}
	cO = Fn165(m, l0)
	a = m.M
	if cO == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ba != cP {
		G = ba
		goto an
	}
	cQ = Fn64(m, l0)
	a = m.M
	if cQ < 0 {
		goto ao
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = cR
an:
	cS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(cS+G<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cT != 22 {
		bc = 0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	bc = bb
ap:
	bd = bc
aq:
	if bd == 0 {
		goto c
	}
	H = Fn165(m, l0)
	a = m.M
	if H == 0 {
		goto c
	}
	be = 0
	cU = *(*int32)(unsafe.Add(a, _consts[3]))
	cV = *(*int32)(unsafe.Add(a, uint32(p+12)))
	bf = 16
	bg = *(*int32)(unsafe.Add(a, uint32(p+bf)))
	cW = *(*int32)(unsafe.Add(a, uint32(H+28)))
	bh = *(*int32)(unsafe.Add(a, uint32(H+32)))
	cX = m.G0
	I = cX - bf
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = be
	bi = -5
	if bg == bi {
		goto ar
	}
	bj = bg + 1
as:
	bk = -5
	if bh == bk {
		goto at
	}
	bl = bh + 1
au:
	cY = Fn89(m, l0, cU, cV, bj, cW, bl, 16880213, be)
	a = m.M
	m.G0 = I + 16
	bm = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*int32)(unsafe.Add(a, uint32(cZ+88)))
	if bn == bm {
		bo = bm
		goto av
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	bo = c0
av:
	if bo == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	o = 0
	goto ad
ae:
	a1 = a0
	goto af
ag:
	a3 = a2
	goto ah
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	p = 0
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = 0
	goto aq
ar:
	bj = bi
	goto as
at:
	bl = bk
	goto au
}
func Fn369(m *base.Module, l0 int32) int32 {
	a := m.M
	var aZ, e, F, G, i, q, H, I, a0, J, K, L, N, a1, a2, O int32
	var a3, P, Q, a4, a5, a6, R, a7, a8, S, j, a9, T, ba, bb, U int32
	var r, V, bc, f, bd, be, W, bf, bg, X, bh, bi, Y, Z, aa, s int32
	var ab, bj, bk, bl, t, bm, ac, bn, ad, ae, af, bo, bp, bq, u, br int32
	var g, bs, bt, ag, ah, bu, bv, ai, bw, bx, by, bz, aj, k, ak, bA int32
	var al, v, bB, w, am, x, an, ao, l, ap, bC, aq, ar, bD, bE, bF int32
	var bG, bH, bI, bJ, b, n, bK, as, bL, at, bM, au, av, bN, bO, aw int32
	var bP, y, ax, bQ, bR, bS, z, bT, ay, bU, az, aA, A, aB, bV, bW int32
	var bX, B, bY, aC, bZ, aD, aE, aF, b0, aG, C, b1, D, aH, E, aI int32
	var aJ, o, aK, b2, aL, b3, b4, b5, b6, b7, b8, b9, c, aM, p, ca int32
	var aN, cb, aO, cc, aP, aQ, cd, ce, aR, cf, aS, aT, cg, ch, h, aU int32
	var ci, aV, cj, aW, ck, aX, cl, cm, aY, cn, co, d int32
	aZ = m.G0
	e = aZ - 16
	m.G0 = e
	F = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
	if G == 4000 {
		goto h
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
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a2 == 0 {
		goto q
	}
	O = l0 + 88
	a3 = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a3 + -1
	d = 0
a:
	m.G0 = e + 16
	return d
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, a1, 16891482)
	a = m.M
	goto i
p:
	q = m.G0
	H = *(*int32)(unsafe.Add(a, uint32(i+788)))
	I = 8192
	if uint32(H+I) < uint32(q) {
		N = 0
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if a0 != 0 {
		K = 1
		L = H
		goto s
	}
	Fn4007(m, i)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(i+788)))
	K = base.B2i32(uint32(q) <= uint32(J+I))
	L = J
s:
	N = K & base.B2i32(uint32(L+-16384) <= uint32(q))
r:
	m.G0 = q
	if N == 0 {
		goto i
	}
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	P = 12
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	if Q != a4 {
		R = Q
		goto t
	}
	a5 = Fn64(m, l0)
	a = m.M
	if a5 < 0 {
		goto u
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = a6
t:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+R<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(a8+28)))
	if S == 0 {
		goto j
	}
	j = S
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a9 != 1204 {
		goto w
	}
	T = 8
	ba = *(*int32)(unsafe.Add(a, uint32(j+T)))
	*(*int32)(unsafe.Add(a, uint32(l0+T))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(e+P))) = bb
	r = 1
k:
	if r == 0 {
		goto x
	}
	V = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bc + -1
y:
	co = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = co
	goto a
x:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != bd {
		goto l
	}
	be = Fn64(m, l0)
	a = m.M
	if -1 < be {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	W = l0 + 88
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bf + -1
	d = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = -1
	goto k
j:
	r = 0
	goto k
w:
	U = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if U != 0 {
		j = U
		goto v
	}
	goto j
l:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		X = l0 + 88
		bh = *(*int32)(unsafe.Add(a, uint32(X)))
		*(*int32)(unsafe.Add(a, uint32(X))) = bh + -1
		d = 0
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(bi+f<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	s = Fn264(m, l0)
	a = m.M
	if s == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ab != bj {
		t = ab
		goto z
	}
	bk = Fn64(m, l0)
	a = m.M
	if bk < 0 {
		goto A
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = bl
z:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(bm+t<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bn != 23 {
		ad = 0
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	ad = ac
B:
	ae = ad
C:
	if ae == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if af != bo {
		u = af
		goto D
	}
	bp = Fn64(m, l0)
	a = m.M
	if bp < 0 {
		goto E
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = bq
D:
	br = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(br+u<<2)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if bs != 1 {
		aj = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	bt = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ag = Fn793(m, bt)
	a = m.M
	if ag != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = 0
e:
	if k == 0 {
		goto d
	}
	ak = 0
	bA = Fn66(m, ak, 21, l0)
	a = m.M
	if bA == ak {
		goto d
	}
	al = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v+-1 < al {
		l = al
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = v<<2 + bB + -4
	am = v
G:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(an+-4) < 3 {
		goto H
	}
	if an != 0 {
		l = x
		goto n
	}
H:
	ao = am + -1
	if 0 < ao {
		w = w + -4
		am = ao
		goto G
	}
	l = x
n:
	if l != 0 {
		goto I
	}
	ap = l0 + 88
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bC + -1
	d = 0
	goto a
b:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn5197(m, ch, 16)
	a = m.M
	if h != 0 {
		goto J
	}
K:
	aY = l0 + 88
	cn = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cn + -1
	goto y
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	bO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bO == 0 {
		goto L
	}
	aw = l0 + 88
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bP + -1
	d = 0
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ae = 0
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = 0
	goto e
m:
	k = aj
	goto e
F:
	ah = Fn75(m, l0, ag)
	a = m.M
	if ah == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		k = 0
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bv = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ai = 20
	bw = *(*int32)(unsafe.Add(a, uint32(g+ai)))
	bx = *(*int32)(unsafe.Add(a, uint32(g+24)))
	by = *(*int32)(unsafe.Add(a, uint32(l0+ai)))
	bz = Fn3795(m, ah, 1, bu, bv, bw, bx, by)
	a = m.M
	aj = bz
	goto m
I:
	aq = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ar = 20
	bD = *(*int32)(unsafe.Add(a, uint32(l+ar)))
	bE = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0+ar)))
	if s != 0 {
		goto M
	}
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bH, 16889630)
	a = m.M
	n = bG
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	if n == 0 {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bK == 0 {
		goto b
	}
N:
	as = 0
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(bL+88)))
	if at == as {
		au = as
		goto O
	}
	bM = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bM
O:
	if au == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = l0 + 88
	bN = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bN + -1
	d = 0
	goto a
M:
	if aq == 0 {
		bI = 0
		bJ = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, bJ, 16889591)
		a = m.M
		n = bI
		goto f
	}
	b = Fn5197(m, bF, 36)
	a = m.M
	if b == 0 {
		n = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bE
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bD
	*(*int32)(unsafe.Add(a, uint32(b+24))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aa
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aq
	*(*int32)(unsafe.Add(a, uint32(b+4))) = s
	n = b
	goto f
L:
	y = Fn264(m, l0)
	a = m.M
	if y == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ax != bQ {
		z = ax
		goto P
	}
	bR = Fn64(m, l0)
	a = m.M
	if bR < 0 {
		goto Q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = bS
P:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(bT+z<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bU != 9 {
		az = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	az = ay
R:
	aA = az
S:
	if aA == 0 {
		goto c
	}
	A = Fn239(m, l0)
	a = m.M
	if A == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aB != bV {
		B = aB
		goto T
	}
	bW = Fn64(m, l0)
	a = m.M
	if bW < 0 {
		goto U
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = bX
T:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(bY+B<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bZ != 10 {
		aD = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aD = aC
V:
	aE = aD
W:
	if aE == 0 {
		goto c
	}
	aF = 0
	b0 = Fn66(m, aF, 21, l0)
	a = m.M
	if b0 == aF {
		goto c
	}
	aG = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if C+-1 < aG {
		o = aG
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = C<<2 + b1 + -4
	aH = C
X:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(aI+-4) < 3 {
		goto Y
	}
	if aI != 0 {
		o = E
		goto o
	}
Y:
	aJ = aH + -1
	if 0 < aJ {
		D = D + -4
		aH = aJ
		goto X
	}
	o = E
o:
	if o != 0 {
		goto Z
	}
	aK = l0 + 88
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = b2 + -1
	d = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	ce = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ce == 0 {
		goto aa
	}
	aR = l0 + 88
	cf = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cf + -1
	d = 0
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = 0
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aE = 0
	goto W
Z:
	aL = 20
	b3 = *(*int32)(unsafe.Add(a, uint32(o+aL)))
	b4 = *(*int32)(unsafe.Add(a, uint32(o+24)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	if y != 0 {
		goto ab
	}
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, b7, 16786829)
	a = m.M
	p = b6
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	if p == 0 {
		goto ac
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ca == 0 {
		goto b
	}
ac:
	aN = 0
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*int32)(unsafe.Add(a, uint32(cb+88)))
	if aO == aN {
		aP = aN
		goto ad
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aP = cc
ad:
	if aP == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aQ = l0 + 88
	cd = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cd + -1
	d = 0
	goto a
ab:
	if A == 0 {
		b8 = 0
		b9 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, b9, 16786869)
		a = m.M
		p = b8
		goto g
	}
	c = Fn5197(m, b5, 36)
	a = m.M
	if c == 0 {
		p = 0
		goto g
	}
	aM = 24
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	*(*int32)(unsafe.Add(a, uint32(c+32))) = b4
	*(*int32)(unsafe.Add(a, uint32(c+28))) = b3
	*(*int32)(unsafe.Add(a, uint32(c+aM))) = Z
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aa
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+8))) = A
	*(*int32)(unsafe.Add(a, uint32(c+4))) = y
	p = c
	goto g
aa:
	aS = Fn370(m, l0)
	a = m.M
	if aS != 0 {
		aT = aS
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	aT = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	goto b
J:
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(h+aU))) = cg
	ci = *(*int32)(unsafe.Add(a, uint32(l0+aU)))
	aV = ci + f<<2
	cj = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = 28
	ck = *(*int32)(unsafe.Add(a, uint32(cj+aW)))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = ck
	*(*int32)(unsafe.Add(a, uint32(h))) = 1204
	aX = 8
	cl = *(*int32)(unsafe.Add(a, uint32(l0+aX)))
	*(*int32)(unsafe.Add(a, uint32(h+aX))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(cm+aW))) = h
	goto K
}
func Fn440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aH, c, T, aI, U, j, aJ, aK, aL, aM, f, V, aN, W, X, Y int32
	var b, aO, u, Z, aP, aQ, aR, aS, aT, g, k, l, v, aa, aU, ab int32
	var q, r, ac, aV, aW, aX, aY, n, h, z, ad, ae, A, af, w, aZ int32
	var ag, o, ah, e, B, ai, aj, C, ak, a0, x, y, D, E, al, a1 int32
	var F, am, a2, G, a3, an, ao, H, I, ap, a4, aq, a5, ar, J, a6 int32
	var as, at, K, L, au, a7, a8, av, N, a9, aw, ax, p, ay, az, s int32
	var t, ba, bb, bc, O, P, i, aA, bd, aB, aC, aD, aE, Q, aF, aG int32
	var R, S, d int32
	_, _, _, _, _, _ = aT, aV, a3, a6, a9, ba
	aH = m.G0
	c = aH - 48
	m.G0 = c
	if l1 == 0 {
		goto j
	}
	T = 0
	aI = Fn3308(m, l2, l3, 1, T, T)
	a = m.M
	d = aI
a:
	m.G0 = c + 48
	return d
j:
	if 357913941 < uint32(l3) {
		d = 0
		goto a
	}
	U = 0
	j = l3 * 6
	if -1 < j {
		goto k
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aK, 16883995)
	a = m.M
	b = aJ
c:
	if b == 0 {
		d = U
		goto a
	}
	aO = m.G0
	u = aO - 16
	m.G0 = u
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aP&8 != 0 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	aT = Fn4454(m, aS, 16920993, u)
	a = m.M
	g = aR
m:
	m.G0 = u + 16
	if g == 0 {
		d = U
		goto a
	}
	k = l2 + l3
	if uint32(k) <= uint32(l2) {
		O = g
		goto g
	}
	l = g
	v = l2
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aa == 92 {
		goto o
	}
	n = l
	h = v
	z = aa
p:
	if base.I32_extend8_s(z) <= -1 {
		goto q
	}
	ad = h
	ae = z
	A = n
r:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ae)
	af = 1
	s = A + af
	t = ad + af
d:
	if uint32(t) < uint32(k) {
		l = s
		v = t
		goto n
	}
	O = s
g:
	P = 0
	i = Fn3402(m, g, O-g, P, P, c+44, c+40)
	a = m.M
	if l4 == P {
		goto b
	}
	if i == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aA == 0 {
		goto b
	}
	bd = Fn441(m, l0, g, aA, l4)
	a = m.M
	if -1 < bd {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		d = 0
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	Q = 0
	if aE == Q {
		R = Q
		S = i
		goto e
	}
	d = Q
	goto a
k:
	if j == 0 {
		b = 19690960
		goto c
	}
	if !(uint32(j) < 2147483631) {
		aL = 0
		aM = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aM, 16905618)
		a = m.M
		b = aL
		goto c
	}
	f = Fn2589(m, j+17)
	a = m.M
	if f == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < V {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = V + 1
t:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = j
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(f+j+16))) = uint8(aN)
	X = f
u:
	Y = X
v:
	b = Y
	goto c
s:
	W = Fn4493(m)
	a = m.M
	if W != 0 {
		X = W
		goto u
	}
	Y = 0
	goto v
l:
	g = b + 16
	goto m
e:
	Fn2323(m, S)
	a = m.M
	d = R
	goto a
w:
	ba = 0
	bb = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(bb)
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	O = l + 6
	goto g
q:
	if uint32(k) <= uint32(h) {
		o = h
		goto i
	}
	w = h
x:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if -1 < aZ {
		o = w
		goto i
	}
	ag = w + 1
	if ag != k {
		w = ag
		goto x
	}
	o = k
i:
	ah = 0
	e = Fn3308(m, h, o-h, 1, ah, ah)
	a = m.M
	if e != 0 {
		goto y
	}
	B = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		d = B
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj == 0 {
		R = B
		S = b
		goto e
	}
	d = B
	goto a
o:
	aU = 92
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aU)
	ab = 1
	q = l + ab
	r = v + ab
	if uint32(k) <= uint32(r) {
		goto w
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if -1 < ac {
		ad = r
		ae = ac
		A = q
		goto r
	}
	aV = 0
	aW = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	n = l + 6
	h = r
	z = aY
	goto p
y:
	C = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if C&32 == 0 {
		goto z
	}
	if C&64 != 0 {
		goto A
	}
	ak = 28
B:
	x = e + ak
C:
	y = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if y < 1 {
		p = n
		goto f
	}
	switch int32(uint32(C)>>2)&7 + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	K = n
	L = x
	au = y
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	a8 = m.G0
	av = 16
	N = a8 - av
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = c
	a9 = Fn9518(m, K, 16782049, c)
	a = m.M
	m.G0 = N + av
	aw = K + 10
	ax = au + -1
	if ax != 0 {
		K = aw
		L = L + 4
		au = ax
		goto F
	}
	p = aw
f:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		s = p
		t = o
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		s = p
		t = o
		goto d
	}
	Fn2323(m, e)
	a = m.M
	s = p
	t = o
	goto d
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	x = a0
	goto C
A:
	ak = 20
	goto B
E:
	H = n
	I = x
	ap = y
G:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a4
	aq = c + 32
	a5 = m.G0
	ar = 16
	J = a5 - ar
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aq
	a6 = Fn9518(m, H, 16782049, aq)
	a = m.M
	m.G0 = J + ar
	as = H + 10
	at = ap + -1
	if at != 0 {
		H = as
		I = I + 2
		ap = at
		goto G
	}
	p = as
	goto f
D:
	D = n
	E = x
	al = y
H:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a1
	F = 16
	am = c + F
	a2 = m.G0
	G = a2 - F
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = am
	a3 = Fn9518(m, D, 16782049, am)
	a = m.M
	m.G0 = G + F
	an = D + 10
	ao = al + -1
	if ao != 0 {
		D = an
		E = E + 1
		al = ao
		goto H
	}
	p = an
	goto f
b:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(aF <= 1073741823) {
		d = i
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		d = i
		goto a
	}
	R = i
	S = b
	goto e
}
func Fn668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, W, B, n, d, f, g, h, o, aA, C, X, D, Y int32
	var i, aB, q, E, Z, p, r, s, F, G, j, aC, aD, aa, ab, t int32
	var aE, aF, ac, H, aG, u, ad, ae, af, I, J, K, ag, v, aH, ah int32
	var k, ai, w, L, N, aj, x, aI, aJ, ak, al, am, an, O, P, ao int32
	var aK, aL, ap, aq, Q, R, aM, ar, S, T, as, y, aN, at, z, au int32
	var av, U, V, aw, aO, aP, ax, ay, az, e, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	b = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = l + b
	if c < W {
		goto j
	}
	B = W
k:
	n = l2 + 24
	d = l0 + l1
	f = -1
	g = l0 + c + f
	h = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if aA == 0 {
		goto l
	}
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	C = c - h
	if C < b {
		goto m
	}
	X = C
n:
	D = 1
	Y = X - b + D
	i = g
c:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(n+aB&63))))
	E = i + q
	if q != 0 {
		goto o
	}
	Z = 5
p:
	switch Z {
	case 0:
		i = E
		goto c
	default:
		e = f
	case 5:
		goto q
	}
a:
	return e
j:
	B = c
	goto k
d:
	return r + (0 - c) + 1 - l0
b:
	return A - l0
l:
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	if h < l {
		goto r
	}
	J = h
s:
	K = 0 - c
	if c <= b {
		goto t
	}
	ag = -1
	v = g
e:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+aH&63))))
	k = v + ah
	if ah != 0 {
		goto u
	}
	ai = 17
v:
	switch ai {
	case 0:
		v = k
		goto e
	default:
		e = ag
		goto a
	case 17:
		goto w
	}
m:
	X = b
	goto n
q:
	p = 0
	r = E
	s = i + (D - c) + q
	F = i + (D - b) + q
x:
	if p < b {
		goto y
	}
	G = p
z:
	if c <= G {
		goto f
	}
	j = G
A:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o+j))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	if aC != aD {
		goto B
	}
	aa = j + 1
	if c == aa {
		goto f
	}
	j = aa
	goto A
o:
	Z = base.B2i32(uint32(d) <= uint32(E))
	goto p
g:
	if uint32(I) < uint32(d) {
		i = I
		goto c
	}
	e = f
	goto a
C:
	I = af
	goto g
f:
	if b <= p {
		goto d
	}
	t = p
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o+t))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	if aE != aF {
		goto E
	}
	ac = t + 1
	if b == ac {
		goto d
	}
	t = ac
	goto D
y:
	G = b
	goto z
B:
	if j < B {
		goto F
	}
	ab = F + j
G:
	I = ab
	goto g
F:
	ab = r + l
	goto G
E:
	H = r + h
	if uint32(d) <= uint32(H) {
		e = f
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n+aG&63))))
	if u < Y {
		goto H
	}
	ad = u
I:
	if u != 0 {
		goto J
	}
	ae = 0
K:
	af = H + ae
	if u == 0 {
		p = C
		r = af
		s = s + h
		F = F + h
		goto x
	}
	goto C
H:
	ad = Y
	goto I
J:
	ae = ad
	goto K
r:
	J = l
	goto s
t:
	if 0 < b {
		goto L
	}
	R = g
M:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+aM&63))))
	S = R + ar
	if ar != 0 {
		goto N
	}
	T = 17
O:
	if T == 0 {
		R = S
		goto M
	}
	if T != 17 {
		e = f
		goto a
	}
	A = S + K + 1
	goto b
w:
	w = k + K + 1
	L = w
	N = o
	aj = c
	x = 0
P:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N+b))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+b))))
	if aI == aJ {
		goto Q
	}
	if b-x < B {
		goto R
	}
	ak = k - x + 1
S:
	Q = ak
T:
	if uint32(Q) < uint32(d) {
		v = Q
		goto e
	}
	e = ag
	goto a
u:
	ai = base.B2i32(uint32(d) <= uint32(k))
	goto v
U:
	if b < 1 {
		A = w
		goto b
	}
	O = w
	P = o
	ao = b
V:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aK != aL {
		goto W
	}
	ap = 1
	aq = ao + -1
	if aq == 0 {
		A = w
		goto b
	}
	O = O + ap
	P = P + ap
	ao = aq
	goto V
Q:
	al = 1
	am = -1
	an = aj + am
	if b != an {
		L = L + al
		N = N + al
		aj = an
		x = x + am
		goto P
	}
	goto U
R:
	ak = k + l
	goto S
W:
	Q = k + J
	goto T
L:
	as = -1
	y = g
h:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n+aN&63))))
	z = y + at
	if at != 0 {
		goto X
	}
	au = 17
Y:
	switch au {
	case 0:
		y = z
		goto h
	default:
		e = as
		goto a
	case 17:
		goto Z
	}
N:
	T = base.B2i32(uint32(d) <= uint32(S))
	goto O
i:
	e = as
	goto a
Z:
	av = z + K + 1
	U = av
	V = o
	aw = b
aa:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aO != aP {
		goto ab
	}
	ax = 1
	ay = aw + -1
	if ay == 0 {
		A = av
		goto b
	}
	U = U + ax
	V = V + ax
	aw = ay
	goto aa
X:
	au = base.B2i32(uint32(d) <= uint32(z))
	goto Y
ab:
	az = z + J
	if uint32(az) < uint32(d) {
		y = az
		goto h
	}
	goto i
	goto i
}
func Fn766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, W, B, n, d, f, g, h, o, aA, C, X, D, Y int32
	var i, aB, q, E, Z, p, r, s, F, G, j, aC, aD, aa, ab, t int32
	var aE, aF, ac, H, aG, u, ad, ae, af, I, J, K, ag, v, aH, ah int32
	var k, ai, w, L, N, aj, x, aI, aJ, ak, al, am, an, O, P, ao int32
	var aK, aL, ap, aq, Q, R, aM, ar, S, T, as, y, aN, at, z, au int32
	var av, U, V, aw, aO, aP, ax, ay, az, e, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	b = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = l + b
	if c < W {
		goto j
	}
	B = W
k:
	n = l2 + 24
	d = l0 + l1
	f = -1
	g = l0 + c + f
	h = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if aA == 0 {
		goto l
	}
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	C = c - h
	if C < b {
		goto m
	}
	X = C
n:
	D = 1
	Y = X - b + D
	i = g
c:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(n+aB&63))))
	E = i + q
	if q != 0 {
		goto o
	}
	Z = 5
p:
	switch Z {
	case 0:
		i = E
		goto c
	default:
		e = f
	case 5:
		goto q
	}
a:
	return e
j:
	B = c
	goto k
d:
	return r + (0 - c) + 1 - l0
b:
	return A - l0
l:
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	if h < l {
		goto r
	}
	J = h
s:
	K = 0 - c
	if c <= b {
		goto t
	}
	ag = -1
	v = g
e:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+aH&63))))
	k = v + ah
	if ah != 0 {
		goto u
	}
	ai = 17
v:
	switch ai {
	case 0:
		v = k
		goto e
	default:
		e = ag
		goto a
	case 17:
		goto w
	}
m:
	X = b
	goto n
q:
	p = 0
	r = E
	s = i + (D - c) + q
	F = i + (D - b) + q
x:
	if p < b {
		goto y
	}
	G = p
z:
	if c <= G {
		goto f
	}
	j = G
A:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o+j))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	if aC != aD {
		goto B
	}
	aa = j + 1
	if c == aa {
		goto f
	}
	j = aa
	goto A
o:
	Z = base.B2i32(uint32(d) <= uint32(E))
	goto p
g:
	if uint32(I) < uint32(d) {
		i = I
		goto c
	}
	e = f
	goto a
C:
	I = af
	goto g
f:
	if b <= p {
		goto d
	}
	t = p
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o+t))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	if aE != aF {
		goto E
	}
	ac = t + 1
	if b == ac {
		goto d
	}
	t = ac
	goto D
y:
	G = b
	goto z
B:
	if j < B {
		goto F
	}
	ab = F + j
G:
	I = ab
	goto g
F:
	ab = r + l
	goto G
E:
	H = r + h
	if uint32(d) <= uint32(H) {
		e = f
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n+aG&63))))
	if u < Y {
		goto H
	}
	ad = u
I:
	if u != 0 {
		goto J
	}
	ae = 0
K:
	af = H + ae
	if u == 0 {
		p = C
		r = af
		s = s + h
		F = F + h
		goto x
	}
	goto C
H:
	ad = Y
	goto I
J:
	ae = ad
	goto K
r:
	J = l
	goto s
t:
	if 0 < b {
		goto L
	}
	R = g
M:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+aM&63))))
	S = R + ar
	if ar != 0 {
		goto N
	}
	T = 17
O:
	if T == 0 {
		R = S
		goto M
	}
	if T != 17 {
		e = f
		goto a
	}
	A = S + K + 1
	goto b
w:
	w = k + K + 1
	L = w
	N = o
	aj = c
	x = 0
P:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N+b))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+b))))
	if aI == aJ {
		goto Q
	}
	if b-x < B {
		goto R
	}
	ak = k - x + 1
S:
	Q = ak
T:
	if uint32(Q) < uint32(d) {
		v = Q
		goto e
	}
	e = ag
	goto a
u:
	ai = base.B2i32(uint32(d) <= uint32(k))
	goto v
U:
	if b < 1 {
		A = w
		goto b
	}
	O = w
	P = o
	ao = b
V:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aK != aL {
		goto W
	}
	ap = 1
	aq = ao + -1
	if aq == 0 {
		A = w
		goto b
	}
	O = O + ap
	P = P + ap
	ao = aq
	goto V
Q:
	al = 1
	am = -1
	an = aj + am
	if b != an {
		L = L + al
		N = N + al
		aj = an
		x = x + am
		goto P
	}
	goto U
R:
	ak = k + l
	goto S
W:
	Q = k + J
	goto T
L:
	as = -1
	y = g
h:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n+aN&63))))
	z = y + at
	if at != 0 {
		goto X
	}
	au = 17
Y:
	switch au {
	case 0:
		y = z
		goto h
	default:
		e = as
		goto a
	case 17:
		goto Z
	}
N:
	T = base.B2i32(uint32(d) <= uint32(S))
	goto O
i:
	e = as
	goto a
Z:
	av = z + K + 1
	U = av
	V = o
	aw = b
aa:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aO != aP {
		goto ab
	}
	ax = 1
	ay = aw + -1
	if ay == 0 {
		A = av
		goto b
	}
	U = U + ax
	V = V + ax
	aw = ay
	goto aa
X:
	au = base.B2i32(uint32(d) <= uint32(z))
	goto Y
ab:
	az = z + J
	if uint32(az) < uint32(d) {
		y = az
		goto h
	}
	goto i
	goto i
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, W, B, n, d, f, g, h, o, aA, C, X, D, Y int32
	var i, aB, q, E, Z, p, r, s, F, G, j, aC, aD, aa, ab, t int32
	var aE, aF, ac, H, aG, u, ad, ae, af, I, J, K, ag, v, aH, ah int32
	var k, ai, w, L, N, aj, x, aI, aJ, ak, al, am, an, O, P, ao int32
	var aK, aL, ap, aq, Q, R, aM, ar, S, T, as, y, aN, at, z, au int32
	var av, U, V, aw, aO, aP, ax, ay, az, e, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	b = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = l + b
	if c < W {
		goto j
	}
	B = W
k:
	n = l2 + 24
	d = l0 + l1
	f = -1
	g = l0 + c + f
	h = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if aA == 0 {
		goto l
	}
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	C = c - h
	if C < b {
		goto m
	}
	X = C
n:
	D = 1
	Y = X - b + D
	i = g
c:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(n+aB&63))))
	E = i + q
	if q != 0 {
		goto o
	}
	Z = 5
p:
	switch Z {
	case 0:
		i = E
		goto c
	default:
		e = f
	case 5:
		goto q
	}
a:
	return e
j:
	B = c
	goto k
d:
	return r + (0 - c) + 1 - l0
b:
	return A - l0
l:
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	if h < l {
		goto r
	}
	J = h
s:
	K = 0 - c
	if c <= b {
		goto t
	}
	ag = -1
	v = g
e:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+aH&63))))
	k = v + ah
	if ah != 0 {
		goto u
	}
	ai = 17
v:
	switch ai {
	case 0:
		v = k
		goto e
	default:
		e = ag
		goto a
	case 17:
		goto w
	}
m:
	X = b
	goto n
q:
	p = 0
	r = E
	s = i + (D - c) + q
	F = i + (D - b) + q
x:
	if p < b {
		goto y
	}
	G = p
z:
	if c <= G {
		goto f
	}
	j = G
A:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o+j))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	if aC != aD {
		goto B
	}
	aa = j + 1
	if c == aa {
		goto f
	}
	j = aa
	goto A
o:
	Z = base.B2i32(uint32(d) <= uint32(E))
	goto p
g:
	if uint32(I) < uint32(d) {
		i = I
		goto c
	}
	e = f
	goto a
C:
	I = af
	goto g
f:
	if b <= p {
		goto d
	}
	t = p
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o+t))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	if aE != aF {
		goto E
	}
	ac = t + 1
	if b == ac {
		goto d
	}
	t = ac
	goto D
y:
	G = b
	goto z
B:
	if j < B {
		goto F
	}
	ab = F + j
G:
	I = ab
	goto g
F:
	ab = r + l
	goto G
E:
	H = r + h
	if uint32(d) <= uint32(H) {
		e = f
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n+aG&63))))
	if u < Y {
		goto H
	}
	ad = u
I:
	if u != 0 {
		goto J
	}
	ae = 0
K:
	af = H + ae
	if u == 0 {
		p = C
		r = af
		s = s + h
		F = F + h
		goto x
	}
	goto C
H:
	ad = Y
	goto I
J:
	ae = ad
	goto K
r:
	J = l
	goto s
t:
	if 0 < b {
		goto L
	}
	R = g
M:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+aM&63))))
	S = R + ar
	if ar != 0 {
		goto N
	}
	T = 17
O:
	if T == 0 {
		R = S
		goto M
	}
	if T != 17 {
		e = f
		goto a
	}
	A = S + K + 1
	goto b
w:
	w = k + K + 1
	L = w
	N = o
	aj = c
	x = 0
P:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N+b))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+b))))
	if aI == aJ {
		goto Q
	}
	if b-x < B {
		goto R
	}
	ak = k - x + 1
S:
	Q = ak
T:
	if uint32(Q) < uint32(d) {
		v = Q
		goto e
	}
	e = ag
	goto a
u:
	ai = base.B2i32(uint32(d) <= uint32(k))
	goto v
U:
	if b < 1 {
		A = w
		goto b
	}
	O = w
	P = o
	ao = b
V:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aK != aL {
		goto W
	}
	ap = 1
	aq = ao + -1
	if aq == 0 {
		A = w
		goto b
	}
	O = O + ap
	P = P + ap
	ao = aq
	goto V
Q:
	al = 1
	am = -1
	an = aj + am
	if b != an {
		L = L + al
		N = N + al
		aj = an
		x = x + am
		goto P
	}
	goto U
R:
	ak = k + l
	goto S
W:
	Q = k + J
	goto T
L:
	as = -1
	y = g
h:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n+aN&63))))
	z = y + at
	if at != 0 {
		goto X
	}
	au = 17
Y:
	switch au {
	case 0:
		y = z
		goto h
	default:
		e = as
		goto a
	case 17:
		goto Z
	}
N:
	T = base.B2i32(uint32(d) <= uint32(S))
	goto O
i:
	e = as
	goto a
Z:
	av = z + K + 1
	U = av
	V = o
	aw = b
aa:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aO != aP {
		goto ab
	}
	ax = 1
	ay = aw + -1
	if ay == 0 {
		A = av
		goto b
	}
	U = U + ax
	V = V + ax
	aw = ay
	goto aa
X:
	au = base.B2i32(uint32(d) <= uint32(z))
	goto Y
ab:
	az = z + J
	if uint32(az) < uint32(d) {
		y = az
		goto h
	}
	goto i
	goto i
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, H, aZ, s, I, g, Z, aa, ab, ac, a0, a1, t, a2, a3, a4 int32
	var J, K, a5, ad, a6, ae, af, u, a7, L, c, h, ag, v, ah, ai int32
	var aj, ak, al, N, d, l, am, an, ao, a8, ap, w, x, aq, O, P int32
	var ar, as, Q, n, o, at, au, y, z, av, aw, ax, ay, az, aA, i int32
	var aB, R, p, S, q, j, a9, ba, bb, bc, e, aC, bd, aD, aE, aF int32
	var b, T, A, B, r, aG, aH, aI, be, aJ, U, V, W, aK, bf, bg int32
	var aL, X, C, aM, aN, Y, aO, aP, aQ, aR, k, D, aS, E, aT, F int32
	var aU, G, aV, aW, aX, f int32
	aY = m.G0
	H = aY - 16
	m.G0 = H
	if l3 == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	I = aZ
d:
	g = 0
	Z = Fn4625(m, l1, l2, g, l3, 19575820, g, 1, g, g, H+12)
	a = m.M
	if Z == g {
		f = g
		goto a
	}
	aa = Z
	ab = I
l:
	ac = 0
	if l2 == ac-ab {
		c = 8
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a1 = m.G0
	t = a1 - 16
	m.G0 = t
	a2 = Fn1789(m, a0, t+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if a3 == 0 {
		J = a2
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, a4, 16788227)
	a = m.M
	J = -1
m:
	m.G0 = t + 16
	if J != -1 {
		c = J
		goto e
	}
	K = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if ad == K {
		ae = K
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = a6
n:
	if ae != 0 {
		f = K
		goto a
	}
	af = -1
	u = l0 + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = u + a7
	if uint32(u) < uint32(L) {
		O = u
		P = L
		ar = af
		goto f
	}
	ah = u
	ai = L
	aj = 0
	ak = af
o:
	i = ah
	aB = 1
	R = 0
	p = ai
	S = aj
	q = ak
p:
	if R^2147483647 < S {
		goto b
	}
	j = R + S
	if -1 < j {
		goto q
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ba, 16883995)
	a = m.M
	b = a9
c:
	if aB|base.B2i32(b == 0) != 0 {
		f = b
		goto a
	}
	T = b + 16
	if q < 1 {
		goto r
	}
	A = i
	B = 0
	r = T
s:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aG == 9 {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aG)
	aH = 1
	aI = r + aH
	be = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch be + -10 {
	case 0, 3:
		goto u
	default:
		V = B + aH
		W = aI
	}
g:
	aK = A + 1
	if aK != p {
		A = aK
		B = V
		r = W
		goto s
	}
	f = b
a:
	m.G0 = H + 16
	return f
k:
	s = 0
	if l1 == s {
		I = s
		goto d
	}
	if uint32(l2) < 2 {
		aa = l1
		ab = s
		goto l
	}
	I = s
	goto d
r:
	aL = (p - i) & 3
	if aL != 0 {
		goto v
	}
	aQ = i
	aR = T
w:
	if 4294967292 < uint32(i-p) {
		f = b
		goto a
	}
	k = aQ
	D = aR
x:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aS == 9 {
		E = D
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aS)
	E = D + 1
y:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if aT == 9 {
		F = E
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aT)
	F = E + 1
z:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if aU == 9 {
		G = F
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aU)
	G = F + 1
A:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if aV == 9 {
		aW = G
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aV)
	aW = G + 1
B:
	aX = k + 4
	if aX != p {
		k = aX
		D = aW
		goto x
	}
	f = b
	goto a
b:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bg, 16876216)
	a = m.M
	f = bf
	goto a
h:
	i = aw
	aB = 0
	R = ax
	p = ay
	S = az
	q = aA
	goto p
f:
	as = 0
	Q = O
	n = as
	o = as
C:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if at != 9 {
		goto D
	}
	y = n
	z = o
i:
	av = Q + 1
	if av != P {
		Q = av
		n = y
		o = z
		goto C
	}
	aw = O
	ax = y
	ay = P
	az = z
	aA = ar
	goto h
E:
	if c < 1 {
		O = h
		P = v
		ar = c
		goto f
	}
	al = 0
	N = h
	d = al
	l = al
	am = ag
F:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if an == 9 {
		goto G
	}
	if d == 2147483647 {
		goto b
	}
	ao = d + 1
	switch an + -10 {
	case 0, 3:
		goto H
	default:
		w = ao
		x = l
	}
j:
	aq = am + -1
	if aq != 0 {
		N = N + 1
		d = w
		l = x
		am = aq
		goto F
	}
	aw = h
	ax = w
	ay = v
	az = x
	aA = c
	goto h
e:
	h = l0 + 16
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = h + ag
	if uint32(h) < uint32(v) {
		goto E
	}
	ah = h
	ai = v
	aj = ac
	ak = c
	goto o
G:
	a8 = base.I32_rem_s(d, c)
	ap = c - a8
	if ap^2147483647 < d {
		goto b
	}
	w = ap + d
	x = l
	goto j
H:
	if 2147483646-d < l {
		goto b
	}
	w = 0
	x = ao + l
	goto j
D:
	if n == 2147483647 {
		goto b
	}
	au = n + 1
	switch at + -10 {
	case 0, 3:
	default:
		y = au
		z = o
		goto i
	}
	if 2147483646-n < o {
		goto b
	}
	y = 0
	z = au + o
	goto i
q:
	if j == 0 {
		b = 19690960
		goto c
	}
	if !(uint32(j) < 2147483631) {
		bb = 0
		bc = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, bc, 16905618)
		a = m.M
		b = bb
		goto c
	}
	e = Fn2589(m, j+17)
	a = m.M
	if e == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	aC = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < aC {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = aC + 1
J:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = j
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(e+j+16))) = uint8(bd)
	aE = e
K:
	aF = aE
L:
	b = aF
	goto c
I:
	aD = Fn4493(m)
	a = m.M
	if aD != 0 {
		aE = aD
		goto K
	}
	aF = 0
	goto L
t:
	aJ = base.I32_rem_s(B, q)
	U = q - aJ
	if U == 0 {
		goto M
	}
	base.MemoryFill(m, r, int32(32), U)
M:
	V = U + B
	W = r + q - aJ
	goto g
u:
	V = 0
	W = aI
	goto g
v:
	X = i
	C = T
	aM = aL
N:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aN == 9 {
		Y = C
		goto O
	}
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aN)
	Y = C + 1
O:
	aO = X + 1
	aP = aM + -1
	if aP != 0 {
		X = aO
		C = Y
		aM = aP
		goto N
	}
	aQ = aO
	aR = Y
	goto w
}
func Fn1585(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, ai, q, aj, r, b, s, t, u, v, c, w, x, y, z, d int32
	var A, B, C, e, D, E, F, f, G, H, I, g, J, K, L, h int32
	var N, O, P, i, Q, R, S, j, T, U, V, k, W, X, Y, l int32
	var Z, aa, ab, n, ac, ad, ae, af, o, ag, ah int32
	p = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if uint32(p) < 2 {
	} else {
		ai = *(*int32)(unsafe.Add(a, _consts[10]))
		q = ai + p&4095<<3
		aj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
		if aj != l0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11]))) = 0
		}
		*(*int32)(unsafe.Add(a, uint32(l0+72))) = 1
	}
	r = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if b == s {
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
	v = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if c == w {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = y
			if y != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	z = l0 + 52
	d = *(*int32)(unsafe.Add(a, uint32(z)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = B
			if B != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	C = l0 + 28
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = E
			if E != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	F = l0 + 32
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = H
			if H != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	I = l0 + 40
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(I))) = 0
		J = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = K
			if K != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	L = l0 + 44
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(L))) = 0
		N = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = O
			if O != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	P = l0 + 36
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(P))) = 0
		Q = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = R
			if R != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	S = l0 + 56
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(S))) = 0
		T = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = U
			if U != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	V = l0 + 60
	k = *(*int32)(unsafe.Add(a, uint32(V)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(V))) = 0
		W = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < W {
		} else {
			X = W + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = X
			if X != 0 {
			} else {
				Fn2323(m, k)
				a = m.M
			}
		}
	}
	Y = l0 + 64
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Y))) = 0
		Z = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = aa
			if aa != 0 {
			} else {
				Fn2323(m, l)
				a = m.M
			}
		}
	}
	ab = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = 19697544
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
	} else {
		ae = ad + -1
		*(*int32)(unsafe.Add(a, uint32(n))) = ae
		if ae != 0 {
		} else {
			Fn2323(m, n)
			a = m.M
		}
	}
	af = l0 + 20
	o = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ac
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
	} else {
		ah = ag + -1
		*(*int32)(unsafe.Add(a, uint32(o))) = ah
		if ah != 0 {
		} else {
			Fn2323(m, o)
			a = m.M
		}
	}
	return 0
}
func Fn1682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, b, s, W, bs, bt, bu, X, Y, B, Z, aa, bv, bw, ab, ac int32
	var c, ad, bx, ae, af, ag, ah, ai, aj, C, ak, by, al, bz, e, D int32
	var d, am, an, ao, E, ap, F, aq, ar, bA, as, at, au, av, t, u int32
	var aw, ax, ay, j, az, f, v, aA, aB, aC, G, aD, aE, aF, w, aG int32
	var H, aH, aI, bB, aJ, aK, aL, aM, n, aN, aO, aP, aQ, p, x, bC int32
	var I, bD, bE, aR, q, y, bF, aS, aT, aU, aV, aW, o, aX, aY, bG int32
	var aZ, a0, a1, bH, a2, bI, z, g, a3, J, a4, a5, k, a6, a7, h int32
	var K, A, a8, a9, bJ, i, ba, bb, L, bc, N, O, bd, be, bf, P int32
	var bg, bK, bh, Q, R, S, bL, bi, r, bj, bk, bl, bM, bN, bO, bm int32
	var bP, bQ, bR, bS, T, bn, U, bT, bU, bV, bo, bp, bq, bW, br, l int32
	_ = bS
	V = l1 + 12
	b = l2
x:
	if b == 0 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if W == 19608144 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(W+84)))
	if bs&268435456 != 0 {
		goto h
	}
y:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bu, 16898219)
	a = m.M
	e = bt
i:
	D = 0
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if d < d {
		E = d
		goto j
	}
	if d <= -1 {
		goto z
	}
	E = d
j:
	ap = E - D
	if 1 <= ap {
		goto A
	}
	t = -1
B:
	if t != -2 {
		goto C
	}
	u = 0
	if e == u {
		l = u
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		l = u
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax == 0 {
		br = e
		goto k
	}
	l = u
a:
	return l
D:
	Fn2323(m, br)
	a = m.M
	return 0
h:
	X = 19608144
	Y = 0
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	if B&4 == Y {
		ac = Z
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, _consts[14]))
	bv = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	bw = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	ab = bv + bw
	ac = Z + ab<<2 + (ab+3)&-4 + 4
E:
	c = Fn4589(m, ac, (int32(uint32(B)>>14)&1+base.B2i32(B&24 != Y))<<3)
	a = m.M
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = X
	ad = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = ad + 1
F:
	Fn2386(m, c)
	a = m.M
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if bx&4 == 0 {
		goto l
	}
	Fn2054(m, c, X)
	a = m.M
l:
	if c == 0 {
		e = 0
		goto i
	}
	if s == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ae + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = s
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 1
G:
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+3836)))
	ai = ah + 4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	C = c + -8
	*(*int32)(unsafe.Add(a, uint32(aj))) = C
	ak = c + -4
	by = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj | by&3
	*(*int64)(unsafe.Add(a, uint32(c+24))) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = b
	al = ag + 3824
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai))) = C
	e = c
	goto i
k:
	goto D
C:
	if e != 0 {
		goto H
	}
	h = e
d:
	K = 0
	if h == K {
		l = K
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if A == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a8 + 1
n:
	*(*int32)(unsafe.Add(a, uint32(h+20))) = A
	a9 = 24
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+a9)))
	*(*int32)(unsafe.Add(a, uint32(h+a9))) = bJ
	i = Fn1678(m, l0, h, 0)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto o
	}
	Fn2323(m, h)
	a = m.M
o:
	if i == 0 {
		l = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if L == 19619052 {
		goto p
	}
	bc = 19619052
	N = *(*int32)(unsafe.Add(a, uint32(L+172)))
	if N != 0 {
		goto I
	}
	O = L
J:
	if O != bc {
		goto K
	}
	R = 1
q:
	if R != 0 {
		goto p
	}
	return i
z:
	am = d + d
	an = 0
	if an < am {
		goto L
	}
	ao = an
M:
	E = ao
	goto j
L:
	ao = am
	goto M
A:
	F = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aq = int32(uint32(F)>>2) & 7
	if F&32 == 0 {
		goto N
	}
	if F&64 != 0 {
		goto O
	}
	ar = 28
P:
	as = b + ar
Q:
	at = -1
	au = Fn3378(m, as+aq*D, aq, ap, 46, 1)
	a = m.M
	if au == at {
		goto R
	}
	av = au + D
S:
	t = av
	goto B
N:
	bA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	as = bA
	goto Q
O:
	ar = 20
	goto P
R:
	av = at
	goto S
H:
	if !(0 <= t) {
		h = e
		goto d
	}
	ay = t
	j = e
T:
	az = 1
	f = ay + az
	v = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if v < d {
		G = v
		goto r
	}
	if d <= -1 {
		goto U
	}
	G = d
r:
	aD = v + f
	aE = 0
	if aE < aD {
		goto V
	}
	aF = aE
W:
	if f < 0 {
		goto X
	}
	w = f
Y:
	aG = G - w
	if 1 <= aG {
		goto Z
	}
	n = -1
aa:
	if n != -2 {
		goto ab
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		l = aN
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		l = aN
		goto a
	}
	br = j
	goto k
ac:
	h = k
	goto d
ab:
	aQ = 0
	if n < aQ {
		goto ad
	}
	p = n
ae:
	x = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if f != 0 {
		goto s
	}
	if p < x {
		goto s
	}
	bC = Fn3457(m, b)
	a = m.M
	g = bC
b:
	if g == 0 {
		k = aQ
		goto e
	}
	a3 = 0
	J = Fn1673(m, a3, a3, j, g)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		k = J
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		k = J
		goto e
	}
	Fn2323(m, g)
	a = m.M
	k = J
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto t
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto t
	}
	Fn2323(m, j)
	a = m.M
t:
	if k == 0 {
		h = k
		goto d
	}
	if -1 < n {
		ay = n
		j = k
		goto T
	}
	goto ac
U:
	aA = v + d
	aB = 0
	if aB < aA {
		goto af
	}
	aC = aB
ag:
	G = aC
	goto r
af:
	aC = aA
	goto ag
Z:
	H = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aH = int32(uint32(H)>>2) & 7
	if H&32 == 0 {
		goto ah
	}
	if H&64 != 0 {
		goto ai
	}
	aI = 28
aj:
	aJ = b + aI
ak:
	aK = -1
	aL = Fn3378(m, aJ+aH*w, aH, aG, 46, az)
	a = m.M
	if aL == aK {
		goto al
	}
	aM = aL + w
am:
	n = aM
	goto aa
V:
	aF = aD
	goto W
X:
	w = aF
	goto Y
ah:
	bB = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aJ = bB
	goto ak
ai:
	aI = 20
	goto aj
al:
	aM = aK
	goto am
ad:
	p = d
	goto ae
s:
	if f < 0 {
		goto an
	}
	if p < x {
		goto ao
	}
	I = x
ap:
	if -1 < I {
		goto aq
	}
an:
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, bE, 16906276)
	a = m.M
	g = bD
	goto b
aq:
	aR = 19697544
	if p < f {
		z = aR
		goto c
	}
	if x <= f {
		z = aR
		goto c
	}
	q = I - f
	y = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if y&64 == 0 {
		goto ar
	}
	if y&32 == 0 {
		goto as
	}
	aS = b + 20
at:
	aT = aS + f
	if q != 1 {
		goto au
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	aV = aU & 255
	if aU < 0 {
		goto av
	}
	aW = aV*24 + 19724404
aw:
	g = aW
	goto b
ao:
	I = p
	goto ap
c:
	g = z
	goto b
ar:
	a0 = b + 28
	a1 = int32(uint32(y)>>2) & 7
	if y&32 != 0 {
		a2 = a0
		goto ax
	}
	bH = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = bH
ax:
	bI = Fn3316(m, a1, a2+a1*f, q)
	a = m.M
	z = bI
	goto c
as:
	bF = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aS = bF
	goto at
au:
	o = Fn3297(m, q, 127)
	a = m.M
	if o != 0 {
		goto ay
	}
	g = 0
	goto b
av:
	aW = aV<<5 + 19723380
	goto aw
ay:
	aX = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if aX&32 == 0 {
		goto az
	}
	if aX&64 != 0 {
		goto aA
	}
	aY = 28
aB:
	aZ = o + aY
aC:
	if q == 0 {
		z = o
		goto c
	}
	base.MemoryCopy(m, aZ, aT, q)
	g = o
	goto b
az:
	bG = *(*int32)(unsafe.Add(a, uint32(o+28)))
	aZ = bG
	goto aC
aA:
	aY = 20
	goto aB
p:
	S = *(*int32)(unsafe.Add(a, uint32(V)))
	bL = m.G0
	bi = 16
	r = bL - bi
	m.G0 = r
	bj = 4
	bk = *(*int32)(unsafe.Add(a, uint32(b+bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(S+bj)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bl+87))))
	if bM&bi == 0 {
		goto u
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bN&16 == 0 {
		goto u
	}
	if S != b {
		goto aD
	}
	T = 0
v:
	m.G0 = r + 16
	if T != 0 {
		goto aE
	}
	return i
f:
	R = Q
	goto q
I:
	be = 0
	bf = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if bf < 1 {
		Q = be
		goto f
	}
	P = N + 16
	bg = bf
aF:
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if bK == bc {
		goto aG
	}
	bh = bg + -1
	if bh == 0 {
		Q = be
		goto f
	}
	P = P + 4
	bg = bh
	goto aF
aH:
	Q = 0
	goto f
K:
	bd = *(*int32)(unsafe.Add(a, uint32(O+128)))
	if bd != 0 {
		O = bd
		goto J
	}
	goto aH
aG:
	R = 1
	goto q
aE:
	bn = *(*int32)(unsafe.Add(a, uint32(i+8)))
	U = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if U == 19614240 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if bT&536870912 != 0 {
		goto g
	}
	bU = Fn2866(m, U, 19614240)
	a = m.M
	if bU != 0 {
		goto g
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	bo = -1
aI:
	if bo == 0 {
		goto aJ
	}
	return i
u:
	bm = 12
	bP = *(*int32)(unsafe.Add(a, uint32(bk+bm)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bl+bm)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bP
	bR = *(*int32)(unsafe.Add(a, _consts[5]))
	bS = Fn4454(m, bR, 16831626, r)
	a = m.M
	T = -1
	goto v
aD:
	bO = Fn3443(m, S, b)
	a = m.M
	T = bO
	goto v
aJ:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto w
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto w
	}
	Fn2323(m, i)
	a = m.M
w:
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	b = bW
	goto x
g:
	bV = Fn1989(m, bn, 19702572)
	a = m.M
	bo = bV
	goto aI
}
func Fn1851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, h, L, o, p, z, i, c, N, A, O, aF, P, aG, Q, R int32
	var S, q, aH, T, aI, aJ, aK, U, aL, V, W, X, Y, aM, aN, aO int32
	var aP, r, s, aQ, aR, Z, l, aS, aa, B, j, ab, ac, C, ad, ae int32
	var af, t, ag, ah, aT, ai, d, aU, aj, D, aV, aW, aX, u, v, aY int32
	var aZ, n, a0, ak, w, E, al, am, F, x, G, k, an, ao, b, a1 int32
	var a2, a3, ap, H, I, aq, a4, ar, as, a5, a6, at, au, J, av, aw int32
	var a7, a8, a9, f, ax, ay, ba, y, e int32
	var bb, az, bc, aA, g, aB, aC, K, aD int64
	_, _, _ = aO, aS, a0
	aE = m.G0
	h = aE - 16
	m.G0 = h
	L = 8
	o = l1 + L
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	z = l0 + L
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	c = int32(uint32(i) >> 3)
	if c != 1 {
		goto g
	}
	if p&-8 != 8 {
		goto g
	}
	N = 12
	A = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	if (p^i)&3 != 0 {
		goto q
	}
	aF = base.I32_rem_s(O, A)
	Q = aF
r:
	R = Fn1784(m, Q*(1-p&3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	if R != 0 {
		goto s
	}
	S = -1
t:
	e = S
a:
	m.G0 = h + 16
	return e
g:
	q = int32(uint32(p) >> 3)
	if q != 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4467(m, aH, 16851257)
	a = m.M
	e = -1
	goto a
q:
	P = -1
	aG = base.I32_rem_s(O+P, A)
	Q = A + (aG ^ P)
	goto r
s:
	S = 0
	goto t
u:
	if uint32(c) < uint32(q) {
		goto v
	}
	if c != q {
		goto h
	}
	T = c << 2
	aI = *(*int32)(unsafe.Add(a, uint32(z+T)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o+T)))
	if uint32(aJ) <= uint32(aI) {
		goto h
	}
v:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aK != 19610276 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < U {
		b = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
	b = l0
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch a1 & 3 {
	case 0:
		goto x
	default:
		y = b
	case 2:
		goto y
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	e = 0
	goto a
h:
	if q != 1 {
		goto z
	}
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l1+12))))
	C = c<<2 + l0 + 8
	ad = c + 1
	az = 0
A:
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	aA = base.I64_rem_u_s(az<<30|bc, bb)
	ae = ad + -1
	if 1 < uint32(ae) {
		C = C + -4
		ad = ae
		az = aA
		goto A
	}
	af = Fn1784(m, base.I32_wrap_i64(aA))
	a = m.M
	if af != 0 {
		d = af
		goto i
	}
	e = -1
	goto a
w:
	if 15 < uint32(i) {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	V = i & 3
	W = aL * (1 - V)
	if uint32(W+-1025) < 4294966266 {
		Y = V
		goto j
	}
	X = W<<4 + 19674560
	if X != 0 {
		b = X
		goto b
	}
	e = -1
	goto a
j:
	if c < 536870909 {
		goto C
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aN, 16845704)
	a = m.M
	j = aM
k:
	if j != 0 {
		goto D
	}
	e = -1
	goto a
B:
	Y = i & 3
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = Y | i&-8
	ab = c << 2
	if ab == 0 {
		goto E
	}
	ac = 12
	base.MemoryCopy(m, j+ac, l0+ac, ab)
E:
	b = j
	goto b
C:
	aO = base.B2i32(1 < uint32(c))
	if 1 < uint32(c) {
		goto l
	}
	aP = 0
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	if s == aP {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20]))) = aR + -1
	Fn2386(m, s)
	a = m.M
	B = s
F:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = c<<3 | base.B2i32(c == 0)
	j = B
	goto k
l:
	if 1 < uint32(c) {
		goto G
	}
	Z = 1
H:
	l = Fn2589(m, Z<<2+12)
	a = m.M
	if l == 0 {
		aS = Fn4493(m)
		a = m.M
		j = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19610276
	aa = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = aa + 1
I:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	B = l
	goto F
G:
	Z = c
	goto H
i:
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if aU&3 != 2 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	D = aj & 3
	if D == 1 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV != 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 2 - D | aj&-8
m:
	b = d
	goto b
z:
	t = Fn1852(m, l0, l1, h+12)
	a = m.M
	if t == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto f
	}
	Fn2323(m, t)
	a = m.M
f:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = Fn1803(m, aT)
	a = m.M
	if ai != 0 {
		d = ai
		goto i
	}
	e = -1
	goto a
J:
	aW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	g = 0 - base.I64_extend_i32_s(aW*(1-D))
	if 1029 < uint64(g+5) {
		goto K
	}
	k = base.I32_wrap_i64(g)<<4 + 19674560
d:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto n
	}
	Fn2323(m, d)
	a = m.M
n:
	if k != 0 {
		b = k
		goto b
	}
	e = -1
	goto a
K:
	if uint64(g+-1073741824) < 18446744071562067969 {
		goto L
	}
	aX = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18])))
	if v == aX {
		goto M
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20]))) = aZ + -1
	Fn2386(m, v)
	a = m.M
	w = v
N:
	E = base.I32_wrap_i64(g)
	al = E >> 31
	*(*int32)(unsafe.Add(a, uint32(w+12))) = E ^ al - al
	am = 8
	*(*int32)(unsafe.Add(a, uint32(w+am))) = int32(uint32(E)>>30)&2 | am
	k = w
	goto d
L:
	aB = g >> 63
	aC = g ^ aB - aB
	if uint64(aC) < 1152921504606846976 {
		goto O
	}
	F = 3
P:
	x = Fn1781(m, F)
	a = m.M
	if x != 0 {
		goto Q
	}
	k = 0
	goto d
M:
	n = Fn2589(m, 16)
	a = m.M
	if n == 0 {
		a0 = Fn4493(m)
		a = m.M
		k = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 19610276
	ak = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = ak + 1
R:
	Fn2386(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	w = n
	goto N
Q:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = F<<3 | base.I32_wrap_i64(int64(uint64(g)>>62))&2
	G = x + 12
	K = aC
S:
	*(*int32)(unsafe.Add(a, uint32(G))) = base.I32_wrap_i64(K) & 1073741823
	aD = int64(uint64(K) >> 30)
	if aD != 0 {
		G = G + 4
		K = aD
		goto S
	}
	k = x
	goto d
O:
	F = 2
	goto P
o:
	ap = 8
	H = *(*int32)(unsafe.Add(a, uint32(l1+ap)))
	I = *(*int32)(unsafe.Add(a, uint32(b+ap)))
	if 15 < uint32(H|I) {
		goto T
	}
	aq = 12
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+aq)))
	ar = 1
	as = 3
	a5 = *(*int32)(unsafe.Add(a, uint32(b+aq)))
	a6 = Fn1835(m, base.I64_extend_i32_s(a4*(ar-H&as))+base.I64_extend_i32_s(a5*(ar-I&as)))
	a = m.M
	f = a6
c:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if ay != 0 {
		goto p
	}
	Fn2323(m, b)
	a = m.M
p:
	if f != 0 {
		goto U
	}
	e = -1
	goto a
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a3&3 != 2 {
		y = b
		goto e
	}
	goto o
y:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a2&3 == 0 {
		goto o
	}
	y = b
	goto e
T:
	at = 3
	au = H & at
	if I&at != 2 {
		goto V
	}
	if au != 2 {
		goto W
	}
	J = Fn1858(m, b, l1)
	a = m.M
	if J != 0 {
		goto X
	}
	f = 0
	goto c
V:
	if au != 2 {
		goto Y
	}
	a8 = Fn1857(m, b, l1)
	a = m.M
	f = a8
	goto c
W:
	a7 = Fn1857(m, l1, b)
	a = m.M
	f = a7
	goto c
X:
	av = J + 8
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = 2 - aw&3 | aw&-8
	f = J
	goto c
Y:
	a9 = Fn1858(m, b, l1)
	a = m.M
	f = a9
	goto c
U:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+12))
	y = ba
	goto e
}
func Fn2202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, at, au, av, D, E, aw, F, G, H, ax, I, q, h, J, r int32
	var s, t, i, K, j, k, L, f, ay, N, c, az, O, aA, aB, u int32
	var v, w, P, aC, Q, R, aD, S, aE, aF, T, aG, aH, aI, U, aJ int32
	var aK, d, aL, aM, g, aN, V, W, X, Y, Z, b, aa, ab, ac, l int32
	var x, ad, ae, aO, af, aP, ag, ah, y, z, ai, aQ, aj, ak, al, A int32
	var am, n, an, aR, ao, aS, ap, aT, o, aU, aV, e, p, B, aq, C int32
	var aW, ar, aX, aY int32
	_ = aM
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if as&1 != 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+8))))
	if au&1 == 0 {
		goto h
	}
g:
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, av, 16795957)
	a = m.M
	return -1
h:
	D = 24
	E = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = 64
	G = E + base.B2i32(aw == F)
	H = *(*int32)(unsafe.Add(a, uint32(l2+D)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = H + base.B2i32(ax == F)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if h == 0 {
		j = q
		k = h
		goto c
	}
	if h != q&255 {
		j = q
		k = h
		goto c
	}
	J = 1
	r = G + J
	s = I + J
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if i == 0 {
		j = t
		k = i
		goto c
	}
	K = 1
	if i == t&255 {
		r = r + K
		s = s + K
		goto i
	}
	j = t
	k = i
c:
	if k-j&255 != 0 {
		goto a
	}
	L = 12
	f = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	ay = *(*int32)(unsafe.Add(a, uint32(l2+L)))
	if f != ay {
		goto a
	}
	N = 20
	c = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	az = *(*int32)(unsafe.Add(a, uint32(l2+N)))
	if c != az {
		goto a
	}
	if c < 1 {
		goto f
	}
	O = 28
	aA = *(*int32)(unsafe.Add(a, uint32(l2+O)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	u = aA
	v = c + -1
	w = aB
j:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if P != aC {
		goto a
	}
	if P == 0 {
		goto f
	}
	Q = 4
	if v != 0 {
		u = u + Q
		v = v + -1
		w = w + Q
		goto j
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if R == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(R+c<<2+-4)))
	if -1 < aD {
		goto d
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	if S == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(S+c<<2+-4)))
	if -1 < aE {
		goto d
	}
l:
	aF = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	T = c << 2
	aG = *(*int32)(unsafe.Add(a, uint32(aF+T+-4)))
	if aG != f {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+T+-4)))
	if aI == f {
		goto m
	}
d:
	U = l1 + 28
	aJ = *(*int32)(unsafe.Add(a, uint32(U)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d = Fn2579(m, f*aK)
	a = m.M
	if d != 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = Fn1228(m, aL)
	a = m.M
	return -1
a:
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aY, 16818274)
	a = m.M
	return -1
e:
	return 0
b:
	Fn2582(m, d)
	a = m.M
	goto e
o:
	B = d
	aq = 0
	C = aa
p:
	if b == 0 {
		goto q
	}
	base.MemoryCopy(m, C, B, b)
q:
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	ar = aq + 1
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if ar < aX {
		B = B + b
		aq = ar
		C = C + aW
		goto p
	}
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e = aV * f
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(o+e) < uint32(p) {
		goto r
	}
	if uint32(o) <= uint32(p+e) {
		goto s
	}
r:
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, o, p, e)
	return 0
n:
	g = *(*int32)(unsafe.Add(a, uint32(U)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if aN < 1 {
		goto b
	}
	V = 32
	W = *(*int32)(unsafe.Add(a, uint32(l2+V)))
	X = 36
	Y = *(*int32)(unsafe.Add(a, uint32(l1+X)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1+V)))
	b = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = *(*int32)(unsafe.Add(a, uint32(l2+X)))
	if ac == 0 {
		goto t
	}
	l = ab
	x = d
	ad = 0
u:
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ae < 0 {
		af = l
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	af = aO + ae
v:
	if b == 0 {
		goto w
	}
	base.MemoryCopy(m, x, af, b)
w:
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	ag = ad + 1
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ag < ah {
		l = l + aP
		x = x + b
		ad = ag
		goto u
	}
	al = ah
x:
	if al < 1 {
		goto b
	}
	if Y == 0 {
		goto o
	}
	A = d
	am = 0
	n = aa
y:
	an = *(*int32)(unsafe.Add(a, uint32(Y)))
	if an < 0 {
		ao = n
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = aR + an
z:
	if b == 0 {
		goto A
	}
	base.MemoryCopy(m, ao, A, b)
A:
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	ap = am + 1
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap < aT {
		A = A + b
		am = ap
		n = n + aS
		goto y
	}
	goto b
t:
	y = ab
	z = d
	ai = 0
B:
	if b == 0 {
		goto C
	}
	base.MemoryCopy(m, z, y, b)
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	aj = ai + 1
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj < ak {
		y = y + aQ
		z = z + b
		ai = aj
		goto B
	}
	al = ak
	goto x
s:
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, o, p, e)
	return 0
}
func Fn2462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, ax, b, ay, U, V, h, E, F, k, W, e, i, X, Y, Z int32
	var c, aa, az, d, aA, ab, G, H, aB, l, aC, aD, aE, aF, aG, aH int32
	var f, ac, aI, aJ, aK, aL, n, ad, ae, I, o, af, ag, aM, J, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, ah, aV, ai, p, aW, aX, aj, j, aY int32
	var ak, al, K, aZ, a0, a1, L, N, g int32
	var am, an, a2, a3, q, O, a4, r, s, ao, a5, a6, P, a7, t, u int64
	var ap, a8, a9, Q, ba, v, w, aq, bb, R, bc, x, y, ar, bd, be int64
	var as, S, bf, z, A, at, bg, bh, bi, au, T, bj, B, C, av, bk int64
	var bl, aw, bm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aC, aD, aF, aG, aH, aI, aJ, aK, aL, aU, aW, aX, aZ, a0, a1
	D = 0
	am = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(l4))) = am
	if l0 == D {
		g = D
		goto a
	}
	if 524287 < uint32(l0) {
		goto j
	}
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if ay != 0 {
		goto k
	}
	U = 4096
l:
	h = U
b:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = an
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = an
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = E
	F = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if F != 0 {
		goto m
	}
	k = 4096
n:
	if F != 0 {
		goto o
	}
	W = -4096
p:
	e = (l1 + k + -1) & W
	if uint32(e) < uint32(k) {
		g = E
		goto a
	}
	if 1 < uint32(base.I32_popcnt(e)) {
		g = E
		goto a
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+58)) = uint8(i)
	X = -1
	if uint32(l0) < uint32(h^X) {
		goto q
	}
	Y = l0
r:
	if F != 0 {
		goto s
	}
	Z = -4096
t:
	c = (Y + k + -1) & Z
	aa = b + 58
	az = m.G0
	d = az - 32
	m.G0 = d
	if c != 0 {
		goto u
	}
	f = 0
c:
	m.G0 = d + 32
	if f == 0 {
		g = i
		goto a
	}
	ac = e + -1
	if ac&f != 0 {
		goto v
	}
	L = f
	N = f
f:
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l4))) = L
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	if l2 != 0 {
		goto w
	}
	aw = 0
x:
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bl<<48 | aw | bm<<32
	g = N
a:
	m.G0 = b + 64
	return g
j:
	if 2097152 <= uint32(l0) {
		goto y
	}
	h = 65536
	goto b
k:
	U = 65536
	goto l
y:
	if !(8388608 <= uint32(l0)) {
		h = 262144
		goto b
	}
	if uint32(l0) < 33554432 {
		goto z
	}
	V = 4194304
A:
	h = V
	goto b
z:
	V = 1048576
	goto A
m:
	k = 65536
	goto n
o:
	W = -65536
	goto p
q:
	Y = (l0 + h + X) & (i - h)
	goto r
s:
	Z = -65536
	goto t
u:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aA)
	ab = 1
	if uint32(ab) < uint32(e) {
		goto B
	}
	G = ab
C:
	H = Fn2465(m, c, c, G, c, c, b+59, aa, d+28)
	a = m.M
	if H == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d+24))) = l2 & (l2 & l3)
	*(*int32)(unsafe.Add(a, uint32(d+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(d+16))) = G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	Fn2466(m, 17038268, d)
	a = m.M
D:
	aB = 0
	a2 = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, _consts[22])) = a2 + 1
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if l == aB {
		f = l
		goto c
	}
	aC = 0
	a3 = *(*int64)(unsafe.Add(a, _consts[23]))
	q = base.I64_extend_i32_u(c)
	O = a3 + q
	*(*int64)(unsafe.Add(a, _consts[23])) = O
	a4 = *(*int64)(unsafe.Add(a, _consts[24]))
	r = a4
E:
	if O <= r {
		goto F
	}
	aD = 0
	s = *(*int64)(unsafe.Add(a, _consts[24]))
	if s == r {
		goto G
	}
	ao = s
H:
	*(*int64)(unsafe.Add(a, _consts[24])) = ao
	if s != r {
		r = s
		goto E
	}
F:
	aE = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, _consts[25])) = a5 + q
	if l2 == aE {
		f = l
		goto c
	}
	aF = 0
	a6 = *(*int64)(unsafe.Add(a, _consts[26]))
	P = a6 + q
	*(*int64)(unsafe.Add(a, _consts[26])) = P
	a7 = *(*int64)(unsafe.Add(a, _consts[27]))
	t = a7
I:
	if P <= t {
		goto J
	}
	aG = 0
	u = *(*int64)(unsafe.Add(a, _consts[27]))
	if u == t {
		goto K
	}
	ap = u
L:
	*(*int64)(unsafe.Add(a, _consts[27])) = ap
	if u != t {
		t = u
		goto I
	}
J:
	aH = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, _consts[28])) = a8 + q
	f = l
	goto c
B:
	G = e
	goto C
G:
	ao = O
	goto H
K:
	ap = P
	goto L
v:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn2464(m, 17038093, b+32)
	a = m.M
	if l2 == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	aI = 0
	a9 = *(*int64)(unsafe.Add(a, _consts[26]))
	Q = a9 - base.I64_extend_i32_u(c)
	*(*int64)(unsafe.Add(a, _consts[26])) = Q
	ba = *(*int64)(unsafe.Add(a, _consts[27]))
	v = ba
M:
	if Q <= v {
		goto d
	}
	aJ = 0
	w = *(*int64)(unsafe.Add(a, _consts[27]))
	if w == v {
		goto N
	}
	aq = w
O:
	*(*int64)(unsafe.Add(a, _consts[27])) = aq
	if w != v {
		v = w
		goto M
	}
d:
	if c == 0 {
		goto g
	}
	aK = 0
	bb = *(*int64)(unsafe.Add(a, _consts[23]))
	R = bb - base.I64_extend_i32_u(c)
	*(*int64)(unsafe.Add(a, _consts[23])) = R
	bc = *(*int64)(unsafe.Add(a, _consts[24]))
	x = bc
P:
	if R <= x {
		goto g
	}
	aL = 0
	y = *(*int64)(unsafe.Add(a, _consts[24]))
	if y == x {
		goto Q
	}
	ar = y
R:
	*(*int64)(unsafe.Add(a, _consts[24])) = ar
	if y != x {
		x = y
		goto P
	}
g:
	if uint32(e^-1) <= uint32(c) {
		g = i
		goto a
	}
	n = c + e
	if n == 0 {
		g = i
		goto a
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b+59))) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(b+58))) = uint8(ad)
	ae = Fn9297(m, n)
	a = m.M
	if ae == -1 {
		goto S
	}
	I = ae
T:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = I
	if I != 0 {
		goto U
	}
	o = 48
V:
	if o == 0 {
		goto W
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = af
	ag = 16
	*(*int64)(unsafe.Add(a, uint32(b+ag))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aM = m.G0
	J = aM - ag
	m.G0 = J
	aN = *(*int32)(unsafe.Add(a, _consts[29]))
	if aN != 0 {
		goto X
	}
	Fn2428(m, 19626440)
	a = m.M
X:
	aO = *(*int32)(unsafe.Add(a, _consts[30]))
	if aO != 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, _consts[31]))
	if aP != 0 {
		goto Y
	}
	Fn2428(m, 19626400)
	a = m.M
Y:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[32]))
	if aR == aQ {
		goto i
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[33]))
	if aT < aS {
		goto h
	}
	aU = 0
	ah = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = ah + 1
	aV = *(*int32)(unsafe.Add(a, _consts[33]))
	if aV < ah {
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b
	Fn2429(m, 17032128, 17038268, b)
	a = m.M
i:
	m.G0 = J + 16
W:
	ai = 0
	bd = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, _consts[22])) = bd + 1
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == ai {
		g = ai
		goto a
	}
	aW = 0
	be = *(*int64)(unsafe.Add(a, _consts[23]))
	as = base.I64_extend_i32_u(n)
	S = be + as
	*(*int64)(unsafe.Add(a, _consts[23])) = S
	bf = *(*int64)(unsafe.Add(a, _consts[24]))
	z = bf
Z:
	if S <= z {
		goto aa
	}
	aX = 0
	A = *(*int64)(unsafe.Add(a, _consts[24]))
	if A == z {
		goto ab
	}
	at = A
ac:
	*(*int64)(unsafe.Add(a, _consts[24])) = at
	if A != z {
		z = A
		goto Z
	}
aa:
	aj = 0
	bg = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, _consts[25])) = bg + as
	j = (ac + p) & (aj - e)
	if l2 == aj {
		L = p
		N = j
		goto f
	}
	aY = 0
	bh = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, _consts[35])) = bh + 1
	if j == aY {
		goto e
	}
	if c == 0 {
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if ak != 0 {
		goto ad
	}
	al = 4096
ae:
	if ak != 0 {
		goto af
	}
	K = -4096
ag:
	if (j+c+al+-1)&K-K&j < 1 {
		goto e
	}
	aZ = 0
	bi = *(*int64)(unsafe.Add(a, _consts[26]))
	au = base.I64_extend_i32_u(c)
	T = bi + au
	*(*int64)(unsafe.Add(a, _consts[26])) = T
	bj = *(*int64)(unsafe.Add(a, _consts[27]))
	B = bj
ah:
	if T <= B {
		goto ai
	}
	a0 = 0
	C = *(*int64)(unsafe.Add(a, _consts[27]))
	if C == B {
		goto aj
	}
	av = C
ak:
	*(*int64)(unsafe.Add(a, _consts[27])) = av
	if C != B {
		B = C
		goto ah
	}
ai:
	a1 = 0
	bk = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, _consts[28])) = bk + au
e:
	L = p
	N = j
	goto f
N:
	aq = Q
	goto O
Q:
	ar = R
	goto R
S:
	I = 0
	goto T
U:
	o = 0
	goto V
ab:
	at = S
	goto ac
ad:
	al = 65536
	goto ae
af:
	K = -65536
	goto ag
aj:
	av = T
	goto ak
w:
	aw = 1099511627776
	goto x
}
func Fn2603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aE, b, aF, H, aG, I, J, K, y, h, L, c, N, n, aH, O int32
	var P, Q, R, o, S, T, aI, aJ, aK, p, q, aL, r, e, aM, d int32
	var aN, aO, z, A, B, aP, C, U, f, V, i, W, s, X, g, t int32
	var Y, Z, aa, u, ab, ac, D, j, ad, ae, E, af, ag, ah, ai, aj int32
	var aQ, v, aR, ak, aS, aT, al, aU, aV, am, aW, aX, an, aY, aZ, a0 int32
	var F, a1, w, a2, ao, ap, aq, a3, a4, a5, a6, ar, k, a7, a8, a9 int32
	var ba, as, bb, at, G int32
	var au, av, aw, ax, ay, az, aA, bc, bd, be, bf, bg, l, x, bh, aB int64
	var bi, aC, bj, aD, bk int64
	_, _ = a5, a7
	aE = m.G0
	b = aE - 48
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if aF == 1 {
		h = 0
	} else {
		H = 0
		aG = *(*int32)(unsafe.Add(a, uint32(l0+120)))
		if aG == H {
			h = H
		} else {
			if uint32(l2) < 2 {
				y = l2
			} else {
				I = l2 + -1
				J = base.I32_clz(I)
				K = J ^ 31
				if uint32(K) < 3 {
					y = l2
				} else {
					y = int32(uint32(I)>>(uint(29-J)%32)) | -4 + K<<2
				}
			}
			h = l4 + y*12
		}
	}
	L = l0 + 124
	c = L + l1*60
	N = 1
	if uint32(N) < uint32(l2) {
		n = l2
	} else {
		n = N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	if uint32(l2) < 2 {
	} else {
		aH = *(*int32)(unsafe.Add(a, uint32(l0+116)))
		O = 60
		P = L + aH*O
		Q = n*O + -60
		R = Q + c
		if uint32(P) < uint32(R) {
			o = P
		} else {
			o = R
		}
		S = 0
		*(*int32)(unsafe.Add(a, uint32(o))) = S
		*(*int32)(unsafe.Add(a, uint32(o+32))) = S
		*(*int32)(unsafe.Add(a, uint32(o+4))) = Q
	}
	if l3 == 0 {
	} else {
		T = (c + -1) & -4194304
		aI = base.I32_div_s(c-T+-124, int32(60))
		aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
		if aJ != 1 {
		} else {
			aK = *(*int32)(unsafe.Add(a, _consts[36]))
			if aK != 0 {
			} else {
				Fn2428(m, 19626700)
				a = m.M
			}
			p = T + aI<<15
			q = n << 15
			aL = *(*int32)(unsafe.Add(a, _consts[37]))
			if aL != 0 {
				r = 0
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
				e = b + 8
				aM = m.G0
				d = aM - 32
				m.G0 = d
				au = 0
				*(*int64)(unsafe.Add(a, uint32(e)+8)) = au
				*(*int64)(unsafe.Add(a, uint32(e))) = au
				if uint32(q+-4194305) < 4290772992 {
				} else {
					aN = *(*int32)(unsafe.Add(a, uint32(l0+112)))
					if aN == 1 {
					} else {
						aO = *(*int32)(unsafe.Add(a, uint32(l0+104)))
						z = aO << 15
						if uint32(l0+z) <= uint32(p) {
						} else {
							A = p - l0
							B = (A + 32767) & -32768
							aP = *(*int32)(unsafe.Add(a, uint32(l0+108)))
							C = aP << 15
							if uint32(C) < uint32(B) {
								U = B
							} else {
								U = C
							}
							if uint32(A) < uint32(C) {
								f = B
							} else {
								f = U
							}
							*(*int32)(unsafe.Add(a, uint32(b+28))) = l0 + f
							V = (A + q) & -32768
							if uint32(V) < uint32(z) {
								i = V
							} else {
								i = z
							}
							W = i - f
							if uint32(i) < uint32(W) {
								s = 0
							} else {
								s = W
							}
							*(*int32)(unsafe.Add(a, uint32(b+24))) = s
							if uint32(i) <= uint32(f) {
							} else {
								X = 15
								g = int32(uint32(s) >> (uint(X) % 32))
								t = int32(uint32(f) >> (uint(X) % 32))
								if uint32(g+t) < 129 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(d+24))) = s
									*(*int32)(unsafe.Add(a, uint32(d+20))) = q
									*(*int32)(unsafe.Add(a, uint32(d+16))) = p
									*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
									*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
									*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
									*(*int32)(unsafe.Add(a, uint32(d))) = t
									Fn2466(m, 17032831, d)
									a = m.M
								}
								if g == 0 {
									aw = 0
									*(*int64)(unsafe.Add(a, uint32(e)+8)) = aw
									*(*int64)(unsafe.Add(a, uint32(e))) = aw
								} else {
									if g != 128 {
										ax = 0
										*(*int64)(unsafe.Add(a, uint32(e)+8)) = ax
										*(*int64)(unsafe.Add(a, uint32(e))) = ax
										Y = e + int32(uint32(f)>>20)<<2
										Z = -1
										aa = 32 - t&31
										if uint32(g) < uint32(aa) {
											u = g
										} else {
											u = aa
										}
										if 31 < uint32(u) {
											ab = Z
										} else {
											ab = int32(int64(Z<<(uint(u)%32))^int64(int32(-1))) << (uint(t) % 32)
										}
										*(*int32)(unsafe.Add(a, uint32(Y))) = ab
										ac = g - u
										if ac == 0 {
										} else {
											D = Y + 4
											j = ac
											for {
												ad = -1
												ae = 32
												if uint32(j) < uint32(ae) {
													E = j
												} else {
													E = ae
												}
												if 31 < uint32(j) {
													af = ad
												} else {
													af = int32(int64(ad<<(uint(E)%32)) ^ int64(int32(-1)))
												}
												*(*int32)(unsafe.Add(a, uint32(D))) = af
												ag = j - E
												if ag != 0 {
													D = D + 4
													j = ag
													continue
												}
												break
												break
											}
										}
									} else {
										av = -1
										*(*int64)(unsafe.Add(a, uint32(e)+8)) = av
										*(*int64)(unsafe.Add(a, uint32(e))) = av
									}
								}
							}
						}
					}
				}
				m.G0 = d + 32
				ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
				ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
				aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if aj != 0 {
					v = r
				} else {
					if ai != 0 {
						v = r
					} else {
						if ah != 0 {
							v = r
						} else {
							aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
							v = base.B2i32(aQ == 0)
						}
					}
				}
				if v != 0 {
				} else {
					aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
					if aR == 0 {
					} else {
						ak = l0 + 40
						aS = *(*int32)(unsafe.Add(a, uint32(ak)))
						aT = *(*int32)(unsafe.Add(a, uint32(l0+56)))
						*(*int32)(unsafe.Add(a, uint32(ak))) = aS | aT&aj
						al = l0 + 44
						aU = *(*int32)(unsafe.Add(a, uint32(al)))
						aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
						*(*int32)(unsafe.Add(a, uint32(al))) = aU | aV&ai
						am = l0 + 48
						aW = *(*int32)(unsafe.Add(a, uint32(am)))
						aX = *(*int32)(unsafe.Add(a, uint32(l0+64)))
						*(*int32)(unsafe.Add(a, uint32(am))) = aW | aX&ah
						an = l0 + 52
						aY = *(*int32)(unsafe.Add(a, uint32(an)))
						aZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
						a0 = *(*int32)(unsafe.Add(a, uint32(l0+68)))
						*(*int32)(unsafe.Add(a, uint32(an))) = aY | aZ&a0
						F = b + 32
						a1 = m.G0
						w = a1 - 16
						m.G0 = w
						a2 = *(*int32)(unsafe.Add(a, _consts[38]))
						ao = Fn9195(m, a2, 1, w+8)
						a = m.M
						if ao == 0 {
							ap = 0
							*(*int32)(unsafe.Add(a, uint32(F)+12)) = ap
							ay = *(*int64)(unsafe.Add(a, uint32(w)+8))
							az = 1000000000
							aA = base.I64_div_u_s(ay, az)
							*(*int64)(unsafe.Add(a, uint32(F))) = aA
							bc = ay - aA*az
							*(*uint32)(unsafe.Add(a, uint32(F)+8)) = uint32(bc)
							aq = ap
						} else {
							*(*int32)(unsafe.Add(a, _consts[39])) = ao
							aq = -1
						}
						m.G0 = w + 16
						if aq != 0 {
							a5 = 0
							a6 = m.G0
							ar = 16
							k = a6 - ar
							m.G0 = k
							a7 = Fn9177(m, 19551284, k)
							a = m.M
							be = *(*int64)(unsafe.Add(a, _consts[40]))
							bf = *(*int64)(unsafe.Add(a, uint32(k)))
							a8 = *(*int32)(unsafe.Add(a, _consts[41]))
							a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
							m.G0 = k + ar
							bg = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(bf-be), float64(1e+09)), base.F64_convert_i32_s(a8)), base.F64_convert_i32_s(a9))), int64(1000000))
							l = bg
						} else {
							bd = *(*int64)(unsafe.Add(a, uint32(b)+32))
							a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
							a4 = base.I32_div_s(a3, int32(1000000))
							l = bd*1000 + base.I64_extend_i32_s(a4)
						}
						x = *(*int64)(unsafe.Add(a, uint32(l0+32)))
						if x != 0 {
							as = *(*int32)(unsafe.Add(a, _consts[42]))
							if l < x {
								if as != 0 {
									aD = x
								} else {
									Fn2428(m, 19626900)
									a = m.M
									bj = *(*int64)(unsafe.Add(a, uint32(l0+32)))
									aD = bj
								}
								bk = int64(*(*int32)(unsafe.Add(a, _consts[43])))
								*(*int64)(unsafe.Add(a, uint32(l0+32))) = aD + bk
							} else {
								if as != 0 {
								} else {
									Fn2428(m, 19626900)
									a = m.M
								}
								aB = int64(*(*int32)(unsafe.Add(a, _consts[43])))
								if l < x+aB {
									bb = *(*int32)(unsafe.Add(a, _consts[42]))
									if bb != 0 {
										aC = aB
									} else {
										Fn2428(m, 19626900)
										a = m.M
										bi = int64(*(*int32)(unsafe.Add(a, _consts[43])))
										aC = bi
									}
									*(*int64)(unsafe.Add(a, uint32(l0+32))) = aC + l
								} else {
									Fn2489(m, l0, 1)
									a = m.M
								}
							}
						} else {
							ba = *(*int32)(unsafe.Add(a, _consts[36]))
							if ba != 0 {
							} else {
								Fn2428(m, 19626700)
								a = m.M
							}
							bh = int64(*(*int32)(unsafe.Add(a, _consts[37])))
							*(*int64)(unsafe.Add(a, uint32(l0+32))) = l + bh
						}
					}
				}
			} else {
				Fn2517(m, l0, p, q)
				a = m.M
			}
		}
	}
	if h == 0 {
	} else {
		at = 0
		*(*int32)(unsafe.Add(a, uint32(c+52))) = at
		G = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = c
		*(*int32)(unsafe.Add(a, uint32(c+48))) = G
		if G == at {
			*(*int32)(unsafe.Add(a, uint32(h+4))) = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(G+52))) = c
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	m.G0 = b + 48
	return
}
func Fn2658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, e, v, j, l, b, ao, ap, w, aq, ar, f, g, x, k, y int32
	var as, z, A, n, B, s, C, D, at, o, E, h, F, au, G, av int32
	var H, aw, I, ax, J, ay, K, az, L, aA, N, aB, O, aC, P, Q int32
	var R, S, aD, c, T, U, p, t, u, V, W, aE, q, X, i, Y int32
	var aF, Z, aG, aa, aH, ab, aI, ac, aJ, ad, aK, ae, aL, af, aM, ag int32
	var aN, ah, ai, aj, ak, aO, d, al, am, r int32
	var aP, aQ, aR, aS, aT, aU, aV, aW int64
	_ = ar
	an = m.G0
	e = an - 64
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	j = 8
g:
	if uint32(j) <= uint32(l1) {
		j = j << 1
		goto g
	}
	l = l0 + 32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if j != 8 {
		goto h
	}
	if b != l {
		f = l
		g = b
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ao == ap {
		r = 0
		goto d
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aW
	f = l
	g = e
e:
	x = j << 3
	if x == 0 {
		goto i
	}
	base.MemoryFill(m, f, int32(0), x)
i:
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = k
	y = l0 + 8
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if as != z {
		goto j
	}
	A = g + v<<3
	if uint32(A) < uint32(g) {
		goto c
	}
	n = g
k:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(n+4)))
	C = s & k
	D = f + C<<3
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if at == 0 {
		c = D
		goto a
	}
	o = C
	E = s
m:
	if uint32(k) < uint32(o+9) {
		goto n
	}
	h = f + o<<3
	F = h + 8
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if au == 0 {
		c = F
		goto a
	}
	G = h + 16
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if av == 0 {
		c = G
		goto a
	}
	H = h + 24
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if aw == 0 {
		c = H
		goto a
	}
	I = h + 32
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if ax == 0 {
		c = I
		goto a
	}
	J = h + 40
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if ay == 0 {
		c = J
		goto a
	}
	K = h + 48
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if az == 0 {
		c = K
		goto a
	}
	L = h + 56
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if aA == 0 {
		c = L
		goto a
	}
	N = h + 64
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	if aB == 0 {
		c = N
		goto a
	}
	O = h + 72
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if aC == 0 {
		c = O
		goto a
	}
n:
	P = 5
	Q = int32(uint32(E) >> (uint(P) % 32))
	R = (o*P + Q + 1) & k
	S = f + R<<3
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	if aD != 0 {
		o = R
		E = Q
		goto m
	}
	c = S
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(c+4))) = s
l:
	T = n + 8
	if uint32(T) <= uint32(A) {
		n = T
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = f
	am = 0
	if b == l {
		r = am
		goto d
	}
	Fn2582(m, g)
	a = m.M
	r = am
d:
	m.G0 = e + 64
	return r
h:
	if 268435455 < uint32(j) {
		goto o
	}
	w = Fn2579(m, j<<3)
	a = m.M
	if w != 0 {
		f = w
		g = b
		goto e
	}
o:
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = Fn1228(m, aq)
	a = m.M
	r = -1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	U = g + v<<3
	if uint32(U) < uint32(g) {
		goto c
	}
	p = g
p:
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if t == 0 {
		goto f
	}
	if t == 19635428 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(p+4)))
	V = u & k
	W = f + V<<3
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	if aE == 0 {
		d = W
		goto b
	}
	q = V
	X = u
q:
	if uint32(k) < uint32(q+9) {
		goto r
	}
	i = f + q<<3
	Y = i + 8
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aF == 0 {
		d = Y
		goto b
	}
	Z = i + 16
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aG == 0 {
		d = Z
		goto b
	}
	aa = i + 24
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aH == 0 {
		d = aa
		goto b
	}
	ab = i + 32
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aI == 0 {
		d = ab
		goto b
	}
	ac = i + 40
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aJ == 0 {
		d = ac
		goto b
	}
	ad = i + 48
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aK == 0 {
		d = ad
		goto b
	}
	ae = i + 56
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aL == 0 {
		d = ae
		goto b
	}
	af = i + 64
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	if aM == 0 {
		d = af
		goto b
	}
	ag = i + 72
	aN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aN == 0 {
		d = ag
		goto b
	}
r:
	ah = 5
	ai = int32(uint32(X) >> (uint(ah) % 32))
	aj = (q*ah + ai + 1) & k
	ak = f + aj<<3
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aO != 0 {
		q = aj
		X = ai
		goto q
	}
	d = ak
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d+4))) = u
f:
	al = p + 8
	if uint32(al) <= uint32(U) {
		p = al
		goto p
	}
	goto c
	goto c
}
func Fn2777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bi, c, bj, r, ad, bk, bl, bm, bn, bo, s, E, j, bp, bq, h int32
	var br, bs, bt, ae, F, af, ag, bu, ah, bv, bw, t, G, bx, i, H int32
	var by, bz, bA, ai, aj, u, k, bB, ak, al, bC, am, bD, an, ao, bE int32
	var ap, aq, ar, bF, bG, d, as, bH, at, bI, au, bJ, bK, bL, bM, bN int32
	var bO, bP, v, bQ, av, aw, ax, ay, bR, I, J, az, bS, w, aA, aB int32
	var bT, aC, x, bU, bV, bW, bX, bY, o, bZ, e, b0, aD, b1, b2, b3 int32
	var b4, b5, K, y, b6, aE, b7, b8, b9, ca, cb, L, aF, p, aG, b int32
	var aH, N, O, aI, P, cc, cd, ce, Q, q, R, aJ, aK, z, aL, aM int32
	var A, aN, S, aO, aP, cf, cg, f, T, ch, ci, U, V, aQ, aR, l int32
	var aS, cj, aT, aU, aV, aW, B, ck, W, X, aX, cl, aY, cm, g, cn int32
	var co, aZ, a0, a1, a2, a3, C, D, a4, Y, a5, Z, a6, a7, aa, a8 int32
	var a9, ba, ab, bb, bc, bd, be, bf, ac, bg, cp, bh, cq, n int32
	_, _, _, _, _, _, _, _ = bo, bE, bF, bM, bY, b5, cb, co
	bi = m.G0
	c = bi - 48
	m.G0 = c
	if l1 == 0 {
		goto s
	}
	bj = m.G0
	r = bj - 16
	m.G0 = r
	ad = 1
	if l1 == 0 {
		s = ad
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bk == 19637168 {
		goto t
	}
	Fn4503(m, 16938006, 2967)
	a = m.M
	s = 0
h:
	m.G0 = r + 16
	if s == 0 {
		goto b
	}
s:
	E = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = int32(uint32(bp+-16)>>2) + bq
	if h < E {
		n = E
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if br&2 == 0 {
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, _consts[10]))
	bt = *(*int32)(unsafe.Add(a, uint32(j+180)))
	ae = bt + -1
	F = bs + ae*28
	af = F + 91548
	if 10 < uint32(ae) {
		goto v
	}
	ag = F + 97240
w:
	bu = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	if bu == j {
		goto x
	}
	ah = ag
y:
	bv = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	t = bv
z:
	G = 19717020
	bx = m.G0
	i = bx - 16
	m.G0 = i
	H = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if H == 19614240 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(H+84)))
	if by&536870912 != 0 {
		goto i
	}
	bz = Fn2866(m, H, 19614240)
	a = m.M
	if bz != 0 {
		goto i
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	d = 0
d:
	m.G0 = i + 16
	if d != 0 {
		goto A
	}
	as = 0
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(bH+88)))
	if at == as {
		au = as
		goto B
	}
	bI = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bI
B:
	if au != 0 {
		n = E
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 19717020
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bJ
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[5]))
	bM = Fn4454(m, bL, 16834592, c)
	a = m.M
	n = bK
c:
	m.G0 = c + 48
	return n
e:
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+3836)))
	be = bd + 4
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ac = b + -8
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac
	bg = b + -4
	cp = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf | cp&3
	bh = bc + 3824
	cq = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cq + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bd
	*(*int32)(unsafe.Add(a, uint32(be))) = ac
	n = b
	goto c
C:
	if h == 0 {
		goto e
	}
	if h == 1 {
		a8 = 0
		goto D
	}
	a3 = 20
	C = b + a3
	D = l0 + a3
	a4 = 0
E:
	Y = *(*int32)(unsafe.Add(a, uint32(D+-4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a5 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a5 + 1
F:
	*(*int32)(unsafe.Add(a, uint32(C+-4))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a6 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a6 + 1
G:
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	a7 = 8
	aa = a4 + 2
	if h&2147483646 != aa {
		C = C + a7
		D = D + a7
		a4 = aa
		goto E
	}
	if h&1 == 0 {
		goto e
	}
	a8 = aa
D:
	a9 = 16
	ba = a8 << 2
	ab = *(*int32)(unsafe.Add(a, uint32(l0+a9+ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bb {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bb + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b+a9+ba))) = ab
	goto e
b:
	n = 0
	goto c
t:
	bl = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bl == 0 {
		s = ad
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 16943168
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	bo = Fn4454(m, bn, 16804087, r)
	a = m.M
	s = bm
	goto h
A:
	if d != 0 {
		goto I
	}
	Fn4503(m, 16937622, 714)
	a = m.M
m:
	aC = -1
J:
	x = aC
n:
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bV
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
	bY = Fn4454(m, bX, 17007764, c+32)
	a = m.M
	n = bW
	goto c
u:
	bw = *(*int32)(unsafe.Add(a, uint32(j+132)))
	t = bw
	goto z
v:
	ag = af
	goto w
x:
	ah = af
	goto y
i:
	bA = *(*int32)(unsafe.Add(a, _consts[45]))
	if bA != 19646544 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, _consts[46]))
	if ai != -1 {
		ar = ai
		goto o
	}
L:
	aj = Fn2347(m, G)
	a = m.M
	if aj != -1 {
		ar = aj
		goto o
	}
	u = 0
	k = Fn4477(m)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	if bB == ak {
		goto M
	}
	Fn4456(m, k)
	a = m.M
	d = u
	goto d
o:
	bF = Fn1934(m, t, G, ar, i+12)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = bG
	goto d
M:
	al = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if al != 19614240 {
		goto N
	}
	an = 17017318
	ao = ak
O:
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	bE = Fn4454(m, ao, an, i)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		d = u
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		d = u
		goto d
	}
	Fn2323(m, k)
	a = m.M
	d = u
	goto d
N:
	bC = Fn2866(m, al, 19614240)
	a = m.M
	if bC != 0 {
		goto P
	}
	am = 17017359
Q:
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	an = am
	ao = bD
	goto O
P:
	am = 17017318
	goto Q
I:
	bN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+87))))
	if bO&1 == 0 {
		bP = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, bP, 16928100)
		a = m.M
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(v)) {
		bQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
		x = bQ * (1 - v&3)
		goto n
	}
	av = 3
	aw = int32(uint32(v) >> (uint(av) % 32))
	ax = v & av
	ay = aw<<2 + d
	bR = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	I = bR
	J = ay + 4
	az = aw + -1
R:
	if 3 < uint32(I) {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	w = bS | I<<30
	aA = az + -1
	if 0 < aA {
		I = w
		J = J + -4
		az = aA
		goto R
	}
	if w < 0 {
		goto S
	}
	x = w * (1 - ax)
	goto n
j:
	bT = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bT, 16800745)
	a = m.M
	goto m
S:
	if uint32(ax) < 2 {
		goto j
	}
	aB = -2147483648
	if w == aB {
		aC = aB
		goto J
	}
	goto j
K:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bZ = m.G0
	e = bZ - 32
	m.G0 = e
	b0 = Fn2836(m, o)
	a = m.M
	aD = Fn1956(m, b0, 19716948)
	a = m.M
	if aD != 0 {
		goto T
	}
	b1 = Fn4469(m)
	a = m.M
	if b1 != 0 {
		b = 0
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 19716948
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b2
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[5]))
	b5 = Fn4454(m, b4, 16834592, e)
	a = m.M
	b = b3
a:
	m.G0 = e + 32
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		goto C
	}
	if h == 0 {
		goto U
	}
	aH = 16
	N = 0
	O = b + aH
	aI = h
	P = l0 + aH
V:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+120)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+N)))
	Q = c + 44
	q = Fn3310(m, ce)
	a = m.M
	if q != 0 {
		goto W
	}
	if Q == 0 {
		z = -1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	aL = -1
X:
	if aL < 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aM != 0 {
		S = aM
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(P)))
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		S = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aN + 1
	S = A
p:
	*(*int32)(unsafe.Add(a, uint32(O))) = S
	aO = 4
	aP = aI + -1
	if aP != 0 {
		N = N + 20
		O = O + aO
		aI = aP
		P = P + aO
		goto V
	}
U:
	cf = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if cf < 1 {
		goto e
	}
	cg = m.G0
	f = cg - 16
	m.G0 = f
	if l2 == 0 {
		goto Y
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if T == 19614240 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T+84)))
	if ch&536870912 != 0 {
		goto k
	}
	ci = Fn2866(m, T, 19614240)
	a = m.M
	if ci != 0 {
		goto k
	}
Y:
	Fn4503(m, 16937485, 3817)
	a = m.M
	g = 0
l:
	m.G0 = f + 16
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	co = Fn4454(m, cn, 16962322, c+16)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	if a2 != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
	goto b
T:
	K = 0
	y = Fn1792(m, aD)
	a = m.M
	if y < K {
		b = K
		goto a
	}
	b6 = Fn2836(m, o)
	a = m.M
	aE = Fn1956(m, b6, 19716980)
	a = m.M
	if aE != 0 {
		goto Z
	}
	b7 = Fn4469(m)
	a = m.M
	if b7 != 0 {
		b = K
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19716980
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b8
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
	cb = Fn4454(m, ca, 16834592, e+16)
	a = m.M
	b = b9
	goto a
Z:
	L = 0
	aF = Fn1792(m, aE)
	a = m.M
	if aF < L {
		b = L
		goto a
	}
	p = Fn4590(m, o, y)
	a = m.M
	if p == 0 {
		b = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p+8))) = aF
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	if y == 0 {
		goto q
	}
	aG = y << 2
	if aG == 0 {
		goto q
	}
	base.MemoryFill(m, p+16, int32(0), aG)
q:
	b = p
	goto a
f:
	aL = z
	goto X
W:
	R = Fn1979(m, l2, q, Q)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		z = R
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		z = R
		goto f
	}
	Fn2323(m, q)
	a = m.M
	z = R
	goto f
k:
	U = 0
	V = l2 + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	aR = Fn1692(m, aQ)
	a = m.M
	if aR == U {
		g = U
		goto l
	}
	l = aR
	aS = aQ
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if aS == cj {
		goto ab
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto r
	}
	Fn2323(m, l)
	a = m.M
r:
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	aW = Fn1692(m, aV)
	a = m.M
	if aW != 0 {
		l = aW
		aS = aV
		goto aa
	}
	g = U
	goto l
ab:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	ck = Fn1938(m, l2, f+12, f+8, B, B)
	a = m.M
	if ck == B {
		goto ac
	}
	W = 0
ad:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aX {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aX + 1
ae:
	cl = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*int32)(unsafe.Add(a, uint32(cl+W))) = X
	aY = 0
	cm = Fn1938(m, l2, f+12, f+8, aY, aY)
	a = m.M
	if cm != 0 {
		W = W + 4
		goto ad
	}
ac:
	g = l
	goto l
}
func Fn2926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, b, J, ao, ap, aq, ar, k, as, at, K, x, L, N, au, O int32
	var P, d, av, Q, aw, ax, R, y, ay, S, q, T, e, f, az, aA int32
	var l, U, z, aB, aC, aD, aE, aF, i, aG, aH, aI, aJ, A, V, W int32
	var X, Y, Z, B, aK, C, aL, aM, r, s, aa, g, h, aN, aO, n int32
	var ab, D, aP, aQ, aR, aS, aT, j, aU, aV, aW, aX, E, ac, ad, ae int32
	var af, t, aY, ag, u, ah, aZ, ai, a0, o, aj, F, a1, G, a2, a3 int32
	var H, I, a4, a5, a6, a7, ak, c, v, a8, al, w, a9, am, p int32
	_, _, _, _ = ar, aE, aS, a7
	an = m.G0
	b = an - 32
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if ao&16 != 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = Fn4454(m, aq, 17024118, b)
	a = m.M
	p = 1
d:
	m.G0 = b + 32
	return p
r:
	k = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if k&2 == 0 {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, _consts[10]))
	at = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	K = at + -1
	x = as + K*28
	L = x + 91548
	if 10 < uint32(K) {
		goto t
	}
	N = x + 97240
u:
	au = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	if au == l0 {
		goto v
	}
	O = N
w:
	P = O + 16
x:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k&4096 != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if av != 0 {
		goto g
	}
	if k&512 != 0 {
		R = k
		goto y
	}
	Q = l0 + 84
	*(*int32)(unsafe.Add(a, uint32(Q))) = k | 256
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
z:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ax
y:
	if R&4096 != 0 {
		goto g
	}
	y = 1
	ay = Fn2917(m, l0, y, y)
	a = m.M
	if ay < 0 {
		p = y
		goto d
	}
g:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	q = b + 28
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	e = *(*int32)(unsafe.Add(a, uint32(d+192)))
	f = T + (e^int32(uint32(l1)>>3))&4095*12
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	if az != e {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	if aA != l1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	if l != 0 {
		goto A
	}
	z = 1
i:
	*(*int32)(unsafe.Add(a, uint32(q))) = z
j:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Z == 1 {
		r = Y
		goto k
	}
	B = Z & -2
	aK = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = *(*int32)(unsafe.Add(a, uint32(aK+136)))
	if C == 0 {
		r = Y
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+140)))
	if aM != 0 {
		goto B
	}
	r = C
k:
	s = b + 24
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	g = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	h = aa + (g^int32(uint32(l1)>>3))&4095*12
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	if aN != g {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	if aO != l1 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	if n != 0 {
		goto C
	}
	D = 1
m:
	*(*int32)(unsafe.Add(a, uint32(s))) = D
n:
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if af == 1 {
		goto D
	}
	t = af & -2
	aY = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(aY+136)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	if u&ah != 0 {
		goto o
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	ai = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto o
	}
	Fn2323(m, u)
	a = m.M
o:
	if ag == 0 {
		goto E
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if a0 != 19606500 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if o == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if aj < 1073741824 {
		goto F
	}
	c = o | 1
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v&1 != 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	al = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto q
	}
	Fn2323(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w&1 != 0 {
		p = c
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	am = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		p = c
		goto d
	}
	Fn2323(m, w)
	a = m.M
	p = c
	goto d
s:
	P = l0 + 132
	goto x
t:
	N = L
	goto u
v:
	O = L
	goto w
h:
	if e != 0 {
		i = e
		goto e
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d+206))))
	if 999 < uint32(aB) {
		i = e
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aC != 19646544 {
		i = e
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < aD {
		i = e
		goto e
	}
	aE = Fn2851(m, T, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d+192)))
	i = aF
e:
	aG = Fn2871(m, d, l1, q)
	a = m.M
	if -1 < aG {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto j
A:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(U < 1073741824) {
		z = l | 1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = U + 1
	z = l
	goto i
G:
	if i == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aH != 19646544 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < aI {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))) = aJ & -2
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49]))) = l1
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = X
	if X != 0 {
		goto b
	}
	Fn2323(m, A)
	a = m.M
b:
	goto j
D:
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r == 0 {
		goto I
	}
	I = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, H&-2, l0, d)
	a = m.M
	if I != 0 {
		goto J
	}
	c = 1
	goto a
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	c = a3
	goto a
p:
	G = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, t, 0, l0)
	a = m.M
	if G != 0 {
		goto K
	}
	c = 1
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(o))) = aj + 1
	c = o
	goto a
B:
	F = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, B, l0, d)
	a = m.M
	if F != 0 {
		goto L
	}
	c = 1
	goto a
l:
	if g != 0 {
		j = g
		goto f
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l0+206))))
	if 999 < uint32(aP) {
		j = g
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aQ != 19646544 {
		j = g
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < aR {
		j = g
		goto f
	}
	aS = Fn2851(m, aa, l0)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	j = aT
f:
	aU = Fn2871(m, l0, l1, s)
	a = m.M
	if -1 < aU {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	goto n
C:
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(ab < 1073741824) {
		D = n | 1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	D = n
	goto m
M:
	if j == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aV != 19646544 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < aW {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))) = aX & -2
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ae
	if ae != 0 {
		goto c
	}
	Fn2323(m, E)
	a = m.M
c:
	goto n
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	c = base.B2i32(1073741823 < a1) | F
	goto a
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	c = base.B2i32(1073741823 < a2) | G
	goto a
I:
	if H == 1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	c = H
	goto a
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	c = base.B2i32(1073741823 < a4) | I
	goto a
O:
	if l2 == 0 {
		a5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
		a6 = *(*int32)(unsafe.Add(a, _consts[50]))
		a7 = Fn4454(m, a6, 17029809, b+16)
		a = m.M
		c = 1
		goto a
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	c = ak
	goto a
}
func Fn2960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, e, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, C, D int32
	var aS, aT, aU, aV, aW, E, v, F, G, aX, H, I, w, q, x, aY int32
	var h, y, aZ, a0, a1, J, K, i, a2, L, N, a3, O, a4, P, Q int32
	var a5, R, S, T, a6, n, U, V, W, r, s, z, a7, a8, a9, d int32
	var j, X, Y, Z, ba, bb, bc, o, k, t, aa, ab, ac, ad, p, c int32
	var ae, af, bd, be, ag, u, ah, ai, A, aj, ak, al, am, bf, bg, an int32
	var bh, l, ao, ap, g, bi, bj, bk, aq, bl, bm, ar, as, f, at, au int32
	var av, aw, ax, ay, az, aA, aB, bn, aC, B, bo, bp, aD, aE, bq, br int32
	var b int32
	_, _, _, _, _ = aR, aS, a5, a7, bp
	aF = m.G0
	e = aF - 32
	m.G0 = e
	aG = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aG != 0 {
		goto q
	}
	if l2 == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if aI&32 == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aJ == 0 {
		goto c
	}
q:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	if aK == 1177 {
		goto r
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aM, 17012053)
	a = m.M
	b = aL
a:
	m.G0 = e + 32
	return b
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if C&1048576 == 0 {
		goto s
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	if l0 != 19638356 {
		goto t
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[50]))
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, aU, aT, 19698788)
	a = m.M
	b = D
	goto a
r:
	aN = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	if aN != 1176 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aO
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	aR = Fn4454(m, aQ, 16803461, e+16)
	a = m.M
	b = aP
	goto a
s:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	b = br
	goto a
t:
	if C&2 == 0 {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, _consts[10]))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	E = aW + -1
	v = aV + E*28
	F = v + 91548
	if 10 < uint32(E) {
		goto v
	}
	G = v + 97240
w:
	aX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	if aX == l0 {
		goto x
	}
	H = G
y:
	I = H + 16
z:
	w = *(*int32)(unsafe.Add(a, uint32(I)))
	q = 19698788
	x = e + 28
	aY = m.G0
	h = aY - 16
	m.G0 = h
	y = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if y == 19614240 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y+84)))
	if aZ&536870912 != 0 {
		goto d
	}
	a0 = Fn2866(m, y, 19614240)
	a = m.M
	if a0 != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	z = -1
g:
	m.G0 = h + 16
	if z == 0 {
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[50]))
		a9 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4458(m, a9, a8, q)
		a = m.M
	}
	d = 0
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if j == d {
		b = d
		goto a
	}
	if j != 0 {
		goto A
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if Z == X {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if ba != 0 {
		p = X
		goto b
	}
B:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4466(m, Y, bc, 16896653)
	a = m.M
	c = bb
h:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto i
	}
	Fn2323(m, j)
	a = m.M
i:
	if c == 0 {
		b = d
		goto a
	}
	if c == 0 {
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+87))))
	if be&2 != 0 {
		goto D
	}
C:
	Fn4503(m, 16937432, 3235)
	a = m.M
	A = -1
j:
	if A == 0 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		b = d
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		b = d
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = d
	goto a
u:
	I = l0 + 132
	goto z
v:
	G = F
	goto w
x:
	H = F
	goto y
d:
	a1 = *(*int32)(unsafe.Add(a, _consts[51]))
	if a1 != 19646544 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, _consts[52]))
	if J != -1 {
		T = J
		goto k
	}
F:
	K = Fn2347(m, q)
	a = m.M
	if K != -1 {
		T = K
		goto k
	}
	i = Fn4477(m)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	if a2 == L {
		goto G
	}
	Fn4456(m, i)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	z = -1
	goto g
k:
	a6 = Fn1934(m, w, q, T, h+12)
	a = m.M
	if a6 != -3 {
		goto H
	}
	r = 0
	s = -1
f:
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	z = s
	goto g
G:
	N = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if N != 19614240 {
		goto I
	}
	P = 17017318
	Q = L
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	a5 = Fn4454(m, Q, P, h)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, i)
	a = m.M
	goto e
I:
	a3 = Fn2866(m, N, 19614240)
	a = m.M
	if a3 != 0 {
		goto K
	}
	O = 17017359
L:
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	P = O
	Q = a4
	goto J
K:
	O = 17017318
	goto L
H:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if n == 0 {
		U = 0
		r = U
		s = U
		goto f
	}
	V = 1
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		r = n
		s = V
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
	r = n
	s = V
	goto f
b:
	c = p
	goto h
A:
	o = 0
	k = Fn1692(m, o)
	a = m.M
	if k == o {
		p = o
		goto b
	}
	t = Fn1709(m, k, j)
	a = m.M
	if t != 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		p = o
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		p = o
		goto b
	}
	Fn2323(m, k)
	a = m.M
	c = 0
	goto h
M:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		goto l
	}
	Fn2323(m, t)
	a = m.M
l:
	p = k
	goto b
E:
	al = 17031045
	am = Fn9540(m, al)
	a = m.M
	if -1 < am {
		goto N
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bg, 16876201)
	a = m.M
	l = bf
O:
	if l != 0 {
		goto P
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		b = d
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		b = d
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = d
	goto a
D:
	ag = 0
	u = Fn1720(m, c, ag, ag)
	a = m.M
	if u == 0 {
		A = -1
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto m
	}
	Fn2323(m, u)
	a = m.M
m:
	A = 0
	goto j
P:
	g = Fn594(m, c, 16903895)
	a = m.M
	if g != 0 {
		goto Q
	}
	f = 0
R:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto n
	}
	Fn2323(m, l)
	a = m.M
n:
	if f != 0 {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		b = d
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		b = d
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = d
	goto a
N:
	an = 0
	bh = Fn3308(m, al, am, 1, an, an)
	a = m.M
	l = bh
	goto O
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi+87))))
	if bj&2 == 0 {
		goto T
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aq = bk
U:
	bl = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bm = Fn3437(m, l, aq, bl)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto o
	}
	Fn2323(m, g)
	a = m.M
o:
	f = bm
	goto R
T:
	aq = g + 16
	goto U
S:
	ax = Fn501(m, c)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto p
	}
	Fn2323(m, c)
	a = m.M
p:
	if ax != -1 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		b = d
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		b = d
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = d
	goto a
V:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if 1 < ax {
		goto W
	}
	aC = 17038680
X:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	B = 0
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	bp = Fn4454(m, bo, 17029490, e)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		b = B
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		b = B
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = B
	goto a
W:
	aC = 16835006
	goto X
}
func Fn3305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, p, ay, az, R, q, aA, aB, aC, s, aD, e, t, S, T, f int32
	var z, A, u, B, U, g, V, C, W, X, Y, D, r, v, w, x int32
	var h, aE, aF, aG, c, aH, Z, aa, aI, aJ, E, aK, aL, aM, aN, b int32
	var F, ab, aO, i, y, ac, j, k, aP, ad, aQ, aR, aS, ae, G, H int32
	var af, I, J, aT, ag, ah, l, n, aU, ai, aV, aj, aW, aX, ak, K int32
	var L, al, N, O, aY, am, aZ, P, an, ao, ap, Q, aq, a0, ar, as int32
	var at, o, au, av, aw, a1, a2, a3, d int32
	_, _, _ = ay, aC, a3
	ax = m.G0
	p = ax - 16
	m.G0 = p
	if l0 != 0 {
		goto e
	}
	if l1 == 0 {
		goto e
	}
	ay = 0
	az = m.G0
	R = 16
	q = az - R
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q))) = 16937790
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1921
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = Fn4459(m, aA, aB, 16855515, q)
	a = m.M
	m.G0 = q + R
	d = 0
a:
	m.G0 = p + 16
	return d
e:
	if l1 != -1 {
		e = l1
		goto g
	}
	s = 0
h:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	if aD != 0 {
		s = s + 4
		goto h
	}
	e = (s + 0) >> 2
g:
	switch e {
	case 0:
		d = 19697544
		goto a
	case 1:
		goto i
	default:
	}
j:
	T = 0
	f = l0 + e<<2
	if uint32(f) <= uint32(l0) {
		g = T
		goto k
	}
	z = l0
	A = 0
l:
	u = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(u) <= uint32(A) {
		B = A
		goto m
	}
	if 1114111 < uint32(u) {
		goto n
	}
	B = u
m:
	U = z + 4
	if uint32(U) < uint32(f) {
		z = U
		A = B
		goto l
	}
	g = B
k:
	if e != 0 {
		goto o
	}
	b = 19697544
b:
	if b == 0 {
		d = T
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if F&32 == 0 {
		goto p
	}
	if F&64 != 0 {
		goto q
	}
	ab = 28
r:
	i = b + ab
s:
	y = e << 2
	switch int32(uint32(F)>>2)&7 + -1 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	ac = l0 + y&-16
	if uint32(ac) <= uint32(l0) {
		H = l0
		af = i
		goto w
	}
	j = l0
	k = i
x:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aP)
	ad = 4
	aQ = *(*int32)(unsafe.Add(a, uint32(j+ad)))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(aS)
	ae = k + ad
	G = j + 16
	if uint32(G) < uint32(ac) {
		j = G
		k = ae
		goto x
	}
	H = G
	af = ae
w:
	if uint32(f) <= uint32(H) {
		goto c
	}
	I = H
	J = af
y:
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aT)
	ag = I + 4
	if uint32(ag) < uint32(f) {
		I = ag
		J = J + 1
		goto y
	}
c:
	aZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch aZ {
	case 0:
		goto z
	case 1:
		goto A
	default:
		d = b
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 255 < uint32(t) {
		goto j
	}
	if uint32(t) < 128 {
		goto B
	}
	S = t<<5 + 19723380
C:
	d = S
	goto a
B:
	S = t*24 + 19724404
	goto C
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 1114111
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	a3 = Fn4454(m, a2, 16943630, p)
	a = m.M
	d = a1
	goto a
o:
	if 128 <= uint32(g) {
		goto D
	}
	V = 1
	r = 20
	v = V
	w = 0
	x = 64
	h = V
d:
	if -1 < e {
		goto E
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aF, 16782917)
	a = m.M
	b = aE
	goto b
F:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aN, 16782867)
	a = m.M
	b = aM
	goto b
D:
	C = 28
	if !(256 <= uint32(g)) {
		W = 1
		X = 0
		r = C
		v = W
		w = X
		x = X
		h = W
		goto d
	}
	if !(65536 <= uint32(g)) {
		Y = 0
		r = C
		v = Y
		w = 1
		x = Y
		h = 2
		goto d
	}
	if 1114112 <= uint32(g) {
		goto F
	}
	D = 0
	r = C
	v = D
	w = D
	x = D
	h = 4
	goto d
E:
	if !(uint32(e) < uint32(int32(uint32(r^2147483647)>>(uint(base.I32_ctz(h))%32)))) {
		aG = Fn4493(m)
		a = m.M
		b = aG
		goto b
	}
	c = Fn2589(m, r+h*(e+1))
	a = m.M
	if c == 0 {
		aH = Fn4493(m)
		a = m.M
		b = aH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19646544
	Z = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = Z + 1
G:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	aa = c + 16
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI&-256 | h<<2 | x | 32
	if !(127 < uint32(g)) {
		aJ = 0
		*(*uint8)(unsafe.Add(a, uint32(c+20+e))) = uint8(aJ)
		b = c
		goto b
	}
	E = c + 28
	if v != 0 {
		aK = 0
		*(*uint8)(unsafe.Add(a, uint32(E+e))) = uint8(aK)
		*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
		b = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	if w != 0 {
		aL = 0
		*(*uint16)(unsafe.Add(a, uint32(E+e<<1))) = uint16(aL)
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(E+e<<2))) = 0
	b = c
	goto b
p:
	aO = *(*int32)(unsafe.Add(a, uint32(b+28)))
	i = aO
	goto s
q:
	ab = 20
	goto r
v:
	if y == 0 {
		goto c
	}
	base.MemoryCopy(m, i, l0, y)
	goto c
t:
	ah = l0 + y&-16
	if uint32(ah) <= uint32(l0) {
		L = l0
		al = i
		goto H
	}
	l = l0
	n = i
I:
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aU)
	ai = 4
	aV = *(*int32)(unsafe.Add(a, uint32(l+ai)))
	*(*uint16)(unsafe.Add(a, uint32(n+2))) = uint16(aV)
	aj = 8
	aW = *(*int32)(unsafe.Add(a, uint32(l+aj)))
	*(*uint16)(unsafe.Add(a, uint32(n+ai))) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l+12)))
	*(*uint16)(unsafe.Add(a, uint32(n+6))) = uint16(aX)
	ak = n + aj
	K = l + 16
	if uint32(K) < uint32(ah) {
		l = K
		n = ak
		goto I
	}
	L = K
	al = ak
H:
	if uint32(f) <= uint32(L) {
		goto c
	}
	N = L
	O = al
J:
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(aY)
	am = N + 4
	if uint32(am) < uint32(f) {
		N = am
		O = O + 2
		goto J
	}
	goto c
f:
	Fn2323(m, b)
	a = m.M
	d = aw
	goto a
A:
	Q = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if Q&28 == 4 {
		goto K
	}
	d = b
	goto a
z:
	P = 19697544
	if b == P {
		d = P
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		d = P
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = 19697544
	if ao == 0 {
		aw = ap
		goto f
	}
	d = ap
	goto a
K:
	if Q&32 == 0 {
		goto L
	}
	if Q&64 != 0 {
		goto M
	}
	aq = 28
N:
	ar = b + aq
O:
	as = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	at = as & 255
	if as < 0 {
		goto P
	}
	o = at*24 + 19724404
Q:
	if b == o {
		d = o
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		d = o
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		d = o
		goto a
	}
	aw = o
	goto f
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ar = a0
	goto O
M:
	aq = 20
	goto N
P:
	o = at<<5 + 19723380
	goto Q
}
func Fn3315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, O, w, f, c, ak, P, k, b, al, am, an, ao, p, x, q int32
	var ap, aq, ar, as, Q, d, y, z, at, au, av, aw, r, s, A, B int32
	var l, t, n, R, u, C, S, D, T, v, E, U, V, e, ax, ay int32
	var W, az, aA, X, aB, Y, o, g, h, aC, Z, aD, aE, aF, aa, F int32
	var G, ab, H, I, aG, ac, i, j, aH, ad, aI, ae, aJ, aK, af, J int32
	var K, ag, L, N, aL, ah, ai, aM int32
	if !(-1 < l2) {
		aj = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, aj, 16884468)
		a = m.M
		return -1
	}
	if l2 == 0 {
		goto e
	}
	O = 2
	w = l2 << (uint(O) % 32)
	f = l1 + w
	c = l1 + l2&1073741820<<(uint(O)%32)
	ak = base.B2i32(uint32(c) <= uint32(l1))
	if ak == 0 {
		goto i
	}
	l = 127
	t = -128
	n = l1
c:
	if uint32(f) <= uint32(n) {
		e = l
		goto a
	}
	R = l
	u = t
	C = n
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if S&u == 0 {
		E = R
		U = u
		goto f
	}
	D = u
k:
	if D != -128 {
		goto l
	}
	T = 255
	v = -256
m:
	if v&S == 0 {
		E = T
		U = v
		goto f
	}
	D = v
	goto k
e:
	return 0
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(ax) < uint32(e) {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l2 <= ay-W {
		X = W
		goto g
	}
n:
	az = Fn3247(m, l0, l2, e)
	a = m.M
	if 0 <= az {
		goto o
	}
	return -1
i:
	P = 127
	k = -128
	b = l1
p:
	al = *(*int32)(unsafe.Add(a, uint32(b+4)))
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(b+12)))
	p = al | am | an | ao
	if p&k != 0 {
		goto q
	}
	r = P
	s = k
	A = b
h:
	B = A + 16
	if uint32(c) <= uint32(B) {
		l = r
		t = s
		n = B
		goto c
	}
	P = r
	k = s
	b = B
	goto p
r:
	l = 65535
	t = -65536
	n = z
	goto c
q:
	x = 1114111
	if k == -128 {
		goto s
	}
	if k != -65536 {
		d = b
		y = p
		goto d
	}
	e = x
	goto a
t:
	r = 255
	s = -256
	A = q
	goto h
d:
	if 65536 <= uint32(y) {
		e = x
		goto a
	}
	z = d + 16
	if uint32(c) <= uint32(z) {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+20)))
	au = *(*int32)(unsafe.Add(a, uint32(d+16)))
	av = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if 65536 <= uint32(at|au|av|aw) {
		e = x
		goto a
	}
	r = 65535
	s = -65536
	A = z
	goto h
s:
	if 256 <= uint32(p) {
		d = b
		y = p
		goto d
	}
	q = b + 16
	if !(uint32(q) < uint32(c)) {
		l = 255
		t = -256
		n = q
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aq = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(b+24)))
	as = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Q = ap | aq | ar | as
	if uint32(Q) < 256 {
		goto t
	}
	d = q
	y = Q
	goto d
u:
	e = E
	goto a
f:
	V = C + 4
	if uint32(V) < uint32(f) {
		R = E
		u = U
		C = V
		goto j
	}
	goto u
v:
	e = 1114111
	goto a
l:
	if D == -65536 {
		goto v
	}
	T = 65535
	v = -65536
	goto m
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = aB + X*Y
	switch Y + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	if w == 0 {
		goto b
	}
	base.MemoryCopy(m, o, l1, w)
b:
	ai = l0 + 20
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aM + l2
	goto e
o:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	X = aA
	goto g
x:
	if uint32(c) <= uint32(l1) {
		K = l1
		ag = o
		goto y
	}
	i = l1
	j = o
z:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aH)
	ad = 4
	aI = *(*int32)(unsafe.Add(a, uint32(i+ad)))
	*(*uint16)(unsafe.Add(a, uint32(j+2))) = uint16(aI)
	ae = 8
	aJ = *(*int32)(unsafe.Add(a, uint32(i+ae)))
	*(*uint16)(unsafe.Add(a, uint32(j+ad))) = uint16(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*uint16)(unsafe.Add(a, uint32(j+6))) = uint16(aK)
	af = j + ae
	J = i + 16
	if uint32(J) < uint32(c) {
		i = J
		j = af
		goto z
	}
	K = J
	ag = af
y:
	if uint32(f) <= uint32(K) {
		goto b
	}
	L = K
	N = ag
A:
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(aL)
	ah = L + 4
	if uint32(ah) < uint32(f) {
		L = ah
		N = N + 2
		goto A
	}
	goto b
w:
	if uint32(c) <= uint32(l1) {
		G = l1
		ab = o
		goto B
	}
	g = l1
	h = o
C:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aC)
	Z = 4
	aD = *(*int32)(unsafe.Add(a, uint32(g+Z)))
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(aF)
	aa = h + Z
	F = g + 16
	if uint32(F) < uint32(c) {
		g = F
		h = aa
		goto C
	}
	G = F
	ab = aa
B:
	if uint32(f) <= uint32(G) {
		goto b
	}
	H = G
	I = ab
D:
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aG)
	ac = H + 4
	if uint32(ac) < uint32(f) {
		H = ac
		I = I + 1
		goto D
	}
	goto b
	goto b
}
func Fn3393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var X, B, u, l, h, C, D, i, n, o, v, w, E, F, G, H int32
	var p, j, I, J, x, K, L, b, a, g, N, O, r, P, y, s int32
	var Q, z, R, S, Y, T, A, t, U, V, W, q, k, c, d, e int32
	X = *(*int32)(unsafe.Add(f, uint32(l3)))
	B = l2 + X<<2
	u = *(*int32)(unsafe.Add(f, uint32(l0)))
	if uint32(u) < uint32(l1) {
		goto g
	}
	c = B
	d = u
	e = 0
a:
	*(*int32)(unsafe.Add(f, uint32(l0))) = d
	*(*int32)(unsafe.Add(f, uint32(l3))) = (c - l2) >> 2
	return e
g:
	l = B
	h = u
h:
	C = int32(*(*int8)(unsafe.Add(f, uint32(h))))
	D = C & 255
	if 0 <= C {
		goto i
	}
	b = l
	a = h
	g = D
j:
	if 223 < uint32(g) {
		goto k
	}
	if 194 <= uint32(g) {
		goto l
	}
	c = b
	d = a
	e = 1
	goto a
m:
	c = q
	d = k
	e = 0
	goto a
b:
	if uint32(k) < uint32(l1) {
		l = q
		h = k
		goto h
	}
	goto m
i:
	if h&3 == 0 {
		goto n
	}
	x = l
	K = h
	L = D
o:
	*(*int32)(unsafe.Add(f, uint32(x))) = L
	q = x + 4
	k = K + 1
	goto b
n:
	if uint32(h+4) <= uint32(l1) {
		goto p
	}
	p = l
	j = h
f:
	if j != l1 {
		goto q
	}
	c = p
	d = j
	e = 0
	goto a
p:
	i = l
	n = h
r:
	o = *(*int32)(unsafe.Add(f, uint32(n)))
	if o&-2139062144 == 0 {
		goto s
	}
	p = i
	j = n
	goto f
t:
	p = G
	j = H
	goto f
s:
	*(*int32)(unsafe.Add(f, uint32(i+12))) = int32(uint32(o) >> 24)
	v = 127
	*(*int32)(unsafe.Add(f, uint32(i))) = o & v
	w = 8
	E = 16
	*(*int32)(unsafe.Add(f, uint32(i+w))) = int32(uint32(o)>>(uint(E)%32)) & v
	F = 4
	*(*int32)(unsafe.Add(f, uint32(i+F))) = int32(uint32(o)>>(uint(w)%32)) & v
	G = i + E
	H = n + F
	if uint32(n+w) <= uint32(l1) {
		i = G
		n = H
		goto r
	}
	goto t
q:
	I = int32(*(*int8)(unsafe.Add(f, uint32(j))))
	J = I & 255
	if I < 0 {
		b = p
		a = j
		g = J
		goto j
	}
	x = p
	K = j
	L = J
	goto o
k:
	if 239 < uint32(g) {
		goto u
	}
	O = l1 - a
	if 2 < O {
		goto v
	}
	r = 2
	if O != r {
		goto c
	}
	P = int32(*(*int8)(unsafe.Add(f, uint32(a+1))))
	if -65 < P {
		c = b
		d = a
		e = r
		goto a
	}
	if 4294967199 < uint32(P) {
		goto w
	}
	if g != 224 {
		goto c
	}
	c = b
	d = a
	e = r
	goto a
l:
	if !(2 <= l1-a) {
		c = b
		d = a
		e = 0
		goto a
	}
	N = int32(*(*int8)(unsafe.Add(f, uint32(a+1))))
	if !(N <= -65) {
		c = b
		d = a
		e = 2
		goto a
	}
	*(*int32)(unsafe.Add(f, uint32(b))) = g<<6 + N&255 + -12416
	q = b + 4
	k = a + 2
	goto b
u:
	if uint32(g) <= 244 {
		goto x
	}
	c = b
	d = a
	e = 1
	goto a
v:
	y = 2
	s = int32(*(*int8)(unsafe.Add(f, uint32(a+1))))
	if -65 < s {
		c = b
		d = a
		e = y
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(f, uint32(a+2))))
	if g != 224 {
		goto y
	}
	if 4294967200 <= uint32(s) {
		goto d
	}
	c = b
	d = a
	e = y
	goto a
c:
	c = b
	d = a
	e = 0
	goto a
w:
	if g == 237 {
		c = b
		d = a
		e = r
		goto a
	}
	goto c
d:
	if base.I32_extend8_s(Q) < -64 {
		goto z
	}
	c = b
	d = a
	e = 3
	goto a
y:
	if g != 237 {
		goto d
	}
	if 4294967199 < uint32(s) {
		c = b
		d = a
		e = y
		goto a
	}
	goto d
z:
	*(*int32)(unsafe.Add(f, uint32(b))) = g<<12 + s&255<<6 + Q + -925824
	q = b + 4
	k = a + 3
	goto b
x:
	z = l1 - a
	if 3 < z {
		goto A
	}
	R = 0
	if z < 2 {
		c = b
		d = a
		e = R
		goto a
	}
	S = int32(*(*int8)(unsafe.Add(f, uint32(a+1))))
	if S <= -65 {
		goto B
	}
	c = b
	d = a
	e = 2
	goto a
A:
	A = 2
	t = int32(*(*int8)(unsafe.Add(f, uint32(a+1))))
	if -65 < t {
		c = b
		d = a
		e = A
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(f, uint32(a+3))))
	V = int32(*(*uint8)(unsafe.Add(f, uint32(a+2))))
	if g != 240 {
		goto C
	}
	if 4294967184 <= uint32(t) {
		goto e
	}
	c = b
	d = a
	e = A
	goto a
B:
	if 4294967183 < uint32(S) {
		goto D
	}
	if g == 240 {
		c = b
		d = a
		e = 2
		goto a
	}
E:
	if z != 3 {
		c = b
		d = a
		e = R
		goto a
	}
	Y = int32(*(*int8)(unsafe.Add(f, uint32(a+2))))
	if Y < -64 {
		goto F
	}
	T = 3
G:
	c = b
	d = a
	e = T
	goto a
D:
	if g != 244 {
		goto E
	}
	c = b
	d = a
	e = 2
	goto a
F:
	T = 0
	goto G
e:
	if base.I32_extend8_s(V) <= -65 {
		goto H
	}
	c = b
	d = a
	e = 3
	goto a
C:
	if g != 244 {
		goto e
	}
	if 4294967183 < uint32(t) {
		c = b
		d = a
		e = A
		goto a
	}
	goto e
H:
	if !(base.I32_extend8_s(U) <= -65) {
		c = b
		d = a
		e = 4
		goto a
	}
	*(*int32)(unsafe.Add(f, uint32(b))) = g<<18 + t&255<<12 + V<<6 + U + -63447168
	W = 4
	q = b + W
	k = a + W
	goto b
}
func Fn3481(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, d, S, e, s, l, n, o, T, b, f, t, u, v, U, V int32
	var w, W, x, X, Y, Z, g, y, aa, h, i, ab, ac, z, c, A int32
	var B, C, D, E, p, F, ad, G, ae, q, H, af, I, j, J, K int32
	var ag, ah, L, ai, N, k, O, P, r int32
	var aj, Q int64
	R = m.G0
	d = R - 16
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, _consts[54]))
	if l1 != S {
		goto i
	}
	e = 0
	aj = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	s = Fn4726(m, 1413, 1414, e, e, d+8)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[58])) = s
	if s == e {
		goto j
	}
	Fn3484(m)
	a = m.M
	l = e
	n = 19723380
	o = 19724404
k:
	T = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(l) < 128 {
		goto l
	}
	b = n
m:
	f = Fn4724(m, T, b)
	a = m.M
	if f == 0 {
		goto c
	}
	if f == b {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
e:
	x = l + 1
	if x != 256 {
		l = x
		n = n + 32
		o = o + 24
		goto k
	}
i:
	X = *(*int32)(unsafe.Add(a, _consts[54]))
	if l1 == X {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[59]))))
	if Y&32 == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[54]))
	g = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[60])))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		r = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	r = g
g:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[60]))) = r
h:
	m.G0 = d + 16
	return
j:
	L = 0
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	N = ai + 88
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	if k == L {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto a
	}
	Fn2323(m, k)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16795435
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16814479
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto h
n:
	ag = *(*int32)(unsafe.Add(a, _consts[61]))
	ah = Fn9480(m, ag)
	a = m.M
	Fn5228(m, ah, 1, 16936126, 16878387, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = *(*int32)(unsafe.Add(a, _consts[58]))
	V = Fn4723(m, U, b, b)
	a = m.M
	if V <= -1 {
		goto n
	}
	w = b + 16
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = W | 3
	goto e
l:
	b = o
	goto m
f:
	aa = 0
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	if i == aa {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56]))) = ac + -1
	Fn2386(m, i)
	a = m.M
	c = i
p:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	p = c + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	F = c + -4
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | ad&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = A
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = A
	G = B + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	q = c
q:
	if q != 0 {
		r = q
		goto g
	}
	H = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	I = af + 88
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if j == H {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto b
	}
	Fn2323(m, j)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16795473
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16806334
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto h
o:
	z = Fn4588(m, 19611248)
	a = m.M
	if z != 0 {
		c = z
		goto p
	}
	Fn1928(m, 19614452)
	a = m.M
	q = 0
	goto q
}
func Fn3510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, W, B, n, d, f, g, h, o, aA, C, X, D, Y int32
	var i, aB, q, E, Z, p, r, s, F, G, j, aC, aD, aa, ab, t int32
	var aE, aF, ac, H, aG, u, ad, ae, af, I, J, K, ag, v, aH, ah int32
	var k, ai, w, L, N, aj, x, aI, aJ, ak, al, am, an, O, P, ao int32
	var aK, aL, ap, aq, Q, R, aM, ar, S, T, as, y, aN, at, z, au int32
	var av, U, V, aw, aO, aP, ax, ay, az, e, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	b = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = l + b
	if c < W {
		goto j
	}
	B = W
k:
	n = l2 + 24
	d = l0 + l1
	f = -1
	g = l0 + c + f
	h = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if aA == 0 {
		goto l
	}
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	C = c - h
	if C < b {
		goto m
	}
	X = C
n:
	D = 1
	Y = X - b + D
	i = g
c:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(n+aB&63))))
	E = i + q
	if q != 0 {
		goto o
	}
	Z = 5
p:
	switch Z {
	case 0:
		i = E
		goto c
	default:
		e = f
	case 5:
		goto q
	}
a:
	return e
j:
	B = c
	goto k
d:
	return r + (0 - c) + 1 - l0
b:
	return A - l0
l:
	if uint32(d) <= uint32(g) {
		e = f
		goto a
	}
	if h < l {
		goto r
	}
	J = h
s:
	K = 0 - c
	if c <= b {
		goto t
	}
	ag = -1
	v = g
e:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n+aH&63))))
	k = v + ah
	if ah != 0 {
		goto u
	}
	ai = 17
v:
	switch ai {
	case 0:
		v = k
		goto e
	default:
		e = ag
		goto a
	case 17:
		goto w
	}
m:
	X = b
	goto n
q:
	p = 0
	r = E
	s = i + (D - c) + q
	F = i + (D - b) + q
x:
	if p < b {
		goto y
	}
	G = p
z:
	if c <= G {
		goto f
	}
	j = G
A:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o+j))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	if aC != aD {
		goto B
	}
	aa = j + 1
	if c == aa {
		goto f
	}
	j = aa
	goto A
o:
	Z = base.B2i32(uint32(d) <= uint32(E))
	goto p
g:
	if uint32(I) < uint32(d) {
		i = I
		goto c
	}
	e = f
	goto a
C:
	I = af
	goto g
f:
	if b <= p {
		goto d
	}
	t = p
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o+t))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s+t))))
	if aE != aF {
		goto E
	}
	ac = t + 1
	if b == ac {
		goto d
	}
	t = ac
	goto D
y:
	G = b
	goto z
B:
	if j < B {
		goto F
	}
	ab = F + j
G:
	I = ab
	goto g
F:
	ab = r + l
	goto G
E:
	H = r + h
	if uint32(d) <= uint32(H) {
		e = f
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n+aG&63))))
	if u < Y {
		goto H
	}
	ad = u
I:
	if u != 0 {
		goto J
	}
	ae = 0
K:
	af = H + ae
	if u == 0 {
		p = C
		r = af
		s = s + h
		F = F + h
		goto x
	}
	goto C
H:
	ad = Y
	goto I
J:
	ae = ad
	goto K
r:
	J = l
	goto s
t:
	if 0 < b {
		goto L
	}
	R = g
M:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+aM&63))))
	S = R + ar
	if ar != 0 {
		goto N
	}
	T = 17
O:
	if T == 0 {
		R = S
		goto M
	}
	if T != 17 {
		e = f
		goto a
	}
	A = S + K + 1
	goto b
w:
	w = k + K + 1
	L = w
	N = o
	aj = c
	x = 0
P:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N+b))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+b))))
	if aI == aJ {
		goto Q
	}
	if b-x < B {
		goto R
	}
	ak = k - x + 1
S:
	Q = ak
T:
	if uint32(Q) < uint32(d) {
		v = Q
		goto e
	}
	e = ag
	goto a
u:
	ai = base.B2i32(uint32(d) <= uint32(k))
	goto v
U:
	if b < 1 {
		A = w
		goto b
	}
	O = w
	P = o
	ao = b
V:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aK != aL {
		goto W
	}
	ap = 1
	aq = ao + -1
	if aq == 0 {
		A = w
		goto b
	}
	O = O + ap
	P = P + ap
	ao = aq
	goto V
Q:
	al = 1
	am = -1
	an = aj + am
	if b != an {
		L = L + al
		N = N + al
		aj = an
		x = x + am
		goto P
	}
	goto U
R:
	ak = k + l
	goto S
W:
	Q = k + J
	goto T
L:
	as = -1
	y = g
h:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n+aN&63))))
	z = y + at
	if at != 0 {
		goto X
	}
	au = 17
Y:
	switch au {
	case 0:
		y = z
		goto h
	default:
		e = as
		goto a
	case 17:
		goto Z
	}
N:
	T = base.B2i32(uint32(d) <= uint32(S))
	goto O
i:
	e = as
	goto a
Z:
	av = z + K + 1
	U = av
	V = o
	aw = b
aa:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aO != aP {
		goto ab
	}
	ax = 1
	ay = aw + -1
	if ay == 0 {
		A = av
		goto b
	}
	U = U + ax
	V = V + ax
	aw = ay
	goto aa
X:
	au = base.B2i32(uint32(d) <= uint32(z))
	goto Y
ab:
	az = z + J
	if uint32(az) < uint32(d) {
		y = az
		goto h
	}
	goto i
	goto i
}
func Fn3525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bO, c, Z, aB, bP, bQ, aC, bR, F, p, aD, bS, aa, aE, aF, bT int32
	var bU, bV, bW, aG, bX, bY, bZ, w, aH, aI, l, aJ, b0, aK, b1, aL int32
	var b2, q, b3, b4, b5, b6, b7, b8, ab, aM, b9, G, ca, cb, cc, j int32
	var H, aN, h, x, aO, cd, aP, ce, k, aQ, aR, aS, I, aT, cf, ac int32
	var cg, ad, aU, aV, ch, aW, ci, cj, aX, ae, aY, r, J, af, n, ag int32
	var aZ, a0, K, ah, ai, s, L, ck, cl, b, y, f, cm, a1, a2, cn int32
	var a3, a4, a5, a6, a7, a8, a9, z, ba, bb, co, bc, aj, bd, cp, be int32
	var bf, A, N, O, cq, ak, cr, cs, bg, B, P, ct, bh, bi, bj, bk int32
	var bl, t, bm, bn, cu, bo, bp, bq, cv, br, cw, Q, u, R, bs, bt int32
	var cx, bu, o, bv, al, am, bw, S, an, bx, by, ao, ap, bz, T, aq int32
	var bA, bB, ar, as, bC, U, at, bD, g, bE, au, bF, bG, bH, av, C int32
	var V, W, X, v, cy, cz, cA, d, cB, bI, bJ, cC, cD, aw, cE, cF int32
	var cG, cH, e, ax, bK, cI, Y, cJ, bL, ay, D, az, bM, aA, cK, cL int32
	var cM, E, cN, bN, cO, cP, cQ, cR, i int32
	_, _, _ = bZ, b5, cR
	bO = m.G0
	c = bO - 16
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	if aB == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aB+132)))
	if bP == 0 {
		goto l
	}
	bQ = 0
	aC = *(*int32)(unsafe.Add(a, _consts[16]))
	bR = m.G0
	F = bR - 16
	m.G0 = F
	p = Fn509(m, l1)
	a = m.M
	if p != 0 {
		goto z
	}
	l = -1
i:
	m.G0 = F + 16
	if l != -1 {
		goto A
	}
	aJ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*int32)(unsafe.Add(a, uint32(b0+88)))
	if aK == aJ {
		aL = aJ
		goto B
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	aL = b1
B:
	if aL == 0 {
		goto m
	}
	i = bQ
a:
	m.G0 = c + 16
	return i
l:
	if Z != 19636064 {
		goto C
	}
	aQ = 0
	aR = c + 12
	aS = c + 8
	I = c + 4
	aT = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aT != 19619644 {
		goto D
	}
	ad = 1
E:
	*(*int32)(unsafe.Add(a, uint32(I))) = ad
	aU = ad
F:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aV != 19619644 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = aU >> 31 & 2147483647
H:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aW != 19619644 {
		goto I
	}
	ci = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ci>>31 ^ 2147483647
J:
	ae = 0
n:
	if ae < 0 {
		i = aQ
		goto a
	}
	aY = 8
	r = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	J = c + 12
	af = c + aY
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if -1 < ag {
		goto K
	}
	aZ = ag + r
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ
	if -1 < aZ {
		goto o
	}
	a0 = n >> 31
L:
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
o:
	K = *(*int32)(unsafe.Add(a, uint32(af)))
	if -1 < K {
		goto M
	}
	ah = K + r
	*(*int32)(unsafe.Add(a, uint32(af))) = ah
	if -1 < ah {
		s = ah
		goto p
	}
	ai = n >> 31
N:
	*(*int32)(unsafe.Add(a, uint32(af))) = ai
	s = ai
p:
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	if -1 < n {
		goto O
	}
	if s < L {
		goto P
	}
	b = 0
j:
	if 1 <= b {
		goto Q
	}
	i = 19697544
	goto a
q:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+87))))
	if b4&16 != 0 {
		goto R
	}
	b5 = Fn4492(m)
	a = m.M
	k = 0
c:
	i = k
	goto a
m:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = b2 + l
	goto q
A:
	if -1 < l {
		q = l
		goto q
	}
	goto m
z:
	aD = Fn1792(m, p)
	a = m.M
	if aD != -1 {
		w = aD
		goto r
	}
	bS = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if aE == bS {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if aF == 0 {
		goto f
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[6]))
	bV = Fn4470(m, aF, bU)
	a = m.M
	if bV == bT {
		goto f
	}
	Fn4460(m, aa)
	a = m.M
	if aC != 0 {
		goto S
	}
	bW = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bW&3 == 2 {
		goto T
	}
	aG = 2147483647
U:
	w = aG
r:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		l = w
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		l = w
		goto i
	}
	Fn2323(m, p)
	a = m.M
	l = w
	goto i
f:
	w = -1
	goto r
S:
	bX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bY
	bZ = Fn4459(m, aa, aC, 16846570, F)
	a = m.M
	goto f
T:
	aG = -2147483648
	goto U
R:
	if q < 0 {
		goto V
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q < b6 {
		goto W
	}
V:
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, b8, 16906276)
	a = m.M
	k = b7
	goto c
W:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ab&32 == 0 {
		goto X
	}
	if ab&64 != 0 {
		goto Y
	}
	aM = 28
Z:
	G = l0 + aM
aa:
	switch int32(uint32(ab)>>2)&7 + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	cc = *(*int32)(unsafe.Add(a, uint32(G+q<<2)))
	j = cc
ad:
	if 255 < uint32(j) {
		goto ae
	}
	H = j
af:
	if uint32(H) < 128 {
		goto ag
	}
	aN = H<<5 + 19723380
ah:
	k = aN
	goto c
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	G = b9
	goto aa
Y:
	aM = 20
	goto Z
ae:
	h = Fn3297(m, 1, j)
	a = m.M
	if h != 0 {
		goto ai
	}
	k = 0
	goto c
ac:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(G+q<<1))))
	j = cb
	goto ad
ab:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(G+q))))
	H = ca
	goto af
ag:
	aN = H*24 + 19724404
	goto ah
ai:
	x = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if x&28 != 8 {
		goto aj
	}
	if x&32 == 0 {
		goto ak
	}
	if x&64 != 0 {
		goto al
	}
	aO = 28
am:
	*(*uint16)(unsafe.Add(a, uint32(h+aO))) = uint16(j)
	k = h
	goto c
aj:
	if x&32 == 0 {
		goto an
	}
	if x&64 != 0 {
		goto ao
	}
	aP = 28
ap:
	*(*int32)(unsafe.Add(a, uint32(h+aP))) = j
	k = h
	goto c
ak:
	cd = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*uint16)(unsafe.Add(a, uint32(cd))) = uint16(j)
	k = h
	goto c
al:
	aO = 20
	goto am
an:
	ce = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = j
	k = h
	goto c
ao:
	aP = 20
	goto ap
C:
	cO = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	cR = Fn4454(m, cQ, 17023832, c)
	a = m.M
	i = cP
	goto a
s:
	ae = aX
	goto n
D:
	cf = Fn4095(m, aT, I)
	a = m.M
	if cf == 0 {
		aX = -1
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if ac == -2147483648 {
		ad = -2147483647
		goto E
	}
	if ac != 0 {
		aU = ac
		goto F
	}
	cg = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, cg, 16851345)
	a = m.M
	ae = -1
	goto n
t:
	aX = -1
	goto s
G:
	ch = Fn4095(m, aV, aR)
	a = m.M
	if ch == 0 {
		goto t
	}
	goto H
I:
	cj = Fn4095(m, aW, aS)
	a = m.M
	if cj != 0 {
		goto J
	}
	goto t
Q:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f != 0 {
		goto u
	}
	if y != 1 {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != cm {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a1 != 19646544 {
		goto aq
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a2 <= 1073741823 {
		goto ar
	}
	A = l0
g:
	i = A
	goto a
K:
	if ag < r {
		goto o
	}
	a0 = n>>31 + r
	goto L
M:
	if K < r {
		s = K
		goto p
	}
	ai = n>>31 + r
	goto N
O:
	if L < s {
		goto as
	}
	b = 0
	goto j
P:
	ck = base.I32_div_s(L+(s^-1), 0-n)
	b = ck + 1
	goto j
as:
	cl = base.I32_div_s(s+(L^-1), n)
	b = cl + 1
	goto j
at:
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if R&32 == 0 {
		goto au
	}
	bs = R & 64
	if bs != 0 {
		goto av
	}
	bt = 28
aw:
	bu = bs
	o = l0 + bt
ax:
	bv = int32(uint32(R)>>2) & 7
	if bu != 0 {
		g = 127
		goto d
	}
	switch bv + -1 {
	default:
	case 1:
		goto ay
	case 2:
		goto az
	case 3:
		goto aA
	}
	al = o + f
	am = 0
	bw = b
aB:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if uint32(S) <= uint32(am) {
		an = am
		goto aC
	}
	if base.I32_extend8_s(S) < 0 {
		g = S
		goto d
	}
	an = S
aC:
	bx = bw + -1
	if bx != 0 {
		al = al + y
		am = an
		bw = bx
		goto aB
	}
	g = an
d:
	if b != 0 {
		goto aD
	}
	e = 19697544
b:
	if e == 0 {
		i = aQ
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if ax&32 == 0 {
		goto aE
	}
	if ax&64 != 0 {
		goto aF
	}
	bK = 28
aG:
	Y = e + bK
aH:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = -1
	ay = Y
	D = cJ
	az = Y
	bM = b
	aA = Y
aI:
	switch bv + bL {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o+D<<2)))
	E = cM
w:
	switch int32(uint32(ax)>>2)&7 + bL {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = E
x:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = bM + -1
	if bN != 0 {
		ay = ay + 2
		D = cN + D
		az = az + 1
		bM = bN
		aA = aA + 4
		goto aI
	}
	i = e
	goto a
v:
	N = f + b
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f != 0 {
		goto y
	}
	if N < O {
		goto y
	}
	cq = Fn3457(m, l0)
	a = m.M
	u = cq
e:
	i = u
	goto a
u:
	if y != 1 {
		goto at
	}
	goto v
aq:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if cn&16 != 0 {
		goto aN
	}
	Fn4503(m, 16937790, 2441)
	a = m.M
	A = 0
	goto g
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2 + 1
	A = l0
	goto g
aN:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if a4&64 != 0 {
		a9 = 127
		goto aO
	}
	a5 = 2
	a6 = int32(uint32(a4)>>(uint(a5)%32)) & 7
	if a6 == a5 {
		goto aP
	}
	a7 = 1114111
aQ:
	if a6 == 1 {
		goto aR
	}
	a8 = a7
aS:
	a9 = a8
aO:
	z = Fn3297(m, a3, a9)
	a = m.M
	if z != 0 {
		goto aT
	}
	A = 0
	goto g
aP:
	a7 = 65535
	goto aQ
aR:
	a8 = 255
	goto aS
aT:
	ba = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if ba&32 == 0 {
		goto aU
	}
	if ba&64 != 0 {
		goto aV
	}
	bb = 28
aW:
	bc = z + bb
aX:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aj&32 == 0 {
		goto aY
	}
	if aj&64 != 0 {
		goto aZ
	}
	bd = 28
a0:
	be = l0 + bd
a1:
	bf = int32(uint32(aj)>>2) & 7 * a3
	if bf == 0 {
		goto a2
	}
	base.MemoryCopy(m, bc, be, bf)
a2:
	A = z
	goto g
aU:
	co = *(*int32)(unsafe.Add(a, uint32(z+28)))
	bc = co
	goto aX
aV:
	bb = 20
	goto aW
aY:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	be = cp
	goto a1
aZ:
	bd = 20
	goto a0
y:
	if f < 0 {
		goto a3
	}
	if N < O {
		goto a4
	}
	ak = O
a5:
	if -1 < ak {
		goto a6
	}
a3:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, cs, 16906276)
	a = m.M
	u = cr
	goto e
a6:
	bg = 19697544
	if N < f {
		Q = bg
		goto h
	}
	if O <= f {
		Q = bg
		goto h
	}
	B = ak - f
	P = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if P&64 == 0 {
		goto a7
	}
	if P&32 == 0 {
		goto a8
	}
	bh = l0 + 20
a9:
	bi = bh + f
	if B != 1 {
		goto ba
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(bi))))
	bk = bj & 255
	if bj < 0 {
		goto bb
	}
	bl = bk*24 + 19724404
bc:
	u = bl
	goto e
a4:
	ak = N
	goto a5
h:
	u = Q
	goto e
a7:
	bp = l0 + 28
	bq = int32(uint32(P)>>2) & 7
	if P&32 != 0 {
		br = bp
		goto bd
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = cv
bd:
	cw = Fn3316(m, bq, br+bq*f, B)
	a = m.M
	Q = cw
	goto h
a8:
	ct = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bh = ct
	goto a9
ba:
	t = Fn3297(m, B, 127)
	a = m.M
	if t != 0 {
		goto be
	}
	u = 0
	goto e
bb:
	bl = bk<<5 + 19723380
	goto bc
be:
	bm = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if bm&32 == 0 {
		goto bf
	}
	if bm&64 != 0 {
		goto bg
	}
	bn = 28
bh:
	bo = t + bn
bi:
	if B == 0 {
		Q = t
		goto h
	}
	base.MemoryCopy(m, bo, bi, B)
	u = t
	goto e
bf:
	cu = *(*int32)(unsafe.Add(a, uint32(t+28)))
	bo = cu
	goto bi
bg:
	bn = 20
	goto bh
au:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bu = R & 64
	o = cx
	goto ax
av:
	bt = 20
	goto aw
aA:
	bB = 2
	ar = o + f<<(uint(bB)%32)
	as = 0
	bC = b
bj:
	U = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(U) <= uint32(as) {
		at = as
		goto bk
	}
	if 65535 < uint32(U) {
		g = U
		goto d
	}
	at = U
bk:
	bD = bC + -1
	if bD != 0 {
		ar = ar + y<<(uint(bB)%32)
		as = at
		bC = bD
		goto bj
	}
	g = at
	goto d
ay:
	by = 1
	ao = o + f<<(uint(by)%32)
	ap = 0
	bz = b
bl:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if uint32(T) <= uint32(ap) {
		aq = ap
		goto bm
	}
	if 255 < uint32(T) {
		g = T
		goto d
	}
	aq = T
bm:
	bA = bz + -1
	if bA != 0 {
		ao = ao + y<<(uint(by)%32)
		ap = aq
		bz = bA
		goto bl
	}
	g = aq
	goto d
az:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if 128 <= uint32(g) {
		goto bn
	}
	bE = 1
	C = 20
	V = bE
	W = 0
	X = 64
	v = bE
k:
	if -1 < b {
		goto bo
	}
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cz, 16782917)
	a = m.M
	e = cy
	goto b
bp:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cH, 16782867)
	a = m.M
	e = cG
	goto b
bn:
	au = 28
	if !(256 <= uint32(g)) {
		bF = 1
		bG = 0
		C = au
		V = bF
		W = bG
		X = bG
		v = bF
		goto k
	}
	if !(65536 <= uint32(g)) {
		bH = 0
		C = au
		V = bH
		W = 1
		X = bH
		v = 2
		goto k
	}
	if 1114112 <= uint32(g) {
		goto bp
	}
	av = 0
	C = au
	V = av
	W = av
	X = av
	v = 4
	goto k
bo:
	if !(uint32(b) < uint32(int32(uint32(C^2147483647)>>(uint(base.I32_ctz(v))%32)))) {
		cA = Fn4493(m)
		a = m.M
		e = cA
		goto b
	}
	d = Fn2589(m, C+v*(b+1))
	a = m.M
	if d == 0 {
		cB = Fn4493(m)
		a = m.M
		e = cB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19646544
	bI = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < bI {
		goto bq
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = bI + 1
bq:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	bJ = d + 16
	cC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cC&-256 | v<<2 | X | 32
	if !(127 < uint32(g)) {
		cD = 0
		*(*uint8)(unsafe.Add(a, uint32(d+20+b))) = uint8(cD)
		e = d
		goto b
	}
	aw = d + 28
	if V != 0 {
		cE = 0
		*(*uint8)(unsafe.Add(a, uint32(aw+b))) = uint8(cE)
		*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
		e = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
	if W != 0 {
		cF = 0
		*(*uint16)(unsafe.Add(a, uint32(aw+b<<1))) = uint16(cF)
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aw+b<<2))) = 0
	e = d
	goto b
aE:
	cI = *(*int32)(unsafe.Add(a, uint32(e+28)))
	Y = cI
	goto aH
aF:
	bK = 20
	goto aG
aK:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(o+D<<1))))
	E = cL
	goto w
aJ:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(o+D))))
	E = cK
	goto w
aM:
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(E)
	goto x
aL:
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(E)
	goto x
}
func Fn3949(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, e, b, d, aD, s, j, aE, A, aF, aG, B, C, D, aH, E int32
	var t, F, G, H, k, aI, I, J, K, L, N, aJ, O, aK, aL, aM int32
	var l, n, aN, aO, P, Q, u, g, R, S, T, U, V, v, W, aP int32
	var X, aQ, f, w, o, aR, Y, aS, aT, Z, aa, ab, aU, ac, h, ad int32
	var aV, ae, aW, af, x, aX, aY, ag, aZ, ah, a0, ai, a1, aj, p, ak int32
	var al, i, y, a2, am, a3, a4, q, an, ao, ap, a5, a6, aq, a7, ar int32
	var a8, as, z, a9, ba, at, bb, au, bc, av, bd, aw, r, ax, ay, az int32
	var aA, aB, be, bf, c int32
	aC = m.G0
	e = aC - 32
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 0 {
		goto m
	}
	c = 0
a:
	m.G0 = e + 32
	return c
m:
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if aD != 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	if b < 1 {
		goto e
	}
	s = 0
	j = 16
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	A = *(*int32)(unsafe.Add(a, uint32(aE+j)))
	aF = *(*int32)(unsafe.Add(a, uint32(A+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+112)))
	B = m.T0[aG].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if B != 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aH != 0 {
		h = s
		goto g
	}
	c = 0
	goto a
g:
	ad = 0
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = *(*int32)(unsafe.Add(a, uint32(aV+88)))
	if ae == ad {
		af = ad
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = aW
q:
	if af == 0 {
		goto b
	}
	x = 0
	aX = *(*int32)(unsafe.Add(a, _consts[62]))
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if ag == x {
		ah = x
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = aZ
r:
	a0 = Fn4470(m, ah, aX)
	a = m.M
	if a0 == 0 {
		c = x
		goto a
	}
	ai = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = a1 + 88
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	if p == ai {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto b
	}
	Fn2323(m, p)
	a = m.M
b:
	if h != 0 {
		goto s
	}
	if b < 2 {
		c = 0
		goto a
	}
	i = 0
	y = 20
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	am = *(*int32)(unsafe.Add(a, uint32(a2+y)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+112)))
	q = m.T0[a4].(func(*base.Module, int32) int32)(m, am)
	a = m.M
	if q == 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto h
	}
	Fn2323(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 2
	if i != 0 {
		goto v
	}
	ap = 17032561
w:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ap
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = Fn4454(m, a5, 16913723, e)
	a = m.M
	c = a6
	goto a
n:
	if b != 0 {
		goto x
	}
	f = 19731580
d:
	if f != 0 {
		goto y
	}
	c = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	k = d + -8
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if aI != 0 {
		c = d
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	J = *(*int32)(unsafe.Add(a, uint32(I+3836)))
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	N = d + -4
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | aJ&3
	O = I + 3824
	aK = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aK + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	c = d
	goto a
p:
	E = d + j
	t = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = B
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	if G != 0 {
		goto i
	}
	Fn2323(m, t)
	a = m.M
i:
	H = s + 1
	if b != H {
		s = H
		j = j + 4
		goto o
	}
	goto e
y:
	if b < 1 {
		c = f
		goto a
	}
	w = 0
	o = 16
z:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(aR+o)))
	aS = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+112)))
	Z = m.T0[aT].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	if Z != 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto j
	}
	Fn2323(m, f)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aU != 0 {
		h = w
		goto g
	}
	c = 0
	goto a
x:
	if !(-1 < b) {
		Fn4503(m, 16937735, 40)
		a = m.M
		f = 0
		goto d
	}
	if 20 < uint32(b) {
		goto B
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	l = aM + b<<3
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	if n == aL {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))) = aO + -1
	Fn2386(m, n)
	a = m.M
	u = n
C:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	g = u
D:
	R = b << 2
	if R == 0 {
		goto E
	}
	base.MemoryFill(m, g+16, int32(0), R)
E:
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	v = g + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	W = g + -4
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aP&3
	X = S + 3824
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = v
	f = g
	goto d
l:
	f = 0
	goto d
F:
	Q = Fn4493(m)
	a = m.M
	if Q != 0 {
		g = Q
		goto D
	}
	goto l
k:
	P = Fn4590(m, 19637168, b)
	a = m.M
	if P != 0 {
		u = P
		goto C
	}
	goto l
B:
	if 536870907 < uint32(b) {
		goto F
	}
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(f+o))) = Z
	ac = w + 1
	if b != ac {
		w = ac
		o = o + 4
		goto z
	}
	c = f
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h + aA
	if h == aA {
		goto G
	}
	aB = 17003082
H:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aB
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	bf = Fn4454(m, be, 16913625, e+16)
	a = m.M
	c = bf
	goto a
u:
	aq = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, uint32(a7+88)))
	if ar == aq {
		as = aq
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = a8
I:
	if as == 0 {
		goto c
	}
	z = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[62]))
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if at == z {
		au = z
		goto J
	}
	bb = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bb
J:
	bc = Fn4470(m, au, a9)
	a = m.M
	if bc == 0 {
		c = z
		goto a
	}
	av = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = bd + 88
	r = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	if r == av {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto c
	}
	Fn2323(m, r)
	a = m.M
c:
	az = i + 1
	if b+-1 != az {
		i = az
		y = y + 4
		goto t
	}
	c = 0
	goto a
v:
	ap = 17003082
	goto w
G:
	aB = 17032561
	goto H
}
func Fn4016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Z, c, aa, d, v, ab, ac, b, w, e, x, f, g, y, z, h int32
	var A, B, C, t, D, E, i, F, G, H, I, J, ad, j, K, k int32
	var L, l, n, N, O, o, P, Q, R, u, S, T, p, U, V, W int32
	var X, ae, q, af, Y, ag, ah, r int32
	var s int64
	Z = m.G0
	c = Z - 32
	m.G0 = c
	if l5 == 0 {
		d = l4
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	d = aa + l4
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	if uint32(d) < 9 {
		b = c
		goto b
	}
	v = Fn2579(m, d<<2)
	a = m.M
	if v != 0 {
		b = v
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = Fn1228(m, ab)
	a = m.M
	r = ac
a:
	m.G0 = c + 32
	return r
b:
	if l2 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + 1
c:
	if l4 == 0 {
		goto d
	}
	if l4 == 1 {
		D = 0
		goto g
	}
	e = l3
	x = 0
	f = b
h:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y < 1073741824 {
		goto i
	}
	z = g | 1
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	h = *(*int32)(unsafe.Add(a, uint32(e+4)))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A < 1073741824 {
		goto k
	}
	B = h | 1
l:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = B
	C = 8
	t = x + 2
	if l4&-2 != t {
		e = e + C
		x = t
		f = f + C
		goto h
	}
	if l4&1 == 0 {
		goto d
	}
	D = t
g:
	E = D << 2
	i = *(*int32)(unsafe.Add(a, uint32(l3+E)))
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if F < 1073741824 {
		goto m
	}
	G = i | 1
n:
	*(*int32)(unsafe.Add(a, uint32(b+E))) = G
d:
	if l5 != 0 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if H < 1073741824 {
		goto p
	}
	I = l1 | 1
q:
	J = 0
	ad = Fn4014(m, l0, I, l2, b, l4, J, J)
	a = m.M
	q = ad
r:
	if uint32(d) < 9 {
		goto s
	}
	Fn2582(m, b)
	a = m.M
s:
	if q != 0 {
		goto t
	}
	r = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	z = g
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
	B = h
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	G = i
	goto n
o:
	j = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	if j < 1 {
		goto e
	}
	if j == 1 {
		S = 0
		goto u
	}
	K = l4 << 2
	k = b + K
	L = 0
	l = l3 + K
v:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if N < 1073741824 {
		goto w
	}
	O = n | 1
x:
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	o = *(*int32)(unsafe.Add(a, uint32(l+4)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if P < 1073741824 {
		goto y
	}
	Q = o | 1
z:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = Q
	R = 8
	u = L + 2
	if j&2147483646 != u {
		k = k + R
		L = u
		l = l + R
		goto v
	}
	if j&1 == 0 {
		goto e
	}
	S = u
u:
	T = (S + l4) << 2
	p = *(*int32)(unsafe.Add(a, uint32(l3+T)))
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if U < 1073741824 {
		goto A
	}
	V = p | 1
B:
	*(*int32)(unsafe.Add(a, uint32(b+T))) = V
e:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W < 1073741824 {
		goto C
	}
	X = l1 | 1
D:
	ae = Fn4014(m, l0, X, l2, b, l4, l5, 0)
	a = m.M
	q = ae
	goto r
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + 1
	I = l1
	goto q
w:
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	O = n
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	Q = o
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 1
	V = p
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = W + 1
	X = l1
	goto D
t:
	af = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[63])))
	if Y == 0 {
		ag = Fn4015(m, l0, q, 0)
		a = m.M
		r = ag
		goto a
	}
	ah = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l0, q, 0)
	a = m.M
	r = ah
	goto a
}
func Fn4403(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, d, y, b, n, z, aw, ax, A, ay, g, az, B, C, s, D int32
	var aA, aB, E, aC, h, aD, F, G, H, I, t, J, aE, aF, K, aG int32
	var i, aH, L, N, O, P, Q, R, S, aI, T, aJ, U, V, W, f int32
	var aK, X, Y, u, Z, aa, ab, aL, aM, ac, aN, v, j, aO, ad, ae int32
	var aP, c, af, ag, l, o, aQ, aR, ah, aS, aT, ai, aU, aV, aj, aW int32
	var e, aX, ak, al, w, am, aY, aZ, an, a0, k, ao, a1, ap, p, aq int32
	var ar, a2, as, at, x, au, av, q int32
	r = 0
	d = Fn2315(m, r)
	a = m.M
	if d == r {
		q = r
		goto e
	}
	y = 0
	b = Fn2315(m, y)
	a = m.M
	if b == y {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 0 {
		goto s
	}
	z = Fn9540(m, n)
	a = m.M
	if -1 < z {
		goto t
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ax, 16876201)
	a = m.M
	g = aw
u:
	if g == 0 {
		goto c
	}
	az = Fn2354(m, b, 16943086, g)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto h
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto h
	}
	Fn2323(m, g)
	a = m.M
h:
	if az < 0 {
		goto c
	}
s:
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s == 0 {
		goto v
	}
	D = Fn9540(m, s)
	a = m.M
	if -1 < D {
		goto w
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aB, 16876201)
	a = m.M
	h = aA
x:
	if h == 0 {
		goto c
	}
	aD = Fn2354(m, b, 16943047, h)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto i
	}
	Fn2323(m, h)
	a = m.M
i:
	if aD < 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H != 0 {
		t = H
		goto j
	}
	f = b
f:
	aK = Fn2354(m, d, 16894119, f)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto k
	}
	Fn2323(m, f)
	a = m.M
k:
	if aK < 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u != 0 {
		goto y
	}
	Z = 19619644
	aa = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < aa {
		j = Z
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = aa + 1
	j = Z
l:
	aO = Fn2354(m, d, 16875789, j)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto m
	}
	Fn2323(m, j)
	a = m.M
m:
	if aO < 0 {
		goto a
	}
	aP = m.G0
	c = aP - 48
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if af == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ag != 0 {
		goto A
	}
	l = af
B:
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aQ = Fn9534(m, o, 16811200)
	a = m.M
	if aQ == 0 {
		goto n
	}
	aR = Fn9534(m, o, 16942191)
	a = m.M
	if aR == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ah == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	aS = Fn3330(m, 16834842, c+32)
	a = m.M
	e = aS
d:
	m.G0 = c + 48
	if e == 0 {
		goto a
	}
	aX = Fn2354(m, d, 16924665, e)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto o
	}
	Fn2323(m, e)
	a = m.M
o:
	if aX < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if w != 0 {
		goto D
	}
	return d
e:
	return q
a:
	x = 0
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		q = x
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		q = x
		goto e
	}
	Fn2323(m, d)
	a = m.M
	q = x
	goto e
b:
	S = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if T == S {
		U = S
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = aJ
E:
	if U != 0 {
		goto a
	}
	V = 19619644
	W = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < W {
		f = V
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = W + 1
	f = V
	goto f
p:
	Fn2323(m, b)
	a = m.M
	goto b
F:
	if n != 0 {
		f = b
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto b
	}
	goto p
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P == 0 {
		goto p
	}
	goto b
t:
	A = 0
	ay = Fn3308(m, n, z, 1, A, A)
	a = m.M
	g = ay
	goto u
j:
	J = Fn9540(m, t)
	a = m.M
	if -1 < J {
		goto G
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aF, 16876201)
	a = m.M
	i = aE
H:
	if i == 0 {
		goto c
	}
	aH = Fn2354(m, b, 16943095, i)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto q
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto q
	}
	Fn2323(m, i)
	a = m.M
q:
	if 0 <= aH {
		f = b
		goto f
	}
	goto c
v:
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if I == 0 {
		goto F
	}
	t = I
	goto j
w:
	E = 0
	aC = Fn3308(m, s, D, 1, E, E)
	a = m.M
	h = aC
	goto x
G:
	K = 0
	aG = Fn3308(m, t, J, 1, K, K)
	a = m.M
	i = aG
	goto H
y:
	ab = Fn9540(m, u)
	a = m.M
	if -1 < ab {
		goto I
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aM, 16876201)
	a = m.M
	v = aL
J:
	if v == 0 {
		goto a
	}
	j = v
	goto l
I:
	ac = 0
	aN = Fn3308(m, u, ab, 1, ac, ac)
	a = m.M
	v = aN
	goto J
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aj != 0 {
		goto K
	}
	e = 19619644
	goto d
A:
	l = ag
	goto B
n:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ai == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	aU = Fn3330(m, 16834845, c)
	a = m.M
	e = aU
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	aT = Fn3330(m, 16832626, c+16)
	a = m.M
	e = aT
	goto d
L:
	aV = Fn3310(m, l)
	a = m.M
	e = aV
	goto d
K:
	aW = Fn3310(m, aj)
	a = m.M
	e = aW
	goto d
D:
	am = Fn9540(m, w)
	a = m.M
	if -1 < am {
		goto M
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aZ, 16876201)
	a = m.M
	k = aY
N:
	if k != 0 {
		goto O
	}
	ao = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = a1 + 88
	p = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	if p == ao {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto g
	}
	Fn2323(m, p)
	a = m.M
g:
	return d
O:
	a2 = Fn2354(m, d, 16781257, k)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto r
	}
	Fn2323(m, k)
	a = m.M
r:
	if a2 <= -1 {
		goto a
	}
	return d
M:
	an = 0
	a0 = Fn3308(m, w, am, 1, an, an)
	a = m.M
	k = a0
	goto N
}
func Fn4773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, a5, a6, a7, a8, i, a9, q, ba, bb, bc, bd, k, be, V int32
	var bf, r, bg, d, s, W, bh, e, g, bi, f, bj, bk, X, Y, Z int32
	var aa, ab, ac, ad, o, ae, af, bl, ag, B, ah, bm, ai, aj, t, ak int32
	var bn, al, bo, bp, am, bq, u, an, br, bs, ao, bt, bu, ap, bv, bw int32
	var bx, by, p, aq, bz, ar, v, as, at, C, bA, bB, bC, au, bD, bE int32
	var av, bF, bG, bH, D, bI, bJ, bK, bL, bM, aw, ax, bN, c, bO, bP int32
	var bQ, bR, ay, E, bS, j, az, w, bT, bU, bV, l, bW, bX, aA, bY int32
	var bZ, F, b0, aB, G, b1, b2, b3, b4, b5, b6, b7, aC, aD, b8, b9 int32
	var ca, aE, aF, aG, aH, H, cb, I, cc, aI, aJ, x, y, cd, ce, aK int32
	var n, aL, aM, aN, aO, J, aP, cf, aQ, cg, K, h, ch, aR, ci, cj int32
	var aS, ck, aT, L, cl, cm, N, aU, cn, co, aV, aW, cp, aX, aY, cq int32
	var cr, aZ, z, a0, a1, O, cs, P, Q, ct, cu, a2, a3, R, A int32
	var S, T, U int64
	_, _, _, _, _, _, _, _ = bx, bI, bN, bV, bX, bZ, b5, ca
	a4 = m.G0
	b = a4 - 48
	m.G0 = b
	a5 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = *(*int32)(unsafe.Add(a, _consts[54]))
	if a6 == a7 {
		d = l0
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[54]))
	i = Fn5298(m, a8, 5)
	a = m.M
	if i == 0 {
		goto p
	}
	a9 = Fn5698(m)
	a = m.M
	q = i + 16
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ba | 2
	*(*int32)(unsafe.Add(a, uint32(i+108))) = a9
	bb = *(*int32)(unsafe.Add(a, _consts[65]))
	if bb != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = i
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bc | 8
p:
	if i != 0 {
		goto C
	}
	A = 0
d:
	m.G0 = b + 48
	return A
o:
	s = a5 + 16
	W = 0
	bh = Fn4859(m, l1, l2, b+24)
	a = m.M
	if bh < W {
		goto D
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bi != 1 {
		D = W
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if d == l0 {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+87))))
	if bk&16 != 0 {
		goto F
	}
	Fn4503(m, 16937790, 2441)
	a = m.M
	t = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if t != 0 {
		goto s
	}
	A = 0
	goto d
C:
	bd = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k == bd {
		goto G
	}
	be = *(*int32)(unsafe.Add(a, uint32(k+120)))
	if be == 0 {
		goto H
	}
	Fn4341(m, k)
	a = m.M
H:
	V = k + 16
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bf & -17
	r = 0
	*(*int32)(unsafe.Add(a, uint32(k+32))) = r
	*(*int32)(unsafe.Add(a, _consts[10])) = r
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	Fn4654(m, bg, k, r)
	a = m.M
G:
	if i == 0 {
		goto I
	}
	Fn5299(m, i)
	a = m.M
I:
	d = i
	goto o
a:
	R = b + 24
	U = 0
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(R))) = U
	A = 0
	goto d
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
g:
	if c == 0 {
		goto a
	}
	goto f
J:
	ct = *(*int32)(unsafe.Add(a, _consts[61]))
	cu = Fn9480(m, ct)
	a = m.M
	Fn5228(m, cu, 1, 16795274, 16779219, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Q = b + 24
	T = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(Q))) = T
	A = P
	goto d
K:
	b7 = 0
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+3864)))
	if aD < b7 {
		goto t
	}
	if aD != 0 {
		goto L
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[59])))
	if base.B2i32(b8&256 != 0) == 0 {
		goto t
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	b9 = *(*int32)(unsafe.Add(a, _consts[66]))
	ca = Fn4454(m, b9, 16807907, b)
	a = m.M
	goto g
D:
	E = b + 24
	bS = m.G0
	j = bS - 48
	m.G0 = j
	az = *(*int32)(unsafe.Add(a, uint32(b+36)))
	w = *(*int32)(unsafe.Add(a, uint32(az)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = S
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = S
	switch bT {
	case 0:
		goto M
	case 1:
		l = 16854268
		goto b
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto P
	case 5:
		goto Q
	case 6:
		goto R
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	bU = *(*int32)(unsafe.Add(a, _consts[4]))
	bV = Fn4454(m, bU, 16855399, j)
	a = m.M
i:
	m.G0 = j + 48
	if d == l0 {
		goto a
	}
	F = 0
	b0 = m.G0
	aB = 16
	G = b0 - aB
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = F
	Fn4472(m, 16841367, F, F)
	a = m.M
	m.G0 = G + aB
	b1 = Fn4469(m)
	a = m.M
	if b1 == 0 {
		goto u
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = Fn4474(m, b3)
	a = m.M
	if b4 == b2 {
		goto S
	}
	Fn4479(m)
	a = m.M
u:
	Fn5277(m, d)
	a = m.M
	b5 = Fn5332(m, l0)
	a = m.M
	Fn5312(m, d)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn4467(m, b6, 16853689)
	a = m.M
	goto a
q:
	bI = base.B2i32(d == l0)
	if d == l0 {
		c = e
		goto T
	}
	bJ = Fn4469(m)
	a = m.M
	if bJ == 0 {
		goto v
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = Fn4474(m, bL)
	a = m.M
	if bM == bK {
		goto U
	}
	Fn4479(m)
	a = m.M
v:
	if e == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto j
	}
	Fn2323(m, e)
	a = m.M
j:
	Fn5277(m, d)
	a = m.M
	bN = Fn5332(m, l0)
	a = m.M
	Fn5312(m, d)
	a = m.M
	c = 0
T:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bO != 2 {
		goto K
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bP != 0 {
		goto V
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
W:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19618688
	bR = Fn4750(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bR
V:
	ay = Fn2273(m, 0, l3, 1013, g)
	a = m.M
	if ay == 0 {
		goto a
	}
	P = ay
	goto h
e:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	bA = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if bC != -1 {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if au == 19619052 {
		goto w
	}
	bD = Fn2866(m, au, 19619052)
	a = m.M
	if bD != 0 {
		goto w
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	av = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	bG = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	bH = Fn4765(m, d, bF, bG, g, b+4)
	a = m.M
	D = bH
	goto q
s:
	bn = *(*int32)(unsafe.Add(a, _consts[10]))
	al = b + 4
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	bp = Fn3312(m, bn, bo, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al))) = bp
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bq = m.G0
	u = bq - 16
	m.G0 = u
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an == 19619052 {
		goto x
	}
	br = Fn2866(m, an, 19619052)
	a = m.M
	if br != 0 {
		goto x
	}
	bs = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bs, 16899825)
	a = m.M
	p = -1
c:
	m.G0 = u + 16
	if -1 < p {
		goto e
	}
	aq = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = bz + 88
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	if v == aq {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto k
	}
	Fn2323(m, v)
	a = m.M
k:
	goto e
E:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	goto s
F:
	X = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if Y&64 != 0 {
		ad = 127
		goto ab
	}
	Z = 2
	aa = int32(uint32(Y)>>(uint(Z)%32)) & 7
	if aa == Z {
		goto ac
	}
	ab = 1114111
ad:
	if aa == 1 {
		goto ae
	}
	ac = ab
af:
	ad = ac
ab:
	o = Fn3297(m, X, ad)
	a = m.M
	if o != 0 {
		goto ag
	}
	t = 0
	goto r
ac:
	ab = 65535
	goto ad
ae:
	ac = 255
	goto af
ag:
	ae = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if ae&32 == 0 {
		goto ah
	}
	if ae&64 != 0 {
		goto ai
	}
	af = 28
aj:
	ag = o + af
ak:
	B = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if B&32 == 0 {
		goto al
	}
	if B&64 != 0 {
		goto am
	}
	ah = 28
an:
	ai = f + ah
ao:
	aj = int32(uint32(B)>>2) & 7 * X
	if aj == 0 {
		goto ap
	}
	base.MemoryCopy(m, ag, ai, aj)
ap:
	t = o
	goto r
ah:
	bl = *(*int32)(unsafe.Add(a, uint32(o+28)))
	ag = bl
	goto ak
ai:
	af = 20
	goto aj
al:
	bm = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ai = bm
	goto ao
am:
	ah = 20
	goto an
x:
	if am != 0 {
		goto aq
	}
	ao = -1
	bt = Fn4469(m)
	a = m.M
	if bt != 0 {
		p = ao
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bu, 16965334)
	a = m.M
	p = ao
	goto c
aq:
	ap = Fn2277(m, e)
	a = m.M
	if ap == 0 {
		bv = *(*int32)(unsafe.Add(a, _consts[4]))
		bw = Fn2281(m, e)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(u))) = bw
		bx = Fn4454(m, bv, 16940840, u)
		a = m.M
		p = -1
		goto c
	}
	by = Fn2031(m, ap, 16943106, am)
	a = m.M
	p = by
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	goto Z
w:
	bE = *(*int32)(unsafe.Add(a, uint32(e+8)))
	av = bE
	goto Y
U:
	Fn5395(m, 0)
	a = m.M
	goto v
ar:
	Fn4456(m, w)
	a = m.M
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	bY = *(*int32)(unsafe.Add(a, _consts[4]))
	bZ = Fn4454(m, bY, aA, j+16)
	a = m.M
	goto i
M:
	if w != 0 {
		goto ar
	}
	aA = 0
	goto y
b:
	if w == 0 {
		aA = l
		goto y
	}
	Fn4456(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = s
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	bX = Fn4491(m, bW, l, j+32)
	a = m.M
	goto i
N:
	l = 16854387
	goto b
R:
	l = 16899477
	goto b
Q:
	l = 16899421
	goto b
P:
	l = 16882847
	goto b
O:
	l = 16798720
	goto b
S:
	Fn5395(m, 0)
	a = m.M
	goto u
t:
	if d == l0 {
		goto as
	}
	aE = Fn4829(m, l0, D, l2)
	a = m.M
	if aE != 0 {
		P = aE
		goto h
	}
	goto a
as:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+3848)))
	if aG == 0 {
		goto J
	}
	aH = 8
	H = *(*int32)(unsafe.Add(a, uint32(D+aH)))
	cb = *(*int32)(unsafe.Add(a, uint32(l2+aH)))
	I = aF + 3852
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if cc != 0 {
		goto z
	}
	aI = 0
	aJ = 0
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67])))
	if y == aJ {
		goto at
	}
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67]))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68]))) = ce + -1
	Fn2386(m, y)
	a = m.M
	n = y
au:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+3836)))
	aN = aM + 4
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	J = n + -8
	*(*int32)(unsafe.Add(a, uint32(aO))) = J
	aP = n + -4
	cf = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO | cf&3
	*(*int32)(unsafe.Add(a, uint32(n+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aI
	aQ = aL + 3824
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cg + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = aM
	*(*int32)(unsafe.Add(a, uint32(aN))) = J
	K = n
av:
	*(*int32)(unsafe.Add(a, uint32(I))) = K
	if K == 0 {
		goto g
	}
z:
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	ch = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if H < ch {
		goto aw
	}
	aR = 19619644
	ci = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+84)))
	if cj&33554432 == 0 {
		goto ax
	}
	aS = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = aS + 1
ay:
	ck = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aT = h + 8
	L = *(*int32)(unsafe.Add(a, uint32(aT)))
	if ck <= L {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = L + 1
	cl = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(cl+L<<2))) = aR
	N = 0
A:
	if N < 0 {
		goto g
	}
	goto z
aA:
	K = aJ
	goto av
at:
	aK = Fn4588(m, 19608672)
	a = m.M
	if aK == 0 {
		goto aA
	}
	n = aK
	goto au
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
aB:
	cn = *(*int32)(unsafe.Add(a, uint32(h+4)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn+87))))
	if co&2 != 0 {
		goto aC
	}
	if c == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	Fn4503(m, 16937432, 480)
	a = m.M
	O = -1
B:
	if O < 0 {
		goto f
	}
	cs = Fn512(m, aG, cb, c)
	a = m.M
	if cs < 0 {
		goto f
	}
	P = c
	goto h
ax:
	Fn4503(m, 16937432, 569)
	a = m.M
	N = -1
	goto A
az:
	cm = Fn1700(m, h, aR)
	a = m.M
	N = cm
	goto A
aC:
	cp = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if uint32(H) < uint32(cp) {
		goto aD
	}
	if c == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	cq = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn4467(m, cq, 16906114)
	a = m.M
	O = -1
	goto B
aD:
	cr = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aZ = cr + H<<2
	z = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c
	if z == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto n
	}
	Fn2323(m, z)
	a = m.M
n:
	O = 0
	goto B
}
func Fn4816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, f, N, O, P, a5, Q, z, a6, R, S, a7, a8, t, T, a9 int32
	var ba, bb, U, n, bc, V, W, X, Y, bd, be, Z, bf, h, aa, bg int32
	var k, bh, A, bi, bj, bk, B, ab, bl, o, ac, ad, C, bm, u, ae int32
	var af, i, ag, ah, ai, bn, aj, D, bo, ak, al, bp, bq, am, br, d int32
	var an, ao, ap, E, bs, e, v, bt, bu, bv, j, p, aq, ar, as, bw int32
	var c, bx, at, au, by, bz, bA, bB, av, aw, ax, w, bC, bD, ay, bE int32
	var az, bF, bG, bH, bI, bJ, q, b, aA, aB, aC, aD, F, aE, G, H int32
	var aF, aG, aH, I, aI, bK, aJ, J, K, aK, bL, bM, bN, aL, bO, aM int32
	var aN, aO, aP, bP, bQ, bR, aQ, r, bS, aR, aS, aT, aU, aV, L, bT int32
	var bU, s, x, aW, bV, bW, bX, l, bY, bZ, b0, b1, b2, b3, b4, y int32
	var aX, aY, g, aZ, a0, a1, a2, b5, b6 int32
	var a3 int64
	_, _, _ = bE, bM, b3
	a4 = m.G0
	f = a4 - 32
	m.G0 = f
	if l3 == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[69])))
	if O != 0 {
		P = 0
		a5 = m.G0
		Q = 16
		z = a5 - Q
		m.G0 = z
		*(*int32)(unsafe.Add(a, uint32(z)+12)) = P
		a6 = *(*int32)(unsafe.Add(a, _consts[61]))
		Fn5620(m, 19721924, a6, 17034350, P)
		a = m.M
		m.G0 = z + Q
	}
	R = 16938524
	S = Fn9540(m, R)
	a = m.M
	if -1 < S {
		goto v
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, a8, 16876201)
	a = m.M
	n = a7
w:
	if n == 0 {
		goto a
	}
	bc = Fn4786(m, n)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto l
	}
	Fn2323(m, n)
	a = m.M
l:
	if bc < 1 {
		goto a
	}
	X = 16938524
	Y = Fn9540(m, X)
	a = m.M
	if -1 < Y {
		goto x
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, be, 16876201)
	a = m.M
	h = bd
y:
	if h == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = m.G0
	k = bg - 16
	m.G0 = k
	bh = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	A = *(*int32)(unsafe.Add(a, uint32(bh+3848)))
	if A != 0 {
		goto z
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4466(m, aa, bj, 16820272)
	a = m.M
	i = bi
d:
	m.G0 = k + 16
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto m
	}
	Fn2323(m, h)
	a = m.M
m:
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N+3856))) = i
	if O != 0 {
		ai = 0
		bn = m.G0
		aj = 16
		D = bn - aj
		m.G0 = D
		*(*int32)(unsafe.Add(a, uint32(D)+12)) = ai
		bo = *(*int32)(unsafe.Add(a, _consts[61]))
		Fn5620(m, 19721924, bo, 17034194, ai)
		a = m.M
		m.G0 = D + aj
	}
	ak = 16849890
	al = Fn9540(m, ak)
	a = m.M
	if -1 < al {
		goto A
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bq, 16876201)
	a = m.M
	d = bp
B:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 16898845
	an = 16777656
	ao = 16
	ap = f + ao
	E = 0
	bs = m.G0
	e = bs - ao
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	v = Fn5126(m, an, E)
	a = m.M
	if v < E {
		j = E
		goto h
	}
	if v != 0 {
		goto C
	}
	j = 19619644
h:
	m.G0 = e + 16
	if j == 0 {
		goto n
	}
	p = Fn2315(m, j)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto o
	}
	Fn2323(m, j)
	a = m.M
o:
	if p == 0 {
		goto n
	}
	as = 0
	bw = m.G0
	c = bw - 48
	m.G0 = c
	bx = Fn4854(m, c+16, d)
	a = m.M
	if bx < as {
		b = as
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	at = Fn4772(m, l1, c+16, c+12)
	a = m.M
	if at != 0 {
		q = at
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	if au == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(au+4)))
	if by != 0 {
		q = 0
		goto e
	}
E:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bz == 0 {
		goto F
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn4762(m, bA, bB)
	a = m.M
F:
	av = *(*int32)(unsafe.Add(a, _consts[71]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == 0 {
		goto G
	}
	ax = aw
	w = av + 4
H:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bD = Fn3447(m, bC, ax)
	a = m.M
	if bD != 0 {
		goto I
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if ay != 0 {
		ax = ay
		w = w + 8
		goto H
	}
G:
	bE = Fn4502(m, d)
	a = m.M
	q = 0
e:
	Fn4852(m, c+16)
	a = m.M
	b = q
D:
	m.G0 = c + 48
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto p
	}
	Fn2323(m, d)
	a = m.M
p:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto q
	}
	Fn2323(m, p)
	a = m.M
q:
	if b == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if F == 19619052 {
		goto J
	}
	aE = 19619052
	G = *(*int32)(unsafe.Add(a, uint32(F+172)))
	if G != 0 {
		goto K
	}
	H = F
L:
	if H != aE {
		goto M
	}
	K = 1
r:
	if K == 0 {
		goto i
	}
J:
	aK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aK == 19619052 {
		goto s
	}
	bL = Fn2866(m, aK, 19619052)
	a = m.M
	if bL != 0 {
		goto s
	}
	bM = Fn4492(m)
	a = m.M
	aL = 0
N:
	if aL != 0 {
		goto i
	}
	bO = Fn2275(m, b)
	a = m.M
	if -1 < bO {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	if aN == 0 {
		L = b
		goto j
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16938561
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16892556
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
O:
	m.G0 = f + 32
	return
P:
	b5 = *(*int32)(unsafe.Add(a, _consts[61]))
	b6 = Fn9480(m, b5)
	a = m.M
	Fn5228(m, b6, 1, 16795274, 16779219, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto O
v:
	t = 0
	T = Fn3308(m, R, S, 1, t, t)
	a = m.M
	if T == t {
		U = t
		goto Q
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[10]))
	bb = Fn3312(m, ba, T, a9)
	a = m.M
	U = bb
Q:
	n = U
	goto w
x:
	Z = 0
	bf = Fn3308(m, X, Y, 1, Z, Z)
	a = m.M
	h = bf
	goto y
z:
	bk = Fn510(m, A, h, k+12)
	a = m.M
	if bk < 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if B == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ab == 19619052 {
		i = B
		goto d
	}
	bl = Fn2866(m, ab, 19619052)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bl != 0 {
		i = o
		goto d
	}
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
	Fn2323(m, o)
	a = m.M
g:
	C = Fn2262(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	if C == 0 {
		goto f
	}
	bm = Fn512(m, A, h, C)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bm == 0 {
		i = u
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto f
	}
	Fn2323(m, u)
	a = m.M
f:
	i = 0
	goto d
A:
	am = 0
	br = Fn3308(m, ak, al, 1, am, am)
	a = m.M
	d = br
	goto B
R:
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	bT = 0
	bU = m.G0
	s = bU - 16
	m.G0 = s
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if i == bT {
		goto S
	}
	l = Fn2348(m, i, 16868544)
	a = m.M
	if l != 0 {
		goto T
	}
	g = 0
b:
	m.G0 = s + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	if a0 != 0 {
		goto t
	}
	Fn2323(m, b)
	a = m.M
t:
	if g == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
	goto c
j:
	Fn2323(m, L)
	a = m.M
	goto a
i:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(bR+3848)))
	if aQ == bP {
		goto P
	}
	r = Fn3310(m, 16849890)
	a = m.M
	if r != 0 {
		goto U
	}
	aT = -1
V:
	if -1 < aT {
		goto R
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		goto a
	}
	L = b
	goto j
n:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto a
	}
	L = d
	goto j
C:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bt
	if v == 1 {
		bu = Fn5127(m, e+8, e+4)
		a = m.M
		j = bu
		goto h
	}
	bv = Fn5128(m, e+8, e+4, 0, v)
	a = m.M
	j = bv
	goto h
W:
	Fn5245(m, 16795274, 16779219)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+3848)))
	if bI == 0 {
		goto W
	}
	bJ = Fn4773(m, l1, az, c+16, p)
	a = m.M
	q = bJ
	goto e
I:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if az != 0 {
		goto X
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bG = Fn4747(m, l1, bF)
	a = m.M
	q = bG
	goto e
k:
	K = J
	goto r
K:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if aH < 1 {
		J = aG
		goto k
	}
	I = G + 16
	aI = aH
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if bK == aE {
		goto Z
	}
	aJ = aI + -1
	if aJ == 0 {
		J = aG
		goto k
	}
	I = I + 4
	aI = aJ
	goto Y
aa:
	J = 0
	goto k
M:
	aF = *(*int32)(unsafe.Add(a, uint32(H+128)))
	if aF != 0 {
		H = aF
		goto L
	}
	goto aa
Z:
	K = 1
	goto r
s:
	bN = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aL = bN
	goto N
U:
	bS = Fn512(m, aQ, r, b)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto u
	}
	Fn2323(m, r)
	a = m.M
u:
	aT = bS
	goto V
S:
	aW = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if aW == 0 {
		goto ab
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	if bV != 0 {
		g = 0
		goto b
	}
ab:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4466(m, x, bX, 16896653)
	a = m.M
	g = bW
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	bY = Fn2373(m, l)
	a = m.M
	if bY != 0 {
		goto ac
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[5]))
	b3 = Fn4459(m, x, b2, 16904163, s)
	a = m.M
	y = b1
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		g = y
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		g = y
		goto b
	}
	Fn2323(m, l)
	a = m.M
	g = y
	goto b
ac:
	b4 = Fn910(m, x, l, 16963338, f)
	a = m.M
	y = b4
	goto ad
}
func Fn5378(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, bw, b, bx, Z, aa, c, d, ab, l, ac, ad, ae, e, af, by int32
	var z, bz, bA, bB, A, ag, ah, n, ai, aj, ak, bC, B, bD, bE, bF int32
	var C, al, am, o, an, ao, ap, bG, D, bH, bI, bJ, E, aq, ar, p int32
	var as, at, au, bK, F, bL, bM, bN, G, av, aw, q, ax, ay, az, H int32
	var bO, aA, r, bP, bQ, bR, bS, bT, bU, bV, bW, aB, bX, I, aC, bY int32
	var aD, s, aE, aF, aG, aH, bZ, aI, J, b0, aJ, b1, b2, aK, b3, aL int32
	var b4, aM, b5, aN, t, aO, aP, K, b6, aQ, L, aR, u, b7, aS, h int32
	var aT, b8, b9, ca, aU, N, cb, cc, i, cd, v, ce, cf, aV, aW, O int32
	var cg, ch, aX, aY, P, aZ, a0, a1, ci, a2, Q, cj, ck, j, cl, w int32
	var cm, cn, a3, a4, R, co, cp, a5, a6, S, a7, a8, a9, ba, bb, bc int32
	var bd, be, cq, bf, T, cr, cs, k, ct, x, cu, cv, bg, bh, U, cw int32
	var cx, bi, bj, V, bk, bl, f, g, y, bm, bn, bo, bp, bq, br, bs int32
	var bt, cy, cz, W, cA, cB, cC, bu, cD, cE, X, cF, cG, cH, bv int32
	_, _, _, _, _, _, _, _ = bT, b9, cf, ch, cn, cp, cv, cx
	Y = 0
	bw = m.G0
	b = bw - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	bx = Fn5392(m, b+28)
	a = m.M
	if bx != 0 {
		goto z
	}
	Z = 0
	aa = l0 + 88
	c = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	if c == 0 {
		f = Y
		g = Z
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
A:
	l = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if l == 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
o:
	if l != 0 {
		e = l
		goto p
	}
	ad = 19619644
	ae = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < ae {
		e = ad
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = ae + 1
	e = ad
p:
	if l1 == 0 {
		goto e
	}
	af = 19715248
	by = *(*int32)(unsafe.Add(a, _consts[10]))
	z = *(*int32)(unsafe.Add(a, uint32(by+3840)))
	if z != 0 {
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4467(m, bz, 16899179)
	a = m.M
	A = -1
q:
	if -1 < A {
		goto f
	}
	ag = 0
	ah = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	if n == ag {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto f
	}
	Fn2323(m, n)
	a = m.M
f:
	ak = 19715348
	bC = *(*int32)(unsafe.Add(a, _consts[10]))
	B = *(*int32)(unsafe.Add(a, uint32(bC+3840)))
	if B != 0 {
		goto C
	}
	bD = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4467(m, bD, 16899179)
	a = m.M
	C = -1
r:
	if -1 < C {
		goto g
	}
	al = 0
	am = l0 + 88
	o = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	if o == al {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto g
	}
	Fn2323(m, o)
	a = m.M
g:
	ap = 19715380
	bG = *(*int32)(unsafe.Add(a, _consts[10]))
	D = *(*int32)(unsafe.Add(a, uint32(bG+3840)))
	if D != 0 {
		goto D
	}
	bH = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4467(m, bH, 16899179)
	a = m.M
	E = -1
s:
	if -1 < E {
		goto h
	}
	aq = 0
	ar = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	if p == aq {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto h
	}
	Fn2323(m, p)
	a = m.M
h:
	au = 19715312
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	F = *(*int32)(unsafe.Add(a, uint32(bK+3840)))
	if F != 0 {
		goto E
	}
	bL = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4467(m, bL, 16899179)
	a = m.M
	G = -1
t:
	if -1 < G {
		goto e
	}
	av = 0
	aw = l0 + 88
	q = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	if q == av {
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
	az = 19711328
	H = b + 40
	bO = m.G0
	aA = 16
	r = bO - aA
	m.G0 = r
	bP = *(*int32)(unsafe.Add(a, _consts[72]))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+87))))
	if bQ&aA != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[5]))
	bT = Fn4454(m, bS, 17030080, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	I = -1
u:
	m.G0 = r + 16
	if -1 < I {
		goto i
	}
	aC = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = bY + 88
	s = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	if s == aC {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto i
	}
	Fn2323(m, s)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aG != 0 {
		goto G
	}
	aH = 19619644
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	bZ = m.G0
	aI = 16
	J = bZ - aI
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b
	b0 = Fn5582(m, l0, 16871195, 16963326, b)
	a = m.M
	m.G0 = J + aI
	if -1 < b0 {
		goto v
	}
	aJ = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[70]))
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*int32)(unsafe.Add(a, uint32(b2+88)))
	if aK == aJ {
		aL = aJ
		goto I
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	aL = b3
I:
	b4 = Fn4470(m, aL, b1)
	a = m.M
	if b4 == 0 {
		goto J
	}
	aM = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = b5 + 88
	t = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM
	if t == aM {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto j
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto j
	}
	Fn2323(m, t)
	a = m.M
j:
	f = e
	g = d
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bn
	if bn != 0 {
		goto k
	}
	Fn2323(m, y)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto l
	}
	Fn2323(m, g)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		goto n
	}
	Fn2323(m, f)
	a = m.M
n:
	m.G0 = b + 48
	return
K:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cE = 0
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if X == cE {
		goto w
	}
	cF = Fn5286(m, X)
	a = m.M
	if cF == 0 {
		goto w
	}
	cG = *(*int32)(unsafe.Add(a, uint32(X+8)))
	Fn5284(m, cG)
	a = m.M
w:
	cH = Fn5233(m)
	a = m.M
	if cH < 0 {
		goto L
	}
	bv = cD
M:
	Fn9315(m, bv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cz = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if W == cz {
		goto x
	}
	cA = Fn5286(m, W)
	a = m.M
	if cA == 0 {
		goto x
	}
	cB = *(*int32)(unsafe.Add(a, uint32(W+8)))
	Fn5284(m, cB)
	a = m.M
x:
	cC = Fn5233(m)
	a = m.M
	if cC < 0 {
		goto N
	}
	bu = cy
O:
	Fn9315(m, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	A = bB
	goto q
B:
	if c == 0 {
		bA = Fn1979(m, z, af, 0)
		a = m.M
		A = bA >> 31
		goto q
	}
	bB = Fn1964(m, z, af, c)
	a = m.M
	goto P
Q:
	C = bF
	goto r
C:
	if d == 0 {
		bE = Fn1979(m, B, ak, 0)
		a = m.M
		C = bE >> 31
		goto r
	}
	bF = Fn1964(m, B, ak, d)
	a = m.M
	goto Q
R:
	E = bJ
	goto s
D:
	if c == 0 {
		bI = Fn1979(m, D, ap, 0)
		a = m.M
		E = bI >> 31
		goto s
	}
	bJ = Fn1964(m, D, ap, c)
	a = m.M
	goto R
S:
	G = bN
	goto t
E:
	if e == 0 {
		bM = Fn1979(m, F, au, 0)
		a = m.M
		G = bM >> 31
		goto t
	}
	bN = Fn1964(m, F, au, e)
	a = m.M
	goto S
F:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+8)))
	aB = *(*int32)(unsafe.Add(a, uint32(bW+3840)))
	if aB == 0 {
		*(*int32)(unsafe.Add(a, uint32(H))) = 0
		I = bU
		goto u
	}
	bX = Fn1954(m, aB, az, H)
	a = m.M
	I = bX
	goto u
G:
	aH = aG
	goto H
v:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aR == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	u = Fn899(m, aR, b+28, 3, 0)
	a = m.M
	if u != 0 {
		goto U
	}
	b7 = Fn5392(m, b+44)
	a = m.M
	if b7 != 0 {
		goto K
	}
	aS = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[73]))
	b9 = Fn9475(m, b8)
	a = m.M
	ca = m.G0
	aU = 16
	N = ca - aU
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aT
	cb = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn5580(m, 19721924, cb, 17036019, aT)
	a = m.M
	m.G0 = N + aU
	cc = m.G0
	i = cc - 16
	m.G0 = i
	cd = Fn5572(m, 19721924, i+12)
	a = m.M
	if -1 < cd {
		goto V
	}
	v = Fn4477(m)
	a = m.M
	Fn2320(m, h)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, _consts[61]))
	cf = Fn9501(m, 17033923, 16, 1, ce)
	a = m.M
	Fn2320(m, v)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto a
	}
	Fn2323(m, v)
	a = m.M
a:
	m.G0 = i + 16
	a1 = 0
	ci = m.G0
	a2 = 16
	Q = ci - a2
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a1
	cj = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn5580(m, 19721924, cj, 17035965, a1)
	a = m.M
	m.G0 = Q + a2
	ck = m.G0
	j = ck - 16
	m.G0 = j
	cl = Fn5572(m, 19721924, j+12)
	a = m.M
	if -1 < cl {
		goto W
	}
	w = Fn4477(m)
	a = m.M
	Fn2320(m, c)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, _consts[61]))
	cn = Fn9501(m, 17033923, 16, 1, cm)
	a = m.M
	Fn2320(m, w)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto b
	}
	Fn2323(m, w)
	a = m.M
b:
	m.G0 = j + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		f = e
		g = d
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba == 0 {
		bd = h
		goto y
	}
	f = e
	g = d
	goto d
J:
	K = 0
	b6 = m.G0
	aQ = 16
	L = b6 - aQ
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = K
	Fn4472(m, 16871367, K, K)
	a = m.M
	m.G0 = L + aQ
	goto v
T:
	be = 0
	cq = m.G0
	bf = 16
	T = cq - bf
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = be
	cr = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn5580(m, 19721924, cr, 17034621, be)
	a = m.M
	m.G0 = T + bf
	cs = m.G0
	k = cs - 16
	m.G0 = k
	ct = Fn5572(m, 19721924, k+12)
	a = m.M
	if -1 < ct {
		goto X
	}
	x = Fn4477(m)
	a = m.M
	Fn2320(m, c)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, _consts[61]))
	cv = Fn9501(m, 17033923, 16, 1, cu)
	a = m.M
	Fn2320(m, x)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bg {
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bh
	if bh != 0 {
		goto c
	}
	Fn2323(m, x)
	a = m.M
c:
	m.G0 = k + 16
	f = e
	g = d
	goto d
y:
	Fn2323(m, bd)
	a = m.M
	f = e
	g = d
	goto d
U:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		f = e
		g = d
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		f = e
		g = d
		goto d
	}
	bd = u
	goto y
V:
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if O == 0 {
		Fn2320(m, h)
		a = m.M
		cg = *(*int32)(unsafe.Add(a, _consts[61]))
		ch = Fn9501(m, 17033923, 16, 1, cg)
		a = m.M
		goto a
	}
	if O != 19619644 {
		goto Y
	}
	aX = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, _consts[64])) = aY
	if aY != 0 {
		goto a
	}
	Fn2323(m, 19619644)
	a = m.M
	goto a
Y:
	Fn5396(m, O, i, h, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a0
	if a0 != 0 {
		goto a
	}
	Fn2323(m, P)
	a = m.M
	goto a
W:
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if R == 0 {
		Fn2320(m, c)
		a = m.M
		co = *(*int32)(unsafe.Add(a, _consts[61]))
		cp = Fn9501(m, 17033923, 16, 1, co)
		a = m.M
		goto b
	}
	if R != 19619644 {
		goto Z
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < a5 {
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, _consts[64])) = a6
	if a6 != 0 {
		goto b
	}
	Fn2323(m, 19619644)
	a = m.M
	goto b
Z:
	Fn5396(m, R, j, c, 0)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a8
	if a8 != 0 {
		goto b
	}
	Fn2323(m, S)
	a = m.M
	goto b
X:
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if U == 0 {
		Fn2320(m, c)
		a = m.M
		cw = *(*int32)(unsafe.Add(a, _consts[61]))
		cx = Fn9501(m, 17033923, 16, 1, cw)
		a = m.M
		goto c
	}
	if U != 19619644 {
		goto aa
	}
	bi = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < bi {
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, _consts[64])) = bj
	if bj != 0 {
		goto c
	}
	Fn2323(m, 19619644)
	a = m.M
	goto c
aa:
	Fn5396(m, U, k, c, 0)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bk {
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bl
	if bl != 0 {
		goto c
	}
	Fn2323(m, V)
	a = m.M
	goto c
N:
	bu = 120
	goto O
L:
	bv = 120
	goto M
}
func Fn5920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, e, ac, q, g, B, r, s, C, ad, k, ae, af, ag, l, D int32
	var ah, E, ai, F, G, H, aj, ak, al, I, t, J, u, K, am, an int32
	var ao, v, ap, L, aq, N, h, f, w, n, ar, b, O, P, i, as int32
	var at, Q, au, d, av, aw, ax, ay, j, az, x, aA, aB, o, aC, aD int32
	var R, y, S, T, U, V, aE, aF, W, X, aG, aH, aI, z, aJ, aK int32
	var p, aL, aM, A, Y, Z, aa, aN, aO, c int32
	_, _, _, _, _, _ = ak, an, aB, aD, aK, aM
	ab = m.G0
	e = ab - 48
	m.G0 = e
	if l3 == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	q = ac + l2
d:
	g = 0
	B = Fn4625(m, l1, l2, g, l3, 19853356, g, 2, g, g, e+40)
	a = m.M
	if B == g {
		c = g
		goto a
	}
	r = B
	s = q
m:
	if s != 0 {
		goto n
	}
	G = 15
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H == 19619052 {
		goto e
	}
	aj = Fn2866(m, H, 19619052)
	a = m.M
	if aj != 0 {
		goto e
	}
	ak = Fn4492(m)
	a = m.M
	I = 0
p:
	h = 0
	f = I
	w = 1
	n = G
f:
	ar = *(*int32)(unsafe.Add(a, uint32(f+4)))
	b = Fn5916(m, ar)
	a = m.M
	if b != 0 {
		goto q
	}
	c = 0
a:
	m.G0 = e + 48
	return c
l:
	if l1 == 0 {
		q = l2
		goto d
	}
	if 3 <= uint32(l2) {
		q = l2
		goto d
	}
	r = l1
	s = l2
	goto m
r:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aO, 16868313)
	a = m.M
	c = aN
	goto a
g:
	J = 4
	u = *(*int32)(unsafe.Add(a, uint32(r+J)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	if K == 19619052 {
		goto h
	}
	am = Fn2866(m, K, 19619052)
	a = m.M
	if am != 0 {
		goto h
	}
	an = Fn4492(m)
	a = m.M
	v = 0
s:
	if u != 0 {
		goto t
	}
	h = 0
	f = v
	w = 1
	n = t
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if C == 0 {
		t = 15
		goto g
	}
	ad = m.G0
	k = ad - 16
	m.G0 = k
	ae = Fn1789(m, C, k+12)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if af == 0 {
		l = ae
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ag, 16788227)
	a = m.M
	l = -1
u:
	m.G0 = k + 16
	if l != -1 {
		goto v
	}
	D = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if E == D {
		F = D
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = ai
w:
	if F != 0 {
		c = 0
		goto a
	}
v:
	if s != 1 {
		t = l
		goto g
	}
	G = l
	goto o
e:
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	I = al
	goto p
h:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	v = ao
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, uint32(u+4)))
	L = *(*int32)(unsafe.Add(a, uint32(ap+80)))
	if L != 0 {
		goto x
	}
	N = 0
y:
	if N == 0 {
		goto r
	}
	h = u
	f = v
	w = 0
	n = t
	goto f
x:
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	N = base.B2i32(aq != 0)
	goto y
q:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 2129
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 2130
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	O = b + 8
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	if w != 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b+76))) = h
z:
	i = Fn8721(m, O, n, 16983231, 56)
	a = m.M
	switch i + 4 {
	case 0:
		goto B
	default:
	case 2:
		goto C
	case 4:
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if i == -6 {
		goto E
	}
	z = aI
F:
	if z != 0 {
		p = z
		goto b
	}
	switch i + 5 {
	case 0:
		p = 16868017
		goto b
	default:
	case 2:
		goto G
	case 3:
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16796669
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	aK = Fn4454(m, aJ, 16834682, e)
	a = m.M
I:
	A = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		c = A
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		c = A
		goto a
	}
	aa = A
J:
	Fn2323(m, b)
	a = m.M
	c = aa
	goto a
B:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aH, 16796622)
	a = m.M
	c = aG
	goto a
C:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto j
	}
	Fn2323(m, b)
	a = m.M
j:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aF, 16853552)
	a = m.M
	c = aE
	goto a
D:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(b+73))) = uint8(as)
	if !(n <= -1) {
		c = b
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if at == 0 {
		c = b
		goto a
	}
	Q = 0
	au = m.G0
	d = au - 80
	m.G0 = d
	av = *(*int32)(unsafe.Add(a, uint32(b+76)))
	aw = Fn524(m, av, d+36, Q)
	a = m.M
	if aw == -1 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+44))
	j = Fn8725(m, b+8, ax, ay)
	a = m.M
	Fn519(m, d+36)
	a = m.M
	if j == 0 {
		R = Q
		goto K
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if j == -6 {
		goto L
	}
	x = az
M:
	if x != 0 {
		o = x
		goto c
	}
	switch j + 5 {
	case 0:
		o = 16868017
		goto c
	default:
	case 2:
		goto N
	case 3:
		goto O
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16795104
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	aB = Fn4454(m, aA, 16834682, d)
	a = m.M
k:
	R = -1
K:
	m.G0 = d + 80
	if !(R <= -1) {
		c = b
		goto a
	}
	y = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		c = y
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T == 0 {
		aa = y
		goto J
	}
	c = y
	goto a
c:
	aC = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 16795104
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	aD = Fn4454(m, aC, 16830555, d+16)
	a = m.M
	goto k
L:
	x = 16875404
	goto M
O:
	o = 16890529
	goto c
N:
	o = 16939073
	goto c
b:
	aL = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 16796669
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	aM = Fn4454(m, aL, 16830555, e+16)
	a = m.M
	goto I
E:
	z = 16875404
	goto F
H:
	p = 16890529
	goto b
G:
	p = 16939073
	goto b
}
func Fn6262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, i, a5, ab, a6, C, u, L, n, v, D, N, ac, ad, ae, af int32
	var O, ag, E, P, w, a7, a8, a9, j, ba, bb, bc, ah, bd, d, be int32
	var F, bf, G, bg, ai, H, bh, Q, o, aj, ak, al, am, R, an, ao int32
	var ap, S, aq, ar, bi, x, as, bj, bk, at, T, au, y, bl, bm, bn int32
	var k, bo, bp, bq, av, br, e, bs, I, bt, J, bu, aw, K, bv, U int32
	var p, ax, ay, az, aA, V, aB, aC, aD, W, aE, aF, bw, z, aG, bx int32
	var by, aH, bz, q, r, s, h, t, A, bA, aI, aJ, bB, g, aK, aL int32
	var aM, aN, aO, aP, B, bC, c, aQ, aR, aS, X, b, Y, bD, aT, bE int32
	var aU, bF, Z, aV, bG, aW, bH, bI, bJ, aX, bK, aa, aY, aZ, a0, a1 int32
	var a2, a3, f int32
	var l int64
	_, _, _, _ = bd, br, bA, bJ
	a4 = m.G0
	i = a4 - 48
	m.G0 = i
	if l3 == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	C = a5 + l2
j:
	u = 0
	L = 1
	n = Fn4625(m, l1, l2, u, l3, 19862468, L, L, u, u, i+16)
	a = m.M
	if n == u {
		f = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	D = 0
	N = 16795051
	ac = 16967237
	ad = C + -1
	if ad == D {
		q = ac
		r = v
		s = L
		h = D
		t = N
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ae != 0 {
		goto o
	}
	E = 1
	P = ad
p:
	w = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if w != 0 {
		goto q
	}
	T = 16967237
	au = P
r:
	y = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if y != 0 {
		goto s
	}
	aH = 16795051
t:
	bz = *(*int32)(unsafe.Add(a, uint32(n+16)))
	q = T
	r = v
	s = E
	h = bz
	t = aH
b:
	A = Fn2579(m, 128)
	a = m.M
	if A != 0 {
		goto u
	}
	bA = Fn4493(m)
	a = m.M
	b = 0
g:
	if b != 0 {
		goto v
	}
	f = 0
a:
	m.G0 = i + 48
	return f
n:
	if l1 == 0 {
		C = l2
		goto j
	}
	ab = 1
	if l2 != ab {
		C = l2
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = 16967237
	r = a6
	s = ab
	h = 0
	t = 16795051
	goto b
o:
	af = 0
	O = Fn2345(m, ae)
	a = m.M
	if O < af {
		f = af
		goto a
	}
	ag = C + -2
	if ag != 0 {
		E = O
		P = ag
		goto p
	}
	q = ac
	r = v
	s = O
	h = 0
	t = N
	goto b
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+87))))
	if a8&16 != 0 {
		goto w
	}
	a9 = m.G0
	j = a9 - 16
	m.G0 = j
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	if w != 19619644 {
		goto x
	}
	ah = 16896318
y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(j))) = 16821997
	bd = Fn4454(m, ba, 16823403, j)
	a = m.M
	m.G0 = j + 16
	f = 0
	goto a
w:
	d = Fn3380(m, w, i+12)
	a = m.M
	if d == 0 {
		goto z
	}
	if d&3 == 0 {
		o = d
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if be != 0 {
		goto A
	}
	as = d - d
B:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if as == bj {
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bk, 16842662)
	a = m.M
z:
	f = 0
	goto a
x:
	bb = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	ah = bc
	goto y
C:
	at = P + -1
	if at == 0 {
		q = d
		r = v
		s = E
		h = D
		t = N
		goto b
	}
	T = d
	au = at
	goto r
d:
	as = x - d
	goto B
c:
	aj = o + -5
	ak = o + -4
D:
	al = 4
	am = aj + al
	R = ak + al
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	ao = -2139062144
	if (16843008-an|an)&ao == ao {
		aj = am
		ak = R
		goto D
	}
	ap = am
	S = R
E:
	aq = 1
	ar = ap + aq
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bi != 0 {
		ap = ar
		S = S + aq
		goto E
	}
	x = ar
	goto d
A:
	F = d + 1
	if F&3 == 0 {
		o = F
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bf == 0 {
		x = F
		goto d
	}
	G = d + 2
	if G&3 == 0 {
		o = G
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bg == 0 {
		x = G
		goto d
	}
	ai = 3
	H = d + ai
	if H&ai == 0 {
		o = H
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bh == 0 {
		x = H
		goto d
	}
	Q = d + 4
	if Q&3 != 0 {
		x = Q
		goto d
	}
	o = Q
	goto c
s:
	bl = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+87))))
	if bm&16 != 0 {
		goto F
	}
	bn = m.G0
	k = bn - 16
	m.G0 = k
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	if y != 19619644 {
		goto G
	}
	av = 16896318
H:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 17022718
	*(*int32)(unsafe.Add(a, uint32(k))) = 16821997
	br = Fn4454(m, bo, 16823403, k)
	a = m.M
	m.G0 = k + 16
	f = 0
	goto a
F:
	e = Fn3380(m, y, i+12)
	a = m.M
	if e == 0 {
		goto I
	}
	if e&3 == 0 {
		p = e
		goto e
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bs != 0 {
		goto J
	}
	aG = e - e
K:
	bx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aG == bx {
		goto L
	}
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, by, 16842662)
	a = m.M
I:
	f = 0
	goto a
G:
	bp = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	av = bq
	goto H
L:
	if au == 1 {
		q = T
		r = v
		s = E
		h = D
		t = e
		goto b
	}
	aH = e
	goto t
f:
	aG = z - e
	goto K
e:
	ax = p + -5
	ay = p + -4
M:
	az = 4
	aA = ax + az
	V = ay + az
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	aC = -2139062144
	if (16843008-aB|aB)&aC == aC {
		ax = aA
		ay = V
		goto M
	}
	aD = aA
	W = V
N:
	aE = 1
	aF = aD + aE
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bw != 0 {
		aD = aF
		W = W + aE
		goto N
	}
	z = aF
	goto f
J:
	I = e + 1
	if I&3 == 0 {
		p = I
		goto e
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bt == 0 {
		z = I
		goto f
	}
	J = e + 2
	if J&3 == 0 {
		p = J
		goto e
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bu == 0 {
		z = J
		goto f
	}
	aw = 3
	K = e + aw
	if K&aw == 0 {
		p = K
		goto e
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bv == 0 {
		z = K
		goto f
	}
	U = e + 4
	if U&3 != 0 {
		z = U
		goto f
	}
	p = U
	goto e
v:
	Y = b + 36
	bD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bD == 0 {
		goto O
	}
	Fn519(m, Y)
	a = m.M
O:
	aT = 0
	bE = Fn524(m, r, Y, 8)
	a = m.M
	if bE < aT {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+100))) = -1
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b+92))) = aU
	bF = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bF
	Z = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(b+96))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+88))) = Z
	if Z < aU {
		goto h
	}
	aV = b + 128
	bG = Fn2585(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV))) = bG
	aW = Fn2585(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+132))) = aW
	bH = *(*int32)(unsafe.Add(a, uint32(aV)))
	if bH == 0 {
		goto P
	}
	if aW != 0 {
		goto Q
	}
P:
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = Fn1228(m, bI)
	a = m.M
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a0 {
		f = aT
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = 0
	if a1 != 0 {
		f = a2
		goto a
	}
	a3 = a2
R:
	Fn2323(m, b)
	a = m.M
	f = a3
	goto a
u:
	aI = 0
	base.MemoryFill(m, A, aI, int32(128))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bB = *(*int32)(unsafe.Add(a, uint32(aJ+64)))
	g = Fn4588(m, bB)
	a = m.M
	if g == aI {
		goto k
	}
	aK = 8
	*(*int32)(unsafe.Add(a, uint32(g+24))) = aK
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(g+aK))) = aL
	aM = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aM
	if aM == aL {
		goto S
	}
	Fn4583(m, g)
	a = m.M
	B = g
T:
	bC = *(*int32)(unsafe.Add(a, uint32(aJ+60)))
	c = Fn4588(m, bC)
	a = m.M
	if c != 0 {
		goto U
	}
	Fn2582(m, A)
	a = m.M
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		X = aQ
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		X = aQ
		goto i
	}
	Fn2323(m, B)
	a = m.M
	b = 0
	goto g
k:
	Fn2582(m, A)
	a = m.M
	b = 0
	goto g
S:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto l
	}
	Fn2323(m, g)
	a = m.M
l:
	aP = Fn4493(m)
	a = m.M
	if aP != 0 {
		B = aP
		goto T
	}
	goto k
i:
	b = X
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 32
	*(*int32)(unsafe.Add(a, uint32(c+12))) = A
	*(*int32)(unsafe.Add(a, uint32(c+8))) = B
	base.MemoryFill(m, c+20, int32(0), int32(80))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c+104))) = l
	*(*int32)(unsafe.Add(a, uint32(c+100))) = -1
	*(*int64)(unsafe.Add(a, uint32(c+112))) = l
	*(*int64)(unsafe.Add(a, uint32(c+120))) = l
	*(*int64)(unsafe.Add(a, uint32(c+128))) = l
	*(*int64)(unsafe.Add(a, uint32(c+136))) = l
	*(*int64)(unsafe.Add(a, uint32(c+144))) = l
	*(*int64)(unsafe.Add(a, uint32(c+152))) = l
	Fn4583(m, c)
	a = m.M
	X = c
	goto i
Q:
	if h == 0 {
		goto V
	}
	if h != 19619644 {
		goto W
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+124))) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b+152))) = s
	bK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aa = Fn6261(m, bK, b)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		f = aa
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		f = aa
		goto a
	}
	a3 = aa
	goto R
W:
	aX = Fn591(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+124))) = aX
	if aX == 0 {
		goto h
	}
	goto m
	goto m
}
func Fn6559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, k, I, aD, J, w, x, aE, aF, n, K, b, aG, aH, y, L int32
	var o, N, O, d, P, h, aI, aJ, Q, aK, aL, g, R, z, A, S int32
	var B, T, e, U, aM, p, aN, aO, aP, V, aQ, aR, W, aS, X, aT int32
	var Y, Z, aU, aa, aV, ab, f, ac, aW, q, aX, aY, aZ, ad, a0, a1 int32
	var ae, a2, af, a3, ag, ah, a4, ai, a5, aj, ak, al, am, an, ao, ap int32
	var aq, a6, r, C, a7, a8, s, a9, ar, l, as, at, au, t, av, aw int32
	var c int32
	var D, ba, bb, bc, i, ax, u, bd, be, bf, j, ay, v, E, F, G float64
	var az, H float64
	var aA, aB int64
	_ = aL
	aC = m.G0
	k = aC - 128
	m.G0 = k
	if l2 == 2 {
		goto l
	}
	I = 2
	aD = Fn4626(m, 16785358, l2, I, I)
	a = m.M
	if aD != 0 {
		goto l
	}
	c = 0
a:
	m.G0 = k + 128
	return c
l:
	J = 4
	w = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(x+J)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+84)))
	n = aF & 67108864
	if n != 0 {
		b = x
		goto m
	}
	K = Fn590(m, x)
	a = m.M
	if K != 0 {
		b = K
		goto m
	}
	c = 0
	goto a
m:
	aG = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+84)))
	y = aH & 67108864
	if y != 0 {
		d = w
		goto n
	}
	L = Fn590(m, w)
	a = m.M
	if L != 0 {
		d = L
		goto n
	}
	o = 0
	if n != 0 {
		c = o
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		c = o
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		c = o
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = o
	goto a
n:
	P = 8
	h = *(*int32)(unsafe.Add(a, uint32(b+P)))
	aI = *(*int32)(unsafe.Add(a, uint32(d+P)))
	if h == aI {
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aJ, 16811000)
	a = m.M
e:
	if n != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	t = 0
	if y != 0 {
		c = t
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		c = t
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		c = t
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = t
	goto a
q:
	if h < 17 {
		goto r
	}
	Q = Fn2579(m, h<<3)
	a = m.M
	if Q != 0 {
		g = Q
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = Fn1228(m, aK)
	a = m.M
	Fn2582(m, 0)
	a = m.M
	goto e
b:
	if g == k {
		goto e
	}
	Fn2582(m, g)
	a = m.M
	goto e
g:
	if n != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	if y != 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	a6 = 0
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	C = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[74])))
	if C == a6 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[74]))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[75]))) = a8 + -1
	l = C
p:
	Fn2386(m, l)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l+8))) = H
	as = l
t:
	c = as
	goto a
o:
	R = 16
	z = b + R
	A = d + R
	D = float64(0)
	S = 0
	B = g
	T = h
u:
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	U = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if U != 19603868 {
		goto v
	}
	ba = *(*float64)(unsafe.Add(a, uint32(e+8)))
	u = ba
j:
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ac != 19603868 {
		goto w
	}
	bd = *(*float64)(unsafe.Add(a, uint32(f+8)))
	v = bd
k:
	E = base.F64_sub(u, v)
	F = base.F64_abs(E)
	*(*float64)(unsafe.Add(a, uint32(B))) = F
	if base.F64_gt(F, D) != 0 {
		goto x
	}
	G = D
y:
	ak = 4
	al = S | base.F64_ne(E, E)
	am = T + -1
	if am != 0 {
		z = z + ak
		A = A + ak
		D = G
		S = al
		B = B + 8
		T = am
		goto u
	}
	az = Fn6560(m, h, g, G, al)
	a = m.M
	if g == k {
		H = az
		goto g
	}
	Fn2582(m, g)
	a = m.M
	H = az
	goto g
r:
	if 1 <= h {
		g = k
		goto o
	}
	H = float64(0)
	goto g
v:
	if U != 19610276 {
		goto z
	}
	aM = m.G0
	p = aM - 16
	m.G0 = p
	if e != 0 {
		goto A
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	i = float64(-1)
c:
	m.G0 = p + 16
	if base.F64_ne(i, float64(-1)) != 0 {
		u = i
		goto j
	}
	W = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(aS+88)))
	if X == W {
		Y = W
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aT
B:
	if Y != 0 {
		goto b
	}
C:
	u = float64(-1)
	goto j
z:
	ax = Fn1450(m, e)
	a = m.M
	if base.F64_ne(ax, float64(-1)) != 0 {
		u = ax
		goto j
	}
	Z = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(aU+88)))
	if aa == Z {
		ab = Z
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = aV
D:
	if ab != 0 {
		goto b
	}
	goto C
A:
	aN = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if aO&1 == 0 {
		aP = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, aP, 16928100)
		a = m.M
		i = float64(-1)
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(V)) {
		aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
		i = base.F64_convert_i32_s(aQ * (1 - V&3))
		goto c
	}
	bb = Fn1840(m, e, p+8)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if !(aA < 1025) {
		aR = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aR, 16799542)
		a = m.M
		i = float64(-1)
		goto c
	}
	bc = Fn9437(m, bb, base.I32_wrap_i64(aA))
	a = m.M
	i = bc
	goto c
w:
	if ac != 19610276 {
		goto E
	}
	aW = m.G0
	q = aW - 16
	m.G0 = q
	if f != 0 {
		goto F
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	j = float64(-1)
d:
	m.G0 = q + 16
	if base.F64_ne(j, float64(-1)) != 0 {
		v = j
		goto k
	}
	ae = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if af == ae {
		ag = ae
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = a3
G:
	if ag != 0 {
		goto b
	}
H:
	v = float64(-1)
	goto k
E:
	ay = Fn1450(m, f)
	a = m.M
	if base.F64_ne(ay, float64(-1)) != 0 {
		v = ay
		goto k
	}
	ah = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if ai == ah {
		aj = ah
		goto I
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = a5
I:
	if aj != 0 {
		goto b
	}
	goto H
F:
	aX = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+87))))
	if aY&1 == 0 {
		aZ = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, aZ, 16928100)
		a = m.M
		j = float64(-1)
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(15 < uint32(ad)) {
		a0 = *(*int32)(unsafe.Add(a, uint32(f+12)))
		j = base.F64_convert_i32_s(a0 * (1 - ad&3))
		goto d
	}
	be = Fn1840(m, f, q+8)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if !(aB < 1025) {
		a1 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, a1, 16799542)
		a = m.M
		j = float64(-1)
		goto d
	}
	bf = Fn9437(m, be, base.I32_wrap_i64(aB))
	a = m.M
	j = bf
	goto d
x:
	G = F
	goto y
s:
	s = Fn2589(m, 16)
	a = m.M
	if s == 0 {
		a9 = Fn4493(m)
		a = m.M
		as = a9
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 19603868
	ar = *(*int32)(unsafe.Add(a, _consts[76]))
	if 1073741823 < ar {
		l = s
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = ar + 1
	l = s
	goto p
}
func Fn6624(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bj, b, bk, aq, ar, bl, as, N, at, au, av, O, aw, ax, ay, bm int32
	var X, az, aA, P, z, Q, bn, R, Y, aB, aC, S, A, T, aD int32
	var c, g, aE, aF, q, aG, aH, bo, bp, bq, br, B, aI, r, s, t float64
	var j, aJ, aK, k, l, Z, aL, aM, aN, aO, C, aa, aP, D, ab, aQ float64
	var E, h, F, bs, bt, bu, G, bv, ac, e, u, v, w, n, aR, aS float64
	var o, p, ad, aT, aU, aV, aW, H, ae, aX, I, af, aY, U, bw, ag float64
	var aZ, d, V, a0, a1, a2, x, a3, a4, ah, a5, ai, y, a6, W, a7 float64
	var i, J, bx, by, bz, K, bA, aj, f, ak, al, a8, a9 float64
	var bB, bC, bD, bE, bF, bG, bH, bI, am, ba, bb, bc, bd, an, ao, be int64
	var bf, bg, L, bh, bi, ap int64
	_, _ = bm, bn
	bj = m.G0
	b = bj - 80
	m.G0 = b
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto t
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto u
	}
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = bk
	aE = base.F64_copysign(float64(1), c)
	if base.F64_eq(c, float64(0)) != 0 {
		goto v
	}
	if base.F64_eq(aE, float64(1)) != 0 {
		goto w
	}
	aq = 1
x:
	N = aq
c:
	q = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(q)<<1) {
		goto y
	}
	aG = base.F64_copysign(float64(1), q)
	if base.F64_eq(q, float64(0)) != 0 {
		goto z
	}
	if base.F64_eq(aG, float64(1)) != 0 {
		goto A
	}
	at = 1
B:
	O = at
d:
	aw = N*112 + 17553488 + O<<4
	bB = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bC
h:
	m.G0 = b + 80
	return
u:
	if base.F64_lt(c, float64(0)) == 0 {
		goto C
	}
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bE
	ax = b + 48
	ay = b + 32
	bo = *(*float64)(unsafe.Add(a, uint32(ay)))
	*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_neg(bo)
	bp = *(*float64)(unsafe.Add(a, uint32(ay)+8))
	*(*float64)(unsafe.Add(a, uint32(ax)+8)) = base.F64_neg(bp)
	bF = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bG
	Fn6624(m, b+64, b+16)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bI
	bq = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_neg(bq)
	br = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_neg(br)
	goto h
t:
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = bl
	if base.F64_eq(c, c) != 0 {
		goto D
	}
	N = 6
	goto c
v:
	if base.F64_eq(aE, float64(1)) != 0 {
		goto E
	}
	ar = 2
F:
	N = ar
	goto c
w:
	aq = 4
	goto x
E:
	ar = 3
	goto F
D:
	aF = float64(1)
	if base.F64_eq(base.F64_copysign(aF, c), aF) != 0 {
		goto G
	}
	as = 0
H:
	N = as
	goto c
G:
	as = 5
	goto H
y:
	if base.F64_eq(q, q) != 0 {
		goto I
	}
	O = 6
	goto d
z:
	if base.F64_eq(aG, float64(1)) != 0 {
		goto J
	}
	au = 2
K:
	O = au
	goto d
A:
	at = 4
	goto B
J:
	au = 3
	goto K
I:
	aH = float64(1)
	if base.F64_eq(base.F64_copysign(aH, q), aH) != 0 {
		goto L
	}
	av = 0
M:
	O = av
	goto d
L:
	av = 5
	goto M
C:
	if base.F64_gt(c, float64(6.703903964971298e+153)) != 0 {
		goto N
	}
	B = base.F64_abs(g)
	if base.F64_gt(B, float64(6.703903964971298e+153)) == 0 {
		goto O
	}
N:
	aI = float64(0.5)
	r = base.F64_abs(base.F64_mul(c, aI))
	s = base.F64_abs(base.F64_mul(g, aI))
	bm = base.B2i32(uint64(base.I64_reinterpret_f64(r)) < uint64(base.I64_reinterpret_f64(s)))
	if uint64(base.I64_reinterpret_f64(r)) < uint64(base.I64_reinterpret_f64(s)) {
		goto P
	}
	t = s
Q:
	am = base.I64_reinterpret_f64(t)
	ba = int64(uint64(am) >> 52)
	if ba == 2047 {
		aQ = t
		goto i
	}
	if uint64(base.I64_reinterpret_f64(r)) < uint64(base.I64_reinterpret_f64(s)) {
		goto R
	}
	j = r
S:
	if base.B2i32(am == 0) == 0 {
		goto T
	}
	E = j
e:
	ak = base.F64_div(base.F64_div(base.F64_mul(c, float64(0.25)), E), E)
	al = base.F64_copysign(float64(1.5707963267948966), g)
j:
	aD = 0
	a8 = ak
	a9 = al
U:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = a9
	*(*float64)(unsafe.Add(a, uint32(l0))) = a8
	*(*int32)(unsafe.Add(a, _consts[39])) = aD
	goto h
O:
	if base.F64_ne(c, float64(1)) != 0 {
		goto k
	}
	if base.F64_lt(B, float64(1.4916681462400413e-154)) == 0 {
		goto k
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto V
	}
	aD = 18
	a8 = math.Float64frombits(uint64(0x7ff0000000000000))
	a9 = g
	goto U
i:
	E = aQ
	goto e
P:
	t = r
	goto Q
R:
	j = s
	goto S
T:
	bb = base.I64_reinterpret_f64(j)
	bc = int64(uint64(bb) >> 52)
	if bc == 2047 {
		E = j
		goto e
	}
	if !(base.I32_wrap_i64(bc)-base.I32_wrap_i64(ba) < 65) {
		E = base.F64_add(r, s)
		goto e
	}
	if uint64(bb) < 6908521828386340864 {
		goto W
	}
	aJ = float64(1.90109156629516e-211)
	k = base.F64_mul(t, aJ)
	l = base.F64_mul(j, aJ)
	Z = float64(5.260135901548374e+210)
l:
	aL = base.F64_mul(l, l)
	aM = base.F64_mul(k, k)
	aN = float64(1.34217729e+08)
	aO = base.F64_mul(k, aN)
	C = base.F64_add(aO, base.F64_sub(k, aO))
	aa = base.F64_sub(k, C)
	aP = base.F64_mul(l, aN)
	D = base.F64_add(aP, base.F64_sub(l, aP))
	ab = base.F64_sub(l, D)
	aQ = base.F64_mul(Z, base.F64_sqrt(base.F64_add(aL, base.F64_add(aM, base.F64_add(base.F64_add(base.F64_mul(aa, aa), base.F64_add(base.F64_mul(base.F64_add(C, C), aa), base.F64_sub(base.F64_mul(C, C), aM))), base.F64_add(base.F64_mul(ab, ab), base.F64_add(base.F64_mul(base.F64_add(D, D), ab), base.F64_sub(base.F64_mul(D, D), aL))))))))
	goto i
W:
	if 2580562586483294207 < uint64(am) {
		k = t
		l = j
		Z = float64(1)
		goto l
	}
	aK = float64(5.260135901548374e+210)
	k = base.F64_mul(t, aK)
	l = base.F64_mul(j, aK)
	Z = float64(1.90109156629516e-211)
	goto l
k:
	ag = base.F64_sub(float64(1), c)
	aZ = base.F64_mul(g, g)
	d = base.F64_div(base.F64_mul(c, float64(4)), base.F64_add(base.F64_mul(ag, ag), aZ))
	if base.F64_eq(d, float64(0)) != 0 {
		a7 = d
		goto X
	}
	L = base.I64_reinterpret_f64(d)
	if 4601133429810003967 < L {
		goto Y
	}
	if uint64(L) < 13830554455654793216 {
		goto Z
	}
	if base.F64_eq(d, float64(-1)) != 0 {
		a6 = math.Float64frombits(uint64(0xfff0000000000000))
		goto m
	}
	W = base.F64_div(base.F64_sub(d, d), float64(0))
f:
	a7 = W
X:
	i = base.F64_mul(g, float64(-2))
	J = base.F64_sub(base.F64_mul(ag, base.F64_add(c, float64(1))), aZ)
	if base.F64_eq(J, J)&base.F64_eq(i, i) != 0 {
		goto aa
	}
	f = base.F64_add(i, J)
a:
	ak = base.F64_mul(a7, float64(0.25))
	al = base.F64_mul(f, float64(-0.5))
	goto j
V:
	h = float64(2)
	F = base.F64_neg(B)
	if base.F64_eq(F, F)&base.F64_eq(h, h) != 0 {
		goto ab
	}
	e = base.F64_add(h, F)
b:
	u = base.F64_abs(B)
	v = base.F64_abs(float64(2))
	bn = base.B2i32(uint64(base.I64_reinterpret_f64(u)) < uint64(base.I64_reinterpret_f64(v)))
	if uint64(base.I64_reinterpret_f64(u)) < uint64(base.I64_reinterpret_f64(v)) {
		goto ac
	}
	w = v
ad:
	ao = base.I64_reinterpret_f64(w)
	be = int64(uint64(ao) >> 52)
	if be == 2047 {
		aY = w
		goto n
	}
	if uint64(base.I64_reinterpret_f64(u)) < uint64(base.I64_reinterpret_f64(v)) {
		goto ae
	}
	n = u
af:
	if base.B2i32(ao == 0) == 0 {
		goto ag
	}
	U = n
g:
	bw = Fn9440(m, base.F64_div(base.F64_sqrt(B), base.F64_sqrt(U)))
	a = m.M
	ak = base.F64_neg(bw)
	al = base.F64_copysign(base.F64_mul(e, float64(0.5)), g)
	goto j
ab:
	bd = base.I64_reinterpret_f64(F)
	X = base.I32_wrap_i64(int64(uint64(bd) >> 32))
	az = base.I32_wrap_i64(bd)
	if X+-1072693248|az == 0 {
		bs = Fn9411(m, h)
		a = m.M
		e = bs
		goto b
	}
	aA = int32(uint32(X)>>30) & 2
	an = base.I64_reinterpret_f64(h)
	P = aA | base.I32_wrap_i64(int64(uint64(an)>>63))
	z = base.I32_wrap_i64(int64(uint64(an)>>32)) & 2147483647
	if z|base.I32_wrap_i64(an) != 0 {
		goto ah
	}
	switch P {
	default:
		ac = h
	case 2:
		goto ai
	case 3:
		goto aj
	}
o:
	e = ac
	goto b
ak:
	bv = *(*float64)(unsafe.Add(a, uint32(P<<3)+uint32(_consts[77])))
	ac = bv
	goto o
al:
	if z == 2146435072 {
		goto am
	}
	if uint32(z) <= uint32(Q+67108864) {
		goto an
	}
am:
	e = base.F64_copysign(float64(1.5707963267948966), h)
	goto b
aj:
	e = float64(-3.141592653589793)
	goto b
ai:
	e = float64(3.141592653589793)
	goto b
ah:
	Q = X & 2147483647
	if Q|az == 0 {
		e = base.F64_copysign(float64(1.5707963267948966), h)
		goto b
	}
	if Q != 2146435072 {
		goto al
	}
	if z != 2146435072 {
		goto ak
	}
	bt = *(*float64)(unsafe.Add(a, uint32(P<<3)+uint32(_consts[78])))
	e = bt
	goto b
an:
	if aA == 0 {
		goto ao
	}
	if uint32(z+67108864) < uint32(Q) {
		G = float64(0)
		goto ap
	}
ao:
	bu = Fn9411(m, base.F64_abs(base.F64_div(h, F)))
	a = m.M
	G = bu
ap:
	switch P {
	default:
		ac = G
		goto o
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
	}
	e = base.F64_add(base.F64_add(G, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
ar:
	e = base.F64_sub(float64(3.141592653589793), base.F64_add(G, float64(-1.2246467991473532e-16)))
	goto b
aq:
	e = base.F64_neg(G)
	goto b
n:
	U = aY
	goto g
ac:
	w = u
	goto ad
ae:
	n = v
	goto af
ag:
	bf = base.I64_reinterpret_f64(n)
	bg = int64(uint64(bf) >> 52)
	if bg == 2047 {
		U = n
		goto g
	}
	if !(base.I32_wrap_i64(bg)-base.I32_wrap_i64(be) < 65) {
		U = base.F64_add(u, v)
		goto g
	}
	if uint64(bf) < 6908521828386340864 {
		goto as
	}
	aR = float64(1.90109156629516e-211)
	o = base.F64_mul(w, aR)
	p = base.F64_mul(n, aR)
	ad = float64(5.260135901548374e+210)
p:
	aT = base.F64_mul(p, p)
	aU = base.F64_mul(o, o)
	aV = float64(1.34217729e+08)
	aW = base.F64_mul(o, aV)
	H = base.F64_add(aW, base.F64_sub(o, aW))
	ae = base.F64_sub(o, H)
	aX = base.F64_mul(p, aV)
	I = base.F64_add(aX, base.F64_sub(p, aX))
	af = base.F64_sub(p, I)
	aY = base.F64_mul(ad, base.F64_sqrt(base.F64_add(aT, base.F64_add(aU, base.F64_add(base.F64_add(base.F64_mul(ae, ae), base.F64_add(base.F64_mul(base.F64_add(H, H), ae), base.F64_sub(base.F64_mul(H, H), aU))), base.F64_add(base.F64_mul(af, af), base.F64_add(base.F64_mul(base.F64_add(I, I), af), base.F64_sub(base.F64_mul(I, I), aT))))))))
	goto n
as:
	if 2580562586483294207 < uint64(ao) {
		o = w
		p = n
		ad = float64(1)
		goto p
	}
	aS = float64(5.260135901548374e+210)
	o = base.F64_mul(w, aS)
	p = base.F64_mul(n, aS)
	ad = float64(1.90109156629516e-211)
	goto p
m:
	W = a6
	goto f
q:
	ah = base.F64_div(x, base.F64_add(x, float64(2)))
	a5 = base.F64_mul(x, base.F64_mul(x, float64(0.5)))
	ai = base.F64_mul(ah, ah)
	y = base.F64_mul(ai, ai)
	a6 = base.F64_add(base.F64_mul(a3, float64(0.6931471803691238)), base.F64_add(x, base.F64_sub(base.F64_add(base.F64_mul(ah, base.F64_add(a5, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(ai, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), a4), a5)))
	goto m
r:
	V = base.F64_add(d, float64(1))
	bh = base.I64_reinterpret_f64(V)
	R = base.I32_wrap_i64(int64(uint64(bh)>>32)) + 614242
	if 1129316351 < uint32(R) {
		a1 = float64(0)
		goto at
	}
	if 1074790399 < uint32(R) {
		goto au
	}
	a0 = base.F64_sub(d, base.F64_add(V, float64(-1)))
av:
	a1 = base.F64_div(a0, V)
at:
	a2 = base.F64_convert_i32_s(int32(uint32(R)>>20) + -1023)
	x = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(R&1048575+1072079006)<<32|bh&4294967295), float64(-1))
	a3 = a2
	a4 = base.F64_add(base.F64_mul(a2, float64(1.9082149292705877e-10)), a1)
	goto q
Y:
	if uint64(L) <= 9218868437227405311 {
		goto r
	}
	W = d
	goto f
Z:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(L)>>31)))) {
		W = d
		goto f
	}
	if 13822319959671308288 <= uint64(L) {
		goto r
	}
	x = d
	a3 = float64(0)
	a4 = float64(0)
	goto q
au:
	a0 = base.F64_add(base.F64_sub(d, V), float64(1))
	goto av
aa:
	bi = base.I64_reinterpret_f64(J)
	Y = base.I32_wrap_i64(int64(uint64(bi) >> 32))
	aB = base.I32_wrap_i64(bi)
	if Y+-1072693248|aB == 0 {
		bx = Fn9411(m, i)
		a = m.M
		f = bx
		goto a
	}
	aC = int32(uint32(Y)>>30) & 2
	ap = base.I64_reinterpret_f64(i)
	S = aC | base.I32_wrap_i64(int64(uint64(ap)>>63))
	A = base.I32_wrap_i64(int64(uint64(ap)>>32)) & 2147483647
	if A|base.I32_wrap_i64(ap) != 0 {
		goto aw
	}
	switch S {
	default:
		aj = i
	case 2:
		goto ax
	case 3:
		goto ay
	}
s:
	f = aj
	goto a
az:
	bA = *(*float64)(unsafe.Add(a, uint32(S<<3)+uint32(_consts[77])))
	aj = bA
	goto s
aA:
	if A == 2146435072 {
		goto aB
	}
	if uint32(A) <= uint32(T+67108864) {
		goto aC
	}
aB:
	f = base.F64_copysign(float64(1.5707963267948966), i)
	goto a
ay:
	f = float64(-3.141592653589793)
	goto a
ax:
	f = float64(3.141592653589793)
	goto a
aw:
	T = Y & 2147483647
	if T|aB == 0 {
		f = base.F64_copysign(float64(1.5707963267948966), i)
		goto a
	}
	if T != 2146435072 {
		goto aA
	}
	if A != 2146435072 {
		goto az
	}
	by = *(*float64)(unsafe.Add(a, uint32(S<<3)+uint32(_consts[78])))
	f = by
	goto a
aC:
	if aC == 0 {
		goto aD
	}
	if uint32(A+67108864) < uint32(T) {
		K = float64(0)
		goto aE
	}
aD:
	bz = Fn9411(m, base.F64_abs(base.F64_div(i, J)))
	a = m.M
	K = bz
aE:
	switch S {
	default:
		aj = K
		goto s
	case 1:
		goto aF
	case 2:
		goto aG
	case 3:
	}
	f = base.F64_add(base.F64_add(K, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
aG:
	f = base.F64_sub(float64(3.141592653589793), base.F64_add(K, float64(-1.2246467991473532e-16)))
	goto a
aF:
	f = base.F64_neg(K)
	goto a
}
func Fn6629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a2, d, e, ao, a3, o, ap, aq, a4, X, a5, ar, a6, as, a7, q int32
	var Y, a8, a9, r, Z, ba, at, au, av, A, aw, ax, ay, B, az, bb int32
	var bc, s, aA, bd, aB, be, t, aa, bf, bg, u, ab, bh, v, aC, bi int32
	var aD, bj, w, ac, bk, bl, x, ad, bm, bn, bo, aE, C, ae, bp, bq int32
	var D, br, aF, p, aG, E int32
	var bs, bt, af, aH, aI, ag, ah, bu, aJ, ai, aj, bv, aK, bw, bx int64
	var by, bz, bA, b, c, bB, F, G, bC, bD, bE, bF, f, bG, H, I float64
	var bH, bI, bJ, bK, g, aL, aM, aN, aO, aP, aQ, bL, bM, J, K, aR float64
	var L, bN, bO, bP, aS, aT, aU, bQ, bR, y, ak, bS, bT, bU, bV, bW float64
	var aV, bX, aW, h, bY, N, O, bZ, b0, b1, b2, j, b3, P, Q, b4 float64
	var b5, b6, b7, k, b8, b9, ca, aX, aY, aZ, cb, cc, z, al, cd, ce float64
	var cf, cg, ch, a0, ci, a1, i, cj, R, S, ck, cl, cm, cn, l, co float64
	var T, U, cp, cq, cr, cs, n, am, an, V, W float64
	_, _ = bd, bi
	a2 = m.G0
	d = a2 - 32
	m.G0 = d
	e = d + 16
	ao = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ao == 19579228 {
		goto r
	}
	a3 = Fn2866(m, ao, 19579228)
	a = m.M
	if a3 == 0 {
		goto s
	}
r:
	bs = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bt
i:
	b = *(*float64)(unsafe.Add(a, uint32(d)+24))
	c = *(*float64)(unsafe.Add(a, uint32(d)+16))
	X = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if ar == X {
		as = X
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = a6
t:
	if as != 0 {
		E = X
		goto j
	}
	af = base.I64_reinterpret_f64(b)
	aH = base.I64_reinterpret_f64(c)
	if 18437736874454810623 < uint64(aH<<1) {
		goto u
	}
	if uint64(af<<1) <= 18437736874454810623 {
		goto v
	}
u:
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto n
	}
	aI = af & 9223372036854775807
	if base.B2i32(4503599627370494 < uint64(aI+-1))&base.B2i32(9214364837600034815 < uint64(aI+-4503599627370496)) != 0 {
		goto n
	}
	a7 = m.G0
	q = a7 - 16
	m.G0 = q
	Y = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(Y) {
		goto w
	}
	if uint32(Y) < 1045430272 {
		f = b
		goto a
	}
	bB = Fn9418(m, b, float64(0), 0)
	a = m.M
	f = bB
a:
	m.G0 = q + 16
	a9 = m.G0
	r = a9 - 16
	m.G0 = r
	Z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(Z) {
		goto x
	}
	if uint32(Z) < 1044816030 {
		g = float64(1)
		goto b
	}
	bG = Fn9415(m, b, float64(0))
	a = m.M
	g = bG
b:
	m.G0 = r + 16
	if base.F64_gt(c, float64(0)) == 0 {
		goto y
	}
	aL = math.Float64frombits(uint64(0x7ff0000000000000))
	J = base.F64_copysign(aL, g)
	K = base.F64_copysign(aL, f)
o:
	if base.F64_ne(base.F64_abs(b), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		V = J
		W = K
		goto k
	}
	aR = math.Float64frombits(uint64(0xfff0000000000000))
	if base.F64_gt(c, aR)|base.F64_lt(c, aR) != 1 {
		V = J
		W = K
		goto k
	}
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = 18
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bc, 16838176)
	a = m.M
	E = bb
j:
	m.G0 = d + 32
	return E
s:
	o = Fn1056(m, l1)
	a = m.M
	if o == 0 {
		goto z
	}
	by = *(*float64)(unsafe.Add(a, uint32(o+16)))
	bz = *(*float64)(unsafe.Add(a, uint32(o+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto p
	}
	Fn2323(m, o)
	a = m.M
p:
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = by
	*(*float64)(unsafe.Add(a, uint32(e))) = bz
	goto i
z:
	a4 = Fn4469(m)
	a = m.M
	if a4 != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(e))) = -4616189618054758400
		goto i
	}
	bA = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(e))) = bA
	goto i
k:
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = W
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = V
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = aE
	*(*float64)(unsafe.Add(a, uint32(d))) = V
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = W
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	ae = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79])))
	if ae == aE {
		goto A
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79]))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80]))) = bq + -1
	p = ae
q:
	Fn2386(m, p)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(p+16))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(p+8))) = bx
	aG = p
B:
	E = aG
	goto j
v:
	if base.F64_gt(c, float64(708.3964185322641)) == 0 {
		goto C
	}
	L = base.F64_add(c, float64(-1))
	ag = base.I64_reinterpret_f64(L)
	s = base.I32_wrap_i64(int64(uint64(ag)>>52)) & 2047
	if 63 <= uint32(s+-969) {
		goto D
	}
	aA = s
E:
	bd = 0
	bP = *(*float64)(unsafe.Add(a, _consts[81]))
	aS = *(*float64)(unsafe.Add(a, _consts[82]))
	aT = base.F64_add(base.F64_mul(L, bP), aS)
	aU = base.F64_sub(aT, aS)
	bQ = *(*float64)(unsafe.Add(a, _consts[83]))
	bR = *(*float64)(unsafe.Add(a, _consts[84]))
	y = base.F64_add(base.F64_mul(aU, bQ), base.F64_add(base.F64_mul(aU, bR), L))
	ak = base.F64_mul(y, y)
	bS = *(*float64)(unsafe.Add(a, _consts[85]))
	bT = *(*float64)(unsafe.Add(a, _consts[86]))
	bU = *(*float64)(unsafe.Add(a, _consts[87]))
	bV = *(*float64)(unsafe.Add(a, _consts[88]))
	ah = base.I64_reinterpret_f64(aT)
	aB = base.I32_wrap_i64(ah) << 4 & 2032
	bW = *(*float64)(unsafe.Add(a, uint32(aB)+uint32(_consts[89])))
	aV = base.F64_add(base.F64_mul(base.F64_mul(ak, ak), base.F64_add(base.F64_mul(y, bS), bT)), base.F64_add(base.F64_mul(ak, base.F64_add(base.F64_mul(y, bU), bV)), base.F64_add(bW, y)))
	bu = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[90])))
	aJ = bu + ah<<45
	if aA != 0 {
		goto F
	}
	bX = Fn9429(m, aV, aJ, ah)
	a = m.M
	h = bX
c:
	be = m.G0
	t = be - 16
	m.G0 = t
	aa = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(aa) {
		goto G
	}
	if uint32(aa) < 1045430272 {
		j = b
		goto d
	}
	bY = Fn9418(m, b, float64(0), 0)
	a = m.M
	j = bY
d:
	m.G0 = t + 16
	bg = m.G0
	u = bg - 16
	m.G0 = u
	ab = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(ab) {
		goto H
	}
	if uint32(ab) < 1044816030 {
		k = float64(1)
		goto e
	}
	b3 = Fn9415(m, b, float64(0))
	a = m.M
	k = b3
e:
	m.G0 = u + 16
	am = base.F64_mul(base.F64_mul(h, k), float64(2.718281828459045))
	an = base.F64_mul(base.F64_mul(h, j), float64(2.718281828459045))
I:
	if base.F64_eq(base.F64_abs(am), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto J
	}
	if base.F64_ne(base.F64_abs(an), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		V = am
		W = an
		goto k
	}
J:
	bn = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = 68
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bo, 16838435)
	a = m.M
	E = bn
	goto j
n:
	if 18437736874454810623 < uint64(aH<<1) {
		goto K
	}
	aN = base.F64_copysign(float64(1), c)
	if base.F64_eq(c, float64(0)) != 0 {
		goto L
	}
	if base.F64_eq(aN, float64(1)) != 0 {
		goto M
	}
	at = 1
N:
	A = at
l:
	if 18437736874454810623 < uint64(af<<1) {
		goto O
	}
	aP = base.F64_copysign(float64(1), b)
	if base.F64_eq(b, float64(0)) != 0 {
		goto P
	}
	if base.F64_eq(aP, float64(1)) != 0 {
		goto Q
	}
	aw = 1
R:
	B = aw
m:
	az = A*112 + 17555056 + B<<4
	bL = *(*float64)(unsafe.Add(a, uint32(az)+8))
	bM = *(*float64)(unsafe.Add(a, uint32(az)))
	J = bM
	K = bL
	goto o
w:
	if !(uint32(Y) < 2146435072) {
		f = base.F64_sub(b, b)
		goto a
	}
	a8 = Fn9417(m, b, q)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(q)+8))
	G = *(*float64)(unsafe.Add(a, uint32(q)))
	switch a8 & 3 {
	default:
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	}
	bC = Fn9418(m, G, F, 1)
	a = m.M
	f = bC
	goto a
U:
	bF = Fn9415(m, G, F)
	a = m.M
	f = base.F64_neg(bF)
	goto a
T:
	bE = Fn9418(m, G, F, 1)
	a = m.M
	f = base.F64_neg(bE)
	goto a
S:
	bD = Fn9415(m, G, F)
	a = m.M
	f = bD
	goto a
x:
	if !(uint32(Z) < 2146435072) {
		g = base.F64_sub(b, b)
		goto b
	}
	ba = Fn9417(m, b, r)
	a = m.M
	H = *(*float64)(unsafe.Add(a, uint32(r)+8))
	I = *(*float64)(unsafe.Add(a, uint32(r)))
	switch ba & 3 {
	default:
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	}
	bH = Fn9415(m, I, H)
	a = m.M
	g = bH
	goto b
X:
	bK = Fn9418(m, I, H, 1)
	a = m.M
	g = bK
	goto b
W:
	bJ = Fn9415(m, I, H)
	a = m.M
	g = base.F64_neg(bJ)
	goto b
V:
	bI = Fn9418(m, I, H, 1)
	a = m.M
	g = base.F64_neg(bI)
	goto b
y:
	aM = float64(0)
	J = base.F64_copysign(aM, g)
	K = base.F64_copysign(aM, f)
	goto o
K:
	if base.F64_eq(c, c) != 0 {
		goto Y
	}
	A = 6
	goto l
L:
	if base.F64_eq(aN, float64(1)) != 0 {
		goto Z
	}
	au = 2
aa:
	A = au
	goto l
M:
	at = 4
	goto N
Z:
	au = 3
	goto aa
Y:
	aO = float64(1)
	if base.F64_eq(base.F64_copysign(aO, c), aO) != 0 {
		goto ab
	}
	av = 0
ac:
	A = av
	goto l
ab:
	av = 5
	goto ac
O:
	if base.F64_eq(b, b) != 0 {
		goto ad
	}
	B = 6
	goto m
P:
	if base.F64_eq(aP, float64(1)) != 0 {
		goto ae
	}
	ax = 2
af:
	B = ax
	goto m
Q:
	aw = 4
	goto R
ae:
	ax = 3
	goto af
ad:
	aQ = float64(1)
	if base.F64_eq(base.F64_copysign(aQ, b), aQ) != 0 {
		goto ag
	}
	ay = 0
ah:
	B = ay
	goto m
ag:
	ay = 5
	goto ah
C:
	ai = base.I64_reinterpret_f64(c)
	v = base.I32_wrap_i64(int64(uint64(ai)>>52)) & 2047
	if 63 <= uint32(v+-969) {
		goto ai
	}
	aC = v
aj:
	bi = 0
	ca = *(*float64)(unsafe.Add(a, _consts[81]))
	aX = *(*float64)(unsafe.Add(a, _consts[82]))
	aY = base.F64_add(base.F64_mul(c, ca), aX)
	aZ = base.F64_sub(aY, aX)
	cb = *(*float64)(unsafe.Add(a, _consts[83]))
	cc = *(*float64)(unsafe.Add(a, _consts[84]))
	z = base.F64_add(base.F64_mul(aZ, cb), base.F64_add(base.F64_mul(aZ, cc), c))
	al = base.F64_mul(z, z)
	cd = *(*float64)(unsafe.Add(a, _consts[85]))
	ce = *(*float64)(unsafe.Add(a, _consts[86]))
	cf = *(*float64)(unsafe.Add(a, _consts[87]))
	cg = *(*float64)(unsafe.Add(a, _consts[88]))
	aj = base.I64_reinterpret_f64(aY)
	aD = base.I32_wrap_i64(aj) << 4 & 2032
	ch = *(*float64)(unsafe.Add(a, uint32(aD)+uint32(_consts[89])))
	a0 = base.F64_add(base.F64_mul(base.F64_mul(al, al), base.F64_add(base.F64_mul(z, cd), ce)), base.F64_add(base.F64_mul(al, base.F64_add(base.F64_mul(z, cf), cg)), base.F64_add(ch, z)))
	bv = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[90])))
	aK = bv + aj<<45
	if aC != 0 {
		goto ak
	}
	ci = Fn9429(m, a0, aK, aj)
	a = m.M
	i = ci
f:
	bj = m.G0
	w = bj - 16
	m.G0 = w
	ac = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(ac) {
		goto al
	}
	if uint32(ac) < 1045430272 {
		l = b
		goto g
	}
	cj = Fn9418(m, b, float64(0), 0)
	a = m.M
	l = cj
g:
	m.G0 = w + 16
	bl = m.G0
	x = bl - 16
	m.G0 = x
	ad = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(ad) {
		goto am
	}
	if uint32(ad) < 1044816030 {
		n = float64(1)
		goto h
	}
	co = Fn9415(m, b, float64(0))
	a = m.M
	n = co
h:
	m.G0 = x + 16
	am = base.F64_mul(i, n)
	an = base.F64_mul(i, l)
	goto I
D:
	if !(969 <= uint32(s)) {
		h = float64(1)
		goto c
	}
	if uint32(s) < 1033 {
		aA = 0
		goto E
	}
	if ag == -4503599627370496 {
		h = float64(0)
		goto c
	}
	if s == 2047 {
		h = base.F64_add(L, float64(1))
		goto c
	}
	if !(-1 < ag) {
		bN = Fn9426(m, 0)
		a = m.M
		h = bN
		goto c
	}
	bO = Fn9427(m, 0)
	a = m.M
	h = bO
	goto c
F:
	aW = base.F64_reinterpret_i64(aJ)
	h = base.F64_add(base.F64_mul(aW, aV), aW)
	goto c
G:
	if !(uint32(aa) < 2146435072) {
		j = base.F64_sub(b, b)
		goto d
	}
	bf = Fn9417(m, b, t)
	a = m.M
	N = *(*float64)(unsafe.Add(a, uint32(t)+8))
	O = *(*float64)(unsafe.Add(a, uint32(t)))
	switch bf & 3 {
	default:
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto ap
	}
	bZ = Fn9418(m, O, N, 1)
	a = m.M
	j = bZ
	goto d
ap:
	b2 = Fn9415(m, O, N)
	a = m.M
	j = base.F64_neg(b2)
	goto d
ao:
	b1 = Fn9418(m, O, N, 1)
	a = m.M
	j = base.F64_neg(b1)
	goto d
an:
	b0 = Fn9415(m, O, N)
	a = m.M
	j = b0
	goto d
H:
	if !(uint32(ab) < 2146435072) {
		k = base.F64_sub(b, b)
		goto e
	}
	bh = Fn9417(m, b, u)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(u)+8))
	Q = *(*float64)(unsafe.Add(a, uint32(u)))
	switch bh & 3 {
	default:
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	}
	b4 = Fn9415(m, Q, P)
	a = m.M
	k = b4
	goto e
as:
	b7 = Fn9418(m, Q, P, 1)
	a = m.M
	k = b7
	goto e
ar:
	b6 = Fn9415(m, Q, P)
	a = m.M
	k = base.F64_neg(b6)
	goto e
aq:
	b5 = Fn9418(m, Q, P, 1)
	a = m.M
	k = base.F64_neg(b5)
	goto e
ai:
	if !(969 <= uint32(v)) {
		i = float64(1)
		goto f
	}
	if uint32(v) < 1033 {
		aC = 0
		goto aj
	}
	if ai == -4503599627370496 {
		i = float64(0)
		goto f
	}
	if v == 2047 {
		i = base.F64_add(c, float64(1))
		goto f
	}
	if !(-1 < ai) {
		b8 = Fn9426(m, 0)
		a = m.M
		i = b8
		goto f
	}
	b9 = Fn9427(m, 0)
	a = m.M
	i = b9
	goto f
ak:
	a1 = base.F64_reinterpret_i64(aK)
	i = base.F64_add(base.F64_mul(a1, a0), a1)
	goto f
al:
	if !(uint32(ac) < 2146435072) {
		l = base.F64_sub(b, b)
		goto g
	}
	bk = Fn9417(m, b, w)
	a = m.M
	R = *(*float64)(unsafe.Add(a, uint32(w)+8))
	S = *(*float64)(unsafe.Add(a, uint32(w)))
	switch bk & 3 {
	default:
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	}
	ck = Fn9418(m, S, R, 1)
	a = m.M
	l = ck
	goto g
av:
	cn = Fn9415(m, S, R)
	a = m.M
	l = base.F64_neg(cn)
	goto g
au:
	cm = Fn9418(m, S, R, 1)
	a = m.M
	l = base.F64_neg(cm)
	goto g
at:
	cl = Fn9415(m, S, R)
	a = m.M
	l = cl
	goto g
am:
	if !(uint32(ad) < 2146435072) {
		n = base.F64_sub(b, b)
		goto h
	}
	bm = Fn9417(m, b, x)
	a = m.M
	T = *(*float64)(unsafe.Add(a, uint32(x)+8))
	U = *(*float64)(unsafe.Add(a, uint32(x)))
	switch bm & 3 {
	default:
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	}
	cp = Fn9415(m, U, T)
	a = m.M
	n = cp
	goto h
ay:
	cs = Fn9418(m, U, T, 1)
	a = m.M
	n = cs
	goto h
ax:
	cr = Fn9415(m, U, T)
	a = m.M
	n = base.F64_neg(cr)
	goto h
aw:
	cq = Fn9418(m, U, T, 1)
	a = m.M
	n = base.F64_neg(cq)
	goto h
A:
	D = Fn2589(m, 24)
	a = m.M
	if D == 0 {
		br = Fn4493(m)
		a = m.M
		aG = br
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 19579228
	aF = *(*int32)(unsafe.Add(a, _consts[91]))
	if 1073741823 < aF {
		p = D
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = aF + 1
	p = D
	goto q
}
func Fn6656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, aQ, b, aR, ad, ae, k, af, ag, E, ah, aS, aT, ai, aU, aj int32
	var F, e, ak, al, aV, aW, aX, G, aY, am, H, aZ, c, I, a0, a1 int32
	var an, J, ao, ap, aq, ar, K, as, v, g, L, N, l, O, at, a2 int32
	var h, au, n, a3, av, aw, P, ax, w, x, Q, ay, az, aA, aB, aC int32
	var o, p, aD, y, aE, aF, z, q, R, S, r, T, aG, a4, d, U int32
	var aH, a5, aI, V, aJ, aK, W, a6, aL, aM, X, Y, i, j, Z, A int32
	var B, a7, a8, a9, ba, aN, s, t, aO, C, aP, D, bb, aa, bc, bd int32
	var ab, be, f, bf int32
	var u int64
	_ = aW
	ac = 0
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	if l3 == ac {
		ad = ac
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ad = aR
k:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	if l1 == ae {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		E = l1
		goto l
	}
b:
	k = 0
	af = 1
	ag = Fn4625(m, l1, l2, k, l3, 19869844, af, af, k, k, b+56)
	a = m.M
	if ag == k {
		f = k
		goto a
	}
	E = ag
l:
	ah = 0
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	aT = Fn524(m, aS, b+8, ah)
	a = m.M
	if aT != 0 {
		f = ah
		goto a
	}
	if ad+l2 == 1 {
		F = 0
		goto m
	}
	ai = 0
	aU = *(*int32)(unsafe.Add(a, uint32(E+4)))
	aj = Fn2345(m, aU)
	a = m.M
	if aj < ai {
		f = ai
		goto a
	}
	F = aj
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e < 46 {
		goto n
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if al == 19619052 {
		goto c
	}
	aV = Fn2866(m, al, 19619052)
	a = m.M
	if aV != 0 {
		goto c
	}
	aW = Fn4492(m)
	a = m.M
	G = 0
o:
	if G == 0 {
		f = ak
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn4467(m, aY, 16911827)
	a = m.M
	f = ak
a:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bf == 0 {
		goto p
	}
	Fn519(m, b+8)
	a = m.M
p:
	m.G0 = b + 64
	return f
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = 2
	aZ = base.I32_div_s(e+H, int32(3))
	c = Fn774(m, aZ<<(uint(H)%32)|H, 0)
	a = m.M
	if c != 0 {
		goto q
	}
	f = 0
	goto a
c:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = aX
	goto o
q:
	I = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if I == 0 {
		an = c
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if a0 == 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I+20)))
	J = a1
s:
	ao = e + 32
	if e != 0 {
		goto t
	}
	ap = 96
u:
	if F != 0 {
		goto v
	}
	aq = ao
w:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aq)
	ar = 1
	K = J + ar
	if e < ar {
		D = K
		goto e
	}
	if F == 0 {
		goto x
	}
	as = 0
	v = am
	g = K
	L = as
	N = 1
	l = as
	O = e
f:
	at = L << 8
	if N&1 == 0 {
		h = at
		goto y
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	h = at | a2
y:
	au = l + 8
	if -2 <= l {
		goto z
	}
	o = g
	p = au
g:
	aD = v + 1
	y = O + -1
	aE = base.B2i32(0 < y)
	if 0 < y {
		v = aD
		g = o
		L = h
		N = aE
		l = p
		O = y
		goto f
	}
	if p != 0 {
		v = aD
		g = o
		L = h
		N = aE
		l = p
		O = y
		goto f
	}
	D = o
e:
	bb = 10
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bb)
	aa = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if aa == 0 {
		ab = c
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if bc == 0 {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	ab = bd
h:
	be = Fn776(m, c, D+1-ab)
	a = m.M
	f = be
	goto a
d:
	J = an
	goto s
r:
	an = I + 16
	goto d
t:
	ap = ao
	goto u
v:
	aq = ap
	goto w
x:
	aF = 0
	z = am
	q = K
	R = 1
	S = aF
	r = aF
	T = e
i:
	aG = S << 8
	if R&1 == 0 {
		d = aG
		goto B
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	d = aG | a4
B:
	U = r + 8
	if -2 <= r {
		goto C
	}
	s = q
	t = U
j:
	aO = z + 1
	C = T + -1
	aP = base.B2i32(0 < C)
	if 0 < C {
		z = aO
		q = s
		R = aP
		S = d
		r = t
		T = C
		goto i
	}
	if t != 0 {
		z = aO
		q = s
		R = aP
		S = d
		r = t
		T = C
		goto i
	}
	D = s
	goto e
z:
	n = l + 2
	a3 = base.I32_div_u_s(n, int32(6))
	if a3&1 != 0 {
		P = g
		ax = au
		goto D
	}
	av = int32(uint32(h)>>(uint(n)%32)) & 63
	if av != 0 {
		goto E
	}
	aw = 96
F:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aw)
	P = g + 1
	ax = n
D:
	if uint32(n) < 6 {
		o = P
		p = n
		goto g
	}
	w = P
	x = ax
G:
	Q = x + -12
	ay = int32(uint32(h)>>(uint(Q)%32)) & 63
	if ay != 0 {
		goto H
	}
	az = 96
I:
	*(*uint8)(unsafe.Add(a, uint32(w+1))) = uint8(az)
	aA = int32(uint32(h)>>(uint(x+-6)%32)) & 63
	if aA != 0 {
		goto J
	}
	aB = 96
K:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aB)
	aC = w + 2
	if 17 < x {
		w = aC
		x = Q
		goto G
	}
	o = aC
	p = Q
	goto g
E:
	aw = av + 32
	goto F
H:
	az = ay + 32
	goto I
J:
	aB = aA + 32
	goto K
C:
	aH = r + 2
	a5 = base.I32_div_u_s(aH, int32(6))
	aI = (a5 + 1) & 3
	if aI != 0 {
		goto L
	}
	X = q
	Y = U
M:
	if uint32(aH) < 18 {
		s = X
		t = Y
		goto j
	}
	i = X
	j = Y
N:
	Z = j + -24
	A = 63
	B = 32
	a7 = int32(uint32(d)>>(uint(Z)%32))&A + B
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(a7)
	a8 = int32(uint32(d)>>(uint(j+-18)%32))&A + B
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(a8)
	a9 = int32(uint32(d)>>(uint(j+-12)%32))&A + B
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(a9)
	ba = int32(uint32(d)>>(uint(j+-6)%32))&A + B
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ba)
	aN = i + 4
	if 29 < j {
		i = aN
		j = Z
		goto N
	}
	s = aN
	t = Z
	goto j
L:
	V = q
	aJ = aI
	aK = U
O:
	W = aK + -6
	a6 = int32(uint32(d)>>(uint(W)%32))&63 + 32
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(a6)
	aL = V + 1
	aM = aJ + -1
	if aM != 0 {
		V = aL
		aJ = aM
		aK = W
		goto O
	}
	X = aL
	Y = W
	goto M
A:
	ab = aa + 16
	goto h
}
func Fn6847(m *base.Module, l0 int32) {
	a := m.M
	var aF, j, aG, aH, D, aI, E, aJ, F, G, H, I, J, aK, K, k int32
	var aL, b, p, aM, aN, aO, c, L, aP, aQ, y, q, aR, N, r, O int32
	var P, aS, aT, aU, Q, e, R, S, T, aV, aW, l, U, V, W, aX int32
	var z, X, d, n, Y, Z, f, aa, ab, ac, ad, aY, ae, af, g, aZ int32
	var ag, ah, a0, a1, a2, A, s, a3, ai, t, aj, ak, a4, a5, a6, al int32
	var am, an, ao, a7, ap, a8, aq, a9, ba, ar, B, bb, h, as, bc, bd int32
	var i, be, u, at, bf, bg, bh, bi, v, C, au, av, o, aw, ax, ay int32
	var bj, az, w, aA, aB, bk, bl, aC, x, aD, aE int32
	_, _ = aY, bi
	aF = m.G0
	j = aF - 16
	m.G0 = j
	aG = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+36)))
	if aH == 0 {
		goto a
	}
	D = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if E == D {
		F = D
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = aJ
t:
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if G == 0 {
		goto j
	}
	H = l0 + 40
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto j
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	aK = Fn6824(m, l0, G, I)
	a = m.M
	if aK < J {
		goto a
	}
j:
	K = 17021373
	k = 0
	aL = m.G0
	b = aL - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	p = Fn5126(m, K, k)
	a = m.M
	if p < k {
		c = k
		goto f
	}
	if p != 0 {
		goto u
	}
	c = 19619644
f:
	m.G0 = b + 16
	L = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto v
	}
	if L == 0 {
		goto k
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[92]))
	if aQ == aP {
		goto k
	}
	y = 0
	q = 19876064
w:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	N = aR + y
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	if P != 0 {
		goto g
	}
	Fn2323(m, r)
	a = m.M
g:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(q+-28)))
	m.T0[aT].(func(*base.Module, int32, int32))(m, aS, 0)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if aU != 0 {
		y = y + 4
		q = q + 32
		goto w
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q+132))) = 2865
a:
	m.G0 = j + 16
	return
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if p == 1 {
		aN = Fn5127(m, b+8, b+4)
		a = m.M
		c = aN
		goto f
	}
	aO = Fn5128(m, b+8, b+4, 0, p)
	a = m.M
	c = aO
	goto f
v:
	e = *(*int32)(unsafe.Add(a, uint32(L+36)))
	if e != 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
y:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	l = Fn900(m, aW, e, c, aV)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
l:
	if l != 0 {
		goto b
	}
	W = 794
	aX = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	X = Fn4461(m, z)
	a = m.M
	d = Fn1927(m)
	a = m.M
	if d == aX {
		goto c
	}
	n = Fn988(m, 16937951, 16856057, W)
	a = m.M
	if n != 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	Fn4487(m, X)
	a = m.M
A:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+520)))
	switch aZ {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	if l != 0 {
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if a0 == 0 {
		goto n
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[92]))
	if a2 == a1 {
		goto n
	}
	A = 0
	s = 19876064
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ai = a3 + A
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto h
	}
	Fn2323(m, t)
	a = m.M
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s+-28)))
	m.T0[a5].(func(*base.Module, int32, int32))(m, a4, 0)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a6 != 0 {
		A = A + 4
		s = s + 32
		goto G
	}
n:
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if al == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(al+132))) = 2865
H:
	goto a
z:
	f = Fn1511(m, z, n, d, 0)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto o
	}
	Fn2323(m, d)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto p
	}
	Fn2323(m, n)
	a = m.M
p:
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+20))) = W
	Fn4451(m, z, X)
	a = m.M
	aY = Fn5731(m, f)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	Fn2323(m, f)
	a = m.M
q:
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(g+520))) = 2
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(g+304))) = 36
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(g+520))) = 2
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(g+304))) = 44
	goto b
F:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto r
	}
	Fn2323(m, l)
	a = m.M
r:
	ao = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(a7+88)))
	if ap == ao {
		aq = ao
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = a8
I:
	if aq == 0 {
		goto a
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = ba + 88
	B = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a9
	*(*int32)(unsafe.Add(a, uint32(j))) = 16856057
	bb = m.G0
	h = bb - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	as = h + 12
	Fn3245(m, as)
	a = m.M
	bc = Fn3325(m, as, 16887849, j)
	a = m.M
	if -1 < bc {
		goto J
	}
	Fn3249(m, h+12)
	a = m.M
	i = 0
K:
	m.G0 = h + 48
	if i == 0 {
		goto L
	}
	be = m.G0
	u = be - 16
	m.G0 = u
	at = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if bf&64 != 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(at+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	bi = Fn4454(m, bh, 17026190, u)
	a = m.M
	o = -1
d:
	m.G0 = u + 16
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto s
	}
	Fn2323(m, i)
	a = m.M
s:
	if -1 < o {
		goto e
	}
L:
	ay = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	az = bj + 88
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	if w == ay {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto e
	}
	Fn2323(m, w)
	a = m.M
e:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bl + 88
	x = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = B
	if x == bk {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto i
	}
	Fn2323(m, x)
	a = m.M
i:
	goto a
J:
	bd = Fn3264(m, h+12)
	a = m.M
	i = bd
	goto K
M:
	v = Fn1242(m, B, i)
	a = m.M
	if v == 0 {
		o = -1
		goto d
	}
	C = 0
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		o = C
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		o = C
		goto d
	}
	Fn2323(m, v)
	a = m.M
	o = C
	goto d
}
func Fn6849(m *base.Module, l0 int32) {
	a := m.M
	var aF, j, aG, aH, D, aI, E, aJ, F, G, H, I, J, aK, K, k int32
	var aL, b, p, aM, aN, aO, c, L, aP, aQ, y, q, aR, N, r, O int32
	var P, aS, aT, aU, Q, e, R, S, T, aV, aW, l, U, V, W, aX int32
	var z, X, d, n, Y, Z, f, aa, ab, ac, ad, aY, ae, af, g, aZ int32
	var ag, ah, a0, a1, a2, A, s, a3, ai, t, aj, ak, a4, a5, a6, al int32
	var am, an, ao, a7, ap, a8, aq, a9, ba, ar, B, bb, h, as, bc, bd int32
	var i, be, u, at, bf, bg, bh, bi, v, C, au, av, o, aw, ax, ay int32
	var bj, az, w, aA, aB, bk, bl, aC, x, aD, aE int32
	_, _ = aY, bi
	aF = m.G0
	j = aF - 16
	m.G0 = j
	aG = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+40)))
	if aH == 0 {
		goto a
	}
	D = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if E == D {
		F = D
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = aJ
t:
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if G == 0 {
		goto j
	}
	H = l0 + 40
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto j
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	aK = Fn6824(m, l0, G, I)
	a = m.M
	if aK < J {
		goto a
	}
j:
	K = 17021373
	k = 0
	aL = m.G0
	b = aL - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	p = Fn5126(m, K, k)
	a = m.M
	if p < k {
		c = k
		goto f
	}
	if p != 0 {
		goto u
	}
	c = 19619644
f:
	m.G0 = b + 16
	L = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto v
	}
	if L == 0 {
		goto k
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[92]))
	if aQ == aP {
		goto k
	}
	y = 0
	q = 19876064
w:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	N = aR + y
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	if P != 0 {
		goto g
	}
	Fn2323(m, r)
	a = m.M
g:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(q+-28)))
	m.T0[aT].(func(*base.Module, int32, int32))(m, aS, 0)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if aU != 0 {
		y = y + 4
		q = q + 32
		goto w
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q+132))) = 2865
a:
	m.G0 = j + 16
	return
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if p == 1 {
		aN = Fn5127(m, b+8, b+4)
		a = m.M
		c = aN
		goto f
	}
	aO = Fn5128(m, b+8, b+4, 0, p)
	a = m.M
	c = aO
	goto f
v:
	e = *(*int32)(unsafe.Add(a, uint32(L+40)))
	if e != 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
y:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	l = Fn900(m, aW, e, c, aV)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
l:
	if l != 0 {
		goto b
	}
	W = 798
	aX = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	X = Fn4461(m, z)
	a = m.M
	d = Fn1927(m)
	a = m.M
	if d == aX {
		goto c
	}
	n = Fn988(m, 16937951, 16856075, W)
	a = m.M
	if n != 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	Fn4487(m, X)
	a = m.M
A:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+520)))
	switch aZ {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	if l != 0 {
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if a0 == 0 {
		goto n
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[92]))
	if a2 == a1 {
		goto n
	}
	A = 0
	s = 19876064
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ai = a3 + A
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto h
	}
	Fn2323(m, t)
	a = m.M
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s+-28)))
	m.T0[a5].(func(*base.Module, int32, int32))(m, a4, 0)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a6 != 0 {
		A = A + 4
		s = s + 32
		goto G
	}
n:
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if al == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(al+132))) = 2865
H:
	goto a
z:
	f = Fn1511(m, z, n, d, 0)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto o
	}
	Fn2323(m, d)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto p
	}
	Fn2323(m, n)
	a = m.M
p:
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+20))) = W
	Fn4451(m, z, X)
	a = m.M
	aY = Fn5731(m, f)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	Fn2323(m, f)
	a = m.M
q:
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(g+520))) = 2
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(g+304))) = 36
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(g+520))) = 2
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(g+304))) = 44
	goto b
F:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto r
	}
	Fn2323(m, l)
	a = m.M
r:
	ao = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(a7+88)))
	if ap == ao {
		aq = ao
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = a8
I:
	if aq == 0 {
		goto a
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = ba + 88
	B = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a9
	*(*int32)(unsafe.Add(a, uint32(j))) = 16856075
	bb = m.G0
	h = bb - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	as = h + 12
	Fn3245(m, as)
	a = m.M
	bc = Fn3325(m, as, 16887849, j)
	a = m.M
	if -1 < bc {
		goto J
	}
	Fn3249(m, h+12)
	a = m.M
	i = 0
K:
	m.G0 = h + 48
	if i == 0 {
		goto L
	}
	be = m.G0
	u = be - 16
	m.G0 = u
	at = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if bf&64 != 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(at+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	bi = Fn4454(m, bh, 17026190, u)
	a = m.M
	o = -1
d:
	m.G0 = u + 16
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto s
	}
	Fn2323(m, i)
	a = m.M
s:
	if -1 < o {
		goto e
	}
L:
	ay = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	az = bj + 88
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	if w == ay {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto e
	}
	Fn2323(m, w)
	a = m.M
e:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bl + 88
	x = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = B
	if x == bk {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto i
	}
	Fn2323(m, x)
	a = m.M
i:
	goto a
J:
	bd = Fn3264(m, h+12)
	a = m.M
	i = bd
	goto K
M:
	v = Fn1242(m, B, i)
	a = m.M
	if v == 0 {
		o = -1
		goto d
	}
	C = 0
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		o = C
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		o = C
		goto d
	}
	Fn2323(m, v)
	a = m.M
	o = C
	goto d
}
func Fn6861(m *base.Module, l0 int32) {
	a := m.M
	var aF, j, aG, aH, D, aI, E, aJ, F, G, H, I, J, aK, K, k int32
	var aL, b, p, aM, aN, aO, c, L, aP, aQ, y, q, aR, N, r, O int32
	var P, aS, aT, aU, Q, e, R, S, T, aV, aW, l, U, V, W, aX int32
	var z, X, d, n, Y, Z, f, aa, ab, ac, ad, aY, ae, af, g, aZ int32
	var ag, ah, a0, a1, a2, A, s, a3, ai, t, aj, ak, a4, a5, a6, al int32
	var am, an, ao, a7, ap, a8, aq, a9, ba, ar, B, bb, h, as, bc, bd int32
	var i, be, u, at, bf, bg, bh, bi, v, C, au, av, o, aw, ax, ay int32
	var bj, az, w, aA, aB, bk, bl, aC, x, aD, aE int32
	_, _ = aY, bi
	aF = m.G0
	j = aF - 16
	m.G0 = j
	aG = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+64)))
	if aH == 0 {
		goto a
	}
	D = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if E == D {
		F = D
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = aJ
t:
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if G == 0 {
		goto j
	}
	H = l0 + 40
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto j
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	aK = Fn6824(m, l0, G, I)
	a = m.M
	if aK < J {
		goto a
	}
j:
	K = 17021373
	k = 0
	aL = m.G0
	b = aL - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	p = Fn5126(m, K, k)
	a = m.M
	if p < k {
		c = k
		goto f
	}
	if p != 0 {
		goto u
	}
	c = 19619644
f:
	m.G0 = b + 16
	L = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto v
	}
	if L == 0 {
		goto k
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[92]))
	if aQ == aP {
		goto k
	}
	y = 0
	q = 19876064
w:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	N = aR + y
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	if P != 0 {
		goto g
	}
	Fn2323(m, r)
	a = m.M
g:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(q+-28)))
	m.T0[aT].(func(*base.Module, int32, int32))(m, aS, 0)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if aU != 0 {
		y = y + 4
		q = q + 32
		goto w
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q+132))) = 2865
a:
	m.G0 = j + 16
	return
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if p == 1 {
		aN = Fn5127(m, b+8, b+4)
		a = m.M
		c = aN
		goto f
	}
	aO = Fn5128(m, b+8, b+4, 0, p)
	a = m.M
	c = aO
	goto f
v:
	e = *(*int32)(unsafe.Add(a, uint32(L+64)))
	if e != 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
y:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	l = Fn900(m, aW, e, c, aV)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
l:
	if l != 0 {
		goto b
	}
	W = 837
	aX = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	X = Fn4461(m, z)
	a = m.M
	d = Fn1927(m)
	a = m.M
	if d == aX {
		goto c
	}
	n = Fn988(m, 16937951, 16869746, W)
	a = m.M
	if n != 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	Fn4487(m, X)
	a = m.M
A:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+520)))
	switch aZ {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	if l != 0 {
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if a0 == 0 {
		goto n
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[92]))
	if a2 == a1 {
		goto n
	}
	A = 0
	s = 19876064
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ai = a3 + A
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto h
	}
	Fn2323(m, t)
	a = m.M
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(s+-28)))
	m.T0[a5].(func(*base.Module, int32, int32))(m, a4, 0)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a6 != 0 {
		A = A + 4
		s = s + 32
		goto G
	}
n:
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if al == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(al+132))) = 2865
H:
	goto a
z:
	f = Fn1511(m, z, n, d, 0)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto o
	}
	Fn2323(m, d)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto p
	}
	Fn2323(m, n)
	a = m.M
p:
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+20))) = W
	Fn4451(m, z, X)
	a = m.M
	aY = Fn5731(m, f)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	Fn2323(m, f)
	a = m.M
q:
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(g+520))) = 2
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(g+304))) = 36
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(g+520))) = 2
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(g+304))) = 44
	goto b
F:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto r
	}
	Fn2323(m, l)
	a = m.M
r:
	ao = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(a7+88)))
	if ap == ao {
		aq = ao
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = a8
I:
	if aq == 0 {
		goto a
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = ba + 88
	B = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a9
	*(*int32)(unsafe.Add(a, uint32(j))) = 16869746
	bb = m.G0
	h = bb - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	as = h + 12
	Fn3245(m, as)
	a = m.M
	bc = Fn3325(m, as, 16887849, j)
	a = m.M
	if -1 < bc {
		goto J
	}
	Fn3249(m, h+12)
	a = m.M
	i = 0
K:
	m.G0 = h + 48
	if i == 0 {
		goto L
	}
	be = m.G0
	u = be - 16
	m.G0 = u
	at = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if bf&64 != 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(at+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bg
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	bi = Fn4454(m, bh, 17026190, u)
	a = m.M
	o = -1
d:
	m.G0 = u + 16
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto s
	}
	Fn2323(m, i)
	a = m.M
s:
	if -1 < o {
		goto e
	}
L:
	ay = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	az = bj + 88
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	if w == ay {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto e
	}
	Fn2323(m, w)
	a = m.M
e:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bl + 88
	x = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = B
	if x == bk {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto i
	}
	Fn2323(m, x)
	a = m.M
i:
	goto a
J:
	bd = Fn3264(m, h+12)
	a = m.M
	i = bd
	goto K
M:
	v = Fn1242(m, B, i)
	a = m.M
	if v == 0 {
		o = -1
		goto d
	}
	C = 0
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		o = C
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		o = C
		goto d
	}
	Fn2323(m, v)
	a = m.M
	o = C
	goto d
}
func Fn6887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aQ, b, i, J, K, L, aR, aS, aT, aU, N, aV, r, aW, O, P int32
	var aX, aY, aZ, a0, a1, j, a2, a3, a4, Q, a5, R, k, S, T, v int32
	var a6, U, a7, V, W, X, a8, w, Y, a9, g, ba, l, bb, e, Z int32
	var aa, n, bc, ab, ac, o, bd, ad, ae, p, be, af, ag, bf, ah, ai int32
	var aj, bg, ak, x, bh, d, al, s, bi, am, y, z, an, ao, ap, A int32
	var aq, bj, ar, B, C, bk, as, f, bl, bm, at, au, bn, bo, bp, bq int32
	var av, aw, ax, ay, h, D, E, az, aA, br, F, G, bs, aB, bt, aC int32
	var q, t, aD, aE, u, aF, aG, bu, aH, bv, bw, aI, aJ, aK, aL, aM int32
	var H, bx, by, I, aN, bz, bA, c int32
	var aO, aP, bB, bC int64
	_, _, _ = a0, bm, bq
	aQ = m.G0
	b = aQ - 48
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	if l3 != 1 {
		goto i
	}
	if l4 == 0 {
		L = l2
		goto q
	}
i:
	i = 0
	J = 1
	K = Fn4625(m, l2, l3, i, l4, 19878788, J, J, i, i, b+40)
	a = m.M
	if K == i {
		c = i
		goto a
	}
	L = K
q:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aR == 0 {
		goto r
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4467(m, aT, 16844182)
	a = m.M
	c = aS
a:
	m.G0 = b + 48
	return c
r:
	aU = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	aV = m.G0
	r = aV - 16
	m.G0 = r
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aW&2 != 0 {
		goto s
	}
	P = 16893528
t:
	aX = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[5]))
	a0 = Fn4454(m, aZ, P, r)
	a = m.M
	j = aY
u:
	m.G0 = r + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	a3 = Fn2340(m, aU, a2, b+44)
	a = m.M
	if a3 < 0 {
		c = N
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a4 == 0 {
		goto v
	}
	Q = l0 + 8
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = Fn8927(m, a5, 2048)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R != 0 {
		goto x
	}
	if k == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto d
	}
	Fn2323(m, k)
	a = m.M
d:
	v = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if U == v {
		V = v
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = a7
y:
	if V != 0 {
		c = v
		goto a
	}
	W = l0 + 8
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		goto z
	}
	w = 41
A:
	Y = *(*int32)(unsafe.Add(a, uint32(W)))
	aO = Fn8936(m, Y)
	a = m.M
	aP = Fn8938(m, Y)
	a = m.M
	a9 = m.G0
	g = a9 - 32
	m.G0 = g
	ba = Fn8942(m, w)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g+16))) = aP
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	l = Fn3330(m, 16783537, g)
	a = m.M
	if l == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+4)))
	e = Fn903(m, bb, l)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto j
	}
	Fn2323(m, l)
	a = m.M
j:
	if e == 0 {
		goto c
	}
	n = Fn1784(m, w)
	a = m.M
	if n == 0 {
		goto b
	}
	bc = Fn2355(m, e, 19709052, n)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto k
	}
	Fn2323(m, n)
	a = m.M
k:
	if bc == -1 {
		goto b
	}
	o = Fn1786(m, aO)
	a = m.M
	if o == 0 {
		goto b
	}
	bd = Fn2354(m, e, 16851509, o)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto l
	}
	Fn2323(m, o)
	a = m.M
l:
	if bd == -1 {
		goto b
	}
	p = Fn1786(m, aP)
	a = m.M
	if p == 0 {
		goto b
	}
	be = Fn2354(m, e, 16793765, p)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto m
	}
	Fn2323(m, p)
	a = m.M
m:
	if be == -1 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Fn4462(m, bf, e)
	a = m.M
b:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	m.G0 = g + 32
	c = 0
	goto a
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(O+12)))
	j = a1
	goto u
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if O != 0 {
		goto B
	}
	P = 16899772
	goto t
v:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bA, 16889517)
	a = m.M
	c = bz
	goto a
C:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if u == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto e
	}
	Fn2323(m, u)
	a = m.M
e:
	bu = Fn4469(m)
	a = m.M
	if bu != 0 {
		I = 0
		goto f
	}
	if G != 0 {
		goto D
	}
	aH = l0 + 8
	bv = *(*int32)(unsafe.Add(a, uint32(aH)))
	bw = Fn8933(m, bv)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	bB = Fn8936(m, aI)
	a = m.M
	bC = Fn8938(m, aI)
	a = m.M
	aJ = 0
	Fn6888(m, j, bw, bB, bC, aJ)
	a = m.M
	aN = aJ
E:
	c = aN
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2048
	aj = b + 32
	bg = m.G0
	ak = 16
	x = bg - ak
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aj
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn910(m, bh, k, 16874214, aj)
	a = m.M
	m.G0 = x + ak
	if d == 0 {
		goto g
	}
	al = d + 4
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if bi&8 == 0 {
		goto F
	}
	as = d + 16
G:
	f = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if f < 2049 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2048
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	bm = Fn4454(m, bl, 16928591, b)
	a = m.M
I:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto g
	}
	aw = -1
	ax = av + aw
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto g
	}
	ay = aw
J:
	Fn2323(m, d)
	a = m.M
	h = ay
n:
	if -1 < h {
		goto K
	}
g:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	az = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < az {
		c = D
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aA
	if aA != 0 {
		c = D
		goto a
	}
	Fn2323(m, E)
	a = m.M
	c = D
	goto a
z:
	a8 = *(*int32)(unsafe.Add(a, uint32(X+304)))
	w = a8
	goto A
K:
	br = *(*int32)(unsafe.Add(a, uint32(Q)))
	F = 0
	G = Fn8928(m, br, h, base.B2i32(h == F))
	a = m.M
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*int32)(unsafe.Add(a, uint32(bs+88)))
	if aB == F {
		aC = F
		goto L
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aC = bt
L:
	if aC == 0 {
		goto M
	}
	q = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if t == q {
		c = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		c = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		c = q
		goto a
	}
	Fn2323(m, t)
	a = m.M
	c = q
	goto a
N:
	bn = *(*int32)(unsafe.Add(a, uint32(al)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	bq = Fn4454(m, bp, 17007399, b+16)
	a = m.M
	goto I
F:
	if s == 19573120 {
		goto O
	}
	am = 19573120
	y = *(*int32)(unsafe.Add(a, uint32(s+172)))
	if y != 0 {
		goto P
	}
	z = s
Q:
	if z != am {
		goto R
	}
	C = 1
o:
	if C == 0 {
		goto N
	}
O:
	bk = *(*int32)(unsafe.Add(a, uint32(d+20)))
	as = bk
	goto G
h:
	C = B
	goto o
P:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if ap < 1 {
		B = ao
		goto h
	}
	A = y + 16
	aq = ap
S:
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if bj == am {
		goto T
	}
	ar = aq + -1
	if ar == 0 {
		B = ao
		goto h
	}
	A = A + 4
	aq = ar
	goto S
U:
	B = 0
	goto h
R:
	an = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if an != 0 {
		z = an
		goto Q
	}
	goto U
T:
	C = 1
	goto o
H:
	if f == 0 {
		goto V
	}
	base.MemoryCopy(m, R, as, f)
V:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		h = f
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au == 0 {
		ay = f
		goto J
	}
	h = f
	goto n
M:
	if h == 0 {
		goto W
	}
	if G != 0 {
		goto w
	}
W:
	goto C
f:
	aN = I
	goto E
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aK == 0 {
		goto p
	}
	aL = l0 + 40
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aM == 0 {
		goto p
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = H
	bx = Fn6824(m, l0, aK, aM)
	a = m.M
	if bx < H {
		I = H
		goto f
	}
p:
	by = Fn1784(m, G)
	a = m.M
	I = by
	goto f
}
func Fn7006(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, a0, i, a1, J, a2, K, b, a3, a4, r, s, a5, a6, L, f int32
	var N, O, P, Q, R, y, S, a7, T, a8, c, U, V, W, X, p int32
	var a9, e, Y, Z, aa, ab, d, ba, t, bb, u, bc, ac, v, bd, z int32
	var k, ad, ae, af, ag, A, ah, ai, aj, B, ak, al, be, q, am, j int32
	var an, ao, ap, aq, ar, as, C, bf, bg, bh, at, au, bi, D, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, g, aE, bj, aF, bk, bl, bm, aG, bn int32
	var w, x, bo, bp, aH, h, aI, aJ, aK, aL, aM, E, aN, bq, aO, br int32
	var F, bs, aP, G, aQ, bt, aR, H, bu, bv, l, n, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, o int32
	I = 0
	a0 = m.G0
	i = a0 - 16
	m.G0 = i
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if J == I {
		K = I
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = a2
p:
	if K != 0 {
		goto a
	}
	b = Fn7022(m, l0, l1)
	a = m.M
	if b == 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a3 != 0 {
		goto q
	}
	g = 0
e:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bj = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = 60
	bk = *(*int32)(unsafe.Add(a, uint32(l0+aF)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+aF)))
	if bj != bl {
		goto r
	}
	bm = Fn6943(m, aE, b, g)
	a = m.M
	l = bm
	n = g
g:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	if n == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto f
	}
	Fn2323(m, n)
	a = m.M
f:
	if l == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX == 0 {
		o = l
		goto b
	}
a:
	m.G0 = i + 16
	return
b:
	Fn2323(m, o)
	a = m.M
	goto a
q:
	a4 = 0
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	if s == a4 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55]))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56]))) = a6 + -1
	Fn2386(m, s)
	a = m.M
	f = s
t:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	y = f + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	S = f + -4
	a7 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | a7&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = N
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = N
	T = O + 3824
	a8 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	c = f
u:
	if c == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U == 0 {
		g = c
		goto e
	}
	X = U
	p = l2 + 4
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a9 == 0 {
		g = c
		goto e
	}
	e = Fn7022(m, l0, X)
	a = m.M
	if e != 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab == 0 {
		o = b
		goto b
	}
	goto a
v:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W == 0 {
		o = b
		goto b
	}
	goto a
s:
	L = Fn4588(m, 19611248)
	a = m.M
	if L != 0 {
		f = L
		goto t
	}
	Fn1928(m, 19614452)
	a = m.M
	c = 0
	goto u
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD == 0 {
		o = b
		goto b
	}
	goto a
x:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d&3 == 0 {
		k = d
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ba != 0 {
		goto z
	}
	am = d - d
A:
	j = Fn3308(m, d, am, 0, 16795051, 0)
	a = m.M
	if j != 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto k
	}
	Fn2323(m, e)
	a = m.M
k:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as == 0 {
		o = b
		goto b
	}
	goto a
B:
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if bf&32 != 0 {
		goto C
	}
	if C == 19614240 {
		goto D
	}
	bg = Fn2866(m, C, 19614240)
	a = m.M
	if bg == 0 {
		goto E
	}
D:
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bh, 16789825)
	a = m.M
	D = -1
m:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto n
	}
	Fn2323(m, j)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto o
	}
	Fn2323(m, e)
	a = m.M
o:
	if D <= -1 {
		goto y
	}
	az = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if az == 0 {
		g = c
		goto e
	}
	X = az
	p = p + 8
	goto w
d:
	am = q - d
	goto A
c:
	ad = k + -5
	ae = k + -4
F:
	af = 4
	ag = ad + af
	A = ae + af
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = -2139062144
	if (16843008-ah|ah)&ai == ai {
		ad = ag
		ae = A
		goto F
	}
	aj = ag
	B = A
G:
	ak = 1
	al = aj + ak
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if be != 0 {
		aj = al
		B = B + ak
		goto G
	}
	q = al
	goto d
z:
	t = d + 1
	if t&3 == 0 {
		k = t
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bb == 0 {
		q = t
		goto d
	}
	u = d + 2
	if u&3 == 0 {
		k = u
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bc == 0 {
		q = u
		goto d
	}
	ac = 3
	v = d + ac
	if v&ac == 0 {
		k = v
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bd == 0 {
		q = v
		goto d
	}
	z = d + 4
	if z&3 != 0 {
		q = z
		goto d
	}
	k = z
	goto c
C:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
H:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = au + 1
I:
	bi = Fn1946(m, c, e, j)
	a = m.M
	D = bi
	goto m
E:
	Fn4503(m, 16937485, 2799)
	a = m.M
	D = -1
	goto m
J:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		goto a
	}
	o = b
	goto b
r:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aG == 0 {
		l = 0
		n = g
		goto g
	}
	if g != 0 {
		aP = aG
		G = g
		goto K
	}
	bn = 0
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[55])))
	if x == bn {
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[55]))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[56]))) = bp + -1
	Fn2386(m, x)
	a = m.M
	h = x
M:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	E = h + -8
	*(*int32)(unsafe.Add(a, uint32(aM))) = E
	aN = h + -4
	bq = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | bq&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = aI
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = aI
	aO = aJ + 3824
	br = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = br + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = E
	F = h
N:
	if F == 0 {
		goto J
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aP = bs
	G = F
K:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	bt = m.G0
	aR = 16
	H = bt - aR
	m.G0 = H
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	bv = Fn922(m, bu, aQ, aP, i)
	a = m.M
	m.G0 = H + aR
	l = bv
	n = G
	goto g
L:
	aH = Fn4588(m, 19611248)
	a = m.M
	if aH != 0 {
		h = aH
		goto M
	}
	Fn1928(m, 19614452)
	a = m.M
	F = 0
	goto N
}
func Fn7136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, k, bp, S, q, at, T, au, U, av, r, bq, br, d, bs, w int32
	var bt, x, bu, aw, y, bv, V, o, ax, ay, az, aA, W, aB, aC, aD int32
	var X, aE, aF, bw, s, aG, bx, by, bz, l, bA, bB, bC, aH, bD, f int32
	var bE, bF, n, bG, bH, Y, e, h, aI, Z, z, aa, ab, ac, A, aJ int32
	var B, C, ad, D, ae, af, ag, E, aK, F, G, ah, bI, aL, aM, ai int32
	var H, aj, ak, al, I, aN, J, K, aO, bJ, bK, aP, bL, am, t, aQ int32
	var aR, c, an, aS, bM, bN, aT, aU, i, aV, aW, aX, aY, bO, L, N int32
	var bP, bQ, u, bR, aZ, O, a0, a1, p, bS, a2, a3, ao, ap, a4, g int32
	var aq, a5, a6, bT, P, Q, bU, bV, a7, a8, a9, ar, ba, bb, j, bW int32
	var bX, bY, bZ, bc, bd, be, bf, as, bg, b0, bh, b1, R, bi, bj, bk int32
	var v, bl, bm, bn, b int32
	_, _, _ = bD, bR, bS
	bo = m.G0
	k = bo - 16
	m.G0 = k
	if l3 == 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	S = bp + l2
n:
	q = 0
	at = Fn4625(m, l1, l2, q, l3, 19882608, 1, 2, q, q, k)
	a = m.M
	if at == q {
		b = q
		goto a
	}
	T = at
	au = S
t:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	av = 0
	if au == 1 {
		f = av
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if r == 19619644 {
		f = 0
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r+4)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+87))))
	if br&16 == 0 {
		goto u
	}
	d = Fn3380(m, r, k+8)
	a = m.M
	if d == 0 {
		goto v
	}
	if d&3 == 0 {
		o = d
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bs != 0 {
		goto w
	}
	aG = d - d
x:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aG == bx {
		f = d
		goto g
	}
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, by, 16842662)
	a = m.M
v:
	b = 0
a:
	m.G0 = k + 16
	return b
s:
	if l1 == 0 {
		S = l2
		goto n
	}
	if 2 <= uint32(l2+-1) {
		S = l2
		goto n
	}
	T = l1
	au = l2
	goto t
g:
	bE = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE+87))))
	if bF&16 != 0 {
		Y = U
		e = av
		goto o
	}
	n = Fn2333(m, U)
	a = m.M
	if n != 0 {
		goto y
	}
	b = 0
	goto a
u:
	bz = m.G0
	l = bz - 16
	m.G0 = l
	bA = *(*int32)(unsafe.Add(a, _consts[5]))
	if r != 19619644 {
		goto z
	}
	aH = 16896318
A:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16895562
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 17022718
	*(*int32)(unsafe.Add(a, uint32(l))) = 16910989
	bD = Fn4454(m, bA, 16823403, l)
	a = m.M
	m.G0 = l + 16
	b = 0
	goto a
c:
	aG = s - d
	goto x
b:
	ax = o + -5
	ay = o + -4
B:
	az = 4
	aA = ax + az
	W = ay + az
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	aC = -2139062144
	if (16843008-aB|aB)&aC == aC {
		ax = aA
		ay = W
		goto B
	}
	aD = aA
	X = W
C:
	aE = 1
	aF = aD + aE
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bw != 0 {
		aD = aF
		X = X + aE
		goto C
	}
	s = aF
	goto c
w:
	w = d + 1
	if w&3 == 0 {
		o = w
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bt == 0 {
		s = w
		goto c
	}
	x = d + 2
	if x&3 == 0 {
		o = x
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bu == 0 {
		s = x
		goto c
	}
	aw = 3
	y = d + aw
	if y&aw == 0 {
		o = y
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bv == 0 {
		s = y
		goto c
	}
	V = d + 4
	if V&3 != 0 {
		s = V
		goto c
	}
	o = V
	goto b
z:
	bB = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	aH = bC
	goto A
p:
	Fn2323(m, e)
	a = m.M
	b = bn
	goto a
d:
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(an+16)))
	if aS == 0 {
		aT = an
		goto D
	}
	bM = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, k+8, an)
	a = m.M
	if bM != 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aT = bN
D:
	aU = 0
	i = Fn7137(m, aT, k+8, Y, aU, c, 3)
	a = m.M
	if i == aU {
		goto q
	}
	if c == 0 {
		goto E
	}
	if uint32(c) < 4 {
		goto h
	}
E:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	if e == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	if 1029 < uint32(h+5) {
		goto F
	}
	g = h<<4 + 19674560
e:
	if g != 0 {
		goto G
	}
	aq = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		b = aq
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		b = aq
		goto a
	}
	Fn2323(m, i)
	a = m.M
	b = aq
	goto a
H:
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if H == 0 {
		J = ai
		K = H
		goto j
	}
	if H != ai&255 {
		J = ai
		K = H
		goto j
	}
	aj = f + 1
	ak = 16913576
I:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if I == 0 {
		J = al
		K = I
		goto j
	}
	aN = 1
	if I == al&255 {
		aj = aj + aN
		ak = ak + aN
		goto I
	}
	J = al
	K = I
j:
	if K-J&255 != 0 {
		goto J
	}
	c = 3
	goto d
K:
	ah = 0
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bI, 16996983)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		b = ah
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		b = ah
		goto a
	}
	Fn2323(m, n)
	a = m.M
	b = ah
	goto a
o:
	h = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	aI = 1
	if f == 0 {
		c = aI
		goto d
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if z == 0 {
		B = Z
		C = z
		goto k
	}
	if z != Z&255 {
		B = Z
		C = z
		goto k
	}
	aa = f + 1
	ab = 16795052
L:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if A == 0 {
		B = ac
		C = A
		goto k
	}
	aJ = 1
	if A == ac&255 {
		aa = aa + aJ
		ab = ab + aJ
		goto L
	}
	B = ac
	C = A
k:
	if C-B&255 == 0 {
		c = aI
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if D == 0 {
		F = ad
		G = D
		goto l
	}
	if D != ad&255 {
		F = ad
		G = D
		goto l
	}
	ae = f + 1
	af = 16892376
M:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if E == 0 {
		F = ag
		G = E
		goto l
	}
	aK = 1
	if E == ag&255 {
		ae = ae + aK
		af = af + aK
		goto M
	}
	F = ag
	G = E
l:
	if G-F&255 != 0 {
		goto H
	}
	c = 2
	goto d
y:
	bG = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+87))))
	if bH&16 == 0 {
		goto K
	}
	Y = n
	e = n
	goto o
J:
	aO = Fn9540(m, f)
	a = m.M
	if -1 < aO {
		goto N
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bK, 16876201)
	a = m.M
	am = bJ
O:
	if am != 0 {
		c = am
		goto d
	}
	t = 0
	if e == t {
		b = t
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		b = t
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR == 0 {
		bn = t
		goto p
	}
	b = t
	goto a
N:
	aP = 0
	bL = Fn3308(m, f, aO, 1, aP, aP)
	a = m.M
	am = bL
	goto O
q:
	if c == 0 {
		goto P
	}
	if uint32(c) < 4 {
		goto m
	}
P:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	v = 0
	if e == v {
		b = v
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		b = v
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		b = v
		goto a
	}
	bn = v
	goto p
G:
	bT = 0
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[96])))
	if Q == bT {
		goto Q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[96]))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[97]))) = bV + -1
	Fn2386(m, Q)
	a = m.M
	j = Q
R:
	*(*int32)(unsafe.Add(a, uint32(j+20))) = g
	*(*int32)(unsafe.Add(a, uint32(j+16))) = i
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	bW = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW+85))))
	if bX&64 != 0 {
		goto S
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+85))))
	if bZ&64 == 0 {
		R = j
		goto f
	}
S:
	bc = *(*int32)(unsafe.Add(a, _consts[10]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+3836)))
	be = bd + 4
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	as = j + -8
	*(*int32)(unsafe.Add(a, uint32(bf))) = as
	bg = j + -4
	b0 = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bf | b0&3
	bh = bc + 3824
	b1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bd
	*(*int32)(unsafe.Add(a, uint32(be))) = as
	bi = j
T:
	b = bi
	goto a
F:
	if 2147483646 < uint32(h+1073741823) {
		goto U
	}
	bO = 0
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18])))
	if N == bO {
		goto V
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[18]))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[20]))) = bQ + -1
	Fn2386(m, N)
	a = m.M
	O = N
W:
	a0 = h >> 31
	*(*int32)(unsafe.Add(a, uint32(O+12))) = h ^ a0 - a0
	a1 = 8
	*(*int32)(unsafe.Add(a, uint32(O+a1))) = int32(uint32(h)>>30)&2 | a1
	g = O
	goto e
U:
	p = Fn2589(m, 20)
	a = m.M
	if p != 0 {
		goto X
	}
	bS = Fn4493(m)
	a = m.M
	g = 0
	goto e
V:
	u = Fn2589(m, 16)
	a = m.M
	if u == 0 {
		bR = Fn4493(m)
		a = m.M
		g = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19610276
	aZ = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < aZ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = aZ + 1
Y:
	Fn2386(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	O = u
	goto W
X:
	a2 = h >> 31
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	a3 = *(*int32)(unsafe.Add(a, _consts[17]))
	if 1073741823 < a3 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = a3 + 1
Z:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = int32(uint32(h)>>30)&2 | 16
	ao = p + 12
	ap = h ^ a2 - a2
aa:
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap & 1073741823
	a4 = int32(uint32(ap) >> 30)
	if a4 != 0 {
		ao = ao + 4
		ap = a4
		goto aa
	}
	g = p
	goto e
f:
	bi = R
	goto T
Q:
	a7 = Fn4590(m, 19637168, 2)
	a = m.M
	if a7 != 0 {
		j = a7
		goto R
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto r
	}
	Fn2323(m, i)
	a = m.M
r:
	ar = 0
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		R = ar
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		R = ar
		goto f
	}
	Fn2323(m, g)
	a = m.M
	R = ar
	goto f
}
func Fn7198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, bn, j, H, ak, I, J, al, am, an, K, ao, bo, ap, L, N int32
	var bp, bq, br, d, c, bs, b, O, bt, bu, P, aq, f, bv, bw, x int32
	var bx, y, by, ar, z, bz, Q, k, as, at, au, av, R, aw, ax, ay int32
	var S, az, aA, bA, r, aB, aC, bB, g, bC, bD, A, bE, B, bF, aD int32
	var C, bG, T, l, aE, aF, aG, aH, U, aI, aJ, aK, V, aL, aM, bH int32
	var s, aN, aO, bI, h, bJ, bK, D, bL, E, bM, aP, F, bN, W, n int32
	var aQ, aR, aS, aT, X, aU, aV, aW, Y, aX, aY, bO, t, aZ, bP, bQ int32
	var bR, a0, Z, bS, bT, a1, a2, o, aa, ab, a3, G, a4, a5, ac, ad int32
	var ae, a6, a7, a8, a9, ba, p, bb, bc, bd, be, af, u, bf, bg, v int32
	var bh, bU, q, ag, w, bi, ah, bj, ai, bk, bl, bm, aj, bV, e int32
	var bW, bX int64
	_, _, _, _ = bt, bv, bC, bJ
	i = 0
	bn = m.G0
	j = bn - 16
	m.G0 = j
	if 1114111 < uint32(l1) {
		e = i
		goto c
	}
	if l4 != 0 {
		goto o
	}
	if uint32(l1+-983040) < 481 {
		e = i
		goto c
	}
	if uint32(l1+-983552) < 461 {
		e = i
		goto c
	}
o:
	if l0 == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H == 19619052 {
		goto j
	}
	ak = 19619052
	I = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if I != 0 {
		goto p
	}
	J = H
q:
	if J != ak {
		goto r
	}
	N = 1
l:
	if N != 0 {
		goto j
	}
	if uint32(l1+-983040) < 481 {
		e = i
		goto c
	}
	if uint32(l1+-983552) < 461 {
		e = i
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+1))))
	if br == 0 {
		e = i
		goto c
	}
j:
	d = -1
	if uint32(l1) < 13312 {
		b = d
		goto b
	}
	if uint32(l1) <= 19903 {
		goto s
	}
	if uint32(l1) < 19968 {
		b = d
		goto b
	}
	if 40960 <= uint32(l1) {
		goto t
	}
	c = 18519196
a:
	bs = *(*int32)(unsafe.Add(a, uint32(c+8)))
	b = bs
b:
	if b != 0 {
		goto u
	}
	if l3 < 27 {
		e = i
		goto c
	}
	O = l2 + 16
	bt = 0
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bu)
	bW = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bX
	P = l1 + -44032
	aq = base.I32_div_s(P, int32(588))
	f = *(*int32)(unsafe.Add(a, uint32(aq*12)+uint32(_consts[101])))
	bv = Fn9535(m, O, f)
	a = m.M
	if f&3 == 0 {
		k = f
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bw != 0 {
		goto v
	}
	aB = f - f
w:
	aC = O + aB
	bB = base.I32_div_s(base.I32_extend16_s(P-aq*588), int32(28))
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_extend16_s(bB)*12)+uint32(_consts[102])))
	bC = Fn9535(m, aC, g)
	a = m.M
	if g&3 == 0 {
		l = g
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bD != 0 {
		goto x
	}
	aN = g - g
y:
	aO = aC + aN
	bI = base.I32_rem_s(P, int32(28))
	h = *(*int32)(unsafe.Add(a, uint32(bI*12)+uint32(_consts[103])))
	bJ = Fn9535(m, aO, h)
	a = m.M
	if h&3 == 0 {
		n = h
		goto f
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bK != 0 {
		goto z
	}
	aZ = h - h
A:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+aZ))) = uint8(bP)
	e = 1
c:
	m.G0 = j + 16
	return e
k:
	N = L
	goto l
p:
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if an < 1 {
		L = am
		goto k
	}
	K = I + 16
	ao = an
B:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if bo == ak {
		goto C
	}
	ap = ao + -1
	if ap == 0 {
		L = am
		goto k
	}
	K = K + 4
	ao = ap
	goto B
D:
	L = 0
	goto k
r:
	al = *(*int32)(unsafe.Add(a, uint32(J+128)))
	if al != 0 {
		J = al
		goto q
	}
	goto D
C:
	N = 1
	goto l
u:
	if b < 1 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l1
	bQ = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	bR = m.G0
	a0 = 16
	Z = bR - a0
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = j
	bS = Fn9516(m, l2, l3, 16945875, j)
	a = m.M
	m.G0 = Z + a0
	e = base.B2i32(bS < l3)
	goto c
s:
	c = 18519184
	goto a
t:
	if uint32(l1) < 44032 {
		b = d
		goto b
	}
	if !(55204 <= uint32(l1)) {
		c = 18519208
		goto a
	}
	if uint32(l1) < 63744 {
		b = d
		goto b
	}
	if !(64110 <= uint32(l1)) {
		c = 18519220
		goto a
	}
	if uint32(l1) < 64112 {
		b = d
		goto b
	}
	if !(64218 <= uint32(l1)) {
		c = 18519232
		goto a
	}
	if uint32(l1) < 78944 {
		b = d
		goto b
	}
	if !(82939 <= uint32(l1)) {
		c = 18519244
		goto a
	}
	if uint32(l1) < 94208 {
		b = d
		goto b
	}
	if !(100352 <= uint32(l1)) {
		c = 18519256
		goto a
	}
	if uint32(l1) < 101120 {
		b = d
		goto b
	}
	if !(101590 <= uint32(l1)) {
		c = 18519268
		goto a
	}
	if uint32(l1) < 101631 {
		b = d
		goto b
	}
	if l1 == 101631 {
		c = 18519280
		goto a
	}
	if !(101663 <= uint32(l1)) {
		c = 18519292
		goto a
	}
	if uint32(l1) < 110960 {
		b = d
		goto b
	}
	if !(111356 <= uint32(l1)) {
		c = 18519304
		goto a
	}
	if uint32(l1) < 131072 {
		b = d
		goto b
	}
	if !(173792 <= uint32(l1)) {
		c = 18519316
		goto a
	}
	if uint32(l1) < 173824 {
		b = d
		goto b
	}
	if !(177984 <= uint32(l1)) {
		c = 18519328
		goto a
	}
	if !(178206 <= uint32(l1)) {
		c = 18519340
		goto a
	}
	if uint32(l1) < 178208 {
		b = d
		goto b
	}
	if !(183982 <= uint32(l1)) {
		c = 18519352
		goto a
	}
	if uint32(l1) < 183984 {
		b = d
		goto b
	}
	if !(191457 <= uint32(l1)) {
		c = 18519364
		goto a
	}
	if uint32(l1) < 191472 {
		b = d
		goto b
	}
	if !(192094 <= uint32(l1)) {
		c = 18519376
		goto a
	}
	if uint32(l1) < 194560 {
		b = d
		goto b
	}
	if !(195102 <= uint32(l1)) {
		c = 18519388
		goto a
	}
	if uint32(l1) < 196608 {
		b = d
		goto b
	}
	if !(201547 <= uint32(l1)) {
		c = 18519400
		goto a
	}
	if uint32(l1) < 201552 {
		b = d
		goto b
	}
	if !(205744 <= uint32(l1)) {
		c = 18519412
		goto a
	}
	if 210041 < uint32(l1) {
		b = d
		goto b
	}
	c = 18519424
	goto a
g:
	aB = r - f
	goto w
d:
	as = k + -5
	at = k + -4
F:
	au = 4
	av = as + au
	R = at + au
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	ax = -2139062144
	if (16843008-aw|aw)&ax == ax {
		as = av
		at = R
		goto F
	}
	ay = av
	S = R
G:
	az = 1
	aA = ay + az
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bA != 0 {
		ay = aA
		S = S + az
		goto G
	}
	r = aA
	goto g
v:
	x = f + 1
	if x&3 == 0 {
		k = x
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bx == 0 {
		r = x
		goto g
	}
	y = f + 2
	if y&3 == 0 {
		k = y
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if by == 0 {
		r = y
		goto g
	}
	ar = 3
	z = f + ar
	if z&ar == 0 {
		k = z
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bz == 0 {
		r = z
		goto g
	}
	Q = f + 4
	if Q&3 != 0 {
		r = Q
		goto g
	}
	k = Q
	goto d
h:
	aN = s - g
	goto y
e:
	aE = l + -5
	aF = l + -4
H:
	aG = 4
	aH = aE + aG
	U = aF + aG
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	aJ = -2139062144
	if (16843008-aI|aI)&aJ == aJ {
		aE = aH
		aF = U
		goto H
	}
	aK = aH
	V = U
I:
	aL = 1
	aM = aK + aL
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bH != 0 {
		aK = aM
		V = V + aL
		goto I
	}
	s = aM
	goto h
x:
	A = g + 1
	if A&3 == 0 {
		l = A
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bE == 0 {
		s = A
		goto h
	}
	B = g + 2
	if B&3 == 0 {
		l = B
		goto e
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bF == 0 {
		s = B
		goto h
	}
	aD = 3
	C = g + aD
	if C&aD == 0 {
		l = C
		goto e
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bG == 0 {
		s = C
		goto h
	}
	T = g + 4
	if T&3 != 0 {
		s = T
		goto h
	}
	l = T
	goto e
i:
	aZ = t - h
	goto A
f:
	aQ = n + -5
	aR = n + -4
J:
	aS = 4
	aT = aQ + aS
	X = aR + aS
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	aV = -2139062144
	if (16843008-aU|aU)&aV == aV {
		aQ = aT
		aR = X
		goto J
	}
	aW = aT
	Y = X
K:
	aX = 1
	aY = aW + aX
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bO != 0 {
		aW = aY
		Y = Y + aX
		goto K
	}
	t = aY
	goto i
z:
	D = h + 1
	if D&3 == 0 {
		n = D
		goto f
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bL == 0 {
		t = D
		goto i
	}
	E = h + 2
	if E&3 == 0 {
		n = E
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bM == 0 {
		t = E
		goto i
	}
	aP = 3
	F = h + aP
	if F&aP == 0 {
		n = F
		goto f
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bN == 0 {
		t = F
		goto i
	}
	W = h + 4
	if W&3 != 0 {
		t = W
		goto i
	}
	n = W
	goto f
E:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>8))+uint32(_consts[105]))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(bT<<9|l1&255<<1)+uint32(_consts[106]))))
	if a1 == 35536 {
		e = i
		goto c
	}
	a2 = 0
	o = a2
	aa = a2
	ab = a1
m:
	a3 = aa
	G = ab
L:
	a4 = 0
	a5 = a4
	ac = a4
	ad = a3
M:
	ae = ad + 1
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(ad)+uint32(_consts[107]))))
	a7 = int32(int64(a6&255<<(uint(ac)%32)) | int64(a5))
	if a6 < 0 {
		a5 = a7
		ac = ac + 7
		ad = ae
		goto M
	}
	if a7&1 == 0 {
		a9 = G
		goto n
	}
	if G != 0 {
		goto N
	}
	a8 = 1
	if o+a8 == l3 {
		e = 0
		goto c
	}
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+o))) = uint8(bV)
	e = a8
	goto c
n:
	ba = ae
	p = a9
	bb = 1
	bc = ae
O:
	bd = 0
	be = bd
	af = bd
	u = ba
P:
	bf = u + 1
	bg = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[107]))))
	v = int32(int64(bg&127<<(uint(af)%32)) | int64(be))
	if bg < 0 {
		be = v
		af = af + 7
		u = bf
		goto P
	}
	bh = 0
	if bb&base.B2i32(v == bh) == bh {
		goto Q
	}
	e = 0
	goto c
N:
	a9 = G + -1
	goto n
Q:
	if v&2 == 0 {
		goto R
	}
	q = 1
	ag = bf
S:
	w = int32(uint32(v)>>2) + bc
	bi = 0
	ah = w + 18519440
	bj = bi
	ai = bi
T:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	bl = int32(int64(bk&127<<(uint(ai)%32)) | int64(bj))
	if bk < 0 {
		ah = ah + 1
		bj = bl
		ai = ai + 7
		goto T
	}
	bm = int32(uint32(bl) >> 1)
	if uint32(bm) <= uint32(p) {
		goto U
	}
	aj = q + o
	if uint32(aj) < uint32(l3) {
		goto V
	}
	e = 0
	goto c
R:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[108]))))
	q = bU
	ag = u + 2
	goto S
U:
	if v&1 == 0 {
		goto W
	}
	e = 0
	goto c
V:
	if q == 0 {
		a3 = w
		G = p
		goto L
	}
	if q == 0 {
		o = aj
		aa = w
		ab = p
		goto m
	}
	base.MemoryCopy(m, l2+o, ag+18519440, q)
	o = aj
	aa = w
	ab = p
	goto m
W:
	ba = ag + q
	p = p - bm
	bb = 0
	bc = w
	goto O
}
func Fn7215(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, k, t, u, H, aq, l, I, i, J, K, ar, L, as, N, at int32
	var O, au, c, f, v, w, x, n, y, av, aw, P, o, ax, ay, g int32
	var z, d, az, Q, R, S, j, T, U, V, W, X, Y, h, Z, A int32
	var B, C, D, E, aA, p, aB, aa, ab, aC, aD, aE, aF, ac, aG, e int32
	var ad, F, ae, af, aH, aI, ag, ah, b, ai, aJ, G, aj, q, aK, ak int32
	var al, am, an, ao, aL, ap, aM, r int32
	_ = aF
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if k <= s {
		r = 0
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if u&32 == 0 {
		goto i
	}
	if u&64 != 0 {
		goto j
	}
	H = 28
k:
	l = t + H
l:
	I = l0 + 16
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	if k <= i {
		B = i
		goto m
	}
	J = 2
	K = l0 + 36
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = l0 + 24
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	N = l0 + 32
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	O = l0 + 28
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	c = as
	f = i
	v = i << 1
	w = l + i<<(uint(J)%32)
	x = ar
	n = at
	y = au
n:
	switch int32(uint32(u)>>(uint(J)%32))&7 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1114111 < uint32(P) {
		g = 0
		goto q
	}
	o = P
f:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>6)&67108862)+uint32(_consts[109]))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<8|o&127<<1)+uint32(_consts[110]))))
	g = ay
q:
	z = g * 9
	d = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[111]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[112]))))
	if az == 0 {
		goto r
	}
	if y == 2 {
		goto s
	}
	Q = 1
t:
	j = Q
g:
	*(*int32)(unsafe.Add(a, uint32(O))) = j
	T = base.B2i32(g == 392)
	U = T & (x ^ 1)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[113]))))
	if V != 2 {
		goto u
	}
	if n == 2 {
		goto v
	}
	W = 1
w:
	h = W
d:
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(N))) = h
	if s == f {
		goto a
	}
	if c != 2 {
		goto x
	}
	if g == 3 {
		goto a
	}
x:
	if uint32(c+-2) < 3 {
		goto c
	}
	if d == 4 {
		goto c
	}
	Z = d & 254
	if Z == 2 {
		goto c
	}
	if c != 8 {
		goto y
	}
	if uint32((d+-11)&255) < 2 {
		goto a
	}
	if Z != 8 {
		goto e
	}
a:
	A = f + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = A
	if k != A {
		c = d
		f = A
		v = v + 2
		w = w + 4
		x = U
		n = h
		y = j
		goto n
	}
	B = k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = B
	C = B
z:
	D = 0
	if C < D {
		r = D
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aA = m.G0
	p = aA - 16
	m.G0 = p
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(E+85))))
	if aB&2 != 0 {
		goto A
	}
	ab = 16893528
B:
	aC = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	aF = Fn4454(m, aE, ab, p)
	a = m.M
	ac = aD
C:
	m.G0 = p + 16
	aG = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	ad = 0
	F = *(*int32)(unsafe.Add(a, uint32(e+84)))
	ae = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if F&4 == ad {
		ah = ae
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+444)))
	aH = *(*int32)(unsafe.Add(a, uint32(af+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(af+12)))
	ag = aH + aI
	ah = ae + ag<<2 + (ag+3)&-4 + 4
D:
	b = Fn4589(m, ah, (int32(uint32(F)>>14)&1+base.B2i32(F&24 != ad))<<3)
	a = m.M
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
E:
	Fn2386(m, b)
	a = m.M
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aJ&4 == 0 {
		goto h
	}
	Fn2054(m, b, e)
	a = m.M
h:
	if b == 0 {
		r = D
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = C
	*(*int32)(unsafe.Add(a, uint32(b+12))) = s
	*(*int32)(unsafe.Add(a, uint32(b+8))) = G
	q = b + -8
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if aK == 0 {
		goto G
	}
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return r
i:
	aq = *(*int32)(unsafe.Add(a, uint32(t+28)))
	l = aq
	goto l
j:
	H = 20
	goto k
p:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l+v))))
	o = aw
	goto f
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l+f))))
	o = av
	goto f
r:
	if y&-3 != 1 {
		j = 0
		goto g
	}
	if g == 212 {
		goto H
	}
	R = 0
I:
	if d == 5 {
		goto J
	}
	S = R
K:
	j = S
	goto g
s:
	Q = 3
	goto t
H:
	R = 2
	goto I
J:
	S = 1
	goto K
u:
	if n == 0 {
		goto L
	}
	switch V + -1 {
	case 0:
		h = 2
		goto d
	default:
	case 2:
		goto M
	}
L:
	h = 0
	goto d
v:
	W = 3
	goto w
M:
	X = 2
	if n == X {
		goto N
	}
	Y = 1
O:
	h = Y
	goto d
N:
	Y = X
	goto O
c:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
	C = f
	goto z
e:
	if j == 3 {
		goto a
	}
	if c == 1 {
		goto a
	}
	if d == 7 {
		goto a
	}
	if (base.B2i32(c == 12)|base.B2i32(c == 10))&base.B2i32(g&65534 == 190) != 0 {
		goto a
	}
	if d&247 == 5 {
		goto a
	}
	if h == 3 {
		goto a
	}
	if x&(base.B2i32(c == 6)&T) != 0 {
		goto a
	}
	goto c
y:
	if c&-3 != 9 {
		goto e
	}
	if uint32((d+-9)&255) < 2 {
		goto a
	}
	goto e
A:
	aa = *(*int32)(unsafe.Add(a, uint32(E+448)))
	if aa != 0 {
		ac = aa
		goto C
	}
	ab = 16899772
	goto B
P:
	r = b
	goto b
G:
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+3836)))
	am = al + 4
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = q
	ao = b + -4
	aL = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an | aL&3
	ap = ak + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	*(*int32)(unsafe.Add(a, uint32(am))) = q
	goto P
}
func Fn7447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aj, b, ak, z, al, am, an, A, g, B, C, h, i, ao, ap int32
	var aq, ar, p, D, f, as, E, at, F, au, av, aw, G, H, I, ax int32
	var ay, q, az, aA, aB, aC, j, aD, J, K, L, aE, aF, aG, aH, k int32
	var l, aI, N, aJ, O, aK, aL, aM, P, Q, R, aN, aO, r, aP, aQ int32
	var aR, aS, n, aT, S, T, U, aU, aV, aW, aX, o, aY, d, s, aZ int32
	var e, a0, a1, V, W, X, a2, a3, Y, Z, a4, a5, aa, a6, a7, a8 int32
	var a9, x, c, ba, t, ab, ac, u, ad, ae, bb, v, af, ag, w, ah int32
	var ai int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	_, _ = ax, aN
	y = 0
	aj = m.G0
	b = aj - 176
	m.G0 = b
	if l3 == y {
		z = y
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	z = ak
m:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	bc = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	an = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	bj = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	A = -2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	if l1 == al {
		goto i
	}
	if l2 != 2 {
		goto i
	}
	if l3 == 0 {
		h = l1
		goto n
	}
i:
	g = 0
	B = 2
	C = Fn4625(m, l1, l2, g, l3, 19892172, B, B, g, g, b+160)
	a = m.M
	if C == g {
		c = g
		goto a
	}
	h = C
n:
	i = 0
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = Fn7433(m, ao, b+96)
	a = m.M
	if ap == i {
		c = i
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ar = Fn7433(m, aq, b+32)
	a = m.M
	if ar == 0 {
		c = i
		goto a
	}
	p = -2
	D = l2 + z + p
	if D == 0 {
		d = p
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if f == 0 {
		goto o
	}
	if f != 19619644 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -2
q:
	if D == 1 {
		d = p
		goto b
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if l == 19619644 {
		d = p
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aI+48)))
	if N != 0 {
		goto r
	}
	O = 0
s:
	if O != 0 {
		goto t
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	aM = *(*int32)(unsafe.Add(a, uint32(l+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	Q = Fn9547(m, P, 46)
	a = m.M
	if Q != 0 {
		goto u
	}
	R = P
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	aN = Fn4454(m, aL, 16826114, b)
	a = m.M
	c = aK
a:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn2582(m, ba)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if t == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	if ac != 0 {
		goto e
	}
	Fn2323(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		goto f
	}
	Fn2323(m, u)
	a = m.M
f:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2582(m, bb)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		goto g
	}
	Fn2323(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		goto h
	}
	Fn2323(m, w)
	a = m.M
h:
	m.G0 = b + 176
	return c
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = m.G0
	e = aZ - 16
	m.G0 = e
	a0 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if d == -2 {
		goto w
	}
	V = d
x:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	if s == -2 {
		goto y
	}
	W = s
z:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	X = 0
	a2 = Fn5583(m, 16897929, 16873675, e)
	a = m.M
	if a2 < X {
		x = X
		goto j
	}
	a3 = Fn4657(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b+64)))
	Z = *(*int32)(unsafe.Add(a, uint32(b+128)))
	if s != -2 {
		goto A
	}
	if d == -2 {
		goto B
	}
A:
	a4 = Fn9254(m, s, Z, d, Y)
	a = m.M
	aa = a4
C:
	Fn4658(m, a3)
	a = m.M
	if aa != 0 {
		goto D
	}
	x = 19619644
j:
	m.G0 = e + 16
	c = x
	goto a
p:
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, uint32(as+48)))
	if E != 0 {
		goto E
	}
	F = 0
F:
	if F != 0 {
		goto G
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	H = Fn9547(m, G, 46)
	a = m.M
	if H != 0 {
		goto H
	}
	I = G
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	ax = Fn4454(m, av, 16826114, b+16)
	a = m.M
	c = au
	goto a
G:
	ay = m.G0
	q = ay - 16
	m.G0 = q
	az = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if az != 19571784 {
		goto J
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[130]))
	aC = Fn3702(m, aB, 16836346, 1)
	a = m.M
	if aC != 0 {
		k = aA
		goto c
	}
J:
	j = Fn509(m, f)
	a = m.M
	if j != 0 {
		goto K
	}
	k = 0
c:
	m.G0 = q + 16
	if k == 0 {
		c = i
		goto a
	}
	goto q
E:
	at = *(*int32)(unsafe.Add(a, uint32(E+132)))
	F = base.B2i32(at != 0)
	goto F
H:
	I = H + 1
	goto I
K:
	aD = Fn1789(m, j, q+12)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto k
	}
	Fn2323(m, j)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if !(L < 1) {
		aE = 0
		aF = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aF, 16866506)
		a = m.M
		k = aE
		goto c
	}
	if !(-1 < L) {
		aG = 0
		aH = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aH, 16866737)
		a = m.M
		k = aG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aD
	k = 1
	goto c
t:
	aO = m.G0
	r = aO - 16
	m.G0 = r
	aP = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aP != 19571784 {
		goto L
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[130]))
	aS = Fn3702(m, aR, 16836346, 1)
	a = m.M
	if aS != 0 {
		o = aQ
		goto d
	}
L:
	n = Fn509(m, l)
	a = m.M
	if n != 0 {
		goto M
	}
	o = 0
d:
	m.G0 = r + 16
	if o == 0 {
		c = i
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = aY
	goto b
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(N+132)))
	O = base.B2i32(aJ != 0)
	goto s
u:
	R = Q + 1
	goto v
M:
	aT = Fn1789(m, n, r+12)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto l
	}
	Fn2323(m, n)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if !(U < 1) {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aV, 16866506)
		a = m.M
		o = aU
		goto d
	}
	if !(-1 < U) {
		aW = 0
		aX = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aX, 16866737)
		a = m.M
		o = aW
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aT
	o = 1
	goto d
w:
	V = -1
	goto x
y:
	W = -1
	goto z
B:
	a5 = Fn9285(m, Z, Y)
	a = m.M
	aa = a5
	goto C
D:
	a6 = *(*int32)(unsafe.Add(a, _consts[131]))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+84)))
	a9 = Fn4495(m, a6, a7, a8)
	a = m.M
	x = a9
	goto j
}
func Fn7449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aj, b, ak, z, al, am, an, A, g, B, C, h, i, ao, ap int32
	var aq, ar, p, D, f, as, E, at, F, au, av, aw, G, H, I, ax int32
	var ay, q, az, aA, aB, aC, j, aD, J, K, L, aE, aF, aG, aH, k int32
	var l, aI, N, aJ, O, aK, aL, aM, P, Q, R, aN, aO, r, aP, aQ int32
	var aR, aS, n, aT, S, T, U, aU, aV, aW, aX, o, aY, d, s, aZ int32
	var e, a0, a1, V, W, X, a2, a3, Y, Z, a4, a5, aa, a6, a7, a8 int32
	var a9, x, c, ba, t, ab, ac, u, ad, ae, bb, v, af, ag, w, ah int32
	var ai int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int64
	_, _ = ax, aN
	y = 0
	aj = m.G0
	b = aj - 176
	m.G0 = b
	if l3 == y {
		z = y
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	z = ak
m:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	bc = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	an = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	bj = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	A = -2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	if l1 == al {
		goto i
	}
	if l2 != 2 {
		goto i
	}
	if l3 == 0 {
		h = l1
		goto n
	}
i:
	g = 0
	B = 2
	C = Fn4625(m, l1, l2, g, l3, 19892256, B, B, g, g, b+160)
	a = m.M
	if C == g {
		c = g
		goto a
	}
	h = C
n:
	i = 0
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = Fn7433(m, ao, b+96)
	a = m.M
	if ap == i {
		c = i
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ar = Fn7433(m, aq, b+32)
	a = m.M
	if ar == 0 {
		c = i
		goto a
	}
	p = -2
	D = l2 + z + p
	if D == 0 {
		d = p
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if f == 0 {
		goto o
	}
	if f != 19619644 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -2
q:
	if D == 1 {
		d = p
		goto b
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if l == 19619644 {
		d = p
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	N = *(*int32)(unsafe.Add(a, uint32(aI+48)))
	if N != 0 {
		goto r
	}
	O = 0
s:
	if O != 0 {
		goto t
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	aM = *(*int32)(unsafe.Add(a, uint32(l+4)))
	P = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	Q = Fn9547(m, P, 46)
	a = m.M
	if Q != 0 {
		goto u
	}
	R = P
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	aN = Fn4454(m, aL, 16826114, b)
	a = m.M
	c = aK
a:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn2582(m, ba)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if t == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	if ac != 0 {
		goto e
	}
	Fn2323(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ae
	if ae != 0 {
		goto f
	}
	Fn2323(m, u)
	a = m.M
f:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2582(m, bb)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		goto g
	}
	Fn2323(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		goto h
	}
	Fn2323(m, w)
	a = m.M
h:
	m.G0 = b + 176
	return c
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = m.G0
	e = aZ - 16
	m.G0 = e
	a0 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if d == -2 {
		goto w
	}
	V = d
x:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	if s == -2 {
		goto y
	}
	W = s
z:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	X = 0
	a2 = Fn5583(m, 16897929, 16873675, e)
	a = m.M
	if a2 < X {
		x = X
		goto j
	}
	a3 = Fn4657(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b+64)))
	Z = *(*int32)(unsafe.Add(a, uint32(b+128)))
	if s != -2 {
		goto A
	}
	if d == -2 {
		goto B
	}
A:
	a4 = Fn9254(m, s, Z, d, Y)
	a = m.M
	aa = a4
C:
	Fn4658(m, a3)
	a = m.M
	if aa != 0 {
		goto D
	}
	x = 19619644
j:
	m.G0 = e + 16
	c = x
	goto a
p:
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, uint32(as+48)))
	if E != 0 {
		goto E
	}
	F = 0
F:
	if F != 0 {
		goto G
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	H = Fn9547(m, G, 46)
	a = m.M
	if H != 0 {
		goto H
	}
	I = G
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	ax = Fn4454(m, av, 16826114, b+16)
	a = m.M
	c = au
	goto a
G:
	ay = m.G0
	q = ay - 16
	m.G0 = q
	az = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if az != 19571784 {
		goto J
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[130]))
	aC = Fn3702(m, aB, 16836346, 1)
	a = m.M
	if aC != 0 {
		k = aA
		goto c
	}
J:
	j = Fn509(m, f)
	a = m.M
	if j != 0 {
		goto K
	}
	k = 0
c:
	m.G0 = q + 16
	if k == 0 {
		c = i
		goto a
	}
	goto q
E:
	at = *(*int32)(unsafe.Add(a, uint32(E+132)))
	F = base.B2i32(at != 0)
	goto F
H:
	I = H + 1
	goto I
K:
	aD = Fn1789(m, j, q+12)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto k
	}
	Fn2323(m, j)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if !(L < 1) {
		aE = 0
		aF = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aF, 16866506)
		a = m.M
		k = aE
		goto c
	}
	if !(-1 < L) {
		aG = 0
		aH = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aH, 16866737)
		a = m.M
		k = aG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aD
	k = 1
	goto c
t:
	aO = m.G0
	r = aO - 16
	m.G0 = r
	aP = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aP != 19571784 {
		goto L
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[130]))
	aS = Fn3702(m, aR, 16836346, 1)
	a = m.M
	if aS != 0 {
		o = aQ
		goto d
	}
L:
	n = Fn509(m, l)
	a = m.M
	if n != 0 {
		goto M
	}
	o = 0
d:
	m.G0 = r + 16
	if o == 0 {
		c = i
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = aY
	goto b
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(N+132)))
	O = base.B2i32(aJ != 0)
	goto s
u:
	R = Q + 1
	goto v
M:
	aT = Fn1789(m, n, r+12)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto l
	}
	Fn2323(m, n)
	a = m.M
l:
	U = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if !(U < 1) {
		aU = 0
		aV = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aV, 16866506)
		a = m.M
		o = aU
		goto d
	}
	if !(-1 < U) {
		aW = 0
		aX = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aX, 16866737)
		a = m.M
		o = aW
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aT
	o = 1
	goto d
w:
	V = -1
	goto x
y:
	W = -1
	goto z
B:
	a5 = Fn9285(m, Z, Y)
	a = m.M
	aa = a5
	goto C
D:
	a6 = *(*int32)(unsafe.Add(a, _consts[131]))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+148)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+84)))
	a9 = Fn4495(m, a6, a7, a8)
	a = m.M
	x = a9
	goto j
}
func Fn7464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aC, b, aD, Q, aE, aF, h, R, i, j, aG, aH, aI, aJ, t int32
	var aK, aL, aM, e, S, aN, T, aO, U, D, V, W, aP, u, aQ, aR int32
	var aS, v, X, aT, Y, aU, Z, E, k, aV, aa, aW, ab, aX, aY, aZ int32
	var ac, ad, ae, a0, a1, w, a2, a3, a4, a5, l, a6, af, ag, ah, a7 int32
	var a8, a9, ba, n, bb, o, f, ai, x, bc, aj, bd, ak, F, be, bf int32
	var G, bg, bh, bi, p, al, bj, bk, q, H, am, bl, bm, bn, bo, bp int32
	var bq, I, J, br, K, an, ao, bs, bt, r, ap, bu, bv, s, L, aq int32
	var bw, bx, by, bz, bA, bB, N, c, y, bC, bD, bE, bF, bG, g, bH int32
	var ar, bI, z, O, as, bJ, bK, bL, A, at, au, bM, av, bN, aw, ax int32
	var bO, d, bP, B, ay, az, C, aA, aB int32
	var bQ, bR, bS, bT, bU, bV, bW int64
	_, _, _, _, _ = aE, a0, bE, bF, bL
	P = 0
	aC = m.G0
	b = aC - 144
	m.G0 = b
	if l3 == P {
		Q = P
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	Q = aD
t:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	bQ = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bR
	bS = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	bT = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -2
	if l3 != 0 {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	if l2&-2 == 2 {
		i = l1
		goto u
	}
i:
	h = 0
	R = Fn4625(m, l1, l2, h, l3, 19892812, 2, 3, h, h, b+128)
	a = m.M
	if R == h {
		d = h
		goto a
	}
	i = R
u:
	j = 0
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = Fn7433(m, aG, b+64)
	a = m.M
	if aH == j {
		d = j
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aJ = m.G0
	t = aJ - 16
	m.G0 = t
	aK = Fn1789(m, aI, t+12)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aL == 0 {
		e = aK
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aM, 16788227)
	a = m.M
	e = -1
v:
	m.G0 = t + 16
	if e != -1 {
		goto w
	}
	S = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(aN+88)))
	if T == S {
		U = S
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = aO
x:
	if U != 0 {
		d = j
		goto a
	}
w:
	D = -2
	V = Q + l2
	if V == 2 {
		o = 511
		f = D
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if W != 0 {
		goto y
	}
	E = 511
z:
	k = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if k == 19619644 {
		o = E
		f = D
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(aV+48)))
	if aa != 0 {
		goto A
	}
	ab = 0
B:
	if ab != 0 {
		goto C
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[5]))
	aZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	ad = Fn9547(m, ac, 46)
	a = m.M
	if ad != 0 {
		goto D
	}
	ae = ac
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	a0 = Fn4454(m, aY, 16826114, b+48)
	a = m.M
	d = aX
a:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2582(m, bP)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	if az != 0 {
		goto f
	}
	Fn2323(m, B)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if C == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		goto g
	}
	Fn2323(m, C)
	a = m.M
g:
	m.G0 = b + 144
	return d
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bc = 0
	aj = b + 32
	bd = m.G0
	ak = 16
	F = bd - ak
	m.G0 = F
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aj
	bf = Fn5582(m, be, 16865454, 16873796, aj)
	a = m.M
	m.G0 = F + ak
	if bf < 0 {
		goto b
	}
	if f == -2 {
		goto j
	}
F:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if f == -2 {
		goto G
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bg != 47 {
		goto H
	}
G:
	bh = Fn9273(m, x, e, 0)
	a = m.M
	p = bh
I:
	if G != 0 {
		goto J
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aP = m.G0
	u = aP - 16
	m.G0 = u
	aQ = Fn1789(m, W, u+12)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aR == 0 {
		v = aQ
		goto K
	}
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aS, 16788227)
	a = m.M
	v = -1
K:
	m.G0 = u + 16
	if v != -1 {
		goto L
	}
	X = 0
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(aT+88)))
	if Y == X {
		Z = X
		goto M
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aU
M:
	if Z != 0 {
		d = j
		goto a
	}
L:
	if V == 3 {
		o = v
		f = D
		goto c
	}
	E = v
	goto z
C:
	a1 = m.G0
	w = a1 - 16
	m.G0 = w
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 19571784 {
		goto N
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[130]))
	a5 = Fn3702(m, a4, 16836346, 1)
	a = m.M
	if a5 != 0 {
		n = a3
		goto d
	}
N:
	l = Fn509(m, k)
	a = m.M
	if l != 0 {
		goto O
	}
	n = 0
d:
	m.G0 = w + 16
	if n == 0 {
		d = j
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o = E
	f = bb
	goto c
A:
	aW = *(*int32)(unsafe.Add(a, uint32(aa+132)))
	ab = base.B2i32(aW != 0)
	goto B
D:
	ae = ad + 1
	goto E
O:
	a6 = Fn1789(m, l, w+12)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto k
	}
	Fn2323(m, l)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if !(ah < 1) {
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, a8, 16866506)
		a = m.M
		n = a7
		goto d
	}
	if !(-1 < ah) {
		a9 = 0
		ba = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ba, 16866737)
		a = m.M
		n = a9
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+60))) = a6
	n = 1
	goto d
l:
	bO = Fn1784(m, ax)
	a = m.M
	d = bO
	goto a
b:
	au = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*int32)(unsafe.Add(a, uint32(bM+88)))
	if av == au {
		aw = au
		goto P
	}
	bN = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = bN
P:
	if aw != 0 {
		d = bc
		goto a
	}
	ax = -1
	goto l
e:
	if y == 0 {
		goto Q
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[131]))
	bE = Fn4495(m, bD, ai, bC)
	a = m.M
	goto b
j:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	br = m.G0
	K = br - 16
	m.G0 = K
	an = Fn9258(m, x, K+12, 19949976, 19949980, 1)
	a = m.M
	ao = -1
	if an != ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 44
	r = ao
S:
	m.G0 = K + 16
	if J != 0 {
		goto T
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bi = Fn9234(m, f, x, e)
	a = m.M
	p = bi
	goto I
U:
	al = int32(uint32(p) >> 31)
	if -1 < p {
		c = p
		y = al
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, _consts[39]))
	if bj != 27 {
		c = p
		y = al
		goto e
	}
	bk = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	H = q + 12
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if am&16 == bk {
		goto V
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bl & -17
	Fn4587(m, q)
	a = m.M
V:
	if am&8 == 0 {
		goto m
	}
	bm = Fn4669(m, q)
	a = m.M
	if 0 <= bm {
		goto m
	}
	I = -1
n:
	if I == 0 {
		goto F
	}
	goto b
J:
	Fn5299(m, G)
	a = m.M
	goto U
m:
	bn = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bo = Fn5362(m)
	a = m.M
	if bo == 0 {
		goto o
	}
	bp = Fn5336(m)
	a = m.M
	if bn != bp {
		goto o
	}
	bq = Fn7546(m, q)
	a = m.M
	if !(0 <= bq) {
		I = -1
		goto n
	}
o:
	I = 0
	goto n
R:
	bs = *(*int32)(unsafe.Add(a, _consts[156]))
	bt = Fn9234(m, an, bs, e)
	a = m.M
	r = bt
	goto S
W:
	ap = int32(uint32(r) >> 31)
	if -1 < r {
		c = r
		y = ap
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, _consts[39]))
	if bu != 27 {
		c = r
		y = ap
		goto e
	}
	bv = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	L = s + 12
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if aq&16 == bv {
		goto X
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bw & -17
	Fn4587(m, s)
	a = m.M
X:
	if aq&8 == 0 {
		goto p
	}
	bx = Fn4669(m, s)
	a = m.M
	if 0 <= bx {
		goto p
	}
	N = -1
q:
	if N == 0 {
		goto j
	}
	goto b
T:
	Fn5299(m, J)
	a = m.M
	goto W
p:
	by = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bz = Fn5362(m)
	a = m.M
	if bz == 0 {
		goto r
	}
	bA = Fn5336(m)
	a = m.M
	if by != bA {
		goto r
	}
	bB = Fn7546(m, s)
	a = m.M
	if !(0 <= bB) {
		N = -1
		goto q
	}
r:
	N = 0
	goto q
Q:
	bF = 19851616
	bG = m.G0
	g = bG - 32
	m.G0 = g
	bH = *(*int32)(unsafe.Add(a, _consts[157]))
	if bH != -1 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = Fn9165(m, c, 1, g+16)
	a = m.M
	if ar == -1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[157])) = ar & 1
Y:
	bI = *(*int32)(unsafe.Add(a, _consts[157]))
	if bI != 0 {
		A = 0
		goto h
	}
	z = 0
	O = Fn9165(m, c, 1, z)
	a = m.M
	if O < z {
		goto s
	}
	as = O | 1
	if as == O {
		A = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	bJ = Fn9165(m, c, 2, g)
	a = m.M
	if -1 < bJ {
		A = z
		goto h
	}
s:
	bK = *(*int32)(unsafe.Add(a, _consts[131]))
	bL = Fn4497(m, bK)
	a = m.M
	A = -1
h:
	m.G0 = g + 32
	if -1 < A {
		goto Z
	}
	Fn9293(m)
	a = m.M
	at = Fn9197(m, c)
	a = m.M
	if at != 0 {
		goto aa
	}
ab:
	goto b
Z:
	if c != -1 {
		ax = c
		goto l
	}
	goto b
aa:
	*(*int32)(unsafe.Add(a, _consts[39])) = at
	goto ab
}
func Fn7503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, b, N, O, P, i, Q, o, f, t, u, v, j, R, S, w int32
	var h, x, T, y, p, U, V, W, X, c, k, q, Y, z, Z, A int32
	var r, B, aa, s, C, ab, ac, ad, D, ae, l, af, ag, ah, E, F int32
	var ai, d, e, aj, G, H, I, n, J, K int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD, aE, g int64
	_, _ = O, ah
	L = m.G0
	b = L - 80
	m.G0 = b
	if l3 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	ak = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	o = N
d:
	f = 0
	t = Fn4625(m, l1, l2, f, l3, 19893552, f, 1, f, f, b+76)
	a = m.M
	if t == f {
		d = f
		e = f
		goto a
	}
	u = t
	v = o
g:
	j = 0
	if l2 == j-v {
		h = j
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	S = Fn7433(m, R, b+16)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S != 0 {
		h = w
		goto e
	}
	d = w
	e = 0
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	Fn2582(m, aj)
	a = m.M
	if d == G {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto c
	}
	Fn2323(m, n)
	a = m.M
c:
	m.G0 = b + 80
	return e
f:
	i = 0
	Q = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	ar = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	if l1 == i {
		o = i
		goto d
	}
	if uint32(l2) < 2 {
		u = l1
		v = i
		goto g
	}
	o = i
	goto d
e:
	if h != 0 {
		goto h
	}
	x = 19619644
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	T = m.G0
	y = 16
	p = T - y
	m.G0 = p
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	V = Fn5582(m, U, 16840289, 16963679, b)
	a = m.M
	m.G0 = p + y
	if V < 0 {
		d = h
		e = j
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = *(*int32)(unsafe.Add(a, uint32(W+8)))
	c = Fn2328(m, X)
	a = m.M
	if c == 0 {
		d = h
		e = j
		goto a
	}
	k = 0
	q = c + 68
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	Y = 256
	*(*uint16)(unsafe.Add(a, uint32(c+72))) = uint16(Y)
	ay = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c+8))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = aB
	z = c + 40
	aC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(z))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c+48))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c+56))) = aE
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c+64))) = Z
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, _consts[39])) = k
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, r)
	a = m.M
	if A != 0 {
		goto j
	}
	B = 17002941
k:
	aa = m.G0
	s = aa - 16
	m.G0 = s
	C = Fn9258(m, B, s+12, 19949976, 19949980, 1)
	a = m.M
	if C != -1 {
		goto l
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = 44
	D = ab
m:
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	if r != 0 {
		goto n
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = h
	goto i
j:
	B = A
	goto k
l:
	ac = *(*int32)(unsafe.Add(a, _consts[156]))
	ad = Fn9239(m, C, ac)
	a = m.M
	D = ad
	goto m
o:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if ae != 0 {
		goto p
	}
	l = 0
	af = *(*int32)(unsafe.Add(a, _consts[131]))
	ag = *(*int32)(unsafe.Add(a, uint32(c+60)))
	ah = Fn4495(m, af, ag, l)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E <= 1073741823 {
		goto q
	}
	d = l
	e = 0
	goto a
n:
	Fn5299(m, r)
	a = m.M
	goto o
p:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(c+73))) = uint8(ai)
	d = k
	e = c
	goto a
q:
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		d = l
		e = 0
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = l
	e = 0
	goto a
}
func Fn7551(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, f, h, b, n, o, c, p, i, j, d, k, l, e int32
	_, _ = n, o
	g = Fn1785(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[166])) = g
	f = -1
	if g == 0 {
		e = f
		goto a
	}
	h = Fn1785(m, 1914)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[167])) = h
	if h == 0 {
		e = f
		goto a
	}
	b = 0
	*(*int32)(unsafe.Add(a, _consts[168])) = b
	*(*int32)(unsafe.Add(a, _consts[169])) = b
	*(*int32)(unsafe.Add(a, _consts[170])) = b
	*(*int32)(unsafe.Add(a, _consts[171])) = b
	*(*int32)(unsafe.Add(a, _consts[172])) = b
	*(*int32)(unsafe.Add(a, _consts[173])) = b
	*(*int32)(unsafe.Add(a, _consts[174])) = b
	*(*int32)(unsafe.Add(a, _consts[175])) = b
	*(*int32)(unsafe.Add(a, _consts[176])) = b
	*(*int32)(unsafe.Add(a, _consts[177])) = b
	*(*int32)(unsafe.Add(a, _consts[178])) = b
	*(*int32)(unsafe.Add(a, _consts[179])) = b
	*(*int32)(unsafe.Add(a, _consts[180])) = b
	*(*int32)(unsafe.Add(a, _consts[181])) = b
	*(*int32)(unsafe.Add(a, _consts[182])) = b
	*(*int32)(unsafe.Add(a, _consts[183])) = b
	*(*int32)(unsafe.Add(a, _consts[184])) = b
	*(*int32)(unsafe.Add(a, _consts[185])) = b
	*(*int32)(unsafe.Add(a, _consts[186])) = b
	*(*int32)(unsafe.Add(a, _consts[187])) = b
	*(*int32)(unsafe.Add(a, _consts[188])) = b
	*(*int32)(unsafe.Add(a, _consts[189])) = b
	*(*int32)(unsafe.Add(a, _consts[190])) = b
	*(*int32)(unsafe.Add(a, _consts[191])) = b
	*(*int32)(unsafe.Add(a, _consts[192])) = b
	*(*int32)(unsafe.Add(a, _consts[193])) = b
	*(*int32)(unsafe.Add(a, _consts[194])) = b
	*(*int32)(unsafe.Add(a, _consts[195])) = b
	*(*int32)(unsafe.Add(a, _consts[196])) = b
	*(*int32)(unsafe.Add(a, _consts[197])) = b
	*(*int32)(unsafe.Add(a, _consts[198])) = b
	*(*int32)(unsafe.Add(a, _consts[199])) = b
	*(*int32)(unsafe.Add(a, _consts[200])) = b
	*(*int32)(unsafe.Add(a, _consts[201])) = b
	*(*int32)(unsafe.Add(a, _consts[202])) = b
	*(*int32)(unsafe.Add(a, _consts[203])) = b
	*(*int32)(unsafe.Add(a, _consts[204])) = b
	*(*int32)(unsafe.Add(a, _consts[205])) = b
	*(*int32)(unsafe.Add(a, _consts[206])) = b
	*(*int32)(unsafe.Add(a, _consts[207])) = b
	*(*int32)(unsafe.Add(a, _consts[208])) = b
	*(*int32)(unsafe.Add(a, _consts[209])) = b
	*(*int32)(unsafe.Add(a, _consts[210])) = b
	*(*int32)(unsafe.Add(a, _consts[211])) = b
	*(*int32)(unsafe.Add(a, _consts[212])) = b
	*(*int32)(unsafe.Add(a, _consts[213])) = b
	*(*int32)(unsafe.Add(a, _consts[214])) = b
	*(*int32)(unsafe.Add(a, _consts[215])) = b
	*(*int32)(unsafe.Add(a, _consts[216])) = b
	*(*int32)(unsafe.Add(a, _consts[217])) = b
	*(*int32)(unsafe.Add(a, _consts[218])) = b
	*(*int32)(unsafe.Add(a, _consts[219])) = b
	*(*int32)(unsafe.Add(a, _consts[220])) = b
	*(*int32)(unsafe.Add(a, _consts[221])) = b
	*(*int32)(unsafe.Add(a, _consts[222])) = b
	*(*int32)(unsafe.Add(a, _consts[223])) = b
	*(*int32)(unsafe.Add(a, _consts[224])) = b
	*(*int32)(unsafe.Add(a, _consts[225])) = b
	*(*int32)(unsafe.Add(a, _consts[226])) = b
	*(*int32)(unsafe.Add(a, _consts[227])) = b
	*(*int32)(unsafe.Add(a, _consts[228])) = b
	*(*int32)(unsafe.Add(a, _consts[229])) = b
	*(*int32)(unsafe.Add(a, _consts[230])) = b
	*(*int32)(unsafe.Add(a, _consts[231])) = b
	if l0 == b {
		goto b
	}
	n = Fn8689(m, 13, 1914)
	a = m.M
	o = Fn8689(m, 25, 1914)
	a = m.M
	c = Fn3310(m, 16870343)
	a = m.M
	if c != 0 {
		goto d
	}
	d = 0
e:
	if d == 0 {
		e = f
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	e = 0
a:
	return e
d:
	p = Fn4799(m, c)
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
	Fn2323(m, c)
	a = m.M
c:
	d = p
	goto e
}
func Fn7588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, D, u, v, E, F, G, w, H, aV, I, x, y, aW, aX, aY int32
	var J, K, aZ, a0, z, L, a1, h, N, d, O, a2, P, a3, a4, Q int32
	var a5, a6, R, S, a7, a8, T, a9, ba, U, V, c, W, X, bb, bc int32
	var A, Y, bd, i, Z, e, aa, be, ab, bf, bg, ac, bh, bi, ad, ae int32
	var bj, bk, af, bl, bm, ag, ah, f, B, ai, j, aj, k, ak, al, bn int32
	var bo, C, am, bp, l, an, g, ao, bq, ap, br, bs, aq, bt, bu, ar int32
	var as, bv, bw, at, bx, by, au, av, b, aw, bz, bA, bB, ax, ay, az int32
	var s, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, bC, n int32
	var o, p, aN, aO, aP, aQ, aR, aS, r, aT, aU, q int32
	_, _, _, _, _, _ = a6, ba, bi, bm, bu, by
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 19900044 {
		goto w
	}
	D = 19900044
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto x
	}
	v = t
y:
	if v != D {
		goto z
	}
	y = 1
j:
	if y == 0 {
		aW = 0
		aX = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, aX, 16897175)
		a = m.M
		return aW
	}
w:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if aY != 0 {
		goto A
	}
	J = 19619644
	if l0 != J {
		goto k
	}
	z = J
B:
	L = 16793667
	a1 = m.G0
	h = a1 - 48
	m.G0 = h
	N = 19619644
	if z == N {
		c = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l1
	d = Fn913(m, z, L, 16963679, h+32)
	a = m.M
	if d != 19619644 {
		goto C
	}
	c = d
a:
	m.G0 = h + 48
	if c != 0 {
		goto D
	}
	return 0
f:
	y = x
	goto j
x:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if G < 1 {
		x = F
		goto f
	}
	w = u + 16
	H = G
E:
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if aV == D {
		goto F
	}
	I = H + -1
	if I == 0 {
		x = F
		goto f
	}
	w = w + 4
	H = I
	goto E
G:
	x = 0
	goto f
z:
	E = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if E != 0 {
		v = E
		goto y
	}
	goto G
F:
	y = 1
	goto j
k:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a0, 16882136)
	a = m.M
	return aZ
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if K == l0 {
		z = K
		goto B
	}
	goto k
D:
	W = 19619644
	if c != W {
		goto H
	}
	X = 0
	aG = 16928022
	aH = X
	aI = X
I:
	aJ = aG
	aK = 0
	aL = aH
	aM = aI
J:
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bC, aJ)
	a = m.M
	n = aK
	o = aL
	p = aM
d:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	if p == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto g
	}
	Fn2323(m, p)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto h
	}
	Fn2323(m, n)
	a = m.M
h:
	r = 0
	if o == r {
		q = r
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		q = r
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		q = r
		goto e
	}
	Fn2323(m, o)
	a = m.M
	q = r
e:
	return q
C:
	if d == 0 {
		c = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if O == 19897088 {
		goto K
	}
	a2 = Fn2866(m, O, 19897088)
	a = m.M
	if a2 == 0 {
		goto L
	}
K:
	P = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if P != -1 {
		goto M
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if a3 == 0 {
		goto N
	}
	c = d
	goto a
m:
	Fn2323(m, d)
	a = m.M
	c = 0
	goto a
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = a8
	T = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
	ba = Fn4454(m, a9, 17024634, h+16)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		c = T
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		c = T
		goto a
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	Q = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = Fn4454(m, a5, 16958723, h)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		c = Q
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S == 0 {
		goto m
	}
	c = Q
	goto a
M:
	if uint32(P+-1) <= 4294967293 {
		goto n
	}
	c = d
	goto a
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if a4 < 1 {
		goto n
	}
	c = d
	goto a
H:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if bb == 0 {
		A = W
		goto O
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	A = bc
O:
	Y = 16785627
	bd = m.G0
	i = bd - 48
	m.G0 = i
	Z = 19619644
	if A == Z {
		f = Z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = l1
	e = Fn913(m, A, Y, 16963679, i+32)
	a = m.M
	if e != 19619644 {
		goto P
	}
	f = e
b:
	m.G0 = i + 48
	if f == 0 {
		B = 0
		n = B
		o = B
		p = B
		goto d
	}
	ai = 19619644
	if f != ai {
		goto Q
	}
	aG = 16927982
	aH = 0
	aI = ai
	goto I
P:
	if e == 0 {
		f = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aa == 19897088 {
		goto R
	}
	be = Fn2866(m, aa, 19897088)
	a = m.M
	if be == 0 {
		goto S
	}
R:
	ab = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ab != -1 {
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bf == 0 {
		goto U
	}
	f = e
	goto b
o:
	Fn2323(m, e)
	a = m.M
	f = 0
	goto b
S:
	bj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bk
	af = 0
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	bm = Fn4454(m, bl, 17024634, i+16)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		f = af
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		f = af
		goto b
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	ac = 0
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	bi = Fn4454(m, bh, 16958723, i)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		f = ac
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae == 0 {
		goto o
	}
	f = ac
	goto b
T:
	if uint32(ab+-1) <= 4294967293 {
		goto p
	}
	f = e
	goto b
U:
	bg = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if bg < 1 {
		goto p
	}
	f = e
	goto b
Q:
	j = Fn7590(m, c, f)
	a = m.M
	if j == 0 {
		aj = 0
		n = aj
		o = aj
		p = f
		goto d
	}
	k = Fn7591(m, l1, j, 1)
	a = m.M
	if k == 0 {
		n = j
		o = 0
		p = f
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto q
	}
	Fn2323(m, f)
	a = m.M
q:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if bn != 0 {
		goto V
	}
	C = 19619644
W:
	am = 16785627
	bp = m.G0
	l = bp - 48
	m.G0 = l
	an = 19619644
	if C == an {
		b = an
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = k
	g = Fn913(m, C, am, 16963679, l+32)
	a = m.M
	if g != 19619644 {
		goto X
	}
	b = g
c:
	m.G0 = l + 48
	if b != 0 {
		goto Y
	}
	n = j
	o = k
	p = 0
	goto d
V:
	bo = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	C = bo
	goto W
Y:
	aw = 19619644
	if b != aw {
		goto Z
	}
	aJ = 16786324
	aK = j
	aL = k
	aM = aw
	goto J
X:
	if g == 0 {
		b = g
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ao == 19897088 {
		goto aa
	}
	bq = Fn2866(m, ao, 19897088)
	a = m.M
	if bq == 0 {
		goto ab
	}
aa:
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap != -1 {
		goto ac
	}
	br = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if br == 0 {
		goto ad
	}
	b = g
	goto c
r:
	Fn2323(m, g)
	a = m.M
	b = 0
	goto c
ab:
	bv = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bw
	at = 0
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	by = Fn4454(m, bx, 17024634, l+16)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		b = at
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		b = at
		goto c
	}
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	aq = 0
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	bu = Fn4454(m, bt, 16958723, l)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		b = aq
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as == 0 {
		goto r
	}
	b = aq
	goto c
ac:
	if uint32(ap+-1) <= 4294967293 {
		goto s
	}
	b = g
	goto c
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if bs < 1 {
		goto s
	}
	b = g
	goto c
Z:
	bz = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bz != 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bA != 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if bB != 0 {
		goto i
	}
	s = k
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto t
	}
	Fn2323(m, j)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		goto u
	}
	Fn2323(m, b)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		q = s
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		q = s
		goto e
	}
	Fn2323(m, c)
	a = m.M
	return s
i:
	ax = Fn7591(m, k, b, 1)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto v
	}
	Fn2323(m, k)
	a = m.M
v:
	if ax != 0 {
		s = ax
		goto ae
	}
	n = j
	o = 0
	p = b
	goto d
}
func Fn7663(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, an, ao, z, ap, aq, ar, as, at, au, av, A, aw, B, C, f int32
	var ax, ay, q, D, r, az, e, c, E, aA, F, aB, aC, G, aD, aE int32
	var H, I, aF, aG, J, aH, aI, K, L, b, N, O, s, P, k, Q int32
	var R, aJ, aK, aL, S, aM, T, aN, aO, l, U, V, W, X, h, t int32
	var Y, Z, aa, ab, u, v, aP, ac, aQ, g, i, j, ad, ae, af, w int32
	var ag, ah, x, ai, n, aj, ak, al, am, o, p, d int32
	_, _ = aE, aI
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if y != -1 {
		d = y
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	if an == 0 {
		goto j
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	z = 16
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0+z))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if au != 0 {
		goto k
	}
	A = 19619644
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = Fn7583(m, at, as, ar, ao<<8|ap<<(uint(z)%32)|aq, A, 0, aw)
	a = m.M
	if B != 0 {
		f = B
		goto c
	}
	return -1
a:
	return d
c:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	if ax == 0 {
		q = 19619644
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+20)))
	q = ay
m:
	D = 16793667
	r = 19619644
	az = m.G0
	e = az - 48
	m.G0 = e
	if q == r {
		b = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	c = Fn913(m, q, D, 16963679, e+32)
	a = m.M
	if c != 19619644 {
		goto n
	}
	b = c
b:
	m.G0 = e + 48
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	s = -1
	if b == 0 {
		d = s
		goto a
	}
	P = l0 + 13
	if b != 19619644 {
		goto o
	}
	k = Fn5202(m, P, 6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	Q = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < Q {
		d = k
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, _consts[64])) = R
	if R != 0 {
		d = k
		goto a
	}
	o = k
	p = 19619644
d:
	Fn2323(m, p)
	a = m.M
	d = o
	goto a
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < C {
		f = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + 1
	f = l0
	goto c
k:
	av = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	A = av
	goto l
n:
	if c == 0 {
		b = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if E == 19897088 {
		goto p
	}
	aA = Fn2866(m, E, 19897088)
	a = m.M
	if aA == 0 {
		goto q
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if F != -1 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if aB == 0 {
		goto s
	}
	b = c
	goto b
f:
	Fn2323(m, c)
	a = m.M
	b = 0
	goto b
q:
	aF = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aG
	J = 0
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	aI = Fn4454(m, aH, 17024634, e+16)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		b = J
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		b = J
		goto b
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	G = 0
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = Fn4454(m, aD, 16958723, e)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		b = G
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		goto f
	}
	b = G
	goto b
r:
	if uint32(F+-1) <= 4294967293 {
		goto g
	}
	b = c
	goto b
s:
	aC = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aC < 1 {
		goto g
	}
	b = c
	goto b
o:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	S = aJ*60 + aK*3600 + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	T = 16
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+T))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	l = aM<<8 | aN<<(uint(T)%32) | aO
	if uint32(l) < 1000000 {
		h = S
		t = l
		goto t
	}
	U = 1000000
	V = base.I32_div_u_s(l, U)
	W = V*-1000000 + l
	X = W >> 31
	h = V + S + X
	t = X&U + W
t:
	if 86400 <= uint32(h) {
		goto u
	}
	u = h
	v = 0
v:
	if u|t|v != 0 {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, _consts[232]))
	if aP == 19897088 {
		i = 19897396
		goto x
	}
w:
	ac = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[233]))
	g = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, 19897088, ac)
	a = m.M
	if g == ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g+20))) = t
	*(*int32)(unsafe.Add(a, uint32(g+16))) = u
	*(*int32)(unsafe.Add(a, uint32(g+12))) = v
	*(*int32)(unsafe.Add(a, uint32(g+8))) = -1
	i = g
x:
	j = Fn7590(m, i, b)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	if j != 0 {
		goto z
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		d = s
		goto a
	}
	w = -1
	ag = af + w
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag == 0 {
		o = w
		p = b
		goto d
	}
	d = w
	goto a
u:
	Y = 86400
	Z = base.I32_div_u_s(h, Y)
	aa = Z*-86400 + h
	ab = aa >> 31
	u = ab&Y + aa
	v = ab + Z
	goto v
z:
	n = Fn2347(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto i
	}
	Fn2323(m, j)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		d = n
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		d = n
		goto a
	}
	o = n
	p = b
	goto d
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		d = s
		goto a
	}
	x = -1
	ai = ah + x
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai == 0 {
		o = x
		p = b
		goto d
	}
	d = x
	goto a
}
func Fn7894(m *base.Module, l0 int32) int32 {
	a := m.M
	var aq, e, d, c, u, ar, E, F, as, at, au, av, G, z, aw, A int32
	var ax, H, I, ay, x, J, az, aA, K, aB, aC, L, aD, aE, aF, aG int32
	var v, N, aH, y, O, aI, aJ, P, aK, aL, Q, aM, aN, aO, aP, w int32
	var B, f, aQ, aR, aS, aT, R, C, g, aU, aV, aW, aX, S, D, h int32
	var aY, aZ, a0, a1, T, a2, U, i, a3, a4, a5, a6, V, a7, W, j int32
	var a8, a9, ba, bb, X, bc, Y, k, bd, be, bf, bg, Z, bh, aa, l int32
	var bi, bj, bk, bl, ab, bm, ac, n, bn, bo, bp, bq, ad, br, ae, o int32
	var bs, bt, bu, bv, af, bw, ag, p, bx, by, bz, bA, ah, bB, ai, q int32
	var bC, bD, bE, bF, aj, bG, ak, r, bH, bI, bJ, bK, al, bL, am, s int32
	var bM, bN, bO, bP, an, bQ, ao, t, bR, bS, bT, bU, ap, b int32
	_, _, _ = as, aF, aO
	aq = m.G0
	e = aq - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = -1
	u = Fn1784(m, 131072)
	a = m.M
	ar = Fn5134(m, l0, 16969390, u)
	a = m.M
	if u == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	if F != 0 {
		goto d
	}
	Fn2323(m, u)
	a = m.M
d:
	if ar < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16861304
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = at
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	av = m.G0
	G = 16
	z = av - G
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	A = Fn910(m, aw, 19638356, 16777602, e)
	a = m.M
	m.G0 = z + G
	*(*int32)(unsafe.Add(a, uint32(d+4))) = A
	if A == 0 {
		b = c
		goto a
	}
	ax = Fn2354(m, A, 16943095, 19714412)
	a = m.M
	if ax < 0 {
		b = c
		goto a
	}
	H = 4
	I = *(*int32)(unsafe.Add(a, uint32(d+H)))
	ay = m.G0
	x = ay - 16
	m.G0 = x
	J = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	if J == 19619052 {
		goto e
	}
	az = Fn2866(m, J, 19619052)
	a = m.M
	if az != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aA, 16899825)
	a = m.M
	v = -1
b:
	m.G0 = x + 16
	if v < 0 {
		b = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[234]))
	aH = m.G0
	y = aH - 16
	m.G0 = y
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if O == 19619052 {
		goto f
	}
	aI = Fn2866(m, O, 19619052)
	a = m.M
	if aI != 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aJ, 16899825)
	a = m.M
	w = -1
c:
	m.G0 = y + 16
	if w < 0 {
		b = c
		goto a
	}
	B = 0
	f = Fn2882(m, B, 19909936, B, l0, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = f
	if f == 0 {
		b = c
		goto a
	}
	aQ = Fn2836(m, f)
	a = m.M
	if aQ != 0 {
		goto g
	}
	aR = Fn2928(m, f)
	a = m.M
	if 0 <= aR {
		goto g
	}
	R = -1
u:
	if R < 0 {
		b = c
		goto a
	}
	C = 0
	g = Fn2882(m, C, 19906440, C, l0, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+40))) = g
	if g == 0 {
		b = c
		goto a
	}
	aU = Fn2836(m, g)
	a = m.M
	if aU != 0 {
		goto h
	}
	aV = Fn2928(m, g)
	a = m.M
	if 0 <= aV {
		goto h
	}
	S = -1
v:
	if S < 0 {
		b = c
		goto a
	}
	D = 0
	h = Fn2882(m, D, 19904744, D, l0, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = h
	if h == 0 {
		b = c
		goto a
	}
	aY = Fn2836(m, h)
	a = m.M
	if aY != 0 {
		goto i
	}
	aZ = Fn2928(m, h)
	a = m.M
	if 0 <= aZ {
		goto i
	}
	T = -1
w:
	if T < 0 {
		b = c
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	U = 0
	i = Fn2882(m, U, 19909840, U, l0, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+56))) = i
	if i == 0 {
		b = c
		goto a
	}
	a3 = Fn2836(m, i)
	a = m.M
	if a3 != 0 {
		goto j
	}
	a4 = Fn2928(m, i)
	a = m.M
	if 0 <= a4 {
		goto j
	}
	V = -1
x:
	if V < 0 {
		b = c
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	W = 0
	j = Fn2882(m, W, 19907016, W, l0, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+20))) = j
	if j == 0 {
		b = c
		goto a
	}
	a8 = Fn2836(m, j)
	a = m.M
	if a8 != 0 {
		goto k
	}
	a9 = Fn2928(m, j)
	a = m.M
	if 0 <= a9 {
		goto k
	}
	X = -1
y:
	if X < 0 {
		b = c
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Y = 0
	k = Fn2882(m, Y, 19904792, Y, l0, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+16))) = k
	if k == 0 {
		b = c
		goto a
	}
	bd = Fn2836(m, k)
	a = m.M
	if bd != 0 {
		goto l
	}
	be = Fn2928(m, k)
	a = m.M
	if 0 <= be {
		goto l
	}
	Z = -1
z:
	if Z < 0 {
		b = c
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aa = 0
	l = Fn2882(m, aa, 19906368, aa, l0, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+44))) = l
	if l == 0 {
		b = c
		goto a
	}
	bi = Fn2836(m, l)
	a = m.M
	if bi != 0 {
		goto m
	}
	bj = Fn2928(m, l)
	a = m.M
	if 0 <= bj {
		goto m
	}
	ab = -1
A:
	if ab < 0 {
		b = c
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ac = 0
	n = Fn2882(m, ac, 19907232, ac, l0, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+36))) = n
	if n == 0 {
		b = c
		goto a
	}
	bn = Fn2836(m, n)
	a = m.M
	if bn != 0 {
		goto n
	}
	bo = Fn2928(m, n)
	a = m.M
	if 0 <= bo {
		goto n
	}
	ad = -1
B:
	if ad < 0 {
		b = c
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ae = 0
	o = Fn2882(m, ae, 19907128, ae, l0, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+32))) = o
	if o == 0 {
		b = c
		goto a
	}
	bs = Fn2836(m, o)
	a = m.M
	if bs != 0 {
		goto o
	}
	bt = Fn2928(m, o)
	a = m.M
	if 0 <= bt {
		goto o
	}
	af = -1
C:
	if af < 0 {
		b = c
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ag = 0
	p = Fn2882(m, ag, 19907336, ag, l0, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+24))) = p
	if p == 0 {
		b = c
		goto a
	}
	bx = Fn2836(m, p)
	a = m.M
	if bx != 0 {
		goto p
	}
	by = Fn2928(m, p)
	a = m.M
	if 0 <= by {
		goto p
	}
	ah = -1
D:
	if ah < 0 {
		b = c
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ai = 0
	q = Fn2882(m, ai, 19907448, ai, l0, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+28))) = q
	if q == 0 {
		b = c
		goto a
	}
	bC = Fn2836(m, q)
	a = m.M
	if bC != 0 {
		goto q
	}
	bD = Fn2928(m, q)
	a = m.M
	if 0 <= bD {
		goto q
	}
	aj = -1
E:
	if aj < 0 {
		b = c
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ak = 0
	r = Fn2882(m, ak, 19905528, ak, l0, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+48))) = r
	if r == 0 {
		b = c
		goto a
	}
	bH = Fn2836(m, r)
	a = m.M
	if bH != 0 {
		goto r
	}
	bI = Fn2928(m, r)
	a = m.M
	if 0 <= bI {
		goto r
	}
	al = -1
F:
	if al < 0 {
		b = c
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d+56)))
	am = 0
	s = Fn2882(m, am, 19911496, am, l0, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+52))) = s
	if s == 0 {
		b = c
		goto a
	}
	bM = Fn2836(m, s)
	a = m.M
	if bM != 0 {
		goto s
	}
	bN = Fn2928(m, s)
	a = m.M
	if 0 <= bN {
		goto s
	}
	an = -1
G:
	if an < 0 {
		b = c
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d+56)))
	ao = 0
	t = Fn2882(m, ao, 19910056, ao, l0, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+60))) = t
	if t == 0 {
		b = c
		goto a
	}
	bR = Fn2836(m, t)
	a = m.M
	if bR != 0 {
		goto t
	}
	bS = Fn2928(m, t)
	a = m.M
	if 0 <= bS {
		goto t
	}
	ap = -1
H:
	b = ap >> 31
a:
	m.G0 = e + 16
	return b
e:
	if I != 0 {
		goto I
	}
	K = -1
	aB = Fn4469(m)
	a = m.M
	if aB != 0 {
		v = K
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aC, 16965334)
	a = m.M
	v = K
	goto b
I:
	L = Fn2277(m, l0)
	a = m.M
	if L == 0 {
		aD = *(*int32)(unsafe.Add(a, _consts[4]))
		aE = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(x))) = aE
		aF = Fn4454(m, aD, 16940840, x)
		a = m.M
		v = -1
		goto b
	}
	aG = Fn2031(m, L, 16861304, I)
	a = m.M
	v = aG
	goto b
f:
	if N != 0 {
		goto J
	}
	P = -1
	aK = Fn4469(m)
	a = m.M
	if aK != 0 {
		w = P
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aL, 16965334)
	a = m.M
	w = P
	goto c
J:
	Q = Fn2277(m, l0)
	a = m.M
	if Q == 0 {
		aM = *(*int32)(unsafe.Add(a, _consts[4]))
		aN = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(y))) = aN
		aO = Fn4454(m, aM, 16940840, y)
		a = m.M
		w = -1
		goto c
	}
	aP = Fn2031(m, Q, 16839753, N)
	a = m.M
	w = aP
	goto c
g:
	aS = Fn2857(m, f)
	a = m.M
	aT = Fn5134(m, l0, aS, f)
	a = m.M
	R = aT
	goto u
h:
	aW = Fn2857(m, g)
	a = m.M
	aX = Fn5134(m, l0, aW, g)
	a = m.M
	S = aX
	goto v
i:
	a0 = Fn2857(m, h)
	a = m.M
	a1 = Fn5134(m, l0, a0, h)
	a = m.M
	T = a1
	goto w
j:
	a5 = Fn2857(m, i)
	a = m.M
	a6 = Fn5134(m, l0, a5, i)
	a = m.M
	V = a6
	goto x
k:
	ba = Fn2857(m, j)
	a = m.M
	bb = Fn5134(m, l0, ba, j)
	a = m.M
	X = bb
	goto y
l:
	bf = Fn2857(m, k)
	a = m.M
	bg = Fn5134(m, l0, bf, k)
	a = m.M
	Z = bg
	goto z
m:
	bk = Fn2857(m, l)
	a = m.M
	bl = Fn5134(m, l0, bk, l)
	a = m.M
	ab = bl
	goto A
n:
	bp = Fn2857(m, n)
	a = m.M
	bq = Fn5134(m, l0, bp, n)
	a = m.M
	ad = bq
	goto B
o:
	bu = Fn2857(m, o)
	a = m.M
	bv = Fn5134(m, l0, bu, o)
	a = m.M
	af = bv
	goto C
p:
	bz = Fn2857(m, p)
	a = m.M
	bA = Fn5134(m, l0, bz, p)
	a = m.M
	ah = bA
	goto D
q:
	bE = Fn2857(m, q)
	a = m.M
	bF = Fn5134(m, l0, bE, q)
	a = m.M
	aj = bF
	goto E
r:
	bJ = Fn2857(m, r)
	a = m.M
	bK = Fn5134(m, l0, bJ, r)
	a = m.M
	al = bK
	goto F
s:
	bO = Fn2857(m, s)
	a = m.M
	bP = Fn5134(m, l0, bO, s)
	a = m.M
	an = bP
	goto G
t:
	bT = Fn2857(m, t)
	a = m.M
	bU = Fn5134(m, l0, bT, t)
	a = m.M
	ap = bU
	goto H
}
func Fn8019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, b, aN, aO, K, aP, aQ, aR, aS, e, aT, aU, aV, aW, aX, aY int32
	var aZ, L, N, O, a0, a1, P, Q, a2, R, x, a3, y, a4, a5, a6 int32
	var z, a7, a8, S, a9, ba, T, bb, bc, U, bd, A, V, be, bf, h int32
	var B, W, X, i, Y, Z, aa, bg, bh, ab, ac, o, ad, ae, af, bi int32
	var ag, p, ah, ai, aj, ak, C, al, am, D, q, bj, an, r, bk, s int32
	var t, ao, ap, u, bl, bm, bn, f, bo, bp, bq, br, bs, bt, bu, aq int32
	var ar, as, bv, bw, at, au, bx, av, E, by, F, bz, bA, bB, G, bC int32
	var bD, aw, bE, bF, ax, bG, g, bH, ay, j, az, aA, H, aB, c, bI int32
	var I, aC, v, aD, aE, aF, aG, k, aH, aI, l, d, aJ, J, w, bJ int32
	var aK, n int32
	var bK, bL, aL int64
	_, _, _, _, _, _, _, _ = aX, a0, a7, bj, bs, bv, bC, bJ
	aM = m.G0
	b = aM - 16
	m.G0 = b
	aN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < aN {
		goto q
	}
	aO = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aP == aO {
		goto r
	}
	Fn4467(m, K, 16930740)
	a = m.M
	n = 0
d:
	m.G0 = b + 16
	return n
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	bK = Fn5433(m, 0)
	a = m.M
	aR = Fn5057(m, aQ, bK, 0)
	a = m.M
	if aR != 0 {
		goto j
	}
	aS = m.G0
	e = aS - 32
	m.G0 = e
	aT = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	aU = Fn5698(m)
	a = m.M
	if aT != aU {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[70]))
	aX = Fn4454(m, aW, 16961528, e)
	a = m.M
	x = aV
k:
	m.G0 = e + 32
	if x != 0 {
		goto j
	}
	n = 0
	goto d
r:
	Fn4467(m, K, 16798682)
	a = m.M
	n = 0
	goto d
j:
	a3 = m.G0
	y = a3 - 16
	m.G0 = y
	a4 = *(*int32)(unsafe.Add(a, _consts[235]))
	if a4 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[235])) = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[236])))
	if a5 != 0 {
		goto t
	}
	a6 = 1
	*(*uint8)(unsafe.Add(a, _consts[236])) = uint8(a6)
t:
	z = 19666336
	a7 = Fn9331(m, z)
	a = m.M
	a8 = Fn9332(m, z, 19551284)
	a = m.M
	if a8 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[237])) = z
l:
	S = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = S
	m.G0 = y + 16
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = S
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if a9 == 0 {
		goto u
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if ba == 0 {
		goto v
	}
	T = 8
	bb = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+T)))
	i = int32(uint32(bc) >> 31)
f:
	Y = 0
	if i < Y {
		d = Y
		goto b
	}
	if i == 0 {
		goto w
	}
u:
	Z = 19619644
	aa = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < aa {
		d = Z
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = aa + 1
	d = Z
b:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = aJ
	J = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bJ = base.B2i32(w == 1)
	if w == 1 {
		goto x
	}
	aK = w
y:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aK)
	if w == 1 {
		goto z
	}
	Fn5083(m, J)
	a = m.M
z:
	n = d
	goto d
s:
	aY = *(*int32)(unsafe.Add(a, _consts[10]))
	aZ = Fn5246(m, aY)
	a = m.M
	L = Fn4657(m)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if aZ == 0 {
		O = 1
		a0 = Fn5715(m, N, O)
		a = m.M
		Fn4658(m, L)
		a = m.M
		x = O
		goto k
	}
	a1 = Fn5713(m, N, 1000000, 0)
	a = m.M
	Fn4658(m, L)
	a = m.M
	P = 1
	if a1 == P {
		x = P
		goto k
	}
	Q = Fn2336(m, l0)
	a = m.M
	if Q == 0 {
		R = 16979303
		goto A
	}
	a2 = Fn3381(m, Q)
	a = m.M
	R = a2
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = R
	Fn5249(m, 16778512, 16822115, e+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+28))))
	if bg == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bh == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ab == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	ac = 0
	o = Fn920(m, 19704672, b+4, -2147483646, ac)
	a = m.M
	if o == ac {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto c
	}
	Fn2323(m, o)
	a = m.M
c:
	aj = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, _consts[64])) = ak
	if ak != 0 {
		goto g
	}
	Fn2323(m, 19619644)
	a = m.M
g:
	C = 0
	al = l0 + 100
	*(*int32)(unsafe.Add(a, uint32(al))) = C
	am = l0 + 96
	D = *(*int32)(unsafe.Add(a, uint32(am)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bj = base.B2i32(q == 1)
	if q == 1 {
		goto C
	}
	an = q
D:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
	if q == 1 {
		goto E
	}
	Fn5083(m, D)
	a = m.M
E:
	r = 0
	bk = m.G0
	s = bk - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l0
	t = Fn920(m, 19712252, s+12, -2147483647, r)
	a = m.M
	if t != 0 {
		goto F
	}
	u = -1
h:
	m.G0 = s + 16
	bl = *(*int32)(unsafe.Add(a, uint32(am)))
	bL = Fn5433(m, 0)
	a = m.M
	bm = Fn5057(m, bl, bL, 0)
	a = m.M
	if bm != 0 {
		goto m
	}
	bn = m.G0
	f = bn - 32
	m.G0 = f
	bo = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	bp = Fn5698(m)
	a = m.M
	if bo != bp {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[70]))
	bs = Fn4454(m, br, 16961528, f)
	a = m.M
	E = bq
n:
	m.G0 = f + 32
	if E != 0 {
		goto m
	}
	n = 0
	goto d
v:
	U = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if U < bd {
		goto H
	}
	A = 0
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	be = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if be == A {
		goto I
	}
	Fn4467(m, V, 16930740)
	a = m.M
	d = A
	goto b
H:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Fn2349(m, bf, 19708364)
	a = m.M
	if h == 0 {
		d = U
		goto b
	}
	B = Fn2345(m, h)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		i = B
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		i = B
		goto f
	}
	Fn2323(m, h)
	a = m.M
	i = B
	goto f
I:
	Fn4467(m, V, 16798682)
	a = m.M
	d = A
	goto b
B:
	af = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = bi + 88
	p = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	if p == af {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto i
	}
	Fn2323(m, p)
	a = m.M
i:
	goto c
C:
	an = C
	goto D
F:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		u = r
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		u = r
		goto h
	}
	Fn2323(m, t)
	a = m.M
	u = r
	goto h
m:
	by = m.G0
	F = by - 16
	m.G0 = F
	bz = *(*int32)(unsafe.Add(a, _consts[235]))
	if bz != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[235])) = 1
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[236])))
	if bA != 0 {
		goto J
	}
	bB = 1
	*(*uint8)(unsafe.Add(a, _consts[236])) = uint8(bB)
J:
	G = 19666336
	bC = Fn9331(m, G)
	a = m.M
	bD = Fn9332(m, G, 19551284)
	a = m.M
	if bD != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[237])) = G
o:
	aw = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aw
	m.G0 = F + 16
	*(*int32)(unsafe.Add(a, uint32(al))) = aw
	if -1 < u {
		g = C
		goto K
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = bF + 88
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bE
	g = bG
K:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	ay = 0
	j = Fn920(m, 19708336, b+12, -2147483647, ay)
	a = m.M
	az = l0 + 48
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == ay {
		goto L
	}
	Fn2582(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
L:
	if g != 0 {
		goto M
	}
	l = j
e:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = aL
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = aL
	d = l
	goto b
G:
	bt = *(*int32)(unsafe.Add(a, _consts[10]))
	bu = Fn5246(m, bt)
	a = m.M
	aq = Fn4657(m)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if bu == 0 {
		as = 1
		bv = Fn5715(m, ar, as)
		a = m.M
		Fn4658(m, aq)
		a = m.M
		E = as
		goto n
	}
	bw = Fn5713(m, ar, 1000000, 0)
	a = m.M
	Fn4658(m, aq)
	a = m.M
	at = 1
	if bw == at {
		E = at
		goto n
	}
	au = Fn2336(m, l0)
	a = m.M
	if au == 0 {
		av = 16979303
		goto N
	}
	bx = Fn3381(m, au)
	a = m.M
	av = bx
N:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	Fn5249(m, 16778512, 16822115, f+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if g == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = H + 88
	c = *(*int32)(unsafe.Add(a, uint32(aB)))
	if c != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = g
p:
	k = 0
	if j == k {
		l = k
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		l = k
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		l = k
		goto e
	}
	Fn2323(m, j)
	a = m.M
	l = k
	goto e
a:
	goto p
O:
	bI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bI == 0 {
		goto P
	}
	I = H + 88
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = aC
	Fn1187(m, c, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = c
	if v == aC {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto a
	}
	Fn2323(m, v)
	a = m.M
	goto p
P:
	*(*int32)(unsafe.Add(a, uint32(H+88))) = g
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
	goto a
x:
	aK = aJ
	goto y
}
func Fn8092(m *base.Module, l0 int32) int32 {
	a := m.M
	var aw, c, b, ax, H, I, J, K, ay, o, g, az, aA, aB, aC, aD int32
	var i, L, aE, N, p, v, j, q, n, aF, aG, aH, aI, k, O, aJ int32
	var P, Q, R, e, aK, s, S, aL, aM, aN, aO, aP, T, U, aQ, w int32
	var x, V, y, aR, h, aS, aT, W, X, aU, z, Y, Z, aa, aV, t int32
	var ab, aW, aX, aY, aZ, ac, a0, a1, a2, a3, A, a4, a5, ad, ae, B int32
	var af, a6, ag, a7, f, ah, ai, l, a8, a9, aj, ak, u, al, am, C int32
	var ba, D, bb, bc, r, an, bd, ao, ap, E, F, aq, ar, as, at, G int32
	var au, av, d int32
	_, _ = aP, aZ
	aw = m.G0
	c = aw - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if b != 0 {
		goto n
	}
	d = 0
a:
	m.G0 = c + 16
	return d
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b+4)))
	H = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if H&134217728 == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		f = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
	f = b
c:
	*(*int64)(unsafe.Add(a, uint32(l0+76))) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l != 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[2]))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a9 < 1 {
		goto q
	}
	aj = 16930704
r:
	Fn4467(m, a8, aj)
	a = m.M
s:
	C = 0
	ba = m.G0
	D = ba - 16
	m.G0 = D
	bb = *(*int32)(unsafe.Add(a, _consts[131]))
	bc = Fn4474(m, bb)
	a = m.M
	if bc == C {
		E = C
		goto g
	}
	r = Fn4477(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(r+36)))
	if an == 0 {
		goto h
	}
	bd = Fn1789(m, an, D+12)
	a = m.M
	Fn4479(m)
	a = m.M
	if bd != 27 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto i
	}
	Fn2323(m, r)
	a = m.M
i:
	E = 1
g:
	m.G0 = D + 16
	if E != 0 {
		goto d
	}
	F = -1
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		d = F
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		d = F
		goto a
	}
	Fn2323(m, f)
	a = m.M
	d = F
	goto a
o:
	if H&268435456 == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if J&32 == 0 {
		goto u
	}
	if J&64 != 0 {
		goto v
	}
	K = 28
w:
	o = b + K
x:
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if -1 < g {
		goto y
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aA, 16883995)
	a = m.M
	j = az
b:
	if j != 0 {
		f = j
		goto c
	}
	d = -1
	goto a
t:
	q = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if q < n {
		goto z
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aG, 16883995)
	a = m.M
	e = aF
e:
	if e == 0 {
		d = q
		goto a
	}
	aK = m.G0
	s = aK - 16
	m.G0 = s
	S = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if aL&8 != 0 {
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(S+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	aP = Fn4454(m, aO, 16920993, s)
	a = m.M
	T = aN
B:
	m.G0 = s + 16
	U = b + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if aQ < 1 {
		f = e
		goto c
	}
	w = 0
	x = w
	V = w
	y = w
C:
	aR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	h = *(*int32)(unsafe.Add(a, uint32(aR+x)))
	aS = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if aT&16 == 0 {
		goto D
	}
	W = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if W&32 == 0 {
		goto E
	}
	if W&64 != 0 {
		goto F
	}
	X = 28
G:
	z = h + X
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	Y = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Y
	B = Y
	af = z
I:
	if B == 0 {
		goto J
	}
	base.MemoryCopy(m, T+y, af, B)
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = V + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if ag < a7 {
		x = x + 4
		V = ag
		y = a6 + y
		goto C
	}
	f = e
	goto c
u:
	ay = *(*int32)(unsafe.Add(a, uint32(b+28)))
	o = ay
	goto x
v:
	K = 20
	goto w
y:
	if o == 0 {
		goto K
	}
	if g == 1 {
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		j = aB*24 + 19690980
		goto b
	}
K:
	if g == 0 {
		j = 19690960
		goto b
	}
	if !(uint32(g) < 2147483631) {
		aC = 0
		aD = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aD, 16905618)
		a = m.M
		j = aC
		goto b
	}
	i = Fn2589(m, g+17)
	a = m.M
	if i == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19575216
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = L + 1
M:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = g
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(i+g+16))) = uint8(aE)
	p = i
N:
	if o == 0 {
		v = p
		goto f
	}
	if g == 0 {
		v = p
		goto f
	}
	base.MemoryCopy(m, p+16, o, g)
	j = p
	goto b
f:
	j = v
	goto b
L:
	N = Fn4493(m)
	a = m.M
	if N != 0 {
		p = N
		goto N
	}
	v = 0
	goto f
z:
	if n == 0 {
		e = 19690960
		goto e
	}
	if !(uint32(n) < 2147483631) {
		aH = 0
		aI = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aI, 16905618)
		a = m.M
		e = aH
		goto e
	}
	k = Fn2589(m, n+17)
	a = m.M
	if k == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19575216
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = O + 1
P:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = n
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(k+n+16))) = uint8(aJ)
	Q = k
Q:
	R = Q
R:
	e = R
	goto e
O:
	P = Fn4493(m)
	a = m.M
	if P != 0 {
		Q = P
		goto Q
	}
	R = 0
	goto R
A:
	T = e + 16
	goto B
D:
	Z = c + 8
	aa = c + 4
	aV = m.G0
	t = aV - 16
	m.G0 = t
	if Z != 0 {
		goto S
	}
	Fn4503(m, 16937540, 1352)
	a = m.M
j:
	A = -1
k:
	m.G0 = t + 16
	if A < 0 {
		goto T
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = a4
	af = a5
	goto I
E:
	aU = *(*int32)(unsafe.Add(a, uint32(h+28)))
	z = aU
	goto H
F:
	X = 20
	goto G
T:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		d = q
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		d = q
		goto a
	}
	Fn2323(m, e)
	a = m.M
	d = q
	goto a
S:
	ab = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if aW&8 == 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(ab+12)))
		*(*int32)(unsafe.Add(a, uint32(t))) = aX
		aY = *(*int32)(unsafe.Add(a, _consts[5]))
		aZ = Fn4454(m, aY, 16920993, t)
		a = m.M
		goto j
	}
	ac = h + 16
	*(*int32)(unsafe.Add(a, uint32(Z))) = ac
	if aa != 0 {
		a0 = *(*int32)(unsafe.Add(a, uint32(h+8)))
		*(*int32)(unsafe.Add(a, uint32(aa))) = a0
		A = 0
		goto k
	}
	a1 = Fn9540(m, ac)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a1 == a2 {
		A = 0
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a3, 16888779)
	a = m.M
	goto j
U:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto l
	}
	Fn2323(m, f)
	a = m.M
l:
	G = 0
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		d = G
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		d = G
		goto a
	}
	Fn2323(m, u)
	a = m.M
	d = G
	goto a
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	u = Fn920(m, 19724252, c+8, -2147483646, 0)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto m
	}
	Fn2323(m, l)
	a = m.M
m:
	if u != 0 {
		goto U
	}
	goto s
q:
	aj = 16798682
	goto r
h:
	Fn4456(m, r)
	a = m.M
	E = C
	goto g
}
func Fn8227(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, i, s, A, an, ao, t, j, B, C, f, D, E, F, u, G int32
	var k, H, I, J, v, w, b, K, ap, aq, e, L, l, N, O, P int32
	var n, Q, R, S, T, x, d, ar, y, z, U, V, W, X, Y, Z int32
	var o, as, aa, ab, ac, ad, ae, at, af, au, ag, ah, av, h, ai, p int32
	var aj, ak, al, am, q, r, c int32
	g = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == g {
		c = g
		goto a
	}
	s = l0 + 12
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if A != 0 {
		w = i
		b = A
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+112)))
	t = m.T0[ao].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if j == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto c
	}
	Fn2323(m, j)
	a = m.M
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if t != 0 {
		goto k
	}
	if f == 0 {
		c = g
		goto a
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		c = D
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	u = 0
	if F == u {
		q = u
		r = f
		goto b
	}
	c = u
a:
	return c
b:
	Fn2323(m, r)
	a = m.M
	c = q
	goto a
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
l:
	ap = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+112)))
	e = m.T0[aq].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if e != 0 {
		goto m
	}
	L = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto d
	}
	Fn2323(m, l)
	a = m.M
d:
	P = l0 + 12
	n = *(*int32)(unsafe.Add(a, uint32(P)))
	if n == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto e
	}
	Fn2323(m, n)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		c = g
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	x = 0
	if T == x {
		q = x
		r = b
		goto b
	}
	c = x
	goto a
k:
	if f != 0 {
		w = f
		b = t
		goto g
	}
	G = l0 + 12
	k = *(*int32)(unsafe.Add(a, uint32(G)))
	if k == 0 {
		c = g
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		c = H
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	v = 0
	if J == v {
		q = v
		r = k
		goto b
	}
	c = v
	goto a
m:
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar != 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	y = *(*int32)(unsafe.Add(a, uint32(d+20)))
	z = *(*int32)(unsafe.Add(a, uint32(d+16)))
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 1
o:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = b
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
p:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = e
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	if X != 0 {
		goto h
	}
	Fn2323(m, z)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = Z
	if Z != 0 {
		goto i
	}
	Fn2323(m, y)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	o = d + -8
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if as != 0 {
		h = d
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = o
	ae = d + -4
	at = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | at&3
	af = aa + 3824
	au = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = au + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = o
	h = d
j:
	ai = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = e
	if p == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto f
	}
	Fn2323(m, p)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		c = h
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		c = h
		goto a
	}
	q = h
	r = b
	goto b
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 1
q:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
r:
	av = Fn2800(m, b, e)
	a = m.M
	h = av
	goto j
}
func Fn8486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, x, aK, y, k, K, l, L, aL, aM, N, O, n, P, g, z int32
	var e, o, aN, aO, Q, aP, R, aQ, aR, S, T, A, aS, p, q, aT int32
	var aU, U, h, V, W, X, Y, B, Z, aV, aa, aW, C, i, c, D int32
	var aX, r, s, aY, aZ, ab, j, ac, ad, ae, af, E, ag, a0, ah, a1 int32
	var F, b, G, ai, a2, aj, a3, ak, al, am, a4, an, ao, ap, t, aq int32
	var ar, as, u, at, au, av, a5, H, v, a6, aw, ax, ay, az, aA, a7 int32
	var aB, a8, w, aC, aD, f, aE, aF, aG, aH, aI, I, J, d int32
	aJ = m.G0
	x = aJ - 16
	m.G0 = x
	if l3 == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	y = aK + l2
h:
	k = 0
	K = Fn4625(m, l1, l2, k, l3, 19921060, 2, 3, k, k, x+4)
	a = m.M
	if K == k {
		d = k
		goto a
	}
	l = K
	L = y
m:
	aL = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	N = 0
	O = 1
	if L == 2 {
		g = N
		z = O
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if n == 0 {
		g = N
		z = O
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = P + 1
n:
	g = n
	z = 0
i:
	e = Fn591(m, aL)
	a = m.M
	if e != 0 {
		goto o
	}
	o = 0
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(aO+88)))
	if Q == o {
		R = o
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = aP
p:
	aQ = Fn4470(m, R, aN)
	a = m.M
	if aQ == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aR, 16856939)
	a = m.M
q:
	if z != 0 {
		d = o
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		d = o
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	A = 0
	if T == A {
		I = g
		J = A
		goto c
	}
	d = A
a:
	m.G0 = x + 16
	return d
l:
	if l1 == 0 {
		y = l2
		goto h
	}
	if l2&-2 != 2 {
		y = l2
		goto h
	}
	l = l1
	L = l2
	goto m
c:
	Fn2323(m, I)
	a = m.M
	d = J
	goto a
o:
	aS = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	if q == aS {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97]))) = aU + -1
	Fn2386(m, q)
	a = m.M
	h = q
s:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	base.MemoryFill(m, h+16, int32(0), int32(8))
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	W = *(*int32)(unsafe.Add(a, uint32(V+3836)))
	X = W + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	B = h + -8
	*(*int32)(unsafe.Add(a, uint32(Y))) = B
	Z = h + -4
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | aV&3
	aa = V + 3824
	aW = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = B
	C = h
t:
	if C != 0 {
		goto u
	}
	f = g
b:
	if f == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		d = 0
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	aI = 0
	if aH != 0 {
		d = aI
		goto a
	}
	I = e
	J = aI
	goto c
u:
	i = C
	c = g
e:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if D == 1 {
		b = i
		goto v
	}
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D + -1
w:
	aX = 0
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96])))
	if s == aX {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97]))) = aZ + -1
	Fn2386(m, s)
	a = m.M
	j = s
y:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	base.MemoryFill(m, j+16, int32(0), int32(8))
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	E = j + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	ag = j + -4
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | a0&3
	ah = ac + 3824
	a1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = E
	F = j
z:
	if F == 0 {
		f = c
		goto b
	}
	b = F
v:
	G = Fn592(m, e)
	a = m.M
	if G != 0 {
		goto A
	}
	ai = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if aj == ai {
		ak = ai
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = a3
B:
	if ak != 0 {
		w = c
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	if c != 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, a4, 16887934)
	a = m.M
C:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		d = c
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao == 0 {
		I = e
		J = c
		goto c
	}
	d = c
	goto a
D:
	C = 0
	goto t
r:
	U = Fn4590(m, 19637168, 2)
	a = m.M
	if U != 0 {
		h = U
		goto s
	}
	goto D
E:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aC {
		f = w
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	if aD != 0 {
		f = w
		goto b
	}
	Fn2323(m, b)
	a = m.M
	f = w
	goto b
F:
	F = 0
	goto z
x:
	ab = Fn4590(m, 19637168, 2)
	a = m.M
	if ab != 0 {
		j = ab
		goto y
	}
	goto F
j:
	goto E
A:
	if c == 0 {
		i = b
		c = G
		goto e
	}
	ap = b + 16
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = c
	if t == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto f
	}
	Fn2323(m, t)
	a = m.M
f:
	as = b + 20
	u = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = G
	if u == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto g
	}
	Fn2323(m, u)
	a = m.M
g:
	av = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn900(m, a5, aM, b, av)
	a = m.M
	if H == 0 {
		w = av
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	v = b + -8
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a6 != 0 {
		i = b
		c = H
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+3836)))
	ay = ax + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = v
	aA = b + -4
	a7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az | a7&3
	aB = aw + 3824
	a8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = v
	i = b
	c = H
	goto e
}
func Fn8496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, j, k, i, aM, aN, aO, q, aP, Q, l, aQ, aR, A, r, R int32
	var S, T, U, B, V, aS, W, aT, X, d, C, aU, aV, aW, aX, D int32
	var Y, Z, b, aa, ab, f, g, aY, aZ, s, t, a0, a1, ac, ad, E int32
	var n, ae, af, ag, ah, ai, F, aj, a2, ak, a3, e, o, al, am, G int32
	var a4, H, I, u, an, ao, a5, a6, v, J, ap, aq, ar, as, p, at int32
	var au, w, av, aw, K, ax, ay, L, az, aA, aB, x, y, aC, N, aD int32
	var O, aE, aF, aG, h, a7, a8, z, aH, aI, aJ, aK, P, c int32
	_ = aO
	aL = m.G0
	j = aL - 16
	m.G0 = j
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if i <= k {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	aO = Fn4454(m, aN, 16914599, j)
	a = m.M
	c = aM
a:
	m.G0 = j + 16
	return c
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if aP != 0 {
		goto m
	}
	if l2 != 0 {
		goto n
	}
	b = 0
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i == 0 {
		goto o
	}
	ab = k - i
	f = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	g = ab + f
	if g != 0 {
		goto p
	}
	e = 19731580
d:
	if e != 0 {
		goto q
	}
	o = 0
	if b == o {
		c = o
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		c = o
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am == 0 {
		P = o
		goto e
	}
	c = o
	goto a
m:
	l = 0
	if q == l {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+87))))
	if aR&32 != 0 {
		goto s
	}
r:
	Fn4503(m, 16937485, 4552)
	a = m.M
	d = 0
t:
	if d == 0 {
		c = l
		goto a
	}
	if l2 != 0 {
		goto u
	}
	b = d
	goto b
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Q {
		b = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q + 1
	b = l2
	goto b
s:
	A = 0
	r = Fn2003(m, q, A)
	a = m.M
	if r == A {
		X = A
		goto v
	}
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = *(*int32)(unsafe.Add(a, uint32(R+3836)))
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	B = r + -8
	*(*int32)(unsafe.Add(a, uint32(U))) = B
	V = r + -4
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aS&3
	W = R + 3824
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = B
	X = r
v:
	d = X
	goto t
u:
	if d == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if l2 == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C+84)))
	if aU&536870912 != 0 {
		goto x
	}
w:
	if C == 19614240 {
		goto y
	}
	aV = Fn2866(m, C, 19614240)
	a = m.M
	if aV == 0 {
		goto f
	}
y:
	aW = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, aW, 16789825)
	a = m.M
	D = -1
g:
	if D == 0 {
		b = d
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		c = l
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		c = l
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = l
	goto a
x:
	aX = Fn1983(m, d, l2, 1, 0)
	a = m.M
	D = aX
	goto g
f:
	Fn4503(m, 16937485, 4369)
	a = m.M
	D = -1
	goto g
e:
	Fn2323(m, b)
	a = m.M
	c = P
	goto a
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Fn900(m, a8, a7, h, b)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto h
	}
	Fn2323(m, h)
	a = m.M
h:
	if b == 0 {
		c = z
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		c = z
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	if aK != 0 {
		c = z
		goto a
	}
	P = z
	goto e
i:
	if g <= f {
		h = e
		goto c
	}
	av = 1
	if ab&av != 0 {
		goto z
	}
	L = f
	az = w
A:
	if k == i+av {
		h = e
		goto c
	}
	aA = 2
	aB = 20
	x = az<<(uint(aA)%32) + l1 + aB
	y = L<<(uint(aA)%32) + e + aB
	aC = k + f - L - i
B:
	N = *(*int32)(unsafe.Add(a, uint32(x+-4)))
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aD {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aD + 1
C:
	*(*int32)(unsafe.Add(a, uint32(y+-4))) = N
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
D:
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	aF = 8
	aG = aC + -2
	if aG != 0 {
		x = x + aF
		y = y + aF
		aC = aG
		goto B
	}
	h = e
	goto c
o:
	as = Fn583(m, aa, l1)
	a = m.M
	if as != 0 {
		h = as
		goto c
	}
	p = 0
	if b == p {
		c = p
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		c = p
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		c = p
		goto a
	}
	P = p
	goto e
q:
	if 1 <= f {
		goto E
	}
	w = 0
	goto i
p:
	if !(-1 < g) {
		Fn4503(m, 16937735, 40)
		a = m.M
		e = 0
		goto d
	}
	if 20 < uint32(g) {
		goto F
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[10]))
	s = aZ + g<<3
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	if t == aY {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18]))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20]))) = a1 + -1
	Fn2386(m, t)
	a = m.M
	E = t
G:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = -1
	n = E
H:
	ae = g << 2
	if ae == 0 {
		goto I
	}
	base.MemoryFill(m, n+16, int32(0), ae)
I:
	af = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	F = n + -8
	*(*int32)(unsafe.Add(a, uint32(ai))) = F
	aj = n + -4
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | a2&3
	ak = af + 3824
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = F
	e = n
	goto d
k:
	e = 0
	goto d
J:
	ad = Fn4493(m)
	a = m.M
	if ad != 0 {
		n = ad
		goto H
	}
	goto k
j:
	ac = Fn4590(m, 19637168, g)
	a = m.M
	if ac != 0 {
		E = ac
		goto G
	}
	goto k
F:
	if 536870907 < uint32(g) {
		goto J
	}
	goto j
E:
	G = 16
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	H = e + G
	I = a4 + G
	u = 0
	an = f
K:
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if ao != a5 {
		v = ao
		J = u
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+G+u<<2)))
	v = a6
	J = u + 1
L:
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ap + 1
M:
	*(*int32)(unsafe.Add(a, uint32(H))) = v
	aq = 4
	ar = an + -1
	if ar == 0 {
		w = J
		goto i
	}
	H = H + aq
	I = I + aq
	u = J
	an = ar
	goto K
z:
	aw = 16
	K = *(*int32)(unsafe.Add(a, uint32(l1+aw+w<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ax {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ax + 1
N:
	*(*int32)(unsafe.Add(a, uint32(e+aw+f<<2))) = K
	ay = 1
	L = f + ay
	az = w + ay
	goto A
}
func Fn8714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, aj, l, ak, al, q, r, k, am, s, an, t, ao, u, ap, aq int32
	var ar, as, v, at, au, w, n, av, x, aw, h, b, y, z, A, ax int32
	var ay, B, az, aA, C, D, aB, aC, aD, aE, E, F, G, e, aF, aG int32
	var aH, aI, aJ, aK, H, aL, aM, aN, I, o, aO, J, aP, aQ, i, c int32
	var K, L, N, aR, aS, O, aT, aU, P, Q, aV, aW, aX, aY, R, S int32
	var T, f, aZ, a0, a1, a2, a3, a4, U, a5, a6, a7, V, a8, W, p int32
	var a9, X, ba, bb, j, d, Y, Z, aa, bc, bd, ab, be, bf, ac, ad int32
	var bg, bh, bi, bj, ae, af, ag, g, bk, bl, bm, bn, bo, bp, ah, bq int32
	var br, bs int32
a:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ai != 0 {
		goto b
	}
	Fn8710(m, l0)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if aj != 0 {
		goto b
	}
	if l1 == 0 {
		return 0
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))) = I
	if l1 != 4 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if o < 0 {
		J = I
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	J = aO + o
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn8732(m, l0, J, aP-o, 1)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aQ
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+28))
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	if K != 16 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L + N
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[239]))))
	*(*uint8)(unsafe.Add(a, uint32(L+aR))) = uint8(aS)
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O + N
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[240]))))
	*(*uint8)(unsafe.Add(a, uint32(O+aT))) = uint8(aU)
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[239]))) = uint16(P)
	R = P
j:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238]))) = R
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(S) < uint32(T) {
		goto l
	}
	f = T
m:
	if f == 0 {
		goto c
	}
	if f == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, aZ, a0, f)
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a1 + f
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a2 + f
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = a3 + f
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a4 - f
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U - f
	if U != f {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a5
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if a7 != 0 {
		goto o
	}
	V = 2
p:
	return V
q:
	return 0
b:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(ak+al))))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74]))) = r + k
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[241])))
	*(*uint8)(unsafe.Add(a, uint32(r+am))) = uint8(l)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74]))) = s + k
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[241])))
	*(*uint8)(unsafe.Add(a, uint32(s+an))) = uint8(l)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74]))) = t + k
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[241])))
	*(*uint8)(unsafe.Add(a, uint32(t+ao))) = uint8(q)
	u = l0 + 148 + q<<2
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	aq = ap + k
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ar + -1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	v = as + k
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = v
	at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[75])))
	if at != au {
		goto a
	}
	w = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if n < w {
		x = w
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = av + n
r:
	Fn8732(m, l0, x, v-n, 0)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aw
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(h)+28))
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	if y != 16 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + A
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))))
	*(*uint8)(unsafe.Add(a, uint32(z+ax))) = uint8(ay)
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + A
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))))
	*(*uint8)(unsafe.Add(a, uint32(B+az))) = uint8(aA)
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = uint16(C)
	E = C
t:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = E
u:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(F) < uint32(G) {
		goto v
	}
	e = G
w:
	if e == 0 {
		goto d
	}
	if e == 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, aF, aG, e)
x:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aH + e
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI + e
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aJ + e
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aK - e
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H - e
	if H != e {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
d:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if aN != 0 {
		goto a
	}
	goto q
s:
	if y < 8 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))))
	*(*uint8)(unsafe.Add(a, uint32(D+aB))) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = uint16(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	E = aE + -8
	goto t
v:
	e = F
	goto w
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
	if a8 == 0 {
		goto e
	}
	W = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if p < W {
		X = W
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = a9 + p
y:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn8732(m, l0, X, ba-p, 0)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	if Y != 16 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z + aa
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[239]))))
	*(*uint8)(unsafe.Add(a, uint32(Z+bc))) = uint8(bd)
	ab = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ab + aa
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[240]))))
	*(*uint8)(unsafe.Add(a, uint32(ab+be))) = uint8(bf)
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[239]))) = uint16(ac)
	ae = ac
A:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238]))) = ae
B:
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(af) < uint32(ag) {
		goto C
	}
	g = ag
D:
	if g == 0 {
		goto f
	}
	if g == 0 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, bk, bl, g)
E:
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bm + g
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bn + g
	bo = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bo + g
	bp = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bp - g
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah - g
	if ah != g {
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bq
f:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+16))
	if bs != 0 {
		goto e
	}
	return 0
i:
	if K < 8 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q + 1
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[239]))))
	*(*uint8)(unsafe.Add(a, uint32(Q+aV))) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[240]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[239]))) = uint16(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	R = aY + -8
	goto j
l:
	f = S
	goto m
o:
	V = 3
	goto p
e:
	return 1
z:
	if Y < 8 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad + 1
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[239]))))
	*(*uint8)(unsafe.Add(a, uint32(ad+bg))) = uint8(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[240]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[239]))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	ae = bj + -8
	goto A
C:
	g = af
	goto D
}
func Fn8811(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, b1, d1, d2, d3, d4 int64
	var d5, b2, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, b3, b4, b5, b6, s, t int64
	var b7, b8, b9, u, ca, cb, cc, v, w, x, cd, ep, eq, er, es, aP int64
	var aQ, aR, c, aS, aT, aU, aV, aW, ce, aX, cf, aY, cg, ch, ci, aZ int64
	var a0, a1, a2, a3, cj, ck, cl, cm, cn, a4, a5, a6, a7, a8, co, cp int64
	var cq, cr, cs, a9, ba, bb, bc, bd, ct, cu, cv, cw, cx, et, cy, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, cI, fI, fJ, fK, fL, fM, cJ, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, cK, cL, cM, cN, y, z, cO, cP, cQ, A, cR, cS, cT int64
	var B, C, D, cU, f6, f7, f8, f9, bz, bA, bB, d, bC, bD, bE, bF int64
	var bG, cV, bH, cW, bI, cX, cY, cZ, bJ, bK, bL, bM, bN, c0, c1, c2 int64
	var c3, c4, bO, bP, bQ, bR, bS, c5, c6, c7, c8, c9, bT, bU, bV, bW int64
	var bX, da, db, dc, dd, de, ga, df, gb, gc, gd int64
	var ge, b, dg, dh, bY, di, dj, dk, f, h, i, j, k, E, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, bZ, l, gf, dl, dm, gg, dn, do, dp, dq, dr, ds, aa, dt, gh int32
	var du, dv, g, n, o, p, q, F, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, b0, r, gi, dw, dx int32
	var gj, dy, dz, dA, gk int32
	e = 0
	ge = m.G0
	b = ge - 720
	m.G0 = b
	base.MemoryFill(m, b+512, int32(0), int32(200))
	dg = 144
	dh = base.I32_div_u_s(l2, dg)
	if uint32(l2) < uint32(dg) {
		cz = e
		cA = e
		cB = e
		cC = e
		cD = e
		cE = e
		cF = e
		cG = e
		cH = e
	} else {
		bY = l1
		di = dh
		for {
			dj = 0
			base.MemoryFill(m, b+400, dj, int32(112))
			dk = b + 256
			base.MemoryCopy(m, dk, bY, int32(144))
			f = b + 512
			dB = *(*int64)(unsafe.Add(a, uint32(b+304)))
			dC = *(*int64)(unsafe.Add(a, uint32(b+312)))
			dD = *(*int64)(unsafe.Add(a, uint32(b+320)))
			dE = *(*int64)(unsafe.Add(a, uint32(b+328)))
			dF = *(*int64)(unsafe.Add(a, uint32(b+336)))
			dG = *(*int64)(unsafe.Add(a, uint32(b+344)))
			dH = *(*int64)(unsafe.Add(a, uint32(b+352)))
			dI = *(*int64)(unsafe.Add(a, uint32(b+360)))
			dJ = *(*int64)(unsafe.Add(a, uint32(b+368)))
			dK = *(*int64)(unsafe.Add(a, uint32(b+376)))
			dL = *(*int64)(unsafe.Add(a, uint32(b+384)))
			dM = *(*int64)(unsafe.Add(a, uint32(b+392)))
			dN = *(*int64)(unsafe.Add(a, uint32(b+400)))
			dO = *(*int64)(unsafe.Add(a, uint32(b+408)))
			dP = *(*int64)(unsafe.Add(a, uint32(b+416)))
			dQ = *(*int64)(unsafe.Add(a, uint32(b+424)))
			dR = *(*int64)(unsafe.Add(a, uint32(b+432)))
			dS = *(*int64)(unsafe.Add(a, uint32(b+440)))
			dT = *(*int64)(unsafe.Add(a, uint32(b+448)))
			dU = *(*int64)(unsafe.Add(a, uint32(b+296)))
			dV = *(*int64)(unsafe.Add(a, uint32(b+288)))
			dW = *(*int64)(unsafe.Add(a, uint32(b+280)))
			dX = *(*int64)(unsafe.Add(a, uint32(b+272)))
			dY = *(*int64)(unsafe.Add(a, uint32(b+264)))
			dZ = *(*int64)(unsafe.Add(a, uint32(dk)))
			d0 = *(*int64)(unsafe.Add(a, uint32(f)))
			b1 = dZ ^ d0
			*(*int64)(unsafe.Add(a, uint32(f))) = b1
			h = b + 520
			d1 = *(*int64)(unsafe.Add(a, uint32(h)))
			*(*int64)(unsafe.Add(a, uint32(h))) = dY ^ d1
			i = b + 528
			d2 = *(*int64)(unsafe.Add(a, uint32(i)))
			*(*int64)(unsafe.Add(a, uint32(i))) = dX ^ d2
			j = b + 536
			d3 = *(*int64)(unsafe.Add(a, uint32(j)))
			*(*int64)(unsafe.Add(a, uint32(j))) = dW ^ d3
			k = b + 544
			d4 = *(*int64)(unsafe.Add(a, uint32(k)))
			*(*int64)(unsafe.Add(a, uint32(k))) = dV ^ d4
			E = b + 552
			d5 = *(*int64)(unsafe.Add(a, uint32(E)))
			b2 = dU ^ d5
			*(*int64)(unsafe.Add(a, uint32(E))) = b2
			G = b + 704
			d6 = *(*int64)(unsafe.Add(a, uint32(G)))
			H = b + 696
			d7 = *(*int64)(unsafe.Add(a, uint32(H)))
			I = b + 688
			d8 = *(*int64)(unsafe.Add(a, uint32(I)))
			J = b + 680
			d9 = *(*int64)(unsafe.Add(a, uint32(J)))
			K = b + 672
			ea = *(*int64)(unsafe.Add(a, uint32(K)))
			L = b + 664
			eb = *(*int64)(unsafe.Add(a, uint32(L)))
			N = b + 656
			ec = *(*int64)(unsafe.Add(a, uint32(N)))
			O = b + 648
			ed = *(*int64)(unsafe.Add(a, uint32(O)))
			P = b + 640
			ee = *(*int64)(unsafe.Add(a, uint32(P)))
			Q = b + 632
			ef = *(*int64)(unsafe.Add(a, uint32(Q)))
			R = b + 624
			eg = *(*int64)(unsafe.Add(a, uint32(R)))
			S = b + 616
			eh = *(*int64)(unsafe.Add(a, uint32(S)))
			T = b + 608
			ei = *(*int64)(unsafe.Add(a, uint32(T)))
			U = b + 600
			ej = *(*int64)(unsafe.Add(a, uint32(U)))
			V = b + 592
			ek = *(*int64)(unsafe.Add(a, uint32(V)))
			W = b + 584
			el = *(*int64)(unsafe.Add(a, uint32(W)))
			X = b + 576
			em = *(*int64)(unsafe.Add(a, uint32(X)))
			Y = b + 568
			en = *(*int64)(unsafe.Add(a, uint32(Y)))
			Z = b + 560
			eo = *(*int64)(unsafe.Add(a, uint32(Z)))
			au = dC ^ en
			av = dD ^ em
			aw = dE ^ el
			ax = dF ^ ek
			ay = dG ^ ej
			az = dH ^ ei
			aA = dI ^ eh
			aB = dJ ^ eg
			aC = dK ^ ef
			aD = dL ^ ee
			aE = dM ^ ed
			aF = dN ^ ec
			aG = dO ^ eb
			aH = dP ^ ea
			aI = dQ ^ d9
			aJ = dR ^ d8
			aK = dS ^ d7
			aL = dT ^ d6
			aM = b2
			aN = dB ^ eo
			aO = b1
			bZ = dj
			for {
				b3 = *(*int64)(unsafe.Add(a, uint32(k)))
				b4 = aw ^ b3 ^ aB ^ aG ^ aL
				b5 = *(*int64)(unsafe.Add(a, uint32(h)))
				b6 = aN ^ b5 ^ ay ^ aD ^ aI
				s = 1
				t = b4 ^ base.I64_rotl(b6, s)
				*(*int64)(unsafe.Add(a, uint32(K))) = t ^ aH
				*(*int64)(unsafe.Add(a, uint32(Q))) = t ^ aC
				*(*int64)(unsafe.Add(a, uint32(V))) = t ^ ax
				*(*int64)(unsafe.Add(a, uint32(E))) = t ^ aM
				*(*int64)(unsafe.Add(a, uint32(f))) = t ^ aO
				b7 = *(*int64)(unsafe.Add(a, uint32(i)))
				b8 = au ^ b7 ^ az ^ aE ^ aJ
				b9 = aM ^ aO ^ ax ^ aC ^ aH
				u = base.I64_rotl(b8, s) ^ b9
				*(*int64)(unsafe.Add(a, uint32(J))) = u ^ aI
				*(*int64)(unsafe.Add(a, uint32(P))) = u ^ aD
				*(*int64)(unsafe.Add(a, uint32(U))) = u ^ ay
				*(*int64)(unsafe.Add(a, uint32(Z))) = u ^ aN
				ca = u ^ b5
				*(*int64)(unsafe.Add(a, uint32(h))) = ca
				cb = *(*int64)(unsafe.Add(a, uint32(j)))
				cc = av ^ cb ^ aA ^ aF ^ aK
				v = base.I64_rotl(cc, s) ^ b6
				*(*int64)(unsafe.Add(a, uint32(I))) = v ^ aJ
				*(*int64)(unsafe.Add(a, uint32(O))) = v ^ aE
				*(*int64)(unsafe.Add(a, uint32(T))) = v ^ az
				*(*int64)(unsafe.Add(a, uint32(Y))) = v ^ au
				*(*int64)(unsafe.Add(a, uint32(i))) = v ^ b7
				w = base.I64_rotl(b4, s) ^ b8
				*(*int64)(unsafe.Add(a, uint32(H))) = w ^ aK
				*(*int64)(unsafe.Add(a, uint32(N))) = w ^ aF
				*(*int64)(unsafe.Add(a, uint32(S))) = w ^ aA
				*(*int64)(unsafe.Add(a, uint32(X))) = w ^ av
				*(*int64)(unsafe.Add(a, uint32(j))) = w ^ cb
				x = cc ^ base.I64_rotl(b9, s)
				*(*int64)(unsafe.Add(a, uint32(k))) = b3 ^ x
				*(*int64)(unsafe.Add(a, uint32(W))) = x ^ aw
				*(*int64)(unsafe.Add(a, uint32(R))) = x ^ aB
				*(*int64)(unsafe.Add(a, uint32(L))) = x ^ aG
				*(*int64)(unsafe.Add(a, uint32(G))) = aL ^ x
				l = -96
				cd = ca
				for {
					gf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
					dl = 3
					dm = f + gf<<(uint(dl)%32)
					ep = *(*int64)(unsafe.Add(a, uint32(dm)))
					eq = int64(*(*uint32)(unsafe.Add(a, uint32(l)+uint32(_consts[243]))))
					*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_rotl(cd, eq)
					gg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244])))
					dn = f + gg<<(uint(dl)%32)
					er = *(*int64)(unsafe.Add(a, uint32(dn)))
					es = int64(*(*uint32)(unsafe.Add(a, uint32(l)+uint32(_consts[245]))))
					*(*int64)(unsafe.Add(a, uint32(dn))) = base.I64_rotl(ep, es)
					do = l + 8
					if do != 0 {
						l = do
						cd = er
						continue
					}
					break
					break
				}
				aP = *(*int64)(unsafe.Add(a, uint32(k)))
				aQ = *(*int64)(unsafe.Add(a, uint32(h)))
				aR = *(*int64)(unsafe.Add(a, uint32(f)))
				c = -1
				*(*int64)(unsafe.Add(a, uint32(k))) = aP ^ aQ&(aR^c)
				aS = *(*int64)(unsafe.Add(a, uint32(j)))
				*(*int64)(unsafe.Add(a, uint32(j))) = aR&(aP^c) ^ aS
				aT = *(*int64)(unsafe.Add(a, uint32(i)))
				*(*int64)(unsafe.Add(a, uint32(i))) = aP&(aS^c) ^ aT
				*(*int64)(unsafe.Add(a, uint32(h))) = aQ ^ aS&(aT^c)
				aU = *(*int64)(unsafe.Add(a, uint32(Y)))
				aV = *(*int64)(unsafe.Add(a, uint32(Z)))
				aW = *(*int64)(unsafe.Add(a, uint32(E)))
				ce = aU&(aV^c) ^ aW
				*(*int64)(unsafe.Add(a, uint32(E))) = ce
				aX = *(*int64)(unsafe.Add(a, uint32(X)))
				cf = aV ^ aX&(aU^c)
				*(*int64)(unsafe.Add(a, uint32(Z))) = cf
				aY = *(*int64)(unsafe.Add(a, uint32(W)))
				cg = aU ^ aY&(aX^c)
				*(*int64)(unsafe.Add(a, uint32(Y))) = cg
				ch = aX ^ aW&(aY^c)
				*(*int64)(unsafe.Add(a, uint32(X))) = ch
				ci = aY ^ aV&(aW^c)
				*(*int64)(unsafe.Add(a, uint32(W))) = ci
				aZ = *(*int64)(unsafe.Add(a, uint32(T)))
				a0 = *(*int64)(unsafe.Add(a, uint32(S)))
				a1 = *(*int64)(unsafe.Add(a, uint32(R)))
				a2 = *(*int64)(unsafe.Add(a, uint32(U)))
				a3 = *(*int64)(unsafe.Add(a, uint32(V)))
				cj = a1 ^ a2&(a3^c)
				*(*int64)(unsafe.Add(a, uint32(R))) = cj
				ck = a0 ^ a3&(a1^c)
				*(*int64)(unsafe.Add(a, uint32(S))) = ck
				cl = aZ ^ a1&(a0^c)
				*(*int64)(unsafe.Add(a, uint32(T))) = cl
				cm = a2 ^ a0&(aZ^c)
				*(*int64)(unsafe.Add(a, uint32(U))) = cm
				cn = a3 ^ aZ&(a2^c)
				*(*int64)(unsafe.Add(a, uint32(V))) = cn
				a4 = *(*int64)(unsafe.Add(a, uint32(O)))
				a5 = *(*int64)(unsafe.Add(a, uint32(N)))
				a6 = *(*int64)(unsafe.Add(a, uint32(L)))
				a7 = *(*int64)(unsafe.Add(a, uint32(P)))
				a8 = *(*int64)(unsafe.Add(a, uint32(Q)))
				co = a6 ^ a7&(a8^c)
				*(*int64)(unsafe.Add(a, uint32(L))) = co
				cp = a5 ^ a8&(a6^c)
				*(*int64)(unsafe.Add(a, uint32(N))) = cp
				cq = a4 ^ a6&(a5^c)
				*(*int64)(unsafe.Add(a, uint32(O))) = cq
				cr = a7 ^ a5&(a4^c)
				*(*int64)(unsafe.Add(a, uint32(P))) = cr
				cs = a8 ^ a4&(a7^c)
				*(*int64)(unsafe.Add(a, uint32(Q))) = cs
				a9 = *(*int64)(unsafe.Add(a, uint32(I)))
				ba = *(*int64)(unsafe.Add(a, uint32(H)))
				bb = *(*int64)(unsafe.Add(a, uint32(G)))
				bc = *(*int64)(unsafe.Add(a, uint32(J)))
				bd = *(*int64)(unsafe.Add(a, uint32(K)))
				ct = bb ^ bc&(bd^c)
				*(*int64)(unsafe.Add(a, uint32(G))) = ct
				cu = ba ^ bd&(bb^c)
				*(*int64)(unsafe.Add(a, uint32(H))) = cu
				cv = a9 ^ bb&(ba^c)
				*(*int64)(unsafe.Add(a, uint32(I))) = cv
				cw = bc ^ ba&(a9^c)
				*(*int64)(unsafe.Add(a, uint32(J))) = cw
				cx = bd ^ a9&(bc^c)
				*(*int64)(unsafe.Add(a, uint32(K))) = cx
				et = *(*int64)(unsafe.Add(a, uint32(bZ<<3)+uint32(_consts[242])))
				cy = aR ^ (aT&(aQ^c) ^ et)
				*(*int64)(unsafe.Add(a, uint32(f))) = cy
				dp = bZ + 1
				if dp != 24 {
					au = cg
					av = ch
					aw = ci
					ax = cn
					ay = cm
					az = cl
					aA = ck
					aB = cj
					aC = cs
					aD = cr
					aE = cq
					aF = cp
					aG = co
					aH = cx
					aI = cw
					aJ = cv
					aK = cu
					aL = ct
					aM = ce
					aN = cf
					aO = cy
					bZ = dp
					continue
				}
				break
				break
			}
			dq = di + -1
			if dq != 0 {
				bY = bY + 144
				di = dq
				continue
			}
			break
			break
		}
		eu = *(*int64)(unsafe.Add(a, uint32(b)+576))
		ev = *(*int64)(unsafe.Add(a, uint32(b)+568))
		ew = *(*int64)(unsafe.Add(a, uint32(b)+560))
		ex = *(*int64)(unsafe.Add(a, uint32(b)+552))
		ey = *(*int64)(unsafe.Add(a, uint32(b)+544))
		ez = *(*int64)(unsafe.Add(a, uint32(b)+536))
		eA = *(*int64)(unsafe.Add(a, uint32(b)+528))
		eB = *(*int64)(unsafe.Add(a, uint32(b)+520))
		eC = *(*int64)(unsafe.Add(a, uint32(b)+512))
		cz = eu
		cA = ev
		cB = ew
		cC = ex
		cD = ey
		cE = ez
		cF = eA
		cG = eB
		cH = eC
	}
	dr = 256
	ds = 0
	base.MemoryFill(m, b+dr, ds, dr)
	aa = l2 - dh*144
	if aa == ds {
	} else {
		base.MemoryCopy(m, b+256, l1+l2-aa, aa)
	}
	dt = 256
	gh = 6
	*(*uint8)(unsafe.Add(a, uint32(b+dt+aa))) = uint8(gh)
	eD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	eE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	eM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+368))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	eS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e1 ^ cz
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e0 ^ cA
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eZ ^ cB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eY ^ cC
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eX ^ cD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eW ^ cE
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eV ^ cF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eU ^ cG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eT ^ cH
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eS ^ e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eR ^ e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eQ ^ e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eP ^ e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eO ^ e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eN ^ e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eM ^ e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eL ^ e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eK ^ fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eJ ^ fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eI ^ fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eH ^ fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eG ^ fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eF ^ ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eE ^ fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eD ^ fh
	du = 0
	base.MemoryFill(m, b, du, dt)
	dv = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+143)) = uint8(dv)
	g = b + 512
	fi = *(*int64)(unsafe.Add(a, uint32(b+48)))
	fj = *(*int64)(unsafe.Add(a, uint32(b+56)))
	fk = *(*int64)(unsafe.Add(a, uint32(b+64)))
	fl = *(*int64)(unsafe.Add(a, uint32(b+72)))
	fm = *(*int64)(unsafe.Add(a, uint32(b+80)))
	fn = *(*int64)(unsafe.Add(a, uint32(b+88)))
	fo = *(*int64)(unsafe.Add(a, uint32(b+96)))
	fp = *(*int64)(unsafe.Add(a, uint32(b+104)))
	fq = *(*int64)(unsafe.Add(a, uint32(b+112)))
	fr = *(*int64)(unsafe.Add(a, uint32(b+120)))
	fs = *(*int64)(unsafe.Add(a, uint32(b+dv)))
	ft = *(*int64)(unsafe.Add(a, uint32(b+136)))
	fu = *(*int64)(unsafe.Add(a, uint32(b+144)))
	fv = *(*int64)(unsafe.Add(a, uint32(b+152)))
	fw = *(*int64)(unsafe.Add(a, uint32(b+160)))
	fx = *(*int64)(unsafe.Add(a, uint32(b+168)))
	fy = *(*int64)(unsafe.Add(a, uint32(b+176)))
	fz = *(*int64)(unsafe.Add(a, uint32(b+184)))
	fA = *(*int64)(unsafe.Add(a, uint32(b+192)))
	fB = *(*int64)(unsafe.Add(a, uint32(b+40)))
	fC = *(*int64)(unsafe.Add(a, uint32(b+32)))
	fD = *(*int64)(unsafe.Add(a, uint32(b+24)))
	fE = *(*int64)(unsafe.Add(a, uint32(b+16)))
	fF = *(*int64)(unsafe.Add(a, uint32(b+8)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)))
	fH = *(*int64)(unsafe.Add(a, uint32(g)))
	cI = fG ^ fH
	*(*int64)(unsafe.Add(a, uint32(g))) = cI
	n = b + 520
	fI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = fF ^ fI
	o = b + 528
	fJ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = fE ^ fJ
	p = b + 536
	fK = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = fD ^ fK
	q = b + 544
	fL = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fC ^ fL
	F = b + 552
	fM = *(*int64)(unsafe.Add(a, uint32(F)))
	cJ = fB ^ fM
	*(*int64)(unsafe.Add(a, uint32(F))) = cJ
	ab = b + 704
	fN = *(*int64)(unsafe.Add(a, uint32(ab)))
	ac = b + 696
	fO = *(*int64)(unsafe.Add(a, uint32(ac)))
	ad = b + 688
	fP = *(*int64)(unsafe.Add(a, uint32(ad)))
	ae = b + 680
	fQ = *(*int64)(unsafe.Add(a, uint32(ae)))
	af = b + 672
	fR = *(*int64)(unsafe.Add(a, uint32(af)))
	ag = b + 664
	fS = *(*int64)(unsafe.Add(a, uint32(ag)))
	ah = b + 656
	fT = *(*int64)(unsafe.Add(a, uint32(ah)))
	ai = b + 648
	fU = *(*int64)(unsafe.Add(a, uint32(ai)))
	aj = b + 640
	fV = *(*int64)(unsafe.Add(a, uint32(aj)))
	ak = b + 632
	fW = *(*int64)(unsafe.Add(a, uint32(ak)))
	al = b + 624
	fX = *(*int64)(unsafe.Add(a, uint32(al)))
	am = b + 616
	fY = *(*int64)(unsafe.Add(a, uint32(am)))
	an = b + 608
	fZ = *(*int64)(unsafe.Add(a, uint32(an)))
	ao = b + 600
	f0 = *(*int64)(unsafe.Add(a, uint32(ao)))
	ap = b + 592
	f1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	aq = b + 584
	f2 = *(*int64)(unsafe.Add(a, uint32(aq)))
	ar = b + 576
	f3 = *(*int64)(unsafe.Add(a, uint32(ar)))
	as = b + 568
	f4 = *(*int64)(unsafe.Add(a, uint32(as)))
	at = b + 560
	f5 = *(*int64)(unsafe.Add(a, uint32(at)))
	be = fj ^ f4
	bf = fk ^ f3
	bg = fl ^ f2
	bh = fm ^ f1
	bi = fn ^ f0
	bj = fo ^ fZ
	bk = fp ^ fY
	bl = fq ^ fX
	bm = fr ^ fW
	bn = fs ^ fV
	bo = ft ^ fU
	bp = fu ^ fT
	bq = fv ^ fS
	br = fw ^ fR
	bs = fx ^ fQ
	bt = fy ^ fP
	bu = fz ^ fO
	bv = fA ^ fN
	bw = cJ
	bx = fi ^ f5
	by = cI
	b0 = du
	for {
		cK = *(*int64)(unsafe.Add(a, uint32(q)))
		cL = bg ^ cK ^ bl ^ bq ^ bv
		cM = *(*int64)(unsafe.Add(a, uint32(n)))
		cN = bx ^ cM ^ bi ^ bn ^ bs
		y = 1
		z = cL ^ base.I64_rotl(cN, y)
		*(*int64)(unsafe.Add(a, uint32(af))) = z ^ br
		*(*int64)(unsafe.Add(a, uint32(ak))) = z ^ bm
		*(*int64)(unsafe.Add(a, uint32(ap))) = z ^ bh
		*(*int64)(unsafe.Add(a, uint32(F))) = z ^ bw
		*(*int64)(unsafe.Add(a, uint32(g))) = z ^ by
		cO = *(*int64)(unsafe.Add(a, uint32(o)))
		cP = be ^ cO ^ bj ^ bo ^ bt
		cQ = bw ^ by ^ bh ^ bm ^ br
		A = base.I64_rotl(cP, y) ^ cQ
		*(*int64)(unsafe.Add(a, uint32(ae))) = A ^ bs
		*(*int64)(unsafe.Add(a, uint32(aj))) = A ^ bn
		*(*int64)(unsafe.Add(a, uint32(ao))) = A ^ bi
		*(*int64)(unsafe.Add(a, uint32(at))) = A ^ bx
		cR = A ^ cM
		*(*int64)(unsafe.Add(a, uint32(n))) = cR
		cS = *(*int64)(unsafe.Add(a, uint32(p)))
		cT = bf ^ cS ^ bk ^ bp ^ bu
		B = base.I64_rotl(cT, y) ^ cN
		*(*int64)(unsafe.Add(a, uint32(ad))) = B ^ bt
		*(*int64)(unsafe.Add(a, uint32(ai))) = B ^ bo
		*(*int64)(unsafe.Add(a, uint32(an))) = B ^ bj
		*(*int64)(unsafe.Add(a, uint32(as))) = B ^ be
		*(*int64)(unsafe.Add(a, uint32(o))) = B ^ cO
		C = base.I64_rotl(cL, y) ^ cP
		*(*int64)(unsafe.Add(a, uint32(ac))) = C ^ bu
		*(*int64)(unsafe.Add(a, uint32(ah))) = C ^ bp
		*(*int64)(unsafe.Add(a, uint32(am))) = C ^ bk
		*(*int64)(unsafe.Add(a, uint32(ar))) = C ^ bf
		*(*int64)(unsafe.Add(a, uint32(p))) = C ^ cS
		D = cT ^ base.I64_rotl(cQ, y)
		*(*int64)(unsafe.Add(a, uint32(q))) = cK ^ D
		*(*int64)(unsafe.Add(a, uint32(aq))) = D ^ bg
		*(*int64)(unsafe.Add(a, uint32(al))) = D ^ bl
		*(*int64)(unsafe.Add(a, uint32(ag))) = D ^ bq
		*(*int64)(unsafe.Add(a, uint32(ab))) = bv ^ D
		r = -96
		cU = cR
		for {
			gi = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
			dw = 3
			dx = g + gi<<(uint(dw)%32)
			f6 = *(*int64)(unsafe.Add(a, uint32(dx)))
			f7 = int64(*(*uint32)(unsafe.Add(a, uint32(r)+uint32(_consts[243]))))
			*(*int64)(unsafe.Add(a, uint32(dx))) = base.I64_rotl(cU, f7)
			gj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[244])))
			dy = g + gj<<(uint(dw)%32)
			f8 = *(*int64)(unsafe.Add(a, uint32(dy)))
			f9 = int64(*(*uint32)(unsafe.Add(a, uint32(r)+uint32(_consts[245]))))
			*(*int64)(unsafe.Add(a, uint32(dy))) = base.I64_rotl(f6, f9)
			dz = r + 8
			if dz != 0 {
				r = dz
				cU = f8
				continue
			}
			break
			break
		}
		bz = *(*int64)(unsafe.Add(a, uint32(q)))
		bA = *(*int64)(unsafe.Add(a, uint32(n)))
		bB = *(*int64)(unsafe.Add(a, uint32(g)))
		d = -1
		*(*int64)(unsafe.Add(a, uint32(q))) = bz ^ bA&(bB^d)
		bC = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(p))) = bB&(bz^d) ^ bC
		bD = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(o))) = bz&(bC^d) ^ bD
		*(*int64)(unsafe.Add(a, uint32(n))) = bA ^ bC&(bD^d)
		bE = *(*int64)(unsafe.Add(a, uint32(as)))
		bF = *(*int64)(unsafe.Add(a, uint32(at)))
		bG = *(*int64)(unsafe.Add(a, uint32(F)))
		cV = bE&(bF^d) ^ bG
		*(*int64)(unsafe.Add(a, uint32(F))) = cV
		bH = *(*int64)(unsafe.Add(a, uint32(ar)))
		cW = bF ^ bH&(bE^d)
		*(*int64)(unsafe.Add(a, uint32(at))) = cW
		bI = *(*int64)(unsafe.Add(a, uint32(aq)))
		cX = bE ^ bI&(bH^d)
		*(*int64)(unsafe.Add(a, uint32(as))) = cX
		cY = bH ^ bG&(bI^d)
		*(*int64)(unsafe.Add(a, uint32(ar))) = cY
		cZ = bI ^ bF&(bG^d)
		*(*int64)(unsafe.Add(a, uint32(aq))) = cZ
		bJ = *(*int64)(unsafe.Add(a, uint32(an)))
		bK = *(*int64)(unsafe.Add(a, uint32(am)))
		bL = *(*int64)(unsafe.Add(a, uint32(al)))
		bM = *(*int64)(unsafe.Add(a, uint32(ao)))
		bN = *(*int64)(unsafe.Add(a, uint32(ap)))
		c0 = bL ^ bM&(bN^d)
		*(*int64)(unsafe.Add(a, uint32(al))) = c0
		c1 = bK ^ bN&(bL^d)
		*(*int64)(unsafe.Add(a, uint32(am))) = c1
		c2 = bJ ^ bL&(bK^d)
		*(*int64)(unsafe.Add(a, uint32(an))) = c2
		c3 = bM ^ bK&(bJ^d)
		*(*int64)(unsafe.Add(a, uint32(ao))) = c3
		c4 = bN ^ bJ&(bM^d)
		*(*int64)(unsafe.Add(a, uint32(ap))) = c4
		bO = *(*int64)(unsafe.Add(a, uint32(ai)))
		bP = *(*int64)(unsafe.Add(a, uint32(ah)))
		bQ = *(*int64)(unsafe.Add(a, uint32(ag)))
		bR = *(*int64)(unsafe.Add(a, uint32(aj)))
		bS = *(*int64)(unsafe.Add(a, uint32(ak)))
		c5 = bQ ^ bR&(bS^d)
		*(*int64)(unsafe.Add(a, uint32(ag))) = c5
		c6 = bP ^ bS&(bQ^d)
		*(*int64)(unsafe.Add(a, uint32(ah))) = c6
		c7 = bO ^ bQ&(bP^d)
		*(*int64)(unsafe.Add(a, uint32(ai))) = c7
		c8 = bR ^ bP&(bO^d)
		*(*int64)(unsafe.Add(a, uint32(aj))) = c8
		c9 = bS ^ bO&(bR^d)
		*(*int64)(unsafe.Add(a, uint32(ak))) = c9
		bT = *(*int64)(unsafe.Add(a, uint32(ad)))
		bU = *(*int64)(unsafe.Add(a, uint32(ac)))
		bV = *(*int64)(unsafe.Add(a, uint32(ab)))
		bW = *(*int64)(unsafe.Add(a, uint32(ae)))
		bX = *(*int64)(unsafe.Add(a, uint32(af)))
		da = bV ^ bW&(bX^d)
		*(*int64)(unsafe.Add(a, uint32(ab))) = da
		db = bU ^ bX&(bV^d)
		*(*int64)(unsafe.Add(a, uint32(ac))) = db
		dc = bT ^ bV&(bU^d)
		*(*int64)(unsafe.Add(a, uint32(ad))) = dc
		dd = bW ^ bU&(bT^d)
		*(*int64)(unsafe.Add(a, uint32(ae))) = dd
		de = bX ^ bT&(bW^d)
		*(*int64)(unsafe.Add(a, uint32(af))) = de
		ga = *(*int64)(unsafe.Add(a, uint32(b0<<3)+uint32(_consts[242])))
		df = bB ^ (bD&(bA^d) ^ ga)
		*(*int64)(unsafe.Add(a, uint32(g))) = df
		dA = b0 + 1
		if dA != 24 {
			be = cX
			bf = cY
			bg = cZ
			bh = c4
			bi = c3
			bj = c2
			bk = c1
			bl = c0
			bm = c9
			bn = c8
			bo = c7
			bp = c6
			bq = c5
			br = de
			bs = dd
			bt = dc
			bu = db
			bv = da
			bw = cV
			bx = cW
			by = df
			b0 = dA
			continue
		}
		break
		break
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+536))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gk
	gb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gd
	m.G0 = b + 720
	return
}
func Fn8812(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, b1, d1, d2, d3, d4 int64
	var d5, b2, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, b3, b4, b5, b6, s, t int64
	var b7, b8, b9, u, ca, cb, cc, v, w, x, cd, ep, eq, er, es, aP int64
	var aQ, aR, c, aS, aT, aU, aV, aW, ce, aX, cf, aY, cg, ch, ci, aZ int64
	var a0, a1, a2, a3, cj, ck, cl, cm, cn, a4, a5, a6, a7, a8, co, cp int64
	var cq, cr, cs, a9, ba, bb, bc, bd, ct, cu, cv, cw, cx, et, cy, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, cI, fI, fJ, fK, fL, fM, cJ, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, cK, cL, cM, cN, y, z, cO, cP, cQ, A, cR, cS, cT int64
	var B, C, D, cU, f6, f7, f8, f9, bz, bA, bB, d, bC, bD, bE, bF int64
	var bG, cV, bH, cW, bI, cX, cY, cZ, bJ, bK, bL, bM, bN, c0, c1, c2 int64
	var c3, c4, bO, bP, bQ, bR, bS, c5, c6, c7, c8, c9, bT, bU, bV, bW int64
	var bX, da, db, dc, dd, de, ga, df, gb, gc, gd, ge int64
	var gf, b, dg, dh, bY, di, dj, dk, f, h, i, j, k, E, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, bZ, l, gg, dl, dm, gh, dn, do, dp, dq, dr, ds, aa, dt, gi int32
	var du, dv, g, n, o, p, q, F, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, b0, r, gj, dw, dx int32
	var gk, dy, dz, dA int32
	e = 0
	gf = m.G0
	b = gf - 720
	m.G0 = b
	base.MemoryFill(m, b+512, int32(0), int32(200))
	dg = 136
	dh = base.I32_div_u_s(l2, dg)
	if uint32(l2) < uint32(dg) {
		cz = e
		cA = e
		cB = e
		cC = e
		cD = e
		cE = e
		cF = e
		cG = e
		cH = e
	} else {
		bY = l1
		di = dh
		for {
			dj = 0
			base.MemoryFill(m, b+392, dj, int32(120))
			dk = b + 256
			base.MemoryCopy(m, dk, bY, int32(136))
			f = b + 512
			dB = *(*int64)(unsafe.Add(a, uint32(b+304)))
			dC = *(*int64)(unsafe.Add(a, uint32(b+312)))
			dD = *(*int64)(unsafe.Add(a, uint32(b+320)))
			dE = *(*int64)(unsafe.Add(a, uint32(b+328)))
			dF = *(*int64)(unsafe.Add(a, uint32(b+336)))
			dG = *(*int64)(unsafe.Add(a, uint32(b+344)))
			dH = *(*int64)(unsafe.Add(a, uint32(b+352)))
			dI = *(*int64)(unsafe.Add(a, uint32(b+360)))
			dJ = *(*int64)(unsafe.Add(a, uint32(b+368)))
			dK = *(*int64)(unsafe.Add(a, uint32(b+376)))
			dL = *(*int64)(unsafe.Add(a, uint32(b+384)))
			dM = *(*int64)(unsafe.Add(a, uint32(b+392)))
			dN = *(*int64)(unsafe.Add(a, uint32(b+400)))
			dO = *(*int64)(unsafe.Add(a, uint32(b+408)))
			dP = *(*int64)(unsafe.Add(a, uint32(b+416)))
			dQ = *(*int64)(unsafe.Add(a, uint32(b+424)))
			dR = *(*int64)(unsafe.Add(a, uint32(b+432)))
			dS = *(*int64)(unsafe.Add(a, uint32(b+440)))
			dT = *(*int64)(unsafe.Add(a, uint32(b+448)))
			dU = *(*int64)(unsafe.Add(a, uint32(b+296)))
			dV = *(*int64)(unsafe.Add(a, uint32(b+288)))
			dW = *(*int64)(unsafe.Add(a, uint32(b+280)))
			dX = *(*int64)(unsafe.Add(a, uint32(b+272)))
			dY = *(*int64)(unsafe.Add(a, uint32(b+264)))
			dZ = *(*int64)(unsafe.Add(a, uint32(dk)))
			d0 = *(*int64)(unsafe.Add(a, uint32(f)))
			b1 = dZ ^ d0
			*(*int64)(unsafe.Add(a, uint32(f))) = b1
			h = b + 520
			d1 = *(*int64)(unsafe.Add(a, uint32(h)))
			*(*int64)(unsafe.Add(a, uint32(h))) = dY ^ d1
			i = b + 528
			d2 = *(*int64)(unsafe.Add(a, uint32(i)))
			*(*int64)(unsafe.Add(a, uint32(i))) = dX ^ d2
			j = b + 536
			d3 = *(*int64)(unsafe.Add(a, uint32(j)))
			*(*int64)(unsafe.Add(a, uint32(j))) = dW ^ d3
			k = b + 544
			d4 = *(*int64)(unsafe.Add(a, uint32(k)))
			*(*int64)(unsafe.Add(a, uint32(k))) = dV ^ d4
			E = b + 552
			d5 = *(*int64)(unsafe.Add(a, uint32(E)))
			b2 = dU ^ d5
			*(*int64)(unsafe.Add(a, uint32(E))) = b2
			G = b + 704
			d6 = *(*int64)(unsafe.Add(a, uint32(G)))
			H = b + 696
			d7 = *(*int64)(unsafe.Add(a, uint32(H)))
			I = b + 688
			d8 = *(*int64)(unsafe.Add(a, uint32(I)))
			J = b + 680
			d9 = *(*int64)(unsafe.Add(a, uint32(J)))
			K = b + 672
			ea = *(*int64)(unsafe.Add(a, uint32(K)))
			L = b + 664
			eb = *(*int64)(unsafe.Add(a, uint32(L)))
			N = b + 656
			ec = *(*int64)(unsafe.Add(a, uint32(N)))
			O = b + 648
			ed = *(*int64)(unsafe.Add(a, uint32(O)))
			P = b + 640
			ee = *(*int64)(unsafe.Add(a, uint32(P)))
			Q = b + 632
			ef = *(*int64)(unsafe.Add(a, uint32(Q)))
			R = b + 624
			eg = *(*int64)(unsafe.Add(a, uint32(R)))
			S = b + 616
			eh = *(*int64)(unsafe.Add(a, uint32(S)))
			T = b + 608
			ei = *(*int64)(unsafe.Add(a, uint32(T)))
			U = b + 600
			ej = *(*int64)(unsafe.Add(a, uint32(U)))
			V = b + 592
			ek = *(*int64)(unsafe.Add(a, uint32(V)))
			W = b + 584
			el = *(*int64)(unsafe.Add(a, uint32(W)))
			X = b + 576
			em = *(*int64)(unsafe.Add(a, uint32(X)))
			Y = b + 568
			en = *(*int64)(unsafe.Add(a, uint32(Y)))
			Z = b + 560
			eo = *(*int64)(unsafe.Add(a, uint32(Z)))
			au = dC ^ en
			av = dD ^ em
			aw = dE ^ el
			ax = dF ^ ek
			ay = dG ^ ej
			az = dH ^ ei
			aA = dI ^ eh
			aB = dJ ^ eg
			aC = dK ^ ef
			aD = dL ^ ee
			aE = dM ^ ed
			aF = dN ^ ec
			aG = dO ^ eb
			aH = dP ^ ea
			aI = dQ ^ d9
			aJ = dR ^ d8
			aK = dS ^ d7
			aL = dT ^ d6
			aM = b2
			aN = dB ^ eo
			aO = b1
			bZ = dj
			for {
				b3 = *(*int64)(unsafe.Add(a, uint32(k)))
				b4 = aw ^ b3 ^ aB ^ aG ^ aL
				b5 = *(*int64)(unsafe.Add(a, uint32(h)))
				b6 = aN ^ b5 ^ ay ^ aD ^ aI
				s = 1
				t = b4 ^ base.I64_rotl(b6, s)
				*(*int64)(unsafe.Add(a, uint32(K))) = t ^ aH
				*(*int64)(unsafe.Add(a, uint32(Q))) = t ^ aC
				*(*int64)(unsafe.Add(a, uint32(V))) = t ^ ax
				*(*int64)(unsafe.Add(a, uint32(E))) = t ^ aM
				*(*int64)(unsafe.Add(a, uint32(f))) = t ^ aO
				b7 = *(*int64)(unsafe.Add(a, uint32(i)))
				b8 = au ^ b7 ^ az ^ aE ^ aJ
				b9 = aM ^ aO ^ ax ^ aC ^ aH
				u = base.I64_rotl(b8, s) ^ b9
				*(*int64)(unsafe.Add(a, uint32(J))) = u ^ aI
				*(*int64)(unsafe.Add(a, uint32(P))) = u ^ aD
				*(*int64)(unsafe.Add(a, uint32(U))) = u ^ ay
				*(*int64)(unsafe.Add(a, uint32(Z))) = u ^ aN
				ca = u ^ b5
				*(*int64)(unsafe.Add(a, uint32(h))) = ca
				cb = *(*int64)(unsafe.Add(a, uint32(j)))
				cc = av ^ cb ^ aA ^ aF ^ aK
				v = base.I64_rotl(cc, s) ^ b6
				*(*int64)(unsafe.Add(a, uint32(I))) = v ^ aJ
				*(*int64)(unsafe.Add(a, uint32(O))) = v ^ aE
				*(*int64)(unsafe.Add(a, uint32(T))) = v ^ az
				*(*int64)(unsafe.Add(a, uint32(Y))) = v ^ au
				*(*int64)(unsafe.Add(a, uint32(i))) = v ^ b7
				w = base.I64_rotl(b4, s) ^ b8
				*(*int64)(unsafe.Add(a, uint32(H))) = w ^ aK
				*(*int64)(unsafe.Add(a, uint32(N))) = w ^ aF
				*(*int64)(unsafe.Add(a, uint32(S))) = w ^ aA
				*(*int64)(unsafe.Add(a, uint32(X))) = w ^ av
				*(*int64)(unsafe.Add(a, uint32(j))) = w ^ cb
				x = cc ^ base.I64_rotl(b9, s)
				*(*int64)(unsafe.Add(a, uint32(k))) = b3 ^ x
				*(*int64)(unsafe.Add(a, uint32(W))) = x ^ aw
				*(*int64)(unsafe.Add(a, uint32(R))) = x ^ aB
				*(*int64)(unsafe.Add(a, uint32(L))) = x ^ aG
				*(*int64)(unsafe.Add(a, uint32(G))) = aL ^ x
				l = -96
				cd = ca
				for {
					gg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
					dl = 3
					dm = f + gg<<(uint(dl)%32)
					ep = *(*int64)(unsafe.Add(a, uint32(dm)))
					eq = int64(*(*uint32)(unsafe.Add(a, uint32(l)+uint32(_consts[243]))))
					*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_rotl(cd, eq)
					gh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244])))
					dn = f + gh<<(uint(dl)%32)
					er = *(*int64)(unsafe.Add(a, uint32(dn)))
					es = int64(*(*uint32)(unsafe.Add(a, uint32(l)+uint32(_consts[245]))))
					*(*int64)(unsafe.Add(a, uint32(dn))) = base.I64_rotl(ep, es)
					do = l + 8
					if do != 0 {
						l = do
						cd = er
						continue
					}
					break
					break
				}
				aP = *(*int64)(unsafe.Add(a, uint32(k)))
				aQ = *(*int64)(unsafe.Add(a, uint32(h)))
				aR = *(*int64)(unsafe.Add(a, uint32(f)))
				c = -1
				*(*int64)(unsafe.Add(a, uint32(k))) = aP ^ aQ&(aR^c)
				aS = *(*int64)(unsafe.Add(a, uint32(j)))
				*(*int64)(unsafe.Add(a, uint32(j))) = aR&(aP^c) ^ aS
				aT = *(*int64)(unsafe.Add(a, uint32(i)))
				*(*int64)(unsafe.Add(a, uint32(i))) = aP&(aS^c) ^ aT
				*(*int64)(unsafe.Add(a, uint32(h))) = aQ ^ aS&(aT^c)
				aU = *(*int64)(unsafe.Add(a, uint32(Y)))
				aV = *(*int64)(unsafe.Add(a, uint32(Z)))
				aW = *(*int64)(unsafe.Add(a, uint32(E)))
				ce = aU&(aV^c) ^ aW
				*(*int64)(unsafe.Add(a, uint32(E))) = ce
				aX = *(*int64)(unsafe.Add(a, uint32(X)))
				cf = aV ^ aX&(aU^c)
				*(*int64)(unsafe.Add(a, uint32(Z))) = cf
				aY = *(*int64)(unsafe.Add(a, uint32(W)))
				cg = aU ^ aY&(aX^c)
				*(*int64)(unsafe.Add(a, uint32(Y))) = cg
				ch = aX ^ aW&(aY^c)
				*(*int64)(unsafe.Add(a, uint32(X))) = ch
				ci = aY ^ aV&(aW^c)
				*(*int64)(unsafe.Add(a, uint32(W))) = ci
				aZ = *(*int64)(unsafe.Add(a, uint32(T)))
				a0 = *(*int64)(unsafe.Add(a, uint32(S)))
				a1 = *(*int64)(unsafe.Add(a, uint32(R)))
				a2 = *(*int64)(unsafe.Add(a, uint32(U)))
				a3 = *(*int64)(unsafe.Add(a, uint32(V)))
				cj = a1 ^ a2&(a3^c)
				*(*int64)(unsafe.Add(a, uint32(R))) = cj
				ck = a0 ^ a3&(a1^c)
				*(*int64)(unsafe.Add(a, uint32(S))) = ck
				cl = aZ ^ a1&(a0^c)
				*(*int64)(unsafe.Add(a, uint32(T))) = cl
				cm = a2 ^ a0&(aZ^c)
				*(*int64)(unsafe.Add(a, uint32(U))) = cm
				cn = a3 ^ aZ&(a2^c)
				*(*int64)(unsafe.Add(a, uint32(V))) = cn
				a4 = *(*int64)(unsafe.Add(a, uint32(O)))
				a5 = *(*int64)(unsafe.Add(a, uint32(N)))
				a6 = *(*int64)(unsafe.Add(a, uint32(L)))
				a7 = *(*int64)(unsafe.Add(a, uint32(P)))
				a8 = *(*int64)(unsafe.Add(a, uint32(Q)))
				co = a6 ^ a7&(a8^c)
				*(*int64)(unsafe.Add(a, uint32(L))) = co
				cp = a5 ^ a8&(a6^c)
				*(*int64)(unsafe.Add(a, uint32(N))) = cp
				cq = a4 ^ a6&(a5^c)
				*(*int64)(unsafe.Add(a, uint32(O))) = cq
				cr = a7 ^ a5&(a4^c)
				*(*int64)(unsafe.Add(a, uint32(P))) = cr
				cs = a8 ^ a4&(a7^c)
				*(*int64)(unsafe.Add(a, uint32(Q))) = cs
				a9 = *(*int64)(unsafe.Add(a, uint32(I)))
				ba = *(*int64)(unsafe.Add(a, uint32(H)))
				bb = *(*int64)(unsafe.Add(a, uint32(G)))
				bc = *(*int64)(unsafe.Add(a, uint32(J)))
				bd = *(*int64)(unsafe.Add(a, uint32(K)))
				ct = bb ^ bc&(bd^c)
				*(*int64)(unsafe.Add(a, uint32(G))) = ct
				cu = ba ^ bd&(bb^c)
				*(*int64)(unsafe.Add(a, uint32(H))) = cu
				cv = a9 ^ bb&(ba^c)
				*(*int64)(unsafe.Add(a, uint32(I))) = cv
				cw = bc ^ ba&(a9^c)
				*(*int64)(unsafe.Add(a, uint32(J))) = cw
				cx = bd ^ a9&(bc^c)
				*(*int64)(unsafe.Add(a, uint32(K))) = cx
				et = *(*int64)(unsafe.Add(a, uint32(bZ<<3)+uint32(_consts[242])))
				cy = aR ^ (aT&(aQ^c) ^ et)
				*(*int64)(unsafe.Add(a, uint32(f))) = cy
				dp = bZ + 1
				if dp != 24 {
					au = cg
					av = ch
					aw = ci
					ax = cn
					ay = cm
					az = cl
					aA = ck
					aB = cj
					aC = cs
					aD = cr
					aE = cq
					aF = cp
					aG = co
					aH = cx
					aI = cw
					aJ = cv
					aK = cu
					aL = ct
					aM = ce
					aN = cf
					aO = cy
					bZ = dp
					continue
				}
				break
				break
			}
			dq = di + -1
			if dq != 0 {
				bY = bY + 136
				di = dq
				continue
			}
			break
			break
		}
		eu = *(*int64)(unsafe.Add(a, uint32(b)+576))
		ev = *(*int64)(unsafe.Add(a, uint32(b)+568))
		ew = *(*int64)(unsafe.Add(a, uint32(b)+560))
		ex = *(*int64)(unsafe.Add(a, uint32(b)+552))
		ey = *(*int64)(unsafe.Add(a, uint32(b)+544))
		ez = *(*int64)(unsafe.Add(a, uint32(b)+536))
		eA = *(*int64)(unsafe.Add(a, uint32(b)+528))
		eB = *(*int64)(unsafe.Add(a, uint32(b)+520))
		eC = *(*int64)(unsafe.Add(a, uint32(b)+512))
		cz = eu
		cA = ev
		cB = ew
		cC = ex
		cD = ey
		cE = ez
		cF = eA
		cG = eB
		cH = eC
	}
	dr = 256
	ds = 0
	base.MemoryFill(m, b+dr, ds, dr)
	aa = l2 - dh*136
	if aa == ds {
	} else {
		base.MemoryCopy(m, b+256, l1+l2-aa, aa)
	}
	dt = 256
	gi = 6
	*(*uint8)(unsafe.Add(a, uint32(b+dt+aa))) = uint8(gi)
	eD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	eE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	eM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+368))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	eS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e1 ^ cz
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e0 ^ cA
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eZ ^ cB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eY ^ cC
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eX ^ cD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eW ^ cE
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eV ^ cF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eU ^ cG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eT ^ cH
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eS ^ e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eR ^ e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eQ ^ e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eP ^ e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eO ^ e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eN ^ e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eM ^ e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eL ^ e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eK ^ fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eJ ^ fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eI ^ fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eH ^ fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eG ^ fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eF ^ ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eE ^ fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eD ^ fh
	du = 0
	base.MemoryFill(m, b, du, dt)
	dv = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+135)) = uint8(dv)
	g = b + 512
	fi = *(*int64)(unsafe.Add(a, uint32(b+48)))
	fj = *(*int64)(unsafe.Add(a, uint32(b+56)))
	fk = *(*int64)(unsafe.Add(a, uint32(b+64)))
	fl = *(*int64)(unsafe.Add(a, uint32(b+72)))
	fm = *(*int64)(unsafe.Add(a, uint32(b+80)))
	fn = *(*int64)(unsafe.Add(a, uint32(b+88)))
	fo = *(*int64)(unsafe.Add(a, uint32(b+96)))
	fp = *(*int64)(unsafe.Add(a, uint32(b+104)))
	fq = *(*int64)(unsafe.Add(a, uint32(b+112)))
	fr = *(*int64)(unsafe.Add(a, uint32(b+120)))
	fs = *(*int64)(unsafe.Add(a, uint32(b+dv)))
	ft = *(*int64)(unsafe.Add(a, uint32(b+136)))
	fu = *(*int64)(unsafe.Add(a, uint32(b+144)))
	fv = *(*int64)(unsafe.Add(a, uint32(b+152)))
	fw = *(*int64)(unsafe.Add(a, uint32(b+160)))
	fx = *(*int64)(unsafe.Add(a, uint32(b+168)))
	fy = *(*int64)(unsafe.Add(a, uint32(b+176)))
	fz = *(*int64)(unsafe.Add(a, uint32(b+184)))
	fA = *(*int64)(unsafe.Add(a, uint32(b+192)))
	fB = *(*int64)(unsafe.Add(a, uint32(b+40)))
	fC = *(*int64)(unsafe.Add(a, uint32(b+32)))
	fD = *(*int64)(unsafe.Add(a, uint32(b+24)))
	fE = *(*int64)(unsafe.Add(a, uint32(b+16)))
	fF = *(*int64)(unsafe.Add(a, uint32(b+8)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)))
	fH = *(*int64)(unsafe.Add(a, uint32(g)))
	cI = fG ^ fH
	*(*int64)(unsafe.Add(a, uint32(g))) = cI
	n = b + 520
	fI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = fF ^ fI
	o = b + 528
	fJ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = fE ^ fJ
	p = b + 536
	fK = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = fD ^ fK
	q = b + 544
	fL = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fC ^ fL
	F = b + 552
	fM = *(*int64)(unsafe.Add(a, uint32(F)))
	cJ = fB ^ fM
	*(*int64)(unsafe.Add(a, uint32(F))) = cJ
	ab = b + 704
	fN = *(*int64)(unsafe.Add(a, uint32(ab)))
	ac = b + 696
	fO = *(*int64)(unsafe.Add(a, uint32(ac)))
	ad = b + 688
	fP = *(*int64)(unsafe.Add(a, uint32(ad)))
	ae = b + 680
	fQ = *(*int64)(unsafe.Add(a, uint32(ae)))
	af = b + 672
	fR = *(*int64)(unsafe.Add(a, uint32(af)))
	ag = b + 664
	fS = *(*int64)(unsafe.Add(a, uint32(ag)))
	ah = b + 656
	fT = *(*int64)(unsafe.Add(a, uint32(ah)))
	ai = b + 648
	fU = *(*int64)(unsafe.Add(a, uint32(ai)))
	aj = b + 640
	fV = *(*int64)(unsafe.Add(a, uint32(aj)))
	ak = b + 632
	fW = *(*int64)(unsafe.Add(a, uint32(ak)))
	al = b + 624
	fX = *(*int64)(unsafe.Add(a, uint32(al)))
	am = b + 616
	fY = *(*int64)(unsafe.Add(a, uint32(am)))
	an = b + 608
	fZ = *(*int64)(unsafe.Add(a, uint32(an)))
	ao = b + 600
	f0 = *(*int64)(unsafe.Add(a, uint32(ao)))
	ap = b + 592
	f1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	aq = b + 584
	f2 = *(*int64)(unsafe.Add(a, uint32(aq)))
	ar = b + 576
	f3 = *(*int64)(unsafe.Add(a, uint32(ar)))
	as = b + 568
	f4 = *(*int64)(unsafe.Add(a, uint32(as)))
	at = b + 560
	f5 = *(*int64)(unsafe.Add(a, uint32(at)))
	be = fj ^ f4
	bf = fk ^ f3
	bg = fl ^ f2
	bh = fm ^ f1
	bi = fn ^ f0
	bj = fo ^ fZ
	bk = fp ^ fY
	bl = fq ^ fX
	bm = fr ^ fW
	bn = fs ^ fV
	bo = ft ^ fU
	bp = fu ^ fT
	bq = fv ^ fS
	br = fw ^ fR
	bs = fx ^ fQ
	bt = fy ^ fP
	bu = fz ^ fO
	bv = fA ^ fN
	bw = cJ
	bx = fi ^ f5
	by = cI
	b0 = du
	for {
		cK = *(*int64)(unsafe.Add(a, uint32(q)))
		cL = bg ^ cK ^ bl ^ bq ^ bv
		cM = *(*int64)(unsafe.Add(a, uint32(n)))
		cN = bx ^ cM ^ bi ^ bn ^ bs
		y = 1
		z = cL ^ base.I64_rotl(cN, y)
		*(*int64)(unsafe.Add(a, uint32(af))) = z ^ br
		*(*int64)(unsafe.Add(a, uint32(ak))) = z ^ bm
		*(*int64)(unsafe.Add(a, uint32(ap))) = z ^ bh
		*(*int64)(unsafe.Add(a, uint32(F))) = z ^ bw
		*(*int64)(unsafe.Add(a, uint32(g))) = z ^ by
		cO = *(*int64)(unsafe.Add(a, uint32(o)))
		cP = be ^ cO ^ bj ^ bo ^ bt
		cQ = bw ^ by ^ bh ^ bm ^ br
		A = base.I64_rotl(cP, y) ^ cQ
		*(*int64)(unsafe.Add(a, uint32(ae))) = A ^ bs
		*(*int64)(unsafe.Add(a, uint32(aj))) = A ^ bn
		*(*int64)(unsafe.Add(a, uint32(ao))) = A ^ bi
		*(*int64)(unsafe.Add(a, uint32(at))) = A ^ bx
		cR = A ^ cM
		*(*int64)(unsafe.Add(a, uint32(n))) = cR
		cS = *(*int64)(unsafe.Add(a, uint32(p)))
		cT = bf ^ cS ^ bk ^ bp ^ bu
		B = base.I64_rotl(cT, y) ^ cN
		*(*int64)(unsafe.Add(a, uint32(ad))) = B ^ bt
		*(*int64)(unsafe.Add(a, uint32(ai))) = B ^ bo
		*(*int64)(unsafe.Add(a, uint32(an))) = B ^ bj
		*(*int64)(unsafe.Add(a, uint32(as))) = B ^ be
		*(*int64)(unsafe.Add(a, uint32(o))) = B ^ cO
		C = base.I64_rotl(cL, y) ^ cP
		*(*int64)(unsafe.Add(a, uint32(ac))) = C ^ bu
		*(*int64)(unsafe.Add(a, uint32(ah))) = C ^ bp
		*(*int64)(unsafe.Add(a, uint32(am))) = C ^ bk
		*(*int64)(unsafe.Add(a, uint32(ar))) = C ^ bf
		*(*int64)(unsafe.Add(a, uint32(p))) = C ^ cS
		D = cT ^ base.I64_rotl(cQ, y)
		*(*int64)(unsafe.Add(a, uint32(q))) = cK ^ D
		*(*int64)(unsafe.Add(a, uint32(aq))) = D ^ bg
		*(*int64)(unsafe.Add(a, uint32(al))) = D ^ bl
		*(*int64)(unsafe.Add(a, uint32(ag))) = D ^ bq
		*(*int64)(unsafe.Add(a, uint32(ab))) = bv ^ D
		r = -96
		cU = cR
		for {
			gj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
			dw = 3
			dx = g + gj<<(uint(dw)%32)
			f6 = *(*int64)(unsafe.Add(a, uint32(dx)))
			f7 = int64(*(*uint32)(unsafe.Add(a, uint32(r)+uint32(_consts[243]))))
			*(*int64)(unsafe.Add(a, uint32(dx))) = base.I64_rotl(cU, f7)
			gk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[244])))
			dy = g + gk<<(uint(dw)%32)
			f8 = *(*int64)(unsafe.Add(a, uint32(dy)))
			f9 = int64(*(*uint32)(unsafe.Add(a, uint32(r)+uint32(_consts[245]))))
			*(*int64)(unsafe.Add(a, uint32(dy))) = base.I64_rotl(f6, f9)
			dz = r + 8
			if dz != 0 {
				r = dz
				cU = f8
				continue
			}
			break
			break
		}
		bz = *(*int64)(unsafe.Add(a, uint32(q)))
		bA = *(*int64)(unsafe.Add(a, uint32(n)))
		bB = *(*int64)(unsafe.Add(a, uint32(g)))
		d = -1
		*(*int64)(unsafe.Add(a, uint32(q))) = bz ^ bA&(bB^d)
		bC = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(p))) = bB&(bz^d) ^ bC
		bD = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(o))) = bz&(bC^d) ^ bD
		*(*int64)(unsafe.Add(a, uint32(n))) = bA ^ bC&(bD^d)
		bE = *(*int64)(unsafe.Add(a, uint32(as)))
		bF = *(*int64)(unsafe.Add(a, uint32(at)))
		bG = *(*int64)(unsafe.Add(a, uint32(F)))
		cV = bE&(bF^d) ^ bG
		*(*int64)(unsafe.Add(a, uint32(F))) = cV
		bH = *(*int64)(unsafe.Add(a, uint32(ar)))
		cW = bF ^ bH&(bE^d)
		*(*int64)(unsafe.Add(a, uint32(at))) = cW
		bI = *(*int64)(unsafe.Add(a, uint32(aq)))
		cX = bE ^ bI&(bH^d)
		*(*int64)(unsafe.Add(a, uint32(as))) = cX
		cY = bH ^ bG&(bI^d)
		*(*int64)(unsafe.Add(a, uint32(ar))) = cY
		cZ = bI ^ bF&(bG^d)
		*(*int64)(unsafe.Add(a, uint32(aq))) = cZ
		bJ = *(*int64)(unsafe.Add(a, uint32(an)))
		bK = *(*int64)(unsafe.Add(a, uint32(am)))
		bL = *(*int64)(unsafe.Add(a, uint32(al)))
		bM = *(*int64)(unsafe.Add(a, uint32(ao)))
		bN = *(*int64)(unsafe.Add(a, uint32(ap)))
		c0 = bL ^ bM&(bN^d)
		*(*int64)(unsafe.Add(a, uint32(al))) = c0
		c1 = bK ^ bN&(bL^d)
		*(*int64)(unsafe.Add(a, uint32(am))) = c1
		c2 = bJ ^ bL&(bK^d)
		*(*int64)(unsafe.Add(a, uint32(an))) = c2
		c3 = bM ^ bK&(bJ^d)
		*(*int64)(unsafe.Add(a, uint32(ao))) = c3
		c4 = bN ^ bJ&(bM^d)
		*(*int64)(unsafe.Add(a, uint32(ap))) = c4
		bO = *(*int64)(unsafe.Add(a, uint32(ai)))
		bP = *(*int64)(unsafe.Add(a, uint32(ah)))
		bQ = *(*int64)(unsafe.Add(a, uint32(ag)))
		bR = *(*int64)(unsafe.Add(a, uint32(aj)))
		bS = *(*int64)(unsafe.Add(a, uint32(ak)))
		c5 = bQ ^ bR&(bS^d)
		*(*int64)(unsafe.Add(a, uint32(ag))) = c5
		c6 = bP ^ bS&(bQ^d)
		*(*int64)(unsafe.Add(a, uint32(ah))) = c6
		c7 = bO ^ bQ&(bP^d)
		*(*int64)(unsafe.Add(a, uint32(ai))) = c7
		c8 = bR ^ bP&(bO^d)
		*(*int64)(unsafe.Add(a, uint32(aj))) = c8
		c9 = bS ^ bO&(bR^d)
		*(*int64)(unsafe.Add(a, uint32(ak))) = c9
		bT = *(*int64)(unsafe.Add(a, uint32(ad)))
		bU = *(*int64)(unsafe.Add(a, uint32(ac)))
		bV = *(*int64)(unsafe.Add(a, uint32(ab)))
		bW = *(*int64)(unsafe.Add(a, uint32(ae)))
		bX = *(*int64)(unsafe.Add(a, uint32(af)))
		da = bV ^ bW&(bX^d)
		*(*int64)(unsafe.Add(a, uint32(ab))) = da
		db = bU ^ bX&(bV^d)
		*(*int64)(unsafe.Add(a, uint32(ac))) = db
		dc = bT ^ bV&(bU^d)
		*(*int64)(unsafe.Add(a, uint32(ad))) = dc
		dd = bW ^ bU&(bT^d)
		*(*int64)(unsafe.Add(a, uint32(ae))) = dd
		de = bX ^ bT&(bW^d)
		*(*int64)(unsafe.Add(a, uint32(af))) = de
		ga = *(*int64)(unsafe.Add(a, uint32(b0<<3)+uint32(_consts[242])))
		df = bB ^ (bD&(bA^d) ^ ga)
		*(*int64)(unsafe.Add(a, uint32(g))) = df
		dA = b0 + 1
		if dA != 24 {
			be = cX
			bf = cY
			bg = cZ
			bh = c4
			bi = c3
			bj = c2
			bk = c1
			bl = c0
			bm = c9
			bn = c8
			bo = c7
			bp = c6
			bq = c5
			br = de
			bs = dd
			bt = dc
			bu = db
			bv = da
			bw = cV
			bx = cW
			by = df
			b0 = dA
			continue
		}
		break
		break
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ge
	m.G0 = b + 720
	return
}
func Fn8813(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, b1, d1, d2, d3, d4 int64
	var d5, b2, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, b3, b4, b5, b6, s, t int64
	var b7, b8, b9, u, ca, cb, cc, v, w, x, cd, ep, eq, er, es, aP int64
	var aQ, aR, c, aS, aT, aU, aV, aW, ce, aX, cf, aY, cg, ch, ci, aZ int64
	var a0, a1, a2, a3, cj, ck, cl, cm, cn, a4, a5, a6, a7, a8, co, cp int64
	var cq, cr, cs, a9, ba, bb, bc, bd, ct, cu, cv, cw, cx, et, cy, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, cI, fI, fJ, fK, fL, fM, cJ, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, cK, cL, cM, cN, y, z, cO, cP, cQ, A, cR, cS, cT int64
	var B, C, D, cU, f6, f7, f8, f9, bz, bA, bB, d, bC, bD, bE, bF int64
	var bG, cV, bH, cW, bI, cX, cY, cZ, bJ, bK, bL, bM, bN, c0, c1, c2 int64
	var c3, c4, bO, bP, bQ, bR, bS, c5, c6, c7, c8, c9, bT, bU, bV, bW int64
	var bX, da, db, dc, dd, de, ga, df, gb, gc, gd, ge, gf, gg int64
	var gh, b, dg, dh, bY, di, dj, dk, f, h, i, j, k, E, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, bZ, l, gi, dl, dm, gj, dn, do, dp, dq, dr, ds, aa, dt, gk int32
	var du, dv, g, n, o, p, q, F, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, b0, r, gl, dw, dx int32
	var gm, dy, dz, dA int32
	e = 0
	gh = m.G0
	b = gh - 720
	m.G0 = b
	base.MemoryFill(m, b+512, int32(0), int32(200))
	dg = 104
	dh = base.I32_div_u_s(l2, dg)
	if uint32(l2) < uint32(dg) {
		cz = e
		cA = e
		cB = e
		cC = e
		cD = e
		cE = e
		cF = e
		cG = e
		cH = e
	} else {
		bY = l1
		di = dh
		for {
			dj = 0
			base.MemoryFill(m, b+360, dj, int32(152))
			dk = b + 256
			base.MemoryCopy(m, dk, bY, int32(104))
			f = b + 512
			dB = *(*int64)(unsafe.Add(a, uint32(b+304)))
			dC = *(*int64)(unsafe.Add(a, uint32(b+312)))
			dD = *(*int64)(unsafe.Add(a, uint32(b+320)))
			dE = *(*int64)(unsafe.Add(a, uint32(b+328)))
			dF = *(*int64)(unsafe.Add(a, uint32(b+336)))
			dG = *(*int64)(unsafe.Add(a, uint32(b+344)))
			dH = *(*int64)(unsafe.Add(a, uint32(b+352)))
			dI = *(*int64)(unsafe.Add(a, uint32(b+360)))
			dJ = *(*int64)(unsafe.Add(a, uint32(b+368)))
			dK = *(*int64)(unsafe.Add(a, uint32(b+376)))
			dL = *(*int64)(unsafe.Add(a, uint32(b+384)))
			dM = *(*int64)(unsafe.Add(a, uint32(b+392)))
			dN = *(*int64)(unsafe.Add(a, uint32(b+400)))
			dO = *(*int64)(unsafe.Add(a, uint32(b+408)))
			dP = *(*int64)(unsafe.Add(a, uint32(b+416)))
			dQ = *(*int64)(unsafe.Add(a, uint32(b+424)))
			dR = *(*int64)(unsafe.Add(a, uint32(b+432)))
			dS = *(*int64)(unsafe.Add(a, uint32(b+440)))
			dT = *(*int64)(unsafe.Add(a, uint32(b+448)))
			dU = *(*int64)(unsafe.Add(a, uint32(b+296)))
			dV = *(*int64)(unsafe.Add(a, uint32(b+288)))
			dW = *(*int64)(unsafe.Add(a, uint32(b+280)))
			dX = *(*int64)(unsafe.Add(a, uint32(b+272)))
			dY = *(*int64)(unsafe.Add(a, uint32(b+264)))
			dZ = *(*int64)(unsafe.Add(a, uint32(dk)))
			d0 = *(*int64)(unsafe.Add(a, uint32(f)))
			b1 = dZ ^ d0
			*(*int64)(unsafe.Add(a, uint32(f))) = b1
			h = b + 520
			d1 = *(*int64)(unsafe.Add(a, uint32(h)))
			*(*int64)(unsafe.Add(a, uint32(h))) = dY ^ d1
			i = b + 528
			d2 = *(*int64)(unsafe.Add(a, uint32(i)))
			*(*int64)(unsafe.Add(a, uint32(i))) = dX ^ d2
			j = b + 536
			d3 = *(*int64)(unsafe.Add(a, uint32(j)))
			*(*int64)(unsafe.Add(a, uint32(j))) = dW ^ d3
			k = b + 544
			d4 = *(*int64)(unsafe.Add(a, uint32(k)))
			*(*int64)(unsafe.Add(a, uint32(k))) = dV ^ d4
			E = b + 552
			d5 = *(*int64)(unsafe.Add(a, uint32(E)))
			b2 = dU ^ d5
			*(*int64)(unsafe.Add(a, uint32(E))) = b2
			G = b + 704
			d6 = *(*int64)(unsafe.Add(a, uint32(G)))
			H = b + 696
			d7 = *(*int64)(unsafe.Add(a, uint32(H)))
			I = b + 688
			d8 = *(*int64)(unsafe.Add(a, uint32(I)))
			J = b + 680
			d9 = *(*int64)(unsafe.Add(a, uint32(J)))
			K = b + 672
			ea = *(*int64)(unsafe.Add(a, uint32(K)))
			L = b + 664
			eb = *(*int64)(unsafe.Add(a, uint32(L)))
			N = b + 656
			ec = *(*int64)(unsafe.Add(a, uint32(N)))
			O = b + 648
			ed = *(*int64)(unsafe.Add(a, uint32(O)))
			P = b + 640
			ee = *(*int64)(unsafe.Add(a, uint32(P)))
			Q = b + 632
			ef = *(*int64)(unsafe.Add(a, uint32(Q)))
			R = b + 624
			eg = *(*int64)(unsafe.Add(a, uint32(R)))
			S = b + 616
			eh = *(*int64)(unsafe.Add(a, uint32(S)))
			T = b + 608
			ei = *(*int64)(unsafe.Add(a, uint32(T)))
			U = b + 600
			ej = *(*int64)(unsafe.Add(a, uint32(U)))
			V = b + 592
			ek = *(*int64)(unsafe.Add(a, uint32(V)))
			W = b + 584
			el = *(*int64)(unsafe.Add(a, uint32(W)))
			X = b + 576
			em = *(*int64)(unsafe.Add(a, uint32(X)))
			Y = b + 568
			en = *(*int64)(unsafe.Add(a, uint32(Y)))
			Z = b + 560
			eo = *(*int64)(unsafe.Add(a, uint32(Z)))
			au = dC ^ en
			av = dD ^ em
			aw = dE ^ el
			ax = dF ^ ek
			ay = dG ^ ej
			az = dH ^ ei
			aA = dI ^ eh
			aB = dJ ^ eg
			aC = dK ^ ef
			aD = dL ^ ee
			aE = dM ^ ed
			aF = dN ^ ec
			aG = dO ^ eb
			aH = dP ^ ea
			aI = dQ ^ d9
			aJ = dR ^ d8
			aK = dS ^ d7
			aL = dT ^ d6
			aM = b2
			aN = dB ^ eo
			aO = b1
			bZ = dj
			for {
				b3 = *(*int64)(unsafe.Add(a, uint32(k)))
				b4 = aw ^ b3 ^ aB ^ aG ^ aL
				b5 = *(*int64)(unsafe.Add(a, uint32(h)))
				b6 = aN ^ b5 ^ ay ^ aD ^ aI
				s = 1
				t = b4 ^ base.I64_rotl(b6, s)
				*(*int64)(unsafe.Add(a, uint32(K))) = t ^ aH
				*(*int64)(unsafe.Add(a, uint32(Q))) = t ^ aC
				*(*int64)(unsafe.Add(a, uint32(V))) = t ^ ax
				*(*int64)(unsafe.Add(a, uint32(E))) = t ^ aM
				*(*int64)(unsafe.Add(a, uint32(f))) = t ^ aO
				b7 = *(*int64)(unsafe.Add(a, uint32(i)))
				b8 = au ^ b7 ^ az ^ aE ^ aJ
				b9 = aM ^ aO ^ ax ^ aC ^ aH
				u = base.I64_rotl(b8, s) ^ b9
				*(*int64)(unsafe.Add(a, uint32(J))) = u ^ aI
				*(*int64)(unsafe.Add(a, uint32(P))) = u ^ aD
				*(*int64)(unsafe.Add(a, uint32(U))) = u ^ ay
				*(*int64)(unsafe.Add(a, uint32(Z))) = u ^ aN
				ca = u ^ b5
				*(*int64)(unsafe.Add(a, uint32(h))) = ca
				cb = *(*int64)(unsafe.Add(a, uint32(j)))
				cc = av ^ cb ^ aA ^ aF ^ aK
				v = base.I64_rotl(cc, s) ^ b6
				*(*int64)(unsafe.Add(a, uint32(I))) = v ^ aJ
				*(*int64)(unsafe.Add(a, uint32(O))) = v ^ aE
				*(*int64)(unsafe.Add(a, uint32(T))) = v ^ az
				*(*int64)(unsafe.Add(a, uint32(Y))) = v ^ au
				*(*int64)(unsafe.Add(a, uint32(i))) = v ^ b7
				w = base.I64_rotl(b4, s) ^ b8
				*(*int64)(unsafe.Add(a, uint32(H))) = w ^ aK
				*(*int64)(unsafe.Add(a, uint32(N))) = w ^ aF
				*(*int64)(unsafe.Add(a, uint32(S))) = w ^ aA
				*(*int64)(unsafe.Add(a, uint32(X))) = w ^ av
				*(*int64)(unsafe.Add(a, uint32(j))) = w ^ cb
				x = cc ^ base.I64_rotl(b9, s)
				*(*int64)(unsafe.Add(a, uint32(k))) = b3 ^ x
				*(*int64)(unsafe.Add(a, uint32(W))) = x ^ aw
				*(*int64)(unsafe.Add(a, uint32(R))) = x ^ aB
				*(*int64)(unsafe.Add(a, uint32(L))) = x ^ aG
				*(*int64)(unsafe.Add(a, uint32(G))) = aL ^ x
				l = -96
				cd = ca
				for {
					gi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
					dl = 3
					dm = f + gi<<(uint(dl)%32)
					ep = *(*int64)(unsafe.Add(a, uint32(dm)))
					eq = int64(*(*uint32)(unsafe.Add(a, uint32(l)+uint32(_consts[243]))))
					*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_rotl(cd, eq)
					gj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[244])))
					dn = f + gj<<(uint(dl)%32)
					er = *(*int64)(unsafe.Add(a, uint32(dn)))
					es = int64(*(*uint32)(unsafe.Add(a, uint32(l)+uint32(_consts[245]))))
					*(*int64)(unsafe.Add(a, uint32(dn))) = base.I64_rotl(ep, es)
					do = l + 8
					if do != 0 {
						l = do
						cd = er
						continue
					}
					break
					break
				}
				aP = *(*int64)(unsafe.Add(a, uint32(k)))
				aQ = *(*int64)(unsafe.Add(a, uint32(h)))
				aR = *(*int64)(unsafe.Add(a, uint32(f)))
				c = -1
				*(*int64)(unsafe.Add(a, uint32(k))) = aP ^ aQ&(aR^c)
				aS = *(*int64)(unsafe.Add(a, uint32(j)))
				*(*int64)(unsafe.Add(a, uint32(j))) = aR&(aP^c) ^ aS
				aT = *(*int64)(unsafe.Add(a, uint32(i)))
				*(*int64)(unsafe.Add(a, uint32(i))) = aP&(aS^c) ^ aT
				*(*int64)(unsafe.Add(a, uint32(h))) = aQ ^ aS&(aT^c)
				aU = *(*int64)(unsafe.Add(a, uint32(Y)))
				aV = *(*int64)(unsafe.Add(a, uint32(Z)))
				aW = *(*int64)(unsafe.Add(a, uint32(E)))
				ce = aU&(aV^c) ^ aW
				*(*int64)(unsafe.Add(a, uint32(E))) = ce
				aX = *(*int64)(unsafe.Add(a, uint32(X)))
				cf = aV ^ aX&(aU^c)
				*(*int64)(unsafe.Add(a, uint32(Z))) = cf
				aY = *(*int64)(unsafe.Add(a, uint32(W)))
				cg = aU ^ aY&(aX^c)
				*(*int64)(unsafe.Add(a, uint32(Y))) = cg
				ch = aX ^ aW&(aY^c)
				*(*int64)(unsafe.Add(a, uint32(X))) = ch
				ci = aY ^ aV&(aW^c)
				*(*int64)(unsafe.Add(a, uint32(W))) = ci
				aZ = *(*int64)(unsafe.Add(a, uint32(T)))
				a0 = *(*int64)(unsafe.Add(a, uint32(S)))
				a1 = *(*int64)(unsafe.Add(a, uint32(R)))
				a2 = *(*int64)(unsafe.Add(a, uint32(U)))
				a3 = *(*int64)(unsafe.Add(a, uint32(V)))
				cj = a1 ^ a2&(a3^c)
				*(*int64)(unsafe.Add(a, uint32(R))) = cj
				ck = a0 ^ a3&(a1^c)
				*(*int64)(unsafe.Add(a, uint32(S))) = ck
				cl = aZ ^ a1&(a0^c)
				*(*int64)(unsafe.Add(a, uint32(T))) = cl
				cm = a2 ^ a0&(aZ^c)
				*(*int64)(unsafe.Add(a, uint32(U))) = cm
				cn = a3 ^ aZ&(a2^c)
				*(*int64)(unsafe.Add(a, uint32(V))) = cn
				a4 = *(*int64)(unsafe.Add(a, uint32(O)))
				a5 = *(*int64)(unsafe.Add(a, uint32(N)))
				a6 = *(*int64)(unsafe.Add(a, uint32(L)))
				a7 = *(*int64)(unsafe.Add(a, uint32(P)))
				a8 = *(*int64)(unsafe.Add(a, uint32(Q)))
				co = a6 ^ a7&(a8^c)
				*(*int64)(unsafe.Add(a, uint32(L))) = co
				cp = a5 ^ a8&(a6^c)
				*(*int64)(unsafe.Add(a, uint32(N))) = cp
				cq = a4 ^ a6&(a5^c)
				*(*int64)(unsafe.Add(a, uint32(O))) = cq
				cr = a7 ^ a5&(a4^c)
				*(*int64)(unsafe.Add(a, uint32(P))) = cr
				cs = a8 ^ a4&(a7^c)
				*(*int64)(unsafe.Add(a, uint32(Q))) = cs
				a9 = *(*int64)(unsafe.Add(a, uint32(I)))
				ba = *(*int64)(unsafe.Add(a, uint32(H)))
				bb = *(*int64)(unsafe.Add(a, uint32(G)))
				bc = *(*int64)(unsafe.Add(a, uint32(J)))
				bd = *(*int64)(unsafe.Add(a, uint32(K)))
				ct = bb ^ bc&(bd^c)
				*(*int64)(unsafe.Add(a, uint32(G))) = ct
				cu = ba ^ bd&(bb^c)
				*(*int64)(unsafe.Add(a, uint32(H))) = cu
				cv = a9 ^ bb&(ba^c)
				*(*int64)(unsafe.Add(a, uint32(I))) = cv
				cw = bc ^ ba&(a9^c)
				*(*int64)(unsafe.Add(a, uint32(J))) = cw
				cx = bd ^ a9&(bc^c)
				*(*int64)(unsafe.Add(a, uint32(K))) = cx
				et = *(*int64)(unsafe.Add(a, uint32(bZ<<3)+uint32(_consts[242])))
				cy = aR ^ (aT&(aQ^c) ^ et)
				*(*int64)(unsafe.Add(a, uint32(f))) = cy
				dp = bZ + 1
				if dp != 24 {
					au = cg
					av = ch
					aw = ci
					ax = cn
					ay = cm
					az = cl
					aA = ck
					aB = cj
					aC = cs
					aD = cr
					aE = cq
					aF = cp
					aG = co
					aH = cx
					aI = cw
					aJ = cv
					aK = cu
					aL = ct
					aM = ce
					aN = cf
					aO = cy
					bZ = dp
					continue
				}
				break
				break
			}
			dq = di + -1
			if dq != 0 {
				bY = bY + 104
				di = dq
				continue
			}
			break
			break
		}
		eu = *(*int64)(unsafe.Add(a, uint32(b)+576))
		ev = *(*int64)(unsafe.Add(a, uint32(b)+568))
		ew = *(*int64)(unsafe.Add(a, uint32(b)+560))
		ex = *(*int64)(unsafe.Add(a, uint32(b)+552))
		ey = *(*int64)(unsafe.Add(a, uint32(b)+544))
		ez = *(*int64)(unsafe.Add(a, uint32(b)+536))
		eA = *(*int64)(unsafe.Add(a, uint32(b)+528))
		eB = *(*int64)(unsafe.Add(a, uint32(b)+520))
		eC = *(*int64)(unsafe.Add(a, uint32(b)+512))
		cz = eu
		cA = ev
		cB = ew
		cC = ex
		cD = ey
		cE = ez
		cF = eA
		cG = eB
		cH = eC
	}
	dr = 256
	ds = 0
	base.MemoryFill(m, b+dr, ds, dr)
	aa = l2 - dh*104
	if aa == ds {
	} else {
		base.MemoryCopy(m, b+256, l1+l2-aa, aa)
	}
	dt = 256
	gk = 6
	*(*uint8)(unsafe.Add(a, uint32(b+dt+aa))) = uint8(gk)
	eD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	eE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	eM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+368))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	eS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e1 ^ cz
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e0 ^ cA
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eZ ^ cB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eY ^ cC
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eX ^ cD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eW ^ cE
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eV ^ cF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eU ^ cG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eT ^ cH
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eS ^ e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eR ^ e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eQ ^ e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eP ^ e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eO ^ e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eN ^ e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eM ^ e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eL ^ e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eK ^ fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eJ ^ fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eI ^ fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eH ^ fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eG ^ fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eF ^ ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eE ^ fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eD ^ fh
	du = 0
	base.MemoryFill(m, b, du, dt)
	dv = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+103)) = uint8(dv)
	g = b + 512
	fi = *(*int64)(unsafe.Add(a, uint32(b+48)))
	fj = *(*int64)(unsafe.Add(a, uint32(b+56)))
	fk = *(*int64)(unsafe.Add(a, uint32(b+64)))
	fl = *(*int64)(unsafe.Add(a, uint32(b+72)))
	fm = *(*int64)(unsafe.Add(a, uint32(b+80)))
	fn = *(*int64)(unsafe.Add(a, uint32(b+88)))
	fo = *(*int64)(unsafe.Add(a, uint32(b+96)))
	fp = *(*int64)(unsafe.Add(a, uint32(b+104)))
	fq = *(*int64)(unsafe.Add(a, uint32(b+112)))
	fr = *(*int64)(unsafe.Add(a, uint32(b+120)))
	fs = *(*int64)(unsafe.Add(a, uint32(b+dv)))
	ft = *(*int64)(unsafe.Add(a, uint32(b+136)))
	fu = *(*int64)(unsafe.Add(a, uint32(b+144)))
	fv = *(*int64)(unsafe.Add(a, uint32(b+152)))
	fw = *(*int64)(unsafe.Add(a, uint32(b+160)))
	fx = *(*int64)(unsafe.Add(a, uint32(b+168)))
	fy = *(*int64)(unsafe.Add(a, uint32(b+176)))
	fz = *(*int64)(unsafe.Add(a, uint32(b+184)))
	fA = *(*int64)(unsafe.Add(a, uint32(b+192)))
	fB = *(*int64)(unsafe.Add(a, uint32(b+40)))
	fC = *(*int64)(unsafe.Add(a, uint32(b+32)))
	fD = *(*int64)(unsafe.Add(a, uint32(b+24)))
	fE = *(*int64)(unsafe.Add(a, uint32(b+16)))
	fF = *(*int64)(unsafe.Add(a, uint32(b+8)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)))
	fH = *(*int64)(unsafe.Add(a, uint32(g)))
	cI = fG ^ fH
	*(*int64)(unsafe.Add(a, uint32(g))) = cI
	n = b + 520
	fI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = fF ^ fI
	o = b + 528
	fJ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = fE ^ fJ
	p = b + 536
	fK = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = fD ^ fK
	q = b + 544
	fL = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fC ^ fL
	F = b + 552
	fM = *(*int64)(unsafe.Add(a, uint32(F)))
	cJ = fB ^ fM
	*(*int64)(unsafe.Add(a, uint32(F))) = cJ
	ab = b + 704
	fN = *(*int64)(unsafe.Add(a, uint32(ab)))
	ac = b + 696
	fO = *(*int64)(unsafe.Add(a, uint32(ac)))
	ad = b + 688
	fP = *(*int64)(unsafe.Add(a, uint32(ad)))
	ae = b + 680
	fQ = *(*int64)(unsafe.Add(a, uint32(ae)))
	af = b + 672
	fR = *(*int64)(unsafe.Add(a, uint32(af)))
	ag = b + 664
	fS = *(*int64)(unsafe.Add(a, uint32(ag)))
	ah = b + 656
	fT = *(*int64)(unsafe.Add(a, uint32(ah)))
	ai = b + 648
	fU = *(*int64)(unsafe.Add(a, uint32(ai)))
	aj = b + 640
	fV = *(*int64)(unsafe.Add(a, uint32(aj)))
	ak = b + 632
	fW = *(*int64)(unsafe.Add(a, uint32(ak)))
	al = b + 624
	fX = *(*int64)(unsafe.Add(a, uint32(al)))
	am = b + 616
	fY = *(*int64)(unsafe.Add(a, uint32(am)))
	an = b + 608
	fZ = *(*int64)(unsafe.Add(a, uint32(an)))
	ao = b + 600
	f0 = *(*int64)(unsafe.Add(a, uint32(ao)))
	ap = b + 592
	f1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	aq = b + 584
	f2 = *(*int64)(unsafe.Add(a, uint32(aq)))
	ar = b + 576
	f3 = *(*int64)(unsafe.Add(a, uint32(ar)))
	as = b + 568
	f4 = *(*int64)(unsafe.Add(a, uint32(as)))
	at = b + 560
	f5 = *(*int64)(unsafe.Add(a, uint32(at)))
	be = fj ^ f4
	bf = fk ^ f3
	bg = fl ^ f2
	bh = fm ^ f1
	bi = fn ^ f0
	bj = fo ^ fZ
	bk = fp ^ fY
	bl = fq ^ fX
	bm = fr ^ fW
	bn = fs ^ fV
	bo = ft ^ fU
	bp = fu ^ fT
	bq = fv ^ fS
	br = fw ^ fR
	bs = fx ^ fQ
	bt = fy ^ fP
	bu = fz ^ fO
	bv = fA ^ fN
	bw = cJ
	bx = fi ^ f5
	by = cI
	b0 = du
	for {
		cK = *(*int64)(unsafe.Add(a, uint32(q)))
		cL = bg ^ cK ^ bl ^ bq ^ bv
		cM = *(*int64)(unsafe.Add(a, uint32(n)))
		cN = bx ^ cM ^ bi ^ bn ^ bs
		y = 1
		z = cL ^ base.I64_rotl(cN, y)
		*(*int64)(unsafe.Add(a, uint32(af))) = z ^ br
		*(*int64)(unsafe.Add(a, uint32(ak))) = z ^ bm
		*(*int64)(unsafe.Add(a, uint32(ap))) = z ^ bh
		*(*int64)(unsafe.Add(a, uint32(F))) = z ^ bw
		*(*int64)(unsafe.Add(a, uint32(g))) = z ^ by
		cO = *(*int64)(unsafe.Add(a, uint32(o)))
		cP = be ^ cO ^ bj ^ bo ^ bt
		cQ = bw ^ by ^ bh ^ bm ^ br
		A = base.I64_rotl(cP, y) ^ cQ
		*(*int64)(unsafe.Add(a, uint32(ae))) = A ^ bs
		*(*int64)(unsafe.Add(a, uint32(aj))) = A ^ bn
		*(*int64)(unsafe.Add(a, uint32(ao))) = A ^ bi
		*(*int64)(unsafe.Add(a, uint32(at))) = A ^ bx
		cR = A ^ cM
		*(*int64)(unsafe.Add(a, uint32(n))) = cR
		cS = *(*int64)(unsafe.Add(a, uint32(p)))
		cT = bf ^ cS ^ bk ^ bp ^ bu
		B = base.I64_rotl(cT, y) ^ cN
		*(*int64)(unsafe.Add(a, uint32(ad))) = B ^ bt
		*(*int64)(unsafe.Add(a, uint32(ai))) = B ^ bo
		*(*int64)(unsafe.Add(a, uint32(an))) = B ^ bj
		*(*int64)(unsafe.Add(a, uint32(as))) = B ^ be
		*(*int64)(unsafe.Add(a, uint32(o))) = B ^ cO
		C = base.I64_rotl(cL, y) ^ cP
		*(*int64)(unsafe.Add(a, uint32(ac))) = C ^ bu
		*(*int64)(unsafe.Add(a, uint32(ah))) = C ^ bp
		*(*int64)(unsafe.Add(a, uint32(am))) = C ^ bk
		*(*int64)(unsafe.Add(a, uint32(ar))) = C ^ bf
		*(*int64)(unsafe.Add(a, uint32(p))) = C ^ cS
		D = cT ^ base.I64_rotl(cQ, y)
		*(*int64)(unsafe.Add(a, uint32(q))) = cK ^ D
		*(*int64)(unsafe.Add(a, uint32(aq))) = D ^ bg
		*(*int64)(unsafe.Add(a, uint32(al))) = D ^ bl
		*(*int64)(unsafe.Add(a, uint32(ag))) = D ^ bq
		*(*int64)(unsafe.Add(a, uint32(ab))) = bv ^ D
		r = -96
		cU = cR
		for {
			gl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
			dw = 3
			dx = g + gl<<(uint(dw)%32)
			f6 = *(*int64)(unsafe.Add(a, uint32(dx)))
			f7 = int64(*(*uint32)(unsafe.Add(a, uint32(r)+uint32(_consts[243]))))
			*(*int64)(unsafe.Add(a, uint32(dx))) = base.I64_rotl(cU, f7)
			gm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[244])))
			dy = g + gm<<(uint(dw)%32)
			f8 = *(*int64)(unsafe.Add(a, uint32(dy)))
			f9 = int64(*(*uint32)(unsafe.Add(a, uint32(r)+uint32(_consts[245]))))
			*(*int64)(unsafe.Add(a, uint32(dy))) = base.I64_rotl(f6, f9)
			dz = r + 8
			if dz != 0 {
				r = dz
				cU = f8
				continue
			}
			break
			break
		}
		bz = *(*int64)(unsafe.Add(a, uint32(q)))
		bA = *(*int64)(unsafe.Add(a, uint32(n)))
		bB = *(*int64)(unsafe.Add(a, uint32(g)))
		d = -1
		*(*int64)(unsafe.Add(a, uint32(q))) = bz ^ bA&(bB^d)
		bC = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(p))) = bB&(bz^d) ^ bC
		bD = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(o))) = bz&(bC^d) ^ bD
		*(*int64)(unsafe.Add(a, uint32(n))) = bA ^ bC&(bD^d)
		bE = *(*int64)(unsafe.Add(a, uint32(as)))
		bF = *(*int64)(unsafe.Add(a, uint32(at)))
		bG = *(*int64)(unsafe.Add(a, uint32(F)))
		cV = bE&(bF^d) ^ bG
		*(*int64)(unsafe.Add(a, uint32(F))) = cV
		bH = *(*int64)(unsafe.Add(a, uint32(ar)))
		cW = bF ^ bH&(bE^d)
		*(*int64)(unsafe.Add(a, uint32(at))) = cW
		bI = *(*int64)(unsafe.Add(a, uint32(aq)))
		cX = bE ^ bI&(bH^d)
		*(*int64)(unsafe.Add(a, uint32(as))) = cX
		cY = bH ^ bG&(bI^d)
		*(*int64)(unsafe.Add(a, uint32(ar))) = cY
		cZ = bI ^ bF&(bG^d)
		*(*int64)(unsafe.Add(a, uint32(aq))) = cZ
		bJ = *(*int64)(unsafe.Add(a, uint32(an)))
		bK = *(*int64)(unsafe.Add(a, uint32(am)))
		bL = *(*int64)(unsafe.Add(a, uint32(al)))
		bM = *(*int64)(unsafe.Add(a, uint32(ao)))
		bN = *(*int64)(unsafe.Add(a, uint32(ap)))
		c0 = bL ^ bM&(bN^d)
		*(*int64)(unsafe.Add(a, uint32(al))) = c0
		c1 = bK ^ bN&(bL^d)
		*(*int64)(unsafe.Add(a, uint32(am))) = c1
		c2 = bJ ^ bL&(bK^d)
		*(*int64)(unsafe.Add(a, uint32(an))) = c2
		c3 = bM ^ bK&(bJ^d)
		*(*int64)(unsafe.Add(a, uint32(ao))) = c3
		c4 = bN ^ bJ&(bM^d)
		*(*int64)(unsafe.Add(a, uint32(ap))) = c4
		bO = *(*int64)(unsafe.Add(a, uint32(ai)))
		bP = *(*int64)(unsafe.Add(a, uint32(ah)))
		bQ = *(*int64)(unsafe.Add(a, uint32(ag)))
		bR = *(*int64)(unsafe.Add(a, uint32(aj)))
		bS = *(*int64)(unsafe.Add(a, uint32(ak)))
		c5 = bQ ^ bR&(bS^d)
		*(*int64)(unsafe.Add(a, uint32(ag))) = c5
		c6 = bP ^ bS&(bQ^d)
		*(*int64)(unsafe.Add(a, uint32(ah))) = c6
		c7 = bO ^ bQ&(bP^d)
		*(*int64)(unsafe.Add(a, uint32(ai))) = c7
		c8 = bR ^ bP&(bO^d)
		*(*int64)(unsafe.Add(a, uint32(aj))) = c8
		c9 = bS ^ bO&(bR^d)
		*(*int64)(unsafe.Add(a, uint32(ak))) = c9
		bT = *(*int64)(unsafe.Add(a, uint32(ad)))
		bU = *(*int64)(unsafe.Add(a, uint32(ac)))
		bV = *(*int64)(unsafe.Add(a, uint32(ab)))
		bW = *(*int64)(unsafe.Add(a, uint32(ae)))
		bX = *(*int64)(unsafe.Add(a, uint32(af)))
		da = bV ^ bW&(bX^d)
		*(*int64)(unsafe.Add(a, uint32(ab))) = da
		db = bU ^ bX&(bV^d)
		*(*int64)(unsafe.Add(a, uint32(ac))) = db
		dc = bT ^ bV&(bU^d)
		*(*int64)(unsafe.Add(a, uint32(ad))) = dc
		dd = bW ^ bU&(bT^d)
		*(*int64)(unsafe.Add(a, uint32(ae))) = dd
		de = bX ^ bT&(bW^d)
		*(*int64)(unsafe.Add(a, uint32(af))) = de
		ga = *(*int64)(unsafe.Add(a, uint32(b0<<3)+uint32(_consts[242])))
		df = bB ^ (bD&(bA^d) ^ ga)
		*(*int64)(unsafe.Add(a, uint32(g))) = df
		dA = b0 + 1
		if dA != 24 {
			be = cX
			bf = cY
			bg = cZ
			bh = c4
			bi = c3
			bj = c2
			bk = c1
			bl = c0
			bm = c9
			bn = c8
			bo = c7
			bp = c6
			bq = c5
			br = de
			bs = dd
			bt = dc
			bu = db
			bv = da
			bw = cV
			bx = cW
			by = df
			b0 = dA
			continue
		}
		break
		break
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gg
	m.G0 = b + 720
	return
}
func Fn8844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aX, b, r, s, X, Y, t, aY, aZ, a0, Z, aa, a1, a2, a3, ab int32
	var ac, a4, a5, a6, ad, ae, a7, a8, a9, af, u, v, ag, ah, w, ba int32
	var bb, bc, ai, aj, bd, be, bf, ak, al, bg, bh, bi, am, an, bj, bk int32
	var bl, ao, ap, bm, aq, e, bn, x, ar, as, y, at, au, av, D, aw int32
	var E, ax, ay, az, aA, aB, aC, F, aD, aE, G, aF, q, aG, bo, aH int32
	var f, bp, aI, aJ, z, aK, aL, A, aM, aN, l, H, c, I, J, g int32
	var K, L, N, O, n, aO, P, aP, aQ, bq, aR, o, br, B, aS, aT int32
	var C, aU, aV, Q, d, R, S, h, T, U, V, W, p int32
	var i, j, k, aW int64
	aX = m.G0
	b = aX - 224
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	if 64 < uint32(l2) {
		Fn8785(m, b+160, l1, l2)
		a = m.M
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, b+160, l1, l2)
		}
	}
	j = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	r = -64
	for {
		s = b + 96 + r
		X = 64
		Y = s + X
		t = b + 160 + r
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(t+X))))
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
		a0 = aY ^ aZ
		*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a0)
		Z = 65
		aa = s + Z
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t+Z))))
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		a3 = a1 ^ a2
		*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(a3)
		ab = 66
		ac = s + ab
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(t+ab))))
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		a6 = a4 ^ a5
		*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(a6)
		ad = 67
		ae = s + ad
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(t+ad))))
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		a9 = a7 ^ a8
		*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a9)
		af = r + 4
		if af != 0 {
			r = af
			continue
		}
		break
		break
	}
	k = 6655295901103053916
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	u = -64
	for {
		v = b + 32 + u
		ag = 64
		ah = v + ag
		w = b + 160 + u
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(w+ag))))
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
		bc = ba ^ bb
		*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bc)
		ai = 65
		aj = v + ai
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(w+ai))))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
		bf = bd ^ be
		*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bf)
		ak = 66
		al = v + ak
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(w+ak))))
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
		bi = bg ^ bh
		*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bi)
		am = 67
		an = v + am
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(w+am))))
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
		bl = bj ^ bk
		*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bl)
		ao = u + 4
		if ao != 0 {
			u = ao
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -644479594506691305
	*(*int64)(unsafe.Add(a, uint32(b))) = 3926247204440088280
	if l4 != 0 {
		av = 1
		D = b + 96
		for {
			Fn8761(m, D, b)
			a = m.M
			aw = av + -1
			if aw != 0 {
				av = aw
				D = D + 64
				continue
			}
			break
			break
		}
		E = int32(uint32(l4) >> 6)
		ax = E + -1
		ay = 0
		az = l4 & 63
		aA = base.B2i32(E != ay) & base.B2i32(az == ay)
		if aA != 0 {
			aB = ax
		} else {
			aB = E
		}
		aC = 6
		F = aB << (uint(aC) % 32)
		aD = int32(uint32(F) >> (uint(aC) % 32))
		if aD == 0 {
		} else {
			aE = aD
			G = l3
			for {
				Fn8761(m, G, b)
				a = m.M
				aF = aE + -1
				if aF != 0 {
					aE = aF
					G = G + 64
					continue
				}
				break
				break
			}
		}
		if aA != 0 {
			q = l4 - ax<<6
		} else {
			q = az
		}
		aW = base.I64_extend_i32_u(F) + base.I64_extend_i32_u(q) + 64
		aG = 0
		bo = m.G0
		aH = 128
		f = bo - aH
		m.G0 = f
		base.MemoryFill(m, f, aG, aH)
		if q == aG {
		} else {
			base.MemoryCopy(m, f, l3+F, q)
		}
		bp = 128
		*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(bp)
		aI = q + -56
		if uint32(aI) < 4294967231 {
			aJ = 120
		} else {
			aJ = 56
		}
		z = base.I32_wrap_i64(aW)
		aK = 65280
		aL = 16711680
		A = base.I32_wrap_i64(int64(uint64(aW) >> 29))
		aM = 24
		aN = 8
		*(*int64)(unsafe.Add(a, uint32(f+aJ))) = base.I64_extend_i32_u(z<<27|int32(uint32(z)>>21)&255|int32(uint32(z)>>5)&aK|z<<11&aL)<<32 | base.I64_extend_i32_u(A<<(uint(aM)%32)|int32(uint32(A)>>(uint(aM)%32))|int32(uint32(A)>>(uint(aN)%32))&aK|A<<(uint(aN)%32)&aL)
		Fn8761(m, f, b)
		a = m.M
		if 4294967230 < uint32(aI) {
		} else {
			Fn8761(m, f+64, b)
			a = m.M
		}
		m.G0 = f + 128
	} else {
		ap = 64
		bm = m.G0
		aq = 128
		e = bm - aq
		m.G0 = e
		base.MemoryFill(m, e, int32(0), aq)
		base.MemoryCopy(m, e, b+96, ap)
		bn = 128
		*(*uint8)(unsafe.Add(a, uint32(e+ap))) = uint8(bn)
		x = base.I32_wrap_i64(int64(64))
		ar = 65280
		as = 16711680
		y = base.I32_wrap_i64(int64(0))
		at = 24
		au = 8
		*(*int64)(unsafe.Add(a, uint32(e+120))) = base.I64_extend_i32_u(x<<27|int32(uint32(x)>>21)&255|int32(uint32(x)>>5)&ar|x<<11&as)<<32 | base.I64_extend_i32_u(y<<(uint(at)%32)|int32(uint32(y)>>(uint(at)%32))|int32(uint32(y)>>(uint(au)%32))&ar|y<<(uint(au)%32)&as)
		Fn8761(m, e, b)
		a = m.M
		Fn8761(m, e+64, b)
		a = m.M
		m.G0 = e + 128
	}
	l = b + 96
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	c = 8
	I = *(*int32)(unsafe.Add(a, uint32(b+c)))
	J = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = 16
	K = *(*int32)(unsafe.Add(a, uint32(b+g)))
	L = *(*int32)(unsafe.Add(a, uint32(b+20)))
	N = *(*int32)(unsafe.Add(a, uint32(b+24)))
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	n = -16711936
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(uint32((O^base.I32_rotr(O, g))&n)>>(uint(c)%32)) ^ base.I32_rotr(O, c)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = int32(uint32((N^base.I32_rotr(N, g))&n)>>(uint(c)%32)) ^ base.I32_rotr(N, c)
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = int32(uint32((L^base.I32_rotr(L, g))&n)>>(uint(c)%32)) ^ base.I32_rotr(L, c)
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = int32(uint32((K^base.I32_rotr(K, g))&n)>>(uint(c)%32)) ^ base.I32_rotr(K, c)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = int32(uint32((J^base.I32_rotr(J, g))&n)>>(uint(c)%32)) ^ base.I32_rotr(J, c)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = int32(uint32((I^base.I32_rotr(I, g))&n)>>(uint(c)%32)) ^ base.I32_rotr(I, c)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = int32(uint32((H^base.I32_rotr(H, g))&n)>>(uint(c)%32)) ^ base.I32_rotr(H, c)
	*(*int64)(unsafe.Add(a, uint32(b))) = 3926247204440088280
	*(*int64)(unsafe.Add(a, uint32(b+24))) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(b+8))) = -644479594506691305
	aO = 1
	P = b + 32
	for {
		Fn8761(m, P, b)
		a = m.M
		aP = aO + -1
		if aP != 0 {
			aO = aP
			P = P + 64
			continue
		}
		break
		break
	}
	aQ = 28
	bq = m.G0
	aR = 128
	o = bq - aR
	m.G0 = o
	base.MemoryFill(m, o, int32(0), aR)
	base.MemoryCopy(m, o, b+96, aQ)
	br = 128
	*(*uint8)(unsafe.Add(a, uint32(o+aQ))) = uint8(br)
	B = base.I32_wrap_i64(int64(92))
	aS = 65280
	aT = 16711680
	C = base.I32_wrap_i64(int64(0))
	aU = 24
	aV = 8
	*(*int64)(unsafe.Add(a, uint32(o+56))) = base.I64_extend_i32_u(B<<27|int32(uint32(B)>>21)&255|int32(uint32(B)>>5)&aS|B<<11&aT)<<32 | base.I64_extend_i32_u(C<<(uint(aU)%32)|int32(uint32(C)>>(uint(aU)%32))|int32(uint32(C)>>(uint(aV)%32))&aS|C<<(uint(aV)%32)&aT)
	Fn8761(m, o, b)
	a = m.M
	m.G0 = o + 128
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	d = 8
	R = *(*int32)(unsafe.Add(a, uint32(b+d)))
	S = *(*int32)(unsafe.Add(a, uint32(b+12)))
	h = 16
	T = *(*int32)(unsafe.Add(a, uint32(b+h)))
	U = *(*int32)(unsafe.Add(a, uint32(b+20)))
	V = *(*int32)(unsafe.Add(a, uint32(b+24)))
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	p = -16711936
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((W^base.I32_rotr(W, h))&p)>>(uint(d)%32)) ^ base.I32_rotr(W, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = int32(uint32((V^base.I32_rotr(V, h))&p)>>(uint(d)%32)) ^ base.I32_rotr(V, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32((U^base.I32_rotr(U, h))&p)>>(uint(d)%32)) ^ base.I32_rotr(U, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((T^base.I32_rotr(T, h))&p)>>(uint(d)%32)) ^ base.I32_rotr(T, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((S^base.I32_rotr(S, h))&p)>>(uint(d)%32)) ^ base.I32_rotr(S, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((R^base.I32_rotr(R, h))&p)>>(uint(d)%32)) ^ base.I32_rotr(R, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((Q^base.I32_rotr(Q, h))&p)>>(uint(d)%32)) ^ base.I32_rotr(Q, d)
	m.G0 = b + 224
	return
}
func Fn8845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aZ, b, r, s, Z, aa, t, a0, a1, a2, ab, ac, a3, a4, a5, ad int32
	var ae, a6, a7, a8, af, ag, a9, ba, bb, ah, u, v, ai, aj, w, bc int32
	var bd, be, ak, al, bf, bg, bh, am, an, bi, bj, bk, ao, ap, bl, bm int32
	var bn, aq, ar, bo, as, g, bp, x, at, au, y, av, aw, ax, D, ay int32
	var E, az, aA, aB, aC, aD, aE, F, aF, aG, G, aH, q, aI, bq, aJ int32
	var h, br, aK, aL, z, aM, aN, A, aO, aP, i, H, c, I, J, e int32
	var K, L, N, O, P, j, aQ, Q, aR, aS, bs, aT, p, bt, B, aU int32
	var aV, C, aW, aX, R, d, S, T, f, U, V, W, X, Y, k int32
	var l, n, o, aY int64
	aZ = m.G0
	b = aZ - 224
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	if 64 < uint32(l2) {
		Fn8783(m, b+160, l1, l2)
		a = m.M
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, b+160, l1, l2)
		}
	}
	n = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	r = -64
	for {
		s = b + 96 + r
		Z = 64
		aa = s + Z
		t = b + 160 + r
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(t+Z))))
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		a2 = a0 ^ a1
		*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(a2)
		ab = 65
		ac = s + ab
		a3 = int32(*(*uint8)(unsafe.Add(a, uint32(t+ab))))
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		a5 = a3 ^ a4
		*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(a5)
		ad = 66
		ae = s + ad
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t+ad))))
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		a8 = a6 ^ a7
		*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a8)
		af = 67
		ag = s + af
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t+af))))
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
		bb = a9 ^ ba
		*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bb)
		ah = r + 4
		if ah != 0 {
			r = ah
			continue
		}
		break
		break
	}
	o = 6655295901103053916
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	u = -64
	for {
		v = b + 32 + u
		ai = 64
		aj = v + ai
		w = b + 160 + u
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(w+ai))))
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
		be = bc ^ bd
		*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(be)
		ak = 65
		al = v + ak
		bf = int32(*(*uint8)(unsafe.Add(a, uint32(w+ak))))
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
		bh = bf ^ bg
		*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bh)
		am = 66
		an = v + am
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(w+am))))
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
		bk = bi ^ bj
		*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bk)
		ao = 67
		ap = v + ao
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(w+ao))))
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
		bn = bl ^ bm
		*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bn)
		aq = u + 4
		if aq != 0 {
			u = aq
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(b))) = -4942790177982912921
	if l4 != 0 {
		ax = 1
		D = b + 96
		for {
			Fn8761(m, D, b)
			a = m.M
			ay = ax + -1
			if ay != 0 {
				ax = ay
				D = D + 64
				continue
			}
			break
			break
		}
		E = int32(uint32(l4) >> 6)
		az = E + -1
		aA = 0
		aB = l4 & 63
		aC = base.B2i32(E != aA) & base.B2i32(aB == aA)
		if aC != 0 {
			aD = az
		} else {
			aD = E
		}
		aE = 6
		F = aD << (uint(aE) % 32)
		aF = int32(uint32(F) >> (uint(aE) % 32))
		if aF == 0 {
		} else {
			aG = aF
			G = l3
			for {
				Fn8761(m, G, b)
				a = m.M
				aH = aG + -1
				if aH != 0 {
					aG = aH
					G = G + 64
					continue
				}
				break
				break
			}
		}
		if aC != 0 {
			q = l4 - az<<6
		} else {
			q = aB
		}
		aY = base.I64_extend_i32_u(F) + base.I64_extend_i32_u(q) + 64
		aI = 0
		bq = m.G0
		aJ = 128
		h = bq - aJ
		m.G0 = h
		base.MemoryFill(m, h, aI, aJ)
		if q == aI {
		} else {
			base.MemoryCopy(m, h, l3+F, q)
		}
		br = 128
		*(*uint8)(unsafe.Add(a, uint32(h+q))) = uint8(br)
		aK = q + -56
		if uint32(aK) < 4294967231 {
			aL = 120
		} else {
			aL = 56
		}
		z = base.I32_wrap_i64(aY)
		aM = 65280
		aN = 16711680
		A = base.I32_wrap_i64(int64(uint64(aY) >> 29))
		aO = 24
		aP = 8
		*(*int64)(unsafe.Add(a, uint32(h+aL))) = base.I64_extend_i32_u(z<<27|int32(uint32(z)>>21)&255|int32(uint32(z)>>5)&aM|z<<11&aN)<<32 | base.I64_extend_i32_u(A<<(uint(aO)%32)|int32(uint32(A)>>(uint(aO)%32))|int32(uint32(A)>>(uint(aP)%32))&aM|A<<(uint(aP)%32)&aN)
		Fn8761(m, h, b)
		a = m.M
		if 4294967230 < uint32(aK) {
		} else {
			Fn8761(m, h+64, b)
			a = m.M
		}
		m.G0 = h + 128
	} else {
		ar = 64
		bo = m.G0
		as = 128
		g = bo - as
		m.G0 = g
		base.MemoryFill(m, g, int32(0), as)
		base.MemoryCopy(m, g, b+96, ar)
		bp = 128
		*(*uint8)(unsafe.Add(a, uint32(g+ar))) = uint8(bp)
		x = base.I32_wrap_i64(int64(64))
		at = 65280
		au = 16711680
		y = base.I32_wrap_i64(int64(0))
		av = 24
		aw = 8
		*(*int64)(unsafe.Add(a, uint32(g+120))) = base.I64_extend_i32_u(x<<27|int32(uint32(x)>>21)&255|int32(uint32(x)>>5)&at|x<<11&au)<<32 | base.I64_extend_i32_u(y<<(uint(av)%32)|int32(uint32(y)>>(uint(av)%32))|int32(uint32(y)>>(uint(aw)%32))&at|y<<(uint(aw)%32)&au)
		Fn8761(m, g, b)
		a = m.M
		Fn8761(m, g+64, b)
		a = m.M
		m.G0 = g + 128
	}
	i = b + 96
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	c = 8
	I = *(*int32)(unsafe.Add(a, uint32(b+c)))
	J = *(*int32)(unsafe.Add(a, uint32(b+12)))
	e = 16
	K = *(*int32)(unsafe.Add(a, uint32(b+e)))
	L = *(*int32)(unsafe.Add(a, uint32(b+20)))
	N = *(*int32)(unsafe.Add(a, uint32(b+24)))
	O = *(*int32)(unsafe.Add(a, uint32(b+28)))
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	j = -16711936
	*(*int32)(unsafe.Add(a, uint32(i))) = int32(uint32((P^base.I32_rotr(P, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(P, c)
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = int32(uint32((O^base.I32_rotr(O, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(O, c)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = int32(uint32((N^base.I32_rotr(N, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(N, c)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = int32(uint32((L^base.I32_rotr(L, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(L, c)
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = int32(uint32((K^base.I32_rotr(K, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(K, c)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = int32(uint32((J^base.I32_rotr(J, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(J, c)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = int32(uint32((I^base.I32_rotr(I, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(I, c)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = int32(uint32((H^base.I32_rotr(H, e))&j)>>(uint(c)%32)) ^ base.I32_rotr(H, c)
	*(*int64)(unsafe.Add(a, uint32(b))) = -4942790177982912921
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(b+16))) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(b+8))) = -6534734903820487822
	aQ = 1
	Q = b + 32
	for {
		Fn8761(m, Q, b)
		a = m.M
		aR = aQ + -1
		if aR != 0 {
			aQ = aR
			Q = Q + 64
			continue
		}
		break
		break
	}
	aS = 32
	bs = m.G0
	aT = 128
	p = bs - aT
	m.G0 = p
	base.MemoryFill(m, p, int32(0), aT)
	base.MemoryCopy(m, p, b+96, aS)
	bt = 128
	*(*uint8)(unsafe.Add(a, uint32(p+aS))) = uint8(bt)
	B = base.I32_wrap_i64(int64(96))
	aU = 65280
	aV = 16711680
	C = base.I32_wrap_i64(int64(0))
	aW = 24
	aX = 8
	*(*int64)(unsafe.Add(a, uint32(p+56))) = base.I64_extend_i32_u(B<<27|int32(uint32(B)>>21)&255|int32(uint32(B)>>5)&aU|B<<11&aV)<<32 | base.I64_extend_i32_u(C<<(uint(aW)%32)|int32(uint32(C)>>(uint(aW)%32))|int32(uint32(C)>>(uint(aX)%32))&aU|C<<(uint(aX)%32)&aV)
	Fn8761(m, p, b)
	a = m.M
	m.G0 = p + 128
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	d = 8
	S = *(*int32)(unsafe.Add(a, uint32(b+d)))
	T = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = 16
	U = *(*int32)(unsafe.Add(a, uint32(b+f)))
	V = *(*int32)(unsafe.Add(a, uint32(b+20)))
	W = *(*int32)(unsafe.Add(a, uint32(b+24)))
	X = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	k = -16711936
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((Y^base.I32_rotr(Y, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(Y, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = int32(uint32((X^base.I32_rotr(X, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(X, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = int32(uint32((W^base.I32_rotr(W, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(W, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32((V^base.I32_rotr(V, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(V, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = int32(uint32((U^base.I32_rotr(U, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(U, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((T^base.I32_rotr(T, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(T, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((S^base.I32_rotr(S, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(S, d)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((R^base.I32_rotr(R, f))&k)>>(uint(d)%32)) ^ base.I32_rotr(R, d)
	m.G0 = b + 224
	return
}
func Fn8871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, f, ac, p, q, r, E, F, G, c, H, I, J, K, k, L int32
	var l, s, ad, ae, t, N, u, v, af, O, ag, P, i, g, w, Q int32
	var ah, d, ai, aj, ak, al, R, am, S, x, n, T, o, y, an, ao int32
	var z, U, A, B, ap, V, aq, W, j, h, C, X, ar, e, as, at int32
	var au, av, Y, aw, Z, D int32
	var b, ax, aa, ay int64
	ab = m.G0
	f = ab - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4455
	*(*int32)(unsafe.Add(a, uint32(l0+276))) = 4478
	*(*int32)(unsafe.Add(a, uint32(l0+296))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+288))) = 4294967296
	if l1 == 0 {
		goto h
	}
	ac = Fn9540(m, l1)
	a = m.M
	p = ac + 1
	q = Fn8870(m, l0, p, 8923)
	a = m.M
	if q == 0 {
		goto c
	}
	if p == 0 {
		goto c
	}
	base.MemoryCopy(m, q, l1, p)
c:
	*(*int32)(unsafe.Add(a, uint32(l0+248))) = q
h:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0+388))) = r
	E = l0 + 168
	F = l0 + 164
	G = Fn9054(m, r)
	a = m.M
	if G != -1 {
		goto i
	}
j:
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+96))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+104))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+112))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+120))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+128))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+148))) = b
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0+140))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+136))) = l0
	*(*int64)(unsafe.Add(a, uint32(l0+156))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = b
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = H
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = H
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = c
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+56))) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(l0+440))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+448))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+304))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+312))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+320))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+328))) = c
	*(*int64)(unsafe.Add(a, uint32(l0+344))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+352))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+360))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+368))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+374))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+340))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+392))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+400))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+412))) = c
	*(*uint8)(unsafe.Add(a, uint32(l0+336))) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(l0+268))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+256))) = b
	*(*uint8)(unsafe.Add(a, uint32(l0+632))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0+636))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+520))) = c
	J = l0 + 584
	*(*int64)(unsafe.Add(a, uint32(J))) = b
	*(*uint16)(unsafe.Add(a, uint32(l0+528))) = uint16(c)
	K = l0 + 576
	*(*int64)(unsafe.Add(a, uint32(K))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+568))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+560))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+545))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+540))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+532))) = b
	k = 16967757
	Fn9261(m)
	a = m.M
	L = Fn9533(m, k, 61)
	a = m.M
	if L != k {
		goto k
	}
	g = 0
l:
	if g == 0 {
		x = c
		goto d
	}
	w = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	Q = f + 8
	ah = m.G0
	d = ah - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	Fn9520(m, d, 0)
	a = m.M
	ax = Fn9522(m, d, 10, 1, 4294967295)
	a = m.M
	if Q == w {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(Q))) = g + (ai - aj) + ak
m:
	m.G0 = d + 128
	al = *(*int32)(unsafe.Add(a, _consts[39]))
	if al != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if R == g {
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if am == 0 {
		x = base.I32_wrap_i64(ax)
		goto d
	}
e:
	S = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = S
	x = S
d:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0+616))) = aa
	*(*int64)(unsafe.Add(a, uint32(J))) = 8388608
	*(*int32)(unsafe.Add(a, uint32(l0+580))) = 1120403456
	*(*int32)(unsafe.Add(a, uint32(K))) = x
	*(*int64)(unsafe.Add(a, uint32(l0+624))) = aa
	n = 16967718
	Fn9261(m)
	a = m.M
	T = Fn9533(m, n, 61)
	a = m.M
	if T != n {
		goto n
	}
	h = 0
o:
	if h == 0 {
		D = r
		goto f
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	X = f + 12
	ar = m.G0
	e = ar - 128
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	Fn9520(m, e, 0)
	a = m.M
	ay = Fn9522(m, e, 10, 1, 4294967295)
	a = m.M
	if X == C {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(e)+40))
	au = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(X))) = h + (as - at) + au
p:
	m.G0 = e + 128
	av = *(*int32)(unsafe.Add(a, _consts[39]))
	if av != 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Y == h {
		goto g
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aw == 0 {
		D = base.I32_wrap_i64(ay)
		goto f
	}
g:
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = Z
	D = Z
f:
	*(*int32)(unsafe.Add(a, uint32(l0+628))) = D
	m.G0 = f + 16
	return
i:
	*(*int32)(unsafe.Add(a, uint32(E))) = 4534
	*(*int32)(unsafe.Add(a, uint32(l0+172))) = 4535
	*(*uint8)(unsafe.Add(a, uint32(l0+237))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0+240))) = F
	*(*int32)(unsafe.Add(a, uint32(l0+216))) = 4536
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	goto j
k:
	l = 0
	s = L - k
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[246]))))
	if ad != 0 {
		i = l
		goto a
	}
	ae = 0
	t = *(*int32)(unsafe.Add(a, _consts[247]))
	if t == ae {
		i = l
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if N == 0 {
		i = l
		goto a
	}
	u = N
	v = t + 4
q:
	af = Fn9542(m, k, u, s)
	a = m.M
	if af != 0 {
		goto r
	}
	O = u + s
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ag == 61 {
		goto s
	}
r:
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if P != 0 {
		u = P
		v = v + 4
		goto q
	}
	i = l
a:
	g = i
	goto l
s:
	i = O + 1
	goto a
n:
	o = 0
	y = T - n
	an = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[248]))))
	if an != 0 {
		j = o
		goto b
	}
	ao = 0
	z = *(*int32)(unsafe.Add(a, _consts[247]))
	if z == ao {
		j = o
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if U == 0 {
		j = o
		goto b
	}
	A = U
	B = z + 4
t:
	ap = Fn9542(m, n, A, y)
	a = m.M
	if ap != 0 {
		goto u
	}
	V = A + y
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aq == 61 {
		goto v
	}
u:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if W != 0 {
		A = W
		B = B + 4
		goto t
	}
	j = o
b:
	h = j
	goto o
v:
	j = V + 1
	goto b
}
func Fn8880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, u, ad, D, b, h, e, i, j, n, f, E, F, ae, o, af int32
	var G, ag, ah, H, I, c, g, v, ai, p, aj, J, ak, al, K, L int32
	var k, am, q, an, N, ao, ap, O, P, Q, w, x, y, z, aq, r int32
	var ar, R, as, at, S, T, U, l, au, av, aw, ax, ay, V, az, aA int32
	var W, X, Y, aB, A, B, C, aC, s, aD, Z, aE, aF, aa, ab, ac int32
	var aG, d int32
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u == t {
		D = t
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	D = u + ad<<2
h:
	b = l2 + 12
	h = l2 + 8
	e = l2 + 16
	i = t
	j = u
	n = 0
c:
	if j != D {
		goto i
	}
	d = 1
a:
	return d
i:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	E = j + 4
	if f == 0 {
		j = E
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = Fn9540(m, F)
	a = m.M
	o = ae + 1
j:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(o) <= uint32(af-G) {
		goto k
	}
	ag = Fn8878(m, l2)
	a = m.M
	if ag != 0 {
		goto j
	}
	return 0
k:
	if o == 0 {
		goto l
	}
	base.MemoryCopy(m, G, F, o)
l:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	H = ah + o
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	c = 0
	if I == c {
		d = c
		goto a
	}
	g = Fn8879(m, l0, l1, I, 36)
	a = m.M
	if g == 0 {
		d = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if v == 0 {
		goto m
	}
	ai = Fn9540(m, v)
	a = m.M
	p = ai + 1
n:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(p) <= uint32(aj-J) {
		goto o
	}
	ak = Fn8878(m, l2)
	a = m.M
	if ak == 0 {
		d = c
		goto a
	}
	goto n
b:
	C = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if C == 0 {
		goto d
	}
	aC = Fn9540(m, C)
	a = m.M
	s = aC + 1
p:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(s) <= uint32(aD-Z) {
		goto q
	}
	aE = Fn8878(m, l2)
	a = m.M
	if aE == 0 {
		d = c
		goto a
	}
	goto p
m:
	U = f + 8
	l = *(*int32)(unsafe.Add(a, uint32(U)))
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 0 {
		goto r
	}
	aw = Fn8878(m, l2)
	a = m.M
	if aw == 0 {
		d = c
		goto a
	}
r:
	if 1 <= l {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	X = ax
s:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if Y == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = Y
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = aB
	A = i
	B = n
	goto b
o:
	if p == 0 {
		goto t
	}
	base.MemoryCopy(m, J, v, p)
t:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	K = al + p
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if L == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+16))) = L
	k = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if k == 0 {
		x = i
		y = n
		goto f
	}
	if k == i {
		Q = i
		w = n
		goto g
	}
	am = Fn9540(m, k)
	a = m.M
	q = am + 1
u:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(q) <= uint32(an-N) {
		goto v
	}
	ao = Fn8878(m, l2)
	a = m.M
	if ao == 0 {
		d = c
		goto a
	}
	goto u
f:
	z = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if z == 0 {
		A = x
		B = y
		goto b
	}
	aq = Fn9540(m, z)
	a = m.M
	r = aq + 1
w:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(r) <= uint32(ar-R) {
		goto x
	}
	as = Fn8878(m, l2)
	a = m.M
	if as == 0 {
		d = c
		goto a
	}
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = w
	x = Q
	y = w
	goto f
v:
	if q == 0 {
		goto y
	}
	base.MemoryCopy(m, N, k, q)
y:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	O = ap + q
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if P == 0 {
		d = c
		goto a
	}
	Q = k
	w = P
	goto g
x:
	if r == 0 {
		goto z
	}
	base.MemoryCopy(m, R, z, r)
z:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	S = at + r
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if T == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+24))) = T
	A = x
	B = y
	goto b
e:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(l) <= uint32(ay-V) {
		goto A
	}
	az = Fn8878(m, l2)
	a = m.M
	if az == 0 {
		d = c
		goto a
	}
	goto e
A:
	if l == 0 {
		goto B
	}
	base.MemoryCopy(m, V, au, l)
B:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	W = aA + l
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	X = W
	goto s
d:
	ac = 34
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(f+ac))))
	*(*uint16)(unsafe.Add(a, uint32(g+ac))) = uint16(aG)
	i = A
	j = E
	n = B
	goto c
q:
	if s == 0 {
		goto C
	}
	base.MemoryCopy(m, Z, C, s)
C:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = aF + s
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if ab == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+28))) = ab
	goto d
}
func Fn8968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, U, k, x, V, W, y, z, A, B, f, X, Y, Z, aa int32
	var ab, ac, C, ad, D, ae, af, ag, ah, g, ai, aj, ak, E, l, n int32
	var al, am, an, ao, ap, aq, o, ar, F, G, as, at, au, p, q, r int32
	var d, H, h, i, s, I, J, av, K, t, L, N, aw, j, ax, ay int32
	var az, aA, u, O, P, e, v, Q, w, R, S, c int32
	T = m.G0
	b = T - 16
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if U != 0 {
		goto e
	}
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if x == 0 {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+68))))
	if V != 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != W {
		goto g
	}
	z = l0 + 312
	A = l0 + 308
h:
	B = l0 + 64
	f = l0 + 636
i:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+8, l3, b+4, Y)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + C
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	m.T0[af].(func(*base.Module, int32, int32, int32))(m, ad, D, ae-D)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + -1
	if uint32(C) < uint32(aa) {
		goto i
	}
	c = k
a:
	m.G0 = b + 16
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2 + E<<2
	l = l0 + 456
	n = l0 + 468
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if al != 0 {
		goto c
	}
	am = Fn8878(m, l)
	a = m.M
	if am == 0 {
		goto j
	}
c:
	an = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+12, l3+E*-3, n, an)
	a = m.M
	if uint32(ap) < 2 {
		goto k
	}
	aq = Fn8878(m, l)
	a = m.M
	if aq != 0 {
		goto c
	}
j:
	c = 0
	goto a
f:
	g = l0 + 636
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	m.T0[x].(func(*base.Module, int32, int32, int32))(m, aj, l2, l3-l2)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ak + -1
	c = k
	goto a
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	z = y + 4
	A = y
	goto h
k:
	o = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	if ar == o {
		c = o
		goto a
	}
	F = l0 + 468
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	as = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	if G != as {
		p = G
		goto l
	}
	at = Fn8878(m, l)
	a = m.M
	if at == 0 {
		c = o
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	p = au
l:
	*(*int32)(unsafe.Add(a, uint32(F))) = p + 1
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l0+472)))
	if r == q {
		c = q
		goto a
	}
	d = r
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch H {
	case 0:
		goto d
	default:
	case 13:
		goto n
	}
	d = d + 1
	goto m
d:
	j = l0 + 636
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ax + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	az = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	m.T0[az].(func(*base.Module, int32, int32))(m, ay, r)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aA + -1
	u = *(*int32)(unsafe.Add(a, uint32(l0+456)))
	O = l0 + 460
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = u
b:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0+472))) = S
	*(*int32)(unsafe.Add(a, uint32(l0+456))) = S
	*(*int64)(unsafe.Add(a, uint32(l0+464))) = 0
	c = 1
	goto a
n:
	h = d
	i = d
	s = H
p:
	if s&255 != 13 {
		goto q
	}
	I = 10
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(I)
	J = h + 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if av == I {
		goto r
	}
	K = J
s:
	t = K
t:
	L = i + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if N != 0 {
		h = t
		i = L
		s = N
		goto p
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aw)
	goto d
q:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(s)
	t = h + 1
	goto t
r:
	K = h + 2
	goto s
o:
	if u == 0 {
		goto b
	}
	v = u
	w = P
	e = v
	Q = w
u:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0+460))) = e
	if R != 0 {
		v = R
		w = e
		e = v
		Q = w
		goto u
	}
	goto b
	goto b
}
func Fn9079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, j, f, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, s, p, t, q, aa, ab, u, v, g, w, ac, x, y, z, ad int32
	var A, B, h, C, ae, D, E, F, G, k, l, H, I, e, n, b int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, o, J int32
	var K, i, c, d int32
	r = 1
	j = l2 - l1
	if j < r {
		goto c
	}
	f = l0 + 72
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f+L))))
	switch N + -5 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		c = l1
		d = 0
	case 14:
		goto k
	case 17, 19:
		l = r
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return d
l:
	c = b + 1
	d = 9
	goto a
d:
	return i
c:
	i = -1
	goto d
e:
	H = l1 + l
	I = l2 - H
	if I < 1 {
		goto c
	}
	e = 0
	n = I
	b = H
m:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+af))))
	switch ag + -5 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		c = b
		d = e
		goto a
	case 13:
		goto l
	case 17, 19, 20, 21, 22:
		o = 1
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return 0
b:
	k = l1
	goto g
k:
	s = 1
	p = l1 + s
	if l2-p < s {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if t != 120 {
		goto q
	}
	q = l1 + 2
	if l2-q < 1 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+aa))))
	if ab&254 != 24 {
		c = q
		d = 0
		goto a
	}
	u = l1 + 3
	v = l2 - u
	if v < 1 {
		i = -1
		goto d
	}
	g = u
	w = v
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f+ac))))
	if uint32(x+-24) < 2 {
		goto s
	}
	if x != 18 {
		k = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
	return 10
j:
	if 4 <= uint32(j) {
		goto t
	}
	return -2
i:
	if 3 <= uint32(j) {
		goto u
	}
	return -2
h:
	if j == 1 {
		return -2
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if R == 0 {
		goto b
	}
	l = 2
	goto e
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if T != 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if V == 0 {
		goto b
	}
	l = 3
	goto e
t:
	W = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+348)))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Z == 0 {
		goto b
	}
	l = 4
	goto e
q:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+t))))
	if ad != 25 {
		k = p
		goto g
	}
	A = l1 + 2
	B = l2 - A
	if B < 1 {
		i = -1
		goto d
	}
	h = A
	C = B
v:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f+ae))))
	if D != 25 {
		goto w
	}
	E = 1
	F = -1
	G = C + F
	if G < E {
		i = F
		goto d
	}
	h = h + E
	C = G
	goto v
s:
	y = -1
	z = w + y
	if 0 < z {
		g = g + 1
		w = z
		goto r
	}
	i = y
	goto d
w:
	if D != 18 {
		k = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = h + 1
	return 10
f:
	J = b + o
	K = l2 - J
	if 0 < K {
		n = K
		b = J
		goto m
	}
	goto c
p:
	if 4 <= uint32(n) {
		goto x
	}
	return -2
o:
	if 3 <= uint32(n) {
		goto y
	}
	return -2
n:
	if n == 1 {
		return -2
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+352)))
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if ai != 0 {
		c = b
		d = e
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+328)))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if ak == 0 {
		c = b
		d = e
		goto a
	}
	o = 2
	goto f
y:
	al = *(*int32)(unsafe.Add(a, uint32(l0+356)))
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if am != 0 {
		c = b
		d = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+332)))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if ao == 0 {
		c = b
		d = e
		goto a
	}
	o = 3
	goto f
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+360)))
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if aq != 0 {
		c = b
		d = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	if as == 0 {
		c = b
		d = e
		goto a
	}
	o = 4
	goto f
}
func Fn9551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bg, f, av, aw, Q, R, bh, ax, k, ay, bi, az, aA, aB, ad, n int32
	var S, t, T, u, aC, aD, ae, v, w, x, y, aE, af, U, o, z int32
	var V, A, aF, aG, ag, B, C, D, E, aH, F, h, G, aI, aJ, p int32
	var bj, W, H, l, ah, ai, aj, aK, aL, aM, aN, aO, ak, aP, aQ, aR int32
	var aS, aT, i, c, g, b, al, bk, I, aU, aV, J, bl, K, aW, aX int32
	var L, bm, N, aY, aZ, a0, O, bn, a1, j, d, e, bo, X, am, bp int32
	var a2, a3, a4, an, ao, Y, q, r, Z, a5, bq, a6, P, ap, s, a7 int32
	var a8, aq, br, a9, ba, bb, aa, bc, ar, bd, ab, bs, be, bf, as, bt int32
	var at, bu, au int32
	var ac int64
	_ = bj
	bg = m.G0
	f = bg - 1056
	m.G0 = f
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(f)+1048)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+1040)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+1032)) = ac
	*(*int64)(unsafe.Add(a, uint32(f)+1024)) = ac
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if av != 0 {
		goto l
	}
	aA = 0
m:
	aB = 1
	F = -1
	h = aA
	G = -1
	aI = aB
	aJ = aB
n:
	p = 1
	bj = base.B2i32(uint32(F+p) < uint32(G+p))
	if uint32(F+p) < uint32(G+p) {
		goto o
	}
	W = aI
p:
	if uint32(F+p) < uint32(G+p) {
		goto q
	}
	H = F
r:
	l = H + 1
	ah = 0
	if l == ah {
		ak = ah
		goto h
	}
	ai = l1
	aj = l1 + W
	aK = l
s:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if aL != aM {
		goto t
	}
	aN = 1
	aO = aK + -1
	if aO != 0 {
		ai = ai + aN
		aj = aj + aN
		aK = aO
		goto s
	}
	ak = ah
h:
	if ak == 0 {
		goto u
	}
	aP = h + (H ^ -1)
	if uint32(aP) < uint32(H) {
		goto v
	}
	aQ = aP
w:
	aR = aQ + 1
	aS = 0
x:
	aT = 1
	i = h | 63
	c = l0
	g = 0
	b = l0
c:
	if uint32(h) <= uint32(b-c) {
		s = b
		goto i
	}
	al = 0
	if b&3 == al {
		goto j
	}
	if i == 0 {
		goto j
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bk != 0 {
		goto y
	}
	q = b
	r = i
b:
	Z = q
	a5 = r
z:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bq != 0 {
		goto A
	}
	P = Z
B:
	if P != 0 {
		goto C
	}
	ap = b + i
D:
	if P == 0 {
		s = ap
		goto i
	}
	if uint32(P-c) < uint32(h) {
		au = al
		goto d
	}
	s = ap
i:
	a7 = 0
	a8 = c + h
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(a8+-1))))
	br = *(*int32)(unsafe.Add(a, uint32(f+1024+int32(uint32(aq)>>3)&28)))
	if int32(uint32(br)>>(uint(aq)%32))&1 == a7 {
		c = a8
		g = a7
		b = s
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f+aq<<2)))
	if h == a9 {
		goto E
	}
	ba = h - a9
	if uint32(g) < uint32(ba) {
		goto F
	}
	bb = g
G:
	c = c + bb
	g = 0
	b = s
	goto c
d:
	m.G0 = f + 1056
	return au
H:
	ad = 1
	n = -1
	S = ad
	t = 0
	T = ad
	u = ad
I:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n+S))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1+T))))
	if aC != aD {
		goto J
	}
	if S != u {
		goto K
	}
	v = n
	w = 1
	x = u + t
	y = u
e:
	aE = w + x
	if uint32(aE) < uint32(k) {
		n = v
		S = w
		t = x
		T = aE
		u = y
		goto I
	}
	af = 1
	U = af
	o = -1
	z = 0
	V = af
	A = af
L:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o+U))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1+V))))
	if aF != aG {
		goto M
	}
	if U != A {
		goto N
	}
	B = 1
	C = o
	D = A + z
	E = A
f:
	aH = B + D
	if uint32(aH) < uint32(k) {
		U = B
		o = C
		z = D
		V = aH
		A = E
		goto L
	}
	F = v
	h = k
	G = C
	aI = y
	aJ = E
	goto n
l:
	aw = 0
	Q = av
	R = aw
O:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+R))))
	if bh == 0 {
		au = aw
		goto d
	}
	ax = 1
	k = R + ax
	*(*int32)(unsafe.Add(a, uint32(f+Q&255<<2))) = k
	ay = f + 1024 + int32(uint32(Q)>>3)&28
	bi = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = int32(int64(bi) | int64(ax<<(uint(Q)%32)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1+R))))
	if az != 0 {
		Q = az
		R = k
		goto O
	}
	if 2 <= uint32(k) {
		goto H
	}
	aA = k
	goto m
J:
	if uint32(aC) <= uint32(aD) {
		goto P
	}
	v = n
	w = 1
	x = T
	y = T - n
	goto e
K:
	v = n
	w = S + 1
	x = t
	y = u
	goto e
P:
	ae = 1
	v = t
	w = ae
	x = t + ae
	y = ae
	goto e
M:
	if uint32(aG) <= uint32(aF) {
		goto Q
	}
	B = 1
	C = o
	D = V
	E = V - o
	goto f
N:
	B = U + 1
	C = o
	D = z
	E = A
	goto f
Q:
	ag = 1
	B = ag
	C = z
	D = z + ag
	E = ag
	goto f
u:
	aR = W
	aS = h - W
	goto x
o:
	W = aJ
	goto p
q:
	H = G
	goto r
t:
	ak = aL - aM
	goto h
v:
	aQ = H
	goto w
R:
	au = c
	goto d
g:
	P = 0
	goto B
a:
	if j == 0 {
		goto g
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bo == 0 {
		ao = d
		Y = e
		goto k
	}
	if uint32(e) < 4 {
		ao = d
		Y = e
		goto k
	}
	X = d
	am = e
S:
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	a2 = bp ^ 0
	a3 = -2139062144
	if (16843008-a2|a2)&a3 != a3 {
		q = X
		r = am
		goto b
	}
	a4 = X + 4
	an = am + -4
	if 3 < uint32(an) {
		X = a4
		am = an
		goto S
	}
	ao = a4
	Y = an
k:
	if Y == 0 {
		goto g
	}
	q = ao
	r = Y
	goto b
j:
	j = base.B2i32(i != al)
	d = b
	e = i
	goto a
y:
	I = i + -1
	aU = 0
	aV = base.B2i32(I != aU)
	J = b + 1
	if J&3 == aU {
		j = aV
		d = J
		e = I
		goto a
	}
	if I == 0 {
		j = aV
		d = J
		e = I
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bl == 0 {
		q = J
		r = I
		goto b
	}
	K = i + -2
	aW = 0
	aX = base.B2i32(K != aW)
	L = b + 2
	if L&3 == aW {
		j = aX
		d = L
		e = K
		goto a
	}
	if K == 0 {
		j = aX
		d = L
		e = K
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bm == 0 {
		q = L
		r = K
		goto b
	}
	N = i + -3
	aY = 0
	aZ = base.B2i32(N != aY)
	a0 = 3
	O = b + a0
	if O&a0 == aY {
		j = aZ
		d = O
		e = N
		goto a
	}
	if N == 0 {
		j = aZ
		d = O
		e = N
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bn == 0 {
		q = O
		r = N
		goto b
	}
	a1 = i + -4
	j = base.B2i32(a1 != 0)
	d = b + 4
	e = a1
	goto a
A:
	a6 = a5 + -1
	if a6 != 0 {
		Z = Z + 1
		a5 = a6
		goto z
	}
	goto g
C:
	ap = P
	goto D
E:
	if uint32(g) < uint32(l) {
		goto T
	}
	aa = g
U:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aa))))
	if bc == 0 {
		goto V
	}
	ar = l1 + aT + aa
	bd = bc
	ab = c + aa
W:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bd&255 != bs {
		goto X
	}
	be = 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bf != 0 {
		ar = ar + be
		bd = bf
		ab = ab + be
		goto W
	}
V:
	if uint32(g) < uint32(l) {
		goto Y
	}
Z:
	goto R
F:
	bb = ba
	goto G
Y:
	as = l
aa:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1+as))))
	at = as + -1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(at+c))))
	if bt != bu {
		goto ab
	}
	if uint32(at) <= uint32(g) {
		goto Z
	}
	as = at
	goto aa
X:
	c = ab + (aT - l)
	g = 0
	b = s
	goto c
T:
	aa = l
	goto U
ab:
	c = c + aR
	g = aS
	b = s
	goto c
}
