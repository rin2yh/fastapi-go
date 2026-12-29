//go:build !arm64 && !amd64

package p63

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p62"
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
	c = Fn4698(m, l7, 36)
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
	b3 = Fn4137(m)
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
	cq = Fn4137(m)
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
	cC = Fn4137(m)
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
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20244784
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
		b4 = Fn4137(m)
		a = m.M
		e = 0
		goto c
	}
	W = V + 12
	q = Fn4698(m, b2, W)
	a = m.M
	if q != 0 {
		goto M
	}
	b5 = Fn4137(m)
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
		cr = Fn4137(m)
		a = m.M
		l = 0
		goto d
	}
	ag = af + 12
	t = Fn4698(m, cp, ag)
	a = m.M
	if t != 0 {
		goto X
	}
	cs = Fn4137(m)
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
	d = Fn4698(m, l7, 36)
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
		cD = Fn4137(m)
		a = m.M
		h = 0
		goto f
	}
	al = ak + 12
	u = Fn4698(m, l7, al)
	a = m.M
	if u != 0 {
		goto ah
	}
	cE = Fn4137(m)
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
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20244784
	bP = d
	goto ae
}
func Fn668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	ck = m.G0
	C = ck - 16
	m.G0 = C
	q = Fn507(m, l1)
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
	dr = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, dr, 16929258)
	a = m.M
	c = -1
a:
	m.G0 = b + 32
	return c
n:
	if Y != 20214992 {
		goto S
	}
	ac = -1
	bc = b + 28
	bd = b + 24
	G = b + 20
	be = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if be != 20198636 {
		goto T
	}
	ae = 1
U:
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	bf = ae
V:
	bg = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if bg != 20198636 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bf >> 31 & 2147483647
X:
	bh = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bh != 20198636 {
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
	da = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, da, 16946906)
	a = m.M
	c = -1
	goto a
K:
	aN = Fn1656(m, q)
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
	cn = *(*int32)(unsafe.Add(a, _consts[3]))
	co = Fn4118(m, aP, cn)
	a = m.M
	if co == cm {
		goto c
	}
	Fn4109(m, Z)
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
	Fn2144(m, q)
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
	cs = Fn4108(m, Z, aM, 16871016, C)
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
	Fn4147(m, 16960771, 604)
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
	cC = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, cC, 17038282)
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
	aY = Fn507(m, l2)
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
	Fn2144(m, l)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	c8 = Fn4103(m, c7, 16849620, b+16)
	a = m.M
	c = -1
	goto a
x:
	af = bi
	goto o
T:
	cD = Fn3784(m, be, G)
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
	cE = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, cE, 16875844)
	a = m.M
	af = -1
	goto o
y:
	bi = -1
	goto x
W:
	cF = Fn3784(m, bg, bc)
	a = m.M
	if cF == 0 {
		goto y
	}
	goto X
Y:
	cH = Fn3784(m, bh, bd)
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
	if ak == 20152128 {
		goto z
	}
	bl = 20152128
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
	if ar == 20158236 {
		o = L
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(K+72)))
	if cN != 0 {
		o = L
		goto b
	}
	cO = Fn2627(m, ar, 20158236)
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
	cR = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cR, 17038181)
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
	w = Fn862(m, 20152128, l2)
	a = m.M
	if w == 0 {
		c = ac
		goto a
	}
	as = Fn668(m, l0, l1, w)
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
	Fn2144(m, w)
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
	cW = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, cW, 16946906)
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
	c3 = Fn4137(m)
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
	cZ = Fn644(m, l0, cY+i)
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
	c4 = Fn644(m, l0, bz+i)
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
	df = *(*int32)(unsafe.Add(a, _consts[4]))
	dg = Fn4103(m, df, 16942424, b)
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
	de = Fn644(m, l0, bV-d)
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
	du = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, du, 16946906)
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
	dA = Fn4137(m)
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
	dx = Fn644(m, l0, dw+j)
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
	dB = Fn644(m, l0, ce+j)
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
func Fn1626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	b3 = m.G0
	w = b3 - 16
	m.G0 = w
	n = Fn507(m, l1)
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
	if N != 20214992 {
		goto I
	}
	aK = -1
	aL = b + 28
	aM = b + 24
	x = b + 20
	aN = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aN != 20198636 {
		goto J
	}
	Q = 1
K:
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	aO = Q
L:
	aP = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aP != 20198636 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = aO >> 31 & 2147483647
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if aQ != 20198636 {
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
	cr = Fn1574(m, l0, cp, cq, 0)
	a = m.M
	d = cr
	goto a
s:
	cf = Fn1621(m, l0, aJ, l2)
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
	aA = Fn1656(m, n)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[3]))
	b7 = Fn4118(m, aC, b6)
	a = m.M
	if b7 == b5 {
		goto d
	}
	Fn4109(m, O)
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
	Fn2144(m, n)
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
	cb = Fn4108(m, O, az, 16871016, w)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	c8 = Fn4103(m, c7, 16849677, b+16)
	a = m.M
	goto i
u:
	R = aR
	goto o
J:
	cg = Fn3784(m, aN, x)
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
	ch = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ch, 16875844)
	a = m.M
	R = -1
	goto o
v:
	aR = -1
	goto u
M:
	ci = Fn3784(m, aP, aL)
	a = m.M
	if ci == 0 {
		goto v
	}
	goto N
O:
	ck = Fn3784(m, aQ, aM)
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
	cG = Fn1569(m, l2, 0, cF)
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
	ao = Fn1574(m, l0, cT, cU, c)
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
	C = Fn2362(m, f<<2)
	a = m.M
	if C == 0 {
		cs = *(*int32)(unsafe.Add(a, _consts[0]))
		ct = Fn1132(m, cs)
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
	bh = Fn2364(m, cD, D<<2)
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
	Fn2144(m, ai)
	a = m.M
B:
	bl = bi + -1
	if bl != 0 {
		ah = ah + 4
		bi = bl
		goto aD
	}
	Fn2365(m, C)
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
	cE = Fn4137(m)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, bn, cJ, 16920368)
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
	if bp == 20187664 {
		goto aG
	}
	if bp != 20216096 {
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
	v = Fn571(m, l2)
	a = m.M
	if v != 0 {
		goto aI
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	cK = *(*int32)(unsafe.Add(a, _consts[5]))
	cL = Fn4121(m, bs, cK)
	a = m.M
	if cL == br {
		q = br
		goto b
	}
	cM = 0
	cN = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, bs, cN, 16936551)
	a = m.M
	G = cM
	goto l
aI:
	E = 0
	j = Fn1558(m, E)
	a = m.M
	if j == E {
		k = E
		goto c
	}
	F = Fn1575(m, j, v)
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
	Fn2144(m, v)
	a = m.M
	q = k
	goto b
C:
	Fn2144(m, by)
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
	Fn2144(m, c)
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
	cV = *(*int32)(unsafe.Add(a, _consts[4]))
	cW = Fn4103(m, cV, 16942490, b)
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
	K = Fn2362(m, g<<2)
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
	Fn2144(m, c)
	a = m.M
D:
	cX = *(*int32)(unsafe.Add(a, _consts[0]))
	cY = Fn1132(m, cX)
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
	Fn2144(m, aw)
	a = m.M
E:
	bY = bV + -1
	if bY != 0 {
		bV = bY
		av = av + 4
		goto aT
	}
aQ:
	Fn2365(m, K)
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
func Fn2230(m *base.Module, l0 int32, l1 int32) {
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
	if l0 == 17113984 {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	lW = *(*int64)(unsafe.Add(a, uint32(dZ)))
	*(*int64)(unsafe.Add(a, uint32(dZ))) = lW + 1
	is = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	ix = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[d0].(func(*base.Module, int32, int64, int32))(m, base.B2i32(l1 != d2), lX, ix)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(iy+8))) = uint8(d2)
t:
	iz = 0
	d3 = *(*int32)(unsafe.Add(a, _consts[9]))
	if d3 == iz {
		goto u
	}
	if d3 == 20203648 {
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
	iL = Fn12314(m)
	a = m.M
	cb = h + 40
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = aH & 3
	if cc != 1 {
		goto Z
	}
	iM = Fn12314(m)
	a = m.M
	cd = h + 40
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = aI & 3
	if ce != 1 {
		goto ab
	}
	iN = Fn12314(m)
	a = m.M
	cf = h + 40
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = aJ & 3
	if cg != 1 {
		goto ad
	}
	iO = Fn12314(m)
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
	et = Fn12373(m)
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
	iV = Fn12314(m)
	a = m.M
	cv = h + 40
ap:
	aO = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = aO & 3
	if cw != 1 {
		goto aq
	}
	iW = Fn12314(m)
	a = m.M
	cx = h + 40
ar:
	aP = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = aP & 3
	if cy != 1 {
		goto as
	}
	iX = Fn12314(m)
	a = m.M
	cz = h + 40
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = aQ & 3
	if cA != 1 {
		goto au
	}
	iY = Fn12314(m)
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
	i5 = Fn2223(m, aX, cO, cO)
	a = m.M
	if i5 == cO {
		goto aD
	}
	Fn2224(m, aX, 0)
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
	Fn2220(m, aX)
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
	eN = Fn12373(m)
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
	je = Fn2223(m, a3, cU, cU)
	a = m.M
	if je == cU {
		goto aP
	}
	Fn2224(m, a3, 0)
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
	Fn2220(m, a3)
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
	Fn2215(m, 21, 17058476, 0)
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
	j = 17113920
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
	j2 = Fn2274(m, c, dm)
	a = m.M
	ao = (c + -1) & -4194304
	fT = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	if fT != 0 {
		goto br
	}
	Fn2275(m, ao, dm)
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
	Fn2278(m, l0, J, kL+20)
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
	kO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[10])))
	if kO == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[10])))
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[10]))) = gY
	if H == gY {
		goto c
	}
	kP = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = kP
	l6 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[13])))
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
	kQ = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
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
	l8 = *(*int64)(unsafe.Add(a, _consts[15]))
	dV = l8 + -1073741824
	*(*int64)(unsafe.Add(a, _consts[15])) = dV
	l9 = *(*int64)(unsafe.Add(a, _consts[16]))
	bp = l9
bA:
	if dV <= bp {
		goto bB
	}
	kS = 0
	bq = *(*int64)(unsafe.Add(a, _consts[16]))
	if bq == bp {
		goto bC
	}
	g8 = bq
bD:
	*(*int64)(unsafe.Add(a, _consts[16])) = g8
	if bq != bp {
		bp = bq
		goto bA
	}
bB:
	kT = 0
	ma = *(*int64)(unsafe.Add(a, _consts[17]))
	dW = ma + -1073741824
	*(*int64)(unsafe.Add(a, _consts[17])) = dW
	mb = *(*int64)(unsafe.Add(a, _consts[18]))
	br = mb
bE:
	if dW <= br {
		goto H
	}
	kU = 0
	bs = *(*int64)(unsafe.Add(a, _consts[18]))
	if bs == br {
		goto bF
	}
	g9 = bs
bG:
	*(*int64)(unsafe.Add(a, _consts[18])) = g9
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
	Fn2260(m, J, J)
	a = m.M
	if 1 < uint32(l1) {
		goto i
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	g5 = b + 480
	if g5 == 20199488 {
		goto i
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b+488)))
	if hc == 0 {
		goto bH
	}
	kZ = 0
	mg = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, _consts[19])) = mg + hc
bH:
	k0 = 0
	hd = *(*int64)(unsafe.Add(a, _consts[20]))
	mh = *(*int64)(unsafe.Add(a, uint32(b+504)))
	*(*int64)(unsafe.Add(a, _consts[20])) = hd + mh
	mi = *(*int64)(unsafe.Add(a, uint32(b+496)))
	he = hd + mi
	mj = *(*int64)(unsafe.Add(a, _consts[21]))
	bx = mj
bI:
	if he <= bx {
		goto bJ
	}
	k1 = 0
	by = *(*int64)(unsafe.Add(a, _consts[21]))
	if by == bx {
		goto bK
	}
	hf = by
bL:
	*(*int64)(unsafe.Add(a, _consts[21])) = hf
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
	mk = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, _consts[22])) = mk + hg
bM:
	k3 = 0
	hh = *(*int64)(unsafe.Add(a, _consts[17]))
	ml = *(*int64)(unsafe.Add(a, uint32(b+528)))
	*(*int64)(unsafe.Add(a, _consts[17])) = hh + ml
	mm = *(*int64)(unsafe.Add(a, uint32(b+520)))
	hi = hh + mm
	mn = *(*int64)(unsafe.Add(a, _consts[18]))
	bz = mn
bN:
	if hi <= bz {
		goto bO
	}
	k4 = 0
	bA = *(*int64)(unsafe.Add(a, _consts[18]))
	if bA == bz {
		goto bP
	}
	hj = bA
bQ:
	*(*int64)(unsafe.Add(a, _consts[18])) = hj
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
	mo = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, _consts[23])) = mo + hk
bR:
	k6 = 0
	hl = *(*int64)(unsafe.Add(a, _consts[15]))
	mp = *(*int64)(unsafe.Add(a, uint32(b+552)))
	*(*int64)(unsafe.Add(a, _consts[15])) = hl + mp
	mq = *(*int64)(unsafe.Add(a, uint32(b+544)))
	hm = hl + mq
	mr = *(*int64)(unsafe.Add(a, _consts[16]))
	bB = mr
bS:
	if hm <= bB {
		goto bT
	}
	k7 = 0
	bC = *(*int64)(unsafe.Add(a, _consts[16]))
	if bC == bB {
		goto bU
	}
	hn = bC
bV:
	*(*int64)(unsafe.Add(a, _consts[16])) = hn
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
	ms = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, _consts[24])) = ms + ho
bW:
	hp = *(*int64)(unsafe.Add(a, uint32(b+568)))
	if hp == 0 {
		goto bX
	}
	k9 = 0
	mt = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, _consts[25])) = mt + hp
bX:
	hq = *(*int64)(unsafe.Add(a, uint32(b+576)))
	if hq == 0 {
		goto bY
	}
	la = 0
	mu = *(*int64)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, _consts[26])) = mu + hq
bY:
	lb = 0
	hr = *(*int64)(unsafe.Add(a, _consts[27]))
	mv = *(*int64)(unsafe.Add(a, uint32(b+592)))
	*(*int64)(unsafe.Add(a, _consts[27])) = hr + mv
	mw = *(*int64)(unsafe.Add(a, uint32(b+584)))
	hs = hr + mw
	mx = *(*int64)(unsafe.Add(a, _consts[28]))
	bD = mx
bZ:
	if hs <= bD {
		goto b0
	}
	lc = 0
	bE = *(*int64)(unsafe.Add(a, _consts[28]))
	if bE == bD {
		goto b1
	}
	ht = bE
b2:
	*(*int64)(unsafe.Add(a, _consts[28])) = ht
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
	my = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, _consts[29])) = my + hu
b3:
	le = 0
	hv = *(*int64)(unsafe.Add(a, _consts[30]))
	mz = *(*int64)(unsafe.Add(a, uint32(b+616)))
	*(*int64)(unsafe.Add(a, _consts[30])) = hv + mz
	mA = *(*int64)(unsafe.Add(a, uint32(b+608)))
	hw = hv + mA
	mB = *(*int64)(unsafe.Add(a, _consts[31]))
	bF = mB
b4:
	if hw <= bF {
		goto b5
	}
	lf = 0
	bG = *(*int64)(unsafe.Add(a, _consts[31]))
	if bG == bF {
		goto b6
	}
	hx = bG
b7:
	*(*int64)(unsafe.Add(a, _consts[31])) = hx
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
	mC = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, _consts[32])) = mC + hy
b8:
	lh = 0
	hz = *(*int64)(unsafe.Add(a, _consts[33]))
	mD = *(*int64)(unsafe.Add(a, uint32(b+640)))
	*(*int64)(unsafe.Add(a, _consts[33])) = hz + mD
	mE = *(*int64)(unsafe.Add(a, uint32(b+632)))
	hA = hz + mE
	mF = *(*int64)(unsafe.Add(a, _consts[34]))
	bH = mF
b9:
	if hA <= bH {
		goto ca
	}
	li = 0
	bI = *(*int64)(unsafe.Add(a, _consts[34]))
	if bI == bH {
		goto cb
	}
	hB = bI
cc:
	*(*int64)(unsafe.Add(a, _consts[34])) = hB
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
	mG = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, _consts[35])) = mG + hC
cd:
	lk = 0
	hD = *(*int64)(unsafe.Add(a, _consts[36]))
	mH = *(*int64)(unsafe.Add(a, uint32(b+664)))
	*(*int64)(unsafe.Add(a, _consts[36])) = hD + mH
	mI = *(*int64)(unsafe.Add(a, uint32(b+656)))
	hE = hD + mI
	mJ = *(*int64)(unsafe.Add(a, _consts[37]))
	bJ = mJ
ce:
	if hE <= bJ {
		goto cf
	}
	ll = 0
	bK = *(*int64)(unsafe.Add(a, _consts[37]))
	if bK == bJ {
		goto cg
	}
	hF = bK
ch:
	*(*int64)(unsafe.Add(a, _consts[37])) = hF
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
	mK = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[38])) = mK + hG
ci:
	ln = 0
	hH = *(*int64)(unsafe.Add(a, _consts[39]))
	mL = *(*int64)(unsafe.Add(a, uint32(b+688)))
	*(*int64)(unsafe.Add(a, _consts[39])) = hH + mL
	mM = *(*int64)(unsafe.Add(a, uint32(b+680)))
	hI = hH + mM
	mN = *(*int64)(unsafe.Add(a, _consts[40]))
	bL = mN
cj:
	if hI <= bL {
		goto ck
	}
	lo = 0
	bM = *(*int64)(unsafe.Add(a, _consts[40]))
	if bM == bL {
		goto cl
	}
	hJ = bM
cm:
	*(*int64)(unsafe.Add(a, _consts[40])) = hJ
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
	mO = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, _consts[41])) = mO + hK
cn:
	lq = 0
	hL = *(*int64)(unsafe.Add(a, _consts[42]))
	mP = *(*int64)(unsafe.Add(a, uint32(b+712)))
	*(*int64)(unsafe.Add(a, _consts[42])) = hL + mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b+704)))
	hM = hL + mQ
	mR = *(*int64)(unsafe.Add(a, _consts[43]))
	bN = mR
co:
	if hM <= bN {
		goto cp
	}
	lr = 0
	bO = *(*int64)(unsafe.Add(a, _consts[43]))
	if bO == bN {
		goto cq
	}
	hN = bO
cr:
	*(*int64)(unsafe.Add(a, _consts[43])) = hN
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
	mS = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, _consts[44])) = mS + hO
cs:
	hP = *(*int64)(unsafe.Add(a, uint32(b+728)))
	if hP == 0 {
		goto ct
	}
	lt = 0
	mT = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, _consts[45])) = mT + hP
ct:
	hQ = *(*int64)(unsafe.Add(a, uint32(b+736)))
	if hQ == 0 {
		goto cu
	}
	lu = 0
	mU = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, _consts[46])) = mU + hQ
cu:
	hR = *(*int64)(unsafe.Add(a, uint32(b+744)))
	if hR == 0 {
		goto cv
	}
	lv = 0
	mV = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, _consts[47])) = mV + hR
cv:
	hS = *(*int64)(unsafe.Add(a, uint32(b+752)))
	if hS == 0 {
		goto cw
	}
	lw = 0
	mW = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, _consts[48])) = mW + hS
cw:
	hT = *(*int64)(unsafe.Add(a, uint32(b+760)))
	if hT == 0 {
		goto cx
	}
	lx = 0
	mX = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, _consts[49])) = mX + hT
cx:
	hU = *(*int64)(unsafe.Add(a, uint32(b+768)))
	if hU == 0 {
		goto cy
	}
	ly = 0
	mY = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, _consts[50])) = mY + hU
cy:
	hV = *(*int64)(unsafe.Add(a, uint32(b+776)))
	if hV == 0 {
		goto cz
	}
	lz = 0
	mZ = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, _consts[51])) = mZ + hV
cz:
	hW = *(*int64)(unsafe.Add(a, uint32(b+784)))
	if hW == 0 {
		goto cA
	}
	lA = 0
	m0 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, _consts[52])) = m0 + hW
cA:
	hX = *(*int64)(unsafe.Add(a, uint32(b+792)))
	if hX == 0 {
		goto cB
	}
	lB = 0
	m1 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, _consts[53])) = m1 + hX
cB:
	hY = *(*int64)(unsafe.Add(a, uint32(b+800)))
	if hY == 0 {
		goto cC
	}
	lC = 0
	m2 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, _consts[54])) = m2 + hY
cC:
	hZ = *(*int64)(unsafe.Add(a, uint32(b+808)))
	if hZ == 0 {
		goto cD
	}
	lD = 0
	m3 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[55])) = m3 + hZ
cD:
	h0 = *(*int64)(unsafe.Add(a, uint32(b+816)))
	if h0 == 0 {
		goto cE
	}
	lE = 0
	m4 = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, _consts[56])) = m4 + h0
cE:
	h1 = *(*int64)(unsafe.Add(a, uint32(b+824)))
	if h1 == 0 {
		goto cF
	}
	lF = 0
	m5 = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, _consts[57])) = m5 + h1
cF:
	h2 = *(*int64)(unsafe.Add(a, uint32(b+832)))
	if h2 == 0 {
		goto cG
	}
	lG = 0
	m6 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, _consts[58])) = m6 + h2
cG:
	lH = 0
	h3 = *(*int64)(unsafe.Add(a, _consts[59]))
	m7 = *(*int64)(unsafe.Add(a, uint32(b+848)))
	*(*int64)(unsafe.Add(a, _consts[59])) = h3 + m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b+840)))
	h4 = h3 + m8
	m9 = *(*int64)(unsafe.Add(a, _consts[60]))
	bP = m9
cH:
	if h4 <= bP {
		goto cI
	}
	lI = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[60]))
	if bQ == bP {
		goto cJ
	}
	h5 = bQ
cK:
	*(*int64)(unsafe.Add(a, _consts[60])) = h5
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
	na = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, _consts[61])) = na + h6
cL:
	lK = 0
	h7 = *(*int64)(unsafe.Add(a, _consts[62]))
	nb = *(*int64)(unsafe.Add(a, uint32(b+872)))
	*(*int64)(unsafe.Add(a, _consts[62])) = h7 + nb
	nc = *(*int64)(unsafe.Add(a, uint32(b+864)))
	h8 = h7 + nc
	nd = *(*int64)(unsafe.Add(a, _consts[63]))
	bR = nd
cM:
	if h8 <= bR {
		goto cN
	}
	lL = 0
	bS = *(*int64)(unsafe.Add(a, _consts[63]))
	if bS == bR {
		goto cO
	}
	h9 = bS
cP:
	*(*int64)(unsafe.Add(a, _consts[63])) = h9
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
	ne = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, _consts[64])) = ne + ia
cQ:
	lN = 0
	ib = *(*int64)(unsafe.Add(a, _consts[65]))
	nf = *(*int64)(unsafe.Add(a, uint32(b+896)))
	*(*int64)(unsafe.Add(a, _consts[65])) = ib + nf
	ng = *(*int64)(unsafe.Add(a, uint32(b+888)))
	ic = ib + ng
	nh = *(*int64)(unsafe.Add(a, _consts[66]))
	bT = nh
cR:
	if ic <= bT {
		goto cS
	}
	lO = 0
	bU = *(*int64)(unsafe.Add(a, _consts[66]))
	if bU == bT {
		goto cT
	}
	id = bU
cU:
	*(*int64)(unsafe.Add(a, _consts[66])) = id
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
	ni = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, _consts[67])) = ni + ie
cV:
	lQ = 0
	ig = *(*int64)(unsafe.Add(a, _consts[68]))
	nj = *(*int64)(unsafe.Add(a, uint32(b+920)))
	*(*int64)(unsafe.Add(a, _consts[68])) = ig + nj
	nk = *(*int64)(unsafe.Add(a, uint32(b+912)))
	ih = ig + nk
	nl = *(*int64)(unsafe.Add(a, _consts[69]))
	bV = nl
cW:
	if ih <= bV {
		goto cX
	}
	lR = 0
	bW = *(*int64)(unsafe.Add(a, _consts[69]))
	if bW == bV {
		goto cY
	}
	ii = bW
cZ:
	*(*int64)(unsafe.Add(a, _consts[69])) = ii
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
	nm = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, _consts[70])) = nm + ij
c0:
	ik = *(*int64)(unsafe.Add(a, uint32(b+936)))
	if ik == 0 {
		goto c1
	}
	lT = 0
	nn = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, _consts[71])) = nn + ik
c1:
	il = *(*int64)(unsafe.Add(a, uint32(b+944)))
	if il == 0 {
		goto c2
	}
	lU = 0
	no = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, _consts[72])) = no + il
c2:
	im = *(*int64)(unsafe.Add(a, uint32(b+952)))
	if im == 0 {
		goto c3
	}
	lV = 0
	np = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, _consts[73])) = np + im
c3:
	dR = 0
c4:
	G = dR * 24
	dS = b + 2864 + G
	in = *(*int64)(unsafe.Add(a, uint32(dS)))
	if in == 0 {
		goto c5
	}
	nq = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[74]))) = nq + in
c5:
	io = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[75])))
	nr = *(*int64)(unsafe.Add(a, uint32(dS+16)))
	*(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[75]))) = io + nr
	ns = *(*int64)(unsafe.Add(a, uint32(dS+8)))
	ip = io + ns
	nt = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[76])))
	bX = nt
c6:
	if ip <= bX {
		goto c7
	}
	bY = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[76])))
	if bY == bX {
		goto c8
	}
	iq = bY
c9:
	*(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[76]))) = iq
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
	jl = Fn2223(m, a8, cY, cY)
	a = m.M
	if jl == cY {
		goto df
	}
	Fn2224(m, a8, 0)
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
	Fn2220(m, a8)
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
	d7 = base.B2i32(d6 == 20203648)
	if l1 != d4 {
		Z = d5
		aa = d7
		goto v
	}
	if d6 != 20203648 {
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
	aE = *(*int32)(unsafe.Add(a, _consts[77]))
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
	eg = Fn2237(m, g+8)
	a = m.M
	if eg == 0 {
		goto dl
	}
	eh = eg
dm:
	ei = 0
	iH = Fn2308(m, eh, l0, ei, ei, bZ+20)
	a = m.M
	ej = Fn2237(m, g+8)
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
	Fn2236(m, l0+28)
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
	iU = Fn12325(m, 20130276, cs, ac, cs)
	a = m.M
	m.G0 = ac + eu
	goto x
ak:
	*(*int32)(unsafe.Add(a, _consts[78])) = et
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
	Fn2221(m, aX)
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
	jb = Fn12325(m, 20130276, cR, af, cR)
	a = m.M
	m.G0 = af + eO
	goto A
aH:
	*(*int32)(unsafe.Add(a, _consts[78])) = eN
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
	Fn2221(m, a3)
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
	Fn2221(m, a8)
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
	Fn2273(m, bb, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	c5 = jw + 20
	jx = Fn2274(m, A, c5)
	a = m.M
	ah = (A + -1) & -4194304
	fe = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	if fe != 0 {
		goto dV
	}
	Fn2275(m, ah, c5)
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
		Fn2276(m, ah, c5)
		a = m.M
		B = s
		C = t
		goto d
	}
	Fn2277(m, ah, 0)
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
	Fn2215(m, 21, 17058476, 0)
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
	Fn2277(m, V, 1)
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
	l = 17113920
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
	kJ = Fn2274(m, d, dK)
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
	Fn2277(m, V, gW)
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
		Fn2215(m, 21, 17053793, 0)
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
	k = 17113920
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
	if uint32(R) < 20199488 {
		goto Q
	}
	if 20203648 <= uint32(R) {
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
	Fn2276(m, at, fV+20)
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
		Fn2276(m, ao, dm)
		a = m.M
		goto f
	}
	Fn2277(m, ao, 0)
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
		Fn2215(m, 21, 17053793, 0)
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
	Fn2275(m, V, dK)
	a = m.M
	goto N
et:
	Fn2276(m, V, dK)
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
	mc = *(*int64)(unsafe.Add(a, _consts[15]))
	dX = mc - base.I64_extend_i32_u(dO)
	*(*int64)(unsafe.Add(a, _consts[15])) = dX
	md = *(*int64)(unsafe.Add(a, _consts[16]))
	bt = md
fc:
	if dX <= bt {
		goto R
	}
	kW = 0
	bu = *(*int64)(unsafe.Add(a, _consts[16]))
	if bu == bt {
		goto fd
	}
	ha = bu
fe:
	*(*int64)(unsafe.Add(a, _consts[16])) = ha
	if bu != bt {
		bt = bu
		goto fc
	}
R:
	if aC == 0 {
		goto c
	}
	kX = 0
	me = *(*int64)(unsafe.Add(a, _consts[17]))
	dY = me - base.I64_extend_i32_u(aC)
	*(*int64)(unsafe.Add(a, _consts[17])) = dY
	mf = *(*int64)(unsafe.Add(a, _consts[18]))
	bv = mf
ff:
	if dY <= bv {
		goto c
	}
	kY = 0
	bw = *(*int64)(unsafe.Add(a, _consts[18]))
	if bw == bv {
		goto fg
	}
	hb = bw
fh:
	*(*int64)(unsafe.Add(a, _consts[18])) = hb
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
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2254(m, 17053646, d)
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
	b8 = *(*int64)(unsafe.Add(a, _consts[15]))
	ac = b8 - base.I64_extend_i32_u(ay<<15)
	*(*int64)(unsafe.Add(a, _consts[15])) = ac
	b9 = *(*int64)(unsafe.Add(a, _consts[16]))
	D = b9
v:
	if ac <= D {
		goto g
	}
	bG = 0
	E = *(*int64)(unsafe.Add(a, _consts[16]))
	if E == D {
		goto w
	}
	bf = E
x:
	*(*int64)(unsafe.Add(a, _consts[16])) = bf
	if E != D {
		D = E
		goto v
	}
g:
	bH = 0
	ca = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, _consts[45])) = ca + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Q == bH {
		goto h
	}
	az = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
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
	cb = *(*int64)(unsafe.Add(a, _consts[15]))
	bg = base.I64_extend_i32_u(P)
	ad = cb + bg
	*(*int64)(unsafe.Add(a, _consts[15])) = ad
	cc = *(*int64)(unsafe.Add(a, _consts[16]))
	F = cc
C:
	if ad <= F {
		goto D
	}
	bJ = 0
	G = *(*int64)(unsafe.Add(a, _consts[16]))
	if G == F {
		goto E
	}
	bh = G
F:
	*(*int64)(unsafe.Add(a, _consts[16])) = bh
	if G != F {
		F = G
		goto C
	}
D:
	bK = 0
	cd = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, _consts[23])) = cd + bg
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
	bQ = *(*int32)(unsafe.Add(a, _consts[79]))
	aJ = Fn12342(m, bQ, 1, z+8)
	a = m.M
	if aJ == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = aJ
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
	bY = *(*int32)(unsafe.Add(a, _consts[80]))
	if bY != 0 {
		goto L
	}
	Fn2216(m, 20205644)
	a = m.M
L:
	cj = int64(*(*int32)(unsafe.Add(a, _consts[81])))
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
	bV = Fn12324(m, 20130272, s)
	a = m.M
	cg = *(*int64)(unsafe.Add(a, _consts[82]))
	ch = *(*int64)(unsafe.Add(a, uint32(s)))
	bW = *(*int32)(unsafe.Add(a, _consts[83]))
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
func Fn2570(m *base.Module, l0 int32) {
	a := m.M
	var p, c, g, h, i, d, b, q, r, s, j, t, e, k, f, u int32
	var l, n, v, w, x, o, y, z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p != 20216096 {
		goto a
	}
	c = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h < 1 {
		e = g
		goto b
	}
	i = h
	d = l0 + 16
c:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto a
	}
	q = Fn4217(m, b)
	a = m.M
	if q == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if r != 20216096 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+-8)))
	if s != 0 {
		goto a
	}
d:
	j = i + -1
	if j != 0 {
		i = j
		d = d + 4
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	e = t
b:
	k = -4
	f = l0 + k
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	l = u & k
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	n = e + 4
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = v&3 | l
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = *(*int32)(unsafe.Add(a, _consts[84]))
	o = x + 3824
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y + -1
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z & 1
a:
	return
}
func Fn2983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if bs != 20189268 {
		goto w
	}
	I = 0
	bt = Fn1682(m, l1, I, l0, I, I)
	a = m.M
	e = bt
a:
	m.G0 = b + 128
	return e
v:
	K = -1
	bH = Fn2980(m, l1, l2, l3, l4, b+8, 100, 62)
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
	cD = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(i+-33) < 95 {
		goto z
	}
	bn = 17044872
A:
	cE = Fn4103(m, cD, bn, b)
	a = m.M
	e = K
	goto a
w:
	c = Fn2152(m, l1)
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
	Fn2144(m, c)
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
	Fn3044(m, bF, av, c, aw, k)
	a = m.M
	ax = l0 + 20
	bG = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bG + k
	ay = aw
	goto q
p:
	au = -1
	bD = Fn2996(m, l0, k, J)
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
	A = Fn562(m, l1)
	a = m.M
	if A == 0 {
		e = K
		goto a
	}
	Y = Fn2987(m, A, b+8, l0)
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
	Fn2144(m, A)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bJ, 16869250)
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
	Fn2144(m, F)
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
	Fn2144(m, G)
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
	Fn2144(m, H)
	a = m.M
j:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn2365(m, cA)
	a = m.M
	e = g
	goto a
T:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bK != 0 {
		bL = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, bL, 16869300)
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
	if b3 != 20189268 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l != 10 {
		goto X
	}
	L = 0
	b5 = Fn1682(m, l1, L, l0, L, L)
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
	cm = Fn3075(m, 46)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	a3 = 44
	if q == a3 {
		goto ac
	}
	a4 = 95
ad:
	a5 = Fn3075(m, a4)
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
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 17063711
f:
	ct = Fn2208(m, 7)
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
	z = Fn2985(m, b+72, a0, a2, E, E+a1, aY, bc, bc, b+48, b+8, b+124)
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
	cz = Fn2986(m, l0, b+72, p, E, p, aZ, cy, b+48, base.B2i32(i == 88))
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
	Fn2144(m, p)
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
		bN = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, bN, 17048831)
		a = m.M
		g = n
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bO != 0 {
		bP = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, bP, 17048882)
		a = m.M
		g = n
		goto b
	}
	bQ = m.G0
	C = bQ - 16
	m.G0 = C
	d = Fn1653(m, l1, C+12)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bR == 0 {
		goto ah
	}
	bS = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bS, 16900847)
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
	bX = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bX, 17038727)
	a = m.M
	j = bW
d:
	if j != 0 {
		goto am
	}
	g = -1
	goto b
u:
	bV = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bV, 17038697)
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
	aE = d<<5 + 20301252
ar:
	j = aE
	goto d
ap:
	h = Fn3042(m, 1, d)
	a = m.M
	if h != 0 {
		goto as
	}
	j = 0
	goto d
aq:
	aE = d*24 + 20302276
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
	b9 = Fn1682(m, l1, w+12, O, O, O)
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
	b6 = Fn1683(m, l1, l, b4, N, l0, N, N)
	a = m.M
	aK = b6
	goto Y
aA:
	P = 0
	ca = Fn1683(m, l1, l, 1, w+12, P, P, P)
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
	cr = Fn3075(m, 46)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = cr
	a8 = Fn2208(m, 7)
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
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 17136061
	goto f
ae:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 17063709
	goto f
aa:
	a7 = Fn12546(m)
	a = m.M
	co = Fn5255(m, a7, y, b+52)
	a = m.M
	if co < 0 {
		r = -1
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	X = Fn2368(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+64))) = X
	if X != 0 {
		goto aU
	}
	cq = Fn4137(m)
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
	cx = Fn2996(m, l0, z, bd)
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
	bn = 17044927
	goto A
}
func Fn3079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[84]))
	ba = Fn4789(m, A)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	if bb == a9 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[85])))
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
	be = Fn12679(m, l2, 16999566)
	a = m.M
	if be == 0 {
		goto e
	}
	bf = Fn12679(m, l2, 16999446)
	a = m.M
	if bf == 0 {
		goto e
	}
	bg = Fn12679(m, l2, 16897990)
	a = m.M
	if bg == 0 {
		goto e
	}
	v = Fn3792(m, l2)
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
	c = 20275416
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
	bh = Fn12679(m, l3, 16798100)
	a = m.M
	if bh == 0 {
		goto b
	}
	bi = Fn12679(m, l3, 16916140)
	a = m.M
	if bi == 0 {
		goto b
	}
	bj = Fn12679(m, l3, 16936858)
	a = m.M
	if bj == 0 {
		goto b
	}
	bk = Fn12679(m, l3, 16918738)
	a = m.M
	if bk == 0 {
		goto b
	}
	bl = Fn12679(m, l3, 16809078)
	a = m.M
	if bl == 0 {
		goto b
	}
	w = Fn3805(m, l3)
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
	Fn2144(m, v)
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
	Fn2144(m, w)
	a = m.M
	goto b
t:
	if l2 == 0 {
		V = 0
		bm = Fn3050(m, l0, l1, base.B2i32(l3 == V), l3, V)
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
	bV = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, bV, 16913812)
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
	bY = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bY, 16986526)
	a = m.M
	h = bX
k:
	if h == 0 {
		c = o
		goto a
	}
	u = Fn3800(m, l2, 17039843)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[5]))
	b7 = Fn4103(m, b6, 16843272, b)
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
	Fn2144(m, d)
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
	Fn2144(m, h)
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
	bn = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[86])))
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
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[87]))))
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
	bF = Fn3082(m, l0, l1, l3)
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
	bC = Fn3081(m, l0, l1, l3, al, al)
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
	bz = Fn3080(m, l0, l1, l3, ai, ai)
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
	bw = Fn3050(m, l0, l1, base.B2i32(l3 == af), l3, af)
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
	ao = an*24 + 20302276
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
	g = 20275416
d:
	if g != 0 {
		goto ae
	}
	c = 0
	goto a
X:
	ao = an<<5 + 20301252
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
	bL = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bL, 16786371)
	a = m.M
	g = bK
	goto d
an:
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bT, 16786321)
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
		bM = Fn4137(m)
		a = m.M
		g = bM
		goto d
	}
	f = Fn2372(m, t+n*(l1+1))
	a = m.M
	if f == 0 {
		bN = Fn4137(m)
		a = m.M
		g = bN
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20225472
	av = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < av {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = av + 1
ao:
	Fn2197(m, f)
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
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 16993976
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aC
	*(*int32)(unsafe.Add(a, uint32(b+48))) = -1 & aB
	aE = 0
	goto D
E:
	e = Fn4220(m, 20195516)
	a = m.M
	if e == 0 {
		h = 0
		goto k
	}
	K = 0
	aF = *(*int32)(unsafe.Add(a, _consts[84]))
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
	b2 = Fn1996(m, e, K)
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
	Fn2144(m, e)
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
	Fn2144(m, h)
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
	Fn2144(m, u)
	a = m.M
q:
	b3 = Fn3799(m, h, N, l2, l3)
	a = m.M
	d = b3
	goto G
r:
	Fn2144(m, d)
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
	O = 20275416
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
	a0 = 20275416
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
	p = a4*24 + 20302276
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
	p = a4<<5 + 20301252
	goto ay
}
func Fn3081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ao = 20275416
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
	as = 16936882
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
	ai = 17038564
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	bw = Fn3087(m, l2, b+4, as, ai, b+60, b+8, b+56, b+52, b, b+12, b+16)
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
	Fn2144(m, K)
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
	Fn2144(m, J)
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
	Fn2144(m, P)
	a = m.M
	l = w
	goto b
m:
	a8 = Fn2996(m, b+16, U, 127)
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
	Fn2144(m, A)
	a = m.M
h:
	goto c
x:
	if uint32(T+6) < 7 {
		goto e
	}
	goto m
y:
	as = 16928623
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
	Fn2144(m, L)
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
	Fn2144(m, N)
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
	Fn2144(m, f)
	a = m.M
k:
	by = Fn3036(m)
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
	br = Fn2996(m, b+16, 1, c)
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
	ai = 16962530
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
	ai = 17038621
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
	bB = Fn3040(m, a0)
	a = m.M
	O = bB
	goto l
Z:
	aX = Fn3041(m, f, ak)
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
	Fn2144(m, f)
	a = m.M
r:
	O = 0
	goto l
}
func Fn3095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bi = Fn1132(m, bh)
	a = m.M
	G = q
	H = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = G
	m.G0 = f + 16
	return H
B:
	as = 0
	b = Fn743(m, l2*3, as)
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
	Fn2144(m, E)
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
	Fn2144(m, F)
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
	Fn2144(m, C)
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
	Fn2144(m, D)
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
	Fn2144(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, _consts[84]))
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	if b4 != 0 {
		goto I
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89]))) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90]))) = b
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
	Fn2144(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, _consts[84]))
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[89])))
	if b2 != 0 {
		goto K
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[89]))) = 1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[90]))) = b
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
	Fn2144(m, g)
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
	bn = Fn12679(m, l4, 16798100)
	a = m.M
	if bn == 0 {
		P = aw
		goto l
	}
	bo = Fn12679(m, l4, 16918738)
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
	g = Fn3101(m, l4, f+12, 16999566, 16947580, l0, f+8, o, d, f+4)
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
	bK = Fn746(m, b, (o-af)*3)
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
	bp = Fn12679(m, l4, 16936858)
	a = m.M
	if bp == 0 {
		n = 3
		goto b
	}
	bq = Fn12679(m, l4, 16916140)
	a = m.M
	if bq == 0 {
		n = 4
		goto b
	}
	br = Fn12679(m, l4, 16936819)
	a = m.M
	if br == 0 {
		n = 5
		goto b
	}
	bs = Fn12679(m, l4, 16809078)
	a = m.M
	if bs == 0 {
		n = 6
		goto b
	}
	bt = Fn12679(m, l4, 16936836)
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
	bH = Fn3139(m, b, c, l0, e, d)
	a = m.M
	aq = bH
	goto s
U:
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bE + (d-e)*-3
	bF = Fn3138(m, b, c, l0, e, d)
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
	Fn3102(m, aS, 16999566, l0, o, d, 16947580)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 0 {
		goto ao
	}
	bR = Fn3806(m, aT)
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
	bV = Fn746(m, b, v)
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
	Fn2144(m, g)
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
	Fn2365(m, b)
	a = m.M
	goto t
r:
	goto J
I:
	Fn2365(m, b)
	a = m.M
	goto r
}
func Fn3153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bN = Fn3113(m, l0, l1, bM)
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
	Fn3234(m, l2, l3, a5)
	a = m.M
	bZ = Fn3235(m, l0, l1, a5)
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
	b1 = Fn3233(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	return b1
ag:
	b0 = m.G0
	w = b0 - 96
	m.G0 = w
	a6 = w + 8
	Fn3234(m, l2, l3, a6)
	a = m.M
	a7 = Fn3235(m, l0, l1, a6)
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
	ba = Fn3235(m, l0+Z<<1, l1-Z, w+8)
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
func Fn3689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = Fn4244(m, l1, l2, x, l3, 20232276, 1, 3, x, x, b+96)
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
	k = 20198636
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
	if k != 20198636 {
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
	a6 = Fn3778(m)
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
	Fn2144(m, aG)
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
	if N == 20193232 {
		goto i
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if b8&536870912 != 0 {
		goto i
	}
	bd = 20193232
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
	ca = *(*int32)(unsafe.Add(a, _consts[5]))
	cb = Fn4103(m, ca, 16973442, b+80)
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
	Fn2144(m, c)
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
	if J == 20198636 {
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
	aM = 20198636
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
	if q == 20198636 {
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
	z = 20198636
	q = V
	A = 0
	goto y
K:
	G = Fn3780(m, l)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, b7, 16986472)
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
	cg = *(*int32)(unsafe.Add(a, _consts[5]))
	ch = Fn4103(m, cg, 16855641, b)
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
	ci = Fn3781(m, L, c, bk)
	a = m.M
	if ci < bk {
		goto a
	}
	if g == 20198636 {
		goto af
	}
	O = g
ag:
	cj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cj != 20157512 {
		goto ah
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+64)))
	if w != 0 {
		goto ai
	}
	if O == 0 {
		goto aj
	}
	ck = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ck, 16800951)
	a = m.M
	goto a
af:
	O = 0
	goto ag
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	cR = Fn4103(m, cQ, 16939063, b+32)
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
	Fn2144(m, c)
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
	Fn2144(m, d)
	a = m.M
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bJ <= 1073741823 {
		goto ak
	}
	j = 20198636
	goto b
ah:
	if O == 0 {
		goto al
	}
	cz = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, cz, 16801076)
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
	cx = Fn5018(m, cw, 16959899, 16985065, bo)
	a = m.M
	m.G0 = ax + bp
	if cx < 0 {
		goto a
	}
	p = 0
	cy = Fn3762(m, f, c, d, p, p, p, p, p, p, p, g)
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
	ct = Fn5018(m, cs, 16959899, 16985065, bn)
	a = m.M
	m.G0 = aw + av
	if ct < 0 {
		goto a
	}
	cu = Fn3726(m, f, c, d)
	a = m.M
	i = cu
	goto d
ai:
	if O == 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if cl != 20216096 {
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
	if co != 20155656 {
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
	cp = *(*int32)(unsafe.Add(a, _consts[5]))
	cq = Fn4103(m, cp, 16939063, b+64)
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
	bs = Fn3114(m, f, e+60)
	a = m.M
	if bs == 0 {
		h = ay
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+60))
	P = cC
	D = bs
m:
	cJ = Fn12685(m, D)
	a = m.M
	if cJ == P {
		h = D
		goto c
	}
	bw = 0
	cK = *(*int32)(unsafe.Add(a, _consts[91]))
	Fn4116(m, cK, 16841304)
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
	Fn2144(m, Q)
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
	T = Fn4843(m, h, 0, 257, c, d, bC)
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
	Fn2144(m, U)
	a = m.M
	i = T
	goto d
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = 16959899
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16934547
	cL = *(*int32)(unsafe.Add(a, _consts[5]))
	cM = Fn4103(m, cL, 16799440, e)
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
	if az == 20152128 {
		goto as
	}
	cD = Fn2627(m, az, 20152128)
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
	cF = Fn516(m, f, e+16, aA)
	a = m.M
	if cF != 0 {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cI = Fn740(m, cG, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
	Fn515(m, e+16)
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
	bL = 20198636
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
func Fn3820(m *base.Module, l0 int32, l1 int32) int32 {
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
	I = *(*int32)(unsafe.Add(a, _consts[92]))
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
	aP = *(*int32)(unsafe.Add(a, _consts[93]))
	if aO == aP {
		goto p
	}
	cm = Fn2627(m, aO, aP)
	a = m.M
	if cm != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 16863775
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = l1
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[5]))
	cp = Fn4103(m, co, 16976946, i+32)
	a = m.M
	o = cn
f:
	m.G0 = i + 48
	if o == 0 {
		e = ci
		goto a
	}
	cy = Fn3821(m, o, b+60, b+56)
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
	Fn2144(m, o)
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
	*(*int32)(unsafe.Add(a, uint32(t))) = 16801820
	cB = *(*int32)(unsafe.Add(a, _consts[5]))
	cC = Fn4103(m, cB, 16797031, t)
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
	cI = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cI, 16907759)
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
	Fn2144(m, an)
	a = m.M
	e = am
a:
	m.G0 = b + 64
	return e
g:
	dU = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dV = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, dV, dU, l1)
	a = m.M
	e = 0
	goto a
K:
	de = 0
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = *(*int32)(unsafe.Add(a, _consts[94]))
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
	bL = *(*int32)(unsafe.Add(a, _consts[93]))
	if bK == bL {
		goto s
	}
	dh = Fn2627(m, bK, bL)
	a = m.M
	if dh != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 16863807
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = l1
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[5]))
	dk = Fn4103(m, dj, 16976946, l+32)
	a = m.M
	q = di
h:
	m.G0 = l + 48
	if q == 0 {
		e = de
		goto a
	}
	dt = Fn3821(m, q, b+60, b+56)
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
	Fn2144(m, q)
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
	*(*int32)(unsafe.Add(a, uint32(v))) = 16801820
	dv = *(*int32)(unsafe.Add(a, _consts[5]))
	dw = Fn4103(m, dv, 16797031, v)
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
	Fn2144(m, T)
	a = m.M
v:
	if c&-2048 != 55296 {
		goto u
	}
	if uint32(c) < 1114112 {
		goto ae
	}
	dG = 0
	dH = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, dH, 17038727)
	a = m.M
	s = dG
c:
	if s == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	dK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dK + b5
	cf = 17030149
	cg = 16
	ch = b + cg
	aI = 0
	dL = m.G0
	h = dL - cg
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = ch
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cf
	V = Fn4648(m, cf, aI)
	a = m.M
	if V < aI {
		W = aI
		goto k
	}
	if V != 0 {
		goto af
	}
	W = 20198636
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
	ab = base.B2i32(I == 20217688)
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
		*(*int32)(unsafe.Add(a, uint32(i))) = 16905009
		cq = 0
		cr = *(*int32)(unsafe.Add(a, _consts[5]))
		cs = Fn4103(m, cr, 16797031, i)
		a = m.M
		o = cq
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ct+87))))
	if cu&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = 16905009
		*(*int32)(unsafe.Add(a, uint32(i)+20)) = 16902900
		cv = 0
		cw = *(*int32)(unsafe.Add(a, _consts[5]))
		cx = Fn4103(m, cw, 16859100, i+16)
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
		*(*int32)(unsafe.Add(a, uint32(t)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(t)+20)) = 16902900
		cF = *(*int32)(unsafe.Add(a, _consts[5]))
		cG = Fn4103(m, cF, 16859100, t+16)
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
	Fn2144(m, p)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[5]))
	cR = Fn4103(m, cQ, 16944285, L)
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
	Fn2144(m, k)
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
	Fn2144(m, j)
	a = m.M
	goto g
R:
	if z == 0 {
		j = 20268832
		goto j
	}
	if !(uint32(z) < 2147483631) {
		cJ = 0
		cK = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, cK, 16928966)
		a = m.M
		j = cJ
		goto j
	}
	u = Fn2372(m, z+17)
	a = m.M
	if u == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20154224
	bg = *(*int32)(unsafe.Add(a, _consts[95]))
	if 1073741823 < bg {
		goto aI
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = bg + 1
aI:
	Fn2197(m, u)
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
	bh = Fn4137(m)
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
	Fn2144(m, as)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
	bE = 17030149
	at = 0
	da = m.G0
	g = da - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bE
	O = Fn4648(m, bE, at)
	a = m.M
	if O < at {
		P = at
		goto m
	}
	if O != 0 {
		goto aL
	}
	P = 20198636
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
		dc = Fn4649(m, g+8, g+4)
		a = m.M
		P = dc
		goto m
	}
	dd = Fn4650(m, g+8, g+4, 0, O)
	a = m.M
	P = dd
	goto m
X:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[5]))
	dT = Fn4103(m, dS, 16897213, b+32)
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
	ay = base.B2i32(Q == 20217688)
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
		*(*int32)(unsafe.Add(a, uint32(l))) = 16905009
		dl = 0
		dm = *(*int32)(unsafe.Add(a, _consts[5]))
		dn = Fn4103(m, dm, 16797031, l)
		a = m.M
		q = dl
		goto h
	}
	do = *(*int32)(unsafe.Add(a, uint32(A+4)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do+87))))
	if dp&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = 16905009
		*(*int32)(unsafe.Add(a, uint32(l)+20)) = 16902900
		dq = 0
		dr = *(*int32)(unsafe.Add(a, _consts[5]))
		ds = Fn4103(m, dr, 16859100, l+16)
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
	Fn4107(m, dQ, dP, l1)
	a = m.M
	goto w
Y:
	dx = *(*int32)(unsafe.Add(a, uint32(r+4)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+84)))
	if dy&134217728 == 0 {
		*(*int32)(unsafe.Add(a, uint32(v)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(v)+20)) = 16841824
		dz = *(*int32)(unsafe.Add(a, _consts[5]))
		dA = Fn4103(m, dz, 16859100, v+16)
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
	Fn2144(m, r)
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
	cc = c<<5 + 20301252
bi:
	s = cc
	goto c
bg:
	n = Fn3042(m, 1, c)
	a = m.M
	if n != 0 {
		goto bj
	}
	s = 0
	goto c
bh:
	cc = c*24 + 20302276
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
		dN = Fn4649(m, h+8, h+4)
		a = m.M
		W = dN
		goto k
	}
	dO = Fn4650(m, h+8, h+4, 0, V)
	a = m.M
	W = dO
	goto k
}
func Fn4398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ak = 20162240
	if l0 != 0 {
		goto E
	}
	ai = 16922254
	aj = ak
s:
	c2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	F = Fn3052(m, ai)
	a = m.M
	if F == 0 {
		goto e
	}
	Fn4107(m, e, c2, F)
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
	Fn2144(m, F)
	a = m.M
e:
	Fn4355(m, e)
	a = m.M
	b5 = 0
F:
	m.G0 = g + 48
	return b5
E:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+87))))
	if b8&16 == 0 {
		ai = 16902798
		aj = 20162216
		goto s
	}
	if !(0 <= l4) {
		ai = 17003481
		aj = ak
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+8)))
	f = Fn4397(m, e, l0, l1, l4)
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
	cb = *(*int32)(unsafe.Add(a, _consts[97]))
	x = Fn3052(m, 16844668)
	a = m.M
	if x == ca {
		goto j
	}
	Fn4107(m, e, cb, x)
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
	Fn2144(m, x)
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
	Fn2144(m, f)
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
	Fn2144(m, c)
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
	if l3 == 20198636 {
		goto v
	}
	aQ = 0
	aR = Fn2163(m, l3)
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
	ct = Fn3182(m, l0)
	a = m.M
	k = ct
h:
	if k == 0 {
		c = b
		d = u
		goto a
	}
	ac = 0
	ad = Fn4398(m, k, ac, e, ac, ac)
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
	Fn2144(m, k)
	a = m.M
	c = b
	d = ad
	goto a
f:
	cr = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aP = Fn4399(m, cr, f, 20282752)
	a = m.M
	if aP == 0 {
		goto t
	}
	b = aP
	goto g
Q:
	if i == 20198636 {
		goto R
	}
	X = 0
	au = e + 8
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	av = Fn4354(m, cg, i, f)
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
	cj = *(*int32)(unsafe.Add(a, _consts[97]))
	y = Fn3052(m, 16844668)
	a = m.M
	if y == ci {
		goto b
	}
	Fn4107(m, e, cj, y)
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
	Fn2144(m, y)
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
	Fn2144(m, i)
	a = m.M
x:
	co = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aJ = Fn4399(m, co, f, 20282752)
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
	if ap == 20190240 {
		goto V
	}
	if ap != 20193232 {
		goto W
	}
V:
	cc = Fn1799(m, l, f, ao)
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
	Fn2144(m, l)
	a = m.M
y:
	i = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if i != 0 {
		goto Q
	}
	goto j
W:
	aq = Fn504(m, l, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq
	if aq != 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, _consts[96]))
	ce = Fn4122(m, cd)
	a = m.M
	if ce == 0 {
		goto n
	}
	Fn4127(m)
	a = m.M
	goto n
R:
	aN = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, _consts[98])) = aO
	if aO != 0 {
		goto f
	}
	Fn2144(m, 20198636)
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
	Fn2144(m, p)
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
	cq = Fn4400(m, e, f, 1)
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
	if aA == 20190240 {
		goto Z
	}
	if aA != 20193232 {
		goto aa
	}
Z:
	ck = Fn1799(m, n, f, az)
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
	Fn2144(m, n)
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
	Fn2144(m, p)
	a = m.M
	goto b
aa:
	aB = Fn504(m, n, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az))) = aB
	if aB != 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, _consts[96]))
	cm = Fn4122(m, cl)
	a = m.M
	if cm == 0 {
		goto o
	}
	Fn4127(m)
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
	bJ = Fn2158(m, b, 20280444, Q+12)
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
	Fn2144(m, R)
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
	cW = Fn2179(m, S, j+12, 20282940, j+8)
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
	Fn2144(m, E)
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
	Fn2144(m, T)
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
	a0 = Fn3112(m, aY+aW*G, aW, aV, 46, 1)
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
	cA = Fn3182(m, f)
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
	cK = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn4115(m, e, cK, 16844668)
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
	cO = *(*int32)(unsafe.Add(a, _consts[96]))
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
	Fn2144(m, P)
	a = m.M
q:
	D = Fn3064(m, 16950046, g)
	a = m.M
	if D == 0 {
		goto r
	}
	Fn4107(m, e, cO, D)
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
	Fn2144(m, D)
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
	Fn2144(m, h)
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
		cv = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, cv, 16929449)
		a = m.M
		k = cu
		goto h
	}
	a3 = 20275416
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
	a8 = a7*24 + 20302276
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
	cz = Fn3056(m, bd, be+bd*u, z)
	a = m.M
	J = cz
	goto k
av:
	cw = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	a4 = cw
	goto aw
ax:
	v = Fn3042(m, z, 127)
	a = m.M
	if v != 0 {
		goto aB
	}
	k = 0
	goto h
ay:
	a8 = a7<<5 + 20301252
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
		cC = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, cC, 16929449)
		a = m.M
		h = cB
		goto i
	}
	bh = 20275416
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
	bm = bl*24 + 20302276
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
	cG = Fn3056(m, br, bs+br*o, B)
	a = m.M
	N = cG
	goto l
aJ:
	cD = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bi = cD
	goto aK
aL:
	w = Fn3042(m, B, 127)
	a = m.M
	if w != 0 {
		goto aP
	}
	h = 0
	goto i
aM:
	bm = bl<<5 + 20301252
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
	cL = Fn508(m, s, h, O+12)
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
	Fn2144(m, s)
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
	Fn2144(m, h)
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
	cV = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, S, cV, 16920368)
	a = m.M
	q = cU
	goto c
ad:
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bP
	bU = -2
	ah = Fn875(m, S, cZ&bU, E&bU, bP)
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
	Fn2144(m, U)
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
	Fn2144(m, V)
	a = m.M
	q = ah
	goto c
}
func Fn5199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bu = Fn1132(m, bt)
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
		bj = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, bj, 17019275)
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
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bm, 17019007)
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
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, br, 17019007)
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
	bo = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bo, 17006806)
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
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bw, 16907759)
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
	bR = *(*int32)(unsafe.Add(a, _consts[99]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+az))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+int32(uint32(aA)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, _consts[99]))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+aA&15))))
	*(*uint8)(unsafe.Add(a, uint32(O+1))) = uint8(bU)
	return h
r:
	if c != 0 {
		goto z
	}
	f = 20275416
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
		n = 20268832
		goto e
	}
	if !(uint32(c) < 2147483631) {
		bx = 0
		by = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, by, 16928966)
		a = m.M
		n = bx
		goto e
	}
	k = Fn2372(m, c+17)
	a = m.M
	if k == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20154224
	aj = *(*int32)(unsafe.Add(a, _consts[95]))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = aj + 1
C:
	Fn2197(m, k)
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
	ak = Fn4137(m)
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
		bB = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, bB, 16786371)
		a = m.M
		f = bA
		goto b
	}
	if !(uint32(c) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(an))%32)))) {
		bC = Fn4137(m)
		a = m.M
		f = bC
		goto b
	}
	i = Fn2372(m, 20+an*(c+1))
	a = m.M
	if i == 0 {
		bD = Fn4137(m)
		a = m.M
		f = bD
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20225472
	ao = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = ao + 1
I:
	Fn2197(m, i)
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
	bW = *(*int32)(unsafe.Add(a, _consts[99]))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW+aH&15))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bX)
	R = -1
	bY = *(*int32)(unsafe.Add(a, _consts[99]))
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
	cb = *(*int32)(unsafe.Add(a, _consts[99]))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ac))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+bf&15))))
	*(*uint8)(unsafe.Add(a, uint32(F+1))) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, _consts[99]))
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
	bI = *(*int32)(unsafe.Add(a, _consts[99]))
	as = l0 + K
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	L = 4
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+int32(uint32(at)>>(uint(L)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bJ)
	au = 1
	bK = *(*int32)(unsafe.Add(a, _consts[99]))
	av = 15
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+at&av))))
	*(*uint8)(unsafe.Add(a, uint32(o+au))) = uint8(bL)
	aw = 2
	bM = *(*int32)(unsafe.Add(a, _consts[99]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(as+au))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+int32(uint32(ax)>>(uint(L)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(o+aw))) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, _consts[99]))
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
	b1 = *(*int32)(unsafe.Add(a, _consts[99]))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+int32(uint32(a2)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(a0+a1))) = uint8(b2)
	b3 = *(*int32)(unsafe.Add(a, _consts[99]))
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
	b6 = *(*int32)(unsafe.Add(a, _consts[99]))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+int32(uint32(bc)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(b7)
	bd = 1
	b8 = *(*int32)(unsafe.Add(a, _consts[99]))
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
func Fn5605(m *base.Module, l0 int32, l1 int32) int32 {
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
	b5 = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn4116(m, b5, 16868026)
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
	av = 16902975
	b6 = m.G0
	D = b6 - 16
	m.G0 = D
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(b8+3840)))
	if aw != 0 {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn4116(m, b9, 16922840)
	a = m.M
	c = F
D:
	m.G0 = D + 16
	if c == 0 {
		d = F
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 20198636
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
	q = Fn2166(m, c, 16897087)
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
	Fn2144(m, e)
	a = m.M
p:
	cr = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 20198636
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
	r = Fn2166(m, c, 16897087)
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
	Fn2144(m, f)
	a = m.M
q:
	cE = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 20198636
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
	s = Fn2166(m, c, 16897087)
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
	Fn2144(m, g)
	a = m.M
r:
	cR = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 20198636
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
	t = Fn2166(m, c, 16897087)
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
	Fn2144(m, h)
	a = m.M
s:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 20198636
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
	u = Fn2166(m, c, 16897087)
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
	Fn2144(m, i)
	a = m.M
t:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 20198636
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
	v = Fn2166(m, c, 16897087)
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
	Fn2144(m, j)
	a = m.M
u:
	du = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 20198636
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
	w = Fn2166(m, c, 16897087)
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
	Fn2144(m, k)
	a = m.M
v:
	dH = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 20198636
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
	x = Fn2166(m, c, 16897087)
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
	Fn2144(m, l)
	a = m.M
w:
	dU = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 20198636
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
	y = Fn2166(m, c, 16897087)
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
	Fn2144(m, n)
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
	z = Fn2166(m, c, 16804945)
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
	Fn2144(m, c)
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
	Fn2144(m, c)
	a = m.M
	d = F
	goto a
o:
	if aq&256 == 0 {
		d = 20198636
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aq + -256
	eH = 0
	eI = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn4116(m, eI, 16904047)
	a = m.M
	d = eH
	goto a
C:
	ca = Fn1869(m, aw, av, D+12)
	a = m.M
	if ca != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av
	cb = *(*int32)(unsafe.Add(a, _consts[97]))
	cc = Fn4103(m, cb, 16857043, D)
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
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, U, cj, 16920368)
	a = m.M
	e = ci
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ax
	ck = Fn2184(m, q)
	a = m.M
	if ck != 0 {
		goto ab
	}
	cl = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	*(*int32)(unsafe.Add(a, uint32(G))) = cm
	cn = 0
	co = *(*int32)(unsafe.Add(a, _consts[5]))
	cp = Fn4108(m, U, co, 16927714, G)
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
	Fn2144(m, q)
	a = m.M
	e = V
	goto c
ab:
	cq = Fn868(m, U, q, 16984610, ax)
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
	cw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, W, cw, 16920368)
	a = m.M
	f = cv
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aD
	cx = Fn2184(m, r)
	a = m.M
	if cx != 0 {
		goto ae
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r+4)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+12)))
	*(*int32)(unsafe.Add(a, uint32(H))) = cz
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[5]))
	cC = Fn4108(m, W, cB, 16927714, H)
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
	Fn2144(m, r)
	a = m.M
	f = X
	goto d
ae:
	cD = Fn868(m, W, r, 16984610, aD)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, Y, cJ, 16920368)
	a = m.M
	g = cI
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aJ
	cK = Fn2184(m, s)
	a = m.M
	if cK != 0 {
		goto ah
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+12)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cM
	cN = 0
	cO = *(*int32)(unsafe.Add(a, _consts[5]))
	cP = Fn4108(m, Y, cO, 16927714, I)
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
	Fn2144(m, s)
	a = m.M
	g = Z
	goto e
ah:
	cQ = Fn868(m, Y, s, 16984610, aJ)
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
	cW = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, aa, cW, 16920368)
	a = m.M
	h = cV
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aP
	cX = Fn2184(m, t)
	a = m.M
	if cX != 0 {
		goto ak
	}
	cY = *(*int32)(unsafe.Add(a, uint32(t+4)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+12)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cZ
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[5]))
	c2 = Fn4108(m, aa, c1, 16927714, J)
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
	Fn2144(m, t)
	a = m.M
	h = ab
	goto f
ak:
	c3 = Fn868(m, aa, t, 16984610, aP)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ac, c9, 16920368)
	a = m.M
	i = c8
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aV
	da = Fn2184(m, u)
	a = m.M
	if da != 0 {
		goto an
	}
	db = *(*int32)(unsafe.Add(a, uint32(u+4)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+12)))
	*(*int32)(unsafe.Add(a, uint32(K))) = dc
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[5]))
	df = Fn4108(m, ac, de, 16927714, K)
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
	Fn2144(m, u)
	a = m.M
	i = ad
	goto g
an:
	dg = Fn868(m, ac, u, 16984610, aV)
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
	dm = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ae, dm, 16920368)
	a = m.M
	j = dl
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a1
	dn = Fn2184(m, v)
	a = m.M
	if dn != 0 {
		goto aq
	}
	do = *(*int32)(unsafe.Add(a, uint32(v+4)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+12)))
	*(*int32)(unsafe.Add(a, uint32(L))) = dp
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[5]))
	ds = Fn4108(m, ae, dr, 16927714, L)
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
	Fn2144(m, v)
	a = m.M
	j = af
	goto h
aq:
	dt = Fn868(m, ae, v, 16984610, a1)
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
	dz = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ag, dz, 16920368)
	a = m.M
	k = dy
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a8
	dA = Fn2184(m, w)
	a = m.M
	if dA != 0 {
		goto at
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+12)))
	*(*int32)(unsafe.Add(a, uint32(N))) = dC
	dD = 0
	dE = *(*int32)(unsafe.Add(a, _consts[5]))
	dF = Fn4108(m, ag, dE, 16927714, N)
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
	Fn2144(m, w)
	a = m.M
	k = ah
	goto i
at:
	dG = Fn868(m, ag, w, 16984610, a8)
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
	dM = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ai, dM, 16920368)
	a = m.M
	l = dL
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = be
	dN = Fn2184(m, x)
	a = m.M
	if dN != 0 {
		goto aw
	}
	dO = *(*int32)(unsafe.Add(a, uint32(x+4)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+12)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dP
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[5]))
	dS = Fn4108(m, ai, dR, 16927714, O)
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
	Fn2144(m, x)
	a = m.M
	l = aj
	goto j
aw:
	dT = Fn868(m, ai, x, 16984610, be)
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
	dZ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ak, dZ, 16920368)
	a = m.M
	n = dY
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bk
	d0 = Fn2184(m, y)
	a = m.M
	if d0 != 0 {
		goto az
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+12)))
	*(*int32)(unsafe.Add(a, uint32(P))) = d2
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[5]))
	d5 = Fn4108(m, ak, d4, 16927714, P)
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
	Fn2144(m, y)
	a = m.M
	n = al
	goto k
az:
	d6 = Fn868(m, ak, y, 16984610, bk)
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
	Fn2144(m, o)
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
	A = Fn2166(m, c, 16946501)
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
	Fn2144(m, c)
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
	eb = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, am, eb, 16920368)
	a = m.M
	o = ea
	goto l
X:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = br
	ec = Fn2184(m, z)
	a = m.M
	if ec != 0 {
		goto aF
	}
	ed = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+12)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ee
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[5]))
	eh = Fn4108(m, am, eg, 16927714, R)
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
	Fn2144(m, z)
	a = m.M
	o = an
	goto l
aF:
	ei = Fn868(m, am, z, 16898002, br)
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
	Fn2144(m, p)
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
	Fn2144(m, c)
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
	eJ = Fn5614(m, l0)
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
	E = Fn5617(m, eB+44, C)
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
	Fn2365(m, B)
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
	eo = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ao, eo, 16920368)
	a = m.M
	p = en
	goto m
aC:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = b
	ep = Fn2184(m, A)
	a = m.M
	if ep != 0 {
		goto aP
	}
	eq = *(*int32)(unsafe.Add(a, uint32(A+4)))
	er = *(*int32)(unsafe.Add(a, uint32(eq+12)))
	*(*int32)(unsafe.Add(a, uint32(S))) = er
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[5]))
	eu = Fn4108(m, ao, et, 16927714, S)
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
	Fn2144(m, A)
	a = m.M
	p = ap
	goto m
aP:
	ev = Fn868(m, ao, A, 16898522, b)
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
func Fn6368(m *base.Module, l0 int32, l1 int32) int32 {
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
	a6 = 16963532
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
	dq = *(*int32)(unsafe.Add(a, _consts[101]))
	dr = Fn4108(m, B, dq, 16857192, l+16)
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
	bb = 20456968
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
	dD = *(*int32)(unsafe.Add(a, _consts[5]))
	dE = Fn4103(m, dD, 16923199, J)
	a = m.M
	K = dC
y:
	m.G0 = J + 16
	bh = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if bh == 20198044 {
		goto A
	}
	dF = Fn2627(m, bh, 20198044)
	a = m.M
	if dF != 0 {
		goto A
	}
	dG = Fn4136(m)
	a = m.M
	f = 0
aa:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dI = m.G0
	r = dI - 16
	m.G0 = r
	ab = 20198636
	if g != ab {
		goto ab
	}
	bi = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < bi {
		c = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = bi + 1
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
	ah = 20198636
	if e != ah {
		goto ac
	}
	bs = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < bs {
		n = ah
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = bs + 1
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
	dv = Fn12657(m, a9, 80, 16857148, l)
	a = m.M
	Fn4734(m, 16893317, a9)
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
	if ad != 20225472 {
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
	if ad != 20190240 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
ag:
	dJ = Fn1786(m, g, r+8, r, r+12)
	a = m.M
	if dJ == 0 {
		goto ah
	}
	dK = *(*int32)(unsafe.Add(a, uint32(r)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+4)))
	if dL != 20225472 {
		goto m
	}
	dM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+4)))
	if dN == 20225472 {
		goto ag
	}
m:
	bl = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bl != 0 {
		goto ai
	}
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn4116(m, dR, 16943702)
	a = m.M
	c = dQ
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
	c = g
	goto a
C:
	Fn2144(m, g)
	a = m.M
	c = bq
	goto a
af:
	dP = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if ad != dP {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	ae = Fn6368(m, g, l1)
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
	dO = Fn1843(m, g)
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
	af = Fn859(m, bn, r, 2, 0)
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
	Fn2144(m, dj)
	a = m.M
	x = 0
	goto f
l:
	d4 = *(*int32)(unsafe.Add(a, uint32(f+52)))
	k = Fn4220(m, d4)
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
	bF = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < bF {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = bF + 1
al:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 20198636
	bG = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < bG {
		goto am
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = bG + 1
am:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(k+24))) = bH
	*(*int32)(unsafe.Add(a, uint32(k+16))) = 20198636
	Fn4215(m, k)
	a = m.M
	if o == bH {
		an = k
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if d5 != 20190240 {
		goto an
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if d6 == 0 {
		an = k
		goto n
	}
an:
	am = Fn2362(m, 32)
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
	Fn2144(m, c)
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
	Fn2144(m, o)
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
	ao = 20198636
	if h != ao {
		goto ar
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < bQ {
		p = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = bQ + 1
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
	Fn2144(m, at)
	a = m.M
E:
	b3 = 16
	b4 = l0 + b3
	en = *(*int32)(unsafe.Add(a, uint32(b4)))
	i = en & -2
	eo = m.G0
	u = eo - b3
	m.G0 = u
	au = 20198636
	if i != au {
		goto as
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < b5 {
		q = au
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = b5 + 1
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
	Fn2144(m, az)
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
	cu = Fn2364(m, ct, cs)
	a = m.M
	if cu != 0 {
		aD = cu
		goto p
	}
I:
	eG = Fn4137(m)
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
	aI = 20198636
	if j != aI {
		goto aB
	}
	cA = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < cA {
		d = aI
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = cA + 1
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
	eX = *(*int32)(unsafe.Add(a, _consts[5]))
	eY = Fn4103(m, eX, 17051574, A)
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
	if aj != 20225472 {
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
	if aj != 20190240 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
aI:
	dU = Fn1786(m, e, s+8, s, s+12)
	a = m.M
	if dU == 0 {
		goto aJ
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+4)))
	if dW != 20225472 {
		goto q
	}
	dX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+4)))
	if dY == 20225472 {
		goto aI
	}
q:
	bv = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bv != 0 {
		goto aK
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn4116(m, d2, 16943702)
	a = m.M
	n = d1
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(e))) = ai + 1
	n = e
	goto b
N:
	Fn2144(m, e)
	a = m.M
	n = bA
	goto b
aH:
	d0 = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if aj != d0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	ak = Fn6368(m, e, l1)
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
	dZ = Fn1843(m, e)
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
	al = Fn859(m, bx, s, 2, 0)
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
	d8 = Fn4137(m)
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
	Fn2144(m, k)
	a = m.M
	goto i
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aq != 20225472 {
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
	if aq != 20190240 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
aP:
	eb = Fn1786(m, h, t+8, t, t+12)
	a = m.M
	if eb == 0 {
		goto aQ
	}
	ec = *(*int32)(unsafe.Add(a, uint32(t)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec+4)))
	if ed != 20225472 {
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+4)))
	if ef == 20225472 {
		goto aP
	}
r:
	bT = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bT != 0 {
		goto aR
	}
	ei = 0
	ej = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn4116(m, ej, 16943702)
	a = m.M
	p = ei
	goto c
aN:
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
	p = h
	goto c
O:
	Fn2144(m, h)
	a = m.M
	p = bY
	goto c
aO:
	eh = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if aq != eh {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	ar = Fn6368(m, h, l1)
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
	eg = Fn1843(m, h)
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
	as = Fn859(m, bV, t, 2, 0)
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
	if aw != 20225472 {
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
	if aw != 20190240 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
aW:
	ep = Fn1786(m, i, u+8, u, u+12)
	a = m.M
	if ep == 0 {
		goto aX
	}
	eq = *(*int32)(unsafe.Add(a, uint32(u)))
	er = *(*int32)(unsafe.Add(a, uint32(eq+4)))
	if er != 20225472 {
		goto s
	}
	es = *(*int32)(unsafe.Add(a, uint32(u)+12))
	et = *(*int32)(unsafe.Add(a, uint32(es+4)))
	if et == 20225472 {
		goto aW
	}
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if b8 != 0 {
		goto aY
	}
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn4116(m, ex, 16943702)
	a = m.M
	q = ew
	goto d
aU:
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
	q = i
	goto d
P:
	Fn2144(m, i)
	a = m.M
	q = cd
	goto d
aV:
	ev = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if aw != ev {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	ax = Fn6368(m, i, l1)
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
	eu = Fn1843(m, i)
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
	ay = Fn859(m, ca, u, 2, 0)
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
	Fn2144(m, d)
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
	w = l0<<4 + 20252432
k:
	if w == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(a3+87))))
	if fg&32 != 0 {
		goto a2
	}
	if a3 == 20193232 {
		goto a3
	}
	fh = Fn2627(m, a3, 20193232)
	a = m.M
	if fh == 0 {
		goto a4
	}
a3:
	fi = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, fi, 16792923)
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
	Fn2144(m, w)
	a = m.M
R:
	if a4 < 0 {
		goto g
	}
	x = b
	goto f
at:
	y = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl))) = y
	if y == 0 {
		eD = Fn4137(m)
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
	P = Fn2362(m, cs)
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
	if aK != 20225472 {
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
	if aK != 20190240 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
a9:
	eK = Fn1786(m, j, v+8, v, v+12)
	a = m.M
	if eK == 0 {
		goto ba
	}
	eL = *(*int32)(unsafe.Add(a, uint32(v)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL+4)))
	if eM != 20225472 {
		goto t
	}
	eN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+4)))
	if eO == 20225472 {
		goto a9
	}
t:
	cD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if cD != 0 {
		goto bb
	}
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn4116(m, eS, 16943702)
	a = m.M
	d = eR
	goto e
a7:
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
	d = j
	goto e
S:
	Fn2144(m, j)
	a = m.M
	d = cI
	goto e
a8:
	eQ = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if aK != eQ {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 2
	aL = Fn6368(m, j, l1)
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
	eP = Fn1843(m, j)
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
	aM = Fn859(m, cF, v, 2, 0)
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
	aR = base.B2i32(Q == 20217688)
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
	cZ = Fn2364(m, cY, cX)
	a = m.M
	if cZ != 0 {
		aY = cZ
		goto v
	}
U:
	e6 = Fn4137(m)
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
	z = Fn2362(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ))) = z
	if z == 0 {
		e3 = Fn4137(m)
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
	T = Fn2362(m, cX)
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
	V = *(*int32)(unsafe.Add(a, _consts[84]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[102])))
	if W == fb {
		goto bq
	}
	fc = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[102]))) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[103]))) = fd + -1
	Fn2197(m, W)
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
	D = Fn2372(m, 20)
	a = m.M
	if D != 0 {
		goto bs
	}
	ff = Fn4137(m)
	a = m.M
	w = 0
	goto k
bq:
	G = Fn2372(m, 16)
	a = m.M
	if G == 0 {
		fe = Fn4137(m)
		a = m.M
		w = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 20189268
	c5 = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < c5 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = c5 + 1
bt:
	Fn2197(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G+8))) = 1
	X = G
	goto br
bs:
	c8 = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 20189268
	c9 = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < c9 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = c9 + 1
bu:
	Fn2197(m, D)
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
	fj = Fn1792(m, l1, w, b)
	a = m.M
	a4 = fj
	goto Q
a4:
	Fn4147(m, 16960634, 2799)
	a = m.M
	a4 = -1
	goto Q
}
func Fn6372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, b, e, l, f, g, E, F, G, H, I, J, K, h, d, n int32
	var o, p, q, i, r, L, s, N, t, u, O, j, v, w, x, P int32
	var Q, y, R, z, k, A, B, C, c int32
	D = m.G0
	b = D - 16
	m.G0 = b
	e = 20198636
	if l1 != e {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < l {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = l + 1
	c = e
a:
	m.G0 = b + 16
	return c
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g != 20225472 {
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
	if g != 20190240 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
h:
	E = Fn1785(m, l1, b+8, b, b+12, 0)
	a = m.M
	if E == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if G != 20225472 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if I == 20225472 {
		goto h
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if x != 0 {
		goto j
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[97]))
	Fn4116(m, Q, 16943702)
	a = m.M
	c = P
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	c = l1
	goto a
c:
	Fn2144(m, l1)
	a = m.M
	c = C
	goto a
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if g != O {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	j = Fn6368(m, l1, l2)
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
	Fn4147(m, 16960634, 4552)
	a = m.M
	u = 0
m:
	c = u
	goto a
l:
	h = 0
	d = Fn1844(m, l1, h)
	a = m.M
	if d == h {
		t = h
		goto n
	}
	n = *(*int32)(unsafe.Add(a, _consts[84]))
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
	k = Fn859(m, z, b, 2, 0)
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
func Fn6484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bC = Fn2996(m, l4, 1, b)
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
	bI = Fn2996(m, l4, 1, z)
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
	bO = Fn2996(m, l4, 1, b)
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
	b6 = Fn2996(m, l4, 1, C)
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
	b0 = Fn2996(m, l4, 1, B)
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
	bU = Fn2996(m, l4, 1, A)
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
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	if aW == 0 {
		goto e
	}
	ah = e & 255
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))))
	if uint32(ah) < uint32(aX) {
		goto e
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))))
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
	cf = Fn2996(m, l4, 1, n)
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
	cK = Fn2996(m, l4, 1, N)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	if a0 == 0 {
		goto f
	}
	ak = e & 255
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))))
	if uint32(ak) < uint32(a1) {
		goto f
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))))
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
	cm = Fn2996(m, l4, 1, p)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	if a4 == 0 {
		goto g
	}
	an = e & 255
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))))
	if uint32(an) < uint32(a5) {
		goto g
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))))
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
	ct = Fn2996(m, l4, 1, G)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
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
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))))
	if !(uint32(ba) <= uint32(aq)) {
		return 1
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))))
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
	cA = Fn2996(m, l4, 2, as)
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
	bm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	if bm == 0 {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[118]))))
	if uint32(f) < uint32(bn) {
		goto h
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[119]))))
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
	cR = Fn2996(m, l4, 1, v)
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
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120])))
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
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[121]))))
	if !(uint32(br) <= uint32(f)) {
		return 1
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[122]))))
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
	cY = Fn2996(m, l4, 1, O)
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
func Fn6747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn4244(m, ay, D, l2, j, 20467052, aA, aA, j, j, h+32)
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
		E = 20198636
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
	aa = 20198636
	aF = Y
G:
	ab = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if ab != 0 {
		goto H
	}
	aG = 20198636
I:
	b3 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aH = Fn2163(m, b3)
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
	b4 = Fn6717(m, l0, w)
	a = m.M
	if b4 == 0 {
		goto J
	}
	b = -1
a:
	m.G0 = h + 64
	return b
n:
	ac = 20198636
	w = ac
	c = aI
	d = ac
	x = aJ
	e = ac
	goto d
E:
	aE = 20198636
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
	e = 20198636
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
	aK = 20463968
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
	cd = *(*int32)(unsafe.Add(a, _consts[5]))
	ce = Fn4103(m, cd, 16923199, G)
	a = m.M
	ag = cc
p:
	m.G0 = G + 16
	p = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q == 20180164 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p+32)))
	cf = m.G0
	r = cf - 16
	m.G0 = r
	ai = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if ai == 20213584 {
		goto f
	}
	if ai == 20214160 {
		goto f
	}
	cg = Fn2627(m, ai, 20213584)
	a = m.M
	if cg != 0 {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ci = Fn2627(m, ch, 20214160)
	a = m.M
	if ci != 0 {
		goto f
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	k = -1
b:
	m.G0 = r + 16
	if k != 0 {
		an = k
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(p+64)))
	y = Fn862(m, cn, c)
	a = m.M
	if y != 0 {
		goto O
	}
	b = -1
	goto a
e:
	if e != 20198636 {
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
	ao = Fn3962(m)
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
	I = *(*int32)(unsafe.Add(a, _consts[84]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[123])))
	if J == cE {
		goto R
	}
	cF = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[123]))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[124]))) = cG + -1
	Fn2197(m, J)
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
	bg = *(*int32)(unsafe.Add(a, _consts[84]))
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
	Fn2144(m, H)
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
	if cj != 20225472 {
		goto X
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if aQ != -1 {
		aV = aQ
		goto u
	}
X:
	aR = Fn2165(m, q)
	a = m.M
	if aR != -1 {
		aV = aR
		goto u
	}
	s = Fn4125(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	if ck == aS {
		goto Y
	}
	Fn4105(m, s)
	a = m.M
	k = -1
	goto b
u:
	cm = Fn2442(m, ah, q, aV, r+12)
	a = m.M
	k = cm
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = s
	cl = Fn4103(m, aS, 17037031, r)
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
	Fn2144(m, s)
	a = m.M
	k = aj
	goto b
O:
	aW = Fn2163(m, y)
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
	Fn2144(m, y)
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
	if a0 == 20213584 {
		goto Z
	}
	cp = Fn2627(m, a0, 20213584)
	a = m.M
	if cp == 0 {
		goto aa
	}
Z:
	cq = Fn2470(m, f, ak)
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
	if a1 == 20214160 {
		goto ab
	}
	cr = Fn2627(m, a1, 20214160)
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
	if ct != 20214160 {
		goto h
	}
	cu = Fn4225(m, f)
	a = m.M
	if cu != 0 {
		goto h
	}
	cv = Fn4225(m, ak)
	a = m.M
	if cv == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[84]))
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
	cy = Fn2470(m, f, ak)
	a = m.M
	am = cy
	goto w
x:
	Fn4147(m, 16960608, 3121)
	a = m.M
	am = -1
	goto w
W:
	a8 = l0 + 58
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cA = cz & 247
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	cB = *(*int32)(unsafe.Add(a, _consts[5]))
	cC = Fn4103(m, cB, 16981217, h+16)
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
	Fn2144(m, N)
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
	Fn2144(m, O)
	a = m.M
j:
	if d != 20198636 {
		goto ad
	}
	bB = p + 72
	da = *(*int64)(unsafe.Add(a, uint32(bB)))
	n = da + 1
	*(*int64)(unsafe.Add(a, uint32(bB))) = n
	if 1024 < uint64(n) {
		goto ae
	}
	A = base.I32_wrap_i64(n)<<4 + 20252432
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
	Fn2144(m, S)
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
	if cK == 20233072 {
		goto ah
	}
	bo = l0 + 58
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	cM = cL & 247
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	cN = *(*int32)(unsafe.Add(a, _consts[5]))
	cO = Fn4103(m, cN, 16977148, h)
	a = m.M
	b = -1
	goto a
s:
	K = be
	goto U
R:
	bd = Fn4220(m, 20233072)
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
	Fn2144(m, L)
	a = m.M
	goto c
ad:
	cV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if cV == 20225472 {
		goto aj
	}
	cW = Fn2152(m, d)
	a = m.M
	t = cW
	goto k
ae:
	if 1073741823 < uint64(n) {
		goto ak
	}
	cR = 0
	P = *(*int32)(unsafe.Add(a, _consts[84]))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[102])))
	if Q == cR {
		goto al
	}
	cS = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[102]))) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[103]))) = cT + -1
	Fn2197(m, Q)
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
	as = Fn1646(m, bE)
	a = m.M
	if as != 0 {
		goto ap
	}
	A = 0
	goto g
al:
	z = Fn2372(m, 16)
	a = m.M
	if z == 0 {
		cU = Fn4137(m)
		a = m.M
		A = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 20189268
	bC = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < bC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = bC + 1
aq:
	Fn2197(m, z)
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
	B = Fn873(m, 20292368, h+60, -2147483647, 0)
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
	c3 = Fn2663(m, c2, 20463968)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+12)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+bM)))
	i = Fn4220(m, c5)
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
	Fn2144(m, B)
	a = m.M
A:
	if B != 20150616 {
		goto z
	}
	c0 = Fn6748(m, av, p, l0)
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
	Fn4215(m, i)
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
	c6 = Fn873(m, 20285736, g, -2147483645, bQ)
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
	Fn2144(m, i)
	a = m.M
	T = u
	goto l
ax:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	c7 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	c8 = Fn873(m, 20285736, g, -2147483646, c7)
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
	Fn2144(m, C)
	a = m.M
	u = aw
	goto m
}
func Fn8089(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn8083(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))) = bf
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
	Fn8105(m, l0, bh, H-X, 1)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = di
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
	if bi != 16 {
		goto t
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj + bk
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(bj+dj))) = uint8(dk)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl + bk
	dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+dl))) = uint8(dm)
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = uint16(bm)
	bo = bm
u:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = bo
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
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128]))) = aF + G
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = cl - cm
	*(*uint8)(unsafe.Add(a, uint32(aF+ck))) = uint8(O)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128]))) = aG + G
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	co = int32(uint32(O) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aG+cn))) = uint8(co)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128]))) = aH + G
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	aI = N + -3
	*(*uint8)(unsafe.Add(a, uint32(aH+cp))) = uint8(aI)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aI&255)+uint32(_consts[130]))))
	aJ = l0 + 1176 + cq<<2
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	cs = cr + G
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(cs)
	P = (O + -1) & 65535
	if uint32(P) < 256 {
		goto D
	}
	aK = int32(uint32(P)>>7) + 19564320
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
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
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
	Fn8105(m, l0, a3, V-W, 0)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cZ
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	if a4 != 16 {
		goto H
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5 + a6
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(a5+c0))) = uint8(c1)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7 + a6
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))))
	*(*uint8)(unsafe.Add(a, uint32(a7+c2))) = uint8(c3)
	a8 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = uint16(a8)
	ba = a8
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = ba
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
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128]))) = aU + z
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+cK))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128]))) = aW + z
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	*(*uint8)(unsafe.Add(a, uint32(aW+cL))) = uint8(aV)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128]))) = aX + z
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	if cR != cS {
		goto c
	}
	V = aZ
	goto j
D:
	aK = 19564064 + P
	goto E
H:
	if a4 < 8 {
		goto J
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9 + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(a9+c4))) = uint8(c5)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = uint16(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	ba = c7 + -8
	goto I
K:
	e = bb
	goto L
p:
	bf = H
	goto q
r:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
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
	Fn8105(m, l0, bu, H-Y, 0)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dC
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	if bv != 16 {
		goto ab
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bw + bx
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(bw+dD))) = uint8(dE)
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = by + bx
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[127]))))
	*(*uint8)(unsafe.Add(a, uint32(by+dF))) = uint8(dG)
	bz = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[126]))) = uint16(bz)
	bB = bz
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125]))) = bB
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
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(bn+dn))) = uint8(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = uint16(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125])))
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
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(bA+dH))) = uint8(dI)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[127]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[126]))) = uint16(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	bB = dK + -8
	goto ac
ae:
	g = bC
	goto af
}
func Fn8335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bo = Fn8251(m, r)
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
	Fn8345(m, j, 17063712)
	a = m.M
	Fn8346(m, j, af, d, ab, ak, 7144, l4)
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17056240
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(bk)
	C = 16
	*(*int64)(unsafe.Add(a, uint32(b+C))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	bs = *(*int32)(unsafe.Add(a, _consts[132]))
	bt = m.G0
	D = bt - C
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	bu = Fn12717(m, bs, 16856936, b)
	a = m.M
	m.G0 = D + C
	c = ap
	goto a
z:
	c2 = Fn8342(m, l0, e, 0, 2)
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
	cD = Fn8251(m, r)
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
	cv = Fn8251(m, r)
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
	cz = Fn8251(m, r)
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
	bz = Fn8251(m, y)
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
	bD = Fn8251(m, y)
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
	bG = Fn8251(m, y)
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
	e = Fn8252(m, l0, k+132, av, 0)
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
	*(*int32)(unsafe.Add(a, uint32(g+36))) = 17052481
	*(*int32)(unsafe.Add(a, uint32(g+32))) = bV
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 17063712
	if bT != 0 {
		goto W
	}
	aI = 17051450
X:
	*(*int32)(unsafe.Add(a, uint32(g+28))) = aI
	aJ = base.B2i32(10 < G) & base.B2i32(aH == 1)
	if aJ != 0 {
		goto Y
	}
	aK = 17063712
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
	bW = *(*int32)(unsafe.Add(a, _consts[132]))
	bX = Fn12634(m, bW, 17058760, g)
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
	*(*int32)(unsafe.Add(a, uint32(h+36))) = 16990337
	*(*int32)(unsafe.Add(a, uint32(h+32))) = cb
	*(*int32)(unsafe.Add(a, uint32(h+20))) = 17063712
	if b9 != 0 {
		goto af
	}
	aR = 17051450
ag:
	*(*int32)(unsafe.Add(a, uint32(h+28))) = aR
	aS = aQ + -1
	aT = base.B2i32(aP == 1) & base.B2i32(10 < aS)
	if aT != 0 {
		goto ah
	}
	aU = 17063712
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
	cc = *(*int32)(unsafe.Add(a, _consts[132]))
	cd = Fn12634(m, cc, 17058760, h)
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
	aI = 17051453
	goto X
Y:
	aK = 17052474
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
	*(*int32)(unsafe.Add(a, uint32(i+36))) = 16990337
	*(*int32)(unsafe.Add(a, uint32(i+32))) = co
	*(*int32)(unsafe.Add(a, uint32(i+20))) = 17063712
	if cm != 0 {
		goto an
	}
	a1 = 17051450
ao:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = a1
	a2 = a0 + -1
	a3 = base.B2i32(aZ == 1) & base.B2i32(10 < a2)
	if a3 != 0 {
		goto ap
	}
	a4 = 17063712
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
	cp = *(*int32)(unsafe.Add(a, _consts[132]))
	cq = Fn12634(m, cp, 17058760, i)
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
	aR = 17051453
	goto ag
ah:
	aU = 17052474
	goto ai
aj:
	aW = aV
	goto ak
an:
	a1 = 17051453
	goto ao
ap:
	a4 = 17052474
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
	cT = Fn8251(m, r)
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
func Fn8505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[133]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bG = *(*int32)(unsafe.Add(a, uint32(bF<<5|int32(uint32(aP)>>3)&28)+uint32(_consts[134])))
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
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[135]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aW = *(*int32)(unsafe.Add(a, uint32(aV<<5|int32(uint32(Z)>>3)&28)+uint32(_consts[134])))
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
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[133]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bb = *(*int32)(unsafe.Add(a, uint32(ba<<5|int32(uint32(am)>>3)&28)+uint32(_consts[134])))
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
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[135]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bp = *(*int32)(unsafe.Add(a, uint32(bo<<5|int32(uint32(aD)>>3)&28)+uint32(_consts[134])))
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
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[133]))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	bC = *(*int32)(unsafe.Add(a, uint32(bB<<5|int32(uint32(aO)>>3)&28)+uint32(_consts[134])))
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
func Fn8533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[133]))))
	aR = 3
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h+aR))))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI<<5|int32(uint32(aS)>>(uint(aR)%32))&28)+uint32(_consts[134])))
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
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[135]))))
	aa = 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h+aa))))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<5|int32(uint32(ab)>>3)&28)+uint32(_consts[134])))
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
	be = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[133]))))
	aU = 3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+aU))))
	bf = *(*int32)(unsafe.Add(a, uint32(be<<5|int32(uint32(ao)>>(uint(aU)%32))&28)+uint32(_consts[134])))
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
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[135]))))
	aF = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(p+aF))))
	bt = *(*int32)(unsafe.Add(a, uint32(bs<<5|int32(uint32(aG)>>3)&28)+uint32(_consts[134])))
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
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[133]))))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	aP = 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l+aP))))
	bF = *(*int32)(unsafe.Add(a, uint32(bE<<5|int32(uint32(aQ)>>3)&28)+uint32(_consts[134])))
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
func Fn8630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aT, aU, c, s, t, d, aV, x, u, aW, aa, L, aX, ab, aY, l int32
	var ac, ad, N, e, aZ, a0, ae, a1, a2, O, y, a3, h, z, n, A int32
	var a4, af, ag, B, C, a5, ah, ai, b, aj, D, E, v, F, ak, al int32
	var am, G, an, ao, H, i, ap, I, aq, ar, o, j, as, a6, a7, at int32
	var a8, a9, ba, f, au, P, Q, av, aw, ax, w, ay, az, bb, aA, k int32
	var aB, p, bc, bd, q, aC, be, bf, bg, g, R, S, aD, T, aE, aF int32
	var aG, J, aH, aI, bh, aJ, bi, aK, aL, U, r, K, bj, aM, V, aN int32
	var aO, aP, W, X, bk, Y, aQ, bl, Z int32
	var bm, bn, aR, bo, bp, aS int64
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch aT {
	default:
	case 1:
		goto s
	case 2:
		goto t
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	if aU != 0 {
		T = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		goto c
	}
	if uint32(d) < uint32(c) {
		goto u
	}
	if d == c {
		goto c
	}
	W = d
	X = t
j:
	bk = X ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(bk)
	Fn11158(m, s, c, W, c, 20090320)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
l:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(bl)
	Z = aQ
	goto k
d:
	aQ = Y
	goto l
m:
	W = e
	X = 1
	goto j
e:
	aN = y + V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	aO = 1
	aP = aN + aO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
	return
v:
	V = K + r
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
g:
	if n == r {
		goto f
	}
	K = 0
w:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h+r+K))))
	if bj == z {
		goto v
	}
	aM = K + 1
	if n-r != aM {
		K = aM
		goto w
	}
	goto f
n:
	aG = z * 16843009
	J = aE
x:
	aH = 16843008
	aI = h + J
	bh = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bh ^ aG
	bi = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	aK = bi ^ aG
	aL = -2139062144
	if (aH-aJ|aJ)&(aH-aK|aK)&aL != aL {
		r = J
		goto g
	}
	U = J + 8
	if uint32(U) <= uint32(aF) {
		J = U
		goto x
	}
	r = U
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = v
	T = 0
	goto b
y:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ax = aw + D
	if uint32(v) <= uint32(ax) {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(b) < uint32(w) {
		goto z
	}
	ay = b
A:
	az = w + -1
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aA = ax
	k = aw
B:
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(F+aA))))
	if int64(uint64(bo)>>(uint(bp)%64))&1 == 0 {
		goto C
	}
	aB = F + k
	p = w
D:
	if ay == p {
		goto E
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(E+p))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aB+p))))
	if bc != bd {
		goto F
	}
	p = p + 1
	goto D
G:
	aE = 0
	aF = n + -8
	goto n
t:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aj = -1
	D = b + aj
	E = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ak == aj {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	am = al + D
	if uint32(v) <= uint32(am) {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ao = am
	H = ak
	i = al
H:
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(F+ao))))
	if base.I32_wrap_i64(int64(uint64(bm)>>(uint(bn)%64)))&1 != 0 {
		goto I
	}
	ap = i + b
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = ap
	au = ap
J:
	P = 0
	Q = au
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = P
	av = Q + D
	if uint32(av) < uint32(v) {
		ao = av
		H = P
		i = Q
		goto H
	}
	goto a
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(O) <= uint32(y) {
		T = 0
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	h = a3 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	n = O - y
	if 7 < uint32(n) {
		goto L
	}
	A = 0
M:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
	if a4 == z {
		V = A
		goto e
	}
	af = A + 1
	if n != af {
		A = af
		goto M
	}
	goto f
c:
	if d == c {
		goto N
	}
	x = s + d
	u = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if -1 < u {
		goto O
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	aa = aW & 63
	L = u & 31
	if 4294967264 <= uint32(u) {
		goto P
	}
	l = L<<6 | aa
h:
	ac = 1
	if t&ac != 0 {
		Y = d
		goto d
	}
	if uint32(l) < 128 {
		N = ac
		goto o
	}
	if uint32(l) < 2048 {
		N = 2
		goto o
	}
	if uint32(l) < 65536 {
		goto Q
	}
	ad = 4
R:
	N = ad
o:
	e = N + d
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	if e == 0 {
		goto i
	}
	if uint32(e) < uint32(c) {
		goto S
	}
	if e == c {
		goto i
	}
	goto m
u:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(s+d))))
	if aV < -64 {
		W = d
		X = t
		goto j
	}
	goto c
N:
	ae = 1
	a1 = t ^ ae
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(a1)
	if t&ae != 0 {
		Z = c
		goto k
	}
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
O:
	l = u & 255
	goto h
P:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	ab = aa<<6 | aX&63
	if !(4294967280 <= uint32(u)) {
		l = ab | L<<12
		goto h
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	l = ab<<6 | aY&63 | L<<18&1835008
	goto h
Q:
	ad = 3
	goto R
i:
	if e == c {
		aQ = c
		goto l
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(s+e))))
	if -1 < a0 {
		Y = e
		goto d
	}
	Y = e
	goto d
S:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(s+e))))
	if aZ < -64 {
		goto m
	}
	goto i
L:
	ag = (h + 3) & -4
	if ag == h {
		goto G
	}
	B = ag - h
	C = 0
T:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+C))))
	if a5 == z {
		V = C
		goto e
	}
	ah = C + 1
	if B != ah {
		C = ah
		goto T
	}
	ai = n + -8
	if uint32(ai) < uint32(B) {
		r = B
		goto g
	}
	aE = B
	aF = ai
	goto n
I:
	if uint32(H) < uint32(G) {
		goto U
	}
	I = H
V:
	if uint32(b) < uint32(I) {
		goto W
	}
	aq = b
X:
	ar = F + i
	o = I
Y:
	if aq != o {
		goto Z
	}
	j = G + -1
aa:
	if uint32(H) < uint32(j+1) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	as = i + b
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
U:
	I = G
	goto V
W:
	aq = I
	goto X
ac:
	ba = m.G0
	f = ba - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = j
	aR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aR | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aR | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19778628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	au = i + (1 - G) + o
	goto J
Z:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(E+o))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+o))))
	if a8 == a9 {
		o = o + 1
		goto Y
	}
	goto ad
ae:
	at = i + an
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = at
	P = b - an
	Q = at
	goto K
ab:
	if uint32(b) <= uint32(j) {
		goto ac
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(E+j))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+j))))
	if a6 == a7 {
		j = j + -1
		goto aa
	}
	goto ae
z:
	ay = w
	goto A
p:
	aD = S + D
	if uint32(aD) < uint32(v) {
		aA = aD
		k = S
		goto B
	}
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = R
	S = R
	goto p
C:
	R = k + b
	goto q
af:
	bg = m.G0
	g = bg - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	aS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aS | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aS | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19778628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	S = k + (1 - w) + p
	goto p
E:
	q = az
ag:
	if q != -1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	aC = k + b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
r:
	R = k + bb
	goto q
ah:
	if uint32(b) <= uint32(az) {
		goto af
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(E+q))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aB+q))))
	if be == bf {
		q = q + -1
		goto ag
	}
	goto r
	goto r
}
func Fn8690(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, b, e, F, G, f, aC, aD, H, I, l, J, K, L, aE, aF int32
	var N, n, aG, aH, aI, aJ, h, O, P, aK, aL, aM, aN, o, Q, aO int32
	var R, c, aP, i, p, S, q, aQ, T, U, aR, r, V, W, X, Y int32
	var aS, Z, g, aT, aU, aa, s, aV, aW, aX, aY, j, ab, ac, aZ, a0 int32
	var a1, a2, t, ad, a3, ae, d, a4, af, a5, a6, u, ag, ah, k, v int32
	var ai, w, x, aj, ak, y, al, am, a7, a8, a9, ba, D, z, bb, bc int32
	var bd, be, A, an, ao, E, ap, aq, B, bf, ar, as, bg, bh, at, au int32
	var av, aw, ax, C, ay, az int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var aA, by, bz, bA, bB, bC, bD, bE, bF, bG int64
	aB = m.G0
	b = aB - 96
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e == 20150792 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, _consts[136]))
	if 1073741823 < F {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = F + 1
o:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= G {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
p:
	f = Fn2621(m, e)
	a = m.M
	if f == 0 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if aD&16 != 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = H + 1
s:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
t:
	l = Fn12723(m, 8)
	a = m.M
	if l == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(L)
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	Fn8816(m, b)
	a = m.M
w:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ax {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax + 1
x:
	C = Fn12723(m, 8)
	a = m.M
	if C == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 20150792
	*(*int32)(unsafe.Add(a, uint32(C))) = l1
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(az)
a:
	m.G0 = b + 96
	return
y:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	at = *(*int32)(unsafe.Add(a, _consts[136]))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, _consts[136])) = au
	if au != 0 {
		goto a
	}
	Fn2144(m, 20150792)
	a = m.M
	goto a
f:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bh)
	goto b
z:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = bC
	goto f
A:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(l1 == 20150616))
	goto a
r:
	aQ = Fn3171(m, f, 19766248, 5)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	if aQ != 1 {
		goto w
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if aR&2 == 0 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+432)))
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		Z = r
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
	g = r
E:
	if g != 0 {
		goto F
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = aU + 88
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT
	if s == 0 {
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aW = *(*int32)(unsafe.Add(a, _consts[137]))
	if aW == 2 {
		goto H
	}
	aX = 0
	aY = m.G0
	j = aY - 16
	m.G0 = j
	ab = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = aX
	ac = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 95
	aZ = *(*int32)(unsafe.Add(a, _consts[137]))
	if aZ != 2 {
		goto I
	}
	Fn4273(m, ac)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = ab
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if a1 == a0 {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = j + 16
H:
	a2 = *(*int32)(unsafe.Add(a, _consts[140]))
	if aV == a2 {
		goto C
	}
	t = b + 56
	ad = 0
	a3 = m.G0
	ae = 48
	d = a3 - ae
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ad)
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a4)
	Fn11411(m, d+36, d+47)
	a = m.M
	bq = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = bt
	m.G0 = d + ae
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	w = b + 56
	bu = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	Fn8816(m, b)
	a = m.M
	x = 0
d:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if al == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+36))
	if am == 0 {
		goto k
	}
	a7 = m.T0[am].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	switch a7 {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	ba = m.G0
	D = ba - 16
	m.G0 = D
	z = Fn4125(m)
	a = m.M
	if z == 0 {
		aA = 0
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bc = *(*int32)(unsafe.Add(a, _consts[137]))
	if bc == 2 {
		goto N
	}
	Fn8564(m, D+15)
	a = m.M
N:
	bd = *(*int32)(unsafe.Add(a, _consts[140]))
	if bb == bd {
		goto O
	}
	Fn8565(m, b+56, z)
	a = m.M
	aA = 1
M:
	*(*int64)(unsafe.Add(a, uint32(b+48))) = aA
	m.G0 = D + 16
	be = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if be != 0 {
		goto z
	}
	A = Fn12722(m, 8)
	a = m.M
	if A != 0 {
		goto P
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aF + 88
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aE
	if n == 0 {
		goto Q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aH = *(*int32)(unsafe.Add(a, _consts[137]))
	if aH == 2 {
		goto R
	}
	aI = 0
	aJ = m.G0
	h = aJ - 16
	m.G0 = h
	O = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = aI
	P = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 95
	aK = *(*int32)(unsafe.Add(a, _consts[137]))
	if aK != 2 {
		goto S
	}
	Fn4273(m, P)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = O
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if aM == aL {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = h + 16
R:
	aN = *(*int32)(unsafe.Add(a, _consts[140]))
	if aG == aN {
		goto A
	}
	o = b + 56
	Q = 0
	aO = m.G0
	R = 48
	c = aO - R
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Q)
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aP)
	Fn11411(m, c+36, c+47)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = bl
	m.G0 = c + R
T:
	q = b + 56
	bm = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	goto v
Q:
	i = b + 56
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto U
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn11406(m, h+4)
	a = m.M
	goto l
U:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	goto T
G:
	k = b + 56
	v = Fn12722(m, 8)
	a = m.M
	if v != 0 {
		goto V
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	af = 1
	a5 = Fn3171(m, g, 19764072, 5)
	a = m.M
	if a5 == af {
		u = af
		goto W
	}
	a6 = Fn3171(m, g, 19764077, 4)
	a = m.M
	u = base.B2i32(a6 == 1)
W:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		x = u
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		x = u
		goto d
	}
	Fn2144(m, g)
	a = m.M
	x = u
	goto d
h:
	g = Z
	goto E
D:
	W = *(*int32)(unsafe.Add(a, uint32(e+12)))
	X = Fn12692(m, W, 46)
	a = m.M
	if X != 0 {
		goto X
	}
	Y = W
Y:
	aS = Fn3052(m, Y)
	a = m.M
	Z = aS
	goto h
X:
	Y = X + 1
	goto Y
I:
	Fn11406(m, j+4)
	a = m.M
	goto i
V:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(v))) = 19765396
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ai)
	goto J
k:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(int32(4640))<<32 | base.I64_extend_i32_u(b+44)
	Fn8591(m, b+48, 16887391, b)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aq
	if aq != 0 {
		goto m
	}
	Fn2144(m, E)
	a = m.M
m:
	B = Fn12723(m, 12)
	a = m.M
	if B == 0 {
		goto B
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bf
	by = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(B))) = by
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19764056
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(as)
	goto b
L:
	a9 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a9)
	goto b
K:
	a8 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(a8)
	goto b
O:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(A))) = 19765396
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(an)
	goto aa
}
func Fn9147(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a5, b, T, K, a6, g, L, a7, a8, a9, U, V, k, ba, W, X int32
	var bb, Y, bc, Z, aa, bd, ab, ac, ad, be, s, ae, af, ag, x, y int32
	var l, c, bf, bg, bh, ah, bi, bj, h, ai, aj, bk, bl, bm, bn, ak int32
	var t, al, N, bo, i, O, bp, bq, br, am, an, n, bs, ao, ap, bt int32
	var aq, bu, ar, as, bv, at, au, av, bw, u, aw, ax, ay, z, A, B int32
	var d, bx, by, az, C, bz, bA, bB, bC, o, aA, aB, bD, bE, bF, bG int32
	var D, aC, bH, aD, e, bI, p, E, aE, F, bJ, bK, aF, G, bL, bM int32
	var bN, bO, q, aG, aH, bP, bQ, bR, bS, H, aI, bT, aJ, f, bU, r int32
	var I, aK, J, aL, aM, P, aN, Q, bV, bW, aO, bX, v, R, aP, S int32
	var bY, bZ, aQ, b0, w, b1, j, b2, aR, aS, aT, aU, aV, aW, b3, aX int32
	var aY, aZ, a0, a1, a2, a3, a4 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int64
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct int64
	_, _, _ = bd, bf, bv
	a5 = m.G0
	b = a5 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	T = 16
	K = b + T
	a6 = m.G0
	g = a6 - T
	m.G0 = g
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if L == 20193232 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if a7&536870912 != 0 {
		goto e
	}
	a8 = Fn2627(m, L, 20193232)
	a = m.M
	if a8 != 0 {
		goto e
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	l = -1
n:
	m.G0 = g + 16
	if l < 0 {
		goto x
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bf = 0
	b4 = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = b4
	bg = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 143
	if bg == 2 {
		ak = 20507444
		goto y
	}
	bh = 20507440
	ah = b + 16
	bi = 0
	bj = m.G0
	h = bj - 32
	m.G0 = h
	ai = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = bi
	aj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ai
	bk = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bk
	b5 = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b5
	bl = *(*int32)(unsafe.Add(a, _consts[142]))
	if bl != 2 {
		goto z
	}
	Fn4273(m, aj)
	a = m.M
	bm = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = ai
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if bn == bm {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = h + 32
	ak = 20507444
y:
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	al = 16
	N = b + al
	bo = m.G0
	i = bo - al
	m.G0 = i
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if O == 20193232 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if bp&536870912 != 0 {
		goto f
	}
	bq = Fn2627(m, O, 20193232)
	a = m.M
	if bq != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	B = -1
p:
	m.G0 = i + 16
	if B < 0 {
		goto A
	}
	if B == 0 {
		goto B
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
a:
	m.G0 = b + 144
	return
D:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
b:
	R = *(*int32)(unsafe.Add(a, _consts[143]))
	if 1073741823 < R {
		S = R
		goto E
	}
	aP = R + 1
	*(*int32)(unsafe.Add(a, _consts[143])) = aP
	S = aP
E:
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[138]))
	if bY < bZ {
		goto F
	}
	Fn8601(m, 20214836)
	a = m.M
g:
	if d == 20214836 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if b0 == 20150792 {
		goto G
	}
	w = *(*int32)(unsafe.Add(a, _consts[136]))
	if 1073741823 < w {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = w + 1
	if w == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = w
	if w != 0 {
		goto d
	}
	Fn2144(m, 20150792)
	a = m.M
d:
	Fn9194(m, b+16, c)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b1 != 1 {
		goto H
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
h:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto q
	}
	Fn2144(m, d)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
I:
	Fn8570(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if c != 20150616 {
		goto b
	}
	goto c
B:
	if l == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	P = *(*int32)(unsafe.Add(a, _consts[143]))
	if 1073741823 < P {
		Q = P
		goto L
	}
	aN = P + 1
	*(*int32)(unsafe.Add(a, _consts[143])) = aN
	Q = aN
L:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[138]))
	if bV < bW {
		goto M
	}
	Fn8601(m, 20214836)
	a = m.M
i:
	if c == 20214836 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bX == 20150792 {
		goto K
	}
	v = *(*int32)(unsafe.Add(a, _consts[136]))
	if 1073741823 < v {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = v + 1
	if v == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = v
	if v != 0 {
		goto b
	}
	Fn2144(m, 20150792)
	a = m.M
	goto b
A:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = bK + 88
	G = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bJ
	if G == 0 {
		goto N
	}
	bL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bM = *(*int32)(unsafe.Add(a, _consts[137]))
	if bM == 2 {
		goto O
	}
	bN = 0
	bO = m.G0
	q = bO - 16
	m.G0 = q
	aG = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = bN
	aH = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b + 143
	bP = *(*int32)(unsafe.Add(a, _consts[137]))
	if bP != 2 {
		goto P
	}
	Fn4273(m, aH)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = aG
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if bR == bQ {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = q + 16
O:
	bS = *(*int32)(unsafe.Add(a, _consts[140]))
	if bL == bS {
		goto I
	}
	H = b + 104
	aI = 0
	bT = m.G0
	aJ = 48
	f = bT - aJ
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aI)
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bU)
	Fn11411(m, f+36, f+47)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = ch
	m.G0 = f + aJ
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	J = b + 104
	ci = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cl
	if l == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
x:
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	az = by + 88
	C = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bx
	if C == 0 {
		goto R
	}
	bz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bA = *(*int32)(unsafe.Add(a, _consts[137]))
	if bA == 2 {
		goto S
	}
	bB = 0
	bC = m.G0
	o = bC - 16
	m.G0 = o
	aA = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = bB
	aB = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 143
	bD = *(*int32)(unsafe.Add(a, _consts[137]))
	if bD != 2 {
		goto T
	}
	Fn4273(m, aB)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = aA
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if bF == bE {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = o + 16
S:
	bG = *(*int32)(unsafe.Add(a, _consts[140]))
	if bz == bG {
		goto J
	}
	D = b + 64
	aC = 0
	bH = m.G0
	aD = 48
	e = bH - aD
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aC)
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bI)
	Fn11411(m, e+36, e+47)
	a = m.M
	b6 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = b9
	m.G0 = e + aD
U:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	F = b + 64
	ca = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cd
	goto a
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if a9 != 20225472 {
		goto V
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if U != -1 {
		ad = U
		goto t
	}
V:
	V = Fn2165(m, l2)
	a = m.M
	if V != -1 {
		ad = V
		goto t
	}
	k = Fn4125(m)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(k+4)))
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	if ba == W {
		goto W
	}
	Fn4105(m, k)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	l = -1
	goto n
t:
	be = Fn1781(m, l1, l2, ad, g+12)
	a = m.M
	if be != -3 {
		goto X
	}
	x = 0
	y = -1
k:
	*(*int32)(unsafe.Add(a, uint32(K))) = x
	l = y
	goto n
W:
	X = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if X != 20193232 {
		goto Y
	}
	Z = 17036955
	aa = W
Z:
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	bd = Fn4103(m, aa, Z, g)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto j
	}
	Fn2144(m, k)
	a = m.M
	goto j
Y:
	bb = Fn2627(m, X, 20193232)
	a = m.M
	if bb != 0 {
		goto aa
	}
	Y = 17036996
ab:
	bc = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = Y
	aa = bc
	goto Z
aa:
	Y = 17036955
	goto ab
X:
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if s == 0 {
		ae = 0
		x = ae
		y = ae
		goto k
	}
	af = 1
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		x = s
		y = af
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	x = s
	y = af
	goto k
z:
	Fn8670(m, bh, h+8)
	a = m.M
	goto o
f:
	br = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if br != 20225472 {
		goto ac
	}
	am = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if am != -1 {
		av = am
		goto u
	}
ac:
	an = Fn2165(m, t)
	a = m.M
	if an != -1 {
		av = an
		goto u
	}
	n = Fn4125(m)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	if bs == ao {
		goto ad
	}
	Fn4105(m, n)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	B = -1
	goto p
u:
	bw = Fn1781(m, l1, t, av, i+12)
	a = m.M
	if bw != -3 {
		goto ae
	}
	z = 0
	A = -1
m:
	*(*int32)(unsafe.Add(a, uint32(N))) = z
	B = A
	goto p
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ap != 20193232 {
		goto af
	}
	ar = 17036955
	as = ao
ag:
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	bv = Fn4103(m, as, ar, i)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto l
	}
	Fn2144(m, n)
	a = m.M
	goto l
af:
	bt = Fn2627(m, ap, 20193232)
	a = m.M
	if bt != 0 {
		goto ah
	}
	aq = 17036996
ai:
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = aq
	as = bu
	goto ag
ah:
	aq = 17036955
	goto ai
ae:
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if u == 0 {
		aw = 0
		z = aw
		A = aw
		goto m
	}
	ax = 1
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		z = u
		A = ax
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ay + 1
	z = u
	A = ax
	goto m
R:
	p = b + 64
	E = Fn12722(m, 8)
	a = m.M
	if E != 0 {
		goto aj
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn11406(m, o+4)
	a = m.M
	goto s
aj:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(E))) = 19765396
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aE)
	goto U
N:
	r = b + 104
	I = Fn12722(m, 8)
	a = m.M
	if I != 0 {
		goto ak
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn11406(m, q+4)
	a = m.M
	goto r
ak:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(I))) = 19765396
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aK)
	goto Q
M:
	if 1073741823 < Q {
		goto i
	}
	aO = Q + -1
	*(*int32)(unsafe.Add(a, _consts[143])) = aO
	if aO != 0 {
		goto i
	}
	Fn2144(m, 20214836)
	a = m.M
	goto i
F:
	if 1073741823 < S {
		goto g
	}
	aQ = S + -1
	*(*int32)(unsafe.Add(a, _consts[143])) = aQ
	if aQ != 0 {
		goto g
	}
	Fn2144(m, 20214836)
	a = m.M
	goto g
G:
	if d == 20150616 {
		goto c
	}
	goto d
al:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b3
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto v
	}
	Fn2144(m, j)
	a = m.M
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto w
	}
	Fn2144(m, d)
	a = m.M
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
H:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	Fn9195(m, b+16, b+12, b+8)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b2 != 1 {
		goto al
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
	goto h
}
func Fn9524(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var at, b, au, av, G, H, j, I, J, K, L, k, N, aw, c, r int32
	var O, P, ax, ay, Q, az, s, R, S, T, l, U, V, t, W, aA int32
	var u, n, aB, aC, aD, aE, aF, X, Y, aG, aH, g, v, w, x, Z int32
	var aa, ab, h, y, z, aI, aJ, o, ac, ad, aK, d, A, ae, B, af int32
	var aL, ag, C, D, aM, aN, aO, aP, aQ, E, ah, ai, F, aj, ak, aR int32
	var e, f, i, aS, aT, al, p, aU, q, aV, aW, am, an, ao, aX, aY int32
	var ap, aq, ar, as int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int64
	at = m.G0
	b = at - 176
	m.G0 = b
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&2 != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, _consts[144]))
	if 1073741823 < G {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = G + 1
k:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < H {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H + 1
l:
	j = Fn12723(m, 8)
	a = m.M
	if j == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 20187664
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
a:
	m.G0 = b + 176
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	if as != 0 {
		goto a
	}
	Fn2144(m, l1)
	a = m.M
	goto a
n:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < K {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L != 0 {
		goto q
	}
	k = Fn12723(m, 8)
	a = m.M
	if k == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 48
	*(*int32)(unsafe.Add(a, uint32(k))) = 19589733
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(N)
	goto d
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(aw)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		P = r
		goto r
	}
	O = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	P = O
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if ay&16 != 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < Q {
		s = P
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = Q + 1
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	s = az
t:
	if 1073741823 < s {
		goto e
	}
	R = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, _consts[88])) = T
	if T != 0 {
		goto f
	}
	Fn2144(m, 20225472)
	a = m.M
f:
	l = Fn12723(m, 8)
	a = m.M
	if l == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 50
	*(*int32)(unsafe.Add(a, uint32(l))) = 19589781
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(U)
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	V = Fn3114(m, c, b+32)
	a = m.M
	if V != 0 {
		goto u
	}
	t = b + 152
	W = b + 144
	aA = m.G0
	u = aA - 16
	m.G0 = u
	n = Fn4125(m)
	a = m.M
	if n == 0 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aC = *(*int32)(unsafe.Add(a, _consts[137]))
	if aC == 2 {
		goto w
	}
	Fn8564(m, u+15)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, _consts[140]))
	if aB == aD {
		goto x
	}
	Fn8565(m, W, n)
	a = m.M
y:
	m.G0 = u + 16
	aE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto g
	}
	Fn2144(m, c)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	aZ = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a1
	goto d
u:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 32
	Fn9529(m, b+104, b+76)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aH == -1 {
		goto z
	}
	g = Fn12723(m, 64)
	a = m.M
	if g != 0 {
		goto A
	}
	Fn8571(m, 4, 64)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8566(m, W)
	a = m.M
	goto y
b:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if a8 != 1 {
		goto B
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	aS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e == 0 {
		goto C
	}
	al = e
	p = f
D:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if aU != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[138]))
	if aV < aW {
		goto E
	}
	Fn8601(m, q)
	a = m.M
c:
	ao = al + -1
	if ao != 0 {
		al = ao
		p = p + 16
		goto D
	}
C:
	if i != 0 {
		Fn12726(m, f)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aT
	bc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = be
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[138]))
	if aX < aY {
		goto F
	}
	Fn8601(m, c)
	a = m.M
	goto a
A:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(g))) = a3
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 4
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	h = ab
	y = 16
	z = g
G:
	Fn9529(m, b+8, b+120)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aI == -1 {
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if h != aJ {
		E = z
		goto h
	}
	o = b + 92
	ac = 1
	ad = 16
	aK = m.G0
	d = aK - ad
	m.G0 = d
	A = ac + h
	if uint32(ac) <= uint32(A) {
		goto I
	}
	ae = 0
	Fn8633(m, ae, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	v = 4
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if !(Z <= 1073741823) {
		e = w
		f = v
		i = 0
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	if aa != 0 {
		e = w
		f = v
		i = 0
		goto b
	}
	Fn2144(m, x)
	a = m.M
	e = w
	f = v
	i = 0
	goto b
H:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	if ak != 0 {
		goto i
	}
	Fn2144(m, F)
	a = m.M
i:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = h
	f = z
	i = aR
	goto b
h:
	ah = E + y
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(ah))) = a7
	ai = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	h = ai
	y = y + 16
	z = E
	goto G
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	E = aQ
	goto h
I:
	B = 4
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ag = af << 1
	if uint32(A) < uint32(ag) {
		goto K
	}
	C = A
L:
	if uint32(C) < uint32(B) {
		goto M
	}
	D = C
N:
	Fn8635(m, d+B, af, aL, D, 4, ad)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aM != 1 {
		goto O
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, aN, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	C = ag
	goto L
M:
	D = B
	goto N
O:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aP
	m.G0 = d + 16
	goto J
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
E:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto c
	}
	Fn2144(m, q)
	a = m.M
	goto c
F:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn10098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bg, b, aM, bh, x, B, C, bi, aN, D, E, F, bj, h, G, aO int32
	var bk, aP, H, bl, bm, bn, bo, bp, bq, I, aQ, J, br, bs, aR, K int32
	var bt, aS, L, N, O, bu, i, P, aT, bv, aU, Q, bw, bx, by, bz int32
	var bA, bB, R, aV, S, bC, bD, l, d, T, p, U, V, W, bE, aW int32
	var q, X, Y, Z, aX, bF, r, aa, ab, f, ac, y, ad, bG, aY, bH int32
	var s, ae, af, z, ag, bI, aZ, bJ, t, ah, ai, aj, bK, a0, ak, al int32
	var am, bL, j, an, a1, bM, a2, ao, bN, bO, bP, bQ, bR, bS, ap, a3 int32
	var aq, bT, bU, a4, ar, bV, a5, as, at, au, bW, k, av, a6, bX, a7 int32
	var aw, bY, bZ, b0, b1, b2, b3, ax, a8, ay, b4, b5, n, e, az, u int32
	var aA, aB, aC, a9, b6, v, aD, aE, aF, b7, ba, w, aG, aH, g, c int32
	var o, b8, aI, bb, b9, aJ, bc, bd, A, ca, aK, be, cb, aL, bf int64
	bg = m.G0
	b = bg - 16
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bh == -1 {
		goto j
	}
	if aM == -1 {
		goto k
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if x == B {
		goto l
	}
	c = base.B2i32(B < x) - base.B2i32(x < B)
a:
	m.G0 = b + 16
	return c
k:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if -1 < A {
		goto m
	}
	aj = 0
	bK = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	ca = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca
	a0 = 4
	ak = aj
	al = aj
	aK = 0 - A
	am = aj
n:
	if ak != am {
		ap = a0
		a3 = am
		goto f
	}
	bL = m.G0
	j = bL - 16
	m.G0 = j
	an = 4
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = a1 << 1
	if uint32(an) < uint32(a2) {
		goto o
	}
	ao = an
p:
	Fn11199(m, j+an, a1, bM, ao)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bN != 1 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, bO, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ac = 0
	switch x {
	default:
	case 1:
		c = ac
		goto a
	case 2:
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y == ad {
		goto s
	}
	c = base.B2i32(uint32(ad) < uint32(y)) - base.B2i32(uint32(y) < uint32(ad))
	goto a
j:
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aM == -1 {
		goto t
	}
	if -1 < o {
		goto u
	}
	C = 0
	bi = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	b8 = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b))) = b8
	aN = 4
	D = C
	E = C
	aI = 0 - o
	F = C
v:
	if D != F {
		I = aN
		aQ = F
		goto g
	}
	bj = m.G0
	h = bj - 16
	m.G0 = h
	G = 4
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = aO << 1
	if uint32(G) < uint32(aP) {
		goto w
	}
	H = G
x:
	Fn11199(m, h+G, aO, bk, H)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bl != 1 {
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, bm, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.B2i32(bd < o) - base.B2i32(o < bd)
	goto a
d:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if l == U {
		goto z
	}
	f = base.B2i32(U < l) - base.B2i32(l < U)
b:
	if T == 0 {
		c = f
		goto a
	}
	Fn12726(m, p)
	a = m.M
	c = f
	goto a
u:
	if base.B2i32(o == 0) == 0 {
		goto A
	}
	aR = 0
	l = 1
	d = aR
	T = aR
	p = 4
	goto d
B:
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	l = 0
	d = J
	T = bs
	p = br
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(I+E))) = base.I32_wrap_i64(aI)
	J = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	bb = int64(uint64(aI) >> 32)
	if base.B2i32(bb == 0) == 0 {
		aN = I
		D = J
		E = E + 4
		aI = bb
		F = aQ
		goto v
	}
	goto B
C:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	I = bp
	aQ = bq
	goto g
w:
	H = aP
	goto x
y:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	m.G0 = h + 16
	goto C
A:
	K = 0
	bt = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	b9 = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
	aS = 4
	L = K
	N = K
	aJ = o
	O = K
D:
	if L != O {
		R = aS
		aV = O
		goto h
	}
	bu = m.G0
	i = bu - 16
	m.G0 = i
	P = 4
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aU = aT << 1
	if uint32(P) < uint32(aU) {
		goto E
	}
	Q = P
F:
	Fn11199(m, i+P, aT, bv, Q)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bw != 1 {
		goto G
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+8))
	by = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, bx, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	l = 2
	d = S
	T = bD
	p = bC
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(R+N))) = base.I32_wrap_i64(aJ)
	S = L + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	bc = int64(uint64(aJ) >> 32)
	if base.B2i32(bc == 0) == 0 {
		aS = R
		L = S
		N = N + 4
		aJ = bc
		O = aV
		goto D
	}
	goto H
I:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	R = bA
	aV = bB
	goto h
E:
	Q = aU
	goto F
G:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	m.G0 = i + 16
	goto I
z:
	V = 0
	switch l {
	default:
	case 1:
		f = V
		goto b
	case 2:
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == d {
		goto K
	}
	f = base.B2i32(uint32(d) < uint32(W)) - base.B2i32(uint32(W) < uint32(d))
	goto b
J:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == Z {
		goto L
	}
	f = base.B2i32(uint32(Z) < uint32(d)) - base.B2i32(uint32(d) < uint32(Z))
	goto b
K:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = -4
	q = d << 2
M:
	if q == 0 {
		f = V
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(bE+aW+q)))
	Y = *(*int32)(unsafe.Add(a, uint32(p+aW+q)))
	if X == Y {
		q = q + -4
		goto M
	}
	f = base.B2i32(uint32(Y) < uint32(X)) - base.B2i32(uint32(X) < uint32(Y))
	goto b
L:
	aX = -4
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = d << 2
N:
	if r == 0 {
		f = V
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p+aX+r)))
	ab = *(*int32)(unsafe.Add(a, uint32(bF+aX+r)))
	if aa == ab {
		r = r + -4
		goto N
	}
	f = base.B2i32(uint32(ab) < uint32(aa)) - base.B2i32(uint32(aa) < uint32(ab))
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == ag {
		goto O
	}
	c = base.B2i32(uint32(ag) < uint32(z)) - base.B2i32(uint32(z) < uint32(ag))
	goto a
s:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = -4
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = y << 2
P:
	if s == 0 {
		c = ac
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(bG+aY+s)))
	af = *(*int32)(unsafe.Add(a, uint32(bH+aY+s)))
	if ae == af {
		s = s + -4
		goto P
	}
	c = base.B2i32(uint32(af) < uint32(ae)) - base.B2i32(uint32(ae) < uint32(af))
	goto a
O:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = -4
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = z << 2
Q:
	if t == 0 {
		c = ac
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bI+aZ+t)))
	ai = *(*int32)(unsafe.Add(a, uint32(bJ+aZ+t)))
	if ah == ai {
		t = t + -4
		goto Q
	}
	c = base.B2i32(uint32(ai) < uint32(ah)) - base.B2i32(uint32(ah) < uint32(ai))
	goto a
e:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aA == n {
		goto R
	}
	g = base.B2i32(n < aA) - base.B2i32(aA < n)
c:
	if az == 0 {
		c = g
		goto a
	}
	Fn12726(m, u)
	a = m.M
	c = g
	goto a
m:
	if base.B2i32(A == 0) == 0 {
		goto S
	}
	a4 = 0
	n = 1
	e = a4
	az = a4
	u = 4
	goto e
T:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	n = 0
	e = aq
	az = bU
	u = bT
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(ap+al))) = base.I32_wrap_i64(aK)
	aq = ak + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	be = int64(uint64(aK) >> 32)
	if base.B2i32(be == 0) == 0 {
		a0 = ap
		ak = aq
		al = al + 4
		aK = be
		am = a3
		goto n
	}
	goto T
U:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = bR
	a3 = bS
	goto f
o:
	ao = a2
	goto p
q:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bQ
	m.G0 = j + 16
	goto U
S:
	ar = 0
	bV = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bV
	cb = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b))) = cb
	a5 = 4
	as = ar
	at = ar
	aL = A
	au = ar
V:
	if as != au {
		ax = a5
		a8 = au
		goto i
	}
	bW = m.G0
	k = bW - 16
	m.G0 = k
	av = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = a6 << 1
	if uint32(av) < uint32(a7) {
		goto W
	}
	aw = av
X:
	Fn11199(m, k+av, a6, bX, aw)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bY != 1 {
		goto Y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, bZ, b0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)))
	n = 2
	e = ay
	az = b5
	u = b4
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(ax+at))) = base.I32_wrap_i64(aL)
	ay = as + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	bf = int64(uint64(aL) >> 32)
	if base.B2i32(bf == 0) == 0 {
		a5 = ax
		as = ay
		at = at + 4
		aL = bf
		au = a8
		goto V
	}
	goto Z
aa:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = b2
	a8 = b3
	goto i
W:
	aw = a7
	goto X
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	m.G0 = k + 16
	goto aa
R:
	aB = 0
	switch n {
	default:
	case 1:
		g = aB
		goto c
	case 2:
		goto ab
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == aC {
		goto ac
	}
	g = base.B2i32(uint32(aC) < uint32(e)) - base.B2i32(uint32(e) < uint32(aC))
	goto c
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aF == e {
		goto ad
	}
	g = base.B2i32(uint32(e) < uint32(aF)) - base.B2i32(uint32(aF) < uint32(e))
	goto c
ac:
	a9 = -4
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = e << 2
ae:
	if v == 0 {
		g = aB
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u+a9+v)))
	aE = *(*int32)(unsafe.Add(a, uint32(b6+a9+v)))
	if aD == aE {
		v = v + -4
		goto ae
	}
	g = base.B2i32(uint32(aE) < uint32(aD)) - base.B2i32(uint32(aD) < uint32(aE))
	goto c
ad:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = -4
	w = e << 2
af:
	if w == 0 {
		g = aB
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b7+ba+w)))
	aH = *(*int32)(unsafe.Add(a, uint32(u+ba+w)))
	if aG == aH {
		w = w + -4
		goto af
	}
	g = base.B2i32(uint32(aH) < uint32(aG)) - base.B2i32(uint32(aG) < uint32(aH))
	goto c
}
func Fn10531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bc, b, bd, ak, al, be, bf, bg, r, bh, bi, J, g, bj, s, K int32
	var L, c, am, an, bk, bl, t, bm, u, v, N, ao, h, ap, bn, O int32
	var P, Q, R, aq, S, ar, as, bo, bp, at, T, au, bq, e, av, aw int32
	var br, bs, w, bt, x, y, U, ax, i, ay, bu, V, W, X, Y, az int32
	var Z, aA, aB, bv, bw, aC, aa, aD, aE, bx, by, bz, z, A, bA, bB int32
	var aF, B, bC, bD, bE, bF, l, aG, aH, bG, bH, bI, bJ, C, aI, bK int32
	var aJ, d, bL, n, D, aK, E, aL, aM, aN, aO, f, o, aP, bM, bN int32
	var bO, bP, aQ, bQ, p, aR, bR, aS, aT, aU, aV, bS, q, ab, bT, j int32
	var bU, F, ac, ad, aW, aX, bV, bW, G, bX, H, I, ae, aY, k, aZ int32
	var bY, af, ag, ah, ai, a0, aj, a1, a2, a3, a4, bZ, b0, b1, a5, a6 int32
	var b2, a7, b3, b4, b5, b6, b7, b8, a8, a9, ba, bb, b9, ca, cb, cc int64
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs int64
	var ct int64
	var cu, cv, cw float64
	_ = bv
	bc = m.G0
	b = bc - 192
	m.G0 = b
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if ak == 2 {
		goto x
	}
	al = ak
y:
	if al&1 == 0 {
		goto z
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if be&255 == 0 {
		goto A
	}
z:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((bf+-1)&255) {
		goto B
	}
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(bg)
B:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+64))
	if bh == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bi == -2147483643 {
		goto C
	}
	J = Fn12723(m, 72)
	a = m.M
	if J != 0 {
		goto D
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8571(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 192
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto g
	}
	Fn2144(m, z)
	a = m.M
g:
	if A != 0 {
		goto G
	}
	f = b + 40
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aP + 1
H:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if bM == 3 {
		goto I
	}
	bN = Fn8991(m, f)
	a = m.M
	aQ = bN
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	p = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aR + 1
K:
	bR = Fn4118(m, p, o)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto h
	}
	Fn2144(m, p)
	a = m.M
h:
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto i
	}
	Fn2144(m, o)
	a = m.M
i:
	if bR != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cl = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cs
	bS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bS
	goto a
M:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aL
	goto a
e:
	Fn10563(m, b+112, l2)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bx == 0 {
		goto P
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b))) = bb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bb
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = ba
	ca = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = a9
	cb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = a8
	cc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cc
	by = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = by
	goto a
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+116))
	aC = bw + T<<2
	aa = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		aL = aa
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aE != 0 {
		aL = aE
		goto j
	}
	goto e
D:
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if av < 0 {
		goto R
	}
	aw = 3
S:
	switch aw {
	default:
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
b:
	aB = b + 112
	Fn10560(m, aB, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	bv = 0
	b4 = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b4
	b5 = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b5
	b6 = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b6
	b7 = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = b7
	b8 = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = b8
	base.MemoryCopy(m, J, aB, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	Fn9637(m, b+32)
	a = m.M
	goto e
C:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	at = Fn10597(m, r+64, bo, bp)
	a = m.M
	if at == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(r)+120))
	if uint32(T) < uint32(au) {
		goto Q
	}
	bq = m.G0
	e = bq - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	a7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a7 | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a7 | base.I64_extend_i32_u(e+12)
	Fn8594(m, 16778292, e+16, 19575956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g != 0 {
		goto aa
	}
	K = 1
k:
	L = Fn12723(m, 72)
	a = m.M
	if L == 0 {
		goto N
	}
	c = b + 32
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am < 0 {
		goto ab
	}
	an = 3
ac:
	switch an {
	default:
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
c:
	as = b + 112
	Fn10560(m, as, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -2147483564
	base.MemoryCopy(m, L, as, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
x:
	al = bd
	goto y
aa:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = Fn12723(m, g)
	a = m.M
	if s == 0 {
		goto O
	}
	if g == 0 {
		K = s
		goto k
	}
	base.MemoryCopy(m, s, bj, g)
	K = s
	goto k
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	goto c
l:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn8633(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn8633(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	S = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
	if ar < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	goto c
ai:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
	if 0 <= aq {
		goto ak
	}
	goto l
ah:
	ao = -1
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bn != ao {
		goto an
	}
	P = ap
	Q = ao
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	cu = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cu
	goto c
af:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t != 0 {
		goto ao
	}
	N = 4
n:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	b2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b2
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bk)
	goto c
ab:
	an = am ^ -2147483648
	goto ac
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = t << 2
	v = Fn12722(m, u)
	a = m.M
	if v == 0 {
		goto am
	}
	if u == 0 {
		N = v
		goto n
	}
	base.MemoryCopy(m, v, bm, u)
	N = v
	goto n
an:
	if h == 0 {
		P = 1
		Q = 0
		goto m
	}
	O = Fn12722(m, h)
	a = m.M
	if O == 0 {
		goto al
	}
	if h == 0 {
		goto ap
	}
	base.MemoryCopy(m, O, ap, h)
ap:
	P = O
	Q = h
	goto m
aq:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	goto b
o:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8633(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn8633(m, 4, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
	if aA < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	goto b
Y:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
	if 0 <= az {
		goto aq
	}
	goto o
X:
	ax = -1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bu != ax {
		goto at
	}
	W = ay
	X = ax
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	cv = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = cv
	goto b
V:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w != 0 {
		goto au
	}
	U = 4
q:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	b3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b3
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(br)
	goto b
R:
	aw = av ^ -2147483648
	goto S
au:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = w << 2
	y = Fn12722(m, x)
	a = m.M
	if y == 0 {
		goto as
	}
	if x == 0 {
		U = y
		goto q
	}
	base.MemoryCopy(m, y, bt, x)
	U = y
	goto q
at:
	if i == 0 {
		W = 1
		X = 0
		goto p
	}
	V = Fn12722(m, i)
	a = m.M
	if V == 0 {
		goto ar
	}
	if i == 0 {
		goto av
	}
	base.MemoryCopy(m, V, ay, i)
av:
	W = V
	X = i
	goto p
P:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	A = Fn862(m, bz, z)
	a = m.M
	if A != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
		aM = 0
		goto f
	}
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = bB + 88
	B = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bA
	if B == 0 {
		goto aw
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bD = *(*int32)(unsafe.Add(a, _consts[137]))
	if bD == 2 {
		goto ax
	}
	bE = 0
	bF = m.G0
	l = bF - 16
	m.G0 = l
	aG = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = bE
	aH = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 191
	bG = *(*int32)(unsafe.Add(a, _consts[137]))
	if bG != 2 {
		goto ay
	}
	Fn4273(m, aH)
	a = m.M
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = aG
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if bI == bH {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = l + 16
ax:
	bJ = *(*int32)(unsafe.Add(a, _consts[140]))
	if bC == bJ {
		goto M
	}
	C = b + 80
	aI = 0
	bK = m.G0
	aJ = 48
	d = bK - aJ
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aI)
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bL)
	Fn11411(m, d+36, d+47)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = cg
	m.G0 = d + aJ
az:
	E = b + 80
	ch = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ck
	aM = 1
	goto f
aw:
	n = b + 80
	D = Fn12722(m, 8)
	a = m.M
	if D != 0 {
		goto aA
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn11406(m, l+4)
	a = m.M
	goto r
aA:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(D))) = 19765396
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aK)
	goto az
L:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto aB
	}
	ac = 1
s:
	ad = Fn12723(m, 72)
	a = m.M
	if ad == 0 {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aW < 0 {
		goto aC
	}
	aX = 3
aD:
	switch aX {
	default:
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
		goto aG
	case 4:
		goto aH
	case 5:
		goto aI
	case 6:
		goto aJ
	case 7:
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
d:
	a2 = b + 112
	Fn10560(m, a2, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -1
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -2147483613
	base.MemoryCopy(m, ad, a2, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if bT == a3 {
		goto a
	}
	if ab == 0 {
		goto aL
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a4 == 0 {
		goto aM
	}
	m.T0[a4].(func(*base.Module, int32))(m, ab)
	a = m.M
aM:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if bZ == 0 {
		goto a
	}
	Fn12726(m, ab)
	a = m.M
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	goto a
t:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bO != 1 {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bP != 0 {
		goto t
	}
	aQ = b + 64
	goto J
aB:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = Fn12723(m, j)
	a = m.M
	if F == 0 {
		goto F
	}
	if j == 0 {
		ac = F
		goto s
	}
	base.MemoryCopy(m, F, bU, j)
	ac = F
	goto s
aN:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	goto d
u:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn8633(m, 4, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1 + 1
	if a1 < 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	goto d
aJ:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a0 + 1
	if 0 <= a0 {
		goto aN
	}
	goto u
aI:
	aY = -1
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bY != aY {
		goto aQ
	}
	ag = aZ
	ah = aY
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto d
aH:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	cw = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = cw
	goto d
aG:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G != 0 {
		goto aR
	}
	ae = 4
w:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	goto d
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	ct = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ct
	goto d
aE:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bV)
	goto d
aC:
	aX = aW ^ -2147483648
	goto aD
aR:
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	H = G << 2
	I = Fn12722(m, H)
	a = m.M
	if I == 0 {
		goto aP
	}
	if H == 0 {
		ae = I
		goto w
	}
	base.MemoryCopy(m, I, bX, H)
	ae = I
	goto w
aQ:
	if k == 0 {
		ag = 1
		ah = 0
		goto v
	}
	af = Fn12722(m, k)
	a = m.M
	if af == 0 {
		goto aO
	}
	if k == 0 {
		goto aS
	}
	base.MemoryCopy(m, af, aZ, k)
aS:
	ag = af
	ah = k
	goto v
aL:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[138]))
	if !(b0 < b1) {
		Fn8601(m, q)
		a = m.M
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto a
	}
	Fn2144(m, q)
	a = m.M
	goto a
}
func Fn10569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ch, b, o, ci, cj, ck, cl, cm, aw, p, cn, v, co, cp, ax, ay int32
	var az, q, aA, A, aB, k, cq, cr, cs, V, aC, aD, aE, aF, W, aG int32
	var B, aH, aI, X, C, w, Y, D, Z, aJ, aK, aL, ct, aM, c, aN int32
	var cu, cv, cw, cx, cy, aO, E, x, aP, h, aQ, y, aa, aR, aS, cz int32
	var cA, ab, ac, ad, aT, aU, aV, aW, aX, ae, F, aY, aZ, cB, a0, G int32
	var a1, cC, a2, cD, cE, H, I, cF, l, a3, cG, a4, af, a5, cH, cI int32
	var cJ, cK, cL, ag, a6, ah, a7, cM, cN, a8, a9, ba, J, K, ai, aj int32
	var bb, cO, bc, cP, cQ, L, N, cR, cS, bd, i, be, bf, bg, bh, bi int32
	var ak, bj, cT, bk, cU, r, f, al, am, cV, j, an, bl, ao, cW, cX int32
	var bm, cY, cZ, c0, e, c1, bn, bo, s, ap, c2, c3, c4, bp, bq, c5 int32
	var z, c6, c7, br, O, c8, c9, da, db, t, bs, bt, dc, dd, de, df int32
	var bu, dg, bv, d, dh, u, P, bw, bx, by, bz, bA, bB, di, g, aq int32
	var dj, dk, bC, dl, bD, ar, dm, dn, bE, as, at, bF, do, bG, dp, dq int64
	var dr, ds, bH, bI, Q, bJ, bK, R, bL, n, bM, bN, S, bO, bP, bQ int64
	var bR, T, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int64
	var b6, b7, b8, b9, ca, cb, au, cc, cd, U, ce, av, dt, cf, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, cg int64
	_, _, _, _ = cj, ck, co, cw
	ch = m.G0
	b = ch - 96
	m.G0 = b
	if l0 != -2147483641 {
		aq = 0
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if ci != 1 {
		goto p
	}
	cj = 0
	dj = *(*int64)(unsafe.Add(a, _consts[153]))
	dk = *(*int64)(unsafe.Add(a, _consts[154]))
	bD = dj
	ar = dk
q:
	cm = 0
	*(*int64)(unsafe.Add(a, _consts[154])) = ar + 1
	aw = 4
	p = b + 48
	cn = m.G0
	v = cn - 16
	m.G0 = v
	if o != 0 {
		goto r
	}
	co = 0
	dm = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(p))) = dn
s:
	m.G0 = v + 16
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W != 0 {
		goto t
	}
	J = cm
	K = aw
	ai = 1
f:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj == 0 {
		goto u
	}
	bb = aj << 2 & -8
	if bb+aj != -17 {
		cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
		Fn12726(m, cO-bb+-8)
		a = m.M
	}
u:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cQ = 0
	L = *(*int32)(unsafe.Add(a, _consts[84]))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[157])))
	if N == cQ {
		goto v
	}
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[157]))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[158]))) = cS + -1
	Fn2197(m, N)
	a = m.M
	i = N
w:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[84]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+3836)))
	bh = bg + 4
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ak = i + -8
	*(*int32)(unsafe.Add(a, uint32(bi))) = ak
	bj = i + -4
	cT = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi | cT&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = be
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = be
	bk = bf + 3824
	cU = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cU + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bg
	*(*int32)(unsafe.Add(a, uint32(bh))) = ak
	r = i
x:
	if r == 0 {
		goto y
	}
	if J == 0 {
		goto g
	}
	f = b + 56
	al = J << 2
z:
	am = *(*int32)(unsafe.Add(a, uint32(K+-4+al)))
	if uint32(am) < uint32(bc) {
		goto A
	}
	cV = m.G0
	j = cV - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = am
	cf = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cf | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cf | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19608856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 96
	return aq
p:
	Fn10624(m, b+48)
	a = m.M
	ck = 0
	cl = 1
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(cl)
	bC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[153])) = bC
	dl = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bD = bC
	ar = dl
	goto q
r:
	if uint32(o) < 15 {
		goto B
	}
	if 536870911 < uint32(o) {
		goto C
	}
	cp = base.I32_div_u_s(o<<3, int32(7))
	q = int32(1) << (uint(32-base.I32_clz(cp+-1)) % 32)
D:
	bE = base.I64_extend_i32_u(aw) * base.I64_extend_i32_u(q)
	if base.I32_wrap_i64(int64(uint64(bE)>>32)) != 0 {
		goto b
	}
	aA = base.I32_wrap_i64(bE)
	if 4294967288 < uint32(aA) {
		goto b
	}
	A = q + 8
	aB = (aA + 7) & -8
	k = A + aB
	if uint32(k) < uint32(A) {
		goto b
	}
	if 2147483640 < uint32(k) {
		goto b
	}
	if k != 0 {
		goto E
	}
	aC = 8
F:
	aD = aC + aB
	if A == 0 {
		goto G
	}
	base.MemoryFill(m, aD, int32(255), A)
G:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	aE = q + -1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if uint32(q) < 9 {
		goto H
	}
	aF = int32(uint32(q)>>3) * 7
I:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aF
	goto s
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ax = 4
	ay = 8
	if uint32(o) < uint32(ax) {
		goto J
	}
	az = o&ay + ay
K:
	q = az
	goto D
J:
	az = ax
	goto K
E:
	if 7 < uint32(k) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	cq = Fn12730(m, v+12, 8, k)
	a = m.M
	if cq != 0 {
		goto M
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	V = cr
N:
	if V != 0 {
		aC = V
		goto F
	}
M:
	Fn8571(m, 8, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cs = Fn12722(m, k)
	a = m.M
	V = cs
	goto N
H:
	aF = aE
	goto I
t:
	aG = W << 2
	B = Fn12723(m, aG)
	a = m.M
	if B == 0 {
		goto O
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aI != 0 {
		goto P
	}
	J = aH
	K = B
	ai = 0
	goto f
O:
	Fn8571(m, 4, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = X + aI<<5
	w = 0
	Y = B
Q:
	D = C + -32
	as = *(*int64)(unsafe.Add(a, uint32(b)+64))
	at = *(*int64)(unsafe.Add(a, uint32(b)+72))
	Z = C + -28
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aK = C + -24
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	bF = 0
	ct = m.G0
	aM = 80
	c = ct - aM
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bF
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bF
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = at ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = at ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = as ^ 8317987319222330741
	aN = c + 8
	Fn9718(m, aN, aJ, aL)
	a = m.M
	cu = 255
	*(*uint8)(unsafe.Add(a, uint32(c)+79)) = uint8(cu)
	Fn9718(m, aN, c+79, 1)
	a = m.M
	do = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(c)+24))
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(c)+64)))
	dq = *(*int64)(unsafe.Add(a, uint32(c)+56))
	dr = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ds = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + aM
	bH = dq | dp<<56
	bI = dr ^ bH
	Q = 16
	bJ = bI + ds
	bK = base.I64_rotl(bI, Q) ^ bJ
	R = 21
	bL = bG + do
	n = 32
	bM = bK + base.I64_rotl(bL, n)
	bN = base.I64_rotl(bK, R) ^ bM
	S = 13
	bO = base.I64_rotl(bG, S) ^ bL
	bP = bJ + bO
	bQ = bN + (base.I64_rotl(bP, n) ^ 255)
	bR = base.I64_rotl(bN, Q) ^ bQ
	T = 17
	bS = bP ^ base.I64_rotl(bO, T)
	bT = bM ^ bH + bS
	bU = bR + base.I64_rotl(bT, n)
	bV = base.I64_rotl(bR, R) ^ bU
	bW = bT ^ base.I64_rotl(bS, S)
	bX = bW + bQ
	bY = bV + base.I64_rotl(bX, n)
	bZ = base.I64_rotl(bV, Q) ^ bY
	b0 = bX ^ base.I64_rotl(bW, T)
	b1 = b0 + bU
	b2 = bZ + base.I64_rotl(b1, n)
	b3 = base.I64_rotl(bZ, R) ^ b2
	b4 = base.I64_rotl(b0, S) ^ b1
	b5 = b4 + bY
	b6 = b3 + base.I64_rotl(b5, n)
	b7 = base.I64_rotl(b4, T) ^ b5
	b8 = base.I64_rotl(b7, S) ^ (b7 + b2)
	b9 = b8 + b6
	ca = base.I64_rotl(base.I64_rotl(b3, Q)^b6, R) ^ base.I64_rotl(b8, T) ^ base.I64_rotl(b9, n) ^ b9
	cv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cv != 0 {
		aO = aJ
		E = aL
		goto R
	}
	cw = Fn10626(m, b+48, b+64)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(Z)))
	cy = *(*int32)(unsafe.Add(a, uint32(aK)))
	aO = cx
	E = cy
R:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cb = int64(uint64(ca) >> 25)
	aP = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aQ = aP
	y = x & base.I32_wrap_i64(ca)
	aa = Z
	aR = aP
S:
	au = *(*int64)(unsafe.Add(a, uint32(h+y)))
	cc = au ^ cb&127*72340172838076673
	cd = (cc ^ -1) & (cc + -72340172838076673) & -9187201950435737472
	if cd == 0 {
		goto T
	}
	U = cd
U:
	aS = *(*int32)(unsafe.Add(a, uint32(h-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(U)))>>3)+y)&x<<2+-4)))
	cz = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if E != cz {
		goto V
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ab = 0
	if E == ab {
		ae = ab
		goto h
	}
	ac = aO
	ad = cA
	aT = E
W:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aU != aV {
		goto X
	}
	aW = 1
	aX = aT + -1
	if aX != 0 {
		ac = ac + aW
		ad = ad + aW
		aT = aX
		goto W
	}
	ae = ab
h:
	if ae == 0 {
		ah = w
		a7 = Y
		goto i
	}
V:
	ce = (U + -1) & U
	if ce != 0 {
		U = ce
		goto U
	}
T:
	av = au & -9187201950435737472
	if aR == 1 {
		F = aa
		goto Y
	}
	if av == 0 {
		goto Z
	}
	F = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(av)))>>3) + y) & x
Y:
	if av&(au<<1) != 0 {
		goto aa
	}
	a8 = F
	a9 = 1
ab:
	ba = aQ + 8
	aQ = ba
	y = (ba + y) & x
	aa = a8
	aR = a9
	goto S
Z:
	a8 = aa
	a9 = 0
	goto ab
i:
	if X != D {
		C = D
		w = ah
		Y = a7
		goto Q
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = ah
	K = cN
	ai = base.B2i32(cM == 0)
	goto f
X:
	ae = aU - aV
	goto h
aa:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(h+F))))
	if aY < 0 {
		a0 = aY
		G = F
		goto ac
	}
	dt = *(*int64)(unsafe.Add(a, uint32(h)))
	aZ = int32(uint32(base.I32_wrap_i64(base.I64_ctz(dt&-9187201950435737472))) >> 3)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(h+aZ))))
	a0 = cB
	G = aZ
ac:
	a1 = base.I32_wrap_i64(cb) & 127
	*(*uint8)(unsafe.Add(a, uint32(h+G))) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(h+(G+-8)&x+8))) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(h-G<<2+-4))) = D
	cC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cC + a2
	cD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD - a0&a2
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w != cE {
		ag = Y
		goto j
	}
	H = 4
	I = b + H
	cF = m.G0
	l = cF - 16
	m.G0 = l
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	cG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a4 = a3 << 1
	if uint32(H) < uint32(a4) {
		goto ad
	}
	af = H
ae:
	a5 = 4
	Fn12063(m, l+H, a3, cG, af, a5, a5)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cH != 1 {
		goto af
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, cI, cJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(ag+w<<2))) = int32(uint32(D-X) >> 5)
	a6 = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	ah = a6
	a7 = ag
	goto i
ag:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = cL
	goto j
ad:
	af = a4
	goto ae
af:
	cK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = af
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cK
	m.G0 = l + 16
	goto ag
g:
	if ai != 0 {
		aq = r
		goto c
	}
	Fn12726(m, K)
	a = m.M
	aq = r
	goto c
a:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dJ
	di = m.G0
	g = di - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 48
	cg = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cg)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cg)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 19608872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn8570(m, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bd = Fn4220(m, 20190240)
	a = m.M
	if bd != 0 {
		i = bd
		goto w
	}
	Fn1777(m, 20193444)
	a = m.M
	r = 0
	goto x
A:
	an = cP + am<<5
	bl = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an+8)))
	if -1 < ao {
		goto aj
	}
	cW = 0
	cX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cX, 16907809)
	a = m.M
	e = cW
d:
	if e == 0 {
		goto ai
	}
	Fn10563(m, b+48, an+16)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c1 != 1 {
		goto ak
	}
	du = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto a
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
aj:
	if bl != 0 {
		bm = 0
		cY = Fn3050(m, bl, ao, 1, bm, bm)
		a = m.M
		e = cY
		goto d
	}
	if ao == 0 {
		e = 20275416
		goto d
	}
	cZ = 0
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, c0, 16907861)
	a = m.M
	e = cZ
	goto d
ak:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(r+4)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if c2&32 != 0 {
		goto al
	}
	if ap == 20193232 {
		goto am
	}
	c3 = Fn2627(m, ap, 20193232)
	a = m.M
	if c3 == 0 {
		goto an
	}
am:
	c4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, c4, 16792923)
	a = m.M
	z = -1
k:
	if -1 < z {
		goto l
	}
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[0]))
	br = c7 + 88
	O = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = c6
	if O == 0 {
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c9 = *(*int32)(unsafe.Add(a, _consts[137]))
	if c9 == 2 {
		goto ap
	}
	da = 0
	db = m.G0
	t = db - 16
	m.G0 = t
	bs = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = da
	bt = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b + 95
	dc = *(*int32)(unsafe.Add(a, _consts[137]))
	if dc != 2 {
		goto aq
	}
	Fn4273(m, bt)
	a = m.M
	dd = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = bs
	de = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if de == dd {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = t + 16
ap:
	df = *(*int32)(unsafe.Add(a, _consts[140]))
	if c8 == df {
		goto ah
	}
	bu = 0
	dg = m.G0
	bv = 48
	d = dg - bv
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(bu)
	dh = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(dh)
	Fn11411(m, d+36, d+47)
	a = m.M
	dy = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = dB
	m.G0 = d + bv
	dC = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dF
l:
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by != 0 {
		goto n
	}
	Fn2144(m, s)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto o
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
	if 0 <= z {
		goto e
	}
	goto a
al:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
ar:
	bq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bq {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bq + 1
as:
	c5 = Fn1792(m, r, e, s)
	a = m.M
	z = c5
	goto k
an:
	Fn4147(m, 16960634, 2799)
	a = m.M
	z = -1
	goto k
ao:
	u = b + 16
	P = Fn12722(m, 8)
	a = m.M
	if P != 0 {
		goto at
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn11406(m, t+4)
	a = m.M
	goto m
at:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(P))) = 19765396
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bw)
	goto l
e:
	bB = al + -4
	if bB != 0 {
		al = bB
		goto z
	}
	goto g
o:
	if z < 0 {
		goto a
	}
	goto e
	goto e
}
func Fn10894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aa, bn, bo, ab, ac float64
	var bp, b, h, ad, ae, bq, af, br, bs, bt, s, ag, ah, bu, bv, bw int32
	var bx, f, by, bz, ai, C, bA, bB, bC, bD, t, aj, ak, bE, bF, bG int32
	var bH, D, al, bI, am, e, bJ, u, E, an, g, ao, bK, i, bL, j int32
	var bM, ap, bN, bO, bP, aq, ar, bQ, bR, L, bS, N, as, w, at, au int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, av, b2, k, aw, O, b3, ax int32
	var P, Q, b4, F, b5, ay, b6, x, az, aA, y, G, aB, aC, aD, R int32
	var aE, b7, b8, aF, aG, b9, z, ca, cb, cc, cd, ce, l, H, aH, aI int32
	var aJ, aK, cf, cg, d, aL, aM, I, q, ch, v, S, aN, ci, A, cj int32
	var aO, aP, n, o, p, T, aQ, U, V, aR, aS, aT, W, aU, ck, aV int32
	var X, Y, aW, aX, r, aY, cl, c, cm, cn, J, co, aZ, a0, a1, a2 int32
	var a3, a4, B, a5, a6, cp, cq, cr, cs, ct, a7, a8, a9, ba, bb, cu int32
	var cv, K, cw, cx int32
	var cy, bc, bd, be, bf, bg, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int64
	var cJ, cK, Z, bh, cL, cM, cN, cO, bi, bj, bk, bl, bm, cP, cQ, cR int64
	var cS, cT int64
	aa = float64(0)
	bp = m.G0
	b = bp - 192
	m.G0 = b
	if l2 != 1 {
		goto v
	}
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	ae = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	cy = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cy
	bq = 0
	bc = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bc
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ae
	af = 1
	a7 = h
	a8 = bq
	a9 = af
	ba = af
	bb = 0
	ab = aa
	ac = aa
y:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+3))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+33)) = cv
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bb)
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = ab
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0))) = a8
z:
	m.G0 = b + 192
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = K
	goto z
A:
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(cx)
	goto i
B:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if cw == 2 {
		goto A
	}
	goto i
v:
	br = *(*int32)(unsafe.Add(a, _consts[164]))
	if br == 2 {
		goto D
	}
	bs = 0
	bt = m.G0
	s = bt - 16
	m.G0 = s
	ag = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = bs
	ah = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b + 191
	bu = *(*int32)(unsafe.Add(a, _consts[164]))
	if bu != 2 {
		goto E
	}
	Fn4273(m, ah)
	a = m.M
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = ag
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if bw == bv {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = s + 16
D:
	bx = *(*int32)(unsafe.Add(a, _consts[165]))
	f = Fn862(m, bx, l3)
	a = m.M
	if f != 0 {
		goto F
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bz + 88
	C = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = by
	if C == 0 {
		goto G
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bB = *(*int32)(unsafe.Add(a, _consts[137]))
	if bB == 2 {
		goto H
	}
	bC = 0
	bD = m.G0
	t = bD - 16
	m.G0 = t
	aj = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = bC
	ak = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b + 191
	bE = *(*int32)(unsafe.Add(a, _consts[137]))
	if bE != 2 {
		goto I
	}
	Fn4273(m, ak)
	a = m.M
	bF = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = aj
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if bG == bF {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = t + 16
H:
	bH = *(*int32)(unsafe.Add(a, _consts[140]))
	if bA == bH {
		goto C
	}
	D = b + 144
	al = 0
	bI = m.G0
	am = 48
	e = bI - am
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(al)
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bJ)
	Fn11411(m, e+36, e+47)
	a = m.M
	cz = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(D))) = cC
	m.G0 = e + am
	cD = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cG
J:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cK
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
K:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if bK == 3 {
		goto L
	}
	i = b + 48
	bL = m.G0
	j = bL - 16
	m.G0 = j
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ap)
	if bM != ap {
		goto m
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = bN
	bP = Fn4272(m)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(aq)
	if aq == ar {
		goto M
	}
	Fn4273(m, bP)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = bO
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if bR == bQ {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	Z = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if Z == 0 {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = Z
	L = *(*int32)(unsafe.Add(a, _consts[166]))
	if 2 < uint32(L) {
		goto O
	}
	bS = Fn11390(m, L)
	a = m.M
	w = bS
P:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = at + -1
	bh = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if at != 1 {
		goto Q
	}
	Fn11391(m, w)
	a = m.M
Q:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bh
	if Z == bh {
		goto R
	}
N:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(au)
	bT = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = au
	bU = Fn4272(m)
	a = m.M
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+28)))
	if bV == 3 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	Fn11404(m, b+76, j+8)
	a = m.M
S:
	Fn4273(m, bU)
	a = m.M
	bW = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = bT
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if bX == bW {
		goto T
	}
	Fn8563(m)
	a = m.M
T:
	bY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bY != 1 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bZ != 0 {
		goto n
	}
	m.G0 = j + 16
	av = b + 72
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(av)))
	k = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aw + 1
V:
	O = 0
	if k == O {
		l = O
		goto a
	}
	if g == 0 {
		l = O
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(b3+84)))
	if ax&67108864 == 0 {
		goto W
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	b4 = Fn3721(m, Q, 2)
	a = m.M
	if b4 == P {
		goto X
	}
	F = Q + 88
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = ay
	b6 = *(*int32)(unsafe.Add(a, _consts[101]))
	x = Fn3052(m, 16924155)
	a = m.M
	if x == ay {
		goto e
	}
	Fn4107(m, Q, b6, x)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto e
	}
	Fn2144(m, x)
	a = m.M
e:
	y = 0
	Fn4119(m, 16924106, y)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = b5
	if G == y {
		l = y
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aB {
		l = y
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aC
	if aC != 0 {
		l = y
		goto a
	}
	Fn2144(m, G)
	a = m.M
	H = 0
f:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto o
	}
	Fn2144(m, k)
	a = m.M
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto p
	}
	Fn2144(m, g)
	a = m.M
p:
	if H != 0 {
		goto Y
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cN
	cf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	n = cg
	o = cf
	p = 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	cP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cR
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a6 == -1 {
		K = a5
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+41))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+3)) = cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	bn = *(*float64)(unsafe.Add(a, uint32(b)+32))
	bo = *(*float64)(unsafe.Add(a, uint32(b)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a7 = ct
	a8 = a6
	a9 = cs
	ba = a5
	bb = cr
	ab = bn
	ac = bo
	goto y
E:
	Fn10478(m, s+4)
	a = m.M
	goto k
F:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if T == 20158236 {
		goto q
	}
	aQ = 20158236
	U = *(*int32)(unsafe.Add(a, uint32(T+172)))
	if U != 0 {
		goto Z
	}
	V = T
aa:
	if V != aQ {
		goto ab
	}
	Y = 1
r:
	if Y != 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, _consts[167]))
	if 1073741823 < aW {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = aW + 1
ac:
	aX = 8
	r = b + aX
	aY = 20158236
	cl = m.G0
	c = cl - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + aX
	cm = Fn9156(m, c+16, c+44)
	a = m.M
	if cm != 0 {
		goto ad
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cn
	cS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cS
	J = Fn12722(m, 12)
	a = m.M
	if J == 0 {
		goto ae
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = co
	cT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(J))) = cT
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+36)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = J
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = a0
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[167]))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, _consts[167])) = a2
	if a2 != 0 {
		goto s
	}
	Fn2144(m, aY)
	a = m.M
s:
	m.G0 = c + 64
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 == 0 {
		goto t
	}
	goto g
G:
	u = b + 104
	E = Fn12722(m, 8)
	a = m.M
	if E != 0 {
		goto af
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn11406(m, t+4)
	a = m.M
	goto l
af:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(E))) = 19765396
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(an)
	goto J
L:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b0 != 1 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b1 != 0 {
		goto j
	}
	av = b + 72
	goto U
n:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn11405(m, j, j+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn10203(m, j+8, 17063712, 20103702, 20103736)
	a = m.M
	goto u
O:
	N = L + -8
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
	if as <= -1 {
		goto u
	}
	w = N
	goto P
a:
	H = l
	goto f
W:
	aG = *(*int32)(unsafe.Add(a, uint32(k+4)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if b9&64 != 0 {
		goto ag
	}
	z = k
ah:
	ca = *(*int32)(unsafe.Add(a, uint32(z+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+84)))
	if -1 < cb {
		goto d
	}
	if -1 < ax {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if cc&1073741824 == 0 {
		goto d
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if cd&64 == 0 {
		goto d
	}
	ce = Fn2627(m, z, g)
	a = m.M
	H = ce
	goto f
X:
	aD = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aD < 1 {
		l = P
		goto a
	}
	R = g + 16
	aE = aD
ai:
	b7 = *(*int32)(unsafe.Add(a, uint32(R)))
	b8 = Fn4118(m, k, b7)
	a = m.M
	if b8 != 0 {
		goto aj
	}
	aF = aE + -1
	if aF == 0 {
		l = P
		goto a
	}
	R = R + 4
	aE = aF
	goto ai
aj:
	H = 1
	goto f
d:
	l = base.B2i32(z == g)
	goto a
ag:
	z = aG
	goto ah
Y:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aL + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	aM = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	cO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cO
	I = 0
	bi = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bi
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aM
	q = 1
	ch = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ch == I {
		n = d
		o = q
		p = I
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto al
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if aN == 0 {
		goto am
	}
	m.T0[aN].(func(*base.Module, int32))(m, S)
	a = m.M
am:
	ci = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ci == 0 {
		n = d
		o = q
		p = I
		goto b
	}
	Fn12726(m, S)
	a = m.M
	n = d
	o = q
	p = I
	goto b
al:
	A = 0
	cj = *(*int32)(unsafe.Add(a, _consts[138]))
	if !(A < cj) {
		Fn8601(m, v)
		a = m.M
		n = d
		o = q
		p = A
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		n = d
		o = q
		p = A
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		n = d
		o = q
		p = A
		goto b
	}
	Fn2144(m, v)
	a = m.M
	n = d
	o = q
	p = A
	goto b
t:
	Fn2144(m, f)
	a = m.M
	goto g
q:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		K = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	if B == 1073741823 {
		K = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		K = f
		goto c
	}
	goto t
h:
	Y = X
	goto r
Z:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if aT < 1 {
		X = aS
		goto h
	}
	W = U + 16
	aU = aT
an:
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if ck == aQ {
		goto ao
	}
	aV = aU + -1
	if aV == 0 {
		X = aS
		goto h
	}
	W = W + 4
	aU = aV
	goto an
ap:
	X = 0
	goto h
ab:
	aR = *(*int32)(unsafe.Add(a, uint32(V+128)))
	if aR != 0 {
		V = aR
		goto aa
	}
	goto ap
ao:
	Y = 1
	goto r
ae:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn8600(m, 20089860, 55, c+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b1, b, ai, b2, b3, b4, b5, L, aj, aC, b6, aD, aE, aF, aG, aH int32
	var aI, b7, ak, al, aJ, aK, aL, b8, b9, ca, cb, aM, cc, cd, h, aN int32
	var aO, ce, cf, cg, ch, aP, ci, c, cj, ck, aQ, N, cl, cm, cn, co int32
	var o, aR, aS, cp, cq, cr, cs, am, O, aT, ct, d, cu, p, P, aU int32
	var cv, cw, cx, cy, cz, aV, aW, Q, aX, aY, an, q, R, cA, cB, cC int32
	var aZ, cD, cE, cF, C, a0, ao, cG, cH, a1, cI, cJ, cK, D, ap, a2 int32
	var cL, S, T, cM, cN, a3, r, a4, a5, a6, a7, aq, a8, cO, a9, cP int32
	var s, ar, ba, cQ, cR, bb, cS, cT, cU, E, cV, cW, bc, cX, cY, cZ int32
	var F, c0, U, V, c1, c2, bd, t, be, bf, bg, bh, as, bi, c3, bj int32
	var c4, G, c5, at, i, c6, c7, c8, bk, c9, da, j, bl, bm, db, dc int32
	var dd, de, bn, df, dg, dh, di, bo, W, dj, dk, dl, dm, u, bp, bq int32
	var dn, do, dp, dq, X, br, dr, bs, e, ds, v, Y, bt, dt, du, dv int32
	var w, dw, x, bu, Z, dx, dy, dz, aa, bv, bw, dA, dB, au, bx, dC int32
	var ab, ac, dD, dE, by, y, bz, bA, bB, bC, av, bD, dF, bE, dG, z int32
	var aw, ax, ay, bF, bG, k, l, n, bH, bI, bJ, bK, H, I, J, dH int32
	var A, bL, ad, az, bM, dI, ae, af, dJ, dK, bN, B, bO, bP, bQ, bR int32
	var aA, bS, dL, bT, dM, f, bU, bV, g, bW, bX, aB, ag, dN, dO, bY int32
	var ah, bZ, b0, dP, dQ, K, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int64
	_, _, _, _ = b6, b9, c6, dR
	b1 = m.G0
	b = b1 - 144
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, _consts[138]))
	if ai <= -1 {
		goto u
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = ai + 1
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if b3 == b2 {
		goto v
	}
	b4 = 0
	b5 = m.G0
	L = b5 - 16
	m.G0 = L
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if aj == 1 {
		goto w
	}
	aC = aj
x:
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(aC)
	if aj != 1 {
		goto e
	}
	b6 = 0
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	aE = 1
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(L)+15)) = uint8(aD)
	if aD == aE {
		goto y
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[180]))
	if aG == aF {
		goto z
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[181]))
	b7 = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, _consts[182])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[180])) = aH
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(aH)
	ak = aF
A:
	al = *(*int32)(unsafe.Add(a, uint32(aI+ak)))
	aJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = aK
	if aK != 0 {
		goto l
	}
	Fn2144(m, al)
	a = m.M
l:
	aL = ak + 4
	if aG<<2 != aL {
		ak = aL
		goto A
	}
	if b7 == 0 {
		goto e
	}
	Fn12725(m, aI)
	a = m.M
e:
	m.G0 = L + 16
v:
	b9 = 0
	dT = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dT
	ca = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if ca == 2 {
		aP = 20506180
		goto B
	}
	cb = 20506176
	aM = b + 84
	cc = 0
	cd = m.G0
	h = cd - 32
	m.G0 = h
	aN = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = cc
	aO = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aN
	ce = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ce
	dU = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dU
	cf = *(*int32)(unsafe.Add(a, _consts[174]))
	if cf != 2 {
		goto C
	}
	Fn4273(m, aO)
	a = m.M
	cg = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = aN
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if ch == cg {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = h + 32
	aP = 20506180
B:
	ci = *(*int32)(unsafe.Add(a, uint32(aP)))
	c = Fn2167(m, l0, ci)
	a = m.M
	if c != 0 {
		goto D
	}
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = ck + 88
	N = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cj
	if N == 0 {
		goto E
	}
	cl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cm = *(*int32)(unsafe.Add(a, _consts[137]))
	if cm == 2 {
		goto F
	}
	cn = 0
	co = m.G0
	o = co - 16
	m.G0 = o
	aR = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = cn
	aS = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 143
	cp = *(*int32)(unsafe.Add(a, _consts[137]))
	if cp != 2 {
		goto G
	}
	Fn4273(m, aS)
	a = m.M
	cq = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = aR
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if cr == cq {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = o + 16
F:
	cs = *(*int32)(unsafe.Add(a, _consts[140]))
	if cl == cs {
		goto H
	}
	am = 48
	O = b + am
	aT = 0
	ct = m.G0
	d = ct - am
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aT)
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cu)
	Fn11411(m, d+36, d+47)
	a = m.M
	dV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(O))) = dY
	m.G0 = d + am
I:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	H = cw
	I = cv
	J = cx
c:
	if J == 1 {
		aB = H
		ag = I
		goto o
	}
	dH = m.G0
	A = dH - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(A))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(A)
	Fn8594(m, 16780778, A+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = dS + -1
	m.G0 = b + 144
	return K
o:
	if aB != 0 {
		goto J
	}
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = dO + 88
	ah = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = ag
	if ah == dN {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bZ {
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b0
	if b0 != 0 {
		goto d
	}
	Fn2144(m, ah)
	a = m.M
d:
	K = 0
	goto a
K:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if an != 0 {
		K = g
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		K = g
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bX
	if bX != 0 {
		K = g
		goto a
	}
	Fn2144(m, c)
	a = m.M
	K = g
	goto a
p:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= bM {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bM + 1
L:
	dI = 0
	ae = *(*int32)(unsafe.Add(a, _consts[84]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[177])))
	if af == dI {
		goto M
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[177]))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[178]))) = dK + -1
	Fn2197(m, af)
	a = m.M
	B = af
N:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = -1
	base.MemoryFill(m, B+16, int32(0), int32(8))
	bO = *(*int32)(unsafe.Add(a, _consts[84]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+3836)))
	bQ = bP + 4
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aA = B + -8
	*(*int32)(unsafe.Add(a, uint32(bR))) = aA
	bS = B + -4
	dL = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR | dL&3
	bT = bO + 3824
	dM = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = dM + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = bP
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aA
	f = B
O:
	if f == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = az
	if bL != 0 {
		g = f
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		g = f
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bV
	if bV != 0 {
		g = f
		goto b
	}
	Fn2144(m, ad)
	a = m.M
	g = f
	goto b
f:
	c6 = 0
	dZ = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dZ
	c7 = *(*int32)(unsafe.Add(a, _consts[176]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 143
	if c7 == 2 {
		bn = 20506196
		goto P
	}
	c8 = 20506192
	bk = b + 84
	c9 = 0
	da = m.G0
	j = da - 32
	m.G0 = j
	bl = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = c9
	bm = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bm
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bl
	db = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = db
	d0 = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = d0
	dc = *(*int32)(unsafe.Add(a, _consts[176]))
	if dc != 2 {
		goto Q
	}
	Fn4273(m, bm)
	a = m.M
	dd = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = bl
	de = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if de == dd {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = j + 32
	bn = 20506196
P:
	df = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dg = Fn2158(m, l0, df, b+84)
	a = m.M
	switch dg {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[0]))
	bo = di + 88
	W = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = dh
	if W == 0 {
		goto T
	}
	dj = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dk = *(*int32)(unsafe.Add(a, _consts[137]))
	if dk == 2 {
		goto U
	}
	dl = 0
	dm = m.G0
	u = dm - 16
	m.G0 = u
	bp = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = dl
	bq = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = b + 143
	dn = *(*int32)(unsafe.Add(a, _consts[137]))
	if dn != 2 {
		goto V
	}
	Fn4273(m, bq)
	a = m.M
	do = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = bp
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if dp == do {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = u + 16
U:
	dq = *(*int32)(unsafe.Add(a, _consts[140]))
	if dj == dq {
		goto W
	}
	X = b + 104
	br = 0
	dr = m.G0
	bs = 48
	e = dr - bs
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(br)
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(ds)
	Fn11411(m, e+36, e+47)
	a = m.M
	d1 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(X))) = d4
	m.G0 = e + bs
X:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+128))
	du = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k = du
	l = dt
	n = dv
g:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto s
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto s
	}
	Fn2144(m, i)
	a = m.M
s:
	if an != 0 {
		H = k
		I = l
		J = n
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		H = k
		I = l
		J = n
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		H = k
		I = l
		J = n
		goto c
	}
	Fn2144(m, c)
	a = m.M
	H = k
	I = l
	J = n
	goto c
Y:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8570(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c5 = m.G0
	at = c5 - 16
	m.G0 = at
	if ai != -1 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, at+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aC = b4
	goto x
z:
	b8 = 0
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(b8)
	goto e
y:
	Fn10203(m, L+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8670(m, cb, h+8)
	a = m.M
	goto m
D:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+87)))
	if cz&4 != 0 {
		goto af
	}
	aV = *(*int32)(unsafe.Add(a, _consts[183]))
	if 1073741824 <= aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = aV + 1
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ah:
	Q = Fn12723(m, 8)
	a = m.M
	if Q == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto t
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto t
	}
	Fn2144(m, c)
	a = m.M
t:
	aB = Q
	ag = 19765972
	goto o
E:
	p = b + 48
	P = Fn12722(m, 8)
	a = m.M
	if P != 0 {
		goto ai
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn11406(m, o+4)
	a = m.M
	goto n
ai:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(P))) = 19765396
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aU)
	goto I
af:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if an != 0 {
		i = c
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if cA == 0 {
		goto aj
	}
	if -1 < q {
		goto ak
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cC, 16907809)
	a = m.M
	C = cB
h:
	if C == 0 {
		goto ac
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if -1 < ao {
		goto al
	}
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cH, 16907809)
	a = m.M
	D = cG
i:
	if D == 0 {
		goto ab
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a2 + 1
am:
	cL = 0
	S = *(*int32)(unsafe.Add(a, _consts[84]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[184])))
	if T == cL {
		goto an
	}
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[184]))) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[185]))) = cN + -1
	Fn2197(m, T)
	a = m.M
	r = T
ao:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = -1
	base.MemoryFill(m, r+16, int32(0), int32(12))
	a4 = *(*int32)(unsafe.Add(a, _consts[84]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+3836)))
	a6 = a5 + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	aq = r + -8
	*(*int32)(unsafe.Add(a, uint32(a7))) = aq
	a8 = r + -4
	cO = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 | cO&3
	a9 = a4 + 3824
	cP = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = cP + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = a5
	*(*int32)(unsafe.Add(a, uint32(a6))) = aq
	s = r
ap:
	if s != 0 {
		goto aq
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = C
	i = s
	goto f
aj:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if -1 < q {
		goto ar
	}
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cR, 16907809)
	a = m.M
	E = cQ
j:
	if E == 0 {
		goto aa
	}
	if -1 < ar {
		goto as
	}
	cV = 0
	cW = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cW, 16907809)
	a = m.M
	F = cV
k:
	if F == 0 {
		goto Z
	}
	c0 = 0
	U = *(*int32)(unsafe.Add(a, _consts[84]))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[177])))
	if V == c0 {
		goto at
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[177]))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[178]))) = c2 + -1
	Fn2197(m, V)
	a = m.M
	t = V
au:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	base.MemoryFill(m, t+16, int32(0), int32(8))
	be = *(*int32)(unsafe.Add(a, _consts[84]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+3836)))
	bg = bf + 4
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	as = t + -8
	*(*int32)(unsafe.Add(a, uint32(bh))) = as
	bi = t + -4
	c3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh | c3&3
	bj = be + 3824
	c4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = as
	G = t
av:
	if G == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = E
	i = G
	goto f
ak:
	if R != 0 {
		aZ = 0
		cD = Fn3050(m, R, q, 1, aZ, aZ)
		a = m.M
		C = cD
		goto h
	}
	if q == 0 {
		C = 20275416
		goto h
	}
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cF, 16907861)
	a = m.M
	C = cE
	goto h
al:
	if a0 != 0 {
		a1 = 0
		cI = Fn3050(m, a0, ao, 1, a1, a1)
		a = m.M
		D = cI
		goto i
	}
	if ao == 0 {
		D = 20275416
		goto i
	}
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cK, 16907861)
	a = m.M
	D = cJ
	goto i
aw:
	s = 0
	goto ap
an:
	a3 = Fn4222(m, 20216096, 3)
	a = m.M
	if a3 != 0 {
		r = a3
		goto ao
	}
	goto aw
ar:
	if R != 0 {
		bb = 0
		cS = Fn3050(m, R, q, 1, bb, bb)
		a = m.M
		E = cS
		goto j
	}
	if q == 0 {
		E = 20275416
		goto j
	}
	cT = 0
	cU = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cU, 16907861)
	a = m.M
	E = cT
	goto j
as:
	if ba != 0 {
		bc = 0
		cX = Fn3050(m, ba, ar, 1, bc, bc)
		a = m.M
		F = cX
		goto k
	}
	if ar == 0 {
		F = 20275416
		goto k
	}
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cZ, 16907861)
	a = m.M
	F = cY
	goto k
ax:
	G = 0
	goto av
at:
	bd = Fn4222(m, 20216096, 2)
	a = m.M
	if bd != 0 {
		t = bd
		goto au
	}
	goto ax
ae:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8670(m, c8, j+8)
	a = m.M
	goto q
ay:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		k = ax
		l = aw
		n = ay
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		k = ax
		l = aw
		n = ay
		goto g
	}
	Fn2144(m, w)
	a = m.M
	k = ax
	l = aw
	n = ay
	goto g
az:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8570(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dw = m.G0
	x = dw - 48
	m.G0 = x
	bu = Fn2163(m, w)
	a = m.M
	if -1 < bu {
		goto aA
	}
	Z = Fn4125(m)
	a = m.M
	if Z == 0 {
		goto aB
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dy = *(*int32)(unsafe.Add(a, _consts[137]))
	if dy == 2 {
		goto aC
	}
	Fn8564(m, x+47)
	a = m.M
aC:
	dz = *(*int32)(unsafe.Add(a, _consts[140]))
	if dx == dz {
		goto aD
	}
	Fn8565(m, x+8, Z)
	a = m.M
aE:
	aa = x + 8
	d5 = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d8
	bw = 1
aF:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bw)
	m.G0 = x + 48
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dA != 0 {
		goto ay
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if dB != 1 {
		bL = 0
		ad = w
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bx {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bx + 1
aG:
	dC = 0
	ab = *(*int32)(unsafe.Add(a, _consts[84]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[184])))
	if ac == dC {
		goto aH
	}
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[184]))) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[185]))) = dE + -1
	Fn2197(m, ac)
	a = m.M
	y = ac
aI:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = -1
	base.MemoryFill(m, y+16, int32(0), int32(12))
	bz = *(*int32)(unsafe.Add(a, _consts[84]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+3836)))
	bB = bA + 4
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	av = y + -8
	*(*int32)(unsafe.Add(a, uint32(bC))) = av
	bD = y + -4
	dF = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC | dF&3
	bE = bz + 3824
	dG = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dG + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = bA
	*(*int32)(unsafe.Add(a, uint32(bB))) = av
	z = y
aJ:
	if z == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = au
	g = z
	goto b
R:
	bL = 1
	ad = 0
	goto p
T:
	v = b + 104
	Y = Fn12722(m, 8)
	a = m.M
	if Y != 0 {
		goto aK
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn11406(m, u+4)
	a = m.M
	goto r
aK:
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(Y))) = 19765396
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bt)
	goto X
aD:
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(base.B2i32(bu != bv))
	bw = bv
	goto aF
aB:
	Fn8566(m, x+8)
	a = m.M
	goto aE
aL:
	z = 0
	goto aJ
aH:
	by = Fn4222(m, 20216096, 3)
	a = m.M
	if by != 0 {
		y = by
		goto aI
	}
	goto aL
aM:
	f = 0
	goto O
M:
	bN = Fn4222(m, 20216096, 2)
	a = m.M
	if bN != 0 {
		B = bN
		goto N
	}
	goto aM
J:
	dP = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	Fn8567(m, aB, dP, dQ)
	a = m.M
	goto d
}
func Fn10985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bC, b, t, bD, bE, bF, bG, l, u, as, bH, at, au, av, aw, ax int32
	var ay, bI, v, w, az, aA, aB, bJ, bK, bL, aC, d, bM, bN, aD, x int32
	var n, y, z, aE, aF, aG, A, aH, bO, aI, B, C, bP, bQ, aJ, e int32
	var bR, bS, aK, D, aL, aM, o, aN, aO, aP, aQ, f, g, E, F, aR int32
	var aS, G, H, I, J, aT, aU, aV, aW, aX, p, bT, aY, bU, K, L int32
	var aZ, a0, N, O, P, Q, a1, a2, a3, a4, a5, q, bV, a6, bW, R int32
	var bX, bY, bZ, S, T, U, a7, a8, a9, ba, bb, V, W, b0, b1, b2 int32
	var b3, X, b4, b5, b6, Y, Z, aa, bc, bd, be, bf, bg, ab, ac, b7 int32
	var b8, b9, ca, ad, ae, bh, bi, af, ag, ah, ai, bj, bk, bl, bm, bn int32
	var r, cb, bo, cc, aj, ak, bp, bq, al, am, an, ao, br, bs, bt, bu int32
	var bv, s, cd, bw, ce, c, k, bx, by, cf, ap, cg, h, ch, i, ci int32
	var j, aq, bz, cj, ck, cl, bA, bB, ar, cm, cn int32
	_, _ = bH, cm
	bC = m.G0
	b = bC - 128
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, _consts[138]))
	if t <= -1 {
		goto o
	}
	bD = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = t + 1
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if bE == bD {
		goto p
	}
	bF = 0
	bG = m.G0
	l = bG - 16
	m.G0 = l
	u = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if u == 1 {
		goto q
	}
	as = u
r:
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(as)
	if u != 1 {
		goto c
	}
	bH = 0
	at = int32(*(*uint8)(unsafe.Add(a, _consts[179])))
	au = 1
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(at)
	if at == au {
		goto s
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[180]))
	if aw == av {
		goto t
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[181]))
	bI = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, _consts[182])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[180])) = ax
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(ax)
	v = av
u:
	w = *(*int32)(unsafe.Add(a, uint32(ay+v)))
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto e
	}
	Fn2144(m, w)
	a = m.M
e:
	aB = v + 4
	if aw<<2 != aB {
		v = aB
		goto u
	}
	if bI == 0 {
		goto c
	}
	Fn12725(m, ay)
	a = m.M
c:
	m.G0 = l + 16
p:
	bK = int32(*(*uint8)(unsafe.Add(a, _consts[186])))
	if bK == 3 {
		aD = 20514768
		goto v
	}
	bL = m.G0
	aC = 16
	d = bL - aC
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 19606232
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Fn8573(m, b+88, 20514728, 4600, 19579831, 12, d+4)
	a = m.M
	m.G0 = d + aC
	bM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bM != 0 {
		goto w
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aD = bN
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(aD)))
	if x == n {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(x+172)))
	if y != 0 {
		goto x
	}
	z = x
y:
	if z != n {
		goto z
	}
	C = 1
g:
	if C != 0 {
		goto f
	}
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[186])))
	if bP == 3 {
		aK = 20514768
		goto A
	}
	bQ = m.G0
	aJ = 16
	e = bQ - aJ
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 19606232
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	Fn8573(m, b+88, 20514728, 4600, 19579831, 12, e+4)
	a = m.M
	m.G0 = e + aJ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bR != 0 {
		goto B
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aK = bS
A:
	D = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aL + 1
C:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aM {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM + 1
D:
	o = Fn12723(m, 8)
	a = m.M
	if o == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(o))) = l1
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	Fn8641(m, b+16, 19938634, 5, b+56)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, _consts[187]))
	if aP < 1073741824 {
		goto F
	}
G:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ci == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aq == 0 {
		goto H
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if bz == 0 {
		goto I
	}
	m.T0[bz].(func(*base.Module, int32))(m, aq)
	a = m.M
I:
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cj != 0 {
		Fn12726(m, aq)
		a = m.M
	}
b:
	ar = 20199428
h:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, _consts[138])) = cn + -1
	m.G0 = b + 128
	return ar
J:
	*(*int32)(unsafe.Add(a, _consts[187])) = by + 1
	goto b
E:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ch = m.G0
	i = ch - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(i))) = 19579831
	Fn11408(m, b+96)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16963262, i+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cg = m.G0
	h = cg - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(h))) = 19579831
	Fn11408(m, b+96)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(h)
	Fn8594(m, 16963262, h+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cf = m.G0
	ap = cf - 16
	m.G0 = ap
	if t != -1 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, ap+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	as = bF
	goto r
t:
	bJ = 0
	*(*uint8)(unsafe.Add(a, _consts[179])) = uint8(bJ)
	goto c
s:
	Fn10203(m, l+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	by = *(*int32)(unsafe.Add(a, _consts[187]))
	if by < 1073741824 {
		goto J
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, _consts[187])) = aP + 1
	goto G
f:
	aQ = 8
	f = l0 + aQ
	g = l1 + aQ
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	default:
		goto L
	}
d:
	C = B
	goto g
x:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if aG < 1 {
		B = aF
		goto d
	}
	A = y + 16
	aH = aG
S:
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if bO == n {
		goto T
	}
	aI = aH + -1
	if aI == 0 {
		B = aF
		goto d
	}
	A = A + 4
	aH = aI
	goto S
U:
	B = base.B2i32(n == 20217688)
	goto d
z:
	aE = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if aE != 0 {
		z = aE
		goto y
	}
	goto U
T:
	C = 1
	goto g
a:
	if c != 0 {
		goto V
	}
	k = 20150632
W:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		ar = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bx + 1
	ar = k
	goto h
R:
	Fn10986(m, b+48, f)
	a = m.M
	Fn10986(m, b+88, g)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(aj) < uint32(ak) {
		goto X
	}
	al = ak
Y:
	am = 0
	if al == am {
		s = am
		goto i
	}
	an = bp
	ao = bq
	br = al
Z:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bs != bt {
		goto aa
	}
	bu = 1
	bv = br + -1
	if bv != 0 {
		an = an + bu
		ao = ao + bu
		br = bv
		goto Z
	}
	s = am
i:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if !(cd < 1) {
		Fn12726(m, bq)
		a = m.M
	}
	if s != 0 {
		goto ab
	}
	bw = aj - ak
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if !(ce < 1) {
		Fn12726(m, bp)
		a = m.M
	}
	c = base.B2i32(-1 < bw)
	goto a
Q:
	Fn10986(m, b+48, f)
	a = m.M
	Fn10986(m, b+88, g)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(ad) < uint32(ae) {
		goto ad
	}
	af = ae
ae:
	ag = 0
	if af == ag {
		r = ag
		goto j
	}
	ah = bh
	ai = bi
	bj = af
af:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bk != bl {
		goto ag
	}
	bm = 1
	bn = bj + -1
	if bn != 0 {
		ah = ah + bm
		ai = ai + bm
		bj = bn
		goto af
	}
	r = ag
j:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if !(cb < 1) {
		Fn12726(m, bi)
		a = m.M
	}
	if r != 0 {
		goto ah
	}
	bo = ad - ae
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if !(cc < 1) {
		Fn12726(m, bh)
		a = m.M
	}
	c = base.B2i32(0 < bo)
	goto a
P:
	Fn10986(m, b+48, f)
	a = m.M
	Fn10986(m, b+88, g)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if X != b4 {
		ac = 1
		goto aj
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Y = 0
	if X == Y {
		ab = Y
		goto k
	}
	Z = b5
	aa = b6
	bc = X
ak:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bd != be {
		goto al
	}
	bf = 1
	bg = bc + -1
	if bg != 0 {
		Z = Z + bf
		aa = aa + bf
		bc = bg
		goto ak
	}
	ab = Y
k:
	ac = base.B2i32(ab != 0)
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if !(b7 < 1) {
		b8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
		Fn12726(m, b8)
		a = m.M
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b9 < 1 {
		c = ac
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12726(m, ca)
	a = m.M
	c = ac
	goto a
O:
	Fn10986(m, b+48, f)
	a = m.M
	Fn10986(m, b+88, g)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if R != bX {
		W = 0
		goto am
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	S = 0
	if R == S {
		V = S
		goto l
	}
	T = bY
	U = bZ
	a7 = R
an:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if a8 != a9 {
		goto ao
	}
	ba = 1
	bb = a7 + -1
	if bb != 0 {
		T = T + ba
		U = U + ba
		a7 = bb
		goto an
	}
	V = S
l:
	W = base.B2i32(V == 0)
am:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if !(b0 < 1) {
		b1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
		Fn12726(m, b1)
		a = m.M
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b2 < 1 {
		c = W
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12726(m, b3)
	a = m.M
	c = W
	goto a
N:
	Fn10986(m, b+48, f)
	a = m.M
	Fn10986(m, b+88, g)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(K) < uint32(L) {
		goto ap
	}
	N = L
aq:
	O = 0
	if N == O {
		q = O
		goto m
	}
	P = aZ
	Q = a0
	a1 = N
ar:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if a2 != a3 {
		goto as
	}
	a4 = 1
	a5 = a1 + -1
	if a5 != 0 {
		P = P + a4
		Q = Q + a4
		a1 = a5
		goto ar
	}
	q = O
m:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if !(bV < 1) {
		Fn12726(m, a0)
		a = m.M
	}
	if q != 0 {
		goto at
	}
	a6 = K - L
au:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if !(bW < 1) {
		Fn12726(m, aZ)
		a = m.M
	}
	c = base.B2i32(a6 < 1)
	goto a
M:
	Fn10986(m, b+48, f)
	a = m.M
	Fn10986(m, b+88, g)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(E) < uint32(F) {
		goto av
	}
	G = F
aw:
	H = 0
	if G == H {
		p = H
		goto n
	}
	I = aR
	J = aS
	aT = G
ax:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aU != aV {
		goto ay
	}
	aW = 1
	aX = aT + -1
	if aX != 0 {
		I = I + aW
		J = J + aW
		aT = aX
		goto ax
	}
	p = H
n:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if !(bT < 1) {
		Fn12726(m, aS)
		a = m.M
	}
	if p != 0 {
		goto az
	}
	aY = E - F
aA:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if !(bU < 1) {
		Fn12726(m, aR)
		a = m.M
	}
	c = int32(uint32(aY) >> 31)
	goto a
av:
	G = E
	goto aw
ay:
	p = aU - aV
	goto n
az:
	aY = p
	goto aA
ap:
	N = K
	goto aq
as:
	q = a2 - a3
	goto m
at:
	a6 = q
	goto au
ao:
	V = a8 - a9
	goto l
al:
	ab = bd - be
	goto k
ad:
	af = ad
	goto ae
ag:
	r = bk - bl
	goto j
ah:
	bo = r
	goto ai
X:
	al = aj
	goto Y
aa:
	s = bs - bt
	goto i
ab:
	bw = s
	goto ac
V:
	k = 20150616
	goto W
K:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ck = 0
	cl = *(*int32)(unsafe.Add(a, _consts[138]))
	if !(ck < cl) {
		Fn8601(m, j)
		a = m.M
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
	goto b
}
func Fn11039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var W, bw, av, j, aw, K, bx, ax, X, ay, by, az, aA, aB, bz, bA int32
	var L, k, Y, Z, aC, bB, bC, aD, aE, aF, aa, N, O, P, aG, bD int32
	var bE, aH, aI, aJ, aK, bF, bG, aL, ab, bH, aM, bI, aN, A, bJ, bK int32
	var bL, aO, H, e, l, B, ac, aP, aQ, bM, aR, aS, ad, aT, ae, aU int32
	var af, ag, aV, aW, aX, Q, bN, b, n, I, d, ah, ai, aj, bO, o int32
	var C, bP, bQ, aY, z, aZ, bR, bS, bT, p, a0, ak, bU, bV, bW, q int32
	var a1, a2, a3, a4, bX, r, bY, s, bZ, t, al, J, a5, D, b0, b1 int32
	var b2, E, f, u, a6, a7, b3, a8, a9, am, ba, an, ao, ap, bb, bc int32
	var bd, R, b4, c, aq, g, ar, as, F, b5, b6, be, at, S, au, b7 int32
	var b8, b9, v, bf, bg, ca, w, cb, x, bh, T, cc, y, G, h, i int32
	var cd, U, bi, bj, bk, ce, bl, bm, bn, bo, bp, cf, V, bq, br, cg int64
	var bs, bt, bu, bv int64
	W = 0
	bw = m.G0
	av = 16
	j = bw - av
	m.G0 = j
	if uint32(l4) < uint32(av) {
		goto n
	}
	aw = l1 + 24
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bx == 0 {
		goto o
	}
	if l6 != 0 {
		goto p
	}
q:
	h = 1
	i = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = j + 16
	return
b:
	h = 0
	i = G
	goto a
p:
	if uint32(l4) < uint32(l6) {
		G = W
		goto b
	}
	a5 = -1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = b2
	f = 0
	u = b0
r:
	if E != 0 {
		goto s
	}
	aq = 0
	g = f
	ar = u
c:
	as = l6 + a5 + g
	if uint32(l4) <= uint32(as) {
		goto t
	}
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(l3+as))))
	if int64(uint64(cf)>>(uint(cg)%64))&1 == 0 {
		bh = l6
		goto d
	}
	if uint32(l6) <= uint32(D) {
		goto u
	}
	F = D
v:
	if uint32(l4) <= uint32(g+F) {
		goto w
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+F))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+g+F))))
	if b5 != b6 {
		goto x
	}
	be = F + 1
	if l6 != be {
		F = be
		goto v
	}
u:
	at = D
y:
	if at != 0 {
		goto z
	}
	h = 1
	i = g
	goto a
o:
	if l6 == 0 {
		goto q
	}
	if uint32(l4) < uint32(l6) {
		G = W
		goto b
	}
	aN = l6 - K
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(l2)))
	aO = 0
	H = aO
	e = aO
	l = bJ
	B = bL
A:
	if uint32(H) < uint32(A) {
		goto B
	}
	ac = H
C:
	if B != 0 {
		goto D
	}
	n = H
	I = ac
	d = e
	ah = l
	ai = 0
e:
	aj = l6 + -1 + d
	if uint32(aj) < uint32(l4) {
		goto E
	}
	bO = m.G0
	o = bO - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aj
	bk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bk | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bk | base.I64_extend_i32_u(o+12)
	Fn8594(m, 16778292, o+16, 19761360)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if uint32(l4) < uint32(l6) {
		G = W
		goto b
	}
	if l6 != 0 {
		goto F
	}
	aB = 0
G:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	L = aB
	k = l3
H:
	if bA != L {
		goto f
	}
	if uint32(l6) < 4 {
		N = k
		O = l5
		P = l6
		goto g
	}
	Y = k
	Z = l5
	aC = l6
I:
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	bC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bB == bC {
		goto J
	}
	ab = 0
h:
	if ab == 0 {
		goto f
	}
	h = 1
	i = k - l3
	goto a
F:
	ax = 0
	X = l3
K:
	ay = 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	az = ax<<(uint(ay)%32) + by
	aA = X + ay
	if uint32(aA) < uint32(l3+l6) {
		ax = az
		X = aA
		goto K
	}
	aB = az
	goto G
f:
	if uint32(l3+l4-l6) <= uint32(k) {
		G = L
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aM = 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(k+l6))))
	L = (L-bz*bH)<<(uint(aM)%32) + bI
	k = k + aM
	goto H
g:
	aG = 1
	if uint32(P) <= uint32(aG) {
		aI = N
		aJ = O
		aK = P
		goto i
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	if bD == bE {
		goto L
	}
	ab = 0
	goto h
M:
	N = aF
	O = aE
	P = aa
	goto g
J:
	aD = 4
	aE = Z + aD
	aF = Y + aD
	aa = aC + -4
	if 3 < uint32(aa) {
		Y = aF
		Z = aE
		aC = aa
		goto I
	}
	goto M
i:
	if aK == 0 {
		aL = aG
		goto N
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aL = base.B2i32(bF == bG)
N:
	ab = aL
	goto h
L:
	aH = 2
	aI = N + aH
	aJ = O + aH
	aK = P + -2
	goto i
B:
	ac = A
	goto C
D:
	if uint32(B) < 51 {
		goto O
	}
	if !(uint32(B<<3+-8) <= uint32(l)) {
		aP = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = aP
		n = H
		I = ac
		d = e
		ah = l
		ai = aP
		goto e
	}
O:
	if uint32(l4) < uint32(e) {
		goto P
	}
	aQ = l4 - e
	m.T0[bK].(func(*base.Module, int32, int32, int32, int32))(m, j+8, aw, l3+e, aQ)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bM&1 == 0 {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aS = B + 1
	if aS != 0 {
		goto R
	}
	ad = -1
S:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad
	aT = l + aR
	if uint32(aT) < uint32(l) {
		goto T
	}
	ae = aT
U:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ae
	aU = 0
	af = aR + e
	if uint32(af+l6) <= uint32(l4) {
		n = aU
		I = A
		d = af
		ah = ae
		ai = ad
		goto e
	}
	h = aU
	i = af
	goto a
P:
	Q = 19761344
	bN = m.G0
	b = bN - 32
	m.G0 = b
	if uint32(l4) < uint32(e) {
		goto V
	}
	if uint32(l4) < uint32(l4) {
		goto W
	}
	U = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(l4) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ag = B + 1
	if ag != 0 {
		goto Y
	}
	aV = -1
Z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aV
	aW = l + aQ
	if uint32(aW) < uint32(l) {
		goto aa
	}
	aX = aW
ab:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aX
	h = 0
	i = ag
	goto a
R:
	ad = aS
	goto S
T:
	ae = -1
	goto U
Y:
	aV = ag
	goto Z
aa:
	aX = -1
	goto ab
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	bj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bj | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	bi = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bi | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(l3+aj))))
	if int64(uint64(cd)>>(uint(ce)%64))&1 == 0 {
		goto ac
	}
	if uint32(l6) <= uint32(I) {
		goto ad
	}
	C = I
ae:
	if uint32(l4) <= uint32(d+C) {
		goto af
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l5+C))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+d+C))))
	if bP != bQ {
		goto ag
	}
	aY = C + 1
	if l6 != aY {
		C = aY
		goto ae
	}
ad:
	if uint32(A) <= uint32(n) {
		goto j
	}
	z = A
ah:
	if uint32(l6) <= uint32(z) {
		goto ai
	}
	aZ = d + z
	if uint32(l4) <= uint32(aZ) {
		goto aj
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l5+z))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l3+d+z))))
	if bR == bS {
		goto ak
	}
	al = aN
	J = K + d
k:
	if uint32(l4) < uint32(J+l6) {
		G = J
		goto b
	}
	H = al
	e = J
	l = ah
	B = ai
	goto A
ac:
	al = 0
	J = d + l6
	goto k
al:
	bZ = m.G0
	t = bZ - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	bp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bp | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bp | base.I64_extend_i32_u(t+12)
	Fn8594(m, 16778292, t+16, 19761424)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bY = m.G0
	s = bY - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = z
	bo = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bo | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bo | base.I64_extend_i32_u(s+12)
	Fn8594(m, 16778292, s+16, 19761392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	a3 = I + d
	if uint32(a3) < uint32(l4) {
		goto am
	}
	a4 = a3
an:
	bX = m.G0
	r = bX - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a4
	bn = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bn | base.I64_extend_i32_u(r+8)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bn | base.I64_extend_i32_u(r+12)
	Fn8594(m, 16778292, r+16, 19761376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	al = a1
	J = a2 + d
	goto k
ag:
	a1 = 0
	a2 = C + (1 - A)
	goto l
j:
	if uint32(l6) <= uint32(n) {
		goto al
	}
	ak = d + n
	if uint32(l4) <= uint32(ak) {
		goto ao
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l5+n))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ak))))
	if bU != bV {
		a1 = aN
		a2 = K
		goto l
	}
	h = 1
	i = d
	goto a
ak:
	a0 = z + -1
	if uint32(n) < uint32(a0) {
		z = a0
		goto ah
	}
	goto j
aj:
	bT = m.G0
	p = bT - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aZ
	bl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bl | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bl | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 19761408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bW = m.G0
	q = bW - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ak
	bm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = bm | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = bm | base.I64_extend_i32_u(q+12)
	Fn8594(m, 16778292, q+16, 19761440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	a4 = l4
	goto an
ap:
	cc = m.G0
	y = cc - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = as
	bv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bv | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bv | base.I64_extend_i32_u(y+12)
	Fn8594(m, 16778292, y+16, 19761280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if uint32(E) < 51 {
		goto aq
	}
	if !(uint32(E<<3+-8) <= uint32(u)) {
		a6 = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = a6
		aq = a6
		g = f
		ar = u
		goto c
	}
aq:
	if uint32(l4) < uint32(f) {
		goto ar
	}
	a7 = l4 - f
	m.T0[b1].(func(*base.Module, int32, int32, int32, int32))(m, j, aw, l3+f, a7)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b3&1 == 0 {
		goto as
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = E + 1
	if a9 != 0 {
		goto at
	}
	am = -1
au:
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	ba = u + a8
	if uint32(ba) < uint32(u) {
		goto av
	}
	an = ba
aw:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = an
	ao = a8 + f
	if uint32(l4) < uint32(ao+l6) {
		G = ao
		goto b
	}
	aq = am
	g = ao
	ar = an
	goto c
ar:
	R = 19761264
	b4 = m.G0
	c = b4 - 32
	m.G0 = c
	if uint32(l4) < uint32(f) {
		goto ax
	}
	if uint32(l4) < uint32(l4) {
		goto ay
	}
	V = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(f) <= uint32(l4) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ap = E + 1
	if ap != 0 {
		goto aA
	}
	bb = -1
aB:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb
	bc = u + a7
	if uint32(bc) < uint32(u) {
		goto aC
	}
	bd = bc
aD:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bd
	h = 0
	i = ap
	goto a
at:
	am = a9
	goto au
av:
	an = -1
	goto aw
aA:
	bb = ap
	goto aB
aC:
	bd = -1
	goto aD
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = V | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = V | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	br = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = br | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = br | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	bq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bq | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bq | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	goto ap
m:
	if uint32(T+l6) <= uint32(l4) {
		E = aq
		f = T
		u = ar
		goto r
	}
	h = 0
	i = T
	goto a
d:
	T = bh + g
	goto m
aE:
	cb = m.G0
	x = cb - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = S
	bu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bu | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bu | base.I64_extend_i32_u(x+12)
	Fn8594(m, 16778292, x+16, 19761312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = g + (1 - D) + F
	goto m
w:
	bf = D + g
	if uint32(bf) < uint32(l4) {
		goto aF
	}
	bg = bf
aG:
	ca = m.G0
	w = ca - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bg
	bt = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bt | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bt | base.I64_extend_i32_u(w+12)
	Fn8594(m, 16778292, w+16, 19761296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	b9 = m.G0
	v = b9 - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = au
	bs = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bs | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bs | base.I64_extend_i32_u(v+12)
	Fn8594(m, 16778292, v+16, 19761328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	bh = K
	goto d
z:
	S = at + -1
	if uint32(l6) <= uint32(D+a5) {
		goto aE
	}
	au = S + g
	if uint32(l4) <= uint32(au) {
		goto aH
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l5+S))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+au))))
	if b7 == b8 {
		at = S
		goto y
	}
	goto aI
aF:
	bg = l4
	goto aG
}
func Fn11116(m *base.Module, l0 int32) {
	a := m.M
	var bA, e, j, ae, b, q, au, g, av, aw, ax, k, l, ay, az, af int32
	var ag, ah, aA, ai, aB, f, aC, Q, h, aD, aj, r, n, R, bB, aE int32
	var aF, D, E, bC, bD, aG, ak, U, al, aH, aI, aJ, bE, aK, bF, F int32
	var bG, bH, bI, aL, bJ, s, bK, aM, aN, G, H, bL, bM, aO, am, V int32
	var an, aP, aQ, aR, bN, aS, bO, aT, bP, aU, bQ, bR, aV, aW, I, J int32
	var bS, bT, aX, ao, W, ap, aY, aZ, a0, bU, a1, bV, a2, a3, bW, o int32
	var bX, S, a4, bY, t, bZ, u, a5, b0, p, b1, v, a6, a7, a8, a9 int32
	var b2, b3, K, L, ba, bb, T, bc, bd, be, N, b4, i, b5, bf, O int32
	var aq, b6, bg, X, ar, as, b7, bh, b8, w, b9, x, ca, y, z, P int32
	var Y, bi, at, cb, bj, Z, cc, c, aa, ab, cd, d, ce, A, bk, cf int32
	var B, cg, C int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int64
	var bl, bm, bn, bo, bp, bq, br, bs, ac, bt, bu, ad, bv, bw, bx, by int64
	var bz int64
	bA = m.G0
	e = bA - 48
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	if uint32(ae) <= uint32(j) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 3 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if 1073741823 < uint32(b) {
		goto a
	}
	q = b << 2
	if 2147483645 <= uint32(q) {
		goto a
	}
	if q != 0 {
		goto i
	}
	g = 4
	av = 0
j:
	if b == 0 {
		goto b
	}
	aw = 7
	ax = b & aw
	if uint32(b+-1) < uint32(aw) {
		ag = 0
		goto k
	}
	k = 0
	l = g
l:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int32)(unsafe.Add(a, uint32(l+28))) = k + 7
	*(*int32)(unsafe.Add(a, uint32(l+24))) = k + 6
	*(*int32)(unsafe.Add(a, uint32(l+20))) = k + 5
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(l+16))) = k + ay
	*(*int32)(unsafe.Add(a, uint32(l+12))) = k + 3
	az = 8
	*(*int32)(unsafe.Add(a, uint32(l+az))) = k + 2
	*(*int32)(unsafe.Add(a, uint32(l+ay))) = k + 1
	af = k + az
	if af != b&1073741816 {
		k = af
		l = l + 32
		goto l
	}
	if ax == 0 {
		goto b
	}
	ag = af
k:
	ah = ag
	aA = ax
	ai = g + ag<<2
m:
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	aB = aA + -1
	if aB != 0 {
		ah = ah + 1
		aA = aB
		ai = ai + 4
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	f = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	aC = 4
	Q = aC
	h = aC
n:
	if uint32(b) < uint32(Q) {
		goto o
	}
	aD = b
p:
	aj = f + 8 + Q*20
	r = Q
q:
	if aD != r {
		goto r
	}
	n = h + -1
	if n != 3 {
		goto s
	}
	R = h + -2
	bB = m.G0
	aE = bB - 32
	m.G0 = aE
	if j == R {
		goto t
	}
	if uint32(b) <= uint32(j) {
		goto u
	}
	if uint32(b) <= uint32(R) {
		goto v
	}
	aF = 20
	D = f + j*aF
	ch = *(*int64)(unsafe.Add(a, uint32(D)))
	E = f + R*aF
	bC = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ci = *(*int64)(unsafe.Add(a, uint32(E)+8))
	cj = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(D))) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = ci
	bD = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bC
	*(*int64)(unsafe.Add(a, uint32(E))) = ch
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ck
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bD
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = int32(uint32(j) >> (uint(aG) % 32))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(U) <= uint32(ak) {
		goto w
	}
	al = int32(uint32(R) >> (uint(aG) % 32))
	if uint32(U) <= uint32(al) {
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = 2
	aJ = aH + ak<<(uint(aI)%32)
	bE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = aH + al<<(uint(aI)%32)
	bF = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bF
	*(*int32)(unsafe.Add(a, uint32(aK))) = bE
t:
	m.G0 = aE + 32
	aT = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+784)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+780)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = h + -3
	if uint32(b) <= uint32(n) {
		goto z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f+n*20)+8))
	if bP == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = n
A:
	if q != 0 {
		goto B
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a6
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		a8 = 28
		goto c
	}
	a7 = Fn12731(m, 16, a6)
	a = m.M
	if a7 != 0 {
		goto C
	}
	a9 = 48
D:
	if a9 != 0 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = b2
E:
	if K == 0 {
		goto d
	}
	if q == 0 {
		goto F
	}
	base.MemoryCopy(m, K, g, q)
F:
	L = 0
G:
	if L == b {
		goto H
	}
	ba = L << 2
	bb = *(*int32)(unsafe.Add(a, uint32(K+ba)))
	if L == bb {
		goto I
	}
	T = bb
J:
	if uint32(b) <= uint32(T) {
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(K+T<<2)))
	if L != bc {
		T = bc
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g+ba))) = T
I:
	bd = L + 1
	if bd != b {
		L = bd
		goto G
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+763)))
	N = be + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+468))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	O = f
L:
	aq = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if uint32(b) <= uint32(aq) {
		goto M
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g+aq<<2)))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b6
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if bg == 0 {
		goto e
	}
	X = bg
N:
	if uint32(bf) <= uint32(X) {
		goto O
	}
	ar = b5 + X*9
	as = *(*int32)(unsafe.Add(a, uint32(ar)+1))
	if uint32(b) <= uint32(as) {
		goto P
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g+as<<2)))
	*(*int32)(unsafe.Add(a, uint32(ar)+1)) = b7
	bh = *(*int32)(unsafe.Add(a, uint32(ar)+5))
	if bh == 0 {
		goto e
	}
	X = bh
	goto N
z:
	b1 = m.G0
	v = b1 - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	bp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bp | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bp | base.I64_extend_i32_u(v+12)
	Fn8594(m, 16778292, v+16, 19622492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8672(m, 19631636, 43, 19622508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(s)
	a5 = 16
	b0 = m.G0
	p = b0 - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(p))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19622408
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = e + a5
	bo = 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bo)%64) | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bo)%64) | base.I64_extend_i32_u(p)
	Fn8594(m, 16780435, p+a5, 19622524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bZ = m.G0
	u = bZ - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	bn = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bn | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bn | base.I64_extend_i32_u(u+12)
	Fn8594(m, 16778292, u+16, 19622732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bY = m.G0
	t = bY - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 3
	bm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bm | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bm | base.I64_extend_i32_u(t+12)
	Fn8594(m, 16778292, t+16, 19622732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bX = m.G0
	S = bX - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 19622488
	a4 = 19630168
	Fn9160(m, 0, S+8, a4, S+12, a4, 19622556, 83, 19622600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8571(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8594(m, 19622424, 95, 19622472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	au = Fn12723(m, q)
	a = m.M
	if au == 0 {
		goto U
	}
	g = au
	av = b
	goto j
V:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 2147483647
	a3 = 16
	bW = m.G0
	o = bW - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(o))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 19622408
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e + a3
	bl = 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bl)%64) | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bl)%64) | base.I64_extend_i32_u(o)
	Fn8594(m, 16780435, o+a3, 19622540)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aD = Q
	goto p
W:
	bR = m.G0
	aV = bR - 32
	m.G0 = aV
	if r == h {
		goto X
	}
	if uint32(b) <= uint32(r) {
		goto Y
	}
	if uint32(b) <= uint32(h) {
		goto Z
	}
	aW = 20
	I = f + r*aW
	ct = *(*int64)(unsafe.Add(a, uint32(I)))
	J = f + h*aW
	bS = *(*int32)(unsafe.Add(a, uint32(J)+16))
	cu = *(*int64)(unsafe.Add(a, uint32(J)+8))
	cv = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(I))) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = cu
	bT = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bS
	*(*int64)(unsafe.Add(a, uint32(J))) = ct
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bT
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = int32(uint32(r) >> (uint(aX) % 32))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(W) <= uint32(ao) {
		goto aa
	}
	ap = int32(uint32(h) >> (uint(aX) % 32))
	if uint32(W) <= uint32(ap) {
		goto ab
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = 2
	a0 = aY + ao<<(uint(aZ)%32)
	bU = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = aY + ap<<(uint(aZ)%32)
	bV = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bV
	*(*int32)(unsafe.Add(a, uint32(a1))) = bU
X:
	m.G0 = aV + 32
	a2 = h + 1
	if a2 != 2147483647 {
		Q = aU
		h = a2
		goto n
	}
	goto V
r:
	aU = r + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bQ == 0 {
		aj = aj + 20
		r = aU
		goto q
	}
	goto W
s:
	if uint32(b) < 4 {
		goto T
	}
	if uint32(b) <= uint32(n) {
		goto S
	}
	F = f + n*20
	bG = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cl = *(*int64)(unsafe.Add(a, uint32(F)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(f)+60))
	cn = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(f)+60)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(f)+68))
	*(*int64)(unsafe.Add(a, uint32(f)+68)) = cl
	bH = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bG
	*(*int64)(unsafe.Add(a, uint32(F))) = cm
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = g + n<<2
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aL))) = bI
	s = h + -2
	if 2147483646 < uint32(s) {
		goto R
	}
	bK = m.G0
	aM = bK - 32
	m.G0 = aM
	if j == s {
		goto ac
	}
	if uint32(b) <= uint32(j) {
		goto ad
	}
	if uint32(b) <= uint32(s) {
		goto ae
	}
	aN = 20
	G = f + j*aN
	cp = *(*int64)(unsafe.Add(a, uint32(G)))
	H = f + s*aN
	bL = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cq = *(*int64)(unsafe.Add(a, uint32(H)+8))
	cr = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(G))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cq
	bM = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bL
	*(*int64)(unsafe.Add(a, uint32(H))) = cp
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bM
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = int32(uint32(j) >> (uint(aO) % 32))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(V) <= uint32(am) {
		goto af
	}
	an = int32(uint32(s) >> (uint(aO) % 32))
	if uint32(V) <= uint32(an) {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = 2
	aR = aP + am<<(uint(aQ)%32)
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = aP + an<<(uint(aQ)%32)
	bO = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bO
	*(*int32)(unsafe.Add(a, uint32(aS))) = bN
ac:
	m.G0 = aM + 32
	if uint32(h) < 3 {
		goto Q
	}
	aT = s
	goto y
x:
	Fn8611(m, al, U, 19620292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8611(m, ak, U, 19620292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8611(m, R, b, 19622732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8611(m, j, b, 19622732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8611(m, an, V, 19620292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn8611(m, am, V, 19620292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn8611(m, s, b, 19622732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn8611(m, j, b, 19622732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8611(m, ap, W, 19620292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn8611(m, ao, W, 19620292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8611(m, h, b, 19622732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn8611(m, r, b, 19622732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8571(m, 4, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b3 = Fn12723(m, q)
	a = m.M
	K = b3
	goto E
c:
	a9 = a8
	goto D
C:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a7
	a8 = 0
	goto c
H:
	cg = m.G0
	C = cg - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b
	bz = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = bz | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = bz | base.I64_extend_i32_u(C+12)
	Fn8594(m, 16778292, C+16, 19620308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cf = m.G0
	B = cf - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = T
	by = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = by | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = by | base.I64_extend_i32_u(B+12)
	Fn8594(m, 16778292, B+16, 19620324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn12726(m, K)
	a = m.M
	Fn12726(m, g)
	a = m.M
	m.G0 = e + 48
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if z == 0 {
		goto f
	}
	if uint32(i) < uint32(z) {
		goto ai
	}
	P = i - z
	if uint32(P) <= uint32(be) {
		goto aj
	}
	Y = b4 + z<<2
	bi = N << 2
ak:
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(b) <= uint32(at) {
		goto al
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g+at<<2)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	bj = bi + -4
	if bj == 0 {
		goto f
	}
	Y = Y + 4
	bi = bj
	goto ak
P:
	ca = m.G0
	y = ca - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = as
	bs = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bs | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bs | base.I64_extend_i32_u(y+12)
	Fn8594(m, 16778292, y+16, 19620748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	b9 = m.G0
	x = b9 - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aq
	br = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = br | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = br | base.I64_extend_i32_u(x+12)
	Fn8594(m, 16778292, x+16, 19620748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	b8 = m.G0
	w = b8 - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = X
	bq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bq | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bq | base.I64_extend_i32_u(w+12)
	Fn8594(m, 16778292, w+16, 19620576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = O + 20
	if bk != f+b*20 {
		O = bk
		goto L
	}
	goto ah
al:
	ce = m.G0
	A = ce - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = at
	bx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = bx | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bx | base.I64_extend_i32_u(A+12)
	Fn8594(m, 16778292, A+16, 19620748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aa = 0
	ab = 19620544
	cd = m.G0
	d = cd - 32
	m.G0 = d
	if uint32(P) < uint32(aa) {
		goto am
	}
	if uint32(P) < uint32(N) {
		goto an
	}
	ad = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aa) <= uint32(N) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ad | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ad | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Z = 19620560
	cc = m.G0
	c = cc - 32
	m.G0 = c
	if uint32(i) < uint32(z) {
		goto ap
	}
	if uint32(i) < uint32(i) {
		goto aq
	}
	ac = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(z) <= uint32(i) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ac | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ac | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	bu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bu | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bu | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	bt = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bt | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bt | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ad | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ad | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	bw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bw | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bw | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	bv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bv | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bv | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, by, g, bz, i, bA, E, F, bB, ag, aE, ah, aF, aG, bC, aH int32
	var l, I, X, O, aI, aJ, bD, bE, bF, aK, aL, bG, bH, bI, av, n int32
	var o, bJ, bK, b, aM, ai, c, h, P, aj, ak, ar, Q, al, aN, bL int32
	var aw, aO, aP, aQ, B, j, aR, as, bM, at, au, aS, ax, bN, bO, aT int32
	var bP, aU, aV, aW, am, Y, aX, aY, k, G, aZ, R, bQ, bR, a0, a1 int32
	var a2, a3, S, Z, bS, a4, an, a5, bT, a6, p, J, aa, T, a7, a8 int32
	var bU, bV, bW, a9, ba, bX, bY, bZ, ay, q, r, b0, b1, ao, ap, bb int32
	var bc, bd, b2, b3, b4, be, s, K, ab, U, bf, bg, b5, b6, b7, bh int32
	var bi, b8, b9, ca, az, t, u, cb, cc, bj, H, C, ac, cd, ad, bk int32
	var bl, ce, bm, v, L, ae, V, bn, bo, cf, cg, ch, bp, bq, ci, cj int32
	var ck, aA, w, x, cl, cm, aB, D, aC, cn, br, y, bs, N, af, W int32
	var bt, bu, co, cp, cq, bv, bw, cr, cs, ct, aD, z, A, cu, cv, aq int32
	var bx, d, e int32
	f = 0
	by = m.G0
	g = by - 48
	m.G0 = g
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bz == 1 {
		goto s
	}
	d = f
	e = f
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = g + 48
	return
s:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bA != 1 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(E) <= uint32(i) {
		d = f
		e = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(F+i<<1))))
	if l2&65535 != bB {
		aq = f
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE
	ah = i + aE
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ah
	if ag != 0 {
		goto u
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aF
	if uint32(E) <= uint32(ah) {
		d = aF
		e = ag
		goto a
	}
	aG = 1
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(F+ah<<(uint(aG)%32)))))
	if uint32(bC) < 64 {
		d = aG
		e = ag
		goto a
	}
	aH = g + 8
	l = 0
	if uint32(ah) < uint32(E) {
		goto v
	}
	n = l
	o = l
b:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(aH))) = n
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = bK
	e = bJ
	goto a
g:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = bx
	d = bx
	e = aq
	goto a
q:
	d = 0
	e = G
	goto a
j:
	if uint32(b) <= uint32(D) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = D
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aC
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c+D<<(uint(aC)%32)))))
	if uint32(cn) < 64 {
		d = aC
		e = G
		goto a
	}
	br = g + 16
	y = 0
	if uint32(D) < uint32(b) {
		goto w
	}
	z = y
	A = y
c:
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(br))) = z
	cu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = cv
	e = cu
	goto a
h:
	if uint32(b) <= uint32(C) {
		d = f
		e = H
		goto a
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(c+C<<1))))
	if l2&65535 != cd {
		aq = H
		goto g
	}
	ad = C + 1
	if ac&65535 != 48 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bk
	if uint32(b) <= uint32(ad) {
		d = bk
		e = H
		goto a
	}
	bl = 1
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(c+ad<<(uint(bl)%32)))))
	if uint32(ce) < 64 {
		d = bl
		e = H
		goto a
	}
	bm = g + 40
	v = 0
	if uint32(ad) < uint32(b) {
		goto y
	}
	w = v
	x = v
d:
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(bm))) = w
	cl = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+40))
	d = cm
	e = cl
	goto a
z:
	H = ak
	C = i + 2
	ac = P
	goto h
u:
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ag + -1
	d = bj
	e = ag
	goto a
t:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(i) < uint32(b) {
		goto A
	}
	d = f
	e = f
	goto a
v:
	I = i + 2
	X = int32(*(*int16)(unsafe.Add(a, uint32(F+ah<<1))))
	if -1 < X {
		goto B
	}
	O = X & 32767
	if uint32(O) < 16384 {
		goto C
	}
	if O != 32767 {
		goto D
	}
	if uint32(I) < uint32(E) {
		goto E
	}
	n = l
	o = O
	goto b
k:
	n = 3
	o = av
	goto b
F:
	av = (int32(uint32(X&65472)>>6) + -1) & 65535
	goto k
C:
	n = 2
	o = O
	goto b
B:
	if uint32(X) < 16448 {
		goto F
	}
	if uint32(X) < 32704 {
		goto G
	}
	if uint32(I) < uint32(E) {
		goto H
	}
	n = l
	o = l
	goto b
D:
	if uint32(E) <= uint32(I) {
		n = l
		o = O
		goto b
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(F+I<<1))))
	n = 2
	o = O<<16 | bF + -1073741824
	goto b
E:
	aI = i + 3
	if uint32(E) <= uint32(aI) {
		n = l
		o = O
		goto b
	}
	aJ = 1
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(F+I<<(uint(aJ)%32)))))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(F+aI<<(uint(aJ)%32)))))
	n = 2
	o = bD<<16 | bE
	goto b
G:
	if uint32(E) <= uint32(I) {
		n = l
		o = l
		goto b
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(F+I<<1))))
	av = (X&32704+-16448)&65472<<10 | bI
	goto k
H:
	aK = i + 3
	if uint32(E) <= uint32(aK) {
		n = l
		o = l
		goto b
	}
	aL = 1
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(F+I<<(uint(aL)%32)))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(F+aK<<(uint(aL)%32)))))
	av = bG<<16 | bH
	goto k
A:
	aM = 1
	ai = i + aM
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c+i<<(uint(aM)%32)))))
	if 48 <= uint32(h) {
		goto I
	}
	ar = h
	Q = ai
	al = h
l:
	if al&65535 == 0 {
		goto J
	}
	aw = Q
	aO = al
K:
	aP = aO & 65535
	aQ = aP + 1
	if uint32(aP) < 5 {
		aX = aw
		aY = aQ
		goto r
	}
	B = aw
	j = aQ
L:
	if uint32(B) < uint32(b) {
		goto M
	}
	d = f
	e = j
	goto a
I:
	P = h & 63
	if 47 < uint32(P) {
		goto N
	}
	if 64 <= uint32(h&65535) {
		goto O
	}
	H = h
	C = ai
	ac = h
	goto h
P:
	ar = aj
	Q = i + 2
	al = P
	goto l
N:
	if 64 <= uint32(h&65535) {
		goto Q
	}
	H = h
	C = ai
	ac = h
	goto h
O:
	if base.I32_extend16_s(h) < 64 {
		aq = h
		goto g
	}
	aj = h & 65535
	if uint32(aj) < 16448 {
		ar = aj
		Q = ai
		al = P
		goto l
	}
	if uint32(aj) < 32704 {
		goto P
	}
	ar = aj
	Q = i + 3
	al = P
	goto l
Q:
	if base.I32_extend16_s(h) < 64 {
		aq = h
		goto g
	}
	ak = h & 65535
	if uint32(ak) < 16448 {
		H = ak
		C = ai
		ac = P
		goto h
	}
	if uint32(ak) < 32704 {
		goto z
	}
	H = ak
	C = i + 3
	ac = P
	goto h
J:
	if !(uint32(Q) < uint32(b)) {
		d = f
		e = ar
		goto a
	}
	aN = 1
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q<<(uint(aN)%32)))))
	aw = Q + aN
	aO = bL
	goto K
r:
	k = aX
	G = aY
R:
	if uint32(b) <= uint32(k) {
		goto S
	}
	aZ = 1
	R = k + aZ
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k<<(uint(aZ)%32)))))
	if l2&65535 == bQ {
		goto T
	}
	if uint32(R) < uint32(b) {
		goto U
	}
	d = f
	e = G
	goto a
V:
	aX = am
	aY = Y
	goto r
M:
	aR = 1
	as = B + aR
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c+B<<(uint(aR)%32)))))
	if uint32(l2&65535) < uint32(bM) {
		goto W
	}
	if uint32(as) < uint32(b) {
		goto X
	}
	d = f
	e = j
	goto a
i:
	if 5 < uint32(Y) {
		B = am
		j = Y
		goto L
	}
	goto V
Y:
	am = B + at + 2
	Y = int32(uint32(j) >> 1)
	goto i
X:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c+as<<1))))
	if aU == 65535 {
		goto Z
	}
	aV = 3
aa:
	if uint32(aU) < 64512 {
		goto ab
	}
	aW = aV
ac:
	am = aW + B
	Y = j - int32(uint32(j)>>1)
	goto i
W:
	if !(uint32(as) < uint32(b)) {
		d = f
		e = j
		goto a
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+as<<1))))
	if uint32(at) < 64512 {
		goto Y
	}
	au = B + 2
	if at != 65535 {
		goto ad
	}
	if uint32(au) < uint32(b) {
		goto ae
	}
	d = f
	e = j
	goto a
af:
	aT = 1
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+au<<(uint(aT)%32)))))
	am = at<<16 + B + bP + 67108867
	Y = int32(uint32(j) >> (uint(aT) % 32))
	goto i
ae:
	aS = B + 3
	if uint32(aS) < uint32(b) {
		goto ag
	}
	d = f
	e = j
	goto a
ad:
	if uint32(au) < uint32(b) {
		goto af
	}
	d = f
	e = j
	goto a
ag:
	ax = 1
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(c+au<<(uint(ax)%32)))))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+aS<<(uint(ax)%32)))))
	am = B + (bN<<16 | bO) + 4
	Y = int32(uint32(j) >> (uint(ax) % 32))
	goto i
Z:
	aV = 4
	goto aa
ab:
	aW = 2
	goto ac
ah:
	D = ap + ao&65535
	goto j
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	be = g + 24
	s = 0
	if uint32(R) < uint32(b) {
		goto aj
	}
	t = s
	u = s
e:
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(be))) = t
	cb = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	d = cc
	e = cb
	goto a
S:
	d = f
	e = G
	goto a
T:
	if uint32(b) <= uint32(R) {
		d = f
		e = G
		goto a
	}
	ao = int32(*(*int16)(unsafe.Add(a, uint32(c+R<<1))))
	if ao < 0 {
		goto ai
	}
	ap = k + 2
	if uint32(ao) < 16384 {
		goto ah
	}
	if ao != 32767 {
		goto ak
	}
	bb = 0
	if uint32(ap) < uint32(b) {
		goto al
	}
	d = bb
	e = G
	goto a
am:
	if uint32(S) < uint32(b) {
		goto an
	}
	d = f
	e = Z
	goto a
U:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+R<<1))))
	a0 = 32767
	a1 = bR & a0
	if a1 == a0 {
		goto ao
	}
	a2 = 3
ap:
	if uint32(a1) < 16384 {
		goto aq
	}
	a3 = a2
ar:
	S = a3 + k
	Z = G + -1
	if 2 <= uint32(Z) {
		k = S
		G = Z
		goto R
	}
	goto am
ao:
	a2 = 4
	goto ap
aq:
	a3 = 2
	goto ar
an:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+S<<1))))
	if l2&65535 != bS {
		aq = Z
		goto g
	}
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a4
	an = S + a4
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = an
	if uint32(b) <= uint32(an) {
		d = f
		e = Z
		goto a
	}
	a5 = 1
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+an<<(uint(a5)%32)))))
	if uint32(bT) < 64 {
		d = a5
		e = Z
		goto a
	}
	a6 = g + 32
	p = 0
	if uint32(an) < uint32(b) {
		goto as
	}
	q = p
	r = p
f:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(a6))) = q
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	d = b1
	e = b0
	goto a
as:
	J = S + 2
	aa = int32(*(*int16)(unsafe.Add(a, uint32(c+an<<1))))
	if -1 < aa {
		goto at
	}
	T = aa & 32767
	if uint32(T) < 16384 {
		goto au
	}
	if T != 32767 {
		goto av
	}
	if uint32(J) < uint32(b) {
		goto aw
	}
	q = p
	r = T
	goto f
m:
	q = 3
	r = ay
	goto f
ax:
	ay = (int32(uint32(aa&65472)>>6) + -1) & 65535
	goto m
au:
	q = 2
	r = T
	goto f
at:
	if uint32(aa) < 16448 {
		goto ax
	}
	if uint32(aa) < 32704 {
		goto ay
	}
	if uint32(J) < uint32(b) {
		goto az
	}
	q = p
	r = p
	goto f
av:
	if uint32(b) <= uint32(J) {
		q = p
		r = T
		goto f
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<1))))
	q = 2
	r = T<<16 | bW + -1073741824
	goto f
aw:
	a7 = S + 3
	if uint32(b) <= uint32(a7) {
		q = p
		r = T
		goto f
	}
	a8 = 1
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<(uint(a8)%32)))))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+a7<<(uint(a8)%32)))))
	q = 2
	r = bU<<16 | bV
	goto f
ay:
	if uint32(b) <= uint32(J) {
		q = p
		r = p
		goto f
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<1))))
	ay = (aa&32704+-16448)&65472<<10 | bZ
	goto m
az:
	a9 = S + 3
	if uint32(b) <= uint32(a9) {
		q = p
		r = p
		goto f
	}
	ba = 1
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+J<<(uint(ba)%32)))))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+a9<<(uint(ba)%32)))))
	ay = bX<<16 | bY
	goto m
aA:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ap<<1))))
	D = ao<<16 + k + b4 + -1073741821
	goto j
al:
	bc = k + 3
	if uint32(b) <= uint32(bc) {
		d = bb
		e = G
		goto a
	}
	bd = 1
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+ap<<(uint(bd)%32)))))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+bc<<(uint(bd)%32)))))
	D = k + (b2<<16 | b3) + 4
	goto j
ak:
	if uint32(ap) < uint32(b) {
		goto aA
	}
	goto q
aj:
	K = k + 2
	ab = int32(*(*int16)(unsafe.Add(a, uint32(c+R<<1))))
	if -1 < ab {
		goto aB
	}
	U = ab & 32767
	if uint32(U) < 16384 {
		goto aC
	}
	if U != 32767 {
		goto aD
	}
	if uint32(K) < uint32(b) {
		goto aE
	}
	t = s
	u = U
	goto e
n:
	t = 3
	u = az
	goto e
aF:
	az = (int32(uint32(ab&65472)>>6) + -1) & 65535
	goto n
aC:
	t = 2
	u = U
	goto e
aB:
	if uint32(ab) < 16448 {
		goto aF
	}
	if uint32(ab) < 32704 {
		goto aG
	}
	if uint32(K) < uint32(b) {
		goto aH
	}
	t = s
	u = s
	goto e
aD:
	if uint32(b) <= uint32(K) {
		t = s
		u = U
		goto e
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<1))))
	t = 2
	u = U<<16 | b7 + -1073741824
	goto e
aE:
	bf = k + 3
	if uint32(b) <= uint32(bf) {
		t = s
		u = U
		goto e
	}
	bg = 1
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<(uint(bg)%32)))))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+bf<<(uint(bg)%32)))))
	t = 2
	u = b5<<16 | b6
	goto e
aG:
	if uint32(b) <= uint32(K) {
		t = s
		u = s
		goto e
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<1))))
	az = (ab&32704+-16448)&65472<<10 | ca
	goto n
aH:
	bh = k + 3
	if uint32(b) <= uint32(bh) {
		t = s
		u = s
		goto e
	}
	bi = 1
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+K<<(uint(bi)%32)))))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+bh<<(uint(bi)%32)))))
	az = b8<<16 | b9
	goto n
x:
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ac&65535 + -49
	d = aB
	e = H
	goto a
y:
	L = C + 2
	ae = int32(*(*int16)(unsafe.Add(a, uint32(c+ad<<1))))
	if -1 < ae {
		goto aI
	}
	V = ae & 32767
	if uint32(V) < 16384 {
		goto aJ
	}
	if V != 32767 {
		goto aK
	}
	if uint32(L) < uint32(b) {
		goto aL
	}
	w = v
	x = V
	goto d
o:
	w = 3
	x = aA
	goto d
aM:
	aA = (int32(uint32(ae&65472)>>6) + -1) & 65535
	goto o
aJ:
	w = 2
	x = V
	goto d
aI:
	if uint32(ae) < 16448 {
		goto aM
	}
	if uint32(ae) < 32704 {
		goto aN
	}
	if uint32(L) < uint32(b) {
		goto aO
	}
	w = v
	x = v
	goto d
aK:
	if uint32(b) <= uint32(L) {
		w = v
		x = V
		goto d
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c+L<<1))))
	w = 2
	x = V<<16 | ch + -1073741824
	goto d
aL:
	bn = C + 3
	if uint32(b) <= uint32(bn) {
		w = v
		x = V
		goto d
	}
	bo = 1
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c+L<<(uint(bo)%32)))))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(c+bn<<(uint(bo)%32)))))
	w = 2
	x = cf<<16 | cg
	goto d
aN:
	if uint32(b) <= uint32(L) {
		w = v
		x = v
		goto d
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(c+L<<1))))
	aA = (ae&32704+-16448)&65472<<10 | ck
	goto o
aO:
	bp = C + 3
	if uint32(b) <= uint32(bp) {
		w = v
		x = v
		goto d
	}
	bq = 1
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c+L<<(uint(bq)%32)))))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(c+bp<<(uint(bq)%32)))))
	aA = ci<<16 | cj
	goto o
w:
	bs = 1
	N = D + bs
	af = int32(*(*int16)(unsafe.Add(a, uint32(c+D<<(uint(bs)%32)))))
	if -1 < af {
		goto aP
	}
	W = af & 32767
	if uint32(W) < 16384 {
		goto aQ
	}
	if W != 32767 {
		goto aR
	}
	if uint32(N) < uint32(b) {
		goto aS
	}
	z = y
	A = W
	goto c
p:
	z = 3
	A = aD
	goto c
aT:
	aD = (int32(uint32(af&65472)>>6) + -1) & 65535
	goto p
aQ:
	z = 2
	A = W
	goto c
aP:
	if uint32(af) < 16448 {
		goto aT
	}
	if uint32(af) < 32704 {
		goto aU
	}
	if uint32(N) < uint32(b) {
		goto aV
	}
	z = y
	A = y
	goto c
aR:
	if uint32(b) <= uint32(N) {
		z = y
		A = W
		goto c
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(c+N<<1))))
	z = 2
	A = W<<16 | cq + -1073741824
	goto c
aS:
	bt = D + 2
	if uint32(b) <= uint32(bt) {
		z = y
		A = W
		goto c
	}
	bu = 1
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c+N<<(uint(bu)%32)))))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+bt<<(uint(bu)%32)))))
	z = 2
	A = co<<16 | cp
	goto c
aU:
	if uint32(b) <= uint32(N) {
		z = y
		A = y
		goto c
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c+N<<1))))
	aD = (af&32704+-16448)&65472<<10 | ct
	goto p
aV:
	bv = D + 2
	if uint32(b) <= uint32(bv) {
		z = y
		A = y
		goto c
	}
	bw = 1
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+N<<(uint(bw)%32)))))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(c+bv<<(uint(bw)%32)))))
	aD = cr<<16 | cs
	goto p
}
func Fn11546(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, A, a5, aj, g, a6, cM, a7, cN, cO, k, a8, a9, cP, ba, ak int32
	var F, G, al, cQ, l, bb, cR, bc, bd, am, cS, cT, cU, cV, cW, an int32
	var cX, cY, ao, be, bf, bg, cZ, bh, ap, H, I, aq, c0, n, bi, c1 int32
	var bj, bk, ar, c2, c3, c4, c5, c6, as, c7, c8, at, bl, bm, bn, c9 int32
	var bo, au, J, K, av, da, o, bp, db, bq, br, aw, dc, dd, de, df int32
	var dg, ax, dh, di, ay, bs, bt, bu, dj, dk, bv, az, L, N, aA, dl int32
	var p, bw, dm, bx, by, aB, dn, do, dp, dq, dr, aC, ds, dt, aD, bz int32
	var bA, bB, du, bC, aE, O, P, aF, dv, q, bD, dw, bE, bF, aG, dx int32
	var dy, dz, dA, dB, aH, dC, dD, aI, bG, bH, bI, dE, bJ, aJ, Q, R int32
	var aK, dF, r, bK, dG, bL, bM, aL, dH, dI, dJ, dK, dL, aM, dM, dN int32
	var aN, bN, bO, bP, dO, bQ, aO, S, T, aP, dP, s, bR, dQ, bS, bT int32
	var aQ, dR, dS, dT, dU, dV, aR, dW, dX, aS, bU, U, bV, bW, dY, t int32
	var bX, dZ, bY, bZ, aT, d0, d1, d2, d3, d4, V, b0, b1, d5, u, b2 int32
	var d6, b3, b4, aU, d7, d8, d9, ea, eb, W, b5, b6, ec, v, b7, ed int32
	var b8, b9, aV, ee, ef, eg, eh, ei, E, ca, cb, ej, w, cc, ek, cd int32
	var ce, aW, el, em, en, eo, B, h, C, cf, ep, aX, eq, er, X, Y int32
	var es, b, cg, aY, aZ, et, e, Z, ch, ci, eu, x, cj, ev, ck, cl int32
	var a0, ew, ex, ey, ez, eA, aa, cm, cn, eB, y, co, eC, cp, cq, a1 int32
	var eD, eE, eF, eG, eH, ab, cr, cs, eI, z, ct, eJ, cu, cv, a2, eK int32
	var eL, eM, eN, eO, cw, ac, ad, eP, c, i, D, cx, eQ, ae, af, eR int32
	var d, cy, a3, a4, eS, f int32
	var cz, ag, cA, cB, cC, cD, cE, ah, cF, cG, ai, cH, cI, cJ, cK, cL int64
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(A) < uint32(j) {
		goto x
	}
	if j == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = a5
y:
	g = *(*int32)(unsafe.Add(a, uint32(aj)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if uint32(a6) <= uint32(g) {
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	a7 = cM + g*20
	cN = *(*int32)(unsafe.Add(a, uint32(a7)))
	switch cN {
	default:
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4, 5:
		goto D
	case 6:
		goto a
	case 7:
		goto E
	case 8:
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ba = g - cP
	ak = ba<<1 ^ ba>>31
	if uint32(ak) < 128 {
		ab = a9
		cr = ak
		cs = a8
		goto c
	}
	F = a9
	G = ak
	al = a8
G:
	if F != al {
		an = al
		goto d
	}
	cQ = m.G0
	l = cQ - 16
	m.G0 = l
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bc = bb << 1
	bd = 8
	if uint32(bd) < uint32(bc) {
		goto H
	}
	am = bd
I:
	Fn11123(m, l+4, bb, cR, am)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cS != 1 {
		goto J
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, cT, cU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(i) < 5 {
		goto K
	}
	D = i + -5
	if uint32(D) <= 3 {
		goto L
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(cx)+5))
	if eQ != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+1)) = 0
M:
	return
x:
	ac = 0
	ad = 19772956
	eP = m.G0
	c = eP - 32
	m.G0 = c
	if uint32(A) < uint32(ac) {
		goto N
	}
	if uint32(A) < uint32(j) {
		goto O
	}
	ah = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(ac) <= uint32(j) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cw = aj + 4
	if cw != a5+j<<2 {
		aj = cw
		goto y
	}
	goto b
c:
	if ab != cs {
		goto e
	}
	eI = m.G0
	z = eI - 16
	m.G0 = z
	ct = *(*int32)(unsafe.Add(a, uint32(l2)))
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cu = ct << 1
	cv = 8
	if uint32(cv) < uint32(cu) {
		goto Q
	}
	a2 = cv
R:
	Fn11123(m, z+4, ct, eJ, a2)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if eK != 1 {
		goto S
	}
	eL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn8633(m, eL, eM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if aa != cn {
		goto g
	}
	eB = m.G0
	y = eB - 16
	m.G0 = y
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	eC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cp = co << 1
	cq = 8
	if uint32(cq) < uint32(cp) {
		goto T
	}
	a1 = cq
U:
	Fn11123(m, y+4, co, eC, a1)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eD != 1 {
		goto V
	}
	eE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8633(m, eE, eF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if Z != ci {
		goto i
	}
	eu = m.G0
	x = eu - 16
	m.G0 = x
	cj = *(*int32)(unsafe.Add(a, uint32(l2)))
	ev = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ck = cj << 1
	cl = 8
	if uint32(cl) < uint32(ck) {
		goto W
	}
	a0 = cl
X:
	Fn11123(m, x+4, cj, ev, a0)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ew != 1 {
		goto Y
	}
	ex = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn8633(m, ex, ey)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if E != cb {
		goto k
	}
	ej = m.G0
	w = ej - 16
	m.G0 = w
	cc = *(*int32)(unsafe.Add(a, uint32(l2)))
	ek = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cd = cc << 1
	ce = 8
	if uint32(ce) < uint32(cd) {
		goto Z
	}
	aW = ce
aa:
	Fn11123(m, w+4, cc, ek, aW)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if el != 1 {
		goto ab
	}
	em = *(*int32)(unsafe.Add(a, uint32(w)+8))
	en = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8633(m, em, en)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if W != b6 {
		goto m
	}
	ec = m.G0
	v = ec - 16
	m.G0 = v
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ed = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b8 = b7 << 1
	b9 = 8
	if uint32(b9) < uint32(b8) {
		goto ac
	}
	aV = b9
ad:
	Fn11123(m, v+4, b7, ed, aV)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ee != 1 {
		goto ae
	}
	ef = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, ef, eg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if V != b1 {
		goto o
	}
	d5 = m.G0
	u = d5 - 16
	m.G0 = u
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b3 = b2 << 1
	b4 = 8
	if uint32(b4) < uint32(b3) {
		goto af
	}
	aU = b4
ag:
	Fn11123(m, u+4, b2, d6, aU)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if d7 != 1 {
		goto ah
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, d8, d9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bQ = g - dO
	aO = bQ<<1 ^ bQ>>31
	if uint32(aO) < 128 {
		U = bP
		bV = aO
		bW = bO
		goto p
	}
	S = bP
	T = aO
	aP = bO
ai:
	if S != aP {
		aR = aP
		goto q
	}
	dP = m.G0
	s = dP - 16
	m.G0 = s
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bS = bR << 1
	bT = 8
	if uint32(bT) < uint32(bS) {
		goto aj
	}
	aQ = bT
ak:
	Fn11123(m, s+4, bR, dQ, aQ)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dR != 1 {
		goto al
	}
	dS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn8633(m, dS, dT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bJ = g - dE
	aJ = bJ<<1 ^ bJ>>31
	if uint32(aJ) < 128 {
		V = bI
		b0 = aJ
		b1 = bH
		goto n
	}
	Q = bI
	R = aJ
	aK = bH
am:
	if Q != aK {
		aM = aK
		goto r
	}
	dF = m.G0
	r = dF - 16
	m.G0 = r
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	dG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bL = bK << 1
	bM = 8
	if uint32(bM) < uint32(bL) {
		goto an
	}
	aL = bM
ao:
	Fn11123(m, r+4, bK, dG, aL)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dH != 1 {
		goto ap
	}
	dI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, dI, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	du = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bC = g - du
	aE = bC<<1 ^ bC>>31
	if uint32(aE) < 128 {
		W = bB
		b5 = aE
		b6 = bA
		goto l
	}
	O = bB
	P = aE
	aF = bA
aq:
	if O != aF {
		aH = aF
		goto s
	}
	dv = m.G0
	q = dv - 16
	m.G0 = q
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = bD << 1
	bF = 8
	if uint32(bF) < uint32(bE) {
		goto ar
	}
	aG = bF
as:
	Fn11123(m, q+4, bD, dw, aG)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dx != 1 {
		goto at
	}
	dy = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, dy, dz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)))
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bv = g - dk
	az = bv<<1 ^ bv>>31
	if uint32(az) < 128 {
		E = bu
		ca = az
		cb = bt
		goto j
	}
	L = bu
	N = az
	aA = bt
au:
	if L != aA {
		aC = aA
		goto t
	}
	dl = m.G0
	p = dl - 16
	m.G0 = p
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bx = bw << 1
	by = 8
	if uint32(by) < uint32(bx) {
		goto av
	}
	aB = by
aw:
	Fn11123(m, p+4, bw, dm, aB)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dn != 1 {
		goto ax
	}
	do = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, do, dp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bo = g - c9
	au = bo<<1 ^ bo>>31
	if uint32(au) < 128 {
		Z = bn
		ch = au
		ci = bm
		goto h
	}
	J = bn
	K = au
	av = bm
ay:
	if J != av {
		ax = av
		goto u
	}
	da = m.G0
	o = da - 16
	m.G0 = o
	bp = *(*int32)(unsafe.Add(a, uint32(l2)))
	db = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bq = bp << 1
	br = 8
	if uint32(br) < uint32(bq) {
		goto az
	}
	aw = br
aA:
	Fn11123(m, o+4, bp, db, aw)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dc != 1 {
		goto aB
	}
	dd = *(*int32)(unsafe.Add(a, uint32(o)+8))
	de = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, dd, de)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bf = *(*int32)(unsafe.Add(a, uint32(l2)))
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bh = g - cZ
	ap = bh<<1 ^ bh>>31
	if uint32(ap) < 128 {
		aa = bg
		cm = ap
		cn = bf
		goto f
	}
	H = bg
	I = ap
	aq = bf
aC:
	if H != aq {
		as = aq
		goto v
	}
	c0 = m.G0
	n = c0 - 16
	m.G0 = n
	bi = *(*int32)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bj = bi << 1
	bk = 8
	if uint32(bk) < uint32(bj) {
		goto aD
	}
	ar = bk
aE:
	Fn11123(m, n+4, bi, c1, ar)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if c2 != 1 {
		goto aF
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, c3, c4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cO = m.G0
	k = cO - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	cz = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cz | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cz | base.I64_extend_i32_u(k+12)
	Fn8594(m, 16778292, k+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cY = G | -128
	*(*uint8)(unsafe.Add(a, uint32(cX+F))) = uint8(cY)
	ao = F + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ao
	be = int32(uint32(G) >> 7)
	if base.B2i32(16383 < uint32(G)) == 0 {
		ab = ao
		cr = be
		cs = an
		goto c
	}
	F = ao
	G = be
	al = an
	goto G
aG:
	cW = *(*int32)(unsafe.Add(a, uint32(l2)))
	an = cW
	goto d
H:
	am = bc
	goto I
J:
	cV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cV
	m.G0 = l + 16
	goto aG
v:
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c8 = I | -128
	*(*uint8)(unsafe.Add(a, uint32(c7+H))) = uint8(c8)
	at = H + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = at
	bl = int32(uint32(I) >> 7)
	if base.B2i32(16383 < uint32(I)) == 0 {
		aa = at
		cm = bl
		cn = as
		goto f
	}
	H = at
	I = bl
	aq = as
	goto aC
aH:
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	as = c6
	goto v
aD:
	ar = bj
	goto aE
aF:
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c5
	m.G0 = n + 16
	goto aH
u:
	dh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	di = K | -128
	*(*uint8)(unsafe.Add(a, uint32(dh+J))) = uint8(di)
	ay = J + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ay
	bs = int32(uint32(K) >> 7)
	if base.B2i32(16383 < uint32(K)) == 0 {
		Z = ay
		ch = bs
		ci = ax
		goto h
	}
	J = ay
	K = bs
	av = ax
	goto ay
aI:
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = dg
	goto u
az:
	aw = bq
	goto aA
aB:
	df = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = df
	m.G0 = o + 16
	goto aI
t:
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dt = N | -128
	*(*uint8)(unsafe.Add(a, uint32(ds+L))) = uint8(dt)
	aD = L + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aD
	bz = int32(uint32(N) >> 7)
	if base.B2i32(16383 < uint32(N)) == 0 {
		E = aD
		ca = bz
		cb = aC
		goto j
	}
	L = aD
	N = bz
	aA = aC
	goto au
aJ:
	dr = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = dr
	goto t
av:
	aB = bx
	goto aw
ax:
	dq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aB
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dq
	m.G0 = p + 16
	goto aJ
s:
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dD = P | -128
	*(*uint8)(unsafe.Add(a, uint32(dC+O))) = uint8(dD)
	aI = O + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aI
	bG = int32(uint32(P) >> 7)
	if base.B2i32(16383 < uint32(P)) == 0 {
		W = aI
		b5 = bG
		b6 = aH
		goto l
	}
	O = aI
	P = bG
	aF = aH
	goto aq
aK:
	dB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = dB
	goto s
ar:
	aG = bE
	goto as
at:
	dA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dA
	m.G0 = q + 16
	goto aK
r:
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dN = R | -128
	*(*uint8)(unsafe.Add(a, uint32(dM+Q))) = uint8(dN)
	aN = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aN
	bN = int32(uint32(R) >> 7)
	if base.B2i32(16383 < uint32(R)) == 0 {
		V = aN
		b0 = bN
		b1 = aM
		goto n
	}
	Q = aN
	R = bN
	aK = aM
	goto am
aL:
	dL = *(*int32)(unsafe.Add(a, uint32(l2)))
	aM = dL
	goto r
an:
	aL = bL
	goto ao
ap:
	dK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dK
	m.G0 = r + 16
	goto aL
p:
	if U != bW {
		goto w
	}
	dY = m.G0
	t = dY - 16
	m.G0 = t
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bY = bX << 1
	bZ = 8
	if uint32(bZ) < uint32(bY) {
		goto aM
	}
	aT = bZ
aN:
	Fn11123(m, t+4, bX, dZ, aT)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if d0 != 1 {
		goto aO
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, d1, d2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	U = aS
	bV = bU
	bW = aR
	goto p
q:
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dX = T | -128
	*(*uint8)(unsafe.Add(a, uint32(dW+S))) = uint8(dX)
	aS = S + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aS
	bU = int32(uint32(T) >> 7)
	if 16383 < uint32(T) {
		S = aS
		T = bU
		aP = aR
		goto ai
	}
	goto aP
aQ:
	dV = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = dV
	goto q
aj:
	aQ = bS
	goto ak
al:
	dU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aQ
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = dU
	m.G0 = s + 16
	goto aQ
w:
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(d4+U))) = uint8(bV)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = U + 1
	goto a
aM:
	aT = bY
	goto aN
aO:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aT
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d3
	m.G0 = t + 16
	goto w
o:
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(eb+V))) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = V + 1
	goto a
af:
	aU = b3
	goto ag
ah:
	ea = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aU
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ea
	m.G0 = u + 16
	goto o
m:
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(ei+W))) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = W + 1
	goto a
ac:
	aV = b8
	goto ad
ae:
	eh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aV
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eh
	m.G0 = v + 16
	goto m
k:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(B+E))) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	h = E + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	if uint32(h) < 5 {
		goto aR
	}
	C = E + -4
	if uint32(C) <= 3 {
		goto aS
	}
	cf = *(*int32)(unsafe.Add(a, uint32(B)+5))
	ep = int32(uint32(cf) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(ep)
	aX = cf | dj
	*(*uint8)(unsafe.Add(a, uint32(B)+5)) = uint8(aX)
	eq = int32(uint32(aX) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(B)+7)) = uint8(eq)
	er = int32(uint32(aX) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(B)+6)) = uint8(er)
	goto a
Z:
	aW = cd
	goto aa
ab:
	eo = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eo
	m.G0 = w + 16
	goto k
aS:
	cg = 0
	aY = 4
	aZ = 19771452
	et = m.G0
	e = et - 32
	m.G0 = e
	if uint32(C) < uint32(cg) {
		goto aT
	}
	if uint32(C) < uint32(aY) {
		goto aU
	}
	cC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cC | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cC | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	X = 5
	Y = 19772496
	es = m.G0
	b = es - 32
	m.G0 = b
	if uint32(h) < uint32(X) {
		goto aV
	}
	if uint32(h) < uint32(h) {
		goto aW
	}
	ag = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(X) <= uint32(h) {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	cB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cB | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	cA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cA | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	cE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cE | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cE | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	cD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cD | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cD | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(eA+Z))) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Z + 1
	goto a
W:
	a0 = ck
	goto X
Y:
	ez = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ez
	m.G0 = x + 16
	goto i
g:
	eH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(eH+aa))) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aa + 1
	goto a
T:
	a1 = cp
	goto U
V:
	eG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eG
	m.G0 = y + 16
	goto g
e:
	eO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*uint8)(unsafe.Add(a, uint32(eO+ab))) = uint8(cr)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ab + 1
	goto a
Q:
	a2 = cu
	goto R
S:
	eN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a2
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eN
	m.G0 = z + 16
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ah | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	cG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cG | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cG | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	cF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cF | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cF | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cy = 0
	a3 = 4
	a4 = 19771452
	eS = m.G0
	f = eS - 32
	m.G0 = f
	if uint32(D) < uint32(cy) {
		goto aY
	}
	if uint32(D) < uint32(a3) {
		goto aZ
	}
	cJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cJ | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cJ | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ae = 5
	af = 19772496
	eR = m.G0
	d = eR - 32
	m.G0 = d
	if uint32(i) < uint32(ae) {
		goto a0
	}
	if uint32(i) < uint32(i) {
		goto a1
	}
	ai = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(ae) <= uint32(i) {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ai | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ai | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	cI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cI | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cI | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	cH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cH | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cH | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	cL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cL | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cL | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	cK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cK | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cK | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778741, f+16, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, ab, b, ac, ad, s, ae, E, r, c, d, n, F, af, ag, t int32
	var u, G, H, I, J, K, L, v, e, ah, o, ai, p, N, q, aj int32
	var O, ak, w, P, al, x, y, z, Q, am, f, an, ao, ap, R, A int32
	var aq, ar, g, as, at, S, T, U, V, au, W, B, av, aw, h, ax int32
	var ay, az, i, aA, aB, j, aC, C, aD, k, aE, aF, l, aG int32
	var aH, aI, X, Y, aJ, aK, aL, aM, Z, aa int64
	D = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ac != 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+2368))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+2372))
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	E = ad + (ae+-1)&-8 + 8
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	F = *(*int32)(unsafe.Add(a, uint32(s)+20))
	m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+40, E, r, c, d, n)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if af != 1 {
		x = s
		y = D
		z = D
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2388)))
	if ag&1 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if uint32(c) < uint32(t) {
		goto b
	}
	if uint32(t+1) < uint32(d) {
		goto b
	}
	Fn8594(m, 19779544, 81, 19772712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aa = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4630))<<(uint(aa)%64) | base.I64_extend_i32_u(b+68)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4956))<<(uint(aa)%64) | base.I64_extend_i32_u(b+80)
	aF = m.G0
	l = aF - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 16778523
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn11145(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	if uint32(c) < uint32(C) {
		goto b
	}
	if uint32(C+1) < uint32(d) {
		goto b
	}
	aD = m.G0
	k = aD - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19772560
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19772680
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 96
	return
d:
	Fn11706(m, l0, l1, l2, l3)
	a = m.M
	goto a
k:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8672(m, 19631636, 43, 19772648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aB = m.G0
	j = aB - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 143
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19772560
	aC = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19772632
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8594(m, 19779544, 81, 19772664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	Z = 32
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(int32(4630))<<(uint(Z)%64) | base.I64_extend_i32_u(b+76)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4956))<<(uint(Z)%64) | base.I64_extend_i32_u(b+68)
	az = m.G0
	i = az - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 16778523
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8672(m, 19631636, 43, 19772696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if H&1 != 0 {
		goto l
	}
	if X^2|Y == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if au == 2 {
		goto k
	}
	Fn11704(m, b+40, l1, G, l3)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if W != 2 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	av = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if uint32(av) < 2 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+80)
	aw = m.G0
	h = aw - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 16779917
	ax = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if p&1 != 0 {
		goto d
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	goto a
w:
	S = 1
	T = Q
	U = q
	V = p
	goto g
h:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if ao == 1 {
		goto n
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aJ^2|aK == 0 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if ap == 2 {
		goto m
	}
	Fn11704(m, b+40, l1, l2+216, l3)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if R != 2 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32(aq) < 2 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+80)
	ar = m.G0
	g = ar - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 16779917
	as = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11145(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8672(m, 19631636, 43, 19772544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8672(m, 19631636, 43, 19772528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if uint32(q) <= uint32(Q) {
		goto w
	}
	am = m.G0
	f = am - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19767312
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = 0
	T = x
	U = y
	V = z
	goto g
i:
	u = l1 + 1712
	aH = *(*int64)(unsafe.Add(a, uint32(u)))
	aI = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if aH^2|aI == 0 {
		goto j
	}
	G = l2 + 216
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	J = 0
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	K = J
	L = d
	v = J
D:
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(e) < uint32(v) {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	if uint32(c) < uint32(e) {
		goto b
	}
	o = e + 1
	if uint32(o) < uint32(d) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+200))
	if ai == 2 {
		goto r
	}
	Fn11702(m, b+40, u, l2+24, b+8, K)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N == 2 {
		goto v
	}
	if N != 1 {
		w = L
		P = v
		goto E
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	if uint32(c) < uint32(n) {
		goto e
	}
	if uint32(n+1) < uint32(q) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	if H&1 != 0 {
		goto q
	}
	if X^2|Y == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if aj == 2 {
		goto o
	}
	Fn11703(m, b+80, l1, G, b+40)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 2 {
		goto d
	}
	if O != 1 {
		goto C
	}
	if e == -1 {
		goto B
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+84))
	w = o
	P = ak
E:
	if uint32(n) <= uint32(w) {
		x = e
		y = w
		z = p
		goto c
	}
	if e == -1 {
		goto A
	}
	m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+40, E, r, c, o, n)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if al != 0 {
		K = ah
		L = o
		v = P
		goto D
	}
	x = e
	y = o
	z = p
	goto c
y:
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	goto a
z:
	Fn12726(m, A)
	a = m.M
	Fn11706(m, l0, l1, l2, l3)
	a = m.M
	goto a
x:
	Fn11706(m, l0, l1, l2, l3)
	a = m.M
	goto a
t:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	goto a
u:
	Fn12726(m, B)
	a = m.M
	Fn11706(m, l0, l1, l2, l3)
	a = m.M
	goto a
s:
	Fn11706(m, l0, l1, l2, l3)
	a = m.M
	goto a
}
func Fn11773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, aR, b, d, aS, e, ap, P, Q, aq, aT, o, ar, as, j, R int32
	var aU, aV, h, aW, aX, aY, aZ, a0, k, at, au, av, w, aw, p, f int32
	var x, l, q, S, T, U, i, V, y, W, ax, X, Y, Z, aa, ay int32
	var az, ab, z, A, B, C, D, E, r, F, a1, a2, aA, aB, a3, a4 int32
	var a5, aC, a6, G, a7, c, s, a8, ac, aD, a9, ba, ad, aE, ae, bb int32
	var bc, aF, bd, be, bf, bg, bh, n int32
	var H, aG, af, aH, aI, aJ, ag, aK, I, g, ah, ai, aL, t, aj, J int64
	var ak, u, al, am, v, K, L, aM, N, aN, aO, O, aP, an, aQ int64
	ao = 0
	aR = m.G0
	b = aR - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aS = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, 19776202, 14)
	a = m.M
	if aS != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	P = int32(uint32(e) >> (uint(ap) % 32))
	if P == 0 {
		goto e
	}
	H = 32
	aG = base.I64_extend_i32_u(b + 40)
	af = base.I64_extend_i32_u(int32(4637))<<(uint(H)%64) | aG
	aH = base.I64_extend_i32_u(int32(4968)) << (uint(H) % 64)
	aI = aH | base.I64_extend_i32_u(b+15)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	o = 0
	ar = ao
	as = ao
	aJ = 0
l:
	j = o << (uint(ap&31) % 32)
	R = int32(int64(aT) + int64(j))
	if uint32(e) <= uint32(R) {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(aq+R<<3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	if o != 0 {
		goto n
	}
	aU = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, 19776216, 2)
	a = m.M
	if aU == 0 {
		goto c
	}
a:
	n = 1
b:
	m.G0 = b + 48
	return n
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	aQ = an | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	bd = Fn8682(m, l1, l2, 17063524, b+16)
	a = m.M
	if bd != 0 {
		n = s
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+348))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aQ
	bg = Fn8682(m, l1, l2, 17063503, b+16)
	a = m.M
	if bg != 0 {
		n = s
		goto b
	}
	bh = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, 19775651, 2)
	a = m.M
	n = bh
	goto b
e:
	s = 1
	a8 = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, 19775650, s)
	a = m.M
	if a8 != 0 {
		n = s
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ac != 0 {
		goto o
	}
	an = base.I64_extend_i32_u(int32(4637)) << 32
	goto d
p:
	G = 19771532
	a7 = m.G0
	c = a7 - 32
	m.G0 = c
	if uint32(e) < uint32(j) {
		goto q
	}
	if uint32(e) < uint32(k) {
		goto r
	}
	N = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(j) <= uint32(k) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	aY = Fn8682(m, l1, l2, 20102502, b+16)
	a = m.M
	if aY != 0 {
		goto a
	}
	if ag == -4398046511104 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4980))<<(uint(H)%64) | base.I64_extend_i32_u(b)
	aZ = Fn8682(m, l1, l2, 17041628, b+16)
	a = m.M
	if aZ != 0 {
		goto a
	}
t:
	a0 = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, 19776222, 2)
	a = m.M
	if a0 != 0 {
		goto a
	}
	k = int32(int64(Q) + int64(j))
	if uint32(k) < uint32(Q) {
		goto f
	}
	if uint32(e) < uint32(k) {
		goto f
	}
	at = o + 1
	au = 3
	av = aq + j<<(uint(au)%32)
	w = av + Q<<(uint(au)%32)
	aw = 0
	p = av
	f = aw
	I = 0
	x = aw
	l = ar
	q = as
	g = aJ
g:
	if p != w {
		goto u
	}
	ab = f
	u = g
	al = I
	z = l
	A = q
	am = g
h:
	if al != 1 {
		goto i
	}
	if uint64(u) <= 8796093022207 {
		goto i
	}
	v = u
	B = w
	C = ab
	K = 0
	D = z
	E = z
	r = A
	F = A
	L = u
j:
	if x != 0 {
		goto v
	}
w:
	aA = base.I32_wrap_i64(int64(uint64(v) >> 43))
	aB = 255
	if D&aB == r&aB {
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH | base.I64_extend_i32_u(b+14)
	a3 = Fn8682(m, l1, l2, 16779201, b+16)
	a = m.M
	if a3 == 0 {
		goto k
	}
	goto a
n:
	if 18446739675663040511 < uint64(ag) {
		goto y
	}
	aW = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, 19776220, 2)
	a = m.M
	if aW != 0 {
		goto a
	}
	goto c
m:
	aV = m.G0
	h = aV - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	aK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aK | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aK | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19768496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aX = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, 19776218, 2)
	a = m.M
	if aX != 0 {
		goto a
	}
	goto c
f:
	goto p
v:
	a2 = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, 19774836, 2)
	a = m.M
	if a2 != 0 {
		goto a
	}
	goto w
i:
	a1 = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, 19775650, 1)
	a = m.M
	if a1 != 0 {
		goto a
	}
	if at != P {
		o = at
		ar = l
		as = q
		aJ = am
		goto l
	}
	goto e
u:
	S = f + 1
	T = p + 8
	ah = *(*int64)(unsafe.Add(a, uint32(p)))
	if I == 1 {
		goto z
	}
A:
	ai = ah
	U = f
B:
	aL = 1
	if T != w {
		goto C
	}
	ab = S
	u = ai
	al = aL
	z = U
	A = f
	am = g
	goto h
D:
	v = g
	B = T
	C = S
	K = 1
	D = l
	E = f
	r = q
	F = f
	L = ah
	goto j
z:
	if g == ah {
		ai = g
		U = l
		goto B
	}
	if 8796093022207 < uint64(g) {
		goto D
	}
	goto A
C:
	V = S
	aj = ai
	W = T
	X = f
	Z = U
	i = V
	t = aj
	y = W
	ax = X
	Y = Z
E:
	J = *(*int64)(unsafe.Add(a, uint32(y)))
	if t == J {
		ak = t
		aa = Y
		goto F
	}
	if 8796093022207 < uint64(t) {
		goto G
	}
	ak = J
	aa = i
F:
	ay = i + 1
	az = y + 8
	if az != w {
		V = ay
		aj = ak
		W = az
		X = i
		Z = aa
		i = V
		t = aj
		y = W
		ax = X
		Y = Z
		goto E
	}
	ab = ay
	u = ak
	al = aL
	z = aa
	A = i
	am = J
	goto h
G:
	v = t
	B = y + 8
	C = i + 1
	K = 1
	D = Y
	E = i
	r = ax
	F = i
	L = J
	goto j
k:
	if v&4398046511104 == 0 {
		goto H
	}
	a5 = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, l1, 19774838, 5)
	a = m.M
	if a5 != 0 {
		goto a
	}
H:
	aC = x + 1
	aM = v & 4398046511103
	if aM == 0 {
		p = B
		f = C
		I = K
		x = aC
		l = E
		q = F
		g = L
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4979))<<(uint(H)%64) | aG
	a6 = Fn8682(m, l1, l2, 17041628, b+16)
	a = m.M
	if a6 == 0 {
		p = B
		f = C
		I = K
		x = aC
		l = E
		q = F
		g = L
		goto g
	}
	goto a
x:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	a4 = Fn8682(m, l1, l2, 16779204, b+16)
	a = m.M
	if a4 != 0 {
		goto a
	}
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = N | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aO = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aO | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aN | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aN | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a9
	O = base.I64_extend_i32_u(int32(4637)) << 32
	aP = O | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aP
	ba = Fn8682(m, l1, l2, 17063592, b+16)
	a = m.M
	if ba != 0 {
		n = s
		goto b
	}
	if ac == 1 {
		an = O
		goto d
	}
	ad = aD + 4
	aE = ac<<2 + -4
	ae = 0
I:
	bb = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O | base.I64_extend_i32_u(b)
	bc = Fn8682(m, l1, l2, 17063609, b+16)
	a = m.M
	if bc != 0 {
		goto a
	}
	aF = aE + -4
	if aF == 0 {
		an = O
		goto d
	}
	ad = ad + 4
	aE = aF
	ae = ae + 1
	goto I
}
func Fn12102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, d, e, s, B, C, o, t, D, u, v, E, F, G, i int32
	var p, w, H, I, q, x, J, y, z, K, L, N, j, r, g, f int32
	var k, h, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, l, ae, af, ag, ah, ai, aj, n, ak, al, am, an, ao, ap int32
	var aq, c, ar, as, at, au int32
	A = m.G0
	b = A - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e+-9) < 5 {
		goto b
	}
	if e == 32 {
		goto b
	}
	if uint32(e) < 133 {
		goto h
	}
	s = int32(uint32(e) >> 8)
	switch s + -22 {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto d
	case 10:
		goto j
	case 26:
		goto k
	default:
	}
	if s != 0 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e&255)+uint32(_consts[188]))))
	if C&1 != 0 {
		goto b
	}
d:
	if uint32(e+-127) < 33 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if uint32(e) < 128 {
		goto l
	}
	o = e&63 | -128
	t = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(o)
	D = t | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(D)
	i = 2
f:
	p = Fn12723(m, i)
	a = m.M
	if p == 0 {
		goto n
	}
	if i == 0 {
		goto o
	}
	base.MemoryCopy(m, p, b+32, i)
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
p:
	if uint32(d+-9) < 5 {
		goto c
	}
	if d == 32 {
		goto c
	}
	if uint32(d) < 133 {
		goto q
	}
	w = int32(uint32(d) >> 8)
	switch w + -22 {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto e
	case 10:
		goto s
	case 26:
		goto t
	default:
	}
	if w != 0 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d&255)+uint32(_consts[188]))))
	if I&1 != 0 {
		goto c
	}
e:
	if uint32(d+-127) < 33 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	if uint32(d) < 128 {
		goto u
	}
	q = d&63 | -128
	x = int32(uint32(d) >> 6)
	if 2048 <= uint32(d) {
		goto v
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(q)
	J = x | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(J)
	j = 2
g:
	r = Fn12723(m, j)
	a = m.M
	if r == 0 {
		goto w
	}
	if j == 0 {
		goto x
	}
	base.MemoryCopy(m, r, b+32, j)
x:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
y:
	g = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(k)+12))
	O = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 20090055, 17)
	a = m.M
	if O != 0 {
		c = g
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 != 0 {
		goto z
	}
	Q = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630303, 3)
	a = m.M
	if Q != 0 {
		c = g
		goto a
	}
	R = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19781608, 5)
	a = m.M
	if R != 0 {
		c = g
		goto a
	}
	S = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19776222, 2)
	a = m.M
	if S != 0 {
		c = g
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = Fn9162(m, T, U, f, k)
	a = m.M
	if V != 0 {
		c = g
		goto a
	}
	W = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19774836, 2)
	a = m.M
	if W != 0 {
		c = g
		goto a
	}
	X = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19781613, 3)
	a = m.M
	if X != 0 {
		c = g
		goto a
	}
	Y = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19776222, 2)
	a = m.M
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = Fn9162(m, Z, aa, f, k)
	a = m.M
	if ab != 0 {
		c = g
		goto a
	}
	ac = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630533, 2)
	a = m.M
	c = ac
a:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ar != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(b)+20))
		Fn12726(m, as)
		a = m.M
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if at != 0 {
		au = *(*int32)(unsafe.Add(a, uint32(b)+8))
		Fn12726(m, au)
		a = m.M
	}
	m.G0 = b + 48
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4960))<<32 | base.I64_extend_i32_u(b+16)
	Fn8591(m, b+4, 16777228, b+32)
	a = m.M
	goto p
h:
	if 31 < uint32(e) {
		goto d
	}
	goto b
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e&255)+uint32(_consts[188]))))
	if B&2 != 0 {
		goto b
	}
	goto d
k:
	if e == 12288 {
		goto b
	}
	goto d
i:
	if e == 5760 {
		goto b
	}
	goto d
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(e)
	i = 1
	goto f
m:
	u = int32(uint32(e) >> 12)
	v = t&63 | -128
	if !(65535 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(o)
		*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(v)
		E = u | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(E)
		i = 3
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(v)
	F = u&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(F)
	G = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(G)
	i = 4
	goto f
n:
	Fn8571(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4960))<<32 | base.I64_extend_i32_u(b+28)
	Fn8591(m, b+16, 16777228, b+32)
	a = m.M
	goto y
q:
	if 31 < uint32(d) {
		goto e
	}
	goto c
s:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d&255)+uint32(_consts[188]))))
	if H&2 != 0 {
		goto c
	}
	goto e
t:
	if d == 12288 {
		goto c
	}
	goto e
r:
	if d == 5760 {
		goto c
	}
	goto e
u:
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(d)
	j = 1
	goto g
v:
	y = int32(uint32(d) >> 12)
	z = x&63 | -128
	if !(65535 < uint32(d)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(q)
		*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(z)
		K = y | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(K)
		j = 3
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(z)
	L = y&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(L)
	N = int32(uint32(d)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(N)
	j = 4
	goto g
w:
	Fn8571(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ad = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630306, 3)
	a = m.M
	if ad != 0 {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	ae = Fn9216(m, b+32, 19781608, 5)
	a = m.M
	if ae != 0 {
		c = l
		goto a
	}
	af = Fn9216(m, b+32, 19776222, 2)
	a = m.M
	if af != 0 {
		c = l
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = Fn9162(m, ag, ah, b+32, 19630584)
	a = m.M
	if ai != 0 {
		c = l
		goto a
	}
	aj = Fn9216(m, b+32, 19630309, 2)
	a = m.M
	if aj != 0 {
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	ak = Fn9216(m, b+32, 19781613, 3)
	a = m.M
	if ak != 0 {
		c = n
		goto a
	}
	al = Fn9216(m, b+32, 19776222, 2)
	a = m.M
	if al != 0 {
		c = n
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ao = Fn9162(m, am, an, b+32, 19630584)
	a = m.M
	if ao != 0 {
		c = n
		goto a
	}
	ap = Fn9216(m, b+32, 19630309, 2)
	a = m.M
	if ap != 0 {
		c = 1
		goto a
	}
	aq = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19774971, 1)
	a = m.M
	c = aq
	goto a
}
func Fn12667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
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
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[189]))))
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
	*(*int32)(unsafe.Add(a, _consts[78])) = 68
	f = l3 + -1
	goto b
a:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[189]))))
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
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[189]))))
	if uint32(et) < uint32(c) {
		goto H
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = 68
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
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[189]))))
	if uint32(bQ) < uint32(b) {
		goto N
	}
	c = b
	d = h
	e = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[78])) = 28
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
	Q = Fn12623(m, l0)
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
	W = Fn12623(m, l0)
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
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[189]))))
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
	*(*int32)(unsafe.Add(a, _consts[78])) = 28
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
	ab = Fn12623(m, l0)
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
	ag = Fn12623(m, l0)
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
	aq = Fn12623(m, l0)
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
	ay = Fn12623(m, l0)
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
	z = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[189]))))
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
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[189]))))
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[189]))))
	if !(uint32(bR) < uint32(b)) {
		c = b
		d = h
		e = 0
		goto a
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(b*23)>>5)&7)+uint32(_consts[190]))))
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[189]))))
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
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[189]))))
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
	aE = Fn12623(m, l0)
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
	aJ = Fn12623(m, l0)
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
	aO = Fn12623(m, l0)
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
	aU = Fn12623(m, l0)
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
	aZ = Fn12623(m, l0)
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
	*(*int32)(unsafe.Add(a, _consts[78])) = 68
	f = l3
	goto b
}
