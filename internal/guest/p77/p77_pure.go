//go:build !arm64 && !amd64

package p77

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p76"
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, aL, 16915269)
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
	Fn3722(m, g)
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
	Fn4734(m, 16797950, 17037819)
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
	Y = Fn2362(m, 4)
	a = m.M
	if Y != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = Fn1132(m, aT)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aO
	bC = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	E = bC + -1
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aQ, 16915269)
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
	Fn3722(m, h)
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
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn2365(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = Fn1132(m, bA)
	a = m.M
	goto a
y:
	Fn2365(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = Fn1132(m, by)
	a = m.M
	goto a
z:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto A
	}
	bh = Fn4137(m)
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
	Fn2365(m, c)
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
	Fn2365(m, c)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aX, 16915269)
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
	Fn3722(m, j)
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
	au = Fn2364(m, c, i<<3)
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
		bi = Fn4137(m)
		a = m.M
		d = 0
		goto c
	}
	B = A + 12
	f = Fn4698(m, bg, B)
	a = m.M
	if f != 0 {
		goto U
	}
	bj = Fn4137(m)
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
func Fn244(m *base.Module, l0 int32) int32 {
	a := m.M
	var ao, ap, q, v, aq, ar, ck, as, at, au, av, cl, cm, cn, i, co int32
	var cp, cq, cr, cs, ct, aw, ax, ay, az, aA, aB, r, w, aC, aD, cu int32
	var aE, aF, aG, aH, cv, cw, cx, aI, J, aJ, cy, cz, cA, K, cB, aK int32
	var cC, aL, aM, aN, aO, cD, cE, cF, aP, L, aQ, cG, aR, N, cH, cI int32
	var cJ, aS, cK, aT, g, aU, cL, cM, aV, cN, aW, cO, aX, cP, aY, cQ int32
	var aZ, a0, cR, a1, cS, a2, cT, cU, a3, a4, cV, cW, cX, a5, O, a6 int32
	var cY, a7, P, cZ, c0, c1, a8, c2, a9, b, ba, c3, bb, Q, c4, R int32
	var bc, S, bd, be, s, c5, c6, c7, T, x, bf, bg, bh, bi, bj, j int32
	var bk, bl, c8, k, c9, y, da, db, dc, dd, de, df, U, V, bm, bn int32
	var W, bo, bp, dg, bq, dh, br, bs, X, Y, di, Z, z, aa, bt, bu int32
	var bv, A, bw, B, bx, dj, dk, C, by, bz, dl, dm, ab, ac, bA, bB int32
	var bC, dn, do, l, bD, dp, bE, dq, bF, bG, e, bH, bI, bJ, bK, bL int32
	var bM, bN, n, dr, o, ds, D, dt, du, dv, dw, dx, dy, ad, ae, bO int32
	var bP, bQ, bR, af, dz, bS, dA, bT, bU, E, dB, h, ag, bV, bW, bX int32
	var F, bY, G, bZ, dC, dD, H, b0, b1, dE, dF, ah, ai, b2, b3, b4 int32
	var dG, dH, p, aj, b5, dI, b6, dJ, b7, dK, f, I, dL, b8, dM, b9 int32
	var dN, ca, dO, cb, cc, ak, dP, al, cd, am, ce, cf, t, dQ, cg, dR int32
	var dS, dT, an, dU, ch, dV, ci, dW, cj, dX, u, dY, c, d int32
	ao = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + 1
	if ap == 4000 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if q != 0 {
		goto y
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cm == 0 {
		goto z
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	c = cn
	d = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = c + -1
	return d
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cl, 16915269)
	a = m.M
	goto m
y:
	v = m.G0
	aq = *(*int32)(unsafe.Add(a, uint32(q+788)))
	ar = 8192
	if uint32(aq+ar) < uint32(v) {
		av = 0
		goto A
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if ck != 0 {
		at = 1
		au = aq
		goto B
	}
	Fn3722(m, q)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(q+788)))
	at = base.B2i32(uint32(v) <= uint32(as+ar))
	au = as
B:
	av = at & base.B2i32(uint32(au+-16384) <= uint32(v))
A:
	m.G0 = v
	if av == 0 {
		goto m
	}
	goto l
z:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	co = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != co {
		goto n
	}
	cp = Fn64(m, l0)
	a = m.M
	if -1 < cp {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cq = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	c = cq
	d = 0
	goto a
n:
	ct = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(ct+i<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	az = Fn271(m, l0)
	a = m.M
	if az == 0 {
		goto D
	}
	aA = l0 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB + 1
	if aB == 4000 {
		goto o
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
C:
	cr = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cr == 0 {
		goto n
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	c = cs
	d = 0
	goto a
b:
	dY = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	c = dY
	d = u
	goto a
p:
	cc = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ak+-1 < cc {
		t = cc
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	al = ak<<2 + dP + -4
	cd = ak
F:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	ce = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(ce+-4) < 3 {
		goto G
	}
	if ce != 0 {
		t = am
		goto q
	}
G:
	cf = cd + -1
	if 0 < cf {
		al = al + -4
		cd = cf
		goto F
	}
	t = am
q:
	if t != 0 {
		goto H
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	c = dQ
	d = 0
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	cT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cT == 0 {
		goto I
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	c = cU
	d = 0
	goto a
r:
	cw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cw == 0 {
		goto J
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	a2 = cx + -1
K:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	c = a2
	d = 0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cv, 16915269)
	a = m.M
	goto r
E:
	w = m.G0
	aC = *(*int32)(unsafe.Add(a, uint32(r+788)))
	aD = 8192
	if uint32(aC+aD) < uint32(w) {
		aH = 0
		goto L
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r+792)))
	if cu != 0 {
		aF = 1
		aG = aC
		goto M
	}
	Fn3722(m, r)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(r+788)))
	aF = base.B2i32(uint32(w) <= uint32(aE+aD))
	aG = aE
M:
	aH = aF & base.B2i32(uint32(aG+-16384) <= uint32(w))
L:
	m.G0 = w
	if aH == 0 {
		goto r
	}
	goto o
J:
	aI = l0 + 8
	J = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = 12
	cy = *(*int32)(unsafe.Add(a, uint32(l0+aJ)))
	if J != cy {
		K = J
		goto N
	}
	cz = Fn64(m, l0)
	a = m.M
	if cz < 0 {
		goto O
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = cA
N:
	cB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(cB+K<<2)))
	cC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cC != aJ {
		aL = 0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K + 1
	aL = aK
P:
	aM = aL
Q:
	if aM == 0 {
		goto s
	}
	aN = l0 + 88
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO + 1
	if aO == 4000 {
		goto R
	}
	cD = Fn4805(m)
	a = m.M
	cE = Fn3721(m, cD, 1)
	a = m.M
	if cE == 0 {
		goto S
	}
R:
	Fn95(m, l0)
	a = m.M
S:
	cF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cF != 0 {
		goto d
	}
	aP = l0 + 8
	L = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = Fn277(m, l0)
	a = m.M
	if aQ == 0 {
		goto i
	}
	cG = Fn70(m, l0, 12)
	a = m.M
	if cG == 0 {
		goto i
	}
	aR = Fn278(m, l0)
	a = m.M
	if aR == 0 {
		goto i
	}
	N = Fn121(m, l0, aQ, aR)
	a = m.M
	if N == 0 {
		goto T
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cH == 0 {
		g = N
		goto e
	}
T:
	cI = Fn4117(m)
	a = m.M
	if cI == 0 {
		g = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
d:
	g = 0
e:
	aU = l0 + 88
	cL = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cL + -1
	if g == 0 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cM != 0 {
		goto U
	}
	aV = l0 + 88
	cN = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cN + -1
	cb = g
	goto p
t:
	a0 = l0 + 88
	cR = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = cR + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	cS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cS == 0 {
		cb = aZ
		goto p
	}
	a2 = a1
	goto K
s:
	*(*int32)(unsafe.Add(a, uint32(aI))) = J
	aZ = 0
	goto t
O:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aM = 0
	goto Q
i:
	*(*int32)(unsafe.Add(a, uint32(aP))) = L
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cJ != 0 {
		goto d
	}
	aS = Fn277(m, l0)
	a = m.M
	if aS != 0 {
		g = aS
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L
	cK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cK != 0 {
		goto d
	}
	aT = Fn278(m, l0)
	a = m.M
	if aT != 0 {
		g = aT
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L
	goto d
U:
	aW = 0
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = *(*int32)(unsafe.Add(a, uint32(cO+88)))
	if aX == aW {
		aY = aW
		goto V
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	aY = cP
V:
	if aY == 0 {
		aZ = g
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	c = cQ + -1
	d = 0
	goto a
I:
	a3 = l0 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4 + 1
	if a4 == 4000 {
		goto W
	}
	cV = Fn4805(m)
	a = m.M
	cW = Fn3721(m, cV, 1)
	a = m.M
	if cW == 0 {
		goto X
	}
W:
	Fn95(m, l0)
	a = m.M
X:
	cX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cX != 0 {
		goto f
	}
	a5 = l0 + 8
	O = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = Fn277(m, l0)
	a = m.M
	if a6 == 0 {
		goto j
	}
	cY = Fn70(m, l0, 12)
	a = m.M
	if cY == 0 {
		goto j
	}
	a7 = Fn278(m, l0)
	a = m.M
	if a7 == 0 {
		goto j
	}
	P = Fn121(m, l0, a6, a7)
	a = m.M
	if P == 0 {
		goto Y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cZ == 0 {
		b = P
		goto g
	}
Y:
	c0 = Fn4117(m)
	a = m.M
	if c0 == 0 {
		b = P
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	b = 0
g:
	ba = l0 + 88
	c3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = c3 + -1
	if b == 0 {
		goto Z
	}
	bb = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Q+-1 < bb {
		s = bb
		goto u
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = Q<<2 + c4 + -4
	bc = Q
aa:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	bd = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(bd+-4) < 3 {
		goto ab
	}
	if bd != 0 {
		s = S
		goto u
	}
ab:
	be = bc + -1
	if 0 < be {
		R = R + -4
		bc = be
		goto aa
	}
	s = S
u:
	if s != 0 {
		goto ac
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	c = c5
	d = 0
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	u = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(a5))) = O
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c1 != 0 {
		goto f
	}
	a8 = Fn277(m, l0)
	a = m.M
	if a8 != 0 {
		b = a8
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c2 != 0 {
		goto f
	}
	a9 = Fn278(m, l0)
	a = m.M
	if a9 != 0 {
		b = a9
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O
	goto f
ac:
	c6 = *(*int32)(unsafe.Add(a, uint32(s+24)))
	c7 = *(*int32)(unsafe.Add(a, uint32(s+20)))
	T = 0
	if b == T {
		l = T
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x < 1 {
		l = T
		goto h
	}
	bf = x & 3
	bg = 4
	bh = *(*int32)(unsafe.Add(a, uint32(b+bg)))
	bi = 0
	if uint32(x) < uint32(bg) {
		bm = bi
		bn = bi
		goto ad
	}
	bj = 0
	j = bh
	bk = bj
	bl = bj
ae:
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 4
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+k)))
	y = 0
	da = *(*int32)(unsafe.Add(a, uint32(j+k)))
	db = *(*int32)(unsafe.Add(a, uint32(da+k)))
	dc = *(*int32)(unsafe.Add(a, uint32(j+8)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+k)))
	de = *(*int32)(unsafe.Add(a, uint32(j+12)))
	df = *(*int32)(unsafe.Add(a, uint32(de+k)))
	U = bk + base.B2i32(c9 == y) + base.B2i32(db == y) + base.B2i32(dd == y) + base.B2i32(df == y)
	V = bl + k
	if x&2147483644 != V {
		j = j + 16
		bk = U
		bl = V
		goto ae
	}
	if bf == 0 {
		X = U
		goto af
	}
	bm = U
	bn = V
ad:
	W = bh + bn<<2
	bo = bf
	bp = bm
ag:
	dg = *(*int32)(unsafe.Add(a, uint32(W)))
	bq = 4
	dh = *(*int32)(unsafe.Add(a, uint32(dg+bq)))
	br = bp + base.B2i32(dh == 0)
	bs = bo + -1
	if bs != 0 {
		W = W + bq
		bo = bs
		bp = br
		goto ag
	}
	X = br
af:
	Y = 0
	if X == Y {
		l = Y
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Z = Fn3442(m, X, di)
	a = m.M
	if Z == 0 {
		l = Y
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z < 1 {
		goto k
	}
	aa = Z + 8
	bt = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bu = 0
	if z == 1 {
		bA = bu
		bB = bu
		goto ah
	}
	bv = 0
	A = bt
	bw = bv
	B = bv
ai:
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	dj = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	if dj != 0 {
		C = B
		goto aj
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(aa+B<<2))) = dk
	C = B + 1
aj:
	by = 4
	bz = *(*int32)(unsafe.Add(a, uint32(A+by)))
	dl = *(*int32)(unsafe.Add(a, uint32(bz+by)))
	if dl != 0 {
		ab = C
		goto ak
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(aa+C<<2))) = dm
	ab = C + 1
ak:
	ac = bw + 2
	if z&2147483646 != ac {
		A = A + 8
		bw = ac
		B = ab
		goto ai
	}
	if z&1 == 0 {
		goto k
	}
	bA = ac
	bB = ab
ah:
	bC = *(*int32)(unsafe.Add(a, uint32(bt+bA<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	if dn != 0 {
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(aa+bB<<2))) = do
k:
	l = Z
h:
	if l != 0 {
		goto v
	}
	bD = 0
	dp = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = *(*int32)(unsafe.Add(a, uint32(dp+88)))
	if bE == bD {
		bF = bD
		goto al
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = dq
al:
	if bF == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
v:
	if b != 0 {
		goto am
	}
	aj = 0
an:
	if aj != 0 {
		goto w
	}
	b5 = 0
	dI = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*int32)(unsafe.Add(a, uint32(dI+88)))
	if b6 == b5 {
		b7 = b5
		goto ao
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	b7 = dJ
ao:
	if b7 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
w:
	dK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn4698(m, dK, 36)
	a = m.M
	if f != 0 {
		goto ap
	}
	I = 0
aq:
	if I == 0 {
		goto ar
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dL == 0 {
		u = I
		goto b
	}
ar:
	b8 = 0
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = *(*int32)(unsafe.Add(a, uint32(dM+88)))
	if b9 == b8 {
		ca = b8
		goto as
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	ca = dN
as:
	if ca == 0 {
		u = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dO = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	c = dO
	d = 0
	goto a
am:
	bG = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e < 1 {
		E = bG
		goto x
	}
	bH = e & 3
	bI = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(b+bI)))
	bK = 0
	if uint32(e) < uint32(bI) {
		bO = bK
		bP = bK
		goto at
	}
	bL = 0
	bM = bL
	bN = bL
	n = bJ
au:
	dr = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 4
	ds = *(*int32)(unsafe.Add(a, uint32(dr+o)))
	D = 0
	dt = *(*int32)(unsafe.Add(a, uint32(n+o)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+o)))
	dv = *(*int32)(unsafe.Add(a, uint32(n+8)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+o)))
	dx = *(*int32)(unsafe.Add(a, uint32(n+12)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+o)))
	ad = bM + base.B2i32(ds == D) + base.B2i32(du == D) + base.B2i32(dw == D) + base.B2i32(dy == D)
	ae = bN + o
	if e&2147483644 != ae {
		bM = ad
		bN = ae
		n = n + 16
		goto au
	}
	if bH == 0 {
		E = ad
		goto x
	}
	bO = ad
	bP = ae
at:
	bQ = bO
	bR = bH
	af = bJ + bP<<2
av:
	dz = *(*int32)(unsafe.Add(a, uint32(af)))
	bS = 4
	dA = *(*int32)(unsafe.Add(a, uint32(dz+bS)))
	bT = bQ + base.B2i32(dA == 0)
	bU = bR + -1
	if bU != 0 {
		bQ = bT
		bR = bU
		af = af + bS
		goto av
	}
	E = bT
x:
	if e == E {
		p = bG
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn3446(m, e-E, dB)
	a = m.M
	if h == 0 {
		p = h
		goto c
	}
	if e < 1 {
		p = h
		goto c
	}
	ag = h + 8
	bV = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bW = 0
	if e == 1 {
		b2 = bW
		b3 = bW
		goto aw
	}
	bX = 0
	F = bX
	bY = bX
	G = bV
ax:
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	dC = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	if dC == 0 {
		H = F
		goto ay
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(ag+F<<2))) = dD
	H = F + 1
ay:
	b0 = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(G+b0)))
	dE = *(*int32)(unsafe.Add(a, uint32(b1+b0)))
	if dE == 0 {
		ah = H
		goto az
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(ag+H<<2))) = dF
	ah = H + 1
az:
	ai = bY + 2
	if e&2147483646 != ai {
		F = ah
		bY = ai
		G = G + 8
		goto ax
	}
	if e&1 == 0 {
		p = h
		goto c
	}
	b2 = ah
	b3 = ai
aw:
	b4 = *(*int32)(unsafe.Add(a, uint32(bV+b3<<2)))
	dG = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	if dG == 0 {
		p = h
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(ag+b2<<2))) = dH
	p = h
c:
	aj = p
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(f))) = 17
	*(*int32)(unsafe.Add(a, uint32(f+32))) = c6
	*(*int32)(unsafe.Add(a, uint32(f+28))) = c7
	*(*int32)(unsafe.Add(a, uint32(f+24))) = ax
	*(*int32)(unsafe.Add(a, uint32(f+20))) = ay
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aj
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20244784
	I = f
	goto aq
H:
	cg = 20
	dR = *(*int32)(unsafe.Add(a, uint32(t+cg)))
	dS = *(*int32)(unsafe.Add(a, uint32(t+24)))
	dT = *(*int32)(unsafe.Add(a, uint32(l0+cg)))
	an = Fn144(m, l0, az, cb, ay, ax, dR, dS, dT)
	a = m.M
	if an == 0 {
		goto aA
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dU == 0 {
		u = an
		goto b
	}
aA:
	ch = 0
	dV = *(*int32)(unsafe.Add(a, _consts[0]))
	ci = *(*int32)(unsafe.Add(a, uint32(dV+88)))
	if ci == ch {
		cj = ch
		goto aB
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	cj = dW
aB:
	if cj == 0 {
		u = an
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dX = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	c = dX
	d = 0
	goto a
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, a1, 16915269)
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
	Fn3722(m, i)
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
	ag = Fn759(m, bt)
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
	bA = Fn66(m, ak, 22, l0)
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
	h = Fn4698(m, ch, 16)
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
	bz = Fn3510(m, ah, 1, bu, bv, bw, bx, by)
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
	Fn4116(m, bH, 16913400)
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
		Fn4116(m, bJ, 16913361)
		a = m.M
		n = bI
		goto f
	}
	b = Fn4698(m, bF, 36)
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
	b0 = Fn66(m, aF, 22, l0)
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
	Fn4116(m, b7, 16789993)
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
		Fn4116(m, b9, 16790033)
		a = m.M
		p = b8
		goto g
	}
	c = Fn4698(m, b5, 36)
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, a1, 16915269)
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
	Fn3722(m, i)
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
	ag = Fn759(m, bt)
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
	bA = Fn66(m, ak, 22, l0)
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
	h = Fn4698(m, ch, 16)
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
	bz = Fn3510(m, ah, 1, bu, bv, bw, bx, by)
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
	Fn4116(m, bH, 16913400)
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
		Fn4116(m, bJ, 16913361)
		a = m.M
		n = bI
		goto f
	}
	b = Fn4698(m, bF, 36)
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
	b0 = Fn66(m, aF, 22, l0)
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
	Fn4116(m, b7, 16789993)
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
		Fn4116(m, b9, 16790033)
		a = m.M
		p = b8
		goto g
	}
	c = Fn4698(m, b5, 36)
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
	aI = Fn3050(m, l2, l3, 1, T, T)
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
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aK, 16907759)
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
	aS = *(*int32)(unsafe.Add(a, _consts[4]))
	aT = Fn4103(m, aS, 16944285, u)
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
	i = Fn3132(m, g, O-g, P, P, c+44, c+40)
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
	Fn2144(m, b)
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
		b = 20268832
		goto c
	}
	if !(uint32(j) < 2147483631) {
		aL = 0
		aM = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, aM, 16928966)
		a = m.M
		b = aL
		goto c
	}
	f = Fn2372(m, j+17)
	a = m.M
	if f == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < V {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = V + 1
t:
	Fn2197(m, f)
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
	W = Fn4137(m)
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
	Fn2144(m, S)
	a = m.M
	d = R
	goto a
w:
	ba = 0
	bb = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(bb)
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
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
	e = Fn3050(m, h, o-h, 1, ah, ah)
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
	aW = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aW)
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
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
	a9 = Fn12663(m, K, 16785503, c)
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
	Fn2144(m, e)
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
	a6 = Fn12663(m, H, 16785503, aq)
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
	a3 = Fn12663(m, D, 16785503, am)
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
func Fn807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Z = Fn4244(m, l1, l2, g, l3, 20154828, g, 1, g, g, H+12)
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
	a2 = Fn1653(m, a0, t+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if a3 == 0 {
		J = a2
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a4, 16791302)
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
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ba, 16907759)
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
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bg, 16900343)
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
		b = 20268832
		goto c
	}
	if !(uint32(j) < 2147483631) {
		bb = 0
		bc = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, bc, 16928966)
		a = m.M
		b = bb
		goto c
	}
	e = Fn2372(m, j+17)
	a = m.M
	if e == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < aC {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = aC + 1
J:
	Fn2197(m, e)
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
	aD = Fn4137(m)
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
func Fn1114(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, j, k, c, l, n, o, d, p, q, r, e, s, t int32
	var u, f, v, w, x, g, y, z int32
	h = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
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
	}
	k = l0 + 12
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
	o = l0 + 16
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
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	r = l0 + 20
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
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	u = l0 + 28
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
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	x = l0 + 24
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
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, c, u, d, v, e, w, f, x, g, y, h, z, i int32
	var A, j, B, k, C, l, D, n, E, o, F, p, G, q, H, r int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap int64
	s = 0
	b = Fn1133(m, 1, s)
	a = m.M
	if b == s {
		goto a
	}
	t = 0
	c = Fn1133(m, 1, t)
	a = m.M
	if c == t {
		goto a
	}
	u = 0
	d = Fn1133(m, 1, u)
	a = m.M
	if d == u {
		goto a
	}
	v = 0
	e = Fn1133(m, 1, v)
	a = m.M
	if e == v {
		goto a
	}
	w = 0
	f = Fn1133(m, 1, w)
	a = m.M
	if f == w {
		goto a
	}
	x = 0
	g = Fn1133(m, 1, x)
	a = m.M
	if g == x {
		goto a
	}
	y = 0
	h = Fn1133(m, 1, y)
	a = m.M
	if h == y {
		goto a
	}
	z = 0
	i = Fn1133(m, 1, z)
	a = m.M
	if i == z {
		goto a
	}
	A = 0
	j = Fn1133(m, 1, A)
	a = m.M
	if j == A {
		goto a
	}
	B = 0
	k = Fn1133(m, 1, B)
	a = m.M
	if k == B {
		goto a
	}
	C = 0
	l = Fn1133(m, 1, C)
	a = m.M
	if l == C {
		goto a
	}
	D = 0
	n = Fn1133(m, 1, D)
	a = m.M
	if n == D {
		goto a
	}
	E = 0
	o = Fn1133(m, 1, E)
	a = m.M
	if o == E {
		goto a
	}
	F = 0
	p = Fn1133(m, 1, F)
	a = m.M
	if p == F {
		goto a
	}
	G = 0
	q = Fn1133(m, 1, G)
	a = m.M
	if q == G {
		goto a
	}
	H = 0
	r = Fn1133(m, 1, H)
	a = m.M
	if r == H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto h
	}
	Fn2144(m, h)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto i
	}
	Fn2144(m, i)
	a = m.M
i:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto k
	}
	Fn2144(m, k)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto l
	}
	Fn2144(m, l)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto m
	}
	Fn2144(m, n)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto n
	}
	Fn2144(m, o)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto o
	}
	Fn2144(m, p)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto p
	}
	Fn2144(m, q)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto q
	}
	Fn2144(m, r)
	a = m.M
q:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16808749
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn1548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if W == 20187136 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(W+84)))
	if bs&268435456 != 0 {
		goto h
	}
y:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bu, 16921944)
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
	Fn2144(m, br)
	a = m.M
	return 0
h:
	X = 20187136
	Y = 0
	B = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	if B&4 == Y {
		ac = Z
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	bv = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	bw = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	ab = bv + bw
	ac = Z + ab<<2 + (ab+3)&-4 + 4
E:
	c = Fn4221(m, ac, (int32(uint32(B)>>14)&1+base.B2i32(B&24 != Y))<<3)
	a = m.M
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = X
	ad = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = ad + 1
F:
	Fn2197(m, c)
	a = m.M
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bx&4 == 0 {
		goto l
	}
	Fn1893(m, c, X)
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
	ag = *(*int32)(unsafe.Add(a, _consts[13]))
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
	i = Fn1544(m, l0, h, 0)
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
	Fn2144(m, h)
	a = m.M
o:
	if i == 0 {
		l = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if L == 20198044 {
		goto p
	}
	bc = 20198044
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
	au = Fn3112(m, as+aq*D, aq, ap, 46, 1)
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
	bC = Fn3182(m, b)
	a = m.M
	g = bC
b:
	if g == 0 {
		k = aQ
		goto e
	}
	a3 = 0
	J = Fn1540(m, a3, a3, j, g)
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
	Fn2144(m, g)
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
	Fn2144(m, j)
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
	aL = Fn3112(m, aJ+aH*w, aH, aG, 46, az)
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
	bE = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, bE, 16929449)
	a = m.M
	g = bD
	goto b
aq:
	aR = 20275416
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
	aW = aV*24 + 20302276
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
	bI = Fn3056(m, a1, a2+a1*f, q)
	a = m.M
	z = bI
	goto c
as:
	bF = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aS = bF
	goto at
au:
	o = Fn3042(m, q, 127)
	a = m.M
	if o != 0 {
		goto ay
	}
	g = 0
	goto b
av:
	aW = aV<<5 + 20301252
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
	if U == 20193232 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if bT&536870912 != 0 {
		goto g
	}
	bU = Fn2627(m, U, 20193232)
	a = m.M
	if bU != 0 {
		goto g
	}
	Fn4147(m, 16960634, 5251)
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
	bR = *(*int32)(unsafe.Add(a, _consts[4]))
	bS = Fn4103(m, bR, 16856136, r)
	a = m.M
	T = -1
	goto v
aD:
	bO = Fn3168(m, S, b)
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
	Fn2144(m, i)
	a = m.M
w:
	bW = *(*int32)(unsafe.Add(a, uint32(V)))
	b = bW
	goto x
g:
	bV = Fn1831(m, bn, 20280444)
	a = m.M
	bo = bV
	goto aI
}
func Fn1767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, aR, V, aS, W, p, aT, X, Y, Z, d, aU, aV, aW, aX, z int32
	var A, aY, aZ, aa, q, a0, ab, K, h, ac, ad, l, b, r, ae, af int32
	var a1, ag, s, a2, ah, ai, aj, e, a3, a4, a5, a6, B, C, a7, a8 int32
	var ak, t, a9, al, L, i, am, an, ba, bb, D, E, bc, bd, u, be int32
	var ao, F, N, ap, aq, O, G, P, v, f, bf, bg, bh, bi, H, I int32
	var bj, bk, ar, w, bl, as, Q, n, at, au, av, j, aw, ax, x, ay int32
	var az, aA, aB, y, aC, aD, o, aE, R, S, aF, bm, aG, aH, bn, bo int32
	var aI, aJ, bp, T, aK, aL, bq, br, g, aM, aN, c int32
	var k, aO, aP, U, aQ int64
	_, _, _, _, _, _, _ = aW, a0, a5, a9, be, bh, bl
	if uint32(l2) < 2 {
		goto r
	}
	J = 0
	aR = Fn4245(m, 16966793, l2, J, 1)
	a = m.M
	if aR == J {
		c = J
		goto a
	}
r:
	if l2 < 1 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if V != 20198636 {
		goto t
	}
s:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aS != 20189268 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W <= 1073741823 {
		goto v
	}
	return l0
a:
	return c
t:
	l = 0
	b = Fn507(m, V)
	a = m.M
	if b == l {
		c = l
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if r&3 == 2 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a1 != 20189268 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag <= 1073741823 {
		goto y
	}
	return l0
u:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(p) {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = p & 3
	Y = aT * (1 - X)
	if uint32(Y+-1025) < 4294966266 {
		Z = X
		goto e
	}
	return Y<<4 + 20252432
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = W + 1
	return l0
e:
	d = int32(uint32(p) >> 3)
	if d < 536870909 {
		goto A
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aV, 16870112)
	a = m.M
	h = aU
f:
	if h != 0 {
		goto B
	}
	return 0
z:
	Z = p & 3
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = Z | p&-8
	ac = d << 2
	if ac == 0 {
		c = h
		goto a
	}
	ad = 12
	base.MemoryCopy(m, h+ad, l0+ad, ac)
	return h
A:
	aW = base.B2i32(1 < uint32(d))
	if 1 < uint32(d) {
		goto g
	}
	aX = 0
	z = *(*int32)(unsafe.Add(a, _consts[13]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	if A == aX {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[17]))) = aZ + -1
	Fn2197(m, A)
	a = m.M
	K = A
C:
	*(*int32)(unsafe.Add(a, uint32(K+8))) = d<<3 | base.B2i32(d == 0)
	h = K
	goto f
g:
	if 1 < uint32(d) {
		goto D
	}
	aa = 1
E:
	q = Fn2372(m, aa<<2+12)
	a = m.M
	if q == 0 {
		a0 = Fn4137(m)
		a = m.M
		h = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20189268
	ab = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = ab + 1
F:
	Fn2197(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 1
	K = q
	goto C
D:
	aa = d
	goto E
w:
	if 15 < uint32(r) {
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+12)))
	k = 0 - base.I64_extend_i32_s(0-ba)
	if 1029 < uint64(k+5) {
		goto H
	}
	v = base.I32_wrap_i64(k)<<4 + 20252432
c:
	j = v
h:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	if j == 0 {
		c = l
		goto a
	}
	x = Fn1743(m, 20252592, j, 20198636)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
j:
	aA = *(*int32)(unsafe.Add(a, _consts[18]))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, _consts[18])) = aB
	if aB != 0 {
		goto k
	}
	Fn2144(m, 20252592)
	a = m.M
k:
	if x == 0 {
		c = l
		goto a
	}
	y = Fn1709(m, l0, x)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto l
	}
	Fn2144(m, x)
	a = m.M
l:
	if y == 0 {
		c = l
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(y+20)))
	aE = 8
	R = *(*int32)(unsafe.Add(a, uint32(o+aE)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+aE)))
	if 15 < uint32(R|S) {
		goto I
	}
	aF = 12
	bm = *(*int32)(unsafe.Add(a, uint32(l0+aF)))
	aG = 1
	aH = 3
	bn = *(*int32)(unsafe.Add(a, uint32(o+aF)))
	bo = Fn1690(m, base.I64_extend_i32_s(bm*(aG-S&aH))-base.I64_extend_i32_s(bn*(aG-R&aH)))
	a = m.M
	g = bo
b:
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		c = g
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		c = g
		goto a
	}
	Fn2144(m, y)
	a = m.M
	c = g
	goto a
x:
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(s) {
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ah = s & 3
	ai = a2 * (1 - ah)
	if uint32(ai+-1025) < 4294966266 {
		aj = ah
		goto m
	}
	return ai<<4 + 20252432
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag + 1
	return l0
m:
	e = int32(uint32(s) >> 3)
	if e < 536870909 {
		goto K
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a4, 16870112)
	a = m.M
	i = a3
n:
	if i == 0 {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aj | s&-8
	am = e << 2
	if am != 0 {
		goto L
	}
	return i
J:
	aj = s & 3
	goto m
K:
	a5 = base.B2i32(1 < uint32(e))
	if 1 < uint32(e) {
		goto o
	}
	a6 = 0
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	if C == a6 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16]))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[17]))) = a8 + -1
	Fn2197(m, C)
	a = m.M
	L = C
M:
	*(*int32)(unsafe.Add(a, uint32(L+8))) = e<<3 | base.B2i32(e == 0)
	i = L
	goto n
o:
	if 1 < uint32(e) {
		goto N
	}
	ak = 1
O:
	t = Fn2372(m, ak<<2+12)
	a = m.M
	if t == 0 {
		a9 = Fn4137(m)
		a = m.M
		i = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20189268
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = al + 1
P:
	Fn2197(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+8))) = 1
	L = t
	goto M
N:
	ak = e
	goto O
L:
	an = 12
	base.MemoryCopy(m, i+an, l0+an, am)
	return i
G:
	f = int32(uint32(r) >> 3)
	if f < 536870909 {
		goto Q
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bg, 16870112)
	a = m.M
	n = bf
p:
	if n != 0 {
		goto R
	}
	j = 0
	goto h
H:
	if uint64(k+-1073741824) < 18446744071562067969 {
		goto S
	}
	bb = 0
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16])))
	if E == bb {
		goto T
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16]))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[17]))) = bd + -1
	Fn2197(m, E)
	a = m.M
	F = E
U:
	N = base.I32_wrap_i64(k)
	ap = N >> 31
	*(*int32)(unsafe.Add(a, uint32(F+12))) = N ^ ap - ap
	aq = 8
	*(*int32)(unsafe.Add(a, uint32(F+aq))) = int32(uint32(N)>>30)&2 | aq
	v = F
	goto c
S:
	aO = k >> 63
	aP = k ^ aO - aO
	if uint64(aP) < 1152921504606846976 {
		goto V
	}
	O = 3
W:
	G = Fn1646(m, O)
	a = m.M
	if G != 0 {
		goto X
	}
	v = 0
	goto c
T:
	u = Fn2372(m, 16)
	a = m.M
	if u == 0 {
		be = Fn4137(m)
		a = m.M
		v = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20189268
	ao = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = ao + 1
Y:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	F = u
	goto U
X:
	*(*int32)(unsafe.Add(a, uint32(G+8))) = O<<3 | base.I32_wrap_i64(int64(uint64(k)>>62))&2
	P = G + 12
	U = aP
Z:
	*(*int32)(unsafe.Add(a, uint32(P))) = base.I32_wrap_i64(U) & 1073741823
	aQ = int64(uint64(U) >> 30)
	if aQ != 0 {
		P = P + 4
		U = aQ
		goto Z
	}
	v = G
	goto c
V:
	O = 2
	goto W
R:
	at = n + 8
	*(*int32)(unsafe.Add(a, uint32(at))) = r & -6
	au = f << 2
	if au == 0 {
		goto aa
	}
	av = 12
	base.MemoryCopy(m, n+av, b+av, au)
aa:
	*(*int32)(unsafe.Add(a, uint32(at))) = r & -8
	j = n
	goto h
Q:
	bh = base.B2i32(1 < uint32(f))
	if 1 < uint32(f) {
		goto q
	}
	bi = 0
	H = *(*int32)(unsafe.Add(a, _consts[13]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16])))
	if I == bi {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16]))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[17]))) = bk + -1
	Fn2197(m, I)
	a = m.M
	Q = I
ab:
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = f<<3 | base.B2i32(f == 0)
	n = Q
	goto p
q:
	if 1 < uint32(f) {
		goto ac
	}
	ar = 1
ad:
	w = Fn2372(m, ar<<2+12)
	a = m.M
	if w == 0 {
		bl = Fn4137(m)
		a = m.M
		n = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = 20189268
	as = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = as + 1
ae:
	Fn2197(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+8))) = 1
	Q = w
	goto ab
ac:
	ar = f
	goto ad
I:
	aI = 3
	aJ = R & aI
	if S&aI != 2 {
		goto af
	}
	if aJ != 2 {
		goto ag
	}
	bp = Fn1712(m, o, l0)
	a = m.M
	g = bp
	goto b
af:
	if aJ != 2 {
		goto ah
	}
	bq = Fn1713(m, l0, o)
	a = m.M
	g = bq
	goto b
ag:
	T = Fn1713(m, l0, o)
	a = m.M
	if T == 0 {
		g = 0
		goto b
	}
	aK = T + 8
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 2 - aL&3 | aL&-8
	g = T
	goto b
ah:
	br = Fn1712(m, l0, o)
	a = m.M
	g = br
	goto b
}
func Fn2132(m *base.Module, l0 int32) int32 {
	a := m.M
	var bC, c, ah, bD, K, L, ai, N, bE, aj, O, bF, B, P, bG, Q int32
	var ak, bH, al, bI, x, R, am, bJ, q, an, bK, bL, ao, S, ap, C int32
	var D, bM, bN, aq, o, ar, as, at, au, T, av, bO, aw, bP, h, f int32
	var ax, k, bQ, l, U, bR, bS, V, W, ay, az, r, aA, bT, aB, aC int32
	var aD, aE, E, bU, X, Y, aF, bV, aG, bW, j, g, aH, b, bX, bY int32
	var bZ, Z, b0, p, aa, b1, b2, b3, aI, aJ, s, b4, aK, aL, b5, aM int32
	var b6, aN, aO, b7, aP, aQ, aR, b8, y, aS, aT, aU, F, G, H, b9 int32
	var aV, ca, t, aW, cb, cc, i, ab, aX, aY, cd, ce, aZ, cf, a0, ac int32
	var cg, ch, ad, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, ci int32
	var bd, cj, be, bf, bg, ck, cl, bh, cm, u, n, cn, co, cp, bi, cq int32
	var cr, bj, bk, v, bl, bm, cs, w, bn, ct, cu, I, bo, bp, bq, br int32
	var d, e, bs, bt, bu, bv, bw, bx, by, bz, z, cv, bA, A, cw, cx int32
	var ae, cy, af, J, cz, bB, cA, ag int32
	_, _ = b7, cA
	bC = m.G0
	c = bC - 48
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ah != 20198424 {
		goto z
	}
	K = 16936737
A:
	L = Fn4796(m)
	a = m.M
	if L != 0 {
		goto B
	}
	R = 0
C:
	if R == 0 {
		goto D
	}
	if 1 <= R {
		goto E
	}
	ag = 0
l:
	m.G0 = c + 48
	return ag
z:
	bD = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	K = bD
	goto A
D:
	S = 0
	ap = 0
	C = *(*int32)(unsafe.Add(a, _consts[13]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	if D == ap {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19]))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[20]))) = bN + -1
	Fn2197(m, D)
	a = m.M
	o = D
G:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+3836)))
	at = as + 4
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	T = o + -8
	*(*int32)(unsafe.Add(a, uint32(au))) = T
	av = o + -4
	bO = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = au | bO&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = S
	*(*int32)(unsafe.Add(a, uint32(o+8))) = S
	aw = ar + 3824
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bP + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = as
	*(*int32)(unsafe.Add(a, uint32(at))) = T
	h = o
H:
	if h == 0 {
		z = S
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
I:
	k = 0
	bQ = m.G0
	l = bQ - 16
	m.G0 = l
	if f == k {
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if U == 20193232 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if bR&536870912 != 0 {
		goto e
	}
	bS = Fn2627(m, U, 20193232)
	a = m.M
	if bS != 0 {
		goto e
	}
J:
	Fn4147(m, 16960634, 3817)
	a = m.M
	j = 0
f:
	m.G0 = l + 16
	if j != 0 {
		goto K
	}
	d = k
	e = 0
a:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto m
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto m
	}
	Fn2144(m, h)
	a = m.M
m:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto n
	}
	Fn2144(m, f)
	a = m.M
n:
	if j == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto g
	}
	Fn2144(m, j)
	a = m.M
g:
	if e == 0 {
		z = d
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		z = d
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		z = d
		goto c
	}
	Fn2144(m, e)
	a = m.M
	z = d
c:
	cv = Fn4125(m)
	a = m.M
	bA = Fn4796(m)
	a = m.M
	if bA == 0 {
		goto b
	}
	A = Fn1801(m, bA, 20276392)
	a = m.M
	if A == 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(A+4)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw+87))))
	if cx&2 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if ae+-1 < 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(A+12)))
	af = ae<<2 + cy + -4
	J = ae
L:
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	if cz == l0 {
		goto M
	}
	bB = J + -1
	if bB < 1 {
		goto b
	}
	af = af + -4
	J = bB
	goto L
B:
	ai = Fn1801(m, L, 20276392)
	a = m.M
	if ai != 0 {
		B = ai
		goto N
	}
	N = -1
	bE = Fn4117(m)
	a = m.M
	if bE != 0 {
		x = N
		goto d
	}
	aj = 0
	O = Fn1558(m, aj)
	a = m.M
	if O == aj {
		x = N
		goto d
	}
	bF = Fn1804(m, L, 20276392, O)
	a = m.M
	if bF < 0 {
		x = N
		goto d
	}
	B = O
N:
	P = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if P+-1 < 0 {
		goto O
	}
	bG = *(*int32)(unsafe.Add(a, uint32(B+12)))
	Q = P<<2 + bG + -4
	ak = P
P:
	bH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bH == l0 {
		x = 1
		goto d
	}
	al = ak + -1
	if 1 <= al {
		Q = Q + -4
		ak = al
		goto P
	}
O:
	bI = Fn1567(m, B, l0)
	a = m.M
	x = bI >> 31
d:
	R = x
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	am = c + 32
	bJ = m.G0
	q = bJ - 48
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = am
	an = q + 12
	Fn2994(m, an)
	a = m.M
	bK = Fn3065(m, an, 17038878, am)
	a = m.M
	if -1 < bK {
		goto Q
	}
	Fn2998(m, q+12)
	a = m.M
	ao = 0
R:
	m.G0 = q + 48
	ag = ao
	goto l
Q:
	bL = Fn3011(m, q+12)
	a = m.M
	ao = bL
	goto R
S:
	h = ap
	goto H
F:
	aq = Fn4220(m, 20187664)
	a = m.M
	if aq == 0 {
		goto S
	}
	o = aq
	goto G
K:
	g = Fn571(m, j)
	a = m.M
	if g != 0 {
		goto T
	}
	d = k
	e = 0
	goto a
e:
	V = 0
	W = f + 8
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	az = Fn1558(m, ay)
	a = m.M
	if az == V {
		j = V
		goto f
	}
	r = az
	aA = ay
U:
	bT = *(*int32)(unsafe.Add(a, uint32(W)))
	if aA == bT {
		goto V
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto o
	}
	Fn2144(m, r)
	a = m.M
o:
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	aE = Fn1558(m, aD)
	a = m.M
	if aE != 0 {
		r = aE
		aA = aD
		goto U
	}
	j = V
	goto f
V:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = E
	bU = Fn1785(m, f, l+12, l+8, E, E)
	a = m.M
	if bU == E {
		goto W
	}
	X = 0
X:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(bV+X))) = Y
	aG = 0
	bW = Fn1785(m, f, l+12, l+8, aG, aG)
	a = m.M
	if bW != 0 {
		X = X + 4
		goto X
	}
W:
	j = r
	goto f
T:
	aH = Fn572(m, g)
	a = m.M
	if aH == 0 {
		goto Z
	}
	b = aH
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX+87))))
	if bY&16 == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bZ < 1 {
		goto p
	}
	Z = c + 44
	b0 = m.G0
	p = b0 - 16
	m.G0 = p
	aa = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aa == 20193232 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aa+84)))
	if b1&536870912 != 0 {
		goto h
	}
	b2 = Fn2627(m, aa, 20193232)
	a = m.M
	if b2 != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	H = -1
q:
	m.G0 = p + 16
	if H != 1 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b9
	aV = c + 16
	ca = m.G0
	t = ca - 48
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aV
	aW = t + 12
	Fn2994(m, aW)
	a = m.M
	cb = Fn3065(m, aW, 16979956, aV)
	a = m.M
	if -1 < cb {
		goto ac
	}
	Fn2998(m, t+12)
	a = m.M
	i = 0
ad:
	m.G0 = t + 48
	ab = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aY
	if aY != 0 {
		goto r
	}
	Fn2144(m, ab)
	a = m.M
r:
	if i == 0 {
		goto ae
	}
	if i == 0 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+84)))
	if ce&33554432 == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ + 1
af:
	cf = *(*int32)(unsafe.Add(a, uint32(h+16)))
	a0 = h + 8
	ac = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cf <= ac {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ac + 1
	cg = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(cg+ac<<2))) = i
	ad = 0
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto u
	}
	Fn2144(m, i)
	a = m.M
u:
	a3 = base.B2i32(ad == 0)
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a4 {
		goto v
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	if a5 != 0 {
		goto v
	}
	Fn2144(m, b)
	a = m.M
v:
	if a3 == 0 {
		d = k
		e = g
		goto a
	}
i:
	bb = Fn572(m, g)
	a = m.M
	if bb != 0 {
		b = bb
		goto aa
	}
Z:
	bc = 0
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = *(*int32)(unsafe.Add(a, uint32(ci+88)))
	if bd == bc {
		be = bc
		goto ai
	}
	cj = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	be = cj
ai:
	if be != 0 {
		d = k
		e = g
		goto a
	}
	bf = 17053331
	bg = Fn12685(m, bf)
	a = m.M
	if -1 < bg {
		goto aj
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cl, 16900328)
	a = m.M
	u = ck
ak:
	if u == 0 {
		d = k
		e = g
		goto a
	}
	n = Fn574(m, h, 16927446)
	a = m.M
	if n != 0 {
		goto al
	}
	v = 0
am:
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto w
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto w
	}
	Fn2144(m, u)
	a = m.M
w:
	if v == 0 {
		d = k
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	cs = m.G0
	w = cs - 48
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	bn = w + 12
	Fn2994(m, bn)
	a = m.M
	ct = Fn3065(m, bn, 17036948, c)
	a = m.M
	if -1 < ct {
		goto an
	}
	Fn2998(m, w+12)
	a = m.M
	I = 0
ao:
	m.G0 = w + 48
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		d = I
		e = g
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		d = I
		e = g
		goto a
	}
	bq = v
	br = I
ap:
	Fn2144(m, bq)
	a = m.M
	d = br
	e = g
	goto a
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	if ba != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
	goto i
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a6 {
		d = k
		e = g
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	a8 = 0
	if a7 != 0 {
		d = a8
		e = g
		goto a
	}
	bq = b
	br = a8
	goto ap
ab:
	a3 = base.B2i32(-1 < H)
	goto ah
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if b3 != 20225472 {
		goto aq
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aI != -1 {
		aR = aI
		goto x
	}
aq:
	aJ = Fn2165(m, b)
	a = m.M
	if aJ != -1 {
		aR = aJ
		goto x
	}
	s = Fn4125(m)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	if b4 == aK {
		goto ar
	}
	Fn4105(m, s)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	H = -1
	goto q
x:
	b8 = Fn1781(m, f, b, aR, p+12)
	a = m.M
	if b8 != -3 {
		goto as
	}
	F = 0
	G = -1
k:
	*(*int32)(unsafe.Add(a, uint32(Z))) = F
	H = G
	goto q
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aL != 20193232 {
		goto at
	}
	aN = 17036955
	aO = aK
au:
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = s
	b7 = Fn4103(m, aO, aN, p)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ
	if aQ != 0 {
		goto j
	}
	Fn2144(m, s)
	a = m.M
	goto j
at:
	b5 = Fn2627(m, aL, 20193232)
	a = m.M
	if b5 != 0 {
		goto av
	}
	aM = 17036996
aw:
	b6 = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = aM
	aO = b6
	goto au
av:
	aM = 17036955
	goto aw
as:
	y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if y == 0 {
		aS = 0
		F = aS
		G = aS
		goto k
	}
	aT = 1
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		F = y
		G = aT
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
	F = y
	G = aT
	goto k
ac:
	cc = Fn3011(m, t+12)
	a = m.M
	i = cc
	goto ad
s:
	Fn4147(m, 16960581, 569)
	a = m.M
	ad = -1
	goto t
ag:
	ch = Fn1566(m, h, i)
	a = m.M
	ad = ch
	goto t
aj:
	bh = 0
	cm = Fn3050(m, bf, bg, 1, bh, bh)
	a = m.M
	u = cm
	goto ak
al:
	cn = *(*int32)(unsafe.Add(a, uint32(n+4)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn+87))))
	if co&2 == 0 {
		goto ax
	}
	cp = *(*int32)(unsafe.Add(a, uint32(n+12)))
	bi = cp
ay:
	cq = *(*int32)(unsafe.Add(a, uint32(n+8)))
	cr = Fn3163(m, u, bi, cq)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		goto y
	}
	Fn2144(m, n)
	a = m.M
y:
	v = cr
	goto am
ax:
	bi = n + 16
	goto ay
an:
	cu = Fn3011(m, w+12)
	a = m.M
	I = cu
	goto ao
az:
	ag = z
	goto l
b:
	Fn4105(m, cv)
	a = m.M
	goto az
M:
	cA = Fn1573(m, A, J+-1, J, 0)
	a = m.M
	goto b
}
func Fn2161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, a7, b, Q, c, R, a8, a9, ba, bb, bc, bd, be, S, z, T int32
	var U, bf, V, bg, bh, W, A, o, X, bi, Y, Z, bj, B, aa, p int32
	var ab, f, g, bk, bl, l, ac, C, bm, bn, bo, bp, bq, i, br, bs int32
	var bt, bu, D, ad, ae, af, E, bv, j, bw, F, bx, by, q, ag, bz int32
	var bA, bB, bC, ah, ai, bD, bE, aj, bF, ak, bG, al, bH, am, r, an int32
	var ao, ap, bI, G, H, s, bJ, bK, aq, ar, as, at, au, av, d, aw int32
	var I, bL, h, J, bM, bN, bO, ax, ay, k, bP, az, aA, bQ, aB, bR int32
	var aC, aD, bS, aE, aF, aG, bT, n, aH, aI, aJ, t, u, K, aK, aL int32
	var bU, aM, bV, bW, aN, bX, aO, bY, aP, bZ, aQ, v, aR, aS, b0, aT int32
	var aU, b1, b2, aV, b3, aW, b4, aX, b5, aY, w, aZ, a0, L, x, a1 int32
	var N, b6, b7, b8, b9, ca, cb, cc, e, cd, ce, cf, cg, ch, ci, a2 int32
	var a3, y, cj, a4, a5, a6, ck, O int32
	_, _, _, _ = bb, bp, bS, b9
	P = 0
	a7 = m.G0
	b = a7 - 32
	m.G0 = b
	Q = 4
	c = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	R = *(*int32)(unsafe.Add(a, uint32(l1+Q)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if a8&16 != 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	bb = Fn4103(m, ba, 17044123, b)
	a = m.M
	O = P
n:
	m.G0 = b + 32
	return O
A:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if bc&2 == 0 {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	be = *(*int32)(unsafe.Add(a, uint32(c+180)))
	S = be + -1
	z = bd + S*28
	T = z + 91548
	if 10 < uint32(S) {
		goto C
	}
	U = z + 97240
D:
	bf = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[21])))
	if bf == c {
		goto E
	}
	V = U
F:
	bg = *(*int32)(unsafe.Add(a, uint32(V+16)))
	W = bg
G:
	if W != 0 {
		goto H
	}
	A = 0
	o = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if o&4096 != 0 {
		B = A
		goto o
	}
	if o&512 != 0 {
		Y = o
		goto I
	}
	X = c + 84
	*(*int32)(unsafe.Add(a, uint32(X))) = o | 256
	Fn2199(m, c)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bi
I:
	if Y&4096 != 0 {
		B = A
		goto o
	}
	Z = 1
	bj = Fn2667(m, c, Z, Z)
	a = m.M
	B = bj
o:
	if B < 0 {
		O = A
		goto n
	}
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = b + 24
	ab = *(*int32)(unsafe.Add(a, _consts[13]))
	f = *(*int32)(unsafe.Add(a, uint32(c+192)))
	g = ab + (f^int32(uint32(l1)>>3))&4095*12
	bk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	if bk != f {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if bl != l1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	if l != 0 {
		goto K
	}
	C = 1
q:
	*(*int32)(unsafe.Add(a, uint32(p))) = C
r:
	E = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = bv & -2
	if j == E {
		q = E
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j+4)))
	F = *(*int32)(unsafe.Add(a, uint32(bw+136)))
	if F == 0 {
		q = E
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j+4)))
	by = *(*int32)(unsafe.Add(a, uint32(bx+140)))
	if by != 0 {
		goto L
	}
	q = F
s:
	if l2 != 0 {
		d = l2
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if ag&4 == 0 {
		goto M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bz != 20225472 {
		goto t
	}
	bA = Fn1902(m, l0, l1, b+28)
	a = m.M
	if bA == 0 {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bB == 0 {
		goto b
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y&1 != 0 {
		goto u
	}
	cj = *(*int32)(unsafe.Add(a, uint32(y)))
	a4 = cj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto u
	}
	Fn2144(m, y)
	a = m.M
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a6
	if a6 != 0 {
		goto v
	}
	Fn2144(m, l1)
	a = m.M
v:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = ck
	goto n
B:
	bh = *(*int32)(unsafe.Add(a, uint32(c+132)))
	W = bh
	goto G
C:
	U = T
	goto D
E:
	V = T
	goto F
p:
	if f != 0 {
		i = f
		goto d
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+206))))
	if 999 < uint32(bm) {
		i = f
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bn != 20225472 {
		i = f
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < bo {
		i = f
		goto d
	}
	bp = Fn2617(m, ab, c)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c+192)))
	i = bq
d:
	br = Fn2632(m, c, l1, p)
	a = m.M
	if -1 < br {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto r
K:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(ac < 1073741824) {
		C = l | 1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	C = l
	goto q
N:
	if i == 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bs != 20225472 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < bt {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))) = bu & -2
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = i
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = l1
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = af
	if af != 0 {
		goto c
	}
	Fn2144(m, D)
	a = m.M
c:
	goto r
b:
	if q == 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aT = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, j, l0, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	if l3 == 0 {
		goto a
	}
	if aT != 0 {
		goto a
	}
	aU = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[25]))
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*int32)(unsafe.Add(a, uint32(b2+88)))
	if aV == aU {
		aW = aU
		goto Q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	aW = b3
Q:
	b4 = Fn4118(m, aW, b1)
	a = m.M
	if b4 == 0 {
		goto a
	}
	aX = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = b5 + 88
	w = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX
	if w == aX {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto h
	}
	Fn2144(m, w)
	a = m.M
h:
	goto a
g:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aw + 1
R:
	I = b + 28
	bL = m.G0
	h = bL - 16
	m.G0 = h
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if J == 20193232 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J+84)))
	if bM&536870912 != 0 {
		goto i
	}
	bN = Fn2627(m, J, 20193232)
	a = m.M
	if bN != 0 {
		goto i
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	K = -1
w:
	m.G0 = h + 16
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto x
	}
	Fn2144(m, d)
	a = m.M
x:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bU != 0 {
		goto a
	}
	if -1 < K {
		goto b
	}
	if l3 == 0 {
		goto a
	}
	aM = 0
	bV = *(*int32)(unsafe.Add(a, _consts[25]))
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = *(*int32)(unsafe.Add(a, uint32(bW+88)))
	if aN == aM {
		aO = aM
		goto S
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	aO = bX
S:
	bY = Fn4118(m, aO, bV)
	a = m.M
	if bY == 0 {
		goto a
	}
	aP = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = bZ + 88
	v = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	if v == aP {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto j
	}
	Fn2144(m, v)
	a = m.M
j:
	goto b
M:
	if ag&16 == 0 {
		goto T
	}
	au = l0 + -12
U:
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 0 {
		goto b
	}
	d = av
	goto g
t:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+-12)))
	if ap != 0 {
		G = ap
		goto V
	}
	bI = Fn1894(m, l0)
	a = m.M
	G = bI
V:
	if G != 0 {
		d = G
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto a
L:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, j, l0, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	if l3 == 0 {
		goto a
	}
	if ah != 0 {
		goto a
	}
	ai = 0
	bD = *(*int32)(unsafe.Add(a, _consts[25]))
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*int32)(unsafe.Add(a, uint32(bE+88)))
	if aj == ai {
		ak = ai
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = bF
W:
	bG = Fn4118(m, ak, bD)
	a = m.M
	if bG == 0 {
		goto a
	}
	al = 0
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	am = bH + 88
	r = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al
	if r == al {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto k
	}
	Fn2144(m, r)
	a = m.M
k:
	goto a
T:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(H+144)))
	if s == 0 {
		goto b
	}
	if -1 < s {
		as = s
		goto X
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(H+16)))
	bK = *(*int32)(unsafe.Add(a, uint32(H+20)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = aq >> 31
	as = (bJ+bK*(aq^ar-ar)+3)&-4 + s
X:
	at = l0 + as
	if at == 0 {
		goto b
	}
	au = at
	goto U
i:
	bO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bO != 20225472 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ax != -1 {
		aG = ax
		goto y
	}
Y:
	ay = Fn2165(m, l1)
	a = m.M
	if ay != -1 {
		aG = ay
		goto y
	}
	k = Fn4125(m)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(k+4)))
	az = *(*int32)(unsafe.Add(a, _consts[4]))
	if bP == az {
		goto Z
	}
	Fn4105(m, k)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	K = -1
	goto w
y:
	bT = Fn1781(m, d, l1, aG, h+12)
	a = m.M
	if bT != -3 {
		goto aa
	}
	t = 0
	u = -1
m:
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	K = u
	goto w
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aA != 20193232 {
		goto ab
	}
	aC = 17036955
	aD = az
ac:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	bS = Fn4103(m, aD, aC, h)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto l
	}
	Fn2144(m, k)
	a = m.M
	goto l
ab:
	bQ = Fn2627(m, aA, 20193232)
	a = m.M
	if bQ != 0 {
		goto ad
	}
	aB = 17036996
ae:
	bR = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = aB
	aD = bR
	goto ac
ad:
	aB = 17036955
	goto ae
aa:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if n == 0 {
		aH = 0
		t = aH
		u = aH
		goto m
	}
	aI = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		t = n
		u = aI
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ + 1
	t = n
	u = aI
	goto m
P:
	if j == 0 {
		goto af
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L&1 == 0 {
		N = L
		goto z
	}
	x = L & -2
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		N = x
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
	N = x
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	goto a
af:
	if l3 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[25]))
	b9 = Fn4103(m, b8, 17049664, b+16)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, _consts[25]))
	cb = Fn4122(m, ca)
	a = m.M
	if cb == b7 {
		goto e
	}
	cc = 0
	e = Fn4125(m)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, _consts[25]))
	ce = Fn4118(m, e, cd)
	a = m.M
	if ce == cc {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e+40)))
	if cf != 0 {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e+36)))
	if cg != 0 {
		goto f
	}
	ch = Fn2171(m, e, 20294932, l1)
	a = m.M
	if ch != 0 {
		goto ag
	}
	ci = Fn2171(m, e, 20295528, l0)
	a = m.M
	if ci == 0 {
		goto f
	}
ag:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
ah:
	goto a
e:
	goto ah
f:
	Fn4105(m, e)
	a = m.M
	goto e
}
func Fn2250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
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
	F = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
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
	H = Fn2253(m, c, c, G, c, c, b+59, aa, d+28)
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
	Fn2254(m, 17059022, d)
	a = m.M
D:
	aB = 0
	a2 = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, _consts[27])) = a2 + 1
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if l == aB {
		f = l
		goto c
	}
	aC = 0
	a3 = *(*int64)(unsafe.Add(a, _consts[28]))
	q = base.I64_extend_i32_u(c)
	O = a3 + q
	*(*int64)(unsafe.Add(a, _consts[28])) = O
	a4 = *(*int64)(unsafe.Add(a, _consts[29]))
	r = a4
E:
	if O <= r {
		goto F
	}
	aD = 0
	s = *(*int64)(unsafe.Add(a, _consts[29]))
	if s == r {
		goto G
	}
	ao = s
H:
	*(*int64)(unsafe.Add(a, _consts[29])) = ao
	if s != r {
		r = s
		goto E
	}
F:
	aE = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, _consts[30])) = a5 + q
	if l2 == aE {
		f = l
		goto c
	}
	aF = 0
	a6 = *(*int64)(unsafe.Add(a, _consts[31]))
	P = a6 + q
	*(*int64)(unsafe.Add(a, _consts[31])) = P
	a7 = *(*int64)(unsafe.Add(a, _consts[32]))
	t = a7
I:
	if P <= t {
		goto J
	}
	aG = 0
	u = *(*int64)(unsafe.Add(a, _consts[32]))
	if u == t {
		goto K
	}
	ap = u
L:
	*(*int64)(unsafe.Add(a, _consts[32])) = ap
	if u != t {
		t = u
		goto I
	}
J:
	aH = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, _consts[33])) = a8 + q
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
	Fn2252(m, 17058847, b+32)
	a = m.M
	if l2 == 0 {
		goto d
	}
	if c == 0 {
		goto d
	}
	aI = 0
	a9 = *(*int64)(unsafe.Add(a, _consts[31]))
	Q = a9 - base.I64_extend_i32_u(c)
	*(*int64)(unsafe.Add(a, _consts[31])) = Q
	ba = *(*int64)(unsafe.Add(a, _consts[32]))
	v = ba
M:
	if Q <= v {
		goto d
	}
	aJ = 0
	w = *(*int64)(unsafe.Add(a, _consts[32]))
	if w == v {
		goto N
	}
	aq = w
O:
	*(*int64)(unsafe.Add(a, _consts[32])) = aq
	if w != v {
		v = w
		goto M
	}
d:
	if c == 0 {
		goto g
	}
	aK = 0
	bb = *(*int64)(unsafe.Add(a, _consts[28]))
	R = bb - base.I64_extend_i32_u(c)
	*(*int64)(unsafe.Add(a, _consts[28])) = R
	bc = *(*int64)(unsafe.Add(a, _consts[29]))
	x = bc
P:
	if R <= x {
		goto g
	}
	aL = 0
	y = *(*int64)(unsafe.Add(a, _consts[29]))
	if y == x {
		goto Q
	}
	ar = y
R:
	*(*int64)(unsafe.Add(a, _consts[29])) = ar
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
	ae = Fn12444(m, n)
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
	aN = *(*int32)(unsafe.Add(a, _consts[34]))
	if aN != 0 {
		goto X
	}
	Fn2216(m, 20205384)
	a = m.M
X:
	aO = *(*int32)(unsafe.Add(a, _consts[35]))
	if aO != 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, _consts[36]))
	if aP != 0 {
		goto Y
	}
	Fn2216(m, 20205344)
	a = m.M
Y:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[37]))
	if aR == aQ {
		goto i
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[38]))
	if aT < aS {
		goto h
	}
	aU = 0
	ah = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = ah + 1
	aV = *(*int32)(unsafe.Add(a, _consts[38]))
	if aV < ah {
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b
	Fn2217(m, 17052964, 17059022, b)
	a = m.M
i:
	m.G0 = J + 16
W:
	ai = 0
	bd = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, _consts[27])) = bd + 1
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == ai {
		g = ai
		goto a
	}
	aW = 0
	be = *(*int64)(unsafe.Add(a, _consts[28]))
	as = base.I64_extend_i32_u(n)
	S = be + as
	*(*int64)(unsafe.Add(a, _consts[28])) = S
	bf = *(*int64)(unsafe.Add(a, _consts[29]))
	z = bf
Z:
	if S <= z {
		goto aa
	}
	aX = 0
	A = *(*int64)(unsafe.Add(a, _consts[29]))
	if A == z {
		goto ab
	}
	at = A
ac:
	*(*int64)(unsafe.Add(a, _consts[29])) = at
	if A != z {
		z = A
		goto Z
	}
aa:
	aj = 0
	bg = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, _consts[30])) = bg + as
	j = (ac + p) & (aj - e)
	if l2 == aj {
		L = p
		N = j
		goto f
	}
	aY = 0
	bh = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, _consts[40])) = bh + 1
	if j == aY {
		goto e
	}
	if c == 0 {
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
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
	bi = *(*int64)(unsafe.Add(a, _consts[31]))
	au = base.I64_extend_i32_u(c)
	T = bi + au
	*(*int64)(unsafe.Add(a, _consts[31])) = T
	bj = *(*int64)(unsafe.Add(a, _consts[32]))
	B = bj
ah:
	if T <= B {
		goto ai
	}
	a0 = 0
	C = *(*int64)(unsafe.Add(a, _consts[32]))
	if C == B {
		goto aj
	}
	av = C
ak:
	*(*int64)(unsafe.Add(a, _consts[32])) = av
	if C != B {
		B = C
		goto ah
	}
ai:
	a1 = 0
	bk = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, _consts[33])) = bk + au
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
func Fn2256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bm, b, al, bn, am, an, bo, bp, bq, K, ao, L, br, ap, aq, e int32
	var f, N, ar, as, n, O, h, P, Q, bs, bt, bu, bv, at, bw, bx int32
	var by, bz, au, av, g, bA, bB, i, R, bC, aw, c, bD, S, ax, j int32
	var T, bE, U, ay, az, V, o, p, aA, W, aB, aC, aD, aE, aF, aG int32
	var X, aH, q, aI, aJ, aK, r, bF, aL, Y, aM, bG, bH, bI, bJ, aN int32
	var k, Z, aO, aa, aP, s, ab, ac, t, u, aQ, v, aR, aS, aT, bK int32
	var aU, aV, aW, aX, aY, ad, aZ, ae, d, a0, a1, bL, bM, bN, a2, bO int32
	var a3, a4, a5, w, x, a6, a7, a8, a9, l, ba, bb, bc int32
	var bP, bd, af, bQ, y, z, be, bR, bS, bT, bU, ag, bV, A, B, bf int64
	var bW, ah, bX, C, D, bg, bY, ai, bZ, E, F, bh, b0, aj, b1, G int64
	var H, bi, bj, b2, ak, b3, I, J, bk, bl int64
	_, _, _, _, _, _, _, _, _, _, _, _ = bo, bp, bs, bt, bu, bv, bw, bx, by, bz, bH, bI
	bm = m.G0
	b = bm - 80
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 2 < uint32(al+-3) {
		goto o
	}
	if uint32(l1) <= uint32(l2) {
		goto p
	}
	bn = 0
	bP = *(*int64)(unsafe.Add(a, _consts[31]))
	am = l1 - l2
	if uint32(l1) < uint32(am) {
		goto q
	}
	an = am
r:
	bd = base.I64_extend_i32_u(an)
	af = bP + bd
	*(*int64)(unsafe.Add(a, _consts[31])) = af
	bQ = *(*int64)(unsafe.Add(a, _consts[32]))
	y = bQ
s:
	if af <= y {
		goto t
	}
	bo = 0
	z = *(*int64)(unsafe.Add(a, _consts[32]))
	if z == y {
		goto u
	}
	be = z
v:
	*(*int64)(unsafe.Add(a, _consts[32])) = be
	if z != y {
		y = z
		goto s
	}
t:
	bp = 0
	bR = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, _consts[33])) = bR + bd
p:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	bS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bT
	K = b + 8
	ao = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if 2 < uint32(ao+-3) {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if L != 0 {
		f = L
		goto f
	}
	if 524287 < uint32(l1) {
		goto w
	}
	br = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if br != 0 {
		goto x
	}
	ap = 4096
y:
	e = ap
c:
	if uint32(l1) < uint32(e^-1) {
		goto z
	}
	f = l1
f:
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	if N != l0 {
		goto A
	}
	n = l0
	O = f
	h = f
B:
	if ao != 4 {
		goto C
	}
	if n == 0 {
		goto a
	}
	if uint32(h) < 1073741824 {
		goto a
	}
	P = n
	Q = h
D:
	if P == 0 {
		goto g
	}
	bs = 0
	bU = *(*int64)(unsafe.Add(a, _consts[31]))
	ag = bU + -1073741824
	*(*int64)(unsafe.Add(a, _consts[31])) = ag
	bV = *(*int64)(unsafe.Add(a, _consts[32]))
	A = bV
E:
	if ag <= A {
		goto F
	}
	bt = 0
	B = *(*int64)(unsafe.Add(a, _consts[32]))
	if B == A {
		goto G
	}
	bf = B
H:
	*(*int64)(unsafe.Add(a, _consts[32])) = bf
	if B != A {
		A = B
		goto E
	}
F:
	bu = 0
	bW = *(*int64)(unsafe.Add(a, _consts[28]))
	ah = bW + -1073741824
	*(*int64)(unsafe.Add(a, _consts[28])) = ah
	bX = *(*int64)(unsafe.Add(a, _consts[29]))
	C = bX
I:
	if ah <= C {
		goto g
	}
	bv = 0
	D = *(*int64)(unsafe.Add(a, _consts[29]))
	if D == C {
		goto J
	}
	bg = D
K:
	*(*int64)(unsafe.Add(a, _consts[29])) = bg
	if D != C {
		C = D
		goto I
	}
g:
	at = 1073741824
	if Q < at {
		P = P + at
		Q = Q + -1073741824
		goto D
	}
a:
	bc = 0
	Fn2260(m, bc, bc)
	a = m.M
b:
	m.G0 = b + 80
	return
o:
	if al != 6 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if au < 1 {
		goto L
	}
	av = au + -1
M:
	g = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[41])))
	if g != 0 {
		goto N
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	Fn2215(m, 28, 17053508, b+32)
	a = m.M
	goto b
q:
	an = bn
	goto r
u:
	be = af
	goto v
w:
	if 2097152 <= uint32(l1) {
		goto O
	}
	e = 65536
	goto c
x:
	ap = 65536
	goto y
O:
	if !(8388608 <= uint32(l1)) {
		e = 262144
		goto c
	}
	if uint32(l1) < 33554432 {
		goto P
	}
	aq = 4194304
Q:
	e = aq
	goto c
P:
	aq = 1048576
	goto Q
z:
	f = (l1 + e + -1) & (0 - e)
	goto f
A:
	ar = l0 - N
	if L != 0 {
		goto R
	}
	as = ar
S:
	n = N
	O = f - ar
	h = as + f
	goto B
R:
	as = 0
	goto S
C:
	if n == 0 {
		goto a
	}
	if O == 0 {
		goto h
	}
	bw = 0
	bY = *(*int64)(unsafe.Add(a, _consts[31]))
	ai = bY - base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, _consts[31])) = ai
	bZ = *(*int64)(unsafe.Add(a, _consts[32]))
	E = bZ
T:
	if ai <= E {
		goto h
	}
	bx = 0
	F = *(*int64)(unsafe.Add(a, _consts[32]))
	if F == E {
		goto U
	}
	bh = F
V:
	*(*int64)(unsafe.Add(a, _consts[32])) = bh
	if F != E {
		E = F
		goto T
	}
h:
	if h == 0 {
		goto a
	}
	by = 0
	b0 = *(*int64)(unsafe.Add(a, _consts[28]))
	aj = b0 - base.I64_extend_i32_u(h)
	*(*int64)(unsafe.Add(a, _consts[28])) = aj
	b1 = *(*int64)(unsafe.Add(a, _consts[29]))
	G = b1
W:
	if aj <= G {
		goto a
	}
	bz = 0
	H = *(*int64)(unsafe.Add(a, _consts[29]))
	if H == G {
		goto X
	}
	bi = H
Y:
	*(*int64)(unsafe.Add(a, _consts[29])) = bi
	if H != G {
		G = H
		goto W
	}
	goto a
G:
	bf = ag
	goto H
J:
	bg = ah
	goto K
U:
	bh = ai
	goto V
X:
	bi = aj
	goto Y
N:
	bB = *(*int32)(unsafe.Add(a, uint32(g+32)))
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = int32(uint32(i) >> 5)
	if uint32(R) < uint32(bB) {
		goto Z
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	Fn2215(m, 28, 17053575, b+64)
	a = m.M
	goto b
L:
	av = 132
	goto M
Z:
	aw = l1 + 4194303
	c = int32(uint32(aw) >> 22)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if bD != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(g+92)))
	if S == 0 {
		goto i
	}
	if l2 == l1 {
		goto d
	}
	ax = int32(uint32(i) >> 5)
	j = i & 31
	if 32 < uint32(j+c) {
		goto aa
	}
	if 31 < uint32(c) {
		Y = -1
		goto j
	}
	if c != 0 {
		goto ab
	}
	Y = 0
j:
	aM = S + ax<<2
	bG = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bG & (Y ^ -1)
k:
	if l2 == 0 {
		goto d
	}
	bH = 20199560
	b2 = *(*int64)(unsafe.Add(a, _consts[31]))
	ak = b2 - base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, _consts[31])) = ak
	bI = 20199552
	b3 = *(*int64)(unsafe.Add(a, _consts[32]))
	I = b3
ac:
	if ak <= I {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, _consts[32]))
	bJ = base.B2i32(J == I)
	if J == I {
		goto ad
	}
	bk = J
ae:
	*(*int64)(unsafe.Add(a, _consts[32])) = bk
	if bJ == 0 {
		I = J
		goto ac
	}
d:
	Fn2259(m, g, i, c)
	a = m.M
i:
	aN = g + 104
	k = i & 31
	if 32 < uint32(k+c) {
		goto af
	}
	if 134217727 < uint32(aw) {
		l = -1
		goto l
	}
	if c != 0 {
		goto ag
	}
	l = 0
l:
	ba = aN + R<<2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb & (l ^ -1)
	if bb&l != l {
		goto e
	}
	goto a
ab:
	aL = -1
	Y = int32(int64(aL<<(uint(c)%32))^int64(aL)) << (uint(j) % 32)
	goto j
aa:
	T = S + ax<<2
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	U = -1
	ay = 32 - j
	if j != 0 {
		goto ah
	}
	az = U
ai:
	*(*int32)(unsafe.Add(a, uint32(T))) = bE & (az ^ -1)
	V = T + 4
	o = c - ay
	p = int32(uint32(o) >> 5)
	if p == 0 {
		r = V
		goto m
	}
	aA = p & 3
	if aA == 0 {
		X = V
		aH = p
		goto aj
	}
	W = V
	aB = p
	aC = aA
ak:
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	aD = W + 4
	aE = -1
	aF = aB + aE
	aG = aC + aE
	if aG != 0 {
		W = aD
		aB = aF
		aC = aG
		goto ak
	}
	X = aD
	aH = aF
aj:
	if uint32(o) < 128 {
		r = X
		goto m
	}
	q = X
	aI = aH
al:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = bj
	*(*int64)(unsafe.Add(a, uint32(q+8))) = bj
	aJ = q + 16
	aK = aI + -4
	if aK != 0 {
		q = aJ
		aI = aK
		goto al
	}
	r = aJ
m:
	if o&31 == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bF & (int32(-1) << (uint(o) % 32))
	goto k
ah:
	az = int32(int64(U<<(uint(ay)%32))^int64(U)) << (uint(j) % 32)
	goto ai
ad:
	bk = ak
	goto ae
e:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	Fn2215(m, 6, 17053734, b+48)
	a = m.M
	goto b
am:
	if x&1 != 0 {
		goto a
	}
	goto e
ag:
	a9 = -1
	l = int32(int64(a9<<(uint(c)%32))^int64(a9)) << (uint(k) % 32)
	goto l
af:
	Z = aN + R<<2
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = -1
	aP = 32 - k
	if k != 0 {
		goto an
	}
	s = aa
ao:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO & (s ^ -1)
	ab = base.B2i32(aO&s == s)
	ac = Z + 4
	t = c - aP
	u = int32(uint32(t) >> 5)
	if u == 0 {
		w = ac
		x = ab
		goto n
	}
	aQ = u & 3
	if aQ == 0 {
		ad = ac
		aZ = u
		ae = ab
		goto ap
	}
	v = ac
	aR = u
	aS = ab
	aT = aQ << 2
aq:
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	aU = v + 4
	aV = -1
	aW = aR + aV
	aX = base.B2i32(bK == aV) & aS
	aY = aT + -4
	if aY != 0 {
		v = aU
		aR = aW
		aS = aX
		aT = aY
		goto aq
	}
	ad = aU
	aZ = aW
	ae = aX
ap:
	if uint32(t) < 128 {
		w = ad
		x = ae
		goto n
	}
	d = ad
	a0 = aZ
	a1 = ae
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = bl
	bN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a2 = d + 8
	bO = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(a2))) = bl
	a3 = base.B2i32(bM&(bL&(bN&bO)) == -1) & a1
	a4 = d + 16
	a5 = a0 + -4
	if a5 != 0 {
		d = a4
		a0 = a5
		a1 = a3
		goto ar
	}
	w = a4
	x = a3
n:
	if t&31 == 0 {
		goto am
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	a7 = -1
	a8 = a7 << (uint(t) % 32)
	*(*int32)(unsafe.Add(a, uint32(w))) = a6 & a8
	if base.B2i32(int32(int64(a6)|int64(a8)) == a7)&x != 0 {
		goto a
	}
	goto e
an:
	s = int32(int64(aa<<(uint(aP)%32))^int64(aa)) << (uint(k) % 32)
	goto ao
}
func Fn2386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
			aK = *(*int32)(unsafe.Add(a, _consts[42]))
			if aK != 0 {
			} else {
				Fn2216(m, 20205644)
				a = m.M
			}
			p = T + aI<<15
			q = n << 15
			aL = *(*int32)(unsafe.Add(a, _consts[43]))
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
									Fn2254(m, 17053646, d)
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
						a2 = *(*int32)(unsafe.Add(a, _consts[44]))
						ao = Fn12342(m, a2, 1, w+8)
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
							*(*int32)(unsafe.Add(a, _consts[45])) = ao
							aq = -1
						}
						m.G0 = w + 16
						if aq != 0 {
							a5 = 0
							a6 = m.G0
							ar = 16
							k = a6 - ar
							m.G0 = k
							a7 = Fn12324(m, 20130272, k)
							a = m.M
							be = *(*int64)(unsafe.Add(a, _consts[46]))
							bf = *(*int64)(unsafe.Add(a, uint32(k)))
							a8 = *(*int32)(unsafe.Add(a, _consts[47]))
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
							as = *(*int32)(unsafe.Add(a, _consts[48]))
							if l < x {
								if as != 0 {
									aD = x
								} else {
									Fn2216(m, 20205844)
									a = m.M
									bj = *(*int64)(unsafe.Add(a, uint32(l0+32)))
									aD = bj
								}
								bk = int64(*(*int32)(unsafe.Add(a, _consts[49])))
								*(*int64)(unsafe.Add(a, uint32(l0+32))) = aD + bk
							} else {
								if as != 0 {
								} else {
									Fn2216(m, 20205844)
									a = m.M
								}
								aB = int64(*(*int32)(unsafe.Add(a, _consts[49])))
								if l < x+aB {
									bb = *(*int32)(unsafe.Add(a, _consts[48]))
									if bb != 0 {
										aC = aB
									} else {
										Fn2216(m, 20205844)
										a = m.M
										bi = int64(*(*int32)(unsafe.Add(a, _consts[49])))
										aC = bi
									}
									*(*int64)(unsafe.Add(a, uint32(l0+32))) = aC + l
								} else {
									Fn2277(m, l0, 1)
									a = m.M
								}
							}
						} else {
							ba = *(*int32)(unsafe.Add(a, _consts[42]))
							if ba != 0 {
							} else {
								Fn2216(m, 20205644)
								a = m.M
							}
							bh = int64(*(*int32)(unsafe.Add(a, _consts[43])))
							*(*int64)(unsafe.Add(a, uint32(l0+32))) = l + bh
						}
					}
				}
			} else {
				Fn2305(m, l0, p, q)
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
func Fn2600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, b, w, S, aN, aO, T, aP, n, g, U, aQ, x, V, W, aR int32
	var aS, aT, aU, X, aV, aW, aX, k, Y, Z, e, aa, aY, ab, aZ, ac int32
	var a0, y, ad, ae, o, af, a1, z, a2, A, ag, ah, a3, ai, a4, a5 int32
	var aj, B, ak, h, p, C, f, D, al, am, q, E, F, i, r, a6 int32
	var a7, c, a8, a9, ba, bb, an, bc, bd, s, t, be, bf, bg, G, bh int32
	var bi, ao, ap, l, aq, ar, H, I, bj, bk, bl, bm, bn, as, j, J int32
	var at, u, K, au, L, av, bo, aw, N, ax, bp, ay, O, az, aA, P int32
	var aB, aC, aD, aE, aF, Q, aG, bq, aH, br, aI, aJ, R, aK, bs, bt int32
	var v, aL, d int32
	_, _ = aX, bm
	aM = m.G0
	b = aM - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = *(*int32)(unsafe.Add(a, uint32(w+48)))
	if S == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(S+132)))
	if aN == 0 {
		goto f
	}
	aO = 0
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	aP = m.G0
	n = aP - 16
	m.G0 = n
	g = Fn507(m, l1)
	a = m.M
	if g != 0 {
		goto o
	}
	e = -1
d:
	m.G0 = n + 16
	if e != -1 {
		goto p
	}
	aa = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if ab == aa {
		ac = aa
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ac = aZ
q:
	if ac != 0 {
		d = aO
		goto a
	}
r:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aJ = aI + e
	if aJ < 0 {
		goto s
	}
	R = aJ
	aK = aI
t:
	if R < aK {
		goto u
	}
s:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, bt, 16929500)
	a = m.M
	d = bs
a:
	m.G0 = b + 16
	return d
u:
	v = *(*int32)(unsafe.Add(a, uint32(l0+R<<2+16)))
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		d = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
	d = v
	goto a
f:
	if w != 20214992 {
		goto v
	}
	y = 0
	ad = b + 12
	ae = b + 8
	o = b + 4
	af = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if af != 20198636 {
		goto w
	}
	A = 1
x:
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	ag = A
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ah != 20198636 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ag >> 31 & 2147483647
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ai != 20198636 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4>>31 ^ 2147483647
C:
	B = 0
g:
	if B < 0 {
		d = y
		goto a
	}
	ak = 8
	h = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	p = b + 12
	C = b + ak
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if -1 < D {
		goto D
	}
	al = D + h
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if -1 < al {
		goto h
	}
	am = f >> 31
E:
	*(*int32)(unsafe.Add(a, uint32(p))) = am
h:
	q = *(*int32)(unsafe.Add(a, uint32(C)))
	if -1 < q {
		goto F
	}
	E = q + h
	*(*int32)(unsafe.Add(a, uint32(C))) = E
	if -1 < E {
		i = E
		goto i
	}
	F = f >> 31
G:
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	i = F
i:
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if -1 < f {
		goto H
	}
	if i < r {
		goto I
	}
	c = 0
e:
	if 1 <= c {
		goto J
	}
	d = 20309452
	goto a
p:
	if e < 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = e
	aK = a0
	goto t
o:
	U = Fn1656(m, g)
	a = m.M
	if U != -1 {
		k = U
		goto j
	}
	aQ = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if V == aQ {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if W == 0 {
		goto b
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	aT = Fn4118(m, W, aS)
	a = m.M
	if aT == aR {
		goto b
	}
	Fn4109(m, x)
	a = m.M
	if T != 0 {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aU&3 == 2 {
		goto L
	}
	X = 2147483647
M:
	k = X
j:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		e = k
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		e = k
		goto d
	}
	Fn2144(m, g)
	a = m.M
	e = k
	goto d
b:
	k = -1
	goto j
K:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	aX = Fn4108(m, x, T, 16871016, n)
	a = m.M
	goto b
L:
	X = -2147483648
	goto M
k:
	J = l0 + 16
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 1 {
		az = at
		aA = 0
		goto N
	}
	u = j + 20
	K = at
	au = 0
O:
	L = *(*int32)(unsafe.Add(a, uint32(J+K<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
P:
	*(*int32)(unsafe.Add(a, uint32(u+-4))) = L
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = bo + K
	N = *(*int32)(unsafe.Add(a, uint32(J+aw<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = bp + aw
	O = au + 2
	if c&2147483646 != O {
		u = u + 8
		K = ay
		au = O
		goto O
	}
	if c&1 == 0 {
		goto R
	}
	az = ay
	aA = O
N:
	P = *(*int32)(unsafe.Add(a, uint32(J+az<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aB {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aB + 1
S:
	*(*int32)(unsafe.Add(a, uint32(j+16+aA<<2))) = P
R:
	aC = *(*int32)(unsafe.Add(a, _consts[13]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+3836)))
	aE = aD + 4
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	Q = j + -8
	*(*int32)(unsafe.Add(a, uint32(aF))) = Q
	aG = j + -4
	bq = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF | bq&3
	aH = aC + 3824
	br = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = br + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aD
	*(*int32)(unsafe.Add(a, uint32(aE))) = Q
	d = j
	goto a
T:
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	as = Fn1132(m, bn)
	a = m.M
	if as == 0 {
		d = y
		goto a
	}
	j = as
	goto k
v:
	bj = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[4]))
	bm = Fn4103(m, bl, 16849781, b)
	a = m.M
	d = bk
	goto a
l:
	B = aj
	goto g
w:
	a1 = Fn3784(m, af, o)
	a = m.M
	if a1 == 0 {
		aj = -1
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z == -2147483648 {
		A = -2147483647
		goto x
	}
	if z != 0 {
		ag = z
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, a2, 16875844)
	a = m.M
	B = -1
	goto g
m:
	aj = -1
	goto l
z:
	a3 = Fn3784(m, ah, ad)
	a = m.M
	if a3 == 0 {
		goto m
	}
	goto A
B:
	a5 = Fn3784(m, ai, ae)
	a = m.M
	if a5 != 0 {
		goto C
	}
	goto m
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a8 != 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a9 != 1 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != ba {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bb != 20216096 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an <= 1073741823 {
		goto U
	}
	d = l0
	goto a
D:
	if D < h {
		goto h
	}
	am = f>>31 + h
	goto E
F:
	if q < h {
		i = q
		goto i
	}
	F = f>>31 + h
	goto G
H:
	if r < i {
		goto V
	}
	c = 0
	goto e
I:
	a6 = base.I32_div_s(r+(i^-1), 0-f)
	c = a6 + 1
	goto e
V:
	a7 = base.I32_div_s(i+(r^-1), f)
	c = a7 + 1
	goto e
c:
	if 20 < uint32(c) {
		goto W
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	s = bd + c<<3
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
	if t == bc {
		goto n
	}
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16]))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17]))) = bf + -1
	Fn2197(m, t)
	a = m.M
	I = t
X:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = -1
	j = I
	goto k
U:
	*(*int32)(unsafe.Add(a, uint32(l0))) = an + 1
	d = l0
	goto a
n:
	bg = 20216096
	if -1 < c {
		goto Y
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	H = 0
Z:
	if H == 0 {
		d = y
		goto a
	}
	I = H
	goto X
W:
	if 536870907 < uint32(c) {
		goto T
	}
	goto n
Y:
	G = 0
	bh = *(*int32)(unsafe.Add(a, _consts[50]))
	bi = *(*int32)(unsafe.Add(a, _consts[51]))
	ao = 3
	ap = *(*int32)(unsafe.Add(a, _consts[52]))
	l = Fn4221(m, (bh+bi*c+ao)&-4, (int32(uint32(ap)>>14)&1+base.B2i32(ap&24 != G))<<(uint(ao)%32))
	a = m.M
	if l == G {
		ar = G
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = bg
	aq = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < aq {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = aq + 1
ab:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = c
	ar = l
aa:
	H = ar
	goto Z
}
func Fn3047(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(q))) = 16960939
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1921
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = Fn4108(m, aA, aB, 16879944, q)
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
		d = 20275416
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
	b = 20275416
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
	S = t<<5 + 20301252
C:
	d = S
	goto a
B:
	S = t*24 + 20302276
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
	a3 = Fn4103(m, a2, 16967181, p)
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
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aF, 16786371)
	a = m.M
	b = aE
	goto b
F:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aN, 16786321)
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
		aG = Fn4137(m)
		a = m.M
		b = aG
		goto b
	}
	c = Fn2372(m, r+h*(e+1))
	a = m.M
	if c == 0 {
		aH = Fn4137(m)
		a = m.M
		b = aH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20225472
	Z = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = Z + 1
G:
	Fn2197(m, c)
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
	Fn2144(m, b)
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
	P = 20275416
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
	ap = 20275416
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
	o = at*24 + 20302276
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
	o = at<<5 + 20301252
	goto Q
}
func Fn3125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3664(m *base.Module, l0 int32) int32 {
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
	Fn2144(m, d)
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
	aX = *(*int32)(unsafe.Add(a, _consts[55]))
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if ag == x {
		ah = x
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = aZ
r:
	a0 = Fn4118(m, ah, aX)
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
	Fn2144(m, p)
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
	Fn2144(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 2
	if i != 0 {
		goto v
	}
	ap = 17053428
w:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ap
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	a6 = Fn4103(m, a5, 16937006, e)
	a = m.M
	c = a6
	goto a
n:
	if b != 0 {
		goto x
	}
	f = 20309452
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
	I = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn2144(m, t)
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
	Fn2144(m, f)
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
		Fn4147(m, 16960884, 40)
		a = m.M
		f = 0
		goto d
	}
	if 20 < uint32(b) {
		goto B
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[13]))
	l = aM + b<<3
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	if n == aL {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17]))) = aO + -1
	Fn2197(m, n)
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
	S = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Q = Fn4137(m)
	a = m.M
	if Q != 0 {
		g = Q
		goto D
	}
	goto l
k:
	P = Fn4222(m, 20216096, b)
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
	aB = 17022557
H:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aB
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	bf = Fn4103(m, be, 16936908, e+16)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[55]))
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if at == z {
		au = z
		goto J
	}
	bb = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bb
J:
	bc = Fn4118(m, au, a9)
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
	Fn2144(m, r)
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
	ap = 17022557
	goto w
G:
	aB = 17053428
	goto H
}
func Fn4378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[56]))
	if a6 == a7 {
		d = l0
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[56]))
	i = Fn4780(m, a8, 5)
	a = m.M
	if i == 0 {
		goto p
	}
	a9 = Fn5115(m)
	a = m.M
	q = i + 16
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ba | 2
	*(*int32)(unsafe.Add(a, uint32(i+108))) = a9
	bb = *(*int32)(unsafe.Add(a, _consts[57]))
	if bb != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = i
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
	bh = Fn4453(m, l1, l2, b+24)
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
	Fn4147(m, 16960939, 2441)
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
	Fn4009(m, k)
	a = m.M
H:
	V = k + 16
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bf & -17
	r = 0
	*(*int32)(unsafe.Add(a, uint32(k+32))) = r
	*(*int32)(unsafe.Add(a, _consts[13])) = r
	*(*int32)(unsafe.Add(a, _consts[0])) = r
	bg = *(*int32)(unsafe.Add(a, uint32(k+8)))
	Fn4269(m, bg, k, r)
	a = m.M
G:
	if i == 0 {
		goto I
	}
	Fn4781(m, i)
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
	Fn2144(m, c)
	a = m.M
	goto a
g:
	if c == 0 {
		goto a
	}
	goto f
J:
	ct = *(*int32)(unsafe.Add(a, _consts[58]))
	cu = Fn12625(m, ct)
	a = m.M
	Fn4723(m, cu, 1, 16798323, 16782772, -1)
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
	aC = *(*int32)(unsafe.Add(a, _consts[13]))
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
	b9 = *(*int32)(unsafe.Add(a, _consts[60]))
	ca = Fn4103(m, b9, 16810184, b)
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
		l = 16878748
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
	bU = *(*int32)(unsafe.Add(a, _consts[3]))
	bV = Fn4103(m, bU, 16879828, j)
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
	Fn4120(m, 16865670, F, F)
	a = m.M
	m.G0 = G + aB
	b1 = Fn4117(m)
	a = m.M
	if b1 == 0 {
		goto u
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	b4 = Fn4122(m, b3)
	a = m.M
	if b4 == b2 {
		goto S
	}
	Fn4127(m)
	a = m.M
u:
	Fn4760(m, d)
	a = m.M
	b5 = Fn4806(m, l0)
	a = m.M
	Fn4791(m, d)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn4116(m, b6, 16878206)
	a = m.M
	goto a
q:
	bI = base.B2i32(d == l0)
	if d == l0 {
		c = e
		goto T
	}
	bJ = Fn4117(m)
	a = m.M
	if bJ == 0 {
		goto v
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = Fn4122(m, bL)
	a = m.M
	if bM == bK {
		goto U
	}
	Fn4127(m)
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
	Fn2144(m, e)
	a = m.M
j:
	Fn4760(m, d)
	a = m.M
	bN = Fn4806(m, l0)
	a = m.M
	Fn4791(m, d)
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
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20197680
	bR = Fn4361(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bR
V:
	ay = Fn2101(m, 0, l3, 1013, g)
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
	if au == 20198044 {
		goto w
	}
	bD = Fn2627(m, au, 20198044)
	a = m.M
	if bD != 0 {
		goto w
	}
	Fn4147(m, 16960855, 833)
	a = m.M
	av = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	bG = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	bH = Fn4371(m, d, bF, bG, g, b+4)
	a = m.M
	D = bH
	goto q
s:
	bn = *(*int32)(unsafe.Add(a, _consts[13]))
	al = b + 4
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	bp = Fn3053(m, bn, bo, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al))) = bp
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bq = m.G0
	u = bq - 16
	m.G0 = u
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an == 20198044 {
		goto x
	}
	br = Fn2627(m, an, 20198044)
	a = m.M
	if br != 0 {
		goto x
	}
	bs = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bs, 16923486)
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
	Fn2144(m, v)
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
	o = Fn3042(m, X, ad)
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
	bt = Fn4117(m)
	a = m.M
	if bt != 0 {
		p = ao
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bu, 16986391)
	a = m.M
	p = ao
	goto c
aq:
	ap = Fn2105(m, e)
	a = m.M
	if ap == 0 {
		bv = *(*int32)(unsafe.Add(a, _consts[3]))
		bw = Fn2106(m, e)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(u))) = bw
		bx = Fn4103(m, bv, 16964383, u)
		a = m.M
		p = -1
		goto c
	}
	by = Fn1870(m, ap, 16966649, am)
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
	Fn4848(m, 0)
	a = m.M
	goto v
ar:
	Fn4105(m, w)
	a = m.M
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = s
	bY = *(*int32)(unsafe.Add(a, _consts[3]))
	bZ = Fn4103(m, bY, aA, j+16)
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
	Fn4105(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = s
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	bX = Fn4135(m, bW, l, j+32)
	a = m.M
	goto i
N:
	l = 16878867
	goto b
R:
	l = 16923138
	goto b
Q:
	l = 16923082
	goto b
P:
	l = 16906611
	goto b
O:
	l = 16801287
	goto b
S:
	Fn4848(m, 0)
	a = m.M
	goto u
t:
	if d == l0 {
		goto as
	}
	aE = Fn4423(m, l0, D, l2)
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
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	if y == aJ {
		goto at
	}
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19]))) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20]))) = ce + -1
	Fn2197(m, y)
	a = m.M
	n = y
au:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
	aL = *(*int32)(unsafe.Add(a, _consts[13]))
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
	aR = 20198636
	ci = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+84)))
	if cj&33554432 == 0 {
		goto ax
	}
	aS = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = aS + 1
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
	aK = Fn4220(m, 20187664)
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
	Fn2144(m, c)
	a = m.M
l:
	Fn4147(m, 16960581, 480)
	a = m.M
	O = -1
B:
	if O < 0 {
		goto f
	}
	cs = Fn510(m, aG, cb, c)
	a = m.M
	if cs < 0 {
		goto f
	}
	P = c
	goto h
ax:
	Fn4147(m, 16960581, 569)
	a = m.M
	N = -1
	goto A
az:
	cm = Fn1566(m, h, aR)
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
	Fn2144(m, c)
	a = m.M
m:
	cq = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4116(m, cq, 16929323)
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
	Fn2144(m, z)
	a = m.M
n:
	O = 0
	goto B
}
func Fn4969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aZ, e, a0, a1, s, a2, l, B, a3, a4, a5, a6, O, P, n, a7 int32
	var Q, a8, R, C, S, T, a9, f, U, V, b, q, ba, g, D, bb int32
	var bc, bd, W, X, t, o, be, Y, Z, bf, aa, bg, ab, ac, bh, ad int32
	var ae, af, bi, bj, h, bk, u, v, bl, bm, ag, bn, ah, bo, ai, bp int32
	var bq, br, bs, bt, aj, bu, bv, bw, bx, by, bz, bA, ak, bB, bC, al int32
	var bD, am, bE, an, w, bF, bG, bH, bI, bJ, bK, ao, bL, bM, ap, c int32
	var E, bN, bO, bP, aq, ar, bQ, F, x, as, at, r, bR, bS, au, bT int32
	var av, G, bU, bV, H, I, bW, i, J, bX, bY, bZ, aw, ax, y, p int32
	var b0, ay, az, b1, aA, b2, aB, aC, b3, aD, aE, aF, b4, b5, j, b6 int32
	var z, aG, b7, b8, aH, b9, aI, ca, aJ, aK, cb, aL, cc, aM, K, d int32
	var aN, L, cd, ce, cf, aO, aP, cg, N, A, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, k int32
	_, _, _, _, _, _, _, _ = a8, bh, bi, bq, bx, bH, b3, b4
	aZ = m.G0
	e = aZ - 48
	m.G0 = e
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(a1+36)))
	if s == 0 {
		goto j
	}
	a2 = m.G0
	l = a2 - 16
	m.G0 = l
	B = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if B == 20213584 {
		goto f
	}
	if B == 20214160 {
		goto f
	}
	a3 = Fn2627(m, B, 20213584)
	a = m.M
	if a3 != 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	a5 = Fn2627(m, a4, 20214160)
	a = m.M
	if a5 != 0 {
		goto f
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	f = -1
c:
	m.G0 = l + 16
	if f < 0 {
		k = 0
		goto b
	}
	if f != 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < U {
		b = l1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = U + 1
	b = l1
k:
	q = *(*int32)(unsafe.Add(a, uint32(l3+12)))
	ba = m.G0
	g = ba - 16
	m.G0 = g
	D = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if D == 20193232 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if bb&536870912 != 0 {
		goto h
	}
	bc = Fn2627(m, D, 20193232)
	a = m.M
	if bc != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	h = 0
d:
	m.G0 = g + 16
	if h == 0 {
		goto x
	}
	bk = m.G0
	u = bk - 16
	m.G0 = u
	v = Fn1653(m, h, u+12)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if bl == 0 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bm, 16900847)
	a = m.M
y:
	m.G0 = u + 16
	if v != -1 {
		goto z
	}
	ag = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(bn+88)))
	if ah == ag {
		ai = ag
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = bo
A:
	if ai != 0 {
		goto a
	}
z:
	if l2&v&4 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l1
	bp = *(*int32)(unsafe.Add(a, _consts[62]))
	bq = Fn4103(m, bp, 16879460, e+32)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(l4)))
	bt = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aj = 1
	bu = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	Fn4157(m, br, bs, bt+aj, bu, bv+aj)
	a = m.M
a:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if aV <= 1073741823 {
		goto C
	}
	k = 0
b:
	m.G0 = e + 48
	return k
j:
	V = Fn4998(m, a0, l1)
	a = m.M
	if V != 0 {
		b = V
		goto k
	}
	k = 0
	goto b
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if a6 != 20225472 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if O != -1 {
		T = O
		goto l
	}
D:
	P = Fn2165(m, l1)
	a = m.M
	if P != -1 {
		T = P
		goto l
	}
	n = Fn4125(m)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	if a7 == Q {
		goto E
	}
	Fn4105(m, n)
	a = m.M
	f = -1
	goto c
l:
	a9 = Fn2442(m, s, l1, T, l+12)
	a = m.M
	f = a9
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	a8 = Fn4103(m, Q, 17037031, l)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		f = -1
		goto c
	}
	C = -1
	S = R + C
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		f = C
		goto c
	}
	Fn2144(m, n)
	a = m.M
	f = C
	goto c
m:
	Fn2144(m, b)
	a = m.M
	k = aY
	goto b
n:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l3+60))))
	if bF&64 == 0 {
		ap = w
		goto o
	}
	if w&9 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	bG = *(*int32)(unsafe.Add(a, _consts[62]))
	bH = Fn4103(m, bG, 17049341, e)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	bK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ao = 1
	bL = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	Fn4157(m, bI, bJ, bK+ao, bL, bM+ao)
	a = m.M
	goto a
x:
	al = 0
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*int32)(unsafe.Add(a, uint32(bD+88)))
	if am == al {
		an = al
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = bE
G:
	if an != 0 {
		goto a
	}
	w = l2
	goto n
h:
	bd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bd != 20225472 {
		goto H
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if W != -1 {
		af = W
		goto p
	}
H:
	X = Fn2165(m, b)
	a = m.M
	if X != -1 {
		af = X
		goto p
	}
	t = 0
	o = Fn4125(m)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	if be == Y {
		goto I
	}
	Fn4105(m, o)
	a = m.M
	h = t
	goto d
p:
	bi = Fn1781(m, q, b, af, g+12)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = bj
	goto d
I:
	Z = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if Z != 20193232 {
		goto J
	}
	ab = 17036955
	ac = Y
K:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	bh = Fn4103(m, ac, ab, g)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		h = t
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		h = t
		goto d
	}
	Fn2144(m, o)
	a = m.M
	h = t
	goto d
J:
	bf = Fn2627(m, Z, 20193232)
	a = m.M
	if bf != 0 {
		goto L
	}
	aa = 17036996
M:
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	ab = aa
	ac = bg
	goto K
L:
	aa = 17036955
	goto M
B:
	if uint32(l2) < 1024 {
		goto N
	}
	if v&1024 != 0 {
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
		bw = *(*int32)(unsafe.Add(a, _consts[62]))
		bx = Fn4103(m, bw, 17049596, e+16)
		a = m.M
		by = *(*int32)(unsafe.Add(a, uint32(l0)))
		bz = *(*int32)(unsafe.Add(a, uint32(l4)))
		bA = *(*int32)(unsafe.Add(a, uint32(l4)+8))
		ak = 1
		bB = *(*int32)(unsafe.Add(a, uint32(l4)+4))
		bC = *(*int32)(unsafe.Add(a, uint32(l4)+12))
		Fn4157(m, by, bz, bA+ak, bB, bC+ak)
		a = m.M
		goto a
	}
N:
	w = v | l2
	goto n
o:
	c = Fn1648(m, ap)
	a = m.M
	if c == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if bN&32 != 0 {
		goto O
	}
	if E == 20193232 {
		goto P
	}
	bO = Fn2627(m, E, 20193232)
	a = m.M
	if bO == 0 {
		goto Q
	}
P:
	bP = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bP, 16792923)
	a = m.M
	F = -1
q:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < F {
		goto R
	}
	if 1073741823 < x {
		goto a
	}
	as = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
F:
	ap = w | 512
	goto o
O:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
S:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
T:
	bQ = Fn1792(m, q, b, c)
	a = m.M
	F = bQ
	goto q
Q:
	Fn4147(m, 16960634, 2799)
	a = m.M
	F = -1
	goto q
R:
	if 1073741823 < x {
		goto r
	}
	at = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto r
	}
	Fn2144(m, c)
	a = m.M
r:
	if l2&4 == 0 {
		goto U
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3+24)))
	if b == 0 {
		goto s
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+84)))
	if bS&33554432 == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
V:
	bT = *(*int32)(unsafe.Add(a, uint32(r+16)))
	av = r + 8
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	if bT <= G {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = G + 1
	bU = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(bU+G<<2))) = b
	H = 0
t:
	if H < 0 {
		goto a
	}
g:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if aS <= 1073741823 {
		goto X
	}
	k = 1
	goto b
U:
	if l2&1 == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bW = m.G0
	i = bW - 16
	m.G0 = i
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if J == 20193232 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(J+84)))
	if bX&536870912 != 0 {
		goto i
	}
	bY = Fn2627(m, J, 20193232)
	a = m.M
	if bY != 0 {
		goto i
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	j = 0
e:
	m.G0 = i + 16
	if j == 0 {
		goto Y
	}
	b6 = m.G0
	z = b6 - 16
	m.G0 = z
	aG = Fn1653(m, j, z+12)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if b7 == 0 {
		goto Z
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, b8, 16900847)
	a = m.M
Z:
	m.G0 = z + 16
	if aG != -1 {
		K = aG
		goto u
	}
	aH = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*int32)(unsafe.Add(a, uint32(b9+88)))
	if aI == aH {
		aJ = aH
		goto aa
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	aJ = ca
aa:
	if aJ != 0 {
		goto a
	}
	K = -1
u:
	d = Fn1648(m, K|l2)
	a = m.M
	if d == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	L = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if cd&32 != 0 {
		goto ab
	}
	if L == 20193232 {
		goto ac
	}
	ce = Fn2627(m, L, 20193232)
	a = m.M
	if ce == 0 {
		goto ad
	}
ac:
	cf = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, cf, 16792923)
	a = m.M
	N = -1
v:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < N {
		goto ae
	}
	if 1073741823 < A {
		goto a
	}
	aQ = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
s:
	Fn4147(m, 16960581, 569)
	a = m.M
	H = -1
	goto t
W:
	bV = Fn1566(m, r, b)
	a = m.M
	H = bV
	goto t
Y:
	aK = 0
	cb = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = *(*int32)(unsafe.Add(a, uint32(cb+88)))
	if aL == aK {
		aM = aK
		goto af
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = cc
af:
	if aM != 0 {
		goto a
	}
	K = 0
	goto u
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bZ != 20225472 {
		goto ag
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aw != -1 {
		aF = aw
		goto w
	}
ag:
	ax = Fn2165(m, b)
	a = m.M
	if ax != -1 {
		aF = ax
		goto w
	}
	y = 0
	p = Fn4125(m)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	if b0 == ay {
		goto ah
	}
	Fn4105(m, p)
	a = m.M
	j = y
	goto e
w:
	b4 = Fn1781(m, I, b, aF, i+12)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = b5
	goto e
ah:
	az = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if az != 20193232 {
		goto ai
	}
	aB = 17036955
	aC = ay
aj:
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	b3 = Fn4103(m, aC, aB, i)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		j = y
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		j = y
		goto e
	}
	Fn2144(m, p)
	a = m.M
	j = y
	goto e
ai:
	b1 = Fn2627(m, az, 20193232)
	a = m.M
	if b1 != 0 {
		goto ak
	}
	aA = 17036996
al:
	b2 = *(*int32)(unsafe.Add(a, _consts[4]))
	aB = aA
	aC = b2
	goto aj
ak:
	aA = 17036955
	goto al
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aO + 1
am:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
an:
	cg = Fn1792(m, aN, b, d)
	a = m.M
	N = cg
	goto v
ad:
	Fn4147(m, 16960634, 2799)
	a = m.M
	N = -1
	goto v
ae:
	if 1073741823 < A {
		goto g
	}
	aR = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
	goto g
X:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = 1
	if aT == 0 {
		aY = aU
		goto m
	}
	k = aU
	goto b
C:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	aX = 0
	if aW != 0 {
		k = aX
		goto b
	}
	aY = aX
	goto m
}
func Fn4972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, aT, b, D, aU, e, l, E, aV, n, F, aW, aX, aY, aZ, a0 int32
	var p, a1, a2, G, a3, a4, i, H, I, J, K, L, N, q, O, a5 int32
	var P, a6, Q, a7, r, a8, a9, R, S, f, T, ba, bb, U, bc, bd int32
	var be, bf, bg, V, W, X, Y, s, Z, bh, aa, bi, bj, t, bk, ab int32
	var bl, o, u, bm, ac, ad, ae, bn, bo, bp, bq, br, j, af, ag, ah int32
	var ai, aj, ak, v, al, bs, am, bt, an, bu, w, bv, bw, ao, ap, g int32
	var aq, bx, by, ar, bz, bA, bB, bC, bD, as, at, au, av, x, aw, bE int32
	var ax, bF, bG, y, bH, ay, bI, bJ, bK, bL, k, az, aA, aB, aC, aD int32
	var aE, z, aF, bM, aG, bN, aH, bO, A, bP, bQ, aI, aJ, h, aK, bR int32
	var bS, aL, bT, bU, bV, bW, bX, aM, aN, aO, aP, B, aQ, bY, aR, bZ int32
	var b0, C, b1, aS, b2, b3, b4, b5, c int32
	var b6, b7, b8, b9, ca, cb int64
	_, _ = aZ, a3
	d = 0
	aT = m.G0
	b = aT - 64
	m.G0 = b
	D = 16886299
	aU = m.G0
	e = aU - 112
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(l+788)))
	if uint32(E) <= uint32(e) {
		p = d
		goto f
	}
	if uint32(e) < uint32(E+-16384) {
		p = d
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if uint32(e) < uint32(aV) {
		goto p
	}
	n = l + 44
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	aW = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	aX = base.I32_div_s(aW-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aX
	aY = *(*int32)(unsafe.Add(a, _consts[63]))
	aZ = Fn4108(m, l, aY, 16857192, e+16)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a0 + -1
q:
	p = base.B2i32(F == 0)
f:
	m.G0 = e + 112
	if p != 0 {
		c = d
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch a4 + -1 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
b:
	c = 1
a:
	m.G0 = b + 64
	return c
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(l+784)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	a2 = base.I32_div_s(a1-e, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	G = e + 32
	a3 = Fn12657(m, G, 80, 16857148, e)
	a = m.M
	Fn4734(m, 16893317, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	az = 16
	aA = *(*int32)(unsafe.Add(a, uint32(l1+az)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	aE = 16966298
	z = 0
	aF = *(*int32)(unsafe.Add(a, uint32(k+az)))
	if aF&64 == z {
		A = z
		goto g
	}
	bM = Fn12685(m, aE)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bM != aG {
		A = z
		goto g
	}
	if aF&32 == 0 {
		goto u
	}
	aH = k + 20
v:
	bO = Fn12675(m, aH, aE, aG)
	a = m.M
	A = base.B2i32(bO == 0)
g:
	if A == 0 {
		goto w
	}
	bP = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4116(m, bP, 16966257)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = 1
	Fn4157(m, bQ, aA, aC+aI, aB, aD+aI)
	a = m.M
	c = d
	goto a
t:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	af = 16
	ag = *(*int32)(unsafe.Add(a, uint32(l1+af)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ak = 16966298
	v = 0
	al = *(*int32)(unsafe.Add(a, uint32(j+af)))
	if al&64 == v {
		w = v
		goto h
	}
	bs = Fn12685(m, ak)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bs != am {
		w = v
		goto h
	}
	if al&32 == 0 {
		goto x
	}
	an = j + 20
y:
	bu = Fn12675(m, an, ak, am)
	a = m.M
	w = base.B2i32(bu == 0)
h:
	if w == 0 {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4116(m, bv, 16966257)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = 1
	Fn4157(m, bw, ag, ai+ao, ah, aj+ao)
	a = m.M
	c = d
	goto a
r:
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = 16
	I = *(*int32)(unsafe.Add(a, uint32(l1+H)))
	J = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	K = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	L = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	N = 16966298
	q = 0
	O = *(*int32)(unsafe.Add(a, uint32(i+H)))
	if O&64 == q {
		r = q
		goto i
	}
	a5 = Fn12685(m, N)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a5 != P {
		r = q
		goto i
	}
	if O&32 == 0 {
		goto A
	}
	Q = i + 20
B:
	a7 = Fn12675(m, Q, N, P)
	a = m.M
	r = base.B2i32(a7 == 0)
i:
	if r != 0 {
		a8 = *(*int32)(unsafe.Add(a, _consts[62]))
		Fn4116(m, a8, 16966257)
		a = m.M
		a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
		R = 1
		Fn4157(m, a9, I, K+R, J, L+R)
		a = m.M
		c = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(S+36)))
	if f == 0 {
		ab = S
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if T == 20213584 {
		goto D
	}
	ba = Fn2627(m, T, 20213584)
	a = m.M
	if ba == 0 {
		goto E
	}
D:
	bb = Fn2470(m, f, i)
	a = m.M
	t = bb
j:
	if t < 0 {
		c = d
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = bk
C:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	bl = Fn4969(m, l0, i, 1026, ab, b)
	a = m.M
	if bl == 0 {
		c = d
		goto a
	}
	o = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if u == o {
		ad = o
		goto F
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if bm == 28 {
		goto G
	}
	ac = 16944602
H:
	ad = ac
F:
	ae = l1 + 4
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	bo = Fn5004(m, l0, u, bn, l1, ad)
	a = m.M
	if bo == 0 {
		c = o
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(ae)))
	br = Fn5004(m, l0, bp, bq, l1+1, 16795067)
	a = m.M
	if br != 0 {
		goto b
	}
	c = o
	goto a
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+28)))
	Q = a6
	goto B
E:
	U = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if U == 20214160 {
		goto I
	}
	bc = Fn2627(m, U, 20214160)
	a = m.M
	if bc == 0 {
		goto k
	}
I:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if bd != 1 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if be != 20214160 {
		goto c
	}
	bf = Fn4225(m, f)
	a = m.M
	if bf != 0 {
		goto c
	}
	bg = Fn4225(m, i)
	a = m.M
	if bg == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, _consts[13]))
	W = *(*int32)(unsafe.Add(a, uint32(V+3836)))
	X = W + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	s = f + -8
	*(*int32)(unsafe.Add(a, uint32(Y))) = s
	Z = f + -4
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | bh&3
	aa = V + 3824
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bi + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = s
c:
	bj = Fn2470(m, f, i)
	a = m.M
	t = bj
	goto j
k:
	Fn4147(m, 16960608, 3121)
	a = m.M
	t = -1
	goto j
G:
	ac = 16791025
	goto H
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(ap+36)))
	if g == 0 {
		ay = ap
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aq == 20213584 {
		goto K
	}
	bx = Fn2627(m, aq, 20213584)
	a = m.M
	if bx == 0 {
		goto L
	}
K:
	by = Fn2470(m, g, j)
	a = m.M
	y = by
l:
	if y < 0 {
		c = d
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ay = bH
J:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b9
	bI = Fn4969(m, l0, j, 1026, ay, b+16)
	a = m.M
	if bI == 0 {
		c = d
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	bK = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bL = Fn5004(m, l0, bJ, bK, l1, 16795141)
	a = m.M
	if bL != 0 {
		goto b
	}
	c = d
	goto a
x:
	bt = *(*int32)(unsafe.Add(a, uint32(j+28)))
	an = bt
	goto y
L:
	ar = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ar == 20214160 {
		goto M
	}
	bz = Fn2627(m, ar, 20214160)
	a = m.M
	if bz == 0 {
		goto m
	}
M:
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if bA != 1 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bB != 20214160 {
		goto d
	}
	bC = Fn4225(m, g)
	a = m.M
	if bC != 0 {
		goto d
	}
	bD = Fn4225(m, j)
	a = m.M
	if bD == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, _consts[13]))
	at = *(*int32)(unsafe.Add(a, uint32(as+3836)))
	au = at + 4
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	x = g + -8
	*(*int32)(unsafe.Add(a, uint32(av))) = x
	aw = g + -4
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av | bE&3
	ax = as + 3824
	bF = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bF + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	*(*int32)(unsafe.Add(a, uint32(au))) = x
d:
	bG = Fn2470(m, g, j)
	a = m.M
	y = bG
	goto l
m:
	Fn4147(m, 16960608, 3121)
	a = m.M
	y = -1
	goto l
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(aJ+36)))
	if h == 0 {
		aS = aJ
		goto N
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aK == 20213584 {
		goto O
	}
	bR = Fn2627(m, aK, 20213584)
	a = m.M
	if bR == 0 {
		goto P
	}
O:
	bS = Fn2470(m, h, k)
	a = m.M
	C = bS
n:
	if C < 0 {
		c = d
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aS = b1
N:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cb
	b2 = Fn4969(m, l0, k, 1026, aS, b+32)
	a = m.M
	if b2 == 0 {
		c = d
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b5 = Fn5004(m, l0, b3, b4, l1, 16795164)
	a = m.M
	if b5 == 0 {
		c = d
		goto a
	}
	goto b
u:
	bN = *(*int32)(unsafe.Add(a, uint32(k+28)))
	aH = bN
	goto v
P:
	aL = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aL == 20214160 {
		goto Q
	}
	bT = Fn2627(m, aL, 20214160)
	a = m.M
	if bT == 0 {
		goto o
	}
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if bU != 1 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bV != 20214160 {
		goto e
	}
	bW = Fn4225(m, h)
	a = m.M
	if bW != 0 {
		goto e
	}
	bX = Fn4225(m, k)
	a = m.M
	if bX == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, _consts[13]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+3836)))
	aO = aN + 4
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	B = h + -8
	*(*int32)(unsafe.Add(a, uint32(aP))) = B
	aQ = h + -4
	bY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP | bY&3
	aR = aM + 3824
	bZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	*(*int32)(unsafe.Add(a, uint32(aO))) = B
e:
	b0 = Fn2470(m, h, k)
	a = m.M
	C = b0
	goto n
o:
	Fn4147(m, 16960608, 3121)
	a = m.M
	C = -1
	goto n
}
func Fn5302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	B = Fn4244(m, l1, l2, g, l3, 20431228, g, 2, g, g, e+40)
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
	if H == 20198044 {
		goto e
	}
	aj = Fn2627(m, H, 20198044)
	a = m.M
	if aj != 0 {
		goto e
	}
	ak = Fn4136(m)
	a = m.M
	I = 0
p:
	h = 0
	f = I
	w = 1
	n = G
f:
	ar = *(*int32)(unsafe.Add(a, uint32(f+4)))
	b = Fn5298(m, ar)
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
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aO, 16892726)
	a = m.M
	c = aN
	goto a
g:
	J = 4
	u = *(*int32)(unsafe.Add(a, uint32(r+J)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	if K == 20198044 {
		goto h
	}
	am = Fn2627(m, K, 20198044)
	a = m.M
	if am != 0 {
		goto h
	}
	an = Fn4136(m)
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
	ae = Fn1653(m, C, k+12)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if af == 0 {
		l = ae
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ag, 16791302)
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
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 2127
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 2128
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
	i = Fn8094(m, O, n, 17002206, 56)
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
		p = 16892430
		goto b
	default:
	case 2:
		goto G
	case 3:
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16799680
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	aK = Fn4103(m, aJ, 16859088, e)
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
	Fn2144(m, b)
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
	Fn2144(m, b)
	a = m.M
i:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aH, 16799633)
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
	Fn2144(m, b)
	a = m.M
j:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aF, 16878069)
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
	aw = Fn516(m, av, d+36, Q)
	a = m.M
	if aw == -1 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+44))
	j = Fn8098(m, b+8, ax, ay)
	a = m.M
	Fn515(m, d+36)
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
		o = 16892430
		goto c
	default:
	case 2:
		goto N
	case 3:
		goto O
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16798153
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	aB = Fn4103(m, aA, 16859088, d)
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
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 16798153
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	aD = Fn4103(m, aC, 16855065, d+16)
	a = m.M
	goto k
L:
	x = 16899531
	goto M
O:
	o = 16914299
	goto c
N:
	o = 16962193
	goto c
b:
	aL = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 16799680
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	aM = Fn4103(m, aL, 16855065, e+16)
	a = m.M
	goto I
E:
	z = 16899531
	goto F
H:
	p = 16914299
	goto b
G:
	p = 16962193
	goto b
}
func Fn5644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4244(m, l1, l2, u, l3, 20440340, L, L, u, u, i+16)
	a = m.M
	if n == u {
		f = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	D = 0
	N = 16798100
	ac = 16987762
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
	T = 16987762
	au = P
r:
	y = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if y != 0 {
		goto s
	}
	aH = 16798100
t:
	bz = *(*int32)(unsafe.Add(a, uint32(n+16)))
	q = T
	r = v
	s = E
	h = bz
	t = aH
b:
	A = Fn2362(m, 128)
	a = m.M
	if A != 0 {
		goto u
	}
	bA = Fn4137(m)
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
	q = 16987762
	r = a6
	s = ab
	h = 0
	t = 16798100
	goto b
o:
	af = 0
	O = Fn2163(m, ae)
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
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	if w != 20198636 {
		goto x
	}
	ah = 16920033
y:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(j))) = 16846567
	bd = Fn4103(m, ba, 16847981, j)
	a = m.M
	m.G0 = j + 16
	f = 0
	goto a
w:
	d = Fn3114(m, w, i+12)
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
	Fn4116(m, bk, 16867040)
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
	bo = *(*int32)(unsafe.Add(a, _consts[4]))
	if y != 20198636 {
		goto G
	}
	av = 16920033
H:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 17042723
	*(*int32)(unsafe.Add(a, uint32(k))) = 16846567
	br = Fn4103(m, bo, 16847981, k)
	a = m.M
	m.G0 = k + 16
	f = 0
	goto a
F:
	e = Fn3114(m, y, i+12)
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
	Fn4116(m, by, 16867040)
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
	Fn515(m, Y)
	a = m.M
O:
	aT = 0
	bE = Fn516(m, r, Y, 8)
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
	bG = Fn2368(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV))) = bG
	aW = Fn2368(m, t)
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
	bJ = Fn1132(m, bI)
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
	Fn2144(m, b)
	a = m.M
	f = a3
	goto a
u:
	aI = 0
	base.MemoryFill(m, A, aI, int32(128))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bB = *(*int32)(unsafe.Add(a, uint32(aJ+64)))
	g = Fn4220(m, bB)
	a = m.M
	if g == aI {
		goto k
	}
	aK = 8
	*(*int32)(unsafe.Add(a, uint32(g+24))) = aK
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(g+aK))) = aL
	aM = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aM
	if aM == aL {
		goto S
	}
	Fn4215(m, g)
	a = m.M
	B = g
T:
	bC = *(*int32)(unsafe.Add(a, uint32(aJ+60)))
	c = Fn4220(m, bC)
	a = m.M
	if c != 0 {
		goto U
	}
	Fn2365(m, A)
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
	Fn2144(m, B)
	a = m.M
	b = 0
	goto g
k:
	Fn2365(m, A)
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
	Fn2144(m, g)
	a = m.M
l:
	aP = Fn4137(m)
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
	Fn4215(m, c)
	a = m.M
	X = c
	goto i
Q:
	if h == 0 {
		goto V
	}
	if h != 20198636 {
		goto W
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+124))) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b+152))) = s
	bK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aa = Fn5643(m, bK, b)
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
	aX = Fn571(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+124))) = aX
	if aX == 0 {
		goto h
	}
	goto m
	goto m
}
func Fn5941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aD = Fn4245(m, 16788573, l2, I, I)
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
	K = Fn570(m, x)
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
	L = Fn570(m, w)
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
	Fn2144(m, b)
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
	Fn4116(m, aJ, 16835601)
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
	Fn2144(m, b)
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
	Fn2144(m, d)
	a = m.M
	c = t
	goto a
q:
	if h < 17 {
		goto r
	}
	Q = Fn2362(m, h<<3)
	a = m.M
	if Q != 0 {
		g = Q
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = Fn1132(m, aK)
	a = m.M
	Fn2365(m, 0)
	a = m.M
	goto e
b:
	if g == k {
		goto e
	}
	Fn2365(m, g)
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
	Fn2144(m, b)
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
	Fn2144(m, d)
	a = m.M
i:
	a6 = 0
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	C = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64])))
	if C == a6 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64]))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[65]))) = a8 + -1
	l = C
p:
	Fn2197(m, l)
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
	if U != 20182860 {
		goto v
	}
	ba = *(*float64)(unsafe.Add(a, uint32(e+8)))
	u = ba
j:
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	ac = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ac != 20182860 {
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
	az = Fn5942(m, h, g, G, al)
	a = m.M
	if g == k {
		H = az
		goto g
	}
	Fn2365(m, g)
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
	if U != 20189268 {
		goto z
	}
	aM = m.G0
	p = aM - 16
	m.G0 = p
	if e != 0 {
		goto A
	}
	Fn4147(m, 16960771, 3573)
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
	ax = Fn1341(m, e)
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
		aP = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, aP, 16951298)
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
	bb = Fn1695(m, e, p+8)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if !(aA < 1025) {
		aR = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, aR, 16802109)
		a = m.M
		i = float64(-1)
		goto c
	}
	bc = Fn12583(m, bb, base.I32_wrap_i64(aA))
	a = m.M
	i = bc
	goto c
w:
	if ac != 20189268 {
		goto E
	}
	aW = m.G0
	q = aW - 16
	m.G0 = q
	if f != 0 {
		goto F
	}
	Fn4147(m, 16960771, 3573)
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
	ay = Fn1341(m, f)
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
		aZ = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, aZ, 16951298)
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
	be = Fn1695(m, f, q+8)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if !(aB < 1025) {
		a1 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, a1, 16802109)
		a = m.M
		j = float64(-1)
		goto d
	}
	bf = Fn12583(m, be, base.I32_wrap_i64(aB))
	a = m.M
	j = bf
	goto d
x:
	G = F
	goto y
s:
	s = Fn2372(m, 16)
	a = m.M
	if s == 0 {
		a9 = Fn4137(m)
		a = m.M
		as = a9
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 20182860
	ar = *(*int32)(unsafe.Add(a, _consts[66]))
	if 1073741823 < ar {
		l = s
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = ar + 1
	l = s
	goto p
}
func Fn6212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, f, aP, aQ, G, aR, H, aS, I, J, K, L, N, aT, aU, p int32
	var aV, O, d, P, aW, aX, aY, Q, R, aZ, q, S, T, U, A, a0 int32
	var b, r, a1, a2, a3, c, V, a4, a5, B, s, a6, W, t, X, Y int32
	var a7, a8, a9, Z, g, aa, ab, ac, ba, bb, l, ad, ae, af, bc, C int32
	var ag, e, n, ah, ai, h, aj, ak, al, am, bd, an, ao, i, be, ap int32
	var aq, bf, bg, bh, D, u, bi, ar, v, as, at, bj, bk, bl, au, av int32
	var aw, ax, bm, ay, bn, az, bo, bp, aA, E, bq, j, aB, br, bs, k int32
	var bt, w, aC, bu, bv, bw, bx, x, F, aD, aE, o, aF, aG, aH, by int32
	var aI, y, aJ, aK, bz, bA, aL, z, aM, aN int32
	_, _ = bd, bx
	aO = m.G0
	f = aO - 32
	m.G0 = f
	aP = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	if aQ == 0 {
		goto a
	}
	G = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(aR+88)))
	if H == G {
		I = G
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aS
v:
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if J == 0 {
		goto k
	}
	K = l0 + 40
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto k
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	aT = Fn6206(m, l0, J, L)
	a = m.M
	if aT < N {
		goto a
	}
k:
	aU = m.G0
	p = aU - 16
	m.G0 = p
	if l1 != 0 {
		goto w
	}
	d = 20198636
x:
	P = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if P == 0 {
		q = d
		goto f
	}
	aW = Fn1799(m, P, d, p+12)
	a = m.M
	if aW != 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aY = Fn1807(m, aX, d, d)
	a = m.M
	if aY == 0 {
		q = d
		goto f
	}
y:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aZ
f:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	S = 17037769
	T = 16
	U = f + T
	A = 0
	a0 = m.G0
	b = a0 - T
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	r = Fn4648(m, S, A)
	a = m.M
	if r < A {
		c = A
		goto g
	}
	if r != 0 {
		goto z
	}
	c = 20198636
g:
	m.G0 = b + 16
	V = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto A
	}
	if V == 0 {
		goto m
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a5 == a4 {
		goto m
	}
	B = 0
	s = 20453936
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	W = a6 + B
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	if Y != 0 {
		goto h
	}
	Fn2144(m, t)
	a = m.M
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s+-28)))
	m.T0[a8].(func(*base.Module, int32, int32))(m, a7, 0)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a9 != 0 {
		B = B + 4
		s = s + 32
		goto B
	}
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z+132))) = 2863
a:
	m.G0 = f + 32
	return
w:
	aV = Fn12685(m, l1)
	a = m.M
	O = Fn3123(m, l1, aV, 16798100)
	a = m.M
	if O != 0 {
		d = O
		goto x
	}
	q = 0
	goto f
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	if r == 1 {
		a2 = Fn4649(m, b+8, b+4)
		a = m.M
		c = a2
		goto g
	}
	a3 = Fn4650(m, b+8, b+4, 0, r)
	a = m.M
	c = a3
	goto g
A:
	g = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if g != 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
D:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	l = Fn860(m, bb, g, c, ba)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto n
	}
	Fn2144(m, g)
	a = m.M
n:
	if l != 0 {
		goto b
	}
	af = 613
	bc = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = Fn4110(m, C)
	a = m.M
	e = Fn1776(m)
	a = m.M
	if e == bc {
		goto c
	}
	n = Fn925(m, 16961100, 16794297, af)
	a = m.M
	if n != 0 {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	Fn4131(m, ag)
	a = m.M
F:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+520)))
	switch be {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto o
	}
	Fn2144(m, c)
	a = m.M
o:
	if l != 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bf == 0 {
		goto p
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[67]))
	if bh == bg {
		goto p
	}
	D = 0
	u = 20453936
L:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ar = bi + D
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	if v == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto i
	}
	Fn2144(m, v)
	a = m.M
i:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(u+-28)))
	m.T0[bk].(func(*base.Module, int32, int32))(m, bj, 0)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if bl != 0 {
		D = D + 4
		u = u + 32
		goto L
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if au == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(au+132))) = 2863
M:
	goto a
E:
	h = Fn1402(m, C, n, e, 0)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto q
	}
	Fn2144(m, e)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto r
	}
	Fn2144(m, n)
	a = m.M
r:
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h+20))) = af
	Fn4100(m, C, ag)
	a = m.M
	bd = Fn5136(m, h)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto s
	}
	Fn2144(m, h)
	a = m.M
s:
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(i+520))) = 2
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(i+304))) = 36
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(i+520))) = 2
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(i+304))) = 44
	goto b
K:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto t
	}
	Fn2144(m, l)
	a = m.M
t:
	ax = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(bm+88)))
	if ay == ax {
		az = ax
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = bn
N:
	if az == 0 {
		goto a
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = bp + 88
	E = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bo
	*(*int32)(unsafe.Add(a, uint32(f))) = 16794297
	bq = m.G0
	j = bq - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	aB = j + 12
	Fn2994(m, aB)
	a = m.M
	br = Fn3065(m, aB, 16911619, f)
	a = m.M
	if -1 < br {
		goto O
	}
	Fn2998(m, j+12)
	a = m.M
	k = 0
P:
	m.G0 = j + 48
	if k == 0 {
		goto Q
	}
	bt = m.G0
	w = bt - 16
	m.G0 = w
	aC = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if bu&64 != 0 {
		goto R
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	bx = Fn4103(m, bw, 17046154, w)
	a = m.M
	o = -1
d:
	m.G0 = w + 16
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto u
	}
	Fn2144(m, k)
	a = m.M
u:
	if -1 < o {
		goto e
	}
Q:
	aH = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = by + 88
	y = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	if y == aH {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto e
	}
	Fn2144(m, y)
	a = m.M
e:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = bA + 88
	z = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = E
	if z == bz {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto j
	}
	Fn2144(m, z)
	a = m.M
j:
	goto a
O:
	bs = Fn3011(m, j+12)
	a = m.M
	k = bs
	goto P
R:
	x = Fn1146(m, E, k)
	a = m.M
	if x == 0 {
		o = -1
		goto d
	}
	F = 0
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		o = F
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		o = F
		goto d
	}
	Fn2144(m, x)
	a = m.M
	o = F
	goto d
}
func Fn6225(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, f, aP, aQ, G, aR, H, aS, I, J, K, L, N, aT, aU, p int32
	var aV, O, d, P, aW, aX, aY, Q, R, aZ, q, S, T, U, A, a0 int32
	var b, r, a1, a2, a3, c, V, a4, a5, B, s, a6, W, t, X, Y int32
	var a7, a8, a9, Z, g, aa, ab, ac, ba, bb, l, ad, ae, af, bc, C int32
	var ag, e, n, ah, ai, h, aj, ak, al, am, bd, an, ao, i, be, ap int32
	var aq, bf, bg, bh, D, u, bi, ar, v, as, at, bj, bk, bl, au, av int32
	var aw, ax, bm, ay, bn, az, bo, bp, aA, E, bq, j, aB, br, bs, k int32
	var bt, w, aC, bu, bv, bw, bx, x, F, aD, aE, o, aF, aG, aH, by int32
	var aI, y, aJ, aK, bz, bA, aL, z, aM, aN int32
	_, _ = bd, bx
	aO = m.G0
	f = aO - 32
	m.G0 = f
	aP = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	if aQ == 0 {
		goto a
	}
	G = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(aR+88)))
	if H == G {
		I = G
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aS
v:
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if J == 0 {
		goto k
	}
	K = l0 + 40
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto k
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	aT = Fn6206(m, l0, J, L)
	a = m.M
	if aT < N {
		goto a
	}
k:
	aU = m.G0
	p = aU - 16
	m.G0 = p
	if l1 != 0 {
		goto w
	}
	d = 20198636
x:
	P = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if P == 0 {
		q = d
		goto f
	}
	aW = Fn1799(m, P, d, p+12)
	a = m.M
	if aW != 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aY = Fn1807(m, aX, d, d)
	a = m.M
	if aY == 0 {
		q = d
		goto f
	}
y:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aZ
f:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	S = 17037769
	T = 16
	U = f + T
	A = 0
	a0 = m.G0
	b = a0 - T
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	r = Fn4648(m, S, A)
	a = m.M
	if r < A {
		c = A
		goto g
	}
	if r != 0 {
		goto z
	}
	c = 20198636
g:
	m.G0 = b + 16
	V = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto A
	}
	if V == 0 {
		goto m
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a5 == a4 {
		goto m
	}
	B = 0
	s = 20453936
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	W = a6 + B
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	if Y != 0 {
		goto h
	}
	Fn2144(m, t)
	a = m.M
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s+-28)))
	m.T0[a8].(func(*base.Module, int32, int32))(m, a7, 0)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a9 != 0 {
		B = B + 4
		s = s + 32
		goto B
	}
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z+132))) = 2863
a:
	m.G0 = f + 32
	return
w:
	aV = Fn12685(m, l1)
	a = m.M
	O = Fn3123(m, l1, aV, 16798100)
	a = m.M
	if O != 0 {
		d = O
		goto x
	}
	q = 0
	goto f
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	if r == 1 {
		a2 = Fn4649(m, b+8, b+4)
		a = m.M
		c = a2
		goto g
	}
	a3 = Fn4650(m, b+8, b+4, 0, r)
	a = m.M
	c = a3
	goto g
A:
	g = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if g != 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
D:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	l = Fn860(m, bb, g, c, ba)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto n
	}
	Fn2144(m, g)
	a = m.M
n:
	if l != 0 {
		goto b
	}
	af = 786
	bc = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = Fn4110(m, C)
	a = m.M
	e = Fn1776(m)
	a = m.M
	if e == bc {
		goto c
	}
	n = Fn925(m, 16961100, 16894193, af)
	a = m.M
	if n != 0 {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	Fn4131(m, ag)
	a = m.M
F:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+520)))
	switch be {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto o
	}
	Fn2144(m, c)
	a = m.M
o:
	if l != 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bf == 0 {
		goto p
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[67]))
	if bh == bg {
		goto p
	}
	D = 0
	u = 20453936
L:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ar = bi + D
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	if v == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto i
	}
	Fn2144(m, v)
	a = m.M
i:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(u+-28)))
	m.T0[bk].(func(*base.Module, int32, int32))(m, bj, 0)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if bl != 0 {
		D = D + 4
		u = u + 32
		goto L
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if au == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(au+132))) = 2863
M:
	goto a
E:
	h = Fn1402(m, C, n, e, 0)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto q
	}
	Fn2144(m, e)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto r
	}
	Fn2144(m, n)
	a = m.M
r:
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h+20))) = af
	Fn4100(m, C, ag)
	a = m.M
	bd = Fn5136(m, h)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto s
	}
	Fn2144(m, h)
	a = m.M
s:
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(i+520))) = 2
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(i+304))) = 36
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(i+520))) = 2
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(i+304))) = 44
	goto b
K:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto t
	}
	Fn2144(m, l)
	a = m.M
t:
	ax = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(bm+88)))
	if ay == ax {
		az = ax
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = bn
N:
	if az == 0 {
		goto a
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = bp + 88
	E = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bo
	*(*int32)(unsafe.Add(a, uint32(f))) = 16894193
	bq = m.G0
	j = bq - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	aB = j + 12
	Fn2994(m, aB)
	a = m.M
	br = Fn3065(m, aB, 16911619, f)
	a = m.M
	if -1 < br {
		goto O
	}
	Fn2998(m, j+12)
	a = m.M
	k = 0
P:
	m.G0 = j + 48
	if k == 0 {
		goto Q
	}
	bt = m.G0
	w = bt - 16
	m.G0 = w
	aC = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if bu&64 != 0 {
		goto R
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	bx = Fn4103(m, bw, 17046154, w)
	a = m.M
	o = -1
d:
	m.G0 = w + 16
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto u
	}
	Fn2144(m, k)
	a = m.M
u:
	if -1 < o {
		goto e
	}
Q:
	aH = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = by + 88
	y = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	if y == aH {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto e
	}
	Fn2144(m, y)
	a = m.M
e:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = bA + 88
	z = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = E
	if z == bz {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto j
	}
	Fn2144(m, z)
	a = m.M
j:
	goto a
O:
	bs = Fn3011(m, j+12)
	a = m.M
	k = bs
	goto P
R:
	x = Fn1146(m, E, k)
	a = m.M
	if x == 0 {
		o = -1
		goto d
	}
	F = 0
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		o = F
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		o = F
		goto d
	}
	Fn2144(m, x)
	a = m.M
	o = F
	goto d
}
func Fn6227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aI, D, d, aJ, aK, E, aL, F, aM, G, H, I, J, K, aN, L int32
	var N, O, x, aO, b, o, aP, aQ, aR, c, P, aS, aT, y, p, aU int32
	var Q, q, R, S, aV, aW, aX, T, f, U, V, W, aY, aZ, k, X int32
	var Y, Z, a0, z, aa, e, l, ab, ac, g, ad, ae, af, ag, a1, ah int32
	var ai, h, a2, aj, ak, a3, a4, a5, A, r, a6, al, s, am, an, a7 int32
	var a8, a9, ao, ap, aq, ar, ba, as, bb, at, bc, bd, au, B, be, i int32
	var av, bf, bg, j, bh, t, aw, bi, bj, bk, bl, u, C, ax, ay, n int32
	var az, aA, aB, bm, aC, v, aD, aE, bn, bo, aF, w, aG, aH int32
	_, _ = a1, bl
	aI = m.G0
	D = 32
	d = aI - D
	m.G0 = d
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+D)))
	if aK == 0 {
		goto a
	}
	E = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if F == E {
		G = E
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = aM
t:
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if H == 0 {
		goto j
	}
	I = l0 + 40
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 0 {
		goto j
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = K
	aN = Fn6206(m, l0, H, J)
	a = m.M
	if aN < K {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2865
	L = 17040605
	N = 16
	O = d + N
	x = 0
	aO = m.G0
	b = aO - N
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	o = Fn4648(m, L, x)
	a = m.M
	if o < x {
		c = x
		goto f
	}
	if o != 0 {
		goto u
	}
	c = 20198636
f:
	m.G0 = b + 16
	P = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto v
	}
	if P == 0 {
		goto k
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[67]))
	if aT == aS {
		goto k
	}
	y = 0
	p = 20453936
w:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	Q = aU + y
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
g:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(p+-28)))
	m.T0[aW].(func(*base.Module, int32, int32))(m, aV, 0)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if aX != 0 {
		y = y + 4
		p = p + 32
		goto w
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if T == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T+132))) = 2863
a:
	m.G0 = d + 32
	return
u:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	if o == 1 {
		aQ = Fn4649(m, b+8, b+4)
		a = m.M
		c = aQ
		goto f
	}
	aR = Fn4650(m, b+8, b+4, 0, o)
	a = m.M
	c = aR
	goto f
v:
	f = *(*int32)(unsafe.Add(a, uint32(P+32)))
	if f != 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
y:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn860(m, aZ, f, c, aY)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if k != 0 {
		goto b
	}
	Z = 790
	a0 = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = Fn4110(m, z)
	a = m.M
	e = Fn1776(m)
	a = m.M
	if e == a0 {
		goto c
	}
	l = Fn925(m, 16961100, 16793272, Z)
	a = m.M
	if l != 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	Fn4131(m, aa)
	a = m.M
A:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h+520)))
	switch a2 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto m
	}
	Fn2144(m, c)
	a = m.M
m:
	if k != 0 {
		goto F
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if a3 == 0 {
		goto n
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a5 == a4 {
		goto n
	}
	A = 0
	r = 20453936
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	al = a6 + A
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	if s == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(r+-28)))
	m.T0[a8].(func(*base.Module, int32, int32))(m, a7, 0)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a9 != 0 {
		A = A + 4
		r = r + 32
		goto G
	}
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ao == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ao+132))) = 2863
H:
	goto a
z:
	g = Fn1402(m, z, l, e, 0)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto p
	}
	Fn2144(m, l)
	a = m.M
p:
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+20))) = Z
	Fn4100(m, z, aa)
	a = m.M
	a1 = Fn5136(m, g)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto q
	}
	Fn2144(m, g)
	a = m.M
q:
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(h+520))) = 2
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(h+304))) = 36
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(h+520))) = 2
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(h+304))) = 44
	goto b
F:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto r
	}
	Fn2144(m, k)
	a = m.M
r:
	ar = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if as == ar {
		at = ar
		goto I
	}
	bb = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bb
I:
	if at == 0 {
		goto a
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	au = bd + 88
	B = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bc
	*(*int32)(unsafe.Add(a, uint32(d))) = 16793272
	be = m.G0
	i = be - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	av = i + 12
	Fn2994(m, av)
	a = m.M
	bf = Fn3065(m, av, 16911619, d)
	a = m.M
	if -1 < bf {
		goto J
	}
	Fn2998(m, i+12)
	a = m.M
	j = 0
K:
	m.G0 = i + 48
	if j == 0 {
		goto L
	}
	bh = m.G0
	t = bh - 16
	m.G0 = t
	aw = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if bi&64 != 0 {
		goto M
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	bk = *(*int32)(unsafe.Add(a, _consts[4]))
	bl = Fn4103(m, bk, 17046154, t)
	a = m.M
	n = -1
d:
	m.G0 = t + 16
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto s
	}
	Fn2144(m, j)
	a = m.M
s:
	if -1 < n {
		goto e
	}
L:
	aB = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bm + 88
	v = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	if v == aB {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
e:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = bo + 88
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = B
	if w == bn {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto i
	}
	Fn2144(m, w)
	a = m.M
i:
	goto a
J:
	bg = Fn3011(m, i+12)
	a = m.M
	j = bg
	goto K
M:
	u = Fn1146(m, B, j)
	a = m.M
	if u == 0 {
		n = -1
		goto d
	}
	C = 0
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		n = C
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		n = C
		goto d
	}
	Fn2144(m, u)
	a = m.M
	n = C
	goto d
}
func Fn6229(m *base.Module, l0 int32) {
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
	aK = Fn6206(m, l0, G, I)
	a = m.M
	if aK < J {
		goto a
	}
j:
	K = 17040221
	k = 0
	aL = m.G0
	b = aL - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	p = Fn4648(m, K, k)
	a = m.M
	if p < k {
		c = k
		goto f
	}
	if p != 0 {
		goto u
	}
	c = 20198636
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
	aQ = *(*int32)(unsafe.Add(a, _consts[67]))
	if aQ == aP {
		goto k
	}
	y = 0
	q = 20453936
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
	Fn2144(m, r)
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
	*(*int32)(unsafe.Add(a, uint32(Q+132))) = 2863
a:
	m.G0 = j + 16
	return
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if p == 1 {
		aN = Fn4649(m, b+8, b+4)
		a = m.M
		c = aN
		goto f
	}
	aO = Fn4650(m, b+8, b+4, 0, p)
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
	Fn2144(m, c)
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
	l = Fn860(m, aW, e, c, aV)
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
	Fn2144(m, e)
	a = m.M
l:
	if l != 0 {
		goto b
	}
	W = 794
	aX = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	X = Fn4110(m, z)
	a = m.M
	d = Fn1776(m)
	a = m.M
	if d == aX {
		goto c
	}
	n = Fn925(m, 16961100, 16880486, W)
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
	Fn2144(m, d)
	a = m.M
c:
	Fn4131(m, X)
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
	Fn2144(m, c)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a2 == a1 {
		goto n
	}
	A = 0
	s = 20453936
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
	Fn2144(m, t)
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
	*(*int32)(unsafe.Add(a, uint32(al+132))) = 2863
H:
	goto a
z:
	f = Fn1402(m, z, n, d, 0)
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
	Fn2144(m, d)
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
	Fn2144(m, n)
	a = m.M
p:
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+20))) = W
	Fn4100(m, z, X)
	a = m.M
	aY = Fn5136(m, f)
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
	Fn2144(m, f)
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
	Fn2144(m, l)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 16880486
	bb = m.G0
	h = bb - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	as = h + 12
	Fn2994(m, as)
	a = m.M
	bc = Fn3065(m, as, 16911619, j)
	a = m.M
	if -1 < bc {
		goto J
	}
	Fn2998(m, h+12)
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
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	bi = Fn4103(m, bh, 17046154, u)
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
	Fn2144(m, i)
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
	Fn2144(m, w)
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
	Fn2144(m, x)
	a = m.M
i:
	goto a
J:
	bd = Fn3011(m, h+12)
	a = m.M
	i = bd
	goto K
M:
	v = Fn1146(m, B, i)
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
	Fn2144(m, v)
	a = m.M
	o = C
	goto d
}
func Fn6231(m *base.Module, l0 int32) {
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
	aK = Fn6206(m, l0, G, I)
	a = m.M
	if aK < J {
		goto a
	}
j:
	K = 17040221
	k = 0
	aL = m.G0
	b = aL - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	p = Fn4648(m, K, k)
	a = m.M
	if p < k {
		c = k
		goto f
	}
	if p != 0 {
		goto u
	}
	c = 20198636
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
	aQ = *(*int32)(unsafe.Add(a, _consts[67]))
	if aQ == aP {
		goto k
	}
	y = 0
	q = 20453936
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
	Fn2144(m, r)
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
	*(*int32)(unsafe.Add(a, uint32(Q+132))) = 2863
a:
	m.G0 = j + 16
	return
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if p == 1 {
		aN = Fn4649(m, b+8, b+4)
		a = m.M
		c = aN
		goto f
	}
	aO = Fn4650(m, b+8, b+4, 0, p)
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
	Fn2144(m, c)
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
	l = Fn860(m, aW, e, c, aV)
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
	Fn2144(m, e)
	a = m.M
l:
	if l != 0 {
		goto b
	}
	W = 798
	aX = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	X = Fn4110(m, z)
	a = m.M
	d = Fn1776(m)
	a = m.M
	if d == aX {
		goto c
	}
	n = Fn925(m, 16961100, 16880504, W)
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
	Fn2144(m, d)
	a = m.M
c:
	Fn4131(m, X)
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
	Fn2144(m, c)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a2 == a1 {
		goto n
	}
	A = 0
	s = 20453936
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
	Fn2144(m, t)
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
	*(*int32)(unsafe.Add(a, uint32(al+132))) = 2863
H:
	goto a
z:
	f = Fn1402(m, z, n, d, 0)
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
	Fn2144(m, d)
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
	Fn2144(m, n)
	a = m.M
p:
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+20))) = W
	Fn4100(m, z, X)
	a = m.M
	aY = Fn5136(m, f)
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
	Fn2144(m, f)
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
	Fn2144(m, l)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 16880504
	bb = m.G0
	h = bb - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	as = h + 12
	Fn2994(m, as)
	a = m.M
	bc = Fn3065(m, as, 16911619, j)
	a = m.M
	if -1 < bc {
		goto J
	}
	Fn2998(m, h+12)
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
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	bi = Fn4103(m, bh, 17046154, u)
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
	Fn2144(m, i)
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
	Fn2144(m, w)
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
	Fn2144(m, x)
	a = m.M
i:
	goto a
J:
	bd = Fn3011(m, h+12)
	a = m.M
	i = bd
	goto K
M:
	v = Fn1146(m, B, i)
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
	Fn2144(m, v)
	a = m.M
	o = C
	goto d
}
func Fn6243(m *base.Module, l0 int32) {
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
	aK = Fn6206(m, l0, G, I)
	a = m.M
	if aK < J {
		goto a
	}
j:
	K = 17040221
	k = 0
	aL = m.G0
	b = aL - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	p = Fn4648(m, K, k)
	a = m.M
	if p < k {
		c = k
		goto f
	}
	if p != 0 {
		goto u
	}
	c = 20198636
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
	aQ = *(*int32)(unsafe.Add(a, _consts[67]))
	if aQ == aP {
		goto k
	}
	y = 0
	q = 20453936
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
	Fn2144(m, r)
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
	*(*int32)(unsafe.Add(a, uint32(Q+132))) = 2863
a:
	m.G0 = j + 16
	return
u:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if p == 1 {
		aN = Fn4649(m, b+8, b+4)
		a = m.M
		c = aN
		goto f
	}
	aO = Fn4650(m, b+8, b+4, 0, p)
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
	Fn2144(m, c)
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
	l = Fn860(m, aW, e, c, aV)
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
	Fn2144(m, e)
	a = m.M
l:
	if l != 0 {
		goto b
	}
	W = 837
	aX = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	X = Fn4110(m, z)
	a = m.M
	d = Fn1776(m)
	a = m.M
	if d == aX {
		goto c
	}
	n = Fn925(m, 16961100, 16894159, W)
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
	Fn2144(m, d)
	a = m.M
c:
	Fn4131(m, X)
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
	Fn2144(m, c)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[67]))
	if a2 == a1 {
		goto n
	}
	A = 0
	s = 20453936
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
	Fn2144(m, t)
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
	*(*int32)(unsafe.Add(a, uint32(al+132))) = 2863
H:
	goto a
z:
	f = Fn1402(m, z, n, d, 0)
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
	Fn2144(m, d)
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
	Fn2144(m, n)
	a = m.M
p:
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+20))) = W
	Fn4100(m, z, X)
	a = m.M
	aY = Fn5136(m, f)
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
	Fn2144(m, f)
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
	Fn2144(m, l)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 16894159
	bb = m.G0
	h = bb - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	as = h + 12
	Fn2994(m, as)
	a = m.M
	bc = Fn3065(m, as, 16911619, j)
	a = m.M
	if -1 < bc {
		goto J
	}
	Fn2998(m, h+12)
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
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	bi = Fn4103(m, bh, 17046154, u)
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
	Fn2144(m, i)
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
	Fn2144(m, w)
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
	Fn2144(m, x)
	a = m.M
i:
	goto a
J:
	bd = Fn3011(m, h+12)
	a = m.M
	i = bd
	goto K
M:
	v = Fn1146(m, B, i)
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
	Fn2144(m, v)
	a = m.M
	o = C
	goto d
}
func Fn6518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = Fn4244(m, l1, l2, q, l3, 20460480, 1, 2, q, q, k)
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
	if r == 20198636 {
		f = 0
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r+4)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq+87))))
	if br&16 == 0 {
		goto u
	}
	d = Fn3114(m, r, k+8)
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
	Fn4116(m, by, 16867040)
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
	n = Fn2152(m, U)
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
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	if r != 20198636 {
		goto z
	}
	aH = 16920033
A:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 17042723
	*(*int32)(unsafe.Add(a, uint32(l))) = 16934178
	bD = Fn4103(m, bA, 16847981, l)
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
	Fn2144(m, e)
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
	i = Fn6519(m, aT, k+8, Y, aU, c, 3)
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
	Fn2144(m, c)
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
	Fn2144(m, e)
	a = m.M
i:
	if 1029 < uint32(h+5) {
		goto F
	}
	g = h<<4 + 20252432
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
	Fn2144(m, i)
	a = m.M
	b = aq
	goto a
H:
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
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
	ak = 16936859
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
	bI = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bI, 17015667)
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
	Fn2144(m, n)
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
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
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
	ab = 16798101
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
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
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
	af = 16916141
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
	aO = Fn12685(m, f)
	a = m.M
	if -1 < aO {
		goto N
	}
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bK, 16900328)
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
	bL = Fn3050(m, f, aO, 1, aP, aP)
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
	Fn2144(m, c)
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
	P = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[71])))
	if Q == bT {
		goto Q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[71]))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[72]))) = bV + -1
	Fn2197(m, Q)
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
	bc = *(*int32)(unsafe.Add(a, _consts[13]))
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
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	if N == bO {
		goto V
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16]))) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[17]))) = bQ + -1
	Fn2197(m, N)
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
	p = Fn2372(m, 20)
	a = m.M
	if p != 0 {
		goto X
	}
	bS = Fn4137(m)
	a = m.M
	g = 0
	goto e
V:
	u = Fn2372(m, 16)
	a = m.M
	if u == 0 {
		bR = Fn4137(m)
		a = m.M
		g = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20189268
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < aZ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = aZ + 1
Y:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	O = u
	goto W
X:
	a2 = h >> 31
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20189268
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < a3 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = a3 + 1
Z:
	Fn2197(m, p)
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
	a7 = Fn4222(m, 20216096, 2)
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
	Fn2144(m, i)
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
	Fn2144(m, g)
	a = m.M
	R = ar
	goto f
}
func Fn6580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if H == 20198044 {
		goto j
	}
	ak = 20198044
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
	c = 18543388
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
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bu)
	bW = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bX
	P = l1 + -44032
	aq = base.I32_div_s(P, int32(588))
	f = *(*int32)(unsafe.Add(a, uint32(aq*12)+uint32(_consts[76])))
	bv = Fn12680(m, O, f)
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
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_extend16_s(bB)*12)+uint32(_consts[77])))
	bC = Fn12680(m, aC, g)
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
	h = *(*int32)(unsafe.Add(a, uint32(bI*12)+uint32(_consts[78])))
	bJ = Fn12680(m, aO, h)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	bR = m.G0
	a0 = 16
	Z = bR - a0
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = j
	bS = Fn12661(m, l2, l3, 16969763, j)
	a = m.M
	m.G0 = Z + a0
	e = base.B2i32(bS < l3)
	goto c
s:
	c = 18543376
	goto a
t:
	if uint32(l1) < 44032 {
		b = d
		goto b
	}
	if !(55204 <= uint32(l1)) {
		c = 18543400
		goto a
	}
	if uint32(l1) < 63744 {
		b = d
		goto b
	}
	if !(64110 <= uint32(l1)) {
		c = 18543412
		goto a
	}
	if uint32(l1) < 64112 {
		b = d
		goto b
	}
	if !(64218 <= uint32(l1)) {
		c = 18543424
		goto a
	}
	if uint32(l1) < 78944 {
		b = d
		goto b
	}
	if !(82939 <= uint32(l1)) {
		c = 18543436
		goto a
	}
	if uint32(l1) < 94208 {
		b = d
		goto b
	}
	if !(100352 <= uint32(l1)) {
		c = 18543448
		goto a
	}
	if uint32(l1) < 101120 {
		b = d
		goto b
	}
	if !(101590 <= uint32(l1)) {
		c = 18543460
		goto a
	}
	if uint32(l1) < 101631 {
		b = d
		goto b
	}
	if l1 == 101631 {
		c = 18543472
		goto a
	}
	if !(101663 <= uint32(l1)) {
		c = 18543484
		goto a
	}
	if uint32(l1) < 110960 {
		b = d
		goto b
	}
	if !(111356 <= uint32(l1)) {
		c = 18543496
		goto a
	}
	if uint32(l1) < 131072 {
		b = d
		goto b
	}
	if !(173792 <= uint32(l1)) {
		c = 18543508
		goto a
	}
	if uint32(l1) < 173824 {
		b = d
		goto b
	}
	if !(177984 <= uint32(l1)) {
		c = 18543520
		goto a
	}
	if !(178206 <= uint32(l1)) {
		c = 18543532
		goto a
	}
	if uint32(l1) < 178208 {
		b = d
		goto b
	}
	if !(183982 <= uint32(l1)) {
		c = 18543544
		goto a
	}
	if uint32(l1) < 183984 {
		b = d
		goto b
	}
	if !(191457 <= uint32(l1)) {
		c = 18543556
		goto a
	}
	if uint32(l1) < 191472 {
		b = d
		goto b
	}
	if !(192094 <= uint32(l1)) {
		c = 18543568
		goto a
	}
	if uint32(l1) < 194560 {
		b = d
		goto b
	}
	if !(195102 <= uint32(l1)) {
		c = 18543580
		goto a
	}
	if uint32(l1) < 196608 {
		b = d
		goto b
	}
	if !(201547 <= uint32(l1)) {
		c = 18543592
		goto a
	}
	if uint32(l1) < 201552 {
		b = d
		goto b
	}
	if !(205744 <= uint32(l1)) {
		c = 18543604
		goto a
	}
	if 210041 < uint32(l1) {
		b = d
		goto b
	}
	c = 18543616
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
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l1)>>8))+uint32(_consts[80]))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(bT<<9|l1&255<<1)+uint32(_consts[81]))))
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
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(ad)+uint32(_consts[82]))))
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
	bg = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[82]))))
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
	ah = w + 18543632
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
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[83]))))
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
	base.MemoryCopy(m, l2+o, ag+18543632, q)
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
func Fn6882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	P = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	ak = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	o = N
d:
	f = 0
	t = Fn4244(m, l1, l2, f, l3, 20471424, f, 1, f, f, b+76)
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
	S = Fn6812(m, R, b+16)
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
	Fn2365(m, aj)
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
	Fn2144(m, d)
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
	Fn2144(m, n)
	a = m.M
c:
	m.G0 = b + 80
	return e
f:
	i = 0
	Q = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	ar = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[91]))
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
	x = 20198636
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	T = m.G0
	y = 16
	p = T - y
	m.G0 = p
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	V = Fn5018(m, U, 16864638, 16985065, b)
	a = m.M
	m.G0 = p + y
	if V < 0 {
		d = h
		e = j
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = *(*int32)(unsafe.Add(a, uint32(W+8)))
	c = Fn2147(m, X)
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
	*(*int32)(unsafe.Add(a, _consts[45])) = k
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, r)
	a = m.M
	if A != 0 {
		goto j
	}
	B = 17022416
k:
	aa = m.G0
	s = aa - 16
	m.G0 = s
	C = Fn12405(m, B, s+12, 20539868, 20539872, 1)
	a = m.M
	if C != -1 {
		goto l
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[45])) = 44
	D = ab
m:
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	if r != 0 {
		goto n
	}
	Fn4734(m, 16956018, 17037819)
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
	ac = *(*int32)(unsafe.Add(a, _consts[92]))
	ad = Fn12386(m, C, ac)
	a = m.M
	D = ad
	goto m
o:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if ae != 0 {
		goto p
	}
	l = 0
	af = *(*int32)(unsafe.Add(a, _consts[93]))
	ag = *(*int32)(unsafe.Add(a, uint32(c+60)))
	ah = Fn4139(m, af, ag, l)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E <= 1073741823 {
		goto q
	}
	d = l
	e = 0
	goto a
n:
	Fn4781(m, r)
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
	Fn2144(m, c)
	a = m.M
	d = l
	e = 0
	goto a
}
func Fn6962(m *base.Module, l0 int32, l1 int32) int32 {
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
	if t == 20477916 {
		goto w
	}
	D = 20477916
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
		aX = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, aX, 16920873)
		a = m.M
		return aW
	}
w:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if aY != 0 {
		goto A
	}
	J = 20198636
	if l0 != J {
		goto k
	}
	z = J
B:
	L = 16796775
	a1 = m.G0
	h = a1 - 48
	m.G0 = h
	N = 20198636
	if z == N {
		c = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l1
	d = Fn869(m, z, L, 16985065, h+32)
	a = m.M
	if d != 20198636 {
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
	Fn4116(m, a0, 16905920)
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
	W = 20198636
	if c != W {
		goto H
	}
	X = 0
	aG = 16951220
	aH = X
	aI = X
I:
	aJ = aG
	aK = 0
	aL = aH
	aM = aI
J:
	bC = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bC, aJ)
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
	Fn2144(m, c)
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
	Fn2144(m, p)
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
	Fn2144(m, n)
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
	Fn2144(m, o)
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
	if O == 20474960 {
		goto K
	}
	a2 = Fn2627(m, O, 20474960)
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
	Fn2144(m, d)
	a = m.M
	c = 0
	goto a
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = a8
	T = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[4]))
	ba = Fn4103(m, a9, 17044639, h+16)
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
	a6 = Fn4103(m, a5, 16980265, h)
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
	Y = 16788791
	bd = m.G0
	i = bd - 48
	m.G0 = i
	Z = 20198636
	if A == Z {
		f = Z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = l1
	e = Fn869(m, A, Y, 16985065, i+32)
	a = m.M
	if e != 20198636 {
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
	ai = 20198636
	if f != ai {
		goto Q
	}
	aG = 16951180
	aH = 0
	aI = ai
	goto I
P:
	if e == 0 {
		f = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aa == 20474960 {
		goto R
	}
	be = Fn2627(m, aa, 20474960)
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
	Fn2144(m, e)
	a = m.M
	f = 0
	goto b
S:
	bj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bk
	af = 0
	bl = *(*int32)(unsafe.Add(a, _consts[4]))
	bm = Fn4103(m, bl, 17044639, i+16)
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
	bi = Fn4103(m, bh, 16980265, i)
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
	j = Fn6964(m, c, f)
	a = m.M
	if j == 0 {
		aj = 0
		n = aj
		o = aj
		p = f
		goto d
	}
	k = Fn6965(m, l1, j, 1)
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
	Fn2144(m, f)
	a = m.M
q:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if bn != 0 {
		goto V
	}
	C = 20198636
W:
	am = 16788791
	bp = m.G0
	l = bp - 48
	m.G0 = l
	an = 20198636
	if C == an {
		b = an
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = k
	g = Fn869(m, C, am, 16985065, l+32)
	a = m.M
	if g != 20198636 {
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
	aw = 20198636
	if b != aw {
		goto Z
	}
	aJ = 16789488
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
	if ao == 20474960 {
		goto aa
	}
	bq = Fn2627(m, ao, 20474960)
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
	Fn2144(m, g)
	a = m.M
	b = 0
	goto c
ab:
	bv = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = bw
	at = 0
	bx = *(*int32)(unsafe.Add(a, _consts[4]))
	by = Fn4103(m, bx, 17044639, l+16)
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
	bu = Fn4103(m, bt, 16980265, l)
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
	Fn2144(m, j)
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
	Fn2144(m, b)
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
	Fn2144(m, c)
	a = m.M
	return s
i:
	ax = Fn6965(m, k, b, 1)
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
	Fn2144(m, k)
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
func Fn7057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, ac, l, ad, r, c, s, ae, t, u, v, af, w, n, ag, x int32
	var k, h, y, f, ah, z, ai, A, g, aj, B, ak, C, al, D, E int32
	var o, F, p, b, d, am, G, an, H, I, ao, J, ap, K, L, aq int32
	var N, ar, O, P, as, Q, at, R, S, au, T, av, U, V, aw, W int32
	var ax, e, X, ay, Y, Z, az, aa, q, ab, i int32
	_, _ = ah, ai
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = j
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	l = ac + -48
	if !(uint32(l) <= 9) {
		return -3
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	ad = int32(*(*int8)(unsafe.Add(a, uint32(l0+1))))
	r = ad + -48
	if !(uint32(r) <= 9) {
		return -3
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l*10 + r
	if l0 == -2 {
		return -3
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	if c&253 == 44 {
		return -3
	}
	s = l0 + 3
	if uint32(s) < uint32(l1) {
		goto g
	}
	p = c
c:
	return base.B2i32(p != 0)
a:
	return i
d:
	d = l1 - b
	if l1 == b {
		goto h
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	G = am + -48
	if uint32(G) <= 9 {
		goto i
	}
	return -3
j:
	if uint32(o) < uint32(l1) {
		b = o
		goto d
	}
	return -3
g:
	if c != 58 {
		t = c
		u = 2
		goto k
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = ae
	u = 3
k:
	v = base.I32_extend8_s(t) + -48
	if !(uint32(v) <= 9) {
		return -3
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = af*10 + v
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	n = l0 + u
	ag = int32(*(*int8)(unsafe.Add(a, uint32(n+1))))
	x = ag + -48
	if !(uint32(x) <= 9) {
		return -3
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = w*10 + x
	k = n + 2
	if k == 0 {
		return -3
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if h&253 == 44 {
		return -3
	}
	y = n + 3
	if uint32(l1) <= uint32(y) {
		p = h
		goto c
	}
	f = 58
	ah = base.B2i32(c == f)
	z = -4
	ai = base.B2i32(h == f)
	if h == f {
		goto l
	}
	if c == f {
		i = z
		goto a
	}
l:
	if c == f {
		goto m
	}
	A = k
n:
	if h == f {
		goto o
	}
	g = k
p:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	B = aj + -48
	if !(uint32(B) <= 9) {
		return -3
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l4)))
	C = ak*10 + B
	*(*int32)(unsafe.Add(a, uint32(l4))) = C
	al = int32(*(*int8)(unsafe.Add(a, uint32(g+1))))
	D = al + -48
	if uint32(D) <= 9 {
		goto q
	}
	return -3
m:
	A = y
	goto n
o:
	g = A
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = C*10 + D
	E = g + 2
	if E == 0 {
		return -3
	}
	o = g + 3
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	if F&253 == 44 {
		goto j
	}
	if uint32(l1) <= uint32(o) {
		p = F
		goto c
	}
	if c == 58 {
		i = z
		goto a
	}
	b = E
	goto d
e:
	q = aa
r:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if 4294967285 < uint32(ab+-58) {
		q = q + 1
		goto r
	}
	i = base.B2i32(ab != 0)
	goto a
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l5)))
	Y = 6
	if uint32(d) < uint32(Y) {
		goto s
	}
	Z = Y
t:
	az = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ay * az
	aa = X
	goto e
h:
	if b == 0 {
		i = -3
		goto a
	}
	X = b
	goto f
i:
	an = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = an*10 + G
	H = 1
	I = b + H
	if d != H {
		goto u
	}
	e = I
b:
	if e == 0 {
		i = -3
		goto a
	}
	if 5 < uint32(d) {
		aa = e
		goto e
	}
	X = e
	goto f
u:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	J = ao + -48
	if !(uint32(J) <= 9) {
		return -3
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ap*10 + J
	K = 2
	L = b + K
	if d == K {
		e = L
		goto b
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	N = aq + -48
	if !(uint32(N) <= 9) {
		return -3
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ar*10 + N
	O = 3
	P = b + O
	if d == O {
		e = P
		goto b
	}
	as = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	Q = as + -48
	if !(uint32(Q) <= 9) {
		return -3
	}
	at = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = at*10 + Q
	R = 4
	S = b + R
	if d == R {
		e = S
		goto b
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	T = au + -48
	if !(uint32(T) <= 9) {
		return -3
	}
	av = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = av*10 + T
	U = 5
	V = b + U
	if d == U {
		e = V
		goto b
	}
	aw = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	W = aw + -48
	if !(uint32(W) <= 9) {
		return -3
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ax*10 + W
	e = b + 6
	goto b
s:
	Z = d
	goto t
}
func Fn7400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, be, bf, e, bg, bh, bi, z, bj, aa, ab, ac, ad, bk, I, J int32
	var ae, bl, A, af, ag, bm, ah, K, ai, aj, ak, bn, al, bo, am, bp int32
	var bq, an, br, bs, ao, bt, bu, p, L, ap, aq, q, ar, bv, bw, bx int32
	var by, bz, bA, k, bB, bC, bD, bE, bF, bG, bH, as, at, au, bI, bJ int32
	var av, aw, bK, ax, N, bL, O, bM, bN, bO, P, bP, bQ, ay, bR, Q int32
	var bS, l, bT, az, aA, R, bU, aB, S, bV, bW, r, T, bX, aC, aD int32
	var aE, bY, b, aF, aG, bZ, b0, b1, f, g, s, aH, aI, b2, t, aJ int32
	var aK, aL, aM, b3, aN, aO, b4, b5, b6, aP, aQ, b7, c, b8, B, b9 int32
	var ca, cb, cc, cd, i, aR, ce, aS, u, U, n, cf, cg, v, C, d int32
	var ch, ci, cj, ck, cl, j, aT, cm, aU, w, V, o, x, aV, W, D int32
	var cn, aW, E int32
	var aX, co, cp, aY, aZ, a0, a1, a2, a3, X, a4, cq, cr, a5, Y, cs int64
	var a6, ct, a7, cu, a8, a9, cv, F, y, G, Z, h, ba, bb, bc, bd int64
	_, _, _, _, _ = bF, bI, bP, b6, cn
	if uint32(l2) < 2 {
		goto C
	}
	H = 0
	be = Fn4245(m, 16895872, l2, H, 1)
	a = m.M
	if be == H {
		E = H
		goto e
	}
C:
	if l2 < 1 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn507(m, bf)
	a = m.M
	if e == 0 {
		goto D
	}
	if e != 0 {
		goto E
	}
	Fn4147(m, 16960771, 714)
	a = m.M
o:
	ah = -1
F:
	K = ah
p:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto q
	}
	Fn2144(m, e)
	a = m.M
q:
	if K != -1 {
		goto h
	}
D:
	ak = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*int32)(unsafe.Add(a, uint32(bn+88)))
	if al == ak {
		am = ak
		goto G
	}
	bo = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = bo
G:
	if am == 0 {
		goto h
	}
	return 0
e:
	return E
h:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < bp {
		goto H
	}
	bq = 0
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	br = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if br == bq {
		goto I
	}
	Fn4116(m, an, 16954067)
	a = m.M
	return 0
E:
	bg = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+87))))
	if bh&1 == 0 {
		bi = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, bi, 16951298)
		a = m.M
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(z)) {
		bj = *(*int32)(unsafe.Add(a, uint32(e+12)))
		K = bj * (1 - z&3)
		goto p
	}
	aa = 3
	ab = int32(uint32(z) >> (uint(aa) % 32))
	ac = z & aa
	ad = ab<<2 + e
	bk = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	I = bk
	J = ad + 4
	ae = ab + -1
J:
	if 3 < uint32(I) {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	A = bl | I<<30
	af = ae + -1
	if 0 < af {
		I = A
		J = J + -4
		ae = af
		goto J
	}
	if A < 0 {
		goto K
	}
	K = A * (1 - ac)
	goto p
i:
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bm, 16803312)
	a = m.M
	goto o
K:
	if uint32(ac) < 2 {
		goto i
	}
	ag = -2147483648
	if A == ag {
		ah = ag
		goto F
	}
	goto i
H:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bs == 0 {
		goto L
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if bt == 0 {
		goto M
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	q = int32(uint32(bu) >> 31)
j:
	ar = 0
	if q < ar {
		E = ar
		goto e
	}
	if q == 0 {
		goto r
	}
L:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bv == 0 {
		goto s
	}
	aX = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if aX == -1 {
		goto s
	}
	co = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	if base.I32_wrap_i64(aX-co) != 0 {
		goto r
	}
s:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bx, 16925784)
	a = m.M
	return bw
I:
	Fn4116(m, an, 16801249)
	a = m.M
	return 0
r:
	by = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	cp = Fn4870(m, 0)
	a = m.M
	bz = Fn4595(m, by, cp, 0)
	a = m.M
	if bz != 0 {
		goto N
	}
	bA = m.G0
	k = bA - 32
	m.G0 = k
	bB = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	bC = Fn5115(m)
	a = m.M
	if bB != bC {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l0
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[95]))
	bF = Fn4103(m, bE, 16983070, k)
	a = m.M
	N = bD
t:
	m.G0 = k + 32
	if N == 0 {
		E = 0
		goto e
	}
N:
	bL = m.G0
	O = bL - 16
	m.G0 = O
	bM = *(*int32)(unsafe.Add(a, _consts[96]))
	if bM != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = 1
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if bN != 0 {
		goto P
	}
	bO = 1
	*(*uint8)(unsafe.Add(a, _consts[97])) = uint8(bO)
P:
	P = 20244208
	bP = Fn12477(m, P)
	a = m.M
	bQ = Fn12478(m, P, 20130272)
	a = m.M
	if bQ != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = P
u:
	ay = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ay
	m.G0 = O + 16
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = ay
	bR = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bR == 0 {
		goto k
	}
	Q = 0
	bS = m.G0
	l = bS - 16
	m.G0 = l
	bT = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bT == Q {
		goto f
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if aY == -1 {
		goto f
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if aZ == aY {
		goto f
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	a1 = 0
	az = l0 + 64
	a2 = *(*int64)(unsafe.Add(a, uint32(az)))
	if a2 < a1 {
		goto Q
	}
	a3 = a2 - a0
R:
	X = a0 - aZ + a3
	if X == 0 {
		goto v
	}
	a4 = 0
	cq = Fn7388(m, l0, a4-X, 1)
	a = m.M
	if a4 <= cq {
		goto S
	}
	b = 0
a:
	m.G0 = l + 16
	if b == 0 {
		x = Q
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		goto w
	}
	Fn2144(m, b)
	a = m.M
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bZ == 0 {
		goto T
	}
	ct = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if ct != -1 {
		goto U
	}
	a7 = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if b0 == 0 {
		F = a7
		goto l
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if cu == -1 {
		F = a7
		goto l
	}
U:
	a8 = 0
	a9 = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if a9 < a8 {
		F = a8
		goto l
	}
	cv = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	F = cv - a9
l:
	b1 = m.G0
	f = b1 - 32
	m.G0 = f
	y = -1
	g = Fn1669(m, F)
	a = m.M
	if g == 0 {
		h = y
		goto b
	}
	s = Fn1648(m, 1)
	a = m.M
	if s != 0 {
		goto V
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		h = y
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		h = y
		goto b
	}
	Fn2144(m, g)
	a = m.M
	h = y
b:
	m.G0 = f + 32
	ba = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = ba
	if h == ba {
		x = Q
		goto g
	}
T:
	aP = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, _consts[61])) = aQ
	if aQ != 0 {
		goto k
	}
	Fn2144(m, 20198636)
	a = m.M
k:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b7 == 0 {
		goto x
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if bb == -1 {
		goto y
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	c = base.I32_wrap_i64(bb - bc)
	if c < 1 {
		goto x
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	B = b8 + base.I32_wrap_i64(bc)
	if -1 < c {
		goto W
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ca, 16907759)
	a = m.M
	n = b9
c:
	x = n
g:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = aV
	W = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	cn = base.B2i32(D == 1)
	if D == 1 {
		goto X
	}
	aW = D
Y:
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aW)
	if D == 1 {
		goto Z
	}
	Fn4611(m, W)
	a = m.M
Z:
	E = x
	goto e
M:
	p = Fn2167(m, ao, 20286236)
	a = m.M
	if p == 0 {
		return 0
	}
	L = Fn2163(m, p)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		q = L
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		q = L
		goto j
	}
	Fn2144(m, p)
	a = m.M
	q = L
	goto j
O:
	bG = *(*int32)(unsafe.Add(a, _consts[13]))
	bH = Fn4735(m, bG)
	a = m.M
	as = Fn4272(m)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if bH == 0 {
		au = 1
		bI = Fn5125(m, at, au)
		a = m.M
		Fn4273(m, as)
		a = m.M
		N = au
		goto t
	}
	bJ = Fn5123(m, at, 1000000, 0)
	a = m.M
	Fn4273(m, as)
	a = m.M
	av = 1
	if bJ == av {
		N = av
		goto t
	}
	aw = Fn2154(m, l0)
	a = m.M
	if aw == 0 {
		ax = 16998440
		goto aa
	}
	bK = Fn3115(m, aw)
	a = m.M
	ax = bK
aa:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ax
	Fn4738(m, 16782082, 16846685, k+16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	b = 20198636
	goto a
v:
	R = l0 + 80
ab:
	a5 = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	Y = *(*int64)(unsafe.Add(a, uint32(R)))
	if a5 <= Y {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aB = Fn7389(m, l0, bU+base.I32_wrap_i64(Y), base.I32_wrap_i64(a5-Y))
	a = m.M
	switch aB + 2 {
	case 0:
		goto ac
	case 1:
		b = 0
		goto a
	default:
	}
	cs = *(*int64)(unsafe.Add(a, uint32(R)))
	a6 = cs + base.I64_extend_i32_u(aB)
	*(*int64)(unsafe.Add(a, uint32(az))) = a6
	*(*int64)(unsafe.Add(a, uint32(R))) = a6
	aE = 0
	bY = Fn6923(m)
	a = m.M
	if aE <= bY {
		goto ab
	}
	b = aE
	goto a
Q:
	a3 = a1
	goto R
S:
	aA = l0 + 64
	cr = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = cr - X
	goto v
ac:
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 16904159
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = S
	bV = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	bW = *(*int32)(unsafe.Add(a, _consts[99]))
	r = Fn867(m, bW, 16876901, l)
	a = m.M
	if r == S {
		b = S
		goto a
	}
	T = 0
	bX = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn4111(m, bX, r)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		b = T
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		b = T
		goto a
	}
	Fn2144(m, r)
	a = m.M
	b = T
	goto a
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	t = Fn874(m, b2, 20298564, f+16)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto z
	}
	Fn2144(m, g)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto A
	}
	Fn2144(m, s)
	a = m.M
A:
	if t == 0 {
		h = y
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn7260(m, t, b3)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto B
	}
	Fn2144(m, t)
	a = m.M
B:
	Z = -1
	if Z < G {
		goto ad
	}
	b4 = Fn4117(m)
	a = m.M
	if b4 != 0 {
		h = Z
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	b5 = *(*int32)(unsafe.Add(a, _consts[93]))
	b6 = Fn4103(m, b5, 16945270, f)
	a = m.M
	h = Z
	goto b
ad:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = G
	h = G
	goto b
y:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cg = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	v = Fn7386(m, l0, cf, cg)
	a = m.M
	if v < 1 {
		goto ae
	}
	bd = base.I64_extend_i32_u(v)
	*(*int64)(unsafe.Add(a, uint32(l0+64))) = bd
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = bd
af:
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if v == -2 {
		goto ag
	}
	d = v
ah:
	if -1 < d {
		goto ai
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ci, 16907759)
	a = m.M
	o = ch
d:
	x = o
	goto g
x:
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = -1
	goto y
W:
	if B == 0 {
		goto aj
	}
	if c == 1 {
		cb = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
		n = cb*24 + 20268852
		goto c
	}
aj:
	if c == 0 {
		n = 20268832
		goto c
	}
	if !(uint32(c) < 2147483631) {
		cc = 0
		cd = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, cd, 16928966)
		a = m.M
		n = cc
		goto c
	}
	i = Fn2372(m, c+17)
	a = m.M
	if i == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20154224
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < aR {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = aR + 1
al:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(i+c+16))) = uint8(ce)
	u = i
am:
	if B == 0 {
		U = u
		goto m
	}
	if c == 0 {
		U = u
		goto m
	}
	base.MemoryCopy(m, u+16, B, c)
	n = u
	goto c
m:
	n = U
	goto c
ak:
	aS = Fn4137(m)
	a = m.M
	if aS != 0 {
		u = aS
		goto am
	}
	U = 0
	goto m
ae:
	if v != -1 {
		goto af
	}
	x = 0
	goto g
ag:
	d = 0
	goto ah
ai:
	if C == 0 {
		goto an
	}
	if d == 1 {
		cj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
		o = cj*24 + 20268852
		goto d
	}
an:
	if d == 0 {
		o = 20268832
		goto d
	}
	if !(uint32(d) < 2147483631) {
		ck = 0
		cl = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, cl, 16928966)
		a = m.M
		o = ck
		goto d
	}
	j = Fn2372(m, d+17)
	a = m.M
	if j == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20154224
	aT = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = aT + 1
ap:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = d
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(j+d+16))) = uint8(cm)
	w = j
aq:
	if C == 0 {
		V = w
		goto n
	}
	if d == 0 {
		V = w
		goto n
	}
	base.MemoryCopy(m, w+16, C, d)
	o = w
	goto d
n:
	o = V
	goto d
ao:
	aU = Fn4137(m)
	a = m.M
	if aU != 0 {
		w = aU
		goto aq
	}
	V = 0
	goto n
X:
	aW = aV
	goto Y
}
func Fn7601(m *base.Module, l0 int32) int32 {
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
	Fn2144(m, j)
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
	Fn2144(m, r)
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
	Fn2144(m, l)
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
	Fn2144(m, n)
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
	Fn2144(m, z)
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
	Fn2144(m, y)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	o = d + -8
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if as != 0 {
		h = d
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn2144(m, p)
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
	av = Fn2574(m, b, e)
	a = m.M
	h = av
	goto j
}
func Fn7860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	K = Fn4244(m, l1, l2, k, l3, 20498932, 2, 3, k, k, x+4)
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
	e = Fn571(m, aL)
	a = m.M
	if e != 0 {
		goto o
	}
	o = 0
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*int32)(unsafe.Add(a, uint32(aO+88)))
	if Q == o {
		R = o
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = aP
p:
	aQ = Fn4118(m, R, aN)
	a = m.M
	if aQ == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aR, 16881394)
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
	Fn2144(m, I)
	a = m.M
	d = J
	goto a
o:
	aS = 0
	p = *(*int32)(unsafe.Add(a, _consts[13]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[71])))
	if q == aS {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[71]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[72]))) = aU + -1
	Fn2197(m, q)
	a = m.M
	h = q
s:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	base.MemoryFill(m, h+16, int32(0), int32(8))
	V = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn2144(m, f)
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
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[71])))
	if s == aX {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[71]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[72]))) = aZ + -1
	Fn2197(m, s)
	a = m.M
	j = s
y:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	base.MemoryFill(m, j+16, int32(0), int32(8))
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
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
	G = Fn572(m, e)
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
	Fn2144(m, b)
	a = m.M
k:
	if c != 0 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, a4, 16911704)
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
	U = Fn4222(m, 20216096, 2)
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
	Fn2144(m, b)
	a = m.M
	f = w
	goto b
F:
	F = 0
	goto z
x:
	ab = Fn4222(m, 20216096, 2)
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
	Fn2144(m, t)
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
	Fn2144(m, u)
	a = m.M
g:
	av = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn860(m, a5, aM, b, av)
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
	aw = *(*int32)(unsafe.Add(a, _consts[13]))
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
func Fn7869(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, b, x, N, y, aK, O, z, aL, s, A, aM, B, P, aN, Q int32
	var aO, o, C, R, S, T, aP, aQ, U, aR, V, e, W, d, X, f int32
	var Y, D, Z, p, aa, aS, ab, aT, g, ac, aU, aV, t, ad, ae, aW int32
	var E, af, c, aX, F, ag, aY, ah, aZ, ai, a0, h, aj, a1, a2, G int32
	var ak, al, H, am, an, ao, a3, q, I, a4, u, ap, aq, ar, as, a5 int32
	var at, i, a6, j, au, a7, a8, v, av, aw, k, ax, ay, l, az, aA int32
	var n, aB, aC, aD, aE, aF, aG, a9, aH, r, ba, bb, J, bc, K, w int32
	var bd, aI, be, L int32
	_ = be
	aJ = m.G0
	b = aJ - 64
	m.G0 = b
	x = Fn4796(m)
	a = m.M
	if x != 0 {
		goto n
	}
	C = 0
o:
	if C == 0 {
		goto p
	}
	R = 0
	if C < R {
		L = R
		goto f
	}
	S = 17019357
	T = Fn12685(m, S)
	a = m.M
	if -1 < T {
		goto q
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aQ, 16900328)
	a = m.M
	V = aP
r:
	L = V
f:
	m.G0 = b + 64
	return L
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
s:
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
t:
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
u:
	D = *(*int32)(unsafe.Add(a, _consts[100]))
	if D != 0 {
		goto v
	}
	n = 0
b:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto g
	}
	Fn2144(m, e)
	a = m.M
g:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto i
	}
	Fn2144(m, f)
	a = m.M
i:
	a9 = Fn4125(m)
	a = m.M
	aH = Fn4796(m)
	a = m.M
	if aH == 0 {
		goto a
	}
	r = Fn1801(m, aH, 20276392)
	a = m.M
	if r == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+87))))
	if bb&2 == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if J+-1 < 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r+12)))
	K = J<<2 + bc + -4
	w = J
w:
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if bd == l0 {
		goto x
	}
	aI = w + -1
	if aI < 1 {
		goto a
	}
	K = K + -4
	w = aI
	goto w
n:
	N = Fn1801(m, x, 20276392)
	a = m.M
	if N != 0 {
		s = N
		goto y
	}
	y = -1
	aK = Fn4117(m)
	a = m.M
	if aK != 0 {
		o = y
		goto c
	}
	O = 0
	z = Fn1558(m, O)
	a = m.M
	if z == O {
		o = y
		goto c
	}
	aL = Fn1804(m, x, 20276392, z)
	a = m.M
	if aL < 0 {
		o = y
		goto c
	}
	s = z
y:
	A = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if A+-1 < 0 {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s+12)))
	B = A<<2 + aM + -4
	P = A
A:
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if aN == l0 {
		o = 1
		goto c
	}
	Q = P + -1
	if 1 <= Q {
		B = B + -4
		P = Q
		goto A
	}
z:
	aO = Fn1567(m, s, l0)
	a = m.M
	o = aO >> 31
c:
	C = o
	goto o
q:
	U = 0
	aR = Fn3050(m, S, T, 1, U, U)
	a = m.M
	V = aR
	goto r
v:
	Z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if 1 <= Z {
		goto B
	}
	af = D
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	c = af
D:
	aX = Fn1785(m, f, b+60, b+56, b+52, 0)
	a = m.M
	if aX == 0 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		ah = F
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ah = aY
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	ai = b + 16
	a0 = m.G0
	h = a0 - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ai
	aj = h + 12
	Fn2994(m, aj)
	a = m.M
	a1 = Fn3065(m, aj, 16979962, ai)
	a = m.M
	if -1 < a1 {
		goto G
	}
	Fn2998(m, h+12)
	a = m.M
	G = 0
H:
	m.G0 = h + 48
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = an
	if an != 0 {
		goto k
	}
	Fn2144(m, H)
	a = m.M
k:
	if G != 0 {
		c = G
		goto D
	}
	n = 0
	goto b
B:
	p = D
	aa = 0
I:
	aS = *(*int32)(unsafe.Add(a, uint32(d+16+aa<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	ab = b + 32
	aT = m.G0
	g = aT - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	ac = g + 12
	Fn2994(m, ac)
	a = m.M
	aU = Fn3065(m, ac, 16983897, ab)
	a = m.M
	if -1 < aU {
		goto J
	}
	Fn2998(m, g+12)
	a = m.M
	t = 0
K:
	m.G0 = g + 48
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto l
	}
	Fn2144(m, p)
	a = m.M
l:
	if t != 0 {
		goto L
	}
	n = 0
	goto b
M:
	af = t
	goto C
J:
	aV = Fn3011(m, g+12)
	a = m.M
	t = aV
	goto K
L:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = aW + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	if E < Z {
		p = t
		aa = E
		goto I
	}
	goto M
E:
	ao = l0 + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	q = Fn2621(m, a3)
	a = m.M
	if q != 0 {
		goto N
	}
	l = 0
d:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		n = l
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		n = l
		goto b
	}
	Fn2144(m, c)
	a = m.M
	n = l
	goto b
G:
	a2 = Fn3011(m, h+12)
	a = m.M
	G = a2
	goto H
N:
	I = *(*int32)(unsafe.Add(a, uint32(ao)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(I+85))))
	if a4&2 == 0 {
		goto O
	}
	u = *(*int32)(unsafe.Add(a, uint32(I+440)))
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		at = u
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
	i = u
P:
	if i != 0 {
		goto Q
	}
	k = 0
e:
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		l = k
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		l = k
		goto d
	}
	Fn2144(m, q)
	a = m.M
	l = k
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	a6 = m.G0
	j = a6 - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	au = j + 12
	Fn2994(m, au)
	a = m.M
	a7 = Fn3065(m, au, 17036676, b)
	a = m.M
	if -1 < a7 {
		goto R
	}
	Fn2998(m, j+12)
	a = m.M
	v = 0
S:
	m.G0 = j + 48
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		k = v
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		k = v
		goto e
	}
	Fn2144(m, i)
	a = m.M
	k = v
	goto e
m:
	i = at
	goto P
O:
	aq = *(*int32)(unsafe.Add(a, uint32(I+12)))
	ar = Fn12692(m, aq, 46)
	a = m.M
	if ar != 0 {
		goto T
	}
	as = aq
U:
	a5 = Fn3052(m, as)
	a = m.M
	at = a5
	goto m
T:
	as = ar + 1
	goto U
R:
	a8 = Fn3011(m, j+12)
	a = m.M
	v = a8
	goto S
V:
	L = n
	goto f
a:
	Fn4105(m, a9)
	a = m.M
	goto V
x:
	be = Fn1573(m, r, w+-1, w, 0)
	a = m.M
	goto a
}
func Fn7870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = Fn4103(m, aN, 16937882, j)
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
	e = 20309452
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
	Fn4147(m, 16960634, 4552)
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
	r = Fn1844(m, q, A)
	a = m.M
	if r == A {
		X = A
		goto v
	}
	R = *(*int32)(unsafe.Add(a, _consts[13]))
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
	if C == 20193232 {
		goto y
	}
	aV = Fn2627(m, C, 20193232)
	a = m.M
	if aV == 0 {
		goto f
	}
y:
	aW = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aW, 16792923)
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
	Fn2144(m, d)
	a = m.M
	c = l
	goto a
x:
	aX = Fn1825(m, d, l2, 1, 0)
	a = m.M
	D = aX
	goto g
f:
	Fn4147(m, 16960634, 4369)
	a = m.M
	D = -1
	goto g
e:
	Fn2144(m, b)
	a = m.M
	c = P
	goto a
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Fn860(m, a8, a7, h, b)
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
	Fn2144(m, h)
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
	as = Fn566(m, aa, l1)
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
		Fn4147(m, 16960884, 40)
		a = m.M
		e = 0
		goto d
	}
	if 20 < uint32(g) {
		goto F
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[13]))
	s = aZ + g<<3
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
	if t == aY {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16]))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17]))) = a1 + -1
	Fn2197(m, t)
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
	af = *(*int32)(unsafe.Add(a, _consts[13]))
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
	ad = Fn4137(m)
	a = m.M
	if ad != 0 {
		n = ad
		goto H
	}
	goto k
j:
	ac = Fn4222(m, 20216096, g)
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
func Fn8186(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
					gi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
					dl = 3
					dm = f + gi<<(uint(dl)%32)
					ep = *(*int64)(unsafe.Add(a, uint32(dm)))
					eq = int64(*(*uint32)(unsafe.Add(a, uint32(l)+uint32(_consts[102]))))
					*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_rotl(cd, eq)
					gj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
					dn = f + gj<<(uint(dl)%32)
					er = *(*int64)(unsafe.Add(a, uint32(dn)))
					es = int64(*(*uint32)(unsafe.Add(a, uint32(l)+uint32(_consts[104]))))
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
				et = *(*int64)(unsafe.Add(a, uint32(bZ<<3)+uint32(_consts[101])))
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
			gl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101])))
			dw = 3
			dx = g + gl<<(uint(dw)%32)
			f6 = *(*int64)(unsafe.Add(a, uint32(dx)))
			f7 = int64(*(*uint32)(unsafe.Add(a, uint32(r)+uint32(_consts[102]))))
			*(*int64)(unsafe.Add(a, uint32(dx))) = base.I64_rotl(cU, f7)
			gm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103])))
			dy = g + gm<<(uint(dw)%32)
			f8 = *(*int64)(unsafe.Add(a, uint32(dy)))
			f9 = int64(*(*uint32)(unsafe.Add(a, uint32(r)+uint32(_consts[104]))))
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
		ga = *(*int64)(unsafe.Add(a, uint32(b0<<3)+uint32(_consts[101])))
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
func Fn8244(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4453
	*(*int32)(unsafe.Add(a, uint32(l0+276))) = 4476
	*(*int32)(unsafe.Add(a, uint32(l0+296))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+288))) = 4294967296
	if l1 == 0 {
		goto h
	}
	ac = Fn12685(m, l1)
	a = m.M
	p = ac + 1
	q = Fn8243(m, l0, p, 8923)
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
	G = Fn8427(m, r)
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
	k = 16988232
	Fn12408(m)
	a = m.M
	L = Fn12678(m, k, 61)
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
	*(*int32)(unsafe.Add(a, _consts[45])) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	Q = f + 8
	ah = m.G0
	d = ah - 128
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	Fn12665(m, d, 0)
	a = m.M
	ax = Fn12667(m, d, 10, 1, 4294967295)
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
	al = *(*int32)(unsafe.Add(a, _consts[45]))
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
	*(*int32)(unsafe.Add(a, _consts[45])) = S
	x = S
d:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(l0+616))) = aa
	*(*int64)(unsafe.Add(a, uint32(J))) = 8388608
	*(*int32)(unsafe.Add(a, uint32(l0+580))) = 1120403456
	*(*int32)(unsafe.Add(a, uint32(K))) = x
	*(*int64)(unsafe.Add(a, uint32(l0+624))) = aa
	n = 16988193
	Fn12408(m)
	a = m.M
	T = Fn12678(m, n, 61)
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
	*(*int32)(unsafe.Add(a, _consts[45])) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	X = f + 12
	ar = m.G0
	e = ar - 128
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	Fn12665(m, e, 0)
	a = m.M
	ay = Fn12667(m, e, 10, 1, 4294967295)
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
	av = *(*int32)(unsafe.Add(a, _consts[45]))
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
	*(*int32)(unsafe.Add(a, _consts[45])) = Z
	D = Z
f:
	*(*int32)(unsafe.Add(a, uint32(l0+628))) = D
	m.G0 = f + 16
	return
i:
	*(*int32)(unsafe.Add(a, uint32(E))) = 4532
	*(*int32)(unsafe.Add(a, uint32(l0+172))) = 4533
	*(*uint8)(unsafe.Add(a, uint32(l0+237))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0+240))) = F
	*(*int32)(unsafe.Add(a, uint32(l0+216))) = 4534
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	goto j
k:
	l = 0
	s = L - k
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[105]))))
	if ad != 0 {
		i = l
		goto a
	}
	ae = 0
	t = *(*int32)(unsafe.Add(a, _consts[106]))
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
	af = Fn12687(m, k, u, s)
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
	an = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[107]))))
	if an != 0 {
		j = o
		goto b
	}
	ao = 0
	z = *(*int32)(unsafe.Add(a, _consts[106]))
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
	ap = Fn12687(m, n, A, y)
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
func Fn8253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ae = Fn12685(m, F)
	a = m.M
	o = ae + 1
j:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(o) <= uint32(af-G) {
		goto k
	}
	ag = Fn8251(m, l2)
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
	g = Fn8252(m, l0, l1, I, 36)
	a = m.M
	if g == 0 {
		d = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if v == 0 {
		goto m
	}
	ai = Fn12685(m, v)
	a = m.M
	p = ai + 1
n:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(p) <= uint32(aj-J) {
		goto o
	}
	ak = Fn8251(m, l2)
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
	aC = Fn12685(m, C)
	a = m.M
	s = aC + 1
p:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(s) <= uint32(aD-Z) {
		goto q
	}
	aE = Fn8251(m, l2)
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
	aw = Fn8251(m, l2)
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
	am = Fn12685(m, k)
	a = m.M
	q = am + 1
u:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(q) <= uint32(an-N) {
		goto v
	}
	ao = Fn8251(m, l2)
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
	aq = Fn12685(m, z)
	a = m.M
	r = aq + 1
w:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(r) <= uint32(ar-R) {
		goto x
	}
	as = Fn8251(m, l2)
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
	az = Fn8251(m, l2)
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
func Fn8341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = Fn8251(m, l)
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
	aq = Fn8251(m, l)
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
	at = Fn8251(m, l)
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
func Fn8452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn8814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, aE, b, aF, g, x, aG, aH, O, aI, aJ, aK, P, aL, aM, aN int32
	var aO, n, y, z, aP, aQ, f, aR, Q, aS, aT, aU, R, S, aV, aW int32
	var A, aX, B, T, o, U, V, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var C, a7, d, W, a8, r, X, Y, Z, aa, a9, ab, D, ba, bb, ac int32
	var s, bc, bd, be, bf, i, ad, ae, bg, bh, bi, bj, t, af, bk, ag int32
	var c, bl, j, u, ah, bm, k, E, ai, bn, bo, bp, aj, ak, al, am int32
	var an, bq, F, ao, ap, aq, br, p, ar, G, bs, bt, as, at, au, bu int32
	var H, v, bv, bw, bx, by, bz, av, aw, l, I, ax, ay, J, K, h int32
	var bA, bB, w, e, bC, q, az, aA, bD, L, aB, bE, bF, bG int32
	var N, aC, bH, bI, bJ, bK, bL, bM, bN, bO int64
	_, _ = bE, bF
	aD = 0
	aE = m.G0
	b = aE - 112
	m.G0 = b
	aF = m.G0
	g = aF - 16
	m.G0 = g
	x = *(*int32)(unsafe.Add(a, _consts[108]))
	if aD < x {
		goto n
	}
	if x == -1 {
		goto o
	}
	aG = Fn4712(m)
	a = m.M
	aH = 0
	O = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if aG == aH {
		goto p
	}
	if O&255 == 3 {
		goto q
	}
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(aI)
	Fn11401(m, g+14)
	a = m.M
q:
	aJ = Fn4710(m)
	a = m.M
	if aJ != 0 {
		goto r
	}
s:
	aO = Fn11403(m)
	a = m.M
	n = aO
d:
	m.G0 = g + 16
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if aP == 3 {
		goto t
	}
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	if aR != Q {
		goto g
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = aS
	aU = Fn4272(m)
	a = m.M
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(R)
	if R == S {
		goto u
	}
	Fn4273(m, aU)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = aT
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aW == aV {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	N = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if N == 0 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = N
	A = *(*int32)(unsafe.Add(a, _consts[111]))
	if 2 < uint32(A) {
		goto w
	}
	aX = Fn11390(m, A)
	a = m.M
	o = aX
x:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = U + -1
	aC = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if U != 1 {
		goto y
	}
	Fn11391(m, o)
	a = m.M
y:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aC
	if N == aC {
		goto z
	}
v:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(V)
	aY = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = V
	aZ = Fn4272(m)
	a = m.M
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if a0 == 3 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0
	Fn11404(m, l0+28, f+8)
	a = m.M
A:
	Fn4273(m, aZ)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = aY
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if a2 == a1 {
		goto B
	}
	Fn8563(m)
	a = m.M
B:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a3 != 1 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a4 != 0 {
		goto h
	}
	m.G0 = f + 16
	C = l0 + 24
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	d = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
D:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if a8&2 == 0 {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+440)))
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		ab = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
	D = r
F:
	if D != 0 {
		goto G
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = bb + 88
	s = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ba
	if s == 0 {
		goto H
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = *(*int32)(unsafe.Add(a, _consts[112]))
	if bd == 2 {
		goto I
	}
	be = 0
	bf = m.G0
	i = bf - 16
	m.G0 = i
	ad = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = be
	ae = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 111
	bg = *(*int32)(unsafe.Add(a, _consts[112]))
	if bg != 2 {
		goto J
	}
	Fn4273(m, ae)
	a = m.M
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = ad
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if bi == bh {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = i + 16
I:
	bj = *(*int32)(unsafe.Add(a, _consts[113]))
	if bc == bj {
		goto K
	}
	t = b + 72
	af = 0
	bk = m.G0
	ag = 48
	c = bk - ag
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(af)
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bl)
	Fn11411(m, c+36, c+47)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = bK
	m.G0 = c + ag
L:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bm == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	E = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if E == 0 {
		goto M
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if ai == 0 {
		goto N
	}
	m.T0[ai].(func(*base.Module, int32))(m, E)
	a = m.M
N:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bn != 0 {
		Fn12726(m, E)
		a = m.M
	}
b:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al <= 1073741823 {
		goto O
	}
	h = 1
a:
	if n == 2 {
		goto P
	}
	bA = 0
	bB = m.G0
	w = bB - 16
	m.G0 = w
	e = *(*int32)(unsafe.Add(a, _consts[57]))
	if e == bA {
		goto Q
	}
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != bC {
		goto R
	}
	q = e + 100
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	Fn4760(m, e)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bD + -1
	L = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = L
	*(*int32)(unsafe.Add(a, _consts[13])) = L
	Fn4763(m, e, 1, L)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if e != aB+114856 {
		goto T
	}
	base.MemoryCopy(m, e, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(aB+3700))) = e
e:
	m.G0 = w + 16
P:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = bG + -1
	m.G0 = b + 112
	return h
r:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if O&255 == 3 {
		goto s
	}
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(aM)
	Fn11402(m, g+15)
	a = m.M
	aN = Fn11403(m)
	a = m.M
	n = aN
	goto d
o:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, g, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = x + 1
	P = 2
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aL == aK {
		n = P
		goto d
	}
	Fn8563(m)
	a = m.M
	n = P
	goto d
f:
	Fn2144(m, J)
	a = m.M
	h = K
	goto a
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		h = l
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ay
	if ay != 0 {
		h = l
		goto a
	}
	J = I
	K = l
	goto f
K:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a5 != 1 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a6 != 0 {
		goto k
	}
	C = l0 + 24
	goto C
h:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn11405(m, f, f+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn10203(m, f+8, 17063712, 20103702, 20103736)
	a = m.M
	goto l
w:
	B = A + -8
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
	if T <= -1 {
		goto l
	}
	o = B
	goto x
O:
	av = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	aw = 1
	if av != 0 {
		h = aw
		goto a
	}
	J = d
	K = aw
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto m
	}
	Fn2144(m, d)
	a = m.M
m:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4640))<<32 | base.I64_extend_i32_u(b+12)
	bq = Fn8682(m, z, y, 16780778, b+64)
	a = m.M
	if bq == 0 {
		goto U
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if ao <= 1073741823 {
		goto V
	}
	h = 1
	goto a
i:
	D = ab
	goto F
E:
	Y = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Z = Fn12692(m, Y, 46)
	a = m.M
	if Z != 0 {
		goto W
	}
	aa = Y
X:
	a9 = Fn3052(m, aa)
	a = m.M
	ab = a9
	goto i
W:
	aa = Z + 1
	goto X
H:
	j = b + 72
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto Y
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn11406(m, i+4)
	a = m.M
	goto j
Y:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ah)
	goto L
M:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[108]))
	if !(bo < bp) {
		Fn8601(m, k)
		a = m.M
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
	goto b
U:
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	p = Fn2152(m, br)
	a = m.M
	if p == 0 {
		goto Z
	}
	ar = b + 64
	Fn8802(m, ar, p)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4645))<<32 | base.I64_extend_i32_u(ar)
	G = Fn8682(m, z, y, 16780436, b+56)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if !(bs < 1) {
		bt = *(*int32)(unsafe.Add(a, uint32(b)+68))
		Fn12726(m, bt)
		a = m.M
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		l = G
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		l = G
		goto c
	}
	Fn2144(m, p)
	a = m.M
	l = G
	goto c
V:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ap
	aq = 1
	if ap == 0 {
		J = F
		K = aq
		goto f
	}
	h = aq
	goto a
Z:
	au = b + 72
	bu = m.G0
	H = bu - 16
	m.G0 = H
	v = Fn4125(m)
	a = m.M
	if v == 0 {
		goto aa
	}
	bv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bw = *(*int32)(unsafe.Add(a, _consts[112]))
	if bw == 2 {
		goto ab
	}
	Fn8564(m, H+15)
	a = m.M
ab:
	bx = *(*int32)(unsafe.Add(a, _consts[113]))
	if bv == bx {
		goto ac
	}
	Fn8565(m, au, v)
	a = m.M
ad:
	m.G0 = H + 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	bL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bO
	Fn8816(m, b+16)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bz = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, z, 19763858, 26)
	a = m.M
	l = bz
	goto c
ac:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn8566(m, au)
	a = m.M
	goto ad
R:
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	Fn4738(m, 16915629, 16901368, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if n != 1 {
		goto e
	}
	bE = Fn4272(m)
	a = m.M
	goto e
T:
	Fn2361(m, e)
	a = m.M
	goto e
}
func Fn8943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, ac, b, A, ad, ae, B, o, af, ag, ah, ai, h, C, D, aj int32
	var ak, al, am, p, E, an, F, c, ao, i, q, G, H, ap, aq, I int32
	var r, ar, as, at, au, j, J, K, av, aw, ax, ay, s, L, az, N int32
	var d, aA, k, t, O, l, u, aB, aC, aD, aE, P, aF, aG, g, Q int32
	var R, aH, aI, aJ, aK, v, w, S, aL, e, T, aM, aN, aO, U, V int32
	var f, x, W, X, aP, n, y, Y, aQ, aR, aS, Z, aa, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int64
	var ba, bb, ab, bc int64
	_ = aC
	z = 0
	ac = m.G0
	b = ac - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = Fn859(m, l1, b+8, -2147483646, z)
	a = m.M
	if A != 0 {
		goto g
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	B = ae + 88
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ad
	if o == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ag = *(*int32)(unsafe.Add(a, _consts[112]))
	if ag == 2 {
		goto i
	}
	ah = 0
	ai = m.G0
	h = ai - 16
	m.G0 = h
	C = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = ah
	D = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 143
	aj = *(*int32)(unsafe.Add(a, _consts[112]))
	if aj != 2 {
		goto j
	}
	Fn4273(m, D)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = C
	al = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if al == ak {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = h + 16
i:
	am = *(*int32)(unsafe.Add(a, _consts[113]))
	if af == am {
		goto k
	}
	p = b + 56
	E = 0
	an = m.G0
	F = 48
	c = an - F
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(E)
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ao)
	Fn11411(m, c+36, c+47)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aX
	m.G0 = c + F
	aY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
l:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	H = Fn2153(m, l2)
	a = m.M
	if H != 0 {
		f = H
		goto a
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	I = aq + 88
	r = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ap
	if r == 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)+4))
	as = *(*int32)(unsafe.Add(a, _consts[112]))
	if as == 2 {
		goto n
	}
	at = 0
	au = m.G0
	j = au - 16
	m.G0 = j
	J = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = at
	K = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 143
	av = *(*int32)(unsafe.Add(a, _consts[112]))
	if av != 2 {
		goto o
	}
	Fn4273(m, K)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = J
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if ax == aw {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = j + 16
n:
	ay = *(*int32)(unsafe.Add(a, _consts[113]))
	if ar == ay {
		goto p
	}
	s = b + 104
	L = 0
	az = m.G0
	N = 48
	d = az - N
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(L)
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aA)
	Fn11411(m, d+36, d+47)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = a9
	m.G0 = d + N
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+128))
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aC = 0
	ba = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ba
	aD = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 143
	if aD == 2 {
		v = 20503916
		goto r
	}
	aE = 20503912
	P = b + 16
	aF = 0
	aG = m.G0
	g = aG - 32
	m.G0 = g
	Q = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = aF
	R = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Q
	aH = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aH
	bb = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bb
	aI = *(*int32)(unsafe.Add(a, _consts[115]))
	if aI != 2 {
		goto s
	}
	Fn4273(m, R)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = Q
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aK == aJ {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = g + 32
	v = 20503916
r:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < S {
		e = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = S + 1
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	e = aL
t:
	if aB == 0 {
		f = e
		goto a
	}
	if u == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T == 0 {
		goto v
	}
	m.T0[T].(func(*base.Module, int32))(m, u)
	a = m.M
v:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aM == 0 {
		f = e
		goto a
	}
	Fn12726(m, u)
	a = m.M
	f = e
a:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	ab = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4658))<<(uint(ab)%64) | base.I64_extend_i32_u(b+48)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4643))<<(uint(ab)%64) | base.I64_extend_i32_u(b+92)
	Fn8591(m, b+4, 16780246, b+16)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	if X != 0 {
		goto f
	}
	Fn2144(m, x)
	a = m.M
f:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if Y == 0 {
		goto x
	}
	m.T0[Y].(func(*base.Module, int32))(m, y)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aQ != 0 {
		Fn12726(m, y)
		a = m.M
	}
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aT
	bc = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
y:
	m.G0 = b + 144
	return
p:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	goto y
h:
	i = b + 16
	q = Fn12722(m, 8)
	a = m.M
	if q != 0 {
		goto z
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11406(m, h+4)
	a = m.M
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(q))) = 19765396
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(G)
	goto l
m:
	k = b + 104
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto A
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11406(m, j+4)
	a = m.M
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(O)
	goto q
s:
	Fn8670(m, aE, g+8)
	a = m.M
	goto e
u:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[108]))
	if !(aN < aO) {
		Fn8601(m, l)
		a = m.M
		f = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		f = e
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		f = e
		goto a
	}
	Fn2144(m, l)
	a = m.M
	f = e
	goto a
w:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[108]))
	if !(aR < aS) {
		Fn8601(m, n)
		a = m.M
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto b
}
func Fn8966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, R, b, S, T, x, y, q, z, c, U, V, A, B, r, C int32
	var e, j, W, d, D, s, X, E, Y, Z, aa, F, G, t, H, I int32
	var J, ab, ac, ad, o, ae, K, L, N, k, l, O, v, af, p, ag int32
	var w, u, f, g, h, i, P int32
	var Q, ah int64
	n = 0
	R = m.G0
	b = R - 48
	m.G0 = b
	if l1&255 != 1 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < x {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = x + 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < y {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = y + 1
g:
	q = Fn12723(m, 8)
	a = m.M
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(q))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O == 0 {
		goto j
	}
	m.T0[O].(func(*base.Module, int32))(m, l)
	a = m.M
j:
	v = 0
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if af == v {
		f = v
		g = l
		goto a
	}
	Fn12726(m, l)
	a = m.M
	f = v
	g = l
a:
	h = f
	i = g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 48
	return
k:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if ac&32 != 0 {
		goto m
	}
	ad = 0
	o = *(*int32)(unsafe.Add(a, _consts[116]))
	if 1073741824 <= o {
		h = ad
		i = n
		goto b
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = o + 1
	if o == 1073741823 {
		h = ae
		i = n
		goto b
	}
	K = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = o
	if o != 0 {
		f = K
		g = n
		goto a
	}
	Fn2144(m, 20190240)
	a = m.M
	f = K
	g = n
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if z != 2 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+87)))
	if V&32 != 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, _consts[116]))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = A + 1
p:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
q:
	r = Fn12723(m, 8)
	a = m.M
	if r == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	goto c
r:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if aa&32 != 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, _consts[116]))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = F + 1
t:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
u:
	t = Fn12723(m, 8)
	a = m.M
	if t == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
n:
	P = 16
	j = b + P
	W = m.G0
	d = W - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	Q = base.I64_extend_i32_u(int32(4630)) << 32
	D = 12
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Q | base.I64_extend_i32_u(d+D)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Q | base.I64_extend_i32_u(d+8)
	Fn8591(m, d+36, 16778685, d+P)
	a = m.M
	s = Fn12722(m, D)
	a = m.M
	if s != 0 {
		goto v
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
w:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if e != 20198636 {
		goto r
	}
	h = c
	i = 0
	goto b
x:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Y != 0 {
		goto c
	}
	f = 0
	g = n
	goto a
v:
	X = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = X
	ah = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(s))) = ah
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765564
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(E)
	m.G0 = d + 48
	goto x
s:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		h = c
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	h = c
	i = e
	goto b
m:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(N <= 1073741823) {
		h = l2
		i = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
	h = l2
	i = L
	goto b
i:
	p = 0
	ag = *(*int32)(unsafe.Add(a, _consts[108]))
	if !(p < ag) {
		Fn8601(m, k)
		a = m.M
		f = p
		g = l
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		f = p
		g = w
		goto a
	}
	u = w + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	if u != 0 {
		f = p
		g = u
		goto a
	}
	Fn2144(m, k)
	a = m.M
	f = p
	g = u
	goto a
}
func Fn9052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ar, b, as, o, j, at, e, p, Q, R, au, S, T, q, r, av int32
	var aw, ax, ay, az, s, U, aA, aB, aC, V, c, t, u, W, v, w int32
	var k, X, i, aD, aE, aF, l, aG, n, aH, f, x, Y, Z, aI, aa int32
	var ab, y, z, aJ, aK, aL, aM, aN, A, aO, aP, aQ, aR, aS, B, aT int32
	var aU, aV, C, ac, ad, aW, g, D, ae, af, aX, ag, ah, E, F, aY int32
	var aZ, a0, a1, a2, G, a3, H, a4, a5, ai, a6, a7, a8, d, a9, I int32
	var aj, ak, ba, h, J, al, am, bb, an, ao, K, L, bc, bd, be, bf int32
	var bg, N, bh, ap, bi, O, bj int32
	var P, bk, bl, aq int64
	ar = m.G0
	b = ar - 64
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if as != o {
		s = o
		goto b
	}
	j = 1
	at = m.G0
	e = at - 16
	m.G0 = e
	p = j + o
	if uint32(j) <= uint32(p) {
		goto l
	}
	Q = 0
	Fn8633(m, Q, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = 34
	*(*uint8)(unsafe.Add(a, uint32(aA+s))) = uint8(aB)
	aC = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	V = U
	c = 0
	t = l2
m:
	u = 0
n:
	W = t + u
	if W == l2+l3 {
		goto o
	}
	v = u + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[117]))))
	if k == 0 {
		u = v
		goto n
	}
	X = c + v
	i = X + -1
	if uint32(i) <= uint32(c) {
		goto p
	}
	if uint32(l3) < uint32(i) {
		goto a
	}
	if c != 0 {
		goto q
	}
r:
	if i == l3 {
		goto s
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(l2+i))))
	if aR <= -65 {
		goto a
	}
s:
	Fn9154(m, b, l1, l2+c, i-c)
	a = m.M
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aS != 255 {
		goto c
	}
p:
	B = k + -92
	if 25 < uint32(B) {
		goto d
	}
	if int32(1)<<(uint(B)%32)&21234753 != 0 {
		goto e
	}
	if B != 25 {
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[118]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>4))+uint32(_consts[118]))))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 5 < uint32(aV-C) {
		G = C
		goto f
	}
	ac = 6
	ad = 1
	aW = m.G0
	g = aW - 16
	m.G0 = g
	D = ac + C
	if uint32(ac) <= uint32(D) {
		goto t
	}
	ae = 0
	Fn8633(m, ae, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = az
	goto b
l:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = 8
	T = R << 1
	if uint32(p) < uint32(T) {
		goto v
	}
	q = p
w:
	if uint32(q) < uint32(S) {
		goto x
	}
	r = q
y:
	Fn8635(m, e+4, R, au, r, j, j)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if av != 1 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, aw, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	q = T
	goto w
x:
	r = S
	goto y
z:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ay
	m.G0 = e + 16
	goto u
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	bj = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bj)
	V = O
	c = X
	t = t + v
	goto m
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(a9-I) {
		N = I
		goto h
	}
	aj = 2
	ak = 1
	ba = m.G0
	h = ba - 16
	m.G0 = h
	J = aj + I
	if uint32(aj) <= uint32(J) {
		goto A
	}
	al = 0
	Fn8633(m, al, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if k == 34 {
		goto e
	}
	Fn8594(m, 19779544, 81, 19579000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a8 = m.G0
	d = a8 - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	aq = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aq)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aq)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn11158(m, l2, l3, c, i, 19578984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 64
	return
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	a4 = Fn9132(m, b+24, b+44)
	a = m.M
	if a4 != 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	bk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	if P&255 != 3 {
		goto C
	}
	ai = base.I32_wrap_i64(int64(uint64(P) >> 32))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.T0[a6].(func(*base.Module, int32))(m, ai)
	a = m.M
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a7
	bl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto i
j:
	Fn11158(m, l2, l3, c, l3, 19579016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(l2+c))))
	if -65 < aQ {
		goto r
	}
	goto a
o:
	if l3 == c {
		l = V
		goto D
	}
	if c == 0 {
		goto E
	}
	if uint32(l3) <= uint32(c) {
		goto j
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(l2+c))))
	if aD <= -65 {
		goto j
	}
E:
	Fn9154(m, b, l1, l2+c, l3-c)
	a = m.M
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aE != 255 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = aF
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG != l {
		A = l
		goto k
	}
	n = 1
	aH = m.G0
	f = aH - 16
	m.G0 = f
	x = n + l
	if uint32(n) <= uint32(x) {
		goto F
	}
	Y = 0
	Fn8633(m, Y, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = 34
	*(*uint8)(unsafe.Add(a, uint32(aO+A))) = uint8(aP)
	goto i
G:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = aN
	goto k
F:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = 8
	ab = Z << 1
	if uint32(x) < uint32(ab) {
		goto H
	}
	y = x
I:
	if uint32(y) < uint32(aa) {
		goto J
	}
	z = y
K:
	Fn8635(m, f+4, Z, aI, z, n, n)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aJ != 1 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aK, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	y = ab
	goto I
J:
	z = aa
	goto K
L:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aM
	m.G0 = f + 16
	goto G
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = a3 + G
	*(*uint8)(unsafe.Add(a, uint32(H)+5)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(H))) = 808482140
	O = G + 6
	goto g
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = a2
	goto f
t:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = 8
	ah = af << 1
	if uint32(D) < uint32(ah) {
		goto N
	}
	E = D
O:
	if uint32(E) < uint32(ag) {
		goto P
	}
	F = E
Q:
	Fn8635(m, g+4, af, aX, F, ad, ad)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aY != 1 {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, aZ, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	E = ah
	goto O
P:
	F = ag
	goto Q
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a1
	m.G0 = g + 16
	goto M
h:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = bh + N
	*(*uint8)(unsafe.Add(a, uint32(ap)+1)) = uint8(k)
	bi = 92
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bi)
	O = N + 2
	goto g
S:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = bg
	goto h
A:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = 8
	ao = am << 1
	if uint32(J) < uint32(ao) {
		goto T
	}
	K = J
U:
	if uint32(K) < uint32(an) {
		goto V
	}
	L = K
W:
	Fn8635(m, h+4, am, bb, L, ak, ak)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bc != 1 {
		goto X
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, bd, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	K = ao
	goto U
V:
	L = an
	goto W
X:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bf
	m.G0 = h + 16
	goto S
}
func Fn9121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ar, b, as, o, j, at, e, p, Q, R, au, S, T, q, r, av int32
	var aw, ax, ay, az, s, U, aA, aB, aC, V, c, t, u, W, v, w int32
	var k, X, i, aD, aE, aF, l, aG, n, aH, f, x, Y, Z, aI, aa int32
	var ab, y, z, aJ, aK, aL, aM, aN, A, aO, aP, aQ, aR, aS, B, aT int32
	var aU, aV, C, ac, ad, aW, g, D, ae, af, aX, ag, ah, E, F, aY int32
	var aZ, a0, a1, a2, G, a3, H, a4, a5, ai, a6, a7, a8, d, a9, I int32
	var aj, ak, ba, h, J, al, am, bb, an, ao, K, L, bc, bd, be, bf int32
	var bg, N, bh, ap, bi, O, bj int32
	var P, bk, bl, aq int64
	ar = m.G0
	b = ar - 64
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if as != o {
		s = o
		goto b
	}
	j = 1
	at = m.G0
	e = at - 16
	m.G0 = e
	p = j + o
	if uint32(j) <= uint32(p) {
		goto l
	}
	Q = 0
	Fn8633(m, Q, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = s + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = 34
	*(*uint8)(unsafe.Add(a, uint32(aA+s))) = uint8(aB)
	aC = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	V = U
	c = 0
	t = l2
m:
	u = 0
n:
	W = t + u
	if W == l2+l3 {
		goto o
	}
	v = u + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[117]))))
	if k == 0 {
		u = v
		goto n
	}
	X = c + v
	i = X + -1
	if uint32(i) <= uint32(c) {
		goto p
	}
	if uint32(l3) < uint32(i) {
		goto a
	}
	if c != 0 {
		goto q
	}
r:
	if i == l3 {
		goto s
	}
	aR = int32(*(*int8)(unsafe.Add(a, uint32(l2+i))))
	if aR <= -65 {
		goto a
	}
s:
	Fn9154(m, b, l1, l2+c, i-c)
	a = m.M
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aS != 255 {
		goto c
	}
p:
	B = k + -92
	if 25 < uint32(B) {
		goto d
	}
	if int32(1)<<(uint(B)%32)&21234753 != 0 {
		goto e
	}
	if B != 25 {
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[118]))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>4))+uint32(_consts[118]))))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 5 < uint32(aV-C) {
		G = C
		goto f
	}
	ac = 6
	ad = 1
	aW = m.G0
	g = aW - 16
	m.G0 = g
	D = ac + C
	if uint32(ac) <= uint32(D) {
		goto t
	}
	ae = 0
	Fn8633(m, ae, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = az
	goto b
l:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = 8
	T = R << 1
	if uint32(p) < uint32(T) {
		goto v
	}
	q = p
w:
	if uint32(q) < uint32(S) {
		goto x
	}
	r = q
y:
	Fn8635(m, e+4, R, au, r, j, j)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if av != 1 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, aw, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	q = T
	goto w
x:
	r = S
	goto y
z:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ay
	m.G0 = e + 16
	goto u
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	bj = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bj)
	V = O
	c = X
	t = t + v
	goto m
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint32(a9-I) {
		N = I
		goto h
	}
	aj = 2
	ak = 1
	ba = m.G0
	h = ba - 16
	m.G0 = h
	J = aj + I
	if uint32(aj) <= uint32(J) {
		goto A
	}
	al = 0
	Fn8633(m, al, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if k == 34 {
		goto e
	}
	Fn8594(m, 19779544, 81, 19579000)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a8 = m.G0
	d = a8 - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	aq = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aq)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aq)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn11158(m, l2, l3, c, i, 19578984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = b + 64
	return
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	a4 = Fn9132(m, b+24, b+44)
	a = m.M
	if a4 != 0 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	bk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	if P&255 != 3 {
		goto C
	}
	ai = base.I32_wrap_i64(int64(uint64(P) >> 32))
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	m.T0[a6].(func(*base.Module, int32))(m, ai)
	a = m.M
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a7
	bl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	goto i
j:
	Fn11158(m, l2, l3, c, l3, 19579016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(l2+c))))
	if -65 < aQ {
		goto r
	}
	goto a
o:
	if l3 == c {
		l = V
		goto D
	}
	if c == 0 {
		goto E
	}
	if uint32(l3) <= uint32(c) {
		goto j
	}
	aD = int32(*(*int8)(unsafe.Add(a, uint32(l2+c))))
	if aD <= -65 {
		goto j
	}
E:
	Fn9154(m, b, l1, l2+c, l3-c)
	a = m.M
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aE != 255 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = aF
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG != l {
		A = l
		goto k
	}
	n = 1
	aH = m.G0
	f = aH - 16
	m.G0 = f
	x = n + l
	if uint32(n) <= uint32(x) {
		goto F
	}
	Y = 0
	Fn8633(m, Y, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = 34
	*(*uint8)(unsafe.Add(a, uint32(aO+A))) = uint8(aP)
	goto i
G:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = aN
	goto k
F:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = 8
	ab = Z << 1
	if uint32(x) < uint32(ab) {
		goto H
	}
	y = x
I:
	if uint32(y) < uint32(aa) {
		goto J
	}
	z = y
K:
	Fn8635(m, f+4, Z, aI, z, n, n)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aJ != 1 {
		goto L
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, aK, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	y = ab
	goto I
J:
	z = aa
	goto K
L:
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aM
	m.G0 = f + 16
	goto G
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = a3 + G
	*(*uint8)(unsafe.Add(a, uint32(H)+5)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(H))) = 808482140
	O = G + 6
	goto g
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = a2
	goto f
t:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = 8
	ah = af << 1
	if uint32(D) < uint32(ah) {
		goto N
	}
	E = D
O:
	if uint32(E) < uint32(ag) {
		goto P
	}
	F = E
Q:
	Fn8635(m, g+4, af, aX, F, ad, ad)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aY != 1 {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, aZ, a0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	E = ah
	goto O
P:
	F = ag
	goto Q
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a1
	m.G0 = g + 16
	goto M
h:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = bh + N
	*(*uint8)(unsafe.Add(a, uint32(ap)+1)) = uint8(k)
	bi = 92
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bi)
	O = N + 2
	goto g
S:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = bg
	goto h
A:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = 8
	ao = am << 1
	if uint32(J) < uint32(ao) {
		goto T
	}
	K = J
U:
	if uint32(K) < uint32(an) {
		goto V
	}
	L = K
W:
	Fn8635(m, h+4, am, bb, L, ak, ak)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bc != 1 {
		goto X
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, bd, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	K = ao
	goto U
V:
	L = an
	goto W
X:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bf
	m.G0 = h + 16
	goto S
}
func Fn9171(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, b, L, av, N, aw, ax, C, x, y, ay, s, D, O, P, az int32
	var Q, R, E, F, aA, aB, aC, aD, aE, G, aF, aG, aH, aI, aJ, H int32
	var t, aK, aL, S, c, k, aM, d, T, aN, aO, I, u, aP, aQ, U int32
	var e, l, aR, f, V, aS, aT, aU, z, aV, aW, aX, J, v, aY, aZ int32
	var W, g, n, a0, h, X, a1, a2, K, w, a3, a4, Y, i, o, a5 int32
	var j, Z, a6, a7, a8, A, a9, ba, B, bb, p, bc, q, bd, r int32
	var be, bf, bg, bh, aa, ab, bi, ac, ad, ae, bj, bk, bl, bm, bn, af int64
	var ag, ah, bo, bp, ai, bq, aj, ak, al, br, bs, bt, bu, bv, am, an int64
	var ao, bw, bx, ap, by, aq, ar, as int64
	var at float64
	au = m.G0
	b = au - 128
	m.G0 = b
	Fn8848(m, b+56, l2)
	a = m.M
	L = 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if av != L {
		goto h
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bh
	B = L
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 128
	return
i:
	bd = m.G0
	r = bd - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(r))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 127
	as = 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(as)%64) | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(as)%64) | base.I64_extend_i32_u(r)
	Fn8594(m, 16780435, r+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bc = m.G0
	q = bc - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 127
	ar = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ar)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ar)%64) | base.I64_extend_i32_u(q)
	Fn8594(m, 16780435, q+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bb = m.G0
	p = bb - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(p))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 127
	aq = 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aq)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aq)%64) | base.I64_extend_i32_u(p)
	Fn8594(m, 16780435, p+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	aa = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	switch l1 & 255 {
	default:
	case 1:
		goto k
	case 2:
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(b+24)
	aw = Fn8682(m, b+108, 19618064, 16780778, b+96)
	a = m.M
	if aw != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ax != C {
		G = C
		goto g
	}
	x = b + 108
	y = 1
	ay = m.G0
	s = ay - 16
	m.G0 = s
	D = y + C
	if uint32(y) <= uint32(D) {
		goto m
	}
	O = 0
	Fn8633(m, O, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aX != 1 {
		goto n
	}
	J = b + 48
	v = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	aY = base.I32_rem_u_s(v, int32(100))
	if aY == 0 {
		goto o
	}
	W = v & 3
p:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	n = base.B2i32(W == 0)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	switch a0 + -1 {
	case 0:
		h = g
		goto a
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
	case 8:
		goto x
	case 9:
		goto y
	case 10:
		goto z
	default:
	}
	h = n + g + 334
a:
	aj = base.I64_extend_i32_u(v)
	if v != 0 {
		goto A
	}
	al = 0
B:
	br = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	ap = (aj*365+base.I64_extend_i32_u(h+-1)&65535+al)*86400 + -62167219200 - br + bs*3600 + bt*60 + bu
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 96
	at = float64(1000)
	a9 = Fn9185(m, b+108, base.F64_add(base.F64_mul(base.F64_convert_i64_s(ap), at), base.F64_div(base.F64_convert_i32_u(a8), at)), A, A)
	a = m.M
	if a9 != 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba
	by = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = by
	B = A
	goto e
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aJ != 1 {
		goto D
	}
	H = b + 48
	t = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aK = base.I32_rem_u_s(t, int32(100))
	if aK == 0 {
		goto E
	}
	S = t & 3
F:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(H)+3)))
	k = base.B2i32(S == 0)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	switch aM + -1 {
	case 0:
		d = c
		goto b
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto J
	case 5:
		goto K
	case 6:
		goto L
	case 7:
		goto M
	case 8:
		goto N
	case 9:
		goto O
	case 10:
		goto P
	default:
	}
	d = k + c + 334
b:
	ac = base.I64_extend_i32_u(t)
	if t != 0 {
		goto Q
	}
	ae = 0
R:
	bj = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	ai = (ac*365+base.I64_extend_i32_u(d+-1)&65535+ae)*86400 + -62167219200 - bj + bk*3600 + bl*60 + bm
S:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 96
	aV = Fn9185(m, b+108, base.F64_add(base.F64_div(base.F64_convert_i32_u(aU), float64(1e+06)), base.F64_convert_i64_s(ai)), z, z)
	a = m.M
	if aV != 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW
	bq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bq
	B = z
	goto e
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aG = 84
	*(*uint8)(unsafe.Add(a, uint32(aF+G))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G + 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(b+8)
	aH = Fn8682(m, b+108, 19618064, 16780778, b+96)
	a = m.M
	if aH != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI
	bi = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bi
	B = 0
	goto e
T:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	G = aE
	goto g
m:
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	az = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Q = 8
	R = P << 1
	if uint32(D) < uint32(R) {
		goto U
	}
	E = D
V:
	if uint32(E) < uint32(Q) {
		goto W
	}
	F = E
X:
	Fn8635(m, s+4, P, az, F, y, y)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aA != 1 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn8633(m, aB, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	E = R
	goto V
W:
	F = Q
	goto X
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = F
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aD
	m.G0 = s + 16
	goto T
D:
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	I = b + 48
	u = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	aP = base.I32_rem_u_s(u, int32(100))
	if aP == 0 {
		goto Z
	}
	U = u & 3
aa:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	l = base.B2i32(U == 0)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	switch aR + -1 {
	case 0:
		f = e
		goto c
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	case 8:
		goto ai
	case 9:
		goto aj
	case 10:
		goto ak
	default:
	}
	f = l + e + 334
c:
	af = base.I64_extend_i32_u(u)
	if u != 0 {
		goto al
	}
	ah = 0
am:
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	ai = bn*3600 + ((af*365+base.I64_extend_i32_u(f+-1)&65535+ah)*86400 + -62167219200) + bo*60 + bp
	goto S
E:
	aL = base.I32_rem_u_s(t, int32(400))
	S = aL
	goto F
P:
	d = k + c + 304
	goto b
O:
	d = k + c + 273
	goto b
N:
	d = k + c + 243
	goto b
M:
	d = k + c + 212
	goto b
L:
	d = k + c + 181
	goto b
K:
	d = k + c + 151
	goto b
J:
	d = k + c + 120
	goto b
I:
	d = k + c + 90
	goto b
H:
	d = k + c + 59
	goto b
G:
	d = c + 31
	goto b
Q:
	ad = ac + -1
	T = base.I32_wrap_i64(ad) & 65535
	aN = base.I32_div_u_s(T, int32(100))
	aO = base.I32_div_u_s(T, int32(400))
	ae = int64(uint64(ad)>>2) - base.I64_extend_i32_u(aN) + base.I64_extend_i32_u(aO) + 1
	goto R
Z:
	aQ = base.I32_rem_u_s(u, int32(400))
	U = aQ
	goto aa
ak:
	f = l + e + 304
	goto c
aj:
	f = l + e + 273
	goto c
ai:
	f = l + e + 243
	goto c
ah:
	f = l + e + 212
	goto c
ag:
	f = l + e + 181
	goto c
af:
	f = l + e + 151
	goto c
ae:
	f = l + e + 120
	goto c
ad:
	f = l + e + 90
	goto c
ac:
	f = l + e + 59
	goto c
ab:
	f = e + 31
	goto c
al:
	ag = af + -1
	V = base.I32_wrap_i64(ag) & 65535
	aS = base.I32_div_u_s(V, int32(100))
	aT = base.I32_div_u_s(V, int32(400))
	ah = int64(uint64(ag)>>2) - base.I64_extend_i32_u(aS) + base.I64_extend_i32_u(aT) + 1
	goto am
n:
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	K = b + 48
	w = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	a3 = base.I32_rem_u_s(w, int32(100))
	if a3 == 0 {
		goto an
	}
	Y = w & 3
ao:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(K)+3)))
	o = base.B2i32(Y == 0)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	switch a5 + -1 {
	case 0:
		j = i
		goto d
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	case 5:
		goto at
	case 6:
		goto au
	case 7:
		goto av
	case 8:
		goto aw
	case 9:
		goto ax
	case 10:
		goto ay
	default:
	}
	j = o + i + 334
d:
	am = base.I64_extend_i32_u(w)
	if w != 0 {
		goto az
	}
	ao = 0
aA:
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	ap = bv*3600 + ((am*365+base.I64_extend_i32_u(j+-1)&65535+ao)*86400 + -62167219200) + bw*60 + bx
	goto C
o:
	aZ = base.I32_rem_u_s(v, int32(400))
	W = aZ
	goto p
z:
	h = n + g + 304
	goto a
y:
	h = n + g + 273
	goto a
x:
	h = n + g + 243
	goto a
w:
	h = n + g + 212
	goto a
v:
	h = n + g + 181
	goto a
u:
	h = n + g + 151
	goto a
t:
	h = n + g + 120
	goto a
s:
	h = n + g + 90
	goto a
r:
	h = n + g + 59
	goto a
q:
	h = g + 31
	goto a
A:
	ak = aj + -1
	X = base.I32_wrap_i64(ak) & 65535
	a1 = base.I32_div_u_s(X, int32(100))
	a2 = base.I32_div_u_s(X, int32(400))
	al = int64(uint64(ak)>>2) - base.I64_extend_i32_u(a1) + base.I64_extend_i32_u(a2) + 1
	goto B
an:
	a4 = base.I32_rem_u_s(w, int32(400))
	Y = a4
	goto ao
ay:
	j = o + i + 304
	goto d
ax:
	j = o + i + 273
	goto d
aw:
	j = o + i + 243
	goto d
av:
	j = o + i + 212
	goto d
au:
	j = o + i + 181
	goto d
at:
	j = o + i + 151
	goto d
as:
	j = o + i + 120
	goto d
ar:
	j = o + i + 90
	goto d
aq:
	j = o + i + 59
	goto d
ap:
	j = i + 31
	goto d
az:
	an = am + -1
	Z = base.I32_wrap_i64(an) & 65535
	a6 = base.I32_div_u_s(Z, int32(100))
	a7 = base.I32_div_u_s(Z, int32(400))
	ao = int64(uint64(an)>>2) - base.I64_extend_i32_u(a6) + base.I64_extend_i32_u(a7) + 1
	goto aA
}
func Fn9323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var y, b, z, A, B, C, j, k, D, E, F, G, H, g, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, c, l, n, h, d, o, p, q int32
	var r, s, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, e, t int32
	var u, aL, aM, aN, aO, aP, aQ, aR, aS, aT, i, v, w, aU, f, x int32
	var aV, aW, aX, aY int64
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	if l4 != l6 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, l1, l2)
	a = m.M
	if C != 0 {
		c = 1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if D&128 == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 19630306, 3)
	a = m.M
	if H != 0 {
		c = 1
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	I = Fn9216(m, b, k, j)
	a = m.M
	if I != 0 {
		c = g
		goto a
	}
	J = Fn9216(m, b, 19776222, 2)
	a = m.M
	if J != 0 {
		c = g
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l5)))
	L = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, K, b+16)
	a = m.M
	if O != 0 {
		c = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630309, 2)
	a = m.M
	c = S
a:
	l = 12
	n = l4 + -1
	h = l3 + l
	d = l5 + l
	o = c
g:
	if o&1 != 0 {
		goto b
	}
	p = -4
	q = d + p
	r = *(*int32)(unsafe.Add(a, uint32(h+p)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aj&128 != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, 19774836, 2)
	a = m.M
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, r, s)
	a = m.M
	if ar != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, 19776222, 2)
	a = m.M
	if av != 0 {
		e = 1
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, aw, l0)
	a = m.M
	e = az
c:
	t = 8
	u = n + -1
	if u != 0 {
		n = u
		h = h + t
		d = d + t
		o = e
		goto g
	}
	if e != 0 {
		i = 1
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aL&128 != 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aM, 19630533, 2)
	a = m.M
	i = aP
d:
	m.G0 = b + 32
	return i
e:
	v = 0
	w = 16
	aU = m.G0
	f = aU - w
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	x = 19630168
	Fn9160(m, v, f+8, x, f+12, x, v, l4, 19630736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 19630303, 3)
	a = m.M
	if W != 0 {
		c = 1
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, k, j)
	a = m.M
	if aa != 0 {
		c = 1
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, 19776222, 2)
	a = m.M
	if ae != 0 {
		c = 1
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l5)))
	ag = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, af, l0)
	a = m.M
	c = ai
	goto a
b:
	e = 1
	goto c
h:
	aX = *(*int64)(unsafe.Add(a, uint32(l0)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aA)
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	aB = Fn9216(m, b, r, s)
	a = m.M
	if aB != 0 {
		goto b
	}
	aC = Fn9216(m, b, 19776222, 2)
	a = m.M
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, aD, b+16)
	a = m.M
	if aG != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, aH, 19630309, 2)
	a = m.M
	e = aK
	goto c
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, aQ, 19774971, 1)
	a = m.M
	i = aT
	goto d
}
func Fn9693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aO, b, H, aP, aQ, S, aR, aS, aT, e, I, aU, h, J, aV, aW int32
	var aX, T, U, j, aY, V, W, aZ, X, a0, Y, Z, a1, aa, ab, ac int32
	var a2, r, ad, ae, af, v, w, s, a3, ag, a4, a5, ah, k, a6, a7 int32
	var a8, a9, l, ai, aj, ba, bb, bc, bd, x, ak, be, al, c, bf, n int32
	var y, am, an, o, ao, K, bg, t, z, A, bh, ap, aq, ar, f, as int32
	var at, B, d, bi, g, bj, bk, au, av, C, aw, ax, ay, L, i, D int32
	var N, O, bl, p, P, bm, E, bn, az, bo, bp, bq, aA, aB, aC, aD int32
	var br, aE, aF, aG, aH, q, aI, Q, bs, u, F, G, bt, aJ, aK, aL int32
	var bu, bv, bw, bx, aM, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, R int64
	var bI, bJ, aN, bK int64
	_ = a1
	aO = m.G0
	b = aO - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l1 == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if -1 < l3 {
		goto o
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aQ, 16907809)
	a = m.M
	e = aP
c:
	if e == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	I = b + 32
	aU = m.G0
	h = aU - 16
	m.G0 = h
	J = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if J == 20193232 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(J+84)))
	if aV&536870912 != 0 {
		goto d
	}
	aW = Fn2627(m, J, 20193232)
	a = m.M
	if aW != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	s = -1
g:
	m.G0 = h + 16
	if s < 0 {
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s != 0 {
		goto r
	}
	ag = 0
s:
	f = ag
h:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	if 0 <= s {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	B = b + 80
	bz = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bC
a:
	m.G0 = b + 160
	return
u:
	Fn8570(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aM = base.I64_extend_i32_u(int32(4606)) << 32
	an = 16
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM | base.I64_extend_i32_u(b+an)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM | base.I64_extend_i32_u(b+24)
	o = l0 + 8
	ao = 16787275
	K = b + 32
	bg = m.G0
	t = bg - an
	m.G0 = t
	if K&1 == 0 {
		goto v
	}
	z = Fn12722(m, 8)
	a = m.M
	if z == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ao
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = int32(uint32(K) >> 1)
	ap = 19578072
	aq = z
x:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(ar)
	m.G0 = t + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
o:
	if l2 != 0 {
		S = 0
		aR = Fn3050(m, l2, l3, 1, S, S)
		a = m.M
		e = aR
		goto c
	}
	if l3 == 0 {
		e = 20275416
		goto c
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aT, 16907861)
	a = m.M
	e = aS
	goto c
q:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = a5 + 88
	k = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4
	if k == 0 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, _consts[112]))
	if a7 == 2 {
		goto z
	}
	a8 = 0
	a9 = m.G0
	l = a9 - 16
	m.G0 = l
	ai = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = a8
	aj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 159
	ba = *(*int32)(unsafe.Add(a, _consts[112]))
	if ba != 2 {
		goto A
	}
	Fn4273(m, aj)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = ai
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if bc == bb {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = l + 16
z:
	bd = *(*int32)(unsafe.Add(a, _consts[113]))
	if a6 == bd {
		goto u
	}
	x = b + 80
	ak = 0
	be = m.G0
	al = 48
	c = be - al
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ak)
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bf)
	Fn11411(m, c+36, c+47)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(x))) = bx
	m.G0 = c + al
	f = k
	goto h
d:
	aX = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aX != 20225472 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if T != -1 {
		ac = T
		goto k
	}
B:
	U = Fn2165(m, e)
	a = m.M
	if U != -1 {
		ac = U
		goto k
	}
	j = Fn4125(m)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(j+4)))
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	if aY == V {
		goto C
	}
	Fn4105(m, j)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	s = -1
	goto g
k:
	a2 = Fn1781(m, H, e, ac, h+12)
	a = m.M
	if a2 != -3 {
		goto D
	}
	v = 0
	w = -1
f:
	*(*int32)(unsafe.Add(a, uint32(I))) = v
	s = w
	goto g
C:
	W = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if W != 20193232 {
		goto E
	}
	Y = 17036955
	Z = V
F:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	a1 = Fn4103(m, Z, Y, h)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
	goto e
E:
	aZ = Fn2627(m, W, 20193232)
	a = m.M
	if aZ != 0 {
		goto G
	}
	X = 17036996
H:
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = X
	Z = a0
	goto F
G:
	X = 17036955
	goto H
D:
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if r == 0 {
		ad = 0
		v = ad
		w = ad
		goto f
	}
	ae = 1
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		v = r
		w = ae
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
	v = r
	w = ae
	goto f
r:
	ag = a3
	goto s
y:
	n = b + 80
	y = Fn12722(m, 8)
	a = m.M
	if y != 0 {
		goto I
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11406(m, l+4)
	a = m.M
	goto j
J:
	f = k
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(y))) = 19765396
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(am)
	goto J
K:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8591(m, t+4, ao, K)
	a = m.M
	A = Fn12722(m, 12)
	a = m.M
	if A == 0 {
		goto K
	}
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bh
	by = *(*int64)(unsafe.Add(a, uint32(t)+4))
	*(*int64)(unsafe.Add(a, uint32(A))) = by
	ap = 19577000
	aq = A
	goto x
t:
	if f == 0 {
		goto L
	}
	d = b + 32
	bi = m.G0
	g = bi - 48
	m.G0 = g
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+87)))
	if bk&16 != 0 {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = au + 1
N:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av + 1
O:
	C = Fn12722(m, 8)
	a = m.M
	if C == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = C
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aw)
	O = ax
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	m.G0 = g + 48
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bl == 0 {
		goto Q
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.T0[l6].(func(*base.Module, int32))(m, b+8)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	R = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R | base.I64_extend_i32_u(b+112)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R | base.I64_extend_i32_u(b+24)
	Fn8591(m, b+144, 16779125, b+120)
	a = m.M
	E = Fn12723(m, 12)
	a = m.M
	if E == 0 {
		goto R
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bn
	bI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(E))) = bI
	if bm == 0 {
		goto b
	}
	if P == 0 {
		goto S
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az == 0 {
		goto T
	}
	m.T0[az].(func(*base.Module, int32))(m, P)
	a = m.M
T:
	bo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bo != 0 {
		Fn12726(m, P)
		a = m.M
	}
b:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aC)
	aE = aD
U:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
R:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aN = base.I64_extend_i32_u(int32(4606)) << 32
	aH = 16
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aN | base.I64_extend_i32_u(b+aH)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aN | base.I64_extend_i32_u(b+24)
	q = l0 + 8
	aI = 16787275
	Q = b + 32
	bs = m.G0
	u = bs - aH
	m.G0 = u
	if Q&1 == 0 {
		goto V
	}
	F = Fn12722(m, 8)
	a = m.M
	if F == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = int32(uint32(Q) >> 1)
	aJ = 19578072
	aK = F
X:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aL)
	m.G0 = u + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
Y:
	Fn8633(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 0
	ay = Fn3114(m, f, g+44)
	a = m.M
	if ay == 0 {
		Fn8616(m, g+8)
		a = m.M
		bD = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = bD
		L = g + 16
		bE = *(*int64)(unsafe.Add(a, uint32(L)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = bE
		bF = *(*int64)(unsafe.Add(a, uint32(L)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = bF
		bG = *(*int64)(unsafe.Add(a, uint32(L)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bG
		O = 1
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if i != 0 {
		goto Z
	}
	N = 1
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	O = 0
	goto l
Z:
	D = Fn12722(m, i)
	a = m.M
	if D == 0 {
		goto Y
	}
	if i == 0 {
		N = D
		goto m
	}
	base.MemoryCopy(m, D, ay, i)
	N = D
	goto m
Q:
	br = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = br
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bJ
	aE = 0
	goto U
S:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[108]))
	if !(bp < bq) {
		Fn8601(m, p)
		a = m.M
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
	goto b
aa:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8591(m, u+4, aI, Q)
	a = m.M
	G = Fn12722(m, 12)
	a = m.M
	if G == 0 {
		goto aa
	}
	bt = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bt
	bK = *(*int64)(unsafe.Add(a, uint32(u)+4))
	*(*int64)(unsafe.Add(a, uint32(G))) = bK
	aJ = 19577000
	aK = G
	goto X
}
func Fn9697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aI, b, F, aJ, aK, P, aL, aM, aN, e, G, aO, g, H, aP, aQ int32
	var aR, Q, R, i, aS, S, T, aT, U, aU, V, W, aV, X, Y, Z int32
	var aW, q, aa, ab, ac, u, v, r, aX, ad, aY, aZ, ae, j, a0, a1 int32
	var a2, a3, k, af, ag, a4, a5, a6, a7, w, ah, a8, ai, d, a9, l int32
	var x, aj, ak, n, al, I, ba, s, y, z, bb, am, an, ao, h, ap int32
	var aq, A, f, bc, c, bd, be, B, bf, ar, as, J, bg, o, K, bh int32
	var C, bi, at, bj, bk, bl, au, av, aw, ax, bm, ay, az, aA, aB, p int32
	var aC, L, bn, t, D, E, bo, aD, aE, aF int32
	var bp, bq, br, bs, aG, bt, bu, bv, bw, bx, N, by, bz, bA, bB, bC int64
	var bD, bE, O, bF, aH, bG int64
	_ = aV
	aI = m.G0
	b = aI - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l1 == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if -1 < l3 {
		goto n
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aK, 16907809)
	a = m.M
	e = aJ
c:
	if e == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	G = b + 32
	aO = m.G0
	g = aO - 16
	m.G0 = g
	H = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if H == 20193232 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(H+84)))
	if aP&536870912 != 0 {
		goto d
	}
	aQ = Fn2627(m, H, 20193232)
	a = m.M
	if aQ != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	r = -1
g:
	m.G0 = g + 16
	if r < 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r != 0 {
		goto q
	}
	ad = 0
r:
	h = ad
h:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	if 0 <= r {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	A = b + 80
	bu = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
a:
	m.G0 = b + 160
	return
t:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aG = base.I64_extend_i32_u(int32(4606)) << 32
	ak = 16
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG | base.I64_extend_i32_u(b+ak)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG | base.I64_extend_i32_u(b+24)
	n = l0 + 8
	al = 16787275
	I = b + 32
	ba = m.G0
	s = ba - ak
	m.G0 = s
	if I&1 == 0 {
		goto u
	}
	y = Fn12722(m, 8)
	a = m.M
	if y == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = int32(uint32(I) >> 1)
	am = 19578072
	an = y
w:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ao)
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
n:
	if l2 != 0 {
		P = 0
		aL = Fn3050(m, l2, l3, 1, P, P)
		a = m.M
		e = aL
		goto c
	}
	if l3 == 0 {
		e = 20275416
		goto c
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aN, 16907861)
	a = m.M
	e = aM
	goto c
p:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = aZ + 88
	j = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aY
	if j == 0 {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, _consts[112]))
	if a1 == 2 {
		goto y
	}
	a2 = 0
	a3 = m.G0
	k = a3 - 16
	m.G0 = k
	af = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = a2
	ag = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 159
	a4 = *(*int32)(unsafe.Add(a, _consts[112]))
	if a4 != 2 {
		goto z
	}
	Fn4273(m, ag)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = af
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if a6 == a5 {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = k + 16
y:
	a7 = *(*int32)(unsafe.Add(a, _consts[113]))
	if a0 == a7 {
		goto t
	}
	w = b + 80
	ah = 0
	a8 = m.G0
	ai = 48
	d = a8 - ai
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ah)
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a9)
	Fn11411(m, d+36, d+47)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = bs
	m.G0 = d + ai
	h = j
	goto h
d:
	aR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aR != 20225472 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if Q != -1 {
		Z = Q
		goto k
	}
A:
	R = Fn2165(m, e)
	a = m.M
	if R != -1 {
		Z = R
		goto k
	}
	i = Fn4125(m)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	if aS == S {
		goto B
	}
	Fn4105(m, i)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	r = -1
	goto g
k:
	aW = Fn1781(m, F, e, Z, g+12)
	a = m.M
	if aW != -3 {
		goto C
	}
	u = 0
	v = -1
f:
	*(*int32)(unsafe.Add(a, uint32(G))) = u
	r = v
	goto g
B:
	T = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if T != 20193232 {
		goto D
	}
	V = 17036955
	W = S
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	aV = Fn4103(m, W, V, g)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
	goto e
D:
	aT = Fn2627(m, T, 20193232)
	a = m.M
	if aT != 0 {
		goto F
	}
	U = 17036996
G:
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	V = U
	W = aU
	goto E
F:
	U = 17036955
	goto G
C:
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q == 0 {
		aa = 0
		u = aa
		v = aa
		goto f
	}
	ab = 1
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		u = q
		v = ab
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
	u = q
	v = ab
	goto f
q:
	ad = aX
	goto r
x:
	l = b + 80
	x = Fn12722(m, 8)
	a = m.M
	if x != 0 {
		goto H
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn11406(m, k+4)
	a = m.M
	goto j
I:
	h = j
	goto h
H:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aj)
	goto I
J:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8591(m, s+4, al, I)
	a = m.M
	z = Fn12722(m, 12)
	a = m.M
	if z == 0 {
		goto J
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bb
	bt = *(*int64)(unsafe.Add(a, uint32(s)+4))
	*(*int64)(unsafe.Add(a, uint32(z))) = bt
	am = 19577000
	an = z
	goto w
s:
	if h == 0 {
		goto K
	}
	f = b + 32
	bc = m.G0
	c = bc - 80
	m.G0 = c
	Fn9706(m, c+8, h)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(c)+16))
	by = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if by != 1 {
		goto L
	}
	bz = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = N
	J = 1
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	m.G0 = c + 80
	bg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bg == 0 {
		goto M
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.T0[l6].(func(*base.Module, int32))(m, b+8)
	a = m.M
	bE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bE
	O = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O | base.I64_extend_i32_u(b+112)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O | base.I64_extend_i32_u(b+24)
	Fn8591(m, b+144, 16779125, b+120)
	a = m.M
	C = Fn12723(m, 12)
	a = m.M
	if C == 0 {
		goto N
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bi
	bF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(C))) = bF
	if bh == 0 {
		goto b
	}
	if K == 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if at == 0 {
		goto P
	}
	m.T0[at].(func(*base.Module, int32))(m, K)
	a = m.M
P:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bj != 0 {
		Fn12726(m, K)
		a = m.M
	}
b:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ax
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aw)
	ay = ax
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
N:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aH = base.I64_extend_i32_u(int32(4606)) << 32
	aB = 16
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aH | base.I64_extend_i32_u(b+aB)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH | base.I64_extend_i32_u(b+24)
	p = l0 + 8
	aC = 16787275
	L = b + 32
	bn = m.G0
	t = bn - aB
	m.G0 = t
	if L&1 == 0 {
		goto R
	}
	D = Fn12722(m, 8)
	a = m.M
	if D == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = int32(uint32(L) >> 1)
	aD = 19578072
	aE = D
T:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aF)
	m.G0 = t + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
U:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8600(m, 20089860, 55, c+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if !(4294967295 < uint64(N)) {
		*(*uint32)(unsafe.Add(a, uint32(f)+4)) = uint32(N)
		J = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	bd = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if bd != 0 {
		goto V
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = be
	bC = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bC
	B = Fn12722(m, 12)
	a = m.M
	if B == 0 {
		goto U
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bf
	bD = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(B))) = bD
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	as = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ar)
	J = as
	goto l
M:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bm
	ay = 0
	goto Q
O:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[108]))
	if !(bk < bl) {
		Fn8601(m, o)
		a = m.M
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto b
	}
	Fn2144(m, o)
	a = m.M
	goto b
W:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8591(m, t+4, aC, L)
	a = m.M
	E = Fn12722(m, 12)
	a = m.M
	if E == 0 {
		goto W
	}
	bo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bo
	bG = *(*int64)(unsafe.Add(a, uint32(t)+4))
	*(*int64)(unsafe.Add(a, uint32(E))) = bG
	aD = 19577000
	aE = E
	goto T
}
func Fn9704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aA, b, C, aB, aC, J, aD, aE, aF, d, D, aG, e, E, aH, aI int32
	var aJ, K, L, g, aK, N, O, aL, P, aM, Q, R, aN, S, T, U int32
	var aO, o, V, W, X, s, t, p, aP, Y, aQ, aR, Z, h, aS, aT int32
	var aU, aV, i, aa, ab, aW, aX, aY, aZ, u, ac, a0, ad, c, a1, j int32
	var v, ae, af, k, ag, F, a2, q, w, x, a3, ah, ai, aj, f, ak int32
	var al, y, a4, l, G, a5, z, a6, am, a7, a8, a9, an, ao, ap, aq int32
	var ar, as, n, at, H, ba, r, A, B, bb, au, av, aw int32
	var bc, bd, be, bf, ax, bg, bh, bi, bj, bk, bl, I, bm, bn, ay, az int64
	var bo int64
	_ = aN
	aA = m.G0
	b = aA - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	if l1 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if -1 < l3 {
		goto m
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aC, 16907809)
	a = m.M
	d = aB
c:
	if d == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	D = b + 32
	aG = m.G0
	e = aG - 16
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if E == 20193232 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if aH&536870912 != 0 {
		goto d
	}
	aI = Fn2627(m, E, 20193232)
	a = m.M
	if aI != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	p = -1
g:
	m.G0 = e + 16
	if p < 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p != 0 {
		goto p
	}
	Y = 0
q:
	f = Y
h:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	if 0 <= p {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	y = b + 80
	bh = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
a:
	m.G0 = b + 160
	return
s:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ax = base.I64_extend_i32_u(int32(4606)) << 32
	af = 16
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax | base.I64_extend_i32_u(b+af)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax | base.I64_extend_i32_u(b+24)
	k = l0 + 8
	ag = 16787275
	F = b + 32
	a2 = m.G0
	q = a2 - af
	m.G0 = q
	if F&1 == 0 {
		goto t
	}
	w = Fn12722(m, 8)
	a = m.M
	if w == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = int32(uint32(F) >> 1)
	ah = 19578072
	ai = w
v:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aj)
	m.G0 = q + 16
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
m:
	if l2 != 0 {
		J = 0
		aD = Fn3050(m, l2, l3, 1, J, J)
		a = m.M
		d = aD
		goto c
	}
	if l3 == 0 {
		d = 20275416
		goto c
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aF, 16907861)
	a = m.M
	d = aE
	goto c
o:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = aR + 88
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aQ
	if h == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aT = *(*int32)(unsafe.Add(a, _consts[112]))
	if aT == 2 {
		goto x
	}
	aU = 0
	aV = m.G0
	i = aV - 16
	m.G0 = i
	aa = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = aU
	ab = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 159
	aW = *(*int32)(unsafe.Add(a, _consts[112]))
	if aW != 2 {
		goto y
	}
	Fn4273(m, ab)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = aa
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aY == aX {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = i + 16
x:
	aZ = *(*int32)(unsafe.Add(a, _consts[113]))
	if aS == aZ {
		goto s
	}
	u = b + 80
	ac = 0
	a0 = m.G0
	ad = 48
	c = a0 - ad
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ac)
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a1)
	Fn11411(m, c+36, c+47)
	a = m.M
	bc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = bf
	m.G0 = c + ad
	f = h
	goto h
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aJ != 20225472 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if K != -1 {
		U = K
		goto k
	}
z:
	L = Fn2165(m, d)
	a = m.M
	if L != -1 {
		U = L
		goto k
	}
	g = Fn4125(m)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	if aK == N {
		goto A
	}
	Fn4105(m, g)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	p = -1
	goto g
k:
	aO = Fn1781(m, C, d, U, e+12)
	a = m.M
	if aO != -3 {
		goto B
	}
	s = 0
	t = -1
f:
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	p = t
	goto g
A:
	O = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if O != 20193232 {
		goto C
	}
	Q = 17036955
	R = N
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	aN = Fn4103(m, R, Q, e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
	goto e
C:
	aL = Fn2627(m, O, 20193232)
	a = m.M
	if aL != 0 {
		goto E
	}
	P = 17036996
F:
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = P
	R = aM
	goto D
E:
	P = 17036955
	goto F
B:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o == 0 {
		V = 0
		s = V
		t = V
		goto f
	}
	W = 1
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		s = o
		t = W
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
	s = o
	t = W
	goto f
p:
	Y = aP
	goto q
w:
	j = b + 80
	v = Fn12722(m, 8)
	a = m.M
	if v != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn11406(m, i+4)
	a = m.M
	goto j
H:
	f = h
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(v))) = 19765396
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ae)
	goto H
I:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8591(m, q+4, ag, F)
	a = m.M
	x = Fn12722(m, 12)
	a = m.M
	if x == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a3
	bg = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(x))) = bg
	ah = 19577000
	ai = x
	goto v
r:
	if f == 0 {
		goto J
	}
	Fn9706(m, b+32, f)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a4 == 0 {
		goto K
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m.T0[l6].(func(*base.Module, int32))(m, b+8)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bl
	I = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = I | base.I64_extend_i32_u(b+112)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I | base.I64_extend_i32_u(b+16)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I | base.I64_extend_i32_u(b+24)
	Fn8591(m, b+144, 16779125, b+120)
	a = m.M
	z = Fn12723(m, 12)
	a = m.M
	if z == 0 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a6
	bm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(z))) = bm
	if a5 == 0 {
		goto b
	}
	if G == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if am == 0 {
		goto N
	}
	m.T0[am].(func(*base.Module, int32))(m, G)
	a = m.M
N:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a7 != 0 {
		Fn12726(m, G)
		a = m.M
	}
b:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ap)
	ay = 1
O:
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
L:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	az = base.I64_extend_i32_u(int32(4606)) << 32
	as = 16
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az | base.I64_extend_i32_u(b+as)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az | base.I64_extend_i32_u(b+24)
	n = l0 + 8
	at = 16787275
	H = b + 32
	ba = m.G0
	r = ba - as
	m.G0 = r
	if H&1 == 0 {
		goto P
	}
	A = Fn12722(m, 8)
	a = m.M
	if A == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = int32(uint32(H) >> 1)
	au = 19578072
	av = A
R:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aw)
	m.G0 = r + 16
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
K:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	ay = 0
	goto O
M:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[108]))
	if !(a8 < a9) {
		Fn8601(m, l)
		a = m.M
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto b
	}
	Fn2144(m, l)
	a = m.M
	goto b
S:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8591(m, r+4, at, H)
	a = m.M
	B = Fn12722(m, 12)
	a = m.M
	if B == 0 {
		goto S
	}
	bb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bb
	bo = *(*int64)(unsafe.Add(a, uint32(r)+4))
	*(*int64)(unsafe.Add(a, uint32(B))) = bo
	au = 19577000
	av = B
	goto R
}
func Fn9899(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	b := m.M
	var p, aa, a, q, w, ab, x, y, z, ac, A, e, g, ad, ae, B int32
	var C, af, D, E, r, s, F, G, t, ag, ah, H, I, k, ai, J int32
	var K, L, aj, N, f, O, P, Q, h, R, ak, S, T, U, V, al int32
	var l, n, o, am int32
	var u, c, v, d, W, X, Y, Z, i, j, an int64
	_, _, _, _ = ac, af, ah, ak
	p = 0
	u = 0
	aa = m.G0
	a = aa - 160
	m.G0 = a
	c = base.I64_reinterpret_f64(l1)
	v = c & 4503599627370495
	q = base.I32_wrap_i64(int64(uint64(c)>>52)) & 2047
	if q != 0 {
		goto c
	}
	d = c << 1 & 9007199254740990
d:
	W = d & 1
	w = 2
	ab = base.B2i32(v == 0)
	if v == 0 {
		goto e
	}
	x = 3
f:
	X = c & 9218868437227405312
	if X == 0 {
		goto g
	}
	y = 4
h:
	if X == 9218868437227405312 {
		goto i
	}
	z = y
j:
	switch z {
	default:
		i = d
		e = w
		g = p
		j = u
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	}
a:
	*(*uint16)(unsafe.Add(b, uint32(a)+136)) = uint16(g)
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*uint8)(unsafe.Add(b, uint32(a)+138)) = uint8(e)
	if 1 < uint32(e&255) {
		goto o
	}
	Fn11177(m, a+96, a+112, a+7)
	b = m.M
	ad = *(*int32)(unsafe.Add(b, uint32(a)+96))
	if ad == 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(b, uint32(a)+104))
	*(*int32)(unsafe.Add(b, uint32(a)+152)) = ae
	an = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = an
q:
	G = *(*int32)(unsafe.Add(b, uint32(a)+148))
	if G == 0 {
		goto r
	}
	t = *(*int32)(unsafe.Add(b, uint32(a)+144))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if uint32(ag) <= 48 {
		goto s
	}
	ah = base.B2i32(c < 0)
	if c < 0 {
		goto t
	}
	H = 1
u:
	if c < 0 {
		goto v
	}
	I = 19630216
w:
	k = int32(*(*int16)(unsafe.Add(b, uint32(a)+152)))
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 1
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = t
	ai = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+24)) = uint16(ai)
	J = G + -1
	if J != 0 {
		goto x
	}
	f = a + 36
	O = 3
y:
	if l2 != 0 {
		goto z
	}
	P = H
A:
	if l2 != 0 {
		goto B
	}
	Q = base.I32_wrap_i64(int64(uint64(c) >> 63))
C:
	h = 1
	*(*uint16)(unsafe.Add(b, uint32(f)+12)) = uint16(h)
	R = 2
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(R)
	ak = base.B2i32(k < h)
	if k < h {
		goto D
	}
	S = h
E:
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = S
	if k < h {
		goto F
	}
	T = 19632224
G:
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = T
	U = k + -1
	V = U >> 31
	al = U ^ V - V
	*(*uint16)(unsafe.Add(b, uint32(f)+14)) = uint16(al)
	l = Q
	n = P
	o = O
b:
	*(*int32)(unsafe.Add(b, uint32(a)+108)) = o
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = l
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = n
	*(*int32)(unsafe.Add(b, uint32(a)+104)) = a + 24
	am = Fn11185(m, l0, a+96)
	b = m.M
	m.G0 = a + 160
	return am
c:
	d = v | 4503599627370496
	goto d
n:
	ac = base.B2i32(d == 4503599627370496)
	if d == 4503599627370496 {
		goto H
	}
	Y = d << 1
I:
	if d == 4503599627370496 {
		goto J
	}
	Z = 1
K:
	if d == 4503599627370496 {
		goto L
	}
	A = -1076
M:
	i = Y
	e = base.I32_wrap_i64(W) ^ 1
	g = A + q
	j = Z
	goto a
m:
	i = d
	e = base.I32_wrap_i64(W) ^ 1
	g = q + -1075
	j = 1
	goto a
l:
	i = d
	e = 4
	g = p
	j = u
	goto a
k:
	i = d
	e = 3
	g = p
	j = u
	goto a
e:
	x = w
	goto f
g:
	y = x
	goto h
i:
	z = ab
	goto j
H:
	Y = 18014398509481984
	goto I
J:
	Z = 2
	goto K
L:
	A = -1077
	goto M
s:
	Fn8594(m, 19632144, 63, 19632208)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8594(m, 19632092, 67, 19632192)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 3
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 19630226
	l = s
	n = r
	o = C
	goto b
O:
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 3
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 19630217
	aj = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+24)) = uint16(aj)
	N = 1
	l = 0
	n = N
	o = N
	goto b
p:
	Fn11178(m, a+144, a+112, a+7)
	b = m.M
	goto q
o:
	B = e + -2
	if B&255 == 0 {
		goto O
	}
	C = 1
	af = base.B2i32(c < 0)
	if c < 0 {
		goto P
	}
	D = 19630216
Q:
	if c < 0 {
		goto R
	}
	E = 1
S:
	if l2 != 0 {
		goto T
	}
	r = E
U:
	if l2 != 0 {
		goto V
	}
	s = base.I32_wrap_i64(int64(uint64(c) >> 63))
W:
	F = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+24)) = uint16(F)
	if B&255 == F {
		goto N
	}
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 3
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 19630220
	l = s
	n = r
	o = C
	goto b
P:
	D = 20102501
	goto Q
R:
	E = 20102501
	goto S
T:
	r = D
	goto U
V:
	s = 1
	goto W
t:
	H = 20102501
	goto u
v:
	I = 20102501
	goto w
x:
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = J
	K = 2
	*(*uint16)(unsafe.Add(b, uint32(a)+48)) = uint16(K)
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19631681
	*(*uint16)(unsafe.Add(b, uint32(a)+36)) = uint16(K)
	L = 1
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = L
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = t + L
	f = a + 60
	O = 5
	goto y
z:
	P = I
	goto A
B:
	Q = 1
	goto C
D:
	S = R
	goto E
F:
	T = 19632225
	goto G
}
func Fn10046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, Z, b, aa, ab, A, ac, ad, h, B, C, ae, af, ag, ah, w int32
	var e, D, E, ai, c, aj, F, s, ak, al, am, t, k, o, an, l int32
	var ao, ap, aq, G, ar, as, i, H, I, at, au, av, aw, x, f, J int32
	var ax, d, ay, K, u, az, aA, aB, v, n, p, aC, j, aD, q, aE int32
	var L, N, r, O, P, Q, R, S, T, y, g, aF, U, V, W, X int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int64
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, z, ba int64
	_, _ = Y, ao
	Y = 0
	Z = m.G0
	b = Z - 112
	m.G0 = b
	aG = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aG
	aa = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 111
	if aa == 2 {
		w = 20509028
		goto k
	}
	ab = 20509024
	A = b + 96
	ac = 0
	ad = m.G0
	h = ad - 32
	m.G0 = h
	B = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = ac
	C = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	ae = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	aH = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aH
	af = *(*int32)(unsafe.Add(a, _consts[120]))
	if af != 2 {
		goto l
	}
	Fn4273(m, C)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = B
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if ah == ag {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = h + 32
	w = 20509028
k:
	e = b + 40
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = 0
	ai = m.G0
	c = ai - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	F = Fn1799(m, D, aj, c+8)
	a = m.M
	if F < E {
		goto m
	}
	if F != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(c+4)
	Fn9433(m, b+48, 16780778, c+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
a:
	m.G0 = c + 64
	an = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if an != 1 {
		goto o
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 112
	return
l:
	Fn8670(m, ab, h+8)
	a = m.M
	goto f
p:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if o < 1073741824 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	goto a
m:
	s = Fn4125(m)
	a = m.M
	if s == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)+4))
	al = *(*int32)(unsafe.Add(a, _consts[112]))
	if al == 2 {
		goto s
	}
	Fn8564(m, c+63)
	a = m.M
s:
	am = *(*int32)(unsafe.Add(a, _consts[113]))
	if ak == am {
		goto p
	}
	Fn8565(m, c+24, s)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	t = c + 24
	aI = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aL
	goto a
r:
	Fn8566(m, c+24)
	a = m.M
	goto t
q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
	if o == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	if o != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
u:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	ao = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aQ
	ap = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 111
	if ap == 2 {
		x = 20509044
		goto v
	}
	aq = 20509040
	G = b + 96
	ar = 0
	as = m.G0
	i = as - 32
	m.G0 = i
	H = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = ar
	I = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = H
	at = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = at
	aR = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aR
	au = *(*int32)(unsafe.Add(a, _consts[122]))
	if au != 2 {
		goto w
	}
	Fn4273(m, I)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = H
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aw == av {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = i + 32
	x = 20509044
v:
	f = b + 40
	J = 0
	ax = m.G0
	d = ax - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	K = Fn1799(m, D, ay, d+8)
	a = m.M
	if K < J {
		goto x
	}
	if K != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(d+4)
	Fn9433(m, b+48, 16780778, d+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
c:
	m.G0 = d + 64
	aC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aC != 1 {
		goto z
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S == 0 {
		goto h
	}
	goto b
w:
	Fn8670(m, aq, i+8)
	a = m.M
	goto g
A:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p < 1073741824 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	goto c
x:
	u = Fn4125(m)
	a = m.M
	if u == 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aA = *(*int32)(unsafe.Add(a, _consts[112]))
	if aA == 2 {
		goto D
	}
	Fn8564(m, d+63)
	a = m.M
D:
	aB = *(*int32)(unsafe.Add(a, _consts[113]))
	if az == aB {
		goto A
	}
	Fn8565(m, d+24, u)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	v = d + 24
	aS = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aV
	goto c
C:
	Fn8566(m, d+24)
	a = m.M
	goto E
B:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
	if p == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	if p != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
	goto c
h:
	Fn2144(m, l)
	a = m.M
	goto b
F:
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = 8
	Fn9805(m, b+16, q+y)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a8
	Fn9805(m, b+y, T+y)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	z = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z | base.I64_extend_i32_u(int32(19607868))
	Fn8591(m, b+96, 16968137, b+40)
	a = m.M
	g = Fn12723(m, 112)
	a = m.M
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 65
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	ba = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = ba
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto i
	}
	Fn2144(m, j)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto b
	}
	goto h
z:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	Fn9804(m, b+40, b+28, l2, l3)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aD != 1 {
		goto G
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
e:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
	goto d
G:
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	Fn9804(m, b+40, b+32, l2, l3)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aE != 1 {
		goto F
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N + -1
	if N != L {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+36)))
	Fn9752(m, r+8)
	a = m.M
	if r == -1 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O + -1
	if O != 1 {
		goto j
	}
	Fn12725(m, r)
	a = m.M
j:
	goto e
	goto e
}
func Fn10213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bp, b, aK, d, f, c, aL, aM, an, aN, aO, aP, bq, br, ag, o int32
	var aQ, ah, aR, aS, aB, aC, bs, bt, aD, aE, aF, aT, aU, aV, aW, aX int32
	var aG, ao, aY, aZ, bu, a0, ap, bv, a1, a2, bw, a3, bx, a4, a5, a6 int32
	var a7, aq, by, bz, a8, a9, ba, bb, bc int32
	var bA, bB, bC, bD, bE, aH, bd, be, bF, bG, bH, bI, ar, as, ai, aj int64
	var w, x, y, z, A, B, C, ak, al, p, bJ, bK, bL, g, D, E int64
	var F, G, H, I, J, bM, bN, h, q, bO, bf, bP, i, K, L, N int64
	var O, P, Q, R, bg, bQ, j, r, bh, bi, bR, k, S, T, U, V int64
	var W, X, Y, bS, l, s, bj, v, am, at, au, av, aw, ax, ay, az int64
	var t, n, Z, aa, ab, ac, ad, ae, af, e, u, bk, bl, aI, bm, bn int64
	var aA, bo, aJ, bT, bU int64
	_ = br
	bp = m.G0
	b = bp - 144
	m.G0 = b
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	aK = 8
	d = b + aK
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aH = (bE + base.I64_extend_i32_u(c)) * 6364136223846793005
	if uint32(aK) < uint32(c) {
		goto e
	}
	if 1 < uint32(c) {
		goto f
	}
	bd = 0
	if c != 1 {
		ar = bd
		as = bd
		goto b
	}
	be = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	ar = be
	as = be
b:
	ai = *(*int64)(unsafe.Add(a, uint32(d)))
	aj = ai ^ ar
	w = 56
	x = 65280
	y = 40
	z = 16711680
	A = 24
	B = 4278190080
	C = 8
	ak = *(*int64)(unsafe.Add(a, uint32(d)+8))
	al = ak ^ as
	p = (aj<<(uint(w)%64) | aj&x<<(uint(y)%64) | (aj&z<<(uint(A)%64) | aj&B<<(uint(C)%64)) | (int64(uint64(ai)>>(uint(C)%64))&B | int64(uint64(ai)>>(uint(A)%64))&z | (int64(uint64(ai)>>(uint(y)%64))&x | int64(uint64(ai)>>(uint(w)%64))))) * (al ^ -1)
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	v = base.I64_rotl(p<<(uint(w)%64)|p&x<<(uint(y)%64)|(p&z<<(uint(A)%64)|p&B<<(uint(C)%64))|(int64(uint64(p)>>(uint(C)%64))&B|int64(uint64(p)>>(uint(A)%64))&z|(int64(uint64(p)>>(uint(y)%64))&x|int64(uint64(p)>>(uint(w)%64))))^(bJ+aH)^(al<<(uint(w)%64)|al&x<<(uint(y)%64)|(al&z<<(uint(A)%64)|al&B<<(uint(C)%64))|(int64(uint64(ak)>>(uint(C)%64))&B|int64(uint64(ak)>>(uint(A)%64))&z|(int64(uint64(ak)>>(uint(y)%64))&x|int64(uint64(ak)>>(uint(w)%64)))))*aj, int64(23))
c:
	am = v ^ 255
	at = 56
	au = 65280
	av = 40
	aw = 16711680
	ax = 24
	ay = 4278190080
	az = 8
	t = (am<<(uint(at)%64) | am&au<<(uint(av)%64) | (am&aw<<(uint(ax)%64) | am&ay<<(uint(az)%64)) | (int64(uint64(v)>>(uint(az)%64))&ay | int64(uint64(v)>>(uint(ax)%64))&aw | (int64(uint64(v)>>(uint(av)%64))&au | int64(uint64(v)>>(uint(at)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = t<<(uint(at)%64) | t&au<<(uint(av)%64) | (t&aw<<(uint(ax)%64) | t&ay<<(uint(az)%64)) | (int64(uint64(t)>>(uint(az)%64))&ay | int64(uint64(t)>>(uint(ax)%64))&aw | (int64(uint64(t)>>(uint(av)%64))&au | int64(uint64(t)>>(uint(at)%64)))) ^ am*3278503208170049880
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	Z = 56
	aa = 65280
	ab = 40
	ac = 16711680
	ad = 24
	ae = 4278190080
	af = 8
	e = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u = (e<<(uint(Z)%64) | e&aa<<(uint(ab)%64) | (e&ac<<(uint(ad)%64) | e&ae<<(uint(af)%64)) | (int64(uint64(e)>>(uint(af)%64))&ae | int64(uint64(e)>>(uint(ad)%64))&ac | (int64(uint64(e)>>(uint(ab)%64))&aa | int64(uint64(e)>>(uint(Z)%64))))) * (n ^ -1)
	bk = base.I64_rotl((n<<(uint(Z)%64)|n&aa<<(uint(ab)%64)|(n&ac<<(uint(ad)%64)|n&ae<<(uint(af)%64))|(int64(uint64(n)>>(uint(af)%64))&ae|int64(uint64(n)>>(uint(ad)%64))&ac|(int64(uint64(n)>>(uint(ab)%64))&aa|int64(uint64(n)>>(uint(Z)%64)))))*e^(u<<(uint(Z)%64)|u&aa<<(uint(ab)%64)|(u&ac<<(uint(ad)%64)|u&ae<<(uint(af)%64))|(int64(uint64(u)>>(uint(af)%64))&ae|int64(uint64(u)>>(uint(ad)%64))&ac|(int64(uint64(u)>>(uint(ab)%64))&aa|int64(uint64(u)>>(uint(Z)%64))))), e)
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bq != 0 {
		goto g
	}
	br = Fn10211(m, l1, 1, l1+16)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = int64(uint64(bk) >> 25)
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = 0
	ah = ag & base.I32_wrap_i64(bk)
	aR = aQ
	aS = aQ
	aB = 0
h:
	aI = *(*int64)(unsafe.Add(a, uint32(o+ah)))
	bm = aI ^ bl&127*72340172838076673
	bn = (bm ^ -1) & (bm + -72340172838076673) & -9187201950435737472
	if bn == 0 {
		goto i
	}
	aA = bn
j:
	aC = o + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(aA)))>>3)+ah)&ag)*136
	bs = *(*int32)(unsafe.Add(a, uint32(aC+-128)))
	if c != bs {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aC+-132)))
	aD = 0
	if c == aD {
		aG = aD
		goto d
	}
	aE = f
	aF = bt
	aT = c
l:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aU != aV {
		goto m
	}
	aW = 1
	aX = aT + -1
	if aX != 0 {
		aE = aE + aW
		aF = aF + aW
		aT = aX
		goto l
	}
	aG = aD
d:
	if aG == 0 {
		goto n
	}
k:
	bo = (aA + -1) & aA
	if bo != 0 {
		aA = bo
		goto j
	}
i:
	aJ = aI & -9187201950435737472
	if aR == 1 {
		ao = aB
		goto o
	}
	if aJ == 0 {
		goto p
	}
	ao = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aJ)))>>3) + ah) & ag
o:
	if aJ&(aI<<1) != 0 {
		goto q
	}
	ba = 1
	bb = ao
r:
	bc = aS + 8
	ah = (bc + ah) & ag
	aR = ba
	aS = bc
	aB = bb
	goto h
e:
	if 16 < uint32(c) {
		goto s
	}
	bK = *(*int64)(unsafe.Add(a, uint32(d)))
	bL = *(*int64)(unsafe.Add(a, uint32(f)))
	g = bK ^ bL
	D = 56
	E = 65280
	F = 40
	G = 16711680
	H = 24
	I = 4278190080
	J = 8
	bM = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bN = *(*int64)(unsafe.Add(a, uint32(f+c+-8)))
	h = bM ^ bN
	q = (g<<(uint(D)%64) | g&E<<(uint(F)%64) | (g&G<<(uint(H)%64) | g&I<<(uint(J)%64)) | (int64(uint64(g)>>(uint(J)%64))&I | int64(uint64(g)>>(uint(H)%64))&G | (int64(uint64(g)>>(uint(F)%64))&E | int64(uint64(g)>>(uint(D)%64))))) * (h ^ -1)
	bO = *(*int64)(unsafe.Add(a, uint32(d)+24))
	v = base.I64_rotl(q<<(uint(D)%64)|q&E<<(uint(F)%64)|(q&G<<(uint(H)%64)|q&I<<(uint(J)%64))|(int64(uint64(q)>>(uint(J)%64))&I|int64(uint64(q)>>(uint(H)%64))&G|(int64(uint64(q)>>(uint(F)%64))&E|int64(uint64(q)>>(uint(D)%64))))^(bO+aH)^(h<<(uint(D)%64)|h&E<<(uint(F)%64)|(h&G<<(uint(H)%64)|h&I<<(uint(J)%64))|(int64(uint64(h)>>(uint(J)%64))&I|int64(uint64(h)>>(uint(H)%64))&G|(int64(uint64(h)>>(uint(F)%64))&E|int64(uint64(h)>>(uint(D)%64)))))*g, int64(23))
	goto c
f:
	aL = f + c
	if !(3 < uint32(c)) {
		bF = int64(*(*uint8)(unsafe.Add(a, uint32(aL+-1))))
		bG = int64(*(*uint16)(unsafe.Add(a, uint32(f))))
		ar = bG
		as = bF
		goto b
	}
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(aL+-4))))
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	ar = bI
	as = bH
	goto b
s:
	bf = *(*int64)(unsafe.Add(a, uint32(d)))
	aM = f + c + -16
	bP = *(*int64)(unsafe.Add(a, uint32(aM)))
	i = bf ^ bP
	K = 56
	L = 65280
	N = 40
	O = 16711680
	P = 24
	Q = 4278190080
	R = 8
	bg = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	j = bg ^ bQ
	r = (i<<(uint(K)%64) | i&L<<(uint(N)%64) | (i&O<<(uint(P)%64) | i&Q<<(uint(R)%64)) | (int64(uint64(i)>>(uint(R)%64))&Q | int64(uint64(i)>>(uint(P)%64))&O | (int64(uint64(i)>>(uint(N)%64))&L | int64(uint64(i)>>(uint(K)%64))))) * (j ^ -1)
	bh = *(*int64)(unsafe.Add(a, uint32(d)+24))
	an = f
	aN = c
	bi = base.I64_rotl(r<<(uint(K)%64)|r&L<<(uint(N)%64)|(r&O<<(uint(P)%64)|r&Q<<(uint(R)%64))|(int64(uint64(r)>>(uint(R)%64))&Q|int64(uint64(r)>>(uint(P)%64))&O|(int64(uint64(r)>>(uint(N)%64))&L|int64(uint64(r)>>(uint(K)%64))))^(bh+aH)^(j<<(uint(K)%64)|j&L<<(uint(N)%64)|(j&O<<(uint(P)%64)|j&Q<<(uint(R)%64))|(int64(uint64(j)>>(uint(R)%64))&Q|int64(uint64(j)>>(uint(P)%64))&O|(int64(uint64(j)>>(uint(N)%64))&L|int64(uint64(j)>>(uint(K)%64)))))*i, int64(23))
t:
	bR = *(*int64)(unsafe.Add(a, uint32(an)))
	k = bf ^ bR
	S = 56
	T = 65280
	U = 40
	V = 16711680
	W = 24
	X = 4278190080
	Y = 8
	bS = *(*int64)(unsafe.Add(a, uint32(an)+8))
	l = bg ^ bS
	s = (k<<(uint(S)%64) | k&T<<(uint(U)%64) | (k&V<<(uint(W)%64) | k&X<<(uint(Y)%64)) | (int64(uint64(k)>>(uint(Y)%64))&X | int64(uint64(k)>>(uint(W)%64))&V | (int64(uint64(k)>>(uint(U)%64))&T | int64(uint64(k)>>(uint(S)%64))))) * (l ^ -1)
	bj = base.I64_rotl(s<<(uint(S)%64)|s&T<<(uint(U)%64)|(s&V<<(uint(W)%64)|s&X<<(uint(Y)%64))|(int64(uint64(s)>>(uint(Y)%64))&X|int64(uint64(s)>>(uint(W)%64))&V|(int64(uint64(s)>>(uint(U)%64))&T|int64(uint64(s)>>(uint(S)%64))))^(bi+bh)^(l<<(uint(S)%64)|l&T<<(uint(U)%64)|(l&V<<(uint(W)%64)|l&X<<(uint(Y)%64))|(int64(uint64(l)>>(uint(Y)%64))&X|int64(uint64(l)>>(uint(W)%64))&V|(int64(uint64(l)>>(uint(U)%64))&T|int64(uint64(l)>>(uint(S)%64)))))*k, int64(23))
	aO = 16
	aP = aN + -16
	if uint32(aO) < uint32(aP) {
		an = an + aO
		aN = aP
		bi = bj
		goto t
	}
	v = bj
	goto c
p:
	ba = 0
	bb = aB
	goto r
a:
	m.G0 = b + 144
	return
n:
	a6 = aC + -120
	a7 = 120
	base.MemoryCopy(m, l0, a6, a7)
	base.MemoryCopy(m, a6, l3, a7)
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[108]))
	if by < bz {
		goto u
	}
	Fn8601(m, aq)
	a = m.M
	goto a
m:
	aG = aU - aV
	goto d
q:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(o+ao))))
	if aY < 0 {
		a0 = aY
		ap = ao
		goto v
	}
	bT = *(*int64)(unsafe.Add(a, uint32(o)))
	aZ = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bT&-9187201950435737472))) >> 3)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(o+aZ))))
	a0 = bu
	ap = aZ
v:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv
	bU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bU
	base.MemoryCopy(m, b+24, l3, int32(120))
	a1 = base.I32_wrap_i64(bl) & 127
	*(*uint8)(unsafe.Add(a, uint32(o+ap))) = uint8(a1)
	a2 = 8
	*(*uint8)(unsafe.Add(a, uint32(o+(ap+-8)&ag+a2))) = uint8(a1)
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bw - a0&a3
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bx + a3
	a4 = 0
	a5 = 136
	base.MemoryCopy(m, o+(a4-ap)*a5+-136, b+a2, a5)
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4
	goto a
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a8 {
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = a9
	if a9 != 0 {
		goto a
	}
	Fn2144(m, aq)
	a = m.M
	goto a
}
func Fn10488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, b, e, c, d, f, Y, z, Z, aa, ab, ac, ad, ae, A, af int32
	var B, ag, ah, ai, aj, u, k, ak, al, i, g, l, p, am, C, D int32
	var q, r, an, E, F, G, H, s, I, J, K, L, N, O, v, j int32
	var t, ao, P, w, n, ap, Q, x, aq, ar, as, at, au, R, av, S int32
	var aw, ax, ay, az, y, o, T, U, aA, V, W, aB, h int32
	var aC, aD, aE, aF int64
	X = m.G0
	b = X - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = d + 1
	if f == 0 {
		goto g
	}
	if uint32(f) < uint32(e) {
		goto r
	}
	if f == e {
		goto g
	}
s:
	Fn11158(m, c, e, f, e, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = 8
	if e == f {
		h = z
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	if Z != 47 {
		h = z
		goto a
	}
	if d == 0 {
		goto h
	}
	if uint32(d) < uint32(e) {
		goto t
	}
	if d == e {
		goto h
	}
u:
	Fn11158(m, c, e, 0, d, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c+f))))
	if Y < -64 {
		goto s
	}
	goto g
a:
	m.G0 = b + 80
	return h
h:
	switch d + -2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	default:
	}
c:
	k = 2
d:
	if l2 != 0 {
		goto l
	}
	if k&253 == 0 {
		goto l
	}
	h = 0
	goto a
t:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(c+d))))
	if aa <= -65 {
		goto u
	}
	goto h
i:
	k = u
	goto d
z:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj != 1701603686 {
		goto c
	}
	u = 0
	goto i
w:
	A = 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	B = c + 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if (af^29559|(ag^115))&65535 == 0 {
		u = A
		goto i
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if (ah^29798|(ai^112))&65535 == 0 {
		u = A
		goto i
	}
	goto c
v:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ae != 29559 {
		goto c
	}
	k = 1
	goto d
y:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if ac^1886680168|(ad^115) != 0 {
		goto c
	}
	k = 1
	goto d
x:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 1886680168 {
		goto z
	}
	k = 1
	goto d
l:
	if l2 == 0 {
		goto m
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ak != 91 {
		goto m
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2+-1))))
	if al == 93 {
		goto b
	}
m:
	i = 0
A:
	g = l1 + i
	l = l2 - i
	if 7 < uint32(l) {
		goto B
	}
	if l2 == i {
		goto b
	}
	p = 0
C:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g+p))))
	if am == 58 {
		w = p
		goto j
	}
	C = p + 1
	if l != C {
		p = C
		goto C
	}
b:
	x = l2
D:
	if d == 0 {
		goto n
	}
	if uint32(d) < uint32(e) {
		goto E
	}
	if d != e {
		goto o
	}
n:
	switch d + -2 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
	}
e:
	o = 2
f:
	if o&255 != 2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	Fn12286(m, b+28, b+48)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if U == 255 {
		h = T
		goto a
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	*(*uint16)(unsafe.Add(a, uint32(b)+78)) = uint16(aA)
	aC = *(*int64)(unsafe.Add(a, uint32(b)+38))
	*(*int64)(unsafe.Add(a, uint32(b)+70)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+30))
	*(*int64)(unsafe.Add(a, uint32(b)+62)) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(U)
	Fn12305(m, l0, b+60)
	a = m.M
K:
	h = 255
	goto a
j:
	n = w + i
	if uint32(l2) <= uint32(n) {
		goto p
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n))))
	if ap != 58 {
		goto p
	}
	if n != 0 {
		x = n
		goto D
	}
	h = 5
	goto a
B:
	D = (g + 3) & -4
	if D == g {
		goto L
	}
	q = D - g
	r = 0
M:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g+r))))
	if an == 58 {
		w = r
		goto j
	}
	E = r + 1
	if q != E {
		r = E
		goto M
	}
	F = l + -8
	if uint32(F) < uint32(q) {
		j = q
		goto q
	}
	G = q
	H = F
N:
	s = G
O:
	I = 16843008
	J = g + s
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = 976894522
	N = *(*int32)(unsafe.Add(a, uint32(J+4)))
	O = -2139062144
	if (I-(K^L)|K)&(I-(N^L)|N)&O != O {
		j = s
		goto q
	}
	v = s + 8
	if uint32(v) <= uint32(H) {
		s = v
		goto O
	}
	j = v
q:
	if l == j {
		goto b
	}
	t = 0
P:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g+j+t))))
	if ao == 58 {
		goto Q
	}
	P = t + 1
	if l2-j-i != P {
		t = P
		goto P
	}
	goto b
L:
	G = 0
	H = l + -8
	goto N
Q:
	w = t + j
	goto j
p:
	Q = n + 1
	if uint32(Q) <= uint32(l2) {
		i = Q
		goto A
	}
	goto b
o:
	Fn11158(m, c, e, 0, d, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c+d))))
	if -65 < aq {
		goto n
	}
	goto o
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	Fn12287(m, b+28, b+48)
	a = m.M
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if W == 255 {
		h = V
		goto a
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(aB)
	aE = *(*int64)(unsafe.Add(a, uint32(b)+38))
	*(*int64)(unsafe.Add(a, uint32(b)+18)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+30))
	*(*int64)(unsafe.Add(a, uint32(b)+10)) = aF
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(W)
	Fn12305(m, l0, b+8)
	a = m.M
	goto K
k:
	o = y
	goto f
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az != 1701603686 {
		goto e
	}
	y = 0
	goto k
G:
	R = 1
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	S = c + 2
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if (av^29559|(aw^115))&65535 == 0 {
		y = R
		goto k
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if (ax^29798|(ay^112))&65535 == 0 {
		y = R
		goto k
	}
	goto e
F:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if au != 29559 {
		goto e
	}
	o = 1
	goto f
I:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if as^1886680168|(at^115) != 0 {
		goto e
	}
	o = 1
	goto f
H:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != 1886680168 {
		goto R
	}
	o = 1
	goto f
}
func Fn10730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var br, e, s, V, t, bs, W, bt, X, Y, Z, bu, aa, bv, ab, ac int32
	var ad, ae, af, bw, ag, ah, ai, aj, ak, al, am, B, an, C, ao, ap int32
	var bx, by, aq, ar, D, as, at, f, g, h, bz, bA, E, u, bB, au int32
	var av, l, F, G, n, v, bC, aw, bD, H, I, ax, bE, ay, az, aA int32
	var aB, aC, J, K, bF, aD, aE, aF, aG, aH, aI, w, q, bG, aJ, x int32
	var aK, bH, bI, aL, aM, aN, aO, y, aP, bJ, bK, L, aQ, N, bL, bM int32
	var bN, bO, aR, aS, b, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var c, d, bP, bQ, bR, bS, bT, i, a4, bU, bV, j, z, O, P, bW int32
	var a5 int32
	var a6, a7, a8, a9, o, A, ba, r, bb, Q, bc, bd, be, bf, bX, bg int64
	var bh, k, R, bY, bi, bj, bk, S, p, bl, bm, bZ, bn, T, b0, b1 int64
	var bo, bp, U, bq int64
	_ = bD
	br = m.G0
	e = br - 32
	m.G0 = e
	s = e + 20
	if 10 <= uint32(l2) {
		goto n
	}
	V = 1
	f = V
	g = 0
	h = V
b:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(s+f))) = uint8(g)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if bz != 0 {
		goto o
	}
	if 10 < uint32(l2) {
		u = 1
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+22))
	P = bA
p:
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	a5 = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32(P) >> (uint(a5) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P << (uint(a5) % 32)
q:
	m.G0 = e + 32
	return
n:
	t = 5
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	W = (bs + -48) & 255
	if !(uint32(W) <= 9) {
		f = 1
		g = t
		h = 1
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	X = bt + -48
	if !(uint32(X&255) <= 9) {
		f = 1
		g = t
		h = 1
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if !(uint32((Y+-48)&255) <= 9) {
		f = 1
		g = t
		h = 1
		goto b
	}
	Z = 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	aa = bu + -48
	if 9 < uint32(aa&255) {
		f = Z
		g = t
		h = Z
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bv != 45 {
		f = 1
		g = 3
		h = 1
		goto b
	}
	ab = 6
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if !(uint32((ac+-48)&255) <= 9) {
		f = 1
		g = ab
		h = 1
		goto b
	}
	ad = 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if 9 < uint32((ae+-48)&255) {
		f = ad
		g = ab
		h = ad
		goto b
	}
	af = 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if bw != 45 {
		f = af
		g = 3
		h = af
		goto b
	}
	ag = 7
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if !(uint32((ah+-48)&255) <= 9) {
		f = 1
		g = ag
		h = 1
		goto b
	}
	ai = 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if 9 < uint32((aj+-48)&255) {
		f = ai
		g = ag
		h = ai
		goto b
	}
	ak = 1
	al = 20
	am = ac*10 + ae + -16
	B = am & 255
	if !(uint32(B) <= 12) {
		f = ak
		g = al
		h = 1
		goto b
	}
	an = 255
	C = X&an*100 + W*1000 + (Y*10+32)&254 + aa&an
	ao = int32(1) << (uint(B) % 32)
	if ao&5546 != 0 {
		D = 31
		goto g
	}
	if ao&2640 != 0 {
		goto r
	}
	if B != 2 {
		f = ak
		g = al
		h = 1
		goto b
	}
	ap = C & 65535
	bx = base.I32_rem_u_s(ap, int32(100))
	if bx == 0 {
		goto s
	}
	aq = C & 3
t:
	if aq != 0 {
		goto u
	}
	ar = 29
v:
	D = ar
g:
	as = aj + ah*10
	if uint32((as+-17)&255) < uint32(D) {
		goto w
	}
	at = 1
	f = at
	g = 21
	h = at
	goto b
s:
	by = base.I32_rem_u_s(ap, int32(400))
	aq = by
	goto t
r:
	D = 30
	goto g
u:
	ar = 28
	goto v
w:
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(am)
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(C)
	f = 5
	g = as + -16
	h = 0
	goto b
c:
	a4 = i & 255
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[123]))))
	bV = *(*int32)(unsafe.Add(a, uint32(a4<<2)+uint32(_consts[124])))
	j = Fn12723(m, 72)
	a = m.M
	if j == 0 {
		goto x
	}
	if l2 == 0 {
		O = 1
		goto h
	}
	z = Fn12723(m, l2)
	a = m.M
	if z == 0 {
		goto y
	}
	if l2 == 0 {
		O = z
		goto h
	}
	base.MemoryCopy(m, z, l1, l2)
	O = z
h:
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bU
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = -2147483583
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(j))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto q
d:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aw = bC + -48
	if 9 < uint32(aw&255) {
		i = l
		goto c
	}
	a6 = base.I64_extend_i32_u(aw) & 255
	bD = base.B2i32(17 < uint32(n))
	if 17 < uint32(n) {
		goto z
	}
	H = n
A:
	if H == 0 {
		a9 = a6
		goto B
	}
	I = v
	a7 = a6
	ax = H
C:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ay = bE + -48
	if 9 < uint32(ay&255) {
		i = l
		goto c
	}
	a8 = a7*10 + base.I64_extend_i32_u(ay)&255
	az = ax + -1
	if az != 0 {
		I = I + 1
		a7 = a8
		ax = az
		goto C
	}
	a9 = a8
B:
	if 17 < uint32(n) {
		goto D
	}
	aA = 1
E:
	aB = n + -18
	if uint32(n) < uint32(aB) {
		goto F
	}
	aC = aB
G:
	J = aC
	o = a9
	K = aA
H:
	if J == 0 {
		goto I
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aD = bF + -48
	if 9 < uint32(aD&255) {
		i = l
		goto c
	}
	A = 0
	ba = 10
	r = 32
	bb = int64(uint64(o) >> (uint(r) % 64))
	Q = 4294967295
	bc = o & Q
	bd = ba * bc
	be = int64(uint64(bd)>>(uint(r)%64)) + ba*bb
	bf = be&Q + A*bc
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A*o + A + A*bb + int64(uint64(be)>>(uint(r)%64)) + int64(uint64(bf)>>(uint(r)%64))
	*(*int64)(unsafe.Add(a, uint32(e))) = bf<<(uint(r)%64) | bd&Q
	bX = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if bX != 0 {
		i = l
		goto c
	}
	bg = *(*int64)(unsafe.Add(a, uint32(e)))
	bh = bg + base.I64_extend_i32_u(aD)&255
	if uint64(bg) <= uint64(bh) {
		J = J + -1
		o = bh
		K = K + 1
		goto H
	}
	i = l
	goto c
i:
	l = av
	F = l1
	G = 0
	n = l2 + -1
	v = l1 + 1
	goto d
f:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bB + -43 {
	case 0:
		goto J
	default:
		av = u
		goto i
	case 2:
		goto K
	}
o:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	if 1 < uint32(l2) {
		u = E
		goto f
	}
	if l2 == 0 {
		i = E
		goto c
	}
	av = E
	goto i
J:
	l = u
	F = l1 + 1
	G = 0
	n = l2 + -2
	v = l1 + 2
	goto d
K:
	au = 1
	l = u
	F = l1 + au
	G = au
	n = l2 + -2
	v = l1 + 2
	goto d
z:
	H = 18
	goto A
D:
	aA = v + 18
	goto E
F:
	aC = 0
	goto G
I:
	if G != 0 {
		goto L
	}
	if 0 <= o {
		k = o
		goto j
	}
	i = l
	goto c
j:
	aE = l3 & 255
	switch aE {
	default:
		w = aE
		p = k
	case 1:
		goto M
	case 2:
		goto N
	}
e:
	q = e + 20
	if p < -62167219200 {
		goto O
	}
	if 253402300799 < p {
		goto P
	}
	bl = p + 62167219200
	bm = base.I64_div_u_s(bl, int64(31536000))
	bZ = base.I64_div_u_s(bl, int64(86400))
	if p < -62135683200 {
		bo = 0
		goto Q
	}
	bn = -1
	T = bm + bn
	b0 = base.I64_div_u_s(T, int64(100))
	b1 = base.I64_div_u_s(T, int64(400))
	bo = int64(uint64(T)>>2) - b0 + b1 ^ bn
Q:
	bG = base.I32_rem_u_s(base.I32_wrap_i64(bZ), int32(365))
	aJ = base.I32_wrap_i64(bo + base.I64_extend_i32_u(bG))
	x = base.I32_wrap_i64(bm)
	aK = x & 65535
	bH = base.I32_rem_u_s(aK, int32(100))
	if bH == 0 {
		goto R
	}
	aL = x & 3
S:
	aM = aJ + 1
	if 32767 <= uint32(aJ&65535) {
		goto T
	}
	aR = base.B2i32(aL == 0)
	aS = x
	b = aM
U:
	if aR != 0 {
		goto V
	}
	aT = b & 65535
	if uint32(aT) < 32 {
		goto W
	}
	if uint32(aT) < 60 {
		goto X
	}
	aU = b & 65535
	if uint32(aU) < 91 {
		goto Y
	}
	if uint32(aU) < 121 {
		goto Z
	}
	aV = b & 65535
	if uint32(aV) < 152 {
		goto aa
	}
	if uint32(aV) < 182 {
		goto ab
	}
	aW = b & 65535
	if uint32(aW) < 213 {
		goto ac
	}
	if uint32(aW) < 244 {
		goto ad
	}
	aX = b & 65535
	if uint32(aX) < 274 {
		goto ae
	}
	if uint32(aX) < 305 {
		goto af
	}
	if uint32(b&65535) < 335 {
		goto ag
	}
	c = 786432
	d = b + -78
a:
	bp = 86400
	U = base.I64_rem_s(p, bp)
	if U < 0 {
		goto ah
	}
	bq = U
ai:
	*(*uint32)(unsafe.Add(a, uint32(q)+8)) = uint32(bq)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = d<<24 | c | aS&65535
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bP)
k:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if bQ != 1 {
		goto aj
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	i = bR
	goto c
L:
	if 9223372036854775808 < uint64(o) {
		i = l
		goto c
	}
	k = 0 - o
	goto j
N:
	if -1 < k {
		bi = k
		goto l
	}
	if k != int64(-9223372036854775807-1) {
		goto ak
	}
	i = 37
	goto c
M:
	R = base.I64_rem_s(k, int64(1000))
	aF = base.I32_wrap_i64(R) * 1000
	if R < 0 {
		goto al
	}
	aG = aF
am:
	bY = base.I64_div_s(k, int64(1000))
	w = aG
	p = R>>63 + bY
	goto e
al:
	aG = aF + 1000000
	goto am
l:
	if uint64(bi) < 20000000001 {
		w = 0
		p = k
		goto e
	}
	bj = 1000
	bk = base.I64_div_s(k, bj)
	S = k - bk*bj
	aH = base.I32_wrap_i64(S) * 1000
	if S < 0 {
		goto an
	}
	aI = aH
ao:
	w = aI
	p = S>>63 + bk
	goto e
ak:
	bi = 0 - k
	goto l
an:
	aI = aH + 1000000
	goto ao
P:
	bN = 38
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(bN)
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bO)
	goto k
O:
	bL = 37
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(bL)
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bM)
	goto k
R:
	bI = base.I32_rem_u_s(aK, int32(400))
	aL = bI
	goto S
T:
	aN = x
	aO = aM
ap:
	y = aN + -1
	aP = y & 65535
	bJ = base.I32_rem_u_s(aP, int32(100))
	if bJ == 0 {
		goto aq
	}
	L = y & 3
ar:
	if L != 0 {
		goto as
	}
	aQ = 366
at:
	N = base.I32_extend16_s(aQ + aO)
	if N < 1 {
		aN = y
		aO = N
		goto ap
	}
	aR = base.B2i32(L == 0)
	aS = y
	b = N
	goto U
aq:
	bK = base.I32_rem_u_s(aP, int32(400))
	L = bK
	goto ar
as:
	aQ = 365
	goto at
au:
	c = 655360
	d = b + -18
	goto a
av:
	c = 589824
	d = b + 12
	goto a
aw:
	c = 524288
	d = b + 43
	goto a
ax:
	c = 458752
	d = b + 74
	goto a
ay:
	c = 393216
	d = b + 104
	goto a
az:
	c = 327680
	d = b + -121
	goto a
aA:
	c = 262144
	d = b + -91
	goto a
aB:
	c = 196608
	d = b + -60
	goto a
aC:
	c = 131072
	d = b + -31
	goto a
aD:
	c = 65536
	d = b
	goto a
af:
	c = 655360
	d = b + -17
	goto a
ae:
	c = 589824
	d = b + 13
	goto a
ad:
	c = 524288
	d = b + 44
	goto a
ac:
	c = 458752
	d = b + 75
	goto a
ab:
	c = 393216
	d = b + 105
	goto a
aa:
	c = 327680
	d = b + -120
	goto a
Z:
	c = 262144
	d = b + -90
	goto a
Y:
	c = 196608
	d = b + -59
	goto a
X:
	c = 131072
	d = b + -31
	goto a
W:
	c = 65536
	d = b
	goto a
m:
	c = 720896
	d = a3
	goto a
V:
	aY = b & 65535
	if uint32(aY) < 32 {
		goto aD
	}
	if uint32(aY) < 61 {
		goto aC
	}
	aZ = b & 65535
	if uint32(aZ) < 92 {
		goto aB
	}
	if uint32(aZ) < 122 {
		goto aA
	}
	a0 = b & 65535
	if uint32(a0) < 153 {
		goto az
	}
	if uint32(a0) < 183 {
		goto ay
	}
	a1 = b & 65535
	if uint32(a1) < 214 {
		goto ax
	}
	if uint32(a1) < 245 {
		goto aw
	}
	a2 = b & 65535
	if uint32(a2) < 275 {
		goto av
	}
	if uint32(a2) < 306 {
		goto au
	}
	if uint32(b&65535) < 336 {
		goto aE
	}
	c = 786432
	d = b + -79
	goto a
ag:
	a3 = b + -48
	goto m
aE:
	a3 = b + -49
	goto m
ah:
	bq = U + bp
	goto ai
aj:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bS|w == 0 {
		bT = *(*int32)(unsafe.Add(a, uint32(e)+24))
		P = bT
		goto p
	}
	i = 4
	goto c
y:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, b, I, aM, aN, aO, aP, x, J, W, aQ, X, Y, Z, aa, ab int32
	var ac, aR, K, L, ad, ae, af, aS, p, c, aT, h, aU, aV, ag, ah int32
	var y, ai, aj, ak, N, l, z, O, P, aW, aX, aY, aZ, al, q, am int32
	var an, d, a0, i, a1, a2, ao, ap, A, aq, ar, as, Q, n, B, R int32
	var S, a3, a4, a5, a6, at, au, T, av, e, a7, a8, aw, r, ax, C int32
	var ay, az, aA, aB, D, E, F, aC, U, o, f, a9, g, ba, bb, bc int32
	var bd, be, bf, u, bg, bh, aD, aE, v, bi, bj, bk, bl, bm, bn, G int32
	var w, s, bo, bp, aF, H, aG, aH, bq, t, br, bs, aI, bt, bu, bv int32
	var V, bw, j, bx, by, k, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, aJ, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, aK, bR, bS, bT, bU, bV, bW, bX int64
	_, _ = aQ, bt
	aL = m.G0
	b = aL - 208
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, _consts[108]))
	if I <= -1 {
		goto m
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = I + 1
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if aN == aM {
		goto n
	}
	aO = 0
	aP = m.G0
	x = aP - 16
	m.G0 = x
	J = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if J == 1 {
		goto o
	}
	W = J
p:
	*(*uint8)(unsafe.Add(a, _consts[109])) = uint8(W)
	if J != 1 {
		goto c
	}
	aQ = 0
	X = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	Y = 1
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(X)
	if X == Y {
		goto q
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[126]))
	if aa == Z {
		goto r
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[127]))
	aR = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, _consts[128])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[126])) = ab
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(ab)
	K = Z
s:
	L = *(*int32)(unsafe.Add(a, uint32(ac+K)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ae
	if ae != 0 {
		goto f
	}
	Fn2144(m, L)
	a = m.M
f:
	af = K + 4
	if aa<<2 != af {
		K = af
		goto s
	}
	if aR == 0 {
		goto c
	}
	Fn12725(m, ac)
	a = m.M
c:
	m.G0 = x + 16
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	Fn8609(m, b+168, 19597216, l1, l2, b, 3)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if bA == 1 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 0 {
		goto t
	}
	c = b + 168
	aT = m.G0
	h = aT - 48
	m.G0 = h
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if aV&16 != 0 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < ag {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = ag + 1
v:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
w:
	y = Fn12722(m, 8)
	a = m.M
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ai)
	P = aj
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	m.G0 = h + 48
	aW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aW == 0 {
		goto y
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bI
	Fn8641(m, b+24, 19589395, 10, b+136)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	G = aZ
	w = aY
	s = aX
d:
	if G != 1 {
		goto z
	}
	if w != 0 {
		goto A
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = bp + 88
	H = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = s
	if H == bo {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aH
	if aH != 0 {
		goto b
	}
	Fn2144(m, H)
	a = m.M
b:
	aI = 0
B:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = bu + -1
	m.G0 = b + 208
	return aI
C:
	by = m.G0
	k = by - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19759420
	bz = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(bz)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bw = m.G0
	j = bw - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19759420
	bx = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bv = m.G0
	V = bv - 16
	m.G0 = V
	if I != -1 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, V+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	W = aO
	goto p
r:
	aS = 0
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(aS)
	goto c
q:
	Fn10203(m, x+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	G = bn
	w = bm
	s = bl
	goto d
E:
	Fn8633(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	ak = Fn3114(m, p, h+44)
	a = m.M
	if ak == 0 {
		Fn8616(m, h+8)
		a = m.M
		bB = *(*int64)(unsafe.Add(a, uint32(h)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = bB
		N = h + 16
		bC = *(*int64)(unsafe.Add(a, uint32(N)))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = bC
		bD = *(*int64)(unsafe.Add(a, uint32(N)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = bD
		bE = *(*int64)(unsafe.Add(a, uint32(N)+16))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = bE
		P = 1
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if l != 0 {
		goto F
	}
	O = 1
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	P = 0
	goto h
F:
	z = Fn12722(m, l)
	a = m.M
	if z == 0 {
		goto E
	}
	if l == 0 {
		O = z
		goto i
	}
	base.MemoryCopy(m, z, ak, l)
	O = z
	goto i
y:
	al = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aJ
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == 0 {
		goto C
	}
	am = base.I32_wrap_i64(aJ)
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = b + 168
	a0 = m.G0
	i = a0 - 48
	m.G0 = i
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if a2&16 != 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < ao {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = ao + 1
H:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
I:
	A = Fn12722(m, 8)
	a = m.M
	if A == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aq)
	S = ar
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	m.G0 = i + 48
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a3 == 0 {
		goto K
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bQ
	Fn8641(m, b+64, 19589405, 16, b+136)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	D = a6
	E = a5
	F = a4
k:
	if am == 0 {
		G = D
		w = E
		s = F
		goto d
	}
	Fn12726(m, an)
	a = m.M
	G = D
	w = E
	s = F
	goto d
L:
	Fn8633(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	as = Fn3114(m, q, i+44)
	a = m.M
	if as == 0 {
		Fn8616(m, i+8)
		a = m.M
		bJ = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = bJ
		Q = i + 16
		bK = *(*int64)(unsafe.Add(a, uint32(Q)))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = bK
		bL = *(*int64)(unsafe.Add(a, uint32(Q)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = bL
		bM = *(*int64)(unsafe.Add(a, uint32(Q)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = bM
		S = 1
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if n != 0 {
		goto M
	}
	R = 1
l:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	S = 0
	goto j
M:
	B = Fn12722(m, n)
	a = m.M
	if B == 0 {
		goto L
	}
	if n == 0 {
		R = B
		goto l
	}
	base.MemoryCopy(m, B, as, n)
	R = B
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = am
	o = b + 168
	f = b + 136
	a9 = m.G0
	g = a9 - 48
	m.G0 = g
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn8599(m, g+8, ba, l0)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bb != 1 {
		goto N
	}
	bR = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if bc == 0 {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn12725(m, bd)
	a = m.M
O:
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if be == 0 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Fn12725(m, bf)
	a = m.M
P:
	u = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if u == 0 {
		goto a
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[108]))
	if bg < bh {
		goto Q
	}
	Fn8601(m, u)
	a = m.M
a:
	m.G0 = g + 48
	bj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bj != 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aI = bk
	goto B
R:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
S:
	U = e
	goto e
K:
	at = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	aK = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aK
	au = base.I32_wrap_i64(aK)
	T = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == T {
		U = T
		goto e
	}
	if e == 20198636 {
		U = T
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if a8&32 != 0 {
		goto R
	}
	aw = *(*int32)(unsafe.Add(a, _consts[116]))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = aw + 1
T:
	r = b + 168
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
U:
	C = Fn12722(m, 8)
	a = m.M
	if C != 0 {
		goto V
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8641(m, b+104, 19592732, 7, b+168)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au == 0 {
		D = aB
		E = aA
		F = az
		goto k
	}
	Fn12726(m, av)
	a = m.M
	D = aB
	E = aA
	F = az
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ay)
	goto W
N:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(v)+60)) = bi
	bV = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+52)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+44)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(v)+36)) = bX
	goto a
Q:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto a
	}
	Fn2144(m, u)
	a = m.M
	goto a
A:
	br = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(s+12)))
	Fn8567(m, w, br, bs)
	a = m.M
	goto b
z:
	bq = m.G0
	t = bq - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(t))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(t)
	Fn8594(m, 16780778, t+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, y, ag, c, ah, ai, aj, o, ak, p, al, g, z, K, am int32
	var L, A, N, an, ao, ap, aq, ar, B, O, as, n, C, P, at, au int32
	var av, aw, h, ax, q, ay, i, D, Q, az, R, E, aA, aB, aC, aD int32
	var S, T, aE, U, aF, aG, V, aH, aI, W, F, j, G, aJ, X, aK int32
	var d, aL, H, aM, aN, I, aO, aP, Y, aQ, Z, aa, aR, ab, ac, aS int32
	var aT, aU, aV, J, ad, aW, e, aX, r, aY, aZ, s, t, u, a0, a1 int32
	var f, a2, a3, v, a4, k, a5, w, a6, x, a7, l int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, ae, bk, bl, bm int64
	var bn, bo, bp int64
	af = m.G0
	b = af - 128
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == ag {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 4
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ah != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aj != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = o
	ak = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if o != ak {
		goto c
	}
	p = c + 64
	al = m.G0
	g = al - 16
	m.G0 = g
	z = 4
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	L = K << 1
	if uint32(z) < uint32(L) {
		goto k
	}
	A = z
l:
	N = 4
	Fn11529(m, g+z, K, am, A, N, N)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if an != 1 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, ao, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a7 = m.G0
	l = a7 - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(l))) = 19773180
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l)
	Fn8594(m, 16780778, l+8, 19773212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a6 = m.G0
	x = a6 - 16
	m.G0 = x
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(x+15)
	Fn8594(m, 16780778, x, 19770448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a5 = m.G0
	w = a5 - 16
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(w+15)
	Fn8594(m, 16780778, w, 19770512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a4 = m.G0
	k = a4 - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 31
	*(*int32)(unsafe.Add(a, uint32(k))) = 19773180
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(k)
	Fn8594(m, 16780778, k+8, 19773212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a3 = m.G0
	v = a3 - 16
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(v+15)
	Fn8594(m, 16780778, v, 19770208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a1 = m.G0
	f = a1 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 65
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19773100
	a2 = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19773132
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 128
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -3
	goto d
c:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+68))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(ar+o<<2))) = B
	O = 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = o + O
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as + O
	Fn11903(m, b+64, c, B, B, b, ai)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if P == -2 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	s = n
	t = P
	u = C
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = bp
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = a0
	goto d
k:
	A = L
	goto l
m:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aq
	m.G0 = g + 16
	goto c
r:
	au = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if au != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if av == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if h != ax {
		goto e
	}
	q = c + 52
	ay = m.G0
	i = ay - 16
	m.G0 = i
	D = 4
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	R = Q << 1
	if uint32(D) < uint32(R) {
		goto s
	}
	E = D
t:
	Fn11529(m, i+D, Q, az, E, 4, 16)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aA != 1 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, aB, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = 1
	T = h + S
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = T
	aE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	U = aE + h<<4
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(U))) = 9
	aF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aF != S {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+88))
	V = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(aG+T<<4) <= uint32(V) {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aH + 1
	s = n
	t = 38
	u = V
	goto a
s:
	E = R
	goto t
u:
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aD
	m.G0 = i + 16
	goto e
f:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	W = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	if W != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	F = b + 64
	j = c + 36
	G = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(G) <= uint32(n) {
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+52))
	X = 4
	aK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	d = aK + n<<(uint(X)%32)
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aL {
	default:
		aa = X
	case 2:
		goto w
	case 4, 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8, 9:
		goto b
	}
A:
	*(*int32)(unsafe.Add(a, uint32(d+aa))) = h
b:
	*(*int32)(unsafe.Add(a, uint32(F))) = -2
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ab = aR + 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == -2 {
		goto C
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	aS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	s = aT
	t = ac
	u = aU
	goto a
x:
	aa = 12
	goto A
g:
	Y = aJ + 4
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = Y
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aQ == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if uint32(Y+G<<4) <= uint32(Z) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(F))) = 38
	goto B
z:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if I != aO {
		goto D
	}
	Fn11551(m, d+4)
	a = m.M
D:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aP+I<<2))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I + 1
	goto g
y:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H != aM {
		goto E
	}
	Fn11551(m, d+4)
	a = m.M
E:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aN+H<<2))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = H + 1
	goto g
w:
	Fn8594(m, 19773752, 73, 19773788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8611(m, n, G, 19773736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if ab != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = -1
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aV == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(J) < uint32(ad) {
		goto G
	}
	aW = m.G0
	e = aW - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	ae = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ae | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ae | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19773148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(aY+J<<2))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aZ + 1
	s = h
	t = -2
	u = C
	goto a
F:
	aX = m.G0
	r = aX - 16
	m.G0 = r
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(r+15)
	Fn8594(m, 16780778, r, 19770224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aY, b, aZ, a0, U, a1, a2, a3, e, l, v, V, G, a4, d, w int32
	var a5, a6, a7, W, X, a8, Y, Z, a9, H, n, I, aa, ba, bb, bc int32
	var ab, bd, ac, be, f, ad, ae, bf, bg, J, af, ag, bh, ah, K, ai int32
	var aj, ak, al, bi, bj, bk, am, k, x, bl, h, i, bm, an, ao, bn int32
	var bo, o, bp, ap, L, aq, y, p, q, bq, ar, br, z, as, at, au int32
	var av, aw, ax, ay, az, j, bs, aA, aB, bt, bu, r, bv, aC, N, aD int32
	var A, s, t, bw, aE, bx, B, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, C, aP, O, by, c, D, bz, bA, bB, bC, aQ, aR, bD, bE, P int32
	var u, Q, bF, bG, bH, bI, bJ, E, F, bK, bL, bM, g, R int32
	var aS, bN, S, aT, bO, aU, T, aV, bP, aW, bQ, bR, bS, bT, bU, bV int64
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, aX int64
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if aZ == -1 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a0 != 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+304))
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+308))
	if a1 != a2 {
		goto e
	}
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+600))
	if a3 == -1 {
		goto k
	}
	e = b + 64
	l = l0 + 1380
	v = l1 + 600
	V = 4
	G = 0
	a4 = m.G0
	d = a4 - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, uint32(l)+36))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+354)))
	if a5 != 1 {
		goto l
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+355)))
	if a6 != 0 {
		goto m
	}
l:
	Fn11721(m, e, l, v, l2, V, G)
	a = m.M
a:
	m.G0 = d + 16
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab != 2 {
		R = ab
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	ac = 16
	be = m.G0
	f = be - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(f))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19769396
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + ac
	aS = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aS)%64) | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aS)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+ac, 19772092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 112
	return base.B2i32(R == 1)
n:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	bM = m.G0
	g = bM - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19769396
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 64
	aX = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aX)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aX)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 19769428)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8594(m, 19762028, 51, 19769216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8672(m, 19631636, 43, 19772076)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	if ad == 2 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if bf != 1 {
		goto p
	}
	if 128 < uint32(ae) {
		goto c
	}
p:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+1356))
	if ad&1 != 0 {
		goto q
	}
	J = 2097152
r:
	af = int32(uint32(J)>>5) + base.B2i32(J&24 != 0)
	if 134217728 <= uint32(af) {
		goto s
	}
	ag = af << 5
t:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+1376))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+336))
	if ah == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aj = K - ai
	if uint32(K) < uint32(aj) {
		goto u
	}
	ak = aj
v:
	al = base.I32_div_u_s(ag, ah)
	if uint32(al-base.B2i32(al != 0)) < uint32(ak) {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+724))
	if bi != -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+748)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+740)) = 4
	*(*int64)(unsafe.Add(a, uint32(l1)+732)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+724)) = 17179869184
w:
	bN = *(*int64)(unsafe.Add(a, uint32(l2)))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	Fn11719(m, b+16, l0+1352, l1+724, b+64, 4, 0)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if am == 2 {
		goto n
	}
	R = am
	goto b
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+324))
	W = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	X = W << 1
	if uint32(X) <= uint32(G) {
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+348))
	if a8 != 1 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	Y = 2
	Fn11721(m, d+8, l, v, l2, d, Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if Z != Y {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a9
	goto a
A:
	Fn8633(m, 4, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11721(m, e, l, v, l2, V, G)
	a = m.M
	goto a
f:
	Fn12725(m, n)
	a = m.M
	goto a
B:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	goto f
z:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	goto a
y:
	H = W << 3
	n = Fn12722(m, H)
	a = m.M
	if n == 0 {
		goto A
	}
	I = H + -4
	if I == 0 {
		goto C
	}
	base.MemoryFill(m, n, int32(0), I)
C:
	*(*int32)(unsafe.Add(a, uint32(I+n))) = 0
	Fn11721(m, d+8, l, v, l2, n, X)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aa != 2 {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ba
	goto f
c:
	k = l0 + 1328
	x = l1 + 616
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+616))
	if bl != -1 {
		goto D
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	aT = 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 17179869184
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+336))
	Fn11628(m, h, bm)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(i)+324))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if ao != 0 {
		goto E
	}
	o = 0
F:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = o
	bp = *(*int32)(unsafe.Add(a, uint32(i)+348))
	ap = bp << 1
	if uint32(ap) < uint32(o) {
		goto G
	}
	L = ap
H:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = L
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(i)+336)))
	aU = bO * base.I64_extend_i32_u(o)
	if base.I32_wrap_i64(int64(uint64(aU)>>32)) != 0 {
		goto g
	}
	aq = base.I32_wrap_i64(aU)
	y = aq + L
	if uint32(y) < uint32(aq) {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if uint32(y) <= uint32(p) {
		az = y
		goto I
	}
	q = y - p
	bq = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if uint32(q) <= uint32(bq-p) {
		z = p
		goto J
	}
	ar = 4
	Fn11525(m, b+44, p, q, ar, ar)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(h)+36))
	z = br
J:
	as = *(*int32)(unsafe.Add(a, uint32(h)+32))
	at = 2
	au = as + z<<(uint(at)%32)
	if uint32(q) < uint32(at) {
		ax = z
		ay = au
		goto K
	}
	av = q<<2 + -4
	if av == 0 {
		goto L
	}
	base.MemoryFill(m, au, int32(0), av)
L:
	aw = z + q
	ax = aw + -1
	ay = as + aw<<2 + -4
K:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = ax + 1
I:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = az
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	aV = 4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 17179869184
	j = b + 64
	bs = *(*int32)(unsafe.Add(a, uint32(i)+336))
	Fn11628(m, j, bs)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(i)+324))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if aB != 0 {
		goto M
	}
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = r
	bv = *(*int32)(unsafe.Add(a, uint32(i)+348))
	aC = bv << 1
	if uint32(aC) < uint32(r) {
		goto O
	}
	N = aC
P:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = N
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(i)+336)))
	aW = bP * base.I64_extend_i32_u(r)
	if base.I32_wrap_i64(int64(uint64(aW)>>32)) != 0 {
		goto h
	}
	aD = base.I32_wrap_i64(aW)
	A = aD + N
	if uint32(A) < uint32(aD) {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if uint32(A) <= uint32(s) {
		aM = A
		goto Q
	}
	t = A - s
	bw = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if uint32(t) <= uint32(bw-s) {
		B = s
		goto R
	}
	aE = 4
	Fn11525(m, b+92, s, t, aE, aE)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(j)+36))
	B = bx
R:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aG = 2
	aH = aF + B<<(uint(aG)%32)
	if uint32(t) < uint32(aG) {
		aK = B
		aL = aH
		goto S
	}
	aI = t<<2 + -4
	if aI == 0 {
		goto T
	}
	base.MemoryFill(m, aH, int32(0), aI)
T:
	aJ = B + t
	aK = aJ + -1
	aL = aF + aJ<<2 + -4
S:
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = aK + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aM
	*(*int32)(unsafe.Add(a, uint32(l1)+624)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+616)) = 17179869184
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+628)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+636)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+644)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+652)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+660)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+668)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+676)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+684)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+692)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+700)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l1)+708)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l1)+716)) = b1
D:
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	aO = b + 8
	C = b + 64
	aP = 4
	O = 0
	by = m.G0
	c = by - 32
	m.G0 = c
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(D)+354)))
	if bz != aN {
		goto U
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(D)+355)))
	if bA != 0 {
		goto V
	}
U:
	Fn11723(m, c+20, k, x, C, aP, O)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bB == 0 {
		goto i
	}
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	E = bJ
	F = 1
d:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(aO))) = F
	m.G0 = c + 32
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = bK
	goto b
s:
	ag = -1
	goto t
q:
	J = bg << 3
	goto r
u:
	ak = 0
	goto v
E:
	bn = *(*int32)(unsafe.Add(a, uint32(an)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+ao<<3+-4)))
	o = bo
	goto F
G:
	L = o
	goto H
g:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bt = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+aB<<3+-4)))
	r = bu
	goto N
O:
	N = r
	goto P
h:
	Fn8568(m, 19772824, 34, 19772860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bE = *(*int32)(unsafe.Add(a, uint32(D)+348))
	if bE == 1 {
		goto Y
	}
	P = aQ << 3
	u = Fn12722(m, P)
	a = m.M
	if u == 0 {
		goto Z
	}
	Q = P + -4
	if Q == 0 {
		goto aa
	}
	base.MemoryFill(m, u, int32(0), Q)
aa:
	*(*int32)(unsafe.Add(a, uint32(Q+u))) = 0
	Fn11723(m, c+20, k, x, C, u, aR)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn12725(m, u)
	a = m.M
	E = bG
	F = bF
	goto d
i:
	E = k
	F = 0
	goto d
V:
	bC = *(*int32)(unsafe.Add(a, uint32(D)+324))
	aQ = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	aR = aQ << 1
	if uint32(O) < uint32(aR) {
		goto X
	}
	Fn11723(m, c+20, k, x, C, aP, O)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bD != 0 {
		goto W
	}
	goto i
Z:
	Fn8633(m, 4, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn11723(m, c+20, k, x, C, c+12, 2)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	E = bI
	F = bH
	goto d
}
func Fn11726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, d, C, i, D, E, F, G, H, k, I, J, l, n, o int32
	var e, K, L, N, O, P, Q, R, S, T, p, U, q, V, W, X int32
	var Y, Z, r, s, t, f, aa, ab, ac, ad, ae, af, ag, ah, ai, u int32
	var aj, ak, al, am, an, ao, v, w, x, g, ap, aq, ar, as, at, au int32
	var av, aw, ax, j, ay, az, aA, aB, aC, aD, y, z, A, h, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, c int32
	B = m.G0
	b = B - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch C {
	default:
		i = 4
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + i
		D = *(*int32)(unsafe.Add(a, uint32(l1)))
		E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		F = *(*int32)(unsafe.Add(a, uint32(E)+12))
		G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 19775770, i)
		a = m.M
		H = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(H)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(G)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		k = 1
		I = Fn8678(m, b+8, 19775774, i, d+k, 4869)
		a = m.M
		J = Fn8678(m, I, 19775778, 6, b+i, 4711)
		a = m.M
		l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		o = l | n
		if l != k {
			c = o
		} else {
			if n&1 != 0 {
				c = o
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(J)))
				K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
				if K&128 != 0 {
					Q = *(*int32)(unsafe.Add(a, uint32(e)))
					R = *(*int32)(unsafe.Add(a, uint32(e)+4))
					S = *(*int32)(unsafe.Add(a, uint32(R)+12))
					T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19774971, 1)
					a = m.M
					c = T
				} else {
					L = *(*int32)(unsafe.Add(a, uint32(e)))
					N = *(*int32)(unsafe.Add(a, uint32(e)+4))
					O = *(*int32)(unsafe.Add(a, uint32(N)+12))
					P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 19630533, 2)
					a = m.M
					c = P
				}
			}
		}
	case 1:
		p = 4
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + p
		U = *(*int32)(unsafe.Add(a, uint32(l1)))
		q = 6
		V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		W = *(*int32)(unsafe.Add(a, uint32(V)+12))
		X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 19775784, q)
		a = m.M
		Y = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(Y)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(X)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		Z = Fn8678(m, b+8, 19775778, q, b+p, 4711)
		a = m.M
		r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		t = r | s
		if r != 1 {
			c = t
		} else {
			if s&1 != 0 {
				c = t
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(Z)))
				aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
				if aa&128 != 0 {
					af = *(*int32)(unsafe.Add(a, uint32(f)))
					ag = *(*int32)(unsafe.Add(a, uint32(f)+4))
					ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
					ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, af, 19774971, 1)
					a = m.M
					c = ai
				} else {
					ab = *(*int32)(unsafe.Add(a, uint32(f)))
					ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
					ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
					ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, ab, 19630533, 2)
					a = m.M
					c = ae
				}
			}
		}
	case 2:
		u = 4
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + u
		aj = *(*int32)(unsafe.Add(a, uint32(l1)))
		ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
		am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, 19775790, 15)
		a = m.M
		an = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(an)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(am)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		ao = Fn8678(m, b+8, 19775805, 3, b+u, 4711)
		a = m.M
		v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		x = v | w
		if v != 1 {
			c = x
		} else {
			if w&1 != 0 {
				c = x
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(ao)))
				ap = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
				if ap&128 != 0 {
					au = *(*int32)(unsafe.Add(a, uint32(g)))
					av = *(*int32)(unsafe.Add(a, uint32(g)+4))
					aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
					ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, au, 19774971, 1)
					a = m.M
					c = ax
				} else {
					aq = *(*int32)(unsafe.Add(a, uint32(g)))
					ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
					as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
					at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, 19630533, 2)
					a = m.M
					c = at
				}
			}
		}
	case 3:
		j = 4
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + j
		ay = *(*int32)(unsafe.Add(a, uint32(l1)))
		az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
		aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, 19775808, 19)
		a = m.M
		aC = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aC)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aB)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		aD = Fn8678(m, b+8, 19775827, j, b+j, 4969)
		a = m.M
		y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		A = y | z
		if y != 1 {
			c = A
		} else {
			if z&1 != 0 {
				c = A
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(aD)))
				aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+10)))
				if aE&128 != 0 {
					aJ = *(*int32)(unsafe.Add(a, uint32(h)))
					aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
					aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
					aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, aJ, 19774971, 1)
					a = m.M
					c = aM
				} else {
					aF = *(*int32)(unsafe.Add(a, uint32(h)))
					aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
					aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
					aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aF, 19630533, 2)
					a = m.M
					c = aI
				}
			}
		}
	}
	m.G0 = b + 16
	return c & 1
}
func Fn12126(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bW, b, az, x, y, z, A, aA, aB, aC, aD, aE, d, aF, B, aG int32
	var aH, bX, C, D, E, F, G, aI, aJ, aK, aL, aM, e, aN, H, aO int32
	var aP, bY, I, J, K, L, N, aQ, aR, aS, aT, aU, f, aV, O, aW int32
	var aX, bZ, P, Q, R, S, T, aY, aZ, a0, a1, a2, g, a3, U, a4 int32
	var a5, b0, V, W, X, Y, Z, a6, a7, a8, a9, ba, h, bb, aa, bc int32
	var bd, b1, ab, ac, ad, ae, af, be, bf, bg, bh, bi, i, bj, ag, bk int32
	var bl, b2, ah, ai, aj, ak, al, bm, bn, bo, bp, bq, j, br, am, bs int32
	var bt, b3, an, ao, ap, aq, ar, bu, bv, bw, bx, by, k, bz, bA, l int32
	var b4, as, at, au, av, aw, bB, bC, bD, bE, bF, ax, bG, c, bH, n int32
	var bI, o, bJ, p, bK, q, r, s, bL, bM, bN, t, u, bO, bP, ay int32
	var bQ, bR, bS, bT, v, w, bU, bV, b5, b6 int32
	var b7, b8 int64
	bW = m.G0
	b = bW - 16
	m.G0 = b
	az = 10
	if uint32(l2) < uint32(az) {
		goto k
	}
	x = az
l:
	y = 0
	if x == y {
		d = y
		goto a
	}
	z = 19942649
	A = l1
	aA = x
m:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aB != aC {
		goto n
	}
	aD = 1
	aE = aA + -1
	if aE != 0 {
		z = z + aD
		A = A + aD
		aA = aE
		goto m
	}
	d = y
a:
	if d != 0 {
		goto o
	}
	aF = 10 - l2
p:
	if 0 < aF {
		goto q
	}
	B = 85
r:
	aG = B | 42
	aH = aG << 4
	bX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[129])))
	C = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[130])))
	if uint32(C) < uint32(l2) {
		goto s
	}
	D = l2
t:
	E = 0
	if D == E {
		e = E
		goto b
	}
	F = bX
	G = l1
	aI = D
u:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aJ != aK {
		goto v
	}
	aL = 1
	aM = aI + -1
	if aM != 0 {
		F = F + aL
		G = G + aL
		aI = aM
		goto u
	}
	e = E
b:
	if e != 0 {
		goto w
	}
	aN = C - l2
x:
	if 0 < aN {
		goto y
	}
	H = aG
z:
	aO = H + 21
	aP = aO << 4
	bY = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[129])))
	I = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[130])))
	if uint32(I) < uint32(l2) {
		goto A
	}
	J = l2
B:
	K = 0
	if J == K {
		f = K
		goto c
	}
	L = bY
	N = l1
	aQ = J
C:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aR != aS {
		goto D
	}
	aT = 1
	aU = aQ + -1
	if aU != 0 {
		L = L + aT
		N = N + aT
		aQ = aU
		goto C
	}
	f = K
c:
	if f != 0 {
		goto E
	}
	aV = I - l2
F:
	if 0 < aV {
		goto G
	}
	O = aO
H:
	aW = O + 11
	aX = aW << 4
	bZ = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[129])))
	P = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[130])))
	if uint32(P) < uint32(l2) {
		goto I
	}
	Q = l2
J:
	R = 0
	if Q == R {
		g = R
		goto d
	}
	S = bZ
	T = l1
	aY = Q
K:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aZ != a0 {
		goto L
	}
	a1 = 1
	a2 = aY + -1
	if a2 != 0 {
		S = S + a1
		T = T + a1
		aY = a2
		goto K
	}
	g = R
d:
	if g != 0 {
		goto M
	}
	a3 = P - l2
N:
	if 0 < a3 {
		goto O
	}
	U = aW
P:
	a4 = U + 5
	a5 = a4 << 4
	b0 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[129])))
	V = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[130])))
	if uint32(V) < uint32(l2) {
		goto Q
	}
	W = l2
R:
	X = 0
	if W == X {
		h = X
		goto e
	}
	Y = b0
	Z = l1
	a6 = W
S:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if a7 != a8 {
		goto T
	}
	a9 = 1
	ba = a6 + -1
	if ba != 0 {
		Y = Y + a9
		Z = Z + a9
		a6 = ba
		goto S
	}
	h = X
e:
	if h != 0 {
		goto U
	}
	bb = V - l2
V:
	if 0 < bb {
		goto W
	}
	aa = a4
X:
	bc = aa + 3
	bd = bc << 4
	b1 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[129])))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[130])))
	if uint32(ab) < uint32(l2) {
		goto Y
	}
	ac = l2
Z:
	ad = 0
	if ac == ad {
		i = ad
		goto f
	}
	ae = b1
	af = l1
	be = ac
aa:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bf != bg {
		goto ab
	}
	bh = 1
	bi = be + -1
	if bi != 0 {
		ae = ae + bh
		af = af + bh
		be = bi
		goto aa
	}
	i = ad
f:
	if i != 0 {
		goto ac
	}
	bj = ab - l2
ad:
	if 0 < bj {
		goto ae
	}
	ag = bc
af:
	bk = ag + 1
	bl = bk << 4
	b2 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[129])))
	ah = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[130])))
	if uint32(ah) < uint32(l2) {
		goto ag
	}
	ai = l2
ah:
	aj = 0
	if ai == aj {
		j = aj
		goto g
	}
	ak = b2
	al = l1
	bm = ai
ai:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bn != bo {
		goto aj
	}
	bp = 1
	bq = bm + -1
	if bq != 0 {
		ak = ak + bp
		al = al + bp
		bm = bq
		goto ai
	}
	j = aj
g:
	if j != 0 {
		goto ak
	}
	br = ah - l2
al:
	if 0 < br {
		goto am
	}
	am = bk
an:
	bs = am + 1
	bt = bs << 4
	b3 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[129])))
	an = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[130])))
	if uint32(an) < uint32(l2) {
		goto ao
	}
	ao = l2
ap:
	ap = 0
	if ao == ap {
		k = ap
		goto h
	}
	aq = b3
	ar = l1
	bu = ao
aq:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bv != bw {
		goto ar
	}
	bx = 1
	by = bu + -1
	if by != 0 {
		aq = aq + bx
		ar = ar + bx
		bu = by
		goto aq
	}
	k = ap
h:
	if k != 0 {
		goto as
	}
	bz = an - l2
at:
	if 0 < bz {
		goto au
	}
	bA = bs
av:
	l = bA << 4
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	if uint32(as) < uint32(l2) {
		goto aw
	}
	at = l2
ax:
	au = 0
	if at == au {
		ax = au
		goto i
	}
	av = b4
	aw = l1
	bB = at
ay:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bC != bD {
		goto az
	}
	bE = 1
	bF = bB + -1
	if bF != 0 {
		av = av + bE
		aw = aw + bE
		bB = bF
		goto ay
	}
	ax = au
i:
	if as != l2 {
		goto j
	}
	if ax != 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132])))
	bH = c << 3
	n = Fn12723(m, bH)
	a = m.M
	if n == 0 {
		goto aA
	}
	if c == 1 {
		bQ = 0
		goto aB
	}
	bI = 0
	o = bI
	bJ = bI
aC:
	p = n + o
	bK = 4
	q = bG + o
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(q+bK)))
	if uint32(s) < uint32(r) {
		goto aD
	}
	bL = s
aE:
	*(*int32)(unsafe.Add(a, uint32(p+bK))) = bL
	if uint32(r) < uint32(s) {
		goto aF
	}
	bM = s
aG:
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	bN = 12
	t = *(*int32)(unsafe.Add(a, uint32(q+8)))
	u = *(*int32)(unsafe.Add(a, uint32(q+bN)))
	if uint32(u) < uint32(t) {
		goto aH
	}
	bO = u
aI:
	*(*int32)(unsafe.Add(a, uint32(p+bN))) = bO
	if uint32(t) < uint32(u) {
		goto aJ
	}
	bP = u
aK:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = bP
	ay = bJ + 2
	if c&-2 != ay {
		o = o + 16
		bJ = ay
		goto aC
	}
	if c&1 == 0 {
		goto aL
	}
	bQ = ay
aB:
	bR = bQ << 3
	bS = n + bR
	bT = bG + bR
	v = *(*int32)(unsafe.Add(a, uint32(bT)))
	w = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	if uint32(w) < uint32(v) {
		goto aM
	}
	bU = w
aN:
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bU
	if uint32(v) < uint32(w) {
		goto aO
	}
	bV = w
aP:
	*(*int32)(unsafe.Add(a, uint32(bS))) = bV
aL:
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn11583(m, b)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
aQ:
	m.G0 = b + 16
	return
k:
	x = l2
	goto l
n:
	d = aB - aC
	goto a
o:
	aF = d
	goto p
q:
	B = 0
	goto r
s:
	D = C
	goto t
v:
	e = aJ - aK
	goto b
w:
	aN = e
	goto x
y:
	H = B
	goto z
A:
	J = I
	goto B
D:
	f = aR - aS
	goto c
E:
	aV = f
	goto F
G:
	O = H
	goto H
I:
	Q = P
	goto J
L:
	g = aZ - a0
	goto d
M:
	a3 = g
	goto N
O:
	U = O
	goto P
Q:
	W = V
	goto R
T:
	h = a7 - a8
	goto e
U:
	bb = h
	goto V
W:
	aa = U
	goto X
Y:
	ac = ab
	goto Z
ab:
	i = bf - bg
	goto f
ac:
	bj = i
	goto ad
ae:
	ag = aa
	goto af
ag:
	ai = ah
	goto ah
aj:
	j = bn - bo
	goto g
ak:
	br = j
	goto al
am:
	am = ag
	goto an
ao:
	ao = an
	goto ap
ar:
	k = bv - bw
	goto h
as:
	bz = k
	goto at
au:
	bA = am
	goto av
aw:
	at = as
	goto ax
az:
	ax = bC - bD
	goto i
aA:
	Fn8571(m, 4, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b6)
	goto aQ
aD:
	bL = r
	goto aE
aF:
	bM = r
	goto aG
aH:
	bO = t
	goto aI
aJ:
	bP = t
	goto aK
aM:
	bU = v
	goto aN
aO:
	bV = v
	goto aP
}
func Fn12154(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bz, c, bA, p, E, ad, bB, e, bC, P, F, bD, aD, ae, bE, aE int32
	var bF, G, af, bG, q, aF, r, aG, s, aH, ag, bH, aI, aJ, aK, ah int32
	var aL, ai, f, aj, bI, aM, bJ, Q, bK, t, H, ak, bL, g, bM, R int32
	var I, bN, aN, al, bO, aO, bP, S, aP, u, aQ, v, aR, am, bQ, aS int32
	var aT, aU, an, aV, ao, h, ap, bR, aW, bS, T, bT, w, J, aq, bU int32
	var i, bV, U, K, bW, aX, ar, bX, aY, bY, V, aZ, x, a0, y, a1 int32
	var as, bZ, a2, a3, a4, at, a5, au, j, av, b0, a6, b1, W, a7, n int32
	var b2, z, L, aw, b3, k, b4, X, N, b5, a8, ax, b6, a9, b7, Y int32
	var ba, A, bb, B, bc, ay, b8, bd, be, bf, az, bg, aA, l, aB, b9 int32
	var bh, ca, Z, C, aa, ab, cb, cc, cd, bi, O, aC, ce, o, cf, bj int32
	var cg, ch, bk, ci, bl, bm, cj, bn, ac, b, ck, bo, cl, cm, cn, co int32
	var bp, cp, cq, cr, bq, cs, ct, cu, br, cv, cw, cx, cy, bs, cz, cA int32
	var cB, cC, bt, cD, cE, cF, cG, cH, cI, cJ, cK, d, cL, cM, bu, bv int32
	var cN, D, bw, cO, bx int32
	var cP, by, cQ, cR, cS, cT int64
	_ = cj
	bz = m.G0
	c = bz - 48
	m.G0 = c
	bA = m.G0
	p = bA - 16
	m.G0 = p
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(bB)+80))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	if e == 0 {
		goto h
	}
	if uint32(e) < uint32(E) {
		goto C
	}
	if e == E {
		goto h
	}
D:
	Fn8634(m, ad, E, e, E, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	if G != 91 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int64)(unsafe.Add(a, uint32(af)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cP
	bG = *(*int32)(unsafe.Add(a, uint32(af)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bG
	q = af + 80
	aF = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+80))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aG == s {
		Q = aF
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+84))
	bH = Fn11568(m, l1)
	a = m.M
	if bH != 10 {
		goto G
	}
	if ag == -1 {
		goto H
	}
	aI = 1
	aJ = aI
	aK = ag + aI
I:
	ah = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(ah) {
		goto J
	}
	ai = 1
v:
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = aJ
	*(*int32)(unsafe.Add(a, uint32(r)+84)) = aK
	f = ai + aG
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = f
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto i
	}
	if uint32(f) < uint32(s) {
		goto K
	}
	if f == s {
		goto i
	}
L:
	Fn8634(m, aj, s, f, s, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if e == E {
		goto M
	}
	P = ad + e
	F = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if F <= -1 {
		goto N
	}
	G = F & 255
j:
	m.G0 = p + 16
	goto E
C:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(ad+e))))
	if bC < -64 {
		goto D
	}
	goto h
O:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+3)))
	G = aE<<6 | bF&63 | ae<<18&1835008
	goto j
M:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(p+4)
	Fn8594(m, 16778016, p+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	aD = bD & 63
	ae = F & 31
	if !(4294967263 < uint32(F)) {
		G = ae<<6 | aD
		goto j
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	aE = aD<<6 | bE&63
	if 4294967280 <= uint32(F) {
		goto O
	}
	G = aE | ae<<12
	goto j
w:
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(bx)
	m.G0 = c + 48
	return
b:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cO
	cT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = cT
	bx = 2
	goto w
d:
	Fn11158(m, ab, aa, n, C, 19781420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bu = 8
	bv = 0
	cN = m.G0
	D = cN - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 19779684
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c + bu
	bw = 19778732
	Fn9160(m, bv, D+bu, bw, D+12, bw, bv, D, 19781440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if Q == 0 {
		goto b
	}
	bK = m.G0
	t = bK - 16
	m.G0 = t
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(bL)+80))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = g
	if g == 0 {
		goto k
	}
	if uint32(g) < uint32(H) {
		goto Q
	}
	if g == H {
		goto k
	}
R:
	Fn8634(m, ak, H, g, H, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto P
H:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if aH != -1 {
		aJ = aH + 1
		aK = ag
		goto I
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if !(2048 <= uint32(ah)) {
		ai = 2
		goto v
	}
	if uint32(ah) < 65536 {
		goto S
	}
	aL = 4
T:
	ai = aL
	goto v
S:
	aL = 3
	goto T
i:
	if f == s {
		Q = aF
		goto c
	}
	aM = 1
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(aj+f))))
	if -1 < bJ {
		Q = aM
		goto c
	}
	Q = aM
	goto c
K:
	bI = int32(*(*int8)(unsafe.Add(a, uint32(aj+f))))
	if bI < -64 {
		goto L
	}
	goto i
U:
	if S != 58 {
		goto b
	}
	aP = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+80))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aQ == v {
		T = aP
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)+88))
	am = *(*int32)(unsafe.Add(a, uint32(u)+84))
	bQ = Fn11568(m, l1)
	a = m.M
	if bQ != 10 {
		goto V
	}
	if am == -1 {
		goto W
	}
	aS = 1
	aT = aS
	aU = am + aS
X:
	an = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(an) {
		goto Y
	}
	ao = 1
x:
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(u)+84)) = aU
	h = ao + aQ
	*(*int32)(unsafe.Add(a, uint32(u)+80)) = h
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h == 0 {
		goto l
	}
	if uint32(h) < uint32(v) {
		goto Z
	}
	if h == v {
		goto l
	}
aa:
	Fn8634(m, ap, v, h, v, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if g == H {
		goto ab
	}
	R = ak + g
	I = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if I <= -1 {
		goto ac
	}
	S = I & 255
m:
	m.G0 = t + 16
	goto U
Q:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(ak+g))))
	if bM < -64 {
		goto R
	}
	goto k
ad:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	S = aO<<6 | bP&63 | al<<18&1835008
	goto m
ab:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(t+4)
	Fn8594(m, 16778016, t+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	aN = bN & 63
	al = I & 31
	if !(4294967263 < uint32(I)) {
		S = al<<6 | aN
		goto m
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	aO = aN<<6 | bO&63
	if 4294967280 <= uint32(I) {
		goto ad
	}
	S = aO | al<<12
	goto m
ae:
	if T == 0 {
		goto b
	}
	bT = m.G0
	w = bT - 16
	m.G0 = w
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(bU)+80))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	if i == 0 {
		goto n
	}
	if uint32(i) < uint32(J) {
		goto af
	}
	if i == J {
		goto n
	}
ag:
	Fn8634(m, aq, J, i, J, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto ae
W:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if aR != -1 {
		aT = aR + 1
		aU = am
		goto X
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if !(2048 <= uint32(an)) {
		ao = 2
		goto x
	}
	if uint32(an) < 65536 {
		goto ah
	}
	aV = 4
ai:
	ao = aV
	goto x
ah:
	aV = 3
	goto ai
l:
	if h == v {
		T = aP
		goto e
	}
	aW = 1
	bS = int32(*(*int8)(unsafe.Add(a, uint32(ap+h))))
	if -1 < bS {
		T = aW
		goto e
	}
	T = aW
	goto e
Z:
	bR = int32(*(*int8)(unsafe.Add(a, uint32(ap+h))))
	if bR < -64 {
		goto aa
	}
	goto l
y:
	n = *(*int32)(unsafe.Add(a, uint32(q)))
aj:
	b2 = m.G0
	z = b2 - 16
	m.G0 = z
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(b3)+80))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	if k == 0 {
		goto o
	}
	if uint32(k) < uint32(L) {
		goto ak
	}
	if k == L {
		goto o
	}
al:
	Fn8634(m, aw, L, k, L, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	aZ = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+80))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a0 == y {
		W = aZ
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+88))
	as = *(*int32)(unsafe.Add(a, uint32(x)+84))
	bZ = Fn11568(m, l1)
	a = m.M
	if bZ != 10 {
		goto an
	}
	if as == -1 {
		goto ao
	}
	a2 = 1
	a3 = a2
	a4 = as + a2
ap:
	at = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(at) {
		goto aq
	}
	au = 1
z:
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(x)+84)) = a4
	j = au + a0
	*(*int32)(unsafe.Add(a, uint32(x)+80)) = j
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto p
	}
	if uint32(j) < uint32(y) {
		goto ar
	}
	if j == y {
		goto p
	}
as:
	Fn8634(m, av, y, j, y, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if V == 94 {
		goto am
	}
	a7 = 0
	goto y
n:
	if i == J {
		goto au
	}
	U = aq + i
	K = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if K <= -1 {
		goto av
	}
	V = K & 255
q:
	m.G0 = w + 16
	goto at
af:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(aq+i))))
	if bV < -64 {
		goto ag
	}
	goto n
aw:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(U)+3)))
	V = aY<<6 | bY&63 | ar<<18&1835008
	goto q
au:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(w+4)
	Fn8594(m, 16778016, w+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	aX = bW & 63
	ar = K & 31
	if !(4294967263 < uint32(K)) {
		V = ar<<6 | aX
		goto q
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	aY = aX<<6 | bX&63
	if 4294967280 <= uint32(K) {
		goto aw
	}
	V = aY | ar<<12
	goto q
ax:
	if W == 0 {
		goto b
	}
	a7 = 1
	goto y
f:
	goto ax
ao:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if a1 != -1 {
		a3 = a1 + 1
		a4 = as
		goto ap
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	if !(2048 <= uint32(at)) {
		au = 2
		goto z
	}
	if uint32(at) < 65536 {
		goto ay
	}
	a5 = 4
az:
	au = a5
	goto z
ay:
	a5 = 3
	goto az
p:
	if j == y {
		W = aZ
		goto f
	}
	a6 = 1
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(av+j))))
	if -1 < b1 {
		W = a6
		goto f
	}
	W = a6
	goto f
ar:
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(av+j))))
	if b0 < -64 {
		goto as
	}
	goto p
A:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == aa {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(C) < uint32(n) {
		goto d
	}
	if uint32(aa) < uint32(C) {
		goto d
	}
	if n == aa {
		goto aA
	}
	if n == 0 {
		goto aB
	}
	cb = int32(*(*int8)(unsafe.Add(a, uint32(ab+n))))
	if cb < -64 {
		goto d
	}
aB:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(ab+C))))
	if cc <= -65 {
		goto d
	}
aA:
	cd = 19781436
	bi = 2
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(ce)+80))
	if o == 0 {
		goto r
	}
	if uint32(o) < uint32(O) {
		goto aC
	}
	if O == o {
		goto r
	}
aD:
	Fn8634(m, aC, O, o, O, 19779924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	goto A
aF:
	if Y == 58 {
		goto A
	}
	ba = 0
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(A)+80))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bb == B {
		Z = ba
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(A)+84))
	b8 = Fn11568(m, l1)
	a = m.M
	if b8 != 10 {
		goto aG
	}
	if ay == -1 {
		goto aH
	}
	bd = 1
	be = bd
	bf = ay + bd
aI:
	az = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(az) {
		goto aJ
	}
	aA = 1
B:
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = be
	*(*int32)(unsafe.Add(a, uint32(A)+84)) = bf
	l = aA + bb
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = l
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 0 {
		goto s
	}
	if uint32(l) < uint32(B) {
		goto aK
	}
	if l == B {
		goto s
	}
aL:
	Fn8634(m, aB, B, l, B, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if k == L {
		goto aM
	}
	X = aw + k
	N = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if N <= -1 {
		goto aN
	}
	Y = N & 255
t:
	m.G0 = z + 16
	goto aF
ak:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(aw+k))))
	if b4 < -64 {
		goto al
	}
	goto o
aO:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	Y = a9<<6 | b7&63 | ax<<18&1835008
	goto t
aM:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(z+4)
	Fn8594(m, 16778016, z+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	a8 = b5 & 63
	ax = N & 31
	if !(4294967263 < uint32(N)) {
		Y = ax<<6 | a8
		goto t
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	a9 = a8<<6 | b6&63
	if 4294967280 <= uint32(N) {
		goto aO
	}
	Y = a9 | ax<<12
	goto t
aP:
	if Z != 0 {
		goto aj
	}
	goto aE
g:
	goto aP
aH:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if bc != -1 {
		be = bc + 1
		bf = ay
		goto aI
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if !(2048 <= uint32(az)) {
		aA = 2
		goto B
	}
	if uint32(az) < 65536 {
		goto aQ
	}
	bg = 4
aR:
	aA = bg
	goto B
aQ:
	bg = 3
	goto aR
s:
	if l == B {
		Z = ba
		goto g
	}
	bh = 1
	ca = int32(*(*int8)(unsafe.Add(a, uint32(aB+l))))
	if -1 < ca {
		Z = bh
		goto g
	}
	Z = bh
	goto g
aK:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(aB+l))))
	if b9 < -64 {
		goto aL
	}
	goto s
aS:
	if ac == 0 {
		goto b
	}
	b = ab + n
	switch C - n + -4 {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	default:
		goto b
	}
r:
	bj = 0
	if uint32(O-o) < uint32(bi) {
		ac = bj
		goto u
	}
	cg = Fn12675(m, cd, aC+o, bi)
	a = m.M
	if cg != 0 {
		ac = bj
		goto u
	}
	ch = int32(*(*int8)(unsafe.Add(a, _consts[133])))
	bk = 1
	ci = int32(*(*int8)(unsafe.Add(a, _consts[134])))
	bl = base.B2i32(-65 < ch) + base.B2i32(-65 < ci)
	if bl == 0 {
		ac = bk
		goto u
	}
	bm = bl
aW:
	cj = Fn11569(m, l1)
	a = m.M
	bn = bm + -1
	if bn != 0 {
		bm = bn
		goto aW
	}
	ac = bk
u:
	goto aS
aC:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(aC+o))))
	if cf < -64 {
		goto aD
	}
	goto r
a:
	by = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = by
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(d)
	cL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cL
	cQ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cR
	cM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cM
	cS = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = by
	bx = a7
	goto w
aV:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	if cJ^1734960248|(cK^29801) != 0 {
		goto b
	}
	d = 13
	goto a
aT:
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	if cI != 1685221239 {
		goto b
	}
	d = 12
	goto a
aU:
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	bo = b + 4
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if ck^1970170977|(cl^109) == 0 {
		d = 0
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cm^1752198241|(cn^97) == 0 {
		d = 1
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	bp = b + 4
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if co^1768125281|(cp^105) == 0 {
		d = 2
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if cq^1851878498|(cr^107) == 0 {
		d = 3
		goto a
	}
	bq = 4
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b+bq))))
	if cs^1920233059|(ct^108) == 0 {
		d = bq
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	br = b + 4
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cu^1768384868|(cv^116) == 0 {
		d = 5
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cw^1885434471|(cx^104) == 0 {
		d = 6
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	bs = b + 4
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if cy^1702326124|(cz^114) == 0 {
		d = 7
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if cA^1852404336|(cB^116) == 0 {
		d = 8
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	bt = b + 4
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if cC^1668183408|(cD^116) == 0 {
		d = 9
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if cE^1667330163|(cF^101) == 0 {
		d = 10
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if cG^1701867637|(cH^114) != 0 {
		goto b
	}
	d = 11
	goto a
}
func Fn12696(m *base.Module, l0 int32, l1 int32) int32 {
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
