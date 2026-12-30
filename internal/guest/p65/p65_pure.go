//go:build !arm64 && !amd64

package p65

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p64"
	"unsafe"
)

func Fn286(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, ai, q, C, aj, ak, bJ, al, am, an, ao, bK, bL, bM, ap, aq int32
	var Q, r, D, ar, as, bN, at, au, av, aw, bO, bP, bQ, ax, bR, bS int32
	var bT, R, bU, ay, bV, az, s, aA, S, t, E, aB, aC, bW, aD, aE int32
	var aF, aG, bX, bY, bZ, b0, aH, b1, b2, b3, F, b4, T, j, U, c int32
	var aI, b, V, W, u, aJ, v, G, aK, aL, b5, aM, aN, aO, aP, b6 int32
	var b7, b8, aQ, b9, aR, ca, cb, cc, X, cd, aS, ce, aT, f, w, cf int32
	var aU, k, aV, cg, ch, aW, aX, ci, cj, ck, cl, cm, cn, x, y, co int32
	var aY, cp, aZ, cq, a0, a1, cr, a2, cs, ct, cu, cv, Y, cw, Z, l int32
	var cx, g, a3, h, a4, H, I, cy, J, cz, cA, cB, cC, a5, cD, cE int32
	var a6, cF, aa, a7, K, a8, a9, cG, cH, ba, ab, cI, bb, cJ, cK, cL int32
	var ac, cM, bc, cN, bd, z, cO, cP, cQ, cR, ad, be, cS, cT, bf, cU int32
	var cV, cW, cX, A, cY, cZ, bg, c0, bh, c1, bi, c2, c3, bj, bk, bl int32
	var ae, bm, bn, c4, c5, c6, c7, c8, d, bo, L, c9, B, N, bp, bq int32
	var da, br, bs, bt, bu, db, dc, bv, dd, de, df, af, dg, bw, dh, bx int32
	var e, O, di, by, n, dj, dk, dl, bz, bA, dm, bB, bC, dn, do, bD int32
	var dp, dq, dr, ds, P, i, dt, du, bE, dv, bF, dw, bG, dx, dy, bH int32
	var bI, ag, o, p int32
	_, _, _, _, _, _, _ = b2, cv, cw, cx, cQ, c6, dj
	ah = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + 1
	if ai == 4000 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q != 0 {
		goto A
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bL == 0 {
		goto B
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ag = bM
k:
	o = ag
	p = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = o + -1
	return p
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bK, 16915269)
	a = m.M
	goto j
A:
	C = m.G0
	aj = *(*int32)(unsafe.Add(a, uint32(q+788)))
	ak = 8192
	if uint32(aj+ak) < uint32(C) {
		ao = 0
		goto C
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if bJ != 0 {
		am = 1
		an = aj
		goto D
	}
	Fn3722(m, q)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(q+788)))
	am = base.B2i32(uint32(C) <= uint32(al+ak))
	an = al
D:
	ao = am & base.B2i32(uint32(an+-16384) <= uint32(C))
C:
	m.G0 = C
	if ao == 0 {
		goto j
	}
	goto i
B:
	ap = l0 + 88
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aq == 4000 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if r != 0 {
		goto E
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP == 0 {
		goto F
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = bQ
a:
	bo = d + -1
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bo
	L = bo
G:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c9 != 0 {
		o = L
		p = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = L + 1
	if L == 4000 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if B != 0 {
		goto H
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bO, 16915269)
	a = m.M
	goto m
E:
	D = m.G0
	ar = *(*int32)(unsafe.Add(a, uint32(r+788)))
	as = 8192
	if uint32(ar+as) < uint32(D) {
		aw = 0
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r+792)))
	if bN != 0 {
		au = 1
		av = ar
		goto J
	}
	Fn3722(m, r)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(r+788)))
	au = base.B2i32(uint32(D) <= uint32(at+as))
	av = at
J:
	aw = au & base.B2i32(uint32(av+-16384) <= uint32(D))
I:
	m.G0 = D
	if aw == 0 {
		goto m
	}
	goto l
F:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ax != bR {
		R = ax
		goto K
	}
	bS = Fn64(m, l0)
	a = m.M
	if bS < 0 {
		goto L
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = bT
K:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(bU+R<<2)))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bV != 59 {
		az = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = R + 1
	az = ay
M:
	s = az
N:
	aA = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(aA)))
	if s == 0 {
		d = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = S + 1
	if S == 4000 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if t != 0 {
		goto O
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	s = 0
	goto N
p:
	bY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bY == 0 {
		goto P
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = bZ + -1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bX, 16915269)
	a = m.M
	goto p
O:
	E = m.G0
	aB = *(*int32)(unsafe.Add(a, uint32(t+788)))
	aC = 8192
	if uint32(aB+aC) < uint32(E) {
		aG = 0
		goto Q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t+792)))
	if bW != 0 {
		aE = 1
		aF = aB
		goto R
	}
	Fn3722(m, t)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(t+788)))
	aE = base.B2i32(uint32(E) <= uint32(aD+aC))
	aF = aD
R:
	aG = aE & base.B2i32(uint32(aF+-16384) <= uint32(E))
Q:
	m.G0 = E
	if aG == 0 {
		goto p
	}
	goto o
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = Fn2362(m, 4)
	a = m.M
	if aH == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		b1 = *(*int32)(unsafe.Add(a, _consts[0]))
		b2 = Fn1132(m, b1)
		a = m.M
		b3 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
		d = b3 + -1
		goto a
	}
	F = l0 + 60
	b4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b4 != 0 {
		goto S
	}
	T = 0
	j = l0 + 88
	U = l0 + 8
	c = aH
	aI = b0
	b = T
	V = T
	W = T
	u = 1
T:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
	if aJ == 4000 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v != 0 {
		goto U
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = c8 + -1
	goto a
V:
	Fn2365(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	c6 = Fn1132(m, c5)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = c7 + -1
	goto a
r:
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b7 != 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(U)))
	aQ = Fn296(m, l0)
	a = m.M
	if aQ != 0 {
		a2 = aQ
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b9 != 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aR != ca {
		X = aR
		goto W
	}
	cb = Fn64(m, l0)
	a = m.M
	if cb < 0 {
		goto X
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = cc
W:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(cd+X<<2)))
	ce = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ce != 60 {
		aT = 0
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X + 1
	aT = aS
Y:
	f = aT
Z:
	if f == 0 {
		goto e
	}
	w = 0
	cf = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aU = Fn759(m, cf)
	a = m.M
	if aU == w {
		x = w
		goto c
	}
	k = Fn3052(m, aU)
	a = m.M
	if k == 0 {
		x = w
		goto c
	}
	aV = l0 + 20
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	ch = Fn4699(m, cg, k)
	a = m.M
	if -1 < ch {
		goto aa
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aW {
		x = w
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	if aX != 0 {
		x = w
		goto c
	}
	Fn2144(m, k)
	a = m.M
	y = 0
ab:
	if y == 0 {
		goto ac
	}
	co = *(*int32)(unsafe.Add(a, uint32(F)))
	if co == 0 {
		a2 = y
		goto s
	}
ac:
	aY = 0
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = *(*int32)(unsafe.Add(a, uint32(cp+88)))
	if aZ == aY {
		a0 = aY
		goto ad
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	a0 = cq
ad:
	if a0 == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	a1 = l0 + 88
	cr = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cr + -1
af:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aI
	cu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto ag
	}
	cv = Fn4137(m)
	a = m.M
	g = 0
f:
	if g == 0 {
		goto ah
	}
	if b < 1 {
		goto t
	}
	if uint32(b) < 4 {
		a7 = 0
		goto ai
	}
	a3 = 0
	h = a3
	a4 = a3
aj:
	H = 4
	I = g + H
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	J = c + h
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(cy+h))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	cB = *(*int32)(unsafe.Add(a, uint32(J+H)))
	*(*int32)(unsafe.Add(a, uint32(cA+h+H))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(I)))
	a5 = 8
	cD = *(*int32)(unsafe.Add(a, uint32(J+a5)))
	*(*int32)(unsafe.Add(a, uint32(cC+h+a5))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(I)))
	a6 = 12
	cF = *(*int32)(unsafe.Add(a, uint32(J+a6)))
	*(*int32)(unsafe.Add(a, uint32(cE+h+a6))) = cF
	aa = a4 + H
	if b&2147483644 != aa {
		h = h + 16
		a4 = aa
		goto aj
	}
	if b&3 == 0 {
		goto t
	}
	a7 = aa
ai:
	K = a7 << 2
	a8 = W & 3
ak:
	a9 = 4
	cG = *(*int32)(unsafe.Add(a, uint32(g+a9)))
	cH = *(*int32)(unsafe.Add(a, uint32(c+K)))
	*(*int32)(unsafe.Add(a, uint32(cG+K))) = cH
	ba = a8 + -1
	if ba != 0 {
		K = K + a9
		a8 = ba
		goto ak
	}
t:
	Fn2365(m, c)
	a = m.M
	ab = l0 + 88
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI + -1
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bb != cJ {
		ac = bb
		goto al
	}
	cK = Fn64(m, l0)
	a = m.M
	if cK < 0 {
		goto am
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = cL
al:
	cM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(cM+ac<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if cN != 61 {
		bd = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac + 1
	bd = bc
an:
	z = bd
ao:
	if z != 0 {
		goto ap
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ab)))
	d = cO
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, b6, 16915269)
	a = m.M
	goto r
U:
	G = m.G0
	aK = *(*int32)(unsafe.Add(a, uint32(v+788)))
	aL = 8192
	if uint32(aK+aL) < uint32(G) {
		aP = 0
		goto aq
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(v+792)))
	if b5 != 0 {
		aN = 1
		aO = aK
		goto ar
	}
	Fn3722(m, v)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(v+788)))
	aN = base.B2i32(uint32(G) <= uint32(aM+aL))
	aO = aM
ar:
	aP = aN & base.B2i32(uint32(aO+-16384) <= uint32(G))
aq:
	m.G0 = G
	if aP == 0 {
		goto r
	}
	goto q
u:
	if b != u {
		ae = c
		bm = u
		goto as
	}
	bl = Fn2364(m, c, u<<3)
	a = m.M
	if bl == 0 {
		goto V
	}
	ae = bl
	bm = u << 1
as:
	*(*int32)(unsafe.Add(a, uint32(ae+V))) = bk
	bn = 1
	c4 = *(*int32)(unsafe.Add(a, uint32(U)))
	c = ae
	aI = c4
	b = b + bn
	V = V + 4
	W = W + bn
	u = bm
	goto T
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ct + -1
	if y != 0 {
		bk = y
		goto u
	}
	goto af
s:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cs + -1
	bk = a2
	goto u
X:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto Z
c:
	y = x
	goto ab
aa:
	ci = *(*int32)(unsafe.Add(a, uint32(f+12)))
	cj = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ck = *(*int32)(unsafe.Add(a, uint32(f+20)))
	cl = *(*int32)(unsafe.Add(a, uint32(f+24)))
	cm = *(*int32)(unsafe.Add(a, uint32(aV)))
	cn = Fn3506(m, k, 0, ci, cj, ck, cl, cm)
	a = m.M
	x = cn
	goto c
ap:
	ad = 0
	be = Fn149(m, l0, s, g, z, ad)
	a = m.M
	if be == ad {
		A = ad
		goto at
	}
	cS = *(*int32)(unsafe.Add(a, uint32(s+12)))
	cT = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bf = 20
	cU = *(*int32)(unsafe.Add(a, uint32(z+bf)))
	cV = *(*int32)(unsafe.Add(a, uint32(z+24)))
	cW = *(*int32)(unsafe.Add(a, uint32(l0+bf)))
	cX = Fn3504(m, be, cS, cT, cU, cV, cW)
	a = m.M
	A = cX
at:
	if A == 0 {
		goto v
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cY != 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	o = cZ + -1
	p = A
	goto b
ah:
	Fn2365(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cP = *(*int32)(unsafe.Add(a, _consts[0]))
	cQ = Fn1132(m, cP)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = cR + -1
	goto a
ag:
	if b != 0 {
		goto au
	}
	Y = 0
av:
	if !(uint32(Y) < 4294967284) {
		cw = Fn4137(m)
		a = m.M
		g = 0
		goto f
	}
	Z = Y + 12
	l = Fn4698(m, cu, Z)
	a = m.M
	if l != 0 {
		goto aw
	}
	cx = Fn4137(m)
	a = m.M
	g = 0
	goto f
au:
	Y = b<<2 + -4
	goto av
aw:
	if Z == 0 {
		goto ax
	}
	base.MemoryFill(m, l, int32(0), Z)
ax:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = l + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	g = l
	goto f
am:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = 0
	goto ao
v:
	bg = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = *(*int32)(unsafe.Add(a, uint32(c0+88)))
	if bh == bg {
		bi = bg
		goto ay
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = c1
ay:
	if bi != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
		c2 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
		ag = c2 + -1
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bj = c3 + -1
	if A == 0 {
		L = bj
		goto G
	}
	o = bj
	p = A
	goto b
w:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dc != 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bv != dd {
		af = bv
		goto az
	}
	de = Fn64(m, l0)
	a = m.M
	if de < 0 {
		goto aA
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = df
az:
	dg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(dg+af<<2)))
	dh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if dh != 3 {
		bx = 0
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = af + 1
	bx = bw
aB:
	e = bx
aC:
	if e == 0 {
		goto g
	}
	O = 0
	di = *(*int32)(unsafe.Add(a, uint32(e+4)))
	by = Fn759(m, di)
	a = m.M
	if by == O {
		P = O
		goto d
	}
	n = Fn442(m, l0, e)
	a = m.M
	if n != 0 {
		goto aD
	}
	dj = Fn90(m, l0)
	a = m.M
	i = 0
h:
	if i == 0 {
		goto x
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dt != 0 {
		goto x
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	o = du + -1
	p = i
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	db = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, db, 16915269)
	a = m.M
	goto w
H:
	N = m.G0
	bp = *(*int32)(unsafe.Add(a, uint32(B+788)))
	bq = 8192
	if uint32(bp+bq) < uint32(N) {
		bu = 0
		goto aE
	}
	da = *(*int32)(unsafe.Add(a, uint32(B+792)))
	if da != 0 {
		bs = 1
		bt = bp
		goto aF
	}
	Fn3722(m, B)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(B+788)))
	bs = base.B2i32(uint32(N) <= uint32(br+bq))
	bt = br
aF:
	bu = bs & base.B2i32(uint32(bt+-16384) <= uint32(N))
aE:
	m.G0 = N
	if bu == 0 {
		goto w
	}
	goto n
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
	ag = bI
	goto k
aG:
	dy = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bH = dy + -1
	if i != 0 {
		o = bH
		p = i
		goto b
	}
	bI = bH
	goto y
g:
	dx = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	bI = dx + -1
	goto y
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto aC
x:
	bE = 0
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*int32)(unsafe.Add(a, uint32(dv+88)))
	if bF == bE {
		bG = bE
		goto aH
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	bG = dw
aH:
	if bG == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
d:
	i = P
	goto h
aD:
	dk = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dl = Fn4699(m, dk, n)
	a = m.M
	if -1 < dl {
		goto aI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		P = O
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		P = O
		goto d
	}
	Fn2144(m, n)
	a = m.M
	i = 0
	goto h
aI:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dm != 117 {
		bC = 0
		goto z
	}
	bB = Fn75(m, l0, 16787080)
	a = m.M
	if bB != 0 {
		bC = bB
		goto z
	}
	i = 0
	goto h
z:
	dn = *(*int32)(unsafe.Add(a, uint32(e+12)))
	do = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bD = 20
	dp = *(*int32)(unsafe.Add(a, uint32(e+bD)))
	dq = *(*int32)(unsafe.Add(a, uint32(e+24)))
	dr = *(*int32)(unsafe.Add(a, uint32(l0+bD)))
	ds = Fn3506(m, n, bC, dn, do, dp, dq, dr)
	a = m.M
	P = ds
	goto d
}
func Fn341(m *base.Module, l0 int32) int32 {
	a := m.M
	var cN, s, ah, ai, k, t, aj, ak, cO, al, am, an, ao, cP, cQ, c int32
	var cR, ap, aq, l, u, ar, as, cS, at, au, av, aw, cT, cU, ax, v int32
	var cV, cW, cX, B, cY, ay, cZ, az, aA, aB, aC, n, w, aD, aE, c0 int32
	var aF, aG, aH, aI, c1, c2, aJ, C, c3, c4, c5, D, c6, aK, c7, aL int32
	var aM, aN, c8, c9, aO, aP, da, db, dc, E, dd, aQ, de, aR, F, aS int32
	var aT, o, x, aU, aV, df, aW, aX, aY, aZ, dg, dh, a0, G, di, dj int32
	var dk, H, dl, a1, dm, a2, I, dn, a3, do, dp, dq, J, dr, a4, ds int32
	var a5, K, a6, dt, a7, du, a8, y, dv, dw, p, a9, ba, dx, z, dy int32
	var dz, bb, L, dA, bc, dB, dC, q, bd, N, O, be, dD, A, dE, dF int32
	var dG, bf, bg, dH, bh, dI, bi, dJ, bj, bk, dK, dL, bl, dM, dN, dO int32
	var P, dP, bm, dQ, bn, bo, bp, bq, dR, dS, r, dT, Q, dU, dV, dW int32
	var dX, br, dY, dZ, bs, R, d0, S, bt, d1, d2, d3, T, d4, d5, b int32
	var bu, d6, bv, d7, d8, d9, U, ea, bw, eb, bx, h, by, ec, ed, bz int32
	var bA, ee, bB, ef, V, bC, bD, bE, bF, eg, bG, eh, bH, ei, bI, ej int32
	var bJ, ek, el, em, W, en, bK, eo, bL, bM, bN, bO, ep, eq, er, bP int32
	var bQ, bR, es, bS, X, bT, et, eu, bU, ev, ew, ex, Y, ey, bV, ez int32
	var bW, i, bX, bY, eA, eB, eC, bZ, b0, b1, eD, b2, Z, b3, eE, b4 int32
	var eF, eG, b5, b6, eH, b7, eI, aa, b8, b9, ca, cb, eJ, cc, eK, cd int32
	var eL, ce, cf, eM, cg, eN, eO, ch, eP, eQ, eR, ab, eS, ci, eT, cj int32
	var ck, cl, cm, eU, eV, eW, cn, co, ac, eX, eY, eZ, e0, ad, e1, e2 int32
	var e3, j, cp, e4, cq, e5, cr, e6, e7, e8, ae, e9, cs, fa, ct, cu int32
	var cv, cw, fb, fc, fd, af, fe, cx, ff, cy, cz, cA, fg, cB, ag, fh int32
	var d, fi, cC, fj, cD, fk, cE, fl, fm, fn, e, fo, cF, fp, cG, fq int32
	var cH, fr, fs, cI, ft, f, fu, cJ, fv, cK, fw, cL, g, cM, fx int32
	_, _, _, _ = dA, dH, eg, eJ
	cN = m.G0
	s = cN - 16
	m.G0 = s
	ah = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai + 1
	if ai == 4000 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k != 0 {
		goto H
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cQ != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cR = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cR == 0 {
		goto m
	}
	ap = l0 + 88
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq + 1
	if aq == 4000 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto I
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cP = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cP, 16915269)
	a = m.M
	goto l
H:
	t = m.G0
	aj = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ak = 8192
	if uint32(aj+ak) < uint32(t) {
		ao = 0
		goto J
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if cO != 0 {
		am = 1
		an = aj
		goto K
	}
	Fn3722(m, k)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(k+788)))
	am = base.B2i32(uint32(t) <= uint32(al+ak))
	an = al
K:
	ao = am & base.B2i32(uint32(an+-16384) <= uint32(t))
J:
	m.G0 = t
	if ao == 0 {
		goto l
	}
	goto k
c:
	cM = l0 + 88
	fx = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = fx + -1
	m.G0 = s + 16
	return g
a:
	g = 0
	goto c
m:
	ch = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ch != eP {
		ab = ch
		goto L
	}
	eQ = Fn64(m, l0)
	a = m.M
	if eQ < 0 {
		goto M
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = eR
L:
	eS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(eS+ab<<2)))
	eT = *(*int32)(unsafe.Add(a, uint32(ci)))
	if eT != 16 {
		cj = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ab + 1
	cj = ci
N:
	ck = cj
O:
	if ck == 0 {
		goto o
	}
	cl = l0 + 88
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm + 1
	if cm == 4000 {
		goto P
	}
	eU = Fn4805(m)
	a = m.M
	eV = Fn3721(m, eU, 1)
	a = m.M
	if eV == 0 {
		goto Q
	}
P:
	Fn95(m, l0)
	a = m.M
Q:
	eW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eW != 0 {
		goto e
	}
	cn = l0 + 8
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ac = Fn372(m, l0)
	a = m.M
	if ac == 0 {
		goto p
	}
	eX = Fn70(m, l0, 12)
	a = m.M
	if eX == 0 {
		goto p
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eY == 0 {
		j = ac
		goto f
	}
	eZ = Fn4117(m)
	a = m.M
	if eZ == 0 {
		j = ac
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	j = 0
f:
	cp = l0 + 88
	e4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = e4 + -1
	if j == 0 {
		goto o
	}
	cq = Fn332(m, l0)
	a = m.M
	if cq != 0 {
		goto R
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	e5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e5 != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cr != e6 {
		ae = cr
		goto S
	}
	e7 = Fn64(m, l0)
	a = m.M
	if e7 < 0 {
		goto T
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ae = e8
S:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(e9+ae<<2)))
	fa = *(*int32)(unsafe.Add(a, uint32(cs)))
	if fa != 16 {
		ct = 0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae + 1
	ct = cs
U:
	cu = ct
V:
	if cu == 0 {
		goto q
	}
	cv = 12
	cw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fb = *(*int32)(unsafe.Add(a, uint32(l0+cv)))
	if cw != fb {
		af = cw
		goto W
	}
	fc = Fn64(m, l0)
	a = m.M
	if fc < 0 {
		goto X
	}
	fd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = fd
W:
	fe = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(fe+af<<2)))
	ff = *(*int32)(unsafe.Add(a, uint32(cx)))
	if ff != cv {
		cy = 0
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = af + 1
	cy = cx
Y:
	cz = cy
Z:
	if cz == 0 {
		goto q
	}
	cA = Fn339(m, l0)
	a = m.M
	if cA != 0 {
		goto aa
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	fg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fg != 0 {
		goto a
	}
	cB = Fn377(m, l0)
	a = m.M
	if cB == 0 {
		goto ab
	}
	ag = 0
	fh = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = Fn4698(m, fh, 12)
	a = m.M
	if d == ag {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	*(*int32)(unsafe.Add(a, uint32(d+8))) = cB
	*(*int32)(unsafe.Add(a, uint32(d+4))) = ag
ac:
	if d == 0 {
		goto ad
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fi == 0 {
		g = d
		goto c
	}
ad:
	cC = 0
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	cD = *(*int32)(unsafe.Add(a, uint32(fj+88)))
	if cD == cC {
		cE = cC
		goto ae
	}
	fk = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	cE = fk
ae:
	if cE == 0 {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
r:
	cU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cU != 0 {
		goto b
	}
	ax = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(ax)))
	cV = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != cV {
		B = v
		goto af
	}
	cW = Fn64(m, l0)
	a = m.M
	if cW < 0 {
		goto ag
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = cX
af:
	cY = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(cY+B<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cZ != 16 {
		az = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	az = ay
ah:
	aA = az
ai:
	if aA == 0 {
		goto s
	}
	aB = l0 + 88
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC + 1
	if aC == 4000 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto aj
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cT = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cT, 16915269)
	a = m.M
	goto r
I:
	u = m.G0
	ar = *(*int32)(unsafe.Add(a, uint32(l+788)))
	as = 8192
	if uint32(ar+as) < uint32(u) {
		aw = 0
		goto ak
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if cS != 0 {
		au = 1
		av = ar
		goto al
	}
	Fn3722(m, l)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l+788)))
	au = base.B2i32(uint32(u) <= uint32(at+as))
	av = at
al:
	aw = au & base.B2i32(uint32(av+-16384) <= uint32(u))
ak:
	m.G0 = u
	if aw == 0 {
		goto r
	}
	goto n
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	eO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eO != 0 {
		goto a
	}
	goto m
b:
	cg = l0 + 88
	eN = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = eN + -1
	goto u
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	cf = l0 + 88
	eM = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = eM + -1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(ax))) = v
	dL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dL != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bl != dM {
		P = bl
		goto am
	}
	dN = Fn64(m, l0)
	a = m.M
	if dN < 0 {
		goto an
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = dO
am:
	dP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(dP+P<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if dQ != 16 {
		bn = 0
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P + 1
	bn = bm
ao:
	bo = bn
ap:
	if bo == 0 {
		goto i
	}
	bp = l0 + 88
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq + 1
	if bq == 4000 {
		goto aq
	}
	dR = Fn4805(m)
	a = m.M
	dS = Fn3721(m, dR, 1)
	a = m.M
	if dS == 0 {
		goto ar
	}
aq:
	Fn95(m, l0)
	a = m.M
ar:
	r = 0
	dT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dT != 0 {
		b = r
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Q != dU {
		goto v
	}
	dV = Fn64(m, l0)
	a = m.M
	if -1 < dV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = r
d:
	bu = l0 + 88
	d6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = d6 + -1
	if b == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bv != d7 {
		U = bv
		goto at
	}
	d8 = Fn64(m, l0)
	a = m.M
	if d8 < 0 {
		goto au
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = d9
at:
	ea = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(ea+U<<2)))
	eb = *(*int32)(unsafe.Add(a, uint32(bw)))
	if eb != 22 {
		bx = 0
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U + 1
	bx = bw
av:
	h = bx
aw:
	if h == 0 {
		goto i
	}
	by = 0
	ec = *(*int32)(unsafe.Add(a, _consts[2]))
	ed = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bz = 16
	bA = *(*int32)(unsafe.Add(a, uint32(h+bz)))
	ee = *(*int32)(unsafe.Add(a, uint32(h+20)))
	bB = *(*int32)(unsafe.Add(a, uint32(h+24)))
	ef = m.G0
	V = ef - bz
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = by
	bC = -5
	if bA == bC {
		goto ax
	}
	bD = bA + 1
ay:
	bE = -5
	if bB == bE {
		goto az
	}
	bF = bB + 1
aA:
	eg = Fn89(m, l0, ec, ed, bD, ee, bF, 16911376, by)
	a = m.M
	m.G0 = V + 16
	bG = 0
	eh = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = *(*int32)(unsafe.Add(a, uint32(eh+88)))
	if bH == bG {
		bI = bG
		goto aB
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	bI = ei
aB:
	if bI != 0 {
		goto h
	}
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aA = 0
	goto ai
w:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c2 != 0 {
		goto g
	}
	aJ = l0 + 8
	C = *(*int32)(unsafe.Add(a, uint32(aJ)))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if C != c3 {
		D = C
		goto aC
	}
	c4 = Fn64(m, l0)
	a = m.M
	if c4 < 0 {
		goto aD
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = c5
aC:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(c6+D<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if c7 != 11 {
		aL = 0
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D + 1
	aL = aK
aE:
	aM = aL
aF:
	if aM == 0 {
		goto aG
	}
	aN = l0 + 88
	c8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = c8 + -1
aH:
	p = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ba = 17022625
	dx = m.G0
	z = dx - 16
	m.G0 = z
	dy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dy == p {
		goto aI
	}
	dz = Fn4117(m)
	a = m.M
	if dz != 0 {
		goto x
	}
aI:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bb != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	L = 0
	dA = Fn89(m, l0, a9, L, L, L, -1, ba, p)
	a = m.M
x:
	m.G0 = z + 16
	bh = 0
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = *(*int32)(unsafe.Add(a, uint32(dI+88)))
	if bi == bh {
		bj = bh
		goto aK
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	bj = dJ
aK:
	if bj != 0 {
		goto h
	}
	bk = l0 + 88
	dK = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = dK + -1
	goto u
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c1 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, c1, 16915269)
	a = m.M
	goto w
aj:
	w = m.G0
	aD = *(*int32)(unsafe.Add(a, uint32(n+788)))
	aE = 8192
	if uint32(aD+aE) < uint32(w) {
		aI = 0
		goto aL
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if c0 != 0 {
		aG = 1
		aH = aD
		goto aM
	}
	Fn3722(m, n)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(n+788)))
	aG = base.B2i32(uint32(w) <= uint32(aF+aE))
	aH = aF
aM:
	aI = aG & base.B2i32(uint32(aH+-16384) <= uint32(w))
aL:
	m.G0 = w
	if aI == 0 {
		goto w
	}
	goto t
y:
	y = l0 + 88
	dv = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	dw = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = dw + -1
	goto aH
g:
	a7 = l0 + 88
	du = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = du + -1
	goto s
aG:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = C
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c9 != 0 {
		goto g
	}
	aO = 12
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	da = *(*int32)(unsafe.Add(a, uint32(l0+aO)))
	if aP != da {
		E = aP
		goto aN
	}
	db = Fn64(m, l0)
	a = m.M
	if db < 0 {
		goto aO
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = dc
aN:
	dd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(dd+E<<2)))
	de = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if de != aO {
		aR = 0
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	aR = aQ
aP:
	F = aR
aQ:
	if F == 0 {
		goto g
	}
	aS = l0 + 88
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT + 1
	if aT == 4000 {
		goto z
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto aR
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aM = 0
	goto aF
aO:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = 0
	goto aQ
A:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dh != 0 {
		goto B
	}
	a0 = l0 + 8
	G = *(*int32)(unsafe.Add(a, uint32(a0)))
	di = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if G != di {
		H = G
		goto aS
	}
	dj = Fn64(m, l0)
	a = m.M
	if dj < 0 {
		goto aT
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = dk
aS:
	dl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a1 = *(*int32)(unsafe.Add(a, uint32(dl+H<<2)))
	dm = *(*int32)(unsafe.Add(a, uint32(a1)))
	if dm != 11 {
		a2 = 0
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	a2 = a1
aU:
	I = a2
aV:
	if I != 0 {
		a8 = I
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = G
	dn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dn != 0 {
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	do = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if a3 != do {
		J = a3
		goto aW
	}
	dp = Fn64(m, l0)
	a = m.M
	if dp < 0 {
		goto aX
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	J = dq
aW:
	dr = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(dr+J<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ds != 35 {
		a5 = 0
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = J + 1
	a5 = a4
aY:
	K = a5
aZ:
	if K != 0 {
		a8 = K
		goto y
	}
B:
	a6 = l0 + 88
	dt = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = dt + -1
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dg = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, dg, 16915269)
	a = m.M
	goto A
aR:
	x = m.G0
	aU = *(*int32)(unsafe.Add(a, uint32(o+788)))
	aV = 8192
	if uint32(aU+aV) < uint32(x) {
		aZ = 0
		goto a0
	}
	df = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if df != 0 {
		aX = 1
		aY = aU
		goto a1
	}
	Fn3722(m, o)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(o+788)))
	aX = base.B2i32(uint32(x) <= uint32(aW+aV))
	aY = aW
a1:
	aZ = aX & base.B2i32(uint32(aY+-16384) <= uint32(x))
a0:
	m.G0 = x
	if aZ == 0 {
		goto A
	}
	goto z
aT:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = 0
	goto aV
aX:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = 0
	goto aZ
aJ:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if bc != 0 {
		q = bc
		goto a2
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+(bb+-1)<<2)))
	q = dC
a2:
	bd = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if bd != -1 {
		goto a3
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N+4)))
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != be {
		goto a4
	}
	A = 0
j:
	dE = *(*int32)(unsafe.Add(a, uint32(q+24)))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	dF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	dG = *(*int32)(unsafe.Add(a, uint32(q+20)))
	bf = dE + 1
	if bf != 0 {
		goto a5
	}
	bg = -1
a6:
	dH = Fn89(m, l0, a9, dF, A, dG, bg, ba, p)
	a = m.M
	goto x
a3:
	A = bd + 1
	goto j
a4:
	if be == 0 {
		A = O - 0
		goto j
	}
	dD = *(*int32)(unsafe.Add(a, uint32(N+2708)))
	A = O - dD
	goto j
a5:
	bg = bf
	goto a6
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
	ej = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ej != 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ek = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bJ != ek {
		W = bJ
		goto a7
	}
	el = Fn64(m, l0)
	a = m.M
	if el < 0 {
		goto a8
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = em
a7:
	en = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(en+W<<2)))
	eo = *(*int32)(unsafe.Add(a, uint32(bK)))
	if eo != 16 {
		bL = 0
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W + 1
	bL = bK
a9:
	bM = bL
ba:
	if bM == 0 {
		goto b
	}
	bN = l0 + 88
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO + 1
	if bO == 4000 {
		goto bb
	}
	ep = Fn4805(m)
	a = m.M
	eq = Fn3721(m, ep, 1)
	a = m.M
	if eq == 0 {
		goto bc
	}
bb:
	Fn95(m, l0)
	a = m.M
bc:
	er = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if er != 0 {
		goto C
	}
	bP = l0 + 8
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn336(m, l0)
	a = m.M
	if bR != 0 {
		X = bR
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	es = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if es != 0 {
		goto C
	}
	bS = Fn70(m, l0, 12)
	a = m.M
	if bS != 0 {
		X = bS
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bQ
C:
	X = 0
D:
	bT = l0 + 88
	et = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = et + -1
	if X == 0 {
		goto b
	}
	eu = Fn332(m, l0)
	a = m.M
	if eu == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ev = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bU != ev {
		Y = bU
		goto bd
	}
	ew = Fn64(m, l0)
	a = m.M
	if ew < 0 {
		goto be
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = ex
bd:
	ey = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(ey+Y<<2)))
	ez = *(*int32)(unsafe.Add(a, uint32(bV)))
	if ez != 16 {
		bW = 0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Y + 1
	bW = bV
bf:
	i = bW
bg:
	if i == 0 {
		goto b
	}
	bX = l0 + 88
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY + 1
	if bY == 4000 {
		goto bh
	}
	eA = Fn4805(m)
	a = m.M
	eB = Fn3721(m, eA, 1)
	a = m.M
	if eB == 0 {
		goto bi
	}
bh:
	Fn95(m, l0)
	a = m.M
bi:
	eC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eC != 0 {
		goto E
	}
	bZ = l0 + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = Fn336(m, l0)
	a = m.M
	if b1 != 0 {
		Z = b1
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	eD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eD != 0 {
		goto E
	}
	b2 = Fn70(m, l0, 12)
	a = m.M
	if b2 != 0 {
		Z = b2
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b0
E:
	Z = 0
F:
	b3 = l0 + 88
	eE = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = eE + -1
	if Z == 0 {
		goto b
	}
	b4 = 0
	eF = *(*int32)(unsafe.Add(a, _consts[2]))
	eG = *(*int32)(unsafe.Add(a, uint32(i+12)))
	b5 = 16
	b6 = *(*int32)(unsafe.Add(a, uint32(i+b5)))
	eH = *(*int32)(unsafe.Add(a, uint32(i+20)))
	b7 = *(*int32)(unsafe.Add(a, uint32(i+24)))
	eI = m.G0
	aa = eI - b5
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = b4
	b8 = -5
	if b6 == b8 {
		goto bj
	}
	b9 = b6 + 1
bk:
	ca = -5
	if b7 == ca {
		goto bl
	}
	cb = b7 + 1
bm:
	eJ = Fn89(m, l0, eF, eG, b9, eH, cb, 16934901, b4)
	a = m.M
	m.G0 = aa + 16
	cc = 0
	eK = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = *(*int32)(unsafe.Add(a, uint32(eK+88)))
	if cd == cc {
		ce = cc
		goto bn
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cd+4)))
	ce = eL
bn:
	if ce == 0 {
		goto b
	}
	goto h
an:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bo = 0
	goto ap
v:
	dX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	br = *(*int32)(unsafe.Add(a, uint32(dX+Q<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(br+16)))
	dZ = *(*int32)(unsafe.Add(a, uint32(br+12)))
	bs = Fn74(m, l0)
	a = m.M
	if bs == 0 {
		goto bo
	}
	R = Fn76(m, l0)
	a = m.M
	if R == 0 {
		b = r
		goto d
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	S = 0
	bt = 20
	d1 = *(*int32)(unsafe.Add(a, uint32(R+bt)))
	d2 = *(*int32)(unsafe.Add(a, uint32(R+24)))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+bt)))
	T = Fn3517(m, d0, S, S, dZ, dY, d1, d2, d3)
	a = m.M
	if T == S {
		goto bp
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d4 == 0 {
		b = T
		goto d
	}
bp:
	d5 = Fn4117(m)
	a = m.M
	if d5 == 0 {
		b = T
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto d
as:
	dW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dW != 0 {
		b = r
		goto d
	}
	goto v
bo:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
	b = r
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto aw
ax:
	bD = bC
	goto ay
az:
	bF = bE
	goto aA
a8:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bM = 0
	goto ba
be:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto bg
bj:
	b9 = b8
	goto bk
bl:
	cb = ca
	goto bm
ab:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
aa:
	fr = Fn377(m, l0)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fs == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
R:
	fl = Fn377(m, l0)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fm == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ck = 0
	goto O
p:
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	e0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e0 != 0 {
		goto e
	}
	ad = Fn372(m, l0)
	a = m.M
	if ad == 0 {
		goto G
	}
	e1 = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if e1 == 0 {
		goto G
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e2 == 0 {
		j = ad
		goto f
	}
	e3 = Fn4117(m)
	a = m.M
	if e3 == 0 {
		j = ad
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = co
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cu = 0
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cz = 0
	goto Z
br:
	fn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn4698(m, fn, 12)
	a = m.M
	if e == 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e+8))) = fl
	*(*int32)(unsafe.Add(a, uint32(e+4))) = cq
bs:
	if e == 0 {
		goto bt
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fo == 0 {
		g = e
		goto c
	}
bt:
	cF = 0
	fp = *(*int32)(unsafe.Add(a, _consts[0]))
	cG = *(*int32)(unsafe.Add(a, uint32(fp+88)))
	if cG == cF {
		cH = cF
		goto bu
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	cH = fq
bu:
	if cH == 0 {
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
bq:
	cI = 0
	ft = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn4698(m, ft, 12)
	a = m.M
	if f == cI {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	*(*int32)(unsafe.Add(a, uint32(f+8))) = fr
	*(*int32)(unsafe.Add(a, uint32(f+4))) = cA
bv:
	if f == 0 {
		goto bw
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fu == 0 {
		g = f
		goto c
	}
bw:
	cJ = 0
	fv = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*int32)(unsafe.Add(a, uint32(fv+88)))
	if cK == cJ {
		cL = cJ
		goto bx
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	cL = fw
bx:
	if cL == 0 {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
}
func Fn624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ar, g, as, y, bZ, at, au, Q, z, b0, av, A, B, b1, aw, ax int32
	var R, S, ay, T, b2, az, U, aA, f, C, aB, aC, aD, aE, V, D int32
	var aF, aG, aH, aI, aJ, aK, E, aL, W, X, Y, aM, aN, aO, aP, aQ int32
	var aR, aS, F, Z, aT, aU, aV, e, l, b3, aW, b4, aX, n, b5, b6 int32
	var aY, b7, aZ, a0, a1, G, o, a2, a3, a4, a5, b8, a6, aa, a7, b9 int32
	var ca, H, a8, a9, ba, bb, ab, ac, bc, bd, I, cb, be, p, bf, q int32
	var bg, bh, bi, bj, ad, ae, r, bk, bl, bm, bn, bo, bp, bq, af, br int32
	var bs, ag, bt, bu, bv, i, ah, cc, J, cd, ce, cf, bw, cg, bx, ai int32
	var by, bz, bA, bB, bC, bD, K, bE, aj, L, ch, ci, cj, ck, ak, al int32
	var bF, bG, bH, am, bI, cl, bJ, bK, b, bL, cm, s, bM, bN, t, cn int32
	var u, bO, bP, v, co, w, bQ, bR, bS, x, cp, bT, h, c, d, cq int32
	var N, an, cr, bU, bV, bW, ao, ap, O, j, k, P, bX, cs, bY, aq int32
	ar = -1
	if l1 < l3 {
		b = ar
		goto a
	}
	if 1 < l3 {
		goto n
	}
	if l3 != 1 {
		b = ar
		goto a
	}
	switch l5 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l4 == 2147483647 {
		goto q
	}
	S = l0
	ay = l1
	T = 0
r:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if b2 != R&255 {
		U = T
		goto h
	}
	az = T + 1
	if az != l4 {
		U = az
		goto h
	}
	return l4
s:
	bL = 0
	if l0&3 == bL {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cm != g&255 {
		goto t
	}
	j = l0
	k = l1
c:
	P = j
	bX = k
u:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cs != g&255 {
		goto v
	}
	aq = P
w:
	if aq != 0 {
		goto x
	}
	return -1
a:
	return b
q:
	bA = 3
	bB = l1 & bA
	bC = 0
	if uint32(l1+-1) < uint32(bA) {
		bF = bC
		bG = bC
		goto y
	}
	bD = 0
	K = R & 255
	bE = bD
	aj = bD
z:
	L = l0 + aj
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	ak = bE + base.B2i32(ch == K) + base.B2i32(ci == K) + base.B2i32(cj == K) + base.B2i32(ck == K)
	al = aj + 4
	if l1&-4 != al {
		bE = ak
		aj = al
		goto z
	}
	if bB == 0 {
		b = ak
		goto a
	}
	bF = ak
	bG = al
y:
	bH = bF
	am = l0 + bG
	bI = bB
A:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bJ = bH + base.B2i32(cl == R&255)
	bK = bI + -1
	if bK != 0 {
		bH = bJ
		am = am + 1
		bI = bK
		goto A
	}
	b = bJ
	goto a
n:
	if l5 == 2 {
		goto B
	}
	if l1 < 2500 {
		goto j
	}
	if uint32(l3) < 6 {
		goto j
	}
	if base.B2i32(uint32(l1) < 30000)&base.B2i32(uint32(l3) < 100) == 0 {
		goto C
	}
j:
	f = l3 + -1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2+f))))
	aB = 0
	if l3 == 2 {
		Y = aB
		aM = aB
		aN = f
		goto D
	}
	aC = -2
	aD = 0
	aE = C & 255
	V = l3 + aC
	D = aD
	aF = aD
	aG = f
E:
	aH = l2 + D
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI == aE {
		goto F
	}
	aJ = aG
G:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aH+1))))
	if aK == aE {
		goto H
	}
	E = aJ
I:
	aL = 1
	W = int32(int64(aL<<(uint(aK)%32)) | int64(int32(int64(aL<<(uint(aI)%32))|int64(aF))))
	X = D + 2
	if f&aC != X {
		V = V + -2
		D = X
		aF = W
		aG = E
		goto E
	}
	if f&1 == 0 {
		aQ = W
		aR = E
		goto J
	}
	Y = X
	aM = W
	aN = E
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2+Y))))
	if aO == C&255 {
		goto K
	}
	aP = aN
L:
	aQ = int32(int64(int32(1)<<(uint(aO)%32)) | int64(aM))
	aR = aP
J:
	aS = 0
	F = l1 - l3
	if F < aS {
		a3 = aS
		goto M
	}
	Z = l0 + f
	aT = int32(int64(aQ) | int64(int32(1)<<(uint(C)%32)))
	aU = l3 + -1
	aV = 0
	e = aV
	l = aV
N:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+e))))
	if b3 == C&255 {
		goto O
	}
	aW = e + 1
	if F < aW {
		G = e
		o = l
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aW))))
	if int32(uint32(aT)>>(uint(b4)%32))&1 != 0 {
		goto P
	}
	aX = l3
Q:
	G = aX + e
	o = l
e:
	a2 = G + 1
	if a2 <= F {
		e = a2
		l = o
		goto N
	}
	a3 = o
M:
	if l5 != 0 {
		goto R
	}
	a4 = a3
S:
	return a4
p:
	au = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if l1 < 16 {
		goto T
	}
	Q = 0
	if l1 == Q {
		A = Q
		goto f
	}
	z = l1
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+z))))
	if b0 == au&255 {
		goto V
	}
	av = z + -1
	if av == 0 {
		A = Q
		goto f
	}
	z = av
	goto U
o:
	g = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if 15 < l1 {
		goto s
	}
	as = -1
	if uint32(l0+l1) <= uint32(l0) {
		b = as
		goto a
	}
	y = 0
W:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+y))))
	if bZ == g&255 {
		return y
	}
	at = y + 1
	if l1 != at {
		y = at
		goto W
	}
	b = as
	goto a
T:
	if uint32(l0) < uint32(l0+l1) {
		goto X
	}
	return -1
Y:
	return A - l0
Z:
	if A != 0 {
		goto Y
	}
	return -1
f:
	goto Z
V:
	A = l0 + z + -1
	goto f
X:
	B = l1 + -1
aa:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	if b1 == au&255 {
		goto ab
	}
	aw = -1
	ax = B + aw
	if uint32(l0+ax+1) <= uint32(l0) {
		b = aw
		goto a
	}
	B = ax
	goto aa
ab:
	return B
h:
	aA = ay + -1
	if aA != 0 {
		S = S + 1
		ay = aA
		T = U
		goto r
	}
	b = U
	goto a
B:
	be = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bf = be << (uint(p) % 32)
	q = l3 + -1
	if q&be != 0 {
		goto ac
	}
	bj = q
	ad = bf
	ae = q
ad:
	if l3 == 2 {
		ag = ad
		bt = ae
		goto ae
	}
	r = bj
	bk = ad
	bl = ae
af:
	bm = r + -2
	bn = l2 + r
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if bo == p {
		goto ag
	}
	bp = bl
ah:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bn+-1))))
	if bq == p {
		goto ai
	}
	af = bp
aj:
	br = 1
	bs = int32(int64(br<<(uint(bq)%32)) | int64(int32(int64(br<<(uint(bo)%32))|int64(bk))))
	if 2 < r {
		r = bm
		bk = bs
		bl = af
		goto af
	}
	ag = bs
	bt = af
ae:
	bu = l1 - l3
	if 0 <= bu {
		goto ak
	}
	return -1
C:
	a5 = 2
	if uint32(int32(uint32(l1)>>(uint(a5)%32))) <= uint32(int32(uint32(l3)>>(uint(a5)%32))*3) {
		goto al
	}
	if l5 != 1 {
		goto am
	}
	b8 = m.G0
	a6 = 96
	aa = b8 - a6
	m.G0 = aa
	a7 = aa + 8
	Fn638(m, l2, l3, a7)
	a = m.M
	b9 = Fn639(m, l0, l1, a7)
	a = m.M
	m.G0 = aa + a6
	return b9
F:
	aJ = V
	goto G
H:
	E = f + (D ^ -2)
	goto I
K:
	aP = f + (Y ^ -1)
	goto L
O:
	n = 0
an:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e+n))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	if b5 == b6 {
		goto ao
	}
	if aU == n {
		goto k
	}
	aY = e + 1
	if F < aY {
		goto ap
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aY))))
	if int32(uint32(aT)>>(uint(b7)%32))&1 == 0 {
		aZ = l3
		goto aq
	}
ap:
	aZ = aR
aq:
	G = aZ + e
	o = l
	goto e
P:
	aX = 0
	goto Q
k:
	if l5 != 0 {
		b = e
		goto a
	}
	a1 = l + 1
	if a1 != l4 {
		goto ar
	}
	return l4
ao:
	a0 = n + 1
	if aU != a0 {
		n = a0
		goto an
	}
	goto k
ar:
	G = e + f
	o = a1
	goto e
R:
	a4 = -1
	goto S
al:
	cb = Fn637(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	return cb
am:
	ca = m.G0
	H = ca - 96
	m.G0 = H
	a8 = H + 8
	Fn638(m, l2, l3, a8)
	a = m.M
	a9 = Fn639(m, l0, l1, a8)
	a = m.M
	if a9 != -1 {
		goto as
	}
	I = 0
g:
	m.G0 = H + 96
	return I
as:
	if l4 == 1 {
		I = l4
		goto g
	}
	ba = 0
	bb = a9
	ab = 1
at:
	ac = ba + l3 + bb
	bc = Fn639(m, l0+ac, l1-ac, H+8)
	a = m.M
	if bc == -1 {
		goto au
	}
	bd = ab + 1
	if l4 == bd {
		I = l4
		goto g
	}
	ba = ac
	bb = bc
	ab = bd
	goto at
au:
	I = ab
	goto g
ac:
	bg = l3 + -2
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l2+q))))
	if bh == p {
		goto av
	}
	bi = q
aw:
	bj = bg
	ad = int32(int64(int32(1)<<(uint(bh)%32)) | int64(bf))
	ae = bi
	goto ad
av:
	bi = bg
	goto aw
ag:
	bp = r + -1
	goto ah
ai:
	af = bm
	goto aj
ak:
	bv = -1
	i = bu
ax:
	ah = l0 + i
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cc != p {
		goto ay
	}
	J = l3
az:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bv+i+J))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bv+J))))
	if cd == ce {
		goto aA
	}
	if i == 0 {
		goto aB
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ah+-1))))
	if int32(uint32(ag)>>(uint(cf)%32))&1 == 0 {
		ai = l3
		goto l
	}
aB:
	ai = bt
l:
	by = -1
	bz = i - ai
	if 0 < bz {
		i = bz + by
		goto ax
	}
	b = by
	goto a
ay:
	if i != 0 {
		goto aC
	}
	return -1
aD:
	b = i
	goto a
aA:
	bw = J + -1
	if 1 < bw {
		J = bw
		goto az
	}
	goto aD
aC:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ah+-1))))
	if int32(uint32(ag)>>(uint(cg)%32))&1 != 0 {
		goto aE
	}
	bx = l3
aF:
	ai = bx
	goto l
aE:
	bx = 0
	goto aF
x:
	return aq - l0
d:
	aq = 0
	goto w
b:
	if h == 0 {
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cq == g&255 {
		ap = c
		O = d
		goto m
	}
	if uint32(d) < 4 {
		ap = c
		O = d
		goto m
	}
	N = c
	an = d
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	bU = cr ^ g&255*16843009
	bV = -2139062144
	if (16843008-bU|bU)&bV != bV {
		j = N
		k = an
		goto c
	}
	bW = N + 4
	ao = an + -4
	if 3 < uint32(ao) {
		N = bW
		an = ao
		goto aG
	}
	ap = bW
	O = ao
m:
	if O == 0 {
		goto d
	}
	j = ap
	k = O
	goto c
i:
	h = base.B2i32(l1 != bL)
	c = l0
	d = l1
	goto b
t:
	s = l1 + -1
	bM = 0
	bN = base.B2i32(s != bM)
	t = l0 + 1
	if t&3 == bM {
		h = bN
		c = t
		d = s
		goto b
	}
	if s == 0 {
		h = bN
		c = t
		d = s
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cn == g&255 {
		j = t
		k = s
		goto c
	}
	u = l1 + -2
	bO = 0
	bP = base.B2i32(u != bO)
	v = l0 + 2
	if v&3 == bO {
		h = bP
		c = v
		d = u
		goto b
	}
	if u == 0 {
		h = bP
		c = v
		d = u
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if co == g&255 {
		j = v
		k = u
		goto c
	}
	w = l1 + -3
	bQ = 0
	bR = base.B2i32(w != bQ)
	bS = 3
	x = l0 + bS
	if x&bS == bQ {
		h = bR
		c = x
		d = w
		goto b
	}
	if w == 0 {
		h = bR
		c = x
		d = w
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cp == g&255 {
		j = x
		k = w
		goto c
	}
	bT = l1 + -4
	h = base.B2i32(bT != 0)
	c = l0 + 4
	d = bT
	goto b
v:
	bY = bX + -1
	if bY != 0 {
		P = P + 1
		bX = bY
		goto u
	}
	goto d
	goto d
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Q, g, as, y, bZ, at, au, R, z, b0, av, A, B, b1, aw, ax int32
	var S, T, ay, U, b2, az, V, aA, f, C, aB, aC, aD, aE, W, D int32
	var aF, aG, aH, aI, aJ, aK, E, aL, X, Y, Z, aM, aN, aO, aP, aQ int32
	var aR, aS, F, aa, aT, aU, aV, e, l, b3, aW, b4, aX, n, b5, b6 int32
	var aY, b7, aZ, a0, a1, G, o, a2, a3, a4, a5, b8, a6, ab, a7, b9 int32
	var ca, H, a8, a9, ba, bb, ac, ad, bc, bd, I, cb, be, p, bf, q int32
	var bg, bh, bi, bj, ae, af, r, bk, bl, bm, bn, bo, bp, bq, ag, br int32
	var bs, ah, bt, bu, bv, i, ai, cc, J, cd, ce, cf, bw, cg, bx, aj int32
	var by, bz, bA, bB, bC, bD, K, bE, ak, L, ch, ci, cj, ck, al, am int32
	var bF, bG, bH, an, bI, cl, bJ, bK, b, bL, cm, s, bM, bN, t, cn int32
	var u, bO, bP, v, co, w, bQ, bR, bS, x, cp, bT, h, c, d, cq int32
	var N, ao, cr, bU, bV, bW, ap, aq, O, j, k, P, bX, cs, bY, ar int32
	Q = -1
	if l1 < l3 {
		b = Q
		goto a
	}
	if l5|l4 == 0 {
		b = Q
		goto a
	}
	if 1 < l3 {
		goto n
	}
	if l3 != 1 {
		b = Q
		goto a
	}
	switch l5 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l4 == 2147483647 {
		goto q
	}
	T = l0
	ay = l1
	U = 0
r:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if b2 != S&255 {
		V = U
		goto h
	}
	az = U + 1
	if az != l4 {
		V = az
		goto h
	}
	return l4
s:
	bL = 0
	if l0&3 == bL {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cm != g&255 {
		goto t
	}
	j = l0
	k = l1
c:
	P = j
	bX = k
u:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cs != g&255 {
		goto v
	}
	ar = P
w:
	if ar != 0 {
		goto x
	}
	return -1
a:
	return b
q:
	bA = 3
	bB = l1 & bA
	bC = 0
	if uint32(l1+-1) < uint32(bA) {
		bF = bC
		bG = bC
		goto y
	}
	bD = 0
	K = S & 255
	bE = bD
	ak = bD
z:
	L = l0 + ak
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	al = bE + base.B2i32(ch == K) + base.B2i32(ci == K) + base.B2i32(cj == K) + base.B2i32(ck == K)
	am = ak + 4
	if l1&-4 != am {
		bE = al
		ak = am
		goto z
	}
	if bB == 0 {
		b = al
		goto a
	}
	bF = al
	bG = am
y:
	bH = bF
	an = l0 + bG
	bI = bB
A:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bJ = bH + base.B2i32(cl == S&255)
	bK = bI + -1
	if bK != 0 {
		bH = bJ
		an = an + 1
		bI = bK
		goto A
	}
	b = bJ
	goto a
n:
	if l5 == 2 {
		goto B
	}
	if l1 < 2500 {
		goto j
	}
	if uint32(l3) < 6 {
		goto j
	}
	if base.B2i32(uint32(l1) < 30000)&base.B2i32(uint32(l3) < 100) == 0 {
		goto C
	}
j:
	f = l3 + -1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2+f))))
	aB = 0
	if l3 == 2 {
		Z = aB
		aM = aB
		aN = f
		goto D
	}
	aC = -2
	aD = 0
	aE = C & 255
	W = l3 + aC
	D = aD
	aF = aD
	aG = f
E:
	aH = l2 + D
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI == aE {
		goto F
	}
	aJ = aG
G:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aH+1))))
	if aK == aE {
		goto H
	}
	E = aJ
I:
	aL = 1
	X = int32(int64(aL<<(uint(aK)%32)) | int64(int32(int64(aL<<(uint(aI)%32))|int64(aF))))
	Y = D + 2
	if f&aC != Y {
		W = W + -2
		D = Y
		aF = X
		aG = E
		goto E
	}
	if f&1 == 0 {
		aQ = X
		aR = E
		goto J
	}
	Z = Y
	aM = X
	aN = E
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2+Z))))
	if aO == C&255 {
		goto K
	}
	aP = aN
L:
	aQ = int32(int64(int32(1)<<(uint(aO)%32)) | int64(aM))
	aR = aP
J:
	aS = 0
	F = l1 - l3
	if F < aS {
		a3 = aS
		goto M
	}
	aa = l0 + f
	aT = int32(int64(aQ) | int64(int32(1)<<(uint(C)%32)))
	aU = l3 + -1
	aV = 0
	e = aV
	l = aV
N:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+e))))
	if b3 == C&255 {
		goto O
	}
	aW = e + 1
	if F < aW {
		G = e
		o = l
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aW))))
	if int32(uint32(aT)>>(uint(b4)%32))&1 != 0 {
		goto P
	}
	aX = l3
Q:
	G = aX + e
	o = l
e:
	a2 = G + 1
	if a2 <= F {
		e = a2
		l = o
		goto N
	}
	a3 = o
M:
	if l5 != 0 {
		goto R
	}
	a4 = a3
S:
	return a4
p:
	au = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if l1 < 16 {
		goto T
	}
	R = 0
	if l1 == R {
		A = R
		goto f
	}
	z = l1
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+z))))
	if b0 == au&255 {
		goto V
	}
	av = z + -1
	if av == 0 {
		A = R
		goto f
	}
	z = av
	goto U
o:
	g = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if 15 < l1 {
		goto s
	}
	as = -1
	if uint32(l0+l1) <= uint32(l0) {
		b = as
		goto a
	}
	y = 0
W:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+y))))
	if bZ == g&255 {
		return y
	}
	at = y + 1
	if l1 != at {
		y = at
		goto W
	}
	b = as
	goto a
T:
	if uint32(l0) < uint32(l0+l1) {
		goto X
	}
	return -1
Y:
	return A - l0
Z:
	if A != 0 {
		goto Y
	}
	return -1
f:
	goto Z
V:
	A = l0 + z + -1
	goto f
X:
	B = l1 + -1
aa:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	if b1 == au&255 {
		goto ab
	}
	aw = -1
	ax = B + aw
	if uint32(l0+ax+1) <= uint32(l0) {
		b = aw
		goto a
	}
	B = ax
	goto aa
ab:
	return B
h:
	aA = ay + -1
	if aA != 0 {
		T = T + 1
		ay = aA
		U = V
		goto r
	}
	b = V
	goto a
B:
	be = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bf = be << (uint(p) % 32)
	q = l3 + -1
	if q&be != 0 {
		goto ac
	}
	bj = q
	ae = bf
	af = q
ad:
	if l3 == 2 {
		ah = ae
		bt = af
		goto ae
	}
	r = bj
	bk = ae
	bl = af
af:
	bm = r + -2
	bn = l2 + r
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if bo == p {
		goto ag
	}
	bp = bl
ah:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bn+-1))))
	if bq == p {
		goto ai
	}
	ag = bp
aj:
	br = 1
	bs = int32(int64(br<<(uint(bq)%32)) | int64(int32(int64(br<<(uint(bo)%32))|int64(bk))))
	if 2 < r {
		r = bm
		bk = bs
		bl = ag
		goto af
	}
	ah = bs
	bt = ag
ae:
	bu = l1 - l3
	if 0 <= bu {
		goto ak
	}
	return -1
C:
	a5 = 2
	if uint32(int32(uint32(l1)>>(uint(a5)%32))) <= uint32(int32(uint32(l3)>>(uint(a5)%32))*3) {
		goto al
	}
	if l5 != 1 {
		goto am
	}
	b8 = m.G0
	a6 = 96
	ab = b8 - a6
	m.G0 = ab
	a7 = ab + 8
	Fn735(m, l2, l3, a7)
	a = m.M
	b9 = Fn736(m, l0, l1, a7)
	a = m.M
	m.G0 = ab + a6
	return b9
F:
	aJ = W
	goto G
H:
	E = f + (D ^ -2)
	goto I
K:
	aP = f + (Z ^ -1)
	goto L
O:
	n = 0
an:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e+n))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	if b5 == b6 {
		goto ao
	}
	if aU == n {
		goto k
	}
	aY = e + 1
	if F < aY {
		goto ap
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aY))))
	if int32(uint32(aT)>>(uint(b7)%32))&1 == 0 {
		aZ = l3
		goto aq
	}
ap:
	aZ = aR
aq:
	G = aZ + e
	o = l
	goto e
P:
	aX = 0
	goto Q
k:
	if l5 != 0 {
		b = e
		goto a
	}
	a1 = l + 1
	if a1 != l4 {
		goto ar
	}
	return l4
ao:
	a0 = n + 1
	if aU != a0 {
		n = a0
		goto an
	}
	goto k
ar:
	G = e + f
	o = a1
	goto e
R:
	a4 = -1
	goto S
al:
	cb = Fn734(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	return cb
am:
	ca = m.G0
	H = ca - 96
	m.G0 = H
	a8 = H + 8
	Fn735(m, l2, l3, a8)
	a = m.M
	a9 = Fn736(m, l0, l1, a8)
	a = m.M
	if a9 != -1 {
		goto as
	}
	I = 0
g:
	m.G0 = H + 96
	return I
as:
	if l4 == 1 {
		I = l4
		goto g
	}
	ba = 0
	bb = a9
	ac = 1
at:
	ad = ba + l3 + bb
	bc = Fn736(m, l0+ad, l1-ad, H+8)
	a = m.M
	if bc == -1 {
		goto au
	}
	bd = ac + 1
	if l4 == bd {
		I = l4
		goto g
	}
	ba = ad
	bb = bc
	ac = bd
	goto at
au:
	I = ac
	goto g
ac:
	bg = l3 + -2
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l2+q))))
	if bh == p {
		goto av
	}
	bi = q
aw:
	bj = bg
	ae = int32(int64(int32(1)<<(uint(bh)%32)) | int64(bf))
	af = bi
	goto ad
av:
	bi = bg
	goto aw
ag:
	bp = r + -1
	goto ah
ai:
	ag = bm
	goto aj
ak:
	bv = -1
	i = bu
ax:
	ai = l0 + i
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cc != p {
		goto ay
	}
	J = l3
az:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bv+i+J))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bv+J))))
	if cd == ce {
		goto aA
	}
	if i == 0 {
		goto aB
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ai+-1))))
	if int32(uint32(ah)>>(uint(cf)%32))&1 == 0 {
		aj = l3
		goto l
	}
aB:
	aj = bt
l:
	by = -1
	bz = i - aj
	if 0 < bz {
		i = bz + by
		goto ax
	}
	b = by
	goto a
ay:
	if i != 0 {
		goto aC
	}
	return -1
aD:
	b = i
	goto a
aA:
	bw = J + -1
	if 1 < bw {
		J = bw
		goto az
	}
	goto aD
aC:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ai+-1))))
	if int32(uint32(ah)>>(uint(cg)%32))&1 != 0 {
		goto aE
	}
	bx = l3
aF:
	aj = bx
	goto l
aE:
	bx = 0
	goto aF
x:
	return ar - l0
d:
	ar = 0
	goto w
b:
	if h == 0 {
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cq == g&255 {
		aq = c
		O = d
		goto m
	}
	if uint32(d) < 4 {
		aq = c
		O = d
		goto m
	}
	N = c
	ao = d
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	bU = cr ^ g&255*16843009
	bV = -2139062144
	if (16843008-bU|bU)&bV != bV {
		j = N
		k = ao
		goto c
	}
	bW = N + 4
	ap = ao + -4
	if 3 < uint32(ap) {
		N = bW
		ao = ap
		goto aG
	}
	aq = bW
	O = ap
m:
	if O == 0 {
		goto d
	}
	j = aq
	k = O
	goto c
i:
	h = base.B2i32(l1 != bL)
	c = l0
	d = l1
	goto b
t:
	s = l1 + -1
	bM = 0
	bN = base.B2i32(s != bM)
	t = l0 + 1
	if t&3 == bM {
		h = bN
		c = t
		d = s
		goto b
	}
	if s == 0 {
		h = bN
		c = t
		d = s
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cn == g&255 {
		j = t
		k = s
		goto c
	}
	u = l1 + -2
	bO = 0
	bP = base.B2i32(u != bO)
	v = l0 + 2
	if v&3 == bO {
		h = bP
		c = v
		d = u
		goto b
	}
	if u == 0 {
		h = bP
		c = v
		d = u
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if co == g&255 {
		j = v
		k = u
		goto c
	}
	w = l1 + -3
	bQ = 0
	bR = base.B2i32(w != bQ)
	bS = 3
	x = l0 + bS
	if x&bS == bQ {
		h = bR
		c = x
		d = w
		goto b
	}
	if w == 0 {
		h = bR
		c = x
		d = w
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cp == g&255 {
		j = x
		k = w
		goto c
	}
	bT = l1 + -4
	h = base.B2i32(bT != 0)
	c = l0 + 4
	d = bT
	goto b
v:
	bY = bX + -1
	if bY != 0 {
		P = P + 1
		bX = bY
		goto u
	}
	goto d
	goto d
}
func Fn761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Q, g, as, y, bZ, at, au, R, z, b0, av, A, B, b1, aw, ax int32
	var S, T, ay, U, b2, az, V, aA, f, C, aB, aC, aD, aE, W, D int32
	var aF, aG, aH, aI, aJ, aK, E, aL, X, Y, Z, aM, aN, aO, aP, aQ int32
	var aR, aS, F, aa, aT, aU, aV, e, l, b3, aW, b4, aX, n, b5, b6 int32
	var aY, b7, aZ, a0, a1, G, o, a2, a3, a4, a5, b8, a6, ab, a7, b9 int32
	var ca, H, a8, a9, ba, bb, ac, ad, bc, bd, I, cb, be, p, bf, q int32
	var bg, bh, bi, bj, ae, af, r, bk, bl, bm, bn, bo, bp, bq, ag, br int32
	var bs, ah, bt, bu, bv, i, ai, cc, J, cd, ce, cf, bw, cg, bx, aj int32
	var by, bz, bA, bB, bC, bD, K, bE, ak, L, ch, ci, cj, ck, al, am int32
	var bF, bG, bH, an, bI, cl, bJ, bK, b, bL, cm, s, bM, bN, t, cn int32
	var u, bO, bP, v, co, w, bQ, bR, bS, x, cp, bT, h, c, d, cq int32
	var N, ao, cr, bU, bV, bW, ap, aq, O, j, k, P, bX, cs, bY, ar int32
	Q = -1
	if l1 < l3 {
		b = Q
		goto a
	}
	if l5|l4 == 0 {
		b = Q
		goto a
	}
	if 1 < l3 {
		goto n
	}
	if l3 != 1 {
		b = Q
		goto a
	}
	switch l5 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l4 == 2147483647 {
		goto q
	}
	T = l0
	ay = l1
	U = 0
r:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if b2 != S&255 {
		V = U
		goto h
	}
	az = U + 1
	if az != l4 {
		V = az
		goto h
	}
	return l4
s:
	bL = 0
	if l0&3 == bL {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cm != g&255 {
		goto t
	}
	j = l0
	k = l1
c:
	P = j
	bX = k
u:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cs != g&255 {
		goto v
	}
	ar = P
w:
	if ar != 0 {
		goto x
	}
	return -1
a:
	return b
q:
	bA = 3
	bB = l1 & bA
	bC = 0
	if uint32(l1+-1) < uint32(bA) {
		bF = bC
		bG = bC
		goto y
	}
	bD = 0
	K = S & 255
	bE = bD
	ak = bD
z:
	L = l0 + ak
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	al = bE + base.B2i32(ch == K) + base.B2i32(ci == K) + base.B2i32(cj == K) + base.B2i32(ck == K)
	am = ak + 4
	if l1&-4 != am {
		bE = al
		ak = am
		goto z
	}
	if bB == 0 {
		b = al
		goto a
	}
	bF = al
	bG = am
y:
	bH = bF
	an = l0 + bG
	bI = bB
A:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bJ = bH + base.B2i32(cl == S&255)
	bK = bI + -1
	if bK != 0 {
		bH = bJ
		an = an + 1
		bI = bK
		goto A
	}
	b = bJ
	goto a
n:
	if l5 == 2 {
		goto B
	}
	if l1 < 2500 {
		goto j
	}
	if uint32(l3) < 6 {
		goto j
	}
	if base.B2i32(uint32(l1) < 30000)&base.B2i32(uint32(l3) < 100) == 0 {
		goto C
	}
j:
	f = l3 + -1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2+f))))
	aB = 0
	if l3 == 2 {
		Z = aB
		aM = aB
		aN = f
		goto D
	}
	aC = -2
	aD = 0
	aE = C & 255
	W = l3 + aC
	D = aD
	aF = aD
	aG = f
E:
	aH = l2 + D
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI == aE {
		goto F
	}
	aJ = aG
G:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aH+1))))
	if aK == aE {
		goto H
	}
	E = aJ
I:
	aL = 1
	X = int32(int64(aL<<(uint(aK)%32)) | int64(int32(int64(aL<<(uint(aI)%32))|int64(aF))))
	Y = D + 2
	if f&aC != Y {
		W = W + -2
		D = Y
		aF = X
		aG = E
		goto E
	}
	if f&1 == 0 {
		aQ = X
		aR = E
		goto J
	}
	Z = Y
	aM = X
	aN = E
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2+Z))))
	if aO == C&255 {
		goto K
	}
	aP = aN
L:
	aQ = int32(int64(int32(1)<<(uint(aO)%32)) | int64(aM))
	aR = aP
J:
	aS = 0
	F = l1 - l3
	if F < aS {
		a3 = aS
		goto M
	}
	aa = l0 + f
	aT = int32(int64(aQ) | int64(int32(1)<<(uint(C)%32)))
	aU = l3 + -1
	aV = 0
	e = aV
	l = aV
N:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+e))))
	if b3 == C&255 {
		goto O
	}
	aW = e + 1
	if F < aW {
		G = e
		o = l
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aW))))
	if int32(uint32(aT)>>(uint(b4)%32))&1 != 0 {
		goto P
	}
	aX = l3
Q:
	G = aX + e
	o = l
e:
	a2 = G + 1
	if a2 <= F {
		e = a2
		l = o
		goto N
	}
	a3 = o
M:
	if l5 != 0 {
		goto R
	}
	a4 = a3
S:
	return a4
p:
	au = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if l1 < 16 {
		goto T
	}
	R = 0
	if l1 == R {
		A = R
		goto f
	}
	z = l1
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+z))))
	if b0 == au&255 {
		goto V
	}
	av = z + -1
	if av == 0 {
		A = R
		goto f
	}
	z = av
	goto U
o:
	g = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if 15 < l1 {
		goto s
	}
	as = -1
	if uint32(l0+l1) <= uint32(l0) {
		b = as
		goto a
	}
	y = 0
W:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+y))))
	if bZ == g&255 {
		return y
	}
	at = y + 1
	if l1 != at {
		y = at
		goto W
	}
	b = as
	goto a
T:
	if uint32(l0) < uint32(l0+l1) {
		goto X
	}
	return -1
Y:
	return A - l0
Z:
	if A != 0 {
		goto Y
	}
	return -1
f:
	goto Z
V:
	A = l0 + z + -1
	goto f
X:
	B = l1 + -1
aa:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	if b1 == au&255 {
		goto ab
	}
	aw = -1
	ax = B + aw
	if uint32(l0+ax+1) <= uint32(l0) {
		b = aw
		goto a
	}
	B = ax
	goto aa
ab:
	return B
h:
	aA = ay + -1
	if aA != 0 {
		T = T + 1
		ay = aA
		U = V
		goto r
	}
	b = V
	goto a
B:
	be = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bf = be << (uint(p) % 32)
	q = l3 + -1
	if q&be != 0 {
		goto ac
	}
	bj = q
	ae = bf
	af = q
ad:
	if l3 == 2 {
		ah = ae
		bt = af
		goto ae
	}
	r = bj
	bk = ae
	bl = af
af:
	bm = r + -2
	bn = l2 + r
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if bo == p {
		goto ag
	}
	bp = bl
ah:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bn+-1))))
	if bq == p {
		goto ai
	}
	ag = bp
aj:
	br = 1
	bs = int32(int64(br<<(uint(bq)%32)) | int64(int32(int64(br<<(uint(bo)%32))|int64(bk))))
	if 2 < r {
		r = bm
		bk = bs
		bl = ag
		goto af
	}
	ah = bs
	bt = ag
ae:
	bu = l1 - l3
	if 0 <= bu {
		goto ak
	}
	return -1
C:
	a5 = 2
	if uint32(int32(uint32(l1)>>(uint(a5)%32))) <= uint32(int32(uint32(l3)>>(uint(a5)%32))*3) {
		goto al
	}
	if l5 != 1 {
		goto am
	}
	b8 = m.G0
	a6 = 96
	ab = b8 - a6
	m.G0 = ab
	a7 = ab + 8
	Fn791(m, l2, l3, a7)
	a = m.M
	b9 = Fn792(m, l0, l1, a7)
	a = m.M
	m.G0 = ab + a6
	return b9
F:
	aJ = W
	goto G
H:
	E = f + (D ^ -2)
	goto I
K:
	aP = f + (Z ^ -1)
	goto L
O:
	n = 0
an:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e+n))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	if b5 == b6 {
		goto ao
	}
	if aU == n {
		goto k
	}
	aY = e + 1
	if F < aY {
		goto ap
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aY))))
	if int32(uint32(aT)>>(uint(b7)%32))&1 == 0 {
		aZ = l3
		goto aq
	}
ap:
	aZ = aR
aq:
	G = aZ + e
	o = l
	goto e
P:
	aX = 0
	goto Q
k:
	if l5 != 0 {
		b = e
		goto a
	}
	a1 = l + 1
	if a1 != l4 {
		goto ar
	}
	return l4
ao:
	a0 = n + 1
	if aU != a0 {
		n = a0
		goto an
	}
	goto k
ar:
	G = e + f
	o = a1
	goto e
R:
	a4 = -1
	goto S
al:
	cb = Fn790(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	return cb
am:
	ca = m.G0
	H = ca - 96
	m.G0 = H
	a8 = H + 8
	Fn791(m, l2, l3, a8)
	a = m.M
	a9 = Fn792(m, l0, l1, a8)
	a = m.M
	if a9 != -1 {
		goto as
	}
	I = 0
g:
	m.G0 = H + 96
	return I
as:
	if l4 == 1 {
		I = l4
		goto g
	}
	ba = 0
	bb = a9
	ac = 1
at:
	ad = ba + l3 + bb
	bc = Fn792(m, l0+ad, l1-ad, H+8)
	a = m.M
	if bc == -1 {
		goto au
	}
	bd = ac + 1
	if l4 == bd {
		I = l4
		goto g
	}
	ba = ad
	bb = bc
	ac = bd
	goto at
au:
	I = ac
	goto g
ac:
	bg = l3 + -2
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l2+q))))
	if bh == p {
		goto av
	}
	bi = q
aw:
	bj = bg
	ae = int32(int64(int32(1)<<(uint(bh)%32)) | int64(bf))
	af = bi
	goto ad
av:
	bi = bg
	goto aw
ag:
	bp = r + -1
	goto ah
ai:
	ag = bm
	goto aj
ak:
	bv = -1
	i = bu
ax:
	ai = l0 + i
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cc != p {
		goto ay
	}
	J = l3
az:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bv+i+J))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bv+J))))
	if cd == ce {
		goto aA
	}
	if i == 0 {
		goto aB
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ai+-1))))
	if int32(uint32(ah)>>(uint(cf)%32))&1 == 0 {
		aj = l3
		goto l
	}
aB:
	aj = bt
l:
	by = -1
	bz = i - aj
	if 0 < bz {
		i = bz + by
		goto ax
	}
	b = by
	goto a
ay:
	if i != 0 {
		goto aC
	}
	return -1
aD:
	b = i
	goto a
aA:
	bw = J + -1
	if 1 < bw {
		J = bw
		goto az
	}
	goto aD
aC:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ai+-1))))
	if int32(uint32(ah)>>(uint(cg)%32))&1 != 0 {
		goto aE
	}
	bx = l3
aF:
	aj = bx
	goto l
aE:
	bx = 0
	goto aF
x:
	return ar - l0
d:
	ar = 0
	goto w
b:
	if h == 0 {
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cq == g&255 {
		aq = c
		O = d
		goto m
	}
	if uint32(d) < 4 {
		aq = c
		O = d
		goto m
	}
	N = c
	ao = d
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	bU = cr ^ g&255*16843009
	bV = -2139062144
	if (16843008-bU|bU)&bV != bV {
		j = N
		k = ao
		goto c
	}
	bW = N + 4
	ap = ao + -4
	if 3 < uint32(ap) {
		N = bW
		ao = ap
		goto aG
	}
	aq = bW
	O = ap
m:
	if O == 0 {
		goto d
	}
	j = aq
	k = O
	goto c
i:
	h = base.B2i32(l1 != bL)
	c = l0
	d = l1
	goto b
t:
	s = l1 + -1
	bM = 0
	bN = base.B2i32(s != bM)
	t = l0 + 1
	if t&3 == bM {
		h = bN
		c = t
		d = s
		goto b
	}
	if s == 0 {
		h = bN
		c = t
		d = s
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cn == g&255 {
		j = t
		k = s
		goto c
	}
	u = l1 + -2
	bO = 0
	bP = base.B2i32(u != bO)
	v = l0 + 2
	if v&3 == bO {
		h = bP
		c = v
		d = u
		goto b
	}
	if u == 0 {
		h = bP
		c = v
		d = u
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if co == g&255 {
		j = v
		k = u
		goto c
	}
	w = l1 + -3
	bQ = 0
	bR = base.B2i32(w != bQ)
	bS = 3
	x = l0 + bS
	if x&bS == bQ {
		h = bR
		c = x
		d = w
		goto b
	}
	if w == 0 {
		h = bR
		c = x
		d = w
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cp == g&255 {
		j = x
		k = w
		goto c
	}
	bT = l1 + -4
	h = base.B2i32(bT != 0)
	c = l0 + 4
	d = bT
	goto b
v:
	bY = bX + -1
	if bY != 0 {
		P = P + 1
		bX = bY
		goto u
	}
	goto d
	goto d
}
func Fn1574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, o, N, X, Y, Z, bd, be, bf, aa, ab, p, ac, ad, bg, bh int32
	var bi, bj, v, g, w, ae, af, O, ag, ah, ai, aj, h, ak, al, n int32
	var d, am, bk, bl, bm, i, x, e, an, ao, f, P, ap, k, q, j int32
	var aq, ar, as, Q, at, R, S, T, au, y, av, aw, ax, U, r, ay int32
	var bn, bo, z, s, az, bp, aA, aB, aC, A, bq, b, aD, aE, aF, aG int32
	var B, aH, br, aI, bs, bt, bu, C, aJ, c, aK, aL, aM, aN, D, aO int32
	var bv, aP, bw, bx, V, aQ, aR, aS, t, aT, E, F, aU, G, aV, H int32
	var aW, aX, I, aY, aZ, J, a0, a1, a2, W, a3, K, a4, a5, a6, a7 int32
	var L, a8, a9, u, ba, bb, l int32
	_, _, _ = bo, bt, bx
	bc = m.G0
	o = bc - 32
	m.G0 = o
	if l3 != 0 {
		goto v
	}
	N = 0
	i = N
	x = N
	e = N
j:
	if l1 < 0 {
		f = 0
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < an {
		goto x
	}
	ao = an
y:
	f = ao
w:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l2 < P {
		goto z
	}
	ap = P
A:
	if l2 < f {
		goto B
	}
	k = ap
C:
	q = k - f
	j = i - q
	if P != 0-j {
		goto D
	}
	if e == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	as = l0 + 12
	Q = *(*int32)(unsafe.Add(a, uint32(as)))
	if Q != 0 {
		goto E
	}
	l = 0
a:
	m.G0 = o + 32
	return l
v:
	if l3 != 0 {
		goto F
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if Z == X {
		goto G
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if bd != 0 {
		n = X
		goto b
	}
G:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, Y, bf, 16920368)
	a = m.M
	d = be
e:
	if d == 0 {
		l = -1
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+87))))
	if bl&2 == 0 {
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	i = am
	x = bm
	e = d
	goto j
b:
	d = n
	goto e
F:
	aa = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if aa == 20187664 {
		goto I
	}
	if aa != 20216096 {
		goto J
	}
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ab {
		n = l3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ab + 1
	d = l3
	goto e
J:
	p = Fn571(m, l3)
	a = m.M
	if p != 0 {
		goto K
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	bh = Fn4121(m, ad, bg)
	a = m.M
	if bh == ac {
		n = ac
		goto b
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, ad, bj, 16927472)
	a = m.M
	d = bi
	goto e
K:
	v = 0
	g = Fn1558(m, v)
	a = m.M
	if g == v {
		h = v
		goto c
	}
	w = Fn1575(m, g, p)
	a = m.M
	if w != 0 {
		goto L
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		h = v
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	O = 0
	if af == O {
		ai = O
		aj = g
		goto k
	}
	h = O
c:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		n = h
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		n = h
		goto b
	}
	Fn2144(m, p)
	a = m.M
	n = h
	goto b
k:
	Fn2144(m, aj)
	a = m.M
	h = ai
	goto c
L:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(ag <= 1073741823) {
		h = g
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ah
	if ah != 0 {
		h = g
		goto c
	}
	ai = g
	aj = w
	goto k
H:
	i = am
	x = d + 16
	e = d
	goto j
x:
	ao = l1
	goto y
D:
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = q << 2
	if r != 0 {
		goto M
	}
	s = o
l:
	if -1 < j {
		goto N
	}
	az = l0 + 8
	bp = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = (bp - k) << 2
	if aA == 0 {
		goto O
	}
	aB = 2
	aC = U + k<<(uint(aB)%32)
	base.MemoryCopy(m, aC+j<<(uint(aB)%32), aC, aA)
O:
	A = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(az)))
	b = bq + j
	if A < b {
		goto m
	}
	if A < 33 {
		goto P
	}
	if b < A>>1 {
		goto m
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
f:
	bu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = bu
g:
	if i < 1 {
		goto n
	}
	if i == 1 {
		aY = 0
		aZ = f
		goto Q
	}
	aT = 0
	E = t + f<<2
	F = x
	aU = aT
R:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aV + 1
o:
	*(*int32)(unsafe.Add(a, uint32(E))) = G
	H = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if H == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aW + 1
p:
	*(*int32)(unsafe.Add(a, uint32(E+4))) = H
	aX = 8
	I = aU + -2
	if aT-i&2147483646 != I {
		E = E + aX
		F = F + aX
		aU = I
		goto R
	}
	if i&1 == 0 {
		goto n
	}
	aY = 0 - I
	aZ = f - I
Q:
	J = *(*int32)(unsafe.Add(a, uint32(x+aY<<2)))
	if J == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a0 + 1
q:
	*(*int32)(unsafe.Add(a, uint32(t+aZ<<2))) = J
n:
	a1 = 0
	if q+-1 < a1 {
		L = a1
		goto r
	}
	a2 = 2
	W = k<<(uint(a2)%32) - f<<(uint(a2)%32) + s + -4
	a3 = q
S:
	K = *(*int32)(unsafe.Add(a, uint32(W)))
	if K == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a5
	if a5 != 0 {
		goto h
	}
	Fn2144(m, K)
	a = m.M
h:
	a6 = 0
	a7 = a3 + -1
	if a6 < a7 {
		W = W + -4
		a3 = a7
		goto S
	}
	L = a6
r:
	if s == o {
		u = L
		goto T
	}
	a8 = L
	a9 = s
U:
	Fn2365(m, a9)
	a = m.M
	u = a8
T:
	if e == 0 {
		l = u
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		l = u
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		l = u
		goto a
	}
	Fn2144(m, e)
	a = m.M
	l = u
	goto a
z:
	ap = l2
	goto A
B:
	k = f
	goto C
E:
	*(*int64)(unsafe.Add(a, uint32(as))) = 0
	at = l0 + 8
	R = *(*int32)(unsafe.Add(a, uint32(at)))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = S
	if R+-1 < S {
		goto V
	}
	T = R<<2 + Q + -4
	au = R
W:
	y = *(*int32)(unsafe.Add(a, uint32(T)))
	if y == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto i
	}
	Fn2144(m, y)
	a = m.M
i:
	ax = au + -1
	if 0 < ax {
		T = T + -4
		au = ax
		goto W
	}
V:
	Fn2365(m, Q)
	a = m.M
	l = S
	goto a
M:
	if uint32(r) < 33 {
		z = o
		goto s
	}
	ay = Fn2362(m, r)
	a = m.M
	if ay != 0 {
		z = ay
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = Fn1132(m, bn)
	a = m.M
	a8 = -1
	a9 = 0
	goto U
s:
	if r == 0 {
		s = z
		goto l
	}
	base.MemoryCopy(m, z, U+f<<2, r)
	s = z
	goto l
N:
	if i == q {
		t = U
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = aJ + j
	if C < c {
		goto t
	}
	if C < 33 {
		goto X
	}
	if c < C>>1 {
		goto t
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
u:
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aQ = (aJ - k) << 2
	if aQ == 0 {
		t = V
		goto g
	}
	aR = 2
	aS = V + k<<(uint(aR)%32)
	base.MemoryCopy(m, aS+j<<(uint(aR)%32), aS, aQ)
	t = V
	goto g
m:
	aD = 3
	aE = -4
	aF = (b + b>>(uint(aD)%32) + 6) & aE
	if aF-b < j {
		goto Y
	}
	aG = aF
Z:
	if b != 0 {
		goto aa
	}
	B = 0
ab:
	if 536870911 < uint32(B) {
		goto ac
	}
	aH = l0 + 12
	br = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = Fn2364(m, br, B<<2)
	a = m.M
	if aI != 0 {
		goto ad
	}
ac:
	if A <= b {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto f
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = B
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	goto f
Y:
	aG = (b + aD) & aE
	goto Z
aa:
	B = aG
	goto ab
ae:
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = Fn1132(m, bs)
	a = m.M
	goto f
t:
	aK = 3
	aL = -4
	aM = (c + c>>(uint(aK)%32) + 6) & aL
	if aM-c < j {
		goto af
	}
	aN = aM
ag:
	if c != 0 {
		goto ah
	}
	D = 0
ai:
	if 536870911 < uint32(D) {
		goto aj
	}
	aO = l0 + 12
	bv = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = Fn2364(m, bv, D<<2)
	a = m.M
	if aP != 0 {
		goto ak
	}
aj:
	if C <= c {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto u
ak:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = D
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	goto u
af:
	aN = (c + aK) & aL
	goto ag
ah:
	D = aN
	goto ai
al:
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = Fn1132(m, bw)
	a = m.M
	L = -1
	goto r
}
func Fn2648(m *base.Module, l0 int32) {
	a := m.M
	var aU, k, b, aV, aW, aX, J, aY, K, L, t, N, O, u, l, aZ int32
	var a0, P, Q, R, v, S, w, a1, T, U, a2, a3, a4, V, a5, a6 int32
	var a7, W, x, a8, y, a9, ba, bb, X, Y, Z, aa, f, g, bc, ab int32
	var ac, bd, be, bf, ad, ae, af, bg, bh, bi, ag, bj, bk, ah, bl, bm int32
	var ai, bn, aj, ak, al, am, h, i, bo, an, bp, bq, br, ao, ap, aq int32
	var bs, bt, bu, ar, bv, bw, bx, by, bz, bA, as, at, c, au, j, av int32
	var bB, bC, bD, bE, bF, z, n, bG, aw, A, bH, B, ax, d, C, ay int32
	var bI, bJ, bK, bL, bM, az, e, aA, bN, bO, bP, aB, bQ, bR, bS, bT int32
	var D, o, aC, aD, aE, E, aF, F, G, bU, bV, bW, H, p, bX, bY int32
	var aG, aH, aI, q, r, aJ, aK, s, aL, aM, aN, aO, aP, I, aQ, bZ int32
	var aR, b0, b1, aS, aT int32
	_ = bL
	aU = m.G0
	k = aU - 16
	m.G0 = k
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if aV&64 != 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if aW == 0 {
		goto j
	}
	aX = Fn2150(m, l0)
	a = m.M
	if aX < 0 {
		goto a
	}
j:
	J = *(*int32)(unsafe.Add(a, uint32(b+188)))
	if J == 0 {
		goto k
	}
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aY {
		goto a
	}
k:
	K = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if K != 1167 {
		O = b
		u = K
		goto l
	}
	L = b
m:
	t = *(*int32)(unsafe.Add(a, uint32(L+128)))
	N = *(*int32)(unsafe.Add(a, uint32(t+24)))
	if N == 1167 {
		L = t
		goto m
	}
	O = t
	u = N
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if aZ&2 == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(O+84)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	if a0&512 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
a:
	m.G0 = k + 16
	return
i:
	R = l0 + -8
	v = *(*int32)(unsafe.Add(a, uint32(R)))
	if v == 0 {
		goto o
	}
	S = -4
	w = l0 + S
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	T = a1 & S
	*(*int32)(unsafe.Add(a, uint32(T))) = v
	U = v + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a2&3 | T
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = a3
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	V = a4 + 3824
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = a5 + -1
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a6 & 1
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if a7 != 1167 {
		y = b
		goto p
	}
	W = b
q:
	x = *(*int32)(unsafe.Add(a, uint32(W+128)))
	a8 = *(*int32)(unsafe.Add(a, uint32(x+24)))
	if a8 == 1167 {
		W = x
		goto q
	}
	y = x
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if a9 != 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+188)))
	ah = base.B2i32(ba != 0)
s:
	bl = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if bl == 0 {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y+104)))
	if bm != 0 {
		goto e
	}
	Fn3367(m, l0)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b+188)))
	if ai == 0 {
		goto t
	}
	bn = 0
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	h = l0 + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = h
	i = l0 + -4
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = am | bo&3
	an = aj + 3824
	bp = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bp + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = h
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bn < bq {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = br & -4
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	aq = ap + 4
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bs&3 | ao
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = bu + 3824
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bv + -1
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bw & 1
t:
	if ah == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if bx == 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(y+104)))
	if by != 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+104)))
	as = l0 + bA
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at == 0 {
		goto d
	}
	c = at
u:
	au = c + 8
	j = *(*int32)(unsafe.Add(a, uint32(au)))
	if j == 20198636 {
		B = c
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(av+84)))
	if -1 < bB {
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if bC&2 == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	bE = Fn2607(m, bD, j)
	a = m.M
	z = bE + 24
w:
	n = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	if bG != c {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = n
x:
	*(*int32)(unsafe.Add(a, uint32(au))) = 20198636
	aw = c + 20
	A = *(*int32)(unsafe.Add(a, uint32(aw)))
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A+24))) = n
y:
	if n == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n+20))) = A
z:
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	B = bH
v:
	if B != 0 {
		c = B
		goto u
	}
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if ax != 1167 {
		F = ax
		G = b
		goto A
	}
	d = b
B:
	C = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if C == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ay+86))))
	if bI&128 != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[4]))
	bL = Fn4103(m, bK, 16991835, k)
	a = m.M
	az = bJ
D:
	if C < 1 {
		goto g
	}
	e = az
	aA = C
E:
	bN = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bN != 16 {
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	if bO&1 != 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aB = l0 + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	if bQ&16 == 0 {
		D = aB
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+20)))
	bT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = aB + (bS*bT+3)&-4
F:
	o = *(*int32)(unsafe.Add(a, uint32(D)))
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto b
	}
	Fn2144(m, o)
	a = m.M
b:
	aE = aA + -1
	if aE != 0 {
		e = e + 20
		aA = aE
		goto E
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(d+128)))
	aF = *(*int32)(unsafe.Add(a, uint32(E+24)))
	if aF == 1167 {
		d = E
		goto B
	}
	F = aF
	G = E
A:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if bU&16 == 0 {
		goto G
	}
	Fn1907(m, l0)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if aL&16384 == 0 {
		goto H
	}
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+3836)))
	aO = aN + 4
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	I = l0 + -8
	*(*int32)(unsafe.Add(a, uint32(aP))) = I
	aQ = l0 + -4
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP | bZ&3
	aR = aM + 3824
	b0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = aN
	*(*int32)(unsafe.Add(a, uint32(aO))) = I
H:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+85))))
	if b1&2 == 0 {
		goto I
	}
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	if aL&512 != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto a
	}
	Fn2144(m, s)
	a = m.M
	goto a
n:
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto a
r:
	bb = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = l0 + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = f
	g = l0 + -4
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa | bc&3
	ab = 1
	ac = X + 3824
	bd = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = bd + ab
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = f
	be = Fn2150(m, l0)
	a = m.M
	if be < bb {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = bf & -4
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	af = ae + 4
	bg = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bg&3 | ad
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = bi + 3824
	bj = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bj + -1
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bk & 1
	ah = ab
	goto s
f:
	bF = *(*int32)(unsafe.Add(a, uint32(av+104)))
	z = j + bF
	goto w
C:
	bM = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	az = d + bM
	goto D
G:
	bV = *(*int32)(unsafe.Add(a, uint32(b+144)))
	if bV == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(G+144)))
	if bW != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(H+144)))
	if p != 0 {
		goto J
	}
	q = 0
K:
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto c
J:
	if -1 < p {
		aI = p
		goto L
	}
	bX = *(*int32)(unsafe.Add(a, uint32(H+16)))
	bY = *(*int32)(unsafe.Add(a, uint32(H+20)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aH = aG >> 31
	aI = (bX+bY*(aG^aH-aH)+3)&-4 + p
L:
	q = l0 + aI
	goto K
I:
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto a
}
func Fn2895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aT, h, o, aU, w, G, H, p, T, U, k, I, f, aV, aW, aX int32
	var i, aY, aZ, a0, V, a1, x, W, l, a2, a3, y, X, a4, a5, J int32
	var a6, a7, K, Y, Z, d, L, N, a8, aa, z, ab, ac, q, ad, a9 int32
	var ae, A, af, ag, r, ah, ba, ai, B, aj, C, O, ak, s, al, D int32
	var bb, bc, bd, g, am, be, bf, bg, P, an, ao, E, ap, j, t, bh int32
	var bi, bj, bk, bl, bm, u, n, Q, bn, bo, aq, ar, as, bp, bq, v int32
	var at, br, au, F, av, aw, ax, e, ay, az, R, aA, aB, bs, bt, aC int32
	var aD, b, aE, bu, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, S, aP int32
	var bv, aQ, bw, aR, aS, c int32
	_, _, _ = a1, bd, bg
	aT = m.G0
	h = aT - 48
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	G = l1 + 16
	H = aU + o
j:
	p = 0
	T = 2
	U = Fn4244(m, G, o, l2, p, 20222192, T, T, p, p, h+32)
	a = m.M
	if U == p {
		c = p
		goto a
	}
	k = U
	I = H + -2
t:
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if aW&16 != 0 {
		goto u
	}
	aX = m.G0
	i = aX - 16
	m.G0 = i
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	if f != 20198636 {
		goto v
	}
	V = 16920033
w:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17048390
	*(*int32)(unsafe.Add(a, uint32(i))) = 16847151
	a1 = Fn4103(m, aY, 16847981, i)
	a = m.M
	m.G0 = i + 16
	c = 0
a:
	m.G0 = h + 48
	return c
s:
	w = l1 + 16
	if w == 0 {
		G = w
		H = o
		goto j
	}
	if o == 2 {
		k = w
		I = 0
		goto t
	}
	G = w
	H = o
	goto j
u:
	x = *(*int32)(unsafe.Add(a, uint32(k+4)))
	W = 0
	if I == W {
		u = f
		n = W
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if l != 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	j = a2
	t = 0
e:
	if j == 0 {
		goto k
	}
	if j == 20198636 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+87))))
	if bi&16 != 0 {
		u = j
		n = t
		goto d
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bk, 16902677)
	a = m.M
	c = bj
	goto a
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	V = a0
	goto w
d:
	Q = 20198636
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = *(*int32)(unsafe.Add(a, uint32(bo+56)))
	if aq == bn {
		e = Q
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if ar == 1 {
		e = Q
		goto f
	}
	as = ar & -2
	bp = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if bp == 20184656 {
		goto y
	}
	Fn4147(m, 16961025, 405)
	a = m.M
	v = 0
z:
	if v != 0 {
		goto A
	}
	at = 0
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	au = br + 88
	F = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	if F == at {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aw
	if aw != 0 {
		goto g
	}
	Fn2144(m, F)
	a = m.M
g:
	e = Q
f:
	ay = 20221800
	az = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	if R&4 == az {
		aD = aA
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, _consts[8]))
	bs = *(*int32)(unsafe.Add(a, uint32(aB+16)))
	bt = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	aC = bs + bt
	aD = aA + aC<<2 + (aC+3)&-4 + 4
B:
	b = Fn4221(m, aD, (int32(uint32(R)>>14)&1+base.B2i32(R&24 != az))<<3)
	a = m.M
	if b == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = ay
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < aE {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = aE + 1
C:
	Fn2197(m, b)
	a = m.M
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if bu&4 == 0 {
		goto l
	}
	Fn1893(m, b, ay)
	a = m.M
l:
	if b == 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = u
	if n == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aH + 1
m:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aI
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	if x == aI {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = x
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
G:
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+3836)))
	aN = aM + 4
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	S = b + -8
	*(*int32)(unsafe.Add(a, uint32(aO))) = S
	aP = b + -4
	bv = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO | bv&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = e
	aQ = aL + 3824
	bw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bw + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = aM
	*(*int32)(unsafe.Add(a, uint32(aN))) = S
D:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		c = b
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		c = b
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = b
	goto a
k:
	u = f
	n = t
	goto d
H:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bm, 16924653)
	a = m.M
	c = bl
	goto a
x:
	if I == 1 {
		y = 0
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	y = a3
I:
	X = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(l+X)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+87))))
	if a5&X == 0 {
		goto H
	}
	J = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if J == 0 {
		j = y
		t = 0
		goto e
	}
	if J < 1 {
		j = y
		t = l
		goto e
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	K = l + 16
	Y = J
	Z = a6
J:
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(d+4)))
	N = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	if L != a8 {
		goto K
	}
	aa = d + 28
	z = *(*int32)(unsafe.Add(a, uint32(aa)))
	if z == 0 {
		goto L
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741824 <= ab {
		g = z
		goto b
	}
	C = z
	O = ab
o:
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
	g = C
b:
	if g != 20221412 {
		goto M
	}
h:
	am = 0
	if Z == am {
		E = am
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	bg = Fn4103(m, bf, 16866434, h)
	a = m.M
	c = be
	goto a
N:
	j = y
	t = l
	goto e
c:
	ap = Y + -1
	if ap != 0 {
		K = K + 4
		Y = ap
		Z = E
		goto J
	}
	goto N
M:
	P = 1
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		E = P
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		E = P
		goto c
	}
	Fn2144(m, g)
	a = m.M
	E = P
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[4]))
	bd = Fn4103(m, bc, 16981076, h+16)
	a = m.M
	c = bb
	goto a
i:
	if D != 0 {
		g = D
		goto b
	}
	c = 0
	goto a
P:
	ak = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if ak == 0 {
		goto h
	}
	s = Fn849(m, ak)
	a = m.M
	if s == 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = al + 1
p:
	*(*int32)(unsafe.Add(a, uint32(ai))) = s
	D = s
	goto i
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[11])))
	if L != a9 {
		goto Q
	}
	ae = d + 16
	A = *(*int32)(unsafe.Add(a, uint32(ae)))
	if A == 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if af < 1073741824 {
		C = A
		O = af
		goto o
	}
	g = A
	goto b
L:
	ac = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if ac == 0 {
		goto h
	}
	q = Fn849(m, ac)
	a = m.M
	if q == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
q:
	*(*int32)(unsafe.Add(a, uint32(aa))) = q
	D = q
	goto i
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12])))
	if L != ba {
		goto O
	}
	ai = d + 16
	B = *(*int32)(unsafe.Add(a, uint32(ai)))
	if B == 0 {
		goto P
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741824 <= aj {
		g = B
		goto b
	}
	C = B
	O = aj
	goto o
R:
	ag = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if ag == 0 {
		goto h
	}
	r = Fn849(m, ag)
	a = m.M
	if r == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
r:
	*(*int32)(unsafe.Add(a, uint32(ae))) = r
	D = r
	goto i
A:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ax + 1
S:
	e = v
	goto f
y:
	bq = *(*int32)(unsafe.Add(a, uint32(as+52)))
	v = bq
	goto z
}
func Fn3155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ar, g, as, y, bZ, at, au, Q, z, b0, av, A, B, b1, aw, ax int32
	var R, S, ay, T, b2, az, U, aA, f, C, aB, aC, aD, aE, V, D int32
	var aF, aG, aH, aI, aJ, aK, E, aL, W, X, Y, aM, aN, aO, aP, aQ int32
	var aR, aS, F, Z, aT, aU, aV, e, l, b3, aW, b4, aX, n, b5, b6 int32
	var aY, b7, aZ, a0, a1, G, o, a2, a3, a4, a5, b8, a6, aa, a7, b9 int32
	var ca, H, a8, a9, ba, bb, ab, ac, bc, bd, I, cb, be, p, bf, q int32
	var bg, bh, bi, bj, ad, ae, r, bk, bl, bm, bn, bo, bp, bq, af, br int32
	var bs, ag, bt, bu, bv, i, ah, cc, J, cd, ce, cf, bw, cg, bx, ai int32
	var by, bz, bA, bB, bC, bD, K, bE, aj, L, ch, ci, cj, ck, ak, al int32
	var bF, bG, bH, am, bI, cl, bJ, bK, b, bL, cm, s, bM, bN, t, cn int32
	var u, bO, bP, v, co, w, bQ, bR, bS, x, cp, bT, h, c, d, cq int32
	var N, an, cr, bU, bV, bW, ao, ap, O, j, k, P, bX, cs, bY, aq int32
	ar = -1
	if l1 < l3 {
		b = ar
		goto a
	}
	if 1 < l3 {
		goto n
	}
	if l3 != 1 {
		b = ar
		goto a
	}
	switch l5 + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l4 == 2147483647 {
		goto q
	}
	S = l0
	ay = l1
	T = 0
r:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if b2 != R&255 {
		U = T
		goto h
	}
	az = T + 1
	if az != l4 {
		U = az
		goto h
	}
	return l4
s:
	bL = 0
	if l0&3 == bL {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cm != g&255 {
		goto t
	}
	j = l0
	k = l1
c:
	P = j
	bX = k
u:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cs != g&255 {
		goto v
	}
	aq = P
w:
	if aq != 0 {
		goto x
	}
	return -1
a:
	return b
q:
	bA = 3
	bB = l1 & bA
	bC = 0
	if uint32(l1+-1) < uint32(bA) {
		bF = bC
		bG = bC
		goto y
	}
	bD = 0
	K = R & 255
	bE = bD
	aj = bD
z:
	L = l0 + aj
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	ak = bE + base.B2i32(ch == K) + base.B2i32(ci == K) + base.B2i32(cj == K) + base.B2i32(ck == K)
	al = aj + 4
	if l1&-4 != al {
		bE = ak
		aj = al
		goto z
	}
	if bB == 0 {
		b = ak
		goto a
	}
	bF = ak
	bG = al
y:
	bH = bF
	am = l0 + bG
	bI = bB
A:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bJ = bH + base.B2i32(cl == R&255)
	bK = bI + -1
	if bK != 0 {
		bH = bJ
		am = am + 1
		bI = bK
		goto A
	}
	b = bJ
	goto a
n:
	if l5 == 2 {
		goto B
	}
	if l1 < 2500 {
		goto j
	}
	if uint32(l3) < 6 {
		goto j
	}
	if base.B2i32(uint32(l1) < 30000)&base.B2i32(uint32(l3) < 100) == 0 {
		goto C
	}
j:
	f = l3 + -1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2+f))))
	aB = 0
	if l3 == 2 {
		Y = aB
		aM = aB
		aN = f
		goto D
	}
	aC = -2
	aD = 0
	aE = C & 255
	V = l3 + aC
	D = aD
	aF = aD
	aG = f
E:
	aH = l2 + D
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI == aE {
		goto F
	}
	aJ = aG
G:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aH+1))))
	if aK == aE {
		goto H
	}
	E = aJ
I:
	aL = 1
	W = int32(int64(aL<<(uint(aK)%32)) | int64(int32(int64(aL<<(uint(aI)%32))|int64(aF))))
	X = D + 2
	if f&aC != X {
		V = V + -2
		D = X
		aF = W
		aG = E
		goto E
	}
	if f&1 == 0 {
		aQ = W
		aR = E
		goto J
	}
	Y = X
	aM = W
	aN = E
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l2+Y))))
	if aO == C&255 {
		goto K
	}
	aP = aN
L:
	aQ = int32(int64(int32(1)<<(uint(aO)%32)) | int64(aM))
	aR = aP
J:
	aS = 0
	F = l1 - l3
	if F < aS {
		a3 = aS
		goto M
	}
	Z = l0 + f
	aT = int32(int64(aQ) | int64(int32(1)<<(uint(C)%32)))
	aU = l3 + -1
	aV = 0
	e = aV
	l = aV
N:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+e))))
	if b3 == C&255 {
		goto O
	}
	aW = e + 1
	if F < aW {
		G = e
		o = l
		goto e
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aW))))
	if int32(uint32(aT)>>(uint(b4)%32))&1 != 0 {
		goto P
	}
	aX = l3
Q:
	G = aX + e
	o = l
e:
	a2 = G + 1
	if a2 <= F {
		e = a2
		l = o
		goto N
	}
	a3 = o
M:
	if l5 != 0 {
		goto R
	}
	a4 = a3
S:
	return a4
p:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if l1 < 16 {
		goto T
	}
	Q = 0
	if l1 == Q {
		A = Q
		goto f
	}
	z = l1
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+z))))
	if b0 == au&255 {
		goto V
	}
	av = z + -1
	if av == 0 {
		A = Q
		goto f
	}
	z = av
	goto U
o:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if 15 < l1 {
		goto s
	}
	as = -1
	if uint32(l0+l1) <= uint32(l0) {
		b = as
		goto a
	}
	y = 0
W:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+y))))
	if bZ == g {
		return y
	}
	at = y + 1
	if l1 != at {
		y = at
		goto W
	}
	b = as
	goto a
T:
	if uint32(l0) < uint32(l0+l1) {
		goto X
	}
	return -1
Y:
	return A - l0
Z:
	if A != 0 {
		goto Y
	}
	return -1
f:
	goto Z
V:
	A = l0 + z + -1
	goto f
X:
	B = l1 + -1
aa:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	if b1 == au {
		goto ab
	}
	aw = -1
	ax = B + aw
	if uint32(l0+ax+1) <= uint32(l0) {
		b = aw
		goto a
	}
	B = ax
	goto aa
ab:
	return B
h:
	aA = ay + -1
	if aA != 0 {
		S = S + 1
		ay = aA
		T = U
		goto r
	}
	b = U
	goto a
B:
	be = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bf = be << (uint(p) % 32)
	q = l3 + -1
	if q&be != 0 {
		goto ac
	}
	bj = q
	ad = bf
	ae = q
ad:
	if l3 == 2 {
		ag = ad
		bt = ae
		goto ae
	}
	r = bj
	bk = ad
	bl = ae
af:
	bm = r + -2
	bn = l2 + r
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if bo == p {
		goto ag
	}
	bp = bl
ah:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bn+-1))))
	if bq == p {
		goto ai
	}
	af = bp
aj:
	br = 1
	bs = int32(int64(br<<(uint(bq)%32)) | int64(int32(int64(br<<(uint(bo)%32))|int64(bk))))
	if 2 < r {
		r = bm
		bk = bs
		bl = af
		goto af
	}
	ag = bs
	bt = af
ae:
	bu = l1 - l3
	if 0 <= bu {
		goto ak
	}
	return -1
C:
	a5 = 2
	if uint32(int32(uint32(l1)>>(uint(a5)%32))) <= uint32(int32(uint32(l3)>>(uint(a5)%32))*3) {
		goto al
	}
	if l5 != 1 {
		goto am
	}
	b8 = m.G0
	a6 = 96
	aa = b8 - a6
	m.G0 = aa
	a7 = aa + 8
	Fn3229(m, l2, l3, a7)
	a = m.M
	b9 = Fn3230(m, l0, l1, a7)
	a = m.M
	m.G0 = aa + a6
	return b9
F:
	aJ = V
	goto G
H:
	E = f + (D ^ -2)
	goto I
K:
	aP = f + (Y ^ -1)
	goto L
O:
	n = 0
an:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e+n))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+n))))
	if b5 == b6 {
		goto ao
	}
	if aU == n {
		goto k
	}
	aY = e + 1
	if F < aY {
		goto ap
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aY))))
	if int32(uint32(aT)>>(uint(b7)%32))&1 == 0 {
		aZ = l3
		goto aq
	}
ap:
	aZ = aR
aq:
	G = aZ + e
	o = l
	goto e
P:
	aX = 0
	goto Q
k:
	if l5 != 0 {
		b = e
		goto a
	}
	a1 = l + 1
	if a1 != l4 {
		goto ar
	}
	return l4
ao:
	a0 = n + 1
	if aU != a0 {
		n = a0
		goto an
	}
	goto k
ar:
	G = e + f
	o = a1
	goto e
R:
	a4 = -1
	goto S
al:
	cb = Fn3228(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	return cb
am:
	ca = m.G0
	H = ca - 96
	m.G0 = H
	a8 = H + 8
	Fn3229(m, l2, l3, a8)
	a = m.M
	a9 = Fn3230(m, l0, l1, a8)
	a = m.M
	if a9 != -1 {
		goto as
	}
	I = 0
g:
	m.G0 = H + 96
	return I
as:
	if l4 == 1 {
		I = l4
		goto g
	}
	ba = 0
	bb = a9
	ab = 1
at:
	ac = ba + l3 + bb
	bc = Fn3230(m, l0+ac, l1-ac, H+8)
	a = m.M
	if bc == -1 {
		goto au
	}
	bd = ab + 1
	if l4 == bd {
		I = l4
		goto g
	}
	ba = ac
	bb = bc
	ab = bd
	goto at
au:
	I = ab
	goto g
ac:
	bg = l3 + -2
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l2+q))))
	if bh == p {
		goto av
	}
	bi = q
aw:
	bj = bg
	ad = int32(int64(int32(1)<<(uint(bh)%32)) | int64(bf))
	ae = bi
	goto ad
av:
	bi = bg
	goto aw
ag:
	bp = r + -1
	goto ah
ai:
	af = bm
	goto aj
ak:
	bv = -1
	i = bu
ax:
	ah = l0 + i
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cc != p {
		goto ay
	}
	J = l3
az:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bv+i+J))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2+bv+J))))
	if cd == ce {
		goto aA
	}
	if i == 0 {
		goto aB
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ah+-1))))
	if int32(uint32(ag)>>(uint(cf)%32))&1 == 0 {
		ai = l3
		goto l
	}
aB:
	ai = bt
l:
	by = -1
	bz = i - ai
	if 0 < bz {
		i = bz + by
		goto ax
	}
	b = by
	goto a
ay:
	if i != 0 {
		goto aC
	}
	return -1
aD:
	b = i
	goto a
aA:
	bw = J + -1
	if 1 < bw {
		J = bw
		goto az
	}
	goto aD
aC:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ah+-1))))
	if int32(uint32(ag)>>(uint(cg)%32))&1 != 0 {
		goto aE
	}
	bx = l3
aF:
	ai = bx
	goto l
aE:
	bx = 0
	goto aF
x:
	return aq - l0
d:
	aq = 0
	goto w
b:
	if h == 0 {
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cq == g&255 {
		ap = c
		O = d
		goto m
	}
	if uint32(d) < 4 {
		ap = c
		O = d
		goto m
	}
	N = c
	an = d
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	bU = cr ^ g&255*16843009
	bV = -2139062144
	if (16843008-bU|bU)&bV != bV {
		j = N
		k = an
		goto c
	}
	bW = N + 4
	ao = an + -4
	if 3 < uint32(ao) {
		N = bW
		an = ao
		goto aG
	}
	ap = bW
	O = ao
m:
	if O == 0 {
		goto d
	}
	j = ap
	k = O
	goto c
i:
	h = base.B2i32(l1 != bL)
	c = l0
	d = l1
	goto b
t:
	s = l1 + -1
	bM = 0
	bN = base.B2i32(s != bM)
	t = l0 + 1
	if t&3 == bM {
		h = bN
		c = t
		d = s
		goto b
	}
	if s == 0 {
		h = bN
		c = t
		d = s
		goto b
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cn == g&255 {
		j = t
		k = s
		goto c
	}
	u = l1 + -2
	bO = 0
	bP = base.B2i32(u != bO)
	v = l0 + 2
	if v&3 == bO {
		h = bP
		c = v
		d = u
		goto b
	}
	if u == 0 {
		h = bP
		c = v
		d = u
		goto b
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if co == g&255 {
		j = v
		k = u
		goto c
	}
	w = l1 + -3
	bQ = 0
	bR = base.B2i32(w != bQ)
	bS = 3
	x = l0 + bS
	if x&bS == bQ {
		h = bR
		c = x
		d = w
		goto b
	}
	if w == 0 {
		h = bR
		c = x
		d = w
		goto b
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cp == g&255 {
		j = x
		k = w
		goto c
	}
	bT = l1 + -4
	h = base.B2i32(bT != 0)
	c = l0 + 4
	d = bT
	goto b
v:
	bY = bX + -1
	if bY != 0 {
		P = P + 1
		bX = bY
		goto u
	}
	goto d
	goto d
}
func Fn3224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bq, c, W, au, s, t, j, B, av, aw, ax, C, br, ay, az int32
	var aA, g, D, E, F, aB, X, aC, aD, u, G, v, k, aE, aF, aG int32
	var H, bs, aH, aI, aJ, I, J, h, K, aK, bt, b, L, Y, Z, aa int32
	var aL, aM, aN, aO, aP, w, bu, aQ, aR, aS, i, aT, bv, N, bw, aU int32
	var aV, l, aW, O, x, ab, ac, bx, aX, aY, ad, e, n, y, ae, aZ int32
	var a0, a1, a2, o, by, P, af, a3, Q, z, R, ag, ah, p, bz, bA int32
	var a4, a5, S, bB, bC, a6, ai, bD, T, a7, a8, a9, aj, ak, ba, bb int32
	var U, bE, bc, V, bd, be, al, bf, am, bF, bG, bg, bh, bi, bj, A int32
	var bH, an, q, bk, ao, r, bI, bJ, bl, bm, ap, bn, aq, bK, bL, bo int32
	var bp, ar, as, d int32
	var f int64
	_, _, _ = br, bs, bt
	at = 0
	bq = m.G0
	c = bq - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	W = 1
	au = W
	s = at
	t = W
	j = W
	B = at
l:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l2+au))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2+s+B))))
	if uint32(av) < uint32(aw) {
		goto m
	}
	if av == aw {
		goto n
	}
	ax = 1
	g = t
	D = t + ax
	E = ax
	F = 0
c:
	aB = D + F
	if aB < l3 {
		au = aB
		s = g
		t = D
		j = E
		B = F
		goto l
	}
	X = 1
	aC = 0
	aD = X
	u = X
	G = aC
	v = aC
	k = X
o:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l2+v+G))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aD))))
	if uint32(aF) <= uint32(aE) {
		goto p
	}
	aG = u + G + 1
	I = aG
	J = 0
	h = v
	K = aG - v
d:
	aK = I + J
	if aK < l3 {
		aD = aK
		u = I
		G = J
		v = h
		k = K
		goto o
	}
	bt = base.B2i32(h < g)
	if h < g {
		goto q
	}
	b = h
r:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	if h < g {
		goto s
	}
	L = K
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	Y = 0
	if b == Y {
		w = Y
		goto e
	}
	Z = l2
	aa = l2 + L
	aL = b
u:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aM != aN {
		goto v
	}
	aO = 1
	aP = aL + -1
	if aP != 0 {
		Z = Z + aO
		aa = aa + aO
		aL = aP
		goto u
	}
	w = Y
e:
	bu = base.B2i32(w == 0)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bu
	if w == 0 {
		i = L
		goto w
	}
	aQ = l3 - b
	if aQ < b {
		goto x
	}
	aR = aQ
y:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aS
	i = aS
w:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	aT = l3 + -1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aT))))
	N = 0
z:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l3+l2+-2+N))))
	if (bw^bv)&63 != 0 {
		goto A
	}
	aU = 1 - N
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aU
	l = aU
B:
	aW = 255
	if uint32(l3) < uint32(aW) {
		goto C
	}
	O = aW
D:
	f = base.I64_extend_i32_u(O) * 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	x = c + 32
	ab = l3 - O
	ac = O + -1
E:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ab))))
	*(*uint8)(unsafe.Add(a, uint32(x+bx&63))) = uint8(ac)
	aX = ab + 1
	if aX < l3 {
		ab = aX
		ac = ac + -1
		goto E
	}
	aY = l + b
	if l3 < aY {
		goto F
	}
	ad = aY
G:
	e = l0 + l1
	n = -1
	y = l0 + l3 + n
	if w != 0 {
		goto H
	}
	if uint32(e) <= uint32(y) {
		d = n
		goto a
	}
	ae = l3 - i
	if ae < b {
		goto I
	}
	aZ = ae
J:
	a0 = 1
	a1 = aZ - b + a0
	a2 = 0
	o = y
f:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(x+by&63))))
	af = o + P
	if P != 0 {
		goto K
	}
	a3 = 5
L:
	switch a3 {
	case 0:
		o = af
		goto f
	default:
		d = n
	case 5:
		goto M
	}
a:
	m.G0 = c + 96
	return d
m:
	aA = t + B + 1
	g = s
	D = aA
	E = aA - s
	F = 0
	goto c
n:
	C = B + 1
	br = base.B2i32(C == j)
	if C == j {
		goto N
	}
	ay = C
O:
	if C == j {
		goto P
	}
	az = 0
Q:
	g = s
	D = az + t
	E = j
	F = ay
	goto c
N:
	ay = 0
	goto O
P:
	az = j
	goto Q
p:
	if aF != aE {
		goto R
	}
	H = G + 1
	bs = base.B2i32(H == k)
	if H == k {
		goto S
	}
	aH = H
T:
	if H == k {
		goto U
	}
	aI = 0
V:
	I = aI + u
	J = aH
	h = v
	K = k
	goto d
R:
	aJ = 1
	I = u + aJ
	J = 0
	h = u
	K = aJ
	goto d
S:
	aH = 0
	goto T
U:
	aI = k
	goto V
q:
	b = g
	goto r
s:
	L = E
	goto t
v:
	w = aM - aN
	goto e
x:
	aR = b
	goto y
W:
	l = l3
	goto B
A:
	aV = N + -1
	if 0 < aT+aV {
		N = aV
		goto z
	}
	goto W
C:
	O = l3
	goto D
F:
	ad = l3
	goto G
g:
	d = Q + (a2 - l3) + 1 - l0
	goto a
H:
	if uint32(e) <= uint32(y) {
		d = n
		goto a
	}
	if i < l {
		goto X
	}
	ak = i
Y:
	ba = 0 - l3
	if b < l3 {
		goto Z
	}
	bb = -1
	U = y
h:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(x+bE&63))))
	V = U + bc
	if bc != 0 {
		goto aa
	}
	bd = 17
ab:
	switch bd {
	case 0:
		U = V
		goto h
	default:
		d = bb
		goto a
	case 17:
		goto ac
	}
I:
	aZ = b
	goto J
M:
	Q = af
	z = 0
	R = o + (a0 - l3) + P
	ag = o + (a2 - b) + P + 1
ad:
	if z < b {
		goto ae
	}
	ah = z
af:
	if l3 <= ah {
		goto i
	}
	p = ah
ag:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l2+p))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(R+p))))
	if bz != bA {
		goto ah
	}
	a4 = p + 1
	if l3 == a4 {
		goto i
	}
	p = a4
	goto ag
K:
	a3 = base.B2i32(uint32(e) <= uint32(af))
	goto L
j:
	if uint32(aj) < uint32(e) {
		o = aj
		goto f
	}
	d = n
	goto a
ai:
	aj = a9
	goto j
i:
	if b <= z {
		goto g
	}
	S = z
aj:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l2+S))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(R+S))))
	if bB != bC {
		goto ak
	}
	a6 = S + 1
	if b == a6 {
		goto g
	}
	S = a6
	goto aj
ae:
	ah = b
	goto af
ah:
	if p < ad {
		goto al
	}
	a5 = ag + p
am:
	aj = a5
	goto j
al:
	a5 = Q + l
	goto am
ak:
	ai = Q + i
	if uint32(e) <= uint32(ai) {
		d = n
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x+bD&63))))
	if T < a1 {
		goto an
	}
	a7 = T
ao:
	if T != 0 {
		goto ap
	}
	a8 = 0
aq:
	a9 = ai + a8
	if T == 0 {
		Q = a9
		z = ae
		R = R + i
		ag = ag + i
		goto ad
	}
	goto ai
an:
	a7 = a1
	goto ao
ap:
	a8 = a7
	goto aq
X:
	ak = l
	goto Y
b:
	d = as - l0
	goto a
Z:
	bj = -1
	A = y
k:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(x+bH&63))))
	q = A + an
	if an != 0 {
		goto ar
	}
	bk = 17
as:
	switch bk {
	case 0:
		A = q
		goto k
	default:
		d = bj
		goto a
	case 17:
		goto at
	}
ac:
	be = V + ba + 1
	al = be
	bf = b
	am = l2
au:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bF != bG {
		goto av
	}
	bg = 1
	bh = bf + -1
	if bh == 0 {
		as = be
		goto b
	}
	al = al + bg
	bf = bh
	am = am + bg
	goto au
aa:
	bd = base.B2i32(uint32(e) <= uint32(V))
	goto ab
av:
	bi = V + ak
	if uint32(bi) < uint32(e) {
		U = bi
		goto h
	}
	d = bb
	goto a
at:
	ao = q + ba + 1
	r = 0
aw:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l2+b+r))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(A+(1-l3)+b+an+r))))
	if bI == bJ {
		goto ax
	}
	if b+r < ad {
		goto ay
	}
	bl = q + r + 1
az:
	ar = bl
aA:
	if uint32(ar) < uint32(e) {
		A = ar
		goto k
	}
	d = bj
	goto a
ar:
	bk = base.B2i32(uint32(e) <= uint32(q))
	goto as
aB:
	if b < 1 {
		as = ao
		goto b
	}
	ap = ao
	bn = b
	aq = l2
aC:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bK != bL {
		goto aD
	}
	bo = 1
	bp = bn + -1
	if bp == 0 {
		as = ao
		goto b
	}
	ap = ap + bo
	bn = bp
	aq = aq + bo
	goto aC
ax:
	bm = r + 1
	if l3-b != bm {
		r = bm
		goto aw
	}
	goto aB
ay:
	bl = q + l
	goto az
aD:
	ar = q + ak
	goto aA
}
func Fn3262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, P, bA, y, Q, k, au, av, aw, bB, bC, z, bD, bE, bF, R int32
	var ax, bG, ay, bH, az, h, l, A, aA, bI, f, r, S, B, s, T int32
	var U, V, aB, W, bJ, bK, bL, C, aC, aD, bM, X, Y, D, E, aE int32
	var aF, Z, aG, F, aH, bN, aa, ab, aI, aJ, ac, aK, G, aL, bO, ad int32
	var ae, aM, aN, af, aO, H, aP, bP, ag, ah, aQ, e, I, aR, aS, bQ int32
	var aT, aU, aV, aW, aX, aY, aZ, t, a0, a1, bR, a2, ai, a3, bS, a4 int32
	var a5, u, a6, a7, n, a8, aj, a9, ba, bb, ak, v, J, K, L, o int32
	var bT, bU, bV, c, bW, bc, bd, bX, bY, al, bZ, b0, b1, b2, b, be int32
	var bf, b3, i, am, an, w, g, x, b4, b5, b6, j, b7, p, bg, ao int32
	var bh, ap, b8, bi, bj, aq, bk, ar, bl, bm, bn, N, O, bo, b9, as int32
	var bp, bq, br, at, bs, ca, bt, bu, bv, q, bw, bx, by, cb, cc, d int32
	bz = m.G0
	P = bz - 16
	m.G0 = P
	if l3 == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	Q = bA
j:
	k = 0
	au = Fn4244(m, l1, l2, k, l3, 20226812, k, 1, k, k, P+12)
	a = m.M
	if au == k {
		d = k
		goto a
	}
	av = au
	aw = Q
q:
	if l2 == 0-aw {
		h = 8
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	bC = m.G0
	z = bC - 16
	m.G0 = z
	bD = Fn1653(m, bB, z+12)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bE == 0 {
		R = bD
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bF, 16791302)
	a = m.M
	R = -1
r:
	m.G0 = z + 16
	if R != -1 {
		h = R
		goto f
	}
	ax = 0
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(bG+88)))
	if ay == ax {
		az = ax
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = bH
s:
	if az == 0 {
		h = -1
		goto f
	}
	d = 0
a:
	m.G0 = P + 16
	return d
t:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	y = 0
	if l1 == y {
		Q = y
		goto j
	}
	if uint32(l2) < 2 {
		av = l1
		aw = y
		goto q
	}
	Q = y
	goto j
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if A&32 == 0 {
		goto u
	}
	if A&64 != 0 {
		goto v
	}
	aA = 28
w:
	f = l0 + aA
x:
	if l < 1 {
		goto y
	}
	r = int32(uint32(A)>>2) & 7
	if h < 1 {
		goto z
	}
	S = 0
	B = S
	s = S
	T = f
	U = f
	V = S
	aB = l
	W = f
A:
	switch r + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	C = bL
k:
	if C == 9 {
		goto D
	}
	if s == 2147483647 {
		goto c
	}
	aC = 1
	aD = s + aC
	switch C + -10 {
	case 0, 3:
		goto E
	default:
		Y = B + aC
		D = aD
		E = V
	}
l:
	aE = aB + -1
	if aE != 0 {
		B = Y
		s = D
		T = T + 1
		U = U + 2
		V = E
		aB = aE
		W = W + 4
		goto A
	}
	e = D
	I = E
g:
	if I != 0 {
		goto F
	}
y:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aR != 20225472 {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aS <= 1073741823 {
		goto H
	}
	u = l0
e:
	d = u
	goto a
u:
	bI = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = bI
	goto x
v:
	aA = 20
	goto w
c:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, cc, 16900411)
	a = m.M
	d = cb
	goto a
F:
	if r == 2 {
		goto I
	}
	a6 = 1114111
J:
	if r == 1 {
		goto K
	}
	a7 = a6
L:
	if A&64 != 0 {
		goto M
	}
	n = a7
N:
	if e != 0 {
		goto O
	}
	b = 20275416
b:
	if b != 0 {
		goto P
	}
	d = 0
	goto a
z:
	switch r + -1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	aN = 0
	af = f
	aO = l
	H = aN
	aP = aN
S:
	bP = *(*int32)(unsafe.Add(a, uint32(af)))
	if bP != 9 {
		goto T
	}
	ag = H
	ah = 1
U:
	aQ = aO + -1
	if aQ != 0 {
		af = af + 4
		aO = aQ
		H = ag
		aP = ah
		goto S
	}
	e = ag
	I = ah
	goto g
B:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	C = bK
	goto k
C:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	C = bJ
	goto k
D:
	bM = base.I32_rem_s(B, h)
	X = h - bM
	if X^2147483647 < s {
		goto c
	}
	Y = X + B
	D = X + s
	E = 1
	goto l
E:
	Y = 0
	D = aD
	E = V
	goto l
R:
	aJ = 0
	ac = f
	aK = l
	G = aJ
	aL = aJ
V:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if bO != 9 {
		goto W
	}
	ad = G
	ae = 1
X:
	aM = aK + -1
	if aM != 0 {
		ac = ac + 2
		aK = aM
		G = ad
		aL = ae
		goto V
	}
	e = ad
	I = ae
	goto g
Q:
	aF = 0
	Z = f
	aG = l
	F = aF
	aH = aF
Y:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bN != 9 {
		goto Z
	}
	aa = F
	ab = 1
aa:
	aI = aG + -1
	if aI != 0 {
		Z = Z + 1
		aG = aI
		F = aa
		aH = ab
		goto Y
	}
	e = aa
	I = ab
	goto g
Z:
	if F == 2147483647 {
		goto c
	}
	aa = F + 1
	ab = aH
	goto aa
W:
	if G == 2147483647 {
		goto c
	}
	ad = G + 1
	ae = aL
	goto X
T:
	if H == 2147483647 {
		goto c
	}
	ag = H + 1
	ah = aP
	goto U
G:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aR+87))))
	if bQ&16 != 0 {
		goto ab
	}
	Fn4147(m, 16960939, 2441)
	a = m.M
	u = 0
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS + 1
	u = l0
	goto e
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aU&64 != 0 {
		aZ = 127
		goto ac
	}
	aV = 2
	aW = int32(uint32(aU)>>(uint(aV)%32)) & 7
	if aW == aV {
		goto ad
	}
	aX = 1114111
ae:
	if aW == 1 {
		goto af
	}
	aY = aX
ag:
	aZ = aY
ac:
	t = Fn3042(m, aT, aZ)
	a = m.M
	if t != 0 {
		goto ah
	}
	u = 0
	goto e
ad:
	aX = 65535
	goto ae
af:
	aY = 255
	goto ag
ah:
	a0 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if a0&32 == 0 {
		goto ai
	}
	if a0&64 != 0 {
		goto aj
	}
	a1 = 28
ak:
	a2 = t + a1
al:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ai&32 == 0 {
		goto am
	}
	if ai&64 != 0 {
		goto an
	}
	a3 = 28
ao:
	a4 = l0 + a3
ap:
	a5 = int32(uint32(ai)>>2) & 7 * aT
	if a5 == 0 {
		goto aq
	}
	base.MemoryCopy(m, a2, a4, a5)
aq:
	u = t
	goto e
ai:
	bR = *(*int32)(unsafe.Add(a, uint32(t+28)))
	a2 = bR
	goto al
aj:
	a1 = 20
	goto ak
am:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	a4 = bS
	goto ap
an:
	a3 = 20
	goto ao
P:
	be = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if be&32 == 0 {
		goto ar
	}
	if be&64 != 0 {
		goto as
	}
	bf = 28
at:
	i = b + bf
au:
	am = 0
	an = r + -1
	w = am
	g = am
	x = am
av:
	switch an {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f+w<<2)))
	j = b6
m:
	if j != 9 {
		goto ay
	}
	if h < 1 {
		N = g
		O = x
		goto h
	}
	b7 = base.I32_rem_s(x, h)
	p = h - b7
	switch an {
	default:
	case 1:
		goto az
	case 2:
		goto t
	case 3:
		goto aA
	}
	if p == 0 {
		goto d
	}
	base.MemoryFill(m, i+g, int32(32), p)
d:
	N = p + g
	O = p + x
h:
	bo = w + 1
	if bo != l {
		w = bo
		g = N
		x = O
		goto av
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch b9 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		d = b
		goto a
	}
I:
	a6 = 65535
	goto J
K:
	a7 = 255
	goto L
M:
	n = 127
	goto N
O:
	if 128 <= uint32(n) {
		goto aD
	}
	a8 = 1
	v = 20
	J = a8
	K = 0
	L = 64
	o = a8
i:
	if -1 < e {
		goto aE
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bU, 16786371)
	a = m.M
	b = bT
	goto b
aF:
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, b2, 16786321)
	a = m.M
	b = b1
	goto b
aD:
	aj = 28
	if !(256 <= uint32(n)) {
		a9 = 1
		ba = 0
		v = aj
		J = a9
		K = ba
		L = ba
		o = a9
		goto i
	}
	if !(65536 <= uint32(n)) {
		bb = 0
		v = aj
		J = bb
		K = 1
		L = bb
		o = 2
		goto i
	}
	if 1114112 <= uint32(n) {
		goto aF
	}
	ak = 0
	v = aj
	J = ak
	K = ak
	L = ak
	o = 4
	goto i
aE:
	if !(uint32(e) < uint32(int32(uint32(v^2147483647)>>(uint(base.I32_ctz(o))%32)))) {
		bV = Fn4137(m)
		a = m.M
		b = bV
		goto b
	}
	c = Fn2372(m, v+o*(e+1))
	a = m.M
	if c == 0 {
		bW = Fn4137(m)
		a = m.M
		b = bW
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20225472
	bc = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bc + 1
aG:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	bd = c + 16
	bX = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bX&-256 | o<<2 | L | 32
	if !(127 < uint32(n)) {
		bY = 0
		*(*uint8)(unsafe.Add(a, uint32(c+20+e))) = uint8(bY)
		b = c
		goto b
	}
	al = c + 28
	if J != 0 {
		bZ = 0
		*(*uint8)(unsafe.Add(a, uint32(al+e))) = uint8(bZ)
		*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
		b = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	if K != 0 {
		b0 = 0
		*(*uint16)(unsafe.Add(a, uint32(al+e<<1))) = uint16(b0)
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(al+e<<2))) = 0
	b = c
	goto b
ar:
	b3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	i = b3
	goto au
as:
	bf = 20
	goto at
ax:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(f+w<<1))))
	j = b5
	goto m
aw:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	j = b4
	goto m
ay:
	switch an {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(i+g<<2))) = j
n:
	bm = 1
	bn = g + bm
	switch j + -10 {
	case 0, 3:
		goto aJ
	default:
		N = bn
		O = x + bm
		goto h
	}
aA:
	bj = 2
	aq = i + g<<(uint(bj)%32)
	bk = aq + p<<(uint(bj)%32)
	if uint32(bk) <= uint32(aq) {
		goto d
	}
	ar = aq
aK:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 32
	bl = ar + 4
	if uint32(bl) < uint32(bk) {
		ar = bl
		goto aK
	}
	goto d
az:
	bg = 1
	ao = i + g<<(uint(bg)%32)
	bh = ao + p<<(uint(bg)%32)
	if uint32(bh) <= uint32(ao) {
		goto d
	}
	ap = ao
aL:
	b8 = 32
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(b8)
	bi = ap + 2
	if uint32(bi) < uint32(bh) {
		ap = bi
		goto aL
	}
	goto d
aI:
	*(*uint16)(unsafe.Add(a, uint32(i+g<<1))) = uint16(j)
	goto n
aH:
	*(*uint8)(unsafe.Add(a, uint32(i+g))) = uint8(j)
	goto n
aJ:
	N = bn
	O = 0
	goto h
o:
	Fn2144(m, b)
	a = m.M
	d = by
	goto a
aC:
	at = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if at&28 == 4 {
		goto aM
	}
	d = b
	goto a
aB:
	as = 20275416
	if b == as {
		d = as
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bp {
		d = as
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = 20275416
	if bq == 0 {
		by = br
		goto o
	}
	d = br
	goto a
aM:
	if at&32 == 0 {
		goto aN
	}
	if at&64 != 0 {
		goto aO
	}
	bs = 28
aP:
	bt = b + bs
aQ:
	bu = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	bv = bu & 255
	if bu < 0 {
		goto aR
	}
	q = bv*24 + 20302276
aS:
	if b == q {
		d = q
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bw {
		d = q
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	if bx != 0 {
		d = q
		goto a
	}
	by = q
	goto o
aN:
	ca = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bt = ca
	goto aQ
aO:
	bs = 20
	goto aP
aR:
	q = bv<<5 + 20301252
	goto aS
}
func Fn3367(m *base.Module, l0 int32) {
	a := m.M
	var bs, l, Z, aa, bt, bu, bv, ab, n, bw, bx, by, bz, bA, bB, bC int32
	var ac, B, ad, ae, bD, af, f, ag, b, ah, bE, C, ai, h, aj, bF int32
	var bG, bH, bI, ak, D, al, am, bJ, an, bK, E, r, bL, ao, F, bM int32
	var G, ap, g, bN, H, aq, ar, bO, bP, bQ, bR, as, I, at, au, bS int32
	var av, aw, ax, ay, az, aA, aB, aC, d, aD, bT, bU, aE, aF, bV, bW int32
	var s, t, bX, bY, aG, aH, J, o, aI, aJ, aK, aL, aM, K, aN, bZ int32
	var aO, b0, e, aP, aQ, b1, b2, aR, aS, i, aT, j, aU, b3, b4, b5 int32
	var b6, aV, L, aW, aX, b7, aY, b8, N, u, b9, aZ, O, ca, P, Q int32
	var cb, a0, R, cc, cd, a1, v, a2, a3, c, p, a4, k, a5, ce, cf int32
	var cg, ch, a6, S, a7, a8, ci, a9, cj, T, w, ck, ba, U, bb, q int32
	var V, bc, bd, be, cl, cm, bf, bg, W, bh, x, y, bi, X, cn, z int32
	var co, bj, Y, bk, bl, bm, bn, bo, cp, cq, bp, A, bq, br int32
	_, _ = bu, by
	bs = m.G0
	l = bs - 16
	m.G0 = l
	if l0 == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+104)))
	if aa == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bt == 0 {
		goto w
	}
h:
	bu = 0
	bv = m.G0
	ab = 16
	n = bv - ab
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n))) = 16960798
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1044
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	bx = *(*int32)(unsafe.Add(a, _consts[3]))
	by = Fn4108(m, bw, bx, 16879944, n)
	a = m.M
	m.G0 = n + ab
a:
	m.G0 = l + 16
	return
w:
	bz = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	if -1 < bz {
		goto i
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if bA&2 == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	bC = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	ac = bC + -1
	B = bB + ac*28
	ad = B + 91548
	if 10 < uint32(ac) {
		goto x
	}
	ae = B + 97240
y:
	bD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	if bD == l0 {
		goto z
	}
	af = ae
A:
	f = af + 24
B:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if ag == 0 {
		goto a
	}
	b = ag
c:
	ah = b + 12
	bE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bE != 0 {
		g = b
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if C == 20228852 {
		goto k
	}
	if C == 20228184 {
		goto k
	}
	if C != 20228640 {
		g = b
		goto j
	}
k:
	ai = b + 8
	h = *(*int32)(unsafe.Add(a, uint32(ai)))
	if h == 20198636 {
		G = b
		goto C
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(aj+84)))
	if -1 < bF {
		goto l
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h+84))))
	if bG&2 == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, _consts[5]))
	bI = *(*int32)(unsafe.Add(a, uint32(h+180)))
	ak = bI + -1
	D = bH + ak*28
	al = D + 91548
	if 10 < uint32(ak) {
		goto D
	}
	am = D + 97240
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	if bJ == h {
		goto F
	}
	an = am
G:
	E = an + 24
H:
	r = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if bL != b {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = r
I:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 20198636
	ao = b + 20
	F = *(*int32)(unsafe.Add(a, uint32(ao)))
	if F == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F+24))) = r
J:
	if r == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r+20))) = F
K:
	*(*int64)(unsafe.Add(a, uint32(ao))) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	G = bM
C:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = ap
	if G == ap {
		goto m
	}
	g = G
j:
	bN = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bN != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if H == 20228184 {
		b = g
		goto c
	}
	if H == 20228640 {
		b = g
		goto c
	}
	if H == 20228852 {
		b = g
		goto c
	}
m:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+104)))
	if ar == 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aq+84)))
	if -1 < bO {
		goto n
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if bP&2 == 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	bR = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	as = bR + -1
	I = bQ + as*28
	at = I + 91548
	if 10 < uint32(as) {
		goto L
	}
	au = I + 97240
M:
	bS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[15])))
	if bS == l0 {
		goto N
	}
	av = au
O:
	aw = av + 24
P:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		goto a
	}
	ay = 0
	az = ay
	aA = ay
	aB = ax
Q:
	aC = az + -1
	d = aA + 2
	aD = *(*int32)(unsafe.Add(a, uint32(aB+24)))
	if aD != 0 {
		az = aC
		aA = d
		aB = aD
		goto Q
	}
	if aC == 0 {
		goto a
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	aE = bU + 88
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bT
	if d != 0 {
		goto R
	}
	e = 20309452
d:
	if e == 0 {
		goto S
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP == 0 {
		goto o
	}
	aQ = e + 16
	c = aP
	p = 0
T:
	a4 = c + 8
	k = *(*int32)(unsafe.Add(a, uint32(a4)))
	if k == 20198636 {
		goto U
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(a5+84)))
	if -1 < ce {
		goto p
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(k+84))))
	if cf&2 == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	ch = *(*int32)(unsafe.Add(a, uint32(k+180)))
	a6 = ch + -1
	S = cg + a6*28
	a7 = S + 91548
	if 10 < uint32(a6) {
		goto V
	}
	a8 = S + 97240
W:
	ci = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[15])))
	if ci == k {
		goto X
	}
	a9 = a8
Y:
	T = a9 + 24
Z:
	w = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	if ck != c {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = w
aa:
	*(*int32)(unsafe.Add(a, uint32(a4))) = 20198636
	ba = c + 20
	U = *(*int32)(unsafe.Add(a, uint32(ba)))
	if U == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U+24))) = w
ab:
	if w == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(w+20))) = U
ac:
	*(*int64)(unsafe.Add(a, uint32(ba))) = 0
U:
	bb = c + 12
	q = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V < 1 {
		goto ad
	}
	if 1073741823 < uint32(V) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
ae:
	bc = 2
	bd = aQ + p<<(uint(bc)%32)
	*(*int32)(unsafe.Add(a, uint32(bd))) = c
	*(*int32)(unsafe.Add(a, uint32(bd+4))) = q
	be = p + bc
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if cl != 0 {
		W = be
		goto q
	}
	x = be
r:
	if x < 1 {
		goto o
	}
	y = aQ
	bi = 0
af:
	X = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if X == 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Fn862(m, X, cn)
	a = m.M
	if z != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	co = m.G0
	bj = 16
	Y = co - bj
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = l
	Fn4120(m, 16982383, l, 0)
	a = m.M
	m.G0 = Y + bj
b:
	bm = bi + 2
	if bm < x {
		y = y + 8
		bi = bm
		goto af
	}
o:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto s
	}
	Fn2144(m, e)
	a = m.M
s:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = cq + 88
	A = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aF
	if A == cp {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto e
	}
	Fn2144(m, A)
	a = m.M
e:
	goto a
i:
	f = l0 + aa
	goto B
x:
	ae = ad
	goto y
z:
	af = ad
	goto A
l:
	bK = *(*int32)(unsafe.Add(a, uint32(aj+104)))
	E = h + bK
	goto H
D:
	am = al
	goto E
F:
	an = al
	goto G
n:
	aw = l0 + ar
	goto P
L:
	au = at
	goto M
N:
	av = at
	goto O
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+104)))
	aR = l0 + b2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		goto ah
	}
	i = aS
ai:
	aT = i + 8
	j = *(*int32)(unsafe.Add(a, uint32(aT)))
	if j == 20198636 {
		P = i
		goto aj
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aU+84)))
	if -1 < b3 {
		goto t
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if b4&2 == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[5]))
	b6 = *(*int32)(unsafe.Add(a, uint32(j+180)))
	aV = b6 + -1
	L = b5 + aV*28
	aW = L + 91548
	if 10 < uint32(aV) {
		goto ak
	}
	aX = L + 97240
al:
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	if b7 == j {
		goto am
	}
	aY = aX
an:
	N = aY + 24
ao:
	u = *(*int32)(unsafe.Add(a, uint32(i+24)))
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if b9 != i {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = u
ap:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 20198636
	aZ = i + 20
	O = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if O == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(O+24))) = u
aq:
	if u == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(u+20))) = O
ar:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(aR)))
	P = ca
aj:
	if P != 0 {
		i = P
		goto ai
	}
ah:
	Q = 0
	cb = m.G0
	a0 = 16
	R = cb - a0
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	Fn4120(m, 16839740, Q, Q)
	a = m.M
	m.G0 = R + a0
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = cd + 88
	v = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aF
	if v == cc {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto f
	}
	Fn2144(m, v)
	a = m.M
f:
	goto a
R:
	if !(-1 < d) {
		Fn4147(m, 16960884, 40)
		a = m.M
		e = 0
		goto d
	}
	if 20 < uint32(d) {
		goto as
	}
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[5]))
	s = bW + d<<3
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
	if t == bV {
		goto u
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16]))) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17]))) = bY + -1
	Fn2197(m, t)
	a = m.M
	J = t
at:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	o = J
au:
	aI = d << 2
	if aI == 0 {
		goto av
	}
	base.MemoryFill(m, o+16, int32(0), aI)
av:
	aJ = *(*int32)(unsafe.Add(a, _consts[5]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	K = o + -8
	*(*int32)(unsafe.Add(a, uint32(aM))) = K
	aN = o + -4
	bZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | bZ&3
	aO = aJ + 3824
	b0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = K
	e = o
	goto d
v:
	e = 0
	goto d
aw:
	aH = Fn4137(m)
	a = m.M
	if aH != 0 {
		o = aH
		goto au
	}
	goto v
u:
	aG = Fn4222(m, 20216096, d)
	a = m.M
	if aG != 0 {
		J = aG
		goto at
	}
	goto v
as:
	if 536870907 < uint32(d) {
		goto aw
	}
	goto u
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(aU+104)))
	N = j + b8
	goto ao
ak:
	aX = aW
	goto al
am:
	aY = aW
	goto an
p:
	cj = *(*int32)(unsafe.Add(a, uint32(a5+104)))
	T = k + cj
	goto Z
V:
	a8 = a7
	goto W
X:
	a9 = a7
	goto Y
q:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh != 0 {
		c = bh
		p = W
		goto T
	}
	x = W
	goto r
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
g:
	if cm == 0 {
		x = p
		goto r
	}
	W = p
	goto q
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		goto b
	}
	Fn2144(m, z)
	a = m.M
	goto b
}
func Fn3425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var cy, b, cz, J, cA, aA, aa, cB, cC, ab, cD, aB, v, cE, aC, aD int32
	var cF, c, aE, cG, aF, cH, aG, aH, cI, K, cJ, cK, cL, f, aI, ac int32
	var cM, aJ, L, cN, cO, cP, cQ, cR, cS, cT, cU, aK, cV, ad, cW, cX int32
	var aL, cY, ae, j, w, aM, aN, aO, N, aP, aQ, aR, aS, af, aT, aU int32
	var o, ag, aV, aW, cZ, aX, x, ah, aY, aZ, r, a0, a1, c0, ai, k int32
	var y, a2, a3, a4, O, a5, a6, a7, a8, aj, a9, ba, p, ak, bb, bc int32
	var c1, bd, z, al, be, bf, s, bg, bh, c2, am, l, A, bi, bj, bk int32
	var P, bl, bm, bn, bo, an, bp, bq, q, ao, br, bs, c3, bt, B, ap int32
	var bu, bv, t, bw, bx, by, aq, bz, c4, Q, ar, g, C, c5, bA, bB int32
	var R, as, c6, bC, bD, S, at, c7, bE, bF, d, T, c8, au, c9, da int32
	var bG, D, U, db, bH, bI, bJ, bK, bL, u, bM, bN, dc, bO, bP, bQ int32
	var dd, bR, de, V, h, bS, df, n, E, bT, bU, W, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, dg, F, dh, b5, b6, av, di, dj, e, X int32
	var b7, b8, b9, ca, cb, dk, cc, Y, cd, ce, dl, dm, cf, dn, do, G int32
	var dp, cg, ch, H, ci, dq, cj, dr, ck, ds, cl, cm, aw, cn, dt, du int32
	var ax, dv, I, co, cp, Z, cq, cr, cs, ct, ay, cu, cv, cw, az, cx int32
	var i int32
	_, _, _, _, _, _, _ = cE, cK, cR, cX, dh, dj, dp
	cy = m.G0
	b = cy - 208
	m.G0 = b
	cz = m.G0
	J = cz - 16
	m.G0 = J
	cA = Fn4735(m, l0)
	a = m.M
	if cA != 0 {
		goto Q
	}
	aA = Fn4396(m, 20301804)
	a = m.M
	if aA != 0 {
		v = aA
		goto s
	}
	aa = 0
	cB = *(*int32)(unsafe.Add(a, _consts[18]))
	cC = Fn4122(m, cB)
	a = m.M
	if cC == aa {
		c = aa
		goto m
	}
	Fn4127(m)
	a = m.M
	c = aa
m:
	m.G0 = J + 16
	if c != 0 {
		goto R
	}
	aE = 0
	cG = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*int32)(unsafe.Add(a, uint32(cG+88)))
	if aF == aE {
		aG = aE
		goto S
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	aG = cH
S:
	if aG == 0 {
		goto T
	}
	i = -1
b:
	m.G0 = b + 208
	return i
R:
	if c != 0 {
		goto U
	}
	cf = 0
V:
	if cf != 0 {
		goto W
	}
	dn = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, dn, 16927909)
	a = m.M
o:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if cw <= 1073741823 {
		goto X
	}
	i = -1
	goto b
s:
	cE = Fn2158(m, v, 20283392, J+12)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto t
	}
	Fn2144(m, v)
	a = m.M
t:
	cF = *(*int32)(unsafe.Add(a, uint32(J)+12))
	c = cF
	goto m
Q:
	ab = 0
	cD = Fn4345(m, l0)
	a = m.M
	if cD == ab {
		c = ab
		goto m
	}
	aB = Fn4353(m, 20301804)
	a = m.M
	if aB == 0 {
		c = ab
		goto m
	}
	v = aB
	goto s
T:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aH
	*(*int32)(unsafe.Add(a, uint32(b))) = l5
	cI = m.G0
	K = cI - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cK = Fn12661(m, b+64, 128, 17053009, cJ)
	a = m.M
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(b+191))) = uint8(cL)
	m.G0 = K + 16
	f = Fn2167(m, l1, 20280032)
	a = m.M
	if f == 0 {
		e = aH
		goto a
	}
	aI = 20299796
	ac = b + 204
	cM = m.G0
	aJ = 16
	L = cM - aJ
	m.G0 = L
	cN = *(*int32)(unsafe.Add(a, _consts[19]))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN+87))))
	if cO&aJ != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aI
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	cR = Fn4103(m, cQ, 17050044, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac))) = cP
	ad = -1
u:
	m.G0 = L + 16
	if 0 < ad {
		goto Z
	}
	cW = *(*int32)(unsafe.Add(a, _consts[20]))
	cX = Fn12646(m, 17054656, 16, 1, cW)
	a = m.M
	e = f
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if X == 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		goto p
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		goto p
	}
	Fn2144(m, X)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto q
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto q
	}
	Fn2144(m, e)
	a = m.M
q:
	cb = 0
	dk = *(*int32)(unsafe.Add(a, _consts[0]))
	cc = dk + 88
	Y = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb
	if Y == cb {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto r
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto r
	}
	Fn2144(m, Y)
	a = m.M
r:
	i = 0
	goto b
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aL != 0 {
		goto aa
	}
	cY = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, cY, 16925952)
	a = m.M
	ag = -1
v:
	if 0 <= ag {
		goto ab
	}
	e = f
	goto a
Y:
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(cU+3840)))
	if aK == 0 {
		*(*int32)(unsafe.Add(a, uint32(ac))) = 0
		ad = cS
		goto u
	}
	cV = Fn1799(m, aK, aI, ac)
	a = m.M
	ad = cV
	goto u
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aW = Fn4117(m)
	a = m.M
	if aV != 0 {
		goto ac
	}
	if aW != 0 {
		r = -1
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, cZ, 16902938)
	a = m.M
	a0 = -1
ad:
	if 0 <= a0 {
		goto ae
	}
	e = f
	goto a
aa:
	ae = -1
	j = Fn2167(m, aL, 20302124)
	a = m.M
	if j == 0 {
		o = ae
		goto c
	}
	w = Fn2152(m, l4)
	a = m.M
	if w != 0 {
		goto af
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		o = ae
		goto c
	}
	aN = -1
	aO = aM + aN
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		o = aN
		goto c
	}
	Fn2144(m, j)
	a = m.M
	ag = -1
	goto v
c:
	ag = o
	goto v
af:
	N = Fn862(m, j, w)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto w
	}
	Fn2144(m, w)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto x
	}
	Fn2144(m, j)
	a = m.M
x:
	if N == 0 {
		o = ae
		goto c
	}
	af = 0
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aT {
		o = af
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aU
	if aU != 0 {
		o = af
		goto c
	}
	Fn2144(m, N)
	a = m.M
	o = af
	goto c
ae:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if a1 != 0 {
		goto ag
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, c0, 16925952)
	a = m.M
	ak = -1
y:
	if 0 <= ak {
		goto ah
	}
	e = f
	goto a
g:
	a0 = r
	goto ad
ac:
	aX = -1
	if aW != 0 {
		r = aX
		goto g
	}
	x = Fn3052(m, b+64)
	a = m.M
	if x == 0 {
		r = aX
		goto g
	}
	ah = Fn1320(m, x, aV, 1)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		r = ah
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		r = ah
		goto g
	}
	Fn2144(m, x)
	a = m.M
	r = ah
	goto g
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+204))
	bc = Fn4117(m)
	a = m.M
	if bb != 0 {
		goto ai
	}
	if bc != 0 {
		s = -1
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, c1, 16902938)
	a = m.M
	bg = -1
aj:
	if 0 <= bg {
		goto ak
	}
	e = f
	goto a
ag:
	ai = -1
	k = Fn2167(m, a1, 20302124)
	a = m.M
	if k == 0 {
		p = ai
		goto d
	}
	y = Fn2152(m, f)
	a = m.M
	if y != 0 {
		goto al
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		p = ai
		goto d
	}
	a3 = -1
	a4 = a2 + a3
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		p = a3
		goto d
	}
	Fn2144(m, k)
	a = m.M
	ak = -1
	goto y
d:
	ak = p
	goto y
al:
	O = Fn862(m, k, y)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto z
	}
	Fn2144(m, y)
	a = m.M
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto A
	}
	Fn2144(m, k)
	a = m.M
A:
	if O == 0 {
		p = ai
		goto d
	}
	aj = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		p = aj
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ba
	if ba != 0 {
		p = aj
		goto d
	}
	Fn2144(m, O)
	a = m.M
	p = aj
	goto d
ak:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bh != 0 {
		goto am
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, c2, 16925952)
	a = m.M
	ao = -1
B:
	if 0 <= ao {
		goto an
	}
	e = f
	goto a
h:
	bg = s
	goto aj
ai:
	bd = -1
	if bc != 0 {
		s = bd
		goto h
	}
	z = Fn3052(m, 17053073)
	a = m.M
	if z == 0 {
		s = bd
		goto h
	}
	al = Fn1320(m, z, bb, 1)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		s = al
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		s = al
		goto h
	}
	Fn2144(m, z)
	a = m.M
	s = al
	goto h
an:
	br = *(*int32)(unsafe.Add(a, uint32(b)+204))
	bs = Fn4117(m)
	a = m.M
	if br != 0 {
		goto ao
	}
	if bs != 0 {
		t = -1
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, c3, 16902938)
	a = m.M
	bw = -1
ap:
	if 0 <= bw {
		goto aq
	}
	e = f
	goto a
am:
	am = -1
	l = Fn2167(m, bh, 20302124)
	a = m.M
	if l == 0 {
		q = am
		goto e
	}
	A = Fn2152(m, l2)
	a = m.M
	if A != 0 {
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		q = am
		goto e
	}
	bj = -1
	bk = bi + bj
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		q = bj
		goto e
	}
	Fn2144(m, l)
	a = m.M
	ao = -1
	goto B
e:
	ao = q
	goto B
ar:
	P = Fn862(m, l, A)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto C
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto C
	}
	Fn2144(m, A)
	a = m.M
C:
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto D
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto D
	}
	Fn2144(m, l)
	a = m.M
D:
	if P == 0 {
		q = am
		goto e
	}
	an = 0
	bp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bp {
		q = an
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bq
	if bq != 0 {
		q = an
		goto e
	}
	Fn2144(m, P)
	a = m.M
	q = an
	goto e
aq:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto E
	}
	Fn2144(m, f)
	a = m.M
E:
	if l7 == 0 {
		goto as
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l7+16)))
	if aq&32 == 0 {
		goto at
	}
	if aq&64 != 0 {
		goto au
	}
	bz = 28
av:
	Q = l7 + bz
aw:
	ar = 0
	g = *(*int32)(unsafe.Add(a, uint32(l7+8)))
	if g < 1 {
		d = ar
		goto f
	}
	switch int32(uint32(aq)>>2)&7 + -1 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
	S = 0
	at = Q
az:
	c7 = *(*int32)(unsafe.Add(a, uint32(at)))
	bE = c7 + -9
	if 23 < uint32(bE) {
		d = S
		goto f
	}
	if int32(1)<<(uint(bE)%32)&8388617 == 0 {
		d = S
		goto f
	}
	bF = S + 1
	if g != bF {
		S = bF
		at = at + 4
		goto az
	}
F:
	d = g
f:
	T = *(*int32)(unsafe.Add(a, uint32(l7+8)))
	if d != 0 {
		goto G
	}
	if g < T {
		goto G
	}
	c8 = Fn3182(m, l7)
	a = m.M
	h = c8
l:
	if h == 0 {
		e = ar
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bS != 0 {
		goto aA
	}
	df = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, df, 16925952)
	a = m.M
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto I
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto I
	}
	Fn2144(m, h)
	a = m.M
I:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	b4 = Fn4117(m)
	a = m.M
	if b3 != 0 {
		goto aB
	}
	if b4 != 0 {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, dg, 16902938)
	a = m.M
aC:
	e = ar
	goto a
i:
	bw = t
	goto ap
ao:
	bt = -1
	if bs != 0 {
		t = bt
		goto i
	}
	B = Fn3052(m, 17063705)
	a = m.M
	if B == 0 {
		t = bt
		goto i
	}
	ap = Fn1320(m, B, br, 1)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		t = ap
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		t = ap
		goto i
	}
	Fn2144(m, B)
	a = m.M
	t = ap
	goto i
as:
	av = 0
	di = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dj = Fn5139(m, di, l4, l5, 2, av, av)
	a = m.M
	e = av
	goto a
at:
	c4 = *(*int32)(unsafe.Add(a, uint32(l7+28)))
	Q = c4
	goto aw
au:
	bz = 20
	goto av
ay:
	R = 0
	as = Q
aD:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	bC = c6 + -9
	if 23 < uint32(bC) {
		d = R
		goto f
	}
	if int32(1)<<(uint(bC)%32)&8388617 == 0 {
		d = R
		goto f
	}
	bD = R + 1
	if g != bD {
		R = bD
		as = as + 2
		goto aD
	}
	goto F
ax:
	C = 0
aE:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+C))))
	bA = c5 + -9
	if 23 < uint32(bA) {
		d = C
		goto f
	}
	if int32(1)<<(uint(bA)%32)&8388617 == 0 {
		d = C
		goto f
	}
	bB = C + 1
	if g != bB {
		C = bB
		goto aE
	}
	goto F
G:
	if d < 0 {
		goto aF
	}
	if g < T {
		goto aG
	}
	au = T
aH:
	if -1 < au {
		goto aI
	}
aF:
	c9 = 0
	da = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4116(m, da, 16929449)
	a = m.M
	h = c9
	goto l
aI:
	bG = 20275416
	if g < d {
		V = bG
		goto n
	}
	if T <= d {
		V = bG
		goto n
	}
	D = au - d
	U = *(*int32)(unsafe.Add(a, uint32(l7+16)))
	if U&64 == 0 {
		goto aJ
	}
	if U&32 == 0 {
		goto aK
	}
	bH = l7 + 20
aL:
	bI = bH + d
	if D != 1 {
		goto aM
	}
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(bI))))
	bK = bJ & 255
	if bJ < 0 {
		goto aN
	}
	bL = bK*24 + 20302276
aO:
	h = bL
	goto l
aG:
	au = g
	goto aH
n:
	h = V
	goto l
aJ:
	bP = l7 + 28
	bQ = int32(uint32(U)>>2) & 7
	if U&32 != 0 {
		bR = bP
		goto aP
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = dd
aP:
	de = Fn3056(m, bQ, bR+bQ*d, D)
	a = m.M
	V = de
	goto n
aK:
	db = *(*int32)(unsafe.Add(a, uint32(l7+28)))
	bH = db
	goto aL
aM:
	u = Fn3042(m, D, 127)
	a = m.M
	if u != 0 {
		goto aQ
	}
	h = 0
	goto l
aN:
	bL = bK<<5 + 20301252
	goto aO
aQ:
	bM = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if bM&32 == 0 {
		goto aR
	}
	if bM&64 != 0 {
		goto aS
	}
	bN = 28
aT:
	bO = u + bN
aU:
	if D == 0 {
		V = u
		goto n
	}
	base.MemoryCopy(m, bO, bI, D)
	h = u
	goto l
aR:
	dc = *(*int32)(unsafe.Add(a, uint32(u+28)))
	bO = dc
	goto aU
aS:
	bN = 20
	goto aT
aA:
	n = Fn2167(m, bS, 20302124)
	a = m.M
	if n == 0 {
		goto k
	}
	E = Fn2152(m, l7)
	a = m.M
	if E != 0 {
		goto aV
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU == 0 {
		Fn2144(m, n)
		a = m.M
		goto H
	}
k:
	goto H
aV:
	W = Fn862(m, n, E)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto J
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto J
	}
	Fn2144(m, E)
	a = m.M
J:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto K
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto K
	}
	Fn2144(m, n)
	a = m.M
K:
	if W == 0 {
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		goto k
	}
	Fn2144(m, W)
	a = m.M
	goto k
j:
	goto aC
aB:
	if b4 != 0 {
		goto j
	}
	F = Fn3052(m, 17063705)
	a = m.M
	if F == 0 {
		goto j
	}
	dh = Fn1320(m, F, b3, 1)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b6
	if b6 != 0 {
		goto j
	}
	Fn2144(m, F)
	a = m.M
	goto j
W:
	do = *(*int32)(unsafe.Add(a, uint32(l0+3848)))
	if do == 0 {
		goto L
	}
	G = Fn4353(m, 20301804)
	a = m.M
	if G == 0 {
		goto L
	}
	dp = Fn2158(m, G, 20276484, b+64)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto M
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ch
	if ch != 0 {
		goto M
	}
	Fn2144(m, G)
	a = m.M
M:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if H != 0 {
		goto aW
	}
L:
	ci = 0
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*int32)(unsafe.Add(a, uint32(dq+88)))
	if cj == ci {
		ck = ci
		goto aX
	}
	dr = *(*int32)(unsafe.Add(a, uint32(cj+4)))
	ck = dr
aX:
	if ck != 0 {
		goto o
	}
	ds = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, ds, 16930274)
	a = m.M
	goto o
U:
	dl = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+64)))
	cf = base.B2i32(dm != 0)
	goto V
aW:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l9
	if l8 != 0 {
		goto aY
	}
	cl = 20198636
aZ:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = cl
	if l7 != 0 {
		goto a0
	}
	cm = 20198636
a1:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = cm
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	aw = 16
	cn = b + aw
	dt = 0
	du = m.G0
	ax = du - aw
	m.G0 = ax
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = cn
	I = Fn875(m, dv, dt, H, cn)
	a = m.M
	m.G0 = ax + aw
	co = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < co {
		goto N
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cp
	if cp != 0 {
		goto N
	}
	Fn2144(m, H)
	a = m.M
N:
	if I == 0 {
		goto o
	}
	Z = Fn862(m, c, I)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cq {
		goto O
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cr
	if cr != 0 {
		goto O
	}
	Fn2144(m, c)
	a = m.M
O:
	cs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cs {
		goto P
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ct
	if ct != 0 {
		goto P
	}
	Fn2144(m, I)
	a = m.M
P:
	if Z != 0 {
		goto a2
	}
	i = -1
	goto b
aY:
	cl = l8
	goto aZ
a0:
	cm = l7
	goto a1
a2:
	ay = 0
	cu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cu {
		i = ay
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cv
	if cv != 0 {
		i = ay
		goto b
	}
	Fn2144(m, Z)
	a = m.M
	i = ay
	goto b
X:
	az = -1
	cx = cw + az
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		i = az
		goto b
	}
	Fn2144(m, c)
	a = m.M
	i = az
	goto b
}
func Fn4139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, P, b, Q, h, R, j, s, w, S, T, U, V, W, X, t int32
	var Y, x, y, Z, aa, z, ab, A, f, k, B, C, ac, c, l, ad int32
	var ae, af, n, D, E, F, u, ag, d, o, ah, ai, aj, p, G, v int32
	var ak, e, q, al, am, an, r, g, H, I, ao, ap, i, J, K, aq int32
	var L, N int32
	O = 0
	P = m.G0
	b = P - 64
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, _consts[23]))
	if h == O {
		goto k
	}
	if h != 27 {
		goto l
	}
	R = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	s = j + 12
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if w&16 == R {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = S & -17
	Fn4219(m, j)
	a = m.M
m:
	if w&8 == 0 {
		goto e
	}
	T = Fn4282(m, j)
	a = m.M
	if 0 <= T {
		goto e
	}
	t = -1
f:
	if t != 0 {
		goto a
	}
l:
	Y = Fn5259(m, h)
	a = m.M
	f = Y
n:
	if f == 0 {
		goto a
	}
	if l1 == 0 {
		goto o
	}
	if l2 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	B = 17037596
	C = b + 32
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	l = Fn4648(m, B, k)
	a = m.M
	if l < k {
		n = k
		goto b
	}
	if l != 0 {
		goto q
	}
	n = 20198636
b:
	m.G0 = c + 16
	g = n
g:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto h
	}
	Fn2144(m, f)
	a = m.M
h:
	if g == 0 {
		goto a
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	i = Fn860(m, ap, l0, g, ao)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto i
	}
	Fn2144(m, g)
	a = m.M
i:
	if i == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Fn4107(m, Q, aq, i)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
a:
	m.G0 = b + 64
	return 0
k:
	x = 16864160
	y = Fn12685(m, x)
	a = m.M
	if -1 < y {
		goto r
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, aa, 16900328)
	a = m.M
	A = Z
s:
	f = A
	goto n
e:
	U = *(*int32)(unsafe.Add(a, uint32(j+8)))
	V = Fn4829(m)
	a = m.M
	if V == 0 {
		goto j
	}
	W = Fn4809(m)
	a = m.M
	if U != W {
		goto j
	}
	X = Fn6924(m, j)
	a = m.M
	if !(0 <= X) {
		t = -1
		goto f
	}
j:
	t = 0
	goto f
r:
	z = 0
	ab = Fn3050(m, x, y, 1, z, z)
	a = m.M
	A = ab
	goto s
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	G = 17037604
	v = 0
	ak = m.G0
	e = ak - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = G
	q = Fn4648(m, G, v)
	a = m.M
	if q < v {
		r = v
		goto c
	}
	if q != 0 {
		goto t
	}
	r = 20198636
c:
	m.G0 = e + 16
	g = r
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	D = 17037609
	E = 16
	F = b + E
	u = 0
	ag = m.G0
	d = ag - E
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	o = Fn4648(m, D, u)
	a = m.M
	if o < u {
		p = u
		goto d
	}
	if o != 0 {
		goto u
	}
	p = 20198636
d:
	m.G0 = d + 16
	g = p
	goto g
q:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	if l == 1 {
		ae = Fn4649(m, c+8, c+4)
		a = m.M
		n = ae
		goto b
	}
	af = Fn4650(m, c+8, c+4, 0, l)
	a = m.M
	n = af
	goto b
u:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	if o == 1 {
		ai = Fn4649(m, d+8, d+4)
		a = m.M
		p = ai
		goto d
	}
	aj = Fn4650(m, d+8, d+4, 0, o)
	a = m.M
	p = aj
	goto d
t:
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = al
	if q == 1 {
		am = Fn4649(m, e+8, e+4)
		a = m.M
		r = am
		goto c
	}
	an = Fn4650(m, e+8, e+4, 0, q)
	a = m.M
	r = an
	goto c
}
func Fn4913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, g, b, h, A, aq, ar, B, as, at, C, au, av, aw, ax, i int32
	var ay, D, E, s, F, az, t, G, aA, aB, H, aC, aD, I, J, aE int32
	var K, aF, aG, L, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, e, u, aU, aV, N, O, aW, l, aX, n, o, P, d, aY, Q int32
	var R, S, T, U, aZ, V, W, c, v, X, w, Y, p, a0, q, Z int32
	var aa, a1, a2, a3, a4, a5, ab, ac, ad, ae, a6, a7, af, a8, a9, ag int32
	var ba, bb, j, bc, r, bd, ah, ai, x, aj, be, y, ak, bf, bg, bh int32
	var bi, z, bj, al, am, bk, an, k, f, bl, bm, ao, bn, bo, bp, bq int32
	ap = m.G0
	g = ap - 16
	m.G0 = g
	b = l0 & -2
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h != 20197256 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aq = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if aq == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A+8)))
	B = ar & 655
	switch B + -128 {
	case 0:
		goto v
	case 1:
		goto n
	case 2:
		i = 149
		goto f
	default:
	}
	if B != 8 {
		goto n
	}
	if l3 != 1 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[26])))
	if at != b {
		goto o
	}
	C = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l2+C))))
	if au != C {
		goto o
	}
	i = 157
f:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(i)
	ay = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(ay)
b:
	m.G0 = g + 16
	return
w:
	bp = 163
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bp)
	bq = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(bq)
	goto b
a:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bm)
	ao = l2 + 2
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn&7<<1)+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(bo)
	goto b
u:
	if h != 20184656 {
		goto x
	}
	D = 7
	E = 24
	s = *(*int32)(unsafe.Add(a, uint32(b+E)))
	F = *(*int32)(unsafe.Add(a, uint32(s+E)))
	if F&12 != 0 {
		t = D
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(s+36)))
	if az != 0 {
		t = D
		goto p
	}
	t = (F ^ -1) << 3 & 8
p:
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
	if aA != 0 {
		goto y
	}
	H = 1
z:
	if H == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if aC != 626 {
		goto a
	}
	switch t {
	case 0:
		goto A
	default:
		I = -1
	case 8:
		goto a
	}
B:
	J = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if uint32(J) < 2 {
		goto a
	}
	aE = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = J
	if I == l3 {
		goto C
	}
	K = -91
D:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(K)
	goto b
n:
	i = 163
	goto f
v:
	if l3 != 2 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[28])))
	if aw != b {
		goto i
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
	if ax != 2 {
		goto i
	}
	i = 153
	goto f
o:
	i = 150
	goto f
i:
	i = 148
	goto f
x:
	aF = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if -1 < aF {
		goto E
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if aG&1 == 0 {
		goto F
	}
	if l3 != 1 {
		goto j
	}
	L = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2+L))))
	if aH&255 != L {
		goto j
	}
	if b != 20225472 {
		goto G
	}
	aI = 166
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aI)
	aJ = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aJ)
	goto b
y:
	aB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	H = base.B2i32(aB != 0)
	goto z
A:
	aD = *(*int32)(unsafe.Add(a, uint32(s+28)))
	I = aD
	goto B
C:
	K = -92
	goto D
c:
	if f == 0 {
		goto b
	}
	goto a
E:
	if h != 20158720 {
		goto H
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	af = a7 & 655
	switch af + -4 {
	case 0:
		goto I
	case 1, 2, 3:
		goto J
	case 4:
		goto K
	default:
	}
	switch af + -128 {
	case 0:
		j = 159
		goto g
	default:
	case 2:
		goto L
	}
J:
	j = 163
g:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(j)
	bc = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(bc)
	goto b
q:
	Fn2144(m, c)
	a = m.M
	f = ae
	goto c
M:
	a3 = 144
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = a4
	a5 = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(a5)
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		f = 0
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	ad = 0
	if ac != 0 {
		f = ad
		goto c
	}
	ae = ad
	goto q
d:
	a1 = 163
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(a1)
	a2 = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(a2)
	goto b
F:
	if h != 20217284 {
		goto d
	}
	aR = 156
	aS = *(*int32)(unsafe.Add(a, uint32(b+aR)))
	aT = *(*int32)(unsafe.Add(a, _consts[30]))
	if aS != aT {
		goto d
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	u = -1
	aU = *(*int32)(unsafe.Add(a, uint32(b+152)))
	if aU != 135 {
		f = u
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if aV&512 == 0 {
		c = e
		goto e
	}
	N = 12
	O = g + N
	aW = m.G0
	l = aW - 16
	m.G0 = l
	aX = Fn2629(m, b, 20279044, l+N)
	a = m.M
	if O == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aX
N:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n == 1 {
		d = 0
		goto k
	}
	if n&1 != 0 {
		goto O
	}
	d = n
k:
	m.G0 = l + 16
	if d == 0 {
		c = e
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aY == 20184656 {
		goto P
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		c = e
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R == 0 {
		goto r
	}
	c = e
e:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v != 0 {
		goto Q
	}
	if c == 0 {
		f = u
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		f = u
		goto c
	}
	w = -1
	Y = X + w
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y == 0 {
		ae = w
		goto q
	}
	f = w
	goto c
j:
	aO = *(*int32)(unsafe.Add(a, uint32(b+200)))
	if aO == 0 {
		goto d
	}
	aP = 147
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aP)
	aQ = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aQ)
	goto b
G:
	if b == 20217284 {
		aK = 168
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aK)
		aL = 416
		*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aL)
		goto b
	}
	if b != 20216096 {
		goto j
	}
	aM = 167
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aM)
	aN = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(aN)
	goto b
O:
	o = n & -2
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		d = o
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	d = o
	goto k
r:
	Fn2144(m, d)
	a = m.M
	c = e
	goto e
P:
	S = 24
	T = *(*int32)(unsafe.Add(a, uint32(d+S)))
	U = *(*int32)(unsafe.Add(a, uint32(T+S)))
	if U&12 != 0 {
		goto s
	}
	if U&1 == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(T+36)))
	if aZ == 0 {
		c = d
		goto e
	}
s:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		c = e
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		c = e
		goto e
	}
	goto r
Q:
	if c == 0 {
		goto d
	}
	p = 0
	if c == p {
		q = p
		goto l
	}
	if v == 0 {
		q = p
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+192)))
	if a0 != v {
		q = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+468))) = c
	q = 1
l:
	if q != 0 {
		goto M
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
H:
	if h != 20156008 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bd != 20184656 {
		goto a
	}
	ah = 7
	ai = 24
	x = *(*int32)(unsafe.Add(a, uint32(r+ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(x+ai)))
	if aj&12 != 0 {
		y = ah
		goto t
	}
	be = *(*int32)(unsafe.Add(a, uint32(x+36)))
	if be != 0 {
		y = ah
		goto t
	}
	y = (aj ^ -1) << 3 & 8
t:
	ak = -1
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	bh = Fn4822(m, bg)
	a = m.M
	if bh == bf {
		k = ak
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r+68)))
	if bi != 626 {
		k = ak
		goto h
	}
	z = -1
	switch y {
	case 0:
		goto R
	default:
		al = z
	case 8:
		k = z
		goto h
	}
S:
	am = Fn1446(m, r)
	a = m.M
	if uint32(am) < 2 {
		k = z
		goto h
	}
	bk = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = am
	if al == l3+1 {
		goto T
	}
	an = -110
U:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(an)
	k = 0
h:
	f = k
	goto c
L:
	j = 160
	goto g
K:
	if l3 != 2 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[5]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[31])))
	if a9 != b {
		goto m
	}
	ag = 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ag))))
	if ba&255 != ag {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1&-2+4)))
	if bb != 20187664 {
		goto m
	}
	j = 158
	goto g
I:
	if l3 != 1 {
		goto a
	}
	j = 161
	goto g
m:
	j = 162
	goto g
R:
	bj = *(*int32)(unsafe.Add(a, uint32(x+28)))
	al = bj
	goto S
T:
	an = -111
	goto U
}
func Fn5562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, x, J, K, L, y, r, t, u, v, o, aq, ar, as, f, at int32
	var N, O, au, av, z, aw, ax, ay, az, b, s, A, P, Q, aA, g int32
	var aB, R, B, c, S, p, aC, aD, aE, aF, aG, aH, aI, C, T, aJ int32
	var aK, aL, aM, aN, j, U, V, aO, W, aP, h, aQ, X, Y, D, d int32
	var Z, q, E, aR, aS, aa, k, ab, ac, aT, ad, aU, i, ae, af, F int32
	var e, ag, G, H, aV, aW, aX, n, ah, ai, aj, ak, al, am, an, w int32
	var aY, aZ, l, ao, ap int32
	_ = aJ
	if l3 != 0 {
		goto j
	}
	b = 20275416
a:
	if b == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16)))
	A = s & 32
	P = int32(uint32(s)>>2) & 7
	switch P + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if A == 0 {
		goto n
	}
	if s&64 != 0 {
		goto o
	}
	ad = 28
p:
	i = b + ad
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = 34
	ae = 1
	if l2 < ae {
		ap = ae
		goto r
	}
	af = *(*int32)(unsafe.Add(a, _consts[32]))
	F = l0
	e = 1
	ag = l2
	G = l0
	H = l0
s:
	switch P + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	n = aX
f:
	switch n + -8 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto g
	case 4:
		goto y
	case 5:
		goto z
	case 26:
		goto A
	default:
	}
	if n != 92 {
		goto g
	}
	ah = 2
	*(*int64)(unsafe.Add(a, uint32(i+e<<(uint(ah)%32)))) = 395136991324
	l = e + ah
b:
	ao = ag + -1
	if ao != 0 {
		F = F + 4
		e = l
		ag = ao
		G = G + 1
		H = H + 2
		goto s
	}
	ap = l
r:
	*(*int32)(unsafe.Add(a, uint32(i+ap<<2))) = 34
k:
	return b
j:
	if 128 <= uint32(l1) {
		goto B
	}
	I = 1
	r = 20
	t = I
	u = 0
	v = 64
	o = I
e:
	if -1 < l3 {
		goto C
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ar, 16786371)
	a = m.M
	b = aq
	goto a
D:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, az, 16786321)
	a = m.M
	b = ay
	goto a
B:
	x = 28
	if !(256 <= uint32(l1)) {
		J = 1
		K = 0
		r = x
		t = J
		u = K
		v = K
		o = J
		goto e
	}
	if !(65536 <= uint32(l1)) {
		L = 0
		r = x
		t = L
		u = 1
		v = L
		o = 2
		goto e
	}
	if 1114112 <= uint32(l1) {
		goto D
	}
	y = 0
	r = x
	t = y
	u = y
	v = y
	o = 4
	goto e
C:
	if !(uint32(l3) < uint32(int32(uint32(r^2147483647)>>(uint(base.I32_ctz(o))%32)))) {
		as = Fn4137(m)
		a = m.M
		b = as
		goto a
	}
	f = Fn2372(m, r+o*(l3+1))
	a = m.M
	if f == 0 {
		at = Fn4137(m)
		a = m.M
		b = at
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20225472
	N = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = N + 1
E:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l3
	O = f + 16
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = au&-256 | o<<2 | v | 32
	if !(127 < uint32(l1)) {
		av = 0
		*(*uint8)(unsafe.Add(a, uint32(f+20+l3))) = uint8(av)
		b = f
		goto a
	}
	z = f + 28
	if t != 0 {
		aw = 0
		*(*uint8)(unsafe.Add(a, uint32(z+l3))) = uint8(aw)
		*(*int64)(unsafe.Add(a, uint32(f+20))) = 0
		b = f
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f+20))) = 0
	if u != 0 {
		ax = 0
		*(*uint16)(unsafe.Add(a, uint32(z+l3<<1))) = uint16(ax)
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z+l3<<2))) = 0
	b = f
	goto a
m:
	if A == 0 {
		goto F
	}
	if s&64 != 0 {
		goto G
	}
	W = 28
H:
	h = b + W
I:
	aQ = 34
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aQ)
	X = 1
	if l2 < X {
		ac = X
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, _consts[32]))
	D = l0
	d = 1
	Z = l2
K:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	switch q + -8 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto h
	case 4:
		goto O
	case 5:
		goto P
	case 26:
		goto Q
	default:
	}
	if q != 92 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h+d<<1))) = 6029404
	k = d + 2
c:
	ab = Z + -1
	if ab != 0 {
		D = D + 2
		d = k
		Z = ab
		goto K
	}
	ac = k
J:
	aT = 34
	*(*uint16)(unsafe.Add(a, uint32(h+ac<<1))) = uint16(aT)
	return b
l:
	if A == 0 {
		goto R
	}
	if s&64 != 0 {
		goto S
	}
	Q = 28
T:
	g = b + Q
U:
	aB = 34
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aB)
	R = 1
	if l2 < R {
		V = R
		goto V
	}
	B = l0
	c = 1
	S = l2
W:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch p + -8 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	case 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto i
	case 4:
		goto aa
	case 5:
		goto ab
	case 26:
		goto ac
	default:
	}
	if p != 92 {
		goto i
	}
	aC = 23644
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(aC)
	j = c + 2
d:
	U = S + -1
	if U != 0 {
		B = B + 1
		c = j
		S = U
		goto W
	}
	V = j
V:
	aO = 34
	*(*uint8)(unsafe.Add(a, uint32(g+V))) = uint8(aO)
	return b
R:
	aA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	g = aA
	goto U
S:
	Q = 20
	goto T
i:
	if 31 < uint32(p) {
		goto ad
	}
	C = g + c
	*(*int32)(unsafe.Add(a, uint32(C))) = 808482140
	T = 4
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[32]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(p)>>(uint(T)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(C+T))) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, _consts[32]))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(C+5))) = uint8(aN)
	j = c + 6
	goto d
Y:
	aI = 29788
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(aI)
	j = c + 2
	goto d
ab:
	aH = 29276
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(aH)
	j = c + 2
	goto d
Z:
	aG = 28252
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(aG)
	j = c + 2
	goto d
aa:
	aF = 26204
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(aF)
	j = c + 2
	goto d
X:
	aE = 25180
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(aE)
	j = c + 2
	goto d
ac:
	aD = 8796
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(aD)
	j = c + 2
	goto d
ad:
	*(*uint8)(unsafe.Add(a, uint32(g+c))) = uint8(p)
	j = c + 1
	goto d
F:
	aP = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h = aP
	goto I
G:
	W = 20
	goto H
h:
	if 31 < uint32(q) {
		goto ae
	}
	E = h + d<<1
	*(*int64)(unsafe.Add(a, uint32(E))) = 13511005048209500
	aR = int32(*(*int8)(unsafe.Add(a, uint32(Y+int32(uint32(q)>>4)))))
	*(*uint16)(unsafe.Add(a, uint32(E+8))) = uint16(aR)
	aS = int32(*(*int8)(unsafe.Add(a, uint32(Y+q&15))))
	*(*uint16)(unsafe.Add(a, uint32(E+10))) = uint16(aS)
	k = d + 6
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(h+d<<1))) = 7602268
	k = d + 2
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(h+d<<1))) = 7471196
	k = d + 2
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(h+d<<1))) = 7209052
	k = d + 2
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(h+d<<1))) = 6684764
	k = d + 2
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(h+d<<1))) = 6422620
	k = d + 2
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(h+d<<1))) = 2228316
	k = d + 2
	goto c
ae:
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(h+d<<(uint(aa)%32)))) = uint16(q)
	k = d + aa
	goto c
n:
	aU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	i = aU
	goto q
o:
	ad = 20
	goto p
u:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	n = aW
	goto f
t:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	n = aV
	goto f
g:
	if 31 < uint32(n) {
		goto af
	}
	w = i + e<<2
	*(*int64)(unsafe.Add(a, uint32(w))) = 502511173724
	*(*int64)(unsafe.Add(a, uint32(w+8))) = 206158430256
	aY = int32(*(*int8)(unsafe.Add(a, uint32(af+int32(uint32(n)>>4)))))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = aY
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(af+n&15))))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = aZ
	l = e + 6
	goto b
w:
	an = 2
	*(*int64)(unsafe.Add(a, uint32(i+e<<(uint(an)%32)))) = 498216206428
	l = e + an
	goto b
z:
	am = 2
	*(*int64)(unsafe.Add(a, uint32(i+e<<(uint(am)%32)))) = 489626271836
	l = e + am
	goto b
x:
	al = 2
	*(*int64)(unsafe.Add(a, uint32(i+e<<(uint(al)%32)))) = 472446402652
	l = e + al
	goto b
y:
	ak = 2
	*(*int64)(unsafe.Add(a, uint32(i+e<<(uint(ak)%32)))) = 438086664284
	l = e + ak
	goto b
v:
	aj = 2
	*(*int64)(unsafe.Add(a, uint32(i+e<<(uint(aj)%32)))) = 420906795100
	l = e + aj
	goto b
A:
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(i+e<<(uint(ai)%32)))) = 146028888156
	l = e + ai
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(i+e<<2))) = n
	l = e + 1
	goto b
}
func Fn6042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, aY, b, aZ, af, I, n, ag, ah, k, ai, a0, a1, aj, ak, al int32
	var am, J, an, K, A, ao, ap, aq, a2, a3, L, ar, as, at, au, av int32
	var N, aw, ax, a4, ay, O, az, P, o, h, p, aA, B, Q, aB, c int32
	var aC, aD, i, a5, q, aE, aF, a6, a7, a8, R, a9, d, S, ba, bb int32
	var aG, C, bc, T, e, U, V, W, aH, j, bd, be, bf, bg, r, aI int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, D, aJ, aK, f, E, s, aL int32
	var bq, aM, br, F, bs, t, u, bt, bu, aN, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, v, bG, G, X, bH, bI, aO, l, w, aP, aQ int32
	var H, Y, Z, aR, bJ, aa, aS, ab, aT, aU, bK, aV, aW, x, aX, bL int32
	var bM, bN, y, ac, bO, bP, ad, bQ, g, bR int32
	var z int64
	_ = a7
	ae = 0
	aY = m.G0
	b = aY - 96
	m.G0 = b
	if l3 == ae {
		af = ae
		goto t
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	af = aZ
t:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	if l1 == I {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		k = l1
		goto u
	}
c:
	n = 0
	ag = 1
	ah = Fn4244(m, l1, l2, n, l3, 20447972, ag, ag, n, n, b+64)
	a = m.M
	if ah == n {
		g = n
		goto a
	}
	k = ah
u:
	ai = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	a1 = Fn516(m, a0, b+16, ai)
	a = m.M
	if a1 != 0 {
		g = ai
		goto a
	}
	aj = af + l2
	ak = aj + -1
	if ak != 0 {
		goto v
	}
	O = 0
d:
	az = 0
	P = O
	o = az
	h = az
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aA = int32(uint32(p+3)>>2) * 5
	if h != 0 {
		goto w
	}
	B = aA
x:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q == 1 {
		goto y
	}
	aB = Q
z:
	if h != 0 {
		goto A
	}
	c = Q
B:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		i = B
		goto f
	}
	aD = base.I32_rem_s(p, int32(4))
	if aD == 0 {
		i = B
		goto f
	}
	i = aD + B + -4
f:
	if c == 0 {
		q = i
		goto g
	}
	if i < 1 {
		q = i
		goto g
	}
	a5 = base.I32_div_u_s(i+-1, c)
	q = a5 + i
g:
	if -1 < q {
		goto C
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aF == 20198044 {
		goto h
	}
	a6 = Fn2627(m, aF, 20198044)
	a = m.M
	if a6 != 0 {
		goto h
	}
	a7 = Fn4136(m)
	a = m.M
	R = 0
D:
	if R == 0 {
		g = aE
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R)))
	Fn4116(m, a9, 17000423)
	a = m.M
	g = aE
a:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bR == 0 {
		goto E
	}
	Fn515(m, b+16)
	a = m.M
E:
	m.G0 = b + 96
	return g
v:
	al = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if al != 0 {
		goto F
	}
	K = ak
	A = 0
G:
	ao = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if ao == 0 {
		as = K
		goto i
	}
	ap = 0
	aq = Fn1665(m, ao, b+12, 4, 31)
	a = m.M
	if aq < ap {
		L = ap
		goto j
	}
	if uint32(aq) < 5 {
		L = 1
		goto j
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, a3, 16803396)
	a = m.M
	L = a2
j:
	if L != 0 {
		goto H
	}
	g = 0
	goto a
F:
	am = 0
	J = Fn2163(m, al)
	a = m.M
	if J < am {
		g = am
		goto a
	}
	an = aj + -2
	if an == 0 {
		O = J
		goto d
	}
	K = an
	A = J
	goto G
i:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if au == at {
		aw = at
		goto k
	}
	av = 0
	N = Fn2163(m, au)
	a = m.M
	if N < av {
		g = av
		goto a
	}
	if 2 <= uint32(as) {
		aw = N
		goto k
	}
	P = A
	o = N
	h = 0
	goto e
H:
	ar = K + -1
	if ar == 0 {
		O = A
		goto d
	}
	as = ar
	goto i
k:
	ax = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ay = Fn2163(m, a4)
	a = m.M
	if ay < ax {
		g = ax
		goto a
	}
	P = A
	o = aw
	h = ay
	goto e
w:
	B = aA + 4
	goto x
y:
	aB = 2
	goto z
A:
	c = aB
	goto B
C:
	d = Fn743(m, q, 0)
	a = m.M
	if d != 0 {
		goto I
	}
	g = 0
	goto a
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	R = a8
	goto D
I:
	S = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if S == 0 {
		aG = d
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if ba == 0 {
		goto J
	}
	bb = *(*int32)(unsafe.Add(a, uint32(S+20)))
	C = bb
K:
	if h == 0 {
		T = C
		goto L
	}
	bc = 32316
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(bc)
	T = C + 2
L:
	if p < 4 {
		f = T
		E = aC
		s = p
		goto M
	}
	e = T
	U = aC
	V = p
N:
	W = *(*int32)(unsafe.Add(a, uint32(U)))
	aH = 8
	j = int32(uint32((W^base.I32_rotr(W, int32(16)))&-16711936)>>(uint(aH)%32)) ^ base.I32_rotr(W, aH)
	if j != 0 {
		goto O
	}
	bd = 122
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bd)
	D = e + 1
m:
	aJ = U + 4
	aK = V + -4
	if 7 < V {
		e = D
		U = aJ
		V = aK
		goto N
	}
	f = D
	E = aJ
	s = aK
M:
	if s < 1 {
		v = f
		goto n
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if s != 1 {
		goto P
	}
	F = aL << 16
o:
	if o == 0 {
		goto p
	}
	if F != 0 {
		goto p
	}
	bs = 122
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bs)
	v = f + 1
n:
	if h == 0 {
		G = v
		goto Q
	}
	bG = 15998
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(bG)
	G = v + 2
Q:
	if c == 0 {
		y = G
		goto b
	}
	if q == 0 {
		y = G
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if X == 0 {
		aO = d
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if bH == 0 {
		goto R
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X+20)))
	l = bI
S:
	w = G - l
	if uint32(w) <= uint32(c) {
		aW = w
		goto T
	}
	aP = base.I32_div_u_s(w+-1, c)
	aQ = aP + w
	H = aP * c
	if H == 0 {
		goto r
	}
	Y = w - H
	Z = l + aQ - Y
	aR = l + H
	if Y == 0 {
		goto U
	}
	base.MemoryCopy(m, Z, aR, Y)
U:
	bJ = 10
	*(*uint8)(unsafe.Add(a, uint32(Z+-1))) = uint8(bJ)
	if H == c {
		goto r
	}
	aa = 0 - c
	aS = Z
	ab = aR + aa
V:
	aT = aS + aa
	aU = aT + -1
	if c == 0 {
		goto W
	}
	base.MemoryCopy(m, aU, ab, c)
W:
	bK = 10
	*(*uint8)(unsafe.Add(a, uint32(aT+-2))) = uint8(bK)
	aV = ab + aa
	if aV != l {
		aS = aU
		ab = aV
		goto V
	}
r:
	aW = aQ
T:
	x = l + aW
	if h == 0 {
		y = x
		goto b
	}
	aX = x + -2
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if bL != 10 {
		y = x
		goto b
	}
	bM = 126
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(bM)
	bN = 10
	*(*uint8)(unsafe.Add(a, uint32(x+-3))) = uint8(bN)
	y = x
b:
	ac = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if ac == 0 {
		ad = d
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if bO == 0 {
		goto X
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	ad = bP
s:
	bQ = Fn744(m, d, y-ad)
	a = m.M
	g = bQ
	goto a
l:
	C = aG
	goto K
J:
	aG = S + 16
	goto l
O:
	if P == 0 {
		goto Y
	}
	if j == 538976288 {
		be = 121
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(be)
		D = e + 1
		goto m
	}
Y:
	bf = base.I32_div_u_s(j, int32(52200625))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bg)
	r = 85
	aI = base.I32_div_u_s(j, r)
	bh = base.I32_rem_u_s(aI, r)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(bi)
	bj = base.I32_div_u_s(j, int32(7225))
	bk = base.I32_rem_u_s(bj, r)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(bl)
	bm = base.I32_div_u_s(j, int32(614125))
	bn = base.I32_rem_u_s(bm, r)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(j-aI*r)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(e+4))) = uint8(bp)
	D = e + 5
	goto m
P:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	aM = bq<<8 | aL<<16
	if uint32(s) < 3 {
		F = aM
		goto o
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(E+2))))
	F = aM | br
	goto o
p:
	t = F << 8
	if o != 0 {
		goto Z
	}
	u = s + 1
aa:
	if uint32(u) < 5 {
		goto ab
	}
	bt = base.I32_rem_u_s(t, int32(85))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(f+4))) = uint8(bu)
ac:
	aN = 85
	bv = base.I32_div_u_s(t, aN)
	bw = base.I32_rem_u_s(bv, aN)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(bx)
ad:
	by = base.I32_div_u_s(t, int32(7225))
	bz = base.I32_rem_u_s(by, int32(85))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(bA)
ae:
	bB = base.I32_div_u_s(t, int32(52200625))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bC)
	bD = base.I32_div_u_s(t, int32(614125))
	bE = base.I32_rem_u_s(bD, int32(85))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(f+1))) = uint8(bF)
	v = f + u
	goto n
af:
	if uint32(u) < 3 {
		goto ae
	}
	goto ad
ab:
	if u != 4 {
		goto af
	}
	goto ac
Z:
	u = 5
	goto aa
q:
	l = aO
	goto S
R:
	aO = X + 16
	goto q
X:
	ad = ac + 16
	goto s
}
func Fn6044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, bD, b, bE, ar, as, bF, A, at, au, B, av, k, Z, bG, N int32
	var bH, bI, aw, bJ, bK, bL, ax, bM, ay, bN, bO, bP, bQ, bR, C, az int32
	var aA, bS, bT, v, bU, bV, bW, r, bX, bY, bZ, aB, b0, aC, b1, b2 int32
	var aD, aE, aF, b3, aG, b4, aH, aa, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, b5, b6, b7, aS, ab, O, aT, aU, aV, f, aW, b8, e, D int32
	var aX, aY, ac, b9, ca, aZ, ad, a0, g, P, ae, w, c, s, j, a1 int32
	var Q, a2, a3, cb, cc, cd, af, ce, cf, a4, cg, ch, a5, a6, a7, l int32
	var n, a8, ci, E, a9, ba, F, cj, G, bb, bc, H, ck, I, bd, be int32
	var bf, J, cl, bg, o, h, i, cm, R, ag, cn, bh, bi, bj, ah, ai int32
	var S, x, y, T, bk, co, bl, bm, cp, bn, cq, cr, cs, aj, ct, cu int32
	var cv, U, cw, ak, bo, z, bp, cx, cy, cz, al, cA, cB, cC, cD, t int32
	var am, bq, br, cE, cF, bs, cG, cH, cI, an, cJ, p, q, u, bt, V int32
	var bu, bv, bw, bx, ao, cK, cL, ap, cM, W, by, bz, X, cN, cO, K int32
	var bA, bB, bC, d, cP, cQ int32
	var L, cR, cS, cT, cU, cV, Y int64
	_, _, _, _, _, _, _, _, _, _ = bR, b0, b6, cc, ch, cr, cv, cw, cy, cH
	aq = 0
	bD = m.G0
	b = bD - 176
	m.G0 = b
	if l3 == aq {
		ar = aq
		goto B
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ar = bE
B:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	bF = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bF
	cR = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cS
	cT = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	cU = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cU
	cV = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cV
	if l1 == as {
		goto k
	}
	if l2 != 1 {
		goto k
	}
	if l3 == 0 {
		B = l1
		goto C
	}
k:
	A = 0
	at = 1
	au = Fn4244(m, l1, l2, A, l3, 20448136, at, at, A, A, b+128)
	a = m.M
	if au == A {
		d = A
		goto a
	}
	B = au
C:
	av = 0
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	Z = b + 80
	bG = m.G0
	N = bG - 16
	m.G0 = N
	if k != 0 {
		goto D
	}
	Fn515(m, Z)
	a = m.M
	C = 1
g:
	m.G0 = N + 16
	if C == 0 {
		d = av
		goto a
	}
	az = ar + l2
	aA = az + -1
	if aA != 0 {
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aK = bS
	aL = bT
	aM = 17589440
	aN = 0
F:
	O = aK
	aT = aL
	aU = aM
	aV = aN
	f = 0
G:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aW == 0 {
		goto H
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Y
H:
	b8 = base.I32_div_u_s(O+4, int32(5))
	e = Fn743(m, b8<<2, 0)
	a = m.M
	if e != 0 {
		goto I
	}
	D = 0
	if f == D {
		d = D
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		d = D
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY == 0 {
		bC = D
		goto l
	}
	d = D
a:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cP == 0 {
		goto J
	}
	Fn515(m, b+80)
	a = m.M
J:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cQ == 0 {
		goto K
	}
	Fn515(m, b+32)
	a = m.M
K:
	m.G0 = b + 176
	return d
D:
	bH = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+87))))
	if bI&16 == 0 {
		goto L
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if aw&64 != 0 {
		goto M
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn4116(m, bK, 16810890)
	a = m.M
	C = bJ
	goto g
L:
	ay = 0
	bN = Fn516(m, k, Z, ay)
	a = m.M
	if bN != 0 {
		goto N
	}
	C = 131072
	goto g
M:
	if aw&32 == 0 {
		goto O
	}
	ax = k + 20
P:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax
	*(*int32)(unsafe.Add(a, uint32(b+84))) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(b+88))) = bM
	C = 1
	goto g
O:
	bL = *(*int32)(unsafe.Add(a, uint32(k+28)))
	ax = bL
	goto P
N:
	bO = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+12)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bP
	bQ = *(*int32)(unsafe.Add(a, _consts[4]))
	bR = Fn4103(m, bQ, 17045398, N)
	a = m.M
	C = ay
	goto g
m:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aR == 20198044 {
		goto n
	}
	b5 = Fn2627(m, aR, 20198044)
	a = m.M
	if b5 != 0 {
		goto n
	}
	b6 = Fn4136(m)
	a = m.M
	aS = 0
Q:
	ab = Fn6040(m, aS, v, 85, -1)
	a = m.M
	if ab == 0 {
		d = 0
		goto a
	}
	O = aO
	aT = aP
	aU = ab + 16
	aV = aQ
	f = ab
	goto G
E:
	v = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if v == 0 {
		aD = aA
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU+87))))
	if bV&8 != 0 {
		goto R
	}
	bW = m.G0
	r = bW - 16
	m.G0 = r
	bX = *(*int32)(unsafe.Add(a, _consts[4]))
	if v != 20198636 {
		goto S
	}
	aB = 16920033
T:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16841824
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 17042609
	*(*int32)(unsafe.Add(a, uint32(r))) = 17000449
	b0 = Fn4103(m, bX, 16847981, r)
	a = m.M
	m.G0 = r + 16
	d = av
	goto a
o:
	aE = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if aE == 0 {
		goto U
	}
	aF = 0
	b3 = Fn516(m, aE, b+32, aF)
	a = m.M
	if b3 != 0 {
		d = aF
		goto a
	}
	if uint32(aD) < 2 {
		aa = 0
		goto V
	}
U:
	aG = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	aH = Fn2163(m, b4)
	a = m.M
	if aH < aG {
		d = aG
		goto a
	}
	aa = aH
V:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v != 0 {
		aO = aI
		aP = aJ
		aQ = aa
		goto m
	}
	aK = aI
	aL = aJ
	aM = 17589440
	aN = aa
	goto F
R:
	aC = az + -2
	if aC != 0 {
		aD = aC
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aO = b1
	aP = b2
	aQ = 0
	goto m
S:
	bY = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	aB = bZ
	goto T
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aS = b7
	goto Q
l:
	Fn2144(m, f)
	a = m.M
	d = bC
	goto a
I:
	ac = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if ac == 0 {
		aZ = e
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e+264)))
	if b9 == 0 {
		goto W
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	ad = ca
X:
	if O < 1 {
		bv = ad
		goto q
	}
	a0 = 0
	g = O
	P = aT
	ae = 1
	w = a0
	c = ad
	s = a0
r:
	if ae&1 == 0 {
		Q = 84
		goto Y
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aU+j))))
	if 84 < uint32(a1) {
		goto Z
	}
	Q = a1
Y:
	if w != 4 {
		goto aa
	}
	if 50529027 < uint32(s) {
		goto ab
	}
	a2 = s * 85
	if uint32(a2) <= uint32(Q^-1) {
		goto ac
	}
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a3 == 20198044 {
		goto s
	}
	cb = Fn2627(m, a3, 20198044)
	a = m.M
	if cb != 0 {
		goto s
	}
	cc = Fn4136(m)
	a = m.M
	af = 0
ad:
	if af == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(af)))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a4 = cf - g
	cg = base.I32_rem_s(a4, int32(5))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 - cg
	ch = Fn4103(m, ce, 16942668, b)
	a = m.M
c:
	if e == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if W == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bz
	if bz != 0 {
		goto h
	}
	Fn2144(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	cN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[41])))
	if cN != 0 {
		goto ae
	}
	cO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[41]))) = 1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[42]))) = e
af:
	K = 0
	if f == K {
		d = K
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		d = K
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		d = K
		goto a
	}
	bC = K
	goto l
p:
	ad = aZ
	goto X
W:
	aZ = ac + 16
	goto p
q:
	if f == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		goto i
	}
	Fn2144(m, f)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(e+256)))
	if ao == 0 {
		ap = e
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e+264)))
	if cK == 0 {
		goto ag
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ao+20)))
	ap = cL
u:
	cM = Fn744(m, e, bv-ap)
	a = m.M
	d = cM
	goto a
ah:
	bv = q
	goto q
d:
	bt = P + 1
	V = g + -1
	bu = base.B2i32(0 < V)
	if 0 < V {
		g = V
		P = bt
		ae = bu
		w = p
		c = q
		s = u
		goto r
	}
	if p != 0 {
		g = V
		P = bt
		ae = bu
		w = p
		c = q
		s = u
		goto r
	}
	goto ah
e:
	am = 0
	if aV != 0 {
		goto ai
	}
	p = 0
	q = t
	u = am
	goto d
aa:
	p = w + 1
	q = c
	u = Q + s*85
	goto d
ac:
	U = 1
	cw = base.B2i32(g < U)
	if g < U {
		goto aj
	}
	ak = U
ak:
	bo = ak + 3
	if bo == 0 {
		goto al
	}
	z = Q + a2
	if -3 < g {
		goto am
	}
	t = c
	goto e
Z:
	if aW == 0 {
		goto v
	}
	a5 = int32(1) << (uint(j&7) % 32)
	a6 = b + 144 + int32(uint32(j)>>3)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if a5&a7 != 0 {
		p = w
		q = c
		u = s
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8 = 0
	if l&3 == a8 {
		goto w
	}
	if n == 0 {
		goto w
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ci != j&255 {
		goto an
	}
	x = l
	y = n
f:
	T = x
	bk = y
ao:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if co != j&255 {
		goto ap
	}
	bm = T
aq:
	if bm == 0 {
		goto v
	}
	cp = int32(int64(a7) | int64(a5))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(cp)
	p = w
	q = c
	u = s
	goto d
s:
	cd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	af = cd
	goto ad
v:
	bn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bn == 20198044 {
		goto x
	}
	cq = Fn2627(m, bn, 20198044)
	a = m.M
	if cq != 0 {
		goto x
	}
	cr = Fn4136(m)
	a = m.M
	aj = 0
ar:
	if aj == 0 {
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu - g
	cv = Fn4103(m, ct, 16938402, b+16)
	a = m.M
	goto c
j:
	bm = 0
	goto aq
b:
	if o == 0 {
		goto j
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cm == j&255 {
		ai = h
		S = i
		goto y
	}
	if uint32(i) < 4 {
		ai = h
		S = i
		goto y
	}
	R = h
	ag = i
as:
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	bh = cn ^ j&255*16843009
	bi = -2139062144
	if (16843008-bh|bh)&bi != bi {
		x = R
		y = ag
		goto f
	}
	bj = R + 4
	ah = ag + -4
	if 3 < uint32(ah) {
		R = bj
		ag = ah
		goto as
	}
	ai = bj
	S = ah
y:
	if S == 0 {
		goto j
	}
	x = ai
	y = S
	goto f
w:
	o = base.B2i32(n != a8)
	h = l
	i = n
	goto b
an:
	E = n + -1
	a9 = 0
	ba = base.B2i32(E != a9)
	F = l + 1
	if F&3 == a9 {
		o = ba
		h = F
		i = E
		goto b
	}
	if E == 0 {
		o = ba
		h = F
		i = E
		goto b
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cj == j&255 {
		x = F
		y = E
		goto f
	}
	G = n + -2
	bb = 0
	bc = base.B2i32(G != bb)
	H = l + 2
	if H&3 == bb {
		o = bc
		h = H
		i = G
		goto b
	}
	if G == 0 {
		o = bc
		h = H
		i = G
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ck == j&255 {
		x = H
		y = G
		goto f
	}
	I = n + -3
	bd = 0
	be = base.B2i32(I != bd)
	bf = 3
	J = l + bf
	if J&bf == bd {
		o = be
		h = J
		i = I
		goto b
	}
	if I == 0 {
		o = be
		h = J
		i = I
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cl == j&255 {
		x = J
		y = I
		goto f
	}
	bg = n + -4
	o = base.B2i32(bg != 0)
	h = l + 4
	i = bg
	goto b
ap:
	bl = bk + -1
	if bl != 0 {
		T = T + 1
		bk = bl
		goto ao
	}
	goto j
x:
	cs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aj = cs
	goto ar
am:
	cB = int32(uint32(z) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cB)
	if g != -2 {
		goto at
	}
	t = c + 1
	goto e
al:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bp == 20198044 {
		goto z
	}
	cx = Fn2627(m, bp, 20198044)
	a = m.M
	if cx != 0 {
		goto z
	}
	cy = Fn4136(m)
	a = m.M
	al = 0
au:
	if al == 0 {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(al)))
	Fn4116(m, cA, 16873558)
	a = m.M
	goto c
aj:
	ak = g
	goto ak
z:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	al = cz
	goto au
at:
	cC = int32(uint32(z) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(cC)
	if bo == 2 {
		t = c + 2
		goto e
	}
	cD = int32(uint32(z) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(cD)
	if g == 0 {
		t = c + 3
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(z)
	t = c + 4
	goto e
ai:
	if !(g < U) {
		p = 0
		q = t
		u = am
		goto d
	}
	bq = 1 - ak
	br = *(*int32)(unsafe.Add(a, uint32(bq<<2)+uint32(_consts[43])))
	cE = base.I32_div_u_s(z&(int32(-1)<<(uint(bq<<3)%32)), br)
	cF = base.I32_div_u_s(z, br)
	if cE == cF {
		p = 0
		q = t
		u = am
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bs == 20198044 {
		goto A
	}
	cG = Fn2627(m, bs, 20198044)
	a = m.M
	if cG != 0 {
		goto A
	}
	cH = Fn4136(m)
	a = m.M
	an = 0
av:
	if an == 0 {
		goto c
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(an)))
	Fn4116(m, cJ, 16808290)
	a = m.M
	goto c
A:
	cI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	an = cI
	goto av
ag:
	ap = ao + 16
	goto u
t:
	goto af
ae:
	Fn2365(m, e)
	a = m.M
	goto t
}
func Fn6434(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, l, E, W, X, Y, b, z, F, G, H, I, c, n, o, p int32
	var q, r, s, t, k, u, d, e, f, g, h, i, y, J, K, j int32
	var L, A, N, B, O, P, Z, Q, C, R, aa, ab, D, ac, ad, ae int32
	var af, v, w, ag, S, T, U, ah, x int32
	_, _ = X, ad
	V = m.G0
	l = V - 256
	m.G0 = l
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if E == 20198044 {
		goto c
	}
	W = Fn2627(m, E, 20198044)
	a = m.M
	if W != 0 {
		goto c
	}
	X = Fn4136(m)
	a = m.M
	b = 0
f:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	F = Fn2363(m, z, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = F
	G = -1
	if F == z {
		x = G
		goto a
	}
	H = b + 4
	I = 7
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	c = Fn2363(m, I, 40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	if c == 0 {
		x = G
		goto a
	}
	n = 3084
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	o = 3085
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	p = 3086
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	q = 3087
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	r = 3088
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	s = 3089
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	t = 3090
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17851804
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c))) = 16864610
	u = b + 12
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(d+72))) = n
	*(*int32)(unsafe.Add(a, uint32(d+68))) = o
	*(*int32)(unsafe.Add(a, uint32(d+64))) = p
	*(*int32)(unsafe.Add(a, uint32(d+60))) = q
	*(*int32)(unsafe.Add(a, uint32(d+56))) = r
	*(*int32)(unsafe.Add(a, uint32(d+52))) = s
	*(*int32)(unsafe.Add(a, uint32(d+48))) = t
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 17851812
	*(*int32)(unsafe.Add(a, uint32(d+76))) = k
	*(*int32)(unsafe.Add(a, uint32(d+40))) = 16874625
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(e+112))) = n
	*(*int32)(unsafe.Add(a, uint32(e+108))) = o
	*(*int32)(unsafe.Add(a, uint32(e+104))) = p
	*(*int32)(unsafe.Add(a, uint32(e+100))) = q
	*(*int32)(unsafe.Add(a, uint32(e+96))) = r
	*(*int32)(unsafe.Add(a, uint32(e+92))) = s
	*(*int32)(unsafe.Add(a, uint32(e+88))) = t
	*(*int32)(unsafe.Add(a, uint32(e+84))) = 17851820
	*(*int32)(unsafe.Add(a, uint32(e+116))) = k
	*(*int32)(unsafe.Add(a, uint32(e+80))) = 17002081
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(f+152))) = n
	*(*int32)(unsafe.Add(a, uint32(f+148))) = o
	*(*int32)(unsafe.Add(a, uint32(f+144))) = p
	*(*int32)(unsafe.Add(a, uint32(f+140))) = q
	*(*int32)(unsafe.Add(a, uint32(f+136))) = r
	*(*int32)(unsafe.Add(a, uint32(f+132))) = s
	*(*int32)(unsafe.Add(a, uint32(f+128))) = t
	*(*int32)(unsafe.Add(a, uint32(f+124))) = 17851828
	*(*int32)(unsafe.Add(a, uint32(f+156))) = k
	*(*int32)(unsafe.Add(a, uint32(f+120))) = 17001443
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(g+192))) = n
	*(*int32)(unsafe.Add(a, uint32(g+188))) = o
	*(*int32)(unsafe.Add(a, uint32(g+184))) = p
	*(*int32)(unsafe.Add(a, uint32(g+180))) = q
	*(*int32)(unsafe.Add(a, uint32(g+176))) = r
	*(*int32)(unsafe.Add(a, uint32(g+172))) = s
	*(*int32)(unsafe.Add(a, uint32(g+168))) = t
	*(*int32)(unsafe.Add(a, uint32(g+164))) = 17851836
	*(*int32)(unsafe.Add(a, uint32(g+196))) = k
	*(*int32)(unsafe.Add(a, uint32(g+160))) = 17001066
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(h+232))) = n
	*(*int32)(unsafe.Add(a, uint32(h+228))) = o
	*(*int32)(unsafe.Add(a, uint32(h+224))) = p
	*(*int32)(unsafe.Add(a, uint32(h+220))) = q
	*(*int32)(unsafe.Add(a, uint32(h+216))) = r
	*(*int32)(unsafe.Add(a, uint32(h+212))) = s
	*(*int32)(unsafe.Add(a, uint32(h+208))) = t
	*(*int32)(unsafe.Add(a, uint32(h+204))) = 17851844
	*(*int32)(unsafe.Add(a, uint32(h+236))) = k
	*(*int32)(unsafe.Add(a, uint32(h+200))) = 17001202
	i = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(i+272))) = n
	*(*int32)(unsafe.Add(a, uint32(i+268))) = o
	*(*int32)(unsafe.Add(a, uint32(i+264))) = p
	*(*int32)(unsafe.Add(a, uint32(i+260))) = q
	*(*int32)(unsafe.Add(a, uint32(i+256))) = r
	*(*int32)(unsafe.Add(a, uint32(i+252))) = s
	*(*int32)(unsafe.Add(a, uint32(i+248))) = t
	*(*int32)(unsafe.Add(a, uint32(i+276))) = k
	*(*int32)(unsafe.Add(a, uint32(i+244))) = 17851852
	*(*int32)(unsafe.Add(a, uint32(i+240))) = 16787512
	y = *(*int32)(unsafe.Add(a, uint32(H)))
	if y < 1 {
		goto d
	}
	J = y & 7
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(y) < 8 {
		N = 0
		goto g
	}
	j = K
	L = 0
h:
	*(*int32)(unsafe.Add(a, uint32(j+316))) = b
	*(*int32)(unsafe.Add(a, uint32(j+276))) = b
	*(*int32)(unsafe.Add(a, uint32(j+236))) = b
	*(*int32)(unsafe.Add(a, uint32(j+196))) = b
	*(*int32)(unsafe.Add(a, uint32(j+156))) = b
	*(*int32)(unsafe.Add(a, uint32(j+116))) = b
	*(*int32)(unsafe.Add(a, uint32(j+76))) = b
	*(*int32)(unsafe.Add(a, uint32(j+36))) = b
	A = L + 8
	if y&2147483640 != A {
		j = j + 320
		L = A
		goto h
	}
	if J == 0 {
		goto d
	}
	N = A
g:
	B = N*40 + K + 36
	O = J
i:
	*(*int32)(unsafe.Add(a, uint32(B))) = b
	P = O + -1
	if P != 0 {
		B = B + 40
		O = P
		goto i
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z < 1 {
		x = k
		goto a
	}
	Q = 0
	C = Q
	R = Q
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b+8)))
	base.MemoryFill(m, l, int32(0), int32(256))
	ab = 24432
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(l))) = 1634557791
	D = aa + C
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	ad = Fn12680(m, l|6, ac)
	a = m.M
	if D != 0 {
		goto k
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn4116(m, af, 16865333)
	a = m.M
	w = ae
e:
	ag = Fn4654(m, l0, l, w)
	a = m.M
	if w == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	if T != 0 {
		goto b
	}
	Fn2144(m, w)
	a = m.M
b:
	if ag <= -1 {
		x = -1
		goto a
	}
	U = R + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if U < ah {
		C = C + 12
		R = U
		goto j
	}
	x = 0
a:
	m.G0 = l + 256
	return x
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = Y
	goto f
k:
	v = Fn4220(m, 20155396)
	a = m.M
	if v == 0 {
		w = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(v+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(v+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(v+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(v+12))) = 16874846
	*(*int32)(unsafe.Add(a, uint32(v+8))) = D
	w = v
	goto e
}
func Fn6585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, aQ, u, d, P, ah, aR, b, g, e, aS, aT, ai, aj, v, Q int32
	var R, S, k, c, h, ak, H, aU, al, aV, am, I, aW, aX, aY, i int32
	var w, aZ, a0, an, a1, ao, a2, a3, ap, a4, T, x, a5, aq, a6, ar int32
	var a7, a8, a9, U, as, V, l, J, y, o, ba, bb, W, z, bc, bd int32
	var A, at, K, X, B, be, au, bf, Y, av, bg, p, L, Z, C, bh int32
	var aw, bi, ax, N, aa, ab, ay, q, bj, az, aA, O, j, bk, bl, aB int32
	var aC, bm, bn, aD, bo, bp, aE, D, E, ac, aF, f, aG, aH, bq, br int32
	var aI, aJ, aK, ad, F, aL, G, aM, bs, ae, bt, af, r, aN, aO, bu int32
	var aP, bv, bw, bx, by, ag, n, s int32
	_, _ = aT, a1
	t = 0
	aQ = m.G0
	u = aQ - 80
	m.G0 = u
	d = Fn6586(m, l0, l1, l2)
	a = m.M
	if d == t {
		s = t
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if P&32 == 0 {
		goto t
	}
	if P&64 != 0 {
		goto u
	}
	ah = 28
v:
	b = d + ah
w:
	g = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 536870911 < uint32(g) {
		goto i
	}
	e = Fn2362(m, g<<2)
	a = m.M
	if e == 0 {
		goto i
	}
	if g != 0 {
		goto x
	}
	f = 0
f:
	if f != g {
		goto y
	}
	Fn2365(m, e)
	a = m.M
	s = d
c:
	m.G0 = u + 80
	return s
t:
	aR = *(*int32)(unsafe.Add(a, uint32(d+28)))
	b = aR
	goto w
u:
	ah = 20
	goto v
x:
	v = int32(uint32(P)>>2) & 7
	Q = 0
	R = Q
	S = Q
	k = Q
j:
	c = R
	h = S
z:
	if k < 1 {
		goto k
	}
	ak = k
	H = u
A:
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if aU == c {
		goto B
	}
	al = ak + -1
	if al == 0 {
		goto k
	}
	ak = al
	H = H + 4
	goto A
i:
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = Fn1132(m, aS)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		s = t
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		s = t
		goto c
	}
	Fn2144(m, d)
	a = m.M
	s = t
	goto c
C:
	f = aF
	goto f
k:
	I = v + -1
	switch I {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+c<<2)))
	i = aY
l:
	if 18 < uint32(i+-4352) {
		goto a
	}
	w = c + 1
	if g <= w {
		goto a
	}
	switch I {
	case 0:
		goto a
	case 1:
		goto F
	default:
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+w<<2)))
	an = a0
G:
	if uint32(an) < 4449 {
		goto a
	}
	a1 = base.B2i32(v != 2)
	if v != 2 {
		goto H
	}
	ao = b + w<<1
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if 4470 <= uint32(a2) {
		goto a
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	az = a3
I:
	aA = (az + i*21) * 28
	O = aA + -2639516
	j = c + 2
	if g <= j {
		D = O
		E = j
		goto e
	}
	if v != 2 {
		goto J
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b+j<<1))))
	aB = bk
K:
	if uint32(aB) < 4520 {
		D = O
		E = j
		goto e
	}
	if v != 2 {
		goto L
	}
	aC = b + j<<1
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if 4547 <= uint32(bm) {
		D = O
		E = j
		goto e
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	aE = bn
M:
	D = aA + aE + -2644035
	E = c + 3
e:
	*(*int32)(unsafe.Add(a, uint32(e+h<<2))) = D
	ac = E
N:
	aF = h + 1
	if ac < g {
		c = ac
		h = aF
		goto z
	}
	goto C
B:
	aV = *(*int32)(unsafe.Add(a, uint32(u+k<<2+-4)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	am = c + 1
	if am < g {
		R = am
		S = h
		k = k + -1
		goto j
	}
	f = h
	goto f
E:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<1))))
	i = aX
	goto l
D:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	i = aW
	goto l
O:
	bj = *(*int32)(unsafe.Add(a, uint32(ap)))
	az = bj
	goto I
a:
	if uint32(i) < 60 {
		goto g
	}
	T = 60
	x = 18861976
P:
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(x+-4))))
	if uint32(i) <= uint32(T+a5) {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(i) <= uint32(aq+-1) {
		goto g
	}
	T = aq
	x = x + 8
	goto P
F:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b+w<<1))))
	an = aZ
	goto G
H:
	ap = b + w<<2
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(a4) < 4470 {
		goto O
	}
	goto a
R:
	switch I {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b+c<<2)))
	U = a9
m:
	as = e + h<<2
	*(*int32)(unsafe.Add(a, uint32(as))) = U
	V = c + 1
	if g <= V {
		goto U
	}
	l = k
	J = ar
	y = 0
	o = V
V:
	switch I {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+o<<2)))
	if 1114111 < uint32(W) {
		A = W
		at = 0
		goto Y
	}
	z = W
n:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(z)>>6)&67108862)+uint32(_consts[44]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<8|z&127<<1)+uint32(_consts[45]))))
	A = z
	at = bd
Y:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(at*9)+uint32(_consts[46]))))
	if y == 0 {
		goto o
	}
	if K == 0 {
		q = l
		goto d
	}
	if y < K {
		goto o
	}
	N = l
	aa = y
	ab = J
p:
	ay = o + 1
	if ay != g {
		l = N
		J = ab
		y = aa
		o = ay
		goto V
	}
	q = N
d:
	R = V
	S = h + 1
	k = q
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(e+h<<2))) = i
	ac = c + 1
	goto N
Q:
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(x+-2))))
	ar = i - T + a6
	if ar != -1 {
		goto R
	}
	goto g
T:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<1))))
	U = a8
	goto m
S:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	U = a7
	goto m
U:
	f = h + 1
	goto f
X:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b+o<<1))))
	z = bb
	goto n
W:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b+o))))
	z = ba
	goto n
o:
	if uint32(A) < 768 {
		goto h
	}
	X = 768
	B = 18863784
Z:
	be = int32(*(*int16)(unsafe.Add(a, uint32(B+-4))))
	if uint32(A) <= uint32(X+be) {
		goto aa
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(uint32(A) <= uint32(au+-1)) {
		X = au
		B = B + 8
		goto Z
	}
h:
	if K == 0 {
		q = l
		goto d
	}
	N = l
	aa = K
	ab = J
	goto p
aa:
	bf = int32(*(*int16)(unsafe.Add(a, uint32(B+-2))))
	Y = A - X + bf
	if Y == -1 {
		goto h
	}
	av = 2
	bg = int32(*(*uint16)(unsafe.Add(a, uint32((Y+J*72)>>(uint(av)%32)<<1)+uint32(_consts[47]))))
	p = *(*int32)(unsafe.Add(a, uint32(bg<<4|Y&3<<(uint(av)%32))+uint32(_consts[48])))
	if p == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = p
	*(*int32)(unsafe.Add(a, uint32(u+l<<2))) = o
	L = l + 1
	if uint32(p) < 60 {
		q = L
		goto d
	}
	Z = 60
	C = 18861976
ab:
	bh = int32(*(*int16)(unsafe.Add(a, uint32(C+-4))))
	if uint32(p) <= uint32(Z+bh) {
		goto ac
	}
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(p) <= uint32(aw+-1) {
		q = L
		goto d
	}
	Z = aw
	C = C + 8
	goto ab
ac:
	bi = int32(*(*int16)(unsafe.Add(a, uint32(C+-2))))
	ax = p - Z + bi
	if ax == -1 {
		q = L
		goto d
	}
	N = L
	aa = y
	ab = ax
	goto p
J:
	bl = *(*int32)(unsafe.Add(a, uint32(b+j<<2)))
	aB = bl
	goto K
L:
	aD = b + j<<2
	bo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 4547 <= uint32(bo) {
		D = O
		E = j
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bp
	goto M
y:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto q
	}
	Fn2144(m, d)
	a = m.M
q:
	if -1 < f {
		goto ad
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn4116(m, br, 16908232)
	a = m.M
	n = bq
b:
	Fn2365(m, e)
	a = m.M
	s = n
	goto c
ad:
	switch int32(3) {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	case 3:
		goto ag
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, by, 16944782)
	a = m.M
	ag = bx
r:
	n = ag
	goto b
ag:
	bw = Fn3058(m, e, f)
	a = m.M
	n = bw
	goto b
af:
	bv = Fn3057(m, e, f)
	a = m.M
	n = bv
	goto b
ae:
	switch f {
	case 0:
		ag = 20275416
		goto r
	case 1:
		goto ah
	default:
	}
	ad = e + f
	F = e
ai:
	aL = 127
	if uint32(ad) <= uint32(F) {
		af = aL
		goto s
	}
	if F&3 == 0 {
		goto aj
	}
	ae = F
ak:
	bt = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	if -1 < bt {
		F = ae + 1
		goto ai
	}
al:
	af = 255
s:
	r = Fn3042(m, f, af)
	a = m.M
	if r != 0 {
		goto am
	}
	n = 0
	goto b
ah:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	aJ = aI & 255
	if aI < 0 {
		goto an
	}
	aK = aJ*24 + 20302276
ao:
	n = aK
	goto b
an:
	aK = aJ<<5 + 20301252
	goto ao
aj:
	G = F
ap:
	aM = G + 4
	if uint32(ad) < uint32(aM) {
		goto aq
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if bs&-2139062144 == 0 {
		G = aM
		goto ap
	}
	goto al
aq:
	if G == ad {
		af = aL
		goto s
	}
	ae = G
	goto ak
am:
	aN = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if aN&32 == 0 {
		goto ar
	}
	if aN&64 != 0 {
		goto as
	}
	aO = 28
at:
	aP = r + aO
au:
	if f == 0 {
		ag = r
		goto r
	}
	base.MemoryCopy(m, aP, e, f)
	n = r
	goto b
ar:
	bu = *(*int32)(unsafe.Add(a, uint32(r+28)))
	aP = bu
	goto au
as:
	aO = 20
	goto at
}
func Fn6606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cR, b, cS, cT, cU, cV, ae, cW, af, cX, cY, bm, cZ, bn, c0, c1 int32
	var c2, c3, c4, bo, n, d, ag, bp, t, bq, u, br, v, ah, k, ai int32
	var bs, aj, ak, al, c5, bt, bu, c6, c7, c8, w, am, bv, c9, da, db int32
	var dc, dd, de, an, ao, df, dg, bw, bx, dh, di, dj, x, dk, ap, aq int32
	var by, y, z, A, dl, o, bz, dm, bA, dn, ar, do, dp, B, as, bB int32
	var dq, dr, ds, dt, du, dv, at, dw, C, dx, au, av, dy, bC, p, aw int32
	var bD, dz, q, bE, dA, bF, dB, ax, dC, N, ay, dD, dE, dF, dG, O int32
	var bG, dH, az, dI, bH, bI, aA, aB, bJ, dJ, aC, dK, bK, aD, dL, aE int32
	var e, dM, D, dN, bL, E, aF, P, dO, bM, dP, aG, dQ, bN, dR, bO int32
	var dS, aH, dT, aI, bP, bQ, Q, f, bR, aJ, dU, aK, dV, bS, bT, aL int32
	var aM, bU, dW, aN, dX, bV, aO, dY, aP, g, dZ, F, d0, bW, G, aQ int32
	var R, d1, bX, d2, aR, d3, bY, d4, bZ, d5, aS, d6, aT, b0, b1, S int32
	var h, aU, b2, aV, d7, aW, d8, b3, b4, aX, aY, b5, d9, aZ, ea, b6 int32
	var a0, eb, a1, i, ec, H, ed, b7, I, a2, T, ee, b8, ef, a3, eg int32
	var b9, eh, ca, ei, a4, ej, a5, cb, cc, U, j, cd, ek, ce, el, cf int32
	var cg, em, J, en, V, W, eo, ep, ch, l, ci, a6, cj, ck, cl, X int32
	var eq, er, a7, cm, cn, co, cp, cq, cr, a8, cs, es, ct, et, a9, K int32
	var cu, cv, cw, cx, cy, cz, c, ba, bb, eu, Y, cA, cB, cC, bc, bd int32
	var ev, Z, cD, cE, cF, be, bf, ew, aa, cG, cH, cI, r int32
	var ex, ey, ez, eA, L, cJ, bg, ab, bh, cK, s, cL, cM, bi, cN, eB int64
	var cO, bj, ac, bk, cP, ad, bl, eC, eD, cQ, eE int64
	_, _ = c3, dE
	cR = m.G0
	b = cR - 49264
	m.G0 = b
	if uint32(l2+-3) < 2 {
		goto w
	}
	cS = Fn4245(m, 16798777, l2, 3, 4)
	a = m.M
	if cS != 0 {
		goto w
	}
	r = 0
b:
	m.G0 = b + 49264
	return r
w:
	cT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	cU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 3 < l2 {
		goto N
	}
	d = 0
x:
	ag = -1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ag
	bp = 0
	t = Fn6607(m, cV, b+8252, b+36960)
	a = m.M
	if t < bp {
		c = bp
		goto a
	}
	bq = 0
	u = Fn6607(m, cU, b+4152, b+24656)
	a = m.M
	if u < bq {
		c = bq
		goto a
	}
	br = 0
	v = Fn6607(m, cT, b+52, b+12352)
	a = m.M
	if v < br {
		c = br
		goto a
	}
	if uint32(t) < uint32(u) {
		goto O
	}
	ah = t
P:
	if uint32(ah) < uint32(v) {
		goto Q
	}
	k = ah
R:
	if d != 0 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, ai)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bs
	if t != 0 {
		goto T
	}
	aj = bs
U:
	if u != 0 {
		goto V
	}
	ak = 0
W:
	if v != 0 {
		goto X
	}
	al = 0
Y:
	c5 = m.G0
	bt = c5 - 16
	m.G0 = bt
	bu = 0
	c6 = Fn12317(m, k, aj, ak, al, bu, bu)
	a = m.M
	m.G0 = bt + 16
	if ai != 0 {
		goto Z
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ba = 0
aa:
	bb = b + 36960 + ba
	eu = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	if eu < 0 {
		goto ab
	}
	Y = *(*int32)(unsafe.Add(a, uint32(bb)))
	if Y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cA {
		goto g
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB
	if cB != 0 {
		goto g
	}
	Fn2144(m, Y)
	a = m.M
g:
	cC = ba + 12
	if cC != 12300 {
		ba = cC
		goto aa
	}
ab:
	bc = 0
ac:
	bd = b + 24656 + bc
	ev = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	if ev < 0 {
		goto ad
	}
	Z = *(*int32)(unsafe.Add(a, uint32(bd)))
	if Z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cD {
		goto h
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cE
	if cE != 0 {
		goto h
	}
	Fn2144(m, Z)
	a = m.M
h:
	cF = bc + 12
	if cF != 12300 {
		bc = cF
		goto ac
	}
ad:
	be = 0
ae:
	bf = b + 12352 + be
	ew = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	if ew < 0 {
		r = c
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if aa == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cG {
		goto i
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cH
	if cH != 0 {
		goto i
	}
	Fn2144(m, aa)
	a = m.M
i:
	cI = be + 12
	if cI != 12300 {
		be = cI
		goto ae
	}
	r = c
	goto b
y:
	O = 0
	bG = b + 36960
	dH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if dH < O {
		aE = O
		goto z
	}
	az = b + 8256
	dI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	bH = az + dI<<2
	if uint32(bH) <= uint32(az) {
		aE = 0
		goto z
	}
	bI = 0
	aA = bI
	aB = bI
af:
	bJ = bG + aB*12
	dJ = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	aC = az
ag:
	dK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dK == dJ {
		goto ah
	}
	bK = aC + 4
	if uint32(bK) < uint32(bH) {
		aC = bK
		goto ag
	}
	aD = aA
ai:
	dL = *(*int32)(unsafe.Add(a, uint32(bJ+20)))
	if -1 < dL {
		aA = aD
		aB = aB + 1
		goto af
	}
	aE = aD
z:
	e = Fn1558(m, aE)
	a = m.M
	if e == 0 {
		Q = O
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	if 0 <= dM {
		goto aj
	}
	f = e
j:
	bR = b + 24656
	aJ = 0
	dU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if dU < aJ {
		aP = aJ
		goto A
	}
	aK = b + 4156
	dV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	bS = aK + dV<<2
	if uint32(bS) <= uint32(aK) {
		aP = 0
		goto A
	}
	bT = 0
	aL = bT
	aM = bT
ak:
	bU = bR + aM*12
	dW = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	aN = aK
al:
	dX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if dX == dW {
		goto am
	}
	bV = aN + 4
	if uint32(bV) < uint32(bS) {
		aN = bV
		goto al
	}
	aO = aL
an:
	dY = *(*int32)(unsafe.Add(a, uint32(bU+20)))
	if -1 < dY {
		aL = aO
		aM = aM + 1
		goto ak
	}
	aP = aO
A:
	g = Fn1558(m, aP)
	a = m.M
	if g == 0 {
		S = aJ
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if 0 <= dZ {
		goto ao
	}
	h = g
k:
	aU = b + 52
	b2 = b + 12352
	aV = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if d7 < aV {
		a1 = aV
		goto B
	}
	aW = b + 56
	d8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b3 = aW + d8<<2
	if uint32(b3) <= uint32(aW) {
		a1 = 0
		goto B
	}
	b4 = 0
	aX = b4
	aY = b4
ap:
	b5 = b2 + aY*12
	d9 = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	aZ = aW
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if ea == d9 {
		goto ar
	}
	b6 = aZ + 4
	if uint32(b6) < uint32(b3) {
		aZ = b6
		goto aq
	}
	a0 = aX
as:
	eb = *(*int32)(unsafe.Add(a, uint32(b5+20)))
	if -1 < eb {
		aX = a0
		aY = aY + 1
		goto ap
	}
	a1 = a0
B:
	i = Fn1558(m, a1)
	a = m.M
	if i == 0 {
		U = aV
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if 0 <= ec {
		goto at
	}
	j = i
l:
	cd = 0
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	ce = *(*int32)(unsafe.Add(a, uint32(ek+88)))
	if ce == cd {
		cf = cd
		goto au
	}
	el = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	cf = el
au:
	if cf != 0 {
		K = O
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	cg = 3
	em = m.G0
	J = em - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b
	en = 0
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[54])))
	if W == en {
		goto aw
	}
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[54]))) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[55]))) = ep + -1
	Fn2197(m, W)
	a = m.M
	l = W
ax:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	ci = cg
	a6 = l + 16
	cj = 0
ay:
	ck = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ck + 4
	cl = 1
	X = *(*int32)(unsafe.Add(a, uint32(ck)))
	if cj&cl != 0 {
		a7 = cl
		goto az
	}
	eq = *(*int32)(unsafe.Add(a, uint32(X+4)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(eq+85))))
	a7 = int32(uint32(er&64) >> 6)
az:
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cm + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(a6))) = X
	cn = ci + -1
	if cn != 0 {
		ci = cn
		a6 = a6 + 4
		cj = a7
		goto ay
	}
	if a7 == 0 {
		a9 = l
		goto C
	}
	co = *(*int32)(unsafe.Add(a, _consts[5]))
	cp = *(*int32)(unsafe.Add(a, uint32(co+3836)))
	cq = cp + 4
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	a8 = l + -8
	*(*int32)(unsafe.Add(a, uint32(cr))) = a8
	cs = l + -4
	es = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr | es&3
	ct = co + 3824
	et = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = et + 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cp
	*(*int32)(unsafe.Add(a, uint32(cq))) = a8
	a9 = l
C:
	m.G0 = J + 16
	K = a9
av:
	if f == 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cu {
		goto m
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cv
	if cv != 0 {
		goto m
	}
	Fn2144(m, f)
	a = m.M
m:
	if h == 0 {
		goto n
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto n
	}
	Fn2144(m, h)
	a = m.M
n:
	if j == 0 {
		c = K
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cy {
		c = K
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cz
	if cz != 0 {
		c = K
		goto a
	}
	Fn2144(m, j)
	a = m.M
	c = K
	goto a
aB:
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn4116(m, dG, 16908386)
	a = m.M
	r = dF
	goto b
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ae == 20198636 {
		d = 0
		goto x
	}
	cW = Fn4873(m, b+24, ae, 3, 1000000000)
	a = m.M
	if -1 < cW {
		goto aC
	}
	af = 0
	cX = *(*int32)(unsafe.Add(a, _consts[4]))
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = *(*int32)(unsafe.Add(a, uint32(cY+88)))
	if bm == af {
		bn = af
		goto aD
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	bn = cZ
aD:
	c0 = Fn4118(m, bn, cX)
	a = m.M
	if c0 == 0 {
		r = af
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, _consts[4]))
	c3 = Fn4103(m, c2, 16975949, b+16)
	a = m.M
	r = c1
	goto b
aC:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+24))
	c4 = m.G0
	bo = 16
	n = c4 - bo
	m.G0 = n
	Fn4879(m, ex, n+8, n+4, 3)
	a = m.M
	ey = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = ey
	ez = int64(*(*int32)(unsafe.Add(a, uint32(n)+4)))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = ez
	m.G0 = n + bo
	eA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if eA <= -1 {
		goto aB
	}
	d = b + 32
	goto x
O:
	ah = u
	goto P
Q:
	k = v
	goto R
f:
	if -1 < N {
		goto y
	}
	ay = 0
	dD = *(*int32)(unsafe.Add(a, _consts[56]))
	dE = Fn4139(m, dD, ay, ay)
	a = m.M
	c = ay
	goto a
S:
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dj = m.G0
	x = dj - 16
	m.G0 = x
	dk = Fn12324(m, 20130272, x)
	a = m.M
	if dk != 0 {
		s = 0
		goto o
	}
	cJ = 9223372036854775807
	bg = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(bg+9223372036) < 18446744073 {
		goto aE
	}
	ab = bg>>63 ^ cJ
aF:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bh = base.I64_extend_i32_s(ap)
	if ap < 1 {
		goto aG
	}
	if ab <= bh^9223372036854775807 {
		goto p
	}
	s = cJ
o:
	if L < 1 {
		goto aH
	}
	cL = 9223372036854775807
	if s <= L^cL {
		goto q
	}
	bi = cL
D:
	m.G0 = x + 16
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, aq)
	a = m.M
	by = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = by
	if t != 0 {
		goto aI
	}
	y = by
aJ:
	if u != 0 {
		goto aK
	}
	z = 0
aL:
	if v != 0 {
		goto aM
	}
	A = 0
aN:
	dl = m.G0
	o = dl - 16
	m.G0 = o
	if d == 0 {
		goto aO
	}
	cN = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(cN) < 1000000 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
	ar = -1
E:
	m.G0 = o + 16
	if aq != 0 {
		goto aQ
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aj = b + 8252
	goto U
V:
	ak = b + 4152
	goto W
X:
	al = b + 52
	goto Y
aR:
	c7 = *(*int32)(unsafe.Add(a, _consts[23]))
	if c7 != 27 {
		N = c6
		goto f
	}
aS:
	c8 = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	am = w + 12
	bv = *(*int32)(unsafe.Add(a, uint32(am)))
	if bv&16 == c8 {
		goto aT
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = c9 & -17
	Fn4219(m, w)
	a = m.M
aT:
	if bv&8 == 0 {
		goto F
	}
	da = Fn4282(m, w)
	a = m.M
	if 0 <= da {
		goto F
	}
	an = -1
G:
	if an != 0 {
		goto aU
	}
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, ao)
	a = m.M
	df = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = df
	dg = m.G0
	bw = dg - 16
	m.G0 = bw
	bx = 0
	dh = Fn12317(m, k, aj, ak, al, bx, bx)
	a = m.M
	m.G0 = bw + 16
	if ao != 0 {
		goto aV
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn4781(m, ai)
	a = m.M
	goto aR
aU:
	c = 0
	goto a
F:
	db = *(*int32)(unsafe.Add(a, uint32(w+8)))
	dc = Fn4829(m)
	a = m.M
	if dc == 0 {
		goto H
	}
	dd = Fn4809(m)
	a = m.M
	if db != dd {
		goto H
	}
	de = Fn6924(m, w)
	a = m.M
	if !(0 <= de) {
		an = -1
		goto G
	}
H:
	an = 0
	goto G
aW:
	di = *(*int32)(unsafe.Add(a, _consts[23]))
	if di != 27 {
		N = dh
		goto f
	}
	goto aS
aV:
	Fn4781(m, ao)
	a = m.M
	goto aW
aE:
	ab = bg * 1000000000
	goto aF
p:
	s = ab + bh
	goto o
aG:
	if ap == 0 {
		goto p
	}
	cK = int64(-9223372036854775807 - 1)
	if ab < cK-bh {
		s = cK
		goto o
	}
	goto p
q:
	bi = s + L
	goto D
aH:
	if L == 0 {
		goto q
	}
	cM = int64(-9223372036854775807 - 1)
	if s < cM-L {
		bi = cM
		goto D
	}
	goto q
aI:
	y = b + 8252
	goto aJ
aK:
	z = b + 4152
	goto aL
aM:
	A = b + 52
	goto aN
aO:
	bA = 0
	dn = Fn12317(m, k, y, z, A, bA, bA)
	a = m.M
	ar = dn
	goto E
aP:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bz
	eB = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(o))) = eB
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = base.I32_wrap_i64(cN) * 1000
	dm = Fn12317(m, k, y, z, A, o, bz)
	a = m.M
	ar = dm
	goto E
aX:
	do = *(*int32)(unsafe.Add(a, _consts[23]))
	if do != 27 {
		N = ar
		goto f
	}
aY:
	dp = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	as = B + 12
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if bB&16 == dp {
		goto aZ
	}
	dq = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = dq & -17
	Fn4219(m, B)
	a = m.M
aZ:
	if bB&8 == 0 {
		goto I
	}
	dr = Fn4282(m, B)
	a = m.M
	if 0 <= dr {
		goto I
	}
	at = -1
J:
	if at == 0 {
		goto a0
	}
	c = 0
	goto a
aQ:
	Fn4781(m, aq)
	a = m.M
	goto aX
a1:
	N = ax
	goto f
a0:
	dw = m.G0
	C = dw - 16
	m.G0 = C
	dx = Fn12324(m, 20130272, C)
	a = m.M
	if dx != 0 {
		ad = 0
		goto r
	}
	cO = 9223372036854775807
	bj = *(*int64)(unsafe.Add(a, uint32(C)))
	if uint64(bj+9223372036) < 18446744073 {
		goto a2
	}
	ac = bj>>63 ^ cO
a3:
	au = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bk = base.I64_extend_i32_s(au)
	if au < 1 {
		goto a4
	}
	if ac <= bk^9223372036854775807 {
		goto s
	}
	ad = cO
r:
	m.G0 = C + 16
	bl = bi - ad
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bl
	if -1 < bl {
		goto a5
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	goto y
I:
	ds = *(*int32)(unsafe.Add(a, uint32(B+8)))
	dt = Fn4829(m)
	a = m.M
	if dt == 0 {
		goto K
	}
	du = Fn4809(m)
	a = m.M
	if ds != du {
		goto K
	}
	dv = Fn6924(m, B)
	a = m.M
	if !(0 <= dv) {
		at = -1
		goto J
	}
K:
	at = 0
	goto J
a2:
	ac = bj * 1000000000
	goto a3
s:
	ad = ac + bk
	goto r
a4:
	if au == 0 {
		goto s
	}
	cP = int64(-9223372036854775807 - 1)
	if ac < cP-bk {
		ad = cP
		goto r
	}
	goto s
a5:
	dy = m.G0
	bC = 16
	p = dy - bC
	m.G0 = p
	Fn4879(m, bl, p+8, p+4, 1)
	a = m.M
	eC = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = eC
	eD = int64(*(*int32)(unsafe.Add(a, uint32(p)+4)))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = eD
	m.G0 = p + bC
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, aw)
	a = m.M
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = bD
	dz = m.G0
	q = dz - 16
	m.G0 = q
	if d == bD {
		goto a6
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(cQ) < 1000000 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
	ax = -1
L:
	m.G0 = q + 16
	if aw != 0 {
		goto a8
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	bF = 0
	dB = Fn12317(m, k, y, z, A, bF, bF)
	a = m.M
	ax = dB
	goto L
a7:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bE
	eE = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(q))) = eE
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = base.I32_wrap_i64(cQ) * 1000
	dA = Fn12317(m, k, y, z, A, q, bE)
	a = m.M
	ax = dA
	goto L
a9:
	dC = *(*int32)(unsafe.Add(a, _consts[23]))
	if dC == 27 {
		goto aY
	}
	goto a1
a8:
	Fn4781(m, aw)
	a = m.M
	goto a9
ah:
	aD = aA + 1
	goto ai
c:
	f = Q
	goto j
aj:
	D = b + 8256
	dN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if !(uint32(D) < uint32(D+dN<<2)) {
		f = e
		goto j
	}
	bL = 0
	E = bL
	aF = bL
ba:
	P = bG + aF*12
	dO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	bM = D + dO<<2
	if uint32(bM) <= uint32(D) {
		aH = E
		goto t
	}
	dP = *(*int32)(unsafe.Add(a, uint32(P+4)))
	aG = D
bb:
	dQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dQ == dP {
		goto bc
	}
	bN = aG + 4
	if uint32(bM) <= uint32(bN) {
		aH = E
		goto t
	}
	aG = bN
	goto bb
bd:
	aI = 0
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		Q = aI
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		Q = aI
		goto c
	}
	Fn2144(m, e)
	a = m.M
	Q = aI
	goto c
be:
	f = e
	goto j
t:
	dT = *(*int32)(unsafe.Add(a, uint32(P+20)))
	if -1 < dT {
		E = aH
		aF = aF + 1
		goto ba
	}
	goto be
bc:
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = bO
	dS = Fn1563(m, e, E, dR)
	a = m.M
	if dS < bO {
		goto bd
	}
	aH = E + 1
	goto t
am:
	aO = aL + 1
	goto an
d:
	h = S
	goto k
ao:
	F = b + 4156
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if !(uint32(F) < uint32(F+d0<<2)) {
		h = g
		goto k
	}
	bW = 0
	G = bW
	aQ = bW
bf:
	R = bR + aQ*12
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	bX = F + d1<<2
	if uint32(bX) <= uint32(F) {
		aS = G
		goto u
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	aR = F
bg:
	d3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d3 == d2 {
		goto bh
	}
	bY = aR + 4
	if uint32(bX) <= uint32(bY) {
		aS = G
		goto u
	}
	aR = bY
	goto bg
bi:
	aT = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		S = aT
		goto d
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	if b1 != 0 {
		S = aT
		goto d
	}
	Fn2144(m, g)
	a = m.M
	S = aT
	goto d
bj:
	h = g
	goto k
u:
	d6 = *(*int32)(unsafe.Add(a, uint32(R+20)))
	if -1 < d6 {
		G = aS
		aQ = aQ + 1
		goto bf
	}
	goto bj
bh:
	d4 = *(*int32)(unsafe.Add(a, uint32(R)))
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	d5 = Fn1563(m, g, G, d4)
	a = m.M
	if d5 < bZ {
		goto bi
	}
	aS = G + 1
	goto u
ar:
	a0 = aX + 1
	goto as
e:
	j = U
	goto l
at:
	H = b + 56
	ed = *(*int32)(unsafe.Add(a, uint32(aU)))
	if !(uint32(H) < uint32(H+ed<<2)) {
		j = i
		goto l
	}
	b7 = 0
	I = b7
	a2 = b7
bk:
	T = b2 + a2*12
	ee = *(*int32)(unsafe.Add(a, uint32(aU)))
	b8 = H + ee<<2
	if uint32(b8) <= uint32(H) {
		a4 = I
		goto v
	}
	ef = *(*int32)(unsafe.Add(a, uint32(T+4)))
	a3 = H
bl:
	eg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eg == ef {
		goto bm
	}
	b9 = a3 + 4
	if uint32(b8) <= uint32(b9) {
		a4 = I
		goto v
	}
	a3 = b9
	goto bl
bn:
	a5 = 0
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		U = a5
		goto e
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		U = a5
		goto e
	}
	Fn2144(m, i)
	a = m.M
	U = a5
	goto e
bo:
	j = i
	goto l
v:
	ej = *(*int32)(unsafe.Add(a, uint32(T+20)))
	if -1 < ej {
		I = a4
		a2 = a2 + 1
		goto bk
	}
	goto bo
bm:
	eh = *(*int32)(unsafe.Add(a, uint32(T)))
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	ei = Fn1563(m, i, I, eh)
	a = m.M
	if ei < ca {
		goto bn
	}
	a4 = I + 1
	goto v
M:
	a9 = 0
	goto C
aw:
	ch = Fn4222(m, 20216096, cg)
	a = m.M
	if ch != 0 {
		l = ch
		goto ax
	}
	goto M
	goto M
}
func Fn7097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b5, f, b6, F, N, s, am, an, ao, ap, aq, G, O, ar, P int32
	var Q, as, at, au, R, av, b7, aw, S, T, q, U, b8, w, ax, ay int32
	var b9, ca, cb, cc, cd, az, aA, V, g, W, aB, ce, aC, cf, x, aD int32
	var aE, aF, aG, cg, aH, ch, aI, ci, aJ, cj, t, ck, y, aK, cl, cm int32
	var z, aL, cn, co, A, X, aM, cp, cq, cr, cs, ct, B, aN, cu, cv int32
	var cw, cx, cy, cz, C, aO, cA, cB, D, aP, cC, cD, E, Y, aQ, cE int32
	var cF, cG, aR, aS, aT, aU, aV, cH, l, aW, d, aX, cI, aY, cJ, cK int32
	var aZ, cL, cM, a0, a1, cN, cO, a2, cP, cQ, a3, a4, b, a5, a6, r int32
	var a7, a8, Z, a9, aa, ab, ba, bb, bc, ac, bd, cR, be, ad, ae, af int32
	var cS, cT, bf, bg, c, bh, bi, cU, cV, bj, cW, cX, bk, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, bl, bm, bn, bo, ag, bp, bq, br, n, bs int32
	var bt, bu, bv, H, bw, ah, bx, by, ai, bz, bA, bB, e int32
	var bC, h, bD, bE, bF, bG, o, I, bH, bI, bJ, bK, bL, bM, u, J int64
	var aj, bN, bO, bP, i, bQ, j, bR, bS, bT, bU, p, K, bV, bW, bX int64
	var bY, bZ, b0, v, L, ak, b1, b2, b3, k, b4 int64
	_, _, _, _, _, _, _, _, _ = cd, cm, cr, cy, cB, cG, cM, cQ, cT
	al = 0
	b5 = m.G0
	f = b5 - 32
	m.G0 = f
	if l3 == al {
		goto C
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	N = b6
j:
	s = 0
	am = Fn4244(m, l1, l2, s, l3, 20478564, s, 1, s, s, f+20)
	a = m.M
	if am == s {
		e = s
		goto a
	}
	an = am
	ao = N
D:
	ap = 1
	if l2 == 0-ao {
		q = 20198636
		U = ap
		goto k
	}
	aq = 20198636
	G = *(*int32)(unsafe.Add(a, uint32(an)))
	if G == aq {
		q = aq
		U = ap
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if O == 20474464 {
		goto E
	}
	ar = 20474464
	P = *(*int32)(unsafe.Add(a, uint32(O+172)))
	if P != 0 {
		goto F
	}
	Q = O
G:
	if Q != ar {
		goto H
	}
	T = 1
l:
	if T == 0 {
		goto I
	}
E:
	q = G
	U = 0
k:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if b8 == 0 {
		ax = al
		goto J
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if w != 20198636 {
		goto K
	}
	ax = w
J:
	az = 0
	aA = ax
L:
	V = az
	g = aA
m:
	switch V {
	case 0:
		goto M
	default:
	}
	if g != q {
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto n
	}
	Fn2144(m, g)
	a = m.M
n:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU <= 1073741823 {
		goto O
	}
	e = l0
a:
	m.G0 = f + 32
	return e
C:
	F = 0
	if l1 == F {
		N = F
		goto j
	}
	if uint32(l2) < 2 {
		an = l1
		ao = F
		goto D
	}
	N = F
	goto j
I:
	b9 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ca
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[4]))
	cd = Fn4103(m, cc, 17046881, f+16)
	a = m.M
	e = cb
	goto a
g:
	T = S
	goto l
F:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if au < 1 {
		S = at
		goto g
	}
	R = P + 16
	av = au
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if b7 == ar {
		goto Q
	}
	aw = av + -1
	if aw == 0 {
		S = at
		goto g
	}
	R = R + 4
	av = aw
	goto P
R:
	S = 0
	goto g
H:
	as = *(*int32)(unsafe.Add(a, uint32(Q+128)))
	if as != 0 {
		Q = as
		goto G
	}
	goto R
Q:
	T = 1
	goto l
K:
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
S:
	az = 1
	aA = w
	goto L
T:
	V = 1
	g = aR
	goto m
M:
	W = 0
	aB = l0 + 13
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aC = l0 + 14
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	x = ce<<8 | cf
	aD = l0 + 15
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aF = 16
	aG = l0 + aF
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	aH = l0 + 17
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = l0 + 18
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	aJ = l0 + 19
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	ck = m.G0
	y = ck - aF
	m.G0 = y
	aK = -10000
	if uint32(aK) < uint32(x+aK) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	cl = *(*int32)(unsafe.Add(a, _consts[40]))
	cm = Fn4103(m, cl, 16956848, y)
	a = m.M
	h = -1
V:
	bD = -1
	bE = Fn7103(m, h)
	a = m.M
	if bE == bD {
		i = bD
		goto c
	}
	bF = -1
	bG = bE - h
	o = h - bG
	I = Fn7103(m, o)
	a = m.M
	if I == bF {
		i = bF
		goto c
	}
	if I != h {
		goto W
	}
	if t != 0 {
		goto X
	}
	bH = -86400
Y:
	bI = o + bH
	bJ = Fn7103(m, bI)
	a = m.M
	if bJ == -1 {
		i = -1
		goto c
	}
	bK = bJ - bI
	if bG != bK {
		bL = bK
		goto o
	}
	i = o
c:
	m.G0 = y + 16
	if i == -1 {
		e = W
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	B = cs<<8 | ct
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	cy = base.B2i32(t == 0)
	cz = m.G0
	C = cz - 16
	m.G0 = C
	aO = -10000
	if uint32(aO) < uint32(B+aO) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 42945377992705
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = B
	cA = *(*int32)(unsafe.Add(a, _consts[40]))
	cB = Fn4103(m, cA, 16956848, C)
	a = m.M
	j = -1
aa:
	bR = -1
	bS = Fn7103(m, j)
	a = m.M
	if bS == bR {
		k = bR
		goto d
	}
	bT = -1
	bU = bS - j
	p = j - bU
	K = Fn7103(m, p)
	a = m.M
	if K == bT {
		k = bT
		goto d
	}
	if K != j {
		goto ab
	}
	if t == 0 {
		goto ac
	}
	bV = -86400
ad:
	bW = p + bV
	bX = Fn7103(m, bW)
	a = m.M
	if bX == -1 {
		k = -1
		goto d
	}
	bY = bX - bW
	if bU != bY {
		bZ = bY
		goto p
	}
	k = p
d:
	m.G0 = C + 16
	if k == -1 {
		e = W
		goto a
	}
	if t == base.B2i32(i < k) {
		goto ae
	}
	b4 = i
af:
	aR = Fn7098(m, b4+-62135683200)
	a = m.M
	if aR != 0 {
		goto T
	}
	e = W
	goto a
U:
	z = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[57])))
	if uint32(aE) < 3 {
		A = z
		goto e
	}
	if x&3 != 0 {
		A = z
		goto e
	}
	aL = x & 65535
	cn = base.I32_rem_u_s(aL, int32(100))
	if cn == 0 {
		goto ag
	}
	A = z + 1
e:
	X = x + -1
	aM = X & 65535
	cp = base.I32_div_u_s(aM, int32(100))
	cq = base.I32_div_u_s(aM, int32(400))
	bC = 60
	h = ((base.I64_extend_i32_s(cg+X*365+int32(uint32(X)>>2)-cp+cq+A)*24+base.I64_extend_i32_u(ch))*bC+base.I64_extend_i32_u(ci))*bC + base.I64_extend_i32_u(cj)
	goto V
ag:
	co = base.I32_rem_u_s(aL, int32(400))
	if co != 0 {
		A = z
		goto e
	}
	A = z + 1
	goto e
o:
	bM = -1
	u = h - bL
	J = Fn7103(m, u)
	a = m.M
	if J == bM {
		i = bM
		goto c
	}
	cr = base.B2i32(J == h)
	if J == h {
		goto ah
	}
	aj = o
ai:
	if I == h {
		i = aj
		goto c
	}
	if J == h {
		i = aj
		goto c
	}
	if o < u {
		goto aj
	}
	bN = u
ak:
	if u < o {
		goto al
	}
	bO = u
am:
	if t != 0 {
		goto an
	}
	bP = bO
ao:
	i = bP
	goto c
W:
	bL = I - o
	goto o
X:
	bH = 86400
	goto Y
ah:
	aj = u
	goto ai
aj:
	bN = o
	goto ak
al:
	bO = o
	goto am
an:
	bP = bN
	goto ao
Z:
	D = *(*int32)(unsafe.Add(a, uint32(aN<<2)+uint32(_consts[57])))
	if uint32(aN) < 3 {
		E = D
		goto f
	}
	if B&3 != 0 {
		E = D
		goto f
	}
	aP = B & 65535
	cC = base.I32_rem_u_s(aP, int32(100))
	if cC == 0 {
		goto ap
	}
	E = D + 1
f:
	Y = B + -1
	aQ = Y & 65535
	cE = base.I32_div_u_s(aQ, int32(100))
	cF = base.I32_div_u_s(aQ, int32(400))
	bQ = 60
	j = ((base.I64_extend_i32_s(cu+Y*365+int32(uint32(Y)>>2)-cE+cF+E)*24+base.I64_extend_i32_u(cv))*bQ+base.I64_extend_i32_u(cw))*bQ + base.I64_extend_i32_u(cx)
	goto aa
ap:
	cD = base.I32_rem_u_s(aP, int32(400))
	if cD != 0 {
		E = D
		goto f
	}
	E = D + 1
	goto f
p:
	b0 = -1
	v = j - bZ
	L = Fn7103(m, v)
	a = m.M
	if L == b0 {
		k = b0
		goto d
	}
	cG = base.B2i32(L == j)
	if L == j {
		goto aq
	}
	ak = p
ar:
	if K == j {
		k = ak
		goto d
	}
	if L == j {
		k = ak
		goto d
	}
	if p < v {
		goto as
	}
	b1 = v
at:
	if v < p {
		goto au
	}
	b2 = v
av:
	if t == 0 {
		goto aw
	}
	b3 = b2
ax:
	k = b3
	goto d
ab:
	bZ = K - p
	goto p
ac:
	bV = 86400
	goto ad
aq:
	ak = v
	goto ar
as:
	b1 = p
	goto at
au:
	b2 = p
	goto av
aw:
	b3 = b1
	goto ax
ae:
	b4 = k
	goto af
N:
	aV = 16796775
	cH = m.G0
	l = cH - 48
	m.G0 = l
	aW = 20198636
	if g == aW {
		b = aW
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = l0
	d = Fn869(m, g, aV, 16985065, l+32)
	a = m.M
	if d != 20198636 {
		goto ay
	}
	b = d
b:
	m.G0 = l + 48
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto q
	}
	Fn2144(m, g)
	a = m.M
q:
	r = 0
	if b == r {
		e = r
		goto a
	}
	if b != 20198636 {
		goto az
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < a7 {
		goto r
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, _consts[58])) = a8
	if a8 != 0 {
		goto r
	}
	Fn2144(m, 20198636)
	a = m.M
r:
	V = 0
	goto m
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aU + 1
	e = l0
	goto a
ay:
	if d == 0 {
		b = d
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aX == 20474960 {
		goto aA
	}
	cI = Fn2627(m, aX, 20474960)
	a = m.M
	if cI == 0 {
		goto aB
	}
aA:
	aY = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aY != -1 {
		goto aC
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if cJ == 0 {
		goto aD
	}
	b = d
	goto b
s:
	Fn2144(m, d)
	a = m.M
	b = 0
	goto b
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+12)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cO
	a2 = 0
	cP = *(*int32)(unsafe.Add(a, _consts[4]))
	cQ = Fn4103(m, cP, 17044639, l+16)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		b = a2
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		b = a2
		goto b
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	aZ = 0
	cL = *(*int32)(unsafe.Add(a, _consts[40]))
	cM = Fn4103(m, cL, 16980265, l)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		b = aZ
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 == 0 {
		goto s
	}
	b = aZ
	goto b
aC:
	if uint32(aY+-1) <= 4294967293 {
		goto t
	}
	b = d
	goto b
aD:
	cK = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if cK < 1 {
		goto t
	}
	b = d
	goto b
az:
	Z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if Z == 20474960 {
		goto u
	}
	a9 = 20474960
	aa = *(*int32)(unsafe.Add(a, uint32(Z+172)))
	if aa != 0 {
		goto aE
	}
	ab = Z
aF:
	if ab != a9 {
		goto aG
	}
	ae = 1
v:
	if ae != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	af = 0
	cS = *(*int32)(unsafe.Add(a, _consts[4]))
	cT = Fn4103(m, cS, 16919598, f)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bf {
		e = af
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	if bg != 0 {
		e = af
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = af
	goto a
u:
	c = Fn6965(m, l0, b, -1)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	if bi != 0 {
		goto w
	}
	Fn2144(m, b)
	a = m.M
w:
	if c == 0 {
		e = r
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if cU != 0 {
		goto aH
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	bj = 8
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	bk = 16
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c+bk))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+19))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+23))))
	c6 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bl = Fn6954(m, cV<<(uint(bj)%32)|cW, cX, cY, cZ, c0, c1, c2<<(uint(bj)%32)|c3<<(uint(bk)%32)|c4, 20474300, c5, c6)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto x
	}
	Fn2144(m, c)
	a = m.M
x:
	if bl != 0 {
		n = bl
		goto y
	}
	e = r
	goto a
h:
	ae = ad
	goto v
aE:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if bc < 1 {
		ad = bb
		goto h
	}
	ac = aa + 16
	bd = bc
aI:
	cR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cR == a9 {
		goto aJ
	}
	be = bd + -1
	if be == 0 {
		ad = bb
		goto h
	}
	ac = ac + 4
	bd = be
	goto aI
aK:
	ad = 0
	goto h
aG:
	ba = *(*int32)(unsafe.Add(a, uint32(ab+128)))
	if ba != 0 {
		ab = ba
		goto aF
	}
	goto aK
aJ:
	ae = 1
	goto v
y:
	if U == 0 {
		goto aL
	}
	bs = Fn7099(m, n)
	a = m.M
	if bs != 0 {
		H = bs
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		e = r
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu == 0 {
		bB = r
		goto z
	}
	e = r
	goto a
aH:
	bo = c + 24
	ag = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < bp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = bp + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(bo))) = 20474300
	bq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bq {
		goto A
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = br
	if br != 0 {
		goto A
	}
	Fn2144(m, ag)
	a = m.M
A:
	n = c
	goto y
z:
	Fn2144(m, n)
	a = m.M
	e = bB
	goto a
i:
	bw = n + 24
	ah = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = H
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bx {
		goto B
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = by
	if by != 0 {
		goto B
	}
	Fn2144(m, ah)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = n
	ai = Fn873(m, 20290480, f+24, -2147483646, 0)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		e = ai
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		e = ai
		goto a
	}
	bB = ai
	goto z
aL:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		H = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bv + 1
	H = q
	goto i
}
func Fn7848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dW, c, bp, dX, ap, bq, d, dY, dZ, d0, d1, C, br, d2, e, d3 int32
	var d4, aq, d5, bs, bt, D, Q, d6, bu, r, bv, d7, d8, bw, d9, bx int32
	var ea, by, eb, bz, ag, bA, bB, ec, J, ar, ed, ee, ef, eg, bC, bD int32
	var K, eh, bE, ei, bF, as, bG, bH, ej, E, bI, bJ, at, R, f, ek int32
	var el, j, bK, em, bL, bM, bN, h, k, en, bO, au, av, ah, S, aw int32
	var bP, bQ, L, bR, eo, bS, s, bT, ep, eq, bU, er, bV, es, bW, et int32
	var bX, ai, bY, bZ, eu, N, ax, ev, ew, ex, ey, b0, b1, O, ez, b2 int32
	var eA, b3, ay, b4, b5, eB, F, b6, b7, az, aA, G, b8, b9, ca, cb int32
	var aB, aC, aD, cc, l, cd, T, ce, aE, cf, U, cg, ch, ci, aF, cj int32
	var aG, ck, cl, cm, cn, aH, aI, u, co, cp, cq, cr, cs, aJ, aK, aL int32
	var ct, n, cu, V, cv, aM, cw, W, cx, cy, cz, aN, cA, aO, cB, cC int32
	var cD, cE, aP, aQ, v, cF, cG, cH, eC, eD, cI, cJ, aR, aS, cK, cL int32
	var cM, aT, cN, eE, cO, aU, aV, cP, cQ, aW, aX, aY, cR, o, cS, X int32
	var cT, aZ, cU, Y, cV, cW, cX, a0, cY, a1, cZ, c0, c1, c2, a2, a3 int32
	var w, c3, aj, a4, eF, g, a5, eG, Z, eH, eI, eJ, c4, c5, c6, c7 int32
	var P, a6, eK, a7, eL, eM, c8, c9, a8, da, db, eN, eO, x, dc, dd int32
	var y, aa, eP, ab, ak, de, eQ, eR, eS, H, eT, eU, eV, eW, eX, eY int32
	var eZ, al, df, dg, i, e0, e1, dh, e2, e3, am, e4, e5, e6, e7, e8 int32
	var e9, an, di, fa, fb, dj, I, fc, dk, dl, dm, dn, fd, do, a9, ba int32
	var bb, dp, p, dq, ac, dr, bc, ds, ad, dt, du, dv, bd, dw, be, dx int32
	var dy, dz, dA, bf, bg, z, dB, dC, bh, bi, bj, dD, q, dE, ae, dF int32
	var bk, dG, af, dH, dI, dJ, bl, dK, bm, dL, dM, dN, dO, bn, bo, A int32
	var dP, b, dQ, dR, dS, dT, ao, dU, B int32
	var fe, dV, ff, fg, fh, fi, fj, fk, fl, fm, t int64
	_, _, _ = ei, eA, eY
	dW = m.G0
	c = dW - 16
	m.G0 = c
	if l2 == 2 {
		goto A
	}
	bp = 2
	dX = Fn4245(m, 16896674, l2, bp, bp)
	a = m.M
	if dX != 0 {
		goto A
	}
	B = 0
b:
	m.G0 = c + 16
	return B
A:
	ap = 0
	bq = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+bq)))
	dY = *(*int32)(unsafe.Add(a, uint32(d+bq)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+84)))
	if !(dZ < ap) {
		d0 = 0
		d1 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, d1, 16809518)
		a = m.M
		B = d0
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = br
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn2167(m, C, 20282204)
	a = m.M
	if e == br {
		B = ap
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if d3 == d4 {
		goto ak
	}
	aq = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, d5, 16917519)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		B = aq
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		B = aq
		goto b
	}
	Fn2144(m, e)
	a = m.M
	B = aq
	goto b
ak:
	D = e + 12
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if Q == 0 {
		goto j
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if d6 == 0 {
		goto j
	}
	bu = 0
	r = Fn3353(m, 20228184, d, bu)
	a = m.M
	if r != 0 {
		goto al
	}
	bv = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[4]))
	d8 = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*int32)(unsafe.Add(a, uint32(d8+88)))
	if bw == bv {
		bx = bv
		goto am
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	bx = d9
am:
	ea = Fn4118(m, bx, d7)
	a = m.M
	if ea == 0 {
		b = bu
		goto a
	}
	by = 0
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = eb + 88
	ag = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = by
	if ag == by {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB
	if bB != 0 {
		goto j
	}
	Fn2144(m, ag)
	a = m.M
j:
	R = e + 16
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	fe = *(*int64)(unsafe.Add(a, uint32(e+24)))
	ek = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dV = *(*int64)(unsafe.Add(a, uint32(ek+8)))
	if uint64(dV) <= uint64(fe) {
		goto an
	}
	if f == 0 {
		goto ao
	}
	el = m.G0
	j = el - 64
	m.G0 = j
	bK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bK == 20213584 {
		goto B
	}
	em = Fn2627(m, bK, 20213584)
	a = m.M
	if em != 0 {
		goto B
	}
	Fn4147(m, 16960608, 3052)
	a = m.M
	bR = -1
ap:
	m.G0 = j + 64
	if bR < 0 {
		b = 0
		goto a
	}
ao:
	*(*int64)(unsafe.Add(a, uint32(e+24))) = dV
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	aA = 0
	G = Fn873(m, 20281728, c+8, -2147483646, aA)
	a = m.M
	if G == aA {
		b = aA
		goto a
	}
	if G != 20150616 {
		goto aq
	}
	b8 = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < b9 {
		goto C
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, _consts[60])) = ca
	if ca != 0 {
		goto C
	}
	Fn2144(m, 20150616)
	a = m.M
C:
	cb = *(*int32)(unsafe.Add(a, uint32(D)))
	if cb != 0 {
		aC = cb
		goto D
	}
	aB = Fn2460(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = aB
	if aB != 0 {
		aC = aB
		goto D
	}
	co = -1
ar:
	if co < 0 {
		b = b8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20150616
	b = b8
a:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto E
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto E
	}
	Fn2144(m, e)
	a = m.M
E:
	if b == 0 {
		goto s
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dS {
		goto s
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	if dT != 0 {
		goto s
	}
	Fn2144(m, b)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ao == 0 {
		B = ap
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dU + 1
as:
	B = ao
	goto b
al:
	ec = m.G0
	J = ec - 16
	m.G0 = J
	ar = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if ar == 20213584 {
		goto p
	}
	if ar == 20214160 {
		goto p
	}
	ed = Fn2627(m, ar, 20213584)
	a = m.M
	if ed != 0 {
		goto p
	}
	ee = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	ef = Fn2627(m, ee, 20214160)
	a = m.M
	if ef != 0 {
		goto p
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	E = -1
k:
	m.G0 = J + 16
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto F
	}
	Fn2144(m, r)
	a = m.M
F:
	at = 0
	if E < at {
		b = at
		goto a
	}
	if E == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20150616
	b = at
	goto a
p:
	eg = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if eg != 20225472 {
		goto at
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bC != -1 {
		bH = bC
		goto G
	}
at:
	bD = Fn2165(m, r)
	a = m.M
	if bD != -1 {
		bH = bD
		goto G
	}
	K = Fn4125(m)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bE = *(*int32)(unsafe.Add(a, _consts[4]))
	if eh == bE {
		goto au
	}
	Fn4105(m, K)
	a = m.M
	E = -1
	goto k
G:
	ej = Fn2442(m, Q, r, bH, J+12)
	a = m.M
	E = ej
	goto k
au:
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = K
	ei = Fn4103(m, bE, 17037031, J)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bF {
		E = -1
		goto k
	}
	as = -1
	bG = bF + as
	*(*int32)(unsafe.Add(a, uint32(K))) = bG
	if bG != 0 {
		E = as
		goto k
	}
	Fn2144(m, K)
	a = m.M
	E = as
	goto k
an:
	if f == 0 {
		goto o
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if eo == 0 {
		goto o
	}
	bS = 0
	s = Fn3353(m, 20228184, d, bS)
	a = m.M
	if s != 0 {
		goto av
	}
	bT = 0
	ep = *(*int32)(unsafe.Add(a, _consts[4]))
	eq = *(*int32)(unsafe.Add(a, _consts[0]))
	bU = *(*int32)(unsafe.Add(a, uint32(eq+88)))
	if bU == bT {
		bV = bT
		goto aw
	}
	er = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	bV = er
aw:
	es = Fn4118(m, bV, ep)
	a = m.M
	if es == 0 {
		b = bS
		goto a
	}
	bW = 0
	et = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = et + 88
	ai = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW
	if ai == bW {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bZ
	if bZ != 0 {
		goto t
	}
	Fn2144(m, ai)
	a = m.M
t:
	goto o
B:
	bL = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bM = f + 8
	bN = f + 20
	h = *(*int32)(unsafe.Add(a, uint32(bN)))
	k = f + 32
	if h != k {
		bO = h
		goto ax
	}
	en = *(*int32)(unsafe.Add(a, uint32(bM)))
	if en < 1 {
		au = h
		goto ay
	}
	ff = *(*int64)(unsafe.Add(a, uint32(h)+56))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(j))) = fm
	bO = j
ax:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(f+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(bM))) = t
	*(*int32)(unsafe.Add(a, uint32(bN))) = k
	au = bO
ay:
	if bL < 1 {
		goto az
	}
	av = au
	ah = bL
aA:
	S = *(*int32)(unsafe.Add(a, uint32(av)))
	if S == 0 {
		L = ah
		goto q
	}
	if S == 20214372 {
		L = ah
		goto q
	}
	aw = ah + -1
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		L = aw
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		L = aw
		goto q
	}
	Fn2144(m, S)
	a = m.M
	L = aw
q:
	if 0 < L {
		av = av + 8
		ah = L
		goto aA
	}
az:
	if h == k {
		goto aB
	}
	Fn2365(m, au)
	a = m.M
aB:
	bR = 0
	goto ap
av:
	eu = m.G0
	N = eu - 16
	m.G0 = N
	ax = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ax == 20213584 {
		goto r
	}
	if ax == 20214160 {
		goto r
	}
	ev = Fn2627(m, ax, 20213584)
	a = m.M
	if ev != 0 {
		goto r
	}
	ew = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ex = Fn2627(m, ew, 20214160)
	a = m.M
	if ex != 0 {
		goto r
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	F = -1
l:
	m.G0 = N + 16
	b6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b6 {
		goto H
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b7
	if b7 != 0 {
		goto H
	}
	Fn2144(m, s)
	a = m.M
H:
	az = 0
	if F < az {
		b = az
		goto a
	}
	if F == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20150632
	b = az
	goto a
r:
	ey = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if ey != 20225472 {
		goto aC
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if b0 != -1 {
		b5 = b0
		goto I
	}
aC:
	b1 = Fn2165(m, s)
	a = m.M
	if b1 != -1 {
		b5 = b1
		goto I
	}
	O = Fn4125(m)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(O+4)))
	b2 = *(*int32)(unsafe.Add(a, _consts[4]))
	if ez == b2 {
		goto aD
	}
	Fn4105(m, O)
	a = m.M
	F = -1
	goto l
I:
	eB = Fn2442(m, f, s, b5, N+12)
	a = m.M
	F = eB
	goto l
aD:
	*(*int32)(unsafe.Add(a, uint32(N))) = s
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = O
	eA = Fn4103(m, b2, 17037031, N)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		F = -1
		goto l
	}
	ay = -1
	b4 = b3 + ay
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		F = ay
		goto l
	}
	Fn2144(m, O)
	a = m.M
	F = ay
	goto l
aq:
	if G != 20150632 {
		goto aE
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < cq {
		goto J
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, _consts[61])) = cr
	if cr != 0 {
		goto J
	}
	Fn2144(m, 20150632)
	a = m.M
J:
	cs = *(*int32)(unsafe.Add(a, uint32(R)))
	if cs != 0 {
		aK = cs
		goto K
	}
	aJ = Fn2460(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ
	if aJ != 0 {
		aK = aJ
		goto K
	}
	cF = -1
aF:
	if cF < 0 {
		b = cp
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20150632
	b = cp
	goto a
D:
	aD = -1
	cc = 0
	l = Fn3363(m, aC, cc)
	a = m.M
	if l == cc {
		u = aD
		goto c
	}
	cd = 0
	T = Fn2068(m, 20498648, l, cd, cd)
	a = m.M
	if T != 0 {
		goto aG
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		u = aD
		goto c
	}
	aE = -1
	cf = ce + aE
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf == 0 {
		aH = l
		aI = aE
		goto u
	}
	u = aE
c:
	co = u
	goto ar
u:
	Fn2144(m, aH)
	a = m.M
	u = aI
	goto c
aG:
	U = Fn3363(m, d, T)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto L
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto L
	}
	Fn2144(m, T)
	a = m.M
L:
	if U != 0 {
		goto aH
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		u = aD
		goto c
	}
	aF = -1
	cj = ci + aF
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj == 0 {
		aH = l
		aI = aF
		goto u
	}
	u = aF
	goto c
aH:
	aG = Fn2469(m, aC, U)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ck {
		goto M
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cl
	if cl != 0 {
		goto M
	}
	Fn2144(m, l)
	a = m.M
M:
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		u = aG
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		u = aG
		goto c
	}
	aH = U
	aI = aG
	goto u
aE:
	if G == 20199428 {
		goto aI
	}
	cG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cG {
		goto N
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cH
	if cH != 0 {
		goto N
	}
	Fn2144(m, G)
	a = m.M
N:
	eC = 0
	eD = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4116(m, eD, 16948956)
	a = m.M
	b = eC
	goto a
K:
	aL = -1
	ct = 0
	n = Fn3363(m, aK, ct)
	a = m.M
	if n == ct {
		v = aL
		goto d
	}
	cu = 0
	V = Fn2068(m, 20498648, n, cu, cu)
	a = m.M
	if V != 0 {
		goto aJ
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		v = aL
		goto d
	}
	aM = -1
	cw = cv + aM
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw == 0 {
		aP = n
		aQ = aM
		goto v
	}
	v = aM
d:
	cF = v
	goto aF
v:
	Fn2144(m, aP)
	a = m.M
	v = aQ
	goto d
aJ:
	W = Fn3363(m, d, V)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto O
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto O
	}
	Fn2144(m, V)
	a = m.M
O:
	if W != 0 {
		goto aK
	}
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cz {
		v = aL
		goto d
	}
	aN = -1
	cA = cz + aN
	*(*int32)(unsafe.Add(a, uint32(n))) = cA
	if cA == 0 {
		aP = n
		aQ = aN
		goto v
	}
	v = aN
	goto d
aK:
	aO = Fn2469(m, aK, W)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cB {
		goto P
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	if cC != 0 {
		goto P
	}
	Fn2144(m, n)
	a = m.M
P:
	cD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cD {
		v = aO
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cE
	if cE != 0 {
		v = aO
		goto d
	}
	aP = W
	aQ = aO
	goto v
aI:
	cI = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < cI {
		goto Q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, _consts[63])) = cJ
	if cJ != 0 {
		goto Q
	}
	Fn2144(m, 20199428)
	a = m.M
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if aR != 0 {
		goto aL
	}
	aS = d
aM:
	if aS != C {
		goto aN
	}
	aV = 1
R:
	if aV == 0 {
		goto aO
	}
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if cQ != 0 {
		aX = cQ
		goto S
	}
	aW = Fn2460(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		aX = aW
		goto S
	}
	c3 = -1
aP:
	if c3 < 0 {
		b = cP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20150616
	b = cP
	goto a
aO:
	aj = 0
	a4 = c + 4
	eF = m.G0
	g = eF - 16
	m.G0 = g
	a5 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if a5 == aj {
		y = aj
		goto e
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	if eG == 0 {
		goto T
	}
	Z = Fn3363(m, d, 0)
	a = m.M
	if Z != 0 {
		goto aQ
	}
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[4]))
	eJ = Fn4122(m, eI)
	a = m.M
	if eJ == eH {
		goto U
	}
	Fn4127(m)
	a = m.M
T:
	c7 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if c7 == 0 {
		y = aj
		goto e
	}
	P = Fn2461(m, c7)
	a = m.M
	if P != 0 {
		goto aR
	}
	y = -1
e:
	m.G0 = g + 16
	if y != 0 {
		b = aj
		goto a
	}
	aa = 0
	eP = m.G0
	ab = eP - 16
	m.G0 = ab
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if C == aa {
		goto aS
	}
	H = Fn2166(m, C, 16965044)
	a = m.M
	if H != 0 {
		goto aT
	}
	i = 0
m:
	m.G0 = ab + 16
	if i == 0 {
		b = aa
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0+87))))
	if e1&2 == 0 {
		goto aU
	}
	dh = i + 8
	e2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if e2 < 1 {
		goto V
	}
	am = 0
aV:
	e4 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+87))))
	if e5&2 != 0 {
		goto aW
	}
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, e7, 16788557)
	a = m.M
	I = e6
W:
	if I == 0 {
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, _consts[0]))
	dk = Fn589(m, fc, d, I)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dl {
		goto X
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dm
	if dm != 0 {
		goto X
	}
	Fn2144(m, I)
	a = m.M
X:
	if 1 <= dk {
		goto aX
	}
	if dk < 0 {
		goto f
	}
	dn = am + 1
	fd = *(*int32)(unsafe.Add(a, uint32(dh)))
	if fd <= dn {
		goto V
	}
	am = dn
	goto aV
w:
	aV = aU
	goto R
aL:
	cL = 0
	cM = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	if cM < 1 {
		aU = cL
		goto w
	}
	aT = aR + 16
	cN = cM
aY:
	eE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if eE == C {
		goto aZ
	}
	cO = cN + -1
	if cO == 0 {
		aU = cL
		goto w
	}
	aT = aT + 4
	cN = cO
	goto aY
a0:
	aU = base.B2i32(C == 20217688)
	goto w
aN:
	cK = *(*int32)(unsafe.Add(a, uint32(aS+128)))
	if cK != 0 {
		aS = cK
		goto aM
	}
	goto a0
aZ:
	aV = 1
	goto R
S:
	aY = -1
	cR = 0
	o = Fn3363(m, aX, cR)
	a = m.M
	if o == cR {
		w = aY
		goto g
	}
	cS = 0
	X = Fn2068(m, 20498648, o, cS, cS)
	a = m.M
	if X != 0 {
		goto a1
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		w = aY
		goto g
	}
	aZ = -1
	cU = cT + aZ
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU == 0 {
		a2 = o
		a3 = aZ
		goto x
	}
	w = aZ
g:
	c3 = w
	goto aP
x:
	Fn2144(m, a2)
	a = m.M
	w = a3
	goto g
a1:
	Y = Fn3363(m, d, X)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		goto Y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cW
	if cW != 0 {
		goto Y
	}
	Fn2144(m, X)
	a = m.M
Y:
	if Y != 0 {
		goto a2
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cX {
		w = aY
		goto g
	}
	a0 = -1
	cY = cX + a0
	*(*int32)(unsafe.Add(a, uint32(o))) = cY
	if cY == 0 {
		a2 = o
		a3 = a0
		goto x
	}
	w = a0
	goto g
a2:
	a1 = Fn2469(m, aX, Y)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto Z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto Z
	}
	Fn2144(m, o)
	a = m.M
Z:
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c1 {
		w = a1
		goto g
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2
	if c2 != 0 {
		w = a1
		goto g
	}
	a2 = Y
	a3 = a1
	goto x
a3:
	if c4 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = 20150616
	y = 1
	goto e
U:
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	y = -1
	goto e
aQ:
	c4 = Fn2466(m, a5, Z)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c5 {
		goto aa
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c6
	if c6 != 0 {
		goto aa
	}
	Fn2144(m, Z)
	a = m.M
aa:
	if -1 < c4 {
		goto a3
	}
	goto U
aR:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a6
	eK = Fn2471(m, P, g+8, g+12, g+4)
	a = m.M
	if eK == a6 {
		x = a6
		goto n
	}
	a7 = -1
a4:
	eL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eM = Fn3366(m, eL, g)
	a = m.M
	if eM < 0 {
		x = a7
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c8 == 0 {
		goto ab
	}
	c9 = Fn588(m, d, c8)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	da = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < da {
		goto ac
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = db
	if db != 0 {
		goto ac
	}
	Fn2144(m, a8)
	a = m.M
ac:
	if c9 < 0 {
		x = a7
		goto n
	}
	if c9 == 0 {
		goto ab
	}
	eN = Fn7845(m, e+12, d)
	a = m.M
	if eN < 0 {
		x = a7
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = 20150616
	x = 1
n:
	dc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dc {
		y = x
		goto e
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dd
	if dd != 0 {
		y = x
		goto e
	}
	Fn2144(m, P)
	a = m.M
	y = x
	goto e
a5:
	x = 0
	goto n
ab:
	eO = Fn2471(m, P, g+8, g+12, g+4)
	a = m.M
	if eO != 0 {
		goto a4
	}
	goto a5
aS:
	de = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if de == 0 {
		goto a6
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(de+4)))
	if eQ != 0 {
		i = 0
		goto m
	}
a6:
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, ak, eS, 16920368)
	a = m.M
	i = eR
	goto m
aT:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aa
	eT = Fn2184(m, H)
	a = m.M
	if eT != 0 {
		goto a7
	}
	eU = *(*int32)(unsafe.Add(a, uint32(H+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU+12)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = eV
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[4]))
	eY = Fn4108(m, ak, eX, 16927714, ab)
	a = m.M
	al = eW
a8:
	df = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < df {
		i = al
		goto m
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dg
	if dg != 0 {
		i = al
		goto m
	}
	Fn2144(m, H)
	a = m.M
	i = al
	goto m
a7:
	eZ = Fn868(m, ak, H, aa, aa)
	a = m.M
	al = eZ
	goto a8
f:
	b = i
	goto a
V:
	dC = *(*int32)(unsafe.Add(a, uint32(R)))
	if dC != 0 {
		bi = dC
		goto ad
	}
	bh = Fn2460(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = bh
	if bh != 0 {
		bi = bh
		goto ad
	}
	dP = -1
a9:
	if dP < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20150632
	goto f
aU:
	e3 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, e3, 16788408)
	a = m.M
	goto f
aX:
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	if do != 0 {
		ba = do
		goto ae
	}
	a9 = Fn2460(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	if a9 != 0 {
		ba = a9
		goto ae
	}
	dB = -1
ba:
	if dB < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20150616
	goto f
aW:
	e8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if uint32(e8) <= uint32(am) {
		goto bb
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	an = *(*int32)(unsafe.Add(a, uint32(e9+am<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < di {
		dj = an
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = di + 1
	I = an
	goto W
af:
	I = dj
	goto W
bb:
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4111(m, fb, 20275600)
	a = m.M
	dj = fa
	goto af
ae:
	bb = -1
	dp = 0
	p = Fn3363(m, ba, dp)
	a = m.M
	if p == dp {
		z = bb
		goto h
	}
	dq = 0
	ac = Fn2068(m, 20498648, p, dq, dq)
	a = m.M
	if ac != 0 {
		goto bc
	}
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dr {
		z = bb
		goto h
	}
	bc = -1
	ds = dr + bc
	*(*int32)(unsafe.Add(a, uint32(p))) = ds
	if ds == 0 {
		bf = p
		bg = bc
		goto y
	}
	z = bc
h:
	dB = z
	goto ba
y:
	Fn2144(m, bf)
	a = m.M
	z = bg
	goto h
bc:
	ad = Fn3363(m, d, ac)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dt {
		goto ag
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = du
	if du != 0 {
		goto ag
	}
	Fn2144(m, ac)
	a = m.M
ag:
	if ad != 0 {
		goto bd
	}
	dv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dv {
		z = bb
		goto h
	}
	bd = -1
	dw = dv + bd
	*(*int32)(unsafe.Add(a, uint32(p))) = dw
	if dw == 0 {
		bf = p
		bg = bd
		goto y
	}
	z = bd
	goto h
bd:
	be = Fn2469(m, ba, ad)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dx {
		goto ah
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dy
	if dy != 0 {
		goto ah
	}
	Fn2144(m, p)
	a = m.M
ah:
	dz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dz {
		z = be
		goto h
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dA
	if dA != 0 {
		z = be
		goto h
	}
	bf = ad
	bg = be
	goto y
ad:
	bj = -1
	dD = 0
	q = Fn3363(m, bi, dD)
	a = m.M
	if q == dD {
		A = bj
		goto i
	}
	dE = 0
	ae = Fn2068(m, 20498648, q, dE, dE)
	a = m.M
	if ae != 0 {
		goto be
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		A = bj
		goto i
	}
	bk = -1
	dG = dF + bk
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG == 0 {
		bn = q
		bo = bk
		goto z
	}
	A = bk
i:
	dP = A
	goto a9
z:
	Fn2144(m, bn)
	a = m.M
	A = bo
	goto i
be:
	af = Fn3363(m, d, ae)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dH {
		goto ai
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dI
	if dI != 0 {
		goto ai
	}
	Fn2144(m, ae)
	a = m.M
ai:
	if af != 0 {
		goto bf
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dJ {
		A = bj
		goto i
	}
	bl = -1
	dK = dJ + bl
	*(*int32)(unsafe.Add(a, uint32(q))) = dK
	if dK == 0 {
		bn = q
		bo = bl
		goto z
	}
	A = bl
	goto i
bf:
	bm = Fn2469(m, bi, af)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dL {
		goto aj
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dM
	if dM != 0 {
		goto aj
	}
	Fn2144(m, q)
	a = m.M
aj:
	dN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dN {
		A = bm
		goto i
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dO
	if dO != 0 {
		A = bm
		goto i
	}
	bn = af
	bo = bm
	goto z
}
func Fn8036(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ex, h, ey, ez, f, aH, bp, y, bq, br, bs, eA, bt, bu, bv, bw int32
	var bx, by, bz, z, c, bA, eB, bB, Y, bC, bD, eC, Z, aa, eD, eE int32
	var bE, g, bF, bG, bH, bI, bJ, aI, bK, eF, bL, eG, b, bM, eH, bN int32
	var ab, bO, bP, bQ, bR, eI, i, bS, eJ, aJ, eK, eL, eM, aK, bT, bU int32
	var eN, A, aL, bV, bW, ac, bX, eO, bY, ad, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, B, eP, e, b7, b8, aM, b9, ca, cb, d, cc, eQ, cd, ae int32
	var ce, cf, eR, cg, eS, ch, af, ci, cj, ck, cl, cm, cn, eT, eU, ag int32
	var eV, aN, eW, co, cp, cq, j, eX, aO, cr, cs, C, D, eY, ct, cu int32
	var cv, eZ, e0, ah, e1, aP, e2, cw, cx, cy, k, e3, aQ, cz, cA, E int32
	var e4, e5, ai, e6, aR, e7, cB, cC, cD, l, e8, aS, cE, cF, F, e9 int32
	var fa, aj, fb, aT, fc, cG, cH, cI, n, fd, aU, cJ, cK, G, fe, ff int32
	var ak, fg, aV, fh, cL, cM, cN, o, fi, aW, cO, cP, H, fj, fk, al int32
	var fl, aX, fm, cQ, cR, cS, p, fn, aY, cT, cU, I, fo, cV, cW, cX int32
	var fp, cY, cZ, J, fq, c0, c1, c2, K, fr, c3, c4, c5, fs, c6, c7 int32
	var c8, ft, c9, da, db, dc, fu, dd, de, df, fv, am, dg, an, fw, L int32
	var fx, aZ, dh, di, ao, dj, fy, ap, dk, aq, fz, N, fA, a0, dl, dm int32
	var ar, dn, fB, as, do, at, fC, O, fD, a1, dp, dq, au, dr, fE, av int32
	var ds, dt, aw, fF, P, fG, a2, du, dv, Q, fH, fI, fJ, q, dw, fK int32
	var a3, fL, fM, fN, a4, dx, dy, fO, R, a5, dz, dA, ax, fP, fQ, r int32
	var dB, fR, a6, fS, fT, fU, a7, dC, dD, fV, S, a8, dE, dF, ay, dG int32
	var dH, fW, dI, dJ, a9, fX, dK, dL, dM, s, fY, dN, dO, dP, fZ, f0 int32
	var f1, az, t, T, f2, f3, dQ, dR, dS, f4, ba, aA, U, f5, f6, dT int32
	var dU, aB, f7, f8, aC, f9, bb, ga, dV, dW, dX, u, gb, bc, dY, dZ int32
	var V, gc, gd, v, d0, ge, bd, gf, gg, gh, be, d1, d2, gi, W, bf int32
	var d3, d4, aD, gj, d5, d6, w, d7, gk, gl, d8, gm, d9, gn, gp, gq int32
	var aE, gr, x, ea, gs, bg, gt, gu, gv, bh, eb, ec, gw, X, bi, ed int32
	var ee, aF, ef, eg, eh, ei, bj, gx, ej, bk, aG, ek, el, em, en, bl int32
	var gy, eo, bm, ep, eq, gz, bn, gA, er, bo, es, et, eu, ev int32
	var gB, gC, ew int64
	_ = fH
	ex = m.G0
	h = ex - 16
	m.G0 = h
	Fn4677(m, h, l1)
	a = m.M
	if l2 == 0 {
		goto at
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)))
	if ey == 0 {
		goto au
	}
at:
	gB = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gC
b:
	m.G0 = h + 16
	return
au:
	ez = *(*int32)(unsafe.Add(a, _consts[0]))
	if ez == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16986693
		*(*int64)(unsafe.Add(a, uint32(l0))) = 1
		goto b
	}
	f = Fn1776(m)
	a = m.M
	if f == 0 {
		goto H
	}
	aH = 17280688
	bp = 16786657
av:
	y = Fn4473(m, l1, aH, 0)
	a = m.M
	if y != 0 {
		goto aw
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		z = bq
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs == 0 {
		goto I
	}
	z = bq
d:
	c = z
ax:
	if c != 0 {
		goto ay
	}
	bA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = eB + 88
	Y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA
	if Y == bA {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bD
	if bD != 0 {
		goto l
	}
	Fn2144(m, Y)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
ay:
	eC = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[64])))
	if aa == eC {
		goto az
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[64]))) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[65]))) = eE + -1
	Fn2197(m, aa)
	a = m.M
	g = aa
aA:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[5]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+3836)))
	bI = bH + 4
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aI = g + -8
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aI
	bK = g + -4
	eF = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ | eF&3
	*(*int32)(unsafe.Add(a, uint32(g+28))) = bF
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bF
	bL = bG + 3824
	eG = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = eG + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bH
	*(*int32)(unsafe.Add(a, uint32(bI))) = aI
	b = g
aB:
	if b != 0 {
		goto aC
	}
	bM = 0
	eH = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = eH + 88
	ab = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM
	if ab == bM {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto m
	}
	Fn2144(m, ab)
	a = m.M
m:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto J
	}
	Fn2144(m, c)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
H:
	z = 0
	goto d
aD:
	c = f
	goto ax
aE:
	by = aH + 36
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if bz != 0 {
		aH = by
		bp = bz
		goto av
	}
	goto aD
I:
	Fn2144(m, f)
	a = m.M
	goto H
aw:
	eA = Fn1870(m, f, bp, y)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto K
	}
	Fn2144(m, y)
	a = m.M
K:
	if -1 < eA {
		goto aE
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		z = bv
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bx
	if bx != 0 {
		z = bv
		goto d
	}
	goto I
aC:
	eI = m.G0
	i = eI - 16
	m.G0 = i
	bS = Fn3052(m, 16905246)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bS
	if bS != 0 {
		goto aF
	}
	ac = -1
n:
	m.G0 = i + 16
	if -1 < ac {
		goto aG
	}
	bX = 0
	eO = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = eO + 88
	ad = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX
	if ad == bX {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bZ {
		goto o
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b0
	if b0 != 0 {
		goto o
	}
	Fn2144(m, ad)
	a = m.M
o:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto L
	}
	Fn2144(m, c)
	a = m.M
L:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	if b4 != 0 {
		goto M
	}
	Fn2144(m, b)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
az:
	bE = Fn4220(m, 20190240)
	a = m.M
	if bE != 0 {
		g = bE
		goto aA
	}
	Fn1777(m, 20193444)
	a = m.M
	b = 0
	goto aB
aG:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b5 {
		goto N
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	if b6 != 0 {
		goto N
	}
	Fn2144(m, c)
	a = m.M
N:
	B = 0
	eP = m.G0
	e = eP - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19072592
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 19088394
	b7 = Fn1558(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = b7
	if b7 == B {
		d = B
		goto O
	}
	b8 = Fn4621(m, e+12)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ca
	if ca != 0 {
		goto P
	}
	Fn2144(m, aM)
	a = m.M
P:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if cb == 0 {
		d = b8
		goto O
	}
	Fn2365(m, cb)
	a = m.M
	d = b8
O:
	m.G0 = e + 48
	if d != 0 {
		goto aH
	}
	cc = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[0]))
	cd = eQ + 88
	ae = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cc
	if ae == cc {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf
	if cf != 0 {
		goto c
	}
	Fn2144(m, ae)
	a = m.M
c:
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cn
	if cn != 0 {
		goto Q
	}
	Fn2144(m, b)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16783088
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
aF:
	eJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn3054(m, eJ, i+12)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if eK&32 != 0 {
		goto aI
	}
	if aJ == 20193232 {
		goto aJ
	}
	eL = Fn2627(m, aJ, 20193232)
	a = m.M
	if eL == 0 {
		goto aK
	}
aJ:
	eM = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, eM, 16792923)
	a = m.M
	A = -1
R:
	aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bV {
		ac = A
		goto n
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bW
	if bW != 0 {
		ac = A
		goto n
	}
	Fn2144(m, aL)
	a = m.M
	ac = A
	goto n
aI:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bT + 1
aL:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bU + 1
aM:
	eN = Fn1792(m, b, aK, c)
	a = m.M
	A = eN
	goto R
aK:
	Fn4147(m, 16960634, 2799)
	a = m.M
	A = -1
	goto R
aN:
	eT = 16785019
	eU = m.G0
	ag = eU - 16
	m.G0 = ag
	eV = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if eV == 0 {
		goto aO
	}
	aN = Fn5225(m, eT, ag+12)
	a = m.M
	if aN != 0 {
		goto aP
	}
	C = 0
e:
	m.G0 = ag + 16
	if C == 0 {
		goto a
	}
	D = Fn1648(m, 0)
	a = m.M
	if D != 0 {
		goto aQ
	}
	cv = 0
aR:
	if cv == 0 {
		goto a
	}
	eZ = 16895151
	e0 = m.G0
	ah = e0 - 16
	m.G0 = ah
	e1 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if e1 == 0 {
		goto aS
	}
	aP = Fn5225(m, eZ, ah+12)
	a = m.M
	if aP != 0 {
		goto aT
	}
	E = 0
f:
	m.G0 = ah + 16
	if E == 0 {
		goto a
	}
	e4 = 16895151
	e5 = m.G0
	ai = e5 - 16
	m.G0 = ai
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if e6 == 0 {
		goto aU
	}
	aR = Fn5225(m, e4, ai+12)
	a = m.M
	if aR != 0 {
		goto aV
	}
	F = 0
g:
	m.G0 = ai + 16
	if F == 0 {
		goto a
	}
	e9 = 17063712
	fa = m.G0
	aj = fa - 16
	m.G0 = aj
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if fb == 0 {
		goto aW
	}
	aT = Fn5225(m, e9, aj+12)
	a = m.M
	if aT != 0 {
		goto aX
	}
	G = 0
h:
	m.G0 = aj + 16
	if G == 0 {
		goto a
	}
	fe = 17019297
	ff = m.G0
	ak = ff - 16
	m.G0 = ak
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if fg == 0 {
		goto aY
	}
	aV = Fn5225(m, fe, ak+12)
	a = m.M
	if aV != 0 {
		goto aZ
	}
	H = 0
i:
	m.G0 = ak + 16
	if H == 0 {
		goto a
	}
	fj = 16961839
	fk = m.G0
	al = fk - 16
	m.G0 = al
	fl = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if fl == 0 {
		goto a0
	}
	aX = Fn5225(m, fj, al+12)
	a = m.M
	if aX != 0 {
		goto a1
	}
	I = 0
j:
	m.G0 = al + 16
	if I == 0 {
		goto a
	}
	fo = m.G0
	cV = fo - 16
	m.G0 = cV
	cW = 20198636
	cX = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < cX {
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = cX + 1
a2:
	fp = Fn1870(m, b, 16971101, cW)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < cY {
		goto S
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, _consts[58])) = cZ
	if cZ != 0 {
		goto S
	}
	Fn2144(m, cW)
	a = m.M
S:
	m.G0 = cV + 16
	if base.B2i32(fp == 0) == 0 {
		goto a
	}
	J = Fn1648(m, 3)
	a = m.M
	if J != 0 {
		goto a3
	}
	c2 = 0
a4:
	if c2 == 0 {
		goto a
	}
	K = Fn1648(m, 15)
	a = m.M
	if K != 0 {
		goto a5
	}
	c5 = 0
a6:
	if c5 == 0 {
		goto a
	}
	fs = m.G0
	c6 = fs - 16
	m.G0 = c6
	c7 = 20198636
	c8 = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < c8 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = c8 + 1
a7:
	ft = Fn1870(m, b, 16979387, c7)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < c9 {
		goto T
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, _consts[58])) = da
	if da != 0 {
		goto T
	}
	Fn2144(m, c7)
	a = m.M
T:
	m.G0 = c6 + 16
	if base.B2i32(ft == 0) == 0 {
		goto a
	}
	db = 20198636
	dc = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < dc {
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = dc + 1
a8:
	fu = Fn1870(m, b, 16968968, db)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < dd {
		goto U
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, _consts[58])) = de
	if de != 0 {
		goto U
	}
	Fn2144(m, db)
	a = m.M
U:
	if base.B2i32(fu == 0) == 0 {
		goto a
	}
	df = 16987877
	fv = m.G0
	am = fv - 16
	m.G0 = am
	dg = Fn12453(m, 16987881)
	a = m.M
	if dg == 0 {
		goto V
	}
	an = Fn5225(m, dg, am+12)
	a = m.M
	if an == 0 {
		goto V
	}
	fw = *(*int32)(unsafe.Add(a, uint32(am)+12))
	L = Fn3047(m, an, fw)
	a = m.M
	if L != 0 {
		goto a9
	}
	Fn4127(m)
	a = m.M
	Fn2361(m, an)
	a = m.M
V:
	fx = Fn1870(m, b, df, 20198636)
	a = m.M
	ao = fx
p:
	m.G0 = am + 16
	if base.B2i32(ao == 0) == 0 {
		goto a
	}
	dj = 16990708
	fy = m.G0
	ap = fy - 16
	m.G0 = ap
	dk = Fn12453(m, 16990712)
	a = m.M
	if dk == 0 {
		goto W
	}
	aq = Fn5225(m, dk, ap+12)
	a = m.M
	if aq == 0 {
		goto W
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	N = Fn3047(m, aq, fz)
	a = m.M
	if N != 0 {
		goto ba
	}
	Fn4127(m)
	a = m.M
	Fn2361(m, aq)
	a = m.M
W:
	fA = Fn1870(m, b, dj, 20198636)
	a = m.M
	ar = fA
q:
	m.G0 = ap + 16
	if base.B2i32(ar == 0) == 0 {
		goto a
	}
	dn = 16991063
	fB = m.G0
	as = fB - 16
	m.G0 = as
	do = Fn12453(m, 16991067)
	a = m.M
	if do == 0 {
		goto X
	}
	at = Fn5225(m, do, as+12)
	a = m.M
	if at == 0 {
		goto X
	}
	fC = *(*int32)(unsafe.Add(a, uint32(as)+12))
	O = Fn3047(m, at, fC)
	a = m.M
	if O != 0 {
		goto bb
	}
	Fn4127(m)
	a = m.M
	Fn2361(m, at)
	a = m.M
X:
	fD = Fn1870(m, b, dn, 20198636)
	a = m.M
	au = fD
r:
	m.G0 = as + 16
	if base.B2i32(au == 0) == 0 {
		goto a
	}
	dr = 16966966
	fE = m.G0
	av = fE - 16
	m.G0 = av
	ds = 16966970
	dt = Fn12453(m, ds)
	a = m.M
	if dt == 0 {
		goto Y
	}
	aw = Fn5225(m, dt, av+12)
	a = m.M
	if aw == 0 {
		goto Y
	}
	fF = *(*int32)(unsafe.Add(a, uint32(av)+12))
	P = Fn3047(m, aw, fF)
	a = m.M
	if P != 0 {
		goto bc
	}
	Fn4127(m)
	a = m.M
	Fn2361(m, aw)
	a = m.M
Y:
	fG = Fn1870(m, b, dr, 20198636)
	a = m.M
	Q = fG
s:
	if Q != 0 {
		goto bd
	}
	fH = Fn12457(m, ds)
	a = m.M
bd:
	m.G0 = av + 16
	if base.B2i32(Q == 0) == 0 {
		goto a
	}
	fI = 20198636
	fJ = m.G0
	q = fJ - 16
	m.G0 = q
	dw = Fn3052(m, 16926684)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = dw
	if dw != 0 {
		goto be
	}
	ax = -1
t:
	m.G0 = q + 16
	if ax != 0 {
		goto a
	}
	fP = 20198636
	fQ = m.G0
	r = fQ - 16
	m.G0 = r
	dB = Fn3052(m, 16782736)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dB
	if dB != 0 {
		goto bf
	}
	ay = -1
u:
	m.G0 = r + 16
	if ay != 0 {
		goto a
	}
	dG = 20198636
	dH = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < dH {
		goto bg
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = dH + 1
bg:
	fW = Fn1870(m, b, 16864694, dG)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < dI {
		goto Z
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, _consts[58])) = dJ
	if dJ != 0 {
		goto Z
	}
	Fn2144(m, dG)
	a = m.M
Z:
	if base.B2i32(fW == 0) == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[71]))
	if a9 == 0 {
		goto aa
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if fX == 0 {
		goto aa
	}
	dK = Fn3047(m, a9, -1)
	a = m.M
	if dK != 0 {
		s = dK
		goto v
	}
	dP = 0
bh:
	if dP == 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l1+212)))
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[72]))
	if f1 == f0 {
		goto bi
	}
	az = 20503664
bj:
	t = 0
	T = Fn2068(m, az, t, t, t)
	a = m.M
	if T == t {
		aB = t
		goto w
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(az)))
	f3 = Fn1870(m, b, f2, T)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dQ {
		goto ab
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dR
	if dR != 0 {
		goto ab
	}
	Fn2144(m, T)
	a = m.M
ab:
	if f3 <= -1 {
		aB = t
		goto w
	}
	dS = az + 16
	f4 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if f4 != 0 {
		az = dS
		goto bj
	}
bi:
	if fZ != 0 {
		goto bk
	}
	ba = 20503872
bl:
	aA = 0
	U = Fn2068(m, ba, aA, aA, aA)
	a = m.M
	if U == aA {
		aB = 0
		goto w
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	f6 = Fn1870(m, b, f5, U)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		goto ac
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		goto ac
	}
	Fn2144(m, U)
	a = m.M
ac:
	aB = int32(uint32(f6^-1) >> 31)
w:
	if aB == 0 {
		goto a
	}
	f7 = 17063712
	f8 = m.G0
	aC = f8 - 16
	m.G0 = aC
	f9 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if f9 == 0 {
		goto bm
	}
	bb = Fn5225(m, f7, aC+12)
	a = m.M
	if bb != 0 {
		goto bn
	}
	V = 0
k:
	m.G0 = aC + 16
	if V == 0 {
		goto a
	}
	gc = 20198636
	gd = m.G0
	v = gd - 16
	m.G0 = v
	d0 = Fn3052(m, 16905395)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d0
	if d0 != 0 {
		goto bo
	}
	aD = -1
x:
	m.G0 = v + 16
	if aD < 0 {
		goto a
	}
	gj = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[0]))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+56)))
	if d6 == gj {
		goto bp
	}
	w = d6
bq:
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(w+38))))
	if 2 < d7 {
		goto br
	}
	if d7 == 1 {
		goto ad
	}
	gk = *(*int32)(unsafe.Add(a, uint32(w+28)))
	gl = *(*int32)(unsafe.Add(a, uint32(w)))
	d8 = gl & -2
	gm = *(*int32)(unsafe.Add(a, uint32(d8+120)))
	if uint32(d8+gm<<1+128) <= uint32(gk) {
		goto ad
	}
br:
	d9 = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if d9 != 0 {
		w = d9
		goto bq
	}
bp:
	gn = *(*int32)(unsafe.Add(a, uint32(d5+8)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+3844)))
	aE = gp
bs:
	gr = m.G0
	x = gr - 16
	m.G0 = x
	ea = Fn3052(m, 16964884)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ea
	if ea != 0 {
		goto bt
	}
	aF = -1
y:
	m.G0 = x + 16
	if -1 < aF {
		goto bu
	}
a:
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ef {
		goto ae
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eg
	if eg != 0 {
		goto ae
	}
	Fn2144(m, d)
	a = m.M
ae:
	eh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eh {
		goto af
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ei
	if ei != 0 {
		goto af
	}
	Fn2144(m, b)
	a = m.M
af:
	bj = 0
	gx = m.G0
	ej = 16
	bk = gx - ej
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bj
	Fn4120(m, 16899035, bj, bj)
	a = m.M
	m.G0 = bk + ej
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16840355
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
aH:
	eR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if eR == 20157512 {
		goto aN
	}
	cg = 0
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = eS + 88
	af = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cg
	if af == cg {
		goto z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ci {
		goto z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cj
	if cj != 0 {
		goto z
	}
	Fn2144(m, af)
	a = m.M
z:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
bu:
	aG = Fn3726(m, d, b, b)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto ag
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = el
	if el != 0 {
		goto ag
	}
	Fn2144(m, d)
	a = m.M
ag:
	if aG != 0 {
		goto bv
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < em {
		goto ah
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = en
	if en != 0 {
		goto ah
	}
	Fn2144(m, b)
	a = m.M
ah:
	bl = 0
	gy = m.G0
	eo = 16
	bm = gy - eo
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = bl
	Fn4120(m, 16899077, bl, bl)
	a = m.M
	m.G0 = bm + eo
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16899274
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
A:
	eX = Fn1870(m, b, 16921776, j)
	a = m.M
	aO = base.B2i32(eX == 0)
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cr {
		C = aO
		goto e
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cs
	if cs != 0 {
		C = aO
		goto e
	}
	Fn2144(m, j)
	a = m.M
	C = aO
	goto e
aO:
	cp = 20198636
	cq = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < cq {
		j = cp
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = cq + 1
	j = cp
	goto A
aP:
	eW = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	co = Fn3047(m, aN, eW)
	a = m.M
	Fn2361(m, aN)
	a = m.M
	if co != 0 {
		j = co
		goto A
	}
	C = 0
	goto e
aQ:
	eY = Fn1870(m, b, 16987122, D)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto ai
	}
	Fn2144(m, D)
	a = m.M
ai:
	cv = base.B2i32(eY == 0)
	goto aR
B:
	e3 = Fn1870(m, b, 16969072, k)
	a = m.M
	aQ = base.B2i32(e3 == 0)
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		E = aQ
		goto f
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		E = aQ
		goto f
	}
	Fn2144(m, k)
	a = m.M
	E = aQ
	goto f
aS:
	cx = 20198636
	cy = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < cy {
		k = cx
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = cy + 1
	k = cx
	goto B
aT:
	e2 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	cw = Fn3047(m, aP, e2)
	a = m.M
	Fn2361(m, aP)
	a = m.M
	if cw != 0 {
		k = cw
		goto B
	}
	E = 0
	goto f
C:
	e8 = Fn1870(m, b, 16969033, l)
	a = m.M
	aS = base.B2i32(e8 == 0)
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cE {
		F = aS
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cF
	if cF != 0 {
		F = aS
		goto g
	}
	Fn2144(m, l)
	a = m.M
	F = aS
	goto g
aU:
	cC = 20198636
	cD = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < cD {
		l = cC
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = cD + 1
	l = cC
	goto C
aV:
	e7 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	cB = Fn3047(m, aR, e7)
	a = m.M
	Fn2361(m, aR)
	a = m.M
	if cB != 0 {
		l = cB
		goto C
	}
	F = 0
	goto g
D:
	fd = Fn1870(m, b, 16987914, n)
	a = m.M
	aU = base.B2i32(fd == 0)
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		G = aU
		goto h
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		G = aU
		goto h
	}
	Fn2144(m, n)
	a = m.M
	G = aU
	goto h
aW:
	cH = 20198636
	cI = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < cI {
		n = cH
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = cI + 1
	n = cH
	goto D
aX:
	fc = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	cG = Fn3047(m, aT, fc)
	a = m.M
	Fn2361(m, aT)
	a = m.M
	if cG != 0 {
		n = cG
		goto D
	}
	G = 0
	goto h
E:
	fi = Fn1870(m, b, 16987894, o)
	a = m.M
	aW = base.B2i32(fi == 0)
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cO {
		H = aW
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cP
	if cP != 0 {
		H = aW
		goto i
	}
	Fn2144(m, o)
	a = m.M
	H = aW
	goto i
aY:
	cM = 20198636
	cN = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < cN {
		o = cM
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = cN + 1
	o = cM
	goto E
aZ:
	fh = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	cL = Fn3047(m, aV, fh)
	a = m.M
	Fn2361(m, aV)
	a = m.M
	if cL != 0 {
		o = cL
		goto E
	}
	H = 0
	goto i
F:
	fn = Fn1870(m, b, 16979323, p)
	a = m.M
	aY = base.B2i32(fn == 0)
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		I = aY
		goto j
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		I = aY
		goto j
	}
	Fn2144(m, p)
	a = m.M
	I = aY
	goto j
a0:
	cR = 20198636
	cS = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < cS {
		p = cR
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = cS + 1
	p = cR
	goto F
a1:
	fm = *(*int32)(unsafe.Add(a, uint32(al)+12))
	cQ = Fn3047(m, aX, fm)
	a = m.M
	Fn2361(m, aX)
	a = m.M
	if cQ != 0 {
		p = cQ
		goto F
	}
	I = 0
	goto j
a3:
	fq = Fn1870(m, b, 16979258, J)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto aj
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto aj
	}
	Fn2144(m, J)
	a = m.M
aj:
	c2 = base.B2i32(fq == 0)
	goto a4
a5:
	fr = Fn1870(m, b, 16979223, K)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto ak
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto ak
	}
	Fn2144(m, K)
	a = m.M
ak:
	c5 = base.B2i32(fr == 0)
	goto a6
a9:
	Fn2361(m, an)
	a = m.M
	aZ = Fn1870(m, b, df, L)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dh {
		ao = aZ
		goto p
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = di
	if di != 0 {
		ao = aZ
		goto p
	}
	Fn2144(m, L)
	a = m.M
	ao = aZ
	goto p
ba:
	Fn2361(m, aq)
	a = m.M
	a0 = Fn1870(m, b, dj, N)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		ar = a0
		goto q
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if dm != 0 {
		ar = a0
		goto q
	}
	Fn2144(m, N)
	a = m.M
	ar = a0
	goto q
bb:
	Fn2361(m, at)
	a = m.M
	a1 = Fn1870(m, b, dn, O)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dp {
		au = a1
		goto r
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dq
	if dq != 0 {
		au = a1
		goto r
	}
	Fn2144(m, O)
	a = m.M
	au = a1
	goto r
bc:
	Fn2361(m, aw)
	a = m.M
	a2 = Fn1870(m, b, dr, P)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < du {
		Q = a2
		goto s
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dv
	if dv != 0 {
		Q = a2
		goto s
	}
	Fn2144(m, P)
	a = m.M
	Q = a2
	goto s
be:
	fK = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn3054(m, fK, q+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if fL&32 != 0 {
		goto bw
	}
	if a3 == 20193232 {
		goto bx
	}
	fM = Fn2627(m, a3, 20193232)
	a = m.M
	if fM == 0 {
		goto by
	}
bx:
	fN = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, fN, 16792923)
	a = m.M
	R = -1
al:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dz {
		ax = R
		goto t
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dA
	if dA != 0 {
		ax = R
		goto t
	}
	Fn2144(m, a5)
	a = m.M
	ax = R
	goto t
bw:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dx {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dx + 1
bz:
	dy = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < dy {
		goto bA
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = dy + 1
bA:
	fO = Fn1792(m, b, a4, fI)
	a = m.M
	R = fO
	goto al
by:
	Fn4147(m, 16960634, 2799)
	a = m.M
	R = -1
	goto al
bf:
	fR = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn3054(m, fR, r+12)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(a6+87))))
	if fS&32 != 0 {
		goto bB
	}
	if a6 == 20193232 {
		goto bC
	}
	fT = Fn2627(m, a6, 20193232)
	a = m.M
	if fT == 0 {
		goto bD
	}
bC:
	fU = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, fU, 16792923)
	a = m.M
	S = -1
am:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dE {
		ay = S
		goto u
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dF
	if dF != 0 {
		ay = S
		goto u
	}
	Fn2144(m, a8)
	a = m.M
	ay = S
	goto u
bB:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < dC {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = dC + 1
bE:
	dD = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < dD {
		goto bF
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = dD + 1
bF:
	fV = Fn1792(m, b, a7, fP)
	a = m.M
	S = fV
	goto am
bD:
	Fn4147(m, 16960634, 2799)
	a = m.M
	S = -1
	goto am
v:
	fY = Fn1870(m, b, 16899024, s)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dN {
		goto an
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dO
	if dO != 0 {
		goto an
	}
	Fn2144(m, s)
	a = m.M
an:
	dP = base.B2i32(fY == 0)
	goto bh
aa:
	dL = 20198636
	dM = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < dM {
		s = dL
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = dM + 1
	s = dL
	goto v
bk:
	ba = 20503856
	goto bl
G:
	gb = Fn1870(m, b, 16992814, u)
	a = m.M
	bc = base.B2i32(gb == 0)
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		V = bc
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		V = bc
		goto k
	}
	Fn2144(m, u)
	a = m.M
	V = bc
	goto k
bm:
	dW = 20198636
	dX = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < dX {
		u = dW
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = dX + 1
	u = dW
	goto G
bn:
	ga = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	dV = Fn3047(m, bb, ga)
	a = m.M
	Fn2361(m, bb)
	a = m.M
	if dV != 0 {
		u = dV
		goto G
	}
	V = 0
	goto k
bo:
	ge = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn3054(m, ge, v+12)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bd+87))))
	if gf&32 != 0 {
		goto bG
	}
	if bd == 20193232 {
		goto bH
	}
	gg = Fn2627(m, bd, 20193232)
	a = m.M
	if gg == 0 {
		goto bI
	}
bH:
	gh = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gh, 16792923)
	a = m.M
	W = -1
ao:
	bf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d3 {
		aD = W
		goto x
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d4
	if d4 != 0 {
		aD = W
		goto x
	}
	Fn2144(m, bf)
	a = m.M
	aD = W
	goto x
bG:
	be = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < d1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = d1 + 1
bJ:
	d2 = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < d2 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = d2 + 1
bK:
	gi = Fn1792(m, b, be, gc)
	a = m.M
	W = gi
	goto ao
bI:
	Fn4147(m, 16960634, 2799)
	a = m.M
	W = -1
	goto ao
ad:
	gq = *(*int32)(unsafe.Add(a, uint32(w+16)))
	aE = gq
	goto bs
bt:
	gs = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn3054(m, gs, x+12)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bg+87))))
	if gt&32 != 0 {
		goto bL
	}
	if bg == 20193232 {
		goto bM
	}
	gu = Fn2627(m, bg, 20193232)
	a = m.M
	if gu == 0 {
		goto bN
	}
bM:
	gv = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, gv, 16792923)
	a = m.M
	X = -1
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ed {
		aF = X
		goto y
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ee
	if ee != 0 {
		aF = X
		goto y
	}
	Fn2144(m, bi)
	a = m.M
	aF = X
	goto y
bL:
	bh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eb {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eb + 1
bO:
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ec {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ec + 1
bP:
	gw = Fn1792(m, b, bh, aE)
	a = m.M
	X = gw
	goto ap
bN:
	Fn4147(m, 16960634, 2799)
	a = m.M
	X = -1
	goto ap
bv:
	ep = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ep {
		goto aq
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eq
	if eq != 0 {
		goto aq
	}
	Fn2144(m, aG)
	a = m.M
aq:
	gz = Fn4475(m, l1, c)
	a = m.M
	if -1 < gz {
		goto bQ
	}
	bn = 0
	gA = m.G0
	er = 16
	bo = gA - er
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bn
	Fn4120(m, 16807667, bn, bn)
	a = m.M
	m.G0 = bo + er
	es = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < es {
		goto ar
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = et
	if et != 0 {
		goto ar
	}
	Fn2144(m, b)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16807637
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto b
bQ:
	eu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eu {
		goto as
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ev
	if ev != 0 {
		goto as
	}
	Fn2144(m, b)
	a = m.M
as:
	ew = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ew
	*(*int64)(unsafe.Add(a, uint32(l0))) = ew
	goto b
}
func Fn8088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, aS, t, E, v, f, F, q, e, aT, aU, aV, w, x, n, G int32
	var aW, H, aX, I, aY, J, aZ, K, a0, L, a1, N, a2, O, a3, o int32
	var P, u, y, p, a4, Q, a5, R, S, a6, T, U, a7, V, W, a8 int32
	var a9, ba, X, bb, bc, bd, be, Y, bf, bg, r, bh, z, Z, bi, aa int32
	var s, bj, ab, ac, bk, ad, bl, ae, bm, bn, bo, bp, af, bq, br, ag int32
	var ah, A, bs, ai, bt, j, b, aj, ak, al, bu, bv, am, bw, bx, an int32
	var ao, by, bz, bA, bB, ap, aq, ar, g, bC, bD, bE, bF, bG, bH, as int32
	var bI, bJ, bK, at, B, bL, au, bM, bN, k, c, av, aw, ax, bO, bP int32
	var ay, bQ, bR, az, aA, bS, bT, bU, bV, aB, aC, aD, h, bW, bX, bY int32
	var bZ, b0, b1, aE, b2, b3, b4, aF, b5, aG, C, b6, aH, b7, b8, l int32
	var d, aI, aJ, aK, b9, ca, aL, cb, cc, aM, aN, cd, ce, cf, cg, aO int32
	var aP, aQ, i, ch, ci, cj, ck, cl, cm, aR, cn, co, cp int32
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(D) < 259 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	v = D
	f = aS
j:
	if f == 0 {
		r = f
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = F + f
	e = int32(*(*uint8)(unsafe.Add(a, uint32(q+-1))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if e != aT {
		r = f
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if e != aU {
		r = f
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if e != aV {
		r = f
		goto b
	}
	w = F
	x = 2
k:
	n = w + f
	G = n + 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if e != aW {
		o = G
		goto a
	}
	H = n + 4
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if e != aX {
		o = H
		goto a
	}
	I = n + 5
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if e != aY {
		o = I
		goto a
	}
	J = n + 6
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if e != aZ {
		o = J
		goto a
	}
	K = n + 7
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if e != a0 {
		o = K
		goto a
	}
	L = n + 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if e != a1 {
		o = L
		goto a
	}
	N = n + 9
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if e != a2 {
		o = N
		goto a
	}
	O = w + 8
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n+10))))
	if e != a3 {
		goto l
	}
	if uint32(x) < 250 {
		w = O
		x = x + 8
		goto k
	}
l:
	o = O + f + 2
a:
	P = o - (q + 258) + 258
	if uint32(P) < uint32(v) {
		goto m
	}
	u = v
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = u
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	if uint32(u) < 3 {
		z = y
		Z = f
		goto d
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = y + p
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
	*(*uint8)(unsafe.Add(a, uint32(a4+y))) = uint8(p)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = Q + p
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+a5))) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = S + p
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
	T = u + -3
	*(*uint8)(unsafe.Add(a, uint32(S+a6))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = R
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(T&255)+uint32(_consts[75]))))
	V = 2
	W = l0 + 1176 + a7<<(uint(V)%32)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	a9 = a8 + p
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(a9)
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	X = l0 + 2440 + ba<<(uint(V)%32)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	bc = bb + p
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bd - U
	be = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Y = U + be
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = Y
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if bf != bg {
		goto c
	}
	ag = Y
o:
	ah = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if A < ah {
		ai = ah
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ai = bs + A
p:
	Fn8105(m, l0, ai, ag-A, 0)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bt
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(j)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	if aj != 16 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + al
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))))
	*(*uint8)(unsafe.Add(a, uint32(ak+bu))) = uint8(bv)
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am + al
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(am+bw))) = uint8(bx)
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = uint16(an)
	ap = an
r:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = ap
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(aq) < uint32(ar) {
		goto t
	}
	g = ar
u:
	if g == 0 {
		goto e
	}
	if g == 0 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, bC, bD, g)
v:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bE + g
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF + g
	bG = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bG + g
	bH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bH - g
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as - g
	if as != g {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bI
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	if bK != 0 {
		goto c
	}
	return 0
w:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = at
	if l1 != 4 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if B < 0 {
		au = at
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = bL + B
y:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn8105(m, l0, au, bM-B, 1)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bN
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(k)+28))
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	if av != 16 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw + ax
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))))
	*(*uint8)(unsafe.Add(a, uint32(aw+bO))) = uint8(bP)
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay + ax
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(ay+bQ))) = uint8(bR)
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = uint16(az)
	aB = az
A:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = aB
B:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(aC) < uint32(aD) {
		goto C
	}
	h = aD
D:
	if h == 0 {
		goto f
	}
	if h == 0 {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, bW, bX, h)
E:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bY + h
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bZ + h
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = b0 + h
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b1 - h
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aE - h
	if aE != h {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b2
f:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if b4 != 0 {
		goto F
	}
	aF = 2
G:
	return aF
d:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(bi+Z))))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = z + s
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(bj+z))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = ac + s
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
	*(*uint8)(unsafe.Add(a, uint32(ac+bk))) = uint8(ab)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73]))) = ad + s
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
	*(*uint8)(unsafe.Add(a, uint32(ad+bl))) = uint8(aa)
	ae = l0 + 148 + aa<<2
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	bn = bm + s
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bo + -1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	af = bp + s
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = af
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if bq != br {
		goto c
	}
	ag = af
	goto o
b:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	z = bh
	Z = r
	goto d
i:
	Fn8083(m, l0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1 != 0 {
		goto H
	}
	if !(259 <= uint32(t)) {
		return 0
	}
H:
	if t == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(t) < 3 {
		r = E
		goto b
	}
	v = t
	f = E
	goto j
m:
	u = P
	goto n
q:
	if aj < 8 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao + 1
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))))
	*(*uint8)(unsafe.Add(a, uint32(ao+by))) = uint8(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = uint16(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	ap = bB + -8
	goto r
t:
	g = aq
	goto u
x:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	if b5 == 0 {
		goto g
	}
	aG = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if C < aG {
		aH = aG
		goto I
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aH = b6 + C
I:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn8105(m, l0, aH, b7-C, 0)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = b8
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	if aI != 16 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ + aK
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[79]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+b9))) = uint8(ca)
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aL + aK
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(aL+cb))) = uint8(cc)
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[79]))) = uint16(aM)
	aO = aM
K:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))) = aO
L:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(aP) < uint32(aQ) {
		goto M
	}
	i = aQ
N:
	if i == 0 {
		goto h
	}
	if i == 0 {
		goto O
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, ch, ci, i)
O:
	cj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cj + i
	ck = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ck + i
	cl = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cl + i
	cm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cm - i
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aR - i
	if aR != i {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cn
h:
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+16))
	if cp != 0 {
		goto g
	}
	return 0
z:
	if av < 8 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA + 1
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))))
	*(*uint8)(unsafe.Add(a, uint32(aA+bS))) = uint8(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = uint16(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	aB = bV + -8
	goto A
C:
	h = aC
	goto D
F:
	aF = 3
	goto G
g:
	return 1
J:
	if aI < 8 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aN + 1
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[79]))))
	*(*uint8)(unsafe.Add(a, uint32(aN+cd))) = uint8(ce)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[79]))) = uint16(cf)
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	aO = cg + -8
	goto K
M:
	i = aP
	goto N
}
func Fn8108(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, n, J, K, L, o, b, p, q, r, d, N, O, e, j, P int32
	var aT, k, Q, aU, R, S, s, T, U, aV, V, aW, aX, W, aY, t int32
	var X, c, aZ, Y, Z, aa, u, ab, ac, a0, ad, a1, a2, ae, a3, v int32
	var l, af, a4, ag, w, x, ah, ai, a5, aj, a6, a7, ak, y, f, z int32
	var al, am, an, a8, ao, a9, ba, ap, bb, bc, aq, ar, A, B, as, at int32
	var bd, au, be, bf, av, C, g, D, aw, ax, ay, bg, az, bh, bi, aA int32
	var bj, bk, aB, E, F, aC, aD, bl, aE, bm, bn, aF, G, h, H, aG int32
	var aH, aI, bo, aJ, bp, bq, aK, br, bs, i, bt, aL, aM, aN, aO, aP int32
	var aQ, aR, aS int32
	_ = bt
	I = 0
	if l2 < I {
		goto c
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if n != 0 {
		goto d
	}
	J = 3
e:
	if n != 0 {
		goto f
	}
	K = 138
g:
	L = l0 + 2684
	o = I
	b = n
	p = J
	q = K
	r = -1
	d = 0
h:
	N = 1
	O = o + N
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1+O<<2)+2)))
	j = d + N
	if q <= j {
		goto b
	}
	if b != e {
		goto b
	}
	aP = p
	aQ = q
	aR = r
	aS = j
i:
	if o != l2 {
		o = O
		b = e
		p = aP
		q = aQ
		r = aR
		d = aS
		goto h
	}
c:
	return
d:
	J = 4
	goto e
f:
	K = 7
	goto g
b:
	if p <= j {
		goto j
	}
	P = L + b<<2
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	k = aT
	Q = j
k:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	S = int32(int64(aU) | int64(R<<(uint(k)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(S)
	s = int32(*(*uint16)(unsafe.Add(a, uint32(P)+2)))
	if k <= 16-s {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T + U
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(T+aV))) = uint8(S)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V + U
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(V+aW))) = uint8(aX)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	aY = int32(uint32(R) >> (uint(16-W) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(aY)
	t = s + W + -16
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78]))) = t
	X = Q + -1
	if X != 0 {
		k = t
		Q = X
		goto k
	}
n:
	if e != 0 {
		goto o
	}
	aN = 3
	aO = 138
p:
	aP = aN
	aQ = aO
	aR = b
	aS = 0
	goto i
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	if b == 0 {
		goto q
	}
	if b != r {
		goto r
	}
	l = c
	af = j
s:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	w = int32(int64(a4) | int64(ag<<(uint(l)%32)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if l <= 16-x {
		goto t
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(w)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ah + ai
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ah+a5))) = uint8(w)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj + ai
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(aj+a6))) = uint8(a7)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	y = int32(uint32(ag) >> (uint(16-ak) % 32))
	f = x + ak + -16
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78]))) = f
	z = af + 65533
	if f < 15 {
		goto v
	}
	al = int32(int64(y) | int64(z<<(uint(f)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(al)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am + an
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(am+a8))) = uint8(al)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ao + an
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(ao+a9))) = uint8(ba)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	bb = int32(uint32(z&65535) >> (uint(16-ap) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(bb)
	i = ap + -14
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78]))) = i
	goto n
l:
	t = k + s
	goto m
q:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))))
	if 9 < d {
		goto w
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2752)))
	A = int32(int64(aq) | int64(ar<<(uint(c)%32)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2754)))
	if c <= 16-B {
		goto x
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(A)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + at
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(as+bd))) = uint8(A)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + at
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(au+be))) = uint8(bf)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	C = int32(uint32(ar) >> (uint(16-av) % 32))
	g = B + av + -16
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78]))) = g
	D = d + 65534
	if g < 14 {
		goto z
	}
	aw = int32(int64(C) | int64(D<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax + ay
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ax+bg))) = uint8(aw)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az + ay
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(az+bh))) = uint8(bi)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	bj = int32(uint32(D&65535) >> (uint(16-aA) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(bj)
	i = aA + -13
	goto a
r:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))))
	Y = L + b<<2
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	aa = int32(int64(aZ) | int64(Z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(aa)
	u = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	if c <= 16-u {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ab + ac
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ab+a0))) = uint8(aa)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad + ac
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(ad+a1))) = uint8(a2)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	a3 = int32(uint32(Z) >> (uint(16-ae) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(a3)
	v = u + ae + -16
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78]))) = v
	l = v
	af = d
	goto s
A:
	v = c + u
	goto B
t:
	y = w
	f = l + x
	goto u
v:
	bc = int32(int64(y) | int64(z<<(uint(f)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(bc)
	i = f + 2
	goto a
w:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2756)))
	E = int32(int64(aq) | int64(aB<<(uint(c)%32)))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2758)))
	if c <= 16-F {
		goto C
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(E)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC + aD
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aC+bl))) = uint8(E)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE + aD
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(aE+bm))) = uint8(bn)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	G = int32(uint32(aB) >> (uint(16-aF) % 32))
	h = F + aF + -16
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78]))) = h
	H = d + 65526
	if h < 10 {
		goto E
	}
	aG = int32(int64(G) | int64(H<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + aI
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aH+bo))) = uint8(aG)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + aI
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+bp))) = uint8(bq)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	br = int32(uint32(H&65535) >> (uint(16-aK) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(br)
	i = aK + -9
	goto a
x:
	C = A
	g = c + B
	goto y
z:
	bk = int32(int64(C) | int64(D<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(bk)
	i = g + 3
	goto a
C:
	G = E
	h = c + F
	goto D
E:
	bs = int32(int64(G) | int64(H<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = uint16(bs)
	i = h + 7
	goto a
o:
	bt = base.B2i32(b == e)
	if b == e {
		goto F
	}
	aL = 7
G:
	if b == e {
		goto H
	}
	aM = 4
I:
	aN = aM
	aO = aL
	goto p
F:
	aL = 6
	goto G
H:
	aM = 3
	goto I
}
func Fn8225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aE, b, N, aF, c, w, x, O, P, y, aG, aH, aI, Q, R, aJ int32
	var aK, aL, S, T, aM, aN, aO, U, V, aP, aQ, aR, W, z, A, X int32
	var Y, B, aS, aT, aU, Z, aa, aV, aW, aX, ab, ac, aY, aZ, a0, ad int32
	var ae, a1, a2, a3, af, C, a4, f, E, ag, F, ah, ai, aj, ak, D int32
	var al, G, am, v, an, a5, g, ao, a6, k, H, ap, I, a7, h, aq int32
	var a8, l int32
	var n, ar, as, at, a9, ba, bb, bc, au, o, p, q, av, aw, ax, d int64
	var i, ay, J, r, az, K, s, t, bd, be, bf, bg, aA, aB, aC, j int64
	var aD, L, u, e, bh, bi, bj, bk int64
	aE = m.G0
	b = aE - 448
	m.G0 = b
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = n
	if 64 < uint32(l2) {
		N = 0
		aF = m.G0
		c = aF - 160
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+124)) = 1541459225
		ar = 2270897968188319884
		*(*int64)(unsafe.Add(a, uint32(c)+116)) = ar
		as = 5840696474933916986
		*(*int64)(unsafe.Add(a, uint32(c)+108)) = as
		at = 4354685563809803909
		*(*int64)(unsafe.Add(a, uint32(c)+100)) = at
		*(*int64)(unsafe.Add(a, uint32(c)+92)) = 7640891574408236313
		*(*int64)(unsafe.Add(a, uint32(c)+84)) = ar
		*(*int64)(unsafe.Add(a, uint32(c)+76)) = as
		*(*int64)(unsafe.Add(a, uint32(c)+68)) = at
		*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1795745351
		Fn8200(m, c, c+64, N, N, l2, l1)
		a = m.M
		a9 = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(c)+128)) = a9
		ba = *(*int64)(unsafe.Add(a, uint32(c)+72))
		*(*int64)(unsafe.Add(a, uint32(c)+136)) = ba
		bb = *(*int64)(unsafe.Add(a, uint32(c)+80))
		*(*int64)(unsafe.Add(a, uint32(c)+144)) = bb
		bc = *(*int64)(unsafe.Add(a, uint32(c)+88))
		*(*int64)(unsafe.Add(a, uint32(c)+152)) = bc
		base.MemoryCopy(m, b+384, c+128, int32(32))
		Fn8214(m, c+128, 32)
		a = m.M
		au = 64
		Fn8214(m, c, au)
		a = m.M
		Fn8214(m, c+64, au)
		a = m.M
		m.G0 = c + 160
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, b+384, l1, l2)
		}
	}
	o = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = o
	w = -64
	for {
		x = b + 320 + w
		O = 64
		P = x + O
		y = b + 384 + w
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(y+O))))
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
		aI = aG ^ aH
		*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aI)
		Q = 65
		R = x + Q
		aJ = int32(*(*uint8)(unsafe.Add(a, uint32(y+Q))))
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
		aL = aJ ^ aK
		*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aL)
		S = 66
		T = x + S
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(y+S))))
		aN = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
		aO = aM ^ aN
		*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aO)
		U = 67
		V = x + U
		aP = int32(*(*uint8)(unsafe.Add(a, uint32(y+U))))
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
		aR = aP ^ aQ
		*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aR)
		W = w + 4
		if W != 0 {
			w = W
			continue
		}
		break
		break
	}
	p = 6655295901103053916
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	z = -64
	for {
		A = b + 256 + z
		X = 64
		Y = A + X
		B = b + 384 + z
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(B+X))))
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
		aU = aS ^ aT
		*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aU)
		Z = 65
		aa = A + Z
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(B+Z))))
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
		aX = aV ^ aW
		*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aX)
		ab = 66
		ac = A + ab
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(B+ab))))
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
		a0 = aY ^ aZ
		*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(a0)
		ad = 67
		ae = A + ad
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(B+ad))))
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		a3 = a1 ^ a2
		*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a3)
		af = z + 4
		if af != 0 {
			z = af
			continue
		}
		break
		break
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(b+252))) = 1541459225
	av = 2270897968188319884
	*(*int64)(unsafe.Add(a, uint32(b+244))) = av
	aw = 5840696474933916986
	*(*int64)(unsafe.Add(a, uint32(b+236))) = aw
	ax = 4354685563809803909
	*(*int64)(unsafe.Add(a, uint32(b+228))) = ax
	*(*int64)(unsafe.Add(a, uint32(b+220))) = 7640891574408236313
	*(*int64)(unsafe.Add(a, uint32(b+212))) = av
	*(*int64)(unsafe.Add(a, uint32(b+204))) = aw
	*(*int64)(unsafe.Add(a, uint32(b+196))) = ax
	*(*int32)(unsafe.Add(a, uint32(b+192))) = 1795745351
	if l4 != 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
		E = b + 320
		ay = 0
		for {
			ag = 0
			J = ay + 64
			Fn8190(m, b+128, b+192, ag, ag, i+J&4294967232, E)
			a = m.M
			if base.I64_extend_i32_u(int32(1))<<6 != J {
				E = E + 64
				ay = J
				continue
			}
			break
			break
		}
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
		F = int32(uint32(l4) >> 6)
		ah = F + -1
		ai = 0
		aj = l4 & 63
		ak = base.B2i32(F != ai) & base.B2i32(aj == ai)
		if ak != 0 {
			D = ah
		} else {
			D = F
		}
		al = D << 6
		if D == 0 {
		} else {
			G = l3
			az = 0
			for {
				am = 0
				K = az + 64
				Fn8190(m, b+64, b+192, am, am, 64+K&4294967232, G)
				a = m.M
				if base.I64_extend_i32_u(D)<<6 != K {
					G = G + 64
					az = K
					continue
				}
				break
				break
			}
		}
		s = 0
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
		*(*int64)(unsafe.Add(a, uint32(b))) = s
		if ak != 0 {
			v = l4 - ah<<6
		} else {
			v = aj
		}
		an = 0
		a5 = m.G0
		g = a5 - 64
		m.G0 = g
		t = 0
		*(*int64)(unsafe.Add(a, uint32(g)+56)) = t
		*(*int64)(unsafe.Add(a, uint32(g)+48)) = t
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = t
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = t
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = t
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = t
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = t
		*(*int64)(unsafe.Add(a, uint32(g))) = t
		if v == an {
		} else {
			base.MemoryCopy(m, g, l3+al+v-v, v)
		}
		Fn8190(m, b, b+192, 1, an, base.I64_extend_i32_u(al)+64+base.I64_extend_i32_u(v), g)
		a = m.M
		Fn8214(m, g, 64)
		a = m.M
		m.G0 = g + 64
	} else {
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
		C = 64
		a4 = m.G0
		f = a4 - C
		m.G0 = f
		*(*int64)(unsafe.Add(a, uint32(f)+56)) = d
		*(*int64)(unsafe.Add(a, uint32(f)+48)) = d
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = d
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = d
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = d
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(f))) = d
		base.MemoryCopy(m, f, b+384-C, C)
		Fn8190(m, b+128, b+192, 1, 0, d+base.I64_extend_i32_u(C), f)
		a = m.M
		Fn8214(m, f, 64)
		a = m.M
		m.G0 = f + 64
	}
	ao = 32
	a6 = m.G0
	k = a6 - ao
	m.G0 = k
	bd = *(*int64)(unsafe.Add(a, uint32(b+192)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b+200)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b+208)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b+216)))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bg
	base.MemoryCopy(m, b+320, k, ao)
	Fn8214(m, k, 32)
	a = m.M
	m.G0 = k + 32
	*(*int32)(unsafe.Add(a, uint32(b+252))) = 1541459225
	aA = 2270897968188319884
	*(*int64)(unsafe.Add(a, uint32(b+244))) = aA
	aB = 5840696474933916986
	*(*int64)(unsafe.Add(a, uint32(b+236))) = aB
	aC = 4354685563809803909
	*(*int64)(unsafe.Add(a, uint32(b+228))) = aC
	*(*int64)(unsafe.Add(a, uint32(b+220))) = 7640891574408236313
	*(*int64)(unsafe.Add(a, uint32(b+212))) = aA
	*(*int64)(unsafe.Add(a, uint32(b+204))) = aB
	*(*int64)(unsafe.Add(a, uint32(b+196))) = aC
	*(*int32)(unsafe.Add(a, uint32(b+192))) = 1795745351
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	H = b + 256
	aD = 0
	for {
		ap = 0
		L = aD + 64
		Fn8190(m, b+128, b+192, ap, ap, j+L&4294967232, H)
		a = m.M
		if base.I64_extend_i32_u(int32(1))<<6 != L {
			H = H + 64
			aD = L
			continue
		}
		break
		break
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	I = 32
	a7 = m.G0
	h = a7 - 64
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(h))) = e
	base.MemoryCopy(m, h, b+352-I, I)
	Fn8190(m, b, b+192, 1, 0, 64+base.I64_extend_i32_u(I), h)
	a = m.M
	Fn8214(m, h, 64)
	a = m.M
	m.G0 = h + 64
	aq = 32
	a8 = m.G0
	l = a8 - aq
	m.G0 = l
	bh = *(*int64)(unsafe.Add(a, uint32(b+192)))
	*(*int64)(unsafe.Add(a, uint32(l))) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b+200)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b+208)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b+216)))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bk
	base.MemoryCopy(m, l0, l, aq)
	Fn8214(m, l, 32)
	a = m.M
	m.G0 = l + 32
	m.G0 = b + 448
	return
}
func Fn8496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var aC, O, f, g, p, q, n, X, aD, a4, a5, a6, B, C, r, j int32
	var e, h, s, k, a, aa, b, v, d, l, u, w, A, i, aE, a7 int32
	var aF, a8, aG, a9, aH, ba, x, aI, aJ, aK, y, H, bb, bc, aL, ab int32
	var aM, ac, L, o, N, J, aN, I, bd, be, bf, Y, Z, aO, aP, bg int32
	var bh, bi, aQ, aR, bj, bk, ad, bl, ae, af, ag, E, F, aS, aT, aU int32
	var aV, z, aW, D, ah, aX, ai, aj, P, aY, aZ, a0, t, G, bm, bn int32
	var bo, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, Q, R, S, T, U, K, V, W, bp, a1, a2, a3 int32
	aC = 0
	O = l0 + 72
	f = l1
	g = 1
	p = aC
	q = aC
a:
	n = f + 2
	X = f + 3
	aD = int32(*(*uint8)(unsafe.Add(c, uint32(X))))
	switch aD + -216 {
	case 0, 1, 2, 3:
		goto q
	case 4, 5, 6, 7:
		f = n
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto h
	case 39:
		goto v
	default:
	}
	if aD != 0 {
		goto h
	}
	a5 = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	a6 = int32(*(*uint8)(unsafe.Add(c, uint32(O+a5))))
	switch a6 + -3 {
	case 0:
		U = g
		K = p
		V = q
		W = n
		goto i
	default:
		f = n
		goto a
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto q
	case 6, 7:
		goto y
	case 8, 14:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	case 18:
		goto C
	case 19, 21, 26:
		goto h
	}
r:
	f = a3
	g = a1
	p = a
	q = a2
	goto a
i:
	if l2 <= K {
		f = W
		g = U
		p = K
		q = V
		goto a
	}
	bp = 0
	*(*uint8)(unsafe.Add(c, uint32(l3+K<<4+12))) = uint8(bp)
	f = W
	g = U
	p = K
	q = V
	goto a
g:
	f = Q + 4
	g = R
	p = S
	q = T
	goto a
b:
	j = f
	h = B
	k = g
	aa = p
	v = q
	l = n
	w = X
	i = C
	r = j
	e = h
	s = k
	a = aa
	b = v
	d = l
	u = w
	A = i
c:
	switch A {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8:
		goto L
	default:
	}
	if s != 2 {
		goto k
	}
	E = d
	F = b
d:
	aU = E
	aV = e
	z = F
	aW = 0
M:
	ah = aU
	ai = aV
	P = aW
	D = ah
	aX = ai
	aj = P
s:
	switch aj {
	case 0:
		goto N
	default:
	}
	if a < l2 {
		goto O
	}
P:
	ah = aX
	P = 0
	D = ah
	aj = P
	goto s
h:
	if g != 0 {
		f = n
		goto a
	}
	B = n
	C = 3
	goto b
x:
	if g != 0 {
		f = X
		goto a
	}
	B = X
	C = 1
	goto b
q:
	if g != 0 {
		Q = f
		R = g
		S = p
		T = q
		goto g
	}
	B = n
	C = 2
	goto b
v:
	a4 = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if 253 < uint32(a4) {
		f = n
		goto a
	}
	goto h
Q:
	B = n
	C = 7
	goto b
R:
	B = n
	C = 6
	goto b
B:
	B = n
	C = 5
	goto b
A:
	B = n
	C = 4
	goto b
z:
	B = n
	C = 9
	goto b
y:
	B = n
	C = 8
	goto b
w:
	B = n
	C = 0
	goto b
C:
	switch g + -1 {
	case 0:
		goto R
	case 1:
		goto Q
	default:
		f = n
		goto a
	}
l:
	j = aw
	h = ax
	k = ay
	v = az
	l = aA
	w = aB
	i = 0
	r = j
	e = h
	s = k
	b = v
	d = l
	u = w
	A = i
	goto c
m:
	j = aq
	h = ar
	k = as
	v = at
	l = au
	w = av
	i = 4
	r = j
	e = h
	s = k
	b = v
	d = l
	u = w
	A = i
	goto c
n:
	j = ak
	h = al
	k = am
	v = an
	l = ao
	w = ap
	i = 5
	r = j
	e = h
	s = k
	b = v
	d = l
	u = w
	A = i
	goto c
S:
	j = x
	h = y
	k = H
	l = y
	i = 8
	r = j
	e = h
	s = k
	d = l
	A = i
	goto c
t:
	j = d
	h = o
	k = aS
	l = aT
	w = J
	i = 2
	r = j
	e = h
	s = k
	d = l
	u = w
	A = i
	goto c
T:
	j = d
	h = o
	k = I
	l = o
	w = J
	i = 1
	r = j
	e = h
	s = k
	d = l
	u = w
	A = i
	goto c
k:
	return a
U:
	aU = r
	aV = d
	z = b
	aW = 1
	goto M
o:
	h = ae
	aa = af
	v = ag
	i = 6
	e = h
	a = aa
	b = v
	A = i
	goto c
L:
	switch s + -1 {
	case 0:
		ae = d
		af = a
		ag = b
		goto o
	case 1:
		goto U
	default:
		f = d
		g = s
		p = a
		q = b
		goto a
	}
K:
	if l2 <= a {
		E = e
		F = b
		goto d
	}
	aO = l3 + a<<4
	aP = aO + 12
	bg = int32(*(*uint8)(unsafe.Add(c, uint32(aP))))
	if bg == 0 {
		E = e
		F = b
		goto d
	}
	bh = *(*int32)(unsafe.Add(c, uint32(aO+4)))
	if e == bh {
		goto p
	}
	bi = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if bi != 32 {
		goto p
	}
	aQ = int32(*(*uint8)(unsafe.Add(c, uint32(r+5))))
	switch aQ + -220 {
	case 0, 1, 2, 3:
		ad = 8
		goto u
	case 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		E = e
		F = b
		goto d
	case 35:
		goto V
	default:
	}
	if aQ != 0 {
		E = e
		F = b
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(c, uint32(r+4))))
	if aR == 32 {
		goto p
	}
	bj = int32(*(*uint8)(unsafe.Add(c, uint32(O+aR))))
	ad = bj
u:
	if ad != b {
		E = e
		F = b
		goto d
	}
p:
	bl = 0
	*(*uint8)(unsafe.Add(c, uint32(aP))) = uint8(bl)
	E = e
	F = b
	goto d
W:
	f = y
	g = 0
	p = a
	q = b
	goto a
J:
	o = d + 2
	N = 0
	J = d + 3
	aN = int32(*(*uint8)(unsafe.Add(c, uint32(J))))
	switch aN + -216 {
	case 0, 1, 2, 3:
		aS = N
		aT = d
		goto t
	case 4, 5, 6, 7:
		f = o
		g = N
		p = a
		q = b
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		Y = N
		Z = d
		goto j
	case 39:
		goto X
	default:
	}
	if aN != 0 {
		Y = N
		Z = d
		goto j
	}
	I = 0
	bd = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	be = int32(*(*uint8)(unsafe.Add(c, uint32(O+bd))))
	switch be + -3 {
	case 0:
		U = I
		K = a
		V = b
		W = o
		goto i
	default:
		f = o
		g = I
		p = a
		q = b
		goto a
	case 2:
		aw = d
		ax = o
		ay = I
		az = b
		aA = o
		aB = J
		goto l
	case 3:
		goto T
	case 4:
		aS = I
		aT = o
		goto t
	case 8, 14:
		goto k
	case 9:
		aq = d
		ar = o
		as = I
		at = b
		au = o
		av = J
		goto m
	case 10:
		ak = d
		al = o
		am = I
		an = b
		ao = o
		ap = J
		goto n
	case 19, 21, 26:
		Y = I
		Z = o
		goto j
	}
Y:
	if l2 <= a {
		goto Z
	}
	*(*int32)(unsafe.Add(c, uint32(l3+a<<4+8))) = d
Z:
	ae = e
	af = a + 1
	ag = 13
	goto o
e:
	E = d
	F = L
	goto d
I:
	if s == 2 {
		goto aa
	}
	aM = 13
	if l2 <= a {
		L = aM
		goto e
	}
	ac = 4
	*(*int32)(unsafe.Add(c, uint32(l3+a<<(uint(ac)%32)+ac))) = r + ac
	L = aM
	goto e
H:
	if s == 2 {
		goto ab
	}
	aL = 12
	if l2 <= a {
		L = aL
		goto e
	}
	ab = 4
	*(*int32)(unsafe.Add(c, uint32(l3+a<<(uint(ab)%32)+ab))) = r + ab
	L = aL
	goto e
f:
	aI = 1
	aJ = x + 3
	aK = int32(*(*uint8)(unsafe.Add(c, uint32(aJ))))
	if uint32(aK+-216) < 4 {
		Q = x
		R = aI
		S = a
		T = b
		goto g
	}
	y = x + 2
	if aK != 0 {
		f = y
		g = aI
		p = a
		q = b
		goto a
	}
	H = 1
	bb = int32(*(*uint8)(unsafe.Add(c, uint32(y))))
	bc = int32(*(*uint8)(unsafe.Add(c, uint32(O+bb))))
	switch bc + -3 {
	case 0:
		U = H
		K = a
		V = b
		W = y
		goto i
	default:
		f = y
		g = H
		p = a
		q = b
		goto a
	case 2:
		aw = x
		ax = y
		ay = H
		az = b
		aA = y
		aB = u
		goto l
	case 3:
		a1 = H
		a2 = b
		a3 = aJ
		goto r
	case 4:
		Q = x
		R = H
		S = a
		T = b
		goto g
	case 6, 7:
		goto S
	case 8, 14:
		goto k
	case 9:
		aq = x
		ar = y
		as = H
		at = b
		au = y
		av = u
		goto m
	case 10:
		ak = x
		al = y
		am = H
		an = b
		ao = y
		ap = u
		goto n
	case 18:
		goto W
	}
G:
	if a < l2 {
		goto ac
	}
	x = e
	goto f
F:
	if l2 <= a {
		goto ad
	}
	aG = l3 + a<<4
	*(*int32)(unsafe.Add(c, uint32(aG))) = e
	a9 = 1
	*(*uint8)(unsafe.Add(c, uint32(aG+12))) = uint8(a9)
ad:
	x = r + 4
	goto f
E:
	if a < l2 {
		goto ae
	}
	x = u
	goto f
D:
	if s != 0 {
		f = d
		g = s
		p = a
		q = b
		goto a
	}
	if l2 <= a {
		goto af
	}
	aE = l3 + a<<4
	*(*int32)(unsafe.Add(c, uint32(aE))) = d
	a7 = 1
	*(*uint8)(unsafe.Add(c, uint32(aE+12))) = uint8(a7)
af:
	x = d
	goto f
ae:
	aF = l3 + a<<4
	*(*int32)(unsafe.Add(c, uint32(aF))) = d
	a8 = 1
	*(*uint8)(unsafe.Add(c, uint32(aF+12))) = uint8(a8)
	x = u
	goto f
ac:
	aH = l3 + a<<4
	*(*int32)(unsafe.Add(c, uint32(aH))) = e
	ba = 1
	*(*uint8)(unsafe.Add(c, uint32(aH+12))) = uint8(ba)
	x = e
	goto f
ab:
	if b != 12 {
		L = b
		goto e
	}
	if l2 <= a {
		goto ag
	}
	*(*int32)(unsafe.Add(c, uint32(l3+a<<4+8))) = d
ag:
	ae = e
	af = a + 1
	ag = 12
	goto o
aa:
	if b == 13 {
		goto Y
	}
	L = b
	goto e
j:
	j = d
	h = o
	k = Y
	l = Z
	w = J
	i = 3
	r = j
	e = h
	s = k
	d = l
	u = w
	A = i
	goto c
X:
	bf = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	if 253 < uint32(bf) {
		f = o
		g = N
		p = a
		q = b
		goto a
	}
	Y = N
	Z = d
	goto j
V:
	bk = int32(*(*uint8)(unsafe.Add(c, uint32(r+4))))
	if uint32(bk) < 254 {
		E = e
		F = b
		goto d
	}
	ad = 0
	goto u
ah:
	ai = t
	P = 1
	aX = ai
	aj = P
	goto s
ai:
	j = D
	h = t
	k = G
	v = z
	l = t
	i = 7
	r = j
	e = h
	s = k
	b = v
	d = l
	A = i
	goto c
aj:
	j = D
	h = t
	k = G
	v = z
	l = t
	i = 9
	r = j
	e = h
	s = k
	b = v
	d = l
	A = i
	goto c
N:
	aY = 2
	aZ = D + 3
	a0 = int32(*(*uint8)(unsafe.Add(c, uint32(aZ))))
	if uint32(a0+-216) < 4 {
		Q = D
		R = aY
		S = a
		T = z
		goto g
	}
	t = D + 2
	if a0 != 0 {
		f = t
		g = aY
		p = a
		q = z
		goto a
	}
	G = 2
	bm = int32(*(*uint8)(unsafe.Add(c, uint32(t))))
	bn = int32(*(*uint8)(unsafe.Add(c, uint32(O+bm))))
	switch bn + -3 {
	case 0:
		U = G
		K = a
		V = z
		W = t
		goto i
	default:
		f = t
		g = G
		p = a
		q = z
		goto a
	case 2:
		aw = D
		ax = t
		ay = G
		az = z
		aA = t
		aB = u
		goto l
	case 3:
		a1 = G
		a2 = z
		a3 = aZ
		goto r
	case 4:
		Q = D
		R = G
		S = a
		T = z
		goto g
	case 6, 7:
		goto ah
	case 8, 14:
		goto aj
	case 9:
		aq = D
		ar = t
		as = G
		at = z
		au = t
		av = u
		goto m
	case 10:
		ak = D
		al = t
		am = G
		an = z
		ao = t
		ap = u
		goto n
	case 18:
		goto ai
	}
O:
	bo = 0
	*(*uint8)(unsafe.Add(c, uint32(l3+a<<4+12))) = uint8(bo)
	goto P
}
func Fn8854(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aU, b, V, W, K, s, L, l, X, Y, Z, t, aa, ab, ac, N int32
	var aV, aW, aX, ad, aY, aZ, g, ae, af, a0, a1, a2, a3, ag, a4, h int32
	var ah, d, a5, a6, ai, u, a7, a8, a9, ba, i, aj, ak, bb, bc, bd int32
	var be, v, al, bf, am, c, bg, j, w, an, ao, ap, x, bh, y, bi int32
	var n, z, bj, bk, bl, o, aq, ar, as, at, A, au, av, B, aw, ax int32
	var ay, O, bm, C, P, Q, az, bn, k, bo, aA, D, aB, bp, bq, E int32
	var br, aC, aD, bs, aE, bt, e, R, p, S, T, aF, q, aG, aH, aI int32
	var aJ, U, bu, aK, bv, f int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int64
	var aL, bM, bN, bO, bP, bQ, aM, bR, bS, aN, aO int64
	var aP, bT, r, F, G, H, I, aQ, J, aR, aS, aT float64
	_ = aV
	aU = m.G0
	b = aU - 112
	m.G0 = b
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if 1 < uint32(V) {
		goto p
	}
	W = 0
q:
	switch W {
	default:
	case 1:
		goto r
	case 2:
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bx
a:
	m.G0 = b + 112
	return
c:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aK)
	bv = m.G0
	f = bv - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19599428
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	aO = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aO)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aO)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19599444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(p) < 1000000 {
		q = R
		aG = p
		goto e
	}
	T = base.I32_div_u_s(p, int32(1000000))
	aF = T + R
	if uint32(T) <= uint32(aF) {
		goto t
	}
	aK = 34
	goto c
s:
	aV = 0
	by = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = by
	aW = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 111
	if aW == 2 {
		ag = 20507940
		goto u
	}
	aX = 20507936
	ad = b + 96
	aY = 0
	aZ = m.G0
	g = aZ - 32
	m.G0 = g
	ae = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = aY
	af = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ae
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a0
	bz = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bz
	a1 = *(*int32)(unsafe.Add(a, _consts[82]))
	if a1 != 2 {
		goto v
	}
	Fn4273(m, af)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = ae
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if a3 == a2 {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = g + 32
	ag = 20507940
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	d = Fn873(m, h, b+96, -2147483647, 0)
	a = m.M
	if d != 0 {
		goto g
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = a6 + 88
	u = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5
	if u == 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a8 = *(*int32)(unsafe.Add(a, _consts[85]))
	if a8 == 2 {
		goto y
	}
	a9 = 0
	ba = m.G0
	i = ba - 16
	m.G0 = i
	aj = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = a9
	ak = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 111
	bb = *(*int32)(unsafe.Add(a, _consts[85]))
	if bb != 2 {
		goto z
	}
	Fn4273(m, ak)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = aj
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bd == bc {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = i + 16
y:
	be = *(*int32)(unsafe.Add(a, _consts[86]))
	if a7 == be {
		goto A
	}
	v = b + 64
	al = 0
	bf = m.G0
	am = 48
	c = bf - am
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(al)
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bg)
	Fn11411(m, c+36, c+47)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bD
	m.G0 = c + am
g:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	if d != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	x = b + 64
	bE = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	goto a
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(K)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	l = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if l <= -1 {
		goto C
	}
	R = L
	p = s
	S = l
	goto d
p:
	W = V + -1
	goto q
C:
	if s != 0 {
		goto D
	}
	Z = 0
	t = L
E:
	if t == 0 {
		ac = 0
		N = l
		goto F
	}
	aa = t + -86400
	if aa < 0 {
		goto G
	}
	ab = aa
H:
	ac = ab
	N = l + 1
F:
	R = ac
	p = Z
	S = N >> 31 & (0 - N)
	goto d
D:
	X = s + -1000000
	if X < 0 {
		goto I
	}
	Y = X
J:
	Z = Y
	t = L + 1
	goto E
I:
	Y = 1000000 - s
	goto J
G:
	ab = 86400 - t
	goto H
v:
	Fn8670(m, aX, g+8)
	a = m.M
	goto f
A:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	j = b + 64
	w = Fn12722(m, 8)
	a = m.M
	if w != 0 {
		goto K
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn11406(m, i+4)
	a = m.M
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(w))) = 19765396
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(an)
	goto g
B:
	bh = m.G0
	y = bh - 48
	m.G0 = y
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bi == 20182860 {
		goto L
	}
	n = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < n {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = n + 1
	if n == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = n
	if n != 0 {
		goto b
	}
	Fn2144(m, 20182860)
	a = m.M
b:
	aP = Fn1341(m, d)
	a = m.M
	if base.F64_eq(aP, float64(-1)) != 0 {
		goto M
	}
N:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aP
O:
	aL = 0
P:
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	m.G0 = y + 48
	r = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bM = *(*int64)(unsafe.Add(a, uint32(b)))
	if bM != 1 {
		goto Q
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = r
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
M:
	z = Fn4125(m)
	a = m.M
	if z == 0 {
		goto N
	}
	bj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bk = *(*int32)(unsafe.Add(a, _consts[85]))
	if bk == 2 {
		goto R
	}
	Fn8564(m, y+47)
	a = m.M
R:
	bl = *(*int32)(unsafe.Add(a, _consts[86]))
	if bj != bl {
		goto S
	}
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bT = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = bT
	goto O
S:
	o = y + 8
	Fn8565(m, o, z)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bL
	aL = 1
	goto P
Q:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
j:
	if base.F64_ne(r, r) != 0 {
		goto T
	}
	F = base.F64_abs(r)
	A = base.I32_trunc_sat_f64_u(base.F64_div(F, float64(86400)))
	bQ = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(F), int64(86400))
	au = base.I32_wrap_i64(bQ)
	G = base.F64_mul(base.F64_sub(F, base.F64_trunc(F)), float64(1e+06))
	aM = base.I64_reinterpret_f64(G)
	av = base.I32_wrap_i64(int64(uint64(aM)>>52)) & 2047
	if 1074 < uint32(av) {
		aS = G
		goto k
	}
	if 1021 < uint32(av) {
		goto U
	}
	aT = base.F64_mul(G, float64(0))
V:
	B = base.I32_trunc_sat_f64_u(aT)
	if uint32(B) < 1000000 {
		C = A
		P = B
		Q = au
		goto l
	}
	aw = 1000000
	ax = base.I32_div_u_s(B, aw)
	ay = B - ax*aw
	O = ax + au
	if uint32(O) < 86400 {
		C = A
		P = ay
		Q = O
		goto l
	}
	if A == -1 {
		goto W
	}
	bm = base.I32_rem_u_s(O, int32(86400))
	C = A + 1
	P = ay
	Q = bm
l:
	if uint32(C) <= 999999999 {
		goto X
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	bn = Fn8815(m, b, 20102393, 23)
	a = m.M
	if bn == az {
		goto m
	}
Y:
	bt = m.G0
	e = bt - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 111
	aN = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aN)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aN)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE
	goto a
X:
	bs = base.F64_ge(r, float64(0))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	aE = 0
	goto n
m:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	bR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bR
	E = Fn12723(m, 12)
	a = m.M
	if E == 0 {
		goto Z
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = br
	bS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(E))) = bS
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578104
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aC)
	aE = aD
	goto n
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	bp = Fn8815(m, b, 20102369, 24)
	a = m.M
	if bp != 0 {
		goto Y
	}
	goto m
T:
	k = l0 + 8
	bo = m.G0
	aA = bo - 16
	m.G0 = aA
	D = Fn12722(m, 8)
	a = m.M
	if D == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 19579394
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 24
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aB)
	m.G0 = aA + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
k:
	aT = aS
	goto V
U:
	H = base.F64_abs(G)
	I = base.F64_sub(base.F64_add(base.F64_add(H, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), H)
	if base.F64_gt(I, float64(0.5)) == 0 {
		goto ab
	}
	J = base.F64_add(base.F64_add(H, I), float64(-1))
o:
	if aM < 0 {
		goto ac
	}
	aR = J
ad:
	aS = aR
	goto k
ab:
	aQ = base.F64_add(H, I)
	if base.F64_le(I, float64(-0.5)) == 0 {
		J = aQ
		goto o
	}
	J = base.F64_add(aQ, float64(1))
	goto o
ac:
	aR = base.F64_neg(J)
	goto ad
aa:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if uint32(q) <= 86399 {
		aJ = q
		U = S
		goto ae
	}
	aH = 86400
	aI = base.I32_div_u_s(q, aH)
	aJ = q - aI*aH
	U = aI + S
ae:
	if uint32(U) <= 999999999 {
		goto af
	}
	aK = 36
	goto c
t:
	q = aF
	aG = p - T*1000000
	goto e
af:
	bu = int32(uint32(l^-1) >> 31)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn8929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var az, b, s, aA, aB, aC, y, aD, aE, T, U, r, V, aF, W, N int32
	var aG, X, Y, Z, aH, aI, aa, C, aJ, aK, aL, aM, t, ab, ac, aN int32
	var aO, aP, aQ, D, ad, aR, ae, c, aS, aT, u, O, af, aU, aV, aW int32
	var ag, ah, aX, P, ai, E, aj, ak, al, am, aY, aZ, a0, z, F, an int32
	var a1, Q, G, a2, a3, a4, a5, a6, H, a7, a8, a9, ao, ba, bb, bc int32
	var A, ap, bd, be, bf, aq, I, bg, bh, bi, bj, v, ar, as, bk, bl int32
	var bm, bn, J, at, bo, au, d, bp, w, K, av, L int32
	var bq, aw, x, br, bs, bt, bu, bv, n, e, f, g, h, i, j, k int64
	var p, l, o, q, ax, R, ay, B, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, S int64
	az = m.G0
	b = az - 96
	m.G0 = b
	if l3&255 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
c:
	S = 0
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 96
	return
n:
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aA == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aB == 20150792 {
		goto a
	}
	aC = m.G0
	y = aC - 16
	m.G0 = y
	if l2 != 0 {
		goto o
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	x = -1
g:
	m.G0 = y + 16
	if x != -1 {
		goto h
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = aI + 88
	C = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aH
	if C == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aK = *(*int32)(unsafe.Add(a, _consts[85]))
	if aK == 2 {
		goto p
	}
	aL = 0
	aM = m.G0
	t = aM - 16
	m.G0 = t
	ab = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = aL
	ac = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b + 95
	aN = *(*int32)(unsafe.Add(a, _consts[85]))
	if aN != 2 {
		goto q
	}
	Fn4273(m, ac)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = ab
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if aP == aO {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = t + 16
p:
	aQ = *(*int32)(unsafe.Add(a, _consts[86]))
	if aJ == aQ {
		goto r
	}
	D = b + 56
	ad = 0
	aR = m.G0
	ae = 48
	c = aR - ae
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ad)
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aS)
	Fn11411(m, c+36, c+47)
	a = m.M
	br = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = bu
	m.G0 = c + ae
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aT == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if af == 0 {
		goto t
	}
	m.T0[af].(func(*base.Module, int32))(m, O)
	a = m.M
t:
	aU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aU != 0 {
		Fn12726(m, O)
		a = m.M
	}
a:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if aY == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+87)))
	if a0&16 != 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741824 <= z {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = z + 1
	if z == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = z
	if z != 0 {
		goto b
	}
	Fn2144(m, 20225472)
	a = m.M
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ap == 0 {
		goto j
	}
	bd = Fn577(m, ap, l2)
	a = m.M
	switch bd {
	case 0:
		goto j
	case 1:
		goto v
	default:
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = bf + 88
	I = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = be
	if I == 0 {
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bh = *(*int32)(unsafe.Add(a, _consts[85]))
	if bh == 2 {
		goto x
	}
	bi = 0
	bj = m.G0
	v = bj - 16
	m.G0 = v
	ar = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bi
	as = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = b + 95
	bk = *(*int32)(unsafe.Add(a, _consts[85]))
	if bk != 2 {
		goto y
	}
	Fn4273(m, as)
	a = m.M
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = ar
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bm == bl {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = v + 16
x:
	bn = *(*int32)(unsafe.Add(a, _consts[86]))
	if bg == bn {
		goto n
	}
	J = b + 16
	at = 0
	bo = m.G0
	au = 48
	d = bo - au
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(at)
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bp)
	Fn11411(m, d+36, d+47)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(J))) = bD
	m.G0 = d + au
z:
	L = b + 16
	bE = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bH
	S = 1
	goto f
r:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aX == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bv = *(*int64)(unsafe.Add(a, uint32(s)+24))
	n = bv ^ x
	e = 56
	f = 65280
	g = 40
	h = 16711680
	i = 24
	j = 4278190080
	k = 8
	p = (n<<(uint(e)%64) | n&f<<(uint(g)%64) | (n&h<<(uint(i)%64) | n&j<<(uint(k)%64)) | (int64(uint64(n)>>(uint(k)%64))&j | int64(uint64(n)>>(uint(i)%64))&h | (int64(uint64(n)>>(uint(g)%64))&f | int64(uint64(n)>>(uint(e)%64))))) * -6364136223846793006
	l = p<<(uint(e)%64) | p&f<<(uint(g)%64) | (p&h<<(uint(i)%64) | p&j<<(uint(k)%64)) | (int64(uint64(p)>>(uint(k)%64))&j | int64(uint64(p)>>(uint(i)%64))&h | (int64(uint64(p)>>(uint(g)%64))&f | int64(uint64(p)>>(uint(e)%64)))) ^ n*3278503208170049880
	o = *(*int64)(unsafe.Add(a, uint32(s)+16))
	q = (l<<(uint(e)%64) | l&f<<(uint(g)%64) | (l&h<<(uint(i)%64) | l&j<<(uint(k)%64)) | (int64(uint64(l)>>(uint(k)%64))&j | int64(uint64(l)>>(uint(i)%64))&h | (int64(uint64(l)>>(uint(g)%64))&f | int64(uint64(l)>>(uint(e)%64))))) * (o ^ -1)
	ax = base.I64_rotl(q<<(uint(e)%64)|q&f<<(uint(g)%64)|(q&h<<(uint(i)%64)|q&j<<(uint(k)%64))|(int64(uint64(q)>>(uint(k)%64))&j|int64(uint64(q)>>(uint(i)%64))&h|(int64(uint64(q)>>(uint(g)%64))&f|int64(uint64(q)>>(uint(e)%64))))^l*(o<<(uint(e)%64)|o&f<<(uint(g)%64)|(o&h<<(uint(i)%64)|o&j<<(uint(k)%64))|(int64(uint64(o)>>(uint(k)%64))&j|int64(uint64(o)>>(uint(i)%64))&h|(int64(uint64(o)>>(uint(g)%64))&f|int64(uint64(o)>>(uint(e)%64))))), l)
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	E = P & base.I32_wrap_i64(ax)
	aj = 0
A:
	R = *(*int64)(unsafe.Add(a, uint32(ai+E)))
	ay = R ^ int64(uint64(ax)>>25)&127*72340172838076673
	B = (ay ^ -1) & (ay + -72340172838076673) & -9187201950435737472
B:
	if B == 0 {
		goto C
	}
	ak = 3
	bw = *(*int64)(unsafe.Add(a, uint32(ai-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(B)))>>(uint(ak)%32))+E)&P<<(uint(ak)%32)+-8)))
	if x != bw {
		B = (B + -1) & B
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto c
o:
	aD = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+84)))
	T = aE & 16777216
	if T != 0 {
		r = l2
		goto l
	}
	U = Fn507(m, l2)
	a = m.M
	if U != 0 {
		r = U
		goto l
	}
	x = -1
	goto g
l:
	V = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if 15 < uint32(V) {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_s(aF * (1 - V&3))
	X = 0
E:
	if T != 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
d:
	bq = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if X != 0 {
		goto F
	}
	aw = bq
G:
	x = aw
	goto g
D:
	W = 8
	N = 1
	aG = Fn1664(m, r, y+W, W, N, N, N)
	a = m.M
	X = int32(uint32(aG) >> 31)
	goto E
F:
	aw = -1
	goto G
q:
	Fn11406(m, t+4)
	a = m.M
	goto i
s:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[83]))
	if !(aV < aW) {
		Fn8601(m, u)
		a = m.M
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto a
	}
	Fn2144(m, u)
	a = m.M
	goto a
C:
	if R&(R<<1)&-9187201950435737472 != 0 {
		goto a
	}
	al = aj + 8
	E = (E + al) & P
	aj = al
	goto A
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	F = Fn3114(m, l2, b+88)
	a = m.M
	if F != 0 {
		goto H
	}
	an = b + 56
	a1 = m.G0
	Q = a1 - 16
	m.G0 = Q
	G = Fn4125(m)
	a = m.M
	if G == 0 {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a3 = *(*int32)(unsafe.Add(a, _consts[85]))
	if a3 == 2 {
		goto J
	}
	Fn8564(m, Q+15)
	a = m.M
J:
	a4 = *(*int32)(unsafe.Add(a, _consts[86]))
	if a2 == a4 {
		goto K
	}
	Fn8565(m, an, G)
	a = m.M
L:
	m.G0 = Q + 16
	bx = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bz
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6
	S = 1
	goto f
H:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = Fn8985(m, am, F, H)
	a = m.M
	if a7 == 0 {
		goto b
	}
	if -1 < H {
		goto M
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a9, 16907809)
	a = m.M
	A = a8
e:
	if A == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto c
K:
	Fn8570(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8566(m, an)
	a = m.M
	goto L
N:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if F != 0 {
		ao = 0
		ba = Fn3050(m, F, H, 1, ao, ao)
		a = m.M
		A = ba
		goto e
	}
	if H == 0 {
		A = 20275416
		goto e
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bc, 16907861)
	a = m.M
	A = bb
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto c
w:
	w = b + 16
	K = Fn12722(m, 8)
	a = m.M
	if K != 0 {
		goto O
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto c
y:
	Fn11406(m, v+4)
	a = m.M
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(K))) = 19765396
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+28)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(av)
	goto z
}
func Fn9375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var as, b, at, k, E, F, u, v, h, w, au, G, c, e, av, aw int32
	var ax, ay, az, aA, aB, H, l, x, aC, I, J, K, d, f, aD, aE int32
	var aF, aG, aH, aI, aJ, L, n, y, aK, N, O, aL, P, Q, o, R int32
	var S, T, U, V, W, z, i, A, aM, X, aN, aO, Y, Z, p, aa int32
	var ab, ac, ad, ae, af, B, j, C, aP, ag, aQ, aR, aS, g, ah, ai int32
	var aj, q, r, ak, aT, aU, aV, al, aW, aX, s, am, aY, aZ, an, D int32
	var ao, ap, t, aq, ar, a0 int64
	as = m.G0
	b = as - 48
	m.G0 = b
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if at != -1 {
		goto l
	}
	D = 0
i:
	m.G0 = b + 48
	return D
m:
	Fn8571(m, 4, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		goto n
	}
	q = 4
	r = 0
o:
	ak = b + 24
	Fn8796(m, ak, q, r, 19631681, 1)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+8)
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = Fn8682(m, aU, aV, 17063703, ak)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aW != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Fn12726(m, aX)
		a = m.M
	}
	if r == 0 {
		goto p
	}
	s = q
	am = r
q:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if aY != 0 {
		aZ = *(*int32)(unsafe.Add(a, uint32(s+4)))
		Fn12726(m, aZ)
		a = m.M
	}
	an = am + -1
	if an != 0 {
		s = s + 12
		am = an
		goto q
	}
p:
	if k == 0 {
		D = al
		goto i
	}
	Fn12726(m, q)
	a = m.M
	D = al
	goto i
n:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = k * 12
	u = Fn12723(m, F)
	a = m.M
	if u == 0 {
		goto m
	}
	ao = 32
	ap = base.I64_extend_i32_u(b + 40)
	t = base.I64_extend_i32_u(int32(4644))<<(uint(ao)%64) | ap
	v = 0
	h = E + k<<4
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
	w = h + -16
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	switch au {
	default:
	case 1:
		goto s
	case 2:
		goto t
	}
	G = h + -12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	c = *(*int32)(unsafe.Add(a, uint32(h+-8)))
	e = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if 7 < uint32(e) {
		goto u
	}
	if e == 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if av == 46 {
		goto d
	}
	if e == 1 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aw == 46 {
		goto d
	}
	if e == 2 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ax == 46 {
		goto d
	}
	if e == 3 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if ay == 46 {
		goto d
	}
	if e == 4 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if az == 46 {
		goto d
	}
	if e == 5 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aA == 46 {
		goto d
	}
	if e == 6 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if aB != 46 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	aR = Fn8682(m, b+24, 19618064, 16963462, b+8)
	a = m.M
	if aR == 0 {
		goto e
	}
f:
	aS = m.G0
	g = aS - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 47
	aq = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aq)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aq)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	q = u
	r = aj
	goto o
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	ar = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	ai = u + v*12
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(ai))) = ar
	aj = v + 1
	if E != w {
		v = aj
		h = w
		goto r
	}
	goto v
a:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	aQ = Fn8682(m, b+24, 19618064, 16780778, b+8)
	a = m.M
	if aQ != 0 {
		goto f
	}
	goto e
g:
	if e == j {
		goto a
	}
	C = 0
w:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+j+C))))
	if aP == 46 {
		goto d
	}
	ag = C + 1
	if e-j != ag {
		C = ag
		goto w
	}
	goto a
j:
	p = Y
x:
	aa = 16843008
	ab = c + p
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = 774778414
	ae = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	af = -2139062144
	if (aa-(ac^ad)|ac)&(aa-(ae^ad)|ae)&af != af {
		j = p
		goto g
	}
	B = p + 8
	if uint32(B) <= uint32(Z) {
		p = B
		goto x
	}
	j = B
	goto g
c:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	aO = Fn8682(m, b+24, 19618064, 16963462, b+8)
	a = m.M
	if aO != 0 {
		goto f
	}
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	aN = Fn8682(m, b+24, 19618064, 16780778, b+8)
	a = m.M
	if aN == 0 {
		goto e
	}
	goto f
h:
	if f == i {
		goto b
	}
	A = 0
y:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d+i+A))))
	if aM == 46 {
		goto c
	}
	X = A + 1
	if f-i != X {
		A = X
		goto y
	}
	goto b
k:
	o = P
z:
	R = 16843008
	S = d + o
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = 774778414
	V = *(*int32)(unsafe.Add(a, uint32(S+4)))
	W = -2139062144
	if (R-(T^U)|T)&(R-(V^U)|V)&W != W {
		i = o
		goto h
	}
	z = o + 8
	if uint32(z) <= uint32(Q) {
		o = z
		goto z
	}
	i = z
	goto h
A:
	P = 0
	Q = f + -8
	goto k
B:
	Y = 0
	Z = e + -8
	goto j
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h + -8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4727))<<(uint(ao)%64) | ap
	aL = Fn8682(m, b+24, 19618064, 16780778, b+8)
	a = m.M
	if aL != 0 {
		goto f
	}
	goto e
s:
	K = h + -12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	d = *(*int32)(unsafe.Add(a, uint32(h+-8)))
	f = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	if 7 < uint32(f) {
		goto C
	}
	if f == 0 {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aD == 46 {
		goto c
	}
	if f == 1 {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aE == 46 {
		goto c
	}
	if f == 2 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aF == 46 {
		goto c
	}
	if f == 3 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aG == 46 {
		goto c
	}
	if f == 4 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aH == 46 {
		goto c
	}
	if f == 5 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aI == 46 {
		goto c
	}
	if f == 6 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aJ != 46 {
		goto b
	}
	goto c
u:
	H = (c + 3) & -4
	if H == c {
		goto B
	}
	l = H - c
	x = 0
D:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+x))))
	if aC == 46 {
		goto d
	}
	I = x + 1
	if l != I {
		x = I
		goto D
	}
	J = e + -8
	if uint32(J) < uint32(l) {
		j = l
		goto g
	}
	Y = l
	Z = J
	goto j
C:
	L = (d + 3) & -4
	if L == d {
		goto A
	}
	n = L - d
	y = 0
E:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+y))))
	if aK == 46 {
		goto c
	}
	N = y + 1
	if n != N {
		y = N
		goto E
	}
	O = f + -8
	if uint32(O) < uint32(n) {
		i = n
		goto h
	}
	P = n
	Q = O
	goto k
}
func Fn9431(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var g, d, e, h, f, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, a, b int32
	g = m.G0
	d = g - 48
	m.G0 = d
	e = 14
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	switch h {
	default:
		t = *(*int32)(unsafe.Add(c, uint32(l1)+12))
		u = *(*int32)(unsafe.Add(c, uint32(l1)+8))
		a = u
		b = t
	case 2:
		a = 19612348
		b = e
	case 3:
		f = 8
		i = *(*int32)(unsafe.Add(c, uint32(l1)+4))
		j = *(*int32)(unsafe.Add(c, uint32(i)+64))
		Fn9431(m, d+f, j+f)
		c = m.M
		k = *(*int32)(unsafe.Add(c, uint32(d)+12))
		l = *(*int32)(unsafe.Add(c, uint32(d)+8))
		a = l
		b = k
	case 4:
		n = *(*int32)(unsafe.Add(c, uint32(l1)+8))
		Fn9431(m, d+16, n+8)
		c = m.M
		o = *(*int32)(unsafe.Add(c, uint32(d)+20))
		p = *(*int32)(unsafe.Add(c, uint32(d)+16))
		a = p
		b = o
	case 5:
		a = 19760756
		b = 4
	case 6:
		a = 19593556
		b = 8
	case 7:
		a = 19761052
		b = 3
	case 8:
		a = 19764077
		b = 4
	case 9:
		a = 19760852
		b = 5
	case 10:
		a = 19760452
		b = 7
	case 11:
		a = 19593564
		b = 8
	case 12:
		a = 19593572
		b = 3
	case 13:
		a = 20088957
		b = 5
	case 14:
		a = 19593575
		b = 8
	case 15:
		a = 19593583
		b = 9
	case 16:
		a = 19593592
		b = 4
	case 17:
		a = 19590884
		b = 4
	case 22:
		a = 19593609
		b = 9
	case 28, 38, 48:
		x = *(*int32)(unsafe.Add(c, uint32(l1)+24))
		y = *(*int32)(unsafe.Add(c, uint32(l1)+20))
		a = y
		b = x
	case 29:
		a = 19580710
		b = 3
	case 30:
		a = 19582004
		b = e
	case 31:
		a = 19581915
		b = 4
	case 32:
		a = 19830868
		b = 3
	case 33:
		a = 19938249
		b = 6
	case 34:
		a = 19593651
		b = 9
	case 35:
		a = 19593660
		b = 7
	case 36:
		a = 19589421
		b = 4
	case 39:
		q = int32(*(*uint8)(unsafe.Add(c, uint32(l1)+48)))
		if q == 3 {
		} else {
			*(*int32)(unsafe.Add(c, uint32(d)+32)) = l1 + 36
			*(*int32)(unsafe.Add(c, uint32(d)+28)) = l1 + 4
			*(*int32)(unsafe.Add(c, uint32(d)+36)) = d + 47
			*(*int32)(unsafe.Add(c, uint32(d)+40)) = d + 28
			Fn9519(m, l1+48, d+40)
			c = m.M
		}
		r = *(*int32)(unsafe.Add(c, uint32(l1)+44))
		s = *(*int32)(unsafe.Add(c, uint32(l1)+40))
		a = s
		b = r
	case 41:
		a = 19593698
		b = 16
	case 42:
		a = 19593714
		b = 8
	case 43:
		a = 19582856
		b = 4
	case 44:
		a = 19582620
		b = e
	case 45:
		v = *(*int32)(unsafe.Add(c, uint32(l1)+32))
		w = *(*int32)(unsafe.Add(c, uint32(l1)+28))
		a = w
		b = v
	case 46:
		a = 19593727
		b = 7
	case 47:
		a = 19593734
		b = 10
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(c, uint32(l0))) = a
	m.G0 = d + 48
	return
}
func Fn9519(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aT, b, ai, aU, C, D, aj, ak, o, al, am, aV, d, an, aW, ao int32
	var ap, E, F, aX, aY, aZ, a0, G, aq, ar, a1, a2, k, p, H, as int32
	var at, a3, a4, e, q, au, a5, f, I, av, aw, a6, ax, ay, J, K int32
	var a7, a8, a9, ba, bb, bc, bd, r, s, L, N, O, t, P, u, az int32
	var Q, aA, aB, v, aC, aD, be, g, R, aE, aF, bf, aG, aH, S, T int32
	var bg, bh, bi, bj, bk, bl, U, V, bm, l, bn, bo, h, W, w, aI int32
	var bp, i, X, aJ, aK, bq, aL, aM, Y, Z, br, bs, bt, bu, bv, bw int32
	var x, aa, ab, ac, ad, y, ae, aN, bx, c, by, n, z, A, B, bz int32
	var j, af, aO, aP, bA, aQ, aR, ag, ah, bB, bC, bD, bE, bF, bG, aS int32
	var bH int32
	var bI, bJ int64
	aT = m.G0
	b = aT - 32
	m.G0 = b
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(ai) < 2 {
		goto i
	}
	switch ai + -2 {
	default:
	case 1:
		goto c
	}
	bx = m.G0
	c = bx - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763090
	by = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(by)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19764604
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	return
a:
	if z != n {
		goto d
	}
	A = b + 20
	B = 1
	bz = m.G0
	j = bz - 16
	m.G0 = j
	af = B + z
	if uint32(B) <= uint32(af) {
		goto j
	}
	aO = 0
	Fn8633(m, aO, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8672(m, 19631636, 43, 19763432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aU)
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aj
	if D == aj {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	o = b + 20
	al = 12
	am = 1
	aV = m.G0
	d = aV - 16
	m.G0 = d
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ao = 8
	ap = an << 1
	if uint32(al) < uint32(ap) {
		goto l
	}
	E = al
m:
	if uint32(E) < uint32(ao) {
		goto n
	}
	F = E
o:
	Fn8635(m, d+4, an, aW, F, am, am)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aX != 1 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, aY, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = G + aq
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = a2
	bI = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(ar))) = bI
	k = aq + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if H == a1 {
		n = k
		z = p
		goto a
	}
	as = 8
	at = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(at)))
	Fn9431(m, b+as, a3+as)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(p-k) < uint32(e) {
		goto r
	}
	if e != 0 {
		r = k
		s = G
		L = p
		goto e
	}
	N = k
	O = G
	t = p
f:
	P = N + e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	if H == 1 {
		n = P
		z = t
		goto a
	}
	u = P
	az = O
	Q = at + 4
	aA = t
	aB = H<<2 + -4
s:
	if 1 < uint32(aA-u) {
		U = u
		V = az
		goto g
	}
	v = b + 20
	aC = 2
	aD = 1
	be = m.G0
	g = be - 16
	m.G0 = g
	R = aC + u
	if uint32(aC) <= uint32(R) {
		goto t
	}
	aE = 0
	Fn8633(m, aE, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	E = ap
	goto m
n:
	F = ao
	goto o
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a0
	m.G0 = d + 16
	goto q
e:
	if e == 0 {
		N = r
		O = s
		t = L
		goto f
	}
	base.MemoryCopy(m, s+r, a4, e)
	N = r
	O = s
	t = L
	goto f
r:
	q = b + 20
	au = 1
	a5 = m.G0
	f = a5 - 16
	m.G0 = f
	I = e + k
	if uint32(e) <= uint32(I) {
		goto u
	}
	av = 0
	Fn8633(m, av, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = bd
	s = bc
	L = bb
	goto e
u:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ax = 8
	ay = aw << 1
	if uint32(I) < uint32(ay) {
		goto w
	}
	J = I
x:
	if uint32(J) < uint32(ax) {
		goto y
	}
	K = J
z:
	Fn8635(m, f+4, aw, a6, K, au, au)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a7 != 1 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, a8, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	J = ay
	goto x
y:
	K = ax
	goto z
A:
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ba
	m.G0 = f + 16
	goto v
g:
	bm = 8236
	*(*uint16)(unsafe.Add(a, uint32(V+U))) = uint16(bm)
	l = U + 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	Fn9431(m, b, bn+8)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(h) <= uint32(W-l) {
		goto B
	}
	w = b + 20
	aI = 1
	bp = m.G0
	i = bp - 16
	m.G0 = i
	X = h + l
	if uint32(h) <= uint32(X) {
		goto C
	}
	aJ = 0
	Fn8633(m, aJ, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = bl
	V = bk
	goto g
t:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	bf = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aG = 8
	aH = aF << 1
	if uint32(R) < uint32(aH) {
		goto E
	}
	S = R
F:
	if uint32(S) < uint32(aG) {
		goto G
	}
	T = S
H:
	Fn8635(m, g+4, aF, bf, T, aD, aD)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bg != 1 {
		goto I
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, bh, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	S = aH
	goto F
G:
	T = aG
	goto H
I:
	bj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bj
	m.G0 = g + 16
	goto D
b:
	ae = ac + h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	aN = aB + -4
	if aN != 0 {
		u = ae
		az = ad
		Q = Q + 4
		aA = y
		aB = aN
		goto s
	}
	n = ae
	z = y
	goto a
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if h == 0 {
		ac = x
		ad = ab
		y = aa
		goto b
	}
	base.MemoryCopy(m, ab+x, bo, h)
	ac = x
	ad = ab
	y = aa
	goto b
B:
	if h == 0 {
		ac = l
		ad = V
		y = W
		goto b
	}
	x = l
	aa = W
	goto h
J:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = bw
	aa = bv
	goto h
C:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aL = 8
	aM = aK << 1
	if uint32(X) < uint32(aM) {
		goto K
	}
	Y = X
L:
	if uint32(Y) < uint32(aL) {
		goto M
	}
	Z = Y
N:
	Fn8635(m, i+4, aK, bq, Z, aI, aI)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if br != 1 {
		goto O
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, bs, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Y = aM
	goto L
M:
	Z = aL
	goto N
O:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bu
	m.G0 = i + 16
	goto J
d:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bG = 93
	*(*uint8)(unsafe.Add(a, uint32(bF+n))) = uint8(bG)
	aS = n + 1
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aS
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(ak))) = bJ
	bH = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aS
	goto c
j:
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aQ = 8
	aR = aP << 1
	if uint32(af) < uint32(aR) {
		goto P
	}
	ag = af
Q:
	if uint32(ag) < uint32(aQ) {
		goto R
	}
	ah = ag
S:
	Fn8635(m, j+4, aP, bA, ah, B, B)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bB != 1 {
		goto T
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, bC, bD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ag = aR
	goto Q
R:
	ah = aQ
	goto S
T:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bE
	m.G0 = j + 16
	goto d
}
func Fn9633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, r, ax, ay, az, aA, j, s, K, aB, L, N, O, P, Q int32
	var R, aC, t, u, S, T, U, aD, aE, aF, aG, V, W, aH, aI, v int32
	var X, aJ, aK, w, Y, aL, aM, x, Z, aN, k, d, y, aO, z, e int32
	var A, aa, l, n, ab, B, C, o, D, E, ac, ad, ae, af, aP, F int32
	var ag, ah, G, ai, aj, g, aQ, aR, aS, aT, aU, h, aV, aW, aX, ak int32
	var al, am, aY, f, aZ, H, a0, c, a1, a2, I, J, an, ao, i, p int32
	var a3, a4, ap, q, aq, ar, a5, a6, as, a7, a8 int32
	var at, a9, ba, bb, bc, bd, be, bf, bg, bh, au, bi, bj, bk, bl, bm int64
	var av, bn, bo, bp, bq, br int64
	_, _ = aB, a7
	aw = m.G0
	b = aw - 288
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, _consts[83]))
	if r <= -1 {
		goto k
	}
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = r + 1
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if ay == ax {
		goto l
	}
	az = 0
	aA = m.G0
	j = aA - 16
	m.G0 = j
	s = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if s == 1 {
		goto m
	}
	K = s
n:
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(K)
	if s != 1 {
		goto b
	}
	aB = 0
	L = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	N = 1
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(L)
	if L == N {
		goto o
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[91]))
	if P == O {
		goto p
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[92]))
	aC = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, _consts[93])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[91])) = Q
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(Q)
	t = O
q:
	u = *(*int32)(unsafe.Add(a, uint32(R+t)))
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = T
	if T != 0 {
		goto g
	}
	Fn2144(m, u)
	a = m.M
g:
	U = t + 4
	if P<<2 != U {
		t = U
		goto q
	}
	if aC == 0 {
		goto b
	}
	Fn12725(m, R)
	a = m.M
b:
	m.G0 = j + 16
l:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn8626(m, b+208, 19582500, l1, l2, l3, b+8, 4)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	if a9 != 1 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+236))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ak = aG
	al = aE
	am = aF
s:
	if ak == 1 {
		i = al
		p = am
		goto c
	}
	aY = m.G0
	f = aY - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(f))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8594(m, 16780778, f+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = a8 + -1
	m.G0 = b + 288
	return as
c:
	if p != 0 {
		goto t
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = a4 + 88
	q = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = i
	if q == a3 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto a
	}
	Fn2144(m, q)
	a = m.M
a:
	as = 0
	goto h
d:
	if y == -2 {
		goto u
	}
	if !(4294967293 < uint32(y+-1)) {
		Fn12726(m, d)
		a = m.M
	}
e:
	if aa == -1 {
		as = I
		goto h
	}
	i = 19759632
	p = J
	goto c
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn12726(m, a2)
	a = m.M
	I = G
	J = g
	goto d
v:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a0 = m.G0
	c = a0 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19759420
	a1 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aZ = m.G0
	H = aZ - 16
	m.G0 = H
	if r != -1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, H+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	K = az
	goto n
p:
	aD = 0
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(aD)
	goto b
o:
	Fn10203(m, j+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if W == 0 {
		goto z
	}
	Fn8690(m, b+208, W)
	a = m.M
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if aH != 0 {
		goto A
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	v = aI
B:
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(v)
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if X == 0 {
		goto C
	}
	Fn9634(m, b+208, X)
	a = m.M
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if aJ != 0 {
		goto D
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	w = aK
E:
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(w)
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Y == 0 {
		goto F
	}
	Fn9635(m, b+208, Y)
	a = m.M
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if aL != 0 {
		goto G
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	x = aM
H:
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(x)
	Z = 0
	Fn9636(m, b+208, V, Z, Z)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aN == -1 {
		goto I
	}
	k = Fn12723(m, 8)
	a = m.M
	if k == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(k))) = 19582540
	Fn9637(m, b+208)
	a = m.M
	i = 19578072
	p = k
	goto c
f:
	aV = *(*int32)(unsafe.Add(a, uint32(h)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ak = aX
	al = aV
	am = aW
	goto s
A:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = br
	Fn8641(m, b+32, 19582424, 13, b+144)
	a = m.M
	h = b + 24
	goto f
z:
	v = 1
	goto B
C:
	w = 0
	goto E
D:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bd
	Fn8641(m, b+72, 19582437, 13, b+144)
	a = m.M
	h = b + 64
	goto f
F:
	x = 0
	goto H
G:
	be = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bh
	Fn8641(m, b+112, 19582450, 13, b+144)
	a = m.M
	h = b + 104
	goto f
I:
	au = int64(*(*uint32)(unsafe.Add(a, uint32(b)+217)))
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(b)+216)))
	d = base.I32_wrap_i64(au<<8 | bi)
	y = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if y == -2 {
		goto J
	}
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(b+223))))
	bk = int64(*(*uint16)(unsafe.Add(a, uint32(b+221))))
	z = d
	e = base.I32_wrap_i64(int64(uint64(au|(bj<<48|bk<<32)) >> 24))
K:
	*(*uint8)(unsafe.Add(a, uint32(b)+186)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+185)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+183)) = uint8(v)
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+187)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+184)) = uint8(A)
	Fn9638(m, b+188, b+183, z, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aa == -1 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l
	bl = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bm
	if uint32(l) < uint32(e) {
		goto M
	}
	n = e
N:
	ab = 1
	B = 0
	C = A
	o = z
	D = e
	E = ab
O:
	if D != 0 {
		goto P
	}
	ac = n - B
	if uint32(n) < uint32(ac) {
		goto Q
	}
	ad = ac
R:
	G = o
	ai = ad
	aj = E
S:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aj
	av = 32
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = base.I64_extend_i32_u(int32(4743))<<(uint(av)%64) | base.I64_extend_i32_u(b+264)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = base.I64_extend_i32_u(int32(4744))<<(uint(av)%64) | base.I64_extend_i32_u(b+144)
	Fn8591(m, b+252, 16778238, b+272)
	a = m.M
	g = Fn12723(m, 12)
	a = m.M
	if g == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aQ
	bn = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(g))) = bn
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch aR + -1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
j:
	I = G
	J = g
	goto d
J:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = d + 16
	e = aO
	goto K
L:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	I = aU
	J = e
	goto d
M:
	n = l
	goto N
V:
	G = ag
	ai = n + ab - F
	aj = ah
	goto S
P:
	ae = C + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aP = base.B2i32(af == 10)
	if af == 10 {
		goto W
	}
	F = B
X:
	ag = o + 1
	ah = E + aP
	if C != l {
		B = F
		C = ae
		o = ag
		D = D + -1
		E = ah
		goto O
	}
	goto V
Q:
	ad = 0
	goto R
W:
	F = ae
	goto X
U:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aT != 0 {
		goto i
	}
	goto j
T:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aS == 0 {
		goto j
	}
	goto i
y:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
	goto e
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	Fn8567(m, p, a5, a6)
	a = m.M
	goto a
}
func Fn9719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bc, b, U, bd, be, bf, bg, A, V, ae, bh, af, ag, ah, ai, aj int32
	var ak, bi, W, X, al, am, an, bj, ao, ap, k, bk, aq, ar, bl, bm int32
	var bn, as, bo, bp, h, at, au, bq, br, bs, bt, av, B, bu, e, bv int32
	var bw, aw, C, ax, bx, by, bz, l, ay, az, bA, bB, bC, bD, D, aA int32
	var bE, aB, c, bF, bG, Y, n, E, aC, F, Z, G, H, bH, bI, bJ int32
	var bK, bL, bM, aD, bN, bO, i, aE, aF, bP, bQ, bR, bS, aG, o, aH int32
	var f, bT, bU, aI, I, bV, bW, bX, bY, p, aJ, aK, bZ, b0, b1, b2 int32
	var J, aL, b3, aM, d, b4, aN, q, K, aO, aP, aQ, b5, b6, b7, j int32
	var b8, L, b9, y, N, ca, cb, cc, z, aa, ab, ac, aR, aS, aT, aU int32
	var aV, r, s, t, aW, aX, aY, u, v, w, aZ, a0, a1, ad, O, cd int32
	var ce, a2, P, a3, a4, cf, x, cg, ch, g, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, cF, cG, cH, a5, cI, a6 int64
	var a7, cJ, Q, R, S, a8, T, a9, ba, bb float64
	_, _, _, _ = bh, bl, bK, ci
	bc = m.G0
	b = bc - 160
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, _consts[83]))
	if U <= -1 {
		goto t
	}
	bd = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = U + 1
	be = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if be == bd {
		goto u
	}
	bf = 0
	bg = m.G0
	A = bg - 16
	m.G0 = A
	V = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if V == 1 {
		goto v
	}
	ae = V
w:
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(ae)
	if V != 1 {
		goto e
	}
	bh = 0
	af = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	ag = 1
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(A)+15)) = uint8(af)
	if af == ag {
		goto x
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[91]))
	if ai == ah {
		goto y
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[92]))
	bi = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, _consts[93])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[91])) = aj
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(aj)
	W = ah
z:
	X = *(*int32)(unsafe.Add(a, uint32(ak+W)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = am
	if am != 0 {
		goto h
	}
	Fn2144(m, X)
	a = m.M
h:
	an = W + 4
	if ai<<2 != an {
		W = an
		goto z
	}
	if bi == 0 {
		goto e
	}
	Fn12725(m, ak)
	a = m.M
e:
	m.G0 = A + 16
u:
	if uint32(l2) < 6 {
		goto A
	}
	ao = 20199428
	ap = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741824 <= ap {
		g = ao
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = ap + 1
	g = ao
a:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = cj + -1
	m.G0 = b + 160
	return g
f:
	Z = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < Z {
		H = Z
		goto i
	}
	G = Z + -1
	*(*int32)(unsafe.Add(a, _consts[58])) = G
	if G != 0 {
		H = G
		goto i
	}
	Fn2144(m, 20198636)
	a = m.M
	H = G
i:
	if e != 0 {
		goto B
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a1 = bJ
	ad = bI
	O = bH
C:
	if a1 != 1 {
		goto D
	}
	if ad != 0 {
		goto E
	}
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = ce + 88
	P = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = O
	if P == cd {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a4
	if a4 != 0 {
		goto d
	}
	Fn2144(m, P)
	a = m.M
d:
	g = 0
	goto a
F:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	n = b + 48
	E = Fn12722(m, 8)
	a = m.M
	if E != 0 {
		goto H
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bG = m.G0
	Y = bG - 16
	m.G0 = Y
	if U != -1 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, Y+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ae = bf
	goto w
y:
	bj = 0
	*(*uint8)(unsafe.Add(a, _consts[90])) = uint8(bj)
	goto e
x:
	Fn10203(m, A+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bk = Fn9720(m, l1)
	a = m.M
	if bk != 0 {
		goto J
	}
	aq = 20199428
	ar = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741824 <= ar {
		g = aq
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = ar + 1
	g = aq
	goto a
J:
	bl = 0
	ck = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = ck
	bm = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 159
	if bm == 2 {
		av = 20506100
		goto K
	}
	bn = 20506096
	as = b + 112
	bo = 0
	bp = m.G0
	h = bp - 32
	m.G0 = h
	at = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bo
	au = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = at
	bq = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bq
	cl = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cl
	br = *(*int32)(unsafe.Add(a, _consts[95]))
	if br != 2 {
		goto L
	}
	Fn4273(m, au)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = at
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bt == bs {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = h + 32
	av = 20506100
K:
	B = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741824 <= B {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = B + 1
M:
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	e = Fn873(m, bu, b+112, -2147483646, 0)
	a = m.M
	if e != 0 {
		F = B
		goto f
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = bw + 88
	C = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv
	if C == 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bx = *(*int32)(unsafe.Add(a, _consts[85]))
	if bx == 2 {
		goto N
	}
	by = 0
	bz = m.G0
	l = bz - 16
	m.G0 = l
	ay = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = by
	az = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 159
	bA = *(*int32)(unsafe.Add(a, _consts[85]))
	if bA != 2 {
		goto O
	}
	Fn4273(m, az)
	a = m.M
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = ay
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bC == bB {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = l + 16
N:
	bD = *(*int32)(unsafe.Add(a, _consts[86]))
	if ax == bD {
		goto F
	}
	D = b + 120
	aA = 0
	bE = m.G0
	aB = 48
	c = bE - aB
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aA)
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bF)
	Fn11411(m, c+36, c+47)
	a = m.M
	cm = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = cp
	m.G0 = c + aB
	cq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ct
	F = ax
	goto f
L:
	Fn8670(m, bn, h+8)
	a = m.M
	goto j
O:
	Fn11406(m, l+4)
	a = m.M
	goto k
I:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	F = B
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(E))) = 19765396
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aC)
	goto P
B:
	if e == 20198636 {
		goto Q
	}
	bK = 0
	cu = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cu
	bL = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 159
	if bL == 2 {
		aG = 20506116
		goto R
	}
	bM = 20506112
	aD = b + 112
	bN = 0
	bO = m.G0
	i = bO - 32
	m.G0 = i
	aE = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bN
	aF = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aE
	bP = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bP
	cv = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cv
	bQ = *(*int32)(unsafe.Add(a, _consts[97]))
	if bQ != 2 {
		goto S
	}
	Fn4273(m, aF)
	a = m.M
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = aE
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bS == bR {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = i + 32
	aG = 20506116
R:
	o = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aH + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	f = Fn873(m, o, b+112, -2147483647, 0)
	a = m.M
	if f != 0 {
		goto m
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = bU + 88
	I = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bT
	if I == 0 {
		goto U
	}
	bV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bW = *(*int32)(unsafe.Add(a, _consts[85]))
	if bW == 2 {
		goto V
	}
	bX = 0
	bY = m.G0
	p = bY - 16
	m.G0 = p
	aJ = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bX
	aK = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b + 159
	bZ = *(*int32)(unsafe.Add(a, _consts[85]))
	if bZ != 2 {
		goto W
	}
	Fn4273(m, aK)
	a = m.M
	b0 = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = aJ
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if b1 == b0 {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = p + 16
V:
	b2 = *(*int32)(unsafe.Add(a, _consts[86]))
	if bV == b2 {
		goto X
	}
	J = b + 120
	aL = 0
	b3 = m.G0
	aM = 48
	d = b3 - aM
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aL)
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(b4)
	Fn11411(m, d+36, d+47)
	a = m.M
	cw = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(J))) = cz
	m.G0 = d + aM
	cA = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cD
m:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto o
	}
	Fn2144(m, o)
	a = m.M
o:
	if f != 0 {
		goto Y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	u = b7
	v = b6
	w = b5
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	if e != 20198636 {
		a1 = u
		ad = v
		O = w
		goto C
	}
	g = 20199428
	goto a
X:
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	q = b + 80
	K = Fn12722(m, 8)
	a = m.M
	if K != 0 {
		goto Z
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aN = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741824 <= aN {
		u = F
		v = H
		w = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = aN + 1
	u = F
	v = H
	w = l2
	goto b
S:
	Fn8670(m, bM, i+8)
	a = m.M
	goto l
W:
	Fn11406(m, p+4)
	a = m.M
	goto n
Z:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(K))) = 19765396
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aO)
	goto m
Y:
	j = b + 8
	b8 = m.G0
	L = b8 - 48
	m.G0 = L
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b9 == 20182860 {
		goto aa
	}
	y = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < y {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = y + 1
	if y == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = y
	if y != 0 {
		goto g
	}
	Fn2144(m, 20182860)
	a = m.M
g:
	a7 = Fn1341(m, f)
	a = m.M
	if base.F64_eq(a7, float64(-1)) != 0 {
		goto ab
	}
ac:
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = a7
ad:
	a5 = 0
ae:
	*(*int64)(unsafe.Add(a, uint32(j))) = a5
	m.G0 = L + 48
	cI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if cI != 1 {
		goto af
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		u = ac
		v = ab
		w = aa
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		u = ac
		v = ab
		w = aa
		goto b
	}
	Fn2144(m, f)
	a = m.M
	u = ac
	v = ab
	w = aa
	goto b
ab:
	N = Fn4125(m)
	a = m.M
	if N == 0 {
		goto ac
	}
	ca = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cb = *(*int32)(unsafe.Add(a, _consts[85]))
	if cb == 2 {
		goto ag
	}
	Fn8564(m, L+47)
	a = m.M
ag:
	cc = *(*int32)(unsafe.Add(a, _consts[86]))
	if ca != cc {
		goto ah
	}
	Fn8570(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cJ = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = cJ
	goto ad
ah:
	z = L + 8
	Fn8565(m, z, N)
	a = m.M
	cE = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cH
	a5 = 1
	goto ae
af:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto q
	}
	Fn2144(m, f)
	a = m.M
q:
	a6 = base.I64_reinterpret_f64(Q)
	aV = base.I32_wrap_i64(int64(uint64(a6)>>52)) & 2047
	if 1074 < uint32(aV) {
		ba = Q
		goto r
	}
	if 1021 < uint32(aV) {
		goto ai
	}
	bb = base.F64_mul(Q, float64(0))
aj:
	r = base.I32_trunc_sat_f64_s(bb)
	switch l2 {
	default:
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	}
	s = base.B2i32(k < r)
c:
	if s != 0 {
		goto ap
	}
	t = 20150632
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aW + 1
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		g = t
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		g = t
		goto a
	}
	Fn2144(m, e)
	a = m.M
	g = t
	goto a
r:
	bb = ba
	goto aj
ai:
	R = base.F64_abs(Q)
	S = base.F64_sub(base.F64_add(base.F64_add(R, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), R)
	if base.F64_gt(S, float64(0.5)) == 0 {
		goto as
	}
	T = base.F64_add(base.F64_add(R, S), float64(-1))
s:
	if a6 < 0 {
		goto at
	}
	a9 = T
au:
	ba = a9
	goto r
as:
	a8 = base.F64_add(R, S)
	if base.F64_le(S, float64(-0.5)) == 0 {
		T = a8
		goto s
	}
	T = base.F64_add(a8, float64(1))
	goto s
at:
	a9 = base.F64_neg(T)
	goto au
ao:
	s = base.B2i32(r <= k)
	goto c
an:
	s = base.B2i32(r < k)
	goto c
am:
	s = base.B2i32(k != r)
	goto c
al:
	s = base.B2i32(k == r)
	goto c
ak:
	s = base.B2i32(k <= r)
	goto c
ap:
	t = 20150616
	goto aq
E:
	cg = *(*int32)(unsafe.Add(a, uint32(O+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(O+12)))
	Fn8567(m, ad, cg, ch)
	a = m.M
	goto d
D:
	cf = m.G0
	x = cf - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(x))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(x)
	Fn8594(m, 16780778, x+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, b, e, d, U, V, W, i, X, n, av, aw, t, ax, ay, f int32
	var Y, Z, az, u, aA, v, aB, w, aC, x, aD, y, aE, aF, aG, aH int32
	var z, o, aI, g, aa, ab, aJ, A, aK, B, aL, C, aM, D, aN, E int32
	var aO, aP, aQ, aR, ac, ad, aS, j, ae, p, aT, aU, F, aV, aW, aX int32
	var aY, aZ, a0, G, a1, a2, a3, a4, a5, af, ag, a6, q, ah, H, a7 int32
	var I, r, a8, J, ai, a9, ba, bb, aj, K, bc, ak, bd, be, bf, bg int32
	var bh, bi, al, bj, h, L, s, bk, bl, N, bm, bn, bo, bp, bq, O int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, c int32
	var am, bC, P, an, Q, ao, bD, ap, bE, R, aq, S, ar, bF, T int64
	var k, as, l, at float64
	au = m.G0
	b = au - 48
	m.G0 = b
	e = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U < 0 {
		goto h
	}
	V = e
i:
	switch V {
	default:
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 8
	W = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(X)+12))
	av = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, i, 19618667, 3)
	a = m.M
	if av != 0 {
		c = W
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aw&128 != 0 {
		goto m
	}
	t = 1
	ax = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630311, t)
	a = m.M
	if ax != 0 {
		c = t
		goto a
	}
	ay = m.G0
	f = ay - 16
	m.G0 = f
	Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z&33554432 != 0 {
		goto n
	}
	am = *(*int64)(unsafe.Add(a, uint32(Y)))
	if Z&67108864 != 0 {
		goto o
	}
	az = Fn9289(m, am, l1)
	a = m.M
	y = az
e:
	m.G0 = f + 16
	if y != 0 {
		c = t
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	ac = aE
	ad = aG
p:
	aS = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19775928, 1)
	a = m.M
	c = aS
a:
	m.G0 = b + 48
	return c
c:
	c = 1
	goto a
b:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, by, 19775928, 1)
	a = m.M
	c = bB
	goto a
q:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	bx = Fn9390(m, l1, k, base.B2i32(J != 0), bw)
	a = m.M
	if bx != 0 {
		c = r
		goto a
	}
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bk = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, 19581935, 6)
	a = m.M
	if bk != 0 {
		c = e
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bl&128 != 0 {
		goto r
	}
	N = 1
	bm = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630311, N)
	a = m.M
	if bm != 0 {
		c = N
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = Fn9162(m, bn, bo, h, L)
	a = m.M
	if bp == 0 {
		goto d
	}
	c = N
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	a7 = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, q, 19618670, 5)
	a = m.M
	if a7 != 0 {
		c = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I&8388608 != 0 {
		goto s
	}
	r = 1
	a8 = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, q, 19630311, r)
	a = m.M
	if a8 != 0 {
		c = r
		goto a
	}
	J = I & 2097152
	k = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if I&268435456 != 0 {
		goto q
	}
	as = base.F64_abs(k)
	if base.F64_ge(as, float64(1e+16)) != 0 {
		goto t
	}
	if base.F64_ne(k, float64(0))&base.F64_lt(as, float64(0.0001)) == 0 {
		goto u
	}
t:
	ai = 0
	a9 = Fn9899(m, l1, k, base.B2i32(J != ai))
	a = m.M
	if a9 == ai {
		goto b
	}
	c = r
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aT = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, j, 19619732, 6)
	a = m.M
	if aT != 0 {
		c = e
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aU&128 != 0 {
		goto v
	}
	F = 1
	aV = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, j, 19630311, F)
	a = m.M
	if aV != 0 {
		c = F
		goto a
	}
	aW = Fn9135(m, d, l1)
	a = m.M
	if aW != 0 {
		c = F
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	af = aX
	ag = aZ
w:
	a6 = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, af, 19775928, 1)
	a = m.M
	c = a6
	goto a
h:
	V = U ^ -2147483648
	goto i
m:
	aH = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630312, 2)
	a = m.M
	if aH != 0 {
		c = W
		goto a
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 19
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	o = b + 32
	aI = m.G0
	g = aI - 16
	m.G0 = g
	aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ab&33554432 != 0 {
		goto x
	}
	ap = *(*int64)(unsafe.Add(a, uint32(aa)))
	if ab&67108864 != 0 {
		goto y
	}
	aJ = Fn9289(m, ap, o)
	a = m.M
	E = aJ
f:
	m.G0 = g + 16
	if E != 0 {
		c = z
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, aO, 19630309, 2)
	a = m.M
	if aR != 0 {
		c = z
		goto a
	}
	ac = i
	ad = n
	goto p
o:
	w = 17
	Q = am
z:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(Q)&15)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(f+w+-2))) = uint8(aC)
	x = w + -1
	ao = int64(uint64(Q) >> 4)
	if ao != 0 {
		w = x
		Q = ao
		goto z
	}
	aD = Fn9165(m, l1, 1, 20106596, 2, f+x+-1, 17-x)
	a = m.M
	y = aD
	goto e
n:
	bC = *(*int64)(unsafe.Add(a, uint32(Y)))
	u = 17
	P = bC
A:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(P)&15)+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(f+u+-2))) = uint8(aA)
	v = u + -1
	an = int64(uint64(P) >> 4)
	if an != 0 {
		u = v
		P = an
		goto A
	}
	aB = Fn9165(m, l1, 1, 20106596, 2, f+v+-1, 17-v)
	a = m.M
	y = aB
	goto e
y:
	C = 17
	S = ap
B:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(S)&15)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(g+C+-2))) = uint8(aM)
	D = C + -1
	ar = int64(uint64(S) >> 4)
	if ar != 0 {
		C = D
		S = ar
		goto B
	}
	aN = Fn9165(m, o, 1, 20106596, 2, g+D+-1, 17-D)
	a = m.M
	E = aN
	goto f
x:
	bE = *(*int64)(unsafe.Add(a, uint32(aa)))
	A = 17
	R = bE
C:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(R)&15)+uint32(_consts[98]))))
	*(*uint8)(unsafe.Add(a, uint32(g+A+-2))) = uint8(aK)
	B = A + -1
	aq = int64(uint64(R) >> 4)
	if aq != 0 {
		A = B
		R = aq
		goto C
	}
	aL = Fn9165(m, o, 1, 20106596, 2, g+B+-1, 17-B)
	a = m.M
	E = aL
	goto f
v:
	a0 = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, j, 19630312, 2)
	a = m.M
	if a0 != 0 {
		c = e
		goto a
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	a1 = Fn9135(m, d, b+32)
	a = m.M
	if a1 != 0 {
		c = G
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, a2, 19630309, 2)
	a = m.M
	if a5 != 0 {
		c = G
		goto a
	}
	af = j
	ag = p
	goto w
u:
	al = 1
	bj = Fn9185(m, l1, k, base.B2i32(J != 0), al)
	a = m.M
	if bj != 0 {
		c = al
		goto a
	}
	goto b
s:
	ba = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, q, 19630312, 2)
	a = m.M
	if ba != 0 {
		c = e
		goto a
	}
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	aj = base.I32_wrap_i64(T)
	K = aj & 2097152
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if aj&268435456 != 0 {
		goto D
	}
	at = base.F64_abs(l)
	if base.F64_ge(at, float64(1e+16)) != 0 {
		goto E
	}
	if base.F64_ne(l, float64(0))&base.F64_lt(at, float64(0.0001)) == 0 {
		goto F
	}
E:
	bc = Fn9899(m, b+32, l, base.B2i32(K != 0))
	a = m.M
	if bc != 0 {
		goto c
	}
g:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, bf, 19630309, 2)
	a = m.M
	if bi == 0 {
		goto b
	}
	c = 1
	goto a
D:
	be = Fn9390(m, b+32, l, base.B2i32(K != 0), base.I32_wrap_i64(int64(uint64(T)>>48)))
	a = m.M
	if be != 0 {
		goto c
	}
	goto g
F:
	ak = 0
	bd = Fn9185(m, b+32, l, base.B2i32(K != ak), 1)
	a = m.M
	if bd == ak {
		goto g
	}
	goto c
d:
	bv = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, 19775928, 1)
	a = m.M
	c = bv
	goto a
r:
	bq = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, h, 19630312, 2)
	a = m.M
	if bq != 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 20
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = Fn9162(m, br, bs, b+32, 19630584)
	a = m.M
	if bt != 0 {
		c = O
		goto a
	}
	bu = Fn9216(m, b+32, 19630309, 2)
	a = m.M
	if bu != 0 {
		c = O
		goto a
	}
	goto d
	goto d
}
func Fn10159(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a3, a4, b, a5, a6, ad, a7, a8, o, ae, af, a9, ba, bb, bc, ag int32
	var Y, bd, k, be, bf, ah, B, bg, bh, bi, bj, r, ai, aj, bk, bl int32
	var bm, bn, C, ak, bo, al, e, bp, s, D, am, E, bq, F, an, br int32
	var bs, bt, bu, ao, G, bv, bw, bx, by, t, ap, aq, bz, bA, bB, bC int32
	var H, ar, bD, as, f, bE, I, bF, bG, bH, at, bI, bJ, p, au, av int32
	var bK, bL, bM, bN, aw, bO, l, bP, bQ, ax, J, bR, bS, bT, bU, u int32
	var ay, az, bV, bW, bX, bY, K, aA, bZ, aB, g, b0, v, L, aC, N int32
	var i, b1, c, O, P, b2, b3, b4, y, Z, b5, b6, Q, b7, aD, aE int32
	var aa, b8, b9, ca, cb, cc, aF, cd, ce, q, aG, aH, cf, cg, ch, ci int32
	var aI, cj, n, ck, cl, aJ, R, cm, cn, co, cp, w, aK, aL, cq, cr int32
	var cs, ct, S, aM, cu, aN, h, cv, x, T, aO, U, j, cw, d, V int32
	var W, cx, cy, cz, z, ab, cA, cB, X, cC, aP, aQ, ac, cD, cE, A int32
	var cF, aR, aS, aT, aU, cG, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int64
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int64
	_, _, _ = a3, bF, ca
	a3 = 0
	a4 = m.G0
	b = a4 - 304
	m.G0 = b
	cH = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cH
	a5 = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 303
	if a5 == 2 {
		ag = 20507732
		goto s
	}
	a6 = 20507728
	ad = b + 204
	a7 = 0
	a8 = m.G0
	o = a8 - 32
	m.G0 = o
	ae = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = a7
	af = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ae
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = a9
	cI = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cI
	ba = *(*int32)(unsafe.Add(a, _consts[101]))
	if ba != 2 {
		goto t
	}
	Fn4273(m, af)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = ae
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bc == bb {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = o + 32
	ag = 20507732
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	k = Fn2167(m, Y, bd)
	a = m.M
	if k != 0 {
		goto u
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = bf + 88
	B = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = be
	if B == 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bh = *(*int32)(unsafe.Add(a, _consts[85]))
	if bh == 2 {
		goto w
	}
	bi = 0
	bj = m.G0
	r = bj - 16
	m.G0 = r
	ai = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bi
	aj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b + 303
	bk = *(*int32)(unsafe.Add(a, _consts[85]))
	if bk != 2 {
		goto x
	}
	Fn4273(m, aj)
	a = m.M
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = ai
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bm == bl {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = r + 16
w:
	bn = *(*int32)(unsafe.Add(a, _consts[86]))
	if bg == bn {
		goto y
	}
	C = b + 128
	ak = 0
	bo = m.G0
	al = 48
	e = bo - al
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ak)
	bp = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bp)
	Fn11411(m, e+36, e+47)
	a = m.M
	cJ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = cM
	m.G0 = e + al
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	E = b + 128
	cN = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
b:
	m.G0 = b + 304
	return
t:
	Fn8670(m, a6, o+8)
	a = m.M
	goto d
a:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
	goto b
A:
	Fn8570(m, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8570(m, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8570(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bq = m.G0
	F = bq - 16
	m.G0 = F
	an = Fn1653(m, k, F+12)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if br == 0 {
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bs, 16900847)
	a = m.M
D:
	m.G0 = F + 16
	if an != -1 {
		goto f
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = bu + 88
	G = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bt
	if G == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bw = *(*int32)(unsafe.Add(a, _consts[85]))
	if bw == 2 {
		goto E
	}
	bx = 0
	by = m.G0
	t = by - 16
	m.G0 = t
	ap = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bx
	aq = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b + 303
	bz = *(*int32)(unsafe.Add(a, _consts[85]))
	if bz != 2 {
		goto F
	}
	Fn4273(m, aq)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = ap
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bB == bA {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = t + 16
E:
	bC = *(*int32)(unsafe.Add(a, _consts[86]))
	if bv == bC {
		goto C
	}
	H = b + 264
	ar = 0
	bD = m.G0
	as = 48
	f = bD - as
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ar)
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bE)
	Fn11411(m, f+36, f+47)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = cU
	m.G0 = f + as
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	I = b + 264
	cV = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cY
	goto a
v:
	s = b + 128
	D = Fn12722(m, 8)
	a = m.M
	if D != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11406(m, r+4)
	a = m.M
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(D))) = 19765396
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(am)
	goto z
f:
	bF = 0
	cZ = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cZ
	bG = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 303
	if bG == 2 {
		aw = 20507764
		goto H
	}
	bH = 20507760
	at = b + 204
	bI = 0
	bJ = m.G0
	p = bJ - 32
	m.G0 = p
	au = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bI
	av = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = au
	bK = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bK
	c0 = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = c0
	bL = *(*int32)(unsafe.Add(a, _consts[103]))
	if bL != 2 {
		goto I
	}
	Fn4273(m, av)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = au
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bN == bM {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = p + 32
	aw = 20507764
H:
	bO = *(*int32)(unsafe.Add(a, uint32(aw)))
	l = Fn2167(m, Y, bO)
	a = m.M
	if l != 0 {
		goto J
	}
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = bQ + 88
	J = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bP
	if J == 0 {
		goto K
	}
	bR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bS = *(*int32)(unsafe.Add(a, _consts[85]))
	if bS == 2 {
		goto L
	}
	bT = 0
	bU = m.G0
	u = bU - 16
	m.G0 = u
	ay = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bT
	az = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 303
	bV = *(*int32)(unsafe.Add(a, _consts[85]))
	if bV != 2 {
		goto M
	}
	Fn4273(m, az)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = ay
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bX == bW {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = u + 16
L:
	bY = *(*int32)(unsafe.Add(a, _consts[86]))
	if bR == bY {
		goto B
	}
	K = b + 168
	aA = 0
	bZ = m.G0
	aB = 48
	g = bZ - aB
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(aA)
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(b0)
	Fn11411(m, g+36, g+47)
	a = m.M
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = c4
	m.G0 = g + aB
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	N = b + 168
	c5 = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c8
	goto a
F:
	Fn11406(m, t+4)
	a = m.M
	goto g
I:
	Fn8670(m, bH, p+8)
	a = m.M
	goto h
J:
	i = b + 40
	b1 = m.G0
	c = b1 - 96
	m.G0 = c
	O = Fn1654(m, l)
	a = m.M
	if O != -1 {
		goto O
	}
	P = Fn4125(m)
	a = m.M
	if P != 0 {
		goto P
	}
	Z = 19642038
j:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 64
	b5 = Fn8815(m, c+76, Z, 38)
	a = m.M
	if b5 != 0 {
		goto Q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b6
	dd = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dd
	Q = Fn12722(m, 12)
	a = m.M
	if Q == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = b7
	de = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(Q))) = de
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = Q
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(aD)
	aa = aE
k:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aa)
	m.G0 = c + 96
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if b8 != 1 {
		goto S
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
K:
	v = b + 168
	L = Fn12722(m, 8)
	a = m.M
	if L != 0 {
		goto T
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn11406(m, u+4)
	a = m.M
	goto i
T:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(L))) = 19765396
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aC)
	goto N
R:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8600(m, 20089860, 55, c+95, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(O)
	aa = 0
	goto k
V:
	Fn8570(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if 0 <= O {
		goto W
	}
	Z = 19642038
	goto j
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b3 = *(*int32)(unsafe.Add(a, _consts[85]))
	if b3 == 2 {
		goto X
	}
	Fn8564(m, c+95)
	a = m.M
X:
	b4 = *(*int32)(unsafe.Add(a, _consts[86]))
	if b2 == b4 {
		goto V
	}
	y = c + 32
	Fn8565(m, y, P)
	a = m.M
	c9 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dc
	aa = 1
	goto k
W:
	if uint32(O) <= 255 {
		goto U
	}
	Z = 19642000
	goto j
Y:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto l
	}
	Fn2144(m, n)
	a = m.M
l:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto m
	}
	Fn2144(m, l)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto n
	}
	Fn2144(m, k)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934592
	goto b
S:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	ca = 0
	dj = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dj
	cb = *(*int32)(unsafe.Add(a, _consts[105]))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 303
	if cb == 2 {
		aI = 20507748
		goto Z
	}
	cc = 20507744
	aF = b + 204
	cd = 0
	ce = m.G0
	q = ce - 32
	m.G0 = q
	aG = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = cd
	aH = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aG
	cf = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cf
	dk = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = dk
	cg = *(*int32)(unsafe.Add(a, _consts[105]))
	if cg != 2 {
		goto aa
	}
	Fn4273(m, aH)
	a = m.M
	ch = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = aG
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if ci == ch {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = q + 32
	aI = 20507748
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(aI)))
	n = Fn2167(m, Y, cj)
	a = m.M
	if n != 0 {
		goto ab
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = cl + 88
	R = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ck
	if R == 0 {
		goto ac
	}
	cm = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cn = *(*int32)(unsafe.Add(a, _consts[85]))
	if cn == 2 {
		goto ad
	}
	co = 0
	cp = m.G0
	w = cp - 16
	m.G0 = w
	aK = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = co
	aL = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b + 303
	cq = *(*int32)(unsafe.Add(a, _consts[85]))
	if cq != 2 {
		goto ae
	}
	Fn4273(m, aL)
	a = m.M
	cr = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = aK
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if cs == cr {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = w + 16
ad:
	ct = *(*int32)(unsafe.Add(a, _consts[86]))
	if cm == ct {
		goto A
	}
	S = b + 224
	aM = 0
	cu = m.G0
	aN = 48
	h = cu - aN
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(aM)
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(cv)
	Fn11411(m, h+36, h+47)
	a = m.M
	dl = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(S))) = do
	m.G0 = h + aN
af:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	U = b + 224
	dp = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	goto c
aa:
	Fn8670(m, cc, q+8)
	a = m.M
	goto o
ab:
	j = b + 80
	cw = m.G0
	d = cw - 96
	m.G0 = d
	V = Fn1654(m, n)
	a = m.M
	if V != -1 {
		goto ag
	}
	W = Fn4125(m)
	a = m.M
	if W != 0 {
		goto ah
	}
	ab = 19642038
q:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = d + 64
	cA = Fn8815(m, d+76, ab, 38)
	a = m.M
	if cA != 0 {
		goto ai
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cB
	dx = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dx
	X = Fn12722(m, 12)
	a = m.M
	if X == 0 {
		goto aj
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cC
	dy = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(X))) = dy
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = X
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(aP)
	ac = aQ
r:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ac)
	m.G0 = d + 96
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if cD != 1 {
		goto ak
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
al:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	if aS != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
	goto c
ac:
	x = b + 224
	T = Fn12722(m, 8)
	a = m.M
	if T != 0 {
		goto am
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn11406(m, w+4)
	a = m.M
	goto p
am:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(T))) = 19765396
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+28)) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aO)
	goto af
aj:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn8600(m, 20089860, 55, d+95, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(V)
	ac = 0
	goto r
ao:
	Fn8570(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if 0 <= V {
		goto ap
	}
	ab = 19642038
	goto q
ah:
	cx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cy = *(*int32)(unsafe.Add(a, _consts[85]))
	if cy == 2 {
		goto aq
	}
	Fn8564(m, d+95)
	a = m.M
aq:
	cz = *(*int32)(unsafe.Add(a, _consts[86]))
	if cx == cz {
		goto ao
	}
	z = d + 32
	Fn8565(m, z, W)
	a = m.M
	dt = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dw
	ac = 1
	goto r
ap:
	if uint32(V) <= 255 {
		goto an
	}
	ab = 19642000
	goto q
ak:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	A = 0
	Fn10162(m, b, an, b9, cE, A, A, A, A, A)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(b)))
	if cF != 1 {
		goto Y
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto al
}
func Fn10514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ax, b, ay, t, c, O, P, az, aA, i, aB, j, k, u, Q, e int32
	var R, aC, v, w, x, y, S, z, T, U, aD, V, aE, aF, A, l int32
	var W, g, h, aG, B, aH, aI, X, Y, C, aJ, Z, aa, D, aK, aL int32
	var n, ab, aM, aN, o, aO, aP, aQ, E, d, ac, ad, aR, aS, p, aT int32
	var q, r, F, ae, f, af, aU, G, H, I, J, ag, K, ah, ai, aj int32
	var L, ak, s, aV, aW, al, am, an, aX, aY, ao, aZ, a0, a1, N, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int64
	var bj, bk, ap, aq, ar, as, bl, bm, bn, bo, bp, at, au, av, aw, bq int64
	var br, bs, bt, bu, bv, bw, bx int64
	var by, bz float64
	_, _ = aD, aO
	ax = m.G0
	b = ax - 256
	m.G0 = b
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ay == -2147483642 {
		goto m
	}
	t = Fn12723(m, 72)
	a = m.M
	if t == 0 {
		goto n
	}
	c = b + 56
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if O < 0 {
		goto o
	}
	P = 3
p:
	switch P {
	default:
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
b:
	U = b + 184
	Fn10560(m, U, b+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -1
	aD = 0
	a4 = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a4
	a5 = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	a6 = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	a7 = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a7
	a8 = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = a8
	base.MemoryCopy(m, t, U, int32(72))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = b + 256
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = *(*int32)(unsafe.Add(a, uint32(A+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W != 0 {
		goto x
	}
	g = b + 32
	h = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 19581008
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = a9
	aG = *(*int32)(unsafe.Add(a, uint32(A+12)))
	Fn10586(m, b+8, aG, l, b+184)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if ba != 1 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aH
	bb = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = be
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	goto a
z:
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aF)
	goto e
n:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if aE == 2 {
		goto z
	}
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	goto b
f:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8633(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8633(m, 4, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
	if T < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
	if 0 <= S {
		goto A
	}
	goto f
u:
	Q = -1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aC != Q {
		goto D
	}
	w = R
	x = Q
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	by = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = by
	goto b
s:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 0 {
		goto E
	}
	u = 4
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a3
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(az)
	goto b
o:
	P = O ^ -2147483648
	goto p
E:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = i << 2
	k = Fn12722(m, j)
	a = m.M
	if k == 0 {
		goto C
	}
	if j == 0 {
		u = k
		goto h
	}
	base.MemoryCopy(m, k, aB, j)
	u = k
	goto h
D:
	if e == 0 {
		w = 1
		x = 0
		goto g
	}
	v = Fn12722(m, e)
	a = m.M
	if v == 0 {
		goto B
	}
	if e == 0 {
		goto F
	}
	base.MemoryCopy(m, v, R, e)
F:
	w = v
	x = e
	goto g
G:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	N = b + 160
	bu = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bx
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2
	goto a
i:
	aK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	bk = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bk
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aL == 0 {
		goto J
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(n) < uint32(ab) {
		goto K
	}
J:
	Fn8744(m, b+184, b+96, 19581016)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aM == 0 {
		goto L
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = as
	bl = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = ar
	bm = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = aq
	bn = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = ap
	bo = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bo
	aN = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aN
	goto a
x:
	X = b + 144
	Y = 4
	C = X | Y
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 19581008
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	*(*uint8)(unsafe.Add(a, uint32(b)+220)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = W + 8
	bj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	Z = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn10587(m, X, b+184, Z, Z+l<<(uint(Y)%32))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aa != -1 {
		goto I
	}
	D = C
	goto i
y:
	if B == -1 {
		D = h
		goto i
	}
	bf = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bi
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	goto a
L:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ao = 1
	Fn8789(m, b+56, aY, 0, ao)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aZ != ao {
		goto M
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = aw
	bq = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = av
	br = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = au
	bs = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = at
	bt = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bt
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a0
	goto a
K:
	o = Fn12723(m, 5)
	a = m.M
	if o == 0 {
		goto H
	}
	aO = 0
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	E = Fn12723(m, 72)
	a = m.M
	if E == 0 {
		goto G
	}
	d = b + 56
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac < 0 {
		goto N
	}
	ad = 3
O:
	switch ad {
	default:
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	case 5:
		goto T
	case 6:
		goto U
	case 7:
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
c:
	ai = b + 184
	Fn10560(m, ai, b+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 23622320153
	base.MemoryCopy(m, E, ai, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	aj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto W
	}
	L = aj
	ak = n
X:
	s = *(*int32)(unsafe.Add(a, uint32(L)))
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[83]))
	if aV < aW {
		goto Y
	}
	Fn8601(m, s)
	a = m.M
d:
	an = ak + -1
	if an != 0 {
		L = L + 4
		ak = an
		goto X
	}
W:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aX == 0 {
		goto a
	}
	Fn12726(m, aj)
	a = m.M
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	goto c
j:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn8633(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8633(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
	if ah < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	goto c
U:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
	if 0 <= ag {
		goto Z
	}
	goto j
T:
	ae = -1
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if aU != ae {
		goto ac
	}
	H = af
	I = ae
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	bz = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = bz
	goto c
R:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto ad
	}
	F = 4
l:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bp
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(aR)
	goto c
N:
	ad = ac ^ -2147483648
	goto O
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = p << 2
	r = Fn12722(m, q)
	a = m.M
	if r == 0 {
		goto ab
	}
	if q == 0 {
		F = r
		goto l
	}
	base.MemoryCopy(m, r, aT, q)
	F = r
	goto l
ac:
	if f == 0 {
		H = 1
		I = 0
		goto k
	}
	G = Fn12722(m, f)
	a = m.M
	if G == 0 {
		goto aa
	}
	if f == 0 {
		goto ae
	}
	base.MemoryCopy(m, G, af, f)
ae:
	H = G
	I = f
	goto k
Y:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto d
	}
	Fn2144(m, s)
	a = m.M
	goto d
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a1
	goto a
}
func Fn10714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a7, b, a8, a9, ac, ba, bb, bc, h, bd, be, bf, s, ad, ae, bg int32
	var bh, bi, bj, f, bk, bl, af, C, bm, bn, bo, bp, t, ag, ah, bq int32
	var br, bs, bt, D, ai, bu, aj, e, bv, u, E, ak, g, al, bw, i int32
	var bx, j, by, am, bz, bA, bB, an, ao, bC, bD, N, bE, O, ap, w int32
	var aq, ar, bF, bG, bH, bI, bJ, bK, bL, bM, bN, as, bO, k, at, P int32
	var bP, au, Q, R, bQ, F, bR, av, bS, x, aw, ax, y, G, ay, az int32
	var aA, S, aB, bT, bU, aC, aD, bV, z, bW, bX, bY, bZ, b0, l, H int32
	var aE, aF, aG, aH, b1, b2, d, n, I, T, J, b3, v, U, aI, b4 int32
	var A, b5, aJ, aK, o, p, q, V, aL, W, X, aM, aN, aO, Y, aP int32
	var b6, aQ, Z, aa, aR, aS, r, aT, b7, c, b8, b9, K, ca, aU, aV int32
	var aW, aX, aY, aZ, B, a0, a1, cb, cc, cd, ce, cf, a2, a3, cg, ch int32
	var L, a4, a5, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, ab, a6, cw, cx int64
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK float64
	a7 = m.G0
	b = a7 - 160
	m.G0 = b
	if -1 < l3 {
		goto y
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a9, 16907809)
	a = m.M
	h = a8
e:
	if h == 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, _consts[113]))
	if bd == 2 {
		goto A
	}
	be = 0
	bf = m.G0
	s = bf - 16
	m.G0 = s
	ad = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = be
	ae = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b + 159
	bg = *(*int32)(unsafe.Add(a, _consts[113]))
	if bg != 2 {
		goto B
	}
	Fn4273(m, ae)
	a = m.M
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = ad
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bi == bh {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = s + 16
A:
	bj = *(*int32)(unsafe.Add(a, _consts[114]))
	f = Fn862(m, bj, h)
	a = m.M
	if f != 0 {
		goto C
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[0]))
	af = bl + 88
	C = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bk
	if C == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bn = *(*int32)(unsafe.Add(a, _consts[85]))
	if bn == 2 {
		goto E
	}
	bo = 0
	bp = m.G0
	t = bp - 16
	m.G0 = t
	ag = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bo
	ah = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b + 159
	bq = *(*int32)(unsafe.Add(a, _consts[85]))
	if bq != 2 {
		goto F
	}
	Fn4273(m, ah)
	a = m.M
	br = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = ag
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bs == br {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = t + 16
E:
	bt = *(*int32)(unsafe.Add(a, _consts[86]))
	if bm == bt {
		goto G
	}
	D = b + 120
	ai = 0
	bu = m.G0
	aj = 48
	e = bu - aj
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ai)
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bv)
	Fn11411(m, e+36, e+47)
	a = m.M
	ck = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = cn
	m.G0 = e + aj
	co = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cr
H:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cv
	g = *(*int32)(unsafe.Add(a, _consts[40]))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
I:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if bw == 3 {
		goto J
	}
	i = b + 112
	bx = m.G0
	j = bx - 16
	m.G0 = j
	by = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(am)
	if by != am {
		goto l
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bz
	bB = Fn4272(m)
	a = m.M
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(an)
	if an == ao {
		goto K
	}
	Fn4273(m, bB)
	a = m.M
	bC = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = bA
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bD == bC {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	ab = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if ab == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = ab
	N = *(*int32)(unsafe.Add(a, _consts[115]))
	if 2 < uint32(N) {
		goto M
	}
	bE = Fn11390(m, N)
	a = m.M
	w = bE
N:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + -1
	a6 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if aq != 1 {
		goto O
	}
	Fn11391(m, w)
	a = m.M
O:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a6
	if ab == a6 {
		goto P
	}
L:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ar)
	bF = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = ar
	bG = Fn4272(m)
	a = m.M
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if bH == 3 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	Fn11404(m, b+140, j+8)
	a = m.M
Q:
	Fn4273(m, bG)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = bF
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if bJ == bI {
		goto R
	}
	Fn8563(m)
	a = m.M
R:
	bK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bK != 1 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bL != 0 {
		goto m
	}
	m.G0 = j + 16
	as = b + 136
S:
	bO = *(*int32)(unsafe.Add(a, uint32(as)))
	k = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = at + 1
T:
	P = 0
	if k == P {
		l = P
		goto a
	}
	if g == 0 {
		l = P
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	au = *(*int32)(unsafe.Add(a, uint32(bP+84)))
	if au&67108864 == 0 {
		goto U
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = Fn3721(m, R, 2)
	a = m.M
	if bQ == Q {
		goto V
	}
	F = R + 88
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	av = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = av
	bS = *(*int32)(unsafe.Add(a, _consts[116]))
	x = Fn3052(m, 16924155)
	a = m.M
	if x == av {
		goto f
	}
	Fn4107(m, R, bS, x)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto f
	}
	Fn2144(m, x)
	a = m.M
f:
	y = 0
	Fn4119(m, 16924106, y)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bR
	if G == y {
		l = y
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ay {
		l = y
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = az
	if az != 0 {
		l = y
		goto a
	}
	Fn2144(m, G)
	a = m.M
	H = 0
g:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto n
	}
	Fn2144(m, k)
	a = m.M
n:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto o
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto o
	}
	Fn2144(m, g)
	a = m.M
o:
	if H != 0 {
		goto W
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cy
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = 1
	p = b2
	q = b1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	cE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cG
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a1 == -1 {
		L = a0
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+49))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+11)) = cc
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+40))
	cK = *(*float64)(unsafe.Add(a, uint32(b)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto p
	}
	Fn2144(m, h)
	a = m.M
p:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+11))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+33)) = ch
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(cd)
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = cJ
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1
X:
	m.G0 = b + 160
	return
Y:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if l2 != 0 {
		ac = 0
		ba = Fn3050(m, l2, l3, 1, ac, ac)
		a = m.M
		h = ba
		goto e
	}
	if l3 == 0 {
		h = 20275416
		goto e
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bc, 16907861)
	a = m.M
	h = bb
	goto e
B:
	Fn10478(m, s+4)
	a = m.M
	goto j
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto r
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto r
	}
	Fn2144(m, h)
	a = m.M
r:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if ci != 2 {
		goto aa
	}
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(cj)
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	goto X
C:
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if V == 20158236 {
		goto s
	}
	aL = 20158236
	W = *(*int32)(unsafe.Add(a, uint32(V+172)))
	if W != 0 {
		goto ab
	}
	X = V
ac:
	if X != aL {
		goto ad
	}
	aa = 1
t:
	if aa != 0 {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, _consts[117]))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = aR + 1
ae:
	aS = 16
	r = b + aS
	aT = 20158236
	b7 = m.G0
	c = b7 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 8
	b8 = Fn9156(m, c+aS, c+44)
	a = m.M
	if b8 != 0 {
		goto af
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b9
	cH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cH
	K = Fn12722(m, 12)
	a = m.M
	if K == 0 {
		goto ag
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ca
	cI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(K))) = cI
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+36)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = K
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	aW = *(*int32)(unsafe.Add(a, _consts[117]))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, _consts[117])) = aX
	if aX != 0 {
		goto u
	}
	Fn2144(m, aT)
	a = m.M
u:
	m.G0 = c + 64
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ == 0 {
		goto v
	}
	goto h
D:
	u = b + 80
	E = Fn12722(m, 8)
	a = m.M
	if E != 0 {
		goto ah
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn11406(m, t+4)
	a = m.M
	goto k
ah:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(E))) = 19765396
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ak)
	goto H
J:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bM != 1 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bN != 0 {
		goto q
	}
	as = b + 136
	goto S
m:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn11405(m, j, j+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn10203(m, j+8, 17063712, 20103702, 20103736)
	a = m.M
	goto w
M:
	O = N + -8
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
	if ap <= -1 {
		goto w
	}
	w = O
	goto N
a:
	H = l
	goto g
U:
	aD = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aD+87))))
	if bV&64 != 0 {
		goto ai
	}
	z = k
aj:
	bW = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+84)))
	if -1 < bX {
		goto d
	}
	if -1 < au {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if bY&1073741824 == 0 {
		goto d
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if bZ&64 == 0 {
		goto d
	}
	b0 = Fn2627(m, z, g)
	a = m.M
	H = b0
	goto g
V:
	aA = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aA < 1 {
		l = Q
		goto a
	}
	S = g + 16
	aB = aA
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	bU = Fn4118(m, k, bT)
	a = m.M
	if bU != 0 {
		goto al
	}
	aC = aB + -1
	if aC == 0 {
		l = Q
		goto a
	}
	S = S + 4
	aB = aC
	goto ak
al:
	H = 1
	goto g
d:
	l = base.B2i32(z == g)
	goto a
ai:
	z = aD
	goto aj
W:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto Z
	}
	n = 1
	if l3 == 0 {
		T = n
		goto x
	}
	I = Fn12723(m, l3)
	a = m.M
	if I == 0 {
		goto Y
	}
	if l3 == 0 {
		T = I
		goto x
	}
	base.MemoryCopy(m, I, l2, l3)
	T = I
x:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	J = 0
	cz = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cz
	cA = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cB
	cC = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cC
	cD = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cD
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b3 == J {
		o = J
		p = d
		q = n
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	U = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if U == 0 {
		goto am
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if aI == 0 {
		goto an
	}
	m.T0[aI].(func(*base.Module, int32))(m, U)
	a = m.M
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if b4 == 0 {
		o = J
		p = d
		q = n
		goto b
	}
	Fn12726(m, U)
	a = m.M
	o = J
	p = d
	q = n
	goto b
am:
	A = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[83]))
	if !(A < b5) {
		Fn8601(m, v)
		a = m.M
		o = A
		p = d
		q = n
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		o = A
		p = d
		q = n
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		o = A
		p = d
		q = n
		goto b
	}
	Fn2144(m, v)
	a = m.M
	o = A
	p = d
	q = n
	goto b
v:
	Fn2144(m, f)
	a = m.M
	goto h
s:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		L = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	if B == 1073741823 {
		L = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		L = f
		goto c
	}
	goto v
i:
	aa = Z
	goto t
ab:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if aO < 1 {
		Z = aN
		goto i
	}
	Y = W + 16
	aP = aO
ao:
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b6 == aL {
		goto ap
	}
	aQ = aP + -1
	if aQ == 0 {
		Z = aN
		goto i
	}
	Y = Y + 4
	aP = aQ
	goto ao
aq:
	Z = 0
	goto i
ad:
	aM = *(*int32)(unsafe.Add(a, uint32(X+128)))
	if aM != 0 {
		X = aM
		goto ac
	}
	goto aq
ap:
	aa = 1
	goto t
ag:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn8600(m, 20089860, 55, c+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, b, N, O, P, Q, f, g, B, am, an, ao, R, C, h, S int32
	var T, ap, r, s, aq, ar, U, i, as, at, V, au, av, aw, ax, ay int32
	var j, D, W, az, aA, aB, X, Y, o, E, t, aC, u, F, aD, aE int32
	var v, aF, Z, p, G, aG, aH, aI, w, x, aJ, aK, q, aL, aa, y int32
	var H, ab, ac, I, z, J, k, aM, aN, aO, l, K, ad, aP, aQ, aR int32
	var ae, af, aS, aT, aU, n, aV, c, aW, d, A int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, e, ag, ah, L, ai, a6, a7 int64
	var a8, a9, ba, aj, ak, bb int64
	_, _ = ap, aL
	al = m.G0
	b = al - 128
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn11270(m, b+72, N, O, P, l2, l3)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == -1 {
		goto j
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(am)
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b)+85)))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32((l2+-48)&255) < 10 {
		goto f
	}
	R = l2 & 255
	switch R + -73 {
	case 0, 5:
		goto f
	case 1, 2, 3, 4:
		goto k
	default:
	}
	if R == 45 {
		goto f
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11
	switch B + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	m.G0 = b + 128
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	goto a
n:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bb
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	goto a
o:
	aW = m.G0
	d = aW - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19761144
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 127
	ak = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ak)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ak)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aV = m.G0
	c = aV - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19761144
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 127
	aj = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aj)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aj)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aU = m.G0
	n = aU - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 13
	*(*int32)(unsafe.Add(a, uint32(n))) = 19759516
	Fn11408(m, b+80)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(n)
	Fn8594(m, 16963262, n+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8571(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8672(m, 19631636, 43, 19761072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aS)
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ao
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	goto a
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	if uint32(f) < uint32(g) {
		goto g
	}
	if uint32(O) < uint32(f) {
		goto g
	}
	h = f - g
	S = N + g
	T = 1
	if Q&T != 0 {
		goto s
	}
	ap = base.B2i32(f == g)
	if f == g {
		s = T
		goto h
	}
	r = Fn12723(m, h)
	a = m.M
	if r == 0 {
		goto r
	}
	if h == 0 {
		s = r
		goto h
	}
	base.MemoryCopy(m, r, S, h)
	s = r
h:
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if aq == 3 {
		V = 20515072
		goto t
	}
	ar = m.G0
	U = 16
	i = ar - U
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 19760720
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	Fn8573(m, b+72, 20515032, 4943, 19759516, 13, i+4)
	a = m.M
	m.G0 = i + U
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as != 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	V = at
t:
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn8599(m, b+72, 20217688, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 1 {
		goto u
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a0
	if f != g {
		Fn12726(m, s)
		a = m.M
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 112
	aw = Fn8814(m, b+72, b+8)
	a = m.M
	if aw != 0 {
		goto p
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+116))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if D == 0 {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if W == 0 {
		goto w
	}
	m.T0[W].(func(*base.Module, int32))(m, D)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if az != 0 {
		Fn12726(m, D)
		a = m.M
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
s:
	Fn11262(m, b+72, S, h, 0, l2, l3)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+80))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == -3 {
		goto n
	}
	switch t + 2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	Fn8835(m, b+72, b+8)
	a = m.M
	if t != 0 {
		Fn12726(m, E)
		a = m.M
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aG != 0 {
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = aH
	goto d
u:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	A = o
	goto d
v:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[83]))
	if !(aA < aB) {
		Fn8601(m, j)
		a = m.M
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
	goto b
z:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 112
	aM = Fn8814(m, b+8, b+72)
	a = m.M
	if aM != 0 {
		goto o
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+116))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aO == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if ad == 0 {
		goto B
	}
	m.T0[ad].(func(*base.Module, int32))(m, K)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aP != 0 {
		Fn12726(m, K)
		a = m.M
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
y:
	if 1029 < uint64(e+5) {
		goto C
	}
	k = base.I32_wrap_i64(e)<<4 + 20252432
e:
	if k != 0 {
		A = k
		goto d
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aC = 0
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	F = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	if F == aC {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[77]))) = aE + -1
	p = F
i:
	Fn2197(m, p)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(p+8))) = base.F64_reinterpret_i64(e)
	G = p
E:
	if G != 0 {
		A = G
		goto d
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	v = Fn2372(m, 16)
	a = m.M
	if v == 0 {
		aF = Fn4137(m)
		a = m.M
		G = aF
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 20182860
	Z = *(*int32)(unsafe.Add(a, _consts[87]))
	if 1073741823 < Z {
		p = v
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = Z + 1
	p = v
	goto i
C:
	if 2147483646 < uint64(e+1073741823) {
		goto F
	}
	aI = 0
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	if x == aI {
		goto G
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16]))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[17]))) = aK + -1
	Fn2197(m, x)
	a = m.M
	y = x
H:
	H = base.I32_wrap_i64(e)
	ab = H >> 31
	*(*int32)(unsafe.Add(a, uint32(y+12))) = H ^ ab - ab
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(y+ac))) = int32(uint32(H)>>30)&2 | ac
	k = y
	goto e
F:
	ag = e >> 63
	ah = e ^ ag - ag
	if uint64(ah) < 1152921504606846976 {
		goto I
	}
	I = 3
J:
	z = Fn1646(m, I)
	a = m.M
	if z != 0 {
		goto K
	}
	k = 0
	goto e
G:
	q = Fn2372(m, 16)
	a = m.M
	if q == 0 {
		aL = Fn4137(m)
		a = m.M
		k = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20189268
	aa = *(*int32)(unsafe.Add(a, _consts[124]))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = aa + 1
L:
	Fn2197(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 1
	y = q
	goto H
K:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = I<<3 | base.I32_wrap_i64(int64(uint64(e)>>62))&2
	J = z + 12
	L = ah
M:
	*(*int32)(unsafe.Add(a, uint32(J))) = base.I32_wrap_i64(L) & 1073741823
	ai = int64(uint64(L) >> 30)
	if ai != 0 {
		J = J + 4
		L = ai
		goto M
	}
	k = z
	goto e
I:
	I = 2
	goto J
A:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[83]))
	if !(aQ < aR) {
		Fn8601(m, l)
		a = m.M
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
	goto c
m:
	if g == 0 {
		goto a
	}
	Fn12726(m, f)
	a = m.M
	goto a
l:
	if g == 0 {
		goto a
	}
	Fn12726(m, f)
	a = m.M
	goto a
	goto a
}
func Fn11368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a0, b, w, x, a1, Y, y, Z, aq, ar, as, z, A, a2, B, aa int32
	var e, h, r, ab, at, a3, C, D, a4, au, s, E, a5, F, a6, p int32
	var ac, av, aw, a7, ax, ad, ay, ae, a8, a9, ba, bb, bc, bd, G, az int32
	var aA, af, be, aB, i, H, ag, t, I, u, aC, bf, J, K, bg, aD int32
	var v, ah, bh, c, aE, aF, aG, ai, aH, aI, aJ, aj, aK, bi, L, bj int32
	var q, ak, aL, bk, aM, al, bl, bm, bn, bo, bp, am, aN, f, an, aO int32
	var aP, N, O, bq, j, br, k, l, ao, P, aQ, bs, Q, R, bt, aR int32
	var g, ap, aS, aT, bu, n, bv, S, T, aU, d, aV, aW, bw, o, bx int32
	var aX, aY, U, V, W int32
	var by, X, aZ int64
	a0 = m.G0
	b = a0 - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == -1 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = a1
	h = x
	r = w
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if l3&255 != 0 {
		aB = x
		i = e
		goto j
	}
	ab = 0
	if e == ab {
		d = ab
		goto c
	}
	at = e << 2
	a3 = *(*int32)(unsafe.Add(a, uint32(h+at+-4)))
	if a3 == 0 {
		goto r
	}
	d = e
c:
	if uint32(int32(uint32(r)>>2)) <= uint32(d) {
		U = h
		V = r
		W = d
		goto d
	}
	if uint32(r) < uint32(d) {
		goto s
	}
	if r != 0 {
		goto t
	}
	U = h
	V = 0
	W = d
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = V
a:
	m.G0 = b + 32
	return
k:
	aY = 0
	U = aX
	V = aY
	W = aY
	goto d
l:
	if 4294967293 < uint32(w+-1) {
		goto a
	}
	Fn12726(m, aU)
	a = m.M
	goto a
e:
	ao = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == ao {
		g = ao
		goto f
	}
	aQ = k << 2
	bs = *(*int32)(unsafe.Add(a, uint32(l+aQ+-4)))
	if bs == 0 {
		goto u
	}
	g = k
f:
	if uint32(g) < uint32(int32(uint32(P)>>2)) {
		goto v
	}
	S = P
	T = l
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	if l2 == 0 {
		goto a
	}
	aU = aB
	goto l
b:
	if uint32(f) < uint32(int32(uint32(I)>>2)) {
		goto w
	}
	N = I
	O = t
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	aU = Y
	goto l
x:
	Fn8571(m, 4, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
	goto a
A:
	aE = 2
	aF = 31
	aG = 0
	ai = l2 << (uint(aE) % 32)
	aH = aG
B:
	aI = H + ai
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = int32(int64(aJ<<(uint(l3&aF)%32)) | int64(aH))
	aj = int32(uint32(aJ) >> (uint((aG-l3)&aF) % 32))
	aK = ai + 4
	if i<<(uint(aE)%32) != aK {
		ai = aK
		aH = aj
		goto B
	}
	if aj == 0 {
		k = i
		l = H
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != bi {
		am = H
		goto m
	}
	L = b + 8
	bj = m.G0
	q = bj - 16
	m.G0 = q
	ak = 4
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aM = aL << 1
	if uint32(ak) < uint32(aM) {
		goto C
	}
	al = ak
D:
	Fn11364(m, q+ak, aL, bk, al)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bl != 1 {
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, bm, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	v = 0
	ah = 19761980
	bh = m.G0
	c = bh - 32
	m.G0 = c
	if uint32(v) < uint32(l2) {
		goto G
	}
	X = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l2) <= uint32(v) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ag = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u == ag {
		f = ag
		goto b
	}
	aC = u << 2
	bf = *(*int32)(unsafe.Add(a, uint32(t+aC+-4)))
	if bf == 0 {
		goto J
	}
	f = u
	goto b
j:
	if uint32(i) < uint32(l2) {
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l2 != i {
		goto A
	}
	k = l2
	l = H
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	s = *(*int32)(unsafe.Add(a, uint32(y)+8))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(s) <= uint32(Z+E) {
		goto L
	}
	F = b + 20
	a6 = m.G0
	p = a6 - 16
	m.G0 = p
	ac = s + 1
	if uint32(s) <= uint32(ac) {
		goto M
	}
	av = 0
	Fn8633(m, av, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	C = at
	D = e & 1073741823
N:
	if C == 0 {
		d = ab
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+-4+C)))
	if a4 == 0 {
		C = C + -4
		D = D + -1
		goto N
	}
	if uint32(D) < uint32(e) {
		goto O
	}
	au = e
P:
	d = au
	goto c
Q:
	if l3&255 != 0 {
		goto z
	}
	aX = 4
	goto k
p:
	A = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if A == 0 {
		goto Q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x+4)))
	B = A << 2
	aa = Fn12723(m, B)
	a = m.M
	if aa == 0 {
		goto x
	}
	if B == 0 {
		goto R
	}
	base.MemoryCopy(m, aa, a2, B)
R:
	e = A
	h = aa
	r = A
	goto q
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == -1 {
		goto S
	}
	y = l1
T:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 536870910 <= uint32(Z) {
		goto y
	}
	aq = 2
	ar = Z + aq
	as = ar << (uint(aq) % 32)
	z = Fn12723(m, as)
	a = m.M
	if z != 0 {
		goto K
	}
	Fn8571(m, 4, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	y = Y
	goto T
O:
	au = D
	goto P
i:
	by = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af + s
	if l3&255 == 0 {
		goto I
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = Y
	i = be
	goto j
n:
	aA = s << 2
	if aA == 0 {
		af = G
		goto i
	}
	base.MemoryCopy(m, az+G<<2, a5, aA)
	af = G
	goto i
L:
	if s == 0 {
		af = E
		goto i
	}
	G = E
	az = z
	goto n
U:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = bd
	az = bc
	goto n
M:
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ax = aw << 1
	if uint32(ac) < uint32(ax) {
		goto V
	}
	ad = ac
W:
	ay = 4
	if uint32(ay) < uint32(ad) {
		goto X
	}
	ae = ay
Y:
	Fn11364(m, p+4, aw, a7, ae)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a8 != 1 {
		goto Z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, a9, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ad = ax
	goto W
X:
	ae = ad
	goto Y
Z:
	bb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bb
	m.G0 = p + 16
	goto U
J:
	J = aC
	K = u & 1073741823
aa:
	if J == 0 {
		f = ag
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t+-4+J)))
	if bg == 0 {
		J = J + -4
		K = K + -1
		goto aa
	}
	if uint32(K) < uint32(u) {
		goto ab
	}
	aD = u
ac:
	f = aD
	goto b
ab:
	aD = K
	goto ac
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	aZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aZ | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aZ | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(am+i<<2))) = aj
	aN = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	k = aN
	l = am
	goto e
ad:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = bp
	goto m
C:
	al = aM
	goto D
E:
	bo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = al
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bo
	m.G0 = q + 16
	goto ad
ae:
	Fn8571(m, 4, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bq = m.G0
	j = bq - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19771872
	br = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(br)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19771908
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if uint32(I) < uint32(f) {
		goto af
	}
	an = 0
	if I == an {
		N = an
		O = t
		goto h
	}
	if f == 0 {
		Fn12726(m, t)
		a = m.M
		N = an
		O = 4
		goto h
	}
	aO = f << 2
	aP = Fn12728(m, t, aO)
	a = m.M
	if aP == 0 {
		goto ae
	}
	N = f
	O = aP
	goto h
u:
	Q = aQ
	R = k & 1073741823
ag:
	if Q == 0 {
		g = ao
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l+-4+Q)))
	if bt == 0 {
		Q = Q + -4
		R = R + -1
		goto ag
	}
	if uint32(R) < uint32(k) {
		goto ah
	}
	aR = k
ai:
	g = aR
	goto f
ah:
	aR = R
	goto ai
v:
	if uint32(P) < uint32(g) {
		goto aj
	}
	ap = 0
	if P == ap {
		S = ap
		T = l
		goto g
	}
	if g != 0 {
		goto ak
	}
	Fn12726(m, l)
	a = m.M
	S = ap
	T = 4
	goto g
aj:
	bu = m.G0
	n = bu - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19771872
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(bv)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19771908
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn11145(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aS = g << 2
	aT = Fn12728(m, l, aS)
	a = m.M
	if aT != 0 {
		S = g
		T = aT
		goto g
	}
	Fn8571(m, 4, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn8571(m, 4, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bw = m.G0
	o = bw - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 19771872
	bx = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19771908
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn11145(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if d == 0 {
		Fn12726(m, h)
		a = m.M
		aX = 4
		goto k
	}
	aV = d << 2
	aW = Fn12728(m, h, aV)
	a = m.M
	if aW == 0 {
		goto al
	}
	U = aW
	V = d
	W = d
	goto d
}
func Fn11819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, V, W, X, z, s, Y, Z, aa, A, ab, B, q, c, d int32
	var l, C, ac, ad, t, D, E, F, G, o, ae, u, H, I, af, p int32
	var J, ag, K, L, ah, ai, N, O, P, v, Q, aj, r, ak, al, w int32
	var am, e, an, ao, R, x, ap, n, aq, ar, as, f, at, au, g, av int32
	var aw, h, ax, ay, i, az, y, aA, j, aB, aC, k, aD int32
	var aE, aF, aG, aH, aI, aJ, S, T int64
	U = m.G0
	b = U - 64
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	if V == 0 {
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if W == 1 {
		goto i
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aE^2|aF == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if X == 2 {
		goto j
	}
	Fn11704(m, b, l1, l2+216, l3)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z != 2 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 2 <= uint32(Y) {
		goto l
	}
	Fn12726(m, s)
	a = m.M
d:
	Fn11706(m, l0, l1, l2, l3)
	a = m.M
a:
	m.G0 = b + 64
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	T = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4630))<<(uint(T)%64) | base.I64_extend_i32_u(b+60)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4956))<<(uint(T)%64) | base.I64_extend_i32_u(b+28)
	aC = m.G0
	k = aC - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 16778523
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if uint32(c) < uint32(y) {
		goto b
	}
	if uint32(y+1) < uint32(d) {
		goto b
	}
	aA = m.G0
	j = aA - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 145
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19771924
	aB = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19772028
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+28)
	ay = m.G0
	i = ay - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 16779917
	az = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aw = m.G0
	h = aw - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19767312
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+60)
	au = m.G0
	g = au - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 16779917
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8672(m, 19631636, 43, 19772744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	S = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4630))<<(uint(S)%64) | base.I64_extend_i32_u(b+60)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4956))<<(uint(S)%64) | base.I64_extend_i32_u(b+28)
	as = m.G0
	f = as - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 16778523
	at = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8672(m, 19631636, 43, 19772044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+1712))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+1716))
	ab = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = aa + (ab+-1)&-8 + 8
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	C = *(*int32)(unsafe.Add(a, uint32(A)+20))
	m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b, B, q, c, d, l)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac != 1 {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if ad&1 == 0 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if uint32(c) < uint32(t) {
		goto b
	}
	if uint32(t+1) < uint32(d) {
		goto b
	}
	Fn8594(m, 19779544, 81, 19772060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	goto a
t:
	if u&1 != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if ao == 2 {
		goto n
	}
	Fn11704(m, b, l1, l2+216, l3)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = m.G0
	n = ap - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32(aq) < 2 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(n+4)
	Fn8594(m, 16779917, n+8, 19777360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if uint32(c) < uint32(l) {
		goto e
	}
	if uint32(l+1) < uint32(p) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	J = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if ag == J {
		goto q
	}
	K = l2 + 216
	L = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(L)+354)))
	if ah != 1 {
		N = 0
		goto x
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(L)+355)))
	N = ai
x:
	Fn11534(m, b+40, l1, K, b)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if P == 2 {
		r = O
		goto y
	}
	if P != 1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if N&1 == 0 {
		w = v
		goto g
	}
	Fn11533(m, b+28, b, O, v, v, l1, K)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Q != 2 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = aj
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 2 <= uint32(ak) {
		goto p
	}
	Fn12726(m, r)
	a = m.M
	Fn11706(m, l0, l1, l2, l3)
	a = m.M
	goto a
A:
	Fn8672(m, 19631636, 43, 19772012)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
s:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)))
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aH^2|aI == 0 {
		goto m
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	E = 0
	F = d
B:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if uint32(c) < uint32(o) {
		goto b
	}
	if uint32(o+1) < uint32(d) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if ae == 2 {
		goto r
	}
	Fn11702(m, b+40, l1+656, l2+408, b, E)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if H == 2 {
		goto t
	}
	if H&1 != 0 {
		goto w
	}
	if uint32(l) <= uint32(F) {
		goto c
	}
	if G == -1 {
		goto A
	}
	I = G + 1
	m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b, B, q, c, I, l)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if af != 0 {
		E = o
		F = I
		goto B
	}
	goto c
f:
	am = m.G0
	e = am - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 207
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19776256
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19776392
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if uint32(w) < uint32(p) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
z:
	if Q == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = al
	goto g
u:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	goto a
C:
	Fn11706(m, l0, l1, l2, l3)
	a = m.M
	goto a
v:
	Fn12725(m, x)
	a = m.M
	m.G0 = n + 16
	goto C
}
func Fn11912(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aR, b, ab, aS, t, B, ac, ad, ae, d, aT, C, j, c, e, k int32
	var aU, aV, f, D, af, aW, ag, E, aX, aY, aZ, a0, ah, ai, aj, ak int32
	var al, am, u, a1, a2, g, F, an, a3, ao, G, a4, a5, a6, a7, ap int32
	var aq, a8, ar, as, at, au, av, H, aw, v, a9, ba, h, I, ax, bb int32
	var ay, J, bc, bd, be, bf, az, aA, K, aB, bg, bh, i, L, aC, bi int32
	var aD, N, bj, bk, bl, bm, bn, O, aE, w, x, P, aF, aG, aH, l int32
	var n, o, y, q, Q, aI, aJ, aK, aL, z, p, R, A, r, aM, S int32
	var T, U, V, W, X, Y, Z, aa, bo, bp, bq, br, bs, bt, bu, bv int32
	var aN, aO, aP, bw, s, aQ, bx int32
	aR = m.G0
	b = aR - 16
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab == 0 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = ab
	B = aS
q:
	ac = t + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac
	ad = 3
	ae = B + ac<<(uint(ad)%32)
	d = *(*int32)(unsafe.Add(a, uint32(ae)))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	C = B
	j = t<<(uint(ad)%32) + -8
	c = aT
	e = t
r:
	k = e + -1
	if 57343 < uint32(d) {
		goto s
	}
	if 55295 < uint32(c) {
		goto t
	}
s:
	if uint32(d) <= uint32(c) {
		goto u
	}
	if k != 0 {
		t = k
		B = C
		goto q
	}
p:
	bx = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bx)
e:
	m.G0 = b + 16
	return
v:
	Fn8672(m, 19631636, 43, 19830580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Q = c&63 | -128
	aI = int32(uint32(c) >> 6)
	if 2047 < uint32(c) {
		goto w
	}
	aJ = 0
	z = 2
	p = aI | -64
	R = aJ
	A = aJ
	r = Q
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	if l != z {
		goto x
	}
	switch l + -2 {
	default:
		S = 1
		T = b + 12
		U = b + 6
		V = n
		W = p
		X = o
		Y = b + 8
		Z = r
		aa = b + 7
	case 1:
		goto y
	case 2:
		goto z
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bo)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(bv)
	goto e
A:
	P = d&63 | -128
	aF = int32(uint32(d) >> 6)
	if 2047 < uint32(d) {
		goto B
	}
	l = 2
	n = P
	o = aF | -64
	y = H
	q = 0
	goto a
b:
	C = w
	j = j + 8
	c = x
	e = e + 1
	goto r
u:
	aj = 127
	if uint32(aj) < uint32(d) {
		goto C
	}
	if 127 < uint32(c) {
		u = aj
		goto c
	}
C:
	ak = 2047
	if uint32(ak) < uint32(d) {
		goto D
	}
	if 2047 < uint32(c) {
		u = ak
		goto c
	}
D:
	al = 65535
	if uint32(al) < uint32(d) {
		goto E
	}
	if 65535 < uint32(c) {
		u = al
		goto c
	}
E:
	if uint32(c) < 128 {
		goto F
	}
	am = c & -64
	if d&-64 == am {
		goto h
	}
	if d&63 == 0 {
		goto G
	}
	K = 63
i:
	aB = d | K
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != bg {
		O = C
		goto j
	}
	bh = m.G0
	i = bh - 16
	m.G0 = i
	L = 4
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = aC << 1
	if uint32(L) < uint32(aD) {
		goto H
	}
	N = L
I:
	Fn12063(m, i+L, aC, bi, N, 4, 8)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bj != 1 {
		goto J
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, bk, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != aU {
		goto k
	}
	aV = m.G0
	f = aV - 16
	m.G0 = f
	D = 4
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = af << 1
	if uint32(D) < uint32(ag) {
		goto K
	}
	E = D
L:
	Fn12063(m, f+D, af, aW, E, 4, 8)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aX != 1 {
		goto M
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aY, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = ah + j
	*(*int32)(unsafe.Add(a, uint32(ai))) = 57344
	*(*int32)(unsafe.Add(a, uint32(ai+4))) = c
	w = ah
	x = 55295
	goto b
K:
	E = ag
	goto L
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a0
	m.G0 = f + 16
	goto k
N:
	Fn8672(m, 19631636, 43, 19830564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != a9 {
		goto l
	}
	ba = m.G0
	h = ba - 16
	m.G0 = h
	I = 4
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = ax << 1
	if uint32(I) < uint32(ay) {
		goto O
	}
	J = I
P:
	Fn12063(m, h+I, ax, bb, J, 4, 8)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bc != 1 {
		goto Q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, bd, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = c & -4096
	if d&-4096 == as {
		goto m
	}
	if d&4095 == 0 {
		goto R
	}
	K = 4095
	goto i
G:
	ar = 63
	if c&ar != ar {
		v = am
		goto d
	}
	goto h
F:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(d)
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a8)
	goto e
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != a1 {
		goto n
	}
	a2 = m.G0
	g = a2 - 16
	m.G0 = g
	F = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = an << 1
	if uint32(F) < uint32(ao) {
		goto S
	}
	G = F
T:
	Fn12063(m, g+F, an, a3, G, 4, 8)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a4 != 1 {
		goto U
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, a5, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = ap + j
	*(*int32)(unsafe.Add(a, uint32(aq))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = c
	w = ap
	x = u
	goto b
S:
	G = ao
	goto T
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a7
	m.G0 = g + 16
	goto n
m:
	au = c & -262144
	if d&-262144 == au {
		goto o
	}
	if d&262143 == 0 {
		goto V
	}
	K = 262143
	goto i
R:
	at = 4095
	if c&at != at {
		v = as
		goto d
	}
	goto m
o:
	if uint32(d^55296+-1114112) < 4293855232 {
		goto v
	}
	if uint32(c^55296+-1114112) < 4293855232 {
		goto N
	}
	H = 0
	if 128 <= uint32(d) {
		goto A
	}
	aw = 0
	l = 1
	n = aw
	o = d
	y = H
	q = aw
	goto a
V:
	av = 262143
	if c&av != av {
		v = au
		goto d
	}
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = az + j
	*(*int32)(unsafe.Add(a, uint32(aA))) = v
	*(*int32)(unsafe.Add(a, uint32(aA+4))) = c
	w = az
	x = v + -1
	goto b
O:
	J = ay
	goto P
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bf
	m.G0 = h + 16
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	aE = O + j
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB + 1
	*(*int32)(unsafe.Add(a, uint32(aE+4))) = c
	w = O
	x = aB
	goto b
W:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = bn
	goto j
H:
	N = aD
	goto I
J:
	bm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bm
	m.G0 = i + 16
	goto W
B:
	aG = int32(uint32(d) >> 12)
	aH = aF&63 | -128
	if !(uint32(d) <= 65535) {
		l = 4
		n = aG&63 | -128
		o = int32(uint32(d)>>18) | -16
		y = P
		q = aH
		goto a
	}
	l = 3
	n = aH
	o = aG | -32
	y = H
	q = P
	goto a
w:
	aK = int32(uint32(c) >> 12)
	aL = aI&63 | -128
	if !(uint32(c) <= 65535) {
		z = 4
		p = int32(uint32(c)>>18) | -16
		R = Q
		A = aL
		r = aK&63 | -128
		goto f
	}
	z = 3
	p = aK | -32
	R = 0
	A = Q
	r = aL
	goto f
x:
	aN = 0
	aO = 8
	aP = 12
	bw = m.G0
	s = bw - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b + aP
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + aO
	aQ = 19630168
	Fn9160(m, aN, s+aO, aQ, s+aP, aQ, aN, p, 19830548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(r)
	aM = 3
	S = aM
	T = b + 5
	U = b + 2
	V = y
	W = A
	X = q
	Y = b + 4
	Z = R
	aa = b + aM
	goto g
y:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	S = 2
	T = b + 7
	U = b + 4
	V = q
	W = r
	X = n
	Y = b + 6
	Z = A
	aa = b + 5
	goto g
}
func Fn12149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var by, b, bz, v, I, ak, bA, h, bB, W, J, bC, aP, al, bD, aQ int32
	var bE, K, d, bF, f, aR, w, aS, x, aT, am, bG, aU, aV, aW, an int32
	var aX, ao, i, ap, bH, aY, bI, X, bJ, aZ, bK, y, a0, a1, c, j int32
	var bL, bM, bN, Y, aq, bO, bP, z, L, ar, bQ, k, bR, Z, N, bS int32
	var a2, as, bT, a3, bU, r, bV, bW, bX, bY, bZ, aa, ab, b0, A, O int32
	var at, b1, l, b2, ac, P, b3, a4, au, b4, a5, b5, s, b6, B, Q int32
	var av, b7, n, b8, ad, R, b9, a6, aw, ca, a7, cb, e, cc, a8, C int32
	var cd, ae, a9, ce, t, ax, ba, bb, cf, bc, bd, ay, az, cg, ch, ci int32
	var cj, ck, g, aA, be, cl, bf, bg, cm, cn, co, bh, D, bi, E, bj int32
	var aB, cp, bk, bl, bm, aC, bn, aD, o, aE, cq, bo, cr, af, cs, aF int32
	var ct, cu, F, S, aG, cv, p, cw, ag, T, cx, bp, aH, cy, bq, cz int32
	var ah, cA, G, br, H, bs, aI, cB, bt, bu, bv, aJ, bw, aK, q, aL int32
	var cC, cD, u, cE, cF, cG, cH, cI, cJ, cK, cL, cM, U, cN, cO, bx int32
	var cP, V, aM, ai, cQ, aN, cR, cS, cT, aj, aO, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg int64
	by = m.G0
	b = by - 80
	m.G0 = b
	bz = m.G0
	v = bz - 16
	m.G0 = v
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	if h == 0 {
		goto g
	}
	if uint32(h) < uint32(I) {
		goto J
	}
	if h == I {
		goto g
	}
K:
	Fn8634(m, ak, I, h, I, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	if K != 123 {
		goto M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cV
	bF = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	f = d + 80
	aR = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+80))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aS == x {
		X = aR
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)+88))
	am = *(*int32)(unsafe.Add(a, uint32(w)+84))
	bG = Fn11568(m, l1)
	a = m.M
	if bG != 10 {
		goto N
	}
	if am == -1 {
		goto O
	}
	aU = 1
	aV = aU
	aW = am + aU
P:
	an = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(an) {
		goto Q
	}
	ao = 1
y:
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = aV
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = aW
	i = ao + aS
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = i
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto h
	}
	if uint32(i) < uint32(x) {
		goto R
	}
	if i == x {
		goto h
	}
S:
	Fn8634(m, ap, x, i, x, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if h == I {
		goto T
	}
	W = ak + h
	J = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if J <= -1 {
		goto U
	}
	K = J & 255
i:
	m.G0 = v + 16
	goto L
J:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(ak+h))))
	if bB < -64 {
		goto K
	}
	goto g
V:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	K = aQ<<6 | bE&63 | al<<18&1835008
	goto i
T:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(v+4)
	Fn8594(m, 16778016, v+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	aP = bC & 63
	al = J & 31
	if !(4294967263 < uint32(J)) {
		K = al<<6 | aP
		goto i
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	aQ = aP<<6 | bD&63
	if 4294967280 <= uint32(J) {
		goto V
	}
	K = aQ | al<<12
	goto i
W:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 80
	return
j:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bX != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	bY = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if bY != c {
		goto Y
	}
	aN = l1 + 4
z:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dc
	cR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cS
	dd = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dd
	if c != 0 {
		goto Z
	}
	aO = 1
A:
	de = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dg
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 28
aa:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cU + 1
	goto b
ab:
	Fn8571(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO
	c1 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c1
	bP = m.G0
	z = bP - 16
	m.G0 = z
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(bQ)+80))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	if k == 0 {
		goto k
	}
	if uint32(k) < uint32(L) {
		goto ad
	}
	if k == L {
		goto k
	}
ae:
	Fn8634(m, ar, L, k, L, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	cW = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cX
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	if j != 0 {
		goto af
	}
	aq = 1
C:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto b
ag:
	Fn11567(m, l1)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a1 != c {
		goto ac
	}
	j = a1
	goto B
M:
	aZ = 0
	bK = m.G0
	y = bK - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 19781604
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 56
	a0 = 19778732
	Fn9160(m, aZ, y+8, a0, y+12, a0, aZ, y, 19781632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if X != 0 {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = bJ
	goto B
a:
	goto ah
O:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if aT != -1 {
		aV = aT + 1
		aW = am
		goto P
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if !(2048 <= uint32(an)) {
		ao = 2
		goto y
	}
	if uint32(an) < 65536 {
		goto ai
	}
	aX = 4
aj:
	ao = aX
	goto y
ai:
	aX = 3
	goto aj
h:
	if i == x {
		X = aR
		goto a
	}
	aY = 1
	bI = int32(*(*int8)(unsafe.Add(a, uint32(ap+i))))
	if -1 < bI {
		X = aY
		goto a
	}
	X = aY
	goto a
R:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(ap+i))))
	if bH < -64 {
		goto S
	}
	goto h
af:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = Fn12723(m, j)
	a = m.M
	if Y == 0 {
		goto ab
	}
	if j == 0 {
		aq = Y
		goto C
	}
	base.MemoryCopy(m, Y, bN, j)
	aq = Y
	goto C
ak:
	if uint32(r+-65) < 26 {
		goto j
	}
	if 96 < uint32(r) {
		goto al
	}
	if r != 45 {
		goto D
	}
	goto j
k:
	if k == L {
		goto am
	}
	Z = ar + k
	N = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if N <= -1 {
		goto an
	}
	r = N & 255
l:
	m.G0 = z + 16
	goto ak
ad:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(ar+k))))
	if bR < -64 {
		goto ae
	}
	goto k
ao:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	r = a3<<6 | bU&63 | as<<18&1835008
	goto l
am:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(z+4)
	Fn8594(m, 16778016, z+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	a2 = bS & 63
	as = N & 31
	if !(4294967263 < uint32(N)) {
		r = as<<6 | a2
		goto l
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	a3 = a2<<6 | bT&63
	if 4294967280 <= uint32(N) {
		goto ao
	}
	r = a3 | as<<12
	goto l
D:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bV
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = c2
	bW = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
al:
	if uint32(r) < 123 {
		goto j
	}
	goto D
Y:
	ab = d + 68
ap:
	b0 = m.G0
	A = b0 - 16
	m.G0 = A
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(b1)+80))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	if l == 0 {
		goto m
	}
	if uint32(l) < uint32(O) {
		goto aq
	}
	if l == O {
		goto m
	}
ar:
	Fn8634(m, at, O, l, O, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bZ = m.G0
	aa = bZ - 16
	m.G0 = aa
	*(*int64)(unsafe.Add(a, uint32(aa))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(aa+15)
	Fn8594(m, 16780778, aa, 19781616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aF = l1 + 4
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	if ct == c {
		aN = aF
		goto z
	}
	cu = m.G0
	F = cu - 16
	m.G0 = F
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(cv)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = p
	if p == 0 {
		goto o
	}
	if uint32(p) < uint32(S) {
		goto as
	}
	if p == S {
		goto o
	}
at:
	Fn8634(m, aG, S, p, S, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	goto n
p:
	b6 = m.G0
	B = b6 - 16
	m.G0 = B
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(b7)+80))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	if n == 0 {
		goto q
	}
	if uint32(n) < uint32(Q) {
		goto av
	}
	if n == Q {
		goto q
	}
aw:
	Fn8634(m, av, Q, n, Q, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if uint32(s+-65) < 26 {
		goto p
	}
	if 96 < uint32(s) {
		goto ay
	}
	if s == 45 {
		goto p
	}
	goto n
m:
	if l == O {
		goto az
	}
	ac = at + l
	P = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if P <= -1 {
		goto aA
	}
	s = P & 255
r:
	m.G0 = A + 16
	goto ax
aq:
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(at+l))))
	if b2 < -64 {
		goto ar
	}
	goto m
aB:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	s = a5<<6 | b5&63 | au<<18&1835008
	goto r
az:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(A+4)
	Fn8594(m, 16778016, A+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	a4 = b3 & 63
	au = P & 31
	if !(4294967263 < uint32(P)) {
		s = au<<6 | a4
		goto r
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	a5 = a4<<6 | b4&63
	if 4294967280 <= uint32(P) {
		goto aB
	}
	s = a5 | au<<12
	goto r
ay:
	if 122 < uint32(s) {
		goto n
	}
	goto p
s:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+68))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if uint32(C) <= uint32(cd-ae) {
		goto E
	}
	a9 = 1
	ce = m.G0
	t = ce - 16
	m.G0 = t
	ax = C + ae
	if uint32(C) <= uint32(ax) {
		goto aC
	}
	ba = 0
	Fn8633(m, ba, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if 2048 <= uint32(e) {
		goto aE
	}
	C = 2
	goto s
aF:
	cc = base.B2i32(uint32(e) < 128)
	if cc == 0 {
		goto aD
	}
	C = 1
	goto s
q:
	if n == Q {
		goto aG
	}
	ad = av + n
	R = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if R <= -1 {
		goto aH
	}
	e = R & 255
t:
	m.G0 = B + 16
	goto aF
av:
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(av+n))))
	if b8 < -64 {
		goto aw
	}
	goto q
aI:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	e = a7<<6 | cb&63 | aw<<18&1835008
	goto t
aG:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(B+4)
	Fn8594(m, 16778016, B+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	a6 = b9 & 63
	aw = R & 31
	if !(4294967263 < uint32(R)) {
		e = aw<<6 | a6
		goto t
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	a7 = a6<<6 | ca&63
	if 4294967280 <= uint32(R) {
		goto aI
	}
	e = a7 | aw<<12
	goto t
aE:
	if uint32(e) < 65536 {
		goto aJ
	}
	a8 = 4
aK:
	C = a8
	goto s
aJ:
	a8 = 3
	goto aK
E:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+72))
	g = ck + ae
	if uint32(e) < 128 {
		goto aL
	}
	aA = e&63 | -128
	be = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto aM
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aA)
	cl = be | 192
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cl)
u:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = C + ae
	bh = 0
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(D)+80))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bi == E {
		af = bh
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)+88))
	aB = *(*int32)(unsafe.Add(a, uint32(D)+84))
	cp = Fn11568(m, l1)
	a = m.M
	if cp != 10 {
		goto aN
	}
	if aB == -1 {
		goto aO
	}
	bk = 1
	bl = bk
	bm = aB + bk
aP:
	aC = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(aC) {
		goto aQ
	}
	aD = 1
F:
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = bl
	*(*int32)(unsafe.Add(a, uint32(D)+84)) = bm
	o = aD + bi
	*(*int32)(unsafe.Add(a, uint32(D)+80)) = o
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == 0 {
		goto v
	}
	if uint32(o) < uint32(E) {
		goto aR
	}
	if o == E {
		goto v
	}
aS:
	Fn8634(m, aE, E, o, E, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	goto E
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bc = 8
	bd = bb << 1
	if uint32(ax) < uint32(bd) {
		goto aU
	}
	ay = ax
aV:
	if uint32(ay) < uint32(bc) {
		goto aW
	}
	az = ay
aX:
	Fn12063(m, t+4, bb, cf, az, a9, a9)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cg != 1 {
		goto aY
	}
	ch = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, ch, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	ay = bd
	goto aV
aW:
	az = bc
	goto aX
aY:
	cj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(ab))) = az
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cj
	m.G0 = t + 16
	goto aT
aL:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(e)
	goto u
aM:
	bf = int32(uint32(e) >> 12)
	bg = be&63 | -128
	if !(65535 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aA)
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(bg)
		cm = bf | 224
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cm)
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bg)
	cn = bf&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cn)
	co = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(co)
	goto u
G:
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if cs != c {
		goto ap
	}
	goto au
aZ:
	if af == 0 {
		goto G
	}
	Fn11567(m, l1)
	a = m.M
	goto G
c:
	goto aZ
aO:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	if bj != -1 {
		bl = bj + 1
		bm = aB
		goto aP
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if !(2048 <= uint32(aC)) {
		aD = 2
		goto F
	}
	if uint32(aC) < 65536 {
		goto a0
	}
	bn = 4
a1:
	aD = bn
	goto F
a0:
	bn = 3
	goto a1
v:
	if o == E {
		af = bh
		goto c
	}
	bo = 1
	cr = int32(*(*int8)(unsafe.Add(a, uint32(aE+o))))
	if -1 < cr {
		af = bo
		goto c
	}
	af = bo
	goto c
aR:
	cq = int32(*(*int8)(unsafe.Add(a, uint32(aE+o))))
	if cq < -64 {
		goto aS
	}
	goto v
a2:
	if ah != 125 {
		aN = aF
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA
	c3 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c3
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(G)+80))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if br == H {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)+88))
	aI = *(*int32)(unsafe.Add(a, uint32(G)+84))
	cB = Fn11568(m, l1)
	a = m.M
	if cB != 10 {
		goto a3
	}
	if aI == -1 {
		goto a4
	}
	bt = 1
	bu = bt
	bv = aI + bt
a5:
	aJ = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(aJ) {
		goto a6
	}
	aK = 1
H:
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = bu
	*(*int32)(unsafe.Add(a, uint32(G)+84)) = bv
	q = aK + br
	*(*int32)(unsafe.Add(a, uint32(G)+80)) = q
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto w
	}
	if uint32(q) < uint32(H) {
		goto a7
	}
	if q == H {
		goto w
	}
a8:
	Fn8634(m, aL, H, q, H, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if p == S {
		goto a9
	}
	ag = aG + p
	T = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if T <= -1 {
		goto ba
	}
	ah = T & 255
x:
	m.G0 = F + 16
	goto a2
as:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(aG+p))))
	if cw < -64 {
		goto at
	}
	goto o
bb:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	ah = bq<<6 | cz&63 | aH<<18&1835008
	goto x
a9:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(F+4)
	Fn8594(m, 16778016, F+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	bp = cx & 63
	aH = T & 31
	if !(4294967263 < uint32(T)) {
		ah = aH<<6 | bp
		goto x
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	bq = bp<<6 | cy&63
	if 4294967280 <= uint32(T) {
		goto bb
	}
	ah = bq | aH<<12
	goto x
bc:
	u = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+76))
	switch cE + -3 {
	case 0:
		goto bd
	default:
	case 2:
		goto be
	case 5:
		goto bf
	case 7:
		goto bg
	}
e:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = c8
	cK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cK
	if c != 0 {
		goto bh
	}
	aM = 1
I:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = db
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 29
	goto aa
d:
	goto bc
a4:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if bs != -1 {
		bu = bs + 1
		bv = aI
		goto a5
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	if !(2048 <= uint32(aJ)) {
		aK = 2
		goto H
	}
	if uint32(aJ) < 65536 {
		goto bi
	}
	bw = 4
bj:
	aK = bw
	goto H
bi:
	bw = 3
	goto bj
w:
	if q == H {
		goto d
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(aL+q))))
	if -1 < cD {
		goto d
	}
	goto d
a7:
	cC = int32(*(*int8)(unsafe.Add(a, uint32(aL+q))))
	if cC < -64 {
		goto a8
	}
	goto w
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ai)
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cQ + 1
	goto b
bf:
	c6 = *(*int64)(unsafe.Add(a, uint32(u)))
	if c6 != 7380380989419449957 {
		goto e
	}
	ai = 11
	goto f
bg:
	c4 = *(*int64)(unsafe.Add(a, uint32(u)))
	c5 = int64(*(*uint16)(unsafe.Add(a, uint32(u+8))))
	if base.B2i32(c4^7018909997415363699|(c5^26220) == 0) == 0 {
		goto e
	}
	ai = 10
	goto f
bd:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	if (cH^28261|(cI^100))&65535 != 0 {
		goto e
	}
	ai = 7
	goto f
be:
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(u+4))))
	if cF^1918989427|(cG^116) != 0 {
		goto e
	}
	ai = 6
	goto f
bk:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	cL = *(*int32)(unsafe.Add(a, uint32(aF)))
	cM = m.G0
	U = cM - 16
	m.G0 = U
	if 1 <= uint32(c) {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 0
	cN = Fn12730(m, U+12, 4, c)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if cN != 0 {
		goto bm
	}
	bx = cO
bn:
	V = bx
bo:
	m.G0 = U + 16
	if V == 0 {
		goto bk
	}
	if c == 0 {
		aM = V
		goto I
	}
	base.MemoryCopy(m, V, cL, c)
	aM = V
	goto I
bl:
	cP = Fn12722(m, c)
	a = m.M
	V = cP
	goto bo
bm:
	bx = 0
	goto bn
Z:
	cT = *(*int32)(unsafe.Add(a, uint32(aN)))
	aj = Fn12723(m, c)
	a = m.M
	if aj == 0 {
		goto W
	}
	if c == 0 {
		aO = aj
		goto A
	}
	base.MemoryCopy(m, aj, cT, c)
	aO = aj
	goto A
}
func Fn12501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, bl, b, bm, bn, bo, bp, D, bq, br, bs, bt, am, bu, i, bv int32
	var an, E, ao, c, ap, aq, q, bw, w, ar, bx, by, as, bz, F, bA int32
	var bB, G, at, au, bC, av, j, aw, H, bD, k, e, x, I, bE, ax int32
	var bF, bG, ay, bH, az, aA, aB, J, aC, K, L, N, l, aD, bI, aE int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, aF, O, aG, aH, aI, P, bR, y int32
	var bS, aJ, Q, aK, aL, aM, R, bT, z, f, bU, aN, S, T, g, aO int32
	var bV, U, aP, V, aQ, d, aR, aS, r, bW, A, aT, bX, bY, aU, bZ int32
	var W, b0, b1, X, aV, b2, b3, aW, b4, b5, b6, aX, b7, n, aY, b8 int32
	var Y, h, aZ, b9, ca, Z, a0, s, a1, a2, t, cb, B, a3, cc, cd int32
	var a4, ce, aa, cf, cg, ab, a5, ch, ac, a6, a7, ci, ad, cj, ck, o int32
	var a8, ae, a9, af, ba, bb, cl, bc, ag, u, bd, cm, cn, p, be, bf int32
	var co, v, cp, ah, bg, bh, cq, ai, bi, cr, cs, aj, bj, ak, ct, cu int32
	var C int32
	var bk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bA, bD, bG, bK, bP, bV, b0, b8, ca, cf, cm, cs, cu
	al = 0
	bl = m.G0
	b = bl - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bn&15 == al {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, _consts[125]))
	if bp == 20541328 {
		goto p
	}
	D = 20541328
	*(*int32)(unsafe.Add(a, _consts[125])) = D
	bq = 0
	*(*int32)(unsafe.Add(a, _consts[126])) = bq
	*(*int32)(unsafe.Add(a, _consts[127])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[128])) = 16777216
	br = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[130])) = br
	*(*int32)(unsafe.Add(a, _consts[131])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[132])) = D
	*(*int32)(unsafe.Add(a, _consts[133])) = D
p:
	bs = *(*int32)(unsafe.Add(a, _consts[134]))
	if bo&2147483647 == bs {
		goto h
	}
	C = 63
b:
	m.G0 = b + 32
	return C
h:
	if l2 == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if !(uint32(bt) <= 999999999) {
		C = 28
		goto b
	}
q:
	Fn12497(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am == 0 {
		goto r
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
s:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = base.B2i32(i == i)
	if i == i {
		goto t
	}
	an = i
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
	if bv == 0 {
		goto s
	}
	k = l0 + 8
	e = bu
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = x & 128
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = x & 15
	if ax != 0 {
		goto v
	}
	K = 0
	L = 0
j:
	N = l1 + 4
w:
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if l == l {
		goto x
	}
	aD = l
y:
	*(*int32)(unsafe.Add(a, uint32(N))) = aD
	if l != l {
		goto w
	}
	if ax == 0 {
		goto k
	}
	if I == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = 0
k:
	if bE != 0 {
		goto z
	}
	if -1 < l {
		goto c
	}
z:
	Fn12491(m, N, 1, I^128)
	a = m.M
c:
	bI = 2
	aE = b + 4
	bJ = *(*int32)(unsafe.Add(a, _consts[125]))
	if bJ == 20541328 {
		goto A
	}
	bK = Fn12480(m, 20541328)
	a = m.M
A:
	if aE == 0 {
		goto B
	}
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bL
B:
	*(*uint8)(unsafe.Add(a, _consts[135])) = uint8(bI)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bM != 1 {
		goto C
	}
	bN = 1
	bO = *(*int32)(unsafe.Add(a, _consts[125]))
	if bO == 20541328 {
		goto D
	}
	bP = Fn12480(m, 20541328)
	a = m.M
D:
	*(*uint8)(unsafe.Add(a, _consts[135])) = uint8(bN)
C:
	if l2 == 0 {
		goto E
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 999999999 < uint32(bQ) {
		P = 28
		goto F
	}
E:
	aF = 0
	O = Fn12711(m, k, e, b, l2, 2)
	a = m.M
	aG = aF - O
	if O&-17 != -27 {
		goto G
	}
	aH = aG
H:
	if O != -73 {
		goto I
	}
	aI = aG
J:
	P = aI
F:
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if bR != e {
		z = P
		goto l
	}
	y = P
K:
	if y == 27 {
		goto L
	}
	if y != 0 {
		z = y
		goto l
	}
L:
	if l2 == 0 {
		goto M
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 999999999 < uint32(bS) {
		R = 28
		goto N
	}
M:
	aJ = 0
	Q = Fn12711(m, k, e, b, l2, 2)
	a = m.M
	aK = aJ - Q
	if Q&-17 != -27 {
		goto O
	}
	aL = aK
P:
	if Q != -73 {
		goto Q
	}
	aM = aK
R:
	R = aM
N:
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if bT == e {
		y = R
		goto K
	}
	z = R
l:
	if z == 27 {
		goto S
	}
	f = z
T:
	if am == 0 {
		goto U
	}
	if f != 11 {
		S = f
		goto V
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bU == e {
		goto W
	}
	aN = 0
X:
	S = aN
V:
	T = l0 + 12
Y:
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	if g == g {
		goto Z
	}
	aO = g
aa:
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	if g != g {
		goto Y
	}
	if g != -2147483647 {
		v = S
		goto a
	}
	bV = Fn12712(m, T, 1, 0)
	a = m.M
	v = S
a:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cp&15 != 0 {
		goto ab
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ah != 0 {
		goto ac
	}
	bg = 10
ad:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bg
	bh = 0
	if ah == bh {
		ai = bh
		goto ae
	}
ab:
	cq = Fn12505(m, l1, 0)
	a = m.M
	ai = cq
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 2 < uint32(bi) {
		goto af
	}
	cr = *(*int32)(unsafe.Add(a, _consts[125]))
	if cr == 20541328 {
		goto ag
	}
	cs = Fn12480(m, 20541328)
	a = m.M
ag:
	*(*uint8)(unsafe.Add(a, _consts[135])) = uint8(bi)
af:
	if ai != 0 {
		goto ah
	}
	aj = v
ai:
	if aj != 11 {
		C = aj
		goto b
	}
	Fn12497(m)
	a = m.M
	bj = 11
	ak = 1
aj:
	if 2 < uint32(ak) {
		goto ak
	}
	ct = *(*int32)(unsafe.Add(a, _consts[125]))
	if ct == 20541328 {
		goto al
	}
	cu = Fn12480(m, 20541328)
	a = m.M
al:
	*(*uint8)(unsafe.Add(a, _consts[135])) = uint8(ak)
ak:
	C = bj
	goto b
r:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if E != 0 {
		goto am
	}
	ao = 1
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ao
	c = l0 + 32
	if E == 0 {
		goto ao
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap == 1 {
		goto ap
	}
	aq = ap
aq:
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
ar:
	q = 2
	bw = m.G0
	w = bw - 16
	m.G0 = w
	ar = -100
as:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx != q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by != q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
	as = ar + 2
	if as != 0 {
		ar = as
		goto as
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz != q {
		goto d
	}
at:
	F = 0
	bA = Fn12711(m, c, q, F, F, F)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB == q {
		goto at
	}
d:
	m.G0 = w + 16
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 0 {
		goto au
	}
	at = 2
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if G != 0 {
		goto ar
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bC != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 8
ax:
	av = b + 20
ay:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == j {
		goto az
	}
	aw = j
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if j != j {
		goto ay
	}
	H = 2
	if j != H {
		k = av
		e = H
		goto i
	}
	bD = Fn12712(m, c, 1, 0)
	a = m.M
	k = av
	e = H
	goto i
t:
	an = i + 1
	goto u
am:
	ao = E
	goto an
ap:
	aq = 2
	goto aq
au:
	at = G
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(au))) = b + 8
	goto ax
az:
	aw = 0
	goto aA
v:
	bF = *(*int32)(unsafe.Add(a, _consts[125]))
	if bF == 20541328 {
		goto aB
	}
	bG = Fn12480(m, 20541328)
	a = m.M
aB:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, _consts[134]))
	if ay&1073741823 != bH {
		goto c
	}
	if x&3 != 1 {
		goto aC
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if az != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = az + -1
		goto c
	}
aC:
	if I == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = l1 + 16
aD:
	aA = ay << 1 & (x << 29) >> 31 & 2147483647
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(aB))) = J
	aC = 20541328
	if J == 20541400 {
		K = aA
		L = aC
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(J+-4))) = aB
	K = aA
	L = aC
	goto j
x:
	aD = K
	goto y
G:
	aH = aF
	goto H
I:
	aI = aH
	goto J
O:
	aL = aJ
	goto P
Q:
	aM = aL
	goto R
S:
	f = 0
	goto T
U:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if U != 0 {
		goto aE
	}
	aP = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	if U != 0 {
		goto aG
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if V != 0 {
		goto aH
	}
	aQ = 1
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aQ
	d = l0 + 32
	if V == 0 {
		goto aJ
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR == 1 {
		goto aK
	}
	aS = aR
aL:
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
aM:
	r = 2
	bW = m.G0
	A = bW - 16
	m.G0 = A
	aT = -100
aN:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if bX != r {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if bY != r {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	aU = aT + 2
	if aU != 0 {
		aT = aU
		goto aN
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bZ != r {
		goto e
	}
aO:
	W = 0
	b0 = Fn12711(m, d, r, W, W, W)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1 == r {
		goto aO
	}
e:
	m.G0 = A + 16
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X != 0 {
		goto aP
	}
	aV = 2
aQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if X != 0 {
		goto aM
	}
aJ:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b2 != b+8 {
		goto aR
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b3
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b5 != b+8 {
		goto aS
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b6
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == n {
		goto aT
	}
	aY = n
aU:
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if n != n {
		goto f
	}
	if n != 2 {
		goto aV
	}
	b8 = Fn12712(m, d, 1, 0)
	a = m.M
aV:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Y == 0 {
		v = f
		goto a
	}
aW:
	h = *(*int32)(unsafe.Add(a, uint32(Y)))
	if h == h {
		goto aX
	}
	aZ = h
aY:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aZ
	if h != h {
		goto aW
	}
	if h != 1 {
		v = f
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ca = Fn12712(m, b9, 1, 0)
	a = m.M
	v = f
	goto a
W:
	aN = 11
	goto X
Z:
	aO = g + -1
	goto aa
aE:
	aP = U
	goto aF
aG:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Z != 0 {
		goto aZ
	}
	a0 = 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	if Z == 0 {
		goto a1
	}
	s = b + 20
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a1 == 1 {
		goto a2
	}
	a2 = a1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2
a4:
	t = 2
	cb = m.G0
	B = cb - 16
	m.G0 = B
	a3 = -100
a5:
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if cc != t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if cd != t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
	a4 = a3 + 2
	if a4 != 0 {
		a3 = a4
		goto a5
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if ce != t {
		goto g
	}
a6:
	aa = 0
	cf = Fn12711(m, s, t, aa, aa, aa)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if cg == t {
		goto a6
	}
g:
	m.G0 = B + 16
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ab != 0 {
		goto a7
	}
	a5 = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	if ab != 0 {
		goto a4
	}
a1:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ch&15 != 0 {
		goto a9
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ac != 0 {
		goto ba
	}
	a6 = 10
bb:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a6
	a7 = 0
	if ac == a7 {
		ad = a7
		goto bc
	}
a9:
	ci = Fn12505(m, l1, 0)
	a = m.M
	ad = ci
bc:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cj != 0 {
		goto n
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ck&8 != 0 {
		goto n
	}
bd:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == o {
		goto be
	}
	a8 = o
bf:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a8
	if o != o {
		goto bd
	}
n:
	if ad != 0 {
		goto bg
	}
	ae = f
bh:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a9 == 0 {
		goto bi
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if af < 1 {
		bc = a9
		goto bj
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ba == af {
		goto bk
	}
	bb = ba
bl:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bb
	cl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = cl
bj:
	ag = bc + 12
bm:
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	if u == u {
		goto bn
	}
	bd = u
bo:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd
	if u != u {
		goto bm
	}
	cm = Fn12712(m, ag, 1, 0)
	a = m.M
o:
	if ae == 11 {
		goto bp
	}
	bf = ae
bq:
	co = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = bf
	ak = co
	goto aj
aH:
	aQ = V
	goto aI
aK:
	aS = 2
	goto aL
aP:
	aV = X
	goto aQ
aR:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aW == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = b4
	goto m
aS:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aX == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aX))) = b7
	goto f
aT:
	aY = 0
	goto aU
aX:
	aZ = h + -1
	goto aY
aZ:
	a0 = Z
	goto a0
a2:
	a2 = 2
	goto a3
a7:
	a5 = ab
	goto a8
ba:
	a6 = ac
	goto bb
be:
	a8 = o + 1
	goto bf
bg:
	ae = ad
	goto bh
bi:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cn&8 != 0 {
		goto o
	}
br:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == p {
		goto bs
	}
	be = p
bt:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = be
	if p != p {
		goto br
	}
	goto o
bk:
	bb = af | -2147483648
	goto bl
bn:
	bd = 0
	goto bo
bs:
	be = p + -1
	goto bt
bp:
	bf = 0
	goto bq
ac:
	bg = ah
	goto ad
ah:
	aj = ai
	goto ai
}
