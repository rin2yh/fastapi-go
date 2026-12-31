//go:build !arm64 && !amd64

package p23

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p22"
	"unsafe"
)

func Fn144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var bR, b, c, aw, y, ax, ay, az, aA, aB, n, aC, aD, bS, o, bT int32
	var z, bU, bV, bW, bX, bY, bZ, S, T, aE, aF, U, aG, aH, b0, aI int32
	var b1, aJ, aK, p, b2, b3, V, b4, W, q, b5, e, aL, i, aM, X int32
	var aN, A, aO, B, aP, C, aQ, b6, b7, D, aR, aS, b8, b9, Y, Z int32
	var aT, ca, aU, cb, aV, cc, aW, aX, aY, cd, ce, f, v, w, aZ, a0 int32
	var a1, a2, a3, a4, r, a5, a6, cf, s, cg, E, ch, ci, cj, ck, cl int32
	var cm, aa, ab, a7, a8, ac, a9, ba, cn, bb, co, bc, bd, be, ad, k int32
	var F, x, ae, G, cp, cq, af, cr, ag, t, cs, l, ah, bf, bg, bh int32
	var H, bi, I, bj, ct, cu, J, bk, bl, cv, cw, ai, aj, bm, bn, bo int32
	var cx, cy, K, cz, bp, cA, bq, br, cB, g, cC, ak, cD, al, u, cE int32
	var h, bs, bt, L, bu, N, bv, O, cF, bw, cG, am, cH, bx, cI, an int32
	var by, bz, ao, ap, bA, cJ, bB, bC, j, aq, bD, bE, ar, bF, as, cK int32
	var bG, bH, at, bI, bJ, bK, au, av, P, bL, Q, cL, bM, cM, R, cN int32
	var bN, cO, bO, d, bP, bQ int32
	_, _, _, _, _, _, _, _, _ = b3, b4, b5, cq, cr, cs, cC, cD, cE
	if l1 != 0 {
		goto l
	}
	b = 0
m:
	if l2 != 0 {
		goto n
	}
	c = Fn5197(m, l7, 36)
	a = m.M
	if c != 0 {
		goto o
	}
	aw = 0
p:
	return aw
l:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = bR
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y < 1 {
		goto b
	}
	ax = y & 3
	ay = 4
	az = *(*int32)(unsafe.Add(a, uint32(l2+ay)))
	aA = 0
	if uint32(y) < uint32(ay) {
		aE = aA
		aF = aA
		goto q
	}
	aB = 0
	n = az
	aC = aB
	aD = aB
r:
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 4
	bT = *(*int32)(unsafe.Add(a, uint32(bS+o)))
	z = 0
	bU = *(*int32)(unsafe.Add(a, uint32(n+o)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+o)))
	bW = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+o)))
	bY = *(*int32)(unsafe.Add(a, uint32(n+12)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+o)))
	S = aC + base.B2i32(bT == z) + base.B2i32(bV == z) + base.B2i32(bX == z) + base.B2i32(bZ == z)
	T = aD + o
	if y&2147483644 != T {
		n = n + 16
		aC = S
		aD = T
		goto r
	}
	if ax == 0 {
		p = S
		goto s
	}
	aE = S
	aF = T
q:
	U = az + aF<<2
	aG = ax
	aH = aE
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	aI = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+aI)))
	aJ = aH + base.B2i32(b1 == 0)
	aK = aG + -1
	if aK != 0 {
		U = U + aI
		aG = aK
		aH = aJ
		goto t
	}
	p = aJ
s:
	if p == 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(p) < 1073741825 {
		goto u
	}
	b3 = Fn4493(m)
	a = m.M
	e = 0
c:
	if e == 0 {
		goto b
	}
	aL = 1
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aL <= i {
		goto v
	}
	aM = 0
	ad = aL
	k = i
	F = aM
	x = e
	ae = aM
g:
	if k == F {
		goto w
	}
	G = k - F
	cp = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(G) < 1073741825 {
		goto x
	}
	cq = Fn4493(m)
	a = m.M
	l = 0
d:
	if ad|base.B2i32(l == 0) != 0 {
		goto e
	}
	ah = l + 8
	bf = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bg = 0
	if k == 1 {
		bm = bg
		bn = bg
		goto y
	}
	bh = 0
	H = bf
	bi = bh
	I = bh
z:
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	ct = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	if ct == 0 {
		J = I
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(ah+I<<2))) = cu
	J = I + 1
A:
	bk = 4
	bl = *(*int32)(unsafe.Add(a, uint32(H+bk)))
	cv = *(*int32)(unsafe.Add(a, uint32(bl+bk)))
	if cv == 0 {
		ai = J
		goto B
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(ah+J<<2))) = cw
	ai = J + 1
B:
	aj = bi + 2
	if k&-2 != aj {
		H = H + 8
		bi = aj
		I = ai
		goto z
	}
	if k&1 == 0 {
		goto e
	}
	bm = aj
	bn = ai
y:
	bo = *(*int32)(unsafe.Add(a, uint32(bf+bm<<2)))
	cx = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	if cx == 0 {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ah+bn<<2))) = cy
e:
	if l != 0 {
		br = l
		goto C
	}
w:
	K = 0
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = *(*int32)(unsafe.Add(a, uint32(cz+88)))
	if bp == K {
		bq = K
		goto D
	}
	cA = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	bq = cA
D:
	if bq != 0 {
		bQ = K
		goto h
	}
	br = K
C:
	if ae != 0 {
		g = b
		goto E
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	g = cB + b
E:
	if uint32(g) < 1073741825 {
		goto F
	}
	cC = Fn4493(m)
	a = m.M
	h = 0
f:
	if h != 0 {
		goto G
	}
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = 17
	*(*int32)(unsafe.Add(a, uint32(c+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19666912
	aw = c
	goto p
a:
	aZ = 1
	if aZ <= f {
		goto H
	}
	ad = aZ
	k = f
	F = 0
	x = v
	ae = w
	goto g
i:
	aY = *(*int32)(unsafe.Add(a, uint32(aN+aW<<2)))
	cd = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if cd != 0 {
		f = i
		v = e
		w = A
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(X+aX<<2))) = ce
	f = i
	v = e
	w = A
	goto a
b:
	aT = 0
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(ca+88)))
	if aU == aT {
		aV = aT
		goto I
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = cb
I:
	if aV == 0 {
		goto J
	}
	return 0
u:
	if p != 0 {
		goto K
	}
	V = 0
L:
	if !(uint32(V) < 4294967284) {
		b4 = Fn4493(m)
		a = m.M
		e = 0
		goto c
	}
	W = V + 12
	q = Fn5197(m, b2, W)
	a = m.M
	if q != 0 {
		goto M
	}
	b5 = Fn4493(m)
	a = m.M
	e = 0
	goto c
K:
	V = p<<2 + -4
	goto L
M:
	if W == 0 {
		goto N
	}
	base.MemoryFill(m, q, int32(0), W)
N:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = q + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	e = q
	goto c
v:
	X = e + 8
	aN = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	A = 0
	if i == 1 {
		aW = A
		aX = A
		goto i
	}
	aO = 0
	B = aN
	aP = aO
	C = aO
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if b6 != 0 {
		D = C
		goto P
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(X+C<<2))) = b7
	D = C + 1
P:
	aR = 4
	aS = *(*int32)(unsafe.Add(a, uint32(B+aR)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aS+aR)))
	if b8 != 0 {
		Y = D
		goto Q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(X+D<<2))) = b9
	Y = D + 1
Q:
	Z = aP + 2
	if i&2147483646 != Z {
		B = B + 8
		aP = Z
		C = Y
		goto O
	}
	if i&1 != 0 {
		aW = Z
		aX = Y
		goto i
	}
	f = i
	v = e
	w = 0
	goto a
J:
	cc = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = cc
	v = 0
	w = 1
	goto a
H:
	a0 = f & 3
	a1 = 4
	a2 = *(*int32)(unsafe.Add(a, uint32(l2+a1)))
	a3 = 0
	if uint32(f) < uint32(a1) {
		a7 = a3
		a8 = a3
		goto R
	}
	a4 = 0
	r = a2
	a5 = a4
	a6 = a4
S:
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 4
	cg = *(*int32)(unsafe.Add(a, uint32(cf+s)))
	E = 0
	ch = *(*int32)(unsafe.Add(a, uint32(r+s)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+s)))
	cj = *(*int32)(unsafe.Add(a, uint32(r+8)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+s)))
	cl = *(*int32)(unsafe.Add(a, uint32(r+12)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+s)))
	aa = a5 + base.B2i32(cg == E) + base.B2i32(ci == E) + base.B2i32(ck == E) + base.B2i32(cm == E)
	ab = a6 + s
	if f&2147483644 != ab {
		r = r + 16
		a5 = aa
		a6 = ab
		goto S
	}
	if a0 == 0 {
		be = aa
		goto T
	}
	a7 = aa
	a8 = ab
R:
	ac = a2 + a8<<2
	a9 = a0
	ba = a7
U:
	cn = *(*int32)(unsafe.Add(a, uint32(ac)))
	bb = 4
	co = *(*int32)(unsafe.Add(a, uint32(cn+bb)))
	bc = ba + base.B2i32(co == 0)
	bd = a9 + -1
	if bd != 0 {
		ac = ac + bb
		a9 = bd
		ba = bc
		goto U
	}
	be = bc
T:
	ad = 0
	k = f
	F = be
	x = v
	ae = w
	goto g
h:
	return bQ
x:
	if G != 0 {
		goto V
	}
	af = 0
W:
	if !(uint32(af) < 4294967284) {
		cr = Fn4493(m)
		a = m.M
		l = 0
		goto d
	}
	ag = af + 12
	t = Fn5197(m, cp, ag)
	a = m.M
	if t != 0 {
		goto X
	}
	cs = Fn4493(m)
	a = m.M
	l = 0
	goto d
V:
	af = G<<2 + -4
	goto W
X:
	if ag == 0 {
		goto Y
	}
	base.MemoryFill(m, t, int32(0), ag)
Y:
	*(*int32)(unsafe.Add(a, uint32(t+4))) = t + 8
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	l = t
	goto d
G:
	if 1 <= b {
		goto Z
	}
	j = 0
j:
	if g <= j {
		goto k
	}
	aq = (g - j) & 3
	if aq == 0 {
		at = j
		goto aa
	}
	bD = 2
	bE = j<<(uint(bD)%32) + 8
	ar = x + (bE - b<<(uint(bD)%32))
	bF = aq
	as = h + bE
ab:
	cK = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cK
	bG = 4
	bH = bF + -1
	if bH != 0 {
		ar = ar + bG
		bF = bH
		as = as + bG
		goto ab
	}
	at = j + aq
aa:
	if 4294967292 < uint32(j-g) {
		goto k
	}
	bI = 2
	bJ = at << (uint(bI) % 32)
	bK = g - at
	au = x - b<<(uint(bI)%32)
	av = h
ac:
	P = av + bJ
	bL = 8
	Q = au + bJ
	cL = *(*int32)(unsafe.Add(a, uint32(Q+bL)))
	*(*int32)(unsafe.Add(a, uint32(P+bL))) = cL
	bM = 12
	cM = *(*int32)(unsafe.Add(a, uint32(Q+bM)))
	*(*int32)(unsafe.Add(a, uint32(P+bM))) = cM
	R = 16
	cN = *(*int32)(unsafe.Add(a, uint32(Q+R)))
	*(*int32)(unsafe.Add(a, uint32(P+R))) = cN
	bN = 20
	cO = *(*int32)(unsafe.Add(a, uint32(Q+bN)))
	*(*int32)(unsafe.Add(a, uint32(P+bN))) = cO
	bO = bK + -4
	if bO != 0 {
		bK = bO
		au = au + R
		av = av + R
		goto ac
	}
k:
	d = Fn5197(m, l7, 36)
	a = m.M
	if d != 0 {
		goto ad
	}
	bP = 0
ae:
	bQ = bP
	goto h
F:
	if g != 0 {
		goto af
	}
	ak = 0
ag:
	if !(uint32(ak) < 4294967284) {
		cD = Fn4493(m)
		a = m.M
		h = 0
		goto f
	}
	al = ak + 12
	u = Fn5197(m, l7, al)
	a = m.M
	if u != 0 {
		goto ah
	}
	cE = Fn4493(m)
	a = m.M
	h = 0
	goto f
af:
	ak = g<<2 + -4
	goto ag
ah:
	if al == 0 {
		goto ai
	}
	base.MemoryFill(m, u, int32(0), al)
ai:
	*(*int32)(unsafe.Add(a, uint32(u+4))) = u + 8
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	h = u
	goto f
Z:
	bs = b & 3
	if uint32(b) < 4 {
		by = 0
		goto aj
	}
	bt = 0
	L = bt
	bu = bt
ak:
	N = h + L
	bv = 8
	O = l1 + L
	cF = *(*int32)(unsafe.Add(a, uint32(O+bv)))
	*(*int32)(unsafe.Add(a, uint32(N+bv))) = cF
	bw = 12
	cG = *(*int32)(unsafe.Add(a, uint32(O+bw)))
	*(*int32)(unsafe.Add(a, uint32(N+bw))) = cG
	am = 16
	cH = *(*int32)(unsafe.Add(a, uint32(O+am)))
	*(*int32)(unsafe.Add(a, uint32(N+am))) = cH
	bx = 20
	cI = *(*int32)(unsafe.Add(a, uint32(O+bx)))
	*(*int32)(unsafe.Add(a, uint32(N+bx))) = cI
	an = bu + 4
	if b&2147483644 != an {
		L = L + am
		bu = an
		goto ak
	}
	if bs == 0 {
		j = b
		goto j
	}
	by = an
aj:
	bz = by<<2 + 8
	ao = l1 + bz
	ap = h + bz
	bA = bs
al:
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cJ
	bB = 4
	bC = bA + -1
	if bC != 0 {
		ao = ao + bB
		ap = ap + bB
		bA = bC
		goto al
	}
	j = b
	goto j
ad:
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	*(*int32)(unsafe.Add(a, uint32(d+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(d+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(d+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(d+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(d+12))) = br
	*(*int32)(unsafe.Add(a, uint32(d+8))) = h
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19666912
	bP = d
	goto ae
}
func Fn294(m *base.Module, l0 int32) int32 {
	a := m.M
	var aQ, aR, t, H, aS, aT, c2, aU, aV, aW, aX, c3, I, c4, aa, c5 int32
	var c6, c7, c8, aY, aZ, a0, a1, a2, c9, da, db, ab, dc, a3, dd, a4 int32
	var ac, a5, a6, u, J, a7, a8, de, a9, ba, bb, bc, df, dg, dh, bd int32
	var b, di, ad, c, v, be, j, d, ae, af, w, bf, x, K, bg, bh int32
	var dj, bi, bj, bk, bl, dk, dl, dm, dn, bm, do, dp, dq, ag, dr, bn int32
	var ds, bo, g, dt, o, du, dv, y, bp, bq, dw, br, dx, dy, p, bs int32
	var dz, dA, bt, bu, dB, dC, dD, dE, dF, dG, f, dH, dI, bv, dJ, bw int32
	var dK, bx, dL, ah, dM, z, L, by, bz, dN, bA, bB, bC, bD, dO, dP int32
	var N, dQ, dR, dS, dT, bE, ai, bF, aj, bG, dU, dV, dW, ak, dX, bH int32
	var dY, bI, bJ, bK, bL, dZ, d0, d1, bM, bN, bO, d2, bP, O, bQ, d3 int32
	var bR, d4, d5, d6, al, d7, bS, d8, bT, am, d9, bU, bV, ea, eb, ec int32
	var bW, ed, bX, bY, an, ee, ef, h, bZ, eg, eh, q, ei, b0, ej, ek int32
	var el, ao, em, b1, en, b2, ap, b3, aq, eo, ar, b4, as, b5, b6, A int32
	var b7, b8, b9, ca, ep, k, B, at, cb, eq, er, es, cc, et, eu, ev int32
	var cd, ew, ex, ey, ce, cf, l, ez, cg, P, ch, eA, eB, ci, eC, eD int32
	var au, Q, R, S, eE, eF, cj, T, eG, eH, av, r, eI, ck, eJ, cl int32
	var eK, cm, eL, eM, cn, eN, eO, co, eP, eQ, aw, C, eR, eS, ax, eT int32
	var ay, s, eU, e, cp, n, cq, U, V, eV, W, eW, eX, eY, eZ, cr int32
	var e0, e1, cs, e2, az, ct, X, cu, cv, e3, e4, cw, cx, e5, cy, aA int32
	var aB, e6, aC, cz, aD, cA, cB, D, cC, cD, cE, e7, E, cF, aE, cG int32
	var cH, cI, e8, cJ, cK, e9, fa, aF, cL, cM, aG, fb, aH, cN, cO, aI int32
	var Y, aJ, fc, cP, cQ, fd, fe, cR, cS, F, ff, fg, fh, fi, fj, fk int32
	var aK, aL, fl, fm, Z, aM, G, fn, cT, fo, cU, fp, cV, aN, aO, cW int32
	var cX, aP, cY, cZ, fq, fr, fs, c0, ft, i, c1, fu int32
	_, _, _, _ = eS, eT, eU, fs
	aQ = l0 + 88
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR + 1
	if aR == 4000 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if t != 0 {
		goto P
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	I = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c4 != 0 {
		i = I
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa != c5 {
		goto n
	}
	c6 = Fn64(m, l0)
	a = m.M
	if -1 < c6 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = I
a:
	c1 = l0 + 88
	fu = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = fu + -1
	return i
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c3 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, c3, 16891482)
	a = m.M
	goto m
P:
	H = m.G0
	aS = *(*int32)(unsafe.Add(a, uint32(t+788)))
	aT = 8192
	if uint32(aS+aT) < uint32(H) {
		aX = 0
		goto R
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(t+792)))
	if c2 != 0 {
		aV = 1
		aW = aS
		goto S
	}
	Fn4007(m, t)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(t+788)))
	aV = base.B2i32(uint32(H) <= uint32(aU+aT))
	aW = aU
S:
	aX = aV & base.B2i32(uint32(aW+-16384) <= uint32(H))
R:
	m.G0 = H
	if aX == 0 {
		goto m
	}
	goto l
n:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(c8+aa<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	a0 = 12
	a1 = *(*int32)(unsafe.Add(a, uint32(aY+a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+a0)))
	if a2 != c9 {
		ab = a2
		goto T
	}
	da = Fn64(m, l0)
	a = m.M
	if da < 0 {
		goto U
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = db
T:
	dc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(dc+ab<<2)))
	dd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if dd != 11 {
		a4 = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ab + 1
	a4 = a3
V:
	ac = a4
W:
	if ac == 0 {
		goto o
	}
	a5 = l0 + 88
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6 + 1
	if a6 == 4000 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if u != 0 {
		goto X
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c7 != 0 {
		i = I
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aa
	i = I
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = 0
	goto W
q:
	dg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dg != 0 {
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bd = Fn2579(m, 4)
	a = m.M
	if bd == 0 {
		goto r
	}
	b = l0 + 60
	di = *(*int32)(unsafe.Add(a, uint32(b)))
	if di != 0 {
		goto g
	}
	ad = 0
	c = l0 + 88
	v = l0 + 8
	be = dh
	j = bd
	d = ad
	ae = ad
	af = ad
	w = 1
Y:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
	if bf == 4000 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if x != 0 {
		goto Z
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, df, 16891482)
	a = m.M
	goto q
X:
	J = m.G0
	a7 = *(*int32)(unsafe.Add(a, uint32(u+788)))
	a8 = 8192
	if uint32(a7+a8) < uint32(J) {
		bc = 0
		goto aa
	}
	de = *(*int32)(unsafe.Add(a, uint32(u+792)))
	if de != 0 {
		ba = 1
		bb = a7
		goto ab
	}
	Fn4007(m, u)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(u+788)))
	ba = base.B2i32(uint32(J) <= uint32(a9+a8))
	bb = a9
ab:
	bc = ba & base.B2i32(uint32(bb+-16384) <= uint32(J))
aa:
	m.G0 = J
	if bc == 0 {
		goto q
	}
	goto p
g:
	c0 = l0 + 88
	ft = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ft + -1
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fr = *(*int32)(unsafe.Add(a, _consts[0]))
	fs = Fn1228(m, fr)
	a = m.M
	goto g
ac:
	Fn2582(m, j)
	a = m.M
	goto r
t:
	dl = *(*int32)(unsafe.Add(a, uint32(b)))
	if dl == 0 {
		goto ad
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	C = dm
f:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = C + -1
ae:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = be
	eR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(d) < 1073741825 {
		goto af
	}
	eS = Fn4493(m)
	a = m.M
	e = 0
h:
	if e == 0 {
		goto u
	}
	if d < 1 {
		goto v
	}
	if uint32(d) < 4 {
		ct = 0
		goto ag
	}
	cp = 0
	n = cp
	cq = cp
ah:
	U = 4
	V = e + U
	eV = *(*int32)(unsafe.Add(a, uint32(V)))
	W = j + n
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(eV+n))) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(V)))
	eY = *(*int32)(unsafe.Add(a, uint32(W+U)))
	*(*int32)(unsafe.Add(a, uint32(eX+n+U))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(V)))
	cr = 8
	e0 = *(*int32)(unsafe.Add(a, uint32(W+cr)))
	*(*int32)(unsafe.Add(a, uint32(eZ+n+cr))) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(V)))
	cs = 12
	e2 = *(*int32)(unsafe.Add(a, uint32(W+cs)))
	*(*int32)(unsafe.Add(a, uint32(e1+n+cs))) = e2
	az = cq + U
	if d&2147483644 != az {
		n = n + 16
		cq = az
		goto ah
	}
	if d&3 == 0 {
		goto v
	}
	ct = az
ag:
	X = ct << 2
	cu = af & 3
ai:
	cv = 4
	e3 = *(*int32)(unsafe.Add(a, uint32(e+cv)))
	e4 = *(*int32)(unsafe.Add(a, uint32(j+X)))
	*(*int32)(unsafe.Add(a, uint32(e3+X))) = e4
	cw = cu + -1
	if cw != 0 {
		X = X + cv
		cu = cw
		goto ai
	}
v:
	Fn2582(m, j)
	a = m.M
	cx = l0 + 88
	e5 = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = e5 + cy
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aB+cy < aA {
		D = aA
		goto w
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = aB<<2 + e6 + -4
	cz = aB
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	cA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(cA+-4) < 3 {
		goto ak
	}
	if cA != 0 {
		D = aD
		goto w
	}
ak:
	cB = cz + -1
	if 0 < cB {
		aC = aC + -4
		cz = cB
		goto aj
	}
	D = aD
w:
	if D == 0 {
		i = aA
		goto a
	}
	cC = 20
	cD = *(*int32)(unsafe.Add(a, uint32(D+cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(D+24)))
	e7 = *(*int32)(unsafe.Add(a, uint32(l0+cC)))
	if e != 0 {
		goto al
	}
	G = 0
x:
	if G == 0 {
		goto am
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fn == 0 {
		i = G
		goto a
	}
am:
	cT = 0
	fo = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = *(*int32)(unsafe.Add(a, uint32(fo+88)))
	if cU == cT {
		cV = cT
		goto an
	}
	fp = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	cV = fp
an:
	if cV == 0 {
		i = G
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dk = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dk, 16891482)
	a = m.M
	goto t
Z:
	K = m.G0
	bg = *(*int32)(unsafe.Add(a, uint32(x+788)))
	bh = 8192
	if uint32(bg+bh) < uint32(K) {
		bl = 0
		goto ao
	}
	dj = *(*int32)(unsafe.Add(a, uint32(x+792)))
	if dj != 0 {
		bj = 1
		bk = bg
		goto ap
	}
	Fn4007(m, x)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(x+788)))
	bj = base.B2i32(uint32(K) <= uint32(bi+bh))
	bk = bi
ap:
	bl = bj & base.B2i32(uint32(bk+-16384) <= uint32(K))
ao:
	m.G0 = K
	if bl == 0 {
		goto t
	}
	goto s
u:
	goto ac
y:
	if d != w {
		aP = j
		cY = w
		goto aq
	}
	cX = Fn2581(m, j, w<<3)
	a = m.M
	if cX == 0 {
		goto u
	}
	aP = cX
	cY = w << 1
aq:
	*(*int32)(unsafe.Add(a, uint32(aP+ae))) = cW
	cZ = 1
	fq = *(*int32)(unsafe.Add(a, uint32(v)))
	be = fq
	j = aP
	d = d + cZ
	ae = ae + 4
	af = af + cZ
	w = cY
	goto Y
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + -1
	cW = aN
	goto y
ad:
	dn = *(*int32)(unsafe.Add(a, uint32(v)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	do = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bm != do {
		ag = bm
		goto ar
	}
	dp = Fn64(m, l0)
	a = m.M
	if dp < 0 {
		goto as
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = dq
ar:
	dr = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(dr+ag<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ds != 63 {
		bo = 0
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ag + 1
	bo = bn
at:
	g = bo
au:
	if g == 0 {
		goto av
	}
	dt = m.G0
	o = dt - 16
	m.G0 = o
	du = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dv = Fn794(m, du, o+8, o+12)
	a = m.M
	if dv != -1 {
		goto aw
	}
	f = 0
e:
	m.G0 = o + 16
	if f == 0 {
		goto z
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	if dH != 0 {
		goto z
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = f
	aO = dI
	goto i
ax:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if r != 0 {
		aN = r
		aO = aw
		goto i
	}
	C = aw
	goto f
A:
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = co
	aO = eP + -1
	goto i
ay:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eO + -1
	if f != 0 {
		cW = f
		goto y
	}
	goto ae
av:
	*(*int32)(unsafe.Add(a, uint32(v))) = dn
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	dM = *(*int32)(unsafe.Add(a, uint32(b)))
	if dM != 0 {
		C = ah
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	if ah == 4000 {
		goto B
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if z != 0 {
		goto az
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto au
z:
	bv = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bw = *(*int32)(unsafe.Add(a, uint32(dJ+88)))
	if bw == bv {
		bx = bv
		goto aA
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	bx = dK
aA:
	if bx == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dL = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	C = dL
	goto f
aw:
	y = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[2])))
	if bq < 1 {
		br = y
		goto aB
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bp+bq<<6+2776)))
	br = dw
aB:
	dx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = Fn440(m, l0, br, dx, dy, g)
	a = m.M
	if p == 0 {
		f = y
		goto e
	}
	bs = l0 + 20
	dz = *(*int32)(unsafe.Add(a, uint32(bs)))
	dA = Fn5198(m, dz, p)
	a = m.M
	if -1 < dA {
		goto aC
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		f = y
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		f = y
		goto e
	}
	Fn2323(m, p)
	a = m.M
	f = y
	goto e
aC:
	dB = *(*int32)(unsafe.Add(a, uint32(g+12)))
	dC = *(*int32)(unsafe.Add(a, uint32(g+16)))
	dD = *(*int32)(unsafe.Add(a, uint32(g+20)))
	dE = *(*int32)(unsafe.Add(a, uint32(g+24)))
	dF = *(*int32)(unsafe.Add(a, uint32(bs)))
	dG = Fn3791(m, p, 0, dB, dC, dD, dE, dF)
	a = m.M
	f = dG
	goto e
C:
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	if dP != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != dQ {
		goto D
	}
	dR = Fn64(m, l0)
	a = m.M
	if -1 < dR {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	eN = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	C = eN + -1
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, dO, 16891482)
	a = m.M
	goto C
az:
	L = m.G0
	by = *(*int32)(unsafe.Add(a, uint32(z+788)))
	bz = 8192
	if uint32(by+bz) < uint32(L) {
		bD = 0
		goto aE
	}
	dN = *(*int32)(unsafe.Add(a, uint32(z+792)))
	if dN != 0 {
		bB = 1
		bC = by
		goto aF
	}
	Fn4007(m, z)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(z+788)))
	bB = base.B2i32(uint32(L) <= uint32(bA+bz))
	bC = bA
aF:
	bD = bB & base.B2i32(uint32(bC+-16384) <= uint32(L))
aE:
	m.G0 = L
	if bD == 0 {
		goto C
	}
	goto B
D:
	dT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(dT+N<<2)))
	ai = *(*int32)(unsafe.Add(a, uint32(bE+16)))
	bF = 12
	aj = *(*int32)(unsafe.Add(a, uint32(bE+bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dU = *(*int32)(unsafe.Add(a, uint32(l0+bF)))
	if bG != dU {
		ak = bG
		goto aG
	}
	dV = Fn64(m, l0)
	a = m.M
	if dV < 0 {
		goto aH
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ak = dW
aG:
	dX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(dX+ak<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(bH)))
	if dY != 25 {
		bI = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ak + 1
	bI = bH
aI:
	bJ = bI
aJ:
	if bJ == 0 {
		goto c
	}
	bK = l0 + 88
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL + 1
	if bL == 4000 {
		goto aK
	}
	dZ = Fn5331(m)
	a = m.M
	d0 = Fn4006(m, dZ, 1)
	a = m.M
	if d0 == 0 {
		goto aL
	}
aK:
	Fn95(m, l0)
	a = m.M
aL:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d1 != 0 {
		goto E
	}
	bM = l0 + 8
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = Fn297(m, l0)
	a = m.M
	if bO != 0 {
		O = bO
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d2 != 0 {
		goto E
	}
	bP = Fn192(m, l0)
	a = m.M
	if bP != 0 {
		O = bP
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bN
E:
	O = 0
F:
	bQ = l0 + 88
	d3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d3 + -1
	if O == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bR != d4 {
		al = bR
		goto aM
	}
	d5 = Fn64(m, l0)
	a = m.M
	if d5 < 0 {
		goto aN
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = d6
aM:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(d7+al<<2)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if d8 != 22 {
		bT = 0
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = al + 1
	bT = bS
aO:
	am = bT
aP:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if d9 != 0 {
		goto c
	}
	bU = l0 + 88
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV + 1
	if bV == 4000 {
		goto aQ
	}
	ea = Fn5331(m)
	a = m.M
	eb = Fn4006(m, ea, 1)
	a = m.M
	if eb == 0 {
		goto aR
	}
aQ:
	Fn95(m, l0)
	a = m.M
aR:
	ec = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ec != 0 {
		h = 0
		goto j
	}
	bW = l0 + 8
	ed = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = Fn70(m, l0, 54)
	a = m.M
	if bX == 0 {
		goto G
	}
	bY = Fn74(m, l0)
	a = m.M
	if bY == 0 {
		goto G
	}
	an = Fn138(m, l0, bX, bY)
	a = m.M
	if an == 0 {
		goto aS
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ee == 0 {
		h = an
		goto j
	}
aS:
	ef = Fn4469(m)
	a = m.M
	if ef == 0 {
		h = an
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
aT:
	h = 0
j:
	bZ = l0 + 88
	eg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eg + -1
	eh = *(*int32)(unsafe.Add(a, uint32(b)))
	if eh != 0 {
		goto c
	}
	q = Fn294(m, l0)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)))
	if ei != 0 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ej = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b0 != ej {
		ao = b0
		goto aU
	}
	ek = Fn64(m, l0)
	a = m.M
	if ek < 0 {
		goto aV
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ao = el
aU:
	em = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(em+ao<<2)))
	en = *(*int32)(unsafe.Add(a, uint32(b1)))
	if en != 26 {
		b2 = 0
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ao + 1
	b2 = b1
aW:
	ap = b2
aX:
	if ap == 0 {
		goto c
	}
	b3 = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aq+-1 < b3 {
		A = b3
		goto H
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = aq<<2 + eo + -4
	b4 = aq
aY:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	b5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(b5+-4) < 3 {
		goto aZ
	}
	if b5 != 0 {
		A = as
		goto H
	}
aZ:
	b6 = b4 + -1
	if 0 < b6 {
		ar = ar + -4
		b4 = b6
		goto aY
	}
	A = as
H:
	if A == 0 {
		goto b
	}
	b7 = 20
	b8 = *(*int32)(unsafe.Add(a, uint32(A+b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(A+24)))
	ca = *(*int32)(unsafe.Add(a, uint32(l0+b7)))
	if h == 0 {
		goto a0
	}
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	k = *(*int32)(unsafe.Add(a, uint32(ep+4)))
	B = *(*int32)(unsafe.Add(a, uint32(k+16)))
	at = B & 32
	switch int32(uint32(B)>>2)&7 + -1 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	if at == 0 {
		goto a3
	}
	if B&64 != 0 {
		goto a4
	}
	cd = 28
a5:
	ew = *(*int32)(unsafe.Add(a, uint32(k+cd)))
	l = ew
d:
	if q != 0 {
		goto a6
	}
	cg = 0
a7:
	P = Fn3787(m, O, l, cg, aj, ai, b8, b9, ca)
	a = m.M
	if am != 0 {
		goto a8
	}
	r = P
I:
	if r == 0 {
		goto a9
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)))
	if eI == 0 {
		co = r
		goto A
	}
a9:
	ck = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = *(*int32)(unsafe.Add(a, uint32(eJ+88)))
	if cl == ck {
		cm = ck
		goto ba
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cl+4)))
	cm = eK
ba:
	if cm == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
aD:
	dS = *(*int32)(unsafe.Add(a, uint32(b)))
	if dS != 0 {
		goto b
	}
	goto D
c:
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	eL = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if eL == 0 {
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)))
	if eM != 0 {
		goto b
	}
	cn = Fn295(m, l0)
	a = m.M
	if cn != 0 {
		co = cn
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = N
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bJ = 0
	goto aJ
aN:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	am = 0
	goto aP
G:
	*(*int32)(unsafe.Add(a, uint32(bW))) = ed
	goto aT
aV:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = 0
	goto aX
a0:
	if q != 0 {
		goto bb
	}
	ce = 114
bc:
	if am != 0 {
		goto bd
	}
	cf = -1
be:
	l = cf
	goto d
a2:
	if at == 0 {
		goto bf
	}
	if B&64 != 0 {
		goto bg
	}
	cc = 28
bh:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(k+cc))))
	l = et
	goto d
a1:
	if at == 0 {
		goto bi
	}
	if B&64 != 0 {
		goto bj
	}
	cb = 28
bk:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(k+cb))))
	l = eq
	goto d
bi:
	er = *(*int32)(unsafe.Add(a, uint32(k+28)))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	l = es
	goto d
bj:
	cb = 20
	goto bk
bf:
	eu = *(*int32)(unsafe.Add(a, uint32(k+28)))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(eu))))
	l = ev
	goto d
bg:
	cc = 20
	goto bh
a3:
	ex = *(*int32)(unsafe.Add(a, uint32(k+28)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	l = ey
	goto d
a4:
	cd = 20
	goto a5
bb:
	ce = -1
	goto bc
bd:
	cf = ce
	goto be
a6:
	ez = *(*int32)(unsafe.Add(a, uint32(q)))
	cg = ez
	goto a7
a8:
	if P == 0 {
		r = P
		goto I
	}
	if h == 0 {
		goto bl
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	eA = *(*int32)(unsafe.Add(a, uint32(ch+24)))
	eB = *(*int32)(unsafe.Add(a, uint32(ch+20)))
	au = h + 4
	Q = eB
	R = eA
J:
	S = 0
	eE = *(*int32)(unsafe.Add(a, uint32(au)))
	eF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cj = Fn3791(m, eE, S, aj, ai+1, Q, R+-1, eF)
	a = m.M
	if cj == S {
		av = S
		goto K
	}
	T = Fn3727(m, 2, ca)
	a = m.M
	if T == 0 {
		av = S
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(T+12))) = P
	*(*int32)(unsafe.Add(a, uint32(T+8))) = cj
	eG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	eH = Fn3789(m, T, aj, ai, Q, R, eG)
	a = m.M
	av = eH
K:
	r = av
	goto I
bl:
	if q != 0 {
		ci = *(*int32)(unsafe.Add(a, uint32(q)))
		eC = *(*int32)(unsafe.Add(a, uint32(ci+24)))
		eD = *(*int32)(unsafe.Add(a, uint32(ci+20)))
		au = q + 4
		Q = eD
		R = eC + 1
		goto J
	}
	au = ap + 32
	Q = b8
	R = b9
	goto J
af:
	if d != 0 {
		goto bm
	}
	ax = 0
bn:
	if !(uint32(ax) < 4294967284) {
		eT = Fn4493(m)
		a = m.M
		e = 0
		goto h
	}
	ay = ax + 12
	s = Fn5197(m, eR, ay)
	a = m.M
	if s != 0 {
		goto bo
	}
	eU = Fn4493(m)
	a = m.M
	e = 0
	goto h
bm:
	ax = d<<2 + -4
	goto bn
bo:
	if ay == 0 {
		goto bp
	}
	base.MemoryFill(m, s, int32(0), ay)
bp:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = s + 8
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	e = s
	goto h
al:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 <= E {
		goto bq
	}
	aG = 0
br:
	if aG == E {
		F = e
		goto L
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aH = Fn3727(m, aG, fb)
	a = m.M
	if aH != 0 {
		goto bs
	}
	G = 0
	goto x
bq:
	cF = 0
	aE = e + 8
	cG = E
bt:
	cH = 1
	cI = *(*int32)(unsafe.Add(a, uint32(aE)))
	e8 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if e8 != 22 {
		aF = cH
		goto M
	}
	cJ = 4
	cK = *(*int32)(unsafe.Add(a, uint32(cI+cJ)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cK+cJ)))
	if e9 != 19646544 {
		aF = cH
		goto M
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cK+8)))
	aF = base.B2i32(fa != 0)
M:
	cL = aF + cF
	cM = cG + -1
	if cM != 0 {
		cF = cL
		aE = aE + 4
		cG = cM
		goto bt
	}
	aG = cL
	goto br
L:
	ff = *(*int32)(unsafe.Add(a, uint32(F)))
	switch ff {
	case 0:
		goto k
	case 1:
		goto bu
	default:
	}
bv:
	fk = Fn140(m, l0, F, a1, aZ, cD, cE, e7)
	a = m.M
	aK = fk
bw:
	aL = 0
	if aK == aL {
		aM = aL
		goto N
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ac+32)))
	fm = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Z = Fn5197(m, fm, 8)
	a = m.M
	if Z == 0 {
		aM = aL
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aK
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = fl
	aM = Z
N:
	G = aM
	goto x
bs:
	if E < 1 {
		goto bx
	}
	cN = 8
	cO = E
	aI = e + cN
	Y = 0
by:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	fc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if fc != 22 {
		goto O
	}
	cP = 4
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ+cP)))
	fd = *(*int32)(unsafe.Add(a, uint32(cQ+cP)))
	if fd != 19646544 {
		goto O
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cQ+8)))
	if fe == 0 {
		cR = Y
		goto bz
	}
O:
	*(*int32)(unsafe.Add(a, uint32(aH+cN+Y<<2))) = aJ
	cR = Y + 1
bz:
	cS = cO + -1
	if cS != 0 {
		cO = cS
		aI = aI + 4
		Y = cR
		goto by
	}
bx:
	F = aH
	goto L
k:
	fi = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	fj = Fn3789(m, F, a1, aZ, cD, cE, fi)
	a = m.M
	aK = fj
	goto bw
bu:
	fg = *(*int32)(unsafe.Add(a, uint32(F+8)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	if fh != 22 {
		goto bv
	}
	goto k
	goto k
}
func Fn698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ci, b, Y, aL, cj, aM, ck, C, q, aN, cl, Z, aO, aP, cm, cn int32
	var co, cp, aQ, cq, cr, cs, u, aR, aS, k, aT, ct, aU, cu, aV, aW int32
	var cv, cw, aX, aY, l, D, cx, aZ, a0, a1, a2, a3, cy, aa, ab, a4 int32
	var cz, E, a5, a6, F, a7, a8, v, a9, cA, ba, cB, bb, cC, ac, bc int32
	var bd, G, be, cD, ad, cE, ae, bf, bg, cF, bh, cG, cH, bi, af, r int32
	var H, ag, n, ah, bj, bk, I, ai, aj, s, J, cI, cJ, d, ak, bl int32
	var al, am, bm, bn, bo, an, bp, cK, bq, ao, ap, aq, ar, K, L, cL int32
	var cM, cN, cO, o, cP, cQ, cR, w, as, br, bs, cS, cT, e, N, p int32
	var bt, cU, at, bu, O, h, x, P, i, cV, cW, cX, bv, cY, cZ, bw int32
	var c0, bx, c1, by, c2, bz, c3, c4, Q, c5, bA, au, bB, bC, y, c6 int32
	var c7, c8, f, c9, da, av, bD, bE, R, S, bF, bG, T, t, aw, bH int32
	var bI, ax, ay, bJ, bK, z, az, U, bL, aA, bM, V, aB, bN, bO, aC int32
	var bP, db, bQ, dc, bR, bS, aD, aE, bT, bU, dd, bV, de, df, dg, bW int32
	var bX, aF, aG, W, dh, di, bY, dj, dk, bZ, dl, dm, b0, dn, do, b1 int32
	var aH, b2, b3, b4, aI, aJ, dp, dq, b5, b6, b7, b8, g, dr, ds, b9 int32
	var A, X, aK, j, dt, du, dv, ca, dw, dx, cb, dy, cc, dz, cd, ce int32
	var dA, dB, cf, dC, cg, ch, B, c int32
	_, _, _, _, _ = cs, c3, c8, dg, dA
	ci = m.G0
	b = ci - 32
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(Y+48)))
	if aL == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aL+132)))
	if cj == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, _consts[3]))
	ck = m.G0
	C = ck - 16
	m.G0 = C
	q = Fn509(m, l1)
	a = m.M
	if q != 0 {
		goto K
	}
	k = -1
f:
	m.G0 = C + 16
	if k != -1 {
		goto L
	}
	aT = 0
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = *(*int32)(unsafe.Add(a, uint32(ct+88)))
	if aU == aT {
		aV = aT
		goto M
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	aV = cu
M:
	if aV != 0 {
		c = -1
		goto a
	}
L:
	if l2 != 0 {
		goto N
	}
	b6 = 255
O:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < k {
		g = k
		goto P
	}
	b8 = b7 + k
	if b8 < 0 {
		goto Q
	}
	g = b8
P:
	if g < b7 {
		goto R
	}
Q:
	dr = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dr, 16906049)
	a = m.M
	c = -1
a:
	m.G0 = b + 32
	return c
n:
	if Y != 19636064 {
		goto S
	}
	ac = -1
	bc = b + 28
	bd = b + 24
	G = b + 20
	be = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if be != 19619644 {
		goto T
	}
	ae = 1
U:
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	bf = ae
V:
	bg = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bg != 19619644 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bf >> 31 & 2147483647
X:
	bh = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bh != 19619644 {
		goto Y
	}
	cG = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = cG>>31 ^ 2147483647
Z:
	af = 0
o:
	if af < 0 {
		c = ac
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = b + 28
	ag = b + 24
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if -1 < ah {
		goto aa
	}
	bj = ah + r
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if -1 < bj {
		goto p
	}
	bk = n >> 31
ab:
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
p:
	I = *(*int32)(unsafe.Add(a, uint32(ag)))
	if -1 < I {
		goto ac
	}
	ai = I + r
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai
	if -1 < ai {
		s = ai
		goto q
	}
	aj = n >> 31
ad:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aj
	s = aj
q:
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	if -1 < n {
		goto ae
	}
	if s < J {
		goto af
	}
	d = 0
g:
	if l2 != 0 {
		goto ag
	}
	e = 0
	N = 0
ah:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < p {
		goto ai
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bt < cU {
		O = bt
		goto r
	}
s:
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e != 0 {
		goto aj
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c9 < 1 {
		goto ak
	}
	da = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, da, 16923658)
	a = m.M
	c = -1
	goto a
K:
	aN = Fn1792(m, q)
	a = m.M
	if aN != -1 {
		u = aN
		goto t
	}
	cl = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if aO == cl {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	if aP == 0 {
		goto c
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[5]))
	co = Fn4470(m, aP, cn)
	a = m.M
	if co == cm {
		goto c
	}
	Fn4460(m, Z)
	a = m.M
	if aM != 0 {
		goto al
	}
	cp = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cp&3 == 2 {
		goto am
	}
	aQ = 2147483647
an:
	u = aQ
t:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		k = u
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		k = u
		goto f
	}
	Fn2323(m, q)
	a = m.M
	k = u
	goto f
c:
	u = -1
	goto t
al:
	cq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	cs = Fn4459(m, Z, aM, 16846570, C)
	a = m.M
	goto c
am:
	aQ = -2147483648
	goto an
N:
	aW = b + 28
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	if l2 != 0 {
		goto ao
	}
	Fn4503(m, 16937622, 604)
	a = m.M
	v = -1
u:
	if v != -1 {
		goto ap
	}
	a9 = 0
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	ba = *(*int32)(unsafe.Add(a, uint32(cA+88)))
	if ba == a9 {
		bb = a9
		goto aq
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	bb = cB
aq:
	if bb == 0 {
		goto v
	}
ar:
	c = -1
	goto a
v:
	cC = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cC, 17018645)
	a = m.M
	goto ar
ap:
	if uint32(v) < 256 {
		b6 = v
		goto O
	}
	goto v
ao:
	cv = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+84)))
	aX = cw & 16777216
	if aX != 0 {
		l = l2
		goto w
	}
	aY = Fn509(m, l2)
	a = m.M
	if aY != 0 {
		l = aY
		goto w
	}
	v = -1
	goto u
w:
	D = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if 15 < uint32(D) {
		goto as
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l+12)))
	F = cx * (1 - D&3)
h:
	if aX != 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto i
	}
	Fn2323(m, l)
	a = m.M
i:
	v = F
	goto u
as:
	aZ = 3
	a0 = int32(uint32(D) >> (uint(aZ) % 32))
	a1 = D & aZ
	a2 = 1 - a1
	a3 = a0<<2 + l
	cy = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	aa = cy
	ab = a3 + 4
	a4 = a0 + -1
at:
	if 4 <= uint32(aa) {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ab)))
	E = cz | aa<<30
	a5 = a4 + -1
	if 0 < a5 {
		aa = E
		ab = ab + -4
		a4 = a5
		goto at
	}
	if E < 0 {
		goto au
	}
	F = E * a2
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(aW))) = a2
	F = -1
	goto h
au:
	if uint32(a1) < 2 {
		goto j
	}
	a6 = -2147483648
	if E == a6 {
		F = a6
		goto h
	}
	goto j
S:
	c6 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c6
	c7 = *(*int32)(unsafe.Add(a, _consts[7]))
	c8 = Fn4454(m, c7, 16825042, b+16)
	a = m.M
	c = -1
	goto a
x:
	af = bi
	goto o
T:
	cD = Fn4095(m, be, G)
	a = m.M
	if cD == 0 {
		bi = -1
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if ad == -2147483648 {
		ae = -2147483647
		goto U
	}
	if ad != 0 {
		bf = ad
		goto V
	}
	cE = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cE, 16851345)
	a = m.M
	af = -1
	goto o
y:
	bi = -1
	goto x
W:
	cF = Fn4095(m, bg, bc)
	a = m.M
	if cF == 0 {
		goto y
	}
	goto X
Y:
	cH = Fn4095(m, bh, bd)
	a = m.M
	if cH != 0 {
		goto Z
	}
	goto y
aa:
	if ah < r {
		goto p
	}
	bk = n>>31 + r
	goto ab
ac:
	if I < r {
		s = I
		goto q
	}
	aj = n>>31 + r
	goto ad
ae:
	if J < s {
		goto av
	}
	d = 0
	goto g
af:
	cI = base.I32_div_s(J+(s^-1), 0-n)
	d = cI + 1
	goto g
av:
	cJ = base.I32_div_s(s+(J^-1), n)
	d = cJ + 1
	goto g
ag:
	if l2 == l0 {
		goto aw
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ak == 19573120 {
		goto z
	}
	bl = 19573120
	al = *(*int32)(unsafe.Add(a, uint32(ak+172)))
	if al != 0 {
		goto ax
	}
	am = ak
ay:
	if am != bl {
		goto az
	}
	ap = 1
A:
	if ap != 0 {
		goto z
	}
aw:
	aq = 0
	if l2 == aq {
		o = aq
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	K = *(*int32)(unsafe.Add(a, uint32(ar+48)))
	if K == 0 {
		o = aq
		goto b
	}
	L = 1
	cL = *(*int32)(unsafe.Add(a, uint32(K+132)))
	if cL != 0 {
		o = L
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(K+64)))
	if cM != 0 {
		o = L
		goto b
	}
	if ar == 19579228 {
		o = L
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(K+72)))
	if cN != 0 {
		o = L
		goto b
	}
	cO = Fn2866(m, ar, 19579228)
	a = m.M
	o = base.B2i32(cO != 0)
b:
	if o != 0 {
		goto aA
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+87))))
	if cQ&16 == 0 {
		goto aB
	}
aA:
	cR = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, cR, 17018544)
	a = m.M
	c = ac
	goto a
z:
	cS = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	cT = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	e = cS
	N = cT
	goto ah
k:
	ap = ao
	goto A
ax:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if bo < 1 {
		ao = bn
		goto k
	}
	an = al + 16
	bp = bo
aC:
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if cK == bl {
		goto aD
	}
	bq = bp + -1
	if bq == 0 {
		ao = bn
		goto k
	}
	an = an + 4
	bp = bq
	goto aC
aE:
	ao = 0
	goto k
az:
	bm = *(*int32)(unsafe.Add(a, uint32(am+128)))
	if bm != 0 {
		am = bm
		goto ay
	}
	goto aE
aD:
	ap = 1
	goto A
aB:
	w = Fn903(m, 19573120, l2)
	a = m.M
	if w == 0 {
		c = ac
		goto a
	}
	as = Fn698(m, l0, l1, w)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		c = as
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		c = as
		goto a
	}
	Fn2323(m, w)
	a = m.M
	c = as
	goto a
B:
	if p != 1 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = e + (h - x)
	if -1 < i {
		goto aF
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if cV < 1 {
		goto aG
	}
	cW = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, cW, 16923658)
	a = m.M
	y = -1
d:
	c = y
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	h = O
	x = O
	goto B
ai:
	if p == 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if at <= bu {
		h = at
		x = bu
		goto B
	}
	O = at
	goto r
C:
	if e < 1 {
		goto D
	}
	if e == 0 {
		goto D
	}
	base.MemoryCopy(m, bC+h, N, e)
D:
	y = bB
	goto d
aF:
	if i == 0 {
		au = P
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bz <= 2147483630-i {
		goto aH
	}
	c3 = Fn4493(m)
	a = m.M
	y = -1
	goto d
aG:
	if h != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = P - i
E:
	cY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cZ = Fn674(m, l0, cY+i)
	a = m.M
	if -1 < cZ {
		by = 0
		goto F
	}
	if h != 0 {
		goto aJ
	}
	bw = l0 + 20
	c0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = c0 + i
	y = -1
	goto d
aI:
	cX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bv = cX - x
	if bv == 0 {
		goto E
	}
	base.MemoryCopy(m, P+h+e, P+x, bv)
	goto E
F:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bB = by
	bC = c2
	goto C
aJ:
	bx = l0 + 8
	c1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = c1 + i
	by = -1
	goto F
l:
	bB = 0
	bC = au
	goto C
aH:
	c4 = Fn674(m, l0, bz+i)
	a = m.M
	if !(0 <= c4) {
		y = -1
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bA = c5 - (e + h)
	if bA == 0 {
		au = Q
		goto l
	}
	base.MemoryCopy(m, Q+h+e, Q+x, bA)
	au = Q
	goto l
aj:
	if e == d {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	df = *(*int32)(unsafe.Add(a, _consts[6]))
	dg = Fn4454(m, df, 16919141, b)
	a = m.M
	c = -1
	goto a
ak:
	if d == 0 {
		c = 0
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p <= -1 {
		goto aL
	}
	R = av
	S = p
aM:
	if d < 1 {
		bR = R
		bS = S
		goto aN
	}
	if d == 1 {
		bM = 0
		V = R
		aB = S
		goto aO
	}
	bF = 0
	bG = l0 + 8
	T = bF
	t = R
	aw = S
aP:
	bH = -1
	bI = *(*int32)(unsafe.Add(a, uint32(bG)))
	if uint32(aw+t) < uint32(bI) {
		goto aQ
	}
	ax = bI + (t ^ bH)
aR:
	if ax == 0 {
		goto aS
	}
	base.MemoryCopy(m, f+(t+T), f+t+1, ax)
aS:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bJ = -1
	bK = *(*int32)(unsafe.Add(a, uint32(bG)))
	z = ay + t
	if uint32(ay+z) < uint32(bK) {
		goto aT
	}
	az = bK + (z ^ bJ)
aU:
	if az == 0 {
		goto aV
	}
	base.MemoryCopy(m, f+(T+z)+-1, f+z+1, az)
aV:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bL = U + z
	aA = T + -2
	if bF-d&2147483646 != aA {
		T = aA
		t = bL
		aw = U
		goto aP
	}
	if d&1 == 0 {
		bQ = U
		goto aW
	}
	bM = 0 - aA
	V = bL
	aB = U
aO:
	bN = -1
	bO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(aB+V) < uint32(bO) {
		goto aX
	}
	aC = bO + (V ^ bN)
aY:
	if aC == 0 {
		goto aZ
	}
	bP = f + V
	base.MemoryCopy(m, bP-bM, bP+1, aC)
aZ:
	db = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bQ = db
aW:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bR = dc
	bS = bQ
aN:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aE = bS*d + bR
	if uint32(aD) <= uint32(aE) {
		bV = aD
		goto a0
	}
	bT = aD - aE
	if bT == 0 {
		goto a1
	}
	bU = f + aE
	base.MemoryCopy(m, bU-d, bU, bT)
a1:
	dd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bV = dd
a0:
	de = Fn674(m, l0, bV-d)
	a = m.M
	c = de
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av + 1
	bD = 0 - p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	bE = av + p*(d+-1)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bE
	R = bE
	S = bD
	goto aM
aQ:
	ax = aw + bH
	goto aR
aT:
	az = ay + bJ
	goto aU
aX:
	aC = aB + bN
	goto aY
aK:
	if !(1 <= d) {
		c = 0
		goto a
	}
	bW = d & 3
	bX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(d) < 4 {
		b2 = bX
		b3 = 0
		goto G
	}
	aF = bX
	aG = 0
a2:
	W = N + aG
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(f+aF))) = uint8(dh)
	di = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bY = di + aF
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	*(*uint8)(unsafe.Add(a, uint32(f+bY))) = uint8(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bZ = dk + bY
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(W+2))))
	*(*uint8)(unsafe.Add(a, uint32(f+bZ))) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b0 = dm + bZ
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(W+3))))
	*(*uint8)(unsafe.Add(a, uint32(f+b0))) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b1 = do + b0
	aH = aG + 4
	if d&2147483644 != aH {
		aF = b1
		aG = aH
		goto a2
	}
	if bW != 0 {
		b2 = b1
		b3 = aH
		goto G
	}
	c = 0
	goto a
G:
	b4 = bW
	aI = b2
	aJ = N + b3
a3:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(f+aI))) = uint8(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b5 = b4 + -1
	if b5 != 0 {
		b4 = b5
		aI = dq + aI
		aJ = aJ + 1
		goto a3
	}
	c = 0
	goto a
R:
	if l2 != 0 {
		ds = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		*(*uint8)(unsafe.Add(a, uint32(ds+g))) = uint8(b6)
		c = 0
		goto a
	}
	b9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	A = g + b9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	X = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = X + (g - A)
	if -1 < j {
		goto a4
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dt < 1 {
		goto a5
	}
	du = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, du, 16923658)
	a = m.M
	B = -1
e:
	c = B
	goto a
H:
	B = ch
	goto e
a4:
	if j == 0 {
		goto m
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ce <= 2147483630-j {
		goto a6
	}
	dA = Fn4493(m)
	a = m.M
	B = -1
	goto e
a5:
	if g != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aK - j
I:
	dw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dx = Fn674(m, l0, dw+j)
	a = m.M
	if -1 < dx {
		cd = 0
		goto J
	}
	if g != 0 {
		goto a8
	}
	cb = l0 + 20
	dy = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = dy + j
	B = -1
	goto e
a7:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ca = dv - A
	if ca == 0 {
		goto I
	}
	base.MemoryCopy(m, aK+g+X, aK+A, ca)
	goto I
J:
	ch = cd
	goto H
a8:
	cc = l0 + 8
	dz = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = dz + j
	cd = -1
	goto J
m:
	ch = 0
	goto H
a6:
	dB = Fn674(m, l0, ce+j)
	a = m.M
	if !(0 <= dB) {
		B = -1
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cg = dC - (X + g)
	if cg == 0 {
		goto m
	}
	base.MemoryCopy(m, cf+g+X, cf+A, cg)
	goto m
}
func Fn759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, aZ, F, p, X, G, Y, Z, H, aa, a0, u, ab, a1, a2 int32
	var a3, a4, a5, h, I, v, a6, ac, c, a7, a8, d, w, a9, ba, bb int32
	var bc, j, ad, bd, ae, af, ag, i, ah, ai, aj, ak, k, al, be, q int32
	var r, am, an, J, K, bf, bg, ao, ap, aq, ar, as, at, au, av, l int32
	var n, bh, bi, aw, bj, bk, ax, bl, bm, ay, bn, bo, L, az, N, o int32
	var x, bp, aA, bq, br, bs, aB, f, g, aC, aD, aE, aF, aG, O, y int32
	var z, bt, s, A, bu, bv, bw, P, aH, Q, aI, bx, aJ, aK, aL, aM int32
	var aN, by, aO, R, B, S, C, D, aP, bz, aQ, E, bA, aR, T, aS int32
	var aT, aU, bB, U, aV, aW, aX, e, V, W, t int32
	aY = m.G0
	b = aY - 1120
	m.G0 = b
	if l3 == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	F = aZ + l2
d:
	p = 0
	X = Fn4625(m, l1, l2, p, l3, 19574168, 1, 2, p, p, b)
	a = m.M
	if X == p {
		t = p
		goto b
	}
	G = X
	Y = F
m:
	Z = 1
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	aa = 0
	if Y == Z {
		u = aa
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G+4)))
	u = a0
n:
	if H == 19619644 {
		h = aa
		I = Z
		goto e
	}
	ab = 0
	a1 = Fn524(m, H, b+52, ab)
	a = m.M
	if a1 != 0 {
		t = ab
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a2 == 256 {
		goto o
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, a4, 16876094)
	a = m.M
	V = b + 52
	W = a3
f:
	Fn519(m, V)
	a = m.M
	t = W
b:
	m.G0 = b + 1120
	return t
l:
	if l1 == 0 {
		F = l2
		goto d
	}
	if 2 <= uint32(l2+-1) {
		F = l2
		goto d
	}
	G = l1
	Y = l2
	goto m
e:
	if u == 0 {
		goto p
	}
	v = 0
	a6 = Fn524(m, u, b+8, v)
	a = m.M
	if a6 == v {
		goto g
	}
	if I != 0 {
		t = v
		goto b
	}
	V = b + 52
	W = v
	goto f
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = a5
	I = base.B2i32(H == 0)
	goto e
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < c {
		goto q
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, a8, 16883941)
	a = m.M
	e = a7
a:
	if I != 0 {
		goto r
	}
	Fn519(m, b+52)
	a = m.M
r:
	if u == 0 {
		t = e
		goto b
	}
	V = b + 8
	W = e
	goto f
p:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	goto g
q:
	d = Fn2328(m, 19573120)
	a = m.M
	if d == 0 {
		e = 0
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = w
	if -1 < c {
		goto s
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, ba, 16883995)
	a = m.M
	i = a9
c:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = i
	if i != 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		e = w
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai == 0 {
		aX = w
		goto h
	}
	e = w
	goto a
s:
	if c == 0 {
		i = 19690960
		goto c
	}
	if !(uint32(c) < 2147483631) {
		bb = 0
		bc = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, bc, 16905618)
		a = m.M
		i = bb
		goto c
	}
	j = Fn2589(m, c+17)
	a = m.M
	if j == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19575216
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < ad {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = ad + 1
v:
	Fn2386(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = c
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(j+c+16))) = uint8(bd)
	af = j
w:
	ag = af
x:
	i = ag
	goto c
u:
	ae = Fn4493(m)
	a = m.M
	if ae != 0 {
		af = ae
		goto w
	}
	ag = 0
	goto x
h:
	Fn2323(m, d)
	a = m.M
	e = aX
	goto a
t:
	aj = 20
	ak = 16
	k = i + ak
	*(*int32)(unsafe.Add(a, uint32(d+aj))) = k
	*(*int32)(unsafe.Add(a, uint32(d+ak))) = k
	al = 8
	be = *(*int32)(unsafe.Add(a, uint32(i+al)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = be
	*(*int32)(unsafe.Add(a, uint32(d+al))) = c
	q = *(*int32)(unsafe.Add(a, uint32(l0+aj)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r != 0 {
		goto i
	}
	if h == 0 {
		goto i
	}
	if c != 0 {
		goto y
	}
	e = d
	goto a
i:
	if h == 0 {
		goto z
	}
	N = -256
	o = b + 96
A:
	x = h + N
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(x+256))))
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	aA = 4
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(x+257))))
	*(*int32)(unsafe.Add(a, uint32(o+aA))) = bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(x+258))))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = br
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(x+259))))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bs
	aB = N + aA
	if aB != 0 {
		N = aB
		o = o + 16
		goto A
	}
B:
	if r < 1 {
		goto j
	}
	aF = r & 3
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(r) < 4 {
		aH = 0
		goto C
	}
	O = 0
D:
	y = b + 96
	z = aG + O
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	s = 2
	A = -1
	*(*int32)(unsafe.Add(a, uint32(y+bt<<(uint(s)%32)))) = A
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	*(*int32)(unsafe.Add(a, uint32(y+bu<<(uint(s)%32)))) = A
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(z+s))))
	*(*int32)(unsafe.Add(a, uint32(y+bv<<(uint(s)%32)))) = A
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	*(*int32)(unsafe.Add(a, uint32(y+bw<<(uint(s)%32)))) = A
	P = O + 4
	if r&2147483644 != P {
		O = P
		goto D
	}
	if aF == 0 {
		goto j
	}
	aH = P
C:
	Q = aG + aH
	aI = aF
E:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aJ = -1
	*(*int32)(unsafe.Add(a, uint32(b+96+bx<<2))) = aJ
	aK = aI + aJ
	if aK != 0 {
		Q = Q + 1
		aI = aK
		goto E
	}
j:
	if c != 0 {
		goto F
	}
	e = d
	goto a
y:
	am = c & 3
	if am != 0 {
		goto G
	}
	as = k
	at = c
	au = q
H:
	if 4 <= uint32(c) {
		goto I
	}
	e = d
	goto a
G:
	an = am
	J = k
	K = q
J:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h+bf))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bg)
	ao = 1
	ap = J + ao
	aq = K + ao
	ar = an + -1
	if ar != 0 {
		an = ar
		J = ap
		K = aq
		goto J
	}
	as = ap
	at = c & -4
	au = aq
	goto H
I:
	av = at + 4
	l = as
	n = au
K:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h+bh))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bi)
	aw = 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(n+aw))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h+bj))))
	*(*uint8)(unsafe.Add(a, uint32(l+aw))) = uint8(bk)
	ax = 2
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(n+ax))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h+bl))))
	*(*uint8)(unsafe.Add(a, uint32(l+ax))) = uint8(bm)
	ay = 3
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(n+ay))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h+bn))))
	*(*uint8)(unsafe.Add(a, uint32(l+ay))) = uint8(bo)
	L = 4
	az = av + -4
	if L < az {
		av = az
		l = l + L
		n = n + L
		goto K
	}
	e = d
	goto a
z:
	f = 0
	g = b + 96
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g+28))) = f + 7
	*(*int32)(unsafe.Add(a, uint32(g+24))) = f + 6
	*(*int32)(unsafe.Add(a, uint32(g+20))) = f + 5
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(g+16))) = f + aC
	*(*int32)(unsafe.Add(a, uint32(g+12))) = f + 3
	aD = 8
	*(*int32)(unsafe.Add(a, uint32(g+aD))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(g+aC))) = f + 1
	aE = f + aD
	if aE != 256 {
		f = aE
		g = g + 32
		goto L
	}
	goto B
F:
	if c&1 != 0 {
		goto M
	}
	R = q
	B = k
	S = c
k:
	if c == 1 {
		aU = B
		goto N
	}
	C = R
	D = B
	aP = S + 2
O:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+96+bz<<2)))
	if aQ == -1 {
		E = D
		goto P
	}
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aQ)
	E = D + 1
P:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	aR = *(*int32)(unsafe.Add(a, uint32(b+96+bA<<2)))
	if aR == -1 {
		T = E
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aR)
	T = E + 1
Q:
	aS = 2
	aT = aP + -2
	if aS < aT {
		C = C + aS
		D = T
		aP = aT
		goto O
	}
	aU = T
N:
	bB = Fn674(m, d, aU-k)
	a = m.M
	if bB <= -1 {
		goto R
	}
	e = d
	goto a
M:
	aL = q + 1
	aM = -1
	aN = c + aM
	by = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aO = *(*int32)(unsafe.Add(a, uint32(b+96+by<<2)))
	if aO == aM {
		R = aL
		B = k
		S = aN
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(i+16))) = uint8(aO)
	R = aL
	B = i + 17
	S = aN
	goto k
R:
	U = 0
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		e = U
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		e = U
		goto a
	}
	aX = U
	goto h
}
func Fn986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32) int32 {
	a := m.M
	var G, bi, b, bj, bk, bl, bm, ao, bn, bo, bp, bq, ap, k, br, bs int32
	var bt, H, I, g, l, c, bu, bv, t, u, bw, bx, aq, ar, J, n int32
	var as, at, au, av, aw, K, ax, by, ay, bz, d, L, bA, bB, bC, bD int32
	var i, az, bE, aA, aB, aC, e, aD, v, N, w, O, aE, aF, bF, P int32
	var aG, bG, aH, Q, R, S, aI, T, aJ, bH, x, y, aK, U, o, V int32
	var j, z, W, aL, X, bI, aM, p, aN, aO, aP, bJ, bK, bL, aQ, bM int32
	var bN, bO, bP, Y, aR, aS, bQ, bR, bS, Z, aa, aT, q, r, aU, A int32
	var B, ab, ac, aV, aW, bT, ad, aX, bU, aY, C, ae, aZ, af, ag, a0 int32
	var bV, bW, a1, a2, a3, ah, ai, D, a4, bX, bY, aj, a5, bZ, b0, b1 int32
	var ak, al, b2, a6, b3, a7, b4, am, a8, an, a9, ba, b5, b6, bb, bc int32
	var bd, b7, b8, b9, ca, cb, cc, cd, ce, f, E, be, bf, h, F, bg int32
	var bh, s int32
	_, _, _, _ = bp, bt, bP, ce
	G = 0
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	if l9 == G {
		goto b
	}
	if l11 == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l9+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+84)))
	if bk&67108864 == 0 {
		goto b
	}
	if l10 == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l11+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+84)))
	if bm&67108864 == 0 {
		goto b
	}
	ao = 4
	bn = *(*int32)(unsafe.Add(a, uint32(l10+ao)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn+87))))
	if bo&ao != 0 {
		goto p
	}
b:
	bp = 0
	bq = m.G0
	ap = 16
	k = bq - ap
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k))) = 16937820
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 787
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = *(*int32)(unsafe.Add(a, _consts[9]))
	bt = Fn4459(m, br, bs, 16855515, k)
	a = m.M
	m.G0 = k + ap
	s = G
c:
	m.G0 = b + 80
	return s
p:
	H = 8
	I = *(*int32)(unsafe.Add(a, uint32(l11+H)))
	g = *(*int32)(unsafe.Add(a, uint32(l9+H)))
	l = *(*int32)(unsafe.Add(a, uint32(l10+H)))
	c = I + g + l
	if c != 0 {
		goto q
	}
	d = 19731580
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	L = 0
	if d == L {
		h = L
		goto d
	}
	if -1 < c {
		goto r
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bB, 16883995)
	a = m.M
	e = bA
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if e == 0 {
		f = L
		goto a
	}
	if 1 <= g {
		goto s
	}
	x = 0
h:
	if I < 1 {
		q = c
		r = x
		goto t
	}
	y = 16
	aK = e + y
	U = c
	o = x
	V = 0
u:
	j = *(*int32)(unsafe.Add(a, uint32(l11+y+V<<2)))
	if g < 1 {
		goto v
	}
	z = aK
	W = l9 + y
	aL = g
w:
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	bI = m.G0
	aM = 16
	p = bI - aM
	m.G0 = p
	aN = 4
	aO = *(*int32)(unsafe.Add(a, uint32(j+aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(X+aN)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+87))))
	if bJ&aM == 0 {
		goto i
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if bK&16 == 0 {
		goto i
	}
	if X != j {
		goto x
	}
	Y = 0
j:
	m.G0 = p + 16
	if Y == 0 {
		goto y
	}
	aR = aL + -1
	if aR != 0 {
		z = z + 1
		W = W + 4
		aL = aR
		goto w
	}
v:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aS + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d+y+o<<2))) = j
	bQ = 64
	*(*uint8)(unsafe.Add(a, uint32(aK+o))) = uint8(bQ)
	Z = U
	aa = o + 1
A:
	aT = V + 1
	if aT != I {
		U = Z
		o = aa
		V = aT
		goto u
	}
	q = Z
	r = aa
t:
	if l < 1 {
		goto k
	}
	if l == 1 {
		ae = r
		aZ = 0
		goto B
	}
	aU = 20
	A = r<<2 + d + aU
	B = l10 + aU
	ab = 0
C:
	ac = *(*int32)(unsafe.Add(a, uint32(B+-4)))
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aV {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aV + 1
D:
	*(*int32)(unsafe.Add(a, uint32(A+-4))) = ac
	aW = e + r + ab
	bT = 128
	*(*uint8)(unsafe.Add(a, uint32(aW+16))) = uint8(bT)
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aX {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aX + 1
E:
	*(*int32)(unsafe.Add(a, uint32(A))) = ad
	bU = 128
	*(*uint8)(unsafe.Add(a, uint32(aW+17))) = uint8(bU)
	aY = 8
	C = ab + 2
	if l&2147483646 != C {
		A = A + aY
		B = B + aY
		ab = C
		goto C
	}
	if l&1 == 0 {
		goto k
	}
	ae = r + C
	aZ = C
B:
	af = 16
	ag = *(*int32)(unsafe.Add(a, uint32(l10+af+aZ<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a0 + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d+af+ae<<2))) = ag
	bV = 128
	*(*uint8)(unsafe.Add(a, uint32(e+af+ae))) = uint8(bV)
k:
	if l5&1 != 0 {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l6+8)))
	a1 = int32(uint32(bW) >> 1)
	if a1 == 0 {
		goto l
	}
	a2 = 16
	a3 = 0
	ah = a3
	ai = a3
G:
	D = l6 + a2 + ah<<1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	switch a4 + -67 {
	case 0:
		goto H
	default:
		ak = 0
		al = a4
	case 17:
		goto I
	}
m:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(al&255)+uint32(_consts[10]))))
	a6 = ah + b2 + 1
	if a6 < a1 {
		ah = a6
		ai = ak
		goto G
	}
l:
	b3 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if q == b3 {
		bb = d
		bc = e
		goto J
	}
	a7 = 0
	b4 = Fn2818(m, b+76, q)
	a = m.M
	if b4 < a7 {
		f = a7
		goto a
	}
	am = b + 72
	a8 = Fn816(m, am, q)
	a = m.M
	if -1 < a8 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ba
	if ba != 0 {
		goto g
	}
	Fn2323(m, an)
	a = m.M
g:
	if a8 < 0 {
		f = 0
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bb = b6
	bc = b5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l17
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l15
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l14
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l13
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l12
	bd = 0
	b7 = Fn981(m, b+8)
	a = m.M
	if b7 < bd {
		f = bd
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l9+8)))
	if l3 == b8 {
		goto K
	}
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ca, 17007228)
	a = m.M
	f = b9
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		h = f
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		h = f
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		h = f
		goto d
	}
	Fn2323(m, E)
	a = m.M
	h = f
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		s = h
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		s = h
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		s = h
		goto c
	}
	Fn2323(m, F)
	a = m.M
	s = h
	goto c
q:
	if !(-1 < c) {
		Fn4503(m, 16937735, 40)
		a = m.M
		d = 0
		goto e
	}
	if 20 < uint32(c) {
		goto L
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[11]))
	t = bv + c<<3
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12])))
	if u == bu {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12]))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13]))) = bx + -1
	Fn2386(m, u)
	a = m.M
	J = u
M:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	n = J
N:
	as = c << 2
	if as == 0 {
		goto O
	}
	base.MemoryFill(m, n+16, int32(0), as)
O:
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	au = *(*int32)(unsafe.Add(a, uint32(at+3836)))
	av = au + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	K = n + -8
	*(*int32)(unsafe.Add(a, uint32(aw))) = K
	ax = n + -4
	by = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw | by&3
	ay = at + 3824
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = au
	*(*int32)(unsafe.Add(a, uint32(av))) = K
	d = n
	goto e
o:
	d = 0
	goto e
P:
	ar = Fn4493(m)
	a = m.M
	if ar != 0 {
		n = ar
		goto N
	}
	goto o
n:
	aq = Fn4590(m, 19637168, c)
	a = m.M
	if aq != 0 {
		J = aq
		goto M
	}
	goto o
L:
	if 536870907 < uint32(c) {
		goto P
	}
	goto n
r:
	if c == 0 {
		e = 19690960
		goto f
	}
	if !(uint32(c) < 2147483631) {
		bC = 0
		bD = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, bD, 16905618)
		a = m.M
		e = bC
		goto f
	}
	i = Fn2589(m, c+17)
	a = m.M
	if i == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19575216
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < az {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = az + 1
R:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(i+c+16))) = uint8(bE)
	aB = i
S:
	aC = aB
T:
	e = aC
	goto f
Q:
	aA = Fn4493(m)
	a = m.M
	if aA != 0 {
		aB = aA
		goto S
	}
	aC = 0
	goto T
s:
	if g == 1 {
		R = 0
		goto U
	}
	aD = 20
	v = d + aD
	N = 0
	w = l9 + aD
V:
	O = *(*int32)(unsafe.Add(a, uint32(w+-4)))
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(v+-4))) = O
	aF = e + N
	bF = 32
	*(*uint8)(unsafe.Add(a, uint32(aF+16))) = uint8(bF)
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
X:
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	bG = 32
	*(*uint8)(unsafe.Add(a, uint32(aF+17))) = uint8(bG)
	aH = 8
	Q = N + 2
	if g&2147483646 != Q {
		v = v + aH
		N = Q
		w = w + aH
		goto V
	}
	if g&1 == 0 {
		x = g
		goto h
	}
	R = Q
U:
	S = 16
	aI = R << 2
	T = *(*int32)(unsafe.Add(a, uint32(l9+S+aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aJ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aJ + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(d+S+aI))) = T
	bH = 32
	*(*uint8)(unsafe.Add(a, uint32(e+S+R))) = uint8(bH)
	x = g
	goto h
y:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bS = bR | 64
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bS)
	Z = U + -1
	aa = o
	goto A
i:
	aQ = 12
	bM = *(*int32)(unsafe.Add(a, uint32(aO+aQ)))
	bN = *(*int32)(unsafe.Add(a, uint32(aP+aQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bM
	bO = *(*int32)(unsafe.Add(a, _consts[7]))
	bP = Fn4454(m, bO, 16831626, p)
	a = m.M
	Y = -1
	goto j
x:
	bL = Fn3443(m, X, j)
	a = m.M
	Y = bL
	goto j
Z:
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
	ce = Fn4454(m, cd, 16906822, b)
	a = m.M
	f = cc
	goto a
I:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	aj = ai<<8 | bY
	if q <= aj {
		goto Z
	}
	a5 = e + a2 + aj
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	b0 = bZ | 16
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ak = 0
	al = b1
	goto m
H:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	ak = ai<<8 | bX
	al = 67
	goto m
K:
	cb = Fn983(m, b+8)
	a = m.M
	f = cb
	goto a
}
func Fn1760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b1, b, N, ay, b2, az, b3, w, n, aA, b4, O, aB, aC, b5, b6 int32
	var b7, b8, aD, b9, ca, cb, t, aE, aF, l, aG, cc, aH, cd, aI, ce int32
	var aJ, cf, aK, aL, aM, x, aN, cg, P, ch, Q, aO, aP, ci, aQ, cj int32
	var ck, aR, R, o, y, S, h, T, aS, aT, z, U, V, p, A, cl int32
	var cm, f, aU, cn, aV, co, aW, B, cp, cq, cr, aX, C, cs, ct, aY int32
	var W, cu, u, X, Y, Z, cv, aa, cw, aZ, a0, a1, a2, ab, a3, cx int32
	var cy, a4, a5, a6, ac, ad, a7, cz, a8, a9, cA, ba, e, ae, bb, cB int32
	var bc, bd, be, cC, bf, D, bg, cD, bh, cE, af, ag, ah, bi, ai, bj int32
	var bk, bl, cF, cG, bm, bn, bo, cH, cI, cJ, bp, bq, v, br, bs, cK int32
	var cL, cM, cN, E, j, F, bt, bu, aj, bv, bw, bx, by, k, bz, bA int32
	var q, G, c, r, H, ak, i, al, bB, bC, I, am, an, s, J, cO int32
	var cP, g, bD, cQ, bE, cR, bF, cS, cT, cU, ao, bG, bH, bI, cV, cW int32
	var ap, bJ, bK, aq, bL, bM, K, bN, bO, cX, cY, cZ, c0, c1, bP, c2 int32
	var c3, ar, as, at, bQ, bR, c4, au, bS, bT, c5, bU, bV, av, aw, bW int32
	var bX, bY, ax, bZ, b0, L, c6, c7, c8, d int32
	_, _, _, _, _, _ = cb, ct, cE, cW, cY, c8
	b1 = m.G0
	b = b1 - 32
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(N+48)))
	if ay == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ay+132)))
	if b2 == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, _consts[3]))
	b3 = m.G0
	w = b3 - 16
	m.G0 = w
	n = Fn509(m, l1)
	a = m.M
	if n != 0 {
		goto F
	}
	l = -1
f:
	m.G0 = w + 16
	if l != -1 {
		goto G
	}
	aG = 0
	cc = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*int32)(unsafe.Add(a, uint32(cc+88)))
	if aH == aG {
		aI = aG
		goto H
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	aI = cd
H:
	if aI == 0 {
		goto n
	}
	d = -1
a:
	m.G0 = b + 32
	return d
m:
	if N != 19636064 {
		goto I
	}
	aK = -1
	aL = b + 28
	aM = b + 24
	x = b + 20
	aN = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aN != 19619644 {
		goto J
	}
	Q = 1
K:
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	aO = Q
L:
	aP = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aP != 19619644 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = aO >> 31 & 2147483647
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aQ != 19619644 {
		goto O
	}
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = cj>>31 ^ 2147483647
P:
	R = 0
o:
	if R < 0 {
		d = aK
		goto a
	}
	if l2 != 0 {
		goto Q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = b + 28
	S = b + 24
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if -1 < T {
		goto R
	}
	aS = T + o
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if -1 < aS {
		goto p
	}
	aT = h >> 31
S:
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
p:
	z = *(*int32)(unsafe.Add(a, uint32(S)))
	if -1 < z {
		goto T
	}
	U = z + o
	*(*int32)(unsafe.Add(a, uint32(S))) = U
	if -1 < U {
		p = U
		goto q
	}
	V = h >> 31
U:
	*(*int32)(unsafe.Add(a, uint32(S))) = V
	p = V
q:
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if -1 < h {
		goto V
	}
	if p < A {
		goto W
	}
	f = 0
g:
	if -1 < h {
		goto X
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aU < cn {
		aW = aU
		goto r
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B != 1 {
		goto Y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cr = Fn1708(m, l0, cp, cq, 0)
	a = m.M
	d = cr
	goto a
s:
	cf = Fn1755(m, l0, aJ, l2)
	a = m.M
	d = cf
	goto a
n:
	ce = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aJ = ce + l
	goto s
G:
	if -1 < l {
		aJ = l
		goto s
	}
	goto n
F:
	aA = Fn1792(m, n)
	a = m.M
	if aA != -1 {
		t = aA
		goto t
	}
	b4 = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if aB == b4 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if aC == 0 {
		goto d
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[5]))
	b7 = Fn4470(m, aC, b6)
	a = m.M
	if b7 == b5 {
		goto d
	}
	Fn4460(m, O)
	a = m.M
	if az != 0 {
		goto Z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if b8&3 == 2 {
		goto aa
	}
	aD = 2147483647
ab:
	t = aD
t:
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		l = t
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aF
	if aF != 0 {
		l = t
		goto f
	}
	Fn2323(m, n)
	a = m.M
	l = t
	goto f
d:
	t = -1
	goto t
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	cb = Fn4459(m, O, az, 16846570, w)
	a = m.M
	goto d
aa:
	aD = -2147483648
	goto ab
i:
	d = -1
	goto a
I:
	c6 = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c6
	c7 = *(*int32)(unsafe.Add(a, _consts[7]))
	c8 = Fn4454(m, c7, 16825099, b+16)
	a = m.M
	goto i
u:
	R = aR
	goto o
J:
	cg = Fn4095(m, aN, x)
	a = m.M
	if cg == 0 {
		aR = -1
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if P == -2147483648 {
		Q = -2147483647
		goto K
	}
	if P != 0 {
		aO = P
		goto L
	}
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ch, 16851345)
	a = m.M
	R = -1
	goto o
v:
	aR = -1
	goto u
M:
	ci = Fn4095(m, aP, aL)
	a = m.M
	if ci == 0 {
		goto v
	}
	goto N
O:
	ck = Fn4095(m, aQ, aM)
	a = m.M
	if ck != 0 {
		goto P
	}
	goto v
Q:
	if l0 != l2 {
		goto ac
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	cG = Fn1703(m, l2, 0, cF)
	a = m.M
	c = cG
ad:
	if c == 0 {
		d = aK
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = b + 28
	ak = b + 24
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if -1 < al {
		goto ae
	}
	bB = al + r
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if -1 < bB {
		goto w
	}
	bC = i >> 31
af:
	*(*int32)(unsafe.Add(a, uint32(H))) = bC
w:
	I = *(*int32)(unsafe.Add(a, uint32(ak)))
	if -1 < I {
		goto ag
	}
	am = I + r
	*(*int32)(unsafe.Add(a, uint32(ak))) = am
	if -1 < am {
		s = am
		goto x
	}
	an = i >> 31
ah:
	*(*int32)(unsafe.Add(a, uint32(ak))) = an
	s = an
x:
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	if -1 < i {
		goto ai
	}
	if s < J {
		goto aj
	}
	g = 0
j:
	if -1 < i {
		goto ak
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bD < cQ {
		bF = bD
		goto y
	}
k:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cS != 1 {
		goto al
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = Fn1708(m, l0, cT, cU, c)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		d = ao
		goto a
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH == 0 {
		L = ao
		goto e
	}
	d = ao
	goto a
R:
	if T < o {
		goto p
	}
	aT = h>>31 + o
	goto S
T:
	if z < o {
		p = z
		goto q
	}
	V = h>>31 + o
	goto U
V:
	if A < p {
		goto am
	}
	f = 0
	goto g
W:
	cl = base.I32_div_s(A+(p^-1), 0-h)
	f = cl + 1
	goto g
am:
	cm = base.I32_div_s(p+(A^-1), h)
	f = cm + 1
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	goto h
X:
	if h == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	co = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aV <= co {
		goto h
	}
	aW = aV
	goto r
Y:
	if !(1 <= f) {
		d = 0
		goto a
	}
	if -1 < B {
		goto an
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0 - B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX + B*(f+-1)
an:
	C = Fn2579(m, f<<2)
	a = m.M
	if C == 0 {
		cs = *(*int32)(unsafe.Add(a, _consts[0]))
		ct = Fn1228(m, cs)
		a = m.M
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(cu) <= uint32(W) {
		a4 = W
		a5 = aY
		goto ao
	}
	u = W
	X = aY
	Y = C
	Z = 0
ap:
	cv = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aa = cv + u<<2
	cw = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	aZ = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(u+X) < uint32(a0) {
		goto aq
	}
	a1 = a0 + (u ^ aZ)
ar:
	a2 = a1 << 2
	if a2 == 0 {
		goto as
	}
	base.MemoryCopy(m, aa+Z, aa+4, a2)
as:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a3 = ab + u
	cx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(a3) < uint32(cx) {
		u = a3
		X = ab
		Y = Y + 4
		Z = Z + -4
		goto ap
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a4 = cy
	a5 = ab
ao:
	a6 = l0 + 8
	ac = *(*int32)(unsafe.Add(a, uint32(a6)))
	ad = a5*f + a4
	if uint32(ac) <= uint32(ad) {
		ba = ac
		goto at
	}
	a7 = (ac - ad) << 2
	if a7 == 0 {
		goto au
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a8 = 2
	a9 = cz + ad<<(uint(a8)%32)
	base.MemoryCopy(m, a9-f<<(uint(a8)%32), a9, a7)
au:
	cA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ba = cA
at:
	e = ba - f
	*(*int32)(unsafe.Add(a, uint32(a6))) = e
	ae = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ae < e {
		goto av
	}
	bb = 0
	if ae < 33 {
		ag = bb
		goto z
	}
	if ae>>1 <= e {
		ag = bb
		goto z
	}
av:
	cB = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bc = 3
	bd = -4
	be = (e + e>>(uint(bc)%32) + 6) & bd
	cC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if be-e < e-cC {
		goto aw
	}
	bf = be
ax:
	if e != 0 {
		goto ay
	}
	D = 0
az:
	if 536870911 < uint32(D) {
		goto aA
	}
	bg = l0 + 12
	cD = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = Fn2581(m, cD, D<<2)
	a = m.M
	if bh != 0 {
		goto aB
	}
aA:
	if cB <= e {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	af = 0
A:
	ag = af
z:
	ah = C
	bi = f
aD:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bk
	if bk != 0 {
		goto B
	}
	Fn2323(m, ai)
	a = m.M
B:
	bl = bi + -1
	if bl != 0 {
		ah = ah + 4
		bi = bl
		goto aD
	}
	Fn2582(m, C)
	a = m.M
	d = ag
	goto a
aq:
	a1 = X + aZ
	goto ar
aB:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = D
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	af = 0
	goto A
aw:
	bf = (e + bc) & bd
	goto ax
ay:
	D = bf
	goto az
aC:
	cE = Fn4493(m)
	a = m.M
	af = -1
	goto A
ac:
	if l2 != 0 {
		goto aE
	}
	bm = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+88)))
	if bo == bm {
		goto aF
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	if cH != 0 {
		q = bm
		goto b
	}
aF:
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, bn, cJ, 16896653)
	a = m.M
	G = cI
l:
	c = G
	goto ad
b:
	G = q
	goto l
aE:
	bp = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bp == 19608672 {
		goto aG
	}
	if bp != 19637168 {
		goto aH
	}
aG:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bq {
		q = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bq + 1
	G = l2
	goto l
aH:
	v = Fn591(m, l2)
	a = m.M
	if v != 0 {
		goto aI
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*int32)(unsafe.Add(a, _consts[7]))
	cL = Fn4473(m, bs, cK)
	a = m.M
	if cL == br {
		q = br
		goto b
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4466(m, bs, cN, 16913231)
	a = m.M
	G = cM
	goto l
aI:
	E = 0
	j = Fn1692(m, E)
	a = m.M
	if j == E {
		k = E
		goto c
	}
	F = Fn1709(m, j, v)
	a = m.M
	if F != 0 {
		goto aJ
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		k = E
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	aj = 0
	if bu == aj {
		bx = aj
		by = j
		goto C
	}
	k = aj
c:
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		q = k
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		q = k
		goto b
	}
	Fn2323(m, v)
	a = m.M
	q = k
	goto b
C:
	Fn2323(m, by)
	a = m.M
	k = bx
	goto c
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	if !(bv <= 1073741823) {
		k = j
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	if bw != 0 {
		k = j
		goto c
	}
	bx = j
	by = F
	goto C
ae:
	if al < r {
		goto w
	}
	bC = i>>31 + r
	goto af
ag:
	if I < r {
		s = I
		goto x
	}
	an = i>>31 + r
	goto ah
ai:
	if J < s {
		goto aK
	}
	g = 0
	goto j
aj:
	cO = base.I32_div_s(J+(s^-1), 0-i)
	g = cO + 1
	goto j
aK:
	cP = base.I32_div_s(s+(J^-1), i)
	g = cP + 1
	goto j
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bF
	goto k
ak:
	if i == 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bE <= cR {
		goto k
	}
	bF = bE
	goto y
e:
	Fn2323(m, c)
	a = m.M
	d = L
	goto a
al:
	bI = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bI == g {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	cW = Fn4454(m, cV, 16919207, b)
	a = m.M
	ap = -1
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		d = ap
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK == 0 {
		L = ap
		goto e
	}
	d = ap
	goto a
aL:
	if g != 0 {
		goto aM
	}
	aq = 0
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		d = aq
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM == 0 {
		L = aq
		goto e
	}
	d = aq
	goto a
aM:
	K = Fn2579(m, g<<2)
	a = m.M
	if K != 0 {
		goto aN
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto D
	}
	Fn2323(m, c)
	a = m.M
D:
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	cY = Fn1228(m, cX)
	a = m.M
	goto i
aN:
	cZ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+87))))
	if c0&2 == 0 {
		goto aO
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bP = c1
aP:
	if g < 1 {
		goto aQ
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = c3
	as = bP
	at = K
	bQ = g
aR:
	bR = c2 + ar<<2
	c4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(at))) = c4
	au = *(*int32)(unsafe.Add(a, uint32(as)))
	bS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bS {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bS + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(bR))) = au
	bT = 4
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bU = bQ + -1
	if bU != 0 {
		ar = c5 + ar
		as = as + bT
		at = at + bT
		bQ = bU
		goto aR
	}
	bV = g
	av = K
aT:
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	bW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bW {
		goto E
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bX
	if bX != 0 {
		goto E
	}
	Fn2323(m, aw)
	a = m.M
E:
	bY = bV + -1
	if bY != 0 {
		bV = bY
		av = av + 4
		goto aT
	}
aQ:
	Fn2582(m, K)
	a = m.M
	ax = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		d = ax
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		d = ax
		goto a
	}
	L = ax
	goto e
aO:
	bP = c + 16
	goto aP
}
func Fn2442(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ir, I, dZ, is, d0, it, d1, iu, iv, d2, iw, ix, iy, iz, d3, d4 int32
	var d5, d6, d7, bZ, iA, iB, b0, iC, g, iD, b1, d8, aD, aE, b2, b3 int32
	var aF, iE, b4, d9, ea, eb, ec, ed, iF, ee, iG, b5, ef, b6, b7, eg int32
	var eh, ei, iH, ej, iI, iJ, Z, aa, iK, b8, ek, h, el, n, ab, b9 int32
	var aG, ca, iL, cb, aH, cc, iM, cd, aI, ce, iN, cf, aJ, cg, iO, ch int32
	var aK, aL, em, aM, ci, iP, en, cj, ck, iQ, eo, cl, cm, iR, ep, cn int32
	var co, iS, eq, cp, cq, er, e, cr, es, et, cs, iT, eu, ac, iU, ev int32
	var o, ad, ct, aN, cu, iV, cv, aO, cw, iW, cx, aP, cy, iX, cz, aQ int32
	var cA, iY, cB, aR, aS, ew, aT, cC, iZ, ex, cD, cE, i0, ey, cF, cG int32
	var i1, ez, cH, cI, i2, eA, cJ, cK, eB, f, eC, cL, cM, eD, aU, u int32
	var i3, eE, cN, aV, v, eF, eG, eH, i4, aW, aX, cO, i5, eI, i6, eJ int32
	var i7, eK, i8, i9, aY, aZ, eL, ae, cP, cQ, eM, eN, cR, ja, eO, af int32
	var jb, eP, cS, eQ, a0, w, jc, eR, cT, a1, x, eS, eT, eU, jd, a2 int32
	var a3, cU, je, eV, jf, eW, jg, eX, jh, ji, a4, a5, eY, ag, cV, eZ int32
	var e0, cW, e1, a6, y, jj, e2, cX, z, e3, e4, e5, jk, a7, a8, cY int32
	var jl, e6, jm, e7, jn, e8, jo, jp, a9, ba, e9, J, cZ, c0, jq, fa int32
	var c1, c2, jr, bb, K, s, t, A, c3, c4, js, fb, fc, jt, ju, fd int32
	var jv, jw, c5, jx, ah, fe, jy, ff, fg, jz, B, C, fh, jA, fi, fj int32
	var jB, c6, fk, c7, i, fl, c, fm, jC, jD, c8, jE, ai, bc, fn, aj int32
	var c9, fo, fp, bd, da, db, fq, L, be, dc, jF, fr, jG, jH, jI, dd int32
	var fs, ft, de, fu, jJ, fv, fw, jK, jL, jM, fx, jN, jO, fy, N, jP int32
	var O, df, fz, jQ, jR, jS, ak, fA, jT, j, D, fB, fC, fD, fE, bf int32
	var jU, al, am, fF, fG, fH, fI, fJ, dg, dh, an, fK, di, fL, dj, fM int32
	var dk, fN, p, fO, fP, jV, dl, fQ, jW, fR, jX, jY, jZ, j0, fS, j1 int32
	var dm, j2, ao, fT, j3, fU, P, fV, Q, dn, fW, j4, j5, j6, ap, fX int32
	var j7, k, E, fY, fZ, f0, f1, bg, j8, aq, ar, f2, f3, f4, f5, f6 int32
	var do, dp, as, f7, dq, f8, dr, f9, ds, ga, q, gb, gc, j9, dt, gd int32
	var ka, ge, kb, kc, kd, ke, gf, kf, at, kg, gg, au, R, gh, du, kh int32
	var gi, gj, gk, ki, gl, dv, S, gm, d, T, kj, kk, dw, kl, av, bh int32
	var gn, aw, dx, gp, gq, bi, dy, dz, gr, U, bj, dA, km, gs, kn, ko int32
	var kp, dB, gt, gu, dC, gv, kq, gw, gx, kr, ks, V, kt, gy, ku, kv int32
	var gz, W, kw, X, dD, gA, kx, ky, kz, ax, gB, kA, l, F, gC, gD int32
	var gE, gF, bk, kB, ay, az, gG, gH, gI, gJ, gK, dE, dF, aA, gL, dG int32
	var gM, dH, gN, dI, gO, r, gP, gQ, kC, dJ, gR, kD, gS, kE, kF, kG int32
	var kH, gT, kI, gU, dK, kJ, gV, kK, gW, gX, kL, kM, kN, aB, kO, H int32
	var gY, kP, gZ, dL, g0, dM, kQ, bl, Y, dN, g1, g2, bm, dO, aC, dP int32
	var dQ, kR, kS, kT, kU, g3, kV, kW, kX, kY, g4, b, g5, kZ, k0, k1 int32
	var k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh int32
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx int32
	var ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN int32
	var lO, lP, lQ, lR, lS, lT, lU, lV, dR, G, dS, g6 int32
	var lW, lX, lY, dT, lZ, bn, bo, g7, l2, l3, dU, l4, l5, l6, l7, l8 int64
	var dV, l9, bp, bq, g8, ma, dW, mb, br, bs, g9, mc, dX, md, bt, bu int64
	var ha, me, dY, mf, bv, bw, hb, hc, mg, hd, mh, mi, he, mj, bx, by int64
	var hf, hg, mk, hh, ml, mm, hi, mn, bz, bA, hj, hk, mo, hl, mp, mq int64
	var hm, mr, bB, bC, hn, ho, ms, hp, mt, hq, mu, hr, mv, mw, hs, mx int64
	var bD, bE, ht, hu, my, hv, mz, mA, hw, mB, bF, bG, hx, hy, mC, hz int64
	var mD, mE, hA, mF, bH, bI, hB, hC, mG, hD, mH, mI, hE, mJ, bJ, bK int64
	var hF, hG, mK, hH, mL, mM, hI, mN, bL, bM, hJ, hK, mO, hL, mP, mQ int64
	var hM, mR, bN, bO, hN, hO, mS, hP, mT, hQ, mU, hR, mV, hS, mW, hT int64
	var mX, hU, mY, hV, mZ, hW, m0, hX, m1, hY, m2, hZ, m3, h0, m4, h1 int64
	var m5, h2, m6, h3, m7, m8, h4, m9, bP, bQ, h5, h6, na, h7, nb, nc int64
	var h8, nd, bR, bS, h9, ia, ne, ib, nf, ng, ic, nh, bT, bU, id, ie int64
	var ni, ig, nj, nk, ih, nl, bV, bW, ii, ij, nm, ik, nn, il, no, im int64
	var np, in, nq, io, nr, ns, ip, nt, bX, bY, iq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iH, iL, iM, iN, iO, iU, iV, iW, iX, iY, i3, jb, jc, jj, jx, j2
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kJ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR
	_, _, _, _ = lS, lT, lU, lV
	ir = m.G0
	I = ir - 32
	m.G0 = I
	if l0 == 0 {
		goto i
	}
	if l0 == 17089216 {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	lW = *(*int64)(unsafe.Add(a, uint32(dZ)))
	*(*int64)(unsafe.Add(a, uint32(dZ))) = lW + 1
	is = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[14]))
	if d0 == is {
		goto t
	}
	it = *(*int32)(unsafe.Add(a, uint32(l0)))
	d1 = it + 8
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if iu != 0 {
		goto t
	}
	iv = 1
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(iv)
	d2 = 0
	iw = *(*int32)(unsafe.Add(a, uint32(l0)))
	lX = *(*int64)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[d0].(func(*base.Module, int32, int64, int32))(m, base.B2i32(l1 != d2), lX, ix)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(iy+8))) = uint8(d2)
t:
	iz = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[16]))
	if d3 == iz {
		goto u
	}
	if d3 == 19624704 {
		goto u
	}
	Z = base.B2i32(l1 == 1)
	aa = 0
v:
	if l1 != 2 {
		eZ = Z
		e0 = aa
		goto w
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if iK == 0 {
		goto S
	}
	b8 = 0
T:
	ek = *(*int32)(unsafe.Add(a, uint32(l0+712+b8*12)))
	if ek == 0 {
		goto U
	}
	h = ek
V:
	el = *(*int32)(unsafe.Add(a, uint32(h+48)))
	n = 3
	ab = 0
	b9 = h + 40
W:
	aG = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = aG & 3
	if ca != 1 {
		goto X
	}
	iL = Fn9168(m)
	a = m.M
	cb = h + 40
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = aH & 3
	if cc != 1 {
		goto Z
	}
	iM = Fn9168(m)
	a = m.M
	cd = h + 40
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = aI & 3
	if ce != 1 {
		goto ab
	}
	iN = Fn9168(m)
	a = m.M
	cf = h + 40
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = aJ & 3
	if cg != 1 {
		goto ad
	}
	iO = Fn9168(m)
	a = m.M
	ch = h + 40
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(ch)))
	aL = aK & 3
	em = 1
	aM = base.B2i32(aL != em)
	if aL == em {
		e = aM
		goto a
	}
	if n == aL {
		e = aM
		goto a
	}
	if ab|base.B2i32(aL != 3) == 0 {
		e = aM
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	iP = base.B2i32(ci == aK)
	if ci == aK {
		goto af
	}
	en = ci
ag:
	*(*int32)(unsafe.Add(a, uint32(ch))) = en
	if iP == 0 {
		goto ae
	}
	e = aM
a:
	if e != 0 {
		goto ah
	}
	cr = 0
ai:
	es = cr + -1
	if uint32(cr) < 2 {
		goto aj
	}
	et = Fn9226(m)
	a = m.M
	if et != 0 {
		goto ak
	}
x:
	if uint32(es) < 10 {
		goto al
	}
	ev = 10
am:
	o = 3
	ad = 0
	ct = h + 40
an:
	aN = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = aN & 3
	if cu != 1 {
		goto ao
	}
	iV = Fn9168(m)
	a = m.M
	cv = h + 40
ap:
	aO = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = aO & 3
	if cw != 1 {
		goto aq
	}
	iW = Fn9168(m)
	a = m.M
	cx = h + 40
ar:
	aP = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = aP & 3
	if cy != 1 {
		goto as
	}
	iX = Fn9168(m)
	a = m.M
	cz = h + 40
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = aQ & 3
	if cA != 1 {
		goto au
	}
	iY = Fn9168(m)
	a = m.M
	cB = h + 40
av:
	aR = *(*int32)(unsafe.Add(a, uint32(cB)))
	aS = aR & 3
	ew = 1
	aT = base.B2i32(aS != ew)
	if aS == ew {
		f = aT
		goto b
	}
	if o == aS {
		f = aT
		goto b
	}
	if ad|base.B2i32(aS != 3) == 0 {
		f = aT
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	iZ = base.B2i32(cC == aR)
	if cC == aR {
		goto aw
	}
	ex = cC
ax:
	*(*int32)(unsafe.Add(a, uint32(cB))) = ex
	if iZ == 0 {
		goto av
	}
	f = aT
b:
	if f == 0 {
		cr = ev
		goto ai
	}
ah:
	if el != 0 {
		h = el
		goto V
	}
U:
	eC = b8 + 1
	if eC != 75 {
		b8 = eC
		goto T
	}
S:
	cL = 1
	cM = l0 + 4
	eD = *(*int32)(unsafe.Add(a, uint32(cM)))
	if eD == 0 {
		cP = cL
		goto y
	}
	aU = eD
ay:
	u = *(*int32)(unsafe.Add(a, uint32(cM)))
	i3 = base.B2i32(u == aU)
	if u == aU {
		goto az
	}
	eE = u
aA:
	*(*int32)(unsafe.Add(a, uint32(cM))) = eE
	if u == aU {
		goto aB
	}
	if u != 0 {
		aU = u
		goto ay
	}
aB:
	if u == 0 {
		cP = 1
		goto y
	}
	cN = l0 + 4
	aV = 1
	v = u
aC:
	eF = *(*int32)(unsafe.Add(a, uint32(v)))
	eG = (v + -1) & -4194304
	eH = eG + int32(uint32(v-eG)>>15)*60
	i4 = *(*int32)(unsafe.Add(a, uint32(eH+128)))
	aW = eH - i4
	aX = aW + 124
	cO = 0
	i5 = Fn2435(m, aX, cO, cO)
	a = m.M
	if i5 == cO {
		goto aD
	}
	Fn2436(m, aX, 0)
	a = m.M
	eI = aW + 144
	i6 = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i6
	*(*int32)(unsafe.Add(a, uint32(eI))) = v
	eJ = aW + 148
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(eJ))))
	eK = i7 + -1
	*(*uint16)(unsafe.Add(a, uint32(eJ))) = uint16(eK)
	if eK&65535 != 0 {
		goto aE
	}
	Fn2432(m, aX)
	a = m.M
	ae = aV
n:
	if eF != 0 {
		aV = ae
		v = eF
		goto aC
	}
	cP = ae
y:
	if cP&1 != 0 {
		J = Z
		cZ = aa
		c0 = cL
		goto z
	}
	cQ = 0
aF:
	eM = cQ + -1
	if uint32(cQ) < 2 {
		goto aG
	}
	eN = Fn9226(m)
	a = m.M
	if eN != 0 {
		goto aH
	}
A:
	if uint32(eM) < 10 {
		goto aI
	}
	eP = 10
aJ:
	cS = l0 + 4
	eQ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if eQ == 0 {
		cV = 1
		goto B
	}
	a0 = eQ
aK:
	w = *(*int32)(unsafe.Add(a, uint32(cS)))
	jc = base.B2i32(w == a0)
	if w == a0 {
		goto aL
	}
	eR = w
aM:
	*(*int32)(unsafe.Add(a, uint32(cS))) = eR
	if w == a0 {
		goto aN
	}
	if w != 0 {
		a0 = w
		goto aK
	}
aN:
	if w == 0 {
		cV = 1
		goto B
	}
	cT = l0 + 4
	a1 = 1
	x = w
aO:
	eS = *(*int32)(unsafe.Add(a, uint32(x)))
	eT = (x + -1) & -4194304
	eU = eT + int32(uint32(x-eT)>>15)*60
	jd = *(*int32)(unsafe.Add(a, uint32(eU+128)))
	a2 = eU - jd
	a3 = a2 + 124
	cU = 0
	je = Fn2435(m, a3, cU, cU)
	a = m.M
	if je == cU {
		goto aP
	}
	Fn2436(m, a3, 0)
	a = m.M
	eV = a2 + 144
	jf = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = jf
	*(*int32)(unsafe.Add(a, uint32(eV))) = x
	eW = a2 + 148
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(eW))))
	eX = jg + -1
	*(*uint16)(unsafe.Add(a, uint32(eW))) = uint16(eX)
	if eX&65535 != 0 {
		goto aQ
	}
	Fn2432(m, a3)
	a = m.M
	ag = a1
o:
	if eS != 0 {
		a1 = ag
		x = eS
		goto aO
	}
	cV = ag
B:
	if cV&1 == 0 {
		cQ = eP
		goto aF
	}
	J = Z
	cZ = aa
	c0 = cL
z:
	jq = base.B2i32(l1 != 0)
	fa = l0 + 168
	c1 = *(*int32)(unsafe.Add(a, uint32(fa)))
	c2 = l0 + 172
	jr = *(*int32)(unsafe.Add(a, uint32(c2)))
	if uint32(c1) <= uint32(jr) {
		goto aR
	}
	fi = 74
	fj = 0
aS:
	*(*int32)(unsafe.Add(a, uint32(c2))) = fj
	*(*int32)(unsafe.Add(a, uint32(fa))) = fi
	jB = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if jB == 0 {
		goto C
	}
	if l1 != 0 {
		goto aT
	}
	c6 = 74
aU:
	fk = l0 + 712
	if J != 0 {
		goto aV
	}
	c7 = 0
aW:
	i = fk + c7*12
	fl = *(*int32)(unsafe.Add(a, uint32(i)))
	if fl == 0 {
		goto aX
	}
	c = fl
aY:
	fm = *(*int32)(unsafe.Add(a, uint32(c+48)))
	jC = base.B2i32(l1 != 0)
	if l1 != 0 {
		goto aZ
	}
	jD = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if uint32(jD) < 4 {
		goto j
	}
aZ:
	c8 = c + 40
	jE = *(*int32)(unsafe.Add(a, uint32(c8)))
	ai = jE
a0:
	bc = *(*int32)(unsafe.Add(a, uint32(c8)))
	if bc == ai {
		goto a1
	}
	fn = bc
a2:
	*(*int32)(unsafe.Add(a, uint32(c8))) = fn
	if bc != ai {
		ai = bc
		goto a0
	}
	aj = ai & -4
	if aj == 0 {
		goto j
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+10))))
	fo = 1
	fp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if fp != 0 {
		goto a3
	}
	L = fo
	be = aj
p:
	if uint32(L) <= uint32(c9) {
		goto a4
	}
	Fn2427(m, 21, 17037722, 0)
	a = m.M
j:
	dd = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if dd == 0 {
		goto D
	}
	fs = c + 16
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ft == 0 {
		fv = dd
		goto a5
	}
	if jC == 0 {
		goto D
	}
	de = dd
a6:
	fu = *(*int32)(unsafe.Add(a, uint32(de)))
	if fu != 0 {
		de = fu
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ft
	jJ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	fv = jJ
a5:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(fs))) = fv
	fw = c + 15
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	jL = jK & 254
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(jL)
D:
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(c+24))))
	if jM != 0 {
		goto a7
	}
	fx = c + 14
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	jO = jN & 253
	*(*uint8)(unsafe.Add(a, uint32(fx))) = uint8(jO)
	fy = c + 44
	N = *(*int32)(unsafe.Add(a, uint32(fy)))
	jP = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(c+48)))
	df = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if df == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(df+48))) = O
a8:
	if O == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(O+52))) = df
a9:
	fz = i + 4
	jQ = *(*int32)(unsafe.Add(a, uint32(fz)))
	if c != jQ {
		goto ba
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c+52)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = jR
ba:
	jS = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != jS {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	ak = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if 512 < uint32(ak) {
		goto e
	}
	fA = ak + 3
	jT = *(*int32)(unsafe.Add(a, uint32(N+fA&-4+196)))
	if O != 0 {
		goto bb
	}
	j = 17089152
bc:
	if jT == j {
		goto e
	}
	D = int32(uint32(fA) >> 2)
	if uint32(ak) < 5 {
		an = 0
		goto bd
	}
	if 16 < uint32(ak) {
		goto be
	}
	fE = (D + 1) & 14
bf:
	bf = i + -12
bg:
	jU = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	al = jU + 3
	am = int32(uint32(al) >> 2)
	if 19 < uint32(al) {
		goto bh
	}
	fF = 1
	if 7 < uint32(al) {
		goto bi
	}
	fG = fF
bj:
	dg = fG
E:
	if uint32(bf) <= uint32(N+712) {
		goto bk
	}
	if fE == dg {
		bf = bf + -12
		goto bg
	}
bk:
	if uint32(am) < uint32(D) {
		goto bl
	}
	dh = D
bm:
	if uint32(D) < uint32(dh) {
		goto e
	}
	an = dh
bd:
	fK = D - an
	di = (fK + 1) & 7
	if di == 0 {
		dk = an
		goto bn
	}
	fL = di
	dj = an<<2 + N + 196
bo:
	*(*int32)(unsafe.Add(a, uint32(dj))) = j
	fM = fL + -1
	if fM != 0 {
		fL = fM
		dj = dj + 4
		goto bo
	}
	dk = an + di
bn:
	if uint32(fK) < 7 {
		goto e
	}
	fN = D - dk + 1
	p = N + dk<<2
bp:
	*(*int32)(unsafe.Add(a, uint32(p+224))) = j
	*(*int32)(unsafe.Add(a, uint32(p+220))) = j
	*(*int32)(unsafe.Add(a, uint32(p+216))) = j
	*(*int32)(unsafe.Add(a, uint32(p+212))) = j
	*(*int32)(unsafe.Add(a, uint32(p+208))) = j
	*(*int32)(unsafe.Add(a, uint32(p+204))) = j
	*(*int32)(unsafe.Add(a, uint32(p+200))) = j
	*(*int32)(unsafe.Add(a, uint32(p+196))) = j
	fO = fN + -8
	if fO != 0 {
		fN = fO
		p = p + 32
		goto bp
	}
e:
	fP = N + 164
	jV = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = jV + -1
	*(*int64)(unsafe.Add(a, uint32(c+48))) = 0
	dl = c + 14
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	if fQ&1 == 0 {
		fS = fQ
		goto bq
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c+44)))
	fR = jW + 176
	jX = *(*int32)(unsafe.Add(a, uint32(fR)))
	jY = *(*int32)(unsafe.Add(a, uint32(c+32)))
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+12))))
	*(*int32)(unsafe.Add(a, uint32(fR))) = jX - jY*jZ
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	fS = j0
bq:
	j1 = fS & 254
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(j1)
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	dm = jP + 20
	j2 = Fn2486(m, c, dm)
	a = m.M
	ao = (c + -1) & -4194304
	fT = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	if fT != 0 {
		goto br
	}
	Fn2487(m, ao, dm)
	a = m.M
f:
	if fm != 0 {
		c = fm
		goto aY
	}
aX:
	gl = c7 + 1
	if gl != c6 {
		c7 = gl
		goto aW
	}
C:
	kL = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2490(m, l0, J, kL+20)
	a = m.M
	if jq&cZ != 1 {
		goto F
	}
	kM = *(*int32)(unsafe.Add(a, uint32(l0)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM+12)))
	if kN != l0 {
		goto F
	}
	aB = -128
bs:
	kO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[17])))
	if kO == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[17])))
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[17]))) = gY
	if H == gY {
		goto c
	}
	kP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = kP
	l6 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = l7
	gZ = 6280
	dL = I + 8
	g0 = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	if 2 < uint32(g0+-3) {
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if dM != 0 {
		Y = dM
		goto G
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if kQ != 0 {
		goto bt
	}
	bl = 4096
bu:
	if uint32(gZ) < uint32(bl^-1) {
		goto bv
	}
	Y = gZ
G:
	dN = *(*int32)(unsafe.Add(a, uint32(dL)))
	if dN != H {
		goto bw
	}
	bm = H
	dO = Y
	aC = Y
bx:
	if g0 != 4 {
		goto by
	}
	if bm == 0 {
		goto c
	}
	if uint32(aC) < 1073741824 {
		goto c
	}
	dP = bm
	dQ = aC
bz:
	if dP == 0 {
		goto H
	}
	kR = 0
	l8 = *(*int64)(unsafe.Add(a, _consts[22]))
	dV = l8 + -1073741824
	*(*int64)(unsafe.Add(a, _consts[22])) = dV
	l9 = *(*int64)(unsafe.Add(a, _consts[23]))
	bp = l9
bA:
	if dV <= bp {
		goto bB
	}
	kS = 0
	bq = *(*int64)(unsafe.Add(a, _consts[23]))
	if bq == bp {
		goto bC
	}
	g8 = bq
bD:
	*(*int64)(unsafe.Add(a, _consts[23])) = g8
	if bq != bp {
		bp = bq
		goto bA
	}
bB:
	kT = 0
	ma = *(*int64)(unsafe.Add(a, _consts[24]))
	dW = ma + -1073741824
	*(*int64)(unsafe.Add(a, _consts[24])) = dW
	mb = *(*int64)(unsafe.Add(a, _consts[25]))
	br = mb
bE:
	if dW <= br {
		goto H
	}
	kU = 0
	bs = *(*int64)(unsafe.Add(a, _consts[25]))
	if bs == br {
		goto bF
	}
	g9 = bs
bG:
	*(*int64)(unsafe.Add(a, _consts[25])) = g9
	if bs != br {
		br = bs
		goto bE
	}
H:
	g3 = 1073741824
	if dQ < g3 {
		dP = dP + g3
		dQ = dQ + -1073741824
		goto bz
	}
c:
	g4 = aB + 4
	if g4 != 0 {
		aB = g4
		goto bs
	}
F:
	Fn2472(m, J, J)
	a = m.M
	if 1 < uint32(l1) {
		goto i
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g5 = b + 480
	if g5 == 19620544 {
		goto i
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b+488)))
	if hc == 0 {
		goto bH
	}
	kZ = 0
	mg = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, _consts[26])) = mg + hc
bH:
	k0 = 0
	hd = *(*int64)(unsafe.Add(a, _consts[27]))
	mh = *(*int64)(unsafe.Add(a, uint32(b+504)))
	*(*int64)(unsafe.Add(a, _consts[27])) = hd + mh
	mi = *(*int64)(unsafe.Add(a, uint32(b+496)))
	he = hd + mi
	mj = *(*int64)(unsafe.Add(a, _consts[28]))
	bx = mj
bI:
	if he <= bx {
		goto bJ
	}
	k1 = 0
	by = *(*int64)(unsafe.Add(a, _consts[28]))
	if by == bx {
		goto bK
	}
	hf = by
bL:
	*(*int64)(unsafe.Add(a, _consts[28])) = hf
	if by != bx {
		bx = by
		goto bI
	}
bJ:
	hg = *(*int64)(unsafe.Add(a, uint32(b+512)))
	if hg == 0 {
		goto bM
	}
	k2 = 0
	mk = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, _consts[29])) = mk + hg
bM:
	k3 = 0
	hh = *(*int64)(unsafe.Add(a, _consts[24]))
	ml = *(*int64)(unsafe.Add(a, uint32(b+528)))
	*(*int64)(unsafe.Add(a, _consts[24])) = hh + ml
	mm = *(*int64)(unsafe.Add(a, uint32(b+520)))
	hi = hh + mm
	mn = *(*int64)(unsafe.Add(a, _consts[25]))
	bz = mn
bN:
	if hi <= bz {
		goto bO
	}
	k4 = 0
	bA = *(*int64)(unsafe.Add(a, _consts[25]))
	if bA == bz {
		goto bP
	}
	hj = bA
bQ:
	*(*int64)(unsafe.Add(a, _consts[25])) = hj
	if bA != bz {
		bz = bA
		goto bN
	}
bO:
	hk = *(*int64)(unsafe.Add(a, uint32(b+536)))
	if hk == 0 {
		goto bR
	}
	k5 = 0
	mo = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, _consts[30])) = mo + hk
bR:
	k6 = 0
	hl = *(*int64)(unsafe.Add(a, _consts[22]))
	mp = *(*int64)(unsafe.Add(a, uint32(b+552)))
	*(*int64)(unsafe.Add(a, _consts[22])) = hl + mp
	mq = *(*int64)(unsafe.Add(a, uint32(b+544)))
	hm = hl + mq
	mr = *(*int64)(unsafe.Add(a, _consts[23]))
	bB = mr
bS:
	if hm <= bB {
		goto bT
	}
	k7 = 0
	bC = *(*int64)(unsafe.Add(a, _consts[23]))
	if bC == bB {
		goto bU
	}
	hn = bC
bV:
	*(*int64)(unsafe.Add(a, _consts[23])) = hn
	if bC != bB {
		bB = bC
		goto bS
	}
bT:
	ho = *(*int64)(unsafe.Add(a, uint32(b+560)))
	if ho == 0 {
		goto bW
	}
	k8 = 0
	ms = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, _consts[31])) = ms + ho
bW:
	hp = *(*int64)(unsafe.Add(a, uint32(b+568)))
	if hp == 0 {
		goto bX
	}
	k9 = 0
	mt = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, _consts[32])) = mt + hp
bX:
	hq = *(*int64)(unsafe.Add(a, uint32(b+576)))
	if hq == 0 {
		goto bY
	}
	la = 0
	mu = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, _consts[33])) = mu + hq
bY:
	lb = 0
	hr = *(*int64)(unsafe.Add(a, _consts[34]))
	mv = *(*int64)(unsafe.Add(a, uint32(b+592)))
	*(*int64)(unsafe.Add(a, _consts[34])) = hr + mv
	mw = *(*int64)(unsafe.Add(a, uint32(b+584)))
	hs = hr + mw
	mx = *(*int64)(unsafe.Add(a, _consts[35]))
	bD = mx
bZ:
	if hs <= bD {
		goto b0
	}
	lc = 0
	bE = *(*int64)(unsafe.Add(a, _consts[35]))
	if bE == bD {
		goto b1
	}
	ht = bE
b2:
	*(*int64)(unsafe.Add(a, _consts[35])) = ht
	if bE != bD {
		bD = bE
		goto bZ
	}
b0:
	hu = *(*int64)(unsafe.Add(a, uint32(b+600)))
	if hu == 0 {
		goto b3
	}
	ld = 0
	my = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, _consts[36])) = my + hu
b3:
	le = 0
	hv = *(*int64)(unsafe.Add(a, _consts[37]))
	mz = *(*int64)(unsafe.Add(a, uint32(b+616)))
	*(*int64)(unsafe.Add(a, _consts[37])) = hv + mz
	mA = *(*int64)(unsafe.Add(a, uint32(b+608)))
	hw = hv + mA
	mB = *(*int64)(unsafe.Add(a, _consts[38]))
	bF = mB
b4:
	if hw <= bF {
		goto b5
	}
	lf = 0
	bG = *(*int64)(unsafe.Add(a, _consts[38]))
	if bG == bF {
		goto b6
	}
	hx = bG
b7:
	*(*int64)(unsafe.Add(a, _consts[38])) = hx
	if bG != bF {
		bF = bG
		goto b4
	}
b5:
	hy = *(*int64)(unsafe.Add(a, uint32(b+624)))
	if hy == 0 {
		goto b8
	}
	lg = 0
	mC = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, _consts[39])) = mC + hy
b8:
	lh = 0
	hz = *(*int64)(unsafe.Add(a, _consts[40]))
	mD = *(*int64)(unsafe.Add(a, uint32(b+640)))
	*(*int64)(unsafe.Add(a, _consts[40])) = hz + mD
	mE = *(*int64)(unsafe.Add(a, uint32(b+632)))
	hA = hz + mE
	mF = *(*int64)(unsafe.Add(a, _consts[41]))
	bH = mF
b9:
	if hA <= bH {
		goto ca
	}
	li = 0
	bI = *(*int64)(unsafe.Add(a, _consts[41]))
	if bI == bH {
		goto cb
	}
	hB = bI
cc:
	*(*int64)(unsafe.Add(a, _consts[41])) = hB
	if bI != bH {
		bH = bI
		goto b9
	}
ca:
	hC = *(*int64)(unsafe.Add(a, uint32(b+648)))
	if hC == 0 {
		goto cd
	}
	lj = 0
	mG = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, _consts[42])) = mG + hC
cd:
	lk = 0
	hD = *(*int64)(unsafe.Add(a, _consts[43]))
	mH = *(*int64)(unsafe.Add(a, uint32(b+664)))
	*(*int64)(unsafe.Add(a, _consts[43])) = hD + mH
	mI = *(*int64)(unsafe.Add(a, uint32(b+656)))
	hE = hD + mI
	mJ = *(*int64)(unsafe.Add(a, _consts[44]))
	bJ = mJ
ce:
	if hE <= bJ {
		goto cf
	}
	ll = 0
	bK = *(*int64)(unsafe.Add(a, _consts[44]))
	if bK == bJ {
		goto cg
	}
	hF = bK
ch:
	*(*int64)(unsafe.Add(a, _consts[44])) = hF
	if bK != bJ {
		bJ = bK
		goto ce
	}
cf:
	hG = *(*int64)(unsafe.Add(a, uint32(b+672)))
	if hG == 0 {
		goto ci
	}
	lm = 0
	mK = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, _consts[45])) = mK + hG
ci:
	ln = 0
	hH = *(*int64)(unsafe.Add(a, _consts[46]))
	mL = *(*int64)(unsafe.Add(a, uint32(b+688)))
	*(*int64)(unsafe.Add(a, _consts[46])) = hH + mL
	mM = *(*int64)(unsafe.Add(a, uint32(b+680)))
	hI = hH + mM
	mN = *(*int64)(unsafe.Add(a, _consts[47]))
	bL = mN
cj:
	if hI <= bL {
		goto ck
	}
	lo = 0
	bM = *(*int64)(unsafe.Add(a, _consts[47]))
	if bM == bL {
		goto cl
	}
	hJ = bM
cm:
	*(*int64)(unsafe.Add(a, _consts[47])) = hJ
	if bM != bL {
		bL = bM
		goto cj
	}
ck:
	hK = *(*int64)(unsafe.Add(a, uint32(b+696)))
	if hK == 0 {
		goto cn
	}
	lp = 0
	mO = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, _consts[48])) = mO + hK
cn:
	lq = 0
	hL = *(*int64)(unsafe.Add(a, _consts[49]))
	mP = *(*int64)(unsafe.Add(a, uint32(b+712)))
	*(*int64)(unsafe.Add(a, _consts[49])) = hL + mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b+704)))
	hM = hL + mQ
	mR = *(*int64)(unsafe.Add(a, _consts[50]))
	bN = mR
co:
	if hM <= bN {
		goto cp
	}
	lr = 0
	bO = *(*int64)(unsafe.Add(a, _consts[50]))
	if bO == bN {
		goto cq
	}
	hN = bO
cr:
	*(*int64)(unsafe.Add(a, _consts[50])) = hN
	if bO != bN {
		bN = bO
		goto co
	}
cp:
	hO = *(*int64)(unsafe.Add(a, uint32(b+720)))
	if hO == 0 {
		goto cs
	}
	ls = 0
	mS = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, _consts[51])) = mS + hO
cs:
	hP = *(*int64)(unsafe.Add(a, uint32(b+728)))
	if hP == 0 {
		goto ct
	}
	lt = 0
	mT = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, _consts[52])) = mT + hP
ct:
	hQ = *(*int64)(unsafe.Add(a, uint32(b+736)))
	if hQ == 0 {
		goto cu
	}
	lu = 0
	mU = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, _consts[53])) = mU + hQ
cu:
	hR = *(*int64)(unsafe.Add(a, uint32(b+744)))
	if hR == 0 {
		goto cv
	}
	lv = 0
	mV = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, _consts[54])) = mV + hR
cv:
	hS = *(*int64)(unsafe.Add(a, uint32(b+752)))
	if hS == 0 {
		goto cw
	}
	lw = 0
	mW = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[55])) = mW + hS
cw:
	hT = *(*int64)(unsafe.Add(a, uint32(b+760)))
	if hT == 0 {
		goto cx
	}
	lx = 0
	mX = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[56])) = mX + hT
cx:
	hU = *(*int64)(unsafe.Add(a, uint32(b+768)))
	if hU == 0 {
		goto cy
	}
	ly = 0
	mY = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, _consts[57])) = mY + hU
cy:
	hV = *(*int64)(unsafe.Add(a, uint32(b+776)))
	if hV == 0 {
		goto cz
	}
	lz = 0
	mZ = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, _consts[58])) = mZ + hV
cz:
	hW = *(*int64)(unsafe.Add(a, uint32(b+784)))
	if hW == 0 {
		goto cA
	}
	lA = 0
	m0 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, _consts[59])) = m0 + hW
cA:
	hX = *(*int64)(unsafe.Add(a, uint32(b+792)))
	if hX == 0 {
		goto cB
	}
	lB = 0
	m1 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, _consts[60])) = m1 + hX
cB:
	hY = *(*int64)(unsafe.Add(a, uint32(b+800)))
	if hY == 0 {
		goto cC
	}
	lC = 0
	m2 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, _consts[61])) = m2 + hY
cC:
	hZ = *(*int64)(unsafe.Add(a, uint32(b+808)))
	if hZ == 0 {
		goto cD
	}
	lD = 0
	m3 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, _consts[62])) = m3 + hZ
cD:
	h0 = *(*int64)(unsafe.Add(a, uint32(b+816)))
	if h0 == 0 {
		goto cE
	}
	lE = 0
	m4 = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, _consts[63])) = m4 + h0
cE:
	h1 = *(*int64)(unsafe.Add(a, uint32(b+824)))
	if h1 == 0 {
		goto cF
	}
	lF = 0
	m5 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, _consts[64])) = m5 + h1
cF:
	h2 = *(*int64)(unsafe.Add(a, uint32(b+832)))
	if h2 == 0 {
		goto cG
	}
	lG = 0
	m6 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, _consts[65])) = m6 + h2
cG:
	lH = 0
	h3 = *(*int64)(unsafe.Add(a, _consts[66]))
	m7 = *(*int64)(unsafe.Add(a, uint32(b+848)))
	*(*int64)(unsafe.Add(a, _consts[66])) = h3 + m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b+840)))
	h4 = h3 + m8
	m9 = *(*int64)(unsafe.Add(a, _consts[67]))
	bP = m9
cH:
	if h4 <= bP {
		goto cI
	}
	lI = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[67]))
	if bQ == bP {
		goto cJ
	}
	h5 = bQ
cK:
	*(*int64)(unsafe.Add(a, _consts[67])) = h5
	if bQ != bP {
		bP = bQ
		goto cH
	}
cI:
	h6 = *(*int64)(unsafe.Add(a, uint32(b+856)))
	if h6 == 0 {
		goto cL
	}
	lJ = 0
	na = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, _consts[68])) = na + h6
cL:
	lK = 0
	h7 = *(*int64)(unsafe.Add(a, _consts[69]))
	nb = *(*int64)(unsafe.Add(a, uint32(b+872)))
	*(*int64)(unsafe.Add(a, _consts[69])) = h7 + nb
	nc = *(*int64)(unsafe.Add(a, uint32(b+864)))
	h8 = h7 + nc
	nd = *(*int64)(unsafe.Add(a, _consts[70]))
	bR = nd
cM:
	if h8 <= bR {
		goto cN
	}
	lL = 0
	bS = *(*int64)(unsafe.Add(a, _consts[70]))
	if bS == bR {
		goto cO
	}
	h9 = bS
cP:
	*(*int64)(unsafe.Add(a, _consts[70])) = h9
	if bS != bR {
		bR = bS
		goto cM
	}
cN:
	ia = *(*int64)(unsafe.Add(a, uint32(b+880)))
	if ia == 0 {
		goto cQ
	}
	lM = 0
	ne = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, _consts[71])) = ne + ia
cQ:
	lN = 0
	ib = *(*int64)(unsafe.Add(a, _consts[72]))
	nf = *(*int64)(unsafe.Add(a, uint32(b+896)))
	*(*int64)(unsafe.Add(a, _consts[72])) = ib + nf
	ng = *(*int64)(unsafe.Add(a, uint32(b+888)))
	ic = ib + ng
	nh = *(*int64)(unsafe.Add(a, _consts[73]))
	bT = nh
cR:
	if ic <= bT {
		goto cS
	}
	lO = 0
	bU = *(*int64)(unsafe.Add(a, _consts[73]))
	if bU == bT {
		goto cT
	}
	id = bU
cU:
	*(*int64)(unsafe.Add(a, _consts[73])) = id
	if bU != bT {
		bT = bU
		goto cR
	}
cS:
	ie = *(*int64)(unsafe.Add(a, uint32(b+904)))
	if ie == 0 {
		goto cV
	}
	lP = 0
	ni = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, _consts[74])) = ni + ie
cV:
	lQ = 0
	ig = *(*int64)(unsafe.Add(a, _consts[75]))
	nj = *(*int64)(unsafe.Add(a, uint32(b+920)))
	*(*int64)(unsafe.Add(a, _consts[75])) = ig + nj
	nk = *(*int64)(unsafe.Add(a, uint32(b+912)))
	ih = ig + nk
	nl = *(*int64)(unsafe.Add(a, _consts[76]))
	bV = nl
cW:
	if ih <= bV {
		goto cX
	}
	lR = 0
	bW = *(*int64)(unsafe.Add(a, _consts[76]))
	if bW == bV {
		goto cY
	}
	ii = bW
cZ:
	*(*int64)(unsafe.Add(a, _consts[76])) = ii
	if bW != bV {
		bV = bW
		goto cW
	}
cX:
	ij = *(*int64)(unsafe.Add(a, uint32(b+928)))
	if ij == 0 {
		goto c0
	}
	lS = 0
	nm = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, _consts[77])) = nm + ij
c0:
	ik = *(*int64)(unsafe.Add(a, uint32(b+936)))
	if ik == 0 {
		goto c1
	}
	lT = 0
	nn = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, _consts[78])) = nn + ik
c1:
	il = *(*int64)(unsafe.Add(a, uint32(b+944)))
	if il == 0 {
		goto c2
	}
	lU = 0
	no = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, _consts[79])) = no + il
c2:
	im = *(*int64)(unsafe.Add(a, uint32(b+952)))
	if im == 0 {
		goto c3
	}
	lV = 0
	np = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, _consts[80])) = np + im
c3:
	dR = 0
c4:
	G = dR * 24
	dS = b + 2864 + G
	in = *(*int64)(unsafe.Add(a, uint32(dS)))
	if in == 0 {
		goto c5
	}
	nq = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[81]))) = nq + in
c5:
	io = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[82])))
	nr = *(*int64)(unsafe.Add(a, uint32(dS+16)))
	*(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[82]))) = io + nr
	ns = *(*int64)(unsafe.Add(a, uint32(dS+8)))
	ip = io + ns
	nt = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[83])))
	bX = nt
c6:
	if ip <= bX {
		goto c7
	}
	bY = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[83])))
	if bY == bX {
		goto c8
	}
	iq = bY
c9:
	*(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[83]))) = iq
	if bY != bX {
		bX = bY
		goto c6
	}
c7:
	g6 = dR + 1
	if g6 != 74 {
		dR = g6
		goto c4
	}
	base.MemoryFill(m, g5, int32(0), int32(4160))
i:
	m.G0 = I + 32
	return
w:
	cW = l0 + 4
	e1 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if e1 == 0 {
		goto I
	}
	a6 = e1
da:
	y = *(*int32)(unsafe.Add(a, uint32(cW)))
	jj = base.B2i32(y == a6)
	if y == a6 {
		goto db
	}
	e2 = y
dc:
	*(*int32)(unsafe.Add(a, uint32(cW))) = e2
	if y == a6 {
		goto dd
	}
	if y != 0 {
		a6 = y
		goto da
	}
dd:
	if y == 0 {
		goto I
	}
	cX = l0 + 4
	z = y
de:
	e3 = *(*int32)(unsafe.Add(a, uint32(z)))
	e4 = (z + -1) & -4194304
	e5 = e4 + int32(uint32(z-e4)>>15)*60
	jk = *(*int32)(unsafe.Add(a, uint32(e5+128)))
	a7 = e5 - jk
	a8 = a7 + 124
	cY = 0
	jl = Fn2435(m, a8, cY, cY)
	a = m.M
	if jl == cY {
		goto df
	}
	Fn2436(m, a8, 0)
	a = m.M
	e6 = a7 + 144
	jm = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(z))) = jm
	*(*int32)(unsafe.Add(a, uint32(e6))) = z
	e7 = a7 + 148
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(e7))))
	e8 = jn + -1
	*(*uint16)(unsafe.Add(a, uint32(e7))) = uint16(e8)
	if e8&65535 != 0 {
		goto dg
	}
	Fn2432(m, a8)
	a = m.M
q:
	if e3 != 0 {
		z = e3
		goto de
	}
I:
	J = eZ
	cZ = e0
	c0 = 0
	goto z
u:
	d4 = 1
	d5 = base.B2i32(l1 == d4)
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d7 = base.B2i32(d6 == 19624704)
	if l1 != d4 {
		Z = d5
		aa = d7
		goto v
	}
	if d6 != 19624704 {
		Z = d5
		aa = d7
		goto v
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	iA = *(*int32)(unsafe.Add(a, uint32(bZ+12)))
	if iA != l0 {
		goto J
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+192))))
	if iB != 0 {
		goto J
	}
	b0 = 0
	iC = m.G0
	g = iC - 32
	m.G0 = g
	iD = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(iD)
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ+472)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b1
	d8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aD = *(*int32)(unsafe.Add(a, uint32(b1+4)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b0
	aE = *(*int32)(unsafe.Add(a, _consts[84]))
	if l0 == b0 {
		goto dh
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b2 == 0 {
		goto di
	}
	if b2 < 1 {
		goto dj
	}
	b3 = b2 + -1
dk:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b3
	b6 = b3 + 1
	b7 = 0
K:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b6
	eg = Fn2449(m, g+8)
	a = m.M
	if eg == 0 {
		goto dl
	}
	eh = eg
dm:
	ei = 0
	iH = Fn2520(m, eh, l0, ei, ei, bZ+20)
	a = m.M
	ej = Fn2449(m, g+8)
	a = m.M
	if ej != 0 {
		eh = ej
		goto dm
	}
dl:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+29)))
	if iI != 1 {
		goto dn
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(iJ+12))) = 0
dn:
	m.G0 = g + 32
J:
	eZ = 1
	e0 = 1
	goto w
k:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ef
	b6 = ef
	b7 = aD
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b5
	b6 = b5 + aE
	b7 = aD
	goto K
di:
	if uint32(d8) <= uint32(aD) {
		goto k
	}
	if aE == 0 {
		goto k
	}
	aF = l0 + 156
	iE = *(*int32)(unsafe.Add(a, uint32(aF)))
	b4 = iE
do:
	if 0 < b4 {
		ea = b4
		goto dp
	}
	Fn2448(m, l0+28)
	a = m.M
	d9 = 16
	*(*int32)(unsafe.Add(a, uint32(aF))) = d9
	ea = d9
dp:
	eb = l0 + 92 + (16-ea)<<2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed
	iF = *(*int32)(unsafe.Add(a, uint32(aF)))
	ee = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ee
	if ec == ed {
		b4 = ee
		goto do
	}
	iG = base.I32_rem_u_s(ec, aE)
	b5 = iG
	goto L
dh:
	if uint32(d8) <= uint32(aD) {
		goto k
	}
	if aE != 0 {
		b5 = b0
		goto L
	}
	goto k
dj:
	b3 = 132
	goto dk
dq:
	e = cp
	goto a
X:
	cp = 1
	if n == ca {
		e = cp
		goto a
	}
	if ab|base.B2i32(ca != 3) == 0 {
		e = cp
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b9)))
	if cq == aG {
		goto dr
	}
	er = cq
ds:
	*(*int32)(unsafe.Add(a, uint32(b9))) = er
	if cq != aG {
		goto W
	}
	goto dq
Z:
	cn = 1
	if n == cc {
		e = cn
		goto a
	}
	if ab|base.B2i32(cc != 3) == 0 {
		e = cn
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(cb)))
	iS = base.B2i32(co == aH)
	if co == aH {
		goto dt
	}
	eq = co
du:
	*(*int32)(unsafe.Add(a, uint32(cb))) = eq
	if iS == 0 {
		goto Y
	}
	e = cn
	goto a
ab:
	cl = 1
	if n == ce {
		e = cl
		goto a
	}
	if ab|base.B2i32(ce != 3) == 0 {
		e = cl
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cd)))
	iR = base.B2i32(cm == aI)
	if cm == aI {
		goto dv
	}
	ep = cm
dw:
	*(*int32)(unsafe.Add(a, uint32(cd))) = ep
	if iR == 0 {
		goto aa
	}
	e = cl
	goto a
ad:
	cj = 1
	if n == cg {
		e = cj
		goto a
	}
	if ab|base.B2i32(cg != 3) == 0 {
		e = cj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cf)))
	iQ = base.B2i32(ck == aJ)
	if ck == aJ {
		goto dx
	}
	eo = ck
dy:
	*(*int32)(unsafe.Add(a, uint32(cf))) = eo
	if iQ == 0 {
		goto ac
	}
	e = cj
	goto a
af:
	en = aK&-4 | n
	goto ag
dx:
	eo = aJ&-4 | n
	goto dy
dv:
	ep = aI&-4 | n
	goto dw
dt:
	eq = aH&-4 | n
	goto du
dr:
	er = aG&-4 | n
	goto ds
aj:
	cs = 0
	iT = m.G0
	eu = 16
	ac = iT - eu
	m.G0 = ac
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ac))) = base.I64_extend_i32_u(cs)
	iU = Fn9178(m, 19551288, cs, ac, cs)
	a = m.M
	m.G0 = ac + eu
	goto x
ak:
	*(*int32)(unsafe.Add(a, _consts[85])) = et
	goto x
al:
	ev = es
	goto am
dz:
	f = cJ
	goto b
ao:
	cJ = 1
	if o == cu {
		f = cJ
		goto b
	}
	if ad|base.B2i32(cu != 3) == 0 {
		f = cJ
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ct)))
	if cK == aN {
		goto dA
	}
	eB = cK
dB:
	*(*int32)(unsafe.Add(a, uint32(ct))) = eB
	if cK != aN {
		goto an
	}
	goto dz
aq:
	cH = 1
	if o == cw {
		f = cH
		goto b
	}
	if ad|base.B2i32(cw != 3) == 0 {
		f = cH
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(cv)))
	i2 = base.B2i32(cI == aO)
	if cI == aO {
		goto dC
	}
	eA = cI
dD:
	*(*int32)(unsafe.Add(a, uint32(cv))) = eA
	if i2 == 0 {
		goto ap
	}
	f = cH
	goto b
as:
	cF = 1
	if o == cy {
		f = cF
		goto b
	}
	if ad|base.B2i32(cy != 3) == 0 {
		f = cF
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(cx)))
	i1 = base.B2i32(cG == aP)
	if cG == aP {
		goto dE
	}
	ez = cG
dF:
	*(*int32)(unsafe.Add(a, uint32(cx))) = ez
	if i1 == 0 {
		goto ar
	}
	f = cF
	goto b
au:
	cD = 1
	if o == cA {
		f = cD
		goto b
	}
	if ad|base.B2i32(cA != 3) == 0 {
		f = cD
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cz)))
	i0 = base.B2i32(cE == aQ)
	if cE == aQ {
		goto dG
	}
	ey = cE
dH:
	*(*int32)(unsafe.Add(a, uint32(cz))) = ey
	if i0 == 0 {
		goto at
	}
	f = cD
	goto b
aw:
	ex = aR&-4 | o
	goto ax
dG:
	ey = aQ&-4 | o
	goto dH
dE:
	ez = aP&-4 | o
	goto dF
dC:
	eA = aO&-4 | o
	goto dD
dA:
	eB = aN&-4 | o
	goto dB
az:
	eE = 0
	goto aA
aD:
	i9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	aY = i9
dI:
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if aZ == aY {
		goto dJ
	}
	eL = aZ
dK:
	*(*int32)(unsafe.Add(a, uint32(cN))) = eL
	if aZ != aY {
		aY = aZ
		goto dI
	}
	ae = 0
	goto n
aE:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(aW+138))))
	if i8&1 == 0 {
		ae = aV
		goto n
	}
	Fn2433(m, aX)
	a = m.M
	ae = aV
	goto n
dJ:
	eL = v
	goto dK
aG:
	cR = 0
	ja = m.G0
	eO = 16
	af = ja - eO
	m.G0 = af
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(cR)
	jb = Fn9178(m, 19551288, cR, af, cR)
	a = m.M
	m.G0 = af + eO
	goto A
aH:
	*(*int32)(unsafe.Add(a, _consts[85])) = eN
	goto A
aI:
	eP = eM
	goto aJ
aL:
	eR = 0
	goto aM
aP:
	ji = *(*int32)(unsafe.Add(a, uint32(cT)))
	a4 = ji
dL:
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if a5 == a4 {
		goto dM
	}
	eY = a5
dN:
	*(*int32)(unsafe.Add(a, uint32(cT))) = eY
	if a5 != a4 {
		a4 = a5
		goto dL
	}
	ag = 0
	goto o
aQ:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(a2+138))))
	if jh&1 == 0 {
		ag = a1
		goto o
	}
	Fn2433(m, a3)
	a = m.M
	ag = a1
	goto o
dM:
	eY = x
	goto dN
db:
	e2 = 0
	goto dc
df:
	jp = *(*int32)(unsafe.Add(a, uint32(cX)))
	a9 = jp
dO:
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(cX)))
	if ba == a9 {
		goto dP
	}
	e9 = ba
dQ:
	*(*int32)(unsafe.Add(a, uint32(cX))) = e9
	if ba != a9 {
		a9 = ba
		goto dO
	}
	goto q
dg:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(a7+138))))
	if jo&1 == 0 {
		goto q
	}
	Fn2433(m, a8)
	a = m.M
	goto q
dP:
	e9 = z
	goto dQ
aR:
	bb = c1*12 + l0 + 712
	K = c1
	s = 74
	t = 0
dR:
	A = *(*int32)(unsafe.Add(a, uint32(bb)))
	if A == 0 {
		B = s
		C = t
		goto d
	}
	c3 = A + 15
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if uint32(c4) < 2 {
		B = s
		C = t
		goto d
	}
	js = int32(*(*uint16)(unsafe.Add(a, uint32(A+24))))
	if js != 0 {
		goto dS
	}
	fb = c4 + -2
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(fb)
	if l1 != 0 {
		goto dT
	}
	if 1 < uint32(fb&255) {
		goto dU
	}
dT:
	fc = A + 14
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	ju = jt & 253
	*(*uint8)(unsafe.Add(a, uint32(fc))) = uint8(ju)
	fd = A + 44
	jv = *(*int32)(unsafe.Add(a, uint32(fd)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	Fn2485(m, bb, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	c5 = jw + 20
	jx = Fn2486(m, A, c5)
	a = m.M
	ah = (A + -1) & -4194304
	fe = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	if fe != 0 {
		goto dV
	}
	Fn2487(m, ah, c5)
	a = m.M
	B = s
	C = t
d:
	fh = K + 1
	jA = *(*int32)(unsafe.Add(a, uint32(c2)))
	if uint32(fh) <= uint32(jA) {
		bb = bb + 12
		K = fh
		s = B
		t = C
		goto dR
	}
	fi = B
	fj = C
	goto aS
dS:
	jz = c4 & 1
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(jz)
	B = s
	C = t
	goto d
dU:
	if uint32(t) < uint32(K) {
		goto dW
	}
	ff = t
dX:
	if uint32(K) < uint32(s) {
		goto dY
	}
	fg = s
dZ:
	B = fg
	C = ff
	goto d
dV:
	jy = *(*int32)(unsafe.Add(a, uint32(ah+80)))
	if fe == jy {
		Fn2488(m, ah, c5)
		a = m.M
		B = s
		C = t
		goto d
	}
	Fn2489(m, ah, 0)
	a = m.M
	B = s
	C = t
	goto d
dW:
	ff = K
	goto dX
dY:
	fg = K
	goto dZ
aT:
	c6 = 75
	goto aU
aV:
	dv = 0
d0:
	S = fk + dv*12
	gm = *(*int32)(unsafe.Add(a, uint32(S)))
	if gm == 0 {
		goto l
	}
	d = gm
r:
	T = *(*int32)(unsafe.Add(a, uint32(d+48)))
	kj = base.B2i32(l1 != 0)
	if l1 != 0 {
		goto d1
	}
	kk = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if uint32(kk) < 4 {
		goto m
	}
d1:
	dw = d + 40
	kl = *(*int32)(unsafe.Add(a, uint32(dw)))
	av = kl
d2:
	bh = *(*int32)(unsafe.Add(a, uint32(dw)))
	if bh == av {
		goto d3
	}
	gn = bh
d4:
	*(*int32)(unsafe.Add(a, uint32(dw))) = gn
	if bh != av {
		av = bh
		goto d2
	}
	aw = av & -4
	if aw == 0 {
		goto m
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(d+10))))
	gp = 1
	gq = *(*int32)(unsafe.Add(a, uint32(aw)))
	if gq != 0 {
		goto d5
	}
	U = gp
	bj = aw
s:
	if uint32(U) <= uint32(dx) {
		goto d6
	}
	Fn2427(m, 21, 17037722, 0)
	a = m.M
m:
	dB = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if dB == 0 {
		goto M
	}
	gt = d + 16
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if gu == 0 {
		gw = dB
		goto d7
	}
	if kj == 0 {
		goto M
	}
	dC = dB
d8:
	gv = *(*int32)(unsafe.Add(a, uint32(dC)))
	if gv != 0 {
		dC = gv
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = gu
	kq = *(*int32)(unsafe.Add(a, uint32(d+20)))
	gw = kq
d7:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(gt))) = gw
	gx = d + 15
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	ks = kr & 254
	*(*uint8)(unsafe.Add(a, uint32(gx))) = uint8(ks)
M:
	V = (d + -1) & -4194304
	Fn2489(m, V, 1)
	a = m.M
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(d+24))))
	if kt != 0 {
		goto N
	}
	gy = d + 14
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(gy))))
	kv = ku & 253
	*(*uint8)(unsafe.Add(a, uint32(gy))) = uint8(kv)
	gz = d + 44
	W = *(*int32)(unsafe.Add(a, uint32(gz)))
	kw = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(d+48)))
	dD = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if dD == 0 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dD+48))) = X
d9:
	if X == 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(X+52))) = dD
ea:
	gA = S + 4
	kx = *(*int32)(unsafe.Add(a, uint32(gA)))
	if d != kx {
		goto eb
	}
	ky = *(*int32)(unsafe.Add(a, uint32(d+52)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = ky
eb:
	kz = *(*int32)(unsafe.Add(a, uint32(S)))
	if d != kz {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = X
	ax = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if 512 < uint32(ax) {
		goto g
	}
	gB = ax + 3
	kA = *(*int32)(unsafe.Add(a, uint32(W+gB&-4+196)))
	if X != 0 {
		goto ec
	}
	l = 17089152
ed:
	if kA == l {
		goto g
	}
	F = int32(uint32(gB) >> 2)
	if uint32(ax) < 5 {
		aA = 0
		goto ee
	}
	if 16 < uint32(ax) {
		goto ef
	}
	gF = (F + 1) & 14
eg:
	bk = S + -12
eh:
	kB = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	ay = kB + 3
	az = int32(uint32(ay) >> 2)
	if 19 < uint32(ay) {
		goto ei
	}
	gG = 1
	if 7 < uint32(ay) {
		goto ej
	}
	gH = gG
ek:
	dE = gH
O:
	if uint32(bk) <= uint32(W+712) {
		goto el
	}
	if gF == dE {
		bk = bk + -12
		goto eh
	}
el:
	if uint32(az) < uint32(F) {
		goto em
	}
	dF = F
en:
	if uint32(F) < uint32(dF) {
		goto g
	}
	aA = dF
ee:
	gL = F - aA
	dG = (gL + 1) & 7
	if dG == 0 {
		dI = aA
		goto eo
	}
	gM = dG
	dH = aA<<2 + W + 196
ep:
	*(*int32)(unsafe.Add(a, uint32(dH))) = l
	gN = gM + -1
	if gN != 0 {
		gM = gN
		dH = dH + 4
		goto ep
	}
	dI = aA + dG
eo:
	if uint32(gL) < 7 {
		goto g
	}
	gO = F - dI + 1
	r = W + dI<<2
eq:
	*(*int32)(unsafe.Add(a, uint32(r+224))) = l
	*(*int32)(unsafe.Add(a, uint32(r+220))) = l
	*(*int32)(unsafe.Add(a, uint32(r+216))) = l
	*(*int32)(unsafe.Add(a, uint32(r+212))) = l
	*(*int32)(unsafe.Add(a, uint32(r+208))) = l
	*(*int32)(unsafe.Add(a, uint32(r+204))) = l
	*(*int32)(unsafe.Add(a, uint32(r+200))) = l
	*(*int32)(unsafe.Add(a, uint32(r+196))) = l
	gP = gO + -8
	if gP != 0 {
		gO = gP
		r = r + 32
		goto eq
	}
g:
	gQ = W + 164
	kC = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = kC + -1
	*(*int64)(unsafe.Add(a, uint32(d+48))) = 0
	dJ = d + 14
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if gR&1 == 0 {
		gT = gR
		goto er
	}
	kD = *(*int32)(unsafe.Add(a, uint32(d+44)))
	gS = kD + 176
	kE = *(*int32)(unsafe.Add(a, uint32(gS)))
	kF = *(*int32)(unsafe.Add(a, uint32(d+32)))
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(d+12))))
	*(*int32)(unsafe.Add(a, uint32(gS))) = kE - kF*kG
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	gT = kH
er:
	kI = gT & 254
	*(*uint8)(unsafe.Add(a, uint32(dJ))) = uint8(kI)
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(gz))) = gU
	dK = kw + 20
	kJ = Fn2486(m, d, dK)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if gV == gU {
		goto es
	}
	kK = *(*int32)(unsafe.Add(a, uint32(V+80)))
	if gV == kK {
		goto et
	}
	gW = 0
	Fn2489(m, V, gW)
	a = m.M
	if T == gW {
		goto l
	}
	d = T
	goto r
a1:
	fn = ai & 3
	goto a2
a3:
	if c9 == 0 {
		L = fo
		be = aj
		goto p
	}
	bd = fp
	da = 1
eu:
	db = da + 1
	fq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if fq == 0 {
		L = db
		be = bd
		goto p
	}
	if uint32(da) < uint32(c9) {
		bd = fq
		da = db
		goto eu
	}
	L = db
	be = bd
	goto p
a4:
	dc = c + 24
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(dc))))
	if !(uint32(L) <= uint32(jF)) {
		Fn2427(m, 21, 17032978, 0)
		a = m.M
		goto j
	}
	fr = c + 20
	jG = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(be))) = jG
	*(*int32)(unsafe.Add(a, uint32(fr))) = aj
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(dc))))
	jI = jH - L
	*(*uint16)(unsafe.Add(a, uint32(dc))) = uint16(jI)
	goto j
a7:
	if c0 == 0 {
		goto f
	}
	fU = c + 44
	P = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+48)))
	dn = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if dn == 0 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(dn+48))) = Q
ev:
	if Q == 0 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(Q+52))) = dn
ew:
	fW = i + 4
	j4 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if c != j4 {
		goto ex
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(c+52)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = j5
ex:
	j6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if c != j6 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if 512 < uint32(ap) {
		goto h
	}
	fX = ap + 3
	j7 = *(*int32)(unsafe.Add(a, uint32(P+fX&-4+196)))
	if Q != 0 {
		goto ey
	}
	k = 17089152
ez:
	if j7 == k {
		goto h
	}
	E = int32(uint32(fX) >> 2)
	if uint32(ap) < 5 {
		as = 0
		goto eA
	}
	if 16 < uint32(ap) {
		goto eB
	}
	f1 = (E + 1) & 14
eC:
	bg = i + -12
eD:
	j8 = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	aq = j8 + 3
	ar = int32(uint32(aq) >> 2)
	if 19 < uint32(aq) {
		goto eE
	}
	f2 = 1
	if 7 < uint32(aq) {
		goto eF
	}
	f3 = f2
eG:
	do = f3
P:
	if uint32(bg) <= uint32(P+712) {
		goto eH
	}
	if f1 == do {
		bg = bg + -12
		goto eD
	}
eH:
	if uint32(ar) < uint32(E) {
		goto eI
	}
	dp = E
eJ:
	if uint32(E) < uint32(dp) {
		goto h
	}
	as = dp
eA:
	f7 = E - as
	dq = (f7 + 1) & 7
	if dq == 0 {
		ds = as
		goto eK
	}
	f8 = dq
	dr = as<<2 + P + 196
eL:
	*(*int32)(unsafe.Add(a, uint32(dr))) = k
	f9 = f8 + -1
	if f9 != 0 {
		f8 = f9
		dr = dr + 4
		goto eL
	}
	ds = as + dq
eK:
	if uint32(f7) < 7 {
		goto h
	}
	ga = E - ds + 1
	q = P + ds<<2
eM:
	*(*int32)(unsafe.Add(a, uint32(q+224))) = k
	*(*int32)(unsafe.Add(a, uint32(q+220))) = k
	*(*int32)(unsafe.Add(a, uint32(q+216))) = k
	*(*int32)(unsafe.Add(a, uint32(q+212))) = k
	*(*int32)(unsafe.Add(a, uint32(q+208))) = k
	*(*int32)(unsafe.Add(a, uint32(q+204))) = k
	*(*int32)(unsafe.Add(a, uint32(q+200))) = k
	*(*int32)(unsafe.Add(a, uint32(q+196))) = k
	gb = ga + -8
	if gb != 0 {
		ga = gb
		q = q + 32
		goto eM
	}
h:
	gc = P + 164
	j9 = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = j9 + -1
	*(*int64)(unsafe.Add(a, uint32(c+48))) = 0
	dt = c + 14
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if gd&1 == 0 {
		gf = gd
		goto eN
	}
	ka = *(*int32)(unsafe.Add(a, uint32(c+44)))
	ge = ka + 176
	kb = *(*int32)(unsafe.Add(a, uint32(ge)))
	kc = *(*int32)(unsafe.Add(a, uint32(c+32)))
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(c+12))))
	*(*int32)(unsafe.Add(a, uint32(ge))) = kb - kc*kd
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	gf = ke
eN:
	kf = gf & 254
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(kf)
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	at = (c + -1) & -4194304
	kg = *(*int32)(unsafe.Add(a, uint32(at)+80))
	gg = kg + 1
	*(*int32)(unsafe.Add(a, uint32(at)+80)) = gg
	au = *(*int32)(unsafe.Add(a, uint32(fV+476)))
	R = au + 120
	if uint32(R) < 19620544 {
		goto Q
	}
	if 19624704 <= uint32(R) {
		goto Q
	}
	gh = au + 136
	lY = *(*int64)(unsafe.Add(a, uint32(gh)))
	dT = lY + 1
	*(*int64)(unsafe.Add(a, uint32(gh))) = dT
	du = au + 128
	lZ = *(*int64)(unsafe.Add(a, uint32(du)))
	bn = lZ
eO:
	if dT <= bn {
		goto eP
	}
	bo = *(*int64)(unsafe.Add(a, uint32(du)))
	if bo == bn {
		goto eQ
	}
	g7 = bo
eR:
	*(*int64)(unsafe.Add(a, uint32(du))) = g7
	if bo != bn {
		bn = bo
		goto eO
	}
eP:
	l2 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(R))) = l2 + 1
	kh = *(*int32)(unsafe.Add(a, uint32(at+80)))
	gk = kh
eS:
	ki = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if ki != gk {
		goto f
	}
	Fn2488(m, at, fV+20)
	a = m.M
	goto f
bb:
	j = O
	goto bc
be:
	if uint32(ak) < 65 {
		goto eT
	}
	fB = D
eU:
	fC = fB + -1
	fD = base.I32_clz(fC)
	fE = int32(uint32(fC)>>(uint(29-fD)%32))&3 - fD<<2 + 121
	goto bf
eT:
	fB = (D + 3) & 60
	goto eU
bh:
	if uint32(al) <= 32771 {
		goto eV
	}
	dg = 73
	goto E
bi:
	fG = (am + fF) & 14
	goto bj
eV:
	if uint32(al) < 68 {
		goto eW
	}
	fH = am
eX:
	fI = fH + -1
	fJ = base.I32_clz(fI)
	dg = int32(uint32(fI)>>(uint(29-fJ)%32))&3 - fJ<<2 + 121
	goto E
eW:
	fH = (am + 3) & 60
	goto eX
bl:
	dh = am + 1
	goto bm
br:
	j3 = *(*int32)(unsafe.Add(a, uint32(ao+80)))
	if fT == j3 {
		Fn2488(m, ao, dm)
		a = m.M
		goto f
	}
	Fn2489(m, ao, 0)
	a = m.M
	goto f
ey:
	k = Q
	goto ez
eB:
	if uint32(ap) < 65 {
		goto eY
	}
	fY = E
eZ:
	fZ = fY + -1
	f0 = base.I32_clz(fZ)
	f1 = int32(uint32(fZ)>>(uint(29-f0)%32))&3 - f0<<2 + 121
	goto eC
eY:
	fY = (E + 3) & 60
	goto eZ
eE:
	if uint32(aq) <= 32771 {
		goto e0
	}
	do = 73
	goto P
eF:
	f3 = (ar + f2) & 14
	goto eG
e0:
	if uint32(aq) < 68 {
		goto e1
	}
	f4 = ar
e2:
	f5 = f4 + -1
	f6 = base.I32_clz(f5)
	do = int32(uint32(f5)>>(uint(29-f6)%32))&3 - f6<<2 + 121
	goto P
e1:
	f4 = (ar + 3) & 60
	goto e2
eI:
	dp = ar + 1
	goto eJ
Q:
	gi = au + 136
	l3 = *(*int64)(unsafe.Add(a, uint32(gi)))
	dU = l3 + 1
	*(*int64)(unsafe.Add(a, uint32(gi))) = dU
	gj = au + 128
	l4 = *(*int64)(unsafe.Add(a, uint32(gj)))
	if dU <= l4 {
		goto e3
	}
	*(*int64)(unsafe.Add(a, uint32(gj))) = dU
e3:
	l5 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(R))) = l5 + 1
	gk = gg
	goto eS
eQ:
	g7 = dT
	goto eR
l:
	gX = dv + 1
	if gX != c6 {
		dv = gX
		goto d0
	}
	goto C
d3:
	gn = av & 3
	goto d4
d5:
	if dx == 0 {
		U = gp
		bj = aw
		goto s
	}
	bi = gq
	dy = 1
e4:
	dz = dy + 1
	gr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if gr == 0 {
		U = dz
		bj = bi
		goto s
	}
	if uint32(dy) < uint32(dx) {
		bi = gr
		dy = dz
		goto e4
	}
	U = dz
	bj = bi
	goto s
d6:
	dA = d + 24
	km = int32(*(*uint16)(unsafe.Add(a, uint32(dA))))
	if !(uint32(U) <= uint32(km)) {
		Fn2427(m, 21, 17032978, 0)
		a = m.M
		goto m
	}
	gs = d + 20
	kn = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = kn
	*(*int32)(unsafe.Add(a, uint32(gs))) = aw
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(dA))))
	kp = ko - U
	*(*uint16)(unsafe.Add(a, uint32(dA))) = uint16(kp)
	goto m
N:
	if T != 0 {
		d = T
		goto r
	}
	goto l
ec:
	l = X
	goto ed
ef:
	if uint32(ax) < 65 {
		goto e5
	}
	gC = F
e6:
	gD = gC + -1
	gE = base.I32_clz(gD)
	gF = int32(uint32(gD)>>(uint(29-gE)%32))&3 - gE<<2 + 121
	goto eg
e5:
	gC = (F + 3) & 60
	goto e6
ei:
	if uint32(ay) <= 32771 {
		goto e7
	}
	dE = 73
	goto O
ej:
	gH = (az + gG) & 14
	goto ek
e7:
	if uint32(ay) < 68 {
		goto e8
	}
	gI = az
e9:
	gJ = gI + -1
	gK = base.I32_clz(gJ)
	dE = int32(uint32(gJ)>>(uint(29-gK)%32))&3 - gK<<2 + 121
	goto O
e8:
	gI = (az + 3) & 60
	goto e9
em:
	dF = az + 1
	goto en
es:
	Fn2487(m, V, dK)
	a = m.M
	goto N
et:
	Fn2488(m, V, dK)
	a = m.M
	if T == 0 {
		goto l
	}
	d = T
	goto r
bt:
	bl = 65536
	goto bu
bv:
	Y = (bl + 6279) & (0 - bl)
	goto G
bw:
	g1 = H - dN
	if dM != 0 {
		goto fa
	}
	g2 = g1
fb:
	bm = dN
	dO = Y - g1
	aC = g2 + Y
	goto bx
fa:
	g2 = 0
	goto fb
by:
	if bm == 0 {
		goto c
	}
	if dO == 0 {
		goto R
	}
	kV = 0
	mc = *(*int64)(unsafe.Add(a, _consts[22]))
	dX = mc - base.I64_extend_i32_u(dO)
	*(*int64)(unsafe.Add(a, _consts[22])) = dX
	md = *(*int64)(unsafe.Add(a, _consts[23]))
	bt = md
fc:
	if dX <= bt {
		goto R
	}
	kW = 0
	bu = *(*int64)(unsafe.Add(a, _consts[23]))
	if bu == bt {
		goto fd
	}
	ha = bu
fe:
	*(*int64)(unsafe.Add(a, _consts[23])) = ha
	if bu != bt {
		bt = bu
		goto fc
	}
R:
	if aC == 0 {
		goto c
	}
	kX = 0
	me = *(*int64)(unsafe.Add(a, _consts[24]))
	dY = me - base.I64_extend_i32_u(aC)
	*(*int64)(unsafe.Add(a, _consts[24])) = dY
	mf = *(*int64)(unsafe.Add(a, _consts[25]))
	bv = mf
ff:
	if dY <= bv {
		goto c
	}
	kY = 0
	bw = *(*int64)(unsafe.Add(a, _consts[25]))
	if bw == bv {
		goto fg
	}
	hb = bw
fh:
	*(*int64)(unsafe.Add(a, _consts[25])) = hb
	if bw != bv {
		bv = bw
		goto ff
	}
	goto c
bC:
	g8 = dV
	goto bD
bF:
	g9 = dW
	goto bG
fd:
	ha = dX
	goto fe
fg:
	hb = dY
	goto fh
bK:
	hf = he
	goto bL
bP:
	hj = hi
	goto bQ
bU:
	hn = hm
	goto bV
b1:
	ht = hs
	goto b2
b6:
	hx = hw
	goto b7
cb:
	hB = hA
	goto cc
cg:
	hF = hE
	goto ch
cl:
	hJ = hI
	goto cm
cq:
	hN = hM
	goto cr
cJ:
	h5 = h4
	goto cK
cO:
	h9 = h8
	goto cP
cT:
	id = ic
	goto cU
cY:
	ii = ih
	goto cZ
c8:
	iq = ip
	goto c9
}
func Fn2527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bm, b, ae, af, ag, e, u, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var o, H, f, bw, d, bx, by, I, J, K, bz, L, ah, g, ai, p int32
	var aj, v, ak, h, w, al, am, an, x, ao, ap, N, q, aq, ar, O int32
	var as, at, i, j, k, bA, y, P, r, bB, au, bC, av, bD, aw, bE int32
	var ax, ay, bF, bG, bH, Q, az, aA, R, bI, bJ, bK, aB, bL, aC, bM int32
	var aD, bN, aE, bO, aF, aG, aH, aI, S, bP, z, bQ, aJ, aK, aL, bR int32
	var bS, bT, bU, aM, s, bV, bW, bX, bY, bZ, b0, b1, b2, aN, aO, aP int32
	var aQ, A, aR, aS, T, U, V, aT, aU, W, aV, aW, aX, aY, l, X int32
	var c, B, C, Y, aZ, a0, a1, t, Z, a2, a3, a4, a5, a6, a7, n int32
	var aa, b3, b4, ab, a8, b5, a9, b6, ba, b7 int32
	var bb, bc, bd, be, b8, ac, b9, D, E, bf, ca, cb, bg, ad, cc, F int64
	var G, bh, cd, bi, bj, bk, ce, cf, cg, ch, ci, bl, cj int64
	_, _, _, _, _, _, _ = bF, bG, bI, bJ, bK, bT, bV
	bm = m.G0
	b = bm - 48
	m.G0 = b
	ae = l0 + 124
	af = 60
	ag = l1 * af
	e = ae + ag
	u = l2 << 15
	bn = base.I32_div_s(ag, af)
	bo = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if bo != -1 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bp != -1 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if bq != -1 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if br != -1 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bv == 0 {
		goto c
	}
a:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	H = l0 + bn<<15
	f = b + 8
	bw = m.G0
	d = bw - 32
	m.G0 = d
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(f))) = bb
	if uint32(u+-4194305) < 4290772992 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if bx == 1 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	I = by << 15
	if uint32(l0+I) <= uint32(H) {
		goto b
	}
	J = H - l0
	K = J & -32768
	bz = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	L = bz << 15
	if uint32(L) < uint32(K) {
		goto j
	}
	ah = L
k:
	if uint32(J) < uint32(L) {
		goto l
	}
	g = ah
m:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l0 + g
	ai = (J + (u + 32767)) & -32768
	if uint32(ai) < uint32(I) {
		goto n
	}
	p = I
o:
	aj = p - g
	if uint32(p) < uint32(aj) {
		goto p
	}
	v = aj
q:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = v
	if uint32(p) <= uint32(g) {
		goto b
	}
	ak = 15
	h = int32(uint32(v) >> (uint(ak) % 32))
	w = int32(uint32(g) >> (uint(ak) % 32))
	if uint32(h+w) < 129 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d+24))) = v
	*(*int32)(unsafe.Add(a, uint32(d+20))) = u
	*(*int32)(unsafe.Add(a, uint32(d+16))) = H
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	Fn2466(m, 17032831, d)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	if h != 128 {
		goto t
	}
	bc = -1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(f))) = bc
b:
	m.G0 = d + 32
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 0 {
		y = o
		goto d
	}
	if j != 0 {
		y = o
		goto d
	}
	if i != 0 {
		y = o
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = base.B2i32(bA == 0)
d:
	if y != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	au = r & bB
	bC = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	av = bC & i
	bD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	aw = bD & j
	bE = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	ax = bE & k
	if ax != k {
		goto e
	}
	if aw != j {
		goto e
	}
	if av != i {
		goto e
	}
	if au == r {
		goto u
	}
e:
	ay = base.I32_popcnt(aw) + base.I32_popcnt(ax) + base.I32_popcnt(av) + base.I32_popcnt(au)
	if ay == 0 {
		goto g
	}
	bF = 0
	b8 = *(*int64)(unsafe.Add(a, _consts[22]))
	ac = b8 - base.I64_extend_i32_u(ay<<15)
	*(*int64)(unsafe.Add(a, _consts[22])) = ac
	b9 = *(*int64)(unsafe.Add(a, _consts[23]))
	D = b9
v:
	if ac <= D {
		goto g
	}
	bG = 0
	E = *(*int64)(unsafe.Add(a, _consts[23]))
	if E == D {
		goto w
	}
	bf = E
x:
	*(*int64)(unsafe.Add(a, _consts[23])) = bf
	if E != D {
		D = E
		goto v
	}
g:
	bH = 0
	ca = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, _consts[52])) = ca + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Q == bH {
		goto h
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if az != 0 {
		goto y
	}
	aA = 4096
z:
	if az != 0 {
		goto A
	}
	R = -4096
B:
	if (Q+P+aA+-1)&R-R&Q < 1 {
		goto h
	}
	bI = 0
	cb = *(*int64)(unsafe.Add(a, _consts[22]))
	bg = base.I64_extend_i32_u(P)
	ad = cb + bg
	*(*int64)(unsafe.Add(a, _consts[22])) = ad
	cc = *(*int64)(unsafe.Add(a, _consts[23]))
	F = cc
C:
	if ad <= F {
		goto D
	}
	bJ = 0
	G = *(*int64)(unsafe.Add(a, _consts[23]))
	if G == F {
		goto E
	}
	bh = G
F:
	*(*int64)(unsafe.Add(a, _consts[23])) = bh
	if G != F {
		F = G
		goto C
	}
D:
	bK = 0
	cd = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, _consts[30])) = cd + bg
h:
	aB = l0 + 56
	bL = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bL | k
	aC = l0 + 60
	bM = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bM | j
	aD = l0 + 64
	bN = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bN | i
	aE = l0 + 68
	bO = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bO | r
u:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if aF&k != 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if aG&j != 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aH&i != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if aI&r == 0 {
		aN = aF
		aO = aI
		aP = aH
		aQ = aG
		goto G
	}
f:
	S = b + 32
	bP = m.G0
	z = bP - 16
	m.G0 = z
	bQ = *(*int32)(unsafe.Add(a, _consts[86]))
	aJ = Fn9195(m, bQ, 1, z+8)
	a = m.M
	if aJ == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = aJ
	aL = -1
I:
	m.G0 = z + 16
	if aL != 0 {
		goto J
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bS = base.I32_div_s(bR, int32(1000000))
	bl = cf*1000 + base.I64_extend_i32_s(bS)
K:
	bY = *(*int32)(unsafe.Add(a, _consts[87]))
	if bY != 0 {
		goto L
	}
	Fn2428(m, 19626700)
	a = m.M
L:
	cj = int64(*(*int32)(unsafe.Add(a, _consts[88])))
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = bl + cj
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aN = b2
	aO = bZ
	aP = b0
	aQ = b1
G:
	A = -1
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = aO & (r ^ A)
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = aP & (i ^ A)
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = aQ & (j ^ A)
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = aN & (k ^ A)
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	*(*int32)(unsafe.Add(a, uint32(e+32))) = u
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
	aR = l2 + -1
	aS = 63
	if uint32(aR) < uint32(aS) {
		goto M
	}
	T = aS
N:
	U = *(*int32)(unsafe.Add(a, uint32(l0+116)))
	if uint32(T+l1) < uint32(U) {
		goto O
	}
	V = U + (l1 ^ -1)
P:
	if V == 0 {
		goto i
	}
	aT = V + 1
	aU = 2
	if uint32(aU) < uint32(aT) {
		goto Q
	}
	W = aU
R:
	aV = W + -1
	aW = 3
	aX = aV & aW
	if uint32(W+-2) < uint32(aW) {
		a0 = e
		a1 = 1
		goto S
	}
	aY = 0
	l = aY
	X = aY
T:
	c = l0 + l1*60 + l
	*(*int32)(unsafe.Add(a, uint32(c+248))) = l + 120
	B = 1
	*(*int32)(unsafe.Add(a, uint32(c+216))) = B
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c+184))) = C
	*(*int32)(unsafe.Add(a, uint32(c+188))) = l + 60
	*(*int32)(unsafe.Add(a, uint32(c+308))) = l + 180
	*(*int32)(unsafe.Add(a, uint32(c+276))) = B
	*(*int32)(unsafe.Add(a, uint32(c+244))) = C
	Y = l + 240
	*(*int32)(unsafe.Add(a, uint32(c+368))) = Y
	*(*int32)(unsafe.Add(a, uint32(c+336))) = B
	*(*int32)(unsafe.Add(a, uint32(c+304))) = C
	*(*int32)(unsafe.Add(a, uint32(c+396))) = B
	*(*int32)(unsafe.Add(a, uint32(c+364))) = C
	aZ = X + 4
	if aV&-4 != aZ {
		l = Y
		X = aZ
		goto T
	}
	if aX == 0 {
		goto i
	}
	a0 = l0 + l1*60 + Y + 124
	a1 = X + 5
S:
	t = a0 + 92
	Z = a1 * 60
	a2 = aX
U:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*int32)(unsafe.Add(a, uint32(t+-32))) = 0
	*(*int32)(unsafe.Add(a, uint32(t+-28))) = Z
	a3 = 60
	a4 = a2 + -1
	if a4 != 0 {
		t = t + a3
		Z = Z + a3
		a2 = a4
		goto U
	}
i:
	a5 = 60
	a6 = ae + U*a5
	a7 = e + l2*a5 + -60
	if uint32(a6) < uint32(a7) {
		goto V
	}
	n = a7
W:
	if uint32(n) <= uint32(e) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(n+32))) = 1
	*(*int32)(unsafe.Add(a, uint32(n+4))) = n - e
X:
	aa = e + 8
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+78))))
	ab = 1
	a8 = b3&-4 | b4<<(uint(ab)%32) | ab
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(a8)
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if b5 == ab {
		goto Y
	}
	a9 = 0
Z:
	b6 = a9 | a8&251
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(b6)
	ba = l0 + 88
	b7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = b7 + 1
	m.G0 = b + 48
	return e
j:
	ah = K
	goto k
l:
	g = K
	goto m
n:
	p = ai
	goto o
p:
	v = 0
	goto q
t:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(f))) = be
	al = f + int32(uint32(g)>>20)<<2
	am = -1
	an = 32 - w&31
	if uint32(h) < uint32(an) {
		goto aa
	}
	x = an
ab:
	if 31 < uint32(x) {
		goto ac
	}
	ao = int32(int64(am<<(uint(x)%32))^int64(int32(-1))) << (uint(w) % 32)
ad:
	*(*int32)(unsafe.Add(a, uint32(al))) = ao
	ap = h - x
	if ap == 0 {
		goto b
	}
	N = al + 4
	q = ap
ae:
	aq = -1
	ar = 32
	if uint32(q) < uint32(ar) {
		goto af
	}
	O = ar
ag:
	if 31 < uint32(q) {
		goto ah
	}
	as = int32(int64(aq<<(uint(O)%32)) ^ int64(int32(-1)))
ai:
	*(*int32)(unsafe.Add(a, uint32(N))) = as
	at = q - O
	if at != 0 {
		N = N + 4
		q = at
		goto ae
	}
	goto b
s:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(f))) = bd
	goto b
aa:
	x = h
	goto ab
ac:
	ao = am
	goto ad
af:
	O = q
	goto ag
ah:
	as = aq
	goto ai
w:
	bf = ac
	goto x
y:
	aA = 65536
	goto z
A:
	R = -65536
	goto B
E:
	bh = ad
	goto F
J:
	bT = 0
	bU = m.G0
	aM = 16
	s = bU - aM
	m.G0 = s
	bV = Fn9177(m, 19551284, s)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, _consts[89]))
	ch = *(*int64)(unsafe.Add(a, uint32(s)))
	bW = *(*int32)(unsafe.Add(a, _consts[90]))
	bX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + aM
	ci = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(ch-cg), float64(1e+09)), base.F64_convert_i32_s(bW)), base.F64_convert_i32_s(bX))), int64(1000000))
	bl = ci
	goto K
H:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aK
	bi = *(*int64)(unsafe.Add(a, uint32(z)+8))
	bj = 1000000000
	bk = base.I64_div_u_s(bi, bj)
	*(*int64)(unsafe.Add(a, uint32(S))) = bk
	ce = bi - bk*bj
	*(*uint32)(unsafe.Add(a, uint32(S)+8)) = uint32(ce)
	aL = aK
	goto I
M:
	T = aR
	goto N
O:
	V = T
	goto P
Q:
	W = aT
	goto R
V:
	n = a6
	goto W
Y:
	a9 = 4
	goto Z
}
func Fn3234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var br, b, bs, I, bt, c, k, Z, aa, ab, ac, ad, J, bu, bv, ae int32
	var bw, bx, by, af, ag, ah, ai, aj, ak, al, am, an, ao, bz, ap, aq int32
	var bA, bB, ar, as, at, bC, au, bD, bE, av, aw, bF, ax, bG, ay, t int32
	var az, aA, K, bH, i, n, bI, bJ, bK, bL, B, bM, bN, bO, bP, bQ int32
	var C, d, bR, bS, aB, bT, aC, bU, aD, bV, bW, bX, aE, h, u, aF int32
	var bY, aG, bZ, j, aH, aI, aJ, D, v, l, b0, b1, b2, b3, b4, L int32
	var b5, N, b6, aK, b7, b8, w, O, b9, P, ca, aL, cb, f, x, Q int32
	var cc, aM, cd, ce, cf, aN, cg, ch, ci, aO, cj, aP, ck, o, R, S int32
	var T, U, V, W, aQ, aR, aS, aT, aU, aV, aW, aX, cl, p, q, E int32
	var aY, aZ, a0, a1, a2, y, cm, a3, a4, a5, a6, cn, a7, co, cp, X int32
	var cq, cr, a8, a9, cs, ct, r, ba, bb, bc, z, bd, cu, cv, cw, be int32
	var cx, cy, cz, s, bf, bg, g, F, bh, bi, G, bj, bk, H, bl, bm int32
	var cA, cB, cC, cD, bn, cE, A, Y, bo, bp, e int32
	var bq int64
	_, _ = cq, cE
	br = m.G0
	b = br - 128
	m.G0 = b
	if l3 != l4 {
		goto v
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if bs != 19610276 {
		goto w
	}
	I = 0
	bt = Fn1827(m, l1, I, l0, I, I)
	a = m.M
	e = bt
a:
	m.G0 = b + 128
	return e
v:
	K = -1
	bH = Fn3231(m, l1, l2, l3, l4, b+8, 100, 62)
	a = m.M
	if bH == 0 {
		e = K
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch i + -37 {
	case 0, 32, 33, 34, 64, 65, 66:
		goto x
	default:
	case 51, 61, 62, 63, 73, 74, 83:
		goto y
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	cD = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(i+-33) < 95 {
		goto z
	}
	bn = 17024867
A:
	cE = Fn4454(m, cD, bn, b)
	a = m.M
	e = K
	goto a
w:
	c = Fn2333(m, l1)
	a = m.M
	if c == 0 {
		e = -1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if k != 0 {
		goto B
	}
	t = 0
n:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		e = t
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		e = t
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = t
	goto a
B:
	Z = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if Z&64 != 0 {
		J = 127
		goto C
	}
	aa = 2
	ab = int32(uint32(Z)>>(uint(aa)%32)) & 7
	if ab == aa {
		goto D
	}
	ac = 1114111
E:
	if ab == 1 {
		goto F
	}
	ad = ac
G:
	J = ad
C:
	bu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(bu) < uint32(J) {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if k <= bv-ae {
		av = ae
		goto o
	}
H:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bw != 0 {
		goto p
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if bx != 0 {
		goto p
	}
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(by)
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	ag = c + 16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah&64 != 0 {
		am = 127
		goto J
	}
	ai = 2
	aj = int32(uint32(ah)>>(uint(ai)%32)) & 7
	if aj == ai {
		goto K
	}
	ak = 1114111
L:
	if aj == 1 {
		goto M
	}
	al = ak
N:
	am = al
J:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = am
	an = *(*int32)(unsafe.Add(a, uint32(ag)))
	if an&32 == 0 {
		goto O
	}
	if an&64 != 0 {
		goto P
	}
	ao = 28
Q:
	ap = c + ao
R:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ap
	aq = 0
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if bA != 0 {
		ar = aq
		as = aq
		goto S
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ar = int32(uint32(bB)>>2) & 7
	as = k
S:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = as
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ar
	at = l0 + 20
	bC = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bC + k
	t = 0
	goto n
D:
	ac = 65535
	goto E
F:
	ad = 255
	goto G
q:
	t = ay
	goto n
o:
	aw = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3299(m, bF, av, c, aw, k)
	a = m.M
	ax = l0 + 20
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bG + k
	ay = aw
	goto q
p:
	au = -1
	bD = Fn3247(m, l0, k, J)
	a = m.M
	if bD == au {
		ay = au
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	av = bE
	goto o
K:
	ak = 65535
	goto L
M:
	al = 255
	goto N
O:
	bz = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ap = bz
	goto R
P:
	ao = 20
	goto Q
x:
	A = Fn578(m, l1)
	a = m.M
	if A == 0 {
		e = K
		goto a
	}
	Y = Fn3238(m, A, b+8, l0)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		e = Y
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		e = Y
		goto a
	}
	Fn2323(m, A)
	a = m.M
	e = Y
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 127
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bq
	n = -1
	bI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bI == n {
		goto T
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bJ, 16844872)
	a = m.M
	g = n
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if F == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto h
	}
	Fn2323(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	if bk != 0 {
		goto i
	}
	Fn2323(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		goto j
	}
	Fn2323(m, H)
	a = m.M
j:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn2582(m, cA)
	a = m.M
	e = g
	goto a
T:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bK != 0 {
		bL = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, bL, 16844922)
		a = m.M
		g = n
		goto b
	}
	B = 2
	switch i + -88 {
	case 0, 32:
		goto U
	default:
	case 10:
		v = B
		l = B
		goto k
	case 11:
		goto V
	case 23:
		goto W
	}
	v = 0
	l = 10
k:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch b0 + -32 {
	case 0, 11:
		goto c
	default:
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if b1 != -1 {
		goto c
	}
	if i == 88 {
		goto c
	}
	if i == 110 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b2 != 0 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b3 != 19610276 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l != 10 {
		goto X
	}
	L = 0
	b5 = Fn1827(m, l1, L, l0, L, L)
	a = m.M
	aK = b5
Y:
	e = aK
	goto a
r:
	y = b + 48
	switch q + -95 {
	case 0, 1:
		goto Z
	case 2:
		goto aa
	default:
	}
	if q == 0 {
		goto ab
	}
	if q != 44 {
		goto f
	}
Z:
	cm = Fn3335(m, 46)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	a3 = 44
	if q == a3 {
		goto ac
	}
	a4 = 95
ad:
	a5 = Fn3335(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+52))) = a5
	a6 = -1
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if cn == 0 {
		r = a6
		goto e
	}
	if a5 == 0 {
		r = a6
		goto e
	}
	if q == 96 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 17038679
f:
	ct = Fn2414(m, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+56))) = ct
	r = 0
e:
	ba = r
af:
	if ba == -1 {
		s = -1
		goto l
	}
	bb = -1
	bc = 0
	z = Fn3236(m, b+72, a0, a2, E, E+a1, aY, bc, bc, b+48, b+8, b+124)
	a = m.M
	if z == bb {
		s = bb
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(cu) < uint32(bd) {
		goto ag
	}
	if z == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if cv-cw < z {
		goto s
	}
m:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cz = Fn3237(m, l0, b+72, p, E, p, aZ, cy, b+48, base.B2i32(i == 88))
	a = m.M
	s = cz
l:
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		g = s
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		g = s
		goto b
	}
	Fn2323(m, p)
	a = m.M
	g = s
	goto b
t:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p = aR
	q = cl
	E = aS
	aY = aT
	aZ = aU
	a0 = aV
	a1 = aW
	a2 = aX
	goto r
U:
	v = B
	l = 16
	goto k
W:
	v = B
	l = 8
	goto k
V:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bM != 0 {
		bN = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, bN, 17028867)
		a = m.M
		g = n
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bO != 0 {
		bP = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, bP, 17028918)
		a = m.M
		g = n
		goto b
	}
	bQ = m.G0
	C = bQ - 16
	m.G0 = C
	d = Fn1789(m, l1, C+12)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bR == 0 {
		goto ah
	}
	bS = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bS, 16876685)
	a = m.M
ah:
	m.G0 = C + 16
	if d != -1 {
		goto ai
	}
	aB = 0
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(bT+88)))
	if aC == aB {
		aD = aB
		goto aj
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = bU
aj:
	if aD == 0 {
		goto u
	}
	g = -1
	goto b
ak:
	if uint32(d) < 1114112 {
		goto al
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bX, 17019090)
	a = m.M
	j = bW
d:
	if j != 0 {
		goto am
	}
	g = -1
	goto b
u:
	bV = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, bV, 17019060)
	a = m.M
	g = -1
	goto b
ai:
	if uint32(d) < 1114112 {
		goto ak
	}
	goto u
am:
	aH = 127
	if uint32(aH) < uint32(d) {
		goto an
	}
	aI = aH
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	aJ = 1
	D = 0
	aR = j
	aS = D
	aT = aJ
	aU = D
	aV = D
	aW = aJ
	aX = D
	goto t
al:
	if 255 < uint32(d) {
		goto ap
	}
	if uint32(d) < 128 {
		goto aq
	}
	aE = d<<5 + 19723380
ar:
	j = aE
	goto d
ap:
	h = Fn3297(m, 1, d)
	a = m.M
	if h != 0 {
		goto as
	}
	j = 0
	goto d
aq:
	aE = d*24 + 19724404
	goto ar
as:
	u = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if u&28 != 8 {
		goto at
	}
	if u&32 == 0 {
		goto au
	}
	if u&64 != 0 {
		goto av
	}
	aF = 28
aw:
	*(*uint16)(unsafe.Add(a, uint32(h+aF))) = uint16(d)
	j = h
	goto d
at:
	if u&32 == 0 {
		goto ax
	}
	if u&64 != 0 {
		goto ay
	}
	aG = 28
az:
	*(*int32)(unsafe.Add(a, uint32(h+aG))) = d
	j = h
	goto d
au:
	bY = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*uint16)(unsafe.Add(a, uint32(bY))) = uint16(d)
	j = h
	goto d
av:
	aF = 20
	goto aw
ax:
	bZ = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d
	j = h
	goto d
ay:
	aG = 20
	goto az
an:
	aI = d
	goto ao
c:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b8 = m.G0
	w = b8 - 16
	m.G0 = w
	if l != 10 {
		goto aA
	}
	O = 0
	b9 = Fn1827(m, l1, w+12, O, O, O)
	a = m.M
	aL = b9
aB:
	cb = *(*int32)(unsafe.Add(a, uint32(w)+12))
	m.G0 = w + 16
	if aL == -1 {
		goto aC
	}
	f = cb
aD:
	if f == 0 {
		g = n
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f+16)))
	Q = x & 32
	cc = *(*int32)(unsafe.Add(a, uint32(f+8)))
	switch int32(uint32(x)>>2)&7 + -1 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
	if Q == 0 {
		goto aG
	}
	if x&64 != 0 {
		goto aH
	}
	aO = 28
aI:
	aP = f + aO
aJ:
	ck = *(*int32)(unsafe.Add(a, uint32(aP)))
	o = ck
g:
	if b7 != 0 {
		goto aK
	}
	R = 0
aL:
	S = 0
	T = 45
	U = base.B2i32(o == T)
	if o == T {
		goto aM
	}
	V = S
aN:
	W = v | U
	aQ = cc - W
	if i == 110 {
		p = f
		q = 97
		E = W
		aY = S
		aZ = U
		a0 = R
		a1 = aQ
		a2 = V
		goto r
	}
	aR = f
	aS = W
	aT = S
	aU = U
	aV = R
	aW = aQ
	aX = V
	goto t
X:
	N = 0
	b6 = Fn1828(m, l1, l, b4, N, l0, N, N)
	a = m.M
	aK = b6
	goto Y
aA:
	P = 0
	ca = Fn1828(m, l1, l, 1, w+12, P, P, P)
	a = m.M
	aL = ca
	goto aB
aC:
	f = 0
	goto aD
aF:
	if Q == 0 {
		goto aO
	}
	if x&64 != 0 {
		goto aP
	}
	aN = 28
aQ:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(f+aN))))
	o = cg
	goto g
aE:
	if Q == 0 {
		goto aR
	}
	if x&64 != 0 {
		goto aS
	}
	aM = 28
aT:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f+aM))))
	o = cd
	goto g
aR:
	ce = *(*int32)(unsafe.Add(a, uint32(f+28)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	o = cf
	goto g
aS:
	aM = 20
	goto aT
aO:
	ch = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	o = ci
	goto g
aP:
	aN = 20
	goto aQ
aG:
	cj = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aP = cj
	goto aJ
aH:
	aO = 20
	goto aI
aK:
	R = v
	goto aL
aM:
	V = T
	goto aN
ab:
	cr = Fn3335(m, 46)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = cr
	a8 = Fn2414(m, 7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+52))) = a8
	a9 = -1
	cs = *(*int32)(unsafe.Add(a, uint32(y)))
	if cs == 0 {
		r = a9
		goto e
	}
	if a8 == 0 {
		r = a9
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 17111357
	goto f
ae:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 17038677
	goto f
aa:
	a7 = Fn9400(m)
	a = m.M
	co = Fn5858(m, a7, y, b+52)
	a = m.M
	if co < 0 {
		r = -1
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	X = Fn2585(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+64))) = X
	if X != 0 {
		goto aU
	}
	cq = Fn4493(m)
	a = m.M
	ba = -1
	goto af
ac:
	a4 = a3
	goto ad
aU:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = X
	goto f
s:
	be = -1
	cx = Fn3247(m, l0, z, bd)
	a = m.M
	if cx == be {
		s = be
		goto l
	}
	goto m
ag:
	if z == 0 {
		goto m
	}
	goto s
z:
	bn = 17024922
	goto A
}
func Fn3294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ci, cj, ap, aY, aq, R, aZ, ck, w, c, cl, cm, cn, co, cp, cq int32
	var cr, cs, S, ct, a0, cu, cv, cw, a1, a2, a3, cx, x, d, cy, cz int32
	var cA, cB, cC, cD, cE, cF, T, cG, a4, cH, cI, cJ, a5, aw, ax, cK int32
	var cL, cM, y, e, cN, cO, cP, cQ, cR, cS, cT, cU, U, cV, a6, cW int32
	var cX, cY, a7, a8, cZ, a9, c0, z, f, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, V, c9, ba, da, db, dc, bb, dd, A, g, de, df, dg, dh, di int32
	var dj, dk, dl, W, dm, bc, dn, do, dp, bd, dq, B, h, dr, ds, dt int32
	var du, dv, dw, dx, dy, X, dz, be, dA, dB, dC, bf, dD, C, i, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, Y, dM, bg, dN, dO, dP, bh, dQ, D int32
	var j, dR, dS, dT, dU, dV, dW, dX, dY, Z, dZ, bi, d0, d1, d2, bj int32
	var d3, E, k, d4, d5, d6, d7, d8, d9, ea, eb, aa, ec, bk, ed, ee int32
	var ef, bl, eg, F, l, eh, ei, ej, ek, el, em, en, eo, ab, ep, bm int32
	var eq, er, es, bn, et, G, n, eu, ev, ew, ex, ey, ez, eA, eB, ac int32
	var eC, bo, eD, eE, eF, bp, eG, H, b, bq, br, bs, ay, ad, bt, bu int32
	var bv, bw, bx, az, aA, aB, ar, aC, by, bz, bA, aD, aE, bB, aF, bC int32
	var bD, bE, bF, aG, aH, as, bG, bH, bI, bJ, aI, aJ, aK, at, aL, bK int32
	var bL, bM, aM, aN, bN, aO, bO, bP, bQ, bR, aP, ae, bS, bT, bU, bV int32
	var bW, aQ, aR, aS, au, aT, bX, bY, bZ, aU, aV, b0, aW, b1, af, eH int32
	var I, o, eI, eJ, eK, eL, eM, eN, eO, eP, ag, eQ, b2, eR, eS, eT int32
	var b3, eU, eV, J, p, eW, eX, eY, eZ, e0, e1, e2, e3, ah, e4, b4 int32
	var e5, e6, e7, b5, ao, e8, K, q, e9, fa, fb, fc, fd, fe, ff, fg int32
	var ai, fh, b6, fi, fj, fk, b7, fl, L, r, fm, fn, fo, fp, fq, fr int32
	var fs, ft, aj, fu, b8, fv, fw, fx, b9, fy, fz, N, s, fA, fB, fC int32
	var fD, fE, fF, fG, fH, ak, fI, ca, fJ, fK, fL, cb, av, fM, O, t int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, al, fV, cc, fW, fX, fY, cd, fZ int32
	var aX, f0, P, u, f1, f2, f3, f4, f5, f6, f7, f8, am, f9, ce, ga int32
	var gb, gc, cf, gd, Q, v, ge, gf, gg, gh, gi, gj, gk, gl, an, gm int32
	var cg, gn, gp, gq, ch int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cl, cm, cn, co, cp, cq, cr, cs, ct, cv, cw, cy, cz, cA, cB, cC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cD, cE, cF, cG, cI, cJ, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cY, c1, c2, c3, c4, c5, c6, c7, c8, c9, db, dc, de, df, dg, dh
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = di, dj, dk, dl, dm, do, dp, dr, ds, dt, du, dv, dw, dx, dy, dz
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dB, dC, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dO, dP, dR, dS, dT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dU, dV, dW, dX, dY, dZ, d1, d2, d4, d5, d6, d7, d8, d9, ea, eb
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ec, ee, ef, eh, ei, ej, ek, el, em, en, eo, ep, er, es, eu, ev
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ew, ex, ey, ez, eA, eB, eC, eE, eF, eI, eJ, eK, eL, eM, eN, eO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eP, eQ, eS, eT, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e6, e7, e9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fa, fb, fc, fd, fe, ff, fg, fh, fj, fk, fm, fn, fo, fp, fq, fr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fs, ft, fu, fw, fx, fA, fB, fC, fD, fE, fF, fG, fH, fI, fK, fL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fN, fO, fP, fQ, fR, fS, fT, fU, fV, fX, fY, f1, f2, f3, f4, f5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f6, f7, f8, f9, gb, gc, ge, gf, gg, gh, gi, gj, gk, gl, gm, gp
	_ = gq
	ci = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+87))))
	if cj&16 == 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aY = ap & 32
	aq = ap & 64
	R = int32(uint32(ap)>>2) & 7
	aZ = 96
	if ap&aZ != aZ {
		goto E
	}
	if R == 1 {
		goto t
	}
	ck = m.G0
	w = ck - 80
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = 608
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = 16937790
	c = *(*int32)(unsafe.Add(a, _consts[91]))
	cl = Fn9489(m, c, 17032171, w+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = 16780708
	cm = Fn9489(m, c, 17032007, w+48)
	a = m.M
	cn = Fn9475(m, c)
	a = m.M
	co = Fn9501(m, 16929485, 16, 1, c)
	a = m.M
	cp = Fn9475(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 16972521
	cq = Fn9489(m, c, 16835000, w+16)
	a = m.M
	cr = Fn9492(m, 10, c)
	a = m.M
	cs = Fn9475(m, c)
	a = m.M
	if uint32(l0) < 256 {
		goto a
	}
	if l0 == -842150451 {
		goto a
	}
	if l0 == -572662307 {
		goto a
	}
	if l0 == -33686019 {
		goto a
	}
	if 4294967039 < uint32(l0) {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(S) < 256 {
		goto a
	}
	if S == -842150451 {
		goto a
	}
	if S == -572662307 {
		goto a
	}
	if S == -33686019 {
		goto a
	}
	if uint32(S) < 4294967040 {
		goto F
	}
a:
	*(*int32)(unsafe.Add(a, uint32(w))) = l0
	ct = Fn9489(m, c, 17035940, w)
	a = m.M
G:
	cw = Fn9475(m, c)
	a = m.M
	a1 = 16930281
	Fn5245(m, a1, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	gd = m.G0
	Q = gd - 80
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = 668
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = 16937790
	v = *(*int32)(unsafe.Add(a, _consts[91]))
	ge = Fn9489(m, v, 17032171, Q+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = 16780708
	gf = Fn9489(m, v, 17032007, Q+48)
	a = m.M
	gg = Fn9475(m, v)
	a = m.M
	gh = Fn9501(m, 16929485, 16, 1, v)
	a = m.M
	gi = Fn9475(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 16983903
	gj = Fn9489(m, v, 16835000, Q+16)
	a = m.M
	gk = Fn9492(m, 10, v)
	a = m.M
	gl = Fn9475(m, v)
	a = m.M
	if uint32(l0) < 256 {
		goto b
	}
	if l0 == -842150451 {
		goto b
	}
	if l0 == -572662307 {
		goto b
	}
	if l0 == -33686019 {
		goto b
	}
	if 4294967039 < uint32(l0) {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(an) < 256 {
		goto b
	}
	if an == -842150451 {
		goto b
	}
	if an == -572662307 {
		goto b
	}
	if an == -33686019 {
		goto b
	}
	if uint32(an) < 4294967040 {
		goto I
	}
b:
	*(*int32)(unsafe.Add(a, uint32(Q))) = l0
	gm = Fn9489(m, v, 17035940, Q)
	a = m.M
J:
	gq = Fn9475(m, v)
	a = m.M
	ch = 16930281
	Fn5245(m, ch, ch)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	return 1
y:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 1 <= b {
		goto K
	}
	af = 0
z:
	switch R + -1 {
	case 0:
		ao = af
		goto v
	case 1:
		av = af
		goto w
	default:
	}
	if uint32(af) <= 65535 {
		goto L
	}
	if uint32(af) < 1114112 {
		goto M
	}
	eH = m.G0
	I = eH - 80
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+68)) = 673
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = 16937790
	o = *(*int32)(unsafe.Add(a, _consts[91]))
	eI = Fn9489(m, o, 17032171, I+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = 16780708
	eJ = Fn9489(m, o, 17032007, I+48)
	a = m.M
	eK = Fn9475(m, o)
	a = m.M
	eL = Fn9501(m, 16929485, 16, 1, o)
	a = m.M
	eM = Fn9475(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 16882215
	eN = Fn9489(m, o, 16835000, I+16)
	a = m.M
	eO = Fn9492(m, 10, o)
	a = m.M
	eP = Fn9475(m, o)
	a = m.M
	if uint32(l0) < 256 {
		goto c
	}
	if l0 == -842150451 {
		goto c
	}
	if l0 == -572662307 {
		goto c
	}
	if l0 == -33686019 {
		goto c
	}
	if 4294967039 < uint32(l0) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(ag) < 256 {
		goto c
	}
	if ag == -842150451 {
		goto c
	}
	if ag == -572662307 {
		goto c
	}
	if ag == -33686019 {
		goto c
	}
	if uint32(ag) < 4294967040 {
		goto N
	}
c:
	*(*int32)(unsafe.Add(a, uint32(I))) = l0
	eQ = Fn9489(m, o, 17035940, I)
	a = m.M
O:
	eT = Fn9475(m, o)
	a = m.M
	b3 = 16930281
	Fn5245(m, b3, b3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	eG = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	H = eG
	goto y
P:
	et = m.G0
	G = et - 80
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+68)) = 641
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = 16937790
	n = *(*int32)(unsafe.Add(a, _consts[91]))
	eu = Fn9489(m, n, 17032171, G+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = 16780708
	ev = Fn9489(m, n, 17032007, G+48)
	a = m.M
	ew = Fn9475(m, n)
	a = m.M
	ex = Fn9501(m, 16929485, 16, 1, n)
	a = m.M
	ey = Fn9475(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 16984632
	ez = Fn9489(m, n, 16835000, G+16)
	a = m.M
	eA = Fn9492(m, 10, n)
	a = m.M
	eB = Fn9475(m, n)
	a = m.M
	if uint32(l0) < 256 {
		goto d
	}
	if l0 == -842150451 {
		goto d
	}
	if l0 == -572662307 {
		goto d
	}
	if l0 == -33686019 {
		goto d
	}
	if 4294967039 < uint32(l0) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(ac) < 256 {
		goto d
	}
	if ac == -842150451 {
		goto d
	}
	if ac == -572662307 {
		goto d
	}
	if ac == -33686019 {
		goto d
	}
	if uint32(ac) < 4294967040 {
		goto Q
	}
d:
	*(*int32)(unsafe.Add(a, uint32(G))) = l0
	eC = Fn9489(m, n, 17035940, G)
	a = m.M
R:
	eF = Fn9475(m, n)
	a = m.M
	bp = 16930281
	Fn5245(m, bp, bp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	eg = m.G0
	F = eg - 80
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = 636
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = 16937790
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	eh = Fn9489(m, l, 17032171, F+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = 16780708
	ei = Fn9489(m, l, 17032007, F+48)
	a = m.M
	ej = Fn9475(m, l)
	a = m.M
	ek = Fn9501(m, 16929485, 16, 1, l)
	a = m.M
	el = Fn9475(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 16939453
	em = Fn9489(m, l, 16835000, F+16)
	a = m.M
	en = Fn9492(m, 10, l)
	a = m.M
	eo = Fn9475(m, l)
	a = m.M
	if uint32(l0) < 256 {
		goto e
	}
	if l0 == -842150451 {
		goto e
	}
	if l0 == -572662307 {
		goto e
	}
	if l0 == -33686019 {
		goto e
	}
	if 4294967039 < uint32(l0) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(ab) < 256 {
		goto e
	}
	if ab == -842150451 {
		goto e
	}
	if ab == -572662307 {
		goto e
	}
	if ab == -33686019 {
		goto e
	}
	if uint32(ab) < 4294967040 {
		goto T
	}
e:
	*(*int32)(unsafe.Add(a, uint32(F))) = l0
	ep = Fn9489(m, l, 17035940, F)
	a = m.M
U:
	es = Fn9475(m, l)
	a = m.M
	bn = 16930281
	Fn5245(m, bn, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	d3 = m.G0
	E = d3 - 80
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+68)) = 632
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = 16937790
	k = *(*int32)(unsafe.Add(a, _consts[91]))
	d4 = Fn9489(m, k, 17032171, E+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+48)) = 16780708
	d5 = Fn9489(m, k, 17032007, E+48)
	a = m.M
	d6 = Fn9475(m, k)
	a = m.M
	d7 = Fn9501(m, 16929485, 16, 1, k)
	a = m.M
	d8 = Fn9475(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 16939425
	d9 = Fn9489(m, k, 16835000, E+16)
	a = m.M
	ea = Fn9492(m, 10, k)
	a = m.M
	eb = Fn9475(m, k)
	a = m.M
	if uint32(l0) < 256 {
		goto f
	}
	if l0 == -842150451 {
		goto f
	}
	if l0 == -572662307 {
		goto f
	}
	if l0 == -33686019 {
		goto f
	}
	if 4294967039 < uint32(l0) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(aa) < 256 {
		goto f
	}
	if aa == -842150451 {
		goto f
	}
	if aa == -572662307 {
		goto f
	}
	if aa == -33686019 {
		goto f
	}
	if uint32(aa) < 4294967040 {
		goto W
	}
f:
	*(*int32)(unsafe.Add(a, uint32(E))) = l0
	ec = Fn9489(m, k, 17035940, E)
	a = m.M
X:
	ef = Fn9475(m, k)
	a = m.M
	bl = 16930281
	Fn5245(m, bl, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dQ = m.G0
	D = dQ - 80
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+68)) = 630
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = 16937790
	j = *(*int32)(unsafe.Add(a, _consts[91]))
	dR = Fn9489(m, j, 17032171, D+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = 16780708
	dS = Fn9489(m, j, 17032007, D+48)
	a = m.M
	dT = Fn9475(m, j)
	a = m.M
	dU = Fn9501(m, 16929485, 16, 1, j)
	a = m.M
	dV = Fn9475(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 17019160
	dW = Fn9489(m, j, 16835000, D+16)
	a = m.M
	dX = Fn9492(m, 10, j)
	a = m.M
	dY = Fn9475(m, j)
	a = m.M
	if uint32(l0) < 256 {
		goto g
	}
	if l0 == -842150451 {
		goto g
	}
	if l0 == -572662307 {
		goto g
	}
	if l0 == -33686019 {
		goto g
	}
	if 4294967039 < uint32(l0) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(Z) < 256 {
		goto g
	}
	if Z == -842150451 {
		goto g
	}
	if Z == -572662307 {
		goto g
	}
	if Z == -33686019 {
		goto g
	}
	if uint32(Z) < 4294967040 {
		goto Z
	}
g:
	*(*int32)(unsafe.Add(a, uint32(D))) = l0
	dZ = Fn9489(m, j, 17035940, D)
	a = m.M
aa:
	d2 = Fn9475(m, j)
	a = m.M
	bj = 16930281
	Fn5245(m, bj, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dD = m.G0
	C = dD - 80
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+68)) = 628
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = 16937790
	i = *(*int32)(unsafe.Add(a, _consts[91]))
	dE = Fn9489(m, i, 17032171, C+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = 16780708
	dF = Fn9489(m, i, 17032007, C+48)
	a = m.M
	dG = Fn9475(m, i)
	a = m.M
	dH = Fn9501(m, 16929485, 16, 1, i)
	a = m.M
	dI = Fn9475(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 16972428
	dJ = Fn9489(m, i, 16835000, C+16)
	a = m.M
	dK = Fn9492(m, 10, i)
	a = m.M
	dL = Fn9475(m, i)
	a = m.M
	if uint32(l0) < 256 {
		goto h
	}
	if l0 == -842150451 {
		goto h
	}
	if l0 == -572662307 {
		goto h
	}
	if l0 == -33686019 {
		goto h
	}
	if 4294967039 < uint32(l0) {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(Y) < 256 {
		goto h
	}
	if Y == -842150451 {
		goto h
	}
	if Y == -572662307 {
		goto h
	}
	if Y == -33686019 {
		goto h
	}
	if uint32(Y) < 4294967040 {
		goto ac
	}
h:
	*(*int32)(unsafe.Add(a, uint32(C))) = l0
	dM = Fn9489(m, i, 17035940, C)
	a = m.M
ad:
	dP = Fn9475(m, i)
	a = m.M
	bh = 16930281
	Fn5245(m, bh, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dq = m.G0
	B = dq - 80
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = 619
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = 16937790
	h = *(*int32)(unsafe.Add(a, _consts[91]))
	dr = Fn9489(m, h, 17032171, B+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+48)) = 16780708
	ds = Fn9489(m, h, 17032007, B+48)
	a = m.M
	dt = Fn9475(m, h)
	a = m.M
	du = Fn9501(m, 16929485, 16, 1, h)
	a = m.M
	dv = Fn9475(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 16984608
	dw = Fn9489(m, h, 16835000, B+16)
	a = m.M
	dx = Fn9492(m, 10, h)
	a = m.M
	dy = Fn9475(m, h)
	a = m.M
	if uint32(l0) < 256 {
		goto i
	}
	if l0 == -842150451 {
		goto i
	}
	if l0 == -572662307 {
		goto i
	}
	if l0 == -33686019 {
		goto i
	}
	if 4294967039 < uint32(l0) {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(X) < 256 {
		goto i
	}
	if X == -842150451 {
		goto i
	}
	if X == -572662307 {
		goto i
	}
	if X == -33686019 {
		goto i
	}
	if uint32(X) < 4294967040 {
		goto af
	}
i:
	*(*int32)(unsafe.Add(a, uint32(B))) = l0
	dz = Fn9489(m, h, 17035940, B)
	a = m.M
ag:
	dC = Fn9475(m, h)
	a = m.M
	bf = 16930281
	Fn5245(m, bf, bf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	dd = m.G0
	A = dd - 80
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+68)) = 618
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = 16937790
	g = *(*int32)(unsafe.Add(a, _consts[91]))
	de = Fn9489(m, g, 17032171, A+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = 16780708
	df = Fn9489(m, g, 17032007, A+48)
	a = m.M
	dg = Fn9475(m, g)
	a = m.M
	dh = Fn9501(m, 16929485, 16, 1, g)
	a = m.M
	di = Fn9475(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 16972428
	dj = Fn9489(m, g, 16835000, A+16)
	a = m.M
	dk = Fn9492(m, 10, g)
	a = m.M
	dl = Fn9475(m, g)
	a = m.M
	if uint32(l0) < 256 {
		goto j
	}
	if l0 == -842150451 {
		goto j
	}
	if l0 == -572662307 {
		goto j
	}
	if l0 == -33686019 {
		goto j
	}
	if 4294967039 < uint32(l0) {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(W) < 256 {
		goto j
	}
	if W == -842150451 {
		goto j
	}
	if W == -572662307 {
		goto j
	}
	if W == -33686019 {
		goto j
	}
	if uint32(W) < 4294967040 {
		goto ai
	}
j:
	*(*int32)(unsafe.Add(a, uint32(A))) = l0
	dm = Fn9489(m, g, 17035940, A)
	a = m.M
aj:
	dp = Fn9475(m, g)
	a = m.M
	bd = 16930281
	Fn5245(m, bd, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	c0 = m.G0
	z = c0 - 80
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = 602
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = 16937790
	f = *(*int32)(unsafe.Add(a, _consts[91]))
	c1 = Fn9489(m, f, 17032171, z+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = 16780708
	c2 = Fn9489(m, f, 17032007, z+48)
	a = m.M
	c3 = Fn9475(m, f)
	a = m.M
	c4 = Fn9501(m, 16929485, 16, 1, f)
	a = m.M
	c5 = Fn9475(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 17019431
	c6 = Fn9489(m, f, 16835000, z+16)
	a = m.M
	c7 = Fn9492(m, 10, f)
	a = m.M
	c8 = Fn9475(m, f)
	a = m.M
	if uint32(l0) < 256 {
		goto k
	}
	if l0 == -842150451 {
		goto k
	}
	if l0 == -572662307 {
		goto k
	}
	if l0 == -33686019 {
		goto k
	}
	if 4294967039 < uint32(l0) {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(V) < 256 {
		goto k
	}
	if V == -842150451 {
		goto k
	}
	if V == -572662307 {
		goto k
	}
	if V == -33686019 {
		goto k
	}
	if uint32(V) < 4294967040 {
		goto ak
	}
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = l0
	c9 = Fn9489(m, f, 17035940, z)
	a = m.M
al:
	dc = Fn9475(m, f)
	a = m.M
	bb = 16930281
	Fn5245(m, bb, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if l1 != 0 {
		goto A
	}
	goto u
t:
	if l1 == 0 {
		goto u
	}
	if aY == 0 {
		goto A
	}
	if aq != 0 {
		goto an
	}
	a9 = 28
ao:
	H = l0 + a9
	goto y
E:
	a2 = l0 + 28
	if aY == 0 {
		goto ap
	}
	if uint32(R+-1) < 2 {
		goto aq
	}
	if R != 4 {
		goto ah
	}
aq:
	if aq != 0 {
		goto ae
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if a3 != a2 {
		a8 = a3
		goto B
	}
	cx = m.G0
	x = cx - 80
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = 620
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = 16937790
	d = *(*int32)(unsafe.Add(a, _consts[91]))
	cy = Fn9489(m, d, 17032171, x+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = 16780708
	cz = Fn9489(m, d, 17032007, x+48)
	a = m.M
	cA = Fn9475(m, d)
	a = m.M
	cB = Fn9501(m, 16929485, 16, 1, d)
	a = m.M
	cC = Fn9475(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 16939453
	cD = Fn9489(m, d, 16835000, x+16)
	a = m.M
	cE = Fn9492(m, 10, d)
	a = m.M
	cF = Fn9475(m, d)
	a = m.M
	if uint32(l0) < 256 {
		goto l
	}
	if l0 == -842150451 {
		goto l
	}
	if l0 == -572662307 {
		goto l
	}
	if l0 == -33686019 {
		goto l
	}
	if 4294967039 < uint32(l0) {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(T) < 256 {
		goto l
	}
	if T == -842150451 {
		goto l
	}
	if T == -572662307 {
		goto l
	}
	if T == -33686019 {
		goto l
	}
	if uint32(T) < 4294967040 {
		goto ar
	}
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = l0
	cG = Fn9489(m, d, 17035940, x)
	a = m.M
as:
	cJ = Fn9475(m, d)
	a = m.M
	a5 = 16930281
	Fn5245(m, a5, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(S+84)))
	cu = Fn9480(m, c)
	a = m.M
	Fn5769(m, cu, l0+(a0<<17>>31-base.B2i32(a0&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	cv = Fn9492(m, 10, c)
	a = m.M
	goto G
B:
	if a8 != 0 {
		goto t
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if cZ != 0 {
		goto P
	}
	goto t
ap:
	aw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(R+-1) < 2 {
		goto at
	}
	if R != 4 {
		goto ab
	}
at:
	if aw == 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aq == 0 {
		goto au
	}
	if ax != aw {
		goto V
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cK == cL {
		goto am
	}
	cM = m.G0
	y = cM - 80
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+68)) = 633
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = 16937790
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	cN = Fn9489(m, e, 17032171, y+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = 16780708
	cO = Fn9489(m, e, 17032007, y+48)
	a = m.M
	cP = Fn9475(m, e)
	a = m.M
	cQ = Fn9501(m, 16929485, 16, 1, e)
	a = m.M
	cR = Fn9475(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 16874485
	cS = Fn9489(m, e, 16835000, y+16)
	a = m.M
	cT = Fn9492(m, 10, e)
	a = m.M
	cU = Fn9475(m, e)
	a = m.M
	if uint32(l0) < 256 {
		goto m
	}
	if l0 == -842150451 {
		goto m
	}
	if l0 == -572662307 {
		goto m
	}
	if l0 == -33686019 {
		goto m
	}
	if 4294967039 < uint32(l0) {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(U) < 256 {
		goto m
	}
	if U == -842150451 {
		goto m
	}
	if U == -572662307 {
		goto m
	}
	if U == -33686019 {
		goto m
	}
	if uint32(U) < 4294967040 {
		goto av
	}
m:
	*(*int32)(unsafe.Add(a, uint32(y))) = l0
	cV = Fn9489(m, e, 17035940, y)
	a = m.M
aw:
	cY = Fn9475(m, e)
	a = m.M
	a7 = 16930281
	Fn5245(m, a7, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(T+84)))
	cH = Fn9480(m, d)
	a = m.M
	Fn5769(m, cH, l0+(a4<<17>>31-base.B2i32(a4&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	cI = Fn9492(m, 10, d)
	a = m.M
	goto as
au:
	if ax == aw {
		goto S
	}
	a8 = ax
	goto B
av:
	a6 = *(*int32)(unsafe.Add(a, uint32(U+84)))
	cW = Fn9480(m, e)
	a = m.M
	Fn5769(m, cW, l0+(a6<<17>>31-base.B2i32(a6&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	cX = Fn9492(m, 10, e)
	a = m.M
	goto aw
an:
	a9 = 20
	goto ao
ak:
	ba = *(*int32)(unsafe.Add(a, uint32(V+84)))
	da = Fn9480(m, f)
	a = m.M
	Fn5769(m, da, l0+(ba<<17>>31-base.B2i32(ba&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	db = Fn9492(m, 10, f)
	a = m.M
	goto al
ai:
	bc = *(*int32)(unsafe.Add(a, uint32(W+84)))
	dn = Fn9480(m, g)
	a = m.M
	Fn5769(m, dn, l0+(bc<<17>>31-base.B2i32(bc&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	do = Fn9492(m, 10, g)
	a = m.M
	goto aj
af:
	be = *(*int32)(unsafe.Add(a, uint32(X+84)))
	dA = Fn9480(m, h)
	a = m.M
	Fn5769(m, dA, l0+(be<<17>>31-base.B2i32(be&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	dB = Fn9492(m, 10, h)
	a = m.M
	goto ag
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	dN = Fn9480(m, i)
	a = m.M
	Fn5769(m, dN, l0+(bg<<17>>31-base.B2i32(bg&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	dO = Fn9492(m, 10, i)
	a = m.M
	goto ad
Z:
	bi = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	d0 = Fn9480(m, j)
	a = m.M
	Fn5769(m, d0, l0+(bi<<17>>31-base.B2i32(bi&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	d1 = Fn9492(m, 10, j)
	a = m.M
	goto aa
W:
	bk = *(*int32)(unsafe.Add(a, uint32(aa+84)))
	ed = Fn9480(m, k)
	a = m.M
	Fn5769(m, ed, l0+(bk<<17>>31-base.B2i32(bk&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	ee = Fn9492(m, 10, k)
	a = m.M
	goto X
T:
	bm = *(*int32)(unsafe.Add(a, uint32(ab+84)))
	eq = Fn9480(m, l)
	a = m.M
	Fn5769(m, eq, l0+(bm<<17>>31-base.B2i32(bm&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	er = Fn9492(m, 10, l)
	a = m.M
	goto U
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(ac+84)))
	eD = Fn9480(m, n)
	a = m.M
	Fn5769(m, eD, l0+(bo<<17>>31-base.B2i32(bo&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	eE = Fn9492(m, 10, n)
	a = m.M
	goto R
x:
	if aX == 0 {
		goto u
	}
	f0 = m.G0
	P = f0 - 80
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+68)) = 675
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = 16937790
	u = *(*int32)(unsafe.Add(a, _consts[91]))
	f1 = Fn9489(m, u, 17032171, P+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = 16780708
	f2 = Fn9489(m, u, 17032007, P+48)
	a = m.M
	f3 = Fn9475(m, u)
	a = m.M
	f4 = Fn9501(m, 16929485, 16, 1, u)
	a = m.M
	f5 = Fn9475(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 16984658
	f6 = Fn9489(m, u, 16835000, P+16)
	a = m.M
	f7 = Fn9492(m, 10, u)
	a = m.M
	f8 = Fn9475(m, u)
	a = m.M
	if uint32(l0) < 256 {
		goto n
	}
	if l0 == -842150451 {
		goto n
	}
	if l0 == -572662307 {
		goto n
	}
	if l0 == -33686019 {
		goto n
	}
	if 4294967039 < uint32(l0) {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(am) < 256 {
		goto n
	}
	if am == -842150451 {
		goto n
	}
	if am == -572662307 {
		goto n
	}
	if am == -33686019 {
		goto n
	}
	if uint32(am) < 4294967040 {
		goto ax
	}
n:
	*(*int32)(unsafe.Add(a, uint32(P))) = l0
	f9 = Fn9489(m, u, 17035940, P)
	a = m.M
ay:
	gc = Fn9475(m, u)
	a = m.M
	cf = 16930281
	Fn5245(m, cf, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if uint32(av) <= 255 {
		goto H
	}
	if uint32(av) < 65536 {
		goto az
	}
	fM = m.G0
	O = fM - 80
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+68)) = 669
	*(*int32)(unsafe.Add(a, uint32(O)+64)) = 16937790
	t = *(*int32)(unsafe.Add(a, _consts[91]))
	fN = Fn9489(m, t, 17032171, O+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+48)) = 16780708
	fO = Fn9489(m, t, 17032007, O+48)
	a = m.M
	fP = Fn9475(m, t)
	a = m.M
	fQ = Fn9501(m, 16929485, 16, 1, t)
	a = m.M
	fR = Fn9475(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 16968822
	fS = Fn9489(m, t, 16835000, O+16)
	a = m.M
	fT = Fn9492(m, 10, t)
	a = m.M
	fU = Fn9475(m, t)
	a = m.M
	if uint32(l0) < 256 {
		goto o
	}
	if l0 == -842150451 {
		goto o
	}
	if l0 == -572662307 {
		goto o
	}
	if l0 == -33686019 {
		goto o
	}
	if 4294967039 < uint32(l0) {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(al) < 256 {
		goto o
	}
	if al == -842150451 {
		goto o
	}
	if al == -572662307 {
		goto o
	}
	if al == -33686019 {
		goto o
	}
	if uint32(al) < 4294967040 {
		goto aA
	}
o:
	*(*int32)(unsafe.Add(a, uint32(O))) = l0
	fV = Fn9489(m, t, 17035940, O)
	a = m.M
aB:
	fY = Fn9475(m, t)
	a = m.M
	cd = 16930281
	Fn5245(m, cd, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if aq != 0 {
		goto aC
	}
	if uint32(ao) <= 127 {
		goto aD
	}
	if uint32(ao) < 256 {
		goto C
	}
	e8 = m.G0
	K = e8 - 80
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+68)) = 662
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = 16937790
	q = *(*int32)(unsafe.Add(a, _consts[91]))
	e9 = Fn9489(m, q, 17032171, K+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = 16780708
	fa = Fn9489(m, q, 17032007, K+48)
	a = m.M
	fb = Fn9475(m, q)
	a = m.M
	fc = Fn9501(m, 16929485, 16, 1, q)
	a = m.M
	fd = Fn9475(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 16981427
	fe = Fn9489(m, q, 16835000, K+16)
	a = m.M
	ff = Fn9492(m, 10, q)
	a = m.M
	fg = Fn9475(m, q)
	a = m.M
	if uint32(l0) < 256 {
		goto p
	}
	if l0 == -842150451 {
		goto p
	}
	if l0 == -572662307 {
		goto p
	}
	if l0 == -33686019 {
		goto p
	}
	if 4294967039 < uint32(l0) {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(ai) < 256 {
		goto p
	}
	if ai == -842150451 {
		goto p
	}
	if ai == -572662307 {
		goto p
	}
	if ai == -33686019 {
		goto p
	}
	if uint32(ai) < 4294967040 {
		goto aE
	}
p:
	*(*int32)(unsafe.Add(a, uint32(K))) = l0
	fh = Fn9489(m, q, 17035940, K)
	a = m.M
aF:
	fk = Fn9475(m, q)
	a = m.M
	b7 = 16930281
	Fn5245(m, b7, b7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	switch R + -1 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
	bP = b & 3
	bQ = 0
	if uint32(b) < 4 {
		bX = bQ
		bY = bQ
		goto aI
	}
	bR = 0
	aP = bR
	ae = H
	bS = bR
aJ:
	bT = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	bU = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(aP) < uint32(bW) {
		goto aK
	}
	aQ = aP
aL:
	if uint32(aQ) < uint32(bV) {
		goto aM
	}
	aR = aQ
aN:
	if uint32(aR) < uint32(bU) {
		goto aO
	}
	aS = aR
aP:
	if uint32(aS) < uint32(bT) {
		goto aQ
	}
	au = aS
aR:
	aT = bS + 4
	if b&2147483644 != aT {
		aP = au
		ae = ae + 16
		bS = aT
		goto aJ
	}
	if bP == 0 {
		af = au
		goto z
	}
	bX = au
	bY = aT
aI:
	bZ = bP
	aU = bX
	aV = H + bY<<2
aS:
	b0 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if uint32(aU) < uint32(b0) {
		goto aT
	}
	aW = aU
aU:
	b1 = bZ + -1
	if b1 != 0 {
		bZ = b1
		aU = aW
		aV = aV + 4
		goto aS
	}
	af = aW
	goto z
aG:
	bD = b & 3
	bE = 0
	if uint32(b) < 4 {
		bK = bE
		bL = bE
		goto aV
	}
	bF = 0
	aG = bF
	aH = bF
aW:
	as = H + aH
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(as+3))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(as+2))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(as+1))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if uint32(aG) < uint32(bJ) {
		goto aX
	}
	aI = aG
aY:
	if uint32(aI) < uint32(bI) {
		goto aZ
	}
	aJ = aI
a0:
	if uint32(aJ) < uint32(bH) {
		goto a1
	}
	aK = aJ
a2:
	if uint32(aK) < uint32(bG) {
		goto a3
	}
	at = aK
a4:
	aL = aH + 4
	if b&2147483644 != aL {
		aG = at
		aH = aL
		goto aW
	}
	if bD == 0 {
		ao = at
		goto v
	}
	bK = at
	bL = aL
aV:
	bM = bD
	aM = bK
	aN = H + bL
a5:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32(aM) < uint32(bN) {
		goto a6
	}
	aO = aM
a7:
	bO = bM + -1
	if bO != 0 {
		bM = bO
		aM = aO
		aN = aN + 1
		goto a5
	}
	ao = aO
	goto v
aH:
	bq = b & 3
	br = 0
	if uint32(b) < 4 {
		by = br
		bz = br
		goto a8
	}
	bs = 0
	ay = bs
	ad = H
	bt = bs
a9:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ad+6))))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(ad+4))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(ad+2))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if uint32(ay) < uint32(bx) {
		goto ba
	}
	az = ay
bb:
	if uint32(az) < uint32(bw) {
		goto bc
	}
	aA = az
bd:
	if uint32(aA) < uint32(bv) {
		goto be
	}
	aB = aA
bf:
	if uint32(aB) < uint32(bu) {
		goto bg
	}
	ar = aB
bh:
	aC = bt + 4
	if b&2147483644 != aC {
		ay = ar
		ad = ad + 8
		bt = aC
		goto a9
	}
	if bq == 0 {
		av = ar
		goto w
	}
	by = ar
	bz = aC
a8:
	bA = bq
	aD = by
	aE = H + bz<<1
bi:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if uint32(aD) < uint32(bB) {
		goto bj
	}
	aF = aD
bk:
	bC = bA + -1
	if bC != 0 {
		bA = bC
		aD = aF
		aE = aE + 2
		goto bi
	}
	av = aF
	goto w
ba:
	az = bx
	goto bb
bc:
	aA = bw
	goto bd
be:
	aB = bv
	goto bf
bg:
	ar = bu
	goto bh
bj:
	aF = bB
	goto bk
aX:
	aI = bJ
	goto aY
aZ:
	aJ = bI
	goto a0
a1:
	aK = bH
	goto a2
a3:
	at = bG
	goto a4
a6:
	aO = bN
	goto a7
aK:
	aQ = bW
	goto aL
aM:
	aR = bV
	goto aN
aO:
	aS = bU
	goto aP
aQ:
	au = bT
	goto aR
aT:
	aW = b0
	goto aU
L:
	eV = m.G0
	J = eV - 80
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+68)) = 672
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = 16937790
	p = *(*int32)(unsafe.Add(a, _consts[91]))
	eW = Fn9489(m, p, 17032171, J+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+48)) = 16780708
	eX = Fn9489(m, p, 17032007, J+48)
	a = m.M
	eY = Fn9475(m, p)
	a = m.M
	eZ = Fn9501(m, 16929485, 16, 1, p)
	a = m.M
	e0 = Fn9475(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 16983920
	e1 = Fn9489(m, p, 16835000, J+16)
	a = m.M
	e2 = Fn9492(m, 10, p)
	a = m.M
	e3 = Fn9475(m, p)
	a = m.M
	if uint32(l0) < 256 {
		goto q
	}
	if l0 == -842150451 {
		goto q
	}
	if l0 == -572662307 {
		goto q
	}
	if l0 == -33686019 {
		goto q
	}
	if 4294967039 < uint32(l0) {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(ah) < 256 {
		goto q
	}
	if ah == -842150451 {
		goto q
	}
	if ah == -572662307 {
		goto q
	}
	if ah == -33686019 {
		goto q
	}
	if uint32(ah) < 4294967040 {
		goto bl
	}
q:
	*(*int32)(unsafe.Add(a, uint32(J))) = l0
	e4 = Fn9489(m, p, 17035940, J)
	a = m.M
bm:
	e7 = Fn9475(m, p)
	a = m.M
	b5 = 16930281
	Fn5245(m, b5, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eU = *(*int32)(unsafe.Add(a, uint32(H+b<<2)))
	aX = eU
	goto x
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(ag+84)))
	eR = Fn9480(m, o)
	a = m.M
	Fn5769(m, eR, l0+(b2<<17>>31-base.B2i32(b2&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	eS = Fn9492(m, 10, o)
	a = m.M
	goto O
bl:
	b4 = *(*int32)(unsafe.Add(a, uint32(ah+84)))
	e5 = Fn9480(m, p)
	a = m.M
	Fn5769(m, e5, l0+(b4<<17>>31-base.B2i32(b4&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	e6 = Fn9492(m, 10, p)
	a = m.M
	goto bm
aD:
	fz = m.G0
	N = fz - 80
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+68)) = 661
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = 16937790
	s = *(*int32)(unsafe.Add(a, _consts[91]))
	fA = Fn9489(m, s, 17032171, N+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = 16780708
	fB = Fn9489(m, s, 17032007, N+48)
	a = m.M
	fC = Fn9475(m, s)
	a = m.M
	fD = Fn9501(m, 16929485, 16, 1, s)
	a = m.M
	fE = Fn9475(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 16980398
	fF = Fn9489(m, s, 16835000, N+16)
	a = m.M
	fG = Fn9492(m, 10, s)
	a = m.M
	fH = Fn9475(m, s)
	a = m.M
	if uint32(l0) < 256 {
		goto r
	}
	if l0 == -842150451 {
		goto r
	}
	if l0 == -572662307 {
		goto r
	}
	if l0 == -33686019 {
		goto r
	}
	if 4294967039 < uint32(l0) {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(ak) < 256 {
		goto r
	}
	if ak == -842150451 {
		goto r
	}
	if ak == -572662307 {
		goto r
	}
	if ak == -33686019 {
		goto r
	}
	if uint32(ak) < 4294967040 {
		goto bn
	}
r:
	*(*int32)(unsafe.Add(a, uint32(N))) = l0
	fI = Fn9489(m, s, 17035940, N)
	a = m.M
bo:
	fL = Fn9475(m, s)
	a = m.M
	cb = 16930281
	Fn5245(m, cb, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(H+b))))
	aX = fy
	goto x
aC:
	if uint32(ao) < 128 {
		goto C
	}
	fl = m.G0
	L = fl - 80
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+68)) = 665
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = 16937790
	r = *(*int32)(unsafe.Add(a, _consts[91]))
	fm = Fn9489(m, r, 17032171, L+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = 16780708
	fn = Fn9489(m, r, 17032007, L+48)
	a = m.M
	fo = Fn9475(m, r)
	a = m.M
	fp = Fn9501(m, 16929485, 16, 1, r)
	a = m.M
	fq = Fn9475(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 16980413
	fr = Fn9489(m, r, 16835000, L+16)
	a = m.M
	fs = Fn9492(m, 10, r)
	a = m.M
	ft = Fn9475(m, r)
	a = m.M
	if uint32(l0) < 256 {
		goto s
	}
	if l0 == -842150451 {
		goto s
	}
	if l0 == -572662307 {
		goto s
	}
	if l0 == -33686019 {
		goto s
	}
	if 4294967039 < uint32(l0) {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(aj) < 256 {
		goto s
	}
	if aj == -842150451 {
		goto s
	}
	if aj == -572662307 {
		goto s
	}
	if aj == -33686019 {
		goto s
	}
	if uint32(aj) < 4294967040 {
		goto bp
	}
s:
	*(*int32)(unsafe.Add(a, uint32(L))) = l0
	fu = Fn9489(m, r, 17035940, L)
	a = m.M
bq:
	fx = Fn9475(m, r)
	a = m.M
	b9 = 16930281
	Fn5245(m, b9, b9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	b6 = *(*int32)(unsafe.Add(a, uint32(ai+84)))
	fi = Fn9480(m, q)
	a = m.M
	Fn5769(m, fi, l0+(b6<<17>>31-base.B2i32(b6&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	fj = Fn9492(m, 10, q)
	a = m.M
	goto aF
bp:
	b8 = *(*int32)(unsafe.Add(a, uint32(aj+84)))
	fv = Fn9480(m, r)
	a = m.M
	Fn5769(m, fv, l0+(b8<<17>>31-base.B2i32(b8&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	fw = Fn9492(m, 10, r)
	a = m.M
	goto bq
bn:
	ca = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	fJ = Fn9480(m, s)
	a = m.M
	Fn5769(m, fJ, l0+(ca<<17>>31-base.B2i32(ca&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	fK = Fn9492(m, 10, s)
	a = m.M
	goto bo
az:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(H+b<<1))))
	aX = fZ
	goto x
aA:
	cc = *(*int32)(unsafe.Add(a, uint32(al+84)))
	fW = Fn9480(m, t)
	a = m.M
	Fn5769(m, fW, l0+(cc<<17>>31-base.B2i32(cc&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	fX = Fn9492(m, 10, t)
	a = m.M
	goto aB
ax:
	ce = *(*int32)(unsafe.Add(a, uint32(am+84)))
	ga = Fn9480(m, u)
	a = m.M
	Fn5769(m, ga, l0+(ce<<17>>31-base.B2i32(ce&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	gb = Fn9492(m, 10, u)
	a = m.M
	goto ay
I:
	cg = *(*int32)(unsafe.Add(a, uint32(an+84)))
	gn = Fn9480(m, v)
	a = m.M
	Fn5769(m, gn, l0+(cg<<17>>31-base.B2i32(cg&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	gp = Fn9492(m, 10, v)
	a = m.M
	goto J
}
func Fn3339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, a8, b, a9, A, ba, bb, bc, bd, be, bf, bg, v, R, S, bh int32
	var bi, bj, bk, bl, w, T, U, B, V, bm, W, X, i, Y, C, Z int32
	var D, bn, bo, q, bp, E, aa, ab, ac, bq, br, bs, bt, bu, j, ad int32
	var ae, bv, af, bw, ag, bx, ah, by, ai, bz, aj, bA, ak, bB, al, bC int32
	var bD, bE, bF, bG, bH, am, an, ao, F, r, ap, s, aq, bI, G, bJ int32
	var k, ar, H, as, at, au, I, t, x, y, z, n, bK, bL, bM, f int32
	var bN, av, aw, bO, bP, J, bQ, bR, bS, bT, g, ax, ay, bU, az, o int32
	var aA, bV, aB, aC, aD, aE, l, bW, bX, bY, e, K, aF, aG, aH, aI int32
	var L, aJ, bZ, aK, aL, b0, b1, b2, aM, aN, h, u, N, aO, aP, aQ int32
	var b3, d, aR, b4, b5, b6, b7, aS, aT, aU, aV, aW, aX, b8, O, aY int32
	var aZ, a0, P, a1, b9, a2, a3, a4, p, a5, a6, a7, c int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	_ = b7
	Q = 0
	a8 = m.G0
	b = a8 - 64
	m.G0 = b
	if l2|l3 == Q {
		goto b
	}
	a9 = 0
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	ba = Fn5310(m, A)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	if bb == a9 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[92])))
	if bc == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A+3724)))
	if bd != 0 {
		goto b
	}
	if l2 == 0 {
		goto e
	}
	be = Fn9534(m, l2, 16980459)
	a = m.M
	if be == 0 {
		goto e
	}
	bf = Fn9534(m, l2, 16980318)
	a = m.M
	if bf == 0 {
		goto e
	}
	bg = Fn9534(m, l2, 16873669)
	a = m.M
	if bg == 0 {
		goto e
	}
	v = Fn4105(m, l2)
	a = m.M
	if v != 0 {
		goto s
	}
	B = -1
j:
	if B < 0 {
		c = Q
		goto a
	}
	if l1 != 0 {
		goto t
	}
	c = 19697544
a:
	m.G0 = b + 64
	return c
b:
	B = 0
	goto j
e:
	if l3 == 0 {
		goto b
	}
	bh = Fn9534(m, l3, 16795051)
	a = m.M
	if bh == 0 {
		goto b
	}
	bi = Fn9534(m, l3, 16892375)
	a = m.M
	if bi == 0 {
		goto b
	}
	bj = Fn9534(m, l3, 16913575)
	a = m.M
	if bj == 0 {
		goto b
	}
	bk = Fn9534(m, l3, 16895008)
	a = m.M
	if bk == 0 {
		goto b
	}
	bl = Fn9534(m, l3, 16806747)
	a = m.M
	if bl == 0 {
		goto b
	}
	w = Fn4125(m, l3)
	a = m.M
	if w != 0 {
		goto u
	}
	B = -1
	goto j
s:
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = S
	if S != 0 {
		goto e
	}
	Fn2323(m, v)
	a = m.M
	goto e
u:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U != 0 {
		goto b
	}
	Fn2323(m, w)
	a = m.M
	goto b
t:
	if l2 == 0 {
		V = 0
		bm = Fn3308(m, l0, l1, base.B2i32(l3 == V), l3, V)
		a = m.M
		c = bm
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if W != 0 {
		goto v
	}
	ac = b + 9
w:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if br != 117 {
		goto f
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if bs&255 != 116 {
		goto f
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if bt&255 != 102 {
		goto f
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if j == 95 {
		goto x
	}
	ad = j
y:
	switch ad&255 + -49 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 7:
		goto B
	}
c:
	o = 0
	aA = b + 20
	if aA != 0 {
		goto C
	}
	bV = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, bV, 16890042)
	a = m.M
	aE = -1
D:
	if aE < 0 {
		c = o
		goto a
	}
	l = b + 20
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if bW != 0 {
		goto E
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bY, 16965505)
	a = m.M
	h = bX
k:
	if h == 0 {
		c = o
		goto a
	}
	u = Fn4120(m, l2, 17021003)
	a = m.M
	if u != 0 {
		goto F
	}
	d = 0
G:
	if d == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aR+87))))
	if b4&16 != 0 {
		goto H
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b5
	b6 = *(*int32)(unsafe.Add(a, _consts[7]))
	b7 = Fn4454(m, b6, 16818839, b)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto g
	}
	Fn2323(m, d)
	a = m.M
g:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		c = o
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		c = o
		goto a
	}
	Fn2323(m, h)
	a = m.M
	c = o
	goto a
v:
	X = b + 19
	i = b + 9
	Y = W
	C = l2 + 1
	Z = 0
I:
	D = Y & 255
	if D == 46 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[93])))
	if bn&7 != 0 {
		goto l
	}
	E = i
	aa = 1
J:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ab != 0 {
		i = E
		Y = ab
		C = C + 1
		Z = aa
		goto I
	}
	ac = E
	goto w
l:
	if Z == 0 {
		q = i
		goto m
	}
	if i == b+9 {
		q = i
		goto m
	}
	if i == X {
		goto c
	}
	bo = 95
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bo)
	q = i + 1
m:
	if q == X {
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bp)
	E = q + 1
	aa = 0
	goto J
f:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+9))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(b+13))))
	if bD^1768125281|(bE^105) == 0 {
		goto K
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+9))
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(b+17))))
	if ca^7595711593743086453|cb != 0 {
		goto L
	}
K:
	bF = Fn3342(m, l0, l1, l3)
	a = m.M
	c = bF
	goto a
A:
	if j&255 == 95 {
		goto M
	}
	aj = 4
N:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b+9+aj))))
	if bA != 50 {
		goto c
	}
	if j&255 == 95 {
		goto O
	}
	ak = 5
P:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b+9+ak))))
	if bB != 0 {
		goto c
	}
	al = 0
	bC = Fn3341(m, l0, l1, l3, al, al)
	a = m.M
	c = bC
	goto a
z:
	if j&255 == 95 {
		goto Q
	}
	ag = 4
R:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b+9+ag))))
	if bx != 54 {
		goto c
	}
	if j&255 == 95 {
		goto S
	}
	ah = 5
T:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b+9+ah))))
	if by != 0 {
		goto c
	}
	ai = 0
	bz = Fn3340(m, l0, l1, l3, ai, ai)
	a = m.M
	c = bz
	goto a
B:
	if j&255 == 95 {
		goto U
	}
	ae = 4
V:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b+9+ae))))
	if bv != 0 {
		goto c
	}
	af = 0
	bw = Fn3308(m, l0, l1, base.B2i32(l3 == af), l3, af)
	a = m.M
	c = bw
	goto a
x:
	ad = bu
	goto y
U:
	ae = 5
	goto V
Q:
	ag = 5
	goto R
S:
	ah = 6
	goto T
M:
	aj = 5
	goto N
O:
	ak = 6
	goto P
L:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+9))
	bH = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bG^1769234796|(bH^3239529) == 0 {
		goto h
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+9))
	if cc == 13897201679098220 {
		goto h
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+9))
	ce = *(*int64)(unsafe.Add(a, uint32(b+12)))
	if cd^4122262848698020713|(ce^13896973169473631) == 0 {
		goto h
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+9))
	cg = int64(*(*uint16)(unsafe.Add(a, uint32(b+17))))
	if cf^6861574022856930153|(cg^49) != 0 {
		goto c
	}
h:
	if l1 != 1 {
		goto W
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	an = am & 255
	if am < 0 {
		goto X
	}
	ao = an*24 + 19724404
Y:
	c = ao
	goto a
W:
	F = l0 + l1
	r = l0
Z:
	ap = 127
	if uint32(F) <= uint32(r) {
		k = ap
		goto n
	}
	if r&3 == 0 {
		goto aa
	}
	G = r
ab:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if -1 < bJ {
		r = G + 1
		goto Z
	}
ac:
	k = 255
n:
	if l1 != 0 {
		goto ad
	}
	g = 19697544
d:
	if g != 0 {
		goto ae
	}
	c = 0
	goto a
X:
	ao = an<<5 + 19723380
	goto Y
aa:
	s = r
af:
	aq = s + 4
	if uint32(F) < uint32(aq) {
		goto ag
	}
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if bI&-2139062144 == 0 {
		s = aq
		goto af
	}
	goto ac
ag:
	if s == F {
		k = ap
		goto n
	}
	G = s
	goto ab
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if ax&32 == 0 {
		goto ah
	}
	if ax&64 != 0 {
		goto ai
	}
	ay = 28
aj:
	az = g + ay
ak:
	if l1 == 0 {
		c = g
		goto a
	}
	base.MemoryCopy(m, az, l0, l1)
	c = g
	goto a
ad:
	if 128 <= uint32(k) {
		goto al
	}
	ar = 1
	t = 20
	x = ar
	y = 0
	z = 64
	n = ar
i:
	if -1 < l1 {
		goto am
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bL, 16782917)
	a = m.M
	g = bK
	goto d
an:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bT, 16782867)
	a = m.M
	g = bS
	goto d
al:
	H = 28
	if !(256 <= uint32(k)) {
		as = 1
		at = 0
		t = H
		x = as
		y = at
		z = at
		n = as
		goto i
	}
	if !(65536 <= uint32(k)) {
		au = 0
		t = H
		x = au
		y = 1
		z = au
		n = 2
		goto i
	}
	if 1114112 <= uint32(k) {
		goto an
	}
	I = 0
	t = H
	x = I
	y = I
	z = I
	n = 4
	goto i
am:
	if !(uint32(l1) < uint32(int32(uint32(t^2147483647)>>(uint(base.I32_ctz(n))%32)))) {
		bM = Fn4493(m)
		a = m.M
		g = bM
		goto d
	}
	f = Fn2589(m, t+n*(l1+1))
	a = m.M
	if f == 0 {
		bN = Fn4493(m)
		a = m.M
		g = bN
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19646544
	av = *(*int32)(unsafe.Add(a, _consts[95]))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = av + 1
ao:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l1
	aw = f + 16
	bO = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bO&-256 | n<<2 | z | 32
	if !(127 < uint32(k)) {
		bP = 0
		*(*uint8)(unsafe.Add(a, uint32(f+20+l1))) = uint8(bP)
		g = f
		goto d
	}
	J = f + 28
	if x != 0 {
		bQ = 0
		*(*uint8)(unsafe.Add(a, uint32(J+l1))) = uint8(bQ)
		*(*int64)(unsafe.Add(a, uint32(f+20))) = 0
		g = f
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f+20))) = 0
	if y != 0 {
		bR = 0
		*(*uint16)(unsafe.Add(a, uint32(J+l1<<1))) = uint16(bR)
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(J+l1<<2))) = 0
	g = f
	goto d
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(g+28)))
	az = bU
	goto ak
ai:
	ay = 20
	goto aj
C:
	*(*int32)(unsafe.Add(a, uint32(aA))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 1
	aB = b + 28
	*(*int32)(unsafe.Add(a, uint32(aB))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+24))) = o
	aC = b + 32
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+40))) = aD
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 16974846
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aC
	*(*int32)(unsafe.Add(a, uint32(b+48))) = -1 & aB
	aE = 0
	goto D
E:
	e = Fn4588(m, 19616524)
	a = m.M
	if e == 0 {
		h = 0
		goto k
	}
	K = 0
	aF = *(*int32)(unsafe.Add(a, _consts[11]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+3836)))
	aH = aG + 4
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	L = e + -8
	*(*int32)(unsafe.Add(a, uint32(aI))) = L
	aJ = e + -4
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI | bZ&3
	aK = e + 20
	*(*int32)(unsafe.Add(a, uint32(aK))) = K
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 0
	aL = aF + 3824
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aG
	*(*int32)(unsafe.Add(a, uint32(aH))) = L
	ch = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(e+48))) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(e+32))) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e+24))) = cl
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(e+56))) = b1
	*(*int32)(unsafe.Add(a, uint32(aK))) = K
	b2 = Fn2162(m, e, K)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto o
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto o
	}
	Fn2323(m, e)
	a = m.M
o:
	h = b2
	goto k
H:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto p
	}
	Fn2323(m, h)
	a = m.M
p:
	b8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch b8 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
		c = d
		goto a
	}
F:
	N = *(*int32)(unsafe.Add(a, uint32(u+20)))
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aO {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aO + 1
ar:
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto q
	}
	Fn2323(m, u)
	a = m.M
q:
	b3 = Fn4119(m, h, N, l2, l3)
	a = m.M
	d = b3
	goto G
r:
	Fn2323(m, d)
	a = m.M
	c = a7
	goto a
aq:
	P = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if P&28 == 4 {
		goto as
	}
	c = d
	goto a
ap:
	O = 19697544
	if d == O {
		c = O
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		c = O
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	a0 = 19697544
	if aZ == 0 {
		a7 = a0
		goto r
	}
	c = a0
	goto a
as:
	if P&32 == 0 {
		goto at
	}
	if P&64 != 0 {
		goto au
	}
	a1 = 28
av:
	a2 = d + a1
aw:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	a4 = a3 & 255
	if a3 < 0 {
		goto ax
	}
	p = a4*24 + 19724404
ay:
	if d == p {
		c = p
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		c = p
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		c = p
		goto a
	}
	a7 = p
	goto r
at:
	b9 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	a2 = b9
	goto aw
au:
	a1 = 20
	goto av
ax:
	p = a4<<5 + 19723380
	goto ay
}
func Fn3341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, a3, b, R, a4, y, al, am, an, S, z, t, u, ao, v, T int32
	var U, a5, a6, a7, a8, ap, A, aq, ar, as, a9, at, au, av, aw, ax int32
	var n, B, o, C, D, g, p, h, E, V, W, ba, bb, bc, ay, bd int32
	var q, az, aA, X, i, F, Y, Z, be, bf, bg, aB, bh, r, aC, aD int32
	var aa, j, G, bi, bj, bk, aE, ab, aF, ac, k, H, bl, bm, bn, aG int32
	var ad, aH, ae, d, c, e, bo, aI, I, aJ, bp, bq, br, bs, s, af int32
	var bt, bu, ag, bv, aK, ah, ai, bw, J, aL, K, aM, aN, aO, aP, bx int32
	var L, aQ, aR, N, aS, aT, aj, f, ak, aU, aV, by, aW, bz, bA, aX int32
	var aY, aZ, a0, bB, O, w, P, a1, a2, l int32
	var Q int64
	x = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	R = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if l3 == x {
		y = x
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = a4
s:
	if l1 < 4 {
		t = l0
		u = y
		goto d
	}
	if y != 0 {
		t = l0
		u = y
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al != 65279 {
		goto t
	}
	am = -1
u:
	an = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	S = an
	z = am
v:
	if l3 == 0 {
		t = S
		u = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = z
	t = S
	u = z
d:
	if t != R {
		goto w
	}
	ao = 19697544
	if l4 == 0 {
		l = ao
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	l = ao
b:
	m.G0 = b + 64
	return l
t:
	if al != -131072 {
		S = l0
		z = 0
		goto v
	}
	am = 1
	goto u
w:
	v = b + 16
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(v))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 127
	T = R - t
	U = base.I32_div_s(T+3, int32(4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(a5) < 127 {
		goto x
	}
	if uint32(T+6) < 7 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a6-a7 < U {
		goto m
	}
e:
	if u < 1 {
		goto y
	}
	as = 16913599
f:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(a9+16)))
	if at&64 != 0 {
		n = 127
		goto z
	}
	au = 2
	av = int32(uint32(at)>>(uint(au)%32)) & 7
	if av == au {
		goto A
	}
	aw = 1114111
B:
	if av == 1 {
		goto C
	}
	ax = aw
D:
	n = ax
z:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B-o < 4 {
		I = o
		goto n
	}
	C = B + -4
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if u < 1 {
		goto E
	}
	if D == 1 {
		goto F
	}
	h = o
	E = g
	V = p + g<<2
	W = p + g<<1
G:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	ay = ba<<16 | bb<<24 | bc<<8
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	q = ay | bd
	if uint32(n) < uint32(q) {
		d = h
		c = q
		e = E
		goto a
	}
	if ay&-2048 == 55296 {
		d = h
		c = q
		e = E
		goto a
	}
	if D != 2 {
		goto H
	}
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(q)
I:
	az = 4
	aA = E + 1
	X = h + az
	if uint32(X) <= uint32(C) {
		h = X
		E = aA
		V = V + az
		W = W + 2
		goto G
	}
	d = X
	c = q
	e = aA
a:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if c&-2048 != 55296 {
		goto J
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = d - bo
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	ah = aI + 4
	ai = 17018927
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	bw = Fn3347(m, l2, b+4, as, ai, b+60, b+8, b+56, b+52, b, b+12, b+16)
	a = m.M
	if bw == 0 {
		goto f
	}
K:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = b + 16
	K = *(*int32)(unsafe.Add(a, uint32(aL)))
	if K == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aN
	if aN != 0 {
		goto g
	}
	Fn2323(m, K)
	a = m.M
g:
	if J == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aP
	if aP != 0 {
		goto c
	}
	Fn2323(m, J)
	a = m.M
c:
	w = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P == w {
		l = w
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		l = w
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	if a2 != 0 {
		l = w
		goto b
	}
	Fn2323(m, P)
	a = m.M
	l = w
	goto b
m:
	a8 = Fn3247(m, b+16, U, 127)
	a = m.M
	if a8 != -1 {
		goto e
	}
	ap = b + 16
	A = *(*int32)(unsafe.Add(a, uint32(ap)))
	if A == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto h
	}
	Fn2323(m, A)
	a = m.M
h:
	goto c
x:
	if uint32(T+6) < 7 {
		goto e
	}
	goto m
y:
	as = 16905275
	goto f
p:
	if l4 == 0 {
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l4))) = I - bx
L:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aR
	if aR != 0 {
		goto i
	}
	Fn2323(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aT
	if aT != 0 {
		goto j
	}
	Fn2323(m, N)
	a = m.M
j:
	aj = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if ak != 0 {
		goto M
	}
	if f == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto k
	}
	Fn2323(m, f)
	a = m.M
k:
	by = Fn3290(m)
	a = m.M
	O = by
l:
	l = O
	goto b
A:
	aw = 65535
	goto B
C:
	ax = 255
	goto D
N:
	if 1114111 < uint32(c) {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bp) < uint32(c) {
		goto P
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < bq-e {
		s = e
		goto Q
	}
P:
	br = Fn3247(m, b+16, 1, c)
	a = m.M
	if br < 0 {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s = bs
Q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch bt + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(af+s<<2))) = c
	ag = s
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 1
	goto f
n:
	if l4 != 0 {
		goto p
	}
	if I == B {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I - aJ
	ah = B - aJ
	ai = 16939410
	goto o
F:
	k = o
	H = g
T:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	ad = bl<<16 | bm<<24 | bn<<8 | aG
	if uint32(n) < uint32(ad) {
		d = k
		c = ad
		e = H
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(p+H))) = uint8(aG)
	aH = H + 1
	ae = k + 4
	if uint32(ae) <= uint32(C) {
		k = ae
		H = aH
		goto T
	}
	d = ae
	c = ad
	e = aH
	goto a
E:
	if D == 1 {
		goto U
	}
	i = o
	F = g
	Y = p + g<<2
	Z = p + g<<1
V:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	aB = be<<16 | bf<<24 | bg<<8
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	r = aB | bh
	if uint32(n) < uint32(r) {
		d = i
		c = r
		e = F
		goto a
	}
	if aB&-2048 == 55296 {
		d = i
		c = r
		e = F
		goto a
	}
	if D != 2 {
		goto W
	}
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(r)
X:
	aC = 4
	aD = F + 1
	aa = i + aC
	if uint32(aa) <= uint32(C) {
		i = aa
		F = aD
		Y = Y + aC
		Z = Z + 2
		goto V
	}
	d = aa
	c = r
	e = aD
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	goto I
U:
	j = o
	G = g
Y:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ab = bi<<16 | bj<<24 | bk<<8 | aE
	if uint32(n) < uint32(ab) {
		d = j
		c = ab
		e = G
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(p+G))) = uint8(aE)
	aF = G + 1
	ac = j + 4
	if uint32(ac) <= uint32(C) {
		j = ac
		G = aF
		goto Y
	}
	d = ac
	c = ab
	e = aF
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(Y))) = r
	goto X
J:
	if uint32(n) < uint32(c) {
		goto N
	}
	I = d
	goto n
O:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aK = d - bv
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	ah = aK + 4
	ai = 17018984
	goto o
S:
	*(*uint16)(unsafe.Add(a, uint32(af+s<<1))) = uint16(c)
	ag = s
	goto q
R:
	*(*uint8)(unsafe.Add(a, uint32(af+s))) = uint8(c)
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ag = bu
	goto q
M:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = aW
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+49))))
	if bz != aW {
		O = f
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bA != ak {
		goto Z
	}
	a0 = f
aa:
	bB = Fn3295(m, a0)
	a = m.M
	O = bB
	goto l
Z:
	aX = Fn3296(m, f, ak)
	a = m.M
	if aX != 0 {
		a0 = aX
		goto aa
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto r
	}
	Fn2323(m, f)
	a = m.M
r:
	O = 0
	goto l
}
func Fn3359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var q, bg, f, bh, bi, as, b, I, bj, bk, at, J, K, l, L, au int32
	var N, av, c, e, O, p, j, bl, bm, aw, bn, bo, bp, bq, br, bs int32
	var bt, ax, P, n, Q, ay, R, S, T, bu, az, d, U, V, aA, aB int32
	var bv, bw, aC, bx, W, X, aD, k, r, aE, Y, Z, s, t, by, aF int32
	var aG, bz, aa, bA, ab, bB, bC, aH, bD, aI, aJ, bE, bF, bG, bH, u int32
	var ac, ad, aK, aL, aM, aN, ae, o, g, af, ag, bI, bJ, ah, aO, bK int32
	var ai, bL, bM, aj, ak, bN, bO, aP, aQ, bP, bQ, aR, aS, aT, bR, bS int32
	var al, v, am, bT, bU, an, aU, bV, ao, bW, bX, ap, w, aV, aW, bY int32
	var aX, aY, bZ, b0, b1, x, aZ, a0, y, a1, a2, z, b2, b3, a3, a4 int32
	var aq, A, a5, a6, B, b4, b5, C, a7, a8, a9, D, ba, bb, h, i int32
	var ar, E, bc, bd, F, be, bf, G, H int32
	_, _ = bi, bR
	q = 0
	bg = m.G0
	f = bg - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	if l2 < 715827883 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = Fn1228(m, bh)
	a = m.M
	G = q
	H = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = G
	m.G0 = f + 16
	return H
B:
	as = 0
	b = Fn774(m, l2*3, as)
	a = m.M
	if b == 0 {
		G = q
		H = as
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if I == 0 {
		at = b
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bj == 0 {
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I+20)))
	J = bk
D:
	if l2 < 1 {
		ar = J
		goto o
	}
	K = b + 268
	l = b + 260
	L = l3
	au = J
	N = 0
E:
	av = N << 1
	c = au
	e = N
	O = l1 + 2 + av
	p = l1 + av
F:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if 127 < uint32(j) {
		goto G
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	x = c + 1
p:
	aZ = 2
	a0 = e + 1
	if a0 < l2 {
		c = x
		e = a0
		O = O + aZ
		p = p + aZ
		goto F
	}
	ar = x
o:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto e
	}
	Fn2323(m, E)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if F == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		goto f
	}
	Fn2323(m, F)
	a = m.M
f:
	G = ar
	H = b
	goto d
n:
	J = at
	goto D
C:
	at = I + 16
	goto n
H:
	ar = h
	goto o
a:
	if i < l2 {
		L = Q
		au = h
		N = i
		goto E
	}
	goto H
c:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto g
	}
	Fn2323(m, C)
	a = m.M
g:
	a9 = 0
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D == a9 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto h
	}
	Fn2323(m, D)
	a = m.M
h:
	G = a9
	H = 0
	goto d
q:
	if b == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if A == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		goto i
	}
	Fn2323(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[96])))
	if b4 != 0 {
		goto I
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[96]))) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[97]))) = b
J:
	goto c
s:
	if aq != 0 {
		h = aq
		i = d
		goto a
	}
	goto q
j:
	if b == 0 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if y == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto k
	}
	Fn2323(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
	if b2 != 0 {
		goto K
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96]))) = 1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[97]))) = b
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= a3 {
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
	goto c
G:
	if !(2047 < uint32(j)) {
		bl = j&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(bl)
		bm = int32(uint32(j)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bm)
		x = c + 2
		goto p
	}
	if j&63488 != 55296 {
		goto M
	}
	if L != 0 {
		Q = L
		goto N
	}
	aw = 1
	if l4 == 0 {
		P = aw
		goto l
	}
	bn = Fn9534(m, l4, 16795051)
	a = m.M
	if bn == 0 {
		P = aw
		goto l
	}
	bo = Fn9534(m, l4, 16895008)
	a = m.M
	if bo != 0 {
		goto O
	}
	n = 2
b:
	Q = n
N:
	ay = 0
	R = e + 1
	if l2 <= R {
		d = R
		U = ay
		goto u
	}
	S = R
	T = O
P:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if bu&63488 == 55296 {
		goto Q
	}
	d = S
	U = 1
u:
	*(*int32)(unsafe.Add(a, uint32(K))) = U
	switch Q + -2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	case 5:
		goto W
	default:
		ae = c
		o = e
	}
X:
	g = Fn3365(m, l4, f+12, 16980459, 16924332, l0, f+8, o, d, f+4)
	a = m.M
	if g == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if o <= af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	ag = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if ag == 0 {
		ah = b
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bI == 0 {
		goto Z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ag+20)))
	ah = bJ
v:
	aO = 0
	bK = Fn778(m, b, (o-af)*3)
	a = m.M
	if bK < aO {
		ak = aO
		goto aa
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if ai == 0 {
		aj = b
		goto w
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bL == 0 {
		goto ab
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ai+20)))
	aj = bM
w:
	ak = aj + (ae - ah)
aa:
	if ak != 0 {
		aP = ak
		goto x
	}
	goto j
M:
	aX = 63
	aY = 128
	bZ = j&aX | aY
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(bZ)
	b0 = int32(uint32(j)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b0)
	b1 = int32(uint32(j)>>6)&aX | aY
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(b1)
	x = c + 3
	goto p
l:
	n = P
	goto b
O:
	bp = Fn9534(m, l4, 16913575)
	a = m.M
	if bp == 0 {
		n = 3
		goto b
	}
	bq = Fn9534(m, l4, 16892375)
	a = m.M
	if bq == 0 {
		n = 4
		goto b
	}
	br = Fn9534(m, l4, 16913536)
	a = m.M
	if br == 0 {
		n = 5
		goto b
	}
	bs = Fn9534(m, l4, 16806747)
	a = m.M
	if bs == 0 {
		n = 6
		goto b
	}
	bt = Fn9534(m, l4, 16913553)
	a = m.M
	if bt != 0 {
		goto ac
	}
	ax = 7
ad:
	P = ax
	goto l
ac:
	ax = 8
	goto ad
ae:
	d = l2
	U = ay
	goto u
Q:
	az = S + 1
	if l2 != az {
		S = az
		T = T + 2
		goto P
	}
	goto ae
af:
	u = c
	ac = e
	ad = p
ag:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if aK&65408 != 56448 {
		ae = u
		o = ac
		goto X
	}
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aK)
	aL = 1
	aM = u + aL
	aN = ac + aL
	if d != aN {
		u = aM
		ac = aN
		ad = ad + 2
		goto ag
	}
	h = aM
	i = d
	goto a
W:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bG + (d-e)*-3
	bH = Fn3410(m, b, c, l0, e, d)
	a = m.M
	aq = bH
	goto s
U:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bE + (d-e)*-3
	bF = Fn3409(m, b, c, l0, e, d)
	a = m.M
	aq = bF
	goto s
ah:
	k = W
	r = l1 + X<<1
	aE = X
ai:
	Y = 2
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	s = 63
	t = 128
	by = Z&s | t
	*(*uint8)(unsafe.Add(a, uint32(k+Y))) = uint8(by)
	aF = 12
	aG = 224
	bz = int32(uint32(Z)>>(uint(aF)%32)) | aG
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bz)
	aa = 6
	bA = int32(uint32(Z)>>(uint(aa)%32))&s | t
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(bA)
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(r+Y))))
	bB = ab&s | t
	*(*uint8)(unsafe.Add(a, uint32(k+5))) = uint8(bB)
	bC = int32(uint32(ab)>>(uint(aF)%32)) | aG
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(bC)
	aH = 4
	bD = int32(uint32(ab)>>(uint(aa)%32))&s | t
	*(*uint8)(unsafe.Add(a, uint32(k+aH))) = uint8(bD)
	aI = k + aa
	aJ = aE + Y
	if d != aJ {
		k = aI
		r = r + aH
		aE = aJ
		goto ai
	}
	h = aI
	i = d
	goto a
S:
	aD = d - e
	if aD == 0 {
		goto aj
	}
	base.MemoryFill(m, c, int32(63), aD)
aj:
	h = c + d - e
	i = d
	goto a
V:
	if e < d {
		goto ak
	}
	h = c
	i = d
	goto a
R:
	if e < d {
		goto af
	}
	h = c
	i = d
	goto a
T:
	h = c
	i = d
	goto a
ak:
	if (d-e)&1 != 0 {
		goto al
	}
	W = c
	X = e
am:
	if d+-1 != e {
		goto ah
	}
	h = W
	i = d
	goto a
al:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	aA = 63
	aB = 128
	bv = V&aA | aB
	*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(bv)
	bw = int32(uint32(V)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bw)
	aC = 1
	bx = int32(uint32(V)>>6)&aA | aB
	*(*uint8)(unsafe.Add(a, uint32(c+aC))) = uint8(bx)
	W = c + 3
	X = e + aC
	goto am
x:
	aQ = g + 16
	bP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP+87))))
	if bQ&8 != 0 {
		al = aQ
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR&64 != 0 {
		goto an
	}
	aS = f + 8
	Fn3366(m, aS, 16980459, l0, o, d, 16924332)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 0 {
		goto ao
	}
	bR = Fn4126(m, aT)
	a = m.M
ao:
	goto j
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bN + (af-o)*-3
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(K))) = base.B2i32(bO < l2)
	aP = ae
	goto x
Z:
	ah = ag + 16
	goto v
ab:
	aj = ai + 16
	goto w
m:
	v = *(*int32)(unsafe.Add(a, uint32(g+8)))
	am = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if am == 0 {
		an = b
		goto y
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bT == 0 {
		goto ap
	}
	bU = *(*int32)(unsafe.Add(a, uint32(am+20)))
	an = bU
y:
	aU = 0
	bV = Fn778(m, b, v)
	a = m.M
	if bV < aU {
		w = aU
		goto aq
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if ao == 0 {
		ap = b
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bW == 0 {
		goto ar
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ao+20)))
	ap = bX
z:
	w = ap + (aP - an)
aq:
	if w == 0 {
		goto j
	}
	if v == 0 {
		goto as
	}
	base.MemoryCopy(m, w, al, v)
as:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto A
	}
	Fn2323(m, g)
	a = m.M
A:
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = w + v
	i = bY
	goto a
an:
	if aR&32 != 0 {
		al = g + 20
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g+28)))
	al = bS
	goto m
ap:
	an = am + 16
	goto y
ar:
	ap = ao + 16
	goto z
t:
	goto L
K:
	Fn2582(m, b)
	a = m.M
	goto t
r:
	goto J
I:
	Fn2582(m, b)
	a = m.M
	goto r
}
func Fn3427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var B, bM, bN, C, am, an, D, ao, E, n, bO, ap, o, g, h, bP int32
	var F, G, aq, ar, as, bQ, p, q, H, I, bR, J, K, at, L, bS int32
	var au, N, av, d, r, aw, ax, ay, az, aA, aB, O, s, P, aC, aD int32
	var aE, t, aF, Q, R, aG, aH, S, aI, aJ, aK, aL, aM, u, aN, aO int32
	var T, aP, b, i, bT, aQ, aR, bU, aS, aT, U, V, W, bV, bW, aU int32
	var aV, bX, aW, aX, aY, aZ, v, j, a0, a1, a2, a3, bY, a4, X, a5 int32
	var bZ, b0, w, a6, a7, a8, a9, Y, Z, ba, bb, x, b1, bc, k, bd int32
	var l, be, bf, bg, aa, ab, ac, bh, bi, y, z, bj, bk, bl, ad, bm int32
	var bn, bo, bp, ae, bq, br, e, bs, af, b2, bt, ag, ah, b3, b4, b5 int32
	var bu, bv, b6, bw, ai, bx, by, bz, bA, bB, bC, A, bD, bE, f, b7 int32
	var b8, bF, b9, ca, aj, ak, bG, bH, bI, bJ, al, cb, bK, bL, c int32
	B = -1
	if l1 < l3 {
		c = B
		goto a
	}
	if l5|l4 == 0 {
		c = B
		goto a
	}
	if 1 < l3 {
		goto j
	}
	if l3 != 1 {
		c = B
		goto a
	}
	switch l5 + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if l4 == 2147483647 {
		goto m
	}
	K = l0
	at = l1
	L = 0
n:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if bS != J&65535 {
		N = L
		goto f
	}
	au = L + 1
	if au != l4 {
		N = au
		goto f
	}
	return l4
a:
	return c
m:
	bz = 3
	bA = l1 & bz
	bB = 0
	if uint32(l1+-1) < uint32(bz) {
		bG = bB
		bH = bB
		goto o
	}
	bC = 0
	A = J & 65535
	bD = bC
	bE = bC
	f = l0
p:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	bF = 4
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(f+bF))))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(f+6))))
	aj = bE + base.B2i32(b7 == A) + base.B2i32(b8 == A) + base.B2i32(b9 == A) + base.B2i32(ca == A)
	ak = bD + bF
	if l1&-4 != ak {
		bD = ak
		bE = aj
		f = f + 8
		goto p
	}
	if bA == 0 {
		c = aj
		goto a
	}
	bG = ak
	bH = aj
o:
	bI = bH
	bJ = bA
	al = l0 + bG<<1
q:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	bK = bI + base.B2i32(cb == J&65535)
	bL = bJ + -1
	if bL != 0 {
		bI = bK
		bJ = bL
		al = al + 2
		goto q
	}
	c = bK
	goto a
j:
	if l5 == 2 {
		goto r
	}
	if l1 < 2500 {
		goto g
	}
	if uint32(l3) < 6 {
		goto g
	}
	if base.B2i32(uint32(l1) < 30000)&base.B2i32(uint32(l3) < 100) == 0 {
		goto s
	}
g:
	d = l3 + -1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l2+d<<1))))
	aw = 0
	if l3 == 2 {
		aG = aw
		aH = d
		S = aw
		goto t
	}
	ax = -2
	ay = 0
	az = r & 65535
	aA = ay
	aB = d
	O = l3 + ax
	s = l2
	P = ay
u:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aC == az {
		goto v
	}
	aD = aB
w:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	if aE == az {
		goto x
	}
	t = aD
y:
	aF = 1
	Q = int32(int64(aF<<(uint(aE)%32)) | int64(int32(int64(aF<<(uint(aC)%32))|int64(aA))))
	R = P + 2
	if d&ax != R {
		aA = Q
		aB = t
		O = O + -2
		s = s + 4
		P = R
		goto u
	}
	if d&1 == 0 {
		aK = Q
		aL = t
		goto z
	}
	aG = Q
	aH = t
	S = R
t:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l2+S<<1))))
	if aI == r&65535 {
		goto A
	}
	aJ = aH
B:
	aK = int32(int64(int32(1)<<(uint(aI)%32)) | int64(aG))
	aL = aJ
z:
	aM = 0
	u = l1 - l3
	if u < aM {
		a1 = aM
		goto C
	}
	aN = 1
	aO = int32(int64(aK) | int64(aN<<(uint(r)%32)))
	T = l0 + d<<(uint(aN)%32)
	aP = 0
	b = aP
	i = aP
D:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(T+b<<1))))
	if bT == r&65535 {
		goto E
	}
	aQ = b + 1
	if u < aQ {
		v = b
		j = i
		goto c
	}
	aR = 1
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(T+aQ<<(uint(aR)%32)))))
	if int32(uint32(aO)>>(uint(bU)%32))&aR != 0 {
		goto F
	}
	aS = l3
G:
	v = aS + b
	j = i
c:
	a0 = v + 1
	if a0 <= u {
		b = a0
		i = j
		goto D
	}
	a1 = j
C:
	if l5 != 0 {
		goto H
	}
	a2 = a1
I:
	return a2
l:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if l1 < 41 {
		q = l1
		goto b
	}
	am = C & 255
	if am == 0 {
		q = l1
		goto b
	}
	an = C & 65535
	D = l1
J:
	ao = D << 1
	E = 0
	if ao == E {
		o = E
		goto d
	}
	n = ao
K:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+n))))
	if bO == am&255 {
		goto L
	}
	ap = n + -1
	if ap == 0 {
		o = E
		goto d
	}
	n = ap
	goto K
k:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	bN = Fn3379(m, l0, l1, bM)
	a = m.M
	return bN
b:
	H = q << 1
M:
	if uint32(l0) < uint32(l0+H) {
		goto N
	}
	return -1
O:
	q = p
	goto b
P:
	g = o & -2
	h = (g - l0) >> 1
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if bP == an {
		c = h
		goto a
	}
	if D-h <= 40 {
		goto Q
	}
	p = h
R:
	if 40 < p {
		D = p
		goto J
	}
	goto O
S:
	if o != 0 {
		goto P
	}
	return -1
d:
	goto S
L:
	o = l0 + n + -1
	goto d
Q:
	if h < 41 {
		q = h
		goto b
	}
	F = g
	G = 0 - l0 + g
T:
	if uint32(F) <= uint32(g+-80) {
		goto U
	}
	aq = -2
	ar = G + aq
	as = F + aq
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if bQ != an {
		F = as
		G = ar
		goto T
	}
	return ar >> 1
U:
	p = G >> 1
	goto R
V:
	return I >> 1
N:
	I = H + -2
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(I+l0))))
	if bR != C&65535 {
		H = I
		goto M
	}
	goto V
f:
	av = at + -1
	if av != 0 {
		K = K + 2
		at = av
		L = N
		goto n
	}
	c = N
	goto a
r:
	bc = 1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	bd = bc << (uint(k) % 32)
	l = l3 + -1
	if l&bc != 0 {
		goto W
	}
	aa = l
	ab = bd
	ac = l
X:
	if l3 == 2 {
		bp = aa
		ae = ab
		goto Y
	}
	bh = aa
	bi = ab
	y = ac + 2
	z = ac<<1 + l2 + -2
Z:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(z+2))))
	if bj == k {
		goto aa
	}
	bk = bh
ab:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if bl == k {
		goto ac
	}
	ad = bk
ad:
	bm = 1
	bn = int32(int64(bm<<(uint(bl)%32)) | int64(int32(int64(bm<<(uint(bj)%32))|int64(bi))))
	bo = y + -2
	if 2 < bo {
		bh = ad
		bi = bn
		y = bo
		z = z + -4
		goto Z
	}
	bp = ad
	ae = bn
Y:
	bq = l1 - l3
	if 0 <= bq {
		goto ae
	}
	return -1
s:
	a3 = 2
	if uint32(int32(uint32(l1)>>(uint(a3)%32))) <= uint32(int32(uint32(l3)>>(uint(a3)%32))*3) {
		goto af
	}
	if l5 != 1 {
		goto ag
	}
	bY = m.G0
	a4 = 96
	X = bY - a4
	m.G0 = X
	a5 = X + 8
	Fn3514(m, l2, l3, a5)
	a = m.M
	bZ = Fn3515(m, l0, l1, a5)
	a = m.M
	m.G0 = X + a4
	return bZ
v:
	aD = O
	goto w
x:
	t = d + (P ^ -2)
	goto y
A:
	aJ = d + (S ^ -1)
	goto B
E:
	aT = 1
	U = aT
	V = l0 + b<<(uint(aT)%32)
	W = l2
ah:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if bV == bW {
		goto ai
	}
	if l3 == U {
		goto h
	}
	aU = b + 1
	if u < aU {
		goto aj
	}
	aV = 1
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(T+aU<<(uint(aV)%32)))))
	if int32(uint32(aO)>>(uint(bX)%32))&aV == 0 {
		aW = l3
		goto ak
	}
aj:
	aW = aL
ak:
	v = aW + b
	j = i
	goto c
F:
	aS = 0
	goto G
h:
	if l5 != 0 {
		c = b
		goto a
	}
	aZ = i + 1
	if aZ != l4 {
		goto al
	}
	return l4
ai:
	aX = 2
	aY = U + 1
	if l3 != aY {
		U = aY
		V = V + aX
		W = W + aX
		goto ah
	}
	goto h
al:
	v = b + d
	j = aZ
	goto c
H:
	a2 = -1
	goto I
af:
	b1 = Fn3513(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	return b1
ag:
	b0 = m.G0
	w = b0 - 96
	m.G0 = w
	a6 = w + 8
	Fn3514(m, l2, l3, a6)
	a = m.M
	a7 = Fn3515(m, l0, l1, a6)
	a = m.M
	if a7 != -1 {
		goto am
	}
	x = 0
e:
	m.G0 = w + 96
	return x
am:
	if l4 == 1 {
		x = l4
		goto e
	}
	a8 = 0
	a9 = a7
	Y = 1
an:
	Z = a8 + l3 + a9
	ba = Fn3515(m, l0+Z<<1, l1-Z, w+8)
	a = m.M
	if ba == -1 {
		goto ao
	}
	bb = Y + 1
	if l4 == bb {
		x = l4
		goto e
	}
	a8 = Z
	a9 = ba
	Y = bb
	goto an
ao:
	x = Y
	goto e
W:
	be = l3 + -2
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l2+l<<1))))
	if bf == k {
		goto ap
	}
	bg = l
aq:
	aa = bg
	ab = int32(int64(int32(1)<<(uint(bf)%32)) | int64(bd))
	ac = be
	goto X
ap:
	bg = be
	goto aq
aa:
	bk = y + -3
	goto ab
ac:
	ad = y + -4
	goto ad
ae:
	br = l3<<1 + -2
	e = bq
ar:
	bs = e << 1
	af = l0 + bs
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if b2 != k {
		goto as
	}
	bt = l3
	ag = l0 + br + bs
	ah = l2 + br
at:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if b3 == b4 {
		goto au
	}
	if e == 0 {
		goto av
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(af+-2))))
	if int32(uint32(ae)>>(uint(b5)%32))&1 == 0 {
		ai = l3
		goto i
	}
av:
	ai = bp
i:
	bx = -1
	by = e - ai
	if 0 < by {
		e = by + bx
		goto ar
	}
	c = bx
	goto a
as:
	if e != 0 {
		goto aw
	}
	return -1
ax:
	c = e
	goto a
au:
	bu = -2
	bv = bt + -1
	if 1 < bv {
		bt = bv
		ag = ag + bu
		ah = ah + bu
		goto at
	}
	goto ax
aw:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(af+-2))))
	if int32(uint32(ae)>>(uint(b6)%32))&1 != 0 {
		goto ay
	}
	bw = l3
az:
	ai = bw
	goto i
ay:
	bw = 0
	goto az
}
func Fn3428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var an, ao, ap, aq, p, bR, ar, q, as, E, at, F, r, bS, au, s int32
	var h, i, bT, G, H, av, aw, ax, bU, t, u, I, J, bV, e, K int32
	var ay, L, bW, az, N, aA, c, aB, j, aC, aD, aE, aF, O, P, v int32
	var aG, aH, aI, aJ, w, aK, Q, R, aL, S, aM, aN, aO, aP, aQ, aR int32
	var x, aS, T, aT, d, k, aU, bX, aV, bY, aW, U, V, W, bZ, b0 int32
	var aX, b1, aY, aZ, a0, a1, y, l, a2, a3, a4, a5, b2, a6, X, a7 int32
	var b3, b4, z, a8, a9, ba, bb, Y, Z, bc, bd, A, b5, be, n, bf int32
	var o, bg, bh, bi, aa, ab, ac, bj, B, C, bk, bl, bm, bn, bo, ad int32
	var bp, bq, br, bs, ae, bt, bu, f, bv, af, b6, bw, ag, ah, b7, b8 int32
	var b9, bx, by, ca, bz, ai, bA, bB, bC, bD, bE, bF, bG, bH, g, cb int32
	var bI, cc, cd, ce, aj, ak, bJ, bK, bL, al, bM, cf, bN, bO, b, D int32
	var bP, cg, bQ, am int32
	an = -1
	if l1 < l3 {
		b = an
		goto a
	}
	if 1 < l3 {
		goto k
	}
	if l3 != 1 {
		b = an
		goto a
	}
	switch l5 + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l4 == 2147483647 {
		goto n
	}
	K = l0
	ay = l1
	L = 0
o:
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if bW != e {
		N = L
		goto g
	}
	az = L + 1
	if az != l4 {
		N = az
		goto g
	}
	return l4
p:
	if l1 == 0 {
		goto c
	}
	D = l0
	bP = l1
q:
	cg = *(*int32)(unsafe.Add(a, uint32(D)))
	if cg != ao {
		goto r
	}
	am = D
s:
	if am != 0 {
		goto t
	}
	return -1
a:
	return b
n:
	bC = 3
	bD = l1 & bC
	bE = 0
	if uint32(l1+-1) < uint32(bC) {
		bJ = bE
		bK = bE
		goto u
	}
	bF = 0
	bG = bF
	bH = bF
	g = l0
v:
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	bI = 4
	cc = *(*int32)(unsafe.Add(a, uint32(g+bI)))
	cd = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ce = *(*int32)(unsafe.Add(a, uint32(g+12)))
	aj = bH + base.B2i32(cb == e) + base.B2i32(cc == e) + base.B2i32(cd == e) + base.B2i32(ce == e)
	ak = bG + bI
	if l1&-4 != ak {
		bG = ak
		bH = aj
		g = g + 16
		goto v
	}
	if bD == 0 {
		b = aj
		goto a
	}
	bJ = ak
	bK = aj
u:
	bL = bK
	al = l0 + bJ<<2
	bM = bD
w:
	cf = *(*int32)(unsafe.Add(a, uint32(al)))
	bN = bL + base.B2i32(cf == e)
	bO = bM + -1
	if bO != 0 {
		bL = bN
		al = al + 4
		bM = bO
		goto w
	}
	b = bN
	goto a
k:
	if l5 == 2 {
		goto x
	}
	if l1 < 2500 {
		goto h
	}
	if uint32(l3) < 6 {
		goto h
	}
	if base.B2i32(uint32(l1) < 30000)&base.B2i32(uint32(l3) < 100) == 0 {
		goto y
	}
h:
	c = l3 + -1
	aB = 2
	j = *(*int32)(unsafe.Add(a, uint32(l2+c<<(uint(aB)%32))))
	aC = 0
	if l3 == aB {
		aL = aC
		S = aC
		aM = c
		goto z
	}
	aD = -2
	aE = 0
	aF = aE
	O = aE
	P = l3 + aD
	v = l2
	aG = c
A:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if aH == j {
		goto B
	}
	aI = aG
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if aJ == j {
		goto D
	}
	w = aI
E:
	aK = 1
	Q = int32(int64(aK<<(uint(aJ)%32)) | int64(int32(int64(aK<<(uint(aH)%32))|int64(aF))))
	R = O + 2
	if c&aD != R {
		aF = Q
		O = R
		P = P + -2
		v = v + 8
		aG = w
		goto A
	}
	if c&1 == 0 {
		aP = Q
		aQ = w
		goto F
	}
	aL = Q
	S = R
	aM = w
z:
	aN = *(*int32)(unsafe.Add(a, uint32(l2+S<<2)))
	if aN == j {
		goto G
	}
	aO = aM
H:
	aP = int32(int64(int32(1)<<(uint(aN)%32)) | int64(aL))
	aQ = aO
F:
	aR = 0
	x = l1 - l3
	if x < aR {
		a3 = aR
		goto I
	}
	aS = int32(int64(aP) | int64(int32(1)<<(uint(j)%32)))
	T = l0 + c<<2
	aT = 0
	d = aT
	k = aT
J:
	aU = d << 2
	bX = *(*int32)(unsafe.Add(a, uint32(T+aU)))
	if bX == j {
		goto K
	}
	aV = d + 1
	if x < aV {
		y = d
		l = k
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(T+aV<<2)))
	if int32(uint32(aS)>>(uint(bY)%32))&1 != 0 {
		goto L
	}
	aW = l3
M:
	y = aW + d
	l = k
d:
	a2 = y + 1
	if a2 <= x {
		d = a2
		k = l
		goto J
	}
	a3 = l
I:
	if l5 != 0 {
		goto N
	}
	a4 = a3
O:
	return a4
m:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l1 < 41 {
		u = l1
		goto b
	}
	as = q & 255
	if as == 0 {
		u = l1
		goto b
	}
	E = l1
P:
	at = E << 2
	F = 0
	if at == F {
		s = F
		goto e
	}
	r = at
Q:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+-1+r))))
	if bS == as&255 {
		goto R
	}
	au = r + -1
	if au == 0 {
		s = F
		goto e
	}
	r = au
	goto Q
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 15 < l1 {
		goto p
	}
	ap = -1
	aq = l0 + l1<<2
	if uint32(aq) <= uint32(l0) {
		b = ap
		goto a
	}
	p = 0
S:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	if bR == ao {
		return p >> 2
	}
	ar = p + 4
	if uint32(l0+ar) < uint32(aq) {
		p = ar
		goto S
	}
	b = ap
	goto a
b:
	I = u << 2
T:
	if uint32(l0) < uint32(l0+I) {
		goto U
	}
	return -1
V:
	u = t
	goto b
W:
	h = s & -4
	i = (h - l0) >> 2
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	if bT == q {
		b = i
		goto a
	}
	if E-i <= 40 {
		goto X
	}
	t = i
Y:
	if 40 < t {
		E = t
		goto P
	}
	goto V
Z:
	if s != 0 {
		goto W
	}
	return -1
e:
	goto Z
R:
	s = l0 + r + -1
	goto e
X:
	if i < 41 {
		u = i
		goto b
	}
	G = 0 - l0 + h
	H = h
aa:
	if uint32(H) <= uint32(h+-160) {
		goto ab
	}
	av = -4
	aw = G + av
	ax = H + av
	bU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bU != q {
		G = aw
		H = ax
		goto aa
	}
	return aw >> 2
ab:
	t = G >> 2
	goto Y
ac:
	return J >> 2
U:
	J = I + -4
	bV = *(*int32)(unsafe.Add(a, uint32(J+l0)))
	if bV != q {
		I = J
		goto T
	}
	goto ac
g:
	aA = ay + -1
	if aA != 0 {
		K = K + 4
		ay = aA
		L = N
		goto o
	}
	b = N
	goto a
x:
	be = 1
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	bf = be << (uint(n) % 32)
	o = l3 + -1
	if o&be != 0 {
		goto ad
	}
	aa = o
	ab = o
	ac = bf
ae:
	if l3 == 2 {
		bs = ab
		ae = ac
		goto af
	}
	bj = 2
	B = aa<<(uint(bj)%32) + l2 + -4
	C = aa + bj
	bk = ab
	bl = ac
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if bm == n {
		goto ah
	}
	bn = bk
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if bo == n {
		goto aj
	}
	ad = bn
ak:
	bp = 1
	bq = int32(int64(bp<<(uint(bo)%32)) | int64(int32(int64(bp<<(uint(bm)%32))|int64(bl))))
	br = C + -2
	if 2 < br {
		B = B + -8
		C = br
		bk = ad
		bl = bq
		goto ag
	}
	bs = ad
	ae = bq
af:
	bt = l1 - l3
	if 0 <= bt {
		goto al
	}
	return -1
y:
	a5 = 2
	if uint32(int32(uint32(l1)>>(uint(a5)%32))) <= uint32(int32(uint32(l3)>>(uint(a5)%32))*3) {
		goto am
	}
	if l5 != 1 {
		goto an
	}
	b2 = m.G0
	a6 = 96
	X = b2 - a6
	m.G0 = X
	a7 = X + 8
	Fn3519(m, l2, l3, a7)
	a = m.M
	b3 = Fn3520(m, l0, l1, a7)
	a = m.M
	m.G0 = X + a6
	return b3
B:
	aI = P
	goto C
D:
	w = c + (O ^ -2)
	goto E
G:
	aO = c + (S ^ -1)
	goto H
K:
	U = l2
	V = 1
	W = l0 + aU
ao:
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if bZ == b0 {
		goto ap
	}
	if l3 == V {
		goto i
	}
	aX = d + 1
	if x < aX {
		goto aq
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(T+aX<<2)))
	if int32(uint32(aS)>>(uint(b1)%32))&1 == 0 {
		aY = l3
		goto ar
	}
aq:
	aY = aQ
ar:
	y = aY + d
	l = k
	goto d
L:
	aW = 0
	goto M
i:
	if l5 != 0 {
		b = d
		goto a
	}
	a1 = k + 1
	if a1 != l4 {
		goto as
	}
	return l4
ap:
	aZ = 4
	a0 = V + 1
	if l3 != a0 {
		U = U + aZ
		V = a0
		W = W + aZ
		goto ao
	}
	goto i
as:
	y = d + c
	l = a1
	goto d
N:
	a4 = -1
	goto O
am:
	b5 = Fn3518(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	return b5
an:
	b4 = m.G0
	z = b4 - 96
	m.G0 = z
	a8 = z + 8
	Fn3519(m, l2, l3, a8)
	a = m.M
	a9 = Fn3520(m, l0, l1, a8)
	a = m.M
	if a9 != -1 {
		goto at
	}
	A = 0
f:
	m.G0 = z + 96
	return A
at:
	if l4 == 1 {
		A = l4
		goto f
	}
	ba = 0
	bb = a9
	Y = 1
au:
	Z = ba + l3 + bb
	bc = Fn3520(m, l0+Z<<2, l1-Z, z+8)
	a = m.M
	if bc == -1 {
		goto av
	}
	bd = Y + 1
	if l4 == bd {
		A = l4
		goto f
	}
	ba = Z
	bb = bc
	Y = bd
	goto au
av:
	A = Y
	goto f
ad:
	bg = l3 + -2
	bh = *(*int32)(unsafe.Add(a, uint32(l2+o<<2)))
	if bh == n {
		goto aw
	}
	bi = o
ax:
	aa = bg
	ab = bi
	ac = int32(int64(int32(1)<<(uint(bh)%32)) | int64(bf))
	goto ae
aw:
	bi = bg
	goto ax
ah:
	bn = C + -3
	goto ai
aj:
	ad = C + -4
	goto ak
al:
	bu = l3<<2 + -4
	f = bt
ay:
	bv = f << 2
	af = l0 + bv
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b6 != n {
		goto az
	}
	bw = l3
	ag = l2 + bu
	ah = l0 + bu + bv
aA:
	b7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b7 == b8 {
		goto aB
	}
	if f == 0 {
		goto aC
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(af+-4)))
	if int32(uint32(ae)>>(uint(b9)%32))&1 == 0 {
		ai = l3
		goto j
	}
aC:
	ai = bs
j:
	bA = -1
	bB = f - ai
	if 0 < bB {
		f = bB + bA
		goto ay
	}
	b = bA
	goto a
az:
	if f != 0 {
		goto aD
	}
	return -1
aE:
	b = f
	goto a
aB:
	bx = -4
	by = bw + -1
	if 1 < by {
		bw = by
		ag = ag + bx
		ah = ah + bx
		goto aA
	}
	goto aE
aD:
	ca = *(*int32)(unsafe.Add(a, uint32(af+-4)))
	if int32(uint32(ae)>>(uint(ca)%32))&1 != 0 {
		goto aF
	}
	bz = l3
aG:
	ai = bz
	goto j
aF:
	bz = 0
	goto aG
t:
	return (am - l0) >> 2
c:
	am = 0
	goto s
r:
	bQ = bP + -1
	if bQ != 0 {
		D = D + 4
		bP = bQ
		goto q
	}
	goto c
	goto c
}
func Fn3720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, b4, as, t, at, f, C, b5, b6, b7, i, b8, b9, ca, au int32
	var cb, cc, cd, av, ce, cf, D, cg, ch, ci, o, O, cj, aw, ck, ax int32
	var ay, az, aA, u, aB, P, Q, aC, R, S, aD, aE, T, U, aF, cl int32
	var V, W, d, X, cm, v, Y, cn, co, E, cp, aG, Z, aa, aH, aI int32
	var aJ, ab, aK, cq, aL, ac, ad, cr, ae, cs, w, ct, x, af, aM, aN int32
	var c, ag, ah, cu, j, ai, cv, cw, cx, aO, aP, p, cy, aQ, aR, cz int32
	var aS, cA, aT, aU, cB, aV, aW, aX, cC, y, aY, aZ, a0, F, G, aj int32
	var a1, a2, a3, a4, cD, ak, a5, a6, a7, a8, a9, cE, ba, bb, cF, bc int32
	var al, am, cG, k, an, cH, cI, cJ, bd, be, q, cK, bf, bg, cL, bh int32
	var cM, bi, bj, cN, bk, bl, bm, cO, z, bn, bo, bp, H, I, ao, bq int32
	var br, cP, bs, bt, J, bu, bv, bw, r, ap, bx, by, aq, bz, bA, bB int32
	var cQ, cR, bC, cS, bD, cT, bE, cU, bF, K, bG, bH, bI, bJ, g, bK int32
	var bL, cV, bM, bN, cW, A, bO, bP, bQ, cX, cY, cZ, L, c0, bR, c1 int32
	var bS, h, bT, l, c2, ar, bU, c3, c4, e, bV, bW, N, c5, bX, bY int32
	var B, s, c6, bZ, b0, b1, n int32
	var b2, c7, c8, c9 int64
	_, _, _, _, _, _, _, _ = cb, cB, cN, cP, cZ, c3, c5, c6
	b3 = m.G0
	b = b3 - 64
	m.G0 = b
	if l3 != 0 {
		goto H
	}
	as = 0
I:
	if l3 != 0 {
		goto q
	}
	if l1 == 0 {
		goto q
	}
	if uint32(l2+-4) < 5 {
		f = l1
		goto J
	}
q:
	t = 0
	at = Fn4625(m, l1, l2, t, l3, 19650616, 4, 8, t, t, b+16)
	a = m.M
	if at == t {
		n = t
		goto b
	}
	f = at
J:
	C = *(*int32)(unsafe.Add(a, uint32(f+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+87))))
	if b6&16 != 0 {
		goto K
	}
	b7 = m.G0
	i = b7 - 16
	m.G0 = i
	b8 = *(*int32)(unsafe.Add(a, _consts[7]))
	if C != 19619644 {
		goto L
	}
	au = 16896318
M:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17028387
	*(*int32)(unsafe.Add(a, uint32(i))) = 16793198
	cb = Fn4454(m, b8, 16823403, i)
	a = m.M
	m.G0 = i + 16
	n = 0
b:
	m.G0 = b + 64
	return n
H:
	b4 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	as = b4
	goto I
K:
	cc = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	av = 12
	ce = *(*int32)(unsafe.Add(a, uint32(f+av)))
	cf = m.G0
	D = cf - 16
	m.G0 = D
	cg = Fn1789(m, ce, D+av)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if ch == 0 {
		o = cg
		goto N
	}
	ci = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, ci, 16788227)
	a = m.M
	o = -1
N:
	m.G0 = D + 16
	if o != -1 {
		goto O
	}
	O = 0
	cj = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(cj+88)))
	if aw == O {
		ax = O
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = ck
P:
	if ax != 0 {
		n = O
		goto b
	}
O:
	ay = 19619644
	az = as + l2
	aA = az + -4
	if aA != 0 {
		goto Q
	}
	R = 0
	S = ay
r:
	aD = 19619644
	V = aD
	W = R
	d = aD
	X = S
s:
	cm = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v == cm {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if Y != 0 {
		goto S
	}
R:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn4467(m, co, 16841522)
	a = m.M
	n = cn
	goto b
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	au = ca
	goto M
t:
	U = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if U == 0 {
		aF = 19619644
		goto T
	}
	if uint32(aE) < 2 {
		goto U
	}
	aF = U
T:
	cl = *(*int32)(unsafe.Add(a, uint32(f+28)))
	V = cl
	W = u
	d = aF
	X = T
	goto s
Q:
	u = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if u == 0 {
		P = aA
		goto V
	}
	aB = az + -5
	if aB == 0 {
		R = u
		S = ay
		goto r
	}
	P = aB
V:
	Q = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if Q == 0 {
		aE = P
		T = 19619644
		goto t
	}
	aC = P + -1
	if aC != 0 {
		aE = aC
		T = Q
		goto t
	}
	R = u
	S = Q
	goto r
U:
	V = 19619644
	W = u
	d = U
	X = T
	goto s
S:
	if d != 19619644 {
		goto W
	}
	h = 0
c:
	bT = v + 8
	l = *(*int32)(unsafe.Add(a, uint32(bT)))
	b2 = Fn5697(m)
	a = m.M
	c7 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	if b2 != c7 {
		goto X
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100]))) = c2 + 1
Y:
	c4 = Fn3704(m, v, cc, cd, C, o, W, X, h, V)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = e + 5576
	c8 = Fn5697(m)
	a = m.M
	c9 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	if c8 != c9 {
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	if bW == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100]))) = bW + -1
d:
	if h == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b1
	if b1 != 0 {
		goto f
	}
	Fn2323(m, h)
	a = m.M
f:
	n = c4
	goto b
W:
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if E == 19614240 {
		ae = Y
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if cp&536870912 != 0 {
		ae = Y
		goto u
	}
	aG = 19614240
	Z = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if Z != 0 {
		goto aa
	}
	aa = E
ab:
	if aa != aG {
		goto ac
	}
	ad = 1
v:
	if ad == 0 {
		goto ad
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v+8)))
	ae = cr
u:
	cs = m.G0
	w = cs - 16
	m.G0 = w
	ct = *(*int32)(unsafe.Add(a, uint32(ae+3856)))
	x = Fn2348(m, ct, 16870169)
	a = m.M
	if x != 0 {
		goto ae
	}
	c = 0
g:
	m.G0 = w + 16
	if c == 0 {
		goto a
	}
	ag = 19703684
	ah = b + 52
	cu = m.G0
	j = cu - 16
	m.G0 = j
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ai == 19614240 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai+84)))
	if cv&536870912 != 0 {
		goto h
	}
	cw = Fn2866(m, ai, 19614240)
	a = m.M
	if cw != 0 {
		goto h
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	aj = -1
w:
	m.G0 = j + 16
	if -1 < aj {
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 == 0 {
		goto i
	}
a:
	L = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, uint32(c0+88)))
	if bR == L {
		bS = L
		goto ag
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	bS = c1
ag:
	if bS != 0 {
		n = L
		goto b
	}
	h = L
	goto c
i:
	Fn2323(m, c)
	a = m.M
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[7]))
	cZ = Fn4454(m, cY, 16950656, b)
	a = m.M
	n = cX
	goto b
j:
	ad = ac
	goto v
aa:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aJ < 1 {
		ac = aI
		goto j
	}
	ab = Z + 16
	aK = aJ
ah:
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cq == aG {
		goto ai
	}
	aL = aK + -1
	if aL == 0 {
		ac = aI
		goto j
	}
	ab = ab + 4
	aK = aL
	goto ah
aj:
	ac = 0
	goto j
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(aa+128)))
	if aH != 0 {
		aa = aH
		goto ab
	}
	goto aj
ai:
	ad = 1
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	af = Fn913(m, x, 16847370, 16963679, w)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		c = af
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		c = af
		goto g
	}
	Fn2323(m, x)
	a = m.M
	c = af
	goto g
af:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a4 == a3 {
		goto e
	}
	cD = Fn2340(m, a4, 19717060, b+60)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6
	if a6 != 0 {
		goto x
	}
	Fn2323(m, ak)
	a = m.M
x:
	if -1 < cD {
		goto ak
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto a
	}
	goto i
h:
	cx = *(*int32)(unsafe.Add(a, _consts[101]))
	if cx != 19646544 {
		goto al
	}
	aO = *(*int32)(unsafe.Add(a, _consts[102]))
	if aO != -1 {
		aX = aO
		goto y
	}
al:
	aP = Fn2347(m, ag)
	a = m.M
	if aP != -1 {
		aX = aP
		goto y
	}
	p = Fn4477(m)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	if cy == aQ {
		goto am
	}
	Fn4456(m, p)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	aj = -1
	goto w
y:
	cC = Fn1934(m, d, ag, aX, j+12)
	a = m.M
	if cC != -3 {
		goto an
	}
	F = 0
	G = -1
l:
	*(*int32)(unsafe.Add(a, uint32(ah))) = F
	aj = G
	goto w
am:
	aR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aR != 19614240 {
		goto ao
	}
	aT = 17017318
	aU = aQ
ap:
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	cB = Fn4454(m, aU, aT, j)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto k
	}
	Fn2323(m, p)
	a = m.M
	goto k
ao:
	cz = Fn2866(m, aR, 19614240)
	a = m.M
	if cz != 0 {
		goto aq
	}
	aS = 17017359
ar:
	cA = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = aS
	aU = cA
	goto ap
aq:
	aS = 17017318
	goto ar
an:
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if y == 0 {
		aY = 0
		F = aY
		G = aY
		goto l
	}
	aZ = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		F = y
		G = aZ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
	F = y
	G = aZ
	goto l
z:
	cP = Fn2340(m, c, 19712932, b+56)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto A
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto A
	}
	Fn2323(m, c)
	a = m.M
A:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bu != 0 {
		goto as
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		goto a
	}
	Fn2323(m, J)
	a = m.M
	goto a
e:
	al = 19702160
	am = b + 60
	cG = m.G0
	k = cG - 16
	m.G0 = k
	an = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if an == 19614240 {
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, uint32(an+84)))
	if cH&536870912 != 0 {
		goto m
	}
	cI = Fn2866(m, an, 19614240)
	a = m.M
	if cI != 0 {
		goto m
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	ao = -1
B:
	m.G0 = k + 16
	if 0 < ao {
		goto z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br == 0 {
		goto i
	}
	goto a
ak:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a9 != 19619644 {
		bc = a9
		goto at
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	ba = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, _consts[103])) = bb
	if bb != 0 {
		goto e
	}
	Fn2323(m, 19619644)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bc = cF
at:
	if bc != 0 {
		goto z
	}
	goto e
m:
	cJ = *(*int32)(unsafe.Add(a, _consts[104]))
	if cJ != 19646544 {
		goto au
	}
	bd = *(*int32)(unsafe.Add(a, _consts[105]))
	if bd != -1 {
		bm = bd
		goto C
	}
au:
	be = Fn2347(m, al)
	a = m.M
	if be != -1 {
		bm = be
		goto C
	}
	q = Fn4477(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	if cK == bf {
		goto av
	}
	Fn4456(m, q)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	ao = -1
	goto B
C:
	cO = Fn1934(m, d, al, bm, k+12)
	a = m.M
	if cO != -3 {
		goto aw
	}
	H = 0
	I = -1
o:
	*(*int32)(unsafe.Add(a, uint32(am))) = H
	ao = I
	goto B
av:
	bg = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bg != 19614240 {
		goto ax
	}
	bi = 17017318
	bj = bf
ay:
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	cN = Fn4454(m, bj, bi, k)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bl
	if bl != 0 {
		goto n
	}
	Fn2323(m, q)
	a = m.M
	goto n
ax:
	cL = Fn2866(m, bg, 19614240)
	a = m.M
	if cL != 0 {
		goto az
	}
	bh = 17017359
aA:
	cM = *(*int32)(unsafe.Add(a, _consts[7]))
	bi = bh
	bj = cM
	goto ay
az:
	bh = 17017318
	goto aA
aw:
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if z == 0 {
		bn = 0
		H = bn
		I = bn
		goto o
	}
	bo = 1
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		H = z
		I = bo
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bp + 1
	H = z
	I = bo
	goto o
as:
	r = Fn903(m, bu, J)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bx {
		goto D
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = by
	if by != 0 {
		goto D
	}
	Fn2323(m, ap)
	a = m.M
D:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bA
	if bA != 0 {
		goto E
	}
	Fn2323(m, aq)
	a = m.M
E:
	if r != 0 {
		goto aB
	}
	bB = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[106]))
	cR = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = *(*int32)(unsafe.Add(a, uint32(cR+88)))
	if bC == bB {
		bD = bB
		goto aC
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	bD = cS
aC:
	cT = Fn4470(m, bD, cQ)
	a = m.M
	if cT == 0 {
		goto a
	}
	bE = 0
	cU = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = cU + 88
	K = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE
	if K == bE {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		goto p
	}
	Fn2323(m, K)
	a = m.M
p:
	goto a
aB:
	if r != 19619644 {
		goto aD
	}
	bI = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < bI {
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, _consts[103])) = bJ
	if bJ != 0 {
		goto a
	}
	Fn2323(m, 19619644)
	a = m.M
	goto a
aD:
	g = Fn3439(m, r, 0)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bK {
		goto F
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bL
	if bL != 0 {
		goto F
	}
	Fn2323(m, r)
	a = m.M
F:
	if g == 0 {
		goto a
	}
	if o < 1 {
		goto aE
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if o <= cV {
		goto aF
	}
aE:
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bM {
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bN
	if bN != 0 {
		goto a
	}
	Fn2323(m, g)
	a = m.M
	goto a
aF:
	cW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	A = *(*int32)(unsafe.Add(a, uint32(cW+o<<2+-4)))
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bO + 1
aG:
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bP {
		h = A
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bQ
	if bQ != 0 {
		h = A
		goto c
	}
	Fn2323(m, g)
	a = m.M
	h = A
	goto c
X:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[107]))))
	if ar != 0 {
		goto aH
	}
	bU = 1
aI:
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[107]))) = uint8(bU)
	if ar == 0 {
		goto aJ
	}
	c3 = Fn5057(m, l+5576, -1, 1)
	a = m.M
aJ:
	*(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[99]))) = b2
	goto Y
aH:
	bU = ar
	goto aI
Z:
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[99]))) = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))))
	c5 = base.B2i32(N == 1)
	if N == 1 {
		goto aK
	}
	bX = N
aL:
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = uint8(bX)
	if N == 1 {
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))))
	if bY&1 == 0 {
		goto G
	}
	B = bY
aM:
	if B&2 == 0 {
		goto aN
	}
	Fn5157(m, bV, 1905, bV)
	a = m.M
	goto d
aK:
	bX = 0
	goto aL
G:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	goto G
aN:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))))
	c6 = base.B2i32(s == B&255)
	if s == B&255 {
		goto aP
	}
	bZ = s
aQ:
	*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = uint8(bZ)
	if s == B&255 {
		goto d
	}
	if s&1 != 0 {
		B = s
		goto aM
	}
	goto aO
aP:
	bZ = 0
	goto aQ
}
func Fn3974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, b, bS, aI, x, aJ, y, f, aK, aL, bT, bU, aM, V, aN, W int32
	var aO, X, aP, bV, z, q, A, Y, aQ, Z, k, r, l, bW, bX, aR int32
	var o, aS, bY, bZ, aT, b0, aU, aa, F, b1, aV, s, aW, b2, b3, aX int32
	var b4, aY, b5, t, aZ, G, a0, b6, b7, a1, ab, ac, ad, H, ae, af int32
	var ag, a2, I, J, n, u, v, ah, K, ai, aj, ak, a3, B, a4, a5 int32
	var a6, a7, a8, al, a9, am, ba, bb, bc, d, c, g, L, N, b8, bd int32
	var an, ao, be, bf, bg, ap, bh, b9, bi, aq, ar, ca, cb, as, cc, bj int32
	var cd, at, ce, cf, cg, ch, bk, ci, O, cj, w, ck, cl, cm, au, bl int32
	var cn, co, bm, cp, cq, av, bn, cr, aw, cs, ct, cu, bo, cv, bp, ax int32
	var cw, cx, p, cy, cz, bq, C, ay, cA, e, az, br, cB, bs, cC, bt int32
	var cD, bu, cE, aA, cF, cG, cH, cI, aB, bv, P, D, cJ, bw, cK, Q int32
	var R, bx, by, cL, cM, h, aC, aD, bz, aE, bA, aF, cN, cO, cP, bB int32
	var S, bC, T, U, bD, bE, i, bF, bG, bH, bI, bJ, bK, bL, cQ, cR int32
	var bM, bN, E, bO, bP, bQ, aG, aH, j int32
	_, _, _, _, _ = cb, ch, cq, cM, cR
	bR = m.G0
	b = bR - 128
	m.G0 = b
	if l3 != 0 {
		goto D
	}
	aI = 0
E:
	if l3 != 0 {
		goto o
	}
	if l1 == 0 {
		goto o
	}
	if uint32(l2+-1) < 3 {
		y = l1
		goto F
	}
o:
	x = 0
	aJ = Fn4625(m, l1, l2, x, l3, 19653348, 1, 3, x, x, b+96)
	a = m.M
	if aJ == x {
		j = x
		goto b
	}
	y = aJ
F:
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	aK = aI + l2
	aL = aK + -1
	if aL != 0 {
		goto G
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	k = 19619644
	r = bT
	l = bU
H:
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*int32)(unsafe.Add(a, uint32(bX+56)))
	if aR == bW {
		goto p
	}
	o = aR
I:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(o+38))))
	if 2 < aS {
		goto q
	}
	if aS != 1 {
		goto J
	}
	aa = o
r:
	if aa == 0 {
		goto K
	}
	F = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = *(*int32)(unsafe.Add(a, uint32(b1+56)))
	if aV == F {
		t = F
		goto s
	}
	s = aV
L:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(s+38))))
	if 2 < aW {
		goto M
	}
	if aW == 1 {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(s+28)))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	aX = b3 & -2
	b4 = *(*int32)(unsafe.Add(a, uint32(aX+120)))
	if uint32(aX+b4<<1+128) <= uint32(b2) {
		goto t
	}
M:
	aY = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if aY != 0 {
		s = aY
		goto L
	}
	t = F
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if aZ < 1073741824 {
		ac = aZ
		ad = k
		H = t
		ae = r
		af = l
		ag = F
		goto f
	}
	if k != 19619644 {
		K = k
		ai = t
		aj = r
		ak = l
		goto u
	}
	B = t
	a4 = r
	a5 = l
N:
	a6 = Fn4084(m)
	a = m.M
	if a6 != 0 {
		d = a6
		c = B
		g = a4
		L = a5
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if a7 <= 1073741823 {
		goto O
	}
	j = 0
b:
	m.G0 = b + 128
	return j
D:
	bS = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aI = bS
	goto E
g:
	Fn2323(m, aG)
	a = m.M
	j = aH
	goto b
h:
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if bO <= 1073741823 {
		goto P
	}
	j = 0
	goto b
e:
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if N == 19614240 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if b8&536870912 != 0 {
		goto i
	}
	bd = 19614240
	an = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if an != 0 {
		goto Q
	}
	ao = N
R:
	if ao != bd {
		goto S
	}
	ar = 1
v:
	if ar != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ca = *(*int32)(unsafe.Add(a, _consts[7]))
	cb = Fn4454(m, ca, 16950710, b+80)
	a = m.M
a:
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto w
	}
	Fn2323(m, c)
	a = m.M
w:
	if d != 0 {
		E = d
		goto h
	}
	j = 0
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
	d = am
	c = ba
	g = bb
	L = bc
	goto e
T:
	if 1073741823 < I {
		d = n
		c = n
		g = u
		L = v
		goto e
	}
	a9 = I
	am = n
	ba = n
	bb = u
	bc = v
	goto x
U:
	if ah != 0 {
		goto T
	}
	B = n
	a4 = u
	a5 = v
	goto N
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a3 < 1073741824 {
		a9 = a3
		am = K
		ba = ai
		bb = aj
		bc = ak
		goto x
	}
	d = K
	c = ai
	g = aj
	L = ak
	goto e
j:
	if J == 19619644 {
		goto U
	}
	K = J
	ai = n
	aj = u
	ak = v
	goto u
f:
	a2 = ac + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	I = a2
	J = ad
	n = H
	u = ae
	v = af
	ah = ag
	goto j
G:
	aM = 19619644
	V = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if V == 0 {
		W = aM
		aO = aL
		goto V
	}
	aN = aK + -2
	if aN == 0 {
		goto W
	}
	W = V
	aO = aN
V:
	X = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if X == 0 {
		aP = aM
		goto X
	}
	if aO == 1 {
		goto Y
	}
	aP = X
X:
	bV = *(*int32)(unsafe.Add(a, uint32(y+12)))
	z = aP
	q = W
	A = bV
y:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if q == 19619644 {
		k = z
		r = A
		l = Y
		goto H
	}
	aQ = 1
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if Z < 1073741824 {
		ac = Z
		ad = z
		H = q
		ae = A
		af = Y
		ag = aQ
		goto f
	}
	I = Z
	J = z
	n = q
	u = A
	v = Y
	ah = aQ
	goto j
Y:
	z = X
	q = W
	A = 0
	goto y
W:
	z = 19619644
	q = V
	A = 0
	goto y
K:
	G = Fn4086(m, l)
	a = m.M
	if G != 0 {
		goto Z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if a0 == 0 {
		goto aa
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if b6 != 0 {
		E = k
		goto h
	}
aa:
	b7 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, b7, 16965415)
	a = m.M
	E = k
	goto h
p:
	aa = 0
	goto r
q:
	aU = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aU != 0 {
		o = aU
		goto I
	}
	goto p
J:
	bY = *(*int32)(unsafe.Add(a, uint32(o+28)))
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = bZ & -2
	b0 = *(*int32)(unsafe.Add(a, uint32(aT+120)))
	if uint32(bY) < uint32(aT+b0<<1+128) {
		goto q
	}
	aa = o
	goto r
t:
	b5 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	t = b5
	goto s
Z:
	a1 = 1
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		I = ab
		J = k
		n = G
		u = r
		v = l
		ah = a1
		goto j
	}
	ac = ab
	ad = k
	H = G
	ae = r
	af = l
	ag = a1
	goto f
O:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	al = 0
	if a8 == al {
		aG = B
		aH = al
		goto g
	}
	j = al
	goto b
i:
	as = 0
	if d == as {
		at = as
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(cc+56)))
	if bj == 0 {
		at = as
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	at = base.B2i32(cd != 0)
z:
	if at != 0 {
		goto ab
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int32)(unsafe.Add(a, _consts[7]))
	ch = Fn4454(m, cg, 16831131, b)
	a = m.M
	goto a
k:
	ar = aq
	goto v
Q:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if bg < 1 {
		aq = bf
		goto k
	}
	ap = an + 16
	bh = bg
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b9 == bd {
		goto ad
	}
	bi = bh + -1
	if bi == 0 {
		aq = bf
		goto k
	}
	ap = ap + 4
	bh = bi
	goto ac
ae:
	aq = 0
	goto k
S:
	be = *(*int32)(unsafe.Add(a, uint32(ao+128)))
	if be != 0 {
		ao = be
		goto R
	}
	goto ae
ad:
	ar = 1
	goto v
ab:
	bk = 0
	ci = Fn4087(m, L, c, bk)
	a = m.M
	if ci < bk {
		goto a
	}
	if g == 19619644 {
		goto af
	}
	O = g
ag:
	cj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cj != 19578504 {
		goto ah
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+64)))
	if w != 0 {
		goto ai
	}
	if O == 0 {
		goto aj
	}
	ck = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ck, 16798384)
	a = m.M
	goto a
af:
	O = 0
	goto ag
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	cQ = *(*int32)(unsafe.Add(a, _consts[7]))
	cR = Fn4454(m, cQ, 16915780, b+32)
	a = m.M
	goto a
d:
	if i == 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		goto A
	}
	Fn2323(m, c)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto B
	}
	Fn2323(m, d)
	a = m.M
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bJ <= 1073741823 {
		goto ak
	}
	j = 19619644
	goto b
ah:
	if O == 0 {
		goto al
	}
	cz = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, cz, 16798509)
	a = m.M
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	bo = b + 48
	cv = m.G0
	bp = 16
	ax = cv - bp
	m.G0 = ax
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bo
	cx = Fn5582(m, cw, 16936750, 16963679, bo)
	a = m.M
	m.G0 = ax + bp
	if cx < 0 {
		goto a
	}
	p = 0
	cy = Fn4063(m, f, c, d, p, p, p, p, p, p, p, g)
	a = m.M
	i = cy
	goto d
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	av = 16
	bn = b + av
	cr = m.G0
	aw = cr - av
	m.G0 = aw
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bn
	ct = Fn5582(m, cs, 16936750, 16963679, bn)
	a = m.M
	m.G0 = aw + av
	if ct < 0 {
		goto a
	}
	cu = Fn4013(m, f, c, d)
	a = m.M
	i = cu
	goto d
ai:
	if O == 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if cl != 19637168 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if cm != w {
		goto l
	}
	if w < 1 {
		goto C
	}
	au = g + 16
	bl = w
am:
	cn = *(*int32)(unsafe.Add(a, uint32(au)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	if co != 19576648 {
		goto an
	}
	bm = bl + -1
	if bm == 0 {
		goto C
	}
	au = au + 4
	bl = bm
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	cp = *(*int32)(unsafe.Add(a, _consts[7]))
	cq = Fn4454(m, cp, 16915780, b+64)
	a = m.M
	goto a
al:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 64424509696
	bq = b + 112
	C = b + 124
	ay = 0
	cA = m.G0
	e = cA - 64
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(C))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f+4)))
	br = *(*int32)(unsafe.Add(a, uint32(az+84)))
	if br&268435456 == ay {
		goto ao
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = cB | 2048
	bs = Fn3380(m, f, e+60)
	a = m.M
	if bs == 0 {
		h = ay
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+60))
	P = cC
	D = bs
m:
	cJ = Fn9540(m, D)
	a = m.M
	if cJ == P {
		h = D
		goto c
	}
	bw = 0
	cK = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn4467(m, cK, 16816769)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if Q == bw {
		h = bw
		goto c
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = R
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		h = R
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		h = R
		goto c
	}
	Fn2323(m, Q)
	a = m.M
	h = R
c:
	m.G0 = e + 64
	if h == 0 {
		goto a
	}
	aC = b + 112
	aD = 0
	bz = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = base.B2i32(bz != aD)
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*int32)(unsafe.Add(a, uint32(bA+56)))
	if aF == aD {
		S = aE
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bA+60)))
	if aF == cN {
		S = aE
		goto n
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aF)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO&-2+24)))
	bB = cP & 33423360
	if bB == 0 {
		S = aE
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bB | bz
	S = 1
n:
	if S != 0 {
		goto ap
	}
	bC = aD
aq:
	T = Fn5390(m, h, 0, 257, c, d, bC)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if U == 0 {
		i = T
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bD {
		i = T
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bE
	if bE != 0 {
		i = T
		goto d
	}
	Fn2323(m, U)
	a = m.M
	i = T
	goto d
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = 16936750
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16911385
	cL = *(*int32)(unsafe.Add(a, _consts[7]))
	cM = Fn4454(m, cL, 16796429, e)
	a = m.M
	h = aA
	goto c
ao:
	if br&134217728 != 0 {
		bt = *(*int32)(unsafe.Add(a, uint32(f+8)))
		*(*int32)(unsafe.Add(a, uint32(e)+60)) = bt
		P = bt
		D = f + 16
		goto m
	}
	if az == 19573120 {
		goto as
	}
	cD = Fn2866(m, az, 19573120)
	a = m.M
	if cD == 0 {
		goto at
	}
as:
	bu = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bu
	cE = *(*int32)(unsafe.Add(a, uint32(f+20)))
	P = bu
	D = cE
	goto m
at:
	aA = 0
	cF = Fn524(m, f, e+16, aA)
	a = m.M
	if cF != 0 {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cI = Fn770(m, cG, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	Fn519(m, e+16)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if aB == 0 {
		h = aA
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bv
	P = bv
	D = aB + 16
	goto m
ap:
	bC = aC
	goto aq
ak:
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	bL = 19619644
	if bK == 0 {
		aG = i
		aH = bL
		goto g
	}
	j = bL
	goto b
P:
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	bQ = 0
	if bP != 0 {
		j = bQ
		goto b
	}
	aG = E
	aH = bQ
	goto g
}
func Fn4042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bA, e, aj, ak, H, bB, al, I, J, bC, y, bD, am, bE, p, an int32
	var ao, q, z, ap, aq, ar, K, as, bF, bG, at, au, bH, r, bI, bJ int32
	var bK, bL, bM, h, A, n, bN, i, L, N, av, aw, ax, O, ay, bO int32
	var az, P, Q, aA, B, aB, bP, s, bQ, C, D, bR, bS, aC, j, aD int32
	var R, aE, aF, aG, E, bT, bU, S, aH, aI, aJ, aK, aL, aM, T, aN int32
	var bV, aO, bW, f, U, aP, aQ, t, bX, V, aR, aS, d, aT, aU, aV int32
	var bY, bZ, b0, b1, aW, u, b2, v, aX, aY, aZ, W, a0, a1, b3, b4 int32
	var b5, b6, o, a2, b7, b8, b9, k, a3, g, a4, X, a5, a6, ca, cb int32
	var cc, cd, ce, a7, a8, a9, cf, cg, ch, ci, w, cj, ba, Y, Z, bb int32
	var bc, bd, aa, be, ck, bf, ab, ac, ad, bg, cl, cm, x, F, bh, cn int32
	var co, cp, l, cq, cr, cs, ct, cu, cv, cw, G, bi, bj, b, bk, bl int32
	var cx, cy, cz, cA, cB, bm, ae, bn, bo, cC, cD, cE, cF, bp, cG, cH int32
	var cI, cJ, bq, af, br, bs, cK, cL, cM, cN, ag, bt, ah, bu, ai, bv int32
	var bw, bx, cO, cP, cQ, cR, by, bz, c int32
	_, _, _, _, _, _, _, _, _, _, _ = bZ, b4, cb, ce, cg, cv, cB, cD, cJ, cL, cP
	bA = m.G0
	e = bA - 64
	m.G0 = e
	if l1 != 19619644 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < aj {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = aj + 1
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 19619644
	ak = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < ak {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = ak + 1
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 19619644
u:
	c = 0
a:
	m.G0 = e + 64
	return c
r:
	H = 0
	if l1 == H {
		h = H
		goto b
	}
	if l2 == 0 {
		h = H
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	al = *(*int32)(unsafe.Add(a, uint32(bB+84)))
	if al&67108864 == 0 {
		goto v
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = Fn4006(m, J, 2)
	a = m.M
	if bC == I {
		goto w
	}
	y = J + 88
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	bE = *(*int32)(unsafe.Add(a, _consts[109]))
	p = Fn3310(m, 16900528)
	a = m.M
	if p == am {
		goto h
	}
	Fn4458(m, J, bE, p)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto h
	}
	Fn2323(m, p)
	a = m.M
h:
	q = 0
	Fn4471(m, 16900479, q)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if z == q {
		h = q
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ap {
		h = q
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	if aq != 0 {
		h = q
		goto b
	}
	Fn2323(m, z)
	a = m.M
	A = 0
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bN = 0
	i = *(*int32)(unsafe.Add(a, _consts[110]))
	if A == bN {
		goto x
	}
	if n == i {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if L != 0 {
		goto z
	}
	N = n
A:
	if N != i {
		goto B
	}
	Q = 1
l:
	if Q == 0 {
		goto C
	}
y:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aA {
		w = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA + 1
	w = l1
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	cj = 0
	ba = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < ba {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = ba + 1
D:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 19619644
	c = cj
	goto a
b:
	A = h
	goto i
v:
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(au+87))))
	if bH&64 != 0 {
		goto E
	}
	r = l1
F:
	bI = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+84)))
	if -1 < bJ {
		goto e
	}
	if -1 < al {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if bK&1073741824 == 0 {
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l2+87))))
	if bL&64 == 0 {
		goto e
	}
	bM = Fn2866(m, r, l2)
	a = m.M
	A = bM
	goto i
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ar < 1 {
		h = I
		goto b
	}
	K = l2 + 16
	as = ar
G:
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	bG = Fn4470(m, l1, bF)
	a = m.M
	if bG != 0 {
		goto H
	}
	at = as + -1
	if at == 0 {
		h = I
		goto b
	}
	K = K + 4
	as = at
	goto G
H:
	A = 1
	goto i
e:
	h = base.B2i32(r == l2)
	goto b
E:
	r = au
	goto F
x:
	if n == i {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if Y != 0 {
		goto J
	}
	Z = n
K:
	if Z != i {
		goto L
	}
	ac = 1
m:
	if ac == 0 {
		goto M
	}
I:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l2
	ad = -1
	bg = e + 32
	cl = 0
	cm = m.G0
	x = cm - 16
	m.G0 = x
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 == cl {
		goto N
	}
	l = Fn2348(m, l1, 16793039)
	a = m.M
	if l != 0 {
		goto O
	}
	b = 0
c:
	m.G0 = x + 16
	if b == 0 {
		c = ad
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bk == 19637168 {
		goto P
	}
	bl = 12
	cx = *(*int32)(unsafe.Add(a, uint32(bk+bl)))
	cy = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+bl)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cx
	cA = *(*int32)(unsafe.Add(a, _consts[7]))
	cB = Fn4454(m, cA, 16826279, e+16)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bm {
		c = ad
		goto a
	}
	ae = -1
	bn = bm + ae
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	if bn != 0 {
		c = ae
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, _consts[111]))
	if bo == 0 {
		goto Q
	}
	cC = *(*int32)(unsafe.Add(a, _consts[112]))
	cD = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, cC)
	a = m.M
Q:
	cE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+24)))
	m.T0[cF].(func(*base.Module, int32))(m, b)
	a = m.M
	c = ae
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l1
	B = -1
	aB = 1
	bP = m.G0
	s = bP - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = e + 48
	bQ = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[113])))
	if D == bQ {
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[113]))) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114]))) = bS + -1
	Fn2386(m, D)
	a = m.M
	j = D
S:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = -1
	aD = aB
	R = j + 16
	aE = 0
T:
	aF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aF + 4
	aG = 1
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aE&aG != 0 {
		S = aG
		goto U
	}
	bT = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+85))))
	S = int32(uint32(bU&64) >> 6)
U:
	aH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aH {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aH + 1
V:
	*(*int32)(unsafe.Add(a, uint32(R))) = E
	aI = aD + -1
	if aI != 0 {
		aD = aI
		R = R + 4
		aE = S
		goto T
	}
	if S == 0 {
		f = j
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+3836)))
	aL = aK + 4
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	T = j + -8
	*(*int32)(unsafe.Add(a, uint32(aM))) = T
	aN = j + -4
	bV = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM | bV&3
	aO = aJ + 3824
	bW = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bW + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aK
	*(*int32)(unsafe.Add(a, uint32(aL))) = T
	f = j
n:
	m.G0 = s + 16
	if f == 0 {
		c = B
		goto a
	}
	U = 0
	aP = Fn3310(m, 17038680)
	a = m.M
	if aP == U {
		d = U
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
W:
	t = Fn2800(m, aP, f)
	a = m.M
	if t == 0 {
		d = U
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, _consts[110]))
	V = Fn906(m, bX, t)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		d = V
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		d = V
		goto f
	}
	Fn2323(m, t)
	a = m.M
	d = V
f:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, _consts[111]))
	if aV == 0 {
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, _consts[112]))
	bZ = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, f, 1, bY)
	a = m.M
X:
	b0 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+24)))
	m.T0[b1].(func(*base.Module, int32))(m, f)
	a = m.M
o:
	if d == 0 {
		c = B
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aW != 0 {
		o = aW
		goto p
	}
	u = Fn4477(m)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = Fn1510(m, b2&-2)
	a = m.M
	if v != 0 {
		goto Y
	}
	if u == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto g
	}
	Fn2323(m, u)
	a = m.M
Z:
	if v != 0 {
		o = v
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		c = B
		goto a
	}
	W = -1
	a0 = aZ + W
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		c = W
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[111]))
	if a1 == 0 {
		goto aa
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[112]))
	b4 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, b3)
	a = m.M
aa:
	b5 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+24)))
	m.T0[b6].(func(*base.Module, int32))(m, d)
	a = m.M
	c = W
	goto a
j:
	Q = P
	goto l
z:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if ax < 1 {
		P = aw
		goto j
	}
	O = L + 16
	ay = ax
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if bO == i {
		goto ac
	}
	az = ay + -1
	if az == 0 {
		P = aw
		goto j
	}
	O = O + 4
	ay = az
	goto ab
ad:
	P = base.B2i32(i == 19638760)
	goto j
B:
	av = *(*int32)(unsafe.Add(a, uint32(N+128)))
	if av != 0 {
		N = av
		goto A
	}
	goto ad
ac:
	Q = 1
	goto l
ae:
	f = 0
	goto n
R:
	aC = Fn4590(m, 19637168, aB)
	a = m.M
	if aC != 0 {
		j = aC
		goto S
	}
	goto ae
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	b9 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if b9 == 19605132 {
		goto af
	}
	Fn4503(m, 16938136, 86)
	a = m.M
	g = 0
q:
	if g != 0 {
		goto ag
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		c = B
		goto a
	}
	X = -1
	a5 = a4 + X
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		c = X
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[111]))
	if a6 == 0 {
		goto ah
	}
	ca = *(*int32)(unsafe.Add(a, _consts[112]))
	cb = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, ca)
	a = m.M
ah:
	cc = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+24)))
	m.T0[cd].(func(*base.Module, int32))(m, d)
	a = m.M
	c = X
	goto a
g:
	goto Z
Y:
	Fn4456(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = v
	*(*int32)(unsafe.Add(a, uint32(v+12))) = l0
	goto g
ag:
	ce = Fn1183(m, d, g)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		w = d
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		w = d
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[111]))
	if a9 == 0 {
		goto ai
	}
	cf = *(*int32)(unsafe.Add(a, _consts[112]))
	cg = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, g, 1, cf)
	a = m.M
ai:
	ch = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+24)))
	m.T0[ci].(func(*base.Module, int32))(m, g)
	a = m.M
	w = d
	goto d
af:
	k = Fn4588(m, 19851308)
	a = m.M
	if k == 0 {
		g = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k+8))) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a3 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+16))) = b8 - b7&-2 + -128
	*(*int32)(unsafe.Add(a, uint32(k+12))) = o
	Fn4583(m, k)
	a = m.M
	g = k
	goto q
M:
	by = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < by {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = by + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 19619644
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < bz {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bz + 1
al:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l1
	goto u
k:
	ac = ab
	goto m
J:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if bd < 1 {
		ab = bc
		goto k
	}
	aa = Y + 16
	be = bd
am:
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ck == i {
		goto an
	}
	bf = be + -1
	if bf == 0 {
		ab = bc
		goto k
	}
	aa = aa + 4
	be = bf
	goto am
ao:
	ab = base.B2i32(i == 19638760)
	goto k
L:
	bb = *(*int32)(unsafe.Add(a, uint32(Z+128)))
	if bb != 0 {
		Z = bb
		goto K
	}
	goto ao
an:
	ac = 1
	goto m
N:
	bh = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if bh == 0 {
		goto ap
	}
	cn = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	if cn != 0 {
		b = 0
		goto c
	}
ap:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, F, cp, 16896653)
	a = m.M
	b = co
	goto c
O:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bg
	cq = Fn2373(m, l)
	a = m.M
	if cq != 0 {
		goto aq
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+12)))
	*(*int32)(unsafe.Add(a, uint32(x))) = cs
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[7]))
	cv = Fn4459(m, F, cu, 16904163, x)
	a = m.M
	G = ct
ar:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		b = G
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		b = G
		goto c
	}
	Fn2323(m, l)
	a = m.M
	b = G
	goto c
aq:
	cw = Fn910(m, F, l, 17018037, bg)
	a = m.M
	G = cw
	goto ar
P:
	bp = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 1 < bp {
		goto as
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cH
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bp
	cI = *(*int32)(unsafe.Add(a, _consts[7]))
	cJ = Fn4454(m, cI, 16918979, e)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bq {
		c = ad
		goto a
	}
	af = -1
	br = bq + af
	*(*int32)(unsafe.Add(a, uint32(b))) = br
	if br != 0 {
		c = af
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, _consts[111]))
	if bs == 0 {
		goto at
	}
	cK = *(*int32)(unsafe.Add(a, _consts[112]))
	cL = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, cK)
	a = m.M
at:
	cM = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+24)))
	m.T0[cN].(func(*base.Module, int32))(m, b)
	a = m.M
	c = af
	goto a
as:
	ag = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
au:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bu {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bu + 1
av:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ah
	ai = 0
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bv {
		c = ai
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	if bw != 0 {
		c = ai
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[111]))
	if bx == 0 {
		goto aw
	}
	cO = *(*int32)(unsafe.Add(a, _consts[112]))
	cP = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, cO)
	a = m.M
aw:
	cQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+24)))
	m.T0[cR].(func(*base.Module, int32))(m, b)
	a = m.M
	c = ai
	goto a
}
func Fn4140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ci, cj, b, X, I, Y, Z, aJ, aK, aL, aa, aM, ck, aN, ab, ac int32
	var cl, i, aO, aP, cm, cn, co, cp, w, cq, cr, cs, ct, cu, cv, cw int32
	var cx, aQ, o, cy, aR, aS, aT, cz, aU, aV, ad, aW, ae, J, cA, t int32
	var p, cB, cC, cD, cE, cF, cG, aX, x, aY, aZ, af, K, ag, a0, a1 int32
	var ah, ai, a2, a3, a4, aj, a5, a6, y, a7, a8, a9, ba, bb, bc, ak int32
	var bd, be, al, bf, am, z, cH, cI, cJ, cK, u, bg, cL, bh, bi, bj int32
	var j, an, bk, bl, cM, L, bm, cN, cO, cP, cQ, cR, bn, N, cS, d int32
	var ao, ap, aq, k, D, ar, bo, cT, bp, cU, bq, cV, br, cW, bs, cX int32
	var bt, cY, f, bu, bv, bw, bx, cZ, c0, by, bz, c1, c2, bA, c3, c4 int32
	var c5, c6, c7, E, bB, c8, as, bC, bD, c9, bE, at, da, g, O, db int32
	var dc, dd, P, de, au, Q, av, aw, bF, bG, bH, ax, bI, df, bJ, ay int32
	var az, dg, l, bK, bL, dh, di, dj, dk, A, dl, dm, dn, do, dp, dq int32
	var dr, ds, bM, q, dt, bN, bO, bP, bQ, bR, bS, aA, bT, aB, R, du int32
	var v, r, dv, dw, dx, dy, dz, dA, bU, B, bV, bW, aC, S, aD, bX int32
	var bY, aE, aF, bZ, b0, b1, aG, b2, b3, C, T, F, dB, b4, b5, U int32
	var G, b6, b7, b8, dC, dD, dE, dF, aH, b9, c, ca, cb, dG, dH, cc int32
	var n, H, cd, dI, ce, dJ, s, dK, cf, cg, ch, aI, dL, h, V, dM int32
	var dN, dO, W, dP, dQ, dR, dS, dT, dU, dV, e int32
	_, _, _, _, _, _, _, _, _, _, _, _ = cp, cs, cx, cC, cG, cR, dk, dn, ds, dw, dA, dT
	ci = 0
	cj = m.G0
	b = cj - 64
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = *(*int32)(unsafe.Add(a, _consts[115]))
	if X == I {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X+172)))
	if Y != 0 {
		goto H
	}
	Z = X
I:
	if Z != I {
		goto J
	}
	ac = 1
o:
	if ac == 0 {
		goto K
	}
G:
	cl = m.G0
	i = cl - 48
	m.G0 = i
	aO = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aP = *(*int32)(unsafe.Add(a, _consts[116]))
	if aO == aP {
		goto p
	}
	cm = Fn2866(m, aO, aP)
	a = m.M
	if cm != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 16839426
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = l1
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[7]))
	cp = Fn4454(m, co, 16954339, i+32)
	a = m.M
	o = cn
f:
	m.G0 = i + 48
	if o == 0 {
		e = ci
		goto a
	}
	cy = Fn4141(m, o, b+60, b+56)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto q
	}
	Fn2323(m, o)
	a = m.M
q:
	aT = 0
	if cy < aT {
		e = aT
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cz == -1 {
		goto g
	}
	aU = b + 52
	aV = b + 48
	ad = b + 44
	aW = 40
	ae = b + aW
	J = b + 36
	cA = m.G0
	t = cA - 32
	m.G0 = t
	p = *(*int32)(unsafe.Add(a, uint32(l1+aW)))
	if p != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 16799253
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	cC = Fn4454(m, cB, 16793923, t)
	a = m.M
	y = -1
d:
	m.G0 = t + 32
	if y < 0 {
		e = 0
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9 = base.I32_div_s(int32(2147483647), a8)
	if a7 <= a9 {
		bf = a7
		goto M
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bb = ba + a9
	bc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bb < bc {
		goto N
	}
	ak = bc
O:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	bd = ak - ba
	be = 0
	if be < bd {
		goto P
	}
	al = be
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	bf = al
M:
	am = 0
	z = bf * a8
	if -1 < z {
		goto R
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, cI, 16883995)
	a = m.M
	j = cH
j:
	if j != 0 {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bk {
		e = am
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bl
	if bl != 0 {
		e = am
		goto a
	}
	Fn2323(m, an)
	a = m.M
	e = am
a:
	m.G0 = b + 64
	return e
g:
	dU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dV = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, dV, dU, l1)
	a = m.M
	e = 0
	goto a
K:
	de = 0
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = *(*int32)(unsafe.Add(a, _consts[117]))
	if au == Q {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(au+172)))
	if av != 0 {
		goto U
	}
	aw = au
V:
	if aw != Q {
		goto W
	}
	az = 1
r:
	if az == 0 {
		goto X
	}
T:
	dg = m.G0
	l = dg - 48
	m.G0 = l
	bK = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bL = *(*int32)(unsafe.Add(a, _consts[116]))
	if bK == bL {
		goto s
	}
	dh = Fn2866(m, bK, bL)
	a = m.M
	if dh != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 16839458
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = l1
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[7]))
	dk = Fn4454(m, dj, 16954339, l+32)
	a = m.M
	q = di
h:
	m.G0 = l + 48
	if q == 0 {
		e = de
		goto a
	}
	dt = Fn4141(m, q, b+60, b+56)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto t
	}
	Fn2323(m, q)
	a = m.M
t:
	bP = 0
	if dt < bP {
		e = bP
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bQ == -1 {
		goto u
	}
	bR = b + 52
	bS = b + 48
	aA = b + 44
	bT = 40
	aB = b + bT
	R = b + 36
	du = m.G0
	v = du - 32
	m.G0 = v
	r = *(*int32)(unsafe.Add(a, uint32(l1+bT)))
	if r != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 16799253
	dv = *(*int32)(unsafe.Add(a, _consts[7]))
	dw = Fn4454(m, dv, 16793923, v)
	a = m.M
	C = -1
e:
	m.G0 = v + 32
	if C < 0 {
		e = 0
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F = 0
	dB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dB-b4 < b5 {
		c = F
		goto b
	}
	U = T + b4
	G = U + 16
	switch bQ {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	default:
		c = F
	}
b:
	ca = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ca {
		goto v
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cb
	if cb != 0 {
		goto v
	}
	Fn2323(m, T)
	a = m.M
v:
	if c&-2048 != 55296 {
		goto u
	}
	if uint32(c) < 1114112 {
		goto ae
	}
	dG = 0
	dH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, dH, 17019090)
	a = m.M
	s = dG
c:
	if s == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	dK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dK + b5
	cf = 17010674
	cg = 16
	ch = b + cg
	aI = 0
	dL = m.G0
	h = dL - cg
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cf
	V = Fn5126(m, cf, aI)
	a = m.M
	if V < aI {
		W = aI
		goto k
	}
	if V != 0 {
		goto af
	}
	W = 19619644
k:
	m.G0 = h + 16
	e = W
	goto a
l:
	ac = ab
	goto o
H:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if aL < 1 {
		ab = aK
		goto l
	}
	aa = Y + 16
	aM = aL
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ck == I {
		goto ah
	}
	aN = aM + -1
	if aN == 0 {
		ab = aK
		goto l
	}
	aa = aa + 4
	aM = aN
	goto ag
ai:
	ab = base.B2i32(I == 19638760)
	goto l
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(Z+128)))
	if aJ != 0 {
		Z = aJ
		goto I
	}
	goto ai
ah:
	ac = 1
	goto o
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(i))) = 16880858
		cq = 0
		cr = *(*int32)(unsafe.Add(a, _consts[7]))
		cs = Fn4454(m, cr, 16793923, i)
		a = m.M
		o = cq
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct+87))))
	if cu&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = 16880858
		*(*int32)(unsafe.Add(a, uint32(i)+20)) = 16878777
		cv = 0
		cw = *(*int32)(unsafe.Add(a, _consts[7]))
		cx = Fn4454(m, cw, 16834694, i+16)
		a = m.M
		o = cv
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		o = w
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ + 1
	o = w
	goto f
L:
	cD = *(*int32)(unsafe.Add(a, uint32(p+4)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+84)))
	if cE&268435456 == 0 {
		*(*int32)(unsafe.Add(a, uint32(t)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(t)+20)) = 16878777
		cF = *(*int32)(unsafe.Add(a, _consts[7]))
		cG = Fn4454(m, cF, 16834694, t+16)
		a = m.M
		y = -1
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aX + 1
aj:
	x = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if aV == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = x
ak:
	if ad|J == 0 {
		ag = -1
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	aZ = 0
	if aZ < aY {
		goto al
	}
	af = aZ
am:
	if af < x {
		goto an
	}
	K = x - base.B2i32(x != 0)
ao:
	if ad == 0 {
		ag = K
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = K
	ag = K
x:
	if ae|J == 0 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	a1 = 1
	if a1 < a0 {
		goto ap
	}
	ah = a1
aq:
	if ah < x {
		goto ar
	}
	ai = x
as:
	if ae == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ai
at:
	if J == 0 {
		goto y
	}
	a2 = ai - ag
	a3 = 0
	if a3 < a2 {
		goto au
	}
	a4 = a3
av:
	*(*int32)(unsafe.Add(a, uint32(J))) = a4
y:
	if aU == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	y = 0
	goto d
al:
	af = aY
	goto am
an:
	K = af
	goto ao
ap:
	ah = a0
	goto aq
ar:
	ai = ah
	goto as
au:
	a4 = a2
	goto av
aw:
	aj = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		y = aj
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		y = aj
		goto d
	}
	Fn2323(m, p)
	a = m.M
	y = aj
	goto d
N:
	ak = bb
	goto O
P:
	al = bd
	goto Q
S:
	cM = m.G0
	L = cM - 16
	m.G0 = L
	bm = *(*int32)(unsafe.Add(a, uint32(j+4)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bm+87))))
	if cN&8 != 0 {
		goto ax
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cO
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[7]))
	cR = Fn4454(m, cQ, 16920993, L)
	a = m.M
	bn = cP
ay:
	m.G0 = L + 16
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cS <= N {
		goto z
	}
	d = bn
	ao = N
	ap = N << 1
	aq = N << 2
az:
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ar = D & 32
	switch int32(uint32(D)>>2)&7 + -1 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
	}
	if ar == 0 {
		goto aC
	}
	if D&64 != 0 {
		goto aD
	}
	bs = 28
aE:
	bt = k + bs
aF:
	cY = *(*int32)(unsafe.Add(a, uint32(bt+aq)))
	f = cY
A:
	if f&-2048 == 55296 {
		goto aG
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto B
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto B
	}
	Fn2323(m, k)
	a = m.M
B:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	if bx != 0 {
		goto g
	}
	Fn2323(m, j)
	a = m.M
	goto g
R:
	if z == 0 {
		j = 19690960
		goto j
	}
	if !(uint32(z) < 2147483631) {
		cJ = 0
		cK = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, cK, 16905618)
		a = m.M
		j = cJ
		goto j
	}
	u = Fn2589(m, z+17)
	a = m.M
	if u == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 19575216
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < bg {
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = bg + 1
aI:
	Fn2386(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(u+8))) = z
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(u+z+16))) = uint8(cL)
	bi = u
aJ:
	bj = bi
aK:
	j = bj
	goto j
aH:
	bh = Fn4493(m)
	a = m.M
	if bh != 0 {
		bi = bh
		goto aJ
	}
	bj = 0
	goto aK
ax:
	bn = j + 16
	goto ay
z:
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bC {
		goto C
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bD
	if bD != 0 {
		goto C
	}
	Fn2323(m, as)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
	bE = 17010674
	at = 0
	da = m.G0
	g = da - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bE
	O = Fn5126(m, bE, at)
	a = m.M
	if O < at {
		P = at
		goto m
	}
	if O != 0 {
		goto aL
	}
	P = 19619644
m:
	m.G0 = g + 16
	e = P
	goto a
aB:
	if ar == 0 {
		goto aM
	}
	if D&64 != 0 {
		goto aN
	}
	bq = 28
aO:
	br = k + bq
aP:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(br+ap))))
	f = cW
	goto A
aA:
	if ar == 0 {
		goto aQ
	}
	if D&64 != 0 {
		goto aR
	}
	bo = 28
aS:
	bp = k + bo
aT:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bp+ao))))
	f = cU
	goto A
aQ:
	cT = *(*int32)(unsafe.Add(a, uint32(k+28)))
	bp = cT
	goto aT
aR:
	bo = 20
	goto aS
aM:
	cV = *(*int32)(unsafe.Add(a, uint32(k+28)))
	br = cV
	goto aP
aN:
	bq = 20
	goto aO
aC:
	cX = *(*int32)(unsafe.Add(a, uint32(k+28)))
	bt = cX
	goto aF
aD:
	bs = 20
	goto aE
aG:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	switch cZ {
	case 0:
		goto aU
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	case 4:
		goto aY
	default:
		E = d
	}
i:
	bB = ao + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bB < c8 {
		d = E
		ao = bB
		ap = ap + 2
		aq = aq + 4
		goto az
	}
	goto z
D:
	E = d + 4
	goto i
aX:
	c6 = 0
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(c6)
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(f)
	c7 = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(c7)
	goto D
aY:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(f)
	c4 = 0
	*(*uint16)(unsafe.Add(a, uint32(d+2))) = uint16(c4)
	c5 = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(c5)
	goto D
aV:
	bA = 8
	c3 = f<<(uint(bA)%32) | int32(uint32(f&65280)>>(uint(bA)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(c3)
	E = d + 2
	goto i
aW:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(f)
	E = d + 2
	goto i
aU:
	c0 = 237
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(c0)
	by = 63
	bz = 128
	c1 = f&by | bz
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(c1)
	c2 = int32(uint32(f)>>6)&by | bz
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(c2)
	E = d + 3
	goto i
aL:
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = db
	if O == 1 {
		dc = Fn5127(m, g+8, g+4)
		a = m.M
		P = dc
		goto m
	}
	dd = Fn5128(m, g+8, g+4, 0, O)
	a = m.M
	P = dd
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[7]))
	dT = Fn4454(m, dS, 16872883, b+32)
	a = m.M
	e = dR
	goto a
n:
	az = ay
	goto r
U:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, uint32(av+8)))
	if bH < 1 {
		ay = bG
		goto n
	}
	ax = av + 16
	bI = bH
aZ:
	df = *(*int32)(unsafe.Add(a, uint32(ax)))
	if df == Q {
		goto a0
	}
	bJ = bI + -1
	if bJ == 0 {
		ay = bG
		goto n
	}
	ax = ax + 4
	bI = bJ
	goto aZ
a1:
	ay = base.B2i32(Q == 19638760)
	goto n
W:
	bF = *(*int32)(unsafe.Add(a, uint32(aw+128)))
	if bF != 0 {
		aw = bF
		goto V
	}
	goto a1
a0:
	az = 1
	goto r
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(l))) = 16880858
		dl = 0
		dm = *(*int32)(unsafe.Add(a, _consts[7]))
		dn = Fn4454(m, dm, 16793923, l)
		a = m.M
		q = dl
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(A+4)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+87))))
	if dp&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = 16880858
		*(*int32)(unsafe.Add(a, uint32(l)+20)) = 16878777
		dq = 0
		dr = *(*int32)(unsafe.Add(a, _consts[7]))
		ds = Fn4454(m, dr, 16834694, l+16)
		a = m.M
		q = dq
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bM {
		q = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bM + 1
	q = A
	goto h
w:
	e = 0
	goto a
u:
	dP = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dQ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4458(m, dQ, dP, l1)
	a = m.M
	goto w
Y:
	dx = *(*int32)(unsafe.Add(a, uint32(r+4)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+84)))
	if dy&134217728 == 0 {
		*(*int32)(unsafe.Add(a, uint32(v)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(v)+20)) = 16817289
		dz = *(*int32)(unsafe.Add(a, _consts[7]))
		dA = Fn4454(m, dz, 16834694, v+16)
		a = m.M
		C = -1
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bU {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bU + 1
a2:
	B = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bS == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = B
a3:
	if aA|R == 0 {
		aD = -1
		goto E
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	bW = 0
	if bW < bV {
		goto a4
	}
	aC = bW
a5:
	if aC < B {
		goto a6
	}
	S = B - base.B2i32(B != 0)
a7:
	if aA == 0 {
		aD = S
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = S
	aD = S
E:
	if aB|R == 0 {
		goto F
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	bY = 1
	if bY < bX {
		goto a8
	}
	aE = bY
a9:
	if aE < B {
		goto ba
	}
	aF = B
bb:
	if aB == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = aF
bc:
	if R == 0 {
		goto F
	}
	bZ = aF - aD
	b0 = 0
	if b0 < bZ {
		goto bd
	}
	b1 = b0
be:
	*(*int32)(unsafe.Add(a, uint32(R))) = b1
F:
	if bR == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = r
	C = 0
	goto e
a4:
	aC = bV
	goto a5
a6:
	S = aC
	goto a7
a8:
	aE = bX
	goto a9
ba:
	aF = aE
	goto bb
bd:
	b1 = bZ
	goto be
bf:
	aG = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b2 {
		C = aG
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b3
	if b3 != 0 {
		C = aG
		goto e
	}
	Fn2323(m, r)
	a = m.M
	C = aG
	goto e
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	b9 = 8
	c = int32(uint32((aH^base.I32_rotr(aH, int32(16)))&-16711936)>>(uint(b9)%32)) ^ base.I32_rotr(aH, b9)
	goto b
ad:
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	c = dF
	goto b
aa:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(U+17))))
	c = dD<<8 | dE
	goto b
ab:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	c = dC
	goto b
Z:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b6&240 != 224 {
		c = F
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(U+17))))
	if b7&192 != 128 {
		c = F
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(U+18))))
	if b8&192 != 128 {
		c = F
		goto b
	}
	c = b7<<6&4032 | b6<<12&61440 | b8&63
	goto b
ae:
	if 255 < uint32(c) {
		goto bg
	}
	if uint32(c) < 128 {
		goto bh
	}
	cc = c<<5 + 19723380
bi:
	s = cc
	goto c
bg:
	n = Fn3297(m, 1, c)
	a = m.M
	if n != 0 {
		goto bj
	}
	s = 0
	goto c
bh:
	cc = c*24 + 19724404
	goto bi
bj:
	H = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if H&28 != 8 {
		goto bk
	}
	if H&32 == 0 {
		goto bl
	}
	if H&64 != 0 {
		goto bm
	}
	cd = 28
bn:
	*(*uint16)(unsafe.Add(a, uint32(n+cd))) = uint16(c)
	s = n
	goto c
bk:
	if H&32 == 0 {
		goto bo
	}
	if H&64 != 0 {
		goto bp
	}
	ce = 28
bq:
	*(*int32)(unsafe.Add(a, uint32(n+ce))) = c
	s = n
	goto c
bl:
	dI = *(*int32)(unsafe.Add(a, uint32(n+28)))
	*(*uint16)(unsafe.Add(a, uint32(dI))) = uint16(c)
	s = n
	goto c
bm:
	cd = 20
	goto bn
bo:
	dJ = *(*int32)(unsafe.Add(a, uint32(n+28)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = c
	s = n
	goto c
bp:
	ce = 20
	goto bq
af:
	dM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dM
	if V == 1 {
		dN = Fn5127(m, h+8, h+4)
		a = m.M
		W = dN
		goto k
	}
	dO = Fn5128(m, h+8, h+4, 0, V)
	a = m.M
	W = dO
	goto k
}
func Fn4398(m *base.Module, l0 int32) int32 {
	a := m.M
	var b8, c, b9, ca, b, cb, cc, cd, aB, ce, i, r, s, aa, d, aC int32
	var cf, H, cg, I, ch, aD, J, ci, ab, j, aE, aF, aG, aH, ac, aI int32
	var aJ, aK, ad, aL, aM, cj, t, aN, ck, cl, ae, cm, cn, co, u, aO int32
	var aP, cp, aQ, v, af, e, aR, cq, K, cr, L, cs, aS, N, ct, ag int32
	var k, aT, aU, aV, aW, ah, aX, aY, aZ, ai, a0, a1, cu, w, a2, cv int32
	var cw, aj, cx, cy, cz, x, a3, a4, cA, a5, y, ak, f, a6, cB, O int32
	var cC, P, cD, a7, Q, cE, al, l, a8, a9, ba, bb, am, bc, bd, be int32
	var an, bf, bg, cF, z, bh, cG, cH, ao, cI, cJ, cK, R, bi, bj, bk int32
	var cL, n, bl, bm, A, ap, g, bn, cM, S, cN, T, cO, bo, U, cP int32
	var aq, o, bp, bq, br, bs, ar, bt, bu, bv, as, bw, bx, cQ, B, by int32
	var cR, cS, at, cT, cU, cV, C, bz, bA, cW, bB, D, au, h, bC, cX int32
	var V, cY, W, cZ, bD, X, c0, av, p, bE, bF, bG, bH, aw, bI, bJ int32
	var bK, ax, bL, bM, c1, E, bN, c2, c3, ay, c4, c5, c6, F, bO, bP int32
	var c7, bQ, q, bR, bS, bT, bU, bV, bW, bX, bY, c8, c9, bZ, da, db int32
	var dc, b0, az, dd, b1, Y, b2, b3, de, df, b4, Z, b5, b6, G int32
	var b7, aA int64
	_, _, _, _, _, _, _, _, _, _, _ = cc, cn, co, cy, cz, cJ, cK, cU, cV, c5, c6
	b8 = m.G0
	c = b8 - 16
	m.G0 = c
	if l0 == 0 {
		goto x
	}
	if l0 != 19619644 {
		goto y
	}
x:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ca, 16935536)
	a = m.M
	G = b9
m:
	m.G0 = c + 16
	return G
y:
	b = Fn2576(m, 1, 24)
	a = m.M
	if b == 0 {
		cb = *(*int32)(unsafe.Add(a, _consts[0]))
		cc = Fn1228(m, cb)
		a = m.M
		G = 0
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(cd+84)))
	if aB&1073741824 != 0 {
		goto u
	}
	if -1 < aB {
		goto z
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0+87))))
	if ce&64 != 0 {
		goto u
	}
z:
	i = Fn2348(m, l0, 16894119)
	a = m.M
	if i != 0 {
		goto A
	}
	q = 16889473
a:
	bR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bR == 0 {
		goto B
	}
	Fn2578(m, bR)
	a = m.M
B:
	bS = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bS == 0 {
		goto C
	}
	Fn2578(m, bS)
	a = m.M
C:
	bT = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bT == 0 {
		goto D
	}
	Fn2578(m, bT)
	a = m.M
D:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	bU = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bU == 0 {
		goto E
	}
	Fn2578(m, bU)
	a = m.M
E:
	bV = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if bV == 0 {
		goto F
	}
	Fn2578(m, bV)
	a = m.M
F:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	bX = q
G:
	Fn2578(m, b)
	a = m.M
	bY = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[118]))
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	bZ = c9 + 88
	da = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY
	Fn4467(m, c8, bX)
	a = m.M
	db = 0
	dc = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = dc + 88
	az = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = db
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(az+32))) = uint8(dd)
	b1 = az + 28
	Y = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = da
	if Y == 0 {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b2 {
		goto n
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b3
	if b3 != 0 {
		goto n
	}
	Fn2323(m, Y)
	a = m.M
n:
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = df + 88
	Z = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = az
	if Z == de {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6
	if b6 != 0 {
		goto o
	}
	Fn2323(m, Z)
	a = m.M
o:
	G = bY
	goto m
u:
	bW = Fn4399(m, b, l0)
	a = m.M
	if bW == 0 {
		G = b
		goto m
	}
	bX = bW
	goto G
A:
	r = 1
	s = Fn2348(m, i, 16943086)
	a = m.M
	if s == 0 {
		n = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	aa = 0
	d = Fn3380(m, s, c+12)
	a = m.M
	if d == aa {
		u = aa
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d&3 == 0 {
		j = d
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cf != 0 {
		goto H
	}
	aN = d - d
I:
	if aC == aN {
		goto J
	}
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cl, 16842831)
	a = m.M
	u = ck
p:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = u
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		aQ = u
		goto K
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto L
	}
	Fn2323(m, s)
	a = m.M
L:
	cp = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aQ = cp
K:
	if aQ == 0 {
		n = r
		goto b
	}
	v = Fn2348(m, i, 16943047)
	a = m.M
	if v == 0 {
		n = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	af = 0
	e = Fn3380(m, v, c+12)
	a = m.M
	if e == af {
		x = af
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e&3 == 0 {
		k = e
		goto d
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cq != 0 {
		goto M
	}
	a2 = e - e
N:
	if aR == a2 {
		goto O
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cw, 16842831)
	a = m.M
	x = cv
q:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = x
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		a5 = x
		goto P
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto Q
	}
	Fn2323(m, v)
	a = m.M
Q:
	cA = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a5 = cA
P:
	if a5 == 0 {
		n = r
		goto b
	}
	y = Fn2348(m, i, 16943095)
	a = m.M
	if y == 0 {
		n = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	ak = 0
	f = Fn3380(m, y, c+12)
	a = m.M
	if f == ak {
		R = ak
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f&3 == 0 {
		l = f
		goto e
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cB != 0 {
		goto R
	}
	bh = f - f
S:
	if a6 == bh {
		goto T
	}
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cH, 16842831)
	a = m.M
	R = cG
r:
	bi = b + 12
	*(*int32)(unsafe.Add(a, uint32(bi))) = R
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto v
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto v
	}
	Fn2323(m, y)
	a = m.M
v:
	cL = *(*int32)(unsafe.Add(a, uint32(bi)))
	n = base.B2i32(cL == 0)
b:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto w
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto w
	}
	Fn2323(m, i)
	a = m.M
w:
	if n == 0 {
		goto U
	}
	q = 16787306
	goto a
J:
	ae = Fn2575(m, aC+1)
	a = m.M
	if ae != 0 {
		goto V
	}
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = Fn1228(m, cm)
	a = m.M
	u = aa
	goto p
f:
	aN = t - d
	goto I
c:
	aE = j + -5
	aF = j + -4
W:
	aG = 4
	aH = aE + aG
	ac = aF + aG
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	aJ = -2139062144
	if (16843008-aI|aI)&aJ == aJ {
		aE = aH
		aF = ac
		goto W
	}
	aK = aH
	ad = ac
X:
	aL = 1
	aM = aK + aL
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cj != 0 {
		aK = aM
		ad = ad + aL
		goto X
	}
	t = aM
	goto f
H:
	H = d + 1
	if H&3 == 0 {
		j = H
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cg == 0 {
		t = H
		goto f
	}
	I = d + 2
	if I&3 == 0 {
		j = I
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ch == 0 {
		t = I
		goto f
	}
	aD = 3
	J = d + aD
	if J&aD == 0 {
		j = J
		goto c
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ci == 0 {
		t = J
		goto f
	}
	ab = d + 4
	if ab&3 != 0 {
		t = ab
		goto f
	}
	j = ab
	goto c
V:
	co = Fn9535(m, ae, d)
	a = m.M
	u = ae
	goto p
O:
	aj = Fn2575(m, aR+1)
	a = m.M
	if aj != 0 {
		goto Y
	}
	cx = *(*int32)(unsafe.Add(a, _consts[0]))
	cy = Fn1228(m, cx)
	a = m.M
	x = af
	goto q
g:
	a2 = w - e
	goto N
d:
	aT = k + -5
	aU = k + -4
Z:
	aV = 4
	aW = aT + aV
	ah = aU + aV
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	aY = -2139062144
	if (16843008-aX|aX)&aY == aY {
		aT = aW
		aU = ah
		goto Z
	}
	aZ = aW
	ai = ah
aa:
	a0 = 1
	a1 = aZ + a0
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cu != 0 {
		aZ = a1
		ai = ai + a0
		goto aa
	}
	w = a1
	goto g
M:
	K = e + 1
	if K&3 == 0 {
		k = K
		goto d
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cr == 0 {
		w = K
		goto g
	}
	L = e + 2
	if L&3 == 0 {
		k = L
		goto d
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cs == 0 {
		w = L
		goto g
	}
	aS = 3
	N = e + aS
	if N&aS == 0 {
		k = N
		goto d
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ct == 0 {
		w = N
		goto g
	}
	ag = e + 4
	if ag&3 != 0 {
		w = ag
		goto g
	}
	k = ag
	goto d
Y:
	cz = Fn9535(m, aj, e)
	a = m.M
	x = aj
	goto q
T:
	ao = Fn2575(m, a6+1)
	a = m.M
	if ao != 0 {
		goto ab
	}
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = Fn1228(m, cI)
	a = m.M
	R = ak
	goto r
h:
	bh = z - f
	goto S
e:
	a8 = l + -5
	a9 = l + -4
ac:
	ba = 4
	bb = a8 + ba
	am = a9 + ba
	bc = *(*int32)(unsafe.Add(a, uint32(am)))
	bd = -2139062144
	if (16843008-bc|bc)&bd == bd {
		a8 = bb
		a9 = am
		goto ac
	}
	be = bb
	an = am
ad:
	bf = 1
	bg = be + bf
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cF != 0 {
		be = bg
		an = an + bf
		goto ad
	}
	z = bg
	goto h
R:
	O = f + 1
	if O&3 == 0 {
		l = O
		goto e
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cC == 0 {
		z = O
		goto h
	}
	P = f + 2
	if P&3 == 0 {
		l = P
		goto e
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cD == 0 {
		z = P
		goto h
	}
	a7 = 3
	Q = f + a7
	if Q&a7 == 0 {
		l = Q
		goto e
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cE == 0 {
		z = Q
		goto h
	}
	al = f + 4
	if al&3 != 0 {
		z = al
		goto h
	}
	l = al
	goto e
ab:
	cK = Fn9535(m, ao, f)
	a = m.M
	R = ao
	goto r
U:
	A = Fn2348(m, l0, 16875789)
	a = m.M
	if A == 0 {
		q = 16889395
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	ap = 0
	g = Fn3380(m, A, c+12)
	a = m.M
	if g == ap {
		C = ap
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g&3 == 0 {
		o = g
		goto i
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cM != 0 {
		goto ae
	}
	by = g - g
af:
	if bn == by {
		goto ag
	}
	cR = 0
	cS = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cS, 16842831)
	a = m.M
	C = cR
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = C
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		bB = C
		goto ah
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto ai
	}
	Fn2323(m, A)
	a = m.M
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bB = cW
ah:
	if bB != 0 {
		goto aj
	}
	q = 16907063
	goto a
ag:
	at = Fn2575(m, bn+1)
	a = m.M
	if at != 0 {
		goto ak
	}
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	cU = Fn1228(m, cT)
	a = m.M
	C = ap
	goto s
j:
	by = B - g
	goto af
i:
	bp = o + -5
	bq = o + -4
al:
	br = 4
	bs = bp + br
	ar = bq + br
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	bu = -2139062144
	if (16843008-bt|bt)&bu == bu {
		bp = bs
		bq = ar
		goto al
	}
	bv = bs
	as = ar
am:
	bw = 1
	bx = bv + bw
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cQ != 0 {
		bv = bx
		as = as + bw
		goto am
	}
	B = bx
	goto j
ae:
	S = g + 1
	if S&3 == 0 {
		o = S
		goto i
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cN == 0 {
		B = S
		goto j
	}
	T = g + 2
	if T&3 == 0 {
		o = T
		goto i
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if cO == 0 {
		B = T
		goto j
	}
	bo = 3
	U = g + bo
	if U&bo == 0 {
		o = U
		goto i
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cP == 0 {
		B = U
		goto j
	}
	aq = g + 4
	if aq&3 != 0 {
		B = aq
		goto j
	}
	o = aq
	goto i
ak:
	cV = Fn9535(m, at, g)
	a = m.M
	C = at
	goto s
aj:
	D = Fn2348(m, l0, 16781257)
	a = m.M
	if D == 0 {
		q = 16889345
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	au = 0
	h = Fn3380(m, D, c+12)
	a = m.M
	if h == au {
		F = au
		goto t
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h&3 == 0 {
		p = h
		goto k
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cX != 0 {
		goto an
	}
	bN = h - h
ao:
	if bC == bN {
		goto ap
	}
	c2 = 0
	c3 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, c3, 16842831)
	a = m.M
	F = c2
t:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = F
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bO {
		bQ = F
		goto aq
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bP
	if bP != 0 {
		goto ar
	}
	Fn2323(m, D)
	a = m.M
ar:
	c7 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bQ = c7
aq:
	if bQ != 0 {
		G = b
		goto m
	}
	q = 16781280
	goto a
ap:
	ay = Fn2575(m, bC+1)
	a = m.M
	if ay != 0 {
		goto as
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = Fn1228(m, c4)
	a = m.M
	F = au
	goto t
l:
	bN = E - h
	goto ao
k:
	bE = p + -5
	bF = p + -4
at:
	bG = 4
	bH = bE + bG
	aw = bF + bG
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	bJ = -2139062144
	if (16843008-bI|bI)&bJ == bJ {
		bE = bH
		bF = aw
		goto at
	}
	bK = bH
	ax = aw
au:
	bL = 1
	bM = bK + bL
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if c1 != 0 {
		bK = bM
		ax = ax + bL
		goto au
	}
	E = bM
	goto l
an:
	V = h + 1
	if V&3 == 0 {
		p = V
		goto k
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if cY == 0 {
		E = V
		goto l
	}
	W = h + 2
	if W&3 == 0 {
		p = W
		goto k
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cZ == 0 {
		E = W
		goto l
	}
	bD = 3
	X = h + bD
	if X&bD == 0 {
		p = X
		goto k
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if c0 == 0 {
		E = X
		goto l
	}
	av = h + 4
	if av&3 != 0 {
		E = av
		goto l
	}
	p = av
	goto k
as:
	c6 = Fn9535(m, ay, h)
	a = m.M
	F = ay
	goto t
}
func Fn4802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b6, g, e, ak, b7, b8, W, f, b9, l, ca, cb, x, al, am, an int32
	var ao, ap, cc, aq, cd, ce, ar, as, i, at, cf, X, au, cg, av, ch int32
	var n, ci, cj, y, aw, ax, ay, az, aA, ck, aB, cl, cm, aC, aD, p int32
	var aE, aF, aG, cn, aH, aI, co, aJ, aK, aL, cp, aM, cq, aN, aO, cr int32
	var aP, b, aQ, aR, t, G, Y, aS, aT, aU, Z, aV, aa, aW, aX, cs int32
	var aY, aZ, a0, a1, r, a2, u, H, ct, ab, cu, cv, a3, z, I, cw int32
	var a4, a5, a6, a7, a8, v, a9, ba, cx, bb, bc, bd, cy, be, cz, J int32
	var k, ac, ad, bf, bg, o, A, K, cA, ae, cB, cC, bh, B, L, cD int32
	var bi, bj, bk, bl, bm, w, bn, bo, cE, bp, bq, br, cF, bs, cG, N int32
	var h, cH, O, cI, s, cJ, cK, bt, cL, bu, bv, cM, C, bw, cN, bx int32
	var cO, cP, af, by, P, bz, bA, D, bB, bC, bD, bE, bF, bG, bH, bI int32
	var cQ, Q, bJ, R, bK, bL, bM, cR, bN, bO, bP, cS, j, S, bQ, cT int32
	var cU, cV, bR, cW, E, cX, bS, ag, T, cY, bT, cZ, bU, ah, U, c0 int32
	var bV, V, c1, bW, q, bX, bY, c, d, bZ, b0, b1, b2, ai, aj, c2 int32
	var F, b3, b4, b5 int32
	_, _, _ = cc, ck, cL
	b6 = m.G0
	g = b6 - 48
	m.G0 = g
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = 19583232
	if l0 != 0 {
		goto E
	}
	ai = 16898556
	aj = ak
s:
	c2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	F = Fn3310(m, ai)
	a = m.M
	if F == 0 {
		goto e
	}
	Fn4458(m, e, c2, F)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto e
	}
	Fn2323(m, F)
	a = m.M
e:
	Fn4743(m, e)
	a = m.M
	b5 = 0
F:
	m.G0 = g + 48
	return b5
E:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+87))))
	if b8&16 == 0 {
		ai = 16878675
		aj = 19583208
		goto s
	}
	if !(0 <= l4) {
		ai = 16984533
		aj = ak
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+8)))
	f = Fn4801(m, e, l0, l1, l4)
	a = m.M
	if f == 0 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	l = *(*int32)(unsafe.Add(a, uint32(b9+3848)))
	if l != 0 {
		goto G
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[98]))
	x = Fn3310(m, 16820272)
	a = m.M
	if x == ca {
		goto j
	}
	Fn4458(m, e, cb, x)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am != 0 {
		goto j
	}
	Fn2323(m, x)
	a = m.M
j:
	at = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if at == 0 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if cf == 0 {
		goto f
	}
t:
	bY = 0
	c = bY
	d = bY
a:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto u
	}
	Fn2323(m, f)
	a = m.M
u:
	if c == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	if d != 0 {
		b5 = d
		goto F
	}
	goto e
g:
	if l3 == 0 {
		goto v
	}
	if l3 == 19619644 {
		goto v
	}
	aQ = 0
	aR = Fn2345(m, l3)
	a = m.M
	if aR < aQ {
		c = b
		d = aQ
		goto a
	}
	if aR != 0 {
		goto H
	}
v:
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l4 == 0 {
		goto I
	}
	if t < 1 {
		goto J
	}
I:
	G = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Y < t {
		Z = Y
		goto w
	}
	if t <= -1 {
		goto K
	}
	Z = t
w:
	aV = Z - G
	if 1 <= aV {
		goto L
	}
	r = -1
M:
	switch r + 2 {
	case 0:
		c = b
		d = G
		goto a
	case 1:
		goto N
	default:
	}
	if l4 != 0 {
		goto O
	}
	u = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r < H {
		goto P
	}
	ct = Fn3457(m, l0)
	a = m.M
	k = ct
h:
	if k == 0 {
		c = b
		d = u
		goto a
	}
	ac = 0
	ad = Fn4802(m, k, ac, e, ac, ac)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		c = b
		d = ad
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		c = b
		d = ad
		goto a
	}
	Fn2323(m, k)
	a = m.M
	c = b
	d = ad
	goto a
f:
	cr = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aP = Fn4803(m, cr, f, 19704880)
	a = m.M
	if aP == 0 {
		goto t
	}
	b = aP
	goto g
Q:
	if i == 19619644 {
		goto R
	}
	X = 0
	au = e + 8
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	av = Fn4742(m, cg, i, f)
	a = m.M
	if av < X {
		c = i
		d = X
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(au)))
	n = *(*int32)(unsafe.Add(a, uint32(ch+3848)))
	if n != 0 {
		goto S
	}
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[98]))
	y = Fn3310(m, 16820272)
	a = m.M
	if y == ci {
		goto b
	}
	Fn4458(m, e, cj, y)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto b
	}
	Fn2323(m, y)
	a = m.M
b:
	aG = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if aG == 0 {
		goto T
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if cn != 0 {
		c = i
		d = X
		goto a
	}
T:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto x
	}
	Fn2323(m, i)
	a = m.M
x:
	co = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aJ = Fn4803(m, co, f, 19704880)
	a = m.M
	if aJ == 0 {
		goto t
	}
	b = aJ
	goto g
G:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
U:
	ao = g + 44
	ap = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ap == 19611248 {
		goto V
	}
	if ap != 19614240 {
		goto W
	}
V:
	cc = Fn1954(m, l, f, ao)
	a = m.M
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto y
	}
	Fn2323(m, l)
	a = m.M
y:
	i = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if i != 0 {
		goto Q
	}
	goto j
W:
	aq = Fn506(m, l, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq
	if aq != 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, _consts[119]))
	ce = Fn4474(m, cd)
	a = m.M
	if ce == 0 {
		goto n
	}
	Fn4479(m)
	a = m.M
	goto n
R:
	aN = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, _consts[103])) = aO
	if aO != 0 {
		goto f
	}
	Fn2323(m, 19619644)
	a = m.M
	goto f
X:
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aL
	if aL != 0 {
		goto z
	}
	Fn2323(m, p)
	a = m.M
z:
	if av != 0 {
		b = i
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(W+3896)))
	if cp == 0 {
		b = i
		goto g
	}
	aM = 0
	cq = Fn4804(m, e, f, 1)
	a = m.M
	if aM <= cq {
		b = i
		goto g
	}
	c = i
	d = aM
	goto a
S:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ay + 1
Y:
	az = g + 44
	aA = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aA == 19611248 {
		goto Z
	}
	if aA != 19614240 {
		goto aa
	}
Z:
	ck = Fn1954(m, n, f, az)
	a = m.M
o:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto A
	}
	Fn2323(m, n)
	a = m.M
A:
	p = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if p == i {
		goto X
	}
	if p == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto b
	}
	Fn2323(m, p)
	a = m.M
	goto b
aa:
	aB = Fn506(m, n, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az))) = aB
	if aB != 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, _consts[119]))
	cm = Fn4474(m, cl)
	a = m.M
	if cm == 0 {
		goto o
	}
	Fn4479(m)
	a = m.M
	goto o
d:
	c = b
	d = b
	goto a
H:
	bI = 0
	cQ = m.G0
	Q = cQ - 16
	m.G0 = Q
	bJ = Fn2340(m, b, 19702572, Q+12)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if R == bI {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto p
	}
	Fn2323(m, R)
	a = m.M
p:
	m.G0 = Q + 16
	if bJ < 0 {
		c = b
		d = bI
		goto a
	}
	if bJ == 0 {
		goto ab
	}
	bM = *(*int32)(unsafe.Add(a, uint32(W+3856)))
	cR = *(*int32)(unsafe.Add(a, uint32(W+3872)))
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bN
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cR
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	bO = 16
	bP = g + bO
	cS = m.G0
	j = cS - bO
	m.G0 = j
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if bM == bN {
		goto ac
	}
	bR = 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bM | bR
	cW = Fn2368(m, S, j+12, 19705068, j+8)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if -1 < cW {
		goto ad
	}
	if E&1 != 0 {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	bS = cX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bS
	if bS != 0 {
		goto B
	}
	Fn2323(m, E)
	a = m.M
B:
	ag = 0
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if T&1 != 0 {
		q = ag
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(T)))
	bT = cY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bT
	if bT != 0 {
		q = ag
		goto c
	}
	Fn2323(m, T)
	a = m.M
	q = ag
c:
	m.G0 = j + 16
	c = b
	d = q
	goto a
J:
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bH {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bH + 1
	goto d
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 1
	goto d
K:
	aS = Y + t
	aT = 0
	if aT < aS {
		goto ae
	}
	aU = aT
af:
	Z = aU
	goto w
ae:
	aU = aS
	goto af
L:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aW = int32(uint32(aa)>>2) & 7
	if aa&32 == 0 {
		goto ag
	}
	if aa&64 != 0 {
		goto ah
	}
	aX = 28
ai:
	aY = l0 + aX
aj:
	aZ = -1
	a0 = Fn3378(m, aY+aW*G, aW, aV, 46, 1)
	a = m.M
	if a0 == aZ {
		goto ak
	}
	a1 = a0 + G
al:
	r = a1
	goto M
ag:
	cs = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aY = cs
	goto aj
ah:
	aX = 20
	goto ai
ak:
	a1 = aZ
	goto al
O:
	o = 0
	A = *(*int32)(unsafe.Add(a, uint32(f+8)))
	K = r - t + A
	if K < A {
		goto am
	}
	cA = Fn3457(m, f)
	a = m.M
	h = cA
i:
	if h == 0 {
		c = b
		d = o
		goto a
	}
	cH = m.G0
	O = cH - 16
	m.G0 = O
	cI = *(*int32)(unsafe.Add(a, uint32(e+8)))
	s = *(*int32)(unsafe.Add(a, uint32(cI+3848)))
	if s != 0 {
		goto an
	}
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn4466(m, e, cK, 16820272)
	a = m.M
	C = cJ
ao:
	m.G0 = O + 16
	if C != 0 {
		goto ap
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if bw == 0 {
		goto aq
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	if cN != 0 {
		goto ar
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	bx = 0
	cO = *(*int32)(unsafe.Add(a, _consts[119]))
	cP = m.G0
	af = cP - 16
	m.G0 = af
	by = e + 88
	P = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bx
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = g
	if P == bx {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto q
	}
	Fn2323(m, P)
	a = m.M
q:
	D = Fn3324(m, 16926848, g)
	a = m.M
	if D == 0 {
		goto r
	}
	Fn4458(m, e, cO, D)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		goto r
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	if bC != 0 {
		goto r
	}
	Fn2323(m, D)
	a = m.M
r:
	m.G0 = af + 16
ar:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		c = b
		d = o
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		c = b
		d = o
		goto a
	}
	Fn2323(m, h)
	a = m.M
	c = b
	d = o
	goto a
P:
	if r < H {
		goto as
	}
	ab = H
at:
	if !(-1 < ab) {
		cu = 0
		cv = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, cv, 16906276)
		a = m.M
		k = cu
		goto h
	}
	a3 = 19697544
	if r < u {
		J = a3
		goto k
	}
	if H <= u {
		J = a3
		goto k
	}
	z = ab - u
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if I&64 == 0 {
		goto au
	}
	if I&32 == 0 {
		goto av
	}
	a4 = l0 + 20
aw:
	a5 = a4 + u
	if z != 1 {
		goto ax
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	a7 = a6 & 255
	if a6 < 0 {
		goto ay
	}
	a8 = a7*24 + 19724404
az:
	k = a8
	goto h
as:
	ab = r
	goto at
k:
	k = J
	goto h
au:
	bc = l0 + 28
	bd = int32(uint32(I)>>2) & 7
	if I&32 != 0 {
		be = bc
		goto aA
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = cy
aA:
	cz = Fn3316(m, bd, be+bd*u, z)
	a = m.M
	J = cz
	goto k
av:
	cw = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	a4 = cw
	goto aw
ax:
	v = Fn3297(m, z, 127)
	a = m.M
	if v != 0 {
		goto aB
	}
	k = 0
	goto h
ay:
	a8 = a7<<5 + 19723380
	goto az
aB:
	a9 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if a9&32 == 0 {
		goto aC
	}
	if a9&64 != 0 {
		goto aD
	}
	ba = 28
aE:
	bb = v + ba
aF:
	if z == 0 {
		J = v
		goto k
	}
	base.MemoryCopy(m, bb, a5, z)
	k = v
	goto h
aC:
	cx = *(*int32)(unsafe.Add(a, uint32(v+28)))
	bb = cx
	goto aF
aD:
	ba = 20
	goto aE
am:
	if K < A {
		goto aG
	}
	ae = A
aH:
	if !(-1 < ae) {
		cB = 0
		cC = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, cC, 16906276)
		a = m.M
		h = cB
		goto i
	}
	bh = 19697544
	if K < o {
		N = bh
		goto l
	}
	if A <= o {
		N = bh
		goto l
	}
	B = ae - o
	L = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if L&64 == 0 {
		goto aI
	}
	if L&32 == 0 {
		goto aJ
	}
	bi = f + 20
aK:
	bj = bi + o
	if B != 1 {
		goto aL
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	bl = bk & 255
	if bk < 0 {
		goto aM
	}
	bm = bl*24 + 19724404
aN:
	h = bm
	goto i
aG:
	ae = K
	goto aH
l:
	h = N
	goto i
aI:
	bq = f + 28
	br = int32(uint32(L)>>2) & 7
	if L&32 != 0 {
		bs = bq
		goto aO
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = cF
aO:
	cG = Fn3316(m, br, bs+br*o, B)
	a = m.M
	N = cG
	goto l
aJ:
	cD = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bi = cD
	goto aK
aL:
	w = Fn3297(m, B, 127)
	a = m.M
	if w != 0 {
		goto aP
	}
	h = 0
	goto i
aM:
	bm = bl<<5 + 19723380
	goto aN
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if bn&32 == 0 {
		goto aQ
	}
	if bn&64 != 0 {
		goto aR
	}
	bo = 28
aS:
	bp = w + bo
aT:
	if B == 0 {
		N = w
		goto l
	}
	base.MemoryCopy(m, bp, bj, B)
	h = w
	goto i
aQ:
	cE = *(*int32)(unsafe.Add(a, uint32(w+28)))
	bp = cE
	goto aT
aR:
	bo = 20
	goto aS
ap:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if bF <= 1073741823 {
		goto aU
	}
	c = b
	d = C
	goto a
an:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bt + 1
aV:
	cL = Fn510(m, s, h, O+12)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto C
	}
	Fn2323(m, s)
	a = m.M
C:
	cM = *(*int32)(unsafe.Add(a, uint32(O)+12))
	C = cM
	goto ao
aU:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG != 0 {
		c = b
		d = C
		goto a
	}
	Fn2323(m, h)
	a = m.M
	c = b
	d = C
	goto a
ab:
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bX {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bX + 1
	goto d
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(S+88)))
	if bQ == 0 {
		goto aW
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	if cT != 0 {
		q = 0
		goto c
	}
aW:
	cU = 0
	cV = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, S, cV, 16896653)
	a = m.M
	q = cU
	goto c
ad:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bP
	bU = -2
	ah = Fn922(m, S, cZ&bU, E&bU, bP)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if U&1 != 0 {
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	bV = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bV
	if bV != 0 {
		goto D
	}
	Fn2323(m, U)
	a = m.M
D:
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if V&1 != 0 {
		q = ah
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(V)))
	bW = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bW
	if bW != 0 {
		q = ah
		goto c
	}
	Fn2323(m, V)
	a = m.M
	q = ah
	goto c
}
func Fn4807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bZ, b, b0, b1, N, b2, b3, O, al, A, am, an, t, ao, ap, aq int32
	var b4, u, ar, as, d, b5, b6, at, h, au, b7, b8, av, b9, aw, o int32
	var ca, cb, ax, ay, cc, cd, ce, cf, az, cg, v, ch, B, C, ci, cj int32
	var aA, i, aB, P, aC, aD, aE, D, ck, cl, Q, aF, aG, aH, aI, aJ int32
	var aK, R, aL, cm, aM, cn, E, w, aN, c, co, cp, f, aO, S, T int32
	var cq, j, U, cr, cs, ct, aP, aQ, p, cu, aR, aS, cv, aT, cw, aU int32
	var aV, cx, aW, aX, aY, cy, x, aZ, a0, a1, F, G, V, a2, a3, a4 int32
	var a5, a6, a7, y, W, a8, a9, ba, bb, bc, bd, be, bf, cz, bg, cA int32
	var cB, bh, X, bi, cC, bj, cD, bk, cE, Y, cF, bl, cG, Z, bm, H int32
	var bn, bo, z, bp, bq, q, I, cH, br, cI, cJ, bs, bt, aa, ab, bu int32
	var bv, ac, bw, ad, ae, bx, by, bz, af, bA, cK, bB, ag, ah, bC, ai int32
	var cL, cM, cN, aj, bD, cO, r, bE, cP, cQ, k, bF, cR, J, bG, bH int32
	var K, bI, cS, cT, ak, bJ, cU, bK, cV, s, bL, cW, cX, l, bM, cY int32
	var bN, bO, bP, bQ, cZ, bR, bS, e, bT, bU, n, bV, bW, L, bX, bY int32
	var g int32
	_ = cx
	bZ = m.G0
	b = bZ - 96
	m.G0 = b
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+87))))
	if b1&16 != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	N = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[7]))
	b3 = m.G0
	O = b3 - 16
	m.G0 = O
	al = l0 + 88
	A = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	if A == N {
		goto d
	}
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
	t = Fn3324(m, 16954498, b)
	a = m.M
	if t == 0 {
		goto e
	}
	Fn4458(m, l0, b2, t)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto e
	}
	Fn2323(m, t)
	a = m.M
e:
	m.G0 = O + 16
	g = N
b:
	m.G0 = b + 96
	return g
J:
	if -1 < l6 {
		goto K
	}
	aq = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn3310(m, 16984533)
	a = m.M
	if u == aq {
		goto f
	}
	Fn4458(m, l0, b4, u)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto f
	}
	Fn2323(m, u)
	a = m.M
f:
	g = aq
	goto b
K:
	d = Fn4801(m, l0, l1, l3, l6)
	a = m.M
	if d == 0 {
		g = 0
		goto b
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(b6+56)))
	if at == b5 {
		goto r
	}
	h = at
L:
	au = int32(*(*int8)(unsafe.Add(a, uint32(h+38))))
	if 2 < au {
		goto s
	}
	if au != 1 {
		goto M
	}
	o = h
t:
	if o == 0 {
		goto N
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o+12)))
	cb = *(*int32)(unsafe.Add(a, uint32(o+20)))
	if ca == cb {
		goto O
	}
N:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto u
	}
	Fn2323(m, d)
	a = m.M
u:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[108]))
	Fn4467(m, cd, 16869372)
	a = m.M
	g = cc
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if l5 != 0 {
		goto P
	}
	w = 19619644
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		c = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aN + 1
	c = w
v:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(cp+3884)))
	if f == co {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aO + 1
R:
	S = 19702160
	T = b + 88
	cq = m.G0
	j = cq - 16
	m.G0 = j
	U = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if U == 19614240 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(U+84)))
	if cr&536870912 != 0 {
		goto g
	}
	cs = Fn2866(m, U, 19614240)
	a = m.M
	if cs != 0 {
		goto g
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	V = -1
x:
	m.G0 = j + 16
	if -1 < V {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto y
	}
	Fn2323(m, f)
	a = m.M
y:
	e = 0
a:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		n = e
		goto h
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		n = e
		goto h
	}
	Fn2323(m, c)
	a = m.M
	n = e
h:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto z
	}
	Fn2323(m, d)
	a = m.M
z:
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L == 0 {
		g = n
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		g = n
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		g = n
		goto b
	}
	Fn2323(m, L)
	a = m.M
	g = n
	goto b
r:
	o = 0
	goto t
s:
	aw = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aw != 0 {
		h = aw
		goto L
	}
	goto r
M:
	b7 = *(*int32)(unsafe.Add(a, uint32(h+28)))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	av = b8 & -2
	b9 = *(*int32)(unsafe.Add(a, uint32(av+120)))
	if uint32(b7) < uint32(av+b9<<1+128) {
		goto s
	}
	o = h
	goto t
P:
	ce = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce+87))))
	if cf&16 == 0 {
		w = l5
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	az = 1
	cg = m.G0
	v = cg - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b + 64
	ch = 0
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113])))
	if C == ch {
		goto T
	}
	ci = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113]))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[114]))) = cj + -1
	Fn2386(m, C)
	a = m.M
	i = C
U:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	aB = az
	P = i + 16
	aC = 0
V:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aD + 4
	aE = 1
	D = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aC&aE != 0 {
		Q = aE
		goto W
	}
	ck = *(*int32)(unsafe.Add(a, uint32(D+4)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck+85))))
	Q = int32(uint32(cl&64) >> 6)
W:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aF + 1
X:
	*(*int32)(unsafe.Add(a, uint32(P))) = D
	aG = aB + -1
	if aG != 0 {
		aB = aG
		P = P + 4
		aC = Q
		goto V
	}
	if Q == 0 {
		E = i
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, _consts[11]))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+3836)))
	aJ = aI + 4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	R = i + -8
	*(*int32)(unsafe.Add(a, uint32(aK))) = R
	aL = i + -4
	cm = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK | cm&3
	aM = aH + 3824
	cn = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = cn + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ))) = R
	E = i
A:
	m.G0 = v + 16
	if E != 0 {
		c = E
		goto v
	}
	n = 0
	goto h
Y:
	E = 0
	goto A
T:
	aA = Fn4590(m, 19637168, az)
	a = m.M
	if aA != 0 {
		i = aA
		goto U
	}
	goto Y
w:
	bg = 4
	cA = *(*int32)(unsafe.Add(a, uint32(c+bg)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA+87))))
	if cB&bg == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bh < 1 {
		goto i
	}
	X = c + 16
	bi = bh
Z:
	cC = *(*int32)(unsafe.Add(a, uint32(X)))
	bj = *(*int32)(unsafe.Add(a, uint32(cC+4)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bj+87))))
	if cD&16 == 0 {
		goto aa
	}
	bk = bi + -1
	if bk == 0 {
		goto i
	}
	X = X + 4
	bi = bk
	goto Z
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 != 0 {
		a7 = a4
		goto ab
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < a5 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = a5 + 1
ac:
	a6 = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	a7 = a6
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	y = Fn899(m, f, b+76, 3, 0)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a9
	if a9 != 0 {
		goto B
	}
	Fn2323(m, W)
	a = m.M
B:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto C
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto C
	}
	Fn2323(m, f)
	a = m.M
C:
	if y != 0 {
		goto ad
	}
	e = 0
	goto a
g:
	ct = *(*int32)(unsafe.Add(a, _consts[104]))
	if ct != 19646544 {
		goto ae
	}
	aP = *(*int32)(unsafe.Add(a, _consts[105]))
	if aP != -1 {
		aY = aP
		goto D
	}
ae:
	aQ = Fn2347(m, S)
	a = m.M
	if aQ != -1 {
		aY = aQ
		goto D
	}
	p = Fn4477(m)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	if cu == aR {
		goto af
	}
	Fn4456(m, p)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	V = -1
	goto x
D:
	cy = Fn1934(m, l3, S, aY, j+12)
	a = m.M
	if cy != -3 {
		goto ag
	}
	F = 0
	G = -1
k:
	*(*int32)(unsafe.Add(a, uint32(T))) = F
	V = G
	goto x
af:
	aS = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if aS != 19614240 {
		goto ah
	}
	aU = 17017318
	aV = aR
ai:
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	cx = Fn4454(m, aV, aU, j)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto j
	}
	Fn2323(m, p)
	a = m.M
	goto j
ah:
	cv = Fn2866(m, aS, 19614240)
	a = m.M
	if cv != 0 {
		goto aj
	}
	aT = 17017359
ak:
	cw = *(*int32)(unsafe.Add(a, _consts[7]))
	aU = aT
	aV = cw
	goto ai
aj:
	aT = 17017318
	goto ak
ag:
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if x == 0 {
		aZ = 0
		F = aZ
		G = aZ
		goto k
	}
	a0 = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		F = x
		G = a0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
	F = x
	G = a0
	goto k
ad:
	bc = Fn2345(m, y)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto E
	}
	Fn2323(m, y)
	a = m.M
E:
	bf = 0
	if bc < bf {
		e = bf
		goto a
	}
	if bc != 0 {
		goto w
	}
	cz = Fn4802(m, l1, l3, b, c, l6)
	a = m.M
	e = cz
	goto a
i:
	q = Fn1673(m, o, l2, d, c)
	a = m.M
	if q != 0 {
		goto al
	}
	e = 0
	goto a
aa:
	cE = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE
	Y = 0
	cF = *(*int32)(unsafe.Add(a, _consts[7]))
	bl = b + 48
	cG = m.G0
	Z = cG - 16
	m.G0 = Z
	bm = l0 + 88
	H = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bl
	if H == Y {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto l
	}
	Fn2323(m, H)
	a = m.M
l:
	z = Fn3324(m, 16825341, bl)
	a = m.M
	if z == 0 {
		goto m
	}
	Fn4458(m, l0, cF, z)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		goto m
	}
	Fn2323(m, z)
	a = m.M
m:
	m.G0 = Z + 16
	e = Y
	goto a
al:
	I = 0
	cH = Fn4808(m, l0, d, b+92)
	a = m.M
	if cH < I {
		goto c
	}
	br = 4
	cI = *(*int32)(unsafe.Add(a, uint32(c+br)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+87))))
	if cJ&br == 0 {
		goto F
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bs == 0 {
		goto F
	}
	if bs < 1 {
		goto n
	}
	bt = c + 16
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aa == 0 {
		goto am
	}
	ab = bt
	bu = 0
an:
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if ac == 19619052 {
		goto ao
	}
	bw = 19619052
	ad = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	if ad != 0 {
		goto ap
	}
	ae = ac
aq:
	if ae != bw {
		goto ar
	}
	ah = 1
G:
	if ah == 0 {
		goto H
	}
ao:
	bC = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(bC+4)))
	if ai == 19614240 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ai+84)))
	if cL&536870912 != 0 {
		goto o
	}
	cM = Fn2866(m, ai, 19614240)
	a = m.M
	if cM != 0 {
		goto o
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	aj = -1
as:
	if aj == 0 {
		goto H
	}
	K = aj >> 31
p:
	if K < 0 {
		goto c
	}
	bI = bu + 1
	cS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bI < cS {
		ab = ab + 4
		bu = bI
		goto an
	}
n:
	e = q
	goto a
c:
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		e = I
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
	if bS != 0 {
		e = I
		goto a
	}
	Fn2323(m, q)
	a = m.M
	e = I
	goto a
am:
	ak = bt
	bJ = 0
at:
	cU = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	bK = b + 16
	cV = m.G0
	s = cV - 48
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bK
	bL = s + 12
	Fn3245(m, bL)
	a = m.M
	cW = Fn3325(m, bL, 16946424, bK)
	a = m.M
	if -1 < cW {
		goto au
	}
	Fn3249(m, s+12)
	a = m.M
	l = 0
av:
	m.G0 = s + 48
	if l == 0 {
		goto c
	}
	bM = Fn4808(m, l0, l, 0)
	a = m.M
	if bM != 0 {
		bN = bM
		goto aw
	}
	cY = Fn4809(m, l0, l, 19619644)
	a = m.M
	bN = cY
aw:
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bO {
		goto I
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bP
	if bP != 0 {
		goto I
	}
	Fn2323(m, l)
	a = m.M
I:
	if bN < 0 {
		goto c
	}
	bQ = bJ + 1
	cZ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bQ < cZ {
		ak = ak + 4
		bJ = bQ
		goto at
	}
	goto n
F:
	cT = Fn4809(m, l0, d, q)
	a = m.M
	if cT <= -1 {
		goto c
	}
	goto n
H:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	bD = b + 32
	cO = m.G0
	r = cO - 48
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bD
	bE = r + 12
	Fn3245(m, bE)
	a = m.M
	cP = Fn3325(m, bE, 16946424, bD)
	a = m.M
	if -1 < cP {
		goto ax
	}
	Fn3249(m, r+12)
	a = m.M
	k = 0
ay:
	m.G0 = r + 48
	if k == 0 {
		goto c
	}
	bF = Fn4808(m, l0, k, 0)
	a = m.M
	if bF != 0 {
		J = bF
		goto az
	}
	cR = Fn4809(m, l0, k, 19619644)
	a = m.M
	J = cR
az:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		K = J
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		K = J
		goto p
	}
	Fn2323(m, k)
	a = m.M
	K = J
	goto p
q:
	ah = ag
	goto G
ap:
	by = 0
	bz = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if bz < 1 {
		ag = by
		goto q
	}
	af = ad + 16
	bA = bz
aA:
	cK = *(*int32)(unsafe.Add(a, uint32(af)))
	if cK == bw {
		goto aB
	}
	bB = bA + -1
	if bB == 0 {
		ag = by
		goto q
	}
	af = af + 4
	bA = bB
	goto aA
aC:
	ag = 0
	goto q
ar:
	bx = *(*int32)(unsafe.Add(a, uint32(ae+128)))
	if bx != 0 {
		ae = bx
		goto aq
	}
	goto aC
aB:
	ah = 1
	goto G
o:
	cN = Fn1989(m, bC, bv)
	a = m.M
	aj = cN
	goto as
ax:
	cQ = Fn3264(m, r+12)
	a = m.M
	k = cQ
	goto ay
au:
	cX = Fn3264(m, s+12)
	a = m.M
	l = cX
	goto av
}
func Fn4948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, g, Q, a6, h, A, i, R, p, S, e, c, T, U, B, V int32
	var W, X, Y, q, j, Z, r, a7, a8, aa, a9, ba, C, ab, ac, ad int32
	var ae, af, D, E, ag, ah, bb, ai, aj, s, bc, t, ak, al, am, F int32
	var an, ao, ap, aq, u, k, ar, v, bd, be, as, bf, bg, G, at, au int32
	var av, aw, ax, H, I, ay, az, bh, aA, aB, w, bi, aC, aD, aE, aF int32
	var bj, bk, bl, x, bm, aG, l, bn, n, aH, aI, b, bo, J, bp, y int32
	var bq, aJ, aK, br, bs, bt, aL, bu, aM, aN, K, d, L, N, O, aO int32
	var bv, bw, z, aP, aQ, P, aR, aS, o, aT, aU, bx, aV, aW, by, aX int32
	var bz, aY, bA, bB, aZ, bC, a0, bD, bE, bF, a1, a2, a3, bG, bH, bI int32
	var a4, f int32
	a5 = m.G0
	g = a5 - 16
	m.G0 = g
	Q = 2
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = a6 & -2
	A = *(*int32)(unsafe.Add(a, uint32(h+112)))
	i = *(*int32)(unsafe.Add(a, uint32(A+68)))
	R = i + Q
	p = h + 128
	S = l2 - p
	e = S >> 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	T = e * c
	U = R + T
	B = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if uint32(c) < 3 {
		s = B
		goto f
	}
	V = c + -2
	W = 3
	X = V & W
	if uint32((c+-3)&255) < uint32(W) {
		ad = Q
		ae = U
		af = B
		goto o
	}
	Y = i + T
	q = 0
	j = 32
	Z = B
p:
	r = Y + q
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	aa = 4
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(r+aa))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	C = int32(int64(a7<<(uint(j)%32)) | int64(int32(int64(a8<<(uint(j+-8)%32))|int64(int32(int64(a9<<(uint(j+-16)%32))|int64(int32(int64(ba<<(uint(j+-24)%32))|int64(Z))))))))
	ab = q + aa
	if V&-4 != ab {
		q = ab
		j = j + 32
		Z = C
		goto p
	}
	if X == 0 {
		s = C
		goto f
	}
	ac = q + 6
	ad = ac
	ae = ac + Y
	af = C
o:
	D = ad<<3 + -8
	E = ae + 1
	ag = af
	ah = X
q:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ai = int32(int64(bb<<(uint(D)%32)) | int64(ag))
	aj = ah + -1
	if aj != 0 {
		D = D + 8
		E = E + 1
		ag = ai
		ah = aj
		goto q
	}
	s = ai
f:
	if s != 0 {
		goto r
	}
	t = -1
s:
	ak = l3 - p
	al = ak >> 1 * c
	am = R + al
	F = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32(c) < 3 {
		w = F
		goto g
	}
	an = c + -2
	ao = 3
	ap = an & ao
	if uint32((c+-3)&255) < uint32(ao) {
		av = 2
		aw = am
		ax = F
		goto t
	}
	aq = i + al
	u = 0
	k = 32
	ar = F
u:
	v = aq + u
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	as = 4
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v+as))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	G = int32(int64(bd<<(uint(k)%32)) | int64(int32(int64(be<<(uint(k+-8)%32))|int64(int32(int64(bf<<(uint(k+-16)%32))|int64(int32(int64(bg<<(uint(k+-24)%32))|int64(ar))))))))
	at = u + as
	if an&-4 != at {
		u = at
		k = k + 32
		ar = G
		goto u
	}
	if ap == 0 {
		w = G
		goto g
	}
	au = u + 6
	av = au
	aw = au + aq
	ax = G
t:
	H = av<<3 + -8
	I = aw + 1
	ay = ax
	az = ap
v:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aA = int32(int64(bh<<(uint(H)%32)) | int64(ay))
	aB = az + -1
	if aB != 0 {
		H = H + 8
		I = I + 1
		ay = aA
		az = aB
		goto v
	}
	w = aA
g:
	if w != 0 {
		goto w
	}
	aC = -1
x:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aC != t {
		goto h
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p+ak))))
	if aE == 244 {
		goto h
	}
	if aE != 128 {
		goto b
	}
h:
	aF = *(*int32)(unsafe.Add(a, uint32(A+72)))
	if aF == 0 {
		goto y
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aF+e))))
	x = bj
z:
	if -1 < base.I32_extend8_s(x) {
		K = x
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if bm == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if aG != 0 {
		b = aG
		goto j
	}
	l = Fn4477(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = Fn1510(m, bn&-2)
	a = m.M
	if n != 0 {
		goto A
	}
	if l == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto c
	}
	Fn2323(m, l)
	a = m.M
B:
	if n != 0 {
		b = n
		goto j
	}
	f = -1
a:
	m.G0 = g + 16
	return f
r:
	bc = *(*int32)(unsafe.Add(a, uint32(h+44)))
	t = s + bc + -2
	goto s
w:
	bi = *(*int32)(unsafe.Add(a, uint32(h+44)))
	aC = w + bi + -2
	goto x
b:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(i+e*bG+1))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bI == 237 {
		goto C
	}
	a4 = bH
D:
	f = a4 & 255
	goto a
y:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(A+5))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[120]))))
	x = bk | bl
	goto z
i:
	if K&255 == 0 {
		goto b
	}
	d = Fn1784(m, t)
	a = m.M
	if d != 0 {
		goto E
	}
	f = -1
	goto a
d:
	K = x & 127
	goto i
j:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	if bo == 0 {
		goto d
	}
	J = l0 + 52
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 5
	y = l0 + 48
	bq = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bq + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 1
F:
	aK = b + 20
	*(*int32)(unsafe.Add(a, uint32(aK))) = t
	br = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	bt = m.T0[bs].(func(*base.Module, int32, int32, int32, int32) int32)(m, br, b, 2, 19619644)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	aL = -1
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bu + aL
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	if aN != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	if bt != 0 {
		f = aL
		goto a
	}
	goto d
c:
	goto B
A:
	Fn4456(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = n
	*(*int32)(unsafe.Add(a, uint32(n+12))) = l1
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	L = p + S
	N = K
G:
	O = N & 255
	if uint32(O) < 16 {
		goto H
	}
	aO = 4
	bv = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(O)>>(uint(aO)%32)))+uint32(_consts[121]))))
	z = bv + aO
I:
	aP = base.I32_rotl(int32(-2), z)
	aQ = Fn4942(m, aD, l0, g+8, -2147483646, base.I32_extend8_s(z), 5)
	a = m.M
	if aQ == 0 {
		goto l
	}
	if -1 < aQ {
		goto J
	}
	P = -1
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		f = P
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		f = P
		goto a
	}
	Fn2323(m, d)
	a = m.M
	f = P
	goto a
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
	goto b
H:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[121]))))
	z = bw
	goto I
l:
	a1 = N & aP
	if a1&255 != 0 {
		N = a1
		goto G
	}
	goto K
J:
	o = *(*int32)(unsafe.Add(a, uint32(h+112)))
	aT = *(*int32)(unsafe.Add(a, uint32(o+72)))
	if aT == 0 {
		goto L
	}
	aU = aT + e
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = bx & aP
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(aV)
	if aV&255 == 0 {
		goto m
	}
e:
	goto l
m:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if by != 253 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o+68)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+e*bz+1))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aY)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[10]))))
	if bA == 0 {
		goto n
	}
	bB = 9
	*(*uint16)(unsafe.Add(a, uint32(L+2))) = uint16(bB)
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(o+68)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a0 = aZ + e*bC + 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if bD != 237 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(o+76)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE+e))))
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(bF)
	goto e
L:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o+21))))
	if int32(1)<<(uint(z)%32)&aW != aW {
		goto e
	}
	goto m
C:
	a4 = -19
	goto D
}
func Fn5377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ca, b, cb, cc, cd, ce, f, e, at, au, av, aw, ax, ay, L, az int32
	var cf, c, N, cg, aA, aB, O, ch, aC, v, ci, cj, ck, cl, cm, cn int32
	var co, cp, aD, cq, P, q, Q, cr, R, cs, ct, aE, aF, cu, aG, w int32
	var aH, aI, x, cv, k, l, aJ, aK, r, aL, S, cw, aM, y, cx, cy int32
	var cz, cA, cB, cC, cD, cE, aN, cF, T, aO, aP, n, U, aQ, aR, cG int32
	var cH, aS, V, aT, cI, aU, z, aV, aW, h, A, aX, W, cJ, aY, B int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, aZ, cS, X, a0, a1, o, Y, a2 int32
	var a3, cT, cU, a4, Z, a5, cV, a6, C, a7, a8, i, D, aa, a9, cW int32
	var s, cX, cY, ab, ba, bb, bc, bd, E, be, bf, cZ, bg, c0, bh, F int32
	var bi, bj, bk, bl, ac, bm, ad, bn, bo, t, c1, c2, bp, bq, j, br int32
	var ae, bs, af, bt, bu, bv, c3, c4, ag, c5, G, bw, bx, by, ah, bz int32
	var ai, bA, bB, bC, bD, c6, bE, bF, H, bG, aj, ak, al, bH, bI, bJ int32
	var am, bK, c7, bL, an, ao, c8, d, u, bM, bN, c9, I, da, db, dc int32
	var J, bO, bP, dd, bQ, bR, de, df, dg, bS, bT, ap, bU, bV, bW, K int32
	var bX, bY, aq, bZ, b0, b1, b2, dh, g, b3, di, dj, b4, dk, ar, b5 int32
	var b6, dl, b7, dm, as, b8, b9, p int32
	_, _, _, _, _ = ce, cm, cB, cO, dg
	ca = m.G0
	b = ca - 32
	m.G0 = b
	cb = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+87))))
	if cc&16 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	cd = *(*int32)(unsafe.Add(a, _consts[7]))
	ce = Fn4454(m, cd, 16954591, b)
	a = m.M
	p = -1
b:
	m.G0 = b + 32
	return p
N:
	f = Fn2579(m, 12)
	a = m.M
	if f == 0 {
		goto O
	}
	e = Fn2579(m, 8208)
	a = m.M
	if e != 0 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
u:
	Fn2582(m, f)
	a = m.M
O:
	cf = Fn4493(m)
	a = m.M
	c = cf
Q:
	if c == 0 {
		p = -1
		goto b
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	cg = *(*int32)(unsafe.Add(a, _consts[122]))
	if l0 != cg {
		r = N
		goto c
	}
	aA = 0
	aB = 19721952
	O = b + 28
	ch = m.G0
	aC = 16
	v = ch - aC
	m.G0 = v
	ci = *(*int32)(unsafe.Add(a, _consts[123]))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+87))))
	if cj&aC != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[7]))
	cm = Fn4454(m, cl, 17030080, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O))) = ck
	P = -1
v:
	m.G0 = v + 16
	if P < 0 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q == 0 {
		k = aA
		l = q
		goto x
	}
	if q == 19619644 {
		k = aA
		l = q
		goto x
	}
	Q = 0
	cr = Fn2340(m, q, 19710824, b+24)
	a = m.M
	if cr < Q {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R == 0 {
		x = Q
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(R+4)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(cs+87))))
	if ct&16 == 0 {
		x = Q
		goto e
	}
	aE = Fn3380(m, R, 0)
	a = m.M
	if aE != 0 {
		x = aE
		goto e
	}
w:
	aF = 0
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = cu + 88
	w = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	if w == aF {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto f
	}
	Fn2323(m, w)
	a = m.M
f:
	x = 0
e:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = x
	l = cv
x:
	if l == 0 {
		r = k
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		r = k
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		r = k
		goto c
	}
	Fn2323(m, l)
	a = m.M
	r = k
c:
	aL = 19719300
	S = b + 28
	cw = m.G0
	aM = 16
	y = cw - aM
	m.G0 = y
	cx = *(*int32)(unsafe.Add(a, _consts[124]))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx+87))))
	if cy&aM != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[7]))
	cB = Fn4454(m, cA, 17030080, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S))) = cz
	T = -1
y:
	m.G0 = y + 16
	if T < 0 {
		V = N
		goto g
	}
	aO = 17038680
	aP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aP != 0 {
		goto T
	}
	h = 0
	A = aO
h:
	aX = 19719324
	W = b + 28
	cJ = m.G0
	aY = 16
	B = cJ - aY
	m.G0 = B
	cK = *(*int32)(unsafe.Add(a, _consts[125]))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK+87))))
	if cL&aY != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[7]))
	cO = Fn4454(m, cN, 17030080, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W))) = cM
	X = -1
z:
	m.G0 = B + 16
	if X < 0 {
		Z = 0
		goto i
	}
	a0 = 17038680
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a1 != 0 {
		goto V
	}
	i = 0
	D = a0
j:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	a9 = 16
	cW = m.G0
	s = cW - a9
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(s))) = 19619644
	cX = Fn5583(m, 16901738, 16963338, s)
	a = m.M
	if cX < aa {
		ab = aa
		goto W
	}
	cY = Fn84(m, l0, 256, l1, r, A, D, l2, b+20, b+a9, c)
	a = m.M
	ab = cY
W:
	m.G0 = s + 16
	if h == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto k
	}
	Fn2323(m, h)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto l
	}
	Fn2323(m, i)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if E == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto m
	}
	Fn2323(m, E)
	a = m.M
m:
	if ab != 0 {
		goto X
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cZ != 11 {
		bk = -1
		goto Y
	}
	bg = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = c0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg
	if F == bg {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto n
	}
	Fn2323(m, F)
	a = m.M
n:
	bk = 11
Y:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl == 0 {
		goto Z
	}
	ac = bl
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	Fn2582(m, ac)
	a = m.M
	if bm != 0 {
		ac = bm
		goto aa
	}
Z:
	ad = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bn {
		goto A
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bo
	if bo != 0 {
		goto A
	}
	Fn2323(m, ad)
	a = m.M
A:
	Fn2582(m, c)
	a = m.M
	p = bk
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8192
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	at = e + 16
	*(*int32)(unsafe.Add(a, uint32(e+12))) = at
	au = 8
	av = 0
	*(*int32)(unsafe.Add(a, uint32(e+au))) = av
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(f+aw))) = e
	*(*int32)(unsafe.Add(a, uint32(e+aw))) = (e+23)&-8 - at
	ax = Fn1692(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+au))) = ax
	if ax != 0 {
		c = f
		goto Q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if ay == 0 {
		goto u
	}
	L = ay
ab:
	az = *(*int32)(unsafe.Add(a, uint32(L+8)))
	Fn2582(m, L)
	a = m.M
	if az != 0 {
		L = az
		goto ab
	}
	goto u
R:
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = *(*int32)(unsafe.Add(a, uint32(co+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(cp+3840)))
	if aD == 0 {
		*(*int32)(unsafe.Add(a, uint32(O))) = 0
		P = cn
		goto v
	}
	cq = Fn1954(m, aD, aB, O)
	a = m.M
	P = cq
	goto v
g:
	aT = 0
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = cI + 88
	z = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT
	if z == aT {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto o
	}
	Fn2323(m, z)
	a = m.M
o:
	h = V
	A = 17038680
	goto h
S:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+8)))
	aN = *(*int32)(unsafe.Add(a, uint32(cE+3840)))
	if aN == 0 {
		*(*int32)(unsafe.Add(a, uint32(S))) = 0
		T = cC
		goto y
	}
	cF = Fn1954(m, aN, aL, S)
	a = m.M
	T = cF
	goto y
T:
	n = Fn2333(m, aP)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aR
	if aR != 0 {
		goto B
	}
	Fn2323(m, U)
	a = m.M
B:
	if n == 0 {
		V = 0
		goto g
	}
	cG = *(*int32)(unsafe.Add(a, uint32(n+4)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG+87))))
	if cH&16 == 0 {
		h = n
		A = aO
		goto h
	}
	aS = Fn3380(m, n, 0)
	a = m.M
	if aS != 0 {
		h = n
		A = aS
		goto h
	}
	V = n
	goto g
i:
	a5 = 0
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = cV + 88
	C = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5
	if C == a5 {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto p
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto p
	}
	Fn2323(m, C)
	a = m.M
p:
	i = Z
	D = 17038680
	goto j
U:
	cP = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[0]))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(cR+3840)))
	if aZ == 0 {
		*(*int32)(unsafe.Add(a, uint32(W))) = 0
		X = cP
		goto z
	}
	cS = Fn1954(m, aZ, aX, W)
	a = m.M
	X = cS
	goto z
V:
	o = Fn2333(m, a1)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a3
	if a3 != 0 {
		goto C
	}
	Fn2323(m, Y)
	a = m.M
C:
	if o == 0 {
		Z = 0
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o+4)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+87))))
	if cU&16 == 0 {
		i = o
		D = a0
		goto j
	}
	a4 = Fn3380(m, o, 0)
	a = m.M
	if a4 != 0 {
		i = o
		D = a4
		goto j
	}
	Z = o
	goto i
X:
	t = Fn3310(m, 16942191)
	a = m.M
	if t != 0 {
		goto ac
	}
	j = 0
ad:
	if j != 0 {
		goto ae
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br == 0 {
		goto af
	}
	ae = br
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	Fn2582(m, ae)
	a = m.M
	if bs != 0 {
		ae = bs
		goto ag
	}
af:
	af = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bu
	if bu != 0 {
		goto D
	}
	Fn2323(m, af)
	a = m.M
D:
	Fn2582(m, c)
	a = m.M
	p = -1
	goto b
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bv == 19619052 {
		goto E
	}
	c3 = Fn2866(m, bv, 19619052)
	a = m.M
	if c3 != 0 {
		goto E
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	ag = 0
ah:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = Fn5381(m, ab, l1, ag, ag, l2, c, c5, 1)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx + 1
ai:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by == 0 {
		goto aj
	}
	ah = by
ak:
	bz = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	Fn2582(m, ah)
	a = m.M
	if bz != 0 {
		ah = bz
		goto ak
	}
aj:
	ai = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bB
	if bB != 0 {
		goto F
	}
	Fn2323(m, ai)
	a = m.M
F:
	Fn2582(m, c)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto G
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto G
	}
	Fn2323(m, j)
	a = m.M
G:
	if G != 0 {
		goto al
	}
	c6 = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = bE + 88
	H = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = c6
	bG = *(*int32)(unsafe.Add(a, uint32(H+4)))
	aj = *(*int32)(unsafe.Add(a, _consts[108]))
	ak = *(*int32)(unsafe.Add(a, uint32(bG+172)))
	if ak != 0 {
		goto am
	}
	al = bG
an:
	if al != aj {
		goto ao
	}
	ao = 1
H:
	if ao == 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = Fn3439(m, c8, 1)
	a = m.M
	if d == 0 {
		goto a
	}
	u = Fn2349(m, H, 19715672)
	a = m.M
	if u != 0 {
		goto ap
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN == 0 {
		goto d
	}
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bU {
		goto I
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bV
	if bV != 0 {
		goto I
	}
	Fn2323(m, ap)
	a = m.M
I:
	bW = bE + 88
	K = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = H
	if K == 0 {
		goto q
	}
	bX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bX {
		goto q
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bY
	if bY != 0 {
		goto q
	}
	Fn2323(m, K)
	a = m.M
q:
	p = -1
	goto b
ac:
	c1 = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = Fn4747(m, c1, t)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bq
	if bq != 0 {
		goto J
	}
	Fn2323(m, t)
	a = m.M
J:
	j = c2
	goto ad
E:
	c4 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ag = c4
	goto ah
al:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bZ {
		goto K
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b0
	if b0 != 0 {
		goto K
	}
	Fn2323(m, aq)
	a = m.M
K:
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b2
	if b2 != 0 {
		goto L
	}
	Fn2323(m, G)
	a = m.M
L:
	dh = m.G0
	g = dh - 16
	m.G0 = g
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	di = Fn4461(m, b3)
	a = m.M
	dj = Fn5572(m, 19721924, g+8)
	a = m.M
	if -1 < dj {
		goto aq
	}
	Fn4479(m)
	a = m.M
aq:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b4 == 0 {
		goto r
	}
	dk = Fn1434(m, b4)
	a = m.M
	if -1 < dk {
		goto ar
	}
	Fn4479(m)
	a = m.M
ar:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b5 {
		goto r
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b6
	if b6 != 0 {
		goto r
	}
	Fn2323(m, ar)
	a = m.M
r:
	dl = Fn5572(m, 19721980, g+12)
	a = m.M
	if -1 < dl {
		goto as
	}
	Fn4479(m)
	a = m.M
as:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b7 == 0 {
		goto s
	}
	dm = Fn1434(m, b7)
	a = m.M
	if -1 < dm {
		goto at
	}
	Fn4479(m)
	a = m.M
at:
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b8 {
		goto s
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = b9
	if b9 != 0 {
		goto s
	}
	Fn2323(m, as)
	a = m.M
s:
	Fn4451(m, b3, di)
	a = m.M
	m.G0 = g + 16
	p = 0
	goto b
t:
	ao = an
	goto H
am:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if bJ < 1 {
		an = bI
		goto t
	}
	am = ak + 16
	bK = bJ
au:
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if c7 == aj {
		goto av
	}
	bL = bK + -1
	if bL == 0 {
		an = bI
		goto t
	}
	am = am + 4
	bK = bL
	goto au
aw:
	an = base.B2i32(aj == 19638760)
	goto t
ao:
	bH = *(*int32)(unsafe.Add(a, uint32(al+128)))
	if bH != 0 {
		al = bH
		goto an
	}
	goto aw
av:
	ao = 1
	goto H
d:
	Fn2323(m, d)
	a = m.M
	goto a
ap:
	c9 = m.G0
	I = c9 - 16
	m.G0 = I
	da = Fn1789(m, u, I+12)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if db == 0 {
		J = da
		goto ax
	}
	dc = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, dc, 16788227)
	a = m.M
	J = -1
ax:
	m.G0 = I + 16
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto M
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto M
	}
	Fn2323(m, u)
	a = m.M
M:
	if J < 1 {
		goto ay
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if J <= dd {
		goto az
	}
ay:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR == 0 {
		goto d
	}
	goto a
az:
	de = *(*int32)(unsafe.Add(a, uint32(d+12)))
	df = *(*int32)(unsafe.Add(a, uint32(de+J<<2+-4)))
	dg = Fn2355(m, H, 19722748, df)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn5797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, ad, ae, bi, bj, bk, af, G, bl, bm, ag, bn, bo, bp, H, v int32
	var bq, br, ah, w, I, ai, bs, q, x, e, y, b, bt, bu, c, bv int32
	var bw, bx, by, k, aj, bz, ak, al, am, n, an, bA, bB, bC, i, bD int32
	var ao, ap, bE, bF, f, aq, ar, bG, h, d, J, K, o, bH, bI, as int32
	var at, L, bJ, au, bK, av, bL, aw, bM, ax, bN, bO, bP, ay, N, az int32
	var O, bQ, bR, aA, bS, bT, bU, r, g, aB, P, aC, aD, aE, Q, s int32
	var aF, aG, bV, bW, aH, bX, R, bY, bZ, aI, S, aJ, aK, aL, z, aM int32
	var A, aN, aO, aP, aQ, aR, T, aS, aT, aU, U, aV, V, aW, aX, aY int32
	var W, X, aZ, a0, a1, b0, b1, a2, b2, b3, b4, B, a3, a4, a5, Y int32
	var j, C, a6, Z, a7, a8, a9, ba, aa, t, D, ab, bb, b5, b6, bc int32
	var b7, bd, b8, b9, be, u, E, ac, F, ca, cb, bf, cc, cd, ce, bg int32
	var bh, l int32
	_, _, _, _, _, _ = bH, bQ, bV, b0, b5, ca
	if l2 != 0 {
		goto j
	}
	p = 0
	q = p
	x = p
	e = p
	y = base.B2i32(p < l1)
	b = p
c:
	if l1 < 1073741823-q {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	bu = Fn1228(m, bt)
	a = m.M
	return bu
a:
	return l
j:
	ad = 0
	ae = Fn501(m, l2)
	a = m.M
	if ae < ad {
		l = ad
		goto a
	}
	if ae != 1 {
		bi = 0
		bj = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, bj, 17000530)
		a = m.M
		return bi
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	af = *(*int32)(unsafe.Add(a, uint32(bk+84)))
	if af&268435456 == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if G&28 == 4 {
		goto m
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bm, 17000262)
	a = m.M
	return bl
d:
	v = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if l4 != 0 {
		goto h
	}
	if -1 < v {
		goto h
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, br, 17000262)
	a = m.M
	return bq
n:
	bp = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	H = bp
	goto d
l:
	if af&134217728 == 0 {
		goto o
	}
	H = l2 + 16
	goto d
m:
	if G&32 == 0 {
		goto n
	}
	if G&64 != 0 {
		goto p
	}
	ag = 28
q:
	H = l2 + ag
	goto d
p:
	ag = 20
	goto q
o:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bo, 16988030)
	a = m.M
	return bn
h:
	ah = l3 >> 31
	w = l3 ^ ah - ah
	I = 0
	ai = base.B2i32(I < l1)
	if l1 < 1 {
		q = I
		x = l3
		e = w
		y = ai
		b = v
		goto c
	}
	if l3 == 0 {
		q = I
		x = l3
		e = w
		y = ai
		b = v
		goto c
	}
	bs = base.I32_div_u_s(l1+-1, w)
	q = bs
	x = l3
	e = w
	y = 1
	b = v
	goto c
k:
	c = q + l1<<1
	if l4 == 0 {
		goto r
	}
	if -1 < c {
		goto s
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, bw, 16883995)
	a = m.M
	n = bv
e:
	if n != 0 {
		goto t
	}
	return 0
f:
	if uint32(e) < uint32(l1) {
		goto u
	}
	J = 0
v:
	if J != 0 {
		goto w
	}
	if y == 0 {
		l = h
		goto a
	}
	if l1 != 1 {
		goto x
	}
	az = 0
	O = d
y:
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[126]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+az))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(aA)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, _consts[126]))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+aA&15))))
	*(*uint8)(unsafe.Add(a, uint32(O+1))) = uint8(bU)
	return h
r:
	if c != 0 {
		goto z
	}
	f = 19697544
b:
	if f != 0 {
		goto A
	}
	return 0
t:
	h = n
	d = n + 16
	goto f
s:
	if c == 0 {
		n = 19690960
		goto e
	}
	if !(uint32(c) < 2147483631) {
		bx = 0
		by = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, by, 16905618)
		a = m.M
		n = bx
		goto e
	}
	k = Fn2589(m, c+17)
	a = m.M
	if k == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 19575216
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aj + 1
C:
	Fn2386(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = c
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(k+c+16))) = uint8(bz)
	al = k
D:
	am = al
E:
	n = am
	goto e
B:
	ak = Fn4493(m)
	a = m.M
	if ak != 0 {
		al = ak
		goto D
	}
	am = 0
	goto E
A:
	aq = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if aq&32 == 0 {
		goto F
	}
	if aq&64 != 0 {
		goto G
	}
	ar = 28
H:
	h = f
	d = f + ar
	goto f
z:
	an = 1
	if !(-1 < c) {
		bA = 0
		bB = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4467(m, bB, 16782917)
		a = m.M
		f = bA
		goto b
	}
	if !(uint32(c) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(an))%32)))) {
		bC = Fn4493(m)
		a = m.M
		f = bC
		goto b
	}
	i = Fn2589(m, 20+an*(c+1))
	a = m.M
	if i == 0 {
		bD = Fn4493(m)
		a = m.M
		f = bD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 19646544
	ao = *(*int32)(unsafe.Add(a, _consts[95]))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = ao + 1
I:
	Fn2386(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	ap = i + 16
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bE&-256 | 4 | 64 | 32
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(i+20+c))) = uint8(bF)
	f = i
	goto b
F:
	bG = *(*int32)(unsafe.Add(a, uint32(f+28)))
	h = f
	d = bG
	goto f
G:
	ar = 20
	goto H
w:
	r = l1 + -1
	g = base.I32_div_u_s(r, e)
	aB = 0
	if J < aB {
		goto J
	}
	P = c + -1
	if g < 1 {
		u = r
		E = P
		goto g
	}
	if uint32(l1) <= uint32(e) {
		goto K
	}
	aC = 0
	aD = r
	aE = P
L:
	Q = aD
	s = aE
	aF = e
M:
	aG = d + s
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[126]))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW+aH&15))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bX)
	R = -1
	bY = *(*int32)(unsafe.Add(a, _consts[126]))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+int32(uint32(aH)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(aG+R))) = uint8(bZ)
	aI = s + -2
	S = Q + R
	aJ = aF + R
	if aJ != 0 {
		Q = S
		s = aI
		aF = aJ
		goto M
	}
	*(*uint8)(unsafe.Add(a, uint32(d+aI))) = uint8(b)
	aK = aC + 1
	if aK < g {
		aC = aK
		aD = S
		aE = s + -3
		goto L
	}
	u = S
	E = s + -3
g:
	if u < 0 {
		l = h
		goto a
	}
	ac = u
	F = E + d + -1
N:
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[126]))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ac))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+bf&15))))
	*(*uint8)(unsafe.Add(a, uint32(F+1))) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, _consts[126]))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+int32(uint32(bf)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ce)
	bg = -1
	bh = ac + bg
	if bh != bg {
		ac = bh
		F = F + -2
		goto N
	}
	l = h
	goto a
u:
	J = x
	goto v
x:
	K = 0
	o = d
O:
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[126]))
	as = l0 + K
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	L = 4
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+int32(uint32(at)>>(uint(L)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bJ)
	au = 1
	bK = *(*int32)(unsafe.Add(a, _consts[126]))
	av = 15
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+at&av))))
	*(*uint8)(unsafe.Add(a, uint32(o+au))) = uint8(bL)
	aw = 2
	bM = *(*int32)(unsafe.Add(a, _consts[126]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(as+au))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(ax)>>(uint(L)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(o+aw))) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, _consts[126]))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+ax&av))))
	*(*uint8)(unsafe.Add(a, uint32(o+3))) = uint8(bP)
	ay = o + L
	N = K + aw
	if l1&-2 != N {
		K = N
		o = ay
		goto O
	}
	if l1&1 == 0 {
		l = h
		goto a
	}
	az = N
	O = ay
	goto y
J:
	if g < 1 {
		aa = 0
		t = aB
		goto i
	}
	if uint32(l1) <= uint32(e) {
		goto P
	}
	U = 0
	aV = U
	V = l0
	aW = U
	aX = U
Q:
	aY = e + aW
	W = aV + 1
	X = V
	aZ = e
R:
	a0 = d + W
	a1 = -1
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[126]))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(a2)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(a0+a1))) = uint8(b2)
	b3 = *(*int32)(unsafe.Add(a, _consts[126]))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+a2&15))))
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(b4)
	B = W + 2
	a3 = aZ + a1
	if a3 != 0 {
		W = B
		X = X + 1
		aZ = a3
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(d+B+-1))) = uint8(b)
	a4 = aX + 1
	if a4 < g {
		aV = B
		V = V + e
		aW = aY
		aX = a4
		goto Q
	}
	aa = B
	t = aY
i:
	if l1 <= t {
		l = h
		goto a
	}
	D = d + aa
	ab = l0 + t
	bb = l1 - t
S:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[126]))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+int32(uint32(bc)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(b7)
	bd = 1
	b8 = *(*int32)(unsafe.Add(a, _consts[126]))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+bc&15))))
	*(*uint8)(unsafe.Add(a, uint32(D+bd))) = uint8(b9)
	be = bb + -1
	if be != 0 {
		D = D + 2
		ab = ab + bd
		bb = be
		goto S
	}
	l = h
	goto a
K:
	aL = g & 3
	if uint32(g) < 4 {
		aQ = P
		goto T
	}
	z = c + -4
	aM = g & 2147483644
U:
	A = d + z
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(A+2))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(A+3))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(b)
	aN = -4
	aO = aM + aN
	if aO != 0 {
		z = z + aN
		aM = aO
		goto U
	}
	aP = z + -1
	if aL == 0 {
		u = r
		E = aP
		goto g
	}
	aQ = aP
T:
	aR = aL
	T = aQ
V:
	*(*uint8)(unsafe.Add(a, uint32(d+T))) = uint8(b)
	aS = -1
	aT = T + aS
	aU = aR + aS
	if aU != 0 {
		aR = aU
		T = aT
		goto V
	}
	u = r
	E = aT
	goto g
P:
	a5 = g & 7
	if uint32(g) < 8 {
		a6 = 0
		goto W
	}
	Y = 0
X:
	j = d + Y
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(j+7))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(j+6))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(j+5))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(j+4))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(b)
	C = Y + 8
	if g&2147483640 != C {
		Y = C
		goto X
	}
	if a5 == 0 {
		ba = C
		goto Y
	}
	a6 = C
W:
	Z = a6
	a7 = a5
Z:
	*(*uint8)(unsafe.Add(a, uint32(d+Z))) = uint8(b)
	a8 = Z + 1
	a9 = a7 + -1
	if a9 != 0 {
		Z = a8
		a7 = a9
		goto Z
	}
	ba = a8
Y:
	aa = ba
	t = 0
	goto i
}
func Fn6223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b2, b, b3, b4, b5, au, F, av, b6, D, b7, b8, aw, b9, ca, cb int32
	var cc, cd, c, ce, ax, cf, cg, G, U, ay, ch, ci, cj, q, ck, cl int32
	var cm, cn, co, cp, cq, V, az, aA, e, aB, aC, cr, aD, cs, ct, H int32
	var W, aE, cu, cv, cw, r, cx, cy, cz, cA, cB, cC, cD, X, aF, aG int32
	var f, aH, aI, cE, aJ, cF, cG, I, Y, aK, cH, cI, cJ, s, cK, cL int32
	var cM, cN, cO, cP, cQ, Z, aL, aM, g, aN, aO, cR, aP, cS, cT, J int32
	var aa, aQ, cU, cV, cW, t, cX, cY, cZ, c0, c1, c2, c3, ab, aR, aS int32
	var h, aT, aU, c4, aV, c5, c6, K, ac, aW, c7, c8, c9, u, da, db int32
	var dc, dd, de, df, dg, ad, aX, aY, i, aZ, a0, dh, a1, di, dj, L int32
	var ae, a2, dk, dl, dm, v, dn, do, dp, dq, dr, ds, dt, af, a3, a4 int32
	var j, a5, a6, du, a7, a8, dv, dw, N, ag, a9, dx, dy, dz, w, dA int32
	var dB, dC, dD, dE, dF, dG, ah, ba, bb, k, bc, bd, dH, be, dI, dJ int32
	var O, ai, bf, dK, dL, dM, x, dN, dO, dP, dQ, dR, dS, dT, aj, bg int32
	var bh, l, bi, bj, dU, bk, dV, dW, P, ak, bl, dX, dY, dZ, y, d0 int32
	var d1, d2, d3, d4, d5, d6, al, bm, bn, n, bo, bp, d7, Q, bq, br int32
	var d8, R, am, bs, d9, ea, eb, z, ec, ed, ee, ef, eg, eh, ei, an int32
	var bt, bu, o, bv, bw, bx, by, ej, ek, el, S, ao, bz, em, en, eo int32
	var A, ep, eq, er, es, et, eu, ev, ap, bA, bB, p, as, bC, bD, bE int32
	var bF, bG, bH, bI, ew, bJ, at, bK, B, C, T, bL, bM, ex, bN, bO int32
	var bP, ey, bQ, bR, ez, eA, eB, E, bS, eC, bT, bU, bV, eD, bW, bX int32
	var eE, eF, bY, eG, aq, eH, eI, bZ, b0, d int32
	var eJ, eK, ar, eL, eM, b1, eN, eO, eP, eQ int64
	_, _, _, _, _, _, _, _, _, _, _, _ = cc, cp, cC, cP, c2, df, ds, dF, dS, d5, eh, eu
	b2 = m.G0
	b = b2 - 176
	m.G0 = b
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if b3 == 0 {
		goto B
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn4467(m, b5, 16843648)
	a = m.M
	d = b4
a:
	m.G0 = b + 176
	return d
B:
	au = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if au&1 == 0 {
		aq = au
		goto o
	}
	F = 0
	av = 16878852
	b6 = m.G0
	D = b6 - 16
	m.G0 = D
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(b8+3840)))
	if aw != 0 {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn4467(m, b9, 16899179)
	a = m.M
	c = F
D:
	m.G0 = D + 16
	if c == 0 {
		d = F
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	ax = b + 160
	cf = 0
	cg = m.G0
	G = cg - 16
	m.G0 = G
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == cf {
		goto E
	}
	q = Fn2348(m, c, 16872757)
	a = m.M
	if q != 0 {
		goto F
	}
	e = 0
c:
	m.G0 = G + 16
	if e == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto p
	}
	Fn2323(m, e)
	a = m.M
p:
	cr = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cr
	aD = b + 144
	cs = 0
	ct = m.G0
	H = ct - 16
	m.G0 = H
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == cs {
		goto G
	}
	r = Fn2348(m, c, 16872757)
	a = m.M
	if r != 0 {
		goto H
	}
	f = 0
d:
	m.G0 = H + 16
	if f == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto q
	}
	Fn2323(m, f)
	a = m.M
q:
	cE = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 16384
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cE
	aJ = b + 128
	cF = 0
	cG = m.G0
	I = cG - 16
	m.G0 = I
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == cF {
		goto I
	}
	s = Fn2348(m, c, 16872757)
	a = m.M
	if s != 0 {
		goto J
	}
	g = 0
e:
	m.G0 = I + 16
	if g == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto r
	}
	Fn2323(m, g)
	a = m.M
r:
	cR = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR
	aP = b + 112
	cS = 0
	cT = m.G0
	J = cT - 16
	m.G0 = J
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == cS {
		goto K
	}
	t = Fn2348(m, c, 16872757)
	a = m.M
	if t != 0 {
		goto L
	}
	h = 0
f:
	m.G0 = J + 16
	if h == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto s
	}
	Fn2323(m, h)
	a = m.M
s:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c4
	aV = b + 96
	c5 = 0
	c6 = m.G0
	K = c6 - 16
	m.G0 = K
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == c5 {
		goto M
	}
	u = Fn2348(m, c, 16872757)
	a = m.M
	if u != 0 {
		goto N
	}
	i = 0
g:
	m.G0 = K + 16
	if i == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto t
	}
	Fn2323(m, i)
	a = m.M
t:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8192
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dh
	a1 = b + 80
	di = 0
	dj = m.G0
	L = dj - 16
	m.G0 = L
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == di {
		goto O
	}
	v = Fn2348(m, c, 16872757)
	a = m.M
	if v != 0 {
		goto P
	}
	j = 0
h:
	m.G0 = L + 16
	if j == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto u
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		goto u
	}
	Fn2323(m, j)
	a = m.M
u:
	du = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 19619644
	a7 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = du
	a8 = b + 64
	dv = 0
	dw = m.G0
	N = dw - a7
	m.G0 = N
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == dv {
		goto Q
	}
	w = Fn2348(m, c, 16872757)
	a = m.M
	if w != 0 {
		goto R
	}
	k = 0
i:
	m.G0 = N + 16
	if k == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto v
	}
	Fn2323(m, k)
	a = m.M
v:
	dH = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dH
	be = b + 48
	dI = 0
	dJ = m.G0
	O = dJ - 16
	m.G0 = O
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == dI {
		goto S
	}
	x = Fn2348(m, c, 16872757)
	a = m.M
	if x != 0 {
		goto T
	}
	l = 0
j:
	m.G0 = O + 16
	if l == 0 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto w
	}
	Fn2323(m, l)
	a = m.M
w:
	dU = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 131072
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dU
	bk = b + 32
	dV = 0
	dW = m.G0
	P = dW - 16
	m.G0 = P
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == dV {
		goto U
	}
	y = Fn2348(m, c, 16872757)
	a = m.M
	if y != 0 {
		goto V
	}
	n = 0
k:
	m.G0 = P + 16
	if n == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		goto x
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	if bp != 0 {
		goto x
	}
	Fn2323(m, n)
	a = m.M
x:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d7
	bq = 16
	br = b + bq
	d8 = m.G0
	R = d8 - bq
	m.G0 = R
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == Q {
		goto W
	}
	z = Fn2348(m, c, 16802639)
	a = m.M
	if z != 0 {
		goto X
	}
	o = 0
l:
	m.G0 = R + 16
	if o != 0 {
		goto Y
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		d = Q
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		d = Q
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = Q
	goto a
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		d = F
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		d = F
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = F
	goto a
o:
	if aq&256 == 0 {
		d = 19619644
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aq + -256
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, eI, 16879896)
	a = m.M
	d = eH
	goto a
C:
	ca = Fn2030(m, aw, av, D+12)
	a = m.M
	if ca != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av
	cb = *(*int32)(unsafe.Add(a, _consts[98]))
	cc = Fn4454(m, cb, 16832533, D)
	a = m.M
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c = cd
	goto D
E:
	ay = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if ay == 0 {
		goto aa
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if ch != 0 {
		e = 0
		goto c
	}
aa:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, U, cj, 16896653)
	a = m.M
	e = ci
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ax
	ck = Fn2373(m, q)
	a = m.M
	if ck != 0 {
		goto ab
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	*(*int32)(unsafe.Add(a, uint32(G))) = cm
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[7]))
	cp = Fn4459(m, U, co, 16904163, G)
	a = m.M
	V = cn
ac:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		e = V
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		e = V
		goto c
	}
	Fn2323(m, q)
	a = m.M
	e = V
	goto c
ab:
	cq = Fn910(m, U, q, 16963170, ax)
	a = m.M
	V = cq
	goto ac
G:
	aE = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if aE == 0 {
		goto ad
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if cu != 0 {
		f = 0
		goto d
	}
ad:
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, W, cw, 16896653)
	a = m.M
	f = cv
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aD
	cx = Fn2373(m, r)
	a = m.M
	if cx != 0 {
		goto ae
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+12)))
	*(*int32)(unsafe.Add(a, uint32(H))) = cz
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	cC = Fn4459(m, W, cB, 16904163, H)
	a = m.M
	X = cA
af:
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		f = X
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		f = X
		goto d
	}
	Fn2323(m, r)
	a = m.M
	f = X
	goto d
ae:
	cD = Fn910(m, W, r, 16963170, aD)
	a = m.M
	X = cD
	goto af
I:
	aK = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if aK == 0 {
		goto ag
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if cH != 0 {
		g = 0
		goto e
	}
ag:
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, Y, cJ, 16896653)
	a = m.M
	g = cI
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aJ
	cK = Fn2373(m, s)
	a = m.M
	if cK != 0 {
		goto ah
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+12)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[7]))
	cP = Fn4459(m, Y, cO, 16904163, I)
	a = m.M
	Z = cN
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		g = Z
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		g = Z
		goto e
	}
	Fn2323(m, s)
	a = m.M
	g = Z
	goto e
ah:
	cQ = Fn910(m, Y, s, 16963170, aJ)
	a = m.M
	Z = cQ
	goto ai
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if aQ == 0 {
		goto aj
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if cU != 0 {
		h = 0
		goto f
	}
aj:
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, aa, cW, 16896653)
	a = m.M
	h = cV
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aP
	cX = Fn2373(m, t)
	a = m.M
	if cX != 0 {
		goto ak
	}
	cY = *(*int32)(unsafe.Add(a, uint32(t+4)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+12)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[7]))
	c2 = Fn4459(m, aa, c1, 16904163, J)
	a = m.M
	ab = c0
al:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		h = ab
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		h = ab
		goto f
	}
	Fn2323(m, t)
	a = m.M
	h = ab
	goto f
ak:
	c3 = Fn910(m, aa, t, 16963170, aP)
	a = m.M
	ab = c3
	goto al
M:
	aW = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if aW == 0 {
		goto am
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	if c7 != 0 {
		i = 0
		goto g
	}
am:
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, ac, c9, 16896653)
	a = m.M
	i = c8
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aV
	da = Fn2373(m, u)
	a = m.M
	if da != 0 {
		goto an
	}
	db = *(*int32)(unsafe.Add(a, uint32(u+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+12)))
	*(*int32)(unsafe.Add(a, uint32(K))) = dc
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[7]))
	df = Fn4459(m, ac, de, 16904163, K)
	a = m.M
	ad = dd
ao:
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		i = ad
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		i = ad
		goto g
	}
	Fn2323(m, u)
	a = m.M
	i = ad
	goto g
an:
	dg = Fn910(m, ac, u, 16963170, aV)
	a = m.M
	ad = dg
	goto ao
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if a2 == 0 {
		goto ap
	}
	dk = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	if dk != 0 {
		j = 0
		goto h
	}
ap:
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, ae, dm, 16896653)
	a = m.M
	j = dl
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a1
	dn = Fn2373(m, v)
	a = m.M
	if dn != 0 {
		goto aq
	}
	do = *(*int32)(unsafe.Add(a, uint32(v+4)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+12)))
	*(*int32)(unsafe.Add(a, uint32(L))) = dp
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[7]))
	ds = Fn4459(m, ae, dr, 16904163, L)
	a = m.M
	af = dq
ar:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		j = af
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		j = af
		goto h
	}
	Fn2323(m, v)
	a = m.M
	j = af
	goto h
aq:
	dt = Fn910(m, ae, v, 16963170, a1)
	a = m.M
	af = dt
	goto ar
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if a9 == 0 {
		goto as
	}
	dx = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	if dx != 0 {
		k = 0
		goto i
	}
as:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, ag, dz, 16896653)
	a = m.M
	k = dy
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a8
	dA = Fn2373(m, w)
	a = m.M
	if dA != 0 {
		goto at
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+12)))
	*(*int32)(unsafe.Add(a, uint32(N))) = dC
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[7]))
	dF = Fn4459(m, ag, dE, 16904163, N)
	a = m.M
	ah = dD
au:
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		k = ah
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		k = ah
		goto i
	}
	Fn2323(m, w)
	a = m.M
	k = ah
	goto i
at:
	dG = Fn910(m, ag, w, 16963170, a8)
	a = m.M
	ah = dG
	goto au
S:
	bf = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if bf == 0 {
		goto av
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	if dK != 0 {
		l = 0
		goto j
	}
av:
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, ai, dM, 16896653)
	a = m.M
	l = dL
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = be
	dN = Fn2373(m, x)
	a = m.M
	if dN != 0 {
		goto aw
	}
	dO = *(*int32)(unsafe.Add(a, uint32(x+4)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+12)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dP
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[7]))
	dS = Fn4459(m, ai, dR, 16904163, O)
	a = m.M
	aj = dQ
ax:
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bg {
		l = aj
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bh
	if bh != 0 {
		l = aj
		goto j
	}
	Fn2323(m, x)
	a = m.M
	l = aj
	goto j
aw:
	dT = Fn910(m, ai, x, 16963170, be)
	a = m.M
	aj = dT
	goto ax
U:
	bl = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if bl == 0 {
		goto ay
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	if dX != 0 {
		n = 0
		goto k
	}
ay:
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, ak, dZ, 16896653)
	a = m.M
	n = dY
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bk
	d0 = Fn2373(m, y)
	a = m.M
	if d0 != 0 {
		goto az
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+12)))
	*(*int32)(unsafe.Add(a, uint32(P))) = d2
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[7]))
	d5 = Fn4459(m, ak, d4, 16904163, P)
	a = m.M
	al = d3
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		n = al
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bn
	if bn != 0 {
		n = al
		goto k
	}
	Fn2323(m, y)
	a = m.M
	n = al
	goto k
az:
	d6 = Fn910(m, ak, y, 16963170, bk)
	a = m.M
	al = d6
	goto aA
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto y
	}
	Fn2323(m, o)
	a = m.M
y:
	ej = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ej
	ek = 0
	el = m.G0
	S = el - 16
	m.G0 = S
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == ek {
		goto aB
	}
	A = Fn2348(m, c, 16923253)
	a = m.M
	if A != 0 {
		goto aC
	}
	p = 0
m:
	m.G0 = S + 16
	if p != 0 {
		goto aD
	}
	as = 0
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		d = as
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		d = as
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = as
	goto a
W:
	bs = *(*int32)(unsafe.Add(a, uint32(am+88)))
	if bs == 0 {
		goto aE
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	if d9 != 0 {
		o = 0
		goto l
	}
aE:
	ea = 0
	eb = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, am, eb, 16896653)
	a = m.M
	o = ea
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = br
	ec = Fn2373(m, z)
	a = m.M
	if ec != 0 {
		goto aF
	}
	ed = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+12)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ee
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[7]))
	eh = Fn4459(m, am, eg, 16904163, R)
	a = m.M
	an = ef
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		o = an
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		o = an
		goto l
	}
	Fn2323(m, z)
	a = m.M
	o = an
	goto l
aF:
	ei = Fn910(m, am, z, 16873681, br)
	a = m.M
	an = ei
	goto aG
aD:
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto z
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto z
	}
	Fn2323(m, p)
	a = m.M
z:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto A
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto A
	}
	Fn2323(m, c)
	a = m.M
A:
	bI = l0 + 20
	ew = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = ew & -2
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	at = l0 + 12
	bK = *(*int32)(unsafe.Add(a, uint32(at)))
	if bK == 0 {
		aq = bJ
		goto o
	}
	B = bK
aH:
	C = *(*int32)(unsafe.Add(a, uint32(B+20)))
	if C == 0 {
		goto aI
	}
	eJ = Fn6232(m, l0)
	a = m.M
	eK = *(*int64)(unsafe.Add(a, uint32(B)))
	ar = eJ - eK
	eL = *(*int64)(unsafe.Add(a, uint32(B+8)))
	T = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if T == 0 {
		goto aJ
	}
	bL = T + 8
	eM = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(bL))) = eM + ar
aJ:
	b1 = ar - eL
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = T
	bM = C + 40
	ex = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		goto aK
	}
	bO = C + 16
	eN = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(bO))) = eN + ar
aL:
	bQ = C + 24
	eO = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(bQ))) = eO + b1
	bR = C + 32
	ez = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ez + 1
	if T == 0 {
		goto n
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if eA&2 == 0 {
		goto n
	}
	eB = *(*int32)(unsafe.Add(a, uint32(T+20)))
	E = Fn6235(m, eB+44, C)
	a = m.M
	if E == 0 {
		goto n
	}
	bS = E + 40
	eC = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	if bT != 0 {
		goto aM
	}
	bU = E + 16
	eP = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(bU))) = eP + ar
aN:
	bW = E + 24
	eQ = *(*int64)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(bW))) = eQ + b1
	bX = E + 32
	eE = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = eE + 1
n:
	Fn2582(m, B)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(at)))
	if bY != 0 {
		B = bY
		goto aH
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aq = eG
	goto o
aB:
	bz = *(*int32)(unsafe.Add(a, uint32(ao+88)))
	if bz == 0 {
		goto aO
	}
	em = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	if em != 0 {
		p = 0
		goto m
	}
aO:
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4466(m, ao, eo, 16896653)
	a = m.M
	p = en
	goto m
aC:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = b
	ep = Fn2373(m, A)
	a = m.M
	if ep != 0 {
		goto aP
	}
	eq = *(*int32)(unsafe.Add(a, uint32(A+4)))
	er = *(*int32)(unsafe.Add(a, uint32(eq+12)))
	*(*int32)(unsafe.Add(a, uint32(S))) = er
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[7]))
	eu = Fn4459(m, ao, et, 16904163, S)
	a = m.M
	ap = es
aQ:
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bA {
		p = ap
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bB
	if bB != 0 {
		p = ap
		goto m
	}
	Fn2323(m, A)
	a = m.M
	p = ap
	goto m
aP:
	ev = Fn910(m, ao, A, 16874214, b)
	a = m.M
	ap = ev
	goto aQ
aI:
	eF = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(at))) = eF
	goto n
aK:
	bP = C + 36
	ey = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ey + 1
	goto aL
aM:
	bV = E + 36
	eD = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = eD + 1
	goto aN
}
func Fn6270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bG, i, bH, ao, ap, bI, aq, v, ar, as, w, at, bJ, au, o, r int32
	var bK, bL, bM, av, bN, aw, ax, F, G, ay, bO, x, p, b, H, bP int32
	var bQ, az, I, J, s, K, aA, L, bR, j, N, bS, bT, O, aB, bU int32
	var P, bV, bW, Q, f, bX, bY, bZ, b0, b1, n, b2, aC, b3, b4, b5 int32
	var b6, b7, b8, b9, aD, ca, cb, cc, cd, ce, cf, g, R, cg, ch, S int32
	var aE, ci, T, cj, ck, U, l, cl, cm, cn, co, cp, V, cq, aF, cr int32
	var cs, ct, cu, y, aG, aH, W, cv, cw, X, c, cx, aI, cy, aJ, Y int32
	var aK, Z, aL, cz, cA, cB, cC, aM, aa, aN, ab, aO, aP, cD, z, t int32
	var cE, aQ, aR, cF, aS, cG, aT, aU, cH, aV, cI, aW, d, cJ, aX, cK int32
	var aY, aZ, ac, a0, a1, cL, cM, cN, a2, cO, cP, k, ad, a3, a4, cQ int32
	var cR, a5, cS, cT, cU, cV, a6, cW, cX, cY, cZ, a7, c0, c1, c2, c3 int32
	var c4, c5, c6, a8, c7, ae, A, af, a9, ba, c8, bb, c9, bc, bd, ag int32
	var ah, be, da, db, dc, dd, bf, bg, ai, bh, bi, de, B, df, bj, bk int32
	var dg, bl, dh, bm, bn, di, bo, dj, dk, h, dl, aj, bp, u, dm, dn int32
	var do, bq, dp, br, ak, bs, al, bt, dq, dr, ds, bu, dt, du, C, dv int32
	var bv, bw, dw, bx, dx, by, bz, dy, bA, dz, dA, dB, bB, dC, dD, dE int32
	var dF, am, dG, q, D, bC, bD, E, dH, dI, bE, an, bF, e int32
	_, _, _, _, _, _, _ = bY, cm, cB, cM, dc, dr, dC
	bG = m.G0
	i = bG - 16
	m.G0 = i
	bH = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if bH == 0 {
		goto E
	}
	ao = Fn3380(m, l1, i)
	a = m.M
	if ao != 0 {
		goto F
	}
	ap = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	aq = bI + 88
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	if v == ap {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto d
	}
	Fn2323(m, v)
	a = m.M
d:
	w = Fn3357(m, l1, 16980459, 16806747)
	a = m.M
	if w != 0 {
		goto G
	}
	e = -1
a:
	m.G0 = i + 16
	return e
k:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		e = p
		goto a
	}
	an = -1
	bF = bE + an
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		e = an
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = an
	goto a
l:
	if b == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if D == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		goto e
	}
	Fn2323(m, D)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	dH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[96])))
	if dH != 0 {
		goto H
	}
	dI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dI
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[96]))) = 1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[97]))) = b
I:
	e = -1
	goto a
n:
	dk = m.G0
	h = dk - 48
	m.G0 = h
	dl = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if dl != 0 {
		q = 0
		goto c
	}
	aj = -1
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	dm = Fn6295(m, bp, l1, u)
	a = m.M
	if dm < 0 {
		q = aj
		goto c
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if dn < 4 {
		goto J
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if do != 0 {
		goto K
	}
	ak = 1
	bs = 0
L:
	al = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	bt = al + ak
	dq = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if bt <= dq {
		C = al
		goto o
	}
	if al < ak^1073741823 {
		goto M
	}
	dr = Fn4493(m)
	a = m.M
	q = aj
c:
	m.G0 = h + 48
	e = q
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if G&32 == 0 {
		goto N
	}
	if G&64 != 0 {
		goto O
	}
	ay = 28
P:
	x = l1 + ay
Q:
	p = -1
	b = Fn774(m, F, 0)
	a = m.M
	if b == 0 {
		e = p
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if H == 0 {
		az = b
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bP == 0 {
		goto R
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(H+20)))
	I = bQ
S:
	if F < 1 {
		aH = I
		goto T
	}
	J = x
	s = I
	K = x
	aA = F
	L = x
U:
	switch int32(uint32(G)>>2)&7 + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(j) < 65536 {
		g = j
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if N == 0 {
		O = b
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bS == 0 {
		goto X
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N+20)))
	O = bT
q:
	aB = 0
	bU = Fn778(m, b, 9)
	a = m.M
	if bU < aB {
		f = aB
		goto Y
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if P == 0 {
		Q = b
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bV == 0 {
		goto Z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P+20)))
	Q = bW
r:
	f = Q + (s - O)
Y:
	if f == 0 {
		goto l
	}
	bX = 21852
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bX)
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[126]))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(j)>>28)))))
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, _consts[126]))
	n = 15
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(j)>>24)&n))))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(b2)
	aC = 4
	b3 = *(*int32)(unsafe.Add(a, _consts[126]))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+int32(uint32(j)>>20)&n))))
	*(*uint8)(unsafe.Add(a, uint32(f+aC))) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, _consts[126]))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+int32(uint32(j)>>16)&n))))
	*(*uint8)(unsafe.Add(a, uint32(f+5))) = uint8(b6)
	b7 = *(*int32)(unsafe.Add(a, _consts[126]))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+int32(uint32(j)>>12)&n))))
	*(*uint8)(unsafe.Add(a, uint32(f+6))) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, _consts[126]))
	aD = 8
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+int32(uint32(j)>>(uint(aD)%32))&n))))
	*(*uint8)(unsafe.Add(a, uint32(f+7))) = uint8(ca)
	cb = *(*int32)(unsafe.Add(a, _consts[126]))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+int32(uint32(j)>>(uint(aC)%32))&n))))
	*(*uint8)(unsafe.Add(a, uint32(f+aD))) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, _consts[126]))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+j&n))))
	*(*uint8)(unsafe.Add(a, uint32(f+9))) = uint8(ce)
	y = f + 10
s:
	aG = aA + -1
	if aG != 0 {
		J = J + 2
		s = y
		K = K + 1
		aA = aG
		L = L + 4
		goto U
	}
	aH = y
T:
	W = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if W == 0 {
		X = b
		goto t
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cv == 0 {
		goto aa
	}
	cw = *(*int32)(unsafe.Add(a, uint32(W+20)))
	X = cw
t:
	c = Fn776(m, b, aH-X)
	a = m.M
	if c == 0 {
		e = p
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if cx != 0 {
		goto ab
	}
	Y = 1
	aK = 0
ac:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aL = Z + Y
	cz = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if aL <= cz {
		z = Z
		goto u
	}
	if Z < Y^1073741823 {
		goto ad
	}
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	cB = Fn1228(m, cA)
	a = m.M
	goto k
v:
	if 255 < r {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if bK < 4 {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(r)
	bL = 140
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(bL)
	av = 2
ae:
	bN = Fn6284(m, l0, i+7, av, au, r, o)
	a = m.M
	if o == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto g
	}
	Fn2323(m, o)
	a = m.M
g:
	if 0 <= bN {
		goto n
	}
	e = -1
	goto a
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	au = ao
	o = 0
	r = bJ
	goto v
G:
	at = *(*int32)(unsafe.Add(a, uint32(w+8)))
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	au = w + 16
	o = w
	r = at
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	bM = 88
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(bM)
	av = 5
	goto ae
N:
	bO = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	x = bO
	goto Q
O:
	ay = 20
	goto P
p:
	I = az
	goto S
R:
	az = H + 16
	goto p
f:
	if uint32(g+-256) < 4294967041 {
		goto h
	}
	if 26 < uint32(g) {
		goto af
	}
	if int32(1)<<(uint(g)%32)&67118080 != 0 {
		goto h
	}
af:
	if g == 92 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(g)
	y = s + 1
	goto s
V:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	g = cf
	goto f
W:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	g = bR
	goto f
X:
	O = N + 16
	goto q
Z:
	Q = P + 16
	goto r
h:
	R = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if R == 0 {
		S = b
		goto x
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cg == 0 {
		goto ag
	}
	ch = *(*int32)(unsafe.Add(a, uint32(R+20)))
	S = ch
x:
	aE = 0
	ci = Fn778(m, b, 5)
	a = m.M
	if ci < aE {
		l = aE
		goto ah
	}
	T = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if T == 0 {
		U = b
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cj == 0 {
		goto ai
	}
	ck = *(*int32)(unsafe.Add(a, uint32(T+20)))
	U = ck
y:
	l = U + (s - S)
ah:
	if l == 0 {
		goto l
	}
	cl = 30044
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(cl)
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[126]))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn+int32(uint32(g)>>12)))))
	*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(co)
	cp = *(*int32)(unsafe.Add(a, _consts[126]))
	V = 15
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp+int32(uint32(g)>>8)&V))))
	*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(cq)
	aF = 4
	cr = *(*int32)(unsafe.Add(a, _consts[126]))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr+int32(uint32(g)>>(uint(aF)%32))&V))))
	*(*uint8)(unsafe.Add(a, uint32(l+aF))) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, _consts[126]))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct+g&V))))
	*(*uint8)(unsafe.Add(a, uint32(l+5))) = uint8(cu)
	y = l + 6
	goto s
ag:
	S = R + 16
	goto x
ai:
	U = T + 16
	goto y
aa:
	X = W + 16
	goto t
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	cy = base.B2i32(aI == -1)
	if aI == -1 {
		goto aj
	}
	aJ = 1
ak:
	Y = aJ
	aK = cy
	goto ac
aj:
	aJ = 10
	goto ak
u:
	t = l0 + 32
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	aQ = cE + 16
	if aK == 0 {
		aU = z
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = z
	aR = aQ + z
	cF = -2
	*(*uint8)(unsafe.Add(a, uint32(aR)+8)) = uint8(cF)
	*(*int64)(unsafe.Add(a, uint32(aR))) = -72340172838076674
	aS = l0 + 36
	cG = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cG + 9
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	aU = aT
al:
	cH = 86
	*(*uint8)(unsafe.Add(a, uint32(aQ+aU))) = uint8(cH)
	aV = l0 + 36
	cI = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = cI + 1
	aW = c + 16
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if cJ != 0 {
		goto am
	}
	aZ = 0
	ac = d
an:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	a1 = a0 + ac
	cL = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if a1 <= cL {
		goto z
	}
	if a0 < 1073741823-ac {
		goto ao
	}
	cM = Fn4493(m)
	a = m.M
	ae = -1
A:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= ae {
		goto ap
	}
	if 1073741823 < A {
		e = p
		goto a
	}
	af = -1
	a9 = A + af
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		e = af
		goto a
	}
	Fn2323(m, c)
	a = m.M
	e = af
	goto a
ad:
	cC = base.I32_div_s(aL, int32(2))
	aM = cC * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = aM
	aa = l0 + 32
	aN = Fn816(m, aa, aM)
	a = m.M
	if -1 < aN {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP
	if aP != 0 {
		goto i
	}
	Fn2323(m, ab)
	a = m.M
i:
	if aN < 0 {
		goto k
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	z = cD
	goto u
am:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	cK = base.B2i32(aX == -1)
	if aX == -1 {
		goto aq
	}
	aY = d
ar:
	aZ = cK
	ac = aY
	goto an
aq:
	aY = d + 9
	goto ar
z:
	cP = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	k = cP + 16
	if aZ == 0 {
		goto as
	}
	ad = l0 + 36
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = a3
	a4 = k + a3
	cQ = -2
	*(*uint8)(unsafe.Add(a, uint32(a4)+8)) = uint8(cQ)
	*(*int64)(unsafe.Add(a, uint32(a4))) = -72340172838076674
	cR = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cR + 9
as:
	if 7 < d {
		goto at
	}
	if d < 1 {
		goto b
	}
	a5 = l0 + 36
	cS = *(*int32)(unsafe.Add(a, uint32(a5)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	*(*uint8)(unsafe.Add(a, uint32(k+cS))) = uint8(cT)
	if d == 1 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a5)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	*(*uint8)(unsafe.Add(a, uint32(k+cU+1))) = uint8(cV)
	if d == 2 {
		goto b
	}
	a6 = l0 + 36
	cW = *(*int32)(unsafe.Add(a, uint32(a6)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	*(*uint8)(unsafe.Add(a, uint32(k+cW+2))) = uint8(cX)
	if d == 3 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a6)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+19))))
	*(*uint8)(unsafe.Add(a, uint32(k+cY+3))) = uint8(cZ)
	if d == 4 {
		goto b
	}
	a7 = l0 + 36
	c0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+20))))
	*(*uint8)(unsafe.Add(a, uint32(k+c0+4))) = uint8(c1)
	if d == 5 {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	*(*uint8)(unsafe.Add(a, uint32(k+c2+5))) = uint8(c3)
	if d == 6 {
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	*(*uint8)(unsafe.Add(a, uint32(k+c4+6))) = uint8(c5)
b:
	a8 = l0 + 36
	c7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = c7 + d
	ae = d
	goto A
ao:
	cN = base.I32_div_s(a1, int32(2))
	a2 = cN * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = a2
	cO = Fn817(m, l0+32, a2)
	a = m.M
	if 0 <= cO {
		goto z
	}
	ae = -1
	goto A
at:
	if d == 0 {
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	base.MemoryCopy(m, k+c6, aW, d)
	goto b
ap:
	if 1073741823 < A {
		goto B
	}
	ba = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto B
	}
	Fn2323(m, c)
	a = m.M
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c8 != 0 {
		goto au
	}
	bd = 0
	ag = 1
av:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	be = ah + ag
	da = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if be <= da {
		B = ah
		goto C
	}
	if ah < ag^1073741823 {
		goto aw
	}
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	dc = Fn1228(m, db)
	a = m.M
	e = p
	goto a
au:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	c9 = base.B2i32(bb == -1)
	if bb == -1 {
		goto ax
	}
	bc = 1
ay:
	bd = c9
	ag = bc
	goto av
ax:
	bc = 10
	goto ay
C:
	df = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = df + 16
	if bd == 0 {
		bn = B
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = B
	bk = bj + B
	dg = -2
	*(*uint8)(unsafe.Add(a, uint32(bk)+8)) = uint8(dg)
	*(*int64)(unsafe.Add(a, uint32(bk))) = -72340172838076674
	bl = l0 + 36
	dh = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = dh + 9
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	bn = bm
az:
	di = 10
	*(*uint8)(unsafe.Add(a, uint32(bj+bn))) = uint8(di)
	bo = l0 + 36
	dj = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = dj + 1
	goto n
aw:
	dd = base.I32_div_s(be, int32(2))
	bf = dd * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = bf
	bg = Fn816(m, t, bf)
	a = m.M
	if -1 < bg {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bi
	if bi != 0 {
		goto j
	}
	Fn2323(m, ai)
	a = m.M
j:
	if bg < 0 {
		e = p
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	B = de
	goto C
J:
	dA = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if dA != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	dB = 112
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dB)
	bB = h + 16
	dC = Fn5146(m, bB|1, 29, 17035074, h)
	a = m.M
	dD = Fn9540(m, bB)
	a = m.M
	am = dD
D:
	dG = Fn6267(m, l0, h+16, am)
	a = m.M
	q = dG >> 31
	goto c
K:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	dp = base.B2i32(bq == -1)
	if bq == -1 {
		goto aB
	}
	br = 1
aC:
	ak = br
	bs = dp
	goto L
aB:
	br = 10
	goto aC
o:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bv = dv + 16
	if bs == 0 {
		bz = C
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = C
	bw = bv + C
	dw = -2
	*(*uint8)(unsafe.Add(a, uint32(bw)+8)) = uint8(dw)
	*(*int64)(unsafe.Add(a, uint32(bw))) = -72340172838076674
	bx = l0 + 36
	dx = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dx + 9
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	bz = by
aD:
	dy = 148
	*(*uint8)(unsafe.Add(a, uint32(bv+bz))) = uint8(dy)
	bA = l0 + 36
	dz = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dz + 1
	q = 0
	goto c
M:
	ds = base.I32_div_s(bt, int32(2))
	bu = ds * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = bu
	dt = Fn817(m, l0+32, bu)
	a = m.M
	if dt < 0 {
		q = aj
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	C = du
	goto o
aA:
	if !(255 < u) {
		*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(u)
		dE = 113
		*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dE)
		am = 2
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h)+17)) = u
	dF = 114
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dF)
	am = 5
	goto D
m:
	goto I
H:
	Fn2582(m, b)
	a = m.M
	goto m
}
func Fn6986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dk, A, B, a5, a6, dl, l, dm, H, dn, do, dp, dq, dr, a7, ds int32
	var a8, dt, du, a9, dv, ba, I, bb, dw, J, dx, Y, dy, bc, bd, Z int32
	var be, bf, dz, aa, dA, bg, dB, dC, dD, dE, K, bh, dF, dG, dH, f int32
	var g, dI, r, ab, bi, ac, ad, dJ, dK, dL, dM, dN, dO, dP, ae, bj int32
	var bk, bl, dQ, dR, bm, dS, bn, af, bo, bp, bq, c, ag, br, e, dT int32
	var s, ah, bs, ai, aj, dU, dV, dW, dX, dY, dZ, d0, ak, bt, bu, bv int32
	var d1, d2, bw, d3, bx, al, by, bz, bA, n, bB, bC, bD, o, d4, k int32
	var bE, bF, bG, bH, d5, d6, am, bI, d7, E, d8, bJ, bK, an, b, bL int32
	var bM, bN, bO, L, bP, d9, h, ea, t, ao, bQ, ap, aq, eb, ec, ed int32
	var ee, ef, eg, eh, ar, bR, bS, bT, ei, ej, bU, ek, bV, as, bW, bX int32
	var bY, p, bZ, el, em, b0, at, b1, b2, b3, b4, en, i, eo, u, au int32
	var b5, av, aw, ep, eq, er, es, et, eu, ev, ax, b6, b7, b8, ew, ex int32
	var b9, ey, ca, ay, cb, cc, cd, q, ce, ez, eA, cf, az, cg, ch, ci int32
	var cj, ck, cl, N, eB, eC, y, eD, cm, cn, aA, co, O, cp, cq, aB int32
	var cr, aC, cs, ct, cu, P, cv, eE, cw, eF, aD, cx, eG, aE, aF, cy int32
	var cz, aG, F, C, aH, eH, eI, j, eJ, v, aI, cA, aJ, aK, eK, eL int32
	var eM, eN, eO, eP, eQ, aL, cB, cC, cD, eR, eS, cE, eT, cF, aM, cG int32
	var cH, cI, d, aN, Q, aO, aP, cJ, cK, cL, aQ, cM, eU, cN, aR, aS int32
	var eV, eW, eX, eY, cO, cP, aT, eZ, e0, aU, cQ, R, e1, e2, z, e3 int32
	var cR, cS, aV, cT, S, cU, cV, aW, cW, aX, cX, cY, cZ, T, c0, e4 int32
	var c1, e5, aY, c2, e6, aZ, e7, a0, c3, e8, e9, c4, U, fa, fb, V int32
	var W, fc, fd, G, fe, c5, X, c6, c7, D, ff, c8, c9, a1, a2, da int32
	var w, a3, fg, fh, fi, db, dc, fj, a4, dd, de, df, dg, fk, dh, di int32
	var dj, x int32
	_, _, _, _, _, _, _, _, _, _, _, _ = dr, dv, dE, dG, d8, eD, eG, eY, e3, e6, fe, ff
	dk = m.G0
	A = dk - 16
	m.G0 = A
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*int32)(unsafe.Add(a, uint32(B+788)))
	if uint32(a5) <= uint32(A) {
		goto w
	}
	if uint32(A) < uint32(a5+-16384) {
		goto w
	}
	a6 = 16939989
	dl = m.G0
	l = dl - 112
	m.G0 = l
	dm = *(*int32)(unsafe.Add(a, uint32(B+792)))
	if uint32(l) < uint32(dm) {
		goto W
	}
	H = B + 44
	dn = *(*int32)(unsafe.Add(a, uint32(H)))
	if dn != 0 {
		a8 = 0
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	do = *(*int32)(unsafe.Add(a, uint32(B+784)))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = a6
	dp = base.I32_div_s(do-l, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dp
	dq = *(*int32)(unsafe.Add(a, _consts[109]))
	dr = Fn4459(m, B, dq, 16832682, l+16)
	a = m.M
	a7 = -1
	ds = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ds + a7
	a8 = a7
X:
	m.G0 = l + 112
	if a8 != 0 {
		x = 0
		goto f
	}
w:
	ba = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bb = 19879096
	dw = m.G0
	J = dw - 16
	m.G0 = J
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(I+85))))
	if dx&2 == ba {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(I+448)))
	if Y == 0 {
		goto Y
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Y+44)))
	if dy == bb {
		K = Y
		goto y
	}
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(I+172)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	if bd < 2 {
		goto x
	}
	Z = bc + 20
	be = bd + -1
Z:
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bf+85))))
	if dz&2 == 0 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(bf+448)))
	if aa == 0 {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aa+44)))
	if dA == bb {
		K = aa
		goto y
	}
z:
	bg = be + -1
	if bg != 0 {
		Z = Z + 4
		be = bg
		goto Z
	}
x:
	dB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(J))) = dB
	dC = 0
	dD = *(*int32)(unsafe.Add(a, _consts[7]))
	dE = Fn4454(m, dD, 16899538, J)
	a = m.M
	K = dC
y:
	m.G0 = J + 16
	bh = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if bh == 19619052 {
		goto A
	}
	dF = Fn2866(m, bh, 19619052)
	a = m.M
	if dF != 0 {
		goto A
	}
	dG = Fn4492(m)
	a = m.M
	f = 0
aa:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dI = m.G0
	r = dI - 16
	m.G0 = r
	ab = 19619644
	if g != ab {
		goto ab
	}
	bi = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < bi {
		c = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = bi + 1
	c = ab
a:
	m.G0 = r + 16
	if c == 0 {
		x = ba
		goto f
	}
	ag = 0
	br = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if br == ag {
		o = ag
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(br)))
	if e == 0 {
		o = ag
		goto l
	}
	dT = m.G0
	s = dT - 16
	m.G0 = s
	ah = 19619644
	if e != ah {
		goto ac
	}
	bs = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < bs {
		n = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = bs + 1
	n = ah
b:
	m.G0 = s + 16
	if n != 0 {
		o = n
		goto l
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		x = bB
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD == 0 {
		dj = c
		goto B
	}
	x = bB
f:
	m.G0 = A + 16
	return x
W:
	dt = *(*int32)(unsafe.Add(a, uint32(B+784)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a6
	du = base.I32_div_s(dt-l, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(l))) = du
	a9 = l + 32
	dv = Fn9512(m, a9, 80, 16832638, l)
	a = m.M
	Fn5245(m, 16868904, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dH = *(*int32)(unsafe.Add(a, uint32(K+12)))
	f = dH
	goto aa
ab:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ad != 19646544 {
		goto ad
	}
	if ac <= 1073741823 {
		goto ae
	}
	c = g
	goto a
ad:
	if ac != 1 {
		goto m
	}
	if ad != 19611248 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
ag:
	dJ = Fn1939(m, g, r+8, r, r+12)
	a = m.M
	if dJ == 0 {
		goto ah
	}
	dK = *(*int32)(unsafe.Add(a, uint32(r)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+4)))
	if dL != 19646544 {
		goto m
	}
	dM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+4)))
	if dN == 19646544 {
		goto ag
	}
m:
	bl = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bl != 0 {
		goto ai
	}
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn4467(m, dR, 16920410)
	a = m.M
	c = dQ
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
	c = g
	goto a
C:
	Fn2323(m, g)
	a = m.M
	c = bq
	goto a
af:
	dP = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if ad != dP {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	ae = Fn6986(m, g, l1)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		c = ae
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk == 0 {
		bq = ae
		goto C
	}
	c = ae
	goto a
ah:
	dO = Fn2002(m, g)
	a = m.M
	c = dO
	goto a
ai:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		bn = bl
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bm + 1
	dS = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bn = dS
aj:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	af = Fn899(m, bn, r, 2, 0)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		c = af
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		c = af
		goto a
	}
	bq = af
	goto C
B:
	Fn2323(m, dj)
	a = m.M
	x = 0
	goto f
l:
	d4 = *(*int32)(unsafe.Add(a, uint32(f+52)))
	k = Fn4588(m, d4)
	a = m.M
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k+20))) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = c
	bF = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < bF {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = bF + 1
al:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 19619644
	bG = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < bG {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = bG + 1
am:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(k+24))) = bH
	*(*int32)(unsafe.Add(a, uint32(k+16))) = 19619644
	Fn4583(m, k)
	a = m.M
	if o == bH {
		an = k
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if d5 != 19611248 {
		goto an
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if d6 == 0 {
		an = k
		goto n
	}
an:
	am = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+20))) = am
	if am == 0 {
		goto ao
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		E = am
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bI + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	E = d7
ap:
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(E+12))) = E + 16
	*(*int64)(unsafe.Add(a, uint32(E+4))) = 17179869184
	b = k
aq:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto D
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto D
	}
	Fn2323(m, c)
	a = m.M
D:
	if o == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bO
	if bO != 0 {
		goto o
	}
	Fn2323(m, o)
	a = m.M
o:
	L = 0
	if b == L {
		x = L
		goto f
	}
	bP = l0 + 12
	d9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	h = d9 & -2
	ea = m.G0
	t = ea - 16
	m.G0 = t
	ao = 19619644
	if h != ao {
		goto ar
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < bQ {
		p = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = bQ + 1
	p = ao
c:
	m.G0 = t + 16
	if p == 0 {
		goto g
	}
	bZ = b + 12
	el = *(*int32)(unsafe.Add(a, uint32(bZ)))
	em = *(*int32)(unsafe.Add(a, uint32(bP)))
	b0 = -2
	*(*int32)(unsafe.Add(a, uint32(bZ))) = em&1 | p&b0
	at = el & b0
	b1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b1 {
		goto E
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = b2
	if b2 != 0 {
		goto E
	}
	Fn2323(m, at)
	a = m.M
E:
	b3 = 16
	b4 = l0 + b3
	en = *(*int32)(unsafe.Add(a, uint32(b4)))
	i = en & -2
	eo = m.G0
	u = eo - b3
	m.G0 = u
	au = 19619644
	if i != au {
		goto as
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < b5 {
		q = au
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = b5 + 1
	q = au
d:
	m.G0 = u + 16
	if q == 0 {
		goto g
	}
	ce = b + 16
	ez = *(*int32)(unsafe.Add(a, uint32(ce)))
	eA = *(*int32)(unsafe.Add(a, uint32(b4)))
	cf = -2
	*(*int32)(unsafe.Add(a, uint32(ce))) = eA&1 | q&cf
	az = ez & cf
	cg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cg {
		goto F
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ch
	if ch != 0 {
		goto F
	}
	Fn2323(m, az)
	a = m.M
F:
	ci = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ci == 0 {
		goto G
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(ci+4)))
	cl = b + 20
	N = *(*int32)(unsafe.Add(a, uint32(cl)))
	if N == cj {
		goto at
	}
	eB = *(*int32)(unsafe.Add(a, uint32(N+8)))
	eC = *(*int32)(unsafe.Add(a, uint32(N+4)))
	cn = eB
	aA = N
	co = eC
au:
	O = co + ck
	if O <= cn {
		goto H
	}
	cp = 3
	if O < 9 {
		goto av
	}
	cq = 6
aw:
	aB = O>>(uint(cp)%32) + O + cq
	if 536870911 < uint32(aB) {
		goto I
	}
	cr = 1
	if uint32(cr) < uint32(aB) {
		goto ax
	}
	aC = cr
ay:
	cs = aC << 2
	ct = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	if ct == aA+16 {
		goto az
	}
	cu = Fn2581(m, ct, cs)
	a = m.M
	if cu != 0 {
		aD = cu
		goto p
	}
I:
	eG = Fn4493(m)
	a = m.M
	aE = -1
J:
	if aE < 0 {
		goto g
	}
	aF = l0 + 20
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cy == 0 {
		U = cj
		goto j
	}
	cz = 0
	aG = cy
	F = cz
	C = cz
	aH = ck
aA:
	eH = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if eH <= C {
		U = C
		goto j
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	j = *(*int32)(unsafe.Add(a, uint32(eI+F)))
	eJ = m.G0
	v = eJ - 16
	m.G0 = v
	aI = 19619644
	if j != aI {
		goto aB
	}
	cA = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < cA {
		d = aI
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = cA + 1
	d = aI
e:
	m.G0 = v + 16
	if d == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if aN == Q {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN+172)))
	if aO != 0 {
		goto aC
	}
	aP = aN
aD:
	if aP != Q {
		goto aE
	}
	aS = 1
L:
	if aS != 0 {
		goto K
	}
	eV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV+12)))
	*(*int32)(unsafe.Add(a, uint32(A))) = eW
	eX = *(*int32)(unsafe.Add(a, _consts[7]))
	eY = Fn4454(m, eX, 17031177, A)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cO {
		goto h
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cP
	if cP == 0 {
		goto M
	}
h:
	fk = *(*int32)(unsafe.Add(a, uint32(b+20)))
	*(*int32)(unsafe.Add(a, uint32(fk+4))) = C
g:
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dh {
		x = L
		goto f
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	if di != 0 {
		x = L
		goto f
	}
	dj = b
	goto B
ac:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aj != 19646544 {
		goto aF
	}
	if ai <= 1073741823 {
		goto aG
	}
	n = e
	goto b
aF:
	if ai != 1 {
		goto q
	}
	if aj != 19611248 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
aI:
	dU = Fn1939(m, e, s+8, s, s+12)
	a = m.M
	if dU == 0 {
		goto aJ
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+4)))
	if dW != 19646544 {
		goto q
	}
	dX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+4)))
	if dY == 19646544 {
		goto aI
	}
q:
	bv = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bv != 0 {
		goto aK
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn4467(m, d2, 16920410)
	a = m.M
	n = d1
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
	n = e
	goto b
N:
	Fn2323(m, e)
	a = m.M
	n = bA
	goto b
aH:
	d0 = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if aj != d0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	ak = Fn6986(m, e, l1)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		n = ak
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu == 0 {
		bA = ak
		goto N
	}
	n = ak
	goto b
aJ:
	dZ = Fn2002(m, e)
	a = m.M
	n = dZ
	goto b
aK:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		bx = bv
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bw + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bx = d3
aL:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	al = Fn899(m, bx, s, 2, 0)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < by {
		n = al
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bz
	if bz != 0 {
		n = al
		goto b
	}
	bA = al
	goto N
n:
	b = an
	goto aq
i:
	an = 0
	goto n
ao:
	d8 = Fn4493(m)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bJ {
		goto i
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if bK != 0 {
		goto i
	}
	Fn2323(m, k)
	a = m.M
	goto i
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aq != 19646544 {
		goto aM
	}
	if ap <= 1073741823 {
		goto aN
	}
	p = h
	goto c
aM:
	if ap != 1 {
		goto r
	}
	if aq != 19611248 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
aP:
	eb = Fn1939(m, h, t+8, t, t+12)
	a = m.M
	if eb == 0 {
		goto aQ
	}
	ec = *(*int32)(unsafe.Add(a, uint32(t)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+4)))
	if ed != 19646544 {
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+4)))
	if ef == 19646544 {
		goto aP
	}
r:
	bT = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bT != 0 {
		goto aR
	}
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn4467(m, ej, 16920410)
	a = m.M
	p = ei
	goto c
aN:
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
	p = h
	goto c
O:
	Fn2323(m, h)
	a = m.M
	p = bY
	goto c
aO:
	eh = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if aq != eh {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	ar = Fn6986(m, h, l1)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		p = ar
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS == 0 {
		bY = ar
		goto O
	}
	p = ar
	goto c
aQ:
	eg = Fn2002(m, h)
	a = m.M
	p = eg
	goto c
aR:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		bV = bT
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bU + 1
	ek = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bV = ek
aS:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	as = Fn899(m, bV, t, 2, 0)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bW {
		p = as
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bX
	if bX != 0 {
		p = as
		goto c
	}
	bY = as
	goto O
as:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aw != 19646544 {
		goto aT
	}
	if av <= 1073741823 {
		goto aU
	}
	q = i
	goto d
aT:
	if av != 1 {
		goto s
	}
	if aw != 19611248 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
aW:
	ep = Fn1939(m, i, u+8, u, u+12)
	a = m.M
	if ep == 0 {
		goto aX
	}
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	er = *(*int32)(unsafe.Add(a, uint32(eq+4)))
	if er != 19646544 {
		goto s
	}
	es = *(*int32)(unsafe.Add(a, uint32(u)+12))
	et = *(*int32)(unsafe.Add(a, uint32(es+4)))
	if et == 19646544 {
		goto aW
	}
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if b8 != 0 {
		goto aY
	}
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn4467(m, ex, 16920410)
	a = m.M
	q = ew
	goto d
aU:
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
	q = i
	goto d
P:
	Fn2323(m, i)
	a = m.M
	q = cd
	goto d
aV:
	ev = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if aw != ev {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	ax = Fn6986(m, i, l1)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		q = ax
		goto d
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b7
	if b7 == 0 {
		cd = ax
		goto P
	}
	q = ax
	goto d
aX:
	eu = Fn2002(m, i)
	a = m.M
	q = eu
	goto d
aY:
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b9 {
		ca = b8
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b9 + 1
	ey = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ca = ey
aZ:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	ay = Fn899(m, ca, u, 2, 0)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		q = ay
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	if cc != 0 {
		q = ay
		goto d
	}
	cd = ay
	goto P
M:
	Fn2323(m, d)
	a = m.M
	goto h
a0:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < df {
		goto h
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dg
	if dg != 0 {
		goto h
	}
	goto M
G:
	if 1029 < uint32(l0+5) {
		goto a1
	}
	w = l0<<4 + 19674560
k:
	if w == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if fg&32 != 0 {
		goto a2
	}
	if a3 == 19614240 {
		goto a3
	}
	fh = Fn2866(m, a3, 19614240)
	a = m.M
	if fh == 0 {
		goto a4
	}
a3:
	fi = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, fi, 16789825)
	a = m.M
	a4 = -1
Q:
	dd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dd {
		goto R
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = de
	if de != 0 {
		goto R
	}
	Fn2323(m, w)
	a = m.M
R:
	if a4 < 0 {
		goto g
	}
	x = b
	goto f
at:
	y = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl))) = y
	if y == 0 {
		eD = Fn4493(m)
		a = m.M
		aE = -1
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	*(*int32)(unsafe.Add(a, uint32(y+12))) = y + 16
	cm = 4
	*(*int32)(unsafe.Add(a, uint32(y+8))) = cm
	cn = cm
	aA = y
	co = 0
	goto au
H:
	aE = 0
	goto J
av:
	cq = cp
	goto aw
ax:
	aC = aB
	goto ay
p:
	cx = *(*int32)(unsafe.Add(a, uint32(b+20)))
	*(*int32)(unsafe.Add(a, uint32(cx+12))) = aD
	*(*int32)(unsafe.Add(a, uint32(cx+8))) = aC
	goto H
az:
	P = Fn2579(m, cs)
	a = m.M
	if P == 0 {
		goto I
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+20)))
	eE = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	cw = eE << 2
	if cw == 0 {
		aD = P
		goto p
	}
	eF = *(*int32)(unsafe.Add(a, uint32(cv+12)))
	base.MemoryCopy(m, P, eF, cw)
	aD = P
	goto p
j:
	fa = *(*int32)(unsafe.Add(a, uint32(b+20)))
	*(*int32)(unsafe.Add(a, uint32(fa+4))) = U
	goto G
a5:
	U = c4
	goto j
aB:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aK != 19646544 {
		goto a6
	}
	if aJ <= 1073741823 {
		goto a7
	}
	d = j
	goto e
a6:
	if aJ != 1 {
		goto t
	}
	if aK != 19611248 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
a9:
	eK = Fn1939(m, j, v+8, v, v+12)
	a = m.M
	if eK == 0 {
		goto ba
	}
	eL = *(*int32)(unsafe.Add(a, uint32(v)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+4)))
	if eM != 19646544 {
		goto t
	}
	eN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+4)))
	if eO == 19646544 {
		goto a9
	}
t:
	cD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cD != 0 {
		goto bb
	}
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn4467(m, eS, 16920410)
	a = m.M
	d = eR
	goto e
a7:
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
	d = j
	goto e
S:
	Fn2323(m, j)
	a = m.M
	d = cI
	goto e
a8:
	eQ = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if aK != eQ {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	aL = Fn6986(m, j, l1)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cB {
		d = aL
		goto e
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cC
	if cC == 0 {
		cI = aL
		goto S
	}
	d = aL
	goto e
ba:
	eP = Fn2002(m, j)
	a = m.M
	d = eP
	goto e
bb:
	cE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cE {
		cF = cD
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cE + 1
	eT = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cF = eT
bc:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	aM = Fn899(m, cF, v, 2, 0)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cG {
		d = aM
		goto e
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cH
	if cH != 0 {
		d = aM
		goto e
	}
	cI = aM
	goto S
K:
	aT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aT != 0 {
		goto bd
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b+20)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ+12)))
	*(*int32)(unsafe.Add(a, uint32(e0+F))) = d
	U = C + 1
	goto j
u:
	aS = aR
	goto L
aC:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	if cL < 1 {
		aR = cK
		goto u
	}
	aQ = aO + 16
	cM = cL
be:
	eU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if eU == Q {
		goto bf
	}
	cN = cM + -1
	if cN == 0 {
		aR = cK
		goto u
	}
	aQ = aQ + 4
	cM = cN
	goto be
bg:
	aR = base.B2i32(Q == 19638760)
	goto u
aE:
	cJ = *(*int32)(unsafe.Add(a, uint32(aP+128)))
	if cJ != 0 {
		aP = cJ
		goto aD
	}
	goto bg
bf:
	aS = 1
	goto L
bd:
	aU = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	if aH == aU {
		a0 = aT
		c3 = aH
		goto bh
	}
	cQ = b + 20
	R = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if R == 0 {
		goto bi
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(R+8)))
	e2 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	cS = e1
	aV = R
	cT = e2
bj:
	S = cT + aU
	if S <= cS {
		goto T
	}
	cU = 3
	if S < 9 {
		goto bk
	}
	cV = 6
bl:
	aW = S>>(uint(cU)%32) + S + cV
	if 536870911 < uint32(aW) {
		goto U
	}
	cW = 1
	if uint32(cW) < uint32(aW) {
		goto bm
	}
	aX = cW
bn:
	cX = aX << 2
	cY = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	if cY == aV+16 {
		goto bo
	}
	cZ = Fn2581(m, cY, cX)
	a = m.M
	if cZ != 0 {
		aY = cZ
		goto v
	}
U:
	e6 = Fn4493(m)
	a = m.M
	aZ = -1
V:
	if aZ < 0 {
		goto a0
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	a0 = e7
	c3 = aU
bh:
	e8 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+12)))
	*(*int32)(unsafe.Add(a, uint32(e9+F))) = d
	c4 = C + 1
	if a0 != 0 {
		aG = a0
		F = F + 4
		C = c4
		aH = c3
		goto aA
	}
	goto a5
bi:
	z = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ))) = z
	if z == 0 {
		e3 = Fn4493(m)
		a = m.M
		aZ = -1
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	*(*int32)(unsafe.Add(a, uint32(z+12))) = z + 16
	cR = 4
	*(*int32)(unsafe.Add(a, uint32(z+8))) = cR
	cS = cR
	aV = z
	cT = 0
	goto bj
T:
	aZ = 0
	goto V
bk:
	cV = cU
	goto bl
bm:
	aX = aW
	goto bn
v:
	c2 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	*(*int32)(unsafe.Add(a, uint32(c2+12))) = aY
	*(*int32)(unsafe.Add(a, uint32(c2+8))) = aX
	goto T
bo:
	T = Fn2579(m, cX)
	a = m.M
	if T == 0 {
		goto U
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	e4 = *(*int32)(unsafe.Add(a, uint32(c0+4)))
	c1 = e4 << 2
	if c1 == 0 {
		aY = T
		goto v
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c0+12)))
	base.MemoryCopy(m, T, e5, c1)
	aY = T
	goto v
a1:
	if 2147483646 < uint32(l0+1073741823) {
		goto bp
	}
	fb = 0
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	if W == fb {
		goto bq
	}
	fc = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12]))) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[13]))) = fd + -1
	Fn2386(m, W)
	a = m.M
	X = W
br:
	c6 = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(X+12))) = l0 ^ c6 - c6
	c7 = 8
	*(*int32)(unsafe.Add(a, uint32(X+c7))) = int32(uint32(l0)>>30)&2 | c7
	w = X
	goto k
bp:
	D = Fn2589(m, 20)
	a = m.M
	if D != 0 {
		goto bs
	}
	ff = Fn4493(m)
	a = m.M
	w = 0
	goto k
bq:
	G = Fn2589(m, 16)
	a = m.M
	if G == 0 {
		fe = Fn4493(m)
		a = m.M
		w = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 19610276
	c5 = *(*int32)(unsafe.Add(a, _consts[127]))
	if 1073741823 < c5 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = c5 + 1
bt:
	Fn2386(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G+8))) = 1
	X = G
	goto br
bs:
	c8 = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 19610276
	c9 = *(*int32)(unsafe.Add(a, _consts[127]))
	if 1073741823 < c9 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = c9 + 1
bu:
	Fn2386(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D+8))) = int32(uint32(l0)>>30)&2 | 16
	a1 = D + 12
	a2 = l0 ^ c8 - c8
bv:
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2 & 1073741823
	da = int32(uint32(a2) >> 30)
	if da != 0 {
		a1 = a1 + 4
		a2 = da
		goto bv
	}
	w = D
	goto k
a2:
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < db {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = db + 1
bw:
	dc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dc {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dc + 1
bx:
	fj = Fn1946(m, l1, w, b)
	a = m.M
	a4 = fj
	goto Q
a4:
	Fn4503(m, 16937485, 2799)
	a = m.M
	a4 = -1
	goto Q
}
func Fn6990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, b, e, l, f, g, E, F, G, H, I, J, K, h, d, n int32
	var o, p, q, i, r, L, s, N, t, u, O, j, v, w, x, P int32
	var Q, y, R, z, k, A, B, C, c int32
	D = m.G0
	b = D - 16
	m.G0 = b
	e = 19619644
	if l1 != e {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < l {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = l + 1
	c = e
a:
	m.G0 = b + 16
	return c
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g != 19646544 {
		goto e
	}
	if f <= 1073741823 {
		goto f
	}
	c = l1
	goto a
e:
	if f != 1 {
		goto b
	}
	if g != 19611248 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
h:
	E = Fn1938(m, l1, b+8, b, b+12, 0)
	a = m.M
	if E == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if G != 19646544 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if I == 19646544 {
		goto h
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if x != 0 {
		goto j
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn4467(m, Q, 16920410)
	a = m.M
	c = P
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	c = l1
	goto a
c:
	Fn2323(m, l1)
	a = m.M
	c = C
	goto a
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if g != O {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	j = Fn6986(m, l1, l2)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		c = j
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if w == 0 {
		C = j
		goto c
	}
	c = j
	goto a
i:
	if l1 == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&32 != 0 {
		goto l
	}
k:
	Fn4503(m, 16937485, 4552)
	a = m.M
	u = 0
m:
	c = u
	goto a
l:
	h = 0
	d = Fn2003(m, l1, h)
	a = m.M
	if d == h {
		t = h
		goto n
	}
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
	p = o + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	i = d + -8
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	r = d + -4
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q | L&3
	s = n + 3824
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	t = d
n:
	u = t
	goto m
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < y {
		z = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = R
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	k = Fn899(m, z, b, 2, 0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < A {
		c = k
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if B != 0 {
		c = k
		goto a
	}
	C = k
	goto c
}
func Fn7045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a0, v, w, H, o, x, c, a1, a2, ad, a3, a4, i, I, a5, a6 int32
	var J, ae, a7, a8, a9, K, af, L, ag, ba, j, bb, bc, ah, bd, be int32
	var k, N, bf, bg, O, ai, p, P, aj, ak, bh, d, Q, al, am, an int32
	var y, R, bi, q, bj, bk, ao, bl, bm, l, S, bn, bo, T, ap, bp int32
	var bq, aq, br, bs, n, U, bt, bu, V, ar, as, at, bv, bw, au, bx int32
	var by, e, av, r, aw, bz, bA, bB, bC, z, A, W, bD, bE, bF, ax int32
	var bG, ay, az, aA, bH, bI, bJ, aB, bK, bL, f, aC, s, aD, bM, bN int32
	var bO, bP, B, C, X, bQ, bR, bS, aE, bT, aF, aG, aH, bU, bV, bW int32
	var aI, bX, bY, g, aJ, t, aK, bZ, b0, b1, b2, D, E, Y, b3, b4 int32
	var b5, aL, b6, aM, aN, aO, b7, b8, b9, aP, ca, cb, h, aQ, u, aR int32
	var cc, cd, ce, cf, F, G, Z, cg, ch, ci, aS, cj, aT, aU, aV, ck int32
	var b, aW, aa, ab, cl, aX, aY, aZ, ac int32
	if !(1 <= l3) {
		return 0
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = l4 + 12
	w = l4 + 16
	H = l3
	o = a0
x:
	x = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	c = x & 255
	if x < 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(a1) < uint32(c) {
		goto z
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < a2-ad {
		i = ad
		goto d
	}
z:
	a3 = Fn3247(m, l4, 1, c)
	a = m.M
	if 0 <= a3 {
		goto A
	}
	ae = -1
B:
	if ae < 0 {
		goto C
	}
	aa = -1
	ab = 1
e:
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	aX = cl + ab
	*(*int32)(unsafe.Add(a, uint32(l2))) = aX
	aY = 0
	aZ = H + aa
	if aY < aZ {
		H = aZ
		o = aX
		goto x
	}
	ac = aY
f:
	return ac
y:
	if H != 1 {
		goto D
	}
	return -2
C:
	return -4
d:
	I = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch a5 + -1 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(I+i<<2))) = c
	J = i
g:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = J + 1
	ae = 0
	goto B
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	i = a4
	goto d
F:
	*(*uint16)(unsafe.Add(a, uint32(I+i<<1))) = uint16(c)
	J = i
	goto g
E:
	*(*uint8)(unsafe.Add(a, uint32(I+i))) = uint8(c)
	a6 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	J = a6
	goto g
D:
	if uint32((x+55)&255) < 253 {
		goto G
	}
	if 4294967238 < uint32(x) {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if 160 < uint32(a7) {
		goto b
	}
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+20)))
	K = a9 + c<<3
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af == 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(K+4))))
	if uint32(L) < uint32(ag) {
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(K+5))))
	if uint32(ba) < uint32(L) {
		goto b
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(af+(L-ag)<<1))))
	if j == 65534 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bb) < uint32(j) {
		goto H
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bc-ah {
		k = ah
		goto h
	}
H:
	bd = Fn3247(m, l4, 1, j)
	a = m.M
	if 0 <= bd {
		goto I
	}
	ai = -1
J:
	if !(0 <= ai) {
		return -4
	}
i:
	aa = -2
	ab = 2
	goto e
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	P = c << 3
	aj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[128])))
	if aj == 0 {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[129]))))
	if uint32(p) < uint32(ak) {
		goto c
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[130]))))
	if uint32(bh) < uint32(p) {
		goto c
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(aj+(p-ak)<<1))))
	if d == 65534 {
		goto c
	}
	Q = c*191 + p
	al = Q + -25849
	if 4966 <= uint32(al) {
		goto K
	}
	y = al
	R = 17826800
j:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(y)>>3)))))
	if int32(uint32(bi)>>(uint(y&7)%32))&1 == 0 {
		goto L
	}
	q = d | 131072
	bj = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bj) < uint32(q) {
		goto M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bk-ao {
		l = ao
		goto k
	}
M:
	bl = Fn3247(m, l4, 1, q)
	a = m.M
	if 0 <= bl {
		goto N
	}
	ap = -1
O:
	if 0 <= ap {
		goto i
	}
	return -4
h:
	N = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bf + -1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(N+k<<2))) = j
	O = k
l:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = O + 1
	ai = 0
	goto J
I:
	be = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	k = be
	goto h
Q:
	*(*uint16)(unsafe.Add(a, uint32(N+k<<1))) = uint16(j)
	O = k
	goto l
P:
	*(*uint8)(unsafe.Add(a, uint32(N+k))) = uint8(j)
	bg = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	O = bg
	goto l
c:
	as = 1
	at = c<<8 | p
	switch at + -34914 {
	case 0:
		goto R
	case 1:
		ac = as
		goto f
	case 2:
		goto S
	default:
	}
	switch at + -34979 {
	case 0:
		goto T
	default:
		ac = as
		goto f
	case 2:
		goto U
	}
K:
	am = Q + -37979
	if !(476 <= uint32(am)) {
		y = am
		R = 17827552
		goto j
	}
	an = Q + -47773
	if !(uint32(an) <= 995) {
		return -3
	}
	y = an
	R = 17827424
	goto j
L:
	bp = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bp) < uint32(d) {
		goto V
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bq-aq {
		n = aq
		goto m
	}
V:
	br = Fn3247(m, l4, 1, d)
	a = m.M
	if 0 <= br {
		goto W
	}
	ar = -1
X:
	if 0 <= ar {
		goto i
	}
	return -4
k:
	S = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bn + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(S+l<<2))) = q
	T = l
n:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = T + 1
	ap = 0
	goto O
N:
	bm = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	l = bm
	goto k
Z:
	*(*uint16)(unsafe.Add(a, uint32(S+l<<1))) = uint16(q)
	T = l
	goto n
Y:
	*(*uint8)(unsafe.Add(a, uint32(S+l))) = uint8(q)
	bo = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	T = bo
	goto n
m:
	U = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bt + -1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(U+n<<2))) = d
	V = n
o:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = V + 1
	ar = 0
	goto X
W:
	bs = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	n = bs
	goto m
ab:
	*(*uint16)(unsafe.Add(a, uint32(U+n<<1))) = uint16(d)
	V = n
	goto o
aa:
	*(*uint8)(unsafe.Add(a, uint32(U+n))) = uint8(d)
	bu = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	V = bu
	goto o
a:
	aW = 2
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = b + aW
	aa = -2
	ab = aW
	goto e
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(b8) < 780 {
		goto ac
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	aP = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 1 < b9-aP {
		h = aP
		goto p
	}
ac:
	ca = Fn3247(m, l4, 2, 780)
	a = m.M
	if 0 <= ca {
		goto ad
	}
	return -4
T:
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bV) < 772 {
		goto ae
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 1 < bW-aI {
		g = aI
		goto q
	}
ae:
	bX = Fn3247(m, l4, 2, 772)
	a = m.M
	if 0 <= bX {
		goto af
	}
	return -4
S:
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bI) < 780 {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	aB = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 1 < bJ-aB {
		f = aB
		goto r
	}
ag:
	bK = Fn3247(m, l4, 2, 780)
	a = m.M
	if 0 <= bK {
		goto ah
	}
	return -4
R:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bv) < 772 {
		goto ai
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	au = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 1 < bw-au {
		e = au
		goto s
	}
ai:
	bx = Fn3247(m, l4, 2, 772)
	a = m.M
	if 0 <= bx {
		goto aj
	}
	return -4
s:
	av = l4 + 4
	r = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = l4 + 8
	bz = *(*int32)(unsafe.Add(a, uint32(aw)))
	switch bz + -1 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(r+e<<2))) = 202
	z = e
	A = r
am:
	W = z + 1
	bD = *(*int32)(unsafe.Add(a, uint32(aw)))
	switch bD + -1 {
	case 0:
		goto an
	case 1:
		ay = z
		az = A
		aA = W
		goto t
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(A+W<<2))) = 772
	b = z
	goto a
aj:
	by = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = by
	goto s
t:
	bH = 772
	*(*uint16)(unsafe.Add(a, uint32(az+aA<<1))) = uint16(bH)
	b = ay
	goto a
al:
	ax = 1
	bG = 202
	*(*uint16)(unsafe.Add(a, uint32(r+e<<(uint(ax)%32)))) = uint16(bG)
	ay = e
	az = r
	aA = e + ax
	goto t
ak:
	bA = 202
	*(*uint8)(unsafe.Add(a, uint32(r+e))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	z = bB
	A = bC
	goto am
an:
	bE = 4
	*(*uint8)(unsafe.Add(a, uint32(A+W))) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	b = bF
	goto a
r:
	aC = l4 + 4
	s = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = l4 + 8
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	switch bM + -1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(s+f<<2))) = 202
	B = f
	C = s
aq:
	X = B + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	switch bQ + -1 {
	case 0:
		goto ar
	case 1:
		aF = B
		aG = C
		aH = X
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(C+X<<2))) = 780
	b = B
	goto a
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	f = bL
	goto r
u:
	bU = 780
	*(*uint16)(unsafe.Add(a, uint32(aG+aH<<1))) = uint16(bU)
	b = aF
	goto a
ap:
	aE = 1
	bT = 202
	*(*uint16)(unsafe.Add(a, uint32(s+f<<(uint(aE)%32)))) = uint16(bT)
	aF = f
	aG = s
	aH = f + aE
	goto u
ao:
	bN = 202
	*(*uint8)(unsafe.Add(a, uint32(s+f))) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	bP = *(*int32)(unsafe.Add(a, uint32(aC)))
	B = bO
	C = bP
	goto aq
ar:
	bR = 12
	*(*uint8)(unsafe.Add(a, uint32(C+X))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	b = bS
	goto a
q:
	aJ = l4 + 4
	t = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = l4 + 8
	bZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	switch bZ + -1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(t+g<<2))) = 234
	D = g
	E = t
au:
	Y = D + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	switch b3 + -1 {
	case 0:
		goto av
	case 1:
		aM = D
		aN = E
		aO = Y
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(E+Y<<2))) = 772
	b = D
	goto a
af:
	bY = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = bY
	goto q
v:
	b7 = 772
	*(*uint16)(unsafe.Add(a, uint32(aN+aO<<1))) = uint16(b7)
	b = aM
	goto a
at:
	aL = 1
	b6 = 234
	*(*uint16)(unsafe.Add(a, uint32(t+g<<(uint(aL)%32)))) = uint16(b6)
	aM = g
	aN = t
	aO = g + aL
	goto v
as:
	b0 = 234
	*(*uint8)(unsafe.Add(a, uint32(t+g))) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	D = b1
	E = b2
	goto au
av:
	b4 = 4
	*(*uint8)(unsafe.Add(a, uint32(E+Y))) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	b = b5
	goto a
p:
	aQ = l4 + 4
	u = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = l4 + 8
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	switch cc + -1 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(u+h<<2))) = 234
	F = h
	G = u
ay:
	Z = F + 1
	cg = *(*int32)(unsafe.Add(a, uint32(aR)))
	switch cg + -1 {
	case 0:
		goto az
	case 1:
		aT = F
		aU = G
		aV = Z
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(G+Z<<2))) = 780
	b = F
	goto a
ad:
	cb = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	h = cb
	goto p
w:
	ck = 780
	*(*uint16)(unsafe.Add(a, uint32(aU+aV<<1))) = uint16(ck)
	b = aT
	goto a
ax:
	aS = 1
	cj = 234
	*(*uint16)(unsafe.Add(a, uint32(u+h<<(uint(aS)%32)))) = uint16(cj)
	aT = h
	aU = u
	aV = h + aS
	goto w
aw:
	cd = 234
	*(*uint8)(unsafe.Add(a, uint32(u+h))) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)))
	F = ce
	G = cf
	goto ay
az:
	ch = 12
	*(*uint8)(unsafe.Add(a, uint32(G+Z))) = uint8(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	b = ci
	goto a
}
func Fn7102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bz, aE, y, aF, Q, R, b, bA, bB, aG, bC, bD, g, S, bE, bF int32
	var T, aH, z, bG, bH, aI, bI, bJ, h, U, bK, bL, V, aJ, bM, bN int32
	var aK, bO, bP, i, W, bQ, bR, X, aL, A, bS, bT, aM, bU, bV, j int32
	var Y, bW, bX, Z, aN, B, bY, bZ, aO, b0, b1, k, aa, b2, b3, ab int32
	var aP, C, b4, b5, aQ, b6, b7, l, ac, b8, b9, ad, aR, D, aS, aT int32
	var aU, ae, ca, af, aV, e, P, cb, E, F, ag, c, aW, ah, aX, cc int32
	var n, cd, ce, aY, cf, cg, o, ai, ch, ci, aj, aZ, a0, ak, a1, cj int32
	var p, ck, cl, a2, cm, cn, q, al, co, cp, am, a3, a4, an, a5, cq int32
	var a6, G, cr, cs, a7, ct, cu, r, ao, cv, cw, ap, a8, a9, aq, ba int32
	var cx, H, I, ar, as, cy, cz, bb, cA, cB, s, bc, J, cC, cD, cE int32
	var K, L, at, cF, cG, au, bd, be, av, bf, bg, bh, bi, bj, f, cH int32
	var N, cI, cJ, bk, cK, cL, t, aw, cM, cN, ax, bl, u, bm, bn, cO int32
	var v, cP, cQ, bo, cR, cS, w, ay, cT, cU, az, bp, bq, br, cV, bs int32
	var bt, O, cW, cX, bu, cY, cZ, x, aA, c0, c1, aB, bv, aC, aD, c2 int32
	var bw, bx, by, d int32
	if !(1 <= l3) {
		return 0
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	aE = l1 + 4
	y = l4 + 20
	aF = l4 + 8
	Q = l3
	R = bz
M:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if 91 < uint32(b) {
		goto N
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bA) < uint32(b) {
		goto O
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bB-aG {
		g = aG
		goto j
	}
O:
	bC = Fn3247(m, l4, 1, b)
	a = m.M
	if 0 <= bC {
		goto P
	}
	aH = -1
Q:
	if aH < 0 {
		goto a
	}
d:
	aC = -1
	aD = 1
k:
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	bw = c2 + aD
	*(*int32)(unsafe.Add(a, uint32(l2))) = bw
	bx = 0
	by = Q + aC
	if bx < by {
		Q = by
		R = bw
		goto M
	}
	d = bx
b:
	return d
c:
	aC = -2
	aD = 2
	goto k
a:
	d = -4
	goto b
N:
	if b != 92 {
		goto R
	}
	z = 165
	bG = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bG) < uint32(z) {
		goto S
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bH-aI {
		h = aI
		goto l
	}
S:
	bI = Fn3247(m, l4, 1, z)
	a = m.M
	if 0 <= bI {
		goto T
	}
	aJ = -1
U:
	if 0 <= aJ {
		goto d
	}
	goto a
j:
	S = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bE + -1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(S+g<<2))) = b
	T = g
m:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = T + 1
	aH = 0
	goto Q
P:
	bD = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = bD
	goto j
W:
	*(*uint16)(unsafe.Add(a, uint32(S+g<<1))) = uint16(b)
	T = g
	goto m
V:
	*(*uint8)(unsafe.Add(a, uint32(S+g))) = uint8(b)
	bF = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	T = bF
	goto m
R:
	if 125 < uint32(b) {
		goto X
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bM) < uint32(b) {
		goto Y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bN-aK {
		i = aK
		goto n
	}
Y:
	bO = Fn3247(m, l4, 1, b)
	a = m.M
	if 0 <= bO {
		goto Z
	}
	aL = -1
aa:
	if 0 <= aL {
		goto d
	}
	goto a
l:
	U = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bK + -1 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(U+h<<2))) = z
	V = h
o:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = V + 1
	aJ = 0
	goto U
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	h = bJ
	goto l
ac:
	*(*uint16)(unsafe.Add(a, uint32(U+h<<1))) = uint16(z)
	V = h
	goto o
ab:
	*(*uint8)(unsafe.Add(a, uint32(U+h))) = uint8(z)
	bL = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	V = bL
	goto o
X:
	switch b + -126 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	if 62 < uint32((b+95)&255) {
		goto af
	}
	C = b + 65216
	b4 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(b4) < uint32(C) {
		goto ag
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < b5-aQ {
		l = aQ
		goto p
	}
ag:
	b6 = Fn3247(m, l4, 1, C)
	a = m.M
	if 0 <= b6 {
		goto ah
	}
	aR = -1
ai:
	if 0 <= aR {
		goto d
	}
	goto a
n:
	W = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bQ + -1 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(W+i<<2))) = b
	X = i
q:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = X + 1
	aL = 0
	goto aa
Z:
	bP = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	i = bP
	goto n
ak:
	*(*uint16)(unsafe.Add(a, uint32(W+i<<1))) = uint16(b)
	X = i
	goto q
aj:
	*(*uint8)(unsafe.Add(a, uint32(W+i))) = uint8(b)
	bR = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	X = bR
	goto q
ae:
	B = 127
	bY = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bY) < uint32(B) {
		goto al
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aO = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bZ-aO {
		k = aO
		goto r
	}
al:
	b0 = Fn3247(m, l4, 1, B)
	a = m.M
	if 0 <= b0 {
		goto am
	}
	aP = -1
an:
	if 0 <= aP {
		goto d
	}
	goto a
ad:
	A = 8254
	bS = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bS) < uint32(A) {
		goto ao
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bT-aM {
		j = aM
		goto s
	}
ao:
	bU = Fn3247(m, l4, 1, A)
	a = m.M
	if 0 <= bU {
		goto ap
	}
	aN = -1
aq:
	if 0 <= aN {
		goto d
	}
	goto a
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bW + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(Y+j<<2))) = A
	Z = j
t:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = Z + 1
	aN = 0
	goto aq
ap:
	bV = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	j = bV
	goto s
as:
	*(*uint16)(unsafe.Add(a, uint32(Y+j<<1))) = uint16(A)
	Z = j
	goto t
ar:
	*(*uint8)(unsafe.Add(a, uint32(Y+j))) = uint8(A)
	bX = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	Z = bX
	goto t
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch b2 + -1 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aa+k<<2))) = B
	ab = k
u:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ab + 1
	aP = 0
	goto an
am:
	b1 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	k = b1
	goto r
au:
	*(*uint16)(unsafe.Add(a, uint32(aa+k<<1))) = uint16(B)
	ab = k
	goto u
at:
	*(*uint8)(unsafe.Add(a, uint32(aa+k))) = uint8(B)
	b3 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ab = b3
	goto u
af:
	if uint32((b+127)&255) < 31 {
		goto v
	}
	if uint32((b+32)&255) <= 28 {
		goto v
	}
	return 1
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch b8 + -1 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ac+l<<2))) = C
	ad = l
w:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ad + 1
	aR = 0
	goto ai
ah:
	b7 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	l = b7
	goto p
aw:
	*(*uint16)(unsafe.Add(a, uint32(ac+l<<1))) = uint16(C)
	ad = l
	goto w
av:
	*(*uint8)(unsafe.Add(a, uint32(ac+l))) = uint8(C)
	b9 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ad = b9
	goto w
v:
	if Q == 1 {
		return -2
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(R+1))))
	if !(64 <= uint32(D)) {
		return 1
	}
	if !(3 <= uint32(D+-253)) {
		return 1
	}
	if D == 127 {
		return 1
	}
	if uint32(b) < 224 {
		goto ax
	}
	aS = 63
ay:
	aT = (aS + b) << 1
	if base.I32_extend8_s(D) < 0 {
		goto az
	}
	aU = -64
aA:
	ae = aU + D
	ca = base.B2i32(93 < uint32(ae&255))
	af = aT | ca
	if 93 < uint32(ae&255) {
		goto aB
	}
	aV = 33
aC:
	e = aV + ae
	if 93 < uint32(aT&254) {
		goto aD
	}
	P = af + 33
	cb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cb != 2000 {
		goto x
	}
	E = 2
	F = e & 255
	if F != 33 {
		goto aE
	}
	if P&255 == 46 {
		d = E
		goto b
	}
aE:
	if F != 126 {
		goto aF
	}
	if P&255 == 47 {
		d = E
		goto b
	}
aF:
	ag = P & 255
	if ag != 79 {
		goto aG
	}
	if base.B2i32(F == 84)|base.B2i32(F == 126) != 0 {
		d = E
		goto b
	}
aG:
	if F != 39 {
		goto aH
	}
	if ag == 116 {
		d = E
		goto b
	}
aH:
	if ag != 126 {
		goto x
	}
	if uint32((e+-122)&255) < 5 {
		d = E
		goto b
	}
x:
	c = P & 255 << 3
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	if aW == 0 {
		goto e
	}
	ah = e & 255
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))))
	if uint32(ah) < uint32(aX) {
		goto e
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))))
	if uint32(cc) < uint32(ah) {
		goto e
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(aW+(ah-aX)<<1))))
	if n == 65534 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cd) < uint32(n) {
		goto aI
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < ce-aY {
		o = aY
		goto y
	}
aI:
	cf = Fn3247(m, l4, 1, n)
	a = m.M
	if 0 <= cf {
		goto aJ
	}
	aZ = -1
aK:
	if aZ < 0 {
		goto a
	}
	goto c
ax:
	aS = 127
	goto ay
az:
	aU = -65
	goto aA
aB:
	aV = -61
	goto aC
aD:
	be = -55
	av = af & 255
	if av == 95 {
		goto aL
	}
	bf = -61
aM:
	if 98 < uint32(av) {
		goto aN
	}
	bg = bf
aO:
	if 102 < uint32(av) {
		goto aP
	}
	bh = bg
aQ:
	bi = 255
	bj = (af + bh) & bi
	f = e & bi
	if f != 59 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if cH != 2000 {
		goto i
	}
	if bj != 125 {
		goto i
	}
	N = 39709
	cI = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cI) < uint32(N) {
		goto aR
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bk = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cJ-bk {
		t = bk
		goto z
	}
aR:
	cK = Fn3247(m, l4, 1, N)
	a = m.M
	if 0 <= cK {
		goto aS
	}
	bl = -1
aT:
	if 0 <= bl {
		goto c
	}
	goto a
e:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	if a0 == 0 {
		goto f
	}
	ak = e & 255
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))))
	if uint32(ak) < uint32(a1) {
		goto f
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[136]))))
	if uint32(cj) < uint32(ak) {
		goto f
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(a0+(ak-a1)<<1))))
	if p == 65534 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ck) < uint32(p) {
		goto aU
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cl-a2 {
		q = a2
		goto A
	}
aU:
	cm = Fn3247(m, l4, 1, p)
	a = m.M
	if 0 <= cm {
		goto aV
	}
	a3 = -1
aW:
	if 0 <= a3 {
		goto c
	}
	goto a
y:
	ai = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch ch + -1 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ai+o<<2))) = n
	aj = o
B:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aj + 1
	aZ = 0
	goto aK
aJ:
	cg = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	o = cg
	goto y
aY:
	*(*uint16)(unsafe.Add(a, uint32(ai+o<<1))) = uint16(n)
	aj = o
	goto B
aX:
	*(*uint8)(unsafe.Add(a, uint32(ai+o))) = uint8(n)
	ci = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aj = ci
	goto B
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	if a4 == 0 {
		goto g
	}
	an = e & 255
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[138]))))
	if uint32(an) < uint32(a5) {
		goto g
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))))
	if uint32(cq) < uint32(an) {
		goto g
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a4+(an-a5)<<1))))
	if a6 == 65534 {
		goto g
	}
	G = a6 | 131072
	cr = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cr) < uint32(G) {
		goto aZ
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cs-a7 {
		r = a7
		goto C
	}
aZ:
	ct = Fn3247(m, l4, 1, G)
	a = m.M
	if 0 <= ct {
		goto a0
	}
	a8 = -1
a1:
	if 0 <= a8 {
		goto c
	}
	goto a
A:
	al = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	co = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch co + -1 {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(al+q<<2))) = p
	am = q
D:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = am + 1
	a3 = 0
	goto aW
aV:
	cn = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	q = cn
	goto A
a3:
	*(*uint16)(unsafe.Add(a, uint32(al+q<<1))) = uint16(p)
	am = q
	goto D
a2:
	*(*uint8)(unsafe.Add(a, uint32(al+q))) = uint8(p)
	cp = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	am = cp
	goto D
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	if a9 != 0 {
		goto a4
	}
	return 1
C:
	ao = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cv = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cv + -1 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ao+r<<2))) = G
	ap = r
E:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ap + 1
	a8 = 0
	goto a1
a0:
	cu = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	r = cu
	goto C
a6:
	*(*uint16)(unsafe.Add(a, uint32(ao+r<<1))) = uint16(G)
	ap = r
	goto E
a5:
	*(*uint8)(unsafe.Add(a, uint32(ao+r))) = uint8(G)
	cw = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ap = cw
	goto E
a4:
	aq = e & 255
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))))
	if !(uint32(ba) <= uint32(aq)) {
		return 1
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[142]))))
	if !(uint32(aq) <= uint32(cx)) {
		return 1
	}
	H = *(*int32)(unsafe.Add(a, uint32(a9+(aq-ba)<<2)))
	if H == 65534 {
		d = 1
		goto b
	}
	I = int32(uint32(H) >> 16)
	ar = H & 65535
	if uint32(ar) < uint32(I) {
		goto a7
	}
	as = ar
a8:
	cy = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cy) < uint32(as) {
		goto a9
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1 < cz-bb {
		s = bb
		goto ba
	}
a9:
	cA = Fn3247(m, l4, 2, as)
	a = m.M
	if cA < 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	s = cB
ba:
	bc = l4 + 4
	J = *(*int32)(unsafe.Add(a, uint32(bc)))
	cC = *(*int32)(unsafe.Add(a, uint32(aF)))
	switch cC + -1 {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(J+s<<2))) = I
	K = s
	L = J
F:
	at = K + 1
	cF = *(*int32)(unsafe.Add(a, uint32(aF)))
	switch cF + -1 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(L+at<<2))) = ar
	au = K
G:
	bd = 2
	*(*int32)(unsafe.Add(a, uint32(y))) = au + bd
	aC = -2
	aD = bd
	goto k
a7:
	as = I
	goto a8
bc:
	*(*uint16)(unsafe.Add(a, uint32(J+s<<1))) = uint16(I)
	K = s
	L = J
	goto F
bb:
	*(*uint8)(unsafe.Add(a, uint32(J+s))) = uint8(I)
	cD = *(*int32)(unsafe.Add(a, uint32(y)))
	cE = *(*int32)(unsafe.Add(a, uint32(bc)))
	K = cD
	L = cE
	goto F
be:
	*(*uint16)(unsafe.Add(a, uint32(L+at<<1))) = uint16(H)
	au = K
	goto G
bd:
	*(*uint8)(unsafe.Add(a, uint32(L+at))) = uint8(H)
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	au = cG
	goto G
aL:
	bf = be
	goto aM
aN:
	bg = be
	goto aO
aP:
	bh = 7
	goto aQ
i:
	u = bj << 3
	bm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[143])))
	if bm == 0 {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[144]))))
	if uint32(f) < uint32(bn) {
		goto h
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[145]))))
	if uint32(cO) < uint32(f) {
		goto h
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(bm+(f-bn)<<1))))
	if v == 65534 {
		goto h
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cP) < uint32(v) {
		goto bf
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bo = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cQ-bo {
		w = bo
		goto H
	}
bf:
	cR = Fn3247(m, l4, 1, v)
	a = m.M
	if 0 <= cR {
		goto bg
	}
	bp = -1
bh:
	if 0 <= bp {
		goto c
	}
	goto a
z:
	aw = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cM + -1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aw+t<<2))) = N
	ax = t
I:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = ax + 1
	bl = 0
	goto aT
aS:
	cL = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	t = cL
	goto z
bj:
	*(*uint16)(unsafe.Add(a, uint32(aw+t<<1))) = uint16(N)
	ax = t
	goto I
bi:
	*(*uint8)(unsafe.Add(a, uint32(aw+t))) = uint8(N)
	cN = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	ax = cN
	goto I
h:
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146])))
	if bq != 0 {
		goto bk
	}
	return 1
H:
	ay = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	cT = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch cT + -1 {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ay+w<<2))) = v
	az = w
J:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = az + 1
	bp = 0
	goto bh
bg:
	cS = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	w = cS
	goto H
bm:
	*(*uint16)(unsafe.Add(a, uint32(ay+w<<1))) = uint16(v)
	az = w
	goto J
bl:
	*(*uint8)(unsafe.Add(a, uint32(ay+w))) = uint8(v)
	cU = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	az = cU
	goto J
bk:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[147]))))
	if !(uint32(br) <= uint32(f)) {
		return 1
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[148]))))
	if uint32(cV) < uint32(f) {
		d = 1
		goto b
	}
	bs = 1
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bq+(f-br)<<(uint(bs)%32)))))
	if bt == 65534 {
		d = bs
		goto b
	}
	O = bt | 131072
	cW = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(cW) < uint32(O) {
		goto bn
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	bu = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < cX-bu {
		x = bu
		goto K
	}
bn:
	cY = Fn3247(m, l4, 1, O)
	a = m.M
	if 0 <= cY {
		goto bo
	}
	bv = -1
bp:
	if 0 <= bv {
		goto c
	}
	goto a
K:
	aA = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	c0 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch c0 + -1 {
	case 0:
		goto bq
	case 1:
		goto br
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aA+x<<2))) = O
	aB = x
L:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = aB + 1
	bv = 0
	goto bp
bo:
	cZ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	x = cZ
	goto K
br:
	*(*uint16)(unsafe.Add(a, uint32(aA+x<<1))) = uint16(O)
	aB = x
	goto L
bq:
	*(*uint8)(unsafe.Add(a, uint32(aA+x))) = uint8(O)
	c1 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	aB = c1
	goto L
}
func Fn7365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b0, h, D, b1, V, ay, W, az, j, aA, o, v, aB, X, aC, E int32
	var Y, Z, aD, b2, aE, aa, aF, ab, aG, b3, aH, aI, aJ, ac, w, c int32
	var d, x, e, b4, b5, F, aK, b6, G, b7, ad, b8, aL, aM, ae, aN int32
	var aO, b9, af, ca, aP, cb, cc, cd, ce, ag, p, q, ah, cf, r, ai int32
	var cg, ch, ci, cj, aQ, aR, s, ck, aS, cl, aT, aj, aU, aV, cm, k int32
	var cn, y, aW, aX, aY, f, co, aZ, ak, a0, cp, cq, a1, cr, cs, ct int32
	var cu, cv, a2, a3, a4, a5, al, a6, cw, a7, cx, cy, am, an, a8, cz int32
	var cA, cB, cC, a9, H, cD, ba, bb, ao, bc, ap, cE, I, J, cF, cG int32
	var bd, be, l, bf, bg, bh, bi, bj, aq, bk, cH, bl, cI, K, bm, bn int32
	var cJ, ar, cK, bo, cL, cM, cN, cO, bp, L, bq, br, bs, bt, N, bu int32
	var bv, bw, cP, cQ, bx, by, O, bz, bA, bB, cR, P, Q, cS, cT, z int32
	var cU, bC, R, bD, bE, as, at, A, cV, cW, bF, t, bG, S, bH, bI int32
	var cX, au, cY, av, cZ, B, bJ, bK, c0, bL, c1, g, bM, c2, c3, c4 int32
	var c5, i, bN, bO, bP, bQ, c6, c7, c8, C, aw, bR, bS, u, bT, bU int32
	var T, bV, U, c9, bW, bX, b int32
	var bY, da, n, ax, bZ int64
	_, _, _, _, _ = ce, cl, cC, cO, cU
	b0 = m.G0
	h = b0 - 64
	m.G0 = h
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto B
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ay = l1 + 16
	W = b1 + D
C:
	az = -1
	j = 0
	aA = 1
	o = Fn4625(m, ay, D, l2, j, 19889180, aA, aA, j, j, h+32)
	a = m.M
	if o == j {
		b = az
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = W + -1
	if aB == 0 {
		aI = v
		aJ = j
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if X == 0 {
		E = 19619644
		Y = aB
		goto D
	}
	aC = W + -2
	if aC == 0 {
		goto E
	}
	E = X
	Y = aC
D:
	Z = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if Z != 0 {
		goto F
	}
	aa = 19619644
	aF = Y
G:
	ab = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if ab != 0 {
		goto H
	}
	aG = 19619644
I:
	b3 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aH = Fn2345(m, b3)
	a = m.M
	if aH < 0 {
		b = az
		goto a
	}
	w = E
	c = v
	d = aa
	x = aH
	e = aG
d:
	b4 = Fn7335(m, l0, w)
	a = m.M
	if b4 == 0 {
		goto J
	}
	b = -1
a:
	m.G0 = h + 64
	return b
n:
	ac = 19619644
	w = ac
	c = aI
	d = ac
	x = aJ
	e = ac
	goto d
E:
	aE = 19619644
	w = X
	c = v
	d = aE
	x = j
	e = aE
	goto d
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	aI = b2
	aJ = 0
	goto n
B:
	V = l1 + 16
	if V == 0 {
		goto L
	}
	if D == 1 {
		goto K
	}
L:
	ay = V
	W = D
	goto C
F:
	aD = Y + -1
	if aD != 0 {
		aa = Z
		aF = aD
		goto G
	}
	w = E
	c = v
	d = Z
	x = j
	e = 19619644
	goto d
H:
	if uint32(aF) < 2 {
		w = E
		c = v
		d = aa
		x = j
		e = ab
		goto d
	}
	aG = ab
	goto I
J:
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+56))) = uint8(b5)
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aK = 19886096
	b6 = m.G0
	G = b6 - 16
	m.G0 = G
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(F+85))))
	if b7&2 == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F+448)))
	if ad == 0 {
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ad+44)))
	if b8 == aK {
		ag = ad
		goto p
	}
M:
	aL = *(*int32)(unsafe.Add(a, uint32(F+172)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	if aM < 2 {
		goto o
	}
	ae = aL + 20
	aN = aM + -1
N:
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aO+85))))
	if b9&2 == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(aO+448)))
	if af == 0 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(af+44)))
	if ca == aK {
		ag = af
		goto p
	}
q:
	aP = aN + -1
	if aP != 0 {
		ae = ae + 4
		aN = aP
		goto N
	}
o:
	cb = *(*int32)(unsafe.Add(a, uint32(F+12)))
	*(*int32)(unsafe.Add(a, uint32(G))) = cb
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[7]))
	ce = Fn4454(m, cd, 16899538, G)
	a = m.M
	ag = cc
p:
	m.G0 = G + 16
	p = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q == 19601172 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p+32)))
	cf = m.G0
	r = cf - 16
	m.G0 = r
	ai = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if ai == 19634640 {
		goto f
	}
	if ai == 19635216 {
		goto f
	}
	cg = Fn2866(m, ai, 19634640)
	a = m.M
	if cg != 0 {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ci = Fn2866(m, ch, 19635216)
	a = m.M
	if ci != 0 {
		goto f
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	k = -1
b:
	m.G0 = r + 16
	if k != 0 {
		an = k
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(p+64)))
	y = Fn903(m, cn, c)
	a = m.M
	if y != 0 {
		goto O
	}
	b = -1
	goto a
e:
	if e != 19619644 {
		goto P
	}
	a9 = l0 + 76
	H = *(*int32)(unsafe.Add(a, uint32(a9)))
	cD = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+136)))
	if bb != 0 {
		bc = bb
		goto Q
	}
	ao = Fn4287(m)
	a = m.M
	if ao == 0 {
		be = cD
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(ba+136))) = ao
	bc = ao
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	cE = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[149])))
	if J == cE {
		goto R
	}
	cF = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[149]))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[150]))) = cG + -1
	Fn2386(m, J)
	a = m.M
	l = J
S:
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(l+16))) = bY
	*(*int64)(unsafe.Add(a, uint32(l+8))) = bY
	bf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bf {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bf + 1
T:
	bg = *(*int32)(unsafe.Add(a, _consts[11]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+3836)))
	bi = bh + 4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aq = l + -8
	*(*int32)(unsafe.Add(a, uint32(bj))) = aq
	bk = l + -4
	cH = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj | cH&3
	*(*int32)(unsafe.Add(a, uint32(l+12))) = ap
	bl = bg + 3824
	cI = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cI + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bh
	*(*int32)(unsafe.Add(a, uint32(bi))) = aq
	K = l
U:
	*(*int32)(unsafe.Add(a, uint32(a9))) = K
	if H == 0 {
		ar = K
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		ar = K
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto V
	}
	Fn2323(m, H)
	a = m.M
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	ar = cJ
t:
	if ar != 0 {
		goto c
	}
	b = -1
	goto a
r:
	switch an + 1 {
	case 0:
		b = an
		goto a
	case 1:
		goto W
	default:
		goto e
	}
f:
	cj = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cj != 19646544 {
		goto X
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if aQ != -1 {
		aV = aQ
		goto u
	}
X:
	aR = Fn2347(m, q)
	a = m.M
	if aR != -1 {
		aV = aR
		goto u
	}
	s = Fn4477(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aS = *(*int32)(unsafe.Add(a, _consts[7]))
	if ck == aS {
		goto Y
	}
	Fn4456(m, s)
	a = m.M
	k = -1
	goto b
u:
	cm = Fn2663(m, ah, q, aV, r+12)
	a = m.M
	k = cm
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	cl = Fn4454(m, aS, 17017394, r)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		k = -1
		goto b
	}
	aj = -1
	aU = aT + aj
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		k = aj
		goto b
	}
	Fn2323(m, s)
	a = m.M
	k = aj
	goto b
O:
	aW = Fn2345(m, y)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto v
	}
	Fn2323(m, y)
	a = m.M
v:
	if aW < 1 {
		an = aW
		goto r
	}
	f = *(*int32)(unsafe.Add(a, uint32(p+32)))
	co = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if 99 < co {
		goto e
	}
	aZ = 4
	ak = *(*int32)(unsafe.Add(a, uint32(c+aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f+aZ)))
	if a0 == 19634640 {
		goto Z
	}
	cp = Fn2866(m, a0, 19634640)
	a = m.M
	if cp == 0 {
		goto aa
	}
Z:
	cq = Fn2691(m, f, ak)
	a = m.M
	am = cq
w:
	if am == 0 {
		goto e
	}
	b = -1
	goto a
aa:
	a1 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a1 == 19635216 {
		goto ab
	}
	cr = Fn2866(m, a1, 19635216)
	a = m.M
	if cr == 0 {
		goto x
	}
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if cs != 1 {
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ct != 19635216 {
		goto h
	}
	cu = Fn4594(m, f)
	a = m.M
	if cu != 0 {
		goto h
	}
	cv = Fn4594(m, ak)
	a = m.M
	if cv == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[11]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+3836)))
	a4 = a3 + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	al = f + -8
	*(*int32)(unsafe.Add(a, uint32(a5))) = al
	a6 = f + -4
	cw = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 | cw&3
	a7 = a2 + 3824
	cx = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cx + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = a3
	*(*int32)(unsafe.Add(a, uint32(a4))) = al
h:
	cy = Fn2691(m, f, ak)
	a = m.M
	am = cy
	goto w
x:
	Fn4503(m, 16937459, 3121)
	a = m.M
	am = -1
	goto w
W:
	a8 = l0 + 58
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cA = cz & 247
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	cB = *(*int32)(unsafe.Add(a, _consts[7]))
	cC = Fn4454(m, cB, 16959675, h+16)
	a = m.M
	b = -1
	goto a
c:
	bt = l0 + 64
	N = *(*int32)(unsafe.Add(a, uint32(bt)))
	if N == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto i
	}
	Fn2323(m, N)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 0
	bw = l0 + 58
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	cQ = cP&243 | 8
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(cQ)
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
ac:
	by = l0 + 68
	O = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = c
	if O == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto j
	}
	Fn2323(m, O)
	a = m.M
j:
	if d != 19619644 {
		goto ad
	}
	bB = p + 72
	da = *(*int64)(unsafe.Add(a, uint32(bB)))
	n = da + 1
	*(*int64)(unsafe.Add(a, uint32(bB))) = n
	if 1024 < uint64(n) {
		goto ae
	}
	A = base.I32_wrap_i64(n)<<4 + 19674560
g:
	t = A
k:
	bG = l0 + 72
	S = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = t
	if S == 0 {
		au = t
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		au = t
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bI
	if bI != 0 {
		goto af
	}
	Fn2323(m, S)
	a = m.M
af:
	cX = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	au = cX
y:
	if au != 0 {
		goto ag
	}
	b = -1
	goto a
P:
	cK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if cK == 19655200 {
		goto ah
	}
	bo = l0 + 58
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	cM = cL & 247
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	cN = *(*int32)(unsafe.Add(a, _consts[7]))
	cO = Fn4454(m, cN, 16954647, h)
	a = m.M
	b = -1
	goto a
s:
	K = be
	goto U
R:
	bd = Fn4588(m, 19655200)
	a = m.M
	if bd != 0 {
		l = bd
		goto S
	}
	be = 0
	goto s
ah:
	bp = l0 + 76
	L = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bq + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(bp))) = e
	if L == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto c
	}
	Fn2323(m, L)
	a = m.M
	goto c
ad:
	cV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if cV == 19646544 {
		goto aj
	}
	cW = Fn2333(m, d)
	a = m.M
	t = cW
	goto k
ae:
	if 1073741823 < uint64(n) {
		goto ak
	}
	cR = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	if Q == cR {
		goto al
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12]))) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13]))) = cT + -1
	Fn2386(m, Q)
	a = m.M
	R = Q
am:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = base.I32_wrap_i64(n)
	bD = 8
	*(*int32)(unsafe.Add(a, uint32(R+bD))) = bD
	A = R
	goto g
ak:
	if uint64(n) < 1152921504606846976 {
		goto an
	}
	bE = 3
ao:
	as = Fn1781(m, bE)
	a = m.M
	if as != 0 {
		goto ap
	}
	A = 0
	goto g
al:
	z = Fn2589(m, 16)
	a = m.M
	if z == 0 {
		cU = Fn4493(m)
		a = m.M
		A = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 19610276
	bC = *(*int32)(unsafe.Add(a, _consts[127]))
	if 1073741823 < bC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = bC + 1
aq:
	Fn2386(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 1
	R = z
	goto am
ap:
	ax = n
	at = as + 12
ar:
	*(*int32)(unsafe.Add(a, uint32(at))) = base.I32_wrap_i64(ax) & 1073741823
	bZ = int64(uint64(ax) >> 30)
	if bZ != 0 {
		ax = bZ
		at = at + 4
		goto ar
	}
	A = as
	goto g
an:
	bE = 2
	goto ao
aj:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		t = d
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bF + 1
	t = d
	goto k
ag:
	cY = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	if x == cY {
		goto z
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = cZ
	B = Fn920(m, 19714496, h+60, -2147483647, 0)
	a = m.M
	if B != 0 {
		goto as
	}
	b = -1
	goto a
z:
	c1 = m.G0
	g = c1 - 16
	m.G0 = g
	bM = 4
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+bM)))
	c3 = Fn2907(m, c2, 19886096)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+12)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+bM)))
	i = Fn4588(m, c5)
	a = m.M
	if i != 0 {
		goto at
	}
	T = -1
l:
	m.G0 = g + 16
	if T != 0 {
		b = -1
		goto a
	}
	bV = 0
	U = l0 + 80
	c9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if c9 != 0 {
		b = bV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 816
	bW = av + 820
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = bX
	*(*int32)(unsafe.Add(a, uint32(bX))) = U
	*(*int32)(unsafe.Add(a, uint32(bW))) = U
	b = bV
	goto a
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto A
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		goto A
	}
	Fn2323(m, B)
	a = m.M
A:
	if B != 19571608 {
		goto z
	}
	c0 = Fn7366(m, av, p, l0)
	a = m.M
	if c0 != 0 {
		goto au
	}
	bL = 0
av:
	b = bL
	goto a
au:
	bL = -1
	goto av
at:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bN {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bN + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = l0
	*(*int32)(unsafe.Add(a, uint32(i+12))) = 0
	Fn4583(m, i)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if bP != 0 {
		goto ax
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	c6 = Fn920(m, 19707864, g, -2147483645, bQ)
	a = m.M
	C = c6
ay:
	if C != 0 {
		goto az
	}
	u = -1
m:
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		T = u
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		T = u
		goto l
	}
	Fn2323(m, i)
	a = m.M
	T = u
	goto l
ax:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	c7 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	c8 = Fn920(m, 19707864, g, -2147483646, c7)
	a = m.M
	C = c8
	goto ay
az:
	aw = 0
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		u = aw
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		u = aw
		goto m
	}
	Fn2323(m, C)
	a = m.M
	u = aw
	goto m
}
func Fn8499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b0, k, s, at, l, b1, b2, au, d, b3, b4, av, b5, b6, K, aw int32
	var b7, z, b8, L, b9, ax, ay, N, az, aA, ca, O, cb, aB, cc, cd int32
	var ce, cf, A, P, e, cg, ch, ci, cj, ck, cl, cm, Q, B, R, S int32
	var aC, aD, aE, T, aF, cn, aG, U, V, aH, co, aI, aJ, cp, cq, cr int32
	var cs, C, t, n, o, aK, ct, b, aL, W, aM, cu, cv, aN, X, aO int32
	var cw, c, Y, aP, aQ, aR, aS, aT, p, aU, cx, cy, cz, cA, Z, aa int32
	var aV, aW, aX, ab, aY, cB, aZ, a0, u, a1, a2, f, cC, cD, D, E int32
	var cE, cF, a3, a4, ac, v, a5, a6, a7, a8, a9, ad, ba, cG, bb, cH int32
	var q, ae, bc, bd, af, g, ag, ah, w, ai, cI, cJ, r, F, x, be int32
	var bf, bg, cK, bh, bi, bj, cL, bk, bl, bm, bn, bo, cM, cN, cO, aj int32
	var G, bp, bq, br, bs, ak, bt, cP, bu, cQ, bv, h, al, cR, cS, cT int32
	var cU, am, cV, cW, H, I, cX, cY, bw, i, bx, by, bz, bA, bB, an int32
	var bC, cZ, bD, c0, ao, c1, bE, bF, c2, c3, ap, J, bG, bH, bI, bJ int32
	var aq, bK, c4, bL, c5, bM, ar, y, bN, bO, as, bP, bQ, bR, c6, c7 int32
	var c8, bS, bT, bU, bV, bW, bX, bY, bZ, j int32
	_ = cf
	b0 = m.G0
	k = b0 - 16
	m.G0 = k
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	at = -1
	l = s + at
	if at < l {
		goto z
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, b2, 16789088)
	a = m.M
	j = b1
b:
	m.G0 = k + 16
	return j
z:
	au = l1 + 16
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	if d != 0 {
		goto A
	}
	av = 0
B:
	if av == 0 {
		b5 = 0
		b6 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, b6, 16904237)
		a = m.M
		j = b5
		goto b
	}
	K = 0
	aw = 19920880
	b7 = m.G0
	z = b7 - 16
	m.G0 = z
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if b8&2 == K {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if L == 0 {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L+44)))
	if b9 == aw {
		A = L
		goto j
	}
C:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if ay < 2 {
		goto i
	}
	N = ax + 20
	az = ay + -1
D:
	aA = *(*int32)(unsafe.Add(a, uint32(N)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aA+85))))
	if ca&2 == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(aA+448)))
	if O == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O+44)))
	if cb == aw {
		A = O
		goto j
	}
k:
	aB = az + -1
	if aB != 0 {
		N = N + 4
		az = aB
		goto D
	}
i:
	cc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[7]))
	cf = Fn4454(m, ce, 16899538, z)
	a = m.M
	A = cd
j:
	m.G0 = z + 16
	if A == 0 {
		j = K
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if P == 0 {
		j = K
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if l == 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(au+l<<2)))
	if cg != e {
		goto l
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ci, 16924493)
	a = m.M
	j = ch
	goto b
A:
	b3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+64)))
	av = base.B2i32(b4 != 0)
	goto B
l:
	if l2 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
E:
	cj = Fn1938(m, l2, k+4, k+12, k+8, 0)
	a = m.M
	if cj == 0 {
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ck != e {
		goto E
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, cm, 16789469)
	a = m.M
	j = cl
	goto b
m:
	Q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	B = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if Q == B {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	if R != 0 {
		goto F
	}
	S = Q
G:
	if S != B {
		goto H
	}
	V = 1
o:
	if V != 0 {
		goto n
	}
	aI = 0
I:
	aJ = 0
	C = d
	t = aJ
	n = aI
	o = aJ
J:
	aK = 0
	ct = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, l0, aK)
	a = m.M
	if b == aK {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aL + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = e
	*(*int32)(unsafe.Add(a, uint32(b+8))) = C
	W = 1
	if l1 == 0 {
		goto L
	}
	aM = 4
	cu = *(*int32)(unsafe.Add(a, uint32(l1+aM)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+87))))
	if cv&aM != 0 {
		goto M
	}
L:
	Fn4503(m, 16937735, 557)
	a = m.M
	c = 0
N:
	if c == 0 {
		goto O
	}
	Y = s + -2
	if 1 <= Y {
		goto P
	}
	u = 0
p:
	if l == 0 {
		goto q
	}
	if n <= 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if n < l {
		goto Q
	}
	a2 = 0
R:
	f = a1 + a2
	if f != 0 {
		goto S
	}
	q = 19731580
f:
	if q == 0 {
		goto T
	}
	if f < 1 {
		bm = n
		goto U
	}
	ae = 16
	bc = c + ae
	bd = 0
	af = q + ae
	g = bd
	ag = bd
	ah = t + ae
	w = n
V:
	if a1 <= ag {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if l <= g {
		r = ai
		F = g
		x = w
		goto g
	}
	if ai != e {
		r = ai
		F = g
		x = w
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bc+g<<2)))
	r = cI
	F = g + 1
	x = w + -1
g:
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < be {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = be + 1
X:
	*(*int32)(unsafe.Add(a, uint32(af))) = r
	bf = 4
	bg = ag + 1
	if bg < f {
		af = af + bf
		g = F
		ag = bg
		ah = ah + bf
		w = x
		goto V
	}
	bm = x
U:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bm + u
	*(*int32)(unsafe.Add(a, uint32(b+12))) = q
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	if o == 0 {
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cM == 0 {
		goto r
	}
	if o == 0 {
		goto Y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o+4)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN+87))))
	if cO&32 != 0 {
		goto Z
	}
Y:
	Fn4503(m, 16937485, 4552)
	a = m.M
	h = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = h
	if l2 == 0 {
		y = h
		goto d
	}
	if h == 0 {
		y = h
		goto d
	}
	if h == 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if l2 == 0 {
		goto ab
	}
	cR = *(*int32)(unsafe.Add(a, uint32(al+84)))
	if cR&536870912 != 0 {
		goto ac
	}
ab:
	if al == 19614240 {
		goto ad
	}
	cS = Fn2866(m, al, 19614240)
	a = m.M
	if cS == 0 {
		goto s
	}
ad:
	cT = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, cT, 16789825)
	a = m.M
	am = -1
t:
	if am != 0 {
		goto ae
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = cV
d:
	if y != 0 {
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bN {
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	if bO != 0 {
		goto a
	}
e:
	Fn2323(m, b)
	a = m.M
a:
	j = 0
	goto b
af:
	cp = *(*int32)(unsafe.Add(a, uint32(d+32)))
	cq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cr = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cs = *(*int32)(unsafe.Add(a, uint32(d+8)))
	C = cs
	t = cr
	n = cp
	o = cq
	goto J
n:
	aH = 0
	co = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if co == aH {
		goto af
	}
	aI = aH
	goto I
h:
	V = U
	goto o
F:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if aE < 1 {
		U = aD
		goto h
	}
	T = R + 16
	aF = aE
ag:
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if cn == B {
		goto ah
	}
	aG = aF + -1
	if aG == 0 {
		U = aD
		goto h
	}
	T = T + 4
	aF = aG
	goto ag
ai:
	U = base.B2i32(B == 19638760)
	goto h
H:
	aC = *(*int32)(unsafe.Add(a, uint32(S+128)))
	if aC != 0 {
		S = aC
		goto G
	}
	goto ai
ah:
	V = 1
	goto o
O:
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bY {
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	if bZ != 0 {
		goto a
	}
	goto e
M:
	aN = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if s < aN {
		goto aj
	}
	X = aN
ak:
	if W < X {
		goto al
	}
	aO = W
am:
	cw = Fn2802(m, l1+20, aO-W)
	a = m.M
	c = cw
	goto N
aj:
	X = s
	goto ak
al:
	aO = X
	goto am
P:
	aP = 3
	aQ = Y & aP
	aR = 0
	if uint32(s+-3) < uint32(aP) {
		aV = aR
		aW = aR
		goto an
	}
	aS = 0
	aT = aS
	p = c + 28
	aU = aS
ao:
	cx = *(*int32)(unsafe.Add(a, uint32(p+-12)))
	cy = *(*int32)(unsafe.Add(a, uint32(p+-8)))
	cz = *(*int32)(unsafe.Add(a, uint32(p+-4)))
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = aT + base.B2i32(cx == e) + base.B2i32(cy == e) + base.B2i32(cz == e) + base.B2i32(cA == e)
	aa = aU + 4
	if Y&2147483644 != aa {
		aT = Z
		p = p + 16
		aU = aa
		goto ao
	}
	if aQ == 0 {
		u = Z
		goto p
	}
	aV = Z
	aW = aa
an:
	aX = aV
	ab = aW<<2 + c + 16
	aY = aQ
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	aZ = aX + base.B2i32(cB == e)
	a0 = aY + -1
	if a0 != 0 {
		aX = aZ
		ab = ab + 4
		aY = a0
		goto ap
	}
	u = aZ
	goto p
T:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto v
	}
	Fn2323(m, c)
	a = m.M
v:
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bW {
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	if bX == 0 {
		goto e
	}
	goto a
q:
	if t != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = u
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	goto c
Q:
	a2 = l - n
	goto R
S:
	if !(-1 < f) {
		Fn4503(m, 16937735, 40)
		a = m.M
		q = 0
		goto f
	}
	if 20 < uint32(f) {
		goto ar
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[11]))
	D = cD + f<<3
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[12])))
	if E == cC {
		goto w
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[12]))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[13]))) = cF + -1
	Fn2386(m, E)
	a = m.M
	ac = E
as:
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = -1
	v = ac
at:
	a5 = f << 2
	if a5 == 0 {
		goto au
	}
	base.MemoryFill(m, v+16, int32(0), a5)
au:
	a6 = *(*int32)(unsafe.Add(a, _consts[11]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+3836)))
	a8 = a7 + 4
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ad = v + -8
	*(*int32)(unsafe.Add(a, uint32(a9))) = ad
	ba = v + -4
	cG = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 | cG&3
	bb = a6 + 3824
	cH = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = cH + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a7
	*(*int32)(unsafe.Add(a, uint32(a8))) = ad
	q = v
	goto f
x:
	q = 0
	goto f
av:
	a4 = Fn4493(m)
	a = m.M
	if a4 != 0 {
		v = a4
		goto at
	}
	goto x
w:
	a3 = Fn4590(m, 19637168, f)
	a = m.M
	if a3 != 0 {
		ac = a3
		goto as
	}
	goto x
ar:
	if 536870907 < uint32(f) {
		goto av
	}
	goto w
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(bc+g<<2)))
	r = cJ
	F = g + 1
	x = w
	goto g
aq:
	cK = Fn583(m, t, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+32))) = u + n
	bh = b + 12
	*(*int32)(unsafe.Add(a, uint32(bh))) = cK
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto y
	}
	Fn2323(m, c)
	a = m.M
y:
	cL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cL != 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bk {
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	if bl == 0 {
		goto e
	}
	goto a
u:
	as = 0
	bP = 8
	bQ = *(*int32)(unsafe.Add(a, uint32(b+bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bR+85))))
	if c6&bP == as {
		bS = as
		goto aw
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bR+28)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bQ+c7)))
	bS = c8
aw:
	if bS != 0 {
		goto ax
	}
	bT = as
ay:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = bT
	j = b
	goto b
az:
	if l2 == 0 {
		goto aA
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+87))))
	if c3&32 != 0 {
		goto aB
	}
aA:
	Fn4503(m, 16937485, 4552)
	a = m.M
	ar = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ar
	y = ar
	goto d
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bE {
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	if bF == 0 {
		goto e
	}
	goto a
r:
	if l2 != 0 {
		goto aD
	}
	cW = 0
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[151])))
	if I == cW {
		goto aE
	}
	cX = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[151]))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[152]))) = cY + -1
	Fn2386(m, I)
	a = m.M
	i = I
aF:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[11]))
	bz = *(*int32)(unsafe.Add(a, uint32(by+3836)))
	bA = bz + 4
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	an = i + -8
	*(*int32)(unsafe.Add(a, uint32(bB))) = an
	bC = i + -4
	cZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB | cZ&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = bx
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bx
	bD = by + 3824
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bz
	*(*int32)(unsafe.Add(a, uint32(bA))) = an
	ao = i
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ao
	y = ao
	goto d
Z:
	aj = 0
	G = Fn2003(m, o, aj)
	a = m.M
	if G == aj {
		bv = aj
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, _consts[11]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+3836)))
	br = bq + 4
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ak = G + -8
	*(*int32)(unsafe.Add(a, uint32(bs))) = ak
	bt = G + -4
	cP = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs | cP&3
	bu = bp + 3824
	cQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bq
	*(*int32)(unsafe.Add(a, uint32(br))) = ak
	bv = G
aH:
	h = bv
	goto aa
ac:
	cU = Fn1983(m, h, l2, 1, 0)
	a = m.M
	am = cU
	goto t
s:
	Fn4503(m, 16937485, 4369)
	a = m.M
	am = -1
	goto t
aD:
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c1 != 1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	goto u
aE:
	bw = Fn4588(m, 19611248)
	a = m.M
	if bw != 0 {
		i = bw
		goto aF
	}
	Fn1928(m, 19614452)
	a = m.M
	ao = 0
	goto aG
aB:
	ap = 0
	J = Fn2003(m, l2, ap)
	a = m.M
	if J == ap {
		bM = ap
		goto aI
	}
	bG = *(*int32)(unsafe.Add(a, _consts[11]))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+3836)))
	bI = bH + 4
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aq = J + -8
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aq
	bK = J + -4
	c4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ | c4&3
	bL = bG + 3824
	c5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH
	*(*int32)(unsafe.Add(a, uint32(bI))) = aq
	bM = J
aI:
	ar = bM
	goto aC
ax:
	bT = 4265
	goto ay
}
func Fn8621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cU, b, cV, H, aK, cW, cX, cY, cZ, c0, I, g, aL, c1, ac, aM int32
	var c2, c3, c4, c5, A, c6, J, aN, aO, r, s, c7, c8, aP, c9, da int32
	var db, dc, dd, de, aQ, aR, ad, aS, aT, aU, ae, af, df, dg, aV, aW int32
	var B, dh, di, K, L, dj, dk, aX, aY, ag, C, aZ, a0, a1, a2, a3 int32
	var ah, a4, dl, a5, dm, D, dn, ai, aj, ak, j, do, dp, dq, al, a6 int32
	var a7, c, am, a8, dr, h, a9, ba, bb, bc, t, bd, be, ds, N, dt int32
	var bf, du, dv, an, ao, bg, bh, bi, ap, bj, dw, bk, bl, bm, bn, bo int32
	var aq, bp, O, dx, P, dy, dz, dA, ar, as, bq, br, bs, at, bt, dB int32
	var bu, bv, bw, bx, by, u, bz, bA, dC, Q, bB, dD, dE, dF, au, av int32
	var bC, bD, bE, aw, bF, dG, bG, bH, i, bI, bJ, dH, dI, dJ, dK, n int32
	var dL, dM, R, S, dN, dO, bK, bL, ax, E, bM, bN, bO, bP, bQ, ay int32
	var bR, dP, bS, dQ, d, bT, az, bU, bV, bW, e, aA, T, dR, aB, bX int32
	var bY, dS, aC, bZ, b0, dT, o, v, U, dU, aD, dV, dW, b1, F, V int32
	var dX, b2, b3, b4, b5, b6, w, b7, b8, dY, b9, ca, cb, dZ, cc, d0 int32
	var W, p, cd, ce, aE, cf, cg, ch, d1, d2, d3, ci, cj, ck, k, cl int32
	var x, X, d4, aF, d5, d6, cm, G, Y, d7, cn, co, cp, cq, cr, y int32
	var cs, ct, d8, cu, cv, cw, d9, cx, ea, Z, q, cy, cz, aG, cA, cB int32
	var aH, cC, eb, ec, cD, ed, ee, cE, ef, eg, cF, l, cG, aI, cH, cI int32
	var eh, ei, cJ, cK, f, cL, ej, aa, aJ, cM, cN, ab, ek, cO, cP, cQ int32
	var cR, cS, el, cT, em, z int32
	_ = c0
	cU = m.G0
	b = cU - 16
	m.G0 = b
	if l2 == 0 {
		goto x
	}
	cV = m.G0
	H = cV - 16
	m.G0 = H
	aK = 1
	if l2 == 0 {
		I = aK
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if cW == 19611248 {
		goto y
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	I = 0
i:
	m.G0 = H + 16
	if I == 0 {
		goto a
	}
x:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 1 < g {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	aL = 1
	c1 = m.G0
	ac = c1 - 16
	m.G0 = ac
	aM = 4
	c2 = *(*int32)(unsafe.Add(a, uint32(l1+aM)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2+87))))
	if c3&aM != 0 {
		goto A
	}
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4467(m, c5, 16900653)
	a = m.M
	B = c4
f:
	m.G0 = ac + 16
	if B == 0 {
		goto a
	}
z:
	if g != 0 {
		goto B
	}
	D = 19731580
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	if D == 0 {
		goto a
	}
	if g < 1 {
		goto l
	}
	dn = 0
	ai = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = dn
C:
	ak = aj << 2
	j = *(*int32)(unsafe.Add(a, uint32(l1+16+ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	do = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+87))))
	if dp&16 != 0 {
		goto D
	}
	dq = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, dq, 16878643)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = a7
	if a7 != 0 {
		goto a
	}
	Fn2323(m, al)
	a = m.M
a:
	z = 0
b:
	m.G0 = b + 16
	return z
y:
	cX = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if cX == 0 {
		I = aK
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 16840731
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[7]))
	c0 = Fn4454(m, cZ, 16804505, H)
	a = m.M
	I = cY
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	c6 = Fn4626(m, 16840731, A, aL, aL)
	a = m.M
	if c6 == 0 {
		B = 0
		goto f
	}
	J = 1
	if A < J {
		B = J
		goto f
	}
	aN = A & 3
	if uint32(A) < 4 {
		aS = 0
		aT = b
		goto E
	}
	aO = 0
	r = l1 + 28
	s = b
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	c8 = *(*int32)(unsafe.Add(a, uint32(r+-12)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	aP = 4
	c9 = *(*int32)(unsafe.Add(a, uint32(s+aP)))
	da = *(*int32)(unsafe.Add(a, uint32(r+-8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	db = *(*int32)(unsafe.Add(a, uint32(s+8)))
	dc = *(*int32)(unsafe.Add(a, uint32(r+-4)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(s+12)))
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	aQ = 16
	aR = s + aQ
	ad = aO + aP
	if A&2147483644 != ad {
		aO = ad
		r = r + aQ
		s = aR
		goto F
	}
	if aN == 0 {
		B = J
		goto f
	}
	aS = ad
	aT = aR
E:
	aU = aN
	ae = aS<<2 + l1 + 16
	af = aT
G:
	df = *(*int32)(unsafe.Add(a, uint32(af)))
	dg = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	aV = 4
	aW = aU + -1
	if aW != 0 {
		aU = aW
		ae = ae + aV
		af = af + aV
		goto G
	}
	B = J
	goto f
B:
	if !(-1 < g) {
		Fn4503(m, 16937735, 40)
		a = m.M
		D = 0
		goto j
	}
	if 20 < uint32(g) {
		goto H
	}
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[11]))
	K = di + g<<3
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	if L == dh {
		goto m
	}
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12]))) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[13]))) = dk + -1
	Fn2386(m, L)
	a = m.M
	ag = L
I:
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = -1
	C = ag
J:
	aZ = g << 2
	if aZ == 0 {
		goto K
	}
	base.MemoryFill(m, C+16, int32(0), aZ)
K:
	a0 = *(*int32)(unsafe.Add(a, _consts[11]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+3836)))
	a2 = a1 + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	ah = C + -8
	*(*int32)(unsafe.Add(a, uint32(a3))) = ah
	a4 = C + -4
	dl = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 | dl&3
	a5 = a0 + 3824
	dm = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = dm + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ah
	D = C
	goto j
n:
	D = 0
	goto j
L:
	aY = Fn4493(m)
	a = m.M
	if aY != 0 {
		C = aY
		goto J
	}
	goto n
m:
	aX = Fn4590(m, 19637168, g)
	a = m.M
	if aX != 0 {
		ag = aX
		goto I
	}
	goto n
H:
	if 536870907 < uint32(g) {
		goto L
	}
	goto m
l:
	ef = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef+12)))
	cF = 4
	l = *(*int32)(unsafe.Add(a, uint32(eg+cF)))
	cG = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l+84)))
	cH = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if aI&cF == cG {
		cK = cH
		goto M
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l+444)))
	eh = *(*int32)(unsafe.Add(a, uint32(cI+16)))
	ei = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	cJ = eh + ei
	cK = cH + cJ<<2 + (cJ+3)&-4 + 4
M:
	f = Fn4589(m, cK, (int32(uint32(aI)>>14)&1+base.B2i32(aI&24 != cG))<<3)
	a = m.M
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = l
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cL {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cL + 1
N:
	Fn2386(m, f)
	a = m.M
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l+84))))
	if ej&4 == 0 {
		goto o
	}
	Fn2054(m, f, l)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto O
	}
	aJ = 0
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cM {
		z = aJ
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cN
	if cN != 0 {
		z = aJ
		goto b
	}
	Fn2323(m, aa)
	a = m.M
	z = aJ
	goto b
D:
	c = *(*int32)(unsafe.Add(a, uint32(j+8)))
	am = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if am&32 == 0 {
		goto P
	}
	if am&64 != 0 {
		goto Q
	}
	a8 = 28
R:
	h = j + a8
S:
	if c < 1 {
		goto T
	}
	a9 = int32(uint32(am)>>2)&7 + -1
	switch a9 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	bw = c & 3
	bx = 0
	if uint32(c) < 4 {
		bC = bx
		bD = bx
		goto W
	}
	by = 0
	u = h
	bz = by
	bA = by
X:
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = 46
	bB = 4
	dD = *(*int32)(unsafe.Add(a, uint32(u+bB)))
	dE = *(*int32)(unsafe.Add(a, uint32(u+8)))
	dF = *(*int32)(unsafe.Add(a, uint32(u+12)))
	au = bA + base.B2i32(dC == Q) + base.B2i32(dD == Q) + base.B2i32(dE == Q) + base.B2i32(dF == Q)
	av = bz + bB
	if c&2147483644 != av {
		u = u + 16
		bz = av
		bA = au
		goto X
	}
	if bw == 0 {
		i = au
		goto c
	}
	bC = av
	bD = au
W:
	bE = bw
	aw = h + bC<<2
	bF = bD
Y:
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	bG = bF + base.B2i32(dG == 46)
	bH = bE + -1
	if bH != 0 {
		bE = bH
		aw = aw + 4
		bF = bG
		goto Y
	}
	i = bG
c:
	if i != 0 {
		goto Z
	}
T:
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bI + 1
aa:
	bJ = b + 8
	dH = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dI = Fn3312(m, ai, dH, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dJ+ak+16))) = dK
ab:
	cE = aj + 1
	if cE != g {
		aj = cE
		goto C
	}
	goto l
P:
	dr = *(*int32)(unsafe.Add(a, uint32(j+28)))
	h = dr
	goto S
Q:
	a8 = 20
	goto R
Z:
	n = i + 1
	if n != 0 {
		goto ac
	}
	d = 19731580
k:
	if d == 0 {
		goto ad
	}
	if 1 <= i {
		goto ae
	}
	bT = 0
	k = bT
	cl = bT
af:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if k != 0 {
		goto p
	}
	if c < X {
		goto p
	}
	d4 = Fn3457(m, x)
	a = m.M
	q = d4
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	if q != 0 {
		goto ag
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto q
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto q
	}
	Fn2323(m, d)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cA {
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cB
	if cB != 0 {
		goto a
	}
	aH = aG
r:
	Fn2323(m, aH)
	a = m.M
	z = 0
	goto b
U:
	bm = c & 3
	bn = 0
	if uint32(c) < 4 {
		bq = bn
		br = bn
		goto ah
	}
	bo = 0
	aq = bo
	bp = bo
ai:
	O = h + aq
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	P = 46
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(O+2))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	ar = bp + base.B2i32(dx == P) + base.B2i32(dy == P) + base.B2i32(dz == P) + base.B2i32(dA == P)
	as = aq + 4
	if c&2147483644 != as {
		aq = as
		bp = ar
		goto ai
	}
	if bm == 0 {
		i = ar
		goto c
	}
	bq = as
	br = ar
ah:
	bs = bm
	at = h + bq
	bt = br
aj:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bu = bt + base.B2i32(dB == 46)
	bv = bs + -1
	if bv != 0 {
		bs = bv
		at = at + 1
		bt = bu
		goto aj
	}
	i = bu
	goto c
V:
	ba = c & 3
	bb = 0
	if uint32(c) < 4 {
		bg = bb
		bh = bb
		goto ak
	}
	bc = 0
	t = h
	bd = bc
	be = bc
al:
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	N = 46
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(t+2))))
	bf = 4
	du = int32(*(*uint16)(unsafe.Add(a, uint32(t+bf))))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(t+6))))
	an = be + base.B2i32(ds == N) + base.B2i32(dt == N) + base.B2i32(du == N) + base.B2i32(dv == N)
	ao = bd + bf
	if c&2147483644 != ao {
		t = t + 8
		bd = ao
		be = an
		goto al
	}
	if ba == 0 {
		i = an
		goto c
	}
	bg = ao
	bh = an
ak:
	bi = ba
	ap = h + bg<<1
	bj = bh
am:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	bk = bj + base.B2i32(dw == 46)
	bl = bi + -1
	if bl != 0 {
		bi = bl
		ap = ap + 2
		bj = bk
		goto am
	}
	i = bk
	goto c
ag:
	cC = b + 4
	eb = *(*int32)(unsafe.Add(a, uint32(cC)))
	ec = Fn3312(m, ai, eb, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC))) = ec
	cD = 16
	ed = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d+cl<<2+cD))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ee+ak+cD))) = d
	goto ab
ae:
	bW = 0
	e = bW
	aA = bW
an:
	switch a9 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
	aC = h + e<<2
	bZ = e + -1
aq:
	b0 = bZ + 1
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dT != 46 {
		aC = aC + 4
		bZ = b0
		goto aq
	}
	o = b0
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if e != 0 {
		goto t
	}
	if o < U {
		goto t
	}
	dU = Fn3457(m, v)
	a = m.M
	p = dU
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	if p != 0 {
		goto ar
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	if ce != 0 {
		goto u
	}
	Fn2323(m, d)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cf {
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cg
	if cg != 0 {
		goto a
	}
	aH = aE
	goto r
ad:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bU {
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bV
	if bV != 0 {
		goto a
	}
	aH = az
	goto r
ac:
	if !(-1 < n) {
		Fn4503(m, 16937735, 40)
		a = m.M
		d = 0
		goto k
	}
	if 20 < uint32(n) {
		goto as
	}
	dL = 0
	dM = *(*int32)(unsafe.Add(a, _consts[11]))
	R = dM + n<<3
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12])))
	if S == dL {
		goto v
	}
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12]))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[13]))) = dO + -1
	Fn2386(m, S)
	a = m.M
	ax = S
at:
	*(*int32)(unsafe.Add(a, uint32(ax+12))) = -1
	E = ax
au:
	bM = n << 2
	if bM == 0 {
		goto av
	}
	base.MemoryFill(m, E+16, int32(0), bM)
av:
	bN = *(*int32)(unsafe.Add(a, _consts[11]))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+3836)))
	bP = bO + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ay = E + -8
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ay
	bR = E + -4
	dP = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ | dP&3
	bS = bN + 3824
	dQ = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bO
	*(*int32)(unsafe.Add(a, uint32(bP))) = ay
	d = E
	goto k
w:
	d = 0
	goto k
aw:
	bL = Fn4493(m)
	a = m.M
	if bL != 0 {
		E = bL
		goto au
	}
	goto w
v:
	bK = Fn4590(m, 19637168, n)
	a = m.M
	if bK != 0 {
		ax = bK
		goto at
	}
	goto w
as:
	if 536870907 < uint32(n) {
		goto aw
	}
	goto v
ax:
	k = cj
	cl = i
	goto af
ap:
	aB = h + e<<1
	bX = e + -1
ay:
	bY = bX + 1
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if dS != 46 {
		aB = aB + 2
		bX = bY
		goto ay
	}
	o = bY
	goto s
ao:
	T = e
az:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(h+T))))
	if dR != 46 {
		T = T + 1
		goto az
	}
	o = T + 0
	goto s
t:
	if e < 0 {
		goto aA
	}
	if o < U {
		goto aB
	}
	aD = U
aC:
	if -1 < aD {
		goto aD
	}
aA:
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, dW, 16906276)
	a = m.M
	p = dV
	goto e
aD:
	b1 = 19697544
	if o < e {
		W = b1
		goto g
	}
	if U <= e {
		W = b1
		goto g
	}
	F = aD - e
	V = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if V&64 == 0 {
		goto aE
	}
	if V&32 == 0 {
		goto aF
	}
	b2 = v + 20
aG:
	b3 = b2 + e
	if F != 1 {
		goto aH
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	b5 = b4 & 255
	if b4 < 0 {
		goto aI
	}
	b6 = b5*24 + 19724404
aJ:
	p = b6
	goto e
aB:
	aD = o
	goto aC
g:
	p = W
	goto e
aE:
	ca = v + 28
	cb = int32(uint32(V)>>2) & 7
	if V&32 != 0 {
		cc = ca
		goto aK
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = dZ
aK:
	d0 = Fn3316(m, cb, cc+cb*e, F)
	a = m.M
	W = d0
	goto g
aF:
	dX = *(*int32)(unsafe.Add(a, uint32(v+28)))
	b2 = dX
	goto aG
aH:
	w = Fn3297(m, F, 127)
	a = m.M
	if w != 0 {
		goto aL
	}
	p = 0
	goto e
aI:
	b6 = b5<<5 + 19723380
	goto aJ
aL:
	b7 = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if b7&32 == 0 {
		goto aM
	}
	if b7&64 != 0 {
		goto aN
	}
	b8 = 28
aO:
	b9 = w + b8
aP:
	if F == 0 {
		W = w
		goto g
	}
	base.MemoryCopy(m, b9, b3, F)
	p = w
	goto e
aM:
	dY = *(*int32)(unsafe.Add(a, uint32(w+28)))
	b9 = dY
	goto aP
aN:
	b8 = 20
	goto aO
ar:
	ch = b + 4
	d1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	d2 = Fn3312(m, ai, d1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch))) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d+16+aA<<2))) = d3
	ci = 1
	cj = o + ci
	ck = aA + ci
	if ck != i {
		e = cj
		aA = ck
		goto an
	}
	goto ax
p:
	if k < 0 {
		goto aQ
	}
	if c < X {
		goto aR
	}
	aF = X
aS:
	if -1 < aF {
		goto aT
	}
aQ:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, d6, 16906276)
	a = m.M
	q = d5
	goto d
aT:
	cm = 19697544
	if c < k {
		Z = cm
		goto h
	}
	if X <= k {
		Z = cm
		goto h
	}
	G = aF - k
	Y = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if Y&64 == 0 {
		goto aU
	}
	if Y&32 == 0 {
		goto aV
	}
	cn = x + 20
aW:
	co = cn + k
	if G != 1 {
		goto aX
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(co))))
	cq = cp & 255
	if cp < 0 {
		goto aY
	}
	cr = cq*24 + 19724404
aZ:
	q = cr
	goto d
aR:
	aF = c
	goto aS
h:
	q = Z
	goto d
aU:
	cv = x + 28
	cw = int32(uint32(Y)>>2) & 7
	if Y&32 != 0 {
		cx = cv
		goto a0
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = d9
a0:
	ea = Fn3316(m, cw, cx+cw*k, G)
	a = m.M
	Z = ea
	goto h
aV:
	d7 = *(*int32)(unsafe.Add(a, uint32(x+28)))
	cn = d7
	goto aW
aX:
	y = Fn3297(m, G, 127)
	a = m.M
	if y != 0 {
		goto a1
	}
	q = 0
	goto d
aY:
	cr = cq<<5 + 19723380
	goto aZ
a1:
	cs = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if cs&32 == 0 {
		goto a2
	}
	if cs&64 != 0 {
		goto a3
	}
	ct = 28
a4:
	cu = y + ct
a5:
	if G == 0 {
		Z = y
		goto h
	}
	base.MemoryCopy(m, cu, co, G)
	q = y
	goto d
a2:
	d8 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	cu = d8
	goto a5
a3:
	ct = 20
	goto a4
O:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 4332
	*(*int32)(unsafe.Add(a, uint32(f+8))) = g
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aa
	ab = f + -8
	ek = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ek == 0 {
		goto a6
	}
	Fn2318(m, f, 0, 16836435, 16938269, 1941, 16872583)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	z = f
	goto b
a6:
	cO = *(*int32)(unsafe.Add(a, _consts[11]))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+3836)))
	cQ = cP + 4
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = ab
	cS = f + -4
	el = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cR | el&3
	cT = cO + 3824
	em = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = em + 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cP
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ab
	goto a7
}
func Fn8716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bF, I, bG, bH, A, Z, bI, bJ, bK, bL, bM, bN, aa, ab, B, bO int32
	var ac, J, bP, ad, K, bQ, ae, af, ag, C, ah, ai, k, aj, bR, bS int32
	var bT, bU, D, l, ak, r, s, E, al, bV, bW, bX, bY, bZ, b0, w int32
	var n, am, an, b1, o, b2, ao, ap, b3, b4, aq, ar, b5, b6, as, at int32
	var b7, b8, au, av, b9, ca, aw, ax, cb, cc, ay, az, cd, ce, aA, aB int32
	var cf, cg, p, aC, x, ch, ci, q, t, u, aD, aE, F, L, cj, N int32
	var aF, G, ck, cl, cm, O, aG, cn, co, aH, cp, aI, cq, aJ, cr, cs int32
	var P, aK, ct, aL, cu, cv, cw, y, aM, aN, aO, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, v, aP, Q, R, cG, S, aQ, cH, T, aR, aS, cI int32
	var cJ, aT, aU, z, cK, aV, aW, cL, aX, cM, aY, cN, cO, cP, cQ, aZ int32
	var cR, cS, cT, U, cU, a0, a1, cV, cW, cX, V, a2, W, cY, a3, cZ int32
	var h, b, a4, a5, a6, c0, c1, a7, c2, c3, a8, a9, c4, c5, c6, c7 int32
	var ba, bb, bc, e, c8, c9, da, db, dc, dd, bd, de, df, dg, H, be int32
	var bf, bg, X, dh, bh, di, i, c, bi, bj, bk, dj, dk, bl, dl, dm int32
	var bm, bn, dn, do, dp, dq, bo, bp, bq, f, dr, ds, dt, du, dv, dw int32
	var br, dx, dy, dz, bs, dA, bt, Y, dB, bu, dC, j, d, bv, bw, bx int32
	var dD, dE, by, dF, dG, bz, bA, dH, dI, dJ, dK, bB, bC, bD, g, dL int32
	var dM, dN, dO, dP, dQ, bE, dR, dS, dT int32
c:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 261 < uint32(bF) {
		goto e
	}
	Fn8710(m, l0)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1 != 0 {
		goto f
	}
	if 262 <= uint32(I) {
		goto f
	}
	return 0
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	be = 2
	if uint32(H) < uint32(be) {
		goto p
	}
	bf = be
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = bf
	if l1 != 4 {
		goto r
	}
	bg = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if X < bg {
		bh = bg
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = dh + X
s:
	Fn8732(m, l0, bh, H-X, 1)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = di
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	if bi != 16 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj + bk
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))))
	*(*uint8)(unsafe.Add(a, uint32(bj+dj))) = uint8(dk)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl + bk
	dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+dl))) = uint8(dm)
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = uint16(bm)
	bo = bm
u:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = bo
v:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(bp) < uint32(bq) {
		goto w
	}
	f = bq
x:
	if f == 0 {
		goto g
	}
	if f == 0 {
		goto y
	}
	dr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, dr, ds, f)
y:
	dt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dt + f
	du = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = du + f
	dv = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = dv + f
	dw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dw - f
	br = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = br - f
	if br != f {
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dx
g:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+16))
	if dz != 0 {
		goto z
	}
	bs = 2
A:
	return bs
B:
	return 0
h:
	if uint32(N) < 3 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154])))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154]))) = aF + G
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[155])))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = cl - cm
	*(*uint8)(unsafe.Add(a, uint32(aF+ck))) = uint8(O)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154]))) = aG + G
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[155])))
	co = int32(uint32(O) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aG+cn))) = uint8(co)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154]))) = aH + G
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[155])))
	aI = N + -3
	*(*uint8)(unsafe.Add(a, uint32(aH+cp))) = uint8(aI)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aI&255)+uint32(_consts[156]))))
	aJ = l0 + 1176 + cq<<2
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	cs = cr + G
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(cs)
	P = (O + -1) & 65535
	if uint32(P) < 256 {
		goto D
	}
	aK = int32(uint32(P)>>7) + 19540128
E:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aL = l0 + 2440 + ct<<2
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	cv = cu + 1
	*(*uint16)(unsafe.Add(a, uint32(aL))) = uint16(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	aM = cw - y
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[157])))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154])))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(cx) < uint32(y) {
		goto i
	}
	if uint32(aM) < 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = y + -1
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	v = cy + 1
	aP = cz
	Q = y + -2
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = v
	R = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cE+v+2))))
	S = int32(int64(aP<<(uint(cF)%32))^int64(cG)) & cD
	aQ = cC + S<<(uint(R)%32)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	*(*uint16)(unsafe.Add(a, uint32(cB+cA&v<<(uint(R)%32)))) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = S
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(v)
	T = v + R
	aR = -1
	aS = Q + aR
	if aS != aR {
		v = T
		aP = S
		Q = aS
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = T
	if aO != aN {
		goto c
	}
	V = T
j:
	a2 = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if W < a2 {
		a3 = a2
		goto G
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a3 = cY + W
G:
	Fn8732(m, l0, a3, V-W, 0)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cZ
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	if a4 != 16 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5 + a6
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))))
	*(*uint8)(unsafe.Add(a, uint32(a5+c0))) = uint8(c1)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7 + a6
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))))
	*(*uint8)(unsafe.Add(a, uint32(a7+c2))) = uint8(c3)
	a8 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = uint16(a8)
	ba = a8
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = ba
J:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(bb) < uint32(bc) {
		goto K
	}
	e = bc
L:
	if e == 0 {
		goto k
	}
	if e == 0 {
		goto M
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, c8, c9, e)
M:
	da = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = da + e
	db = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db + e
	dc = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = dc + e
	dd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dd - e
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd - e
	if bd != e {
		goto k
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = de
k:
	df = *(*int32)(unsafe.Add(a, uint32(l0)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+16))
	if dg != 0 {
		goto c
	}
	goto B
d:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	N = cj
	goto h
e:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Z = 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL+A+2))))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aa = int32(int64(bJ<<(uint(bK)%32))^int64(bM)) & bN
	ab = bI + aa<<(uint(Z)%32)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	*(*uint16)(unsafe.Add(a, uint32(bG+bH&A<<(uint(Z)%32)))) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aa
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(A)
	if B == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(bO+-262) < uint32(A-B) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(J) < uint32(bP) {
		goto N
	}
	ad = int32(uint32(ac) >> 2)
O:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ae = K - bQ + 262
	if uint32(K) < uint32(ae) {
		goto P
	}
	af = ae
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(ag) < uint32(C) {
		goto R
	}
	ah = C
S:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = ai + K
	aj = k + J
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aj+-1))))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	D = B
	l = J
	ak = ad
	r = bR
	s = bS
T:
	E = ai + D
	al = E + l
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bV != r&255 {
		q = l
		t = r
		u = s
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(al+-1))))
	if bW != s&255 {
		q = l
		t = r
		u = s
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bX != bY {
		q = l
		t = r
		u = s
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bZ != b0 {
		q = l
		t = r
		u = s
		goto b
	}
	w = 0
U:
	n = k + w
	am = 3
	an = n + am
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	o = E + w
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(o+am))))
	if b1 != b2 {
		p = an
		goto a
	}
	ao = 4
	ap = n + ao
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+ao))))
	if b3 != b4 {
		p = ap
		goto a
	}
	aq = 5
	ar = n + aq
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o+aq))))
	if b5 != b6 {
		p = ar
		goto a
	}
	as = 6
	at = n + as
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(o+as))))
	if b7 != b8 {
		p = at
		goto a
	}
	au = 7
	av = n + au
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(o+au))))
	if b9 != ca {
		p = av
		goto a
	}
	aw = 8
	ax = n + aw
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(o+aw))))
	if cb != cc {
		p = ax
		goto a
	}
	ay = 9
	az = n + ay
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(o+ay))))
	if cd != ce {
		p = az
		goto a
	}
	aA = w + 8
	aB = 10
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(n+aB))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(o+aB))))
	if cf != cg {
		goto V
	}
	if uint32(w+2) < 250 {
		w = aA
		goto U
	}
V:
	p = k + aA + 2
a:
	aC = p - (k + 258)
	x = aC + 258
	if x <= l {
		q = l
		t = r
		u = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = D
	if x < ah {
		goto W
	}
	F = x
l:
	if uint32(F) < uint32(C) {
		goto X
	}
	L = C
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = L
	N = L
	goto h
f:
	if I == 0 {
		goto o
	}
	if uint32(I) < 3 {
		goto d
	}
	goto e
N:
	ad = ac
	goto O
P:
	af = 0
	goto Q
R:
	ah = ag
	goto S
Z:
	F = q
	goto l
b:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(bU+D&bT<<1))))
	if uint32(aD) <= uint32(af) {
		F = q
		goto l
	}
	aE = ak + -1
	if aE != 0 {
		D = aD
		l = q
		ak = aE
		r = t
		s = u
		goto T
	}
	goto Z
W:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k+x))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(k+aC+257))))
	q = x
	t = ch
	u = ci
	goto b
X:
	L = F
	goto Y
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	U = cT + y
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = U
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a0 = cU + U
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a1
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a0+1))))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = int32(int64(a1<<(uint(cV)%32))^int64(cW)) & cX
	if aO != aN {
		goto c
	}
	V = U
	goto j
C:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(cI+cJ))))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154])))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154]))) = aU + z
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[155])))
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+cK))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154]))) = aW + z
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[155])))
	*(*uint8)(unsafe.Add(a, uint32(aW+cL))) = uint8(aV)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154]))) = aX + z
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[155])))
	*(*uint8)(unsafe.Add(a, uint32(aX+cM))) = uint8(aT)
	aY = l0 + 148 + aT<<2
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	cO = cN + z
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cP + -1
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aZ = cQ + z
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aZ
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154])))
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[157])))
	if cR != cS {
		goto c
	}
	V = aZ
	goto j
D:
	aK = 19539872 + P
	goto E
H:
	if a4 < 8 {
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9 + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))))
	*(*uint8)(unsafe.Add(a, uint32(a9+c4))) = uint8(c5)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = uint16(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	ba = c7 + -8
	goto I
K:
	e = bb
	goto L
p:
	bf = H
	goto q
r:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[154])))
	if dA == 0 {
		goto m
	}
	bt = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if Y < bt {
		bu = bt
		goto aa
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bu = dB + Y
aa:
	Fn8732(m, l0, bu, H-Y, 0)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dC
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	if bv != 16 {
		goto ab
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bw + bx
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[113]))))
	*(*uint8)(unsafe.Add(a, uint32(bw+dD))) = uint8(dE)
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = by + bx
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))))
	*(*uint8)(unsafe.Add(a, uint32(by+dF))) = uint8(dG)
	bz = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[113]))) = uint16(bz)
	bB = bz
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114]))) = bB
ad:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(bC) < uint32(bD) {
		goto ae
	}
	g = bD
af:
	if g == 0 {
		goto n
	}
	if g == 0 {
		goto ag
	}
	dL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, dL, dM, g)
ag:
	dN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dN + g
	dO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dO + g
	dP = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = dP + g
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dQ - g
	bE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bE - g
	if bE != g {
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dR
n:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+16))
	if dT != 0 {
		goto m
	}
	return 0
t:
	if bi < 8 {
		goto v
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bn + 1
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))))
	*(*uint8)(unsafe.Add(a, uint32(bn+dn))) = uint8(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = uint16(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	bo = dq + -8
	goto u
w:
	f = bp
	goto x
z:
	bs = 3
	goto A
m:
	return 1
ab:
	if bv < 8 {
		goto ad
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bA + 1
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[113]))))
	*(*uint8)(unsafe.Add(a, uint32(bA+dH))) = uint8(dI)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[113]))) = uint16(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	bB = dK + -8
	goto ac
ae:
	g = bC
	goto af
}
func Fn8962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bl, b, S, bm, T, k, r, bn, bo, s, y, l, U, z, V, W int32
	var A, X, Y, Z, v, d, bp, aa, ab, ac, ad, ae, j, af, ag, ah int32
	var ai, aj, ak, al, am, an, B, bq, u, t, ao, ap, br, C, bs, bt int32
	var D, bu, bv, bw, bx, aq, by, bz, bA, bB, bC, bD, ar, bE, as, bF int32
	var bG, bH, E, at, au, av, e, bI, bJ, F, bK, bL, aw, bM, ax, bN int32
	var ay, bO, bP, bQ, bR, g, p, az, aA, bS, aB, aC, aD, G, H, aE int32
	var I, aF, aG, aH, bT, bU, bV, aI, aJ, aK, aL, aM, bW, bX, bY, bZ int32
	var aN, b0, b1, b2, b3, b4, b5, b6, h, n, aO, aP, b7, b8, aQ, b9 int32
	var ca, cb, aR, aS, aT, aU, aV, aW, cc, cd, aX, ce, cf, cg, ch, ci int32
	var cj, i, o, aY, aZ, ck, cl, a0, cm, cn, co, a1, a2, a3, a4, a5 int32
	var a6, cp, cq, a7, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, a8 int32
	var cC, cD, cE, J, cF, cG, cH, f, cI, w, K, cJ, cK, a9, ba, cL int32
	var cM, cN, L, N, cO, cP, cQ, cR, O, q, cS, bb, cT, cU, cV, bc int32
	var cW, bd, cX, cY, be, cZ, c0, c1, c2, c, c3, P int32
	var bf, bg, bh, Q, bi, c4, R, x int64
	var bj, c5, bk float32
	_, _, _, _ = bu, bX, cd, cq
	bl = m.G0
	b = bl - 48
	m.G0 = b
	S = l0 + 296
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	k = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	r = k + 104
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if bn != 0 {
		goto l
	}
	bo = Fn8878(m, r)
	a = m.M
	if bo == 0 {
		P = T
		goto g
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	if uint32(l2) < uint32(l3) {
		goto m
	}
	c = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0+296))) = bm
	if l5 == 0 {
		P = c
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l5))) = c3
	P = c
g:
	m.G0 = b + 48
	return P
m:
	s = l0 + 468
	y = l0 + 456
	l = k + 116
	U = l1 + 64
	z = k + 112
	V = l1 + 56
	W = l0 + 464
	A = l0 + 472
	X = k + 128
	Y = k + 130
	Z = k + 131
	v = l0 + 636
	d = l2
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	bp = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aa = m.T0[bp].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, l3, b+40)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ac = 1
	ad = aa + 4
	if base.B2i32(uint32(ad) < 5)&int32(base.Ui32(int32(29))>>(uint(ad&255)%32)) != 0 {
		u = ac
		goto c
	}
	if l4 == 2 {
		u = ac
		goto c
	}
	ae = -1
	j = l0
n:
	af = ae + 1
	ag = *(*int32)(unsafe.Add(a, uint32(j+516)))
	if ag != 0 {
		ae = af
		j = ag
		goto n
	}
	ah = 0
	ai = base.B2i32(l4 == ah) & base.B2i32(l0 == j)
	if ai != 0 {
		goto o
	}
	aj = 568
p:
	bf = *(*int64)(unsafe.Add(a, uint32(j+aj)))
	ak = ab - d
	bg = base.I64_extend_i32_s(ak)
	if uint64(bg^-1) < uint64(bf) {
		u = ah
		goto c
	}
	al = j + 560
	am = j + 568
	if ai != 0 {
		goto q
	}
	an = am
r:
	*(*int64)(unsafe.Add(a, uint32(an))) = bf + bg
	bh = *(*int64)(unsafe.Add(a, uint32(am)))
	Q = *(*int64)(unsafe.Add(a, uint32(al)))
	bi = bh + Q
	if Q == 0 {
		goto s
	}
	bj = base.F32_div(base.F32_convert_i64_u(bi), base.F32_convert_i64_u(Q))
t:
	c4 = *(*int64)(unsafe.Add(a, uint32(j+584)))
	if uint64(bi) < uint64(c4) {
		B = 1
		goto u
	}
	c5 = *(*float32)(unsafe.Add(a, uint32(j+580)))
	B = base.F32_le(bj, c5)
u:
	bq = *(*int32)(unsafe.Add(a, uint32(j+576)))
	if uint32(bq) < 2 {
		u = B
		goto c
	}
	Fn8972(m, j, 17038680)
	a = m.M
	Fn8973(m, j, af, d, ab, ak, 7144, l4)
	a = m.M
	u = B
c:
	if u != 0 {
		goto v
	}
	t = l0
w:
	ao = *(*int32)(unsafe.Add(a, uint32(t+516)))
	if ao != 0 {
		t = ao
		goto w
	}
	ap = 43
	br = *(*int32)(unsafe.Add(a, uint32(t+576)))
	if br == 0 {
		c = ap
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(t+568)))
	x = *(*int64)(unsafe.Add(a, uint32(t+560)))
	if x == 0 {
		goto x
	}
	bk = base.F32_div(base.F32_convert_i64_u(R+x), base.F32_convert_i64_u(x))
y:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17035740
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(bk)
	C = 16
	*(*int64)(unsafe.Add(a, uint32(b+C))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bs = *(*int32)(unsafe.Add(a, _consts[91]))
	bt = m.G0
	D = bt - C
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	bu = Fn9572(m, bs, 16832426, b)
	a = m.M
	m.G0 = D + C
	c = ap
	goto a
z:
	c2 = Fn8969(m, l0, e, 0, 2)
	a = m.M
	c = c2
	goto a
v:
	switch aa + 4 {
	case 0:
		c = 0
		goto a
	case 1:
		goto A
	default:
	case 3:
		goto B
	case 4:
		goto C
	case 10, 13:
		goto D
	case 11:
		goto h
	case 14:
		goto E
	case 32:
		goto F
	}
	be = 23
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != cZ {
		c = be
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = be
	goto a
o:
	aj = 560
	goto p
q:
	an = al
	goto r
s:
	bj = base.F32_div(base.F32_convert_i64_u(bh+22), float32(22))
	goto t
x:
	bk = base.F32_div(base.F32_convert_i64_u(R+22), float32(22))
	goto y
e:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = c1
	goto b
G:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(c0)
	goto e
C:
	bd = 4
	cX = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != cX {
		c = bd
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = cY
	c = bd
	goto a
B:
	bc = 4
	cW = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != cW {
		c = bc
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = bc
	goto a
E:
	cH = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	f = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	if -1 < f {
		goto H
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != cI {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
I:
	c = 14
	goto a
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	if a8 != cC {
		J = a8
		goto i
	}
	cD = Fn8878(m, r)
	a = m.M
	if cD != 0 {
		goto J
	}
	c = 1
	goto a
A:
	cB = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + cB
	goto h
D:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if cu != 0 {
		goto j
	}
	cv = Fn8878(m, r)
	a = m.M
	if cv == 0 {
		goto K
	}
j:
	cw = *(*int32)(unsafe.Add(a, uint32(z)))
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	cy = m.T0[cx].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+44, ct, l, cw)
	a = m.M
	if uint32(cy) < 2 {
		goto L
	}
	cz = Fn8878(m, r)
	a = m.M
	if cz != 0 {
		goto j
	}
K:
	c = 1
	goto a
F:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+528))))
	if bv != 0 {
		goto M
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 == bw {
		goto N
	}
M:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + aq
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if by != 0 {
		goto k
	}
	bz = Fn8878(m, y)
	a = m.M
	if bz == 0 {
		goto O
	}
k:
	bA = *(*int32)(unsafe.Add(a, uint32(W)))
	bB = *(*int32)(unsafe.Add(a, uint32(V)))
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+44, bx-aq, s, bA)
	a = m.M
	if uint32(bC) < 2 {
		goto P
	}
	bD = Fn8878(m, y)
	a = m.M
	if bD != 0 {
		goto k
	}
O:
	c = 1
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = 10
	goto a
P:
	ar = 1
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if bE == 0 {
		c = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if as != bF {
		E = as
		goto Q
	}
	bG = Fn8878(m, y)
	a = m.M
	if bG == 0 {
		c = ar
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	E = bH
Q:
	at = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = E + at
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if av == au {
		c = at
		goto a
	}
	e = Fn8879(m, l0, k+132, av, 0)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if e == 0 {
		bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+130))))
		*(*uint8)(unsafe.Add(a, uint32(k+128))) = uint8(bJ)
		c = 0
		goto a
	}
	F = e + 32
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bK != 0 {
		goto R
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0+344)))
	if e != bL {
		goto S
	}
R:
	aw = 12
	bM = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != bM {
		c = aw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = aw
	goto a
S:
	ax = e + 16
	bN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bN == 0 {
		goto z
	}
	ay = l0 + 132
	bO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bO == 0 {
		goto G
	}
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bP)
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bQ)
	bR = m.G0
	g = bR - 48
	m.G0 = g
	p = l0
T:
	az = *(*int32)(unsafe.Add(a, uint32(p+516)))
	if az != 0 {
		p = az
		goto T
	}
	aA = p + 616
	bS = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = 1
	aC = bS + aB
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC
	aD = p + 620
	G = *(*int32)(unsafe.Add(a, uint32(aD)))
	H = G + aB
	*(*int32)(unsafe.Add(a, uint32(aD))) = H
	aE = p + 624
	I = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(H) <= uint32(I) {
		aG = I
		goto U
	}
	aF = I + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	aG = aF
U:
	aH = *(*int32)(unsafe.Add(a, uint32(p+628)))
	if aH == 0 {
		goto V
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(e+34))))
	bU = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(g+44))) = 7189
	*(*int32)(unsafe.Add(a, uint32(g+40))) = bU
	*(*int32)(unsafe.Add(a, uint32(g+36))) = 17031713
	*(*int32)(unsafe.Add(a, uint32(g+32))) = bV
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 17038680
	if bT != 0 {
		goto W
	}
	aI = 17031053
X:
	*(*int32)(unsafe.Add(a, uint32(g+28))) = aI
	aJ = base.B2i32(10 < G) & base.B2i32(aH == 1)
	if aJ != 0 {
		goto Y
	}
	aK = 17038680
Z:
	*(*int32)(unsafe.Add(a, uint32(g+24))) = aK
	aL = 16
	if aJ != 0 {
		goto aa
	}
	aM = G << 1
ab:
	*(*int32)(unsafe.Add(a, uint32(g+aL))) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	bW = *(*int32)(unsafe.Add(a, _consts[91]))
	bX = Fn9489(m, bW, 17038006, g)
	a = m.M
V:
	m.G0 = g + 48
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bY + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	aN = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	b2 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	b4 = m.T0[b3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bZ, aN, b0, b1, b2)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b5 + -1
	if b4 == aN {
		goto ac
	}
	b6 = m.G0
	h = b6 - 48
	m.G0 = h
	n = l0
ad:
	aO = *(*int32)(unsafe.Add(a, uint32(n+516)))
	if aO != 0 {
		n = aO
		goto ad
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n+628)))
	if aP == 0 {
		goto ae
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(n+616)))
	b8 = *(*int32)(unsafe.Add(a, uint32(n+624)))
	aQ = *(*int32)(unsafe.Add(a, uint32(n+620)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+34))))
	ca = *(*int32)(unsafe.Add(a, uint32(e+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h+44))) = 7201
	*(*int32)(unsafe.Add(a, uint32(h+40))) = ca
	*(*int32)(unsafe.Add(a, uint32(h+36))) = 16970228
	*(*int32)(unsafe.Add(a, uint32(h+32))) = cb
	*(*int32)(unsafe.Add(a, uint32(h+20))) = 17038680
	if b9 != 0 {
		goto af
	}
	aR = 17031053
ag:
	*(*int32)(unsafe.Add(a, uint32(h+28))) = aR
	aS = aQ + -1
	aT = base.B2i32(aP == 1) & base.B2i32(10 < aS)
	if aT != 0 {
		goto ah
	}
	aU = 17038680
ai:
	*(*int32)(unsafe.Add(a, uint32(h+24))) = aU
	aV = 16
	if aT != 0 {
		goto aj
	}
	aW = aS << 1
ak:
	*(*int32)(unsafe.Add(a, uint32(h+aV))) = aW
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	cc = *(*int32)(unsafe.Add(a, _consts[91]))
	cd = Fn9489(m, cc, 17038006, h)
	a = m.M
ae:
	aX = n + 620
	ce = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ce + -1
	m.G0 = h + 48
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(cf)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if cg != 0 {
		goto e
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = ci
	goto b
W:
	aI = 17031056
	goto X
Y:
	aK = 17031706
	goto Z
aa:
	aM = aL
	goto ab
ac:
	cj = m.G0
	i = cj - 48
	m.G0 = i
	o = l0
al:
	aY = *(*int32)(unsafe.Add(a, uint32(o+516)))
	if aY != 0 {
		o = aY
		goto al
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o+628)))
	if aZ == 0 {
		goto am
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o+616)))
	cl = *(*int32)(unsafe.Add(a, uint32(o+624)))
	a0 = *(*int32)(unsafe.Add(a, uint32(o+620)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e+34))))
	cn = *(*int32)(unsafe.Add(a, uint32(e+8)))
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(i+44))) = 7196
	*(*int32)(unsafe.Add(a, uint32(i+40))) = cn
	*(*int32)(unsafe.Add(a, uint32(i+36))) = 16970228
	*(*int32)(unsafe.Add(a, uint32(i+32))) = co
	*(*int32)(unsafe.Add(a, uint32(i+20))) = 17038680
	if cm != 0 {
		goto an
	}
	a1 = 17031053
ao:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = a1
	a2 = a0 + -1
	a3 = base.B2i32(aZ == 1) & base.B2i32(10 < a2)
	if a3 != 0 {
		goto ap
	}
	a4 = 17038680
aq:
	*(*int32)(unsafe.Add(a, uint32(i+24))) = a4
	a5 = 16
	if a3 != 0 {
		goto ar
	}
	a6 = a2 << 1
as:
	*(*int32)(unsafe.Add(a, uint32(i+a5))) = a6
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	cp = *(*int32)(unsafe.Add(a, _consts[91]))
	cq = Fn9489(m, cp, 17038006, i)
	a = m.M
am:
	a7 = o + 620
	cr = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cr + -1
	m.G0 = i + 48
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(e+32))) = uint8(cs)
	c = 21
	goto a
af:
	aR = 17031056
	goto ag
ah:
	aU = 17031706
	goto ai
aj:
	aW = aV
	goto ak
an:
	a1 = 17031056
	goto ao
ap:
	a4 = 17031706
	goto aq
ar:
	a6 = a5
	goto as
L:
	cA = *(*int32)(unsafe.Add(a, uint32(k+120)))
	if cA != 0 {
		goto e
	}
	c = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	cF = 10
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(cF)
	cG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = cG
	goto b
J:
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	J = cE
	goto i
H:
	w = b + 44
	K = 0
	if f < K {
		O = K
		goto f
	}
	if 127 < uint32(f) {
		goto at
	}
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(f)
	q = 1
d:
	cS = *(*int32)(unsafe.Add(a, uint32(z)))
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(q) <= uint32(cS-bb) {
		goto au
	}
	cT = Fn8878(m, r)
	a = m.M
	if cT != 0 {
		goto d
	}
	c = 1
	goto a
f:
	q = O
	goto d
at:
	if !(2047 < uint32(f)) {
		cJ = f&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(b+45))) = uint8(cJ)
		cK = int32(uint32(f)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cK)
		q = 2
		goto d
	}
	if !(65535 < uint32(f)) {
		a9 = 63
		ba = 128
		cL = f&a9 | ba
		*(*uint8)(unsafe.Add(a, uint32(b+46))) = uint8(cL)
		cM = int32(uint32(f)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cM)
		cN = int32(uint32(f)>>6)&a9 | ba
		*(*uint8)(unsafe.Add(a, uint32(b+45))) = uint8(cN)
		q = 3
		goto d
	}
	if 1114111 < uint32(f) {
		O = K
		goto f
	}
	L = 63
	N = 128
	cO = f&L | N
	*(*uint8)(unsafe.Add(a, uint32(b+47))) = uint8(cO)
	cP = int32(uint32(f)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cP)
	cQ = int32(uint32(f)>>6)&L | N
	*(*uint8)(unsafe.Add(a, uint32(b+46))) = uint8(cQ)
	cR = int32(uint32(f)>>12)&L | N
	*(*uint8)(unsafe.Add(a, uint32(b+45))) = uint8(cR)
	O = 4
	goto f
au:
	if q == 0 {
		goto av
	}
	base.MemoryCopy(m, bb, b+44, q)
av:
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cU + q
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = cV
	goto b
}
func Fn9132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, n, o, Y, u, d, h, K, L, N, aS, aT, aU, aV, Z, aW int32
	var aa, q, O, P, aX, ab, ac, ad, ae, s, aY, aZ, a0, af, Q, ag int32
	var ah, A, t, a1, a2, E, ai, aj, R, e, ak, a3, a4, a5, z, a6 int32
	var al, r, v, S, k, T, a7, a8, a9, ba, am, bb, an, ao, F, bc int32
	var ap, G, bd, aq, be, bf, ar, as, w, at, bg, bh, au, av, aw, bi int32
	var ax, ay, x, az, bj, bk, aA, aB, aC, p, H, U, bl, bm, bn, bo int32
	var aD, bp, aE, i, j, g, bq, br, I, V, aF, aG, y, bs, bt, bu int32
	var aH, B, l, aI, aJ, bv, bw, bx, aK, C, aL, J, by, W, bz, aM int32
	var aN, bA, bB, aO, bC, bD, bE, bF, aP, bG, D, X, aQ, b, c, f int32
	_ = bz
	aR = m.G0
	n = aR - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l1
	o = -1
	Y = l2 - l1
	if Y < 2 {
		f = o
		goto b
	}
	u = l0 + 72
	d = 0
	h = l1
	K = Y
	L = d
A:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	switch N + -216 {
	case 0, 1, 2, 3:
		goto m
	case 4, 5, 6, 7:
		b = d
		c = h
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto e
	case 39:
		goto B
	default:
	}
	if N != 0 {
		goto e
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u+aT))))
	switch aU + -6 {
	case 0:
		goto C
	case 1:
		goto m
	default:
		b = d
		c = h
	case 3, 4, 15:
		goto D
	case 8:
		Q = h
		goto n
	case 16, 18, 19, 20, 21:
		goto o
	case 17:
		goto E
	case 23:
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	f = b
b:
	m.G0 = n + 16
	return f
p:
	if 4 <= uint32(O) {
		b = d
		c = q
		goto a
	}
	f = -2
	goto b
F:
	if O != 2 {
		b = d
		c = q
		goto a
	}
	f = -2
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = D
	aQ = l2 - D
	if 1 < aQ {
		h = D
		K = aQ
		L = X
		goto A
	}
	f = o
	goto b
q:
	D = h + 4
	X = 1
	goto j
f:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[158]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bG = *(*int32)(unsafe.Add(a, uint32(bF<<5|int32(uint32(aP)>>3)&28)+uint32(_consts[159])))
	if int32(uint32(bG)>>(uint(aP)%32))&1 == 0 {
		b = d
		c = q
		goto a
	}
	goto q
G:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(u+bD))))
	switch bE + -6 {
	case 0:
		goto F
	case 1:
		goto p
	default:
		b = d
		c = q
		goto a
	case 16, 18:
		goto q
	case 23:
		goto f
	}
n:
	ag = 2
	ah = Q + ag
	if l2-ah < ag {
		f = o
		goto b
	}
	A = l2 + -4 - Q
	t = ah
H:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if a1 != 0 {
		b = d
		c = t
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u+a2))))
	if E&254 == 12 {
		goto I
	}
	if 21 < uint32(E) {
		b = d
		c = t
		goto a
	}
	if int32(1)<<(uint(E)%32)&2098688 == 0 {
		b = d
		c = t
		goto a
	}
	if 1 < A {
		A = A + -2
		t = t + 2
		goto H
	}
	f = o
	goto b
D:
	ab = 2
	ac = h + ab
	ad = l2 - ac
	if ad < ab {
		f = o
		goto b
	}
	ae = ad
	s = ac
J:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	if aY != 0 {
		b = d
		c = s
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u+aZ))))
	switch a0 + -9 {
	case 0, 1, 12:
		goto K
	default:
		b = d
		c = s
		goto a
	case 5:
		goto L
	}
E:
	if L == 0 {
		goto M
	}
	b = d
	c = h
	goto a
m:
	if 4 <= uint32(K) {
		b = d
		c = h
		goto a
	}
	f = -2
	goto b
C:
	if K != 2 {
		b = d
		c = h
		goto a
	}
	f = -2
	goto b
o:
	D = h + 2
	X = L
	goto j
e:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[160]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aW = *(*int32)(unsafe.Add(a, uint32(aV<<5|int32(uint32(Z)>>3)&28)+uint32(_consts[159])))
	if int32(uint32(aW)>>(uint(Z)%32))&1 != 0 {
		goto o
	}
	b = d
	c = h
	goto a
B:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(aS) <= 253 {
		goto e
	}
	b = d
	c = h
	goto a
M:
	aa = 2
	q = h + aa
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = q
	O = l2 - q
	if O < aa {
		f = o
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	switch P + -216 {
	case 0, 1, 2, 3:
		goto p
	case 4, 5, 6, 7:
		b = d
		c = q
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto f
	case 39:
		goto N
	default:
	}
	if P == 0 {
		goto G
	}
	goto f
N:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(aX) <= 253 {
		goto f
	}
	b = d
	c = q
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	Q = s
	goto n
K:
	af = ae + -2
	if 1 < af {
		ae = af
		s = s + 2
		goto J
	}
	f = o
	goto b
I:
	ai = 2
	aj = t + ai
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aj
	if A < ai {
		f = o
		goto b
	}
	R = A
	e = aj
O:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	switch ak + -216 {
	case 0, 1, 2, 3:
		z = 7
		goto g
	case 4, 5, 6, 7:
		goto P
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto k
	case 39:
		goto Q
	default:
	}
	if ak != 0 {
		goto k
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u+a3))))
	z = a4
g:
	if z == E {
		goto R
	}
	switch z {
	case 0, 1, 2, 8:
		b = d
		c = e
		goto a
	case 3:
		goto S
	default:
	case 6:
		goto T
	case 7:
		goto U
	}
	I = e + 2
r:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = I
	V = I
V:
	aF = l2 - V
	if 1 < aF {
		R = aF
		e = V
		goto O
	}
	f = o
	goto b
R:
	aG = 2
	y = e + aG
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	if l2-y < aG {
		f = o
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if bs != 0 {
		b = d
		c = y
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(u+bt))))
	switch bu + -9 {
	case 0, 1, 12:
		goto W
	case 2:
		aK = y
		goto s
	default:
		b = d
		c = y
		goto a
	case 8:
		C = y
		goto t
	}
k:
	z = 29
	goto g
Q:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(a5) <= 253 {
		goto k
	}
	z = 0
	goto g
P:
	z = 8
	goto g
S:
	al = 2
	r = e + al
	v = n + 12
	S = l2 - r
	if al <= S {
		goto X
	}
	g = -1
c:
	if g < 1 {
		goto Y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = bq
	goto V
U:
	if 4 <= uint32(R) {
		goto Z
	}
	f = -2
	goto b
T:
	if R == 2 {
		f = -2
		goto b
	}
	I = e + 3
	goto r
Z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if a6&252 != 220 {
		b = d
		c = e
		goto a
	}
	I = e + 4
	goto r
Y:
	if g != 0 {
		f = g
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b = d
	c = br
	goto a
X:
	k = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	switch T + -216 {
	case 0, 1, 2, 3:
		goto u
	case 4, 5, 6, 7:
		i = r
		j = k
		goto d
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto h
	case 39:
		goto aa
	default:
	}
	if T != 0 {
		goto h
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+a8+72))))
	switch a9 + -6 {
	case 0:
		goto ab
	case 1:
		goto u
	default:
		i = r
		j = k
	case 13:
		goto ac
	case 16, 18:
		goto v
	case 23:
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	g = j
	goto c
ad:
	p = an
	H = ao
ae:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	switch U + -216 {
	case 0, 1, 2, 3:
		goto w
	case 4, 5, 6, 7:
		i = p
		j = k
		goto d
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto i
	case 39:
		goto af
	default:
	}
	if U != 0 {
		goto i
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+bm))))
	switch bn + -6 {
	case 0:
		goto ag
	case 1:
		goto w
	default:
		i = p
		j = k
		goto d
	case 12:
		goto ah
	case 16, 18, 19, 20, 21:
		goto x
	case 23:
		goto i
	}
ac:
	F = e + 4
	if 2 <= l2-F {
		goto ai
	}
	g = -1
	goto c
u:
	if 4 <= uint32(S) {
		i = r
		j = k
		goto d
	}
	g = -2
	goto c
ab:
	if S != 2 {
		i = r
		j = k
		goto d
	}
	g = -2
	goto c
v:
	an = e + 4
	ao = l2 - an
	if 2 <= ao {
		goto ad
	}
	g = -1
	goto c
h:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[158]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bb = *(*int32)(unsafe.Add(a, uint32(ba<<5|int32(uint32(am)>>3)&28)+uint32(_consts[159])))
	if int32(uint32(bb)>>(uint(am)%32))&1 == 0 {
		i = r
		j = k
		goto d
	}
	goto v
aa:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32(a7) <= 253 {
		goto h
	}
	i = r
	j = k
	goto d
ai:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	if bc != 0 {
		*(*int32)(unsafe.Add(a, uint32(v))) = F
		g = 0
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ap != 120 {
		goto aj
	}
	G = e + 6
	if 2 <= l2-G {
		goto ak
	}
	g = -1
	goto c
aj:
	aw = l0 + 72
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aw+ap))))
	if bi == 25 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F
	g = 0
	goto c
ak:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	if bd != 0 {
		*(*int32)(unsafe.Add(a, uint32(v))) = G
		g = 0
		goto c
	}
	aq = l0 + 72
	be = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aq+be))))
	if bf&254 != 24 {
		*(*int32)(unsafe.Add(a, uint32(v))) = G
		g = 0
		goto c
	}
	ar = e + 8
	as = l2 - ar
	if !(2 <= as) {
		g = -1
		goto c
	}
	w = ar
	at = as
am:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if bg != 0 {
		i = w
		j = k
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(aq+bh))))
	if uint32(au+-24) < 2 {
		goto an
	}
	if au != 18 {
		i = w
		j = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 2
	g = 10
	goto c
ao:
	g = -1
	goto c
an:
	av = at + -2
	if 1 < av {
		w = w + 2
		at = av
		goto am
	}
	goto ao
al:
	ax = e + 6
	ay = l2 - ax
	if !(2 <= ay) {
		g = -1
		goto c
	}
	x = ax
	az = ay
ap:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if bj != 0 {
		i = x
		j = k
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(aw+bk))))
	if aA != 25 {
		goto aq
	}
	aB = 2
	aC = az + -2
	if aB <= aC {
		x = x + aB
		az = aC
		goto ap
	}
	g = -1
	goto c
aq:
	if aA != 18 {
		i = x
		j = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = x + 2
	g = 10
	goto c
ah:
	i = p + 2
	j = 9
	goto d
w:
	if 4 <= uint32(H) {
		i = p
		j = k
		goto d
	}
	g = -2
	goto c
ag:
	if H != 2 {
		i = p
		j = k
		goto d
	}
	g = -2
	goto c
ar:
	g = -1
	goto c
x:
	aE = H + -2
	if 1 < aE {
		p = p + 2
		H = aE
		goto ae
	}
	goto ar
i:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[160]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bp = *(*int32)(unsafe.Add(a, uint32(bo<<5|int32(uint32(aD)>>3)&28)+uint32(_consts[159])))
	if int32(uint32(bp)>>(uint(aD)%32))&1 == 0 {
		i = p
		j = k
		goto d
	}
	goto x
af:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32(bl) <= 253 {
		goto i
	}
	i = p
	j = k
	goto d
y:
	D = l + 2
	X = 0
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[158]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bC = *(*int32)(unsafe.Add(a, uint32(bB<<5|int32(uint32(aO)>>3)&28)+uint32(_consts[159])))
	if int32(uint32(bC)>>(uint(aO)%32))&1 == 0 {
		b = d
		c = l
		goto a
	}
	goto y
as:
	if B != 0 {
		b = d
		c = l
		goto a
	}
	f = -2
	goto b
z:
	if 4 <= uint32(B+2) {
		b = d
		c = l
		goto a
	}
	f = -2
	goto b
t:
	aL = 2
	J = C + aL
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	if l2-J < aL {
		f = o
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(C+3))))
	if by == 0 {
		goto at
	}
	b = d
	c = J
	goto a
s:
	b = 1
	c = aK + 2
	goto a
W:
	aH = e + 4
	if l2-aH < 2 {
		f = o
		goto b
	}
	B = l2 + -6 - e
	l = aH
au:
	aI = l + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if aJ == 0 {
		goto av
	}
	switch aJ + -216 {
	case 0, 1, 2, 3:
		goto z
	case 4, 5, 6, 7:
		b = d
		c = l
		goto a
	default:
		goto l
	case 39:
		goto aw
	}
av:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(u+bw))))
	switch bx + -6 {
	case 0:
		goto as
	case 1:
		goto z
	default:
		b = d
		c = l
		goto a
	case 3, 4, 15:
		goto ax
	case 5:
		aK = l
		goto s
	case 11:
		C = l
		goto t
	case 16, 18:
		goto y
	case 23:
		goto l
	}
aw:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 253 < uint32(bv) {
		b = d
		c = l
		goto a
	}
	goto l
ax:
	if 1 < B {
		B = B + -2
		l = l + 2
		goto au
	}
	f = o
	goto b
at:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	bz = base.B2i32(W == 62)
	if W == 62 {
		goto ay
	}
	aM = J
az:
	if W == 62 {
		goto aA
	}
	aN = 0
aB:
	b = aN
	c = aM
	goto a
ay:
	aM = C + 4
	goto az
aA:
	aN = 3
	goto aB
}
func Fn9160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, n, o, Z, u, d, h, K, L, N, aW, aX, aY, aZ, aa, ab int32
	var a0, ac, q, O, P, a1, ad, ae, af, ag, r, a2, a3, a4, ah, Q int32
	var ai, aj, A, s, a5, a6, E, ak, al, R, e, am, a7, a8, a9, z int32
	var ba, an, t, v, S, k, T, bb, bc, bd, be, ao, bf, ap, aq, F int32
	var bg, ar, G, bh, as, bi, bj, at, au, w, av, bk, bl, aw, ax, ay int32
	var bm, az, aA, x, aB, bn, bo, aC, aD, aE, p, H, U, bp, bq, br int32
	var bs, aF, aG, bt, aH, i, j, g, bu, bv, I, V, aI, aJ, y, bw int32
	var bx, by, aK, B, l, W, bz, bA, bB, aL, J, aM, C, bC, X, bD int32
	var aN, aO, bE, aP, aQ, bF, bG, bH, bI, aR, aS, bJ, D, Y, aT, b int32
	var c, f, aU int32
	_ = bD
	aV = m.G0
	n = aV - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l1
	o = -1
	Z = l2 - l1
	if Z < 2 {
		f = o
		goto b
	}
	u = l0 + 72
	d = 0
	h = l1
	K = Z
	L = d
A:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch N + -216 {
	case 0, 1, 2, 3:
		goto m
	case 4, 5, 6, 7:
		b = d
		c = h
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto e
	case 39:
		goto B
	default:
	}
	if N != 0 {
		goto e
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(u+aX))))
	switch aY + -6 {
	case 0:
		goto C
	case 1:
		goto m
	default:
		b = d
		c = h
	case 3, 4, 15:
		goto D
	case 8:
		Q = h
		goto n
	case 16, 18, 19, 20, 21:
		goto o
	case 17:
		goto E
	case 23:
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	f = b
b:
	m.G0 = n + 16
	return f
p:
	if 4 <= uint32(O) {
		b = d
		c = q
		goto a
	}
	f = -2
	goto b
F:
	if O != 2 {
		b = d
		c = q
		goto a
	}
	f = -2
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = D
	aT = l2 - D
	if 1 < aT {
		h = D
		K = aT
		L = Y
		goto A
	}
	f = o
	goto b
q:
	D = h + 4
	Y = 1
	goto j
f:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[158]))))
	aR = 3
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h+aR))))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI<<5|int32(uint32(aS)>>(uint(aR)%32))&28)+uint32(_consts[159])))
	if int32(uint32(bJ)>>(uint(aS)%32))&1 == 0 {
		b = d
		c = q
		goto a
	}
	goto q
G:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(u+bG))))
	switch bH + -6 {
	case 0:
		goto F
	case 1:
		goto p
	default:
		b = d
		c = q
		goto a
	case 16, 18:
		goto q
	case 23:
		goto f
	}
n:
	ai = 2
	aj = Q + ai
	if l2-aj < ai {
		f = o
		goto b
	}
	A = l2 + -4 - Q
	s = aj
H:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a5 != 0 {
		b = d
		c = s
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u+a6))))
	if E&254 == 12 {
		goto I
	}
	if 21 < uint32(E) {
		b = d
		c = s
		goto a
	}
	if int32(1)<<(uint(E)%32)&2098688 == 0 {
		b = d
		c = s
		goto a
	}
	if 1 < A {
		A = A + -2
		s = s + 2
		goto H
	}
	f = o
	goto b
D:
	ad = 2
	ae = h + ad
	af = l2 - ae
	if af < ad {
		f = o
		goto b
	}
	ag = af
	r = ae
J:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a2 != 0 {
		b = d
		c = r
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u+a3))))
	switch a4 + -9 {
	case 0, 1, 12:
		goto K
	default:
		b = d
		c = r
		goto a
	case 5:
		goto L
	}
E:
	if L == 0 {
		goto M
	}
	b = d
	c = h
	goto a
m:
	if 4 <= uint32(K) {
		b = d
		c = h
		goto a
	}
	f = -2
	goto b
C:
	if K != 2 {
		b = d
		c = h
		goto a
	}
	f = -2
	goto b
o:
	D = h + 2
	Y = L
	goto j
e:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[160]))))
	aa = 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h+aa))))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<5|int32(uint32(ab)>>3)&28)+uint32(_consts[159])))
	if int32(uint32(a0)>>(uint(ab)%32))&aa != 0 {
		goto o
	}
	b = d
	c = h
	goto a
B:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if uint32(aW) <= 253 {
		goto e
	}
	b = d
	c = h
	goto a
M:
	ac = 2
	q = h + ac
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = q
	O = l2 - q
	if O < ac {
		f = o
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch P + -216 {
	case 0, 1, 2, 3:
		goto p
	case 4, 5, 6, 7:
		b = d
		c = q
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto f
	case 39:
		goto N
	default:
	}
	if P == 0 {
		goto G
	}
	goto f
N:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	if uint32(a1) <= 253 {
		goto f
	}
	b = d
	c = q
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	Q = r
	goto n
K:
	ah = ag + -2
	if 1 < ah {
		ag = ah
		r = r + 2
		goto J
	}
	f = o
	goto b
I:
	ak = 2
	al = s + ak
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = al
	if A < ak {
		f = o
		goto b
	}
	R = A
	e = al
O:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch am + -216 {
	case 0, 1, 2, 3:
		z = 7
		goto g
	case 4, 5, 6, 7:
		goto P
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto k
	case 39:
		goto Q
	default:
	}
	if am != 0 {
		goto k
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u+a7))))
	z = a8
g:
	if z == E {
		goto R
	}
	switch z {
	case 0, 1, 2, 8:
		b = d
		c = e
		goto a
	case 3:
		goto S
	default:
	case 6:
		goto T
	case 7:
		goto U
	}
	I = e + 2
r:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = I
	V = I
V:
	aI = l2 - V
	if 1 < aI {
		R = aI
		e = V
		goto O
	}
	f = o
	goto b
R:
	aJ = 2
	y = e + aJ
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	if l2-y < aJ {
		f = o
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bw != 0 {
		b = d
		c = y
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(u+bx))))
	switch by + -9 {
	case 0, 1, 12:
		goto W
	case 2:
		aL = y
		goto s
	default:
		b = d
		c = y
		goto a
	case 8:
		J = y
		goto t
	}
k:
	z = 29
	goto g
Q:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if uint32(a9) <= 253 {
		goto k
	}
	z = 0
	goto g
P:
	z = 8
	goto g
S:
	an = 2
	t = e + an
	v = n + 12
	S = l2 - t
	if an <= S {
		goto X
	}
	g = -1
c:
	if g < 1 {
		goto Y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = bu
	goto V
U:
	if 4 <= uint32(R) {
		goto Z
	}
	f = -2
	goto b
T:
	if R == 2 {
		f = -2
		goto b
	}
	I = e + 3
	goto r
Z:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if ba&252 != 220 {
		b = d
		c = e
		goto a
	}
	I = e + 4
	goto r
Y:
	if g != 0 {
		f = g
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b = d
	c = bv
	goto a
X:
	k = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch T + -216 {
	case 0, 1, 2, 3:
		goto u
	case 4, 5, 6, 7:
		i = t
		j = k
		goto d
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto h
	case 39:
		goto aa
	default:
	}
	if T != 0 {
		goto h
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bc+72))))
	switch bd + -6 {
	case 0:
		goto ab
	case 1:
		goto u
	default:
		i = t
		j = k
	case 13:
		goto ac
	case 16, 18:
		goto v
	case 23:
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	g = j
	goto c
ad:
	p = ap
	H = aq
ae:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch U + -216 {
	case 0, 1, 2, 3:
		goto w
	case 4, 5, 6, 7:
		i = p
		j = k
		goto d
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		goto i
	case 39:
		goto af
	default:
	}
	if U != 0 {
		goto i
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+bq))))
	switch br + -6 {
	case 0:
		goto ag
	case 1:
		goto w
	default:
		i = p
		j = k
		goto d
	case 12:
		goto ah
	case 16, 18, 19, 20, 21:
		goto x
	case 23:
		goto i
	}
ac:
	F = e + 4
	if 2 <= l2-F {
		goto ai
	}
	g = -1
	goto c
u:
	if 4 <= uint32(S) {
		i = t
		j = k
		goto d
	}
	g = -2
	goto c
ab:
	if S != 2 {
		i = t
		j = k
		goto d
	}
	g = -2
	goto c
v:
	ap = e + 4
	aq = l2 - ap
	if 2 <= aq {
		goto ad
	}
	g = -1
	goto c
h:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[158]))))
	aU = 3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+aU))))
	bf = *(*int32)(unsafe.Add(a, uint32(be<<5|int32(uint32(ao)>>(uint(aU)%32))&28)+uint32(_consts[159])))
	if int32(uint32(bf)>>(uint(ao)%32))&1 == 0 {
		i = t
		j = k
		goto d
	}
	goto v
aa:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if uint32(bb) <= 253 {
		goto h
	}
	i = t
	j = k
	goto d
ai:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bg != 0 {
		*(*int32)(unsafe.Add(a, uint32(v))) = F
		g = 0
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	if ar != 120 {
		goto aj
	}
	G = e + 6
	if 2 <= l2-G {
		goto ak
	}
	g = -1
	goto c
aj:
	ay = l0 + 72
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ay+ar))))
	if bm == 25 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F
	g = 0
	goto c
ak:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bh != 0 {
		*(*int32)(unsafe.Add(a, uint32(v))) = G
		g = 0
		goto c
	}
	as = l0 + 72
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(as+bi))))
	if bj&254 != 24 {
		*(*int32)(unsafe.Add(a, uint32(v))) = G
		g = 0
		goto c
	}
	at = e + 8
	au = l2 - at
	if !(2 <= au) {
		g = -1
		goto c
	}
	w = at
	av = au
am:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bk != 0 {
		i = w
		j = k
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(as+bl))))
	if uint32(aw+-24) < 2 {
		goto an
	}
	if aw != 18 {
		i = w
		j = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 2
	g = 10
	goto c
ao:
	g = -1
	goto c
an:
	ax = av + -2
	if 1 < ax {
		w = w + 2
		av = ax
		goto am
	}
	goto ao
al:
	az = e + 6
	aA = l2 - az
	if !(2 <= aA) {
		g = -1
		goto c
	}
	x = az
	aB = aA
ap:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bn != 0 {
		i = x
		j = k
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ay+bo))))
	if aC != 25 {
		goto aq
	}
	aD = 2
	aE = aB + -2
	if aD <= aE {
		x = x + aD
		aB = aE
		goto ap
	}
	g = -1
	goto c
aq:
	if aC != 18 {
		i = x
		j = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = x + 2
	g = 10
	goto c
ah:
	i = p + 2
	j = 9
	goto d
w:
	if 4 <= uint32(H) {
		i = p
		j = k
		goto d
	}
	g = -2
	goto c
ag:
	if H != 2 {
		i = p
		j = k
		goto d
	}
	g = -2
	goto c
ar:
	g = -1
	goto c
x:
	aH = H + -2
	if 1 < aH {
		p = p + 2
		H = aH
		goto ae
	}
	goto ar
i:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[160]))))
	aF = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p+aF))))
	bt = *(*int32)(unsafe.Add(a, uint32(bs<<5|int32(uint32(aG)>>3)&28)+uint32(_consts[159])))
	if int32(uint32(bt)>>(uint(aG)%32))&aF == 0 {
		i = p
		j = k
		goto d
	}
	goto x
af:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	if uint32(bp) <= 253 {
		goto i
	}
	i = p
	j = k
	goto d
y:
	D = l + 2
	Y = 0
	goto j
l:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[158]))))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	aP = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l+aP))))
	bF = *(*int32)(unsafe.Add(a, uint32(bE<<5|int32(uint32(aQ)>>3)&28)+uint32(_consts[159])))
	if int32(uint32(bF)>>(uint(aQ)%32))&aP == 0 {
		b = d
		c = l
		goto a
	}
	goto y
as:
	if B != 0 {
		b = d
		c = l
		goto a
	}
	f = -2
	goto b
z:
	if 4 <= uint32(B+2) {
		b = d
		c = l
		goto a
	}
	f = -2
	goto b
t:
	aM = 2
	C = J + aM
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = C
	if l2-C < aM {
		f = o
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bC == 0 {
		goto at
	}
	b = d
	c = C
	goto a
s:
	b = 1
	c = aL + 2
	goto a
W:
	aK = e + 4
	if l2-aK < 2 {
		f = o
		goto b
	}
	B = l2 + -6 - e
	l = aK
au:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if W == 0 {
		goto av
	}
	switch W + -216 {
	case 0, 1, 2, 3:
		goto z
	case 4, 5, 6, 7:
		b = d
		c = l
		goto a
	default:
		goto l
	case 39:
		goto aw
	}
av:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(u+bA))))
	switch bB + -6 {
	case 0:
		goto as
	case 1:
		goto z
	default:
		b = d
		c = l
		goto a
	case 3, 4, 15:
		goto ax
	case 5:
		aL = l
		goto s
	case 11:
		J = l
		goto t
	case 16, 18:
		goto y
	case 23:
		goto l
	}
aw:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if 253 < uint32(bz) {
		b = d
		c = l
		goto a
	}
	goto l
ax:
	if 1 < B {
		B = B + -2
		l = l + 2
		goto au
	}
	f = o
	goto b
at:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(J+3))))
	bD = base.B2i32(X == 62)
	if X == 62 {
		goto ay
	}
	aN = C
az:
	if X == 62 {
		goto aA
	}
	aO = 0
aB:
	b = aO
	c = aN
	goto a
ay:
	aN = J + 4
	goto az
aA:
	aO = 3
	goto aB
}
func Fn9507(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l1
	e = Fn9572(m, 19926312, l0, l1)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn9522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	a := m.M
	var dy, l, P, dz, dA, bh, bi, Q, dB, dC, R, bj, n, S, T, bk int32
	var bl, o, U, V, dD, dE, bm, bn, W, dF, dG, X, bo, p, Y, Z int32
	var bp, bq, q, g, aa, dH, dI, br, bs, ab, dJ, dK, ac, bt, r, ad int32
	var ae, bu, bv, F, af, dL, dM, bw, bx, ag, dN, dO, ah, by, s, ai int32
	var aj, bz, bA, ak, bB, dP, bC, dQ, dR, dS, al, dT, dU, dV, dW, dX int32
	var am, an, ao, bD, bE, ap, dY, dZ, bF, bG, aq, d0, d1, ar, bH, t int32
	var as, at, bI, bJ, bK, au, av, aw, ax, d2, d3, bL, bM, ay, d4, d5 int32
	var az, bN, u, aA, aB, bO, bP, G, aC, b, h, bQ, bR, bS, bT, bU int32
	var aD, d6, d7, bV, bW, aE, d8, d9, aF, bX, v, aG, aH, bY, bZ, H int32
	var b0, b1, w, ea, b2, aI, eb, ec, b3, b4, aJ, ed, ee, aK, b5, x int32
	var aL, aM, b6, b7, I, b8, b9, ca, aN, ef, eg, cb, cc, aO, eh, ei int32
	var aP, cd, y, aQ, aR, ce, cf, J, aS, z, ej, cg, ch, aT, ek, el int32
	var ci, cj, aU, em, en, aV, ck, A, aW, aX, cl, cm, B, cn, c, d int32
	var eo, aY, ep, eq, co, cp, aZ, er, es, a0, cq, C, a1, a2, cr, cs int32
	var ct, et, eu, cu, D, ev int32
	var ew, a3, cv, cw, cx, cy, ex, a4, cz, cA, cB, cC, ey, a5, cD, cE int64
	var cF, cG, ez, a6, cH, cI, cJ, cK, a7, eA, cL, cM, eB, eC, a8, cN int64
	var cO, cP, cQ, a9, cR, cS, eD, ba, cT, cU, cV, cW, E, cX, cY, eE int64
	var bb, cZ, c0, c1, c2, K, c3, c4, c5, eF, bc, c6, c7, c8, c9, L int64
	var eG, bd, da, db, dc, dd, de, N, be, df, dg, eH, bf, dh, di, dj int64
	var dk, i, dl, j, dm, dn, O, do, dp, dq, dr, ds, eI, e, eJ, bg int64
	var dt, du, dv, dw, k, eK, dx, f int64
	_, _ = ea, ej
	dy = m.G0
	l = dy - 16
	m.G0 = l
	if 36 < uint32(l1) {
		goto e
	}
	if l1 == 1 {
		goto e
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if P == dz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P + 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	o = dA
y:
	if uint32(o+-9) < 5 {
		goto f
	}
	switch o + -32 {
	case 0:
		goto f
	default:
	case 11, 13:
		goto z
	}
	q = o
	g = 0
g:
	if base.B2i32(l1 != 0)&base.B2i32(l1 != 16) != 0 {
		goto h
	}
	if q != 48 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aa == dH {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa + 1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	F = dI
B:
	if F&-33 != 88 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if af == dL {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ak = dM
E:
	bB = 16
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[161]))))
	if uint32(dP) < uint32(bB) {
		b = bB
		h = ak
		goto d
	}
	a7 = 0
	eA = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if eA < a7 {
		goto F
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC + -1
	if l2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bC + -2
	f = a7
b:
	m.G0 = l + 16
	return f
c:
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if eK < 0 {
		goto G
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ev + -1
G:
	if uint64(k) < uint64(l3) {
		goto j
	}
	if D != 0 {
		goto k
	}
	if base.I32_wrap_i64(l3)&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 68
	f = l3 + -1
	goto b
a:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[161]))))
	if uint32(c) <= uint32(eo) {
		D = g
		k = e
		goto c
	}
H:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aY == ep {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY + 1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	ct = eq
J:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[161]))))
	if uint32(et) < uint32(c) {
		goto H
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = 68
	if l3&1 == 0 {
		goto K
	}
	cu = eu
L:
	D = cu
	k = l3
	goto c
d:
	if b&(b+-1) == 0 {
		goto M
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[161]))))
	if uint32(bQ) < uint32(b) {
		goto N
	}
	c = b
	d = h
	e = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[85])) = 28
	f = 0
	goto b
z:
	if o == 45 {
		goto O
	}
	U = 0
P:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if V == dD {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V + 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	q = dE
	g = U
	goto g
x:
	ew = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a3 = ew + base.I64_extend_i32_s(bh-bi)
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cv == 0 {
		goto R
	}
	if cv <= a3 {
		R = bh
		bj = bi
		goto S
	}
R:
	Q = Fn9478(m, l0)
	a = m.M
	if -1 < Q {
		goto T
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	R = dB
	bj = dC
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = a3 + base.I64_extend_i32_s(bj-R)
	bl = -1
U:
	o = bl
	goto y
T:
	cw = a3 + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cx == 0 {
		T = S
		goto l
	}
	cy = cx - cw
	if base.I64_extend_i32_s(S-n) <= cy {
		T = S
		goto l
	}
	T = n + base.I32_wrap_i64(cy)
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = T
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = cw + base.I64_extend_i32_s(bk-n)
	if uint32(bk) < uint32(n) {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(n+-1))) = uint8(Q)
V:
	bl = Q
	goto U
O:
	U = -1
	goto P
Q:
	ex = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a4 = ex + base.I64_extend_i32_s(bm-bn)
	cz = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cz == 0 {
		goto W
	}
	if cz <= a4 {
		X = bm
		bo = bn
		goto X
	}
W:
	W = Fn9478(m, l0)
	a = m.M
	if -1 < W {
		goto Y
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	X = dF
	bo = dG
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = a4 + base.I64_extend_i32_s(bo-X)
	bq = -1
Z:
	q = bq
	g = U
	goto g
Y:
	cA = a4 + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cB = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cB == 0 {
		Z = Y
		goto m
	}
	cC = cB - cA
	if base.I64_extend_i32_s(Y-p) <= cC {
		Z = Y
		goto m
	}
	Z = p + base.I32_wrap_i64(cC)
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = Z
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = cA + base.I64_extend_i32_s(bp-p)
	if uint32(bp) < uint32(p) {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(p+-1))) = uint8(W)
aa:
	bq = W
	goto Z
n:
	if am != 10 {
		b = am
		h = an
		goto d
	}
	ao = an + -48
	if 9 < uint32(ao) {
		aw = ao
		a9 = 0
		goto ab
	}
	bD = ao
	bE = 0
ac:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ap == dY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap + 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bK = dZ
ae:
	au = bE*10 + bD
	av = bK + -48
	if 9 < uint32(av) {
		goto af
	}
	if uint32(au) < 429496729 {
		bD = av
		bE = au
		goto ac
	}
af:
	aw = av
	a9 = base.I64_extend_i32_u(au)
ab:
	if 9 < uint32(aw) {
		D = g
		k = a9
		goto c
	}
	cR = a9 * 10
	cS = base.I64_extend_i32_u(aw)
ag:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ax == d2 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax + 1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	G = d3
ai:
	E = cR + cS
	aC = G + -48
	if 9 < uint32(aC) {
		goto aj
	}
	if uint64(E) < 1844674407370955162 {
		goto ak
	}
aj:
	if 9 < uint32(aC) {
		D = g
		k = E
		goto c
	}
	c = 10
	d = G
	e = E
	goto a
h:
	if l1 != 0 {
		goto al
	}
	al = 10
am:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[161]))))
	if uint32(dT) < uint32(al) {
		am = al
		an = q
		goto n
	}
	cM = 0
	eB = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if eB < cM {
		goto an
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dU + -1
an:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(dV - dW)
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dX
	*(*int32)(unsafe.Add(a, _consts[85])) = 28
	f = cM
	goto b
A:
	ey = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a5 = ey + base.I64_extend_i32_s(br-bs)
	cD = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cD == 0 {
		goto ao
	}
	if cD <= a5 {
		ac = br
		bt = bs
		goto ap
	}
ao:
	ab = Fn9478(m, l0)
	a = m.M
	if -1 < ab {
		goto aq
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ac = dJ
	bt = dK
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = a5 + base.I64_extend_i32_s(bt-ac)
	bv = -1
ar:
	F = bv
	goto B
aq:
	cE = a5 + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cF == 0 {
		ae = ad
		goto o
	}
	cG = cF - cE
	if base.I64_extend_i32_s(ad-r) <= cG {
		ae = ad
		goto o
	}
	ae = r + base.I32_wrap_i64(cG)
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ae
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = cE + base.I64_extend_i32_s(bu-r)
	if uint32(bu) < uint32(r) {
		goto as
	}
	*(*uint8)(unsafe.Add(a, uint32(r+-1))) = uint8(ab)
as:
	bv = ab
	goto ar
C:
	if l1 != 0 {
		am = l1
		an = F
		goto n
	}
	b = 8
	h = F
	goto d
D:
	ez = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a6 = ez + base.I64_extend_i32_s(bw-bx)
	cH = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cH == 0 {
		goto at
	}
	if cH <= a6 {
		ah = bw
		by = bx
		goto au
	}
at:
	ag = Fn9478(m, l0)
	a = m.M
	if -1 < ag {
		goto av
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ah = dN
	by = dO
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = a6 + base.I64_extend_i32_s(by-ah)
	bA = -1
aw:
	ak = bA
	goto E
av:
	cI = a6 + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cJ == 0 {
		aj = ai
		goto p
	}
	cK = cJ - cI
	if base.I64_extend_i32_s(ai-s) <= cK {
		aj = ai
		goto p
	}
	aj = s + base.I32_wrap_i64(cK)
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aj
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = cI + base.I64_extend_i32_s(bz-s)
	if uint32(bz) < uint32(s) {
		goto ax
	}
	*(*uint8)(unsafe.Add(a, uint32(s+-1))) = uint8(ag)
ax:
	bA = ag
	goto aw
i:
	cL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = cL
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(dQ - dR)
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dS
	f = cL
	goto b
F:
	if l2 != 0 {
		f = a7
		goto b
	}
	goto i
al:
	al = l1
	goto am
ad:
	eC = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a8 = eC + base.I64_extend_i32_s(bF-bG)
	cN = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cN == 0 {
		goto ay
	}
	if cN <= a8 {
		ar = bF
		bH = bG
		goto az
	}
ay:
	aq = Fn9478(m, l0)
	a = m.M
	if -1 < aq {
		goto aA
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = d0
	bH = d1
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ar
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = a8 + base.I64_extend_i32_s(bH-ar)
	bJ = -1
aB:
	bK = bJ
	goto ae
aA:
	cO = a8 + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cP = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cP == 0 {
		at = as
		goto q
	}
	cQ = cP - cO
	if base.I64_extend_i32_s(as-t) <= cQ {
		at = as
		goto q
	}
	at = t + base.I32_wrap_i64(cQ)
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = at
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = cO + base.I64_extend_i32_s(bI-t)
	if uint32(bI) < uint32(t) {
		goto aC
	}
	*(*uint8)(unsafe.Add(a, uint32(t+-1))) = uint8(aq)
aC:
	bJ = aq
	goto aB
aD:
	c = 10
	d = G
	e = E
	goto a
ah:
	eD = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ba = eD + base.I64_extend_i32_s(bL-bM)
	cT = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cT == 0 {
		goto aE
	}
	if cT <= ba {
		az = bL
		bN = bM
		goto aF
	}
aE:
	ay = Fn9478(m, l0)
	a = m.M
	if -1 < ay {
		goto aG
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	az = d4
	bN = d5
aF:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = ba + base.I64_extend_i32_s(bN-az)
	bP = -1
aH:
	G = bP
	goto ai
aG:
	cU = ba + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cV = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cV == 0 {
		aB = aA
		goto r
	}
	cW = cV - cU
	if base.I64_extend_i32_s(aA-u) <= cW {
		aB = aA
		goto r
	}
	aB = u + base.I32_wrap_i64(cW)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aB
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = cU + base.I64_extend_i32_s(bO-u)
	if uint32(bO) < uint32(u) {
		goto aI
	}
	*(*uint8)(unsafe.Add(a, uint32(u+-1))) = uint8(ay)
aI:
	bP = ay
	goto aH
ak:
	cX = E * 10
	cY = base.I64_extend_i32_u(aC)
	if uint64(cX) <= uint64(cY^-1) {
		cR = cX
		cS = cY
		goto ag
	}
	goto aD
N:
	b9 = 0
	ca = bQ
aJ:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aN == ef {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN + 1
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	J = eg
aL:
	aS = ca + b9*b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[161]))))
	ej = base.B2i32(uint32(b) <= uint32(z))
	if uint32(b) <= uint32(z) {
		goto aM
	}
	if uint32(aS) < 119304647 {
		b9 = aS
		ca = z
		goto aJ
	}
aM:
	de = base.I64_extend_i32_u(aS)
	if uint32(b) <= uint32(z) {
		c = b
		d = J
		e = de
		goto a
	}
	N = base.I64_extend_i32_u(b)
	cg = J
	be = de
	ch = z
aN:
	df = be * N
	dg = base.I64_extend_i32_u(ch) & 255
	if uint64(dg^-1) < uint64(df) {
		c = b
		d = cg
		e = be
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aT == ek {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aT + 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	B = el
aP:
	i = df + dg
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[161]))))
	if uint32(b) <= uint32(cn) {
		c = b
		d = B
		e = i
		goto a
	}
	dl = 0
	j = 32
	dm = int64(uint64(i) >> (uint(j) % 64))
	dn = int64(uint64(N) >> (uint(j) % 64))
	O = 4294967295
	do = i & O
	dp = N & O
	dq = do * dp
	dr = int64(uint64(dq)>>(uint(j)%64)) + do*dn
	ds = dr&O + dm*dp
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dl*N + dl*i + dm*dn + int64(uint64(dr)>>(uint(j)%64)) + int64(uint64(ds)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(l))) = ds<<(uint(j)%64) | dq&O
	eI = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if eI == 0 {
		cg = B
		be = i
		ch = cn
		goto aN
	}
	c = b
	d = B
	e = i
	goto a
M:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[161]))))
	if !(uint32(bR) < uint32(b)) {
		c = b
		d = h
		e = 0
		goto a
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(b*23)>>5)&7)+uint32(_consts[162]))))
	bT = bR
	bU = 0
aQ:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aD == d6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD + 1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	H = d7
aS:
	b0 = bU << (uint(bS) % 32)
	b1 = int32(int64(bT) | int64(b0))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[161]))))
	ea = base.B2i32(uint32(b) <= uint32(w))
	if uint32(b) <= uint32(w) {
		goto aT
	}
	if uint32(b0) < 134217728 {
		bT = w
		bU = b1
		goto aQ
	}
aT:
	K = base.I64_extend_i32_u(b1)
	if uint32(b) <= uint32(w) {
		c = b
		d = H
		e = K
		goto a
	}
	c3 = base.I64_extend_i32_u(bS)
	c4 = int64(base.Ui64(int64(-1)) >> (uint(c3) % 64))
	if uint64(c4) < uint64(K) {
		c = b
		d = H
		e = K
		goto a
	}
	b2 = w
	c5 = K
aU:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aI == eb {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI + 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	I = ec
aW:
	L = c5<<(uint(c3)%64) | base.I64_extend_i32_u(b2)&255
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[161]))))
	if uint32(b) <= uint32(b8) {
		c = b
		d = I
		e = L
		goto a
	}
	if uint64(L) <= uint64(c4) {
		b2 = b8
		c5 = L
		goto aU
	}
	c = b
	d = I
	e = L
	goto a
aR:
	eE = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bb = eE + base.I64_extend_i32_s(bV-bW)
	cZ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if cZ == 0 {
		goto aX
	}
	if cZ <= bb {
		aF = bV
		bX = bW
		goto aY
	}
aX:
	aE = Fn9478(m, l0)
	a = m.M
	if -1 < aE {
		goto aZ
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aF = d8
	bX = d9
aY:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aF
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bb + base.I64_extend_i32_s(bX-aF)
	bZ = -1
a0:
	H = bZ
	goto aS
aZ:
	c0 = bb + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if c1 == 0 {
		aH = aG
		goto s
	}
	c2 = c1 - c0
	if base.I64_extend_i32_s(aG-v) <= c2 {
		aH = aG
		goto s
	}
	aH = v + base.I32_wrap_i64(c2)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aH
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = c0 + base.I64_extend_i32_s(bY-v)
	if uint32(bY) < uint32(v) {
		goto a1
	}
	*(*uint8)(unsafe.Add(a, uint32(v+-1))) = uint8(aE)
a1:
	bZ = aE
	goto a0
aV:
	eF = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bc = eF + base.I64_extend_i32_s(b3-b4)
	c6 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if c6 == 0 {
		goto a2
	}
	if c6 <= bc {
		aK = b3
		b5 = b4
		goto a3
	}
a2:
	aJ = Fn9478(m, l0)
	a = m.M
	if -1 < aJ {
		goto a4
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aK = ed
	b5 = ee
a3:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aK
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bc + base.I64_extend_i32_s(b5-aK)
	b7 = -1
a5:
	I = b7
	goto aW
a4:
	c7 = bc + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if c8 == 0 {
		aM = aL
		goto t
	}
	c9 = c8 - c7
	if base.I64_extend_i32_s(aL-x) <= c9 {
		aM = aL
		goto t
	}
	aM = x + base.I32_wrap_i64(c9)
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aM
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = c7 + base.I64_extend_i32_s(b6-x)
	if uint32(b6) < uint32(x) {
		goto a6
	}
	*(*uint8)(unsafe.Add(a, uint32(x+-1))) = uint8(aJ)
a6:
	b7 = aJ
	goto a5
aK:
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = eG + base.I64_extend_i32_s(cb-cc)
	da = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if da == 0 {
		goto a7
	}
	if da <= bd {
		aP = cb
		cd = cc
		goto a8
	}
a7:
	aO = Fn9478(m, l0)
	a = m.M
	if -1 < aO {
		goto a9
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = eh
	cd = ei
a8:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aP
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bd + base.I64_extend_i32_s(cd-aP)
	cf = -1
ba:
	J = cf
	goto aL
a9:
	db = bd + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dc = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if dc == 0 {
		aR = aQ
		goto u
	}
	dd = dc - db
	if base.I64_extend_i32_s(aQ-y) <= dd {
		aR = aQ
		goto u
	}
	aR = y + base.I32_wrap_i64(dd)
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aR
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = db + base.I64_extend_i32_s(ce-y)
	if uint32(ce) < uint32(y) {
		goto bb
	}
	*(*uint8)(unsafe.Add(a, uint32(y+-1))) = uint8(aO)
bb:
	cf = aO
	goto ba
aO:
	eH = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = eH + base.I64_extend_i32_s(ci-cj)
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if dh == 0 {
		goto bc
	}
	if dh <= bf {
		aV = ci
		ck = cj
		goto bd
	}
bc:
	aU = Fn9478(m, l0)
	a = m.M
	if -1 < aU {
		goto be
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aV = em
	ck = en
bd:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bf + base.I64_extend_i32_s(ck-aV)
	cm = -1
bf:
	B = cm
	goto aP
be:
	di = bf + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if dj == 0 {
		aX = aW
		goto v
	}
	dk = dj - di
	if base.I64_extend_i32_s(aW-A) <= dk {
		aX = aW
		goto v
	}
	aX = A + base.I32_wrap_i64(dk)
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aX
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = di + base.I64_extend_i32_s(cl-A)
	if uint32(cl) < uint32(A) {
		goto bg
	}
	*(*uint8)(unsafe.Add(a, uint32(A+-1))) = uint8(aU)
bg:
	cm = aU
	goto bf
I:
	eJ = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bg = eJ + base.I64_extend_i32_s(co-cp)
	dt = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if dt == 0 {
		goto bh
	}
	if dt <= bg {
		a0 = co
		cq = cp
		goto bi
	}
bh:
	aZ = Fn9478(m, l0)
	a = m.M
	if -1 < aZ {
		goto bj
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a0 = er
	cq = es
bi:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bg + base.I64_extend_i32_s(cq-a0)
	cs = -1
bk:
	ct = cs
	goto J
bj:
	du = bg + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dv = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if dv == 0 {
		a2 = a1
		goto w
	}
	dw = dv - du
	if base.I64_extend_i32_s(a1-C) <= dw {
		a2 = a1
		goto w
	}
	a2 = C + base.I32_wrap_i64(dw)
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = a2
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = du + base.I64_extend_i32_s(cr-C)
	if uint32(cr) < uint32(C) {
		goto bl
	}
	*(*uint8)(unsafe.Add(a, uint32(C+-1))) = uint8(aZ)
bl:
	cs = aZ
	goto bk
K:
	cu = g
	goto L
j:
	dx = base.I64_extend_i32_s(D)
	f = k ^ dx - dx
	goto b
k:
	if uint64(k) <= uint64(l3) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = 68
	f = l3
	goto b
}
func Fn9581(m *base.Module, l0 int32) {
	a := m.M
	var Q, y, B, C, d, z, c, aK, h, aL, j, D, aM, aN, r, R int32
	var S, T, U, V, k, s, E, t, W, X, Y, Z, f, aa, ab, aO int32
	var aP, aQ, aR, F, G, e, b, p, aS, aT, aU, ac, aV, ad, ae, aW int32
	var aX, A, u, l, H, aY, aZ, v, af, ag, ah, ai, aj, n, w, I int32
	var x, ak, al, g, am, an, a0, a1, a2, a3, J, K, i, L, ao, ap int32
	var aq, a4, N, ar, as, q, O, at, au, av, a5, P, o, a6, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, a7, a8, aH, aI, aJ int32
	_, _, _, _, _, _, _ = aM, aP, aT, aW, aY, a1, a7
	if l0 == 0 {
		goto c
	}
	Q = -8
	y = l0 + Q
	B = *(*int32)(unsafe.Add(a, uint32(l0+-4)))
	C = B & Q
	d = y + C
	if B&1 != 0 {
		e = C
		b = y
		goto a
	}
	if B&2 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = y - z
	aK = *(*int32)(unsafe.Add(a, _consts[163]))
	if uint32(c) < uint32(aK) {
		goto c
	}
	h = z + C
	aL = *(*int32)(unsafe.Add(a, _consts[164]))
	if c == aL {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(z) {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != D {
		goto m
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = aN & base.I32_rotl(int32(-2), int32(uint32(z)>>3))
	e = h
	b = c
a:
	if uint32(d) <= uint32(b) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&1 == 0 {
		goto c
	}
	if p&2 != 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, _consts[166]))
	if d != aS {
		goto o
	}
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = b
	aU = *(*int32)(unsafe.Add(a, _consts[167]))
	ac = aU + e
	*(*int32)(unsafe.Add(a, _consts[167])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aV = *(*int32)(unsafe.Add(a, _consts[164]))
	if b == aV {
		ad = 0
		*(*int32)(unsafe.Add(a, _consts[168])) = ad
		*(*int32)(unsafe.Add(a, _consts[164])) = ad
		return
	}
c:
	return
d:
	if r == 0 {
		e = h
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aO = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[169])))
	if c != aO {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[169]))) = f
	if f != 0 {
		goto f
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = aQ & base.I32_rotl(int32(-2), aa)
	e = h
	b = c
	goto a
q:
	f = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	e = h
	b = c
	goto a
k:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = 3
	if Y&Z != Z {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y & -2
	*(*int32)(unsafe.Add(a, _consts[168])) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 1
	return
l:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != c {
		R = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = R
		f = j
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if S == 0 {
		goto r
	}
	U = S
	V = c + 20
s:
	s = U
	t = V
	k = s
	E = t
g:
	W = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if W != 0 {
		s = W
		t = k + 20
		k = s
		E = t
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if X != 0 {
		s = X
		t = k + 16
		k = s
		E = t
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	f = k
	goto d
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T == 0 {
		goto q
	}
	U = T
	V = c + 16
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = f
t:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G == 0 {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = f
	e = h
	b = c
	goto a
p:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aR != c {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = f
v:
	if f == 0 {
		e = h
		b = c
		goto a
	}
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = f
	goto v
h:
	if 255 < uint32(i) {
		goto w
	}
	L = i & 248
	ao = L + 19953856
	ap = *(*int32)(unsafe.Add(a, _consts[165]))
	aq = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	if ap&aq != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = int32(int64(ap) | int64(aq))
	N = ao
y:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[171]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u | 1
	if b != ae {
		i = u
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = u
	return
e:
	if v == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	a0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[169])))
	if d != a0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[169]))) = g
	if g != 0 {
		goto i
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = a2 & base.I32_rotl(int32(-2), am)
	goto b
A:
	g = 0
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	i = e
	goto h
o:
	ae = *(*int32)(unsafe.Add(a, _consts[164]))
	if d == ae {
		aW = 0
		*(*int32)(unsafe.Add(a, _consts[164])) = b
		aX = *(*int32)(unsafe.Add(a, _consts[168]))
		A = aX + e
		*(*int32)(unsafe.Add(a, _consts[168])) = A
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 1
		*(*int32)(unsafe.Add(a, uint32(b+A))) = A
		return
	}
	u = p&-8 + e
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(p) {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != H {
		goto C
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = aZ & base.I32_rotl(int32(-2), int32(uint32(p)>>3))
	goto b
B:
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l == d {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	g = l
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	goto b
D:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag == 0 {
		goto E
	}
	ai = ag
	aj = d + 20
F:
	w = ai
	x = aj
	n = w
	I = x
j:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ak != 0 {
		w = ak
		x = n + 20
		n = w
		I = x
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if al != 0 {
		w = al
		x = n + 16
		n = w
		I = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	g = n
	goto e
E:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ah == 0 {
		goto A
	}
	ai = ah
	aj = d + 16
	goto F
i:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = g
G:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = g
	goto b
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if a3 != d {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
I:
	if g == 0 {
		goto b
	}
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	goto I
w:
	if 16777215 < uint32(i) {
		q = 31
		goto J
	}
	ar = base.I32_clz(int32(uint32(i) >> 8))
	as = 1
	q = int32(uint32(i)>>(uint(38-ar)%32))&as | ar<<(uint(as)%32) ^ 62
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	O = q << 2
	at = *(*int32)(unsafe.Add(a, _consts[170]))
	au = int32(1) << (uint(q) % 32)
	if at&au != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[169]))) = b
	*(*int32)(unsafe.Add(a, _consts[170])) = int32(int64(at) | int64(au))
	ay = 8
	az = 24
	aA = O + 19954120
L:
	aC = ay
	aD = az
	aE = b
	aF = b
	aG = aA
M:
	*(*int32)(unsafe.Add(a, uint32(b+aD))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(b+aC))) = aE
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[172]))
	aH = -1
	aI = a8 + aH
	if aI != 0 {
		goto N
	}
	aJ = aH
O:
	*(*int32)(unsafe.Add(a, _consts[172])) = aJ
	goto c
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[171])))
	N = a4
	goto y
P:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	aC = 24
	aD = 8
	aE = 0
	aF = o
	aG = aB
	goto M
K:
	if q == 31 {
		goto Q
	}
	av = 25 - int32(uint32(q)>>1)
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[169])))
	P = i << (uint(av) % 32)
	o = a5
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a6&-8 == i {
		goto P
	}
	aw = o + int32(uint32(P)>>29)&4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if ax != 0 {
		P = P << 1
		o = ax
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aw+16))) = b
	ay = 8
	az = 24
	aA = o
	goto L
Q:
	av = 0
	goto R
N:
	aJ = aI
	goto O
}
func Fn9584(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, N, y, h, c, aw, j, A, ax, ay, q, O, P, Q, R, S int32
	var k, r, B, s, T, U, V, W, f, X, Y, az, aA, aB, aC, C int32
	var D, b, e, t, aD, aE, aF, Z, aG, aa, ab, aH, aI, z, u, l int32
	var E, aJ, aK, v, ac, ad, ae, af, ag, n, w, F, x, ah, ai, g int32
	var aj, ak, aL, aM, aN, aO, G, H, i, I, al, am, an, aP, J, ao int32
	var ap, p, K, aq, ar, as, aQ, L, o, aR, at, au, av int32
	_, _, _, _, _, _ = ax, aA, aE, aH, aJ, aM
	d = l0 + l1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N&1 != 0 {
		b = l0
		e = l1
		goto a
	}
	if N&2 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = y + l1
	c = l0 - y
	aw = *(*int32)(unsafe.Add(a, _consts[164]))
	if c == aw {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 255 < uint32(y) {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != A {
		goto m
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = ay & base.I32_rotl(int32(-2), int32(uint32(y)>>3))
	b = c
	e = h
a:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&2 != 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, _consts[166]))
	if d != aD {
		goto o
	}
	aE = 0
	*(*int32)(unsafe.Add(a, _consts[166])) = b
	aF = *(*int32)(unsafe.Add(a, _consts[167]))
	Z = aF + e
	*(*int32)(unsafe.Add(a, _consts[167])) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z | 1
	aG = *(*int32)(unsafe.Add(a, _consts[164]))
	if b == aG {
		aa = 0
		*(*int32)(unsafe.Add(a, _consts[168])) = aa
		*(*int32)(unsafe.Add(a, _consts[164])) = aa
		return
	}
e:
	return
c:
	if q == 0 {
		b = c
		e = h
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Y = X << 2
	az = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[169])))
	if c != az {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[169]))) = f
	if f != 0 {
		goto f
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = aB & base.I32_rotl(int32(-2), X)
	b = c
	e = h
	goto a
q:
	f = 0
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	b = c
	e = h
	goto a
k:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = 3
	if V&W != W {
		b = c
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V & -2
	*(*int32)(unsafe.Add(a, _consts[168])) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 1
	return
l:
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != c {
		O = *(*int32)(unsafe.Add(a, uint32(c)+8))
		*(*int32)(unsafe.Add(a, uint32(O)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
		f = j
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P == 0 {
		goto r
	}
	R = P
	S = c + 20
s:
	r = R
	s = S
	k = r
	B = s
g:
	T = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if T != 0 {
		r = T
		s = k + 20
		k = r
		B = s
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if U != 0 {
		r = U
		s = k + 16
		k = r
		B = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	f = k
	goto c
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Q == 0 {
		goto q
	}
	R = Q
	S = c + 16
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = f
t:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if D == 0 {
		b = c
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = f
	b = c
	e = h
	goto a
p:
	aC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aC != c {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = f
v:
	if f == 0 {
		b = c
		e = h
		goto a
	}
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = f
	goto v
h:
	if 255 < uint32(i) {
		goto w
	}
	I = i & 248
	al = I + 19953856
	am = *(*int32)(unsafe.Add(a, _consts[165]))
	an = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	if am&an != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = int32(int64(am) | int64(an))
	J = al
y:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u | 1
	if b != ab {
		i = u
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = u
	return
d:
	if v == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ak = aj << 2
	aL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[169])))
	if d != aL {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[169]))) = g
	if g != 0 {
		goto i
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, _consts[170])) = aN & base.I32_rotl(int32(-2), aj)
	goto b
A:
	g = 0
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	i = e
	goto h
o:
	ab = *(*int32)(unsafe.Add(a, _consts[164]))
	if d == ab {
		aH = 0
		*(*int32)(unsafe.Add(a, _consts[164])) = b
		aI = *(*int32)(unsafe.Add(a, _consts[168]))
		z = aI + e
		*(*int32)(unsafe.Add(a, _consts[168])) = z
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = z | 1
		*(*int32)(unsafe.Add(a, uint32(b+z))) = z
		return
	}
	u = t&-8 + e
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(t) {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != E {
		goto C
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[165]))
	*(*int32)(unsafe.Add(a, _consts[165])) = aK & base.I32_rotl(int32(-2), int32(uint32(t)>>3))
	goto b
B:
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l == d {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ac
	g = l
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	goto b
D:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ad == 0 {
		goto E
	}
	af = ad
	ag = d + 20
F:
	w = af
	x = ag
	n = w
	F = x
j:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ah != 0 {
		w = ah
		x = n + 20
		n = w
		F = x
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ai != 0 {
		w = ai
		x = n + 16
		n = w
		F = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	g = n
	goto d
E:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ae == 0 {
		goto A
	}
	af = ae
	ag = d + 16
	goto F
i:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = g
G:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if H == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = g
	goto b
z:
	aO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aO != d {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
I:
	if g == 0 {
		goto b
	}
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
	goto I
w:
	if 16777215 < uint32(i) {
		p = 31
		goto J
	}
	ao = base.I32_clz(int32(uint32(i) >> 8))
	ap = 1
	p = int32(uint32(i)>>(uint(38-ao)%32))&ap | ao<<(uint(ap)%32) ^ 62
J:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	K = p << 2
	aq = *(*int32)(unsafe.Add(a, _consts[170]))
	ar = int32(1) << (uint(p) % 32)
	if aq&ar != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[169]))) = b
	*(*int32)(unsafe.Add(a, _consts[170])) = int32(int64(aq) | int64(ar))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K + 19954120
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	return
x:
	aP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[171])))
	J = aP
	goto y
K:
	if p == 31 {
		goto L
	}
	as = 25 - int32(uint32(p)>>1)
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[169])))
	L = i << (uint(as) % 32)
	o = aQ
N:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aR&-8 == i {
		goto O
	}
	at = o + int32(uint32(L)>>29)&4
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if au != 0 {
		L = L << 1
		o = au
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(at+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	return
L:
	as = 0
	goto M
O:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	goto e
}
