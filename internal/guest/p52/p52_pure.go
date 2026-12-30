//go:build !arm64 && !amd64

package p52

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p51"
	"math"
	"unsafe"
)

func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dT, B, dU, aV, N, bF, aW, aX, dV, aY, aZ, dW, t, dX, dY, dZ int32
	var al, d0, bG, bH, bI, bJ, d1, a0, a1, bK, d2, am, bL, bM, d3, bN int32
	var an, bO, bP, a2, d4, bQ, d5, bR, bS, a3, q, bT, C, k, ao, bU int32
	var T, U, O, ap, bV, bW, V, bX, aq, ar, d6, d7, bY, l, bZ, b0 int32
	var b1, d8, b2, b3, b4, b5, b6, a4, b7, d9, b8, ea, b, a5, b9, a6 int32
	var D, u, eb, ec, W, ed, ee, a7, a8, ca, ef, cb, eg, as, at, au int32
	var cc, y, eh, ei, ej, ek, el, E, cd, em, ce, X, a9, e, en, eo int32
	var ep, cf, eq, cg, ba, er, es, bb, av, ch, ci, cj, bc, P, et, eu int32
	var z, ev, ew, ex, ey, ez, F, ck, eA, cl, Y, bd, f, eB, eC, eD int32
	var cm, eE, cn, be, eF, eG, bf, aw, co, cp, Q, eH, eI, cq, bg, cr int32
	var ax, ay, eJ, eK, cs, ct, cu, cv, eL, cw, bh, eM, eN, eO, cx, cy int32
	var Z, cz, az, aA, eP, eQ, cA, n, cB, cC, cD, eR, cE, cF, cG, cH int32
	var cI, bi, cJ, eS, cK, eT, c, aB, aa, ab, bj, aC, cL, eU, aD, v int32
	var eV, eW, eX, eY, eZ, G, cM, e0, cN, ac, bk, g, e1, e2, e3, cO int32
	var e4, cP, bl, e5, e6, bm, aE, cQ, cR, bn, aF, cS, cT, aG, aH, cU int32
	var e7, cV, e8, aI, cW, cX, ad, cY, aJ, aK, e9, fa, cZ, o, c0, c1 int32
	var c2, fb, c3, c4, c5, c6, c7, bo, c8, fc, c9, fd, d, da, ae, af int32
	var bp, aL, db, aM, w, fe, ff, fg, fh, fi, H, dc, fj, dd, ag, bq int32
	var h, fk, fl, fm, de, fn, df, br, fo, fp, bs, aN, dg, dh, di, r int32
	var fq, dj, fr, fs, ft, fu, fv, fw, I, dk, fx, dl, ah, bt, J, R int32
	var s, fy, fz, fA, fB, fC, K, dm, fD, dn, ai, bu, i, fE, fF, do int32
	var fG, dp, bv, fH, fI, bw, aO, dq, bx, dr, fJ, ds, aP, dt, fK, fL int32
	var du, by, dv, aQ, aR, fM, fN, dw, dx, dy, dz, dA, dB, aj, S, A int32
	var fO, fP, fQ, fR, fS, L, dC, fT, dD, ak, bz, j, fU, fV, fW, dE int32
	var fX, dF, bA, fY, fZ, bB, aS, dG, dH, bC, f0, f1, dI, bD, dJ, aT int32
	var aU, f2, f3, dK, dL, dM, dN, bE, dO, dP, p, dQ, dR, dS, x int32
	dT = m.G0
	B = dT - 64
	m.G0 = B
	if l3 == 0 {
		goto an
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aV = dU + l2
F:
	N = 0
	bF = Fn4244(m, l1, l2, N, l3, 20155052, N, 2, N, N, B+12)
	a = m.M
	if bF == N {
		x = N
		goto c
	}
	aW = bF
	aX = aV
ao:
	if aX != 0 {
		goto ap
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bU = dV
	T = l0 + 16
	U = -1
	O = 2147483647
aq:
	ap = 0
	bV = 11
	if uint32(U) < uint32(bV) {
		goto ar
	}
	bW = bV
as:
	V = bW + 1
	if -1 < V {
		goto at
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	b = 0
G:
	if b == 0 {
		x = ap
		goto c
	}
	a5 = bU + -1
	if U != 0 {
		goto au
	}
	bc = a5
av:
	if 0 <= bc {
		goto aw
	}
	Q = O
f:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = Q
	if b == 0 {
		goto ax
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(eH+87))))
	if eI&2 != 0 {
		goto ay
	}
ax:
	Fn4147(m, 16960581, 3269)
	a = m.M
	cu = -1
az:
	if cu < 0 {
		goto d
	}
	x = b
c:
	m.G0 = B + 64
	return x
an:
	if l1 == 0 {
		aV = l2
		goto F
	}
	if 3 <= uint32(l2) {
		aV = l2
		goto F
	}
	aW = l1
	aX = l2
	goto ao
d:
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dR {
		x = ap
		goto c
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	if dS != 0 {
		x = ap
		goto c
	}
	Fn2144(m, b)
	a = m.M
	x = ap
	goto c
H:
	Fn2144(m, dQ)
	a = m.M
	goto d
aA:
	cv = 0
	eL = Fn516(m, a3, B+20, cv)
	a = m.M
	if eL != 0 {
		x = cv
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+28))
	switch bh {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	aI = 0
	cW = 11
	if uint32(q) < uint32(cW) {
		goto aD
	}
	cX = cW
aE:
	ad = cX + 1
	if -1 < ad {
		goto aF
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	d = 0
I:
	if d == 0 {
		p = aI
		goto a
	}
	if q != 0 {
		goto aG
	}
	r = ao
aH:
	fq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if fq != 20154224 {
		goto aI
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dj + 1
aJ:
	fr = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = l0
	dt = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = dt
	if d == 0 {
		goto aL
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK+87))))
	if fL&2 != 0 {
		goto aM
	}
aL:
	Fn4147(m, 16960581, 3269)
	a = m.M
	dy = -1
aN:
	if dy < 0 {
		goto b
	}
	p = d
a:
	Fn515(m, B+20)
	a = m.M
	x = p
	goto c
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aY != 0 {
		goto aO
	}
	aZ = 20198636
aP:
	dW = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	t = Fn507(m, dW)
	a = m.M
	if t == 0 {
		goto aQ
	}
	if t != 0 {
		goto aR
	}
	Fn4147(m, 16960771, 714)
	a = m.M
J:
	bN = -1
aS:
	an = bN
K:
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto L
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto L
	}
	Fn2144(m, t)
	a = m.M
L:
	if an != -1 {
		a3 = aZ
		q = an
		goto aT
	}
aQ:
	a2 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = *(*int32)(unsafe.Add(a, uint32(d4+88)))
	if bQ == a2 {
		bR = a2
		goto aU
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	bR = d5
aU:
	if bR != 0 {
		x = a2
		goto c
	}
	bS = aZ
aV:
	a3 = bS
	q = -1
aT:
	bT = 2147483647
	if uint32(q) < uint32(bT) {
		goto aW
	}
	C = bT
aX:
	k = l0 + 16
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a3 != 20198636 {
		goto aA
	}
	bU = ao
	T = k
	U = q
	O = C
	goto aq
aO:
	if aX == 1 {
		bS = aY
		goto aV
	}
	aZ = aY
	goto aP
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(t+4)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX+87))))
	if dY&1 == 0 {
		dZ = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, dZ, 16951298)
		a = m.M
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if !(15 < uint32(al)) {
		d0 = *(*int32)(unsafe.Add(a, uint32(t+12)))
		an = d0 * (1 - al&3)
		goto K
	}
	bG = 3
	bH = int32(uint32(al) >> (uint(bG) % 32))
	bI = al & bG
	bJ = bH<<2 + t
	d1 = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	a0 = d1
	a1 = bJ + 4
	bK = bH + -1
aY:
	if 3 < uint32(a0) {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	am = d2 | a0<<30
	bL = bK + -1
	if 0 < bL {
		a0 = am
		a1 = a1 + -4
		bK = bL
		goto aY
	}
	if am < 0 {
		goto aZ
	}
	an = am * (1 - bI)
	goto K
o:
	d3 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, d3, 16803312)
	a = m.M
	goto J
aZ:
	if uint32(bI) < 2 {
		goto o
	}
	bM = -2147483648
	if am == bM {
		bN = bM
		goto aS
	}
	goto o
aW:
	C = q
	goto aX
ar:
	bW = U
	goto as
at:
	bX = 0
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4])))
	if ar == bX {
		goto a0
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[4]))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[5]))) = d7 + -1
	Fn2197(m, ar)
	a = m.M
	l = ar
a1:
	if V != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
a3:
	b3 = *(*int32)(unsafe.Add(a, _consts[3]))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+3836)))
	b5 = b4 + 4
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	a4 = l + -8
	*(*int32)(unsafe.Add(a, uint32(b6))) = a4
	b7 = l + -4
	d9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6 | d9&3
	*(*int32)(unsafe.Add(a, uint32(l+16))) = V
	*(*int32)(unsafe.Add(a, uint32(l+8))) = V
	b8 = b3 + 3824
	ea = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ea + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = b4
	*(*int32)(unsafe.Add(a, uint32(b5))) = a4
	b = l
	goto G
M:
	b = b2
	goto G
a0:
	bY = Fn4220(m, 20187664)
	a = m.M
	if bY == 0 {
		b2 = bX
		goto M
	}
	l = bY
	goto a1
a2:
	bZ = Fn2363(m, V, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bZ
	if bZ != 0 {
		goto a3
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		goto N
	}
	Fn2144(m, l)
	a = m.M
N:
	d8 = Fn4137(m)
	a = m.M
	b2 = d8
	goto M
au:
	b9 = l0 + 16
	a6 = a5
	D = 0
a4:
	if a6 < 0 {
		Q = D
		goto f
	}
	u = a6
a5:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b9+u))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb<<2)+uint32(_consts[6]))))
	if ec&8 != 0 {
		goto a6
	}
	if u != 0 {
		goto a7
	}
	a8 = u
a8:
	ca = -1
	if a5 != u {
		as = ca
		at = a8
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ef != 20154224 {
		as = ca
		at = a8
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cb {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cb + 1
a9:
	eg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = l0
	Q = D + 1
	goto f
ba:
	bc = as
	goto av
p:
	au = b9 + at
	cc = u - at
	y = cc + 1
	if -1 < y {
		goto bb
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ei, 16907759)
	a = m.M
	e = eh
g:
	if e == 0 {
		goto d
	}
	if 11 < uint32(D) {
		goto bc
	}
	en = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(en+D<<2))) = e
q:
	cj = D + 1
	if cj != O {
		a6 = as
		D = cj
		goto a4
	}
	goto ba
a7:
	W = u
bd:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15+W))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed<<2)+uint32(_consts[6]))))
	if ee&8 != 0 {
		goto be
	}
	a7 = W + -1
	if a7 == 0 {
		a8 = a7
		goto a8
	}
	W = a7
	goto bd
a6:
	if 0 < u {
		u = u + -1
		goto a5
	}
	Q = D
	goto f
be:
	as = W + -1
	at = W
	goto p
bb:
	if au == 0 {
		goto bf
	}
	if y == 1 {
		ej = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
		e = ej*24 + 20268852
		goto g
	}
bf:
	if y == 0 {
		e = 20268832
		goto g
	}
	if !(uint32(y) < 2147483631) {
		ek = 0
		el = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, el, 16928966)
		a = m.M
		e = ek
		goto g
	}
	E = Fn2372(m, cc+18)
	a = m.M
	if E == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 20154224
	cd = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < cd {
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = cd + 1
bh:
	Fn2197(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(E+8))) = y
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(E+y+16))) = uint8(em)
	X = E
bi:
	if au == 0 {
		a9 = X
		goto r
	}
	if y == 0 {
		a9 = X
		goto r
	}
	base.MemoryCopy(m, X+16, au, y)
	e = X
	goto g
r:
	e = a9
	goto g
bg:
	ce = Fn4137(m)
	a = m.M
	if ce != 0 {
		X = ce
		goto bi
	}
	a9 = 0
	goto r
bc:
	if e == 0 {
		goto O
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+84)))
	if ep&33554432 == 0 {
		goto O
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cf + 1
bj:
	eq = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cg = b + 8
	ba = *(*int32)(unsafe.Add(a, uint32(cg)))
	if eq <= ba {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ba + 1
	er = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(er+ba<<2))) = e
	bb = 0
P:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if bb == 0 {
		goto bl
	}
	if 1073741823 < av {
		goto d
	}
	ch = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		goto d
	}
	dQ = e
	goto H
O:
	Fn4147(m, 16960581, 569)
	a = m.M
	bb = -1
	goto P
bk:
	es = Fn1566(m, b, e)
	a = m.M
	bb = es
	goto P
bl:
	if 1073741823 < av {
		goto q
	}
	ci = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto q
	}
	Fn2144(m, e)
	a = m.M
	goto q
aw:
	P = bc
bm:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16+P))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et<<2)+uint32(_consts[6]))))
	if eu&8 == 0 {
		goto bn
	}
	if 0 < P {
		P = P + -1
		goto bm
	}
	Q = O
	goto f
bn:
	z = P + 1
	if -1 < z {
		goto bo
	}
	ev = 0
	ew = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ew, 16907759)
	a = m.M
	f = ev
h:
	if f == 0 {
		goto d
	}
	if 11 < uint32(U) {
		goto bp
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(eB+O<<2))) = f
s:
	Q = O + 1
	goto f
bo:
	if T == 0 {
		goto bq
	}
	if z == 1 {
		ex = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
		f = ex*24 + 20268852
		goto h
	}
bq:
	if z == 0 {
		f = 20268832
		goto h
	}
	if !(uint32(z) < 2147483631) {
		ey = 0
		ez = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, ez, 16928966)
		a = m.M
		f = ey
		goto h
	}
	F = Fn2372(m, P+18)
	a = m.M
	if F == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 20154224
	ck = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < ck {
		goto bs
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = ck + 1
bs:
	Fn2197(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(F+8))) = z
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(F+z+16))) = uint8(eA)
	Y = F
bt:
	if T == 0 {
		bd = Y
		goto t
	}
	if z == 0 {
		bd = Y
		goto t
	}
	base.MemoryCopy(m, Y+16, T, z)
	f = Y
	goto h
t:
	f = bd
	goto h
br:
	cl = Fn4137(m)
	a = m.M
	if cl != 0 {
		Y = cl
		goto bt
	}
	bd = 0
	goto t
bp:
	if f == 0 {
		goto Q
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC+84)))
	if eD&33554432 == 0 {
		goto Q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cm + 1
bu:
	eE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cn = b + 8
	be = *(*int32)(unsafe.Add(a, uint32(cn)))
	if eE <= be {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = be + 1
	eF = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(eF+be<<2))) = f
	bf = 0
R:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if bf == 0 {
		goto bw
	}
	if 1073741823 < aw {
		goto d
	}
	co = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co == 0 {
		dQ = f
		goto H
	}
	goto d
Q:
	Fn4147(m, 16960581, 569)
	a = m.M
	bf = -1
	goto R
bv:
	eG = Fn1566(m, b, f)
	a = m.M
	bf = eG
	goto R
bw:
	if 1073741823 < aw {
		goto s
	}
	cp = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp
	if cp != 0 {
		goto s
	}
	Fn2144(m, f)
	a = m.M
	goto s
ay:
	cq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cq < 2 {
		goto S
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cr = bg + cq<<2 + -4
	if uint32(cr) <= uint32(bg) {
		goto S
	}
	ax = bg
	ay = cr
bx:
	eJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	eK = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = eK
	*(*int32)(unsafe.Add(a, uint32(ay))) = eJ
	cs = ax + 4
	ct = ay + -4
	if uint32(cs) < uint32(ct) {
		ax = cs
		ay = ct
		goto bx
	}
S:
	cu = 0
	goto az
e:
	bE = 0
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		p = bE
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		p = bE
		goto a
	}
	Fn2144(m, c)
	a = m.M
	p = bE
	goto a
T:
	Fn2144(m, dN)
	a = m.M
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bC
	if c == 0 {
		goto by
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0+87))))
	if f1&2 != 0 {
		goto bz
	}
by:
	Fn4147(m, 16960581, 3269)
	a = m.M
	dM = -1
bA:
	if dM < 0 {
		goto e
	}
	p = c
	goto a
v:
	if aj < -1 {
		bC = S
		goto u
	}
	A = aj + 1
	if -1 < A {
		goto bB
	}
	fO = 0
	fP = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, fP, 16907759)
	a = m.M
	j = fO
i:
	if j == 0 {
		goto e
	}
	if 11 < S {
		goto bC
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(fU+S<<2))) = j
w:
	bC = S + 1
	goto u
aC:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	cx = 11
	if uint32(q) < uint32(cx) {
		goto bD
	}
	cy = cx
bE:
	Z = cy + 1
	if -1 < Z {
		goto bF
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	c = 0
U:
	if c != 0 {
		goto bG
	}
	p = 0
	goto a
aB:
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, eN, 16862115)
	a = m.M
	p = eM
	goto a
bG:
	aB = ao + -1
	if aB < 0 {
		cU = aB
		goto V
	}
	if q == 0 {
		aG = aB
		aH = C
		goto x
	}
	aa = aB
	ab = 0
bH:
	bj = l0
	aC = 0
bI:
	cL = bj + aa
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(cL+16))))
	if eU != eO&255 {
		goto bJ
	}
	aD = cL + 17
	v = 0 - aC
	if -1 < v {
		goto bK
	}
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, eW, 16907759)
	a = m.M
	g = eV
j:
	if g == 0 {
		goto e
	}
	if 11 < uint32(ab) {
		goto bL
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(e1+ab<<2))) = g
y:
	bn = ab + 1
	aF = aa + aC
	if aF <= 0 {
		goto bM
	}
	if bn == C {
		goto bN
	}
	aa = aF + -1
	ab = bn
	goto bH
bD:
	cy = q
	goto bE
bF:
	cz = 0
	az = *(*int32)(unsafe.Add(a, _consts[3]))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4])))
	if aA == cz {
		goto bO
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[4]))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[5]))) = eQ + -1
	Fn2197(m, aA)
	a = m.M
	n = aA
bP:
	if Z != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
bR:
	cF = *(*int32)(unsafe.Add(a, _consts[3]))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+3836)))
	cH = cG + 4
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bi = n + -8
	*(*int32)(unsafe.Add(a, uint32(cI))) = bi
	cJ = n + -4
	eS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cI | eS&3
	*(*int32)(unsafe.Add(a, uint32(n+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(n+8))) = Z
	cK = cF + 3824
	eT = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = eT + 1
	*(*int32)(unsafe.Add(a, uint32(bi))) = cG
	*(*int32)(unsafe.Add(a, uint32(cH))) = bi
	c = n
	goto U
W:
	c = cE
	goto U
bO:
	cA = Fn4220(m, 20187664)
	a = m.M
	if cA == 0 {
		cE = cz
		goto W
	}
	n = cA
	goto bP
bQ:
	cB = Fn2363(m, Z, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = cB
	if cB != 0 {
		goto bR
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cC {
		goto X
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cD
	if cD != 0 {
		goto X
	}
	Fn2144(m, n)
	a = m.M
X:
	eR = Fn4137(m)
	a = m.M
	cE = eR
	goto W
V:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e7 != 20154224 {
		aj = cU
		S = 0
		goto v
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cV {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cV + 1
bS:
	e8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = l0
	bC = 1
	goto u
x:
	if aH != 0 {
		aj = aG
		S = aH
		goto v
	}
	cU = aG
	goto V
bN:
	aG = aF + -1
	aH = C
	goto x
bT:
	aG = aa
	aH = ab
	goto x
bJ:
	cS = -1
	cT = aC + cS
	if 0 < aa+cT+1 {
		bj = bj + cS
		aC = cT
		goto bI
	}
	goto bT
bK:
	if aD == 0 {
		goto bU
	}
	if v == 1 {
		eX = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
		g = eX*24 + 20268852
		goto j
	}
bU:
	if v == 0 {
		g = 20268832
		goto j
	}
	if !(uint32(v) < 2147483631) {
		eY = 0
		eZ = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, eZ, 16928966)
		a = m.M
		g = eY
		goto j
	}
	G = Fn2372(m, v+17)
	a = m.M
	if G == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 20154224
	cM = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < cM {
		goto bW
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = cM + 1
bW:
	Fn2197(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(G+8))) = v
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(G+v+16))) = uint8(e0)
	ac = G
bX:
	if aD == 0 {
		bk = ac
		goto z
	}
	if v == 0 {
		bk = ac
		goto z
	}
	base.MemoryCopy(m, ac+16, aD, v)
	g = ac
	goto j
z:
	g = bk
	goto j
bV:
	cN = Fn4137(m)
	a = m.M
	if cN != 0 {
		ac = cN
		goto bX
	}
	bk = 0
	goto z
bL:
	if g == 0 {
		goto Y
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+84)))
	if e3&33554432 == 0 {
		goto Y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cO + 1
bY:
	e4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cP = c + 8
	bl = *(*int32)(unsafe.Add(a, uint32(cP)))
	if e4 <= bl {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = bl + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(e5+bl<<2))) = g
	bm = 0
Z:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if bm == 0 {
		goto b0
	}
	if 1073741823 < aE {
		goto e
	}
	cQ = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cQ
	if cQ != 0 {
		goto e
	}
	dN = g
	goto T
Y:
	Fn4147(m, 16960581, 569)
	a = m.M
	bm = -1
	goto Z
bZ:
	e6 = Fn1566(m, c, g)
	a = m.M
	bm = e6
	goto Z
b0:
	if 1073741823 < aE {
		goto y
	}
	cR = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	if cR != 0 {
		goto y
	}
	Fn2144(m, g)
	a = m.M
	goto y
bM:
	aj = aF + -1
	S = bn
	goto v
aD:
	cX = q
	goto aE
aF:
	cY = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4])))
	if aK == cY {
		goto b1
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4]))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5]))) = fa + -1
	Fn2197(m, aK)
	a = m.M
	o = aK
b2:
	if ad != 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
b4:
	c4 = *(*int32)(unsafe.Add(a, _consts[3]))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+3836)))
	c6 = c5 + 4
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bo = o + -8
	*(*int32)(unsafe.Add(a, uint32(c7))) = bo
	c8 = o + -4
	fc = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = c7 | fc&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = ad
	*(*int32)(unsafe.Add(a, uint32(o+8))) = ad
	c9 = c4 + 3824
	fd = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = fd + 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = c5
	*(*int32)(unsafe.Add(a, uint32(c6))) = bo
	d = o
	goto I
aa:
	d = c3
	goto I
b1:
	cZ = Fn4220(m, 20187664)
	a = m.M
	if cZ == 0 {
		c3 = cY
		goto aa
	}
	o = cZ
	goto b2
b3:
	c0 = Fn2363(m, ad, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = c0
	if c0 != 0 {
		goto b4
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto ab
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 != 0 {
		goto ab
	}
	Fn2144(m, o)
	a = m.M
ab:
	fb = Fn4137(m)
	a = m.M
	c3 = fb
	goto aa
b:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		p = aI
		goto a
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		p = aI
		goto a
	}
	Fn2144(m, d)
	a = m.M
	p = aI
	goto a
ac:
	Fn2144(m, dz)
	a = m.M
	goto b
n:
	dt = aP + 1
	goto aK
b5:
	if 1073741823 < aO {
		aP = R
		goto n
	}
	ds = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		aP = R
		goto n
	}
	Fn2144(m, i)
	a = m.M
	aP = R
	goto n
ad:
	fJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fJ+bx<<2))) = dr
	aP = bx
	goto n
ae:
	if -1 < s {
		goto b6
	}
	fy = 0
	fz = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, fz, 16907759)
	a = m.M
	i = fy
k:
	if i == 0 {
		goto b
	}
	if uint32(R) <= 11 {
		bx = R
		dr = i
		goto ad
	}
	if i == 0 {
		goto af
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE+84)))
	if fF&33554432 == 0 {
		goto af
	}
	do = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < do {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = do + 1
b7:
	fG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	dp = d + 8
	bv = *(*int32)(unsafe.Add(a, uint32(dp)))
	if fG <= bv {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = bv + 1
	fH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fH+bv<<2))) = i
	bw = 0
ag:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bw == 0 {
		goto b5
	}
	if 1073741823 < aO {
		goto b
	}
	dq = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq == 0 {
		dz = i
		goto ac
	}
	goto b
aG:
	da = 0
	ae = ao
	af = da
	bp = da
b9:
	aL = Fn761(m, k, ae, cw, bh, -1, 2)
	a = m.M
	if aL < 0 {
		goto ca
	}
	db = aL + bh
	aM = k + db
	w = ae - db
	if -1 < w {
		goto cb
	}
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ff, 16907759)
	a = m.M
	h = fe
l:
	if h == 0 {
		goto b
	}
	if 11 < uint32(af) {
		goto cc
	}
	fk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fk+bp))) = h
A:
	di = af + 1
	if C != di {
		ae = aL
		af = di
		bp = bp + 4
		goto b9
	}
	R = C
	s = aL
	goto ae
ca:
	if af != 0 {
		R = af
		s = ae
		goto ae
	}
	r = ae
	goto aH
cb:
	if aM == 0 {
		goto cd
	}
	if w == 1 {
		fg = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
		h = fg*24 + 20268852
		goto l
	}
cd:
	if w == 0 {
		h = 20268832
		goto l
	}
	if !(uint32(w) < 2147483631) {
		fh = 0
		fi = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, fi, 16928966)
		a = m.M
		h = fh
		goto l
	}
	H = Fn2372(m, w+17)
	a = m.M
	if H == 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 20154224
	dc = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < dc {
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = dc + 1
cf:
	Fn2197(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(H+8))) = w
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(H+w+16))) = uint8(fj)
	ag = H
cg:
	if aM == 0 {
		bq = ag
		goto B
	}
	if w == 0 {
		bq = ag
		goto B
	}
	base.MemoryCopy(m, ag+16, aM, w)
	h = ag
	goto l
B:
	h = bq
	goto l
ce:
	dd = Fn4137(m)
	a = m.M
	if dd != 0 {
		ag = dd
		goto cg
	}
	bq = 0
	goto B
cc:
	if h == 0 {
		goto ah
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl+84)))
	if fm&33554432 == 0 {
		goto ah
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = de + 1
ch:
	fn = *(*int32)(unsafe.Add(a, uint32(d+16)))
	df = d + 8
	br = *(*int32)(unsafe.Add(a, uint32(df)))
	if fn <= br {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = br + 1
	fo = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fo+br<<2))) = h
	bs = 0
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if bs == 0 {
		goto cj
	}
	if 1073741823 < aN {
		goto b
	}
	dg = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg
	if dg != 0 {
		goto b
	}
	dz = h
	goto ac
ah:
	Fn4147(m, 16960581, 569)
	a = m.M
	bs = -1
	goto ai
ci:
	fp = Fn1566(m, d, h)
	a = m.M
	bs = fp
	goto ai
cj:
	if 1073741823 < aN {
		goto A
	}
	dh = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto A
	}
	Fn2144(m, h)
	a = m.M
	goto A
aI:
	if -1 < r {
		goto ck
	}
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ft, 16907759)
	a = m.M
	J = fs
m:
	if J == 0 {
		goto b
	}
	bx = 0
	dr = J
	goto ad
ck:
	if k == 0 {
		goto cl
	}
	if r == 1 {
		fu = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		J = fu*24 + 20268852
		goto m
	}
cl:
	if r == 0 {
		J = 20268832
		goto m
	}
	if !(uint32(r) < 2147483631) {
		fv = 0
		fw = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, fw, 16928966)
		a = m.M
		J = fv
		goto m
	}
	I = Fn2372(m, r+17)
	a = m.M
	if I == 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 20154224
	dk = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < dk {
		goto cn
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = dk + 1
cn:
	Fn2197(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(I+8))) = r
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(I+r+16))) = uint8(fx)
	ah = I
co:
	if k == 0 {
		bt = ah
		goto C
	}
	if r == 0 {
		bt = ah
		goto C
	}
	base.MemoryCopy(m, ah+16, k, r)
	J = ah
	goto m
C:
	J = bt
	goto m
cm:
	dl = Fn4137(m)
	a = m.M
	if dl != 0 {
		ah = dl
		goto co
	}
	bt = 0
	goto C
b6:
	if k == 0 {
		goto cp
	}
	if s == 1 {
		fA = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		i = fA*24 + 20268852
		goto k
	}
cp:
	if s == 0 {
		i = 20268832
		goto k
	}
	if !(uint32(s) < 2147483631) {
		fB = 0
		fC = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, fC, 16928966)
		a = m.M
		i = fB
		goto k
	}
	K = Fn2372(m, s+17)
	a = m.M
	if K == 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 20154224
	dm = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < dm {
		goto cr
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = dm + 1
cr:
	Fn2197(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(K+8))) = s
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(K+s+16))) = uint8(fD)
	ai = K
cs:
	if k == 0 {
		bu = ai
		goto D
	}
	if s == 0 {
		bu = ai
		goto D
	}
	base.MemoryCopy(m, ai+16, k, s)
	i = ai
	goto k
D:
	i = bu
	goto k
cq:
	dn = Fn4137(m)
	a = m.M
	if dn != 0 {
		ai = dn
		goto cs
	}
	bu = 0
	goto D
af:
	Fn4147(m, 16960581, 569)
	a = m.M
	bw = -1
	goto ag
b8:
	fI = Fn1566(m, d, i)
	a = m.M
	bw = fI
	goto ag
aM:
	du = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if du < 2 {
		goto aj
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dv = by + du<<2 + -4
	if uint32(dv) <= uint32(by) {
		goto aj
	}
	aQ = by
	aR = dv
ct:
	fM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	fN = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fN
	*(*int32)(unsafe.Add(a, uint32(aR))) = fM
	dw = aQ + 4
	dx = aR + -4
	if uint32(dw) < uint32(dx) {
		aQ = dw
		aR = dx
		goto ct
	}
aj:
	dy = 0
	goto aN
bB:
	if k == 0 {
		goto cu
	}
	if A == 1 {
		fQ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		j = fQ*24 + 20268852
		goto i
	}
cu:
	if A == 0 {
		j = 20268832
		goto i
	}
	if !(uint32(A) < 2147483631) {
		fR = 0
		fS = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, fS, 16928966)
		a = m.M
		j = fR
		goto i
	}
	L = Fn2372(m, aj+18)
	a = m.M
	if L == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 20154224
	dC = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < dC {
		goto cw
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = dC + 1
cw:
	Fn2197(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(L+8))) = A
	fT = 0
	*(*uint8)(unsafe.Add(a, uint32(L+A+16))) = uint8(fT)
	ak = L
cx:
	if k == 0 {
		bz = ak
		goto E
	}
	if A == 0 {
		bz = ak
		goto E
	}
	base.MemoryCopy(m, ak+16, k, A)
	j = ak
	goto i
E:
	j = bz
	goto i
cv:
	dD = Fn4137(m)
	a = m.M
	if dD != 0 {
		ak = dD
		goto cx
	}
	bz = 0
	goto E
bC:
	if j == 0 {
		goto ak
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV+84)))
	if fW&33554432 == 0 {
		goto ak
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dE + 1
cy:
	fX = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dF = c + 8
	bA = *(*int32)(unsafe.Add(a, uint32(dF)))
	if fX <= bA {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = bA + 1
	fY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(fY+bA<<2))) = j
	bB = 0
al:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if bB == 0 {
		goto cA
	}
	if 1073741823 < aS {
		goto e
	}
	dG = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dG
	if dG == 0 {
		dN = j
		goto T
	}
	goto e
ak:
	Fn4147(m, 16960581, 569)
	a = m.M
	bB = -1
	goto al
cz:
	fZ = Fn1566(m, c, j)
	a = m.M
	bB = fZ
	goto al
cA:
	if 1073741823 < aS {
		goto w
	}
	dH = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto w
	}
	Fn2144(m, j)
	a = m.M
	goto w
bz:
	dI = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if dI < 2 {
		goto am
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dJ = bD + dI<<2 + -4
	if uint32(dJ) <= uint32(bD) {
		goto am
	}
	aT = bD
	aU = dJ
cB:
	f2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	f3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = f3
	*(*int32)(unsafe.Add(a, uint32(aU))) = f2
	dK = aT + 4
	dL = aU + -4
	if uint32(dK) < uint32(dL) {
		aT = dK
		aU = dL
		goto cB
	}
am:
	dM = 0
	goto bA
}
func Fn836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dr, b, ds, aN, O, bo, aO, aP, dt, aQ, aR, du, t, dv, dw, dx int32
	var am, dy, bp, bq, br, bs, dz, aS, aT, bt, dA, an, bu, bv, dB, bw int32
	var ao, bx, by, aU, dC, bz, dD, bA, bB, aV, s, bC, R, A, u, S int32
	var C, bD, bE, T, bF, ap, aq, dE, dF, bG, o, bH, bI, bJ, dG, bK int32
	var bL, bM, bN, bO, aW, bP, dH, bQ, dI, c, bR, bS, ar, D, as, dJ int32
	var dK, bT, B, bU, at, bV, au, dL, dM, bW, P, dN, bX, dO, av, v int32
	var dP, dQ, dR, dS, dT, E, bY, dU, bZ, U, aX, f, dV, dW, dX, b0 int32
	var dY, b1, aY, dZ, d0, aZ, aw, b2, b3, b4, ax, F, n, d1, d2, b5 int32
	var d3, d4, d5, d6, d7, G, b6, d8, b7, V, a0, g, d9, ea, eb, b8 int32
	var ec, b9, a1, ed, ee, a2, ay, ca, cb, H, cc, ef, az, cd, a3, eg int32
	var eh, ei, ce, cf, W, cg, aA, aB, ej, ek, ch, p, ci, cj, ck, el int32
	var cl, cm, cn, co, cp, a4, cq, em, cr, en, d, cs, ct, X, a5, Y int32
	var Z, l, eo, ep, eq, er, es, et, I, cu, eu, cv, aa, a6, h, ev int32
	var ew, ex, cw, ey, cx, a7, ez, eA, a8, aC, cy, cz, cA, a9, ba, cB int32
	var cC, ab, ac, cD, eB, cE, eC, ad, aD, aE, w, eD, eE, eF, eG, eH int32
	var J, cF, eI, cG, ae, bb, i, eJ, eK, eL, cH, eM, cI, bc, eN, eO int32
	var bd, aF, cJ, cK, be, cL, cM, af, cN, aG, aH, eP, eQ, cO, q, cP int32
	var cQ, cR, eR, cS, cT, cU, cV, cW, bf, cX, eS, cY, eT, e, cZ, bg int32
	var Q, ag, bh, ah, r, eU, eV, eW, eX, eY, K, c0, eZ, c1, ai, bi int32
	var j, e0, e1, e2, c2, e3, c3, bj, e4, e5, bk, aI, c4, c5, c6, c7 int32
	var c8, e6, c9, e7, aJ, aj, aK, x, e8, e9, fa, fb, fc, L, da, fd int32
	var db, ak, bl, k, fe, ff, fg, dc, fh, dd, bm, fi, fj, bn, aL, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, N, al, aM, do, dp, dq, y int32
	var z int32
	dr = m.G0
	b = dr - 64
	m.G0 = b
	if l3 == 0 {
		goto al
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aN = ds + l2
D:
	O = 0
	bo = Fn4244(m, l1, l2, O, l3, 20155128, O, 2, O, O, b+12)
	a = m.M
	if bo == O {
		y = b
		z = O
		goto a
	}
	aO = bo
	aP = aN
am:
	if aP != 0 {
		goto an
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = dt
	S = -1
	C = 2147483647
ao:
	bD = 11
	if uint32(S) < uint32(bD) {
		goto ap
	}
	bE = bD
aq:
	T = bE + 1
	if -1 < T {
		goto ar
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	c = 0
E:
	if c != 0 {
		goto as
	}
	y = b
	z = 0
a:
	m.G0 = y + 64
	return z
al:
	if l1 == 0 {
		aN = l2
		goto D
	}
	if 3 <= uint32(l2) {
		aN = l2
		goto D
	}
	aO = l1
	aP = l2
	goto am
b:
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if dp <= 1073741823 {
		goto at
	}
	y = b
	z = 0
	goto a
F:
	Fn2144(m, do)
	a = m.M
	goto b
au:
	cc = 0
	ef = Fn516(m, aV, b+20, cc)
	a = m.M
	if ef != 0 {
		y = b
		z = cc
		goto a
	}
	az = l0 + 16
	cd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch a3 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	cL = 11
	if uint32(s) < uint32(cL) {
		goto ax
	}
	cM = cL
ay:
	af = cM + 1
	if -1 < af {
		goto az
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	e = 0
G:
	if e == 0 {
		N = b
		goto c
	}
	cZ = 0
	if s == cZ {
		c8 = cZ
		goto H
	}
	bg = 0
	Q = bg
	ag = bg
	bh = bg
aA:
	ah = az + Q
	r = Fn761(m, ah, A-Q, cd, a3, -1, 1)
	a = m.M
	if r < 0 {
		goto aB
	}
	if -1 < r {
		goto aC
	}
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, eV, 16907759)
	a = m.M
	j = eU
g:
	if j == 0 {
		goto d
	}
	if 11 < uint32(ag) {
		goto aD
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(e0+bh))) = j
m:
	c6 = Q + a3 + r
	c7 = ag + 1
	if R != c7 {
		Q = c6
		ag = c7
		bh = bh + 4
		goto aA
	}
	aJ = c6
	aj = R
I:
	aK = az + aJ
	x = A - aJ
	if -1 < x {
		goto aE
	}
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, e9, 16907759)
	a = m.M
	k = e8
h:
	if k == 0 {
		goto d
	}
	if 11 < uint32(aj) {
		goto aF
	}
	fe = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(fe+aj<<2))) = k
n:
	dg = aj + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = dg
	al = b
	aM = e
o:
	Fn515(m, al+20)
	a = m.M
	y = al
	z = aM
	goto a
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aQ != 0 {
		goto aH
	}
	aR = 20198636
aI:
	du = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	t = Fn507(m, du)
	a = m.M
	if t == 0 {
		goto aJ
	}
	if t != 0 {
		goto aK
	}
	Fn4147(m, 16960771, 714)
	a = m.M
J:
	bw = -1
aL:
	ao = bw
K:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto L
	}
	Fn2144(m, t)
	a = m.M
L:
	if ao != -1 {
		aV = aR
		s = ao
		goto aM
	}
aJ:
	aU = 0
	dC = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*int32)(unsafe.Add(a, uint32(dC+88)))
	if bz == aU {
		bA = aU
		goto aN
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	bA = dD
aN:
	if bA != 0 {
		y = b
		z = aU
		goto a
	}
	bB = aR
aO:
	aV = bB
	s = -1
aM:
	bC = 2147483647
	if uint32(s) < uint32(bC) {
		goto aP
	}
	R = bC
aQ:
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aV != 20198636 {
		goto au
	}
	u = A
	S = s
	C = R
	goto ao
aH:
	if aP == 1 {
		bB = aQ
		goto aO
	}
	aR = aQ
	goto aI
aK:
	dv = *(*int32)(unsafe.Add(a, uint32(t+4)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv+87))))
	if dw&1 == 0 {
		dx = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, dx, 16951298)
		a = m.M
		goto J
	}
	am = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if !(15 < uint32(am)) {
		dy = *(*int32)(unsafe.Add(a, uint32(t+12)))
		ao = dy * (1 - am&3)
		goto K
	}
	bp = 3
	bq = int32(uint32(am) >> (uint(bp) % 32))
	br = am & bp
	bs = bq<<2 + t
	dz = *(*int32)(unsafe.Add(a, uint32(bs+8)))
	aS = dz
	aT = bs + 4
	bt = bq + -1
aR:
	if 3 < uint32(aS) {
		goto p
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aT)))
	an = dA | aS<<30
	bu = bt + -1
	if 0 < bu {
		aS = an
		aT = aT + -4
		bt = bu
		goto aR
	}
	if an < 0 {
		goto aS
	}
	ao = an * (1 - br)
	goto K
p:
	dB = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dB, 16803312)
	a = m.M
	goto J
aS:
	if uint32(br) < 2 {
		goto p
	}
	bv = -2147483648
	if an == bv {
		bw = bv
		goto aL
	}
	goto p
aP:
	R = s
	goto aQ
as:
	if S != 0 {
		goto aT
	}
	ax = 0
aU:
	if ax < u {
		goto aV
	}
	H = C
f:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = H
	y = b
	z = c
	goto a
ap:
	bE = S
	goto aq
ar:
	bF = 0
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	if aq == bF {
		goto aW
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4]))) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5]))) = dF + -1
	Fn2197(m, aq)
	a = m.M
	o = aq
aX:
	if T != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
aZ:
	bL = *(*int32)(unsafe.Add(a, _consts[3]))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+3836)))
	bN = bM + 4
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aW = o + -8
	*(*int32)(unsafe.Add(a, uint32(bO))) = aW
	bP = o + -4
	dH = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO | dH&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = T
	*(*int32)(unsafe.Add(a, uint32(o+8))) = T
	bQ = bL + 3824
	dI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dI + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = bM
	*(*int32)(unsafe.Add(a, uint32(bN))) = aW
	c = o
	goto E
M:
	c = bK
	goto E
aW:
	bG = Fn4220(m, 20187664)
	a = m.M
	if bG == 0 {
		bK = bF
		goto M
	}
	o = bG
	goto aX
aY:
	bH = Fn2363(m, T, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bH
	if bH != 0 {
		goto aZ
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto N
	}
	Fn2144(m, o)
	a = m.M
N:
	dG = Fn4137(m)
	a = m.M
	bK = dG
	goto M
aT:
	bR = l0 + 16
	bS = 0
	ar = bS
	D = bS
a0:
	if u <= ar {
		B = ar
		goto O
	}
	as = ar
a1:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bR+as))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ<<2)+uint32(_consts[6]))))
	if dK&8 == 0 {
		B = as
		goto O
	}
	bT = as + 1
	if u != bT {
		as = bT
		goto a1
	}
	H = D
	goto f
a2:
	ax = P
	goto aU
O:
	if B == u {
		H = D
		goto f
	}
	bU = B + 1
	if bU < u {
		goto a3
	}
	at = bU
a4:
	bV = at + -1
	if B == bV {
		P = at
		goto q
	}
	au = B
a5:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17+au))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(dL<<2)+uint32(_consts[6]))))
	if dM&8 != 0 {
		goto a6
	}
	bW = au + 1
	if bV == bW {
		P = at
		goto q
	}
	au = bW
	goto a5
q:
	if B != 0 {
		goto r
	}
	if P != u {
		goto r
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dN != 20154224 {
		goto r
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bX + 1
a7:
	dO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = l0
	H = D + 1
	goto f
a3:
	at = u
	goto a4
a6:
	P = au + 1
	goto q
r:
	av = bR + B
	v = P - B
	if -1 < v {
		goto a8
	}
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, dQ, 16907759)
	a = m.M
	f = dP
i:
	if f == 0 {
		goto b
	}
	if 11 < uint32(D) {
		goto a9
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dV+D<<2))) = f
s:
	b4 = D + 1
	if b4 != C {
		ar = P
		D = b4
		goto a0
	}
	goto a2
a8:
	if av == 0 {
		goto ba
	}
	if v == 1 {
		dR = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
		f = dR*24 + 20268852
		goto i
	}
ba:
	if v == 0 {
		f = 20268832
		goto i
	}
	if !(uint32(v) < 2147483631) {
		dS = 0
		dT = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, dT, 16928966)
		a = m.M
		f = dS
		goto i
	}
	E = Fn2372(m, v+17)
	a = m.M
	if E == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 20154224
	bY = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < bY {
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = bY + 1
bc:
	Fn2197(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(E+8))) = v
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(E+v+16))) = uint8(dU)
	U = E
bd:
	if av == 0 {
		aX = U
		goto t
	}
	if v == 0 {
		aX = U
		goto t
	}
	base.MemoryCopy(m, U+16, av, v)
	f = U
	goto i
t:
	f = aX
	goto i
bb:
	bZ = Fn4137(m)
	a = m.M
	if bZ != 0 {
		U = bZ
		goto bd
	}
	aX = 0
	goto t
a9:
	if f == 0 {
		goto P
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+84)))
	if dX&33554432 == 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b0 + 1
be:
	dY = *(*int32)(unsafe.Add(a, uint32(c+16)))
	b1 = c + 8
	aY = *(*int32)(unsafe.Add(a, uint32(b1)))
	if dY <= aY {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = aY + 1
	dZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dZ+aY<<2))) = f
	aZ = 0
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aZ == 0 {
		goto bg
	}
	if 1073741823 < aw {
		goto b
	}
	b2 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	if b2 != 0 {
		goto b
	}
	do = f
	goto F
P:
	Fn4147(m, 16960581, 569)
	a = m.M
	aZ = -1
	goto Q
bf:
	d0 = Fn1566(m, c, f)
	a = m.M
	aZ = d0
	goto Q
bg:
	if 1073741823 < aw {
		goto s
	}
	b3 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto s
	}
	Fn2144(m, f)
	a = m.M
	goto s
aV:
	F = ax + l0 + 16
	n = u - ax
bh:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1<<2)+uint32(_consts[6]))))
	if d2&8 == 0 {
		goto bi
	}
	b5 = n + -1
	if b5 != 0 {
		F = F + 1
		n = b5
		goto bh
	}
	H = C
	goto f
bi:
	if n == 0 {
		H = C
		goto f
	}
	if -1 < n {
		goto bj
	}
	d3 = 0
	d4 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, d4, 16907759)
	a = m.M
	g = d3
j:
	if g == 0 {
		goto b
	}
	if 11 < uint32(S) {
		goto bk
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(d9+C<<2))) = g
u:
	H = C + 1
	goto f
bj:
	if F == 0 {
		goto bl
	}
	if n == 1 {
		d5 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
		g = d5*24 + 20268852
		goto j
	}
bl:
	if n == 0 {
		g = 20268832
		goto j
	}
	if !(uint32(n) < 2147483631) {
		d6 = 0
		d7 = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, d7, 16928966)
		a = m.M
		g = d6
		goto j
	}
	G = Fn2372(m, n+17)
	a = m.M
	if G == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 20154224
	b6 = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < b6 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = b6 + 1
bn:
	Fn2197(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(G+8))) = n
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(G+n+16))) = uint8(d8)
	V = G
bo:
	if F == 0 {
		a0 = V
		goto v
	}
	if n == 0 {
		a0 = V
		goto v
	}
	base.MemoryCopy(m, V+16, F, n)
	g = V
	goto j
v:
	g = a0
	goto j
bm:
	b7 = Fn4137(m)
	a = m.M
	if b7 != 0 {
		V = b7
		goto bo
	}
	a0 = 0
	goto v
bk:
	if g == 0 {
		goto R
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+84)))
	if eb&33554432 == 0 {
		goto R
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b8 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b8 + 1
bp:
	ec = *(*int32)(unsafe.Add(a, uint32(c+16)))
	b9 = c + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ec <= a1 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = a1 + 1
	ed = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(ed+a1<<2))) = g
	a2 = 0
S:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if a2 == 0 {
		goto br
	}
	if 1073741823 < ay {
		goto b
	}
	ca = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca == 0 {
		do = g
		goto F
	}
	goto b
R:
	Fn4147(m, 16960581, 569)
	a = m.M
	a2 = -1
	goto S
bq:
	ee = Fn1566(m, c, g)
	a = m.M
	a2 = ee
	goto S
br:
	if 1073741823 < ay {
		goto u
	}
	cb = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cb
	if cb != 0 {
		goto u
	}
	Fn2144(m, g)
	a = m.M
	goto u
c:
	al = N
	aM = 0
	goto o
T:
	Fn2144(m, dn)
	a = m.M
	N = b
	goto c
e:
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		N = b
		goto c
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm != 0 {
		N = b
		goto c
	}
	dn = d
	goto T
U:
	Fn2144(m, dk)
	a = m.M
	goto e
aw:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ce = 11
	if uint32(s) < uint32(ce) {
		goto bs
	}
	cf = ce
bt:
	W = cf + 1
	if -1 < W {
		goto bu
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	d = 0
V:
	if d == 0 {
		N = b
		goto c
	}
	if A < 1 {
		cD = 0
		goto bv
	}
	cs = 0
	if s != 0 {
		goto bw
	}
	ab = 0
	ac = cs
w:
	if ab != 0 {
		ad = ab
		aD = ac
		goto W
	}
	cD = ac
bv:
	eB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if eB != 20154224 {
		ad = 0
		aD = cD
		goto W
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cE {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cE + 1
bx:
	eC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = l0
	be = 1
X:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = be
	al = b
	aM = d
	goto o
av:
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, eh, 16862115)
	a = m.M
	al = b
	aM = eg
	goto o
bs:
	cf = s
	goto bt
bu:
	cg = 0
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4])))
	if aB == cg {
		goto by
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4]))) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[5]))) = ek + -1
	Fn2197(m, aB)
	a = m.M
	p = aB
bz:
	if W != 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(p+12))) = 0
bB:
	cm = *(*int32)(unsafe.Add(a, _consts[3]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+3836)))
	co = cn + 4
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	a4 = p + -8
	*(*int32)(unsafe.Add(a, uint32(cp))) = a4
	cq = p + -4
	em = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cp | em&3
	*(*int32)(unsafe.Add(a, uint32(p+16))) = W
	*(*int32)(unsafe.Add(a, uint32(p+8))) = W
	cr = cm + 3824
	en = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = en + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cn
	*(*int32)(unsafe.Add(a, uint32(co))) = a4
	d = p
	goto V
Y:
	d = cl
	goto V
by:
	ch = Fn4220(m, 20187664)
	a = m.M
	if ch == 0 {
		cl = cg
		goto Y
	}
	p = ch
	goto bz
bA:
	ci = Fn2363(m, W, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+12))) = ci
	if ci != 0 {
		goto bB
	}
	cj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cj {
		goto Z
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		goto Z
	}
	Fn2144(m, p)
	a = m.M
Z:
	el = Fn4137(m)
	a = m.M
	cl = el
	goto Y
W:
	if A < aD {
		be = ad
		goto X
	}
	aE = az + aD
	w = A - aD
	if -1 < w {
		goto bC
	}
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, eE, 16907759)
	a = m.M
	i = eD
k:
	if i == 0 {
		goto e
	}
	if 11 < ad {
		goto bD
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(eJ+ad<<2))) = i
x:
	be = ad + 1
	goto X
bw:
	ct = 0
	X = ct
	a5 = R
	Y = cs
bE:
	Z = az + Y
	l = 0
bF:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(Z+l))))
	if eo != ei&255 {
		goto bG
	}
	if -1 < l {
		goto bH
	}
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, eq, 16907759)
	a = m.M
	h = ep
l:
	if h == 0 {
		goto e
	}
	if 11 < X {
		goto bI
	}
	ev = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(ev+X<<2))) = h
y:
	cA = 1
	a9 = X + cA
	ba = Y + l
	cB = ba + cA
	if A <= cB {
		goto bJ
	}
	if !(a5 < 2) {
		X = a9
		a5 = a5 + -1
		Y = cB
		goto bE
	}
	ab = a9
	ac = ba + 1
	goto w
bG:
	cC = l + 1
	if ct-A+Y+cC != 0 {
		l = cC
		goto bF
	}
	ab = X
	ac = Y
	goto w
bH:
	if Z == 0 {
		goto bK
	}
	if l == 1 {
		er = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
		h = er*24 + 20268852
		goto l
	}
bK:
	if l == 0 {
		h = 20268832
		goto l
	}
	if !(uint32(l) < 2147483631) {
		es = 0
		et = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, et, 16928966)
		a = m.M
		h = es
		goto l
	}
	I = Fn2372(m, l+17)
	a = m.M
	if I == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 20154224
	cu = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < cu {
		goto bM
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = cu + 1
bM:
	Fn2197(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(I+8))) = l
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(I+l+16))) = uint8(eu)
	aa = I
bN:
	if Z == 0 {
		a6 = aa
		goto z
	}
	if l == 0 {
		a6 = aa
		goto z
	}
	base.MemoryCopy(m, aa+16, Z, l)
	h = aa
	goto l
z:
	h = a6
	goto l
bL:
	cv = Fn4137(m)
	a = m.M
	if cv != 0 {
		aa = cv
		goto bN
	}
	a6 = 0
	goto z
bI:
	if h == 0 {
		goto aa
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+84)))
	if ex&33554432 == 0 {
		goto aa
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cw + 1
bO:
	ey = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cx = d + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if ey <= a7 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = a7 + 1
	ez = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(ez+a7<<2))) = h
	a8 = 0
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if a8 == 0 {
		goto bQ
	}
	if 1073741823 < aC {
		goto e
	}
	cy = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto e
	}
	dk = h
	goto U
aa:
	Fn4147(m, 16960581, 569)
	a = m.M
	a8 = -1
	goto ab
bP:
	eA = Fn1566(m, d, h)
	a = m.M
	a8 = eA
	goto ab
bQ:
	if 1073741823 < aC {
		goto y
	}
	cz = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	if cz != 0 {
		goto y
	}
	Fn2144(m, h)
	a = m.M
	goto y
bJ:
	ab = a9
	ac = ba + 1
	goto w
bC:
	if aE == 0 {
		goto bR
	}
	if w == 1 {
		eF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
		i = eF*24 + 20268852
		goto k
	}
bR:
	if w == 0 {
		i = 20268832
		goto k
	}
	if !(uint32(w) < 2147483631) {
		eG = 0
		eH = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, eH, 16928966)
		a = m.M
		i = eG
		goto k
	}
	J = Fn2372(m, w+17)
	a = m.M
	if J == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 20154224
	cF = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < cF {
		goto bT
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = cF + 1
bT:
	Fn2197(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(J+8))) = w
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(J+w+16))) = uint8(eI)
	ae = J
bU:
	if aE == 0 {
		bb = ae
		goto A
	}
	if w == 0 {
		bb = ae
		goto A
	}
	base.MemoryCopy(m, ae+16, aE, w)
	i = ae
	goto k
A:
	i = bb
	goto k
bS:
	cG = Fn4137(m)
	a = m.M
	if cG != 0 {
		ae = cG
		goto bU
	}
	bb = 0
	goto A
bD:
	if i == 0 {
		goto ac
	}
	eK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+84)))
	if eL&33554432 == 0 {
		goto ac
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cH + 1
bV:
	eM = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cI = d + 8
	bc = *(*int32)(unsafe.Add(a, uint32(cI)))
	if eM <= bc {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = bc + 1
	eN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(eN+bc<<2))) = i
	bd = 0
ad:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if bd == 0 {
		goto bX
	}
	if 1073741823 < aF {
		goto e
	}
	cJ = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ == 0 {
		dk = i
		goto U
	}
	goto e
ac:
	Fn4147(m, 16960581, 569)
	a = m.M
	bd = -1
	goto ad
bW:
	eO = Fn1566(m, d, i)
	a = m.M
	bd = eO
	goto ad
bX:
	if 1073741823 < aF {
		goto x
	}
	cK = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cK
	if cK != 0 {
		goto x
	}
	Fn2144(m, i)
	a = m.M
	goto x
ax:
	cM = s
	goto ay
az:
	cN = 0
	aG = *(*int32)(unsafe.Add(a, _consts[3]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[4])))
	if aH == cN {
		goto bY
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[4]))) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[5]))) = eQ + -1
	Fn2197(m, aH)
	a = m.M
	q = aH
bZ:
	if af != 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
b1:
	cT = *(*int32)(unsafe.Add(a, _consts[3]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+3836)))
	cV = cU + 4
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bf = q + -8
	*(*int32)(unsafe.Add(a, uint32(cW))) = bf
	cX = q + -4
	eS = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cW | eS&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = af
	*(*int32)(unsafe.Add(a, uint32(q+8))) = af
	cY = cT + 3824
	eT = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = eT + 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = cU
	*(*int32)(unsafe.Add(a, uint32(cV))) = bf
	e = q
	goto G
ae:
	e = cS
	goto G
bY:
	cO = Fn4220(m, 20187664)
	a = m.M
	if cO == 0 {
		cS = cN
		goto ae
	}
	q = cO
	goto bZ
b0:
	cP = Fn2363(m, af, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = cP
	if cP != 0 {
		goto b1
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cQ {
		goto af
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cR
	if cR != 0 {
		goto af
	}
	Fn2144(m, q)
	a = m.M
af:
	eR = Fn4137(m)
	a = m.M
	cS = eR
	goto ae
d:
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < di {
		N = b
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dj
	if dj != 0 {
		N = b
		goto c
	}
	dn = e
	goto T
ag:
	Fn2144(m, dh)
	a = m.M
	goto d
H:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e6 != 20154224 {
		aJ = c8
		aj = 0
		goto I
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c9 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c9 + 1
b2:
	e7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = l0
	dg = 1
	goto aG
aB:
	if ag != 0 {
		aJ = Q
		aj = ag
		goto I
	}
	c8 = Q
	goto H
aC:
	if ah == 0 {
		goto b3
	}
	if r == 1 {
		eW = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
		j = eW*24 + 20268852
		goto g
	}
b3:
	if r == 0 {
		j = 20268832
		goto g
	}
	if !(uint32(r) < 2147483631) {
		eX = 0
		eY = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, eY, 16928966)
		a = m.M
		j = eX
		goto g
	}
	K = Fn2372(m, r+17)
	a = m.M
	if K == 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(K+4))) = 20154224
	c0 = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < c0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = c0 + 1
b5:
	Fn2197(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(K+8))) = r
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(K+r+16))) = uint8(eZ)
	ai = K
b6:
	if ah == 0 {
		bi = ai
		goto B
	}
	if r == 0 {
		bi = ai
		goto B
	}
	base.MemoryCopy(m, ai+16, ah, r)
	j = ai
	goto g
B:
	j = bi
	goto g
b4:
	c1 = Fn4137(m)
	a = m.M
	if c1 != 0 {
		ai = c1
		goto b6
	}
	bi = 0
	goto B
aD:
	if j == 0 {
		goto ah
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+84)))
	if e2&33554432 == 0 {
		goto ah
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c2 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c2 + 1
b7:
	e3 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	c3 = e + 8
	bj = *(*int32)(unsafe.Add(a, uint32(c3)))
	if e3 <= bj {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = bj + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(e4+bj<<2))) = j
	bk = 0
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if bk == 0 {
		goto b9
	}
	if 1073741823 < aI {
		goto d
	}
	c4 = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c4
	if c4 != 0 {
		goto d
	}
	dh = j
	goto ag
ah:
	Fn4147(m, 16960581, 569)
	a = m.M
	bk = -1
	goto ai
b8:
	e5 = Fn1566(m, e, j)
	a = m.M
	bk = e5
	goto ai
b9:
	if 1073741823 < aI {
		goto m
	}
	c5 = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c5
	if c5 != 0 {
		goto m
	}
	Fn2144(m, j)
	a = m.M
	goto m
aE:
	if aK == 0 {
		goto ca
	}
	if x == 1 {
		fa = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
		k = fa*24 + 20268852
		goto h
	}
ca:
	if x == 0 {
		k = 20268832
		goto h
	}
	if !(uint32(x) < 2147483631) {
		fb = 0
		fc = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, fc, 16928966)
		a = m.M
		k = fb
		goto h
	}
	L = Fn2372(m, x+17)
	a = m.M
	if L == 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 20154224
	da = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < da {
		goto cc
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = da + 1
cc:
	Fn2197(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(L+8))) = x
	fd = 0
	*(*uint8)(unsafe.Add(a, uint32(L+x+16))) = uint8(fd)
	ak = L
cd:
	if aK == 0 {
		bl = ak
		goto C
	}
	if x == 0 {
		bl = ak
		goto C
	}
	base.MemoryCopy(m, ak+16, aK, x)
	k = ak
	goto h
C:
	k = bl
	goto h
cb:
	db = Fn4137(m)
	a = m.M
	if db != 0 {
		ak = db
		goto cd
	}
	bl = 0
	goto C
aF:
	if k == 0 {
		goto aj
	}
	ff = *(*int32)(unsafe.Add(a, uint32(e+4)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff+84)))
	if fg&33554432 == 0 {
		goto aj
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dc {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dc + 1
ce:
	fh = *(*int32)(unsafe.Add(a, uint32(e+16)))
	dd = e + 8
	bm = *(*int32)(unsafe.Add(a, uint32(dd)))
	if fh <= bm {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = bm + 1
	fi = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(fi+bm<<2))) = k
	bn = 0
ak:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if bn == 0 {
		goto cg
	}
	if 1073741823 < aL {
		goto d
	}
	de = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de == 0 {
		dh = k
		goto ag
	}
	goto d
aj:
	Fn4147(m, 16960581, 569)
	a = m.M
	bn = -1
	goto ak
cf:
	fj = Fn1566(m, e, k)
	a = m.M
	bn = fj
	goto ak
cg:
	if 1073741823 < aL {
		goto n
	}
	df = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = df
	if df != 0 {
		goto n
	}
	Fn2144(m, k)
	a = m.M
	goto n
at:
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		y = b
		z = 0
		goto a
	}
	Fn2144(m, c)
	a = m.M
	y = b
	z = 0
	goto a
}
func Fn1757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var df, A, aQ, dg, dh, di, dj, aR, h, dk, dl, B, Z, aS, aT, aU int32
	var c, dm, aa, dn, aV, C, do, aW, aX, aY, ab, aZ, a0, a1, a2, dp int32
	var a3, ac, n, a4, dq, dr, a5, ds, dt, a6, a7, du, dv, ad, a8, a9 int32
	var ba, bb, dw, ae, dx, r, bc, D, s, af, t, bd, i, dy, dz, dA int32
	var dB, E, F, dC, dD, be, u, dE, bf, ag, j, bg, bh, bi, bj, bk int32
	var bl, G, H, bm, bn, bo, bp, ah, bq, br, k, d, dF, dG, dH, dI int32
	var I, J, dJ, dK, bs, v, dL, bt, ai, g, bu, bv, aj, bw, bx, ak int32
	var al, by, bz, bA, bB, bC, bD, bE, am, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, an, ao, bO, w, b, ap, bP, aq, bQ, bR, ar, K, dM, bS int32
	var bT, bU, bV, l, as, bW, at, bX, bY, au, L, dN, bZ, b0, x, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, av, b9, aw, ca, cb, ax, N, dO, cc int32
	var cd, ce, cf, cg, O, dP, ch, ci, cj, ay, e, ck, P, o, az, cl int32
	var dQ, Q, cm, cn, aA, co, dR, R, cp, cq, dS, cr, aB, cs, aC, ct int32
	var cu, cv, cw, dT, cx, aD, p, cy, dU, dV, cz, dW, dX, cA, cB, cC int32
	var cD, dY, S, aE, dZ, d0, T, d1, cE, y, cF, d2, U, aF, d3, d4 int32
	var V, d5, cG, z, cH, d6, d7, f int32
	var aG, cI, cJ, aH, cK, W, cL, aI, cM, cN, aJ, cO, cP, aK, cQ, X float64
	var cR, Y, d8, d9, aL, cS, cT float64
	var aM, cU, ea, cV, eb, cW, cX, aN, cY, ec, cZ, c0, aO, c1, ed, c2 int64
	var ee, ef, c3, eg, eh, c4, ei, q, c5, c6, ej, c7, c8, ek, c9, da int64
	var aP, db, el, dc, dd, de int64
	_, _, _, _ = dA, dE, dH, dL
	df = m.G0
	A = df - 16
	m.G0 = A
	aQ = 20199428
	dg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg+87))))
	if dh&1 == 0 {
		f = aQ
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(di+87))))
	if dj&1 == 0 {
		f = aQ
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = int32(uint32(aR) >> 3)
	if h != 0 {
		goto y
	}
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, dl, 16875756)
	a = m.M
	f = dk
a:
	m.G0 = A + 16
	return f
y:
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = 3
	aS = 2
	aT = base.B2i32(B&Z == aS) ^ base.B2i32(aR&Z == aS)
	aU = 1
	c = int32(uint32(B) >> (uint(Z) % 32))
	switch c {
	case 0:
		goto d
	case 1:
		aa = aU
		goto f
	case 2:
		goto z
	default:
	}
	aa = 0
f:
	switch h + -1 {
	case 0:
		aV = aU
		goto g
	case 1:
		goto A
	default:
	}
B:
	ad = c - h
	if 71582787 < ad {
		goto b
	}
	if ad < -71582787 {
		goto d
	}
	a8 = 12
	a9 = l1 + a8
	ba = 2
	bb = -4
	dw = *(*int32)(unsafe.Add(a, uint32(a9+h<<(uint(ba)%32)+bb)))
	ae = l0 + a8
	dx = *(*int32)(unsafe.Add(a, uint32(ae+c<<(uint(ba)%32)+bb)))
	r = base.I32_clz(dw) + (ad*30 - base.I32_clz(dx))
	if 1024 < r {
		goto b
	}
	if r < -1075 {
		goto d
	}
	bc = -1021
	if bc < r {
		goto C
	}
	D = bc
D:
	s = D + -55
	if 55 < r {
		goto E
	}
	af = 55 - D
	t = base.I32_div_u_s(af, int32(30))
	bd = t + c
	i = bd + 1
	if i < 536870909 {
		goto F
	}
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dz, 16870112)
	a = m.M
	j = dy
h:
	if j != 0 {
		goto G
	}
	f = 0
	goto a
H:
	f = 0
	goto a
b:
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, d7, 16802620)
	a = m.M
	f = d6
	goto a
d:
	if aT != 0 {
		goto I
	}
	cT = float64(0)
J:
	d2 = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[11])))
	if aF == d2 {
		goto K
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[11]))) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12]))) = d4 + -1
	z = aF
i:
	Fn2197(m, z)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(z+8))) = cT
	cH = z
L:
	f = cH
	goto a
z:
	dm = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aa = base.B2i32(uint32(dm) < 8388608)
	goto f
j:
	if aT != 0 {
		goto M
	}
	cS = aL
N:
	dY = 0
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	aE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[11])))
	if aE == dY {
		goto O
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[11]))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12]))) = d0 + -1
	y = aE
k:
	Fn2197(m, y)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y+8))) = cS
	cF = y
P:
	f = cF
	goto a
g:
	if aa&aV != 1 {
		goto B
	}
	C = c + -1
	do = *(*int32)(unsafe.Add(a, uint32(l0+C<<2+12)))
	aG = base.F64_convert_i32_u(do)
	if uint32(B) < 16 {
		aI = aG
		goto l
	}
	aW = 0
	aX = base.B2i32(C != aW)
	aY = (c - aX) & 3
	if aY == aW {
		ac = C
		aH = aG
		goto Q
	}
	ab = c<<2 + l0 + 4
	aZ = aY
	a0 = C
	cI = aG
R:
	a1 = -1
	a2 = a0 + a1
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	cJ = base.F64_add(base.F64_mul(cI, float64(1.073741824e+09)), base.F64_convert_i32_u(dp))
	a3 = aZ + a1
	if a3 != 0 {
		ab = ab + -4
		aZ = a3
		a0 = a2
		cI = cJ
		goto R
	}
	ac = a2
	aH = cJ
Q:
	if 4294967292 < uint32(aX-c) {
		aI = aH
		goto l
	}
	n = ac<<2 + l0 + -4
	a4 = ac + 4
	cK = aH
S:
	W = float64(1.073741824e+09)
	dq = *(*int32)(unsafe.Add(a, uint32(n+12)))
	dr = *(*int32)(unsafe.Add(a, uint32(n+8)))
	a5 = 4
	ds = *(*int32)(unsafe.Add(a, uint32(n+a5)))
	dt = *(*int32)(unsafe.Add(a, uint32(n)))
	cL = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(cK, W), base.F64_convert_i32_u(dq)), W), base.F64_convert_i32_u(dr)), W), base.F64_convert_i32_u(ds)), W), base.F64_convert_i32_u(dt))
	a6 = a4 + -4
	if a5 < a6 {
		n = n + -16
		a4 = a6
		cK = cL
		goto S
	}
	aI = cL
l:
	a7 = l1 + 12
	du = *(*int32)(unsafe.Add(a, uint32(a7+h<<2+-4)))
	cM = base.F64_convert_i32_u(du)
	if h == 1 {
		cN = cM
		goto T
	}
	dv = *(*int32)(unsafe.Add(a, uint32(a7)))
	cN = base.F64_add(base.F64_mul(cM, float64(1.073741824e+09)), base.F64_convert_i32_u(dv))
T:
	aL = base.F64_div(aI, cN)
	goto j
A:
	dn = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aV = base.B2i32(uint32(dn) < 8388608)
	goto g
C:
	D = r
	goto D
c:
	ap = b + 8
	bP = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = int32(uint32(bP) >> 3)
	if aq == 0 {
		goto m
	}
	bQ = 3
	bR = aq << 2
	ar = aq<<(uint(bQ)%32) | bP&bQ
	K = 0
U:
	dM = *(*int32)(unsafe.Add(a, uint32(ap+bR+K)))
	if dM != 0 {
		goto V
	}
	bS = K + -4
	if bR+bS != 0 {
		ar = ar + -8
		K = bS
		goto U
	}
	bT = 1
W:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bT
m:
	if h != 1 {
		goto X
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bV = 3
	l = (1 - bU&bV) * int32(uint32(bU)>>(uint(bV)%32))
	if 0 < l {
		goto Y
	}
	as = b + 8
	bW = *(*int32)(unsafe.Add(a, uint32(as)))
	at = int32(uint32(bW) >> 3)
	if at == 0 {
		goto e
	}
	bX = 3
	bY = at << 2
	au = at<<(uint(bX)%32) | bW&bX
	L = 0
Z:
	dN = *(*int32)(unsafe.Add(a, uint32(as+bY+L)))
	if dN != 0 {
		goto aa
	}
	bZ = L + -4
	if bY+bZ != 0 {
		au = au + -8
		L = bZ
		goto Z
	}
	b0 = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(as))) = b0
e:
	ay = w
	e = b
n:
	ck = *(*int32)(unsafe.Add(a, uint32(e+8)))
	P = int32(uint32(ck) >> 3)
	o = P + -1
	az = e + 12
	cl = az + o<<2
	dQ = *(*int32)(unsafe.Add(a, uint32(cl)))
	Q = o*30 - base.I32_clz(dQ) + 32
	cm = -966 - D
	if cm < Q {
		goto ac
	}
	cn = cm
ad:
	aA = cn + -54
	co = int32(1) << (uint(aA) % 32)
	dR = *(*int32)(unsafe.Add(a, uint32(az)))
	R = dR | ay
	if co&R == 0 {
		cq = R
		goto ae
	}
	if int32(int64(int32(3)<<(uint(aA)%32))+int64(int32(-1)))&R != 0 {
		goto af
	}
	cp = 0
ag:
	cq = cp + R
ae:
	*(*int32)(unsafe.Add(a, uint32(az))) = cq & (int32(-2) << (uint(aA) % 32))
	dS = *(*int32)(unsafe.Add(a, uint32(cl)))
	aJ = base.F64_convert_i32_u(dS)
	if uint32(ck) < 16 {
		Y = aJ
		goto o
	}
	cr = 1
	if o < cr {
		goto ah
	}
	aB = cr
ai:
	cs = (P - aB) & 3
	if cs == 0 {
		aD = o
		aK = aJ
		goto aj
	}
	aC = P<<2 + e + 4
	ct = cs
	cu = o
	cO = aJ
ak:
	cv = -1
	cw = cu + cv
	dT = *(*int32)(unsafe.Add(a, uint32(aC)))
	cP = base.F64_add(base.F64_mul(cO, float64(1.073741824e+09)), base.F64_convert_i32_u(dT))
	cx = ct + cv
	if cx != 0 {
		aC = aC + -4
		ct = cx
		cu = cw
		cO = cP
		goto ak
	}
	aD = cw
	aK = cP
aj:
	if 4294967292 < uint32(aB-P) {
		Y = aK
		goto o
	}
	p = aD<<2 + e + -4
	cy = aD + 4
	cQ = aK
al:
	X = float64(1.073741824e+09)
	dU = *(*int32)(unsafe.Add(a, uint32(p+12)))
	dV = *(*int32)(unsafe.Add(a, uint32(p+8)))
	cz = 4
	dW = *(*int32)(unsafe.Add(a, uint32(p+cz)))
	dX = *(*int32)(unsafe.Add(a, uint32(p)))
	cR = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(cQ, X), base.F64_convert_i32_u(dU)), X), base.F64_convert_i32_u(dV)), X), base.F64_convert_i32_u(dW)), X), base.F64_convert_i32_u(dX))
	cA = cy + -4
	if cz < cA {
		p = p + -16
		cy = cA
		cQ = cR
		goto al
	}
	Y = cR
o:
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		goto p
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	cD = Q + s
	if cD < 1024 {
		goto am
	}
	if cD != 1024 {
		goto b
	}
	d8 = Fn12596(m, float64(1), Q)
	a = m.M
	if base.F64_eq(Y, d8) != 0 {
		goto b
	}
am:
	d9 = Fn12596(m, Y, s)
	a = m.M
	aL = d9
	goto j
E:
	k = base.I32_div_u_s(s, int32(30))
	d = c - k
	if d < 536870909 {
		goto an
	}
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, dG, 16870112)
	a = m.M
	g = dF
q:
	if g != 0 {
		goto ao
	}
	f = 0
	goto a
G:
	if uint32(af) < 30 {
		goto r
	}
	bg = 1
	if uint32(bg) < uint32(t) {
		goto ap
	}
	bh = bg
aq:
	bi = bh << 2
	if bi == 0 {
		goto r
	}
	base.MemoryFill(m, j+12, int32(0), bi)
r:
	bj = t << 2
	bk = j + 12
	aM = base.I64_extend_i32_u(af - t*30)
	if c != 1 {
		goto ar
	}
	bq = 0
	cY = 0
as:
	br = bq << 2
	ec = int64(*(*uint32)(unsafe.Add(a, uint32(ae+br))))
	cZ = ec<<(uint(aM)%64) | cY
	*(*int32)(unsafe.Add(a, uint32(bk+bj+br))) = base.I32_wrap_i64(cZ) & 1073741823
	c0 = int64(uint64(cZ) >> 30)
at:
	*(*uint32)(unsafe.Add(a, uint32(bk+bd<<2))) = uint32(c0)
	w = 0
	b = j
	goto c
F:
	dA = base.B2i32(1 < uint32(i))
	if 1 < uint32(i) {
		goto s
	}
	dB = 0
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13])))
	if F == dB {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[13]))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14]))) = dD + -1
	Fn2197(m, F)
	a = m.M
	ag = F
au:
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = i<<3 | base.B2i32(i == 0)
	j = ag
	goto h
s:
	if 1 < uint32(i) {
		goto av
	}
	be = 1
aw:
	u = Fn2372(m, be<<2+12)
	a = m.M
	if u == 0 {
		dE = Fn4137(m)
		a = m.M
		j = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20189268
	bf = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = bf + 1
ax:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = 1
	ag = u
	goto au
av:
	be = i
	goto aw
ap:
	bh = t
	goto aq
ar:
	bl = 16
	G = l0 + bl
	H = bj + j + bl
	bm = 0
	cU = 0
ay:
	bn = -4
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(G+bn))))
	cV = ea<<(uint(aM)%64) | cU
	bo = 1073741823
	*(*int32)(unsafe.Add(a, uint32(H+bn))) = base.I32_wrap_i64(cV) & bo
	eb = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	cW = 30
	cX = eb<<(uint(aM)%64) | int64(uint64(cV)>>(uint(cW)%64))
	*(*int32)(unsafe.Add(a, uint32(H))) = base.I32_wrap_i64(cX) & bo
	aN = int64(uint64(cX) >> (uint(cW) % 64))
	bp = 8
	ah = bm + 2
	if c&536870910 != ah {
		G = G + bp
		H = H + bp
		bm = ah
		cU = aN
		goto ay
	}
	if B&8 == 0 {
		c0 = aN
		goto at
	}
	bq = ah
	cY = aN
	goto as
ao:
	if d < 1 {
		goto t
	}
	bu = -1
	bv = s - k*30
	aj = int32(int64(bu<<(uint(bv)%32)) ^ int64(bu))
	aO = base.I64_extend_i32_u(bv)
	if c == k+1 {
		bJ = d
		bK = 0
		goto az
	}
	bw = 2
	bx = c << (uint(bw) % 32)
	ak = l0
	al = g - k<<(uint(bw)%32)
	by = d
	bz = 0
	bA = d & 2147483646
aA:
	bB = al + bx
	bC = 8
	c1 = 30
	bD = ak + bx
	ed = int64(*(*uint32)(unsafe.Add(a, uint32(bD+bC))))
	c2 = base.I64_extend_i32_u(bz)<<(uint(c1)%64) | ed
	ee = int64(uint64(c2) >> (uint(aO) % 64))
	*(*uint32)(unsafe.Add(a, uint32(bB+bC))) = uint32(ee)
	bE = 4
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(bD+bE))))
	c3 = base.I64_extend_i32_u(base.I32_wrap_i64(c2)&aj)<<(uint(c1)%64) | ef
	eg = int64(uint64(c3) >> (uint(aO) % 64))
	*(*uint32)(unsafe.Add(a, uint32(bB+bE))) = uint32(eg)
	am = base.I32_wrap_i64(c3) & aj
	bF = -8
	bG = -2
	bH = by + bG
	bI = bA + bG
	if bI != 0 {
		ak = ak + bF
		al = al + bF
		by = bH
		bz = am
		bA = bI
		goto aA
	}
	if d&1 == 0 {
		bN = am
		goto aB
	}
	bJ = bH
	bK = am
az:
	bL = 2
	bM = bJ<<(uint(bL)%32) + -4
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(ae+k<<(uint(bL)%32)+bM))))
	c4 = base.I64_extend_i32_u(bK)<<30 | eh
	ei = int64(uint64(c4) >> (uint(aO) % 64))
	*(*uint32)(unsafe.Add(a, uint32(g+12+bM))) = uint32(ei)
	bN = base.I32_wrap_i64(c4) & aj
aB:
	if bN == 0 {
		goto t
	}
	w = 1
	b = g
	goto c
an:
	dH = base.B2i32(1 < uint32(d))
	if 1 < uint32(d) {
		goto u
	}
	dI = 0
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[13])))
	if J == dI {
		goto u
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[13]))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14]))) = dK + -1
	Fn2197(m, J)
	a = m.M
	ai = J
aC:
	*(*int32)(unsafe.Add(a, uint32(ai+8))) = d<<3 | base.B2i32(d == 0)
	g = ai
	goto q
u:
	if 1 < uint32(d) {
		goto aD
	}
	bs = 1
aE:
	v = Fn2372(m, bs<<2+12)
	a = m.M
	if v == 0 {
		dL = Fn4137(m)
		a = m.M
		g = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 20189268
	bt = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = bt + 1
aF:
	Fn2197(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+8))) = 1
	ai = v
	goto aC
aD:
	bs = d
	goto aE
t:
	if !(30 <= uint32(s)) {
		w = 0
		b = g
		goto c
	}
	an = k<<2 + l0 + 8
	ao = k
aG:
	bO = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(ao) < 2 {
		goto aH
	}
	if bO == 0 {
		an = an + -4
		ao = ao + -1
		goto aG
	}
aH:
	w = base.B2i32(bO != 0)
	b = g
	goto c
V:
	if K == 0 {
		goto m
	}
	bT = ar
	goto W
X:
	ce = Fn1707(m, b, l1, A+12)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cg
	if cg != 0 {
		goto v
	}
	Fn2144(m, b)
	a = m.M
v:
	if ce == 0 {
		goto H
	}
	O = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(O+8)))
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ch {
		goto w
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ci
	if ci != 0 {
		goto w
	}
	Fn2144(m, O)
	a = m.M
w:
	if dP&3 == 1 {
		goto aI
	}
	cj = 1
aJ:
	ay = cj
	e = ce
	goto n
Y:
	q = int64(*(*uint32)(unsafe.Add(a, uint32(a9))))
	if l == 1 {
		b7 = l
		db = 0
		goto aK
	}
	x = l<<2 + b + 8
	b1 = l & 2147483646
	b2 = l
	c5 = 0
aL:
	c6 = 30
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	c7 = c5<<(uint(c6)%64) | ej
	c8 = base.I64_div_u_s(c7, q)
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(c8)
	b3 = x + -4
	ek = int64(*(*uint32)(unsafe.Add(a, uint32(b3))))
	c9 = (c7-c8*q)<<(uint(c6)%64) | ek
	da = base.I64_div_u_s(c9, q)
	*(*uint32)(unsafe.Add(a, uint32(b3))) = uint32(da)
	aP = c9 - da*q
	b4 = -2
	b5 = b2 + b4
	b6 = b1 + b4
	if b6 != 0 {
		x = x + -8
		b1 = b6
		b2 = b5
		c5 = aP
		goto aL
	}
	if l&1 == 0 {
		de = aP
		goto aM
	}
	b7 = b5
	db = aP
aK:
	b8 = b + 12 + b7<<2 + -4
	el = int64(*(*uint32)(unsafe.Add(a, uint32(b8))))
	dc = db<<30 | el
	dd = base.I64_div_u_s(dc, q)
	*(*uint32)(unsafe.Add(a, uint32(b8))) = uint32(dd)
	de = dc - dd*q
aM:
	av = b + 8
	b9 = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = int32(uint32(b9) >> 3)
	if aw == 0 {
		goto x
	}
	ca = 3
	cb = aw << 2
	ax = aw<<(uint(ca)%32) | b9&ca
	N = 0
aN:
	dO = *(*int32)(unsafe.Add(a, uint32(av+cb+N)))
	if dO != 0 {
		goto aO
	}
	cc = N + -4
	if cb+cc != 0 {
		ax = ax + -8
		N = cc
		goto aN
	}
	cd = 1
aP:
	*(*int32)(unsafe.Add(a, uint32(av))) = cd
x:
	if de != 0 {
		ay = 1
		e = b
		goto n
	}
	goto e
aa:
	if L == 0 {
		goto e
	}
	b0 = au
	goto ab
aO:
	if N == 0 {
		goto x
	}
	cd = ax
	goto aP
aI:
	cj = w
	goto aJ
ac:
	cn = Q
	goto ad
af:
	cp = co
	goto ag
ah:
	aB = o
	goto ai
M:
	cS = base.F64_neg(aL)
	goto N
O:
	T = Fn2372(m, 16)
	a = m.M
	if T == 0 {
		d1 = Fn4137(m)
		a = m.M
		cF = d1
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T+4))) = 20182860
	cE = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < cE {
		y = T
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = cE + 1
	y = T
	goto k
I:
	cT = math.Float64frombits(uint64(0x8000000000000000))
	goto J
K:
	V = Fn2372(m, 16)
	a = m.M
	if V == 0 {
		d5 = Fn4137(m)
		a = m.M
		cH = d5
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(V+4))) = 20182860
	cG = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < cG {
		z = V
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = cG + 1
	z = V
	goto i
}
func Fn2314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bS, b, bT, W, bU, bV, bW, aJ, bX, bY, bZ, b0, aK, aL, X, aM int32
	var aN, b1, Y, aO, aP, aQ, aR, aS, q, k, r, c, e, b2, b3, aT int32
	var b4, Z, aU, aa, b5, aV, aW, ab, b6, b7, b8, b9, aX, ca, cb, cc int32
	var aY, cd, ce, f, l, aZ, a0, ac, a1, a2, a3, ad, a4, cf, a5, a6 int32
	var a7, n, a8, cg, ae, a9, ch, ba, ci, af, bb, cj, ck, bc, ag, i int32
	var cl, h, cm, w, ah, ai, bd, s, be, cn, d, co, cp, x, bf, aj int32
	var bg, ak, cq, y, o, al, bh, bi, z, am, t, an, ao, cr, cs, ct int32
	var cu, bj, cv, cw, cx, cy, ap, aq, cz, A, B, bk, bl, ar, cA, bm int32
	var as, cB, bn, u, p, bo, at, bp, bq, br, cC, bs, cD, bt, j, cE int32
	var bu, bv, bw, au, v, bx, g, by, av, bz, bA, bB, bC, C, bD, bE int32
	var aw, cF, D int32
	var bF, cG, cH, bG, cI, bH, cJ, cK, bI, ax, cL, E, F, bJ, cM, cN int64
	var cO, ay, cP, cQ, cR, az, cS, G, H, bK, cT, cU, aA, cV, cW, cX int64
	var aB, cY, I, J, bL, cZ, aC, c0, bM, c1, c2, c3, c4, c5, c6, aD int64
	var c7, K, L, bN, c8, aE, c9, N, O, bO, da, aF, db, P, Q, bP int64
	var dc, aG, dd, R, S, bQ, T, de, aH, df, U, V, bR, dg, dh, aI int64
	var di, dj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = b4, b5, b6, b7, b8, cp, cr, cs, ct, cu, cv, cw, cx, cy
	bS = m.G0
	b = bS - 112
	m.G0 = b
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if bT != 0 {
		goto p
	}
	W = 8192
q:
	bU = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(bU) < 2 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l3+436)))
	bW = *(*int32)(unsafe.Add(a, _consts[19]))
	if bW != 0 {
		goto s
	}
	Fn2216(m, 20205624)
	a = m.M
s:
	aJ = 0
	bX = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(bV) < uint32(bX) {
		aK = aJ
		aL = aJ
		goto t
	}
r:
	bY = *(*int32)(unsafe.Add(a, _consts[21]))
	if bY != 0 {
		goto u
	}
	Fn2216(m, 20205404)
	a = m.M
u:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[22]))
	aK = 1
	aL = base.B2i32(b0 != bZ)
t:
	X = W + 32767
	aM = 0
	if l1 != 0 {
		goto v
	}
	if l0 != 0 {
		goto w
	}
	aN = 128
x:
	aR = 4194304
	aS = aM
	q = X
	k = aN
y:
	r = k << 15
	c = Fn2244(m, r, aR, aS, base.B2i32(l0 != aM)|aL, aK, l2, b+68)
	a = m.M
	if c != 0 {
		goto z
	}
	D = 0
c:
	m.G0 = b + 112
	return D
p:
	W = 65536
	goto q
v:
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if b1 != 0 {
		goto A
	}
	Y = 40959
B:
	aO = (W + 4186112) & 4194304
	aP = aO - X&98304 + l0
	if aP != 0 {
		goto C
	}
	aQ = 128
D:
	aR = l1
	aS = aO
	q = Y
	k = aQ
	goto y
w:
	aN = int32(uint32(X|32767+l0) >> 15)
	goto x
A:
	Y = 98303
	goto B
C:
	aQ = int32(uint32(Y|32767+aP) >> 15)
	goto D
z:
	e = int32(uint32(q) >> 15)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if b2 != 1 {
		goto E
	}
	bF = -1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b9
	cN = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(c))) = cO
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	ca = aX ^ 1
	*(*uint8)(unsafe.Add(a, uint32(c+20))) = uint8(ca)
	if aX != 0 {
		aY = 0
		goto F
	}
	cb = *(*int32)(unsafe.Add(a, _consts[23]))
	if cb != 0 {
		goto G
	}
	Fn2216(m, 20205644)
	a = m.M
G:
	cc = *(*int32)(unsafe.Add(a, _consts[24]))
	aY = base.B2i32(-1 < cc)
F:
	cd = *(*int32)(unsafe.Add(a, uint32(l3+452)))
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(c+40))) = ay
	cP = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c+64))) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c+56))) = cQ
	*(*int64)(unsafe.Add(a, uint32(c+48))) = ay
	*(*int32)(unsafe.Add(a, uint32(c+24))) = r
	*(*uint8)(unsafe.Add(a, uint32(c+21))) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(c+32))) = ay
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+82)))
	*(*uint8)(unsafe.Add(a, uint32(c+78))) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cd
	f = *(*int32)(unsafe.Add(a, uint32(l3+456)))
	l = f + 352
	aZ = base.B2i32(20199488 <= uint32(l)) & base.B2i32(uint32(l) < 20203648)
	if r < 0 {
		goto H
	}
	if aZ == 0 {
		goto I
	}
	a0 = f + 368
	cR = *(*int64)(unsafe.Add(a, uint32(a0)))
	az = cR + 1
	*(*int64)(unsafe.Add(a, uint32(a0))) = az
	ac = f + 360
	cS = *(*int64)(unsafe.Add(a, uint32(ac)))
	G = cS
J:
	if az <= G {
		goto K
	}
	H = *(*int64)(unsafe.Add(a, uint32(ac)))
	if H == G {
		goto L
	}
	bK = H
M:
	*(*int64)(unsafe.Add(a, uint32(ac))) = bK
	if H != G {
		G = H
		goto J
	}
K:
	cT = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cT + 1
	n = 1
b:
	a8 = l3 + 432
	cg = *(*int32)(unsafe.Add(a, uint32(a8)))
	ae = cg + n
	*(*int32)(unsafe.Add(a, uint32(a8))) = ae
	a9 = l3 + 436
	ch = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(ae) <= uint32(ch) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ae
N:
	ba = l3 + 440
	ci = *(*int32)(unsafe.Add(a, uint32(ba)))
	af = ci + r
	*(*int32)(unsafe.Add(a, uint32(ba))) = af
	bb = l3 + 444
	cj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(af) <= uint32(cj) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = af
O:
	ck = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ck == 6 {
		goto e
	}
	if c == -1 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, _consts[25]))
	if bc != 0 {
		ap = bc
		goto f
	}
	ag = 3988
	i = b + 88
	cl = m.G0
	h = cl - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(i))) = bM
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if cm != 0 {
		goto P
	}
	w = 4096
Q:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(ah)
	if uint32(ag) < uint32(w^-1) {
		goto R
	}
	ai = ag
S:
	bd = 0
	s = Fn2241(m, ai, bd, 1, bd, h+15, h+14)
	a = m.M
	if s != 0 {
		goto T
	}
	d = 0
g:
	m.G0 = h + 16
	if d == 0 {
		goto e
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d))) = c2
	co = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = co
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c3
	cp = 0
	x = *(*int32)(unsafe.Add(a, _consts[25]))
	if x != 0 {
		goto U
	}
	bf = d
V:
	*(*int32)(unsafe.Add(a, _consts[25])) = bf
	if x != 0 {
		goto W
	}
	ap = d
f:
	aq = ap + int32(uint32(c)>>25)&124 + 20
	cz = *(*int32)(unsafe.Add(a, uint32(aq)))
	A = cz
X:
	B = *(*int32)(unsafe.Add(a, uint32(aq)))
	if B == A {
		goto Y
	}
	bk = B
Z:
	*(*int32)(unsafe.Add(a, uint32(aq))) = bk
	if B != A {
		A = B
		goto X
	}
e:
	bl = 128
	if uint32(k) < uint32(bl) {
		goto aa
	}
	ar = bl
ab:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	if cA != 0 {
		goto h
	}
	bm = ar*60 + 112
	if bm == 0 {
		goto h
	}
	base.MemoryFill(m, c+72, int32(0), bm)
h:
	*(*int32)(unsafe.Add(a, uint32(c+120))) = 20203648
	*(*int32)(unsafe.Add(a, uint32(c+108))) = e
	*(*int32)(unsafe.Add(a, uint32(c+104))) = k
	*(*int32)(unsafe.Add(a, uint32(c+116))) = ar
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c+112))) = base.B2i32(l0 != as)
	cB = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(c+92))) = cB ^ c
	bn = q & 98304
	if bn == as {
		goto i
	}
	T = base.I64_extend_i32_u(bn)
	u = *(*int32)(unsafe.Add(a, uint32(l3+456)))
	p = u + 96
	if uint32(p) < 20199488 {
		goto j
	}
	if 20203648 <= uint32(p) {
		goto j
	}
	bo = u + 112
	de = *(*int64)(unsafe.Add(a, uint32(bo)))
	aH = de + T
	*(*int64)(unsafe.Add(a, uint32(bo))) = aH
	at = u + 104
	df = *(*int64)(unsafe.Add(a, uint32(at)))
	U = df
ac:
	if aH <= U {
		goto ad
	}
	V = *(*int64)(unsafe.Add(a, uint32(at)))
	if V == U {
		goto ae
	}
	bR = V
af:
	*(*int64)(unsafe.Add(a, uint32(at))) = bR
	if V != U {
		U = V
		goto ac
	}
ad:
	dg = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = dg + T
i:
	br = 0
	cC = Fn2315(m, c, br, e)
	a = m.M
	if cC == br {
		D = as
		goto c
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(c+88))) = bs
	cD = *(*int32)(unsafe.Add(a, uint32(c+112)))
	if cD != 0 {
		goto ag
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+116)))
	j = bt - e
	cE = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if cE == 0 {
		v = bs
		goto ah
	}
	if uint32(j) < 2 {
		au = j
		goto k
	}
	bu = j + -1
	bv = base.I32_clz(bu)
	bw = bv ^ 31
	if uint32(bw) < 3 {
		au = j
		goto k
	}
	au = int32(uint32(bu)>>(uint(29-bv)%32)) | -4 + bw<<2
k:
	v = l3 + au*12
ah:
	bx = c + 124
	g = bx + e*60
	by = 1
	if uint32(by) < uint32(j) {
		goto ai
	}
	av = by
aj:
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 0
	if uint32(j) < 2 {
		goto ak
	}
	bz = 60
	bA = bx + bt*bz
	bB = av*bz + -60
	bC = bB + g
	if uint32(bA) < uint32(bC) {
		goto al
	}
	C = bC
am:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	*(*int32)(unsafe.Add(a, uint32(C+32))) = bD
	*(*int32)(unsafe.Add(a, uint32(C+4))) = bB
ak:
	if v == 0 {
		goto l
	}
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(g+52))) = bE
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(g+48))) = aw
	if aw == bE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aw+52))) = g
l:
	*(*int32)(unsafe.Add(a, uint32(g+32))) = 0
ao:
	D = c
	goto c
E:
	if l0 != 0 {
		b3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
		cG = *(*int64)(unsafe.Add(a, uint32(b)+76))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = cG
		cH = *(*int64)(unsafe.Add(a, uint32(b)+68))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = cH
		aT = 0
		Fn2256(m, c, r, aT, b+24)
		a = m.M
		D = aT
		goto c
	}
	if e == 0 {
		goto ap
	}
	if e != 128 {
		goto aq
	}
	bG = -1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bG
	aa = 4194304
ar:
	b5 = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, _consts[27])) = cJ + 1
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if aV != 0 {
		goto as
	}
	aW = 4095
at:
	if aV != 0 {
		goto au
	}
	ab = -4096
av:
	if (aW+(c+aa))&ab-ab&c < 1 {
		goto d
	}
	b6 = 0
	cK = *(*int64)(unsafe.Add(a, _consts[28]))
	bI = base.I64_extend_i32_u(aa)
	ax = cK + bI
	*(*int64)(unsafe.Add(a, _consts[28])) = ax
	cL = *(*int64)(unsafe.Add(a, _consts[29]))
	E = cL
aw:
	if ax <= E {
		goto ax
	}
	b7 = 0
	F = *(*int64)(unsafe.Add(a, _consts[29]))
	if F == E {
		goto ay
	}
	bJ = F
az:
	*(*int64)(unsafe.Add(a, _consts[29])) = bJ
	if F != E {
		E = F
		goto aw
	}
ax:
	b8 = 0
	cM = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, _consts[30])) = cM + bI
	goto d
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	Z = -1
	if 1048575 < uint32(q) {
		goto aA
	}
	aU = int32(int64(Z<<(uint(e)%32)) ^ int64(Z))
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	aa = q & 98304
	goto ar
ap:
	b4 = 0
	cI = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, _consts[27])) = cI + 1
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	goto d
aA:
	aU = Z
	goto aB
as:
	aW = 65535
	goto at
au:
	ab = -65536
	goto av
ay:
	bJ = ax
	goto az
H:
	if aZ == 0 {
		goto aC
	}
	a3 = f + 368
	cX = *(*int64)(unsafe.Add(a, uint32(a3)))
	aB = cX + -1
	*(*int64)(unsafe.Add(a, uint32(a3))) = aB
	ad = f + 360
	cY = *(*int64)(unsafe.Add(a, uint32(ad)))
	I = cY
aD:
	a4 = -1
	if aB <= I {
		n = a4
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(ad)))
	cf = base.B2i32(J == I)
	if J == I {
		goto aE
	}
	bL = J
aF:
	*(*int64)(unsafe.Add(a, uint32(ad))) = bL
	if cf == 0 {
		I = J
		goto aD
	}
	n = a4
	goto b
I:
	a1 = f + 368
	cU = *(*int64)(unsafe.Add(a, uint32(a1)))
	aA = cU + 1
	*(*int64)(unsafe.Add(a, uint32(a1))) = aA
	a2 = f + 360
	cV = *(*int64)(unsafe.Add(a, uint32(a2)))
	if aA <= cV {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(a2))) = aA
aG:
	cW = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cW + 1
	n = 1
	goto b
L:
	bK = az
	goto M
aC:
	a5 = f + 368
	cZ = *(*int64)(unsafe.Add(a, uint32(a5)))
	aC = cZ + -1
	*(*int64)(unsafe.Add(a, uint32(a5))) = aC
	a6 = -1
	a7 = f + 360
	c0 = *(*int64)(unsafe.Add(a, uint32(a7)))
	if aC <= c0 {
		n = a6
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(a7))) = aC
	n = a6
	goto b
aE:
	bL = aB
	goto aF
P:
	w = 65536
	goto Q
T:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	be = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(be)<<48 | c1<<32 | 1099511627776
	if be != 0 {
		d = s
		goto g
	}
	base.MemoryFill(m, s, int32(0), ag)
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(b+102))) = uint8(cn)
	d = s
	goto g
R:
	ai = (w + 3987) & (ah - w)
	goto S
U:
	bf = x
	goto V
W:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b))) = c5
	bg = 3988
	if 2 < uint32(aj+-3) {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak != 0 {
		o = ak
		goto m
	}
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if cq != 0 {
		goto aH
	}
	y = 4096
aI:
	if uint32(bg) < uint32(y^-1) {
		goto aJ
	}
	o = bg
m:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al != d {
		goto aK
	}
	z = d
	am = o
	t = o
aL:
	if aj != 4 {
		goto aM
	}
	if z == 0 {
		goto a
	}
	if uint32(t) < 1073741824 {
		goto a
	}
	an = z
	ao = t
aN:
	if an == 0 {
		goto n
	}
	cr = 0
	c6 = *(*int64)(unsafe.Add(a, _consts[28]))
	aD = c6 + -1073741824
	*(*int64)(unsafe.Add(a, _consts[28])) = aD
	c7 = *(*int64)(unsafe.Add(a, _consts[29]))
	K = c7
aO:
	if aD <= K {
		goto aP
	}
	cs = 0
	L = *(*int64)(unsafe.Add(a, _consts[29]))
	if L == K {
		goto aQ
	}
	bN = L
aR:
	*(*int64)(unsafe.Add(a, _consts[29])) = bN
	if L != K {
		K = L
		goto aO
	}
aP:
	ct = 0
	c8 = *(*int64)(unsafe.Add(a, _consts[31]))
	aE = c8 + -1073741824
	*(*int64)(unsafe.Add(a, _consts[31])) = aE
	c9 = *(*int64)(unsafe.Add(a, _consts[32]))
	N = c9
aS:
	if aE <= N {
		goto n
	}
	cu = 0
	O = *(*int64)(unsafe.Add(a, _consts[32]))
	if O == N {
		goto aT
	}
	bO = O
aU:
	*(*int64)(unsafe.Add(a, _consts[32])) = bO
	if O != N {
		N = O
		goto aS
	}
n:
	bj = 1073741824
	if ao < bj {
		an = an + bj
		ao = ao + -1073741824
		goto aN
	}
a:
	ap = x
	goto f
aH:
	y = 65536
	goto aI
aJ:
	o = (y + 3987) & (0 - y)
	goto m
aK:
	bh = d - al
	if ak != 0 {
		goto aV
	}
	bi = bh
aW:
	z = al
	am = o - bh
	t = bi + o
	goto aL
aV:
	bi = 0
	goto aW
aM:
	if z == 0 {
		goto a
	}
	if am == 0 {
		goto o
	}
	cv = 0
	da = *(*int64)(unsafe.Add(a, _consts[28]))
	aF = da - base.I64_extend_i32_u(am)
	*(*int64)(unsafe.Add(a, _consts[28])) = aF
	db = *(*int64)(unsafe.Add(a, _consts[29]))
	P = db
aX:
	if aF <= P {
		goto o
	}
	cw = 0
	Q = *(*int64)(unsafe.Add(a, _consts[29]))
	if Q == P {
		goto aY
	}
	bP = Q
aZ:
	*(*int64)(unsafe.Add(a, _consts[29])) = bP
	if Q != P {
		P = Q
		goto aX
	}
o:
	if t == 0 {
		goto a
	}
	cx = 0
	dc = *(*int64)(unsafe.Add(a, _consts[31]))
	aG = dc - base.I64_extend_i32_u(t)
	*(*int64)(unsafe.Add(a, _consts[31])) = aG
	dd = *(*int64)(unsafe.Add(a, _consts[32]))
	R = dd
a0:
	if aG <= R {
		goto a
	}
	cy = 0
	S = *(*int64)(unsafe.Add(a, _consts[32]))
	if S == R {
		goto a1
	}
	bQ = S
a2:
	*(*int64)(unsafe.Add(a, _consts[32])) = bQ
	if S != R {
		R = S
		goto a0
	}
	goto a
aQ:
	bN = aD
	goto aR
aT:
	bO = aE
	goto aU
aY:
	bP = aF
	goto aZ
a1:
	bQ = aG
	goto a2
Y:
	bk = int32(int64(A) | int64(int32(1)<<(uint(int32(uint32(c)>>22))%32)))
	goto Z
aa:
	ar = k
	goto ab
j:
	bp = u + 112
	dh = *(*int64)(unsafe.Add(a, uint32(bp)))
	aI = dh + T
	*(*int64)(unsafe.Add(a, uint32(bp))) = aI
	bq = u + 104
	di = *(*int64)(unsafe.Add(a, uint32(bq)))
	if aI <= di {
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(bq))) = aI
a3:
	dj = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = dj + T
	goto i
ae:
	bR = aH
	goto af
ag:
	cF = Fn2315(m, c, e, k-e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4))) = cF
	goto ao
ai:
	av = j
	goto aj
al:
	C = bA
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(v+4))) = g
	goto l
}
func Fn3165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dk, bc, Q, dl, dm, dn, do, dp, v, bd, dq, am, F, an, be, R int32
	var S, dr, ds, bf, w, bg, bh, bi, bj, ao, bk, dt, bl, du, c, bm int32
	var q, ap, aq, ar, x, bn, dv, dw, bo, bp, dx, bq, as, T, dy, br int32
	var U, bs, bt, bu, at, bv, dz, dA, dB, bw, dC, bx, au, dD, dE, av int32
	var by, n, bz, bA, bB, bC, dF, dG, dH, r, dI, bD, bE, dJ, dK, k int32
	var bF, bG, dL, bH, l, dM, dN, bI, dO, bJ, aw, dP, dQ, ax, bK, bL int32
	var ay, bM, bN, bO, dR, az, G, aA, bP, V, W, dS, dT, bQ, y, bR int32
	var bS, bT, bU, aB, bV, dU, bW, dV, d, bX, z, bY, K, aC, s, dW int32
	var dX, bZ, b0, dY, b1, aD, X, dZ, b2, Y, b3, b4, aE, b5, d0, d1 int32
	var d2, b6, d3, b7, aF, d4, d5, aG, o, d6, d7, b8, d8, b9, aH, d9 int32
	var ea, aI, ca, cb, aJ, cc, cd, ce, eb, aK, H, aL, cf, Z, aa, ec int32
	var ed, cg, A, ch, ci, cj, ck, aM, cl, ee, cm, ef, e, cn, B, co int32
	var L, aN, t, eg, eh, cp, cq, ei, cr, aO, ab, cs, ej, ct, ac, cu int32
	var cv, aP, cw, ek, el, em, cx, en, cy, aQ, eo, ep, aR, p, eq, er int32
	var cz, es, cA, aS, et, eu, aT, cB, cC, aU, cD, cE, cF, ev, ad, I int32
	var aV, cG, ae, af, ew, ex, cH, C, cI, cJ, cK, cL, aW, cM, ey, cN int32
	var ez, f, cO, u, aX, aY, aZ, D, cP, eA, eB, cQ, cR, eC, cS, a0 int32
	var ag, eD, cT, ah, cU, cV, cW, ai, cX, eE, eF, eG, cY, eH, cZ, a1 int32
	var eI, eJ, a2, a3, i, c0, c1, c2, a4, N, c3, O, c4, eK, a5, eL int32
	var E, c5, a6, c6, c7, c8, a7, P, aj, ak, al, J, eM, eN, eO, g int32
	var eP, c9, da, eQ, eR, a8, eS, eT, eU, eV, h, db, dc, eW, dd, j int32
	var eX, eY, de, eZ, df, a9, e0, e1, ba, dg, dh, bb, di, dj, b int32
	_ = dp
	dk = m.G0
	bc = 16
	Q = dk - bc
	m.G0 = Q
	dl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(dl+87))))
	if dm&bc != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = l0
	dn = 0
	do = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = Fn4103(m, do, 16974082, Q)
	a = m.M
	b = dn
a:
	m.G0 = Q + 16
	return b
Z:
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	switch int32(uint32(v)>>2)&7 + -1 {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	}
	bd = v & 32
	if v&64 == 0 {
		goto ad
	}
	if bd == 0 {
		goto ae
	}
	am = l0 + 20
af:
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	an = 0
	be = 0
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	if S == be {
		goto ag
	}
	dr = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4]))) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[5]))) = ds + -1
	Fn2197(m, S)
	a = m.M
	w = S
ah:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = 0
	bg = *(*int32)(unsafe.Add(a, _consts[3]))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+3836)))
	bi = bh + 4
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ao = w + -8
	*(*int32)(unsafe.Add(a, uint32(bj))) = ao
	bk = w + -4
	dt = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj | dt&3
	*(*int32)(unsafe.Add(a, uint32(w+16))) = an
	*(*int32)(unsafe.Add(a, uint32(w+8))) = an
	bl = bg + 3824
	du = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = du + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bh
	*(*int32)(unsafe.Add(a, uint32(bi))) = ao
	c = w
ai:
	if c == 0 {
		b = an
		goto a
	}
	bm = 0
	q = bm
aj:
	if q < F {
		goto ak
	}
	b = c
	goto a
ad:
	cF = l0 + 28
	if bd != 0 {
		ad = cF
		goto al
	}
	ev = *(*int32)(unsafe.Add(a, uint32(cF)))
	ad = ev
al:
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aV = 0
	cG = 0
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4])))
	if af == cG {
		goto am
	}
	ew = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4]))) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[5]))) = ex + -1
	Fn2197(m, af)
	a = m.M
	C = af
an:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = 0
	cI = *(*int32)(unsafe.Add(a, _consts[3]))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+3836)))
	cK = cJ + 4
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aW = C + -8
	*(*int32)(unsafe.Add(a, uint32(cL))) = aW
	cM = C + -4
	ey = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL | ey&3
	*(*int32)(unsafe.Add(a, uint32(C+16))) = aV
	*(*int32)(unsafe.Add(a, uint32(C+8))) = aV
	cN = cI + 3824
	ez = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ez + 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cJ
	*(*int32)(unsafe.Add(a, uint32(cK))) = aW
	f = C
ao:
	if f == 0 {
		b = aV
		goto a
	}
	cO = 0
	u = cO
ap:
	if u < I {
		goto aq
	}
	b = f
	goto a
aa:
	if v&32 == 0 {
		goto ar
	}
	if v&64 != 0 {
		goto as
	}
	ce = 28
at:
	aK = l0 + ce
au:
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aL = 0
	cf = 0
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4])))
	if aa == cf {
		goto av
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[4]))) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[5]))) = ed + -1
	Fn2197(m, aa)
	a = m.M
	A = aa
aw:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = 0
	ch = *(*int32)(unsafe.Add(a, _consts[3]))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+3836)))
	cj = ci + 4
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aM = A + -8
	*(*int32)(unsafe.Add(a, uint32(ck))) = aM
	cl = A + -4
	ee = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck | ee&3
	*(*int32)(unsafe.Add(a, uint32(A+16))) = aL
	*(*int32)(unsafe.Add(a, uint32(A+8))) = aL
	cm = ch + 3824
	ef = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = ef + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ci
	*(*int32)(unsafe.Add(a, uint32(cj))) = aM
	e = A
ax:
	if e == 0 {
		b = aL
		goto a
	}
	cn = 0
	B = cn
ay:
	if B < H {
		goto az
	}
	b = e
	goto a
ac:
	if v&32 == 0 {
		goto aA
	}
	if v&64 != 0 {
		goto aB
	}
	bO = 28
aC:
	az = l0 + bO
aD:
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aA = 0
	bP = 0
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	if W == bP {
		goto aE
	}
	dS = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5]))) = dT + -1
	Fn2197(m, W)
	a = m.M
	y = W
aF:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = 0
	bR = *(*int32)(unsafe.Add(a, _consts[3]))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+3836)))
	bT = bS + 4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aB = y + -8
	*(*int32)(unsafe.Add(a, uint32(bU))) = aB
	bV = y + -4
	dU = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU | dU&3
	*(*int32)(unsafe.Add(a, uint32(y+16))) = aA
	*(*int32)(unsafe.Add(a, uint32(y+8))) = aA
	bW = bR + 3824
	dV = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = dV + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bS
	*(*int32)(unsafe.Add(a, uint32(bT))) = aB
	d = y
aG:
	if d == 0 {
		b = aA
		goto a
	}
	bX = 0
	z = bX
aH:
	if z < G {
		goto aI
	}
	b = d
	goto a
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dq = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	am = dq
	goto af
aJ:
	c = be
	goto ai
ag:
	bf = Fn4220(m, 20187664)
	a = m.M
	if bf == 0 {
		goto aJ
	}
	w = bf
	goto ah
aK:
	ay = 0
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		b = ay
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		b = ay
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = ay
	goto a
ak:
	ap = am
	aq = 0
aL:
	ar = ap + q
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bn = base.I32_extend8_s(x)
	if bn < 0 {
		goto aM
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[33]))))
	if dv != 0 {
		bq = bn
		goto r
	}
s:
	bt = 1
	bu = aq + bt
	if bm-F+q+bu != 0 {
		ap = ap + bt
		aq = bu
		goto aL
	}
	at = F
	bv = F
aN:
	if q != 0 {
		goto d
	}
	if at != F {
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dz != 20225472 {
		goto d
	}
	if l0 == 0 {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA+84)))
	if dB&33554432 == 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bw {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bw + 1
aO:
	dC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bx = c + 8
	au = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dC <= au {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = au + 1
	dD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dD+au<<2))) = l0
	av = 0
u:
	if av != 0 {
		goto e
	}
	b = c
	goto a
r:
	as = q + aq
	T = as + 1
	if bq&255 != 13 {
		U = T
		goto v
	}
	if F <= T {
		U = T
		goto v
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ar+1))))
	if dy == 10 {
		goto aQ
	}
	br = T
aR:
	U = br
v:
	if l1 != 0 {
		goto aS
	}
	bs = as
aT:
	at = bs
	bv = U
	goto aN
aM:
	dw = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if dw != 0 {
		goto aU
	}
	bo = -1
aV:
	if int32(uint32(bo)>>(uint(x)%32))&1 == 0 {
		goto s
	}
	if 30 < uint32(x) {
		goto aW
	}
	if int32(1)<<(uint(x)%32)&1879063552 != 0 {
		goto f
	}
aW:
	if uint32(x+-8232) < 2 {
		goto f
	}
	if x == 133 {
		goto f
	}
	bp = 0
aX:
	if bp == 0 {
		goto s
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bq = dx
	goto r
aU:
	bo = 1879058208
	goto aV
f:
	bp = 1
	goto aX
aQ:
	br = as + 2
	goto aR
aS:
	bs = U
	goto aT
e:
	goto aK
d:
	by = am + q
	n = at - q
	if n != 1 {
		goto aY
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(by))))
	bA = bz & 255
	if bz < 0 {
		goto aZ
	}
	bB = bA*24 + 20302276
a0:
	l = bB
w:
	if l == 0 {
		goto x
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+84)))
	if dN&33554432 == 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bI {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bI + 1
a1:
	dO = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bJ = c + 8
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dO <= aw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aw + 1
	dP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dP+aw<<2))) = l
	ax = 0
y:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto z
	}
	Fn2144(m, l)
	a = m.M
z:
	if ax == 0 {
		q = bv
		goto aj
	}
	goto e
t:
	Fn4147(m, 16960581, 569)
	a = m.M
	av = -1
	goto u
aP:
	dE = Fn1566(m, c, l0)
	a = m.M
	av = dE
	goto u
aY:
	if n != 0 {
		goto a3
	}
	k = 20275416
c:
	if k == 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if bF&32 == 0 {
		goto a4
	}
	if bF&64 != 0 {
		goto a5
	}
	bG = 28
a6:
	bH = k + bG
a7:
	if n == 0 {
		l = k
		goto w
	}
	base.MemoryCopy(m, bH, by, n)
	l = k
	goto w
aZ:
	bB = bA<<5 + 20301252
	goto a0
a3:
	bC = 1
	if !(-1 < n) {
		dF = 0
		dG = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, dG, 16786371)
		a = m.M
		k = dF
		goto c
	}
	if !(uint32(n) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(bC))%32)))) {
		dH = Fn4137(m)
		a = m.M
		k = dH
		goto c
	}
	r = Fn2372(m, 20+bC*(n+1))
	a = m.M
	if r == 0 {
		dI = Fn4137(m)
		a = m.M
		k = dI
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20225472
	bD = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < bD {
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = bD + 1
a8:
	Fn2197(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(r+8))) = n
	bE = r + 16
	dJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dJ&-256 | 4 | 64 | 32
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(r+20+n))) = uint8(dK)
	k = r
	goto c
a4:
	dL = *(*int32)(unsafe.Add(a, uint32(k+28)))
	bH = dL
	goto a7
a5:
	bG = 20
	goto a6
x:
	Fn4147(m, 16960581, 569)
	a = m.M
	ax = -1
	goto y
a2:
	dQ = Fn1566(m, c, l)
	a = m.M
	ax = dQ
	goto y
aA:
	dR = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	az = dR
	goto aD
aB:
	bO = 20
	goto aC
a9:
	d = bP
	goto aG
aE:
	bQ = Fn4220(m, 20187664)
	a = m.M
	if bQ == 0 {
		goto a9
	}
	y = bQ
	goto aF
ba:
	aJ = 0
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		b = aJ
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		b = aJ
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = aJ
	goto a
aI:
	bY = z << 2
	K = az + bY
	aC = 0
bb:
	s = *(*int32)(unsafe.Add(a, uint32(K)))
	if 127 < uint32(s) {
		goto bc
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[33]))))
	if dW != 0 {
		b1 = s
		goto A
	}
B:
	b4 = aC + 1
	if bX-G+z+b4 != 0 {
		K = K + 4
		aC = b4
		goto bb
	}
	aE = G
	b5 = G
bd:
	if z != 0 {
		goto g
	}
	if aE != G {
		goto g
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d0 != 20225472 {
		goto g
	}
	if l0 == 0 {
		goto C
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+84)))
	if d2&33554432 == 0 {
		goto C
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b6 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b6 + 1
be:
	d3 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b7 = d + 8
	aF = *(*int32)(unsafe.Add(a, uint32(b7)))
	if d3 <= aF {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = aF + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(d4+aF<<2))) = l0
	aG = 0
D:
	if aG != 0 {
		goto h
	}
	b = d
	goto a
A:
	aD = z + aC
	X = aD + 1
	if b1 != 13 {
		Y = X
		goto E
	}
	if G <= X {
		Y = X
		goto E
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if dZ == 10 {
		goto bg
	}
	b2 = X
bh:
	Y = b2
E:
	if l1 != 0 {
		goto bi
	}
	b3 = aD
bj:
	aE = b3
	b5 = Y
	goto bd
bc:
	dX = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if dX != 0 {
		goto bk
	}
	bZ = -1
bl:
	if int32(uint32(bZ)>>(uint(s)%32))&1 == 0 {
		goto B
	}
	if 30 < uint32(s) {
		goto bm
	}
	if int32(1)<<(uint(s)%32)&1879063552 != 0 {
		goto i
	}
bm:
	if uint32(s+-8232) < 2 {
		goto i
	}
	if s == 133 {
		goto i
	}
	b0 = 0
bn:
	if b0 == 0 {
		goto B
	}
	dY = *(*int32)(unsafe.Add(a, uint32(K)))
	b1 = dY
	goto A
bk:
	bZ = 1879058208
	goto bl
i:
	b0 = 1
	goto bn
bg:
	b2 = aD + 2
	goto bh
bi:
	b3 = Y
	goto bj
h:
	goto ba
g:
	o = Fn3058(m, az+bY, aE-z)
	a = m.M
	if o == 0 {
		goto h
	}
	if o == 0 {
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+84)))
	if d7&33554432 == 0 {
		goto F
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b8 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b8 + 1
bo:
	d8 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b9 = d + 8
	aH = *(*int32)(unsafe.Add(a, uint32(b9)))
	if d8 <= aH {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = aH + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(d9+aH<<2))) = o
	aI = 0
G:
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto H
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto H
	}
	Fn2144(m, o)
	a = m.M
H:
	if aI == 0 {
		z = b5
		goto aH
	}
	goto h
C:
	Fn4147(m, 16960581, 569)
	a = m.M
	aG = -1
	goto D
bf:
	d5 = Fn1566(m, d, l0)
	a = m.M
	aG = d5
	goto D
F:
	Fn4147(m, 16960581, 569)
	a = m.M
	aI = -1
	goto G
bp:
	ea = Fn1566(m, d, o)
	a = m.M
	aI = ea
	goto G
ar:
	eb = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aK = eb
	goto au
as:
	ce = 20
	goto at
bq:
	e = cf
	goto ax
av:
	cg = Fn4220(m, 20187664)
	a = m.M
	if cg == 0 {
		goto bq
	}
	A = cg
	goto aw
br:
	aU = 0
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cD {
		b = aU
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cE
	if cE != 0 {
		b = aU
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = aU
	goto a
az:
	co = B << 1
	L = aK + co
	aN = 0
bs:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if 127 < uint32(t) {
		goto bt
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[33]))))
	if eg != 0 {
		cr = t
		goto I
	}
J:
	cv = aN + 1
	if cn-H+B+cv != 0 {
		L = L + 2
		aN = cv
		goto bs
	}
	aP = H
	cw = H
bu:
	if B != 0 {
		goto j
	}
	if aP != H {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ek != 20225472 {
		goto j
	}
	if l0 == 0 {
		goto K
	}
	el = *(*int32)(unsafe.Add(a, uint32(e+4)))
	em = *(*int32)(unsafe.Add(a, uint32(el+84)))
	if em&33554432 == 0 {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cx {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cx + 1
bv:
	en = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cy = e + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if en <= aQ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = aQ + 1
	eo = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(eo+aQ<<2))) = l0
	aR = 0
L:
	if aR != 0 {
		goto k
	}
	b = e
	goto a
I:
	aO = B + aN
	ab = aO + 1
	if cr&65535 != 13 {
		ac = ab
		goto M
	}
	if H <= ab {
		ac = ab
		goto M
	}
	cs = 2
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(L+cs))))
	if ej == 10 {
		goto bx
	}
	ct = ab
by:
	ac = ct
M:
	if l1 != 0 {
		goto bz
	}
	cu = aO
bA:
	aP = cu
	cw = ac
	goto bu
bt:
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if eh != 0 {
		goto bB
	}
	cp = -1
bC:
	if int32(uint32(cp)>>(uint(t)%32))&1 == 0 {
		goto J
	}
	if 30 < uint32(t) {
		goto bD
	}
	if int32(1)<<(uint(t)%32)&1879063552 != 0 {
		goto l
	}
bD:
	if uint32(t+-8232) < 2 {
		goto l
	}
	if t == 133 {
		goto l
	}
	cq = 0
bE:
	if cq == 0 {
		goto J
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	cr = ei
	goto I
bB:
	cp = 1879058208
	goto bC
l:
	cq = 1
	goto bE
bx:
	ct = aO + cs
	goto by
bz:
	cu = ac
	goto bA
k:
	goto br
j:
	p = Fn3057(m, aK+co, aP-B)
	a = m.M
	if p == 0 {
		goto k
	}
	if p == 0 {
		goto N
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	er = *(*int32)(unsafe.Add(a, uint32(eq+84)))
	if er&33554432 == 0 {
		goto N
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cz {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cz + 1
bF:
	es = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cA = e + 8
	aS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if es <= aS {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = aS + 1
	et = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(et+aS<<2))) = p
	aT = 0
O:
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cB {
		goto P
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cC
	if cC != 0 {
		goto P
	}
	Fn2144(m, p)
	a = m.M
P:
	if aT == 0 {
		B = cw
		goto ay
	}
	goto k
K:
	Fn4147(m, 16960581, 569)
	a = m.M
	aR = -1
	goto L
bw:
	ep = Fn1566(m, e, l0)
	a = m.M
	aR = ep
	goto L
N:
	Fn4147(m, 16960581, 569)
	a = m.M
	aT = -1
	goto O
bG:
	eu = Fn1566(m, e, p)
	a = m.M
	aT = eu
	goto O
bH:
	f = cG
	goto ao
am:
	cH = Fn4220(m, 20187664)
	a = m.M
	if cH == 0 {
		goto bH
	}
	C = cH
	goto an
bI:
	bb = 0
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		b = bb
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		b = bb
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = bb
	goto a
aq:
	aX = ad
	aY = 0
bJ:
	aZ = aX + u
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	cP = base.I32_extend8_s(D)
	if cP < 0 {
		goto bK
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[33]))))
	if eA != 0 {
		cS = cP
		goto Q
	}
R:
	cV = 1
	cW = aY + cV
	if cO-I+u+cW != 0 {
		aX = aX + cV
		aY = cW
		goto bJ
	}
	ai = I
	cX = I
bL:
	if u != 0 {
		goto m
	}
	if ai != I {
		goto m
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if eE != 20225472 {
		goto m
	}
	if l0 == 0 {
		goto S
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF+84)))
	if eG&33554432 == 0 {
		goto S
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cY + 1
bM:
	eH = *(*int32)(unsafe.Add(a, uint32(f+16)))
	cZ = f + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if eH <= a1 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a1 + 1
	eI = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(eI+a1<<2))) = l0
	a2 = 0
T:
	if a2 != 0 {
		goto n
	}
	b = f
	goto a
Q:
	a0 = u + aY
	ag = a0 + 1
	if cS&255 != 13 {
		ah = ag
		goto U
	}
	if I <= ag {
		ah = ag
		goto U
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+1))))
	if eD == 10 {
		goto bO
	}
	cT = ag
bP:
	ah = cT
U:
	if l1 != 0 {
		goto bQ
	}
	cU = a0
bR:
	ai = cU
	cX = ah
	goto bL
bK:
	eB = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if eB != 0 {
		goto bS
	}
	cQ = -1
bT:
	if int32(uint32(cQ)>>(uint(D)%32))&1 == 0 {
		goto R
	}
	if 30 < uint32(D) {
		goto bU
	}
	if int32(1)<<(uint(D)%32)&1879063552 != 0 {
		goto o
	}
bU:
	if uint32(D+-8232) < 2 {
		goto o
	}
	if D == 133 {
		goto o
	}
	cR = 0
bV:
	if cR == 0 {
		goto R
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	cS = eC
	goto Q
bS:
	cQ = 1879058208
	goto bT
o:
	cR = 1
	goto bV
bO:
	cT = a0 + 2
	goto bP
bQ:
	cU = ah
	goto bR
n:
	goto bI
m:
	a3 = ad + u
	i = ai - u
	switch i {
	case 0:
		j = 20275416
		goto p
	case 1:
		goto bW
	default:
	}
	a4 = ad + ai
	N = a3
bX:
	c3 = 127
	if uint32(a4) <= uint32(N) {
		E = c3
		goto V
	}
	if N&3 == 0 {
		goto bY
	}
	a5 = N
bZ:
	eL = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	if -1 < eL {
		N = a5 + 1
		goto bX
	}
b0:
	E = 255
V:
	if i != 0 {
		goto b1
	}
	h = 20275416
b:
	if h == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if db&32 == 0 {
		goto b2
	}
	if db&64 != 0 {
		goto b3
	}
	dc = 28
b4:
	dd = h + dc
b5:
	if i == 0 {
		j = h
		goto p
	}
	base.MemoryCopy(m, dd, a3, i)
	j = h
p:
	if j == 0 {
		goto W
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f+4)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX+84)))
	if eY&33554432 == 0 {
		goto W
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < de {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = de + 1
b6:
	eZ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	df = f + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(df)))
	if eZ <= a9 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = a9 + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(e0+a9<<2))) = j
	ba = 0
X:
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dg {
		goto Y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto Y
	}
	Fn2144(m, j)
	a = m.M
Y:
	if ba == 0 {
		u = cX
		goto ap
	}
	goto n
S:
	Fn4147(m, 16960581, 569)
	a = m.M
	a2 = -1
	goto T
bN:
	eJ = Fn1566(m, f, l0)
	a = m.M
	a2 = eJ
	goto T
bW:
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	c1 = c0 & 255
	if c0 < 0 {
		goto b8
	}
	c2 = c1*24 + 20302276
b9:
	j = c2
	goto p
b8:
	c2 = c1<<5 + 20301252
	goto b9
bY:
	O = N
ca:
	c4 = O + 4
	if uint32(a4) < uint32(c4) {
		goto cb
	}
	eK = *(*int32)(unsafe.Add(a, uint32(O)))
	if eK&-2139062144 == 0 {
		O = c4
		goto ca
	}
	goto b0
cb:
	if O == a4 {
		E = c3
		goto V
	}
	a5 = O
	goto bZ
b1:
	if 128 <= uint32(E) {
		goto cc
	}
	c5 = 1
	P = 20
	aj = c5
	ak = 0
	al = 64
	J = c5
q:
	if -1 < i {
		goto cd
	}
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, eN, 16786371)
	a = m.M
	h = eM
	goto b
ce:
	eU = 0
	eV = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, eV, 16786321)
	a = m.M
	h = eU
	goto b
cc:
	a6 = 28
	if !(256 <= uint32(E)) {
		c6 = 1
		c7 = 0
		P = a6
		aj = c6
		ak = c7
		al = c7
		J = c6
		goto q
	}
	if !(65536 <= uint32(E)) {
		c8 = 0
		P = a6
		aj = c8
		ak = 1
		al = c8
		J = 2
		goto q
	}
	if 1114112 <= uint32(E) {
		goto ce
	}
	a7 = 0
	P = a6
	aj = a7
	ak = a7
	al = a7
	J = 4
	goto q
cd:
	if !(uint32(i) < uint32(int32(uint32(P^2147483647)>>(uint(base.I32_ctz(J))%32)))) {
		eO = Fn4137(m)
		a = m.M
		h = eO
		goto b
	}
	g = Fn2372(m, P+J*(i+1))
	a = m.M
	if g == 0 {
		eP = Fn4137(m)
		a = m.M
		h = eP
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20225472
	c9 = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < c9 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = c9 + 1
cf:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = i
	da = g + 16
	eQ = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = eQ&-256 | J<<2 | al | 32
	if !(127 < uint32(E)) {
		eR = 0
		*(*uint8)(unsafe.Add(a, uint32(g+20+i))) = uint8(eR)
		h = g
		goto b
	}
	a8 = g + 28
	if aj != 0 {
		eS = 0
		*(*uint8)(unsafe.Add(a, uint32(a8+i))) = uint8(eS)
		*(*int64)(unsafe.Add(a, uint32(g+20))) = 0
		h = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g+20))) = 0
	if ak != 0 {
		eT = 0
		*(*uint16)(unsafe.Add(a, uint32(a8+i<<1))) = uint16(eT)
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a8+i<<2))) = 0
	h = g
	goto b
b2:
	eW = *(*int32)(unsafe.Add(a, uint32(h+28)))
	dd = eW
	goto b5
b3:
	dc = 20
	goto b4
W:
	Fn4147(m, 16960581, 569)
	a = m.M
	ba = -1
	goto X
b7:
	e1 = Fn1566(m, f, j)
	a = m.M
	ba = e1
	goto X
}
func Fn3185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gV, cy, af, bd, cz, gW, i, be, cA, gX, S, bf, cB, gY, u, cC int32
	var b, c, x, v, cD, f, cE, cF, aJ, cG, y, cH, cI, bg, cJ, l int32
	var cK, cL, bh, j, gZ, g0, g1, bi, cM, g2, g3, g4, bE, cN, bF, cO int32
	var cP, cQ, bG, aK, bj, bk, bl, al, g5, g6, g7, o, g8, cR, cS, g9 int32
	var ha, bH, hb, hc, hd, he, d, T, U, ag, cT, hf, cU, cV, V, W int32
	var am, ah, cW, hg, cX, cY, cZ, hh, c0, hi, c1, c2, c3, hj, bI, c4 int32
	var aL, c5, c6, an, ao, hk, c7, hl, c8, hm, hn, c9, bJ, bK, ap, da int32
	var db, bL, bM, dc, ho, dd, de, df, dg, dh, I, J, hp, di, hq, dj int32
	var hr, dk, hs, dl, ht, hu, hv, hw, dm, dn, hx, do, dp, dq, hy, bN int32
	var dr, aM, ds, dt, aq, ar, hz, du, hA, hB, hC, dv, bO, bP, as, dw int32
	var dx, bQ, bR, dy, hD, dz, dA, dB, dC, dD, K, L, hE, dE, hF, dF int32
	var hG, hH, hI, hJ, hK, hL, dG, dH, hM, dI, dJ, dK, hN, dL, dM, dN int32
	var aN, dO, dP, at, au, hO, dQ, hP, dR, hQ, hR, dS, bS, dT, bT, bU int32
	var bV, hS, dU, dV, hT, dW, dX, hU, dY, dZ, d0, aO, d1, d2, av, aw int32
	var hV, d3, hW, d4, hX, hY, d5, bW, d6, bX, bY, bZ, hZ, d7, d8, h0 int32
	var d9, ea, h1, eb, ec, ed, aP, ee, ef, ax, ay, h2, eg, h3, h4, h5 int32
	var eh, b0, ei, b1, b2, b3, h6, ej, ek, h7, el, em, en, h8, eo, ep int32
	var eq, aQ, er, es, az, aA, h9, et, ia, eu, ib, ic, ev, b4, ew, b5 int32
	var b6, b7, id, ex, ey, ie, ez, ig, eA, p, X, eB, eC, ih, eD, ii int32
	var ij, aR, eE, eF, z, eG, eH, eI, b8, eJ, eK, ik, b9, ca, eL, eM int32
	var n, g, w, e, N, O, P, eN, il, A, im, eO, cb, eP, eQ, eR int32
	var cc, aS, bm, bn, bo, aB, in, io, ip, q, iq, eS, eT, ir, is, cd int32
	var it, iu, iv, iw, h, eU, eV, ix, Z, eW, aC, iy, eX, eY, r, aT int32
	var eZ, aU, bp, iz, iA, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, aV, ai, fc, fd, ce, fe, ff, fg, fh, s, aW, fi, aX, bq, iB int32
	var iC, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, aY, aj, fv int32
	var fw, cf, fx, fy, fz, ak, aZ, fA, cg, ch, fB, fC, fD, fE, fF, ci int32
	var fG, fH, fI, cj, fJ, iD, B, a0, aa, iE, iF, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, fV, a1, aD, a2, a3, fW, fX, iG, fY, fZ int32
	var f0, f1, f2, f3, f4, a4, f5, f6, iH, f7, ck, f8, iI, f9, ga, a5 int32
	var gb, gc, gd, ge, gf, iJ, cl, cm, cn, gg, gh, ab, Q, ac, ad, aE int32
	var aF, aG, gi, co, gj, gk, gl, cp, a6, br, bs, bt, aH, iK, iL, iM int32
	var t, iN, gm, gn, iO, iP, cq, iQ, iR, iS, iT, k, gp, gq, iU, bu int32
	var gr, a7, iV, gs, gt, R, bv, bw, iW, iX, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, gD, gE, gF, a8, aI, gG, gH, gI, gJ, Y, C, D, E int32
	var F, G, H, gK, bx, cr, cs, ct, cu, cv, cw, by, a9, ba, bb, bc int32
	var bz, gL, gM, gN, gO, gP, gQ, gR, gS, bA, bB, bC, bD, cx, gT, gU int32
	var ae int32
	_, _, _ = hh, iy, iV
	gV = m.G0
	cy = 16
	af = gV - cy
	m.G0 = af
	bd = *(*int32)(unsafe.Add(a, uint32(l0+cy)))
	if bd&32 == 0 {
		goto V
	}
	if bd&64 != 0 {
		goto W
	}
	cz = 28
X:
	i = l0 + cz
Y:
	be = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if be&32 == 0 {
		goto Z
	}
	if be&64 != 0 {
		goto aa
	}
	cA = 28
ab:
	S = l1 + cA
ac:
	bf = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	if bf&32 == 0 {
		goto ad
	}
	if bf&64 != 0 {
		goto ae
	}
	cB = 28
af:
	u = l2 + cB
ag:
	cC = 8
	b = *(*int32)(unsafe.Add(a, uint32(l0+cC)))
	c = *(*int32)(unsafe.Add(a, uint32(l1+cC)))
	if b < c {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if 0 <= l3 {
		goto ah
	}
	v = 2147483647
ai:
	if l1 == l2 {
		goto f
	}
	cD = 2
	f = int32(uint32(bd)>>(uint(cD)%32)) & 7
	if f == cD {
		goto aj
	}
	cE = 1114111
ak:
	if f == 1 {
		goto al
	}
	cF = cE
am:
	if bd&64 != 0 {
		goto an
	}
	aJ = cF
ao:
	cG = 2
	y = int32(uint32(be)>>(uint(cG)%32)) & 7
	if y == cG {
		goto ap
	}
	cH = 1114111
aq:
	if y == 1 {
		goto ar
	}
	cI = cH
as:
	if be&64 != 0 {
		goto at
	}
	bg = cI
au:
	if uint32(aJ) < uint32(bg) {
		goto f
	}
	cJ = 2
	l = int32(uint32(bf)>>(uint(cJ)%32)) & 7
	if l == cJ {
		goto av
	}
	cK = 1114111
aw:
	if l == 1 {
		goto ax
	}
	cL = cK
ay:
	if bf&64 != 0 {
		goto az
	}
	bh = cL
aA:
	if uint32(bh) < uint32(aJ) {
		goto aB
	}
	j = bh
aC:
	if x != c {
		goto aD
	}
	switch c {
	case 0:
		goto f
	case 1:
		goto aE
	default:
	}
	ie = base.B2i32(uint32(f) <= uint32(y))
	if ie == 0 {
		goto aF
	}
	B = S
	a0 = 0
aG:
	aa = 0
	switch f + -1 {
	default:
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if iE&64 == 0 {
		goto A
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if iF&64 == 0 {
		goto A
	}
	if c == 0 {
		a1 = aa
		goto h
	}
	fK = 0
	fL = Fn3158(m, i, b, B, c, 1)
	a = m.M
	if fL < fK {
		goto aK
	}
	fM = aa
aL:
	aD = fM + fL
q:
	if 0 <= aD {
		goto aM
	}
	a2 = B
	a3 = a0
l:
	if a3 == 0 {
		goto f
	}
	Fn2365(m, a2)
	a = m.M
f:
	fW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if fW != 20225472 {
		goto aN
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fX <= 1073741823 {
		goto aO
	}
	a5 = l0
m:
	ae = a5
g:
	m.G0 = af + 16
	return ae
V:
	gW = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i = gW
	goto Y
W:
	cz = 20
	goto X
Z:
	gX = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	S = gX
	goto ac
aa:
	cA = 20
	goto ab
ad:
	gY = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	u = gY
	goto ag
ae:
	cB = 20
	goto af
B:
	Fn2365(m, gU)
	a = m.M
	ae = gT
	goto g
n:
	if bD == 0 {
		goto aP
	}
	Fn2365(m, bA)
	a = m.M
aP:
	cx = 0
	if bC == cx {
		ae = cx
		goto g
	}
	gT = cx
	gU = bB
	goto B
C:
	Fn2365(m, gO)
	a = m.M
	bA = gP
	bB = gQ
	bC = gR
	bD = gS
	goto n
D:
	gN = 0
	gO = gL
	gP = gN
	gQ = u
	gR = gM
	gS = gN
	goto C
o:
	if bz == 0 {
		bA = a9
		bB = ba
		bC = bb
		bD = bc
		goto n
	}
	gO = by
	gP = a9
	gQ = ba
	gR = bb
	gS = bc
	goto C
r:
	if cw == 0 {
		goto aQ
	}
	Fn2365(m, cr)
	a = m.M
aQ:
	if cv == 0 {
		goto aR
	}
	Fn2365(m, cs)
	a = m.M
aR:
	if cu != 0 {
		gT = bx
		gU = ct
		goto B
	}
	ae = bx
	goto g
b:
	if base.B2i32(aJ == bg)&base.B2i32(uint32(bh) < uint32(bg)) == 0 {
		bx = Y
		cr = C
		cs = D
		ct = E
		cu = F
		cv = G
		cw = H
		goto r
	}
	Fn3188(m, af+12)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if gK == 0 {
		by = C
		a9 = D
		ba = E
		bb = F
		bc = G
		bz = H
		goto o
	}
	bx = gK
	cr = C
	cs = D
	ct = E
	cu = F
	cv = G
	cw = H
	goto r
E:
	gJ = 0
	bA = gH
	bB = gJ
	bC = gJ
	bD = gI
	goto n
aM:
	if uint32(f) <= uint32(l) {
		goto aS
	}
	gb = 0
	gc = Fn3152(m, l, u, c, f)
	a = m.M
	if gc == gb {
		gH = B
		gI = a0
		goto E
	}
	ab = i
	Q = B
	ac = gc
	ad = f
	aE = 1
	aF = a0
	aG = gb
F:
	if b != 0 {
		goto aT
	}
	k = 20275416
c:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = k
	if k == 0 {
		by = ab
		a9 = Q
		ba = ac
		bb = aE
		bc = aF
		bz = aG
		goto o
	}
	gp = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if gp&32 == 0 {
		goto aU
	}
	if gp&64 != 0 {
		goto aV
	}
	gq = 28
aW:
	bu = k + gq
aX:
	gr = ad * b
	if gr == 0 {
		goto aY
	}
	base.MemoryCopy(m, bu, ab, gr)
aY:
	a7 = ad * c
	iV = base.B2i32(a7 == 0)
	if a7 == 0 {
		goto aZ
	}
	base.MemoryCopy(m, bu+ad*aD, ac, a7)
aZ:
	if uint32(v) < 2 {
		Y = k
		C = ab
		D = Q
		E = ac
		F = aE
		G = aF
		H = aG
		goto b
	}
	gs = v + 1
	gt = aD
a0:
	R = gt + c
	bv = ab + R*ad
	bw = b - R
	switch ad + -1 {
	default:
	case 1:
		goto a1
	case 2:
		goto a2
	case 3:
		goto a3
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if iW&64 == 0 {
		goto G
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if iX&64 == 0 {
		goto G
	}
	if c == 0 {
		a8 = R
		goto i
	}
	gu = 0
	gv = Fn3158(m, bv, bw, Q, c, 1)
	a = m.M
	if gv < gu {
		goto a4
	}
	gw = R
a5:
	aI = gw + gv
s:
	if aI == -1 {
		Y = k
		C = ab
		D = Q
		E = ac
		F = aE
		G = aF
		H = aG
		goto b
	}
	if a7 == 0 {
		goto a6
	}
	base.MemoryCopy(m, bu+aI*ad, ac, a7)
a6:
	gG = gs + -1
	if 2 < gG {
		gs = gG
		gt = aI
		goto a0
	}
	Y = k
	C = ab
	D = Q
	E = ac
	F = aE
	G = aF
	H = aG
	goto b
ah:
	if l3 == 0 {
		goto f
	}
	v = l3
	goto ai
aj:
	cE = 65535
	goto ak
al:
	cF = 255
	goto am
an:
	aJ = 127
	goto ao
ap:
	cH = 65535
	goto aq
ar:
	cI = 255
	goto as
at:
	bg = 127
	goto au
av:
	cK = 65535
	goto aw
ax:
	cL = 255
	goto ay
az:
	bh = 127
	goto aA
aB:
	j = aJ
	goto aC
aD:
	ig = base.B2i32(uint32(f) <= uint32(y))
	if ig == 0 {
		goto a7
	}
	p = S
	X = 0
a8:
	switch f + -1 {
	default:
	case 1:
		goto a9
	case 2:
		goto ba
	case 3:
		goto bb
	}
	if b < 0 {
		a2 = p
		a3 = X
		goto l
	}
	if c != 0 {
		goto bc
	}
	if uint32(b) < uint32(v) {
		goto bd
	}
	eB = v
be:
	z = eB
t:
	if uint32(f) <= uint32(l) {
		goto bf
	}
	eG = 0
	eH = Fn3152(m, l, u, x, f)
	a = m.M
	if eH == eG {
		gH = p
		gI = X
		goto E
	}
	n = i
	g = p
	w = eH
	e = f
	N = 1
	O = X
	P = eG
H:
	eN = x - c
	if x <= c {
		goto bg
	}
	il = base.I32_div_s(b^2147483647, z)
	if il < eN {
		goto I
	}
bg:
	A = z*eN + b
	if A != 0 {
		goto bh
	}
	bx = 20275416
	cr = n
	cs = g
	ct = w
	cu = N
	cv = O
	cw = P
	goto r
aE:
	switch y + -1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(S)))
	bi = g1
J:
	cM = Fn3112(m, i, f, b, bi, 1)
	a = m.M
	if cM < 0 {
		goto f
	}
	switch l + -1 {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(u)))
	bE = g4
K:
	if b != 0 {
		goto bm
	}
	d = 20275416
d:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = d
	if d != 0 {
		goto bn
	}
	ae = 0
	goto g
bj:
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	bi = g0
	goto J
bi:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bi = gZ
	goto J
bl:
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	bE = g3
	goto K
bk:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bE = g2
	goto K
bm:
	if 128 <= uint32(j) {
		goto bo
	}
	cN = 1
	aK = 20
	bj = cN
	bk = 0
	bl = 64
	al = cN
u:
	if -1 < b {
		goto bp
	}
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, g6, 16786371)
	a = m.M
	d = g5
	goto d
bq:
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, he, 16786321)
	a = m.M
	d = hd
	goto d
bo:
	bF = 28
	if !(256 <= uint32(j)) {
		cO = 1
		cP = 0
		aK = bF
		bj = cO
		bk = cP
		bl = cP
		al = cO
		goto u
	}
	if !(65536 <= uint32(j)) {
		cQ = 0
		aK = bF
		bj = cQ
		bk = 1
		bl = cQ
		al = 2
		goto u
	}
	if 1114112 <= uint32(j) {
		goto bq
	}
	bG = 0
	aK = bF
	bj = bG
	bk = bG
	bl = bG
	al = 4
	goto u
bp:
	if !(uint32(b) < uint32(int32(uint32(aK^2147483647)>>(uint(base.I32_ctz(al))%32)))) {
		g7 = Fn4137(m)
		a = m.M
		d = g7
		goto d
	}
	o = Fn2372(m, aK+al*(b+1))
	a = m.M
	if o == 0 {
		g8 = Fn4137(m)
		a = m.M
		d = g8
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20225472
	cR = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < cR {
		goto br
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = cR + 1
br:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(o+8))) = b
	cS = o + 16
	g9 = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = g9&-256 | al<<2 | bl | 32
	if !(127 < uint32(j)) {
		ha = 0
		*(*uint8)(unsafe.Add(a, uint32(o+20+b))) = uint8(ha)
		d = o
		goto d
	}
	bH = o + 28
	if bj != 0 {
		hb = 0
		*(*uint8)(unsafe.Add(a, uint32(bH+b))) = uint8(hb)
		*(*int64)(unsafe.Add(a, uint32(o+20))) = 0
		d = o
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(o+20))) = 0
	if bk != 0 {
		hc = 0
		*(*uint16)(unsafe.Add(a, uint32(bH+b<<1))) = uint16(hc)
		d = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bH+b<<2))) = 0
	d = o
	goto d
bn:
	T = 0
	if b == T {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ag = U & 32
	if ag == 0 {
		goto bs
	}
	if U&64 != 0 {
		goto bt
	}
	cT = 28
bu:
	cU = l0 + cT
bv:
	cV = 7
	V = int32(uint32(U)>>2) & cV
	W = *(*int32)(unsafe.Add(a, uint32(d+16)))
	am = int32(uint32(W)>>2) & cV
	ah = W & 32
	if ah == 0 {
		goto bw
	}
	if W&64 != 0 {
		goto bx
	}
	cW = 28
by:
	cX = d + cW
bz:
	if V != am {
		goto bA
	}
	cY = V * b
	if cY == 0 {
		goto L
	}
	cZ = V * T
	base.MemoryCopy(m, cX+cZ, cU+cZ, cY)
L:
	Fn3186(m, d, cM, bi, bE, v)
	a = m.M
	ey = 0
	Y = d
	C = i
	D = S
	E = u
	F = T
	G = ey
	H = ey
	goto b
a:
	goto L
bs:
	hf = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cU = hf
	goto bv
bt:
	cT = 20
	goto bu
bw:
	hg = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cX = hg
	goto bz
bx:
	cW = 20
	goto by
bA:
	hh = base.B2i32(V != 1)
	if V != 1 {
		goto M
	}
	if am != 2 {
		goto M
	}
	if ah == 0 {
		goto bB
	}
	if W&64 != 0 {
		goto bC
	}
	c0 = 28
bD:
	c1 = d + c0
bE:
	c2 = 0
	if ag == c2 {
		goto bF
	}
	if U&64 != 0 {
		goto bG
	}
	c3 = 28
bH:
	bI = l0 + c3
bI:
	c4 = c1 + c2
	aL = bI + T
	c5 = aL + b
	c6 = aL + b&-4
	if uint32(c6) <= uint32(aL) {
		bK = c4
		ap = aL
		goto bJ
	}
	an = c4
	ao = aL
bK:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(hk)
	c7 = 2
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	*(*uint16)(unsafe.Add(a, uint32(an+c7))) = uint16(hl)
	c8 = 4
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(ao+c7))))
	*(*uint16)(unsafe.Add(a, uint32(an+c8))) = uint16(hm)
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(ao+3))))
	*(*uint16)(unsafe.Add(a, uint32(an+6))) = uint16(hn)
	c9 = an + 8
	bJ = ao + c8
	if uint32(bJ) < uint32(c6) {
		an = c9
		ao = bJ
		goto bK
	}
	bK = c9
	ap = bJ
bJ:
	if uint32(c5) <= uint32(ap) {
		goto a
	}
	da = b + T + bI
	db = (da - ap) & 7
	if db != 0 {
		goto bL
	}
	dg = ap
	dh = bK
bM:
	if 4294967288 < uint32(ap-da) {
		goto a
	}
	I = dg
	J = dh
bN:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(hp)
	di = 2
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	*(*uint16)(unsafe.Add(a, uint32(J+di))) = uint16(hq)
	dj = 4
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(I+di))))
	*(*uint16)(unsafe.Add(a, uint32(J+dj))) = uint16(hr)
	dk = 6
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(I+3))))
	*(*uint16)(unsafe.Add(a, uint32(J+dk))) = uint16(hs)
	dl = 8
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(I+dj))))
	*(*uint16)(unsafe.Add(a, uint32(J+dl))) = uint16(ht)
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(I+5))))
	*(*uint16)(unsafe.Add(a, uint32(J+10))) = uint16(hu)
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(I+dk))))
	*(*uint16)(unsafe.Add(a, uint32(J+12))) = uint16(hv)
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(I+7))))
	*(*uint16)(unsafe.Add(a, uint32(J+14))) = uint16(hw)
	dm = I + dl
	if uint32(dm) < uint32(c5) {
		I = dm
		J = J + 16
		goto bN
	}
	goto a
M:
	if V != 1 {
		goto N
	}
	if am != 4 {
		goto N
	}
	if ah == 0 {
		goto bO
	}
	if W&64 != 0 {
		goto bP
	}
	dn = 28
bQ:
	do = d + dn
bR:
	dp = 0
	if ag == dp {
		goto bS
	}
	if U&64 != 0 {
		goto bT
	}
	dq = 28
bU:
	bN = l0 + dq
bV:
	dr = do + dp
	aM = bN + T
	ds = aM + b
	dt = aM + b&-4
	if uint32(dt) <= uint32(aM) {
		bP = dr
		as = aM
		goto bW
	}
	aq = dr
	ar = aM
bX:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*int32)(unsafe.Add(a, uint32(aq))) = hz
	du = 4
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(ar+1))))
	*(*int32)(unsafe.Add(a, uint32(aq+du))) = hA
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(ar+2))))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = hB
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(ar+3))))
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = hC
	dv = aq + 16
	bO = ar + du
	if uint32(bO) < uint32(dt) {
		aq = dv
		ar = bO
		goto bX
	}
	bP = dv
	as = bO
bW:
	if uint32(ds) <= uint32(as) {
		goto a
	}
	dw = b + T + bN
	dx = (dw - as) & 7
	if dx != 0 {
		goto bY
	}
	dC = as
	dD = bP
bZ:
	if 4294967288 < uint32(as-dw) {
		goto a
	}
	K = dC
	L = dD
b0:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*int32)(unsafe.Add(a, uint32(L))) = hE
	dE = 4
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	*(*int32)(unsafe.Add(a, uint32(L+dE))) = hF
	dF = 8
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(K+2))))
	*(*int32)(unsafe.Add(a, uint32(L+dF))) = hG
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(K+3))))
	*(*int32)(unsafe.Add(a, uint32(L+12))) = hH
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(K+dE))))
	*(*int32)(unsafe.Add(a, uint32(L+16))) = hI
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(K+5))))
	*(*int32)(unsafe.Add(a, uint32(L+20))) = hJ
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(K+6))))
	*(*int32)(unsafe.Add(a, uint32(L+24))) = hK
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(K+7))))
	*(*int32)(unsafe.Add(a, uint32(L+28))) = hL
	dG = K + dF
	if uint32(dG) < uint32(ds) {
		K = dG
		L = L + 32
		goto b0
	}
	goto a
bB:
	hi = *(*int32)(unsafe.Add(a, uint32(d+28)))
	c1 = hi
	goto bE
bC:
	c0 = 20
	goto bD
bF:
	hj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bI = hj
	goto bI
bG:
	c3 = 20
	goto bH
bL:
	bL = ap
	bM = bK
	dc = db
b1:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint16)(unsafe.Add(a, uint32(bM))) = uint16(ho)
	dd = bM + 2
	de = bL + 1
	df = dc + -1
	if df != 0 {
		bL = de
		bM = dd
		dc = df
		goto b1
	}
	dg = de
	dh = dd
	goto bM
N:
	if V != 2 {
		goto O
	}
	if am != 4 {
		goto O
	}
	if ah == 0 {
		goto b2
	}
	if W&64 != 0 {
		goto b3
	}
	dH = 28
b4:
	dI = d + dH
b5:
	dJ = 0
	if ag == dJ {
		goto b6
	}
	if U&64 != 0 {
		goto b7
	}
	dK = 28
b8:
	dL = l0 + dK
b9:
	dM = dI + dJ
	dN = 1
	aN = dL + 0
	dO = aN + b<<(uint(dN)%32)
	dP = aN + b&2147483644<<(uint(dN)%32)
	if uint32(dP) <= uint32(aN) {
		dT = dM
		bT = aN
		goto ca
	}
	at = dM
	au = aN
cb:
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	*(*int32)(unsafe.Add(a, uint32(at))) = hO
	dQ = 4
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(au+2))))
	*(*int32)(unsafe.Add(a, uint32(at+dQ))) = hP
	dR = 8
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(au+dQ))))
	*(*int32)(unsafe.Add(a, uint32(at+dR))) = hQ
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(au+6))))
	*(*int32)(unsafe.Add(a, uint32(at+12))) = hR
	dS = at + 16
	bS = au + dR
	if uint32(bS) < uint32(dP) {
		at = dS
		au = bS
		goto cb
	}
	dT = dS
	bT = bS
ca:
	if uint32(dO) <= uint32(bT) {
		goto a
	}
	bU = dT
	bV = bT
cc:
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	*(*int32)(unsafe.Add(a, uint32(bU))) = hS
	dU = bV + 2
	if uint32(dU) < uint32(dO) {
		bU = bU + 4
		bV = dU
		goto cc
	}
	goto a
bO:
	hx = *(*int32)(unsafe.Add(a, uint32(d+28)))
	do = hx
	goto bR
bP:
	dn = 20
	goto bQ
bS:
	hy = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bN = hy
	goto bV
bT:
	dq = 20
	goto bU
bY:
	bQ = as
	bR = bP
	dy = dx
cd:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	*(*int32)(unsafe.Add(a, uint32(bR))) = hD
	dz = bR + 4
	dA = bQ + 1
	dB = dy + -1
	if dB != 0 {
		bQ = dA
		bR = dz
		dy = dB
		goto cd
	}
	dC = dA
	dD = dz
	goto bZ
O:
	if V != 2 {
		goto P
	}
	if am != 1 {
		goto P
	}
	if ah == 0 {
		goto ce
	}
	if W&64 != 0 {
		goto cf
	}
	dV = 28
cg:
	dW = d + dV
ch:
	if ag == 0 {
		goto ci
	}
	if U&64 != 0 {
		goto cj
	}
	dX = 28
ck:
	dY = l0 + dX
cl:
	dZ = dW + T
	d0 = 1
	aO = dY + 0
	d1 = aO + b<<(uint(d0)%32)
	d2 = aO + b&2147483644<<(uint(d0)%32)
	if uint32(d2) <= uint32(aO) {
		d6 = dZ
		bX = aO
		goto cm
	}
	av = dZ
	aw = aO
cn:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(hV)
	d3 = 2
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(aw+d3))))
	*(*uint8)(unsafe.Add(a, uint32(av+1))) = uint8(hW)
	d4 = 4
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(aw+d4))))
	*(*uint8)(unsafe.Add(a, uint32(av+d3))) = uint8(hX)
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(aw+6))))
	*(*uint8)(unsafe.Add(a, uint32(av+3))) = uint8(hY)
	d5 = av + d4
	bW = aw + 8
	if uint32(bW) < uint32(d2) {
		av = d5
		aw = bW
		goto cn
	}
	d6 = d5
	bX = bW
cm:
	if uint32(d1) <= uint32(bX) {
		goto a
	}
	bY = d6
	bZ = bX
co:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(hZ)
	d7 = bZ + 2
	if uint32(d7) < uint32(d1) {
		bY = bY + 1
		bZ = d7
		goto co
	}
	goto a
b2:
	hM = *(*int32)(unsafe.Add(a, uint32(d+28)))
	dI = hM
	goto b5
b3:
	dH = 20
	goto b4
b6:
	hN = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dL = hN
	goto b9
b7:
	dK = 20
	goto b8
P:
	if V != 4 {
		goto Q
	}
	if am != 1 {
		goto Q
	}
	if ah == 0 {
		goto cp
	}
	if W&64 != 0 {
		goto cq
	}
	d8 = 28
cr:
	d9 = d + d8
cs:
	if ag == 0 {
		goto ct
	}
	if U&64 != 0 {
		goto cu
	}
	ea = 28
cv:
	eb = l0 + ea
cw:
	ec = d9 + T
	ed = 2
	aP = eb + 0
	ee = aP + b<<(uint(ed)%32)
	ef = aP + b&1073741820<<(uint(ed)%32)
	if uint32(ef) <= uint32(aP) {
		ei = ec
		b1 = aP
		goto cx
	}
	ax = ec
	ay = aP
cy:
	h2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(h2)
	eg = 4
	h3 = *(*int32)(unsafe.Add(a, uint32(ay+eg)))
	*(*uint8)(unsafe.Add(a, uint32(ax+1))) = uint8(h3)
	h4 = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	*(*uint8)(unsafe.Add(a, uint32(ax+2))) = uint8(h4)
	h5 = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	*(*uint8)(unsafe.Add(a, uint32(ax+3))) = uint8(h5)
	eh = ax + eg
	b0 = ay + 16
	if uint32(b0) < uint32(ef) {
		ax = eh
		ay = b0
		goto cy
	}
	ei = eh
	b1 = b0
cx:
	if uint32(ee) <= uint32(b1) {
		goto a
	}
	b2 = ei
	b3 = b1
cz:
	h6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(h6)
	ej = b3 + 4
	if uint32(ej) < uint32(ee) {
		b2 = b2 + 1
		b3 = ej
		goto cz
	}
	goto a
ce:
	hT = *(*int32)(unsafe.Add(a, uint32(d+28)))
	dW = hT
	goto ch
cf:
	dV = 20
	goto cg
ci:
	hU = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dY = hU
	goto cl
cj:
	dX = 20
	goto ck
Q:
	if ah == 0 {
		goto cA
	}
	if W&64 != 0 {
		goto cB
	}
	ek = 28
cC:
	el = d + ek
cD:
	em = 0
	if ag == em {
		goto cE
	}
	if U&64 != 0 {
		goto cF
	}
	en = 28
cG:
	eo = l0 + en
cH:
	ep = el + em
	eq = 2
	aQ = eo + 0
	er = aQ + b<<(uint(eq)%32)
	es = aQ + b&1073741820<<(uint(eq)%32)
	if uint32(es) <= uint32(aQ) {
		ew = ep
		b5 = aQ
		goto cI
	}
	az = ep
	aA = aQ
cJ:
	h9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(h9)
	et = 4
	ia = *(*int32)(unsafe.Add(a, uint32(aA+et)))
	*(*uint16)(unsafe.Add(a, uint32(az+2))) = uint16(ia)
	eu = 8
	ib = *(*int32)(unsafe.Add(a, uint32(aA+eu)))
	*(*uint16)(unsafe.Add(a, uint32(az+et))) = uint16(ib)
	ic = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	*(*uint16)(unsafe.Add(a, uint32(az+6))) = uint16(ic)
	ev = az + eu
	b4 = aA + 16
	if uint32(b4) < uint32(es) {
		az = ev
		aA = b4
		goto cJ
	}
	ew = ev
	b5 = b4
cI:
	if uint32(er) <= uint32(b5) {
		goto a
	}
	b6 = ew
	b7 = b5
cK:
	id = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*uint16)(unsafe.Add(a, uint32(b6))) = uint16(id)
	ex = b7 + 4
	if uint32(ex) < uint32(er) {
		b6 = b6 + 2
		b7 = ex
		goto cK
	}
	goto a
cp:
	h0 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	d9 = h0
	goto cs
cq:
	d8 = 20
	goto cr
ct:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	eb = h1
	goto cw
cu:
	ea = 20
	goto cv
cA:
	h7 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	el = h7
	goto cD
cB:
	ek = 20
	goto cC
cE:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	eo = h8
	goto cH
cF:
	en = 20
	goto cG
aF:
	ez = Fn3152(m, y, S, c, f)
	a = m.M
	if ez != 0 {
		B = ez
		a0 = 1
		goto aG
	}
	ae = 0
	goto g
cL:
	ae = 0
	goto g
a7:
	eA = Fn3152(m, y, S, c, f)
	a = m.M
	if eA == 0 {
		goto cL
	}
	p = eA
	X = 1
	goto a8
v:
	if aR < 1 {
		a2 = p
		a3 = X
		goto l
	}
	eE = 0
	if eE < aR {
		goto cM
	}
	eF = eE
cN:
	z = eF
	goto t
bc:
	ij = Fn3155(m, i, b, p, c, v, 0)
	a = m.M
	aR = ij
	goto v
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	if b < 0 {
		a2 = p
		a3 = X
		goto l
	}
	if c != 0 {
		goto cO
	}
	if uint32(b) < uint32(v) {
		goto cP
	}
	eD = v
cQ:
	z = eD
	goto t
a9:
	if b < 0 {
		a2 = p
		a3 = X
		goto l
	}
	if c != 0 {
		goto cR
	}
	if uint32(b) < uint32(v) {
		goto cS
	}
	eC = v
cT:
	z = eC
	goto t
bd:
	eB = b + 1
	goto be
cR:
	ih = Fn3153(m, i, b, p, c, v, 0)
	a = m.M
	aR = ih
	goto v
cS:
	eC = b + 1
	goto cT
cO:
	ii = Fn3154(m, i, b, p, c, v, 0)
	a = m.M
	aR = ii
	goto v
cP:
	eD = b + 1
	goto cQ
cM:
	eF = aR
	goto cN
bf:
	if !(uint32(f) < uint32(l)) {
		eI = 0
		n = i
		g = p
		w = u
		e = f
		N = eI
		O = X
		P = eI
		goto H
	}
	b8 = Fn3152(m, f, i, b, l)
	a = m.M
	if b8 == 0 {
		bA = p
		bB = u
		bC = 0
		bD = X
		goto n
	}
	if uint32(f) <= uint32(y) {
		b9 = p
		goto R
	}
	Fn2365(m, p)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if eJ&32 == 0 {
		goto cU
	}
	if eJ&64 != 0 {
		goto cV
	}
	eK = 28
cW:
	b9 = l1 + eK
R:
	ca = 0
	eL = Fn3152(m, y, b9, c, l)
	a = m.M
	if eL == ca {
		gL = b8
		gM = ca
		goto D
	}
	eM = 1
	n = b8
	g = eL
	w = u
	e = l
	N = ca
	O = eM
	P = eM
	goto H
cU:
	ik = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	b9 = ik
	goto R
cV:
	eK = 20
	goto cW
I:
	iD = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, iD, 16900458)
	a = m.M
	by = n
	a9 = g
	ba = w
	bb = N
	bc = O
	bz = P
	goto o
bh:
	im = base.I32_div_u_s(int32(2147483647), e)
	if im < A {
		goto I
	}
	if A != 0 {
		goto cX
	}
	h = 20275416
e:
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = h
	if h == 0 {
		by = n
		a9 = g
		ba = w
		bb = N
		bc = O
		bz = P
		goto o
	}
	eU = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if eU&32 == 0 {
		goto cY
	}
	if eU&64 != 0 {
		goto cZ
	}
	eV = 28
c0:
	Z = h + eV
c1:
	eW = 0
	if eW < c {
		goto c2
	}
	if z < 1 {
		fI = 0
		cj = eW
		goto c3
	}
	aC = e * x
	iy = base.B2i32(aC == 0)
	if aC == 0 {
		goto c4
	}
	base.MemoryCopy(m, Z, w, aC)
c4:
	if z != 1 {
		goto c5
	}
	fG = 0
	fH = x
c6:
	fI = fH * e
	cj = fG
c3:
	fJ = (b - cj) * e
	if fJ == 0 {
		Y = h
		C = n
		D = g
		E = w
		F = N
		G = O
		H = P
		goto b
	}
	base.MemoryCopy(m, Z+fI, n+cj*e, fJ)
	Y = h
	C = n
	D = g
	E = w
	F = N
	G = O
	H = P
	goto b
cX:
	if 128 <= uint32(j) {
		goto c7
	}
	eO = 1
	aS = 20
	bm = eO
	bn = 0
	bo = 64
	aB = eO
w:
	if -1 < A {
		goto c8
	}
	in = 0
	io = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, io, 16786371)
	a = m.M
	h = in
	goto e
c9:
	iv = 0
	iw = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, iw, 16786321)
	a = m.M
	h = iv
	goto e
c7:
	cb = 28
	if !(256 <= uint32(j)) {
		eP = 1
		eQ = 0
		aS = cb
		bm = eP
		bn = eQ
		bo = eQ
		aB = eP
		goto w
	}
	if !(65536 <= uint32(j)) {
		eR = 0
		aS = cb
		bm = eR
		bn = 1
		bo = eR
		aB = 2
		goto w
	}
	if 1114112 <= uint32(j) {
		goto c9
	}
	cc = 0
	aS = cb
	bm = cc
	bn = cc
	bo = cc
	aB = 4
	goto w
c8:
	if !(uint32(A) < uint32(int32(uint32(aS^2147483647)>>(uint(base.I32_ctz(aB))%32)))) {
		ip = Fn4137(m)
		a = m.M
		h = ip
		goto e
	}
	q = Fn2372(m, aS+aB*(A+1))
	a = m.M
	if q == 0 {
		iq = Fn4137(m)
		a = m.M
		h = iq
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20225472
	eS = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < eS {
		goto da
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = eS + 1
da:
	Fn2197(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = A
	eT = q + 16
	ir = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ir&-256 | aB<<2 | bo | 32
	if !(127 < uint32(j)) {
		is = 0
		*(*uint8)(unsafe.Add(a, uint32(q+20+A))) = uint8(is)
		h = q
		goto e
	}
	cd = q + 28
	if bm != 0 {
		it = 0
		*(*uint8)(unsafe.Add(a, uint32(cd+A))) = uint8(it)
		*(*int64)(unsafe.Add(a, uint32(q+20))) = 0
		h = q
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(q+20))) = 0
	if bn != 0 {
		iu = 0
		*(*uint16)(unsafe.Add(a, uint32(cd+A<<1))) = uint16(iu)
		h = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(cd+A<<2))) = 0
	h = q
	goto e
cY:
	ix = *(*int32)(unsafe.Add(a, uint32(h+28)))
	Z = ix
	goto c1
cZ:
	eV = 20
	goto c0
c5:
	cg = Z
	ch = n
	fB = 0
	fC = x
db:
	if e == 0 {
		goto dc
	}
	base.MemoryCopy(m, cg+aC, ch, e)
dc:
	fD = cg + e*(x+1)
	if aC == 0 {
		goto dd
	}
	base.MemoryCopy(m, fD, w, aC)
dd:
	fE = 1
	fF = fC + x + fE
	ci = fB + fE
	if z+-1 != ci {
		cg = fD
		ch = ch + e
		fB = ci
		fC = fF
		goto db
	}
	fG = ci
	fH = fF
	goto c6
c2:
	if 1 <= z {
		goto de
	}
	eX = 0
	ak = eX
	aZ = eX
p:
	if b <= ak {
		Y = h
		C = n
		D = g
		E = w
		F = N
		G = O
		H = P
		goto b
	}
	fA = (b - ak) * e
	if fA == 0 {
		Y = h
		C = n
		D = g
		E = w
		F = N
		G = O
		H = P
		goto b
	}
	base.MemoryCopy(m, Z+aZ*e, n+ak*e, fA)
	Y = h
	C = n
	D = g
	E = w
	F = N
	G = O
	H = P
	goto b
de:
	if 0 < x {
		goto df
	}
	eY = 0
	r = eY
	aT = eY
	eZ = z
dg:
	aU = n + r*e
	bp = b - r
	switch e + -1 {
	default:
	case 1:
		goto dh
	case 2:
		goto di
	case 3:
		goto dj
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if iz&64 == 0 {
		goto S
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if iA&64 == 0 {
		goto S
	}
	if c == 0 {
		aV = r
		goto j
	}
	e0 = 0
	e1 = Fn3158(m, aU, bp, g, c, 1)
	a = m.M
	if e1 < e0 {
		goto dk
	}
	e2 = r
dl:
	ai = e2 + e1
x:
	if ai == -1 {
		ak = r
		aZ = aT
		goto p
	}
	if ai <= r {
		ce = aT
		goto dm
	}
	fc = ai - r
	fd = fc * e
	if fd == 0 {
		goto dn
	}
	base.MemoryCopy(m, Z+aT*e, aU, fd)
dn:
	ce = fc + aT
dm:
	fe = ai + c
	ff = eZ + -1
	if 0 < ff {
		r = fe
		aT = ce
		eZ = ff
		goto dg
	}
	ak = fe
	aZ = ce
	goto p
df:
	fg = e * x
	fh = 0
	s = fh
	aW = fh
	fi = z
do:
	aX = n + s*e
	bq = b - s
	switch e + -1 {
	default:
	case 1:
		goto dp
	case 2:
		goto dq
	case 3:
		goto dr
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if iB&64 == 0 {
		goto T
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if iC&64 == 0 {
		goto T
	}
	if c == 0 {
		aY = s
		goto k
	}
	fj = 0
	fk = Fn3158(m, aX, bq, g, c, 1)
	a = m.M
	if fk < fj {
		goto ds
	}
	fl = s
dt:
	aj = fl + fk
y:
	if aj == -1 {
		ak = s
		aZ = aW
		goto p
	}
	if aj <= s {
		cf = aW
		goto du
	}
	fv = aj - s
	fw = fv * e
	if fw == 0 {
		goto dv
	}
	base.MemoryCopy(m, Z+aW*e, aX, fw)
dv:
	cf = fv + aW
du:
	if fg == 0 {
		goto dw
	}
	base.MemoryCopy(m, Z+cf*e, w, fg)
dw:
	fx = aj + c
	fy = cf + x
	fz = fi + -1
	if 0 < fz {
		s = fx
		aW = fy
		fi = fz
		goto do
	}
	ak = fx
	aZ = fy
	goto p
di:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ai = aV
	goto x
dj:
	if c == 0 {
		aV = r
		goto j
	}
	e9 = 0
	fa = Fn3154(m, aU, bp, g, c, -1, 1)
	a = m.M
	if fa < e9 {
		goto dx
	}
	fb = r
dy:
	aV = fb + fa
	goto j
dh:
	if c == 0 {
		aV = r
		goto j
	}
	e6 = 0
	e7 = Fn3153(m, aU, bp, g, c, -1, 1)
	a = m.M
	if e7 < e6 {
		goto dz
	}
	e8 = r
dA:
	ai = e8 + e7
	goto x
S:
	if c == 0 {
		aV = r
		goto j
	}
	e3 = 0
	e4 = Fn3155(m, aU, bp, g, c, -1, 1)
	a = m.M
	if e4 < e3 {
		goto dB
	}
	e5 = r
dC:
	ai = e5 + e4
	goto x
dk:
	e2 = e0
	goto dl
dB:
	e5 = e3
	goto dC
dz:
	e8 = e6
	goto dA
dx:
	fb = e9
	goto dy
dq:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aj = aY
	goto y
dr:
	if c == 0 {
		aY = s
		goto k
	}
	fs = 0
	ft = Fn3154(m, aX, bq, g, c, -1, 1)
	a = m.M
	if ft < fs {
		goto dD
	}
	fu = s
dE:
	aY = fu + ft
	goto k
dp:
	if c == 0 {
		aY = s
		goto k
	}
	fp = 0
	fq = Fn3153(m, aX, bq, g, c, -1, 1)
	a = m.M
	if fq < fp {
		goto dF
	}
	fr = s
dG:
	aj = fr + fq
	goto y
T:
	if c == 0 {
		aY = s
		goto k
	}
	fm = 0
	fn = Fn3155(m, aX, bq, g, c, -1, 1)
	a = m.M
	if fn < fm {
		goto dH
	}
	fo = s
dI:
	aj = fo + fn
	goto y
ds:
	fl = fj
	goto dt
dH:
	fo = fm
	goto dI
dF:
	fr = fp
	goto dG
dD:
	fu = fs
	goto dE
aI:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = a1
	goto q
aJ:
	if c == 0 {
		a1 = aa
		goto h
	}
	fT = 0
	fU = Fn3154(m, i, b, B, c, -1, 1)
	a = m.M
	if fU < fT {
		goto dJ
	}
	fV = aa
dK:
	a1 = fV + fU
	goto h
aH:
	if c == 0 {
		a1 = aa
		goto h
	}
	fQ = 0
	fR = Fn3153(m, i, b, B, c, -1, 1)
	a = m.M
	if fR < fQ {
		goto dL
	}
	fS = aa
dM:
	aD = fS + fR
	goto q
A:
	if c == 0 {
		a1 = aa
		goto h
	}
	fN = 0
	fO = Fn3155(m, i, b, B, c, -1, 1)
	a = m.M
	if fO < fN {
		goto dN
	}
	fP = aa
dO:
	aD = fP + fO
	goto q
aK:
	fM = fK
	goto aL
dN:
	fP = fN
	goto dO
dL:
	fS = fQ
	goto dM
dJ:
	fV = fT
	goto dK
aN:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(fW+87))))
	if iG&16 != 0 {
		goto dP
	}
	Fn4147(m, 16960939, 2441)
	a = m.M
	a5 = 0
	goto m
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = fX + 1
	a5 = l0
	goto m
dP:
	fY = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if fZ&64 != 0 {
		f4 = 127
		goto dQ
	}
	f0 = 2
	f1 = int32(uint32(fZ)>>(uint(f0)%32)) & 7
	if f1 == f0 {
		goto dR
	}
	f2 = 1114111
dS:
	if f1 == 1 {
		goto dT
	}
	f3 = f2
dU:
	f4 = f3
dQ:
	a4 = Fn3042(m, fY, f4)
	a = m.M
	if a4 != 0 {
		goto dV
	}
	a5 = 0
	goto m
dR:
	f2 = 65535
	goto dS
dT:
	f3 = 255
	goto dU
dV:
	f5 = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	if f5&32 == 0 {
		goto dW
	}
	if f5&64 != 0 {
		goto dX
	}
	f6 = 28
dY:
	f7 = a4 + f6
dZ:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ck&32 == 0 {
		goto d0
	}
	if ck&64 != 0 {
		goto d1
	}
	f8 = 28
d2:
	f9 = l0 + f8
d3:
	ga = int32(uint32(ck)>>2) & 7 * fY
	if ga == 0 {
		goto d4
	}
	base.MemoryCopy(m, f7, f9, ga)
d4:
	a5 = a4
	goto m
dW:
	iH = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	f7 = iH
	goto dZ
dX:
	f6 = 20
	goto dY
d0:
	iI = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f9 = iI
	goto d3
d1:
	f8 = 20
	goto d2
aS:
	if !(uint32(f) < uint32(l)) {
		gd = 0
		ab = i
		Q = B
		ac = u
		ad = f
		aE = gd
		aF = a0
		aG = gd
		goto F
	}
	if uint32(f) <= uint32(y) {
		cl = B
		goto U
	}
	Fn2365(m, B)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ge&32 == 0 {
		goto d5
	}
	if ge&64 != 0 {
		goto d6
	}
	gf = 28
d7:
	cl = l1 + gf
U:
	cm = Fn3152(m, f, i, b, l)
	a = m.M
	if cm != 0 {
		goto d8
	}
	ae = 0
	goto g
d5:
	iJ = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	cl = iJ
	goto U
d6:
	gf = 20
	goto d7
d8:
	cn = 0
	gg = Fn3152(m, y, cl, c, l)
	a = m.M
	if gg == cn {
		gL = cm
		gM = cn
		goto D
	}
	gh = 1
	ab = cm
	Q = gg
	ac = u
	ad = l
	aE = cn
	aF = gh
	aG = gh
	goto F
aT:
	if 128 <= uint32(j) {
		goto d9
	}
	gi = 1
	a6 = 20
	br = gi
	bs = 0
	bt = 64
	aH = gi
z:
	if -1 < b {
		goto ea
	}
	iK = 0
	iL = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, iL, 16786371)
	a = m.M
	k = iK
	goto c
eb:
	iS = 0
	iT = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, iT, 16786321)
	a = m.M
	k = iS
	goto c
d9:
	co = 28
	if !(256 <= uint32(j)) {
		gj = 1
		gk = 0
		a6 = co
		br = gj
		bs = gk
		bt = gk
		aH = gj
		goto z
	}
	if !(65536 <= uint32(j)) {
		gl = 0
		a6 = co
		br = gl
		bs = 1
		bt = gl
		aH = 2
		goto z
	}
	if 1114112 <= uint32(j) {
		goto eb
	}
	cp = 0
	a6 = co
	br = cp
	bs = cp
	bt = cp
	aH = 4
	goto z
ea:
	if !(uint32(b) < uint32(int32(uint32(a6^2147483647)>>(uint(base.I32_ctz(aH))%32)))) {
		iM = Fn4137(m)
		a = m.M
		k = iM
		goto c
	}
	t = Fn2372(m, a6+aH*(b+1))
	a = m.M
	if t == 0 {
		iN = Fn4137(m)
		a = m.M
		k = iN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20225472
	gm = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < gm {
		goto ec
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = gm + 1
ec:
	Fn2197(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(t+8))) = b
	gn = t + 16
	iO = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = iO&-256 | aH<<2 | bt | 32
	if !(127 < uint32(j)) {
		iP = 0
		*(*uint8)(unsafe.Add(a, uint32(t+20+b))) = uint8(iP)
		k = t
		goto c
	}
	cq = t + 28
	if br != 0 {
		iQ = 0
		*(*uint8)(unsafe.Add(a, uint32(cq+b))) = uint8(iQ)
		*(*int64)(unsafe.Add(a, uint32(t+20))) = 0
		k = t
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(t+20))) = 0
	if bs != 0 {
		iR = 0
		*(*uint16)(unsafe.Add(a, uint32(cq+b<<1))) = uint16(iR)
		k = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(cq+b<<2))) = 0
	k = t
	goto c
aU:
	iU = *(*int32)(unsafe.Add(a, uint32(k+28)))
	bu = iU
	goto aX
aV:
	gq = 20
	goto aW
a2:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aI = a8
	goto s
a3:
	if c == 0 {
		a8 = R
		goto i
	}
	gD = 0
	gE = Fn3154(m, bv, bw, Q, c, -1, 1)
	a = m.M
	if gE < gD {
		goto ed
	}
	gF = R
ee:
	a8 = gF + gE
	goto i
a1:
	if c == 0 {
		a8 = R
		goto i
	}
	gA = 0
	gB = Fn3153(m, bv, bw, Q, c, -1, 1)
	a = m.M
	if gB < gA {
		goto ef
	}
	gC = R
eg:
	aI = gC + gB
	goto s
G:
	if c == 0 {
		a8 = R
		goto i
	}
	gx = 0
	gy = Fn3155(m, bv, bw, Q, c, -1, 1)
	a = m.M
	if gy < gx {
		goto eh
	}
	gz = R
ei:
	aI = gz + gy
	goto s
a4:
	gw = gu
	goto a5
eh:
	gz = gx
	goto ei
ef:
	gC = gA
	goto eg
ed:
	gF = gD
	goto ee
}
func Fn3673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, c4, b, c5, aY, c6, c7, c8, aZ, L, c9, da, db, dc, ak, u int32
	var dd, de, W, X, df, dg, a0, a1, al, G, a2, a3, Y, a4, a5, Z int32
	var dh, di, am, a6, a7, a8, a9, ba, bb, an, bc, dj, bd, dk, be, f int32
	var bf, c, j, k, dl, dm, dn, do, bg, dp, bh, ao, dq, dr, ap, ds int32
	var bi, dt, du, bj, dv, bk, aq, dw, dx, ar, e, as, bl, bm, bn, dy int32
	var dz, dA, bo, bp, bq, aa, ab, dB, dC, br, n, bs, bt, bu, dD, bv int32
	var bw, bx, by, bz, at, bA, dE, bB, dF, x, bC, N, bD, bE, au, bF int32
	var bG, bH, dG, av, bI, dH, aw, bJ, bK, ax, bL, dI, d, H, dJ, dK int32
	var dL, O, ay, bM, bN, dM, dN, az, P, ac, bO, bP, bQ, bR, g, bS int32
	var dO, dP, dQ, dR, dS, ad, bT, bU, y, bV, bW, aA, aB, Q, aC, bX int32
	var bY, l, bZ, b0, dT, v, b1, aD, A, dU, R, aE, dV, dW, dX, dY int32
	var aF, dZ, b2, b3, I, d0, b4, b5, d1, b6, d2, b7, b8, d3, b9, ca int32
	var cb, cc, d4, B, aG, aH, d5, d6, d7, S, cd, d8, d9, ea, C, ae int32
	var ce, w, aI, eb, D, aJ, cf, aK, cg, ec, ch, aL, ci, aM, cj, aN int32
	var ck, ed, cl, aO, cm, ee, ef, J, cn, E, af, ag, co, cp, cq, o int32
	var T, aP, eg, eh, cr, ei, ah, ai, ej, ek, cs, z, ct, cu, cv, cw int32
	var cx, aQ, cy, el, cz, em, cA, en, aR, aS, cB, cC, h, aT, eo, cD int32
	var ep, aU, eq, er, es, et, cE, eu, ev, ew, U, ex, K, V, ey, cF int32
	var cG, cH, cI, ez, eA, i, eB, eC, eD, r, aV, cJ, aW, eE, eF, cK int32
	var cL, cM, eG, eH, cN, cO, cP, cQ, cR, p, cS, cT, F, cU, cV, q int32
	var s, aj, cW, cX, cY, cZ, c0, c1, c2, c3, t int32
	_, _, _, _ = d3, ew, eF, eH
	aX = 0
	c4 = m.G0
	b = c4 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	if 1 < l2 {
		goto S
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, c5, 16806681)
	a = m.M
	t = aX
a:
	m.G0 = b + 64
	return t
S:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if c6 != 20184656 {
		c7 = 0
		c8 = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, c8, 16880369)
		a = m.M
		t = c7
		goto a
	}
	aZ = 4
	L = *(*int32)(unsafe.Add(a, uint32(l1+aZ)))
	c9 = *(*int32)(unsafe.Add(a, uint32(L+aZ)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9+87))))
	if da&16 == 0 {
		db = 0
		dc = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, dc, 16902541)
		a = m.M
		t = db
		goto a
	}
	ak = l1 + 8
	u = l2 + -2
	if u != 0 {
		goto T
	}
	f = 20309452
y:
	if f == 0 {
		t = 0
		goto a
	}
	if u == 0 {
		goto U
	}
	bf = 0
	c = bf
	j = bf
V:
	k = *(*int32)(unsafe.Add(a, uint32(ak+j<<2)))
	dl = *(*int32)(unsafe.Add(a, uint32(k+4)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+84)))
	if -1 < dm {
		goto W
	}
	if c != 0 {
		goto X
	}
	g = 0
d:
	bS = j + 1
	if bS != u {
		c = g
		j = bS
		goto V
	}
	if g == 0 {
		Q = f
		goto m
	}
	if g == 0 {
		goto Y
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(dO+87))))
	if dP&2 != 0 {
		goto Z
	}
Y:
	Fn4147(m, 16960581, 3284)
	a = m.M
	ad = 0
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		Q = ad
		goto m
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		Q = ad
		goto m
	}
	aA = g
	aB = ad
z:
	Fn2144(m, aA)
	a = m.M
	Q = aB
m:
	if Q != 0 {
		l = Q
		goto A
	}
g:
	aC = 0
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		t = aC
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		t = aC
		goto a
	}
	Fn2144(m, f)
	a = m.M
	t = aC
	goto a
T:
	if -1 < u {
		goto ab
	}
	Fn4147(m, 16960884, 40)
	a = m.M
B:
	be = 0
ac:
	f = be
	goto y
C:
	a2 = 0
	a3 = u
	Y = a2
	a4 = a2
ad:
	a5 = 1
	Z = *(*int32)(unsafe.Add(a, uint32(ak+Y)))
	if a4&a5 != 0 {
		am = a5
		goto ae
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh+85))))
	am = int32(uint32(di&64) >> 6)
ae:
	a6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a6 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a6 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(G+Y+16))) = Z
	a7 = a3 + -1
	if a7 != 0 {
		a3 = a7
		Y = Y + 4
		a4 = am
		goto ad
	}
	if am == 0 {
		be = G
		goto ac
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[3]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+3836)))
	ba = a9 + 4
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	an = G + -8
	*(*int32)(unsafe.Add(a, uint32(bb))) = an
	bc = G + -4
	dj = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb | dj&3
	bd = a8 + 3824
	dk = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = dk + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = a9
	*(*int32)(unsafe.Add(a, uint32(ba))) = an
	f = G
	goto y
D:
	*(*int32)(unsafe.Add(a, uint32(al+12))) = -1
	G = al
	goto C
ab:
	if 20 < uint32(u) {
		goto ag
	}
	dd = 0
	de = *(*int32)(unsafe.Add(a, _consts[3]))
	W = de + u<<3
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	if X == dd {
		goto E
	}
	df = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[13]))) = df
	dg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14]))) = dg + -1
	Fn2197(m, X)
	a = m.M
	al = X
	goto D
ah:
	a1 = Fn4137(m)
	a = m.M
	if a1 != 0 {
		G = a1
		goto C
	}
	goto B
E:
	a0 = Fn4222(m, 20216096, u)
	a = m.M
	if a0 != 0 {
		al = a0
		goto D
	}
	goto B
ag:
	if 536870907 < uint32(u) {
		goto ah
	}
	goto E
A:
	if l3 != 0 {
		goto ai
	}
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ
	aH = bZ
aj:
	d5 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if d5 != 0 {
		goto ak
	}
	S = 20217284
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	cd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cd {
		C = aH
		ae = S
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cd + 1
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C = aH
	ae = d8
F:
	ce = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if ce < 1 {
		E = ae
		goto n
	}
	w = ae
	aI = 0
am:
	eb = *(*int32)(unsafe.Add(a, uint32(l+16+aI<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(eb+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(w+172)))
	if aJ == 0 {
		goto an
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if cf < 1 {
		goto o
	}
	aK = aJ + 16
	cg = cf
ao:
	ec = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ec == D {
		J = w
		goto h
	}
	ch = cg + -1
	if ch == 0 {
		goto o
	}
	aK = aK + 4
	cg = ch
	goto ao
e:
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bV {
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bW
	if bW != 0 {
		goto g
	}
	aA = y
	aB = 0
	goto z
U:
	l = f
	goto A
W:
	ds = Fn2158(m, k, 20279968, b+44)
	a = m.M
	if ds < 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bi != 0 {
		goto ap
	}
	if c != 0 {
		goto aq
	}
	g = 0
	goto d
X:
	if k == 0 {
		goto G
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+4)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+84)))
	if do&33554432 == 0 {
		goto G
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bg + 1
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bh = c + 8
	ao = *(*int32)(unsafe.Add(a, uint32(bh)))
	if dp <= ao {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ao + 1
	dq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dq+ao<<2))) = k
	ap = 0
H:
	if 0 <= ap {
		g = c
		goto d
	}
	y = c
	goto e
G:
	Fn4147(m, 16960581, 569)
	a = m.M
	ap = -1
	goto H
as:
	dr = Fn1566(m, c, k)
	a = m.M
	ap = dr
	goto H
at:
	if c != 0 {
		d = c
		goto p
	}
	if -1 < j {
		goto au
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	x = 0
I:
	if x == 0 {
		goto av
	}
	if j == 0 {
		d = x
		goto p
	}
	if j == 1 {
		bJ = 0
		goto aw
	}
	bC = 0
	N = bC
	bD = bC
ax:
	bE = l1 + N
	au = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bF + 1
ay:
	bG = 12
	bH = x + bG
	dG = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(dG+N))) = au
	av = *(*int32)(unsafe.Add(a, uint32(bE+bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bI {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bI + 1
az:
	dH = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(dH+N+4))) = av
	aw = bD + 2
	if j&-2 != aw {
		N = N + 8
		bD = aw
		goto ax
	}
	if j&1 == 0 {
		d = x
		goto p
	}
	bJ = aw
aw:
	bK = bJ << 2
	ax = *(*int32)(unsafe.Add(a, uint32(ak+bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bL {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bL + 1
aA:
	dI = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(dI+bK))) = ax
	d = x
p:
	H = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+87))))
	if dK&2 != 0 {
		goto aB
	}
	Fn4147(m, 16960581, 1095)
	a = m.M
	P = -1
k:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < P {
		goto aC
	}
	if 1073741823 < ac {
		y = d
		goto e
	}
	bO = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	if bO != 0 {
		y = d
		goto e
	}
	Fn2144(m, e)
	a = m.M
	y = d
	goto e
i:
	if c != 0 {
		y = c
		goto e
	}
	goto g
ap:
	e = Fn862(m, bi, f)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bm
	if bm != 0 {
		goto J
	}
	Fn2144(m, as)
	a = m.M
J:
	if e == 0 {
		goto i
	}
	bn = 4
	dy = *(*int32)(unsafe.Add(a, uint32(e+bn)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+87))))
	if dz&bn != 0 {
		goto at
	}
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, dA, 16924510)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
	goto i
aq:
	if k == 0 {
		goto K
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+4)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+84)))
	if du&33554432 == 0 {
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bj + 1
aD:
	dv = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bk = c + 8
	aq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if dv <= aq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = aq + 1
	dw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(dw+aq<<2))) = k
	ar = 0
L:
	if ar < 0 {
		y = c
		goto e
	}
	g = c
	goto d
K:
	Fn4147(m, 16960581, 569)
	a = m.M
	ar = -1
	goto L
aE:
	dx = Fn1566(m, c, k)
	a = m.M
	ar = dx
	goto L
aC:
	if 1073741823 < ac {
		g = d
		goto d
	}
	bR = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		g = d
		goto d
	}
	Fn2144(m, e)
	a = m.M
	g = d
	goto d
av:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto g
	}
	aA = e
	aB = 0
	goto z
au:
	bq = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	if ab == bq {
		goto aF
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4]))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5]))) = dC + -1
	Fn2197(m, ab)
	a = m.M
	n = ab
aG:
	if j != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
aI:
	bw = *(*int32)(unsafe.Add(a, _consts[3]))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+3836)))
	by = bx + 4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	at = n + -8
	*(*int32)(unsafe.Add(a, uint32(bz))) = at
	bA = n + -4
	dE = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz | dE&3
	*(*int32)(unsafe.Add(a, uint32(n+16))) = j
	*(*int32)(unsafe.Add(a, uint32(n+8))) = j
	bB = bw + 3824
	dF = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dF + 1
	*(*int32)(unsafe.Add(a, uint32(at))) = bx
	*(*int32)(unsafe.Add(a, uint32(by))) = at
	x = n
	goto I
M:
	x = bv
	goto I
aF:
	br = Fn4220(m, 20187664)
	a = m.M
	if br == 0 {
		bv = bq
		goto M
	}
	n = br
	goto aG
aH:
	bs = Fn2363(m, j, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = bs
	if bs != 0 {
		goto aI
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto N
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto N
	}
	Fn2144(m, n)
	a = m.M
N:
	dD = Fn4137(m)
	a = m.M
	bv = dD
	goto M
aB:
	if d != e {
		goto aJ
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	O = Fn1569(m, d, 0, dL)
	a = m.M
	if O != 0 {
		goto aK
	}
	P = -1
	goto k
q:
	P = az
	goto k
aJ:
	if e != 0 {
		goto aL
	}
	dM = Fn1574(m, d, H, H, 0)
	a = m.M
	P = dM
	goto k
aK:
	ay = Fn1574(m, d, H, H, O)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		az = ay
		goto q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		az = ay
		goto q
	}
	Fn2144(m, O)
	a = m.M
	P = ay
	goto k
aL:
	dN = Fn1574(m, d, H, H, e)
	a = m.M
	az = dN
	goto q
Z:
	dQ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	dR = *(*int32)(unsafe.Add(a, uint32(g+8)))
	dS = Fn2575(m, dQ, dR)
	a = m.M
	ad = dS
	goto aa
b:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aj == 0 {
		goto r
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cW {
		goto r
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cX
	if cX != 0 {
		goto r
	}
	Fn2144(m, aj)
	a = m.M
r:
	if q == 0 {
		goto s
	}
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto s
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto s
	}
	Fn2144(m, q)
	a = m.M
s:
	if l == f {
		goto t
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto t
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	if c1 != 0 {
		goto t
	}
	Fn2144(m, f)
	a = m.M
t:
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		t = s
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	if c3 != 0 {
		t = s
		goto a
	}
	Fn2144(m, l)
	a = m.M
	t = s
	goto a
j:
	aP = 0
	eg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eh = Fn2158(m, eg, 20280532, b+60)
	a = m.M
	if eh < aP {
		q = o
		s = aP
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cr != 0 {
		goto aM
	}
	ei = 0
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
	if ai == ei {
		goto aN
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36]))) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[37]))) = ek + -1
	Fn2197(m, ai)
	a = m.M
	z = ai
aO:
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[3]))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+3836)))
	cw = cv + 4
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aQ = z + -8
	*(*int32)(unsafe.Add(a, uint32(cx))) = aQ
	cy = z + -4
	el = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cx | el&3
	*(*int32)(unsafe.Add(a, uint32(z+28))) = ct
	*(*int32)(unsafe.Add(a, uint32(z+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(z+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(z+8))) = ct
	cz = cu + 3824
	em = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = em + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cv
	*(*int32)(unsafe.Add(a, uint32(cw))) = aQ
	cA = z
aP:
	h = cA
u:
	if h == 0 {
		q = o
		s = aP
		goto b
	}
	aT = 0
	if h == aT {
		aU = aT
		goto O
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cD = *(*int32)(unsafe.Add(a, uint32(eo+56)))
	if cD == 0 {
		aU = aT
		goto O
	}
	ep = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	aU = base.B2i32(ep != 0)
O:
	if aU != 0 {
		goto aQ
	}
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[1]))
	if T != 0 {
		cE = 16997241
		goto aR
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+56))
	et = *(*int32)(unsafe.Add(a, uint32(es+12)))
	cE = et
aR:
	eu = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(b))) = cE
	ew = Fn4103(m, er, 16850234, b)
	a = m.M
	F = eq
l:
	cU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cU {
		q = o
		s = F
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cV
	if cV != 0 {
		q = o
		s = F
		goto b
	}
	Fn2144(m, h)
	a = m.M
	q = o
	s = F
	goto b
aS:
	d9 = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+84)))
	if -1 < ea {
		o = v
		T = 1
		goto j
	}
	C = v
	ae = aG
	goto F
ai:
	b0 = 1
	dT = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	v = Fn1791(m, l3+16, b0, l1+l2<<2, b0, dT)
	a = m.M
	if v == 0 {
		b1 = 0
		q = b1
		s = b1
		goto b
	}
	aD = 20294228
	A = b + 56
	dU = m.G0
	R = dU - 16
	m.G0 = R
	aE = *(*int32)(unsafe.Add(a, uint32(v+4)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aE+87))))
	if dV&32 != 0 {
		goto aT
	}
	if A == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
aU:
	if aE == 20193232 {
		goto aV
	}
	dW = Fn2627(m, aE, 20193232)
	a = m.M
	if dW == 0 {
		goto aW
	}
aV:
	dX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, dX, 16879578)
	a = m.M
	B = -1
f:
	m.G0 = R + 16
	if B < 0 {
		q = v
		s = 0
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG != 0 {
		goto aS
	}
	aH = v
	goto aj
aT:
	dY = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if dY != 0 {
		goto aX
	}
	aF = 0
	if A == aF {
		B = aF
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = aF
	goto f
aW:
	Fn4147(m, 16960634, 3288)
	a = m.M
	B = -1
	goto f
aX:
	dZ = *(*int32)(unsafe.Add(a, _consts[38]))
	if dZ != 20225472 {
		goto aY
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[39]))
	if b2 != -1 {
		cc = b2
		goto P
	}
aY:
	b3 = Fn2165(m, aD)
	a = m.M
	if b3 != -1 {
		cc = b3
		goto P
	}
	I = Fn4125(m)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	b4 = *(*int32)(unsafe.Add(a, _consts[1]))
	if d0 == b4 {
		goto aZ
	}
	Fn4105(m, I)
	a = m.M
v:
	cb = -1
	if A == 0 {
		B = cb
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = cb
	goto f
P:
	d4 = Fn1821(m, v, aD, cc, A)
	a = m.M
	B = d4
	goto f
aZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if b5 != 20193232 {
		goto a0
	}
	b7 = 17036955
	b8 = b4
a1:
	*(*int32)(unsafe.Add(a, uint32(R))) = aD
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = I
	d3 = Fn4103(m, b8, b7, R)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto v
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		goto v
	}
	Fn2144(m, I)
	a = m.M
	goto v
a0:
	d1 = Fn2627(m, b5, 20193232)
	a = m.M
	if d1 != 0 {
		goto a2
	}
	b6 = 17036996
a3:
	d2 = *(*int32)(unsafe.Add(a, _consts[1]))
	b7 = b6
	b8 = d2
	goto a1
a2:
	b6 = 17036955
	goto a3
ak:
	d6 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+4)))
	S = d7
	goto al
a4:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == ag {
		o = C
		T = af
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < co {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = co + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		o = C
		T = af
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		o = C
		T = af
		goto j
	}
	Fn2144(m, ag)
	a = m.M
	o = C
	T = af
	goto j
a6:
	if E != 0 {
		goto a4
	}
	q = C
	s = 0
	goto b
n:
	goto a6
a7:
	E = J
	goto n
h:
	cn = aI + 1
	if cn != ce {
		w = J
		aI = cn
		goto am
	}
	goto a7
o:
	aM = *(*int32)(unsafe.Add(a, uint32(D+172)))
	if aM == 0 {
		goto a8
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	if cj < 1 {
		goto w
	}
	aN = aM + 16
	ck = cj
a9:
	ed = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ed == w {
		goto Q
	}
	cl = ck + -1
	if cl == 0 {
		goto w
	}
	aN = aN + 4
	ck = cl
	goto a9
an:
	aL = w
ba:
	if aL == D {
		J = w
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aL+128)))
	if ci != 0 {
		aL = ci
		goto ba
	}
	if D == 20217688 {
		J = w
		goto h
	}
	goto o
Q:
	J = D
	goto h
w:
	ee = 0
	ef = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ef, 16842600)
	a = m.M
	E = ee
	goto n
a8:
	aO = D
bb:
	if aO == w {
		goto Q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aO+128)))
	if cm != 0 {
		aO = cm
		goto bb
	}
	if w == 20217688 {
		J = D
		goto h
	}
	goto w
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	en = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = Fn851(m, en, cr, b+44, 2, o)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cB {
		h = aR
		goto u
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cC
	if cC != 0 {
		h = aR
		goto u
	}
	Fn2144(m, aS)
	a = m.M
	h = aR
	goto u
aN:
	cs = Fn4220(m, 20190240)
	a = m.M
	if cs != 0 {
		z = cs
		goto aO
	}
	Fn1777(m, 20193444)
	a = m.M
	cA = 0
	goto aP
aQ:
	U = 0
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	K = Fn3729(m, ex, aY, h, U, U, U)
	a = m.M
	if K == U {
		F = U
		goto l
	}
	if l == f {
		goto bc
	}
	V = Fn3052(m, 16965059)
	a = m.M
	if V != 0 {
		goto bd
	}
	cH = -1
be:
	if cH < 0 {
		p = 0
		goto c
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	cI = 0
	ez = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eA = *(*int32)(unsafe.Add(a, _consts[0]))
	i = Fn851(m, eA, ez, b+44, 3, o)
	a = m.M
	if i == 0 {
		p = cI
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(i+4)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+84)))
	if eC <= -1 {
		goto bf
	}
	p = i
c:
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cS {
		F = p
		goto l
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cT
	if cT != 0 {
		F = p
		goto l
	}
	Fn2144(m, K)
	a = m.M
	F = p
	goto l
bd:
	ey = Fn510(m, h, V, f)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cF {
		goto R
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cG
	if cG != 0 {
		goto R
	}
	Fn2144(m, V)
	a = m.M
R:
	cH = ey
	goto be
bf:
	eD = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if eD != 20155656 {
		p = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if r == 0 {
		goto bg
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		aW = aV
		goto bh
	}
	cJ = aV + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cJ
	aW = cJ
bh:
	if r == i {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	eE = *(*int32)(unsafe.Add(a, _consts[1]))
	eF = Fn4103(m, eE, 16979825, b+32)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto x
	}
	Fn2144(m, r)
	a = m.M
x:
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		p = cI
		goto c
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	cP = 0
	if cO != 0 {
		p = cP
		goto c
	}
	cQ = i
	cR = cP
bj:
	Fn2144(m, cQ)
	a = m.M
	p = cR
	goto c
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	eG = *(*int32)(unsafe.Add(a, _consts[40]))
	eH = Fn4103(m, eG, 16995324, b+16)
	a = m.M
	goto x
bi:
	if !(aW <= 1073741823) {
		p = i
		goto c
	}
	cM = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cM
	if cM != 0 {
		p = i
		goto c
	}
	cQ = r
	cR = i
	goto bj
}
func Fn4182(m *base.Module, l0 int32) int32 {
	a := m.M
	var aN, i, A, P, Q, B, R, aO, aP, S, T, U, t, aQ, aR, V int32
	var aS, aT, aU, W, C, X, D, w, E, Y, Z, aV, aa, F, u, q int32
	var G, ab, aW, j, ac, b, k, aX, ad, d, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, f, aY, aZ, H, I, a0, a1, ar, as int32
	var J, a2, a3, a4, h, a5, c, a6, at, e, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, g, a7, a8, K, L, a9, ba, N, aH int32
	var aI, x, l, r, O, aJ, bb, bc, bd, aK, be, v, s, y, aL, z int32
	var bf, bg, bh, n, o, p, aM int32
	_, _, _, _, _, _, _ = aR, aU, a1, a4, ba, bd, bh
	aN = m.G0
	i = aN - 48
	m.G0 = i
	if l0 != 0 {
		goto k
	}
	U = 0
l:
	t = Fn2362(m, U)
	a = m.M
	if t != 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = Fn1132(m, aQ)
	a = m.M
	aM = -1
n:
	m.G0 = i + 48
	return aM
k:
	A = l0
o:
	*(*int32)(unsafe.Add(a, uint32(A+44))) = -2147483648
	P = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if P != 0 {
		A = P
		goto o
	}
	Q = 0
	B = l0
p:
	R = B + 48
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aP = aO & 253
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aP)
	S = Q + 4
	T = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if T != 0 {
		Q = S
		B = T
		goto p
	}
	U = S
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if V < 1 {
		goto q
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	aU = Fn4103(m, aT, 16898530, aS)
	a = m.M
	p = -1
e:
	Fn2365(m, t)
	a = m.M
	aM = p
	goto n
q:
	if -1 < V {
		p = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = l0
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = W
	C = W
	X = t + 4
r:
	D = X + -4
	w = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(w+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(w+44)))
	Z = w + 20
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1 <= aV {
		goto s
	}
	v = C
	s = D
	y = Y
t:
	if E == 0 {
		n = v
		o = s
		goto f
	}
	aL = E + 44
	z = *(*int32)(unsafe.Add(a, uint32(aL)))
	if z < 0 {
		goto u
	}
	if z != y {
		goto v
	}
u:
	if y <= z {
		n = v
		o = s
		goto f
	}
	if 99 < z {
		n = v
		o = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E
	*(*int32)(unsafe.Add(a, uint32(aL))) = y
	n = v
	o = s + 4
f:
	if o != t {
		C = n
		X = o
		goto r
	}
	p = n
	goto e
s:
	aa = 0
	F = C
	u = Y
	q = D
	G = aa
	ab = aa
w:
	aW = *(*int32)(unsafe.Add(a, uint32(w+12)))
	j = aW + G
	ac = j + 4
	b = *(*int32)(unsafe.Add(a, uint32(ac)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k < 0 {
		H = k
		I = b
		goto h
	}
	if 254 < uint32(k) {
		goto x
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[41]))))
	if k != aX {
		H = k
		I = b
		goto h
	}
x:
	switch k {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		ad = 0
		goto y
	case 1, 10, 36, 95, 98, 105, 157, 158, 166, 167, 168, 198, 199, 202, 203, 204, 208, 209, 233, 235, 248:
		goto z
	case 2, 3, 5, 6, 8, 13, 22, 28, 42, 52, 54, 55, 66, 68, 72, 73, 107, 109, 113, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 205, 206, 207, 234, 236, 247:
		goto A
	case 4, 7, 35, 151, 152, 153, 251:
		goto B
	case 9, 11, 12, 14, 15, 16, 18, 21, 23, 24, 27, 29, 30, 33, 37, 38, 39, 40, 51, 56, 59, 69, 70, 71, 79, 89, 90, 94, 99, 100, 101, 102, 110, 111, 112, 114, 115, 117, 118, 119, 179, 180, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 210, 211, 212, 213, 214, 215, 216, 217, 218, 240, 241, 242, 243, 245, 246, 258, 259, 266:
		goto C
	case 41:
		goto D
	case 43:
		goto E
	case 44, 46, 47, 48, 49, 57, 103, 116:
		goto F
	case 45:
		goto G
	case 50:
		goto H
	case 53:
		goto I
	case 64:
		goto J
	case 65:
		goto K
	case 77:
		goto L
	case 78:
		goto M
	case 97:
		goto N
	case 104:
		goto O
	case 106:
		goto P
	case 108:
		goto Q
	default:
	case 144:
		goto R
	case 145:
		goto S
	case 146:
		goto T
	case 147:
		goto U
	case 148:
		goto V
	case 149:
		goto W
	case 150:
		goto X
	case 154:
		goto Y
	case 155:
		goto Z
	case 156:
		goto aa
	case 159:
		goto ab
	case 160:
		goto ac
	case 161:
		goto ad
	case 162:
		goto ae
	case 163:
		goto af
	case 164:
		goto ag
	case 165:
		goto ah
	case 249:
		goto ai
	case 250:
		goto aj
	}
	ad = -1
y:
	d = ad
a:
	switch k {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		aq = 0
		goto ak
	case 1, 2, 3, 4, 10, 12, 13, 14, 19, 20, 21, 31, 32, 33, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 69, 72, 73, 80, 81, 82, 83, 84, 85, 87, 89, 90, 92, 93, 98, 107, 112, 119, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 147, 148, 149, 150, 151, 153, 155, 157, 158, 159, 160, 161, 162, 163, 166, 167, 168, 169, 170, 171, 172, 173, 191, 192, 198, 210, 211, 212, 213, 214, 215, 235, 245, 246, 249, 250, 251, 258, 259, 261, 264, 265:
		goto al
	case 5, 6, 15, 16, 23, 24, 30, 70, 71, 86, 88, 94, 174, 179, 180, 187, 188, 189, 199, 203, 218, 233, 263:
		goto am
	case 7, 22, 68, 105, 175, 176, 177, 178, 202, 204, 236:
		goto an
	case 41:
		goto ao
	case 57:
		goto ap
	case 64:
		goto aq
	case 65, 77, 78, 97, 104, 106, 108, 116, 118, 216, 217:
		goto ar
	case 79:
		goto as
	case 91:
		goto at
	case 95:
		goto au
	case 117:
		goto av
	default:
	case 183:
		goto aw
	case 184:
		goto ax
	case 186:
		goto ay
	case 190:
		goto az
	case 194:
		goto aA
	case 195:
		goto aB
	case 196:
		goto aC
	case 197:
		goto aD
	case 248:
		goto aE
	}
	aq = -1
ak:
	f = aq
c:
	if d < 0 {
		goto aF
	}
	if -1 < f {
		goto aG
	}
aF:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	H = aY
	I = aZ
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	a0 = *(*int32)(unsafe.Add(a, _consts[7]))
	a1 = Fn4103(m, a0, 16898139, i)
	a = m.M
	p = -1
	goto e
aH:
	v = r
	s = l
	y = J
	goto t
aG:
	if k&2147483646 != 264 {
		goto aI
	}
	ar = 0
aJ:
	if k != 263 {
		goto aK
	}
	as = 0
aL:
	J = as + u
	if -1 < J {
		goto aM
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[9]))
	a4 = Fn4103(m, a3, 16957146, i+16)
	a = m.M
	p = -1
	goto e
D:
	d = 5
	goto a
Q:
	d = b + 1
	goto a
P:
	d = b + 1
	goto a
O:
	d = b + 1
	goto a
N:
	d = b + 2
	goto a
M:
	d = b + 1
	goto a
L:
	d = b + 1
	goto a
aj:
	d = b + 3
	goto a
ai:
	d = b + 2
	goto a
K:
	d = b + 1
	goto a
J:
	d = b + 4
	goto a
ah:
	d = b + 2
	goto a
ag:
	d = b + 2
	goto a
af:
	d = b + 2
	goto a
ae:
	d = b + 2
	goto a
ad:
	d = b + 2
	goto a
ac:
	d = b + 2
	goto a
ab:
	d = b + 2
	goto a
aa:
	d = b + 3
	goto a
Z:
	d = b + 3
	goto a
Y:
	d = b + 3
	goto a
I:
	d = b + 3
	goto a
C:
	d = 1
	goto a
B:
	d = 4
	goto a
X:
	d = b + 2
	goto a
W:
	d = b + 2
	goto a
V:
	d = b + 2
	goto a
U:
	d = b + 2
	goto a
T:
	d = b + 2
	goto a
S:
	d = b + 2
	goto a
R:
	d = b + 2
	goto a
H:
	d = b + 2
	goto a
G:
	d = b << 1
	goto a
F:
	d = b
	goto a
E:
	d = b&1 | 2
	goto a
z:
	d = 3
	goto a
A:
	d = 2
	goto a
ao:
	f = 6
	goto c
av:
	f = b&255 + b>>8 + 1
	goto c
au:
	ap = 1
	f = b&ap + ap
	goto c
aD:
	ao = 1
	f = b&ao + ao
	goto c
aC:
	an = 1
	f = b&an + an
	goto c
at:
	am = 1
	f = b&am + am
	goto c
aB:
	al = 1
	f = b&al + al
	goto c
aA:
	ak = 1
	f = b&ak + ak
	goto c
az:
	aj = 1
	f = b&aj + aj
	goto c
ay:
	ai = 1
	f = b&ai + ai
	goto c
ax:
	ah = 1
	f = b&ah + ah
	goto c
aw:
	ag = 1
	f = b&ag + ag
	goto c
as:
	af = 1
	f = b&af + af
	goto c
aE:
	ae = 1
	f = b&ae + ae
	goto c
ar:
	f = b
	goto c
aq:
	f = b + 3
	goto c
ap:
	f = b + 1
	goto c
an:
	f = 3
	goto c
am:
	f = 2
	goto c
al:
	f = 1
	goto c
aM:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	if h == 66 {
		l = q
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[42])))
	if base.B2i32(uint32(h+-266) < 4294967293)&base.B2i32(a5&8 == 0) != 0 {
		l = q
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(ac)))
	if h < 0 {
		K = h
		L = c
		goto i
	}
	if 254 < uint32(h) {
		goto aN
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[41]))))
	if h != a6 {
		K = h
		L = c
		goto i
	}
aN:
	switch h {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		at = 0
		goto aO
	case 1, 10, 36, 95, 98, 105, 157, 158, 166, 167, 168, 198, 199, 202, 203, 204, 208, 209, 233, 235, 248:
		goto aP
	case 2, 3, 5, 6, 8, 13, 22, 28, 42, 52, 54, 55, 66, 68, 72, 73, 107, 109, 113, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 205, 206, 207, 234, 236, 247:
		goto aQ
	case 4, 7, 35, 151, 152, 153, 251:
		goto aR
	case 9, 11, 12, 14, 15, 16, 18, 21, 23, 24, 27, 29, 30, 33, 37, 38, 39, 40, 51, 56, 59, 69, 70, 71, 79, 89, 90, 94, 99, 100, 101, 102, 110, 111, 112, 114, 115, 117, 118, 119, 179, 180, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 210, 211, 212, 213, 214, 215, 216, 217, 218, 240, 241, 242, 243, 245, 246, 258, 259, 266:
		goto aS
	case 41:
		goto aT
	case 43:
		goto aU
	case 44, 46, 47, 48, 49, 57, 103, 116:
		goto aV
	case 45:
		goto aW
	case 50:
		goto aX
	case 53:
		goto aY
	case 64:
		goto aZ
	case 65:
		goto a0
	case 77:
		goto a1
	case 78:
		goto a2
	case 97:
		goto a3
	case 104:
		goto a4
	case 106:
		goto a5
	case 108:
		goto a6
	default:
	case 144:
		goto a7
	case 145:
		goto a8
	case 146:
		goto a9
	case 147:
		goto ba
	case 148:
		goto bb
	case 149:
		goto bc
	case 150:
		goto bd
	case 154:
		goto be
	case 155:
		goto bf
	case 156:
		goto bg
	case 159:
		goto bh
	case 160:
		goto bi
	case 161:
		goto bj
	case 162:
		goto bk
	case 163:
		goto bl
	case 164:
		goto bm
	case 165:
		goto bn
	case 249:
		goto bo
	case 250:
		goto bp
	}
	at = -1
aO:
	e = at
b:
	switch h {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		aG = 0
		goto bq
	case 1, 2, 3, 4, 10, 12, 13, 14, 19, 20, 21, 31, 32, 33, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 69, 72, 73, 80, 81, 82, 83, 84, 85, 87, 89, 90, 92, 93, 98, 107, 112, 119, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 147, 148, 149, 150, 151, 153, 155, 157, 158, 159, 160, 161, 162, 163, 166, 167, 168, 169, 170, 171, 172, 173, 191, 192, 198, 210, 211, 212, 213, 214, 215, 235, 245, 246, 249, 250, 251, 258, 259, 261, 264, 265:
		goto br
	case 5, 6, 15, 16, 23, 24, 30, 70, 71, 86, 88, 94, 174, 179, 180, 187, 188, 189, 199, 203, 218, 233, 263:
		goto bs
	case 7, 22, 68, 105, 175, 176, 177, 178, 202, 204, 236:
		goto bt
	case 41:
		goto bu
	case 57:
		goto bv
	case 64:
		goto bw
	case 65, 77, 78, 97, 104, 106, 108, 116, 118, 216, 217:
		goto bx
	case 79:
		goto by
	case 91:
		goto bz
	case 95:
		goto bA
	case 117:
		goto bB
	default:
	case 183:
		goto bC
	case 184:
		goto bD
	case 186:
		goto bE
	case 190:
		goto bF
	case 194:
		goto bG
	case 195:
		goto bH
	case 196:
		goto bI
	case 197:
		goto bJ
	case 248:
		goto bK
	}
	aG = -1
bq:
	g = aG
d:
	if e < 0 {
		goto bL
	}
	if -1 < g {
		goto bM
	}
bL:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	K = a7
	L = a8
i:
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = L
	a9 = *(*int32)(unsafe.Add(a, _consts[7]))
	ba = Fn4103(m, a9, 16898139, i+32)
	a = m.M
	p = -1
	goto e
aI:
	ar = f - d
	goto aJ
aK:
	as = ar
	goto aL
j:
	switch O + -257 {
	case 0, 3:
		n = r
		o = l
		goto f
	case 1, 2:
		goto bN
	default:
	}
	if O == 33 {
		n = r
		o = l
		goto f
	}
bN:
	aK = ab + 1
	be = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aK < be {
		F = r
		u = J
		q = l
		G = G + 32
		ab = aK
		goto w
	}
	goto aH
bO:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[9]))
	bd = Fn4103(m, bc, 16898530, bb)
	a = m.M
	p = -1
	goto e
g:
	if u < F {
		goto bP
	}
	r = u
bQ:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = O + -74
	if 30 < uint32(aJ) {
		goto j
	}
	if int32(1)<<(uint(aJ)%32)&1610612743 == 0 {
		goto j
	}
	n = r
	o = l
	goto f
bM:
	N = g - e + u
	aH = *(*int32)(unsafe.Add(a, uint32(j+24)))
	aI = aH + 44
	x = *(*int32)(unsafe.Add(a, uint32(aI)))
	if x < 0 {
		goto bR
	}
	if x != N {
		goto bO
	}
bR:
	if N <= x {
		l = q
		goto g
	}
	if 99 < x {
		l = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI))) = N
	l = q + 4
	goto g
aT:
	e = 5
	goto b
a6:
	e = c + 1
	goto b
a5:
	e = c + 1
	goto b
a4:
	e = c + 1
	goto b
a3:
	e = c + 2
	goto b
a2:
	e = c + 1
	goto b
a1:
	e = c + 1
	goto b
bp:
	e = c + 3
	goto b
bo:
	e = c + 2
	goto b
a0:
	e = c + 1
	goto b
aZ:
	e = c + 4
	goto b
bn:
	e = c + 2
	goto b
bm:
	e = c + 2
	goto b
bl:
	e = c + 2
	goto b
bk:
	e = c + 2
	goto b
bj:
	e = c + 2
	goto b
bi:
	e = c + 2
	goto b
bh:
	e = c + 2
	goto b
bg:
	e = c + 3
	goto b
bf:
	e = c + 3
	goto b
be:
	e = c + 3
	goto b
aY:
	e = c + 3
	goto b
aS:
	e = 1
	goto b
aR:
	e = 4
	goto b
bd:
	e = c + 2
	goto b
bc:
	e = c + 2
	goto b
bb:
	e = c + 2
	goto b
ba:
	e = c + 2
	goto b
a9:
	e = c + 2
	goto b
a8:
	e = c + 2
	goto b
a7:
	e = c + 2
	goto b
aX:
	e = c + 2
	goto b
aW:
	e = c << 1
	goto b
aV:
	e = c
	goto b
aU:
	e = c&1 | 2
	goto b
aP:
	e = 3
	goto b
aQ:
	e = 2
	goto b
bu:
	g = 6
	goto d
bB:
	g = c&255 + c>>8 + 1
	goto d
bA:
	aF = 1
	g = c&aF + aF
	goto d
bJ:
	aE = 1
	g = c&aE + aE
	goto d
bI:
	aD = 1
	g = c&aD + aD
	goto d
bz:
	aC = 1
	g = c&aC + aC
	goto d
bH:
	aB = 1
	g = c&aB + aB
	goto d
bG:
	aA = 1
	g = c&aA + aA
	goto d
bF:
	az = 1
	g = c&az + az
	goto d
bE:
	ay = 1
	g = c&ay + ay
	goto d
bD:
	ax = 1
	g = c&ax + ax
	goto d
bC:
	aw = 1
	g = c&aw + aw
	goto d
by:
	av = 1
	g = c&av + av
	goto d
bK:
	au = 1
	g = c&au + au
	goto d
bx:
	g = c
	goto d
bw:
	g = c + 3
	goto d
bv:
	g = c + 1
	goto d
bt:
	g = 3
	goto d
bs:
	g = 2
	goto d
br:
	g = 1
	goto d
bP:
	r = F
	goto bQ
v:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[9]))
	bh = Fn4103(m, bg, 16898530, bf)
	a = m.M
	p = -1
	goto e
}
func Fn5027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cd, c, ce, g, A, X, Y, Z, aa, ab, cf, h, B, ac, ad, ae int32
	var af, ag, cg, i, C, ah, ai, aj, ak, al, ch, j, D, am, an, ao int32
	var ap, aq, ci, ar, k, E, as, at, au, av, aw, cj, ax, l, F, ay int32
	var az, aA, aB, aC, ck, aD, n, G, aE, aF, aG, aH, aI, cl, aJ, o int32
	var H, aK, aL, aM, aN, aO, cm, p, aP, I, aQ, aR, aS, aT, aU, cn int32
	var q, aV, J, aW, aX, aY, aZ, a0, co, r, a1, K, a2, a3, a4, a5 int32
	var a6, cp, cq, a7, s, a8, L, a9, ba, bb, bc, bd, cr, t, be, N int32
	var bf, bg, bh, bi, bj, cs, d, bk, O, bl, bm, bn, bo, bp, ct, u int32
	var bq, P, br, bs, bt, bu, bv, cu, v, bw, Q, bx, by, bz, bA, bB int32
	var cv, e, bC, R, bD, bE, bF, bG, bH, cw, w, bI, S, bJ, bK, bL int32
	var bM, bN, x, bO, T, bP, bQ, bR, bS, bT, cx, y, bU, U, bV, bW int32
	var bX, bY, bZ, cy, z, b0, V, b1, b2, b3, b4, b5, cz, f, b6, W int32
	var b7, b8, b9, ca, cb, cc, b int32
	cd = *(*int32)(unsafe.Add(a, uint32(l0+3720)))
	c = -1
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	g = Fn1648(m, ce)
	a = m.M
	if g == 0 {
		b = c
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l1+16)))
		X = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < X {
		} else {
			*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1+16))) = g
		if A == 0 {
		} else {
			Y = *(*int32)(unsafe.Add(a, uint32(A)))
			if 1073741823 < Y {
			} else {
				Z = Y + -1
				*(*int32)(unsafe.Add(a, uint32(A))) = Z
				if Z != 0 {
				} else {
					Fn2144(m, A)
					a = m.M
				}
			}
		}
		aa = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < aa {
		} else {
			ab = aa + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = ab
			if ab != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
		cf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
		h = Fn1648(m, cf)
		a = m.M
		if h == 0 {
			b = c
		} else {
			B = *(*int32)(unsafe.Add(a, uint32(l1+20)))
			ac = *(*int32)(unsafe.Add(a, uint32(h)))
			if 1073741823 < ac {
			} else {
				*(*int32)(unsafe.Add(a, uint32(h))) = ac + 1
			}
			*(*int32)(unsafe.Add(a, uint32(l1+20))) = h
			if B == 0 {
			} else {
				ad = *(*int32)(unsafe.Add(a, uint32(B)))
				if 1073741823 < ad {
				} else {
					ae = ad + -1
					*(*int32)(unsafe.Add(a, uint32(B))) = ae
					if ae != 0 {
					} else {
						Fn2144(m, B)
						a = m.M
					}
				}
			}
			af = *(*int32)(unsafe.Add(a, uint32(h)))
			if 1073741823 < af {
			} else {
				ag = af + -1
				*(*int32)(unsafe.Add(a, uint32(h))) = ag
				if ag != 0 {
				} else {
					Fn2144(m, h)
					a = m.M
				}
			}
			cg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
			i = Fn1648(m, cg)
			a = m.M
			if i == 0 {
				b = c
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(l1+24)))
				ah = *(*int32)(unsafe.Add(a, uint32(i)))
				if 1073741823 < ah {
				} else {
					*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
				}
				*(*int32)(unsafe.Add(a, uint32(l1+24))) = i
				if C == 0 {
				} else {
					ai = *(*int32)(unsafe.Add(a, uint32(C)))
					if 1073741823 < ai {
					} else {
						aj = ai + -1
						*(*int32)(unsafe.Add(a, uint32(C))) = aj
						if aj != 0 {
						} else {
							Fn2144(m, C)
							a = m.M
						}
					}
				}
				ak = *(*int32)(unsafe.Add(a, uint32(i)))
				if 1073741823 < ak {
				} else {
					al = ak + -1
					*(*int32)(unsafe.Add(a, uint32(i))) = al
					if al != 0 {
					} else {
						Fn2144(m, i)
						a = m.M
					}
				}
				ch = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[46])))
				j = Fn1648(m, ch)
				a = m.M
				if j == 0 {
					b = c
				} else {
					D = *(*int32)(unsafe.Add(a, uint32(l1+28)))
					am = *(*int32)(unsafe.Add(a, uint32(j)))
					if 1073741823 < am {
					} else {
						*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
					}
					*(*int32)(unsafe.Add(a, uint32(l1+28))) = j
					if D == 0 {
					} else {
						an = *(*int32)(unsafe.Add(a, uint32(D)))
						if 1073741823 < an {
						} else {
							ao = an + -1
							*(*int32)(unsafe.Add(a, uint32(D))) = ao
							if ao != 0 {
							} else {
								Fn2144(m, D)
								a = m.M
							}
						}
					}
					ap = *(*int32)(unsafe.Add(a, uint32(j)))
					if 1073741823 < ap {
					} else {
						aq = ap + -1
						*(*int32)(unsafe.Add(a, uint32(j))) = aq
						if aq != 0 {
						} else {
							Fn2144(m, j)
							a = m.M
						}
					}
					ci = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[47])))
					ar = 0
					k = Fn1648(m, base.B2i32(ci == ar))
					a = m.M
					if k == ar {
						b = c
					} else {
						E = *(*int32)(unsafe.Add(a, uint32(l1+32)))
						as = *(*int32)(unsafe.Add(a, uint32(k)))
						if 1073741823 < as {
						} else {
							*(*int32)(unsafe.Add(a, uint32(k))) = as + 1
						}
						*(*int32)(unsafe.Add(a, uint32(l1+32))) = k
						if E == 0 {
						} else {
							at = *(*int32)(unsafe.Add(a, uint32(E)))
							if 1073741823 < at {
							} else {
								au = at + -1
								*(*int32)(unsafe.Add(a, uint32(E))) = au
								if au != 0 {
								} else {
									Fn2144(m, E)
									a = m.M
								}
							}
						}
						av = *(*int32)(unsafe.Add(a, uint32(k)))
						if 1073741823 < av {
						} else {
							aw = av + -1
							*(*int32)(unsafe.Add(a, uint32(k))) = aw
							if aw != 0 {
							} else {
								Fn2144(m, k)
								a = m.M
							}
						}
						cj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
						ax = 0
						l = Fn1648(m, base.B2i32(cj == ax))
						a = m.M
						if l == ax {
							b = c
						} else {
							F = *(*int32)(unsafe.Add(a, uint32(l1+36)))
							ay = *(*int32)(unsafe.Add(a, uint32(l)))
							if 1073741823 < ay {
							} else {
								*(*int32)(unsafe.Add(a, uint32(l))) = ay + 1
							}
							*(*int32)(unsafe.Add(a, uint32(l1+36))) = l
							if F == 0 {
							} else {
								az = *(*int32)(unsafe.Add(a, uint32(F)))
								if 1073741823 < az {
								} else {
									aA = az + -1
									*(*int32)(unsafe.Add(a, uint32(F))) = aA
									if aA != 0 {
									} else {
										Fn2144(m, F)
										a = m.M
									}
								}
							}
							aB = *(*int32)(unsafe.Add(a, uint32(l)))
							if 1073741823 < aB {
							} else {
								aC = aB + -1
								*(*int32)(unsafe.Add(a, uint32(l))) = aC
								if aC != 0 {
								} else {
									Fn2144(m, l)
									a = m.M
								}
							}
							ck = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
							aD = 0
							n = Fn1648(m, base.B2i32(ck == aD))
							a = m.M
							if n == aD {
								b = c
							} else {
								G = *(*int32)(unsafe.Add(a, uint32(l1+40)))
								aE = *(*int32)(unsafe.Add(a, uint32(n)))
								if 1073741823 < aE {
								} else {
									*(*int32)(unsafe.Add(a, uint32(n))) = aE + 1
								}
								*(*int32)(unsafe.Add(a, uint32(l1+40))) = n
								if G == 0 {
								} else {
									aF = *(*int32)(unsafe.Add(a, uint32(G)))
									if 1073741823 < aF {
									} else {
										aG = aF + -1
										*(*int32)(unsafe.Add(a, uint32(G))) = aG
										if aG != 0 {
										} else {
											Fn2144(m, G)
											a = m.M
										}
									}
								}
								aH = *(*int32)(unsafe.Add(a, uint32(n)))
								if 1073741823 < aH {
								} else {
									aI = aH + -1
									*(*int32)(unsafe.Add(a, uint32(n))) = aI
									if aI != 0 {
									} else {
										Fn2144(m, n)
										a = m.M
									}
								}
								cl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
								aJ = 0
								o = Fn1648(m, base.B2i32(cl == aJ))
								a = m.M
								if o == aJ {
									b = c
								} else {
									H = *(*int32)(unsafe.Add(a, uint32(l1+44)))
									aK = *(*int32)(unsafe.Add(a, uint32(o)))
									if 1073741823 < aK {
									} else {
										*(*int32)(unsafe.Add(a, uint32(o))) = aK + 1
									}
									*(*int32)(unsafe.Add(a, uint32(l1+44))) = o
									if H == 0 {
									} else {
										aL = *(*int32)(unsafe.Add(a, uint32(H)))
										if 1073741823 < aL {
										} else {
											aM = aL + -1
											*(*int32)(unsafe.Add(a, uint32(H))) = aM
											if aM != 0 {
											} else {
												Fn2144(m, H)
												a = m.M
											}
										}
									}
									aN = *(*int32)(unsafe.Add(a, uint32(o)))
									if 1073741823 < aN {
									} else {
										aO = aN + -1
										*(*int32)(unsafe.Add(a, uint32(o))) = aO
										if aO != 0 {
										} else {
											Fn2144(m, o)
											a = m.M
										}
									}
									cm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
									p = Fn1648(m, cm)
									a = m.M
									if p == 0 {
										b = c
									} else {
										aP = 8
										I = Fn2541(m, l1, aP)
										a = m.M
										aQ = *(*int32)(unsafe.Add(a, uint32(p)))
										if 1073741823 < aQ {
										} else {
											*(*int32)(unsafe.Add(a, uint32(p))) = aQ + 1
										}
										Fn2540(m, l1, aP, p)
										a = m.M
										if I == 0 {
										} else {
											aR = *(*int32)(unsafe.Add(a, uint32(I)))
											if 1073741823 < aR {
											} else {
												aS = aR + -1
												*(*int32)(unsafe.Add(a, uint32(I))) = aS
												if aS != 0 {
												} else {
													Fn2144(m, I)
													a = m.M
												}
											}
										}
										aT = *(*int32)(unsafe.Add(a, uint32(p)))
										if 1073741823 < aT {
										} else {
											aU = aT + -1
											*(*int32)(unsafe.Add(a, uint32(p))) = aU
											if aU != 0 {
											} else {
												Fn2144(m, p)
												a = m.M
											}
										}
										cn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
										q = Fn1648(m, cn)
										a = m.M
										if q == 0 {
											b = c
										} else {
											aV = 9
											J = Fn2541(m, l1, aV)
											a = m.M
											aW = *(*int32)(unsafe.Add(a, uint32(q)))
											if 1073741823 < aW {
											} else {
												*(*int32)(unsafe.Add(a, uint32(q))) = aW + 1
											}
											Fn2540(m, l1, aV, q)
											a = m.M
											if J == 0 {
											} else {
												aX = *(*int32)(unsafe.Add(a, uint32(J)))
												if 1073741823 < aX {
												} else {
													aY = aX + -1
													*(*int32)(unsafe.Add(a, uint32(J))) = aY
													if aY != 0 {
													} else {
														Fn2144(m, J)
														a = m.M
													}
												}
											}
											aZ = *(*int32)(unsafe.Add(a, uint32(q)))
											if 1073741823 < aZ {
											} else {
												a0 = aZ + -1
												*(*int32)(unsafe.Add(a, uint32(q))) = a0
												if a0 != 0 {
												} else {
													Fn2144(m, q)
													a = m.M
												}
											}
											co = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
											r = Fn1648(m, co)
											a = m.M
											if r == 0 {
												b = c
											} else {
												a1 = 10
												K = Fn2541(m, l1, a1)
												a = m.M
												a2 = *(*int32)(unsafe.Add(a, uint32(r)))
												if 1073741823 < a2 {
												} else {
													*(*int32)(unsafe.Add(a, uint32(r))) = a2 + 1
												}
												Fn2540(m, l1, a1, r)
												a = m.M
												if K == 0 {
												} else {
													a3 = *(*int32)(unsafe.Add(a, uint32(K)))
													if 1073741823 < a3 {
													} else {
														a4 = a3 + -1
														*(*int32)(unsafe.Add(a, uint32(K))) = a4
														if a4 != 0 {
														} else {
															Fn2144(m, K)
															a = m.M
														}
													}
												}
												a5 = *(*int32)(unsafe.Add(a, uint32(r)))
												if 1073741823 < a5 {
												} else {
													a6 = a5 + -1
													*(*int32)(unsafe.Add(a, uint32(r))) = a6
													if a6 != 0 {
													} else {
														Fn2144(m, r)
														a = m.M
													}
												}
												cp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
												if cp != 0 {
													cq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
													a7 = base.B2i32(cq != 0)
												} else {
													a7 = 1
												}
												s = Fn1648(m, a7)
												a = m.M
												if s == 0 {
													b = c
												} else {
													a8 = 11
													L = Fn2541(m, l1, a8)
													a = m.M
													a9 = *(*int32)(unsafe.Add(a, uint32(s)))
													if 1073741823 < a9 {
													} else {
														*(*int32)(unsafe.Add(a, uint32(s))) = a9 + 1
													}
													Fn2540(m, l1, a8, s)
													a = m.M
													if L == 0 {
													} else {
														ba = *(*int32)(unsafe.Add(a, uint32(L)))
														if 1073741823 < ba {
														} else {
															bb = ba + -1
															*(*int32)(unsafe.Add(a, uint32(L))) = bb
															if bb != 0 {
															} else {
																Fn2144(m, L)
																a = m.M
															}
														}
													}
													bc = *(*int32)(unsafe.Add(a, uint32(s)))
													if 1073741823 < bc {
													} else {
														bd = bc + -1
														*(*int32)(unsafe.Add(a, uint32(s))) = bd
														if bd != 0 {
														} else {
															Fn2144(m, s)
															a = m.M
														}
													}
													cr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
													t = Fn1648(m, cr)
													a = m.M
													if t == 0 {
														b = c
													} else {
														be = 12
														N = Fn2541(m, l1, be)
														a = m.M
														bf = *(*int32)(unsafe.Add(a, uint32(t)))
														if 1073741823 < bf {
														} else {
															*(*int32)(unsafe.Add(a, uint32(t))) = bf + 1
														}
														Fn2540(m, l1, be, t)
														a = m.M
														if N == 0 {
														} else {
															bg = *(*int32)(unsafe.Add(a, uint32(N)))
															if 1073741823 < bg {
															} else {
																bh = bg + -1
																*(*int32)(unsafe.Add(a, uint32(N))) = bh
																if bh != 0 {
																} else {
																	Fn2144(m, N)
																	a = m.M
																}
															}
														}
														bi = *(*int32)(unsafe.Add(a, uint32(t)))
														if 1073741823 < bi {
														} else {
															bj = bi + -1
															*(*int32)(unsafe.Add(a, uint32(t))) = bj
															if bj != 0 {
															} else {
																Fn2144(m, t)
																a = m.M
															}
														}
														cs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[57])))
														if cs != 0 {
															d = 20150616
														} else {
															d = 20150632
														}
														if d == 0 {
															b = c
														} else {
															bk = 13
															O = Fn2541(m, l1, bk)
															a = m.M
															bl = *(*int32)(unsafe.Add(a, uint32(d)))
															if 1073741823 < bl {
															} else {
																*(*int32)(unsafe.Add(a, uint32(d))) = bl + 1
															}
															Fn2540(m, l1, bk, d)
															a = m.M
															if O == 0 {
															} else {
																bm = *(*int32)(unsafe.Add(a, uint32(O)))
																if 1073741823 < bm {
																} else {
																	bn = bm + -1
																	*(*int32)(unsafe.Add(a, uint32(O))) = bn
																	if bn != 0 {
																	} else {
																		Fn2144(m, O)
																		a = m.M
																	}
																}
															}
															bo = *(*int32)(unsafe.Add(a, uint32(d)))
															if 1073741823 < bo {
															} else {
																bp = bo + -1
																*(*int32)(unsafe.Add(a, uint32(d))) = bp
																if bp != 0 {
																} else {
																	Fn2144(m, d)
																	a = m.M
																}
															}
															ct = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[58])))
															u = Fn1648(m, ct)
															a = m.M
															if u == 0 {
																b = c
															} else {
																bq = 14
																P = Fn2541(m, l1, bq)
																a = m.M
																br = *(*int32)(unsafe.Add(a, uint32(u)))
																if 1073741823 < br {
																} else {
																	*(*int32)(unsafe.Add(a, uint32(u))) = br + 1
																}
																Fn2540(m, l1, bq, u)
																a = m.M
																if P == 0 {
																} else {
																	bs = *(*int32)(unsafe.Add(a, uint32(P)))
																	if 1073741823 < bs {
																	} else {
																		bt = bs + -1
																		*(*int32)(unsafe.Add(a, uint32(P))) = bt
																		if bt != 0 {
																		} else {
																			Fn2144(m, P)
																			a = m.M
																		}
																	}
																}
																bu = *(*int32)(unsafe.Add(a, uint32(u)))
																if 1073741823 < bu {
																} else {
																	bv = bu + -1
																	*(*int32)(unsafe.Add(a, uint32(u))) = bv
																	if bv != 0 {
																	} else {
																		Fn2144(m, u)
																		a = m.M
																	}
																}
																cu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
																v = Fn1648(m, cu)
																a = m.M
																if v == 0 {
																	b = c
																} else {
																	bw = 15
																	Q = Fn2541(m, l1, bw)
																	a = m.M
																	bx = *(*int32)(unsafe.Add(a, uint32(v)))
																	if 1073741823 < bx {
																	} else {
																		*(*int32)(unsafe.Add(a, uint32(v))) = bx + 1
																	}
																	Fn2540(m, l1, bw, v)
																	a = m.M
																	if Q == 0 {
																	} else {
																		by = *(*int32)(unsafe.Add(a, uint32(Q)))
																		if 1073741823 < by {
																		} else {
																			bz = by + -1
																			*(*int32)(unsafe.Add(a, uint32(Q))) = bz
																			if bz != 0 {
																			} else {
																				Fn2144(m, Q)
																				a = m.M
																			}
																		}
																	}
																	bA = *(*int32)(unsafe.Add(a, uint32(v)))
																	if 1073741823 < bA {
																	} else {
																		bB = bA + -1
																		*(*int32)(unsafe.Add(a, uint32(v))) = bB
																		if bB != 0 {
																		} else {
																			Fn2144(m, v)
																			a = m.M
																		}
																	}
																	cv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
																	if cv != 0 {
																		e = 20150616
																	} else {
																		e = 20150632
																	}
																	if e == 0 {
																		b = c
																	} else {
																		bC = 16
																		R = Fn2541(m, l1, bC)
																		a = m.M
																		bD = *(*int32)(unsafe.Add(a, uint32(e)))
																		if 1073741823 < bD {
																		} else {
																			*(*int32)(unsafe.Add(a, uint32(e))) = bD + 1
																		}
																		Fn2540(m, l1, bC, e)
																		a = m.M
																		if R == 0 {
																		} else {
																			bE = *(*int32)(unsafe.Add(a, uint32(R)))
																			if 1073741823 < bE {
																			} else {
																				bF = bE + -1
																				*(*int32)(unsafe.Add(a, uint32(R))) = bF
																				if bF != 0 {
																				} else {
																					Fn2144(m, R)
																					a = m.M
																				}
																			}
																		}
																		bG = *(*int32)(unsafe.Add(a, uint32(e)))
																		if 1073741823 < bG {
																		} else {
																			bH = bG + -1
																			*(*int32)(unsafe.Add(a, uint32(e))) = bH
																			if bH != 0 {
																			} else {
																				Fn2144(m, e)
																				a = m.M
																			}
																		}
																		cw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61])))
																		w = Fn1648(m, cw)
																		a = m.M
																		if w == 0 {
																			b = c
																		} else {
																			bI = 17
																			S = Fn2541(m, l1, bI)
																			a = m.M
																			bJ = *(*int32)(unsafe.Add(a, uint32(w)))
																			if 1073741823 < bJ {
																			} else {
																				*(*int32)(unsafe.Add(a, uint32(w))) = bJ + 1
																			}
																			Fn2540(m, l1, bI, w)
																			a = m.M
																			if S == 0 {
																			} else {
																				bK = *(*int32)(unsafe.Add(a, uint32(S)))
																				if 1073741823 < bK {
																				} else {
																					bL = bK + -1
																					*(*int32)(unsafe.Add(a, uint32(S))) = bL
																					if bL != 0 {
																					} else {
																						Fn2144(m, S)
																						a = m.M
																					}
																				}
																			}
																			bM = *(*int32)(unsafe.Add(a, uint32(w)))
																			if 1073741823 < bM {
																			} else {
																				bN = bM + -1
																				*(*int32)(unsafe.Add(a, uint32(w))) = bN
																				if bN != 0 {
																				} else {
																					Fn2144(m, w)
																					a = m.M
																				}
																			}
																			x = Fn1648(m, 1)
																			a = m.M
																			if x == 0 {
																				b = c
																			} else {
																				bO = 18
																				T = Fn2541(m, l1, bO)
																				a = m.M
																				bP = *(*int32)(unsafe.Add(a, uint32(x)))
																				if 1073741823 < bP {
																				} else {
																					*(*int32)(unsafe.Add(a, uint32(x))) = bP + 1
																				}
																				Fn2540(m, l1, bO, x)
																				a = m.M
																				if T == 0 {
																				} else {
																					bQ = *(*int32)(unsafe.Add(a, uint32(T)))
																					if 1073741823 < bQ {
																					} else {
																						bR = bQ + -1
																						*(*int32)(unsafe.Add(a, uint32(T))) = bR
																						if bR != 0 {
																						} else {
																							Fn2144(m, T)
																							a = m.M
																						}
																					}
																				}
																				bS = *(*int32)(unsafe.Add(a, uint32(x)))
																				if 1073741823 < bS {
																				} else {
																					bT = bS + -1
																					*(*int32)(unsafe.Add(a, uint32(x))) = bT
																					if bT != 0 {
																					} else {
																						Fn2144(m, x)
																						a = m.M
																					}
																				}
																				cx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
																				y = Fn1648(m, cx)
																				a = m.M
																				if y == 0 {
																					b = c
																				} else {
																					bU = 19
																					U = Fn2541(m, l1, bU)
																					a = m.M
																					bV = *(*int32)(unsafe.Add(a, uint32(y)))
																					if 1073741823 < bV {
																					} else {
																						*(*int32)(unsafe.Add(a, uint32(y))) = bV + 1
																					}
																					Fn2540(m, l1, bU, y)
																					a = m.M
																					if U == 0 {
																					} else {
																						bW = *(*int32)(unsafe.Add(a, uint32(U)))
																						if 1073741823 < bW {
																						} else {
																							bX = bW + -1
																							*(*int32)(unsafe.Add(a, uint32(U))) = bX
																							if bX != 0 {
																							} else {
																								Fn2144(m, U)
																								a = m.M
																							}
																						}
																					}
																					bY = *(*int32)(unsafe.Add(a, uint32(y)))
																					if 1073741823 < bY {
																					} else {
																						bZ = bY + -1
																						*(*int32)(unsafe.Add(a, uint32(y))) = bZ
																						if bZ != 0 {
																						} else {
																							Fn2144(m, y)
																							a = m.M
																						}
																					}
																					cy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
																					z = Fn1648(m, cy)
																					a = m.M
																					if z == 0 {
																						b = c
																					} else {
																						b0 = 20
																						V = Fn2541(m, l1, b0)
																						a = m.M
																						b1 = *(*int32)(unsafe.Add(a, uint32(z)))
																						if 1073741823 < b1 {
																						} else {
																							*(*int32)(unsafe.Add(a, uint32(z))) = b1 + 1
																						}
																						Fn2540(m, l1, b0, z)
																						a = m.M
																						if V == 0 {
																						} else {
																							b2 = *(*int32)(unsafe.Add(a, uint32(V)))
																							if 1073741823 < b2 {
																							} else {
																								b3 = b2 + -1
																								*(*int32)(unsafe.Add(a, uint32(V))) = b3
																								if b3 != 0 {
																								} else {
																									Fn2144(m, V)
																									a = m.M
																								}
																							}
																						}
																						b4 = *(*int32)(unsafe.Add(a, uint32(z)))
																						if 1073741823 < b4 {
																						} else {
																							b5 = b4 + -1
																							*(*int32)(unsafe.Add(a, uint32(z))) = b5
																							if b5 != 0 {
																							} else {
																								Fn2144(m, z)
																								a = m.M
																							}
																						}
																						cz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
																						f = Fn1648(m, cz)
																						a = m.M
																						if f == 0 {
																						} else {
																							b6 = 21
																							W = Fn2541(m, l1, b6)
																							a = m.M
																							b7 = *(*int32)(unsafe.Add(a, uint32(f)))
																							if 1073741823 < b7 {
																							} else {
																								*(*int32)(unsafe.Add(a, uint32(f))) = b7 + 1
																							}
																							Fn2540(m, l1, b6, f)
																							a = m.M
																							if W == 0 {
																							} else {
																								b8 = *(*int32)(unsafe.Add(a, uint32(W)))
																								if 1073741823 < b8 {
																								} else {
																									b9 = b8 + -1
																									*(*int32)(unsafe.Add(a, uint32(W))) = b9
																									if b9 != 0 {
																									} else {
																										Fn2144(m, W)
																										a = m.M
																									}
																								}
																							}
																							ca = *(*int32)(unsafe.Add(a, uint32(f)))
																							if 1073741823 < ca {
																							} else {
																								cb = ca + -1
																								*(*int32)(unsafe.Add(a, uint32(f))) = cb
																								if cb != 0 {
																								} else {
																									Fn2144(m, f)
																									a = m.M
																								}
																							}
																						}
																						if f != 0 {
																							cc = 0
																						} else {
																							cc = -1
																						}
																						b = cc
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
						}
					}
				}
			}
		}
	}
	return b
}
func Fn5906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, dE, p, Y, ba, bb, bc, Z, bd, dF, P, aa, be, dG, dH, dI int32
	var w, dJ, dK, dL, dM, dN, dO, dP, ab, bf, bg, b, dQ, dR, dS, dT int32
	var bh, bi, dU, dV, dW, dX, dY, dZ, C, bj, d0, d1, d2, d3, d4, d5 int32
	var q, bk, d6, d7, d8, d9, ea, eb, r, bl, ec, ed, ee, ef, eg, eh int32
	var D, aB, ei, ej, ek, el, em, en, E, bm, eo, ep, eq, er, es, et int32
	var Q, bn, eu, ev, ew, ac, bo, ex, ey, ez, aC, bp, bq, eA, eB, eC int32
	var d, br, eD, aD, eE, eF, s, aE, aF, bs, eG, eH, eI, eJ, eK, eL int32
	var x, eM, R, eN, eO, bt, bu, y, bv, eP, bw, aG, eQ, bx, by, bz int32
	var eR, bA, eS, bB, eT, bC, bD, eU, eV, eW, eX, eY, eZ, t, e0, e1 int32
	var e2, ad, e3, bE, bF, bG, bH, e4, aH, aI, bI, e5, ae, bJ, bK, e6 int32
	var bL, F, bM, e7, bN, e8, bO, bP, bQ, e9, fa, fb, fc, fd, bR, c int32
	var fe, e, bS, ff, fg, fh, bT, n, aJ, bU, fi, fj, fk, fl, fm, fn int32
	var af, fo, ag, bV, fp, fq, bW, fr, bX, fs, bY, bZ, ft, fu, fv, fw int32
	var fx, fy, ah, b0, b1, b2, b3, f, fz, fA, b4, aK, aL, z, ai, u int32
	var aj, b5, aM, fB, b6, b7, fC, b8, b9, fD, fE, ca, cb, fF, fG, cc int32
	var cd, o, aN, S, ce, fH, fI, fJ, cf, fK, aO, aP, fL, cg, fM, aQ int32
	var ch, fN, ak, A, aR, fO, aS, T, fP, al, ci, cj, aT, aU, ck, aV int32
	var cl, am, an, fQ, cm, fR, cn, ao, ap, co, cp, cq, cr, fS, cs, fT int32
	var ct, cu, fU, aW, fV, fW, B, aq, aX, cv, fX, fY, fZ, f0, f1, f2 int32
	var G, cw, f3, f4, H, cx, cy, cz, cA, cB, aY, aZ, f5, I, cC, f6 int32
	var cD, ar, cE, cF, cG, U, cH, f7, f8, cI, f9, as, ga, gb, gc, a0 int32
	var cJ, gd, cK, ge, gf, cL, a1, cM, a2, gg, gh, cN, cO, gi, gj, cP int32
	var gk, cQ, gl, gm, gn, cR, gp, cS, gq, a3, a4, at, cT, g, V, cU int32
	var J, cV, gr, au, cW, cX, cY, cZ, c0, c1, gs, gt, c2, a5, a6, c3 int32
	var c4, c5, c6, gu, c7, gv, a7, gw, gx, c8, gy, gz, c9, gA, gB, gC int32
	var av, gD, gE, da, a8, v, db, dc, dd, de, df, h, i, j, k, l int32
	var dg, dh, di, dj, dk, a9, dl, gF, aw, ax, dm, dn, ay, do, dp, az int32
	var dq, dr, ds, gG, dt, du, dv, dw, W, K, L, N, O, dx, dy int32
	var dz, gH, dA, aA, dB, dC, dD, gI, gJ, gK, gL int64
	_, _, _, _, _, _, _, _, _, _, _, _ = dO, dT, eB, eF, fc, fh, fA, fO, fS, fW, gn, gE
	X = 0
	dz = 0
	dE = m.G0
	p = dE - 48
	m.G0 = p
	Y = l1 + 28
	*(*int64)(unsafe.Add(a, uint32(Y))) = dz
	*(*int64)(unsafe.Add(a, uint32(l1+36))) = dz
	ba = 12
	*(*int32)(unsafe.Add(a, uint32(l1+ba))) = X
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = X
	bb = *(*int32)(unsafe.Add(a, uint32(l0+ba)))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = l2
	bc = 32
	Z = l1 + bc
	bd = p + bc
	dF = m.G0
	P = dF - 16
	m.G0 = P
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if bb == X {
		goto T
	}
	w = Fn2166(m, bb, 16962143)
	a = m.M
	if w != 0 {
		goto U
	}
	b = 0
d:
	m.G0 = P + 16
	if b == 0 {
		v = X
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if dQ == 20216096 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = b
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	dT = Fn4103(m, dS, 16983694, p+16)
	a = m.M
	v = dR
b:
	db = 0
	dc = v
	dd = db
	de = db
W:
	df = 0
	h = dc
	i = df
	j = dd
	k = de
	l = df
a:
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dg == 0 {
		goto X
	}
	Fn2365(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
X:
	dh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dh == 0 {
		goto Y
	}
	Fn2365(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
Y:
	di = l1 + 36
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	if dj == 0 {
		goto Z
	}
	Fn2365(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
Z:
	dk = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	if dk == 0 {
		goto aa
	}
	if h == 0 {
		dt = dk
		goto ab
	}
	a9 = 0
	dl = h
ac:
	gF = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	aw = gF + a9
	if aw == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		goto k
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dm {
		goto k
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dn
	if dn != 0 {
		goto k
	}
	Fn2144(m, ax)
	a = m.M
k:
	ay = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if ay == 0 {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		goto l
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		goto l
	}
	Fn2144(m, ay)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if az == 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dq {
		goto g
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dr
	if dr != 0 {
		goto g
	}
	Fn2144(m, az)
	a = m.M
g:
	ds = dl + -1
	if ds != 0 {
		a9 = a9 + 16
		dl = ds
		goto ac
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	dt = gG
ab:
	Fn2365(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = 0
aa:
	du = -1
	dv = l1 + 40
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if dw == 0 {
		W = du
		K = i
		L = j
		N = k
		O = l
		goto h
	}
	Fn2365(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	W = du
	K = i
	L = j
	N = k
	O = l
h:
	if b == 0 {
		goto m
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dx {
		goto m
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dy
	if dy != 0 {
		goto m
	}
	Fn2144(m, b)
	a = m.M
m:
	if O == 0 {
		goto ad
	}
	Fn2365(m, O)
	a = m.M
ad:
	if K == 0 {
		goto ae
	}
	Fn2365(m, K)
	a = m.M
ae:
	if L == 0 {
		goto af
	}
	Fn2365(m, L)
	a = m.M
af:
	if N == 0 {
		goto ag
	}
	Fn2365(m, N)
	a = m.M
ag:
	m.G0 = p + 48
	return W
T:
	be = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if be == 0 {
		goto ah
	}
	dG = *(*int32)(unsafe.Add(a, uint32(be+4)))
	if dG != 0 {
		b = 0
		goto d
	}
ah:
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, aa, dI, 16920368)
	a = m.M
	b = dH
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bd
	dJ = Fn2184(m, w)
	a = m.M
	if dJ != 0 {
		goto ai
	}
	dK = *(*int32)(unsafe.Add(a, uint32(w+4)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+12)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	dM = 0
	dN = *(*int32)(unsafe.Add(a, _consts[1]))
	dO = Fn4108(m, aa, dN, 16927714, P)
	a = m.M
	ab = dM
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		b = ab
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		b = ab
		goto d
	}
	Fn2144(m, w)
	a = m.M
	b = ab
	goto d
ai:
	dP = Fn868(m, aa, w, 16985065, bd)
	a = m.M
	ab = dP
	goto aj
V:
	bh = 0
	bi = 4
	dU = *(*int32)(unsafe.Add(a, uint32(b+bi)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU+87))))
	if dV&bi != 0 {
		goto ak
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	C = 0
s:
	if C == 0 {
		v = bh
		goto b
	}
	bj = 4
	d0 = *(*int32)(unsafe.Add(a, uint32(b+bj)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0+87))))
	if d1&bj != 0 {
		goto al
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	q = 0
t:
	if q == 0 {
		goto e
	}
	bk = 4
	d6 = *(*int32)(unsafe.Add(a, uint32(b+bk)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6+87))))
	if d7&bk != 0 {
		goto am
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	r = 0
u:
	if r == 0 {
		goto e
	}
	bl = 4
	ec = *(*int32)(unsafe.Add(a, uint32(b+bl)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ec+87))))
	if ed&bl != 0 {
		goto an
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	D = 0
v:
	if D == 0 {
		goto e
	}
	aB = 4
	ei = *(*int32)(unsafe.Add(a, uint32(b+aB)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei+87))))
	if ej&aB != 0 {
		goto ao
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	E = 0
w:
	if E == 0 {
		goto e
	}
	bm = 4
	eo = *(*int32)(unsafe.Add(a, uint32(b+bm)))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo+87))))
	if ep&bm != 0 {
		goto ap
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	Q = 0
x:
	if Q == 0 {
		goto e
	}
	bn = 4
	eu = *(*int32)(unsafe.Add(a, uint32(q+bn)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+87))))
	if ev&bn != 0 {
		goto aq
	}
	Fn4147(m, 16960884, 96)
	a = m.M
	ac = -1
ar:
	if ac < 0 {
		v = 0
		goto b
	}
	bo = 4
	ex = *(*int32)(unsafe.Add(a, uint32(r+bo)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+87))))
	if ey&bo != 0 {
		goto as
	}
	Fn4147(m, 16960884, 96)
	a = m.M
	aC = -1
at:
	if aC < 0 {
		v = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = aC
	bp = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(bp))) = ac
	bq = Fn2362(m, ac<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = bq
	if bq != 0 {
		goto au
	}
	eA = *(*int32)(unsafe.Add(a, _consts[0]))
	eB = Fn1132(m, eA)
	a = m.M
	v = 0
	goto b
ak:
	dW = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(bh < dW) {
		dX = 0
		dY = *(*int32)(unsafe.Add(a, _consts[65]))
		Fn4116(m, dY, 16929500)
		a = m.M
		C = dX
		goto s
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	C = dZ
	goto s
e:
	v = 0
	goto b
al:
	d2 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(1 < d2) {
		d3 = 0
		d4 = *(*int32)(unsafe.Add(a, _consts[65]))
		Fn4116(m, d4, 16929500)
		a = m.M
		q = d3
		goto t
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	q = d5
	goto t
am:
	d8 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(2 < d8) {
		d9 = 0
		ea = *(*int32)(unsafe.Add(a, _consts[65]))
		Fn4116(m, ea, 16929500)
		a = m.M
		r = d9
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b+24)))
	r = eb
	goto u
an:
	ee = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(3 < ee) {
		ef = 0
		eg = *(*int32)(unsafe.Add(a, _consts[65]))
		Fn4116(m, eg, 16929500)
		a = m.M
		D = ef
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b+28)))
	D = eh
	goto v
ao:
	ek = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(aB < ek) {
		el = 0
		em = *(*int32)(unsafe.Add(a, _consts[65]))
		Fn4116(m, em, 16929500)
		a = m.M
		E = el
		goto w
	}
	en = *(*int32)(unsafe.Add(a, uint32(b+32)))
	E = en
	goto w
ap:
	eq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(5 < eq) {
		er = 0
		es = *(*int32)(unsafe.Add(a, _consts[65]))
		Fn4116(m, es, 16929500)
		a = m.M
		Q = er
		goto x
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+36)))
	Q = et
	goto x
aq:
	ew = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ac = ew
	goto ar
as:
	ez = *(*int32)(unsafe.Add(a, uint32(r+8)))
	aC = ez
	goto at
au:
	eC = *(*int32)(unsafe.Add(a, uint32(bp)))
	d = Fn2362(m, eC<<2)
	a = m.M
	if d == 0 {
		goto av
	}
	br = l1 + 20
	eD = *(*int32)(unsafe.Add(a, uint32(br)))
	if eD == 0 {
		goto aw
	}
	aD = 0
	s = aD
	aE = aD
	aF = d
ax:
	bs = 4
	eG = *(*int32)(unsafe.Add(a, uint32(q+bs)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG+87))))
	if eH&bs != 0 {
		goto ay
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	x = 0
y:
	if x == 0 {
		a8 = aD
		goto n
	}
	eM = m.G0
	R = eM - 16
	m.G0 = R
	if x != 0 {
		goto az
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	aA = -1
z:
	m.G0 = R + 16
	eR = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(eR+aE))) = aA
	if aA != -1 {
		goto aA
	}
	bA = 0
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	bB = *(*int32)(unsafe.Add(a, uint32(eS+88)))
	if bB == bA {
		bC = bA
		goto aB
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	bC = eT
aB:
	if bC != 0 {
		goto o
	}
aA:
	bD = 4
	eU = *(*int32)(unsafe.Add(a, uint32(C+bD)))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU+87))))
	if eV&bD != 0 {
		goto aC
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	t = 0
A:
	if t == 0 {
		goto o
	}
	if t != 0 {
		goto aD
	}
	Fn4147(m, 16960771, 714)
	a = m.M
B:
	bL = -1
aE:
	F = bL
C:
	if F != -1 {
		goto aF
	}
	bM = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = *(*int32)(unsafe.Add(a, uint32(e7+88)))
	if bN == bM {
		bO = bM
		goto aG
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	bO = e8
aG:
	if bO != 0 {
		goto o
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(aF))) = F
	bP = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if uint32(bP) <= uint32(F) {
		goto aH
	}
	bQ = s + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(e9) <= uint32(bQ) {
		bR = bP
		goto D
	}
	s = bQ
	aE = aE + 8
	aF = aF + 4
	goto ax
n:
	dc = a8
	dd = 0
	de = d
	goto W
o:
	a8 = 0
	goto n
D:
	c = Fn2362(m, bR<<2)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	e = Fn2362(m, fe)
	a = m.M
	if c == 0 {
		goto E
	}
	if e == 0 {
		goto E
	}
	bS = l1 + 24
	ff = *(*int32)(unsafe.Add(a, uint32(bS)))
	if ff != 0 {
		goto aI
	}
	b3 = 0
aJ:
	f = Fn2363(m, b3, 4)
	a = m.M
	if f != 0 {
		goto aK
	}
	fz = *(*int32)(unsafe.Add(a, _consts[0]))
	fA = Fn1132(m, fz)
	a = m.M
i:
	da = 0
	h = da
	i = da
	j = e
	k = d
	l = c
	goto a
aw:
	fd = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	bR = fd
	goto D
av:
	eE = *(*int32)(unsafe.Add(a, _consts[0]))
	eF = Fn1132(m, eE)
	a = m.M
	v = 0
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[9]))
	fc = Fn4103(m, fb, 16942805, p)
	a = m.M
	a8 = fa
	goto n
ay:
	if s < 0 {
		goto aL
	}
	eI = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if s < eI {
		goto aM
	}
aL:
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn4116(m, eK, 16929500)
	a = m.M
	x = eJ
	goto y
aM:
	eL = *(*int32)(unsafe.Add(a, uint32(q+s<<2+16)))
	x = eL
	goto y
az:
	eN = *(*int32)(unsafe.Add(a, uint32(x+4)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+84)))
	bt = eO & 16777216
	if bt != 0 {
		y = x
		goto F
	}
	bu = Fn507(m, x)
	a = m.M
	if bu != 0 {
		y = bu
		goto F
	}
	aA = -1
	goto z
F:
	bv = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if 15 < uint32(bv) {
		goto aN
	}
	eP = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = base.I64_extend_i32_s(eP * (1 - bv&3))
	bx = 0
aO:
	if bt != 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto p
	}
	Fn2144(m, y)
	a = m.M
p:
	gH = *(*int64)(unsafe.Add(a, uint32(R)+8))
	if bx != 0 {
		goto aP
	}
	dA = gH
aQ:
	aA = dA
	goto z
aN:
	bw = 8
	aG = 1
	eQ = Fn1664(m, y, R+bw, bw, aG, aG, aG)
	a = m.M
	bx = int32(uint32(eQ) >> 31)
	goto aO
aP:
	dA = -1
	goto aQ
aC:
	if s < 0 {
		goto aR
	}
	eW = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if s < eW {
		goto aS
	}
aR:
	eX = 0
	eY = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn4116(m, eY, 16929500)
	a = m.M
	t = eX
	goto A
aS:
	eZ = *(*int32)(unsafe.Add(a, uint32(C+s<<2+16)))
	t = eZ
	goto A
aD:
	e0 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0+87))))
	if e1&1 == 0 {
		e2 = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, e2, 16951298)
		a = m.M
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if !(15 < uint32(ad)) {
		e3 = *(*int32)(unsafe.Add(a, uint32(t+12)))
		F = e3 * (1 - ad&3)
		goto C
	}
	bE = 3
	bF = int32(uint32(ad) >> (uint(bE) % 32))
	bG = ad & bE
	bH = bF<<2 + t
	e4 = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	aH = e4
	aI = bH + 4
	bI = bF + -1
aT:
	if 3 < uint32(aH) {
		goto q
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	ae = e5 | aH<<30
	bJ = bI + -1
	if 0 < bJ {
		aH = ae
		aI = aI + -4
		bI = bJ
		goto aT
	}
	if ae < 0 {
		goto aU
	}
	F = ae * (1 - bG)
	goto C
q:
	e6 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, e6, 16803312)
	a = m.M
	goto B
aU:
	if uint32(bG) < 2 {
		goto q
	}
	bK = -2147483648
	if ae == bK {
		bL = bK
		goto aE
	}
	goto q
aI:
	bT = 0
	n = bT
	aJ = c
aV:
	bU = 4
	fi = *(*int32)(unsafe.Add(a, uint32(r+bU)))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi+87))))
	if fj&bU != 0 {
		goto aW
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	af = 0
G:
	if af != 0 {
		goto aX
	}
	h = bT
	i = 0
	j = e
	k = d
	l = c
	goto a
E:
	fg = *(*int32)(unsafe.Add(a, _consts[0]))
	fh = Fn1132(m, fg)
	a = m.M
	goto i
aY:
	b3 = b2
	goto aJ
aX:
	fo = m.G0
	ag = fo - 16
	m.G0 = ag
	bV = Fn1653(m, af, ag+12)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if fp == 0 {
		goto aZ
	}
	fq = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, fq, 16900847)
	a = m.M
aZ:
	m.G0 = ag + 16
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bV
	if bV != -1 {
		goto a0
	}
	bW = 0
	fr = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = *(*int32)(unsafe.Add(a, uint32(fr+88)))
	if bX == bW {
		bY = bW
		goto a1
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	bY = fs
a1:
	if bY != 0 {
		goto i
	}
a0:
	bZ = 4
	ft = *(*int32)(unsafe.Add(a, uint32(D+bZ)))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ft+87))))
	if fu&bZ != 0 {
		goto a2
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	ah = 0
H:
	if ah == 0 {
		goto i
	}
	b0 = Fn2163(m, ah)
	a = m.M
	if b0 == -1 {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(b0)
	b1 = n + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if uint32(b1) < uint32(b2) {
		n = b1
		aJ = aJ + 4
		goto aV
	}
	goto aY
aW:
	if n < 0 {
		goto a3
	}
	fk = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if n < fk {
		goto a4
	}
a3:
	fl = 0
	fm = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn4116(m, fm, 16929500)
	a = m.M
	af = fl
	goto G
a4:
	fn = *(*int32)(unsafe.Add(a, uint32(r+n<<2+16)))
	af = fn
	goto G
a2:
	if n < 0 {
		goto a5
	}
	fv = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if n < fv {
		goto a6
	}
a5:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn4116(m, fx, 16929500)
	a = m.M
	ah = fw
	goto H
a6:
	fy = *(*int32)(unsafe.Add(a, uint32(D+n<<2+16)))
	ah = fy
	goto H
aK:
	b4 = l1 + 20
	aK = *(*int32)(unsafe.Add(a, uint32(b4)))
	aL = l1 + 24
	z = *(*int32)(unsafe.Add(a, uint32(aL)))
	if z == 0 {
		goto f
	}
	if uint32(aK) < 2 {
		goto a7
	}
	ai = d
	u = 0
	aj = 2
a8:
	b5 = ai + 4
	aM = *(*int32)(unsafe.Add(a, uint32(b5)))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(e+aM))))
	if fB == 0 {
		o = u
		goto c
	}
	b6 = aM << 2
	b7 = f + b6
	fC = *(*int32)(unsafe.Add(a, uint32(b7)))
	if fC != 0 {
		o = u
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c+b6)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(e+b9))))
	if fD != 0 {
		goto a9
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c+b9<<2)))
	ca = b8 - fE
	if ca != 0 {
		cd = ca
		goto ba
	}
a9:
	if uint32(z+-1) <= uint32(aM) {
		o = u
		goto c
	}
	if uint32(aK) <= uint32(aj) {
		o = u
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(e+cb))))
	if fF != 0 {
		o = u
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c+cb<<2)))
	cc = b8 - fG
	if cc == 0 {
		o = u
		goto c
	}
	cd = cc
ba:
	*(*int32)(unsafe.Add(a, uint32(b7))) = cd
	o = u + 1
c:
	if uint32(aK) <= uint32(aj) {
		goto bb
	}
	if z != o {
		ai = b5
		u = o
		aj = aj + 1
		goto a8
	}
bb:
	if uint32(z) <= uint32(o) {
		goto f
	}
a7:
	if z == 1 {
		aP = 0
		goto bc
	}
	aN = 0
	S = f
bd:
	ce = e + aN
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if fH == 0 {
		goto I
	}
	fI = *(*int32)(unsafe.Add(a, uint32(S)))
	if fI != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 3600
I:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(ce+1))))
	if fJ == 0 {
		goto J
	}
	cf = S + 4
	fK = *(*int32)(unsafe.Add(a, uint32(cf)))
	if fK != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = 3600
J:
	aO = aN + 2
	if z&-2 != aO {
		aN = aO
		S = S + 8
		goto bd
	}
	if z&1 == 0 {
		goto f
	}
	aP = aO
bc:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(e+aP))))
	if fL == 0 {
		goto f
	}
	cg = f + aP<<2
	fM = *(*int32)(unsafe.Add(a, uint32(cg)))
	if fM != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = 3600
f:
	aQ = 0
	ch = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	fN = *(*int32)(unsafe.Add(a, uint32(aL)))
	ak = *(*int32)(unsafe.Add(a, uint32(b4)))
	if ak == aQ {
		goto K
	}
	A = ak << 3
	aR = Fn2362(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR
	if aR == 0 {
		goto L
	}
	fO = base.B2i32(A == 0)
	if A == 0 {
		goto be
	}
	base.MemoryCopy(m, aR, ch, A)
be:
	aS = Fn2362(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+36))) = aS
	if aS == 0 {
		goto L
	}
	if A == 0 {
		goto bf
	}
	base.MemoryCopy(m, aS, ch, A)
bf:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(fN) <= 1 {
		goto bg
	}
	fP = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(c+fP<<2)))
	if al < T {
		goto bh
	}
	ci = T
bi:
	if T < al {
		goto bj
	}
	cj = T
bk:
	dC = base.I64_extend_i32_s(ci)
	dD = base.I64_extend_i32_s(cj)
bl:
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	gI = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = gI + dD
	aU = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	gJ = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(aU))) = gJ + dC
	if ak == 1 {
		goto K
	}
	ck = 8
	aV = d
	cl = ak + -1
	am = aT + ck
	an = aU + ck
bm:
	fQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	gK = *(*int64)(unsafe.Add(a, uint32(am)))
	cm = aV + 4
	fR = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = 2
	ao = *(*int32)(unsafe.Add(a, uint32(c+fR<<(uint(cn)%32))))
	ap = *(*int32)(unsafe.Add(a, uint32(c+fQ<<(uint(cn)%32))))
	if ap < ao {
		goto bn
	}
	co = ap
bo:
	*(*int64)(unsafe.Add(a, uint32(am))) = gK + base.I64_extend_i32_s(co)
	gL = *(*int64)(unsafe.Add(a, uint32(an)))
	if ao < ap {
		goto bp
	}
	cp = ap
bq:
	*(*int64)(unsafe.Add(a, uint32(an))) = gL + base.I64_extend_i32_s(cp)
	cq = 8
	cr = cl + -1
	if cr != 0 {
		aV = cm
		cl = cr
		am = am + cq
		an = an + cq
		goto bm
	}
K:
	cs = 0
br:
	if cs != 0 {
		h = aQ
		i = f
		j = e
		k = d
		l = c
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aL)))
	ct = Fn2362(m, fT<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+96))) = ct
	if ct == 0 {
		goto bs
	}
	cu = l1 + 24
	fU = *(*int32)(unsafe.Add(a, uint32(cu)))
	if fU != 0 {
		goto bt
	}
	I = 0
bu:
	cC = l1 + 20
	f6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = Fn2363(m, f6, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = cD
	if cD == 0 {
		goto bv
	}
	ar = *(*int32)(unsafe.Add(a, uint32(cC)))
	if ar == 0 {
		goto M
	}
	if ar == 1 {
		cJ = 0
		goto bw
	}
	cE = 0
	cF = l1 + 96
	cG = l1 + 40
	U = cE
	cH = cE
bx:
	f7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)))
	cI = d + U
	f9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(f7+U))) = f8 + f9<<(uint(as)%32)
	ga = *(*int32)(unsafe.Add(a, uint32(cG)))
	gb = *(*int32)(unsafe.Add(a, uint32(cF)))
	gc = *(*int32)(unsafe.Add(a, uint32(cI+as)))
	*(*int32)(unsafe.Add(a, uint32(ga+U+as))) = gb + gc<<(uint(as)%32)
	a0 = cH + 2
	if ar&-2 != a0 {
		U = U + 8
		cH = a0
		goto bx
	}
	if ar&1 == 0 {
		goto M
	}
	cJ = a0
bw:
	gd = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	cK = cJ << 2
	ge = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	gf = *(*int32)(unsafe.Add(a, uint32(d+cK)))
	*(*int32)(unsafe.Add(a, uint32(gd+cK))) = ge + gf<<4
M:
	cL = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if cL == 0 {
		goto N
	}
	a1 = e
	cM = cL
	a2 = 0
by:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if gg != 0 {
		goto bz
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(l1+44))) = gh - a2
bA:
	cO = l1 + 44
	gi = *(*int32)(unsafe.Add(a, uint32(cO)))
	if gi != 0 {
		goto N
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = gj
N:
	cP = Fn2163(m, Q)
	a = m.M
	if cP < 0 {
		h = I
		i = f
		j = e
		k = d
		l = c
		goto a
	}
	if cP == 0 {
		goto bB
	}
	gk = Fn5919(m, l0, Q, l1+48)
	a = m.M
	if gk != 0 {
		h = I
		i = f
		j = e
		k = d
		l = c
		goto a
	}
j:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if 1 < uint32(c6) {
		goto bC
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(l1+92))))
	if gu != 0 {
		goto bD
	}
bC:
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+100))) = uint8(c7)
	W = c7
	K = f
	L = e
	N = d
	O = c
	goto h
L:
	fS = Fn4137(m)
	a = m.M
	cs = -1
	goto br
bg:
	dB = base.I64_extend_i32_s(T)
	dC = dB
	dD = dB
	goto bl
bh:
	ci = al
	goto bi
bj:
	cj = al
	goto bk
bn:
	co = ao
	goto bo
bp:
	cp = ao
	goto bq
bE:
	B = aW
	aq = aW
	aX = aW
bF:
	cv = 4
	fX = *(*int32)(unsafe.Add(a, uint32(E+cv)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(fX+87))))
	if fY&cv != 0 {
		goto bG
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	G = 0
O:
	if G == 0 {
		h = B
		i = f
		j = e
		k = d
		l = c
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c+aq)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f+aq)))
	f4 = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	H = f4 + aX
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 0
	*(*int32)(unsafe.Add(a, uint32(H+12))) = cw
	*(*int32)(unsafe.Add(a, uint32(H+8))) = cx
	cy = Fn5922(m, l0, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = cy
	cz = -1
	if cy == cx {
		aY = cz
		goto P
	}
	cA = Fn5922(m, l0, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H+4))) = cA
	if cA == 0 {
		aY = cz
		goto P
	}
	cB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cB {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cB + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(H+8))) = G
	aY = 0
P:
	if aY != 0 {
		goto bI
	}
	aZ = B + 1
	f5 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if uint32(f5) <= uint32(aZ) {
		I = aZ
		goto bu
	}
	B = aZ
	aq = aq + 4
	aX = aX + 16
	goto bF
bs:
	fV = *(*int32)(unsafe.Add(a, _consts[0]))
	fW = Fn1132(m, fV)
	a = m.M
	h = aQ
	i = f
	j = e
	k = d
	l = c
	goto a
bt:
	aW = 0
	goto bE
bI:
	h = B + 1
	i = f
	j = e
	k = d
	l = c
	goto a
bG:
	if B < 0 {
		goto bJ
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if B < fZ {
		goto bK
	}
bJ:
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn4116(m, f1, 16929500)
	a = m.M
	G = f0
	goto O
bK:
	f2 = *(*int32)(unsafe.Add(a, uint32(E+B<<2+16)))
	G = f2
	goto O
bv:
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	gE = Fn1132(m, gD)
	a = m.M
	h = I
	i = f
	j = e
	k = d
	l = c
	goto a
bz:
	cN = cM + -1
	if cN != 0 {
		a1 = a1 + 1
		cM = cN
		a2 = a2 + -16
		goto by
	}
	goto bA
bB:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if cQ == 0 {
		gl = 0
		gm = *(*int32)(unsafe.Add(a, _consts[9]))
		gn = Fn4103(m, gm, 17016444, gl)
		a = m.M
		h = I
		i = f
		j = e
		k = d
		l = c
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if cR != 0 {
		goto bL
	}
	cS = cQ + -1
bM:
	gq = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	a3 = gq + cS<<4
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	at = 0
	cT = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	g = l1 + 48
	V = Fn5922(m, l0, cT)
	a = m.M
	if V == at {
		goto Q
	}
	cU = 0
	J = Fn5922(m, l0, cU)
	a = m.M
	if J == cU {
		goto bN
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cV + 1
bO:
	gr = 1
	au = 0
	cW = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+45)) = uint16(cW)
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(gr)
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(cW)
Q:
	c1 = a3 + 4
	gs = *(*int32)(unsafe.Add(a, uint32(c1)))
	gt = Fn2163(m, gs)
	a = m.M
	if gt == 0 {
		goto j
	}
	c2 = l1 + 52
	a5 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < c3 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = c3 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(c2))) = a6
	c4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c4 {
		goto j
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = c5
	if c5 != 0 {
		goto j
	}
	Fn2144(m, a5)
	a = m.M
	goto j
bL:
	gp = *(*int32)(unsafe.Add(a, uint32(d+cR<<2+-4)))
	cS = gp
	goto bM
bN:
	cX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cX {
		goto R
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cY
	if cY != 0 {
		goto R
	}
	Fn2144(m, V)
	a = m.M
R:
	if J == 0 {
		goto r
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cZ {
		goto r
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c0
	if c0 != 0 {
		goto r
	}
	Fn2144(m, J)
	a = m.M
r:
	goto Q
bD:
	if c6 == 0 {
		gv = 1
		*(*uint8)(unsafe.Add(a, uint32(l1+100))) = uint8(gv)
		W = 0
		K = f
		L = e
		N = d
		O = c
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	gw = *(*int32)(unsafe.Add(a, uint32(a7)))
	gx = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	c8 = Fn2162(m, gw, gx, 2)
	a = m.M
	if c8 < 1 {
		av = c8
		goto S
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	gz = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	c9 = Fn2162(m, gy, gz, 2)
	a = m.M
	if c9 < 1 {
		av = c9
		goto S
	}
	gA = *(*int32)(unsafe.Add(a, uint32(a7+8)))
	gB = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	gC = Fn2162(m, gA, gB, 2)
	a = m.M
	av = gC
S:
	if av < 0 {
		h = I
		i = f
		j = e
		k = d
		l = c
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+100))) = uint8(av)
	W = 0
	K = f
	L = e
	N = d
	O = c
	goto h
}
func Fn6039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, e0, b, e1, cE, bD, ac, cF, cG, K, u, bE, e2, aI, e3, e4 int32
	var cH, e5, e6, e7, cI, e8, cJ, e9, fa, fb, fc, fd, ad, cK, cL, cM int32
	var fe, ff, cN, cO, bF, cP, cQ, fg, fh, bG, bH, cR, cS, bI, cT, cU int32
	var bJ, aJ, L, fi, fj, fk, N, fl, fm, fn, cV, fo, cW, cX, cY, cZ int32
	var fp, c0, fq, c1, ae, af, ag, c2, c3, c4, c5, c6, c7, c8, fr, aK int32
	var aL, bK, v, bL, Q, ah, fs, ft, aM, O, c9, fu, fv, fw, da, bM int32
	var q, e, db, c, ai, dc, dd, bN, fx, fy, de, df, w, R, S, dg int32
	var dh, di, dj, bO, bP, dk, bQ, dl, aj, aN, bR, aO, fz, bS, fA, dm int32
	var fB, bT, fC, dn, bU, fD, do, bV, fE, fF, dp, dq, aP, aQ, bW, aR int32
	var dr, aS, ds, aT, dt, du, dv, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var i, ak, aU, al, f, g, x, y, z, A, aV, am, dw, B, C, dx int32
	var fG, an, dy, dz, ao, fH, ap, dA, dB, aq, fI, ar, dC, dD, dE, as int32
	var fJ, dF, D, j, k, fK, aW, b6, fL, dG, dH, dI, b7, b8, aX, T int32
	var U, aY, dJ, fM, dK, dL, fN, dM, fO, fP, fQ, b9, ca, fR, fS, dN int32
	var dO, fT, dP, dQ, dR, aZ, cb, at, dS, cc, dT, dU, dV, E, F, dW int32
	var fU, au, dX, dY, av, fV, aw, dZ, d0, ax, fW, ay, d1, d2, d3, az int32
	var fX, d4, G, l, n, fY, a0, cd, fZ, d5, d6, d7, ce, cf, a1, V int32
	var W, a2, d8, f0, d9, ea, f1, d, P, s, X, a3, eb, f2, f3, f4 int32
	var cg, ch, f5, f6, ec, ed, f7, f8, f9, Y, ee, ga, gb, gc, ci, gd int32
	var ef, eg, H, I, eh, ge, aA, ei, ej, aB, gf, aC, ek, el, aD, gg int32
	var aE, em, en, eo, aF, gh, ep, J, o, p, gi, a4, cj, gj, eq, er int32
	var es, ck, cl, a5, Z, aa, a6, et, gk, eu, ev, gl, ew, ex, ey, ez int32
	var a7, cm, eA, gm, a8, a9, ba, bb, aG, eB, cn, eC, co, eD, eE, bc int32
	var ab, gn, cp, bd, be, bf, cq, aH, cr, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, cs, eF, eG, ct, eH, cu, eI, cv, eJ, eK, gp, eL, eM int32
	var eN, cw, cx, eO, eP, eQ, gq, gr, gs, cy, gt, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, eR, gu, gv, gw, cz, gx, eS, eT, gy, gz, gA int32
	var cA, gB, cB, eU, eV, cC, gC, gD, cD, gE, eW, eX, bA, eY, eZ, bB int32
	var gF, gG, h, gH, gI int32
	var r, bC int64
	_, _, _, _, _, _, _, _, _, _ = fd, fo, fv, fP, f3, f9, gb, gr, gv, gz
	t = 0
	e0 = m.G0
	b = e0 - 176
	m.G0 = b
	if l3 == t {
		cE = t
		goto aj
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	cE = e1
aj:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	if l1 == bD {
		goto y
	}
	if l2 != 1 {
		goto y
	}
	if l3 == 0 {
		K = l1
		goto ak
	}
y:
	ac = 0
	cF = 1
	cG = Fn4244(m, l1, l2, ac, l3, 20447804, cF, cF, ac, ac, b+112)
	a = m.M
	if cG == ac {
		h = ac
		goto a
	}
	K = cG
ak:
	u = *(*int32)(unsafe.Add(a, uint32(K)))
	bE = b + 64
	e2 = m.G0
	aI = e2 - 16
	m.G0 = aI
	if u != 0 {
		goto al
	}
	Fn515(m, bE)
	a = m.M
	ad = 1
j:
	m.G0 = aI + 16
	if ad == 0 {
		h = 0
		goto a
	}
	cK = cE + l2
	cL = cK + -1
	if cL != 0 {
		goto am
	}
	cM = 0
	fe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c4 = cM
	c5 = fe
	c6 = ff
	c7 = 1
	c8 = cM
an:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = c4
	aL = c5
	bK = c6
	v = c7
	bL = c8
	Q = base.B2i32(fr != 0)
z:
	ah = 0
	fs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = base.B2i32(Q == ah) | base.B2i32(fs == ah) | base.B2i32(ft == ah)
	if aM != 0 {
		O = ah
		goto ao
	}
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bC
	O = b + 16
ao:
	if aK != 0 {
		goto ap
	}
	q = 17588544
	e = ah
aq:
	db = 3
	c = Fn743(m, int32(uint32(aL+db)>>2)*db, 0)
	a = m.M
	if c != 0 {
		goto ar
	}
	ai = 0
	if e == ai {
		h = ai
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		h = ai
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dd
	if dd != 0 {
		h = ai
		goto a
	}
	Fn2144(m, e)
	a = m.M
	h = ai
a:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if gH == 0 {
		goto as
	}
	Fn515(m, b+64)
	a = m.M
as:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gI == 0 {
		goto at
	}
	Fn515(m, b+16)
	a = m.M
at:
	m.G0 = b + 176
	return h
al:
	e3 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3+87))))
	if e4&16 == 0 {
		goto au
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u+16)))
	if cH&64 != 0 {
		goto av
	}
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, e6, 16810890)
	a = m.M
	ad = e5
	goto j
au:
	cJ = 0
	e9 = Fn516(m, u, bE, cJ)
	a = m.M
	if e9 != 0 {
		goto aw
	}
	ad = 131072
	goto j
av:
	if cH&32 == 0 {
		goto ax
	}
	cI = u + 20
ay:
	*(*int32)(unsafe.Add(a, uint32(bE))) = cI
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = e8
	ad = 1
	goto j
ax:
	e7 = *(*int32)(unsafe.Add(a, uint32(u+28)))
	cI = e7
	goto ay
aw:
	fa = *(*int32)(unsafe.Add(a, uint32(u+4)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa+12)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = fb
	fc = *(*int32)(unsafe.Add(a, _consts[1]))
	fd = Fn4103(m, fc, 17045398, aI)
	a = m.M
	ad = cJ
	goto j
am:
	cN = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if cN != 0 {
		goto az
	}
	bG = cL
	bH = -1
aA:
	cR = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if cR != 0 {
		goto aB
	}
	bJ = bG
	aJ = 1
aC:
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if L == 0 {
		cX = bJ
		goto A
	}
	fi = *(*int32)(unsafe.Add(a, uint32(L+4)))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(fi+87))))
	if fj&8 != 0 {
		goto aD
	}
	fk = m.G0
	N = fk - 16
	m.G0 = N
	fl = *(*int32)(unsafe.Add(a, _consts[1]))
	if L != 20198636 {
		goto aE
	}
	cV = 16920033
aF:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 16841824
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 17042609
	*(*int32)(unsafe.Add(a, uint32(N))) = 17000772
	fo = Fn4103(m, fl, 16847981, N)
	a = m.M
	m.G0 = N + 16
	h = 0
	goto a
az:
	cO = 0
	bF = Fn2163(m, cN)
	a = m.M
	if bF < cO {
		h = cO
		goto a
	}
	cP = cK + -2
	if cP != 0 {
		bG = cP
		bH = bF
		goto aA
	}
	cQ = 0
	fg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aK = cQ
	aL = fg
	bK = fh
	v = 1
	bL = cQ
	Q = bF
	goto z
k:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bH != -1 {
		aK = ae
		aL = c2
		bK = c3
		v = af
		bL = ag
		Q = bH
		goto z
	}
	c4 = ae
	c5 = c2
	c6 = c3
	c7 = af
	c8 = ag
	goto an
aB:
	cS = 0
	bI = Fn2163(m, cR)
	a = m.M
	if bI < cS {
		h = cS
		goto a
	}
	cT = bG + -1
	if cT != 0 {
		bJ = cT
		aJ = bI
		goto aC
	}
	cU = 0
	ae = cU
	af = bI
	ag = cU
	goto k
A:
	cY = *(*int32)(unsafe.Add(a, uint32(K+16)))
	if cY == 0 {
		goto B
	}
	cZ = 0
	fp = Fn516(m, cY, b+16, cZ)
	a = m.M
	if fp != 0 {
		h = cZ
		goto a
	}
	if 2 <= uint32(cX) {
		goto B
	}
	ae = L
	af = aJ
	ag = 0
	goto k
aD:
	cW = bJ + -1
	if cW != 0 {
		cX = cW
		goto A
	}
	ae = L
	af = aJ
	ag = 0
	goto k
aE:
	fm = *(*int32)(unsafe.Add(a, uint32(L+4)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+12)))
	cV = fn
	goto aF
B:
	c0 = 0
	fq = *(*int32)(unsafe.Add(a, uint32(K+20)))
	c1 = Fn2163(m, fq)
	a = m.M
	if c1 < c0 {
		h = c0
		goto a
	}
	ae = L
	af = aJ
	ag = c1
	goto k
C:
	h = 0
	goto a
ap:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c9 == 20198044 {
		goto D
	}
	fu = Fn2627(m, c9, 20198044)
	a = m.M
	if fu != 0 {
		goto D
	}
	fv = Fn4136(m)
	a = m.M
	da = 0
aG:
	bM = Fn6040(m, da, aK, 64, 61)
	a = m.M
	if bM == 0 {
		goto C
	}
	q = bM + 16
	e = bM
	goto aq
D:
	fw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	da = fw
	goto aG
ar:
	bN = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if bN == 0 {
		de = c
		goto E
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if fx == 0 {
		goto aH
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bN+20)))
	df = fy
aI:
	w = aL
	R = bK
	S = df
	dg = t
	dh = t
	di = t
	dj = t
	bO = t
	bP = t
aJ:
	if uint32(w) < 4 {
		aQ = w
		bW = R
		aR = S
		goto F
	}
	dk = 4
	bQ = base.I32_div_s(w, dk)
	if w < dk {
		dr = w
		aS = R
		ds = S
		goto aK
	}
	dl = 0
	aj = S
	aN = dl
	bR = dl
aL:
	aO = R + aN
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aO+1))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(q+fz))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(q+fA))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aO+2))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(q+fB))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(aO+3))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(q+fC))))
	if uint32((bS|dm|bT|dn)&255) <= 63 {
		goto aM
	}
	dq = bR
	aP = aN
aN:
	if aP < 1 {
		aQ = w
		bW = R
		aR = S
		goto F
	}
	aQ = w - aP
	bW = R + aP
	aR = S + dq&1073741823*3
F:
	if aQ == 0 {
		cB = aR
		goto m
	}
	dr = aQ
	aS = bW
	ds = aR
aK:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if v == 0 {
		dv = dg
		goto G
	}
	dt = 0
	if aT != 61 {
		dv = dt
		goto G
	}
	du = 0
	bZ = 0
	b0 = dt
	b1 = du
	b2 = du
	b3 = dj
	b4 = bO
	b5 = bP
H:
	i = aT
	ak = dr
	aU = bZ
	al = aS
	f = ds
	g = b0
	x = b1
	y = b2
	z = b3
	A = b4
	aV = b5
n:
	switch aU {
	case 0:
		goto aO
	case 1:
		goto aP
	default:
	}
	if Q == 0 {
		d = y
		goto f
	}
	if aM != 0 {
		goto I
	}
	dT = int32(1) << (uint(i&7) % 32)
	dU = b + 144 + int32(uint32(i)>>3)
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if dT&dV != 0 {
		d = y
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(O)))
	F = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dW = 0
	if E&3 == dW {
		goto J
	}
	if F == 0 {
		goto J
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if fU != i&255 {
		goto aQ
	}
	V = E
	W = F
g:
	a2 = V
	d8 = W
aR:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if f0 != i&255 {
		goto aS
	}
	ea = a2
aT:
	if ea == 0 {
		goto I
	}
	f1 = int32(int64(dV) | int64(dT))
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(f1)
	d = y
f:
	P = ak + -1
	if P == 0 {
		goto aU
	}
	s = al + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	a3 = base.B2i32(X == 61)
	if v == 0 {
		goto K
	}
	if X != 61 {
		goto K
	}
	bg = X
	bh = P
	bi = s
	bj = f
	bk = g
	bl = x
	bm = d
	bn = z
	bo = s
	bp = a3
o:
	i = bg
	ak = bh
	aU = 0
	al = bi
	f = bj
	g = bk
	x = bl
	y = bm
	z = bn
	A = bo
	aV = bp
	goto n
E:
	df = de
	goto aI
aH:
	de = bN + 16
	goto E
b:
	if e == 0 {
		goto p
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eW {
		goto p
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eX
	if eX != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	if c == 0 {
		goto L
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if bA == 0 {
		goto q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eY {
		goto q
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eZ
	if eZ != 0 {
		goto q
	}
	Fn2144(m, bA)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, _consts[3]))
	gF = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[66])))
	if gF != 0 {
		goto aV
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(c))) = gG
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[66]))) = 1
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[67]))) = c
aW:
	goto C
m:
	if e == 0 {
		goto r
	}
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eU {
		goto r
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eV
	if eV != 0 {
		goto r
	}
	Fn2144(m, e)
	a = m.M
r:
	cC = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if cC == 0 {
		cD = c
		goto M
	}
	gC = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if gC == 0 {
		goto aX
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cC+20)))
	cD = gD
M:
	gE = Fn744(m, c, cB-cD)
	a = m.M
	h = gE
	goto a
aY:
	dq = bQ
	aP = bQ << 2
	goto aN
aM:
	bU = 2
	fD = dn | bT<<6
	*(*uint8)(unsafe.Add(a, uint32(aj+bU))) = uint8(fD)
	do = 1
	bV = 4
	fE = int32(uint32(bT&252)>>(uint(bU)%32)) | bS<<(uint(bV)%32)
	*(*uint8)(unsafe.Add(a, uint32(aj+do))) = uint8(fE)
	fF = int32(uint32(bS&240)>>(uint(bV)%32)) | dm<<(uint(bU)%32)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(fF)
	dp = bR + do
	if bQ != dp {
		aj = aj + 3
		aN = aN + bV
		bR = dp
		goto aL
	}
	goto aY
aZ:
	bZ = 2
	b0 = bY
	b1 = bY
	b2 = bY
	b3 = bX
	b4 = bO
	b5 = base.B2i32(aT == 61)
	goto H
G:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(q+aT))))
	if !(63 < uint32(bX)) {
		bZ = 1
		b0 = dv
		b1 = dh
		b2 = di
		b3 = bX
		b4 = aS
		b5 = bP
		goto H
	}
	bY = 0
	goto aZ
a0:
	i = X
	ak = P
	aU = 1
	y = d
	z = Y
	A = s
	aV = a3
	goto n
s:
	if bL == 0 {
		cB = cw
		goto m
	}
	if eO&255 == 0 {
		cB = cw
		goto m
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if eT == 20198044 {
		goto N
	}
	gy = Fn2627(m, eT, 20198044)
	a = m.M
	if gy != 0 {
		goto N
	}
	gz = Fn4136(m)
	a = m.M
	cA = 0
a1:
	if cA == 0 {
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(cA)))
	Fn4116(m, gB, 16808290)
	a = m.M
	goto b
O:
	eR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if eR == 20198044 {
		goto P
	}
	gu = Fn2627(m, eR, 20198044)
	a = m.M
	if gu != 0 {
		goto P
	}
	gv = Fn4136(m)
	a = m.M
	cz = 0
a2:
	if cz == 0 {
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cz)))
	if d+g == 4 {
		goto a3
	}
	eS = 16947632
a4:
	Fn4116(m, gx, eS)
	a = m.M
	goto b
l:
	i = bq
	ak = br
	aU = 2
	al = bs
	f = bt
	g = bu
	x = bv
	y = bw
	z = bx
	A = by
	aV = bz
	goto n
a5:
	bq = aG
	br = ba
	bs = bb
	bt = a9
	bu = 2
	bv = a8
	bw = 0
	bx = cn
	by = cm
	bz = eB
	goto l
Q:
	if v == 0 {
		goto s
	}
	if cx == 0 {
		goto s
	}
	if 3 < cx+eP {
		goto s
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if eQ == 20198044 {
		goto R
	}
	gq = Fn2627(m, eQ, 20198044)
	a = m.M
	if gq != 0 {
		goto R
	}
	gr = Fn4136(m)
	a = m.M
	cy = 0
a6:
	if cy == 0 {
		goto b
	}
	gt = *(*int32)(unsafe.Add(a, uint32(cy)))
	Fn4116(m, gt, 16905048)
	a = m.M
	goto b
S:
	cw = eL
	cx = eM
	eO = eN
	eP = 0
	goto Q
a7:
	bq = aH
	br = bf
	bs = cq
	bt = be
	bu = 3
	bv = bd
	bw = 0
	bx = cs
	by = ab
	bz = cr
	goto l
T:
	gp = cu<<6 | cv
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(gp)
	w = eF + -1
	R = eG + 2
	S = ct + 1
	dg = eH
	dh = cu
	di = eI
	dj = cv
	bO = eJ
	bP = eK
	goto aJ
U:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(q+aH))))
	if 63 < uint32(cs) {
		goto a7
	}
	eF = bf
	eG = ab
	ct = be
	eH = cp
	cu = bd
	eI = eE
	cv = cs
	eJ = ab
	eK = cr
	goto T
V:
	gn = eD<<4 | int32(uint32(bc)>>2)
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(gn)
	cp = 3
	bd = bc & cp
	be = co + 1
	bf = eC + -1
	if bf == 0 {
		eL = be
		eM = cp
		eN = bd
		goto S
	}
	cq = ab + 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	cr = base.B2i32(aH == 61)
	if v == 0 {
		goto U
	}
	if aH != 61 {
		goto U
	}
	bg = aH
	bh = bf
	bi = cq
	bj = be
	bk = 3
	bl = bd
	bm = 0
	bn = bc
	bo = ab
	bp = cr
	goto o
W:
	eA = 2
	gm = ey<<(uint(eA)%32) | int32(uint32(a7)>>4)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(gm)
	a8 = a7 & 15
	a9 = f + 1
	ba = ew + -1
	if ba == 0 {
		eL = a9
		eM = eA
		eN = a8
		goto S
	}
	bb = ex + 2
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	eB = base.B2i32(aG == 61)
	if v == 0 {
		goto X
	}
	if aG != 61 {
		goto X
	}
	bg = aG
	bh = ba
	bi = bb
	bj = a9
	bk = 2
	bl = a8
	bm = 0
	bn = a7
	bo = cm
	bp = eB
	goto o
a8:
	if Q == 0 {
		goto t
	}
	if d == 0 {
		goto t
	}
	if aM != 0 {
		goto O
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	if eg&32 != 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(O)))
	I = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eh = 0
	if H&3 == eh {
		goto Y
	}
	if I == 0 {
		goto Y
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ge != 61 {
		goto a9
	}
	Z = H
	aa = I
h:
	a6 = Z
	et = aa
ba:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if gk != 61 {
		goto bb
	}
	ev = a6
bc:
	if ev == 0 {
		goto O
	}
	gl = eg | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(gl)
t:
	switch g {
	default:
		goto a0
	case 1:
		ew = P
		ex = al
		ey = x
		ez = d
		a7 = Y
		cm = s
		goto W
	case 2:
		eC = P
		co = f
		eD = x
		eE = d
		bc = Y
		ab = s
		goto V
	case 3:
		eF = P
		eG = al
		ct = f
		eH = g
		cu = x
		eI = d
		cv = Y
		eJ = s
		eK = a3
		goto T
	}
I:
	ee = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ee == 20198044 {
		goto Z
	}
	ga = Fn2627(m, ee, 20198044)
	a = m.M
	if ga != 0 {
		goto Z
	}
	gb = Fn4136(m)
	a = m.M
	ci = 0
bd:
	if ci == 0 {
		goto b
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ci)))
	if aV != 0 {
		goto be
	}
	ef = 16947779
bf:
	Fn4116(m, gd, ef)
	a = m.M
	goto b
K:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q+X))))
	if uint32(Y) <= 63 {
		goto a8
	}
	bq = X
	br = P
	bs = s
	bt = f
	bu = g
	bv = x
	bw = d
	bx = Y
	by = s
	bz = a3
	goto l
u:
	eb = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if eb == 20198044 {
		goto aa
	}
	f2 = Fn2627(m, eb, 20198044)
	a = m.M
	if f2 != 0 {
		goto aa
	}
	f3 = Fn4136(m)
	a = m.M
	cg = 0
bg:
	if cg == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if ch == 0 {
		ec = c
		goto ab
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if f5 == 0 {
		goto bh
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ch+20)))
	ed = f6
bi:
	f7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	f8 = base.I32_div_s(f-ed, int32(3))
	*(*int32)(unsafe.Add(a, uint32(b))) = f8<<2 | 1
	f9 = Fn4103(m, f7, 17001082, b)
	a = m.M
	goto b
aP:
	aZ = ak + -1
	if aZ == 0 {
		goto u
	}
	cb = A + 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	dS = base.B2i32(at == 61)
	if v == 0 {
		goto ac
	}
	if at != 61 {
		goto ac
	}
	bg = at
	bh = aZ
	bi = cb
	bj = f
	bk = 1
	bl = z
	bm = 0
	bn = z
	bo = A
	bp = dS
	goto o
aO:
	am = y + 1
	if g < 2 {
		goto bj
	}
	if am+g < 5 {
		d = am
		goto f
	}
bj:
	if Q == 0 {
		d = am
		goto f
	}
	if aM != 0 {
		goto bk
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	if dw&32 != 0 {
		d = am
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(O)))
	C = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dx = 0
	if B&3 == dx {
		goto ad
	}
	if C == 0 {
		goto ad
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if fG != 61 {
		goto bl
	}
	T = B
	U = C
i:
	aY = T
	dJ = U
bm:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if fM != 61 {
		goto bn
	}
	dL = aY
bo:
	if dL != 0 {
		fN = dw | 32
		*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(fN)
		d = am
		goto f
	}
bk:
	if g == 1 {
		goto u
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if dM == 20198044 {
		goto ae
	}
	fO = Fn2627(m, dM, 20198044)
	a = m.M
	if fO != 0 {
		goto ae
	}
	fP = Fn4136(m)
	a = m.M
	b9 = 0
bp:
	if b9 == 0 {
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if ca == 0 {
		dN = c
		goto af
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if fR == 0 {
		goto bq
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ca+20)))
	dO = fS
br:
	fT = *(*int32)(unsafe.Add(a, uint32(b9)))
	dP = 16947666
	if f == dO {
		goto bs
	}
	dQ = dP
bt:
	if g != 0 {
		goto bu
	}
	dR = dQ
bv:
	Fn4116(m, fT, dR)
	a = m.M
	goto b
v:
	dL = 0
	goto bo
c:
	if D == 0 {
		goto v
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if fK == 61 {
		b8 = j
		aX = k
		goto ag
	}
	if uint32(k) < 4 {
		b8 = j
		aX = k
		goto ag
	}
	aW = j
	b6 = k
bw:
	fL = *(*int32)(unsafe.Add(a, uint32(aW)))
	dG = fL ^ 1027423549
	dH = -2139062144
	if (16843008-dG|dG)&dH != dH {
		T = aW
		U = b6
		goto i
	}
	dI = aW + 4
	b7 = b6 + -4
	if 3 < uint32(b7) {
		aW = dI
		b6 = b7
		goto bw
	}
	b8 = dI
	aX = b7
ag:
	if aX == 0 {
		goto v
	}
	T = b8
	U = aX
	goto i
ad:
	D = base.B2i32(C != dx)
	j = B
	k = C
	goto c
bl:
	an = C + -1
	dy = 0
	dz = base.B2i32(an != dy)
	ao = B + 1
	if ao&3 == dy {
		D = dz
		j = ao
		k = an
		goto c
	}
	if an == 0 {
		D = dz
		j = ao
		k = an
		goto c
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fH == 61 {
		T = ao
		U = an
		goto i
	}
	ap = C + -2
	dA = 0
	dB = base.B2i32(ap != dA)
	aq = B + 2
	if aq&3 == dA {
		D = dB
		j = aq
		k = ap
		goto c
	}
	if ap == 0 {
		D = dB
		j = aq
		k = ap
		goto c
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if fI == 61 {
		T = aq
		U = ap
		goto i
	}
	ar = C + -3
	dC = 0
	dD = base.B2i32(ar != dC)
	dE = 3
	as = B + dE
	if as&dE == dC {
		D = dD
		j = as
		k = ar
		goto c
	}
	if ar == 0 {
		D = dD
		j = as
		k = ar
		goto c
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if fJ == 61 {
		T = as
		U = ar
		goto i
	}
	dF = C + -4
	D = base.B2i32(dF != 0)
	j = B + 4
	k = dF
	goto c
bn:
	dK = dJ + -1
	if dK != 0 {
		aY = aY + 1
		dJ = dK
		goto bm
	}
	goto v
ae:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b9 = fQ
	goto bp
af:
	dO = dN
	goto br
bq:
	dN = ca + 16
	goto af
bs:
	dQ = 16947693
	goto bt
bu:
	dR = dP
	goto bv
ac:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(q+at))))
	if !(63 < uint32(cc)) {
		ew = aZ
		ex = A
		ey = z
		ez = y
		a7 = cc
		cm = A
		goto W
	}
	bq = at
	br = aZ
	bs = cb
	bt = f
	bu = 1
	bv = z
	bw = 0
	bx = cc
	by = A
	bz = dS
	goto l
w:
	ea = 0
	goto aT
d:
	if G == 0 {
		goto w
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if fY == i&255 {
		cf = l
		a1 = n
		goto ah
	}
	if uint32(n) < 4 {
		cf = l
		a1 = n
		goto ah
	}
	a0 = l
	cd = n
bx:
	fZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	d5 = fZ ^ i&255*16843009
	d6 = -2139062144
	if (16843008-d5|d5)&d6 != d6 {
		V = a0
		W = cd
		goto g
	}
	d7 = a0 + 4
	ce = cd + -4
	if 3 < uint32(ce) {
		a0 = d7
		cd = ce
		goto bx
	}
	cf = d7
	a1 = ce
ah:
	if a1 == 0 {
		goto w
	}
	V = cf
	W = a1
	goto g
J:
	G = base.B2i32(F != dW)
	l = E
	n = F
	goto d
aQ:
	au = F + -1
	dX = 0
	dY = base.B2i32(au != dX)
	av = E + 1
	if av&3 == dX {
		G = dY
		l = av
		n = au
		goto d
	}
	if au == 0 {
		G = dY
		l = av
		n = au
		goto d
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if fV == i&255 {
		V = av
		W = au
		goto g
	}
	aw = F + -2
	dZ = 0
	d0 = base.B2i32(aw != dZ)
	ax = E + 2
	if ax&3 == dZ {
		G = d0
		l = ax
		n = aw
		goto d
	}
	if aw == 0 {
		G = d0
		l = ax
		n = aw
		goto d
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if fW == i&255 {
		V = ax
		W = aw
		goto g
	}
	ay = F + -3
	d1 = 0
	d2 = base.B2i32(ay != d1)
	d3 = 3
	az = E + d3
	if az&d3 == d1 {
		G = d2
		l = az
		n = ay
		goto d
	}
	if ay == 0 {
		G = d2
		l = az
		n = ay
		goto d
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if fX == i&255 {
		V = az
		W = ay
		goto g
	}
	d4 = F + -4
	G = base.B2i32(d4 != 0)
	l = E + 4
	n = d4
	goto d
aS:
	d9 = d8 + -1
	if d9 != 0 {
		a2 = a2 + 1
		d8 = d9
		goto aR
	}
	goto w
aU:
	if g != 1 {
		cw = f
		cx = g
		eO = x
		eP = d
		goto Q
	}
	goto u
aa:
	f4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cg = f4
	goto bg
ab:
	ed = ec
	goto bi
bh:
	ec = ch + 16
	goto ab
Z:
	gc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ci = gc
	goto bd
be:
	ef = 16947721
	goto bf
x:
	ev = 0
	goto bc
e:
	if J == 0 {
		goto x
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if gi == 61 {
		cl = o
		a5 = p
		goto ai
	}
	if uint32(p) < 4 {
		cl = o
		a5 = p
		goto ai
	}
	a4 = o
	cj = p
by:
	gj = *(*int32)(unsafe.Add(a, uint32(a4)))
	eq = gj ^ 1027423549
	er = -2139062144
	if (16843008-eq|eq)&er != er {
		Z = a4
		aa = cj
		goto h
	}
	es = a4 + 4
	ck = cj + -4
	if 3 < uint32(ck) {
		a4 = es
		cj = ck
		goto by
	}
	cl = es
	a5 = ck
ai:
	if a5 == 0 {
		goto x
	}
	Z = cl
	aa = a5
	goto h
Y:
	J = base.B2i32(I != eh)
	o = H
	p = I
	goto e
a9:
	aA = I + -1
	ei = 0
	ej = base.B2i32(aA != ei)
	aB = H + 1
	if aB&3 == ei {
		J = ej
		o = aB
		p = aA
		goto e
	}
	if aA == 0 {
		J = ej
		o = aB
		p = aA
		goto e
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if gf == 61 {
		Z = aB
		aa = aA
		goto h
	}
	aC = I + -2
	ek = 0
	el = base.B2i32(aC != ek)
	aD = H + 2
	if aD&3 == ek {
		J = el
		o = aD
		p = aC
		goto e
	}
	if aC == 0 {
		J = el
		o = aD
		p = aC
		goto e
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if gg == 61 {
		Z = aD
		aa = aC
		goto h
	}
	aE = I + -3
	em = 0
	en = base.B2i32(aE != em)
	eo = 3
	aF = H + eo
	if aF&eo == em {
		J = en
		o = aF
		p = aE
		goto e
	}
	if aE == 0 {
		J = en
		o = aF
		p = aE
		goto e
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if gh == 61 {
		Z = aF
		aa = aE
		goto h
	}
	ep = I + -4
	J = base.B2i32(ep != 0)
	o = H + 4
	p = ep
	goto e
bb:
	eu = et + -1
	if eu != 0 {
		a6 = a6 + 1
		et = eu
		goto ba
	}
	goto x
X:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(q+aG))))
	if 64 <= uint32(cn) {
		goto a5
	}
	eC = ba
	co = a9
	eD = a8
	eE = ez
	bc = cn
	ab = bb
	goto V
R:
	gs = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cy = gs
	goto a6
P:
	gw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cz = gw
	goto a2
a3:
	eS = 16905066
	goto a4
N:
	gA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cA = gA
	goto a1
aX:
	cD = cC + 16
	goto M
L:
	goto aW
aV:
	Fn2365(m, c)
	a = m.M
	goto L
}
func Fn9135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c0, b, a6, k, am, a7, D, c1, l, a8, c2, E, c3, c4, a9, c5 int32
	var an, J, K, ao, c6, c7, L, c8, n, ap, ba, c9, bb, aq, da, db int32
	var dc, dd, de, o, F, df, ar, G, dg, as, at, au, A, dh, bc, N int32
	var bd, be, bf, di, dj, av, bg, O, dk, bh, bi, dl, bj, bk, aw, B int32
	var P, bl, bm, bn, H, bo, bp, ax, dm, dn, do, bq, br, dp, dq, dr int32
	var g, h, I, bs, ay, bt, bu, bv, az, bw, bx, Q, by, R, bz, bA int32
	var bB, S, ds, T, U, dt, bC, p, d, bD, bE, bF, du, i, dv, V int32
	var W, bG, bH, dw, C, bI, X, dx, q, bJ, dy, bK, bL, aA, dz, dA int32
	var dB, dC, dD, aB, bM, aC, dE, Y, dF, r, bN, dG, bO, bP, aD, dH int32
	var dI, dJ, dK, dL, dM, bQ, aE, aF, dN, dO, Z, dP, s, bR, dQ, bS int32
	var bT, aG, dR, dS, dT, dU, dV, bU, aH, dW, dX, dY, aa, dZ, t, bV int32
	var d0, bW, bX, aI, d1, d2, d3, d4, d5, bY, bZ, b0, d6, d7, ab, d8 int32
	var c, d9, ac, b1, b2, ea, b3, ad, eb, u, b4, ec, b5, b6, aJ, ed int32
	var ee, ef, eg, eh, aK, b7, b8, ei, ae, ej, v, b9, ek, ca, cb, aL int32
	var el, em, en, eo, ep, eq, cc, aM, cd, er, es, af, et, w, ce, eu int32
	var cf, cg, aN, ev, ew, ex, ey, ez, ch, ci, eA, eB, eC, ag, eD, x int32
	var cj, eE, ck, cl, aO, eF, eG, eH, eI, eJ, cm, aP, cn, co, eK, j int32
	var cp, eL, cq, eM, eN, eO, ah, ai, aQ, cr, cs, eP, aj, eQ, y, ct int32
	var eR, cu, cv, aR, eS, eT, eU, eV, eW, aS, cw, aT, e, f, cx, eX int32
	var eY, cy, cz, ak, cA, aU, cB, cC, cD, cE, aV, z, aW, cF, cG, aX int32
	var cH, cI, aY, cJ, cK, aZ, cL, cM, cN, al, a0, cO, eZ, a1, e0, cP int32
	var cQ, e1, cR, e2, a2, a3, cS, e3, cT, e4, cU, a4, cV, cW, cX, cY int32
	var a5 float64
	var e5, e6, e7, e8, e9, fa, fb, cZ int64
	_ = c6
	c0 = m.G0
	b = c0 - 96
	m.G0 = b
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto v
	}
	am = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = k << 2
	c1 = *(*int32)(unsafe.Add(a, uint32(a7+D+-4)))
	a5 = base.F64_ceil(base.F64_div(base.F64_convert_i64_u(base.I64_extend_i32_u(k)<<5-base.I64_extend_i32_u(base.I32_clz(c1))), float64(3.321928094887362)))
	if base.F64_le(a5, float64(-1)) == 0 {
		goto w
	}
	J = am
	K = 0
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	ao = Fn12723(m, D)
	a = m.M
	if ao == 0 {
		goto x
	}
	if D == 0 {
		goto y
	}
	base.MemoryCopy(m, ao, a7, D)
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if uint32(k) <= 63 {
		ab = k
		goto b
	}
	c6 = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c7
	e5 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e5
	L = b + 56
	c8 = m.G0
	n = c8 - 16
	m.G0 = n
	ap = 4
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bb = ba << 1
	if uint32(ap) < uint32(bb) {
		goto z
	}
	aq = ap
A:
	Fn11364(m, n+ap, ba, c9, aq)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if da != 1 {
		goto B
	}
	db = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, db, dc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 96
	return cY
f:
	Fn12726(m, cX)
	a = m.M
	cY = cW
	goto e
b:
	if uint32(ab) < 2 {
		cn = ab
		goto g
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = d8
C:
	Fn11376(m, b+56, b+24, 10000)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fa
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b1 = 10
	b2 = base.I32_div_u_s(ac, b1)
	ea = ac - b2*b1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != b3 {
		aK = b3
		goto h
	}
	ad = b + 12
	eb = m.G0
	u = eb - 16
	m.G0 = u
	b4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ec = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	b5 = b4 << 1
	b6 = 8
	if uint32(b6) < uint32(b5) {
		goto D
	}
	aJ = b6
E:
	Fn11123(m, u+4, b4, ec, aJ)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ed != 1 {
		goto F
	}
	ee = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, ee, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	B = bk
	P = o
G:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if P != B {
		goto H
	}
	bn = -4
	H = B << 2
I:
	if H == 0 {
		ax = B
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bm+bn+H)))
	bp = *(*int32)(unsafe.Add(a, uint32(bl+bn+H)))
	if bo == bp {
		H = H + -4
		goto I
	}
	if uint32(bo) <= uint32(bp) {
		ax = B
		goto c
	}
J:
	Fn10741(m, b+56, b+24, b+40)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = do
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e8
	bq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	br = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dq != 0 {
		Fn12726(m, bm)
		a = m.M
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dr
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e9
	if aw == 0 {
		bZ = br
		b0 = bq
		goto j
	}
	g = br
	h = dp
	I = bq
	bs = 0
K:
	ay = 0
	if h == ay {
		p = ay
		d = ay
		goto d
	}
	bt = h << 2
	bu = bt
	bv = 0
L:
	az = bu + -4
	bw = az + g
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	Q = 16
	by = int32(uint32(bx) >> (uint(Q) % 32))
	R = 10000
	bz = base.I32_div_u_s(by|bv<<(uint(Q)%32), R)
	bA = (by-bz*R)<<(uint(Q)%32) | bx&65535
	bB = base.I32_div_u_s(bA, R)
	*(*int32)(unsafe.Add(a, uint32(bw))) = bB | bz<<(uint(Q)%32)
	S = bA - bB*R
	if az != 0 {
		bu = az
		bv = S
		goto L
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g+h<<2+-4)))
	if ds == 0 {
		goto M
	}
	p = S
	d = h
d:
	if uint32(int32(uint32(I)>>2)) <= uint32(d) {
		V = g
		W = I
		goto k
	}
	if uint32(I) < uint32(d) {
		goto N
	}
	if I == 0 {
		bD = g
		goto O
	}
	if d != 0 {
		goto P
	}
	Fn12726(m, g)
	a = m.M
	bD = 4
O:
	V = bD
	W = 0
k:
	bG = 10
	bH = base.I32_div_u_s(p, bG)
	dw = p - bH*bG
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != bI {
		aB = bI
		goto l
	}
	X = b + 12
	dx = m.G0
	q = dx - 16
	m.G0 = q
	bJ = *(*int32)(unsafe.Add(a, uint32(X)))
	dy = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bK = bJ << 1
	bL = 8
	if uint32(bL) < uint32(bK) {
		goto Q
	}
	aA = bL
R:
	Fn11123(m, q+4, bJ, dy, aA)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dz != 1 {
		goto S
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn8633(m, dA, dB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bj = 1
	Fn11121(m, bj, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8571(m, 4, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8571(m, 1, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	O = Fn12723(m, 1)
	a = m.M
	if O == 0 {
		goto T
	}
	dk = 48
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(dk)
	bh = 0
	bi = 1
	dl = Fn9165(m, l1, base.B2i32(a6&255 != bh), bi, bh, O, bi)
	a = m.M
	cW = dl
	cX = O
	goto f
w:
	if base.F64_ge(a5, float64(4.294967296e+09)) != 0 {
		J = am
		K = 0
		goto a
	}
	l = base.I32_trunc_f64_u(a5)
	if l <= -1 {
		goto V
	}
	a8 = 0
	if l == a8 {
		J = am
		K = a8
		goto a
	}
	c2 = m.G0
	E = c2 - 16
	m.G0 = E
	if 1 <= uint32(l) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	c3 = Fn12730(m, E+12, 4, l)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if c3 != 0 {
		goto X
	}
	a9 = c4
Y:
	an = a9
Z:
	m.G0 = E + 16
	if an == 0 {
		goto U
	}
	J = an
	K = l
	goto a
W:
	c5 = Fn12722(m, l)
	a = m.M
	an = c5
	goto Z
X:
	a9 = 0
	goto Y
aa:
	de = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(de))) = 10000
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e6
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(o) < 4 {
		goto ab
	}
	F = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(o)))
	if F == 0 {
		goto ac
	}
	df = base.I32_div_u_s(o, F)
	ar = int32(uint32(df+F) >> 1)
	if uint32(F) < uint32(ar) {
		goto ad
	}
	at = F
	au = ar
ae:
	if uint32(at) <= uint32(au) {
		N = at
		goto m
	}
	A = au
af:
	if A == 0 {
		goto ag
	}
	dh = base.I32_div_u_s(o, A)
	bc = int32(uint32(dh+A) >> 1)
	if uint32(bc) < uint32(A) {
		A = bc
		goto af
	}
	N = A
m:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(N) <= uint32(bd) {
		bk = bd
		aw = 1
		goto i
	}
	be = 1
ah:
	bf = b + 40
	Fn11366(m, b+56, bf, bf)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if di != 0 {
		dj = *(*int32)(unsafe.Add(a, uint32(b)+44))
		Fn12726(m, dj)
		a = m.M
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e7
	bg = be << 1
	if uint32(N) <= uint32(av) {
		bk = av
		aw = bg
		goto i
	}
	be = bg
	goto ah
z:
	aq = bb
	goto A
B:
	dd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = aq
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = dd
	m.G0 = n + 16
	goto aa
ag:
	Fn9650(m, 19762200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	G = ar
ai:
	dg = base.I32_div_u_s(o, G)
	as = int32(uint32(dg+G) >> 1)
	if uint32(G) < uint32(as) {
		G = as
		goto ai
	}
	at = G
	au = as
	goto ae
ac:
	Fn9650(m, 19762200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	N = base.B2i32(o != 0)
	goto m
c:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dm == 0 {
		ab = ax
		goto b
	}
	Fn12726(m, bl)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ab = dn
	goto b
H:
	if uint32(B) < uint32(P) {
		goto J
	}
	ax = P
	goto c
j:
	if b0 != 0 {
		Fn12726(m, bZ)
		a = m.M
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	B = d6
	P = d7
	goto G
aj:
	bZ = V
	b0 = W
	goto j
M:
	T = h & 1073741823
	U = bt
ak:
	if U != 0 {
		goto al
	}
	p = S
	d = 0
	goto d
am:
	if uint32(T) < uint32(h) {
		goto an
	}
	bC = h
ao:
	p = S
	d = bC
	goto d
al:
	dt = *(*int32)(unsafe.Add(a, uint32(g+-4+U)))
	if dt == 0 {
		T = T + -1
		U = U + -4
		goto ak
	}
	goto am
an:
	bC = T
	goto ao
N:
	du = m.G0
	i = du - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19771872
	dv = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(dv)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19771908
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bE = d << 2
	bF = Fn12728(m, g, bE)
	a = m.M
	if bF != 0 {
		V = bF
		W = d
		goto k
	}
	Fn8571(m, 4, bE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(bM+C))) = uint8(dw)
	aC = C + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	dE = base.I32_rem_u_s(bH, int32(10))
	if aC != aB {
		bQ = aB
		aE = bM
		goto n
	}
	Y = b + 12
	dF = m.G0
	r = dF - 16
	m.G0 = r
	bN = *(*int32)(unsafe.Add(a, uint32(Y)))
	dG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bO = bN << 1
	bP = 8
	if uint32(bP) < uint32(bO) {
		goto ap
	}
	aD = bP
aq:
	Fn11123(m, r+4, bN, dG, aD)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dH != 1 {
		goto ar
	}
	dI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, dI, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = dD
	goto l
Q:
	aA = bK
	goto R
S:
	dC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = aA
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dC
	m.G0 = q + 16
	goto as
n:
	*(*uint8)(unsafe.Add(a, uint32(aE+aC))) = uint8(dE)
	aF = C + 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	dN = base.I32_div_u_s(p, int32(100))
	dO = base.I32_rem_u_s(dN, int32(10))
	if aF != bQ {
		bU = aE
		goto o
	}
	Z = b + 12
	dP = m.G0
	s = dP - 16
	m.G0 = s
	bR = *(*int32)(unsafe.Add(a, uint32(Z)))
	dQ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bS = bR << 1
	bT = 8
	if uint32(bT) < uint32(bS) {
		goto at
	}
	aG = bT
au:
	Fn11123(m, s+4, bR, dQ, aG)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dR != 1 {
		goto av
	}
	dS = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn8633(m, dS, dT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bQ = dL
	aE = dM
	goto n
ap:
	aD = bO
	goto aq
ar:
	dK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = dK
	m.G0 = r + 16
	goto aw
o:
	*(*uint8)(unsafe.Add(a, uint32(bU+aF))) = uint8(dO)
	aH = C + 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	dW = base.I32_div_u_s(p, int32(1000))
	dX = base.I32_rem_u_s(dW, int32(10))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aH != dY {
		goto p
	}
	aa = b + 12
	dZ = m.G0
	t = dZ - 16
	m.G0 = t
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bW = bV << 1
	bX = 8
	if uint32(bX) < uint32(bW) {
		goto ax
	}
	aI = bX
ay:
	Fn11123(m, t+4, bV, d0, aI)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if d1 != 1 {
		goto az
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, d2, d3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bU = dV
	goto o
at:
	aG = bS
	goto au
av:
	dU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dU
	m.G0 = s + 16
	goto aA
p:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(d5+aH))) = uint8(dX)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 4
	bY = bs + 1
	if bY != aw {
		g = V
		h = d
		I = W
		bs = bY
		goto K
	}
	goto aj
ax:
	aI = bW
	goto ay
az:
	d4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = d4
	m.G0 = t + 16
	goto p
g:
	if cn != 0 {
		goto aB
	}
	co = 0
	eK = m.G0
	j = eK - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = co
	cZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cZ | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cZ | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19761996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	cn = aP
	goto g
h:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(b7+c))) = uint8(ea)
	b8 = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b8
	ei = base.I32_rem_u_s(b2, int32(10))
	if b8 != aK {
		cc = aK
		aM = b7
		goto q
	}
	ae = b + 12
	ej = m.G0
	v = ej - 16
	m.G0 = v
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	ek = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ca = b9 << 1
	cb = 8
	if uint32(cb) < uint32(ca) {
		goto aD
	}
	aL = cb
aE:
	Fn11123(m, v+4, b9, ek, aL)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if el != 1 {
		goto aF
	}
	em = *(*int32)(unsafe.Add(a, uint32(v)+8))
	en = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, em, en)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aK = eh
	goto h
D:
	aJ = b5
	goto E
F:
	eg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = eg
	m.G0 = u + 16
	goto aG
q:
	*(*uint8)(unsafe.Add(a, uint32(aM+c+1))) = uint8(ei)
	cd = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cd
	er = base.I32_div_u_s(ac, int32(100))
	es = base.I32_rem_u_s(er, int32(10))
	if cd != cc {
		ch = aM
		goto r
	}
	af = b + 12
	et = m.G0
	w = et - 16
	m.G0 = w
	ce = *(*int32)(unsafe.Add(a, uint32(af)))
	eu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cf = ce << 1
	cg = 8
	if uint32(cg) < uint32(cf) {
		goto aH
	}
	aN = cg
aI:
	Fn11123(m, w+4, ce, eu, aN)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ev != 1 {
		goto aJ
	}
	ew = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8633(m, ew, ex)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cc = ep
	aM = eq
	goto q
aD:
	aL = ca
	goto aE
aF:
	eo = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aL
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = eo
	m.G0 = v + 16
	goto aK
r:
	*(*uint8)(unsafe.Add(a, uint32(ch+c+2))) = uint8(es)
	ci = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ci
	eA = base.I32_div_u_s(ac, int32(1000))
	eB = base.I32_rem_u_s(eA, int32(10))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ci != eC {
		goto s
	}
	ag = b + 12
	eD = m.G0
	x = eD - 16
	m.G0 = x
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	eE = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ck = cj << 1
	cl = 8
	if uint32(cl) < uint32(ck) {
		goto aL
	}
	aO = cl
aM:
	Fn11123(m, x+4, cj, eE, aO)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if eF != 1 {
		goto aN
	}
	eG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn8633(m, eG, eH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ch = ez
	goto r
aH:
	aN = cf
	goto aI
aJ:
	ey = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(af))) = aN
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ey
	m.G0 = w + 16
	goto aO
s:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(eJ+c+3))) = uint8(eB)
	cm = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cm
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	fb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fb
	if 1 < uint32(aP) {
		c = cm
		goto C
	}
	goto aC
aL:
	aO = ck
	goto aM
aN:
	eI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aO
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = eI
	m.G0 = x + 16
	goto s
aB:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(eL)))
	if cq != 0 {
		goto aP
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = eM
	f = eN
	cx = cp
aQ:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eX != 0 {
		eY = *(*int32)(unsafe.Add(a, uint32(b)+28))
		Fn12726(m, eY)
		a = m.M
	}
	cy = 0
	if e == cy {
		cU = cy
		goto aR
	}
	cz = e & 3
	if cz == 0 {
		cE = f
		goto aS
	}
	ak = f
	cA = cz
aT:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if uint32(aU) < 10 {
		goto aU
	}
	cB = aU + 87
aV:
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(cB)
	cC = ak + 1
	cD = cA + -1
	if cD != 0 {
		ak = cC
		cA = cD
		goto aT
	}
	cE = cC
aS:
	aV = f + e
	if uint32(e) < 4 {
		goto aW
	}
	z = cE
aX:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32(aW) < 10 {
		goto aY
	}
	cF = aW + 87
aZ:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cF)
	cG = z + 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if uint32(aX) < 10 {
		goto a0
	}
	cH = aX + 87
a1:
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(cH)
	cI = z + 2
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if uint32(aY) < 10 {
		goto a2
	}
	cJ = aY + 87
a3:
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(cJ)
	cK = z + 3
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if uint32(aZ) < 10 {
		goto a4
	}
	cL = aZ + 87
a5:
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(cL)
	cM = z + 4
	if cM != aV {
		z = cM
		goto aX
	}
aW:
	cN = int32(uint32(e) >> 1)
	switch cN {
	case 0:
		goto t
	case 1:
		a3 = 0
		goto a6
	default:
	}
	al = 0
	a0 = e + -1
a7:
	cO = f + a0
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	a1 = f + al
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(e0)
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(eZ)
	cP = -2
	cQ = aV + (al ^ cP)
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	cR = a1 + 1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(e2)
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(e1)
	a2 = al + 2
	if cN&2147483646 != a2 {
		al = a2
		a0 = a0 + cP
		goto a7
	}
	if e&2 == 0 {
		goto t
	}
	a3 = a2
a6:
	cS = f + a3
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	cT = aV + (a3 ^ -1)
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(e4)
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(e3)
t:
	cU = e
aR:
	a4 = 0
	cV = Fn9165(m, l1, base.B2i32(a6&255 != a4), 1, a4, f, cU)
	a = m.M
	if cx == a4 {
		cY = cV
		goto e
	}
	cW = cV
	cX = f
	goto f
aP:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = cq
	ai = eO
	aQ = cp
a8:
	cr = 10
	cs = base.I32_div_u_s(ah, cr)
	eP = ah - cs*cr
	if ai != aQ {
		aS = aQ
		goto u
	}
	aj = b + 12
	eQ = m.G0
	y = eQ - 16
	m.G0 = y
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	eR = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cu = ct << 1
	cv = 8
	if uint32(cv) < uint32(cu) {
		goto a9
	}
	aR = cv
ba:
	Fn11123(m, y+4, ct, eR, aR)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eS != 1 {
		goto bb
	}
	eT = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8633(m, eT, eU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	e = aT
	f = cw
	cx = aS
	goto aQ
u:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(cw+ai))) = uint8(eP)
	aT = ai + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	if base.B2i32(uint32(ah) < 10) == 0 {
		ah = cs
		ai = aT
		aQ = aS
		goto a8
	}
	goto bc
bd:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = eW
	goto u
a9:
	aR = cu
	goto ba
bb:
	eV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aR
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = eV
	m.G0 = y + 16
	goto bd
aU:
	cB = aU | 48
	goto aV
aY:
	cF = aW | 48
	goto aZ
a0:
	cH = aX | 48
	goto a1
a2:
	cJ = aY | 48
	goto a3
a4:
	cL = aZ | 48
	goto a5
}
func Fn9709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dI, b, bi, by, f, R, ch, ci, bW, cj, S, dJ, bj, dK, dL, ck int32
	var cl, cm, Y, cn, bz, co, T, dM, dN, dO, bX, cp, cq, cr, cs, Z int32
	var k, dP, dQ, bk, ct, bY, bZ, cu, cv, cw, cx, b0, b1, cy, cz, cA int32
	var g, B, cB, cC, bA, cD, cE, cF, cG, b2, cH, b3, b4, cI, cJ, dR int32
	var bB, cK, b5, cL, U, V, cM, cN, b6, cO, e, cP, b7, b8, cQ, b9 int32
	var cR, cS, cT, cU, cV, l, ca, dS, cW, c, cX, h, C, cY, cZ, bC int32
	var c0, c1, c2, cb, bl, c3, cc, cd, c4, c5, dT, bm, c6, dU, c7, d int32
	var c8, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, ed, ee, c9, da, db, bn, ef, D, eg int32
	var eh, ei, dc, ej, ek, el, em, dd, ce, en, de, df, bD, cf, dg, dh int64
	var eo, ep, eq, er, bE, bF, bo, bp, aa, ab, ac, ad, ae, af, ag, bq int64
	var br, E, es, et, eu, n, ah, ai, aj, ak, al, am, an, ev, ew, o int64
	var F, ex, di, ey, p, ao, ap, aq, ar, as, at, au, dj, ez, q, G int64
	var dk, dl, eA, r, av, aw, ax, ay, az, aA, aB, eB, s, H, dm, W int64
	var bs, bG, bH, bI, bJ, bK, bL, bM, I, t, aC, aD, aE, aF, aG, aH int64
	var aI, i, J, eC, dn, eD, do, dp, eE, eF, eG, eH, eI, eJ, eK, eL int64
	var dq, dr, ds, dt, du, dv, dw, eM, eN, eO, eP, dx, cg, dy, dz, eQ int64
	var eR, eS, eT, bN, bO, bt, bu, aJ, aK, aL, aM, aN, aO, aP, bv, bw int64
	var K, eU, eV, eW, u, aQ, aR, aS, aT, aU, aV, aW, eX, eY, v, L int64
	var eZ, dA, e0, w, aX, aY, aZ, a0, a1, a2, a3, dB, e1, x, N, dC int64
	var dD, e2, y, a4, a5, a6, a7, a8, a9, ba, e3, z, O, dE, X, bx int64
	var bP, bQ, bR, bS, bT, bU, bV, P, A, bb, bc, bd, be, bf, bg, bh int64
	var j, Q, e4, dF, e5, dG, dH, e6, e7, e8, e9, fa, fb, fc, fd, fe int64
	var ff, fg, fh int64
	_ = dK
	dI = m.G0
	b = dI - 32
	m.G0 = b
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	by = bi + 1
	if by == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = f + 1
	ch = int32(uint32(R) >> 3)
	ci = ch * 7
	if uint32(f) < 8 {
		goto j
	}
	bW = ci
k:
	if uint32(by) <= uint32(int32(uint32(bW)>>1)) {
		goto l
	}
	cj = bW + 1
	if uint32(cj) < uint32(by) {
		goto m
	}
	S = cj
n:
	dJ = m.G0
	bj = dJ - 16
	m.G0 = bj
	if S != 0 {
		goto o
	}
	dK = 0
	eh = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b))) = ei
p:
	m.G0 = bj + 16
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		bn = Z
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bi != 0 {
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = dQ
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dP - bi
	b6 = -1
	if f == 0 {
		bn = b6
		goto a
	}
	cO = (f*56 + 63) & -8
	if f+cO == -9 {
		bn = b6
		goto a
	}
	Fn12726(m, cN-cO)
	a = m.M
	bn = b6
a:
	m.G0 = b + 32
	return bn
i:
	ef = m.G0
	D = ef - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 19643026
	eg = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(eg)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn11145(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if R != 0 {
		goto s
	}
	db = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = db - bi
	bn = -1
	goto a
j:
	bW = f
	goto k
m:
	S = by
	goto n
o:
	if uint32(S) < 15 {
		goto u
	}
	if 536870911 < uint32(S) {
		goto v
	}
	dL = base.I32_div_u_s(S<<3, int32(7))
	Y = int32(1) << (uint(32-base.I32_clz(dL+-1)) % 32)
w:
	dc = base.I64_extend_i32_u(int32(56)) * base.I64_extend_i32_u(Y)
	if base.I32_wrap_i64(int64(uint64(dc)>>32)) != 0 {
		goto b
	}
	cn = base.I32_wrap_i64(dc)
	if 4294967288 < uint32(cn) {
		goto b
	}
	bz = Y + 8
	co = (cn + 7) & -8
	T = bz + co
	if uint32(T) < uint32(bz) {
		goto b
	}
	if 2147483640 < uint32(T) {
		goto b
	}
	if T != 0 {
		goto x
	}
	cp = 8
y:
	cq = cp + co
	if bz == 0 {
		goto z
	}
	base.MemoryFill(m, cq, int32(255), bz)
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	cr = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(b))) = cq
	if uint32(Y) < 9 {
		goto A
	}
	cs = int32(uint32(Y)>>3) * 7
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cs
	goto p
b:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ck = 4
	cl = 8
	if uint32(S) < uint32(ck) {
		goto C
	}
	cm = S&cl + cl
D:
	Y = cm
	goto w
C:
	cm = ck
	goto D
x:
	if 7 < uint32(T) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = 0
	dM = Fn12730(m, bj+12, 8, T)
	a = m.M
	if dM != 0 {
		goto F
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bX = dN
G:
	if bX != 0 {
		cp = bX
		goto y
	}
F:
	Fn8571(m, 8, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dO = Fn12722(m, T)
	a = m.M
	bX = dO
	goto G
A:
	cs = cr
	goto B
q:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	ej = *(*int64)(unsafe.Add(a, uint32(bk)))
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	el = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	em = *(*int64)(unsafe.Add(a, uint32(l1)))
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ct = bi
	bY = 0
	bZ = bk
	ce = (ej ^ -1) & -9187201950435737472
H:
	if ce != 0 {
		b1 = bY
		cy = bZ
		bD = ce
		goto I
	}
	cu = bY
	cv = bZ
J:
	cw = 8
	cx = cu + cw
	b0 = cv + cw
	en = *(*int64)(unsafe.Add(a, uint32(b0)))
	de = -9187201950435737472
	df = en & de
	if df == de {
		cu = cx
		cv = b0
		goto J
	}
	b1 = cx
	cy = b0
	bD = df ^ -9187201950435737472
I:
	cz = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bD)))>>3) + b1
	cA = bk + (0-cz)*56
	g = *(*int32)(unsafe.Add(a, uint32(cA+-48)))
	B = *(*int32)(unsafe.Add(a, uint32(cA+-52)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = em
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ek
	*(*int64)(unsafe.Add(a, uint32(b))) = el
	cf = (dd + base.I64_extend_i32_u(g)) * 6364136223846793005
	if 8 < uint32(g) {
		goto K
	}
	if 1 < uint32(g) {
		goto L
	}
	dg = 0
	if g != 1 {
		bE = dg
		bF = dg
		goto c
	}
	dh = int64(*(*uint8)(unsafe.Add(a, uint32(B))))
	bE = dh
	bF = dh
c:
	bo = *(*int64)(unsafe.Add(a, uint32(b)))
	bp = bo ^ bE
	aa = 56
	ab = 65280
	ac = 40
	ad = 16711680
	ae = 24
	af = 4278190080
	ag = 8
	bq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	br = bq ^ bF
	E = (bp<<(uint(aa)%64) | bp&ab<<(uint(ac)%64) | (bp&ad<<(uint(ae)%64) | bp&af<<(uint(ag)%64)) | (int64(uint64(bo)>>(uint(ag)%64))&af | int64(uint64(bo)>>(uint(ae)%64))&ad | (int64(uint64(bo)>>(uint(ac)%64))&ab | int64(uint64(bo)>>(uint(aa)%64))))) * (br ^ -1)
	es = *(*int64)(unsafe.Add(a, uint32(b)+24))
	W = base.I64_rotl(E<<(uint(aa)%64)|E&ab<<(uint(ac)%64)|(E&ad<<(uint(ae)%64)|E&af<<(uint(ag)%64))|(int64(uint64(E)>>(uint(ag)%64))&af|int64(uint64(E)>>(uint(ae)%64))&ad|(int64(uint64(E)>>(uint(ac)%64))&ab|int64(uint64(E)>>(uint(aa)%64))))^(es+cf)^(br<<(uint(aa)%64)|br&ab<<(uint(ac)%64)|(br&ad<<(uint(ae)%64)|br&af<<(uint(ag)%64))|(int64(uint64(bq)>>(uint(ag)%64))&af|int64(uint64(bq)>>(uint(ae)%64))&ad|(int64(uint64(bq)>>(uint(ac)%64))&ab|int64(uint64(bq)>>(uint(aa)%64)))))*bp, int64(23))
e:
	bs = W ^ 255
	bG = 56
	bH = 65280
	bI = 40
	bJ = 16711680
	bK = 24
	bL = 4278190080
	bM = 8
	I = (bs<<(uint(bG)%64) | bs&bH<<(uint(bI)%64) | (bs&bJ<<(uint(bK)%64) | bs&bL<<(uint(bM)%64)) | (int64(uint64(W)>>(uint(bM)%64))&bL | int64(uint64(W)>>(uint(bK)%64))&bJ | (int64(uint64(W)>>(uint(bI)%64))&bH | int64(uint64(W)>>(uint(bG)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I<<(uint(bG)%64) | I&bH<<(uint(bI)%64) | (I&bJ<<(uint(bK)%64) | I&bL<<(uint(bM)%64)) | (int64(uint64(I)>>(uint(bM)%64))&bL | int64(uint64(I)>>(uint(bK)%64))&bJ | (int64(uint64(I)>>(uint(bI)%64))&bH | int64(uint64(I)>>(uint(bG)%64)))) ^ bs*3278503208170049880
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aC = 56
	aD = 65280
	aE = 40
	aF = 16711680
	aG = 24
	aH = 4278190080
	aI = 8
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	J = (i<<(uint(aC)%64) | i&aD<<(uint(aE)%64) | (i&aF<<(uint(aG)%64) | i&aH<<(uint(aI)%64)) | (int64(uint64(i)>>(uint(aI)%64))&aH | int64(uint64(i)>>(uint(aG)%64))&aF | (int64(uint64(i)>>(uint(aE)%64))&aD | int64(uint64(i)>>(uint(aC)%64))))) * (t ^ -1)
	cG = base.I32_wrap_i64(base.I64_rotl((t<<(uint(aC)%64)|t&aD<<(uint(aE)%64)|(t&aF<<(uint(aG)%64)|t&aH<<(uint(aI)%64))|(int64(uint64(t)>>(uint(aI)%64))&aH|int64(uint64(t)>>(uint(aG)%64))&aF|(int64(uint64(t)>>(uint(aE)%64))&aD|int64(uint64(t)>>(uint(aC)%64)))))*i^(J<<(uint(aC)%64)|J&aD<<(uint(aE)%64)|(J&aF<<(uint(aG)%64)|J&aH<<(uint(aI)%64))|(int64(uint64(J)>>(uint(aI)%64))&aH|int64(uint64(J)>>(uint(aG)%64))&aF|(int64(uint64(J)>>(uint(aE)%64))&aD|int64(uint64(J)>>(uint(aC)%64))))), i))
	b2 = Z & cG
	eC = *(*int64)(unsafe.Add(a, uint32(k+b2)))
	dn = eC & -9187201950435737472
	if dn != 0 {
		cI = b2
		dp = dn
		goto M
	}
	cH = b2
	b3 = 8
N:
	b4 = (cH + b3) & Z
	eD = *(*int64)(unsafe.Add(a, uint32(k+b4)))
	do = eD & -9187201950435737472
	if do == 0 {
		cH = b4
		b3 = b3 + 8
		goto N
	}
	cI = b4
	dp = do
M:
	cJ = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dp)))>>3) + cI) & Z
	dR = int32(*(*int8)(unsafe.Add(a, uint32(k+cJ))))
	if dR < 0 {
		bB = cJ
		goto O
	}
	eE = *(*int64)(unsafe.Add(a, uint32(k)))
	bB = int32(uint32(base.I32_wrap_i64(base.I64_ctz(eE&-9187201950435737472))) >> 3)
O:
	cK = int32(uint32(cG) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(k+bB))) = uint8(cK)
	*(*uint8)(unsafe.Add(a, uint32(k+(bB+-8)&Z+8))) = uint8(cK)
	b5 = -1
	cL = 56
	U = k + (bB^b5)*cL
	V = bk + (cz^b5)*cL
	eF = *(*int64)(unsafe.Add(a, uint32(V)+48))
	*(*int64)(unsafe.Add(a, uint32(U)+48)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(V)+40))
	*(*int64)(unsafe.Add(a, uint32(U)+40)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(V)+32))
	*(*int64)(unsafe.Add(a, uint32(U)+32)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(U))) = eL
	cM = ct + b5
	if cM != 0 {
		ct = cM
		bY = b1
		bZ = cy
		ce = (bD + -1) & bD
		goto H
	}
	cN = bk
	goto r
K:
	if 16 < uint32(g) {
		goto P
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)))
	eu = *(*int64)(unsafe.Add(a, uint32(B)))
	n = et ^ eu
	ah = 56
	ai = 65280
	aj = 40
	ak = 16711680
	al = 24
	am = 4278190080
	an = 8
	ev = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ew = *(*int64)(unsafe.Add(a, uint32(B+g+-8)))
	o = ev ^ ew
	F = (n<<(uint(ah)%64) | n&ai<<(uint(aj)%64) | (n&ak<<(uint(al)%64) | n&am<<(uint(an)%64)) | (int64(uint64(n)>>(uint(an)%64))&am | int64(uint64(n)>>(uint(al)%64))&ak | (int64(uint64(n)>>(uint(aj)%64))&ai | int64(uint64(n)>>(uint(ah)%64))))) * (o ^ -1)
	ex = *(*int64)(unsafe.Add(a, uint32(b)+24))
	W = base.I64_rotl(F<<(uint(ah)%64)|F&ai<<(uint(aj)%64)|(F&ak<<(uint(al)%64)|F&am<<(uint(an)%64))|(int64(uint64(F)>>(uint(an)%64))&am|int64(uint64(F)>>(uint(al)%64))&ak|(int64(uint64(F)>>(uint(aj)%64))&ai|int64(uint64(F)>>(uint(ah)%64))))^(ex+cf)^(o<<(uint(ah)%64)|o&ai<<(uint(aj)%64)|(o&ak<<(uint(al)%64)|o&am<<(uint(an)%64))|(int64(uint64(o)>>(uint(an)%64))&am|int64(uint64(o)>>(uint(al)%64))&ak|(int64(uint64(o)>>(uint(aj)%64))&ai|int64(uint64(o)>>(uint(ah)%64)))))*n, int64(23))
	goto e
L:
	cB = B + g
	if !(3 < uint32(g)) {
		eo = int64(*(*uint8)(unsafe.Add(a, uint32(cB+-1))))
		ep = int64(*(*uint16)(unsafe.Add(a, uint32(B))))
		bE = ep
		bF = eo
		goto c
	}
	eq = int64(*(*uint32)(unsafe.Add(a, uint32(cB+-4))))
	er = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	bE = er
	bF = eq
	goto c
P:
	di = *(*int64)(unsafe.Add(a, uint32(b)))
	cC = B + g + -16
	ey = *(*int64)(unsafe.Add(a, uint32(cC)))
	p = di ^ ey
	ao = 56
	ap = 65280
	aq = 40
	ar = 16711680
	as = 24
	at = 4278190080
	au = 8
	dj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ez = *(*int64)(unsafe.Add(a, uint32(cC)+8))
	q = dj ^ ez
	G = (p<<(uint(ao)%64) | p&ap<<(uint(aq)%64) | (p&ar<<(uint(as)%64) | p&at<<(uint(au)%64)) | (int64(uint64(p)>>(uint(au)%64))&at | int64(uint64(p)>>(uint(as)%64))&ar | (int64(uint64(p)>>(uint(aq)%64))&ap | int64(uint64(p)>>(uint(ao)%64))))) * (q ^ -1)
	dk = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bA = B
	cD = g
	dl = base.I64_rotl(G<<(uint(ao)%64)|G&ap<<(uint(aq)%64)|(G&ar<<(uint(as)%64)|G&at<<(uint(au)%64))|(int64(uint64(G)>>(uint(au)%64))&at|int64(uint64(G)>>(uint(as)%64))&ar|(int64(uint64(G)>>(uint(aq)%64))&ap|int64(uint64(G)>>(uint(ao)%64))))^(dk+cf)^(q<<(uint(ao)%64)|q&ap<<(uint(aq)%64)|(q&ar<<(uint(as)%64)|q&at<<(uint(au)%64))|(int64(uint64(q)>>(uint(au)%64))&at|int64(uint64(q)>>(uint(as)%64))&ar|(int64(uint64(q)>>(uint(aq)%64))&ap|int64(uint64(q)>>(uint(ao)%64)))))*p, int64(23))
Q:
	eA = *(*int64)(unsafe.Add(a, uint32(bA)))
	r = di ^ eA
	av = 56
	aw = 65280
	ax = 40
	ay = 16711680
	az = 24
	aA = 4278190080
	aB = 8
	eB = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	s = dj ^ eB
	H = (r<<(uint(av)%64) | r&aw<<(uint(ax)%64) | (r&ay<<(uint(az)%64) | r&aA<<(uint(aB)%64)) | (int64(uint64(r)>>(uint(aB)%64))&aA | int64(uint64(r)>>(uint(az)%64))&ay | (int64(uint64(r)>>(uint(ax)%64))&aw | int64(uint64(r)>>(uint(av)%64))))) * (s ^ -1)
	dm = base.I64_rotl(H<<(uint(av)%64)|H&aw<<(uint(ax)%64)|(H&ay<<(uint(az)%64)|H&aA<<(uint(aB)%64))|(int64(uint64(H)>>(uint(aB)%64))&aA|int64(uint64(H)>>(uint(az)%64))&ay|(int64(uint64(H)>>(uint(ax)%64))&aw|int64(uint64(H)>>(uint(av)%64))))^(dl+dk)^(s<<(uint(av)%64)|s&aw<<(uint(ax)%64)|(s&ay<<(uint(az)%64)|s&aA<<(uint(aB)%64))|(int64(uint64(s)>>(uint(aB)%64))&aA|int64(uint64(s)>>(uint(az)%64))&ay|(int64(uint64(s)>>(uint(ax)%64))&aw|int64(uint64(s)>>(uint(av)%64)))))*r, int64(23))
	cE = 16
	cF = cD + -16
	if uint32(cE) < uint32(cF) {
		bA = bA + cE
		cD = cF
		dl = dm
		goto Q
	}
	W = dm
	goto e
s:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = 0
	b7 = ch + base.B2i32(R&7 != cP)
	if b7 == 1 {
		cU = cP
		goto R
	}
	b8 = 0
	cQ = b7 & 1073741822
S:
	b9 = e + b8
	dq = *(*int64)(unsafe.Add(a, uint32(b9)))
	dr = -1
	ds = 7
	dt = 72340172838076673
	du = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(b9))) = int64(uint64(dq^dr)>>(uint(ds)%64))&dt + (dq | du)
	cR = b9 + 8
	dv = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(cR))) = int64(uint64(dv^dr)>>(uint(ds)%64))&dt + (dv | du)
	cS = b8 + 16
	cT = cQ + -2
	if cT != 0 {
		b8 = cS
		cQ = cT
		goto S
	}
	if b7&1 == 0 {
		goto T
	}
	cU = cS
R:
	cV = e + cU
	dw = *(*int64)(unsafe.Add(a, uint32(cV)))
	*(*int64)(unsafe.Add(a, uint32(cV))) = int64(uint64(dw^-1)>>7)&72340172838076673 + (dw | 9187201950435737471)
T:
	if uint32(R) < 8 {
		goto U
	}
	eM = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e+R))) = eM
f:
	eN = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	eP = *(*int64)(unsafe.Add(a, uint32(l1)))
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	l = 0
V:
	ca = e + l
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if dS != 128 {
		goto g
	}
	cW = 56
	c = e + (l^-1)*cW
	cX = e + (0-l)*cW
W:
	h = *(*int32)(unsafe.Add(a, uint32(cX+-48)))
	C = *(*int32)(unsafe.Add(a, uint32(cX+-52)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eN
	*(*int64)(unsafe.Add(a, uint32(b))) = eO
	cg = (dx + base.I64_extend_i32_u(h)) * 6364136223846793005
	if 8 < uint32(h) {
		goto X
	}
	if 1 < uint32(h) {
		goto Y
	}
	dy = 0
	if h != 1 {
		bN = dy
		bO = dy
		goto d
	}
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(C))))
	bN = dz
	bO = dz
d:
	bt = *(*int64)(unsafe.Add(a, uint32(b)))
	bu = bt ^ bN
	aJ = 56
	aK = 65280
	aL = 40
	aM = 16711680
	aN = 24
	aO = 4278190080
	aP = 8
	bv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bw = bv ^ bO
	K = (bu<<(uint(aJ)%64) | bu&aK<<(uint(aL)%64) | (bu&aM<<(uint(aN)%64) | bu&aO<<(uint(aP)%64)) | (int64(uint64(bt)>>(uint(aP)%64))&aO | int64(uint64(bt)>>(uint(aN)%64))&aM | (int64(uint64(bt)>>(uint(aL)%64))&aK | int64(uint64(bt)>>(uint(aJ)%64))))) * (bw ^ -1)
	eU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	X = base.I64_rotl(K<<(uint(aJ)%64)|K&aK<<(uint(aL)%64)|(K&aM<<(uint(aN)%64)|K&aO<<(uint(aP)%64))|(int64(uint64(K)>>(uint(aP)%64))&aO|int64(uint64(K)>>(uint(aN)%64))&aM|(int64(uint64(K)>>(uint(aL)%64))&aK|int64(uint64(K)>>(uint(aJ)%64))))^(eU+cg)^(bw<<(uint(aJ)%64)|bw&aK<<(uint(aL)%64)|(bw&aM<<(uint(aN)%64)|bw&aO<<(uint(aP)%64))|(int64(uint64(bv)>>(uint(aP)%64))&aO|int64(uint64(bv)>>(uint(aN)%64))&aM|(int64(uint64(bv)>>(uint(aL)%64))&aK|int64(uint64(bv)>>(uint(aJ)%64)))))*bu, int64(23))
h:
	bx = X ^ 255
	bP = 56
	bQ = 65280
	bR = 40
	bS = 16711680
	bT = 24
	bU = 4278190080
	bV = 8
	P = (bx<<(uint(bP)%64) | bx&bQ<<(uint(bR)%64) | (bx&bS<<(uint(bT)%64) | bx&bU<<(uint(bV)%64)) | (int64(uint64(X)>>(uint(bV)%64))&bU | int64(uint64(X)>>(uint(bT)%64))&bS | (int64(uint64(X)>>(uint(bR)%64))&bQ | int64(uint64(X)>>(uint(bP)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P<<(uint(bP)%64) | P&bQ<<(uint(bR)%64) | (P&bS<<(uint(bT)%64) | P&bU<<(uint(bV)%64)) | (int64(uint64(P)>>(uint(bV)%64))&bU | int64(uint64(P)>>(uint(bT)%64))&bS | (int64(uint64(P)>>(uint(bR)%64))&bQ | int64(uint64(P)>>(uint(bP)%64)))) ^ bx*3278503208170049880
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bb = 56
	bc = 65280
	bd = 40
	be = 16711680
	bf = 24
	bg = 4278190080
	bh = 8
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Q = (j<<(uint(bb)%64) | j&bc<<(uint(bd)%64) | (j&be<<(uint(bf)%64) | j&bg<<(uint(bh)%64)) | (int64(uint64(j)>>(uint(bh)%64))&bg | int64(uint64(j)>>(uint(bf)%64))&be | (int64(uint64(j)>>(uint(bd)%64))&bc | int64(uint64(j)>>(uint(bb)%64))))) * (A ^ -1)
	cb = base.I32_wrap_i64(base.I64_rotl((A<<(uint(bb)%64)|A&bc<<(uint(bd)%64)|(A&be<<(uint(bf)%64)|A&bg<<(uint(bh)%64))|(int64(uint64(A)>>(uint(bh)%64))&bg|int64(uint64(A)>>(uint(bf)%64))&be|(int64(uint64(A)>>(uint(bd)%64))&bc|int64(uint64(A)>>(uint(bb)%64)))))*j^(Q<<(uint(bb)%64)|Q&bc<<(uint(bd)%64)|(Q&be<<(uint(bf)%64)|Q&bg<<(uint(bh)%64))|(int64(uint64(Q)>>(uint(bh)%64))&bg|int64(uint64(Q)>>(uint(bf)%64))&be|(int64(uint64(Q)>>(uint(bd)%64))&bc|int64(uint64(Q)>>(uint(bb)%64))))), j))
	bl = f & cb
	e4 = *(*int64)(unsafe.Add(a, uint32(e+bl)))
	dF = e4 & -9187201950435737472
	if dF != 0 {
		c4 = bl
		dH = dF
		goto Z
	}
	c3 = bl
	cc = 8
aa:
	cd = (c3 + cc) & f
	e5 = *(*int64)(unsafe.Add(a, uint32(e+cd)))
	dG = e5 & -9187201950435737472
	if dG == 0 {
		c3 = cd
		cc = cc + 8
		goto aa
	}
	c4 = cd
	dH = dG
Z:
	c5 = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(dH)))>>3) + c4) & f
	dT = int32(*(*int8)(unsafe.Add(a, uint32(e+c5))))
	if dT < 0 {
		bm = c5
		goto ab
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(e)))
	bm = int32(uint32(base.I32_wrap_i64(base.I64_ctz(e6&-9187201950435737472))) >> 3)
ab:
	if uint32((bm-bl^(l-bl))&f) < 8 {
		goto ac
	}
	c6 = e + bm
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	c7 = int32(uint32(cb) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint32(e+(bm+-8)&f+8))) = uint8(c7)
	d = e + (bm^-1)*56
	if dU != 255 {
		goto ad
	}
	c8 = 255
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint32(e+f&(l+-8)+8))) = uint8(c8)
	e7 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = fd
g:
	if l != f {
		l = l + 1
		goto V
	}
	if uint32(f) < 8 {
		goto ae
	}
	da = ci
af:
	db = da
	goto t
U:
	if R == 0 {
		goto f
	}
	base.MemoryCopy(m, e+8, e, R)
	goto f
ac:
	c9 = int32(uint32(cb) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(c9)
	*(*uint8)(unsafe.Add(a, uint32(e+f&(l+-8)+8))) = uint8(c9)
	goto g
X:
	if 16 < uint32(h) {
		goto ag
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)))
	eW = *(*int64)(unsafe.Add(a, uint32(C)))
	u = eV ^ eW
	aQ = 56
	aR = 65280
	aS = 40
	aT = 16711680
	aU = 24
	aV = 4278190080
	aW = 8
	eX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eY = *(*int64)(unsafe.Add(a, uint32(C+h+-8)))
	v = eX ^ eY
	L = (u<<(uint(aQ)%64) | u&aR<<(uint(aS)%64) | (u&aT<<(uint(aU)%64) | u&aV<<(uint(aW)%64)) | (int64(uint64(u)>>(uint(aW)%64))&aV | int64(uint64(u)>>(uint(aU)%64))&aT | (int64(uint64(u)>>(uint(aS)%64))&aR | int64(uint64(u)>>(uint(aQ)%64))))) * (v ^ -1)
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	X = base.I64_rotl(L<<(uint(aQ)%64)|L&aR<<(uint(aS)%64)|(L&aT<<(uint(aU)%64)|L&aV<<(uint(aW)%64))|(int64(uint64(L)>>(uint(aW)%64))&aV|int64(uint64(L)>>(uint(aU)%64))&aT|(int64(uint64(L)>>(uint(aS)%64))&aR|int64(uint64(L)>>(uint(aQ)%64))))^(eZ+cg)^(v<<(uint(aQ)%64)|v&aR<<(uint(aS)%64)|(v&aT<<(uint(aU)%64)|v&aV<<(uint(aW)%64))|(int64(uint64(v)>>(uint(aW)%64))&aV|int64(uint64(v)>>(uint(aU)%64))&aT|(int64(uint64(v)>>(uint(aS)%64))&aR|int64(uint64(v)>>(uint(aQ)%64)))))*u, int64(23))
	goto h
Y:
	cY = C + h
	if !(3 < uint32(h)) {
		eQ = int64(*(*uint8)(unsafe.Add(a, uint32(cY+-1))))
		eR = int64(*(*uint16)(unsafe.Add(a, uint32(C))))
		bN = eR
		bO = eQ
		goto d
	}
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(cY+-4))))
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	bN = eT
	bO = eS
	goto d
ag:
	dA = *(*int64)(unsafe.Add(a, uint32(b)))
	cZ = C + h + -16
	e0 = *(*int64)(unsafe.Add(a, uint32(cZ)))
	w = dA ^ e0
	aX = 56
	aY = 65280
	aZ = 40
	a0 = 16711680
	a1 = 24
	a2 = 4278190080
	a3 = 8
	dB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	e1 = *(*int64)(unsafe.Add(a, uint32(cZ)+8))
	x = dB ^ e1
	N = (w<<(uint(aX)%64) | w&aY<<(uint(aZ)%64) | (w&a0<<(uint(a1)%64) | w&a2<<(uint(a3)%64)) | (int64(uint64(w)>>(uint(a3)%64))&a2 | int64(uint64(w)>>(uint(a1)%64))&a0 | (int64(uint64(w)>>(uint(aZ)%64))&aY | int64(uint64(w)>>(uint(aX)%64))))) * (x ^ -1)
	dC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bC = C
	c0 = h
	dD = base.I64_rotl(N<<(uint(aX)%64)|N&aY<<(uint(aZ)%64)|(N&a0<<(uint(a1)%64)|N&a2<<(uint(a3)%64))|(int64(uint64(N)>>(uint(a3)%64))&a2|int64(uint64(N)>>(uint(a1)%64))&a0|(int64(uint64(N)>>(uint(aZ)%64))&aY|int64(uint64(N)>>(uint(aX)%64))))^(dC+cg)^(x<<(uint(aX)%64)|x&aY<<(uint(aZ)%64)|(x&a0<<(uint(a1)%64)|x&a2<<(uint(a3)%64))|(int64(uint64(x)>>(uint(a3)%64))&a2|int64(uint64(x)>>(uint(a1)%64))&a0|(int64(uint64(x)>>(uint(aZ)%64))&aY|int64(uint64(x)>>(uint(aX)%64)))))*w, int64(23))
ah:
	e2 = *(*int64)(unsafe.Add(a, uint32(bC)))
	y = dA ^ e2
	a4 = 56
	a5 = 65280
	a6 = 40
	a7 = 16711680
	a8 = 24
	a9 = 4278190080
	ba = 8
	e3 = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	z = dB ^ e3
	O = (y<<(uint(a4)%64) | y&a5<<(uint(a6)%64) | (y&a7<<(uint(a8)%64) | y&a9<<(uint(ba)%64)) | (int64(uint64(y)>>(uint(ba)%64))&a9 | int64(uint64(y)>>(uint(a8)%64))&a7 | (int64(uint64(y)>>(uint(a6)%64))&a5 | int64(uint64(y)>>(uint(a4)%64))))) * (z ^ -1)
	dE = base.I64_rotl(O<<(uint(a4)%64)|O&a5<<(uint(a6)%64)|(O&a7<<(uint(a8)%64)|O&a9<<(uint(ba)%64))|(int64(uint64(O)>>(uint(ba)%64))&a9|int64(uint64(O)>>(uint(a8)%64))&a7|(int64(uint64(O)>>(uint(a6)%64))&a5|int64(uint64(O)>>(uint(a4)%64))))^(dD+dC)^(z<<(uint(a4)%64)|z&a5<<(uint(a6)%64)|(z&a7<<(uint(a8)%64)|z&a9<<(uint(ba)%64))|(int64(uint64(z)>>(uint(ba)%64))&a9|int64(uint64(z)>>(uint(a8)%64))&a7|(int64(uint64(z)>>(uint(a6)%64))&a5|int64(uint64(z)>>(uint(a4)%64)))))*y, int64(23))
	c1 = 16
	c2 = c0 + -16
	if uint32(c1) < uint32(c2) {
		bC = bC + c1
		c0 = c2
		dD = dE
		goto ah
	}
	X = dE
	goto h
ad:
	fe = *(*int64)(unsafe.Add(a, uint32(d)))
	ff = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ff
	*(*int64)(unsafe.Add(a, uint32(c))) = fe
	fg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	fh = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fh
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fg
	dV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dW
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dV
	dX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dY
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dX
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dZ
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d1
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d3
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d6
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = d5
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d8
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d7
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ea
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d9
	eb = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ec = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ec
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eb
	ed = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ee = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ee
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ed
	goto W
ae:
	da = f
	goto af
}
func Fn9732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, t, u, f, v, aF, g, w, aG, x, y, z, aH, A, B, aI int32
	var aJ, h, i, aK, C, aL, aM, aN, j, D, aO, k, E, aP, F, G int32
	var H, aQ, I, J, K, aR, l, L, aS, N, O, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, P, a2, n, Q, a3, R, S, T, a4, U, a5, a6 int32
	var V, W, a7, X, a8, a9, Y, Z, ba, aa, bb, bc, ab, ac, bd, ad int32
	var be, bf, ae, bg, bh, bi, af, ag, ah, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, d, ai, bT int32
	var o, aj, bU, ak, al, am, an, ao, bV, p, ap, aq, bW, q, ar, bX int32
	var as, at, bY, au, bZ, r, av, b0, aw, ax, ay, b1, az, b2, b3, aA int32
	var b4, b5, aB, b6, aC, b7, b8, aD, b9, ca, cb, cc, e, c, s, cd int32
	var aE int32
	b = l0
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < t {
		goto i
	}
	u = 44
j:
	switch u {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	case 8:
		goto r
	case 9, 10, 11, 12, 13, 14, 15, 26, 34, 39, 40, 41, 42, 43, 44, 46, 49, 58, 59, 60, 61, 63:
		c = 0
		goto a
	case 16:
		goto s
	case 17:
		goto t
	case 18, 19:
		goto u
	case 20, 45:
		s = 32
		goto b
	case 21:
		goto v
	case 22:
		goto w
	case 23:
		goto x
	case 24:
		goto y
	case 25:
		goto z
	case 27:
		goto A
	case 28:
		goto B
	case 29:
		goto C
	case 30:
		goto D
	case 31:
		goto E
	case 32:
		goto F
	case 33, 57:
		goto G
	case 35:
		goto H
	case 36:
		goto I
	case 37:
		goto J
	case 38:
		goto K
	case 47:
		goto L
	case 48:
		goto M
	case 50:
		goto N
	case 51:
		goto O
	case 52:
		goto P
	case 53:
		goto Q
	case 54:
		goto R
	case 55:
		goto S
	case 56:
		goto T
	case 62:
		goto U
	case 64:
		goto V
	}
	f = b + 4
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v == 0 {
		goto W
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = aF + 68
	w = v * 76
X:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	x = Fn9732(m, aG+8, l1)
	a = m.M
	if x != 0 {
		A = x
		goto e
	}
	y = w + -76
	if y != 0 {
		g = g + 76
		w = y
		goto X
	}
W:
	z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if z != 0 {
		goto Y
	}
	B = 0
Z:
	return B
f:
	b = aE + 8
	goto h
b:
	cd = *(*int32)(unsafe.Add(a, uint32(b+s)))
	aE = cd
	goto f
a:
	return c
c:
	if e != 0 {
		aE = e
		goto f
	}
	c = 0
	goto a
V:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, b9, ca)
	a = m.M
	c = cc
	goto a
U:
	aB = b + 4
	b6 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = Fn9732(m, b6+8, l1)
	a = m.M
	if aC != 0 {
		aD = aC
		goto aa
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	b8 = Fn9732(m, b7+8, l1)
	a = m.M
	aD = b8
aa:
	return aD
G:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = b5
	goto c
T:
	s = 48
	goto b
S:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	e = b4
	goto c
R:
	ay = b + 4
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = Fn9732(m, b1+8, l1)
	a = m.M
	if az != 0 {
		aA = az
		goto ab
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	b3 = Fn9732(m, b2+8, l1)
	a = m.M
	aA = b3
ab:
	return aA
Q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if au != 0 {
		goto ac
	}
	return 0
P:
	bY = Fn9747(m, b+4, l1)
	a = m.M
	return bY
O:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aq != 0 {
		goto ad
	}
	return 0
N:
	d = b + 4
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai == 0 {
		goto ae
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = bT + 68
	aj = ai * 80
af:
	bU = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = Fn9732(m, bU+8, l1)
	a = m.M
	if ak != 0 {
		p = ak
		goto d
	}
	al = aj + -80
	if al != 0 {
		o = o + 80
		aj = al
		goto af
	}
ae:
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if am == 0 {
		goto ag
	}
	an = Fn9732(m, am+8, l1)
	a = m.M
	if an != 0 {
		p = an
		goto d
	}
ag:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ao != 0 {
		goto ah
	}
	ap = 0
ai:
	return ap
M:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, bP, bQ)
	a = m.M
	return bS
L:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, bL, bM)
	a = m.M
	return bO
K:
	bG = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bH = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = Fn9745(m, bG, bH, bI, bJ)
	a = m.M
	return bK
J:
	bB = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bC = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = Fn9745(m, bB, bC, bD, bE)
	a = m.M
	return bF
I:
	bw = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bx = *(*int32)(unsafe.Add(a, uint32(b+44)))
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = Fn9745(m, bw, bx, by, bz)
	a = m.M
	return bA
H:
	br = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bs = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = Fn9745(m, br, bs, bt, bu)
	a = m.M
	return bv
F:
	bn = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = Fn9744(m, bn, bo, bp)
	a = m.M
	return bq
E:
	bm = Fn9743(m, b+4, l1)
	a = m.M
	return bm
D:
	bl = Fn9742(m, b+4, l1)
	a = m.M
	return bl
C:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, bi, af)
	a = m.M
	if ah != 0 {
		c = ah
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bk = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, bj, af)
	a = m.M
	return bk
B:
	bh = Fn9742(m, b+4, l1)
	a = m.M
	return bh
A:
	bg = Fn9742(m, b+4, l1)
	a = m.M
	return bg
z:
	ac = b + 4
	bd = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	ad = Fn9732(m, bd+8, l1)
	a = m.M
	if ad != 0 {
		ae = ad
		goto aj
	}
	be = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	bf = Fn9732(m, be+8, l1)
	a = m.M
	ae = bf
aj:
	return ae
y:
	Z = b + 4
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	aa = Fn9732(m, ba+8, l1)
	a = m.M
	if aa != 0 {
		ab = aa
		goto ak
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	bc = Fn9732(m, bb+8, l1)
	a = m.M
	ab = bc
ak:
	return ab
x:
	W = b + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	X = Fn9732(m, a7+8, l1)
	a = m.M
	if X != 0 {
		Y = X
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+32))
	a9 = Fn9732(m, a8+8, l1)
	a = m.M
	Y = a9
al:
	return Y
w:
	T = b + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(T)+28))
	U = Fn9732(m, a4+8, l1)
	a = m.M
	if U != 0 {
		V = U
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+32))
	a6 = Fn9732(m, a5+8, l1)
	a = m.M
	V = a6
am:
	return V
v:
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P != 0 {
		goto an
	}
	return 0
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = a1
	goto c
t:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = Fn9740(m, b+4, aY, aZ)
	a = m.M
	return a0
s:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = Fn9739(m, b+8, aV, aW)
	a = m.M
	return aX
r:
	aU = Fn9738(m, b+4, l1)
	a = m.M
	return aU
q:
	aT = Fn9737(m, b+4, l1)
	a = m.M
	return aT
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K != 0 {
		goto ao
	}
	return 0
o:
	j = b + 8
	D = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if D == 0 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)+60))
	k = aO + 68
	E = D * 76
aq:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	F = Fn9732(m, aP+8, l1)
	a = m.M
	if F != 0 {
		I = F
		goto g
	}
	G = E + -76
	if G != 0 {
		k = k + 76
		E = G
		goto aq
	}
ap:
	H = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if H != 0 {
		goto ar
	}
	J = 0
as:
	return J
n:
	aN = Fn9735(m, b+4, l1)
	a = m.M
	return aN
m:
	s = 16
	goto b
l:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = Fn9734(m, aL, l1)
	a = m.M
	return aM
k:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = aJ
	i = aI << 4
at:
	if i != 0 {
		goto au
	}
	return 0
i:
	u = t + -3
	goto j
e:
	B = A
	goto Z
Y:
	aH = Fn9732(m, z+8, l1)
	a = m.M
	A = aH
	goto e
au:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	C = Fn9732(m, aK+8, l1)
	a = m.M
	if C == 0 {
		h = h + 16
		i = i + -16
		goto at
	}
	c = C
	goto a
g:
	J = I
	goto as
ar:
	aQ = Fn9732(m, H+8, l1)
	a = m.M
	I = aQ
	goto g
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = aR + 68
	L = K * 76
av:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	N = Fn9732(m, aS+8, l1)
	a = m.M
	if N != 0 {
		c = N
		goto a
	}
	O = L + -76
	if O != 0 {
		l = l + 76
		L = O
		goto av
	}
	return 0
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = a2
	Q = P << 2
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	R = Fn9732(m, a3+8, l1)
	a = m.M
	if R != 0 {
		c = R
		goto a
	}
	S = Q + -4
	if S != 0 {
		n = n + 4
		Q = S
		goto aw
	}
	return 0
d:
	ap = p
	goto ai
ah:
	bV = Fn9732(m, ao+8, l1)
	a = m.M
	p = bV
	goto d
ad:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = bW + 68
	ar = aq * 76
ax:
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	as = Fn9732(m, bX+8, l1)
	a = m.M
	if as != 0 {
		c = as
		goto a
	}
	at = ar + -76
	if at != 0 {
		q = q + 76
		ar = at
		goto ax
	}
	return 0
ac:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = bZ
	av = au << 2
ay:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = Fn9732(m, b0+8, l1)
	a = m.M
	if aw != 0 {
		c = aw
		goto a
	}
	ax = av + -4
	if ax != 0 {
		r = r + 4
		av = ax
		goto ay
	}
	return 0
}
func Fn9733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, b, d, j, e, f, g, k, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = i + 68
	d = c * 76
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn9732(m, j+8, l1)
	a = m.M
	if e != 0 {
		h = e
		goto a
	}
	f = d + -76
	if f != 0 {
		b = b + 76
		d = f
		goto c
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto d
	}
	return 0
a:
	return h
d:
	k = Fn9732(m, g+8, l1)
	a = m.M
	h = k
	goto a
}
func Fn9734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, p, q, h, b, i, j, k, r, c, l, s, n, o int32
	var d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != 2 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = m.T0[f].(func(*base.Module, int32, int32) int32)(m, q, e)
	a = m.M
	if h != 0 {
		d = h
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if i == 0 {
		goto c
	}
	j = m.T0[f].(func(*base.Module, int32, int32) int32)(m, i, e)
	a = m.M
	if j != 0 {
		d = j
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if k != 0 {
		goto d
	}
	return 0
a:
	return d
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = r
	l = k << 2
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	n = Fn9732(m, s+8, l1)
	a = m.M
	if n != 0 {
		d = n
		goto a
	}
	o = l + -4
	if o != 0 {
		c = c + 4
		l = o
		goto e
	}
	return 0
}
func Fn9735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, e, f, g, i, j, b int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	if e != 0 {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto b
	}
	g = m.T0[d].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = Fn9732(m, i+8, l1)
	a = m.M
	b = j
a:
	return b
}
func Fn9736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, b, d, j, e, f, g, k, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	b = i + 68
	d = c * 76
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn9732(m, j+8, l1)
	a = m.M
	if e != 0 {
		h = e
		goto a
	}
	f = d + -76
	if f != 0 {
		b = b + 76
		d = f
		goto c
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g != 0 {
		goto d
	}
	return 0
a:
	return h
d:
	k = Fn9732(m, g+8, l1)
	a = m.M
	h = k
	goto a
}
func Fn9737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, e, f, g, i, j, b int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	if e != 0 {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto b
	}
	g = m.T0[d].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = Fn9732(m, i+8, l1)
	a = m.M
	b = j
a:
	return b
}
func Fn9738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, c, d, l, b, e, n, f, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = m.T0[k].(func(*base.Module, int32, int32) int32)(m, i, j)
	a = m.M
	if c != 0 {
		h = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto b
	}
	return 0
a:
	return h
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = l + 68
	e = d * 72
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	f = Fn9732(m, n+8, l1)
	a = m.M
	if f != 0 {
		h = f
		goto a
	}
	g = e + -72
	if g != 0 {
		b = b + 72
		e = g
		goto c
	}
	return 0
}
func Fn9741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = Fn9732(m, d+8, l1)
	a = m.M
	if b != 0 {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		f = Fn9732(m, e+8, l1)
		a = m.M
		c = f
	}
	return c
}
func Fn9742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, e, f, i, j, b int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn9732(m, g+8, l1)
	a = m.M
	if c != 0 {
		b = c
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, h, d)
		a = m.M
		if f != 0 {
			b = f
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			j = m.T0[e].(func(*base.Module, int32, int32) int32)(m, i, d)
			a = m.M
			b = j
		}
	}
	return b
}
func Fn9743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, c, i, d, e, j, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = m.T0[h].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	if c != 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9732(m, i+8, l1)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto b
	}
	return 0
a:
	return b
b:
	j = Fn9732(m, e+8, l1)
	a = m.M
	b = j
	goto a
}
func Fn9746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, b, e, l, f, g, h, i, j, n, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = k + 68
	e = d * 80
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	f = Fn9732(m, l+8, l1)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
	g = e + -80
	if g != 0 {
		b = b + 80
		e = g
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto d
	}
	i = Fn9732(m, h+8, l1)
	a = m.M
	if i != 0 {
		c = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto e
	}
	return 0
a:
	return c
e:
	n = Fn9732(m, j+8, l1)
	a = m.M
	c = n
	goto a
}
func Fn9747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, h, i, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = m.T0[g].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if b != 0 {
		c = b
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = Fn9732(m, h+8, l1)
	a = m.M
	c = i
b:
	return c
}
func Fn9748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn9732(m, d+8, l1)
	a = m.M
	if b != 0 {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = Fn9732(m, e+8, l1)
		a = m.M
		c = f
	}
	return c
}
func Fn9749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = Fn9732(m, d+8, l1)
	a = m.M
	if b != 0 {
		c = b
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		f = Fn9732(m, e+8, l1)
		a = m.M
		c = f
	}
	return c
}
func Fn10037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a3, a4, b, a5, a6, H, a7, a8, g, I, J, a9, ba, bb, bc, K int32
	var n, bd, be, L, N, bf, bg, bh, O, p, P, Q, R, bi, bj, bk int32
	var S, bl, bm, h, T, U, bn, bo, bp, bq, V, br, bs, W, X, bt int32
	var q, Y, Z, bu, bv, aa, bw, bx, by, bz, ab, bA, bB, i, ac, ad int32
	var bC, bD, bE, bF, ae, bG, bH, af, ag, bI, bJ, bK, ah, bL, bM, bN int32
	var bO, ai, bP, bQ, j, aj, ak, bR, bS, bT, bU, al, bV, bW, am, an int32
	var bX, bY, bZ, ao, b0, b1, b2, b3, ap, b4, b5, k, aq, ar, b6, b7 int32
	var b8, b9, as, ca, cb, at, au, cc, cd, ce, av, cf, cg, ch, ci, aw int32
	var cj, ck, l, ax, ay, cl, cm, cn, co, az, e, aA, aB, cp, c, aC int32
	var r, cq, s, cr, cs, ct, cu, t, cv, cw, aD, aE, aF, cx, A, f int32
	var cy, aG, cz, d, aH, u, cA, v, cB, cC, cD, cE, w, cF, cG, aI int32
	var aJ, aK, cH, cI, x, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aL int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, aM, y int32
	var c5, c6, c7, c8, c9, B, aN, aO, aP, z, aQ, C, D, o, aR, E int64
	var aS, aT, aU, aV, aW, aX, aY, F, da, aZ, db, dc, dd, de, df, dg int64
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, G, a0, a1, a2 int64
	_, _, _, _, _, _ = a3, bi, bx, bM, b1, cg
	a3 = 0
	a4 = m.G0
	b = a4 - 368
	m.G0 = b
	c5 = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = c5
	a5 = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if a5 == 2 {
		K = 20510580
		goto m
	}
	a6 = 20510576
	H = b + 320
	a7 = 0
	a8 = m.G0
	g = a8 - 32
	m.G0 = g
	I = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = a7
	J = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a9
	c6 = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c6
	ba = *(*int32)(unsafe.Add(a, _consts[73]))
	if ba != 2 {
		goto n
	}
	Fn4273(m, J)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = I
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bc == bb {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = g + 32
	K = 20510580
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn10123(m, b+48, n, K)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bd != 1 {
		goto o
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c8
	be = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = be
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+280)) = uint16(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+282)) = uint8(N)
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(N)
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(L)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bf)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 368
	return
n:
	Fn8670(m, a6, g+8)
	a = m.M
	goto e
o:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(bg)
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(bh)
	B = *(*int64)(unsafe.Add(a, uint32(b)+56))
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if p == 2 {
		goto p
	}
	aN = B & 4294967295
	P = 1
	aO = base.I64_extend_i32_u(O)
	if p&P != 0 {
		goto q
	}
	aP = aO*-86400 - aN
	Q = -1
	z = aP
	aQ = aP >> 63
r:
	C = 1000000
	D = 0
	o = 32
	aR = int64(uint64(z) >> (uint(o) % 64))
	E = 4294967295
	aS = z & E
	aT = C * aS
	aU = int64(uint64(aT)>>(uint(o)%64)) + C*aR
	aV = aU&E + D*aS
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D*z + aQ*C + D*aR + int64(uint64(aU)>>(uint(o)%64)) + int64(uint64(aV)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV<<(uint(o)%64) | aT&E
	aW = *(*int64)(unsafe.Add(a, uint32(b)))
	aX = base.I64_extend_i32_s(Q * base.I32_wrap_i64(int64(uint64(B)>>32)))
	aY = aW + aX
	F = 0
	da = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aZ = da + aX>>63 + base.I64_extend_i32_u(base.B2i32(uint64(aY) < uint64(aW)))
	if aZ == F {
		goto s
	}
	R = base.B2i32(aZ < F)
t:
	if R != 0 {
		goto u
	}
p:
	bi = 0
	db = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = db
	bj = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if bj == 2 {
		V = 20510644
		goto v
	}
	bk = 20510640
	S = b + 320
	bl = 0
	bm = m.G0
	h = bm - 32
	m.G0 = h
	T = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bl
	U = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = T
	bn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bn
	dc = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dc
	bo = *(*int32)(unsafe.Add(a, _consts[77]))
	if bo != 2 {
		goto w
	}
	Fn4273(m, U)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = T
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bq == bp {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = h + 32
	V = 20510644
v:
	Fn10123(m, b+48, n, V)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if br == 0 {
		goto x
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = de
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bs
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(X)
	df = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(X)
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(W)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bt)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = G
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+162)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+170)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+178)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+186)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
y:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(bv)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	dg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bx = 0
	dh = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = dh
	by = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if by == 2 {
		ae = 20510596
		goto z
	}
	bz = 20510592
	ab = b + 320
	bA = 0
	bB = m.G0
	i = bB - 32
	m.G0 = i
	ac = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bA
	ad = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ac
	bC = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bC
	di = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = di
	bD = *(*int32)(unsafe.Add(a, _consts[79]))
	if bD != 2 {
		goto A
	}
	Fn4273(m, ad)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = ac
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bF == bE {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = i + 32
	ae = 20510596
z:
	Fn10123(m, b+48, n, ae)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bG != 1 {
		goto B
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dk
	bH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bH
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(ag)
	dl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ag)
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(af)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bI)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dl
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
u:
	q = Fn12723(m, 8)
	a = m.M
	if q == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(q))) = 19608155
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	goto a
q:
	Q = P
	z = aO*86400 + aN
	aQ = 0
	goto r
s:
	R = base.B2i32(aY == F)
	goto t
w:
	Fn8670(m, bk, h+8)
	a = m.M
	goto f
A:
	Fn8670(m, bz, i+8)
	a = m.M
	goto h
B:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(bJ)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(bK)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	dm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bM = 0
	dn = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = dn
	bN = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if bN == 2 {
		al = 20510612
		goto C
	}
	bO = 20510608
	ai = b + 320
	bP = 0
	bQ = m.G0
	j = bQ - 32
	m.G0 = j
	aj = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bP
	ak = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aj
	bR = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bR
	do = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = do
	bS = *(*int32)(unsafe.Add(a, _consts[81]))
	if bS != 2 {
		goto D
	}
	Fn4273(m, ak)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = aj
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bU == bT {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = j + 32
	al = 20510612
C:
	Fn10123(m, b+48, n, al)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bV != 1 {
		goto E
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dq
	bW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bW
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(an)
	dr = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(an)
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(am)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(bX)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
D:
	Fn8670(m, bO, j+8)
	a = m.M
	goto i
E:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bY)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(bZ)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	ds = *(*int64)(unsafe.Add(a, uint32(b)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b1 = 0
	dt = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = dt
	b2 = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if b2 == 2 {
		as = 20510628
		goto F
	}
	b3 = 20510624
	ap = b + 320
	b4 = 0
	b5 = m.G0
	k = b5 - 32
	m.G0 = k
	aq = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = b4
	ar = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aq
	b6 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b6
	du = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = du
	b7 = *(*int32)(unsafe.Add(a, _consts[83]))
	if b7 != 2 {
		goto G
	}
	Fn4273(m, ar)
	a = m.M
	b8 = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = aq
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if b9 == b8 {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = k + 32
	as = 20510628
F:
	Fn10123(m, b+48, n, as)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ca != 1 {
		goto H
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dw
	cb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cb
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+280)) = uint16(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+282)) = uint8(au)
	dx = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(au)
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(at)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(cc)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
G:
	Fn8670(m, b3, k+8)
	a = m.M
	goto j
H:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+65)))
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(cd)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(ce)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	dy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cg = 0
	dz = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = dz
	ch = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b + 367
	if ch == 2 {
		az = 20506260
		goto I
	}
	ci = 20506256
	aw = b + 320
	cj = 0
	ck = m.G0
	l = ck - 32
	m.G0 = l
	ax = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = cj
	ay = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ax
	cl = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cl
	dA = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dA
	cm = *(*int32)(unsafe.Add(a, _consts[85]))
	if cm != 2 {
		goto J
	}
	Fn4273(m, ay)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = ax
	co = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if co == cn {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = l + 32
	az = 20506260
I:
	e = b + 320
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = 0
	cp = m.G0
	c = cp - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aB
	aC = Fn1799(m, n, aA, c+44)
	a = m.M
	if aC < aB {
		goto K
	}
	if aC == 0 {
		goto L
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8690(m, c, r)
	a = m.M
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cq == 0 {
		goto M
	}
	dB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dE
	aD = 1
N:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto c
	}
	Fn2144(m, r)
	a = m.M
c:
	m.G0 = c + 96
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	if cx != 1 {
		goto O
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dM
	goto g
J:
	Fn8670(m, ci, l+8)
	a = m.M
	goto k
P:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(cw)
	aD = 0
	goto N
L:
	cv = 512
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cv)
	goto c
K:
	s = Fn4125(m)
	a = m.M
	if s == 0 {
		goto Q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cs = *(*int32)(unsafe.Add(a, _consts[86]))
	if cs == 2 {
		goto R
	}
	Fn8564(m, c+95)
	a = m.M
R:
	ct = *(*int32)(unsafe.Add(a, _consts[87]))
	if cr == ct {
		goto P
	}
	Fn8565(m, c+56, s)
	a = m.M
S:
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cu)
	t = c + 56
	dF = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dI
	goto c
Q:
	Fn8566(m, c+56)
	a = m.M
	goto S
O:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+321)))
	if l2 == 0 {
		x = A
		goto l
	}
	if A&255 != 2 {
		x = A
		goto l
	}
	f = b + 280
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	aG = 0
	cz = m.G0
	d = cz - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aG
	aH = Fn1799(m, cy, aA, d+44)
	a = m.M
	if aH < aG {
		goto T
	}
	if aH == 0 {
		goto U
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, u)
	a = m.M
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cA == 0 {
		goto V
	}
	dN = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dQ
	aI = 1
W:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	if aK != 0 {
		goto d
	}
	Fn2144(m, u)
	a = m.M
d:
	m.G0 = d + 96
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	if cH != 0 {
		goto g
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+281)))
	x = cI
l:
	if p != 2 {
		goto b
	}
	if aa&255 != 2 {
		goto b
	}
	if ah&255 != 2 {
		goto b
	}
	if ao&255 != 2 {
		goto b
	}
	if av&255 != 2 {
		goto b
	}
	aL = 255
X:
	Fn10121(m, b+240, l1, l2)
	a = m.M
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if cT != 1 {
		goto Y
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
Z:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cG)
	aI = 0
	goto W
U:
	cF = 512
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(cF)
	goto d
T:
	v = Fn4125(m)
	a = m.M
	if v == 0 {
		goto aa
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cC = *(*int32)(unsafe.Add(a, _consts[86]))
	if cC == 2 {
		goto ab
	}
	Fn8564(m, d+95)
	a = m.M
ab:
	cD = *(*int32)(unsafe.Add(a, _consts[87]))
	if cB == cD {
		goto Z
	}
	Fn8565(m, d+56, v)
	a = m.M
ac:
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cE)
	w = d + 56
	dR = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dU
	goto d
aa:
	Fn8566(m, d+56)
	a = m.M
	goto ac
b:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(cJ)
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	*(*uint16)(unsafe.Add(a, uint32(b)+320)) = uint16(cK)
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	*(*uint16)(unsafe.Add(a, uint32(b)+280)) = uint16(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	*(*uint8)(unsafe.Add(a, uint32(b)+282)) = uint8(cM)
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	*(*uint16)(unsafe.Add(a, uint32(b)+194)) = uint16(cN)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(cO)
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	*(*uint16)(unsafe.Add(a, uint32(b)+236)) = uint16(cP)
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	*(*uint8)(unsafe.Add(a, uint32(b)+238)) = uint8(cQ)
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	*(*uint8)(unsafe.Add(a, uint32(b)+234)) = uint8(cR)
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*uint16)(unsafe.Add(a, uint32(b)+232)) = uint16(cS)
	aL = av
	goto X
Y:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+320)))
	*(*uint16)(unsafe.Add(a, uint32(b)+65)) = uint16(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+322)))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(cV)
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+280)))
	*(*uint16)(unsafe.Add(a, uint32(b)+81)) = uint16(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+282)))
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(cX)
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+194)))
	*(*uint16)(unsafe.Add(a, uint32(b)+97)) = uint16(cY)
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	*(*uint8)(unsafe.Add(a, uint32(b)+99)) = uint8(cZ)
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+236)))
	*(*uint16)(unsafe.Add(a, uint32(b)+113)) = uint16(c0)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+238)))
	*(*uint8)(unsafe.Add(a, uint32(b)+115)) = uint8(c1)
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+234)))
	*(*uint8)(unsafe.Add(a, uint32(b)+131)) = uint8(c2)
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+232)))
	*(*uint16)(unsafe.Add(a, uint32(b)+129)) = uint16(c3)
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dy
	*(*uint8)(unsafe.Add(a, uint32(b)+133)) = uint8(c4)
	if x&255 == 2 {
		goto ad
	}
	aM = x
ae:
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 49
	y = Fn12722(m, 112)
	a = m.M
	if y != 0 {
		goto af
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aM = 0
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	goto a
af:
	*(*int64)(unsafe.Add(a, uint32(y))) = 4294967297
	base.MemoryCopy(m, y+8, b+48, int32(104))
	goto ag
}
func Fn10050(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cS, b, A, I, aO, G, B, J, am, aP, an, cT, cU, cV, cW, aQ int32
	var cX, cY, v, aR, aS, cZ, c0, c1, c2, aT, p, C, aU, aV, c3, g int32
	var aW, K, c4, L, c5, c6, c7, c8, N, c9, da, aX, aY, aZ, db, ao int32
	var q, dc, a0, dd, h, a1, O, de, P, df, dg, dh, di, Q, dj, dk int32
	var a2, a3, a4, dl, dm, R, dn, do, dp, a5, dq, dr, w, a6, a7, ds int32
	var dt, du, dv, a8, k, dw, a9, dx, d, ba, S, dy, dz, dA, T, dB int32
	var dC, dD, U, dE, bb, bc, bd, be, dF, dG, dH, dI, bf, dJ, dK, dL int32
	var bg, dM, dN, x, bh, bi, dO, dP, dQ, dR, bj, r, dS, bk, dT, i int32
	var bl, V, dU, W, dV, dW, dX, dY, X, dZ, d0, bm, bn, bo, d1, bp int32
	var d2, d3, d4, bq, d5, d6, y, br, bs, d7, d8, d9, ea, bt, l, eb int32
	var bu, ec, e, bv, Y, ed, Z, ee, ef, eg, aa, eh, bw, bx, by, ei int32
	var ej, ap, H, ek, el, em, bz, en, eo, z, bA, bB, ep, eq, er, es int32
	var bC, n, et, bD, eu, j, bE, ab, ev, ac, ew, ex, ey, ez, ad, eA int32
	var eB, bF, bG, bH, eC, eD, bI, o, eE, eF, D, eG, eH, bJ, eI, bK int32
	var eJ, f, bL, ae, eK, af, eL, eM, eN, ag, eO, bM, bN, bO, eP, eQ int32
	var bP, aq, E, eR, eS, c, eT, eU, bQ, eV, eW, eX, bR, eY, eZ, e0 int32
	var e1, bS, e2, e3, e4, ah, bT, bU, bV, e5, F, bW, ar, bX, as, bY int32
	var at, au, bZ, av, b0, b1, aw, b2, b3, b4, e6, e7, b5, b6, e8, e9 int32
	var ax, b7, ay, fa, b8, b9, fb, t, ca, fc, cb, fd, cc, fe, cd, ff int32
	var u, ce, cf, fg, s, cg, az, ch, aA, ci, aB, aC, cj, aD, ck, cl int32
	var aE, cm, cn, co, fh, fi, cp, cq, fj, fk, fl, fm, fn, fo, fp, fq int32
	var cr, fr, cs, aF, ct, ai, aG, aH, cu, cv, aI, cw, cx, aJ, cy, cz int32
	var cA, fs, ft, cB, cC int32
	var cD, cE, cF, cG, cH, cI, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9 int64
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW int64
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, hf, hg, hh, aK, hi, cJ, cK, aj, hj, hk, hl, hm, hn, ho int64
	var hp, hq, hr, aL, hs, cL, cM, ak, aM, cN, cO, cP, ht, aN, hu, cQ int64
	var cR, al int64
	_, _, _, _, _, _, _, _ = cU, dn, dJ, d2, ek, eE, eR, eV
	cS = m.G0
	b = cS - 512
	m.G0 = b
	Fn10130(m, b+120, l1, 19580710, 3)
	a = m.M
	A = b + 136
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+128))
	G = *(*int32)(unsafe.Add(a, uint32(b)+124))
	B = *(*int32)(unsafe.Add(a, uint32(b)+120))
	J = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if J != -1 {
		goto x
	}
	cD = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cE
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cD
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cE
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 512
	return
x:
	cF = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cI
	am = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fu = *(*int64)(unsafe.Add(a, uint32(b)+176))
	an = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cI
	cU = 0
	fv = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = fv
	cV = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 511
	if cV == 2 {
		aT = 20506260
		goto y
	}
	cW = 20506256
	aQ = b + 120
	cX = 0
	cY = m.G0
	v = cY - 32
	m.G0 = v
	aR = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = cX
	aS = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aR
	cZ = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cZ
	fw = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = fw
	c0 = *(*int32)(unsafe.Add(a, _consts[85]))
	if c0 != 2 {
		goto z
	}
	Fn4273(m, aS)
	a = m.M
	c1 = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = aR
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if c2 == c1 {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = v + 32
	aT = 20506260
y:
	p = b + 120
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = 0
	c3 = m.G0
	g = c3 - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aV
	aW = Fn1799(m, C, aU, g+44)
	a = m.M
	if aW < aV {
		goto A
	}
	if aW == 0 {
		goto B
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, K)
	a = m.M
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c4 == 0 {
		goto C
	}
	fx = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fA
	aX = 1
D:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ
	if aZ != 0 {
		goto e
	}
	Fn2144(m, K)
	a = m.M
e:
	m.G0 = g + 96
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if db != 1 {
		goto E
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fI
F:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+50)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+58)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+66)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+74)) = aM
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cP
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cO
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	if J != 0 {
		Fn12726(m, an)
		a = m.M
	}
	if am == -1 {
		goto a
	}
	if G == 0 {
		goto G
	}
	if I == 0 {
		goto H
	}
	ht = *(*int64)(unsafe.Add(a, uint32(B)))
	aG = B
	aH = B + 8
	cu = I
	aN = (ht ^ -1) & -9187201950435737472
I:
	if aN != 0 {
		aJ = aG
		cy = aH
		al = aN
		goto J
	}
	cv = aG
	aI = aH
K:
	cw = aI + 8
	cx = cv + -96
	hu = *(*int64)(unsafe.Add(a, uint32(aI)))
	cQ = -9187201950435737472
	cR = hu & cQ
	if cR == cQ {
		cv = cx
		aI = cw
		goto K
	}
	aJ = cx
	cy = cw
	al = cR ^ -9187201950435737472
J:
	cz = 0
	cA = aJ + (cz-int32(uint32(base.I32_wrap_i64(base.I64_ctz(al)))>>3))*12
	fs = *(*int32)(unsafe.Add(a, uint32(cA+-12)))
	if fs != cz {
		ft = *(*int32)(unsafe.Add(a, uint32(cA+-8)))
		Fn12726(m, ft)
		a = m.M
	}
	cB = cu + -1
	if cB != 0 {
		aG = aJ
		aH = cy
		cu = cB
		aN = (al + -1) & al
		goto I
	}
H:
	cC = G * 12 & -8
	if cC+G != -25 {
		Fn12726(m, B-cC+-16)
		a = m.M
	}
G:
	if am == 0 {
		goto a
	}
	Fn12726(m, aP)
	a = m.M
	goto a
z:
	Fn8670(m, cW, v+8)
	a = m.M
	goto l
L:
	Fn8570(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(da)
	aX = 0
	goto D
B:
	c9 = 512
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(c9)
	goto e
A:
	L = Fn4125(m)
	a = m.M
	if L == 0 {
		goto M
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c6 = *(*int32)(unsafe.Add(a, _consts[86]))
	if c6 == 2 {
		goto N
	}
	Fn8564(m, g+95)
	a = m.M
N:
	c7 = *(*int32)(unsafe.Add(a, _consts[87]))
	if c5 == c7 {
		goto L
	}
	Fn8565(m, g+56, L)
	a = m.M
O:
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(c8)
	N = g + 56
	fB = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fE
	goto e
M:
	Fn8566(m, g+56)
	a = m.M
	goto O
E:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if l2 == 0 {
		R = ao
		goto m
	}
	if ao&255 != 2 {
		R = ao
		goto m
	}
	q = b + 464
	dc = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = 0
	dd = m.G0
	h = dd - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = a0
	a1 = Fn1799(m, dc, aU, h+44)
	a = m.M
	if a1 < a0 {
		goto P
	}
	if a1 == 0 {
		goto Q
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Fn8690(m, h, O)
	a = m.M
	de = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if de == 0 {
		goto R
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fM
	a2 = 1
S:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a4
	if a4 != 0 {
		goto f
	}
	Fn2144(m, O)
	a = m.M
f:
	m.G0 = h + 96
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if dl != 0 {
		goto F
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	R = dm
m:
	dn = 0
	fR = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = fR
	do = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if do == 2 {
		a8 = 20509220
		goto T
	}
	dp = 20509216
	a5 = b + 464
	dq = 0
	dr = m.G0
	w = dr - 32
	m.G0 = w
	a6 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = dq
	a7 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = a6
	ds = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ds
	fS = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = fS
	dt = *(*int32)(unsafe.Add(a, _consts[89]))
	if dt != 2 {
		goto U
	}
	Fn4273(m, a7)
	a = m.M
	du = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = a6
	dv = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if dv == du {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = w + 32
	a8 = 20509220
T:
	k = b + 120
	dw = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = 0
	dx = m.G0
	d = dx - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	ba = Fn1799(m, C, dw, d+8)
	a = m.M
	if ba < a9 {
		goto V
	}
	if ba == 0 {
		goto W
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn8860(m, d+8, S)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dy == 0 {
		goto X
	}
	fT = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = fV
	dz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = dA
	bc = 1
Y:
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bb
	bd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = be
	if be != 0 {
		goto g
	}
	Fn2144(m, S)
	a = m.M
g:
	m.G0 = d + 96
	dF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dF != 1 {
		goto Z
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = f2
	dG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dH
	goto c
aa:
	Fn8570(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(dk)
	a2 = 0
	goto S
Q:
	dj = 512
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(dj)
	goto f
P:
	P = Fn4125(m)
	a = m.M
	if P == 0 {
		goto ab
	}
	df = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dg = *(*int32)(unsafe.Add(a, _consts[86]))
	if dg == 2 {
		goto ac
	}
	Fn8564(m, h+95)
	a = m.M
ac:
	dh = *(*int32)(unsafe.Add(a, _consts[87]))
	if df == dh {
		goto aa
	}
	Fn8565(m, h+56, P)
	a = m.M
ad:
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(di)
	Q = h + 56
	fN = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fQ
	goto f
ab:
	Fn8566(m, h+56)
	a = m.M
	goto ad
U:
	Fn8670(m, dp, w+8)
	a = m.M
	goto n
ae:
	Fn8570(m, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 1
	bb = dE
	bc = 0
	goto Y
W:
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto g
V:
	T = Fn4125(m)
	a = m.M
	if T == 0 {
		goto af
	}
	dB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dC = *(*int32)(unsafe.Add(a, _consts[86]))
	if dC == 2 {
		goto ag
	}
	Fn8564(m, d+95)
	a = m.M
ag:
	dD = *(*int32)(unsafe.Add(a, _consts[87]))
	if dB == dD {
		goto ae
	}
	Fn8565(m, d+56, T)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	U = d + 56
	fW = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fZ
	goto g
af:
	Fn8566(m, d+56)
	a = m.M
	goto ah
Z:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dJ = 0
	f3 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = f3
	dK = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 511
	if dK == 2 {
		bj = 20509284
		goto ai
	}
	dL = 20509280
	bg = b + 120
	dM = 0
	dN = m.G0
	x = dN - 32
	m.G0 = x
	bh = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = dM
	bi = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = bi
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = bh
	dO = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dO
	f4 = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = f4
	dP = *(*int32)(unsafe.Add(a, _consts[91]))
	if dP != 2 {
		goto aj
	}
	Fn4273(m, bi)
	a = m.M
	dQ = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = bh
	dR = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if dR == dQ {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = x + 32
	bj = 20509284
ai:
	r = b + 344
	dS = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = 0
	dT = m.G0
	i = dT - 96
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = bk
	bl = Fn1799(m, C, dS, i+44)
	a = m.M
	if bl < bk {
		goto ak
	}
	if bl == 0 {
		goto al
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Fn8690(m, i, V)
	a = m.M
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dU == 0 {
		goto am
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = f8
	bm = 1
an:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bo
	if bo != 0 {
		goto h
	}
	Fn2144(m, V)
	a = m.M
h:
	m.G0 = i + 96
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if d1 != 1 {
		goto ao
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
aj:
	Fn8670(m, dL, x+8)
	a = m.M
	goto o
ap:
	Fn8570(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(d0)
	bm = 0
	goto an
al:
	dZ = 512
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(dZ)
	goto h
ak:
	W = Fn4125(m)
	a = m.M
	if W == 0 {
		goto aq
	}
	dV = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dW = *(*int32)(unsafe.Add(a, _consts[86]))
	if dW == 2 {
		goto ar
	}
	Fn8564(m, i+95)
	a = m.M
ar:
	dX = *(*int32)(unsafe.Add(a, _consts[87]))
	if dV == dX {
		goto ap
	}
	Fn8565(m, i+56, W)
	a = m.M
as:
	dY = 1
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(dY)
	X = i + 56
	f9 = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = gc
	goto h
aq:
	Fn8566(m, i+56)
	a = m.M
	goto as
ao:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+345)))
	d2 = 0
	gh = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = gh
	d3 = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if d3 == 2 {
		bt = 20509236
		goto at
	}
	d4 = 20509232
	bq = b + 464
	d5 = 0
	d6 = m.G0
	y = d6 - 32
	m.G0 = y
	br = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = d5
	bs = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bs
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = br
	d7 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = d7
	gi = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = gi
	d8 = *(*int32)(unsafe.Add(a, _consts[93]))
	if d8 != 2 {
		goto au
	}
	Fn4273(m, bs)
	a = m.M
	d9 = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = br
	ea = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if ea == d9 {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = y + 32
	bt = 20509236
at:
	l = b + 120
	eb = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = 0
	ec = m.G0
	e = ec - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bu
	bv = Fn1799(m, C, eb, e+44)
	a = m.M
	if bv < bu {
		goto av
	}
	if bv == 0 {
		goto aw
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8810(m, e, Y)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	if ed == 0 {
		goto ax
	}
	gj = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = gm
	bw = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bx {
		goto i
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = by
	if by != 0 {
		goto i
	}
	Fn2144(m, Y)
	a = m.M
i:
	m.G0 = e + 96
	ei = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ei != 1 {
		goto az
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gw
	goto c
au:
	Fn8670(m, d4, y+8)
	a = m.M
	goto p
aA:
	Fn8570(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	eh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = eh
	gs = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = gs
	bw = 0
	goto ay
aw:
	*(*int64)(unsafe.Add(a, uint32(l))) = -4294967296
	goto i
av:
	Z = Fn4125(m)
	a = m.M
	if Z == 0 {
		goto aB
	}
	ee = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ef = *(*int32)(unsafe.Add(a, _consts[86]))
	if ef == 2 {
		goto aC
	}
	Fn8564(m, e+95)
	a = m.M
aC:
	eg = *(*int32)(unsafe.Add(a, _consts[87]))
	if ee == eg {
		goto aA
	}
	Fn8565(m, e+56, Z)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	aa = e + 56
	gn = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = gr
	goto i
aB:
	Fn8566(m, e+56)
	a = m.M
	goto aD
az:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+128))
	H = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ek = 0
	gx = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = gx
	el = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 511
	if el == 2 {
		bC = 20509252
		goto aE
	}
	em = 20509248
	bz = b + 120
	en = 0
	eo = m.G0
	z = eo - 32
	m.G0 = z
	bA = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = en
	bB = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = bB
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bA
	ep = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ep
	gy = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = gy
	eq = *(*int32)(unsafe.Add(a, _consts[95]))
	if eq != 2 {
		goto aF
	}
	Fn4273(m, bB)
	a = m.M
	er = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = bA
	es = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if es == er {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = z + 32
	bC = 20509252
aE:
	n = b + 384
	et = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = 0
	eu = m.G0
	j = eu - 96
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = bD
	bE = Fn1799(m, C, et, j+44)
	a = m.M
	if bE < bD {
		goto aG
	}
	if bE == 0 {
		goto aH
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Fn9193(m, j, ab)
	a = m.M
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if ev == 0 {
		goto aI
	}
	gz = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = gC
	bF = 1
aJ:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bH
	if bH != 0 {
		goto j
	}
	Fn2144(m, ab)
	a = m.M
j:
	m.G0 = j + 96
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+384)))
	if eC != 1 {
		goto aK
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if uint32(H+-1) <= 4294967293 {
		goto r
	}
	goto c
aF:
	Fn8670(m, em, z+8)
	a = m.M
	goto q
aL:
	Fn8570(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(j)+2)))
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(eA)
	eB = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(eB)
	bF = 0
	goto aJ
aH:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto j
aG:
	ac = Fn4125(m)
	a = m.M
	if ac == 0 {
		goto aM
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ex = *(*int32)(unsafe.Add(a, _consts[86]))
	if ex == 2 {
		goto aN
	}
	Fn8564(m, j+95)
	a = m.M
aN:
	ey = *(*int32)(unsafe.Add(a, _consts[87]))
	if ew == ey {
		goto aL
	}
	Fn8565(m, j+56, ac)
	a = m.M
aO:
	ez = 1
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(ez)
	ad = j + 56
	gD = *(*int64)(unsafe.Add(a, uint32(ad)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = gG
	goto j
aM:
	Fn8566(m, j+56)
	a = m.M
	goto aO
aP:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = am
	E = b + 424
	eR = 0
	eS = m.G0
	c = eS - 96
	m.G0 = c
	g3 = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = g3
	eT = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if eT == 2 {
		bQ = 20507028
		goto aQ
	}
	eU = Fn8648(m, 20507024, c+48)
	a = m.M
	bQ = eU
aQ:
	eV = 0
	g4 = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = g4
	eW = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if eW == 2 {
		bR = 20507044
		goto aR
	}
	eX = Fn8648(m, 20507040, c+48)
	a = m.M
	bR = eX
aR:
	eY = *(*int32)(unsafe.Add(a, uint32(bR)))
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	e0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	Fn9349(m, c+48, eZ, e0)
	a = m.M
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if e1 != 1 {
		goto aS
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g8
aT:
	g9 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = hc
	bV = 1
aU:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bV)
	m.G0 = c + 96
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if e5 != 1 {
		goto aV
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if J != 0 {
		Fn12726(m, an)
		a = m.M
	}
	F = b + 120
	bW = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if bW == -1 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ar == 0 {
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bX == 0 {
		goto aW
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)))
	hh = *(*int64)(unsafe.Add(a, uint32(as)))
	bY = bX
	at = as
	au = as + 8
	aK = (hh ^ -1) & -9187201950435737472
aX:
	if aK != 0 {
		aw = at
		b2 = au
		aj = aK
		goto aY
	}
	bZ = at
	av = au
aZ:
	b0 = av + 8
	b1 = bZ + -96
	hi = *(*int64)(unsafe.Add(a, uint32(av)))
	cJ = -9187201950435737472
	cK = hi & cJ
	if cK == cJ {
		bZ = b1
		av = b0
		goto aZ
	}
	aw = b1
	b2 = b0
	aj = cK ^ -9187201950435737472
aY:
	b3 = 0
	b4 = aw + (b3-int32(uint32(base.I32_wrap_i64(base.I64_ctz(aj)))>>3))*12
	e6 = *(*int32)(unsafe.Add(a, uint32(b4+-12)))
	if e6 == b3 {
		goto a0
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b4+-8)))
	Fn12725(m, e7)
	a = m.M
a0:
	b5 = bY + -1
	if b5 != 0 {
		bY = b5
		at = aw
		au = b2
		aK = (aj + -1) & aj
		goto aX
	}
aW:
	b6 = ar * 12 & -8
	if b6+ar == -25 {
		goto t
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(F)))
	Fn12725(m, e8-b6+-16)
	a = m.M
t:
	if bW == 0 {
		goto s
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(F)+52))
	Fn12725(m, e9)
	a = m.M
s:
	if !(4294967293 < uint32(aq+-1)) {
		Fn12726(m, bP)
		a = m.M
	}
	if 4294967293 < uint32(H+-1) {
		goto a
	}
	Fn12726(m, ap)
	a = m.M
	goto a
r:
	Fn12726(m, ap)
	a = m.M
	goto c
aK:
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+388)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+386)))
	o = b + 120
	eE = 20509256
	eF = m.G0
	D = eF - 16
	m.G0 = D
	gL = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = gL
	eG = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(D))) = D + 15
	if eG != 2 {
		goto a1
	}
	bJ = 20509268
a2:
	m.G0 = D + 16
	eI = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = 0
	eJ = m.G0
	f = eJ - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bK
	bL = Fn1799(m, C, eI, f+44)
	a = m.M
	if bL < bK {
		goto a3
	}
	if bL == 0 {
		goto a4
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Fn8810(m, f, ae)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	if eK == 0 {
		goto a5
	}
	gM = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = gP
	bM = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bO
	if bO != 0 {
		goto k
	}
	Fn2144(m, ae)
	a = m.M
k:
	m.G0 = f + 96
	eP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eP != 1 {
		goto aP
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gY
	if 4294967293 < uint32(H+-1) {
		goto c
	}
	goto r
a1:
	eH = Fn8648(m, 20509264, D)
	a = m.M
	bJ = eH
	goto a2
a7:
	Fn8570(m, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	eO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = eO
	gU = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = gU
	bM = 0
	goto a6
a4:
	*(*int64)(unsafe.Add(a, uint32(o))) = -4294967296
	goto k
a3:
	af = Fn4125(m)
	a = m.M
	if af == 0 {
		goto a8
	}
	eL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eM = *(*int32)(unsafe.Add(a, _consts[86]))
	if eM == 2 {
		goto a9
	}
	Fn8564(m, f+95)
	a = m.M
a9:
	eN = *(*int32)(unsafe.Add(a, _consts[87]))
	if eL == eN {
		goto a7
	}
	Fn8565(m, f+56, af)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	ag = f + 56
	gQ = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = gT
	goto k
a8:
	Fn8566(m, f+56)
	a = m.M
	goto ba
aS:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if bS != 2 {
		ah = bS
		goto u
	}
	if l2 == 0 {
		ah = 2
		goto u
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9349(m, c+8, e2, eY)
	a = m.M
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if e3 != 0 {
		goto aT
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	ah = e4
u:
	bT = 0
	if ah&255 == 2 {
		goto bb
	}
	bU = ah
bc:
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(bU)
	bV = bT
	goto aU
bb:
	bU = bT
	goto bc
aV:
	if R&255 == 2 {
		goto bd
	}
	ax = R
be:
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bf
	hj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hq
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+425)))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = H
	if bp == 2 {
		goto bf
	}
	ay = bp
bg:
	*(*uint8)(unsafe.Add(a, uint32(b)+337)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ej
	*(*uint16)(unsafe.Add(a, uint32(b)+334)) = uint16(eD)
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cT
	*(*uint8)(unsafe.Add(a, uint32(b)+338)) = uint8(b7)
	if bf != 0 {
		goto d
	}
	if bI&65535 != 0 {
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if fa != -1 {
		goto d
	}
	if ay&1 != 0 {
		goto d
	}
	if H != -1 {
		goto d
	}
	if aq != -1 {
		goto d
	}
	b8 = 1
	b9 = b7 & b8
	fb = m.G0
	t = fb - 16
	m.G0 = t
	if ax&b8 != 0 {
		goto bh
	}
	if b9 != 0 {
		goto bi
	}
	ca = 20504200
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if fc == 3 {
		u = ca
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 20504200
	Fn9434(m, 20504204, t+12)
	a = m.M
	u = ca
b:
	m.G0 = t + 16
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf + 1
	if cf < 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fg
	s = b + 224
	cg = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if cg == -1 {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if az == 0 {
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ch == 0 {
		goto bk
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hr = *(*int64)(unsafe.Add(a, uint32(aA)))
	ci = ch
	aB = aA
	aC = aA + 8
	aL = (hr ^ -1) & -9187201950435737472
bl:
	if aL != 0 {
		aE = aB
		cm = aC
		ak = aL
		goto bm
	}
	cj = aB
	aD = aC
bn:
	ck = aD + 8
	cl = cj + -96
	hs = *(*int64)(unsafe.Add(a, uint32(aD)))
	cL = -9187201950435737472
	cM = hs & cL
	if cM == cL {
		cj = cl
		aD = ck
		goto bn
	}
	aE = cl
	cm = ck
	ak = cM ^ -9187201950435737472
bm:
	cn = 0
	co = aE + (cn-int32(uint32(base.I32_wrap_i64(base.I64_ctz(ak)))>>3))*12
	fh = *(*int32)(unsafe.Add(a, uint32(co+-12)))
	if fh == cn {
		goto bo
	}
	fi = *(*int32)(unsafe.Add(a, uint32(co+-8)))
	Fn12725(m, fi)
	a = m.M
bo:
	cp = ci + -1
	if cp != 0 {
		ci = cp
		aB = aE
		aC = cm
		aL = (ak + -1) & ak
		goto bl
	}
bk:
	cq = az * 12 & -8
	if cq+az == -25 {
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Fn12725(m, fj-cq+-16)
	a = m.M
w:
	if cg == 0 {
		goto v
	}
	fk = *(*int32)(unsafe.Add(a, uint32(s)+60))
	Fn12725(m, fk)
	a = m.M
v:
	fl = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if fl < 1 {
		goto bp
	}
	fm = *(*int32)(unsafe.Add(a, uint32(s)+88))
	Fn12725(m, fm)
	a = m.M
bp:
	fn = *(*int32)(unsafe.Add(a, uint32(s)+96))
	if fn < 1 {
		goto bq
	}
	fo = *(*int32)(unsafe.Add(a, uint32(s)+100))
	Fn12725(m, fo)
	a = m.M
bq:
	fp = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if fp == 0 {
		goto br
	}
	fq = *(*int32)(unsafe.Add(a, uint32(s)+76))
	Fn12725(m, fq)
	a = m.M
br:
	goto a
bd:
	ax = 0
	goto be
bf:
	ay = 0
	goto bg
d:
	cr = 120
	fr = m.G0
	cs = fr - 16
	m.G0 = cs
	aF = Fn12722(m, cr)
	a = m.M
	if aF != 0 {
		goto bs
	}
	Fn8571(m, 8, cr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	if b9 != 0 {
		goto bt
	}
	cc = 20504208
	fe = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if fe == 3 {
		u = cc
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 20504208
	Fn9434(m, 20504212, t+12)
	a = m.M
	u = cc
	goto b
bi:
	cb = 20504232
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if fd == 3 {
		u = cb
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 20504232
	Fn9434(m, 20504236, t+12)
	a = m.M
	u = cb
	goto b
bt:
	cd = 20504240
	ff = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
	if ff == 3 {
		u = cd
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 20504240
	Fn9434(m, 20504244, t+12)
	a = m.M
	u = cd
	goto b
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	ct = 120
	base.MemoryCopy(m, aF, b+224, ct)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 61
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	ai = Fn12722(m, 112)
	a = m.M
	if ai != 0 {
		goto bv
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.G0 = cs + 16
	goto bu
bw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	goto a
bv:
	*(*int64)(unsafe.Add(a, uint32(ai))) = 4294967297
	base.MemoryCopy(m, ai+8, b+ct, int32(104))
	goto bw
}
func Fn10369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bu, b, bv, bw, Z, aa, x, ab, ac, e, ad, f, ae, bx, by, bz int32
	var af, bA, bB, n, ag, ah, bC, bD, bE, bF, ai, bG, aj, bH, bI, ak int32
	var y, bJ, bK, bL, bM, o, al, am, bN, bO, bP, bQ, z, an, bR, ao int32
	var g, bS, p, bT, h, ap, A, bU, aq, bV, B, bW, q, C, ar, as int32
	var at, bX, au, av, bY, bZ, aw, ax, b0, c, b1, b2, D, b3, ay, az int32
	var aA, aB, aC, aD, aE, E, b4, aF, aG, S, b5, b6, r, aH, s, aI int32
	var w, b7, t, b8, F, b9, ca, cb, G, aJ, aK, aL, aM, cc, cd, T int32
	var aN, aO, aP, aQ, U, aR, aS, ce, aT, cf, cg, ch, k, ci, cj, l int32
	var ck, aU, V, aV, cl, cm, aW, aX, cn, d, co, cp, H, cq, aY, aZ int32
	var a0, a1, cr, W, I, cs, ct, cu, cv, u, J, a2, i, cw, j, v int32
	var K, cx, cy, cz, L, X, a3, N, cA, cB, cC, O, a4, a5, a6, cD int32
	var P, a7, a8, Q, R, Y, a9, ba, bb, bc, bd, be, bf, bg, cE, cF int32
	var bh, bi, bj, bk, cG, cH, bl, bm int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, bn, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, bo, bp, bq int64
	var br, bs, da, db, dc, dd, de, df, bt, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE int64
	_ = bx
	bu = m.G0
	b = bu - 256
	m.G0 = b
	bv = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+87)))
	if bw&4 != 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = Z + 1
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aa + 1
z:
	x = Fn12723(m, 8)
	a = m.M
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(x))) = l4
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(ab)
B:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	B = b + 76
	cT = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cV
	bW = *(*int32)(unsafe.Add(a, uint32(B)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bW
a:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[74]))
	if cG < cH {
		goto C
	}
	Fn8601(m, l4)
	a = m.M
b:
	m.G0 = b + 256
	return
f:
	Fn2144(m, l4)
	a = m.M
	goto b
c:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
k:
	Fn2144(m, f)
	a = m.M
	goto c
d:
	if l1 == 0 {
		goto e
	}
	if f != 20198636 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aU {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	V = 0
	aV = Fn873(m, l1, b+208, -2147483647, V)
	a = m.M
	if aV == V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	P = V
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a7 {
		Q = P
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a8
	if a8 != 0 {
		Q = P
		goto g
	}
	Fn2144(m, l1)
	a = m.M
	Q = P
g:
	if Q == 0 {
		goto H
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dz
	Fn10417(m, b+104, b+208, l5)
	a = m.M
	dA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dA
	R = b + 112
	dB = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dE
I:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if l2&1 == 0 {
		goto a
	}
	goto c
J:
	cj = m.G0
	l = cj - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19590479
	ck = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(ck)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn11145(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+87)))
	if bZ&32 != 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, _consts[107]))
	if 1073741823 < aw {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = aw + 1
N:
	ax = 20190240
	b0 = m.G0
	c = b0 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 8
	b1 = Fn9156(m, c+16, c+44)
	a = m.M
	if b1 != 0 {
		goto O
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b2
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c4
	D = Fn12722(m, 12)
	a = m.M
	if D == 0 {
		goto P
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b3
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = c5
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	aA = *(*int32)(unsafe.Add(a, _consts[107]))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, _consts[107])) = aB
	if aB != 0 {
		goto m
	}
	Fn2144(m, ax)
	a = m.M
m:
	m.G0 = c + 64
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD == 0 {
		goto k
	}
	goto c
h:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	if aj != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c3
	bX = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bX
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
Q:
	q = b + 144
	C = Fn12722(m, 8)
	a = m.M
	if C != 0 {
		goto R
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if ac != 2 {
		goto S
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
T:
	f = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if l2&1 != 0 {
		goto L
	}
	bx = 0
	cI = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cI
	by = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 255
	if by == 2 {
		ai = 20505780
		goto V
	}
	bz = 20505776
	af = b + 208
	bA = 0
	bB = m.G0
	n = bB - 32
	m.G0 = n
	ag = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bA
	ah = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ag
	bC = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bC
	cJ = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cJ
	bD = *(*int32)(unsafe.Add(a, _consts[109]))
	if bD != 2 {
		goto W
	}
	Fn4273(m, ah)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = ag
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bF == bE {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = n + 32
	ai = 20505780
V:
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = Fn2180(m, l3, bG, e, 0)
	a = m.M
	if aj != -1 {
		goto h
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = bI + 88
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bH
	if y == 0 {
		goto Q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bK = *(*int32)(unsafe.Add(a, _consts[86]))
	if bK == 2 {
		goto X
	}
	bL = 0
	bM = m.G0
	o = bM - 16
	m.G0 = o
	al = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bL
	am = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 255
	bN = *(*int32)(unsafe.Add(a, _consts[86]))
	if bN != 2 {
		goto Y
	}
	Fn4273(m, am)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = al
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bP == bO {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = o + 16
X:
	bQ = *(*int32)(unsafe.Add(a, _consts[87]))
	if bJ == bQ {
		goto K
	}
	z = b + 216
	an = 0
	bR = m.G0
	ao = 48
	g = bR - ao
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(an)
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(bS)
	Fn11411(m, g+36, g+47)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = cN
	m.G0 = g + ao
	cO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
	goto h
S:
	p = b + 72
	bT = m.G0
	h = bT - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
	bn = base.I64_extend_i32_u(int32(4630)) << 32
	ap = 12
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bn | base.I64_extend_i32_u(h+ap)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bn | base.I64_extend_i32_u(h+8)
	Fn8591(m, h+36, 16778685, h+16)
	a = m.M
	A = Fn12722(m, ap)
	a = m.M
	if A != 0 {
		goto Z
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8670(m, bz, n+8)
	a = m.M
	goto o
Y:
	Fn11406(m, o+4)
	a = m.M
	goto p
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bU
	cS = *(*int64)(unsafe.Add(a, uint32(h)+36))
	*(*int64)(unsafe.Add(a, uint32(A))) = cS
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765564
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aq)
	m.G0 = h + 48
	goto B
R:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(C))) = 19765396
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ar)
	goto h
M:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
aa:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E != b4 {
		goto q
	}
	aF = E
	aG = e
ab:
	if aF == -1 {
		goto J
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = S
	b5 = Fn1785(m, aG, b+12, b+176, b+208, S)
	a = m.M
	if b5 == 0 {
		goto ac
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b6 + -1
	r = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
ad:
	s = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
ae:
	w = b + 208
	b7 = m.G0
	t = b7 - 48
	m.G0 = t
	b8 = Fn2181(m, l3, r, s)
	a = m.M
	if b8 != -1 {
		bo = 0
		goto af
	}
	F = Fn4125(m)
	a = m.M
	if F == 0 {
		goto ag
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ca = *(*int32)(unsafe.Add(a, _consts[86]))
	if ca == 2 {
		goto ah
	}
	Fn8564(m, t+47)
	a = m.M
ah:
	cb = *(*int32)(unsafe.Add(a, _consts[87]))
	if b9 == cb {
		goto ai
	}
	Fn8565(m, t+8, F)
	a = m.M
aj:
	G = t + 8
	c6 = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = c9
	bo = 1
af:
	*(*int64)(unsafe.Add(a, uint32(w))) = bo
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto r
	}
	Fn2144(m, s)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto s
	}
	Fn2144(m, r)
	a = m.M
s:
	m.G0 = t + 48
	cc = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cc == 0 {
		goto ak
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = bs
	da = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = br
	db = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bq
	dc = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bp
	dd = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dd
	cd = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cd
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	if aO != 0 {
		goto t
	}
	Fn2144(m, T)
	a = m.M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto c
	}
	goto k
P:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8600(m, 20089860, 55, c+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ch = m.G0
	k = ch - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19590536
	ci = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(ci)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if ce != cf {
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aF = cg
	aG = aT
	goto ab
ac:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aS
	if aS != 0 {
		goto d
	}
	Fn2144(m, U)
	a = m.M
	goto d
ai:
	Fn8570(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8566(m, t+8)
	a = m.M
	goto aj
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto u
	}
	Fn2144(m, f)
	a = m.M
u:
	if l2&1 == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[74]))
	if cE < cF {
		goto al
	}
	Fn8601(m, l4)
	a = m.M
	goto b
v:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dv
	P = 1
	goto G
am:
	do = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dr
	goto v
an:
	i = b + 24
	cw = m.G0
	j = cw - 96
	m.G0 = j
	v = Fn2167(m, l3, l1)
	a = m.M
	if v != 0 {
		goto ao
	}
	K = Fn4125(m)
	a = m.M
	if K == 0 {
		goto ap
	}
	cx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cy = *(*int32)(unsafe.Add(a, _consts[86]))
	if cy == 2 {
		goto aq
	}
	Fn8564(m, j+95)
	a = m.M
aq:
	cz = *(*int32)(unsafe.Add(a, _consts[87]))
	if cx == cz {
		goto ar
	}
	Fn8565(m, j+16, K)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	L = j + 16
	dg = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dj
j:
	m.G0 = j + 96
	cD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = cD
	goto g
F:
	cr = m.G0
	W = cr - 16
	m.G0 = W
	I = Fn4125(m)
	a = m.M
	if I == 0 {
		bt = 0
		goto at
	}
	cs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ct = *(*int32)(unsafe.Add(a, _consts[86]))
	if ct == 2 {
		goto au
	}
	Fn8564(m, W+15)
	a = m.M
au:
	cu = *(*int32)(unsafe.Add(a, _consts[87]))
	if cs == cu {
		goto av
	}
	Fn8565(m, b+216, I)
	a = m.M
	bt = 1
at:
	*(*int64)(unsafe.Add(a, uint32(b+208))) = bt
	m.G0 = W + 16
	cv = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cv != 0 {
		goto am
	}
	u = b + 176
	J = Fn12722(m, 8)
	a = m.M
	if J != 0 {
		goto aw
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+87)))
	if cm&4 != 0 {
		goto an
	}
	aW = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < aW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = aW + 1
ax:
	aX = 20216096
	cn = m.G0
	d = cn - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 8
	co = Fn9156(m, d+16, d+44)
	a = m.M
	if co != 0 {
		goto ay
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cp
	de = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = de
	H = Fn12722(m, 12)
	a = m.M
	if H == 0 {
		goto az
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cq
	df = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(H))) = df
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
	a0 = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, _consts[106])) = a1
	if a1 != 0 {
		goto w
	}
	Fn2144(m, aX)
	a = m.M
w:
	m.G0 = d + 64
	goto I
az:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn8600(m, 20089860, 55, d+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	goto v
aw:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(J))) = 19765396
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a2)
	goto aA
aB:
	Fn8570(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	X = 0
	a3 = Fn861(m, v, f, X)
	a = m.M
	if a3 == X {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a3
	a4 = X
aD:
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto j
	}
	Fn2144(m, v)
	a = m.M
	goto j
ap:
	Fn8566(m, j+16)
	a = m.M
	goto as
aC:
	N = Fn4125(m)
	a = m.M
	if N == 0 {
		goto aE
	}
	cA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cB = *(*int32)(unsafe.Add(a, _consts[86]))
	if cB == 2 {
		goto aF
	}
	Fn8564(m, j+95)
	a = m.M
aF:
	cC = *(*int32)(unsafe.Add(a, _consts[87]))
	if cA == cC {
		goto aB
	}
	Fn8565(m, j+56, N)
	a = m.M
aG:
	O = j + 56
	dk = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dn
	a4 = 1
	goto aD
aE:
	Fn8566(m, j+56)
	a = m.M
	goto aG
H:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba
	if ba != 0 {
		goto e
	}
	Fn2144(m, Y)
	a = m.M
	goto e
al:
	bh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = bi
	if bi != 0 {
		goto b
	}
	goto f
C:
	bl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = bm
	if bm != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn10386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bM, bN, b, bO, bP, ak, bQ, bR, p, al, am, bS, bT, bU, bV, an int32
	var bW, s, ao, e, bX, bY, ap, G, bZ, b0, b1, b2, t, aq, ar, b3 int32
	var b4, b5, b6, H, as, b7, at, f, b8, u, I, au, av, aw, b9, ca int32
	var cb, ax, ay, J, az, aA, o, aB, c, cc, cd, aC, aD, K, aE, aF int32
	var aG, aH, h, aI, aJ, aK, aL, aM, L, aN, v, ce, i, aO, N, cf int32
	var aP, ab, aQ, aR, ac, aS, j, aT, k, cg, d, O, P, ch, ci, cj int32
	var B, ad, ck, cl, Q, cm, aU, aV, ae, cn, co, aW, aX, aY, aZ, cp int32
	var a0, a1, a2, a3, a4, a5, a6, cq, C, cr, cs, a7, a8, q, a9, ct int32
	var ba, af, cu, bb, bc, bd, cv, cw, be, R, cx, cy, cz, cA, w, bf int32
	var bg, cB, cC, cD, cE, S, bh, cF, bi, g, cG, cH, x, ag, bj, cI int32
	var cJ, cK, bk, bl, y, bm, cL, z, D, A, T, cM, cN, cO, bn, bo int32
	var cP, U, bp, bq, cQ, cR, cS, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, n, bA, db, dc, dd, de, df, E, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, l, du, bB, r, dv, dw, dx, dy int64
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, ah, F, V, W int64
	var ai, aj, bC, bD, bE, bF, dL, bG, bH, bI, bJ, bK, bL, X, Y, Z int64
	var aa int64
	_, _ = bM, cS
	bM = 0
	bN = m.G0
	b = bN - 208
	m.G0 = b
	cT = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = cT
	bO = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 207
	if bO == 2 {
		an = 20507140
		goto C
	}
	bP = 20507136
	ak = b + 160
	bQ = 0
	bR = m.G0
	p = bR - 32
	m.G0 = p
	al = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bQ
	am = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = al
	bS = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bS
	cU = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cU
	bT = *(*int32)(unsafe.Add(a, _consts[111]))
	if bT != 2 {
		goto D
	}
	Fn4273(m, am)
	a = m.M
	bU = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = al
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bV == bU {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = p + 32
	an = 20507140
C:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ao + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bW
	e = Fn873(m, s, b+160, -2147483647, 0)
	a = m.M
	if e != 0 {
		goto j
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = bY + 88
	G = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bX
	if G == 0 {
		goto F
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b0 = *(*int32)(unsafe.Add(a, _consts[86]))
	if b0 == 2 {
		goto G
	}
	b1 = 0
	b2 = m.G0
	t = b2 - 16
	m.G0 = t
	aq = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = b1
	ar = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b + 207
	b3 = *(*int32)(unsafe.Add(a, _consts[86]))
	if b3 != 2 {
		goto H
	}
	Fn4273(m, ar)
	a = m.M
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = aq
	b5 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if b5 == b4 {
		goto k
	}
	Fn8563(m)
	a = m.M
k:
	m.G0 = t + 16
G:
	b6 = *(*int32)(unsafe.Add(a, _consts[87]))
	if bZ == b6 {
		goto I
	}
	H = b + 168
	as = 0
	b7 = m.G0
	at = 48
	f = b7 - at
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = G
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(as)
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(b8)
	Fn11411(m, f+36, f+47)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = cY
	m.G0 = f + at
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c2
j:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto l
	}
	Fn2144(m, s)
	a = m.M
l:
	if e != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = da
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b9
a:
	m.G0 = b + 208
	return
D:
	Fn8670(m, bP, p+8)
	a = m.M
	goto i
I:
	Fn8570(m, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	u = b + 128
	I = Fn12722(m, 8)
	a = m.M
	if I != 0 {
		goto K
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn11406(m, t+4)
	a = m.M
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(I))) = 19765396
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(au)
	goto j
J:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+87)))
	if cb&4 != 0 {
		goto L
	}
	ax = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = ax + 1
M:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
N:
	J = Fn12723(m, 8)
	a = m.M
	if J == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(az)
e:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ab = b + 24
	dd = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = df
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
m:
	Fn2144(m, c)
	a = m.M
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto n
	}
	Fn2144(m, h)
	a = m.M
n:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto a
	}
	goto m
P:
	bJ = r + n
	if n == l {
		goto Q
	}
	bK = bJ
R:
	bL = 0
	X = bL
	Y = bL
	Z = bJ
	aa = bK
	goto f
b:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto o
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto o
	}
	Fn2144(m, h)
	a = m.M
o:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu == 0 {
		goto m
	}
	goto a
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto p
	}
	Fn2144(m, c)
	a = m.M
p:
	cq = m.G0
	C = cq - 16
	m.G0 = C
	if h != 0 {
		goto S
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	r = -1
q:
	m.G0 = C + 16
	if r != -1 {
		goto T
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[0]))
	be = cw + 88
	R = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cv
	if R == 0 {
		goto r
	}
	cx = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cy = *(*int32)(unsafe.Add(a, _consts[86]))
	if cy == 2 {
		goto U
	}
	cz = 0
	cA = m.G0
	w = cA - 16
	m.G0 = w
	bf = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = cz
	bg = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b + 207
	cB = *(*int32)(unsafe.Add(a, _consts[86]))
	if cB != 2 {
		goto V
	}
	Fn4273(m, bg)
	a = m.M
	cC = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = bf
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if cD == cC {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = w + 16
U:
	cE = *(*int32)(unsafe.Add(a, _consts[87]))
	if cx != cE {
		goto W
	}
	Fn8570(m, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ac = L<<2 + c + 12
	aS = L
	E = 0
Z:
	j = *(*int32)(unsafe.Add(a, uint32(ac)))
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aT + 1
aa:
	k = b + 48
	cg = m.G0
	d = cg - 96
	m.G0 = d
	O = Fn1654(m, j)
	a = m.M
	if O != -1 {
		goto ab
	}
	P = Fn4125(m)
	a = m.M
	if P != 0 {
		goto ac
	}
	ad = 19642038
t:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = d + 64
	ck = Fn8815(m, d+76, ad, 38)
	a = m.M
	if ck != 0 {
		goto ad
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cl
	dk = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dk
	Q = Fn12722(m, 12)
	a = m.M
	if Q == 0 {
		goto ae
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cm
	dl = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(Q))) = dl
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = Q
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(aU)
	ae = aV
u:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ae)
	m.G0 = d + 96
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if cn == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dt
	co = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = co
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto v
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto v
	}
	Fn2144(m, j)
	a = m.M
v:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
L:
	aA = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aA != 3 {
		goto ag
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aB + 1
ah:
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+87)))
	if cd&4 != 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < aC {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = aC + 1
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
ak:
	K = Fn12723(m, 8)
	a = m.M
	if K == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
	goto e
ag:
	bz = 16
	v = b + bz
	ce = m.G0
	i = ce - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aA
	bA = base.I64_extend_i32_u(int32(4630)) << 32
	aO = 12
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bA | base.I64_extend_i32_u(i+aO)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bA | base.I64_extend_i32_u(i+8)
	Fn8591(m, i+36, 16778685, i+bz)
	a = m.M
	N = Fn12722(m, aO)
	a = m.M
	if N != 0 {
		goto al
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
am:
	h = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto w
	}
	Fn2144(m, o)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto x
	}
	Fn2144(m, e)
	a = m.M
x:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ao:
	n = base.I64_extend_i32_u(L)
	if L != 0 {
		goto Y
	}
	l = 0
	goto c
al:
	cf = *(*int32)(unsafe.Add(a, uint32(i)+44))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cf
	db = *(*int64)(unsafe.Add(a, uint32(i)+36))
	*(*int64)(unsafe.Add(a, uint32(N))) = db
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+28)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 19765564
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aP)
	m.G0 = i + 48
	goto e
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		l = E
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		l = E
		goto c
	}
	Fn2144(m, j)
	a = m.M
	l = E
	goto c
aq:
	l = n
	goto c
ae:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn8600(m, 20089860, 55, d+95, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(O)
	ae = 0
	goto u
as:
	Fn8570(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if 0 <= O {
		goto at
	}
	ad = 19642038
	goto t
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ci = *(*int32)(unsafe.Add(a, _consts[86]))
	if ci == 2 {
		goto au
	}
	Fn8564(m, d+95)
	a = m.M
au:
	cj = *(*int32)(unsafe.Add(a, _consts[87]))
	if ch == cj {
		goto as
	}
	B = d + 32
	Fn8565(m, B, P)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = dj
	ae = 1
	goto u
at:
	if uint32(O) <= 255 {
		goto ar
	}
	ad = 19642000
	goto t
af:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if cp != 0 {
		goto ap
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto y
	}
	Fn2144(m, j)
	a = m.M
y:
	a2 = aS + -1
	if a2 != 0 {
		ac = ac + -4
		aS = a2
		E = E + 1
		goto Z
	}
	goto aq
av:
	bF = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	bG = 0 - dL
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	cS = base.B2i32(n == l)
	if n == l {
		goto aw
	}
	bH = bF
ax:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bH
	if n == l {
		goto ay
	}
	bI = bG
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bI
	goto b
r:
	ah = 0
	F = ah - r
	if uint64(F) < uint64(n) {
		goto aA
	}
	V = F
aB:
	if n == l {
		X = ah
		Y = F
		Z = V
		aa = 1
		goto f
	}
	W = n - l
	ai = r + l
	if -1 < ai {
		goto aC
	}
	aj = 0 - ai
	if uint64(aj) < uint64(W) {
		goto aD
	}
	bC = aj
aE:
	X = aj
	Y = F
	Z = V
	aa = bC
	goto f
T:
	if -1 < r {
		goto P
	}
	goto r
S:
	cr = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+84)))
	a7 = cs & 16777216
	if a7 != 0 {
		q = h
		goto z
	}
	a8 = Fn507(m, h)
	a = m.M
	if a8 != 0 {
		q = a8
		goto z
	}
	r = -1
	goto q
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if 15 < uint32(a9) {
		goto aF
	}
	ct = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_s(ct * (1 - a9&3))
	bb = 0
aG:
	if a7 != 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
g:
	du = *(*int64)(unsafe.Add(a, uint32(C)+8))
	if bb != 0 {
		goto aH
	}
	bB = du
aI:
	r = bB
	goto q
aF:
	ba = 8
	af = 1
	cu = Fn1664(m, q, C+ba, ba, af, af, af)
	a = m.M
	bb = int32(uint32(cu) >> 31)
	goto aG
aH:
	bB = -1
	goto aI
V:
	Fn11406(m, w+4)
	a = m.M
	goto s
W:
	S = b + 168
	bh = 0
	cF = m.G0
	bi = 48
	g = cF - bi
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bh)
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(cG)
	Fn11411(m, g+36, g+47)
	a = m.M
	dv = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(S))) = dy
	m.G0 = g + bi
	cH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cH == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ag == 0 {
		goto aJ
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if bj == 0 {
		goto aK
	}
	m.T0[bj].(func(*base.Module, int32))(m, ag)
	a = m.M
aK:
	cI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cI != 0 {
		Fn12726(m, ag)
		a = m.M
	}
d:
	y = b + 88
	bm = 0
	cL = m.G0
	z = cL - 48
	m.G0 = z
	D = Fn1648(m, bm)
	a = m.M
	if D == bm {
		goto aL
	}
	A = Fn2159(m, h, D, 0)
	a = m.M
	if A != 0 {
		goto A
	}
	T = Fn4125(m)
	a = m.M
	if T == 0 {
		goto aM
	}
	cM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cN = *(*int32)(unsafe.Add(a, _consts[86]))
	if cN == 2 {
		goto aN
	}
	Fn8564(m, z+47)
	a = m.M
aN:
	cO = *(*int32)(unsafe.Add(a, _consts[87]))
	if cM == cO {
		goto aO
	}
	Fn8565(m, z+8, T)
	a = m.M
A:
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto B
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto B
	}
	Fn2144(m, D)
	a = m.M
B:
	if A != 0 {
		goto aP
	}
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cP)
	U = z + 8
	dz = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = dC
h:
	m.G0 = z + 48
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if cQ == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dK
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cR
	goto b
aJ:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[74]))
	if !(cJ < cK) {
		Fn8601(m, x)
		a = m.M
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bl
	if bl != 0 {
		goto d
	}
	Fn2144(m, x)
	a = m.M
	goto d
aO:
	Fn8570(m, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn8566(m, z+8)
	a = m.M
	goto A
aL:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn8981(m, y, A)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		goto h
	}
	Fn2144(m, A)
	a = m.M
	goto h
aA:
	V = n
	goto aB
aC:
	bD = W + ai
	if uint64(bD) < uint64(W) {
		goto aQ
	}
	bE = bD
aR:
	X = ah
	Y = F
	Z = V
	aa = bE
	goto f
aD:
	bC = W
	goto aE
aQ:
	bE = -1
	goto aR
aw:
	bH = 1
	goto ax
ay:
	bI = 0
	goto az
Q:
	bK = 1
	goto R
}
func Fn10576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bu, b, bv, bw, Z, aa, x, ab, ac, e, ad, f, ae, bx, by, bz int32
	var af, bA, bB, n, ag, ah, bC, bD, bE, bF, ai, bG, aj, bH, bI, ak int32
	var y, bJ, bK, bL, bM, o, al, am, bN, bO, bP, bQ, z, an, bR, ao int32
	var g, bS, p, bT, h, ap, A, bU, aq, bV, B, bW, q, C, ar, as int32
	var at, bX, au, av, bY, bZ, aw, ax, b0, c, b1, b2, D, b3, ay, az int32
	var aA, aB, aC, aD, aE, E, b4, aF, aG, S, b5, b6, r, aH, s, aI int32
	var w, b7, t, b8, F, b9, ca, cb, G, aJ, aK, aL, aM, cc, cd, T int32
	var aN, aO, aP, aQ, U, aR, aS, ce, aT, cf, cg, ch, k, ci, cj, l int32
	var ck, aU, V, aV, cl, cm, aW, aX, cn, d, co, cp, H, cq, aY, aZ int32
	var a0, a1, cr, W, I, cs, ct, cu, cv, u, J, a2, i, cw, j, v int32
	var K, cx, cy, cz, L, X, a3, N, cA, cB, cC, O, a4, a5, a6, cD int32
	var P, a7, a8, Q, R, Y, a9, ba, bb, bc, bd, be, bf, bg, cE, cF int32
	var bh, bi, bj, bk, cG, cH, bl, bm int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, bn, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, bo, bp, bq int64
	var br, bs, da, db, dc, dd, de, df, bt, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE int64
	_ = bx
	bu = m.G0
	b = bu - 256
	m.G0 = b
	bv = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+87)))
	if bw&4 != 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = Z + 1
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aa + 1
z:
	x = Fn12723(m, 8)
	a = m.M
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(x))) = l4
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(ab)
B:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	B = b + 76
	cT = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cV
	bW = *(*int32)(unsafe.Add(a, uint32(B)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bW
a:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[74]))
	if cG < cH {
		goto C
	}
	Fn8601(m, l4)
	a = m.M
b:
	m.G0 = b + 256
	return
f:
	Fn2144(m, l4)
	a = m.M
	goto b
c:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
k:
	Fn2144(m, f)
	a = m.M
	goto c
d:
	if l1 == 0 {
		goto e
	}
	if f != 20198636 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aU {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	V = 0
	aV = Fn873(m, l1, b+208, -2147483647, V)
	a = m.M
	if aV == V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	P = V
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a7 {
		Q = P
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a8
	if a8 != 0 {
		Q = P
		goto g
	}
	Fn2144(m, l1)
	a = m.M
	Q = P
g:
	if Q == 0 {
		goto H
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dz
	Fn10570(m, b+104, b+208, l5)
	a = m.M
	dA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dA
	R = b + 112
	dB = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dE
I:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if l2&1 == 0 {
		goto a
	}
	goto c
J:
	cj = m.G0
	l = cj - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19590479
	ck = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(ck)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn11145(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+87)))
	if bZ&32 != 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, _consts[107]))
	if 1073741823 < aw {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = aw + 1
N:
	ax = 20190240
	b0 = m.G0
	c = b0 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 8
	b1 = Fn9156(m, c+16, c+44)
	a = m.M
	if b1 != 0 {
		goto O
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b2
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c4
	D = Fn12722(m, 12)
	a = m.M
	if D == 0 {
		goto P
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b3
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = c5
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	aA = *(*int32)(unsafe.Add(a, _consts[107]))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, _consts[107])) = aB
	if aB != 0 {
		goto m
	}
	Fn2144(m, ax)
	a = m.M
m:
	m.G0 = c + 64
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD == 0 {
		goto k
	}
	goto c
h:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	if aj != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c3
	bX = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bX
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
Q:
	q = b + 144
	C = Fn12722(m, 8)
	a = m.M
	if C != 0 {
		goto R
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if ac != 2 {
		goto S
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
T:
	f = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if l2&1 != 0 {
		goto L
	}
	bx = 0
	cI = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cI
	by = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 255
	if by == 2 {
		ai = 20505780
		goto V
	}
	bz = 20505776
	af = b + 208
	bA = 0
	bB = m.G0
	n = bB - 32
	m.G0 = n
	ag = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bA
	ah = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ag
	bC = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bC
	cJ = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cJ
	bD = *(*int32)(unsafe.Add(a, _consts[109]))
	if bD != 2 {
		goto W
	}
	Fn4273(m, ah)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = ag
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bF == bE {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = n + 32
	ai = 20505780
V:
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = Fn2180(m, l3, bG, e, 0)
	a = m.M
	if aj != -1 {
		goto h
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = bI + 88
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bH
	if y == 0 {
		goto Q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bK = *(*int32)(unsafe.Add(a, _consts[86]))
	if bK == 2 {
		goto X
	}
	bL = 0
	bM = m.G0
	o = bM - 16
	m.G0 = o
	al = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bL
	am = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 255
	bN = *(*int32)(unsafe.Add(a, _consts[86]))
	if bN != 2 {
		goto Y
	}
	Fn4273(m, am)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = al
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bP == bO {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = o + 16
X:
	bQ = *(*int32)(unsafe.Add(a, _consts[87]))
	if bJ == bQ {
		goto K
	}
	z = b + 216
	an = 0
	bR = m.G0
	ao = 48
	g = bR - ao
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(an)
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(bS)
	Fn11411(m, g+36, g+47)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = cN
	m.G0 = g + ao
	cO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
	goto h
S:
	p = b + 72
	bT = m.G0
	h = bT - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
	bn = base.I64_extend_i32_u(int32(4630)) << 32
	ap = 12
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bn | base.I64_extend_i32_u(h+ap)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bn | base.I64_extend_i32_u(h+8)
	Fn8591(m, h+36, 16778685, h+16)
	a = m.M
	A = Fn12722(m, ap)
	a = m.M
	if A != 0 {
		goto Z
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8670(m, bz, n+8)
	a = m.M
	goto o
Y:
	Fn11406(m, o+4)
	a = m.M
	goto p
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bU
	cS = *(*int64)(unsafe.Add(a, uint32(h)+36))
	*(*int64)(unsafe.Add(a, uint32(A))) = cS
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765564
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aq)
	m.G0 = h + 48
	goto B
R:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(C))) = 19765396
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ar)
	goto h
M:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
aa:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E != b4 {
		goto q
	}
	aF = E
	aG = e
ab:
	if aF == -1 {
		goto J
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = S
	b5 = Fn1785(m, aG, b+12, b+176, b+208, S)
	a = m.M
	if b5 == 0 {
		goto ac
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b6 + -1
	r = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
ad:
	s = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
ae:
	w = b + 208
	b7 = m.G0
	t = b7 - 48
	m.G0 = t
	b8 = Fn2181(m, l3, r, s)
	a = m.M
	if b8 != -1 {
		bo = 0
		goto af
	}
	F = Fn4125(m)
	a = m.M
	if F == 0 {
		goto ag
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ca = *(*int32)(unsafe.Add(a, _consts[86]))
	if ca == 2 {
		goto ah
	}
	Fn8564(m, t+47)
	a = m.M
ah:
	cb = *(*int32)(unsafe.Add(a, _consts[87]))
	if b9 == cb {
		goto ai
	}
	Fn8565(m, t+8, F)
	a = m.M
aj:
	G = t + 8
	c6 = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = c9
	bo = 1
af:
	*(*int64)(unsafe.Add(a, uint32(w))) = bo
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto r
	}
	Fn2144(m, s)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto s
	}
	Fn2144(m, r)
	a = m.M
s:
	m.G0 = t + 48
	cc = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cc == 0 {
		goto ak
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = bs
	da = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = br
	db = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bq
	dc = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bp
	dd = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dd
	cd = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cd
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	if aO != 0 {
		goto t
	}
	Fn2144(m, T)
	a = m.M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto c
	}
	goto k
P:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8600(m, 20089860, 55, c+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ch = m.G0
	k = ch - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19590536
	ci = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(ci)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if ce != cf {
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aF = cg
	aG = aT
	goto ab
ac:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aS
	if aS != 0 {
		goto d
	}
	Fn2144(m, U)
	a = m.M
	goto d
ai:
	Fn8570(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8566(m, t+8)
	a = m.M
	goto aj
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto u
	}
	Fn2144(m, f)
	a = m.M
u:
	if l2&1 == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[74]))
	if cE < cF {
		goto al
	}
	Fn8601(m, l4)
	a = m.M
	goto b
v:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dv
	P = 1
	goto G
am:
	do = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dr
	goto v
an:
	i = b + 24
	cw = m.G0
	j = cw - 96
	m.G0 = j
	v = Fn2167(m, l3, l1)
	a = m.M
	if v != 0 {
		goto ao
	}
	K = Fn4125(m)
	a = m.M
	if K == 0 {
		goto ap
	}
	cx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cy = *(*int32)(unsafe.Add(a, _consts[86]))
	if cy == 2 {
		goto aq
	}
	Fn8564(m, j+95)
	a = m.M
aq:
	cz = *(*int32)(unsafe.Add(a, _consts[87]))
	if cx == cz {
		goto ar
	}
	Fn8565(m, j+16, K)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	L = j + 16
	dg = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dj
j:
	m.G0 = j + 96
	cD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = cD
	goto g
F:
	cr = m.G0
	W = cr - 16
	m.G0 = W
	I = Fn4125(m)
	a = m.M
	if I == 0 {
		bt = 0
		goto at
	}
	cs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ct = *(*int32)(unsafe.Add(a, _consts[86]))
	if ct == 2 {
		goto au
	}
	Fn8564(m, W+15)
	a = m.M
au:
	cu = *(*int32)(unsafe.Add(a, _consts[87]))
	if cs == cu {
		goto av
	}
	Fn8565(m, b+216, I)
	a = m.M
	bt = 1
at:
	*(*int64)(unsafe.Add(a, uint32(b+208))) = bt
	m.G0 = W + 16
	cv = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cv != 0 {
		goto am
	}
	u = b + 176
	J = Fn12722(m, 8)
	a = m.M
	if J != 0 {
		goto aw
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+87)))
	if cm&4 != 0 {
		goto an
	}
	aW = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < aW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = aW + 1
ax:
	aX = 20216096
	cn = m.G0
	d = cn - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 8
	co = Fn9156(m, d+16, d+44)
	a = m.M
	if co != 0 {
		goto ay
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cp
	de = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = de
	H = Fn12722(m, 12)
	a = m.M
	if H == 0 {
		goto az
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cq
	df = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(H))) = df
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
	a0 = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, _consts[106])) = a1
	if a1 != 0 {
		goto w
	}
	Fn2144(m, aX)
	a = m.M
w:
	m.G0 = d + 64
	goto I
az:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn8600(m, 20089860, 55, d+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	goto v
aw:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(J))) = 19765396
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a2)
	goto aA
aB:
	Fn8570(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	X = 0
	a3 = Fn861(m, v, f, X)
	a = m.M
	if a3 == X {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a3
	a4 = X
aD:
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto j
	}
	Fn2144(m, v)
	a = m.M
	goto j
ap:
	Fn8566(m, j+16)
	a = m.M
	goto as
aC:
	N = Fn4125(m)
	a = m.M
	if N == 0 {
		goto aE
	}
	cA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cB = *(*int32)(unsafe.Add(a, _consts[86]))
	if cB == 2 {
		goto aF
	}
	Fn8564(m, j+95)
	a = m.M
aF:
	cC = *(*int32)(unsafe.Add(a, _consts[87]))
	if cA == cC {
		goto aB
	}
	Fn8565(m, j+56, N)
	a = m.M
aG:
	O = j + 56
	dk = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dn
	a4 = 1
	goto aD
aE:
	Fn8566(m, j+56)
	a = m.M
	goto aG
H:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba
	if ba != 0 {
		goto e
	}
	Fn2144(m, Y)
	a = m.M
	goto e
al:
	bh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = bi
	if bi != 0 {
		goto b
	}
	goto f
C:
	bl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = bm
	if bm != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn10722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bu, b, bv, bw, Z, aa, x, ab, ac, e, ad, f, ae, bx, by, bz int32
	var af, bA, bB, n, ag, ah, bC, bD, bE, bF, ai, bG, aj, bH, bI, ak int32
	var y, bJ, bK, bL, bM, o, al, am, bN, bO, bP, bQ, z, an, bR, ao int32
	var g, bS, p, bT, h, ap, A, bU, aq, bV, B, bW, q, C, ar, as int32
	var at, bX, au, av, bY, bZ, aw, ax, b0, c, b1, b2, D, b3, ay, az int32
	var aA, aB, aC, aD, aE, E, b4, aF, aG, S, b5, b6, r, aH, s, aI int32
	var w, b7, t, b8, F, b9, ca, cb, G, aJ, aK, aL, aM, cc, cd, T int32
	var aN, aO, aP, aQ, U, aR, aS, ce, aT, cf, cg, ch, k, ci, cj, l int32
	var ck, aU, V, aV, cl, cm, aW, aX, cn, d, co, cp, H, cq, aY, aZ int32
	var a0, a1, cr, W, I, cs, ct, cu, cv, u, J, a2, i, cw, j, v int32
	var K, cx, cy, cz, L, X, a3, N, cA, cB, cC, O, a4, a5, a6, cD int32
	var P, a7, a8, Q, R, Y, a9, ba, bb, bc, bd, be, bf, bg, cE, cF int32
	var bh, bi, bj, bk, cG, cH, bl, bm int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, bn, cS, cT, cU, cV, cW int64
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, bo, bp, bq int64
	var br, bs, da, db, dc, dd, de, df, bt, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int64
	var dD, dE int64
	_ = bx
	bu = m.G0
	b = bu - 256
	m.G0 = b
	bv = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+87)))
	if bw&4 != 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = Z + 1
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aa + 1
z:
	x = Fn12723(m, 8)
	a = m.M
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(x))) = l4
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(ab)
B:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	B = b + 76
	cT = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cV
	bW = *(*int32)(unsafe.Add(a, uint32(B)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bW
a:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[74]))
	if cG < cH {
		goto C
	}
	Fn8601(m, l4)
	a = m.M
b:
	m.G0 = b + 256
	return
f:
	Fn2144(m, l4)
	a = m.M
	goto b
c:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
k:
	Fn2144(m, f)
	a = m.M
	goto c
d:
	if l1 == 0 {
		goto e
	}
	if f != 20198636 {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aU {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l3
	V = 0
	aV = Fn873(m, l1, b+208, -2147483647, V)
	a = m.M
	if aV == V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	P = V
G:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a7 {
		Q = P
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a8
	if a8 != 0 {
		Q = P
		goto g
	}
	Fn2144(m, l1)
	a = m.M
	Q = P
g:
	if Q == 0 {
		goto H
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dz
	Fn10727(m, b+104, b+208, l5, l6)
	a = m.M
	dA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dA
	R = b + 112
	dB = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dE
I:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if l2&1 == 0 {
		goto a
	}
	goto c
J:
	cj = m.G0
	l = cj - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19590479
	ck = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(ck)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19590520
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn11145(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+87)))
	if bZ&32 != 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, _consts[107]))
	if 1073741823 < aw {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = aw + 1
N:
	ax = 20190240
	b0 = m.G0
	c = b0 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 8
	b1 = Fn9156(m, c+16, c+44)
	a = m.M
	if b1 != 0 {
		goto O
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b2
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c4
	D = Fn12722(m, 12)
	a = m.M
	if D == 0 {
		goto P
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b3
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(D))) = c5
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	aA = *(*int32)(unsafe.Add(a, _consts[107]))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, _consts[107])) = aB
	if aB != 0 {
		goto m
	}
	Fn2144(m, ax)
	a = m.M
m:
	m.G0 = c + 64
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD == 0 {
		goto k
	}
	goto c
h:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	if aj != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c3
	bX = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bX
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
Q:
	q = b + 144
	C = Fn12722(m, 8)
	a = m.M
	if C != 0 {
		goto R
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ac = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if ac != 2 {
		goto S
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ad + 1
T:
	f = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if l2&1 != 0 {
		goto L
	}
	bx = 0
	cI = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cI
	by = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 255
	if by == 2 {
		ai = 20505780
		goto V
	}
	bz = 20505776
	af = b + 208
	bA = 0
	bB = m.G0
	n = bB - 32
	m.G0 = n
	ag = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bA
	ah = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ag
	bC = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bC
	cJ = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cJ
	bD = *(*int32)(unsafe.Add(a, _consts[109]))
	if bD != 2 {
		goto W
	}
	Fn4273(m, ah)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = ag
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bF == bE {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = n + 32
	ai = 20505780
V:
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = Fn2180(m, l3, bG, e, 0)
	a = m.M
	if aj != -1 {
		goto h
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = bI + 88
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bH
	if y == 0 {
		goto Q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bK = *(*int32)(unsafe.Add(a, _consts[86]))
	if bK == 2 {
		goto X
	}
	bL = 0
	bM = m.G0
	o = bM - 16
	m.G0 = o
	al = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = bL
	am = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 255
	bN = *(*int32)(unsafe.Add(a, _consts[86]))
	if bN != 2 {
		goto Y
	}
	Fn4273(m, am)
	a = m.M
	bO = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = al
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if bP == bO {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	m.G0 = o + 16
X:
	bQ = *(*int32)(unsafe.Add(a, _consts[87]))
	if bJ == bQ {
		goto K
	}
	z = b + 216
	an = 0
	bR = m.G0
	ao = 48
	g = bR - ao
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(an)
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(bS)
	Fn11411(m, g+36, g+47)
	a = m.M
	cK = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = cN
	m.G0 = g + ao
	cO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
	goto h
S:
	p = b + 72
	bT = m.G0
	h = bT - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
	bn = base.I64_extend_i32_u(int32(4630)) << 32
	ap = 12
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bn | base.I64_extend_i32_u(h+ap)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bn | base.I64_extend_i32_u(h+8)
	Fn8591(m, h+36, 16778685, h+16)
	a = m.M
	A = Fn12722(m, ap)
	a = m.M
	if A != 0 {
		goto Z
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8670(m, bz, n+8)
	a = m.M
	goto o
Y:
	Fn11406(m, o+4)
	a = m.M
	goto p
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bU
	cS = *(*int64)(unsafe.Add(a, uint32(h)+36))
	*(*int64)(unsafe.Add(a, uint32(A))) = cS
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+28)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19765564
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aq)
	m.G0 = h + 48
	goto B
R:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(C))) = 19765396
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+28)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ar)
	goto h
M:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
aa:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E != b4 {
		goto q
	}
	aF = E
	aG = e
ab:
	if aF == -1 {
		goto J
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = S
	b5 = Fn1785(m, aG, b+12, b+176, b+208, S)
	a = m.M
	if b5 == 0 {
		goto ac
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b6 + -1
	r = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
ad:
	s = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
ae:
	w = b + 208
	b7 = m.G0
	t = b7 - 48
	m.G0 = t
	b8 = Fn2181(m, l3, r, s)
	a = m.M
	if b8 != -1 {
		bo = 0
		goto af
	}
	F = Fn4125(m)
	a = m.M
	if F == 0 {
		goto ag
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ca = *(*int32)(unsafe.Add(a, _consts[86]))
	if ca == 2 {
		goto ah
	}
	Fn8564(m, t+47)
	a = m.M
ah:
	cb = *(*int32)(unsafe.Add(a, _consts[87]))
	if b9 == cb {
		goto ai
	}
	Fn8565(m, t+8, F)
	a = m.M
aj:
	G = t + 8
	c6 = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = c9
	bo = 1
af:
	*(*int64)(unsafe.Add(a, uint32(w))) = bo
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aK
	if aK != 0 {
		goto r
	}
	Fn2144(m, s)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto s
	}
	Fn2144(m, r)
	a = m.M
s:
	m.G0 = t + 48
	cc = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cc == 0 {
		goto ak
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = bs
	da = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = br
	db = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = bq
	dc = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+236)) = bp
	dd = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dd
	cd = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cd
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aO
	if aO != 0 {
		goto t
	}
	Fn2144(m, T)
	a = m.M
t:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto c
	}
	goto k
P:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8600(m, 20089860, 55, c+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ch = m.G0
	k = ch - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19590536
	ci = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(ci)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19590576
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if ce != cf {
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aF = cg
	aG = aT
	goto ab
ac:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aR {
		goto d
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aS
	if aS != 0 {
		goto d
	}
	Fn2144(m, U)
	a = m.M
	goto d
ai:
	Fn8570(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8566(m, t+8)
	a = m.M
	goto aj
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto u
	}
	Fn2144(m, f)
	a = m.M
u:
	if l2&1 == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[74]))
	if cE < cF {
		goto al
	}
	Fn8601(m, l4)
	a = m.M
	goto b
v:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dv
	P = 1
	goto G
am:
	do = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dr
	goto v
an:
	i = b + 24
	cw = m.G0
	j = cw - 96
	m.G0 = j
	v = Fn2167(m, l3, l1)
	a = m.M
	if v != 0 {
		goto ao
	}
	K = Fn4125(m)
	a = m.M
	if K == 0 {
		goto ap
	}
	cx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cy = *(*int32)(unsafe.Add(a, _consts[86]))
	if cy == 2 {
		goto aq
	}
	Fn8564(m, j+95)
	a = m.M
aq:
	cz = *(*int32)(unsafe.Add(a, _consts[87]))
	if cx == cz {
		goto ar
	}
	Fn8565(m, j+16, K)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	L = j + 16
	dg = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dj
j:
	m.G0 = j + 96
	cD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Q = cD
	goto g
F:
	cr = m.G0
	W = cr - 16
	m.G0 = W
	I = Fn4125(m)
	a = m.M
	if I == 0 {
		bt = 0
		goto at
	}
	cs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ct = *(*int32)(unsafe.Add(a, _consts[86]))
	if ct == 2 {
		goto au
	}
	Fn8564(m, W+15)
	a = m.M
au:
	cu = *(*int32)(unsafe.Add(a, _consts[87]))
	if cs == cu {
		goto av
	}
	Fn8565(m, b+216, I)
	a = m.M
	bt = 1
at:
	*(*int64)(unsafe.Add(a, uint32(b+208))) = bt
	m.G0 = W + 16
	cv = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cv != 0 {
		goto am
	}
	u = b + 176
	J = Fn12722(m, 8)
	a = m.M
	if J != 0 {
		goto aw
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+87)))
	if cm&4 != 0 {
		goto an
	}
	aW = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < aW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = aW + 1
ax:
	aX = 20216096
	cn = m.G0
	d = cn - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 8
	co = Fn9156(m, d+16, d+44)
	a = m.M
	if co != 0 {
		goto ay
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cp
	de = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = de
	H = Fn12722(m, 12)
	a = m.M
	if H == 0 {
		goto az
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cq
	df = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(H))) = df
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aZ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
	a0 = *(*int32)(unsafe.Add(a, _consts[106]))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, _consts[106])) = a1
	if a1 != 0 {
		goto w
	}
	Fn2144(m, aX)
	a = m.M
w:
	m.G0 = d + 64
	goto I
az:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn8600(m, 20089860, 55, d+63, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	goto v
aw:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(J))) = 19765396
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a2)
	goto aA
aB:
	Fn8570(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	X = 0
	a3 = Fn861(m, v, f, X)
	a = m.M
	if a3 == X {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a3
	a4 = X
aD:
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto j
	}
	Fn2144(m, v)
	a = m.M
	goto j
ap:
	Fn8566(m, j+16)
	a = m.M
	goto as
aC:
	N = Fn4125(m)
	a = m.M
	if N == 0 {
		goto aE
	}
	cA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cB = *(*int32)(unsafe.Add(a, _consts[86]))
	if cB == 2 {
		goto aF
	}
	Fn8564(m, j+95)
	a = m.M
aF:
	cC = *(*int32)(unsafe.Add(a, _consts[87]))
	if cA == cC {
		goto aB
	}
	Fn8565(m, j+56, N)
	a = m.M
aG:
	O = j + 56
	dk = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dn
	a4 = 1
	goto aD
aE:
	Fn8566(m, j+56)
	a = m.M
	goto aG
H:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba
	if ba != 0 {
		goto e
	}
	Fn2144(m, Y)
	a = m.M
	goto e
al:
	bh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = bi
	if bi != 0 {
		goto b
	}
	goto f
C:
	bl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = bm
	if bm != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn10937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, a5, b, I, a6, a7, a8, a9, x, J, aj, ba, ak, al, am, an int32
	var ao, ap, bb, K, L, aq, ar, as, bc, bd, be, bf, at, au, bg, av int32
	var aw, bh, bi, bj, bk, bl, N, bm, f, bn, bo, ax, bp, u, bq, ay int32
	var O, br, bs, bt, az, P, bu, bv, aA, bw, bx, by, v, Q, c, bz int32
	var bA, aB, n, bB, bC, aC, R, y, S, T, aD, aE, aF, U, aG, bD int32
	var aH, V, W, bE, bF, aI, o, bG, bH, aJ, X, aK, aL, z, Y, aM int32
	var bI, aN, aO, e, Z, A, w, aa, bJ, B, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, j, bX, C, g, k, p, bY, bZ, b0 int32
	var aP, aQ, D, E, aR, aS, aT, aU, b1, ab, aV, b2, b3, aW, b4, ac int32
	var ad, ae, b5, h, b6, d, b7, b8, b9, q, ca, r, F, G, aX, aY int32
	var aZ, a0, cb, af, a1, cc, cd, ce, cf, s, i, l, cg, ch, a2, H int32
	var a3, a4, ci, cj, ck, t, ag, cl, cm int32
	var cn, co, cp, cq, cr, ah, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF int64
	_, _ = ba, cl
	ai = 0
	a5 = m.G0
	b = a5 - 448
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, _consts[74]))
	if I <= -1 {
		goto v
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = I + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if a7 == a6 {
		goto w
	}
	a8 = 0
	a9 = m.G0
	x = a9 - 16
	m.G0 = x
	J = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if J == 1 {
		goto x
	}
	aj = J
y:
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(aj)
	if J != 1 {
		goto d
	}
	ba = 0
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	al = 1
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(x)+15)) = uint8(ak)
	if ak == al {
		goto z
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[113]))
	if an == am {
		goto A
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[114]))
	bb = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, _consts[115])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[113])) = ao
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(ao)
	K = am
B:
	L = *(*int32)(unsafe.Add(a, uint32(ap+K)))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ar
	if ar != 0 {
		goto n
	}
	Fn2144(m, L)
	a = m.M
n:
	as = K + 4
	if an<<2 != as {
		K = as
		goto B
	}
	if bb == 0 {
		goto d
	}
	Fn12725(m, ap)
	a = m.M
d:
	m.G0 = x + 16
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	Fn8609(m, b+224, 19594820, l1, l2, b+16, 2)
	a = m.M
	cn = *(*int64)(unsafe.Add(a, uint32(b)+224))
	if cn != 1 {
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+256))
	be = *(*int32)(unsafe.Add(a, uint32(b)+252))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+248))
	s = bf
	i = bd
	l = be
a:
	if s != 1 {
		goto D
	}
	if l != 0 {
		goto E
	}
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = ch + 88
	H = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = i
	if H == cg {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto e
	}
	Fn2144(m, H)
	a = m.M
e:
	ag = 0
o:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, _consts[74])) = cm + -1
	m.G0 = b + 448
	return ag
b:
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	ay = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+222)) = uint8(ay)
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+214)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+198)) = 33686018
	*(*uint16)(unsafe.Add(a, uint32(b)+196)) = uint16(ay)
	br = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+202)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(b)+360)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 224
	Fn10267(m, b+368, bq+8, b+12, b+184)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bs == -1 {
		goto F
	}
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn9805(m, b, bt+8)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if -1 < P {
		goto G
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bv, 16907809)
	a = m.M
	v = bu
f:
	if v == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = -1
	Q = 0
	Fn10243(m, b+72, v, Q, b+368, b+408, Q, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+212))
	G = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if G == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		goto g
	}
	Fn2144(m, G)
	a = m.M
g:
	if F == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a0
	if a0 != 0 {
		goto h
	}
	Fn2144(m, F)
	a = m.M
h:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if cb == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if af == 0 {
		goto p
	}
	a1 = af << 3
	if a1+af != -17 {
		cc = *(*int32)(unsafe.Add(a, uint32(b)+232))
		Fn12726(m, cc-a1+-8)
		a = m.M
	}
p:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	s = cd
	i = ce
	l = cf
	goto a
q:
	ax = 20504200
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if bp == 3 {
		u = ax
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 20504200
	Fn9434(m, 20504204, b+224)
	a = m.M
	u = ax
	goto b
I:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(bo)
	goto q
J:
	bm = m.G0
	f = bm - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19759420
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bl = m.G0
	N = bl - 16
	m.G0 = N
	if I != -1 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, N+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aj = a8
	goto y
A:
	bc = 0
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(bc)
	goto d
z:
	Fn10203(m, x+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if at == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if au == 0 {
		goto I
	}
	Fn8690(m, b+224, au)
	a = m.M
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if bg != 0 {
		goto L
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(av)
	if av == 0 {
		goto q
	}
	aw = 20504232
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if bh == 3 {
		u = aw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 20504232
	Fn9434(m, 20504236, b+224)
	a = m.M
	u = aw
	goto b
L:
	co = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cr
	Fn8641(m, b+32, 19594788, 19, b+408)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = bk
	i = bi
	l = bj
	goto a
K:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8571(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	ca = m.G0
	r = ca - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(r))) = 19579843
	Fn11408(m, b+416)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(r)
	Fn8594(m, 16963262, r+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	b9 = m.G0
	q = b9 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(q))) = 19579843
	Fn11408(m, b+416)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(q)
	Fn8594(m, 16963262, q+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	c = *(*int32)(unsafe.Add(a, uint32(b)+372))
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if bz == 3 {
		aC = 20514352
		goto R
	}
	bA = m.G0
	aB = 16
	n = bA - aB
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 19605080
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	Fn8573(m, b+408, 20514312, 4602, 19579843, 3, n+4)
	a = m.M
	m.G0 = n + aB
	bB = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if bB != 0 {
		goto Q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aC = bC
R:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aC)))
	if R == y {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(R+172)))
	if S != 0 {
		goto S
	}
	T = R
T:
	if T != y {
		goto U
	}
	W = 1
s:
	if W != 0 {
		goto r
	}
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[116])))
	if bE == 3 {
		aJ = 20514352
		goto V
	}
	bF = m.G0
	aI = 16
	o = bF - aI
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 19605080
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	Fn8573(m, b+408, 20514312, 4602, 19579843, 3, o+4)
	a = m.M
	m.G0 = o + aI
	bG = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if bG != 0 {
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aJ = bH
V:
	X = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aK {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aK + 1
W:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
X:
	z = Fn12723(m, 8)
	a = m.M
	if z == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	bI = *(*int32)(unsafe.Add(a, _consts[74]))
	if Y < bI {
		goto Y
	}
	Fn8601(m, c)
	a = m.M
	goto c
G:
	if az != 0 {
		aA = 0
		bw = Fn3050(m, az, P, 1, aA, aA)
		a = m.M
		v = bw
		goto f
	}
	if P == 0 {
		v = 20275416
		goto f
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, by, 16907861)
	a = m.M
	v = bx
	goto f
r:
	e = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if e != 0 {
		goto Z
	}
	w = 1
	aa = ai
t:
	cs = *(*int64)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ct
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	*(*uint8)(unsafe.Add(a, uint32(b)+424)) = uint8(bJ)
	B = 3
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+38)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	if bW == B {
		goto aa
	}
	g = aa
	k = 0
	p = ai
i:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(bY)
	cu = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cv
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[74]))
	if bZ < b0 {
		goto ab
	}
	Fn8601(m, c)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+212))
	E = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if E == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aS
	if aS != 0 {
		goto k
	}
	Fn2144(m, E)
	a = m.M
k:
	if D == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aU
	if aU != 0 {
		goto l
	}
	Fn2144(m, D)
	a = m.M
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b1 == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if ab == 0 {
		goto u
	}
	aV = ab << 3
	if aV+ab != -17 {
		b2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
		Fn12726(m, b2-aV+-8)
		a = m.M
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	*(*uint16)(unsafe.Add(a, uint32(b)+98)) = uint16(bV)
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(bO)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	cw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cx
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(bK)
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	Fn8599(m, b+224, 20217688, l0)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if b4 == aW {
		goto ac
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if e != 0 {
		Fn12726(m, w)
		a = m.M
	}
	if uint32(k) < 2 {
		s = ae
		i = ac
		l = ad
		goto a
	}
	switch k + -2 {
	default:
	case 1:
		goto ad
	}
	b5 = m.G0
	h = b5 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 20103324
	b6 = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 20103384
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	W = V
	goto s
S:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if aF < 1 {
		V = aE
		goto m
	}
	U = S + 16
	aG = aF
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if bD == y {
		goto af
	}
	aH = aG + -1
	if aH == 0 {
		V = aE
		goto m
	}
	U = U + 4
	aG = aH
	goto ae
ag:
	V = base.B2i32(y == 20217688)
	goto m
U:
	aD = *(*int32)(unsafe.Add(a, uint32(T+128)))
	if aD != 0 {
		T = aD
		goto T
	}
	goto ag
af:
	W = 1
	goto s
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(c+28)))
	A = Fn12723(m, e)
	a = m.M
	if A == 0 {
		goto N
	}
	if e == 0 {
		w = A
		aa = Z
		goto t
	}
	base.MemoryCopy(m, A, Z, e)
	w = A
	aa = Z
	goto t
aa:
	j = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if j == 0 {
		g = 0
		k = B
		p = 1
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c+84)))
	C = Fn12723(m, j)
	a = m.M
	if C == 0 {
		goto M
	}
	if j == 0 {
		g = j
		k = B
		p = C
		goto i
	}
	base.MemoryCopy(m, C, bX, j)
	g = j
	k = B
	p = C
	goto i
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
	goto j
ac:
	d = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	cA = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cF
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = g
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+153))
	*(*int32)(unsafe.Add(a, uint32(d)+93)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = b8
	ag = d
	goto o
ad:
	if g == 0 {
		s = ae
		i = ac
		l = ad
		goto a
	}
	Fn12726(m, p)
	a = m.M
	s = ae
	i = ac
	l = ad
	goto a
D:
	ck = m.G0
	t = ck - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(t))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(t)
	Fn8594(m, 16780778, t+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ci = *(*int32)(unsafe.Add(a, uint32(i+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(i+12)))
	Fn8567(m, l, ci, cj)
	a = m.M
	ag = 0
	goto o
}
func Fn10951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cR, b, a4, ak, H, a5, a6, v, w, c, x, d, cS, y, z, a7 int32
	var al, I, a8, cT, a9, q, J, K, ba, am, an, bb, cU, bc, L, bd int32
	var N, be, bf, bg, A, O, bh, P, bi, bj, ao, bk, bl, B, bm, ap int32
	var bn, C, bo, bp, cV, aq, ar, bq, br, bs, as, bt, cW, at, D, i int32
	var cX, E, cY, au, cZ, Q, av, bu, bv, bw, R, bx, by, bz, bA, bB int32
	var j, bC, bD, bE, bF, bG, bH, bI, bJ, c0, F, bK, c1, bL, c2, bM int32
	var c3, c4, c5, bN, bO, aw, bP, c6, bQ, bR, c7, S, c8, e, c9, h int32
	var da, ax, ay, bS, az, T, aA, aB, U, aC, aD, aE, aF, aG, aH, db int32
	var V, bT, bU, bV, dc, bW, bX, bY, dd, de, W, df, aI, aJ, X, bZ int32
	var dg, k, aK, b0, b1, dh, b2, b3, aL, aM, di, dj, dk, dl, b4, b5 int32
	var aN, r, G, b6, dm, dn, do, f, b7, b8, dp, b9, s, dq, Y, Z int32
	var ca, dr, l, aO, cb, cc, ds, cd, ce, aP, aQ, dt, du, dv, dw, dx int32
	var g, aR, cf, dy, cg, ch, dz, dA, dB, ci, dC, dD, cj, t, dE, ck int32
	var aa, cl, dF, n, aS, cm, cn, dG, co, cp, aT, aU, dH, dI, dJ, dK int32
	var dL, dM, cq, ab, aV, aW, dN, dO, dP, dQ, cr, ac, cs, dR, o, aX int32
	var ct, cu, dS, cv, cw, aY, aZ, dT, dU, dV, dW, dX, dY, cx, ad, a0 int32
	var cy, u, dZ, cz, ae, af, d0, p, a1, cA, cB, d1, cC, cD, a2, a3 int32
	var d2, d3, d4, d5, cE, d6, cF, ag, ah, d7, cG, cH, cI, cJ, d8, cK int32
	var ai, cL, aj, d9 int32
	var cM, cN, cO, ea, eb, cP, cQ, ec int64
	_, _, _ = cY, c8, df
	cR = m.G0
	b = cR - 560
	m.G0 = b
	if l2 <= -1 {
		goto t
	}
	if l2 == 0 {
		ak = 1
		goto u
	}
	a4 = Fn12723(m, l2)
	a = m.M
	if a4 == 0 {
		goto v
	}
	ak = a4
u:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	a5 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(a5)
	a6 = 46
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a6
	v = b + 72
	w = ak
	c = H
w:
	Fn9372(m, b+8, b+28)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == 0 {
		goto x
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < 4 {
		goto h
	}
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	if cS != 757952120 {
		goto h
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	z = x + 4
	a7 = d + -4
	al = y
y:
	if d+al != 4 {
		goto z
	}
	q = y
	J = a7
	K = z
i:
	ba = z + q
	am = z
	an = q
A:
	if an == 0 {
		goto B
	}
	bb = -1
	cU = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	if bb < cU {
		am = am + 1
		an = an + bb
		goto A
	}
a:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if !(uint32(dN) < 60) {
		dO = *(*int32)(unsafe.Add(a, uint32(b)+76))
		Fn12726(m, dO)
		a = m.M
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dP != 0 {
		Fn12726(m, w)
		a = m.M
	}
D:
	m.G0 = b + 560
	return
x:
	if c == 0 {
		goto E
	}
	ag = -1
	ah = w + c
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(ah+ag))))
	if ag < d7 {
		aj = ag
		goto d
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ah+-2))))
	cH = base.I32_extend8_s(cG)
	if cH <= -65 {
		goto F
	}
	ai = cG & 31
G:
	if uint32(ai) < 2 {
		aj = ag
		goto d
	}
	if uint32(ai) < 32 {
		aj = -2
		goto d
	}
	if uint32(ai) < 1024 {
		goto H
	}
	cL = -4
I:
	aj = cL
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj + c
E:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d9
	ec = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ec
	goto D
t:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dZ != u {
		goto j
	}
	cz = 16
	ae = b + cz
	af = 1
	d0 = m.G0
	p = d0 - cz
	m.G0 = p
	a1 = af + u
	if uint32(af) <= uint32(a1) {
		goto J
	}
	cA = 0
	Fn8633(m, cA, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(d) <= uint32(dQ-c) {
		goto K
	}
	cr = 16
	ac = b + cr
	cs = 1
	dR = m.G0
	o = dR - cr
	m.G0 = o
	aX = d + c
	if uint32(d) <= uint32(aX) {
		goto L
	}
	ct = 0
	Fn8633(m, ct, ct)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a9 = d + I + -4
	if a9 == 0 {
		q = y
		J = a7
		K = z
		goto i
	}
	q = a9
	J = I ^ -1
	K = a8 + 1
	goto i
z:
	I = al + -1
	a8 = I + (x + d)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if cT != 45 {
		al = I
		goto y
	}
	goto M
B:
	if J == 0 {
		goto b
	}
	bc = K + J
	L = 72
	bd = K
	N = 0
	be = 128
	bf = q
N:
	bg = N
	A = 36
	O = bd
	bh = 1
O:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32((P+-48)&255) < 10 {
		goto P
	}
	bi = P + -65
	if uint32(bi&255) < 26 {
		ao = bi
		goto k
	}
	bj = P + -97
	if 25 < uint32(bj&255) {
		goto a
	}
	ao = bj
k:
	bk = ao & 255
	cM = base.I64_extend_i32_u(bh)
	cN = base.I64_extend_i32_u(bk) * cM
	if base.I32_wrap_i64(int64(uint64(cN)>>32)) != 0 {
		goto a
	}
	bl = base.I32_wrap_i64(cN)
	B = bl + bg
	if uint32(B) < uint32(bl) {
		goto a
	}
	if uint32(A) < uint32(L+26) {
		goto Q
	}
	bm = 26
R:
	if uint32(L) < uint32(A) {
		goto S
	}
	ap = 1
T:
	if uint32(bk) < uint32(ap) {
		goto U
	}
	cO = cM * base.I64_extend_i32_u(36-ap)
	if base.I32_wrap_i64(int64(uint64(cO)>>32)) != 0 {
		goto a
	}
	bn = O + 1
	if bn == bc {
		goto a
	}
	bg = B
	A = A + 36
	O = bn
	bh = base.I32_wrap_i64(cO)
	goto O
V:
	Fn8594(m, 19762028, 51, 19758128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	de = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = 4294967296
	df = base.B2i32(59 < uint32(W))
	if 59 < uint32(W) {
		goto W
	}
	aI = W
X:
	aJ = aI + q
	if aJ == 0 {
		goto l
	}
	X = b + 548
	bZ = 1
	dg = m.G0
	k = dg - 16
	m.G0 = k
	aK = aJ + 0
	if uint32(aJ) <= uint32(aK) {
		goto Y
	}
	b0 = 0
	Fn8633(m, b0, b0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+544))
	c8 = base.B2i32(59 < uint32(S))
	if 59 < uint32(S) {
		goto aa
	}
	e = S
ab:
	if uint32(e) < 2 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 59 < uint32(S) {
		goto ac
	}
	h = v
ad:
	if uint32(e) < 21 {
		goto ae
	}
	da = m.G0
	ax = da - 4096
	m.G0 = ax
	ay = e - int32(uint32(e)>>1)
	bS = 1000000
	if uint32(e) < uint32(bS) {
		goto af
	}
	az = bS
ag:
	if uint32(az) < uint32(ay) {
		goto ah
	}
	T = az
ai:
	if uint32(T) < 513 {
		goto aj
	}
	if 536870911 < uint32(ay) {
		goto m
	}
	aA = T << 3
	if 2147483645 <= uint32(aA) {
		goto m
	}
	aB = Fn12722(m, aA)
	a = m.M
	if aB == 0 {
		goto ak
	}
	Fn11216(m, h, e, aB, T, base.B2i32(uint32(e) < 65))
	a = m.M
	Fn12725(m, aB)
	a = m.M
al:
	m.G0 = ax + 4096
	goto b
U:
	C = bf + 1
	if C == 0 {
		goto V
	}
	if N != 0 {
		goto am
	}
	bo = 700
an:
	bp = base.I32_div_u_s(B-N, bo)
	cV = base.I32_div_u_s(bp, C)
	aq = cV + bp
	if uint32(aq) < 456 {
		as = aq
		bt = 0
		goto ao
	}
	ar = aq
	bq = 0
ap:
	br = bq + 36
	bs = base.I32_div_u_s(ar, int32(35))
	if 15959 < uint32(ar) {
		ar = bs
		bq = br
		goto ap
	}
	as = bs
	bt = br
ao:
	cW = base.I32_div_u_s(as*36&65532, (as+38)&65535)
	at = base.I32_div_u_s(B, C)
	D = at + be
	if uint32(D) < uint32(at) {
		goto a
	}
	if uint32(D^55296+-1114112) < 4293855232 {
		goto a
	}
	i = B - at*C
	cX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	E = *(*int32)(unsafe.Add(a, uint32(b)+544))
	cY = base.B2i32(59 < uint32(E))
	if 59 < uint32(E) {
		goto aq
	}
	au = E
ar:
	if au == 0 {
		F = E
		goto as
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 59 < uint32(E) {
		goto at
	}
	Q = v
au:
	av = 3
	bu = au << (uint(av) % 32)
	bv = bu + -8
	bw = (int32(uint32(bv)>>(uint(av)%32)) + 1) & av
	if bw == 0 {
		bB = Q
		goto av
	}
	R = Q
	bx = bw << 3
aw:
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(by) < uint32(i) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = by + 1
ax:
	bz = R + 8
	bA = bx + -8
	if bA != 0 {
		R = bz
		bx = bA
		goto aw
	}
	bB = bz
av:
	if uint32(bv) < 24 {
		goto ay
	}
	j = bB
az:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(bC) < uint32(i) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bC + 1
aA:
	bD = j + 8
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if uint32(bE) < uint32(i) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE + 1
aB:
	bF = j + 16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(bG) < uint32(i) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG + 1
aC:
	bH = j + 24
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(bI) < uint32(i) {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI + 1
aD:
	bJ = j + 32
	if bJ != Q+bu {
		j = bJ
		goto az
	}
ay:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+544))
	F = c0
as:
	if uint32(F) < 60 {
		goto aE
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bK != F {
		bL = bK
		goto aF
	}
	Fn10969(m, b+68)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bL = c1
aF:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bM = c2 + bL<<3
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(bM))) = i
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c3 + 1
aG:
	bQ = 1
	bR = O + bQ
	if bR != bc {
		L = bt + cW
		bd = bR
		N = i + bQ
		be = D
		bf = C
		goto N
	}
	goto Z
P:
	ao = P + -22
	goto k
Q:
	bm = 0 - L + A
	goto R
S:
	ap = bm
	goto T
am:
	bo = 2
	goto an
aq:
	au = cX
	goto ar
at:
	Q = cZ
	goto au
aE:
	if F != 59 {
		bN = F
		bO = v
		aw = b + 544
		goto aH
	}
	Fn10969(m, b+68)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bN = c4
	bO = c5
	aw = v
aH:
	bP = bO + bN<<3
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(bP))) = i
	c6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = c6 + 1
	goto aG
aa:
	e = c7
	goto ab
ac:
	h = c9
	goto ad
ae:
	aC = h
	aE = h + 8
	aG = 0
	U = aC
	aD = aE
	aF = aG
aI:
	aH = *(*int32)(unsafe.Add(a, uint32(U)+8))
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(db) <= uint32(aH) {
		goto aJ
	}
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(U)+12)))
	V = aF
aK:
	bT = h + V
	eb = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(bT+8))) = eb
	if V != 0 {
		goto aL
	}
	bW = h
aM:
	*(*int64)(unsafe.Add(a, uint32(bW))) = ea<<32 | base.I64_extend_i32_u(aH)
aJ:
	bX = 8
	bY = aD + bX
	if bY != h+e<<3 {
		aC = aD
		aE = bY
		aG = aF + bX
		U = aC
		aD = aE
		aF = aG
		goto aI
	}
	goto b
ak:
	Fn8633(m, 4, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn11216(m, h, e, ax, 512, base.B2i32(uint32(e) < 65))
	a = m.M
	goto al
af:
	az = e
	goto ag
ah:
	T = ay
	goto ai
aN:
	bW = bV + 8
	goto aM
aL:
	bU = V + -8
	bV = bU + h
	dc = *(*int32)(unsafe.Add(a, uint32(bV)))
	if uint32(aH) < uint32(dc) {
		V = bU
		goto aK
	}
	goto aN
l:
	if 59 < uint32(W) {
		goto aO
	}
	b4 = v
aP:
	b5 = 0
	aN = b5
	r = z
	G = b5
aQ:
	if uint32(aI) <= uint32(G) {
		goto aR
	}
	b6 = b4 + G<<3
	dm = *(*int32)(unsafe.Add(a, uint32(b6)))
	if aN == dm {
		goto aS
	}
	if r != ba {
		goto n
	}
aT:
	goto aT
W:
	aI = dd
	goto X
Y:
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	dh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b2 = 8
	b3 = b1 << 1
	if uint32(aK) < uint32(b3) {
		goto aU
	}
	aL = aK
aV:
	if uint32(aL) < uint32(b2) {
		goto aW
	}
	aM = aL
aX:
	Fn8635(m, k+4, b1, dh, aM, bZ, bZ)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if di != 1 {
		goto aY
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, dj, dk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	aL = b3
	goto aV
aW:
	aM = b2
	goto aX
aY:
	dl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = aM
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = dl
	m.G0 = k + 16
	goto l
aO:
	b4 = de
	goto aP
c:
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = s + Y
	aN = aN + 1
	r = b7
	G = b8
	goto aQ
aZ:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(f)
	goto c
a0:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+552))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+548))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if !(uint32(dC) < 60) {
		dD = *(*int32)(unsafe.Add(a, uint32(b)+76))
		Fn12726(m, dD)
		a = m.M
	}
	if ci == -1 {
		goto C
	}
	cj = base.I32_wrap_i64(cP)
	cQ = int64(uint64(cP) >> 32)
	t = base.I32_wrap_i64(cQ)
	dE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(t) <= uint32(dE-c) {
		goto a1
	}
	ck = 16
	aa = b + ck
	cl = 1
	dF = m.G0
	n = dF - ck
	m.G0 = n
	aS = t + c
	if uint32(t) <= uint32(aS) {
		goto a2
	}
	cm = 0
	Fn8633(m, cm, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dp = base.B2i32(uint32(f) < 128)
	if dp == 0 {
		goto a3
	}
	s = 1
p:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+548))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+556))
	if uint32(s) <= uint32(dq-Y) {
		goto q
	}
	Z = b + 548
	ca = 1
	dr = m.G0
	l = dr - 16
	m.G0 = l
	aO = s + Y
	if uint32(s) <= uint32(aO) {
		goto a4
	}
	cb = 0
	Fn8633(m, cb, cb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	f = do
	b7 = r + 1
	b8 = G
	goto o
aR:
	if r == ba {
		goto a0
	}
	goto n
aS:
	dn = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	f = dn
	b7 = r
	b8 = G + 1
	goto o
a3:
	if !(2048 <= uint32(f)) {
		s = 2
		goto p
	}
	if uint32(f) < 65536 {
		goto a5
	}
	b9 = 4
a6:
	s = b9
	goto p
a5:
	b9 = 3
	goto a6
q:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+552))
	g = dx + Y
	if uint32(f) < 128 {
		goto aZ
	}
	aR = f&63 | -128
	cf = int32(uint32(f) >> 6)
	if 2048 <= uint32(f) {
		goto a7
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aR)
	dy = cf | 192
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dy)
	goto c
a4:
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	ds = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cd = 8
	ce = cc << 1
	if uint32(aO) < uint32(ce) {
		goto a8
	}
	aP = aO
a9:
	if uint32(aP) < uint32(cd) {
		goto ba
	}
	aQ = aP
bb:
	Fn8635(m, l+4, cc, ds, aQ, ca, ca)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dt != 1 {
		goto bc
	}
	du = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, du, dv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	aP = ce
	goto a9
ba:
	aQ = cd
	goto bb
bc:
	dw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aQ
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dw
	m.G0 = l + 16
	goto q
a7:
	cg = int32(uint32(f) >> 12)
	ch = cf&63 | -128
	if !(65535 < uint32(f)) {
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aR)
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ch)
		dz = cg | 224
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dz)
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ch)
	dA = cg&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(dA)
	dB = int32(uint32(f)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dB)
	goto c
f:
	aW = aV + t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aW
	if ci == 0 {
		u = aW
		goto e
	}
	Fn12726(m, cj)
	a = m.M
	u = aW
	goto e
r:
	if t == 0 {
		aV = ab
		goto f
	}
	base.MemoryCopy(m, cq+ab, cj, t)
	aV = ab
	goto f
a1:
	if cQ == 0 {
		aV = c
		goto f
	}
	cq = w
	ab = c
	goto r
bd:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cq = dL
	ab = dM
	goto r
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(aa)))
	dG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	co = 8
	cp = cn << 1
	if uint32(aS) < uint32(cp) {
		goto be
	}
	aT = aS
bf:
	if uint32(aT) < uint32(co) {
		goto bg
	}
	aU = aT
bh:
	Fn8635(m, n+4, cn, dG, aU, cl, cl)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if dH != 1 {
		goto bi
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, dI, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	aT = cp
	goto bf
bg:
	aU = co
	goto bh
bi:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aU
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = dK
	m.G0 = n + 16
	goto bd
g:
	cy = a0 + d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cy
	u = cy
	goto e
s:
	if d == 0 {
		a0 = ad
		goto g
	}
	base.MemoryCopy(m, cx+ad, x, d)
	a0 = ad
	goto g
K:
	if d == 0 {
		a0 = c
		goto g
	}
	cx = w
	ad = c
	goto s
bj:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cx = dX
	ad = dY
	goto s
L:
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	dS = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cv = 8
	cw = cu << 1
	if uint32(aX) < uint32(cw) {
		goto bk
	}
	aY = aX
bl:
	if uint32(aY) < uint32(cv) {
		goto bm
	}
	aZ = aY
bn:
	Fn8635(m, o+4, cu, dS, aZ, cs, cs)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dT != 1 {
		goto bo
	}
	dU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, dU, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	aY = cw
	goto bl
bm:
	aZ = cv
	goto bn
bo:
	dW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = dW
	m.G0 = o + 16
	goto bj
j:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d6 = 46
	*(*uint8)(unsafe.Add(a, uint32(cE+u))) = uint8(d6)
	cF = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cF
	w = cE
	c = cF
	goto w
J:
	cB = *(*int32)(unsafe.Add(a, uint32(ae)))
	d1 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cC = 8
	cD = cB << 1
	if uint32(a1) < uint32(cD) {
		goto bp
	}
	a2 = a1
bq:
	if uint32(a2) < uint32(cC) {
		goto br
	}
	a3 = a2
bs:
	Fn8635(m, p+4, cB, d1, a3, af, af)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if d2 != 1 {
		goto bt
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, d3, d4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	a2 = cD
	goto bq
br:
	a3 = cC
	goto bs
bt:
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(ae))) = a3
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = d5
	m.G0 = p + 16
	goto j
F:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ah+-3))))
	cJ = base.I32_extend8_s(cI)
	if cJ < -64 {
		goto bu
	}
	cK = cI & 15
bv:
	ai = cK<<6 | cH&63
	goto G
bu:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+-4))))
	cK = d8&7<<6 | cJ&63
	goto bv
H:
	cL = -3
	goto I
}
func Fn11229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var da, b, ae, K, af, aY, aZ, a0, a1, a2, a3, db, a4, L, a5, dc int32
	var r, a6, a7, a8, ag, dd, de, a9, df, dg, dh, s, ba, bb, bc, ah int32
	var di, dj, dk, bd, be, ai, dl, aj, bf, N, bg, dm, t, bh, bi, bj int32
	var ak, dn, do, bk, bl, dp, dq, dr, u, bm, bn, bo, al, ds, dt, du int32
	var am, bp, bq, br, dv, O, n, o, P, bs, an, bt, bu, dw, dx, dy int32
	var dz, dA, dB, dC, ao, bv, ap, Q, bw, dD, v, bx, by, bz, aq, dE int32
	var dF, bA, dG, dH, bB, dI, w, bC, bD, bE, ar, dJ, dK, dL, bF, bG int32
	var as, dM, bH, dN, dO, dP, dQ, dR, dS, h, e, d, i, at, bI, dT int32
	var bJ, bK, x, R, bL, S, bM, dU, y, bN, bO, bP, au, dV, dW, bQ int32
	var dX, dY, dZ, z, bR, bS, bT, av, d0, d1, d2, bU, aw, bV, d3, bW int32
	var T, bX, d4, A, bY, bZ, b0, ax, d5, d6, b1, d7, d8, d9, B, b2 int32
	var b3, b4, ay, ea, eb, ec, b5, az, b6, ed, U, b7, ee, C, b8, b9 int32
	var ca, aA, ef, eg, cb, eh, ei, ej, D, cc, cd, ce, aB, ek, el, em int32
	var cf, aC, cg, en, V, ch, eo, E, ci, cj, ck, aD, ep, eq, cl, er int32
	var es, et, F, cm, cn, co, aE, eu, ev, ew, cp, aF, cq, ex, W, cr int32
	var ey, G, cs, ct, cu, aG, ez, eA, cv, eB, eC, eD, H, cw, cx, cy int32
	var aH, eE, eF, eG, cz, aI, cA, eH, g, X, cB, eI, I, cC, cD, cE int32
	var aJ, eJ, eK, cF, eL, eM, eN, J, cG, cH, cI, aK, eO, eP, eQ, cJ int32
	var aL, cK, eR, eS, eT, Y, eU, f, j, k, cL, cM, eV, cN, l, Z int32
	var cO, aM, p, eW, cP, eX, cQ, eY, eZ, e0, e1, e2, e3, e4, q, e5 int32
	var e6, cR, cS, cT, cU, e7, aN, aO, cV, aP, aa, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, cW, cX, cY, cZ, ab, c0, c1, c2, c3, c4, c5, c6, ac int32
	var e8, c int32
	var c7, ad, c8, c9 int64
	_ = eU
	da = m.G0
	b = da - 112
	m.G0 = b
	ae = l1 + -44032
	if 11171 < uint32(ae) {
		goto z
	}
	K = l0 + 4
	af = l0 + 72
	aY = 65535
	aZ = ae & aY
	a0 = 28
	a1 = base.I32_rem_u_s(aZ, a0)
	a2 = 588
	a3 = base.I32_div_u_s(aZ, a2)
	db = base.I32_div_u_s((ae-a3*a2)&aY, a0)
	a4 = db + 4449
	L = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(L) < 18 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a5 != L {
		a9 = a5
		goto e
	}
	dc = m.G0
	r = dc - 16
	m.G0 = r
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(a6) < 18 {
		a8 = a6
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a7 < 0 {
		goto C
	}
	a8 = a7
B:
	Fn11242(m, r+8, l0, int32(1)<<(uint(32-base.I32_clz(a8))%32))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ag == -1 {
		goto D
	}
	if ag != 0 {
		goto E
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = l0 + 4
	i = l0 + 72
	at = l0 + 76
c:
	c7 = *(*int64)(unsafe.Add(a, uint32(at)))
	bI = -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bI
	dT = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dT
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c7
	bJ = base.I32_wrap_i64(c7)
	if bJ != bI {
		x = bJ
		goto F
	}
	Fn11230(m, b+40, l0)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bK == -1 {
		goto f
	}
	x = bK
F:
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R&-256 != 55296 {
		goto G
	}
	bL = R<<24 | x
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(S) < 18 {
		goto H
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if bM != S {
		bQ = bM
		goto g
	}
	dU = m.G0
	y = dU - 16
	m.G0 = y
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bN) < 18 {
		bP = bN
		goto I
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bO < 0 {
		goto J
	}
	bP = bO
I:
	Fn11242(m, y+8, l0, int32(1)<<(uint(32-base.I32_clz(bP))%32))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if au == -1 {
		goto K
	}
	if au != 0 {
		goto L
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	O = 0
	if uint32(l2) < 2 {
		h = l1
		e = O
		goto a
	}
	n = int32(uint32(l2) >> 16)
	if 1 < uint32(l2&65535) {
		goto M
	}
	o = n & 4095
	P = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(o) < uint32(P) {
		goto N
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	an = bs + P
	if uint32(o) < uint32(an) {
		goto O
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bu = bt + an
	if uint32(o) < uint32(bu) {
		goto P
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn11237(m, b+32, l0, n, o-bu, dw, dx)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h = dz
	e = dy
	goto a
h:
	aj = a3 | 4352
	if a1 != 0 {
		goto Q
	}
	h = aj
	e = 1
	goto a
A:
	if L != 17 {
		bd = K
		be = L
		ai = af
		goto i
	}
	dh = m.G0
	s = dh - 16
	m.G0 = s
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(ba) < 18 {
		bc = ba
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bb < 0 {
		goto S
	}
	bc = bb
R:
	Fn11242(m, s+8, l0, int32(1)<<(uint(32-base.I32_clz(bc))%32))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ah == -1 {
		goto T
	}
	if ah != 0 {
		goto U
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	df = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(df+a9<<2))) = a4
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dg + 1
	goto h
V:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = de
	goto e
E:
	dd = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8571(m, ag, dd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = r + 16
	goto V
i:
	*(*int32)(unsafe.Add(a, uint32(bd+be<<2))) = a4
	dl = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = dl + 1
	goto h
W:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = dk
	be = dj
	ai = K
	goto i
U:
	di = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn8571(m, ah, di)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = s + 16
	goto W
Q:
	bf = a1 + 4519
	N = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(N) < 18 {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bg != N {
		bk = bg
		goto j
	}
	dm = m.G0
	t = dm - 16
	m.G0 = t
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bh) < 18 {
		bj = bh
		goto Y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bi < 0 {
		goto Z
	}
	bj = bi
Y:
	Fn11242(m, t+8, l0, int32(1)<<(uint(32-base.I32_clz(bj))%32))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ak == -1 {
		goto aa
	}
	if ak != 0 {
		goto ab
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if N == 17 {
		goto ac
	}
	am = af
	bp = N
	bq = K
ad:
	br = 2
	*(*int32)(unsafe.Add(a, uint32(bq+bp<<(uint(br)%32)))) = bf
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = dv + 1
	h = aj
	e = br
	goto a
j:
	bl = 2
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(dp+bk<<(uint(bl)%32)))) = bf
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dq + 1
	h = aj
	e = bl
	goto a
ae:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = do
	goto j
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8571(m, ak, dn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.G0 = t + 16
	goto ae
ac:
	dr = m.G0
	u = dr - 16
	m.G0 = u
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bm) < 18 {
		bo = bm
		goto af
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bn < 0 {
		goto ag
	}
	bo = bn
af:
	Fn11242(m, u+8, l0, int32(1)<<(uint(32-base.I32_clz(bo))%32))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if al == -1 {
		goto ah
	}
	if al != 0 {
		goto ai
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	du = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = K
	bp = dt
	bq = du
	goto ad
ai:
	ds = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8571(m, al, ds)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.G0 = u + 16
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1605
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 6889127544371
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 6906307412000
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 6902012446282
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 6889127544377
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 137438955079
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 6889127544388
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 6764573491232
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6910602380868
	Fn11239(m, l0, b+40)
	a = m.M
	h = 1589
	e = 17
	goto a
O:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn11237(m, b+16, l0, n, o-P, dQ, bs)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = dS
	e = dR
	goto a
N:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn11238(m, b+8, l0, n, o, dN, P)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = dP
	e = dO
	goto a
M:
	if n == 0 {
		goto al
	}
	if uint32(n^-1058816) < 4293855232 {
		goto am
	}
	ao = n | -16777216
an:
	bv = l2 & 65535
	if uint32(bv^-1058816) < 4293855232 {
		goto ao
	}
	ap = bv
ap:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(Q) < 18 {
		goto aq
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bw != Q {
		bA = bw
		goto k
	}
	dD = m.G0
	v = dD - 16
	m.G0 = v
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bx) < 18 {
		bz = bx
		goto ar
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if by < 0 {
		goto as
	}
	bz = by
ar:
	Fn11242(m, v+8, l0, int32(1)<<(uint(32-base.I32_clz(bz))%32))
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aq == -1 {
		goto at
	}
	if aq != 0 {
		goto au
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	Fn11238(m, b+24, l0, n, o-an, dA, bt)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = dC
	e = dB
	goto a
al:
	if l2&65535 == 3 {
		goto ak
	}
	if uint32(l2^-1058816) < 4293855232 {
		goto av
	}
	bH = l2
aw:
	h = bH
	e = O
	goto a
am:
	ao = -16711683
	goto an
ao:
	ap = 65533
	goto ap
aq:
	bB = l0 + 4
	if Q == 17 {
		goto ax
	}
	bF = Q
	bG = bB
	as = l0 + 72
ay:
	*(*int32)(unsafe.Add(a, uint32(bG+bF<<2))) = ao
	dM = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = dM + 1
	h = ap
	e = O
	goto a
k:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(dG+bA<<2))) = ao
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dH + 1
	h = ap
	e = O
	goto a
az:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bA = dF
	goto k
au:
	dE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8571(m, aq, dE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.G0 = v + 16
	goto az
ax:
	dI = m.G0
	w = dI - 16
	m.G0 = w
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bC) < 18 {
		bE = bC
		goto aA
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bD < 0 {
		goto aB
	}
	bE = bD
aA:
	Fn11242(m, w+8, l0, int32(1)<<(uint(32-base.I32_clz(bE))%32))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ar == -1 {
		goto aC
	}
	if ar != 0 {
		goto aD
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bF = dK
	bG = dL
	as = bB
	goto ay
aD:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8571(m, ar, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.G0 = w + 16
	goto aE
av:
	bH = 65533
	goto aw
f:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	eU = base.B2i32(17 < uint32(Y))
	if 17 < uint32(Y) {
		goto aF
	}
	f = Y
aG:
	if uint32(f) < uint32(e) {
		goto aH
	}
	j = f - e
	if uint32(j) < 2 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	cL = 2
	cM = e << (uint(cL) % 32)
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 17 < uint32(Y) {
		goto aI
	}
	cN = d
aJ:
	l = cN + cM
	Z = l
	cO = f<<(uint(cL)%32) - cM
aK:
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(aM) < 4278190080 {
		goto aL
	}
	p = aM & 16777215
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	if eW != 0 {
		goto aM
	}
	cP = 65535
aN:
	if uint32(p) <= uint32(cP) {
		goto aO
	}
	if uint32(p) < 1114112 {
		goto aP
	}
	eX = *(*int32)(unsafe.Add(a, uint32(k)+20))
	q = eX + -1
d:
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(q) < uint32(e6) {
		goto aQ
	}
	cR = k
aR:
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if cS&-256 == 55296 {
		goto aS
	}
	cT = 0
aT:
	*(*int32)(unsafe.Add(a, uint32(Z))) = cT | p
aL:
	cU = cO + -4
	if cU != 0 {
		Z = Z + 4
		cO = cU
		goto aK
	}
	if uint32(j) < 21 {
		goto aU
	}
	e7 = m.G0
	aN = e7 - 4096
	m.G0 = aN
	aO = j - int32(uint32(j)>>1)
	cV = 2000000
	if uint32(j) < uint32(cV) {
		goto aV
	}
	aP = cV
aW:
	if uint32(aP) < uint32(aO) {
		goto aX
	}
	aa = aP
aY:
	if uint32(aa) < 1025 {
		goto aZ
	}
	if 1073741823 < uint32(aO) {
		goto m
	}
	aQ = aa << 2
	if 2147483645 <= uint32(aQ) {
		goto m
	}
	aR = Fn12722(m, aQ)
	a = m.M
	if aR == 0 {
		goto a0
	}
	Fn11203(m, l, j, aR, aa, base.B2i32(uint32(j) < 65))
	a = m.M
	Fn12725(m, aR)
	a = m.M
a1:
	m.G0 = aN + 4096
l:
	m.G0 = b + 112
	return h
a2:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = eS
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = x
	goto f
G:
	if R != 2 {
		goto a2
	}
	bW = -16711683
	switch x + -832 {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		g = bW
		goto b
	case 3:
		goto a5
	case 4:
		goto a6
	default:
	}
	switch x + -3955 {
	case 0:
		goto a7
	default:
		g = bW
	case 2:
		goto a8
	case 14:
		goto a9
	}
b:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(X) < 18 {
		goto ba
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if cB != X {
		cF = cB
		goto n
	}
	eI = m.G0
	I = eI - 16
	m.G0 = I
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cC) < 18 {
		cE = cC
		goto bb
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cD < 0 {
		goto bc
	}
	cE = cD
bb:
	Fn11242(m, I+8, l0, int32(1)<<(uint(32-base.I32_clz(cE))%32))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if aJ == -1 {
		goto bd
	}
	if aJ != 0 {
		goto be
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if S != 17 {
		bU = S
		aw = i
		bV = d
		goto o
	}
	dZ = m.G0
	z = dZ - 16
	m.G0 = z
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bR) < 18 {
		bT = bR
		goto bf
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bS < 0 {
		goto bg
	}
	bT = bS
bf:
	Fn11242(m, z+8, l0, int32(1)<<(uint(32-base.I32_clz(bT))%32))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if av == -1 {
		goto bh
	}
	if av != 0 {
		goto bi
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(dX+bQ<<2))) = bL
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dY + 1
	goto c
bj:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bQ = dW
	goto g
L:
	dV = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8571(m, au, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.G0 = y + 16
	goto bj
o:
	*(*int32)(unsafe.Add(a, uint32(bV+bU<<2))) = bL
	d3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = d3 + 1
	goto c
bk:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bU = d1
	aw = d
	bV = d2
	goto o
bi:
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn8571(m, av, d0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.G0 = z + 16
	goto bk
a9:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(W) < 18 {
		goto bl
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if cr != W {
		cv = cr
		goto p
	}
	ey = m.G0
	G = ey - 16
	m.G0 = G
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cs) < 18 {
		cu = cs
		goto bm
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ct < 0 {
		goto bn
	}
	cu = ct
bm:
	Fn11242(m, G+8, l0, int32(1)<<(uint(32-base.I32_clz(cu))%32))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aG == -1 {
		goto bo
	}
	if aG != 0 {
		goto bp
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(V) < 18 {
		goto bq
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if ch != V {
		cl = ch
		goto q
	}
	eo = m.G0
	E = eo - 16
	m.G0 = E
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(ci) < 18 {
		ck = ci
		goto br
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cj < 0 {
		goto bs
	}
	ck = cj
br:
	Fn11242(m, E+8, l0, int32(1)<<(uint(32-base.I32_clz(ck))%32))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if aD == -1 {
		goto bt
	}
	if aD != 0 {
		goto bu
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(U) < 18 {
		goto bv
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b7 != U {
		cb = b7
		goto r
	}
	ee = m.G0
	C = ee - 16
	m.G0 = C
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(b8) < 18 {
		ca = b8
		goto bw
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b9 < 0 {
		goto bx
	}
	ca = b9
bw:
	Fn11242(m, C+8, l0, int32(1)<<(uint(32-base.I32_clz(ca))%32))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aA == -1 {
		goto by
	}
	if aA != 0 {
		goto bz
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(T) < 18 {
		goto bA
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if bX != T {
		b1 = bX
		goto s
	}
	d4 = m.G0
	A = d4 - 16
	m.G0 = A
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(bY) < 18 {
		b0 = bY
		goto bB
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bZ < 0 {
		goto bC
	}
	b0 = bZ
bB:
	Fn11242(m, A+8, l0, int32(1)<<(uint(32-base.I32_clz(b0))%32))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if ax == -1 {
		goto bD
	}
	if ax != 0 {
		goto bE
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	g = -436206829
	goto b
a4:
	g = -436206847
	goto b
a3:
	g = -436206848
	goto b
bA:
	if T != 17 {
		b5 = T
		az = i
		b6 = d
		goto t
	}
	d9 = m.G0
	B = d9 - 16
	m.G0 = B
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(b2) < 18 {
		b4 = b2
		goto bF
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b3 < 0 {
		goto bG
	}
	b4 = b3
bF:
	Fn11242(m, B+8, l0, int32(1)<<(uint(32-base.I32_clz(b4))%32))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ay == -1 {
		goto bH
	}
	if ay != 0 {
		goto bI
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d7+b1<<2))) = -436206840
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d8 + 1
	g = -436206847
	goto b
bJ:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = d6
	goto s
bE:
	d5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn8571(m, ax, d5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	m.G0 = A + 16
	goto bJ
t:
	*(*int32)(unsafe.Add(a, uint32(b6+b5<<2))) = -436206840
	ed = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ed + 1
	g = -436206847
	goto b
bK:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b5 = eb
	az = d
	b6 = ec
	goto t
bI:
	ea = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn8571(m, ay, ea)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.G0 = B + 16
	goto bK
bv:
	if U != 17 {
		cf = U
		aC = i
		cg = d
		goto u
	}
	ej = m.G0
	D = ej - 16
	m.G0 = D
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cc) < 18 {
		ce = cc
		goto bL
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cd < 0 {
		goto bM
	}
	ce = cd
bL:
	Fn11242(m, D+8, l0, int32(1)<<(uint(32-base.I32_clz(ce))%32))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if aB == -1 {
		goto bN
	}
	if aB != 0 {
		goto bO
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(eh+cb<<2))) = -2130702479
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ei + 1
	g = -2113925262
	goto b
bP:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cb = eg
	goto r
bz:
	ef = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn8571(m, aA, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	m.G0 = C + 16
	goto bP
u:
	*(*int32)(unsafe.Add(a, uint32(cg+cf<<2))) = -2130702479
	en = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = en + 1
	g = -2113925262
	goto b
bQ:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	em = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cf = el
	aC = d
	cg = em
	goto u
bO:
	ek = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn8571(m, aB, ek)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	m.G0 = D + 16
	goto bQ
bq:
	if V != 17 {
		cp = V
		aF = i
		cq = d
		goto v
	}
	et = m.G0
	F = et - 16
	m.G0 = F
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cm) < 18 {
		co = cm
		goto bR
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cn < 0 {
		goto bS
	}
	co = cn
bR:
	Fn11242(m, F+8, l0, int32(1)<<(uint(32-base.I32_clz(co))%32))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if aE == -1 {
		goto bT
	}
	if aE != 0 {
		goto bU
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(er+cl<<2))) = -2130702479
	es = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = es + 1
	g = -2080370828
	goto b
bV:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cl = eq
	goto q
bu:
	ep = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn8571(m, aD, ep)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	m.G0 = E + 16
	goto bV
v:
	*(*int32)(unsafe.Add(a, uint32(cq+cp<<2))) = -2130702479
	ex = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ex + 1
	g = -2080370828
	goto b
bW:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cp = ev
	aF = d
	cq = ew
	goto v
bU:
	eu = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn8571(m, aE, eu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	m.G0 = F + 16
	goto bW
w:
	g = -2113925248
	goto b
bl:
	if W != 17 {
		cz = W
		aI = i
		cA = d
		goto x
	}
	eD = m.G0
	H = eD - 16
	m.G0 = H
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cw) < 18 {
		cy = cw
		goto bX
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cx < 0 {
		goto bY
	}
	cy = cx
bX:
	Fn11242(m, H+8, l0, int32(1)<<(uint(32-base.I32_clz(cy))%32))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if aH == -1 {
		goto bZ
	}
	if aH != 0 {
		goto b0
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(eB+cv<<2))) = -2130702479
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eC + 1
	goto w
b1:
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cv = eA
	goto p
bp:
	ez = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn8571(m, aG, ez)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	m.G0 = G + 16
	goto b1
x:
	*(*int32)(unsafe.Add(a, uint32(cA+cz<<2))) = -2130702479
	eH = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = eH + 1
	goto w
b2:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cz = eF
	aI = d
	cA = eG
	goto x
b0:
	eE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn8571(m, aH, eE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	m.G0 = H + 16
	goto b2
ba:
	if X != 17 {
		cJ = X
		aL = i
		cK = d
		goto y
	}
	eN = m.G0
	J = eN - 16
	m.G0 = J
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(cG) < 18 {
		cI = cG
		goto b3
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cH < 0 {
		goto b4
	}
	cI = cH
b3:
	Fn11242(m, J+8, l0, int32(1)<<(uint(32-base.I32_clz(cI))%32))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if aK == -1 {
		goto b5
	}
	if aK != 0 {
		goto b6
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(eL+cF<<2))) = g
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eM + 1
	goto c
b7:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cF = eK
	goto n
be:
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn8571(m, aJ, eJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.G0 = I + 16
	goto b7
y:
	*(*int32)(unsafe.Add(a, uint32(cK+cJ<<2))) = g
	eR = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = eR + 1
	goto c
b8:
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cJ = eP
	aL = d
	cK = eQ
	goto y
b6:
	eO = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn8571(m, aK, eO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	m.G0 = J + 16
	goto b8
aH:
	ac = 19697500
	e8 = m.G0
	c = e8 - 32
	m.G0 = c
	if uint32(f) < uint32(e) {
		goto b9
	}
	if uint32(f) < uint32(f) {
		goto ca
	}
	ad = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(e) <= uint32(f) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	f = eT
	goto aG
aI:
	cN = eV
	goto aJ
aP:
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if uint32(e2) <= uint32(p) {
		goto cc
	}
	e3 = Fn11209(m, k, p)
	a = m.M
	q = e3
	goto d
aO:
	cQ = int32(uint32(p) >> 6)
	eY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(cQ) < uint32(eY) {
		goto cd
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	q = eZ + -1
	goto d
aM:
	cP = 4095
	goto aN
cd:
	e0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(e0+cQ<<1))))
	q = aM&63 + e1
	goto d
cc:
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	q = e4 + -2
	goto d
aQ:
	cR = e5 + q<<2
	goto aR
aS:
	cT = cS << 24
	goto aT
aU:
	aT = l
	aV = l + 4
	aX = 0
	aS = aT
	aU = aV
	aW = aX
ce:
	cW = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cX = 24
	cY = int32(uint32(cW) >> (uint(cX) % 32))
	cZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(int32(uint32(cZ)>>(uint(cX)%32))) <= uint32(cY) {
		goto cf
	}
	ab = aW
	c0 = cZ
cg:
	*(*int32)(unsafe.Add(a, uint32(l+ab+4))) = c0
	if ab != 0 {
		goto ch
	}
	c4 = l
ci:
	*(*int32)(unsafe.Add(a, uint32(c4))) = cW
cf:
	c5 = 4
	c6 = aU + c5
	if c6 != l+j<<2 {
		aT = aU
		aV = c6
		aX = aW + c5
		aS = aT
		aU = aV
		aW = aX
		goto ce
	}
	goto l
a0:
	Fn8633(m, 4, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn11203(m, l, j, aN, 1024, base.B2i32(uint32(j) < 65))
	a = m.M
	goto a1
aV:
	aP = j
	goto aW
aX:
	aa = aO
	goto aY
cj:
	c4 = c2 + 4
	goto ci
ch:
	c1 = ab + -4
	c2 = c1 + l
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if uint32(cY) < uint32(int32(uint32(c3)>>24)) {
		ab = c1
		c0 = c3
		goto cg
	}
	goto cj
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	c9 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c9 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c9 | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	c8 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c8 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = c8 | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11574(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b6, b, b7, y, G, am, b8, g, b9, T, H, ca, aU, an, cb, aV int32
	var cc, I, h, aW, aX, aY, aZ, a0, a1, ao, e, f, c, U, V, cd int32
	var ce, cf, z, J, ap, cg, i, ch, W, K, ci, a2, aq, cj, a3, ck int32
	var A, cl, cm, cn, X, co, cp, cq, Y, cr, k, ar, a4, cs, a5, as int32
	var ct, cu, cv, cw, cx, L, cy, cz, a6, cA, cB, at, cC, a7, a8, cD int32
	var a9, B, au, av, ba, aw, l, cE, Z, N, cF, bb, ax, cG, bc, cH int32
	var ay, aa, cI, bd, O, az, cJ, n, cK, be, cL, cM, bf, cN, bg, bh int32
	var cO, bi, ab, cP, bj, cQ, bk, C, aA, aB, bl, aC, o, cR, ac, P int32
	var cS, bm, aD, cT, bn, cU, aE, ad, cV, bo, Q, aF, cW, p, cX, bp int32
	var cY, cZ, bq, c0, br, bs, c1, bt, ae, c2, bu, c3, bv, D, aG, aH int32
	var bw, aI, q, c4, af, R, c5, bx, aJ, c6, by, c7, aK, ag, c8, bz int32
	var S, aL, c9, r, da, bA, db, dc, bB, dd, bC, bD, de, bE, ah, df int32
	var s, dg, j, t, ai, dh, di, aM, bF, bG, dj, aN, u, dk, aO, dl int32
	var bH, bI, dm, aj, E, dn, ak, bJ, bK, do, v, dp, bL, bM, d, bN int32
	var bO, bP, bQ, bR, aP, bS, bT, dq, aQ, bU, dr, ds, dt, bV, bW, du int32
	var aR, bX, dv, bY, bZ, dw, w, dx, dy, al, dz, x, aS, b0, dA, b1 int32
	var aT, dB, dC, dD, dE, dF, b2, b3, dG, F, b4 int32
	var b5, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int64
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er int64
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int64
	var eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int64
	var eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd int64
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	_, _, _ = cO, c1, de
	b6 = m.G0
	b = b6 - 464
	m.G0 = b
	b7 = m.G0
	y = b7 - 16
	m.G0 = y
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(b8)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = g
	if g == 0 {
		goto j
	}
	if uint32(g) < uint32(G) {
		goto J
	}
	if g == G {
		goto j
	}
K:
	Fn8634(m, am, G, g, G, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	if I != 91 {
		goto M
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	b5 = *(*int64)(unsafe.Add(a, uint32(h)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = b5
	dH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = dI
	aX = b + 24
	aY = b + 384
	aZ = b + 440
	a0 = b + 408
	a1 = b + 392
	ao = b + 444
	e = b + 380
	f = b + 108
	c = b + 44
	U = b + 296
	V = b + 284
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
a:
	Fn11567(m, l1)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(h+80)))
	if ce == cd {
		goto N
	}
	cf = m.G0
	z = cf - 16
	m.G0 = z
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(cg)+80))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	if i == 0 {
		goto k
	}
	if uint32(i) < uint32(J) {
		goto O
	}
	if i == J {
		goto k
	}
P:
	Fn8634(m, ap, J, i, J, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if g == G {
		goto Q
	}
	T = am + g
	H = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if H <= -1 {
		goto R
	}
	I = H & 255
l:
	m.G0 = y + 16
	goto L
J:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(am+g))))
	if b9 < -64 {
		goto K
	}
	goto j
S:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	I = aV<<6 | cc&63 | an<<18&1835008
	goto l
Q:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(y+4)
	Fn8594(m, 16778016, y+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	aU = ca & 63
	an = H & 31
	if !(4294967263 < uint32(H)) {
		I = an<<6 | aU
		goto l
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	aV = aU<<6 | cb&63
	if 4294967280 <= uint32(H) {
		goto S
	}
	I = aV | an<<12
	goto l
f:
	m.G0 = b + 464
	return
M:
	b3 = 0
	dG = m.G0
	F = dG - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 19779684
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = b + 40
	b4 = 19778732
	Fn9160(m, b3, F+8, b4, F+12, b4, b3, F, 19781124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if 1114111 < uint32(E) {
		goto T
	}
	bZ = 2
U:
	switch bZ {
	default:
		w = e
	case 1:
		goto V
	case 2:
		goto W
	case 4:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	}
c:
	dx = *(*int32)(unsafe.Add(a, uint32(w)+20))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = dx
	fq = *(*int64)(unsafe.Add(a, uint32(w)+12))
	*(*int64)(unsafe.Add(a, uint32(U))) = fq
	dy = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ak != dy {
		goto A
	}
	al = b + 272
	dz = m.G0
	x = dz - 16
	m.G0 = x
	aS = 4
	b0 = *(*int32)(unsafe.Add(a, uint32(al)))
	dA = *(*int32)(unsafe.Add(a, uint32(al)+4))
	b1 = b0 << 1
	if uint32(aS) < uint32(b1) {
		goto aa
	}
	aT = aS
ab:
	Fn12063(m, x+aS, b0, dA, aT, 4, 88)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if dB != 1 {
		goto ac
	}
	dC = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn8633(m, dC, dD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bM == 0 {
		goto ad
	}
	d = bL
	bN = bM
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1114111 < uint32(bO) {
		goto af
	}
	bP = 2
ag:
	switch bP {
	case 0, 1, 2, 3, 5:
		goto d
	case 4:
		goto ah
	case 6:
		goto ai
	default:
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bR == 0 {
		goto aj
	}
	aP = bQ
	bS = bR
ak:
	Fn12139(m, aP)
	a = m.M
	bT = bS + -1
	if bT != 0 {
		aP = aP + 88
		bS = bT
		goto ak
	}
aj:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dq == 0 {
		goto d
	}
	aR = bQ
C:
	Fn12725(m, aR)
	a = m.M
d:
	bX = bN + -1
	if bX != 0 {
		d = d + 88
		bN = bX
		goto ae
	}
ad:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if dv == 0 {
		goto f
	}
	Fn12726(m, bL)
	a = m.M
	goto f
b:
	Fn12162(m, b+40, l1)
	a = m.M
	eZ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e6
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if E != -1 {
		goto al
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto B
am:
	Fn8594(m, 19781072, 73, 19781108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn8594(m, 19781020, 73, 19781056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn8594(m, 19780968, 73, 19781004)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dm = m.G0
	aj = dm - 16
	m.G0 = aj
	*(*int64)(unsafe.Add(a, uint32(aj))) = base.I64_extend_i32_u(int32(4938))<<32 | base.I64_extend_i32_u(aj+15)
	Fn8594(m, 16780778, aj, 19780952)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	s = l0 + 4
	dg = m.G0
	j = dg - 32
	m.G0 = j
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if 2147483647 <= uint32(ai) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = ai + 1
	dh = *(*int32)(unsafe.Add(a, uint32(t)+44))
	di = *(*int32)(unsafe.Add(a, uint32(t)+40))
	aM = dh * 152
ar:
	if aM == 0 {
		goto as
	}
	bF = aM + -152
	bG = di + bF
	dj = *(*int32)(unsafe.Add(a, uint32(bG)))
	if dj == -2 {
		aM = bF
		goto ar
	}
	aN = bG + 88
	eT = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = eV
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u != 0 {
		goto at
	}
	bH = ai
	bI = 1
au:
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = bI
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(s))) = 4
	eW = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = eY
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = bH
	m.G0 = j + 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto B
av:
	bu = -1
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(c3)+80))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bv == D {
		aK = bu
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(aH) {
		goto aw
	}
	aI = 1
D:
	q = aI + bv
	if q == 0 {
		goto n
	}
	if uint32(q) < uint32(D) {
		goto ax
	}
	if q == D {
		goto n
	}
ay:
	Fn8634(m, aG, D, q, D, 19779908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	bj = -1
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(cQ)+80))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bk == C {
		aE = bj
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(aB) {
		goto aA
	}
	aC = 1
E:
	o = aC + bk
	if o == 0 {
		goto p
	}
	if uint32(o) < uint32(C) {
		goto aB
	}
	if o == C {
		goto p
	}
aC:
	Fn8634(m, aA, C, o, C, 19779908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	a8 = -1
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(cD)+80))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a9 == B {
		ay = a8
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(av) {
		goto aE
	}
	aw = 1
F:
	l = aw + a9
	if l == 0 {
		goto r
	}
	if uint32(l) < uint32(B) {
		goto aF
	}
	if l == B {
		goto r
	}
aG:
	Fn8634(m, au, B, l, B, 19779908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	switch A + -91 {
	case 0:
		goto aI
	case 1:
		goto b
	case 2:
		goto aJ
	default:
	}
	if A == 126 {
		goto av
	}
	goto b
aK:
	switch A + -38 {
	case 0:
		goto aD
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto az
	default:
		goto aH
	}
k:
	if i == J {
		goto aL
	}
	W = ap + i
	K = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if K <= -1 {
		goto aM
	}
	A = K & 255
s:
	m.G0 = z + 16
	goto aK
O:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(ap+i))))
	if ch < -64 {
		goto P
	}
	goto k
aN:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(W)+3)))
	A = a3<<6 | ck&63 | aq<<18&1835008
	goto s
aL:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(z+4)
	Fn8594(m, 16778016, z+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	a2 = ci & 63
	aq = K & 31
	if !(4294967263 < uint32(K)) {
		A = aq<<6 | a2
		goto s
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	a3 = a2<<6 | cj&63
	if 4294967280 <= uint32(K) {
		goto aN
	}
	A = a3 | aq<<12
	goto s
aJ:
	Fn12157(m, b+40, l1, b+272)
	a = m.M
	d3 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ea
	at = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if at == -3 {
		goto aO
	}
	eb = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eg
	if at == -2 {
		goto aP
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = eu
	a7 = at
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7
	goto f
aI:
	cl = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if 2147483647 <= uint32(cl) {
		goto ap
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+44))
	if cm == 0 {
		goto G
	}
	Fn12154(m, b+12, l1)
	a = m.M
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	if cn == 2 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if X != 0 {
		goto aR
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = co
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(V))) = dJ
aR:
	cp = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = cp
	dK = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(U))) = dK
	cq = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if X != cq {
		goto H
	}
	Y = b + 272
	cr = m.G0
	k = cr - 16
	m.G0 = k
	ar = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	cs = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	a5 = a4 << 1
	if uint32(ar) < uint32(a5) {
		goto aS
	}
	as = ar
aT:
	Fn12063(m, k+ar, a4, cs, as, 4, 88)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ct != 1 {
		goto aU
	}
	cu = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, cu, cv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn12156(m, b+40, l1, b+272)
	a = m.M
	dO = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dR
	cz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = cz
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a6 == -1 {
		goto aV
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = dU
	cA = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cA
	dV = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	goto f
H:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+276))
	L = cx + X*88
	*(*int32)(unsafe.Add(a, uint32(L))) = 1114115
	dL = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(L)+20)) = dN
	cy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = X + 1
	goto a
aS:
	as = a5
	goto aT
aU:
	cw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = as
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cw
	m.G0 = k + 16
	goto H
aV:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d2
	cB = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cB
	goto a
aO:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eG
	a7 = -2
	goto aQ
aP:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cC
	ev = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ey
	goto a
g:
	if aa != 38 {
		goto b
	}
	cI = 19780188
	bd = 2
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(cJ)+80))
	if n == 0 {
		goto t
	}
	if uint32(n) < uint32(O) {
		goto aW
	}
	if O == n {
		goto t
	}
aX:
	Fn8634(m, az, O, n, O, 19779924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aa = ay
	goto g
aE:
	if !(2048 <= uint32(av)) {
		aw = 2
		goto F
	}
	if uint32(av) < 65536 {
		goto aY
	}
	ba = 4
aZ:
	aw = ba
	goto F
aY:
	ba = 3
	goto aZ
r:
	if l == B {
		ay = a8
		goto q
	}
	Z = au + l
	N = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if N <= -1 {
		goto a0
	}
	aa = N & 255
	goto g
aF:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(au+l))))
	if cE < -64 {
		goto aG
	}
	goto r
a0:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	bb = cF & 63
	ax = N & 31
	if !(4294967263 < uint32(N)) {
		aa = ax<<6 | bb
		goto g
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	bc = bb<<6 | cG&63
	if !(4294967280 <= uint32(N)) {
		aa = bc | ax<<12
		goto g
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	ay = bc<<6 | cH&63 | ax<<18&1835008
	goto q
a1:
	if ab == 0 {
		goto ao
	}
	Fn12160(m, b+40, h, 0, b+272)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cP
	eH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eK
	goto a
t:
	be = 0
	if uint32(O-n) < uint32(bd) {
		ab = be
		goto u
	}
	cL = Fn12675(m, cI, az+n, bd)
	a = m.M
	if cL != 0 {
		ab = be
		goto u
	}
	cM = int32(*(*int8)(unsafe.Add(a, _consts[117])))
	bf = 1
	cN = int32(*(*int8)(unsafe.Add(a, _consts[118])))
	bg = base.B2i32(-65 < cM) + base.B2i32(-65 < cN)
	if bg == 0 {
		ab = bf
		goto u
	}
	bh = bg
a2:
	cO = Fn11569(m, l1)
	a = m.M
	bi = bh + -1
	if bi != 0 {
		bh = bi
		goto a2
	}
	ab = bf
u:
	goto a1
aW:
	cK = int32(*(*int8)(unsafe.Add(a, uint32(az+n))))
	if cK < -64 {
		goto aX
	}
	goto t
h:
	if ad != 45 {
		goto b
	}
	cV = 19780190
	bo = 2
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(cW)+80))
	if p == 0 {
		goto v
	}
	if uint32(p) < uint32(Q) {
		goto a3
	}
	if Q == p {
		goto v
	}
a4:
	Fn8634(m, aF, Q, p, Q, 19779924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ad = aE
	goto h
aA:
	if !(2048 <= uint32(aB)) {
		aC = 2
		goto E
	}
	if uint32(aB) < 65536 {
		goto a5
	}
	bl = 4
a6:
	aC = bl
	goto E
a5:
	bl = 3
	goto a6
p:
	if o == C {
		aE = bj
		goto o
	}
	ac = aA + o
	P = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if P <= -1 {
		goto a7
	}
	ad = P & 255
	goto h
aB:
	cR = int32(*(*int8)(unsafe.Add(a, uint32(aA+o))))
	if cR < -64 {
		goto aC
	}
	goto p
a7:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	bm = cS & 63
	aD = P & 31
	if !(4294967263 < uint32(P)) {
		ad = aD<<6 | bm
		goto h
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	bn = bm<<6 | cT&63
	if !(4294967280 <= uint32(P)) {
		ad = bn | aD<<12
		goto h
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	aE = bn<<6 | cU&63 | aD<<18&1835008
	goto o
a8:
	if ae == 0 {
		goto an
	}
	Fn12160(m, b+40, h, 1, b+272)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c2
	eL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eO
	goto a
v:
	bp = 0
	if uint32(Q-p) < uint32(bo) {
		ae = bp
		goto w
	}
	cY = Fn12675(m, cV, aF+p, bo)
	a = m.M
	if cY != 0 {
		ae = bp
		goto w
	}
	cZ = int32(*(*int8)(unsafe.Add(a, _consts[119])))
	bq = 1
	c0 = int32(*(*int8)(unsafe.Add(a, _consts[120])))
	br = base.B2i32(-65 < cZ) + base.B2i32(-65 < c0)
	if br == 0 {
		ae = bq
		goto w
	}
	bs = br
a9:
	c1 = Fn11569(m, l1)
	a = m.M
	bt = bs + -1
	if bt != 0 {
		bs = bt
		goto a9
	}
	ae = bq
w:
	goto a8
a3:
	cX = int32(*(*int8)(unsafe.Add(a, uint32(aF+p))))
	if cX < -64 {
		goto a4
	}
	goto v
i:
	if ag != 126 {
		goto b
	}
	c8 = 19780192
	bz = 2
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(c9)+80))
	if r == 0 {
		goto x
	}
	if uint32(r) < uint32(S) {
		goto ba
	}
	if S == r {
		goto x
	}
bb:
	Fn8634(m, aL, S, r, S, 19779924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ag = aK
	goto i
aw:
	if !(2048 <= uint32(aH)) {
		aI = 2
		goto D
	}
	if uint32(aH) < 65536 {
		goto bc
	}
	bw = 4
bd:
	aI = bw
	goto D
bc:
	bw = 3
	goto bd
n:
	if q == D {
		aK = bu
		goto m
	}
	af = aG + q
	R = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if R <= -1 {
		goto be
	}
	ag = R & 255
	goto i
ax:
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(aG+q))))
	if c4 < -64 {
		goto ay
	}
	goto n
be:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	bx = c5 & 63
	aJ = R & 31
	if !(4294967263 < uint32(R)) {
		ag = aJ<<6 | bx
		goto i
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	by = bx<<6 | c6&63
	if !(4294967280 <= uint32(R)) {
		ag = by | aJ<<12
		goto i
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	aK = by<<6 | c7&63 | aJ<<18&1835008
	goto m
bf:
	if ah == 0 {
		goto am
	}
	Fn12160(m, b+40, h, 2, b+272)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = df
	eP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eS
	goto a
x:
	bA = 0
	if uint32(S-r) < uint32(bz) {
		ah = bA
		goto y
	}
	db = Fn12675(m, c8, aL+r, bz)
	a = m.M
	if db != 0 {
		ah = bA
		goto y
	}
	dc = int32(*(*int8)(unsafe.Add(a, _consts[121])))
	bB = 1
	dd = int32(*(*int8)(unsafe.Add(a, _consts[122])))
	bC = base.B2i32(-65 < dc) + base.B2i32(-65 < dd)
	if bC == 0 {
		ah = bB
		goto y
	}
	bD = bC
bg:
	de = Fn11569(m, l1)
	a = m.M
	bE = bD + -1
	if bE != 0 {
		bD = bE
		goto bg
	}
	ah = bB
y:
	goto bf
ba:
	da = int32(*(*int8)(unsafe.Add(a, uint32(aL+r))))
	if da < -64 {
		goto bb
	}
	goto x
bh:
	Fn8633(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = ai
	Fn8594(m, 19779796, 59, 19779828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn11168(m, 19779780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = Fn12722(m, u)
	a = m.M
	if aO == 0 {
		goto bh
	}
	if u == 0 {
		goto bi
	}
	base.MemoryCopy(m, aO, dk, u)
bi:
	dl = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bH = dl + -1
	bI = aO
	goto au
al:
	dn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = dn
	ff = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(e))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = E
	ak = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ak != 0 {
		bY = E + -1114112
		goto z
	}
	bJ = E + -1114112
	if 1114111 < uint32(E) {
		goto bj
	}
	bK = 2
bk:
	switch bK {
	default:
		v = e
	case 1:
		goto bl
	case 2:
		goto bm
	case 4:
		goto bn
	case 6:
		goto bo
	case 7:
		goto bp
	}
e:
	dp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = dp
	fp = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(V))) = fp
	bY = bJ
	goto z
bp:
	v = a1
	goto e
bo:
	do = *(*int32)(unsafe.Add(a, uint32(b)+380))
	v = do + 88
	goto e
bn:
	v = a0
	goto e
bm:
	v = aZ
	goto e
bl:
	v = aY
	goto e
bj:
	bK = bJ
	goto bk
I:
	du = *(*int32)(unsafe.Add(a, uint32(d+4+bW)))
	aR = du
	goto C
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn12140(m, bV)
	a = m.M
	aR = bV
	goto C
ah:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aQ < 0 {
		goto bq
	}
	bU = 2
br:
	switch bU {
	case 0:
		goto d
	case 1:
		goto bs
	default:
	}
	if aQ == 0 {
		goto bt
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, dr)
	a = m.M
bt:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ds == 0 {
		goto d
	}
	bW = 16
	goto I
af:
	bP = bO + -1114112
	goto ag
bs:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dt == 0 {
		goto d
	}
	bW = 8
	goto I
bq:
	bU = aQ ^ -2147483648
	goto br
Z:
	w = a1
	goto c
Y:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+380))
	w = dw + 88
	goto c
X:
	w = a0
	goto c
W:
	w = aZ
	goto c
V:
	w = aY
	goto c
T:
	bZ = bY
	goto U
A:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+276))
	b2 = 88
	base.MemoryCopy(m, dF+ak*b2, b+376, b2)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ak + 1
	goto a
aa:
	aT = b1
	goto ab
ac:
	dE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = aT
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = dE
	m.G0 = x + 16
	goto A
}
func Fn11664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ea, b, a4, eb, a5, S, ec, ed, a6, ch, d, o, ci, ee, cj, ef int32
	var ck, eg, cl, eh, cm, ei, cn, ej, co, ek, cp, p, cq, cr, f, a7 int32
	var el, em, v, a8, cs, en, ct, a9, cu, eo, ep, eq, er, es, cv, et int32
	var q, ba, eu, ev, w, bb, cw, ew, cx, bc, ex, ey, ez, eA, eB, r int32
	var bd, eC, eD, x, be, cy, eE, cz, bf, cA, eF, eG, eH, eI, eJ, eK int32
	var J, eL, aE, eM, y, bg, cB, eN, cC, bh, eO, eP, eQ, eR, eS, aF int32
	var cD, bi, eT, eU, aG, eV, z, bj, cE, eW, cF, bk, eX, eY, eZ, e0 int32
	var e1, aH, cG, T, e2, e3, aI, e4, A, bl, cH, e5, cI, bm, e6, e7 int32
	var e8, e9, fa, aJ, cJ, aK, fb, aL, fc, B, bn, cK, fd, cL, bo, fe int32
	var ff, fg, fh, c, fi, aM, cM, C, cN, fj, e, fk, fl, fm, fn, cO int32
	var U, cP, cQ, bp, fo, fp, cR, bq, D, br, bs, bt, V, bu, bv, bw int32
	var fq, cS, bx, cT, by, cU, cV, fr, cW, bz, cX, cY, fs, W, cZ, X int32
	var c0, c1, ft, Y, bA, aN, g, fu, bB, c2, bC, c3, bD, bE, Z, aa int32
	var bF, bG, fv, aO, ab, aP, c4, c5, bH, c6, ac, s, fw, E, aQ, aR int32
	var F, c7, c8, ad, aS, K, c9, da, db, dc, dd, de, fx, ae, aT, df int32
	var dg, dh, fy, di, fz, dj, af, ag, dk, fA, ah, ai, bI, dl, fB, aj int32
	var L, dm, fC, dn, do, dp, t, G, dq, fD, fE, fF, bJ, fG, h, N int32
	var u, bK, dr, fH, ak, O, ds, fI, dt, fJ, bL, bM, fK, fL, fM, bN int32
	var du, dv, bO, P, dw, Q, bP, fN, dx, fO, fP, bQ, aU, dy, dz, i int32
	var dA, bR, dB, fQ, fR, fS, fT, dC, fU, fV, al, dD, am, dE, dF, fW int32
	var an, bS, aV, j, fX, bT, dG, bU, dH, bV, bW, ao, ap, bX, fY, aq int32
	var dI, dJ, H, dK, fZ, ar, bY, aW, k, f0, bZ, dL, b0, dM, b1, b2 int32
	var as, at, b3, f1, au, b4, dN, av, dO, f2, aw, b5, aX, l, f3, b6 int32
	var dP, b7, dQ, b8, b9, ax, ay, ca, f4, az, aY, I, dR, f5, aA, cb int32
	var aZ, n, f6, cc, dS, cd, dT, ce, cf, aB, aC, cg, f7, R, f8, f9 int32
	var ga, gb, gc, dU, dV, dW, a0, dX, gd, ge, dY, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, a1, dZ, gs, gt, gu, gv, gw, gx, d0 int32
	var d1, d2, d3, a2, gy, gz, d4, gA, gB, gC, gD, gE, gF int32
	var a3, aD, d5, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int64
	var gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, d6, d7, g5, g6 int64
	var g7, d8, d9 int64
	ea = m.G0
	b = ea - 1392
	m.G0 = b
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	eb = *(*int32)(unsafe.Add(a, uint32(a4<<2)+uint32(_consts[123])))
	a5 = base.I32_wrap_i64(base.I64_extend_i32_u(int32(256)) * base.I64_extend_i32_u(int32(1)))
	S = Fn12723(m, a5)
	a = m.M
	if S == 0 {
		goto i
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(S+-4))))
	if ec&3 == 0 {
		goto i
	}
	if a5 == 0 {
		goto i
	}
	base.MemoryFill(m, S, int32(0), a5)
i:
	if S == 0 {
		goto L
	}
	ed = int32(base.Ui32(int32(65536)) >> (uint(a4<<3) % 32))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	ch = 0
	base.MemoryFill(m, b+1136, ch, int32(256))
	d = ch
M:
	o = b + 1136 + d
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(d)
	ci = 7
	ee = d + ci
	*(*uint8)(unsafe.Add(a, uint32(o+ci))) = uint8(ee)
	cj = 6
	ef = d + cj
	*(*uint8)(unsafe.Add(a, uint32(o+cj))) = uint8(ef)
	ck = 5
	eg = d + ck
	*(*uint8)(unsafe.Add(a, uint32(o+ck))) = uint8(eg)
	cl = 4
	eh = d + cl
	*(*uint8)(unsafe.Add(a, uint32(o+cl))) = uint8(eh)
	cm = 3
	ei = d + cm
	*(*uint8)(unsafe.Add(a, uint32(o+cm))) = uint8(ei)
	cn = 2
	ej = d + cn
	*(*uint8)(unsafe.Add(a, uint32(o+cn))) = uint8(ej)
	co = 1
	ek = d + co
	*(*uint8)(unsafe.Add(a, uint32(o+co))) = uint8(ek)
	if d != 248 {
		d = d + 8
		goto M
	}
	cp = 256
	base.MemoryCopy(m, b+80, b+1136, cp)
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = p
	a3 = 4
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = a3
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aD
	d5 = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = a3
	base.MemoryCopy(m, b+836, b+72, int32(264))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = aD
	cq = -1
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+1124)) = uint8(a4)
	base.MemoryFill(m, b+336, p, int32(326))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = l1
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+757)) = uint8(cr)
	*(*uint8)(unsafe.Add(a, uint32(b)+756)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(b)+754)) = uint8(a6)
	*(*uint16)(unsafe.Add(a, uint32(b)+752)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 256
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = cp
	*(*uint8)(unsafe.Add(a, uint32(b)+733)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+729)) = 33686017
	*(*uint8)(unsafe.Add(a, uint32(b)+728)) = uint8(ed)
	*(*uint8)(unsafe.Add(a, uint32(b)+724)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+684)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = cq
	*(*uint8)(unsafe.Add(a, uint32(b)+663)) = uint8(cr)
	*(*uint8)(unsafe.Add(a, uint32(b)+662)) = uint8(a6)
	f = b + 784
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+792))
	el = *(*int32)(unsafe.Add(a, uint32(b)+784))
	if a7 != el {
		goto p
	}
	em = m.G0
	v = em - 16
	m.G0 = v
	a8 = 4
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	en = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ct = cs << 1
	if uint32(a8) < uint32(ct) {
		goto N
	}
	a9 = a8
O:
	cu = 1
	Fn11030(m, v+a8, cs, en, a9, cu, 9)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eo != cu {
		goto P
	}
	ep = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, ep, eq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ca == 0 {
		goto R
	}
	Fn8571(m, ca, gF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if b3 == 0 {
		goto T
	}
	Fn8571(m, b3, gE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bX == 0 {
		goto V
	}
	Fn8571(m, bX, gD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bF == 0 {
		goto X
	}
	Fn8571(m, bF, gC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8571(m, 1, 256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	es = *(*int32)(unsafe.Add(a, uint32(b)+788))
	cv = es + a7*9
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(cv)+8)) = uint8(et)
	*(*int64)(unsafe.Add(a, uint32(cv))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = a7 + 1
	q = b + 808
	ba = *(*int32)(unsafe.Add(a, uint32(b)+816))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if ba != eu {
		goto q
	}
	ev = m.G0
	w = ev - 16
	m.G0 = w
	bb = 4
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	ew = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cx = cw << 1
	if uint32(bb) < uint32(cx) {
		goto Y
	}
	bc = bb
Z:
	Fn11030(m, w+bb, cw, ew, bc, 4, 8)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ex != 1 {
		goto aa
	}
	ey = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8633(m, ey, ez)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	goto p
N:
	a9 = ct
	goto O
P:
	er = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = er
	m.G0 = v + 16
	goto ab
q:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+812))
	*(*int64)(unsafe.Add(a, uint32(eB+ba<<3))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = ba + 1
	r = b + 796
	bd = *(*int32)(unsafe.Add(a, uint32(b)+804))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+796))
	if bd != eC {
		goto r
	}
	eD = m.G0
	x = eD - 16
	m.G0 = x
	be = 4
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	eE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cz = cy << 1
	if uint32(be) < uint32(cz) {
		goto ac
	}
	bf = be
ad:
	cA = 4
	Fn11030(m, x+be, cy, eE, bf, cA, cA)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if eF != 1 {
		goto ae
	}
	eG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn8633(m, eG, eH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	goto q
Y:
	bc = cx
	goto Z
aa:
	eA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = eA
	m.G0 = w + 16
	goto af
r:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+800))
	*(*int32)(unsafe.Add(a, uint32(eJ+bd<<2))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = bd + 1
	eK = *(*int32)(unsafe.Add(a, uint32(b)+1116))
	J = *(*int32)(unsafe.Add(a, uint32(b)+780))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+772))
	if J != eL {
		goto s
	}
	aE = b + 772
	eM = m.G0
	y = eM - 16
	m.G0 = y
	bg = 4
	cB = *(*int32)(unsafe.Add(a, uint32(aE)))
	eN = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	cC = cB << 1
	if uint32(bg) < uint32(cC) {
		goto ag
	}
	bh = bg
ah:
	Fn11030(m, y+bg, cB, eN, bh, 4, 20)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eO != 1 {
		goto ai
	}
	eP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8633(m, eP, eQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	goto r
ac:
	bf = cz
	goto ad
ae:
	eI = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = bf
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = eI
	m.G0 = x + 16
	goto aj
s:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+776))
	aF = eS + J*20
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cD
	*(*int64)(unsafe.Add(a, uint32(aF))) = 0
	bi = J + 1
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = bi
	eT = *(*int32)(unsafe.Add(a, uint32(b)+1116))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+772))
	if bi != eU {
		goto t
	}
	aG = b + 772
	eV = m.G0
	z = eV - 16
	m.G0 = z
	bj = 4
	cE = *(*int32)(unsafe.Add(a, uint32(aG)))
	eW = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cF = cE << 1
	if uint32(bj) < uint32(cF) {
		goto ak
	}
	bk = bj
al:
	Fn11030(m, z+bj, cE, eW, bk, 4, 20)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if eX != 1 {
		goto am
	}
	eY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn8633(m, eY, eZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	goto s
ag:
	bh = cC
	goto ah
ai:
	eR = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bh
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = eR
	m.G0 = y + 16
	goto an
t:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+776))
	aH = e1 + bi*20
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = eT
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(aH))) = 0
	T = J + 2
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = T
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+1116))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+772))
	if T != e3 {
		goto u
	}
	aI = b + 772
	e4 = m.G0
	A = e4 - 16
	m.G0 = A
	bl = 4
	cH = *(*int32)(unsafe.Add(a, uint32(aI)))
	e5 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	cI = cH << 1
	if uint32(bl) < uint32(cI) {
		goto ao
	}
	bm = bl
ap:
	Fn11030(m, A+bl, cH, e5, bm, 4, 20)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if e6 != 1 {
		goto aq
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn8633(m, e7, e8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	goto t
ak:
	bk = cF
	goto al
am:
	e0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bk
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = e0
	m.G0 = z + 16
	goto ar
u:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+776))
	aJ = fa + T*20
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = e2
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = cJ
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 0
	aK = J + 3
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = T
	fb = *(*int32)(unsafe.Add(a, uint32(b)+772))
	if aK != fb {
		goto v
	}
	aL = b + 772
	fc = m.G0
	B = fc - 16
	m.G0 = B
	bn = 4
	cK = *(*int32)(unsafe.Add(a, uint32(aL)))
	fd = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cL = cK << 1
	if uint32(bn) < uint32(cL) {
		goto as
	}
	bo = bn
at:
	Fn11030(m, B+bn, cK, fd, bo, 4, 20)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if fe != 1 {
		goto au
	}
	ff = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn8633(m, ff, fg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	goto u
ao:
	bm = cI
	goto ap
aq:
	e9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bm
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = e9
	m.G0 = A + 16
	goto av
v:
	c = b + 772
	fi = *(*int32)(unsafe.Add(a, uint32(b)+776))
	aM = fi + aK*20
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = cM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = cM
	*(*int64)(unsafe.Add(a, uint32(aM))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = J + 4
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = aK
	C = b + 72
	cN = b + 336
	fj = m.G0
	e = fj - 32
	m.G0 = e
	fk = *(*int32)(unsafe.Add(a, uint32(cN)+784))
	fl = *(*int32)(unsafe.Add(a, uint32(cN)+780))
	Fn11104(m, e+8, c, fl, 1)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fm == -1 {
		goto aw
	}
	gG = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = gI
w:
	m.G0 = e + 32
	cO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cO == -1 {
		goto ax
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gN
	R = cO
b:
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if f9 != 0 {
		ga = *(*int32)(unsafe.Add(a, uint32(b)+740))
		Fn12726(m, ga)
		a = m.M
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if !(gb < 1) {
		gc = *(*int32)(unsafe.Add(a, uint32(b)+676))
		Fn12726(m, gc)
		a = m.M
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+692))
	if dU == -1 {
		goto ay
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+696))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+700))
	if dW == 0 {
		goto az
	}
	a0 = dV
	dX = dW
aA:
	gd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if gd != 0 {
		ge = *(*int32)(unsafe.Add(a, uint32(a0+4)))
		Fn12726(m, ge)
		a = m.M
	}
	dY = dX + -1
	if dY != 0 {
		a0 = a0 + 12
		dX = dY
		goto aA
	}
az:
	if dU != 0 {
		Fn12726(m, dV)
		a = m.M
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if gf != 0 {
		gg = *(*int32)(unsafe.Add(a, uint32(b)+708))
		Fn12726(m, gg)
		a = m.M
	}
ay:
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	if gh == 0 {
		goto aB
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn12725(m, gi)
	a = m.M
aB:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gj == 0 {
		goto aC
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn12725(m, gk)
	a = m.M
aC:
	gl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if gl == 0 {
		goto aD
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn12725(m, gm)
	a = m.M
aD:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gn == 0 {
		goto aE
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Fn12725(m, gp)
	a = m.M
aE:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if gq == 0 {
		goto aF
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	Fn12725(m, gr)
	a = m.M
aF:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if a1 == 0 {
		goto x
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = dZ + -1
	if dZ != 1 {
		goto x
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn11041(m, a1, gs)
	a = m.M
x:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d7
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d6
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d7
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f8
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
aG:
	m.G0 = b + 1392
	return
as:
	bo = cL
	goto at
au:
	fh = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bo
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = fh
	m.G0 = B + 16
	goto v
aw:
	Fn11104(m, e+8, c, fk, 1)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fn != -1 {
		gJ = *(*int64)(unsafe.Add(a, uint32(e)+24))
		*(*int64)(unsafe.Add(a, uint32(C)+16)) = gJ
		gK = *(*int64)(unsafe.Add(a, uint32(e)+16))
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = gK
		gL = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(C))) = gL
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = -1
	goto w
y:
	g5 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+772))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+780))
	base.MemoryCopy(m, l0+32, b+800, int32(328))
	gu = *(*int32)(unsafe.Add(a, uint32(i)+368))
	if gu == 0 {
		goto aH
	}
	gv = *(*int32)(unsafe.Add(a, uint32(i)+372))
	Fn12725(m, gv)
	a = m.M
aH:
	gw = *(*int32)(unsafe.Add(a, uint32(i)+304))
	if gw < 1 {
		goto aI
	}
	gx = *(*int32)(unsafe.Add(a, uint32(i)+308))
	Fn12725(m, gx)
	a = m.M
aI:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+324))
	if d0 == -1 {
		goto z
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+328))
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+332))
	if d2 == 0 {
		goto aJ
	}
	d3 = d2
	a2 = d1
aK:
	gy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if gy == 0 {
		goto aL
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	Fn12725(m, gz)
	a = m.M
aL:
	d4 = d3 + -1
	if d4 != 0 {
		d3 = d4
		a2 = a2 + 12
		goto aK
	}
aJ:
	if d0 == 0 {
		goto aM
	}
	Fn12725(m, d1)
	a = m.M
aM:
	gA = *(*int32)(unsafe.Add(a, uint32(i)+336))
	if gA == 0 {
		goto z
	}
	gB = *(*int32)(unsafe.Add(a, uint32(i)+340))
	Fn12725(m, gB)
	a = m.M
z:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d9
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d8
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gt
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto aG
ax:
	U = 0
	cP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(cP) <= uint32(U) {
		goto aN
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = cQ + 0
	fo = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if fo != 0 {
		goto aO
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bp)))
	if fp != 0 {
		goto aP
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bq = 0
	br = cR
	bt = cR * 9
	bu = bq
	bw = bq
	D = br
	bs = bt
	V = bu
	bv = bw
aQ:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D != fq {
		goto aR
	}
	Fn11102(m, b+784)
	a = m.M
aR:
	cS = 1
	bx = D + cS
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx
	cT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = cT + bs
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(bv)
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(by+5))) = cU
	*(*int32)(unsafe.Add(a, uint32(by+cS))) = U
	if V == cU {
		goto aS
	}
	if uint32(D) < uint32(V) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cT+V*9)+5)) = D
aU:
	cW = 255
	bz = bv&cW + 1
	if bz&cW == bz {
		br = bx
		bt = bs + 9
		bu = D
		bw = bz
		D = br
		bs = bt
		V = bu
		bv = bw
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b+72))) = -1
	cX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cX != -1 {
		goto aV
	}
	Fn12047(m, b+72, b+336, l2, l3)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cY == -1 {
		goto aW
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gP
	R = cY
	goto b
aN:
	Fn8611(m, U, cP, 19622940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn11007(m, cQ+4, 19622956, 55, 19622984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Fn11007(m, bp, 19623000, 65, 19623032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(fr+bq))) = D
	goto aU
aT:
	Fn8611(m, V, bx, 19623048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(U) < uint32(cV) {
		goto aX
	}
	Fn8611(m, U, cV, 19623064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g4
	R = cX
	goto b
aW:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+772))
	W = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if uint32(fs) <= uint32(W) {
		goto aY
	}
	cZ = b + 32
	X = 4
	c0 = 20
	c1 = 0
	ft = m.G0
	Y = ft - 16
	m.G0 = Y
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(bA) < uint32(W) {
		goto aZ
	}
	if bA != 0 {
		goto a0
	}
	Z = -1
	aa = c1
c:
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(cZ))) = Z
	m.G0 = Y + 16
	bF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bF != -1 {
		goto W
	}
aY:
	bG = 0
	fv = m.G0
	aO = fv - 16
	m.G0 = aO
	base.MemoryFill(m, b+72, bG, int32(256))
	ab = bG
	aP = bG
a1:
	c4 = b + 336 + int32(uint32(ab)>>3)&16
	gQ = *(*int64)(unsafe.Add(a, uint32(c4)))
	gR = *(*int64)(unsafe.Add(a, uint32(c4)+8))
	Fn12733(m, aO, gQ, gR, ab&127)
	a = m.M
	gS = *(*int64)(unsafe.Add(a, uint32(aO)))
	if gS&1 == 0 {
		bH = aP
		goto a2
	}
	c5 = 255
	if aP&c5 == c5 {
		goto a3
	}
	bH = aP + 1
a2:
	*(*uint8)(unsafe.Add(a, uint32(b+73+ab))) = uint8(bH)
	c6 = ab + 1
	if c6 != 255 {
		ab = c6
		aP = bH
		goto a1
	}
	m.G0 = aO + 16
	ac = b + 72
	base.MemoryCopy(m, b+844, ac, int32(256))
	s = b + 336
	fw = m.G0
	E = fw - 32
	m.G0 = E
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+780))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+444))
	if uint32(aR) <= uint32(aQ) {
		goto a4
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)+784))
	if uint32(aR) <= uint32(F) {
		goto a5
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+440))
	c8 = 20
	ad = *(*int32)(unsafe.Add(a, uint32(c7+F*c8)))
	aS = *(*int32)(unsafe.Add(a, uint32(c7+aQ*c8)))
	if aS == 0 {
		dh = ad
		goto A
	}
	if ad == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)+456))
	if uint32(K) <= uint32(aS) {
		dg = aS
		goto B
	}
	if uint32(K) <= uint32(ad) {
		df = ad
		goto a6
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+452))
	da = ad
	db = aS
a7:
	dc = 9
	dd = c9 + da*dc
	de = c9 + db*dc
	fx = *(*int32)(unsafe.Add(a, uint32(de)+1))
	*(*int32)(unsafe.Add(a, uint32(dd)+1)) = fx
	ae = *(*int32)(unsafe.Add(a, uint32(dd)+5))
	aT = *(*int32)(unsafe.Add(a, uint32(de)+5))
	if aT == 0 {
		dh = ae
		goto A
	}
	if ae == 0 {
		goto j
	}
	if uint32(K) <= uint32(aT) {
		dg = aT
		goto B
	}
	if uint32(ae) < uint32(K) {
		da = ae
		db = aT
		goto a7
	}
	df = ae
a6:
	Fn8611(m, df, K, 19622264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bD
	Z = -1
	aa = bE
	goto c
aZ:
	Fn8594(m, 19771872, 73, 19771908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if W == 0 {
		Fn12725(m, aN)
		a = m.M
		bD = X
		bE = c1
		goto k
	}
	g = c0 * W
	if uint32(X) <= uint32(g) {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 0
	fu = Fn12730(m, Y+12, 4, g)
	a = m.M
	if fu != 0 {
		Z = X
		aa = g
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if bB == 0 {
		Z = X
		aa = g
		goto c
	}
	c2 = bA * c0
	if uint32(c2) < uint32(g) {
		goto a9
	}
	bC = g
ba:
	if bC == 0 {
		goto bb
	}
	base.MemoryCopy(m, bB, aN, bC)
bb:
	Fn12725(m, aN)
	a = m.M
	bD = bB
	bE = g
	goto k
a8:
	c3 = Fn12728(m, aN, g)
	a = m.M
	if c3 != 0 {
		bD = c3
		bE = g
		goto k
	}
	Z = X
	aa = g
	goto c
a9:
	bC = c2
	goto ba
a3:
	Fn8624(m, 19622024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dj == -1 {
		goto bd
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gX
	R = dj
	goto b
be:
	Fn11107(m, E+8, b+772, aQ, F)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if fy == -1 {
		goto bf
	}
	gT = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(ac))) = gV
bg:
	m.G0 = E + 32
	goto bc
j:
	Fn8672(m, 19779544, 40, 19622280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if dh == 0 {
		goto be
	}
	goto j
B:
	Fn8611(m, dg, K, 19622248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn8611(m, aQ, aR, 19623128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn8611(m, F, aR, 19623128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn8611(m, F, di, 19622232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	di = *(*int32)(unsafe.Add(a, uint32(s)+444))
	if uint32(di) <= uint32(F) {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = -1
	fz = *(*int32)(unsafe.Add(a, uint32(s)+440))
	*(*int32)(unsafe.Add(a, uint32(fz+F*20)+12)) = 0
	goto bg
bd:
	af = b + 336
	ag = *(*int32)(unsafe.Add(a, uint32(af)+780))
	dk = *(*int32)(unsafe.Add(a, uint32(af)+444))
	if uint32(dk) <= uint32(ag) {
		goto bi
	}
	fA = *(*int32)(unsafe.Add(a, uint32(af)+440))
	ah = *(*int32)(unsafe.Add(a, uint32(fA+ag*20)))
	if ah == 0 {
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(af)+456))
	if uint32(ai) <= uint32(ah) {
		dn = ah
		goto D
	}
	bI = *(*int32)(unsafe.Add(a, uint32(af)+452))
	dl = bI + ah*9
	fB = *(*int32)(unsafe.Add(a, uint32(dl)+1))
	if fB != 1 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(dl)+1)) = ag
bj:
	aj = ah
E:
	if uint32(ai) <= uint32(aj) {
		goto bk
	}
	L = *(*int32)(unsafe.Add(a, uint32(bI+aj*9)+5))
	if L == 0 {
		goto C
	}
	if uint32(ai) <= uint32(L) {
		dn = L
		goto D
	}
	dm = bI + L*9
	fC = *(*int32)(unsafe.Add(a, uint32(dm)+1))
	if fC != 1 {
		aj = L
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(dm)+1)) = ag
	aj = L
	goto E
bl:
	Fn11115(m, b+72, b+336)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if do == -1 {
		goto bm
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gZ
	R = do
	goto b
D:
	Fn8611(m, dn, ai, 19622296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	goto bl
bk:
	Fn8611(m, aj, ai, 19623144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn8611(m, ag, dk, 19623128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn11105(m, b+72, b+336)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dp != -1 {
		g0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = g0
		g1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = g1
		R = dp
		goto b
	}
	t = b + 336
	G = *(*int32)(unsafe.Add(a, uint32(t)+780))
	dq = *(*int32)(unsafe.Add(a, uint32(t)+444))
	if uint32(dq) <= uint32(G) {
		goto bn
	}
	fD = *(*int32)(unsafe.Add(a, uint32(t)+432))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+4)))
	if fE == 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(t)+440))
	bJ = fF + G*20
	fG = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if fG == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(bJ)))
	N = *(*int32)(unsafe.Add(a, uint32(t)+452))
	u = *(*int32)(unsafe.Add(a, uint32(t)+456))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if bK != 0 {
		goto bo
	}
	if h == 0 {
		goto a
	}
	if uint32(u) <= uint32(h) {
		aU = h
		goto d
	}
	dr = N + h*9
	fH = *(*int32)(unsafe.Add(a, uint32(dr)+1))
	if fH != G {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(dr)+1)) = 0
bp:
	ak = h
F:
	if uint32(u) <= uint32(ak) {
		dy = ak
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(N+ak*9)+5))
	if O == 0 {
		goto a
	}
	if uint32(u) <= uint32(O) {
		aU = O
		goto d
	}
	ds = N + O*9
	fI = *(*int32)(unsafe.Add(a, uint32(ds)+1))
	if fI != G {
		ak = O
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ds)+1)) = 0
	ak = O
	goto F
bq:
	Fn11116(m, b+336)
	a = m.M
	i = b + 368
	Fn11034(m, b+72, i)
	a = m.M
	dA = b + 832
	bR = *(*int32)(unsafe.Add(a, uint32(b)+832))
	if bR == 0 {
		goto H
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = dB + -1
	if dB != 1 {
		goto H
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+832))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+836))
	Fn11041(m, fQ, fR)
	a = m.M
H:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(dA))) = g2
	fS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(dA)+8)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(b)+832))
	if fT != 0 {
		goto br
	}
	dC = 776
bs:
	fU = *(*int32)(unsafe.Add(a, uint32(b+336+dC)))
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(b)+784))
	al = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if uint32(fV) <= uint32(al) {
		goto bt
	}
	dD = b + 24
	am = 1
	dE = 9
	dF = 0
	fW = m.G0
	an = fW - 16
	m.G0 = an
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(bS) < uint32(al) {
		goto bu
	}
	if bS != 0 {
		goto bv
	}
	ao = -1
	ap = dF
e:
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(dD))) = ao
	m.G0 = an + 16
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bX != -1 {
		goto U
	}
bt:
	fY = *(*int32)(unsafe.Add(a, uint32(b)+796))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+804))
	if uint32(fY) <= uint32(aq) {
		goto bw
	}
	dI = 16
	dJ = b + dI
	H = 4
	dK = 0
	fZ = m.G0
	ar = fZ - dI
	m.G0 = ar
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(bY) < uint32(aq) {
		goto bx
	}
	if bY != 0 {
		goto by
	}
	as = -1
	at = dK
f:
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(dJ))) = as
	m.G0 = ar + 16
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if b3 != -1 {
		goto S
	}
bw:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+808))
	au = *(*int32)(unsafe.Add(a, uint32(b)+816))
	if uint32(f1) <= uint32(au) {
		goto bz
	}
	b4 = 8
	dN = b + b4
	av = 4
	dO = 0
	f2 = m.G0
	aw = f2 - 16
	m.G0 = aw
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(b5) < uint32(au) {
		goto bA
	}
	if b5 != 0 {
		goto bB
	}
	ax = -1
	ay = dO
g:
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(dN))) = ax
	m.G0 = aw + 16
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ca != -1 {
		goto Q
	}
bz:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+820))
	az = *(*int32)(unsafe.Add(a, uint32(b)+828))
	if uint32(f4) <= uint32(az) {
		goto y
	}
	aY = b + 820
	I = 4
	dR = 0
	f5 = m.G0
	aA = f5 - 16
	m.G0 = aA
	cb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(cb) < uint32(az) {
		goto bC
	}
	if cb != 0 {
		goto bD
	}
	aB = -1
	aC = dR
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	m.G0 = aA + 16
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	if cg == -1 {
		goto y
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cg == 0 {
		goto bE
	}
	Fn8571(m, cg, f7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8611(m, dz, bL, 19622344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto bq
G:
	Fn8611(m, dy, u, 19623144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8611(m, aU, u, 19622328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bO = du
	P = h
	dw = dv
K:
	switch bO {
	case 0:
		goto bF
	default:
	}
	if uint32(u) <= uint32(P) {
		dy = P
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(N+P*9)+5))
	if Q == 0 {
		goto a
	}
	if uint32(u) <= uint32(Q) {
		aU = Q
		goto d
	}
	bP = N + Q*9
	fN = *(*int32)(unsafe.Add(a, uint32(bP)+1))
	if fN == G {
		goto bG
	}
	dx = Q
bH:
	bO = 1
	P = dx
	goto K
bI:
	du = 1
	dv = 0
	goto J
bn:
	Fn8611(m, G, dq, 19622312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	if h == 0 {
		goto a
	}
	if uint32(u) <= uint32(h) {
		aU = h
		goto d
	}
	dt = b + 844
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+464))
	bL = *(*int32)(unsafe.Add(a, uint32(t)+468))
	bM = N + h*9
	fK = *(*int32)(unsafe.Add(a, uint32(bM)+1))
	if fK != G {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+1)) = 0
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(dt+fL))))
	bN = bK + fM
	if uint32(bL) <= uint32(bN) {
		dz = bN
		goto I
	}
	du = 0
	dv = bN
	goto J
bG:
	*(*int32)(unsafe.Add(a, uint32(bP)+1)) = 0
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(dt+fO))))
	bQ = bK + fP
	if uint32(bL) <= uint32(bQ) {
		dz = bQ
		goto I
	}
	bO = 0
	P = Q
	dw = bQ
	goto K
bF:
	*(*int32)(unsafe.Add(a, uint32(fJ+dw<<2))) = 0
	dx = P
	goto bH
br:
	dC = 784
	goto bs
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bV
	ao = -1
	ap = bW
	goto e
bu:
	Fn8594(m, 19771872, 73, 19771908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if al == 0 {
		Fn12725(m, aV)
		a = m.M
		bV = am
		bW = dF
		goto l
	}
	j = dE * al
	if uint32(am) <= uint32(j) {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 0
	fX = Fn12730(m, an+12, 4, j)
	a = m.M
	if fX != 0 {
		ao = am
		ap = j
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if bT == 0 {
		ao = am
		ap = j
		goto e
	}
	dG = bS * dE
	if uint32(dG) < uint32(j) {
		goto bK
	}
	bU = j
bL:
	if bU == 0 {
		goto bM
	}
	base.MemoryCopy(m, bT, aV, bU)
bM:
	Fn12725(m, aV)
	a = m.M
	bV = bT
	bW = j
	goto l
bJ:
	dH = Fn12728(m, aV, j)
	a = m.M
	if dH != 0 {
		bV = dH
		bW = j
		goto l
	}
	ao = am
	ap = j
	goto e
bK:
	bU = dG
	goto bL
m:
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = b1
	as = -1
	at = b2
	goto f
bx:
	Fn8594(m, 19771872, 73, 19771908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	aW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aq == 0 {
		Fn12725(m, aW)
		a = m.M
		b1 = H
		b2 = dK
		goto m
	}
	k = H * aq
	if uint32(H) <= uint32(k) {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 0
	f0 = Fn12730(m, ar+12, 4, k)
	a = m.M
	if f0 != 0 {
		as = H
		at = k
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bZ == 0 {
		as = H
		at = k
		goto f
	}
	dL = bY * H
	if uint32(dL) < uint32(k) {
		goto bO
	}
	b0 = k
bP:
	if b0 == 0 {
		goto bQ
	}
	base.MemoryCopy(m, bZ, aW, b0)
bQ:
	Fn12725(m, aW)
	a = m.M
	b1 = bZ
	b2 = k
	goto m
bN:
	dM = Fn12728(m, aW, k)
	a = m.M
	if dM != 0 {
		b1 = dM
		b2 = k
		goto m
	}
	as = H
	at = k
	goto f
bO:
	b0 = dL
	goto bP
n:
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b8
	ax = -1
	ay = b9
	goto g
bA:
	Fn8594(m, 19771872, 73, 19771908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if au == 0 {
		Fn12725(m, aX)
		a = m.M
		b8 = av
		b9 = dO
		goto n
	}
	l = b4 * au
	if uint32(av) <= uint32(l) {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 0
	f3 = Fn12730(m, aw+12, 4, l)
	a = m.M
	if f3 != 0 {
		ax = av
		ay = l
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if b6 == 0 {
		ax = av
		ay = l
		goto g
	}
	dP = b5 * b4
	if uint32(dP) < uint32(l) {
		goto bS
	}
	b7 = l
bT:
	if b7 == 0 {
		goto bU
	}
	base.MemoryCopy(m, b6, aX, b7)
bU:
	Fn12725(m, aX)
	a = m.M
	b8 = b6
	b9 = l
	goto n
bR:
	dQ = Fn12728(m, aX, l)
	a = m.M
	if dQ != 0 {
		b8 = dQ
		b9 = l
		goto n
	}
	ax = av
	ay = l
	goto g
bS:
	b7 = dP
	goto bT
o:
	*(*int32)(unsafe.Add(a, uint32(aY))) = az
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ce
	aB = -1
	aC = cf
	goto h
bC:
	Fn8594(m, 19771872, 73, 19771908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if az == 0 {
		Fn12725(m, aZ)
		a = m.M
		ce = I
		cf = dR
		goto o
	}
	n = I * az
	if uint32(I) <= uint32(n) {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = 0
	f6 = Fn12730(m, aA+12, 4, n)
	a = m.M
	if f6 != 0 {
		aB = I
		aC = n
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if cc == 0 {
		aB = I
		aC = n
		goto h
	}
	dS = cb * I
	if uint32(dS) < uint32(n) {
		goto bW
	}
	cd = n
bX:
	if cd == 0 {
		goto bY
	}
	base.MemoryCopy(m, cc, aZ, cd)
bY:
	Fn12725(m, aZ)
	a = m.M
	ce = cc
	cf = n
	goto o
bV:
	dT = Fn12728(m, aZ, n)
	a = m.M
	if dT != 0 {
		ce = dT
		cf = n
		goto o
	}
	aB = I
	aC = n
	goto h
bW:
	cd = dS
	goto bX
bE:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12162(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bu, b, f, bv, L, bw, ad, ay, N, az, aA, bx, aB, aC, by, bz int32
	var bA, bB, aD, bC, aE, aF, bD, aG, aH, bE, c, bF, x, C, ae, bG int32
	var h, bH, O, D, bI, aI, af, bJ, aJ, bK, P, bL, bM, aK, y, aL int32
	var z, aM, ag, bN, aN, aO, aP, ah, aQ, ai, i, aj, bO, aR, bP, Q int32
	var bQ, o, bR, j, p, R, bS, bT, ak, aS, aT, bU, al, q, bV, am int32
	var bW, aU, aV, r, bX, k, s, S, bY, bZ, an, aW, aX, b0, ao, t int32
	var b1, ap, b2, aY, aZ, g, b3, T, b4, aq, a0, U, a1, a2, b5, a3 int32
	var a4, b6, b7, b8, b9, a5, ca, a6, a7, cb, a8, a9, A, ba, bb, V int32
	var cc, cd, d, l, ar, u, bc, bd, E, W, as, be, ce, cf, cg, bf int32
	var ch, ci, at, bg, cj, ck, F, X, bh, cl, cm, cn, bi, co, e, n int32
	var v, bj, bk, G, Y, au, bl, cp, cq, cr, bm, cs, ct, av, bn, cu int32
	var cv, cw, H, aw, cx, I, J, K, B, w, bo, Z, cy, cz, aa, ax int32
	var bp, cA, cB, bq, ab, br, cC, cD, cE, bs, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH int64
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int64
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int64
	var eu, bt, ac, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	_, _ = bA, b8
	bu = m.G0
	b = bu - 320
	m.G0 = b
	f = b + 200
	bv = Fn11568(m, l1)
	a = m.M
	if bv != 92 {
		goto w
	}
	Fn11570(m, f, l1)
	a = m.M
x:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b))) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	aF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aF == -1 {
		goto y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+260))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = b + 320
	return
w:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = *(*int32)(unsafe.Add(a, uint32(L)+80))
	ad = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(ad) {
		goto z
	}
	N = 1
l:
	az = N + bw
	if uint32(az) < uint32(N) {
		goto A
	}
	aA = *(*int32)(unsafe.Add(a, uint32(L)+88))
	if aA == -1 {
		goto B
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)+84))
	aB = Fn11568(m, l1)
	a = m.M
	aC = L + 80
	by = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = by
	cG = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = cG
	bz = Fn11568(m, l1)
	a = m.M
	bA = Fn11569(m, l1)
	a = m.M
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bB)
	aD = 1
	bC = base.B2i32(aB == 10)
	if aB == 10 {
		goto C
	}
	aE = aA + aD
D:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bx + bC
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(f))) = -9223372023969873921
	goto x
z:
	if !(2048 <= uint32(ad)) {
		N = 2
		goto l
	}
	if uint32(ad) < 65536 {
		goto E
	}
	ay = 4
F:
	N = ay
	goto l
E:
	ay = 3
	goto F
B:
	Fn8624(m, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8624(m, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aE = aD
	goto D
y:
	aG = b + 120
	cV = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c1
	Fn11567(m, l1)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aH)+80))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bE == c {
		goto G
	}
	bF = m.G0
	x = bF - 16
	m.G0 = x
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(bG)+80))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	if h == 0 {
		goto g
	}
	if uint32(h) < uint32(C) {
		goto H
	}
	if h == C {
		goto g
	}
I:
	Fn8634(m, ae, C, h, C, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if 2147483649 < uint32(ab) {
		goto a
	}
	if ab < 0 {
		goto J
	}
	br = 2
K:
	switch br {
	case 0:
		goto a
	case 1:
		goto L
	default:
	}
	if ab != 0 {
		cC = *(*int32)(unsafe.Add(a, uint32(b)+116))
		Fn12726(m, cC)
		a = m.M
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cD == 0 {
		goto a
	}
	bs = b + 128
M:
	cF = *(*int32)(unsafe.Add(a, uint32(bs)))
	Fn12726(m, cF)
	a = m.M
	goto a
m:
	Fn12726(m, bq)
	a = m.M
	goto a
N:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cA
	ey = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = eD
	cB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cB
	eE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = eG
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	goto a
i:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+140))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+132))
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if 2147483649 < uint32(w) {
		goto P
	}
	bo = 4
Q:
	switch bo {
	case 0:
		goto R
	default:
	case 3:
		goto S
	case 4:
		goto T
	}
	if c != 0 {
		goto U
	}
	ax = 1
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	if 2147483649 < uint32(w) {
		goto a
	}
	if w < 0 {
		goto V
	}
	bp = 2
W:
	switch bp {
	case 0:
		goto a
	case 1:
		goto X
	default:
	}
	if w != 0 {
		Fn12726(m, B)
		a = m.M
	}
	if J == 0 {
		goto a
	}
	bq = I
	goto m
Y:
	g = b + 200
	b3 = Fn11568(m, l1)
	a = m.M
	if b3 != 92 {
		goto Z
	}
	Fn11570(m, g, l1)
	a = m.M
aa:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+212))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dB
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if a7 == -1 {
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cb
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto h
G:
	r = b + 200
	bX = m.G0
	k = bX - 32
	m.G0 = k
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if 2147483647 <= uint32(S) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = S + 1
	bY = *(*int32)(unsafe.Add(a, uint32(s)+44))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+40))
	an = bY * 152
ad:
	if an == 0 {
		goto ae
	}
	aW = an + -152
	aX = bZ + aW
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if b0 == -2 {
		an = aW
		goto ad
	}
	ao = aX + 88
	dg = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = di
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 0 {
		goto af
	}
	aY = S
	aZ = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = aZ
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(r))) = 4
	dj = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+56)) = dl
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = aY
	m.G0 = k + 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dt
	goto h
ah:
	if P != 45 {
		goto i
	}
	bL = Fn12169(m, l1)
	a = m.M
	if bL == 93 {
		goto i
	}
	bM = Fn12169(m, l1)
	a = m.M
	if bM == 45 {
		goto i
	}
	aK = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+80))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aL == z {
		Q = aK
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(y)+84))
	bN = Fn11568(m, l1)
	a = m.M
	if bN != 10 {
		goto ai
	}
	if ag == -1 {
		goto aj
	}
	aN = 1
	aO = aN
	aP = ag + aN
ak:
	ah = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(ah) {
		goto al
	}
	ai = 1
o:
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(y)+84)) = aP
	i = ai + aL
	*(*int32)(unsafe.Add(a, uint32(y)+80)) = i
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i == 0 {
		goto j
	}
	if uint32(i) < uint32(z) {
		goto am
	}
	if i == z {
		goto j
	}
an:
	Fn8634(m, aj, z, i, z, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if h == C {
		goto ao
	}
	O = ae + h
	D = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if D <= -1 {
		goto ap
	}
	P = D & 255
k:
	m.G0 = x + 16
	goto ah
H:
	bH = int32(*(*int8)(unsafe.Add(a, uint32(ae+h))))
	if bH < -64 {
		goto I
	}
	goto g
aq:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(O)+3)))
	P = aJ<<6 | bK&63 | af<<18&1835008
	goto k
ao:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(x+4)
	Fn8594(m, 16778016, x+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	aI = bI & 63
	af = D & 31
	if !(4294967263 < uint32(D)) {
		P = af<<6 | aI
		goto k
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	aJ = aI<<6 | bJ&63
	if 4294967280 <= uint32(D) {
		goto aq
	}
	P = aJ | af<<12
	goto k
p:
	o = b + 200
	bR = m.G0
	j = bR - 32
	m.G0 = j
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if 2147483647 <= uint32(R) {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = R + 1
	bS = *(*int32)(unsafe.Add(a, uint32(p)+44))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+40))
	ak = bS * 152
as:
	if ak == 0 {
		goto at
	}
	aS = ak + -152
	aT = bT + aS
	bU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bU == -2 {
		ak = aS
		goto as
	}
	al = aT + 88
	c2 = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = c4
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q != 0 {
		goto au
	}
	aU = R
	aV = 1
av:
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(o))) = 4
	c5 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = c7
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = aU
	m.G0 = j + 32
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = df
	goto h
aw:
	if Q == 0 {
		goto p
	}
	Fn11567(m, l1)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(aH)+80))
	if bQ != c {
		goto Y
	}
	goto p
d:
	goto aw
aj:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if aM != -1 {
		aO = aM + 1
		aP = ag
		goto ak
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if !(2048 <= uint32(ah)) {
		ai = 2
		goto o
	}
	if uint32(ah) < 65536 {
		goto ax
	}
	aQ = 4
ay:
	ai = aQ
	goto o
ax:
	aQ = 3
	goto ay
j:
	if i == z {
		Q = aK
		goto d
	}
	aR = 1
	bP = int32(*(*int8)(unsafe.Add(a, uint32(aj+i))))
	if -1 < bP {
		Q = aR
		goto d
	}
	Q = aR
	goto d
am:
	bO = int32(*(*int8)(unsafe.Add(a, uint32(aj+i))))
	if bO < -64 {
		goto an
	}
	goto j
az:
	Fn8633(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = R
	Fn8594(m, 19779796, 59, 19779828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn11168(m, 19779780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = Fn12722(m, q)
	a = m.M
	if am == 0 {
		goto az
	}
	if q == 0 {
		goto aA
	}
	base.MemoryCopy(m, am, bV, q)
aA:
	bW = *(*int32)(unsafe.Add(a, uint32(p)+32))
	aU = bW + -1
	aV = am
	goto av
aB:
	Fn8633(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = S
	Fn8594(m, 19779796, 59, 19779828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn11168(m, 19779780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = Fn12722(m, t)
	a = m.M
	if ap == 0 {
		goto aB
	}
	if t == 0 {
		goto aC
	}
	base.MemoryCopy(m, ap, b1, t)
aC:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aY = b2 + -1
	aZ = ap
	goto ag
Z:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+80))
	aq = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(aq) {
		goto aD
	}
	U = 1
q:
	a1 = U + b4
	if uint32(a1) < uint32(U) {
		goto aE
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(T)+88))
	if a2 == -1 {
		goto aF
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(T)+84))
	a3 = Fn11568(m, l1)
	a = m.M
	a4 = T + 80
	b6 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b6
	du = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = du
	b7 = Fn11568(m, l1)
	a = m.M
	b8 = Fn11569(m, l1)
	a = m.M
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(b9)
	a5 = 1
	ca = base.B2i32(a3 == 10)
	if a3 == 10 {
		goto aG
	}
	a6 = a2 + a5
aH:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = a6
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b5 + ca
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(g))) = -9223372023969873921
	goto aa
aD:
	if !(2048 <= uint32(aq)) {
		U = 2
		goto q
	}
	if uint32(aq) < 65536 {
		goto aI
	}
	a0 = 4
aJ:
	U = a0
	goto q
aI:
	a0 = 3
	goto aJ
aF:
	Fn8624(m, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn8624(m, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	a6 = a5
	goto aH
ab:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dP
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if 2147483649 < uint32(a8) {
		goto aK
	}
	a9 = 4
aL:
	switch a9 {
	default:
		A = aG
	case 1:
		goto aM
	case 2:
		goto aN
	case 3:
		goto aO
	case 4:
		goto aP
	}
e:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if 2147483649 < uint32(ba) {
		goto aQ
	}
	bb = 4
aR:
	switch bb {
	default:
		V = b + 272
	case 1, 2, 3:
		goto aS
	case 4:
		goto aT
	}
r:
	cc = *(*int32)(unsafe.Add(a, uint32(V)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	dQ = *(*int64)(unsafe.Add(a, uint32(V)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dR
	cd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cd
	d = b + 200
	l = b + 112
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if u != -2147483646 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	dS = *(*int64)(unsafe.Add(a, uint32(l)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = dV
b:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d1
	ci = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ci
	at = *(*int32)(unsafe.Add(a, uint32(b)+204))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bg == -1 {
		goto aV
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cj
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d4
	ck = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ck
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d7
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	F = b + 264
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 2147483649 < uint32(X) {
		goto f
	}
	if X < 0 {
		goto aW
	}
	bh = 2
aX:
	switch bh {
	case 0:
		goto f
	case 1:
		goto aY
	default:
	}
	if X == 0 {
		goto aZ
	}
	cl = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn12725(m, cl)
	a = m.M
aZ:
	cm = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cm == 0 {
		goto f
	}
	bi = 16
a0:
	co = *(*int32)(unsafe.Add(a, uint32(F+bi)))
	Fn12725(m, co)
	a = m.M
f:
	goto a
aP:
	A = b + 140
	goto e
aO:
	A = b + 112 | 4
	goto e
aN:
	A = b + 112 | 4
	goto e
aM:
	A = b + 112 | 4
	goto e
aK:
	a9 = a8 + 2147483646
	goto aL
aT:
	V = b + 292
	goto r
aS:
	V = b + 268
	goto r
aQ:
	bb = ba + 2147483646
	goto aR
aU:
	bc = b + 120
	if 2147483649 < uint32(u) {
		goto a1
	}
	bd = 4
a2:
	switch bd {
	default:
		E = bc
	case 1, 2, 3:
		goto a3
	case 4:
		goto a4
	}
s:
	if c != 0 {
		goto a5
	}
	as = 1
t:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	dW = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dY
	if 2147483649 < uint32(u) {
		goto b
	}
	if u < 0 {
		goto a6
	}
	be = 2
a7:
	switch be {
	case 0:
		goto b
	case 1:
		goto a8
	default:
	}
	if u == 0 {
		goto a9
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn12725(m, ce)
	a = m.M
a9:
	cf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cf == 0 {
		goto b
	}
	bf = b + 128
ba:
	ch = *(*int32)(unsafe.Add(a, uint32(bf)))
	Fn12725(m, ch)
	a = m.M
	goto b
a3:
	E = b + 116
	goto s
a4:
	E = b + 140
	goto s
a1:
	bd = u + 2147483646
	goto a2
bb:
	Fn8633(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	W = Fn12722(m, c)
	a = m.M
	if W == 0 {
		goto bb
	}
	if c == 0 {
		as = W
		goto t
	}
	base.MemoryCopy(m, W, ar, c)
	as = W
	goto t
a8:
	cg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cg == 0 {
		goto b
	}
	bf = bc
	goto ba
a6:
	be = u ^ -2147483648
	goto a7
aV:
	e = b + 200
	n = b + 264
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v != -2147483646 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	d8 = *(*int64)(unsafe.Add(a, uint32(n)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(n)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(n)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(n)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = eb
c:
	ef = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eh
	ct = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ct
	av = *(*int32)(unsafe.Add(a, uint32(b)+204))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bn == -1 {
		goto bd
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cu
	ei = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+244))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ek
	cv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cv
	el = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = en
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
aY:
	cn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cn == 0 {
		goto f
	}
	bi = 8
	goto a0
aW:
	bh = X ^ -2147483648
	goto aX
bc:
	bj = b + 272
	if 2147483649 < uint32(v) {
		goto be
	}
	bk = 4
bf:
	switch bk {
	default:
		G = bj
	case 1, 2, 3:
		goto bg
	case 4:
		goto bh
	}
u:
	if c != 0 {
		goto bi
	}
	au = 1
v:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	ec = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ee
	if 2147483649 < uint32(v) {
		goto c
	}
	if v < 0 {
		goto bj
	}
	bl = 2
bk:
	switch bl {
	case 0:
		goto c
	case 1:
		goto bl
	default:
	}
	if v == 0 {
		goto bm
	}
	cp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn12725(m, cp)
	a = m.M
bm:
	cq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cq == 0 {
		goto c
	}
	bm = b + 280
bn:
	cs = *(*int32)(unsafe.Add(a, uint32(bm)))
	Fn12725(m, cs)
	a = m.M
	goto c
bg:
	G = b + 268
	goto u
bh:
	G = b + 292
	goto u
be:
	bk = v + 2147483646
	goto bf
bo:
	Fn8633(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Y = Fn12722(m, c)
	a = m.M
	if Y == 0 {
		goto bo
	}
	if c == 0 {
		au = Y
		goto v
	}
	base.MemoryCopy(m, Y, ar, c)
	au = Y
	goto v
bl:
	cr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cr == 0 {
		goto c
	}
	bm = bj
	goto bn
bj:
	bl = v ^ -2147483648
	goto bk
bd:
	eo = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eq
	cw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cw
	if uint32(at) <= uint32(av) {
		goto O
	}
	H = b + 200
	if c != 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = 4294967296
bq:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	er = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eu
	cx = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cx
	goto a
bp:
	aw = Fn12722(m, c)
	a = m.M
	if aw == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	if c == 0 {
		goto bs
	}
	base.MemoryCopy(m, aw, ar, c)
bs:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = c
	goto bq
br:
	Fn8633(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = Fn12723(m, c)
	a = m.M
	if aa == 0 {
		goto N
	}
	if c == 0 {
		ax = aa
		goto n
	}
	base.MemoryCopy(m, aa, cz, c)
	ax = aa
	goto n
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1114116
	Z = b + 140
	ev = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ex
	cy = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cy
	goto a
S:
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(bt)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1114117
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1114113
	goto a
P:
	bo = w + 2147483646
	goto Q
X:
	if B == 0 {
		goto a
	}
	bq = K
	goto m
V:
	bp = w ^ -2147483648
	goto W
L:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cE == 0 {
		goto a
	}
	bs = aG
	goto M
J:
	br = ab ^ -2147483648
	goto K
}
func Fn12175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, dj, b, d, b0, c, aI, e, bb, b1, bc, bd, be, dk, D, aa int32
	var bf, dl, f, dm, aJ, ab, dn, b2, bg, do, b3, dp, aK, dq, E, ac int32
	var bh, dr, g, ds, aL, ad, dt, b4, bi, du, b5, dv, aM, b6, x, dw int32
	var aN, bj, dx, dy, F, ae, bk, dz, h, dA, aO, af, dB, b7, bl, dC int32
	var b8, dD, ag, dE, dF, dG, G, ah, bm, dH, i, dI, aP, ai, dJ, b9 int32
	var bn, dK, ca, dL, H, cb, aQ, cc, cd, dM, dN, I, aj, bo, dO, j int32
	var dP, aR, ak, dQ, ce, bp, dR, cf, dS, al, dT, bq, cg, dU, dV, br int32
	var am, ch, dW, ci, cj, dX, ck, dY, aS, dZ, y, bs, cl, d0, cm, bt int32
	var d1, d2, d3, d4, d5, bu, J, d6, d7, d8, K, an, bv, d9, k, ea int32
	var aT, ao, eb, cn, bw, ec, co, ed, L, cp, aU, cq, cr, ee, ef, N int32
	var ap, bx, eg, l, eh, aV, aq, ei, cs, by, ej, ct, ek, ar, el, bz int32
	var z, em, aW, bA, en, cu, eo, cv, ep, n, cw, eq, er, O, as, bB int32
	var es, o, et, aX, at, eu, cx, bC, ev, cy, ew, P, cz, aY, cA, cB int32
	var ex, ey, Q, au, bD, ez, p, eA, aZ, av, eB, cC, bE, eC, cD, eD int32
	var aw, eE, eF, eG, R, ax, bF, eH, q, eI, a0, ay, eJ, cE, bG, eK int32
	var cF, eL, S, cG, a1, cH, cI, eM, eN, T, az, bH, eO, r, eP, a2 int32
	var aA, eQ, cJ, bI, eR, cK, eS, aB, eT, bJ, cL, bK, aC, eU, cM, bL int32
	var a3, eV, eW, cN, eX, a4, eY, A, bM, cO, eZ, cP, bN, e0, e1, e2 int32
	var e3, e4, bO, cQ, U, e5, e6, e7, e8, V, aD, bP, e9, s, fa, a5 int32
	var aE, fb, cR, bQ, fc, cS, fd, W, cT, a6, cU, cV, fe, ff, X, aF int32
	var bR, fg, t, fh, a7, aG, fi, cW, bS, fj, cX, fk, aH, bT, B, fl int32
	var a8, bU, fm, cY, fn, cZ, fo, u, c0, c1, c2, c3, c4, c5, Y, c6 int32
	var Z, c7, bV, fp, c8, c9, da, bW, db, bX, v, bY, fq, dc, fr, a9 int32
	var dd, C, fs, ba, bZ, ft, fu int32
	var de, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, fN, fO, df, fP, fQ, fR, dg, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, f0, f1, dh, di, f2, f3, f4 int64
	w = 0
	dj = m.G0
	b = dj - 160
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	de = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = de
	fv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fw
	c = d + 80
	aI = w
	e = w
	bb = 4
	b1 = w
	bc = w
	bd = w
	be = w
S:
	dk = m.G0
	D = dk - 16
	m.G0 = D
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(dl)+80))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	if f == 0 {
		goto c
	}
	if uint32(f) < uint32(aa) {
		goto T
	}
	if f == aa {
		goto c
	}
U:
	Fn8634(m, bf, aa, f, aa, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 160
	return
a:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ft == 0 {
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn12726(m, fu)
	a = m.M
	goto d
V:
	Fn8571(m, 1, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8571(m, 1, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dd
	di = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dd
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 0 {
		goto ae
	}
	bZ = 1
J:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f4
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = 15
	goto a
K:
	c4 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c4
	c5 = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c6 == Z {
		a9 = c5
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	fp = Fn11568(m, l1)
	a = m.M
	if fp != 10 {
		goto af
	}
	if bV == -1 {
		goto ag
	}
	c8 = 1
	c9 = c8
	da = bV + c8
ah:
	bW = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(bW) {
		goto ai
	}
	bX = 1
L:
	*(*int32)(unsafe.Add(a, uint32(Y)+88)) = c9
	*(*int32)(unsafe.Add(a, uint32(Y)+84)) = da
	v = bX + c6
	*(*int32)(unsafe.Add(a, uint32(Y)+80)) = v
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v == 0 {
		goto e
	}
	if uint32(v) < uint32(Z) {
		goto aj
	}
	if v == Z {
		goto e
	}
ak:
	Fn8634(m, bY, Z, v, Z, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	er = m.G0
	O = er - 16
	m.G0 = O
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(es)+80))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = o
	if o == 0 {
		goto f
	}
	if uint32(o) < uint32(as) {
		goto am
	}
	if o == as {
		goto f
	}
an:
	Fn8634(m, bB, as, o, as, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	Fn8571(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fR
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dg = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dg
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dg
	goto d
au:
	Fn8571(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dy = m.G0
	F = dy - 16
	m.G0 = F
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(dz)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = h
	if h == 0 {
		goto g
	}
	if uint32(h) < uint32(ae) {
		goto aw
	}
	if h == ae {
		goto g
	}
ax:
	Fn8634(m, bk, ae, h, ae, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	b6 = 1
	if b1&b6 == 0 {
		goto at
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		bj = b6
		goto N
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = Fn12723(m, x)
	a = m.M
	if aN == 0 {
		goto au
	}
	if x == 0 {
		bj = aN
		goto N
	}
	base.MemoryCopy(m, aN, dw, x)
	bj = aN
N:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dx
	fx = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fx
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = 12
	goto a
ay:
	if aK == 58 {
		goto M
	}
	dq = m.G0
	E = dq - 16
	m.G0 = E
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(dr)+80))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	if g == 0 {
		goto h
	}
	if uint32(g) < uint32(ac) {
		goto az
	}
	if g == ac {
		goto h
	}
aA:
	Fn8634(m, bh, ac, g, ac, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if f == aa {
		goto aB
	}
	aJ = bf + f
	ab = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	if ab <= -1 {
		goto aC
	}
	aK = ab & 255
i:
	m.G0 = D + 16
	goto ay
T:
	dm = int32(*(*int8)(unsafe.Add(a, uint32(bf+f))))
	if dm < -64 {
		goto U
	}
	goto c
aD:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+3)))
	aK = b3<<6 | dp&63 | bg<<18&1835008
	goto i
aB:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(D+4)
	Fn8594(m, 16778016, D+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	b2 = dn & 63
	bg = ab & 31
	if !(4294967263 < uint32(ab)) {
		aK = bg<<6 | b2
		goto i
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+2)))
	b3 = b2<<6 | do&63
	if 4294967280 <= uint32(ab) {
		goto aD
	}
	aK = b3 | bg<<12
	goto i
aE:
	if aM != 41 {
		goto av
	}
	goto M
h:
	if g == ac {
		goto aF
	}
	aL = bh + g
	ad = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	if ad <= -1 {
		goto aG
	}
	aM = ad & 255
j:
	m.G0 = E + 16
	goto aE
az:
	ds = int32(*(*int8)(unsafe.Add(a, uint32(bh+g))))
	if ds < -64 {
		goto aA
	}
	goto h
aH:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+3)))
	aM = b5<<6 | dv&63 | bi<<18&1835008
	goto j
aF:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(E+4)
	Fn8594(m, 16778016, E+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	b4 = dt & 63
	bi = ad & 31
	if !(4294967263 < uint32(ad)) {
		aM = bi<<6 | b4
		goto j
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+2)))
	b5 = b4<<6 | du&63
	if 4294967280 <= uint32(ad) {
		goto aH
	}
	aM = b5 | bi<<12
	goto j
aI:
	dE = base.B2i32(ag == 45)
	if ag == 45 {
		goto al
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	dG = m.G0
	G = dG - 16
	m.G0 = G
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(dH)+80))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	if i == 0 {
		goto k
	}
	if uint32(i) < uint32(ah) {
		goto aJ
	}
	if i == ah {
		goto k
	}
aK:
	Fn8634(m, bm, ah, i, ah, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if h == ae {
		goto aL
	}
	aO = bk + h
	af = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if af <= -1 {
		goto aM
	}
	ag = af & 255
l:
	m.G0 = F + 16
	goto aI
aw:
	dA = int32(*(*int8)(unsafe.Add(a, uint32(bk+h))))
	if dA < -64 {
		goto ax
	}
	goto g
aN:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+3)))
	ag = b8<<6 | dD&63 | bl<<18&1835008
	goto l
aL:
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(F+4)
	Fn8594(m, 16778016, F+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	b7 = dB & 63
	bl = af & 31
	if !(4294967263 < uint32(af)) {
		ag = bl<<6 | b7
		goto l
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	b8 = b7<<6 | dC&63
	if 4294967280 <= uint32(af) {
		goto aN
	}
	ag = b8 | bl<<12
	goto l
m:
	cc = aQ + dF
	if uint32(cc) < uint32(aQ) {
		goto as
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if cd == -1 {
		goto ar
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dN = m.G0
	I = dN - 16
	m.G0 = I
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(dO)+80))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	if j == 0 {
		goto n
	}
	if uint32(j) < uint32(aj) {
		goto aO
	}
	if j == aj {
		goto n
	}
aP:
	Fn8634(m, bo, aj, j, aj, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if 2048 <= uint32(H) {
		goto aR
	}
	aQ = 2
	goto m
aS:
	if 128 <= uint32(H) {
		goto aQ
	}
	aQ = 1
	goto m
k:
	if i == ah {
		goto aT
	}
	aP = bm + i
	ai = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if ai <= -1 {
		goto aU
	}
	H = ai & 255
o:
	m.G0 = G + 16
	goto aS
aJ:
	dI = int32(*(*int8)(unsafe.Add(a, uint32(bm+i))))
	if dI < -64 {
		goto aK
	}
	goto k
aV:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+3)))
	H = ca<<6 | dL&63 | bn<<18&1835008
	goto o
aT:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(G+4)
	Fn8594(m, 16778016, G+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	b9 = dJ & 63
	bn = ai & 31
	if !(4294967263 < uint32(ai)) {
		H = bn<<6 | b9
		goto o
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	ca = b9<<6 | dK&63
	if 4294967280 <= uint32(ai) {
		goto aV
	}
	H = ca | bn<<12
	goto o
aR:
	if uint32(H) < 65536 {
		goto aW
	}
	cb = 4
aX:
	aQ = cb
	goto m
aW:
	cb = 3
	goto aX
aY:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dT
	fy = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fy
	Fn12178(m, b+80, l1)
	a = m.M
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cg == -1 {
		goto aZ
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dU
	fz = *(*int64)(unsafe.Add(a, uint32(b)+133))
	*(*int64)(unsafe.Add(a, uint32(l0)+53)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+125))
	*(*int64)(unsafe.Add(a, uint32(l0)+45)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+117))
	*(*int64)(unsafe.Add(a, uint32(l0)+37)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+109))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+101))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+93))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+85))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = fF
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(l0))) = cg
	goto a
n:
	if j == aj {
		goto a0
	}
	aR = bo + j
	ak = int32(*(*int8)(unsafe.Add(a, uint32(aR))))
	if ak <= -1 {
		goto a1
	}
	al = ak & 255
p:
	m.G0 = I + 16
	goto aY
aO:
	dP = int32(*(*int8)(unsafe.Add(a, uint32(bo+j))))
	if dP < -64 {
		goto aP
	}
	goto n
a2:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+3)))
	al = cf<<6 | dS&63 | bp<<18&1835008
	goto p
a0:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(I+4)
	Fn8594(m, 16778016, I+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1)))
	ce = dQ & 63
	bp = ak & 31
	if !(4294967263 < uint32(ak)) {
		al = bp<<6 | ce
		goto p
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+2)))
	cf = ce<<6 | dR&63
	if 4294967280 <= uint32(ak) {
		goto a2
	}
	al = cf | bp<<12
	goto p
aZ:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fG
	dV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dV
	if e == 0 {
		goto a3
	}
	br = bb + 24
	am = 0
	ch = aI
a4:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if dW == bq&255 {
		goto a5
	}
	ci = ch + -28
	if ci != 0 {
		br = br + 28
		am = am + 1
		ch = ci
		goto a4
	}
a3:
	cj = 1
	dX = base.B2i32(al == 10)
	if al == 10 {
		goto a6
	}
	ck = cd + cj
a7:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != dY {
		bu = bb
		goto O
	}
	aS = b + 12
	dZ = m.G0
	y = dZ - 16
	m.G0 = y
	bs = 4
	cl = *(*int32)(unsafe.Add(a, uint32(aS)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cm = cl << 1
	if uint32(bs) < uint32(cm) {
		goto a8
	}
	bt = bs
a9:
	Fn12063(m, y+bs, cl, d0, bt, 4, 28)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if d1 != 1 {
		goto ba
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8633(m, d2, d3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	d8 = m.G0
	K = d8 - 16
	m.G0 = K
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(d9)+80))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = k
	if k == 0 {
		goto q
	}
	if uint32(k) < uint32(an) {
		goto bb
	}
	if k == an {
		goto q
	}
bc:
	Fn8634(m, bv, an, k, an, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ck = cj
	goto a7
O:
	J = bu + e*28
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = d6
	fH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(J))) = fH
	*(*uint8)(unsafe.Add(a, uint32(J)+24)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = ck
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = dM + dX
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cc
	c0 = bu
	c1 = bc
	c2 = bd
	c3 = be
	goto K
bd:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bu = d5
	goto O
a8:
	bt = cm
	goto a9
ba:
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bt
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = d4
	m.G0 = y + 16
	goto bd
r:
	cq = aU + d7
	if uint32(cq) < uint32(aU) {
		goto aq
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if cr == -1 {
		goto ap
	}
	ee = *(*int32)(unsafe.Add(a, uint32(d)+84))
	ef = m.G0
	N = ef - 16
	m.G0 = N
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(eg)+80))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = l
	if l == 0 {
		goto s
	}
	if uint32(l) < uint32(ap) {
		goto be
	}
	if l == ap {
		goto s
	}
bf:
	Fn8634(m, bx, ap, l, ap, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	if 2048 <= uint32(L) {
		goto bh
	}
	aU = 2
	goto r
bi:
	if 128 <= uint32(L) {
		goto bg
	}
	aU = 1
	goto r
q:
	if k == an {
		goto bj
	}
	aT = bv + k
	ao = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	if ao <= -1 {
		goto bk
	}
	L = ao & 255
t:
	m.G0 = K + 16
	goto bi
bb:
	ea = int32(*(*int8)(unsafe.Add(a, uint32(bv+k))))
	if ea < -64 {
		goto bc
	}
	goto q
bl:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+3)))
	L = co<<6 | ed&63 | bw<<18&1835008
	goto t
bj:
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(K+4)
	Fn8594(m, 16778016, K+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	cn = eb & 63
	bw = ao & 31
	if !(4294967263 < uint32(ao)) {
		L = bw<<6 | cn
		goto t
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+2)))
	co = cn<<6 | ec&63
	if 4294967280 <= uint32(ao) {
		goto bl
	}
	L = co | bw<<12
	goto t
bh:
	if uint32(L) < 65536 {
		goto bm
	}
	cp = 4
bn:
	aU = cp
	goto r
bm:
	cp = 3
	goto bn
bo:
	if uint32(e) <= uint32(am) {
		goto bp
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bz = el + am*28
	fI = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fK
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		bA = 1
		goto P
	}
	em = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = Fn12723(m, z)
	a = m.M
	if aW == 0 {
		goto ao
	}
	if z == 0 {
		bA = aW
		goto P
	}
	base.MemoryCopy(m, aW, em, z)
	bA = aW
P:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fO
	en = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = en
	cu = 1
	eo = base.B2i32(ar == 10)
	if ar == 10 {
		goto bq
	}
	cv = cr + cu
br:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cv
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ee + eo
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cq
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 13
	goto a
s:
	if l == ap {
		goto bs
	}
	aV = bx + l
	aq = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	if aq <= -1 {
		goto bt
	}
	ar = aq & 255
u:
	m.G0 = N + 16
	goto bo
be:
	eh = int32(*(*int8)(unsafe.Add(a, uint32(bx+l))))
	if eh < -64 {
		goto bf
	}
	goto s
bu:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+3)))
	ar = ct<<6 | ek&63 | by<<18&1835008
	goto u
bs:
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(N+4)
	Fn8594(m, 16778016, N+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	cs = ei & 63
	by = aq & 31
	if !(4294967263 < uint32(aq)) {
		ar = by<<6 | cs
		goto u
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+2)))
	ct = cs<<6 | ej&63
	if 4294967280 <= uint32(aq) {
		goto bu
	}
	ar = ct | by<<12
	goto u
bp:
	ep = m.G0
	n = ep - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = am
	df = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = df | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = df | base.I64_extend_i32_u(n+12)
	Fn8594(m, 16778292, n+16, 19780584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	cv = cu
	goto br
v:
	cA = aY + eq
	if uint32(cA) < uint32(aY) {
		goto ac
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if cB == -1 {
		goto ab
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+84))
	ey = m.G0
	Q = ey - 16
	m.G0 = Q
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(ez)+80))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = p
	if p == 0 {
		goto w
	}
	if uint32(p) < uint32(au) {
		goto bv
	}
	if p == au {
		goto w
	}
bw:
	Fn8634(m, bD, au, p, au, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	if 2048 <= uint32(P) {
		goto by
	}
	aY = 2
	goto v
bz:
	if 128 <= uint32(P) {
		goto bx
	}
	aY = 1
	goto v
f:
	if o == as {
		goto bA
	}
	aX = bB + o
	at = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	if at <= -1 {
		goto bB
	}
	P = at & 255
x:
	m.G0 = O + 16
	goto bz
am:
	et = int32(*(*int8)(unsafe.Add(a, uint32(bB+o))))
	if et < -64 {
		goto an
	}
	goto f
bC:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+3)))
	P = cy<<6 | ew&63 | bC<<18&1835008
	goto x
bA:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(O+4)
	Fn8594(m, 16778016, O+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	cx = eu & 63
	bC = at & 31
	if !(4294967263 < uint32(at)) {
		P = bC<<6 | cx
		goto x
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+2)))
	cy = cx<<6 | ev&63
	if 4294967280 <= uint32(at) {
		goto bC
	}
	P = cy | bC<<12
	goto x
by:
	if uint32(P) < 65536 {
		goto bD
	}
	cz = 4
bE:
	aY = cz
	goto v
bD:
	cz = 3
	goto bE
bF:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eE
	fS = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fS
	eF = *(*int32)(unsafe.Add(a, uint32(d)+80))
	eG = m.G0
	R = eG - 16
	m.G0 = R
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(eH)+80))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = q
	if q == 0 {
		goto y
	}
	if uint32(q) < uint32(ax) {
		goto bG
	}
	if q == ax {
		goto y
	}
bH:
	Fn8634(m, bF, ax, q, ax, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if p == au {
		goto bI
	}
	aZ = bD + p
	av = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	if av <= -1 {
		goto bJ
	}
	aw = av & 255
z:
	m.G0 = Q + 16
	goto bF
bv:
	eA = int32(*(*int8)(unsafe.Add(a, uint32(bD+p))))
	if eA < -64 {
		goto bw
	}
	goto w
bK:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+3)))
	aw = cD<<6 | eD&63 | bE<<18&1835008
	goto z
bI:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(Q+4)
	Fn8594(m, 16778016, Q+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+1)))
	cC = eB & 63
	bE = av & 31
	if !(4294967263 < uint32(av)) {
		aw = bE<<6 | cC
		goto z
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+2)))
	cD = cC<<6 | eC&63
	if 4294967280 <= uint32(av) {
		goto bK
	}
	aw = cD | bE<<12
	goto z
A:
	cH = a1 + eF
	if uint32(cH) < uint32(a1) {
		goto aa
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if cI == -1 {
		goto Z
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+84))
	eN = m.G0
	T = eN - 16
	m.G0 = T
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(eO)+80))
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = r
	if r == 0 {
		goto B
	}
	if uint32(r) < uint32(az) {
		goto bL
	}
	if r == az {
		goto B
	}
bM:
	Fn8634(m, bH, az, r, az, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	if uint32(S) < 128 {
		a1 = 1
		goto A
	}
	if uint32(S) < 2048 {
		a1 = 2
		goto A
	}
	if uint32(S) < 65536 {
		goto bO
	}
	cG = 4
bP:
	a1 = cG
	goto A
y:
	if q == ax {
		goto bQ
	}
	a0 = bF + q
	ay = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	if ay <= -1 {
		goto bR
	}
	S = ay & 255
C:
	m.G0 = R + 16
	goto bN
bG:
	eI = int32(*(*int8)(unsafe.Add(a, uint32(bF+q))))
	if eI < -64 {
		goto bH
	}
	goto y
bS:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+3)))
	S = cF<<6 | eL&63 | bG<<18&1835008
	goto C
bQ:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(R+4)
	Fn8594(m, 16778016, R+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	cE = eJ & 63
	bG = ay & 31
	if !(4294967263 < uint32(ay)) {
		S = bG<<6 | cE
		goto C
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+2)))
	cF = cE<<6 | eK&63
	if 4294967280 <= uint32(ay) {
		goto bS
	}
	S = cF | bG<<12
	goto C
bO:
	cG = 3
	goto bP
bT:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eT
	fT = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fT
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto bU
	}
	cL = 0
	bK = cL
	aC = cL
bV:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+24+bK))))
	if eU == 255 {
		goto bW
	}
	cM = bK + 28
	if aI != cM {
		bK = cM
		aC = aC + 1
		goto bV
	}
bU:
	bL = 1
	a3 = 10
	eV = base.B2i32(aw == a3)
	eW = base.B2i32(aB == a3)
	if aB == a3 {
		goto bX
	}
	cN = cI + bL
bY:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != eX {
		bO = bJ
		goto Q
	}
	a4 = b + 12
	eY = m.G0
	A = eY - 16
	m.G0 = A
	bM = 4
	cO = *(*int32)(unsafe.Add(a, uint32(a4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	cP = cO << 1
	if uint32(bM) < uint32(cP) {
		goto bZ
	}
	bN = bM
b0:
	Fn12063(m, A+bM, cO, eZ, bN, 4, 28)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if e0 != 1 {
		goto b1
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn8633(m, e1, e2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if r == az {
		goto b2
	}
	a2 = bH + r
	aA = int32(*(*int8)(unsafe.Add(a, uint32(a2))))
	if aA <= -1 {
		goto b3
	}
	aB = aA & 255
D:
	m.G0 = T + 16
	goto bT
bL:
	eP = int32(*(*int8)(unsafe.Add(a, uint32(bH+r))))
	if eP < -64 {
		goto bM
	}
	goto B
b4:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+3)))
	aB = cK<<6 | eS&63 | bI<<18&1835008
	goto D
b2:
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(T+4)
	Fn8594(m, 16778016, T+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1)))
	cJ = eQ & 63
	bI = aA & 31
	if !(4294967263 < uint32(aA)) {
		aB = bI<<6 | cJ
		goto D
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+2)))
	cK = cJ<<6 | eR&63
	if 4294967280 <= uint32(aA) {
		goto b4
	}
	aB = cK | bI<<12
	goto D
bW:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	e8 = m.G0
	V = e8 - 16
	m.G0 = V
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(e9)+80))
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = s
	if s == 0 {
		goto E
	}
	if uint32(s) < uint32(aD) {
		goto b5
	}
	if s == aD {
		goto E
	}
b6:
	Fn8634(m, bP, aD, s, aD, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	cN = bL
	goto bY
Q:
	if aw == a3 {
		goto b7
	}
	cQ = cB + bL
b8:
	U = bO + e*28
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = e5
	fU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(U))) = fU
	e6 = 255
	*(*uint8)(unsafe.Add(a, uint32(U)+24)) = uint8(e6)
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = cN
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = eM + eW
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cH
	c0 = bO
	c1 = cQ
	c2 = ex + eV
	c3 = cA
	goto K
b9:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bO = e4
	goto Q
bZ:
	bN = cP
	goto b0
b1:
	e3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bN
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = e3
	m.G0 = A + 16
	goto b9
b7:
	cQ = 1
	goto b8
F:
	cU = a6 + e7
	if uint32(cU) < uint32(a6) {
		goto Y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if cV == -1 {
		goto X
	}
	fe = *(*int32)(unsafe.Add(a, uint32(d)+84))
	ff = m.G0
	X = ff - 16
	m.G0 = X
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(fg)+80))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = t
	if t == 0 {
		goto G
	}
	if uint32(t) < uint32(aF) {
		goto ca
	}
	if t == aF {
		goto G
	}
cb:
	Fn8634(m, bR, aF, t, aF, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	if 2048 <= uint32(W) {
		goto cd
	}
	a6 = 2
	goto F
ce:
	if 128 <= uint32(W) {
		goto cc
	}
	a6 = 1
	goto F
E:
	if s == aD {
		goto cf
	}
	a5 = bP + s
	aE = int32(*(*int8)(unsafe.Add(a, uint32(a5))))
	if aE <= -1 {
		goto cg
	}
	W = aE & 255
H:
	m.G0 = V + 16
	goto ce
b5:
	fa = int32(*(*int8)(unsafe.Add(a, uint32(bP+s))))
	if fa < -64 {
		goto b6
	}
	goto E
ch:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+3)))
	W = cS<<6 | fd&63 | bQ<<18&1835008
	goto H
cf:
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(V+4)
	Fn8594(m, 16778016, V+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	cR = fb & 63
	bQ = aE & 31
	if !(4294967263 < uint32(aE)) {
		W = bQ<<6 | cR
		goto H
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+2)))
	cS = cR<<6 | fc&63
	if 4294967280 <= uint32(aE) {
		goto ch
	}
	W = cS | bQ<<12
	goto H
cd:
	if uint32(W) < 65536 {
		goto ci
	}
	cT = 4
cj:
	a6 = cT
	goto F
ci:
	cT = 3
	goto cj
ck:
	if uint32(e) <= uint32(aC) {
		goto cl
	}
	bT = bJ + aC*28
	fV = *(*int64)(unsafe.Add(a, uint32(bT)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(bT)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fX
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		bU = 1
		goto R
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a8 = Fn12723(m, B)
	a = m.M
	if a8 == 0 {
		goto W
	}
	if B == 0 {
		bU = a8
		goto R
	}
	base.MemoryCopy(m, a8, fl, B)
	bU = a8
R:
	fY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f1
	fm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fm
	cY = 1
	fn = base.B2i32(aH == 10)
	if aH == 10 {
		goto cm
	}
	cZ = cV + cY
cn:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = fe + fn
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cU
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto a
G:
	if t == aF {
		goto co
	}
	a7 = bR + t
	aG = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	if aG <= -1 {
		goto cp
	}
	aH = aG & 255
I:
	m.G0 = X + 16
	goto ck
ca:
	fh = int32(*(*int8)(unsafe.Add(a, uint32(bR+t))))
	if fh < -64 {
		goto cb
	}
	goto G
cq:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+3)))
	aH = cX<<6 | fk&63 | bS<<18&1835008
	goto I
co:
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(X+4)
	Fn8594(m, 16778016, X+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+1)))
	cW = fi & 63
	bS = aG & 31
	if !(4294967263 < uint32(aG)) {
		aH = bS<<6 | cW
		goto I
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+2)))
	cX = cW<<6 | fj&63
	if 4294967280 <= uint32(aG) {
		goto cq
	}
	aH = cX | bS<<12
	goto I
cl:
	fo = m.G0
	u = fo - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aC
	dh = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = dh | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = dh | base.I64_extend_i32_u(u+12)
	Fn8594(m, 16778292, u+16, 19780568)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	cZ = cY
	goto cn
cr:
	if a9 != 0 {
		aI = aI + 28
		e = c4
		bb = c0
		b1 = dE
		bc = c1
		bd = c2
		be = c3
		goto S
	}
	goto ad
b:
	goto cr
ag:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if c7 != -1 {
		c9 = c7 + 1
		da = bV
		goto ah
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if !(2048 <= uint32(bW)) {
		bX = 2
		goto L
	}
	if uint32(bW) < 65536 {
		goto cs
	}
	db = 4
ct:
	bX = db
	goto L
cs:
	db = 3
	goto ct
e:
	if v == Z {
		a9 = c5
		goto b
	}
	dc = 1
	fr = int32(*(*int8)(unsafe.Add(a, uint32(bY+v))))
	if -1 < fr {
		a9 = dc
		goto b
	}
	a9 = dc
	goto b
aj:
	fq = int32(*(*int8)(unsafe.Add(a, uint32(bY+v))))
	if fq < -64 {
		goto ak
	}
	goto e
ae:
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = Fn12723(m, C)
	a = m.M
	if ba == 0 {
		goto V
	}
	if C == 0 {
		bZ = ba
		goto J
	}
	base.MemoryCopy(m, ba, fs, C)
	bZ = ba
	goto J
}
