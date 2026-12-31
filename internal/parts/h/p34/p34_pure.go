//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p33"
	"math"
	"unsafe"
)

func Fn164(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, i, p, N, O, aS, P, Q, R, S, aT, T, aU, U, aV int32
	var y, V, W, j, q, X, Y, aW, Z, aa, ab, ac, aX, aY, ad, r int32
	var aZ, a0, a1, ae, af, ag, a2, a3, a4, z, a5, ah, a6, ai, aj, ak int32
	var al, k, l, am, A, n, a7, an, a8, ao, a9, ap, aq, o, ar, as int32
	var at, au, ba, bb, bc, B, bd, av, be, aw, ax, ay, d, s, b, bf int32
	var bg, C, bh, D, f, bi, c, az, aA, e, aB, t, u, bj, v, bk int32
	var bl, bm, bn, aC, bo, bp, aD, bq, E, aE, w, aF, aG, br, bs, aH int32
	var aI, bt, bu, F, bv, bw, bx, g, by, G, aJ, h, H, I, aK, bz int32
	var aL, bA, bB, bC, bD, bE, aM, aN, aO, bF, aP, bG, bH, x, bI, bJ int32
	var bK, bL, aQ, bM, J, aR, bN int32
	_, _, _, _, _, _ = a0, bg, bh, bi, bJ, bL
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto f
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
g:
	T = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU != 0 {
		J = T
		goto c
	}
	U = l0 + 8
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	y = Fn165(m, l0)
	a = m.M
	if y == 0 {
		goto h
	}
	V = l0 + 88
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	if W == 4000 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto o
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aT, 16891482)
	a = m.M
	goto g
n:
	p = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(i+788)))
	O = 8192
	if uint32(N+O) < uint32(p) {
		S = 0
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aS != 0 {
		Q = 1
		R = N
		goto q
	}
	Fn4007(m, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i+788)))
	Q = base.B2i32(uint32(p) <= uint32(P+O))
	R = P
q:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(p))
p:
	m.G0 = p
	if S == 0 {
		goto g
	}
	goto f
c:
	aR = l0 + 88
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bN + -1
	return J
h:
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	J = T
	goto c
j:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = Fn2579(m, 4)
	a = m.M
	if r != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = Fn1228(m, aZ)
	a = m.M
a:
	aQ = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bM + -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aX, 16891482)
	a = m.M
	goto j
o:
	q = m.G0
	X = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Y = 8192
	if uint32(X+Y) < uint32(q) {
		ac = 0
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aW != 0 {
		aa = 1
		ab = X
		goto t
	}
	Fn4007(m, j)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(j+788)))
	aa = base.B2i32(uint32(q) <= uint32(Z+Y))
	ab = Z
t:
	ac = aa & base.B2i32(uint32(ab+-16384) <= uint32(q))
s:
	m.G0 = q
	if ac == 0 {
		goto j
	}
	goto i
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		goto a
	}
	ae = 0
	af = 12
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	if ag != a2 {
		z = ag
		goto u
	}
	a3 = Fn64(m, l0)
	a = m.M
	if a3 < 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = a4
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(a5+z<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a6 != af {
		ai = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	ai = ah
w:
	aj = ai
x:
	if aj == 0 {
		d = r
		s = ad
		b = ae
		goto b
	}
	ak = Fn165(m, l0)
	a = m.M
	if ak == 0 {
		d = r
		s = ad
		b = ae
		goto b
	}
	al = 0
	k = r
	l = al
	am = ak
	A = al
	n = 1
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 == 0 {
		goto k
	}
	an = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if ao == an {
		ap = an
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = a9
z:
	if ap == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, k)
	a = m.M
	goto a
A:
	Fn2582(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = Fn1228(m, bK)
	a = m.M
	goto a
B:
	Fn2582(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = Fn1228(m, bI)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s
	bf = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto C
	}
	bg = Fn4493(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto A
	}
	if b < 1 {
		goto l
	}
	az = b & 3
	if uint32(b) < 4 {
		aE = 0
		goto D
	}
	aA = 0
	e = aA
	aB = aA
E:
	t = 4
	u = c + t
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	v = d + e
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bj+e))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	bm = *(*int32)(unsafe.Add(a, uint32(v+t)))
	*(*int32)(unsafe.Add(a, uint32(bl+e+t))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = 8
	bo = *(*int32)(unsafe.Add(a, uint32(v+aC)))
	*(*int32)(unsafe.Add(a, uint32(bn+e+aC))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = 12
	bq = *(*int32)(unsafe.Add(a, uint32(v+aD)))
	*(*int32)(unsafe.Add(a, uint32(bp+e+aD))) = bq
	E = aB + t
	if b&2147483644 != E {
		e = e + 16
		aB = E
		goto E
	}
	if az == 0 {
		goto l
	}
	aE = E
D:
	w = aE << 2
	aF = az
F:
	aG = 4
	br = *(*int32)(unsafe.Add(a, uint32(c+aG)))
	bs = *(*int32)(unsafe.Add(a, uint32(d+w)))
	*(*int32)(unsafe.Add(a, uint32(br+w))) = bs
	aH = aF + -1
	if aH != 0 {
		w = w + aG
		aF = aH
		goto F
	}
l:
	Fn2582(m, d)
	a = m.M
	aI = l0 + 88
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bt + -1
	if c != 0 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = Fn3888(m, 1, bu)
	a = m.M
	if F != 0 {
		goto H
	}
	x = 0
e:
	J = x
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aj = 0
	goto x
I:
	d = o
	s = as
	b = l + 1
	goto b
J:
	d = o
	s = as
	b = l + 1
	goto b
k:
	if l != n {
		o = k
		ar = n
		goto K
	}
	aq = Fn2581(m, k, n<<3)
	a = m.M
	if aq == 0 {
		goto B
	}
	o = aq
	ar = n << 1
K:
	*(*int32)(unsafe.Add(a, uint32(o+A))) = am
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = 12
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if au != ba {
		B = au
		goto L
	}
	bb = Fn64(m, l0)
	a = m.M
	if bb < 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = bc
L:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bd+B<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	if be != at {
		aw = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aw = av
N:
	ax = aw
O:
	if ax == 0 {
		goto J
	}
	ay = Fn165(m, l0)
	a = m.M
	if ay == 0 {
		goto I
	}
	k = o
	l = l + 1
	am = ay
	A = A + 4
	n = ar
	goto y
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = 0
	goto O
C:
	if b != 0 {
		goto P
	}
	C = 0
Q:
	if !(uint32(C) < 4294967284) {
		bh = Fn4493(m)
		a = m.M
		c = 0
		goto d
	}
	D = C + 12
	f = Fn5197(m, bf, D)
	a = m.M
	if f != 0 {
		goto R
	}
	bi = Fn4493(m)
	a = m.M
	c = 0
	goto d
P:
	C = b<<2 + -4
	goto Q
R:
	if D == 0 {
		goto S
	}
	base.MemoryFill(m, f, int32(0), D)
S:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
G:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3888(m, bw+1, bx)
	a = m.M
	if g != 0 {
		goto T
	}
	x = 0
	goto e
H:
	bv = *(*int32)(unsafe.Add(a, uint32(F+4)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = y
	x = F
	goto e
T:
	by = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(by))) = y
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G < 2 {
		goto m
	}
	if G == 2 {
		aN = 1
		goto U
	}
	aJ = G + -1
	h = 4
	H = 0
V:
	I = 4
	aK = g + I
	bz = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = c + I
	bA = *(*int32)(unsafe.Add(a, uint32(aL)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bz+h))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(aK)))
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+h)))
	*(*int32)(unsafe.Add(a, uint32(bC+h+I))) = bE
	aM = H + 2
	if aJ&-2 != aM {
		h = h + 8
		H = aM
		goto V
	}
	if aJ&1 == 0 {
		goto m
	}
	aN = H + 3
U:
	aO = 4
	bF = *(*int32)(unsafe.Add(a, uint32(g+aO)))
	aP = aN << 2
	bG = *(*int32)(unsafe.Add(a, uint32(c+aO)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+aP+-4)))
	*(*int32)(unsafe.Add(a, uint32(bF+aP))) = bH
m:
	x = g
	goto e
}
func Fn185(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, i, t, S, T, be, U, V, W, X, bf, Y, bg, Z, bh int32
	var bi, j, aa, ab, bj, bk, ac, bl, ad, bm, ae, bn, bo, bp, k, af int32
	var bq, ag, ah, l, u, ai, aj, br, ak, al, am, an, bs, bt, ao, v int32
	var bu, bv, bw, ap, aq, ar, bx, by, bz, E, bA, as, bB, at, au, bC int32
	var n, av, aw, bD, bE, ax, bF, ay, bG, az, bH, bI, bJ, w, aA, bK int32
	var aB, o, p, aC, F, q, bL, aD, bM, aE, bN, aF, aG, r, aH, aI int32
	var aJ, aK, bO, bP, bQ, G, bR, aL, bS, aM, aN, aO, bT, s, aP, aQ int32
	var bU, bV, aR, bW, aS, bX, aT, bY, bZ, b0, x, aU, b1, d, y, b int32
	var b2, b3, H, b4, I, f, b5, c, aV, aW, e, aX, z, A, b6, B int32
	var b7, b8, b9, ca, aY, cb, cc, aZ, cd, J, a0, C, a1, a2, ce, cf int32
	var a3, a4, cg, ch, K, ci, cj, ck, g, cl, L, a5, h, N, O, a6 int32
	var cm, a7, cn, co, cp, cq, cr, a8, a9, ba, cs, bb, ct, cu, D, cv int32
	var cw, cx, cy, bc, cz, P, bd, cA int32
	_, _, _, _, _, _ = bv, b3, b4, b5, cw, cy
	Q = l0 + 88
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	if R == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto t
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Y = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		P = Y
		goto c
	}
	Z = l0 + 8
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	bi = m.G0
	j = bi - 16
	m.G0 = j
	aa = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	if ab == 4000 {
		goto u
	}
	bj = Fn5331(m)
	a = m.M
	bk = Fn4006(m, bj, 1)
	a = m.M
	if bk == 0 {
		goto v
	}
u:
	Fn95(m, l0)
	a = m.M
v:
	ac = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bl != 0 {
		k = ac
		goto h
	}
	ad = l0 + 8
	bm = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = Fn165(m, l0)
	a = m.M
	if ae == 0 {
		goto i
	}
	bn = Fn405(m, l0)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bo != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	bp = Fn96(m, l0, j)
	a = m.M
	k = bp
h:
	af = l0 + 88
	bq = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bq + -1
	m.G0 = j + 16
	if k == 0 {
		goto j
	}
	ag = l0 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	if ah == 4000 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto w
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bf, 16891482)
	a = m.M
	goto g
t:
	t = m.G0
	S = *(*int32)(unsafe.Add(a, uint32(i+788)))
	T = 8192
	if uint32(S+T) < uint32(t) {
		X = 0
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if be != 0 {
		V = 1
		W = S
		goto y
	}
	Fn4007(m, i)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i+788)))
	V = base.B2i32(uint32(t) <= uint32(U+T))
	W = U
y:
	X = V & base.B2i32(uint32(W+-16384) <= uint32(t))
x:
	m.G0 = t
	if X == 0 {
		goto g
	}
	goto f
c:
	bd = l0 + 88
	cA = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cA + -1
	return P
j:
	*(*int32)(unsafe.Add(a, uint32(Z))) = bh
	P = Y
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bm
	k = ac
	goto h
l:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bt != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = Fn2579(m, 4)
	a = m.M
	if v != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = Fn1228(m, bu)
	a = m.M
a:
	bc = l0 + 88
	cz = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cz + -1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bs, 16891482)
	a = m.M
	goto l
w:
	u = m.G0
	ai = *(*int32)(unsafe.Add(a, uint32(l+788)))
	aj = 8192
	if uint32(ai+aj) < uint32(u) {
		an = 0
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if br != 0 {
		al = 1
		am = ai
		goto B
	}
	Fn4007(m, l)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(l+788)))
	al = base.B2i32(uint32(u) <= uint32(ak+aj))
	am = ak
B:
	an = al & base.B2i32(uint32(am+-16384) <= uint32(u))
A:
	m.G0 = u
	if an == 0 {
		goto l
	}
	goto k
z:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw != 0 {
		goto a
	}
	ap = 0
	aq = 12
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+aq)))
	if ar != bx {
		E = ar
		goto C
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = bz
C:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bA+E<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if bB != aq {
		at = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	at = as
E:
	au = at
F:
	if au == 0 {
		d = v
		y = ao
		b = ap
		goto b
	}
	bC = m.G0
	n = bC - 16
	m.G0 = n
	av = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + 1
	if aw == 4000 {
		goto G
	}
	bD = Fn5331(m)
	a = m.M
	bE = Fn4006(m, bD, 1)
	a = m.M
	if bE == 0 {
		goto H
	}
G:
	Fn95(m, l0)
	a = m.M
H:
	ax = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bF != 0 {
		w = ax
		goto m
	}
	ay = l0 + 8
	bG = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = Fn165(m, l0)
	a = m.M
	if az == 0 {
		goto n
	}
	bH = Fn405(m, l0)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bI != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	bJ = Fn96(m, l0, n)
	a = m.M
	w = bJ
m:
	aA = l0 + 88
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bK + -1
	m.G0 = n + 16
	if w == 0 {
		d = v
		y = ao
		b = ap
		goto b
	}
	aB = 0
	o = v
	p = aB
	aC = w
	F = aB
	q = 1
I:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bL == 0 {
		goto o
	}
	aD = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(bM+88)))
	if aE == aD {
		aF = aD
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = bN
J:
	if aF == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, o)
	a = m.M
	goto a
K:
	Fn2582(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = Fn1228(m, cx)
	a = m.M
	goto a
L:
	Fn2582(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = Fn1228(m, cv)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto M
	}
	b3 = Fn4493(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto K
	}
	if b < 1 {
		goto p
	}
	aV = b & 3
	if uint32(b) < 4 {
		a0 = 0
		goto N
	}
	aW = 0
	e = aW
	aX = aW
O:
	z = 4
	A = c + z
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	B = d + e
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b6+e))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	b9 = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(b8+e+z))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	aY = 8
	cb = *(*int32)(unsafe.Add(a, uint32(B+aY)))
	*(*int32)(unsafe.Add(a, uint32(ca+e+aY))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = 12
	cd = *(*int32)(unsafe.Add(a, uint32(B+aZ)))
	*(*int32)(unsafe.Add(a, uint32(cc+e+aZ))) = cd
	J = aX + z
	if b&2147483644 != J {
		e = e + 16
		aX = J
		goto O
	}
	if aV == 0 {
		goto p
	}
	a0 = J
N:
	C = a0 << 2
	a1 = aV
P:
	a2 = 4
	ce = *(*int32)(unsafe.Add(a, uint32(c+a2)))
	cf = *(*int32)(unsafe.Add(a, uint32(d+C)))
	*(*int32)(unsafe.Add(a, uint32(ce+C))) = cf
	a3 = a1 + -1
	if a3 != 0 {
		C = C + a2
		a1 = a3
		goto P
	}
p:
	Fn2582(m, d)
	a = m.M
	a4 = l0 + 88
	cg = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cg + -1
	if c != 0 {
		goto Q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	K = Fn3888(m, 1, ch)
	a = m.M
	if K != 0 {
		goto R
	}
	D = 0
e:
	P = D
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = 0
	goto F
n:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bG
	w = ax
	goto m
S:
	d = r
	y = aI
	b = p + 1
	goto b
T:
	d = r
	y = aI
	b = p + 1
	goto b
o:
	if p != q {
		r = o
		aH = q
		goto U
	}
	aG = Fn2581(m, o, q<<3)
	a = m.M
	if aG == 0 {
		goto L
	}
	r = aG
	aH = q << 1
U:
	*(*int32)(unsafe.Add(a, uint32(r+F))) = aC
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aJ = 12
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	if aK != bO {
		G = aK
		goto V
	}
	bP = Fn64(m, l0)
	a = m.M
	if bP < 0 {
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = bQ
V:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(bR+G<<2)))
	bS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bS != aJ {
		aM = 0
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	aM = aL
X:
	aN = aM
Y:
	if aN == 0 {
		goto T
	}
	aO = 1
	bT = m.G0
	s = bT - 16
	m.G0 = s
	aP = l0 + 88
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ + aO
	if aQ == 4000 {
		goto Z
	}
	bU = Fn5331(m)
	a = m.M
	bV = Fn4006(m, bU, 1)
	a = m.M
	if bV == 0 {
		goto aa
	}
Z:
	Fn95(m, l0)
	a = m.M
aa:
	aR = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bW != 0 {
		x = aR
		goto q
	}
	aS = l0 + 8
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = Fn165(m, l0)
	a = m.M
	if aT == 0 {
		goto r
	}
	bY = Fn405(m, l0)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bZ != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	b0 = Fn96(m, l0, s)
	a = m.M
	x = b0
q:
	aU = l0 + 88
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = b1 + -1
	m.G0 = s + 16
	if x == 0 {
		goto S
	}
	o = r
	p = p + aO
	aC = x
	F = F + 4
	q = aH
	goto I
W:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = 0
	goto Y
r:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bX
	x = aR
	goto q
M:
	if b != 0 {
		goto ab
	}
	H = 0
ac:
	if !(uint32(H) < 4294967284) {
		b4 = Fn4493(m)
		a = m.M
		c = 0
		goto d
	}
	I = H + 12
	f = Fn5197(m, b2, I)
	a = m.M
	if f != 0 {
		goto ad
	}
	b5 = Fn4493(m)
	a = m.M
	c = 0
	goto d
ab:
	H = b<<2 + -4
	goto ac
ad:
	if I == 0 {
		goto ae
	}
	base.MemoryFill(m, f, int32(0), I)
ae:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3888(m, cj+1, ck)
	a = m.M
	if g != 0 {
		goto af
	}
	D = 0
	goto e
R:
	ci = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = k
	D = K
	goto e
af:
	cl = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = k
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L < 2 {
		goto s
	}
	if L == 2 {
		a9 = 1
		goto ag
	}
	a5 = L + -1
	h = 4
	N = 0
ah:
	O = 4
	a6 = g + O
	cm = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = c + O
	cn = *(*int32)(unsafe.Add(a, uint32(a7)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(cm+h))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(a6)))
	cq = *(*int32)(unsafe.Add(a, uint32(a7)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+h)))
	*(*int32)(unsafe.Add(a, uint32(cp+h+O))) = cr
	a8 = N + 2
	if a5&-2 != a8 {
		h = h + 8
		N = a8
		goto ah
	}
	if a5&1 == 0 {
		goto s
	}
	a9 = N + 3
ag:
	ba = 4
	cs = *(*int32)(unsafe.Add(a, uint32(g+ba)))
	bb = a9 << 2
	ct = *(*int32)(unsafe.Add(a, uint32(c+ba)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+bb+-4)))
	*(*int32)(unsafe.Add(a, uint32(cs+bb))) = cu
s:
	D = g
	goto e
}
func Fn186(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, i, t, S, T, be, U, V, W, X, bf, Y, bg, Z, bh int32
	var bi, j, aa, ab, bj, bk, ac, bl, ad, bm, ae, bn, bo, bp, k, af int32
	var bq, ag, ah, l, u, ai, aj, br, ak, al, am, an, bs, bt, ao, v int32
	var bu, bv, bw, ap, aq, ar, bx, by, bz, E, bA, as, bB, at, au, bC int32
	var n, av, aw, bD, bE, ax, bF, ay, bG, az, bH, bI, bJ, w, aA, bK int32
	var aB, o, p, aC, F, q, bL, aD, bM, aE, bN, aF, aG, r, aH, aI int32
	var aJ, aK, bO, bP, bQ, G, bR, aL, bS, aM, aN, aO, bT, s, aP, aQ int32
	var bU, bV, aR, bW, aS, bX, aT, bY, bZ, b0, x, aU, b1, d, y, b int32
	var b2, b3, H, b4, I, f, b5, c, aV, aW, e, aX, z, A, b6, B int32
	var b7, b8, b9, ca, aY, cb, cc, aZ, cd, J, a0, C, a1, a2, ce, cf int32
	var a3, a4, cg, ch, K, ci, cj, ck, g, cl, L, a5, h, N, O, a6 int32
	var cm, a7, cn, co, cp, cq, cr, a8, a9, ba, cs, bb, ct, cu, D, cv int32
	var cw, cx, cy, bc, cz, P, bd, cA int32
	_, _, _, _, _, _ = bv, b3, b4, b5, cw, cy
	Q = l0 + 88
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	if R == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto t
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Y = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bg != 0 {
		P = Y
		goto c
	}
	Z = l0 + 8
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	bi = m.G0
	j = bi - 16
	m.G0 = j
	aa = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab + 1
	if ab == 4000 {
		goto u
	}
	bj = Fn5331(m)
	a = m.M
	bk = Fn4006(m, bj, 1)
	a = m.M
	if bk == 0 {
		goto v
	}
u:
	Fn95(m, l0)
	a = m.M
v:
	ac = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bl != 0 {
		k = ac
		goto h
	}
	ad = l0 + 8
	bm = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = Fn162(m, l0)
	a = m.M
	if ae == 0 {
		goto i
	}
	bn = Fn405(m, l0)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bo != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	bp = Fn96(m, l0, j)
	a = m.M
	k = bp
h:
	af = l0 + 88
	bq = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bq + -1
	m.G0 = j + 16
	if k == 0 {
		goto j
	}
	ag = l0 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	if ah == 4000 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto w
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bf, 16891482)
	a = m.M
	goto g
t:
	t = m.G0
	S = *(*int32)(unsafe.Add(a, uint32(i+788)))
	T = 8192
	if uint32(S+T) < uint32(t) {
		X = 0
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if be != 0 {
		V = 1
		W = S
		goto y
	}
	Fn4007(m, i)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i+788)))
	V = base.B2i32(uint32(t) <= uint32(U+T))
	W = U
y:
	X = V & base.B2i32(uint32(W+-16384) <= uint32(t))
x:
	m.G0 = t
	if X == 0 {
		goto g
	}
	goto f
c:
	bd = l0 + 88
	cA = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cA + -1
	return P
j:
	*(*int32)(unsafe.Add(a, uint32(Z))) = bh
	P = Y
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bm
	k = ac
	goto h
l:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bt != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = Fn2579(m, 4)
	a = m.M
	if v != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = Fn1228(m, bu)
	a = m.M
a:
	bc = l0 + 88
	cz = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cz + -1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bs = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bs, 16891482)
	a = m.M
	goto l
w:
	u = m.G0
	ai = *(*int32)(unsafe.Add(a, uint32(l+788)))
	aj = 8192
	if uint32(ai+aj) < uint32(u) {
		an = 0
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if br != 0 {
		al = 1
		am = ai
		goto B
	}
	Fn4007(m, l)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(l+788)))
	al = base.B2i32(uint32(u) <= uint32(ak+aj))
	am = ak
B:
	an = al & base.B2i32(uint32(am+-16384) <= uint32(u))
A:
	m.G0 = u
	if an == 0 {
		goto l
	}
	goto k
z:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw != 0 {
		goto a
	}
	ap = 0
	aq = 12
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+aq)))
	if ar != bx {
		E = ar
		goto C
	}
	by = Fn64(m, l0)
	a = m.M
	if by < 0 {
		goto D
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = bz
C:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bA+E<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if bB != aq {
		at = 0
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	at = as
E:
	au = at
F:
	if au == 0 {
		d = v
		y = ao
		b = ap
		goto b
	}
	bC = m.G0
	n = bC - 16
	m.G0 = n
	av = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + 1
	if aw == 4000 {
		goto G
	}
	bD = Fn5331(m)
	a = m.M
	bE = Fn4006(m, bD, 1)
	a = m.M
	if bE == 0 {
		goto H
	}
G:
	Fn95(m, l0)
	a = m.M
H:
	ax = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bF != 0 {
		w = ax
		goto m
	}
	ay = l0 + 8
	bG = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = Fn162(m, l0)
	a = m.M
	if az == 0 {
		goto n
	}
	bH = Fn405(m, l0)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bI != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	bJ = Fn96(m, l0, n)
	a = m.M
	w = bJ
m:
	aA = l0 + 88
	bK = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bK + -1
	m.G0 = n + 16
	if w == 0 {
		d = v
		y = ao
		b = ap
		goto b
	}
	aB = 0
	o = v
	p = aB
	aC = w
	F = aB
	q = 1
I:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bL == 0 {
		goto o
	}
	aD = 0
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = *(*int32)(unsafe.Add(a, uint32(bM+88)))
	if aE == aD {
		aF = aD
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	aF = bN
J:
	if aF == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, o)
	a = m.M
	goto a
K:
	Fn2582(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = Fn1228(m, cx)
	a = m.M
	goto a
L:
	Fn2582(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	cw = Fn1228(m, cv)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto M
	}
	b3 = Fn4493(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto K
	}
	if b < 1 {
		goto p
	}
	aV = b & 3
	if uint32(b) < 4 {
		a0 = 0
		goto N
	}
	aW = 0
	e = aW
	aX = aW
O:
	z = 4
	A = c + z
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	B = d + e
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b6+e))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	b9 = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(b8+e+z))) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	aY = 8
	cb = *(*int32)(unsafe.Add(a, uint32(B+aY)))
	*(*int32)(unsafe.Add(a, uint32(ca+e+aY))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = 12
	cd = *(*int32)(unsafe.Add(a, uint32(B+aZ)))
	*(*int32)(unsafe.Add(a, uint32(cc+e+aZ))) = cd
	J = aX + z
	if b&2147483644 != J {
		e = e + 16
		aX = J
		goto O
	}
	if aV == 0 {
		goto p
	}
	a0 = J
N:
	C = a0 << 2
	a1 = aV
P:
	a2 = 4
	ce = *(*int32)(unsafe.Add(a, uint32(c+a2)))
	cf = *(*int32)(unsafe.Add(a, uint32(d+C)))
	*(*int32)(unsafe.Add(a, uint32(ce+C))) = cf
	a3 = a1 + -1
	if a3 != 0 {
		C = C + a2
		a1 = a3
		goto P
	}
p:
	Fn2582(m, d)
	a = m.M
	a4 = l0 + 88
	cg = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cg + -1
	if c != 0 {
		goto Q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	K = Fn3888(m, 1, ch)
	a = m.M
	if K != 0 {
		goto R
	}
	D = 0
e:
	P = D
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = 0
	goto F
n:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bG
	w = ax
	goto m
S:
	d = r
	y = aI
	b = p + 1
	goto b
T:
	d = r
	y = aI
	b = p + 1
	goto b
o:
	if p != q {
		r = o
		aH = q
		goto U
	}
	aG = Fn2581(m, o, q<<3)
	a = m.M
	if aG == 0 {
		goto L
	}
	r = aG
	aH = q << 1
U:
	*(*int32)(unsafe.Add(a, uint32(r+F))) = aC
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aJ = 12
	aK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	if aK != bO {
		G = aK
		goto V
	}
	bP = Fn64(m, l0)
	a = m.M
	if bP < 0 {
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = bQ
V:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(bR+G<<2)))
	bS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if bS != aJ {
		aM = 0
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	aM = aL
X:
	aN = aM
Y:
	if aN == 0 {
		goto T
	}
	aO = 1
	bT = m.G0
	s = bT - 16
	m.G0 = s
	aP = l0 + 88
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ + aO
	if aQ == 4000 {
		goto Z
	}
	bU = Fn5331(m)
	a = m.M
	bV = Fn4006(m, bU, 1)
	a = m.M
	if bV == 0 {
		goto aa
	}
Z:
	Fn95(m, l0)
	a = m.M
aa:
	aR = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bW != 0 {
		x = aR
		goto q
	}
	aS = l0 + 8
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = Fn162(m, l0)
	a = m.M
	if aT == 0 {
		goto r
	}
	bY = Fn405(m, l0)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bZ != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	b0 = Fn96(m, l0, s)
	a = m.M
	x = b0
q:
	aU = l0 + 88
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = b1 + -1
	m.G0 = s + 16
	if x == 0 {
		goto S
	}
	o = r
	p = p + aO
	aC = x
	F = F + 4
	q = aH
	goto I
W:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aN = 0
	goto Y
r:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bX
	x = aR
	goto q
M:
	if b != 0 {
		goto ab
	}
	H = 0
ac:
	if !(uint32(H) < 4294967284) {
		b4 = Fn4493(m)
		a = m.M
		c = 0
		goto d
	}
	I = H + 12
	f = Fn5197(m, b2, I)
	a = m.M
	if f != 0 {
		goto ad
	}
	b5 = Fn4493(m)
	a = m.M
	c = 0
	goto d
ab:
	H = b<<2 + -4
	goto ac
ad:
	if I == 0 {
		goto ae
	}
	base.MemoryFill(m, f, int32(0), I)
ae:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3888(m, cj+1, ck)
	a = m.M
	if g != 0 {
		goto af
	}
	D = 0
	goto e
R:
	ci = *(*int32)(unsafe.Add(a, uint32(K+4)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = k
	D = K
	goto e
af:
	cl = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = k
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L < 2 {
		goto s
	}
	if L == 2 {
		a9 = 1
		goto ag
	}
	a5 = L + -1
	h = 4
	N = 0
ah:
	O = 4
	a6 = g + O
	cm = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = c + O
	cn = *(*int32)(unsafe.Add(a, uint32(a7)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(cm+h))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(a6)))
	cq = *(*int32)(unsafe.Add(a, uint32(a7)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+h)))
	*(*int32)(unsafe.Add(a, uint32(cp+h+O))) = cr
	a8 = N + 2
	if a5&-2 != a8 {
		h = h + 8
		N = a8
		goto ah
	}
	if a5&1 == 0 {
		goto s
	}
	a9 = N + 3
ag:
	ba = 4
	cs = *(*int32)(unsafe.Add(a, uint32(g+ba)))
	bb = a9 << 2
	ct = *(*int32)(unsafe.Add(a, uint32(c+ba)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+bb+-4)))
	*(*int32)(unsafe.Add(a, uint32(cs+bb))) = cu
s:
	D = g
	goto e
}
func Fn187(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, i, p, N, O, aS, P, Q, R, S, aT, T, aU, U, aV int32
	var y, V, W, j, q, X, Y, aW, Z, aa, ab, ac, aX, aY, ad, r int32
	var aZ, a0, a1, ae, af, ag, a2, a3, a4, z, a5, ah, a6, ai, aj, ak int32
	var al, k, l, am, A, n, a7, an, a8, ao, a9, ap, aq, o, ar, as int32
	var at, au, ba, bb, bc, B, bd, av, be, aw, ax, ay, d, s, b, bf int32
	var bg, C, bh, D, f, bi, c, az, aA, e, aB, t, u, bj, v, bk int32
	var bl, bm, bn, aC, bo, bp, aD, bq, E, aE, w, aF, aG, br, bs, aH int32
	var aI, bt, bu, F, bv, bw, bx, g, by, G, aJ, h, H, I, aK, bz int32
	var aL, bA, bB, bC, bD, bE, aM, aN, aO, bF, aP, bG, bH, x, bI, bJ int32
	var bK, bL, aQ, bM, J, aR, bN int32
	_, _, _, _, _, _ = a0, bg, bh, bi, bJ, bL
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto f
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
g:
	T = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU != 0 {
		J = T
		goto c
	}
	U = l0 + 8
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	y = Fn402(m, l0)
	a = m.M
	if y == 0 {
		goto h
	}
	V = l0 + 88
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	if W == 4000 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto o
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aT, 16891482)
	a = m.M
	goto g
n:
	p = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(i+788)))
	O = 8192
	if uint32(N+O) < uint32(p) {
		S = 0
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aS != 0 {
		Q = 1
		R = N
		goto q
	}
	Fn4007(m, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i+788)))
	Q = base.B2i32(uint32(p) <= uint32(P+O))
	R = P
q:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(p))
p:
	m.G0 = p
	if S == 0 {
		goto g
	}
	goto f
c:
	aR = l0 + 88
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bN + -1
	return J
h:
	*(*int32)(unsafe.Add(a, uint32(U))) = aV
	J = T
	goto c
j:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = Fn2579(m, 4)
	a = m.M
	if r != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = Fn1228(m, aZ)
	a = m.M
a:
	aQ = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bM + -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aX, 16891482)
	a = m.M
	goto j
o:
	q = m.G0
	X = *(*int32)(unsafe.Add(a, uint32(j+788)))
	Y = 8192
	if uint32(X+Y) < uint32(q) {
		ac = 0
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aW != 0 {
		aa = 1
		ab = X
		goto t
	}
	Fn4007(m, j)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(j+788)))
	aa = base.B2i32(uint32(q) <= uint32(Z+Y))
	ab = Z
t:
	ac = aa & base.B2i32(uint32(ab+-16384) <= uint32(q))
s:
	m.G0 = q
	if ac == 0 {
		goto j
	}
	goto i
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a1 != 0 {
		goto a
	}
	ae = 0
	af = 12
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	if ag != a2 {
		z = ag
		goto u
	}
	a3 = Fn64(m, l0)
	a = m.M
	if a3 < 0 {
		goto v
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = a4
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(a5+z<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a6 != af {
		ai = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	ai = ah
w:
	aj = ai
x:
	if aj == 0 {
		d = r
		s = ad
		b = ae
		goto b
	}
	ak = Fn402(m, l0)
	a = m.M
	if ak == 0 {
		d = r
		s = ad
		b = ae
		goto b
	}
	al = 0
	k = r
	l = al
	am = ak
	A = al
	n = 1
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a7 == 0 {
		goto k
	}
	an = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if ao == an {
		ap = an
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = a9
z:
	if ap == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, k)
	a = m.M
	goto a
A:
	Fn2582(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = Fn1228(m, bK)
	a = m.M
	goto a
B:
	Fn2582(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	bJ = Fn1228(m, bI)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s
	bf = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto C
	}
	bg = Fn4493(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto A
	}
	if b < 1 {
		goto l
	}
	az = b & 3
	if uint32(b) < 4 {
		aE = 0
		goto D
	}
	aA = 0
	e = aA
	aB = aA
E:
	t = 4
	u = c + t
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	v = d + e
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bj+e))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	bm = *(*int32)(unsafe.Add(a, uint32(v+t)))
	*(*int32)(unsafe.Add(a, uint32(bl+e+t))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	aC = 8
	bo = *(*int32)(unsafe.Add(a, uint32(v+aC)))
	*(*int32)(unsafe.Add(a, uint32(bn+e+aC))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	aD = 12
	bq = *(*int32)(unsafe.Add(a, uint32(v+aD)))
	*(*int32)(unsafe.Add(a, uint32(bp+e+aD))) = bq
	E = aB + t
	if b&2147483644 != E {
		e = e + 16
		aB = E
		goto E
	}
	if az == 0 {
		goto l
	}
	aE = E
D:
	w = aE << 2
	aF = az
F:
	aG = 4
	br = *(*int32)(unsafe.Add(a, uint32(c+aG)))
	bs = *(*int32)(unsafe.Add(a, uint32(d+w)))
	*(*int32)(unsafe.Add(a, uint32(br+w))) = bs
	aH = aF + -1
	if aH != 0 {
		w = w + aG
		aF = aH
		goto F
	}
l:
	Fn2582(m, d)
	a = m.M
	aI = l0 + 88
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bt + -1
	if c != 0 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = Fn3888(m, 1, bu)
	a = m.M
	if F != 0 {
		goto H
	}
	x = 0
e:
	J = x
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aj = 0
	goto x
I:
	d = o
	s = as
	b = l + 1
	goto b
J:
	d = o
	s = as
	b = l + 1
	goto b
k:
	if l != n {
		o = k
		ar = n
		goto K
	}
	aq = Fn2581(m, k, n<<3)
	a = m.M
	if aq == 0 {
		goto B
	}
	o = aq
	ar = n << 1
K:
	*(*int32)(unsafe.Add(a, uint32(o+A))) = am
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = 12
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if au != ba {
		B = au
		goto L
	}
	bb = Fn64(m, l0)
	a = m.M
	if bb < 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = bc
L:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bd+B<<2)))
	be = *(*int32)(unsafe.Add(a, uint32(av)))
	if be != at {
		aw = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aw = av
N:
	ax = aw
O:
	if ax == 0 {
		goto J
	}
	ay = Fn402(m, l0)
	a = m.M
	if ay == 0 {
		goto I
	}
	k = o
	l = l + 1
	am = ay
	A = A + 4
	n = ar
	goto y
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ax = 0
	goto O
C:
	if b != 0 {
		goto P
	}
	C = 0
Q:
	if !(uint32(C) < 4294967284) {
		bh = Fn4493(m)
		a = m.M
		c = 0
		goto d
	}
	D = C + 12
	f = Fn5197(m, bf, D)
	a = m.M
	if f != 0 {
		goto R
	}
	bi = Fn4493(m)
	a = m.M
	c = 0
	goto d
P:
	C = b<<2 + -4
	goto Q
R:
	if D == 0 {
		goto S
	}
	base.MemoryFill(m, f, int32(0), D)
S:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
G:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3888(m, bw+1, bx)
	a = m.M
	if g != 0 {
		goto T
	}
	x = 0
	goto e
H:
	bv = *(*int32)(unsafe.Add(a, uint32(F+4)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = y
	x = F
	goto e
T:
	by = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(by))) = y
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G < 2 {
		goto m
	}
	if G == 2 {
		aN = 1
		goto U
	}
	aJ = G + -1
	h = 4
	H = 0
V:
	I = 4
	aK = g + I
	bz = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = c + I
	bA = *(*int32)(unsafe.Add(a, uint32(aL)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bz+h))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(aK)))
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+h)))
	*(*int32)(unsafe.Add(a, uint32(bC+h+I))) = bE
	aM = H + 2
	if aJ&-2 != aM {
		h = h + 8
		H = aM
		goto V
	}
	if aJ&1 == 0 {
		goto m
	}
	aN = H + 3
U:
	aO = 4
	bF = *(*int32)(unsafe.Add(a, uint32(g+aO)))
	aP = aN << 2
	bG = *(*int32)(unsafe.Add(a, uint32(c+aO)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+aP+-4)))
	*(*int32)(unsafe.Add(a, uint32(bF+aP))) = bH
m:
	x = g
	goto e
}
func Fn229(m *base.Module, l0 int32) int32 {
	a := m.M
	var bb, e, S, T, n, v, U, V, bc, W, X, Y, Z, bd, aa, ab int32
	var be, bf, bg, ac, bh, bi, ad, o, bj, ae, bk, bl, af, z, ag, bm int32
	var f, h, ah, ai, bn, bo, aj, p, bp, ak, bq, i, al, br, am, bs int32
	var an, bt, ao, bu, bv, ap, bw, A, w, g, B, aq, q, x, ar, as int32
	var bx, at, au, av, aw, by, y, bz, r, bA, bB, bC, bD, ax, ay, az int32
	var C, aA, bE, bF, bG, D, bH, aB, bI, aC, aD, E, F, G, bJ, H int32
	var aE, I, aF, aG, s, aH, bK, bL, bM, bN, bO, bP, bQ, c, j, bR int32
	var aI, bS, aJ, bT, aK, bU, J, aL, bV, bW, bX, K, bY, aM, bZ, aN int32
	var aO, L, N, O, b0, P, aP, Q, aQ, aR, t, aS, b1, b2, b3, b4 int32
	var b5, b6, b7, d, k, b8, aT, b9, aU, ca, aV, cb, aW, b, aX, aY int32
	var cc, aZ, a0, cd, ce, a1, u, cf, a2, cg, l, a3, ch, a4, ci, a5 int32
	var cj, a6, ck, cl, a7, cm, R, a8, cn, co, cp, a9, ba int32
	bb = m.G0
	e = bb - 16
	m.G0 = e
	S = l0 + 88
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	if T == 4000 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto u
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	aa = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	if ab != be {
		ac = ab
		goto v
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = bg
v:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+ac<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	if ad == 0 {
		goto i
	}
	o = ad
x:
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if bj != 1139 {
		goto y
	}
	ae = 8
	bk = *(*int32)(unsafe.Add(a, uint32(o+ae)))
	*(*int32)(unsafe.Add(a, uint32(l0+ae))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(e+aa))) = bl
	z = 1
j:
	if z == 0 {
		goto z
	}
	ag = l0 + 88
	bm = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bm + -1
k:
	co = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = co
A:
	m.G0 = e + 16
	return ba
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bd, 16891482)
	a = m.M
	goto h
u:
	v = m.G0
	U = *(*int32)(unsafe.Add(a, uint32(n+788)))
	V = 8192
	if uint32(U+V) < uint32(v) {
		Z = 0
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bc != 0 {
		X = 1
		Y = U
		goto C
	}
	Fn4007(m, n)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(n+788)))
	X = base.B2i32(uint32(v) <= uint32(W+V))
	Y = W
C:
	Z = X & base.B2i32(uint32(Y+-16384) <= uint32(v))
B:
	m.G0 = v
	if Z == 0 {
		goto h
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = a9 + -1
	ba = 0
	goto A
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cp = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	a9 = cp + -1
	goto l
z:
	f = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = 1139
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+h<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	if aj == 0 {
		goto D
	}
	p = aj
E:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if bp == ah {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if ak != 0 {
		p = ak
		goto E
	}
D:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn5197(m, bq, 16)
	a = m.M
	if i != 0 {
		goto G
	}
	A = -1
m:
	if A != 0 {
		goto n
	}
	w = l0 + 88
	g = l0 + 60
	B = h
H:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
	if aq == 4000 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q != 0 {
		goto I
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = -1
	goto j
i:
	z = 0
	goto j
y:
	af = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if af != 0 {
		o = af
		goto x
	}
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aX + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B
	goto k
n:
	a8 = l0 + 88
	cn = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cn + -1
	goto k
F:
	*(*int32)(unsafe.Add(a, uint32(p+4))) = ai
	ap = 8
	bw = *(*int32)(unsafe.Add(a, uint32(l0+ap)))
	*(*int32)(unsafe.Add(a, uint32(p+ap))) = bw
	A = 0
	goto m
G:
	al = 4
	*(*int32)(unsafe.Add(a, uint32(i+al))) = ai
	br = *(*int32)(unsafe.Add(a, uint32(l0+al)))
	am = br + h<<2
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 28
	bt = *(*int32)(unsafe.Add(a, uint32(bs+an)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bt
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ao = 8
	bu = *(*int32)(unsafe.Add(a, uint32(l0+ao)))
	*(*int32)(unsafe.Add(a, uint32(i+ao))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(bv+an))) = i
	A = 0
	goto m
q:
	y = 0
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if bz != 0 {
		b = y
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if r != bA {
		goto J
	}
	bB = Fn64(m, l0)
	a = m.M
	if bB < 0 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if bC != 0 {
		b = y
		goto a
	}
J:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(bD+r<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	az = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	C = Fn229(m, l0)
	a = m.M
	if C == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aA != bE {
		D = aA
		goto K
	}
	bF = Fn64(m, l0)
	a = m.M
	if bF < 0 {
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = bG
K:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(bH+D<<2)))
	bI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bI != 14 {
		aC = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aC = aB
M:
	aD = aC
N:
	if aD == 0 {
		goto c
	}
	E = Fn231(m, l0)
	a = m.M
	if E == 0 {
		goto c
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if G+-1 < F {
		s = F
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = G<<2 + bJ + -4
	aE = G
O:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(aF+-4) < 3 {
		goto P
	}
	if aF != 0 {
		s = I
		goto r
	}
P:
	aG = aE + -1
	if 0 < aG {
		H = H + -4
		aE = aG
		goto O
	}
	s = I
r:
	if s == 0 {
		b = F
		goto a
	}
	aH = 20
	bK = *(*int32)(unsafe.Add(a, uint32(s+aH)))
	bL = *(*int32)(unsafe.Add(a, uint32(s+24)))
	bM = *(*int32)(unsafe.Add(a, uint32(l0+aH)))
	if C != 0 {
		goto Q
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bO, 16850579)
	a = m.M
	j = bN
d:
	if j == 0 {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if bR == 0 {
		b = j
		goto a
	}
R:
	aI = 0
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bS+88)))
	if aJ == aI {
		aK = aI
		goto S
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = bT
S:
	if aK == 0 {
		b = j
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, by, 16891482)
	a = m.M
	goto q
I:
	x = m.G0
	ar = *(*int32)(unsafe.Add(a, uint32(q+788)))
	as = 8192
	if uint32(ar+as) < uint32(x) {
		aw = 0
		goto T
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if bx != 0 {
		au = 1
		av = ar
		goto U
	}
	Fn4007(m, q)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q+788)))
	au = base.B2i32(uint32(x) <= uint32(at+as))
	av = at
U:
	aw = au & base.B2i32(uint32(av+-16384) <= uint32(x))
T:
	m.G0 = x
	if aw == 0 {
		goto q
	}
	goto o
a:
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if cc != 0 {
		a9 = aY
		goto l
	}
	if b == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aZ <= B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	a0 = 1139
	cd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+h<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ce+28)))
	if a1 == 0 {
		goto V
	}
	u = a1
W:
	cf = *(*int32)(unsafe.Add(a, uint32(u)))
	if cf == a0 {
		goto X
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if a2 != 0 {
		u = a2
		goto W
	}
V:
	cg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = Fn5197(m, cg, 16)
	a = m.M
	if l != 0 {
		goto Y
	}
	R = -1
s:
	if R == 0 {
		B = aZ
		goto H
	}
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if bU != 0 {
		b = y
		goto a
	}
	J = Fn229(m, l0)
	a = m.M
	if J == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aL != bV {
		K = aL
		goto Z
	}
	bW = Fn64(m, l0)
	a = m.M
	if bW < 0 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = bX
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(bY+K<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bZ != 15 {
		aN = 0
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K + 1
	aN = aM
ab:
	aO = aN
ac:
	if aO == 0 {
		goto e
	}
	L = Fn231(m, l0)
	a = m.M
	if L == 0 {
		goto e
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if O+-1 < N {
		t = N
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	P = O<<2 + b0 + -4
	aP = O
ad:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(aQ+-4) < 3 {
		goto ae
	}
	if aQ != 0 {
		t = Q
		goto t
	}
ae:
	aR = aP + -1
	if 0 < aR {
		P = P + -4
		aP = aR
		goto ad
	}
	t = Q
t:
	if t == 0 {
		b = N
		goto a
	}
	aS = 20
	b1 = *(*int32)(unsafe.Add(a, uint32(t+aS)))
	b2 = *(*int32)(unsafe.Add(a, uint32(t+24)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	if J != 0 {
		goto af
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, b5, 16850579)
	a = m.M
	k = b4
f:
	if k == 0 {
		goto ag
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b8 == 0 {
		b = k
		goto a
	}
ag:
	aT = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(b9+88)))
	if aU == aT {
		aV = aT
		goto ah
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = ca
ah:
	if aV != 0 {
		goto b
	}
	b = k
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aD = 0
	goto N
Q:
	if E == 0 {
		bP = 0
		bQ = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, bQ, 16850543)
		a = m.M
		j = bP
		goto d
	}
	c = Fn5197(m, bM, 36)
	a = m.M
	if c == 0 {
		j = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bL
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bK
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ay
	*(*int32)(unsafe.Add(a, uint32(c+20))) = az
	*(*int32)(unsafe.Add(a, uint32(c+12))) = E
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = C
	j = c
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	if cb != 0 {
		b = y
		goto a
	}
	aW = Fn231(m, l0)
	a = m.M
	if aW != 0 {
		b = aW
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	b = 0
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aO = 0
	goto ac
af:
	if L == 0 {
		b6 = 0
		b7 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, b7, 16850543)
		a = m.M
		k = b6
		goto f
	}
	d = Fn5197(m, b3, 36)
	a = m.M
	if d == 0 {
		k = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	*(*int32)(unsafe.Add(a, uint32(d+32))) = b2
	*(*int32)(unsafe.Add(a, uint32(d+28))) = b1
	*(*int32)(unsafe.Add(a, uint32(d+24))) = ay
	*(*int32)(unsafe.Add(a, uint32(d+20))) = az
	*(*int32)(unsafe.Add(a, uint32(d+12))) = L
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 2
	*(*int32)(unsafe.Add(a, uint32(d+4))) = J
	k = d
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(u+4))) = b
	a7 = 8
	cm = *(*int32)(unsafe.Add(a, uint32(l0+a7)))
	*(*int32)(unsafe.Add(a, uint32(u+a7))) = cm
	R = 0
	goto s
Y:
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(l+a3))) = b
	ch = *(*int32)(unsafe.Add(a, uint32(l0+a3)))
	a4 = ch + h<<2
	ci = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = 28
	cj = *(*int32)(unsafe.Add(a, uint32(ci+a5)))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = cj
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	a6 = 8
	ck = *(*int32)(unsafe.Add(a, uint32(l0+a6)))
	*(*int32)(unsafe.Add(a, uint32(l+a6))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(cl+a5))) = l
	R = 0
	goto s
}
func Fn271(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, X, i, o, Y, Z, bJ, aa, ab, ac, ad, bK, ae, bL, af, bM int32
	var ag, ah, bN, bO, bP, ai, aj, ak, al, z, bQ, bR, bS, bT, am, bU int32
	var an, bV, ao, ap, bW, aq, ar, bX, as, bY, at, bZ, p, b0, q, au int32
	var av, aw, j, r, ax, ay, b1, az, aA, aB, aC, b2, b3, b4, A, b5 int32
	var b6, b7, aD, aE, b8, b9, ca, B, cb, aF, cc, aG, aH, aI, aJ, cd int32
	var ce, cf, aK, aL, aM, aN, C, cg, ch, ci, cj, aO, ck, aP, cl, aQ int32
	var aR, cm, aS, aT, cn, aU, co, aV, cp, s, cq, D, aW, E, aX, k int32
	var aY, F, G, l, H, I, cr, aZ, cs, a0, ct, a1, a2, cu, cv, n int32
	var a3, a4, a5, a6, cw, cx, cy, J, cz, a7, cA, a8, a9, ba, bb, bc int32
	var cB, cC, cD, bd, be, bf, bg, K, cE, cF, cG, cH, bh, cI, bi, cJ int32
	var bj, bk, cK, bl, bm, cL, bn, cM, bo, cN, t, cO, L, bp, e, N int32
	var b, cP, cQ, O, cR, P, f, cS, c, bq, br, d, bs, u, v, cT int32
	var w, cU, cV, cW, cX, bt, cY, cZ, bu, c0, Q, bv, x, bw, bx, c1 int32
	var c2, by, bz, c3, c4, R, c5, c6, c7, g, c8, S, bA, h, T, U int32
	var bB, c9, bC, da, db, dc, dd, de, bD, bE, bF, df, bG, dg, dh, y int32
	var di, dj, bH, dk, V, bI, dl int32
	_, _, _, _, _, _ = b6, cv, cQ, cR, cS, dj
	W = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	if X == 4000 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto x
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ae = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bL != 0 {
		V = ae
		goto e
	}
	af = l0 + 8
	bM = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = l0 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	if ah == 4000 {
		goto y
	}
	bN = Fn5331(m)
	a = m.M
	bO = Fn4006(m, bN, 1)
	a = m.M
	if bO == 0 {
		goto z
	}
y:
	Fn95(m, l0)
	a = m.M
z:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP != 0 {
		p = 0
		goto f
	}
	ai = l0 + 8
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = Fn241(m, l0)
	a = m.M
	if ak != 0 {
		p = ak
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	al = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(al)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bQ != 0 {
		q = 0
		au = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = z + 1
	if z == 4000 {
		goto B
	}
	bR = Fn5331(m)
	a = m.M
	bS = Fn4006(m, bR, 1)
	a = m.M
	if bS == 0 {
		goto C
	}
B:
	Fn95(m, l0)
	a = m.M
C:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bT != 0 {
		goto b
	}
	am = l0 + 8
	bU = *(*int32)(unsafe.Add(a, uint32(am)))
	an = Fn209(m, l0)
	a = m.M
	if an != 0 {
		aq = an
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bV != 0 {
		goto b
	}
	ao = Fn165(m, l0)
	a = m.M
	if ao == 0 {
		goto b
	}
	ap = 0
	bW = Fn68(m, ap, 5, l0, 53)
	a = m.M
	if bW == ap {
		goto b
	}
	aq = ao
D:
	ar = l0 + 88
	bX = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bX + -1
	as = 0
	bY = Fn68(m, as, 5, l0, 22)
	a = m.M
	if bY == as {
		goto n
	}
	p = aq
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	q = p
	au = b0
A:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = au + -1
	if q == 0 {
		goto o
	}
	av = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + 1
	if aw == 4000 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto E
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bK, 16891482)
	a = m.M
	goto m
x:
	o = m.G0
	Y = *(*int32)(unsafe.Add(a, uint32(i+788)))
	Z = 8192
	if uint32(Y+Z) < uint32(o) {
		ad = 0
		goto F
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if bJ != 0 {
		ab = 1
		ac = Y
		goto G
	}
	Fn4007(m, i)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(i+788)))
	ab = base.B2i32(uint32(o) <= uint32(aa+Z))
	ac = aa
G:
	ad = ab & base.B2i32(uint32(ac+-16384) <= uint32(o))
F:
	m.G0 = o
	if ad == 0 {
		goto m
	}
	goto l
e:
	bI = l0 + 88
	dl = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dl + -1
	return V
o:
	*(*int32)(unsafe.Add(a, uint32(af))) = bM
	V = ae
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aj
	p = 0
	goto f
b:
	at = l0 + 88
	bZ = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bZ + -1
	goto n
q:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = Fn2579(m, 4)
	a = m.M
	if A != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = Fn1228(m, b5)
	a = m.M
a:
	bH = l0 + 88
	dk = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = dk + -1
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, b2, 16891482)
	a = m.M
	goto q
E:
	r = m.G0
	ax = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ay = 8192
	if uint32(ax+ay) < uint32(r) {
		aC = 0
		goto I
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if b1 != 0 {
		aA = 1
		aB = ax
		goto J
	}
	Fn4007(m, j)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(j+788)))
	aA = base.B2i32(uint32(r) <= uint32(az+ay))
	aB = az
J:
	aC = aA & base.B2i32(uint32(aB+-16384) <= uint32(r))
I:
	m.G0 = r
	if aC == 0 {
		goto q
	}
	goto p
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 != 0 {
		goto a
	}
	aD = 12
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+aD)))
	if aE != b8 {
		B = aE
		goto K
	}
	b9 = Fn64(m, l0)
	a = m.M
	if b9 < 0 {
		goto L
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = ca
K:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(cb+B<<2)))
	cc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cc != aD {
		aG = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	aG = aF
M:
	aH = aG
N:
	if aH == 0 {
		goto r
	}
	aI = l0 + 88
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ + 1
	if aJ == 4000 {
		goto O
	}
	cd = Fn5331(m)
	a = m.M
	ce = Fn4006(m, cd, 1)
	a = m.M
	if ce == 0 {
		goto P
	}
O:
	Fn95(m, l0)
	a = m.M
P:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cf != 0 {
		s = 0
		goto g
	}
	aK = l0 + 8
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = Fn241(m, l0)
	a = m.M
	if aM != 0 {
		s = aM
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aN = l0 + 88
	C = *(*int32)(unsafe.Add(a, uint32(aN)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cg != 0 {
		D = 0
		aW = C
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = C + 1
	if C == 4000 {
		goto R
	}
	ch = Fn5331(m)
	a = m.M
	ci = Fn4006(m, ch, 1)
	a = m.M
	if ci == 0 {
		goto S
	}
R:
	Fn95(m, l0)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cj != 0 {
		goto c
	}
	aO = l0 + 8
	ck = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = Fn209(m, l0)
	a = m.M
	if aP != 0 {
		aS = aP
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cl != 0 {
		goto c
	}
	aQ = Fn165(m, l0)
	a = m.M
	if aQ == 0 {
		goto c
	}
	aR = 0
	cm = Fn68(m, aR, 5, l0, 53)
	a = m.M
	if cm == aR {
		goto c
	}
	aS = aQ
T:
	aT = l0 + 88
	cn = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = cn + -1
	aU = 0
	co = Fn68(m, aU, 5, l0, 22)
	a = m.M
	if co == aU {
		goto s
	}
	s = aS
g:
	cq = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	D = s
	aW = cq
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aW + -1
	if D == 0 {
		goto r
	}
	E = 0
	aX = 1
	k = A
	aY = D
	F = E
	G = E
	l = aX
	H = E
	I = aX
U:
	cr = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cr == 0 {
		goto t
	}
	aZ = 0
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	a0 = *(*int32)(unsafe.Add(a, uint32(cs+88)))
	if a0 == aZ {
		a1 = aZ
		goto V
	}
	ct = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	a1 = ct
V:
	if a1 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, k)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N
	cP = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto W
	}
	cQ = Fn4493(m)
	a = m.M
	c = 0
i:
	if c == 0 {
		goto X
	}
	if b < 1 {
		goto u
	}
	bq = b & 3
	if uint32(b) < 4 {
		bv = 0
		goto Y
	}
	br = 0
	d = br
	bs = br
Z:
	u = 4
	v = c + u
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	w = e + d
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(cT+d))) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	cW = *(*int32)(unsafe.Add(a, uint32(w+u)))
	*(*int32)(unsafe.Add(a, uint32(cV+d+u))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(v)))
	bt = 8
	cY = *(*int32)(unsafe.Add(a, uint32(w+bt)))
	*(*int32)(unsafe.Add(a, uint32(cX+d+bt))) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	bu = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(w+bu)))
	*(*int32)(unsafe.Add(a, uint32(cZ+d+bu))) = c0
	Q = bs + u
	if b&2147483644 != Q {
		d = d + 16
		bs = Q
		goto Z
	}
	if bq == 0 {
		goto u
	}
	bv = Q
Y:
	x = bv << 2
	bw = bq
aa:
	bx = 4
	c1 = *(*int32)(unsafe.Add(a, uint32(c+bx)))
	c2 = *(*int32)(unsafe.Add(a, uint32(e+x)))
	*(*int32)(unsafe.Add(a, uint32(c1+x))) = c2
	by = bw + -1
	if by != 0 {
		x = x + bx
		bw = by
		goto aa
	}
u:
	Fn2582(m, e)
	a = m.M
	bz = l0 + 88
	c3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = c3 + -1
	if c != 0 {
		goto ab
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	R = Fn3888(m, 1, c4)
	a = m.M
	if R != 0 {
		goto ac
	}
	y = 0
j:
	V = y
	goto e
r:
	e = A
	N = b4
	b = 0
	goto h
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aH = 0
	goto N
s:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aL
	s = 0
	goto g
c:
	aV = l0 + 88
	cp = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cp + -1
	goto s
t:
	if l+-1 == I {
		goto ad
	}
	n = k
	a3 = I
ae:
	*(*int32)(unsafe.Add(a, uint32(n+H))) = aY
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0+a5)))
	if a6 != cw {
		J = a6
		goto af
	}
	cx = Fn64(m, l0)
	a = m.M
	if cx < 0 {
		goto ag
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	J = cy
af:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cz+J<<2)))
	cA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cA != a5 {
		a8 = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = J + 1
	a8 = a7
ah:
	a9 = a8
ai:
	if a9 == 0 {
		e = n
		N = a4
		b = l
		goto h
	}
	ba = 1
	bb = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc + ba
	if bc == 4000 {
		goto aj
	}
	cB = Fn5331(m)
	a = m.M
	cC = Fn4006(m, cB, 1)
	a = m.M
	if cC == 0 {
		goto ak
	}
aj:
	Fn95(m, l0)
	a = m.M
ak:
	cD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cD != 0 {
		t = 0
		goto k
	}
	bd = l0 + 8
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn241(m, l0)
	a = m.M
	if bf != 0 {
		t = bf
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bg = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(bg)))
	cE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cE != 0 {
		L = 0
		bp = K
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = K + 1
	if K == 4000 {
		goto am
	}
	cF = Fn5331(m)
	a = m.M
	cG = Fn4006(m, cF, 1)
	a = m.M
	if cG == 0 {
		goto an
	}
am:
	Fn95(m, l0)
	a = m.M
an:
	cH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cH != 0 {
		goto d
	}
	bh = l0 + 8
	cI = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = Fn209(m, l0)
	a = m.M
	if bi != 0 {
		bl = bi
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cJ != 0 {
		goto d
	}
	bj = Fn165(m, l0)
	a = m.M
	if bj == 0 {
		goto d
	}
	bk = 0
	cK = Fn68(m, bk, 5, l0, 53)
	a = m.M
	if cK == bk {
		goto d
	}
	bl = bj
ao:
	bm = l0 + 88
	cL = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cL + -1
	bn = 0
	cM = Fn68(m, bn, 5, l0, 22)
	a = m.M
	if cM == bn {
		goto v
	}
	t = bl
k:
	cO = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	L = t
	bp = cO
al:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bp + -1
	if L == 0 {
		e = n
		N = a4
		b = l
		goto h
	}
	k = n
	aY = L
	F = F + 2
	G = G + 8
	l = l + ba
	H = H + 4
	I = a3
	goto U
ad:
	a2 = Fn2581(m, k, G)
	a = m.M
	if a2 != 0 {
		n = a2
		a3 = F
		goto ae
	}
	Fn2582(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = Fn1228(m, cu)
	a = m.M
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a9 = 0
	goto ai
v:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = be
	t = 0
	goto k
d:
	bo = l0 + 88
	cN = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cN + -1
	goto v
X:
	Fn2582(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	dj = Fn1228(m, di)
	a = m.M
	goto a
W:
	if b != 0 {
		goto ap
	}
	O = 0
aq:
	if !(uint32(O) < 4294967284) {
		cR = Fn4493(m)
		a = m.M
		c = 0
		goto i
	}
	P = O + 12
	f = Fn5197(m, cP, P)
	a = m.M
	if f != 0 {
		goto ar
	}
	cS = Fn4493(m)
	a = m.M
	c = 0
	goto i
ap:
	O = b<<2 + -4
	goto aq
ar:
	if P == 0 {
		goto as
	}
	base.MemoryFill(m, f, int32(0), P)
as:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto i
ab:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3888(m, c6+1, c7)
	a = m.M
	if g != 0 {
		goto at
	}
	y = 0
	goto j
ac:
	c5 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = q
	y = R
	goto j
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = q
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S < 2 {
		goto w
	}
	if S == 2 {
		bE = 1
		goto au
	}
	bA = S + -1
	h = 4
	T = 0
av:
	U = 4
	bB = g + U
	c9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = c + U
	da = *(*int32)(unsafe.Add(a, uint32(bC)))
	db = *(*int32)(unsafe.Add(a, uint32(da+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(c9+h))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(bB)))
	dd = *(*int32)(unsafe.Add(a, uint32(bC)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+h)))
	*(*int32)(unsafe.Add(a, uint32(dc+h+U))) = de
	bD = T + 2
	if bA&-2 != bD {
		h = h + 8
		T = bD
		goto av
	}
	if bA&1 == 0 {
		goto w
	}
	bE = T + 3
au:
	bF = 4
	df = *(*int32)(unsafe.Add(a, uint32(g+bF)))
	bG = bE << 2
	dg = *(*int32)(unsafe.Add(a, uint32(c+bF)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+bG+-4)))
	*(*int32)(unsafe.Add(a, uint32(df+bG))) = dh
w:
	y = g
	goto j
}
func Fn277(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, P, i, o, Q, R, aT, S, T, U, V, aU, W, aV, X, aW int32
	var v, Y, Z, j, p, aa, ab, aX, ac, ad, ae, af, aY, aZ, a0, w int32
	var a1, a2, a3, ag, ah, a4, a5, a6, x, a7, ai, a8, aj, ak, al, y int32
	var am, k, an, z, A, l, B, C, a9, ao, ba, ap, bb, aq, ar, bc int32
	var bd, n, as, at, au, av, be, bf, bg, D, bh, aw, bi, ax, ay, az int32
	var e, E, b, bj, bk, F, bl, G, f, bm, c, aA, aB, d, aC, q int32
	var r, bn, s, bo, bp, bq, br, aD, bs, bt, aE, bu, H, aF, t, aG int32
	var aH, bv, bw, aI, aJ, bx, by, I, bz, bA, bB, g, bC, J, aK, h int32
	var K, L, aL, bD, aM, bE, bF, bG, bH, bI, aN, aO, aP, bJ, aQ, bK int32
	var bL, u, bM, bN, aR, bO, N, aS, bP int32
	_, _, _, _, _, _ = a2, bd, bk, bl, bm, bN
	O = l0 + 88
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
	if P == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto o
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV != 0 {
		N = W
		goto b
	}
	X = l0 + 8
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	v = Fn279(m, l0)
	a = m.M
	if v == 0 {
		goto h
	}
	Y = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	if Z == 4000 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto p
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aU, 16891482)
	a = m.M
	goto g
o:
	o = m.G0
	Q = *(*int32)(unsafe.Add(a, uint32(i+788)))
	R = 8192
	if uint32(Q+R) < uint32(o) {
		V = 0
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aT != 0 {
		T = 1
		U = Q
		goto r
	}
	Fn4007(m, i)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i+788)))
	T = base.B2i32(uint32(o) <= uint32(S+R))
	U = S
r:
	V = T & base.B2i32(uint32(U+-16384) <= uint32(o))
q:
	m.G0 = o
	if V == 0 {
		goto g
	}
	goto f
b:
	aS = l0 + 88
	bP = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bP + -1
	return N
h:
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	N = W
	goto b
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = Fn2579(m, 4)
	a = m.M
	if w != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = Fn1228(m, a1)
	a = m.M
a:
	aR = l0 + 88
	bO = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bO + -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aY, 16891482)
	a = m.M
	goto j
p:
	p = m.G0
	aa = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ab = 8192
	if uint32(aa+ab) < uint32(p) {
		af = 0
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aX != 0 {
		ad = 1
		ae = aa
		goto u
	}
	Fn4007(m, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ad = base.B2i32(uint32(p) <= uint32(ac+ab))
	ae = ac
u:
	af = ad & base.B2i32(uint32(ae+-16384) <= uint32(p))
t:
	m.G0 = p
	if af == 0 {
		goto j
	}
	goto i
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 != 0 {
		goto a
	}
	ag = 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	if ah != a4 {
		x = ah
		goto v
	}
	a5 = Fn64(m, l0)
	a = m.M
	if a5 < 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = a6
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(a7+x<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a8 != ag {
		aj = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	aj = ai
x:
	ak = aj
y:
	if ak == 0 {
		goto k
	}
	al = Fn279(m, l0)
	a = m.M
	if al == 0 {
		goto k
	}
	y = 0
	am = 1
	k = w
	an = al
	z = y
	A = y
	l = am
	B = y
	C = am
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		goto l
	}
	ao = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if ap == ao {
		aq = ao
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bb
A:
	if aq == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, k)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	bj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto B
	}
	bk = Fn4493(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto C
	}
	if b < 1 {
		goto m
	}
	aA = b & 3
	if uint32(b) < 4 {
		aF = 0
		goto D
	}
	aB = 0
	d = aB
	aC = aB
E:
	q = 4
	r = c + q
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	s = e + d
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bn+d))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(bp+d+q))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	aD = 8
	bs = *(*int32)(unsafe.Add(a, uint32(s+aD)))
	*(*int32)(unsafe.Add(a, uint32(br+d+aD))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = 12
	bu = *(*int32)(unsafe.Add(a, uint32(s+aE)))
	*(*int32)(unsafe.Add(a, uint32(bt+d+aE))) = bu
	H = aC + q
	if b&2147483644 != H {
		d = d + 16
		aC = H
		goto E
	}
	if aA == 0 {
		goto m
	}
	aF = H
D:
	t = aF << 2
	aG = aA
F:
	aH = 4
	bv = *(*int32)(unsafe.Add(a, uint32(c+aH)))
	bw = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(bv+t))) = bw
	aI = aG + -1
	if aI != 0 {
		t = t + aH
		aG = aI
		goto F
	}
m:
	Fn2582(m, e)
	a = m.M
	aJ = l0 + 88
	bx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bx + -1
	if c != 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = Fn3888(m, 1, by)
	a = m.M
	if I != 0 {
		goto H
	}
	u = 0
e:
	N = u
	goto b
k:
	e = w
	E = a0
	b = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = 0
	goto y
l:
	if l+-1 == C {
		goto I
	}
	n = k
	as = C
J:
	*(*int32)(unsafe.Add(a, uint32(n+B))) = an
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	au = 12
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	if av != be {
		D = av
		goto K
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto L
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = bg
K:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(bh+D<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bi != au {
		ax = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	ax = aw
M:
	ay = ax
N:
	if ay == 0 {
		e = n
		E = at
		b = l
		goto c
	}
	az = Fn279(m, l0)
	a = m.M
	if az == 0 {
		e = n
		E = at
		b = l
		goto c
	}
	k = n
	an = az
	z = z + 2
	A = A + 8
	l = l + 1
	B = B + 4
	C = as
	goto z
I:
	ar = Fn2581(m, k, A)
	a = m.M
	if ar != 0 {
		n = ar
		as = z
		goto J
	}
	Fn2582(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = Fn1228(m, bc)
	a = m.M
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = 0
	goto N
C:
	Fn2582(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = Fn1228(m, bM)
	a = m.M
	goto a
B:
	if b != 0 {
		goto O
	}
	F = 0
P:
	if !(uint32(F) < 4294967284) {
		bl = Fn4493(m)
		a = m.M
		c = 0
		goto d
	}
	G = F + 12
	f = Fn5197(m, bj, G)
	a = m.M
	if f != 0 {
		goto Q
	}
	bm = Fn4493(m)
	a = m.M
	c = 0
	goto d
O:
	F = b<<2 + -4
	goto P
Q:
	if G == 0 {
		goto R
	}
	base.MemoryFill(m, f, int32(0), G)
R:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
G:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3888(m, bA+1, bB)
	a = m.M
	if g != 0 {
		goto S
	}
	u = 0
	goto e
H:
	bz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = v
	u = I
	goto e
S:
	bC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = v
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J < 2 {
		goto n
	}
	if J == 2 {
		aO = 1
		goto T
	}
	aK = J + -1
	h = 4
	K = 0
U:
	L = 4
	aL = g + L
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = c + L
	bE = *(*int32)(unsafe.Add(a, uint32(aM)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bD+h))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(aL)))
	bH = *(*int32)(unsafe.Add(a, uint32(aM)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+h)))
	*(*int32)(unsafe.Add(a, uint32(bG+h+L))) = bI
	aN = K + 2
	if aK&-2 != aN {
		h = h + 8
		K = aN
		goto U
	}
	if aK&1 == 0 {
		goto n
	}
	aO = K + 3
T:
	aP = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(g+aP)))
	aQ = aO << 2
	bK = *(*int32)(unsafe.Add(a, uint32(c+aP)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+aQ+-4)))
	*(*int32)(unsafe.Add(a, uint32(bJ+aQ))) = bL
n:
	u = g
	goto e
}
func Fn278(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, P, i, o, Q, R, aT, S, T, U, V, aU, W, aV, X, aW int32
	var v, Y, Z, j, p, aa, ab, aX, ac, ad, ae, af, aY, aZ, a0, w int32
	var a1, a2, a3, ag, ah, a4, a5, a6, x, a7, ai, a8, aj, ak, al, y int32
	var am, k, an, z, A, l, B, C, a9, ao, ba, ap, bb, aq, ar, bc int32
	var bd, n, as, at, au, av, be, bf, bg, D, bh, aw, bi, ax, ay, az int32
	var e, E, b, bj, bk, F, bl, G, f, bm, c, aA, aB, d, aC, q int32
	var r, bn, s, bo, bp, bq, br, aD, bs, bt, aE, bu, H, aF, t, aG int32
	var aH, bv, bw, aI, aJ, bx, by, I, bz, bA, bB, g, bC, J, aK, h int32
	var K, L, aL, bD, aM, bE, bF, bG, bH, bI, aN, aO, aP, bJ, aQ, bK int32
	var bL, u, bM, bN, aR, bO, N, aS, bP int32
	_, _, _, _, _, _ = a2, bd, bk, bl, bm, bN
	O = l0 + 88
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
	if P == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto o
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aV != 0 {
		N = W
		goto b
	}
	X = l0 + 8
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	v = Fn280(m, l0)
	a = m.M
	if v == 0 {
		goto h
	}
	Y = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z + 1
	if Z == 4000 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto p
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aU, 16891482)
	a = m.M
	goto g
o:
	o = m.G0
	Q = *(*int32)(unsafe.Add(a, uint32(i+788)))
	R = 8192
	if uint32(Q+R) < uint32(o) {
		V = 0
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if aT != 0 {
		T = 1
		U = Q
		goto r
	}
	Fn4007(m, i)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i+788)))
	T = base.B2i32(uint32(o) <= uint32(S+R))
	U = S
r:
	V = T & base.B2i32(uint32(U+-16384) <= uint32(o))
q:
	m.G0 = o
	if V == 0 {
		goto g
	}
	goto f
b:
	aS = l0 + 88
	bP = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bP + -1
	return N
h:
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	N = W
	goto b
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = Fn2579(m, 4)
	a = m.M
	if w != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = Fn1228(m, a1)
	a = m.M
a:
	aR = l0 + 88
	bO = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bO + -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, aY, 16891482)
	a = m.M
	goto j
p:
	p = m.G0
	aa = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ab = 8192
	if uint32(aa+ab) < uint32(p) {
		af = 0
		goto t
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if aX != 0 {
		ad = 1
		ae = aa
		goto u
	}
	Fn4007(m, j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ad = base.B2i32(uint32(p) <= uint32(ac+ab))
	ae = ac
u:
	af = ad & base.B2i32(uint32(ae+-16384) <= uint32(p))
t:
	m.G0 = p
	if af == 0 {
		goto j
	}
	goto i
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 != 0 {
		goto a
	}
	ag = 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	if ah != a4 {
		x = ah
		goto v
	}
	a5 = Fn64(m, l0)
	a = m.M
	if a5 < 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = a6
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(a7+x<<2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a8 != ag {
		aj = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	aj = ai
x:
	ak = aj
y:
	if ak == 0 {
		goto k
	}
	al = Fn280(m, l0)
	a = m.M
	if al == 0 {
		goto k
	}
	y = 0
	am = 1
	k = w
	an = al
	z = y
	A = y
	l = am
	B = y
	C = am
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a9 == 0 {
		goto l
	}
	ao = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if ap == ao {
		aq = ao
		goto A
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bb
A:
	if aq == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, k)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	bj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto B
	}
	bk = Fn4493(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto C
	}
	if b < 1 {
		goto m
	}
	aA = b & 3
	if uint32(b) < 4 {
		aF = 0
		goto D
	}
	aB = 0
	d = aB
	aC = aB
E:
	q = 4
	r = c + q
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	s = e + d
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bn+d))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	bq = *(*int32)(unsafe.Add(a, uint32(s+q)))
	*(*int32)(unsafe.Add(a, uint32(bp+d+q))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	aD = 8
	bs = *(*int32)(unsafe.Add(a, uint32(s+aD)))
	*(*int32)(unsafe.Add(a, uint32(br+d+aD))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = 12
	bu = *(*int32)(unsafe.Add(a, uint32(s+aE)))
	*(*int32)(unsafe.Add(a, uint32(bt+d+aE))) = bu
	H = aC + q
	if b&2147483644 != H {
		d = d + 16
		aC = H
		goto E
	}
	if aA == 0 {
		goto m
	}
	aF = H
D:
	t = aF << 2
	aG = aA
F:
	aH = 4
	bv = *(*int32)(unsafe.Add(a, uint32(c+aH)))
	bw = *(*int32)(unsafe.Add(a, uint32(e+t)))
	*(*int32)(unsafe.Add(a, uint32(bv+t))) = bw
	aI = aG + -1
	if aI != 0 {
		t = t + aH
		aG = aI
		goto F
	}
m:
	Fn2582(m, e)
	a = m.M
	aJ = l0 + 88
	bx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bx + -1
	if c != 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = Fn3888(m, 1, by)
	a = m.M
	if I != 0 {
		goto H
	}
	u = 0
e:
	N = u
	goto b
k:
	e = w
	E = a0
	b = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ak = 0
	goto y
l:
	if l+-1 == C {
		goto I
	}
	n = k
	as = C
J:
	*(*int32)(unsafe.Add(a, uint32(n+B))) = an
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	au = 12
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	be = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	if av != be {
		D = av
		goto K
	}
	bf = Fn64(m, l0)
	a = m.M
	if bf < 0 {
		goto L
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = bg
K:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(bh+D<<2)))
	bi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bi != au {
		ax = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	ax = aw
M:
	ay = ax
N:
	if ay == 0 {
		e = n
		E = at
		b = l
		goto c
	}
	az = Fn280(m, l0)
	a = m.M
	if az == 0 {
		e = n
		E = at
		b = l
		goto c
	}
	k = n
	an = az
	z = z + 2
	A = A + 8
	l = l + 1
	B = B + 4
	C = as
	goto z
I:
	ar = Fn2581(m, k, A)
	a = m.M
	if ar != 0 {
		n = ar
		as = z
		goto J
	}
	Fn2582(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = Fn1228(m, bc)
	a = m.M
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = 0
	goto N
C:
	Fn2582(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = Fn1228(m, bM)
	a = m.M
	goto a
B:
	if b != 0 {
		goto O
	}
	F = 0
P:
	if !(uint32(F) < 4294967284) {
		bl = Fn4493(m)
		a = m.M
		c = 0
		goto d
	}
	G = F + 12
	f = Fn5197(m, bj, G)
	a = m.M
	if f != 0 {
		goto Q
	}
	bm = Fn4493(m)
	a = m.M
	c = 0
	goto d
O:
	F = b<<2 + -4
	goto P
Q:
	if G == 0 {
		goto R
	}
	base.MemoryFill(m, f, int32(0), G)
R:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
G:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3888(m, bA+1, bB)
	a = m.M
	if g != 0 {
		goto S
	}
	u = 0
	goto e
H:
	bz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = v
	u = I
	goto e
S:
	bC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = v
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J < 2 {
		goto n
	}
	if J == 2 {
		aO = 1
		goto T
	}
	aK = J + -1
	h = 4
	K = 0
U:
	L = 4
	aL = g + L
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = c + L
	bE = *(*int32)(unsafe.Add(a, uint32(aM)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bD+h))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(aL)))
	bH = *(*int32)(unsafe.Add(a, uint32(aM)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+h)))
	*(*int32)(unsafe.Add(a, uint32(bG+h+L))) = bI
	aN = K + 2
	if aK&-2 != aN {
		h = h + 8
		K = aN
		goto U
	}
	if aK&1 == 0 {
		goto n
	}
	aO = K + 3
T:
	aP = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(g+aP)))
	aQ = aO << 2
	bK = *(*int32)(unsafe.Add(a, uint32(c+aP)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+aQ+-4)))
	*(*int32)(unsafe.Add(a, uint32(bJ+aQ))) = bL
n:
	u = g
	goto e
}
func Fn289(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, U, l, r, V, W, bo, X, Y, Z, aa, bp, ab, bq, ac, br int32
	var ad, ae, bs, bt, af, bu, ag, ah, bv, ai, aj, y, bw, bx, by, ak int32
	var d, al, bz, am, an, n, s, ao, ap, bA, aq, ar, as, at, bB, bC int32
	var bD, z, bE, bF, bG, au, av, bH, bI, bJ, A, bK, aw, bL, ax, ay int32
	var az, aA, bM, bN, aB, bO, aC, aD, bP, aE, aF, B, bQ, bR, bS, aG int32
	var e, aH, bT, C, aI, o, aJ, D, E, p, F, G, bU, aK, bV, aL int32
	var bW, aM, aN, bX, bY, q, aO, aP, aQ, aR, bZ, b0, b1, H, b2, aS int32
	var b3, aT, aU, aV, aW, aX, b4, b5, aY, b6, aZ, a0, b7, a1, a2, I int32
	var b8, b9, ca, a3, f, a4, cb, h, J, b, cc, cd, K, ce, L, i int32
	var cf, c, a5, a6, g, a7, t, u, cg, v, ch, ci, cj, ck, a8, cl int32
	var cm, a9, cn, N, ba, w, bb, bc, co, cp, bd, be, cq, cr, O, cs int32
	var ct, cu, j, cv, P, bf, k, Q, R, bg, cw, bh, cx, cy, cz, cA int32
	var cB, bi, bj, bk, cC, bl, cD, cE, x, cF, cG, bm, cH, S, bn, cI int32
	_, _, _, _, _, _ = bF, bY, cd, ce, cf, cG
	T = l0 + 88
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	if U == 4000 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto u
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ab = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bq != 0 {
		S = ab
		goto e
	}
	ac = l0 + 8
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = l0 + 88
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae + 1
	if ae == 4000 {
		goto v
	}
	bs = Fn5331(m)
	a = m.M
	bt = Fn4006(m, bs, 1)
	a = m.M
	if bt == 0 {
		goto w
	}
v:
	Fn95(m, l0)
	a = m.M
w:
	af = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu != 0 {
		d = af
		goto a
	}
	ag = l0 + 8
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	bv = Fn70(m, l0, 35)
	a = m.M
	if bv == 0 {
		goto k
	}
	ai = Fn210(m, l0)
	a = m.M
	if ai == 0 {
		goto k
	}
	aj = 0
	y = Fn111(m, l0, aj, ai)
	a = m.M
	if y == aj {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw == 0 {
		d = y
		goto a
	}
x:
	bx = Fn4469(m)
	a = m.M
	if bx == 0 {
		d = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
y:
	d = 0
a:
	al = l0 + 88
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bz + -1
	if d == 0 {
		goto l
	}
	am = l0 + 88
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = an + 1
	if an == 4000 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto z
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bp, 16891482)
	a = m.M
	goto j
u:
	r = m.G0
	V = *(*int32)(unsafe.Add(a, uint32(l+788)))
	W = 8192
	if uint32(V+W) < uint32(r) {
		aa = 0
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if bo != 0 {
		Y = 1
		Z = V
		goto B
	}
	Fn4007(m, l)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l+788)))
	Y = base.B2i32(uint32(r) <= uint32(X+W))
	Z = X
B:
	aa = Y & base.B2i32(uint32(Z+-16384) <= uint32(r))
A:
	m.G0 = r
	if aa == 0 {
		goto j
	}
	goto i
e:
	bn = l0 + 88
	cI = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = cI + -1
	return S
l:
	*(*int32)(unsafe.Add(a, uint32(ac))) = br
	S = ab
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	by = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if by != 0 {
		d = af
		goto a
	}
	ak = Fn288(m, l0)
	a = m.M
	if ak != 0 {
		d = ak
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ah
	goto y
n:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bC != 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = Fn2579(m, 4)
	a = m.M
	if z != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = Fn1228(m, bE)
	a = m.M
b:
	bm = l0 + 88
	cH = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cH + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bB, 16891482)
	a = m.M
	goto n
z:
	s = m.G0
	ao = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ap = 8192
	if uint32(ao+ap) < uint32(s) {
		at = 0
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bA != 0 {
		ar = 1
		as = ao
		goto E
	}
	Fn4007(m, n)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n+788)))
	ar = base.B2i32(uint32(s) <= uint32(aq+ap))
	as = aq
E:
	at = ar & base.B2i32(uint32(as+-16384) <= uint32(s))
D:
	m.G0 = s
	if at == 0 {
		goto n
	}
	goto m
C:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bG != 0 {
		goto b
	}
	au = 12
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(l0+au)))
	if av != bH {
		A = av
		goto F
	}
	bI = Fn64(m, l0)
	a = m.M
	if bI < 0 {
		goto G
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = bJ
F:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(bK+A<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bL != au {
		ax = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	ax = aw
H:
	ay = ax
I:
	if ay == 0 {
		goto o
	}
	az = l0 + 88
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aA + 1
	if aA == 4000 {
		goto J
	}
	bM = Fn5331(m)
	a = m.M
	bN = Fn4006(m, bM, 1)
	a = m.M
	if bN == 0 {
		goto K
	}
J:
	Fn95(m, l0)
	a = m.M
K:
	aB = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bO != 0 {
		e = aB
		goto c
	}
	aC = l0 + 8
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	bP = Fn70(m, l0, 35)
	a = m.M
	if bP == 0 {
		goto p
	}
	aE = Fn210(m, l0)
	a = m.M
	if aE == 0 {
		goto p
	}
	aF = 0
	B = Fn111(m, l0, aF, aE)
	a = m.M
	if B == aF {
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bQ == 0 {
		e = B
		goto c
	}
L:
	bR = Fn4469(m)
	a = m.M
	if bR == 0 {
		e = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
M:
	e = 0
c:
	aH = l0 + 88
	bT = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bT + -1
	if e == 0 {
		goto o
	}
	C = 0
	aI = 1
	o = z
	aJ = e
	D = C
	E = C
	p = aI
	F = C
	G = aI
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bU == 0 {
		goto q
	}
	aK = 0
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, uint32(bV+88)))
	if aL == aK {
		aM = aK
		goto O
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = bW
O:
	if aM == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, o)
	a = m.M
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = J
	cc = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto P
	}
	cd = Fn4493(m)
	a = m.M
	c = 0
g:
	if c == 0 {
		goto Q
	}
	if b < 1 {
		goto r
	}
	a5 = b & 3
	if uint32(b) < 4 {
		ba = 0
		goto R
	}
	a6 = 0
	g = a6
	a7 = a6
S:
	t = 4
	u = c + t
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	v = h + g
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(cg+g))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	cj = *(*int32)(unsafe.Add(a, uint32(v+t)))
	*(*int32)(unsafe.Add(a, uint32(ci+g+t))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(u)))
	a8 = 8
	cl = *(*int32)(unsafe.Add(a, uint32(v+a8)))
	*(*int32)(unsafe.Add(a, uint32(ck+g+a8))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	a9 = 12
	cn = *(*int32)(unsafe.Add(a, uint32(v+a9)))
	*(*int32)(unsafe.Add(a, uint32(cm+g+a9))) = cn
	N = a7 + t
	if b&2147483644 != N {
		g = g + 16
		a7 = N
		goto S
	}
	if a5 == 0 {
		goto r
	}
	ba = N
R:
	w = ba << 2
	bb = a5
T:
	bc = 4
	co = *(*int32)(unsafe.Add(a, uint32(c+bc)))
	cp = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(co+w))) = cp
	bd = bb + -1
	if bd != 0 {
		w = w + bc
		bb = bd
		goto T
	}
r:
	Fn2582(m, h)
	a = m.M
	be = l0 + 88
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cq + -1
	if c != 0 {
		goto U
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	O = Fn3888(m, 1, cr)
	a = m.M
	if O != 0 {
		goto V
	}
	x = 0
h:
	S = x
	goto e
o:
	h = z
	J = bD
	b = 0
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ay = 0
	goto I
p:
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	bS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bS != 0 {
		e = aB
		goto c
	}
	aG = Fn288(m, l0)
	a = m.M
	if aG != 0 {
		e = aG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aD
	goto M
q:
	if p+-1 == G {
		goto W
	}
	q = o
	aO = G
X:
	*(*int32)(unsafe.Add(a, uint32(q+F))) = aJ
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aQ = 12
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+aQ)))
	if aR != bZ {
		H = aR
		goto Y
	}
	b0 = Fn64(m, l0)
	a = m.M
	if b0 < 0 {
		goto Z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = b1
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(b2+H<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if b3 != aQ {
		aT = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	aT = aS
aa:
	aU = aT
ab:
	if aU == 0 {
		h = q
		J = aP
		b = p
		goto f
	}
	aV = 1
	aW = l0 + 88
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX + aV
	if aX == 4000 {
		goto ac
	}
	b4 = Fn5331(m)
	a = m.M
	b5 = Fn4006(m, b4, 1)
	a = m.M
	if b5 == 0 {
		goto ad
	}
ac:
	Fn95(m, l0)
	a = m.M
ad:
	aY = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b6 != 0 {
		f = aY
		goto d
	}
	aZ = l0 + 8
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	b7 = Fn70(m, l0, 35)
	a = m.M
	if b7 == 0 {
		goto s
	}
	a1 = Fn210(m, l0)
	a = m.M
	if a1 == 0 {
		goto s
	}
	a2 = 0
	I = Fn111(m, l0, a2, a1)
	a = m.M
	if I == a2 {
		goto ae
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b8 == 0 {
		f = I
		goto d
	}
ae:
	b9 = Fn4469(m)
	a = m.M
	if b9 == 0 {
		f = I
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
af:
	f = 0
d:
	a4 = l0 + 88
	cb = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cb + -1
	if f == 0 {
		h = q
		J = aP
		b = p
		goto f
	}
	o = q
	aJ = f
	D = D + 2
	E = E + 8
	p = p + aV
	F = F + 4
	G = aO
	goto N
W:
	aN = Fn2581(m, o, E)
	a = m.M
	if aN != 0 {
		q = aN
		aO = D
		goto X
	}
	Fn2582(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = Fn1228(m, bX)
	a = m.M
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aU = 0
	goto ab
s:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	ca = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ca != 0 {
		f = aY
		goto d
	}
	a3 = Fn288(m, l0)
	a = m.M
	if a3 != 0 {
		f = a3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a0
	goto af
Q:
	Fn2582(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cF = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = Fn1228(m, cF)
	a = m.M
	goto b
P:
	if b != 0 {
		goto ag
	}
	K = 0
ah:
	if !(uint32(K) < 4294967284) {
		ce = Fn4493(m)
		a = m.M
		c = 0
		goto g
	}
	L = K + 12
	i = Fn5197(m, cc, L)
	a = m.M
	if i != 0 {
		goto ai
	}
	cf = Fn4493(m)
	a = m.M
	c = 0
	goto g
ag:
	K = b<<2 + -4
	goto ah
ai:
	if L == 0 {
		goto aj
	}
	base.MemoryFill(m, i, int32(0), L)
aj:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	c = i
	goto g
U:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = Fn3888(m, ct+1, cu)
	a = m.M
	if j != 0 {
		goto ak
	}
	x = 0
	goto h
V:
	cs = *(*int32)(unsafe.Add(a, uint32(O+4)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = d
	x = O
	goto h
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = d
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if P < 2 {
		goto t
	}
	if P == 2 {
		bj = 1
		goto al
	}
	bf = P + -1
	k = 4
	Q = 0
am:
	R = 4
	bg = j + R
	cw = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = c + R
	cx = *(*int32)(unsafe.Add(a, uint32(bh)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+k+-4)))
	*(*int32)(unsafe.Add(a, uint32(cw+k))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(bg)))
	cA = *(*int32)(unsafe.Add(a, uint32(bh)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+k)))
	*(*int32)(unsafe.Add(a, uint32(cz+k+R))) = cB
	bi = Q + 2
	if bf&-2 != bi {
		k = k + 8
		Q = bi
		goto am
	}
	if bf&1 == 0 {
		goto t
	}
	bj = Q + 3
al:
	bk = 4
	cC = *(*int32)(unsafe.Add(a, uint32(j+bk)))
	bl = bj << 2
	cD = *(*int32)(unsafe.Add(a, uint32(c+bk)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+bl+-4)))
	*(*int32)(unsafe.Add(a, uint32(cC+bl))) = cE
t:
	x = j
	goto h
}
func Fn337(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, ad, l, v, ae, af, bq, ag, ah, ai, aj, br, ak, bs, al, bt int32
	var am, an, bu, bv, n, bw, E, bx, by, bz, bA, ao, bB, bC, ap, F int32
	var bD, G, aq, bE, bF, bG, H, bH, bI, c, ar, bJ, as, at, o, w int32
	var au, av, bK, aw, ax, ay, az, bL, bM, aA, x, bN, bO, bP, aB, aC int32
	var aD, bQ, bR, bS, I, bT, aE, bU, aF, aG, aH, aI, bV, bW, p, bX int32
	var J, bY, bZ, b0, b1, aJ, b2, b3, aK, K, b4, L, aL, b5, b6, b7 int32
	var N, b8, b9, e, aM, ca, aN, q, r, aO, O, s, cb, aP, cc, aQ int32
	var cd, aR, aS, t, aT, aU, aV, aW, ce, cf, cg, P, ch, aX, ci, aY int32
	var aZ, a0, a1, a2, cj, ck, u, cl, Q, cm, cn, co, cp, a3, cq, cr int32
	var a4, R, cs, S, a5, ct, cu, cv, T, cw, cx, f, a6, cy, g, y int32
	var b, cz, cA, U, cB, V, i, cC, d, a7, a8, h, a9, z, A, cD int32
	var B, cE, cF, cG, cH, ba, cI, cJ, bb, cK, W, bc, C, bd, be, cL int32
	var cM, bf, bg, cN, cO, X, cP, cQ, cR, j, cS, Y, bh, k, Z, aa int32
	var bi, cT, bj, cU, cV, cW, cX, cY, bk, bl, bm, cZ, bn, c0, c1, D int32
	var c2, c3, c4, c5, bo, c6, ab, bp, c7 int32
	_, _, _, _, _, _ = bO, cA, cB, cC, c3, c5
	ac = l0 + 88
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + 1
	if ad == 4000 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto t
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ak = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bs != 0 {
		ab = ak
		goto f
	}
	al = l0 + 8
	bt = *(*int32)(unsafe.Add(a, uint32(al)))
	am = l0 + 88
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = an + 1
	if an == 4000 {
		goto u
	}
	bu = Fn5331(m)
	a = m.M
	bv = Fn4006(m, bu, 1)
	a = m.M
	if bv == 0 {
		goto v
	}
u:
	Fn95(m, l0)
	a = m.M
v:
	n = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bw != 0 {
		c = n
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if E != bx {
		goto k
	}
	by = Fn64(m, l0)
	a = m.M
	if -1 < by {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = n
a:
	ar = l0 + 88
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bJ + -1
	if c == 0 {
		goto l
	}
	as = l0 + 88
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at + 1
	if at == 4000 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto x
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, br, 16891482)
	a = m.M
	goto j
t:
	v = m.G0
	ae = *(*int32)(unsafe.Add(a, uint32(l+788)))
	af = 8192
	if uint32(ae+af) < uint32(v) {
		aj = 0
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if bq != 0 {
		ah = 1
		ai = ae
		goto z
	}
	Fn4007(m, l)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l+788)))
	ah = base.B2i32(uint32(v) <= uint32(ag+af))
	ai = ag
z:
	aj = ah & base.B2i32(uint32(ai+-16384) <= uint32(v))
y:
	m.G0 = v
	if aj == 0 {
		goto j
	}
	goto i
f:
	bp = l0 + 88
	c7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = c7 + -1
	return ab
l:
	*(*int32)(unsafe.Add(a, uint32(al))) = bt
	ab = ak
	goto f
k:
	bA = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(bA+E<<2)))
	bB = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	bC = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	ap = Fn74(m, l0)
	a = m.M
	if ap == 0 {
		goto A
	}
	F = Fn76(m, l0)
	a = m.M
	if F == 0 {
		c = n
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	G = 0
	aq = 20
	bE = *(*int32)(unsafe.Add(a, uint32(F+aq)))
	bF = *(*int32)(unsafe.Add(a, uint32(F+24)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+aq)))
	H = Fn3802(m, bD, G, G, bC, bB, bE, bF, bG)
	a = m.M
	if H == G {
		goto B
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bH == 0 {
		c = H
		goto a
	}
B:
	bI = Fn4469(m)
	a = m.M
	if bI == 0 {
		c = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
w:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bz != 0 {
		c = n
		goto a
	}
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	c = n
	goto a
n:
	bM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bM != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = Fn2579(m, 4)
	a = m.M
	if x != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = Fn1228(m, bN)
	a = m.M
d:
	bo = l0 + 88
	c6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = c6 + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bL, 16891482)
	a = m.M
	goto n
x:
	w = m.G0
	au = *(*int32)(unsafe.Add(a, uint32(o+788)))
	av = 8192
	if uint32(au+av) < uint32(w) {
		az = 0
		goto D
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if bK != 0 {
		ax = 1
		ay = au
		goto E
	}
	Fn4007(m, o)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ax = base.B2i32(uint32(w) <= uint32(aw+av))
	ay = aw
E:
	az = ax & base.B2i32(uint32(ay+-16384) <= uint32(w))
D:
	m.G0 = w
	if az == 0 {
		goto n
	}
	goto m
C:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP != 0 {
		goto d
	}
	aB = 0
	aC = 12
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+aC)))
	if aD != bQ {
		I = aD
		goto F
	}
	bR = Fn64(m, l0)
	a = m.M
	if bR < 0 {
		goto G
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = bS
F:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(bT+I<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bU != aC {
		aF = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I + 1
	aF = aE
H:
	aG = aF
I:
	if aG == 0 {
		g = x
		y = aA
		b = aB
		goto e
	}
	aH = l0 + 88
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI + 1
	if aI == 4000 {
		goto J
	}
	bV = Fn5331(m)
	a = m.M
	bW = Fn4006(m, bV, 1)
	a = m.M
	if bW == 0 {
		goto K
	}
J:
	Fn95(m, l0)
	a = m.M
K:
	p = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bX != 0 {
		e = p
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if J != bY {
		goto o
	}
	bZ = Fn64(m, l0)
	a = m.M
	if -1 < bZ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = p
b:
	aM = l0 + 88
	ca = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = ca + -1
	if e == 0 {
		g = x
		y = aA
		b = aB
		goto e
	}
	aN = 0
	q = x
	r = aN
	aO = e
	O = aN
	s = 1
M:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cb == 0 {
		goto p
	}
	aP = 0
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = *(*int32)(unsafe.Add(a, uint32(cc+88)))
	if aQ == aP {
		aR = aP
		goto N
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	aR = cd
N:
	if aR == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, q)
	a = m.M
	goto d
O:
	Fn2582(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = Fn1228(m, c4)
	a = m.M
	goto d
P:
	Fn2582(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	c3 = Fn1228(m, c2)
	a = m.M
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	cz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto Q
	}
	cA = Fn4493(m)
	a = m.M
	d = 0
g:
	if d == 0 {
		goto O
	}
	if b < 1 {
		goto q
	}
	a7 = b & 3
	if uint32(b) < 4 {
		bc = 0
		goto R
	}
	a8 = 0
	h = a8
	a9 = a8
S:
	z = 4
	A = d + z
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	B = g + h
	cE = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(cD+h))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(A)))
	cG = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(cF+h+z))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	ba = 8
	cI = *(*int32)(unsafe.Add(a, uint32(B+ba)))
	*(*int32)(unsafe.Add(a, uint32(cH+h+ba))) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(A)))
	bb = 12
	cK = *(*int32)(unsafe.Add(a, uint32(B+bb)))
	*(*int32)(unsafe.Add(a, uint32(cJ+h+bb))) = cK
	W = a9 + z
	if b&2147483644 != W {
		h = h + 16
		a9 = W
		goto S
	}
	if a7 == 0 {
		goto q
	}
	bc = W
R:
	C = bc << 2
	bd = a7
T:
	be = 4
	cL = *(*int32)(unsafe.Add(a, uint32(d+be)))
	cM = *(*int32)(unsafe.Add(a, uint32(g+C)))
	*(*int32)(unsafe.Add(a, uint32(cL+C))) = cM
	bf = bd + -1
	if bf != 0 {
		C = C + be
		bd = bf
		goto T
	}
q:
	Fn2582(m, g)
	a = m.M
	bg = l0 + 88
	cN = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cN + -1
	if d != 0 {
		goto U
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	X = Fn3888(m, 1, cO)
	a = m.M
	if X != 0 {
		goto V
	}
	D = 0
h:
	ab = D
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aG = 0
	goto I
o:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b1+J<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	aK = Fn74(m, l0)
	a = m.M
	if aK == 0 {
		goto W
	}
	K = Fn76(m, l0)
	a = m.M
	if K == 0 {
		e = p
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	L = 0
	aL = 20
	b5 = *(*int32)(unsafe.Add(a, uint32(K+aL)))
	b6 = *(*int32)(unsafe.Add(a, uint32(K+24)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	N = Fn3802(m, b4, L, L, b3, b2, b5, b6, b7)
	a = m.M
	if N == L {
		goto X
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b8 == 0 {
		e = N
		goto b
	}
X:
	b9 = Fn4469(m)
	a = m.M
	if b9 == 0 {
		e = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto b
L:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b0 != 0 {
		e = p
		goto b
	}
	goto o
W:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = J
	e = p
	goto b
Y:
	g = t
	y = aU
	b = r + 1
	goto e
Z:
	g = t
	y = aU
	b = r + 1
	goto e
p:
	if r != s {
		t = q
		aT = s
		goto aa
	}
	aS = Fn2581(m, q, s<<3)
	a = m.M
	if aS == 0 {
		goto P
	}
	t = aS
	aT = s << 1
aa:
	*(*int32)(unsafe.Add(a, uint32(t+O))) = aO
	aU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aV = 12
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0+aV)))
	if aW != ce {
		P = aW
		goto ab
	}
	cf = Fn64(m, l0)
	a = m.M
	if cf < 0 {
		goto ac
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = cg
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(ch+P<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(aX)))
	if ci != aV {
		aY = 0
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P + 1
	aY = aX
ad:
	aZ = aY
ae:
	if aZ == 0 {
		goto Z
	}
	a0 = 1
	a1 = l0 + 88
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2 + a0
	if a2 == 4000 {
		goto af
	}
	cj = Fn5331(m)
	a = m.M
	ck = Fn4006(m, cj, 1)
	a = m.M
	if ck == 0 {
		goto ag
	}
af:
	Fn95(m, l0)
	a = m.M
ag:
	u = 0
	cl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cl != 0 {
		f = u
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cm = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Q != cm {
		goto r
	}
	cn = Fn64(m, l0)
	a = m.M
	if -1 < cn {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = u
c:
	a6 = l0 + 88
	cy = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cy + -1
	if f == 0 {
		goto Y
	}
	q = t
	r = r + a0
	aO = f
	O = O + 4
	s = aT
	goto M
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = 0
	goto ae
r:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(cp+Q<<2)))
	cq = *(*int32)(unsafe.Add(a, uint32(a3+16)))
	cr = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	a4 = Fn74(m, l0)
	a = m.M
	if a4 == 0 {
		goto ai
	}
	R = Fn76(m, l0)
	a = m.M
	if R == 0 {
		f = u
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	S = 0
	a5 = 20
	ct = *(*int32)(unsafe.Add(a, uint32(R+a5)))
	cu = *(*int32)(unsafe.Add(a, uint32(R+24)))
	cv = *(*int32)(unsafe.Add(a, uint32(l0+a5)))
	T = Fn3802(m, cs, S, S, cr, cq, ct, cu, cv)
	a = m.M
	if T == S {
		goto aj
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cw == 0 {
		f = T
		goto c
	}
aj:
	cx = Fn4469(m)
	a = m.M
	if cx == 0 {
		f = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto c
ah:
	co = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if co != 0 {
		f = u
		goto c
	}
	goto r
ai:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
	f = u
	goto c
Q:
	if b != 0 {
		goto ak
	}
	U = 0
al:
	if !(uint32(U) < 4294967284) {
		cB = Fn4493(m)
		a = m.M
		d = 0
		goto g
	}
	V = U + 12
	i = Fn5197(m, cz, V)
	a = m.M
	if i != 0 {
		goto am
	}
	cC = Fn4493(m)
	a = m.M
	d = 0
	goto g
ak:
	U = b<<2 + -4
	goto al
am:
	if V == 0 {
		goto an
	}
	base.MemoryFill(m, i, int32(0), V)
an:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	d = i
	goto g
U:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	cR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = Fn3888(m, cQ+1, cR)
	a = m.M
	if j != 0 {
		goto ao
	}
	D = 0
	goto h
V:
	cP = *(*int32)(unsafe.Add(a, uint32(X+4)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = c
	D = X
	goto h
ao:
	cS = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = c
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y < 2 {
		goto s
	}
	if Y == 2 {
		bl = 1
		goto ap
	}
	bh = Y + -1
	k = 4
	Z = 0
aq:
	aa = 4
	bi = j + aa
	cT = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = d + aa
	cU = *(*int32)(unsafe.Add(a, uint32(bj)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+k+-4)))
	*(*int32)(unsafe.Add(a, uint32(cT+k))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(bi)))
	cX = *(*int32)(unsafe.Add(a, uint32(bj)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+k)))
	*(*int32)(unsafe.Add(a, uint32(cW+k+aa))) = cY
	bk = Z + 2
	if bh&-2 != bk {
		k = k + 8
		Z = bk
		goto aq
	}
	if bh&1 == 0 {
		goto s
	}
	bl = Z + 3
ap:
	bm = 4
	cZ = *(*int32)(unsafe.Add(a, uint32(j+bm)))
	bn = bl << 2
	c0 = *(*int32)(unsafe.Add(a, uint32(d+bm)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+bn+-4)))
	*(*int32)(unsafe.Add(a, uint32(cZ+bn))) = c1
s:
	D = j
	goto h
}
func Fn351(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, n, v, W, X, bd, Y, Z, aa, ab, be, ac, bf, ad, E int32
	var bg, bh, bi, F, bj, f, bk, bl, ae, af, bm, bn, ag, bo, bp, bq int32
	var br, ah, g, ai, aj, o, w, ak, al, bs, am, an, ao, ap, bt, bu int32
	var aq, x, bv, bw, bx, ar, as, at, by, bz, bA, G, bB, au, bC, av int32
	var aw, ax, bD, bE, bF, H, bG, h, bH, bI, ay, az, bJ, bK, aA, bL int32
	var bM, bN, bO, aB, p, aC, q, r, aD, I, s, bP, aE, bQ, aF, bR int32
	var aG, aH, t, aI, aJ, aK, aL, bS, bT, bU, J, bV, aM, bW, aN, aO int32
	var aP, bX, bY, bZ, K, b0, i, b1, b2, aQ, aR, b3, b4, aS, b5, b6 int32
	var b7, b8, aT, u, d, y, b, b9, ca, L, cb, N, j, cc, c, aU int32
	var aV, e, aW, z, A, cd, B, ce, cf, cg, ch, aX, ci, cj, aY, ck int32
	var O, aZ, C, a0, a1, cl, cm, a2, a3, cn, co, P, cp, cq, cr, k int32
	var cs, Q, a4, l, R, S, a5, ct, a6, cu, cv, cw, cx, cy, a7, a8 int32
	var a9, cz, ba, cA, cB, D, cC, cD, cE, cF, bb, cG, T, bc, cH int32
	_, _, _, _, _, _ = bw, ca, cb, cc, cD, cF
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto t
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ac = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bf != 0 {
		T = ac
		goto c
	}
	ad = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(ad)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if E != bg {
		F = E
		goto u
	}
	bh = Fn64(m, l0)
	a = m.M
	if bh < 0 {
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = bi
u:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(bj+F<<2)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if bk != 1 {
		ah = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + 1
	bl = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ae = Fn793(m, bl)
	a = m.M
	if ae != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
d:
	if g == 0 {
		goto l
	}
	ai = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + 1
	if aj == 4000 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto x
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, be, 16891482)
	a = m.M
	goto j
t:
	v = m.G0
	W = *(*int32)(unsafe.Add(a, uint32(n+788)))
	X = 8192
	if uint32(W+X) < uint32(v) {
		ab = 0
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bd != 0 {
		Z = 1
		aa = W
		goto z
	}
	Fn4007(m, n)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(n+788)))
	Z = base.B2i32(uint32(v) <= uint32(Y+X))
	aa = Y
z:
	ab = Z & base.B2i32(uint32(aa+-16384) <= uint32(v))
y:
	m.G0 = v
	if ab == 0 {
		goto j
	}
	goto i
c:
	bc = l0 + 88
	cH = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = cH + -1
	return T
l:
	*(*int32)(unsafe.Add(a, uint32(ad))) = E
	T = ac
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto d
k:
	g = ah
	goto d
w:
	af = Fn75(m, l0, ae)
	a = m.M
	if af == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		g = 0
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bn = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ag = 20
	bo = *(*int32)(unsafe.Add(a, uint32(f+ag)))
	bp = *(*int32)(unsafe.Add(a, uint32(f+24)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	br = Fn3795(m, af, 1, bm, bn, bo, bp, bq)
	a = m.M
	ah = br
	goto k
n:
	bu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bu != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = Fn2579(m, 4)
	a = m.M
	if x != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = Fn1228(m, bv)
	a = m.M
a:
	bb = l0 + 88
	cG = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cG + -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bt, 16891482)
	a = m.M
	goto n
x:
	w = m.G0
	ak = *(*int32)(unsafe.Add(a, uint32(o+788)))
	al = 8192
	if uint32(ak+al) < uint32(w) {
		ap = 0
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if bs != 0 {
		an = 1
		ao = ak
		goto C
	}
	Fn4007(m, o)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(o+788)))
	an = base.B2i32(uint32(w) <= uint32(am+al))
	ao = am
C:
	ap = an & base.B2i32(uint32(ao+-16384) <= uint32(w))
B:
	m.G0 = w
	if ap == 0 {
		goto n
	}
	goto m
A:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bx != 0 {
		goto a
	}
	ar = 0
	as = 12
	at = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	by = *(*int32)(unsafe.Add(a, uint32(l0+as)))
	if at != by {
		G = at
		goto D
	}
	bz = Fn64(m, l0)
	a = m.M
	if bz < 0 {
		goto E
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = bA
D:
	bB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	au = *(*int32)(unsafe.Add(a, uint32(bB+G<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(au)))
	if bC != as {
		av = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	av = au
F:
	aw = av
G:
	if aw == 0 {
		d = x
		y = aq
		b = ar
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ax != bD {
		H = ax
		goto H
	}
	bE = Fn64(m, l0)
	a = m.M
	if bE < 0 {
		goto I
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = bF
H:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(bG+H<<2)))
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if bH != 1 {
		aB = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	bI = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ay = Fn793(m, bI)
	a = m.M
	if ay != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	p = 0
e:
	if p == 0 {
		d = x
		y = aq
		b = ar
		goto b
	}
	aC = 0
	q = x
	r = aC
	aD = p
	I = aC
	s = 1
K:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP == 0 {
		goto p
	}
	aE = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*int32)(unsafe.Add(a, uint32(bQ+88)))
	if aF == aE {
		aG = aE
		goto L
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	aG = bR
L:
	if aG == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, q)
	a = m.M
	goto a
M:
	Fn2582(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	cF = Fn1228(m, cE)
	a = m.M
	goto a
N:
	Fn2582(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = Fn1228(m, cC)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto O
	}
	ca = Fn4493(m)
	a = m.M
	c = 0
f:
	if c == 0 {
		goto M
	}
	if b < 1 {
		goto q
	}
	aU = b & 3
	if uint32(b) < 4 {
		aZ = 0
		goto P
	}
	aV = 0
	e = aV
	aW = aV
Q:
	z = 4
	A = c + z
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	B = d + e
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(cd+e))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(A)))
	cg = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(cf+e+z))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	aX = 8
	ci = *(*int32)(unsafe.Add(a, uint32(B+aX)))
	*(*int32)(unsafe.Add(a, uint32(ch+e+aX))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	aY = 12
	ck = *(*int32)(unsafe.Add(a, uint32(B+aY)))
	*(*int32)(unsafe.Add(a, uint32(cj+e+aY))) = ck
	O = aW + z
	if b&2147483644 != O {
		e = e + 16
		aW = O
		goto Q
	}
	if aU == 0 {
		goto q
	}
	aZ = O
P:
	C = aZ << 2
	a0 = aU
R:
	a1 = 4
	cl = *(*int32)(unsafe.Add(a, uint32(c+a1)))
	cm = *(*int32)(unsafe.Add(a, uint32(d+C)))
	*(*int32)(unsafe.Add(a, uint32(cl+C))) = cm
	a2 = a0 + -1
	if a2 != 0 {
		C = C + a1
		a0 = a2
		goto R
	}
q:
	Fn2582(m, d)
	a = m.M
	a3 = l0 + 88
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cn + -1
	if c != 0 {
		goto S
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	P = Fn3888(m, 1, co)
	a = m.M
	if P != 0 {
		goto T
	}
	D = 0
g:
	T = D
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aw = 0
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	p = 0
	goto e
o:
	p = aB
	goto e
J:
	az = Fn75(m, l0, ay)
	a = m.M
	if az == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		p = 0
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bK = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aA = 20
	bL = *(*int32)(unsafe.Add(a, uint32(h+aA)))
	bM = *(*int32)(unsafe.Add(a, uint32(h+24)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0+aA)))
	bO = Fn3795(m, az, 1, bJ, bK, bL, bM, bN)
	a = m.M
	aB = bO
	goto o
U:
	d = t
	y = aJ
	b = r + 1
	goto b
V:
	d = t
	y = aJ
	b = r + 1
	goto b
p:
	if r != s {
		t = q
		aI = s
		goto W
	}
	aH = Fn2581(m, q, s<<3)
	a = m.M
	if aH == 0 {
		goto N
	}
	t = aH
	aI = s << 1
W:
	*(*int32)(unsafe.Add(a, uint32(t+I))) = aD
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aK = 12
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	if aL != bS {
		J = aL
		goto X
	}
	bT = Fn64(m, l0)
	a = m.M
	if bT < 0 {
		goto Y
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	J = bU
X:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(bV+J<<2)))
	bW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if bW != aK {
		aN = 0
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = J + 1
	aN = aM
Z:
	aO = aN
aa:
	if aO == 0 {
		goto V
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aP != bX {
		K = aP
		goto ab
	}
	bY = Fn64(m, l0)
	a = m.M
	if bY < 0 {
		goto ac
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = bZ
ab:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(b0+K<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b1 != 1 {
		aT = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aQ = Fn793(m, b2)
	a = m.M
	if aQ != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
h:
	if u == 0 {
		goto U
	}
	q = t
	r = r + 1
	aD = u
	I = I + 4
	s = aI
	goto K
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aO = 0
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
	goto h
r:
	u = aT
	goto h
ad:
	aR = Fn75(m, l0, aQ)
	a = m.M
	if aR == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		u = 0
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	b4 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	aS = 20
	b5 = *(*int32)(unsafe.Add(a, uint32(i+aS)))
	b6 = *(*int32)(unsafe.Add(a, uint32(i+24)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	b8 = Fn3795(m, aR, 1, b3, b4, b5, b6, b7)
	a = m.M
	aT = b8
	goto r
O:
	if b != 0 {
		goto ae
	}
	L = 0
af:
	if !(uint32(L) < 4294967284) {
		cb = Fn4493(m)
		a = m.M
		c = 0
		goto f
	}
	N = L + 12
	j = Fn5197(m, b9, N)
	a = m.M
	if j != 0 {
		goto ag
	}
	cc = Fn4493(m)
	a = m.M
	c = 0
	goto f
ae:
	L = b<<2 + -4
	goto af
ag:
	if N == 0 {
		goto ah
	}
	base.MemoryFill(m, j, int32(0), N)
ah:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	c = j
	goto f
S:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	cr = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn3888(m, cq+1, cr)
	a = m.M
	if k != 0 {
		goto ai
	}
	D = 0
	goto g
T:
	cp = *(*int32)(unsafe.Add(a, uint32(P+4)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = g
	D = P
	goto g
ai:
	cs = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = g
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q < 2 {
		goto s
	}
	if Q == 2 {
		a8 = 1
		goto aj
	}
	a4 = Q + -1
	l = 4
	R = 0
ak:
	S = 4
	a5 = k + S
	ct = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = c + S
	cu = *(*int32)(unsafe.Add(a, uint32(a6)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+l+-4)))
	*(*int32)(unsafe.Add(a, uint32(ct+l))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(a5)))
	cx = *(*int32)(unsafe.Add(a, uint32(a6)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+l)))
	*(*int32)(unsafe.Add(a, uint32(cw+l+S))) = cy
	a7 = R + 2
	if a4&-2 != a7 {
		l = l + 8
		R = a7
		goto ak
	}
	if a4&1 == 0 {
		goto s
	}
	a8 = R + 3
aj:
	a9 = 4
	cz = *(*int32)(unsafe.Add(a, uint32(k+a9)))
	ba = a8 << 2
	cA = *(*int32)(unsafe.Add(a, uint32(c+a9)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+ba+-4)))
	*(*int32)(unsafe.Add(a, uint32(cz+ba))) = cB
s:
	D = k
	goto g
}
func Fn426(m *base.Module, l0 int32) int32 {
	a := m.M
	var a2, d, I, J, j, t, K, L, a3, N, O, P, Q, a4, R, S int32
	var a5, a6, a7, T, a8, a9, U, k, ba, V, bb, bc, W, y, X, bd int32
	var l, e, Y, Z, be, bf, aa, n, bg, ab, bh, f, ac, bi, ad, bj int32
	var ae, bk, af, bl, bm, ag, bn, z, u, v, A, ah, o, w, ai, aj int32
	var bo, ak, al, am, an, bp, x, bq, B, br, bs, bt, bu, ao, bv, bw int32
	var ap, aq, bx, by, bz, ar, as, at, bA, au, p, av, bB, aw, bC, bD int32
	var bE, C, bF, ax, bG, ay, az, aA, bH, bI, bJ, D, bK, g, bL, bM int32
	var aB, aC, bN, bO, aD, bP, bQ, bR, bS, aE, q, aF, E, bT, F, aG int32
	var G, aH, aI, r, aJ, aK, bU, bV, bW, bX, bY, bZ, b0, b, h, b1 int32
	var aL, b2, aM, b3, aN, b4, c, aO, aP, b5, aQ, aR, aS, b6, b7, aT int32
	var s, b8, aU, b9, i, aV, ca, aW, cb, aX, cc, aY, cd, ce, aZ, cf int32
	var H, a0, cg, ch, a1 int32
	a2 = m.G0
	d = a2 - 16
	m.G0 = d
	I = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	if J == 4000 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto t
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	R = 12
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+R)))
	if S != a5 {
		T = S
		goto u
	}
	a6 = Fn64(m, l0)
	a = m.M
	if a6 < 0 {
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = a7
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+T<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	if U == 0 {
		goto g
	}
	k = U
w:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if ba != 1085 {
		goto x
	}
	V = 8
	bb = *(*int32)(unsafe.Add(a, uint32(k+V)))
	*(*int32)(unsafe.Add(a, uint32(l0+V))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(d+R))) = bc
	y = 1
h:
	if y == 0 {
		goto y
	}
	X = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bd + -1
i:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = ch
z:
	m.G0 = d + 16
	return a1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, a4, 16891482)
	a = m.M
	goto f
t:
	t = m.G0
	K = *(*int32)(unsafe.Add(a, uint32(j+788)))
	L = 8192
	if uint32(K+L) < uint32(t) {
		Q = 0
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if a3 != 0 {
		O = 1
		P = K
		goto B
	}
	Fn4007(m, j)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(j+788)))
	O = base.B2i32(uint32(t) <= uint32(N+L))
	P = N
B:
	Q = O & base.B2i32(uint32(P+-16384) <= uint32(t))
A:
	m.G0 = t
	if Q == 0 {
		goto f
	}
	goto e
y:
	l = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = 1085
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+e<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	if aa == 0 {
		goto C
	}
	n = aa
D:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if bg == Y {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ab != 0 {
		n = ab
		goto D
	}
C:
	bh = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn5197(m, bh, 16)
	a = m.M
	if f != 0 {
		goto F
	}
	z = -1
j:
	if z != 0 {
		goto k
	}
	u = l0 + 88
	v = l0 + 60
	A = e
G:
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ah + 1
	if ah == 4000 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto H
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	y = -1
	goto h
g:
	y = 0
	goto h
x:
	W = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if W != 0 {
		k = W
		goto w
	}
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aO + -2
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A
	goto i
k:
	a0 = l0 + 88
	cg = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cg + -1
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(n+4))) = Z
	ag = 8
	bn = *(*int32)(unsafe.Add(a, uint32(l0+ag)))
	*(*int32)(unsafe.Add(a, uint32(n+ag))) = bn
	z = 0
	goto j
F:
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(f+ac))) = Z
	bi = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	ad = bi + e<<2
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = 28
	bk = *(*int32)(unsafe.Add(a, uint32(bj+ae)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bk
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	af = 8
	bl = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	*(*int32)(unsafe.Add(a, uint32(f+af))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(bm+ae))) = f
	z = 0
	goto j
n:
	x = 0
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if bq != 0 {
		c = x
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	br = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if B != br {
		goto I
	}
	bs = Fn64(m, l0)
	a = m.M
	if bs < 0 {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if bt != 0 {
		c = x
		goto a
	}
I:
	bu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(bu+B<<2)))
	bv = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	bw = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	ap = l0 + 88
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq + 1
	if aq == 4000 {
		goto K
	}
	bx = Fn5331(m)
	a = m.M
	by = Fn4006(m, bx, 1)
	a = m.M
	if by == 0 {
		goto L
	}
K:
	Fn95(m, l0)
	a = m.M
L:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bz != 0 {
		goto o
	}
	ar = l0 + 8
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = Fn426(m, l0)
	a = m.M
	if at != 0 {
		p = at
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	bA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bA != 0 {
		goto o
	}
	au = Fn74(m, l0)
	a = m.M
	if au != 0 {
		p = au
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = as
o:
	p = 0
p:
	av = l0 + 88
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bB + -1
	if p == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aw != bC {
		C = aw
		goto M
	}
	bD = Fn64(m, l0)
	a = m.M
	if bD < 0 {
		goto N
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = bE
M:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(bF+C<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bG != 23 {
		ay = 0
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C + 1
	ay = ax
O:
	az = ay
P:
	if az == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aA != bH {
		D = aA
		goto Q
	}
	bI = Fn64(m, l0)
	a = m.M
	if bI < 0 {
		goto R
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = bJ
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(bK+D<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if bL != 1 {
		aE = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	bM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aB = Fn793(m, bM)
	a = m.M
	if aB != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	q = 0
c:
	if q == 0 {
		goto b
	}
	aF = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if E+-1 < aF {
		r = aF
		goto r
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = E<<2 + bT + -4
	aG = E
T:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(aH+-4) < 3 {
		goto U
	}
	if aH != 0 {
		r = G
		goto r
	}
U:
	aI = aG + -1
	if 0 < aI {
		F = F + -4
		aG = aI
		goto T
	}
	r = G
r:
	if r == 0 {
		c = x
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aK = 20
	bU = *(*int32)(unsafe.Add(a, uint32(r+aK)))
	bV = *(*int32)(unsafe.Add(a, uint32(r+24)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0+aK)))
	if p != 0 {
		goto V
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bY, 16889630)
	a = m.M
	h = bX
d:
	if h == 0 {
		goto W
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b1 == 0 {
		c = h
		goto a
	}
W:
	aL = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*int32)(unsafe.Add(a, uint32(b2+88)))
	if aM == aL {
		aN = aL
		goto X
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	aN = b3
X:
	if aN == 0 {
		c = h
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aQ = b4 + -1
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aQ + -1
	a1 = 0
	goto z
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, bp, 16891482)
	a = m.M
	goto n
H:
	w = m.G0
	ai = *(*int32)(unsafe.Add(a, uint32(o+788)))
	aj = 8192
	if uint32(ai+aj) < uint32(w) {
		an = 0
		goto Z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if bo != 0 {
		al = 1
		am = ai
		goto aa
	}
	Fn4007(m, o)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(o+788)))
	al = base.B2i32(uint32(w) <= uint32(ak+aj))
	am = ak
aa:
	an = al & base.B2i32(uint32(am+-16384) <= uint32(w))
Z:
	m.G0 = w
	if an == 0 {
		goto n
	}
	goto l
ab:
	if c == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if aR <= A {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aS = 1085
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+e<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	if aT == 0 {
		goto ac
	}
	s = aT
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b8 == aS {
		goto ae
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if aU != 0 {
		s = aU
		goto ad
	}
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn5197(m, b9, 16)
	a = m.M
	if i != 0 {
		goto af
	}
	H = -1
s:
	if H == 0 {
		A = aR
		goto G
	}
	goto k
a:
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if b5 == 0 {
		goto ab
	}
	aQ = aP
	goto Y
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	c = x
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	az = 0
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	q = 0
	goto c
q:
	q = aE
	goto c
S:
	aC = Fn75(m, l0, aB)
	a = m.M
	if aC == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		q = 0
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bO = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aD = 20
	bP = *(*int32)(unsafe.Add(a, uint32(g+aD)))
	bQ = *(*int32)(unsafe.Add(a, uint32(g+24)))
	bR = *(*int32)(unsafe.Add(a, uint32(l0+aD)))
	bS = Fn3795(m, aC, 1, bN, bO, bP, bQ, bR)
	a = m.M
	aE = bS
	goto q
V:
	if aJ == 0 {
		bZ = 0
		b0 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, b0, 16889591)
		a = m.M
		h = bZ
		goto d
	}
	b = Fn5197(m, bW, 36)
	a = m.M
	if b == 0 {
		h = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bV
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bU
	*(*int32)(unsafe.Add(a, uint32(b+24))) = bv
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bw
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b+4))) = p
	h = b
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = c
	aZ = 8
	cf = *(*int32)(unsafe.Add(a, uint32(l0+aZ)))
	*(*int32)(unsafe.Add(a, uint32(s+aZ))) = cf
	H = 0
	goto s
af:
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(i+aV))) = c
	ca = *(*int32)(unsafe.Add(a, uint32(l0+aV)))
	aW = ca + e<<2
	cb = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = 28
	cc = *(*int32)(unsafe.Add(a, uint32(cb+aX)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = cc
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	aY = 8
	cd = *(*int32)(unsafe.Add(a, uint32(l0+aY)))
	*(*int32)(unsafe.Add(a, uint32(i+aY))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(ce+aX))) = i
	H = 0
	goto s
}
func Fn430(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, c, e, j, k, z, l, n, o, p, A, B, q, r, s int32
	var C, t, D, E, F, f, G, b, H, I, u, v, J, K, w, L int32
	var N, O, P, x, d, g, y, Q int32
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		goto d
	}
	q = l0 + 8
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = Fn426(m, l0)
	a = m.M
	if s != 0 {
		g = s
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	C = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if C != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t != D {
		f = t
		goto h
	}
	E = Fn64(m, l0)
	a = m.M
	if E < 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = F
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(G+f<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 1 {
		x = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = Fn793(m, I)
	a = m.M
	if u != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
a:
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r
d:
	g = 0
e:
	y = l0 + 88
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + -1
	return g
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, A, 16891482)
	a = m.M
	goto c
g:
	e = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(c+788)))
	k = 8192
	if uint32(j+k) < uint32(e) {
		p = 0
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if z != 0 {
		n = 1
		o = j
		goto l
	}
	Fn4007(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c+788)))
	n = base.B2i32(uint32(e) <= uint32(l+k))
	o = l
l:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(e))
k:
	m.G0 = e
	if p == 0 {
		goto c
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto a
f:
	d = x
	goto a
j:
	v = Fn75(m, l0, u)
	a = m.M
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		d = 0
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+12)))
	K = *(*int32)(unsafe.Add(a, uint32(b+16)))
	w = 20
	L = *(*int32)(unsafe.Add(a, uint32(b+w)))
	N = *(*int32)(unsafe.Add(a, uint32(b+24)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	P = Fn3795(m, v, 1, J, K, L, N, O)
	a = m.M
	x = P
	goto f
}
func Fn467(m *base.Module, l0 int32) int32 {
	a := m.M
	var bz, bA, Z, bB, aa, bC, bD, bE, k, ab, bF, ac, e, ad, bG, r int32
	var s, t, ae, af, ag, C, l, bH, ah, ai, aj, ak, al, u, bI, D int32
	var am, an, d, ao, bJ, E, bK, n, F, ap, aq, c, bL, o, ar, as int32
	var bM, at, au, b, bN, av, aw, G, ax, ay, bO, az, aA, v, aB, bP int32
	var bQ, aC, aD, bR, bS, bT, bU, bV, H, I, aE, f, aF, bW, aG, aH int32
	var aI, bX, aJ, aK, bY, aL, aM, bZ, w, b0, x, b1, aN, y, b2, J int32
	var g, aO, aP, aQ, aR, K, aS, aT, aU, L, aV, aW, b3, p, N, aX int32
	var b4, aY, O, b5, b6, aZ, b7, a0, b8, b9, P, Q, a1, h, a2, ca int32
	var a3, a4, a5, cb, a6, a7, cc, a8, a9, ba, bb, cd, ce, cf, z, cg int32
	var A, ch, bc, B, ci, R, i, bd, be, bf, bg, S, bh, bi, bj, T int32
	var bk, bl, cj, q, bm, bn, U, V, bo, W, j, bp, ck, bq, br, cl int32
	var bs, bt, bu, cm, bv, bw, cn, co, X, cp, bx, Y, cq, by int32
	_, _ = bG, bM
	bz = *(*int32)(unsafe.Add(a, uint32(l0+2744)))
	if bz == 1 {
		*(*int32)(unsafe.Add(a, uint32(l0+32))) = 28
		return 1
	}
	bA = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bB = *(*int32)(unsafe.Add(a, _consts[3]))
	if Z != 0 {
		goto r
	}
	aa = bB
s:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[4]))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+456)))
	k = Fn499(m, aa, bD, bE)
	a = m.M
	if k == bC {
		b = bA
		goto a
	}
	ab = 0
	bF = Fn9540(m, k)
	a = m.M
	ac = bF + 2
	e = Fn2579(m, ac)
	a = m.M
	if e == ab {
		goto t
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad != 0 {
		goto u
	}
	u = e
h:
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bI)
	D = u - e + 1
	if uint32(D) < uint32(ac) {
		goto v
	}
	d = e
i:
	Fn2582(m, k)
	a = m.M
	if d == 0 {
		by = ab
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+2700)))
	if ao == 0 {
		b = d
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bJ == 0 {
		b = d
		goto a
	}
	E = 0
	bK = Fn9540(m, d)
	a = m.M
	n = Fn3339(m, d, bK, ao, E)
	a = m.M
	if n == E {
		c = E
		goto f
	}
	F = Fn3397(m, n)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		c = F
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		c = F
		goto f
	}
	Fn2323(m, n)
	a = m.M
	c = F
f:
	Fn2582(m, d)
	a = m.M
	if c != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	return 0
j:
	return by
a:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bN == 0 {
		goto k
	}
	if b == 0 {
		goto l
	}
	av = l0 + 16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	G = Fn9540(m, b)
	a = m.M
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+G-base.B2i32(0 < G)))))
	ay = G + base.B2i32(ax != 10)
	bO = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	az = bO - aw
	aA = ay + az
	v = Fn2581(m, aw, aA+1)
	a = m.M
	if v != 0 {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(av)))
	if aB == 0 {
		goto y
	}
	Fn2582(m, aB)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 15
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 0
	aC = -1
z:
	if aC != -1 {
		goto k
	}
	Fn2582(m, b)
	a = m.M
	return 0
r:
	aa = Z
	goto s
m:
	d = an
	goto i
n:
	an = 0
	goto m
u:
	r = k
	s = e
	t = ad
	ae = 0
A:
	if ae&1 == 0 {
		C = r
		l = t
		goto g
	}
	if t&255 != 10 {
		C = r
		l = t
		goto g
	}
	af = r + 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ag != 0 {
		C = af
		l = ag
		goto g
	}
	u = s
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 15
	bG = Fn4493(m)
	a = m.M
	goto n
B:
	u = aj
	goto h
g:
	bH = base.B2i32(l&255 == 13)
	if l&255 == 13 {
		goto C
	}
	ah = l
D:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ah)
	ai = 1
	aj = s + ai
	ak = C + ai
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if al != 0 {
		r = ak
		s = aj
		t = al
		ae = bH
		goto A
	}
	goto B
C:
	ah = 10
	goto D
v:
	if D == 0 {
		d = e
		goto i
	}
	am = Fn2581(m, e, D)
	a = m.M
	if am != 0 {
		an = am
		goto m
	}
	Fn2582(m, e)
	a = m.M
	goto n
w:
	bL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = Fn2579(m, bL+1)
	a = m.M
	if o != 0 {
		goto E
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto o
	}
	Fn2323(m, c)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 15
	return 0
E:
	bM = Fn9535(m, o, c+16)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		b = o
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		b = o
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = o
	goto a
k:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+460)))
	if aD == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+456))) = aD
F:
	if b != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 12
p:
	cn = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if cn != 10 {
		goto H
	}
	return 1
l:
	aC = 0
	goto z
x:
	bP = Fn9536(m, v+az, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = 0
	if ax == 10 {
		goto I
	}
	bQ = 10
	*(*uint16)(unsafe.Add(a, uint32(v+aA+-1))) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = 1
I:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bP + ay
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = v
	goto l
G:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bR == 0 {
		Fn2582(m, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0+32))) = 11
		goto p
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bS != 0 {
		goto J
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if bT < 1 {
		goto K
	}
J:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+2712)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if H < 0 {
		goto L
	}
	I = H << 6
	aE = H + 1
M:
	f = l0 + I
	aF = *(*int32)(unsafe.Add(a, uint32(f+2780)))
	if aF == 0 {
		aG = -1
		goto N
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = aF - bW
N:
	*(*int32)(unsafe.Add(a, uint32(f+2792))) = aG
	aH = -1
	aI = *(*int32)(unsafe.Add(a, uint32(f+2784)))
	if aI == 0 {
		aJ = aH
		goto O
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = aI - bX
O:
	*(*int32)(unsafe.Add(a, uint32(f+2796))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f+2800)))
	if aK == 0 {
		aL = aH
		goto P
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = aK - bY
P:
	*(*int32)(unsafe.Add(a, uint32(f+2804))) = aL
	aM = aE + -1
	if 0 < aM {
		I = I + -64
		aE = aM
		goto M
	}
L:
	if b&3 == 0 {
		g = b
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bZ != 0 {
		goto Q
	}
	N = b - b
R:
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = 0
	aX = l0 + 464
	b4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = b4 + aY
	O = N + aY
	b5 = Fn450(m, l0, O)
	a = m.M
	if b5 != 0 {
		goto S
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2582(m, b6)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
	Fn2582(m, b)
	a = m.M
	return aZ
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if U < 0 {
		goto T
	}
	V = U << 6
	bo = U + 1
U:
	W = 0
	j = l0 + V
	bp = *(*int32)(unsafe.Add(a, uint32(j+2792)))
	if bp < W {
		bq = W
		goto V
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = ck + bp
V:
	*(*int32)(unsafe.Add(a, uint32(j+2780))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(j+2796)))
	if br < 0 {
		bs = W
		goto W
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = cl + br
W:
	*(*int32)(unsafe.Add(a, uint32(j+2784))) = bs
	bt = 0
	bu = *(*int32)(unsafe.Add(a, uint32(j+2804)))
	if bu < bt {
		bv = bt
		goto X
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = cm + bu
X:
	*(*int32)(unsafe.Add(a, uint32(j+2800))) = bv
	bw = bo + -1
	if 0 < bw {
		V = V + -64
		bo = bw
		goto U
	}
T:
	goto p
K:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if P < 0 {
		goto Y
	}
	Q = P << 6
	a1 = P + 1
Z:
	h = l0 + Q
	a2 = *(*int32)(unsafe.Add(a, uint32(h+2780)))
	if a2 == 0 {
		a3 = -1
		goto aa
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = a2 - ca
aa:
	*(*int32)(unsafe.Add(a, uint32(h+2792))) = a3
	a4 = -1
	a5 = *(*int32)(unsafe.Add(a, uint32(h+2784)))
	if a5 == 0 {
		a6 = a4
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = a5 - cb
ab:
	*(*int32)(unsafe.Add(a, uint32(h+2796))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h+2800)))
	if a7 == 0 {
		a8 = a4
		goto ac
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = a7 - cc
ac:
	*(*int32)(unsafe.Add(a, uint32(h+2804))) = a8
	a9 = a1 + -1
	if 0 < a9 {
		Q = Q + -64
		a1 = a9
		goto Z
	}
Y:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = ba
	bb = l0 + 464
	cd = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cd + 1
	ce = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2582(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b&3 == ba {
		i = b
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cf != 0 {
		goto ad
	}
	bm = b - b
ae:
	bn = b + bm
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bn
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = bn + 1
	goto q
d:
	N = p - b
	goto R
b:
	aO = g + -5
	aP = g + -4
af:
	aQ = 4
	aR = aO + aQ
	K = aP + aQ
	aS = *(*int32)(unsafe.Add(a, uint32(K)))
	aT = -2139062144
	if (16843008-aS|aS)&aT == aT {
		aO = aR
		aP = K
		goto af
	}
	aU = aR
	L = K
ag:
	aV = 1
	aW = aU + aV
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if b3 != 0 {
		aU = aW
		L = L + aV
		goto ag
	}
	p = aW
	goto d
Q:
	w = b + 1
	if w&3 == 0 {
		g = w
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b0 == 0 {
		p = w
		goto d
	}
	x = b + 2
	if x&3 == 0 {
		g = x
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b1 == 0 {
		p = x
		goto d
	}
	aN = 3
	y = b + aN
	if y&aN == 0 {
		g = y
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if b2 == 0 {
		p = y
		goto d
	}
	J = b + 4
	if J&3 != 0 {
		p = J
		goto d
	}
	g = J
	goto b
S:
	if O == 0 {
		goto ah
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	base.MemoryCopy(m, b7, b, O)
ah:
	Fn2582(m, b)
	a = m.M
	a0 = l0 + 8
	b8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = b8 + N
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0+2712))) = b9 + (bU - bV)
	goto q
e:
	bm = q - b
	goto ae
c:
	bd = i + -5
	be = i + -4
ai:
	bf = 4
	bg = bd + bf
	S = be + bf
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	bi = -2139062144
	if (16843008-bh|bh)&bi == bi {
		bd = bg
		be = S
		goto ai
	}
	bj = bg
	T = S
aj:
	bk = 1
	bl = bj + bk
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cj != 0 {
		bj = bl
		T = T + bk
		goto aj
	}
	q = bl
	goto e
ad:
	z = b + 1
	if z&3 == 0 {
		i = z
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cg == 0 {
		q = z
		goto e
	}
	A = b + 2
	if A&3 == 0 {
		i = A
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ch == 0 {
		q = A
		goto e
	}
	bc = 3
	B = b + bc
	if B&bc == 0 {
		i = B
		goto c
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ci == 0 {
		q = B
		goto e
	}
	R = b + 4
	if R&3 != 0 {
		q = R
		goto e
	}
	i = R
	goto c
H:
	co = *(*int32)(unsafe.Add(a, uint32(l0+456)))
	if co == 0 {
		return 0
	}
	X = 0
	cp = m.G0
	bx = 16
	Y = cp - bx
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = X
	cq = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn5580(m, 19721924, cq, 17038673, X)
	a = m.M
	m.G0 = Y + bx
	by = X
	goto j
}
func Fn476(m *base.Module, l0 int32) int32 {
	a := m.M
	var as, i, at, au, v, av, c, w, aw, ax, x, ay, y, az, z, aA int32
	var A, l, B, C, aB, aC, D, aD, E, F, aE, G, H, I, aF, aG int32
	var J, d, K, aH, aI, L, aJ, aK, r, N, aL, aM, aN, O, aO, aP int32
	var P, Q, n, aQ, R, aR, aS, aT, aU, aV, S, T, U, aW, V, W int32
	var aX, aY, aZ, X, a0, Y, a1, s, a2, e, Z, o, p, j, b, f int32
	var t, a3, aa, a4, ab, a5, g, k, a6, a7, a8, q, ac, a9, ad, ae int32
	var af, ag, ba, ah, ai, aj, bb, u, bc, bd, ak, be, al, am, h int32
	var an, ao, ap, aq, ar int64
	_, _ = aT, bb
	as = m.G0
	i = as - 16
	m.G0 = i
	at = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if at != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	if 0 < au {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = v
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	c = Fn888(m, av)
	a = m.M
	if c != 0 {
		goto t
	}
	w = 0
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if x == w {
		y = w
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = ay
u:
	az = Fn4470(m, y, aw)
	a = m.M
	if az == 0 {
		goto v
	}
	z = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	A = aA + 88
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	if l == z {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if C != 0 {
		goto b
	}
	Fn2323(m, l)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n != aQ {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 11
	h = 0
c:
	m.G0 = i + 16
	return h
d:
	h = 0
	goto c
h:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
	h = 0
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = 0
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1))))
	if aW == 10 {
		goto x
	}
	V = l0 + 8
	W = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = n + W
	aX = 10
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = W
x:
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = 0
	X = l0 + 464
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+2700)))
	if a1 != 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a2 = m.G0
	e = a2 - 32
	m.G0 = e
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Z != 0 {
		goto y
	}
	u = 1
j:
	m.G0 = e + 32
	if u != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bc != 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if bd == 0 {
		goto k
	}
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ak == 0 {
		goto k
	}
	Fn2582(m, ak)
	a = m.M
k:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = ar
	h = 0
	goto c
l:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[9]))
	aT = Fn4454(m, aS, R, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if aU != 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if aV == 0 {
		goto m
	}
A:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S == 0 {
		goto m
	}
	Fn2582(m, S)
	a = m.M
m:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = aq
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
B:
	R = 16797010
	goto l
t:
	aD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = *(*int32)(unsafe.Add(a, uint32(aD+84)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+2700)))
	if F == 0 {
		goto C
	}
	if E&134217728 != 0 {
		goto D
	}
	R = 16796236
	goto l
v:
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if aB != 0 {
		goto E
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if aC == 0 {
		goto n
	}
E:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == 0 {
		goto n
	}
	Fn2582(m, D)
	a = m.M
n:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = an
	h = 0
	goto c
o:
	K = Fn3380(m, d, i+12)
	a = m.M
	if K != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if aH != 0 {
		goto G
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if aI == 0 {
		goto p
	}
G:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
		goto p
	}
	Fn2582(m, L)
	a = m.M
p:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = ap
	goto h
C:
	if E&268435456 == 0 {
		goto B
	}
	d = c
	goto o
D:
	aE = *(*int32)(unsafe.Add(a, uint32(c+8)))
	G = Fn3339(m, c+16, aE, F, 16913575)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto q
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto q
	}
	Fn2323(m, c)
	a = m.M
q:
	if G != 0 {
		d = G
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2696))) = 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if aF != 0 {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+2724)))
	if aG == 0 {
		goto r
	}
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 0 {
		goto r
	}
	Fn2582(m, J)
	a = m.M
r:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 22
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = ao
	h = 0
	goto c
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aK = Fn450(m, l0, aJ+2)
	a = m.M
	if aK == 0 {
		goto h
	}
	r = l0 + 8
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if N == 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	base.MemoryCopy(m, aL, K, N)
I:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = aM + aN
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = aP
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
	goto b
i:
	be = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	h = base.B2i32(be == 10)
	goto c
y:
	o = s
	p = Y
	j = Z
	b = s
J:
	if -1 < base.I32_extend8_s(j) {
		q = 1
		goto f
	}
	f = j & 255
	if 223 < uint32(f) {
		goto K
	}
	if uint32(f) < 194 {
		goto a
	}
	g = 2
	k = 0
e:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < a6 {
		goto a
	}
	if uint32(f) < 224 {
		q = g
		goto f
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -65 < a7 {
		goto a
	}
	if k != 0 {
		q = g
		goto f
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	if -65 < a8 {
		goto a
	}
	q = g
f:
	ac = 1
	a9 = base.B2i32(j&255 == 10)
	if j&255 == 10 {
		goto L
	}
	ad = o
M:
	ae = b + q
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af != 0 {
		o = ad
		p = p + a9
		j = af
		b = ae
		goto J
	}
	u = ac
	goto j
a:
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = o
	*(*int32)(unsafe.Add(a, uint32(l0+464))) = p
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = b
	ag = *(*int32)(unsafe.Add(a, uint32(l0+2284)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	ah = 17038680
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	if ag != 0 {
		goto N
	}
	ai = ah
O:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	aj = b - o + 1
	bb = Fn486(m, l0, aj, aj, 16812433, e)
	a = m.M
	u = 0
	goto j
K:
	if 239 < uint32(f) {
		goto P
	}
	t = 3
	switch f + -224 {
	case 0:
		goto Q
	default:
		g = t
		k = 1
		goto e
	case 13:
		goto R
	}
s:
	g = 4
	k = 0
	goto e
Q:
	ab = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+ab))))
	if 160 <= uint32(a5) {
		g = t
		k = ab
		goto e
	}
	goto a
R:
	aa = 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+aa))))
	if 159 < uint32(a4) {
		goto a
	}
	g = t
	k = aa
	goto e
P:
	if 244 < uint32(f) {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if 143 < uint32(a3) {
		goto S
	}
	if f == 240 {
		goto a
	}
	goto s
S:
	if f != 244 {
		goto s
	}
	goto a
L:
	ad = b + ac
	goto M
N:
	ai = 17031617
	goto O
}
func Fn785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, f, ad, y, g, ae, af, ag, l, z, ah, ai, aj, A, n int32
	var o, B, C, D, p, E, ak, F, q, r, G, h, al, am, an, s int32
	var H, ao, ap, aq, ar, as, I, at, J, K, au, av, L, N, d, i int32
	var aw, O, P, Q, R, S, ax, t, u, T, ay, j, U, V, k, W int32
	var X, e, v, az, Y, aA, Z, aB, aC, aD, w, aa, aE, aF, aG, aH int32
	var aI, x, ab, aJ, aK, c int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ag, ah, ai, an, ao, ap, aD, aE, aF, aI, aJ, aK
	ac = m.G0
	b = ac - 192
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if ad&8 == 0 {
		goto j
	}
	y = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == y {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = Fn4454(m, af, 16916663, b+176)
	a = m.M
	c = ae
a:
	m.G0 = b + 192
	return c
j:
	if f == 19573120 {
		goto m
	}
	A = 19573120
	n = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if n != 0 {
		goto n
	}
	o = f
o:
	if o != A {
		goto p
	}
	r = 1
f:
	if r == 0 {
		goto q
	}
m:
	G = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h == G {
		goto r
	}
	if l2 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	an = Fn4454(m, am, 16916057, b+32)
	a = m.M
	c = al
	goto a
k:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aj)
	c = y
	goto a
l:
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	if !(l1 < l) {
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = l1
		ah = Fn4454(m, z, 16916553, b+144)
		a = m.M
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	ai = Fn4454(m, z, 16916447, b+160)
	a = m.M
	c = l
	goto a
q:
	as = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(as+48)))
	if I != 0 {
		goto t
	}
	J = 0
u:
	if J == 0 {
		goto v
	}
	K = b + 188
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	if l0 != 0 {
		goto w
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	e = -1
g:
	if e != -1 {
		goto x
	}
	v = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(az+88)))
	if Y == v {
		Z = v
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aA
y:
	if Z == 0 {
		goto h
	}
	c = v
	goto a
b:
	r = q
	goto f
n:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if D < 1 {
		q = C
		goto b
	}
	p = n + 16
	E = D
z:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if ak == A {
		goto A
	}
	F = E + -1
	if F == 0 {
		q = C
		goto b
	}
	p = p + 4
	E = F
	goto z
B:
	q = 0
	goto b
p:
	B = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if B != 0 {
		o = B
		goto o
	}
	goto B
A:
	r = 1
	goto f
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ar)
	c = G
	goto a
s:
	s = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	if !(l1 < s) {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		ao = Fn4454(m, H, 16915943, b)
		a = m.M
		c = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	ap = Fn4454(m, H, 16915833, b+16)
	a = m.M
	c = s
	goto a
v:
	if l2 == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	aI = Fn4454(m, aH, 16953076, b+80)
	a = m.M
	c = aG
	goto a
t:
	at = *(*int32)(unsafe.Add(a, uint32(I+132)))
	J = base.B2i32(at != 0)
	goto u
D:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	c = 1
	goto a
h:
	if l2 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 17038680
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	aD = Fn4454(m, aC, 16832816, b+128)
	a = m.M
	c = aB
	goto a
x:
	if uint32(e) < 256 {
		goto D
	}
	goto h
w:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au+84)))
	L = av & 16777216
	if L != 0 {
		d = l0
		goto i
	}
	N = Fn509(m, l0)
	a = m.M
	if N != 0 {
		d = N
		goto i
	}
	e = -1
	goto g
i:
	i = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(i) {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+12)))
	k = aw * (1 - i&3)
c:
	if L != 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	e = k
	goto g
F:
	O = 3
	P = int32(uint32(i) >> (uint(O) % 32))
	Q = i & O
	R = 1 - Q
	S = P<<2 + d
	ax = *(*int32)(unsafe.Add(a, uint32(S+8)))
	t = ax
	u = S + 4
	T = P + -1
G:
	if 4 <= uint32(t) {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	j = ay | t<<30
	U = T + -1
	if 0 < U {
		t = j
		u = u + -4
		T = U
		goto G
	}
	if j < 0 {
		goto H
	}
	k = j * R
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(K))) = R
	k = -1
	goto c
H:
	if uint32(Q) < 2 {
		goto e
	}
	V = -2147483648
	if j == V {
		k = V
		goto c
	}
	goto e
E:
	w = 0
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	if !(l1 < w) {
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = 17038680
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
		aE = Fn4454(m, aa, 16832762, b+96)
		a = m.M
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 17038680
	aF = Fn4454(m, aa, 16832712, b+112)
	a = m.M
	c = w
	goto a
C:
	x = 0
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	if !(l1 < x) {
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
		aJ = Fn4454(m, ab, 16952992, b+48)
		a = m.M
		c = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	aK = Fn4454(m, ab, 16952912, b+64)
	a = m.M
	c = x
	goto a
}
func Fn1167(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, e, O, a1, a2, b, c, f, P, Q, k, a3, R, B, C, S int32
	var p, g, a4, T, U, V, a5, W, D, X, E, Y, Z, aa, ab, q int32
	var a6, ac, ad, ae, af, ag, a7, ah, a8, a9, r, s, ba, bb, ai, aj int32
	var ak, F, al, am, h, bc, bd, be, bf, an, ao, ap, aq, G, ar, bg int32
	var as, bh, t, at, bi, u, v, bj, bk, o, bl, au, w, av, aw, l int32
	var bm, ax, ay, H, I, az, d, aA, aB, aC, bn, aD, J, aE, K, aF int32
	var aG, aH, aI, x, bo, aJ, aK, aL, aM, aN, bp, aO, bq, br, y, z int32
	var bs, bt, aP, aQ, aR, L, aS, aT, i, bu, bv, bw, bx, aU, aV, aW int32
	var aX, N, aY, by, aZ, bz, A, a0, n int32
	_, _, _ = a3, bl, bm
	j = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(O+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+112)))
	b = m.T0[a2].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if b == j {
		n = j
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 2147483647 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	P = l0 + 20
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		g = Q
		goto l
	}
	k = Fn2589(m, 20)
	a = m.M
	if k != 0 {
		goto m
	}
	a3 = Fn4493(m)
	a = m.M
	p = 0
n:
	*(*int32)(unsafe.Add(a, uint32(P))) = p
	if p == 0 {
		goto o
	}
	g = p
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	T = Fn547(m, g, a4)
	a = m.M
	if T != 0 {
		goto p
	}
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		n = j
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		n = j
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return n
k:
	if 1029 < uint32(c+5) {
		goto q
	}
	d = c<<4 + 19674560
b:
	if d != 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		n = j
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	if aB != 0 {
		n = j
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = T
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a5 != 1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	W = f + 16
	D = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = g
	X = f + 20
	E = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = b
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = Z
	if Z != 0 {
		goto e
	}
	Fn2323(m, D)
	a = m.M
e:
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ab
	if ab != 0 {
		goto f
	}
	Fn2323(m, E)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	q = f + -8
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a6 == 0 {
		goto t
	}
	return f
m:
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19610276
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < R {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = R + 1
u:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 16
	B = k + 12
	C = 2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(B))) = C & 1073741823
	S = int32(uint32(C) >> 30)
	if S != 0 {
		B = B + 4
		C = S
		goto v
	}
	p = k
	goto n
s:
	a9 = 0
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	if s == a9 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15]))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16]))) = bb + -1
	Fn2386(m, s)
	a = m.M
	h = s
x:
	*(*int32)(unsafe.Add(a, uint32(h+20))) = b
	*(*int32)(unsafe.Add(a, uint32(h+16))) = g
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	bc = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+85))))
	if bd&64 != 0 {
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be+85))))
	if bf&64 == 0 {
		t = h
		goto c
	}
y:
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+3836)))
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	G = h + -8
	*(*int32)(unsafe.Add(a, uint32(aq))) = G
	ar = h + -4
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | bg&3
	as = an + 3824
	bh = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bh + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = G
	at = h
z:
	return at
t:
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = q
	ag = f + -4
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | a7&3
	ah = ac + 3824
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	return f
c:
	at = t
	goto z
w:
	ai = Fn4590(m, 19637168, 2)
	a = m.M
	if ai != 0 {
		h = ai
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	F = 0
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		t = F
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		t = F
		goto c
	}
	Fn2323(m, b)
	a = m.M
	t = F
	goto c
r:
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c + aC
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if bn != aC {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	aD = e + 16
	J = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = d
	aE = e + 20
	K = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto h
	}
	Fn2323(m, J)
	a = m.M
h:
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aI
	if aI != 0 {
		goto i
	}
	Fn2323(m, K)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	x = e + -8
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if bo == 0 {
		goto B
	}
	return e
q:
	if 2147483646 < uint32(c+1073741823) {
		goto C
	}
	bi = 0
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	if v == bi {
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13]))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))) = bk + -1
	Fn2386(m, v)
	a = m.M
	w = v
E:
	av = c >> 31
	*(*int32)(unsafe.Add(a, uint32(w+12))) = c ^ av - av
	aw = 8
	*(*int32)(unsafe.Add(a, uint32(w+aw))) = int32(uint32(c)>>30)&2 | aw
	d = w
	goto b
C:
	l = Fn2589(m, 20)
	a = m.M
	if l != 0 {
		goto F
	}
	bm = Fn4493(m)
	a = m.M
	d = 0
	goto b
D:
	o = Fn2589(m, 16)
	a = m.M
	if o == 0 {
		bl = Fn4493(m)
		a = m.M
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 19610276
	au = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < au {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = au + 1
G:
	Fn2386(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	w = o
	goto E
F:
	ax = c >> 31
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19610276
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ay + 1
H:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = int32(uint32(c)>>30)&2 | 16
	H = l + 12
	I = c ^ ax - ax
I:
	*(*int32)(unsafe.Add(a, uint32(H))) = I & 1073741823
	az = int32(uint32(I) >> 30)
	if az != 0 {
		H = H + 4
		I = az
		goto I
	}
	d = l
	goto b
A:
	br = 0
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	if z == br {
		goto J
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15]))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16]))) = bt + -1
	Fn2386(m, z)
	a = m.M
	i = z
K:
	*(*int32)(unsafe.Add(a, uint32(i+20))) = b
	*(*int32)(unsafe.Add(a, uint32(i+16))) = d
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	bu = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu+85))))
	if bv&64 != 0 {
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw+85))))
	if bx&64 == 0 {
		A = i
		goto d
	}
L:
	aU = *(*int32)(unsafe.Add(a, _consts[12]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+3836)))
	aW = aV + 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	N = i + -8
	*(*int32)(unsafe.Add(a, uint32(aX))) = N
	aY = i + -4
	by = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX | by&3
	aZ = aU + 3824
	bz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	a0 = i
M:
	n = a0
	goto a
B:
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = x
	aN = e + -4
	bp = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | bp&3
	aO = aJ + 3824
	bq = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bq + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = x
	return e
d:
	a0 = A
	goto M
J:
	aP = Fn4590(m, 19637168, 2)
	a = m.M
	if aP != 0 {
		i = aP
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto j
	}
	Fn2323(m, d)
	a = m.M
j:
	L = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		A = L
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		A = L
		goto d
	}
	Fn2323(m, b)
	a = m.M
	A = L
	goto d
}
func Fn1347(m *base.Module, l0 int32) {
	a := m.M
	var l, n, b, ap, o, c, p, q, aq, r, s, t, ar, u, as, at int32
	var v, au, j, w, x, y, z, A, av, aw, B, C, D, E, ax, ay int32
	var az, F, aA, aB, G, H, d, I, J, aC, K, L, e, N, O, P int32
	var aD, aE, Q, R, aF, S, aG, T, aH, U, V, f, W, X, Y, g int32
	var Z, aI, aa, ab, h, ac, ad, ae, i, af, ag, aJ, ah, ai, k, aj int32
	var aK, ak, aL, al, aM, aN, am, aO, aP, an, ao int32
	l = 0
	n = -4
	b = l0 + n
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	o = ap & n
	c = l0 + -8
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	q = p + 4
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aq&3 | o
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = r + 3824
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t + -1
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	u = ar & 1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if as == l {
		j = r
		w = t
		x = u
	} else {
		Fn3649(m, l0)
		a = m.M
		at = *(*int32)(unsafe.Add(a, uint32(b)))
		v = *(*int32)(unsafe.Add(a, _consts[12]))
		au = *(*int32)(unsafe.Add(a, uint32(v+3824)))
		j = v
		w = au + 1
		x = at & 3
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = x | A
	*(*int32)(unsafe.Add(a, uint32(j+3824))) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	av = Fn2331(m, l0)
	a = m.M
	if av != 0 {
	} else {
		aw = *(*int32)(unsafe.Add(a, uint32(b)))
		B = aw & -4
		C = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(B))) = C
		D = 4
		E = C + D
		ax = *(*int32)(unsafe.Add(a, uint32(E)))
		*(*int32)(unsafe.Add(a, uint32(E))) = ax&3 | B
		ay = 0
		*(*int32)(unsafe.Add(a, uint32(c))) = ay
		az = *(*int32)(unsafe.Add(a, _consts[12]))
		F = az + 3824
		aA = *(*int32)(unsafe.Add(a, uint32(F)))
		*(*int32)(unsafe.Add(a, uint32(F))) = aA + -1
		aB = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = aB & 1
		G = *(*int32)(unsafe.Add(a, uint32(l0+D)))
		if G != 19602000 {
			K = G
		} else {
			H = l0 + 28
			d = *(*int32)(unsafe.Add(a, uint32(H)))
			if d == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(H))) = 0
				I = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < I {
				} else {
					J = I + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = J
					if J != 0 {
					} else {
						Fn2323(m, d)
						a = m.M
					}
				}
			}
			aC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			K = aC
		}
		if K != 19601172 {
		} else {
			L = l0 + 28
			e = *(*int32)(unsafe.Add(a, uint32(L)))
			if e == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(L))) = 0
				N = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < N {
				} else {
					O = N + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = O
					if O != 0 {
					} else {
						Fn2323(m, e)
						a = m.M
					}
				}
			}
		}
		P = l0 + 35
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
		if aD == 5 {
		} else {
			aE = 5
			*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aE)
			Q = *(*int32)(unsafe.Add(a, _consts[0]))
			R = Q + 64
			aF = *(*int32)(unsafe.Add(a, uint32(R)))
			S = l0 + 36
			if aF != S {
			} else {
				aG = *(*int32)(unsafe.Add(a, uint32(l0+40)))
				*(*int32)(unsafe.Add(a, uint32(R))) = aG
				T = Q + 68
				aH = *(*int32)(unsafe.Add(a, uint32(T)))
				*(*int32)(unsafe.Add(a, uint32(T))) = aH + 1
			}
			U = 0
			*(*int32)(unsafe.Add(a, uint32(l0+40))) = U
			Fn4554(m, S)
			a = m.M
			V = l0 + 20
			f = *(*int32)(unsafe.Add(a, uint32(V)))
			if f == U {
			} else {
				*(*int32)(unsafe.Add(a, uint32(V))) = 0
				W = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < W {
				} else {
					X = W + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = X
					if X != 0 {
					} else {
						Fn2323(m, f)
						a = m.M
					}
				}
			}
		}
		Y = l0 + 36
		g = *(*int32)(unsafe.Add(a, uint32(Y)))
		Z = 1
		*(*int32)(unsafe.Add(a, uint32(Y))) = Z
		if g&Z != 0 {
		} else {
			aI = *(*int32)(unsafe.Add(a, uint32(g)))
			aa = aI + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = aa
			if aa != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
		ab = l0 + 12
		h = *(*int32)(unsafe.Add(a, uint32(ab)))
		if h == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(ab))) = 0
			ac = *(*int32)(unsafe.Add(a, uint32(h)))
			if 1073741823 < ac {
			} else {
				ad = ac + -1
				*(*int32)(unsafe.Add(a, uint32(h))) = ad
				if ad != 0 {
				} else {
					Fn2323(m, h)
					a = m.M
				}
			}
		}
		ae = l0 + 16
		i = *(*int32)(unsafe.Add(a, uint32(ae)))
		if i == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(ae))) = 0
			af = *(*int32)(unsafe.Add(a, uint32(i)))
			if 1073741823 < af {
			} else {
				ag = af + -1
				*(*int32)(unsafe.Add(a, uint32(i))) = ag
				if ag != 0 {
				} else {
					Fn2323(m, i)
					a = m.M
				}
			}
		}
		aJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		ah = *(*int32)(unsafe.Add(a, uint32(aJ+84)))
		ai = l0 + -8
		k = *(*int32)(unsafe.Add(a, uint32(ai)))
		if k == 0 {
		} else {
			aj = -4
			aK = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
			ak = aK & aj
			*(*int32)(unsafe.Add(a, uint32(ak))) = k
			aL = 0
			*(*int32)(unsafe.Add(a, uint32(ai))) = aL
			al = k + 4
			aM = *(*int32)(unsafe.Add(a, uint32(al)))
			*(*int32)(unsafe.Add(a, uint32(al))) = aM&3 | ak
			aN = *(*int32)(unsafe.Add(a, _consts[12]))
			am = aN + 3824
			aO = *(*int32)(unsafe.Add(a, uint32(am)))
			*(*int32)(unsafe.Add(a, uint32(am))) = aO + -1
		}
		aP = *(*int32)(unsafe.Add(a, _consts[12]))
		an = aP + 3752
		ao = *(*int32)(unsafe.Add(a, uint32(an)))
		if ao < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(an))) = ao + -1
		}
		Fn2592(m, l0+(ah<<17>>31-base.B2i32(ah&24 != 0))<<3)
		a = m.M
	}
	return
}
func Fn1422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, c, ar, as, C, k, at, au, av, aw, D, E, ax, ay, l, q int32
	var F, az, aA, aB, e, aC, aD, aE, aF, aG, aH, aI, r, G, H, g int32
	var d, aJ, aK, aL, aM, aN, I, J, s, aO, aP, K, L, N, aQ, O int32
	var aR, w, aS, x, P, Q, h, b, aT, aU, R, S, T, aV, U, f int32
	var n, y, V, aW, W, aX, X, aY, Y, aZ, Z, a0, aa, a1, z, o int32
	var t, a2, A, a3, a4, ab, p, u, a5, ac, ad, ae, af, ag, i, ah int32
	var ai, a6, aj, ak, al, a7, am, a8, v, j, B, an, ao, a9, ap int32
	_, _, _, _ = ar, av, aH, aN
	aq = m.G0
	c = aq - 32
	m.G0 = c
	if l0 != 0 {
		goto k
	}
	ar = 0
	as = m.G0
	C = 16
	k = as - C
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k))) = 16937763
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 59
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, _consts[17]))
	av = Fn4459(m, at, au, 16855515, k)
	a = m.M
	m.G0 = k + C
	ap = 0
l:
	m.G0 = c + 32
	return ap
k:
	if 0 < l1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	aw = Fn920(m, 19719700, c+28, -2147483647, 0)
	a = m.M
	d = aw
n:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	if d == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if aK&24 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[9]))
	aN = Fn4454(m, aM, 16951441, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aL
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	h = int32(uint32(l1) >> 31)
b:
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if aU&16 == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if R != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	aV = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4467(m, aV, 16896882)
	a = m.M
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ap = a9
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	D = 16
	E = c + D
	ax = 0
	ay = m.G0
	l = ay - D
	m.G0 = l
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == ax {
		goto q
	}
	e = Fn2349(m, l0, 19719700)
	a = m.M
	if e != 0 {
		goto r
	}
	g = 0
c:
	m.G0 = l + 16
	d = g
	goto n
q:
	F = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if F == 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if az != 0 {
		g = 0
		goto c
	}
s:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4466(m, q, aB, 16896653)
	a = m.M
	g = aA
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	aC = Fn2373(m, e)
	a = m.M
	if aC != 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	aH = Fn4459(m, q, aG, 16904163, l)
	a = m.M
	r = aF
u:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		g = r
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		g = r
		goto c
	}
	Fn2323(m, e)
	a = m.M
	g = r
	goto c
t:
	aI = Fn910(m, q, e, 16874214, E)
	a = m.M
	r = aI
	goto u
o:
	if -1 < l1 {
		h = 0
		goto b
	}
	s = 1
	aO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&8 == 0 {
		h = s
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if K != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4467(m, aQ, 16896882)
	a = m.M
	h = s
	goto b
v:
	O = K + -1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+O+16))))
	if aR != 10 {
		h = s
		goto b
	}
	w = c + 28
	aS = Fn816(m, w, O)
	a = m.M
	if -1 < aS {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	if Q != 0 {
		goto g
	}
	Fn2323(m, x)
	a = m.M
g:
	h = s
	goto b
p:
	U = -1
	f = R + U
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = n & 32
	switch int32(uint32(n)>>2)&7 + U {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	if y == 0 {
		goto y
	}
	if n&64 != 0 {
		goto z
	}
	Z = 28
A:
	aa = b + Z
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(aa+f<<2)))
	z = a1
j:
	if z != 10 {
		goto a
	}
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if f < t {
		goto C
	}
	a2 = Fn3457(m, b)
	a = m.M
	j = a2
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ao
	if ao != 0 {
		goto a
	}
	Fn2323(m, B)
	a = m.M
	goto a
x:
	if y == 0 {
		goto D
	}
	if n&64 != 0 {
		goto E
	}
	X = 28
F:
	Y = b + X
G:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(Y+f<<1))))
	z = aZ
	goto j
w:
	if y == 0 {
		goto H
	}
	if n&64 != 0 {
		goto I
	}
	V = 28
J:
	W = b + V
K:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(W+f))))
	z = aX
	goto j
H:
	aW = *(*int32)(unsafe.Add(a, uint32(b+28)))
	W = aW
	goto K
I:
	V = 20
	goto J
D:
	aY = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Y = aY
	goto G
E:
	X = 20
	goto F
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aa = a0
	goto B
z:
	Z = 20
	goto A
C:
	if f < t {
		goto L
	}
	A = t
M:
	if !(-1 < A) {
		a3 = 0
		a4 = *(*int32)(unsafe.Add(a, _consts[19]))
		Fn4467(m, a4, 16906276)
		a = m.M
		j = a3
		goto d
	}
	ab = 19697544
	if f < o {
		v = ab
		goto e
	}
	if t <= o {
		v = ab
		goto e
	}
	p = A - o
	u = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if u&64 == 0 {
		goto N
	}
	if u&32 == 0 {
		goto O
	}
	ac = b + 20
P:
	ad = ac + o
	if p != 1 {
		goto Q
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	af = ae & 255
	if ae < 0 {
		goto R
	}
	ag = af*24 + 19724404
S:
	j = ag
	goto d
L:
	A = f
	goto M
e:
	j = v
	goto d
N:
	ak = b + 28
	al = int32(uint32(u)>>2) & 7
	if u&32 != 0 {
		am = ak
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = a7
T:
	a8 = Fn3316(m, al, am+al*o, p)
	a = m.M
	v = a8
	goto e
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ac = a5
	goto P
Q:
	i = Fn3297(m, p, 127)
	a = m.M
	if i != 0 {
		goto U
	}
	j = 0
	goto d
R:
	ag = af<<5 + 19723380
	goto S
U:
	ah = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if ah&32 == 0 {
		goto V
	}
	if ah&64 != 0 {
		goto W
	}
	ai = 28
X:
	aj = i + ai
Y:
	if p == 0 {
		v = i
		goto e
	}
	base.MemoryCopy(m, aj, ad, p)
	j = i
	goto d
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	aj = a6
	goto Y
W:
	ai = 20
	goto X
}
func Fn1834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aA, J float64
	var aB, aC, d, aD, aE, aF, aG, s, t, aH, aI, K, l, aJ, L, z int32
	var g, N, O, b, n, u, P, Q, R, A, B, C, S, c, h, T int32
	var U, V, W, X, Y, Z, aa, ab, i, o, ac, ad, ae, af, v, D int32
	var ag, e, aK, aL, aM, aN, w, x, aO, aP, ah, p, aQ, ai, E, q int32
	var aj, ak, al, F, am, an, G, ao, ap int32
	var aR, f, aq, ar, as, H, aS, j, at, au, I, av, aw, k, r, ax int64
	var aT, ay, az, y int64
	_, _, _, _ = aF, aJ, aM, aQ
	aA = *(*float64)(unsafe.Add(a, uint32(l3<<3)+uint32(_consts[20])))
	J = base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2), aA), float64(1))
	if base.F64_gt(J, float64(5.36870908e+08)) != 0 {
		aB = 0
		aC = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4467(m, aC, 16845704)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l4))) = aB
		return
	}
	d = base.I32_trunc_sat_f64_s(J)
	if d < 536870909 {
		goto h
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aE, 16845704)
	a = m.M
	g = aD
b:
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 0
		return
	}
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 1
	if uint32(l1) <= uint32(l0) {
		ap = g
		goto c
	}
	aR = *(*int64)(unsafe.Add(a, uint32(l3<<3)+uint32(_consts[21])))
	N = *(*int32)(unsafe.Add(a, uint32(l3<<2)+uint32(_consts[22])))
	f = base.I64_extend_i32_s(l3)
	aq = f * f
	ar = aq * aq
	O = l0
	b = g
	n = d
i:
	u = O
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if P != 95 {
		goto k
	}
	Q = u + 1
	if uint32(Q) < uint32(l1) {
		u = Q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	return
h:
	aF = base.B2i32(1 < uint32(d))
	if 1 < uint32(d) {
		goto d
	}
	aG = 0
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	if t == aG {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14]))) = aI + -1
	Fn2386(m, t)
	a = m.M
	z = t
l:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = d<<3 | base.B2i32(d == 0)
	g = z
	goto b
d:
	if 1 < uint32(d) {
		goto m
	}
	K = 1
n:
	l = Fn2589(m, K<<2+12)
	a = m.M
	if l == 0 {
		aJ = Fn4493(m)
		a = m.M
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 19610276
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < L {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = L + 1
o:
	Fn2386(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	z = l
	goto l
m:
	K = d
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ap
	return
p:
	ap = G
	goto c
k:
	as = int64(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[23]))))
	R = 1
	A = u + R
	if (base.B2i32(A == l1)|(base.I32_wrap_i64(int64(base.Ui64(int64(133143920360))>>(uint(base.I64_extend_i32_u(l3&1073741823))%64)))^-1))&R == 0 {
		goto q
	}
	i = A
	k = as
	r = f
a:
	o = b + 12
	ac = b + 8
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = int32(uint32(ad) >> 3)
	af = o + ae<<2
	if uint32(o) < uint32(af) {
		goto r
	}
	ag = o
	y = k
s:
	if y == 0 {
		goto t
	}
	if n <= ae {
		goto u
	}
	*(*uint32)(unsafe.Add(a, uint32(ag))) = uint32(y)
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad&-8 + 8
t:
	G = b
	ao = n
v:
	if uint32(i) < uint32(l1) {
		O = i
		b = G
		n = ao
		goto i
	}
	goto p
q:
	B = A
	C = 1
	H = as
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if S == 95 {
		c = C
		j = H
		goto x
	}
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[23]))))
	c = C + 1
	j = H*f + aS
x:
	h = B + 1
	if N <= c {
		goto y
	}
	if h != l1 {
		B = h
		C = c
		H = j
		goto w
	}
y:
	if c == N {
		i = h
		k = j
		r = aR
		goto a
	}
	if !(2 <= c) {
		i = h
		k = j
		r = f
		goto a
	}
	T = (c + -1) & 7
	if T == 0 {
		Z = c
		I = f
		goto z
	}
	U = c
	V = T
	at = f
A:
	W = -1
	X = U + W
	au = at * f
	Y = V + W
	if Y != 0 {
		U = X
		V = Y
		at = au
		goto A
	}
	Z = X
	I = au
z:
	if uint32(c+-2) < 7 {
		i = h
		k = j
		r = I
		goto a
	}
	aa = Z + 8
	av = I
B:
	aw = av * (ar * ar)
	ab = aa + -8
	if 9 < ab {
		aa = ab
		av = aw
		goto B
	}
	i = h
	k = j
	r = aw
	goto a
r:
	v = o
	ax = k
C:
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	ay = r*aT + ax
	*(*int32)(unsafe.Add(a, uint32(v))) = base.I32_wrap_i64(ay) & 1073741823
	az = int64(uint64(ay) >> 30)
	D = v + 4
	if uint32(D) < uint32(af) {
		v = D
		ax = az
		goto C
	}
	ag = D
	y = az
	goto s
u:
	e = n + 1
	if e < 536870909 {
		goto D
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aL, 16845704)
	a = m.M
	q = aK
e:
	if q != 0 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if aj <= 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	return
E:
	al = q + 12
	F = n << 2
	if F == 0 {
		goto G
	}
	base.MemoryCopy(m, al, o, F)
G:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	*(*uint32)(unsafe.Add(a, uint32(al+F))) = uint32(y)
	G = q
	ao = e
	goto v
D:
	aM = base.B2i32(1 < uint32(e))
	if 1 < uint32(e) {
		goto g
	}
	aN = 0
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	if x == aN {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14]))) = aP + -1
	Fn2386(m, x)
	a = m.M
	E = x
H:
	*(*int32)(unsafe.Add(a, uint32(E+8))) = e<<3 | base.B2i32(e == 0)
	q = E
	goto e
g:
	if 1 < uint32(e) {
		goto I
	}
	ah = 1
J:
	p = Fn2589(m, ah<<2+12)
	a = m.M
	if p == 0 {
		aQ = Fn4493(m)
		a = m.M
		q = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 19610276
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ai {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ai + 1
K:
	Fn2386(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	E = p
	goto H
I:
	ah = e
	goto J
F:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 0
		return
	}
	Fn2323(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	return
}
func Fn1857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, aC, N, e, aD, j, O, g, k, l, n, aE, P, Q, f, b int32
	var w, c, o, aF, aG, aH, aI, p, q, aJ, aK, R, h, aL, S, x int32
	var d, T, y, U, i, V, W, z, X, aM, Y, aN, Z, aa, A, aO int32
	var ab, ac, aP, ad, B, C, ae, af, D, E, aQ, aR, ag, r, ah, ai int32
	var aj, ak, aS, al, F, am, an, s, t, ao, ap, aq, aT, ar, as, at int32
	var aU, au, av, aw, u, G, ax, H, I, ay, az, v, J, aV, aA, aB int32
	var aW, K int32
	_, _ = aH, aL
	L = 8
	aC = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	N = 3
	e = int32(uint32(aC) >> (uint(N) % 32))
	aD = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	j = int32(uint32(aD) >> (uint(N) % 32))
	if uint32(j) <= uint32(e) {
		goto h
	}
	f = l1
	b = j
	w = 1
	c = e
	o = l0
b:
	if b < 536870909 {
		goto i
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aG, 16845704)
	a = m.M
	d = aF
c:
	if d != 0 {
		goto j
	}
	return 0
a:
	return K
h:
	if e != j {
		f = l0
		b = e
		w = 0
		c = j
		o = l1
		goto b
	}
	O = 19674560
	if e == 0 {
		K = O
		goto a
	}
	g = e
	k = e<<2 + 8
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	if l != n {
		goto l
	}
	if g < 2 {
		K = O
		goto a
	}
	g = g + -1
	k = k + -4
	goto k
l:
	aE = base.B2i32(uint32(l) < uint32(n))
	if uint32(l) < uint32(n) {
		goto m
	}
	P = l1
n:
	if uint32(l) < uint32(n) {
		goto o
	}
	Q = l0
p:
	f = Q
	b = g
	w = aE
	c = g
	o = P
	goto b
m:
	P = l0
	goto n
o:
	Q = l1
	goto p
j:
	if c != 0 {
		goto q
	}
	r = 0
d:
	if uint32(b) <= uint32(c) {
		goto e
	}
	ah = 1
	ai = c + ah
	if (b-c)&ah == 0 {
		F = c
		am = r
		goto r
	}
	aj = 12
	ak = c << 2
	aS = *(*int32)(unsafe.Add(a, uint32(f+aj+ak)))
	al = aS - r
	*(*int32)(unsafe.Add(a, uint32(d+aj+ak))) = al & 1073741823
	F = ai
	am = int32(uint32(al)>>30) & 1
r:
	if b == ai {
		goto e
	}
	an = F<<2 + 16
	s = d + an
	t = f + an
	ao = am
	ap = b - F
s:
	aq = -4
	aT = *(*int32)(unsafe.Add(a, uint32(t+aq)))
	ar = aT - ao
	as = 1073741823
	*(*int32)(unsafe.Add(a, uint32(s+aq))) = ar & as
	at = 1
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	au = ar<<(uint(at)%32)>>31 + aU
	*(*int32)(unsafe.Add(a, uint32(s))) = au & as
	av = 8
	aw = ap + -2
	if aw != 0 {
		s = s + av
		t = t + av
		ao = int32(uint32(au)>>30) & at
		ap = aw
		goto s
	}
e:
	u = d + 8
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if w == 0 {
		H = G
		goto t
	}
	ax = 2 - G&3 | G&-8
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	H = ax
t:
	I = int32(uint32(H) >> 3)
	if I == 0 {
		goto f
	}
	ay = 3
	az = I << 2
	v = 0
	J = I<<(uint(ay)%32) | H&ay
u:
	aV = *(*int32)(unsafe.Add(a, uint32(u+az+v)))
	if aV != 0 {
		goto v
	}
	aA = v + -4
	if az+aA != 0 {
		v = aA
		J = J + -8
		goto u
	}
	aB = 1
w:
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
f:
	aW = Fn1803(m, d)
	a = m.M
	K = aW
	goto a
i:
	aH = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto g
	}
	aI = 0
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	if q == aI {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))) = aK + -1
	Fn2386(m, q)
	a = m.M
	x = q
x:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = b<<3 | base.B2i32(b == 0)
	d = x
	goto c
g:
	if 1 < uint32(b) {
		goto y
	}
	R = 1
z:
	h = Fn2589(m, R<<2+12)
	a = m.M
	if h == 0 {
		aL = Fn4493(m)
		a = m.M
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = S + 1
A:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	x = h
	goto x
y:
	R = b
	goto z
q:
	T = 0
	if c == 1 {
		ae = T
		af = T
		goto B
	}
	y = 0
	U = y
	i = y
	V = y
C:
	W = d + i
	z = 12
	X = f + i
	aM = *(*int32)(unsafe.Add(a, uint32(X+z)))
	Y = o + i
	aN = *(*int32)(unsafe.Add(a, uint32(Y+z)))
	Z = aM - (V + aN)
	aa = 1073741823
	*(*int32)(unsafe.Add(a, uint32(W+z))) = Z & aa
	A = 16
	aO = *(*int32)(unsafe.Add(a, uint32(X+A)))
	ab = 30
	ac = 1
	aP = *(*int32)(unsafe.Add(a, uint32(Y+A)))
	ad = aO - (int32(uint32(Z)>>(uint(ab)%32))&ac + aP)
	*(*int32)(unsafe.Add(a, uint32(W+A))) = ad & aa
	B = int32(uint32(ad)>>(uint(ab)%32)) & ac
	C = U + 2
	if c&-2 != C {
		U = C
		i = i + 8
		V = B
		goto C
	}
	if c&1 == 0 {
		r = B
		goto d
	}
	ae = C
	af = B
B:
	D = 12
	E = ae << 2
	aQ = *(*int32)(unsafe.Add(a, uint32(f+D+E)))
	aR = *(*int32)(unsafe.Add(a, uint32(o+D+E)))
	ag = aQ - (af + aR)
	*(*int32)(unsafe.Add(a, uint32(d+D+E))) = ag & 1073741823
	r = int32(uint32(ag)>>30) & 1
	goto d
v:
	if v == 0 {
		goto f
	}
	aB = J
	goto w
}
func Fn1915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, r, aG, s, h, J, i, j, K, e, aH, aI, aJ, k, aK, L int32
	var N, O, P, aL, t, u, Q, aM, l, R, S, aN, f, T, U, v int32
	var aO, V, aP, W, aQ, aR, w, X, n, Y, b, aS, aT, aU, g, aV int32
	var aW, aX, Z, aY, aa, aZ, ab, ac, ad, a0, ae, x, af, ag, a1, ah int32
	var y, ai, aj, z, ak, al, a2, am, an, a3, ao, a4, A, ap, aq, ar int32
	var a5, as, B, at, au, C, av, aw, a6, ax, ay, a7, az, a8, D, aA int32
	var E, F, G, o, H, c, I, a9, ba, aB, aC, bb, p, aD, aE, q int32
	var bc, bd, be, bf, bg, bh, d int32
	_ = aY
	aF = m.G0
	r = aF - 16
	m.G0 = r
	if l3 == 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = aG + l2
e:
	h = 0
	J = Fn4625(m, l1, l2, h, l3, 19610540, h, 2, h, h, r+4)
	a = m.M
	if J == h {
		d = h
		goto a
	}
	i = J
	j = s
o:
	if j != 0 {
		goto p
	}
	E = 0
	F = 1
f:
	G = E
	o = F
	H = 0
g:
	c = Fn774(m, o, 0)
	a = m.M
	if c != 0 {
		goto q
	}
	d = 0
a:
	m.G0 = r + 16
	return d
n:
	if l1 == 0 {
		s = l2
		goto e
	}
	if 3 <= uint32(l2) {
		s = l2
		goto e
	}
	i = l1
	j = l2
	goto o
r:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bh, 17028105)
	a = m.M
	d = bg
	goto a
p:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if K != 0 {
		goto s
	}
	n = 1
	Y = j
t:
	b = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if b == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if aT&16 != 0 {
		goto v
	}
	aU = m.G0
	g = aU - 16
	m.G0 = g
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	if b != 19619644 {
		goto w
	}
	Z = 16896318
x:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 17027668
	*(*int32)(unsafe.Add(a, uint32(g))) = 16816416
	aY = Fn4454(m, aV, 16823403, g)
	a = m.M
	m.G0 = g + 16
	d = 0
	goto a
s:
	e = Fn509(m, K)
	a = m.M
	if e == 0 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+87))))
	if aI&1 != 0 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aJ, 16928100)
	a = m.M
A:
	f = -1
b:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto h
	}
	Fn2323(m, e)
	a = m.M
h:
	if f != -1 {
		goto B
	}
y:
	v = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(aO+88)))
	if V == v {
		W = v
		goto C
	}
	aP = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aP
C:
	if W == 0 {
		goto i
	}
	d = v
	goto a
D:
	w = 0
	X = j + -1
	if X == w {
		G = w
		o = f
		H = w
		goto g
	}
	n = f
	Y = X
	goto t
i:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aR, 16884995)
	a = m.M
	d = aQ
	goto a
B:
	if -1 < f {
		goto D
	}
	goto i
z:
	k = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(k)) {
		aK = *(*int32)(unsafe.Add(a, uint32(e+12)))
		f = aK * (1 - k&3)
		goto b
	}
	L = 3
	N = int32(uint32(k) >> (uint(L) % 32))
	O = k & L
	P = N<<2 + e
	aL = *(*int32)(unsafe.Add(a, uint32(P+8)))
	t = aL
	u = P + 4
	Q = N + -1
E:
	if 3 < uint32(t) {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	l = aM | t<<30
	R = Q + -1
	if 0 < R {
		t = l
		u = u + -4
		Q = R
		goto E
	}
	if l < 0 {
		goto F
	}
	f = l * (1 - O)
	goto b
c:
	aN = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aN, 16800745)
	a = m.M
	goto A
F:
	if uint32(O) < 2 {
		goto c
	}
	S = -2147483648
	if l == S {
		f = S
		goto b
	}
	goto c
v:
	ac = 1
	if Y == ac {
		x = 0
		goto G
	}
	ad = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ae = Fn2345(m, a0)
	a = m.M
	if ae < ad {
		d = ad
		goto a
	}
	x = ae
G:
	af = 19715700
	if b != af {
		goto H
	}
	ap = 1
I:
	if ap != 0 {
		G = x
		o = n
		H = ac
		goto g
	}
	aq = 19706872
	if b != aq {
		goto J
	}
	aA = 1
K:
	if aA == 0 {
		goto r
	}
	E = x
	F = n
	goto f
u:
	aa = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ab = Fn2345(m, aZ)
	a = m.M
	if aa <= ab {
		E = ab
		F = n
		goto f
	}
	d = aa
	goto a
w:
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	Z = aX
	goto x
H:
	ag = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[24]))
	ah = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if a1 != ah {
		A = ag
		goto j
	}
	y = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = 2
	aj = 7
	z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ak = int32(uint32(z)>>(uint(ai)%32)) & aj
	if int32(uint32(y)>>(uint(ai)%32))&aj != ak {
		A = ag
		goto j
	}
	if z&32 == 0 {
		goto L
	}
	if z&64 != 0 {
		goto M
	}
	al = 28
N:
	am = b + al
O:
	if y&32 == 0 {
		goto P
	}
	if y&64 != 0 {
		goto Q
	}
	an = 28
R:
	ao = af + an
S:
	a4 = Fn9530(m, am, ao, ak*ah)
	a = m.M
	A = base.B2i32(a4 == 0)
j:
	ap = A
	goto I
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	am = a2
	goto O
M:
	al = 20
	goto N
P:
	a3 = *(*int32)(unsafe.Add(a, _consts[26]))
	ao = a3
	goto S
Q:
	an = 20
	goto R
J:
	ar = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[27]))
	as = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if a5 != as {
		D = ar
		goto k
	}
	B = *(*int32)(unsafe.Add(a, _consts[28]))
	at = 2
	au = 7
	C = *(*int32)(unsafe.Add(a, uint32(b+16)))
	av = int32(uint32(C)>>(uint(at)%32)) & au
	if int32(uint32(B)>>(uint(at)%32))&au != av {
		D = ar
		goto k
	}
	if C&32 == 0 {
		goto T
	}
	if C&64 != 0 {
		goto U
	}
	aw = 28
V:
	ax = b + aw
W:
	if B&32 == 0 {
		goto X
	}
	if B&64 != 0 {
		goto Y
	}
	ay = 28
Z:
	az = aq + ay
aa:
	a8 = Fn9530(m, ax, az, av*as)
	a = m.M
	D = base.B2i32(a8 == 0)
k:
	aA = D
	goto K
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ax = a6
	goto W
U:
	aw = 20
	goto V
X:
	a7 = *(*int32)(unsafe.Add(a, _consts[29]))
	az = a7
	goto aa
Y:
	ay = 20
	goto Z
q:
	I = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if I == 0 {
		aB = c
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if a9 == 0 {
		goto ab
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I+20)))
	aC = ba
ac:
	bb = Fn1805(m, l0, aC, o, H, G, 1)
	a = m.M
	if -1 < bb {
		goto ad
	}
	if c == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if p == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto d
	}
	Fn2323(m, p)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	if bc != 0 {
		goto ae
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30]))) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31]))) = c
af:
	d = 0
	goto a
ad:
	be = *(*int32)(unsafe.Add(a, uint32(c+260)))
	bf = Fn776(m, c, be)
	a = m.M
	d = bf
	goto a
l:
	aC = aB
	goto ac
ab:
	aB = I + 16
	goto l
m:
	goto af
ae:
	Fn2582(m, c)
	a = m.M
	goto m
}
func Fn2024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, h, i, ay, D, o, p, E, F, G, q, H, az, I, r, s int32
	var j, aA, J, t, u, K, L, N, v, O, aB, P, w, x, Q, aC int32
	var aD, R, S, T, U, aE, d, y, V, z, A, aF, W, aG, X, B int32
	var Y, Z, C, aH, aa, b, ab, c, aI, ac, ad, aJ, e, ae, af, ag int32
	var ah, k, aK, ai, aL, aj, ak, al, am, an, ao, ap, aq, ar, aM, l int32
	var as, at, aN, au, g, av, f, aw, n int32
	_ = aJ
	ax = m.G0
	h = ax - 16
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19614240 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if ay&536870912 != 0 {
		goto b
	}
	D = 19614240
	o = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if o != 0 {
		goto p
	}
	p = i
q:
	if p != D {
		goto r
	}
	s = 1
i:
	if s != 0 {
		goto b
	}
	f = 19620436
c:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		n = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
	n = f
d:
	m.G0 = h + 16
	return n
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19614240 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if aA&536870912 != 0 {
		goto e
	}
	J = 19614240
	t = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if t != 0 {
		goto s
	}
	u = j
t:
	if u != J {
		goto u
	}
	x = 1
j:
	if x != 0 {
		goto e
	}
	f = 19620436
	goto c
f:
	s = r
	goto i
p:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if G < 1 {
		r = F
		goto f
	}
	q = o + 16
	H = G
v:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if az == D {
		goto w
	}
	I = H + -1
	if I == 0 {
		r = F
		goto f
	}
	q = q + 4
	H = I
	goto v
x:
	r = 0
	goto f
r:
	E = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if E != 0 {
		p = E
		goto q
	}
	goto x
w:
	s = 1
	goto i
e:
	if l2&-2 == 2 {
		goto y
	}
	f = 19620436
	goto c
g:
	x = w
	goto j
s:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if N < 1 {
		w = L
		goto g
	}
	v = t + 16
	O = N
z:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if aB == J {
		goto A
	}
	P = O + -1
	if P == 0 {
		w = L
		goto g
	}
	v = v + 4
	O = P
	goto z
B:
	w = 0
	goto g
u:
	K = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if K != 0 {
		u = K
		goto t
	}
	goto B
A:
	x = 1
	goto j
y:
	Q = 8
	aC = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1+Q)))
	if aC != aD {
		g = 0
		goto a
	}
	R = 24
	S = 1
	T = l0 + R
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	aE = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if aE < S {
		g = S
		goto a
	}
	d = U
	y = R
	V = 0
	z = 20
	A = 4
C:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	W = int32(1) << (uint(aF) % 32)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	if aG == 0 {
		goto D
	}
	X = int32(int64(d)+int64(W)) + y
	B = *(*int32)(unsafe.Add(a, uint32(X+-4)))
	if B == 0 {
		l = d
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if Y != 0 {
		goto E
	}
	Z = X
F:
	aa = Z
	b = B
	ab = B + 12
G:
	c = *(*int32)(unsafe.Add(a, uint32(aa)))
	if c == 0 {
		l = d
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
H:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 1
I:
	aJ = Fn1934(m, l1, b, aI, h+12)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e != 0 {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	k = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if ai == k {
		aj = k
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	aj = aL
K:
	if aj == 0 {
		g = k
		goto a
	}
	n = k
	goto d
a:
	if g == base.B2i32(l2 == 2) {
		goto L
	}
	av = 19571624
M:
	f = av
	goto c
N:
	au = 0
	if al != 0 {
		n = au
		goto d
	}
	g = au
	goto a
h:
	as = 1
	at = V + as
	aN = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if at < aN {
		d = l
		y = y + 8
		V = at
		z = z + 12
		A = A + 4
		goto C
	}
	g = as
	goto a
D:
	C = int32(int64(d)+int64(W)) + z
	aH = *(*int32)(unsafe.Add(a, uint32(C+4)))
	aa = C + 8
	b = aH
	ab = C
	goto G
E:
	Z = Y + A
	goto F
J:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
O:
	al = Fn2344(m, c, e, 2)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto m
	}
	Fn2323(m, b)
	a = m.M
m:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto n
	}
	Fn2323(m, c)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto o
	}
	Fn2323(m, e)
	a = m.M
o:
	if al < 1 {
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	l = aM
	goto h
L:
	av = 19571608
	goto M
}
func Fn2061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, o, U, d, V, bg, b, bh, W, bi, bj, j, X, bk, Y, Z int32
	var x, p, e, k, bl, aa, ab, ac, ad, ae, y, bm, af, ag, bn, ah int32
	var ai, aj, ak, z, bo, al, am, A, bp, an, ao, ap, aq, B, bq, ar int32
	var as, q, br, at, au, bs, av, bt, l, aw, ax, bu, bv, r, ay, az int32
	var aA, aB, aC, n, aD, bw, s, bx, by, bz, C, D, aE, aF, aG, E int32
	var aH, bA, aI, aJ, F, bB, t, u, bC, bD, aK, g, aL, aM, aN, aO int32
	var G, aP, bE, aQ, bF, h, aR, bG, aS, H, aT, bH, aU, I, i, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, f, bQ, bR, bS, bT, bU, bV, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, bW, bX, J, a5, bY, K, L, v int32
	var w, bZ, N, O, a6, P, a7, b0, Q, R, S, a8, a9, ba, b1, bb int32
	var bc, b2, T, bd, be, c int32
	_ = bM
	bf = m.G0
	o = bf - 16
	m.G0 = o
	U = l0 + -12
	d = *(*int32)(unsafe.Add(a, uint32(U)))
	V = 4
	bg = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	b = *(*int32)(unsafe.Add(a, uint32(bg+444)))
	bh = *(*int32)(unsafe.Add(a, uint32(l2+V)))
	if bh != 19646544 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if W != -1 {
		j = W
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, _consts[32]))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	j = bj
l:
	X = Fn1930(m, b, l2, j)
	a = m.M
	if X != -1 {
		l = X
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bk < 1 {
		l = -1
		goto e
	}
	Y = 8
	*(*int32)(unsafe.Add(a, uint32(b+Y))) = 0
	Z = -1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	p = int32(int64(Z<<(uint(x)%32)) ^ int64(Z))
	e = j & p
	if uint32(x) < uint32(Y) {
		goto m
	}
	k = b + 20
	if 15 < uint32(x) {
		goto n
	}
	bl = int32(*(*int16)(unsafe.Add(a, uint32(k+e<<1))))
	if bl < 0 {
		af = e
		goto o
	}
	aa = j
	ab = e
p:
	ac = 5
	ad = int32(uint32(aa) >> (uint(ac) % 32))
	ae = 1
	y = (ad + ab*ac + ae) & p
	bm = int32(*(*int16)(unsafe.Add(a, uint32(k+y<<(uint(ae)%32)))))
	if 0 <= bm {
		aa = ad
		ab = y
		goto p
	}
	af = y
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint16)(unsafe.Add(a, uint32(k+af<<1))) = uint16(ag)
	q = ag
f:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < at {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = at + 1
q:
	*(*int32)(unsafe.Add(a, uint32(int32(int64(b)+int64(int32(1)<<(uint(br)%32)))+q<<3+20))) = l2
	au = b + 12
	bs = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bs + -1
	av = b + 16
	bt = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bt + 1
	l = q
e:
	if l != -1 {
		goto r
	}
k:
	if d != 0 {
		goto s
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if ax < aw {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 1
t:
	bu = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bv = *(*int32)(unsafe.Add(a, uint32(b+12)))
	r = bu + bv
	if r == 0 {
		F = aw
		goto g
	}
	ay = 3
	az = r & ay
	aA = 0
	if uint32(r+-1) < uint32(ay) {
		aE = aA
		aF = aA
		goto u
	}
	aB = 0
	aC = aB
	n = l1 + 16
	aD = aB
v:
	bw = *(*int32)(unsafe.Add(a, uint32(n+-12)))
	s = 0
	bx = *(*int32)(unsafe.Add(a, uint32(n+-8)))
	by = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	C = aC + base.B2i32(bw != s) + base.B2i32(bx != s) + base.B2i32(by != s) + base.B2i32(bz != s)
	D = aD + 4
	if r&-4 != D {
		aC = C
		n = n + 16
		aD = D
		goto v
	}
	if az == 0 {
		F = C
		goto g
	}
	aE = C
	aF = D
u:
	aG = aE
	E = aF<<2 + l1 + 4
	aH = az
w:
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	aI = aG + base.B2i32(bA != 0)
	aJ = aH + -1
	if aJ != 0 {
		aG = aI
		E = E + 4
		aH = aJ
		goto w
	}
	F = aI
g:
	bB = 0
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	if u == bB {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33]))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34]))) = bD + -1
	Fn2386(m, u)
	a = m.M
	g = u
y:
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+3836)))
	aN = aM + 4
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	G = g + -8
	*(*int32)(unsafe.Add(a, uint32(aO))) = G
	aP = g + -4
	bE = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO | bE&3
	*(*int32)(unsafe.Add(a, uint32(g+28))) = l1
	*(*int32)(unsafe.Add(a, uint32(g+24))) = b
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = F
	aQ = aL + 3824
	bF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bF + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	*(*int32)(unsafe.Add(a, uint32(aN))) = G
	h = g
z:
	if h != 0 {
		goto A
	}
	c = -1
a:
	m.G0 = o + 16
	return c
r:
	aU = l1 + 4
	I = aU + l<<2
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	if l3|i != 0 {
		goto B
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[35]))
	bM = Fn4454(m, bL, 17029700, o)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, _consts[35]))
	bO = Fn4474(m, bN)
	a = m.M
	if bO == bK {
		goto b
	}
	bP = 0
	f = Fn4477(m)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, _consts[35]))
	bR = Fn4470(m, f, bQ)
	a = m.M
	if bR == bP {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if bS != 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if bT != 0 {
		goto c
	}
	bU = Fn2355(m, f, 19717060, l2)
	a = m.M
	if bU != 0 {
		goto C
	}
	bV = Fn2355(m, f, 19717656, l0)
	a = m.M
	if bV == 0 {
		goto c
	}
C:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
D:
	c = -1
	goto a
m:
	A = b + 20
	bp = int32(*(*int8)(unsafe.Add(a, uint32(A+e))))
	if bp < 0 {
		ar = e
		goto E
	}
	an = j
	ao = e
F:
	ap = 5
	aq = int32(uint32(an) >> (uint(ap) % 32))
	B = (aq + ao*ap + 1) & p
	bq = int32(*(*int8)(unsafe.Add(a, uint32(A+B))))
	if 0 <= bq {
		an = aq
		ao = B
		goto F
	}
	ar = B
E:
	as = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint8)(unsafe.Add(a, uint32(A+ar))) = uint8(as)
	q = as
	goto f
n:
	bn = *(*int32)(unsafe.Add(a, uint32(k+e<<2)))
	if bn < 0 {
		al = e
		goto G
	}
	ah = j
	ai = e
H:
	aj = 5
	ak = int32(uint32(ah) >> (uint(aj) % 32))
	z = (ak + ai*aj + 1) & p
	bo = *(*int32)(unsafe.Add(a, uint32(k+z<<2)))
	if 0 <= bo {
		ah = ak
		ai = z
		goto H
	}
	al = z
G:
	am = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(k+al<<2))) = am
	q = am
	goto f
s:
	bH = Fn2058(m, d, l2, l3)
	a = m.M
	c = bH
	goto a
A:
	aR = -1
	bG = Fn2058(m, h, l2, l3)
	a = m.M
	if aR < bG {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		c = aR
		goto a
	}
	H = -1
	aT = aS + H
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		c = H
		goto a
	}
	Fn2323(m, h)
	a = m.M
	c = H
	goto a
x:
	aK = Fn4588(m, 19611248)
	a = m.M
	if aK != 0 {
		g = aK
		goto y
	}
	Fn1928(m, b)
	a = m.M
	h = 0
	goto z
I:
	*(*int32)(unsafe.Add(a, uint32(U))) = h
	c = 0
	goto a
B:
	if d == 0 {
		goto h
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if aX == 0 {
		goto h
	}
	if l3 != 0 {
		goto J
	}
	aY = 2
K:
	if i != 0 {
		goto L
	}
	aZ = 0
M:
	Fn1942(m, aX, aZ, d, l2, l3)
	a = m.M
h:
	if l3 == 0 {
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < a0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = a0 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(I))) = l3
	if i == 0 {
		goto d
	}
i:
	T = 0
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		c = T
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		c = T
		goto a
	}
	Fn2323(m, i)
	a = m.M
	c = T
	goto a
b:
	goto D
c:
	Fn4456(m, f)
	a = m.M
	goto b
J:
	aY = 1
	goto K
L:
	aZ = aY
	goto M
P:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	v = a1
Q:
	w = v + 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+K<<2+v+4))))
	if l != bZ {
		v = w
		goto Q
	}
	N = v + 0
	O = L + -1
	if O <= N {
		goto j
	}
	a6 = L - w
	if a6&3 == 0 {
		R = N
		goto R
	}
	P = 0
S:
	a7 = l1 + K<<2 + w + P
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+4))))
	*(*uint8)(unsafe.Add(a, uint32(a7+3))) = uint8(b0)
	Q = P + 1
	if (N^-1+L)&3 != Q {
		P = Q
		goto S
	}
	R = w + Q + -1
R:
	if uint32(a6+-1) < 3 {
		goto j
	}
	S = l1 + K<<2
	a8 = O
T:
	a9 = S + R
	ba = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(a9+5)))
	*(*int32)(unsafe.Add(a, uint32(a9+ba))) = b1
	bb = a8 + -4
	if R != bb {
		S = S + ba
		a8 = bb
		goto T
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(O)
	if d == 0 {
		goto i
	}
	bc = d + 8
	b2 = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = b2 + -1
	goto i
d:
	a2 = 1
	a3 = l1 + a2
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	bW = a4 + a2
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(bW)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(a4+(aU+bX<<2)))) = uint8(l)
	J = 0
	if d == J {
		c = J
		goto a
	}
	a5 = d + 8
	bY = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = bY + 1
	c = J
	goto a
N:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if i != 0 {
		goto P
	}
	goto d
	goto d
}
func Fn2066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, y, p, af, ag, i, z, A, ah, q, ai, j, B, k, C int32
	var D, E, aj, c, ak, r, F, d, G, H, I, al, s, J, f, K int32
	var l, n, L, o, am, N, an, O, ao, t, ap, P, Q, R, u, v int32
	var S, aq, T, U, ar, as, w, V, W, X, Y, x, Z, aa, ab, g int32
	var ac, ad, ae, e, at, au int32
	_ = au
	h = l0 + -12
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	y = 4
	p = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p+84))))
	if af&y == 0 {
		goto i
	}
	if b != 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p+16)))
	i = l0 + ag
	if l1 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	A = i + 3
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ah != 0 {
		goto k
	}
	return 0
l:
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	au = Fn1228(m, at)
	a = m.M
	return -1
a:
	return e
e:
	Fn2323(m, b)
	a = m.M
	e = ae
	goto a
i:
	if l1 == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ab {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab + 1
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	g = 0
	if b == g {
		e = g
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		e = g
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		e = g
		goto a
	}
	ae = g
	goto e
j:
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if c != l0+ak {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	F = r << 2
	d = Fn2579(m, F+(r+3)&508+4)
	a = m.M
	if d == 0 {
		goto l
	}
	G = 1
	H = d + G
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(I)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(r)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+G))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(al)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if s == I {
		goto m
	}
	J = 4
	base.MemoryCopy(m, d+F+J, c+s<<2+J, s)
m:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f == 0 {
		goto g
	}
	K = f & 3
	if uint32(f) < 4 {
		Q = 0
		goto n
	}
	l = 0
o:
	n = d + l
	L = 4
	o = c + l
	am = *(*int32)(unsafe.Add(a, uint32(o+L)))
	*(*int32)(unsafe.Add(a, uint32(n+L))) = am
	N = 8
	an = *(*int32)(unsafe.Add(a, uint32(o+N)))
	*(*int32)(unsafe.Add(a, uint32(n+N))) = an
	O = 12
	ao = *(*int32)(unsafe.Add(a, uint32(o+O)))
	*(*int32)(unsafe.Add(a, uint32(n+O))) = ao
	t = 16
	ap = *(*int32)(unsafe.Add(a, uint32(o+t)))
	*(*int32)(unsafe.Add(a, uint32(n+t))) = ap
	P = l + t
	if f<<2&1008 != P {
		l = P
		goto o
	}
	if K == 0 {
		goto g
	}
	Q = f & 252
n:
	R = Q<<2 + 4
	u = c + R
	v = d + R
	S = K
p:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	T = 4
	U = S + -1
	if U != 0 {
		u = u + T
		v = v + T
		S = U
		goto p
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = d
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	w = l0 + as
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(w+3))) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if W == V {
		goto b
	}
	X = W << 2
	if X == 0 {
		goto b
	}
	base.MemoryFill(m, w+4, int32(0), X)
b:
	if l1 == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y + 1
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	x = 0
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		e = x
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa == 0 {
		ae = x
		goto e
	}
	e = x
	goto a
k:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(q)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ai == q {
		e = q
		goto a
	}
	j = i + 4
	B = 0
q:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	if D != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
c:
	E = B + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(E) < uint32(aj) {
		j = j + 4
		B = E
		goto q
	}
	return 0
}
func Fn2162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, da, db, dc, P, Q, dd, de, aU, aV, o, aW, aX, b, aY int32
	var df, aZ, a0, a1, a2, a3, R, a4, dg, a5, S, a6, a7, dh, di, dj int32
	var dk, dl, dm, a8, a9, dn, f, ba, bb, bc, bd, be, t, u, v, do int32
	var T, dp, bf, dq, bg, dr, U, bh, bi, bj, V, W, ds, bk, bl, X int32
	var bm, bn, bo, bp, w, x, y, dt, Y, du, bq, dv, br, dw, Z, bs int32
	var bt, bu, aa, ab, dx, bv, bw, bx, dy, dz, dA, dB, by, dC, dD, bz int32
	var bA, dE, dF, z, p, dG, A, bB, bC, bD, dH, dI, ac, bE, B, C int32
	var bF, dJ, dK, bG, bH, bI, dL, bJ, ad, D, bK, bL, bM, E, bN, F int32
	var G, dM, ae, dN, bO, dO, bP, dP, af, bQ, bR, ag, ah, bS, dQ, bT int32
	var bU, dR, dS, dT, dU, dV, dW, H, dX, I, dY, bV, ai, dZ, bW, d0 int32
	var aj, ak, al, bX, bY, d1, bZ, b0, d2, i, b1, b2, b3, b4, b5, j int32
	var b6, b7, d3, J, b8, d4, d5, d6, am, an, b9, ca, ao, cb, cc, d7 int32
	var cd, ce, cf, d8, d9, ap, aq, ar, cg, ch, ea, ci, cj, K, eb, as int32
	var q, ck, cl, cm, at, au, av, cn, co, ec, cp, cq, aw, ax, cr, ay int32
	var az, cs, ed, ct, cu, d, g, aA, aB, ee, L, ef, cv, aC, eg, cw int32
	var eh, aD, aE, aF, cx, cy, ei, cz, cA, ej, k, cB, cC, cD, cE, cF int32
	var l, cG, cH, ek, N, cI, el, em, en, aG, aH, cJ, cK, aI, cL, cM int32
	var eo, cN, cO, cP, ep, eq, aJ, aK, aL, cQ, cR, er, cS, cT, O, es int32
	var aM, r, cU, cV, cW, aN, aO, aP, cX, cY, et, cZ, c0, aQ, aR, c1 int32
	var aS, aT, c2, eu, c3, c4, e, h, c5, s, ev, c6, c7, c8, c9, ew int32
	if l1 != 0 {
		goto k
	}
	c = l0 + 16
l:
	n = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if !(n < 65) {
		da = 0
		db = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, db, 16981787)
		a = m.M
		return da
	}
	dc = 19617476
	P = n * 3
	if -1 < P {
		goto m
	}
	Fn4503(m, 16938269, 2056)
	a = m.M
	b = 0
n:
	if b != 0 {
		goto o
	}
	return 0
k:
	c = l1
	goto l
o:
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	aY = 12
	*(*int64)(unsafe.Add(a, uint32(b+aY))) = -4294967296
	df = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[12]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+3836)))
	a1 = 4
	a2 = a0 + a1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	R = b + -8
	*(*int32)(unsafe.Add(a, uint32(a3))) = R
	a4 = b + -4
	dg = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = 3
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 | dg&a5
	*(*int32)(unsafe.Add(a, uint32(b+72))) = df
	S = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+56))) = S
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	a6 = b + 64
	*(*int32)(unsafe.Add(a, uint32(a6))) = S + n<<(uint(a5)%32)
	*(*int32)(unsafe.Add(a, uint32(b+60))) = S + n<<2
	a7 = aZ + 3824
	dh = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dh + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = a0
	*(*int32)(unsafe.Add(a, uint32(a2))) = R
	di = *(*int32)(unsafe.Add(a, uint32(c+a1)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = di
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(c+aY)))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = dm
	a8 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if a8 != 0 {
		goto p
	}
	a9 = 16974846
q:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = a9
	dn = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = dn
	f = *(*int32)(unsafe.Add(a, uint32(c+20)))
	switch f {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	if f < 1 {
		goto t
	}
	ba = f & 3
	bb = *(*int32)(unsafe.Add(a, uint32(b+56)))
	bc = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if uint32(f) < 4 {
		bh = 0
		goto u
	}
	bd = 0
	be = bd
	t = bd
v:
	u = bb + t
	v = bc + t
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = do
	T = 4
	dp = *(*int32)(unsafe.Add(a, uint32(v+T)))
	*(*int32)(unsafe.Add(a, uint32(u+T))) = dp
	bf = 8
	dq = *(*int32)(unsafe.Add(a, uint32(v+bf)))
	*(*int32)(unsafe.Add(a, uint32(u+bf))) = dq
	bg = 12
	dr = *(*int32)(unsafe.Add(a, uint32(v+bg)))
	*(*int32)(unsafe.Add(a, uint32(u+bg))) = dr
	U = be + T
	if f&2147483644 != U {
		be = U
		t = t + 16
		goto v
	}
	if ba == 0 {
		goto w
	}
	bh = U
u:
	bi = bh << 2
	bj = ba
	V = bc + bi
	W = bb + bi
x:
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ds
	bk = 4
	bl = bj + -1
	if bl != 0 {
		bj = bl
		V = V + bk
		W = W + bk
		goto x
	}
w:
	X = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if X == 0 {
		goto h
	}
	bm = f & 3
	bn = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if uint32(f) < 4 {
		bs = 0
		goto y
	}
	bo = 0
	bp = bo
	w = bo
z:
	x = bn + w
	y = X + w
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	Y = 4
	du = *(*int32)(unsafe.Add(a, uint32(y+Y)))
	*(*int32)(unsafe.Add(a, uint32(x+Y))) = du
	bq = 8
	dv = *(*int32)(unsafe.Add(a, uint32(y+bq)))
	*(*int32)(unsafe.Add(a, uint32(x+bq))) = dv
	br = 12
	dw = *(*int32)(unsafe.Add(a, uint32(y+br)))
	*(*int32)(unsafe.Add(a, uint32(x+br))) = dw
	Z = bp + Y
	if f&2147483644 != Z {
		bp = Z
		w = w + 16
		goto z
	}
	if bm == 0 {
		goto c
	}
	bs = Z
y:
	bt = bs << 2
	bu = bm
	aa = X + bt
	ab = bn + bt
A:
	dx = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = dx
	bv = 4
	bw = bu + -1
	if bw != 0 {
		bu = bw
		aa = aa + bv
		ab = ab + bv
		goto A
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if ad == 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if D < 1 {
		goto f
	}
	bK = D & 3
	bL = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if uint32(D) < 4 {
		bQ = 0
		goto C
	}
	bM = 0
	E = bM
	bN = bM
D:
	F = bL + E
	G = ad + E
	dM = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = dM
	ae = 4
	dN = *(*int32)(unsafe.Add(a, uint32(G+ae)))
	*(*int32)(unsafe.Add(a, uint32(F+ae))) = dN
	bO = 8
	dO = *(*int32)(unsafe.Add(a, uint32(G+bO)))
	*(*int32)(unsafe.Add(a, uint32(F+bO))) = dO
	bP = 12
	dP = *(*int32)(unsafe.Add(a, uint32(G+bP)))
	*(*int32)(unsafe.Add(a, uint32(F+bP))) = dP
	af = bN + ae
	if D&2147483644 != af {
		E = E + 16
		bN = af
		goto D
	}
	if bK == 0 {
		goto f
	}
	bQ = af
C:
	bR = bQ << 2
	ag = ad + bR
	ah = bL + bR
	bS = bK
E:
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = dQ
	bT = 4
	bU = bS + -1
	if bU != 0 {
		ag = ag + bT
		ah = ah + bT
		bS = bU
		goto E
	}
f:
	dR = *(*int32)(unsafe.Add(a, uint32(b+48)))
	switch dR {
	case 0:
		s = 14
		goto g
	case 1:
		goto F
	default:
	}
	H = 0
	dX = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if dX != 0 {
		d = H
		goto a
	}
	switch int32(2) {
	case 0:
		goto G
	default:
		d = H
	case 2:
		goto H
	case 5:
		goto I
	}
a:
	g = d
d:
	if g != 0 {
		goto J
	}
	aA = H
K:
	aB = 0
	ee = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if ee != 0 {
		e = aB
		goto b
	}
	switch int32(5) {
	case 0:
		goto L
	default:
		e = aB
	case 2:
		goto M
	case 5:
		goto N
	}
b:
	h = e
e:
	if h != 0 {
		goto O
	}
	c5 = aA
P:
	s = c5
g:
	ev = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if ev != 0 {
		goto Q
	}
	c6 = s
R:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c7 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c7 + 1
S:
	c8 = 12
	*(*int32)(unsafe.Add(a, uint32(b+c8))) = l0
	c9 = l0 + c8
	ew = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ew + 1
	return b
m:
	Q = 0
	dd = *(*int32)(unsafe.Add(a, _consts[36]))
	de = *(*int32)(unsafe.Add(a, _consts[37]))
	aU = 3
	aV = *(*int32)(unsafe.Add(a, _consts[38]))
	o = Fn4589(m, (dd+de*P+aU)&-4, (int32(uint32(aV)>>14)&1+base.B2i32(aV&24 != Q))<<(uint(aU)%32))
	a = m.M
	if o == Q {
		aX = Q
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = dc
	aW = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < aW {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = aW + 1
U:
	Fn2386(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = P
	aX = o
T:
	b = aX
	goto n
p:
	a9 = a8
	goto q
h:
	z = *(*int32)(unsafe.Add(a, uint32(b+60)))
	p = *(*int32)(unsafe.Add(a, uint32(b+48)))
	dG = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(z+p<<2+-4))) = dG
	A = p + -2
	if A < 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if p&1 != 0 {
		ac = A
		goto V
	}
	bC = 2
	bD = p<<(uint(bC)%32) + -4
	dH = *(*int32)(unsafe.Add(a, uint32(bB+bD)))
	dI = *(*int32)(unsafe.Add(a, uint32(z+bD)))
	*(*int32)(unsafe.Add(a, uint32(z+A<<(uint(bC)%32)))) = dH * dI
	ac = p + -3
V:
	if A == 0 {
		goto c
	}
	bE = ac << 2
	B = bB + bE
	C = bE + z + 4
	bF = ac + 1
W:
	dJ = *(*int32)(unsafe.Add(a, uint32(B+4)))
	dK = *(*int32)(unsafe.Add(a, uint32(C)))
	bG = dJ * dK
	*(*int32)(unsafe.Add(a, uint32(C+-4))) = bG
	bH = -8
	bI = C + bH
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dL * bG
	bJ = bF + -2
	if bJ != 0 {
		B = B + bH
		C = bI
		bF = bJ
		goto W
	}
	goto c
t:
	dF = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if dF != 0 {
		goto c
	}
	goto h
s:
	bx = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bx == 0 {
		goto X
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dy
Y:
	dC = *(*int32)(unsafe.Add(a, uint32(b+56)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = by
	dD = *(*int32)(unsafe.Add(a, uint32(b+60)))
	bz = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if bz != 0 {
		goto Z
	}
	bA = c + 12
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	goto c
r:
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 0
	goto c
X:
	dz = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dB = base.I32_div_s(dz, dA)
	by = dB
	goto Y
Z:
	bA = bz
	goto aa
B:
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	goto f
F:
	dS = *(*int32)(unsafe.Add(a, uint32(b+56)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if dT == 1 {
		goto ab
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b+60)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if dV != dW {
		s = 0
		goto g
	}
ab:
	s = 6
	goto g
G:
	K = 1
	eb = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if eb == 0 {
		d = K
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if as == 0 {
		d = K
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if q+-1 < 0 {
		d = K
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b+56)))
	cl = q<<2 + -4
	cm = *(*int32)(unsafe.Add(a, uint32(b+40)))
	at = cm
	au = ck + cl
	av = as + cl
	cn = q
ac:
	co = *(*int32)(unsafe.Add(a, uint32(au)))
	if co < 2 {
		goto ad
	}
	ec = *(*int32)(unsafe.Add(a, uint32(av)))
	if ec != at {
		goto ae
	}
ad:
	cp = -4
	cq = cn + -1
	if 0 < cq {
		at = co * at
		au = au + cp
		av = av + cp
		cn = cq
		goto ac
	}
	d = K
	goto a
I:
	d2 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if d2 != 0 {
		goto af
	}
	g = 1
	goto d
H:
	I = 1
	dY = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if dY == 0 {
		d = I
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if bV == 0 {
		d = I
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if ai+-1 < 0 {
		d = I
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b+56)))
	bW = ai<<2 + -4
	d0 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aj = d0
	ak = dZ + bW
	al = bV + bW
	bX = ai
ag:
	bY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bY < 2 {
		goto ah
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if d1 != aj {
		g = 0
		goto d
	}
ah:
	bZ = -4
	b0 = bX + -1
	if 0 < b0 {
		aj = bY * aj
		ak = ak + bZ
		al = al + bZ
		bX = b0
		goto ag
	}
	d = I
	goto a
af:
	i = *(*int32)(unsafe.Add(a, uint32(b+48)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if b1 != 0 {
		goto ai
	}
	if i < 2 {
		d = 1
		goto a
	}
	b2 = i & 3
	b3 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	b4 = 0
	if uint32(i) < 4 {
		b9 = b4
		ca = b4
		goto aj
	}
	b5 = 0
	j = b3
	b6 = b5
	b7 = b5
ak:
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	J = 1
	b8 = 4
	d4 = *(*int32)(unsafe.Add(a, uint32(j+b8)))
	d5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	d6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	am = b6 + base.B2i32(J < d3) + base.B2i32(J < d4) + base.B2i32(J < d5) + base.B2i32(J < d6)
	an = b7 + b8
	if i&2147483644 != an {
		j = j + 16
		b6 = am
		b7 = an
		goto ak
	}
	if b2 == 0 {
		cf = am
		goto al
	}
	b9 = am
	ca = an
aj:
	ao = b3 + ca<<2
	cb = b2
	cc = b9
am:
	d7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	cd = cc + base.B2i32(1 < d7)
	ce = cb + -1
	if ce != 0 {
		ao = ao + 4
		cb = ce
		cc = cd
		goto am
	}
	cf = cd
al:
	g = base.B2i32(cf < 2)
	goto d
ai:
	if !(1 <= i) {
		g = 1
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	d9 = *(*int32)(unsafe.Add(a, uint32(b+40)))
	ap = d9
	aq = d8
	ar = b1
	cg = i
an:
	ch = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ch < 2 {
		goto ao
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ar)))
	if ea != ap {
		d = H
		goto a
	}
ao:
	ci = 4
	cj = cg + -1
	if cj != 0 {
		ap = ch * ap
		aq = aq + ci
		ar = ar + ci
		cg = cj
		goto an
	}
	g = 1
	goto d
ae:
	aw = 1
	if q < aw {
		d = aw
		goto a
	}
	ax = as
	cr = q
	ay = ck
	az = cm
ap:
	cs = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cs < 2 {
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ed == az {
		goto i
	}
	g = 0
	goto d
aq:
	d = aw
	goto a
i:
	ct = 4
	cu = cr + -1
	if cu != 0 {
		ax = ax + ct
		cr = cu
		ay = ay + ct
		az = cs * az
		goto ap
	}
	goto aq
J:
	aA = 2
	goto K
L:
	O = 1
	es = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if es == 0 {
		e = O
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if aM == 0 {
		e = O
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if r+-1 < 0 {
		e = O
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b+56)))
	cV = r<<2 + -4
	cW = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aN = cW
	aO = cU + cV
	aP = aM + cV
	cX = r
ar:
	cY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cY < 2 {
		goto as
	}
	et = *(*int32)(unsafe.Add(a, uint32(aP)))
	if et != aN {
		goto at
	}
as:
	cZ = -4
	c0 = cX + -1
	if 0 < c0 {
		aN = cY * aN
		aO = aO + cZ
		aP = aP + cZ
		cX = c0
		goto ar
	}
	e = O
	goto b
N:
	ej = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if ej != 0 {
		goto au
	}
	h = 1
	goto e
M:
	L = 1
	ef = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if ef == 0 {
		e = L
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if cv == 0 {
		e = L
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if aC+-1 < 0 {
		e = L
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b+56)))
	cw = aC<<2 + -4
	eh = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aD = eh
	aE = eg + cw
	aF = cv + cw
	cx = aC
av:
	cy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cy < 2 {
		goto aw
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aF)))
	if ei != aD {
		h = 0
		goto e
	}
aw:
	cz = -4
	cA = cx + -1
	if 0 < cA {
		aD = cy * aD
		aE = aE + cz
		aF = aF + cz
		cx = cA
		goto av
	}
	e = L
	goto b
au:
	k = *(*int32)(unsafe.Add(a, uint32(b+48)))
	cB = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if cB != 0 {
		goto ax
	}
	if k < 2 {
		e = 1
		goto b
	}
	cC = k & 3
	cD = *(*int32)(unsafe.Add(a, uint32(b+56)))
	cE = 0
	if uint32(k) < 4 {
		cJ = cE
		cK = cE
		goto ay
	}
	cF = 0
	l = cD
	cG = cF
	cH = cF
az:
	ek = *(*int32)(unsafe.Add(a, uint32(l)))
	N = 1
	cI = 4
	el = *(*int32)(unsafe.Add(a, uint32(l+cI)))
	em = *(*int32)(unsafe.Add(a, uint32(l+8)))
	en = *(*int32)(unsafe.Add(a, uint32(l+12)))
	aG = cG + base.B2i32(N < ek) + base.B2i32(N < el) + base.B2i32(N < em) + base.B2i32(N < en)
	aH = cH + cI
	if k&2147483644 != aH {
		l = l + 16
		cG = aG
		cH = aH
		goto az
	}
	if cC == 0 {
		cP = aG
		goto aA
	}
	cJ = aG
	cK = aH
ay:
	aI = cD + cK<<2
	cL = cC
	cM = cJ
aB:
	eo = *(*int32)(unsafe.Add(a, uint32(aI)))
	cN = cM + base.B2i32(1 < eo)
	cO = cL + -1
	if cO != 0 {
		aI = aI + 4
		cL = cO
		cM = cN
		goto aB
	}
	cP = cN
aA:
	h = base.B2i32(cP < 2)
	goto e
ax:
	if !(1 <= k) {
		h = 1
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b+56)))
	eq = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aJ = eq
	aK = ep
	aL = cB
	cQ = k
aC:
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cR < 2 {
		goto aD
	}
	er = *(*int32)(unsafe.Add(a, uint32(aL)))
	if er != aJ {
		e = aB
		goto b
	}
aD:
	cS = 4
	cT = cQ + -1
	if cT != 0 {
		aJ = cR * aJ
		aK = aK + cS
		aL = aL + cS
		cQ = cT
		goto aC
	}
	h = 1
	goto e
at:
	aQ = 1
	if r < aQ {
		e = aQ
		goto b
	}
	aR = aM
	c1 = r
	aS = cU
	aT = cW
aE:
	c2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if c2 < 2 {
		goto j
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if eu == aT {
		goto j
	}
	h = 0
	goto e
aF:
	e = aQ
	goto b
j:
	c3 = 4
	c4 = c1 + -1
	if c4 != 0 {
		aR = aR + c3
		c1 = c4
		aS = aS + c3
		aT = c2 * aT
		goto aE
	}
	goto aF
O:
	c5 = aA | 4
	goto P
Q:
	c6 = s&9 | 16
	goto R
}
func Fn2697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, r, z, am, an, ao, ap, A, B, C, D, s, E, t, aq, F int32
	var f, ar, G, as, at, j, H, I, J, k, g, K, d, u, au, L int32
	var l, v, N, n, o, O, av, P, aw, Q, w, R, S, ax, ay, T int32
	var U, x, p, h, V, y, W, X, az, q, Y, c, Z, aA, aa, aB int32
	var ab, aC, ac, aD, ad, aE, ae, aF, af, aG, ag, aH, ah, aI, ai, aj int32
	var ak, al, aJ, b, e int32
	i = 0
	if l1 == l0 {
		e = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if r == 0 {
		e = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if (z+r)*5 < am*3 {
		A = z
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ao = Fn2658(m, l0, (an+r)<<1)
	a = m.M
	if ao == 0 {
		goto h
	}
	return -1
b:
	return e
d:
	if A == 0 {
		goto i
	}
	B = 0
	C = l1 + 16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D < B {
		e = B
		goto b
	}
	s = 4
	E = 0
	t = D
j:
	aq = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	F = aq + s
	f = *(*int32)(unsafe.Add(a, uint32(F+-4)))
	if f == 0 {
		j = t
		goto c
	}
	if f == 19635428 {
		j = t
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
k:
	as = Fn2657(m, l0, f, ar)
	a = m.M
	if as == 0 {
		goto l
	}
	return -1
h:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = ap
	goto d
e:
	e = 0
	goto b
i:
	I = 20
	J = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	K = 16
	d = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	u = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	if d != u {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if au != g {
		goto f
	}
	L = 0
	if d < L {
		T = g
		U = g
		goto m
	}
	l = J
	v = d
	N = L
	n = k
n:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		w = v
		goto o
	}
	O = 4
	av = *(*int32)(unsafe.Add(a, uint32(l+O)))
	*(*int32)(unsafe.Add(a, uint32(n+O))) = av
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		Q = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	Q = aw
p:
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	w = Q
o:
	R = 8
	S = N + 1
	if S <= w {
		l = l + R
		v = w
		N = S
		n = n + R
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ay = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	T = ax
	U = ay
m:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = T
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U
	goto e
c:
	H = E + 1
	if H <= j {
		s = s + 8
		E = H
		t = j
		goto j
	}
	goto e
l:
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	j = at
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	if 2147483646 < uint32(u) {
		e = i
		goto b
	}
	x = u + 1
	p = J
q:
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	if h == 0 {
		goto g
	}
	if h == 19635428 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
r:
	y = *(*int32)(unsafe.Add(a, uint32(p+4)))
	W = y & d
	X = k + W<<3
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if az == 0 {
		b = X
		goto a
	}
	q = W
	Y = y
s:
	if uint32(d) < uint32(q+9) {
		goto t
	}
	c = k + q<<3
	Z = c + 8
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aA == 0 {
		b = Z
		goto a
	}
	aa = c + 16
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aB == 0 {
		b = aa
		goto a
	}
	ab = c + 24
	aC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aC == 0 {
		b = ab
		goto a
	}
	ac = c + 32
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aD == 0 {
		b = ac
		goto a
	}
	ad = c + 40
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aE == 0 {
		b = ad
		goto a
	}
	ae = c + 48
	aF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aF == 0 {
		b = ae
		goto a
	}
	af = c + 56
	aG = *(*int32)(unsafe.Add(a, uint32(af)))
	if aG == 0 {
		b = af
		goto a
	}
	ag = c + 64
	aH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aH == 0 {
		b = ag
		goto a
	}
	ah = c + 72
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aI == 0 {
		b = ah
		goto a
	}
t:
	ai = 5
	aj = int32(uint32(Y) >> (uint(ai) % 32))
	ak = (q*ai + aj + 1) & d
	al = k + ak<<3
	aJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if aJ != 0 {
		q = ak
		Y = aj
		goto s
	}
	b = al
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = y
g:
	if 1 < x {
		x = x + -1
		p = p + 8
		goto q
	}
	e = i
	goto b
}
func Fn2992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, al, am, y, an, ao, ap, aq, ar, as, z, e, A, at, B int32
	var au, av, aw, ax, p, q, C, D, r, E, ay, F, i, s, G, az int32
	var H, I, aA, aB, t, aC, aD, aE, aF, f, aG, aH, j, k, aI, aJ int32
	var J, K, u, g, L, N, l, O, P, n, aK, aL, v, Q, R, S int32
	var T, U, V, w, W, aM, X, aN, Y, d, Z, aO, aa, x, ab, ac int32
	var h, aP, o, ad, ae, af, ag, ah, ai, aj, aQ, aR, aS, c int32
	_, _, _, _, _, _ = ao, as, ax, aB, aF, aS
	ak = m.G0
	b = ak - 80
	m.G0 = b
	if l0 == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	am = *(*int32)(unsafe.Add(a, uint32(al+84)))
	if am < 0 {
		goto l
	}
k:
	y = 0
	an = *(*int32)(unsafe.Add(a, _consts[17]))
	ao = Fn4454(m, an, 17028148, y)
	a = m.M
	c = y
a:
	m.G0 = b + 80
	return c
l:
	if !(0 < l2) {
		ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = ap
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[9]))
		as = Fn4454(m, ar, 16804295, b)
		a = m.M
		c = aq
		goto a
	}
	z = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	at = *(*int32)(unsafe.Add(a, uint32(A+84)))
	if !(at < z) {
		B = 12
		au = *(*int32)(unsafe.Add(a, uint32(A+B)))
		av = *(*int32)(unsafe.Add(a, uint32(l0+B)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
		aw = *(*int32)(unsafe.Add(a, _consts[9]))
		ax = Fn4454(m, aw, 17007991, b+16)
		a = m.M
		c = z
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if p != 0 {
		goto m
	}
	q = e
n:
	if q == l0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if C != 0 {
		q = C
		goto n
	}
	if l0 == 19638760 {
		goto b
	}
c:
	ah = 12
	ai = *(*int32)(unsafe.Add(a, uint32(e+ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[9]))
	aS = Fn4454(m, aR, 16834454, b+64)
	a = m.M
	c = aQ
	goto a
b:
	if e == 0 {
		goto d
	}
	i = e
o:
	s = *(*int32)(unsafe.Add(a, uint32(i+156)))
	if s != 1179 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if G != 0 {
		i = G
		goto o
	}
d:
	f = l2 + -1
	if f != 0 {
		goto q
	}
	d = 19731580
e:
	if d != 0 {
		goto r
	}
	c = 0
	goto a
m:
	D = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if D < 1 {
		goto c
	}
	r = p + 16
	E = D
s:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if ay == l0 {
		goto b
	}
	F = E + -1
	if F == 0 {
		goto c
	}
	r = r + 4
	E = F
	goto s
p:
	az = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	if s == az {
		goto d
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	if s == 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(e+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
		aB = Fn4454(m, I, 16821320, b+32)
		a = m.M
		c = H
		goto a
	}
	t = 12
	aC = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	aD = *(*int32)(unsafe.Add(a, uint32(e+t)))
	aE = *(*int32)(unsafe.Add(a, uint32(i+t)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aF = Fn4454(m, I, 17021159, b+48)
	a = m.M
	c = H
	goto a
r:
	if l3 != 0 {
		goto t
	}
	h = 0
u:
	aP = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	o = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, e, d, h)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	if h == 0 {
		c = o
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		c = o
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		c = o
		goto a
	}
	Fn2323(m, h)
	a = m.M
	c = o
	goto a
q:
	if -1 < f {
		goto v
	}
	Fn4503(m, 16937735, 40)
	a = m.M
g:
	Y = 0
w:
	d = Y
	goto e
h:
	L = 0
	N = f
	l = L
	O = L
x:
	P = 1
	n = *(*int32)(unsafe.Add(a, uint32(l1+4+l)))
	if O&P != 0 {
		v = P
		goto y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+85))))
	v = int32(uint32(aL&64) >> 6)
y:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Q + 1
z:
	*(*int32)(unsafe.Add(a, uint32(g+l+16))) = n
	R = N + -1
	if R != 0 {
		N = R
		l = l + 4
		O = v
		goto x
	}
	if v == 0 {
		Y = g
		goto w
	}
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	w = g + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = w
	W = g + -4
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aM&3
	X = S + 3824
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aN + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	d = g
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	g = u
	goto h
v:
	if 20 < uint32(f) {
		goto A
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	j = aH + f<<3
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if k == aG {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))) = aJ + -1
	Fn2386(m, k)
	a = m.M
	u = k
	goto i
B:
	K = Fn4493(m)
	a = m.M
	if K != 0 {
		g = K
		goto h
	}
	goto g
j:
	J = Fn4590(m, 19637168, f)
	a = m.M
	if J != 0 {
		u = J
		goto i
	}
	goto g
A:
	if 536870907 < uint32(f) {
		goto B
	}
	goto j
t:
	Z = 1
	aO = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aa = Fn1945(m, l3+16, Z, l1+l2<<2, Z, aO)
	a = m.M
	if aa != 0 {
		h = aa
		goto u
	}
	x = 0
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		c = x
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		c = x
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = x
	goto a
}
func Fn3009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, i, B, ab, ac, q, C, D, ad, ae, E, af, F, G, H, ag int32
	var ah, I, ai, aj, ak, J, u, al, d, K, L, am, e, v, j, w int32
	var an, N, ao, ap, O, aq, P, k, f, Q, ar, g, x, l, y, as int32
	var R, at, au, S, av, T, U, r, h, V, n, aw, p, ax, W, o int32
	var ay, az, X, s, aA, aB, z, Y, aC, aD, t, aE, aF, b, c, Z int32
	var aG, aH, aI, aJ, aK, A int32
	_ = aK
	aa = m.G0
	i = aa - 16
	m.G0 = i
	if l3 == 0 {
		goto h
	}
	B = 160
	ab = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	if ab == ac {
		goto i
	}
	b = 17026732
	c = l0
a:
	Z = 12
	aG = *(*int32)(unsafe.Add(a, uint32(c+Z)))
	aH = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	*(*int32)(unsafe.Add(a, uint32(i))) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aG
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	aK = Fn4454(m, aJ, b, i)
	a = m.M
	A = aI
d:
	m.G0 = i + 16
	return A
e:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1+128)))
	if L == K {
		k = K
		f = l1
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	v = L
	w = l1
	e = v
	j = w
j:
	an = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if am != an {
		k = e
		f = j
		goto b
	}
	N = 20
	ao = *(*int32)(unsafe.Add(a, uint32(j+N)))
	ap = *(*int32)(unsafe.Add(a, uint32(e+N)))
	if ao != ap {
		k = e
		f = j
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if O == 1168 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if O != aq {
		k = e
		f = j
		goto b
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if P != 0 {
		v = P
		w = e
		e = v
		j = w
		goto j
	}
	k = 0
	f = e
b:
	Q = *(*int32)(unsafe.Add(a, uint32(d+128)))
	if Q != 0 {
		goto l
	}
	U = d
m:
	r = 0
	h = U
c:
	V = 1
	if f == h {
		A = V
		goto d
	}
	n = 17026680
	if k != r {
		b = n
		c = d
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+144)))
	p = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if aw != p {
		o = p
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h+144)))
	if ax == p {
		goto o
	}
	W = p
p:
	o = W
n:
	ay = *(*int32)(unsafe.Add(a, uint32(f+104)))
	if ay != o {
		s = o
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(h+104)))
	if az == o {
		goto r
	}
	X = o
s:
	s = X
q:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if aA&2 == 0 {
		b = n
		c = d
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h+85))))
	if aB&2 == 0 {
		b = n
		c = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+436)))
	if z == 0 {
		t = s
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h+436)))
	if Y == 0 {
		t = s
		goto f
	}
	aC = Fn2344(m, z, Y, 2)
	a = m.M
	if aC != 1 {
		b = n
		c = d
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z+8)))
	t = aD<<2 + s
f:
	aE = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if t != aE {
		b = n
		c = d
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if t == aF {
		A = V
		goto d
	}
	b = n
	c = d
	goto a
g:
	al = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if al == J {
		d = u
		goto e
	}
	b = 17026680
	c = u
	goto a
i:
	G = 17026680
	H = 84
	ag = *(*int32)(unsafe.Add(a, uint32(l1+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	if (ag^ah)&16412 == 0 {
		goto t
	}
	b = G
	c = l0
	goto a
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	C = 17026680
	D = 84
	ad = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	if (ad^-1)&ae&16412 != 0 {
		b = C
		c = q
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+144)))
	if E == 0 {
		goto u
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	if af != E {
		b = C
		c = q
		goto a
	}
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	if F != 0 {
		J = F
		u = q
		goto g
	}
	d = q
	goto e
t:
	I = 144
	ai = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	if ai != aj {
		b = G
		c = l0
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	J = ak
	u = l0
	goto g
l:
	ar = *(*int32)(unsafe.Add(a, uint32(d+16)))
	x = Q
	y = d
	g = x
	l = y
v:
	as = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if ar != as {
		r = g
		h = l
		goto c
	}
	R = 20
	at = *(*int32)(unsafe.Add(a, uint32(l+R)))
	au = *(*int32)(unsafe.Add(a, uint32(g+R)))
	if at != au {
		r = g
		h = l
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if S == 1168 {
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if S != av {
		r = g
		h = l
		goto c
	}
w:
	T = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if T != 0 {
		x = T
		y = g
		g = x
		l = y
		goto v
	}
	U = g
	goto m
o:
	W = p + 4
	goto p
r:
	X = o + 4
	goto s
}
func Fn3380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, G, c, af, ag, ah, ai, aj, h, H, I, z, f, J, ak, K int32
	var al, i, d, am, an, e, L, A, ao, ap, N, o, j, B, O, p int32
	var aq, k, P, q, ar, r, Q, C, l, R, s, as, S, T, at, au int32
	var b, D, av, aw, U, E, ax, n, t, u, V, W, v, ay, az, aA int32
	var aB, F, X, w, Y, Z, x, aC, aD, aE, y, aa, ab, aF, aG, ac int32
	var ad, aH, g int32
	_, _ = an, aB
	ae = m.G0
	G = 16
	c = ae - G
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+87))))
	if ag&G != 0 {
		goto m
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn3310(m, 16861263)
	a = m.M
	if h == ah {
		goto c
	}
	Fn4458(m, aj, ai, h)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	z = 0
	if l1 == z {
		g = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	g = z
a:
	m.G0 = c + 16
	return g
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	J = 96
	if f&J != J {
		goto n
	}
	if l0 == -20 {
		goto f
	}
	y = f
g:
	if l1 == 0 {
		ac = y
		goto o
	}
	aa = 96
	if y&aa == aa {
		goto p
	}
	ab = 20
q:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ac = aG
o:
	ad = 96
	if ac&ad != ad {
		goto r
	}
	g = l0 + 20
	goto a
f:
	if f&32 == 0 {
		goto s
	}
	if f&64 != 0 {
		goto t
	}
	K = 28
u:
	i = l0 + K
v:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch int32(uint32(f)>>2)&7 + -1 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	if d < 1073741824 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	an = Fn1228(m, am)
	a = m.M
A:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	b = L
b:
	if b == 0 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if D == 0 {
		U = b
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if av == 0 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D+20)))
	E = aw
D:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = ax - E
	t = Fn2579(m, n+1)
	a = m.M
	if t != 0 {
		goto E
	}
	if b == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if u == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	if W != 0 {
		goto d
	}
	Fn2323(m, u)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30])))
	if ay != 0 {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30]))) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31]))) = b
G:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = Fn1228(m, aA)
	a = m.M
B:
	F = 0
	if l1 == F {
		g = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	g = F
	goto a
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ak != 0 {
		y = f
		goto g
	}
	goto f
s:
	al = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i = al
	goto v
t:
	K = 20
	goto u
y:
	au = Fn3360(m, l0, i, d, 1, 0, c+12)
	a = m.M
	b = au
	goto b
w:
	at = Fn3359(m, l0, i, d, 1, 0, c+12)
	a = m.M
	b = at
	goto b
x:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	A = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if A == 0 {
		N = e
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+264)))
	if ao == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(A+20)))
	o = ap
J:
	if 1 <= d {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	b = e
	goto b
z:
	e = Fn774(m, d<<1, 0)
	a = m.M
	if e != 0 {
		goto H
	}
	goto A
j:
	o = N
	goto J
I:
	N = A + 16
	goto j
K:
	if d == 1 {
		l = o
		R = 0
		goto k
	}
	j = o
	B = 0
L:
	O = i + B
	p = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if p < 0 {
		goto M
	}
	k = j + 1
	P = p
N:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(P)
	q = int32(*(*int8)(unsafe.Add(a, uint32(O+1))))
	if -1 < q {
		goto O
	}
	ar = q & 191
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(ar)
	r = k + 2
	Q = int32(uint32(q&192)>>6) | -64
P:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Q)
	C = B + 2
	if d&2147483646 != C {
		j = r
		B = C
		goto L
	}
	if d&1 != 0 {
		l = r
		R = C
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	b = e
	goto b
k:
	s = int32(*(*int8)(unsafe.Add(a, uint32(i+R))))
	if -1 < s {
		goto Q
	}
	as = s & 191
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(as)
	S = int32(uint32(s&192)>>6) | -64
	T = l + 2
R:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	b = e
	goto b
M:
	aq = p & 191
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(aq)
	k = j + 2
	P = int32(uint32(p&192)>>6) | -64
	goto N
O:
	r = k + 1
	Q = q
	goto P
Q:
	S = s
	T = l + 1
	goto R
E:
	if n == 0 {
		goto S
	}
	base.MemoryCopy(m, t, E, n)
S:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(t+n))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = t
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = n
	if b == X {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if w == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	if Z != 0 {
		goto e
	}
	Fn2323(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30])))
	if aC != 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30]))) = 1
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31]))) = b
U:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	y = aE
	goto g
h:
	E = U
	goto D
C:
	U = D + 16
	goto h
i:
	goto G
F:
	Fn2582(m, b)
	a = m.M
	goto i
l:
	goto U
T:
	Fn2582(m, b)
	a = m.M
	goto l
p:
	ab = 8
	goto q
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	g = aH
	goto a
}
func Fn3409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, H, aj, d, I, k, l, J, ak, n, K, L, o, p, N, O int32
	var P, q, Q, R, S, r, al, am, s, T, an, t, ao, ap, u, h int32
	var v, aq, ar, w, U, as, x, at, au, y, z, V, A, av, aw, B int32
	var W, ax, C, ay, az, D, X, Y, Z, E, F, b, G, aA, aB, aa int32
	var aC, c, aD, aE, aF, aG, aH, aI, f, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, ab, aR, e, aS, aT, aU, aV, aW, aX, aY, i, g, aZ, a0, ac int32
	var ad, a1, ae, a2, a3, af, ag, ah, ai, a4, a5 int32
	_, _, _ = aF, aT, aZ
	j = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if j&32 == 0 {
		goto k
	}
	if j&64 != 0 {
		goto l
	}
	H = 28
m:
	d = l2 + H
n:
	if l4 <= l3 {
		goto o
	}
	I = int32(uint32(j)>>2) & 7
	switch I + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	o = 0
	p = d + l3<<2
	N = l4 - l3
r:
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(O) < 65536 {
		goto s
	}
	P = 10
t:
	if uint32(O) < 256 {
		goto u
	}
	q = P
v:
	if q^2147483647 < o {
		goto a
	}
	Q = q + o
	R = N + -1
	if R != 0 {
		o = Q
		p = p + 4
		N = R
		goto r
	}
	S = Q
w:
	r = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if r == 0 {
		s = l0
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if al == 0 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(r+20)))
	s = am
b:
	T = 0
	an = Fn778(m, l0, S)
	a = m.M
	if an < T {
		h = T
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if t == 0 {
		u = l0
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if ao == 0 {
		goto z
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t+20)))
	u = ap
c:
	h = u + (l1 - s)
y:
	if h == 0 {
		ai = h
		goto A
	}
	Y = h
B:
	Z = l4 - l3
	E = d + l3<<1
	F = d + l3<<2
	b = Y
	G = d + l3
C:
	switch I + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(F)))
	aD = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aD)
	if uint32(c) < 65536 {
		e = c
		goto d
	}
	aE = 85
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(aE)
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[40]))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(c)>>28)))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, _consts[40]))
	f = 15
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI+int32(uint32(c)>>24)&f))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, _consts[40]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(c)>>20)&f))))
	*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, _consts[40]))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(c)>>16)&f))))
	*(*uint8)(unsafe.Add(a, uint32(b+5))) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, _consts[40]))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(c)>>12)&f))))
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, _consts[40]))
	ab = 8
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(c)>>(uint(ab)%32))&f))))
	*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(aR)
	i = c
	g = b + ab
e:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[40]))
	ac = 4
	ad = 15
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(i)>>(uint(ac)%32))&ad))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(a1)
	ae = 1
	a2 = *(*int32)(unsafe.Add(a, _consts[40]))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+i&ad))))
	*(*uint8)(unsafe.Add(a, uint32(g+ae))) = uint8(a3)
	af = 2
	ag = g + af
	ah = Z + -1
	if ah != 0 {
		Z = ah
		E = E + af
		F = F + ac
		b = ag
		G = G + ae
		goto C
	}
	ai = ag
A:
	return ai
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	d = aj
	goto n
l:
	H = 20
	goto m
a:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, a5, 16877984)
	a = m.M
	return a4
o:
	V = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if A == V {
		B = l0
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if av == 0 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A+20)))
	B = aw
f:
	W = 0
	ax = Fn778(m, l0, V)
	a = m.M
	if ax < W {
		X = W
		goto G
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if C == 0 {
		D = l0
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if ay == 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(C+20)))
	D = az
g:
	X = D + (l1 - B)
G:
	return X
p:
	if uint32(l3-l4) < 3758096385 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if v == 0 {
		w = l0
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if aq == 0 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v+20)))
	w = ar
h:
	U = 0
	as = Fn778(m, l0, (l4-l3)<<2)
	a = m.M
	if as < U {
		z = U
		goto J
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if x == 0 {
		y = l0
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if at == 0 {
		goto K
	}
	au = *(*int32)(unsafe.Add(a, uint32(x+20)))
	y = au
i:
	z = y + (l1 - w)
J:
	if z != 0 {
		Y = z
		goto B
	}
	return 0
q:
	k = 0
	l = d + l3<<1
	J = l4 - l3
L:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if uint32(ak) < 256 {
		goto M
	}
	n = 6
N:
	if n^2147483647 < k {
		goto a
	}
	K = n + k
	L = J + -1
	if L != 0 {
		k = K
		l = l + 2
		J = L
		goto L
	}
	S = K
	goto w
M:
	n = 4
	goto N
s:
	P = 6
	goto t
u:
	q = 4
	goto v
x:
	s = r + 16
	goto b
z:
	u = t + 16
	goto c
I:
	w = v + 16
	goto h
K:
	y = x + 16
	goto i
F:
	B = A + 16
	goto f
H:
	D = C + 16
	goto g
d:
	if uint32(e) < 256 {
		goto O
	}
	aS = 117
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(aS)
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[40]))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(e)>>12)))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, _consts[40]))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(e)>>8)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(aX)
	i = e
	g = b + 4
	goto e
j:
	aC = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	e = aa
	goto d
E:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	aa = aB
	goto j
D:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aa = aA
	goto j
O:
	aY = 120
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(aY)
	i = e
	g = b + 2
	goto e
}
func Fn3416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, r, A, aX, s, Y, Z, aa, aY, ab, ac, aZ, B, a0, ad, d int32
	var a1, ae, a2, af, t, u, a3, ag, a4, ah, ai, l, aj, a5, a6, C int32
	var a7, D, ak, i, E, a8, a9, F, al, h, ba, e, n, bb, am, an int32
	var o, ao, bc, bd, ap, aq, ar, as, G, be, H, at, au, bf, bg, I int32
	var bh, bi, J, av, aw, b, K, ax, ay, bj, bk, bl, L, bm, az, f int32
	var bn, aA, bo, aB, v, w, bp, aC, bq, aD, aE, p, aF, br, bs, N int32
	var bt, O, aG, j, aH, aI, P, bu, bv, Q, aJ, bw, bx, x, R, by int32
	var aK, g, bz, aL, bA, aM, y, z, bB, aN, bC, aO, aP, q, aQ, bD int32
	var bE, S, bF, T, aR, k, aS, aT, U, bG, bH, V, bI, bJ, W, aU int32
	var aV, X, c int32
	_ = bi
	aW = m.G0
	r = aW - 16
	m.G0 = r
	A = *(*int32)(unsafe.Add(a, uint32(l2+260)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aX != 19647344 {
		goto t
	}
	s = 1
	if 65535 < uint32(l0) {
		c = s
		goto a
	}
	if l0 != 0 {
		goto u
	}
	ac = 0
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = aZ + 1
	if B <= A {
		goto w
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2+260)))
	ad = a0 << 1
	if ad < B {
		goto x
	}
	d = ad
y:
	if -1 < d {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a1, 16984571)
	a = m.M
	i = -1
c:
	if i != 0 {
		c = 2
		goto a
	}
w:
	E = *(*int32)(unsafe.Add(a, uint32(l2+256)))
	if E == 0 {
		F = l2
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2+264)))
	if a8 == 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E+20)))
	F = a9
j:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = al + 1
	*(*uint8)(unsafe.Add(a, uint32(F+al))) = uint8(ac)
	c = 0
a:
	m.G0 = r + 16
	return c
t:
	h = 2
	ba = m.G0
	e = ba - 16
	m.G0 = e
	n = Fn1784(m, l0)
	a = m.M
	if n != 0 {
		goto B
	}
	b = 0
b:
	m.G0 = e + 16
	if b == 0 {
		c = h
		goto a
	}
	if b != 19619644 {
		goto C
	}
	K = 1
	ax = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < ax {
		c = K
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, _consts[42])) = ay
	if ay != 0 {
		c = K
		goto a
	}
	Fn2323(m, 19619644)
	a = m.M
	c = K
	goto a
u:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l0)>>11)+8))))
	if Y == 255 {
		c = s
		goto a
	}
	Z = l1 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+Y<<4+int32(uint32(l0)>>7)&15))))
	if aa == 255 {
		c = s
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aY<<4+aa<<7+l0&127))))
	if ab == 0 {
		c = s
		goto a
	}
	ac = ab
	goto v
x:
	d = B
	goto y
z:
	ae = l2 + 260
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if d <= a2 {
		goto f
	}
	af = 256
	t = l2 + af
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		ag = af
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	ag = a3
D:
	if d <= ag {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2+268)))
	if a4 == 0 {
		l = d
		goto E
	}
	ah = int32(uint32(d) >> 2)
	if uint32(ah^2147483647) < uint32(d) {
		goto F
	}
	ai = ah
G:
	l = ai + d
E:
	aj = *(*int32)(unsafe.Add(a, uint32(l2+264)))
	if u == 0 {
		goto H
	}
	if aj == 0 {
		goto I
	}
	a5 = Fn673(m, u, l)
	a = m.M
	if a5 != 0 {
		i = -1
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(ae))) = d
	i = 0
	goto c
F:
	ai = 0
	goto G
H:
	if aj == 0 {
		goto J
	}
	C = Fn670(m, 0, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	if C != 0 {
		goto K
	}
	i = -1
	goto c
I:
	a6 = Fn816(m, t, l)
	a = m.M
	if a6 == 0 {
		goto f
	}
	i = -1
	goto c
k:
	base.MemoryCopy(m, ak, l2, int32(256))
	goto f
J:
	D = Fn770(m, 0, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	if D != 0 {
		goto L
	}
	i = -1
	goto c
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(C+20)))
	ak = a7
	goto k
L:
	ak = D + 16
	goto k
A:
	F = E + 16
	goto j
B:
	bb = Fn510(m, l1, n, e+12)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto l
	}
	Fn2323(m, n)
	a = m.M
l:
	if bb == 0 {
		b = 19619644
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o != 0 {
		goto M
	}
	ao = 0
	bc = *(*int32)(unsafe.Add(a, _consts[41]))
	bd = Fn4474(m, bc)
	a = m.M
	if bd == ao {
		b = ao
		goto b
	}
	Fn4479(m)
	a = m.M
	b = 19619644
	goto b
M:
	ap = 19619644
	if o == ap {
		b = ap
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+84)))
	if ar&16777216 == 0 {
		goto N
	}
	as = Fn1790(m, o)
	a = m.M
	if uint32(as) < 256 {
		goto O
	}
	G = 0
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, be, 17018504)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < at {
		b = G
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	if au != 0 {
		b = G
		goto b
	}
	Fn2323(m, H)
	a = m.M
	b = G
	goto b
N:
	if ar&134217728 != 0 {
		b = o
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	I = 0
	bh = *(*int32)(unsafe.Add(a, _consts[9]))
	bi = Fn4454(m, bh, 16823712, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < av {
		b = I
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aw
	if aw != 0 {
		b = I
		goto b
	}
	Fn2323(m, J)
	a = m.M
	b = I
	goto b
O:
	*(*uint8)(unsafe.Add(a, uint32(r+15))) = uint8(as)
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = bf
	goto b
C:
	bj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+87))))
	if bk&1 == 0 {
		goto P
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = bl + 1
	if L <= A {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2+260)))
	az = bm << 1
	if az < L {
		goto Q
	}
	f = az
R:
	if -1 < f {
		goto S
	}
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bn, 16984571)
	a = m.M
	j = -1
d:
	if j == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		c = h
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI == 0 {
		X = h
		goto i
	}
	c = h
	goto a
i:
	Fn2323(m, b)
	a = m.M
	c = X
	goto a
n:
	W = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aU {
		c = W
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	if aV != 0 {
		c = W
		goto a
	}
	X = W
	goto i
P:
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = *(*int32)(unsafe.Add(a, uint32(b+8)))
	R = bx + x
	if R <= A {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2+260)))
	aK = by << 1
	if aK < R {
		goto T
	}
	g = aK
U:
	if -1 < g {
		goto V
	}
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bz, 16984571)
	a = m.M
	k = -1
e:
	if k == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		c = h
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT == 0 {
		X = h
		goto i
	}
	c = h
	goto a
m:
	P = *(*int32)(unsafe.Add(a, uint32(l2+256)))
	if P == 0 {
		Q = l2
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2+264)))
	if bu == 0 {
		goto W
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P+20)))
	Q = bv
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aJ + 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+15)))
	*(*uint8)(unsafe.Add(a, uint32(Q+aJ))) = uint8(bw)
	goto n
Q:
	f = L
	goto R
S:
	aA = l2 + 260
	bo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if f <= bo {
		goto g
	}
	aB = 256
	v = l2 + aB
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		aC = aB
		goto X
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w+8)))
	aC = bp
X:
	if f <= aC {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2+268)))
	if bq == 0 {
		p = f
		goto Y
	}
	aD = int32(uint32(f) >> 2)
	if uint32(aD^2147483647) < uint32(f) {
		goto Z
	}
	aE = aD
aa:
	p = aE + f
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(l2+264)))
	if w == 0 {
		goto ab
	}
	if aF == 0 {
		goto ac
	}
	br = Fn673(m, w, p)
	a = m.M
	if br != 0 {
		j = -1
		goto d
	}
g:
	*(*int32)(unsafe.Add(a, uint32(aA))) = f
	j = 0
	goto d
Z:
	aE = 0
	goto aa
ab:
	if aF == 0 {
		goto ad
	}
	N = Fn670(m, 0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	if N != 0 {
		goto ae
	}
	j = -1
	goto d
ac:
	bs = Fn816(m, v, p)
	a = m.M
	if bs == 0 {
		goto g
	}
	j = -1
	goto d
q:
	base.MemoryCopy(m, aG, l2, int32(256))
	goto g
ad:
	O = Fn770(m, 0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	if O != 0 {
		goto af
	}
	j = -1
	goto d
ae:
	bt = *(*int32)(unsafe.Add(a, uint32(N+20)))
	aG = bt
	goto q
af:
	aG = O + 16
	goto q
W:
	Q = P + 16
	goto p
o:
	U = *(*int32)(unsafe.Add(a, uint32(l2+256)))
	if U == 0 {
		V = l2
		goto r
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2+264)))
	if bG == 0 {
		goto ag
	}
	bH = *(*int32)(unsafe.Add(a, uint32(U+20)))
	V = bH
r:
	if x == 0 {
		goto ah
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l3)))
	base.MemoryCopy(m, V+bI, b+16, x)
ah:
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bJ + x
	goto n
T:
	g = R
	goto U
V:
	aL = l2 + 260
	bA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if g <= bA {
		goto h
	}
	aM = 256
	y = l2 + aM
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		aN = aM
		goto ai
	}
	bB = *(*int32)(unsafe.Add(a, uint32(z+8)))
	aN = bB
ai:
	if g <= aN {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l2+268)))
	if bC == 0 {
		q = g
		goto aj
	}
	aO = int32(uint32(g) >> 2)
	if uint32(aO^2147483647) < uint32(g) {
		goto ak
	}
	aP = aO
al:
	q = aP + g
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2+264)))
	if z == 0 {
		goto am
	}
	if aQ == 0 {
		goto an
	}
	bD = Fn673(m, z, q)
	a = m.M
	if bD != 0 {
		k = -1
		goto e
	}
h:
	*(*int32)(unsafe.Add(a, uint32(aL))) = g
	k = 0
	goto e
ak:
	aP = 0
	goto al
am:
	if aQ == 0 {
		goto ao
	}
	S = Fn670(m, 0, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	if S != 0 {
		goto ap
	}
	k = -1
	goto e
an:
	bE = Fn816(m, y, q)
	a = m.M
	if bE == 0 {
		goto h
	}
	k = -1
	goto e
s:
	base.MemoryCopy(m, aR, l2, int32(256))
	goto h
ao:
	T = Fn770(m, 0, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	if T != 0 {
		goto aq
	}
	k = -1
	goto e
ap:
	bF = *(*int32)(unsafe.Add(a, uint32(S+20)))
	aR = bF
	goto s
aq:
	aR = T + 16
	goto s
ag:
	V = U + 16
	goto r
}
func Fn3449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, l, O, at, au, av, aw, ax, ay, az, aA, P, Q, G, R, S int32
	var k, H, n, T, c, h, U, aB, b, V, aC, o, aD, aE, aF, d int32
	var p, A, aG, W, aH, X, Y, B, aI, Z, aJ, aa, t, aK, aL, aM int32
	var q, ab, C, ac, aN, ad, I, ae, aO, u, af, ag, v, aP, w, ah int32
	var ai, x, aQ, y, aj, ak, al, z, aR, am, i, f, g, aS, D, J int32
	var aT, an, ao, ap, K, L, E, r, s, F, aq, aU, ar, N, e, j int32
	_, _, _ = aw, aA, aJ
	as = m.G0
	l = as - 32
	m.G0 = l
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if at&16 != 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(O+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	aw = Fn4454(m, av, 16831261, l)
	a = m.M
	j = -1
c:
	m.G0 = l + 32
	return j
m:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+87))))
	if ay&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = l0
		az = *(*int32)(unsafe.Add(a, _consts[9]))
		aA = Fn4454(m, az, 16951421, l+16)
		a = m.M
		j = -1
		goto c
	}
	P = 0
	Q = 16
	G = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	R = 2
	S = 7
	k = int32(uint32(G)>>(uint(R)%32)) & S
	H = *(*int32)(unsafe.Add(a, uint32(l1+Q)))
	n = int32(uint32(H)>>(uint(R)%32)) & S
	if uint32(k) < uint32(n) {
		j = P
		goto c
	}
	T = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	h = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	if c < h {
		j = P
		goto c
	}
	if G&32 == 0 {
		goto n
	}
	if G&64 != 0 {
		goto o
	}
	U = 28
p:
	b = l0 + U
q:
	if H&32 == 0 {
		goto r
	}
	if H&64 != 0 {
		goto s
	}
	V = 28
t:
	o = l1 + V
u:
	if h != 1 {
		goto v
	}
	switch n + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	d = aF
g:
	p = -1
	switch k + p {
	default:
	case 1:
		goto y
	case 2:
		goto h
	case 3:
		goto z
	}
	if 255 < uint32(d) {
		e = p
		goto a
	}
	if 15 < c {
		goto A
	}
	if uint32(b+c) <= uint32(b) {
		e = p
		goto a
	}
	A = 0
B:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	if aG != d&255 {
		goto C
	}
	e = A
a:
	j = base.B2i32(e != -1)
	goto c
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = aB
	goto q
o:
	U = 20
	goto p
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	o = aC
	goto u
s:
	V = 20
	goto t
A:
	ae = 0
	if b&3 == ae {
		goto i
	}
	if c == 0 {
		goto i
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aO != d&255 {
		goto D
	}
	r = b
	s = c
e:
	F = r
	aq = s
E:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aU != d&255 {
		goto F
	}
	N = F
G:
	if N == 0 {
		e = p
		goto a
	}
	e = N - b
	goto a
H:
	if c == 0 {
		goto j
	}
	C = b
	ac = c
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN != d {
		goto J
	}
	I = C
K:
	if I != 0 {
		goto L
	}
	e = -1
	goto a
d:
	ab = base.B2i32(q != -1)
	if n == k {
		j = ab
		goto c
	}
	Fn2582(m, t)
	a = m.M
	j = ab
	goto c
M:
	aM = Fn3429(m, b, c, t, h, -1, 1)
	a = m.M
	q = aM
	goto d
h:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aJ = base.B2i32(n == k)
	if n == k {
		t = o
		goto k
	}
	aa = Fn3426(m, n, o, h, k)
	a = m.M
	if aa != 0 {
		t = aa
		goto k
	}
	j = -1
	goto c
x:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	d = aE
	goto g
w:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d = aD
	goto g
z:
	if 15 < c {
		goto H
	}
	X = -1
	Y = b + c<<2
	if uint32(Y) <= uint32(b) {
		e = X
		goto a
	}
	B = 0
N:
	aI = *(*int32)(unsafe.Add(a, uint32(b+B)))
	if aI != d {
		goto O
	}
	e = B >> 2
	goto a
y:
	if 65535 < uint32(d) {
		e = p
		goto a
	}
	aH = Fn3379(m, b, c, d)
	a = m.M
	e = aH
	goto a
C:
	W = A + 1
	if c != W {
		A = W
		goto B
	}
	e = p
	goto a
O:
	Z = B + 4
	if uint32(b+Z) < uint32(Y) {
		B = Z
		goto N
	}
	e = X
	goto a
k:
	switch k + -1 {
	default:
	case 1:
		goto P
	case 2:
		goto h
	case 3:
		goto Q
	}
	if h != 0 {
		goto M
	}
	q = 0
	goto d
Q:
	if h != 0 {
		goto R
	}
	q = 0
	goto d
P:
	if h == 0 {
		q = 0
		goto d
	}
	aK = Fn3427(m, b, c, t, h, -1, 1)
	a = m.M
	q = aK
	goto d
R:
	aL = Fn3428(m, b, c, t, h, -1, 1)
	a = m.M
	q = aL
	goto d
L:
	e = (I - b) >> 2
	goto a
j:
	I = 0
	goto K
J:
	ad = ac + -1
	if ad != 0 {
		C = C + 4
		ac = ad
		goto I
	}
	goto j
f:
	N = 0
	goto G
b:
	if i == 0 {
		goto f
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aS == d&255 {
		L = f
		E = g
		goto l
	}
	if uint32(g) < 4 {
		L = f
		E = g
		goto l
	}
	D = f
	J = g
S:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	an = aT ^ d&255*16843009
	ao = -2139062144
	if (16843008-an|an)&ao != ao {
		r = D
		s = J
		goto e
	}
	ap = D + 4
	K = J + -4
	if 3 < uint32(K) {
		D = ap
		J = K
		goto S
	}
	L = ap
	E = K
l:
	if E == 0 {
		goto f
	}
	r = L
	s = E
	goto e
i:
	i = base.B2i32(c != ae)
	f = b
	g = c
	goto b
D:
	u = c + -1
	af = 0
	ag = base.B2i32(u != af)
	v = b + 1
	if v&3 == af {
		i = ag
		f = v
		g = u
		goto b
	}
	if u == 0 {
		i = ag
		f = v
		g = u
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aP == d&255 {
		r = v
		s = u
		goto e
	}
	w = c + -2
	ah = 0
	ai = base.B2i32(w != ah)
	x = b + 2
	if x&3 == ah {
		i = ai
		f = x
		g = w
		goto b
	}
	if w == 0 {
		i = ai
		f = x
		g = w
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aQ == d&255 {
		r = x
		s = w
		goto e
	}
	y = c + -3
	aj = 0
	ak = base.B2i32(y != aj)
	al = 3
	z = b + al
	if z&al == aj {
		i = ak
		f = z
		g = y
		goto b
	}
	if y == 0 {
		i = ak
		f = z
		g = y
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aR == d&255 {
		r = z
		s = y
		goto e
	}
	am = c + -4
	i = base.B2i32(am != 0)
	f = b + 4
	g = am
	goto b
F:
	ar = aq + -1
	if ar != 0 {
		F = F + 1
		aq = ar
		goto E
	}
	goto f
	goto f
}
func Fn3855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, X, c, i, y, Y, r, z, Z, aa, ab, ac, ad, v, ae int32
	var af, A, ag, ah, s, ai, d, aj, j, ak, al, B, C, D, g, E int32
	var am, an, F, G, ao, k, ap, aq, H, I, b, ar, l, as, at, J int32
	var K, au, n, av, aw, L, N, ax, o, ay, az, O, P, aA, p, aB int32
	var aC, Q, R, e, f, S, T, q, U, h, t, V, W, u int32
	_, _ = ac, ag
	if l1 == 0 {
		return 19619644
	}
	w = 16855291
	x = 0
	X = m.G0
	c = X - 112
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	y = *(*int32)(unsafe.Add(a, uint32(i+788)))
	if uint32(y) <= uint32(c) {
		v = x
		goto f
	}
	if uint32(c) < uint32(y+-16384) {
		v = x
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if uint32(c) < uint32(Y) {
		goto n
	}
	r = i + 44
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if z != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	aa = base.I32_div_s(Z-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[43]))
	ac = Fn4459(m, i, ab, 16832682, c+16)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ad + -1
o:
	v = base.B2i32(z == 0)
f:
	m.G0 = c + 112
	if v != 0 {
		return 0
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah != 1 {
		b = 0
		goto d
	}
	s = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	d = Fn2865(m, ai, s, s)
	a = m.M
	if d == s {
		U = s
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = Fn3825(m, l0, aj)
	a = m.M
	if j == 0 {
		q = d
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+952)))
	al = Fn2355(m, d, ak, j)
	a = m.M
	if al == -1 {
		e = d
		f = j
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto h
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto h
	}
	Fn2323(m, j)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if D != 0 {
		goto p
	}
	g = 19619644
q:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
r:
	am = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	an = Fn2355(m, d, am, g)
	a = m.M
	if an == -1 {
		e = d
		f = g
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto i
	}
	Fn2323(m, g)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	k = Fn3824(m, l0, ao, 1591)
	a = m.M
	if k == 0 {
		q = d
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	aq = Fn2355(m, d, ap, k)
	a = m.M
	if aq == -1 {
		e = d
		f = k
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		b = d
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		b = d
		goto d
	}
	Fn2323(m, k)
	a = m.M
	b = d
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	l = Fn1784(m, ar)
	a = m.M
	if l == 0 {
		q = b
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	at = Fn2355(m, b, as, l)
	a = m.M
	if at < 0 {
		e = b
		f = l
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto j
	}
	Fn2323(m, l)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	n = Fn1784(m, au)
	a = m.M
	if n == 0 {
		q = b
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	aw = Fn2355(m, b, av, n)
	a = m.M
	if aw < 0 {
		e = b
		f = n
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto k
	}
	Fn2323(m, n)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	o = Fn1784(m, ax)
	a = m.M
	if o == 0 {
		q = b
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	az = Fn2355(m, b, ay, o)
	a = m.M
	if az < 0 {
		e = b
		f = o
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto l
	}
	Fn2323(m, o)
	a = m.M
l:
	aA = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	p = Fn1784(m, aA)
	a = m.M
	if p == 0 {
		q = b
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	aC = Fn2355(m, b, aB, p)
	a = m.M
	if aC < 0 {
		e = b
		f = p
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = R
	if R != 0 {
		goto m
	}
	Fn2323(m, p)
	a = m.M
m:
	u = b
e:
	return u
n:
	ae = *(*int32)(unsafe.Add(a, uint32(i+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	af = base.I32_div_s(ae-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	A = c + 32
	ag = Fn9512(m, A, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = 0
	if h == t {
		u = t
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		u = t
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		u = t
		goto e
	}
	Fn2323(m, h)
	a = m.M
	return 0
g:
	h = U
	goto c
b:
	U = q
	goto g
a:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		h = e
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		h = e
		goto c
	}
	Fn2323(m, f)
	a = m.M
	h = e
	goto c
p:
	g = D
	goto q
}
func Fn3944(m *base.Module, l0 int32) int32 {
	a := m.M
	var aN, aO, b, h, L, aP, f, N, aQ, aR, aS, aT, i, j, O, aU int32
	var aV, aW, P, Q, R, S, A, T, aX, U, aY, V, W, B, X, c int32
	var Y, e, v, aZ, Z, a0, a1, aa, a2, ab, s, t, g, ac, a3, a4 int32
	var ad, a5, ae, a6, af, a7, ag, C, a8, a9, ah, ba, ai, bb, aj, bc int32
	var ak, w, al, am, an, ao, D, u, bd, ap, be, bf, x, aq, ar, as int32
	var bg, bh, bi, at, bj, au, bk, av, E, bl, bm, aw, bn, ax, bo, ay int32
	var bp, az, y, aA, aB, aC, F, p, bq, d, z, br, G, aD, bs, bt int32
	var bu, aE, aF, H, aG, bv, bw, k, aH, aI, bx, by, bz, q, l, r int32
	var aJ, I, J, aK, aL, aM, n, o, K int32
	_, _, _, _, _, _ = bi, bs, bt, bv, bw, bz
	aN = 0
	aO = m.G0
	b = aO - 64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	L = 8
	aP = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	f = *(*int32)(unsafe.Add(a, uint32(aP+L)))
	if f < 6 {
		goto m
	}
	N = Fn2579(m, f<<2)
	a = m.M
	if N != 0 {
		c = N
		goto f
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if aS == aQ {
		goto n
	}
	aT = 0
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	if j == aT {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 19731580
	O = j + 8
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44]))) = aU
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45]))) = aW + -1
	Fn2386(m, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	A = j + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = A
	T = j + -4
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | aX&3
	U = P + 3824
	aY = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aY + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = A
	B = j
g:
	Fn4451(m, h, B)
	a = m.M
	K = 0
h:
	m.G0 = b + 64
	return K
a:
	if n == b+32 {
		K = o
		goto h
	}
	Fn2582(m, n)
	a = m.M
	K = o
	goto h
c:
	if q < 1 {
		n = l
		o = r
		goto a
	}
	aJ = q
	I = l
p:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aL
	if aL != 0 {
		goto i
	}
	Fn2323(m, J)
	a = m.M
i:
	aM = aJ + -1
	if aM != 0 {
		aJ = aM
		I = I + 4
		goto p
	}
	n = l
	o = r
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + aH
	if e == aH {
		goto r
	}
	aI = 17003082
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	bz = Fn4454(m, by, 16913674, b+16)
	a = m.M
	q = e
	l = c
	r = bx
	goto c
t:
	F = 0
	p = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, t, s, F)
	a = m.M
	bq = m.G0
	d = bq - 64
	m.G0 = d
	z = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if p != 0 {
		goto u
	}
	if z == 0 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if br != 0 {
		k = 0
		goto b
	}
v:
	G = 0
	aD = *(*int32)(unsafe.Add(a, _consts[17]))
	if g == G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	bs = Fn4459(m, h, aD, 16854222, d+16)
	a = m.M
	k = G
b:
	m.G0 = d + 64
	q = s
	l = t
	r = k
	goto c
x:
	ae = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if af == ae {
		ag = ae
		goto y
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = a7
y:
	if ag == 0 {
		goto d
	}
	C = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(a9+88)))
	if ah == C {
		ai = C
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = ba
z:
	bb = Fn4470(m, ai, a8)
	a = m.M
	if bb == 0 {
		q = e
		l = c
		r = C
		goto c
	}
	aj = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = bc + 88
	w = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	if w == aj {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		goto d
	}
	Fn2323(m, w)
	a = m.M
d:
	if e != 0 {
		goto q
	}
	if f == 1 {
		n = c
		o = 0
		goto a
	}
	an = 2
	if an < f {
		goto A
	}
	ao = an
B:
	D = 20
	u = 0
C:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(bd+D)))
	be = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+112)))
	x = m.T0[bf].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	if x == 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto j
	}
	Fn2323(m, x)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 2
	if u != 0 {
		goto E
	}
	as = 17032561
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	bi = Fn4454(m, bh, 16913771, b)
	a = m.M
	n = c
	o = bg
	goto a
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac+85))))
	if a3&8 == 0 {
		goto G
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	ad = *(*int32)(unsafe.Add(a, uint32(g+a4)))
	if ad != 0 {
		goto t
	}
G:
	a5 = Fn889(m, h, g, t, s, 0)
	a = m.M
	q = s
	l = t
	r = a5
	goto c
f:
	Y = 0
	e = Y
	v = Y
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ+v+16)))
	a0 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+112)))
	aa = m.T0[a1].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if aa != 0 {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if a2 != 0 {
		goto x
	}
	q = e
	l = c
	r = 0
	goto c
m:
	X = b + 32
	if f < 1 {
		s = aN
		t = X
		goto k
	}
	c = X
	goto f
n:
	Fn5245(m, 16779107, 16793574)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	V = i + 114812
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	if 1073741823 < W {
		B = V
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46]))) = W + 1
	B = V
	goto g
J:
	s = f
	t = c
	goto k
I:
	*(*int32)(unsafe.Add(a, uint32(c+v))) = aa
	ab = e + 1
	if f != ab {
		e = ab
		v = v + 4
		goto H
	}
	goto J
A:
	ao = f
	goto B
D:
	at = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	au = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if au == at {
		av = at
		goto K
	}
	bk = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = bk
K:
	if av == 0 {
		goto e
	}
	E = 0
	bl = *(*int32)(unsafe.Add(a, _consts[8]))
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(bm+88)))
	if aw == E {
		ax = E
		goto L
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bn
L:
	bo = Fn4470(m, ax, bl)
	a = m.M
	if bo == 0 {
		n = c
		o = E
		goto a
	}
	ay = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	az = bp + 88
	y = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	if y == ay {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto e
	}
	Fn2323(m, y)
	a = m.M
e:
	aC = u + 1
	if ao+-1 != aC {
		D = D + 4
		u = aC
		goto C
	}
	n = c
	o = 0
	goto a
E:
	as = 17003082
	goto F
u:
	if z == 0 {
		k = p
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if bu == 0 {
		k = p
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto l
	}
	Fn2323(m, p)
	a = m.M
l:
	H = 0
	aG = *(*int32)(unsafe.Add(a, _consts[17]))
	if g == H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g
	bv = Fn4489(m, h, aG, 16794399, d+48)
	a = m.M
	k = H
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	bt = Fn4459(m, h, aD, 16854176, d)
	a = m.M
	k = G
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = F
	bw = Fn4489(m, h, aG, 16794356, d+32)
	a = m.M
	k = H
	goto b
r:
	aI = 17032561
	goto s
}
func Fn4225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b6, b, b7, b8, aI, b9, s, ca, V, cb, u, aJ, cc, aK, h, aL int32
	var W, cd, ce, aM, cf, aN, aO, v, X, cg, Y, ch, w, aP, ci, aQ int32
	var i, aR, Z, cj, ck, aS, cl, aT, aU, x, aa, cm, ab, cn, y, aV int32
	var co, aW, j, aX, ac, cp, cq, aY, cr, aZ, a0, z, ad, cs, A, ct int32
	var e, a1, B, a2, cu, a3, cv, ae, a4, a5, af, a6, cw, cx, a7, cy int32
	var ag, cz, C, a8, cA, a9, k, ba, ah, cB, cC, bb, cD, bc, bd, D int32
	var ai, cE, aj, cF, E, be, cG, bf, l, bg, ak, cH, cI, bh, cJ, bi int32
	var bj, F, al, cK, am, cL, G, bk, cM, bl, n, bm, an, cN, cO, bn int32
	var cP, bo, bp, H, ao, cQ, ap, cR, I, bq, cS, br, o, bs, aq, cT int32
	var cU, bt, cV, bu, bv, J, ar, cW, as, cX, K, bw, cY, bx, p, by int32
	var at, cZ, c0, bz, c1, bA, bB, L, au, c2, av, c3, N, bC, c4, bD int32
	var q, bE, aw, c5, c6, bF, c7, bG, bH, O, ax, c8, c9, bI, da, t int32
	var db, ay, dc, P, az, bJ, dd, r, bK, aA, de, df, bL, dg, bM, bN int32
	var Q, aB, dh, R, di, f, bO, S, bP, dj, bQ, dk, aC, bR, bS, aD int32
	var bT, dl, dm, bU, dn, aE, do, d, dp, dq, dr, bV, ds, dt, bW, du int32
	var bX, aF, dv, T, dw, g, bY, U, bZ, dx, b0, dy, aG, b1, b2, aH int32
	var b3, dz, dA, b4, b5, c int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int64
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int64
	var en, eo, ep, eq, er, es, et, eu, ev, ew int64
	_, _, _, _ = ch, cn, dc, dn
	b6 = m.G0
	b = b6 - 176
	m.G0 = b
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	aI = b8 + 20
	b9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	s = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = s
	if s == -1 {
		c = -1
	} else {
		ca = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		V = *(*int32)(unsafe.Add(a, uint32(ca+28)))
		cb = 0
		dB = *(*int64)(unsafe.Add(a, _consts[47]))
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = dB
		dC = *(*int64)(unsafe.Add(a, _consts[48]))
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = dC
		u = -1
		aJ = b + 160
		cc = m.G0
		aK = 16
		h = cc - aK
		m.G0 = h
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
		aL = V + 8
		dD = *(*int64)(unsafe.Add(a, uint32(aL)))
		*(*int64)(unsafe.Add(a, uint32(h))) = dD
		W = V + aK
		cd = *(*int32)(unsafe.Add(a, uint32(W)))
		ce = Fn4148(m, h, cd+1)
		a = m.M
		if ce == u {
			X = u
		} else {
			aM = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(aL))) = aM
			cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
			*(*int32)(unsafe.Add(a, uint32(V+12))) = cf
			aN = *(*int32)(unsafe.Add(a, uint32(W)))
			aO = aN + 1
			*(*int32)(unsafe.Add(a, uint32(W))) = aO
			if aO == 0 {
				X = u
			} else {
				v = aM + aN*44
				*(*int32)(unsafe.Add(a, uint32(v))) = 37
				*(*int32)(unsafe.Add(a, uint32(v+4))) = cb
				dE = *(*int64)(unsafe.Add(a, uint32(aJ)))
				*(*int64)(unsafe.Add(a, uint32(v+8))) = dE
				dF = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
				*(*int64)(unsafe.Add(a, uint32(v+16))) = dF
				X = 0
			}
		}
		m.G0 = h + 16
		if X == -1 {
			c = u
		} else {
			cg = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			Y = *(*int32)(unsafe.Add(a, uint32(cg+28)))
			ch = 0
			dG = *(*int64)(unsafe.Add(a, _consts[47]))
			*(*int64)(unsafe.Add(a, uint32(b)+152)) = dG
			dH = *(*int64)(unsafe.Add(a, _consts[48]))
			*(*int64)(unsafe.Add(a, uint32(b)+144)) = dH
			w = -1
			aP = b + 144
			ci = m.G0
			aQ = 16
			i = ci - aQ
			m.G0 = i
			*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
			aR = Y + 8
			dI = *(*int64)(unsafe.Add(a, uint32(aR)))
			*(*int64)(unsafe.Add(a, uint32(i))) = dI
			Z = Y + aQ
			cj = *(*int32)(unsafe.Add(a, uint32(Z)))
			ck = Fn4148(m, i, cj+1)
			a = m.M
			if ck == w {
				aa = w
			} else {
				aS = *(*int32)(unsafe.Add(a, uint32(i)))
				*(*int32)(unsafe.Add(a, uint32(aR))) = aS
				cl = *(*int32)(unsafe.Add(a, uint32(i)+4))
				*(*int32)(unsafe.Add(a, uint32(Y+12))) = cl
				aT = *(*int32)(unsafe.Add(a, uint32(Z)))
				aU = aT + 1
				*(*int32)(unsafe.Add(a, uint32(Z))) = aU
				if aU == 0 {
					aa = w
				} else {
					x = aS + aT*44
					*(*int32)(unsafe.Add(a, uint32(x))) = 102
					*(*int32)(unsafe.Add(a, uint32(x+4))) = s
					dJ = *(*int64)(unsafe.Add(a, uint32(aP)))
					*(*int64)(unsafe.Add(a, uint32(x+8))) = dJ
					dK = *(*int64)(unsafe.Add(a, uint32(aP)+8))
					*(*int64)(unsafe.Add(a, uint32(x+16))) = dK
					aa = 0
				}
			}
			m.G0 = i + 16
			if aa == -1 {
				c = w
			} else {
				cm = *(*int32)(unsafe.Add(a, uint32(l0+48)))
				ab = *(*int32)(unsafe.Add(a, uint32(cm+28)))
				cn = 0
				dL = *(*int64)(unsafe.Add(a, _consts[47]))
				*(*int64)(unsafe.Add(a, uint32(b)+136)) = dL
				dM = *(*int64)(unsafe.Add(a, _consts[48]))
				*(*int64)(unsafe.Add(a, uint32(b)+128)) = dM
				y = -1
				aV = b + 128
				co = m.G0
				aW = 16
				j = co - aW
				m.G0 = j
				*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
				aX = ab + 8
				dN = *(*int64)(unsafe.Add(a, uint32(aX)))
				*(*int64)(unsafe.Add(a, uint32(j))) = dN
				ac = ab + aW
				cp = *(*int32)(unsafe.Add(a, uint32(ac)))
				cq = Fn4148(m, j, cp+1)
				a = m.M
				if cq == y {
					ad = y
				} else {
					aY = *(*int32)(unsafe.Add(a, uint32(j)))
					*(*int32)(unsafe.Add(a, uint32(aX))) = aY
					cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
					*(*int32)(unsafe.Add(a, uint32(ab+12))) = cr
					aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
					a0 = aZ + 1
					*(*int32)(unsafe.Add(a, uint32(ac))) = a0
					if a0 == 0 {
						ad = y
					} else {
						z = aY + aZ*44
						*(*int32)(unsafe.Add(a, uint32(z))) = 104
						*(*int32)(unsafe.Add(a, uint32(z+4))) = 2
						dO = *(*int64)(unsafe.Add(a, uint32(aV)))
						*(*int64)(unsafe.Add(a, uint32(z+8))) = dO
						dP = *(*int64)(unsafe.Add(a, uint32(aV)+8))
						*(*int64)(unsafe.Add(a, uint32(z+16))) = dP
						ad = 0
					}
				}
				m.G0 = j + 16
				if ad == -1 {
					c = y
				} else {
					cs = *(*int32)(unsafe.Add(a, uint32(l0+48)))
					A = *(*int32)(unsafe.Add(a, uint32(cs+28)))
					ct = m.G0
					e = ct - 16
					m.G0 = e
					a1 = A + 28
					B = *(*int32)(unsafe.Add(a, uint32(a1)))
					*(*int64)(unsafe.Add(a, uint32(e)+8)) = 42949672964
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
					a2 = A + 24
					cu = *(*int32)(unsafe.Add(a, uint32(a2)))
					*(*int32)(unsafe.Add(a, uint32(e))) = cu
					a3 = -1
					cv = Fn4148(m, e, s)
					a = m.M
					if cv == a3 {
						a7 = a3
					} else {
						ae = *(*int32)(unsafe.Add(a, uint32(e)))
						*(*int32)(unsafe.Add(a, uint32(a2))) = ae
						a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
						*(*int32)(unsafe.Add(a, uint32(a1))) = a4
						if a4 <= B {
						} else {
							a5 = B
							af = ae + B<<2
							for {
								*(*int32)(unsafe.Add(a, uint32(af))) = -111
								a6 = a5 + 1
								cw = *(*int32)(unsafe.Add(a, uint32(A+28)))
								if a6 < cw {
									a5 = a6
									af = af + 4
									continue
								}
								break
								break
							}
						}
						cx = *(*int32)(unsafe.Add(a, uint32(A+16)))
						*(*int32)(unsafe.Add(a, uint32(ae+s<<2))) = cx
						a7 = 0
					}
					m.G0 = e + 16
					if a7 == -1 {
						c = -1
					} else {
						cy = *(*int32)(unsafe.Add(a, uint32(l0+48)))
						ag = *(*int32)(unsafe.Add(a, uint32(cy+28)))
						cz = 0
						dQ = *(*int64)(unsafe.Add(a, _consts[47]))
						*(*int64)(unsafe.Add(a, uint32(b)+120)) = dQ
						dR = *(*int64)(unsafe.Add(a, _consts[48]))
						*(*int64)(unsafe.Add(a, uint32(b)+112)) = dR
						C = -1
						a8 = b + 112
						cA = m.G0
						a9 = 16
						k = cA - a9
						m.G0 = k
						*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
						ba = ag + 8
						dS = *(*int64)(unsafe.Add(a, uint32(ba)))
						*(*int64)(unsafe.Add(a, uint32(k))) = dS
						ah = ag + a9
						cB = *(*int32)(unsafe.Add(a, uint32(ah)))
						cC = Fn4148(m, k, cB+1)
						a = m.M
						if cC == C {
							ai = C
						} else {
							bb = *(*int32)(unsafe.Add(a, uint32(k)))
							*(*int32)(unsafe.Add(a, uint32(ba))) = bb
							cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
							*(*int32)(unsafe.Add(a, uint32(ag+12))) = cD
							bc = *(*int32)(unsafe.Add(a, uint32(ah)))
							bd = bc + 1
							*(*int32)(unsafe.Add(a, uint32(ah))) = bd
							if bd == 0 {
								ai = C
							} else {
								D = bb + bc*44
								*(*int32)(unsafe.Add(a, uint32(D))) = 29
								*(*int32)(unsafe.Add(a, uint32(D+4))) = cz
								dT = *(*int64)(unsafe.Add(a, uint32(a8)))
								*(*int64)(unsafe.Add(a, uint32(D+8))) = dT
								dU = *(*int64)(unsafe.Add(a, uint32(a8)+8))
								*(*int64)(unsafe.Add(a, uint32(D+16))) = dU
								ai = 0
							}
						}
						m.G0 = k + 16
						if ai == -1 {
							c = C
						} else {
							cE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
							aj = *(*int32)(unsafe.Add(a, uint32(cE+28)))
							cF = 0
							dV = *(*int64)(unsafe.Add(a, _consts[47]))
							*(*int64)(unsafe.Add(a, uint32(b)+104)) = dV
							dW = *(*int64)(unsafe.Add(a, _consts[48]))
							*(*int64)(unsafe.Add(a, uint32(b)+96)) = dW
							E = -1
							be = b + 96
							cG = m.G0
							bf = 16
							l = cG - bf
							m.G0 = l
							*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
							bg = aj + 8
							dX = *(*int64)(unsafe.Add(a, uint32(bg)))
							*(*int64)(unsafe.Add(a, uint32(l))) = dX
							ak = aj + bf
							cH = *(*int32)(unsafe.Add(a, uint32(ak)))
							cI = Fn4148(m, l, cH+1)
							a = m.M
							if cI == E {
								al = E
							} else {
								bh = *(*int32)(unsafe.Add(a, uint32(l)))
								*(*int32)(unsafe.Add(a, uint32(bg))) = bh
								cJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
								*(*int32)(unsafe.Add(a, uint32(aj+12))) = cJ
								bi = *(*int32)(unsafe.Add(a, uint32(ak)))
								bj = bi + 1
								*(*int32)(unsafe.Add(a, uint32(ak))) = bj
								if bj == 0 {
									al = E
								} else {
									F = bh + bi*44
									*(*int32)(unsafe.Add(a, uint32(F))) = 262
									*(*int32)(unsafe.Add(a, uint32(F+4))) = cF
									dY = *(*int64)(unsafe.Add(a, uint32(be)))
									*(*int64)(unsafe.Add(a, uint32(F+8))) = dY
									dZ = *(*int64)(unsafe.Add(a, uint32(be)+8))
									*(*int64)(unsafe.Add(a, uint32(F+16))) = dZ
									al = 0
								}
							}
							m.G0 = l + 16
							if al == -1 {
								c = E
							} else {
								cK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
								am = *(*int32)(unsafe.Add(a, uint32(cK+28)))
								cL = 0
								d0 = *(*int64)(unsafe.Add(a, _consts[47]))
								*(*int64)(unsafe.Add(a, uint32(b)+88)) = d0
								d1 = *(*int64)(unsafe.Add(a, _consts[48]))
								*(*int64)(unsafe.Add(a, uint32(b)+80)) = d1
								G = -1
								bk = b + 80
								cM = m.G0
								bl = 16
								n = cM - bl
								m.G0 = n
								*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
								bm = am + 8
								d2 = *(*int64)(unsafe.Add(a, uint32(bm)))
								*(*int64)(unsafe.Add(a, uint32(n))) = d2
								an = am + bl
								cN = *(*int32)(unsafe.Add(a, uint32(an)))
								cO = Fn4148(m, n, cN+1)
								a = m.M
								if cO == G {
									ao = G
								} else {
									bn = *(*int32)(unsafe.Add(a, uint32(n)))
									*(*int32)(unsafe.Add(a, uint32(bm))) = bn
									cP = *(*int32)(unsafe.Add(a, uint32(n)+4))
									*(*int32)(unsafe.Add(a, uint32(am+12))) = cP
									bo = *(*int32)(unsafe.Add(a, uint32(an)))
									bp = bo + 1
									*(*int32)(unsafe.Add(a, uint32(an))) = bp
									if bp == 0 {
										ao = G
									} else {
										H = bn + bo*44
										*(*int32)(unsafe.Add(a, uint32(H))) = 27
										*(*int32)(unsafe.Add(a, uint32(H+4))) = cL
										d3 = *(*int64)(unsafe.Add(a, uint32(bk)))
										*(*int64)(unsafe.Add(a, uint32(H+8))) = d3
										d4 = *(*int64)(unsafe.Add(a, uint32(bk)+8))
										*(*int64)(unsafe.Add(a, uint32(H+16))) = d4
										ao = 0
									}
								}
								m.G0 = n + 16
								if ao == -1 {
									c = G
								} else {
									cQ = *(*int32)(unsafe.Add(a, uint32(l0+48)))
									ap = *(*int32)(unsafe.Add(a, uint32(cQ+28)))
									cR = 0
									d5 = *(*int64)(unsafe.Add(a, _consts[47]))
									*(*int64)(unsafe.Add(a, uint32(b)+72)) = d5
									d6 = *(*int64)(unsafe.Add(a, _consts[48]))
									*(*int64)(unsafe.Add(a, uint32(b)+64)) = d6
									I = -1
									bq = b + 64
									cS = m.G0
									br = 16
									o = cS - br
									m.G0 = o
									*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
									bs = ap + 8
									d7 = *(*int64)(unsafe.Add(a, uint32(bs)))
									*(*int64)(unsafe.Add(a, uint32(o))) = d7
									aq = ap + br
									cT = *(*int32)(unsafe.Add(a, uint32(aq)))
									cU = Fn4148(m, o, cT+1)
									a = m.M
									if cU == I {
										ar = I
									} else {
										bt = *(*int32)(unsafe.Add(a, uint32(o)))
										*(*int32)(unsafe.Add(a, uint32(bs))) = bt
										cV = *(*int32)(unsafe.Add(a, uint32(o)+4))
										*(*int32)(unsafe.Add(a, uint32(ap+12))) = cV
										bu = *(*int32)(unsafe.Add(a, uint32(aq)))
										bv = bu + 1
										*(*int32)(unsafe.Add(a, uint32(aq))) = bv
										if bv == 0 {
											ar = I
										} else {
											J = bt + bu*44
											*(*int32)(unsafe.Add(a, uint32(J))) = 29
											*(*int32)(unsafe.Add(a, uint32(J+4))) = cR
											d8 = *(*int64)(unsafe.Add(a, uint32(bq)))
											*(*int64)(unsafe.Add(a, uint32(J+8))) = d8
											d9 = *(*int64)(unsafe.Add(a, uint32(bq)+8))
											*(*int64)(unsafe.Add(a, uint32(J+16))) = d9
											ar = 0
										}
									}
									m.G0 = o + 16
									if ar == -1 {
										c = I
									} else {
										cW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
										as = *(*int32)(unsafe.Add(a, uint32(cW+28)))
										cX = 0
										ea = *(*int64)(unsafe.Add(a, _consts[47]))
										*(*int64)(unsafe.Add(a, uint32(b)+56)) = ea
										eb = *(*int64)(unsafe.Add(a, _consts[48]))
										*(*int64)(unsafe.Add(a, uint32(b)+48)) = eb
										K = -1
										bw = b + 48
										cY = m.G0
										bx = 16
										p = cY - bx
										m.G0 = p
										*(*int64)(unsafe.Add(a, uint32(p)+8)) = 429496729644
										by = as + 8
										ec = *(*int64)(unsafe.Add(a, uint32(by)))
										*(*int64)(unsafe.Add(a, uint32(p))) = ec
										at = as + bx
										cZ = *(*int32)(unsafe.Add(a, uint32(at)))
										c0 = Fn4148(m, p, cZ+1)
										a = m.M
										if c0 == K {
											au = K
										} else {
											bz = *(*int32)(unsafe.Add(a, uint32(p)))
											*(*int32)(unsafe.Add(a, uint32(by))) = bz
											c1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
											*(*int32)(unsafe.Add(a, uint32(as+12))) = c1
											bA = *(*int32)(unsafe.Add(a, uint32(at)))
											bB = bA + 1
											*(*int32)(unsafe.Add(a, uint32(at))) = bB
											if bB == 0 {
												au = K
											} else {
												L = bz + bA*44
												*(*int32)(unsafe.Add(a, uint32(L))) = 29
												*(*int32)(unsafe.Add(a, uint32(L+4))) = cX
												ed = *(*int64)(unsafe.Add(a, uint32(bw)))
												*(*int64)(unsafe.Add(a, uint32(L+8))) = ed
												ee = *(*int64)(unsafe.Add(a, uint32(bw)+8))
												*(*int64)(unsafe.Add(a, uint32(L+16))) = ee
												au = 0
											}
										}
										m.G0 = p + 16
										if au == -1 {
											c = K
										} else {
											c2 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
											av = *(*int32)(unsafe.Add(a, uint32(c2+28)))
											c3 = 0
											ef = *(*int64)(unsafe.Add(a, _consts[47]))
											*(*int64)(unsafe.Add(a, uint32(b)+40)) = ef
											eg = *(*int64)(unsafe.Add(a, _consts[48]))
											*(*int64)(unsafe.Add(a, uint32(b)+32)) = eg
											N = -1
											bC = b + 32
											c4 = m.G0
											bD = 16
											q = c4 - bD
											m.G0 = q
											*(*int64)(unsafe.Add(a, uint32(q)+8)) = 429496729644
											bE = av + 8
											eh = *(*int64)(unsafe.Add(a, uint32(bE)))
											*(*int64)(unsafe.Add(a, uint32(q))) = eh
											aw = av + bD
											c5 = *(*int32)(unsafe.Add(a, uint32(aw)))
											c6 = Fn4148(m, q, c5+1)
											a = m.M
											if c6 == N {
												ax = N
											} else {
												bF = *(*int32)(unsafe.Add(a, uint32(q)))
												*(*int32)(unsafe.Add(a, uint32(bE))) = bF
												c7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
												*(*int32)(unsafe.Add(a, uint32(av+12))) = c7
												bG = *(*int32)(unsafe.Add(a, uint32(aw)))
												bH = bG + 1
												*(*int32)(unsafe.Add(a, uint32(aw))) = bH
												if bH == 0 {
													ax = N
												} else {
													O = bF + bG*44
													*(*int32)(unsafe.Add(a, uint32(O))) = 29
													*(*int32)(unsafe.Add(a, uint32(O+4))) = c3
													ei = *(*int64)(unsafe.Add(a, uint32(bC)))
													*(*int64)(unsafe.Add(a, uint32(O+8))) = ei
													ej = *(*int64)(unsafe.Add(a, uint32(bC)+8))
													*(*int64)(unsafe.Add(a, uint32(O+16))) = ej
													ax = 0
												}
											}
											m.G0 = q + 16
											if ax == -1 {
												c = N
											} else {
												c8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
												c9 = *(*int32)(unsafe.Add(a, uint32(c8+28)))
												bI = c9 + 20
												da = *(*int32)(unsafe.Add(a, uint32(bI)))
												t = da + 1
												*(*int32)(unsafe.Add(a, uint32(bI))) = t
												if t == -1 {
													c = -1
												} else {
													db = *(*int32)(unsafe.Add(a, uint32(l0+48)))
													ay = *(*int32)(unsafe.Add(a, uint32(db+28)))
													dc = 0
													ek = *(*int64)(unsafe.Add(a, _consts[47]))
													*(*int64)(unsafe.Add(a, uint32(b)+24)) = ek
													el = *(*int64)(unsafe.Add(a, _consts[48]))
													*(*int64)(unsafe.Add(a, uint32(b)+16)) = el
													P = -1
													az = 16
													bJ = b + az
													dd = m.G0
													r = dd - az
													m.G0 = r
													*(*int64)(unsafe.Add(a, uint32(r)+8)) = 429496729644
													bK = ay + 8
													em = *(*int64)(unsafe.Add(a, uint32(bK)))
													*(*int64)(unsafe.Add(a, uint32(r))) = em
													aA = ay + az
													de = *(*int32)(unsafe.Add(a, uint32(aA)))
													df = Fn4148(m, r, de+1)
													a = m.M
													if df == P {
														aB = P
													} else {
														bL = *(*int32)(unsafe.Add(a, uint32(r)))
														*(*int32)(unsafe.Add(a, uint32(bK))) = bL
														dg = *(*int32)(unsafe.Add(a, uint32(r)+4))
														*(*int32)(unsafe.Add(a, uint32(ay+12))) = dg
														bM = *(*int32)(unsafe.Add(a, uint32(aA)))
														bN = bM + 1
														*(*int32)(unsafe.Add(a, uint32(aA))) = bN
														if bN == 0 {
															aB = P
														} else {
															Q = bL + bM*44
															*(*int32)(unsafe.Add(a, uint32(Q))) = 260
															*(*int32)(unsafe.Add(a, uint32(Q+4))) = t
															en = *(*int64)(unsafe.Add(a, uint32(bJ)))
															*(*int64)(unsafe.Add(a, uint32(Q+8))) = en
															eo = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
															*(*int64)(unsafe.Add(a, uint32(Q+16))) = eo
															aB = 0
														}
													}
													m.G0 = r + 16
													if aB == -1 {
														c = P
													} else {
														dh = *(*int32)(unsafe.Add(a, uint32(l0+48)))
														R = *(*int32)(unsafe.Add(a, uint32(dh+28)))
														di = m.G0
														f = di - 16
														m.G0 = f
														bO = R + 28
														S = *(*int32)(unsafe.Add(a, uint32(bO)))
														*(*int64)(unsafe.Add(a, uint32(f)+8)) = 42949672964
														*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
														bP = R + 24
														dj = *(*int32)(unsafe.Add(a, uint32(bP)))
														*(*int32)(unsafe.Add(a, uint32(f))) = dj
														bQ = -1
														dk = Fn4148(m, f, l1)
														a = m.M
														if dk == bQ {
															bU = bQ
														} else {
															aC = *(*int32)(unsafe.Add(a, uint32(f)))
															*(*int32)(unsafe.Add(a, uint32(bP))) = aC
															bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
															*(*int32)(unsafe.Add(a, uint32(bO))) = bR
															if bR <= S {
															} else {
																bS = S
																aD = aC + S<<2
																for {
																	*(*int32)(unsafe.Add(a, uint32(aD))) = -111
																	bT = bS + 1
																	dl = *(*int32)(unsafe.Add(a, uint32(R+28)))
																	if bT < dl {
																		bS = bT
																		aD = aD + 4
																		continue
																	}
																	break
																	break
																}
															}
															dm = *(*int32)(unsafe.Add(a, uint32(R+16)))
															*(*int32)(unsafe.Add(a, uint32(aC+l1<<2))) = dm
															bU = 0
														}
														m.G0 = f + 16
														if bU == -1 {
															c = -1
														} else {
															dn = 0
															ep = *(*int64)(unsafe.Add(a, _consts[47]))
															*(*int64)(unsafe.Add(a, uint32(b)+8)) = ep
															eq = *(*int64)(unsafe.Add(a, _consts[48]))
															*(*int64)(unsafe.Add(a, uint32(b))) = eq
															aE = -1
															do = m.G0
															d = do - 48
															m.G0 = d
															dp = Fn4261(m, l0)
															a = m.M
															er = *(*int64)(unsafe.Add(a, uint32(b)+8))
															*(*int64)(unsafe.Add(a, uint32(d)+40)) = er
															es = *(*int64)(unsafe.Add(a, uint32(b)))
															*(*int64)(unsafe.Add(a, uint32(d)+32)) = es
															dq = Fn5004(m, dp, 57, 3, d+32)
															a = m.M
															if dq == aE {
																aF = aE
															} else {
																dr = Fn4261(m, l0)
																a = m.M
																et = *(*int64)(unsafe.Add(a, uint32(b)+8))
																*(*int64)(unsafe.Add(a, uint32(d)+24)) = et
																eu = *(*int64)(unsafe.Add(a, uint32(b)))
																*(*int64)(unsafe.Add(a, uint32(d)+16)) = eu
																bV = -1
																ds = Fn5004(m, dr, 27, 0, d+16)
																a = m.M
																if ds == bV {
																	aF = bV
																} else {
																	dt = Fn4261(m, l0)
																	a = m.M
																	ev = *(*int64)(unsafe.Add(a, uint32(b)+8))
																	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ev
																	ew = *(*int64)(unsafe.Add(a, uint32(b)))
																	*(*int64)(unsafe.Add(a, uint32(d))) = ew
																	bW = -1
																	du = Fn5004(m, dt, 104, 1, d)
																	a = m.M
																	if du == bW {
																		bX = bW
																	} else {
																		bX = 0
																	}
																	aF = bX
																}
															}
															m.G0 = d + 48
															if aF == -1 {
																c = aE
															} else {
																dv = *(*int32)(unsafe.Add(a, uint32(l0+48)))
																T = *(*int32)(unsafe.Add(a, uint32(dv+28)))
																dw = m.G0
																g = dw - 16
																m.G0 = g
																bY = T + 28
																U = *(*int32)(unsafe.Add(a, uint32(bY)))
																*(*int64)(unsafe.Add(a, uint32(g)+8)) = 42949672964
																*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
																bZ = T + 24
																dx = *(*int32)(unsafe.Add(a, uint32(bZ)))
																*(*int32)(unsafe.Add(a, uint32(g))) = dx
																b0 = -1
																dy = Fn4148(m, g, t)
																a = m.M
																if dy == b0 {
																	b4 = b0
																} else {
																	aG = *(*int32)(unsafe.Add(a, uint32(g)))
																	*(*int32)(unsafe.Add(a, uint32(bZ))) = aG
																	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
																	*(*int32)(unsafe.Add(a, uint32(bY))) = b1
																	if b1 <= U {
																	} else {
																		b2 = U
																		aH = aG + U<<2
																		for {
																			*(*int32)(unsafe.Add(a, uint32(aH))) = -111
																			b3 = b2 + 1
																			dz = *(*int32)(unsafe.Add(a, uint32(T+28)))
																			if b3 < dz {
																				b2 = b3
																				aH = aH + 4
																				continue
																			}
																			break
																			break
																		}
																	}
																	dA = *(*int32)(unsafe.Add(a, uint32(T+16)))
																	*(*int32)(unsafe.Add(a, uint32(aG+t<<2))) = dA
																	b4 = 0
																}
																m.G0 = g + 16
																if b4 == -1 {
																	b5 = -1
																} else {
																	b5 = 0
																}
																c = b5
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
				}
			}
		}
	}
	m.G0 = b + 176
	return c
}
func Fn4281(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, aD, ad, o, aE, i, p, ae, aF, aG, aH, e, aI, aJ, aK, aL int32
	var aM, aN, aO, q, af, ag, b, f, H, ah, ai, aj, c, j, aP, ak int32
	var r, I, k, s, al, J, am, an, l, aQ, t, aR, ao, K, L, N int32
	var O, P, aS, n, d, Q, ap, u, aq, ar, R, v, w, S, x, T int32
	var U, as, at, V, y, z, A, au, av, aT, aU, W, X, B, aw, aV int32
	var ax, C, Y, Z, ay, az, aa, D, E, F, ab, aA, aB, ac, aW, aX int32
	var aC, aY, aZ, a0, G, g int32
	_, _, _ = aN, aQ, aU
	h = 0
	aD = m.G0
	ad = 16
	o = aD - ad
	m.G0 = o
	aE = m.G0
	i = aE - ad
	m.G0 = i
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if l0 == h {
		goto k
	}
	e = Fn2348(m, l0, 16822644)
	a = m.M
	if e != 0 {
		goto l
	}
	b = 0
b:
	m.G0 = i + 16
	if b == 0 {
		g = h
		goto a
	}
	f = Fn3380(m, b, o+12)
	a = m.M
	if f != 0 {
		goto m
	}
	H = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		g = H
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		g = H
		goto a
	}
	Fn2323(m, b)
	a = m.M
	g = H
a:
	m.G0 = o + 16
	return g
k:
	ae = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if ae == 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if aF != 0 {
		b = 0
		goto b
	}
n:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4466(m, p, aH, 16896653)
	a = m.M
	b = aG
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	aI = Fn2373(m, e)
	a = m.M
	if aI != 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[9]))
	aN = Fn4459(m, p, aM, 16904163, i)
	a = m.M
	q = aL
p:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		b = q
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		b = q
		goto b
	}
	Fn2323(m, e)
	a = m.M
	b = q
	goto b
o:
	aO = Fn910(m, p, e, h, h)
	a = m.M
	q = aO
	goto p
m:
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = f + aj
	if uint32(c) <= uint32(f) {
		r = f
		goto c
	}
	j = f
q:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aP == 10 {
		goto r
	}
	ak = j + 1
	if uint32(c) <= uint32(ak) {
		goto s
	}
	j = ak
	goto q
c:
	if uint32(c) <= uint32(r) {
		N = 2147483647
		goto t
	}
	I = r
	k = 2147483647
u:
	s = 0
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(I+s))))
	if al == 32 {
		s = s + 1
		goto v
	}
	J = s + 0
	if k < J {
		goto w
	}
	am = J
x:
	if al == 10 {
		goto y
	}
	an = am
z:
	l = J + I
	aQ = base.B2i32(uint32(c) <= uint32(l))
	if uint32(c) <= uint32(l) {
		K = l
		goto A
	}
	t = l
B:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aR == 10 {
		goto C
	}
	ao = t + 1
	if uint32(ao) < uint32(c) {
		t = ao
		goto B
	}
C:
	K = t + 1
A:
	if uint32(c) <= uint32(l) {
		goto D
	}
	L = an
E:
	if uint32(K) < uint32(c) {
		I = K
		k = L
		goto u
	}
	N = L
t:
	O = 0
F:
	P = O + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f+O))))
	if aS == 32 {
		O = P
		goto F
	}
	if N == 2147483647 {
		goto G
	}
	n = N
H:
	if P != 1 {
		goto e
	}
	if n != 0 {
		goto e
	}
	g = b
	goto a
s:
	r = j + 1
	goto c
r:
	r = j + 1
	goto c
w:
	am = k
	goto x
y:
	an = k
	goto z
D:
	L = k
	goto E
G:
	n = 0
	goto H
e:
	d = Fn2579(m, aj)
	a = m.M
	if d == 0 {
		goto I
	}
	Q = f + P
	ap = Q + -1
	if uint32(c) <= uint32(ap) {
		v = d
		w = ap
		goto J
	}
	u = 0
K:
	aq = Q + u
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+-1))))
	*(*uint8)(unsafe.Add(a, uint32(d+u))) = uint8(ar)
	R = u + 1
	if ar == 10 {
		goto L
	}
	if uint32(aq) < uint32(c) {
		u = R
		goto K
	}
L:
	v = d + R
	w = Q + R + -1
J:
	if uint32(c) <= uint32(w) {
		ab = v
		goto f
	}
	if 0 < n {
		goto M
	}
	S = v
	x = w
N:
	if uint32(c) <= uint32(x) {
		z = S
		A = x
		goto g
	}
	T = S
	U = x
O:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(as)
	at = 1
	V = T + at
	y = U + at
	if as == 10 {
		z = V
		A = y
		goto g
	}
	if uint32(y) < uint32(c) {
		T = V
		U = y
		goto O
	}
	z = V
	A = y
g:
	if uint32(A) < uint32(c) {
		S = z
		x = A
		goto N
	}
	ab = z
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	if aB != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	ac = ab - d
	if -1 < ac {
		goto P
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, aX, 16884045)
	a = m.M
	G = aW
d:
	Fn2582(m, d)
	a = m.M
	g = G
	goto a
M:
	W = v
	X = w
Q:
	B = X
	aw = n
R:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aV != 32 {
		C = B
		goto S
	}
	ax = aw + -1
	if ax != 0 {
		B = B + 1
		aw = ax
		goto R
	}
	C = X + n
S:
	if uint32(c) <= uint32(C) {
		E = W
		F = C
		goto i
	}
	Y = W
	Z = C
T:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(ay)
	az = 1
	aa = Y + az
	D = Z + az
	if ay == 10 {
		E = aa
		F = D
		goto i
	}
	if uint32(D) < uint32(c) {
		Y = aa
		Z = D
		goto T
	}
	E = aa
	F = D
i:
	if uint32(F) < uint32(c) {
		W = E
		X = F
		goto Q
	}
	ab = E
	goto f
I:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		goto j
	}
	Fn2323(m, b)
	a = m.M
j:
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = Fn1228(m, aT)
	a = m.M
	g = 0
	goto a
P:
	if d != 0 {
		aC = 0
		aY = Fn3308(m, d, ac, 1, aC, aC)
		a = m.M
		G = aY
		goto d
	}
	if ac == 0 {
		G = 19697544
		goto d
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4467(m, a0, 16884097)
	a = m.M
	G = aZ
	goto d
}
func Fn4391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, d, am, an, ao, o, ap, H, aq, ar, p, bI, c, Z, as, bJ int32
	var at, bK, au, bL, av, bM, aa, bN, bO, bP, bQ, ab, aw, I, q, bR int32
	var ax, bS, J, K, ay, az, bT, bU, f, L, ac, aA, bV, bW, r, aB int32
	var bX, aC, aD, bY, ad, aE, N, aF, aG, s, aH, aI, t, bZ, aJ, aK int32
	var ae, O, aL, aM, P, Q, b0, j, R, b1, b2, b3, b4, S, b5, b6 int32
	var b7, b8, aN, b9, ca, aO, cb, cc, aP, cd, ce, cf, cg, k, aQ, aR int32
	var aS, l, aT, ch, ci, aU, cj, aV, ck, cl, cm, aW, aX, af, aY, aZ int32
	var T, ag, cn, b, U, co, cp, cq, cr, cs, e, ct, u, a0, cu, a1 int32
	var cv, ah, ai, cw, a2, a3, v, cx, a4, a5, a6, cy, a7, w, cz, a8 int32
	var cA, cB, cC, a9, g, x, cD, cE, y, ba, bb, cF, cG, aj, z, cH int32
	var bc, bd, cI, be, bf, bg, cJ, V, h, W, A, bh, bi, bj, ak, bk int32
	var cK, cL, cM, cN, cO, cP, bl, B, bm, bn, bo, bp, C, D, bq, br int32
	var E, bs, bt, bu, i, bv, bw, cQ, cR, bx, cS, n, X, by, F, cT int32
	var cU, Y, bz, bA, bB, bC, bD, al, bE, bF, bG, G int32
	_, _, _, _ = bU, b4, b8, cN
	bH = m.G0
	d = bH - 32
	m.G0 = d
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if am != 19578504 {
		goto C
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ao {
		P = l1
		Q = an
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao + 1
	P = l1
	Q = an
s:
	if l2 == 0 {
		goto D
	}
	aQ = P
	aR = Q
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aS == 0 {
		goto F
	}
	l = aS
G:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(l+38))))
	if 2 < aT {
		goto H
	}
	if aT == 1 {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l+28)))
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = ci & -2
	cj = *(*int32)(unsafe.Add(a, uint32(aU+120)))
	if uint32(aU+cj<<1+128) <= uint32(ch) {
		goto t
	}
H:
	aV = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aV != 0 {
		l = aV
		goto G
	}
F:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+3844)))
	aW = cl
I:
	aX = aW
	af = aQ
	aY = aR
J:
	if aY != 0 {
		b = af
		goto K
	}
	aZ = aX
	T = af
L:
	ag = 0
	cn = Fn1013(m, l0, T, ag, ag, aZ)
	a = m.M
	if cn < ag {
		E = T
		goto u
	}
	b = T
K:
	U = 16925029
	co = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if 0 < co {
		x = U
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if 0 < cp {
		x = U
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if 0 < cq {
		x = U
		goto e
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	if cr&12 != 0 {
		x = U
		goto e
	}
	cs = m.G0
	e = cs - 16
	m.G0 = e
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if ct&928 != 0 {
		g = 0
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a0 = b + 12
	cu = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = Fn2793(m, cu)
	a = m.M
	if a1 < 1 {
		goto M
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a0)))
	ah = cv + 16
	ai = 0
N:
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cw == 19619644 {
		goto O
	}
	a2 = ai + 1
	if a1 != a2 {
		ah = ah + 4
		ai = a2
		goto N
	}
	a3 = 1
	if a3 <= u {
		goto v
	}
	g = a3
b:
	m.G0 = e + 16
	if g != 0 {
		goto P
	}
	x = 16787071
e:
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[2]))
	y = Fn3310(m, x)
	a = m.M
	if y == cD {
		goto j
	}
	Fn4458(m, l0, cE, y)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto j
	}
	Fn2323(m, y)
	a = m.M
j:
	E = b
u:
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bs {
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	if bt != 0 {
		goto c
	}
	Fn2323(m, E)
	a = m.M
c:
	bu = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = 16787045
	bw = Fn9540(m, bv)
	a = m.M
	if -1 < bw {
		goto Q
	}
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, cR, 16876201)
	a = m.M
	n = cQ
R:
	if n == 0 {
		goto k
	}
	X = Fn4461(m, l0)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if by != -5524 {
		goto S
	}
	Fn4479(m)
	a = m.M
T:
	cU = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = cU
l:
	Fn4458(m, l0, Y, n)
	a = m.M
	Fn4486(m, l0, X)
	a = m.M
	if i == 0 {
		goto U
	}
	bz = Fn4461(m, l0)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bA + 1
V:
	Fn1185(m, bz, i)
	a = m.M
	Fn4451(m, l0, bz)
	a = m.M
U:
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto k
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto k
	}
	Fn2323(m, n)
	a = m.M
k:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		G = -1
		goto f
	}
	al = -1
	bE = bD + al
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		G = al
		goto f
	}
	bF = al
	bG = i
W:
	Fn2323(m, bG)
	a = m.M
	G = bF
f:
	m.G0 = d + 32
	return G
D:
	aX = 0
	af = P
	aY = Q
	goto J
X:
	b0 = m.G0
	j = b0 - 32
	m.G0 = j
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if R == 0 {
		goto w
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+87))))
	if b2&32 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	b3 = *(*int32)(unsafe.Add(a, _consts[9]))
	b4 = Fn4459(m, l0, b3, 16959994, j+16)
	a = m.M
	k = -1
d:
	m.G0 = j + 32
	if 0 <= k {
		aQ = o
		aR = 1
		goto E
	}
	E = o
	goto u
C:
	if am != 19605664 {
		goto Y
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
Z:
	if l2 != 0 {
		goto X
	}
	aZ = 0
	T = o
	goto L
Y:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 64424509696
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	aq = 16976304
	ar = d + 24
	p = d + 20
	bI = m.G0
	c = bI - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	Z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	as = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	if as&268435456 == H {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bJ | 2048
	at = Fn3380(m, l1, c+60)
	a = m.M
	if at == 0 {
		f = H
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = bK
	q = at
m:
	bR = Fn9540(m, q)
	a = m.M
	if bR == I {
		f = q
		goto a
	}
	ax = 0
	bS = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn4467(m, bS, 16816769)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if J == ax {
		f = ax
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		f = K
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = az
	if az != 0 {
		f = K
		goto a
	}
	Fn2323(m, J)
	a = m.M
	f = K
a:
	m.G0 = c + 64
	if f != 0 {
		goto ab
	}
	L = 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(ac+84)))
	if aA&268435456 != 0 {
		r = L
		goto g
	}
	if ac == 19573120 {
		r = L
		goto g
	}
	if aA&134217728 != 0 {
		r = L
		goto g
	}
	bV = Fn2866(m, ac, 19573120)
	a = m.M
	if bV != 0 {
		r = L
		goto g
	}
	bW = Fn517(m, l1)
	a = m.M
	r = base.B2i32(bW != 0)
g:
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	aB = 0
	bX = *(*int32)(unsafe.Add(a, _consts[9]))
	aC = 16
	aD = d + aC
	bY = m.G0
	ad = bY - aC
	m.G0 = ad
	aE = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aD
	if N == aB {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aG
	if aG != 0 {
		goto n
	}
	Fn2323(m, N)
	a = m.M
n:
	s = Fn3324(m, 16958582, aD)
	a = m.M
	if s == 0 {
		goto o
	}
	Fn4458(m, l0, bX, s)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto o
	}
	Fn2323(m, s)
	a = m.M
o:
	m.G0 = ad + 16
	goto c
ab:
	t = Fn3373(m, 16977969)
	a = m.M
	if t != 0 {
		goto ac
	}
	ae = 0
ad:
	O = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if O == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aM
	if aM != 0 {
		goto p
	}
	Fn2323(m, O)
	a = m.M
p:
	if ae == 0 {
		goto c
	}
	P = ae
	Q = l2 ^ 1
	goto s
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	bT = *(*int32)(unsafe.Add(a, _consts[9]))
	bU = Fn4454(m, bT, 16796429, c)
	a = m.M
	f = aa
	goto a
aa:
	if as&134217728 != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		*(*int32)(unsafe.Add(a, uint32(c)+60)) = au
		I = au
		q = l1 + 16
		goto m
	}
	if Z == 19573120 {
		goto af
	}
	bL = Fn2866(m, Z, 19573120)
	a = m.M
	if bL == 0 {
		goto ag
	}
af:
	av = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = av
	bM = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	I = av
	q = bM
	goto m
ag:
	aa = 0
	bN = Fn524(m, l1, c+16, aa)
	a = m.M
	if bN != 0 {
		goto ae
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bQ = Fn770(m, bO, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	Fn519(m, c+16)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if ab == 0 {
		f = aa
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aw
	I = aw
	q = ab + 16
	goto m
ac:
	bZ = Fn5404(m, f, t, 257, d+24, 0, 0)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto x
	}
	Fn2323(m, t)
	a = m.M
x:
	ae = bZ
	goto ad
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if S == 0 {
		goto ah
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+87))))
	if b6&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = S
		b7 = *(*int32)(unsafe.Add(a, _consts[9]))
		b8 = Fn4459(m, l0, b7, 16959970, j)
		a = m.M
		k = -1
		goto d
	}
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if aN == 0 {
		goto ai
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	if !(b9 < 1) {
		ca = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4466(m, l0, ca, 16924740)
		a = m.M
		k = -1
		goto d
	}
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if aO == 0 {
		goto aj
	}
	cb = Fn2007(m, aO)
	a = m.M
	if !(cb < 1) {
		cc = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4466(m, l0, cc, 16924732)
		a = m.M
		k = -1
		goto d
	}
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if aP == 0 {
		goto ak
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	if !(cd < 1) {
		ce = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4466(m, l0, ce, 16925058)
		a = m.M
		k = -1
		goto d
	}
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	cg = Fn1013(m, l0, cf, 0, R, S)
	a = m.M
	k = cg >> 31
	goto d
t:
	cm = *(*int32)(unsafe.Add(a, uint32(l+16)))
	aW = cm
	goto I
P:
	cF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cF == 19578504 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	cG = m.G0
	aj = cG - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = d
	z = Fn3324(m, 16959592, d)
	a = m.M
	if z == 0 {
		goto q
	}
	cH = Fn4461(m, l0)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bc != -5524 {
		goto am
	}
	Fn4479(m)
	a = m.M
an:
	cI = *(*int32)(unsafe.Add(a, _consts[9]))
	be = cI
ao:
	Fn4458(m, l0, be, z)
	a = m.M
	Fn4486(m, l0, cH)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto q
	}
	Fn2323(m, z)
	a = m.M
q:
	m.G0 = aj + 16
	D = -1
y:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bq {
		G = D
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	if br == 0 {
		bF = D
		bG = b
		goto W
	}
	G = D
	goto f
h:
	g = 1
	goto b
v:
	w = 0
ap:
	Fn4939(m, e+14, b, w)
	a = m.M
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if cz != 33 {
		goto aq
	}
	Fn4939(m, e+12, b, w+-1)
	a = m.M
	a8 = 0
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if cA != 80 {
		g = a8
		goto b
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if cB&255 != 7 {
		g = a8
		goto b
	}
aq:
	cC = Fn4938(m, b, w)
	a = m.M
	a9 = cC + w
	if a9 < u {
		w = a9
		goto ap
	}
	goto h
M:
	if u < 1 {
		goto h
	}
	goto v
O:
	if u < 1 {
		goto h
	}
	v = 0
ar:
	Fn4939(m, e+14, b, v)
	a = m.M
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	if cx != 33 {
		goto z
	}
	Fn4939(m, e+12, b, v+-1)
	a = m.M
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if a5 != 80 {
		goto as
	}
	if a4 == 7 {
		goto z
	}
as:
	a6 = 0
	if a5 != 81 {
		g = a6
		goto b
	}
	if a4 != ai {
		g = a6
		goto b
	}
z:
	cy = Fn4938(m, b, v)
	a = m.M
	a7 = cy + v
	if a7 < u {
		v = a7
		goto ar
	}
	goto h
al:
	cJ = m.G0
	V = cJ - 16
	m.G0 = V
	h = Fn5101(m, b, 6)
	a = m.M
	if h != 0 {
		goto at
	}
	W = Fn4461(m, l0)
	a = m.M
	A = Fn3310(m, 16929077)
	a = m.M
	if A == 0 {
		goto r
	}
	Fn4368(m, l0, W, 0, A)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	if bi != 0 {
		goto r
	}
	Fn2323(m, A)
	a = m.M
r:
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bj {
		C = -1
		goto i
	}
	ak = -1
	bk = bj + ak
	*(*int32)(unsafe.Add(a, uint32(W))) = bk
	if bk == 0 {
		bo = ak
		bp = W
		goto A
	}
	C = ak
i:
	m.G0 = V + 16
	if 0 <= C {
		goto au
	}
	D = -1
	goto y
am:
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[50])))
	if bd != 0 {
		be = bd
		goto ao
	}
	goto an
au:
	*(*int32)(unsafe.Add(a, uint32(l3+16))) = 1757
	D = 0
	goto y
A:
	Fn2323(m, bp)
	a = m.M
	C = bo
	goto i
at:
	cK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+87))))
	if cL&8 != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = h
	cM = *(*int32)(unsafe.Add(a, _consts[9]))
	cN = Fn4454(m, cM, 16959418, V)
	a = m.M
	B = -1
B:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		C = B
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		C = B
		goto i
	}
	bo = B
	bp = h
	goto A
av:
	cO = Fn4364(m, l0, h, 8, 1758, l3)
	a = m.M
	if !(0 <= cO) {
		B = -1
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cP != 0 {
		goto aw
	}
	bl = -1
ax:
	B = bl
	goto B
aw:
	bl = 0
	goto ax
Q:
	bx = 0
	cS = Fn3308(m, bv, bw, 1, bx, bx)
	a = m.M
	n = cS
	goto R
S:
	F = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[50])))
	if F == 0 {
		goto T
	}
	if X == 0 {
		Y = F
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if cT != F {
		Y = F
		goto l
	}
	Fn4451(m, l0, X)
	a = m.M
	Y = F
	goto l
}
func Fn4475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, ar, D, v, b, E, F, G, c, as, at, au, d, av, aw, H int32
	var p, I, J, K, L, N, O, P, Q, e, f, R, ax, S, T, U int32
	var V, ay, W, X, az, aA, Y, aB, i, Z, aa, q, j, ab, w, ac int32
	var k, ad, ae, af, x, ag, r, y, h, aC, ah, z, A, aD, s, aE int32
	var ai, aF, l, aj, ak, n, t, al, am, an, B, ao, aG, aH, ap, aq int32
	var aI, o, aJ, aK, aL, aM, aN, g, u, aO, aP, aQ, aR int32
	C = l0 + 44
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ar + 1
	D = l0 + 88
	v = 34
o:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E != 0 {
		c = E
		goto h
	}
	F = 19619644
	G = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < G {
		c = F
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = G + 1
	c = F
h:
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	at = *(*int32)(unsafe.Add(a, uint32(as+84)))
	if at <= -1 {
		goto q
	}
	e = b
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
p:
	R = l0 + 44
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ax + -1
	return
r:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if r == y {
		g = y
		goto a
	}
	if h == 0 {
		g = y
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(aC+84)))
	if ah&67108864 == 0 {
		goto s
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = Fn4006(m, A, 2)
	a = m.M
	if aD == z {
		goto t
	}
	s = A + 88
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	aF = *(*int32)(unsafe.Add(a, _consts[43]))
	l = Fn3310(m, 16900528)
	a = m.M
	if l == ai {
		goto f
	}
	Fn4458(m, A, aF, l)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto f
	}
	Fn2323(m, l)
	a = m.M
f:
	n = 0
	Fn4471(m, 16900479, n)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if t == n {
		g = n
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		g = n
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		g = n
		goto a
	}
	Fn2323(m, t)
	a = m.M
	u = 0
g:
	if u != 0 {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	aP = Fn9480(m, aO)
	a = m.M
	Fn5228(m, aP, 1, 16854649, 16990457, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto j
	}
	Fn2323(m, b)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto k
	}
	Fn2323(m, c)
	a = m.M
k:
	if v != 3 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, _consts[43]))
	W = 16853933
	X = Fn9540(m, W)
	a = m.M
	if -1 < X {
		goto v
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aA, 16876201)
	a = m.M
	i = az
w:
	if i == 0 {
		goto d
	}
	Fn4458(m, l0, ay, i)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	if q == ab {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	k = *(*int32)(unsafe.Add(a, uint32(q+20)))
	if k == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ad + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	if j == 0 {
		goto c
	}
	if k == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto c
	}
	Fn2323(m, j)
	a = m.M
c:
	ag = v + -1
	if ag != 0 {
		v = ag
		goto o
	}
	goto r
q:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+87))))
	if au&64 == 0 {
		e = b
		f = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if av&64 == 0 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn617(m, aw, d, b)
	a = m.M
	if H < 0 {
		goto i
	}
	if H != 0 {
		goto A
	}
z:
	p = Fn4453(m, b, c)
	a = m.M
	if p == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		e = b
		f = p
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J == 0 {
		O = c
		P = b
		Q = p
		goto n
	}
	e = b
	f = p
	goto b
n:
	Fn2323(m, O)
	a = m.M
	e = P
	f = Q
	goto b
A:
	if d == b {
		e = b
		f = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(L <= 1073741823) {
		e = d
		f = c
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		e = d
		f = c
		goto b
	}
	O = b
	P = d
	Q = c
	goto n
v:
	Y = 0
	aB = Fn3308(m, W, X, 1, Y, Y)
	a = m.M
	i = aB
	goto w
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	goto c
x:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	if j == x {
		goto c
	}
	goto m
u:
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	aR = Fn9480(m, aQ)
	a = m.M
	Fn5228(m, aR, 1, 16854649, 16987145, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = g
	goto g
s:
	aq = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if aI&64 != 0 {
		goto C
	}
	o = r
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+84)))
	if -1 < aK {
		goto e
	}
	if -1 < ah {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if aL&1073741824 == 0 {
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if aM&64 == 0 {
		goto e
	}
	aN = Fn2866(m, o, h)
	a = m.M
	u = aN
	goto g
t:
	an = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if an < 1 {
		g = z
		goto a
	}
	B = h + 16
	ao = an
E:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	aH = Fn4470(m, r, aG)
	a = m.M
	if aH != 0 {
		goto F
	}
	ap = ao + -1
	if ap == 0 {
		g = z
		goto a
	}
	B = B + 4
	ao = ap
	goto E
F:
	u = 1
	goto g
e:
	g = base.B2i32(o == h)
	goto a
C:
	o = aq
	goto D
}
func Fn4650(m *base.Module, l0 int32) {
	a := m.M
	var bh, o, bi, bj, af, p, c, b, bk, z, ag, ah, bl, ai, bm, aj int32
	var ak, k, bn, al, am, an, bo, e, bp, bq, br, ao, bs, bt, ap, bu int32
	var q, A, bv, aq, bw, bx, ar, by, as, bz, at, au, B, av, C, D int32
	var E, f, aw, ax, F, ay, az, bA, aA, aB, bB, r, bC, d, bD, G int32
	var aC, aD, bE, aE, aF, bF, aG, bG, H, bH, bI, bJ, I, g, aH, aI int32
	var J, s, K, bK, aJ, bL, bM, aK, bN, aL, aM, aN, L, aO, N, O int32
	var P, h, aP, aQ, Q, aR, bO, t, R, bP, aS, bQ, bR, aT, bS, aU int32
	var bT, aV, aW, S, aX, T, U, V, i, aY, aZ, W, a0, a1, u, bU int32
	var a2, bV, bW, bX, v, bY, bZ, b0, b1, b2, b3, b4, a3, X, Y, l int32
	var n, b5, a4, a5, w, x, a6, y, Z, b6, a7, b7, b8, a8, b9, a9 int32
	var ca, ba, bb, aa, bc, ab, ac, ad, j, bd, be, ae, bf, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, bg int64
	_, _, _, _, _, _, _ = bq, br, bx, bM, bR, b5, b8
	bh = m.G0
	o = bh - 16
	m.G0 = o
	bi = *(*int32)(unsafe.Add(a, _consts[51]))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if base.B2i32(bj == 3) == 0 {
		goto r
	}
	Fn5317(m, l0)
	a = m.M
	Fn5700(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	af = 8
	p = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	c = *(*int32)(unsafe.Add(a, uint32(p+af)))
	b = c + 64
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bk&15 != 0 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z != 0 {
		goto t
	}
	ag = 10
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ah = 0
	if z == ah {
		ai = ah
		goto v
	}
s:
	bl = Fn9359(m, b, 0)
	a = m.M
	ai = bl
v:
	if ai != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	bm = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bm == 0 {
		goto b
	}
	aj = c + 12
	ak = c + 8
	k = 0
x:
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	am = 1
	if uint32(am) < uint32(al) {
		goto y
	}
	an = am
z:
	bo = m.G0
	e = bo - 16
	m.G0 = e
	cr = Fn5433(m, base.I64_extend_i32_u(an))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, _consts[52]))
	if bp == 0 {
		goto A
	}
	bq = Fn5452(m, e+8)
	a = m.M
B:
	cs = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bg = Fn5424(m, cs, cr)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bg
	Fn5445(m, bg, o)
	a = m.M
	m.G0 = e + 16
	ao = Fn9355(m, c+16, b, o)
	a = m.M
	if ao == 0 {
		r = k
		goto a
	}
	if ao != 73 {
		goto C
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bs == 0 {
		r = k
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bt != bn {
		r = k
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if base.B2i32(bu == 3) == 0 {
		goto D
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	A = q & 128
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aq = q & 15
	if aq != 0 {
		goto E
	}
	C = 0
	D = 0
c:
	E = c + 68
F:
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if f == f {
		goto G
	}
	aw = f
H:
	*(*int32)(unsafe.Add(a, uint32(E))) = aw
	if f != f {
		goto F
	}
	if aq == 0 {
		goto d
	}
	if A == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = 0
d:
	ax = 0
	if bv != 0 {
		goto I
	}
	if -1 < f {
		F = ax
		goto e
	}
I:
	Fn9345(m, E, 1, A^128)
	a = m.M
	F = ax
e:
	ay = F
J:
	if ay != 0 {
		goto K
	}
	if k == 0 {
		goto L
	}
	az = ap + 12
	bA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bA & -2
L:
	Fn5317(m, l0)
	a = m.M
	Fn5700(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cp = *(*int32)(unsafe.Add(a, _consts[7]))
	cq = Fn9480(m, cp)
	a = m.M
	Fn5228(m, cq, 1, 16869069, 16929899, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cn = *(*int32)(unsafe.Add(a, _consts[7]))
	co = Fn9480(m, cn)
	a = m.M
	Fn5228(m, co, 1, 16869069, 16929899, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cl = *(*int32)(unsafe.Add(a, _consts[7]))
	cm = Fn9480(m, cl)
	a = m.M
	Fn5228(m, cm, 1, 16869069, 16929755, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cj = *(*int32)(unsafe.Add(a, _consts[7]))
	ck = Fn9480(m, cj)
	a = m.M
	Fn5228(m, ck, 1, 16869069, 16930039, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ch = *(*int32)(unsafe.Add(a, _consts[7]))
	ci = Fn9480(m, ch)
	a = m.M
	Fn5228(m, ci, 1, 16869069, 16929716, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cf = *(*int32)(unsafe.Add(a, _consts[7]))
	cg = Fn9480(m, cf)
	a = m.M
	Fn5228(m, cg, 1, 16869069, 16929899, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cd = *(*int32)(unsafe.Add(a, _consts[7]))
	ce = Fn9480(m, cd)
	a = m.M
	Fn5228(m, ce, 1, 16869069, 16930145, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cb = *(*int32)(unsafe.Add(a, _consts[7]))
	cc = Fn9480(m, cb)
	a = m.M
	Fn5228(m, cc, 1, 16869069, 16929867, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ag = z
	goto u
b:
	d = c + 136
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bD&15 != 0 {
		goto R
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G != 0 {
		goto S
	}
	aC = 10
T:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
	aD = 0
	if G == aD {
		aE = aD
		goto U
	}
R:
	bE = Fn9359(m, d, 0)
	a = m.M
	aE = bE
U:
	if aE != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	aF = c + 4
	bF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if l0 == bF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = l0
	aG = c + 12
	bG = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bG + 1
V:
	H = c + 88
	bH = *(*int32)(unsafe.Add(a, uint32(H)))
	if bH != 0 {
		goto W
	}
	bI = Fn9356(m, H, 1)
	a = m.M
	J = bI
f:
	if J != 0 {
		goto P
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	K = s & 128
	bK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = s & 15
	if aJ != 0 {
		goto X
	}
	N = 0
	O = 0
g:
	P = c + 140
Y:
	h = *(*int32)(unsafe.Add(a, uint32(P)))
	if h == h {
		goto Z
	}
	aP = h
aa:
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	if h != h {
		goto Y
	}
	if aJ == 0 {
		goto h
	}
	if K == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(O)+80)) = 0
h:
	aQ = 0
	if bK != 0 {
		goto ab
	}
	if -1 < h {
		Q = aQ
		goto i
	}
ab:
	Fn9345(m, P, 1, K^128)
	a = m.M
	Q = aQ
i:
	aR = Q
ac:
	if aR != 0 {
		goto O
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if base.B2i32(bO == 3) == 0 {
		goto ad
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	R = t & 128
	bP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aS = t & 15
	if aS != 0 {
		goto ae
	}
	T = 0
	U = 0
j:
	V = c + 68
af:
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	if i == i {
		goto ag
	}
	aY = i
ah:
	*(*int32)(unsafe.Add(a, uint32(V))) = aY
	if i != i {
		goto af
	}
	if aS == 0 {
		goto k
	}
	if R == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(U)+80)) = 0
k:
	aZ = 0
	if bP != 0 {
		goto ai
	}
	if -1 < i {
		W = aZ
		goto l
	}
ai:
	Fn9345(m, V, 1, R^128)
	a = m.M
	W = aZ
l:
	a0 = W
aj:
	if a0 != 0 {
		goto N
	}
	a1 = 8
	u = *(*int32)(unsafe.Add(a, uint32(p+a1)))
	bU = *(*int32)(unsafe.Add(a, uint32(u+a1)))
	if bU == 0 {
		goto ak
	}
	a2 = u + 64
	bV = Fn9358(m, a2)
	a = m.M
	if bV != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 0
	bW = Fn9349(m, u+16)
	a = m.M
	if bW != 0 {
		goto am
	}
	bX = Fn9362(m, a2)
	a = m.M
	if bX != 0 {
		goto an
	}
	Fn5317(m, l0)
	a = m.M
	Fn5700(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	goto b
y:
	an = al
	goto z
A:
	br = Fn5448(m, e+8)
	a = m.M
	goto B
a:
	bC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bC != 0 {
		k = r
		goto x
	}
	goto ao
D:
	aA = 1
	aB = ap + 12
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bB | aA
	r = aA
	goto a
E:
	bw = *(*int32)(unsafe.Add(a, _consts[53]))
	if bw == 19951440 {
		goto ap
	}
	bx = Fn9334(m, 19951440)
	a = m.M
ap:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = *(*int32)(unsafe.Add(a, _consts[54]))
	if ar&1073741823 != by {
		F = 63
		goto e
	}
	if q&3 != 1 {
		goto aq
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if as != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = as + -1
		ay = 0
		goto J
	}
aq:
	if A == 0 {
		goto ar
	}
	bz = 80
	*(*int32)(unsafe.Add(a, _consts[55])) = c + bz
ar:
	at = ar << 1 & (q << 29) >> 31 & 2147483647
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(au))) = B
	av = 19951440
	if B == 19951512 {
		C = at
		D = av
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B+-4))) = au
	C = at
	D = av
	goto c
G:
	aw = C
	goto H
S:
	aC = G
	goto T
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bJ == 0 {
		J = 0
		goto f
	}
	I = c + 96
as:
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	if g == g {
		goto at
	}
	aH = g
au:
	*(*int32)(unsafe.Add(a, uint32(I))) = aH
	if g != g {
		goto as
	}
	aI = 0
	Fn9345(m, I, 1, aI)
	a = m.M
	J = aI
	goto f
at:
	aH = g + 1
	goto au
X:
	bL = *(*int32)(unsafe.Add(a, _consts[53]))
	if bL == 19951440 {
		goto av
	}
	bM = Fn9334(m, 19951440)
	a = m.M
av:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, _consts[54]))
	if aK&1073741823 != bN {
		Q = 63
		goto i
	}
	if s&3 != 1 {
		goto aw
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aL != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = aL + -1
		aR = 0
		goto ac
	}
aw:
	if K == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = c + 152
ax:
	aM = aK << 1 & (s << 29) >> 31 & 2147483647
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aN))) = L
	aO = 19951440
	if L == 19951512 {
		N = aM
		O = aO
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(L+-4))) = aN
	N = aM
	O = aO
	goto g
Z:
	aP = N
	goto aa
ad:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 1
	v = l0 + 12
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bY & -2
	bZ = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if bZ != 0 {
		goto ay
	}
	b0 = Fn5698(m)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, _consts[56]))
	if base.B2i32(b0 == b1) == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[57]))
	if b2 == 0 {
		goto m
	}
ay:
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b3 | 4
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	a3 = -256
	X = b4 & a3
	Y = l0 + 12
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	if X == l&a3 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	b5 = base.B2i32(n == l)
	if n == l {
		goto az
	}
	a4 = n
aA:
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4
	if n == l {
		goto n
	}
	a5 = l0 + 12
	w = n
aB:
	x = *(*int32)(unsafe.Add(a, uint32(a5)))
	if x == w {
		goto aC
	}
	a6 = x
aD:
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if x != w {
		w = x
		goto aB
	}
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = y & 128
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = y & 15
	if a7 != 0 {
		goto aE
	}
	ab = 0
	ac = 0
o:
	ad = c + 68
aF:
	j = *(*int32)(unsafe.Add(a, uint32(ad)))
	if j == j {
		goto aG
	}
	bd = j
aH:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd
	if j != j {
		goto aF
	}
	if a7 == 0 {
		goto p
	}
	if Z == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+80)) = 0
p:
	be = 0
	if b6 != 0 {
		goto aI
	}
	if -1 < j {
		ae = be
		goto q
	}
aI:
	Fn9345(m, ad, 1, Z^128)
	a = m.M
	ae = be
q:
	bf = ae
aJ:
	if bf != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = bi
	m.G0 = o + 16
	return
ae:
	bQ = *(*int32)(unsafe.Add(a, _consts[53]))
	if bQ == 19951440 {
		goto aK
	}
	bR = Fn9334(m, 19951440)
	a = m.M
aK:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bS = *(*int32)(unsafe.Add(a, _consts[54]))
	if aT&1073741823 != bS {
		W = 63
		goto l
	}
	if t&3 != 1 {
		goto aL
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aU != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU + -1
		a0 = 0
		goto aj
	}
aL:
	if R == 0 {
		goto aM
	}
	bT = 80
	*(*int32)(unsafe.Add(a, _consts[55])) = c + bT
aM:
	aV = aT << 1 & (t << 29) >> 31 & 2147483647
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aW))) = S
	aX = 19951440
	if S == 19951512 {
		T = aV
		U = aX
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(S+-4))) = aW
	T = aV
	U = aX
	goto j
ag:
	aY = T
	goto ah
an:
	Fn5245(m, 16868160, 16929899)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn5245(m, 16868160, 16930175)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn5245(m, 16868160, 16929867)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn5245(m, 16869049, 16930582)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	a4 = l&255 | X
	goto aA
aC:
	a6 = w&255 | X
	goto aD
aE:
	b7 = *(*int32)(unsafe.Add(a, _consts[53]))
	if b7 == 19951440 {
		goto aN
	}
	b8 = Fn9334(m, 19951440)
	a = m.M
aN:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = *(*int32)(unsafe.Add(a, _consts[54]))
	if a8&1073741823 != b9 {
		ae = 63
		goto q
	}
	if y&3 != 1 {
		goto aO
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a9 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9 + -1
		bf = 0
		goto aJ
	}
aO:
	if Z == 0 {
		goto aP
	}
	ca = 80
	*(*int32)(unsafe.Add(a, _consts[55])) = c + ca
aP:
	ba = a8 << 1 & (y << 29) >> 31 & 2147483647
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bb))) = aa
	bc = 19951440
	if aa == 19951512 {
		ab = ba
		ac = bc
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aa+-4))) = bb
	ab = ba
	ac = bc
	goto o
aG:
	bd = ab
	goto aH
}
func Fn4786(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, bn, e, g, ab, B, bo, o, ac, bp, bq, p, K, ad, br, q int32
	var bs, ae, af, ag, L, ah, ai, bt, aj, C, ak, al, D, am, bu, r int32
	var bv, an, ao, ap, aq, bw, s, bx, by, t, N, y, E, bz, ar, as int32
	var O, bA, bB, bC, P, bD, bE, at, au, b, bF, bG, h, bH, Q, bI int32
	var bJ, bK, R, av, bL, z, aw, ax, S, bM, F, ay, az, c, aA, bN int32
	var bO, G, aB, aC, H, I, bP, bQ, aD, i, aE, aF, aG, aH, T, aI int32
	var bR, aJ, bS, u, aK, aL, bT, aM, aN, aO, aP, U, j, k, aQ, aR int32
	var bU, bV, aS, aT, aU, V, aV, aW, aX, aY, A, f, bW, v, J, aZ int32
	var a0, bX, l, bY, a1, bZ, a2, a3, a4, a5, b0, b1, b2, b3, n, a6 int32
	var a7, W, a8, b4, b5, a9, b6, X, ba, bb, w, b7, bc, bd, be, bf int32
	var Y, bg, bh, x, bi, bj, bk, Z, bl, bm, d int32
	_, _, _, _, _ = bz, bA, bE, bZ, b3
	aa = 0
	bn = m.G0
	e = bn - 32
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = Fn4787(m, l0, e+12)
	a = m.M
	if ab&6 == 2 {
		d = aa
		goto a
	}
	switch ab {
	default:
	case 1:
		d = aa
		goto a
	case 2:
		B = 16961565
		goto d
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	}
	ap = -1
	aq = e + 12
	bw = m.G0
	s = bw - 32
	m.G0 = s
	bx = *(*int32)(unsafe.Add(a, uint32(e+16)))
	by = *(*int32)(unsafe.Add(a, uint32(e+20)))
	t = Fn5098(m, bx, by)
	a = m.M
	if t != 0 {
		goto C
	}
	Fn4479(m)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(s))) = N
	y = Fn3330(m, 16922611, s)
	a = m.M
	if y == 0 {
		goto D
	}
	E = 0
	bz = Fn4501(m, y, N, E)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		b = E
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	if as != 0 {
		b = E
		goto b
	}
	Fn2323(m, y)
	a = m.M
	b = E
b:
	m.G0 = s + 32
	if b == 0 {
		d = ap
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if bF != 1 {
		goto o
	}
	bG = m.G0
	h = bG - 16
	m.G0 = h
	bH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(bH+3848)))
	if Q != 0 {
		goto E
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn4466(m, g, bJ, 16820272)
	a = m.M
	c = bI
e:
	m.G0 = h + 16
	if c == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aA == 19619052 {
		goto p
	}
	bN = Fn2866(m, aA, 19619052)
	a = m.M
	if bN != 0 {
		goto p
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	G = 0
F:
	aB = 0
	aC = 0
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	if I == aC {
		goto G
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59]))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[60]))) = bQ + -1
	Fn2386(m, I)
	a = m.M
	i = I
H:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+3836)))
	aG = aF + 4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	T = i + -8
	*(*int32)(unsafe.Add(a, uint32(aH))) = T
	aI = i + -4
	bR = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH | bR&3
	*(*int32)(unsafe.Add(a, uint32(i+16))) = aB
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aB
	aJ = aE + 3824
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bS + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG))) = T
	u = i
I:
	if u != 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	if G == 0 {
		goto c
	}
	x = G
j:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto c
	}
	Fn2323(m, x)
	a = m.M
c:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bk {
		d = ap
		goto a
	}
	Z = -1
	bl = bk + Z
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	if bl != 0 {
		d = Z
		goto a
	}
	bm = Z
K:
	Fn2323(m, b)
	a = m.M
	d = bm
a:
	m.G0 = e + 32
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	bo = m.G0
	o = bo - 48
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	ac = o + 12
	Fn3245(m, ac)
	a = m.M
	bp = Fn3325(m, ac, B, e)
	a = m.M
	if -1 < bp {
		goto L
	}
	Fn3249(m, o+12)
	a = m.M
	p = 0
M:
	m.G0 = o + 48
	if p == 0 {
		goto N
	}
	K = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	br = *(*int32)(unsafe.Add(a, _consts[61]))
	q = Fn4499(m, ad, br, p, l0, K, K)
	a = m.M
	if q == K {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q+4)))
	Fn4458(m, ad, bs, q)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto k
	}
	Fn2323(m, q)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		d = -1
		goto a
	}
	L = -1
	ah = ag + L
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		d = L
		goto a
	}
	Fn2323(m, p)
	a = m.M
	d = L
	goto a
B:
	B = 16922611
	goto d
A:
	B = 16961596
	goto d
z:
	B = 16870469
	goto d
N:
	ai = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = bt + 88
	C = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	if C == ai {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = al
	if al != 0 {
		goto l
	}
	Fn2323(m, C)
	a = m.M
l:
	D = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = *(*int32)(unsafe.Add(a, _consts[61]))
	r = Fn4499(m, am, bu, D, l0, D, D)
	a = m.M
	if r == D {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r+4)))
	Fn4458(m, am, bv, r)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto m
	}
	Fn2323(m, r)
	a = m.M
m:
	d = -1
	goto a
L:
	bq = Fn3264(m, o+12)
	a = m.M
	p = bq
	goto M
C:
	bB = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bB != 19578504 {
		goto O
	}
	b = t
	goto b
D:
	Fn4479(m)
	a = m.M
	O = 0
	bA = Fn4501(m, O, N, O)
	a = m.M
	b = O
	goto b
O:
	bC = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bC
	P = 0
	bD = *(*int32)(unsafe.Add(a, _consts[9]))
	bE = Fn4454(m, bD, 16798471, s+16)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		b = P
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		b = P
		goto b
	}
	Fn2323(m, t)
	a = m.M
	b = P
	goto b
o:
	U = 0
	j = Fn4747(m, g, l0)
	a = m.M
	if j == U {
		A = U
		goto f
	}
	k = Fn2277(m, j)
	a = m.M
	aQ = 19699392
	aR = Fn2016(m, k, aQ)
	a = m.M
	if aR != 0 {
		aS = aR
		goto P
	}
	bU = Fn4081(m)
	a = m.M
	bV = Fn1964(m, k, aQ, bU)
	a = m.M
	aS = bV
P:
	if -1 < aS {
		goto Q
	}
	Fn4785(m, g, l0)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		A = U
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	V = 0
	if aU == V {
		aY = V
		goto q
	}
	A = V
f:
	f = A
R:
	if f == 0 {
		goto c
	}
	bW = m.G0
	v = bW - 16
	m.G0 = v
	J = Fn4013(m, b, f, f)
	a = m.M
	if J != 0 {
		goto S
	}
	Fn4785(m, g, l0)
	a = m.M
	n = 0
n:
	m.G0 = v + 16
	if n == 0 {
		x = f
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto r
	}
	Fn2323(m, n)
	a = m.M
r:
	W = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if W == 0 {
		goto T
	}
	a8 = Fn9540(m, W)
	a = m.M
	if -1 < a8 {
		goto U
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, b5, 16876201)
	a = m.M
	X = b4
V:
	if X == 0 {
		x = f
		goto j
	}
	w = X
s:
	b7 = Fn2031(m, f, 16943060, w)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto t
	}
	Fn2323(m, w)
	a = m.M
t:
	if b7 != 0 {
		x = f
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto u
	}
	Fn2323(m, f)
	a = m.M
u:
	Y = 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bg {
		d = Y
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	if bh != 0 {
		d = Y
		goto a
	}
	bm = Y
	goto K
E:
	bK = Fn510(m, Q, l0, h+12)
	a = m.M
	if bK < 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if R == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if av == 19619052 {
		c = R
		goto e
	}
	bL = Fn2866(m, av, 19619052)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bL != 0 {
		c = z
		goto e
	}
	if z == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		goto h
	}
	Fn2323(m, z)
	a = m.M
h:
	S = Fn2262(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	if S == 0 {
		goto g
	}
	bM = Fn512(m, Q, l0, S)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bM == 0 {
		c = F
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = az
	if az != 0 {
		goto g
	}
	Fn2323(m, F)
	a = m.M
g:
	c = 0
	goto e
p:
	bO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	G = bO
	goto F
J:
	bT = Fn2031(m, G, 16942696, u)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto v
	}
	Fn2323(m, u)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto w
	}
	Fn2323(m, c)
	a = m.M
w:
	if bT != 0 {
		goto i
	}
	goto o
W:
	u = aC
	goto I
G:
	aD = Fn4588(m, 19608672)
	a = m.M
	if aD == 0 {
		goto W
	}
	i = aD
	goto H
q:
	Fn2323(m, j)
	a = m.M
	A = aY
	goto f
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aV + 1
X:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(aW <= 1073741823) {
		f = k
		goto R
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		A = k
		goto f
	}
	aY = k
	goto q
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		goto x
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	if a0 != 0 {
		goto x
	}
	Fn2323(m, J)
	a = m.M
x:
	bX = *(*int32)(unsafe.Add(a, uint32(g+8)))
	l = *(*int32)(unsafe.Add(a, uint32(bX+3848)))
	if l != 0 {
		goto Y
	}
	bY = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn4466(m, g, bY, 16820272)
	a = m.M
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if a5 == 0 {
		goto aa
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	if b0 != 0 {
		n = 0
		goto n
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(v))) = l0
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[61]))
	b3 = Fn4459(m, g, b2, 16820298, v)
	a = m.M
	n = b1
	goto n
Y:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a1 + 1
ab:
	bZ = Fn510(m, l, l0, v+12)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto y
	}
	Fn2323(m, l)
	a = m.M
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if a4 != 0 {
		n = a4
		goto n
	}
	goto Z
T:
	ba = 19619644
	bb = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < bb {
		w = ba
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = bb + 1
	w = ba
	goto s
U:
	a9 = 0
	b6 = Fn3308(m, W, a8, 1, a9, a9)
	a = m.M
	X = b6
	goto V
}
func Fn4799(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, aJ, b, n, K, u, v, aK, aL, L, j, N, O, P, Q, C int32
	var R, aM, S, aN, o, D, aO, T, p, U, aP, aQ, V, aR, W, aS int32
	var d, X, E, Y, aT, aU, w, x, aV, aW, Z, e, aa, ab, ac, ad int32
	var ae, F, af, aX, ag, aY, r, ah, aZ, a0, y, f, a1, a2, ai, aj int32
	var ak, k, G, al, a3, H, a4, z, am, an, a5, c, a6, a7, s, ao int32
	var ap, aq, ar, as, a8, at, a9, ba, au, av, aw, ax, bb, I, J, bc int32
	var bd, ay, az, aA, g, h, i, aB, aC, q, l, A, aD, aE, aF, aG int32
	var aH, aI, B int32
	_ = a8
	t = 0
	aJ = m.G0
	b = aJ - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	K = 0
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59])))
	if v == K {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[59]))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[60]))) = aL + -1
	Fn2386(m, v)
	a = m.M
	j = v
q:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	C = j + -8
	*(*int32)(unsafe.Add(a, uint32(Q))) = C
	R = j + -4
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | aM&3
	*(*int32)(unsafe.Add(a, uint32(j+16))) = t
	*(*int32)(unsafe.Add(a, uint32(j+8))) = t
	S = N + 3824
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aN + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = C
	o = j
r:
	if o == 0 {
		B = t
		goto c
	}
	D = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(aO+56)))
	if T == D {
		d = D
		goto h
	}
	p = T
s:
	U = int32(*(*int8)(unsafe.Add(a, uint32(p+38))))
	if 2 < U {
		goto t
	}
	if U == 1 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	V = aQ & -2
	aR = *(*int32)(unsafe.Add(a, uint32(V+120)))
	if uint32(V+aR<<1+128) <= uint32(aP) {
		goto i
	}
t:
	W = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if W != 0 {
		p = W
		goto s
	}
	d = D
h:
	if d == 0 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
v:
	E = Fn506(m, d, 19699392)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	if E != 0 {
		y = E
		f = d
		goto j
	}
	az = d
w:
	aA = 0
	g = aA
	h = az
	i = aA
a:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		q = g
		l = i
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		q = g
		l = i
		goto d
	}
	Fn2323(m, h)
	a = m.M
	q = g
	l = i
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto e
	}
	Fn2323(m, A)
	a = m.M
e:
	if l == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto f
	}
	Fn2323(m, l)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		B = q
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		B = q
		goto c
	}
	Fn2323(m, o)
	a = m.M
	B = q
c:
	m.G0 = b + 32
	return B
x:
	o = K
	goto r
p:
	L = Fn4588(m, 19608672)
	a = m.M
	if L == 0 {
		goto x
	}
	j = L
	goto q
k:
	ay = 0
	q = ay
	l = ay
	goto d
j:
	a1 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if a2&32 == 0 {
		goto y
	}
	ai = 19701076
	aj = Fn506(m, y, ai)
	a = m.M
	if aj != 0 {
		k = aj
		goto l
	}
	I = ai
	J = 0
m:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4458(m, n, bd, I)
	a = m.M
	g = bc
	h = f
	i = J
	goto a
u:
	Y = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if Y == 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if aT != 0 {
		goto k
	}
z:
	aU = 0
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[33])))
	if x == aU {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[33]))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34]))) = aW + -1
	Fn2386(m, x)
	a = m.M
	e = x
B:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	F = e + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = F
	af = e + -4
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | aX&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = aa
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aa
	ag = ab + 3824
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = F
	r = e
C:
	if r == 0 {
		goto k
	}
	ah = 0
	aZ = Fn4088(m, n, r, b+24)
	a = m.M
	if ah <= aZ {
		goto D
	}
	g = ah
	h = r
	i = 0
	goto a
i:
	aS = *(*int32)(unsafe.Add(a, uint32(p+12)))
	d = aS
	goto h
A:
	Z = Fn4588(m, 19611248)
	a = m.M
	if Z != 0 {
		e = Z
		goto B
	}
	Fn1928(m, 19614452)
	a = m.M
	r = 0
	goto C
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = a0
	f = r
	goto j
l:
	G = 16
	*(*int64)(unsafe.Add(a, uint32(b+G))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	al = 0
	a3 = m.G0
	H = a3 - G
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Fn910(m, a4, k, 16873794, b)
	a = m.M
	m.G0 = H + G
	if z == 0 {
		g = al
		h = f
		i = k
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = an
	if an != 0 {
		goto n
	}
	Fn2323(m, z)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	c = *(*int32)(unsafe.Add(a, uint32(a5+3848)))
	if c != 0 {
		goto E
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[58]))
	s = Fn3310(m, 16820272)
	a = m.M
	if s == a6 {
		goto b
	}
	Fn4458(m, n, a7, s)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto b
	}
	Fn2323(m, s)
	a = m.M
b:
	ax = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if ax == 0 {
		I = l0
		J = k
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if bb != 0 {
		g = al
		h = f
		i = k
		goto a
	}
	I = l0
	J = k
	goto m
y:
	ak = Fn2349(m, y, 19701076)
	a = m.M
	if ak == 0 {
		az = f
		goto w
	}
	k = ak
	goto l
E:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
F:
	ar = b + 28
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if as == 19611248 {
		goto G
	}
	if as != 19614240 {
		goto H
	}
G:
	a8 = Fn1954(m, c, l0, ar)
	a = m.M
g:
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
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aw == 0 {
		goto b
	}
	g = aw
	h = f
	i = k
	goto a
H:
	at = Fn506(m, c, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar))) = at
	if at != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[62]))
	ba = Fn4474(m, a9)
	a = m.M
	if ba == 0 {
		goto g
	}
	Fn4479(m)
	a = m.M
	goto g
}
func Fn4809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bY, g, ah, bZ, B, b0, c, T, U, ai, aj, ak, V, al, W, am int32
	var an, b1, ao, ap, aq, ar, h, as, at, X, u, C, b2, Y, b3, b4 int32
	var au, v, D, b5, av, aw, ax, ay, az, p, aA, aB, b6, aC, aD, aE int32
	var b7, aF, b8, E, b, l, F, b9, Z, ca, cb, aG, w, G, cc, aH int32
	var aI, aJ, aK, aL, q, aM, aN, cd, aO, aP, aQ, ce, aR, cf, H, d int32
	var aS, aa, aT, aU, cg, n, ch, aV, aW, r, ci, aX, aY, cj, aZ, ck int32
	var a0, a1, cl, a2, a3, a4, cm, x, a5, a6, a7, I, J, a8, cn, K int32
	var L, co, cp, a9, k, ba, bb, bc, bd, be, ab, bf, cq, bg, cr, N int32
	var ac, cs, O, bh, bi, bj, ct, e, bk, bl, s, P, cu, ad, cv, cw int32
	var bm, y, Q, cx, bn, bo, bp, bq, br, t, bs, bt, cy, bu, bv, bw int32
	var cz, bx, cA, R, f, cB, i, by, cC, z, bz, bA, bB, bC, bD, cD int32
	var bE, cE, cF, bF, bG, cG, S, bH, bI, j, bJ, bK, cH, bL, cI, bM int32
	var bN, bO, A, cJ, ae, cK, cL, cM, bP, bQ, cN, af, bR, ag, bS, bT int32
	var bU, bV, bW, bX, o int32
	_, _ = cl, cD
	bY = m.G0
	g = bY - 16
	m.G0 = g
	ah = l0 + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	B = *(*int32)(unsafe.Add(a, uint32(bZ+3892)))
	if B != 0 {
		goto y
	}
	o = 0
a:
	m.G0 = g + 16
	return o
y:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	c = b0
z:
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if U < c {
		V = U
		goto q
	}
	if c <= -1 {
		goto A
	}
	V = c
q:
	al = V - T
	if 1 <= al {
		goto B
	}
	h = -1
C:
	if -1 < h {
		goto D
	}
	as = -1
	if h != as {
		goto E
	}
	at = 0
F:
	o = at
	goto a
G:
	o = X
	goto a
D:
	X = -1
	u = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if h < C {
		goto H
	}
	b2 = Fn3457(m, l1)
	a = m.M
	b = b2
b:
	if b == 0 {
		o = X
		goto a
	}
	l = h + 1
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l != 0 {
		goto r
	}
	if c < F {
		goto r
	}
	b9 = Fn3457(m, l1)
	a = m.M
	d = b9
c:
	if d != 0 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		o = X
		goto a
	}
	aa = -1
	aT = aS + aa
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		o = aa
		goto a
	}
	Fn2323(m, b)
	a = m.M
	o = aa
	goto a
A:
	ai = U + c
	aj = 0
	if aj < ai {
		goto J
	}
	ak = aj
K:
	V = ak
	goto q
J:
	ak = ai
	goto K
B:
	W = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	am = int32(uint32(W)>>2) & 7
	if W&32 == 0 {
		goto L
	}
	if W&64 != 0 {
		goto M
	}
	an = 28
N:
	ao = l1 + an
O:
	ap = -1
	aq = Fn3378(m, ao+am*T, am, al, 46, -1)
	a = m.M
	if aq == ap {
		goto P
	}
	ar = aq + T
Q:
	h = ar
	goto C
L:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ao = b1
	goto O
M:
	an = 20
	goto N
P:
	ar = ap
	goto Q
E:
	at = as
	goto F
H:
	if h < C {
		goto R
	}
	Y = C
S:
	if !(-1 < Y) {
		b3 = 0
		b4 = *(*int32)(unsafe.Add(a, _consts[19]))
		Fn4467(m, b4, 16906276)
		a = m.M
		b = b3
		goto b
	}
	au = 19697544
	if h < u {
		E = au
		goto e
	}
	if C <= u {
		E = au
		goto e
	}
	v = Y - u
	D = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if D&64 == 0 {
		goto T
	}
	if D&32 == 0 {
		goto U
	}
	av = l1 + 20
V:
	aw = av + u
	if v != 1 {
		goto W
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	ay = ax & 255
	if ax < 0 {
		goto X
	}
	az = ay*24 + 19724404
Y:
	b = az
	goto b
R:
	Y = h
	goto S
e:
	b = E
	goto b
T:
	aD = l1 + 28
	aE = int32(uint32(D)>>2) & 7
	if D&32 != 0 {
		aF = aD
		goto Z
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = b7
Z:
	b8 = Fn3316(m, aE, aF+aE*u, v)
	a = m.M
	E = b8
	goto e
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	av = b5
	goto V
W:
	p = Fn3297(m, v, 127)
	a = m.M
	if p != 0 {
		goto aa
	}
	b = 0
	goto b
X:
	az = ay<<5 + 19723380
	goto Y
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if aA&32 == 0 {
		goto ab
	}
	if aA&64 != 0 {
		goto ac
	}
	aB = 28
ad:
	aC = p + aB
ae:
	if v == 0 {
		E = p
		goto e
	}
	base.MemoryCopy(m, aC, aw, v)
	b = p
	goto b
ab:
	b6 = *(*int32)(unsafe.Add(a, uint32(p+28)))
	aC = b6
	goto ae
ac:
	aB = 20
	goto ad
I:
	aU = g + 8
	cg = m.G0
	n = cg - 16
	m.G0 = n
	ch = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ch != 19646544 {
		goto af
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aV != -1 {
		a4 = aV
		goto s
	}
af:
	aW = Fn2347(m, b)
	a = m.M
	if aW != -1 {
		a4 = aW
		goto s
	}
	r = Fn4477(m)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(r+4)))
	aX = *(*int32)(unsafe.Add(a, _consts[9]))
	if ci == aX {
		goto ag
	}
	Fn4456(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	a8 = -1
ah:
	m.G0 = n + 16
	if a8 != 0 {
		goto i
	}
	cn = 0
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33])))
	if L == cn {
		goto ai
	}
	co = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33]))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34]))) = cp + -1
	Fn2386(m, L)
	a = m.M
	k = L
aj:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[12]))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+3836)))
	bd = bc + 4
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ab = k + -8
	*(*int32)(unsafe.Add(a, uint32(be))) = ab
	bf = k + -4
	cq = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = be | cq&3
	*(*int32)(unsafe.Add(a, uint32(k+28))) = ba
	*(*int32)(unsafe.Add(a, uint32(k+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(k+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+8))) = ba
	bg = bb + 3824
	cr = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = cr + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc
	*(*int32)(unsafe.Add(a, uint32(bd))) = ab
	N = k
ak:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	ac = 0
	if N == ac {
		e = ac
		goto j
	}
	cs = Fn2058(m, B, b, N)
	a = m.M
	if -1 < cs {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if O == 0 {
		e = ac
		goto j
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		e = bh
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	if bj != 0 {
		goto i
	}
	Fn2323(m, O)
	a = m.M
i:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = ct
j:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	if bl != 0 {
		goto t
	}
	Fn2323(m, b)
	a = m.M
t:
	s = 0
	P = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if c < P {
		goto al
	}
	cu = Fn3457(m, l1)
	a = m.M
	f = cu
d:
	if f == 0 {
		j = s
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ah)))
	i = *(*int32)(unsafe.Add(a, uint32(cB+3848)))
	if i != 0 {
		goto am
	}
	by = 0
	cC = *(*int32)(unsafe.Add(a, _consts[58]))
	z = Fn3310(m, 16820272)
	a = m.M
	if z == by {
		goto l
	}
	Fn4458(m, l0, cC, z)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto l
	}
	Fn2323(m, z)
	a = m.M
l:
	S = by
an:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		j = S
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		j = S
		goto k
	}
	Fn2323(m, f)
	a = m.M
	j = S
k:
	bJ = 1
	if e == 0 {
		ag = bJ
		goto u
	}
	bK = 0
	cH = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = *(*int32)(unsafe.Add(a, uint32(cH+88)))
	if bL == bK {
		bM = bK
		goto ao
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	bM = cI
ao:
	if bM != 0 {
		ag = bJ
		goto u
	}
	bN = 19619644
	if j != bN {
		goto ap
	}
	bO = l2
aq:
	if j != 0 {
		goto ar
	}
	A = l2
as:
	if l2 != 19619644 {
		goto at
	}
	cJ = Fn1998(m, e, d, A, 0, 1)
	a = m.M
	bR = cJ
au:
	ag = int32(uint32(bR) >> 31)
u:
	if j == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto m
	}
	Fn2323(m, j)
	a = m.M
m:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	if bV != 0 {
		goto v
	}
	Fn2323(m, d)
	a = m.M
v:
	if e == 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto n
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto n
	}
	Fn2323(m, e)
	a = m.M
n:
	if ag == 0 {
		c = h
		goto z
	}
	goto G
r:
	if l < 0 {
		goto av
	}
	if c < F {
		goto aw
	}
	Z = F
ax:
	if -1 < Z {
		goto ay
	}
av:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4467(m, cb, 16906276)
	a = m.M
	d = ca
	goto c
ay:
	aG = 19697544
	if c < l {
		H = aG
		goto f
	}
	if F <= l {
		H = aG
		goto f
	}
	w = Z - l
	G = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if G&64 == 0 {
		goto az
	}
	if G&32 == 0 {
		goto aA
	}
	aH = l1 + 20
aB:
	aI = aH + l
	if w != 1 {
		goto aC
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	aK = aJ & 255
	if aJ < 0 {
		goto aD
	}
	aL = aK*24 + 19724404
aE:
	d = aL
	goto c
aw:
	Z = c
	goto ax
f:
	d = H
	goto c
az:
	aP = l1 + 28
	aQ = int32(uint32(G)>>2) & 7
	if G&32 != 0 {
		aR = aP
		goto aF
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = ce
aF:
	cf = Fn3316(m, aQ, aR+aQ*l, w)
	a = m.M
	H = cf
	goto f
aA:
	cc = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aH = cc
	goto aB
aC:
	q = Fn3297(m, w, 127)
	a = m.M
	if q != 0 {
		goto aG
	}
	d = 0
	goto c
aD:
	aL = aK<<5 + 19723380
	goto aE
aG:
	aM = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if aM&32 == 0 {
		goto aH
	}
	if aM&64 != 0 {
		goto aI
	}
	aN = 28
aJ:
	aO = q + aN
aK:
	if w == 0 {
		H = q
		goto f
	}
	base.MemoryCopy(m, aO, aI, w)
	d = q
	goto c
aH:
	cd = *(*int32)(unsafe.Add(a, uint32(q+28)))
	aO = cd
	goto aK
aI:
	aN = 20
	goto aJ
s:
	cm = Fn1934(m, B, b, a4, n+12)
	a = m.M
	if cm != -3 {
		goto aL
	}
	I = -1
	J = 0
o:
	*(*int32)(unsafe.Add(a, uint32(aU))) = J
	a8 = I
	goto ah
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if aY != 19614240 {
		goto aM
	}
	a0 = 17017318
	a1 = aX
aN:
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	cl = Fn4454(m, a1, a0, n)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto h
	}
	Fn2323(m, r)
	a = m.M
	goto h
aM:
	cj = Fn2866(m, aY, 19614240)
	a = m.M
	if cj != 0 {
		goto aO
	}
	aZ = 17017359
aP:
	ck = *(*int32)(unsafe.Add(a, _consts[9]))
	a0 = aZ
	a1 = ck
	goto aN
aO:
	aZ = 17017318
	goto aP
aL:
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if x == 0 {
		a5 = 0
		I = a5
		J = a5
		goto o
	}
	a6 = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		I = a6
		J = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a7 + 1
	I = a6
	J = x
	goto o
ai:
	a9 = Fn4588(m, 19611248)
	a = m.M
	if a9 != 0 {
		k = a9
		goto aj
	}
	Fn1928(m, 19614452)
	a = m.M
	N = 0
	goto ak
al:
	if c < P {
		goto aQ
	}
	ad = P
aR:
	if !(-1 < ad) {
		cv = 0
		cw = *(*int32)(unsafe.Add(a, _consts[19]))
		Fn4467(m, cw, 16906276)
		a = m.M
		f = cv
		goto d
	}
	bm = 19697544
	if c < s {
		R = bm
		goto g
	}
	if P <= s {
		R = bm
		goto g
	}
	y = ad - s
	Q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if Q&64 == 0 {
		goto aS
	}
	if Q&32 == 0 {
		goto aT
	}
	bn = l1 + 20
aU:
	bo = bn + s
	if y != 1 {
		goto aV
	}
	bp = int32(*(*int8)(unsafe.Add(a, uint32(bo))))
	bq = bp & 255
	if bp < 0 {
		goto aW
	}
	br = bq*24 + 19724404
aX:
	f = br
	goto d
aQ:
	ad = c
	goto aR
g:
	f = R
	goto d
aS:
	bv = l1 + 28
	bw = int32(uint32(Q)>>2) & 7
	if Q&32 != 0 {
		bx = bv
		goto aY
	}
	cz = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = cz
aY:
	cA = Fn3316(m, bw, bx+bw*s, y)
	a = m.M
	R = cA
	goto g
aT:
	cx = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	bn = cx
	goto aU
aV:
	t = Fn3297(m, y, 127)
	a = m.M
	if t != 0 {
		goto aZ
	}
	f = 0
	goto d
aW:
	br = bq<<5 + 19723380
	goto aX
aZ:
	bs = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if bs&32 == 0 {
		goto a0
	}
	if bs&64 != 0 {
		goto a1
	}
	bt = 28
a2:
	bu = t + bt
a3:
	if y == 0 {
		R = t
		goto g
	}
	base.MemoryCopy(m, bu, bo, y)
	f = t
	goto d
a0:
	cy = *(*int32)(unsafe.Add(a, uint32(t+28)))
	bu = cy
	goto a3
a1:
	bt = 20
	goto a2
am:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bB + 1
a4:
	bC = g + 12
	bD = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bD == 19611248 {
		goto a5
	}
	if bD != 19614240 {
		goto a6
	}
a5:
	cD = Fn1954(m, i, f, bC)
	a = m.M
p:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto w
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto w
	}
	Fn2323(m, i)
	a = m.M
w:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = cG
	goto an
a6:
	bE = Fn506(m, i, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE
	if bE != 0 {
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, _consts[62]))
	cF = Fn4474(m, cE)
	a = m.M
	if cF == 0 {
		goto p
	}
	Fn4479(m)
	a = m.M
	goto p
ap:
	bO = bN
	goto aq
ar:
	A = bO
	goto as
at:
	ae = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if cK&32 != 0 {
		goto a7
	}
	if ae == 19614240 {
		goto a8
	}
	cL = Fn2866(m, ae, 19614240)
	a = m.M
	if cL == 0 {
		goto a9
	}
a8:
	cM = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, cM, 16789825)
	a = m.M
	af = -1
x:
	bR = af
	goto au
a7:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bP + 1
ba:
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ + 1
bb:
	cN = Fn1946(m, e, d, A)
	a = m.M
	af = cN
	goto x
a9:
	Fn4503(m, 16937485, 2799)
	a = m.M
	af = -1
	goto x
}
func Fn4841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, J, h, i, aM, aN, K, g, L, N, O, P, n, Q, aO, R int32
	var aP, b, aQ, S, T, U, aR, j, aS, V, W, o, p, X, aT, aU int32
	var Y, aV, d, aW, aX, Z, aY, aa, q, aZ, a0, r, ab, ac, ad, a1 int32
	var s, ae, t, a2, a3, af, a4, u, v, ag, a5, a6, ah, a7, e, a8 int32
	var a9, ai, ba, aj, w, bb, bc, x, ak, al, am, bd, y, an, z, A int32
	var ao, be, bf, ap, bg, f, bh, bi, aq, bj, ar, B, bk, bl, C, as int32
	var at, au, av, D, bm, bn, E, aw, F, G, ax, bo, bp, ay, bq, c int32
	var az, aA, aB, aC, aD, br, bs, aE, bt, aF, H, bu, bv, I, aG, aH int32
	var aI, aJ, aK, aL, k int32
	l = 0
	J = 0
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	if i == J {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[59]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60]))) = aN + -1
	Fn2386(m, i)
	a = m.M
	g = i
u:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	n = g + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	Q = g + -4
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | aO&3
	*(*int32)(unsafe.Add(a, uint32(g+16))) = l
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l
	R = L + 3824
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aP + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	b = g
v:
	if b == 0 {
		k = l
		goto b
	}
	aQ = 0
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3860)))
	if aQ < T {
		j = 1
		goto f
	}
	U = 0
	if T < U {
		j = U
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[63])))
	j = base.B2i32(aR != 0)
f:
	aS = 0
	V = *(*int32)(unsafe.Add(a, _consts[64]))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == aS {
		goto w
	}
	o = W
	p = V + 16
x:
	X = Fn9540(m, o)
	a = m.M
	if -1 < X {
		goto y
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aU, 16876201)
	a = m.M
	d = aT
z:
	if d == 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+84)))
	if aX&33554432 == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
A:
	aY = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aa = b + 8
	q = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aY <= q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = q + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(aZ+q<<2))) = d
	r = 0
h:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	if r != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if ad != 0 {
		o = ad
		p = p + 16
		goto x
	}
w:
	a1 = 0
	s = *(*int32)(unsafe.Add(a, _consts[65]))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == a1 {
		goto j
	}
	if j != 0 {
		goto C
	}
	t = s + 16
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a2 != 0 {
		t = t + 16
		goto D
	}
	a3 = 0
	af = *(*int32)(unsafe.Add(a, _consts[66]))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a4 == a3 {
		goto c
	}
	av = af
E:
	D = av + 16
F:
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if bm != 0 {
		D = D + 16
		goto F
	}
c:
	bn = 0
	E = *(*int32)(unsafe.Add(a, _consts[67]))
	if E == bn {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	if aw == 0 {
		goto d
	}
	F = aw
	G = E + 16
G:
	ax = Fn9540(m, F)
	a = m.M
	if -1 < ax {
		goto H
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bp, 16876201)
	a = m.M
	c = bo
I:
	if c == 0 {
		goto a
	}
	az = Fn597(m, b, c)
	a = m.M
	if -1 < az {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		k = aJ
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	if aL != 0 {
		k = aJ
		goto b
	}
	Fn2323(m, b)
	a = m.M
	return 0
b:
	return k
K:
	b = J
	goto v
t:
	K = Fn4588(m, 19608672)
	a = m.M
	if K == 0 {
		goto K
	}
	g = K
	goto u
y:
	Y = 0
	aV = Fn3308(m, o, X, 1, Y, Y)
	a = m.M
	d = aV
	goto z
g:
	Fn4503(m, 16937432, 569)
	a = m.M
	r = -1
	goto h
B:
	a0 = Fn1700(m, b, d)
	a = m.M
	r = a0
	goto h
j:
	bd = 0
	y = *(*int32)(unsafe.Add(a, _consts[66]))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if an == bd {
		goto c
	}
	if j == 0 {
		av = y
		goto E
	}
	z = an
	A = y + 16
L:
	ao = Fn9540(m, z)
	a = m.M
	if -1 < ao {
		goto M
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, bf, 16876201)
	a = m.M
	f = be
N:
	if f == 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+84)))
	if bi&33554432 == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
O:
	bj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ar = b + 8
	B = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bj <= B {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = B + 1
	bk = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bk+B<<2))) = f
	C = 0
l:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto m
	}
	Fn2323(m, f)
	a = m.M
m:
	if C != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au != 0 {
		z = au
		A = A + 16
		goto L
	}
	goto c
C:
	u = ae
	v = s + 16
Q:
	ag = Fn9540(m, u)
	a = m.M
	if -1 < ag {
		goto R
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, a6, 16876201)
	a = m.M
	e = a5
S:
	if e == 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+84)))
	if a9&33554432 == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
T:
	ba = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aj = b + 8
	w = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ba <= w {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = w + 1
	bb = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bb+w<<2))) = e
	x = 0
o:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto p
	}
	Fn2323(m, e)
	a = m.M
p:
	if x != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am != 0 {
		u = am
		v = v + 16
		goto Q
	}
	goto j
R:
	ah = 0
	a7 = Fn3308(m, u, ag, 1, ah, ah)
	a = m.M
	e = a7
	goto S
n:
	Fn4503(m, 16937432, 569)
	a = m.M
	x = -1
	goto o
U:
	bc = Fn1700(m, b, e)
	a = m.M
	x = bc
	goto o
M:
	ap = 0
	bg = Fn3308(m, z, ao, 1, ap, ap)
	a = m.M
	f = bg
	goto N
k:
	Fn4503(m, 16937432, 569)
	a = m.M
	C = -1
	goto l
P:
	bl = Fn1700(m, b, f)
	a = m.M
	C = bl
	goto l
d:
	k = b
	goto b
H:
	ay = 0
	bq = Fn3308(m, F, ax, 1, ay, ay)
	a = m.M
	c = bq
	goto I
J:
	if az == 0 {
		goto V
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	if aI != 0 {
		F = aI
		G = G + 16
		goto G
	}
	goto d
V:
	if c == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+84)))
	if bs&33554432 == 0 {
		goto q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
W:
	bt = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aF = b + 8
	H = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bt <= H {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = H + 1
	bu = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bu+H<<2))) = c
	I = 0
r:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto s
	}
	Fn2323(m, c)
	a = m.M
s:
	if I != 0 {
		goto a
	}
	goto e
q:
	Fn4503(m, 16937432, 569)
	a = m.M
	I = -1
	goto r
X:
	bv = Fn1700(m, b, c)
	a = m.M
	I = bv
	goto r
}
func Fn4853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, bY, bZ, b0, b1, ab, q, ac, ad, ae, r, af, ag, ah, s int32
	var ai, aj, ak, t, al, am, an, b2, b3, b4, b5, c, U, V, ao, ap int32
	var aq, W, ar, X, as, at, b6, au, av, aw, ax, u, e, v, b7, Y int32
	var b8, b9, ay, o, w, ca, az, aA, aB, aC, aD, j, aE, aF, cb, aG int32
	var aH, aI, cc, aJ, cd, x, f, aK, d, Z, aL, aM, ce, cf, aN, cg int32
	var aO, ch, aP, ci, aQ, y, aR, aS, aa, aT, g, aU, cj, ck, p, z int32
	var aV, cl, cm, cn, h, co, cp, cq, cr, cs, ct, cu, A, aW, aX, i int32
	var k, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, B, a8, a9, ba, C int32
	var bb, bc, bd, D, be, bf, bg, E, bh, bi, cv, cw, cx, cy, bj, F int32
	var bk, bl, bm, G, bn, bo, bp, H, bq, br, bs, I, bt, bu, bv, cz int32
	var l, cA, cB, cC, cD, bw, cE, cF, cG, cH, cI, cJ, J, bx, K, by int32
	var bz, bA, L, bB, bC, bD, N, bE, bF, bG, O, bH, bI, bJ, bK, bL int32
	var P, bM, bN, bO, Q, bP, bQ, bR, R, bS, bT, bU, S, bV, bW, n int32
	var T, cK, cL, cM, cN int64
	_, _ = b4, ct
	bX = m.G0
	b = bX - 48
	m.G0 = b
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	bY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+87))))
	if bZ&16 != 0 {
		goto J
	}
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, b1, 16878675)
	a = m.M
	ab = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	if q == b0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto f
	}
	Fn2323(m, q)
	a = m.M
f:
	ae = b + 20
	r = *(*int32)(unsafe.Add(a, uint32(ae)))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto g
	}
	Fn2323(m, r)
	a = m.M
g:
	ah = b + 24
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	if s == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto h
	}
	Fn2323(m, s)
	a = m.M
h:
	ak = b + 28
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	if t == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto i
	}
	Fn2323(m, t)
	a = m.M
i:
	n = -1
b:
	m.G0 = b + 48
	return n
J:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	b2 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+87))))
	if b3&16 != 0 {
		goto L
	}
	b4 = Fn4492(m)
	a = m.M
	c = -1
M:
	if c < 0 {
		goto a
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if V < c {
		W = V
		goto B
	}
	if c <= -1 {
		goto N
	}
	W = c
B:
	ar = W - U
	if 1 <= ar {
		goto O
	}
	u = -1
P:
	if u < -1 {
		goto a
	}
	if u < 0 {
		goto Q
	}
	e = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if e != 0 {
		goto C
	}
	if c < v {
		goto C
	}
	b7 = Fn3457(m, l1)
	a = m.M
	f = b7
c:
	if f != 0 {
		d = f
		goto j
	}
a:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	bL = b + 16
	P = *(*int32)(unsafe.Add(a, uint32(bL)))
	if P == bK {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bN
	if bN != 0 {
		goto k
	}
	Fn2323(m, P)
	a = m.M
k:
	bO = b + 20
	Q = *(*int32)(unsafe.Add(a, uint32(bO)))
	if Q == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto l
	}
	Fn2323(m, Q)
	a = m.M
l:
	bR = b + 24
	R = *(*int32)(unsafe.Add(a, uint32(bR)))
	if R == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		goto m
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		goto m
	}
	Fn2323(m, R)
	a = m.M
m:
	bU = b + 28
	S = *(*int32)(unsafe.Add(a, uint32(bU)))
	if S == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto n
	}
	Fn2323(m, S)
	a = m.M
n:
	n = -1
	goto b
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	c = b5
	goto M
N:
	ao = V + c
	ap = 0
	if ap < ao {
		goto R
	}
	aq = ap
S:
	W = aq
	goto B
R:
	aq = ao
	goto S
O:
	X = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	as = int32(uint32(X)>>2) & 7
	if X&32 == 0 {
		goto T
	}
	if X&64 != 0 {
		goto U
	}
	at = 28
V:
	au = l1 + at
W:
	av = -1
	aw = Fn3378(m, au+as*U, as, ar, 46, -1)
	a = m.M
	if aw == av {
		goto X
	}
	ax = aw + U
Y:
	u = ax
	goto P
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	au = b6
	goto W
U:
	at = 20
	goto V
X:
	ax = av
	goto Y
j:
	Z = 0
	aL = Fn3357(m, d, 16873669, Z)
	a = m.M
	if aL == Z {
		goto Z
	}
	g = aL
	aU = 17255992
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	*(*int64)(unsafe.Add(a, uint32(b))) = 408021893165
	cj = 0
	ck = m.G0
	p = ck - 16
	m.G0 = p
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if g == cj {
		goto ab
	}
	h = Fn2349(m, g, 19720036)
	a = m.M
	if h != 0 {
		goto ac
	}
	i = 0
d:
	m.G0 = p + 16
	if i != 0 {
		goto ad
	}
	k = g
D:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto E
	}
	Fn2323(m, d)
	a = m.M
E:
	if k == 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto a
	}
	Fn2323(m, k)
	a = m.M
	goto a
Q:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aK {
		d = l1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK + 1
	d = l1
	goto j
C:
	if e < 0 {
		goto ae
	}
	if c < v {
		goto af
	}
	Y = v
ag:
	if -1 < Y {
		goto ah
	}
ae:
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4467(m, b9, 16906276)
	a = m.M
	f = b8
	goto c
ah:
	ay = 19697544
	if c < e {
		x = ay
		goto e
	}
	if v <= e {
		x = ay
		goto e
	}
	o = Y - e
	w = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if w&64 == 0 {
		goto ai
	}
	if w&32 == 0 {
		goto aj
	}
	az = l1 + 20
ak:
	aA = az + e
	if o != 1 {
		goto al
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	aC = aB & 255
	if aB < 0 {
		goto am
	}
	aD = aC*24 + 19724404
an:
	f = aD
	goto c
af:
	Y = c
	goto ag
e:
	f = x
	goto c
ai:
	aH = l1 + 28
	aI = int32(uint32(w)>>2) & 7
	if w&32 != 0 {
		aJ = aH
		goto ao
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = cc
ao:
	cd = Fn3316(m, aI, aJ+aI*e, o)
	a = m.M
	x = cd
	goto e
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	az = ca
	goto ak
al:
	j = Fn3297(m, o, 127)
	a = m.M
	if j != 0 {
		goto ap
	}
	f = 0
	goto c
am:
	aD = aC<<5 + 19723380
	goto an
ap:
	aE = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if aE&32 == 0 {
		goto aq
	}
	if aE&64 != 0 {
		goto ar
	}
	aF = 28
as:
	aG = j + aF
at:
	if o == 0 {
		x = j
		goto e
	}
	base.MemoryCopy(m, aG, aA, o)
	f = j
	goto c
aq:
	cb = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aG = cb
	goto at
ar:
	aF = 20
	goto as
ad:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto F
	}
	Fn2323(m, d)
	a = m.M
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto G
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto G
	}
	Fn2323(m, g)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	a6 = Fn3380(m, l1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6
	if a6 != 0 {
		goto au
	}
	a7 = b + 16
	B = *(*int32)(unsafe.Add(a, uint32(a7)))
	if B == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto o
	}
	Fn2323(m, B)
	a = m.M
o:
	ba = b + 20
	C = *(*int32)(unsafe.Add(a, uint32(ba)))
	if C == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto p
	}
	Fn2323(m, C)
	a = m.M
p:
	bd = b + 24
	D = *(*int32)(unsafe.Add(a, uint32(bd)))
	if D == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto q
	}
	Fn2323(m, D)
	a = m.M
q:
	bg = b + 28
	E = *(*int32)(unsafe.Add(a, uint32(bg)))
	if E == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto r
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto r
	}
	Fn2323(m, E)
	a = m.M
r:
	n = -1
	goto b
Z:
	aM = 0
	ce = *(*int32)(unsafe.Add(a, _consts[68]))
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*int32)(unsafe.Add(a, uint32(cf+88)))
	if aN == aM {
		aO = aM
		goto av
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	aO = cg
av:
	ch = Fn4470(m, aO, ce)
	a = m.M
	if ch == 0 {
		k = Z
		goto D
	}
	aP = 0
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = ci + 88
	y = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	if y == aP {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto s
	}
	Fn2323(m, y)
	a = m.M
s:
	aa = 0
	aT = Fn3357(m, d, 16910715, aa)
	a = m.M
	if aT == aa {
		k = aa
		goto D
	}
	g = aT
	aU = 17256000
	goto aa
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if aV == 0 {
		goto aw
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if cl != 0 {
		i = 0
		goto d
	}
aw:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[17]))
	Fn4466(m, z, cn, 16896653)
	a = m.M
	i = cm
	goto d
ac:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	co = Fn2373(m, h)
	a = m.M
	if co != 0 {
		goto ax
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[9]))
	ct = Fn4459(m, z, cs, 16904163, p)
	a = m.M
	A = cr
ay:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		i = A
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		i = A
		goto d
	}
	Fn2323(m, h)
	a = m.M
	i = A
	goto d
ax:
	cu = Fn910(m, z, h, 16937271, b)
	a = m.M
	A = cu
	goto ay
au:
	if l2 == 0 {
		bJ = l1
		goto H
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv+87))))
	if cw&16 != 0 {
		goto az
	}
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, cy, 16878580)
	a = m.M
	bj = b + 16
	F = *(*int32)(unsafe.Add(a, uint32(bj)))
	if F == cx {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	if bl != 0 {
		goto t
	}
	Fn2323(m, F)
	a = m.M
t:
	bm = b + 20
	G = *(*int32)(unsafe.Add(a, uint32(bm)))
	if G == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		goto u
	}
	Fn2323(m, G)
	a = m.M
u:
	bp = b + 24
	H = *(*int32)(unsafe.Add(a, uint32(bp)))
	if H == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto v
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto v
	}
	Fn2323(m, H)
	a = m.M
v:
	bs = b + 28
	I = *(*int32)(unsafe.Add(a, uint32(bs)))
	if I == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	if bu != 0 {
		goto w
	}
	Fn2323(m, I)
	a = m.M
w:
	n = -1
	goto b
H:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ
	cN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cN
	n = 0
	goto b
az:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bv {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bv + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	cz = 0
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	cA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	if cA == cz {
		goto aB
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	cC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	cD = Fn3356(m, l2, cB, cC)
	a = m.M
	J = cD
I:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	if J != 0 {
		bJ = l2
		goto H
	}
	bx = b + 16
	K = *(*int32)(unsafe.Add(a, uint32(bx)))
	if K == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto x
	}
	Fn2323(m, K)
	a = m.M
x:
	bA = b + 20
	L = *(*int32)(unsafe.Add(a, uint32(bA)))
	if L == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bC
	if bC != 0 {
		goto y
	}
	Fn2323(m, L)
	a = m.M
y:
	bD = b + 24
	N = *(*int32)(unsafe.Add(a, uint32(bD)))
	if N == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto z
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto z
	}
	Fn2323(m, N)
	a = m.M
z:
	bG = b + 28
	O = *(*int32)(unsafe.Add(a, uint32(bG)))
	if O == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bH {
		goto A
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bI
	if bI != 0 {
		goto A
	}
	Fn2323(m, O)
	a = m.M
A:
	n = -1
	goto b
aB:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	if bw != 0 {
		cE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
		cF = Fn3357(m, l2, bw, cE)
		a = m.M
		J = cF
		goto I
	}
	cG = Fn5310(m, l)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(cG+76)))
	cI = Fn3358(m, cH)
	a = m.M
	cJ = Fn3354(m, l2, cI, 0)
	a = m.M
	J = cJ
	goto I
}
func Fn5111(m *base.Module, l0 int32) int32 {
	a := m.M
	var aY, e, J, l, n, aZ, K, a0, L, f, N, O, P, o, Q, a1 int32
	var a2, g, c, R, S, T, U, a3, V, h, W, X, Y, Z, b, p int32
	var aa, i, a4, q, ab, r, ac, ad, s, a5, ae, a6, af, ag, ah, ai int32
	var aj, t, ak, u, v, a7, al, a8, am, an, ao, ap, w, aq, x, ar int32
	var as, y, j, a9, at, au, ba, av, bb, aw, bc, ax, z, ay, A, az int32
	var aA, B, bd, aB, be, aC, aD, aE, aF, aG, aH, C, aI, D, E, bf int32
	var aJ, bg, aK, aL, aM, aN, F, aO, G, aP, aQ, H, k, bh, aR, aS int32
	var bi, aT, bj, aU, bk, aV, I, bl, aW, aX, bm, bn, d int32
	aY = m.G0
	e = aY - 16
	m.G0 = e
	J = Fn5094(m, 4, l0)
	a = m.M
	if J == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	if l == -2147483648 {
		goto o
	}
	if l != -1 {
		f = l
		goto p
	}
n:
	n = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if K == n {
		L = n
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = a0
q:
	if L != 0 {
		d = n
		goto a
	}
	f = -1
p:
	N = 0
	O = 31
	P = f >> (uint(O) % 32)
	o = f ^ P - P
	Q = o + -1
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	a2 = base.I32_div_u_s(a1, int32(15))
	g = a2 & 255
	c = base.I32_div_s(Q, g)
	R = c + 1
	S = e + 12
	T = 0
	if T < R {
		goto r
	}
	U = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a3, 16884337)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S))) = U
	b = U
s:
	if b == 0 {
		d = N
		goto a
	}
	p = c * g
	aa = Q - p
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if a4 != 4 {
		goto t
	}
	if c < 1 {
		goto u
	}
	q = 0
v:
	ab = 0
	r = ab
	ac = g
	ad = ab
w:
	s = Fn5094(m, 2, l0)
	a = m.M
	if s == 0 {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	ae = base.I32_extend16_s(a5 << 8)
	if ae < 0 {
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	af = int32(int64((ae|a6)&65535<<(uint(r)%32)) + int64(ad))
	ag = ac + -1
	if ag != 0 {
		r = r + 15
		ac = ag
		ad = af
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i+q<<2))) = af
	ah = q + 1
	if ah != c {
		q = ah
		goto v
	}
u:
	ai = 0
	if aa < ai {
		ap = ai
		goto e
	}
	aj = 0
	t = o - p
	ak = aj
	u = aj
x:
	v = Fn5094(m, 2, l0)
	a = m.M
	if v == 0 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	al = a7 << 8
	if base.I32_extend16_s(al) < 0 {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	am = al | a8
	if t != 1 {
		goto f
	}
	if am&65535 != 0 {
		goto f
	}
	I = 17016903
g:
	bl = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bl, I)
	a = m.M
h:
	if b == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if aX != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	d = N
a:
	m.G0 = e + 16
	return d
o:
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bn, 17013127)
	a = m.M
	d = bm
	goto a
r:
	V = 0
	h = Fn1781(m, R)
	a = m.M
	if h == V {
		Y = T
		Z = V
		goto y
	}
	if int32(uint32(f)>>(uint(O)%32)) == 0 {
		goto z
	}
	W = h + 8
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 2 - X&3 | X&-8
z:
	Y = h + 12
	Z = h
y:
	*(*int32)(unsafe.Add(a, uint32(S))) = Y
	b = Z
	goto s
i:
	I = 17010928
	goto g
t:
	if c < 1 {
		goto A
	}
	z = 0
B:
	ay = 0
	A = ay
	az = g
	aA = ay
C:
	B = Fn5094(m, 2, l0)
	a = m.M
	if B == 0 {
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	aB = base.I32_extend16_s(bd << 8)
	if aB < 0 {
		goto c
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aC = int32(int64(aA) + int64((aB|be)<<(uint(A)%32)))
	aD = az + -1
	if aD != 0 {
		A = A + 15
		az = aD
		aA = aC
		goto C
	}
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(i+z<<(uint(aE)%32)))) = uint16(aC)
	aF = z + aE
	if aF != c {
		z = aF
		goto B
	}
A:
	aG = 0
	if aa < aG {
		aN = aG
		goto j
	}
	aH = 0
	C = o - p
	aI = aH
	D = aH
D:
	E = Fn5094(m, 2, l0)
	a = m.M
	if E == 0 {
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	aJ = bf << 8
	if base.I32_extend16_s(aJ) < 0 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aK = (aJ | bg) & 65535
	if C != 1 {
		goto k
	}
	if aK != 0 {
		goto k
	}
	I = 17016903
	goto g
b:
	av = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(bb+88)))
	if aw == av {
		ax = av
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bc
E:
	if ax == 0 {
		goto i
	}
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(i+c<<2))) = ap
	w = b + 8
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	x = int32(uint32(aq) >> 3)
	if x == 0 {
		goto l
	}
	ar = 3
	as = x << 2
	y = x<<(uint(ar)%32) | aq&ar
	j = 0
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(w+as+j)))
	if a9 != 0 {
		goto G
	}
	at = j + -4
	if as+at != 0 {
		y = y + -8
		j = at
		goto F
	}
	au = 1
H:
	*(*int32)(unsafe.Add(a, uint32(w))) = au
l:
	ba = Fn1803(m, b)
	a = m.M
	d = ba
	goto a
I:
	ap = an
	goto e
f:
	an = int32(int64(base.I32_extend16_s(am)<<(uint(u)%32)) + int64(ak))
	ao = t + -1
	if ao != 0 {
		t = ao
		ak = an
		u = u + 15
		goto x
	}
	goto I
G:
	if j == 0 {
		goto l
	}
	au = y
	goto H
c:
	aT = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if aU == aT {
		aV = aT
		goto J
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = bk
J:
	if aV != 0 {
		goto h
	}
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(i+c<<1))) = uint16(aN)
	F = b + 8
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	G = int32(uint32(aO) >> 3)
	if G == 0 {
		goto m
	}
	aP = 3
	aQ = G << 2
	H = G<<(uint(aP)%32) | aO&aP
	k = 0
K:
	bh = *(*int32)(unsafe.Add(a, uint32(F+aQ+k)))
	if bh != 0 {
		goto L
	}
	aR = k + -4
	if aQ+aR != 0 {
		H = H + -8
		k = aR
		goto K
	}
	aS = 1
M:
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
m:
	bi = Fn1803(m, b)
	a = m.M
	d = bi
	goto a
N:
	aN = aL
	goto j
k:
	aL = int32(int64(aI) + int64(aK<<(uint(D)%32)))
	aM = C + -1
	if aM != 0 {
		C = aM
		aI = aL
		D = D + 15
		goto D
	}
	goto N
L:
	if k == 0 {
		goto m
	}
	aS = H
	goto M
}
func Fn5233(m *base.Module) int32 {
	a := m.M
	var aS, r, aT, H, aU, aV, aW, aX, l, aY, s, aZ, a0, a1, t, a2 int32
	var f, a3, X, a4, u, a5, b, v, a6, I, Y, Z, a7, a8, J, a9 int32
	var h, K, aa, ba, ab, bb, w, L, N, x, bc, ac, O, ad, bd, g int32
	var y, be, ae, af, n, i, bf, ag, bg, z, P, d, ah, bh, bi, ai int32
	var bj, bk, bl, aj, ak, al, A, am, an, B, ao, ap, bm, C, bn, bo int32
	var bp, aq, bq, Q, R, br, ar, bs, bt, bu, D, bv, as, bw, bx, at int32
	var by, bz, bA, bB, bC, bD, bE, bF, au, bG, av, S, T, bH, o, bI int32
	var aw, bJ, bK, ax, E, ay, az, aA, bL, bM, e, bN, bO, bP, bQ, bR int32
	var bS, bT, c, bU, bV, bW, U, bX, bY, bZ, V, aB, b0, aC, aD, aE int32
	var aF, b1, aG, b2, F, b3, aH, aI, aJ, p, j, b4, aK, b5, W, aL int32
	var b6, aM, b7, G, b8, aN, aO, aP, q, k, b9, aQ, ca, cb, cc, cd int32
	var ce, cf, aR int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ba, bc, be, bf, bl, bq, by, bA, bD, bK, bL, bT, bZ, b0, b2, b3
	_, _, _, _, _, _, _, _ = b4, b5, b6, b7, b8, b9, cc, ce
	aS = *(*int32)(unsafe.Add(a, _consts[75]))
	if aS == 0 {
		return 0
	}
	r = *(*int32)(unsafe.Add(a, _consts[76]))
	aT = *(*int32)(unsafe.Add(a, _consts[77]))
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = Fn5698(m)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, _consts[56]))
	if base.B2i32(aU == aV) == 0 {
		goto q
	}
	if H != r {
		t = r
		goto g
	}
	b = r
a:
	v = b + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(a6+3676))) = I
	Fn5234(m, b, I)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(Y+3724))) = b
	Z = b + 108
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y+3728))) = a7
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, _consts[79])) = a8
	*(*int64)(unsafe.Add(a, _consts[80])) = 0
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(J+3720)))
	h = a9 + 920
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K != 0 {
		goto r
	}
	aa = I
s:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aa)
	if K == 0 {
		goto t
	}
	ba = Fn5057(m, h, -1, 0)
	a = m.M
t:
	ab = *(*int32)(unsafe.Add(a, uint32(J+3696)))
	if ab != b {
		w = ab
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = bb
u:
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(N+4))) = L
v:
	if L == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = N
w:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(J+3696))) = b
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bc = base.B2i32(x == 1)
	if x == 1 {
		goto x
	}
	ac = x
y:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ac)
	if x == 1 {
		goto z
	}
	Fn5083(m, h)
	a = m.M
z:
	if w == 0 {
		goto A
	}
	O = w
B:
	*(*int32)(unsafe.Add(a, uint32(O+32))) = 3
	ad = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if ad != 0 {
		O = ad
		goto B
	}
A:
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	g = bd + 20
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	be = base.B2i32(y == 1)
	if y == 1 {
		goto C
	}
	ae = y
D:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ae)
	if y == 1 {
		goto h
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if af&1 == 0 {
		goto i
	}
	n = af
E:
	if n&2 == 0 {
		goto F
	}
	Fn5157(m, g, 1905, g)
	a = m.M
h:
	Fn5316(m, w, 0)
	a = m.M
	bg = Fn5235(m)
	a = m.M
	z = 19666356
	P = 1
G:
	d = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	if d == 0 {
		goto j
	}
	if d == 19619644 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, _consts[81]))
	if ah == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bh != 19610276 {
		goto k
	}
	bi = Fn2344(m, d, ah, 2)
	a = m.M
	if bi == 1 {
		goto b
	}
k:
	ai = *(*int32)(unsafe.Add(a, _consts[82]))
	if ai == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bj != 19610276 {
		goto l
	}
	bk = Fn2344(m, d, ai, 2)
	a = m.M
	if bk == 1 {
		goto b
	}
l:
	bl = Fn5256(m, P, 0)
	a = m.M
b:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	al = P + 1
	if al != 65 {
		z = z + 8
		P = al
		goto G
	}
	A = *(*int32)(unsafe.Add(a, _consts[81]))
	if A == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = an
	if an != 0 {
		goto d
	}
	Fn2323(m, A)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, _consts[82]))
	if B == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto e
	}
	Fn2323(m, B)
	a = m.M
e:
	bm = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = *(*int32)(unsafe.Add(a, uint32(C+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+3732)))
	if bo == bm {
		goto H
	}
	bp = Fn4461(m, C)
	a = m.M
	aq = 2
	bq = Fn4575(m, C, aq, aq)
	a = m.M
	Fn4451(m, C, bp)
	a = m.M
H:
	Q = b + 8
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	br = Fn5310(m, R)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(br+152)))
	bs = Fn5578(m, R, 16905413, ar)
	a = m.M
	if -1 < bs {
		goto I
	}
	Fn4471(m, 16905376, 0)
	a = m.M
I:
	bt = Fn5578(m, R, 16813124, ar)
	a = m.M
	if -1 < bt {
		goto J
	}
	Fn4471(m, 16813087, 0)
	a = m.M
J:
	Fn5236(m, b)
	a = m.M
	bu = Fn5235(m)
	a = m.M
	Fn5772(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(Q)))
	bv = Fn5310(m, D)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(bv+152)))
	bw = Fn5578(m, D, 16874983, as)
	a = m.M
	if -1 < bw {
		goto K
	}
	Fn4471(m, 16874946, 0)
	a = m.M
K:
	bx = Fn5578(m, D, 16820496, as)
	a = m.M
	if -1 < bx {
		goto L
	}
	Fn4471(m, 16820340, 0)
	a = m.M
L:
	Fn4818(m, D)
	a = m.M
	at = 0
	by = 1928
	bz = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn4730(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[83])) = at
	bA = 1916
	bB = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = at
	Fn2553(m, bB)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, _consts[85]))
	if bC == 0 {
		goto M
	}
	Fn7399(m)
	a = m.M
	bD = 5656
	bE = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn5714(m, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, _consts[85]))
	Fn5712(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
M:
	au = *(*int32)(unsafe.Add(a, _consts[86]))
	if au == 0 {
		goto N
	}
	Fn5712(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[86])) = 0
N:
	bG = *(*int32)(unsafe.Add(a, _consts[87]))
	if bG == 0 {
		goto O
	}
	av = 0
	S = av
	T = av
P:
	bH = *(*int32)(unsafe.Add(a, _consts[87]))
	o = bH + S
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if bI == 0 {
		goto Q
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	bJ = *(*int32)(unsafe.Add(a, uint32(o+20)))
	bK = Fn8689(m, T, bJ)
	a = m.M
	ax = o + 4
	E = *(*int32)(unsafe.Add(a, uint32(ax)))
	if E == aw {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = az
	if az != 0 {
		goto f
	}
	Fn2323(m, E)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = -1
Q:
	aA = T + 1
	if aA != 65 {
		S = S + 32
		T = aA
		goto P
	}
	bL = 5664
	bM = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn2582(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
O:
	Fn7400(m)
	a = m.M
	e = b + 8
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = Fn5336(m)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn4439(m, bP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn1239(m, bQ)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn3152(m, bR)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2933(m, bS)
	a = m.M
	Fn5278(m, b)
	a = m.M
	if bN != bO {
		goto R
	}
	Fn5585(m, b)
	a = m.M
	Fn5467(m)
	a = m.M
	Fn4632(m)
	a = m.M
	Fn5176(m)
	a = m.M
	bT = Fn5868(m)
	a = m.M
R:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2929(m, c)
	a = m.M
	Fn3498(m, c)
	a = m.M
	Fn5614(m, c)
	a = m.M
	Fn4441(m, c)
	a = m.M
	Fn1240(m, c)
	a = m.M
	Fn1460(m, c)
	a = m.M
	Fn1868(m, c)
	a = m.M
	Fn5724(m, c)
	a = m.M
	Fn4511(m, c)
	a = m.M
	Fn2385(m, c)
	a = m.M
	Fn2847(m, c)
	a = m.M
	Fn1026(m, c)
	a = m.M
	Fn3491(m, c)
	a = m.M
	Fn3499(m, c)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn2338(m, bU+5792, 1)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn5815(m, bV)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn2588(m, bW)
	a = m.M
	Fn5311(m, b)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(Q)))
	bX = *(*int32)(unsafe.Add(a, _consts[77]))
	if U != bX {
		goto S
	}
	bY = *(*int32)(unsafe.Add(a, uint32(U+3720)))
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[88]))) = 0
S:
	Fn5279(m, U)
	a = m.M
	bZ = 1780
	V = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if V != 0 {
		goto T
	}
	aB = 1
U:
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(aB)
	if V != 0 {
		b0 = Fn5057(m, 19666948, -1, 1)
		a = m.M
	}
	aC = *(*int32)(unsafe.Add(a, _consts[90]))
	if aC < 1 {
		goto V
	}
	aD = aC
W:
	aE = aD + -1
	aF = aE << 2
	b1 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[91])))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[91]))) = aG
	*(*int32)(unsafe.Add(a, _consts[90])) = aE
	b2 = 1780
	F = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	b3 = base.B2i32(F == 1)
	if F == 1 {
		goto X
	}
	aH = F
Y:
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(aH)
	if F == 1 {
		goto m
	}
	aI = 19666948
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if aJ&1 == 0 {
		goto n
	}
	p = aJ
Z:
	if p&2 == 0 {
		goto aa
	}
	Fn5157(m, aI, 1905, aI)
	a = m.M
m:
	m.T0[b1].(func(*base.Module))(m)
	a = m.M
	b5 = 1780
	W = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if W != 0 {
		goto ab
	}
	aL = 1
ac:
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(aL)
	if W != 0 {
		b6 = Fn5057(m, 19666948, -1, 1)
		a = m.M
	}
	aM = *(*int32)(unsafe.Add(a, _consts[90]))
	if 0 < aM {
		aD = aM
		goto W
	}
V:
	b7 = 1780
	G = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	b8 = base.B2i32(G == 1)
	if G == 1 {
		goto ad
	}
	aN = G
ae:
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(aN)
	if G == 1 {
		goto o
	}
	aO = 19666948
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if aP&1 == 0 {
		goto p
	}
	q = aP
af:
	if q&2 == 0 {
		goto ag
	}
	Fn5157(m, aO, 1905, aO)
	a = m.M
o:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[4]))
	cc = Fn9475(m, cb)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[7]))
	ce = Fn9475(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[92])) = ca
	cf = 0
	*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(cf)
	if -1 < bu {
		goto ah
	}
	aR = -1
ai:
	return aR
g:
	a2 = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f == a2 {
		goto aj
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f+120)))
	if a3 == 0 {
		goto ak
	}
	Fn4341(m, f)
	a = m.M
ak:
	X = f + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a4 & -17
	u = 0
	*(*int32)(unsafe.Add(a, uint32(f+32))) = u
	*(*int32)(unsafe.Add(a, _consts[12])) = u
	*(*int32)(unsafe.Add(a, _consts[0])) = u
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Fn4654(m, a5, f, u)
	a = m.M
aj:
	if t == 0 {
		goto al
	}
	Fn5299(m, t)
	a = m.M
al:
	b = t
	goto a
q:
	aW = *(*int32)(unsafe.Add(a, uint32(H+8)))
	aX = *(*int32)(unsafe.Add(a, _consts[77]))
	if aW == aX {
		b = r
		goto a
	}
	l = Fn5298(m, aT, 2)
	a = m.M
	if l == 0 {
		b = H
		goto a
	}
	aY = Fn5698(m)
	a = m.M
	s = l + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ | 2
	*(*int32)(unsafe.Add(a, uint32(l+108))) = aY
	a0 = *(*int32)(unsafe.Add(a, _consts[92]))
	if a0 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = l
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a1 | 8
am:
	t = l
	goto g
r:
	aa = K
	goto s
x:
	ac = 0
	goto y
C:
	ae = 0
	goto D
i:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	goto i
F:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bf = base.B2i32(i == n&255)
	if i == n&255 {
		goto ao
	}
	ag = i
ap:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ag)
	if i == n&255 {
		goto h
	}
	if i&1 != 0 {
		n = i
		goto E
	}
	goto an
ao:
	ag = 0
	goto ap
j:
	if d == 0 {
		goto c
	}
	goto b
T:
	aB = V
	goto U
X:
	aH = aG
	goto Y
n:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	goto n
aa:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	b4 = base.B2i32(j == p&255)
	if j == p&255 {
		goto ar
	}
	aK = j
as:
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(aK)
	if j == p&255 {
		goto m
	}
	if j&1 != 0 {
		p = j
		goto Z
	}
	goto aq
ar:
	aK = 0
	goto as
ab:
	aL = W
	goto ac
ad:
	aN = 0
	goto ae
p:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	goto p
ag:
	k = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	b9 = base.B2i32(k == q&255)
	if k == q&255 {
		goto au
	}
	aQ = k
av:
	*(*uint8)(unsafe.Add(a, _consts[89])) = uint8(aQ)
	if k == q&255 {
		goto o
	}
	if k&1 != 0 {
		q = k
		goto af
	}
	goto at
au:
	aQ = 0
	goto av
ah:
	aR = bg
	goto ai
}
func Fn5297(m *base.Module, l0 int32) {
	a := m.M
	var q, r, L, b, N, j, O, P, Q, k, R, S, s, f, T, U int32
	var V, W, c, X, t, Y, g, Z, aa, ab, ac, u, ad, v, w, ae int32
	var x, y, af, ag, z, ah, ai, aj, ak, e, A, al, l, n, B, am int32
	var o, h, an, C, p, ao, ap, D, aq, d, ar, E, as, i, at, au int32
	var av, aw, F, ax, G, H, ay, I, J, az, aA, K, aB int32
	_, _, _, _ = R, ac, an, aw
	q = l0 + 3656
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r + -1
	if r != 1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+3660)))
	if L == 0 {
		goto a
	}
	b = Fn5298(m, l0, 2)
	a = m.M
	if b == 0 {
		goto b
	}
	N = m.G0
	j = N - 16
	m.G0 = j
	O = *(*int32)(unsafe.Add(a, _consts[94]))
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 1
	P = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if P != 0 {
		goto e
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(Q)
e:
	k = 19666336
	R = Fn9331(m, k)
	a = m.M
	S = Fn9332(m, k, 19551284)
	a = m.M
	if S != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = k
c:
	s = Fn9342(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	m.G0 = j + 16
	f = b + 16
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T | 2
	*(*int32)(unsafe.Add(a, uint32(b+108))) = s
	U = *(*int32)(unsafe.Add(a, _consts[92]))
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[92])) = b
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = V | 8
b:
	W = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == W {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if X != 0 {
	}
	t = c + 16
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = Y & -17
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = g
	*(*int32)(unsafe.Add(a, _consts[12])) = g
	*(*int32)(unsafe.Add(a, _consts[0])) = g
	Z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn4651(m, Z, c, g)
	a = m.M
f:
	if b == 0 {
		goto d
	}
	if b == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if aa != 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if ab != 0 {
		goto i
	}
	Fn4007(m, b)
	a = m.M
i:
	Fn4653(m, b)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = b
	u = 8
	ad = *(*int32)(unsafe.Add(a, uint32(b+u)))
	*(*int32)(unsafe.Add(a, _consts[12])) = ad
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1
	v = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w&u != 0 {
		z = w
		goto j
	}
	ae = 0
	x = *(*int32)(unsafe.Add(a, _consts[92]))
	if x == ae {
		goto k
	}
	y = x + 16
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = af & -9
k:
	*(*int32)(unsafe.Add(a, _consts[92])) = b
	ag = *(*int32)(unsafe.Add(a, uint32(b+16)))
	z = ag | 8
j:
	*(*int32)(unsafe.Add(a, uint32(v))) = z | 16
	ah = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if ah == 0 {
		goto d
	}
	Fn4342(m, b)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != ai {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+56)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if aj != ak {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(e+3676))) = 1
	A = 0
	Fn5234(m, b, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+3724))) = b
	al = *(*int32)(unsafe.Add(a, uint32(b+108)))
	*(*int32)(unsafe.Add(a, uint32(e+3728))) = al
	l = Fn5315(m, b)
	a = m.M
	if l == A {
		goto n
	}
	n = l
o:
	Fn5324(m, n)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if B != 0 {
		n = B
		goto o
	}
n:
	am = *(*int32)(unsafe.Add(a, uint32(e+3720)))
	Fn5326(m, am)
	a = m.M
	o = e + 20
	h = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	an = base.B2i32(h == 1)
	if h == 1 {
		goto p
	}
	C = h
q:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(C)
	if h == 1 {
		goto r
	}
	Fn5083(m, o)
	a = m.M
r:
	Fn5316(m, l, 0)
	a = m.M
	p = b + 8
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn4822(m, ao)
	a = m.M
	Fn5236(m, b)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn4819(m, ap)
	a = m.M
	Fn5237(m, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn5343(m, D)
	a = m.M
	Fn5279(m, D)
	a = m.M
	aq = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d == aq {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if ar != 0 {
	}
	E = d + 16
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = as & -17
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = i
	*(*int32)(unsafe.Add(a, _consts[12])) = i
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	at = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn4651(m, at, d, i)
	a = m.M
s:
	if c == 0 {
		goto a
	}
	if c == 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	if au != 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if av != 0 {
		goto v
	}
	Fn4007(m, c)
	a = m.M
v:
	Fn4653(m, c)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	F = 8
	ax = *(*int32)(unsafe.Add(a, uint32(c+F)))
	*(*int32)(unsafe.Add(a, _consts[12])) = ax
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 1
	G = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H&F != 0 {
		K = H
		goto w
	}
	ay = 0
	I = *(*int32)(unsafe.Add(a, _consts[92]))
	if I == ay {
		goto x
	}
	J = I + 16
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = az & -9
x:
	*(*int32)(unsafe.Add(a, _consts[92])) = c
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	K = aA | 8
w:
	*(*int32)(unsafe.Add(a, uint32(G))) = K | 16
	aB = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if aB == 0 {
		goto a
	}
	Fn4342(m, c)
	a = m.M
a:
	return
h:
	Fn5245(m, 16875604, 16890690)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn5245(m, 16875604, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn5245(m, 16841975, 16897828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn5245(m, 16841975, 16788489)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	C = 0
	goto q
u:
	Fn5245(m, 16875604, 16890690)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn5245(m, 16875604, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, k, b, l, c, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var e, d, f int64
	g = 0
	h = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if h != g {
		e = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
		*(*int64)(unsafe.Add(a, uint32(l0))) = e
		return
	}
	i = 0
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if k == i {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if b != 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, _consts[104])) = d
	*(*int64)(unsafe.Add(a, _consts[112])) = d
	*(*int64)(unsafe.Add(a, _consts[120])) = d
a:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	return
c:
	c = 16
	n = int32(uint32(b*459708641+-449664168) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(n)
	o = int32(uint32(b*984011701+-728255879) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[98])) = uint8(o)
	p = int32(uint32(b*1014558745+2090033518) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(p)
	q = int32(uint32(b*748126541+-772776505) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[100])) = uint8(q)
	r = int32(uint32(b*-605770863+-1185402796) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(r)
	s = int32(uint32(b*-2027505627+-1951066587) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(s)
	t = int32(uint32(b*-939968183+-424843894) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[103])) = uint8(t)
	u = int32(uint32(b*-389939651+586225427) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(u)
	v = int32(uint32(b*1136269121+1043415696) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(v)
	w = int32(uint32(b*1454385557+1345953809) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[106])) = uint8(w)
	x = int32(uint32(b*1084380025+-2129044250) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[107])) = uint8(x)
	y = int32(uint32(b*1450893357+-2072587105) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[108])) = uint8(y)
	z = int32(uint32(b*-2144597007+-305857012) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(z)
	A = int32(uint32(b*2137790469+-1763861443) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(A)
	B = int32(uint32(b*1744563881+2006221698) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(B)
	C = int32(uint32(b*-1065380067+-1462599061) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(C)
	D = int32(uint32(b*-191841887+2115878600) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[113])) = uint8(D)
	E = int32(uint32(b*203977589+548247209) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[114])) = uint8(E)
	F = int32(uint32(b*257342169+773150046) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(F)
	G = int32(uint32(b*675975949+-1567142793) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(G)
	H = int32(uint32(b*-570470319+159719620) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[117])) = uint8(H)
	I = int32(uint32(b*1170746341+-755606699) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[118])) = uint8(I)
	J = int32(uint32(b*-1443076087+505908858) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[119])) = uint8(J)
	K = int32(uint32(b*214013+2531011) >> (uint(c) % 32))
	*(*uint8)(unsafe.Add(a, _consts[120])) = uint8(K)
	goto a
b:
	l = Fn5464(m, 19948296, 24, 0)
	a = m.M
	if -1 < l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16863815
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16792504
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn5616(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, aU, b, aV, O, P, f, Q, o, p, aW, aX, R, e, S, T int32
	var U, aY, V, W, X, Y, Z, y, aa, aZ, ab, a0, c, z, ac, q int32
	var a1, ad, ae, af, a2, ag, a3, ah, ai, a4, a5, r, aj, a6, a7, a8 int32
	var ak, g, A, a9, ba, B, bb, bc, bd, al, am, be, C, an, ao, ap int32
	var aq, ar, bf, bg, as, at, bh, d, bi, bj, h, bk, bl, au, bm, D int32
	var bn, av, E, bo, bp, bq, aw, br, ax, bs, j, ay, bt, l, az, aA int32
	var s, t, aB, u, bu, bv, bw, bx, by, bz, bA, bB, v, F, G, bC int32
	var i, H, bD, bE, bF, aC, aD, k, bG, aE, aF, bH, aG, bI, aH, aI int32
	var bJ, aJ, aK, aL, bK, n, aM, aN, aO, w, x, I, J, bL, bM, bN int32
	var bO, aP, K, aQ, aR, L, aS, aT, bP, bQ, bR, bS, bT, bU, bV, bW int32
	_, _, _, _ = br, bs, bz, bJ
	N = 0
	aU = m.G0
	b = aU - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 17461584
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	O = 1
	P = base.B2i32(l0 < O) | base.B2i32(l1 == N)
	if P != 0 {
		goto s
	}
	f = l0
t:
	if -1 < f {
		goto u
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	c = 0
j:
	if c == 0 {
		goto e
	}
	if P != 0 {
		goto v
	}
	z = l1
w:
	ac = f
	q = N
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(z+q)))
	ad = Fn3305(m, a1, -1)
	a = m.M
	if ad != 0 {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	bV = *(*int32)(unsafe.Add(a, _consts[7]))
	bW = Fn9480(m, bV)
	a = m.M
	Fn5228(m, bW, 1, 16782033, 16783208, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	f = O
	goto t
u:
	Q = 0
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	if p == Q {
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59]))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60]))) = aX + -1
	Fn2386(m, p)
	a = m.M
	e = p
A:
	if f != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
C:
	W = *(*int32)(unsafe.Add(a, _consts[12]))
	X = *(*int32)(unsafe.Add(a, uint32(W+3836)))
	Y = X + 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	y = e + -8
	*(*int32)(unsafe.Add(a, uint32(Z))) = y
	aa = e + -4
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z | aZ&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = f
	*(*int32)(unsafe.Add(a, uint32(e+8))) = f
	ab = W + 3824
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y))) = y
	c = e
	goto j
k:
	c = V
	goto j
z:
	R = Fn4588(m, 19608672)
	a = m.M
	if R == 0 {
		V = Q
		goto k
	}
	e = R
	goto A
B:
	S = Fn2580(m, f, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = S
	if S != 0 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
l:
	aY = Fn4493(m)
	a = m.M
	V = aY
	goto k
v:
	z = b + 28
	goto w
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	ah = 16783275
	ai = Fn9540(m, ah)
	a = m.M
	if -1 < ai {
		goto E
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, a5, 16876201)
	a = m.M
	g = a4
F:
	if g == 0 {
		goto G
	}
	A = *(*int32)(unsafe.Add(a, uint32(a3+3840)))
	if A != 0 {
		goto H
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn4467(m, ba, 16899179)
	a = m.M
	an = a9
I:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto m
	}
	Fn2323(m, g)
	a = m.M
m:
	if an != 0 {
		goto J
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto n
	}
	Fn2323(m, c)
	a = m.M
n:
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	bg = Fn9480(m, bf)
	a = m.M
	Fn5228(m, bg, 1, 16782033, 16783228, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(a2+q))) = ad
	ag = ac + -1
	if ag != 0 {
		ac = ag
		q = q + 4
		goto x
	}
	goto D
J:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto o
	}
	Fn2323(m, c)
	a = m.M
o:
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bh = m.G0
	d = bh - 65568
	m.G0 = d
	bi = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if bi != 0 {
		goto K
	}
	u = 0
f:
	m.G0 = d + 65568
	if u == 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bu == 0 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, _consts[121]))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+87))))
	if bw&16 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 19718580
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[9]))
	bz = Fn4454(m, by, 17030080, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bx
N:
	bT = *(*int32)(unsafe.Add(a, _consts[7]))
	bU = Fn9480(m, bT)
	a = m.M
	Fn5228(m, bU, 1, 16782033, 16875004, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	r = 0
	aj = Fn3308(m, ah, ai, 1, r, r)
	a = m.M
	if aj == r {
		ak = r
		goto O
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[12]))
	a8 = Fn3312(m, a7, aj, a6)
	a = m.M
	ak = a8
O:
	g = ak
	goto F
H:
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if bb&32 != 0 {
		goto P
	}
	if B == 19614240 {
		goto Q
	}
	bc = Fn2866(m, B, 19614240)
	a = m.M
	if bc == 0 {
		goto R
	}
Q:
	bd = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bd, 16789825)
	a = m.M
	C = -1
p:
	an = base.B2i32(C == 0)
	goto I
P:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
S:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = am + 1
T:
	be = Fn1946(m, A, g, c)
	a = m.M
	C = be
	goto p
R:
	Fn4503(m, 16937485, 2799)
	a = m.M
	C = -1
	goto p
U:
	bR = *(*int32)(unsafe.Add(a, _consts[7]))
	bS = Fn9480(m, bR)
	a = m.M
	Fn5228(m, bS, 1, 16782033, 16875046, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bP = *(*int32)(unsafe.Add(a, _consts[7]))
	bQ = Fn9480(m, bP)
	a = m.M
	Fn5228(m, bQ, 1, 16782033, 16783250, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
K:
	bj = *(*int32)(unsafe.Add(a, uint32(b+24)))
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = Fn9553(m, h, 17276504)
	a = m.M
	if bk != 0 {
		goto V
	}
	bl = Fn5849(m, d+49184, 4096)
	a = m.M
	if bl != 0 {
		goto W
	}
	u = 0
	goto f
b:
	aB = Fn3305(m, s, t)
	a = m.M
	if aB != 0 {
		goto X
	}
	u = -1
	goto f
V:
	D = 0
	bn = Fn9553(m, h, 17276516)
	a = m.M
	if bn == D {
		s = h
		t = D
		goto b
	}
	av = Fn5845(m, h, d+32784, 4097)
	a = m.M
	if 1 <= av {
		goto Y
	}
	j = h
c:
	ay = d + 49184
	bt = Fn5846(m, j, ay, 4096)
	a = m.M
	if bt != 0 {
		goto Z
	}
	l = j
aa:
	az = Fn9558(m, l, 47)
	a = m.M
	if az == 0 {
		s = l
		t = D
		goto b
	}
	aA = (az - l + 4) >> 2
	s = l
	t = aA - base.B2i32(1 < aA)
	goto b
W:
	au = d + 49184
	bm = Fn9555(m, au)
	a = m.M
	s = au
	t = bm
	goto b
Y:
	E = d + 32784
	*(*int32)(unsafe.Add(a, uint32(E+av<<2))) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	if bo == 47 {
		j = E
		goto c
	}
	bp = Fn9552(m, d+32784, 47)
	a = m.M
	if bp == 0 {
		j = h
		goto c
	}
	bq = Fn9558(m, h, 47)
	a = m.M
	if bq == 0 {
		j = E
		goto c
	}
	aw = 4096
	br = Fn9557(m, d, h, aw)
	a = m.M
	ax = Fn9558(m, d, 47)
	a = m.M
	bs = Fn9557(m, ax+4, d+32784, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[123]))) = 0
	j = d
	goto c
Z:
	l = ay
	goto aa
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aB
	u = 1
	goto f
M:
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	v = *(*int32)(unsafe.Add(a, uint32(bB+3840)))
	if v != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aT
	if aT != 0 {
		goto a
	}
	Fn2323(m, L)
	a = m.M
	goto a
ab:
	F = 19718580
	G = b + 12
	bC = m.G0
	i = bC - 16
	m.G0 = i
	H = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if H == 19614240 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H+84)))
	if bD&536870912 != 0 {
		goto g
	}
	bE = Fn2866(m, H, 19614240)
	a = m.M
	if bE != 0 {
		goto g
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	I = -1
q:
	m.G0 = i + 16
	if I <= -1 {
		goto N
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(J+4)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+87))))
	if bN&2 != 0 {
		goto ac
	}
	Fn4503(m, 16937432, 534)
	a = m.M
	aP = -1
ad:
	if aP <= -1 {
		goto U
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aR
	if aR != 0 {
		goto d
	}
	Fn2323(m, K)
	a = m.M
	goto d
g:
	bF = *(*int32)(unsafe.Add(a, _consts[121]))
	if bF != 19646544 {
		goto ae
	}
	aC = *(*int32)(unsafe.Add(a, _consts[124]))
	if aC != -1 {
		aL = aC
		goto r
	}
ae:
	aD = Fn2347(m, F)
	a = m.M
	if aD != -1 {
		aL = aD
		goto r
	}
	k = Fn4477(m)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
	if bG == aE {
		goto af
	}
	Fn4456(m, k)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	I = -1
	goto q
r:
	bK = Fn1934(m, v, F, aL, i+12)
	a = m.M
	if bK != -3 {
		goto ag
	}
	w = 0
	x = -1
i:
	*(*int32)(unsafe.Add(a, uint32(G))) = w
	I = x
	goto q
af:
	aF = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if aF != 19614240 {
		goto ah
	}
	aH = 17017318
	aI = aE
ai:
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	bJ = Fn4454(m, aI, aH, i)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto h
	}
	Fn2323(m, k)
	a = m.M
	goto h
ah:
	bH = Fn2866(m, aF, 19614240)
	a = m.M
	if bH != 0 {
		goto aj
	}
	aG = 17017359
ak:
	bI = *(*int32)(unsafe.Add(a, _consts[9]))
	aH = aG
	aI = bI
	goto ai
aj:
	aG = 17017318
	goto ak
ag:
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n == 0 {
		aM = 0
		w = aM
		x = aM
		goto i
	}
	aN = 1
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		w = n
		x = aN
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aO + 1
	w = n
	x = aN
	goto i
ac:
	bO = Fn1699(m, J, 0, bL)
	a = m.M
	aP = bO
	goto ad
}
func Fn5864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var L, N, d, r, O, aq, P, ar, u, v, e, f, k, l, Q, n int32
	var o, as, at, R, w, x, y, z, b, c, g, S, A, T, U, V int32
	var h, i, W, X, B, Y, C, Z, aa, D, ab, E, ac, s, p, ad int32
	var ae, t, af, F, G, H, ag, q, ah, ai, aj, I, ak, J, al, am int32
	var j, K, an, ao, ap int32
	if l0 == l2 {
		return 0
	}
	if l1 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	L = -1
	N = 0
	d = N
	r = N
g:
	O = l0 + d
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	P = l2 + d
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aq != ar {
		goto h
	}
	u = r + -1
	v = d + 1
	if l1+L == d {
		goto i
	}
	if l3+L != d {
		d = v
		r = u
		goto g
	}
i:
	e = l1 + u
	f = l3 + u
	k = l0 + v
	l = l2 + v
c:
	if e == 0 {
		y = e
		z = f
		goto a
	}
	if f == 0 {
		y = e
		z = f
		goto a
	}
	Q = -1
	n = e
	o = f
j:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k+Q+n))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l+Q+o))))
	if as != at {
		y = n
		z = o
		goto a
	}
	R = -1
	w = o + R
	x = n + R
	if n == 1 {
		b = w
		c = x
		goto d
	}
	if o != 1 {
		n = x
		o = w
		goto j
	}
	b = w
	c = x
d:
	if c == 0 {
		goto k
	}
	if b != 0 {
		goto l
	}
k:
	return (c + b) << 1
b:
	e = l1
	f = l3
	k = l0
	l = l2
	goto c
h:
	e = l1 + r
	f = l3 + r
	k = O
	l = P
	goto c
a:
	b = z
	c = y
	goto d
l:
	if 40 < uint32(c) {
		goto m
	}
	if uint32(b) < 41 {
		goto n
	}
m:
	return l4 + 1
n:
	if uint32(b) < uint32(c) {
		goto o
	}
	g = c
	S = k
	A = b
	T = l
p:
	if uint32(l4) < uint32((A-g)<<1) {
		goto q
	}
	U = 3
	V = g & U
	if uint32(g+-1) < uint32(U) {
		Z = 2
		aa = 0
		goto r
	}
	h = l5
	i = 2
	W = 0
s:
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h+12))) = i + 6
	X = 8
	B = 4
	*(*int32)(unsafe.Add(a, uint32(h+X))) = i + B
	*(*int32)(unsafe.Add(a, uint32(h+B))) = i + 2
	Y = i + X
	C = W + B
	if g&60 != C {
		h = h + 16
		i = Y
		W = C
		goto s
	}
	if V == 0 {
		goto t
	}
	Z = Y
	aa = C
r:
	D = l5 + aa<<2
	ab = V
	E = Z
u:
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	ac = ab + -1
	if ac != 0 {
		D = D + 4
		ab = ac
		E = E + 2
		goto u
	}
t:
	s = 0
v:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(T+s))))
	if uint32((p+-65)&255) < 26 {
		goto w
	}
	ad = p
x:
	ae = s << 1
	t = l5
	af = g
	F = -1
	G = ae
	H = S
	ag = ae
y:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if (q^p)&31 == 0 {
		goto z
	}
	I = 2
e:
	ak = I + ag
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(G) < uint32(J) {
		goto A
	}
	al = J
B:
	am = al + 2
	if uint32(am) < uint32(ak) {
		goto C
	}
	j = ak
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	if uint32(j) < uint32(F) {
		goto E
	}
	K = F
F:
	an = af + -1
	if an != 0 {
		t = t + 4
		af = an
		F = K
		G = j
		H = H + 1
		ag = J
		goto y
	}
	if uint32(K) <= uint32(l4) {
		goto G
	}
	return l4 + 1
o:
	g = b
	S = l
	A = c
	T = k
	goto p
f:
	return ap
q:
	ap = l4 + 1
	goto f
w:
	ad = p | 32
	goto x
z:
	ah = 255
	if p&ah == q&ah {
		I = 0
		goto e
	}
	if uint32((q+-65)&255) < 26 {
		goto H
	}
	ai = q
I:
	if ad&255 == ai&255 {
		goto J
	}
	aj = 2
K:
	I = aj
	goto e
H:
	ai = q | 32
	goto I
J:
	aj = 1
	goto K
A:
	al = G
	goto B
C:
	j = am
	goto D
E:
	K = j
	goto F
G:
	ao = s + 1
	if ao != A {
		s = ao
		goto v
	}
	ap = j
	goto f
}
func Fn5984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, p, U, V, W, q, aD, aE, c, X, t, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, u, aS, aT, aU, aV, Y, v int32
	var Z, aW, G, w, aX, aa, d, aY, x, aZ, H, y, a0, ab, ac, a1 int32
	var a2, a3, I, l, J, ad, a4, ae, a5, K, af, a6, ag, a7, a8, L int32
	var h, n, N, O, z, a9, ah, ba, r, bb, bc, A, bd, ai, be, aj int32
	var ak, s, bf, bg, al, bh, bi, am, bj, an, B, ao, ap, bk, bl, aq int32
	var C, ar, as, bm, P, at, Q, au, e, i, j, bn, av, R, bo, f int32
	var D, bp, bq, br, E, aw, ax, ay, S, bs, g, F, bt, bu, bv, o int32
	var az, aA, k int32
	var bw, bx, T, aB, by int64
	_, _, _, _, _, _, _, _, _, _ = aK, aM, aR, aU, aX, a0, a2, a9, bb, bd
	aC = m.G0
	b = aC - 48
	m.G0 = b
	if l1 == 0 {
		goto h
	}
	if l2 != 1 {
		goto h
	}
	if l3 == 0 {
		W = l1
		goto m
	}
h:
	p = 0
	U = 1
	V = Fn4625(m, l1, l2, p, l3, 19856528, U, U, p, p, b+28)
	a = m.M
	if V == p {
		k = p
		goto b
	}
	W = V
m:
	q = *(*int32)(unsafe.Add(a, uint32(W)))
	aD = 0
	bw = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bx
	aE = m.G0
	c = aE - 64
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if X != 0 {
		goto n
	}
	t = 16972970
o:
	aF = Fn575(m, q)
	a = m.M
	if aF == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	T = Fn1816(m, q, c+60)
	a = m.M
	if T != -1 {
		goto q
	}
	aG = Fn4469(m)
	a = m.M
	if aG != 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aH != 1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+32))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 9223372036854775807
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = Fn4454(m, aJ, 16959614, c+16)
	a = m.M
	u = aI
d:
	m.G0 = c + 64
	if u == 0 {
		k = aD
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[127]))
	aU = Fn5057(m, aT, -1, 0)
	a = m.M
	aV = 0
	Y = *(*int32)(unsafe.Add(a, _consts[128]))
	if Y == aV {
		goto r
	}
	v = Y
s:
	by = *(*int64)(unsafe.Add(a, uint32(v+8)))
	if by == aB {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if Z != 0 {
		v = Z
		goto s
	}
r:
	aW = 0
	G = *(*int32)(unsafe.Add(a, _consts[127]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aX = base.B2i32(w == 1)
	if w == 1 {
		goto u
	}
	aa = w
v:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aa)
	if w == 1 {
		goto w
	}
	Fn5083(m, G)
	a = m.M
w:
	e = aS
	i = -14
	j = 0
a:
	bn = Fn5977(m, i, l0, aB)
	a = m.M
	if bn != 0 {
		k = 0
		goto b
	}
	if e != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = 19619644
	av = 16873797
	R = 0
	bo = m.G0
	f = bo - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = av
	D = Fn5126(m, av, R)
	a = m.M
	if D < R {
		E = R
		goto e
	}
	if D != 0 {
		goto y
	}
	E = 19619644
e:
	m.G0 = f + 16
	k = E
b:
	m.G0 = b + 48
	return k
n:
	t = X
	goto o
p:
	aN = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[9]))
	aR = Fn4454(m, aQ, 16831319, c)
	a = m.M
	u = aP
	goto d
z:
	*(*int64)(unsafe.Add(a, uint32(b+40))) = T
	u = 1
	goto d
i:
	u = 0
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	aM = Fn4454(m, aL, 16959330, c+48)
	a = m.M
	goto i
q:
	if -1 < T {
		goto z
	}
	goto j
t:
	d = *(*int32)(unsafe.Add(a, uint32(v+20)))
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY + x
	aZ = 0
	H = *(*int32)(unsafe.Add(a, _consts[127]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	a0 = base.B2i32(y == x)
	if y == x {
		goto A
	}
	ab = y
B:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ab)
	if y == x {
		goto C
	}
	Fn5083(m, H)
	a = m.M
C:
	ac = d + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a2 = Fn5057(m, a1, -1, 0)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if a3 != 0 {
		goto D
	}
	I = 0
	L = -14
	h = I
	n = I
	N = I
k:
	O = *(*int32)(unsafe.Add(a, uint32(ac)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	a9 = base.B2i32(z == 1)
	if z == 1 {
		goto E
	}
	ah = z
F:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ah)
	if z == 1 {
		goto G
	}
	Fn5083(m, O)
	a = m.M
G:
	ba = 0
	r = *(*int32)(unsafe.Add(a, _consts[127]))
	if r == ba {
		goto H
	}
	bb = Fn5057(m, r, -1, 0)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + -1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bd = base.B2i32(A == 1)
	if A == 1 {
		goto I
	}
	ai = A
J:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ai)
	if A == 1 {
		goto l
	}
	Fn5083(m, r)
	a = m.M
l:
	aj = 0
	if N == aj {
		e = aj
		i = L
		j = h
		goto a
	}
	ak = 0
	if n != 0 {
		goto K
	}
	e = 0
	i = ak
	j = h
	goto a
u:
	aa = aW
	goto v
A:
	ab = aZ
	goto B
D:
	l = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if l == 0 {
		J = 0
		L = -21
		h = J
		n = J
		N = J
		goto k
	}
	ad = l + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = a4
	ae = d + 24
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if a5 != l {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
L:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = K
	af = l + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = K
	ag = d + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a7 + -1
	a8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Fn2578(m, l)
	a = m.M
	L = K
	h = a8
	n = a6
	N = 1
	goto k
E:
	ah = 0
	goto F
H:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = be + -1
	goto l
I:
	ai = 0
	goto J
K:
	s = Fn4393(m, n)
	a = m.M
	if s != 0 {
		goto M
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	al = bg + 88
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bf
	bi = Fn4383(m, n, 1)
	a = m.M
	if -1 < bi {
		goto c
	}
	am = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	an = bj + 88
	B = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am
	if B == am {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		goto c
	}
	Fn2323(m, B)
	a = m.M
c:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = bl + 88
	C = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bh
	if C == bk {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = as
	if as != 0 {
		goto f
	}
	Fn2323(m, C)
	a = m.M
f:
	e = 0
	i = -1
	j = h
	goto a
M:
	bm = Fn4383(m, n, 1)
	a = m.M
	if !(bm <= -1) {
		e = s
		i = ak
		j = h
		goto a
	}
	P = 0
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if !(at <= 1073741823) {
		e = P
		i = -1
		j = h
		goto a
	}
	Q = -1
	au = at + Q
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		e = P
		i = Q
		j = h
		goto a
	}
	Fn2323(m, s)
	a = m.M
	e = P
	i = Q
	j = h
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	aw = 16963338
	ax = 16
	ay = b + ax
	S = 0
	bs = m.G0
	g = bs - ax
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	F = Fn5126(m, aw, S)
	a = m.M
	if F < S {
		o = S
		goto g
	}
	if F != 0 {
		goto N
	}
	o = 19619644
g:
	m.G0 = g + 16
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		k = o
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		k = o
		goto b
	}
	Fn2323(m, e)
	a = m.M
	k = o
	goto b
y:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bp
	if D == 1 {
		bq = Fn5127(m, f+8, f+4)
		a = m.M
		E = bq
		goto e
	}
	br = Fn5128(m, f+8, f+4, 0, D)
	a = m.M
	E = br
	goto e
N:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bt
	if F == 1 {
		bu = Fn5127(m, g+8, g+4)
		a = m.M
		o = bu
		goto g
	}
	bv = Fn5128(m, g+8, g+4, 0, F)
	a = m.M
	o = bv
	goto g
}
func Fn6238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a5, e, L, a6, a7, h, a8, i, a9, ba, N, O, c, j, bb, bc int32
	var P, Q, b, R, S, bd, be, bf, bg, T, bh, bi, U, V, k, u int32
	var bj, W, X, Y, Z, aa, E, ab, ac, ad, ae, bk, af, bl, bm, ag int32
	var ah, l, v, bn, ai, aj, ak, al, am, F, an, ao, ap, aq, bo, bp int32
	var bq, br, p, ar, bs, as, at, au, bt, av, bu, bv, bw, bx, by, d int32
	var bz, aw, ax, bA, ay, az, aA, aB, aC, g, aD, bB, bC, aE, aF, n int32
	var w, bD, aG, aH, aI, aJ, aK, G, aL, aM, aN, aO, bE, bF, bG, o int32
	var aP, aQ, aR, aS, aT, bH, q, r, aU, aV, aW, aX, aY, aZ, f int32
	var bI, H, bJ, x, a0, y, t, bK, I, bL, z, a1, A, s, a2, B int64
	var bM, J, bN, C, a3, D, K, a4 int64
	_, _ = by, bG
	a5 = m.G0
	e = a5 - 16
	m.G0 = e
	if l2 == 2 {
		goto n
	}
	L = 2
	a6 = Fn4626(m, 16938487, l2, L, L)
	a = m.M
	if a6 != 0 {
		goto n
	}
	f = 0
a:
	m.G0 = e + 16
	return f
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn509(m, a8)
	a = m.M
	if i != 0 {
		goto F
	}
	c = 0
o:
	if c == 0 {
		f = h
		goto a
	}
	j = Fn509(m, a7)
	a = m.M
	if j != 0 {
		goto G
	}
	b = 0
p:
	if b != 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = h
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		f = h
		goto a
	}
	Fn2323(m, c)
	a = m.M
	f = h
	goto a
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a9 == 19610276 {
		c = i
		goto o
	}
	ba = Fn1783(m, i)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto q
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto q
	}
	Fn2323(m, i)
	a = m.M
q:
	c = ba
	goto o
H:
	bd = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bd&3 != 2 {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, be, 16846359)
	a = m.M
	o = b
b:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto r
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto r
	}
	Fn2323(m, c)
	a = m.M
r:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		f = h
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS == 0 {
		aY = h
		aZ = o
		goto s
	}
	f = h
	goto a
G:
	bb = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bb == 19610276 {
		b = j
		goto p
	}
	bc = Fn1783(m, j)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto t
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto t
	}
	Fn2323(m, j)
	a = m.M
t:
	b = bc
	goto p
s:
	Fn2323(m, aZ)
	a = m.M
	f = aY
	goto a
c:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto u
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto u
	}
	Fn2323(m, c)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		f = q
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		f = q
		goto a
	}
	aY = q
	aZ = r
	goto s
v:
	bH = Fn6240(m, c, a4, 1)
	a = m.M
	q = bH
	r = aT
	goto c
I:
	bf = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bf&3 == 2 {
		bg = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, bg, 16846392)
		a = m.M
		o = b
		goto b
	}
	T = e + 12
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	if c != 0 {
		goto J
	}
	Fn4503(m, 16937622, 1748)
	a = m.M
	t = -1
w:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bk != 0 {
		goto K
	}
	af = e + 12
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	if b != 0 {
		goto L
	}
	Fn4503(m, 16937622, 1748)
	a = m.M
	s = -1
x:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bo != 0 {
		goto M
	}
	if s <= t {
		goto N
	}
M:
	bp = Fn1784(m, 0)
	a = m.M
	q = bp
	r = b
	goto c
J:
	bh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+84)))
	U = bi & 16777216
	if U != 0 {
		k = c
		goto y
	}
	V = Fn509(m, c)
	a = m.M
	if V != 0 {
		k = V
		goto y
	}
	t = -1
	goto w
y:
	u = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if 15 < uint32(u) {
		goto O
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	y = base.I64_extend_i32_s(bj * (1 - u&3))
e:
	if U != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto f
	}
	Fn2323(m, k)
	a = m.M
f:
	t = y
	goto w
O:
	W = 3
	X = int32(uint32(u) >> (uint(W) % 32))
	Y = u & W
	Z = 1 - Y
	aa = X<<2 + k
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(aa+8))))
	E = aa + 4
	ab = X + -1
	H = bI
P:
	if 17179869184 <= uint64(H) {
		goto g
	}
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	x = H<<30 + bJ
	ac = ab + -1
	if 0 < ac {
		E = E + -4
		ab = ac
		H = x
		goto P
	}
	if x < 0 {
		goto Q
	}
	y = x * base.I64_extend_i32_s(Z)
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(T))) = Z
	y = -1
	goto e
Q:
	if uint32(Y) < 2 {
		goto g
	}
	a0 = int64(-9223372036854775807 - 1)
	if x == a0 {
		y = a0
		goto e
	}
	goto g
K:
	br = m.G0
	p = br - 16
	m.G0 = p
	ar = Fn540(m, c, b, 4)
	a = m.M
	if ar != 19620436 {
		d = ar
		goto R
	}
	bs = 0
	as = *(*int32)(unsafe.Add(a, _consts[129]))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, _consts[129])) = at
	if at != 0 {
		goto z
	}
	Fn2323(m, 19620436)
	a = m.M
z:
	au = 4
	bt = *(*int32)(unsafe.Add(a, uint32(b+au)))
	av = 12
	bu = *(*int32)(unsafe.Add(a, uint32(bt+av)))
	bv = *(*int32)(unsafe.Add(a, uint32(c+au)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+av)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 17003085
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = bu
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	by = Fn4454(m, bx, 17025835, p)
	a = m.M
	d = bs
R:
	m.G0 = p + 16
	if d == 0 {
		o = b
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bz&3 != 2 {
		goto S
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto A
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto A
	}
	Fn2323(m, d)
	a = m.M
A:
	bA = Fn1784(m, 0)
	a = m.M
	q = bA
	r = b
	goto c
L:
	bl = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+84)))
	ag = bm & 16777216
	if ag != 0 {
		l = b
		goto B
	}
	ah = Fn509(m, b)
	a = m.M
	if ah != 0 {
		l = ah
		goto B
	}
	s = -1
	goto x
B:
	v = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if 15 < uint32(v) {
		goto T
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+12)))
	A = base.I64_extend_i32_s(bn * (1 - v&3))
h:
	if ag != 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto i
	}
	Fn2323(m, l)
	a = m.M
i:
	s = A
	goto x
T:
	ai = 3
	aj = int32(uint32(v) >> (uint(ai) % 32))
	ak = v & ai
	al = 1 - ak
	am = aj<<2 + l
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(am+8))))
	F = am + 4
	an = aj + -1
	I = bK
U:
	if 17179869184 <= uint64(I) {
		goto j
	}
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	z = I<<30 + bL
	ao = an + -1
	if 0 < ao {
		F = F + -4
		an = ao
		I = z
		goto U
	}
	if z < 0 {
		goto V
	}
	A = z * base.I64_extend_i32_s(al)
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(af))) = al
	A = -1
	goto h
V:
	if uint32(ak) < 2 {
		goto j
	}
	a1 = int64(-9223372036854775807 - 1)
	if z == a1 {
		A = a1
		goto h
	}
	goto j
N:
	a2 = t - s
	if s < a2 {
		goto W
	}
	B = a2
X:
	if B < 2 {
		aT = b
		a4 = B
		goto v
	}
	bq = Fn6239(m, t, B, 1)
	a = m.M
	q = bq
	r = b
	goto c
W:
	B = s
	goto X
S:
	ay = Fn2344(m, d, b, 0)
	a = m.M
	if ay < 1 {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az <= 1073741823 {
		goto Z
	}
	g = d
k:
	aD = e + 12
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	if g != 0 {
		goto aa
	}
	Fn4503(m, 16937622, 1748)
	a = m.M
	K = -1
C:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bE == 0 {
		aT = g
		a4 = K
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 9223372036854775807
	bF = *(*int32)(unsafe.Add(a, _consts[10]))
	bG = Fn4454(m, bF, 16922087, e)
	a = m.M
	o = g
	goto b
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto D
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto D
	}
	Fn2323(m, d)
	a = m.M
D:
	if ay < 0 {
		o = b
		goto b
	}
	g = b
	goto k
Z:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	if aA != 0 {
		g = d
		goto k
	}
	Fn2323(m, b)
	a = m.M
	g = d
	goto k
aa:
	bB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+84)))
	aE = bC & 16777216
	if aE != 0 {
		n = g
		goto E
	}
	aF = Fn509(m, g)
	a = m.M
	if aF != 0 {
		n = aF
		goto E
	}
	K = -1
	goto C
E:
	w = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if 15 < uint32(w) {
		goto ab
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n+12)))
	D = base.I64_extend_i32_s(bD * (1 - w&3))
l:
	if aE != 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto m
	}
	Fn2323(m, n)
	a = m.M
m:
	K = D
	goto C
ab:
	aG = 3
	aH = int32(uint32(w) >> (uint(aG) % 32))
	aI = w & aG
	aJ = 1 - aI
	aK = aH<<2 + n
	bM = int64(*(*uint32)(unsafe.Add(a, uint32(aK+8))))
	G = aK + 4
	aL = aH + -1
	J = bM
ac:
	if 17179869184 <= uint64(J) {
		goto d
	}
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	C = J<<30 + bN
	aM = aL + -1
	if 0 < aM {
		G = G + -4
		aL = aM
		J = C
		goto ac
	}
	if C < 0 {
		goto ad
	}
	D = C * base.I64_extend_i32_s(aJ)
	goto l
d:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aJ
	D = -1
	goto l
ad:
	if uint32(aI) < 2 {
		goto d
	}
	a3 = int64(-9223372036854775807 - 1)
	if C == a3 {
		D = a3
		goto l
	}
	goto d
	goto d
}
func Fn6257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, e, au, H, l, I, n, av, J, K, L, u, N, v, O, P int32
	var Q, w, x, y, R, aw, z, j, S, T, U, f, ax, V, d, ay int32
	var o, az, c, W, X, Y, Z, A, b, B, aA, p, q, aB, aC, aa int32
	var aD, ab, aE, ac, aF, aG, i, C, ad, ae, D, aH, af, ag, aI, E int32
	var r, ah, aJ, s, aK, ai, aL, F, aM, aj, G, ak, al, am, aN, t int32
	var an, ao, aO, ap, aq, ar, as, g int32
	var h, k int64
	_, _, _ = ax, ay, aG
	at = m.G0
	e = at - 48
	m.G0 = e
	if l3 != 0 {
		goto m
	}
	H = 0
n:
	if l3 != 0 {
		goto g
	}
	if l1 == 0 {
		goto g
	}
	if uint32(l2+-1) < 2 {
		n = l1
		goto o
	}
g:
	l = 0
	I = Fn4625(m, l1, l2, l, l3, 19862296, 1, 2, l, l, e+16)
	a = m.M
	if I == l {
		g = l
		goto a
	}
	n = I
o:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	J = 1
	K = H + l2
	L = K + -1
	if L != 0 {
		goto p
	}
	x = 19619644
	y = J
h:
	z = x
	j = 19619644
	S = y
q:
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = Fn2579(m, 16)
	a = m.M
	if f != 0 {
		goto r
	}
	ax = Fn4493(m)
	a = m.M
	b = 0
b:
	if b == 0 {
		g = T
		goto a
	}
	B = 5
	if z == 19619644 {
		i = B
		goto d
	}
	aA = m.G0
	p = aA - 16
	m.G0 = p
	q = Fn1789(m, z, p+12)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aB == 0 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, aC, 16876685)
	a = m.M
s:
	m.G0 = p + 16
	if -1 < q {
		goto t
	}
	if q != -1 {
		i = B
		goto d
	}
	aa = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(aD+88)))
	if ab == aa {
		ac = aa
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aE
u:
	if ac != 0 {
		goto c
	}
	i = B
d:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b+48))) = base.B2i32(i != C)
	*(*int32)(unsafe.Add(a, uint32(b+44))) = i
	*(*int32)(unsafe.Add(a, uint32(b+72))) = base.B2i32(S != C) & base.B2i32(uint32(i) < 3)
	if j == 19619644 {
		D = C
		goto i
	}
	ad = 0
	if j == ad {
		D = ad
		goto i
	}
	if uint32(i) < 5 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
w:
	D = j
i:
	*(*int32)(unsafe.Add(a, uint32(b+84))) = D
	aH = Fn6255(m, U, b, av)
	a = m.M
	if aH < 0 {
		goto c
	}
	af = b + 32
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ag
	aI = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if aI == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if E == -1 {
		goto j
	}
	r = ag + E
	ah = r + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(b+36)))
	s = aJ - E + -9
	if uint32(s) < 4 {
		goto x
	}
	aK = 149
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(r+21))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+17))) = s
y:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = -1
j:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	F = e + 44
	aM = *(*int32)(unsafe.Add(a, uint32(b+36)))
	aj = Fn816(m, F, aM)
	a = m.M
	if -1 < aj {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	if al != 0 {
		goto e
	}
	Fn2323(m, G)
	a = m.M
e:
	am = 0
	aN = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aj < am {
		goto z
	}
	t = aN
A:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		g = t
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao == 0 {
		as = t
		goto k
	}
	g = t
a:
	m.G0 = e + 48
	return g
m:
	au = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	H = au
	goto n
l:
	aw = *(*int32)(unsafe.Add(a, uint32(n+12)))
	z = v
	j = aw
	S = R
	goto q
p:
	u = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if u != 0 {
		goto B
	}
	v = 19619644
	O = L
C:
	P = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if P != 0 {
		goto D
	}
	R = 1
	goto l
B:
	N = K + -2
	if N == 0 {
		x = u
		y = J
		goto h
	}
	v = u
	O = N
	goto C
D:
	Q = 0
	w = Fn2345(m, P)
	a = m.M
	if w < Q {
		g = Q
		goto a
	}
	if O != 1 {
		R = w
		goto l
	}
	x = v
	y = w
	goto h
r:
	*(*int64)(unsafe.Add(a, uint32(f))) = 7
	V = 8
	*(*int32)(unsafe.Add(a, uint32(f+V))) = V
	d = Fn2579(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = d
	if d == 0 {
		Fn2582(m, f)
		a = m.M
		ay = Fn4493(m)
		a = m.M
		b = 0
		goto b
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	o = Fn770(m, 0, 4096)
	a = m.M
	if o == 0 {
		Fn2582(m, f)
		a = m.M
		b = 0
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(U+56)))
	c = Fn4588(m, az)
	a = m.M
	if c != 0 {
		goto E
	}
	Fn2582(m, f)
	a = m.M
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		A = W
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		A = W
		goto f
	}
	Fn2323(m, o)
	a = m.M
	b = 0
	goto b
f:
	b = A
	goto b
E:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c+12))) = k
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	*(*int64)(unsafe.Add(a, uint32(c+20))) = k
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = Z
	*(*int64)(unsafe.Add(a, uint32(c+60))) = k
	*(*int64)(unsafe.Add(a, uint32(c+52))) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(c+44))) = k
	*(*int64)(unsafe.Add(a, uint32(c+36))) = 17592186044416
	*(*int32)(unsafe.Add(a, uint32(c+32))) = o
	*(*int64)(unsafe.Add(a, uint32(c+68))) = k
	*(*int64)(unsafe.Add(a, uint32(c+76))) = k
	*(*int32)(unsafe.Add(a, uint32(c+84))) = Z
	Fn4583(m, c)
	a = m.M
	A = c
	goto f
k:
	Fn2323(m, b)
	a = m.M
	g = as
	goto a
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ap {
		g = T
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = 0
	if aq != 0 {
		g = ar
		goto a
	}
	as = ar
	goto k
t:
	if uint32(q) < 6 {
		i = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	aG = Fn4454(m, aF, 16935388, e)
	a = m.M
	goto c
v:
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aO, 16981462)
	a = m.M
	goto c
x:
	if s == 0 {
		goto F
	}
	base.MemoryCopy(m, ah, r+25, s)
F:
	ai = b + 36
	aL = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aL + -9
	goto y
z:
	t = am
	goto A
}
func Fn6258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, j, bn, ag, bo, D, u, R, o, v, E, S, ah, ai, aj, ak int32
	var T, al, F, U, w, bp, bq, br, k, bs, bt, bu, am, bv, d, bw int32
	var G, bx, H, by, an, I, bz, V, p, ao, ap, aq, ar, W, as, at int32
	var au, X, av, aw, bA, x, ax, bB, bC, ay, Y, az, y, bD, bE, bF int32
	var l, bG, bH, bI, aA, bJ, e, bK, J, bL, K, bM, aB, L, bN, Z int32
	var q, aC, aD, aE, aF, aa, aG, aH, aI, ab, aJ, aK, bO, z, aL, bP int32
	var bQ, aM, bR, h, r, s, i, t, A, bS, aN, aO, bT, g, aP, aQ int32
	var aR, aS, aT, aU, B, bU, c, aV, aW, aX, ac, b, aY, ad, bV, bW int32
	var aZ, bX, a0, bY, bZ, b0, b1, a1, N, a2, a3, a4, O, a5, a6, a7 int32
	var P, a8, a9, ba, Q, bb, ae, bc, C, bd, b2, be, b3, b4, b5, bf int32
	var b6, af, bg, bh, bi, bj, bk, bl, f int32
	var n int64
	_, _, _, _ = bv, bJ, bS, b5
	bm = m.G0
	j = bm - 48
	m.G0 = j
	if l3 == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	D = bn + l2
n:
	u = 0
	R = 1
	o = Fn4625(m, l1, l2, u, l3, 19862384, R, R, u, u, j+16)
	a = m.M
	if o == u {
		f = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	E = 0
	S = 16795051
	ah = 16967237
	ai = D + -1
	if ai == E {
		h = v
		r = ah
		s = R
		i = E
		t = S
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aj != 0 {
		goto t
	}
	F = 1
	U = ai
u:
	w = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if w != 0 {
		goto v
	}
	Y = 16967237
	az = U
w:
	y = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if y != 0 {
		goto x
	}
	aM = 16795051
y:
	bR = *(*int32)(unsafe.Add(a, uint32(o+16)))
	h = v
	r = Y
	s = F
	i = bR
	t = aM
b:
	A = Fn2579(m, 128)
	a = m.M
	if A != 0 {
		goto z
	}
	bS = Fn4493(m)
	a = m.M
	b = 0
i:
	if b != 0 {
		goto A
	}
	f = 0
a:
	m.G0 = j + 48
	return f
s:
	if l1 == 0 {
		D = l2
		goto n
	}
	ag = 1
	if l2 != ag {
		D = l2
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = bo
	r = 16967237
	s = ag
	i = 0
	t = 16795051
	goto b
t:
	ak = 0
	T = Fn2345(m, aj)
	a = m.M
	if T < ak {
		f = ak
		goto a
	}
	al = D + -2
	if al != 0 {
		F = T
		U = al
		goto u
	}
	h = v
	r = ah
	s = T
	i = 0
	t = S
	goto b
v:
	bp = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp+87))))
	if bq&16 != 0 {
		goto B
	}
	br = m.G0
	k = br - 16
	m.G0 = k
	bs = *(*int32)(unsafe.Add(a, _consts[9]))
	if w != 19619644 {
		goto C
	}
	am = 16896318
D:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 17028085
	*(*int32)(unsafe.Add(a, uint32(k))) = 16931727
	bv = Fn4454(m, bs, 16823403, k)
	a = m.M
	m.G0 = k + 16
	f = 0
	goto a
B:
	d = Fn3380(m, w, j+12)
	a = m.M
	if d == 0 {
		goto E
	}
	if d&3 == 0 {
		p = d
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bw != 0 {
		goto F
	}
	ax = d - d
G:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ax == bB {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bC, 16842662)
	a = m.M
E:
	f = 0
	goto a
C:
	bt = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+12)))
	am = bu
	goto D
H:
	ay = U + -1
	if ay == 0 {
		h = v
		r = d
		s = F
		i = E
		t = S
		goto b
	}
	Y = d
	az = ay
	goto w
d:
	ax = x - d
	goto G
c:
	ao = p + -5
	ap = p + -4
I:
	aq = 4
	ar = ao + aq
	W = ap + aq
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	at = -2139062144
	if (16843008-as|as)&at == at {
		ao = ar
		ap = W
		goto I
	}
	au = ar
	X = W
J:
	av = 1
	aw = au + av
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bA != 0 {
		au = aw
		X = X + av
		goto J
	}
	x = aw
	goto d
F:
	G = d + 1
	if G&3 == 0 {
		p = G
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bx == 0 {
		x = G
		goto d
	}
	H = d + 2
	if H&3 == 0 {
		p = H
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if by == 0 {
		x = H
		goto d
	}
	an = 3
	I = d + an
	if I&an == 0 {
		p = I
		goto c
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bz == 0 {
		x = I
		goto d
	}
	V = d + 4
	if V&3 != 0 {
		x = V
		goto d
	}
	p = V
	goto c
x:
	bD = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD+87))))
	if bE&16 != 0 {
		goto K
	}
	bF = m.G0
	l = bF - 16
	m.G0 = l
	bG = *(*int32)(unsafe.Add(a, _consts[9]))
	if y != 19619644 {
		goto L
	}
	aA = 16896318
M:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 17022718
	*(*int32)(unsafe.Add(a, uint32(l))) = 16931727
	bJ = Fn4454(m, bG, 16823403, l)
	a = m.M
	m.G0 = l + 16
	f = 0
	goto a
K:
	e = Fn3380(m, y, j+12)
	a = m.M
	if e == 0 {
		goto N
	}
	if e&3 == 0 {
		q = e
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bK != 0 {
		goto O
	}
	aL = e - e
P:
	bP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aL == bP {
		goto Q
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bQ, 16842662)
	a = m.M
N:
	f = 0
	goto a
L:
	bH = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	aA = bI
	goto M
Q:
	if az == 1 {
		h = v
		r = Y
		s = F
		i = E
		t = e
		goto b
	}
	aM = e
	goto y
f:
	aL = z - e
	goto P
e:
	aC = q + -5
	aD = q + -4
R:
	aE = 4
	aF = aC + aE
	aa = aD + aE
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	aH = -2139062144
	if (16843008-aG|aG)&aH == aH {
		aC = aF
		aD = aa
		goto R
	}
	aI = aF
	ab = aa
S:
	aJ = 1
	aK = aI + aJ
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bO != 0 {
		aI = aK
		ab = ab + aJ
		goto S
	}
	z = aK
	goto f
O:
	J = e + 1
	if J&3 == 0 {
		q = J
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bL == 0 {
		z = J
		goto f
	}
	K = e + 2
	if K&3 == 0 {
		q = K
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bM == 0 {
		z = K
		goto f
	}
	aB = 3
	L = e + aB
	if L&aB == 0 {
		q = L
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bN == 0 {
		z = L
		goto f
	}
	Z = e + 4
	if Z&3 != 0 {
		z = Z
		goto f
	}
	q = Z
	goto e
A:
	aY = 0
	ad = b + 120
	bV = Fn2340(m, h, 19718636, ad)
	a = m.M
	if bV < aY {
		goto g
	}
	bW = Fn2340(m, h, 19719636, b+112)
	a = m.M
	if bW < 0 {
		goto g
	}
	aZ = b + 108
	bX = Fn2340(m, h, 19719520, aZ)
	a = m.M
	if bX < 0 {
		goto g
	}
	a0 = b + 116
	bY = Fn2340(m, h, 19719700, a0)
	a = m.M
	if bY < 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if bZ == 0 {
		goto T
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if b0 != 0 {
		C = 0
		goto h
	}
T:
	b1 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, b1, 16817494)
	a = m.M
g:
	a1 = b + 108
	N = *(*int32)(unsafe.Add(a, uint32(a1)))
	if N == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a3
	if a3 != 0 {
		goto j
	}
	Fn2323(m, N)
	a = m.M
j:
	a4 = b + 112
	O = *(*int32)(unsafe.Add(a, uint32(a4)))
	if O == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a6
	if a6 != 0 {
		goto k
	}
	Fn2323(m, O)
	a = m.M
k:
	a7 = b + 116
	P = *(*int32)(unsafe.Add(a, uint32(a7)))
	if P == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a9
	if a9 != 0 {
		goto l
	}
	Fn2323(m, P)
	a = m.M
l:
	ba = -1
	Q = *(*int32)(unsafe.Add(a, uint32(ad)))
	if Q == 0 {
		C = ba
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bb {
		C = ba
		goto h
	}
	ae = -1
	bc = bb + ae
	*(*int32)(unsafe.Add(a, uint32(Q))) = bc
	if bc != 0 {
		C = ae
		goto h
	}
	Fn2323(m, Q)
	a = m.M
	C = ae
h:
	if C < 0 {
		goto o
	}
	bd = b + 128
	b2 = Fn2585(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd))) = b2
	be = Fn2585(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+132))) = be
	b3 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if b3 == 0 {
		goto U
	}
	if be != 0 {
		goto V
	}
U:
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = Fn1228(m, b4)
	a = m.M
o:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bi {
		f = aY
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = 0
	if bj != 0 {
		f = bk
		goto a
	}
	bl = bk
W:
	Fn2323(m, b)
	a = m.M
	f = bl
	goto a
z:
	aN = 0
	base.MemoryFill(m, A, aN, int32(128))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bT = *(*int32)(unsafe.Add(a, uint32(aO+64)))
	g = Fn4588(m, bT)
	a = m.M
	if g == aN {
		goto p
	}
	aP = 8
	*(*int32)(unsafe.Add(a, uint32(g+24))) = aP
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(g+aP))) = aQ
	aR = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aR
	if aR == aQ {
		goto X
	}
	Fn4583(m, g)
	a = m.M
	B = g
Y:
	bU = *(*int32)(unsafe.Add(a, uint32(aO+60)))
	c = Fn4588(m, bU)
	a = m.M
	if c != 0 {
		goto Z
	}
	Fn2582(m, A)
	a = m.M
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		ac = aV
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		ac = aV
		goto m
	}
	Fn2323(m, B)
	a = m.M
	b = 0
	goto i
p:
	Fn2582(m, A)
	a = m.M
	b = 0
	goto i
X:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto q
	}
	Fn2323(m, g)
	a = m.M
q:
	aU = Fn4493(m)
	a = m.M
	if aU != 0 {
		B = aU
		goto Y
	}
	goto p
m:
	b = ac
	goto i
Z:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 32
	*(*int32)(unsafe.Add(a, uint32(c+12))) = A
	*(*int32)(unsafe.Add(a, uint32(c+8))) = B
	base.MemoryFill(m, c+20, int32(0), int32(80))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c+104))) = n
	*(*int32)(unsafe.Add(a, uint32(c+100))) = -1
	*(*int64)(unsafe.Add(a, uint32(c+112))) = n
	*(*int64)(unsafe.Add(a, uint32(c+120))) = n
	*(*int64)(unsafe.Add(a, uint32(c+128))) = n
	*(*int64)(unsafe.Add(a, uint32(c+136))) = n
	*(*int64)(unsafe.Add(a, uint32(c+144))) = n
	*(*int64)(unsafe.Add(a, uint32(c+152))) = n
	Fn4583(m, c)
	a = m.M
	ac = c
	goto m
V:
	if i == 0 {
		goto aa
	}
	if i != 19619644 {
		goto ab
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+124))) = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b+152))) = s
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	af = Fn6261(m, b6, b)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bg {
		f = af
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	if bh != 0 {
		f = af
		goto a
	}
	bl = af
	goto W
ab:
	bf = Fn591(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+124))) = bf
	if bf == 0 {
		goto o
	}
	goto r
	goto r
}
func Fn6343(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, s, t, u, d, v, w, x, e, y, z, A, f, B, C int32
	var D, g, E, F, G, h, H, I, J, i, K, L, N, j, O, P int32
	var n, ad, Q, k, R, S, T, o, U, p, V, q, l, W, X, Y int32
	var Z, ae, b, aa, af, ab, ag, ac, ah int32
	r = l0 + 116
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = t
			if t != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	u = l0 + 112
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = w
			if w != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	x = l0 + 108
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = z
			if z != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	A = l0 + 120
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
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
	D = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = F
			if F != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	G = l0 + 28
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = I
			if I != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	J = l0 + 32
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = L
			if L != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	N = l0 + 124
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(N))) = 0
		O = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < O {
		} else {
			P = O + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = P
			if P != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	n = l0 + 36
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if ad == 0 {
	} else {
		Fn519(m, n)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
	}
	Q = l0 + 24
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Q))) = 0
		R = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = S
			if S != 0 {
			} else {
				Fn2323(m, k)
				a = m.M
			}
		}
	}
	T = l0 + 12
	o = *(*int32)(unsafe.Add(a, uint32(T)))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if o == U {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		if p+-1 < 0 {
		} else {
			V = p
			q = p<<2 + o + -4
			for {
				l = *(*int32)(unsafe.Add(a, uint32(q)))
				if l == 0 {
				} else {
					W = *(*int32)(unsafe.Add(a, uint32(l)))
					if 1073741823 < W {
					} else {
						X = W + -1
						*(*int32)(unsafe.Add(a, uint32(l))) = X
						if X != 0 {
						} else {
							Fn2323(m, l)
							a = m.M
						}
					}
				}
				Y = V + -1
				if 0 < Y {
					V = Y
					q = q + -4
					continue
				}
				break
				break
			}
		}
		Fn2582(m, o)
		a = m.M
	}
	Z = l0 + 136
	ae = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn2582(m, ae)
	a = m.M
	b = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = b
	aa = l0 + 84
	af = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn2582(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa))) = b
	ab = l0 + 128
	ag = *(*int32)(unsafe.Add(a, uint32(ab)))
	Fn2582(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab))) = b
	ac = l0 + 132
	ah = *(*int32)(unsafe.Add(a, uint32(ac)))
	Fn2582(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac))) = b
	return b
}
func Fn6610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, U, bj, V, j, ak, al, v, am, W, bk, an, bl, ao, bm, ap int32
	var aq, X, bn, ar, bo, as, bp, at, au, bq, w, Y, br, bs, x, bt int32
	var av, k, aw, g, bu, bv, ax, ay, c, bw, Z, bx, az, aA, by, y int32
	var bz, bA, bB, aB, aC, bC, aD, aE, aF, bD, aG, aH, aI, bE, aJ, bF int32
	var aK, aa, bG, bH, aL, bI, aM, bJ, aN, bK, aO, z, aP, aQ, bL, A int32
	var ab, bM, bN, B, bO, aR, l, aS, bP, C, ac, bQ, bR, D, bS, aT int32
	var n, aU, bT, E, ad, bU, bV, F, bW, aV, o, aW, bX, G, ae, bY int32
	var bZ, H, b0, aX, p, aY, b1, I, af, b2, b3, J, b4, aZ, q, a0 int32
	var b5, K, ag, b6, b7, L, b8, a1, r, a2, b9, N, ah, ca, cb, O int32
	var cc, a3, s, a4, cd, P, ai, ce, cf, Q, cg, a5, t, a6, b int32
	var ch, a7, e, ci, a8, d, a9, ba, R float64
	var u, aj, bb, bc, bd, cj, be, f, bf, bg, h, S, bh, T, i int64
	bi = m.G0
	U = bi - 16
	m.G0 = U
	if l3 == 0 {
		goto v
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	V = bj + l2
f:
	j = 0
	ak = 2
	al = Fn4625(m, l1, l2, j, l3, 19868672, ak, ak, j, j, U+4)
	a = m.M
	if al == j {
		b = j
		goto a
	}
	v = al
	am = V
w:
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	bk = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if bk != 19603868 {
		goto x
	}
	ch = *(*float64)(unsafe.Add(a, uint32(W+8)))
	e = ch
g:
	aq = 4
	X = *(*int32)(unsafe.Add(a, uint32(v+aq)))
	bn = *(*int32)(unsafe.Add(a, uint32(X+aq)))
	if bn != 19603868 {
		goto y
	}
	ci = *(*float64)(unsafe.Add(a, uint32(X+8)))
	d = ci
h:
	if am == 2 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if au != 19619644 {
		goto A
	}
z:
	if base.F64_eq(e, e)&base.F64_eq(d, d) != 0 {
		goto B
	}
	R = base.F64_add(e, d)
d:
	bq = 0
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[130])))
	if Y == bq {
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[130]))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[131]))) = bs + -1
	k = Y
i:
	Fn2386(m, k)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(k+8))) = R
	aw = k
D:
	b = aw
a:
	m.G0 = U + 16
	return b
v:
	if l1 == 0 {
		V = l2
		goto f
	}
	if l2 != 2 {
		V = l2
		goto f
	}
	v = l1
	am = 2
	goto w
x:
	a7 = Fn1450(m, W)
	a = m.M
	if base.F64_ne(a7, float64(-1)) != 0 {
		e = a7
		goto g
	}
	an = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(bl+88)))
	if ao == an {
		ap = an
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = bm
E:
	if ap == 0 {
		e = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	a8 = Fn1450(m, X)
	a = m.M
	if base.F64_ne(a8, float64(-1)) != 0 {
		d = a8
		goto h
	}
	ar = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bo+88)))
	if as == ar {
		at = ar
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bp
F:
	if at == 0 {
		d = float64(-1)
		goto h
	}
	b = 0
	goto a
A:
	g = Fn509(m, au)
	a = m.M
	if g != 0 {
		goto G
	}
	c = 0
j:
	if c != 0 {
		goto H
	}
	b = 0
	goto a
B:
	u = base.I64_reinterpret_f64(e)
	aj = base.I64_reinterpret_f64(d)
	if u == aj {
		ba = d
		goto k
	}
	bb = 9223372036854775807
	bc = aj & bb
	bd = u & bb
	if bd != 0 {
		goto I
	}
	if bc == 0 {
		goto J
	}
	a9 = base.F64_copysign(float64(5e-324), d)
K:
	R = a9
	goto d
k:
	R = ba
	goto d
I:
	if uint64(bc) < uint64(bd) {
		goto L
	}
	if -1 < aj^u {
		goto M
	}
L:
	R = base.F64_reinterpret_i64(u + -1)
	goto d
J:
	a9 = d
	goto K
M:
	ba = base.F64_reinterpret_i64(u + 1)
	goto k
C:
	x = Fn2589(m, 16)
	a = m.M
	if x == 0 {
		bt = Fn4493(m)
		a = m.M
		aw = bt
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x+4))) = 19603868
	av = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < av {
		k = x
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = av + 1
	k = x
	goto i
H:
	bw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bw&3 != 2 {
		goto N
	}
	Z = 0
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bx, 16846322)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		b = Z
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		b = Z
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = Z
	goto a
G:
	bu = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bu == 19610276 {
		c = g
		goto j
	}
	bv = Fn1783(m, g)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto l
	}
	Fn2323(m, g)
	a = m.M
l:
	c = bv
	goto j
N:
	by = m.G0
	y = by - 16
	m.G0 = y
	if c != 0 {
		goto O
	}
	Fn4503(m, 16937622, 1635)
	a = m.M
	f = -1
e:
	m.G0 = y + 16
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	bf = 1
	bg = f + bf
	if uint64(bf) < uint64(bg) {
		goto b
	}
	switch base.I32_wrap_i64(bg) {
	default:
	case 1:
		goto P
	}
	aI = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(bE+88)))
	if aJ == aI {
		aK = aI
		goto Q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = bF
Q:
	if aK == 0 {
		goto b
	}
	aa = 0
	bG = *(*int32)(unsafe.Add(a, _consts[10]))
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, uint32(bH+88)))
	if aL == aa {
		aM = aa
		goto R
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = bI
R:
	bJ = Fn4470(m, aM, bG)
	a = m.M
	if bJ == 0 {
		b = aa
		goto a
	}
	aN = 0
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = bK + 88
	z = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN
	if z == aN {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto b
	}
	Fn2323(m, z)
	a = m.M
b:
	if base.F64_eq(e, e) != 0 {
		goto S
	}
	bL = 0
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[130])))
	if ab == bL {
		goto T
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[130]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[131]))) = bN + -1
	l = ab
n:
	Fn2386(m, l)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l+8))) = e
	aS = l
U:
	b = aS
	goto a
O:
	bz = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz+87))))
	if bA&1 == 0 {
		bB = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, bB, 16928100)
		a = m.M
		f = -1
		goto e
	}
	aB = 8
	aC = *(*int32)(unsafe.Add(a, uint32(c+aB)))
	if !(uint32(aB) < uint32(aC&-5)) {
		bC = *(*int32)(unsafe.Add(a, uint32(c+12)))
		f = base.I64_extend_i32_u(bC * (1 - aC&3))
		goto e
	}
	aD = 8
	aE = 1
	aF = 0
	bD = Fn1805(m, c, y+aD, aD, aE, aF, aE)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if bD < aF {
		goto V
	}
	be = cj
W:
	f = be
	goto e
V:
	be = -1
	goto W
P:
	cd = 0
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[130])))
	if ai == cd {
		goto X
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[130]))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[131]))) = cf + -1
	t = ai
o:
	Fn2386(m, t)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(t+8))) = e
	a6 = t
Y:
	b = a6
	goto a
S:
	if base.F64_ne(d, d) != 0 {
		goto c
	}
	h = base.I64_reinterpret_f64(e)
	S = base.I64_reinterpret_f64(d)
	if h != S {
		goto Z
	}
	bP = 0
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	if ac == bP {
		goto aa
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130]))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[131]))) = bR + -1
	n = ac
p:
	Fn2386(m, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(n+8))) = e
	aU = n
ab:
	b = aU
	goto a
T:
	B = Fn2589(m, 16)
	a = m.M
	if B == 0 {
		bO = Fn4493(m)
		a = m.M
		aS = bO
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 19603868
	aR = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < aR {
		l = B
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = aR + 1
	l = B
	goto n
c:
	b9 = 0
	N = *(*int32)(unsafe.Add(a, _consts[12]))
	ah = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[130])))
	if ah == b9 {
		goto ac
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[130]))) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[131]))) = cb + -1
	s = ah
q:
	Fn2386(m, s)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(s+8))) = d
	a4 = s
ad:
	b = a4
	goto a
Z:
	bh = 9223372036854775807
	T = S & bh
	i = h & bh
	if -1 < S^h {
		goto ae
	}
	if uint64(T+i) <= uint64(f) {
		goto c
	}
	if uint64(f) <= uint64(i) {
		goto af
	}
	bT = 0
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[130])))
	if ad == bT {
		goto ag
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[130]))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[131]))) = bV + -1
	o = ad
r:
	Fn2386(m, o)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o+8))) = base.F64_reinterpret_i64(f - i | S&int64(-9223372036854775807-1))
	aW = o
ah:
	b = aW
	goto a
aa:
	D = Fn2589(m, 16)
	a = m.M
	if D == 0 {
		bS = Fn4493(m)
		a = m.M
		aU = bS
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 19603868
	aT = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < aT {
		n = D
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = aT + 1
	n = D
	goto p
ae:
	if uint64(i) <= uint64(T) {
		goto ai
	}
	if uint64(i-T) < uint64(f) {
		goto c
	}
	b1 = 0
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	af = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[130])))
	if af == b1 {
		goto aj
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[130]))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[131]))) = b3 + -1
	q = af
s:
	Fn2386(m, q)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(q+8))) = base.F64_reinterpret_i64(h - f)
	a0 = q
ak:
	b = a0
	goto a
af:
	bX = 0
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[130])))
	if ae == bX {
		goto al
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[130]))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[131]))) = bZ + -1
	p = ae
t:
	Fn2386(m, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p+8))) = base.F64_reinterpret_i64(h - f)
	aY = p
am:
	b = aY
	goto a
ag:
	F = Fn2589(m, 16)
	a = m.M
	if F == 0 {
		bW = Fn4493(m)
		a = m.M
		aW = bW
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 19603868
	aV = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < aV {
		o = F
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = aV + 1
	o = F
	goto r
al:
	H = Fn2589(m, 16)
	a = m.M
	if H == 0 {
		b0 = Fn4493(m)
		a = m.M
		aY = b0
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 19603868
	aX = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < aX {
		p = H
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = aX + 1
	p = H
	goto t
ai:
	if uint64(T-i) < uint64(f) {
		goto c
	}
	b5 = 0
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	ag = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[130])))
	if ag == b5 {
		goto an
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[130]))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[131]))) = b7 + -1
	r = ag
u:
	Fn2386(m, r)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(r+8))) = base.F64_reinterpret_i64(f + h)
	a2 = r
ao:
	b = a2
	goto a
aj:
	J = Fn2589(m, 16)
	a = m.M
	if J == 0 {
		b4 = Fn4493(m)
		a = m.M
		a0 = b4
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 19603868
	aZ = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < aZ {
		q = J
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = aZ + 1
	q = J
	goto s
an:
	L = Fn2589(m, 16)
	a = m.M
	if L == 0 {
		b8 = Fn4493(m)
		a = m.M
		a2 = b8
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 19603868
	a1 = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < a1 {
		r = L
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = a1 + 1
	r = L
	goto u
ac:
	O = Fn2589(m, 16)
	a = m.M
	if O == 0 {
		cc = Fn4493(m)
		a = m.M
		a4 = cc
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O+4))) = 19603868
	a3 = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < a3 {
		s = O
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = a3 + 1
	s = O
	goto q
X:
	Q = Fn2589(m, 16)
	a = m.M
	if Q == 0 {
		cg = Fn4493(m)
		a = m.M
		a6 = cg
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = 19603868
	a5 = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < a5 {
		t = Q
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = a5 + 1
	t = Q
	goto o
}
func Fn6630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, ay, x, n, J, K, o, y, d, p, L, az, h, N, O int32
	var aA, i, aB, P, aC, Q, e, R, q, S, aD, j, T, U, aE, V int32
	var aF, W, aG, X, r, aH, Y, aI, Z, aJ, aa, z, aK, ab, aL, ac int32
	var aM, ad, s, ae, af, ag, A, aN, aO, aP, B, aQ, aR, aS, aT, aU int32
	var aV, C, aW, aX, ah, aY, ai, c, aj, f int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int64
	var bd, be, bf, bg, bh, bi, bj, ak, t, u, bk, al, am, g, k, an float64
	var ao, ap, aq, bl, bm, bn, bo, D, ar, bp, E, as, l, F, at, bq float64
	var G, au, v, H, av, br, I, aw, w float64
	ax = m.G0
	b = ax - 144
	m.G0 = b
	if l3 == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	x = ay + l2
i:
	n = 0
	J = 2
	K = Fn4625(m, l1, l2, n, l3, 19869248, J, J, n, n, b+112)
	a = m.M
	if K == n {
		f = n
		goto b
	}
	o = K
	y = x + -2
s:
	d = b + 96
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if L == 19579228 {
		goto t
	}
	az = Fn2866(m, L, 19579228)
	a = m.M
	if az == 0 {
		goto u
	}
t:
	aZ = *(*int64)(unsafe.Add(a, uint32(p+16)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(p+8)))
	*(*int64)(unsafe.Add(a, uint32(d))) = a0
d:
	i = 0
	aB = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(aB+88)))
	if P == i {
		Q = i
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aC
v:
	if Q != 0 {
		f = i
		goto b
	}
	e = b + 80
	R = 4
	q = *(*int32)(unsafe.Add(a, uint32(o+R)))
	S = *(*int32)(unsafe.Add(a, uint32(q+R)))
	if S == 19579228 {
		goto w
	}
	aD = Fn2866(m, S, 19579228)
	a = m.M
	if aD == 0 {
		goto x
	}
w:
	a1 = *(*int64)(unsafe.Add(a, uint32(q+16)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(q+8)))
	*(*int64)(unsafe.Add(a, uint32(e))) = a2
e:
	V = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if W == V {
		X = V
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = aG
y:
	if X != 0 {
		f = i
		goto b
	}
	if y != 0 {
		goto z
	}
	g = float64(1e-09)
	k = float64(0)
c:
	if base.F64_lt(g, float64(0)) != 0 {
		goto j
	}
	if base.F64_lt(k, float64(0)) != 0 {
		goto j
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+104))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+88))
	ap = *(*float64)(unsafe.Add(a, uint32(b)+96))
	aq = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(ap, aq) != 0 {
		goto k
	}
	if base.F64_ne(an, ao) != 0 {
		goto k
	}
	c = 1
a:
	if c != 0 {
		goto A
	}
	aj = 19571624
B:
	f = aj
b:
	m.G0 = b + 144
	return f
r:
	if l1 == 0 {
		x = l2
		goto i
	}
	if l2 == 2 {
		o = l1
		y = 0
		goto s
	}
	x = l2
	goto i
u:
	h = Fn1056(m, p)
	a = m.M
	if h == 0 {
		goto C
	}
	bd = *(*float64)(unsafe.Add(a, uint32(h+16)))
	be = *(*float64)(unsafe.Add(a, uint32(h+8)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto l
	}
	Fn2323(m, h)
	a = m.M
l:
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bd
	*(*float64)(unsafe.Add(a, uint32(d))) = be
	goto d
C:
	aA = Fn4469(m)
	a = m.M
	if aA != 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(d))) = -4616189618054758400
		goto d
	}
	bf = Fn1450(m, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(d))) = bf
	goto d
x:
	j = Fn1056(m, q)
	a = m.M
	if j == 0 {
		goto D
	}
	bg = *(*float64)(unsafe.Add(a, uint32(j+16)))
	bh = *(*float64)(unsafe.Add(a, uint32(j+8)))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto m
	}
	Fn2323(m, j)
	a = m.M
m:
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bg
	*(*float64)(unsafe.Add(a, uint32(e))) = bh
	goto e
D:
	aE = Fn4469(m)
	a = m.M
	if aE != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(e))) = -4616189618054758400
		goto e
	}
	bi = Fn1450(m, q)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(e))) = bi
	goto e
z:
	r = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if r != 0 {
		goto E
	}
	u = float64(1e-09)
F:
	z = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if aK != 19603868 {
		goto G
	}
	bk = *(*float64)(unsafe.Add(a, uint32(z+8)))
	g = u
	k = bk
	goto c
E:
	aH = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if aH != 19603868 {
		goto H
	}
	bj = *(*float64)(unsafe.Add(a, uint32(r+8)))
	t = bj
n:
	if y == 1 {
		g = t
		k = float64(0)
		goto c
	}
	u = t
	goto F
H:
	ak = Fn1450(m, r)
	a = m.M
	if base.F64_ne(ak, float64(-1)) != 0 {
		t = ak
		goto n
	}
	Y = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if Z == Y {
		aa = Y
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aJ
I:
	if aa != 0 {
		f = i
		goto b
	}
	t = float64(-1)
	goto n
G:
	al = float64(-1)
	am = Fn1450(m, z)
	a = m.M
	if base.F64_eq(am, al) == 0 {
		g = u
		k = am
		goto c
	}
	ab = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if ac == ab {
		ad = ab
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = aM
J:
	if ad != 0 {
		f = i
		goto b
	}
	g = u
	k = al
	goto c
j:
	C = 0
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aW, 16884679)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(aX+88)))
	if ah == C {
		ai = C
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = aY
K:
	if ai != 0 {
		f = C
		goto b
	}
	c = -1
	goto a
k:
	s = 0
	if base.F64_eq(base.F64_abs(ap), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = s
		goto a
	}
	if base.F64_eq(base.F64_abs(aq), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = s
		goto a
	}
	if base.F64_eq(base.F64_abs(an), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = s
		goto a
	}
	if base.F64_eq(base.F64_abs(ao), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = s
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	ae = b + 128
	af = b + 64
	ag = b + 48
	bl = *(*float64)(unsafe.Add(a, uint32(af)))
	bm = *(*float64)(unsafe.Add(a, uint32(ag)))
	*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_sub(bl, bm)
	bn = *(*float64)(unsafe.Add(a, uint32(af)+8))
	bo = *(*float64)(unsafe.Add(a, uint32(ag)+8))
	*(*float64)(unsafe.Add(a, uint32(ae)+8)) = base.F64_sub(bn, bo)
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	A = b + 32
	D = *(*float64)(unsafe.Add(a, uint32(A)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(D)<<1) {
		goto L
	}
	ar = *(*float64)(unsafe.Add(a, uint32(A)+8))
	if uint64(base.I64_reinterpret_f64(ar)<<1) < 18437736874454810624 {
		goto M
	}
L:
	if base.F64_ne(base.F64_abs(D), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto N
	}
	aN = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = aN
	l = math.Float64frombits(uint64(0x7ff0000000000000))
f:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	B = b + 16
	F = *(*float64)(unsafe.Add(a, uint32(B)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(F)<<1) {
		goto O
	}
	at = *(*float64)(unsafe.Add(a, uint32(B)+8))
	if uint64(base.I64_reinterpret_f64(at)<<1) < 18437736874454810624 {
		goto P
	}
O:
	if base.F64_ne(base.F64_abs(F), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto Q
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = aQ
	v = math.Float64frombits(uint64(0x7ff0000000000000))
g:
	if base.F64_le(l, base.F64_mul(g, v)) == 0 {
		goto R
	}
	c = 1
	goto a
o:
	l = as
	goto f
M:
	E = Fn9436(m, D, ar)
	a = m.M
	if uint64(base.I64_reinterpret_f64(E)<<1) < 18437736874454810624 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 68
	l = E
	goto f
N:
	bp = *(*float64)(unsafe.Add(a, uint32(A)+8))
	if base.F64_ne(base.F64_abs(bp), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		as = math.Float64frombits(uint64(0x7ff8000000000000))
		goto o
	}
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = aO
	l = math.Float64frombits(uint64(0x7ff0000000000000))
	goto f
S:
	aP = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = aP
	as = E
	goto o
R:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	H = *(*float64)(unsafe.Add(a, uint32(b)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(H)<<1) {
		goto T
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if uint64(base.I64_reinterpret_f64(av)<<1) < 18437736874454810624 {
		goto U
	}
T:
	if base.F64_ne(base.F64_abs(H), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto V
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = aT
	w = math.Float64frombits(uint64(0x7ff0000000000000))
h:
	if base.F64_le(l, base.F64_mul(g, w)) != 0 {
		c = 1
		goto a
	}
	c = base.F64_le(l, k)
	goto a
p:
	v = au
	goto g
P:
	G = Fn9436(m, F, at)
	a = m.M
	if uint64(base.I64_reinterpret_f64(G)<<1) < 18437736874454810624 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 68
	v = G
	goto g
Q:
	bq = *(*float64)(unsafe.Add(a, uint32(B)+8))
	if base.F64_ne(base.F64_abs(bq), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		au = math.Float64frombits(uint64(0x7ff8000000000000))
		goto p
	}
	aR = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = aR
	v = math.Float64frombits(uint64(0x7ff0000000000000))
	goto g
W:
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = aS
	au = G
	goto p
q:
	w = aw
	goto h
U:
	I = Fn9436(m, H, av)
	a = m.M
	if uint64(base.I64_reinterpret_f64(I)<<1) < 18437736874454810624 {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 68
	w = I
	goto h
V:
	br = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_ne(base.F64_abs(br), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aw = math.Float64frombits(uint64(0x7ff8000000000000))
		goto q
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = aU
	w = math.Float64frombits(uint64(0x7ff0000000000000))
	goto h
X:
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = aV
	aw = I
	goto q
A:
	aj = 19571608
	goto B
}
func Fn6635(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var bx, aw, ax, by, ay, O, az, aA, aB, P, aC, bz, bA, aa, aD, aE int32
	var Q, C, R, bB, aF, S, ab, aG, aH, T, D, U, bC int32
	var aI, aJ, aK, aL, e, f, aM, q, r, s, g, aN, aO, h, i, ac float64
	var aP, aQ, aR, aS, E, ad, aT, F, ae, aU, V, bD, aV, aW, bE, bF float64
	var t, u, v, j, aX, aY, k, l, af, aZ, a0, a1, a2, G, ag, a3 float64
	var H, ah, a4, W, bG, bH, bI, bJ, I, bK, ai, c, w, x, y, n float64
	var a5, a6, o, p, aj, a7, a8, a9, ba, J, ak, bb, K, al, bc, z float64
	var am, an, b, X, bd, be, bf, A, bg, bh, ao, bi, ap, B, bj, Y float64
	var bk, bL, Z, bM, bN, bO, L, bP, aq, d float64
	var bQ, bR, ar, bl, bm, bn, as, bo, bp, bq, br, at, au, bs, bt, bu int64
	var N, bv, bw, av int64
	_, _, _ = bz, bA, bB
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l1)<<1) {
		goto w
	}
	if uint64(base.I64_reinterpret_f64(l2)<<1) < 18437736874454810624 {
		goto x
	}
	bx = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = bx
	aI = base.F64_copysign(float64(1), l1)
	if base.F64_eq(l1, float64(0)) != 0 {
		goto y
	}
	if base.F64_eq(aI, float64(1)) != 0 {
		goto z
	}
	aw = 1
A:
	O = aw
c:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l2)<<1) {
		goto B
	}
	aK = base.F64_copysign(float64(1), l2)
	if base.F64_eq(l2, float64(0)) != 0 {
		goto C
	}
	if base.F64_eq(aK, float64(1)) != 0 {
		goto D
	}
	az = 1
E:
	P = az
d:
	aC = O*112 + 17555872 + P<<4
	bQ = *(*int64)(unsafe.Add(a, uint32(aC)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bR
	return
x:
	e = base.F64_abs(l2)
	f = base.F64_abs(l1)
	if base.F64_gt(f, float64(4.4942328371557893e+307)) != 0 {
		goto F
	}
	if base.F64_gt(e, float64(4.4942328371557893e+307)) == 0 {
		goto G
	}
F:
	aM = float64(0.5)
	q = base.F64_abs(base.F64_mul(f, aM))
	r = base.F64_abs(base.F64_mul(e, aM))
	bz = base.B2i32(uint64(base.I64_reinterpret_f64(q)) < uint64(base.I64_reinterpret_f64(r)))
	if uint64(base.I64_reinterpret_f64(q)) < uint64(base.I64_reinterpret_f64(r)) {
		goto H
	}
	s = r
I:
	ar = base.I64_reinterpret_f64(s)
	bl = int64(uint64(ar) >> 52)
	if bl == 2047 {
		aU = s
		goto j
	}
	if uint64(base.I64_reinterpret_f64(q)) < uint64(base.I64_reinterpret_f64(r)) {
		goto J
	}
	g = q
K:
	if base.B2i32(ar == 0) == 0 {
		goto L
	}
	V = g
e:
	bD = Fn9440(m, V)
	a = m.M
	Z = base.F64_add(bD, float64(0.6931471805599453))
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = Z
	if base.F64_eq(l1, l1)&base.F64_eq(l2, l2) != 0 {
		goto M
	}
	d = base.F64_add(l2, l1)
a:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = d
	bC = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = bC
	return
w:
	by = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = by
	if base.F64_eq(l1, l1) != 0 {
		goto N
	}
	O = 6
	goto c
y:
	if base.F64_eq(aI, float64(1)) != 0 {
		goto O
	}
	ax = 2
P:
	O = ax
	goto c
z:
	aw = 4
	goto A
O:
	ax = 3
	goto P
N:
	aJ = float64(1)
	if base.F64_eq(base.F64_copysign(aJ, l1), aJ) != 0 {
		goto Q
	}
	ay = 0
R:
	O = ay
	goto c
Q:
	ay = 5
	goto R
B:
	if base.F64_eq(l2, l2) != 0 {
		goto S
	}
	P = 6
	goto d
C:
	if base.F64_eq(aK, float64(1)) != 0 {
		goto T
	}
	aA = 2
U:
	P = aA
	goto d
D:
	az = 4
	goto E
T:
	aA = 3
	goto U
S:
	aL = float64(1)
	if base.F64_eq(base.F64_copysign(aL, l2), aL) != 0 {
		goto V
	}
	aB = 0
W:
	P = aB
	goto d
V:
	aB = 5
	goto W
G:
	if base.F64_lt(f, float64(2.2250738585072014e-308)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(2.2250738585072014e-308)) == 0 {
		goto k
	}
	aV = float64(0)
	if base.F64_gt(l1, aV)|base.F64_lt(l1, aV) != 0 {
		goto X
	}
	aW = float64(0)
	if base.F64_gt(l2, aW)|base.F64_lt(l2, aW) != 1 {
		goto Y
	}
X:
	bE = Fn9450(m, f, 53)
	a = m.M
	bF = Fn9450(m, e, 53)
	a = m.M
	t = base.F64_abs(bE)
	u = base.F64_abs(bF)
	bA = base.B2i32(uint64(base.I64_reinterpret_f64(t)) < uint64(base.I64_reinterpret_f64(u)))
	if uint64(base.I64_reinterpret_f64(t)) < uint64(base.I64_reinterpret_f64(u)) {
		goto Z
	}
	v = u
aa:
	as = base.I64_reinterpret_f64(v)
	bo = int64(uint64(as) >> 52)
	if bo == 2047 {
		a4 = v
		goto l
	}
	if uint64(base.I64_reinterpret_f64(t)) < uint64(base.I64_reinterpret_f64(u)) {
		goto ab
	}
	j = t
ac:
	if base.B2i32(as == 0) == 0 {
		goto ad
	}
	W = j
g:
	bG = Fn9440(m, W)
	a = m.M
	Z = base.F64_add(bG, float64(-36.7368005696771))
	goto f
j:
	V = aU
	goto e
H:
	s = q
	goto I
J:
	g = r
	goto K
L:
	bm = base.I64_reinterpret_f64(g)
	bn = int64(uint64(bm) >> 52)
	if bn == 2047 {
		V = g
		goto e
	}
	if !(base.I32_wrap_i64(bn)-base.I32_wrap_i64(bl) < 65) {
		V = base.F64_add(q, r)
		goto e
	}
	if uint64(bm) < 6908521828386340864 {
		goto ae
	}
	aN = float64(1.90109156629516e-211)
	h = base.F64_mul(s, aN)
	i = base.F64_mul(g, aN)
	ac = float64(5.260135901548374e+210)
m:
	aP = base.F64_mul(i, i)
	aQ = base.F64_mul(h, h)
	aR = float64(1.34217729e+08)
	aS = base.F64_mul(h, aR)
	E = base.F64_add(aS, base.F64_sub(h, aS))
	ad = base.F64_sub(h, E)
	aT = base.F64_mul(i, aR)
	F = base.F64_add(aT, base.F64_sub(i, aT))
	ae = base.F64_sub(i, F)
	aU = base.F64_mul(ac, base.F64_sqrt(base.F64_add(aP, base.F64_add(aQ, base.F64_add(base.F64_add(base.F64_mul(ad, ad), base.F64_add(base.F64_mul(base.F64_add(E, E), ad), base.F64_sub(base.F64_mul(E, E), aQ))), base.F64_add(base.F64_mul(ae, ae), base.F64_add(base.F64_mul(base.F64_add(F, F), ae), base.F64_sub(base.F64_mul(F, F), aP))))))))
	goto j
ae:
	if 2580562586483294207 < uint64(ar) {
		h = s
		i = g
		ac = float64(1)
		goto m
	}
	aO = float64(5.260135901548374e+210)
	h = base.F64_mul(s, aO)
	i = base.F64_mul(g, aO)
	ac = float64(1.90109156629516e-211)
	goto m
k:
	w = base.F64_abs(f)
	x = base.F64_abs(e)
	bB = base.B2i32(uint64(base.I64_reinterpret_f64(w)) < uint64(base.I64_reinterpret_f64(x)))
	if uint64(base.I64_reinterpret_f64(w)) < uint64(base.I64_reinterpret_f64(x)) {
		goto af
	}
	y = x
ag:
	au = base.I64_reinterpret_f64(y)
	bs = int64(uint64(au) >> 52)
	if bs == 2047 {
		bc = y
		goto n
	}
	if uint64(base.I64_reinterpret_f64(w)) < uint64(base.I64_reinterpret_f64(x)) {
		goto ah
	}
	n = w
ai:
	if base.B2i32(au == 0) == 0 {
		goto aj
	}
	z = n
h:
	if base.F64_ge(z, float64(0.71)) == 0 {
		goto o
	}
	if base.F64_le(z, float64(1.73)) == 0 {
		goto o
	}
	aF = base.F64_gt(f, e)
	if aF != 0 {
		goto ak
	}
	am = e
al:
	if aF != 0 {
		goto am
	}
	an = f
an:
	b = base.F64_add(base.F64_mul(base.F64_add(am, float64(-1)), base.F64_add(am, float64(1))), base.F64_mul(an, an))
	if base.F64_eq(b, float64(0)) != 0 {
		bk = b
		goto ao
	}
	N = base.I64_reinterpret_f64(b)
	if 4601133429810003967 < N {
		goto ap
	}
	if uint64(N) < 13830554455654793216 {
		goto aq
	}
	if base.F64_eq(b, float64(-1)) != 0 {
		bj = math.Float64frombits(uint64(0xfff0000000000000))
		goto p
	}
	Y = base.F64_div(base.F64_sub(b, b), float64(0))
i:
	bk = Y
ao:
	Z = base.F64_mul(bk, float64(0.5))
	goto f
Y:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	*(*int32)(unsafe.Add(a, _consts[51])) = 18
	if base.F64_eq(l1, l1)&base.F64_eq(l2, l2) != 0 {
		goto ar
	}
	c = base.F64_add(l2, l1)
b:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = c
	return
l:
	W = a4
	goto g
Z:
	v = t
	goto aa
ab:
	j = u
	goto ac
ad:
	bp = base.I64_reinterpret_f64(j)
	bq = int64(uint64(bp) >> 52)
	if bq == 2047 {
		W = j
		goto g
	}
	if !(base.I32_wrap_i64(bq)-base.I32_wrap_i64(bo) < 65) {
		W = base.F64_add(t, u)
		goto g
	}
	if uint64(bp) < 6908521828386340864 {
		goto as
	}
	aX = float64(1.90109156629516e-211)
	k = base.F64_mul(v, aX)
	l = base.F64_mul(j, aX)
	af = float64(5.260135901548374e+210)
q:
	aZ = base.F64_mul(l, l)
	a0 = base.F64_mul(k, k)
	a1 = float64(1.34217729e+08)
	a2 = base.F64_mul(k, a1)
	G = base.F64_add(a2, base.F64_sub(k, a2))
	ag = base.F64_sub(k, G)
	a3 = base.F64_mul(l, a1)
	H = base.F64_add(a3, base.F64_sub(l, a3))
	ah = base.F64_sub(l, H)
	a4 = base.F64_mul(af, base.F64_sqrt(base.F64_add(aZ, base.F64_add(a0, base.F64_add(base.F64_add(base.F64_mul(ag, ag), base.F64_add(base.F64_mul(base.F64_add(G, G), ag), base.F64_sub(base.F64_mul(G, G), a0))), base.F64_add(base.F64_mul(ah, ah), base.F64_add(base.F64_mul(base.F64_add(H, H), ah), base.F64_sub(base.F64_mul(H, H), aZ))))))))
	goto l
as:
	if 2580562586483294207 < uint64(as) {
		k = v
		l = j
		af = float64(1)
		goto q
	}
	aY = float64(5.260135901548374e+210)
	k = base.F64_mul(v, aY)
	l = base.F64_mul(j, aY)
	af = float64(1.90109156629516e-211)
	goto q
ar:
	br = base.I64_reinterpret_f64(l1)
	aa = base.I32_wrap_i64(int64(uint64(br) >> 32))
	aD = base.I32_wrap_i64(br)
	if aa+-1072693248|aD == 0 {
		bH = Fn9411(m, l2)
		a = m.M
		c = bH
		goto b
	}
	aE = int32(uint32(aa)>>30) & 2
	at = base.I64_reinterpret_f64(l2)
	Q = aE | base.I32_wrap_i64(int64(uint64(at)>>63))
	C = base.I32_wrap_i64(int64(uint64(at)>>32)) & 2147483647
	if C|base.I32_wrap_i64(at) != 0 {
		goto at
	}
	switch Q {
	default:
		ai = l2
	case 2:
		goto au
	case 3:
		goto av
	}
r:
	c = ai
	goto b
aw:
	bK = *(*float64)(unsafe.Add(a, uint32(Q<<3)+uint32(_consts[133])))
	ai = bK
	goto r
ax:
	if C == 2146435072 {
		goto ay
	}
	if uint32(C) <= uint32(R+67108864) {
		goto az
	}
ay:
	c = base.F64_copysign(float64(1.5707963267948966), l2)
	goto b
av:
	c = float64(-3.141592653589793)
	goto b
au:
	c = float64(3.141592653589793)
	goto b
at:
	R = aa & 2147483647
	if R|aD == 0 {
		c = base.F64_copysign(float64(1.5707963267948966), l2)
		goto b
	}
	if R != 2146435072 {
		goto ax
	}
	if C != 2146435072 {
		goto aw
	}
	bI = *(*float64)(unsafe.Add(a, uint32(Q<<3)+uint32(_consts[134])))
	c = bI
	goto b
az:
	if aE == 0 {
		goto aA
	}
	if uint32(C+67108864) < uint32(R) {
		I = float64(0)
		goto aB
	}
aA:
	bJ = Fn9411(m, base.F64_abs(base.F64_div(l2, l1)))
	a = m.M
	I = bJ
aB:
	switch Q {
	default:
		ai = I
		goto r
	case 1:
		goto aC
	case 2:
		goto aD
	case 3:
	}
	c = base.F64_add(base.F64_add(I, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
aD:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(I, float64(-1.2246467991473532e-16)))
	goto b
aC:
	c = base.F64_neg(I)
	goto b
o:
	bL = Fn9440(m, z)
	a = m.M
	Z = bL
	goto f
n:
	z = bc
	goto h
af:
	y = w
	goto ag
ah:
	n = x
	goto ai
aj:
	bt = base.I64_reinterpret_f64(n)
	bu = int64(uint64(bt) >> 52)
	if bu == 2047 {
		z = n
		goto h
	}
	if !(base.I32_wrap_i64(bu)-base.I32_wrap_i64(bs) < 65) {
		z = base.F64_add(w, x)
		goto h
	}
	if uint64(bt) < 6908521828386340864 {
		goto aE
	}
	a5 = float64(1.90109156629516e-211)
	o = base.F64_mul(y, a5)
	p = base.F64_mul(n, a5)
	aj = float64(5.260135901548374e+210)
s:
	a7 = base.F64_mul(p, p)
	a8 = base.F64_mul(o, o)
	a9 = float64(1.34217729e+08)
	ba = base.F64_mul(o, a9)
	J = base.F64_add(ba, base.F64_sub(o, ba))
	ak = base.F64_sub(o, J)
	bb = base.F64_mul(p, a9)
	K = base.F64_add(bb, base.F64_sub(p, bb))
	al = base.F64_sub(p, K)
	bc = base.F64_mul(aj, base.F64_sqrt(base.F64_add(a7, base.F64_add(a8, base.F64_add(base.F64_add(base.F64_mul(ak, ak), base.F64_add(base.F64_mul(base.F64_add(J, J), ak), base.F64_sub(base.F64_mul(J, J), a8))), base.F64_add(base.F64_mul(al, al), base.F64_add(base.F64_mul(base.F64_add(K, K), al), base.F64_sub(base.F64_mul(K, K), a7))))))))
	goto n
aE:
	if 2580562586483294207 < uint64(au) {
		o = y
		p = n
		aj = float64(1)
		goto s
	}
	a6 = float64(5.260135901548374e+210)
	o = base.F64_mul(y, a6)
	p = base.F64_mul(n, a6)
	aj = float64(1.90109156629516e-211)
	goto s
ak:
	am = f
	goto al
am:
	an = e
	goto an
p:
	Y = bj
	goto i
t:
	ao = base.F64_div(A, base.F64_add(A, float64(2)))
	bi = base.F64_mul(A, base.F64_mul(A, float64(0.5)))
	ap = base.F64_mul(ao, ao)
	B = base.F64_mul(ap, ap)
	bj = base.F64_add(base.F64_mul(bg, float64(0.6931471803691238)), base.F64_add(A, base.F64_sub(base.F64_add(base.F64_mul(ao, base.F64_add(bi, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(ap, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), bh), bi)))
	goto p
u:
	X = base.F64_add(b, float64(1))
	bv = base.I64_reinterpret_f64(X)
	S = base.I32_wrap_i64(int64(uint64(bv)>>32)) + 614242
	if 1129316351 < uint32(S) {
		be = float64(0)
		goto aF
	}
	if 1074790399 < uint32(S) {
		goto aG
	}
	bd = base.F64_sub(b, base.F64_add(X, float64(-1)))
aH:
	be = base.F64_div(bd, X)
aF:
	bf = base.F64_convert_i32_s(int32(uint32(S)>>20) + -1023)
	A = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(S&1048575+1072079006)<<32|bv&4294967295), float64(-1))
	bg = bf
	bh = base.F64_add(base.F64_mul(bf, float64(1.9082149292705877e-10)), be)
	goto t
ap:
	if uint64(N) <= 9218868437227405311 {
		goto u
	}
	Y = b
	goto i
aq:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(N)>>31)))) {
		Y = b
		goto i
	}
	if 13822319959671308288 <= uint64(N) {
		goto u
	}
	A = b
	bg = float64(0)
	bh = float64(0)
	goto t
aG:
	bd = base.F64_add(base.F64_sub(b, X), float64(1))
	goto aH
M:
	bw = base.I64_reinterpret_f64(l1)
	ab = base.I32_wrap_i64(int64(uint64(bw) >> 32))
	aG = base.I32_wrap_i64(bw)
	if ab+-1072693248|aG == 0 {
		bM = Fn9411(m, l2)
		a = m.M
		d = bM
		goto a
	}
	aH = int32(uint32(ab)>>30) & 2
	av = base.I64_reinterpret_f64(l2)
	T = aH | base.I32_wrap_i64(int64(uint64(av)>>63))
	D = base.I32_wrap_i64(int64(uint64(av)>>32)) & 2147483647
	if D|base.I32_wrap_i64(av) != 0 {
		goto aI
	}
	switch T {
	default:
		aq = l2
	case 2:
		goto aJ
	case 3:
		goto aK
	}
v:
	d = aq
	goto a
aL:
	bP = *(*float64)(unsafe.Add(a, uint32(T<<3)+uint32(_consts[133])))
	aq = bP
	goto v
aM:
	if D == 2146435072 {
		goto aN
	}
	if uint32(D) <= uint32(U+67108864) {
		goto aO
	}
aN:
	d = base.F64_copysign(float64(1.5707963267948966), l2)
	goto a
aK:
	d = float64(-3.141592653589793)
	goto a
aJ:
	d = float64(3.141592653589793)
	goto a
aI:
	U = ab & 2147483647
	if U|aG == 0 {
		d = base.F64_copysign(float64(1.5707963267948966), l2)
		goto a
	}
	if U != 2146435072 {
		goto aM
	}
	if D != 2146435072 {
		goto aL
	}
	bN = *(*float64)(unsafe.Add(a, uint32(T<<3)+uint32(_consts[134])))
	d = bN
	goto a
aO:
	if aH == 0 {
		goto aP
	}
	if uint32(D+67108864) < uint32(U) {
		L = float64(0)
		goto aQ
	}
aP:
	bO = Fn9411(m, base.F64_abs(base.F64_div(l2, l1)))
	a = m.M
	L = bO
aQ:
	switch T {
	default:
		aq = L
		goto v
	case 1:
		goto aR
	case 2:
		goto aS
	case 3:
	}
	d = base.F64_add(base.F64_add(L, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
aS:
	d = base.F64_sub(float64(3.141592653589793), base.F64_add(L, float64(-1.2246467991473532e-16)))
	goto a
aR:
	d = base.F64_neg(L)
	goto a
}
func Fn6711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, aA, w, h, G, p, q, H, l, I, J, K, L, aB, aC int32
	var i, N, O, P, aD, Q, n, x, aE, R, S, r, T, U, s, V int32
	var W, X, t, aF, aG, aH, aI, aJ, aK, Y, aL, Z, aM, aN, aa, aO int32
	var aP, aQ, aR, f, ab, y, ac, ad, aS, aT, ae, af, j, ag, aU, z int32
	var A, aV, aW, ah, aX, g, ai, B, aj, ak, aY, aZ, al, am, k, an int32
	var a0, C, c, ao, D, u, a1, ap, aq, ar, as, at, a2, au, a3, E int32
	var av, e, o, v, aw, ax, a4, a5, ay, F, a6, a7, a8, a9, ba, bb int32
	var d int32
	_, _ = a9, bb
	az = m.G0
	b = az - 64
	m.G0 = b
	if l3 == 0 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	w = aA + l2
c:
	h = 0
	G = Fn4625(m, l1, l2, h, l3, 19872332, h, 1, h, h, b+8)
	a = m.M
	if G == h {
		d = h
		goto a
	}
	p = G
	q = w
q:
	if q != 0 {
		goto r
	}
	H = 1
	z = H
	A = H
d:
	if A == 0 {
		goto s
	}
	if z != 0 {
		goto t
	}
s:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aW, 16991108)
	a = m.M
	d = aV
a:
	m.G0 = b + 64
	return d
p:
	if l1 == 0 {
		w = l2
		goto c
	}
	if 2 <= uint32(l2) {
		w = l2
		goto c
	}
	p = l1
	q = l2
	goto q
u:
	if C != 0 {
		d = c
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ay < 2049 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, F)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a9 = Fn8789(m, a6, a7, a8)
	a = m.M
	if F != 0 {
		goto w
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d = 0
	goto a
e:
	ao = c + 16
	D = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = D
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(D)
	u = c + -8
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a1 == D {
		goto y
	}
	Fn2318(m, c, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	if l == 0 {
		J = q
		goto f
	}
	I = q + -1
	if I != 0 {
		J = I
		goto f
	}
	i = 0
g:
	if l == 0 {
		goto h
	}
	if i != 0 {
		goto h
	}
	t = l
z:
	aF = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+87))))
	if aG&16 == 0 {
		goto A
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aI, 16880272)
	a = m.M
	d = aH
	goto a
f:
	K = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if K == 0 {
		goto B
	}
	L = 0
	aB = Fn2345(m, K)
	a = m.M
	if aB < L {
		d = L
		goto a
	}
	if J == 1 {
		i = 0
		goto g
	}
B:
	aC = *(*int32)(unsafe.Add(a, uint32(p+8)))
	i = aC
	goto g
h:
	N = 0
	O = base.B2i32(i == N)
	P = base.B2i32(l == N)
	if l != 0 {
		z = O
		A = P
		goto d
	}
	if i == 0 {
		z = O
		A = P
		goto d
	}
	aD = 0
	Q = *(*int32)(unsafe.Add(a, _consts[135]))
	n = Fn3310(m, 16931737)
	a = m.M
	if n != 0 {
		goto C
	}
	X = -1
D:
	if X < 0 {
		d = aD
		goto a
	}
	t = i
	goto z
C:
	x = 0
	aE = *(*int32)(unsafe.Add(a, _consts[136]))
	if Q != 0 {
		goto E
	}
	R = aE
F:
	S = 0
	r = Fn3700(m, n, R, 1, S, S)
	a = m.M
	if r != 0 {
		goto G
	}
	s = -1
b:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto i
	}
	Fn2323(m, n)
	a = m.M
i:
	X = s
	goto D
G:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		s = x
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		s = x
		goto b
	}
	Fn2323(m, r)
	a = m.M
	s = x
	goto b
E:
	R = Q
	goto F
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(aK+80)))
	if Y != 0 {
		goto H
	}
	Z = 0
I:
	if Z == 0 {
		aM = 0
		aN = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, aN, 16928316)
		a = m.M
		d = aM
		goto a
	}
	aa = 0
	aO = Fn524(m, t, b+20, aa)
	a = m.M
	if aO == -1 {
		d = aa
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aP < 2 {
		goto J
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[137]))
	Fn4467(m, aR, 16863129)
	a = m.M
	Fn519(m, b+20)
	a = m.M
	d = aQ
	goto a
H:
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = base.B2i32(aL != 0)
	goto I
J:
	f = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	ab = 0
	y = *(*int32)(unsafe.Add(a, uint32(f+84)))
	ac = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if y&4 == ab {
		af = ac
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+444)))
	aS = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	aT = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	ae = aS + aT
	af = ac + ae<<2 + (ae+3)&-4 + 4
K:
	j = Fn4589(m, af, (int32(uint32(y)>>14)&1+base.B2i32(y&24 != ab))<<3)
	a = m.M
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = f
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ag + 1
L:
	Fn2386(m, j)
	a = m.M
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if aU&4 == 0 {
		goto j
	}
	Fn2054(m, j, f)
	a = m.M
j:
	if j != 0 {
		C = 0
		c = j
		goto e
	}
	Fn519(m, b+20)
	a = m.M
	d = 0
	goto a
t:
	ah = 12
	aX = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	g = *(*int32)(unsafe.Add(a, uint32(aX+ah)))
	ai = 0
	B = *(*int32)(unsafe.Add(a, uint32(g+84)))
	aj = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if B&4 == ai {
		am = aj
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+444)))
	aY = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	al = aY + aZ
	am = aj + al<<2 + (al+3)&-4 + 4
M:
	k = Fn4589(m, am, (int32(uint32(B)>>14)&1+base.B2i32(B&24 != ai))<<3)
	a = m.M
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = g
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
N:
	Fn2386(m, k)
	a = m.M
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	if a0&4 == 0 {
		goto k
	}
	Fn2054(m, k, g)
	a = m.M
k:
	if k == 0 {
		goto x
	}
	C = 1
	c = k
	goto e
O:
	E = Fn9582(m, 128, 1)
	a = m.M
	if E == 0 {
		goto l
	}
	av = 8
	e = Fn9582(m, av, av)
	a = m.M
	if e == 0 {
		goto m
	}
	o = Fn9577(m, 16)
	a = m.M
	if o == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int64)(unsafe.Add(a, uint32(e))) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(e+56))) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(e+48))) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(e+40))) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(e+32))) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(e+24))) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(e+8))) = -4942790177534073029
	v = o
Q:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 64
	*(*int32)(unsafe.Add(a, uint32(ao))) = v
	if v != 0 {
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto n
	}
	Fn2323(m, c)
	a = m.M
n:
	if C != 0 {
		goto R
	}
	Fn519(m, b+20)
	a = m.M
R:
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = Fn1228(m, a4)
	a = m.M
	d = a5
	goto a
y:
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+3836)))
	ar = aq + 4
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = u
	at = c + -4
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = as | a2&3
	au = ap + 3824
	a3 = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	goto O
l:
	v = 0
	goto Q
m:
	Fn9580(m, E)
	a = m.M
	goto l
P:
	Fn9580(m, e)
	a = m.M
	goto m
o:
	Fn519(m, b+20)
	a = m.M
	d = c
	goto a
v:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = Fn8789(m, v, ba, ay)
	a = m.M
	goto o
w:
	Fn5299(m, F)
	a = m.M
	goto o
}
func Fn6712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, az, w, h, G, p, q, H, l, I, J, K, L, aA, aB int32
	var i, N, O, P, aC, Q, n, x, aD, R, S, r, T, U, s, V int32
	var W, X, t, aE, aF, aG, aH, aI, aJ, Y, aK, Z, aL, aM, aa, aN int32
	var aO, aP, aQ, f, ab, y, ac, ad, aR, aS, ae, af, j, ag, aT, z int32
	var A, aU, aV, aW, g, ah, B, ai, aj, aX, aY, ak, al, k, am, aZ int32
	var C, c, an, D, u, a0, ao, ap, aq, ar, as, a1, at, a2, E, au int32
	var e, o, v, av, aw, a3, a4, ax, F, a5, a6, a7, a8, a9, ba, d int32
	_, _ = a8, ba
	ay = m.G0
	b = ay - 64
	m.G0 = b
	if l3 == 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	w = az + l2
c:
	h = 0
	G = Fn4625(m, l1, l2, h, l3, 19872412, h, 1, h, h, b+8)
	a = m.M
	if G == h {
		d = h
		goto a
	}
	p = G
	q = w
q:
	if q != 0 {
		goto r
	}
	H = 1
	z = H
	A = H
d:
	if A == 0 {
		goto s
	}
	if z != 0 {
		goto t
	}
s:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aV, 16991108)
	a = m.M
	d = aU
a:
	m.G0 = b + 64
	return d
p:
	if l1 == 0 {
		w = l2
		goto c
	}
	if 2 <= uint32(l2) {
		w = l2
		goto c
	}
	p = l1
	q = l2
	goto q
u:
	if C != 0 {
		d = c
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ax < 2049 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn5281(m, F)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a8 = Fn8789(m, a5, a6, a7)
	a = m.M
	if F != 0 {
		goto w
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d = 0
	goto a
e:
	an = c + 16
	D = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = D
	*(*uint8)(unsafe.Add(a, uint32(c+8))) = uint8(D)
	u = c + -8
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a0 == D {
		goto y
	}
	Fn2318(m, c, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	if l == 0 {
		J = q
		goto f
	}
	I = q + -1
	if I != 0 {
		J = I
		goto f
	}
	i = 0
g:
	if l == 0 {
		goto h
	}
	if i != 0 {
		goto h
	}
	t = l
z:
	aE = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if aF&16 == 0 {
		goto A
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aH, 16880272)
	a = m.M
	d = aG
	goto a
f:
	K = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if K == 0 {
		goto B
	}
	L = 0
	aA = Fn2345(m, K)
	a = m.M
	if aA < L {
		d = L
		goto a
	}
	if J == 1 {
		i = 0
		goto g
	}
B:
	aB = *(*int32)(unsafe.Add(a, uint32(p+8)))
	i = aB
	goto g
h:
	N = 0
	O = base.B2i32(i == N)
	P = base.B2i32(l == N)
	if l != 0 {
		z = O
		A = P
		goto d
	}
	if i == 0 {
		z = O
		A = P
		goto d
	}
	aC = 0
	Q = *(*int32)(unsafe.Add(a, _consts[135]))
	n = Fn3310(m, 16931737)
	a = m.M
	if n != 0 {
		goto C
	}
	X = -1
D:
	if X < 0 {
		d = aC
		goto a
	}
	t = i
	goto z
C:
	x = 0
	aD = *(*int32)(unsafe.Add(a, _consts[136]))
	if Q != 0 {
		goto E
	}
	R = aD
F:
	S = 0
	r = Fn3700(m, n, R, 1, S, S)
	a = m.M
	if r != 0 {
		goto G
	}
	s = -1
b:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto i
	}
	Fn2323(m, n)
	a = m.M
i:
	X = s
	goto D
G:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		s = x
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if U != 0 {
		s = x
		goto b
	}
	Fn2323(m, r)
	a = m.M
	s = x
	goto b
E:
	R = Q
	goto F
A:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(aJ+80)))
	if Y != 0 {
		goto H
	}
	Z = 0
I:
	if Z == 0 {
		aL = 0
		aM = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, aM, 16928316)
		a = m.M
		d = aL
		goto a
	}
	aa = 0
	aN = Fn524(m, t, b+20, aa)
	a = m.M
	if aN == -1 {
		d = aa
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aO < 2 {
		goto J
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[137]))
	Fn4467(m, aQ, 16863129)
	a = m.M
	Fn519(m, b+20)
	a = m.M
	d = aP
	goto a
H:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = base.B2i32(aK != 0)
	goto I
J:
	f = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	ab = 0
	y = *(*int32)(unsafe.Add(a, uint32(f+84)))
	ac = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if y&4 == ab {
		af = ac
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+444)))
	aR = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	ae = aR + aS
	af = ac + ae<<2 + (ae+3)&-4 + 4
K:
	j = Fn4589(m, af, (int32(uint32(y)>>14)&1+base.B2i32(y&24 != ab))<<3)
	a = m.M
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = f
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ag + 1
L:
	Fn2386(m, j)
	a = m.M
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f+84))))
	if aT&4 == 0 {
		goto j
	}
	Fn2054(m, j, f)
	a = m.M
j:
	if j != 0 {
		C = 0
		c = j
		goto e
	}
	Fn519(m, b+20)
	a = m.M
	d = 0
	goto a
t:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	ah = 0
	B = *(*int32)(unsafe.Add(a, uint32(g+84)))
	ai = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if B&4 == ah {
		al = ai
		goto M
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+444)))
	aX = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	ak = aX + aY
	al = ai + ak<<2 + (ak+3)&-4 + 4
M:
	k = Fn4589(m, al, (int32(uint32(B)>>14)&1+base.B2i32(B&24 != ah))<<3)
	a = m.M
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = g
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
N:
	Fn2386(m, k)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	if aZ&4 == 0 {
		goto k
	}
	Fn2054(m, k, g)
	a = m.M
k:
	if k == 0 {
		goto x
	}
	C = 1
	c = k
	goto e
O:
	E = Fn9582(m, 128, 1)
	a = m.M
	if E == 0 {
		goto l
	}
	au = 8
	e = Fn9582(m, au, au)
	a = m.M
	if e == 0 {
		goto m
	}
	o = Fn9577(m, 16)
	a = m.M
	if o == 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int64)(unsafe.Add(a, uint32(e))) = -3766243637369397544
	*(*int64)(unsafe.Add(a, uint32(e+56))) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(e+48))) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(e+40))) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(e+32))) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(e+16))) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 7105036623409894663
	v = o
Q:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 48
	*(*int32)(unsafe.Add(a, uint32(an))) = v
	if v != 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto n
	}
	Fn2323(m, c)
	a = m.M
n:
	if C != 0 {
		goto R
	}
	Fn519(m, b+20)
	a = m.M
R:
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	a4 = Fn1228(m, a3)
	a = m.M
	d = a4
	goto a
y:
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+3836)))
	aq = ap + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	as = c + -4
	a1 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar | a1&3
	at = ao + 3824
	a2 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq))) = u
	goto O
l:
	v = 0
	goto Q
m:
	Fn9580(m, E)
	a = m.M
	goto l
P:
	Fn9580(m, e)
	a = m.M
	goto m
o:
	Fn519(m, b+20)
	a = m.M
	d = c
	goto a
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ba = Fn8789(m, v, a9, ax)
	a = m.M
	goto o
w:
	Fn5299(m, F)
	a = m.M
	goto o
}
func Fn7004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, bl, p, bm, aa, bn, ab, b, c, h, bo, ac, bp, bq, br, bs int32
	var bt, x, bu, y, bv, ad, z, bw, L, k, ae, af, ag, ah, N, ai int32
	var aj, ak, O, al, am, bx, q, an, d, by, A, bz, B, bA, ao, C int32
	var bB, P, l, ap, aq, ar, as, Q, at, au, av, R, aw, ax, bC, r int32
	var ay, i, az, aA, aB, bD, bE, aC, aD, j, D, aE, aF, aG, s, bF int32
	var E, aH, aI, aJ, aK, t, aL, aM, f, aN, aO, aP, aQ, bG, bH, F int32
	var bI, G, bJ, aR, H, bK, S, n, aS, aT, aU, aV, T, aW, aX, aY int32
	var U, aZ, a0, bL, u, a1, g, bM, I, bN, J, bO, a2, K, bP, V int32
	var o, a3, a4, a5, a6, W, a7, a8, a9, X, ba, bb, bQ, v, bc, w int32
	var bd, be, bR, Y, bf, bg, bh, bi, e, bj, bk int32
	Z = 0
	bl = m.G0
	p = bl - 16
	m.G0 = p
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(bm+88)))
	if aa == Z {
		ab = Z
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = bn
q:
	if ab != 0 {
		goto a
	}
	if l1 != 0 {
		goto r
	}
	b = 17038680
s:
	if l2 != 0 {
		goto t
	}
	c = 17038680
u:
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bo = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ac = 60
	bp = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+ac)))
	if bo != bq {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if br == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h+60)))
	if bs == 0 {
		goto a
	}
	if b&3 == 0 {
		k = b
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bt != 0 {
		goto w
	}
	an = b - b
x:
	d = Fn3308(m, b, an, 0, 16795051, 0)
	a = m.M
	if d == 0 {
		goto a
	}
	if c&3 == 0 {
		l = c
		goto d
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if by != 0 {
		goto y
	}
	ay = c - c
z:
	i = Fn3308(m, c, ay, 0, 16795051, 0)
	a = m.M
	if i != 0 {
		goto A
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	m.G0 = p + 16
	return
r:
	b = l1
	goto s
t:
	c = l2
	goto u
b:
	if e == 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto a
	}
	Fn2323(m, e)
	a = m.M
	goto a
v:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bG == 0 {
		goto a
	}
	if b&3 == 0 {
		n = b
		goto e
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bH != 0 {
		goto B
	}
	a1 = b - b
C:
	g = Fn3308(m, b, a1, 0, 16795051, 0)
	a = m.M
	if g == 0 {
		goto a
	}
	if c&3 == 0 {
		o = c
		goto f
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bM != 0 {
		goto D
	}
	bc = c - c
E:
	w = Fn3308(m, c, bc, 0, 16795051, 0)
	a = m.M
	if w != 0 {
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto a
	}
	Fn2323(m, g)
	a = m.M
	goto a
g:
	an = q - b
	goto x
c:
	ae = k + -5
	af = k + -4
G:
	ag = 4
	ah = ae + ag
	N = af + ag
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	aj = -2139062144
	if (16843008-ai|ai)&aj == aj {
		ae = ah
		af = N
		goto G
	}
	ak = ah
	O = N
H:
	al = 1
	am = ak + al
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bx != 0 {
		ak = am
		O = O + al
		goto H
	}
	q = am
	goto g
w:
	x = b + 1
	if x&3 == 0 {
		k = x
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bu == 0 {
		q = x
		goto g
	}
	y = b + 2
	if y&3 == 0 {
		k = y
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bv == 0 {
		q = y
		goto g
	}
	ad = 3
	z = b + ad
	if z&ad == 0 {
		k = z
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bw == 0 {
		q = z
		goto g
	}
	L = b + 4
	if L&3 != 0 {
		q = L
		goto g
	}
	k = L
	goto c
A:
	aB = 19619644
	bD = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if bD == 0 {
		f = aB
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h+60)))
	if bE == 0 {
		f = aB
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aC + 1
I:
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aD + 1
J:
	j = Fn2800(m, d, i)
	a = m.M
	if j != 0 {
		goto K
	}
	f = 0
h:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto m
	}
	Fn2323(m, i)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		e = f
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		e = f
		goto b
	}
	Fn2323(m, d)
	a = m.M
	e = f
	goto b
i:
	ay = r - c
	goto z
d:
	ap = l + -5
	aq = l + -4
L:
	ar = 4
	as = ap + ar
	Q = aq + ar
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	au = -2139062144
	if (16843008-at|at)&au == au {
		ap = as
		aq = Q
		goto L
	}
	av = as
	R = Q
M:
	aw = 1
	ax = av + aw
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bC != 0 {
		av = ax
		R = R + aw
		goto M
	}
	r = ax
	goto i
y:
	A = c + 1
	if A&3 == 0 {
		l = A
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bz == 0 {
		r = A
		goto i
	}
	B = c + 2
	if B&3 == 0 {
		l = B
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bA == 0 {
		r = B
		goto i
	}
	ao = 3
	C = c + ao
	if C&ao == 0 {
		l = C
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bB == 0 {
		r = C
		goto i
	}
	P = c + 4
	if P&3 != 0 {
		r = P
		goto i
	}
	l = P
	goto d
K:
	D = *(*int32)(unsafe.Add(a, uint32(h+60)))
	if D == 0 {
		goto l
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aF + 1
N:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aG + 1
O:
	s = Fn2800(m, D, j)
	a = m.M
	if s == 0 {
		t = aE
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h+48)))
	E = Fn903(m, bF, s)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto o
	}
	Fn2323(m, s)
	a = m.M
o:
	if E == 0 {
		t = aE
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	if aK != 0 {
		goto l
	}
	Fn2323(m, E)
	a = m.M
l:
	t = 19619644
n:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		f = t
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		f = t
		goto h
	}
	Fn2323(m, j)
	a = m.M
	f = t
	goto h
j:
	a1 = u - b
	goto C
e:
	aS = n + -5
	aT = n + -4
P:
	aU = 4
	aV = aS + aU
	T = aT + aU
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	aX = -2139062144
	if (16843008-aW|aW)&aX == aX {
		aS = aV
		aT = T
		goto P
	}
	aY = aV
	U = T
Q:
	aZ = 1
	a0 = aY + aZ
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bL != 0 {
		aY = a0
		U = U + aZ
		goto Q
	}
	u = a0
	goto j
B:
	F = b + 1
	if F&3 == 0 {
		n = F
		goto e
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bI == 0 {
		u = F
		goto j
	}
	G = b + 2
	if G&3 == 0 {
		n = G
		goto e
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bJ == 0 {
		u = G
		goto j
	}
	aR = 3
	H = b + aR
	if H&aR == 0 {
		n = H
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bK == 0 {
		u = H
		goto j
	}
	S = b + 4
	if S&3 != 0 {
		u = S
		goto j
	}
	n = S
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	bR = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	Y = Fn899(m, bR, p+8, 2, 0)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto p
	}
	Fn2323(m, w)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		e = Y
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		e = Y
		goto b
	}
	Fn2323(m, g)
	a = m.M
	e = Y
	goto b
k:
	bc = v - c
	goto E
f:
	a3 = o + -5
	a4 = o + -4
R:
	a5 = 4
	a6 = a3 + a5
	W = a4 + a5
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	a8 = -2139062144
	if (16843008-a7|a7)&a8 == a8 {
		a3 = a6
		a4 = W
		goto R
	}
	a9 = a6
	X = W
S:
	ba = 1
	bb = a9 + ba
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bQ != 0 {
		a9 = bb
		X = X + ba
		goto S
	}
	v = bb
	goto k
D:
	I = c + 1
	if I&3 == 0 {
		o = I
		goto f
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bN == 0 {
		v = I
		goto k
	}
	J = c + 2
	if J&3 == 0 {
		o = J
		goto f
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bO == 0 {
		v = J
		goto k
	}
	a2 = 3
	K = c + a2
	if K&a2 == 0 {
		o = K
		goto f
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bP == 0 {
		v = K
		goto k
	}
	V = c + 4
	if V&3 != 0 {
		v = V
		goto k
	}
	o = V
	goto f
}
func Fn7032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aS, A, v, d, e, aT, aU, ad, aV, aW, g, F, aX, aY, G, ae int32
	var af, c, H, f, ag, ah, ai, aj, ak, B, al, am, I, C, an, aZ int32
	var ao, a0, a1, w, a2, a3, ap, a4, a5, h, J, a6, a7, K, aq, ar int32
	var as, i, at, a8, a9, au, ba, bb, j, L, bc, bd, N, av, be, x int32
	var bf, bg, aw, bh, bi, k, O, bj, bk, P, ax, y, bl, bm, ay, bn int32
	var bo, l, Q, bp, bq, R, az, z, br, bs, aA, bt, bu, n, S, bv int32
	var bw, T, aB, U, aC, V, aD, bx, o, by, bz, aE, bA, bB, p, W int32
	var bC, bD, X, aF, q, aG, aH, bE, r, bF, bG, aI, bH, bI, s, Y int32
	var bJ, bK, Z, aJ, aa, aK, aL, bL, aM, t, bM, bN, aN, bO, bP, u int32
	var ab, bQ, bR, ac, aO, D, E, bS, aP, aQ, aR, b int32
	_ = be
	if !(1 <= l3) {
		return 0
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = l3
	v = aS
B:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	e = base.I32_extend8_s(d)
	if e < 0 {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aT) < uint32(d) {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aU-ad {
		g = ad
		goto g
	}
D:
	aV = Fn3247(m, l4, 1, d)
	a = m.M
	if 0 <= aV {
		goto E
	}
	ae = -1
F:
	if ae < 0 {
		goto b
	}
	D = 1
	E = -1
f:
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	aP = bS + D
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP
	aQ = A + E
	aR = 0
	if aR < aQ {
		A = aQ
		v = aP
		goto B
	}
	b = aR
a:
	return b
c:
	D = 2
	E = -2
	goto f
b:
	b = -4
	goto a
C:
	af = -2
	if A == 1 {
		b = af
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	H = (c + -48) & 255
	if 9 < uint32(H) {
		goto G
	}
	if uint32(A) < 4 {
		b = af
		goto a
	}
	f = 1
	if e == -128 {
		b = f
		goto a
	}
	if e == -1 {
		b = f
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if uint32((ag+1)&255) < 130 {
		b = f
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	if uint32((ah+-58)&255) < 246 {
		b = f
		goto a
	}
	ai = ah + -48
	aj = 127
	ak = ag + aj
	B = (e + aj) & 255
	if 3 < uint32(B) {
		goto H
	}
	al = 255
	am = 10
	I = ak&al*am + (B*am+H)*1260 + ai&al
	if 39419 < uint32(I) {
		b = f
		goto a
	}
	C = 17694244
I:
	an = C + 12
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(C+32))))
	if uint32(aZ) <= uint32(I&65535) {
		C = an
		goto I
	}
	ao = -4
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(C+20))))
	w = a0 + I - a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(a2) < uint32(w) {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < a3-ap {
		h = ap
		goto h
	}
J:
	a4 = Fn3247(m, l4, 1, w)
	a = m.M
	if 0 <= a4 {
		goto K
	}
	aq = -1
L:
	if aq < 0 {
		b = ao
		goto a
	}
	D = 4
	E = ao
	goto f
g:
	F = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aX + -1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(F+g<<2))) = d
	G = g
i:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = G + 1
	ae = 0
	goto F
E:
	aW = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = aW
	goto g
N:
	*(*uint16)(unsafe.Add(a, uint32(F+g<<1))) = uint16(d)
	G = g
	goto i
M:
	*(*uint8)(unsafe.Add(a, uint32(F+g))) = uint8(d)
	aY = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	G = aY
	goto i
G:
	be = base.B2i32(e != -95)
	if e != -95 {
		goto j
	}
	if c != 170 {
		goto j
	}
	x = 8212
	bf = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bf) < uint32(x) {
		goto O
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aw = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bg-aw {
		k = aw
		goto k
	}
O:
	bh = Fn3247(m, l4, 1, x)
	a = m.M
	if 0 <= bh {
		goto P
	}
	ax = -1
Q:
	if ax < 0 {
		goto b
	}
	goto c
H:
	if uint32(B) < 15 {
		b = f
		goto a
	}
	ar = 10
	as = 255
	i = (B*ar+H)*1260 + ak&as*ar + ai&as + -123464
	if 1114111 < uint32(i) {
		b = f
		goto a
	}
	at = -4
	a8 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(a8) < uint32(i) {
		goto R
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	au = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < a9-au {
		j = au
		goto l
	}
R:
	ba = Fn3247(m, l4, 1, i)
	a = m.M
	if 0 <= ba {
		goto S
	}
	av = -1
T:
	if av < 0 {
		b = at
		goto a
	}
	D = 4
	E = at
	goto f
h:
	J = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch a6 + -1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(J+h<<2))) = w
	K = h
m:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = K + 1
	aq = 0
	goto L
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	h = a5
	goto h
V:
	*(*uint16)(unsafe.Add(a, uint32(J+h<<1))) = uint16(w)
	K = h
	goto m
U:
	*(*uint8)(unsafe.Add(a, uint32(J+h))) = uint8(w)
	a7 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	K = a7
	goto m
l:
	L = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bc + -1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(L+j<<2))) = i
	N = j
n:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = N + 1
	av = 0
	goto T
S:
	bb = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	j = bb
	goto l
X:
	*(*uint16)(unsafe.Add(a, uint32(L+j<<1))) = uint16(i)
	N = j
	goto n
W:
	*(*uint8)(unsafe.Add(a, uint32(L+j))) = uint8(i)
	bd = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	N = bd
	goto n
j:
	if e != -88 {
		goto o
	}
	if c != 68 {
		goto o
	}
	y = 8213
	bl = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bl) < uint32(y) {
		goto Y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bm-ay {
		l = ay
		goto p
	}
Y:
	bn = Fn3247(m, l4, 1, y)
	a = m.M
	if 0 <= bn {
		goto Z
	}
	az = -1
aa:
	if 0 <= az {
		goto c
	}
	goto b
k:
	O = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bj + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(O+k<<2))) = x
	P = k
q:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = P + 1
	ax = 0
	goto Q
P:
	bi = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	k = bi
	goto k
ac:
	*(*uint16)(unsafe.Add(a, uint32(O+k<<1))) = uint16(x)
	P = k
	goto q
ab:
	*(*uint8)(unsafe.Add(a, uint32(O+k))) = uint8(x)
	bk = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	P = bk
	goto q
o:
	if e != -95 {
		goto r
	}
	if c != 164 {
		goto r
	}
	z = 183
	br = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(br) < uint32(z) {
		goto ad
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bs-aA {
		n = aA
		goto s
	}
ad:
	bt = Fn3247(m, l4, 1, z)
	a = m.M
	if 0 <= bt {
		goto ae
	}
	aB = -1
af:
	if 0 <= aB {
		goto c
	}
	goto b
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bp + -1 {
	case 0:
		goto ag
	case 1:
		goto ah
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(Q+l<<2))) = y
	R = l
t:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = R + 1
	az = 0
	goto aa
Z:
	bo = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	l = bo
	goto p
ah:
	*(*uint16)(unsafe.Add(a, uint32(Q+l<<1))) = uint16(y)
	R = l
	goto t
ag:
	*(*uint8)(unsafe.Add(a, uint32(Q+l))) = uint8(y)
	bq = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	R = bq
	goto t
r:
	U = d & 127 << 3
	aC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
	if aC == 0 {
		goto d
	}
	V = c ^ 128
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[139]))))
	if uint32(V) < uint32(aD) {
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[140]))))
	if uint32(bx) < uint32(V) {
		goto d
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(aC+(V-aD)<<1))))
	if o == 65534 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(by) < uint32(o) {
		goto ai
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bz-aE {
		p = aE
		goto u
	}
ai:
	bA = Fn3247(m, l4, 1, o)
	a = m.M
	if 0 <= bA {
		goto aj
	}
	aF = -1
ak:
	if 0 <= aF {
		goto c
	}
	goto b
s:
	S = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bv + -1 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(S+n<<2))) = z
	T = n
v:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = T + 1
	aB = 0
	goto af
ae:
	bu = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	n = bu
	goto s
am:
	*(*uint16)(unsafe.Add(a, uint32(S+n<<1))) = uint16(z)
	T = n
	goto v
al:
	*(*uint8)(unsafe.Add(a, uint32(S+n))) = uint8(z)
	bw = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	T = bw
	goto v
d:
	q = d << 3
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[141])))
	if aG == 0 {
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[142]))))
	if uint32(c) < uint32(aH) {
		goto e
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[143]))))
	if uint32(bE) < uint32(c) {
		goto e
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(aG+(c-aH)<<1))))
	if r == 65534 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bF) < uint32(r) {
		goto an
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bG-aI {
		s = aI
		goto w
	}
an:
	bH = Fn3247(m, l4, 1, r)
	a = m.M
	if 0 <= bH {
		goto ao
	}
	aJ = -1
ap:
	if 0 <= aJ {
		goto c
	}
	goto b
u:
	W = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bC + -1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(W+p<<2))) = o
	X = p
x:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = X + 1
	aF = 0
	goto ak
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	p = bB
	goto u
ar:
	*(*uint16)(unsafe.Add(a, uint32(W+p<<1))) = uint16(o)
	X = p
	goto x
aq:
	*(*uint8)(unsafe.Add(a, uint32(W+p))) = uint8(o)
	bD = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	X = bD
	goto x
e:
	aa = 1
	aK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[144])))
	if aK == 0 {
		b = aa
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[145]))))
	if uint32(c) < uint32(aL) {
		b = aa
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[146]))))
	if uint32(bL) < uint32(c) {
		b = aa
		goto a
	}
	aM = 1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(aK+(c-aL)<<(uint(aM)%32)))))
	if t == 65534 {
		b = aM
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bM) < uint32(t) {
		goto as
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bN-aN {
		u = aN
		goto y
	}
as:
	bO = Fn3247(m, l4, 1, t)
	a = m.M
	if 0 <= bO {
		goto at
	}
	aO = -1
au:
	if 0 <= aO {
		goto c
	}
	goto b
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bJ + -1 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(Y+s<<2))) = r
	Z = s
z:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = Z + 1
	aJ = 0
	goto ap
ao:
	bI = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	s = bI
	goto w
aw:
	*(*uint16)(unsafe.Add(a, uint32(Y+s<<1))) = uint16(r)
	Z = s
	goto z
av:
	*(*uint8)(unsafe.Add(a, uint32(Y+s))) = uint8(r)
	bK = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	Z = bK
	goto z
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bQ + -1 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ab+u<<2))) = t
	ac = u
A:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ac + 1
	aO = 0
	goto au
at:
	bP = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	u = bP
	goto y
ay:
	*(*uint16)(unsafe.Add(a, uint32(ab+u<<1))) = uint16(t)
	ac = u
	goto A
ax:
	*(*uint8)(unsafe.Add(a, uint32(ab+u))) = uint8(t)
	bR = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ac = bR
	goto A
}
func Fn7111(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, g, v, O, P, Q, b, w, c, x, n, y, z, A, e, p int32
	var q, h, i, o, B, C, d, D, r, E, s, F, G, R, H, t int32
	var I, S, T, u, U, V, W, X, j, k, Y, J, K, L, Z, l int32
	var f int64
	_, _ = P, V
	N = m.G0
	g = N - 256
	m.G0 = g
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v == 19619052 {
		goto c
	}
	O = Fn2866(m, v, 19619052)
	a = m.M
	if O != 0 {
		goto c
	}
	P = Fn4492(m)
	a = m.M
	b = 0
f:
	w = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	c = Fn2580(m, w, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	x = -1
	if c == 0 {
		l = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 18047808
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 16983223
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 18137488
	*(*int32)(unsafe.Add(a, uint32(c+28))) = n
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 16784146
	*(*int32)(unsafe.Add(a, uint32(c+20))) = n
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 18116128
	y = 12
	*(*int32)(unsafe.Add(a, uint32(c+y))) = 16980269
	z = b + 4
	A = 3
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	e = Fn2580(m, A, 40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+y))) = e
	if e == n {
		l = x
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3140
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 3141
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = f
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = 16840254
	q = b + 12
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(h+68))) = f
	*(*int32)(unsafe.Add(a, uint32(h+64))) = 3142
	*(*int64)(unsafe.Add(a, uint32(h+56))) = f
	*(*int32)(unsafe.Add(a, uint32(h+52))) = 3143
	*(*int64)(unsafe.Add(a, uint32(h+44))) = f
	*(*int32)(unsafe.Add(a, uint32(h+76))) = p
	*(*int32)(unsafe.Add(a, uint32(h+40))) = 16980269
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(i+116))) = p
	*(*int64)(unsafe.Add(a, uint32(i+108))) = f
	*(*int64)(unsafe.Add(a, uint32(i+96))) = f
	*(*int64)(unsafe.Add(a, uint32(i+84))) = f
	*(*int32)(unsafe.Add(a, uint32(i+104))) = 3144
	*(*int32)(unsafe.Add(a, uint32(i+92))) = 3145
	*(*int32)(unsafe.Add(a, uint32(i+80))) = 16938786
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	if o < 1 {
		goto d
	}
	B = o & 7
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(o) < 8 {
		E = 0
		goto g
	}
	d = C
	D = 0
h:
	*(*int32)(unsafe.Add(a, uint32(d+316))) = b
	*(*int32)(unsafe.Add(a, uint32(d+276))) = b
	*(*int32)(unsafe.Add(a, uint32(d+236))) = b
	*(*int32)(unsafe.Add(a, uint32(d+196))) = b
	*(*int32)(unsafe.Add(a, uint32(d+156))) = b
	*(*int32)(unsafe.Add(a, uint32(d+116))) = b
	*(*int32)(unsafe.Add(a, uint32(d+76))) = b
	*(*int32)(unsafe.Add(a, uint32(d+36))) = b
	r = D + 8
	if o&2147483640 != r {
		d = d + 320
		D = r
		goto h
	}
	if B == 0 {
		goto d
	}
	E = r
g:
	s = E*40 + C + 36
	F = B
i:
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	G = F + -1
	if G != 0 {
		s = s + 40
		F = G
		goto i
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1 <= R {
		goto j
	}
	l = 0
a:
	m.G0 = g + 256
	return l
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = Q
	goto f
j:
	H = 0
	t = H
	I = H
k:
	S = *(*int32)(unsafe.Add(a, uint32(b+8)))
	base.MemoryFill(m, g, int32(0), int32(256))
	T = 24432
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(T)
	*(*int32)(unsafe.Add(a, uint32(g))) = 1634557791
	u = S + t
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = Fn9535(m, g|6, U)
	a = m.M
	if u != 0 {
		goto l
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, X, 16840984)
	a = m.M
	k = W
e:
	Y = Fn5134(m, l0, g, k)
	a = m.M
	if k == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
b:
	if Y <= -1 {
		l = -1
		goto a
	}
	L = I + 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if L < Z {
		t = t + 12
		I = L
		goto k
	}
	l = 0
	goto a
l:
	j = Fn4588(m, 19576388)
	a = m.M
	if j == 0 {
		k = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(j+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 16850347
	*(*int32)(unsafe.Add(a, uint32(j+8))) = u
	k = j
	goto e
}
func Fn7139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, bm, s, bn, bo, bp, bq, B, C, l, br, bs, X, bt, bu, h int32
	var D, bv, bw, E, Y, Z, F, G, aa, ab, t, bx, by, bz, ac, e int32
	var bA, ad, H, bB, bC, n, ae, af, bD, bE, bF, ag, ah, I, bG, bH int32
	var o, ai, aj, bI, bJ, bK, ak, J, bL, p, al, am, bM, bN, bO, an int32
	var ao, u, q, ap, aq, i, K, ar, bP, bQ, v, L, bR, bS, j, bT int32
	var bU, N, bV, as, bW, bX, bY, f, c, at, au, av, bZ, b0, b1, aw int32
	var d, b2, b3, b4, b5, b6, b7, w, g, ax, ay, az, aA, aB, O, b8 int32
	var b9, aC, ca, cb, cc, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, cd int32
	var aN, aO, ce, cf, aP, aQ, aR, cg, aS, ch, ci, aT, aU, cj, aV, ck int32
	var aW, P, r, cl, cm, cn, x, co, aX, aY, aZ, a0, cp, Q, R, a1 int32
	var cq, y, a2, a3, cr, a4, k, cs, ct, a5, cu, a6, cv, a7, a8, a9 int32
	var S, T, ba, bb, bc, U, bd, cw, be, z, bf, bg, cx, cy, bh, V int32
	var bi, W, bj, bk, bl, b int32
	_, _, _, _, _ = bF, bK, bO, bY, cy
	A = 0
	bm = m.G0
	s = bm - 16
	m.G0 = s
	if A < l3 {
		B = l3
		C = 16912240
		goto f
	}
	switch l3 + 4 {
	case 0:
		goto g
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		b = A
		goto a
	default:
	}
	bo = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn4467(m, bo, 16838346)
	a = m.M
	b = -1
a:
	m.G0 = s + 16
	return b
f:
	if l2 != 3 {
		goto h
	}
	l = 65533
	br = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if uint32(br) < uint32(l) {
		goto A
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	X = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if 0 < bs-X {
		h = X
		goto i
	}
A:
	bt = Fn3247(m, l1+16, 1, l)
	a = m.M
	if 0 <= bt {
		goto B
	}
	Y = -1
C:
	if 0 <= Y {
		goto h
	}
	b = -1
	goto a
z:
	bp = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = bp - bq
	C = 16912267
	goto f
g:
	b = -1
	goto a
y:
	bn = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn4467(m, bn, 16838483)
	a = m.M
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2&-2 != 2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z + B
	b = A
	goto a
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	switch bv + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+h<<2))) = l
	E = h
j:
	*(*int32)(unsafe.Add(a, uint32(l1+36))) = E + 1
	Y = 0
	goto C
B:
	bu = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	h = bu
	goto i
F:
	*(*uint16)(unsafe.Add(a, uint32(D+h<<1))) = uint16(l)
	E = h
	goto j
E:
	*(*uint8)(unsafe.Add(a, uint32(D+h))) = uint8(l)
	bw = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	E = bw
	goto j
D:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	G = Z - F
	aa = G + B
	ab = l1 + 12
	t = *(*int32)(unsafe.Add(a, uint32(ab)))
	if t != 0 {
		goto G
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bz = m.G0
	ac = 32
	e = bz - ac
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aa
	*(*int32)(unsafe.Add(a, uint32(e+20))) = C
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = by - F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	bA = *(*int32)(unsafe.Add(a, _consts[147]))
	ad = Fn909(m, bA, 16811068, e)
	a = m.M
	m.G0 = e + ac
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad
	if ad == 0 {
		b = -1
		goto a
	}
H:
	K = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if l2 != 1 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ar+87))))
	if bP&64 == 0 {
		goto J
	}
	Fn4462(m, ar, K)
	a = m.M
K:
	b = -1
	goto a
G:
	H = -1
	bB = 0
	bC = m.G0
	n = bC - 16
	m.G0 = n
	ae = *(*int32)(unsafe.Add(a, uint32(t+4)))
	af = *(*int32)(unsafe.Add(a, _consts[148]))
	if ae == af {
		goto k
	}
	bD = Fn2866(m, ae, af)
	a = m.M
	if bD != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 16839458
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	bE = *(*int32)(unsafe.Add(a, _consts[9]))
	bF = Fn4454(m, bE, 16954339, n)
	a = m.M
	ag = -1
L:
	m.G0 = n + 16
	if ag != 0 {
		b = H
		goto a
	}
	ah = l1 + 12
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	bG = 0
	bH = m.G0
	o = bH - 16
	m.G0 = o
	ai = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aj = *(*int32)(unsafe.Add(a, _consts[148]))
	if ai == aj {
		goto l
	}
	bI = Fn2866(m, ai, aj)
	a = m.M
	if bI != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 16839458
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	bJ = *(*int32)(unsafe.Add(a, _consts[9]))
	bK = Fn4454(m, bJ, 16954339, o)
	a = m.M
	ak = -1
M:
	m.G0 = o + 16
	if ak != 0 {
		b = H
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(ah)))
	bL = m.G0
	p = bL - 16
	m.G0 = p
	al = *(*int32)(unsafe.Add(a, uint32(J+4)))
	am = *(*int32)(unsafe.Add(a, _consts[148]))
	if al == am {
		goto m
	}
	bM = Fn2866(m, al, am)
	a = m.M
	if bM != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 16839458
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = J
	bN = *(*int32)(unsafe.Add(a, _consts[9]))
	bO = Fn4454(m, bN, 16954339, p)
	a = m.M
	i = -1
b:
	m.G0 = p + 16
	if i != 0 {
		b = H
		goto a
	}
	goto H
k:
	*(*int32)(unsafe.Add(a, uint32(t+44))) = G
	ag = bB
	goto L
l:
	*(*int32)(unsafe.Add(a, uint32(I+48))) = aa
	ak = bG
	goto M
m:
	an = Fn3310(m, C)
	a = m.M
	if an == 0 {
		i = -1
		goto b
	}
	ao = J + 52
	u = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	q = 0
	if u == q {
		i = q
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		i = q
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		i = q
		goto b
	}
	Fn2323(m, u)
	a = m.M
	i = q
	goto b
I:
	v = -1
	L = Fn3380(m, l2, 0)
	a = m.M
	if L == 0 {
		b = v
		goto a
	}
	bR = 0
	bS = m.G0
	j = bS - 16
	m.G0 = j
	bT = *(*int32)(unsafe.Add(a, _consts[12]))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[149])))
	if L != 0 {
		goto N
	}
	N = 16795051
O:
	bV = Fn2030(m, bU, N, j+12)
	a = m.M
	if bV < 0 {
		f = bR
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if as != 0 {
		f = as
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[41]))
	bY = Fn4454(m, bX, 17023042, j)
	a = m.M
	f = bW
n:
	m.G0 = j + 16
	if f == 0 {
		b = v
		goto a
	}
	c = Fn903(m, f, K)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto o
	}
	Fn2323(m, f)
	a = m.M
o:
	if c == 0 {
		b = v
		goto a
	}
	av = 4
	bZ = *(*int32)(unsafe.Add(a, uint32(c+av)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+87))))
	if b0&av == 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if b1 != 2 {
		goto d
	}
	aw = 16
	d = *(*int32)(unsafe.Add(a, uint32(c+aw)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2+87))))
	if b3&aw == 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+87))))
	if b6&1 != 0 {
		goto P
	}
d:
	b7 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, b7, 16901281)
	a = m.M
p:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		b = v
		goto a
	}
	V = -1
	bi = bh + V
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi == 0 {
		bl = V
		goto q
	}
	b = V
	goto a
J:
	bQ = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bQ, 16912834)
	a = m.M
	goto K
N:
	N = L
	goto O
q:
	Fn2323(m, c)
	a = m.M
	b = bl
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bc
	W = 0
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		b = W
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		b = W
		goto a
	}
	bl = W
	goto q
P:
	w = l1 + 16
	g = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if g != 0 {
		goto R
	}
	P = 0
r:
	if P < 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if r != 0 {
		goto S
	}
	Fn4503(m, 16937622, 714)
	a = m.M
s:
	a4 = -1
T:
	k = a4
t:
	if k < 0 {
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ct = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = k
	ba = cs
	bb = ct
V:
	bc = bb + T
	if uint32(bc) <= uint32(ba) {
		goto Q
	}
	U = T
u:
	bd = 0
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	be = cw + 88
	z = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bd
	if z == bd {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto e
	}
	Fn2323(m, z)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	cx = *(*int32)(unsafe.Add(a, _consts[19]))
	cy = Fn4454(m, cx, 16821597, s)
	a = m.M
	goto p
R:
	ax = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if ax&64 != 0 {
		O = 127
		goto W
	}
	ay = 2
	az = int32(uint32(ax)>>(uint(ay)%32)) & 7
	if az == ay {
		goto X
	}
	aA = 1114111
Y:
	if az == 1 {
		goto Z
	}
	aB = aA
aa:
	O = aB
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if uint32(b8) < uint32(O) {
		goto ab
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if g <= b9-aC {
		aT = aC
		goto v
	}
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	if ca != 0 {
		goto w
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1+48))))
	if cb != 0 {
		goto w
	}
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(l1+49))) = uint8(cc)
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	aE = d + 16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF&64 != 0 {
		aK = 127
		goto ad
	}
	aG = 2
	aH = int32(uint32(aF)>>(uint(aG)%32)) & 7
	if aH == aG {
		goto ae
	}
	aI = 1114111
af:
	if aH == 1 {
		goto ag
	}
	aJ = aI
ah:
	aK = aJ
ad:
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aL&32 == 0 {
		goto ai
	}
	if aL&64 != 0 {
		goto aj
	}
	aM = 28
ak:
	aN = d + aM
al:
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = aN
	aO = 0
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1+49))))
	if ce != 0 {
		aP = aO
		aQ = aO
		goto am
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aP = int32(uint32(cf)>>2) & 7
	aQ = g
am:
	*(*int32)(unsafe.Add(a, uint32(l1+32))) = aQ
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = aP
	aR = l1 + 36
	cg = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cg + g
	P = 0
	goto r
X:
	aA = 65535
	goto Y
Z:
	aB = 255
	goto aa
x:
	P = aW
	goto r
v:
	aU = 0
	cj = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn3299(m, cj, aT, d, aU, g)
	a = m.M
	aV = l1 + 36
	ck = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ck + g
	aW = aU
	goto x
w:
	aS = -1
	ch = Fn3247(m, w, g, O)
	a = m.M
	if ch == aS {
		aW = aS
		goto x
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	aT = ci
	goto v
ae:
	aI = 65535
	goto af
ag:
	aJ = 255
	goto ah
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aN = cd
	goto al
aj:
	aM = 20
	goto ak
U:
	a5 = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = *(*int32)(unsafe.Add(a, uint32(cu+88)))
	if a6 == a5 {
		a7 = a5
		goto an
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	a7 = cv
an:
	if a7 != 0 {
		U = k
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = a8 - a9 + k
	if S < 0 {
		U = S
		goto u
	}
	T = S
	ba = a8
	bb = a9
	goto V
S:
	cl = *(*int32)(unsafe.Add(a, uint32(r+4)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl+87))))
	if cm&1 == 0 {
		cn = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, cn, 16928100)
		a = m.M
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if !(15 < uint32(x)) {
		co = *(*int32)(unsafe.Add(a, uint32(r+12)))
		k = co * (1 - x&3)
		goto t
	}
	aX = 3
	aY = int32(uint32(x) >> (uint(aX) % 32))
	aZ = x & aX
	a0 = aY<<2 + r
	cp = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	Q = cp
	R = a0 + 4
	a1 = aY + -1
ao:
	if 3 < uint32(Q) {
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(R)))
	y = cq | Q<<30
	a2 = a1 + -1
	if 0 < a2 {
		Q = y
		R = R + -4
		a1 = a2
		goto ao
	}
	if y < 0 {
		goto ap
	}
	k = y * (1 - aZ)
	goto t
c:
	cr = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4467(m, cr, 16800745)
	a = m.M
	goto s
ap:
	if uint32(aZ) < 2 {
		goto c
	}
	a3 = -2147483648
	if y == a3 {
		a4 = a3
		goto T
	}
	goto c
	goto c
}
func Fn7327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, aa, b, ab, w, e, r, ac, x, y, i, z, A, j, B, C int32
	var D, s, t, E, F, G, f, u, H, k, I, ad, ae, g, d, J int32
	var K, af, h, L, c, l, N, ag, ah, ai, O, aj, P, Q, n, R int32
	var S, o, T, U, V, ak, p, W, X, q, Y, Z, al, am, an, ao int32
	v = 0
	aa = m.G0
	b = aa - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	if uint32(l2+-1) < 3 {
		goto n
	}
	ab = Fn4626(m, 16782473, l2, 1, 3)
	a = m.M
	if ab == 0 {
		goto a
	}
n:
	if l2 < 2 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, _consts[135]))
	e = Fn3310(m, 16999617)
	a = m.M
	if e != 0 {
		goto p
	}
	D = -1
q:
	if D < 0 {
		goto a
	}
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	t = 0
	switch l2 + -2 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		g = t
		d = t
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
t:
	if d == 0 {
		h = g
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		h = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = af
f:
	if h == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	N = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if -1 < N {
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c+87))))
	if ag&64 == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4475(m, ah, b+12, b+8, b+4)
	a = m.M
i:
	X = l0 + 8
	q = *(*int32)(unsafe.Add(a, uint32(X)))
	if q == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto c
	}
	Fn2323(m, q)
	a = m.M
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4452(m, ao, al, am, an)
	a = m.M
a:
	m.G0 = b + 16
	return 0
p:
	r = 0
	ac = *(*int32)(unsafe.Add(a, _consts[136]))
	if w != 0 {
		goto u
	}
	x = ac
v:
	y = 0
	i = Fn3700(m, e, x, 1, y, y)
	a = m.M
	if i != 0 {
		goto w
	}
	j = -1
d:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto j
	}
	Fn2323(m, e)
	a = m.M
j:
	D = j
	goto q
w:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		j = r
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		j = r
		goto d
	}
	Fn2323(m, i)
	a = m.M
	j = r
	goto d
u:
	x = w
	goto v
k:
	if u != 19619644 {
		k = u
		goto x
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	k = H
x:
	if f != 19619644 {
		goto y
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	g = I
	d = k
	goto b
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	f = 0
	u = G
	goto k
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	f = F
	u = E
	goto k
y:
	if f == 0 {
		g = t
		d = k
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ad == 19851308 {
		g = f
		d = k
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, ae, 16873114)
	a = m.M
	goto a
h:
	if N&1073741824 != 0 {
		goto z
	}
	O = 16807108
A:
	aj = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, aj, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto a
	}
	Fn2323(m, o)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = V + 1
C:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if p == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	goto i
z:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ai == 0 {
		goto B
	}
	O = 16888033
	goto A
}
func Fn7495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, aE, b, aF, aG, j, aH, O, aI, aJ, aK, P, E, aL, c, Q int32
	var aM, aN, d, R, S, T, U, e, aO, aP, aQ, aR, k, aS, aT, aU int32
	var aV, V, aW, aX, aY, aZ, a0, a1, l, W, X, a2, n, a3, a4, a5 int32
	var a6, Y, a7, a8, a9, ba, bb, bc, t, Z, aa, ab, bd, o, be, bf int32
	var bg, bh, ac, bi, bj, bk, bl, bm, bn, v, ad, ae, F, G, H, af int32
	var bo, u, bp, w, x, bq, br, ag, f, ah, I, ai, aj, ak, y, bs int32
	var bt, J, al, am, an, ao, ap, aq, K, ar, bu, as, bv, L, at, p int32
	var q, g, r, au, av, z, A, B, aw, ax, h, i, ay, az, s, bw int32
	var C, aA, aB, D, aC, aD int32
	var bx, by, bz, bA, bB, bC, bD int64
	N = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	bx = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	aG = Fn7433(m, l1, b+24)
	a = m.M
	if aG == N {
		s = N
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b+92))) = O
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if aI != 47 {
		E = O
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aJ != 47 {
		E = 1
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aK == 47 {
		goto p
	}
	P = 2
q:
	E = P
f:
	*(*int32)(unsafe.Add(a, uint32(b+88))) = E
	aL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = Fn3305(m, j, aL)
	a = m.M
	if c != 0 {
		goto r
	}
	s = 0
a:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2582(m, bw)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		goto c
	}
	Fn2323(m, C)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aD
	if aD != 0 {
		goto d
	}
	Fn2323(m, D)
	a = m.M
d:
	m.G0 = b + 96
	return s
p:
	P = 1
	goto q
r:
	Q = 0
	aM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = Fn3305(m, j+aM<<2, aN)
	a = m.M
	if d != 0 {
		goto s
	}
	R = 0
	p = R
	q = Q
	g = c
	r = R
b:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	if r == 0 {
		h = p
		i = q
		goto e
	}
	z = p
	A = q
	B = r
t:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aw {
		h = z
		i = A
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ax
	if ax != 0 {
		h = z
		i = A
		goto e
	}
	Fn2323(m, B)
	a = m.M
	h = z
	i = A
e:
	if h == 0 {
		s = i
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		s = i
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		s = i
		goto a
	}
	Fn2323(m, h)
	a = m.M
	s = i
	goto a
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	T = 2
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = Fn3305(m, j+S<<(uint(T)%32)+U<<(uint(T)%32), aH-(S+U))
	a = m.M
	if e == 0 {
		p = 0
		q = Q
		g = c
		r = d
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+87))))
	if aQ&8 != 0 {
		goto u
	}
	F = e
	G = c
	H = d
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	af = 3
	bo = m.G0
	u = bo - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b
	bp = 0
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[158])))
	if x == bp {
		goto w
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[158]))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[159]))) = br + -1
	Fn2386(m, x)
	a = m.M
	f = x
x:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	ah = af
	I = f + 16
	ai = 0
y:
	aj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aj + 4
	ak = 1
	y = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ai&ak != 0 {
		J = ak
		goto z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+85))))
	J = int32(uint32(bt&64) >> 6)
z:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al + 1
A:
	*(*int32)(unsafe.Add(a, uint32(I))) = y
	am = ah + -1
	if am != 0 {
		ah = am
		I = I + 4
		ai = J
		goto y
	}
	if J == 0 {
		L = f
		goto h
	}
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+3836)))
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	K = f + -8
	*(*int32)(unsafe.Add(a, uint32(aq))) = K
	ar = f + -4
	bu = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | bu&3
	as = an + 3824
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bv + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = K
	L = f
h:
	m.G0 = u + 16
	p = F
	q = L
	g = G
	r = H
	goto b
B:
	at = 0
	p = at
	q = at
	g = l
	r = t
	goto b
u:
	aR = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	if aS == aR {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	aV = Fn3356(m, c, aT, aU)
	a = m.M
	l = aV
i:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	if l != 0 {
		goto D
	}
	z = e
	A = 0
	B = d
	goto t
C:
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	if V != 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
		aX = Fn3357(m, c, V, aW)
		a = m.M
		l = aX
		goto i
	}
	aY = Fn5310(m, k)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+76)))
	a0 = Fn3358(m, aZ)
	a = m.M
	a1 = Fn3354(m, c, a0, 0)
	a = m.M
	l = a1
	goto i
D:
	a2 = 0
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	if a3 == a2 {
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
	a6 = Fn3356(m, d, a4, a5)
	a = m.M
	t = a6
k:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto l
	}
	Fn2323(m, d)
	a = m.M
l:
	if t != 0 {
		goto F
	}
	ab = 0
	p = e
	q = ab
	g = l
	r = ab
	goto b
E:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	if Y != 0 {
		a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
		a8 = Fn3357(m, d, Y, a7)
		a = m.M
		t = a8
		goto k
	}
	a9 = Fn5310(m, n)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(a9+76)))
	bb = Fn3358(m, ba)
	a = m.M
	bc = Fn3354(m, d, bb, 0)
	a = m.M
	t = bc
	goto k
F:
	bd = 0
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	be = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	if be == bd {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[70])))
	bg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	bh = Fn3356(m, e, bf, bg)
	a = m.M
	v = bh
m:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto n
	}
	Fn2323(m, e)
	a = m.M
n:
	if v == 0 {
		goto B
	}
	F = v
	G = l
	H = t
	goto v
G:
	ac = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	if ac != 0 {
		bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
		bj = Fn3357(m, e, ac, bi)
		a = m.M
		v = bj
		goto m
	}
	bk = Fn5310(m, o)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(bk+76)))
	bm = Fn3358(m, bl)
	a = m.M
	bn = Fn3354(m, e, bm, 0)
	a = m.M
	v = bn
	goto m
o:
	L = 0
	goto h
w:
	ag = Fn4590(m, 19637168, af)
	a = m.M
	if ag != 0 {
		f = ag
		goto x
	}
	goto o
	goto o
}
func Fn7692(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, b, aK, C, aL, aM, aN, G, aO, aP, aQ, aR, aS, aT, aU, H int32
	var aV, i, I, aW, aX, J, aY, aZ, K, L, N, O, P, Q, R, a0 int32
	var j, S, a1, a2, T, U, V, a3, k, W, a4, a5, X, c, Y, h int32
	var r, v, a6, D, a7, a8, Z, s, w, a9, aa, ab, ac, ad, ae, l int32
	var af, ag, ba, ah, ai, aj, bb, ak, bc, x, e, al, am, an, bd, n int32
	var ao, be, bf, E, ap, aq, d, bg, ar, o, t, y, bh, F, bi, bj int32
	var as, u, z, bk, at, au, av, aw, ax, p, ay, az, bl, aA, aB, aC int32
	var bm, aD, bn, A, f, aE, aF, bo, q, aG, bp, bq, B, aH, aI, g int32
	aJ = m.G0
	b = aJ - 128
	m.G0 = b
	aK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	G = aL<<8 | aM<<16 | aN
	if G == 0 {
		goto j
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	*(*int32)(unsafe.Add(a, uint32(b+124))) = G
	*(*int32)(unsafe.Add(a, uint32(b+120))) = aU
	H = b + 96
	*(*int32)(unsafe.Add(a, uint32(b+116))) = aT
	*(*int32)(unsafe.Add(a, uint32(b+112))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aO | aP<<8
	aV = m.G0
	i = aV - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	I = i + 12
	Fn3245(m, I)
	a = m.M
	aW = Fn3325(m, I, 17016672, H)
	a = m.M
	if -1 < aW {
		goto k
	}
	Fn3249(m, i+12)
	a = m.M
	J = 0
l:
	m.G0 = i + 48
	c = J
f:
	if c != 0 {
		goto m
	}
	g = 0
a:
	m.G0 = b + 128
	return g
j:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	K = aY<<8 | aZ
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	if Q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+88))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+84))) = L
	*(*int32)(unsafe.Add(a, uint32(b+80))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	R = b + 64
	a0 = m.G0
	j = a0 - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
	S = j + 12
	Fn3245(m, S)
	a = m.M
	a1 = Fn3325(m, S, 17016645, R)
	a = m.M
	if -1 < a1 {
		goto o
	}
	Fn3249(m, j+12)
	a = m.M
	T = 0
p:
	m.G0 = j + 48
	c = T
	goto f
k:
	aX = Fn3264(m, i+12)
	a = m.M
	J = aX
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = L
	U = 48
	*(*int32)(unsafe.Add(a, uint32(b+U))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	V = b + 32
	a3 = m.G0
	k = a3 - U
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = V
	W = k + 12
	Fn3245(m, W)
	a = m.M
	a4 = Fn3325(m, W, 17016622, V)
	a = m.M
	if -1 < a4 {
		goto q
	}
	Fn3249(m, k+12)
	a = m.M
	X = 0
r:
	m.G0 = k + 48
	c = X
	goto f
o:
	a2 = Fn3264(m, j+12)
	a = m.M
	T = a2
	goto p
q:
	a5 = Fn3264(m, k+12)
	a = m.M
	X = a5
	goto r
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	if Y == 0 {
		d = c
		goto s
	}
	h = 0
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = r + -1
	if v < r {
		goto t
	}
	a6 = Fn3457(m, c)
	a = m.M
	e = a6
b:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	if e == 0 {
		g = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	an = b + 16
	bd = m.G0
	n = bd - 48
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = an
	ao = n + 12
	Fn3245(m, ao)
	a = m.M
	be = Fn3325(m, ao, 17015694, an)
	a = m.M
	if -1 < be {
		goto u
	}
	Fn3249(m, n+12)
	a = m.M
	E = 0
v:
	m.G0 = n + 48
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto h
	}
	Fn2323(m, e)
	a = m.M
h:
	if E == 0 {
		g = h
		goto a
	}
	d = E
s:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if bg != 0 {
		goto w
	}
	g = d
	goto a
t:
	if v < r {
		goto x
	}
	D = r
y:
	if !(-1 < D) {
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[19]))
		Fn4467(m, a8, 16906276)
		a = m.M
		e = a7
		goto b
	}
	Z = 19697544
	if v < h {
		x = Z
		goto d
	}
	if r <= h {
		x = Z
		goto d
	}
	s = D - h
	w = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if w&64 == 0 {
		goto z
	}
	if w&32 == 0 {
		goto A
	}
	aa = c + 20
B:
	ab = aa + h
	if s != 1 {
		goto C
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	ad = ac & 255
	if ac < 0 {
		goto D
	}
	ae = ad*24 + 19724404
E:
	e = ae
	goto b
x:
	D = v
	goto y
d:
	e = x
	goto b
z:
	ai = c + 28
	aj = int32(uint32(w)>>2) & 7
	if w&32 != 0 {
		ak = ai
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = bb
F:
	bc = Fn3316(m, aj, ak+aj*h, s)
	a = m.M
	x = bc
	goto d
A:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aa = a9
	goto B
C:
	l = Fn3297(m, s, 127)
	a = m.M
	if l != 0 {
		goto G
	}
	e = 0
	goto b
D:
	ae = ad<<5 + 19723380
	goto E
G:
	af = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if af&32 == 0 {
		goto H
	}
	if af&64 != 0 {
		goto I
	}
	ag = 28
J:
	ah = l + ag
K:
	if s == 0 {
		x = l
		goto d
	}
	base.MemoryCopy(m, ah, ab, s)
	e = l
	goto b
H:
	ba = *(*int32)(unsafe.Add(a, uint32(l+28)))
	ah = ba
	goto K
I:
	ag = 20
	goto J
u:
	bf = Fn3264(m, n+12)
	a = m.M
	E = bf
	goto v
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ar == 19619644 {
		g = d
		goto a
	}
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(d+8)))
	y = t + -1
	if y < t {
		goto L
	}
	bh = Fn3457(m, d)
	a = m.M
	f = bh
c:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto i
	}
	Fn2323(m, d)
	a = m.M
i:
	if f == 0 {
		g = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	bo = m.G0
	q = bo - 48
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b
	aG = q + 12
	Fn3245(m, aG)
	a = m.M
	bp = Fn3325(m, aG, 17017657, b)
	a = m.M
	if -1 < bp {
		goto M
	}
	Fn3249(m, q+12)
	a = m.M
	B = 0
N:
	m.G0 = q + 48
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		g = B
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		g = B
		goto a
	}
	Fn2323(m, f)
	a = m.M
	g = B
	goto a
L:
	if y < t {
		goto O
	}
	F = t
P:
	if !(-1 < F) {
		bi = 0
		bj = *(*int32)(unsafe.Add(a, _consts[19]))
		Fn4467(m, bj, 16906276)
		a = m.M
		f = bi
		goto c
	}
	as = 19697544
	if y < o {
		A = as
		goto e
	}
	if t <= o {
		A = as
		goto e
	}
	u = F - o
	z = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if z&64 == 0 {
		goto Q
	}
	if z&32 == 0 {
		goto R
	}
	at = d + 20
S:
	au = at + o
	if u != 1 {
		goto T
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	aw = av & 255
	if av < 0 {
		goto U
	}
	ax = aw*24 + 19724404
V:
	f = ax
	goto c
O:
	F = y
	goto P
e:
	f = A
	goto c
Q:
	aB = d + 28
	aC = int32(uint32(z)>>2) & 7
	if z&32 != 0 {
		aD = aB
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = bm
W:
	bn = Fn3316(m, aC, aD+aC*o, u)
	a = m.M
	A = bn
	goto e
R:
	bk = *(*int32)(unsafe.Add(a, uint32(d+28)))
	at = bk
	goto S
T:
	p = Fn3297(m, u, 127)
	a = m.M
	if p != 0 {
		goto X
	}
	f = 0
	goto c
U:
	ax = aw<<5 + 19723380
	goto V
X:
	ay = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if ay&32 == 0 {
		goto Y
	}
	if ay&64 != 0 {
		goto Z
	}
	az = 28
aa:
	aA = p + az
ab:
	if u == 0 {
		A = p
		goto e
	}
	base.MemoryCopy(m, aA, au, u)
	f = p
	goto c
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(p+28)))
	aA = bl
	goto ab
Z:
	az = 20
	goto aa
M:
	bq = Fn3264(m, q+12)
	a = m.M
	B = bq
	goto N
}
func Fn8090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, b, e, aK, aL, N, O, f, P, Q, R, S, T, t, i, U int32
	var V, W, aM, g, h, aN, aO, X, u, Y, aP, Z, aQ, aa, aR, v int32
	var j, ab, w, ac, aS, ad, aT, ae, aU, x, k, af, y, ag, aV, ah int32
	var aW, ai, aX, z, l, aj, A, ak, aY, al, aZ, am, a0, B, n, an int32
	var C, ao, a1, ap, a2, aq, a3, D, o, ar, E, as, a4, at, a5, au int32
	var a6, F, p, av, G, aw, a7, ax, a8, ay, a9, H, q, az, I, aA int32
	var ba, aB, bb, aC, bc, J, r, aD, K, aE, bd, aF, be, aG, bf, L int32
	var d, bg, s, aH, aI, c int32
	aJ = m.G0
	b = aJ - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e != 0 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aL < 1 {
		goto q
	}
	N = 16930704
r:
	Fn4467(m, aK, N)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	return c
p:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = Fn920(m, 19724220, b+12, -2147483647, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if f != 0 {
		goto t
	}
	c = -1
	goto a
q:
	N = 16798682
	goto r
t:
	R = Fn2345(m, f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	switch R + 1 {
	case 0:
		c = R
		goto a
	default:
	case 2:
		goto u
	}
	c = 0
	goto a
u:
	t = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 0
	W = Fn4108(m, l1, l2, 16847034)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = W
	if W == 0 {
		c = -1
		goto a
	}
	aM = Fn2340(m, l1, 19717060, b+8)
	a = m.M
	if aM < 0 {
		c = -1
		goto a
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == g {
		c = g
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if aO&16 == 0 {
		goto f
	}
	X = 16873669
	u = 0
	Y = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if Y&64 == u {
		v = u
		goto g
	}
	aP = Fn9540(m, X)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aP != Z {
		v = u
		goto g
	}
	if Y&32 == 0 {
		goto v
	}
	aa = h + 20
w:
	aR = Fn9530(m, aa, X, Z)
	a = m.M
	v = base.B2i32(aR == 0)
g:
	if v == 0 {
		goto x
	}
	d = 19007072
b:
	bg = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = bg
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 0 {
		c = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		c = g
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		c = g
		goto a
	}
	Fn2323(m, s)
	a = m.M
	c = g
	goto a
x:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = 16983268
	w = 0
	ac = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if ac&64 == w {
		x = w
		goto h
	}
	aS = Fn9540(m, ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aS != ad {
		x = w
		goto h
	}
	if ac&32 == 0 {
		goto y
	}
	ae = j + 20
z:
	aU = Fn9530(m, ae, ab, ad)
	a = m.M
	x = base.B2i32(aU == 0)
h:
	if x == 0 {
		goto A
	}
	d = 19007080
	goto b
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aa = aQ
	goto w
A:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = 16980459
	y = 0
	ag = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if ag&64 == y {
		z = y
		goto i
	}
	aV = Fn9540(m, af)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aV != ah {
		z = y
		goto i
	}
	if ag&32 == 0 {
		goto B
	}
	ai = k + 20
C:
	aX = Fn9530(m, ai, af, ah)
	a = m.M
	z = base.B2i32(aX == 0)
i:
	if z == 0 {
		goto D
	}
	d = 19007088
	goto b
y:
	aT = *(*int32)(unsafe.Add(a, uint32(j+28)))
	ae = aT
	goto z
D:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = 16913589
	A = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if ak&64 == A {
		B = A
		goto j
	}
	aY = Fn9540(m, aj)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aY != al {
		B = A
		goto j
	}
	if ak&32 == 0 {
		goto E
	}
	am = l + 20
F:
	a0 = Fn9530(m, am, aj, al)
	a = m.M
	B = base.B2i32(a0 == 0)
j:
	if B == 0 {
		goto G
	}
	d = 19007096
	goto b
B:
	aW = *(*int32)(unsafe.Add(a, uint32(k+28)))
	ai = aW
	goto C
G:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = 16905265
	C = 0
	ao = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if ao&64 == C {
		D = C
		goto k
	}
	a1 = Fn9540(m, an)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a1 != ap {
		D = C
		goto k
	}
	if ao&32 == 0 {
		goto H
	}
	aq = n + 20
I:
	a3 = Fn9530(m, aq, an, ap)
	a = m.M
	D = base.B2i32(a3 == 0)
k:
	if D == 0 {
		goto J
	}
	d = 19007104
	goto b
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(l+28)))
	am = aZ
	goto F
J:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ar = 16981049
	E = 0
	as = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if as&64 == E {
		F = E
		goto l
	}
	a4 = Fn9540(m, ar)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if a4 != at {
		F = E
		goto l
	}
	if as&32 == 0 {
		goto K
	}
	au = o + 20
L:
	a6 = Fn9530(m, au, ar, at)
	a = m.M
	F = base.B2i32(a6 == 0)
l:
	if F == 0 {
		goto M
	}
	d = 19007112
	goto b
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(n+28)))
	aq = a2
	goto I
M:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = 16913599
	G = 0
	aw = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if aw&64 == G {
		H = G
		goto m
	}
	a7 = Fn9540(m, av)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a7 != ax {
		H = G
		goto m
	}
	if aw&32 == 0 {
		goto N
	}
	ay = p + 20
O:
	a9 = Fn9530(m, ay, av, ax)
	a = m.M
	H = base.B2i32(a9 == 0)
m:
	if H == 0 {
		goto P
	}
	d = 19007120
	goto b
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(o+28)))
	au = a5
	goto L
P:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = 16905275
	I = 0
	aA = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if aA&64 == I {
		J = I
		goto n
	}
	ba = Fn9540(m, az)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if ba != aB {
		J = I
		goto n
	}
	if aA&32 == 0 {
		goto Q
	}
	aC = q + 20
R:
	bc = Fn9530(m, aC, az, aB)
	a = m.M
	J = base.B2i32(bc == 0)
n:
	if J == 0 {
		goto S
	}
	d = 19007128
	goto b
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(p+28)))
	ay = a8
	goto O
S:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aD = 16982636
	K = 0
	aE = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if aE&64 == K {
		L = K
		goto o
	}
	bd = Fn9540(m, aD)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bd != aF {
		L = K
		goto o
	}
	if aE&32 == 0 {
		goto T
	}
	aG = r + 20
U:
	bf = Fn9530(m, aG, aD, aF)
	a = m.M
	L = base.B2i32(bf == 0)
o:
	if L == 0 {
		goto f
	}
	d = 19007136
	goto b
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(q+28)))
	aC = bb
	goto R
T:
	be = *(*int32)(unsafe.Add(a, uint32(r+28)))
	aG = be
	goto U
}
func Fn8162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, b int32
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
	q = *(*int32)(unsafe.Add(a, uint32(c+24)))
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
	s = *(*int32)(unsafe.Add(a, uint32(c+28)))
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
	u = *(*int32)(unsafe.Add(a, uint32(c+32)))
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
	w = *(*int32)(unsafe.Add(a, uint32(c+36)))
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
	y = *(*int32)(unsafe.Add(a, uint32(c+40)))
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
	A = *(*int32)(unsafe.Add(a, uint32(c+44)))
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
	C = *(*int32)(unsafe.Add(a, uint32(c+48)))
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
	E = *(*int32)(unsafe.Add(a, uint32(c+52)))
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
	G = *(*int32)(unsafe.Add(a, uint32(c+56)))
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
	I = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if I == 0 {
		goto q
	}
	J = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, I, l2)
	a = m.M
	if J != 0 {
		b = J
		goto a
	}
q:
	K = *(*int32)(unsafe.Add(a, uint32(c+64)))
	if K == 0 {
		goto r
	}
	L = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, K, l2)
	a = m.M
	if L != 0 {
		b = L
		goto a
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if N == 0 {
		goto s
	}
	O = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, N, l2)
	a = m.M
	if O != 0 {
		b = O
		goto a
	}
s:
	P = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if P == 0 {
		goto t
	}
	Q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, P, l2)
	a = m.M
	if Q != 0 {
		b = Q
		goto a
	}
t:
	R = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if R == 0 {
		goto u
	}
	S = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, R, l2)
	a = m.M
	if S != 0 {
		b = S
		goto a
	}
u:
	T = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if T == 0 {
		goto v
	}
	U = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, T, l2)
	a = m.M
	if U != 0 {
		b = U
		goto a
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if V == 0 {
		goto w
	}
	W = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, V, l2)
	a = m.M
	if W != 0 {
		b = W
		goto a
	}
w:
	b = 0
a:
	return b
}
func Fn8264(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, b, az, c, aA, A, B, h, C, D, aB, i, q, E, F, aC int32
	var G, H, aD, I, aE, J, v, K, L, j, N, aF, O, P, f, Q int32
	var w, R, S, T, r, aG, U, V, W, X, Y, aH, Z, aI, aJ, aK int32
	var s, t, aL, aM, aa, ab, x, k, ac, ad, ae, af, ag, y, ah, aN int32
	var ai, aO, d, aj, ak, l, al, am, aP, n, u, an, ao, aQ, ap, aq int32
	var aR, ar, aS, as, z, at, au, o, av, aT, aw, ax, g, ay, e int32
	p = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == p {
		e = p
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if az == 0 {
		e = p
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	if b < 1 {
		goto i
	}
	A = l0 + 24
	B = l0 + 12
	h = 16
	C = b
j:
	D = l0 + 16
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	i = *(*int32)(unsafe.Add(a, uint32(aB+h)))
	if i != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		f = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	f = q
b:
	Q = c + h
	w = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, w)
	a = m.M
e:
	T = C + -1
	if T != 0 {
		h = h + 4
		C = T
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	r = c + -8
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if aG == 0 {
		goto l
	}
	return c
a:
	return e
h:
	if b != 0 {
		goto m
	}
	d = 19731580
d:
	if d == 0 {
		e = p
		goto a
	}
	if b < 1 {
		goto n
	}
	aj = l0 + 24
	ak = l0 + 12
	l = 16
	al = b
o:
	am = l0 + 16
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	n = *(*int32)(unsafe.Add(a, uint32(aP+l)))
	if n != 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(aj)))
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		g = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
	g = u
c:
	*(*int32)(unsafe.Add(a, uint32(d+l))) = g
	ay = al + -1
	if ay != 0 {
		l = l + 4
		al = ay
		goto o
	}
n:
	e = d
	goto a
k:
	F = Fn592(m, i)
	a = m.M
	if F != 0 {
		f = F
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	G = aC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = G
	if G == 0 {
		goto q
	}
	H = 0
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(aD+88)))
	if I == H {
		J = H
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = aE
r:
	if J == 0 {
		goto s
	}
q:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = v
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = v
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = v
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
s:
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
t:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(aF+h))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		f = j
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		f = j
		goto b
	}
	Fn2323(m, i)
	a = m.M
	f = j
	goto b
l:
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = r
	Y = c + -4
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | aH&3
	Z = U + 3824
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = r
	return c
m:
	if !(-1 < b) {
		Fn4503(m, 16937735, 40)
		a = m.M
		d = 0
		goto d
	}
	if 20 < uint32(b) {
		goto u
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	s = aK + b<<3
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	if t == aJ {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14]))) = aM + -1
	Fn2386(m, t)
	a = m.M
	x = t
v:
	*(*int32)(unsafe.Add(a, uint32(x+12))) = -1
	k = x
w:
	ac = b << 2
	if ac == 0 {
		goto x
	}
	base.MemoryFill(m, k+16, int32(0), ac)
x:
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+3836)))
	af = ae + 4
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	y = k + -8
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	ah = k + -4
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag | aN&3
	ai = ad + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	*(*int32)(unsafe.Add(a, uint32(af))) = y
	d = k
	goto d
g:
	d = 0
	goto d
y:
	ab = Fn4493(m)
	a = m.M
	if ab != 0 {
		k = ab
		goto w
	}
	goto g
f:
	aa = Fn4590(m, 19637168, b)
	a = m.M
	if aa != 0 {
		x = aa
		goto v
	}
	goto g
u:
	if 536870907 < uint32(b) {
		goto y
	}
	goto f
p:
	ao = Fn592(m, n)
	a = m.M
	if ao != 0 {
		g = ao
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	ap = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ap
	if ap == 0 {
		goto z
	}
	aq = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, uint32(aR+88)))
	if ar == aq {
		as = aq
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	as = aS
A:
	if as == 0 {
		goto B
	}
z:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = z
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		e = z
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		e = z
		goto a
	}
	Fn2323(m, d)
	a = m.M
	return 0
B:
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
C:
	aT = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(aT+l))) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		g = o
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		g = o
		goto c
	}
	Fn2323(m, n)
	a = m.M
	g = o
	goto c
}
func Fn8660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, bh, ax, X, l, ay, az, n, aA, g, v, bi, bj, w, bk int32
	var bl, bm, h, bn, bo, bp, aB, bq, c, br, x, bs, y, bt, aC, z int32
	var bu, Y, j, aD, aE, aF, aG, Z, aH, aI, aJ, aa, aK, aL, bv, o int32
	var aM, bw, bx, by, bz, p, ab, q, aN, r, bA, e, ac, aO, bB, aP int32
	var bC, aQ, bD, aR, bE, ad, bF, bG, bH, bI, ae, aS, A, s, bJ, aT int32
	var bK, B, C, aU, aV, bL, bM, f, af, D, ag, ah, ai, E, aW, F int32
	var G, aj, H, ak, al, am, I, aX, J, K, an, L, ao, ap, aq, N int32
	var aY, O, P, t, bN, Q, aZ, a0, ar, bO, bP, u, bQ, bR, R, a1 int32
	var a2, a3, a4, as, bS, k, at, au, bT, bU, bV, bW, av, i, S, a5 int32
	var a6, aw, a7, T, a8, a9, U, ba, bb, V, bc, bd, d, W, be, bf int32
	_, _, _ = bq, bM, bR
	bg = m.G0
	b = bg - 48
	m.G0 = b
	if l3 == 0 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	X = bh + l2
n:
	l = 0
	ay = 3
	az = Fn4625(m, l1, l2, l, l3, 19925732, ay, ay, l, l, b+16)
	a = m.M
	if az == l {
		d = l
		goto a
	}
	n = az
	aA = X
r:
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	v = 0
	bi = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bj = Fn3377(m, bi, b+12)
	a = m.M
	if bj == v {
		d = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&16 != 0 {
		goto s
	}
	bm = m.G0
	h = bm - 16
	m.G0 = h
	bn = *(*int32)(unsafe.Add(a, _consts[9]))
	if w != 19619644 {
		goto t
	}
	aB = 16896318
u:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16982293
	*(*int32)(unsafe.Add(a, uint32(h))) = 16903470
	bq = Fn4454(m, bn, 16823403, h)
	a = m.M
	m.G0 = h + 16
	d = v
a:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if W == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bf
	if bf != 0 {
		goto e
	}
	Fn2323(m, W)
	a = m.M
e:
	m.G0 = b + 48
	return d
q:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	if l1 == ax {
		X = l2
		goto n
	}
	if l2 != 3 {
		X = l2
		goto n
	}
	n = l1
	aA = 3
	goto r
s:
	c = Fn3380(m, w, b+8)
	a = m.M
	if c == 0 {
		d = v
		goto a
	}
	if c&3 == 0 {
		j = c
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if br != 0 {
		goto v
	}
	aM = c - c
w:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aM == bw {
		goto x
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, by, 16842662)
	a = m.M
	d = bx
	goto a
t:
	bo = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	aB = bp
	goto u
x:
	if aA == 3 {
		p = 19619644
		goto y
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n+12)))
	p = bz
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 64424509696
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	aN = b + 40
	r = b + 36
	bA = m.G0
	e = bA - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	ac = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aO = *(*int32)(unsafe.Add(a, uint32(ac+84)))
	if aO&268435456 == q {
		goto z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bB | 2048
	aP = Fn3380(m, g, e+60)
	a = m.M
	if aP == 0 {
		f = q
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+60))
	A = bC
	s = aP
f:
	bJ = Fn9540(m, s)
	a = m.M
	if bJ == A {
		f = s
		goto b
	}
	aT = 0
	bK = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn4467(m, bK, 16816769)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if B == aT {
		f = aT
		goto b
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		f = C
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		f = C
		goto b
	}
	Fn2323(m, B)
	a = m.M
	f = C
b:
	m.G0 = e + 64
	if f == 0 {
		d = q
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if D == 0 {
		F = af
		G = D
		goto g
	}
	if D != af&255 {
		F = af
		G = D
		goto g
	}
	ag = c + 1
	ah = 16936751
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if E == 0 {
		F = ai
		G = E
		goto g
	}
	aW = 1
	if E == ai&255 {
		ag = ag + aW
		ah = ah + aW
		goto A
	}
	F = ai
	G = E
g:
	if G-F&255 != 0 {
		goto B
	}
	ar = 257
o:
	if p != 19619644 {
		goto C
	}
	a3 = 0
D:
	a4 = b + 40
	as = 0
	bS = m.G0
	k = bS - 32
	m.G0 = k
	at = Fn5195(m)
	a = m.M
	if at == as {
		i = as
		goto E
	}
	au = Fn445(m, f, ab, ar, a4, at, a3)
	a = m.M
	if au == 0 {
		av = as
		goto p
	}
	bT = Fn4559(m, au, ab, k+12)
	a = m.M
	if bT != 0 {
		goto F
	}
	av = 0
p:
	Fn5196(m, at)
	a = m.M
	i = av
E:
	m.G0 = k + 32
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if S == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a6
	if a6 != 0 {
		goto h
	}
	Fn2323(m, S)
	a = m.M
h:
	if i != 0 {
		goto G
	}
	d = 0
	goto a
d:
	aM = o - c
	goto w
c:
	aD = j + -5
	aE = j + -4
H:
	aF = 4
	aG = aD + aF
	Z = aE + aF
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	aI = -2139062144
	if (16843008-aH|aH)&aI == aI {
		aD = aG
		aE = Z
		goto H
	}
	aJ = aG
	aa = Z
I:
	aK = 1
	aL = aJ + aK
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bv != 0 {
		aJ = aL
		aa = aa + aK
		goto I
	}
	o = aL
	goto d
v:
	x = c + 1
	if x&3 == 0 {
		j = x
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bs == 0 {
		o = x
		goto d
	}
	y = c + 2
	if y&3 == 0 {
		j = y
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bt == 0 {
		o = y
		goto d
	}
	aC = 3
	z = c + aC
	if z&aC == 0 {
		j = z
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bu == 0 {
		o = z
		goto d
	}
	Y = c + 4
	if Y&3 != 0 {
		o = Y
		goto d
	}
	j = Y
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = 16903470
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16816520
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	bM = Fn4454(m, bL, 16796429, e)
	a = m.M
	f = ad
	goto b
z:
	if aO&134217728 != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(g+8)))
		*(*int32)(unsafe.Add(a, uint32(e)+60)) = aQ
		A = aQ
		s = g + 16
		goto f
	}
	if ac == 19573120 {
		goto K
	}
	bD = Fn2866(m, ac, 19573120)
	a = m.M
	if bD == 0 {
		goto L
	}
K:
	aR = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aR
	bE = *(*int32)(unsafe.Add(a, uint32(g+20)))
	A = aR
	s = bE
	goto f
L:
	ad = 0
	bF = Fn524(m, g, e+16, ad)
	a = m.M
	if bF != 0 {
		goto J
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bI = Fn770(m, bG, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	Fn519(m, e+16)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if ae == 0 {
		f = ad
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aS
	A = aS
	s = ae + 16
	goto f
B:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if H == 0 {
		J = aj
		K = H
		goto i
	}
	if H != aj&255 {
		J = aj
		K = H
		goto i
	}
	ak = c + 1
	al = 16869834
M:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if I == 0 {
		J = am
		K = I
		goto i
	}
	aX = 1
	if I == am&255 {
		ak = ak + aX
		al = al + aX
		goto M
	}
	J = am
	K = I
i:
	if K-J&255 == 0 {
		ar = 258
		goto o
	}
	an = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L == 0 {
		O = an
		P = L
		goto j
	}
	if L != an&255 {
		O = an
		P = L
		goto j
	}
	ao = c + 1
	ap = 16902439
N:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if N == 0 {
		O = aq
		P = N
		goto j
	}
	aY = 1
	if N == aq&255 {
		ao = ao + aY
		ap = ap + aY
		goto N
	}
	O = aq
	P = N
j:
	if P-O&255 == 0 {
		ar = 256
		goto o
	}
	t = 0
	bN = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, bN, 17028442)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Q == t {
		d = t
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aZ {
		d = t
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a0
	if a0 != 0 {
		d = t
		goto a
	}
	Fn2323(m, Q)
	a = m.M
	d = t
	goto a
C:
	bO = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+87))))
	if bP&16 != 0 {
		a3 = p
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	u = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[9]))
	bR = Fn4454(m, bQ, 16953215, b)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if R == u {
		d = u
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a1 {
		d = u
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a2
	if a2 != 0 {
		d = u
		goto a
	}
	Fn2323(m, R)
	a = m.M
	d = u
	goto a
F:
	bU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bU | bV
	bW = Fn5524(m, au, ab, k+12)
	a = m.M
	av = bW
	goto p
G:
	aw = *(*int32)(unsafe.Add(a, uint32(i+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a7 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a7 + 1
O:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a9
	if a9 != 0 {
		goto k
	}
	Fn2323(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if U == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bb
	if bb != 0 {
		goto l
	}
	Fn2323(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if V == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bd
	if bd != 0 {
		goto m
	}
	Fn2323(m, V)
	a = m.M
m:
	Fn2582(m, i)
	a = m.M
	d = aw
	goto a
}
func Fn8709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, aa, ab, b, ac, i, k, ad, ae, af, D, ag, E, ah, l, F int32
	var G, n, ai, j, o, p, aj, ak, q, f, H, r, s, t, u, I int32
	var v, g, w, al, x, J, am, K, y, L, N, e, O, h, P, Q int32
	var an, z, R, ao, S, ap, A, T, aq, U, V, W, X, B, C, Y int32
	var ar, Z, c int32
	d = -2
	if l0 == 0 {
		c = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aa == 0 {
		c = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ab == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		c = d
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac != l0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch i + -57 {
	case 0, 12, 16, 34, 46, 56:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		c = d
		goto a
	default:
	}
	if i == 666 {
		goto c
	}
	if i != 42 {
		c = d
		goto a
	}
c:
	if l1 == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch k + -1 {
	case 0:
		goto e
	case 1:
		c = d
		goto a
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag != 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(E) <= uint32(l2) {
		goto f
	}
	o = l1
	p = l2
d:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	Fn8710(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(q) < 3 {
		C = q
		goto g
	}
	f = q
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if f&1 != 0 {
		goto i
	}
	K = H
	y = g
	L = f + -2
j:
	if f == 3 {
		W = y
		goto k
	}
	N = K
	e = y
	O = L
l:
	h = 1
	P = I + e
	Q = 2
	an = int32(*(*uint8)(unsafe.Add(a, uint32(P+Q))))
	z = int32(int64(N<<(uint(v)%32))^int64(an)) & u
	R = t + z<<(uint(h)%32)
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	*(*uint16)(unsafe.Add(a, uint32(s+r&e<<(uint(h)%32)))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(e)
	S = e + h
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(P+3))))
	A = int32(int64(z<<(uint(v)%32))^int64(ap)) & u
	T = t + A<<(uint(h)%32)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(s+r&S<<(uint(h)%32)))) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(S)
	U = e + Q
	V = O + -2
	if V != 0 {
		N = A
		e = U
		O = V
		goto l
	}
	W = U
k:
	X = 2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	Fn8710(m, b)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(X) < uint32(B) {
		f = B
		goto h
	}
	C = B
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 8589934592
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Z = ar + C
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	c = Y
a:
	return c
b:
	o = l1 + (l2 - j)
	p = j
	goto d
e:
	if i != 42 {
		c = d
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ad != 0 {
		c = d
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	af = Fn8699(m, ae, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = af
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(D) <= uint32(l2) {
		j = D
		goto b
	}
	o = l1
	p = l2
	goto d
f:
	if k != 0 {
		j = E
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = ah<<1 + -2
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(l+F))) = uint16(G)
	if l == G {
		goto m
	}
	base.MemoryFill(m, F, int32(0), l)
m:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = ai
	goto b
i:
	w = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(I+g+2))))
	x = int32(int64(H<<(uint(v)%32))^int64(al)) & u
	J = t + x<<(uint(w)%32)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	*(*uint16)(unsafe.Add(a, uint32(s+r&g<<(uint(w)%32)))) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(g)
	K = x
	y = g + w
	L = f + -3
	goto j
}
func Fn8881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, c, h, b, d, k, i, o, C, f, e, p, S, T, U, q int32
	var r, V, D, W, X, Y, E, Z, aa, ab, s, F, ac, ad, ae, af int32
	var t, G, ag, j, H, ah, I, ai, aj, ak, u, J, al, v, w, am int32
	var an, ao, ap, aq, K, g, L, l, N, ar, as, x, O, at, au, y int32
	var z, av, aw, ax, ay, A, n, B, az, aA, P, Q int32
	if l1 == 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R != 0 {
		goto e
	}
	return 1
b:
	return Q
a:
	Q = 0
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	h = l0 + 456
	b = l0 + 468
	d = l0 + 472
	k = l0 + 464
	i = c + 92
	o = c + 96
	C = l1
	f = l1
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch p {
	case 0, 12:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto h
	default:
	}
	if p == 61 {
		goto i
	}
h:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if e != Z {
		s = e
		goto j
	}
	aa = Fn8878(m, h)
	a = m.M
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	s = ab
j:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + F
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(p)
	n = C
	B = f + F
c:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if az != 0 {
		C = n
		f = B
		goto f
	}
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(c+92))) = P
	goto a
k:
	aA = *(*int32)(unsafe.Add(a, uint32(c+96)))
	P = aA
	goto d
i:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == ac {
		K = c + 152
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if e != ad {
		t = e
		goto m
	}
	ae = Fn8878(m, h)
	a = m.M
	if ae == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	t = af
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 1
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(G)
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	j = G
n:
	H = ag + j
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if I != ai {
		u = I
		goto o
	}
	aj = Fn8878(m, c+80)
	a = m.M
	if aj == 0 {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	u = ak
o:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = u + J
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ah)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if al != 0 {
		j = j + J
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v == 0 {
		goto a
	}
	w = Fn8879(m, l0, c+60, v, 8)
	a = m.M
	if w == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == v {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an
r:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	K = w
l:
	g = f + 1
s:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch N {
	case 0, 12:
		goto t
	default:
	}
	if l != L {
		x = l
		goto u
	}
	ar = Fn8878(m, h)
	a = m.M
	if ar == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	x = as
u:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + O
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(N)
	g = g + O
	goto s
g:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if e != S {
		q = e
		goto v
	}
	T = Fn8878(m, h)
	a = m.M
	if T == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	q = U
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(r)
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	D = Fn8879(m, l0, c, V, r)
	a = m.M
	if D == r {
		goto w
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(D+32))) = uint8(W)
w:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	E = f + base.B2i32(X != 0)
	n = E
	B = E
	goto c
q:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	goto r
p:
	if j < 1 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+92)))
	P = ao - j
	goto d
t:
	if l != L {
		y = l
		goto x
	}
	at = Fn8878(m, h)
	a = m.M
	if at == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	y = au
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 1
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = Fn8884(m, l0, K, z, av, l0+400)
	a = m.M
	if aw != 0 {
		Q = z
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ay != 0 {
		goto y
	}
	A = g
z:
	n = A
	B = A
	goto c
y:
	A = g + 1
	goto z
}
func Fn8980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, b, e, c, K, d, k, l, L, N, n, O, P, Q, o, p int32
	var q, r, s, t, R, S, u, i, T, U, v, w, x, y, z, V int32
	var A, W, X, B, Y, C, Z, g, aa, h, ab, D, E, F, ac, ad int32
	var ae, af, G, ag, ah, ai, aj, j, H, ak, al, am, I, an, ao, ap int32
	var aq, f int32
	_ = T
	J = m.G0
	b = J - 64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	if e != 0 {
		goto e
	}
	f = 23
a:
	m.G0 = b + 64
	return f
e:
	c = *(*int32)(unsafe.Add(a, uint32(e+12)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+33))))
	if K != 0 {
		goto f
	}
	d = l0
g:
	k = *(*int32)(unsafe.Add(a, uint32(d+516)))
	if k != 0 {
		d = k
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+628)))
	if l == 0 {
		v = e
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+616)))
	N = *(*int32)(unsafe.Add(a, uint32(d+624)))
	n = *(*int32)(unsafe.Add(a, uint32(d+620)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+34))))
	P = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 6807
	*(*int32)(unsafe.Add(a, uint32(b+40))) = P
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 16970228
	*(*int32)(unsafe.Add(a, uint32(b+32))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 17038680
	if O != 0 {
		goto i
	}
	o = 17031053
j:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = o
	p = n + -1
	q = base.B2i32(l == 1) & base.B2i32(10 < p)
	if q != 0 {
		goto k
	}
	r = 17038680
l:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = r
	s = 16
	if q != 0 {
		goto m
	}
	t = p << 1
n:
	*(*int32)(unsafe.Add(a, uint32(b+s))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	S = m.G0
	u = 16
	i = S - u
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	T = Fn9572(m, R, 17038006, b)
	a = m.M
	m.G0 = i + u
	U = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	v = U
h:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(w)
	x = 8
	y = *(*int32)(unsafe.Add(a, uint32(v+x)))
	z = l0 + 332
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(e+x))) = V
	*(*int32)(unsafe.Add(a, uint32(l0+320))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	A = d + 620
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = W + -1
	if y != 0 {
		goto o
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c+34))))
	if X != 0 {
		goto p
	}
	B = 4470
q:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = B
o:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+632))) = uint8(Y)
	f = w
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	g = C + Z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	aa = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h = C + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+34))))
	if ab != 1 {
		goto r
	}
	D = l0 + 244
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = b + 60
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, E, g, h, F)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = 0
	ag = Fn8953(m, l0, ae, g, h, ad, af, F, G, G, 1)
	a = m.M
	j = ag
s:
	if j != 0 {
		f = j
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if h == H {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	switch ak + -1 {
	case 0:
		goto t
	default:
	case 2:
		goto c
	}
b:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c+33))) = uint8(I)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+34))))
	if an != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+340)))
	if ao == ap {
		goto d
	}
	f = 13
	goto a
i:
	o = 17031056
	goto j
k:
	r = 17031706
	goto l
m:
	t = s
	goto n
p:
	B = 4458
	goto q
r:
	ah = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+244)))
	aj = Fn8976(m, l0, ah, ai, g, h, b+60, 0, 1)
	a = m.M
	j = aj
	goto s
c:
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = H - am
	f = 0
	goto a
t:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+632))))
	if al == 0 {
		goto b
	}
	goto c
d:
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+632))) = uint8(aq)
	f = I
	goto a
}
func Fn9113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, C, e, D, ak, al, am, an, E, i, v, f, w, ao, ap, aq int32
	var ar, F, as, G, H, r, at, I, s, au, J, av, aw, K, L, l int32
	var N, ax, ay, O, P, Q, az, R, S, n, T, aA, aB, U, V, W int32
	var h, t, x, aC, aD, aE, aF, X, aG, Y, c, d, b, Z, u, aa int32
	var aH, aI, aJ, ab, y, ac, ad, ae, af, o, aK, aL, z, aM, aN, aO int32
	var j, ag, g, p, ah, aP, aQ, aR, aS, q, aT, aU, aV, aW, k, ai int32
	var aj, A int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	B = l2 - l1
	if B&1 == 0 {
		e = l2
		goto s
	}
	C = B & -2
	if C == 0 {
		goto t
	}
	e = l1 + C
s:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	switch D + -216 {
	case 0, 1, 2, 3:
		goto k
	case 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto i
	case 39:
		goto u
	default:
	}
	if D == 0 {
		goto v
	}
i:
	j = l1 + 2
d:
	ag = e - j
	if ag < 2 {
		aj = j
		goto w
	}
	g = j
	p = ag
x:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	switch ah + -216 {
	case 0, 1, 2, 3:
		goto l
	case 4, 5, 6, 7:
		goto c
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto j
	case 39:
		goto y
	default:
	}
	if ah != 0 {
		goto j
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+aQ))))
	switch aR {
	case 0, 1, 2, 3, 8, 9, 10:
		goto c
	case 4:
		goto z
	default:
	case 6:
		goto A
	case 7:
		goto l
	}
j:
	k = g + 2
e:
	ai = e - k
	if 1 < ai {
		g = k
		p = ai
		goto x
	}
	aj = k
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
B:
	A = 6
m:
	return A
C:
	j = l1 + 4
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
k:
	if 4 <= e-l1 {
		goto D
	}
	return -2
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+al+72))))
	switch am {
	case 0, 1, 8:
		goto f
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto k
	case 9:
		goto J
	case 10:
		goto K
	default:
		goto i
	}
t:
	return -1
u:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 253 < uint32(ak) {
		goto f
	}
	goto i
I:
	if 3 <= e-l1 {
		goto L
	}
	return -2
H:
	if 2 <= e-l1 {
		goto M
	}
	return -2
G:
	ae = -5
	af = 2
	o = l1 + af
	if e-o < af {
		A = ae
		goto m
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if aK != 0 {
		j = o
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aL != 93 {
		j = o
		goto d
	}
	z = l1 + 4
	if e-z < 2 {
		A = ae
		goto m
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if aM != 0 {
		j = o
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aN != 62 {
		j = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	return 0
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 7
J:
	Z = 2
	u = l1 + Z
	if Z <= e-u {
		goto N
	}
	return -3
F:
	E = 2
	i = l1 + E
	v = e - i
	if E <= v {
		goto O
	}
	b = -1
a:
	return b
E:
	an = Fn9114(m, l0, l1+2, e, l3)
	a = m.M
	return an
O:
	f = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	switch w + -216 {
	case 0, 1, 2, 3:
		goto n
	case 4, 5, 6, 7:
		c = i
		d = f
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto g
	case 39:
		goto P
	default:
	}
	if w != 0 {
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ap+72))))
	switch aq + -6 {
	case 0:
		goto Q
	case 1:
		goto n
	default:
		c = i
		d = f
	case 13:
		goto R
	case 16, 18:
		goto o
	case 23:
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	b = d
	goto a
S:
	h = G
	t = H
T:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	switch x + -216 {
	case 0, 1, 2, 3:
		goto p
	case 4, 5, 6, 7:
		c = h
		d = f
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto h
	case 39:
		goto U
	default:
	}
	if x != 0 {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+aD))))
	switch aE + -6 {
	case 0:
		goto V
	case 1:
		goto p
	default:
		c = h
		d = f
		goto b
	case 12:
		goto W
	case 16, 18, 19, 20, 21:
		goto q
	case 23:
		goto h
	}
R:
	r = l1 + 4
	if 2 <= e-r {
		goto X
	}
	b = -1
	goto a
n:
	if 4 <= uint32(v) {
		c = i
		d = f
		goto b
	}
	b = -2
	goto a
Q:
	if v != 2 {
		c = i
		d = f
		goto b
	}
	b = -2
	goto a
o:
	G = l1 + 4
	H = e - G
	if 2 <= H {
		goto S
	}
	b = -1
	goto a
g:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[163]))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	as = *(*int32)(unsafe.Add(a, uint32(ar<<5|int32(uint32(F)>>3)&28)+uint32(_consts[164])))
	if int32(uint32(as)>>(uint(F)%32))&1 == 0 {
		c = i
		d = f
		goto b
	}
	goto o
P:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(ao) <= 253 {
		goto g
	}
	c = i
	d = f
	goto b
X:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if at != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		b = 0
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if I != 120 {
		goto Y
	}
	s = l1 + 6
	if 2 <= e-s {
		goto Z
	}
	b = -1
	goto a
Y:
	Q = l0 + 72
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Q+I))))
	if az == 25 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	b = 0
	goto a
Z:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	if au != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = s
		b = 0
		goto a
	}
	J = l0 + 72
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J+av))))
	if aw&254 != 24 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = s
		b = 0
		goto a
	}
	K = l1 + 8
	L = e - K
	if !(2 <= L) {
		b = -1
		goto a
	}
	l = K
	N = L
ab:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if ax != 0 {
		c = l
		d = f
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(J+ay))))
	if uint32(O+-24) < 2 {
		goto ac
	}
	if O != 18 {
		c = l
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l + 2
	b = 10
	goto a
ad:
	b = -1
	goto a
ac:
	P = N + -2
	if 1 < P {
		l = l + 2
		N = P
		goto ab
	}
	goto ad
aa:
	R = l1 + 6
	S = e - R
	if !(2 <= S) {
		b = -1
		goto a
	}
	n = R
	T = S
ae:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if aA != 0 {
		c = n
		d = f
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(Q+aB))))
	if U != 25 {
		goto af
	}
	V = 2
	W = T + -2
	if V <= W {
		n = n + V
		T = W
		goto ae
	}
	b = -1
	goto a
af:
	if U != 18 {
		c = n
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + 2
	b = 10
	goto a
W:
	c = h + 2
	d = 9
	goto b
p:
	if 4 <= uint32(t) {
		c = h
		d = f
		goto b
	}
	b = -2
	goto a
V:
	if t != 2 {
		c = h
		d = f
		goto b
	}
	b = -2
	goto a
ag:
	b = -1
	goto a
q:
	Y = t + -2
	if 1 < Y {
		h = h + 2
		t = Y
		goto T
	}
	goto ag
h:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[165]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aG = *(*int32)(unsafe.Add(a, uint32(aF<<5|int32(uint32(X)>>3)&28)+uint32(_consts[164])))
	if int32(uint32(aG)>>(uint(X)%32))&1 == 0 {
		c = h
		d = f
		goto b
	}
	goto q
U:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(aC) <= 253 {
		goto h
	}
	c = h
	d = f
	goto b
N:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	if aa != 0 {
		goto ah
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aH+72))))
	ac = aI
ai:
	if ac == 10 {
		goto aj
	}
	ad = u
ak:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad
	return 7
ah:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	switch aa + 40 {
	case 0, 1, 2, 3:
		ab = 7
		goto al
	case 4, 5, 6, 7:
		goto am
	default:
	case 39:
		goto an
	}
ao:
	ab = 29
al:
	y = ab
r:
	ac = y
	goto ai
an:
	if uint32(aJ) <= 4294967293 {
		goto ao
	}
	y = 0
	goto r
am:
	y = 8
	goto r
aj:
	ad = l1 + 4
	goto ak
M:
	j = l1 + 2
	goto d
L:
	j = l1 + 3
	goto d
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if aO&252 == 220 {
		goto C
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto B
z:
	if uint32(p) < 4 {
		goto c
	}
	q = g + 2
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if aT != 0 {
		k = q
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aU != 93 {
		k = q
		goto e
	}
	if uint32(p) < 6 {
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	if aV != 0 {
		k = q
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if aW != 62 {
		k = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 4
	return 0
l:
	if uint32(p) < 4 {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if aS&252 != 220 {
		goto c
	}
	k = g + 4
	goto e
y:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 253 < uint32(aP) {
		goto c
	}
	goto j
A:
	if p == 2 {
		goto c
	}
	k = g + 3
	goto e
}
func Fn9141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, C, e, D, am, an, ao, ap, E, k, u, f, v, aq, ar, as int32
	var at, F, au, G, H, r, av, I, s, aw, J, ax, ay, K, L, l int32
	var N, az, aA, O, P, Q, aB, R, S, n, T, aC, aD, U, V, W int32
	var h, t, w, aE, aF, aG, aH, X, Y, aI, Z, c, d, b, aa, x int32
	var ab, aJ, aK, aL, ac, y, ad, ae, af, ag, o, aM, aN, z, aO, aP int32
	var aQ, i, ah, g, p, ai, aR, aS, aT, aU, q, aV, aW, aX, aY, j int32
	var aj, ak, A, al int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	B = l2 - l1
	if B&1 == 0 {
		e = l2
		goto s
	}
	C = B & -2
	if C == 0 {
		goto t
	}
	e = l1 + C
s:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch D + -216 {
	case 0, 1, 2, 3:
		goto k
	case 4, 5, 6, 7:
		goto f
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto i
	case 39:
		goto u
	default:
	}
	if D == 0 {
		goto v
	}
i:
	i = l1 + 2
d:
	ah = e - i
	if ah < 2 {
		ak = i
		goto w
	}
	g = i
	p = ah
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch ai + -216 {
	case 0, 1, 2, 3:
		goto l
	case 4, 5, 6, 7:
		goto c
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto j
	case 39:
		goto y
	default:
	}
	if ai != 0 {
		goto j
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+aS))))
	switch aT {
	case 0, 1, 2, 3, 8, 9, 10:
		goto c
	case 4:
		goto z
	default:
	case 6:
		goto A
	case 7:
		goto l
	}
j:
	j = g + 2
e:
	aj = e - j
	if 1 < aj {
		g = j
		p = aj
		goto x
	}
	ak = j
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ak
B:
	A = 6
m:
	return A
C:
	i = l1 + 4
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	return 0
k:
	if 4 <= e-l1 {
		goto D
	}
	return -2
v:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+an+72))))
	switch ao {
	case 0, 1, 8:
		goto f
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto k
	case 9:
		goto J
	case 10:
		goto K
	default:
		goto i
	}
t:
	return -1
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if 253 < uint32(am) {
		goto f
	}
	goto i
I:
	if 3 <= e-l1 {
		goto L
	}
	return -2
H:
	if 2 <= e-l1 {
		goto M
	}
	return -2
G:
	af = -5
	ag = 2
	o = l1 + ag
	if e-o < ag {
		A = af
		goto m
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aM != 0 {
		i = o
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if aN != 93 {
		i = o
		goto d
	}
	z = l1 + 4
	if e-z < 2 {
		A = af
		goto m
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aO != 0 {
		i = o
		goto d
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if aP != 62 {
		i = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	return 0
K:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 2
	return 7
J:
	aa = 2
	x = l1 + aa
	if aa <= e-x {
		goto N
	}
	return -3
F:
	E = 2
	k = l1 + E
	u = e - k
	if E <= u {
		goto O
	}
	b = -1
a:
	return b
E:
	ap = Fn9142(m, l0, l1+2, e, l3)
	a = m.M
	return ap
O:
	f = 0
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch v + -216 {
	case 0, 1, 2, 3:
		goto n
	case 4, 5, 6, 7:
		c = k
		d = f
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto g
	case 39:
		goto P
	default:
	}
	if v != 0 {
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ar+72))))
	switch as + -6 {
	case 0:
		goto Q
	case 1:
		goto n
	default:
		c = k
		d = f
	case 13:
		goto R
	case 16, 18:
		goto o
	case 23:
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	b = d
	goto a
S:
	h = G
	t = H
T:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch w + -216 {
	case 0, 1, 2, 3:
		goto p
	case 4, 5, 6, 7:
		c = h
		d = f
		goto b
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto h
	case 39:
		goto U
	default:
	}
	if w != 0 {
		goto h
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+aF))))
	switch aG + -6 {
	case 0:
		goto V
	case 1:
		goto p
	default:
		c = h
		d = f
		goto b
	case 12:
		goto W
	case 16, 18, 19, 20, 21:
		goto q
	case 23:
		goto h
	}
R:
	r = l1 + 4
	if 2 <= e-r {
		goto X
	}
	b = -1
	goto a
n:
	if 4 <= uint32(u) {
		c = k
		d = f
		goto b
	}
	b = -2
	goto a
Q:
	if u != 2 {
		c = k
		d = f
		goto b
	}
	b = -2
	goto a
o:
	G = l1 + 4
	H = e - G
	if 2 <= H {
		goto S
	}
	b = -1
	goto a
g:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[163]))))
	al = 3
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1+al))))
	au = *(*int32)(unsafe.Add(a, uint32(at<<5|int32(uint32(F)>>(uint(al)%32))&28)+uint32(_consts[164])))
	if int32(uint32(au)>>(uint(F)%32))&1 == 0 {
		c = k
		d = f
		goto b
	}
	goto o
P:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if uint32(aq) <= 253 {
		goto g
	}
	c = k
	d = f
	goto b
X:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if av != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		b = 0
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	if I != 120 {
		goto Y
	}
	s = l1 + 6
	if 2 <= e-s {
		goto Z
	}
	b = -1
	goto a
Y:
	Q = l0 + 72
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Q+I))))
	if aB == 25 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	b = 0
	goto a
Z:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aw != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = s
		b = 0
		goto a
	}
	J = l0 + 72
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(J+ax))))
	if ay&254 != 24 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = s
		b = 0
		goto a
	}
	K = l1 + 8
	L = e - K
	if !(2 <= L) {
		b = -1
		goto a
	}
	l = K
	N = L
ab:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if az != 0 {
		c = l
		d = f
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(J+aA))))
	if uint32(O+-24) < 2 {
		goto ac
	}
	if O != 18 {
		c = l
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l + 2
	b = 10
	goto a
ad:
	b = -1
	goto a
ac:
	P = N + -2
	if 1 < P {
		l = l + 2
		N = P
		goto ab
	}
	goto ad
aa:
	R = l1 + 6
	S = e - R
	if !(2 <= S) {
		b = -1
		goto a
	}
	n = R
	T = S
ae:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aC != 0 {
		c = n
		d = f
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(Q+aD))))
	if U != 25 {
		goto af
	}
	V = 2
	W = T + -2
	if V <= W {
		n = n + V
		T = W
		goto ae
	}
	b = -1
	goto a
af:
	if U != 18 {
		c = n
		d = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + 2
	b = 10
	goto a
W:
	c = h + 2
	d = 9
	goto b
p:
	if 4 <= uint32(t) {
		c = h
		d = f
		goto b
	}
	b = -2
	goto a
V:
	if t != 2 {
		c = h
		d = f
		goto b
	}
	b = -2
	goto a
ag:
	b = -1
	goto a
q:
	Z = t + -2
	if 1 < Z {
		h = h + 2
		t = Z
		goto T
	}
	goto ag
h:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[165]))))
	X = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h+X))))
	aI = *(*int32)(unsafe.Add(a, uint32(aH<<5|int32(uint32(Y)>>3)&28)+uint32(_consts[164])))
	if int32(uint32(aI)>>(uint(Y)%32))&X == 0 {
		c = h
		d = f
		goto b
	}
	goto q
U:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if uint32(aE) <= 253 {
		goto h
	}
	c = h
	d = f
	goto b
N:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if ab != 0 {
		goto ah
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aJ+72))))
	ad = aK
ai:
	if ad == 10 {
		goto aj
	}
	ae = x
ak:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae
	return 7
ah:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(l1+3))))
	switch ab + 40 {
	case 0, 1, 2, 3:
		ac = 7
		goto al
	case 4, 5, 6, 7:
		goto am
	default:
	case 39:
		goto an
	}
ao:
	ac = 29
al:
	y = ac
r:
	ad = y
	goto ai
an:
	if uint32(aL) <= 4294967293 {
		goto ao
	}
	y = 0
	goto r
am:
	y = 8
	goto r
aj:
	ae = l1 + 4
	goto ak
M:
	i = l1 + 2
	goto d
L:
	i = l1 + 3
	goto d
D:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if aQ&252 == 220 {
		goto C
	}
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	goto B
z:
	if uint32(p) < 4 {
		goto c
	}
	q = g + 2
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aV != 0 {
		j = q
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	if aW != 93 {
		j = q
		goto e
	}
	if uint32(p) < 6 {
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if aX != 0 {
		j = q
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	if aY != 62 {
		j = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 4
	return 0
l:
	if uint32(p) < 4 {
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if aU&252 != 220 {
		goto c
	}
	j = g + 4
	goto e
y:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if 253 < uint32(aR) {
		goto c
	}
	goto j
A:
	if p == 2 {
		goto c
	}
	j = g + 3
	goto e
}
func Fn9590(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) {
	a := m.M
	var aO, b, U, V, W, c, X, s, Y int32
	var Z, f, t, o, aa, d, ab, ac, ad, ae, af, ag, u, g, ah, ai int64
	var v, w, aj, x, h, ak, al, y, am, i, z, p, an, e, ao, ap int64
	var aq, ar, as, at, A, j, au, av, B, C, aw, D, k, ax, ay, E int64
	var az, aA, aB, F, aC, aD, G, H, aP, aQ, q, I, J, K, l, L int64
	var n, N, aE, O, aF, aG, P, aH, aI, aJ, Q, aK, aL, aM, aN, R int64
	var r, S, T int64
	aO = m.G0
	b = aO - 16
	m.G0 = b
	if l4 == l2 {
		goto d
	}
	U = base.B2i32(uint64(l4) <= uint64(l2))
e:
	if U != 0 {
		goto f
	}
	if l5 != 0 {
		goto g
	}
	r = 0
a:
	S = r
	T = 0
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	m.G0 = b + 16
	return
f:
	Z = 0
	if l4 != Z {
		goto h
	}
	if uint64(l3) <= uint64(l2) {
		goto i
	}
	f = base.I64_clz(l3)
	t = l2<<(uint(f)%64) | int64(uint64(int64(uint64(l1)>>1))>>(uint(f^-1)%64))
	o = l3 << (uint(f) % 64)
	aa = 32
	d = int64(uint64(o) >> (uint(aa) % 64))
	ab = base.I64_div_u_s(t, d)
	ac = l1 << (uint(f) % 64)
	ad = 4294967295
	ae = ac & ad
	af = int64(uint64(ac) >> (uint(aa) % 64))
	ag = o & ad
	u = t - ab*d
	g = ab
j:
	if 4294967295 < uint64(g) {
		goto k
	}
	if uint64(g*ag) <= uint64(u<<32|af) {
		v = g
		goto l
	}
k:
	ah = g + -1
	ai = u + d
	if uint64(ai) < 4294967296 {
		u = ai
		g = ah
		goto j
	}
	v = ah
l:
	w = af | t<<32 - v*o
	aj = base.I64_div_u_s(w, d)
	x = w - aj*d
	h = aj
m:
	if 4294967295 < uint64(h) {
		goto n
	}
	if uint64(h*ag) <= uint64(x<<32|ae) {
		y = h
		goto o
	}
n:
	ak = h + -1
	al = x + d
	if uint64(al) < 4294967296 {
		x = al
		h = ak
		goto m
	}
	y = ak
o:
	az = int64(uint64(w<<32|ae-y*o) >> (uint(f) % 64))
	aA = y
	aB = v
	F = 0
p:
	aC = aA + aB<<32
	if l5 == 0 {
		S = aC
		T = F
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l5))) = az
	S = aC
	T = F
	goto b
d:
	U = base.B2i32(uint64(l3) <= uint64(l1))
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(l5))) = l1
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = l2
	r = 0
	goto a
h:
	V = base.I32_wrap_i64(base.I64_clz(l4))
	W = base.I32_wrap_i64(base.I64_clz(l2))
	c = V - W
	if c < 0 {
		aM = l1
		aN = l2
		R = Z
		goto q
	}
	if c&64 == 0 {
		goto r
	}
	G = 0
	H = l3 << (uint(base.I64_extend_i32_u(c+-64)) % 64)
c:
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	aP = *(*int64)(unsafe.Add(a, uint32(b)))
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	I = l1
	K = l2
	L = aQ
	N = aP
	O = 0
	s = V ^ -1 + W
	q = I
	J = K
	l = L
	n = N
	aE = O
	X = s
s:
	aF = -1
	aG = l + (J ^ aF) + base.I64_extend_i32_u(base.B2i32(uint64(n+(q^aF)) < uint64(n)))
	P = 63
	aH = aG >> (uint(P) % 64)
	aI = aH & n
	aJ = J - aH&l - base.I64_extend_i32_u(base.B2i32(uint64(q) < uint64(aI)))
	Q = 1
	aK = aE<<(uint(Q)%64) | int64(uint64(aG)>>(uint(P)%64))
	aL = q - aI
	Y = X + 1
	if Y != 0 {
		I = aL
		K = aJ
		L = int64(uint64(l) >> (uint(Q) % 64))
		N = int64(uint64(n)>>(uint(Q)%64)) | l<<(uint(P)%64)
		O = aK
		s = Y
		q = I
		J = K
		l = L
		n = N
		aE = O
		X = s
		goto s
	}
	aM = aL
	aN = aJ
	R = aK
q:
	if l5 == 0 {
		r = R
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = aN
	*(*int64)(unsafe.Add(a, uint32(l5))) = aM
	r = R
	goto a
i:
	am = base.I64_div_u_s(l2, l3)
	i = base.I64_clz(l3)
	z = (l2-am*l3)<<(uint(i)%64) | int64(uint64(int64(uint64(l1)>>1))>>(uint(i^-1)%64))
	p = l3 << (uint(i) % 64)
	an = 32
	e = int64(uint64(p) >> (uint(an) % 64))
	ao = base.I64_div_u_s(z, e)
	ap = l1 << (uint(i) % 64)
	aq = 4294967295
	ar = ap & aq
	as = int64(uint64(ap) >> (uint(an) % 64))
	at = p & aq
	A = z - ao*e
	j = ao
t:
	if 4294967295 < uint64(j) {
		goto u
	}
	if uint64(j*at) <= uint64(A<<32|as) {
		B = j
		goto v
	}
u:
	au = j + -1
	av = A + e
	if uint64(av) < 4294967296 {
		A = av
		j = au
		goto t
	}
	B = au
v:
	C = z<<32 | as - B*p
	aw = base.I64_div_u_s(C, e)
	D = C - aw*e
	k = aw
w:
	if 4294967295 < uint64(k) {
		goto x
	}
	if uint64(k*at) <= uint64(D<<32|ar) {
		E = k
		goto y
	}
x:
	ax = k + -1
	ay = D + e
	if uint64(ay) < 4294967296 {
		D = ay
		k = ax
		goto w
	}
	E = ax
y:
	az = int64(uint64(C<<32|ar-E*p) >> (uint(i) % 64))
	aA = E
	aB = B
	F = am
	goto p
r:
	if c == 0 {
		G = l3
		H = l4
		goto c
	}
	aD = base.I64_extend_i32_u(c)
	G = l3 << (uint(aD) % 64)
	H = int64(uint64(l3)>>(uint(base.I64_extend_i32_u(64-c))%64)) | l4<<(uint(aD)%64)
	goto c
}
