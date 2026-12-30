//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p45"
	"unsafe"
)

func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ea, A, eb, aJ, P, bt, aK, aL, aM, aN, aO, ec, v, ed, ee, ef int32
	var ad, eg, bu, bv, bw, bx, eh, aP, aQ, by, ei, ae, bz, bA, ej, bB int32
	var af, bC, bD, aR, ek, bE, el, bF, T, k, bG, em, bH, s, ag, l int32
	var ah, bI, bJ, U, bK, ai, aj, en, eo, bL, n, bM, bN, bO, ep, bP int32
	var bQ, bR, bS, bT, aS, bU, eq, bV, er, b, bW, aT, Q, z, es, et int32
	var bX, V, eu, ev, aU, ak, al, aV, w, ew, h, ex, ey, ez, eA, B int32
	var bY, eB, bZ, b0, b1, C, b2, b3, b4, aW, b5, eC, b6, eD, eE, eF int32
	var b7, eG, b8, aX, eH, eI, aY, am, b9, ca, cb, aZ, R, eJ, eK, x int32
	var eL, e, eM, eN, eO, eP, D, cc, eQ, cd, ce, cf, E, cg, ch, ci int32
	var a0, cj, eR, eS, eT, eU, ck, eV, cl, a1, eW, eX, a2, an, cm, cn int32
	var W, eY, eZ, co, a3, cp, ao, ap, e0, e1, cq, cr, cs, ct, e2, cu int32
	var a4, e3, e4, e5, cv, cw, X, cx, aq, ar, e6, e7, cy, o, cz, cA int32
	var cB, e8, cC, cD, cE, cF, cG, a5, cH, e9, cI, fa, c, cJ, as, Y int32
	var Z, S, fb, i, cK, y, fc, fd, fe, ff, F, cL, fg, cM, cN, cO int32
	var G, cP, cQ, aa, cR, a6, cS, fh, cT, fi, fj, fk, cU, fl, cV, a7 int32
	var fm, fn, a8, at, cW, cX, a9, cY, cZ, c0, ab, c1, au, av, fo, fp int32
	var c2, p, c3, c4, c5, fq, c6, c7, c8, c9, da, ba, db, fr, dc, fs int32
	var d, dd, ac, aw, bb, ax, bc, t, ft, j, fu, fv, fw, fx, H, de int32
	var fy, df, dg, dh, I, di, dj, dk, bd, dl, fz, dm, fA, fB, fC, dn int32
	var fD, do, be, fE, fF, bf, ay, dp, dq, dr, bg, ds, fG, q, az, f int32
	var fH, fI, fJ, fK, J, dt, fL, du, dv, dw, K, dx, dy, dz, bh, dA int32
	var fM, fN, fO, fP, dB, fQ, dC, bi, fR, fS, bj, aA, dD, dE, fT, fU int32
	var dF, bk, dG, aB, aC, fV, fW, dH, dI, dJ, bl, dK, dL, dM, aD, aE int32
	var bm, aF, u, fX, g, fY, fZ, f0, f1, L, dN, f2, dO, dP, dQ, N int32
	var dR, dS, dT, bn, dU, f3, f4, f5, f6, dV, f7, dW, bo, f8, f9, bp int32
	var aG, dX, dY, dZ, ga, gb, d0, bq, d1, aH, aI, gc, gd, d2, d3, d4 int32
	var br, d5, d6, r, d7, d8, O, d9, ge, bs int32
	ea = m.G0
	A = ea - 64
	m.G0 = A
	if l3 == 0 {
		goto an
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aJ = eb + l2
A:
	P = 0
	bt = Fn4244(m, l1, l2, P, l3, 20152956, P, 2, P, P, A+12)
	a = m.M
	if bt == P {
		bs = P
		goto B
	}
	aK = bt
	aL = aJ
ao:
	aM = -1
	if aL != 0 {
		goto ap
	}
	T = 20198636
	k = aM
j:
	bG = l0 + 24
	em = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = em + 1
	bH = 2147483647
	if uint32(k) < uint32(bH) {
		goto aq
	}
	s = bH
ar:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if T != 20198636 {
		goto as
	}
	ah = 0
	bI = 11
	if uint32(k) < uint32(bI) {
		goto at
	}
	bJ = bI
au:
	U = bJ + 1
	if -1 < U {
		goto av
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	b = 0
C:
	if b == 0 {
		O = ah
		goto e
	}
	bW = ag + -1
	if k == 0 {
		aZ = bW
		goto D
	}
	aT = bW
	Q = 0
aw:
	if aT < 0 {
		W = Q
		goto f
	}
	z = aT
ax:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l+z))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es<<2)+uint32(_consts[0]))))
	if et&8 != 0 {
		goto ay
	}
	bX = -1
	if z != 0 {
		goto az
	}
	ak = bX
	al = z
E:
	aV = z - al
	w = aV + 1
	if -1 < w {
		goto aA
	}
	ew = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ew, 16907705)
	a = m.M
a:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d7 {
		O = ah
		goto e
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d8
	if d8 != 0 {
		O = ah
		goto e
	}
	Fn2144(m, b)
	a = m.M
	O = ah
e:
	d9 = l0 + 24
	ge = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = ge + -1
	bs = O
B:
	m.G0 = A + 64
	return bs
an:
	if l1 == 0 {
		aJ = l2
		goto A
	}
	if 3 <= uint32(l2) {
		aJ = l2
		goto A
	}
	aK = l1
	aL = l2
	goto ao
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aN != 0 {
		goto aB
	}
	aO = 20198636
aC:
	ec = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	v = Fn507(m, ec)
	a = m.M
	if v == 0 {
		goto F
	}
	if v != 0 {
		goto aD
	}
	Fn4147(m, 16960771, 714)
	a = m.M
G:
	bB = -1
aE:
	af = bB
H:
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto I
	}
	Fn2144(m, v)
	a = m.M
I:
	if af == -1 {
		goto F
	}
	T = aO
	k = af
	goto j
aB:
	if aL == 1 {
		T = aN
		k = aM
		goto j
	}
	aO = aN
	goto aC
F:
	aR = 0
	ek = *(*int32)(unsafe.Add(a, _consts[2]))
	bE = *(*int32)(unsafe.Add(a, uint32(ek+88)))
	if bE == aR {
		bF = aR
		goto aF
	}
	el = *(*int32)(unsafe.Add(a, uint32(bE+4)))
	bF = el
aF:
	if bF != 0 {
		bs = aR
		goto B
	}
	T = aO
	k = aM
	goto j
aD:
	ed = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed+87))))
	if ee&1 == 0 {
		ef = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, ef, 16951298)
		a = m.M
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if !(15 < uint32(ad)) {
		eg = *(*int32)(unsafe.Add(a, uint32(v+12)))
		af = eg * (1 - ad&3)
		goto H
	}
	bu = 3
	bv = int32(uint32(ad) >> (uint(bu) % 32))
	bw = ad & bu
	bx = bv<<2 + v
	eh = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	aP = eh
	aQ = bx + 4
	by = bv + -1
aG:
	if 3 < uint32(aP) {
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ae = ei | aP<<30
	bz = by + -1
	if 0 < bz {
		aP = ae
		aQ = aQ + -4
		by = bz
		goto aG
	}
	if ae < 0 {
		goto aH
	}
	af = ae * (1 - bw)
	goto H
k:
	ej = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ej, 16803312)
	a = m.M
	goto G
aH:
	if uint32(bw) < 2 {
		goto k
	}
	bA = -2147483648
	if ae == bA {
		bB = bA
		goto aE
	}
	goto k
aq:
	s = k
	goto ar
as:
	ct = 0
	e2 = Fn516(m, T, A+20, ct)
	a = m.M
	if e2 != 0 {
		O = ct
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(A)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	switch a4 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
	cZ = 11
	if uint32(k) < uint32(cZ) {
		goto aK
	}
	c0 = cZ
aL:
	ab = c0 + 1
	if -1 < ab {
		goto aM
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	d = 0
J:
	if d != 0 {
		goto aN
	}
	r = 0
d:
	Fn515(m, A+20)
	a = m.M
	O = r
	goto e
at:
	bJ = k
	goto au
av:
	bK = 0
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	if aj == bK {
		goto aO
	}
	en = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6]))) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7]))) = eo + -1
	Fn2197(m, aj)
	a = m.M
	n = aj
aP:
	if U != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
aR:
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+3836)))
	bS = bR + 4
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aS = n + -8
	*(*int32)(unsafe.Add(a, uint32(bT))) = aS
	bU = n + -4
	eq = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT | eq&3
	*(*int32)(unsafe.Add(a, uint32(n+16))) = U
	*(*int32)(unsafe.Add(a, uint32(n+8))) = U
	bV = bQ + 3824
	er = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = er + 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = bR
	*(*int32)(unsafe.Add(a, uint32(bS))) = aS
	b = n
	goto C
K:
	b = bP
	goto C
aO:
	bL = Fn4220(m, 20187664)
	a = m.M
	if bL == 0 {
		bP = bK
		goto K
	}
	n = bL
	goto aP
aQ:
	bM = Fn2363(m, U, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+12))) = bM
	if bM != 0 {
		goto aR
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto L
	}
	Fn2144(m, n)
	a = m.M
L:
	ep = Fn4137(m)
	a = m.M
	bP = ep
	goto K
f:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = W
	if b == 0 {
		goto aS
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY+87))))
	if eZ&2 != 0 {
		goto aT
	}
aS:
	Fn4147(m, 16960581, 3269)
	a = m.M
	cs = -1
aU:
	if cs <= -1 {
		goto a
	}
	O = b
	goto e
D:
	if 0 <= aZ {
		goto aV
	}
	W = s
	goto f
aW:
	aZ = ak
	goto D
az:
	V = z
aX:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l+-1+V))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu<<2)+uint32(_consts[0]))))
	if ev&8 != 0 {
		goto aY
	}
	aU = V + -1
	if aU == 0 {
		ak = bX
		al = aU
		goto E
	}
	V = aU
	goto aX
ay:
	if 0 < z {
		z = z + -1
		goto ax
	}
	W = Q
	goto f
aY:
	ak = V + -1
	al = V
	goto E
aA:
	h = Fn2147(m, 20152128)
	a = m.M
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 0
	if -1 < w {
		goto aZ
	}
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ey, 16907759)
	a = m.M
	C = ex
l:
	*(*int32)(unsafe.Add(a, uint32(h+28))) = C
	if C != 0 {
		goto a0
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 == 0 {
		goto M
	}
	goto a
aZ:
	if w == 0 {
		C = 20268832
		goto l
	}
	if !(uint32(w) < 2147483631) {
		ez = 0
		eA = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, eA, 16928966)
		a = m.M
		C = ez
		goto l
	}
	B = Fn2372(m, aV+18)
	a = m.M
	if B == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 20154224
	bY = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < bY {
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = bY + 1
a2:
	Fn2197(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(B+8))) = w
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(B+w+16))) = uint8(eB)
	b0 = B
a3:
	b1 = b0
a4:
	C = b1
	goto l
a1:
	bZ = Fn4137(m)
	a = m.M
	if bZ != 0 {
		b0 = bZ
		goto a3
	}
	b1 = 0
	goto a4
g:
	cb = Q + 1
	if cb != s {
		aT = ak
		Q = cb
		goto aw
	}
	goto aW
a5:
	if 1073741823 < am {
		goto g
	}
	ca = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ca
	if ca != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
	goto g
M:
	Fn2144(m, h)
	a = m.M
	goto a
a0:
	b4 = 16
	aW = C + b4
	*(*int32)(unsafe.Add(a, uint32(h+20))) = aW
	*(*int32)(unsafe.Add(a, uint32(h+b4))) = aW
	b5 = 8
	eC = *(*int32)(unsafe.Add(a, uint32(C+b5)))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = eC
	*(*int32)(unsafe.Add(a, uint32(h+b5))) = w
	if aV == -1 {
		goto m
	}
	b6 = l + al
	if b6 == 0 {
		goto m
	}
	if w == 0 {
		goto m
	}
	base.MemoryCopy(m, aW, b6, w)
m:
	if !(11 < uint32(Q)) {
		eD = *(*int32)(unsafe.Add(a, uint32(b+12)))
		*(*int32)(unsafe.Add(a, uint32(eD+Q<<2))) = h
		goto g
	}
	if h == 0 {
		goto N
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+84)))
	if eF&33554432 == 0 {
		goto N
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b7 + 1
a6:
	eG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	b8 = b + 8
	aX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if eG <= aX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = aX + 1
	eH = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(eH+aX<<2))) = h
	aY = 0
O:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY == 0 {
		goto a5
	}
	if 1073741823 < am {
		goto a
	}
	b9 = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto a
	}
	goto M
N:
	Fn4147(m, 16960581, 569)
	a = m.M
	aY = -1
	goto O
a7:
	eI = Fn1566(m, b, h)
	a = m.M
	aY = eI
	goto O
aV:
	R = aZ
a8:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+R))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ<<2)+uint32(_consts[0]))))
	if eK&8 == 0 {
		goto a9
	}
	if 0 < R {
		R = R + -1
		goto a8
	}
	W = s
	goto f
a9:
	x = R + 1
	if !(-1 < x) {
		eL = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, eL, 16907705)
		a = m.M
		goto a
	}
	e = Fn2147(m, 20152128)
	a = m.M
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 0
	if -1 < x {
		goto ba
	}
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, eN, 16907759)
	a = m.M
	E = eM
n:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = E
	if E != 0 {
		goto bb
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cg {
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ch
	if ch != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
ba:
	if x == 0 {
		E = 20268832
		goto n
	}
	if !(uint32(x) < 2147483631) {
		eO = 0
		eP = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, eP, 16928966)
		a = m.M
		E = eO
		goto n
	}
	D = Fn2372(m, R+18)
	a = m.M
	if D == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 20154224
	cc = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < cc {
		goto bd
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = cc + 1
bd:
	Fn2197(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(D+8))) = x
	eQ = 0
	*(*uint8)(unsafe.Add(a, uint32(D+x+16))) = uint8(eQ)
	ce = D
be:
	cf = ce
bf:
	E = cf
	goto n
bc:
	cd = Fn4137(m)
	a = m.M
	if cd != 0 {
		ce = cd
		goto be
	}
	cf = 0
	goto bf
bb:
	ci = 16
	a0 = E + ci
	*(*int32)(unsafe.Add(a, uint32(e+20))) = a0
	*(*int32)(unsafe.Add(a, uint32(e+ci))) = a0
	cj = 8
	eR = *(*int32)(unsafe.Add(a, uint32(E+cj)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = eR
	*(*int32)(unsafe.Add(a, uint32(e+cj))) = x
	if x == 0 {
		goto bg
	}
	base.MemoryCopy(m, a0, l, x)
bg:
	if 11 < uint32(k) {
		goto bh
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(eS+s<<2))) = e
o:
	W = s + 1
	goto f
bh:
	if e == 0 {
		goto P
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b+4)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+84)))
	if eU&33554432 == 0 {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ck + 1
bi:
	eV = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cl = b + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if eV <= a1 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = a1 + 1
	eW = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(eW+a1<<2))) = e
	a2 = 0
Q:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 == 0 {
		goto bk
	}
	if 1073741823 < an {
		goto a
	}
	cm = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
P:
	Fn4147(m, 16960581, 569)
	a = m.M
	a2 = -1
	goto Q
bj:
	eX = Fn1566(m, b, e)
	a = m.M
	a2 = eX
	goto Q
bk:
	if 1073741823 < an {
		goto o
	}
	cn = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cn
	if cn != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
	goto o
aT:
	co = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if co < 2 {
		goto R
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cp = a3 + co<<2 + -4
	if uint32(cp) <= uint32(a3) {
		goto R
	}
	ao = a3
	ap = cp
bl:
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	e1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = e1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e0
	cq = ao + 4
	cr = ap + -4
	if uint32(cq) < uint32(cr) {
		ao = cq
		ap = cr
		goto bl
	}
R:
	cs = 0
	goto aU
b:
	br = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		r = br
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	if d6 != 0 {
		r = br
		goto d
	}
	Fn2144(m, c)
	a = m.M
	r = br
	goto d
S:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = dZ
	if c == 0 {
		goto bm
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c+4)))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga+87))))
	if gb&2 != 0 {
		goto bn
	}
bm:
	Fn4147(m, 16960581, 3269)
	a = m.M
	d4 = -1
bo:
	if d4 <= -1 {
		goto b
	}
	r = c
	goto d
T:
	u = bm + 1
	if -1 < u {
		goto bp
	}
	fX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fX, 16907705)
	a = m.M
	goto b
p:
	if aD <= -2 {
		dZ = aE
		goto S
	}
	bm = aD
	aF = aE
	goto T
U:
	bm = dM
	aF = s
	goto T
aJ:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	cv = 11
	if uint32(k) < uint32(cv) {
		goto bq
	}
	cw = cv
br:
	X = cw + 1
	if -1 < X {
		goto bs
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	c = 0
V:
	if c != 0 {
		goto bt
	}
	r = 0
	goto d
aI:
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, e4, 16862115)
	a = m.M
	r = e3
	goto d
bt:
	cJ = 0
	as = ag + -1
	if as < cJ {
		aD = as
		aE = cJ
		goto p
	}
	if k == 0 {
		dM = as
		goto U
	}
	Y = as
	Z = 0
bu:
	S = 0
bv:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l+Y+S))))
	if fb != e5&255 {
		goto bw
	}
	i = Fn2147(m, 20152128)
	a = m.M
	if i == 0 {
		goto b
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(i+24))) = cK
	y = cK - S
	if -1 < y {
		goto bx
	}
	fc = 0
	fd = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fd, 16907759)
	a = m.M
	G = fc
q:
	*(*int32)(unsafe.Add(a, uint32(i+28))) = G
	if G != 0 {
		goto by
	}
	cP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cP {
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cQ
	if cQ == 0 {
		goto W
	}
	goto b
bq:
	cw = k
	goto br
bs:
	cx = 0
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[6])))
	if ar == cx {
		goto bz
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[6]))) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7]))) = e7 + -1
	Fn2197(m, ar)
	a = m.M
	o = ar
bA:
	if X != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(o+12))) = 0
bC:
	cD = *(*int32)(unsafe.Add(a, _consts[5]))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+3836)))
	cF = cE + 4
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	a5 = o + -8
	*(*int32)(unsafe.Add(a, uint32(cG))) = a5
	cH = o + -4
	e9 = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cG | e9&3
	*(*int32)(unsafe.Add(a, uint32(o+16))) = X
	*(*int32)(unsafe.Add(a, uint32(o+8))) = X
	cI = cD + 3824
	fa = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = fa + 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cE
	*(*int32)(unsafe.Add(a, uint32(cF))) = a5
	c = o
	goto V
X:
	c = cC
	goto V
bz:
	cy = Fn4220(m, 20187664)
	a = m.M
	if cy == 0 {
		cC = cx
		goto X
	}
	o = cy
	goto bA
bB:
	cz = Fn2363(m, X, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = cz
	if cz != 0 {
		goto bC
	}
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto Y
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto Y
	}
	Fn2144(m, o)
	a = m.M
Y:
	e8 = Fn4137(m)
	a = m.M
	cC = e8
	goto X
bw:
	cY = S + -1
	if 0 < Y+cY+1 {
		S = cY
		goto bv
	}
	aD = Y
	aE = Z
	goto p
bx:
	if y == 0 {
		G = 20268832
		goto q
	}
	if !(uint32(y) < 2147483631) {
		fe = 0
		ff = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, ff, 16928966)
		a = m.M
		G = fe
		goto q
	}
	F = Fn2372(m, y+17)
	a = m.M
	if F == 0 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 20154224
	cL = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < cL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = cL + 1
bE:
	Fn2197(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(F+8))) = y
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(F+y+16))) = uint8(fg)
	cN = F
bF:
	cO = cN
bG:
	G = cO
	goto q
bD:
	cM = Fn4137(m)
	a = m.M
	if cM != 0 {
		cN = cM
		goto bF
	}
	cO = 0
	goto bG
h:
	a9 = Z + 1
	if aa <= 0 {
		goto bH
	}
	if a9 == s {
		goto bI
	}
	Y = aa + -1
	Z = a9
	goto bu
bJ:
	if 1073741823 < at {
		goto h
	}
	cX = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	if cX != 0 {
		goto h
	}
	Fn2144(m, i)
	a = m.M
	goto h
W:
	Fn2144(m, i)
	a = m.M
	goto b
by:
	aa = Y + S
	cR = 16
	a6 = G + cR
	*(*int32)(unsafe.Add(a, uint32(i+20))) = a6
	*(*int32)(unsafe.Add(a, uint32(i+cR))) = a6
	cS = 8
	fh = *(*int32)(unsafe.Add(a, uint32(G+cS)))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = fh
	*(*int32)(unsafe.Add(a, uint32(i+cS))) = y
	if S == 0 {
		goto r
	}
	cT = aa + l + 1
	if cT == 0 {
		goto r
	}
	if y == 0 {
		goto r
	}
	base.MemoryCopy(m, a6, cT, y)
r:
	if !(11 < uint32(Z)) {
		fi = *(*int32)(unsafe.Add(a, uint32(c+12)))
		*(*int32)(unsafe.Add(a, uint32(fi+Z<<2))) = i
		goto h
	}
	if i == 0 {
		goto Z
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+84)))
	if fk&33554432 == 0 {
		goto Z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cU {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cU + 1
bK:
	fl = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cV = c + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if fl <= a7 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = a7 + 1
	fm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(fm+a7<<2))) = i
	a8 = 0
aa:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if a8 == 0 {
		goto bJ
	}
	if 1073741823 < at {
		goto b
	}
	cW = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cW
	if cW != 0 {
		goto b
	}
	goto W
Z:
	Fn4147(m, 16960581, 569)
	a = m.M
	a8 = -1
	goto aa
bL:
	fn = Fn1566(m, c, i)
	a = m.M
	a8 = fn
	goto aa
bI:
	dM = aa + -1
	goto U
bH:
	aD = aa + -1
	aE = a9
	goto p
aN:
	if k != 0 {
		goto bM
	}
	bg = ag
	ds = 0
bN:
	if -1 < bg {
		q = bg
		az = ds
		goto ab
	}
	fG = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fG, 16907705)
	a = m.M
c:
	bl = 0
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		r = bl
		goto d
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		r = bl
		goto d
	}
	Fn2144(m, d)
	a = m.M
	r = bl
	goto d
aK:
	c0 = k
	goto aL
aM:
	c1 = 0
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6])))
	if av == c1 {
		goto bO
	}
	fo = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6]))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7]))) = fp + -1
	Fn2197(m, av)
	a = m.M
	p = av
bP:
	if ab != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(p+12))) = 0
bR:
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+3836)))
	c9 = c8 + 4
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	ba = p + -8
	*(*int32)(unsafe.Add(a, uint32(da))) = ba
	db = p + -4
	fr = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = da | fr&3
	*(*int32)(unsafe.Add(a, uint32(p+16))) = ab
	*(*int32)(unsafe.Add(a, uint32(p+8))) = ab
	dc = c7 + 3824
	fs = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = fs + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = c8
	*(*int32)(unsafe.Add(a, uint32(c9))) = ba
	d = p
	goto J
ac:
	d = c6
	goto J
bO:
	c2 = Fn4220(m, 20187664)
	a = m.M
	if c2 == 0 {
		c6 = c1
		goto ac
	}
	p = c2
	goto bP
bQ:
	c3 = Fn2363(m, ab, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+12))) = c3
	if c3 != 0 {
		goto bR
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto ad
	}
	Fn2144(m, p)
	a = m.M
ad:
	fq = Fn4137(m)
	a = m.M
	c6 = fq
	goto ac
ab:
	f = Fn2147(m, 20152128)
	a = m.M
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 0
	if -1 < q {
		goto bS
	}
	fH = 0
	fI = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fI, 16907759)
	a = m.M
	K = fH
s:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = K
	if K != 0 {
		goto bT
	}
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		goto c
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dy
	if dy != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
bM:
	dd = 0
	ac = ag
	aw = dd
	bb = dd
bU:
	ax = Fn708(m, l, ac, cu, a4, -1, 2)
	a = m.M
	if 0 <= ax {
		goto bV
	}
	bg = ac
	ds = aw
	goto bN
bW:
	q = ax
	az = s
	goto ab
bV:
	bc = ax + a4
	t = ac - bc
	if !(-1 < t) {
		ft = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, ft, 16907705)
		a = m.M
		goto c
	}
	j = Fn2147(m, 20152128)
	a = m.M
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 0
	if -1 < t {
		goto bX
	}
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fv, 16907759)
	a = m.M
	I = fu
t:
	*(*int32)(unsafe.Add(a, uint32(j+28))) = I
	if I != 0 {
		goto bY
	}
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < di {
		goto c
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dj
	if dj == 0 {
		goto ae
	}
	goto c
bX:
	if t == 0 {
		I = 20268832
		goto t
	}
	if !(uint32(t) < 2147483631) {
		fw = 0
		fx = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, fx, 16928966)
		a = m.M
		I = fw
		goto t
	}
	H = Fn2372(m, t+17)
	a = m.M
	if H == 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 20154224
	de = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < de {
		goto b0
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = de + 1
b0:
	Fn2197(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(H+8))) = t
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(H+t+16))) = uint8(fy)
	dg = H
b1:
	dh = dg
b2:
	I = dh
	goto t
bZ:
	df = Fn4137(m)
	a = m.M
	if df != 0 {
		dg = df
		goto b1
	}
	dh = 0
	goto b2
i:
	dr = aw + 1
	if s != dr {
		ac = ax
		aw = dr
		bb = bb + 4
		goto bU
	}
	goto bW
b3:
	if 1073741823 < ay {
		goto i
	}
	dq = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto i
	}
	Fn2144(m, j)
	a = m.M
	goto i
ae:
	Fn2144(m, j)
	a = m.M
	goto c
bY:
	dk = 16
	bd = I + dk
	*(*int32)(unsafe.Add(a, uint32(j+20))) = bd
	*(*int32)(unsafe.Add(a, uint32(j+dk))) = bd
	dl = 8
	fz = *(*int32)(unsafe.Add(a, uint32(I+dl)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = fz
	*(*int32)(unsafe.Add(a, uint32(j+dl))) = t
	if ac == bc {
		goto u
	}
	dm = l + bc
	if dm == 0 {
		goto u
	}
	if t == 0 {
		goto u
	}
	base.MemoryCopy(m, bd, dm, t)
u:
	if !(11 < uint32(aw)) {
		fA = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(fA+bb))) = j
		goto i
	}
	if j == 0 {
		goto af
	}
	fB = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB+84)))
	if fC&33554432 == 0 {
		goto af
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dn + 1
b4:
	fD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	do = d + 8
	be = *(*int32)(unsafe.Add(a, uint32(do)))
	if fD <= be {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = be + 1
	fE = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fE+be<<2))) = j
	bf = 0
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if bf == 0 {
		goto b3
	}
	if 1073741823 < ay {
		goto c
	}
	dp = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dp
	if dp != 0 {
		goto c
	}
	goto ae
af:
	Fn4147(m, 16960581, 569)
	a = m.M
	bf = -1
	goto ag
b5:
	fF = Fn1566(m, d, j)
	a = m.M
	bf = fF
	goto ag
bS:
	if q == 0 {
		K = 20268832
		goto s
	}
	if !(uint32(q) < 2147483631) {
		fJ = 0
		fK = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, fK, 16928966)
		a = m.M
		K = fJ
		goto s
	}
	J = Fn2372(m, q+17)
	a = m.M
	if J == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 20154224
	dt = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < dt {
		goto b7
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = dt + 1
b7:
	Fn2197(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(J+8))) = q
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(J+q+16))) = uint8(fL)
	dv = J
b8:
	dw = dv
b9:
	K = dw
	goto s
b6:
	du = Fn4137(m)
	a = m.M
	if du != 0 {
		dv = du
		goto b8
	}
	dw = 0
	goto b9
bT:
	dz = 16
	bh = K + dz
	*(*int32)(unsafe.Add(a, uint32(f+20))) = bh
	*(*int32)(unsafe.Add(a, uint32(f+dz))) = bh
	dA = 8
	fM = *(*int32)(unsafe.Add(a, uint32(K+dA)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = fM
	*(*int32)(unsafe.Add(a, uint32(f+dA))) = q
	if l == 0 {
		goto v
	}
	if q == 0 {
		goto v
	}
	if q == 0 {
		goto v
	}
	base.MemoryCopy(m, bh, l, q)
v:
	if 11 < az {
		goto ca
	}
	fN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fN+az<<2))) = f
w:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = az + 1
	if d == 0 {
		goto cb
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT+87))))
	if fU&2 != 0 {
		goto cc
	}
cb:
	Fn4147(m, 16960581, 3269)
	a = m.M
	dJ = -1
cd:
	if dJ <= -1 {
		goto c
	}
	r = d
	goto d
ca:
	if f == 0 {
		goto ah
	}
	fO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO+84)))
	if fP&33554432 == 0 {
		goto ah
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dB {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dB + 1
ce:
	fQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	dC = d + 8
	bi = *(*int32)(unsafe.Add(a, uint32(dC)))
	if fQ <= bi {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = bi + 1
	fR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(fR+bi<<2))) = f
	bj = 0
ai:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj == 0 {
		goto cg
	}
	if 1073741823 < aA {
		goto c
	}
	dD = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dD
	if dD != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
ah:
	Fn4147(m, 16960581, 569)
	a = m.M
	bj = -1
	goto ai
cf:
	fS = Fn1566(m, d, f)
	a = m.M
	bj = fS
	goto ai
cg:
	if 1073741823 < aA {
		goto w
	}
	dE = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dE
	if dE != 0 {
		goto w
	}
	Fn2144(m, f)
	a = m.M
	goto w
cc:
	dF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if dF < 2 {
		goto aj
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dG = bk + dF<<2 + -4
	if uint32(dG) <= uint32(bk) {
		goto aj
	}
	aB = bk
	aC = dG
ch:
	fV = *(*int32)(unsafe.Add(a, uint32(aB)))
	fW = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = fW
	*(*int32)(unsafe.Add(a, uint32(aC))) = fV
	dH = aB + 4
	dI = aC + -4
	if uint32(dH) < uint32(dI) {
		aB = dH
		aC = dI
		goto ch
	}
aj:
	dJ = 0
	goto cd
bp:
	g = Fn2147(m, 20152128)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 0
	if -1 < u {
		goto ci
	}
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fZ, 16907759)
	a = m.M
	N = fY
x:
	*(*int32)(unsafe.Add(a, uint32(g+28))) = N
	if N != 0 {
		goto cj
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dR {
		goto b
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dS
	if dS != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
ci:
	if u == 0 {
		N = 20268832
		goto x
	}
	if !(uint32(u) < 2147483631) {
		f0 = 0
		f1 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, f1, 16928966)
		a = m.M
		N = f0
		goto x
	}
	L = Fn2372(m, bm+18)
	a = m.M
	if L == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 20154224
	dN = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < dN {
		goto cl
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = dN + 1
cl:
	Fn2197(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(L+8))) = u
	f2 = 0
	*(*uint8)(unsafe.Add(a, uint32(L+u+16))) = uint8(f2)
	dP = L
cm:
	dQ = dP
cn:
	N = dQ
	goto x
ck:
	dO = Fn4137(m)
	a = m.M
	if dO != 0 {
		dP = dO
		goto cm
	}
	dQ = 0
	goto cn
cj:
	dT = 16
	bn = N + dT
	*(*int32)(unsafe.Add(a, uint32(g+20))) = bn
	*(*int32)(unsafe.Add(a, uint32(g+dT))) = bn
	dU = 8
	f3 = *(*int32)(unsafe.Add(a, uint32(N+dU)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = f3
	*(*int32)(unsafe.Add(a, uint32(g+dU))) = u
	if l == 0 {
		goto y
	}
	if u == 0 {
		goto y
	}
	if u == 0 {
		goto y
	}
	base.MemoryCopy(m, bn, l, u)
y:
	if 11 < aF {
		goto co
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(f4+aF<<2))) = g
z:
	dZ = aF + 1
	goto S
co:
	if g == 0 {
		goto ak
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+84)))
	if f6&33554432 == 0 {
		goto ak
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dV + 1
cp:
	f7 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dW = c + 8
	bo = *(*int32)(unsafe.Add(a, uint32(dW)))
	if f7 <= bo {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = bo + 1
	f8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(f8+bo<<2))) = g
	bp = 0
al:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if bp == 0 {
		goto cr
	}
	if 1073741823 < aG {
		goto b
	}
	dX = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
ak:
	Fn4147(m, 16960581, 569)
	a = m.M
	bp = -1
	goto al
cq:
	f9 = Fn1566(m, c, g)
	a = m.M
	bp = f9
	goto al
cr:
	if 1073741823 < aG {
		goto z
	}
	dY = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto z
	}
	Fn2144(m, g)
	a = m.M
	goto z
bn:
	d0 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d0 < 2 {
		goto am
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d1 = bq + d0<<2 + -4
	if uint32(d1) <= uint32(bq) {
		goto am
	}
	aH = bq
	aI = d1
cs:
	gc = *(*int32)(unsafe.Add(a, uint32(aH)))
	gd = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = gd
	*(*int32)(unsafe.Add(a, uint32(aI))) = gc
	d2 = aH + 4
	d3 = aI + -4
	if uint32(d2) < uint32(d3) {
		aH = d2
		aI = d3
		goto cs
	}
am:
	d4 = 0
	goto bo
}
func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dM, B, dN, aB, R, bf, aC, aD, aE, aF, aG, dO, x, dP, dQ, dR int32
	var af, dS, bg, bh, bi, bj, dT, aH, aI, bk, dU, ag, bl, bm, dV, bn int32
	var ah, bo, bp, aJ, dW, bq, dX, br, V, l, bs, dY, bt, t, k, y int32
	var bu, bv, W, bw, ai, aj, dZ, d0, bx, q, by, bz, bA, d1, bB, bC int32
	var bD, bE, bF, aK, bG, d2, bH, d3, e, bI, ak, S, al, d4, d5, bJ int32
	var C, aL, X, am, d6, d7, bK, T, u, d8, f, d9, ea, eb, ec, D int32
	var bL, ed, bM, bN, bO, E, bP, bQ, bR, aM, bS, ee, bT, ef, eg, eh int32
	var bU, ei, bV, aN, ej, ek, aO, an, bW, bX, bY, ao, o, ap, el, em int32
	var bZ, en, b, eo, ep, eq, er, F, b0, es, b1, b2, b3, G, b4, b5 int32
	var b6, aP, b7, et, eu, ev, ew, b8, ex, b9, aQ, ey, ez, aR, aq, ca int32
	var cb, U, cc, eA, cd, aS, eB, eC, eD, ce, cf, Y, cg, ar, as, eE int32
	var eF, ch, r, ci, cj, ck, eG, cl, cm, cn, co, cp, aT, cq, eH, cr int32
	var eI, g, cs, ct, cu, aU, Z, aa, aV, n, eJ, eK, h, eL, eM, eN int32
	var eO, H, cv, eP, cw, cx, cy, I, cz, cA, cB, aW, cC, eQ, eR, eS int32
	var eT, cD, eU, cE, aX, eV, eW, aY, at, cF, cG, cH, aZ, a0, cI, cJ int32
	var z, A, v, eX, c, eY, eZ, e0, e1, J, cK, e2, cL, cM, cN, K int32
	var cO, cP, cQ, a1, cR, e3, cS, e4, e5, e6, cT, e7, cU, a2, e8, e9 int32
	var a3, au, cV, cW, cX, cY, cZ, ab, c0, av, aw, fa, fb, c1, s, c2 int32
	var c3, c4, fc, c5, c6, c7, c8, c9, a4, da, fd, db, fe, i, dc, a5 int32
	var ac, ax, a6, a7, p, j, ff, fg, fh, fi, L, dd, fj, de, df, dg int32
	var N, dh, di, dj, a8, dk, fk, fl, fm, fn, dl, fo, dm, a9, fp, fq int32
	var ba, ay, dn, do, dp, dq, ad, ae, w, fr, d, fs, ft, fu, fv, O int32
	var dr, fw, ds, dt, du, P, dv, dw, dx, bb, dy, fx, dz, fy, fz, fA int32
	var dA, fB, dB, bc, fC, fD, bd, az, dC, dD, dE, dF, dG, dH, dI, aA int32
	var dJ, dK, Q, dL, fE, be int32
	dM = m.G0
	B = dM - 64
	m.G0 = B
	if l3 == 0 {
		goto aj
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	aB = dN + l2
C:
	R = 0
	bf = Fn4244(m, l1, l2, R, l3, 20153032, R, 2, R, R, B+12)
	a = m.M
	if bf == R {
		be = R
		goto D
	}
	aC = bf
	aD = aB
ak:
	aE = -1
	if aD != 0 {
		goto al
	}
	V = 20198636
	l = aE
k:
	bs = l0 + 24
	dY = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dY + 1
	bt = 2147483647
	if uint32(l) < uint32(bt) {
		goto am
	}
	t = bt
an:
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if V != 20198636 {
		goto ao
	}
	bu = 11
	if uint32(l) < uint32(bu) {
		goto ap
	}
	bv = bu
aq:
	W = bv + 1
	if -1 < W {
		goto ar
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	e = 0
E:
	if e != 0 {
		goto as
	}
	Q = 0
d:
	dL = l0 + 24
	fE = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = fE + -1
	be = Q
D:
	m.G0 = B + 64
	return be
aj:
	if l1 == 0 {
		aB = l2
		goto C
	}
	if 3 <= uint32(l2) {
		aB = l2
		goto C
	}
	aC = l1
	aD = l2
	goto ak
al:
	aF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aF != 0 {
		goto at
	}
	aG = 20198636
au:
	dO = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	x = Fn507(m, dO)
	a = m.M
	if x == 0 {
		goto F
	}
	if x != 0 {
		goto av
	}
	Fn4147(m, 16960771, 714)
	a = m.M
G:
	bn = -1
aw:
	ah = bn
H:
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto I
	}
	Fn2144(m, x)
	a = m.M
I:
	if ah == -1 {
		goto F
	}
	V = aG
	l = ah
	goto k
at:
	if aD == 1 {
		V = aF
		l = aE
		goto k
	}
	aG = aF
	goto au
F:
	aJ = 0
	dW = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = *(*int32)(unsafe.Add(a, uint32(dW+88)))
	if bq == aJ {
		br = aJ
		goto ax
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = dX
ax:
	if br != 0 {
		be = aJ
		goto D
	}
	V = aG
	l = aE
	goto k
av:
	dP = *(*int32)(unsafe.Add(a, uint32(x+4)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP+87))))
	if dQ&1 == 0 {
		dR = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, dR, 16951298)
		a = m.M
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if !(15 < uint32(af)) {
		dS = *(*int32)(unsafe.Add(a, uint32(x+12)))
		ah = dS * (1 - af&3)
		goto H
	}
	bg = 3
	bh = int32(uint32(af) >> (uint(bg) % 32))
	bi = af & bg
	bj = bh<<2 + x
	dT = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	aH = dT
	aI = bj + 4
	bk = bh + -1
ay:
	if 3 < uint32(aH) {
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aI)))
	ag = dU | aH<<30
	bl = bk + -1
	if 0 < bl {
		aH = ag
		aI = aI + -4
		bk = bl
		goto ay
	}
	if ag < 0 {
		goto az
	}
	ah = ag * (1 - bi)
	goto H
l:
	dV = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, dV, 16803312)
	a = m.M
	goto G
az:
	if uint32(bi) < 2 {
		goto l
	}
	bm = -2147483648
	if ag == bm {
		bn = bm
		goto aw
	}
	goto l
am:
	t = l
	goto an
a:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if dJ <= 1073741823 {
		goto aA
	}
	Q = 0
	goto d
ao:
	cc = 0
	eA = Fn516(m, V, B+20, cc)
	a = m.M
	if eA != 0 {
		Q = cc
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+28))
	switch aS {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	cY = 11
	if uint32(l) < uint32(cY) {
		goto aD
	}
	cZ = cY
aE:
	ab = cZ + 1
	if -1 < ab {
		goto aF
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	i = 0
J:
	if i == 0 {
		goto e
	}
	if l != 0 {
		goto aG
	}
	dc = 0
	ad = dc
	ae = dc
K:
	w = k - ad
	if -1 < w {
		goto aH
	}
	fr = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fr, 16907705)
	a = m.M
c:
	dE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dE {
		goto e
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dF
	if dF != 0 {
		goto e
	}
	dI = i
aI:
	Fn2144(m, dI)
	a = m.M
e:
	aA = 0
m:
	Fn515(m, B+20)
	a = m.M
	Q = aA
	goto d
as:
	if l != 0 {
		goto aJ
	}
	ao = 0
aK:
	if ao < k {
		goto aL
	}
	U = t
f:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = U
	Q = e
	goto d
ap:
	bv = l
	goto aq
ar:
	bw = 0
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6])))
	if aj == bw {
		goto aM
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[6]))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7]))) = d0 + -1
	Fn2197(m, aj)
	a = m.M
	q = aj
aN:
	if W != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
aP:
	bC = *(*int32)(unsafe.Add(a, _consts[5]))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+3836)))
	bE = bD + 4
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aK = q + -8
	*(*int32)(unsafe.Add(a, uint32(bF))) = aK
	bG = q + -4
	d2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF | d2&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = W
	*(*int32)(unsafe.Add(a, uint32(q+8))) = W
	bH = bC + 3824
	d3 = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = d3 + 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = bD
	*(*int32)(unsafe.Add(a, uint32(bE))) = aK
	e = q
	goto E
L:
	e = bB
	goto E
aM:
	bx = Fn4220(m, 20187664)
	a = m.M
	if bx == 0 {
		bB = bw
		goto L
	}
	q = bx
	goto aN
aO:
	by = Fn2363(m, W, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = by
	if by != 0 {
		goto aP
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		goto M
	}
	Fn2144(m, q)
	a = m.M
M:
	d1 = Fn4137(m)
	a = m.M
	bB = d1
	goto L
aJ:
	bI = 0
	ak = bI
	S = bI
aQ:
	if k <= ak {
		C = ak
		goto N
	}
	al = ak
aR:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(y+al))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4<<2)+uint32(_consts[0]))))
	if d5&8 == 0 {
		C = al
		goto N
	}
	bJ = al + 1
	if k != bJ {
		al = bJ
		goto aR
	}
	U = S
	goto f
aS:
	ao = T
	goto aK
N:
	if C == k {
		U = S
		goto f
	}
	aL = C + 1
	if aL < k {
		goto aT
	}
	X = aL
aU:
	if C == X+-1 {
		T = X
		goto n
	}
	am = aL
aV:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(y+am))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6<<2)+uint32(_consts[0]))))
	if d7&8 != 0 {
		goto aW
	}
	bK = am + 1
	if X == bK {
		T = X
		goto n
	}
	am = bK
	goto aV
n:
	u = T - C
	if -1 < u {
		goto aX
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, d8, 16907705)
	a = m.M
	goto a
aT:
	X = k
	goto aU
aW:
	T = am
	goto n
aX:
	f = Fn2147(m, 20152128)
	a = m.M
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 0
	if -1 < u {
		goto aY
	}
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ea, 16907759)
	a = m.M
	E = d9
o:
	*(*int32)(unsafe.Add(a, uint32(f+28))) = E
	if E != 0 {
		goto aZ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ == 0 {
		goto O
	}
	goto a
aY:
	if u == 0 {
		E = 20268832
		goto o
	}
	if !(uint32(u) < 2147483631) {
		eb = 0
		ec = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, ec, 16928966)
		a = m.M
		E = eb
		goto o
	}
	D = Fn2372(m, u+17)
	a = m.M
	if D == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 20154224
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < bL {
		goto a1
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = bL + 1
a1:
	Fn2197(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(D+8))) = u
	ed = 0
	*(*uint8)(unsafe.Add(a, uint32(D+u+16))) = uint8(ed)
	bN = D
a2:
	bO = bN
a3:
	E = bO
	goto o
a0:
	bM = Fn4137(m)
	a = m.M
	if bM != 0 {
		bN = bM
		goto a2
	}
	bO = 0
	goto a3
g:
	bY = S + 1
	if bY != t {
		ak = T
		S = bY
		goto aQ
	}
	goto aS
a4:
	if 1073741823 < an {
		goto g
	}
	bX = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
	goto g
O:
	Fn2144(m, f)
	a = m.M
	goto a
aZ:
	bR = 16
	aM = E + bR
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aM
	*(*int32)(unsafe.Add(a, uint32(f+bR))) = aM
	bS = 8
	ee = *(*int32)(unsafe.Add(a, uint32(E+bS)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = ee
	*(*int32)(unsafe.Add(a, uint32(f+bS))) = u
	bT = y + C
	if bT == 0 {
		goto p
	}
	if T == C {
		goto p
	}
	if u == 0 {
		goto p
	}
	base.MemoryCopy(m, aM, bT, u)
p:
	if !(11 < uint32(S)) {
		ef = *(*int32)(unsafe.Add(a, uint32(e+12)))
		*(*int32)(unsafe.Add(a, uint32(ef+S<<2))) = f
		goto g
	}
	if f == 0 {
		goto P
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+84)))
	if eh&33554432 == 0 {
		goto P
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bU + 1
a5:
	ei = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bV = e + 8
	aN = *(*int32)(unsafe.Add(a, uint32(bV)))
	if ei <= aN {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = aN + 1
	ej = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(ej+aN<<2))) = f
	aO = 0
Q:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		goto a4
	}
	if 1073741823 < an {
		goto a
	}
	bW = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bW
	if bW != 0 {
		goto a
	}
	goto O
P:
	Fn4147(m, 16960581, 569)
	a = m.M
	aO = -1
	goto Q
a6:
	ek = Fn1566(m, e, f)
	a = m.M
	aO = ek
	goto Q
aL:
	o = k - ao
	ap = y + ao
a7:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el<<2)+uint32(_consts[0]))))
	if em&8 == 0 {
		goto a8
	}
	bZ = o + -1
	if bZ != 0 {
		o = bZ
		ap = ap + 1
		goto a7
	}
	U = t
	goto f
a8:
	if o == 0 {
		U = t
		goto f
	}
	if !(-1 < o) {
		en = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, en, 16907705)
		a = m.M
		goto a
	}
	b = Fn2147(m, 20152128)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	if -1 < o {
		goto a9
	}
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ep, 16907759)
	a = m.M
	G = eo
q:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = G
	if G != 0 {
		goto ba
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b4 {
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	if b5 != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
a9:
	if o == 0 {
		G = 20268832
		goto q
	}
	if !(uint32(o) < 2147483631) {
		eq = 0
		er = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, er, 16928966)
		a = m.M
		G = eq
		goto q
	}
	F = Fn2372(m, o+17)
	a = m.M
	if F == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 20154224
	b0 = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < b0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = b0 + 1
bc:
	Fn2197(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(F+8))) = o
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(F+o+16))) = uint8(es)
	b2 = F
bd:
	b3 = b2
be:
	G = b3
	goto q
bb:
	b1 = Fn4137(m)
	a = m.M
	if b1 != 0 {
		b2 = b1
		goto bd
	}
	b3 = 0
	goto be
ba:
	b6 = 16
	aP = G + b6
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aP
	*(*int32)(unsafe.Add(a, uint32(b+b6))) = aP
	b7 = 8
	et = *(*int32)(unsafe.Add(a, uint32(G+b7)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = et
	*(*int32)(unsafe.Add(a, uint32(b+b7))) = o
	if o == 0 {
		goto bf
	}
	base.MemoryCopy(m, aP, ap, o)
bf:
	if 11 < uint32(l) {
		goto bg
	}
	eu = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(eu+t<<2))) = b
r:
	U = t + 1
	goto f
bg:
	if b == 0 {
		goto R
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+84)))
	if ew&33554432 == 0 {
		goto R
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b8 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b8 + 1
bh:
	ex = *(*int32)(unsafe.Add(a, uint32(e+16)))
	b9 = e + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ex <= aQ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = aQ + 1
	ey = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(ey+aQ<<2))) = b
	aR = 0
S:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aR == 0 {
		goto bj
	}
	if 1073741823 < aq {
		goto a
	}
	ca = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	if ca != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
R:
	Fn4147(m, 16960581, 569)
	a = m.M
	aR = -1
	goto S
bi:
	ez = Fn1566(m, e, b)
	a = m.M
	aR = ez
	goto S
bj:
	if 1073741823 < aq {
		goto r
	}
	cb = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cb
	if cb != 0 {
		goto r
	}
	Fn2144(m, b)
	a = m.M
	goto r
b:
	dG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dG {
		goto e
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dH
	if dH != 0 {
		goto e
	}
	dI = g
	goto aI
aC:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ce = 11
	if uint32(l) < uint32(ce) {
		goto bk
	}
	cf = ce
bl:
	Y = cf + 1
	if -1 < Y {
		goto bm
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	g = 0
T:
	if g == 0 {
		goto e
	}
	cs = 0
	if 1 <= k {
		goto bn
	}
	z = cs
	A = 0
h:
	if k < z {
		cX = A
		goto U
	}
	v = k - z
	if -1 < v {
		goto bo
	}
	eX = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, eX, 16907705)
	a = m.M
	goto b
aB:
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, eC, 16862115)
	a = m.M
	aA = eB
	goto m
bk:
	cf = l
	goto bl
bm:
	cg = 0
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	if as == cg {
		goto bp
	}
	eE = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6]))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7]))) = eF + -1
	Fn2197(m, as)
	a = m.M
	r = as
bq:
	if Y != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(r+12))) = 0
bs:
	cm = *(*int32)(unsafe.Add(a, _consts[5]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+3836)))
	co = cn + 4
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aT = r + -8
	*(*int32)(unsafe.Add(a, uint32(cp))) = aT
	cq = r + -4
	eH = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cp | eH&3
	*(*int32)(unsafe.Add(a, uint32(r+16))) = Y
	*(*int32)(unsafe.Add(a, uint32(r+8))) = Y
	cr = cm + 3824
	eI = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = eI + 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cn
	*(*int32)(unsafe.Add(a, uint32(co))) = aT
	g = r
	goto T
V:
	g = cl
	goto T
bp:
	ch = Fn4220(m, 20187664)
	a = m.M
	if ch == 0 {
		cl = cg
		goto V
	}
	r = ch
	goto bq
br:
	ci = Fn2363(m, Y, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+12))) = ci
	if ci != 0 {
		goto bs
	}
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		goto W
	}
	Fn2144(m, r)
	a = m.M
W:
	eG = Fn4137(m)
	a = m.M
	cl = eG
	goto V
bn:
	ct = 0
	if l == ct {
		z = cs
		A = ct
		goto h
	}
	cu = 0
	aU = t
	Z = cu
	aa = cu
bt:
	aV = y + Z
	n = 0
bu:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV+n))))
	if eJ != eD&255 {
		goto bv
	}
	if -1 < n {
		goto bw
	}
	eK = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, eK, 16907705)
	a = m.M
	goto b
bx:
	z = a0 + 1
	A = aZ
	goto h
bv:
	cJ = n + 1
	if k-Z != cJ {
		n = cJ
		goto bu
	}
	z = Z
	A = aa
	goto h
bw:
	h = Fn2147(m, 20152128)
	a = m.M
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 0
	if -1 < n {
		goto by
	}
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, eM, 16907759)
	a = m.M
	I = eL
s:
	*(*int32)(unsafe.Add(a, uint32(h+28))) = I
	if I != 0 {
		goto bz
	}
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA == 0 {
		goto X
	}
	goto b
by:
	if n == 0 {
		I = 20268832
		goto s
	}
	if !(uint32(n) < 2147483631) {
		eN = 0
		eO = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, eO, 16928966)
		a = m.M
		I = eN
		goto s
	}
	H = Fn2372(m, n+17)
	a = m.M
	if H == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 20154224
	cv = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < cv {
		goto bB
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = cv + 1
bB:
	Fn2197(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(H+8))) = n
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(H+n+16))) = uint8(eP)
	cx = H
bC:
	cy = cx
bD:
	I = cy
	goto s
bA:
	cw = Fn4137(m)
	a = m.M
	if cw != 0 {
		cx = cw
		goto bC
	}
	cy = 0
	goto bD
i:
	cH = 1
	aZ = aa + cH
	a0 = Z + n
	cI = a0 + cH
	if k <= cI {
		goto bE
	}
	if aU < 2 {
		goto bx
	}
	aU = aU + -1
	Z = cI
	aa = aZ
	goto bt
bF:
	if 1073741823 < at {
		goto i
	}
	cG = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
	goto i
X:
	Fn2144(m, h)
	a = m.M
	goto b
bz:
	cB = 16
	aW = I + cB
	*(*int32)(unsafe.Add(a, uint32(h+20))) = aW
	*(*int32)(unsafe.Add(a, uint32(h+cB))) = aW
	cC = 8
	eQ = *(*int32)(unsafe.Add(a, uint32(I+cC)))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = eQ
	*(*int32)(unsafe.Add(a, uint32(h+cC))) = n
	if aV == 0 {
		goto t
	}
	if n == 0 {
		goto t
	}
	if n == 0 {
		goto t
	}
	base.MemoryCopy(m, aW, aV, n)
t:
	if !(11 < aa) {
		eR = *(*int32)(unsafe.Add(a, uint32(g+12)))
		*(*int32)(unsafe.Add(a, uint32(eR+aa<<2))) = h
		goto i
	}
	if h == 0 {
		goto Y
	}
	eS = *(*int32)(unsafe.Add(a, uint32(g+4)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS+84)))
	if eT&33554432 == 0 {
		goto Y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cD + 1
bG:
	eU = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cE = g + 8
	aX = *(*int32)(unsafe.Add(a, uint32(cE)))
	if eU <= aX {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = aX + 1
	eV = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(eV+aX<<2))) = h
	aY = 0
Z:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY == 0 {
		goto bF
	}
	if 1073741823 < at {
		goto b
	}
	cF = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cF
	if cF != 0 {
		goto b
	}
	goto X
Y:
	Fn4147(m, 16960581, 569)
	a = m.M
	aY = -1
	goto Z
bH:
	eW = Fn1566(m, g, h)
	a = m.M
	aY = eW
	goto Z
bE:
	z = a0 + 1
	A = aZ
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = cX
	aA = g
	goto m
bo:
	c = Fn2147(m, 20152128)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 0
	if -1 < v {
		goto bI
	}
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, eZ, 16907759)
	a = m.M
	K = eY
u:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = K
	if K != 0 {
		goto bJ
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		goto b
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
bI:
	if v == 0 {
		K = 20268832
		goto u
	}
	if !(uint32(v) < 2147483631) {
		e0 = 0
		e1 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, e1, 16928966)
		a = m.M
		K = e0
		goto u
	}
	J = Fn2372(m, v+17)
	a = m.M
	if J == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 20154224
	cK = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < cK {
		goto bL
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = cK + 1
bL:
	Fn2197(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(J+8))) = v
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(J+v+16))) = uint8(e2)
	cM = J
bM:
	cN = cM
bN:
	K = cN
	goto u
bK:
	cL = Fn4137(m)
	a = m.M
	if cL != 0 {
		cM = cL
		goto bM
	}
	cN = 0
	goto bN
bJ:
	cQ = 16
	a1 = K + cQ
	*(*int32)(unsafe.Add(a, uint32(c+20))) = a1
	*(*int32)(unsafe.Add(a, uint32(c+cQ))) = a1
	cR = 8
	e3 = *(*int32)(unsafe.Add(a, uint32(K+cR)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e3
	*(*int32)(unsafe.Add(a, uint32(c+cR))) = v
	if k == z {
		goto v
	}
	cS = y + z
	if cS == 0 {
		goto v
	}
	if v == 0 {
		goto v
	}
	base.MemoryCopy(m, a1, cS, v)
v:
	if 11 < A {
		goto bO
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(e4+A<<2))) = c
w:
	cX = A + 1
	goto U
bO:
	if c == 0 {
		goto aa
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+84)))
	if e6&33554432 == 0 {
		goto aa
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 1
bP:
	e7 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cU = g + 8
	a2 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if e7 <= a2 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = a2 + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(e8+a2<<2))) = c
	a3 = 0
ab:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 == 0 {
		goto bR
	}
	if 1073741823 < au {
		goto b
	}
	cV = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
aa:
	Fn4147(m, 16960581, 569)
	a = m.M
	a3 = -1
	goto ab
bQ:
	e9 = Fn1566(m, g, c)
	a = m.M
	a3 = e9
	goto ab
bR:
	if 1073741823 < au {
		goto w
	}
	cW = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cW
	if cW != 0 {
		goto w
	}
	Fn2144(m, c)
	a = m.M
	goto w
aD:
	cZ = l
	goto aE
aF:
	c0 = 0
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[6])))
	if aw == c0 {
		goto bS
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[6]))) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[7]))) = fb + -1
	Fn2197(m, aw)
	a = m.M
	s = aw
bT:
	if ab != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(s+12))) = 0
bV:
	c6 = *(*int32)(unsafe.Add(a, _consts[5]))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6+3836)))
	c8 = c7 + 4
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	a4 = s + -8
	*(*int32)(unsafe.Add(a, uint32(c9))) = a4
	da = s + -4
	fd = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = c9 | fd&3
	*(*int32)(unsafe.Add(a, uint32(s+16))) = ab
	*(*int32)(unsafe.Add(a, uint32(s+8))) = ab
	db = c6 + 3824
	fe = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = fe + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = c7
	*(*int32)(unsafe.Add(a, uint32(c8))) = a4
	i = s
	goto J
ac:
	i = c5
	goto J
bS:
	c1 = Fn4220(m, 20187664)
	a = m.M
	if c1 == 0 {
		c5 = c0
		goto ac
	}
	s = c1
	goto bT
bU:
	c2 = Fn2363(m, ab, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+12))) = c2
	if c2 != 0 {
		goto bV
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		goto ad
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		goto ad
	}
	Fn2144(m, s)
	a = m.M
ad:
	fc = Fn4137(m)
	a = m.M
	c5 = fc
	goto ac
aG:
	a5 = 0
	ac = a5
	ax = a5
	a6 = a5
bW:
	a7 = y + ac
	p = Fn708(m, a7, k-ac, cd, aS, -1, 1)
	a = m.M
	if p < 0 {
		ad = ac
		ae = ax
		goto K
	}
	j = Fn2147(m, 20152128)
	a = m.M
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j+24))) = 0
	if -1 < p {
		goto bX
	}
	ff = 0
	fg = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fg, 16907759)
	a = m.M
	N = ff
x:
	*(*int32)(unsafe.Add(a, uint32(j+28))) = N
	if N != 0 {
		goto bY
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto c
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di == 0 {
		goto ae
	}
	goto c
bZ:
	ad = dp
	ae = t
	goto K
bX:
	if p == 0 {
		N = 20268832
		goto x
	}
	if !(uint32(p) < 2147483631) {
		fh = 0
		fi = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, fi, 16928966)
		a = m.M
		N = fh
		goto x
	}
	L = Fn2372(m, p+17)
	a = m.M
	if L == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 20154224
	dd = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < dd {
		goto b1
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = dd + 1
b1:
	Fn2197(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(L+8))) = p
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(L+p+16))) = uint8(fj)
	df = L
b2:
	dg = df
b3:
	N = dg
	goto x
b0:
	de = Fn4137(m)
	a = m.M
	if de != 0 {
		df = de
		goto b2
	}
	dg = 0
	goto b3
j:
	dp = ac + aS + p
	dq = ax + 1
	if t != dq {
		ac = dp
		ax = dq
		a6 = a6 + 4
		goto bW
	}
	goto bZ
b4:
	if 1073741823 < ay {
		goto j
	}
	do = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
	goto j
ae:
	Fn2144(m, j)
	a = m.M
	goto c
bY:
	dj = 16
	a8 = N + dj
	*(*int32)(unsafe.Add(a, uint32(j+20))) = a8
	*(*int32)(unsafe.Add(a, uint32(j+dj))) = a8
	dk = 8
	fk = *(*int32)(unsafe.Add(a, uint32(N+dk)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = fk
	*(*int32)(unsafe.Add(a, uint32(j+dk))) = p
	if a7 == 0 {
		goto y
	}
	if p == 0 {
		goto y
	}
	if p == 0 {
		goto y
	}
	base.MemoryCopy(m, a8, a7, p)
y:
	if !(11 < uint32(ax)) {
		fl = *(*int32)(unsafe.Add(a, uint32(i+12)))
		*(*int32)(unsafe.Add(a, uint32(fl+a6))) = j
		goto j
	}
	if j == 0 {
		goto af
	}
	fm = *(*int32)(unsafe.Add(a, uint32(i+4)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+84)))
	if fn&33554432 == 0 {
		goto af
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dl {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dl + 1
b5:
	fo = *(*int32)(unsafe.Add(a, uint32(i+16)))
	dm = i + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if fo <= a9 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = a9 + 1
	fp = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(fp+a9<<2))) = j
	ba = 0
ag:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if ba == 0 {
		goto b4
	}
	if 1073741823 < ay {
		goto c
	}
	dn = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dn
	if dn != 0 {
		goto c
	}
	goto ae
af:
	Fn4147(m, 16960581, 569)
	a = m.M
	ba = -1
	goto ag
b6:
	fq = Fn1566(m, i, j)
	a = m.M
	ba = fq
	goto ag
aH:
	d = Fn2147(m, 20152128)
	a = m.M
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 0
	if -1 < w {
		goto b7
	}
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ft, 16907759)
	a = m.M
	P = fs
z:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = P
	if P != 0 {
		goto b8
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dv {
		goto c
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dw
	if dw != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
b7:
	if w == 0 {
		P = 20268832
		goto z
	}
	if !(uint32(w) < 2147483631) {
		fu = 0
		fv = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, fv, 16928966)
		a = m.M
		P = fu
		goto z
	}
	O = Fn2372(m, w+17)
	a = m.M
	if O == 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(O+4))) = 20154224
	dr = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < dr {
		goto ca
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = dr + 1
ca:
	Fn2197(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(O+8))) = w
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(O+w+16))) = uint8(fw)
	dt = O
cb:
	du = dt
cc:
	P = du
	goto z
b9:
	ds = Fn4137(m)
	a = m.M
	if ds != 0 {
		dt = ds
		goto cb
	}
	du = 0
	goto cc
b8:
	dx = 16
	bb = P + dx
	*(*int32)(unsafe.Add(a, uint32(d+20))) = bb
	*(*int32)(unsafe.Add(a, uint32(d+dx))) = bb
	dy = 8
	fx = *(*int32)(unsafe.Add(a, uint32(P+dy)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = fx
	*(*int32)(unsafe.Add(a, uint32(d+dy))) = w
	if k == ad {
		goto A
	}
	dz = y + ad
	if dz == 0 {
		goto A
	}
	if w == 0 {
		goto A
	}
	base.MemoryCopy(m, bb, dz, w)
A:
	if 11 < uint32(ae) {
		goto cd
	}
	fy = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(fy+ae<<2))) = d
B:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ae + 1
	aA = i
	goto m
cd:
	if d == 0 {
		goto ah
	}
	fz = *(*int32)(unsafe.Add(a, uint32(i+4)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz+84)))
	if fA&33554432 == 0 {
		goto ah
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dA + 1
ce:
	fB = *(*int32)(unsafe.Add(a, uint32(i+16)))
	dB = i + 8
	bc = *(*int32)(unsafe.Add(a, uint32(dB)))
	if fB <= bc {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = bc + 1
	fC = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(fC+bc<<2))) = d
	bd = 0
ai:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd == 0 {
		goto cg
	}
	if 1073741823 < az {
		goto c
	}
	dC = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	if dC != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
ah:
	Fn4147(m, 16960581, 569)
	a = m.M
	bd = -1
	goto ai
cf:
	fD = Fn1566(m, i, d)
	a = m.M
	bd = fD
	goto ai
cg:
	if 1073741823 < az {
		goto B
	}
	dD = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dD
	if dD != 0 {
		goto B
	}
	Fn2144(m, d)
	a = m.M
	goto B
aA:
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		Q = 0
		goto d
	}
	Fn2144(m, e)
	a = m.M
	Q = 0
	goto d
}
func Fn1220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dt, b, o, du, dv, l, aT, K, L, dw, dx, aU, q, aV, aW, aX int32
	var aY, aa, aZ, dy, a0, dz, e, a1, dA, dB, a2, a3, a4, ab, a5, j int32
	var N, dC, a6, ac, ad, a7, a8, a9, ae, ba, dD, bb, af, ag, dE, dF int32
	var O, bc, dG, ah, bd, be, f, bf, dH, dI, bg, dJ, t, dK, dL, dM int32
	var y, ai, bh, bi, dN, dO, aj, z, P, bj, bk, bl, bm, bn, bo, bp int32
	var dP, bq, dQ, br, bs, bt, dR, dS, bu, dT, bv, ak, dU, dV, al, bw int32
	var bx, by, am, bz, bA, bB, u, v, bC, i, an, bD, dW, dX, bE, bF int32
	var ao, dY, dZ, bG, bH, d0, bI, ap, d1, bJ, aq, bK, bL, bM, bN, Q int32
	var bO, g, d2, d3, bP, d4, R, bQ, bR, bS, d5, d6, bT, d7, d8, ar int32
	var as, bU, bV, at, d, n, d9, ea, S, T, eb, ec, bW, bX, au, A int32
	var bY, bZ, b0, b1, b2, av, b3, ed, b4, ee, B, aw, b5, b6, ax, p int32
	var b7, k, b8, ef, b9, eg, ca, r, s, ay, cb, cc, cd, ce, C, cf int32
	var cg, eh, ei, ch, ci, cj, ej, ek, el, D, w, U, ck, cl, cm, cn int32
	var E, V, co, cp, az, cq, cr, cs, ct, F, cu, cv, cw, em, aA, aB int32
	var cx, cy, G, aC, cz, cA, aD, cB, cC, H, cD, cE, en, aE, cF, cG int32
	var aF, cH, cI, cJ, aG, aH, cK, eo, cL, cM, ep, eq, er, es, et, W int32
	var aI, cN, cO, eu, h, aJ, cP, cQ, aK, cR, cS, cT, ev, ew, ex, ey int32
	var ez, aL, cU, cV, aM, cW, cX, cY, cZ, c0, c1, I, c2, c3, x, c4 int32
	var eA, eB, eC, X, c5, Y, eD, aN, c6, eE, aO, c7, c8, aP, c9, eF int32
	var da, aQ, db, aR, dc, dd, aS, de, df, dg, dh, eG, di, eH, dj, dk int32
	var eI, Z, dl, dm, dn, do, eJ, dp, dq, J, dr, ds, c int32
	_, _ = er, ez
	dt = m.G0
	b = dt - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if o != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	du = *(*int32)(unsafe.Add(a, _consts[3]))
	dv = Fn4103(m, du, 16809377, b)
	a = m.M
	c = dv
a:
	m.G0 = b + 96
	return c
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l3
	l = 0
	aT = 0
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	if L == aT {
		goto ac
	}
	dw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6]))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7]))) = dx + -1
	Fn2197(m, L)
	a = m.M
	q = L
ad:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = 0
	aV = *(*int32)(unsafe.Add(a, _consts[5]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+3836)))
	aX = aW + 4
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aa = q + -8
	*(*int32)(unsafe.Add(a, uint32(aY))) = aa
	aZ = q + -4
	dy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY | dy&3
	*(*int32)(unsafe.Add(a, uint32(q+16))) = l
	*(*int32)(unsafe.Add(a, uint32(q+8))) = l
	a0 = aV + 3824
	dz = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = dz + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX))) = aa
	e = q
ae:
	if e == 0 {
		c = l
		goto a
	}
	a1 = 4
	dA = *(*int32)(unsafe.Add(a, uint32(l3+a1)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+87))))
	if dB&a1 == 0 {
		a3 = b + 88
		a4 = 1
		goto af
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if a2 < 1 {
		goto r
	}
	a3 = l3 + 16
	a4 = a2
af:
	ab = a3
	a5 = a4
ag:
	j = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	N = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dC = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if dC < 0 {
		goto s
	}
	if N == 20179100 {
		goto ah
	}
	a6 = 20179100
	ac = *(*int32)(unsafe.Add(a, uint32(N+172)))
	if ac != 0 {
		goto ai
	}
	ad = N
aj:
	if ad != a6 {
		goto ak
	}
	ag = 1
t:
	if ag == 0 {
		goto h
	}
ah:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(j+24))))
	if dE != 1 {
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if dF != 20216096 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		f = O
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bc + 1
	f = O
u:
	bf = 4
	dH = *(*int32)(unsafe.Add(a, uint32(f+bf)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH+87))))
	if dI&bf == 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bg == 0 {
		goto al
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f+bg<<2+12)))
	if dJ == 20214836 {
		goto v
	}
al:
	t = 2147483647
	dK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK+87))))
	if dL&2 != 0 {
		goto am
	}
	Fn4147(m, 16960581, 1095)
	a = m.M
	z = -1
f:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < z {
		goto an
	}
	if 1073741823 < P {
		goto w
	}
	bj = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto w
	}
	Fn2144(m, f)
	a = m.M
w:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		c = l
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl == 0 {
		goto i
	}
	c = l
	goto a
ao:
	e = aT
	goto ae
ac:
	aU = Fn4220(m, 20187664)
	a = m.M
	if aU == 0 {
		goto ao
	}
	q = aU
	goto ad
j:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = 0
	if u == v {
		c = v
		goto a
	}
	bC = 1
	if o < bC {
		g = u
		goto x
	}
	i = u
	an = l2 + 16
	bD = o
ap:
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	dX = Fn2158(m, dW, 20281924, b+92)
	a = m.M
	if -1 < dX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		c = v
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		c = v
		goto a
	}
	Fn2144(m, i)
	a = m.M
	c = v
	goto a
y:
	Fn2144(m, e)
	a = m.M
	u = bB
	goto j
r:
	am = Fn570(m, e)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		u = am
		goto j
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		u = am
		goto j
	}
	bB = am
	goto y
g:
	by = a5 + -1
	if by != 0 {
		ab = ab + 4
		a5 = by
		goto ag
	}
	goto r
i:
	bB = 0
	goto y
s:
	if j == 0 {
		goto z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR+84)))
	if dS&33554432 == 0 {
		goto z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bu + 1
ar:
	dT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bv = e + 8
	ak = *(*int32)(unsafe.Add(a, uint32(bv)))
	if dT <= ak {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ak + 1
	dU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(dU+ak<<2))) = j
	al = 0
A:
	if -1 < al {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		c = l
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		c = l
		goto a
	}
	goto i
b:
	bp = 0
	dP = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = *(*int32)(unsafe.Add(a, uint32(dP+88)))
	if bq == bp {
		br = bp
		goto at
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	br = dQ
at:
	if br == 0 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		c = l
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt == 0 {
		goto i
	}
	c = l
	goto a
h:
	dG = Fn2158(m, j, 20282012, b+92)
	a = m.M
	if dG < 1 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ah != 20198636 {
		goto au
	}
	bd = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, _consts[10])) = be
	if be != 0 {
		goto b
	}
	Fn2144(m, 20198636)
	a = m.M
	goto b
k:
	ag = af
	goto t
ai:
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if a9 < 1 {
		af = a8
		goto k
	}
	ae = ac + 16
	ba = a9
av:
	dD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dD == a6 {
		goto aw
	}
	bb = ba + -1
	if bb == 0 {
		af = a8
		goto k
	}
	ae = ae + 4
	ba = bb
	goto av
ax:
	af = 0
	goto k
ak:
	a7 = *(*int32)(unsafe.Add(a, uint32(ad+128)))
	if a7 != 0 {
		ad = a7
		goto aj
	}
	goto ax
aw:
	ag = 1
	goto t
au:
	if ah == 0 {
		goto b
	}
	f = ah
	goto u
v:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
am:
	if e != f {
		goto ay
	}
	dM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = Fn1569(m, e, 0, dM)
	a = m.M
	if y != 0 {
		goto az
	}
	z = -1
	goto f
l:
	z = aj
	goto f
ay:
	if f != 0 {
		goto aA
	}
	dN = Fn1574(m, e, t, t, 0)
	a = m.M
	z = dN
	goto f
az:
	ai = Fn1574(m, e, t, t, y)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		aj = ai
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		aj = ai
		goto l
	}
	Fn2144(m, y)
	a = m.M
	z = ai
	goto f
aA:
	dO = Fn1574(m, e, t, t, f)
	a = m.M
	aj = dO
	goto l
an:
	if 1073741823 < P {
		goto g
	}
	bm = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
	goto g
z:
	Fn4147(m, 16960581, 569)
	a = m.M
	al = -1
	goto A
as:
	dV = Fn1566(m, e, j)
	a = m.M
	al = dV
	goto A
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	d2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+84)))
	bP = d3 & 67108864
	if bP == 0 {
		R = bC
		goto aB
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	R = d4
aB:
	if R == o {
		goto aC
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto B
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto B
	}
	Fn2144(m, g)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	if o < R {
		goto aD
	}
	bS = 16786262
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS
	d5 = *(*int32)(unsafe.Add(a, _consts[3]))
	d6 = Fn4103(m, d5, 16942713, b+48)
	a = m.M
	c = d6
	goto a
aF:
	g = Q
	goto x
aq:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ao != 0 {
		goto aG
	}
	Q = i
C:
	bO = bD + -1
	if bO != 0 {
		i = Q
		an = an + 4
		bD = bO
		goto ap
	}
	goto aF
aG:
	if ao == 20198636 {
		Q = i
		goto C
	}
	dY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+84)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	if dZ&67108864 != 0 {
		goto aH
	}
	bG = 17037668
aI:
	bH = b + 64
	d0 = m.G0
	bI = 16
	ap = d0 - bI
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bH
	d1 = *(*int32)(unsafe.Add(a, _consts[2]))
	bJ = Fn868(m, d1, ao, bG, bH)
	a = m.M
	m.G0 = ap + bI
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bK {
		goto D
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bL
	if bL != 0 {
		goto D
	}
	Fn2144(m, aq)
	a = m.M
D:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto E
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto E
	}
	Fn2144(m, i)
	a = m.M
E:
	if bJ == 0 {
		c = v
		goto a
	}
	Q = bJ
	goto C
aH:
	bG = 16984738
	goto aI
aC:
	bT = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7+87))))
	if d8&2 == bT {
		at = l1
		d = bT
		goto F
	}
	ar = Fn570(m, l1)
	a = m.M
	if ar != 0 {
		at = ar
		d = ar
		goto F
	}
	as = 0
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		c = as
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		c = as
		goto a
	}
	Fn2144(m, g)
	a = m.M
	c = as
	goto a
aD:
	bS = 16783138
	goto aE
F:
	n = *(*int32)(unsafe.Add(a, uint32(at+8)))
	if n != 0 {
		goto aJ
	}
	B = 20309452
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	if B == 0 {
		goto aK
	}
	if n < 1 {
		Z = g
		goto aL
	}
	if bP != 0 {
		goto aM
	}
	aw = b + 84
aN:
	b5 = 16
	b6 = 0
	ax = b6
	p = b6
aO:
	b7 = at + b5 + ax<<2
	k = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = k + 4
	ef = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ef+84)))
	if -1 < b9 {
		goto aP
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ca {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ca + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(eg+p<<2+16))) = k
G:
	dj = p + 1
aR:
	dk = ax + 1
	if dk != n {
		ax = dk
		p = dj
		goto aO
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Z = eI
aL:
	dl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dl {
		goto H
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dm
	if dm != 0 {
		goto H
	}
	Fn2144(m, Z)
	a = m.M
H:
	if d == 0 {
		goto n
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		goto n
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		goto n
	}
	Fn2144(m, d)
	a = m.M
n:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = eJ
	goto a
aJ:
	if !(-1 < n) {
		Fn4147(m, 16960884, 40)
		a = m.M
		B = 0
		goto m
	}
	if 20 < uint32(n) {
		goto aS
	}
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[5]))
	S = ea + n<<3
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[11])))
	if T == d9 {
		goto I
	}
	eb = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[11]))) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12]))) = ec + -1
	Fn2197(m, T)
	a = m.M
	au = T
aT:
	*(*int32)(unsafe.Add(a, uint32(au+12))) = -1
	A = au
aU:
	bY = n << 2
	if bY == 0 {
		goto aV
	}
	base.MemoryFill(m, A+16, int32(0), bY)
aV:
	bZ = *(*int32)(unsafe.Add(a, _consts[5]))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+3836)))
	b1 = b0 + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	av = A + -8
	*(*int32)(unsafe.Add(a, uint32(b2))) = av
	b3 = A + -4
	ed = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 | ed&3
	b4 = bZ + 3824
	ee = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ee + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = b0
	*(*int32)(unsafe.Add(a, uint32(b1))) = av
	B = A
	goto m
J:
	B = 0
	goto m
aW:
	bX = Fn4137(m)
	a = m.M
	if bX != 0 {
		A = bX
		goto aU
	}
	goto J
I:
	bW = Fn4222(m, 20216096, n)
	a = m.M
	if bW != 0 {
		au = bW
		goto aT
	}
	goto J
aS:
	if 536870907 < uint32(n) {
		goto aW
	}
	goto I
aK:
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dp {
		goto K
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dq
	if dq != 0 {
		goto K
	}
	Fn2144(m, g)
	a = m.M
K:
	J = 0
	if d == J {
		c = J
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		c = J
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds != 0 {
		c = J
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = J
	goto a
aM:
	aw = g + 16
	goto aN
aP:
	if b9&100663296 == 0 {
		goto aX
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	s = Fn1220(m, l0, k, l2, r)
	a = m.M
	if s != 0 {
		goto aY
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cb {
		goto L
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cc
	if cc != 0 {
		goto L
	}
	Fn2144(m, ay)
	a = m.M
L:
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cd {
		goto M
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ce
	if ce != 0 {
		goto M
	}
	Fn2144(m, r)
	a = m.M
M:
	C = 0
	if d == C {
		c = C
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cf {
		c = C
		goto a
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cg
	if cg != 0 {
		c = C
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = C
	goto a
N:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(eH+p<<2+16))) = di
	goto G
aX:
	cw = Fn2158(m, k, 20281868, b+92)
	a = m.M
	if cw < 1 {
		G = cw
		goto o
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aA = Fn2163(m, em)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cx {
		G = aA
		goto o
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cy
	if cy != 0 {
		G = aA
		goto o
	}
	Fn2144(m, aB)
	a = m.M
	G = aA
o:
	if -1 < G {
		goto aZ
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cz {
		goto O
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cA
	if cA != 0 {
		goto O
	}
	Fn2144(m, aC)
	a = m.M
O:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cB = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cB {
		goto P
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cC
	if cC != 0 {
		goto P
	}
	Fn2144(m, aD)
	a = m.M
P:
	H = 0
	if d == H {
		c = H
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cD {
		c = H
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cE
	if cE != 0 {
		c = H
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = H
	goto a
aY:
	eh = *(*int32)(unsafe.Add(a, uint32(b8)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh+87))))
	if ei&4 != 0 {
		di = s
		goto N
	}
	if s != 0 {
		goto a0
	}
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[2]))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+88)))
	if cj == ch {
		goto a1
	}
	ej = *(*int32)(unsafe.Add(a, uint32(cj+4)))
	if ej != 0 {
		E = ch
		goto d
	}
a1:
	ek = 0
	el = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, ci, el, 16920368)
	a = m.M
	V = ek
Q:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto R
	}
	Fn2144(m, s)
	a = m.M
R:
	if V != 0 {
		di = V
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cq {
		goto S
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cr
	if cr != 0 {
		goto S
	}
	Fn2144(m, az)
	a = m.M
S:
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cs {
		goto T
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ct
	if ct != 0 {
		goto T
	}
	Fn2144(m, r)
	a = m.M
T:
	F = 0
	if d == F {
		c = F
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		c = F
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	if cv != 0 {
		c = F
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = F
	goto a
d:
	V = E
	goto Q
a0:
	D = 0
	w = Fn1558(m, D)
	a = m.M
	if w == D {
		E = D
		goto d
	}
	U = Fn1575(m, w, s)
	a = m.M
	if U != 0 {
		goto a2
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		E = D
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		E = D
		goto d
	}
	Fn2144(m, w)
	a = m.M
	V = 0
	goto Q
a2:
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cm {
		goto U
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	if cn != 0 {
		goto U
	}
	Fn2144(m, U)
	a = m.M
U:
	E = w
	goto d
aZ:
	en = Fn2158(m, k, 20281972, b+92)
	a = m.M
	if -1 < en {
		goto a3
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cF {
		goto V
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cG
	if cG != 0 {
		goto V
	}
	Fn2144(m, aE)
	a = m.M
V:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cH {
		goto c
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cI
	if cI != 0 {
		goto c
	}
	Fn2144(m, aF)
	a = m.M
c:
	if d == 0 {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dh
	if dh != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	c = 0
	goto a
a4:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(eG+p<<2+16))) = h
	goto G
a3:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cJ == 0 {
		goto a5
	}
	if o < 1 {
		goto a6
	}
	aG = aw
	aH = l2 + b5
	cK = o
a7:
	eo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eo == k {
		goto a8
	}
	cL = 4
	cM = cK + -1
	if cM != 0 {
		aG = aG + cL
		aH = aH + cL
		cK = cM
		goto a7
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	ep = 0
	eq = *(*int32)(unsafe.Add(a, _consts[3]))
	er = Fn4103(m, eq, 16964699, b+32)
	a = m.M
	W = ep
a9:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cN {
		h = W
		goto p
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cO
	if cO != 0 {
		h = W
		goto p
	}
	Fn2144(m, aI)
	a = m.M
	h = W
p:
	if h != 0 {
		goto ba
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cP {
		goto W
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cQ
	if cQ != 0 {
		goto W
	}
	Fn2144(m, aJ)
	a = m.M
W:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cR {
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = cS
	if cS != 0 {
		goto c
	}
	Fn2144(m, aK)
	a = m.M
	goto c
a5:
	eu = Fn1221(m, k, l2, aw)
	a = m.M
	h = eu
	goto p
a8:
	es = *(*int32)(unsafe.Add(a, uint32(aG)))
	et = Fn862(m, cJ, es)
	a = m.M
	W = et
	goto a9
ba:
	if G == 0 {
		goto a4
	}
	cT = 4
	ev = *(*int32)(unsafe.Add(a, uint32(h+cT)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev+87))))
	if ew&cT != 0 {
		goto bb
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	ey = *(*int32)(unsafe.Add(a, _consts[3]))
	ez = Fn4103(m, ey, 16976104, b+16)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cU {
		goto X
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cV
	if cV != 0 {
		goto X
	}
	Fn2144(m, aL)
	a = m.M
X:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cW {
		goto Y
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cX
	if cX != 0 {
		goto Y
	}
	Fn2144(m, aM)
	a = m.M
Y:
	if d == 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cY {
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cZ
	if cZ != 0 {
		goto q
	}
	Fn2144(m, d)
	a = m.M
q:
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		goto e
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c1
	if c1 != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
	c = 0
	goto a
bb:
	I = b + 88
	c2 = h + 16
	c3 = 8
	x = *(*int32)(unsafe.Add(a, uint32(h+c3)))
	c4 = -1
	eA = *(*int32)(unsafe.Add(a, uint32(I)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+c3)))
	eC = Fn2591(m, I, x+eB+c4)
	a = m.M
	if eC != 0 {
		aR = c4
		goto bc
	}
	if x < 1 {
		goto Z
	}
	if x == 1 {
		c9 = 0
		goto bd
	}
	X = p<<2 + 20
	c5 = 0
	Y = c2
be:
	eD = *(*int32)(unsafe.Add(a, uint32(I)))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c6 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c6 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(eD+X+-4))) = aN
	eE = *(*int32)(unsafe.Add(a, uint32(I)))
	aO = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c7 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c7 + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(eE+X))) = aO
	c8 = 8
	aP = c5 + 2
	if x&2147483646 != aP {
		X = X + c8
		c5 = aP
		Y = Y + c8
		goto be
	}
	if x&1 == 0 {
		goto Z
	}
	c9 = aP
bd:
	eF = *(*int32)(unsafe.Add(a, uint32(I)))
	da = c9 << 2
	aQ = *(*int32)(unsafe.Add(a, uint32(c2+da)))
	db = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < db {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = db + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(eF+p<<2+da+16))) = aQ
Z:
	aR = x + p
bc:
	dc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dc {
		goto aa
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dd
	if dd != 0 {
		goto aa
	}
	Fn2144(m, h)
	a = m.M
aa:
	if -1 < aR {
		dj = aR
		goto aR
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	de = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < de {
		goto c
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = df
	if df != 0 {
		goto c
	}
	Fn2144(m, aS)
	a = m.M
	goto c
}
func Fn2529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aV, Q, A, D, aW, R, aX, E, aY, F, k, aZ, a0, S, T, g int32
	var U, a1, B, a2, a3, a4, a5, a6, V, W, a7, u, G, X, Y, H int32
	var v, C, b, w, c, I, Z, a8, aa, a9, ba, l, bb, bc, ab, ac int32
	var e, bd, n, ad, ae, J, af, ag, ah, ai, aj, ak, al, am, an, d int32
	var K, ao, be, ap, bf, bg, bh, aq, o, bi, bj, ar, as, f, bk, p int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, h, aE, aF, aG, aH int32
	var L, i, j, N, aI, aJ, aK, aL, q, r, s, O, x, y, z, aM int32
	var aN, aO, aP, aQ, aR, P, aS, aT, aU, t int32
	_ = a5
	aV = m.G0
	Q = 16
	A = aV - Q
	m.G0 = A
	D = *(*int32)(unsafe.Add(a, uint32(l0+Q)))
	if D != 20198636 {
		goto v
	}
	X = 20252448
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Y <= 1073741823 {
		goto x
	}
	H = 20252432
y:
	v = l1
	C = X
	b = H
	w = H
	c = l1
z:
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if I != 20198636 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Z {
		d = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Z + 1
	d = w
a:
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if K != 20198636 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		h = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ao + 1
	h = v
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	*(*int32)(unsafe.Add(a, uint32(l4))) = C
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		t = 0
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	L = 0
	if aH == L {
		aT = L
		aU = b
		goto k
	}
	t = L
e:
	m.G0 = A + 16
	return t
k:
	Fn2144(m, aU)
	a = m.M
	t = aT
	goto e
l:
	if y == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto f
	}
	Fn2144(m, y)
	a = m.M
f:
	if z == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto g
	}
	Fn2144(m, z)
	a = m.M
g:
	aQ = -1
	if x == 0 {
		t = aQ
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		t = aQ
		goto e
	}
	P = -1
	aS = aR + P
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		t = P
		goto e
	}
	aT = P
	aU = x
	goto k
d:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	x = q
	y = r
	z = s
	goto l
v:
	aW = *(*int32)(unsafe.Add(a, uint32(D+4)))
	R = *(*int32)(unsafe.Add(a, uint32(aW+48)))
	if R == 0 {
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(R+132)))
	if aX != 0 {
		goto D
	}
C:
	E = 0
	aY = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aY, 16943391)
	a = m.M
	q = E
	r = E
	s = E
	goto d
D:
	F = 0
	k = Fn507(m, D)
	a = m.M
	if k != 0 {
		goto E
	}
	g = 0
m:
	if g == 0 {
		U = 0
		q = U
		r = U
		s = F
		goto d
	}
	a1 = m.G0
	B = a1 - 16
	m.G0 = B
	a2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+87))))
	if a3&1 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	a5 = Fn4103(m, a4, 16976927, B)
	a = m.M
G:
	m.G0 = B + 16
	V = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if V != 0 {
		goto H
	}
	W = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4116(m, a7, 16875844)
	a = m.M
	q = W
	r = g
	s = W
	goto d
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aZ == 20189268 {
		g = k
		goto m
	}
	a0 = Fn1647(m, k)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto n
	}
	Fn2144(m, k)
	a = m.M
n:
	g = a0
	goto m
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = 1 - a6&3
	goto G
H:
	if -1 < V {
		X = g
		goto w
	}
	u = Fn1648(m, -1)
	a = m.M
	if u == 0 {
		q = 0
		r = g
		s = F
		goto d
	}
	G = Fn531(m, l1, u)
	a = m.M
	if G != 0 {
		v = u
		C = g
		b = u
		w = G
		c = G
		goto z
	}
	q = u
	r = g
	s = F
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y + 1
	H = 20252432
	goto y
h:
	q = b
	r = C
	s = c
	goto d
c:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = N
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto o
	}
	Fn2144(m, j)
	a = m.M
o:
	if i == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto i
	}
	Fn2144(m, i)
	a = m.M
i:
	x = b
	y = C
	z = c
	goto l
A:
	a8 = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(a8+48)))
	if aa == 0 {
		goto I
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aa+132)))
	if a9 != 0 {
		goto J
	}
I:
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, ba, 16943391)
	a = m.M
	goto h
J:
	l = Fn507(m, I)
	a = m.M
	if l != 0 {
		goto K
	}
	e = 0
p:
	if e == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bd&3 != 2 {
		goto L
	}
	n = Fn531(m, e, l1)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto q
	}
	Fn2144(m, e)
	a = m.M
q:
	if n == 0 {
		goto h
	}
	J = 0
	af = Fn2162(m, n, b, J)
	a = m.M
	if J <= af {
		goto M
	}
	i = J
	j = n
	goto c
K:
	bb = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bb == 20189268 {
		e = l
		goto p
	}
	bc = Fn1647(m, l)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto r
	}
	Fn2144(m, l)
	a = m.M
r:
	e = bc
	goto p
L:
	aj = 0
	ak = Fn2162(m, e, c, 4)
	a = m.M
	if aj <= ak {
		goto N
	}
	i = aj
	j = e
	goto c
M:
	if af == 0 {
		d = n
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 1
O:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		d = b
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		d = b
		goto a
	}
	Fn2144(m, n)
	a = m.M
	d = b
	goto a
N:
	if ak == 0 {
		d = e
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
P:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		d = c
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		d = c
		goto a
	}
	Fn2144(m, e)
	a = m.M
	d = c
	goto a
B:
	be = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(be+48)))
	if ap == 0 {
		goto Q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ap+132)))
	if bf != 0 {
		goto R
	}
Q:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bh, 16943391)
	a = m.M
	i = bg
	j = d
	goto c
R:
	aq = 0
	o = Fn507(m, K)
	a = m.M
	if o != 0 {
		goto S
	}
	f = 0
s:
	if f == 0 {
		i = aq
		j = d
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bk&3 != 2 {
		goto T
	}
	p = Fn531(m, f, l1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto t
	}
	Fn2144(m, f)
	a = m.M
t:
	if p == 0 {
		i = aq
		j = d
		goto c
	}
	av = 0
	aw = Fn2162(m, p, b, av)
	a = m.M
	if av <= aw {
		goto U
	}
	i = p
	j = d
	goto c
S:
	bi = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bi == 20189268 {
		f = o
		goto s
	}
	bj = Fn1647(m, o)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto u
	}
	Fn2144(m, o)
	a = m.M
u:
	f = bj
	goto s
T:
	aA = Fn2162(m, f, c, 4)
	a = m.M
	if 0 <= aA {
		goto V
	}
	i = f
	j = d
	goto c
U:
	if aw == 0 {
		h = p
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 1
W:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		h = b
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		h = b
		goto b
	}
	Fn2144(m, p)
	a = m.M
	h = b
	goto b
V:
	if aA == 0 {
		h = f
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
X:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		h = c
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		h = c
		goto b
	}
	Fn2144(m, f)
	a = m.M
	h = c
	goto b
}
func Fn3196(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, bz, dh, jh, bq, bA, bB, bC, n, o, bD, bE, bF, di, p, ji int32
	var jj, jk, j, dj, dk, dl, dm, jl, jm, dn, jn, do, dp, q, r, s int32
	var t, jo, jp, dq, dr, ds, ah, a6, bG, dt, du, dv, dw, U, dx, bH int32
	var dy, dz, dA, bI, a7, br, bs, bt, ai, jq, jr, js, k, jt, dB, dC int32
	var ju, jv, bJ, jw, jx, jy, jz, b, dD, bK, dE, jA, l, dF, jB, bL int32
	var aj, O, X, dG, jC, dH, dI, v, P, ak, Y, dJ, jD, dK, dL, jE int32
	var dM, jF, dN, dO, jG, bM, dP, a8, dQ, dR, al, am, jH, dS, jI, dT int32
	var jJ, jK, dU, bN, bO, an, dV, dW, bP, bQ, dX, jL, dY, dZ, d0, d1 int32
	var d2, w, x, jM, d3, jN, d4, jO, d5, jP, d6, jQ, jR, jS, jT, d7 int32
	var d8, jU, d9, ea, jV, bR, eb, a9, ec, ed, ao, ap, jW, ee, jX, jY int32
	var jZ, ef, bS, bT, aq, eg, eh, bU, bV, ei, j0, ej, ek, el, em, en int32
	var y, z, j1, eo, j2, ep, j3, j4, j5, j6, j7, j8, eq, er, j9, es int32
	var et, ka, eu, ev, ew, ba, ex, ey, ar, as, kb, ez, kc, eA, kd, ke int32
	var eB, bW, eC, bX, bY, bZ, kf, eD, eE, kg, eF, eG, kh, eH, eI, eJ int32
	var bb, eK, eL, at, au, ki, eM, kj, eN, kk, kl, eO, b0, eP, b1, b2 int32
	var b3, km, eQ, eR, kn, eS, eT, ko, eU, eV, eW, bc, eX, eY, av, aw int32
	var kp, eZ, kq, kr, ks, e0, b4, e1, b5, b6, b7, kt, e2, e3, ku, e4 int32
	var e5, kv, e6, e7, e8, bd, e9, fa, ax, ay, kw, fb, kx, fc, ky, kz int32
	var fd, b8, fe, b9, ca, cb, kA, ff, kB, kC, cc, az, Q, Z, fg, kD int32
	var fh, fi, A, R, aA, aa, fj, kE, fk, fl, kF, fm, kG, fn, fo, kH int32
	var cd, fp, be, fq, fr, aB, aC, kI, fs, kJ, ft, kK, kL, fu, ce, cf int32
	var aD, fv, fw, cg, ch, fx, kM, fy, fz, fA, fB, fC, B, C, kN, fD int32
	var kO, fE, kP, fF, kQ, fG, kR, kS, kT, kU, fH, fI, kV, fJ, fK, kW int32
	var ci, fL, bf, fM, fN, aE, aF, kX, fO, kY, kZ, k0, fP, cj, ck, aG int32
	var fQ, fR, cl, cm, fS, k1, fT, fU, fV, fW, fX, D, E, k2, fY, k3 int32
	var fZ, k4, k5, k6, k7, k8, k9, f0, f1, la, f2, f3, lb, f4, f5, f6 int32
	var bg, f7, f8, aH, aI, lc, f9, ld, ga, le, lf, gb, cn, gc, co, cp int32
	var cq, lg, gd, ge, lh, gf, gg, li, gh, gi, gj, bh, gk, gl, aJ, aK int32
	var lj, gm, lk, gn, ll, lm, gp, cr, gq, cs, ct, cu, ln, gr, gs, lo int32
	var gt, gu, lp, gv, gw, gx, bi, gy, gz, aL, aM, lq, gA, lr, ls, lt int32
	var gB, cv, gC, cw, cx, cy, lu, gD, gE, lv, gF, gG, lw, gH, gI, gJ int32
	var bj, gK, gL, aN, aO, lx, gM, ly, gN, lz, lA, gO, cz, gP, cA, cB int32
	var cC, lB, gQ, lC, cD, aP, S, ab, gR, lD, gS, gT, F, T, aQ, ac int32
	var gU, lE, gV, gW, lF, gX, lG, gY, gZ, lH, cE, g0, bk, g1, g2, aR int32
	var aS, lI, g3, lJ, g4, lK, lL, g5, cF, cG, aT, g6, g7, cH, cI, g8 int32
	var lM, g9, ha, hb, hc, hd, G, H, lN, he, lO, hf, lP, hg, lQ, hh int32
	var lR, lS, lT, lU, hi, hj, lV, hk, hl, lW, cJ, hm, bl, hn, ho, aU int32
	var aV, lX, hp, lY, lZ, l1, hq, cK, cL, aW, hr, hs, cM, cN, ht, l2 int32
	var hu, hv, hw, hx, hy, I, J, l3, hz, l4, hA, l5, l6, l7, l8, l9 int32
	var ma, hB, hC, mb, hD, hE, mc, hF, hG, hH, bm, hI, hJ, aX, aY, md int32
	var hK, me, hL, mf, mg, hM, cO, hN, cP, cQ, cR, mh, hO, hP, mi, hQ int32
	var hR, mj, hS, hT, hU, bn, hV, hW, aZ, a0, mk, hX, ml, hY, mm, mn int32
	var hZ, cS, h0, cT, cU, cV, mo, h1, h2, mp, h3, h4, mq, h5, h6, h7 int32
	var bo, h8, h9, a1, a2, mr, ia, ms, mt, mu, ib, cW, ic, cX, cY, cZ int32
	var mv, id, ie, mw, ig, ih, mx, ii, ij, ik, bp, il, im, a3, a4, my int32
	var in, mz, io, mA, mB, ip, c0, iq, c1, c2, c3, mC, ir, is, K, ad int32
	var c4, a5, it, mD, bu, iu, iv, iw, c5, c6, c7, e, mE, mF, mG, h int32
	var mH, mI, mJ, mK, mL, mM, mN, ix, mO, mP, mQ, mR, mS, iy, mT, mU int32
	var mV, mW, mX, iz, mY, mZ, m0, m1, m2, m3, m4, m5, c8, m6, iA, m7 int32
	var m8, m9, na, nb, nc, nd, ne, nf, ae, ng, iB, nh, ni, nj, nk, nl int32
	var nm, nn, iC, no, np, nq, nr, ns, L, iD, iE, iF, nt, bv, iG, iH int32
	var c9, da, db, f, nu, nv, nw, i, nx, iI, iJ, ny, nz, nA, nB, iK int32
	var nC, nD, nE, iL, iM, nF, nG, nH, iN, bw, iO, nI, iP, dc, nJ, nK int32
	var nL, nM, iQ, V, nN, af, nO, iR, iS, nP, iT, nQ, iU, nR, nS, nT int32
	var nU, N, iV, iW, iX, nV, bx, iY, iZ, dd, de, df, d, nW, nX, nY int32
	var g, i0, nZ, n0, n1, n2, i1, n3, i2, i3, n4, n5, i4, i5, by, i6 int32
	var n6, dg, n7, n8, n9, i7, i8, W, i9, oa, ja, jb, ag, ob, jc, jd int32
	var oc, od, oe, of, og, oh, u, je, jf, jg int32
	_, _, _, _, _, _, _ = jE, kF, lF, mM, mW, m2, nc
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bz = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bz&32 == 0 {
		goto I
	}
	if bz&64 != 0 {
		goto J
	}
	dh = 28
K:
	bq = l0 + dh
L:
	if 1 <= c {
		goto M
	}
	bA = 0
	ds = bA
	ah = 127
	a6 = bA
	bG = bA
N:
	dt = ds & 1
	if dt != 0 {
		goto O
	}
	du = 0
P:
	if a6 != 0 {
		goto Q
	}
	dv = 0
R:
	dw = bG + dv
	U = dw + 2
	if U != 0 {
		goto S
	}
	b = 20275416
f:
	if b == 0 {
		jg = 0
		goto T
	}
	dD = 0
	bK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bK&32 == dD {
		goto U
	}
	if bK&64 != 0 {
		goto V
	}
	dE = 28
W:
	l = b + dE
X:
	dF = int32(uint32(bK)>>2) & 7
	if base.B2i32(a6 == dD)&base.B2i32(bG == c) == 0 {
		goto Y
	}
	switch dF + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 39
	cD = 1
	aP = 0
	if c == aP {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ab = S & 32
	if ab == 0 {
		goto ab
	}
	if S&64 != 0 {
		goto ac
	}
	gR = 28
ad:
	gS = l0 + gR
ae:
	gT = 7
	F = int32(uint32(S)>>2) & gT
	T = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aQ = int32(uint32(T)>>2) & gT
	ac = T & 32
	if ac == 0 {
		goto af
	}
	if T&64 != 0 {
		goto ag
	}
	gU = 28
ah:
	gV = b + gU
ai:
	if F != aQ {
		goto aj
	}
	gW = F * c
	if gW == 0 {
		goto k
	}
	base.MemoryCopy(m, gV+F*cD, gS+F*aP, gW)
k:
	*(*int32)(unsafe.Add(a, uint32(l+c<<2+4))) = 39
i:
	jg = b
T:
	return jg
I:
	jh = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bq = jh
	goto L
J:
	dh = 20
	goto K
M:
	bB = 0
	bC = bq
	n = 127
	o = bB
	bD = bB
	bE = bq
	bF = bq
	di = c
	p = bB
ak:
	switch int32(uint32(bz)>>2)&7 + -1 {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bC)))
	j = jk
l:
	dj = 2
	switch j + -9 {
	case 0, 1, 4:
		q = dj
		r = n
		s = o
		t = p
		goto d
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29:
		goto an
	case 25:
		goto ao
	case 30:
		goto ap
	default:
	}
	if j == 92 {
		q = dj
		r = n
		s = o
		t = p
		goto d
	}
an:
	if 32 <= uint32(j) {
		goto aq
	}
	q = 4
	r = n
	s = o
	t = p
d:
	if bD <= q^2147483647 {
		goto ar
	}
	jo = 0
	jp = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, jp, 16860402)
	a = m.M
	return jo
as:
	ds = base.B2i32(t != 0)
	ah = r
	a6 = s
	bG = dq
	goto N
am:
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	j = jj
	goto l
al:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	j = ji
	goto l
aq:
	if j != 127 {
		goto at
	}
	q = 4
	r = n
	s = o
	t = p
	goto d
ao:
	dl = 1
	q = dl
	r = n
	s = o
	t = p + dl
	goto d
ap:
	dk = 1
	q = dk
	r = n
	s = o + dk
	t = p
	goto d
at:
	dm = 1
	if uint32(j) < 127 {
		q = dm
		r = n
		s = o
		t = p
		goto d
	}
	if 1114111 < uint32(j) {
		dn = 0
		goto au
	}
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(j)>>6)&67108862)+uint32(_consts[13]))))
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(jl<<8|j&127<<1)+uint32(_consts[14]))))
	dn = jm
au:
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(dn<<4)+uint32(_consts[15]))))
	if int32(uint32(jn)>>10)&1 == 0 {
		goto av
	}
	if uint32(n) < uint32(j) {
		goto aw
	}
	do = n
ax:
	q = dm
	r = do
	s = o
	t = p
	goto d
av:
	if 256 <= uint32(j) {
		goto ay
	}
	q = 4
	r = n
	s = o
	t = p
	goto d
aw:
	do = j
	goto ax
ay:
	if uint32(j) < 65536 {
		goto az
	}
	dp = 10
aA:
	q = dp
	r = n
	s = o
	t = p
	goto d
az:
	dp = 6
	goto aA
ar:
	dq = q + bD
	dr = di + -1
	if dr != 0 {
		bC = bC + 4
		n = r
		o = s
		bD = dq
		bE = bE + 1
		bF = bF + 2
		di = dr
		p = t
		goto ak
	}
	goto as
O:
	du = a6
	goto P
Q:
	dv = du
	goto R
S:
	if 128 <= uint32(ah) {
		goto aB
	}
	dx = 1
	a7 = 20
	br = dx
	bs = 0
	bt = 64
	ai = dx
j:
	if -1 < U {
		goto aC
	}
	jq = 0
	jr = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, jr, 16786371)
	a = m.M
	b = jq
	goto f
aD:
	jy = 0
	jz = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, jz, 16786321)
	a = m.M
	b = jy
	goto f
aB:
	bH = 28
	if !(256 <= uint32(ah)) {
		dy = 1
		dz = 0
		a7 = bH
		br = dy
		bs = dz
		bt = dz
		ai = dy
		goto j
	}
	if !(65536 <= uint32(ah)) {
		dA = 0
		a7 = bH
		br = dA
		bs = 1
		bt = dA
		ai = 2
		goto j
	}
	if 1114112 <= uint32(ah) {
		goto aD
	}
	bI = 0
	a7 = bH
	br = bI
	bs = bI
	bt = bI
	ai = 4
	goto j
aC:
	if !(uint32(U) < uint32(int32(uint32(a7^2147483647)>>(uint(base.I32_ctz(ai))%32)))) {
		js = Fn4137(m)
		a = m.M
		b = js
		goto f
	}
	k = Fn2372(m, a7+ai*(dw+3))
	a = m.M
	if k == 0 {
		jt = Fn4137(m)
		a = m.M
		b = jt
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20225472
	dB = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < dB {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = dB + 1
aE:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = U
	dC = k + 16
	ju = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = ju&-256 | ai<<2 | bt | 32
	if !(127 < uint32(ah)) {
		jv = 0
		*(*uint8)(unsafe.Add(a, uint32(k+20+U))) = uint8(jv)
		b = k
		goto f
	}
	bJ = k + 28
	if br != 0 {
		jw = 0
		*(*uint8)(unsafe.Add(a, uint32(bJ+U))) = uint8(jw)
		*(*int64)(unsafe.Add(a, uint32(k+20))) = 0
		b = k
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(k+20))) = 0
	if bs != 0 {
		jx = 0
		*(*uint16)(unsafe.Add(a, uint32(bJ+U<<1))) = uint16(jx)
		b = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bJ+U<<2))) = 0
	b = k
	goto f
U:
	jA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	l = jA
	goto X
V:
	dE = 20
	goto W
Y:
	if dt != 0 {
		goto aF
	}
	is = 34
aG:
	if a6 != 0 {
		goto aH
	}
	K = 39
aI:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c4 = ad & 32
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch dF + -1 {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	if c4 == 0 {
		goto aL
	}
	if ad&64 != 0 {
		goto aM
	}
	iX = 28
aN:
	bx = l0 + iX
aO:
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	iY = l + 4
	if a5 < 1 {
		jf = iY
		goto aP
	}
	iZ = a5
	dd = bx
	de = bx
	df = bx
	d = iY
aQ:
	switch int32(uint32(ad)>>2)&7 + -1 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	nY = *(*int32)(unsafe.Add(a, uint32(df)))
	g = nY
m:
	if g == K {
		goto aT
	}
	if g != 92 {
		goto aU
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(d))) = 92
	*(*int32)(unsafe.Add(a, uint32(d+4))) = g
	u = d + 8
e:
	je = iZ + -1
	if je != 0 {
		iZ = je
		dd = dd + 2
		de = de + 1
		df = df + 4
		d = u
		goto aQ
	}
	jf = u
aP:
	*(*int32)(unsafe.Add(a, uint32(jf))) = K
	goto i
aa:
	kC = 39
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(kC)
	cc = 1
	az = 0
	if c == az {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Z = Q & 32
	if Z == 0 {
		goto aV
	}
	if Q&64 != 0 {
		goto aW
	}
	fg = 28
aX:
	fh = l0 + fg
aY:
	fi = 7
	A = int32(uint32(Q)>>2) & fi
	R = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aA = int32(uint32(R)>>2) & fi
	aa = R & 32
	if aa == 0 {
		goto aZ
	}
	if R&64 != 0 {
		goto a0
	}
	fj = 28
a1:
	fk = b + fj
a2:
	if A != aA {
		goto a3
	}
	fl = A * c
	if fl == 0 {
		goto n
	}
	base.MemoryCopy(m, fk+A*cc, fh+A*az, fl)
n:
	lC = 39
	*(*uint16)(unsafe.Add(a, uint32(l+c<<1+2))) = uint16(lC)
	goto i
Z:
	jB = 39
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(jB)
	bL = 1
	aj = 0
	if c == aj {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	X = O & 32
	if X == 0 {
		goto a4
	}
	if O&64 != 0 {
		goto a5
	}
	dG = 28
a6:
	dH = l0 + dG
a7:
	dI = 7
	v = int32(uint32(O)>>2) & dI
	P = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ak = int32(uint32(P)>>2) & dI
	Y = P & 32
	if Y == 0 {
		goto a8
	}
	if P&64 != 0 {
		goto a9
	}
	dJ = 28
ba:
	dK = b + dJ
bb:
	if v != ak {
		goto bc
	}
	dL = v * c
	if dL == 0 {
		goto o
	}
	base.MemoryCopy(m, dK+v*bL, dH+v*aj, dL)
o:
	kB = 39
	*(*uint8)(unsafe.Add(a, uint32(l+c+1))) = uint8(kB)
	goto i
c:
	goto o
a4:
	jC = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dH = jC
	goto a7
a5:
	dG = 20
	goto a6
a8:
	jD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dK = jD
	goto bb
a9:
	dJ = 20
	goto ba
bc:
	jE = base.B2i32(v != 1)
	if v != 1 {
		goto p
	}
	if ak != 2 {
		goto p
	}
	if Y == 0 {
		goto bd
	}
	if P&64 != 0 {
		goto be
	}
	dM = 28
bf:
	dN = b + dM
bg:
	if X == 0 {
		goto bh
	}
	if O&64 != 0 {
		goto bi
	}
	dO = 28
bj:
	bM = l0 + dO
bk:
	dP = dN + 2
	a8 = bM + aj
	dQ = a8 + c
	dR = a8 + c&-4
	if uint32(dR) <= uint32(a8) {
		bO = dP
		an = a8
		goto bl
	}
	al = dP
	am = a8
bm:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(jH)
	dS = 2
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(am+1))))
	*(*uint16)(unsafe.Add(a, uint32(al+dS))) = uint16(jI)
	dT = 4
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(am+dS))))
	*(*uint16)(unsafe.Add(a, uint32(al+dT))) = uint16(jJ)
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(am+3))))
	*(*uint16)(unsafe.Add(a, uint32(al+6))) = uint16(jK)
	dU = al + 8
	bN = am + dT
	if uint32(bN) < uint32(dR) {
		al = dU
		am = bN
		goto bm
	}
	bO = dU
	an = bN
bl:
	if uint32(dQ) <= uint32(an) {
		goto c
	}
	dV = c + aj + bM
	dW = (dV - an) & 7
	if dW != 0 {
		goto bn
	}
	d1 = an
	d2 = bO
bo:
	if 4294967288 < uint32(an-dV) {
		goto c
	}
	w = d1
	x = d2
bp:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(jM)
	d3 = 2
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	*(*uint16)(unsafe.Add(a, uint32(x+d3))) = uint16(jN)
	d4 = 4
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(w+d3))))
	*(*uint16)(unsafe.Add(a, uint32(x+d4))) = uint16(jO)
	d5 = 6
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	*(*uint16)(unsafe.Add(a, uint32(x+d5))) = uint16(jP)
	d6 = 8
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(w+d4))))
	*(*uint16)(unsafe.Add(a, uint32(x+d6))) = uint16(jQ)
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	*(*uint16)(unsafe.Add(a, uint32(x+10))) = uint16(jR)
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(w+d5))))
	*(*uint16)(unsafe.Add(a, uint32(x+12))) = uint16(jS)
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(w+7))))
	*(*uint16)(unsafe.Add(a, uint32(x+14))) = uint16(jT)
	d7 = w + d6
	if uint32(d7) < uint32(dQ) {
		w = d7
		x = x + 16
		goto bp
	}
	goto c
p:
	if v != 1 {
		goto q
	}
	if ak != 4 {
		goto q
	}
	if Y == 0 {
		goto bq
	}
	if P&64 != 0 {
		goto br
	}
	d8 = 28
bs:
	d9 = b + d8
bt:
	if X == 0 {
		goto bu
	}
	if O&64 != 0 {
		goto bv
	}
	ea = 28
bw:
	bR = l0 + ea
bx:
	eb = d9 + 4
	a9 = bR + aj
	ec = a9 + c
	ed = a9 + c&-4
	if uint32(ed) <= uint32(a9) {
		bT = eb
		aq = a9
		goto by
	}
	ao = eb
	ap = a9
bz:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*int32)(unsafe.Add(a, uint32(ao))) = jW
	ee = 4
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(ap+1))))
	*(*int32)(unsafe.Add(a, uint32(ao+ee))) = jX
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(ap+2))))
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = jY
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap+3))))
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = jZ
	ef = ao + 16
	bS = ap + ee
	if uint32(bS) < uint32(ed) {
		ao = ef
		ap = bS
		goto bz
	}
	bT = ef
	aq = bS
by:
	if uint32(ec) <= uint32(aq) {
		goto c
	}
	eg = c + aj + bR
	eh = (eg - aq) & 7
	if eh != 0 {
		goto bA
	}
	em = aq
	en = bT
bB:
	if 4294967288 < uint32(aq-eg) {
		goto c
	}
	y = em
	z = en
bC:
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*int32)(unsafe.Add(a, uint32(z))) = j1
	eo = 4
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	*(*int32)(unsafe.Add(a, uint32(z+eo))) = j2
	ep = 8
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	*(*int32)(unsafe.Add(a, uint32(z+ep))) = j3
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	*(*int32)(unsafe.Add(a, uint32(z+12))) = j4
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(y+eo))))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = j5
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	*(*int32)(unsafe.Add(a, uint32(z+20))) = j6
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	*(*int32)(unsafe.Add(a, uint32(z+24))) = j7
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(y+7))))
	*(*int32)(unsafe.Add(a, uint32(z+28))) = j8
	eq = y + ep
	if uint32(eq) < uint32(ec) {
		y = eq
		z = z + 32
		goto bC
	}
	goto c
bd:
	jF = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dN = jF
	goto bg
be:
	dM = 20
	goto bf
bh:
	jG = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bM = jG
	goto bk
bi:
	dO = 20
	goto bj
bn:
	bP = an
	bQ = bO
	dX = dW
bD:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint16)(unsafe.Add(a, uint32(bQ))) = uint16(jL)
	dY = bQ + 2
	dZ = bP + 1
	d0 = dX + -1
	if d0 != 0 {
		bP = dZ
		bQ = dY
		dX = d0
		goto bD
	}
	d1 = dZ
	d2 = dY
	goto bo
q:
	if v != 2 {
		goto r
	}
	if ak != 4 {
		goto r
	}
	if Y == 0 {
		goto bE
	}
	if P&64 != 0 {
		goto bF
	}
	er = 28
bG:
	es = b + er
bH:
	if X == 0 {
		goto bI
	}
	if O&64 != 0 {
		goto bJ
	}
	et = 28
bK:
	eu = l0 + et
bL:
	ev = es + 4
	ew = 1
	ba = eu + 0
	ex = ba + c<<(uint(ew)%32)
	ey = ba + c&2147483644<<(uint(ew)%32)
	if uint32(ey) <= uint32(ba) {
		eC = ev
		bX = ba
		goto bM
	}
	ar = ev
	as = ba
bN:
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	*(*int32)(unsafe.Add(a, uint32(ar))) = kb
	ez = 4
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(as+2))))
	*(*int32)(unsafe.Add(a, uint32(ar+ez))) = kc
	eA = 8
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(as+ez))))
	*(*int32)(unsafe.Add(a, uint32(ar+eA))) = kd
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(as+6))))
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = ke
	eB = ar + 16
	bW = as + eA
	if uint32(bW) < uint32(ey) {
		ar = eB
		as = bW
		goto bN
	}
	eC = eB
	bX = bW
bM:
	if uint32(ex) <= uint32(bX) {
		goto c
	}
	bY = eC
	bZ = bX
bO:
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	*(*int32)(unsafe.Add(a, uint32(bY))) = kf
	eD = bZ + 2
	if uint32(eD) < uint32(ex) {
		bY = bY + 4
		bZ = eD
		goto bO
	}
	goto c
bq:
	jU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d9 = jU
	goto bt
br:
	d8 = 20
	goto bs
bu:
	jV = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bR = jV
	goto bx
bv:
	ea = 20
	goto bw
bA:
	bU = aq
	bV = bT
	ei = eh
bP:
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	*(*int32)(unsafe.Add(a, uint32(bV))) = j0
	ej = bV + 4
	ek = bU + 1
	el = ei + -1
	if el != 0 {
		bU = ek
		bV = ej
		ei = el
		goto bP
	}
	em = ek
	en = ej
	goto bB
r:
	if v != 2 {
		goto s
	}
	if ak != 1 {
		goto s
	}
	if Y == 0 {
		goto bQ
	}
	if P&64 != 0 {
		goto bR
	}
	eE = 28
bS:
	eF = b + eE
bT:
	if X == 0 {
		goto bU
	}
	if O&64 != 0 {
		goto bV
	}
	eG = 28
bW:
	eH = l0 + eG
bX:
	eI = eF + bL
	eJ = 1
	bb = eH + 0
	eK = bb + c<<(uint(eJ)%32)
	eL = bb + c&2147483644<<(uint(eJ)%32)
	if uint32(eL) <= uint32(bb) {
		eP = eI
		b1 = bb
		goto bY
	}
	at = eI
	au = bb
bZ:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(ki)
	eM = 2
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(au+eM))))
	*(*uint8)(unsafe.Add(a, uint32(at+1))) = uint8(kj)
	eN = 4
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(au+eN))))
	*(*uint8)(unsafe.Add(a, uint32(at+eM))) = uint8(kk)
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(au+6))))
	*(*uint8)(unsafe.Add(a, uint32(at+3))) = uint8(kl)
	eO = at + eN
	b0 = au + 8
	if uint32(b0) < uint32(eL) {
		at = eO
		au = b0
		goto bZ
	}
	eP = eO
	b1 = b0
bY:
	if uint32(eK) <= uint32(b1) {
		goto c
	}
	b2 = eP
	b3 = b1
b0:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(km)
	eQ = b3 + 2
	if uint32(eQ) < uint32(eK) {
		b2 = b2 + 1
		b3 = eQ
		goto b0
	}
	goto c
bE:
	j9 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	es = j9
	goto bH
bF:
	er = 20
	goto bG
bI:
	ka = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	eu = ka
	goto bL
bJ:
	et = 20
	goto bK
s:
	if v != 4 {
		goto t
	}
	if ak != 1 {
		goto t
	}
	if Y == 0 {
		goto b1
	}
	if P&64 != 0 {
		goto b2
	}
	eR = 28
b3:
	eS = b + eR
b4:
	if X == 0 {
		goto b5
	}
	if O&64 != 0 {
		goto b6
	}
	eT = 28
b7:
	eU = l0 + eT
b8:
	eV = eS + bL
	eW = 2
	bc = eU + 0
	eX = bc + c<<(uint(eW)%32)
	eY = bc + c&1073741820<<(uint(eW)%32)
	if uint32(eY) <= uint32(bc) {
		e1 = eV
		b5 = bc
		goto b9
	}
	av = eV
	aw = bc
ca:
	kp = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(kp)
	eZ = 4
	kq = *(*int32)(unsafe.Add(a, uint32(aw+eZ)))
	*(*uint8)(unsafe.Add(a, uint32(av+1))) = uint8(kq)
	kr = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	*(*uint8)(unsafe.Add(a, uint32(av+2))) = uint8(kr)
	ks = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*uint8)(unsafe.Add(a, uint32(av+3))) = uint8(ks)
	e0 = av + eZ
	b4 = aw + 16
	if uint32(b4) < uint32(eY) {
		av = e0
		aw = b4
		goto ca
	}
	e1 = e0
	b5 = b4
b9:
	if uint32(eX) <= uint32(b5) {
		goto c
	}
	b6 = e1
	b7 = b5
cb:
	kt = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(kt)
	e2 = b7 + 4
	if uint32(e2) < uint32(eX) {
		b6 = b6 + 1
		b7 = e2
		goto cb
	}
	goto c
bQ:
	kg = *(*int32)(unsafe.Add(a, uint32(b+28)))
	eF = kg
	goto bT
bR:
	eE = 20
	goto bS
bU:
	kh = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	eH = kh
	goto bX
bV:
	eG = 20
	goto bW
t:
	if Y == 0 {
		goto cc
	}
	if P&64 != 0 {
		goto cd
	}
	e3 = 28
ce:
	e4 = b + e3
cf:
	if X == 0 {
		goto cg
	}
	if O&64 != 0 {
		goto ch
	}
	e5 = 28
ci:
	e6 = l0 + e5
cj:
	e7 = e4 + 2
	e8 = 2
	bd = e6 + 0
	e9 = bd + c<<(uint(e8)%32)
	fa = bd + c&1073741820<<(uint(e8)%32)
	if uint32(fa) <= uint32(bd) {
		fe = e7
		b9 = bd
		goto ck
	}
	ax = e7
	ay = bd
cl:
	kw = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(kw)
	fb = 4
	kx = *(*int32)(unsafe.Add(a, uint32(ay+fb)))
	*(*uint16)(unsafe.Add(a, uint32(ax+2))) = uint16(kx)
	fc = 8
	ky = *(*int32)(unsafe.Add(a, uint32(ay+fc)))
	*(*uint16)(unsafe.Add(a, uint32(ax+fb))) = uint16(ky)
	kz = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	*(*uint16)(unsafe.Add(a, uint32(ax+6))) = uint16(kz)
	fd = ax + fc
	b8 = ay + 16
	if uint32(b8) < uint32(fa) {
		ax = fd
		ay = b8
		goto cl
	}
	fe = fd
	b9 = b8
ck:
	if uint32(e9) <= uint32(b9) {
		goto c
	}
	ca = fe
	cb = b9
cm:
	kA = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*uint16)(unsafe.Add(a, uint32(ca))) = uint16(kA)
	ff = cb + 4
	if uint32(ff) < uint32(e9) {
		ca = ca + 2
		cb = ff
		goto cm
	}
	goto c
b1:
	kn = *(*int32)(unsafe.Add(a, uint32(b+28)))
	eS = kn
	goto b4
b2:
	eR = 20
	goto b3
b5:
	ko = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	eU = ko
	goto b8
b6:
	eT = 20
	goto b7
cc:
	ku = *(*int32)(unsafe.Add(a, uint32(b+28)))
	e4 = ku
	goto cf
cd:
	e3 = 20
	goto ce
cg:
	kv = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	e6 = kv
	goto cj
ch:
	e5 = 20
	goto ci
b:
	goto n
aV:
	kD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	fh = kD
	goto aY
aW:
	fg = 20
	goto aX
aZ:
	kE = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fk = kE
	goto a2
a0:
	fj = 20
	goto a1
a3:
	kF = base.B2i32(A != 1)
	if A != 1 {
		goto u
	}
	if aA != 2 {
		goto u
	}
	if aa == 0 {
		goto cn
	}
	if R&64 != 0 {
		goto co
	}
	fm = 28
cp:
	fn = b + fm
cq:
	if Z == 0 {
		goto cr
	}
	if Q&64 != 0 {
		goto cs
	}
	fo = 28
ct:
	cd = l0 + fo
cu:
	fp = fn + 2
	be = cd + az
	fq = be + c
	fr = be + c&-4
	if uint32(fr) <= uint32(be) {
		cf = fp
		aD = be
		goto cv
	}
	aB = fp
	aC = be
cw:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	*(*uint16)(unsafe.Add(a, uint32(aB))) = uint16(kI)
	fs = 2
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC+1))))
	*(*uint16)(unsafe.Add(a, uint32(aB+fs))) = uint16(kJ)
	ft = 4
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(aC+fs))))
	*(*uint16)(unsafe.Add(a, uint32(aB+ft))) = uint16(kK)
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(aC+3))))
	*(*uint16)(unsafe.Add(a, uint32(aB+6))) = uint16(kL)
	fu = aB + 8
	ce = aC + ft
	if uint32(ce) < uint32(fr) {
		aB = fu
		aC = ce
		goto cw
	}
	cf = fu
	aD = ce
cv:
	if uint32(fq) <= uint32(aD) {
		goto b
	}
	fv = c + az + cd
	fw = (fv - aD) & 7
	if fw != 0 {
		goto cx
	}
	fB = aD
	fC = cf
cy:
	if 4294967288 < uint32(aD-fv) {
		goto b
	}
	B = fB
	C = fC
cz:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(kN)
	fD = 2
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	*(*uint16)(unsafe.Add(a, uint32(C+fD))) = uint16(kO)
	fE = 4
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(B+fD))))
	*(*uint16)(unsafe.Add(a, uint32(C+fE))) = uint16(kP)
	fF = 6
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+3))))
	*(*uint16)(unsafe.Add(a, uint32(C+fF))) = uint16(kQ)
	fG = 8
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(B+fE))))
	*(*uint16)(unsafe.Add(a, uint32(C+fG))) = uint16(kR)
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(B+5))))
	*(*uint16)(unsafe.Add(a, uint32(C+10))) = uint16(kS)
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(B+fF))))
	*(*uint16)(unsafe.Add(a, uint32(C+12))) = uint16(kT)
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(B+7))))
	*(*uint16)(unsafe.Add(a, uint32(C+14))) = uint16(kU)
	fH = B + fG
	if uint32(fH) < uint32(fq) {
		B = fH
		C = C + 16
		goto cz
	}
	goto b
u:
	if A != 1 {
		goto v
	}
	if aA != 4 {
		goto v
	}
	if aa == 0 {
		goto cA
	}
	if R&64 != 0 {
		goto cB
	}
	fI = 28
cC:
	fJ = b + fI
cD:
	if Z == 0 {
		goto cE
	}
	if Q&64 != 0 {
		goto cF
	}
	fK = 28
cG:
	ci = l0 + fK
cH:
	fL = fJ + 4
	bf = ci + az
	fM = bf + c
	fN = bf + c&-4
	if uint32(fN) <= uint32(bf) {
		ck = fL
		aG = bf
		goto cI
	}
	aE = fL
	aF = bf
cJ:
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*int32)(unsafe.Add(a, uint32(aE))) = kX
	fO = 4
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(aF+1))))
	*(*int32)(unsafe.Add(a, uint32(aE+fO))) = kY
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(aF+2))))
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = kZ
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+3))))
	*(*int32)(unsafe.Add(a, uint32(aE+12))) = k0
	fP = aE + 16
	cj = aF + fO
	if uint32(cj) < uint32(fN) {
		aE = fP
		aF = cj
		goto cJ
	}
	ck = fP
	aG = cj
cI:
	if uint32(fM) <= uint32(aG) {
		goto b
	}
	fQ = c + az + ci
	fR = (fQ - aG) & 7
	if fR != 0 {
		goto cK
	}
	fW = aG
	fX = ck
cL:
	if 4294967288 < uint32(aG-fQ) {
		goto b
	}
	D = fW
	E = fX
cM:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*int32)(unsafe.Add(a, uint32(E))) = k2
	fY = 4
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(D+1))))
	*(*int32)(unsafe.Add(a, uint32(E+fY))) = k3
	fZ = 8
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	*(*int32)(unsafe.Add(a, uint32(E+fZ))) = k4
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(D+3))))
	*(*int32)(unsafe.Add(a, uint32(E+12))) = k5
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(D+fY))))
	*(*int32)(unsafe.Add(a, uint32(E+16))) = k6
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(D+5))))
	*(*int32)(unsafe.Add(a, uint32(E+20))) = k7
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(D+6))))
	*(*int32)(unsafe.Add(a, uint32(E+24))) = k8
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(D+7))))
	*(*int32)(unsafe.Add(a, uint32(E+28))) = k9
	f0 = D + fZ
	if uint32(f0) < uint32(fM) {
		D = f0
		E = E + 32
		goto cM
	}
	goto b
cn:
	kG = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fn = kG
	goto cq
co:
	fm = 20
	goto cp
cr:
	kH = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cd = kH
	goto cu
cs:
	fo = 20
	goto ct
cx:
	cg = aD
	ch = cf
	fx = fw
cN:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	*(*uint16)(unsafe.Add(a, uint32(ch))) = uint16(kM)
	fy = ch + 2
	fz = cg + 1
	fA = fx + -1
	if fA != 0 {
		cg = fz
		ch = fy
		fx = fA
		goto cN
	}
	fB = fz
	fC = fy
	goto cy
v:
	if A != 2 {
		goto w
	}
	if aA != 4 {
		goto w
	}
	if aa == 0 {
		goto cO
	}
	if R&64 != 0 {
		goto cP
	}
	f1 = 28
cQ:
	f2 = b + f1
cR:
	if Z == 0 {
		goto cS
	}
	if Q&64 != 0 {
		goto cT
	}
	f3 = 28
cU:
	f4 = l0 + f3
cV:
	f5 = f2 + 4
	f6 = 1
	bg = f4 + 0
	f7 = bg + c<<(uint(f6)%32)
	f8 = bg + c&2147483644<<(uint(f6)%32)
	if uint32(f8) <= uint32(bg) {
		gc = f5
		co = bg
		goto cW
	}
	aH = f5
	aI = bg
cX:
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	*(*int32)(unsafe.Add(a, uint32(aH))) = lc
	f9 = 4
	ld = int32(*(*uint16)(unsafe.Add(a, uint32(aI+2))))
	*(*int32)(unsafe.Add(a, uint32(aH+f9))) = ld
	ga = 8
	le = int32(*(*uint16)(unsafe.Add(a, uint32(aI+f9))))
	*(*int32)(unsafe.Add(a, uint32(aH+ga))) = le
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(aI+6))))
	*(*int32)(unsafe.Add(a, uint32(aH+12))) = lf
	gb = aH + 16
	cn = aI + ga
	if uint32(cn) < uint32(f8) {
		aH = gb
		aI = cn
		goto cX
	}
	gc = gb
	co = cn
cW:
	if uint32(f7) <= uint32(co) {
		goto b
	}
	cp = gc
	cq = co
cY:
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	*(*int32)(unsafe.Add(a, uint32(cp))) = lg
	gd = cq + 2
	if uint32(gd) < uint32(f7) {
		cp = cp + 4
		cq = gd
		goto cY
	}
	goto b
cA:
	kV = *(*int32)(unsafe.Add(a, uint32(b+28)))
	fJ = kV
	goto cD
cB:
	fI = 20
	goto cC
cE:
	kW = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ci = kW
	goto cH
cF:
	fK = 20
	goto cG
cK:
	cl = aG
	cm = ck
	fS = fR
cZ:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	*(*int32)(unsafe.Add(a, uint32(cm))) = k1
	fT = cm + 4
	fU = cl + 1
	fV = fS + -1
	if fV != 0 {
		cl = fU
		cm = fT
		fS = fV
		goto cZ
	}
	fW = fU
	fX = fT
	goto cL
w:
	if A != 2 {
		goto x
	}
	if aA != 1 {
		goto x
	}
	if aa == 0 {
		goto c0
	}
	if R&64 != 0 {
		goto c1
	}
	ge = 28
c2:
	gf = b + ge
c3:
	if Z == 0 {
		goto c4
	}
	if Q&64 != 0 {
		goto c5
	}
	gg = 28
c6:
	gh = l0 + gg
c7:
	gi = gf + cc
	gj = 1
	bh = gh + 0
	gk = bh + c<<(uint(gj)%32)
	gl = bh + c&2147483644<<(uint(gj)%32)
	if uint32(gl) <= uint32(bh) {
		gq = gi
		cs = bh
		goto c8
	}
	aJ = gi
	aK = bh
c9:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(lj)
	gm = 2
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(aK+gm))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+1))) = uint8(lk)
	gn = 4
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(aK+gn))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+gm))) = uint8(ll)
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(aK+6))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+3))) = uint8(lm)
	gp = aJ + gn
	cr = aK + 8
	if uint32(cr) < uint32(gl) {
		aJ = gp
		aK = cr
		goto c9
	}
	gq = gp
	cs = cr
c8:
	if uint32(gk) <= uint32(cs) {
		goto b
	}
	ct = gq
	cu = cs
da:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(ln)
	gr = cu + 2
	if uint32(gr) < uint32(gk) {
		ct = ct + 1
		cu = gr
		goto da
	}
	goto b
cO:
	la = *(*int32)(unsafe.Add(a, uint32(b+28)))
	f2 = la
	goto cR
cP:
	f1 = 20
	goto cQ
cS:
	lb = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f4 = lb
	goto cV
cT:
	f3 = 20
	goto cU
x:
	if A != 4 {
		goto y
	}
	if aA != 1 {
		goto y
	}
	if aa == 0 {
		goto db
	}
	if R&64 != 0 {
		goto dc
	}
	gs = 28
dd:
	gt = b + gs
de:
	if Z == 0 {
		goto df
	}
	if Q&64 != 0 {
		goto dg
	}
	gu = 28
dh:
	gv = l0 + gu
di:
	gw = gt + cc
	gx = 2
	bi = gv + 0
	gy = bi + c<<(uint(gx)%32)
	gz = bi + c&1073741820<<(uint(gx)%32)
	if uint32(gz) <= uint32(bi) {
		gC = gw
		cw = bi
		goto dj
	}
	aL = gw
	aM = bi
dk:
	lq = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(lq)
	gA = 4
	lr = *(*int32)(unsafe.Add(a, uint32(aM+gA)))
	*(*uint8)(unsafe.Add(a, uint32(aL+1))) = uint8(lr)
	ls = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	*(*uint8)(unsafe.Add(a, uint32(aL+2))) = uint8(ls)
	lt = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	*(*uint8)(unsafe.Add(a, uint32(aL+3))) = uint8(lt)
	gB = aL + gA
	cv = aM + 16
	if uint32(cv) < uint32(gz) {
		aL = gB
		aM = cv
		goto dk
	}
	gC = gB
	cw = cv
dj:
	if uint32(gy) <= uint32(cw) {
		goto b
	}
	cx = gC
	cy = cw
dl:
	lu = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(lu)
	gD = cy + 4
	if uint32(gD) < uint32(gy) {
		cx = cx + 1
		cy = gD
		goto dl
	}
	goto b
c0:
	lh = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gf = lh
	goto c3
c1:
	ge = 20
	goto c2
c4:
	li = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	gh = li
	goto c7
c5:
	gg = 20
	goto c6
y:
	if aa == 0 {
		goto dm
	}
	if R&64 != 0 {
		goto dn
	}
	gE = 28
do:
	gF = b + gE
dp:
	if Z == 0 {
		goto dq
	}
	if Q&64 != 0 {
		goto dr
	}
	gG = 28
ds:
	gH = l0 + gG
dt:
	gI = gF + 2
	gJ = 2
	bj = gH + 0
	gK = bj + c<<(uint(gJ)%32)
	gL = bj + c&1073741820<<(uint(gJ)%32)
	if uint32(gL) <= uint32(bj) {
		gP = gI
		cA = bj
		goto du
	}
	aN = gI
	aO = bj
dv:
	lx = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*uint16)(unsafe.Add(a, uint32(aN))) = uint16(lx)
	gM = 4
	ly = *(*int32)(unsafe.Add(a, uint32(aO+gM)))
	*(*uint16)(unsafe.Add(a, uint32(aN+2))) = uint16(ly)
	gN = 8
	lz = *(*int32)(unsafe.Add(a, uint32(aO+gN)))
	*(*uint16)(unsafe.Add(a, uint32(aN+gM))) = uint16(lz)
	lA = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	*(*uint16)(unsafe.Add(a, uint32(aN+6))) = uint16(lA)
	gO = aN + gN
	cz = aO + 16
	if uint32(cz) < uint32(gL) {
		aN = gO
		aO = cz
		goto dv
	}
	gP = gO
	cA = cz
du:
	if uint32(gK) <= uint32(cA) {
		goto b
	}
	cB = gP
	cC = cA
dw:
	lB = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*uint16)(unsafe.Add(a, uint32(cB))) = uint16(lB)
	gQ = cC + 4
	if uint32(gQ) < uint32(gK) {
		cB = cB + 2
		cC = gQ
		goto dw
	}
	goto b
db:
	lo = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gt = lo
	goto de
dc:
	gs = 20
	goto dd
df:
	lp = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	gv = lp
	goto di
dg:
	gu = 20
	goto dh
dm:
	lv = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gF = lv
	goto dp
dn:
	gE = 20
	goto do
dq:
	lw = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	gH = lw
	goto dt
dr:
	gG = 20
	goto ds
a:
	goto k
ab:
	lD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	gS = lD
	goto ae
ac:
	gR = 20
	goto ad
af:
	lE = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gV = lE
	goto ai
ag:
	gU = 20
	goto ah
aj:
	lF = base.B2i32(F != 1)
	if F != 1 {
		goto z
	}
	if aQ != 2 {
		goto z
	}
	if ac == 0 {
		goto dx
	}
	if T&64 != 0 {
		goto dy
	}
	gX = 28
dz:
	gY = b + gX
dA:
	if ab == 0 {
		goto dB
	}
	if S&64 != 0 {
		goto dC
	}
	gZ = 28
dD:
	cE = l0 + gZ
dE:
	g0 = gY + 2
	bk = cE + aP
	g1 = bk + c
	g2 = bk + c&-4
	if uint32(g2) <= uint32(bk) {
		cG = g0
		aT = bk
		goto dF
	}
	aR = g0
	aS = bk
dG:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(lI)
	g3 = 2
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(aS+1))))
	*(*uint16)(unsafe.Add(a, uint32(aR+g3))) = uint16(lJ)
	g4 = 4
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(aS+g3))))
	*(*uint16)(unsafe.Add(a, uint32(aR+g4))) = uint16(lK)
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(aS+3))))
	*(*uint16)(unsafe.Add(a, uint32(aR+6))) = uint16(lL)
	g5 = aR + 8
	cF = aS + g4
	if uint32(cF) < uint32(g2) {
		aR = g5
		aS = cF
		goto dG
	}
	cG = g5
	aT = cF
dF:
	if uint32(g1) <= uint32(aT) {
		goto a
	}
	g6 = c + aP + cE
	g7 = (g6 - aT) & 7
	if g7 != 0 {
		goto dH
	}
	hc = aT
	hd = cG
dI:
	if 4294967288 < uint32(aT-g6) {
		goto a
	}
	G = hc
	H = hd
dJ:
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(lN)
	he = 2
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	*(*uint16)(unsafe.Add(a, uint32(H+he))) = uint16(lO)
	hf = 4
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(G+he))))
	*(*uint16)(unsafe.Add(a, uint32(H+hf))) = uint16(lP)
	hg = 6
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	*(*uint16)(unsafe.Add(a, uint32(H+hg))) = uint16(lQ)
	hh = 8
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(G+hf))))
	*(*uint16)(unsafe.Add(a, uint32(H+hh))) = uint16(lR)
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	*(*uint16)(unsafe.Add(a, uint32(H+10))) = uint16(lS)
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(G+hg))))
	*(*uint16)(unsafe.Add(a, uint32(H+12))) = uint16(lT)
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(G+7))))
	*(*uint16)(unsafe.Add(a, uint32(H+14))) = uint16(lU)
	hi = G + hh
	if uint32(hi) < uint32(g1) {
		G = hi
		H = H + 16
		goto dJ
	}
	goto a
z:
	if F != 1 {
		goto A
	}
	if aQ != 4 {
		goto A
	}
	if ac == 0 {
		goto dK
	}
	if T&64 != 0 {
		goto dL
	}
	hj = 28
dM:
	hk = b + hj
dN:
	if ab == 0 {
		goto dO
	}
	if S&64 != 0 {
		goto dP
	}
	hl = 28
dQ:
	cJ = l0 + hl
dR:
	hm = hk + 4
	bl = cJ + aP
	hn = bl + c
	ho = bl + c&-4
	if uint32(ho) <= uint32(bl) {
		cL = hm
		aW = bl
		goto dS
	}
	aU = hm
	aV = bl
dT:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	*(*int32)(unsafe.Add(a, uint32(aU))) = lX
	hp = 4
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(aV+1))))
	*(*int32)(unsafe.Add(a, uint32(aU+hp))) = lY
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(aV+2))))
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = lZ
	l1 = int32(*(*uint8)(unsafe.Add(a, uint32(aV+3))))
	*(*int32)(unsafe.Add(a, uint32(aU+12))) = l1
	hq = aU + 16
	cK = aV + hp
	if uint32(cK) < uint32(ho) {
		aU = hq
		aV = cK
		goto dT
	}
	cL = hq
	aW = cK
dS:
	if uint32(hn) <= uint32(aW) {
		goto a
	}
	hr = c + aP + cJ
	hs = (hr - aW) & 7
	if hs != 0 {
		goto dU
	}
	hx = aW
	hy = cL
dV:
	if 4294967288 < uint32(aW-hr) {
		goto a
	}
	I = hx
	J = hy
dW:
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*int32)(unsafe.Add(a, uint32(J))) = l3
	hz = 4
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(I+1))))
	*(*int32)(unsafe.Add(a, uint32(J+hz))) = l4
	hA = 8
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	*(*int32)(unsafe.Add(a, uint32(J+hA))) = l5
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(I+3))))
	*(*int32)(unsafe.Add(a, uint32(J+12))) = l6
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(I+hz))))
	*(*int32)(unsafe.Add(a, uint32(J+16))) = l7
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(I+5))))
	*(*int32)(unsafe.Add(a, uint32(J+20))) = l8
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(I+6))))
	*(*int32)(unsafe.Add(a, uint32(J+24))) = l9
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(I+7))))
	*(*int32)(unsafe.Add(a, uint32(J+28))) = ma
	hB = I + hA
	if uint32(hB) < uint32(hn) {
		I = hB
		J = J + 32
		goto dW
	}
	goto a
dx:
	lG = *(*int32)(unsafe.Add(a, uint32(b+28)))
	gY = lG
	goto dA
dy:
	gX = 20
	goto dz
dB:
	lH = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cE = lH
	goto dE
dC:
	gZ = 20
	goto dD
dH:
	cH = aT
	cI = cG
	g8 = g7
dX:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	*(*uint16)(unsafe.Add(a, uint32(cI))) = uint16(lM)
	g9 = cI + 2
	ha = cH + 1
	hb = g8 + -1
	if hb != 0 {
		cH = ha
		cI = g9
		g8 = hb
		goto dX
	}
	hc = ha
	hd = g9
	goto dI
A:
	if F != 2 {
		goto B
	}
	if aQ != 4 {
		goto B
	}
	if ac == 0 {
		goto dY
	}
	if T&64 != 0 {
		goto dZ
	}
	hC = 28
d0:
	hD = b + hC
d1:
	if ab == 0 {
		goto d2
	}
	if S&64 != 0 {
		goto d3
	}
	hE = 28
d4:
	hF = l0 + hE
d5:
	hG = hD + 4
	hH = 1
	bm = hF + 0
	hI = bm + c<<(uint(hH)%32)
	hJ = bm + c&2147483644<<(uint(hH)%32)
	if uint32(hJ) <= uint32(bm) {
		hN = hG
		cP = bm
		goto d6
	}
	aX = hG
	aY = bm
d7:
	md = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	*(*int32)(unsafe.Add(a, uint32(aX))) = md
	hK = 4
	me = int32(*(*uint16)(unsafe.Add(a, uint32(aY+2))))
	*(*int32)(unsafe.Add(a, uint32(aX+hK))) = me
	hL = 8
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(aY+hK))))
	*(*int32)(unsafe.Add(a, uint32(aX+hL))) = mf
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(aY+6))))
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = mg
	hM = aX + 16
	cO = aY + hL
	if uint32(cO) < uint32(hJ) {
		aX = hM
		aY = cO
		goto d7
	}
	hN = hM
	cP = cO
d6:
	if uint32(hI) <= uint32(cP) {
		goto a
	}
	cQ = hN
	cR = cP
d8:
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = mh
	hO = cR + 2
	if uint32(hO) < uint32(hI) {
		cQ = cQ + 4
		cR = hO
		goto d8
	}
	goto a
dK:
	lV = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hk = lV
	goto dN
dL:
	hj = 20
	goto dM
dO:
	lW = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	cJ = lW
	goto dR
dP:
	hl = 20
	goto dQ
dU:
	cM = aW
	cN = cL
	ht = hs
d9:
	l2 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	*(*int32)(unsafe.Add(a, uint32(cN))) = l2
	hu = cN + 4
	hv = cM + 1
	hw = ht + -1
	if hw != 0 {
		cM = hv
		cN = hu
		ht = hw
		goto d9
	}
	hx = hv
	hy = hu
	goto dV
B:
	if F != 2 {
		goto C
	}
	if aQ != 1 {
		goto C
	}
	if ac == 0 {
		goto ea
	}
	if T&64 != 0 {
		goto eb
	}
	hP = 28
ec:
	hQ = b + hP
ed:
	if ab == 0 {
		goto ee
	}
	if S&64 != 0 {
		goto ef
	}
	hR = 28
eg:
	hS = l0 + hR
eh:
	hT = hQ + cD
	hU = 1
	bn = hS + 0
	hV = bn + c<<(uint(hU)%32)
	hW = bn + c&2147483644<<(uint(hU)%32)
	if uint32(hW) <= uint32(bn) {
		h0 = hT
		cT = bn
		goto ei
	}
	aZ = hT
	a0 = bn
ej:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(mk)
	hX = 2
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(a0+hX))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+1))) = uint8(ml)
	hY = 4
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(a0+hY))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+hX))) = uint8(mm)
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(a0+6))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+3))) = uint8(mn)
	hZ = aZ + hY
	cS = a0 + 8
	if uint32(cS) < uint32(hW) {
		aZ = hZ
		a0 = cS
		goto ej
	}
	h0 = hZ
	cT = cS
ei:
	if uint32(hV) <= uint32(cT) {
		goto a
	}
	cU = h0
	cV = cT
ek:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(mo)
	h1 = cV + 2
	if uint32(h1) < uint32(hV) {
		cU = cU + 1
		cV = h1
		goto ek
	}
	goto a
dY:
	mb = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hD = mb
	goto d1
dZ:
	hC = 20
	goto d0
d2:
	mc = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	hF = mc
	goto d5
d3:
	hE = 20
	goto d4
C:
	if F != 4 {
		goto D
	}
	if aQ != 1 {
		goto D
	}
	if ac == 0 {
		goto el
	}
	if T&64 != 0 {
		goto em
	}
	h2 = 28
en:
	h3 = b + h2
eo:
	if ab == 0 {
		goto ep
	}
	if S&64 != 0 {
		goto eq
	}
	h4 = 28
er:
	h5 = l0 + h4
es:
	h6 = h3 + cD
	h7 = 2
	bo = h5 + 0
	h8 = bo + c<<(uint(h7)%32)
	h9 = bo + c&1073741820<<(uint(h7)%32)
	if uint32(h9) <= uint32(bo) {
		ic = h6
		cX = bo
		goto et
	}
	a1 = h6
	a2 = bo
eu:
	mr = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(mr)
	ia = 4
	ms = *(*int32)(unsafe.Add(a, uint32(a2+ia)))
	*(*uint8)(unsafe.Add(a, uint32(a1+1))) = uint8(ms)
	mt = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	*(*uint8)(unsafe.Add(a, uint32(a1+2))) = uint8(mt)
	mu = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	*(*uint8)(unsafe.Add(a, uint32(a1+3))) = uint8(mu)
	ib = a1 + ia
	cW = a2 + 16
	if uint32(cW) < uint32(h9) {
		a1 = ib
		a2 = cW
		goto eu
	}
	ic = ib
	cX = cW
et:
	if uint32(h8) <= uint32(cX) {
		goto a
	}
	cY = ic
	cZ = cX
ev:
	mv = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(mv)
	id = cZ + 4
	if uint32(id) < uint32(h8) {
		cY = cY + 1
		cZ = id
		goto ev
	}
	goto a
ea:
	mi = *(*int32)(unsafe.Add(a, uint32(b+28)))
	hQ = mi
	goto ed
eb:
	hP = 20
	goto ec
ee:
	mj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	hS = mj
	goto eh
ef:
	hR = 20
	goto eg
D:
	if ac == 0 {
		goto ew
	}
	if T&64 != 0 {
		goto ex
	}
	ie = 28
ey:
	ig = b + ie
ez:
	if ab == 0 {
		goto eA
	}
	if S&64 != 0 {
		goto eB
	}
	ih = 28
eC:
	ii = l0 + ih
eD:
	ij = ig + 2
	ik = 2
	bp = ii + 0
	il = bp + c<<(uint(ik)%32)
	im = bp + c&1073741820<<(uint(ik)%32)
	if uint32(im) <= uint32(bp) {
		iq = ij
		c1 = bp
		goto eE
	}
	a3 = ij
	a4 = bp
eF:
	my = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(my)
	in = 4
	mz = *(*int32)(unsafe.Add(a, uint32(a4+in)))
	*(*uint16)(unsafe.Add(a, uint32(a3+2))) = uint16(mz)
	io = 8
	mA = *(*int32)(unsafe.Add(a, uint32(a4+io)))
	*(*uint16)(unsafe.Add(a, uint32(a3+in))) = uint16(mA)
	mB = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	*(*uint16)(unsafe.Add(a, uint32(a3+6))) = uint16(mB)
	ip = a3 + io
	c0 = a4 + 16
	if uint32(c0) < uint32(im) {
		a3 = ip
		a4 = c0
		goto eF
	}
	iq = ip
	c1 = c0
eE:
	if uint32(il) <= uint32(c1) {
		goto a
	}
	c2 = iq
	c3 = c1
eG:
	mC = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*uint16)(unsafe.Add(a, uint32(c2))) = uint16(mC)
	ir = c3 + 4
	if uint32(ir) < uint32(il) {
		c2 = c2 + 2
		c3 = ir
		goto eG
	}
	goto a
el:
	mp = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h3 = mp
	goto eo
em:
	h2 = 20
	goto en
ep:
	mq = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	h5 = mq
	goto es
eq:
	h4 = 20
	goto er
ew:
	mw = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ig = mw
	goto ez
ex:
	ie = 20
	goto ey
eA:
	mx = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ii = mx
	goto eD
eB:
	ih = 20
	goto eC
aF:
	is = 39
	goto aG
aH:
	K = is
	goto aI
aK:
	if c4 == 0 {
		goto eH
	}
	if ad&64 != 0 {
		goto eI
	}
	iF = 28
eJ:
	bv = l0 + iF
eK:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(K)
	iG = l + 2
	if a5 < 1 {
		iW = iG
		goto eL
	}
	iH = a5
	c9 = bv
	da = bv
	db = bv
	f = iG
eM:
	switch int32(uint32(ad)>>2)&7 + -1 {
	case 0:
		goto eN
	case 1:
		goto eO
	default:
	}
	nw = *(*int32)(unsafe.Add(a, uint32(db)))
	i = nw
E:
	if i == K {
		goto eP
	}
	if i != 92 {
		goto eQ
	}
eP:
	nx = 92
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(nx)
	*(*uint16)(unsafe.Add(a, uint32(f+2))) = uint16(i)
	N = f + 4
g:
	iV = iH + -1
	if iV != 0 {
		iH = iV
		c9 = c9 + 2
		da = da + 1
		db = db + 4
		f = N
		goto eM
	}
	iW = N
eL:
	*(*uint16)(unsafe.Add(a, uint32(iW))) = uint16(K)
	goto i
aJ:
	if c4 == 0 {
		goto eR
	}
	if ad&64 != 0 {
		goto eS
	}
	it = 28
eT:
	bu = l0 + it
eU:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(K)
	iu = 1
	iv = l + iu
	if a5 < iu {
		iE = iv
		goto eV
	}
	iw = a5
	c5 = bu
	c6 = bu
	c7 = bu
	e = iv
eW:
	switch int32(uint32(ad)>>2)&7 + -1 {
	case 0:
		goto eX
	case 1:
		goto eY
	default:
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c7)))
	h = mG
F:
	if h == K {
		goto eZ
	}
	if h != 92 {
		goto e0
	}
eZ:
	mH = 92
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(mH)
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(h)
	L = e + 2
h:
	iD = iw + -1
	if iD != 0 {
		iw = iD
		c5 = c5 + 2
		c6 = c6 + 1
		c7 = c7 + 4
		e = L
		goto eW
	}
	iE = L
eV:
	*(*uint8)(unsafe.Add(a, uint32(iE))) = uint8(K)
	goto i
eR:
	mD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bu = mD
	goto eU
eS:
	it = 20
	goto eT
eY:
	mF = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	h = mF
	goto F
eX:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	h = mE
	goto F
e0:
	switch h + -9 {
	case 0:
		goto e1
	case 1:
		goto e2
	default:
	case 4:
		goto e3
	}
	if uint32(h) < 32 {
		goto e4
	}
	if h != 127 {
		goto e5
	}
e4:
	mL = 30812
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(mL)
	mM = 0
	mN = *(*int32)(unsafe.Add(a, _consts[17]))
	ix = 4
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(mN+int32(uint32(h)>>(uint(ix)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(mO)
	mP = *(*int32)(unsafe.Add(a, _consts[17]))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(mP+h&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(mQ)
	L = e + ix
	goto h
e3:
	mK = 29276
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(mK)
	L = e + 2
	goto h
e2:
	mJ = 28252
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(mJ)
	L = e + 2
	goto h
e1:
	mI = 29788
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(mI)
	L = e + 2
	goto h
e5:
	if uint32(h) <= 126 {
		goto G
	}
	if 1114111 < uint32(h) {
		iy = 0
		goto e6
	}
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&67108862)+uint32(_consts[13]))))
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(mR<<8|h&127<<1)+uint32(_consts[14]))))
	iy = mS
e6:
	mT = int32(*(*uint16)(unsafe.Add(a, uint32(iy<<4)+uint32(_consts[15]))))
	if int32(uint32(mT)>>10)&1 != 0 {
		goto G
	}
	mU = 92
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(mU)
	if 255 < uint32(h) {
		goto e7
	}
	mV = 120
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(mV)
	mW = 0
	mX = *(*int32)(unsafe.Add(a, _consts[17]))
	iz = 4
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(mX+int32(uint32(h)>>(uint(iz)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(mY)
	mZ = *(*int32)(unsafe.Add(a, _consts[17]))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ+h&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(m0)
	L = e + iz
	goto h
G:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
	L = e + 1
	goto h
e7:
	if !(65535 < uint32(h)) {
		m1 = 117
		*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(m1)
		m2 = 0
		m3 = *(*int32)(unsafe.Add(a, _consts[17]))
		m4 = int32(*(*uint8)(unsafe.Add(a, uint32(m3+int32(uint32(h)>>12)))))
		*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(m4)
		m5 = *(*int32)(unsafe.Add(a, _consts[17]))
		c8 = 15
		m6 = int32(*(*uint8)(unsafe.Add(a, uint32(m5+int32(uint32(h)>>8)&c8))))
		*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(m6)
		iA = 4
		m7 = *(*int32)(unsafe.Add(a, _consts[17]))
		m8 = int32(*(*uint8)(unsafe.Add(a, uint32(m7+int32(uint32(h)>>(uint(iA)%32))&c8))))
		*(*uint8)(unsafe.Add(a, uint32(e+iA))) = uint8(m8)
		m9 = *(*int32)(unsafe.Add(a, _consts[17]))
		na = int32(*(*uint8)(unsafe.Add(a, uint32(m9+h&c8))))
		*(*uint8)(unsafe.Add(a, uint32(e+5))) = uint8(na)
		L = e + 6
		goto h
	}
	nb = 85
	*(*uint8)(unsafe.Add(a, uint32(e+1))) = uint8(nb)
	nc = 0
	nd = *(*int32)(unsafe.Add(a, _consts[17]))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(nd+int32(uint32(h)>>28)))))
	*(*uint8)(unsafe.Add(a, uint32(e+2))) = uint8(ne)
	nf = *(*int32)(unsafe.Add(a, _consts[17]))
	ae = 15
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(nf+int32(uint32(h)>>24)&ae))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(ng)
	iB = 4
	nh = *(*int32)(unsafe.Add(a, _consts[17]))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(nh+int32(uint32(h)>>20)&ae))))
	*(*uint8)(unsafe.Add(a, uint32(e+iB))) = uint8(ni)
	nj = *(*int32)(unsafe.Add(a, _consts[17]))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(nj+int32(uint32(h)>>16)&ae))))
	*(*uint8)(unsafe.Add(a, uint32(e+5))) = uint8(nk)
	nl = *(*int32)(unsafe.Add(a, _consts[17]))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(nl+int32(uint32(h)>>12)&ae))))
	*(*uint8)(unsafe.Add(a, uint32(e+6))) = uint8(nm)
	nn = *(*int32)(unsafe.Add(a, _consts[17]))
	iC = 8
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn+int32(uint32(h)>>(uint(iC)%32))&ae))))
	*(*uint8)(unsafe.Add(a, uint32(e+7))) = uint8(no)
	np = *(*int32)(unsafe.Add(a, _consts[17]))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(np+int32(uint32(h)>>(uint(iB)%32))&ae))))
	*(*uint8)(unsafe.Add(a, uint32(e+iC))) = uint8(nq)
	nr = *(*int32)(unsafe.Add(a, _consts[17]))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(nr+h&ae))))
	*(*uint8)(unsafe.Add(a, uint32(e+9))) = uint8(ns)
	L = e + 10
	goto h
eH:
	nt = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bv = nt
	goto eK
eI:
	iF = 20
	goto eJ
eO:
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	i = nv
	goto E
eN:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	i = nu
	goto E
eQ:
	switch i + -9 {
	case 0:
		goto e8
	case 1:
		goto e9
	default:
	case 4:
		goto fa
	}
	if uint32(i) < 32 {
		goto fb
	}
	if i != 127 {
		goto fc
	}
fb:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7864412
	iI = 4
	iJ = *(*int32)(unsafe.Add(a, _consts[17]))
	ny = int32(*(*int8)(unsafe.Add(a, uint32(iJ+int32(uint32(i)>>(uint(iI)%32))))))
	*(*uint16)(unsafe.Add(a, uint32(f+iI))) = uint16(ny)
	nz = int32(*(*int8)(unsafe.Add(a, uint32(iJ+i&15))))
	*(*uint16)(unsafe.Add(a, uint32(f+6))) = uint16(nz)
	N = f + 8
	goto g
fa:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7471196
	N = f + 4
	goto g
e9:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7209052
	N = f + 4
	goto g
e8:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7602268
	N = f + 4
	goto g
fc:
	if uint32(i) <= 126 {
		goto H
	}
	if 1114111 < uint32(i) {
		iK = 0
		goto fd
	}
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&67108862)+uint32(_consts[13]))))
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(nA<<8|i&127<<1)+uint32(_consts[14]))))
	iK = nB
fd:
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(iK<<4)+uint32(_consts[15]))))
	if int32(uint32(nC)>>10)&1 != 0 {
		goto H
	}
	nD = 92
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(nD)
	if 255 < uint32(i) {
		goto fe
	}
	nE = 120
	*(*uint16)(unsafe.Add(a, uint32(f+2))) = uint16(nE)
	iL = 4
	iM = *(*int32)(unsafe.Add(a, _consts[17]))
	nF = int32(*(*int8)(unsafe.Add(a, uint32(iM+int32(uint32(i)>>(uint(iL)%32))))))
	*(*uint16)(unsafe.Add(a, uint32(f+iL))) = uint16(nF)
	nG = int32(*(*int8)(unsafe.Add(a, uint32(iM+i&15))))
	*(*uint16)(unsafe.Add(a, uint32(f+6))) = uint16(nG)
	N = f + 8
	goto g
H:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(i)
	N = f + 2
	goto g
fe:
	if !(65535 < uint32(i)) {
		nH = 117
		*(*uint16)(unsafe.Add(a, uint32(f+2))) = uint16(nH)
		iN = 4
		bw = *(*int32)(unsafe.Add(a, _consts[17]))
		iO = 12
		nI = int32(*(*int8)(unsafe.Add(a, uint32(bw+int32(uint32(i)>>(uint(iO)%32))))))
		*(*uint16)(unsafe.Add(a, uint32(f+iN))) = uint16(nI)
		iP = 8
		dc = 15
		nJ = int32(*(*int8)(unsafe.Add(a, uint32(bw+int32(uint32(i)>>(uint(iP)%32))&dc))))
		*(*uint16)(unsafe.Add(a, uint32(f+6))) = uint16(nJ)
		nK = int32(*(*int8)(unsafe.Add(a, uint32(bw+int32(uint32(i)>>(uint(iN)%32))&dc))))
		*(*uint16)(unsafe.Add(a, uint32(f+iP))) = uint16(nK)
		nL = int32(*(*int8)(unsafe.Add(a, uint32(bw+i&dc))))
		*(*uint16)(unsafe.Add(a, uint32(f+10))) = uint16(nL)
		N = f + iO
		goto g
	}
	nM = 85
	*(*uint16)(unsafe.Add(a, uint32(f+2))) = uint16(nM)
	iQ = 4
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	nN = int32(*(*int8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>28)))))
	*(*uint16)(unsafe.Add(a, uint32(f+iQ))) = uint16(nN)
	af = 15
	nO = int32(*(*int8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>24)&af))))
	*(*uint16)(unsafe.Add(a, uint32(f+6))) = uint16(nO)
	iR = 8
	iS = 20
	nP = int32(*(*int8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>(uint(iS)%32))&af))))
	*(*uint16)(unsafe.Add(a, uint32(f+iR))) = uint16(nP)
	iT = 16
	nQ = int32(*(*int8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>(uint(iT)%32))&af))))
	*(*uint16)(unsafe.Add(a, uint32(f+10))) = uint16(nQ)
	iU = 12
	nR = int32(*(*int8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>(uint(iU)%32))&af))))
	*(*uint16)(unsafe.Add(a, uint32(f+iU))) = uint16(nR)
	nS = int32(*(*int8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>(uint(iR)%32))&af))))
	*(*uint16)(unsafe.Add(a, uint32(f+14))) = uint16(nS)
	nT = int32(*(*int8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>(uint(iQ)%32))&af))))
	*(*uint16)(unsafe.Add(a, uint32(f+iT))) = uint16(nT)
	nU = int32(*(*int8)(unsafe.Add(a, uint32(V+i&af))))
	*(*uint16)(unsafe.Add(a, uint32(f+18))) = uint16(nU)
	N = f + iS
	goto g
aL:
	nV = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	bx = nV
	goto aO
aM:
	iX = 20
	goto aN
aS:
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(dd))))
	g = nX
	goto m
aR:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	g = nW
	goto m
aU:
	switch g + -9 {
	case 0:
		goto ff
	case 1:
		goto fg
	default:
	case 4:
		goto fh
	}
	if uint32(g) < 32 {
		goto fi
	}
	if g != 127 {
		goto fj
	}
fi:
	*(*int64)(unsafe.Add(a, uint32(d))) = 515396075612
	i0 = *(*int32)(unsafe.Add(a, _consts[17]))
	nZ = int32(*(*int8)(unsafe.Add(a, uint32(i0+int32(uint32(g)>>4)))))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = nZ
	n0 = int32(*(*int8)(unsafe.Add(a, uint32(i0+g&15))))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = n0
	u = d + 16
	goto e
fh:
	*(*int64)(unsafe.Add(a, uint32(d))) = 489626271836
	u = d + 8
	goto e
fg:
	*(*int64)(unsafe.Add(a, uint32(d))) = 472446402652
	u = d + 8
	goto e
ff:
	*(*int64)(unsafe.Add(a, uint32(d))) = 498216206428
	u = d + 8
	goto e
fj:
	if !(126 < uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(d))) = g
		u = d + 4
		goto e
	}
	if 1114111 < uint32(g) {
		i1 = 0
		goto fk
	}
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&67108862)+uint32(_consts[13]))))
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(n1<<8|g&127<<1)+uint32(_consts[14]))))
	i1 = n2
fk:
	n3 = int32(*(*uint16)(unsafe.Add(a, uint32(i1<<4)+uint32(_consts[15]))))
	if int32(uint32(n3)>>10)&1 != 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 92
	if 255 < uint32(g) {
		goto fm
	}
	i2 = 4
	*(*int32)(unsafe.Add(a, uint32(d+i2))) = 120
	i3 = *(*int32)(unsafe.Add(a, _consts[17]))
	n4 = int32(*(*int8)(unsafe.Add(a, uint32(i3+int32(uint32(g)>>(uint(i2)%32))))))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = n4
	n5 = int32(*(*int8)(unsafe.Add(a, uint32(i3+g&15))))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = n5
	u = d + 16
	goto e
fl:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	u = d + 4
	goto e
fm:
	if !(65535 < uint32(g)) {
		i4 = 4
		*(*int32)(unsafe.Add(a, uint32(d+i4))) = 117
		i5 = 8
		by = *(*int32)(unsafe.Add(a, _consts[17]))
		i6 = 12
		n6 = int32(*(*int8)(unsafe.Add(a, uint32(by+int32(uint32(g)>>(uint(i6)%32))))))
		*(*int32)(unsafe.Add(a, uint32(d+i5))) = n6
		dg = 15
		n7 = int32(*(*int8)(unsafe.Add(a, uint32(by+int32(uint32(g)>>(uint(i5)%32))&dg))))
		*(*int32)(unsafe.Add(a, uint32(d+i6))) = n7
		n8 = int32(*(*int8)(unsafe.Add(a, uint32(by+int32(uint32(g)>>(uint(i4)%32))&dg))))
		*(*int32)(unsafe.Add(a, uint32(d+16))) = n8
		n9 = int32(*(*int8)(unsafe.Add(a, uint32(by+g&dg))))
		*(*int32)(unsafe.Add(a, uint32(d+20))) = n9
		u = d + 24
		goto e
	}
	i7 = 4
	*(*int32)(unsafe.Add(a, uint32(d+i7))) = 85
	i8 = 8
	W = *(*int32)(unsafe.Add(a, _consts[17]))
	i9 = 28
	oa = int32(*(*int8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>(uint(i9)%32))))))
	*(*int32)(unsafe.Add(a, uint32(d+i8))) = oa
	ja = 12
	jb = 24
	ag = 15
	ob = int32(*(*int8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>(uint(jb)%32))&ag))))
	*(*int32)(unsafe.Add(a, uint32(d+ja))) = ob
	jc = 16
	jd = 20
	oc = int32(*(*int8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>(uint(jd)%32))&ag))))
	*(*int32)(unsafe.Add(a, uint32(d+jc))) = oc
	od = int32(*(*int8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>(uint(jc)%32))&ag))))
	*(*int32)(unsafe.Add(a, uint32(d+jd))) = od
	oe = int32(*(*int8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>(uint(ja)%32))&ag))))
	*(*int32)(unsafe.Add(a, uint32(d+jb))) = oe
	of = int32(*(*int8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>(uint(i8)%32))&ag))))
	*(*int32)(unsafe.Add(a, uint32(d+i9))) = of
	og = int32(*(*int8)(unsafe.Add(a, uint32(W+int32(uint32(g)>>(uint(i7)%32))&ag))))
	*(*int32)(unsafe.Add(a, uint32(d+32))) = og
	oh = int32(*(*int8)(unsafe.Add(a, uint32(W+g&ag))))
	*(*int32)(unsafe.Add(a, uint32(d+36))) = oh
	u = d + 40
	goto e
}
func Fn9549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var co, b, W, cp, cq, cr, cs, D, X, az, ct, aA, aB, aC, aD, aE int32
	var aF, cu, Y, Z, aG, aH, aI, cv, cw, cx, cy, E, aJ, aa, f, cz int32
	var c, cA, cB, F, cC, aK, aL, ab, cD, cE, aM, ac, aN, ad, aO, ae int32
	var af, cF, cG, ag, cH, cI, cJ, cK, cL, aP, G, x, aQ, n, y, aR int32
	var o, ah, cM, cN, ai, cO, cP, cQ, cR, cS, aS, aT, cT, aU, cU, cV int32
	var cW, cX, aV, aW, aX, cY, aY, cZ, c0, c1, c2, aZ, a0, a1, c3, a2 int32
	var c4, c5, c6, c7, a3, a4, a5, c8, a6, c9, da, db, dc, a7, a8, a9 int32
	var dd, de, df, dg, dh, aj, ba, di, bb, dj, dk, dl, dm, dn, bc, ak int32
	var z, bd, p, be, do, dp, dq, dr, ds, al, am, dt, du, an, bf, A int32
	var bg, ao, dv, dw, dx, t, bh, bi, dy, dz, dA, H, dB, dC, bj, dD int32
	var dE, dF, dG, dH, g, u, bk, bl, bm, bn, ap, aq, ar, d, bo, bp int32
	var bq, as, br, dI, dJ, at, bs, dK, I, bt, bu, J, bv, bw, K, L int32
	var bx, by, bz, bA, dL, dM, N, bB, bC, O, bD, bE, dN, dO, dP, dQ int32
	var dR, q, bF, dS, bG, B, au, r, e, bH, bI, bJ, av, bK, dT, dU int32
	var aw, bL, dV, P, bM, bN, Q, bO, bP, R, S, bQ, bR, bS, bT, dW int32
	var dX, T, bU, bV, U, bW, bX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var ax, d7, h, d8, bY, bZ, b0, b1, b2, i, j, k, b3, b4, b5, b6 int32
	var s, C, v, d9, ea, b7, V, b8, b9, eb, w, ec, ed, ca, ee, ef int32
	var l, eg, ay, eh, ei, ej, ek, el, em, cb, cc, cd, ce, cf, cg, ch int64
	var ci, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, cj, eP, ck int64
	var cl, cm, cn, eQ, eR, eS int64
	_, _ = ct, ee
	co = m.G0
	b = co - 784
	m.G0 = b
	W = *(*int32)(unsafe.Add(a, _consts[18]))
	if W <= -1 {
		goto H
	}
	cp = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = W + 1
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if cq == cp {
		goto I
	}
	cr = 0
	cs = m.G0
	D = cs - 16
	m.G0 = D
	X = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if X == 1 {
		goto J
	}
	az = X
K:
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(az)
	if X != 1 {
		goto e
	}
	ct = 0
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aB = 1
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(aA)
	if aA == aB {
		goto L
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[22]))
	if aD == aC {
		goto M
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[23]))
	cu = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, _consts[24])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[22])) = aE
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(aE)
	Y = aC
N:
	Z = *(*int32)(unsafe.Add(a, uint32(aF+Y)))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH
	if aH != 0 {
		goto x
	}
	Fn2144(m, Z)
	a = m.M
x:
	aI = Y + 4
	if aD<<2 != aI {
		Y = aI
		goto N
	}
	if cu == 0 {
		goto e
	}
	Fn12725(m, aF)
	a = m.M
e:
	m.G0 = D + 16
I:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	Fn8626(m, b+512, 19593296, l1, l2, l3, b, 16)
	a = m.M
	eg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	if eg != 1 {
		goto O
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+544))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+540))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+536))
	s = cw
	C = cy
	v = cx
c:
	if C != 1 {
		goto P
	}
	if v != 0 {
		goto Q
	}
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[2]))
	b7 = ea + 88
	V = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = s
	if V == d9 {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto d
	}
	Fn2144(m, V)
	a = m.M
d:
	ca = 0
R:
	ee = 0
	ef = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = ef + -1
	m.G0 = b + 784
	return ca
a:
	if o == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto f
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto f
	}
	Fn2144(m, o)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto g
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	s = i
	C = j
	v = k
	goto c
y:
	if p == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	if b2 != 0 {
		goto h
	}
	Fn2144(m, p)
	a = m.M
h:
	i = bY
	j = bZ
	k = b0
	goto a
S:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	d7 = m.G0
	h = d7 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19759420
	d8 = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(d8)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn11145(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	d6 = m.G0
	ax = d6 - 16
	m.G0 = ax
	if W != -1 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, ax+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	az = cr
	goto K
M:
	cv = 0
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(cv)
	goto e
L:
	Fn10203(m, D+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aJ == E {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa != 0 {
		goto V
	}
	aN = b + 72 | 4
	ad = E
	aO = 0
W:
	*(*int32)(unsafe.Add(a, uint32(aN))) = ad
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af == ae {
		goto X
	}
	if af != 20198636 {
		goto Y
	}
	ag = 2
Z:
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(ag)
	aP = ag
aa:
	G = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == G {
		n = G
		goto z
	}
	if x == 20198636 {
		n = 0
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ + 1
ab:
	n = x
z:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y == 0 {
		o = G
		goto A
	}
	if y == 20198636 {
		o = G
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aR + 1
ac:
	o = y
A:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ah == 0 {
		goto ad
	}
	if ah != 20198636 {
		goto ae
	}
	ai = 2
af:
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(cO)
	*(*uint8)(unsafe.Add(a, uint32(b)+153)) = uint8(ai)
	aS = ai
ag:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aT == 0 {
		goto ah
	}
	Fn8690(m, b+512, aT)
	a = m.M
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if cT != 0 {
		goto ai
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(aU)
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(cU)
	aW = aU
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aX == 0 {
		goto ak
	}
	Fn8690(m, b+512, aX)
	a = m.M
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if cY != 0 {
		goto al
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	*(*uint8)(unsafe.Add(a, uint32(b)+233)) = uint8(aY)
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(cZ)
	a0 = aY
am:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a1 == 0 {
		goto an
	}
	Fn8690(m, b+512, a1)
	a = m.M
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if c3 != 0 {
		goto ao
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	*(*uint8)(unsafe.Add(a, uint32(b)+273)) = uint8(a2)
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(c4)
	a4 = a2
ap:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a5 == 0 {
		goto aq
	}
	Fn8690(m, b+512, a5)
	a = m.M
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if c8 != 0 {
		goto ar
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(a6)
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(c9)
	a8 = a6
as:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a9 == 0 {
		goto at
	}
	Fn8690(m, b+512, a9)
	a = m.M
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if dd != 0 {
		goto au
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	aj = de
av:
	*(*uint8)(unsafe.Add(a, uint32(b)+353)) = uint8(aj)
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ba == 0 {
		goto aw
	}
	Fn9548(m, b+512, ba)
	a = m.M
	di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if di != 0 {
		goto ax
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+514)))
	*(*uint8)(unsafe.Add(a, uint32(b)+394)) = uint8(bb)
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	*(*uint8)(unsafe.Add(a, uint32(b)+393)) = uint8(dj)
	bc = bb
ay:
	ak = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if z == ak {
		p = ak
		goto B
	}
	if z == 20198636 {
		p = ak
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bd + 1
az:
	p = z
B:
	be = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if be == 0 {
		goto aA
	}
	Fn8690(m, b+512, be)
	a = m.M
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if do != 0 {
		goto aB
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	al = dp
aC:
	*(*uint8)(unsafe.Add(a, uint32(b)+433)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if am == 0 {
		goto C
	}
	if am == 20198636 {
		goto C
	}
	Fn8690(m, b+512, am)
	a = m.M
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if dt != 0 {
		goto aD
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	an = du
aE:
	*(*uint8)(unsafe.Add(a, uint32(b)+473)) = uint8(an)
	bf = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == bf {
		ao = bf
		goto D
	}
	if A == 20198636 {
		ao = 0
		goto D
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bg + 1
aF:
	ao = A
D:
	dv = *(*int32)(unsafe.Add(a, _consts[20]))
	if dv == 2 {
		goto aG
	}
	dw = 0
	dx = m.G0
	t = dx - 16
	m.G0 = t
	bh = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = dw
	bi = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b + 783
	dy = *(*int32)(unsafe.Add(a, _consts[20]))
	if dy != 2 {
		goto aH
	}
	Fn4273(m, bi)
	a = m.M
	dz = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = bh
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if dA == dz {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	m.G0 = t + 16
aG:
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cj
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+728)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+712)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(b)+710)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(b)+709)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+708)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+707)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(b)+706)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(b)+705)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(b)+704)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = 20539240
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+668)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(b)+648)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cj
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bj = 1
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn8942(m, b+736, b+68, dC+8, b+512, aO, ad, aP&bj, dD)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if dE != bj {
		goto aI
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+768))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+764))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+760))
	ap = dF
	aq = dH
	ar = dG
F:
	d = b + 512
	bo = *(*int32)(unsafe.Add(a, uint32(d)+148))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+152))
	if bp == 0 {
		goto aJ
	}
	bq = bp
	as = bo
aK:
	Fn8798(m, as)
	a = m.M
	br = bq + -1
	if br != 0 {
		bq = br
		as = as + 36
		goto aK
	}
aJ:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if dI == 0 {
		goto aL
	}
	Fn12725(m, bo)
	a = m.M
aL:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if dJ == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if at == 0 {
		goto i
	}
	bs = at << 3
	if bs+at == -17 {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn12725(m, dK-bs+-8)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+208))
	if I == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	if bu != 0 {
		goto j
	}
	Fn2144(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(d)+212))
	if J == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		goto k
	}
	Fn2144(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(d)+164))
	L = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if L == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = by
	if by != 0 {
		goto l
	}
	Fn2144(m, L)
	a = m.M
l:
	if K == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto m
	}
	Fn2144(m, K)
	a = m.M
m:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+168))
	if dL < 1 {
		goto aM
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+172))
	Fn12725(m, dM)
	a = m.M
aM:
	N = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if N == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto n
	}
	Fn2144(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if O == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		goto o
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		goto o
	}
	Fn2144(m, O)
	a = m.M
o:
	s = ap
	C = aq
	v = ar
	goto c
aN:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+548))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = d2
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+532))
	*(*int64)(unsafe.Add(a, uint32(b)+748)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+524))
	*(*int64)(unsafe.Add(a, uint32(b)+740)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = d1
	Fn8641(m, b+80, 19592944, 6, b+736)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	s = d3
	C = d5
	v = d4
	goto c
V:
	if aa != 20198636 {
		goto aO
	}
	aM = E
	ac = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	aN = b + 80
	ad = aM
	aO = ac
	goto W
aO:
	f = b + 512
	cz = m.G0
	c = cz - 80
	m.G0 = c
	Fn9706(m, c+8, aa)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(c)+16))
	eh = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if eh != 1 {
		goto aQ
	}
	ei = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ek
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ay
	ab = 1
G:
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	m.G0 = c + 80
	cD = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if cD != 0 {
		goto aN
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+516))
	aM = cE
	ac = 1
	goto aP
aR:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn8600(m, 20089860, 55, c+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if !(4294967295 < uint64(ay)) {
		*(*uint32)(unsafe.Add(a, uint32(f)+4)) = uint32(ay)
		ab = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	cA = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if cA != 0 {
		goto aS
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cB
	el = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = el
	F = Fn12722(m, 12)
	a = m.M
	if F == 0 {
		goto aR
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cC
	em = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(F))) = em
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = F
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aK)
	ab = aL
	goto G
X:
	cL = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(cL)
	aP = ae
	goto aa
aT:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+742)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ce
	Fn8641(m, b+120, 19592950, 12, b+512)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	s = cI
	C = cK
	v = cJ
	goto c
Y:
	Fn8690(m, b+512, af)
	a = m.M
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if cF != 0 {
		goto aT
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	ag = cG
	goto Z
ad:
	cS = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(cS)
	aS = 2
	goto ag
aU:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+742)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ci
	Fn8641(m, b+160, 19592976, 8, b+512)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	i = cR
	j = cP
	k = cQ
	goto a
ae:
	Fn8690(m, b+512, ah)
	a = m.M
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if cM != 0 {
		goto aU
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	ai = cN
	goto af
ah:
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(aV)
	aW = aV
	goto aj
ai:
	en = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eq
	Fn8641(m, b+200, 19592984, 13, b+736)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+224))
	i = cX
	j = cV
	k = cW
	goto a
ak:
	aZ = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+232)) = uint16(aZ)
	a0 = aZ
	goto am
al:
	er = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eu
	Fn8641(m, b+240, 19592997, 16, b+736)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	i = c2
	j = c0
	k = c1
	goto a
an:
	a3 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+272)) = uint16(a3)
	a4 = a3
	goto ap
ao:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ey
	Fn8641(m, b+280, 19593013, 12, b+736)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	i = c7
	j = c5
	k = c6
	goto a
aq:
	a7 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(a7)
	a8 = a7
	goto as
ar:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eC
	Fn8641(m, b+320, 19593025, 23, b+736)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(b)+336))
	db = *(*int32)(unsafe.Add(a, uint32(b)+340))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+344))
	i = dc
	j = da
	k = db
	goto a
at:
	aj = 0
	goto av
au:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eG
	Fn8641(m, b+360, 19593048, 10, b+736)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+376))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+380))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+384))
	i = dh
	j = df
	k = dg
	goto a
aw:
	dn = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+393)) = uint16(dn)
	bc = 1
	goto ay
ax:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eK
	Fn8641(m, b+400, 19593058, 8, b+736)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+416))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+420))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+424))
	i = dm
	j = dk
	k = dl
	goto a
aA:
	al = 0
	goto aC
aB:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eO
	Fn8641(m, b+440, 19593074, 16, b+736)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+456))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+460))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+464))
	bY = ds
	bZ = dq
	b0 = dr
	goto y
aD:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+742)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cn
	Fn8641(m, b+480, 19593090, 25, b+512)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(b)+496))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+500))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	bY = d0
	bZ = dY
	b0 = dZ
	goto y
C:
	an = 2
	goto aE
aH:
	Fn8704(m, t+4)
	a = m.M
	goto E
aV:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g
	if -1 < g {
		goto aW
	}
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, dO, 16907759)
	a = m.M
	r = dN
b:
	if r == 0 {
		goto S
	}
	if bk != 0 {
		Fn12726(m, u)
		a = m.M
	}
	e = b + 512
	bH = *(*int32)(unsafe.Add(a, uint32(e)+148))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if bI == 0 {
		goto aX
	}
	bJ = bI
	av = bH
aY:
	Fn8798(m, av)
	a = m.M
	bK = bJ + -1
	if bK != 0 {
		bJ = bK
		av = av + 36
		goto aY
	}
aX:
	dT = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if dT == 0 {
		goto aZ
	}
	Fn12725(m, bH)
	a = m.M
aZ:
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if dU == 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw == 0 {
		goto p
	}
	bL = aw << 3
	if bL+aw == -17 {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12725(m, dV-bL+-8)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if P == 0 {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		goto q
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bN
	if bN != 0 {
		goto q
	}
	Fn2144(m, P)
	a = m.M
q:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if Q == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP
	if bP != 0 {
		goto r
	}
	Fn2144(m, Q)
	a = m.M
r:
	R = *(*int32)(unsafe.Add(a, uint32(e)+164))
	S = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if S == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		goto s
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bR
	if bR != 0 {
		goto s
	}
	Fn2144(m, S)
	a = m.M
s:
	if R == 0 {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bS {
		goto t
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bT
	if bT != 0 {
		goto t
	}
	Fn2144(m, R)
	a = m.M
t:
	dW = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if dW < 1 {
		goto a0
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)+172))
	Fn12725(m, dX)
	a = m.M
a0:
	T = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if T == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto u
	}
	Fn2144(m, T)
	a = m.M
u:
	U = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if U == 0 {
		goto v
	}
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bW {
		goto v
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bX
	if bX != 0 {
		goto v
	}
	Fn2144(m, U)
	a = m.M
v:
	ca = r
	goto R
aI:
	g = *(*int32)(unsafe.Add(a, uint32(b)+748))
	u = *(*int32)(unsafe.Add(a, uint32(b)+744))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+740))
	Fn8697(m, b+736, b+656)
	a = m.M
	eP = *(*int64)(unsafe.Add(a, uint32(b)+736))
	if eP != 1 {
		goto aV
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+768))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+764))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if bk == 0 {
		ap = bl
		aq = bn
		ar = bm
		goto F
	}
	Fn12726(m, u)
	a = m.M
	ap = bl
	aq = bn
	ar = bm
	goto F
aW:
	if u == 0 {
		goto a1
	}
	if g == 1 {
		dP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
		r = dP*24 + 20268852
		goto b
	}
a1:
	if g == 0 {
		r = 20268832
		goto b
	}
	if !(uint32(g) < 2147483631) {
		dQ = 0
		dR = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, dR, 16928966)
		a = m.M
		r = dQ
		goto b
	}
	q = Fn2372(m, g+17)
	a = m.M
	if q == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20154224
	bF = *(*int32)(unsafe.Add(a, _consts[8]))
	if 1073741823 < bF {
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = bF + 1
a3:
	Fn2197(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = g
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(q+g+16))) = uint8(dS)
	B = q
a4:
	if u == 0 {
		au = B
		goto w
	}
	if g == 0 {
		au = B
		goto w
	}
	base.MemoryCopy(m, B+16, u, g)
	r = B
	goto b
w:
	r = au
	goto b
a2:
	bG = Fn4137(m)
	a = m.M
	if bG != 0 {
		B = bG
		goto a4
	}
	au = 0
	goto w
U:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ec = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ed = *(*int32)(unsafe.Add(a, uint32(s+12)))
	Fn8567(m, v, ec, ed)
	a = m.M
	goto d
P:
	eb = m.G0
	w = eb - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(w))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(w)
	Fn8594(m, 16780778, w+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, ci, b, cj, ck, aI, cl, cm, i, aJ, aK, cn, co, cp, cq, aL int32
	var w, cr, e, aM, cs, H, ct, x, ab, ac, aN, aO, aP, y, ad, ae int32
	var cu, cv, I, aQ, aR, cw, j, af, aS, ag, aT, cx, aU, ah, ai, cy int32
	var cz, cA, cB, cC, aj, aV, aW, ak, aX, aY, cD, d, h, c, cE, cF int32
	var aZ, p, a0, a1, z, a2, cG, cH, a3, a4, a5, a6, a7, cI, cJ, cK int32
	var a8, cL, cM, k, a9, ba, cN, cO, cP, cQ, bb, cR, cS, A, g, bc int32
	var cT, al, J, cU, cV, cW, bd, cX, cY, cZ, c0, c1, c2, c3, am, c4 int32
	var c5, be, K, c6, bf, bg, bh, bi, bj, bk, bl, bm, an, ao, ap, aq int32
	var ar, as, at, bn, bo, c7, c8, bp, c9, da, bq, q, br, bs, B, bt int32
	var db, dc, bu, bv, L, au, bw, dd, de, df, bx, dg, dh, l, by, bz int32
	var di, dj, dk, dl, av, C, aw, dm, n, ax, dn, do, dp, bA, bB, r int32
	var dq, bC, bD, dr, bE, ds, bF, bG, dt, bH, bI, bJ, du, D, bK, bL int32
	var bM, N, O, P, Q, ay, dv, az, R, dw, dx, dy, s, S, bN, dz int32
	var bO, bP, t, bQ, aA, dA, E, T, U, dB, bR, bS, bT, dC, u, aB int32
	var bU, dD, dE, dF, bV, bW, dG, bX, dH, dI, bY, V, W, bZ, aC, F int32
	var dJ, dK, aD, dL, dM, dN, dO, dP, b0, b1, b2, b3, aE, b4, b5, b6 int32
	var v, b7, b8, dQ, dR, b9, dS, dT, dU, dV, X, ca, aF, cb, o, Y int32
	var aG, dW, Z, cc, dX, dY int32
	var aa, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, cd, ce, ea, G int64
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int64
	var er, cf, aH, es, et, eu, ev, ew, ex, cg, ey, ez, eA, eB, eC, eD int64
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, ch, eQ int64
	_, _, _ = cI, dd, dt
	f = 0
	aa = 0
	ci = m.G0
	b = ci - 368
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	dZ = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = dZ
	cj = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 367
	if cj == 2 {
		aL = 20513796
		goto y
	}
	ck = 20513792
	aI = b + 240
	cl = 0
	cm = m.G0
	i = cm - 32
	m.G0 = i
	aJ = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = cl
	aK = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aJ
	cn = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cn
	d0 = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = d0
	co = *(*int32)(unsafe.Add(a, _consts[26]))
	if co != 2 {
		goto z
	}
	Fn4273(m, aK)
	a = m.M
	cp = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = aJ
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if cq == cp {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = i + 32
	aL = 20513796
y:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9468(m, b+24, w, aL)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cr != 1 {
		goto A
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 368
	return
z:
	Fn8670(m, ck, i+8)
	a = m.M
	goto j
B:
	Fn8571(m, 4, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
C:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cs
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b + 20
	Fn10068(m, b+332, b+288)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if ct == -2 {
		goto D
	}
	x = Fn12723(m, 64)
	a = m.M
	if x != 0 {
		goto E
	}
	Fn8571(m, 4, 64)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if eb != 1 {
		goto F
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ee
	cE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d == 0 {
		goto G
	}
	aZ = d
	p = c
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1 + -1
	if a1 != 1 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn9752(m, z+8)
	a = m.M
	if z == -1 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a2 + -1
	if a2 != 1 {
		goto e
	}
	Fn12725(m, z)
	a = m.M
e:
	cG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if !(cG < 1) {
		cH = *(*int32)(unsafe.Add(a, uint32(p+8)))
		Fn12726(m, cH)
		a = m.M
	}
	a3 = aZ + -1
	if a3 != 0 {
		aZ = a3
		p = p + 16
		goto H
	}
G:
	if h != 0 {
		Fn12726(m, c)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cF
	ef = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eh
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
E:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+340))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+332))
	*(*int64)(unsafe.Add(a, uint32(x))) = d6
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 4
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d9
	y = aP
	ad = 16
	ae = x
	cd = aa
I:
	Fn10068(m, b+348, b+240)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if cu == -2 {
		goto J
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if y != cv {
		aj = ae
		goto k
	}
	I = b + 320
	aQ = 1
	aR = 16
	cw = m.G0
	j = cw - aR
	m.G0 = j
	af = aQ + y
	if uint32(aQ) <= uint32(af) {
		goto K
	}
	aS = 0
	Fn8633(m, aS, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ab = 4
	ac = *(*int32)(unsafe.Add(a, uint32(b)+288))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if !(aN <= 1073741823) {
		d = 0
		h = H
		c = ab
		G = aa
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO
	if aO != 0 {
		d = 0
		h = H
		c = ab
		G = aa
		goto c
	}
	Fn2144(m, ac)
	a = m.M
	d = 0
	h = H
	c = ab
	G = aa
	goto c
J:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = aY
	if aY != 0 {
		goto l
	}
	Fn2144(m, ak)
	a = m.M
l:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+320))
	d = y
	h = cD
	c = ae
	G = cd
	goto c
k:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+356))
	aV = aj + ad
	ea = *(*int64)(unsafe.Add(a, uint32(b)+348))
	*(*int64)(unsafe.Add(a, uint32(aV))) = ea
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = ce
	aW = y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aW
	y = aW
	ad = ad + 16
	ae = aj
	cd = ce
	goto I
L:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+324))
	aj = cC
	goto k
K:
	ag = 4
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	cx = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aU = aT << 1
	if uint32(af) < uint32(aU) {
		goto M
	}
	ah = af
N:
	if uint32(ah) < uint32(ag) {
		goto O
	}
	ai = ah
P:
	Fn8635(m, j+ag, aT, cx, ai, 4, aR)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cy != 1 {
		goto Q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, cz, cA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ah = aU
	goto N
O:
	ai = ag
	goto P
Q:
	cB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = ai
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cB
	m.G0 = j + 16
	goto L
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto m
	}
	Fn2144(m, e)
	a = m.M
m:
	cI = 0
	ei = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = ei
	cJ = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 367
	if cJ == 2 {
		bb = 20513812
		goto R
	}
	cK = 20513808
	a8 = b + 240
	cL = 0
	cM = m.G0
	k = cM - 32
	m.G0 = k
	a9 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = cL
	ba = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = a9
	cN = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cN
	ej = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ej
	cO = *(*int32)(unsafe.Add(a, _consts[28]))
	if cO != 2 {
		goto S
	}
	Fn4273(m, ba)
	a = m.M
	cP = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = a9
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if cQ == cP {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = k + 32
	bb = 20513812
R:
	cR = *(*int32)(unsafe.Add(a, uint32(bb)))
	Fn9339(m, b+24, w, cR)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cS != 1 {
		goto T
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = en
U:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if d == 0 {
		goto V
	}
	bq = d
	q = c
W:
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs + -1
	if bs != 1 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn9752(m, B+8)
	a = m.M
	if B == -1 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bt + -1
	if bt != 1 {
		goto f
	}
	Fn12725(m, B)
	a = m.M
f:
	db = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if !(db < 1) {
		dc = *(*int32)(unsafe.Add(a, uint32(q+8)))
		Fn12726(m, dc)
		a = m.M
	}
	bu = bq + -1
	if bu != 0 {
		bq = bu
		q = q + 16
		goto W
	}
V:
	if h == 0 {
		goto a
	}
	Fn12726(m, c)
	a = m.M
	goto a
S:
	Fn8670(m, cK, k+8)
	a = m.M
	goto n
o:
	switch d {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
Z:
	bY = d << 3
	V = Fn12723(m, bY)
	a = m.M
	if V == 0 {
		goto B
	}
	W = V
	bZ = d
	aC = 0
aa:
	F = c + aC
	dJ = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if dJ == -1 {
		goto ab
	}
	dK = *(*int32)(unsafe.Add(a, uint32(F+12)))
	aD = 8
	dL = *(*int32)(unsafe.Add(a, uint32(F+aD)))
	dM = *(*int32)(unsafe.Add(a, uint32(F)))
	Fn9805(m, b+aD, dM+aD)
	a = m.M
	b0 = dK
	b1 = dL
ac:
	*(*int32)(unsafe.Add(a, uint32(W))) = b1
	*(*int32)(unsafe.Add(a, uint32(W+4))) = b0
	b2 = bZ + -1
	if b2 != 0 {
		W = W + 8
		bZ = b2
		aC = aC + 16
		goto aa
	}
	Fn9373(m, b+320, V, d, 19630314, 1)
	a = m.M
	Fn12726(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h
	Fn10069(m, b+160, l1)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b3 != -3 {
		goto ad
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aE = b + 288
	b4 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if b5 == 0 {
		goto ae
	}
	b6 = b5
	v = b4
af:
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8 + -1
	if b8 != 1 {
		goto ag
	}
	Fn9750(m, v)
	a = m.M
ag:
	dQ = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if dQ < 1 {
		goto ah
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v+8)))
	Fn12725(m, dR)
	a = m.M
ah:
	b9 = b6 + -1
	if b9 != 0 {
		b6 = b9
		v = v + 16
		goto af
	}
ae:
	dS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dS == 0 {
		goto ai
	}
	Fn12725(m, b4)
	a = m.M
ai:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dT == 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn12726(m, dU)
	a = m.M
	goto a
aj:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if A == 0 {
		bv = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = Fn3114(m, A, b+24)
	a = m.M
	if g != 0 {
		goto ak
	}
	bc = b + 208
	cT = m.G0
	al = cT - 16
	m.G0 = al
	J = Fn4125(m)
	a = m.M
	if J == 0 {
		goto al
	}
	cU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cV = *(*int32)(unsafe.Add(a, _consts[31]))
	if cV == 2 {
		goto am
	}
	Fn8564(m, al+15)
	a = m.M
am:
	cW = *(*int32)(unsafe.Add(a, _consts[32]))
	if cU == cW {
		goto an
	}
	Fn8565(m, bc, J)
	a = m.M
ao:
	m.G0 = al + 16
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bd
	cX = *(*int32)(unsafe.Add(a, uint32(b)+209))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+155)) = cY
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	eo = *(*int64)(unsafe.Add(a, uint32(b)+216))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	bh = c1
	bi = bd
	cf = eo
	bj = cZ
	bk = c0
	bl = c2
	bm = c3
ap:
	an = bh
	ao = bi
	aH = cf
	ap = f
	aq = bj
	ar = bk
	as = bl
	at = bm
p:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto q
	}
	Fn2144(m, A)
	a = m.M
q:
	if ao == 0 {
		bv = ap
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(at)
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+155))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c8
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aH
	bp = b + 237
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(c9)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(da)
	goto U
ak:
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	switch am + -5 {
	case 0:
		goto aq
	default:
	case 8:
		goto ar
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+288)
	Fn8591(m, b+24, 16963033, b+240)
	a = m.M
	K = Fn12723(m, 12)
	a = m.M
	if K == 0 {
		goto aj
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = c6
	er = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(K))) = er
	bf = 1
	bg = 0
	bh = K
	bi = bf
	cf = 0
	bj = bg
	bk = 19578024
	bl = bf
	bm = bg
	goto ap
an:
	Fn8570(m, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn8566(m, bc)
	a = m.M
	goto ao
ar:
	ep = *(*int64)(unsafe.Add(a, uint32(g)))
	eq = *(*int64)(unsafe.Add(a, uint32(g+5)))
	if base.B2i32(ep^6876843109341619564|(eq^8388068008565632884) == 0) == 0 {
		goto r
	}
	an = g
	ao = 0
	aH = G
	ap = 1
	aq = f
	ar = f
	as = f
	at = f
	goto p
aq:
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if c4^1918987635|(c5^116) != 0 {
		goto r
	}
	be = 0
	an = g
	ao = be
	aH = G
	ap = be
	aq = f
	ar = f
	as = f
	at = f
	goto p
b:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bX == -2 {
		goto as
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dI
	if !(4294967293 < uint32(bX+-1)) {
		Fn12726(m, dH)
		a = m.M
	}
	if h == 0 {
		goto a
	}
	Fn12726(m, c)
	a = m.M
	goto a
s:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	if dG&1 == 0 {
		goto Z
	}
	goto b
at:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dd = 0
	es = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = es
	de = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 367
	if de == 2 {
		av = 20504060
		goto au
	}
	df = 20504056
	bx = b + 24
	dg = 0
	dh = m.G0
	l = dh - 32
	m.G0 = l
	by = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = dg
	bz = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = by
	di = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = di
	et = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = et
	dj = *(*int32)(unsafe.Add(a, _consts[30]))
	if dj != 2 {
		goto av
	}
	Fn4273(m, bz)
	a = m.M
	dk = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = by
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if dl == dk {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = l + 32
	av = 20504060
au:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = av
	C = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
	aw = b + 320
	dm = m.G0
	n = dm - 16
	m.G0 = n
	ax = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if ax == 20193232 {
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if dn&536870912 != 0 {
		goto g
	}
	do = Fn2627(m, ax, 20193232)
	a = m.M
	if do != 0 {
		goto g
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	P = -1
u:
	m.G0 = n + 16
	if P < 0 {
		goto aw
	}
	if P == 0 {
		goto ax
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn8690(m, b+24, Q)
	a = m.M
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ay == 0 {
		goto ay
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ex
az:
	bO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bP
	if bP != 0 {
		goto v
	}
	Fn2144(m, Q)
	a = m.M
	if ay != 0 {
		goto d
	}
	goto s
X:
	L = Fn12723(m, 8)
	a = m.M
	if L == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(L))) = 19591132
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = L
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bw
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bw
	if h == au {
		goto a
	}
	Fn12726(m, c)
	a = m.M
	goto a
av:
	Fn8670(m, df, l+8)
	a = m.M
	goto t
d:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dC == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aB == 0 {
		goto aA
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u)))
	if bU == 0 {
		goto aB
	}
	m.T0[bU].(func(*base.Module, int32))(m, aB)
	a = m.M
aB:
	dD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dD == 0 {
		goto b
	}
	Fn12726(m, aB)
	a = m.M
	goto b
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(b+284)
	t = b + 248
	bQ = 16780778
	aA = b + 24
	dA = m.G0
	E = dA - 16
	m.G0 = E
	if aA&1 == 0 {
		goto aC
	}
	T = Fn12722(m, 8)
	a = m.M
	if T == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bQ
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = int32(uint32(aA) >> 1)
	bR = 19578040
	bS = T
aE:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = bR
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bT)
	m.G0 = E + 16
	goto d
ay:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(b)+241)) = uint8(dz)
	goto az
aw:
	dv = m.G0
	az = dv - 16
	m.G0 = az
	R = Fn4125(m)
	a = m.M
	if R == 0 {
		cg = 0
		goto aF
	}
	dw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dx = *(*int32)(unsafe.Add(a, _consts[31]))
	if dx == 2 {
		goto aG
	}
	Fn8564(m, az+15)
	a = m.M
aG:
	dy = *(*int32)(unsafe.Add(a, _consts[32]))
	if dw == dy {
		goto aH
	}
	Fn8565(m, b+32, R)
	a = m.M
	cg = 1
aF:
	*(*int64)(unsafe.Add(a, uint32(b+24))) = cg
	m.G0 = az + 16
	ey = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if ey != 1 {
		goto aI
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eC
aJ:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eG
	goto d
g:
	dp = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dp != 20225472 {
		goto aK
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if bA != -1 {
		bJ = bA
		goto w
	}
aK:
	bB = Fn2165(m, C)
	a = m.M
	if bB != -1 {
		bJ = bB
		goto w
	}
	r = Fn4125(m)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(r+4)))
	bC = *(*int32)(unsafe.Add(a, _consts[3]))
	if dq == bC {
		goto aL
	}
	Fn4105(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	P = -1
	goto u
w:
	du = Fn1781(m, w, C, bJ, n+12)
	a = m.M
	if du != -3 {
		goto aM
	}
	N = 0
	O = -1
i:
	*(*int32)(unsafe.Add(a, uint32(aw))) = N
	P = O
	goto u
aL:
	bD = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bD != 20193232 {
		goto aN
	}
	bF = 17036955
	bG = bC
aO:
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	dt = Fn4103(m, bG, bF, n)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
	goto h
aN:
	dr = Fn2627(m, bD, 20193232)
	a = m.M
	if dr != 0 {
		goto aP
	}
	bE = 17036996
aQ:
	ds = *(*int32)(unsafe.Add(a, _consts[3]))
	bF = bE
	bG = ds
	goto aO
aP:
	bE = 17036955
	goto aQ
aM:
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if D == 0 {
		bK = 0
		N = bK
		O = bK
		goto i
	}
	bL = 1
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bM {
		N = D
		O = bL
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bM + 1
	N = D
	O = bL
	goto i
aH:
	Fn8570(m, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	s = b + 288
	S = Fn12722(m, 8)
	a = m.M
	if S != 0 {
		goto aR
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	goto aJ
aR:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(S))) = 19765396
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bN)
	goto aS
v:
	if ay == 0 {
		goto s
	}
	goto d
aT:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn8591(m, E+4, bQ, aA)
	a = m.M
	U = Fn12722(m, 12)
	a = m.M
	if U == 0 {
		goto aT
	}
	dB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = dB
	eH = *(*int64)(unsafe.Add(a, uint32(E)+4))
	*(*int64)(unsafe.Add(a, uint32(U))) = eH
	bR = 19578056
	bS = U
	goto aE
aA:
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[18]))
	if !(dE < dF) {
		Fn8601(m, u)
		a = m.M
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto b
	}
	Fn2144(m, u)
	a = m.M
	goto b
as:
	Fn8672(m, 19631636, 43, 19618216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dN = *(*int32)(unsafe.Add(a, uint32(F)))
	Fn9805(m, b, dN+8)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	b0 = dO
	b1 = dP
	goto ac
ad:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	eM = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = eP
	ch = 32
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(int32(4631))<<(uint(ch)%64) | base.I64_extend_i32_u(b+320)
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = base.I64_extend_i32_u(int32(4606))<<(uint(ch)%64) | base.I64_extend_i32_u(int32(19618232))
	X = b + 84
	ca = 16968084
	aF = b + 240
	cb = 1
	if aF&cb == 0 {
		goto aU
	}
	o = int32(uint32(aF) >> 1)
	if o == 0 {
		aG = cb
		goto x
	}
	Y = Fn12722(m, o)
	a = m.M
	if Y == 0 {
		goto aV
	}
	if o == 0 {
		aG = Y
		goto x
	}
	base.MemoryCopy(m, Y, ca, o)
	aG = Y
x:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(X))) = o
aW:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eQ
	dW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dW
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	Z = Fn12722(m, 112)
	a = m.M
	if Z != 0 {
		goto aX
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn8633(m, 1, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn8591(m, X, ca, aF)
	a = m.M
	goto aW
aY:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = cc
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	dX = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if dX == cc {
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn12726(m, dY)
	a = m.M
	goto a
aX:
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4294967297
	base.MemoryCopy(m, Z+8, b+24, int32(104))
	goto aY
}
func Fn10010(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var eV, eW, b, eX, eY, bD, eZ, e0, E, bE, bF, e1, e2, e3, e4, bG int32
	var ah, q, bn, e5, F, bo, e6, e7, e8, bH, bI, U, e9, bJ, bK, fa int32
	var bL, fb, bM, bN, fc, bO, bP, bQ, fd, ai, bR, bS, bT, ap, aq, ar int32
	var fe, ff, fg, bU, fh, fi, G, bV, bW, fj, fk, fl, fm, bX, aj, bp int32
	var fn, H, bq, fo, fp, fq, bY, bZ, V, fr, b0, b1, fs, b2, ft, b3 int32
	var b4, fu, b5, b6, b7, fv, ak, b8, b9, ca, as, at, au, fw, fx, fy int32
	var cb, fz, fA, I, cc, cd, fB, fC, fD, fE, ce, al, br, fF, J, bs int32
	var fG, fH, fI, cf, cg, W, fJ, ch, ci, fK, cj, fL, ck, cl, fM, cm int32
	var cn, co, fN, am, cp, cq, cr, av, aw, ax, K, fO, fP, X, fQ, fR int32
	var cs, fS, ct, fT, A, cu, cv, ay, fU, fV, fW, fX, az, bt, fY, fZ int32
	var f0, cw, aA, f1, f2, f3, f4, Y, cx, cy, f5, f6, f7, f8, aB, cz int32
	var f9, cA, n, ga, Z, aC, cB, aD, gb, gc, cC, aE, gd, ge, gf, gg int32
	var aa, cD, cE, gh, gi, gj, gk, aF, cF, gl, cG, o, gm, bu, cH, cI int32
	var ab, aG, cJ, aH, gn, gp, cK, aI, gq, gr, gs, gt, ac, cL, cM, gu int32
	var gv, gw, gx, aJ, cN, gy, cO, p, gz, bv, cP, cQ, ad, aK, cR, aL int32
	var bw, cS, cT, aM, L, gA, gB, ae, gC, gD, cU, gE, cV, gF, B, cW int32
	var cX, aN, gG, gH, gI, gJ, aO, bx, gK, cY, cZ, an, c0, c1, gL, gM int32
	var c, gN, gO, c2, gP, c3, gQ, c4, gR, gS, gT, aP, c5, c6, c7, gU int32
	var gV, C, gW, gX, af, gY, gZ, c8, c9, g0, D, g1, g2, da, g3, g4 int32
	var g5, g6, db, dc, aQ, aR, g7, g8, g9, dd, ha, hb, N, de, df, hc int32
	var hd, he, hf, dg, r, O, hg, dh, hh, d, di, aS, hi, aT, hj, hk int32
	var hl, aU, dj, dk, dl, hm, hn, ho, dm, hp, hq, P, dn, do, hr, hs int32
	var ht, hu, dp, s, dq, dr, hv, e, ds, aV, hw, aW, hx, hy, hz, hA int32
	var aX, hB, hC, dt, du, dv, hD, by, t, hE, dw, hF, f, dx, aY, hG int32
	var aZ, hH, hI, hJ, hK, a0, hL, hM, dy, dz, dA, hN, hO, a1, hP, hQ int32
	var hR, dB, hS, hT, Q, dC, dD, hU, hV, hW, hX, dE, u, dF, dG, hY int32
	var g, dH, a2, hZ, a3, h0, h1, h2, h3, a4, h4, h5, dI, dJ, dK, h6 int32
	var a5, dL, dM, bz, v, h7, dN, h8, h, dO, a6, h9, a7, ia, ib, ic int32
	var id, a8, ie, ig, dP, dQ, dR, ih, ii, a9, ij, ik, il, dS, im, in int32
	var R, dT, dU, io, ip, iq, ir, dV, w, is, dW, it, i, dX, ba, iu int32
	var bb, iv, iw, ix, bc, dY, dZ, iy, iz, iA, d0, iB, iC, S, d1, d2 int32
	var iD, iE, iF, iG, d3, x, iH, d4, iI, j, d5, bd, iJ, be, iK, iL int32
	var iM, bf, d6, d7, iN, iO, iP, d8, iQ, iR, T, d9, ea, iS, iT, iU int32
	var iV, eb, y, iW, ec, iX, k, ed, bg, iY, bh, iZ, i0, i1, bi, ee int32
	var ef, z, i2, i3, ag, i4, i5, eg, i6, eh, i7, l, ei, bj, i8, bk int32
	var i9, ja, jb, bl, ej, ek, el, em, bm int32
	var jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr int64
	var js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH int64
	var jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX int64
	var jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd int64
	var ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, en int64
	var eo, ep, bA, kt, ku, kv, eq, ao, er, es, kw, kx, ky, kz, kA, kB int64
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int64
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int64
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, et int64
	var eu, ev, ew, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, ex int64
	var ey, ez, eA, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, eB int64
	var eC, eD, eE, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, eF, eG int64
	var eH, eI, lW, lX, lY, lZ, l3, l4, l5, bB, eJ, eK, eL int64
	var l6, l7, eM, bC, l8, l9, eN, eO, ma, mb, eP, eQ, mc, md, eR, eS float64
	var me, mf, eT, eU float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eV, fc, fe, fu, fw, fM, fO, gA, gL, gW, g7, hm, hP, ij, iy, iN
	_ = i2
	eV = 0
	eW = m.G0
	b = eW - 512
	m.G0 = b
	jc = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = jc
	eX = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 511
	if eX == 2 {
		bG = 20509732
		goto aa
	}
	eY = 20509728
	bD = b + 200
	eZ = 0
	e0 = m.G0
	E = e0 - 32
	m.G0 = E
	bE = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = eZ
	bF = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = bF
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = bE
	e1 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = e1
	jd = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = jd
	e2 = *(*int32)(unsafe.Add(a, _consts[34]))
	if e2 != 2 {
		goto ab
	}
	Fn4273(m, bF)
	a = m.M
	e3 = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = bE
	e4 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if e4 == e3 {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = E + 32
	bG = 20509732
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(bG)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	bn = b + 200
	e5 = m.G0
	F = e5 - 16
	m.G0 = F
	bo = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bo == 20193232 {
		goto n
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bo+84)))
	if e6&536870912 != 0 {
		goto n
	}
	e7 = Fn2627(m, bo, 20193232)
	a = m.M
	if e7 != 0 {
		goto n
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	ar = -1
z:
	m.G0 = F + 16
	if ar < 0 {
		goto ac
	}
	if ar != 0 {
		goto ad
	}
	fe = 0
	je = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = je
	ff = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 511
	if ff == 2 {
		bX = 20509812
		goto ae
	}
	fg = 20509808
	bU = b + 200
	fh = 0
	fi = m.G0
	G = fi - 32
	m.G0 = G
	bV = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = fh
	bW = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = bW
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bV
	fj = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = fj
	jf = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = jf
	fk = *(*int32)(unsafe.Add(a, _consts[36]))
	if fk != 2 {
		goto af
	}
	Fn4273(m, bW)
	a = m.M
	fl = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = bV
	fm = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if fm == fl {
		goto A
	}
	Fn8563(m)
	a = m.M
A:
	m.G0 = G + 32
	bX = 20509812
ae:
	aj = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	bp = b + 200
	fn = m.G0
	H = fn - 16
	m.G0 = H
	bq = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bq == 20193232 {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bq+84)))
	if fo&536870912 != 0 {
		goto o
	}
	fp = Fn2627(m, bq, 20193232)
	a = m.M
	if fp != 0 {
		goto o
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	au = -1
B:
	m.G0 = H + 16
	if au < 0 {
		goto ag
	}
	if au != 0 {
		goto ah
	}
	fw = 0
	jg = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = jg
	fx = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 511
	if fx == 2 {
		ce = 20509748
		goto ai
	}
	fy = 20509744
	cb = b + 200
	fz = 0
	fA = m.G0
	I = fA - 32
	m.G0 = I
	cc = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = fz
	cd = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = cd
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cc
	fB = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = fB
	jh = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = jh
	fC = *(*int32)(unsafe.Add(a, _consts[38]))
	if fC != 2 {
		goto aj
	}
	Fn4273(m, cd)
	a = m.M
	fD = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = cc
	fE = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if fE == fD {
		goto C
	}
	Fn8563(m)
	a = m.M
C:
	m.G0 = I + 32
	ce = 20509748
ai:
	al = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	br = b + 200
	fF = m.G0
	J = fF - 16
	m.G0 = J
	bs = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bs == 20193232 {
		goto p
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bs+84)))
	if fG&536870912 != 0 {
		goto p
	}
	fH = Fn2627(m, bs, 20193232)
	a = m.M
	if fH != 0 {
		goto p
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	ax = -1
D:
	m.G0 = J + 16
	if ax < 0 {
		goto ak
	}
	if ax != 0 {
		goto al
	}
	K = b + 200
	fO = 20509752
	fP = m.G0
	X = fP - 16
	m.G0 = X
	ji = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = ji
	fQ = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(X))) = X + 15
	if fQ != 2 {
		goto am
	}
	cs = 20509764
an:
	m.G0 = X + 16
	fS = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = 0
	fT = m.G0
	A = fT - 64
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ct
	cu = Fn1799(m, q, fS, A+12)
	a = m.M
	if cu < ct {
		goto ao
	}
	if cu != 0 {
		goto ap
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cv
	bt = cv
E:
	*(*int32)(unsafe.Add(a, uint32(K))) = bt
	m.G0 = A + 64
	fY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if fY == 0 {
		goto aq
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 512
	return
ab:
	Fn8670(m, eY, E+8)
	a = m.M
	goto y
b:
	g7 = 0
	kk = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = kk
	g8 = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if g8 == 2 {
		dg = 20512684
		goto ar
	}
	g9 = 20512680
	dd = b + 464
	ha = 0
	hb = m.G0
	N = hb - 32
	m.G0 = N
	de = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = ha
	df = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = df
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = de
	hc = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = hc
	kl = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = kl
	hd = *(*int32)(unsafe.Add(a, _consts[42]))
	if hd != 2 {
		goto as
	}
	Fn4273(m, df)
	a = m.M
	he = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = de
	hf = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if hf == he {
		goto F
	}
	Fn8563(m)
	a = m.M
F:
	m.G0 = N + 32
	dg = 20512684
ar:
	r = b + 200
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	hg = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = 0
	hh = m.G0
	d = hh - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dh
	di = Fn1799(m, O, hg, d+8)
	a = m.M
	if di < dh {
		goto at
	}
	if di == 0 {
		goto au
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn8729(m, d+8, aS)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hi == 0 {
		goto av
	}
	km = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = kn
	l6 = *(*float64)(unsafe.Add(a, uint32(d)+24))
	ko = *(*int64)(unsafe.Add(a, uint32(d)+16))
	eo = 1
	eM = l6
	ep = ko
aw:
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = eM
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ep
	*(*int64)(unsafe.Add(a, uint32(r))) = eo
	dj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dj {
		goto d
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dk
	if dk != 0 {
		goto d
	}
	Fn2144(m, aS)
	a = m.M
d:
	m.G0 = d + 96
	bC = *(*float64)(unsafe.Add(a, uint32(b)+216))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+208))
	kt = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if kt != 1 {
		goto ax
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kv
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = bC
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
e:
	Fn2144(m, aR)
	a = m.M
	goto b
ay:
	Fn8570(m, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn8570(m, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn8570(m, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aM != 0 {
		goto aB
	}
	L = b + 200
	gA = 20509768
	gB = m.G0
	ae = gB - 16
	m.G0 = ae
	jP = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = jP
	gC = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ae + 15
	if gC != 2 {
		goto aC
	}
	cU = 20509780
aD:
	m.G0 = ae + 16
	gE = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = 0
	gF = m.G0
	B = gF - 64
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cV
	cW = Fn1799(m, q, gE, B+12)
	a = m.M
	if cW < cV {
		goto aE
	}
	if cW != 0 {
		goto aF
	}
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cX
	bx = cX
G:
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	m.G0 = B + 64
	gK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if gK == 0 {
		goto aG
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
al:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cS = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cS {
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = cT
	if cT == 0 {
		aR = bw
		goto e
	}
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aL = b + 168
	jL = *(*int64)(unsafe.Add(a, uint32(aL)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jO
	goto a
aH:
	ad = b + 168
	aK = Fn12722(m, 8)
	a = m.M
	if aK != 0 {
		goto aI
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cP {
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = cQ
	if cQ == 0 {
		aR = bv
		goto e
	}
	goto b
ak:
	gn = 0
	gp = *(*int32)(unsafe.Add(a, _consts[2]))
	cK = gp + 88
	aI = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = gn
	if aI == 0 {
		goto aH
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	gr = *(*int32)(unsafe.Add(a, _consts[31]))
	if gr == 2 {
		goto aJ
	}
	gs = 0
	gt = m.G0
	ac = gt - 16
	m.G0 = ac
	cL = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = gs
	cM = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = b + 511
	gu = *(*int32)(unsafe.Add(a, _consts[31]))
	if gu != 2 {
		goto aK
	}
	Fn4273(m, cM)
	a = m.M
	gv = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = cL
	gw = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if gw == gv {
		goto I
	}
	Fn8563(m)
	a = m.M
I:
	m.G0 = ac + 16
aJ:
	gx = *(*int32)(unsafe.Add(a, _consts[32]))
	if gq == gx {
		goto ay
	}
	aJ = b + 168
	cN = 0
	gy = m.G0
	cO = 48
	p = gy - cO
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = aI
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(cN)
	*(*uint8)(unsafe.Add(a, uint32(p)+36)) = uint8(cN)
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+47)) = uint8(gz)
	Fn11411(m, p+36, p+47)
	a = m.M
	jH = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = jK
	m.G0 = p + cO
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aH = b + 128
	jD = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jG
	goto a
aL:
	ab = b + 128
	aG = Fn12722(m, 8)
	a = m.M
	if aG != 0 {
		goto aM
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cH = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cH {
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = cI
	if cI != 0 {
		goto b
	}
	aR = bu
	goto e
ag:
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[2]))
	cC = gc + 88
	aE = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = gb
	if aE == 0 {
		goto aL
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ge = *(*int32)(unsafe.Add(a, _consts[31]))
	if ge == 2 {
		goto aN
	}
	gf = 0
	gg = m.G0
	aa = gg - 16
	m.G0 = aa
	cD = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = gf
	cE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = b + 511
	gh = *(*int32)(unsafe.Add(a, _consts[31]))
	if gh != 2 {
		goto aO
	}
	Fn4273(m, cE)
	a = m.M
	gi = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = cD
	gj = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if gj == gi {
		goto K
	}
	Fn8563(m)
	a = m.M
K:
	m.G0 = aa + 16
aN:
	gk = *(*int32)(unsafe.Add(a, _consts[32]))
	if gd == gk {
		goto az
	}
	aF = b + 128
	cF = 0
	gl = m.G0
	cG = 48
	o = gl - cG
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(cF)
	gm = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+47)) = uint8(gm)
	Fn11411(m, o+36, o+47)
	a = m.M
	jz = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(aF))) = jC
	m.G0 = o + cG
	goto J
ac:
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[2]))
	cw = f0 + 88
	aA = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = fZ
	if aA == 0 {
		goto aP
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	f2 = *(*int32)(unsafe.Add(a, _consts[31]))
	if f2 == 2 {
		goto aQ
	}
	f3 = 0
	f4 = m.G0
	Y = f4 - 16
	m.G0 = Y
	cx = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = f3
	cy = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = b + 511
	f5 = *(*int32)(unsafe.Add(a, _consts[31]))
	if f5 != 2 {
		goto aR
	}
	Fn4273(m, cy)
	a = m.M
	f6 = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = cx
	f7 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if f7 == f6 {
		goto L
	}
	Fn8563(m)
	a = m.M
L:
	m.G0 = Y + 16
aQ:
	f8 = *(*int32)(unsafe.Add(a, _consts[32]))
	if f1 == f8 {
		goto aA
	}
	aB = b + 88
	cz = 0
	f9 = m.G0
	cA = 48
	n = f9 - cA
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(cz)
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(cz)
	ga = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+47)) = uint8(ga)
	Fn11411(m, n+36, n+47)
	a = m.M
	jr = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(aB))) = ju
	m.G0 = n + cA
aS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aD = b + 88
	jv = *(*int64)(unsafe.Add(a, uint32(aD)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jy
	goto a
n:
	e8 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if e8 != 20225472 {
		goto aT
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if bH != -1 {
		bQ = bH
		goto M
	}
aT:
	bI = Fn2165(m, ah)
	a = m.M
	if bI != -1 {
		bQ = bI
		goto M
	}
	U = Fn4125(m)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bJ = *(*int32)(unsafe.Add(a, _consts[3]))
	if e9 == bJ {
		goto aU
	}
	Fn4105(m, U)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	ar = -1
	goto z
M:
	fd = Fn1781(m, q, ah, bQ, F+12)
	a = m.M
	if fd != -3 {
		goto aV
	}
	ap = 0
	aq = -1
r:
	*(*int32)(unsafe.Add(a, uint32(bn))) = ap
	ar = aq
	goto z
aU:
	bK = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bK != 20193232 {
		goto aW
	}
	bM = 17036955
	bN = bJ
aX:
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = U
	fc = Fn4103(m, bN, bM, F)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		goto q
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		goto q
	}
	Fn2144(m, U)
	a = m.M
	goto q
aW:
	fa = Fn2627(m, bK, 20193232)
	a = m.M
	if fa != 0 {
		goto aY
	}
	bL = 17036996
aZ:
	fb = *(*int32)(unsafe.Add(a, _consts[3]))
	bM = bL
	bN = fb
	goto aX
aY:
	bL = 17036955
	goto aZ
aV:
	ai = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if ai == 0 {
		bR = 0
		ap = bR
		aq = bR
		goto r
	}
	bS = 1
	bT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bT {
		ap = ai
		aq = bS
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bT + 1
	ap = ai
	aq = bS
	goto r
af:
	Fn8670(m, fg, G+8)
	a = m.M
	goto A
o:
	fq = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if fq != 20225472 {
		goto a0
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	if bY != -1 {
		b7 = bY
		goto N
	}
a0:
	bZ = Fn2165(m, aj)
	a = m.M
	if bZ != -1 {
		b7 = bZ
		goto N
	}
	V = Fn4125(m)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(V+4)))
	b0 = *(*int32)(unsafe.Add(a, _consts[3]))
	if fr == b0 {
		goto a1
	}
	Fn4105(m, V)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	au = -1
	goto B
N:
	fv = Fn1781(m, q, aj, b7, H+12)
	a = m.M
	if fv != -3 {
		goto a2
	}
	as = 0
	at = -1
t:
	*(*int32)(unsafe.Add(a, uint32(bp))) = as
	au = at
	goto B
a1:
	b1 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b1 != 20193232 {
		goto a3
	}
	b3 = 17036955
	b4 = b0
a4:
	*(*int32)(unsafe.Add(a, uint32(H))) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = V
	fu = Fn4103(m, b4, b3, H)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto s
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto s
	}
	Fn2144(m, V)
	a = m.M
	goto s
a3:
	fs = Fn2627(m, b1, 20193232)
	a = m.M
	if fs != 0 {
		goto a5
	}
	b2 = 17036996
a6:
	ft = *(*int32)(unsafe.Add(a, _consts[3]))
	b3 = b2
	b4 = ft
	goto a4
a5:
	b2 = 17036955
	goto a6
a2:
	ak = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if ak == 0 {
		b8 = 0
		as = b8
		at = b8
		goto t
	}
	b9 = 1
	ca = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ca {
		as = ak
		at = b9
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ca + 1
	as = ak
	at = b9
	goto t
aj:
	Fn8670(m, fy, I+8)
	a = m.M
	goto C
p:
	fI = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if fI != 20225472 {
		goto a7
	}
	cf = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if cf != -1 {
		co = cf
		goto O
	}
a7:
	cg = Fn2165(m, al)
	a = m.M
	if cg != -1 {
		co = cg
		goto O
	}
	W = Fn4125(m)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(W+4)))
	ch = *(*int32)(unsafe.Add(a, _consts[3]))
	if fJ == ch {
		goto a8
	}
	Fn4105(m, W)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	ax = -1
	goto D
O:
	fN = Fn1781(m, q, al, co, J+12)
	a = m.M
	if fN != -3 {
		goto a9
	}
	av = 0
	aw = -1
v:
	*(*int32)(unsafe.Add(a, uint32(br))) = av
	ax = aw
	goto D
a8:
	ci = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if ci != 20193232 {
		goto ba
	}
	ck = 17036955
	cl = ch
bb:
	*(*int32)(unsafe.Add(a, uint32(J))) = al
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = W
	fM = Fn4103(m, cl, ck, J)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cm {
		goto u
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cn
	if cn != 0 {
		goto u
	}
	Fn2144(m, W)
	a = m.M
	goto u
ba:
	fK = Fn2627(m, ci, 20193232)
	a = m.M
	if fK != 0 {
		goto bc
	}
	cj = 17036996
bd:
	fL = *(*int32)(unsafe.Add(a, _consts[3]))
	ck = cj
	cl = fL
	goto bb
bc:
	cj = 17036955
	goto bd
a9:
	am = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if am == 0 {
		cp = 0
		av = cp
		aw = cp
		goto v
	}
	cq = 1
	cr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cr {
		av = am
		aw = cq
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cr + 1
	av = am
	aw = cq
	goto v
am:
	fR = Fn8648(m, 20509760, X)
	a = m.M
	cs = fR
	goto an
P:
	az = A + 24
	jj = *(*int64)(unsafe.Add(a, uint32(az)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = jm
	bt = 1
	goto E
be:
	Fn8566(m, A+24)
	a = m.M
	goto P
bf:
	Fn8565(m, A+24, ay)
	a = m.M
	goto P
ap:
	fX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = fX
	bt = 0
	goto E
ao:
	ay = Fn4125(m)
	a = m.M
	if ay == 0 {
		goto be
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fV = *(*int32)(unsafe.Add(a, _consts[31]))
	if fV == 2 {
		goto bg
	}
	Fn8564(m, A+63)
	a = m.M
bg:
	fW = *(*int32)(unsafe.Add(a, _consts[32]))
	if fU != fW {
		goto bf
	}
	Fn8570(m, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	Z = b + 88
	aC = Fn12722(m, 8)
	a = m.M
	if aC != 0 {
		goto bh
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn11406(m, Y+4)
	a = m.M
	goto L
bh:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aC))) = 19765396
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(Z)+28)) = uint8(cB)
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cB)
	goto aS
aO:
	Fn11406(m, aa+4)
	a = m.M
	goto K
aM:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aG))) = 19765396
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+28)) = uint8(cJ)
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(cJ)
	goto J
aK:
	Fn11406(m, ac+4)
	a = m.M
	goto I
aI:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aK))) = 19765396
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(ad)+28)) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(cR)
	goto H
aG:
	an = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if an == 0 {
		goto w
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		goto w
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		goto w
	}
	Fn2144(m, an)
	a = m.M
w:
	if an != 0 {
		goto b
	}
	gL = 0
	gM = m.G0
	c = gM - 96
	m.G0 = c
	jY = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = jY
	gN = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if gN == 2 {
		c2 = 20506260
		goto bi
	}
	gO = Fn8648(m, 20506256, c+48)
	a = m.M
	c2 = gO
bi:
	gP = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	Fn9349(m, c+48, gP, c3)
	a = m.M
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if gQ != 1 {
		goto bj
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j2
bk:
	j3 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j6
	c7 = 1
bl:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c7)
	m.G0 = c + 96
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if gU == 0 {
		goto bm
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ka
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aB:
	cY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cY {
		goto b
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cZ
	if cZ == 0 {
		aR = aM
		goto e
	}
	goto b
aC:
	gD = Fn8648(m, 20509776, ae)
	a = m.M
	cU = gD
	goto aD
Q:
	aO = B + 24
	jQ = *(*int64)(unsafe.Add(a, uint32(aO)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(aO)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = jT
	bx = 1
	goto G
bn:
	Fn8566(m, B+24)
	a = m.M
	goto Q
bo:
	Fn8565(m, B+24, aN)
	a = m.M
	goto Q
aF:
	gJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = gJ
	bx = 0
	goto G
aE:
	aN = Fn4125(m)
	a = m.M
	if aN == 0 {
		goto bn
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	gH = *(*int32)(unsafe.Add(a, _consts[31]))
	if gH == 2 {
		goto bp
	}
	Fn8564(m, B+63)
	a = m.M
bp:
	gI = *(*int32)(unsafe.Add(a, _consts[32]))
	if gG != gI {
		goto bo
	}
	Fn8570(m, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if c4 != 2 {
		aP = c4
		goto R
	}
	if l2 == 0 {
		aP = 2
		goto R
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9349(m, c+8, gR, c3)
	a = m.M
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gS != 0 {
		goto bk
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	aP = gT
R:
	c5 = 0
	if aP&255 == 2 {
		goto bq
	}
	c6 = aP
br:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(c6)
	c7 = c5
	goto bl
bq:
	c6 = c5
	goto br
bm:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	C = b + 40
	gW = 20509784
	gX = m.G0
	af = gX - 16
	m.G0 = af
	kb = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = kb
	gY = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(af))) = af + 15
	if gY != 2 {
		goto bs
	}
	c8 = 20509796
bt:
	m.G0 = af + 16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	g0 = m.G0
	D = g0 - 48
	m.G0 = D
	Fn9349(m, D+8, q, c9)
	a = m.M
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if g1 != 1 {
		goto bu
	}
	kc = *(*int64)(unsafe.Add(a, uint32(D)+40))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = kf
	g2 = 1
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(g2)
x:
	m.G0 = D + 48
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if g6 != 1 {
		goto bv
	}
	kg = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bs:
	gZ = Fn8648(m, 20509792, af)
	a = m.M
	c8 = gZ
	goto bt
bu:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if da != 2 {
		g3 = 0
		*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(g3)
		*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(da)
		goto x
	}
	if l2 != 0 {
		g4 = *(*int32)(unsafe.Add(a, uint32(l2)))
		Fn9349(m, C, g4, c9)
		a = m.M
		goto x
	}
	g5 = 512
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(g5)
	goto x
bv:
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(gV)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 17
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if db == 2 {
		goto bw
	}
	dc = db
bx:
	*(*uint8)(unsafe.Add(a, uint32(b)+205)) = uint8(dc)
	aQ = Fn12722(m, 112)
	a = m.M
	if aQ != 0 {
		goto by
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	dc = 1
	goto bx
bz:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aQ
	goto a
by:
	*(*int64)(unsafe.Add(a, uint32(aQ))) = 4294967297
	base.MemoryCopy(m, aQ+8, b+200, int32(104))
	goto bz
as:
	Fn8670(m, g9, N+8)
	a = m.M
	goto F
bA:
	Fn8570(m, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	l7 = *(*float64)(unsafe.Add(a, uint32(d)+16))
	eo = 0
	eM = l7
	ep = 1
	goto aw
au:
	en = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = en
	*(*int64)(unsafe.Add(a, uint32(r))) = en
	goto d
at:
	aT = Fn4125(m)
	a = m.M
	if aT == 0 {
		goto bB
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	hk = *(*int32)(unsafe.Add(a, _consts[31]))
	if hk == 2 {
		goto bC
	}
	Fn8564(m, d+95)
	a = m.M
bC:
	hl = *(*int32)(unsafe.Add(a, _consts[32]))
	if hj == hl {
		goto bA
	}
	Fn8565(m, d+56, aT)
	a = m.M
bD:
	*(*int64)(unsafe.Add(a, uint32(r))) = 1
	aU = d + 56
	kp = *(*int64)(unsafe.Add(a, uint32(aU)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(aU)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ks
	goto d
bB:
	Fn8566(m, d+56)
	a = m.M
	goto bD
ax:
	if bA != 1 {
		goto bE
	}
	eq = base.I64_reinterpret_f64(bC)
	ao = eq & 9223372036854775807
	er = 0
	dl = base.B2i32(eq < er)
	es = 9218868437227405312
	if base.B2i32(ao == er)|base.B2i32(uint64(ao+-1) < 4503599627370495)&dl|base.B2i32(ao == es)|base.B2i32(es < ao)|base.B2i32(uint64(ao+-4503599627370496) < 9214364837600034816)&dl != 0 {
		goto bF
	}
bE:
	hm = 0
	kw = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = kw
	hn = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if hn == 2 {
		dp = 20506260
		goto bG
	}
	ho = 20506256
	dm = b + 464
	hp = 0
	hq = m.G0
	P = hq - 32
	m.G0 = P
	dn = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = hp
	do = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = do
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = dn
	hr = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = hr
	kx = *(*int64)(unsafe.Add(a, uint32(dm)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = kx
	hs = *(*int32)(unsafe.Add(a, _consts[46]))
	if hs != 2 {
		goto bH
	}
	Fn4273(m, do)
	a = m.M
	ht = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = dn
	hu = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if hu == ht {
		goto S
	}
	Fn8563(m)
	a = m.M
S:
	m.G0 = P + 32
	dp = 20506260
bG:
	s = b + 464
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = 0
	hv = m.G0
	e = hv - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dr
	ds = Fn1799(m, O, dq, e+44)
	a = m.M
	if ds < dr {
		goto bI
	}
	if ds == 0 {
		goto bJ
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, aV)
	a = m.M
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if hw == 0 {
		goto bK
	}
	ky = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = kB
	dt = 1
bL:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(dt)
	du = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < du {
		goto f
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dv
	if dv != 0 {
		goto f
	}
	Fn2144(m, aV)
	a = m.M
f:
	m.G0 = e + 96
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if hD != 1 {
		goto bM
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kJ
bN:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bB
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+314)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+322)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+330)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+338)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bB
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eL
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eK
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eJ
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
T:
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lZ
	l3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l3
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l5
	goto c
bO:
	if a9&255 == 2 {
		goto bP
	}
	el = a9
bQ:
	*(*uint8)(unsafe.Add(a, uint32(b)+289)) = uint8(el)
	if a1&255 == 2 {
		goto bR
	}
	em = a1
bS:
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(em)
	*(*float64)(unsafe.Add(a, uint32(b)+280)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eI
	*(*float64)(unsafe.Add(a, uint32(b)+264)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eE
	*(*float64)(unsafe.Add(a, uint32(b)+248)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eA
	*(*float64)(unsafe.Add(a, uint32(b)+232)) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ew
	*(*float64)(unsafe.Add(a, uint32(b)+216)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 18
	bm = Fn12722(m, 112)
	a = m.M
	if bm != 0 {
		goto bT
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	if bz != 2 {
		a9 = bz
		goto U
	}
	if l2 == 0 {
		a9 = bz
		goto U
	}
	v = b + 384
	h7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	dN = 0
	h8 = m.G0
	h = h8 - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = dN
	dO = Fn1799(m, h7, dF, h+44)
	a = m.M
	if dO < dN {
		goto bW
	}
	if dO == 0 {
		goto bX
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Fn8690(m, h, a6)
	a = m.M
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if h9 == 0 {
		goto bY
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = k9
	dP = 1
bZ:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(dP)
	dQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dQ {
		goto g
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dR
	if dR != 0 {
		goto g
	}
	Fn2144(m, a6)
	a = m.M
g:
	m.G0 = h + 96
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if ih != 0 {
		goto T
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(b)+385)))
	a9 = ii
U:
	ij = 0
	le = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = le
	ik = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b + 511
	if ik == 2 {
		dV = 20512700
		goto b0
	}
	il = 20512696
	dS = b + 424
	im = 0
	in = m.G0
	R = in - 32
	m.G0 = R
	dT = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = im
	dU = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = dU
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = dT
	io = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = io
	lf = *(*int64)(unsafe.Add(a, uint32(dS)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = lf
	ip = *(*int32)(unsafe.Add(a, _consts[50]))
	if ip != 2 {
		goto b1
	}
	Fn4273(m, dU)
	a = m.M
	iq = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = dT
	ir = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if ir == iq {
		goto V
	}
	Fn8563(m)
	a = m.M
V:
	m.G0 = R + 32
	dV = 20512700
b0:
	w = b + 464
	is = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = 0
	it = m.G0
	i = it - 96
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dW
	dX = Fn1799(m, O, is, i+8)
	a = m.M
	if dX < dW {
		goto b2
	}
	if dX == 0 {
		goto b3
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn8729(m, i+8, ba)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if iu == 0 {
		goto b4
	}
	lg = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = lh
	l8 = *(*float64)(unsafe.Add(a, uint32(i)+24))
	li = *(*int64)(unsafe.Add(a, uint32(i)+16))
	eu = 1
	eN = l8
	ev = li
b5:
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = eN
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ev
	*(*int64)(unsafe.Add(a, uint32(w))) = eu
	dY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dY {
		goto h
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dZ
	if dZ != 0 {
		goto h
	}
	Fn2144(m, ba)
	a = m.M
h:
	m.G0 = i + 96
	eO = *(*float64)(unsafe.Add(a, uint32(b)+480))
	ew = *(*int64)(unsafe.Add(a, uint32(b)+472))
	ln = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if ln != 1 {
		goto b6
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lp
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = eO
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ew
	goto c
bF:
	a5 = Fn12723(m, 8)
	a = m.M
	if a5 == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = 52
	*(*int32)(unsafe.Add(a, uint32(a5))) = 19589600
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a5
	dM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dM
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dM
	goto a
bH:
	Fn8670(m, ho, P+8)
	a = m.M
	goto S
b7:
	Fn8570(m, aW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(hC)
	dt = 0
	goto bL
bJ:
	hB = 512
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(hB)
	goto f
bI:
	aW = Fn4125(m)
	a = m.M
	if aW == 0 {
		goto b8
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	hy = *(*int32)(unsafe.Add(a, _consts[31]))
	if hy == 2 {
		goto b9
	}
	Fn8564(m, e+95)
	a = m.M
b9:
	hz = *(*int32)(unsafe.Add(a, _consts[32]))
	if hx == hz {
		goto b7
	}
	Fn8565(m, e+56, aW)
	a = m.M
ca:
	hA = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(hA)
	aX = e + 56
	kC = *(*int64)(unsafe.Add(a, uint32(aX)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = kF
	goto f
b8:
	Fn8566(m, e+56)
	a = m.M
	goto ca
bM:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	if l2 == 0 {
		a1 = by
		goto W
	}
	if by&255 != 2 {
		a1 = by
		goto W
	}
	t = b + 424
	hE = *(*int32)(unsafe.Add(a, uint32(l2)))
	dw = 0
	hF = m.G0
	f = hF - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = dw
	dx = Fn1799(m, hE, dq, f+44)
	a = m.M
	if dx < dw {
		goto cb
	}
	if dx == 0 {
		goto cc
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Fn8690(m, f, aY)
	a = m.M
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if hG == 0 {
		goto cd
	}
	kK = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = kN
	dy = 1
ce:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(dy)
	dz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dz {
		goto i
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dA
	if dA != 0 {
		goto i
	}
	Fn2144(m, aY)
	a = m.M
i:
	m.G0 = f + 96
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if hN != 0 {
		goto bN
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+425)))
	a1 = hO
W:
	hP = 0
	kS = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = kS
	hQ = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if hQ == 2 {
		dE = 20512764
		goto cf
	}
	hR = 20512760
	dB = b + 464
	hS = 0
	hT = m.G0
	Q = hT - 32
	m.G0 = Q
	dC = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = hS
	dD = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = dD
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = dC
	hU = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = hU
	kT = *(*int64)(unsafe.Add(a, uint32(dB)))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = kT
	hV = *(*int32)(unsafe.Add(a, _consts[52]))
	if hV != 2 {
		goto cg
	}
	Fn4273(m, dD)
	a = m.M
	hW = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = dC
	hX = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if hX == hW {
		goto X
	}
	Fn8563(m)
	a = m.M
X:
	m.G0 = Q + 32
	dE = 20512764
cf:
	u = b + 464
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = 0
	hY = m.G0
	g = hY - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = dG
	dH = Fn1799(m, O, dF, g+44)
	a = m.M
	if dH < dG {
		goto ch
	}
	if dH == 0 {
		goto ci
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, a2)
	a = m.M
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if hZ == 0 {
		goto cj
	}
	kU = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = kX
	dI = 1
ck:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dJ {
		goto j
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dK
	if dK != 0 {
		goto j
	}
	Fn2144(m, a2)
	a = m.M
j:
	m.G0 = g + 96
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if h6 != 1 {
		goto bV
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k5
	goto T
cl:
	Fn8570(m, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(hM)
	dy = 0
	goto ce
cc:
	hL = 512
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(hL)
	goto i
cb:
	aZ = Fn4125(m)
	a = m.M
	if aZ == 0 {
		goto cm
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	hI = *(*int32)(unsafe.Add(a, _consts[31]))
	if hI == 2 {
		goto cn
	}
	Fn8564(m, f+95)
	a = m.M
cn:
	hJ = *(*int32)(unsafe.Add(a, _consts[32]))
	if hH == hJ {
		goto cl
	}
	Fn8565(m, f+56, aZ)
	a = m.M
co:
	hK = 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(hK)
	a0 = f + 56
	kO = *(*int64)(unsafe.Add(a, uint32(a0)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = kR
	goto i
cm:
	Fn8566(m, f+56)
	a = m.M
	goto co
cg:
	Fn8670(m, hR, Q+8)
	a = m.M
	goto X
cp:
	Fn8570(m, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(h5)
	dI = 0
	goto ck
ci:
	h4 = 512
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(h4)
	goto j
ch:
	a3 = Fn4125(m)
	a = m.M
	if a3 == 0 {
		goto cq
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	h1 = *(*int32)(unsafe.Add(a, _consts[31]))
	if h1 == 2 {
		goto cr
	}
	Fn8564(m, g+95)
	a = m.M
cr:
	h2 = *(*int32)(unsafe.Add(a, _consts[32]))
	if h0 == h2 {
		goto cp
	}
	Fn8565(m, g+56, a3)
	a = m.M
cs:
	h3 = 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(h3)
	a4 = g + 56
	kY = *(*int64)(unsafe.Add(a, uint32(a4)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(a4)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = k1
	goto j
cq:
	Fn8566(m, g+56)
	a = m.M
	goto cs
ct:
	Fn8570(m, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(ig)
	dP = 0
	goto bZ
bX:
	ie = 512
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ie)
	goto g
bW:
	a7 = Fn4125(m)
	a = m.M
	if a7 == 0 {
		goto cu
	}
	ia = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ib = *(*int32)(unsafe.Add(a, _consts[31]))
	if ib == 2 {
		goto cv
	}
	Fn8564(m, h+95)
	a = m.M
cv:
	ic = *(*int32)(unsafe.Add(a, _consts[32]))
	if ia == ic {
		goto ct
	}
	Fn8565(m, h+56, a7)
	a = m.M
cw:
	id = 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(id)
	a8 = h + 56
	la = *(*int64)(unsafe.Add(a, uint32(a8)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(a8)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ld
	goto g
cu:
	Fn8566(m, h+56)
	a = m.M
	goto cw
b1:
	Fn8670(m, il, R+8)
	a = m.M
	goto V
cx:
	Fn8570(m, bb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	l9 = *(*float64)(unsafe.Add(a, uint32(i)+16))
	eu = 0
	eN = l9
	ev = 1
	goto b5
b3:
	et = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = et
	*(*int64)(unsafe.Add(a, uint32(w))) = et
	goto h
b2:
	bb = Fn4125(m)
	a = m.M
	if bb == 0 {
		goto cy
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	iw = *(*int32)(unsafe.Add(a, _consts[31]))
	if iw == 2 {
		goto cz
	}
	Fn8564(m, i+95)
	a = m.M
cz:
	ix = *(*int32)(unsafe.Add(a, _consts[32]))
	if iv == ix {
		goto cx
	}
	Fn8565(m, i+56, bb)
	a = m.M
cA:
	*(*int64)(unsafe.Add(a, uint32(w))) = 1
	bc = i + 56
	lj = *(*int64)(unsafe.Add(a, uint32(bc)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(bc)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = lm
	goto h
cy:
	Fn8566(m, i+56)
	a = m.M
	goto cA
b6:
	iy = 0
	lq = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = lq
	iz = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b + 511
	if iz == 2 {
		d3 = 20512716
		goto cB
	}
	iA = 20512712
	d0 = b + 424
	iB = 0
	iC = m.G0
	S = iC - 32
	m.G0 = S
	d1 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = iB
	d2 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = d2
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = d1
	iD = *(*int32)(unsafe.Add(a, uint32(d0)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = iD
	lr = *(*int64)(unsafe.Add(a, uint32(d0)))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = lr
	iE = *(*int32)(unsafe.Add(a, _consts[54]))
	if iE != 2 {
		goto cC
	}
	Fn4273(m, d2)
	a = m.M
	iF = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = d1
	iG = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if iG == iF {
		goto Y
	}
	Fn8563(m)
	a = m.M
Y:
	m.G0 = S + 32
	d3 = 20512716
cB:
	x = b + 464
	iH = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = 0
	iI = m.G0
	j = iI - 96
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d4
	d5 = Fn1799(m, O, iH, j+8)
	a = m.M
	if d5 < d4 {
		goto cD
	}
	if d5 == 0 {
		goto cE
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn8729(m, j+8, bd)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if iJ == 0 {
		goto cF
	}
	ls = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = lt
	ma = *(*float64)(unsafe.Add(a, uint32(j)+24))
	lu = *(*int64)(unsafe.Add(a, uint32(j)+16))
	ey = 1
	eP = ma
	ez = lu
cG:
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = eP
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ez
	*(*int64)(unsafe.Add(a, uint32(x))) = ey
	d6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < d6 {
		goto k
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = d7
	if d7 != 0 {
		goto k
	}
	Fn2144(m, bd)
	a = m.M
k:
	m.G0 = j + 96
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+480))
	eA = *(*int64)(unsafe.Add(a, uint32(b)+472))
	lz = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if lz != 1 {
		goto cH
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lB
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = eQ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eA
	goto c
cC:
	Fn8670(m, iA, S+8)
	a = m.M
	goto Y
cI:
	Fn8570(m, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	mb = *(*float64)(unsafe.Add(a, uint32(j)+16))
	ey = 0
	eP = mb
	ez = 1
	goto cG
cE:
	ex = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ex
	*(*int64)(unsafe.Add(a, uint32(x))) = ex
	goto k
cD:
	be = Fn4125(m)
	a = m.M
	if be == 0 {
		goto cJ
	}
	iK = *(*int32)(unsafe.Add(a, uint32(be)+4))
	iL = *(*int32)(unsafe.Add(a, _consts[31]))
	if iL == 2 {
		goto cK
	}
	Fn8564(m, j+95)
	a = m.M
cK:
	iM = *(*int32)(unsafe.Add(a, _consts[32]))
	if iK == iM {
		goto cI
	}
	Fn8565(m, j+56, be)
	a = m.M
cL:
	*(*int64)(unsafe.Add(a, uint32(x))) = 1
	bf = j + 56
	lv = *(*int64)(unsafe.Add(a, uint32(bf)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(bf)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ly
	goto k
cJ:
	Fn8566(m, j+56)
	a = m.M
	goto cL
cH:
	iN = 0
	lC = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = lC
	iO = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b + 511
	if iO == 2 {
		eb = 20512732
		goto cM
	}
	iP = 20512728
	d8 = b + 424
	iQ = 0
	iR = m.G0
	T = iR - 32
	m.G0 = T
	d9 = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = iQ
	ea = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = ea
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = d9
	iS = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = iS
	lD = *(*int64)(unsafe.Add(a, uint32(d8)))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = lD
	iT = *(*int32)(unsafe.Add(a, _consts[56]))
	if iT != 2 {
		goto cN
	}
	Fn4273(m, ea)
	a = m.M
	iU = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = d9
	iV = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if iV == iU {
		goto Z
	}
	Fn8563(m)
	a = m.M
Z:
	m.G0 = T + 32
	eb = 20512732
cM:
	y = b + 464
	iW = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = 0
	iX = m.G0
	k = iX - 96
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ec
	ed = Fn1799(m, O, iW, k+8)
	a = m.M
	if ed < ec {
		goto cO
	}
	if ed == 0 {
		goto cP
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn8729(m, k+8, bg)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if iY == 0 {
		goto cQ
	}
	lE = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = lF
	mc = *(*float64)(unsafe.Add(a, uint32(k)+24))
	lG = *(*int64)(unsafe.Add(a, uint32(k)+16))
	eC = 1
	eR = mc
	eD = lG
cR:
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = eR
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = eD
	*(*int64)(unsafe.Add(a, uint32(y))) = eC
	ee = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ee {
		goto l
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ef
	if ef != 0 {
		goto l
	}
	Fn2144(m, bg)
	a = m.M
l:
	m.G0 = k + 96
	eS = *(*float64)(unsafe.Add(a, uint32(b)+480))
	eE = *(*int64)(unsafe.Add(a, uint32(b)+472))
	lL = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if lL != 1 {
		goto cS
	}
	lM = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lN
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = eS
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eE
	goto c
cN:
	Fn8670(m, iP, T+8)
	a = m.M
	goto Z
cT:
	Fn8570(m, bh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	md = *(*float64)(unsafe.Add(a, uint32(k)+16))
	eC = 0
	eR = md
	eD = 1
	goto cR
cP:
	eB = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = eB
	*(*int64)(unsafe.Add(a, uint32(y))) = eB
	goto l
cO:
	bh = Fn4125(m)
	a = m.M
	if bh == 0 {
		goto cU
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	i0 = *(*int32)(unsafe.Add(a, _consts[31]))
	if i0 == 2 {
		goto cV
	}
	Fn8564(m, k+95)
	a = m.M
cV:
	i1 = *(*int32)(unsafe.Add(a, _consts[32]))
	if iZ == i1 {
		goto cT
	}
	Fn8565(m, k+56, bh)
	a = m.M
cW:
	*(*int64)(unsafe.Add(a, uint32(y))) = 1
	bi = k + 56
	lH = *(*int64)(unsafe.Add(a, uint32(bi)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(bi)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = lK
	goto l
cU:
	Fn8566(m, k+56)
	a = m.M
	goto cW
cS:
	z = b + 464
	i2 = 20512736
	i3 = m.G0
	ag = i3 - 16
	m.G0 = ag
	lO = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = lO
	i4 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ag + 15
	if i4 != 2 {
		goto cX
	}
	eg = 20512748
cY:
	m.G0 = ag + 16
	i6 = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = 0
	i7 = m.G0
	l = i7 - 96
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = eh
	ei = Fn1799(m, O, i6, l+8)
	a = m.M
	if ei < eh {
		goto cZ
	}
	if ei == 0 {
		goto c0
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn8729(m, l+8, bj)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if i8 == 0 {
		goto c1
	}
	lP = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = lQ
	me = *(*float64)(unsafe.Add(a, uint32(l)+24))
	lR = *(*int64)(unsafe.Add(a, uint32(l)+16))
	eG = 1
	eT = me
	eH = lR
c2:
	*(*float64)(unsafe.Add(a, uint32(z)+16)) = eT
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = eH
	*(*int64)(unsafe.Add(a, uint32(z))) = eG
	ej = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ej {
		goto m
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ek
	if ek != 0 {
		goto m
	}
	Fn2144(m, bj)
	a = m.M
m:
	m.G0 = l + 96
	eU = *(*float64)(unsafe.Add(a, uint32(b)+480))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+472))
	lW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if lW != 1 {
		goto bO
	}
	lX = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lY
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = eU
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eI
	goto c
cX:
	i5 = Fn8648(m, 20512744, ag)
	a = m.M
	eg = i5
	goto cY
c3:
	Fn8570(m, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	mf = *(*float64)(unsafe.Add(a, uint32(l)+16))
	eG = 0
	eT = mf
	eH = 1
	goto c2
c0:
	eF = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = eF
	*(*int64)(unsafe.Add(a, uint32(z))) = eF
	goto m
cZ:
	bk = Fn4125(m)
	a = m.M
	if bk == 0 {
		goto c4
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	ja = *(*int32)(unsafe.Add(a, _consts[31]))
	if ja == 2 {
		goto c5
	}
	Fn8564(m, l+95)
	a = m.M
c5:
	jb = *(*int32)(unsafe.Add(a, _consts[32]))
	if i9 == jb {
		goto c3
	}
	Fn8565(m, l+56, bk)
	a = m.M
c6:
	*(*int64)(unsafe.Add(a, uint32(z))) = 1
	bl = l + 56
	lS = *(*int64)(unsafe.Add(a, uint32(bl)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(bl)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = lV
	goto m
c4:
	Fn8566(m, l+56)
	a = m.M
	goto c6
bP:
	el = 1
	goto bQ
bR:
	em = 0
	goto bS
c7:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bm
	goto a
bT:
	*(*int64)(unsafe.Add(a, uint32(bm))) = 4294967297
	base.MemoryCopy(m, bm+8, b+200, int32(104))
	goto c7
}
func Fn10245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, L, bK, bL, bM, bN, v, N, ax, bO, ay, az, aA, aB, aC int32
	var aD, bP, O, P, aE, aF, aG, bQ, aH, bR, bS, bT, w, r, Q, bU int32
	var bV, R, bW, bX, aI, x, g, bY, bZ, aJ, k, aK, y, aL, s, aM int32
	var S, T, U, V, W, aN, b0, aO, b1, aP, X, Y, b2, b3, Z, b4 int32
	var b5, aQ, aa, b6, b7, ab, b8, b9, aR, ca, h, aS, cb, ac, z, cc int32
	var cd, ce, cf, cg, A, aT, ch, i, ci, cj, ck, cl, aU, cm, cn, co int32
	var cp, cq, cr, cs, ct, cu, B, cv, cw, l, ad, aV, cx, cy, cz, aW int32
	var aX, aY, cA, aZ, a0, cB, cC, ae, cD, j, cE, cF, cG, cH, af, cI int32
	var f, cJ, cK, d, n, C, a1, a2, cL, cM, t, cN, cO, cP, cQ, ag int32
	var o, cR, c, ah, D, a3, a4, ai, aj, ak, al, am, a5, a6, a7, a8 int32
	var cS, an, a9, ba, bb, e, bc, ao, cT, cU, cV, cW, cX, cY, cZ, E int32
	var c0, c1, c2, F, G, bd, be, bf, bg, c3, ap, bh, c4, p, aq, bi int32
	var bj, bk, c5, c6, c7, bl, bm, bn, bo, c8, c9, ar, bp, da, db, dc int32
	var dd, de, H, as, u, df, dg, bq, I, br, bs, dh, di, dj, q, at int32
	var dk, dl int32
	var J, dm, dn, do, dp, dq, bt, bu, bv, bw, bx, by, bz, bA, dr, ds int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, K, au, av, aw, dE int64
	var dF, bB, bC, bD, bE, bF, dG, dH, dI, dJ, bG, dK, dL, bH, dM, dN int64
	var dO, dP, dQ, dR, dS, bI, dT, dU, dV, dW, dX int64
	_, _ = bO, dk
	bJ = m.G0
	b = bJ - 688
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	if L <= -1 {
		goto x
	}
	bK = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = L + 1
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if bL == bK {
		goto y
	}
	bM = 0
	bN = m.G0
	v = bN - 16
	m.G0 = v
	N = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if N == 1 {
		goto z
	}
	ax = N
A:
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(ax)
	if N != 1 {
		goto d
	}
	bO = 0
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	az = 1
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(v)+15)) = uint8(ay)
	if ay == az {
		goto B
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[22]))
	if aB == aA {
		goto C
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[23]))
	bP = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, _consts[24])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[22])) = aC
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(aC)
	O = aA
D:
	P = *(*int32)(unsafe.Add(a, uint32(aD+O)))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aF
	if aF != 0 {
		goto l
	}
	Fn2144(m, P)
	a = m.M
l:
	aG = O + 4
	if aB<<2 != aG {
		O = aG
		goto D
	}
	if bP == 0 {
		goto d
	}
	Fn12725(m, aD)
	a = m.M
d:
	m.G0 = v + 16
y:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	aH = 8
	Fn8626(m, b+496, 19595984, l1, l2, l3, b+aH, aH)
	a = m.M
	dm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	if dm != 1 {
		goto E
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+528))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+524))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+520))
	H = bS
	as = bT
	u = bR
m:
	if as != 1 {
		goto F
	}
	if H != 0 {
		goto G
	}
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = dg + 88
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = u
	if I == df {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto e
	}
	Fn2144(m, I)
	a = m.M
e:
	at = 0
n:
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = dl + -1
	m.G0 = b + 688
	return at
o:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	de = *(*int32)(unsafe.Add(a, uint32(b)+88))
	H = dd
	as = dc
	u = de
	goto m
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bp {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bp + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = -1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	Fn10243(m, b+64, ar, 1, b+416, b+496, da, db)
	a = m.M
	goto o
q:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dX
	goto p
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+384))
	C = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if C == -2 {
		goto I
	}
	a1 = 0
J:
	a2 = n + a1
	if C == -2 {
		goto K
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+388))
	t = cL
L:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn10247(m, b+336, a2, t, X)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if cP != 1 {
		goto M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cQ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+348))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+340))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dL
	ag = b + 496
	o = b + 640
	cR = m.G0
	c = cR - 48
	m.G0 = c
	ah = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if uint32(ah) < uint32(t) {
		goto N
	}
	D = t
O:
	a3 = 1
	a4 = 0
	ai = a2
	aj = t
	ak = a4
	al = a4
	am = a3
P:
	if aj != 0 {
		goto Q
	}
	a5 = D - al
	if uint32(D) < uint32(a5) {
		goto R
	}
	a6 = a5
S:
	ba = a6
	bb = am
T:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bb
	bH = 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(int32(4743))<<(uint(bH)%64) | base.I64_extend_i32_u(c+24)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(4744))<<(uint(bH)%64) | base.I64_extend_i32_u(o)
	Fn8591(m, c+12, 16778238, c+32)
	a = m.M
	e = Fn12722(m, 72)
	a = m.M
	if e == 0 {
		goto U
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bc + 1
V:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	dM = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = dM
	cT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cT
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(ag))) = 4294967296
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	switch cU + ao {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
f:
	m.G0 = c + 48
	dN = *(*int64)(unsafe.Add(a, uint32(b)+500))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = dO
	cY = *(*int32)(unsafe.Add(a, uint32(b)+516))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cZ
	dP = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dQ
Y:
	if C == -2 {
		goto Z
	}
	if !(4294967293 < uint32(C+-1)) {
		Fn12726(m, n)
		a = m.M
	}
g:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if c8 != -1 {
		goto p
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	at = c9
	goto n
aa:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dJ
	bG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bG
	if base.I32_wrap_i64(bG) != -1 {
		goto q
	}
	goto r
ab:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	cK = m.G0
	d = cK - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 687
	bF = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bF)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bF)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cI = m.G0
	f = cI - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19759420
	cJ = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(cJ)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cH = m.G0
	af = cH - 16
	m.G0 = af
	if L != -1 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, af+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ax = bM
	goto A
C:
	bQ = 0
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(bQ)
	goto d
B:
	Fn10203(m, v+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == w {
		goto ad
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q == 0 {
		goto af
	}
	if Q != 20198636 {
		goto ag
	}
	R = 2
ah:
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint32(b)+97)) = uint8(R)
	aI = R
ai:
	x = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == x {
		s = x
		goto h
	}
	if g == 20198636 {
		s = 0
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+87)))
	if bZ&16 != 0 {
		goto aj
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = aJ + 1
ak:
	k = b + 496
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aK + 1
al:
	y = Fn12722(m, 8)
	a = m.M
	if y != 0 {
		goto am
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cE = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(j)+24))
	H = cF
	as = cG
	u = cE
	goto m
an:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+670)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+662)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+654)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+646)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bE
	Fn8641(m, b+104, 19595868, 6, b+496)
	a = m.M
	j = b + 96
	goto b
af:
	bX = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(bX)
	aI = 2
	goto ai
ag:
	Fn8690(m, b+496, Q)
	a = m.M
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	if bU != 0 {
		goto an
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+497)))
	R = bV
	goto ah
h:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if S == aM {
		T = x
		goto s
	}
	if S == 20198636 {
		T = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = b + 48
s:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V == U {
		W = U
		goto t
	}
	if V == 20198636 {
		W = U
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = b + 52
t:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aN == 0 {
		goto ao
	}
	Fn9635(m, b+496, aN)
	a = m.M
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	if b0 != 0 {
		goto ap
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+497)))
	*(*uint8)(unsafe.Add(a, uint32(b)+177)) = uint8(aO)
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(b1)
	X = aO
aq:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Y == 0 {
		goto ar
	}
	if Y != 20198636 {
		goto as
	}
	Z = 2
at:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(b)+217)) = uint8(Z)
	aQ = Z
au:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aa == 0 {
		goto av
	}
	if aa != 20198636 {
		goto aw
	}
	ab = 2
ax:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+256)) = uint8(b8)
	*(*uint8)(unsafe.Add(a, uint32(b)+257)) = uint8(ab)
	aR = ab
ay:
	if s != 0 {
		goto az
	}
	aZ = 255
aA:
	a0 = 0
	Fn9636(m, b+496, r, a0, a0)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(b)+496))
	switch cB + 1 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		goto aa
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	s = b + 44
	goto h
aD:
	Fn8641(m, b+144, 19595874, 5, b+496)
	a = m.M
	j = b + 136
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aL)
	goto aD
ao:
	aP = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(aP)
	X = aP
	goto aq
ap:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dq
	Fn8641(m, b+184, 19582450, 13, b+640)
	a = m.M
	j = b + 176
	goto b
ar:
	b5 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+216)) = uint16(b5)
	aQ = 2
	goto au
aE:
	bt = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+670)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+662)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+654)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+646)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bw
	Fn8641(m, b+224, 19592976, 8, b+496)
	a = m.M
	j = b + 216
	goto b
as:
	Fn8690(m, b+496, Y)
	a = m.M
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	if b2 != 0 {
		goto aE
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+497)))
	Z = b3
	goto at
av:
	b9 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(b9)
	aR = 2
	goto ay
aF:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+670)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+662)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+654)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+646)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bA
	Fn8641(m, b+264, 19595892, 7, b+496)
	a = m.M
	j = b + 256
	goto b
aw:
	Fn8690(m, b+496, aa)
	a = m.M
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	if b6 != 0 {
		goto aF
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+497)))
	ab = b7
	goto ax
az:
	ca = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 0
	h = Fn3114(m, ca, b+480)
	a = m.M
	if h != 0 {
		goto aG
	}
	aS = b + 504
	cb = m.G0
	ac = cb - 16
	m.G0 = ac
	z = Fn4125(m)
	a = m.M
	if z == 0 {
		goto aH
	}
	cc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cd = *(*int32)(unsafe.Add(a, _consts[31]))
	if cd == 2 {
		goto aI
	}
	Fn8564(m, ac+15)
	a = m.M
aI:
	ce = *(*int32)(unsafe.Add(a, _consts[32]))
	if cc == ce {
		goto aJ
	}
	Fn8565(m, aS, z)
	a = m.M
aK:
	m.G0 = ac + 16
	dr = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+652)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+516))
	*(*int64)(unsafe.Add(a, uint32(b)+660)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+524))
	*(*int64)(unsafe.Add(a, uint32(b)+668)) = dt
	cf = *(*int32)(unsafe.Add(a, uint32(b)+532))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cg
aL:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+650))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+642))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+658))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+666))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dD
	K = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+406)) = K
	au = *(*int64)(unsafe.Add(a, uint32(b)+382))
	*(*int64)(unsafe.Add(a, uint32(b)+342)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+390))
	*(*int64)(unsafe.Add(a, uint32(b)+350)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+398))
	*(*int64)(unsafe.Add(a, uint32(b)+358)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+366)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+326)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+318)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+310)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+302)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	goto o
aM:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+641)))
	aZ = cA
	goto aA
aG:
	A = b + 640
	aT = *(*int32)(unsafe.Add(a, uint32(b)+480))
	ch = m.G0
	i = ch - 16
	m.G0 = i
	switch aT + -5 {
	case 0:
		goto aN
	case 1:
		goto aO
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn9351(m, b+648, 16963339, i+8)
	a = m.M
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cq)
i:
	m.G0 = i + 16
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+640)))
	if cs != 1 {
		goto aM
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = b + 468
	ct = Fn8814(m, b+496, b+480)
	a = m.M
	if ct != 0 {
		goto ac
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cu
	dy = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dy
	B = Fn12723(m, 12)
	a = m.M
	if B == 0 {
		goto ab
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cv
	dz = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(B))) = dz
	cw = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if cw == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+520))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+516))
	if ad == 0 {
		goto aP
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if aV == 0 {
		goto aQ
	}
	m.T0[aV].(func(*base.Module, int32))(m, ad)
	a = m.M
aQ:
	cx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cx != 0 {
		Fn12726(m, ad)
		a = m.M
	}
c:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+676)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = 19578104
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+648)) = uint8(aY)
	goto aL
aJ:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn8566(m, aS)
	a = m.M
	goto aK
aR:
	cr = 512
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(cr)
	goto i
aO:
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = h + 4
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if cl^1651666790|(cm^25705) != 0 {
		goto aS
	}
	cn = 256
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(cn)
	goto i
aN:
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if ci^1869376609|(cj^119) != 0 {
		goto u
	}
	ck = 0
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ck)
	goto i
aS:
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if co^1869506409|(cp^25970) == 0 {
		goto aR
	}
	goto u
aP:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, _consts[18]))
	if !(cy < cz) {
		Fn8601(m, l)
		a = m.M
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
	goto c
aB:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+500))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = dF
	goto r
aC:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+508))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+504))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = ae + cC*72
	Fn10246(m, b+376|4, b+640)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 0
	goto q
ae:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	a1 = 16
	goto J
K:
	cM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	t = cM
	goto L
M:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dS
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+632)) = uint8(E)
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bI
	c0 = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+678)) = uint8(c0)
	*(*uint8)(unsafe.Add(a, uint32(b)+677)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = E
	*(*uint8)(unsafe.Add(a, uint32(b)+676)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bI
	*(*uint8)(unsafe.Add(a, uint32(b)+658)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(b)+657)) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(b)+656)) = uint8(cN)
	c1 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+655)) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(b)+654)) = uint8(aI)
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+653)) = uint8(c2)
	*(*uint8)(unsafe.Add(a, uint32(b)+652)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = b + 496
	Fn10249(m, b+416, cO+8, b+296, b+640)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+668))
	G = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if G == E {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto j
	}
	Fn2144(m, G)
	a = m.M
j:
	if F == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto k
	}
	Fn2144(m, F)
	a = m.M
k:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if c3 == 0 {
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+508))
	if ap == 0 {
		goto v
	}
	bh = ap << 3
	if bh+ap != -17 {
		c4 = *(*int32)(unsafe.Add(a, uint32(b)+504))
		Fn12726(m, c4-bh+-8)
		a = m.M
	}
v:
	p = b + 296
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if aq < 0 {
		goto aT
	}
	bi = 3
aU:
	switch bi {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto aV
	case 5:
		goto aW
	case 6:
		goto aX
	default:
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk + -1
	if bk != 1 {
		goto a
	}
	Fn9646(m, b+300)
	a = m.M
a:
	goto Y
N:
	D = ah
	goto O
aY:
	ba = D + a3 - an
	bb = a9
	goto T
Q:
	a7 = ak + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	cS = base.B2i32(a8 == 10)
	if a8 == 10 {
		goto aZ
	}
	an = al
a0:
	a9 = am + cS
	if ak != ah {
		ai = ai + 1
		aj = aj + -1
		ak = a7
		al = an
		am = a9
		goto P
	}
	goto aY
R:
	a6 = 0
	goto S
aZ:
	an = a7
	goto a0
w:
	cX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Fn12725(m, cX)
	a = m.M
	goto f
U:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	cW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cW != 0 {
		goto w
	}
	goto f
W:
	cV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cV == 0 {
		goto f
	}
	goto w
aX:
	bl = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm + -1
	if bm != 1 {
		goto a
	}
	Fn9647(m, b+300)
	a = m.M
	goto a
aW:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if c6 < 1 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Fn12725(m, c7)
	a = m.M
	goto a
aV:
	if aq == 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn12725(m, c5)
	a = m.M
	goto a
aT:
	bi = aq ^ -2147483648
	goto aU
Z:
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto g
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
	goto g
F:
	dj = m.G0
	q = dj - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(q))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(q)
	Fn8594(m, 16780778, q+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	dh = *(*int32)(unsafe.Add(a, uint32(u+4)))
	di = *(*int32)(unsafe.Add(a, uint32(u+12)))
	Fn8567(m, H, dh, di)
	a = m.M
	at = 0
	goto n
}
func Fn10250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, H, bG, bH, bI, bJ, u, I, ax, bK, ay, az, aA, aB, aC int32
	var aD, bL, J, K, aE, aF, aG, bM, bN, bO, bP, L, c, aH, N, bQ int32
	var bR, O, bS, P, Q, R, aI, aJ, bT, aK, v, j, bU, bV, aL, n int32
	var aM, w, aN, S, T, U, aO, aP, q, aQ, V, W, aR, bW, aS, bX int32
	var X, Y, Z, aT, aU, aV, aW, aa, bY, bZ, ab, b0, ac, ad, ae, aX int32
	var aY, b1, aZ, af, b2, b3, ag, b4, ah, ai, aj, a0, a1, b5, a2, b6 int32
	var x, ak, a3, b7, b8, b9, ca, h, al, cb, k, a4, cc, am, y, cd int32
	var ce, cf, cg, ch, z, a5, ci, l, cj, ck, cl, cm, a6, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, A, cw, cx, o, an, a7, cy, cz, cA, a8 int32
	var a9, ba, B, bb, cB, bc, cC, cD, ao, cE, bd, C, D, be, bf, bg int32
	var bh, cF, ap, bi, cG, bj, aq, bk, cH, cI, bl, cJ, E, bm, bn, cK int32
	var cL, ar, cM, i, cN, cO, g, cP, cQ, cR, r, s, t, d, f, e int32
	var cS, cT, bo, F, bp, bq, cU, p, cV, cW, br, cX, cY int32
	var as, cZ, bs, bt, bu, bv, c0, c1, c2, c3, bw, bx, by, bz, bA, bB int64
	var bC, bD, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, G, at, au, av, aw, bE int64
	_, _ = bK, cX
	bF = m.G0
	b = bF - 752
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	if H <= -1 {
		goto s
	}
	bG = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = H + 1
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if bH == bG {
		goto t
	}
	bI = 0
	bJ = m.G0
	u = bJ - 16
	m.G0 = u
	I = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if I == 1 {
		goto u
	}
	ax = I
v:
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(ax)
	if I != 1 {
		goto g
	}
	bK = 0
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	az = 1
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(ay)
	if ay == az {
		goto w
	}
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[22]))
	if aB == aA {
		goto x
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[23]))
	bL = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, _consts[24])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[22])) = aC
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(aC)
	J = aA
y:
	K = *(*int32)(unsafe.Add(a, uint32(aD+J)))
	aE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aF
	if aF != 0 {
		goto l
	}
	Fn2144(m, K)
	a = m.M
l:
	aG = J + 4
	if aB<<2 != aG {
		J = aG
		goto y
	}
	if bL == 0 {
		goto g
	}
	Fn12725(m, aD)
	a = m.M
g:
	m.G0 = u + 16
t:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	Fn8626(m, b+560, 19596280, l1, l2, l3, b, 7)
	a = m.M
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	if cZ != 1 {
		goto z
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+592))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+588))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+584))
	d = bN
	f = bP
	e = bO
a:
	if f != 1 {
		goto A
	}
	if e != 0 {
		goto B
	}
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[2]))
	bo = cT + 88
	F = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = d
	if F == cS {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto e
	}
	Fn2144(m, F)
	a = m.M
e:
	br = 0
C:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = cY + -1
	m.G0 = b + 752
	return br
c:
	Fn2144(m, c)
	a = m.M
	d = r
	f = s
	e = t
	goto a
b:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = cP
	f = cR
	e = cQ
	goto a
D:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cO = m.G0
	g = cO - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 751
	bE = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bE)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bE)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cM = m.G0
	i = cM - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19759420
	cN = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cL = m.G0
	ar = cL - 16
	m.G0 = ar
	if H != -1 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, ar+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ax = bI
	goto v
x:
	bM = 0
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(bM)
	goto g
w:
	Fn10203(m, u+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == L {
		goto F
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
H:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if N == 0 {
		goto I
	}
	if N != 20198636 {
		goto J
	}
	O = 2
K:
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(bS)
	*(*uint8)(unsafe.Add(a, uint32(b)+81)) = uint8(O)
	aK = O
L:
	v = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == v {
		q = v
		goto h
	}
	if j == 20198636 {
		q = 0
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+87)))
	if bV&16 != 0 {
		goto M
	}
	aL = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < aL {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = aL + 1
N:
	n = b + 560
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aM + 1
O:
	w = Fn12722(m, 8)
	a = m.M
	if w != 0 {
		goto P
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bT = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(bT)
	aK = 2
	goto L
Q:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+734)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+726)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+718)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+710)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bv
	Fn8641(m, b+88, 19595868, 6, b+560)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		d = P
		f = R
		e = Q
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		d = P
		f = R
		e = Q
		goto a
	}
	r = P
	s = R
	t = Q
	goto c
J:
	Fn8690(m, b+560, N)
	a = m.M
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if bQ != 0 {
		goto Q
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	O = bR
	goto K
h:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V == aQ {
		W = v
		goto m
	}
	if V == 20198636 {
		W = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = b + 36
m:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aR == 0 {
		goto R
	}
	Fn9635(m, b+560, aR)
	a = m.M
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if bW != 0 {
		goto S
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	*(*uint8)(unsafe.Add(a, uint32(b)+161)) = uint8(aS)
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(bX)
	aW = aS
T:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa == 0 {
		goto U
	}
	if aa != 20198636 {
		goto V
	}
	ab = 2
W:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(b)+201)) = uint8(ab)
	aZ = ab
X:
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if af == 0 {
		goto Y
	}
	if af != 20198636 {
		goto Z
	}
	ag = 2
aa:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+240)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(b)+241)) = uint8(ag)
	a2 = ag
ab:
	Fn10251(m, b+448, c)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if b6 == -1 {
		goto ac
	}
	x = b + 488 | 4
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = -1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	Fn10243(m, b+488, ak, 2, b+448, b+560, b7, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	c4 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = c6
	ca = *(*int32)(unsafe.Add(a, uint32(x)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	q = b + 32
	goto h
ae:
	Fn8641(m, b+128, 19595874, 5, b+560)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+152))
	T = *(*int32)(unsafe.Add(a, uint32(b)+148))
	U = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		d = S
		f = U
		e = T
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP == 0 {
		r = S
		s = U
		t = T
		goto c
	}
	d = S
	f = U
	e = T
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aN)
	goto ae
R:
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(aV)
	aW = aV
	goto T
S:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c3
	Fn8641(m, b+168, 19582450, 13, b+704)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		d = X
		f = Z
		e = Y
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU == 0 {
		r = X
		s = Z
		t = Y
		goto c
	}
	d = X
	f = Z
	e = Y
	goto a
U:
	b1 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+200)) = uint16(b1)
	aZ = 2
	goto X
af:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+734)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+726)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+718)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+710)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bz
	Fn8641(m, b+208, 19592976, 8, b+560)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+232))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+224))
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		d = ac
		f = ae
		e = ad
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY == 0 {
		r = ac
		s = ae
		t = ad
		goto c
	}
	d = ac
	f = ae
	e = ad
	goto a
V:
	Fn8690(m, b+560, aa)
	a = m.M
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if bY != 0 {
		goto af
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	ab = bZ
	goto W
Y:
	b5 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(b5)
	a2 = 2
	goto ab
ag:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+734)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+726)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+718)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+710)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bD
	Fn8641(m, b+248, 19595892, 7, b+560)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+264))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		d = ah
		f = aj
		e = ai
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 == 0 {
		r = ah
		s = aj
		t = ai
		goto c
	}
	d = ah
	f = aj
	e = ai
	goto a
Z:
	Fn8690(m, b+560, af)
	a = m.M
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if b2 != 0 {
		goto ag
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	ag = b3
	goto aa
ac:
	h = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h
	al = *(*int32)(unsafe.Add(a, uint32(b)+452))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = al
	if q == 0 {
		bc = 255
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 0
	k = Fn3114(m, cb, b+544)
	a = m.M
	if k != 0 {
		goto ah
	}
	a4 = b + 568
	cc = m.G0
	am = cc - 16
	m.G0 = am
	y = Fn4125(m)
	a = m.M
	if y == 0 {
		goto ai
	}
	cd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ce = *(*int32)(unsafe.Add(a, _consts[31]))
	if ce == 2 {
		goto aj
	}
	Fn8564(m, am+15)
	a = m.M
aj:
	cf = *(*int32)(unsafe.Add(a, _consts[32]))
	if cd == cf {
		goto ak
	}
	Fn8565(m, a4, y)
	a = m.M
al:
	m.G0 = am + 16
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+572))
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+580))
	*(*int64)(unsafe.Add(a, uint32(b)+724)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+588))
	*(*int64)(unsafe.Add(a, uint32(b)+732)) = c9
	cg = *(*int32)(unsafe.Add(a, uint32(b)+596))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+568))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ch
am:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+714))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+706))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+722))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+730))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dj
	G = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+398)) = G
	at = *(*int64)(unsafe.Add(a, uint32(b)+374))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+382))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+390))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+322)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+314)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+306)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+298)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if al != 0 {
		goto an
	}
	if 1073741823 < B {
		goto b
	}
	bb = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		goto b
	}
ao:
	Fn2144(m, h)
	a = m.M
	goto b
o:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if al != 0 {
		goto ap
	}
	if 1073741823 < E {
		goto f
	}
	bm = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm == 0 {
		goto p
	}
f:
	if bj != -1 {
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	br = cK
	goto C
aq:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cJ
	goto o
an:
	if 1073741823 < B {
		goto b
	}
	bl = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto b
	}
	goto ao
n:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+696)) = uint8(ao)
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aw
	cE = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+742)) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint32(b)+741)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+733)) = aw
	*(*uint8)(unsafe.Add(a, uint32(b)+722)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(b)+721)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(b)+720)) = uint8(cD)
	bd = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+719)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(b)+718)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(b)+717)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(b)+716)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = b + 560
	Fn10252(m, b+408, cC+8, b+284, b+704)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+732))
	D = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if D == ao {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto i
	}
	Fn2144(m, D)
	a = m.M
i:
	if C == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto j
	}
	Fn2144(m, C)
	a = m.M
j:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if cF == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if ap == 0 {
		goto q
	}
	bi = ap << 3
	if bi+ap != -17 {
		cG = *(*int32)(unsafe.Add(a, uint32(b)+568))
		Fn12726(m, cG-bi+-8)
		a = m.M
	}
q:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if bj == -1 {
		goto aq
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bk {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bk + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = -1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	Fn10243(m, b+48, aq, 2, b+408, b+560, cH, cI)
	a = m.M
	goto o
as:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+705)))
	bc = cB
	goto n
ah:
	z = b + 704
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+544))
	ci = m.G0
	l = ci - 16
	m.G0 = l
	switch a5 + -5 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l)
	Fn9351(m, b+712, 16963339, l+8)
	a = m.M
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cr)
k:
	m.G0 = l + 16
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+704)))
	if ct != 1 {
		goto as
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b + 532
	cu = Fn8814(m, b+560, b+544)
	a = m.M
	if cu != 0 {
		goto E
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cv
	de = *(*int64)(unsafe.Add(a, uint32(b)+532))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = de
	A = Fn12723(m, 12)
	a = m.M
	if A == 0 {
		goto D
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+528))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cw
	df = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(A))) = df
	cx = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if cx == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+584))
	an = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if an == 0 {
		goto av
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a7 == 0 {
		goto aw
	}
	m.T0[a7].(func(*base.Module, int32))(m, an)
	a = m.M
aw:
	cy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cy != 0 {
		Fn12726(m, an)
		a = m.M
	}
d:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+740)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = 19578104
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+712)) = uint8(ba)
	goto am
ak:
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn8566(m, a4)
	a = m.M
	goto al
ax:
	cs = 512
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(cs)
	goto k
au:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	a6 = k + 4
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if cm^1651666790|(cn^25705) != 0 {
		goto ay
	}
	co = 256
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(co)
	goto k
at:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if cj^1869376609|(ck^119) != 0 {
		goto r
	}
	cl = 0
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(cl)
	goto k
ay:
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if cp^1869506409|(cq^25970) == 0 {
		goto ax
	}
	goto r
av:
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[18]))
	if !(cz < cA) {
		Fn8601(m, o)
		a = m.M
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto d
	}
	Fn2144(m, o)
	a = m.M
	goto d
p:
	Fn2144(m, h)
	a = m.M
	goto f
ap:
	if 1073741823 < E {
		goto f
	}
	bn = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto f
	}
	goto p
G:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Fn8567(m, e, cV, cW)
	a = m.M
	goto e
A:
	cU = m.G0
	p = cU - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(p))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(p)
	Fn8594(m, 16780778, p+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, dT, b, dU, a7, dV, dW, bZ, a8, ab, dX, b0, dY, b1, dZ, d0 int32
	var ay, az, d1, d2, b2, G, b3, b4, b5, b6, b7, a9, b8, d3, b9, d4 int32
	var q, ca, d5, d6, cb, cc, cd, ce, cf, aA, cg, ba, bb, ch, bc, H int32
	var z, l, c, p, n, u, s, o, r, A, B, C, ci, d7, d8, D int32
	var E, h, i, j, cj, bd, ck, cl, cm, J, cn, d9, ea, aB, eb, ec int32
	var co, cp, cq, ed, ee, cr, ef, eg, eh, cs, aC, ei, ct, cu, cv, aD int32
	var aE, be, bf, t, aF, ej, ai, ek, el, em, bg, aG, en, K, bh, cw int32
	var eo, cx, bi, ep, eq, er, es, et, bj, aj, cy, aH, aI, cz, bk, eu int32
	var L, bl, cA, ev, cB, bm, ew, ex, ey, ez, eA, aJ, ac, cC, eB, aK int32
	var eC, N, bn, cD, eD, cE, bo, eE, eF, eG, eH, cF, bp, aL, cG, ak int32
	var cH, eI, aM, eJ, eK, bq, e, cI, cJ, eL, eM, aN, eN, aO, aP, br int32
	var cK, O, cL, eO, bs, bt, bu, bv, cM, bw, cN, cO, bx, by, bz, bA int32
	var bB, aQ, cP, bC, eP, P, cQ, cR, eQ, eR, aR, eS, eT, cS, cT, cU int32
	var eU, eV, f, bD, k, F, d, cV, cW, eW, eX, cX, cY, ad, ae, eY int32
	var cZ, c0, c1, c2, Q, I, al, eZ, af, e0, aS, e1, e2, e3, aT, c3 int32
	var c4, c5, c6, e4, e5, e6, e7, e8, c7, c8, e9, aU, fa, fb, bE, fc int32
	var c9, aV, da, db, dc, R, bF, dd, fd, am, fe, aW, ff, S, bG, de int32
	var bH, df, fg, dg, bI, bJ, fh, fi, fj, fk, fl, fm, bK, bL, dh, bM int32
	var di, bN, dj, aX, aY, dk, bO, fn, T, bP, dl, fo, dm, bQ, fp, fq int32
	var fr, fs, ft, aZ, ag, dn, a0, do, dp, dq, a1, bR, dr, ds, dt, U int32
	var du, fu, fv, a2, fw, fx, dv, dw, dx, fy, an, ao, ap, fz, fA, dy int32
	var dz, V, W, X, Y, fB, fC, dA, dB, aq, ar, as, at, g, dC, dD int32
	var fD, fE, a3, fF, a4, a5, bS, dE, Z, dF, fG, bT, bU, bV, bW, dG int32
	var bX, dH, dI, fH, v, w, x, y, bY, dJ, dK, dL, aa, dM, fI, fJ int32
	var a6, fK, fL, dN, dO, dP, fM, dQ, dR, au, av, aw, ax int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int64
	var f3, dS, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj int64
	var gk, gl float64
	_, _ = ek, fH
	ah = 0
	dT = m.G0
	b = dT - 320
	m.G0 = b
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dU == -2147483641 {
		goto M
	}
	a7 = Fn12723(m, 72)
	a = m.M
	if a7 != 0 {
		goto N
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.G0 = b + 320
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	gh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gj
	goto n
a:
	bY = b + 36
	dJ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if dK == 0 {
		goto O
	}
	dL = dK
	aa = dJ
P:
	Fn9357(m, aa+16)
	a = m.M
	dM = aa + 56
	fI = *(*int32)(unsafe.Add(a, uint32(dM)))
	if fI == -1 {
		goto Q
	}
	Fn9358(m, dM)
	a = m.M
Q:
	fJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fJ != -1 {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	fK = 0
	fL = *(*int32)(unsafe.Add(a, _consts[18]))
	if fK < fL {
		goto S
	}
	Fn8601(m, a6)
	a = m.M
h:
	dP = dL + -1
	if dP != 0 {
		dL = dP
		aa = aa + 72
		goto P
	}
O:
	fM = *(*int32)(unsafe.Add(a, uint32(bY)))
	if fM == 0 {
		goto T
	}
	Fn12725(m, dJ)
	a = m.M
T:
	dQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if dQ <= 1073741823 {
		goto U
	}
	au = v
	av = w
	aw = x
	ax = y
	goto f
N:
	g = b + 176
	dC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dC < 0 {
		goto V
	}
	dD = 3
W:
	switch dD {
	default:
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483648
c:
	dI = b + 248
	Fn10560(m, dI, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = -1
	fH = 0
	gc = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gc
	gd = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gd
	ge = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ge
	gf = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gf
	gg = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gg
	base.MemoryCopy(m, a7, dI, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto n
M:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = 0
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[64])))
	if az == d0 {
		goto ae
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[64]))) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[65]))) = d2 + -1
	Fn2197(m, az)
	a = m.M
	G = az
af:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[5]))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+3836)))
	b6 = b5 + 4
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	a9 = G + -8
	*(*int32)(unsafe.Add(a, uint32(b7))) = a9
	b8 = G + -4
	d3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7 | d3&3
	*(*int32)(unsafe.Add(a, uint32(G+28))) = b3
	*(*int32)(unsafe.Add(a, uint32(G+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(G+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(G+8))) = b3
	b9 = b4 + 3824
	d4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(a9))) = b5
	*(*int32)(unsafe.Add(a, uint32(b6))) = a9
	q = G
ag:
	if q == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 34359738368
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if a8 != 0 {
		goto ai
	}
	cb = -2
	cc = a8
	cd = ab
	ce = ah
	cf = ah
aj:
	aA = 8
	cg = dV + aA
	ba = ab + a8<<5
	bb = b + 104 | 4
	ch = b + 164
	bc = 0
	H = b + 304
	z = cb
	l = bc
	c = cc
	p = bc
	n = cd
	u = ce
	s = cf
	o = aA
	r = aA
	A = ah
	B = ah
	C = ah
b:
	ci = base.B2i32(n == ba)
	if ci == 0 {
		goto ak
	}
	D = ba
	E = -2
	h = A
	i = B
	j = C
al:
	if z != -2 {
		goto am
	}
	if l != 0 {
		ad = l
		ae = o
		goto e
	}
	if dZ == 0 {
		goto an
	}
	cj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(cj) < uint32(b1) {
		goto ao
	}
an:
	bd = b + 36
	ck = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if cl == 0 {
		goto ap
	}
	cm = cl
	J = ck
aq:
	Fn9357(m, J+16)
	a = m.M
	cn = J + 56
	d9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if d9 == -1 {
		goto ar
	}
	Fn9358(m, cn)
	a = m.M
ar:
	ea = *(*int32)(unsafe.Add(a, uint32(J)))
	if ea != -1 {
		goto as
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J+4)))
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[18]))
	if eb < ec {
		goto at
	}
	Fn8601(m, aB)
	a = m.M
i:
	cq = cm + -1
	if cq != 0 {
		cm = cq
		J = J + 72
		goto aq
	}
ap:
	ed = *(*int32)(unsafe.Add(a, uint32(bd)))
	if ed == 0 {
		goto au
	}
	Fn12725(m, ck)
	a = m.M
au:
	au = -1
	av = l
	aw = q
	ax = o
	goto f
ah:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	b2 = Fn4220(m, 20190240)
	a = m.M
	if b2 != 0 {
		G = b2
		goto af
	}
	Fn1777(m, 20193444)
	a = m.M
	q = 0
	goto ag
ai:
	d5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cb = -1
	cc = d6
	cd = ab + 32
	ce = ab + 16
	cf = d5
	goto aj
ak:
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	D = n + 32
	E = -1
	h = n + 16
	i = d7
	j = d8
	goto al
g:
	z = E
	l = aq
	c = j
	p = ar
	n = D
	u = h
	s = i
	o = as
	r = at
	A = h
	B = i
	C = j
	goto b
o:
	switch R {
	case 0:
		goto av
	default:
	case 2:
		goto aw
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ga
	an = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d == 0 {
		v = R
		w = an
		x = ap
		y = ao
		goto a
	}
	fz = 0
	fA = *(*int32)(unsafe.Add(a, _consts[18]))
	if fz < fA {
		goto ax
	}
	Fn8601(m, d)
	a = m.M
	v = R
	w = an
	x = ap
	y = ao
	goto a
p:
	dc = 1
	v = da
	w = dc
	x = dc
	y = db
	goto a
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d == 0 {
		goto ay
	}
	al = b + 248
	eZ = m.G0
	af = eZ - 48
	m.G0 = af
	e0 = Fn1807(m, q, d, I)
	a = m.M
	if -1 < e0 {
		dS = 0
		goto az
	}
	aS = Fn4125(m)
	a = m.M
	if aS == 0 {
		goto aA
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	e2 = *(*int32)(unsafe.Add(a, _consts[31]))
	if e2 == 2 {
		goto aB
	}
	Fn8564(m, af+47)
	a = m.M
aB:
	e3 = *(*int32)(unsafe.Add(a, _consts[32]))
	if e1 == e3 {
		goto aC
	}
	Fn8565(m, af+8, aS)
	a = m.M
aD:
	aT = af + 8
	f0 = *(*int64)(unsafe.Add(a, uint32(aT)+24))
	*(*int64)(unsafe.Add(a, uint32(al)+32)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(aT)+16))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = f3
	dS = 1
az:
	*(*int64)(unsafe.Add(a, uint32(al))) = dS
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto r
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c4
	if c4 != 0 {
		goto r
	}
	Fn2144(m, I)
	a = m.M
r:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c5 {
		goto s
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c6
	if c6 != 0 {
		goto s
	}
	Fn2144(m, d)
	a = m.M
s:
	m.G0 = af + 48
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if e4 == 0 {
		goto aE
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f6
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	v = 1
	w = e5
	x = c
	y = e6
	goto a
aF:
	Fn10249(m, b+104, cg, u, l3)
	a = m.M
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c2 != -1 {
		R = c2
		bF = c1
		goto o
	}
	Q = c1
	goto q
e:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cZ {
		goto t
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c0
	if c0 != 0 {
		goto t
	}
	Fn2144(m, q)
	a = m.M
t:
	au = 0
	av = ad
	aw = eY
	ax = ae
	goto f
u:
	if n == ba {
		goto aG
	}
	cV = 0
aH:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(cV)
	if dX&1 != 0 {
		goto aI
	}
	Fn10249(m, b+104, cg, u, l3)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cW == -1 {
		Q = bD
		goto q
	}
	R = cW
	bF = bD
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	aQ = b + 88
	cP = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eP = base.I32_div_u_s(cP-bC, int32(72))
	if cP == bC {
		goto aJ
	}
	P = bC
	cQ = eP
aK:
	Fn9357(m, P+16)
	a = m.M
	cR = P + 56
	eQ = *(*int32)(unsafe.Add(a, uint32(cR)))
	if eQ == -1 {
		goto aL
	}
	Fn9358(m, cR)
	a = m.M
aL:
	eR = *(*int32)(unsafe.Add(a, uint32(P)))
	if eR != -1 {
		goto aM
	}
	aR = *(*int32)(unsafe.Add(a, uint32(P+4)))
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[18]))
	if eS < eT {
		goto aN
	}
	Fn8601(m, aR)
	a = m.M
j:
	cU = cQ + -1
	if cU != 0 {
		P = P + 72
		cQ = cU
		goto aK
	}
aJ:
	eU = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if eU == 0 {
		goto aO
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Fn12725(m, eV)
	a = m.M
aO:
	f = bx
	bD = by
	k = bz
	F = bA
	d = 0
	goto u
aP:
	bx = cv
	by = aE
	bz = be
	bA = bf
	bB = t + 72
	goto l
aQ:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	Fn9637(m, b+48)
	a = m.M
	aq = l
	ar = p
	as = o
	at = r
	goto g
ao:
	aM = Fn12723(m, 10)
	a = m.M
	if aM == 0 {
		goto aR
	}
	eJ = 0
	eK = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	*(*uint16)(unsafe.Add(a, uint32(aM)+8)) = uint16(eK)
	fY = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(aM))) = fY
	bq = Fn12723(m, 72)
	a = m.M
	if bq == 0 {
		goto aQ
	}
	e = b + 176
	cI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cI < 0 {
		goto aX
	}
	cJ = 3
aY:
	switch cJ {
	default:
	case 1:
		goto aZ
	case 2:
		goto a0
	case 3:
		goto a1
	case 4:
		goto a2
	case 5:
		goto a3
	case 6:
		goto a4
	case 7:
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
d:
	cO = b + 248
	Fn10560(m, cO, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 45097156633
	base.MemoryCopy(m, bq, cO, int32(72))
	da = eJ
	db = bq
	goto p
am:
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(ee)
	Fn10592(m, b+48, dW+aA, s, c, l3)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch cr + 1 {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
	case 3:
		goto aW
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fP
	ef = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	v = cr
	w = ef
	x = eh
	y = eg
	goto a
as:
	Fn9645(m, J)
	a = m.M
	goto i
at:
	co = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < co {
		goto i
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cp
	if cp != 0 {
		goto i
	}
	Fn2144(m, aB)
	a = m.M
	goto i
a6:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = l
	bD = p
	k = o
	F = r
	d = eI
	goto u
a7:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	ct = cs * 72
	cu = aC + ct
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	if cs == 0 {
		bx = l
		by = p
		bz = o
		bA = r
		bB = aC
		goto l
	}
	cv = l
	aD = 0
	aE = p
	be = o
	bf = r
a8:
	t = aC + aD
	aF = *(*int32)(unsafe.Add(a, uint32(t+56)))
	if aF == -2 {
		goto aP
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(t+60)))
	*(*int64)(unsafe.Add(a, uint32(ch))) = fQ
	ej = *(*int32)(unsafe.Add(a, uint32(t+68)))
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aF
	fR = *(*int64)(unsafe.Add(a, uint32(t)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fX
	ai = Fn12723(m, 5)
	a = m.M
	if ai == 0 {
		goto aV
	}
	ek = 0
	el = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(ai)+4)) = uint8(el)
	em = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(ai))) = em
	if aF == -1 {
		goto a9
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bg != aF {
		goto v
	}
	aG = b + 160
	en = m.G0
	K = en - 16
	m.G0 = K
	bh = 4
	cw = *(*int32)(unsafe.Add(a, uint32(aG)))
	eo = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	cx = cw << 1
	if uint32(bh) < uint32(cx) {
		goto ba
	}
	bi = bh
bb:
	Fn8635(m, K+bh, cw, eo, bi, 8, 16)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ep != 1 {
		goto bc
	}
	eq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	er = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn8633(m, eq, er)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	bx = ak
	by = ak
	bz = bp
	bA = aL
	bB = cu
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cy
	base.MemoryCopy(m, b+248, b+104, int32(72))
	if c != 0 {
		goto be
	}
	aI = 1
x:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cz == -1 {
		goto bf
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bk != cz {
		goto y
	}
	eu = m.G0
	L = eu - 16
	m.G0 = L
	bl = 4
	cA = *(*int32)(unsafe.Add(a, uint32(H)))
	ev = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cB = cA << 1
	if uint32(bl) < uint32(cB) {
		goto bg
	}
	bm = bl
bh:
	Fn8635(m, L+bl, cA, ev, bm, 8, 16)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ew != 1 {
		goto bi
	}
	ex = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn8633(m, ex, ey)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	aj = Fn12723(m, 48)
	a = m.M
	if aj == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(aj))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 3
	cy = 1
	goto w
v:
	et = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bj = et + bg<<4
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(bj))) = 21474836480
	cy = bg + 1
	goto w
ba:
	bi = cx
	goto bb
bc:
	es = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bi
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = es
	m.G0 = K + 16
	goto v
be:
	aH = Fn12723(m, c)
	a = m.M
	if aH == 0 {
		goto aT
	}
	if c == 0 {
		aI = aH
		goto x
	}
	base.MemoryCopy(m, aH, s, c)
	aI = aH
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cC
	base.MemoryCopy(m, b+176, b+248, int32(72))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aE != eB {
		bp = be
		aL = bf
		goto A
	}
	aK = b + 36
	eC = m.G0
	N = eC - 16
	m.G0 = N
	bn = 4
	cD = *(*int32)(unsafe.Add(a, uint32(aK)))
	eD = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	cE = cD << 1
	if uint32(bn) < uint32(cE) {
		goto bj
	}
	bo = bn
bk:
	Fn8635(m, N+bn, cD, eD, bo, 8, 72)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if eE != 1 {
		goto bl
	}
	eF = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn8633(m, eF, eG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	ac = Fn12723(m, 48)
	a = m.M
	if ac == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 3
	cC = 1
	goto z
y:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aJ = eA + bk<<4
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	cC = bk + 1
	goto z
bg:
	bm = cB
	goto bh
bi:
	ez = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ez
	m.G0 = L + 16
	goto y
A:
	cG = 72
	base.MemoryCopy(m, aL+p*72+aD, b+176, cG)
	ak = aE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	cH = aD + cG
	if ct != cH {
		cv = ak
		aD = cH
		aE = ak
		be = bp
		bf = aL
		goto a8
	}
	goto bd
bm:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bp = cF
	aL = cF
	goto A
bj:
	bo = cE
	goto bk
bl:
	eH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bo
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = eH
	m.G0 = N + 16
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bv
	goto d
B:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn8633(m, 1, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn8633(m, 4, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = cN + 1
	if cN < 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bw
	goto d
a4:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = cM + 1
	if 0 <= cM {
		goto bn
	}
	goto B
a3:
	cK = -1
	O = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if eO != cK {
		goto bq
	}
	bt = cL
	bu = cK
C:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto d
a2:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	gk = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = gk
	goto d
a1:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aN != 0 {
		goto br
	}
	br = 4
D:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(eM)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	goto d
a0:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = fZ
	goto d
aZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(eL)
	goto d
aX:
	cJ = cI ^ -2147483648
	goto aY
br:
	eN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aO = aN << 2
	aP = Fn12722(m, aO)
	a = m.M
	if aP == 0 {
		goto bp
	}
	if aO == 0 {
		br = aP
		goto D
	}
	base.MemoryCopy(m, aP, eN, aO)
	br = aP
	goto D
bq:
	if O == 0 {
		bt = 1
		bu = 0
		goto C
	}
	bs = Fn12722(m, O)
	a = m.M
	if bs == 0 {
		goto bo
	}
	if O == 0 {
		goto bs
	}
	base.MemoryCopy(m, bs, cL, O)
bs:
	bt = bs
	bu = O
	goto C
aM:
	Fn9645(m, P)
	a = m.M
	goto j
aN:
	cS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cS {
		goto j
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cT
	if cT != 0 {
		goto j
	}
	Fn2144(m, aR)
	a = m.M
	goto j
aG:
	cV = ca
	goto aH
aI:
	if f == 0 {
		goto aF
	}
	if d == 0 {
		ad = f
		ae = k
		goto e
	}
	eW = 0
	eX = *(*int32)(unsafe.Add(a, _consts[18]))
	if !(eW < eX) {
		Fn8601(m, d)
		a = m.M
		ad = f
		ae = k
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		ad = f
		ae = k
		goto e
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	if cY != 0 {
		ad = f
		ae = k
		goto e
	}
	Fn2144(m, d)
	a = m.M
	ad = f
	ae = k
	goto e
aE:
	if dY == 0 {
		z = E
		l = f
		c = j
		p = Q
		n = D
		u = h
		s = i
		o = k
		r = F
		A = h
		B = i
		C = j
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(e9) <= uint32(b0) {
		z = E
		l = f
		c = j
		p = Q
		n = D
		u = h
		s = i
		o = k
		r = F
		A = h
		B = i
		C = j
		goto b
	}
	aU = Fn12723(m, 10)
	a = m.M
	if aU == 0 {
		goto bt
	}
	fa = 0
	fb = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	*(*uint16)(unsafe.Add(a, uint32(aU)+8)) = uint16(fb)
	f7 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(aU))) = f7
	bE = Fn12723(m, 72)
	a = m.M
	if bE == 0 {
		goto bu
	}
	fc = m.G0
	c9 = 16
	aV = fc - c9
	m.G0 = aV
	Fn10559(m, aV, l2)
	a = m.M
	Fn10560(m, b+248, aV)
	a = m.M
	m.G0 = aV + c9
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2147483674
	base.MemoryCopy(m, bE, b+248, int32(72))
	da = fa
	db = bE
	goto p
ay:
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[18]))
	if e7 < e8 {
		goto bv
	}
	Fn8601(m, I)
	a = m.M
	aq = f
	ar = Q
	as = k
	at = F
	goto g
aC:
	Fn8570(m, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn8566(m, af+8)
	a = m.M
	goto aD
bv:
	c7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c7 {
		z = E
		l = f
		c = j
		p = Q
		n = D
		u = h
		s = i
		o = k
		r = F
		A = h
		B = i
		C = j
		goto b
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c8
	if c8 != 0 {
		z = E
		l = f
		c = j
		p = Q
		n = D
		u = h
		s = i
		o = k
		r = F
		A = h
		B = i
		C = j
		goto b
	}
	Fn2144(m, I)
	a = m.M
	aq = f
	ar = Q
	as = k
	at = F
	goto g
bu:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if d == 0 {
		z = E
		l = V
		c = j
		p = W
		n = D
		u = h
		s = i
		o = X
		r = Y
		A = h
		B = i
		C = j
		goto b
	}
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[18]))
	if fB < fC {
		goto bw
	}
	Fn8601(m, d)
	a = m.M
	aq = V
	ar = W
	as = X
	at = Y
	goto g
bx:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn9637(m, b+104)
	a = m.M
	V = f
	W = bF
	X = k
	Y = F
	goto m
av:
	if base.B2i32(ca&255 != bc)&ci != 0 {
		goto bz
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(am) <= uint32(fe-f) {
		goto bA
	}
	aW = b + 36
	ff = m.G0
	S = ff - 16
	m.G0 = S
	bG = am + f
	if uint32(am) <= uint32(bG) {
		goto bB
	}
	de = 0
	Fn8633(m, de, de)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	dr = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if ds == 0 {
		goto bC
	}
	dt = ds
	U = dr
bD:
	Fn9357(m, U+16)
	a = m.M
	du = U + 56
	fu = *(*int32)(unsafe.Add(a, uint32(du)))
	if fu == -1 {
		goto bE
	}
	Fn9358(m, du)
	a = m.M
bE:
	fv = *(*int32)(unsafe.Add(a, uint32(U)))
	if fv != -1 {
		goto bF
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[18]))
	if fw < fx {
		goto bG
	}
	Fn8601(m, a2)
	a = m.M
k:
	dx = dt + -1
	if dx != 0 {
		dt = dx
		U = U + 72
		goto bD
	}
bC:
	fy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if fy == 0 {
		goto bH
	}
	Fn12725(m, dr)
	a = m.M
bH:
	V = f
	W = bF
	X = k
	Y = F
	goto m
E:
	if fd != 0 {
		Fn12726(m, dd)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	V = a1
	W = a1
	X = bR
	Y = bR
	goto m
F:
	dh = 72
	bM = dd
	di = bK
	bN = bL + bK*dh
	dj = am * dh
bI:
	base.MemoryCopy(m, b+248, bM, int32(72))
	if c != 0 {
		goto bJ
	}
	aY = 1
G:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if dk == -1 {
		goto bK
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bO != dk {
		goto H
	}
	fn = m.G0
	T = fn - 16
	m.G0 = T
	bP = 4
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	fo = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dm = dl << 1
	if uint32(bP) < uint32(dm) {
		goto bL
	}
	bQ = bP
bM:
	Fn8635(m, T+bP, dl, fo, bQ, 8, 16)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if fp != 1 {
		goto bN
	}
	fq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn8633(m, fq, fr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	if am == 0 {
		a1 = f
		bR = k
		goto E
	}
	bK = f
	bL = k
	goto F
bO:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bK = fm
	bL = fl
	goto F
bB:
	bH = 4
	df = *(*int32)(unsafe.Add(a, uint32(aW)))
	fg = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dg = df << 1
	if uint32(bG) < uint32(dg) {
		goto bP
	}
	bI = bG
bQ:
	if uint32(bI) < uint32(bH) {
		goto bR
	}
	bJ = bI
bS:
	Fn8635(m, S+bH, df, fg, bJ, 8, 72)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if fh != 1 {
		goto bT
	}
	fi = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn8633(m, fi, fj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	bI = dg
	goto bQ
bR:
	bJ = bH
	goto bS
bT:
	fk = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = fk
	m.G0 = S + 16
	goto bO
bU:
	a1 = dp
	bR = bL
	goto E
bJ:
	aX = Fn12723(m, c)
	a = m.M
	if aX == 0 {
		goto by
	}
	if c == 0 {
		aY = aX
		goto G
	}
	base.MemoryCopy(m, aX, s, c)
	aY = aX
	goto G
I:
	a0 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dn
	do = b + 176
	base.MemoryCopy(m, do, b+248, a0)
	base.MemoryCopy(m, bN, do, a0)
	dp = di + 1
	dq = dj + -72
	if dq != 0 {
		bM = bM + a0
		di = dp
		bN = bN + a0
		dj = dq
		goto bI
	}
	goto bU
bK:
	ag = Fn12723(m, 48)
	a = m.M
	if ag == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 3
	dn = 1
	goto I
H:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aZ = ft + bO<<4
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	dn = bO + 1
	goto I
bL:
	bQ = dm
	goto bM
bN:
	fs = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = fs
	m.G0 = T + 16
	goto H
bF:
	Fn9645(m, U)
	a = m.M
	goto k
bG:
	dv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dv {
		goto k
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dw
	if dw != 0 {
		goto k
	}
	Fn2144(m, a2)
	a = m.M
	goto k
ax:
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dy {
		v = R
		w = an
		x = ap
		y = ao
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dz
	if dz != 0 {
		v = R
		w = an
		x = ap
		y = ao
		goto a
	}
	Fn2144(m, d)
	a = m.M
	v = R
	w = an
	x = ap
	y = ao
	goto a
bw:
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		z = E
		l = V
		c = j
		p = W
		n = D
		u = h
		s = i
		o = X
		r = Y
		A = h
		B = i
		C = j
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dB
	if dB != 0 {
		z = E
		l = V
		c = j
		p = W
		n = D
		u = h
		s = i
		o = X
		r = Y
		A = h
		B = i
		C = j
		goto b
	}
	Fn2144(m, d)
	a = m.M
	aq = V
	ar = W
	as = X
	at = Y
	goto g
bV:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bW
	goto c
J:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	Fn8633(m, 1, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn8633(m, 4, a4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dH + 1
	if dH < 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bX
	goto c
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = dG + 1
	if 0 <= dG {
		goto bV
	}
	goto J
ab:
	dE = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fG != dE {
		goto bY
	}
	bU = dF
	bV = dE
K:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483643
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483644
	gl = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = gl
	goto c
Z:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a3 != 0 {
		goto bZ
	}
	bS = 4
L:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483646
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gb
	goto c
X:
	*(*int32)(unsafe.Add(a, uint32(g))) = -2147483647
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(fD)
	goto c
V:
	dD = dC ^ -2147483648
	goto W
bZ:
	fF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a4 = a3 << 2
	a5 = Fn12722(m, a4)
	a = m.M
	if a5 == 0 {
		goto bX
	}
	if a4 == 0 {
		bS = a5
		goto L
	}
	base.MemoryCopy(m, a5, fF, a4)
	bS = a5
	goto L
bY:
	if Z == 0 {
		bU = 1
		bV = 0
		goto K
	}
	bT = Fn12722(m, Z)
	a = m.M
	if bT == 0 {
		goto bW
	}
	if Z == 0 {
		goto b0
	}
	base.MemoryCopy(m, bT, dF, Z)
b0:
	bU = bT
	bV = Z
	goto K
R:
	Fn9645(m, aa)
	a = m.M
	goto h
S:
	dN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dN {
		goto h
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dO
	if dO != 0 {
		goto h
	}
	Fn2144(m, a6)
	a = m.M
	goto h
U:
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dR
	if dR != 0 {
		au = v
		av = w
		aw = x
		ax = y
		goto f
	}
	Fn2144(m, q)
	a = m.M
	au = v
	av = w
	aw = x
	ax = y
	goto f
}
func Fn10616(m *base.Module, l0 int32) int32 {
	a := m.M
	var bj, bk, b, L, bl, bm, bn, bo, s, N, ae, bp, af, ag, ah, ai int32
	var aj, ak, bq, O, P, al, am, an, br, Q, ao, ap, t, u, v, aq int32
	var w, ar, bs, l, as, bt, bu, at, bv, bw, au, bx, by, bz, bA, bB int32
	var bC, bD, x, av, aw, bE, ax, y, ay, bF, bG, az, aA, aB, aC, R int32
	var bH, bI, aD, bJ, bK, bL, p, bM, bN, bO, bP, z, bQ, n, aE, k int32
	var aF, bR, c, aG, A, bS, bT, bU, bV, B, bW, C, bX, bY, bZ, D int32
	var b0, b1, b2, S, aH, e, aI, aJ, T, E, b3, b4, U, aK, f, aL int32
	var aM, V, b5, b6, F, G, aN, aO, aP, aQ, aR, b7, b8, b9, ca, W int32
	var cb, g, aS, cc, aT, d, X, q, aU, aV, cd, ce, cf, cg, H, ch int32
	var ci, cj, Y, aW, h, aX, aY, aZ, Z, I, ck, cl, aa, a0, i, a1 int32
	var a2, a3, ab, a4, a5, a6, cm, r, a7, a8, j, a9, ba, bb, bc, bd int32
	var ac, cn, co, cp, cq, ad, J, cr, cs, be, K, bf, bg, ct, o, cu int32
	var cv, bh, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, bi, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, c9 int64
	_, _, _, _, _, _ = bp, b0, b3, ch, ck, cw
	bj = 0
	bk = m.G0
	b = bk - 208
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	if L <= -1 {
		goto u
	}
	bl = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = L + 1
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if bm == bl {
		goto v
	}
	bn = 0
	bo = m.G0
	s = bo - 16
	m.G0 = s
	N = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if N == 1 {
		goto w
	}
	ae = N
x:
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(ae)
	if N != 1 {
		goto c
	}
	bp = 0
	af = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	ag = 1
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(s)+15)) = uint8(af)
	if af == ag {
		goto y
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[22]))
	if ai == ah {
		goto z
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[23]))
	bq = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, _consts[24])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[22])) = aj
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(aj)
	O = ah
A:
	P = *(*int32)(unsafe.Add(a, uint32(ak+O)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = am
	if am != 0 {
		goto j
	}
	Fn2144(m, P)
	a = m.M
j:
	an = O + 4
	if ai<<2 != an {
		O = an
		goto A
	}
	if bq == 0 {
		goto c
	}
	Fn12725(m, ak)
	a = m.M
c:
	m.G0 = s + 16
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if Q != 0 {
		goto B
	}
	ao = -1
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = ao
	if Q != 0 {
		goto D
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap + 1
E:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+237)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bs != 0 {
		goto F
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	bt = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if uint32(bt) <= uint32(l) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = l + 1
	bu = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if aq == 0 {
		goto H
	}
	if uint32(v) <= uint32(l) {
		goto I
	}
H:
	at = bu + l<<4
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bv == 2 {
		goto J
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if bw != 0 {
		goto K
	}
	au = 0
L:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+213)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+212)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+215)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+211)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+210)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+214)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if x == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = av + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(bx)
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(b)+103)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(b)+102)) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(b)+101)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+124)) = uint16(aw)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if bE != 0 {
		goto M
	}
	ax = aw
N:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	y = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if y == 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	*(*uint8)(unsafe.Add(a, uint32(b)+126)) = uint8(bF)
	cy = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	Fn10249(m, b+160, bG+8, at, b+88)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if az == -1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	aA = l0 + 209
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aA
	aB = l0 + 208
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0 + 176
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 207
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if -1 < R {
		goto P
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bI, 16907809)
	a = m.M
	p = bH
d:
	if p == 0 {
		goto Q
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	Fn10243(m, b+56, p, 0, b+160, b+128, bM, bN)
	a = m.M
R:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+126)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+217)) = uint8(b6)
	cS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = cS
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aN {
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	if aO != 0 {
		goto e
	}
	Fn2144(m, G)
	a = m.M
e:
	if F == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aP {
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ
	if aQ != 0 {
		goto f
	}
	Fn2144(m, F)
	a = m.M
f:
	if az == -1 {
		goto S
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cW
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	j = aR
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a9 {
		ac = j
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ba
	if ba != 0 {
		ac = j
		goto m
	}
	bd = j
T:
	Fn2144(m, l0)
	a = m.M
	ac = bd
m:
	if ac != 0 {
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bh = cn
U:
	cw = 0
	cx = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = cx + -1
	m.G0 = b + 208
	return bh
n:
	bh = 0
	goto U
V:
	cu = *(*int32)(unsafe.Add(a, uint32(J+4)))
	cv = *(*int32)(unsafe.Add(a, uint32(J+12)))
	Fn8567(m, ad, cu, cv)
	a = m.M
	goto n
W:
	ct = m.G0
	o = ct - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(o))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(o)
	Fn8594(m, 16780778, o+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if ad != 0 {
		goto V
	}
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[2]))
	be = cs + 88
	K = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = J
	if K == cr {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto h
	}
	Fn2144(m, K)
	a = m.M
h:
	goto n
g:
	co = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if co != 1 {
		goto W
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ad = cq
	J = cp
	goto o
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
	if bc != 0 {
		goto g
	}
	bd = 1
	goto T
X:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8571(m, 1, 9)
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
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn8571(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto p
	}
	Fn2144(m, n)
	a = m.M
p:
	if X == 0 {
		goto ad
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cd
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
q:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	j = aT
	goto b
Q:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8571(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn8571(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aS + 1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d = cc
	X = C
	q = aS
	goto i
al:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	cb = m.G0
	g = cb - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 207
	bi = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bi)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bi)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ca = m.G0
	W = ca - 16
	m.G0 = W
	if L != -1 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, W+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ae = bn
	goto x
z:
	br = 0
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(br)
	goto c
y:
	Fn10203(m, s+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ao = Q
	goto C
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	goto q
J:
	Fn10563(m, b+160, at)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b7 != 1 {
		goto ao
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
O:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	goto R
I:
	E = Fn12723(m, 9)
	a = m.M
	if E == 0 {
		goto ag
	}
	b3 = 0
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(b4)
	cP = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(E))) = cP
	U = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aK + 1
	if aK <= -1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
	Fn10560(m, b+88, b+160)
	a = m.M
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto af
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(f))) = cR
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = 9
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 9
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4294967296
	aL = 0
	aM = Fn3050(m, 19579904, 17, 1, aL, aL)
	a = m.M
	if aM == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	V = 1
	Fn10243(m, b+16, aM, 0, b+160, b+88, u&V, t&V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	goto a
G:
	if ar == 0 {
		goto ap
	}
	if uint32(l) < uint32(w) {
		goto aq
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	j = 0
	goto b
F:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aE + 1
ar:
	k = b + 160
	aF = 0
	bR = m.G0
	c = bR - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	aG = Fn597(m, n, c+8)
	a = m.M
	if aG < aF {
		goto as
	}
	if aG != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
s:
	m.G0 = c + 96
	C = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	switch bX {
	case 0:
		goto ak
	default:
	case 2:
		d = C
		X = C
		q = bj
		goto i
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cL
	bY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	d = C
	X = 1
	q = bZ
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 88
	bO = Fn8815(m, b+160, 19766309, 16)
	a = m.M
	if bO != 0 {
		goto am
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	cz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cz
	z = Fn12723(m, 12)
	a = m.M
	if z == 0 {
		goto al
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bQ
	cA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(z))) = cA
	ad = z
	J = 19765380
	goto o
K:
	au = l0 + 196
	goto L
M:
	ax = l0 + 204
	goto N
P:
	if aC != 0 {
		aD = 0
		bJ = Fn3050(m, aC, R, 1, aD, aD)
		a = m.M
		p = bJ
		goto d
	}
	if R == 0 {
		p = 20275416
		goto d
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bL, 16907861)
	a = m.M
	p = bK
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	B = c + 56
	cB = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = cI
	bW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = bW
	goto s
au:
	Fn8566(m, c+56)
	a = m.M
	goto t
av:
	Fn8565(m, c+56, A)
	a = m.M
	goto t
at:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto s
as:
	A = Fn4125(m)
	a = m.M
	if A == 0 {
		goto au
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bT = *(*int32)(unsafe.Add(a, _consts[31]))
	if bT == 2 {
		goto aw
	}
	Fn8564(m, c+95)
	a = m.M
aw:
	bU = *(*int32)(unsafe.Add(a, _consts[32]))
	if bS != bU {
		goto av
	}
	Fn8570(m, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	D = Fn12723(m, 9)
	a = m.M
	if D == 0 {
		goto aj
	}
	b0 = 0
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(b1)
	cM = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(D))) = cM
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
	if aH <= -1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = S
	Fn10560(m, b+88, b+160)
	a = m.M
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto ai
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(e))) = cO
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = b2
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 9
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 40802189337
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4294967296
	aI = 0
	aJ = Fn3050(m, 19579904, 17, 1, aI, aI)
	a = m.M
	if aJ == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	T = 1
	Fn10243(m, b+16, aJ, 0, b+160, b+88, u&T, t&T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	goto a
ao:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	goto q
an:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if d == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	if aq == 0 {
		goto ay
	}
	if uint32(v) <= uint32(q) {
		goto az
	}
ay:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ce == 2 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(q)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	Fn10617(m, b+160, l0+24, b+48, b+88)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cf == 0 {
		goto aB
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c7
	r = 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		j = r
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		j = r
		goto b
	}
	Fn2144(m, d)
	a = m.M
	j = r
	goto b
aB:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	r = 0
	goto aC
aA:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	j = a6
	goto b
az:
	I = Fn12723(m, 9)
	a = m.M
	if I == 0 {
		goto Z
	}
	ck = 0
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(cl)
	c9 = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(I))) = c9
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a0 + 1
aD:
	i = Fn12723(m, 72)
	a = m.M
	if i == 0 {
		goto Y
	}
	a1 = -1
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = a1
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = v
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = 9
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 9
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4294967296
	a2 = 0
	a3 = Fn3050(m, 19579904, 17, 1, a2, a2)
	a = m.M
	if a3 == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	ab = 1
	Fn10243(m, b+16, a3, 0, b+160, b+88, u&ab, t&ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
ax:
	if ar == 0 {
		goto aE
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+232)))
	if uint32(cg) < uint32(w) {
		goto aF
	}
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	j = 0
	goto b
aF:
	H = Fn12723(m, 9)
	a = m.M
	if H == 0 {
		goto ac
	}
	ch = 0
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(ci)
	c8 = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(H))) = c8
	cj = *(*int32)(unsafe.Add(a, uint32(l0+232)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
aG:
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto ab
	}
	aX = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = cj
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = w
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = 9
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 40802189337
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4294967296
	aY = 0
	aZ = Fn3050(m, 19579904, 17, 1, aY, aY)
	a = m.M
	if aZ == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	Z = 1
	Fn10243(m, b+16, aZ, 0, b+160, b+88, u&Z, t&Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	goto a
}
func Fn10698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dn, b, do, dp, aO, dq, dr, e, L, al, aP, ds, dt, d, N, O int32
	var aQ, aR, aS, aT, P, du, dv, dw, dx, dy, c, aU, dz, dA, am, dB int32
	var aV, aW, aX, aY, aZ, a0, dC, a1, a2, dD, a3, u, a4, Q, dE, dF int32
	var y, dG, dH, a5, a6, dI, a7, z, dJ, n, f, a8, a9, R, dK, S int32
	var an, T, v, dL, ba, bb, U, bc, bd, be, V, W, X, dM, dN, Y int32
	var Z, bf, aa, dO, dP, dQ, A, dR, dS, bg, bh, dT, bi, B, dU, o int32
	var g, bj, bk, ao, dV, bl, bm, bn, bo, dW, dX, bp, bq, br, bs, ab int32
	var dY, dZ, ac, d0, ad, d1, d2, d3, d4, d5, C, d6, d7, bt, bu, d8 int32
	var bv, D, d9, p, h, bw, bx, ea, by, s, i, bz, eb, ap, aq, ar int32
	var as, bA, bB, bC, at, au, av, aw, bD, bE, ax, w, t, j, bF, ec int32
	var ay, az, aA, aB, bG, bH, bI, aC, aD, aE, aF, bJ, bK, aG, x, ed int32
	var ae, ee, ef, eg, eh, ei, E, ej, ek, bL, bM, el, bN, F, em, q int32
	var k, bO, bP, en, af, eo, ep, eq, er, es, G, et, eu, bQ, bR, ev int32
	var bS, H, ew, r, l, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4 int32
	var ex, ey, ez, eA, eB, eC, b5, b6, b7, b8, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, eM, eN, eO, eP, eQ, b9, ca, cb, ag, cc, ah, aH, I int64
	var cd, aI, ce, cf, cg, ch, ci, cj, ck, cl, ai, cm, eR, aJ, aK, J int64
	var cn, aL, co, cp, cq, cr, cs, ct, aM, eS, aj, cu, cv, K, aN, ak int64
	var cw, cx, cy, cz, cA, cB, eT, eU, cC, cD, eV, eW, cE, cF, cG, cH int64
	var eX, eY, eZ, e0, e1, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, e2, e3 int64
	var e4, e5, e6, cR, cS, cT, cU, cV, cW, cX, cY, cZ, e7, e8, e9, fa int64
	var fb, c0, c1, c2, c3, c4, c5, c6, c7, c8, fc, fd, fe, ff, fg, c9 int64
	var da, db, dc, dd, de, df, dg, dh, fh, fi, fj, fk, fl, di, dj, dk int64
	var dl, dm int64
	dn = m.G0
	b = dn - 240
	m.G0 = b
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	Fn10149(m, b+64, l2, l3, do)
	a = m.M
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if dp != 2 {
		goto A
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	dq = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[72])))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[73]))))
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto B
	}
	if l3 == 0 {
		al = 1
		goto t
	}
	L = Fn12723(m, l3)
	a = m.M
	if L == 0 {
		goto C
	}
	if l3 == 0 {
		al = L
		goto t
	}
	base.MemoryCopy(m, L, l2, l3)
	al = L
t:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = dr
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dq
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -2147483566
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1
	ex = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ey
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP
	ez = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eA
a:
	m.G0 = b + 240
	return
u:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if aU == 255 {
		goto o
	}
	Fn8854(m, b+152, b+224)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dz == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eH = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eO
	dA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dA
b:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	if bW != 0 {
		goto v
	}
	Fn2144(m, c)
	a = m.M
v:
	switch O {
	case 0:
		goto a
	case 1:
		goto E
	default:
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto a
	}
w:
	Fn2144(m, d)
	a = m.M
	goto a
f:
	c = d
	goto u
C:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eC
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((ds+-1)&255) {
		goto F
	}
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(dt)
F:
	d = *(*int32)(unsafe.Add(a, uint32(b)+224))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	if 1 < uint32(N) {
		goto G
	}
	O = 0
H:
	switch O {
	default:
	case 1:
		goto I
	case 2:
		goto J
	}
	if 2 <= uint32(N) {
		goto f
	}
	aT = 1
	if N&aT != 0 {
		goto K
	}
	P = -1
L:
	du = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn9722(m, b+112, d*P, du*P, dv*P)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dw != 0 {
		goto M
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = dx
	goto u
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = aS + 1
	goto f
J:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aR {
		goto f
	}
	aS = aR
	goto x
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ < 1073741824 {
		aS = aQ
		goto x
	}
	goto f
G:
	O = N + -1
	goto H
K:
	P = aT
	goto L
M:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = b8
	eD = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = b7
	eE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = b6
	eF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = b5
	eG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eG
	dy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dy
	goto a
y:
	Fn2144(m, d)
	a = m.M
	goto a
N:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto a
	}
	goto y
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 == 0 {
		goto y
	}
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	en = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if en != 0 {
		goto Q
	}
	af = -1
R:
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	ep = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn9722(m, b+112, af*eo, af*ep, eq*af)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if er != 1 {
		goto S
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dh
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dh
	fh = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = dg
	fi = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = df
	fj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = de
	fk = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fk
	es = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = es
	G = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if G == 0 {
		goto g
	}
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[18]))
	if et < eu {
		goto T
	}
	Fn8601(m, G)
	a = m.M
U:
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if ed != 0 {
		goto W
	}
	ae = -1
X:
	ee = *(*int32)(unsafe.Add(a, uint32(i)))
	ef = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn9722(m, b+112, ae*ee, ae*ef, eg*ae)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eh != 1 {
		goto Y
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = c8
	fc = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = c7
	fd = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = c6
	fe = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = c5
	ff = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ff
	ei = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ei
	E = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if E == 0 {
		goto h
	}
	ej = 0
	ek = *(*int32)(unsafe.Add(a, _consts[18]))
	if ej < ek {
		goto Z
	}
	Fn8601(m, E)
	a = m.M
aa:
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	switch O {
	case 0:
		goto a
	case 1:
		goto O
	default:
		goto N
	}
D:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eQ
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if am == 2 {
		goto z
	}
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	ca = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if dB != 0 {
		goto ab
	}
	cb = ca*-86400 - b9
	ag = cb
	cc = cb >> 63
	aV = -1
ac:
	ah = 0
	aW = b + 32
	aH = 1000000
	I = 32
	cd = int64(uint64(ag) >> (uint(I) % 64))
	aI = 4294967295
	ce = ag & aI
	cf = aH * ce
	cg = int64(uint64(cf)>>(uint(I)%64)) + aH*cd
	ch = cg&aI + ah*ce
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = ah*ag + cc*aH + ah*cd + int64(uint64(cg)>>(uint(I)%64)) + int64(uint64(ch)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(aW))) = ch<<(uint(I)%64) | cf&aI
	aX = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = base.I64_extend_i32_u(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = base.I64_extend_i32_u(aZ)
	if am&aX != 0 {
		goto ad
	}
	ck = cj*-86400 - ci
	cl = ck >> 63
	ai = ck
	a0 = -1
ae:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	a1 = b + 16
	aJ = 1000000
	aK = 0
	J = 32
	cn = int64(uint64(ai) >> (uint(J) % 64))
	aL = 4294967295
	co = ai & aL
	cp = aJ * co
	cq = int64(uint64(cp)>>(uint(J)%64)) + aJ*cn
	cr = cq&aL + aK*co
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = aK*ai + cl*aJ + aK*cn + int64(uint64(cq)>>(uint(J)%64)) + int64(uint64(cr)>>(uint(J)%64))
	*(*int64)(unsafe.Add(a, uint32(a1))) = cr<<(uint(J)%64) | cp&aL
	cs = *(*int64)(unsafe.Add(a, uint32(b)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ct = base.I64_extend_i32_s(a2 * a0)
	aM = cs + ct
	eS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aj = eS + ct>>63 + base.I64_extend_i32_u(base.B2i32(uint64(aM) < uint64(cs)))
	if aM|aj == 0 {
		goto af
	}
	cu = base.I64_extend_i32_s(dC * aV)
	cv = cm + cu
	K = 63
	aN = eR + cu>>(uint(K)%64) + base.I64_extend_i32_u(base.B2i32(uint64(cv) < uint64(cm)))
	dD = m.G0
	a3 = 32
	u = dD - a3
	m.G0 = u
	ak = aN >> (uint(K) % 64)
	cw = ak ^ cv
	cx = int64(uint64(aN) >> (uint(K) % 64))
	cy = cw + cx
	cz = aj >> (uint(K) % 64)
	cA = cz ^ aM
	cB = cA + int64(uint64(aj)>>(uint(K)%64))
	Fn12738(m, u, cy, ak^aN+base.I64_extend_i32_u(base.B2i32(uint64(cy) < uint64(cw))), cB, cz^aj+base.I64_extend_i32_u(base.B2i32(uint64(cB) < uint64(cA))), u+16)
	a = m.M
	eT = *(*int64)(unsafe.Add(a, uint32(u)+24))
	eU = *(*int64)(unsafe.Add(a, uint32(u)+16))
	cC = eU ^ ak
	cD = cC + cx
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT ^ ak + base.I64_extend_i32_u(base.B2i32(uint64(cD) < uint64(cC)))
	m.G0 = u + a3
	eV = *(*int64)(unsafe.Add(a, uint32(b)))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if eV|eW == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	a4 = 1
	if am&a4 != 0 {
		goto ag
	}
	Q = -1
ah:
	Fn9722(m, b+112, Q*aZ, Q*aY, a2*Q)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dE != 1 {
		goto ai
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cH
	eX = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cG
	eY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eY
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cF
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cE
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e0
	dF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dF
	y = *(*int32)(unsafe.Add(a, uint32(b+192)))
	if y == 0 {
		goto i
	}
	dG = 0
	dH = *(*int32)(unsafe.Add(a, _consts[18]))
	if dG < dH {
		goto aj
	}
	Fn8601(m, y)
	a = m.M
ak:
	goto b
c:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if ao == 2 {
		goto j
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if dV != 0 {
		goto al
	}
	if ao&1 != 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bl == bm {
		goto am
	}
	ab = base.B2i32(uint32(bl) < uint32(bm))
p:
	if ab == 0 {
		goto k
	}
j:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if ea == 2 {
		goto an
	}
	by = 48
	s = b + by
	i = l1 + by
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	if eb != 0 {
		goto ao
	}
	if bz&1 != 0 {
		ax = 255
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if ap == aq {
		goto ap
	}
	w = base.B2i32(uint32(aq) < uint32(ap)) - base.B2i32(uint32(ap) < uint32(aq))
d:
	if base.I32_extend8_s(w) < 0 {
		goto V
	}
an:
	if aU == 2 {
		goto o
	}
	t = b + 48
	j = l1 + 64
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if ec != 0 {
		goto aq
	}
	if bF&1 != 0 {
		aG = 255
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if ay == az {
		goto ar
	}
	x = base.B2i32(uint32(az) < uint32(ay)) - base.B2i32(uint32(ay) < uint32(az))
e:
	if base.I32_extend8_s(x) < 1 {
		goto P
	}
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bf = 1
	if R&bf != 0 {
		goto as
	}
	aa = -1
at:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn9722(m, b+112, aa*Z, aa*dO, Y*aa)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dP != 1 {
		goto au
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cQ
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cP
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cO
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cN
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e5
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dQ
	A = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if A == 0 {
		goto m
	}
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[18]))
	if dR < dS {
		goto av
	}
	Fn8601(m, A)
	a = m.M
aw:
	goto b
ax:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(dN) <= uint32(U) {
		goto c
	}
	Y = U
	Z = v
	goto l
af:
	Fn8594(m, 19631972, 115, 19581184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if R == 2 {
		goto c
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if dK != 0 {
		goto ay
	}
	if R&1 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an == T {
		goto az
	}
	V = S
	W = an
	X = base.B2i32(uint32(an) <= uint32(T))
s:
	if X == 0 {
		Y = V
		Z = W
		goto l
	}
	goto c
ab:
	ag = ca*86400 + b9
	cc = 0
	aV = 1
	goto ac
ad:
	cl = ah
	ai = cj*86400 + ci
	a0 = aX
	goto ae
ag:
	Q = a4
	goto ah
ai:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10443(m, b+124, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = -2147483645
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483625
	z = b + 112
	dJ = m.G0
	n = dJ - 48
	m.G0 = n
	f = Fn12722(m, 72)
	a = m.M
	if f == a7 {
		goto aA
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	a9 = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	e1 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = e1
	cI = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cM
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = cM
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cL
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cK
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cJ
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = n + 48
	goto b
i:
	goto ak
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto i
	}
	Fn2144(m, y)
	a = m.M
	goto i
aA:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(S) <= uint32(dM) {
		goto c
	}
	Y = S
	Z = T
	goto l
aD:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bc == v {
		goto aE
	}
	V = U
	W = v
	X = base.B2i32(uint32(bc) <= uint32(v))
	goto s
az:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ba == bb {
		goto aC
	}
	V = S
	W = T
	X = base.B2i32(uint32(ba) <= uint32(bb))
	goto s
ay:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if R&1 != 0 {
		goto aD
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Y = dL
	Z = v
	goto l
aE:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bd == be {
		goto ax
	}
	V = U
	W = v
	X = base.B2i32(uint32(bd) <= uint32(be))
	goto s
as:
	aa = bf
	goto at
au:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10443(m, b+76, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483626
	B = b + 64
	dU = m.G0
	o = dU - 48
	m.G0 = o
	g = Fn12722(m, 72)
	a = m.M
	if g == bi {
		goto aF
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	bk = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	e6 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = e6
	cR = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = cV
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = cV
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = cU
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cT
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = o + 48
	goto b
m:
	goto aw
av:
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bh
	if bh != 0 {
		goto m
	}
	Fn2144(m, A)
	a = m.M
	goto m
aF:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ac = l1 + 32
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+12)))
	if d0 != 0 {
		goto aH
	}
	ad = -1
aI:
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	Fn9722(m, b+112, ad*d1, ad*d2, d3*ad)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d4 != 1 {
		goto aJ
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = cZ
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = cY
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = cX
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = cW
	fa = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fa
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d5
	C = *(*int32)(unsafe.Add(a, uint32(b+108)))
	if C == 0 {
		goto n
	}
	d6 = 0
	d7 = *(*int32)(unsafe.Add(a, _consts[18]))
	if d6 < d7 {
		goto aK
	}
	Fn8601(m, C)
	a = m.M
aL:
	goto b
aM:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(dY) < uint32(dZ) {
		goto j
	}
	goto k
al:
	if ao&1 == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bp == bq {
		goto aN
	}
	ab = base.B2i32(uint32(bp) < uint32(bq))
	goto p
am:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bn != bo {
		ab = base.B2i32(uint32(bn) < uint32(bo))
		goto p
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(dW) < uint32(dX) {
		goto j
	}
	goto k
aN:
	br = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if br == bs {
		goto aM
	}
	ab = base.B2i32(uint32(br) < uint32(bs))
	goto p
aH:
	ad = 1
	goto aI
aJ:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10443(m, b+76, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483627
	D = b + 64
	d9 = m.G0
	p = d9 - 48
	m.G0 = p
	h = Fn12722(m, 72)
	a = m.M
	if h == bv {
		goto aO
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	bx = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	fb = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fb
	c0 = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = c4
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = c4
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = c3
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = c2
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = c1
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = p + 48
	goto b
n:
	goto aL
aK:
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto n
	}
	Fn2144(m, C)
	a = m.M
	goto n
aO:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	w = ax
	goto d
ao:
	bC = 1
	if bz&bC == 0 {
		ax = bC
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if at == au {
		goto aQ
	}
	w = base.B2i32(uint32(au) < uint32(at)) - base.B2i32(uint32(at) < uint32(au))
	goto d
ap:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ar != as {
		w = base.B2i32(uint32(as) < uint32(ar)) - base.B2i32(uint32(ar) < uint32(as))
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ax = base.B2i32(uint32(bB) < uint32(bA)) - base.B2i32(uint32(bA) < uint32(bB))
	goto q
aQ:
	av = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if av != aw {
		w = base.B2i32(uint32(aw) < uint32(av)) - base.B2i32(uint32(av) < uint32(aw))
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	w = base.B2i32(uint32(bE) < uint32(bD)) - base.B2i32(uint32(bD) < uint32(bE))
	goto d
r:
	x = aG
	goto e
aq:
	bI = 1
	if bF&bI == 0 {
		aG = bI
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if aC == aD {
		goto aR
	}
	x = base.B2i32(uint32(aD) < uint32(aC)) - base.B2i32(uint32(aC) < uint32(aD))
	goto e
ar:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aA != aB {
		x = base.B2i32(uint32(aB) < uint32(aA)) - base.B2i32(uint32(aA) < uint32(aB))
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aG = base.B2i32(uint32(bH) < uint32(bG)) - base.B2i32(uint32(bG) < uint32(bH))
	goto r
aR:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aE != aF {
		x = base.B2i32(uint32(aF) < uint32(aE)) - base.B2i32(uint32(aE) < uint32(aF))
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	x = base.B2i32(uint32(bK) < uint32(bJ)) - base.B2i32(uint32(bJ) < uint32(bK))
	goto e
W:
	ae = 1
	goto X
Y:
	el = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10443(m, b+76, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483628
	F = b + 64
	em = m.G0
	q = em - 48
	m.G0 = q
	k = Fn12722(m, 72)
	a = m.M
	if k == bN {
		goto aS
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bO + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	bP = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	fg = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fg
	c9 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = dd
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = dd
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = dc
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = db
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = da
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = q + 48
	goto b
h:
	goto aa
Z:
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto h
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM != 0 {
		goto h
	}
	Fn2144(m, E)
	a = m.M
	goto h
aS:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	af = 1
	goto R
S:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10443(m, b+76, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483645
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483629
	H = b + 64
	ew = m.G0
	r = ew - 48
	m.G0 = r
	l = Fn12722(m, 72)
	a = m.M
	if l == bS {
		goto aU
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	bU = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bU
	fl = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = fl
	di = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = dm
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = dm
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = dl
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = dk
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = dj
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = r + 48
	goto b
g:
	goto U
T:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto g
	}
	Fn2144(m, G)
	a = m.M
	goto g
aU:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn10875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bn, b, e, H, I, bo, bp, J, K, L, bq, N, O, br, bs, n int32
	var P, Q, R, v, S, T, w, bt, bu, bv, t, bw, bx, u, x, by int32
	var q, r, y, U, V, W, bz, bA, bB, X, Y, bC, bD, bE, bF, g int32
	var Z, aa, bG, bH, h, ab, z, ac, ad, ae, bI, bJ, bK, af, ag, bL int32
	var bM, bN, bO, i, ah, ai, bP, bQ, j, aj, A, ak, al, am, bR, bS int32
	var bT, an, ao, bU, bV, bW, bX, k, ap, aq, bY, bZ, l, ar, B, as int32
	var at, au, b0, b1, b2, av, aw, b3, b4, ax, ay, b5, d, b6, b7, az int32
	var s, b8, o, f, aA, aB, aC, b9, ca, cb, cc, C, aD, aE, aF, cd int32
	var ce, cf, cg, ch, p, aG, aH, aI, ci, cj, aJ, ck int32
	var cl, aK, aL, aM, aN, aO, cm, aP, cn, co, cp, cq, cr, cs, ct, aQ int64
	var cu, cv, c, aR, D, aS, aT, aU, cw, cx, cy, cz, aV, cA, cB, aW int64
	var aX, E, aY, aZ, a0, cC, cD, cE, cF, a1, cG, cH, a2, a3, F, a4 int64
	var a5, a6, cI, cJ, cK, cL, a7, cM, cN, a8, a9, G, ba, bb, bc, cO int64
	var cP, cQ, cR, bd, cS, cT, be, bf, bg, bh, bi, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, bj, bk, bl, bm, c6, c7, c8, c9 int64
	_ = bo
	bn = m.G0
	b = bn - 224
	m.G0 = b
	if l2 != 1 {
		goto o
	}
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	I = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	cl = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cl
	bo = 0
	aK = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aN
	aO = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = I
	R = e
r:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	v = b + 16 | 4
	S = l3
	T = 0
s:
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	co = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cp
	w = b + 37
	cq = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = cr
	bt = *(*int32)(unsafe.Add(a, uint32(w)+15))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bt
a:
	m.G0 = b + 224
	return
m:
	ct = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ct
	aQ = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	u = base.I32_wrap_i64(aQ)
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x == -1 {
		goto c
	}
	if u == 2 {
		goto t
	}
	cu = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = cv
u:
	c = *(*int64)(unsafe.Add(a, uint32(b)+172))
	q = *(*int32)(unsafe.Add(a, uint32(b)+168))
	r = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if x == 2 {
		goto d
	}
	aR = int64(uint64(c) >> 48)
	if x&r != 0 {
		goto v
	}
	y = 255
	U = 3600
	V = 60
	W = base.I32_wrap_i64(int64(uint64(c)>>32))&y*U + base.I32_wrap_i64(aR)&y + base.I32_wrap_i64(int64(uint64(c)>>40))&y*V
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	X = bz*V + bA*U + bB
	if W == X {
		goto w
	}
	Y = base.B2i32(uint32(W) <= uint32(X))
x:
	if Y == 0 {
		goto e
	}
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ab == 2 {
		goto f
	}
	aX = int64(uint64(c) >> 48)
	if r&ab&1 != 0 {
		goto y
	}
	z = 255
	ac = 3600
	ad = 60
	ae = base.I32_wrap_i64(int64(uint64(c)>>32))&z*ac + base.I32_wrap_i64(aX)&z + base.I32_wrap_i64(int64(uint64(c)>>40))&z*ad
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	af = bI*ad + bJ*ac + bK
	if ae == af {
		goto z
	}
	ag = base.B2i32(uint32(ae) < uint32(af))
A:
	if ag == 0 {
		goto g
	}
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aj == 2 {
		goto h
	}
	a3 = int64(uint64(c) >> 48)
	if r&aj&1 != 0 {
		goto B
	}
	A = 255
	ak = 3600
	al = 60
	am = base.I32_wrap_i64(int64(uint64(c)>>32))&A*ak + base.I32_wrap_i64(a3)&A + base.I32_wrap_i64(int64(uint64(c)>>40))&A*al
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	an = bR*al + bS*ak + bT
	if am == an {
		goto C
	}
	ao = base.B2i32(uint32(an) <= uint32(am))
D:
	if ao == 0 {
		goto i
	}
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ar == 2 {
		goto j
	}
	a9 = int64(uint64(c) >> 48)
	if r&ar&1 != 0 {
		goto E
	}
	B = 255
	as = 3600
	at = 60
	au = base.I32_wrap_i64(int64(uint64(c)>>32))&B*as + base.I32_wrap_i64(a9)&B + base.I32_wrap_i64(int64(uint64(c)>>40))&B*at
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+61)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+62)))
	av = b0*at + b1*as + b2
	if au == av {
		goto F
	}
	aw = base.B2i32(uint32(av) < uint32(au))
G:
	if aw == 0 {
		goto k
	}
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if aC == -1 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	Fn10435(m, b+160, aC, b9, r, q, l3)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ca == -1 {
		goto c
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cY
b:
	if u != 2 {
		goto a
	}
H:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aE
	if aE != 0 {
		goto a
	}
	Fn2144(m, C)
	a = m.M
	goto a
I:
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(bx)
	goto m
J:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	cs = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	t = b + 16 | 4
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if bw == 2 {
		goto I
	}
	goto m
o:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+73)))
	Fn9641(m, b+160, l3)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+168))
	K = *(*int32)(unsafe.Add(a, uint32(b)+164))
	L = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if L != -1 {
		bq = *(*int32)(unsafe.Add(a, uint32(b)+196))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
		cm = *(*int64)(unsafe.Add(a, uint32(b)+188))
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = cm
		aP = *(*int64)(unsafe.Add(a, uint32(b)+180))
		*(*int64)(unsafe.Add(a, uint32(b)+36)) = aP
		cn = *(*int64)(unsafe.Add(a, uint32(b)+172))
		*(*int64)(unsafe.Add(a, uint32(b)+28)) = cn
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
		v = b + 16 | 4
		S = base.I32_wrap_i64(aP)
		T = L
		goto s
	}
	Fn10167(m, b+160, K, J, 0, bp)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if N != 2 {
		goto K
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	br = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[79])))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[80]))))
	n = Fn12723(m, 72)
	a = m.M
	if n == 0 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = P + 1
L:
	Q = -1
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bs
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = br
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	R = n
	goto r
c:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u == 2 {
		aJ = aF
		goto n
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn10436(m, b+160, u, aF)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ch != 1 {
		goto M
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c5
N:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bm
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = bl
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bk
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = bj
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c9
	ck = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ck
	goto a
O:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c0
	cb = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto H
t:
	Fn8853(m, b+160, b|4)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if by != 0 {
		goto O
	}
	goto u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 88
	bE = Fn8850(m, l1, b+160)
	a = m.M
	if bE != 0 {
		goto P
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
	cA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cA
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto Q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	aa = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	cB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = cB
	bG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bG
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
w:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(base.I32_wrap_i64(c)) <= uint32(bD) {
		goto d
	}
	goto e
S:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(base.I32_wrap_i64(c)) <= uint32(bC) {
		goto d
	}
	goto e
v:
	D = 255
	aS = 3600
	aT = 60
	aU = aR&D - base.I64_extend_i32_s(q) + int64(uint64(c)>>32)&D*aS + int64(uint64(c)>>40)&D*aT
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	cx = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	aV = cw*aS - cx + cy*aT + cz
	if aU == aV {
		goto S
	}
	Y = base.B2i32(aU <= aV)
	goto x
Q:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bH = m.G0
	h = bH - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(h))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 223
	aW = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aW)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aW)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 88
	bN = Fn8850(m, l1+16, b+160)
	a = m.M
	if bN != 0 {
		goto T
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO
	cG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cG
	i = Fn12723(m, 72)
	a = m.M
	if i == 0 {
		goto U
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	ai = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	cH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = cH
	bP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = bP
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
z:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(base.I32_wrap_i64(c)) < uint32(bM) {
		goto f
	}
	goto g
W:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(base.I32_wrap_i64(c)) < uint32(bL) {
		goto f
	}
	goto g
y:
	E = 255
	aY = 3600
	aZ = 60
	a0 = aX&E - base.I64_extend_i32_s(q) + int64(uint64(c)>>32)&E*aY + int64(uint64(c)>>40)&E*aZ
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	cD = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	a1 = cC*aY - cD + cE*aZ + cF
	if a0 == a1 {
		goto W
	}
	ag = base.B2i32(a0 < a1)
	goto A
U:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bQ = m.G0
	j = bQ - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(j))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 223
	a2 = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(a2)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(a2)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 88
	bW = Fn8850(m, l1+32, b+160)
	a = m.M
	if bW != 0 {
		goto X
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	cM = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cM
	k = Fn12723(m, 72)
	a = m.M
	if k == 0 {
		goto Y
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ap {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ap + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -2147483628
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l3
	aq = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	cN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = cN
	bY = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = bY
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
C:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(bV) <= uint32(base.I32_wrap_i64(c)) {
		goto h
	}
	goto i
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(bU) <= uint32(base.I32_wrap_i64(c)) {
		goto h
	}
	goto i
B:
	F = 255
	a4 = 3600
	a5 = 60
	a6 = a3&F - base.I64_extend_i32_s(q) + int64(uint64(c)>>32)&F*a4 + int64(uint64(c)>>40)&F*a5
	cI = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	cJ = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	a7 = cI*a4 - cJ + cK*a5 + cL
	if a6 == a7 {
		goto aa
	}
	ao = base.B2i32(a7 <= a6)
	goto D
Y:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bZ = m.G0
	l = bZ - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(l))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 223
	a8 = 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(a8)%64) | base.I64_extend_i32_u(l+8)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(a8)%64) | base.I64_extend_i32_u(l)
	Fn8594(m, 16780435, l+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ax = b + 172
	ay = 0
	b5 = m.G0
	d = b5 - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	b6 = Fn8850(m, l1+48, d+12)
	a = m.M
	if b6 == ay {
		goto ab
	}
	Fn8600(m, 20089860, 55, d+31, 19589428, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(b4) < uint32(base.I32_wrap_i64(c)) {
		goto j
	}
	goto k
ac:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(b3) < uint32(base.I32_wrap_i64(c)) {
		goto j
	}
	goto k
E:
	G = 255
	ba = 3600
	bb = 60
	bc = a9&G - base.I64_extend_i32_s(q) + int64(uint64(c)>>32)&G*ba + int64(uint64(c)>>40)&G*bb
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	cP = int64(*(*int32)(unsafe.Add(a, uint32(l1)+52)))
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+61)))
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+62)))
	bd = cO*ba - cP + cQ*bb + cR
	if bc == bd {
		goto ac
	}
	aw = base.B2i32(bd < bc)
	goto G
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -2147483645
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -2147483629
	s = b + 160
	b8 = m.G0
	o = b8 - 48
	m.G0 = o
	f = Fn12722(m, 72)
	a = m.M
	if f == az {
		goto ae
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aA + 1
af:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	aB = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	cT = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cT
	be = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = bi
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bf
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = o + 48
	goto b
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = b7
	cS = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(ax))) = cS
	m.G0 = d + 32
	goto ad
ae:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	goto a
M:
	p = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	if p != 0 {
		goto ag
	}
	aG = 0
ah:
	Fn10437(m, b+88, cf, ce, cd, cg, aG)
	a = m.M
	if p == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto l
	}
	Fn2144(m, p)
	a = m.M
l:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ci != 0 {
		goto N
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aJ = cj
	goto n
ag:
	aG = b + 56
	goto ah
}
func Fn10964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, eb, b, aN, ec, ed, ee, ef, ai, aO, bU, eg, bV, bW, bX, bY int32
	var bZ, b0, eh, aP, aQ, b1, b2, b3, ei, ej, ek, el, O, g, em, b4 int32
	var U, en, eo, b5, b6, aj, b7, b8, aR, b9, ep, ca, eq, er, es, et int32
	var cb, cc, cd, P, h, eu, ce, V, ev, ew, cf, cg, ak, ch, ci, aS int32
	var cj, ex, ck, ey, ez, eA, eB, q, cl, aT, r, i, eC, cm, W, eD int32
	var eE, cn, co, al, cp, cq, aU, cr, eF, cs, eG, eH, eI, aV, aW, eJ int32
	var eK, eL, eM, eN, ct, y, aX, aY, s, j, eO, cu, X, eP, eQ, cv int32
	var cw, am, cx, cy, aZ, cz, eR, cA, eS, eT, eU, a0, a1, eV, eW, eX int32
	var eY, eZ, cB, z, an, a2, a3, f, e0, d, ao, ap, e1, e2, e3, Y int32
	var a4, e4, e5, aq, e6, cC, cD, a5, e7, e8, a6, a7, e9, fa, fb, fc int32
	var cE, cF, cG, t, k, fd, cH, Z, fe, ff, cI, cJ, ar, cK, cL, a8 int32
	var cM, fg, cN, fh, fi, fj, a9, ba, cO, A, bb, bc, u, l, fk, cP int32
	var aa, fl, fm, cQ, cR, as, cS, cT, bd, cU, fn, cV, fo, fp, fq, be int32
	var bf, fr, fs, cW, B, bg, bh, v, n, ft, cX, ab, fu, fv, cY, cZ int32
	var at, c0, c1, bi, c2, fw, c3, fx, fy, fz, bj, bk, fA, fB, c4, bl int32
	var C, bm, bn, bo, bp, au, av, fC, w, ac, fD, c, c5, fE, bq, fF int32
	var c6, fG, c7, fH, fI, fJ, fK, fL, fM, Q, br, bs, aw, ax, fN, H int32
	var bt, c8, c9, fO, da, db, bu, bv, fP, fQ, fR, fS, fT, fU, ad, dc int32
	var ay, dd, fV, I, bw, de, df, fW, dg, dh, bx, by, fX, fY, fZ, f0 int32
	var f1, bz, f2, f3, di, bA, az, dj, bB, aA, aB, f4, J, bC, dk, dl int32
	var f5, dm, dn, bD, bE, f6, f7, f8, f9, ga, gb, ae, do, aC, dp, gc int32
	var K, bF, dq, dr, gd, ds, dt, bG, bH, ge, gf, gg, gh, gi, bI, gj int32
	var gk, du, dv, aD, gl, bJ, aE, aF, gm, L, bK, dw, dx, gn, dy, dz int32
	var bL, bM, gp, gq, gr, gs, gt, gu, af, dA, aG, dB, gv, N, bN, dC int32
	var dD, gw, dE, dF, bO, bP, gx, gy, gz, gA, gB, bQ, gC, gD, dG, dH int32
	var dI, dJ, ag, aH, gE, gF, dK, gG, gH, gI, D, bR, gJ, gK, dL, aI int32
	var gL, gM, gN, gO, R, dM, dN, gP, gQ, gR, gS, aJ, dO, gT, dP, e int32
	var gU, S, aK, dQ, gV, gW, gX, gY, gZ, ah, g0, g1, g2, g3, bS, g4 int32
	var E, g5, g6, F, g7, g8, o, dR, dS, dT, dU, dV, g9, ha, p, x int32
	var G, hb, hc, dW, aL, dX, dY, hd, T, he, hf, dZ, hg, hh int32
	var d0, aM, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, hC, d1, d2, d3, d4, hD, hE, hF, hG, hH int64
	var hI, d5, d6, d7, d8, hJ, hK, hL, d9, hM, hN, hO, hP, hQ, hR, hS int64
	var hT, hU, ea int64
	_, _ = eg, hg
	bT = 0
	d0 = 0
	eb = m.G0
	b = eb - 512
	m.G0 = b
	aN = *(*int32)(unsafe.Add(a, _consts[18]))
	if aN <= -1 {
		goto B
	}
	ec = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = aN + 1
	ed = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if ed == ec {
		goto C
	}
	ee = 0
	ef = m.G0
	ai = ef - 16
	m.G0 = ai
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if aO == 1 {
		goto D
	}
	bU = aO
E:
	*(*uint8)(unsafe.Add(a, _consts[19])) = uint8(bU)
	if aO != 1 {
		goto e
	}
	eg = 0
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	bW = 1
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint32(ai)+15)) = uint8(bV)
	if bV == bW {
		goto F
	}
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[22]))
	if bY == bX {
		goto G
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[23]))
	eh = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, _consts[24])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[22])) = bZ
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(bZ)
	aP = bX
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(b0+aP)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b2
	if b2 != 0 {
		goto h
	}
	Fn2144(m, aQ)
	a = m.M
h:
	b3 = aP + 4
	if bY<<2 != b3 {
		aP = b3
		goto H
	}
	if eh == 0 {
		goto e
	}
	Fn12725(m, b0)
	a = m.M
e:
	m.G0 = ai + 16
C:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	Fn8626(m, b+400, 19594740, l1, l2, l3, b, 8)
	a = m.M
	hi = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if hi != 1 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+432))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+428))
	el = *(*int32)(unsafe.Add(a, uint32(b)+424))
	p = ej
	x = ek
	G = el
a:
	if G != 1 {
		goto J
	}
	if x != 0 {
		goto K
	}
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[2]))
	dW = hc + 88
	aL = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = p
	if aL == hb {
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dX {
		goto c
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dY
	if dY != 0 {
		goto c
	}
	Fn2144(m, aL)
	a = m.M
c:
	dZ = 0
L:
	hg = 0
	hh = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = hh + -1
	m.G0 = b + 512
	return dZ
i:
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dU {
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dV
	if dV != 0 {
		goto j
	}
	Fn2144(m, D)
	a = m.M
j:
	if !(4294967293 < uint32(bn+-1)) {
		g9 = *(*int32)(unsafe.Add(a, uint32(b)+404))
		Fn12726(m, g9)
		a = m.M
	}
	if !(4294967293 < uint32(bp+-1)) {
		ha = *(*int32)(unsafe.Add(a, uint32(b)+416))
		Fn12726(m, ha)
		a = m.M
	}
	if !(4294967293 < uint32(q+-1)) {
		Fn12726(m, av)
		a = m.M
	}
	if bR != 0 {
		dZ = bR
		goto L
	}
	p = dR
	x = dS
	G = dT
	goto a
M:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	g8 = m.G0
	o = g8 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(o))) = 19589444
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 511
	ea = 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ea)%64) | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ea)%64) | base.I64_extend_i32_u(o)
	Fn8594(m, 16780435, o+16, 19589480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn8571(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn8571(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8571(m, 1, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	g6 = m.G0
	F = g6 - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 19759420
	g7 = 1
	*(*uint16)(unsafe.Add(a, uint32(F)+28)) = uint16(g7)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = F + 12
	Fn11145(m, F+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	g4 = m.G0
	E = g4 - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 19759420
	g5 = 1
	*(*uint16)(unsafe.Add(a, uint32(E)+28)) = uint16(g5)
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = E + 12
	Fn11145(m, E+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	g3 = m.G0
	bS = g3 - 16
	m.G0 = bS
	if aN != -1 {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, bS+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bU = ee
	goto E
G:
	ei = 0
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(ei)
	goto e
F:
	Fn10203(m, ai+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O == 0 {
		goto S
	}
	g = b + 400
	em = m.G0
	b4 = 16
	U = em - b4
	m.G0 = U
	en = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(en)+87)))
	if eo&b4 != 0 {
		goto U
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < b5 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = b5 + 1
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b6 + 1
W:
	aj = Fn12722(m, 8)
	a = m.M
	if aj == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(aj))) = O
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aj
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b8
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(g))) = b8
Y:
	m.G0 = U + 16
	eq = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if eq == 0 {
		goto Z
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hm
	Fn8641(m, b+40, 19594597, 6, b+352)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(b)+64))
	es = *(*int32)(unsafe.Add(a, uint32(b)+60))
	et = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p = er
	x = es
	G = et
	goto a
X:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aR
	b9 = Fn3114(m, O, U+12)
	a = m.M
	if b9 == aR {
		goto aa
	}
	ep = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b9
	ca = aR
ab:
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	goto Y
aa:
	Fn8616(m, b+408)
	a = m.M
	ca = 1
	goto ab
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cd
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if P == cd {
		goto R
	}
	h = b + 400
	eu = m.G0
	ce = 16
	V = eu - ce
	m.G0 = V
	ev = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+87)))
	if ew&ce != 0 {
		goto ac
	}
	cf = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < cf {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = cf + 1
ad:
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cg {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cg + 1
ae:
	ak = Fn12722(m, 8)
	a = m.M
	if ak == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(ak))) = P
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ak
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ci
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
ag:
	m.G0 = V + 16
	ey = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if ey == 0 {
		goto ah
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hq
	Fn8641(m, b+80, 19594603, 4, b+352)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	p = ez
	x = eA
	G = eB
	goto a
af:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aS
	cj = Fn3114(m, P, V+12)
	a = m.M
	if cj == aS {
		goto ai
	}
	ex = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ex
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cj
	ck = aS
aj:
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	goto ag
ai:
	Fn8616(m, b+408)
	a = m.M
	ck = 1
	goto aj
ah:
	q = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	cl = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == aT {
		goto ak
	}
	if r != 20198636 {
		goto al
	}
	aV = r
	aW = aT
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aW
	y = aV
	aX = aW
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == aY {
		goto ao
	}
	if s != 20198636 {
		goto ap
	}
	a0 = s
	a1 = aY
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a1
	z = a0
	an = a1
ar:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a3 == a2 {
		goto as
	}
	if a3 != 20198636 {
		goto at
	}
	a6 = a2
	a7 = bT
au:
	*(*uint16)(unsafe.Add(a, uint32(b)+196)) = uint16(a7)
	*(*uint16)(unsafe.Add(a, uint32(b)+194)) = uint16(a6)
	e9 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(e9)
	cF = a6
	cG = a7
av:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == 0 {
		goto aw
	}
	if t != 20198636 {
		goto ax
	}
	a9 = t
	ba = 0
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ba
	A = a9
	bb = ba
az:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bc
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if u == bc {
		goto aA
	}
	if u != 20198636 {
		goto aB
	}
	be = u
	bf = bc
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bf
	B = be
	bg = bf
aD:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bh
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if v == bh {
		goto aE
	}
	if v != 20198636 {
		goto aF
	}
	bj = bh
	bk = v
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bj
	bl = bj
	C = bk
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = cc
	if aX != 0 {
		goto aI
	}
	bn = -1
	d6 = d0
aJ:
	if an != 0 {
		goto aK
	}
	bp = -1
	d8 = d0
aL:
	if q != 0 {
		goto aM
	}
	av = 1
k:
	*(*uint16)(unsafe.Add(a, uint32(b)+438)) = uint16(cG)
	*(*uint16)(unsafe.Add(a, uint32(b)+436)) = uint16(cF)
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b+392)
	Fn8591(m, b+352, 17003596, b+456)
	a = m.M
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hJ
	fC = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = fC
	w = b + 400
	ac = b + 440
	fD = m.G0
	c = fD - 48
	m.G0 = c
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(w)))
	if fE == -1 {
		goto aN
	}
	if c5 == -1 {
		goto aO
	}
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bq)
	hK = *(*int64)(unsafe.Add(a, uint32(w)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = hK
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(bq)
	hL = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hL
	d9 = base.I64_extend_i32_u(int32(4915)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d9 | base.I64_extend_i32_u(c+16)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d9 | base.I64_extend_i32_u(c+4)
	fF = Fn8682(m, ac, 19618064, 16994482, c+32)
	a = m.M
	if fF == bq {
		goto d
	}
	Q = 1
b:
	m.G0 = c + 48
	if Q != 0 {
		goto N
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if bb == 0 {
		az = br
		dj = an
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if br != bs {
		goto m
	}
	aw = b + 440
	ax = 1
	fN = m.G0
	H = fN - 16
	m.G0 = H
	bt = ax + br
	if uint32(ax) <= uint32(bt) {
		goto aP
	}
	c8 = 0
	Fn8633(m, c8, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ct
	y = r
	aX = ct
	goto an
aQ:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eK
	hr = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+420))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eJ
	Fn8641(m, b+120, 19594607, 8, b+352)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	p = eL
	x = eM
	G = eN
	goto a
al:
	i = b + 400
	eC = m.G0
	cm = 16
	W = eC - cm
	m.G0 = W
	eD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+87)))
	if eE&cm != 0 {
		goto aR
	}
	cn = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < cn {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = cn + 1
aS:
	co = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < co {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = co + 1
aT:
	al = Fn12722(m, 8)
	a = m.M
	if al == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(al))) = r
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = al
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cq
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(i))) = cq
aV:
	m.G0 = W + 16
	eG = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if eG != 0 {
		goto aQ
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+408))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+404))
	aV = eH
	aW = eI
	goto am
aU:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aU
	cr = Fn3114(m, r, W+12)
	a = m.M
	if cr == aU {
		goto aW
	}
	eF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cr
	cs = aU
aX:
	*(*int32)(unsafe.Add(a, uint32(i))) = cs
	goto aV
aW:
	Fn8616(m, b+408)
	a = m.M
	cs = 1
	goto aX
ao:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cB
	z = s
	an = cB
	goto ar
aY:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+408))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eW
	hu = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+420))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = hw
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eV
	Fn8641(m, b+160, 19594615, 8, b+352)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	p = eX
	x = eY
	G = eZ
	goto a
ap:
	j = b + 400
	eO = m.G0
	cu = 16
	X = eO - cu
	m.G0 = X
	eP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+87)))
	if eQ&cu != 0 {
		goto aZ
	}
	cv = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < cv {
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = cv + 1
a0:
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cw + 1
a1:
	am = Fn12722(m, 8)
	a = m.M
	if am == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(am))) = s
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = am
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = cy
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(j))) = cy
a3:
	m.G0 = X + 16
	eS = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if eS != 0 {
		goto aY
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+408))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+404))
	a0 = eT
	a1 = eU
	goto aq
a2:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aZ
	cz = Fn3114(m, s, X+12)
	a = m.M
	if cz == aZ {
		goto a4
	}
	eR = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = eR
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cz
	cA = aZ
a5:
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	goto a3
a4:
	Fn8616(m, b+408)
	a = m.M
	cA = 1
	goto a5
as:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cE
	cF = cE
	cG = bT
	goto av
a6:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+378)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+370)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+362)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+354)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d4
	Fn8641(m, b+200, 19594623, 4, b+400)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(b)+224))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+216))
	p = fa
	x = fb
	G = fc
	goto a
at:
	f = b + 400
	e0 = m.G0
	d = e0 - 96
	m.G0 = d
	ao = Fn1654(m, a3)
	a = m.M
	if ao != -1 {
		goto a7
	}
	ap = Fn4125(m)
	a = m.M
	if ap != 0 {
		goto a8
	}
	a4 = 19642038
n:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(d)+84)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = d + 64
	e4 = Fn8815(m, d+76, a4, 38)
	a = m.M
	if e4 != 0 {
		goto a9
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e5
	hB = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hB
	aq = Fn12722(m, 12)
	a = m.M
	if aq == 0 {
		goto ba
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = e6
	hC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(aq))) = hC
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aq
	cD = 1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cD
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(cC)
	a5 = cD
o:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a5)
	m.G0 = d + 96
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+400)))
	if e7 != 0 {
		goto a6
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+402)))
	a6 = 1
	a7 = e8
	goto au
ba:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn8600(m, 20089860, 55, d+95, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(ao)
	a5 = 0
	goto o
bc:
	Fn8570(m, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	if 0 <= ao {
		goto bd
	}
	a4 = 19642038
	goto n
a8:
	e1 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	e2 = *(*int32)(unsafe.Add(a, _consts[31]))
	if e2 == 2 {
		goto be
	}
	Fn8564(m, d+95)
	a = m.M
be:
	e3 = *(*int32)(unsafe.Add(a, _consts[32]))
	if e1 == e3 {
		goto bc
	}
	Y = d + 32
	Fn8565(m, Y, ap)
	a = m.M
	hx = *(*int64)(unsafe.Add(a, uint32(Y)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(Y)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hA
	a5 = 1
	goto o
bd:
	if uint32(ao) <= 65535 {
		goto bb
	}
	a4 = 19642000
	goto n
f:
	g0 = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	g1 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	g2 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	p = g0
	x = g1
	G = g2
	goto a
bf:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+408))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = gZ
	hS = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+420))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gY
	Fn8641(m, b+240, 19594627, 4, b+352)
	a = m.M
	ah = b + 244
	goto f
aw:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cO
	A = t
	bb = cO
	goto az
ax:
	k = b + 400
	fd = m.G0
	cH = 16
	Z = fd - cH
	m.G0 = Z
	fe = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+87)))
	if ff&cH != 0 {
		goto bg
	}
	cI = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < cI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = cI + 1
bh:
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cJ + 1
bi:
	ar = Fn12722(m, 8)
	a = m.M
	if ar == 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(ar))) = t
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(cK)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ar
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = cL
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(cK)
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
bk:
	m.G0 = Z + 16
	fh = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if fh != 0 {
		goto bf
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+408))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+404))
	a9 = fi
	ba = fj
	goto ay
bj:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = a8
	cM = Fn3114(m, t, Z+12)
	a = m.M
	if cM == a8 {
		goto bl
	}
	fg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cM
	cN = a8
bm:
	*(*int32)(unsafe.Add(a, uint32(k))) = cN
	goto bk
bl:
	Fn8616(m, b+408)
	a = m.M
	cN = 1
	goto bm
aA:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cW
	B = u
	bg = cW
	goto aD
bn:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+408))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fs
	hD = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+420))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = hF
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fr
	Fn8641(m, b+280, 19594631, 5, b+352)
	a = m.M
	ah = b + 284
	goto f
aB:
	l = b + 400
	fk = m.G0
	cP = 16
	aa = fk - cP
	m.G0 = aa
	fl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+87)))
	if fm&cP != 0 {
		goto bo
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < cQ {
		goto bp
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = cQ + 1
bp:
	cR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cR {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cR + 1
bq:
	as = Fn12722(m, 8)
	a = m.M
	if as == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(as))) = u
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = as
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = cT
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
bs:
	m.G0 = aa + 16
	fo = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if fo != 0 {
		goto bn
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+408))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+404))
	be = fp
	bf = fq
	goto aC
br:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bd
	cU = Fn3114(m, u, aa+12)
	a = m.M
	if cU == bd {
		goto bt
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = fn
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cU
	cV = bd
bu:
	*(*int32)(unsafe.Add(a, uint32(l))) = cV
	goto bs
bt:
	Fn8616(m, b+408)
	a = m.M
	cV = 1
	goto bu
aE:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = c4
	bl = c4
	C = v
	goto aH
bv:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+408))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fB
	hG = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+420))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fA
	Fn8641(m, b+320, 19594636, 8, b+352)
	a = m.M
	ah = b + 324
	goto f
aF:
	n = b + 400
	ft = m.G0
	cX = 16
	ab = ft - cX
	m.G0 = ab
	fu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+87)))
	if fv&cX != 0 {
		goto bw
	}
	cY = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < cY {
		goto bx
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = cY + 1
bx:
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cZ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cZ + 1
by:
	at = Fn12722(m, 8)
	a = m.M
	if at == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(at))) = v
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = at
	c1 = 1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = c1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(n))) = c1
bA:
	m.G0 = ab + 16
	fx = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if fx != 0 {
		goto bv
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+408))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+404))
	bj = fz
	bk = fy
	goto aG
bz:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bi
	c2 = Fn3114(m, v, ab+12)
	a = m.M
	if c2 == bi {
		goto bB
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = fw
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c2
	c3 = bi
bC:
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	goto bA
bB:
	Fn8616(m, b+408)
	a = m.M
	c3 = 1
	goto bC
aI:
	if y != 0 {
		goto bD
	}
	d5 = 1
bE:
	bn = y
	d6 = d5 | base.I64_extend_i32_u(y)<<32
	goto aJ
bD:
	bm = Fn12723(m, y)
	a = m.M
	if bm == 0 {
		goto Q
	}
	if y == 0 {
		goto bF
	}
	base.MemoryCopy(m, bm, aX, y)
bF:
	d5 = base.I64_extend_i32_u(bm)
	goto bE
aK:
	if z != 0 {
		goto bG
	}
	d7 = 1
bH:
	bp = z
	d8 = d7 | base.I64_extend_i32_u(z)<<32
	goto aL
bG:
	bo = Fn12723(m, z)
	a = m.M
	if bo == 0 {
		goto P
	}
	if z == 0 {
		goto bI
	}
	base.MemoryCopy(m, bo, an, z)
bI:
	d7 = base.I64_extend_i32_u(bo)
	goto bH
aM:
	au = Fn12723(m, q)
	a = m.M
	if au == 0 {
		goto O
	}
	if q == 0 {
		av = au
		goto k
	}
	base.MemoryCopy(m, au, cl, q)
	av = au
	goto k
d:
	fI = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if fI == -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 424
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(c+16)
	fJ = Fn8682(m, ac, 19618064, 16780778, c+32)
	a = m.M
	if fJ == 0 {
		goto p
	}
	Q = 1
	goto b
aO:
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(c7)
	hN = *(*int64)(unsafe.Add(a, uint32(w)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hN
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4915))<<32 | base.I64_extend_i32_u(c+32)
	fH = Fn8682(m, ac, 19618064, 16994485, c+16)
	a = m.M
	if fH == c7 {
		goto d
	}
	Q = 1
	goto b
aN:
	if c5 == -1 {
		goto d
	}
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(c6)
	hM = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hM
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4915))<<32 | base.I64_extend_i32_u(c+32)
	fG = Fn8682(m, ac, 19618064, 16994483, c+16)
	a = m.M
	if fG == c6 {
		goto d
	}
	Q = 1
	goto b
p:
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(w)+36)))
	if fK != 1 {
		Q = 0
		goto b
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(w)+38)))
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(fL)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(int32(4900))<<32 | base.I64_extend_i32_u(c+16)
	fM = Fn8682(m, ac, 19618064, 16777337, c+32)
	a = m.M
	Q = fM
	goto b
l:
	if bg == 0 {
		aD = az
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if az != bB {
		goto r
	}
	aA = b + 440
	aB = 1
	f4 = m.G0
	J = f4 - 16
	m.G0 = J
	bC = aB + az
	if uint32(aB) <= uint32(bC) {
		goto bJ
	}
	dk = 0
	Fn8633(m, dk, dk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+444))
	fU = 47
	*(*uint8)(unsafe.Add(a, uint32(fT+bs))) = uint8(fU)
	ad = bs + 1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ad
	dc = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if uint32(A) <= uint32(dc-ad) {
		goto bK
	}
	ay = b + 440
	dd = 1
	fV = m.G0
	I = fV - 16
	m.G0 = I
	bw = A + ad
	if uint32(A) <= uint32(bw) {
		goto bL
	}
	de = 0
	Fn8633(m, de, de)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	goto m
aP:
	c9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	fO = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	da = 8
	db = c9 << 1
	if uint32(bt) < uint32(db) {
		goto bN
	}
	bu = bt
bO:
	if uint32(bu) < uint32(da) {
		goto bP
	}
	bv = bu
bQ:
	Fn8635(m, H+4, c9, fO, bv, ax, ax)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if fP != 1 {
		goto bR
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn8633(m, fQ, fR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	bu = db
	goto bO
bP:
	bv = da
	goto bQ
bR:
	fS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bv
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = fS
	m.G0 = H + 16
	goto bM
s:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bA + A
	az = di
	dj = bA
	goto l
t:
	if A == 0 {
		goto bS
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	base.MemoryCopy(m, f2+bz, bb, A)
bS:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	di = f3
	bA = bz
	goto s
bK:
	if A == 0 {
		di = dc
		bA = ad
		goto s
	}
	bz = ad
	goto t
bT:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	bz = f1
	goto t
bL:
	df = *(*int32)(unsafe.Add(a, uint32(ay)))
	fW = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dg = 8
	dh = df << 1
	if uint32(bw) < uint32(dh) {
		goto bU
	}
	bx = bw
bV:
	if uint32(bx) < uint32(dg) {
		goto bW
	}
	by = bx
bX:
	Fn8635(m, I+4, df, fW, by, dd, dd)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if fX != 1 {
		goto bY
	}
	fY = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn8633(m, fY, fZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	bx = dh
	goto bV
bW:
	by = dg
	goto bX
bY:
	f0 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = by
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = f0
	m.G0 = I + 16
	goto bT
q:
	if bl != 0 {
		goto bZ
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+448))
	dJ = aD
	ag = gl
b0:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+444))
	if -1 < ag {
		goto b1
	}
	gE = 0
	gF = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, gF, 16907809)
	a = m.M
	D = gE
g:
	if D == 0 {
		goto M
	}
	if dJ != 0 {
		Fn12726(m, aH)
		a = m.M
	}
	bR = Fn862(m, l0, D)
	a = m.M
	if bR != 0 {
		dR = ag
		dS = aH
		dT = dj
		goto i
	}
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[2]))
	dL = gK + 88
	aI = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = gJ
	if aI == 0 {
		goto b2
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	gM = *(*int32)(unsafe.Add(a, _consts[31]))
	if gM == 2 {
		goto b3
	}
	gN = 0
	gO = m.G0
	R = gO - 16
	m.G0 = R
	dM = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[18])) = gN
	dN = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = b + 511
	gP = *(*int32)(unsafe.Add(a, _consts[31]))
	if gP != 2 {
		goto b4
	}
	Fn4273(m, dN)
	a = m.M
	gQ = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = dM
	gR = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if gR == gQ {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	m.G0 = R + 16
b3:
	gS = *(*int32)(unsafe.Add(a, _consts[32]))
	if gL != gS {
		goto b5
	}
	Fn8570(m, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+444))
	gb = 63
	*(*uint8)(unsafe.Add(a, uint32(ga+bB))) = uint8(gb)
	ae = bB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ae
	do = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if uint32(B) <= uint32(do-ae) {
		goto b6
	}
	aC = b + 440
	dp = 1
	gc = m.G0
	K = gc - 16
	m.G0 = K
	bF = B + ae
	if uint32(B) <= uint32(bF) {
		goto b7
	}
	dq = 0
	Fn8633(m, dq, dq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	goto r
bJ:
	dl = *(*int32)(unsafe.Add(a, uint32(aA)))
	f5 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dm = 8
	dn = dl << 1
	if uint32(bC) < uint32(dn) {
		goto b9
	}
	bD = bC
ca:
	if uint32(bD) < uint32(dm) {
		goto cb
	}
	bE = bD
cc:
	Fn8635(m, J+4, dl, f5, bE, aB, aB)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if f6 != 1 {
		goto cd
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn8633(m, f7, f8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	bD = dn
	goto ca
cb:
	bE = dm
	goto cc
cd:
	f9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bE
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = f9
	m.G0 = J + 16
	goto b8
v:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dv + B
	aD = du
	goto q
w:
	if B == 0 {
		goto ce
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+444))
	base.MemoryCopy(m, gj+bI, bg, B)
ce:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+440))
	du = gk
	dv = bI
	goto v
b6:
	if B == 0 {
		du = do
		dv = ae
		goto v
	}
	bI = ae
	goto w
cf:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+448))
	bI = gi
	goto w
b7:
	dr = *(*int32)(unsafe.Add(a, uint32(aC)))
	gd = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ds = 8
	dt = dr << 1
	if uint32(bF) < uint32(dt) {
		goto cg
	}
	bG = bF
ch:
	if uint32(bG) < uint32(ds) {
		goto ci
	}
	bH = bG
cj:
	Fn8635(m, K+4, dr, gd, bH, dp, dp)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ge != 1 {
		goto ck
	}
	gf = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn8633(m, gf, gg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	bG = dt
	goto ch
ci:
	bH = ds
	goto cj
ck:
	gh = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bH
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = gh
	m.G0 = K + 16
	goto cf
bZ:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if aD != bJ {
		goto x
	}
	aE = b + 440
	aF = 1
	gm = m.G0
	L = gm - 16
	m.G0 = L
	bK = aF + aD
	if uint32(aF) <= uint32(bK) {
		goto cl
	}
	dw = 0
	Fn8633(m, dw, dw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+444))
	gu = 35
	*(*uint8)(unsafe.Add(a, uint32(gt+bJ))) = uint8(gu)
	af = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = af
	dA = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if uint32(C) <= uint32(dA-af) {
		goto cm
	}
	aG = b + 440
	dB = 1
	gv = m.G0
	N = gv - 16
	m.G0 = N
	bN = C + af
	if uint32(C) <= uint32(bN) {
		goto cn
	}
	dC = 0
	Fn8633(m, dC, dC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	goto x
cl:
	dx = *(*int32)(unsafe.Add(a, uint32(aE)))
	gn = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dy = 8
	dz = dx << 1
	if uint32(bK) < uint32(dz) {
		goto cp
	}
	bL = bK
cq:
	if uint32(bL) < uint32(dy) {
		goto cr
	}
	bM = bL
cs:
	Fn8635(m, L+4, dx, gn, bM, aF, aF)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if gp != 1 {
		goto ct
	}
	gq = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn8633(m, gq, gr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	bL = dz
	goto cq
cr:
	bM = dy
	goto cs
ct:
	gs = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bM
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = gs
	m.G0 = L + 16
	goto co
y:
	dI = dH + C
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dI
	dJ = dG
	ag = dI
	goto b0
z:
	if C == 0 {
		goto cu
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+444))
	base.MemoryCopy(m, gC+bQ, bl, C)
cu:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+440))
	dG = gD
	dH = bQ
	goto y
cm:
	if C == 0 {
		dG = dA
		dH = af
		goto y
	}
	bQ = af
	goto z
cv:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+448))
	bQ = gB
	goto z
cn:
	dD = *(*int32)(unsafe.Add(a, uint32(aG)))
	gw = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dE = 8
	dF = dD << 1
	if uint32(bN) < uint32(dF) {
		goto cw
	}
	bO = bN
cx:
	if uint32(bO) < uint32(dE) {
		goto cy
	}
	bP = bO
cz:
	Fn8635(m, N+4, dD, gw, bP, dB, dB)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if gx != 1 {
		goto cA
	}
	gy = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn8633(m, gy, gz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	bO = dF
	goto cx
cy:
	bP = dE
	goto cz
cA:
	gA = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bP
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = gA
	m.G0 = N + 16
	goto cv
b1:
	if aH != 0 {
		dK = 0
		gG = Fn3050(m, aH, ag, 1, dK, dK)
		a = m.M
		D = gG
		goto g
	}
	if ag == 0 {
		D = 20275416
		goto g
	}
	gH = 0
	gI = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, gI, 16907861)
	a = m.M
	D = gH
	goto g
A:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+496))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+492))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+488))
	dR = gV
	dS = gW
	dT = gX
	goto i
b2:
	S = b + 472
	aK = Fn12722(m, 8)
	a = m.M
	if aK != 0 {
		goto cB
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	Fn11406(m, R+4)
	a = m.M
	goto u
b5:
	aJ = b + 472
	dO = 0
	gT = m.G0
	dP = 48
	e = gT - dP
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aI
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(dO)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(dO)
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(gU)
	Fn11411(m, e+36, e+47)
	a = m.M
	hO = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = hR
	m.G0 = e + dP
	goto A
cB:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aK))) = 19765396
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+28)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(dQ)
	goto A
T:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	he = *(*int32)(unsafe.Add(a, uint32(p+4)))
	hf = *(*int32)(unsafe.Add(a, uint32(p+12)))
	Fn8567(m, x, he, hf)
	a = m.M
	goto c
J:
	hd = m.G0
	T = hd - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(T))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(T)
	Fn8594(m, 16780778, T+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aI, ch, b, ci, cj, ck, aJ, cl, cm, aK, G, cn, co, H, cp, cq int32
	var aL, cr, cs, ct, cu, cv, cw, cx, ag, aM, cy, cz, I, cA, cB, cC int32
	var cD, aN, aO, aP, aQ, J, cE, aR, aS, cF, cG, cH, aT, cI, aU, K int32
	var ah, A, v, ai, aj, aV, ak, cJ, w, cK, aW, d, aX, cL, al, am int32
	var f, q, aY, U, aZ, a0, cM, a1, V, a2, L, cN, cO, an, a3, a4 int32
	var y, k, cP, a5, a6, cQ, cR, cS, cT, cU, cV, cW, N, cX, cY, cZ int32
	var a7, c0, c1, a8, c2, ao, c3, c4, c5, c6, a9, ba, c7, bb, bc, bd int32
	var be, c8, bf, bg, l, bh, r, bi, bj, bk, c9, da, n, O, P, bl int32
	var bm, db, bn, W, dc, h, bo, dd, bp, de, bq, df, br, dg, bs, bt int32
	var B, Q, R, S, bu, s, dh, bv, bw, ap, bx, i, aq, j, by, bz int32
	var di, dj, bA, X, C, bB, bC, dk, dl, bD, dm, dn, bE, do, ar, bF int32
	var bG, D, as, bH, at, au, bI, bJ, bK, dp, bL, av, aw, bM, bN, E int32
	var ax, t, dq, u, dr, bO, ds, bP, bQ, Y, x, bR, dt, bS, du, dv int32
	var bT, dw, Z, dx, aa, dy, bU, bV, bW, bX, z, ay, bY, F, az, dz int32
	var bZ, aA, dA, aB, T, e, b0, ab, b1, dB, aC, dC, dD, dE, dF, b2 int32
	var b3, aD, dG, dH, dI, dJ, dK, dL, ac, dM, g, b4, b5, dN, b6, b7 int32
	var aE, b8, b9, ca, aF, dO, dP, ad, dQ, c, dR, dS, dT, dU, cb int32
	var dV, o, dW, dX, dY, p, cc, dZ, d0, cd, ae, ce, aG, aH, d1, af int64
	var cf, cg int64
	_, _, _, _, _ = cF, cK, dh, dr, dM
	aI = 0
	ch = m.G0
	b = ch - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -8070450530100445185
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -3170322851047669761
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	switch ci {
	case 0:
		goto I
	default:
	case 2:
		G = aI
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ck != 0 {
		goto J
	}
	aJ = cj
K:
	G = aJ
m:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if co != 0 {
		goto L
	}
	H = cn
M:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		aL = aI
		goto N
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+50)))
	aL = cq & 1
N:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+174)))
	cu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(H)))
	ag = 0
	aM = 1
	if cp == ag {
		aN = aM
		aO = ag
		aP = ag
		aQ = aM
		goto O
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cz != 0 {
		goto P
	}
	I = cy
Q:
	cA = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(I)))
	aN = cB
	aO = cA
	aP = cC
	aQ = cD
O:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l3 + l4<<2
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = l3
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = J
	*(*uint8)(unsafe.Add(a, uint32(b)+396)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cx
	cE = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+397)) = uint8(cE)
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ct
	if cs != 0 {
		goto R
	}
	aR = cr
S:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -1
	aS = b + 252
	cF = Fn11234(m, aS, 65535, 0)
	a = m.M
	base.MemoryCopy(m, b+104, aS, int32(148))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if cH != 0 {
		goto T
	}
	aT = cG
U:
	dV = *(*int64)(unsafe.Add(a, uint32(aT)))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+172)))
	base.MemoryCopy(m, b+252, b+104, int32(148))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = dV
	aU = -1
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aU
	K = l1 + 4
	ah = l1 + 1016
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b + 80
	A = b + 328
	v = b + 256
	ai = b + 324
	aj = aU
n:
	aV = 0
	if aj != -1 {
		l = aV
		p = 0
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+384))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	w = *(*int32)(unsafe.Add(a, uint32(b)+324))
	cK = base.B2i32(17 < uint32(w))
	if 17 < uint32(w) {
		goto V
	}
	aW = w
W:
	if uint32(ak) < uint32(aW) {
		goto X
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aX = -1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aX
	if d == aX {
		goto Y
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+332))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if uint32(d) < uint32(cL) {
		goto j
	}
	al = base.I32_wrap_i64(o)
	if uint32(al) < 2 {
		goto j
	}
	if o&4294967296 != 0 {
		l = d
		p = o
		goto b
	}
	am = int32(uint32(al) >> 16)
	if am == 0 {
		l = d
		p = o
		goto b
	}
	switch al & 65535 {
	case 0:
		goto j
	case 1:
		l = d
		p = o
		goto b
	default:
	}
	if 4294967156 < uint32(d+-8188) {
		l = d
		p = o
		goto b
	}
	if 4294967245 < uint32(d+-64335) {
		l = d
		p = o
		goto b
	}
	if base.B2i32(am&127 != 60)|base.B2i32(uint32((am+-3072)&65535) < 64768) == 0 {
		l = d
		p = o
		goto b
	}
j:
	f = b + 424
	q = b + 252
	aY = *(*int32)(unsafe.Add(a, uint32(q)+140))
	U = *(*int32)(unsafe.Add(a, uint32(q)+88))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+136))
	if a0 == 0 {
		goto Z
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+144)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+145)))
	V = U
aa:
	if V == aZ {
		goto o
	}
	a2 = V + 4
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = a2
	L = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(L) < uint32(aY) {
		a3 = L
		goto p
	}
	Fn11244(m, f, cM, L, a0)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if cN == -1 {
		y = L
		goto q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cO != -1 {
		goto e
	}
	if a1 == 1 {
		V = a2
		goto aa
	}
	switch a1 {
	default:
	case 1:
		goto ab
	case 2:
		goto ac
	}
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if a8 == -1 {
		e = d
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if uint32(a8) < uint32(c2) {
		goto ad
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if ao&-256 == 55296 {
		goto ae
	}
	if 2 <= uint32(ao+-1) {
		goto af
	}
ae:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c3
	dW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(A))) = dW
	l = d
	p = o
b:
	bh = 0
	r = aV
	bi = l
	cc = p
ag:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+400))
	bk = -1
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bk
	if bj == bk {
		goto ah
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	da = *(*int32)(unsafe.Add(a, uint32(b)+404))
	Q = bj
	R = c9
	S = da
g:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+260))
	s = *(*int32)(unsafe.Add(a, uint32(b)+324))
	dh = base.B2i32(17 < uint32(s))
	if 17 < uint32(s) {
		goto ai
	}
	bv = v
aj:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+384))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if 17 < uint32(s) {
		goto ak
	}
	bx = s
al:
	i = Q
	aq = bv + bw<<2
	j = bw
am:
	if uint32(j) < uint32(bx) {
		goto an
	}
	if 17 < uint32(s) {
		goto ao
	}
	by = 72
ap:
	bz = b + 252 + by
	di = *(*int32)(unsafe.Add(a, uint32(bz)))
	if di == 0 {
		bA = s
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(b)+324))
	bA = dj
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	F = i
	az = bA
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if 17 < uint32(az) {
		goto as
	}
	bZ = az
at:
	if bZ != 0 {
		T = F
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if aA == -1 {
		T = F
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if uint32(aA) < uint32(dA) {
		T = F
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if uint32(aB+-4449) < 98 {
		goto r
	}
	if aB&-256 == 55296 {
		goto r
	}
	if 1 < uint32(aB+-1) {
		T = F
		goto f
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -1
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+332))
	bh = 1
	r = F
	bi = aA
	cc = d0
	goto ag
I:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cm != 0 {
		goto au
	}
	aK = cl
av:
	G = aK
	goto m
J:
	aJ = l0 + 40
	goto K
au:
	aK = l0 + 40
	goto av
L:
	H = l0 + 148
	goto M
P:
	I = l0 + 8
	goto Q
R:
	aR = l0 + 96
	goto S
T:
	aT = l0 + 180
	goto U
s:
	m.G0 = b + 448
	return cb
k:
	cb = 1
	goto s
t:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if !(uint32(dR) < 18) {
		dS = *(*int32)(unsafe.Add(a, uint32(b)+260))
		Fn12726(m, dS)
		a = m.M
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if dT == 0 {
		goto k
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+404))
	Fn12726(m, dU)
	a = m.M
	goto k
Y:
	if !(uint32(w) < 18) {
		dI = *(*int32)(unsafe.Add(a, uint32(b)+260))
		Fn12726(m, dI)
		a = m.M
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if dJ != 0 {
		dK = *(*int32)(unsafe.Add(a, uint32(b)+404))
		Fn12726(m, dK)
		a = m.M
	}
	dL = *(*int32)(unsafe.Add(a, uint32(K)))
	ac = *(*int32)(unsafe.Add(a, uint32(ah)))
	dM = base.B2i32(253 < uint32(ac))
	if 253 < uint32(ac) {
		goto aw
	}
	g = ac
ax:
	if uint32(g) < uint32(l2) {
		goto ay
	}
	b4 = g - l2
	if uint32(b4) < uint32(l4) {
		goto az
	}
	b5 = l4
aA:
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 253 < uint32(ac) {
		goto aB
	}
	b6 = K
aC:
	b7 = l2<<2 + b6 + -4
	aE = l3
	b8 = b5 + 1
aD:
	b9 = b8 + -1
	if b9 != 0 {
		goto aE
	}
	cb = 0
	goto s
c:
	if 128 <= uint32(e) {
		goto aF
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	cd = *(*int64)(unsafe.Add(a, uint32(b0)))
	ae = *(*int64)(unsafe.Add(a, uint32(b0)+8))
	if e&64 == 0 {
		goto aG
	}
	aG = int64(uint64(ae) >> (uint(base.I64_extend_i32_u(e+-64)) % 64))
	aH = 0
u:
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	d1 = *(*int64)(unsafe.Add(a, uint32(b)))
	if d1&1 == 0 {
		goto v
	}
	goto t
X:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if 17 < uint32(w) {
		goto aH
	}
	a9 = v
aI:
	ba = *(*int32)(unsafe.Add(a, uint32(a9+ak<<2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bb = ak + 1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bb
	if 17 < uint32(w) {
		goto aJ
	}
	bc = w
aK:
	if bb != bc {
		goto aL
	}
	if 17 < uint32(w) {
		goto aM
	}
	bd = 72
aN:
	be = b + 252 + bd
	c8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if c8 == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
aL:
	bf = 16777215
	bg = ba & bf
	if uint32(bf) < uint32(ba) {
		e = bg
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bg
	l = 0
	p = 0
	goto b
V:
	aW = cJ
	goto W
ac:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 65533
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	goto e
ab:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	k = *(*int32)(unsafe.Add(a, uint32(q)+96))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	if cP != 0 {
		goto aP
	}
	a5 = 65535
aQ:
	if uint32(a5) < uint32(y) {
		goto aR
	}
	a6 = int32(uint32(y) >> 6)
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(a6) < uint32(cQ) {
		goto aS
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)+20))
	N = cR + -1
l:
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	cY = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(N) < uint32(cZ) {
		goto aT
	}
	a7 = k
aU:
	c0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c0
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto e
p:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	goto e
Z:
	if U == aZ {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = U + 4
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(aY) <= uint32(an) {
		y = an
		goto q
	}
	a3 = an
	goto p
aR:
	cU = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if uint32(cU) <= uint32(y) {
		goto aV
	}
	cV = Fn11209(m, k, y)
	a = m.M
	N = cV
	goto l
aP:
	a5 = 4095
	goto aQ
aS:
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cS+a6<<1))))
	N = y&63 + cT
	goto l
aV:
	cW = *(*int32)(unsafe.Add(a, uint32(k)+20))
	N = cW + -2
	goto l
aT:
	a7 = cY + N<<2
	goto aU
ad:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c5
	dY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(A))) = dY
	e = d
	goto c
af:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c4
	dX = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(A))) = dX
	if 4294967198 <= uint32(ao+-4547) {
		l = d
		p = o
		goto b
	}
	e = d
	goto c
aH:
	a9 = c6
	goto aI
aJ:
	bc = c7
	goto aK
aM:
	bd = 4
	goto aN
f:
	e = T
	goto c
ah:
	n = Fn11234(m, b+252, bi, base.I32_wrap_i64(cc))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+408))
	P = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if bh&1 == 0 {
		Q = n
		R = O
		S = P
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	bl = n + -4449
	if 158 < uint32(bl) {
		goto aW
	}
	if uint32(n) < 4470 {
		goto aX
	}
	if 27 <= uint32(n+-4520) {
		goto h
	}
	bm = r + -44032
	db = base.I32_rem_u_s(bm, int32(28))
	if 11171 < uint32(bm) {
		goto h
	}
	if db == 0 {
		Q = r + n + -4519
		R = O
		S = P
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = n
	T = r
	goto f
aW:
	W = b + 424
	dc = m.G0
	h = dc - 32
	m.G0 = h
	if uint32(n) < 65536 {
		bp = n
		goto w
	}
	Fn11200(m, h+24, W, int32(uint32(n)>>10)+-10304)
	a = m.M
	bo = -1
	dd = *(*int32)(unsafe.Add(a, uint32(h)+24))
	switch dd + bo {
	case 0, 2:
		goto aY
	default:
		B = bo
	}
i:
	m.G0 = h + 32
	if B != -1 {
		Q = B
		R = O
		S = P
		goto g
	}
	goto h
aX:
	bn = r + -4352
	if 19 <= uint32(bn) {
		goto h
	}
	Q = bn*588 + bl*28 + 44032
	R = O
	S = P
	goto g
w:
	Fn11200(m, h+16, W, bp)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if de != 1 {
		B = -1
		goto i
	}
	if uint32(r) < 65536 {
		br = r
		goto x
	}
	Fn11200(m, h+8, W, int32(uint32(r)>>10)+-10304)
	a = m.M
	bq = -1
	df = *(*int32)(unsafe.Add(a, uint32(h)+8))
	switch df + bq {
	case 0, 2:
		goto aZ
	default:
		B = bq
		goto i
	}
aY:
	bp = n&1023 | -9216
	goto w
x:
	Fn11200(m, h, W, br)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if dg != 2 {
		B = -1
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(bs^55296+-1114112) < 4293855232 {
		goto a0
	}
	bt = bs
a1:
	B = bt
	goto i
aZ:
	br = r&1023 | -9216
	goto x
a0:
	bt = -1
	goto a1
ai:
	bv = bu
	goto aj
ak:
	bx = ap
	goto al
an:
	X = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	C = X & 16777215
	bB = C + -4449
	if 158 < uint32(bB) {
		goto a2
	}
	if uint32(C) < 4470 {
		goto a3
	}
	if 27 <= uint32(C+-4520) {
		goto a
	}
	bC = i + -44032
	dk = base.I32_rem_u_s(bC, int32(28))
	if 11171 < uint32(bC) {
		goto a
	}
	if dk != 0 {
		goto a
	}
	ay = i + C + -4519
y:
	bY = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bY
	i = ay
	aq = aq + 4
	j = bY
	goto am
ao:
	by = 4
	goto ap
a4:
	ay = bF*588 + bB*28 + 44032
	goto y
a:
	if uint32(s) < 18 {
		goto a5
	}
	if uint32(j) <= uint32(ap) {
		bG = v
		D = ap
		goto z
	}
a6:
	Fn8594(m, 19697392, 57, 19697420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bF = i + -4352
	if uint32(bF) < 19 {
		goto a4
	}
	goto a
a2:
	if uint32(C) < 65536 {
		goto a7
	}
	Fn11200(m, b+72, b+424, int32(uint32(C)>>10)+-10304)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch dl + -1 {
	case 0, 2:
		goto a8
	default:
		goto a
	}
A:
	Fn11200(m, b+64, b+424, bD)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dm != 1 {
		goto a
	}
	if uint32(i) < 65536 {
		goto a9
	}
	Fn11200(m, b+56, b+424, int32(uint32(i)>>10)+-10304)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch dn + -1 {
	case 0, 2:
		goto ba
	default:
		goto a
	}
a8:
	bD = X&1023 | -9216
	goto A
a7:
	bD = X
	goto A
B:
	Fn11200(m, b+48, b+424, bE)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if do != 2 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(ar^55296+-1114112) < 4293855232 {
		goto a
	}
	if ar != -1 {
		ay = ar
		goto y
	}
	goto a
ba:
	bE = i&1023 | -9216
	goto B
a9:
	bE = i
	goto B
z:
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(as) < 18 {
		goto bb
	}
	if D == j {
		goto C
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if j != bH {
		at = bH
		au = bu
		goto D
	}
	av = v
	aw = D
E:
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
C:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	bM = int32(uint32(X) >> 24)
	if bM != 0 {
		goto bc
	}
	e = i
	goto c
a5:
	if uint32(s) < uint32(j) {
		goto a6
	}
	bG = ai
	D = s
	goto z
D:
	bI = D - j
	bJ = bI << 2
	if bJ == 0 {
		goto bd
	}
	bK = 2
	base.MemoryCopy(m, au+at<<(uint(bK)%32), au+j<<(uint(bK)%32), bJ)
bd:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if 17 < uint32(dp) {
		goto be
	}
	bL = ai
bf:
	av = bL
	aw = at + bI
	goto E
bb:
	if D == j {
		goto C
	}
	if j != as {
		at = as
		au = v
		goto D
	}
	av = ai
	aw = D
	goto E
be:
	bL = v
	goto bf
bc:
	bN = i
	E = 1
	ax = bM
bg:
	t = bN
F:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	u = *(*int32)(unsafe.Add(a, uint32(b)+324))
	dr = base.B2i32(17 < uint32(u))
	if 17 < uint32(u) {
		goto bh
	}
	bO = u
bi:
	if uint32(bO) <= uint32(E) {
		F = t
		az = u
		goto ar
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if 17 < uint32(u) {
		goto bj
	}
	bP = v
bk:
	bQ = E << 2
	Y = *(*int32)(unsafe.Add(a, uint32(bP+bQ)))
	x = int32(uint32(Y) >> 24)
	if x != 0 {
		goto bl
	}
	e = t
	goto c
d:
	bN = t
	E = E + 1
	ax = z
	goto bg
bm:
	Fn8594(m, 19758080, 59, 19758112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	bO = dq
	goto bi
bl:
	if ax&255 != x {
		goto bn
	}
	z = ax
	goto d
bj:
	bP = ds
	goto bk
bn:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	bR = Y & 16777215
	if uint32(bR) < 65536 {
		bS = Y
		goto G
	}
	Fn11200(m, b+40, b+424, int32(uint32(bR)>>10)+-10304)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch dt + -1 {
	case 0, 2:
		goto bo
	default:
		z = x
		goto d
	}
G:
	Fn11200(m, b+32, b+424, bS)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if du != 1 {
		z = x
		goto d
	}
	if uint32(t) < 65536 {
		goto bp
	}
	Fn11200(m, b+24, b+424, int32(uint32(t)>>10)+-10304)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch dv + -1 {
	case 0, 2:
		goto bq
	default:
		z = x
		goto d
	}
bo:
	bS = Y&1023 | -9216
	goto G
H:
	Fn11200(m, b+16, b+424, bT)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dw != 2 {
		z = x
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(Z^55296+-1114112) <= 4293855231 {
		z = x
		goto d
	}
	if Z == -1 {
		z = x
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if 17 < uint32(u) {
		goto br
	}
	aa = u
bs:
	if uint32(aa) <= uint32(E) {
		goto bm
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if 17 < uint32(u) {
		goto bt
	}
	bU = 72
bu:
	*(*int32)(unsafe.Add(a, uint32(b+252+bU))) = aa + -1
	bV = (aa + (E ^ -1)) << 2
	if bV == 0 {
		t = Z
		goto F
	}
	if 17 < uint32(u) {
		goto bv
	}
	bW = v
bw:
	bX = bW + bQ
	base.MemoryCopy(m, bX, bX+4, bV)
	t = Z
	goto F
bq:
	bT = t&1023 | -9216
	goto H
bp:
	bT = t
	goto H
br:
	aa = dx
	goto bs
bt:
	bU = 4
	goto bu
bv:
	bW = dy
	goto bw
as:
	bZ = dz
	goto at
v:
	ab = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(ab) < 254 {
		goto bx
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b1 != ab {
		aC = b1
		goto by
	}
	Fn11222(m, l1)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = dB
by:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aC + 1
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(dC+aC<<2))) = e
	dD = *(*int32)(unsafe.Add(a, uint32(b)+400))
	aj = dD
	goto n
aF:
	if e == 65533 {
		goto t
	}
	goto v
aG:
	if e == 0 {
		aG = cd
		aH = ae
		goto u
	}
	ce = base.I64_extend_i32_u(e)
	aG = ae<<(uint(base.I64_extend_i32_u(64-e))%64) | int64(uint64(cd)>>(uint(ce)%64))
	aH = int64(uint64(ae) >> (uint(ce) % 64))
	goto u
bx:
	if ab != 253 {
		b2 = ab
		b3 = K
		aD = ah
		goto bz
	}
	Fn11222(m, l1)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b2 = dE
	b3 = dF
	aD = K
bz:
	*(*int32)(unsafe.Add(a, uint32(b3+b2<<2))) = e
	dG = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = dG + 1
	dH = *(*int32)(unsafe.Add(a, uint32(b)+400))
	aj = dH
	goto n
ay:
	ad = 19697612
	dQ = m.G0
	c = dQ - 32
	m.G0 = c
	if uint32(g) < uint32(l2) {
		goto bA
	}
	if uint32(g) < uint32(g) {
		goto bB
	}
	af = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l2) <= uint32(g) {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	g = dL
	goto ax
az:
	b5 = b4
	goto aA
aB:
	b6 = dN
	goto aC
bD:
	*(*int32)(unsafe.Add(a, uint32(aF))) = 65533
	goto k
aE:
	ca = 4
	aF = b7 + ca
	dO = *(*int32)(unsafe.Add(a, uint32(aE)))
	dP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dO == dP {
		b7 = aF
		aE = aE + ca
		b8 = b9
		goto aD
	}
	goto bD
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	cg = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cg | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cg | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	cf = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cf | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cf | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b8, e, d, b9, ca, cb, aJ, cc, aK, aL, cd, ce, j, aa, cf, c int32
	var J, aM, K, aN, aO, cg, t, ab, aP, aQ, ch, aR, aS, ac, ad, ci int32
	var cj, ck, cl, cm, cn, w, aT, b, aU, co, ae, g, L, aV, af, cp int32
	var aW, cq, cr, cs, ct, cu, cv, N, cw, aX, cx, cy, cz, cA, cB, O int32
	var cC, cD, cE, cF, P, cG, cH, cI, cJ, cK, ag, cL, aY, cM, cN, cO int32
	var cP, Q, cQ, cR, cS, cT, ah, cU, aZ, cV, cW, a0, R, cX, cY, cZ int32
	var c0, S, c1, c2, c3, c4, ai, c5, a1, c6, c7, T, c8, c9, da, db int32
	var aj, dc, a2, dd, de, x, a3, df, dg, a4, dh, a5, a6, di, a7, ak int32
	var z, i, a8, a9, ba, dj, dk, bb, h, bc, bd, dl, dm, dn, do, be int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, al, am int32
	var bf, dD, A, bg, bh, an, ao, dE, f, dF, p, dG, ap, bi, dH, aq int32
	var dI, dJ, dK, dL, dM, dN, dO, ar, as, at, bj, au, dP, k, bk, bl int32
	var bm, dQ, dR, B, bn, dS, bo, bp, C, dT, U, bq, dU, u, av, br int32
	var aw, bs, dV, bt, ax, ay, dW, dX, dY, dZ, d0, D, bu, bv, bw, az int32
	var bx, by, V, bz, bA, bB, bC, E, d1, W, aA, bD, y, F, bE, G int32
	var d2, d3, l, aB, X, bF, d4, bG, bH, d5, bI, aC, d6, d7, n, d8 int32
	var o, bJ, d9, q, ea, bK, aD, eb, Y, ec, v, aE, bL, ed, bM, aF int32
	var ee, ef, eg, eh, ei, bN, ej, ek, bO, bP, H, bQ, el, bR, em, aG int32
	var en, eo, r, ep, I, bS, eq, s, er int32
	var bT, bU, bV, bW, bX, bY, es, bZ, b0, b1, et, eu, ev, ew, b2, Z int64
	var b3, aH, aI, b4, b5, b6, b7 int64
	b8 = m.G0
	e = b8 - 48
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch l2 {
	default:
	case 1:
		goto E
	case 2:
		goto F
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+640))
	aa = ca + 308
k:
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int64)(unsafe.Add(a, uint32(c)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 4294967296
	J = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bU
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	aM = base.I32_wrap_i64(bU)
	if 8 < uint32(aM-J) {
		w = J
		aT = aM
		goto l
	}
	K = e + 24
	aN = 9
	aO = 1
	cg = m.G0
	t = cg - 16
	m.G0 = t
	ab = aN + J
	if uint32(aN) <= uint32(ab) {
		goto G
	}
	aP = 0
	Fn8633(m, aP, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8594(m, 19771116, 89, 19771160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = e + 48
	return
F:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+89)))
	if cb == 1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+640))
	aa = b9 + 304
	goto k
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+640))
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)+348))
	if uint32(l3) < uint32(cc) {
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+644))
	aL = int32(1) << (uint(aK) % 32)
	if !(27 <= uint32(aK&31)) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(int64(aL) | int64(int32(1073741824)))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(aL)
	ce = m.G0
	j = ce - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(j))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19770980
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e + 24
	bT = 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bT)%64) | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bT)%64) | base.I64_extend_i32_u(j)
	Fn8594(m, 16780435, j+16, 19771564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)+344))
	aa = cd + l3<<2
	goto k
l:
	b = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aU = b + w
	*(*int64)(unsafe.Add(a, uint32(aU))) = 0
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(aU)+8)) = uint8(co)
	ae = *(*int32)(unsafe.Add(a, uint32(d)+640))
	g = *(*int32)(unsafe.Add(a, uint32(ae)+312))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+352)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+356)))
	switch l4 & 255 {
	default:
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto M
	case 5:
		goto N
	}
	if g&262080 == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+1))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(af)
	cp = int32(uint32(af) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cp)
	aW = af | 81920
	cq = int32(uint32(aW) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cq)
	cr = int32(uint32(aW) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cr)
a:
	x = w + 9
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a3
	df = *(*int32)(unsafe.Add(a, uint32(d)+640))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+1))
	a4 = c + 48
	Fn11545(m, df, cf, dg, c+152, a4)
	a = m.M
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dh&2 == a3 {
		goto O
	}
	a5 = w & 3
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = a5
	if a5 != 0 {
		goto P
	}
	if uint32(w) <= 3 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+9)) = int32(uint32(w+-4) >> 2)
O:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aT
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = a6
	di = *(*int32)(unsafe.Add(a, uint32(d)+640))
	Fn11546(m, di, a4, e+24)
	a = m.M
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	z = *(*int32)(unsafe.Add(a, uint32(e)+28))
	i = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a8 = Fn11547(m, c, z, i)
	a = m.M
	if a8 == a6 {
		goto R
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = ba
	dj = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = z
	dk = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ak
	if dk == ba {
		H = a9
		goto n
	}
	bO = dj
	bP = a9
S:
	Fn12726(m, bO)
	a = m.M
	H = bP
n:
	bQ = H & 134217727
	el = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uint32(el) <= uint32(bQ) {
		goto m
	}
	bR = -1
	em = *(*int32)(unsafe.Add(a, uint32(d)+644))
	if bQ&int32(int64(bR<<(uint(em)%32))^int64(bR)) != 0 {
		goto m
	}
	aG = l4 & 255
	switch l2 {
	default:
		I = aG
	case 1:
		goto T
	case 2:
		goto U
	}
o:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if uint32(I) < uint32(bS) {
		goto V
	}
	eq = m.G0
	s = eq - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bS
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = I
	b7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = b7 | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = b7 | base.I64_extend_i32_u(s+12)
	Fn8594(m, 16778292, s+16, 19771276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+32))
	w = cn
	aT = cm
	goto l
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	ch = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aR = 8
	aS = aQ << 1
	if uint32(ab) < uint32(aS) {
		goto X
	}
	ac = ab
Y:
	if uint32(ac) < uint32(aR) {
		goto Z
	}
	ad = ac
aa:
	Fn11529(m, t+4, aQ, ch, ad, aO, aO)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ci != 1 {
		goto ab
	}
	cj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, cj, ck)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ac = aS
	goto Y
Z:
	ad = aR
	goto aa
ab:
	cl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cl
	m.G0 = t + 16
	goto W
p:
	if g&60 == 0 {
		goto ac
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+1))
	c8 = int32(uint32(T) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(c8)
	c9 = int32(uint32(T) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(c9)
	da = int32(uint32(T) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(da)
	db = T | 20
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(db)
ac:
	if g&262080 == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+1))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aj)
	dc = int32(uint32(aj) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dc)
	a2 = aj | 81920
	dd = int32(uint32(a2) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dd)
	de = int32(uint32(a2) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(de)
	goto a
c:
	if g&262080 == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+1))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ai)
	c5 = int32(uint32(ai) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(c5)
	a1 = ai | 81920
	c6 = int32(uint32(a1) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(c6)
	c7 = int32(uint32(a1) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(c7)
	goto a
q:
	R = *(*int32)(unsafe.Add(a, uint32(b)+1))
	cX = int32(uint32(R) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cX)
	cY = int32(uint32(R) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cY)
	cZ = int32(uint32(R) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cZ)
	c0 = a0 | R
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(c0)
	if L != 10 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+1))
	c1 = int32(uint32(S) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(c1)
	c2 = int32(uint32(S) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(c2)
	c3 = int32(uint32(S) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(c3)
	c4 = S | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(c4)
	goto c
r:
	if g&60 == 0 {
		goto c
	}
	a0 = 4
	goto q
f:
	if g&4 != 0 {
		goto ad
	}
	if L != 13 {
		goto g
	}
	if g&56 != 0 {
		goto s
	}
g:
	if g&262080 == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+1))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ah)
	cU = int32(uint32(ah) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cU)
	aZ = ah | 81920
	cV = int32(uint32(aZ) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cV)
	cW = int32(uint32(aZ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cW)
	goto a
t:
	if g&262080 == 0 {
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[81]))))
	if cK != 0 {
		goto ae
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+1))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ag)
	cL = int32(uint32(ag) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cL)
	aY = ag | 81920
	cM = int32(uint32(aY) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cM)
	cN = int32(uint32(aY) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cN)
	goto a
af:
	P = *(*int32)(unsafe.Add(a, uint32(b)+1))
	cG = int32(uint32(P) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cG)
	cH = int32(uint32(P) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cH)
	cI = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cI)
	cJ = P | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cJ)
	goto t
ag:
	O = *(*int32)(unsafe.Add(a, uint32(b)+1))
	cC = int32(uint32(O) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cC)
	cD = int32(uint32(O) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cD)
	cE = int32(uint32(O) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cE)
	cF = O | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cF)
	goto p
N:
	if g&60 != 0 {
		goto af
	}
	goto t
M:
	if g&48 == 0 {
		goto f
	}
	if aV&1 == 0 {
		goto ah
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+1))
	cw = int32(uint32(N) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cw)
	aX = 16
	cx = int32(uint32(N) >> (uint(aX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cx)
	cy = int32(uint32(N) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cy)
	cz = N | aX
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cz)
	goto f
L:
	if aV&1 != 0 {
		goto ai
	}
	if g&60 == 0 {
		goto c
	}
	a0 = 16
	goto q
K:
	if g&3 != 0 {
		goto ag
	}
	goto p
J:
	if g&262080 == 0 {
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ct = cs | 4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ct)
	goto a
ai:
	if g&48 == 0 {
		goto r
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cv = cu | 8
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cv)
	goto r
ah:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cB = cA | 8
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cB)
	goto f
ae:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cP = cO | 4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cP)
	goto a
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+1))
	cQ = int32(uint32(Q) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cQ)
	cR = int32(uint32(Q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cR)
	cS = int32(uint32(Q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cS)
	cT = Q | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cT)
	goto g
ad:
	if L != 13 {
		goto g
	}
	goto s
u:
	if i == 0 {
		goto aj
	}
	if a7 == 2 {
		goto ak
	}
	bn = a7
al:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	bo = 1
	bp = *(*int32)(unsafe.Add(a, uint32(d)+644))
	C = bo << (uint(bp) % 32)
	dT = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(C) <= uint32(dT-B) {
		D = B
		goto v
	}
	U = c + 116
	bq = 4
	dU = m.G0
	u = dU - 16
	m.G0 = u
	av = int32(int64(C) + int64(B))
	if uint32(C) <= uint32(av) {
		goto am
	}
	br = 0
	Fn8633(m, br, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bk + -1
	if bk != 1 {
		goto e
	}
	if h == -1 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bl + -1
	if bl != 1 {
		goto e
	}
	if uint32(i+11) < 4 {
		goto e
	}
	Fn12725(m, h)
	a = m.M
e:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = bm
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = z
	dR = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ak
	if dR != bm {
		Fn12726(m, dQ)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto b
w:
	if uint32(aq) < 134217728 {
		B = aq
		goto u
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if dI != 1 {
		goto x
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if uint32(dJ) < uint32(dK) {
		goto x
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if dL != 1 {
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+112))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if dO != 1 {
		at = 0
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+180))
	as = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(ar) <= uint32(as) {
		goto an
	}
	at = ar - as
y:
	es = int64(*(*uint32)(unsafe.Add(a, uint32(c)+148)))
	bZ = base.I64_extend_i32_u(dM) * es
	if base.I32_wrap_i64(int64(uint64(bZ)>>32)) != 0 {
		goto ao
	}
	bj = base.I32_wrap_i64(bZ)
ap:
	if uint32(at+dN) < uint32(bj) {
		goto d
	}
x:
	Fn11548(m, l1)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uint32(au) < 134217728 {
		B = au
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(au)
	dP = m.G0
	k = dP - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(k))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19770980
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e + 40
	b0 = 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(b0)%64) | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(b0)%64) | base.I64_extend_i32_u(k)
	Fn8594(m, 16780435, k+16, 19770996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn11548(m, l1)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aq = dH
	goto w
i:
	bY = base.I64_extend_i32_u(dA) * base.I64_extend_i32_u(bd)
	if base.I32_wrap_i64(int64(uint64(bY)>>32)) != 0 {
		goto aq
	}
	bi = base.I32_wrap_i64(bY)
ar:
	if uint32(ap+dB) < uint32(bi) {
		goto d
	}
	goto h
as:
	Fn11121(m, bb, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	dF = m.G0
	p = dF - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 19759052
	dG = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 19624008
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn11145(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bh = 9
	an = 13
	ao = 19772908
	dE = m.G0
	f = dE - 32
	m.G0 = f
	if uint32(x) < uint32(bh) {
		goto au
	}
	if uint32(x) < uint32(an) {
		goto av
	}
	bV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bV | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bV | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bf = 0
	dD = m.G0
	A = dD - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 19781384
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = e + 40
	bg = 19630168
	Fn9160(m, bf, A+8, bg, A+12, bg, bf, c, 19772924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if 2147483637 <= uint32(i) {
		goto at
	}
	bb = (i + 11) & 2147483644
	h = Fn12723(m, bb)
	a = m.M
	if h == 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967297
	bc = h + 8
	if i == 0 {
		goto aw
	}
	base.MemoryCopy(m, bc, z, i)
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+164))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	do = *(*int32)(unsafe.Add(a, uint32(c)+136))
	be = *(*int32)(unsafe.Add(a, uint32(c)+124))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+96))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+152))
	du = *(*int32)(unsafe.Add(a, uint32(d)+644))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+648))
	if uint32(int32(int64(i+bd<<3+dl*12+dm+dn+(do+be+dp+dq+dr+ds+dt)<<2)+int64(int32(4)<<(uint(du)%32)))+20) <= uint32(dv) {
		aq = be
		goto w
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if dw != 1 {
		goto h
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if uint32(dx) < uint32(dy) {
		goto h
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if dz != 1 {
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+112))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if dC != 1 {
		ap = 0
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+180))
	am = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if !(uint32(al) <= uint32(am)) {
		ap = al - am
		goto i
	}
	ap = am - al
	goto i
av:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	bX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bX | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bX | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	bW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bW | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bW | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778741, f+16, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bi = -1
	goto ar
an:
	at = as - ar
	goto y
ao:
	bj = -1
	goto ap
ax:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ea + i
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bK + 1
	if bK < 0 {
		goto ax
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+148))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if aD != eb {
		goto z
	}
	Y = c + 140
	ec = m.G0
	v = ec - 16
	m.G0 = v
	aE = 4
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	ed = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bM = bL << 1
	if uint32(aE) < uint32(bM) {
		goto ay
	}
	aF = aE
az:
	Fn11529(m, v+aE, bL, ed, aF, 4, 8)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ee != 1 {
		goto aA
	}
	ef = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, ef, eg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	bJ = 0
	d9 = m.G0
	q = d9 - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bJ
	b6 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = b6 | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = b6 | base.I64_extend_i32_u(q+12)
	Fn8594(m, 16778292, q+16, 19766584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bn = 0
	goto al
v:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if 1 < uint32(bp&31) {
		goto aB
	}
	bv = C & 3
	bw = bv
	az = bu + D<<2
aC:
	*(*int32)(unsafe.Add(a, uint32(az))) = -2147483648
	bx = bw + -1
	if bx != 0 {
		bw = bx
		az = az + 4
		goto aC
	}
	bC = D + bv
aD:
	E = dS&bo<<27 | bn<<28 | B
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bC
	et = *(*int64)(unsafe.Add(a, uint32(d)+608))
	eu = *(*int64)(unsafe.Add(a, uint32(d+616)))
	ev = *(*int64)(unsafe.Add(a, uint32(d+624)))
	ew = *(*int64)(unsafe.Add(a, uint32(d+632)))
	if et|eu|(ev|ew) == 0 {
		goto j
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+644))
	W = d1 & 31
	if 27 <= uint32(W) {
		goto aE
	}
	if W == 26 {
		goto aF
	}
	aA = int32(int64(int32(2)<<(uint(W)%32)) + int64(int32(536870912)))
	bD = 0
	y = bD
	F = bD
aG:
	if y == 256 {
		goto j
	}
	bE = d + 608 + int32(uint32(y)>>3)&536870896
	b2 = *(*int64)(unsafe.Add(a, uint32(bE)))
	Z = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	G = y & 127
	if G&64 == 0 {
		goto aH
	}
	aH = int64(uint64(Z) >> (uint(base.I64_extend_i32_u(G+-64)) % 64))
	aI = 0
A:
	*(*int64)(unsafe.Add(a, uint32(e))) = aH
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aI
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d2&1 == 0 {
		goto B
	}
	if 255 < uint32(y) {
		goto j
	}
	d3 = m.G0
	l = d3 - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	aB = E & 134217727
	X = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uint32(X) <= uint32(aB) {
		goto C
	}
	bF = -1
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+644))
	bG = int32(int64(bF<<(uint(d4)%32)) ^ int64(bF))
	if aB&bG != 0 {
		goto C
	}
	bH = aA & 134217727
	if uint32(X) <= uint32(bH) {
		goto D
	}
	if bH&bG != 0 {
		goto D
	}
	if F&1 == 0 {
		goto aI
	}
	bI = int32(uint32(F) >> 16)
aJ:
	aC = bI + aB
	if uint32(aC) < uint32(X) {
		goto aK
	}
	Fn8611(m, aC, X, 19771100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	D = d0
	goto v
am:
	aw = 4
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	dV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bt = bs << 1
	if uint32(av) < uint32(bt) {
		goto aM
	}
	ax = av
aN:
	if uint32(ax) < uint32(aw) {
		goto aO
	}
	ay = ax
aP:
	Fn11529(m, u+aw, bs, dV, ay, bq, bq)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if dW != 1 {
		goto aQ
	}
	dX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn8633(m, dX, dY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ax = bt
	goto aN
aO:
	ay = aw
	goto aP
aQ:
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = ay
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = dZ
	m.G0 = u + 16
	goto aL
aB:
	by = C
	V = bu + D<<2
	bz = D
aR:
	b1 = -9223372034707292160
	*(*int64)(unsafe.Add(a, uint32(V))) = b1
	*(*int64)(unsafe.Add(a, uint32(V+8))) = b1
	bA = bz + 4
	bB = by + -4
	if bB != 0 {
		by = bB
		V = V + 16
		bz = bA
		goto aR
	}
	bC = bA
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(1) << (uint(W) % 32))
	d8 = m.G0
	o = d8 - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(o))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 19770980
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e + 40
	b5 = 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(b5)%64) | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(b5)%64) | base.I64_extend_i32_u(o)
	Fn8594(m, 16780435, o+16, 19771564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 134217728
	d7 = m.G0
	n = d7 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(n))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19770980
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e + 40
	b4 = 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(b4)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(b4)%64) | base.I64_extend_i32_u(n)
	Fn8594(m, 16780435, n+16, 19771580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if G == 0 {
		aH = b2
		aI = Z
		goto A
	}
	b3 = base.I64_extend_i32_u(G)
	aH = Z<<(uint(base.I64_extend_i32_u(64-G))%64) | int64(uint64(b2)>>(uint(b3)%64))
	aI = int64(uint64(Z) >> (uint(b3) % 64))
	goto A
B:
	y = y + 1
	F = F + 256
	goto aG
aK:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(d6+aC<<2))) = aA
	m.G0 = l + 16
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4958))<<32 | base.I64_extend_i32_u(l+4)
	Fn8594(m, 16780105, l+8, 19771084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4958))<<32 | base.I64_extend_i32_u(l)
	Fn8594(m, 16780125, l+8, 19771068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(F)>>8)&255)+352)))
	bI = d5
	goto aJ
z:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bN = ei + aD<<3
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(bN))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aD + 1
	Fn11550(m, c, h, i, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = z
	ek = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ak
	if ek != 0 {
		bO = ej
		bP = E
		goto S
	}
	H = E
	goto n
ay:
	aF = bM
	goto az
aA:
	eh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = eh
	m.G0 = v + 16
	goto z
U:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(d)+89)))
	if en != 1 {
		goto aS
	}
	I = l3*6 + aG + 12
	goto o
T:
	I = aG + 6
	goto o
aS:
	eo = m.G0
	r = eo - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 167
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 19771176
	ep = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(ep)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19771260
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn11145(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	er = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(er+I<<2))) = H
	goto b
}
func Fn11570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b7, b, b8, y, O, aA, b9, i, ca, ag, P, cb, a6, aB, cc, a7 int32
	var cd, Q, e, ce, f, a8, z, a9, A, ba, aC, cf, bb, bc, bd, aD int32
	var be, aE, j, aF, cg, bf, ch, ah, ci, cj, t, ck, ai, aG, cl, B int32
	var R, aH, cm, k, cn, aj, S, co, bg, aI, cp, bh, cq, c, bi, cr int32
	var C, bj, D, bk, aJ, cs, bl, bm, bn, aK, bo, aL, l, aM, ct, cu int32
	var cv, cw, g, cx, h, cy, cz, cA, bp, cB, cC, cD, bq, br, cE, n int32
	var aN, bs, cF, ak, aO, bt, aP, cG, bu, cH, cI, bv, cJ, cK, cL, cM int32
	var E, T, aQ, cN, o, cO, al, U, cP, bw, aR, cQ, bx, cR, F, by int32
	var am, bz, bA, cS, cT, G, V, aS, cU, p, cV, an, W, cW, bB, aT int32
	var cX, bC, cY, X, u, cZ, ao, aU, c0, bD, c1, bE, c2, ap, H, c3 int32
	var Y, c4, v, aV, c5, c6, c7, c8, c9, da, db, dc, dd, aW, de, df int32
	var dg, I, Z, aX, dh, q, di, aq, aa, dj, bF, aY, dk, bG, dl, ar int32
	var aZ, bH, dm, dn, do, dp, bI, dq, as, w, dr, d, bJ, at, ds, a0 int32
	var bK, au, bL, bM, dt, bN, bO, du, dv, av, dw, dx, dy, bP, dz, bQ int32
	var dA, dB, dC, dD, dE, J, ab, a1, dF, r, dG, aw, ac, dH, bR, a2 int32
	var dI, bS, dJ, K, bT, ax, bU, bV, dK, dL, L, ad, a3, dM, s, dN int32
	var ay, ae, dO, bW, a4, dP, bX, dQ, af, x, dR, az, a5, dS, bY, dT int32
	var bZ, dU, b0, dV, N, b1 int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, b2, d4, d5, d6, d7, d8, d9, ea int64
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, b3, b4, ek, el, em, en, eo int64
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, b5, eD int64
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int64
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int64
	var fG, fH, fI, fJ, fK, fL, b6, fM, fN, fO, fP, fQ, fR, fS, fT int64
	_ = dv
	b7 = m.G0
	b = b7 - 320
	m.G0 = b
	b8 = m.G0
	y = b8 - 16
	m.G0 = y
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(b9)+80))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	if i == 0 {
		goto f
	}
	if uint32(i) < uint32(O) {
		goto H
	}
	if i == O {
		goto f
	}
I:
	Fn8634(m, aA, O, i, O, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Q
	if Q != 92 {
		goto K
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	dW = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dW
	ce = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ce
	f = e + 80
	a8 = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+80))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a9 == A {
		ah = a8
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(z)+84))
	cf = Fn11568(m, l1)
	a = m.M
	if cf != 10 {
		goto L
	}
	if aC == -1 {
		goto M
	}
	bb = 1
	bc = bb
	bd = aC + bb
N:
	aD = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(aD) {
		goto O
	}
	aE = 1
y:
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = bd
	j = aE + a9
	*(*int32)(unsafe.Add(a, uint32(z)+80)) = j
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto g
	}
	if uint32(j) < uint32(A) {
		goto P
	}
	if j == A {
		goto g
	}
Q:
	Fn8634(m, aF, A, j, A, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if i == O {
		goto R
	}
	ag = aA + i
	P = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if P <= -1 {
		goto S
	}
	Q = P & 255
h:
	m.G0 = y + 16
	goto J
H:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(aA+i))))
	if ca < -64 {
		goto I
	}
	goto f
T:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	Q = a7<<6 | cd&63 | aB<<18&1835008
	goto h
R:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(y+4)
	Fn8594(m, 16778016, y+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	a6 = cb & 63
	aB = P & 31
	if !(4294967263 < uint32(P)) {
		Q = aB<<6 | a6
		goto h
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	a7 = a6<<6 | cc&63
	if 4294967280 <= uint32(P) {
		goto T
	}
	Q = a7 | aB<<12
	goto h
a:
	m.G0 = b + 320
	return
U:
	Fn8571(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8571(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn8571(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b0 = 0
	dV = m.G0
	N = dV - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 19780880
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b + 256
	b1 = 19778732
	Fn9160(m, b0, N+8, b1, N+12, b1, b0, N, 19780884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	cl = m.G0
	B = cl - 16
	m.G0 = B
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(cm)+80))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	if k == 0 {
		goto i
	}
	if uint32(k) < uint32(R) {
		goto ac
	}
	if k == R {
		goto i
	}
ad:
	Fn8634(m, aH, R, k, R, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if ah != 0 {
		goto ab
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dX
	ci = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cj
	dY = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = dY
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 0 {
		goto af
	}
	aG = 1
z:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10
	goto a
c:
	goto ae
M:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if ba != -1 {
		bc = ba + 1
		bd = aC
		goto N
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if !(2048 <= uint32(aD)) {
		aE = 2
		goto y
	}
	if uint32(aD) < 65536 {
		goto ag
	}
	be = 4
ah:
	aE = be
	goto y
ag:
	be = 3
	goto ah
g:
	if j == A {
		ah = a8
		goto c
	}
	bf = 1
	ch = int32(*(*int8)(unsafe.Add(a, uint32(aF+j))))
	if -1 < ch {
		ah = bf
		goto c
	}
	ah = bf
	goto c
P:
	cg = int32(*(*int8)(unsafe.Add(a, uint32(aF+j))))
	if cg < -64 {
		goto Q
	}
	goto g
af:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = Fn12723(m, t)
	a = m.M
	if ai == 0 {
		goto aa
	}
	if t == 0 {
		aG = ai
		goto z
	}
	base.MemoryCopy(m, ai, ck, t)
	aG = ai
	goto z
ai:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+101)))
	if dC != 0 {
		goto aj
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	dE = m.G0
	J = dE - 16
	m.G0 = J
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(dF)+80))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = r
	if r == 0 {
		goto j
	}
	if uint32(r) < uint32(ab) {
		goto ak
	}
	if r == ab {
		goto j
	}
al:
	Fn8634(m, a1, ab, r, ab, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if c&2097144 == 48 {
		goto ai
	}
	if c&2097150 == 56 {
		goto an
	}
	switch c + -68 {
	case 0, 15, 19, 32, 47, 51:
		goto ao
	default:
	case 12, 44:
		goto ap
	case 17, 49, 52:
		goto aq
	}
ar:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(C)+80))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bj == D {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+84))
	cs = Fn11568(m, l1)
	a = m.M
	if cs != 10 {
		goto as
	}
	if aJ == -1 {
		goto at
	}
	bl = 1
	bm = bl
	bn = aJ + bl
au:
	aK = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(aK) {
		goto av
	}
	aL = 1
A:
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = bm
	*(*int32)(unsafe.Add(a, uint32(C)+84)) = bn
	l = aL + bj
	*(*int32)(unsafe.Add(a, uint32(C)+80)) = l
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 0 {
		goto k
	}
	if uint32(l) < uint32(D) {
		goto aw
	}
	if l == D {
		goto k
	}
ax:
	Fn8634(m, aM, D, l, D, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if k == R {
		goto ay
	}
	aj = aH + k
	S = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if S <= -1 {
		goto az
	}
	c = S & 255
l:
	m.G0 = B + 16
	goto am
ac:
	cn = int32(*(*int8)(unsafe.Add(a, uint32(aH+k))))
	if cn < -64 {
		goto ad
	}
	goto i
aA:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+3)))
	c = bh<<6 | cq&63 | aI<<18&1835008
	goto l
ay:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(B+4)
	Fn8594(m, 16778016, B+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	bg = co & 63
	aI = S & 31
	if !(4294967263 < uint32(S)) {
		c = aI<<6 | bg
		goto l
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	bh = bg<<6 | cp&63
	if 4294967280 <= uint32(S) {
		goto aA
	}
	c = bh | aI<<12
	goto l
ao:
	w = b + 200
	dr = m.G0
	d = dr - 32
	m.G0 = d
	bJ = Fn11568(m, l1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	ds = *(*int32)(unsafe.Add(a, uint32(at)+80))
	a0 = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(a0) {
		goto aB
	}
	au = 1
B:
	bL = au + ds
	if uint32(bL) < uint32(au) {
		goto aC
	}
	bM = *(*int32)(unsafe.Add(a, uint32(at)+88))
	if bM == -1 {
		goto aD
	}
	dt = *(*int32)(unsafe.Add(a, uint32(at)+84))
	bN = Fn11568(m, l1)
	a = m.M
	bO = at + 80
	du = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = du
	fK = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fK
	dv = Fn11569(m, l1)
	a = m.M
	av = bJ + -68
	if 52 <= uint32(av) {
		goto C
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(2392541597564929))>>(uint(base.I64_extend_i32_u(av))%64)))&1 == 0 {
		goto C
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dw
	fL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = fL
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bL
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[82]))))
	*(*uint8)(unsafe.Add(a, uint32(w)+25)) = uint8(dx)
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[83]))))
	*(*uint8)(unsafe.Add(a, uint32(w)+24)) = uint8(dy)
	bP = 1
	dz = base.B2i32(bN == 10)
	if bN == 10 {
		goto aE
	}
	bQ = bM + bP
aF:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = dt + dz
	m.G0 = d + 32
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372011084972033
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	fM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fM
	dA = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dB
	fN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b6
	goto a
aG:
	switch c + -35 {
	case 0, 1, 3, 5, 6, 7, 8, 10, 11, 28, 56, 57, 58, 59, 88, 89, 90, 91:
		H = 1
		goto b
	default:
	}
	ap = 0
	if 128 <= uint32(c) {
		H = ap
		goto b
	}
	if uint32(c+-48) < 10 {
		H = ap
		goto b
	}
	if uint32(c+-65) < 26 {
		H = ap
		goto b
	}
	if uint32(c+-97) < 26 {
		H = ap
		goto b
	}
	H = base.B2i32(c&125 != 60)
b:
	if H != 0 {
		goto aH
	}
	switch c + -60 {
	case 0:
		goto aI
	default:
	case 2:
		goto aJ
	case 5:
		goto aK
	case 6:
		goto aL
	case 37:
		goto aM
	case 38:
		goto aN
	case 42:
		goto aO
	case 50:
		goto aP
	case 54:
		goto aQ
	case 56:
		goto aR
	case 58:
		goto aS
	case 62:
		goto aT
	}
	Y = b + 256
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Y))) = 4294967296
aV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11
	eV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eY
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c5
	goto a
aW:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eR
	c2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c2)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aX:
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	cM = m.G0
	E = cM - 16
	m.G0 = E
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(cN)+80))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = o
	if o == 0 {
		goto m
	}
	if uint32(o) < uint32(T) {
		goto aY
	}
	if o == T {
		goto m
	}
aZ:
	Fn8634(m, aQ, T, o, T, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn12146(m, b+256, l1)
	a = m.M
	en = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = et
	bv = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bv == -1 {
		goto a0
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = bv
	goto a
aq:
	g = b + 256
	cx = m.G0
	h = cx - 32
	m.G0 = h
	cy = Fn11568(m, l1)
	a = m.M
	if cy == 120 {
		goto n
	}
	cz = Fn11568(m, l1)
	a = m.M
	if cz == 117 {
		goto n
	}
	cA = Fn11568(m, l1)
	a = m.M
	if cA == 85 {
		goto n
	}
	Fn8672(m, 19781648, 80, 19781728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bi = 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+101)))
	if cr != bi {
		goto aX
	}
	goto ar
a1:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d2
	cv = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	d3 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = d3
	switch c + -35 {
	case 0, 1, 3, 5, 6, 7, 8, 10, 11, 28, 56, 57, 58, 59, 88, 89, 90, 91:
		goto aW
	default:
		goto aG
	}
d:
	goto a1
at:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if bk != -1 {
		bm = bk + 1
		bn = aJ
		goto au
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	if !(2048 <= uint32(aK)) {
		aL = 2
		goto A
	}
	if uint32(aK) < 65536 {
		goto a2
	}
	bo = 4
a3:
	aL = bo
	goto A
a2:
	bo = 3
	goto a3
k:
	if l == D {
		goto d
	}
	cu = int32(*(*int8)(unsafe.Add(a, uint32(aM+l))))
	if -1 < cu {
		goto d
	}
	goto d
aw:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(aM+l))))
	if ct < -64 {
		goto ax
	}
	goto k
a4:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ea
	bu = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bu == -1 {
		goto a5
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cH
	eb = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(l0))) = bu
	goto a
n:
	bp = Fn11568(m, l1)
	a = m.M
	cB = Fn11569(m, l1)
	a = m.M
	if cB != 0 {
		goto a6
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = cC
	aN = cD
a7:
	bs = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bs
	b2 = *(*int64)(unsafe.Add(a, uint32(aN)+80))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = b2
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bs
	if n != 0 {
		goto a8
	}
	aO = 1
D:
	d4 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = d6
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aO
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = 10
E:
	m.G0 = h + 32
	goto a4
a9:
	Fn12181(m, g, l1, aP)
	a = m.M
	goto E
ba:
	Fn8633(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	if bp == 117 {
		goto bc
	}
	bt = 2
bd:
	if bp == 120 {
		goto be
	}
	aP = bt
bf:
	cG = Fn11568(m, l1)
	a = m.M
	if cG == 123 {
		goto a9
	}
	Fn12180(m, g, l1, aP)
	a = m.M
	goto E
a6:
	Fn11567(m, l1)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+80))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if br != cE {
		goto bb
	}
	n = br
	aN = bq
	goto a7
a8:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = Fn12722(m, n)
	a = m.M
	if ak == 0 {
		goto ba
	}
	if n == 0 {
		aO = ak
		goto D
	}
	base.MemoryCopy(m, ak, cF, n)
	aO = ak
	goto D
bc:
	bt = 1
	goto bd
be:
	aP = 0
	goto bf
a5:
	ei = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ej
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b4
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b4
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	ek = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = el
	cI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	em = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = em
	goto a
a0:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eC
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = b5
	eD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eG
	cK = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cK
	eH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = eH
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b5
	eI = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = eN
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
o:
	bz = am + cL
	if uint32(bz) < uint32(am) {
		goto Z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if bA == -1 {
		goto Y
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+84))
	cT = m.G0
	G = cT - 16
	m.G0 = G
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(cU)+80))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = p
	if p == 0 {
		goto p
	}
	if uint32(p) < uint32(V) {
		goto bg
	}
	if p == V {
		goto p
	}
bh:
	Fn8634(m, aS, V, p, V, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	if uint32(F) < 128 {
		am = bi
		goto o
	}
	if uint32(F) < 2048 {
		am = 2
		goto o
	}
	if uint32(F) < 65536 {
		goto bj
	}
	by = 4
bk:
	am = by
	goto o
m:
	if o == T {
		goto bl
	}
	al = aQ + o
	U = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if U <= -1 {
		goto bm
	}
	F = U & 255
q:
	m.G0 = E + 16
	goto bi
aY:
	cO = int32(*(*int8)(unsafe.Add(a, uint32(aQ+o))))
	if cO < -64 {
		goto aZ
	}
	goto m
bn:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(al)+3)))
	F = bx<<6 | cR&63 | aR<<18&1835008
	goto q
bl:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(E+4)
	Fn8594(m, 16778016, E+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	bw = cP & 63
	aR = U & 31
	if !(4294967263 < uint32(U)) {
		F = aR<<6 | bw
		goto q
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+2)))
	bx = bw<<6 | cQ&63
	if 4294967280 <= uint32(U) {
		goto bn
	}
	F = bx | aR<<12
	goto q
bj:
	by = 3
	goto bk
bo:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		aU = 1
		goto F
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = Fn12723(m, u)
	a = m.M
	if ao == 0 {
		goto X
	}
	if u == 0 {
		aU = ao
		goto F
	}
	base.MemoryCopy(m, ao, cZ, u)
	aU = ao
F:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c0
	eO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = eO
	bD = 1
	c1 = base.B2i32(X == 10)
	if X == 10 {
		goto bp
	}
	bE = bA + bD
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cS + c1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = 32
	goto a
p:
	if p == V {
		goto br
	}
	an = aS + p
	W = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if W <= -1 {
		goto bs
	}
	X = W & 255
r:
	m.G0 = G + 16
	goto bo
bg:
	cV = int32(*(*int8)(unsafe.Add(a, uint32(aS+p))))
	if cV < -64 {
		goto bh
	}
	goto p
bt:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(an)+3)))
	X = bC<<6 | cY&63 | aT<<18&1835008
	goto r
br:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(G+4)
	Fn8594(m, 16778016, G+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	bB = cW & 63
	aT = W & 31
	if !(4294967263 < uint32(W)) {
		X = aT<<6 | bB
		goto r
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	bC = bB<<6 | cX&63
	if 4294967280 <= uint32(W) {
		goto bt
	}
	X = bC | aT<<12
	goto r
bp:
	bE = bD
	goto bq
e:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fJ
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(as)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372019674906625
	goto a
bu:
	bI = 255
	if aZ&bI == bI {
		as = aW
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dq
	fG = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = fG
	as = aZ
	goto e
aJ:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fF
	dp = 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(dp)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372019674906625
	goto a
aI:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	do = 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(do)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372019674906625
	goto a
aL:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fz
	dn = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(dn)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372019674906625
	goto a
aN:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fp
	aW = 4
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if de == df {
		as = aW
		goto e
	}
	dg = m.G0
	I = dg - 16
	m.G0 = I
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(dh)+80))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = q
	if q == 0 {
		goto s
	}
	if uint32(q) < uint32(Z) {
		goto bv
	}
	if q == Z {
		goto s
	}
bw:
	Fn8634(m, aX, Z, q, Z, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fm
	dd = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(dd)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372019674906625
	goto a
aK:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fj
	dc = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(dc)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372019674906625
	goto a
aS:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fg
	db = 1286
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(db)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 11
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aQ:
	fb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fd
	da = 1030
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(da)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 13
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aP:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fa
	c9 = 774
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aR:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e7
	c8 = 518
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(c8)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 9
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aO:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e4
	c7 = 262
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(c7)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 12
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aM:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e1
	c6 = 6
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aH:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eU
	c3 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aU:
	aV = Fn12722(m, v)
	a = m.M
	if aV == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(Y))) = v
	if v == 0 {
		goto by
	}
	base.MemoryCopy(m, aV, c4, v)
by:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = v
	goto aV
bx:
	Fn8633(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	if ar != 123 {
		as = aW
		goto e
	}
	Fn12149(m, b+256, l1, b+40)
	a = m.M
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+260)))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bH == -1 {
		goto bu
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dm
	fq = *(*int64)(unsafe.Add(a, uint32(b)+309))
	*(*int64)(unsafe.Add(a, uint32(l0)+53)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+301))
	*(*int64)(unsafe.Add(a, uint32(l0)+45)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+293))
	*(*int64)(unsafe.Add(a, uint32(l0)+37)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+285))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+277))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+269))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+261))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = fw
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bH
	goto a
s:
	if q == Z {
		goto bA
	}
	aq = aX + q
	aa = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if aa <= -1 {
		goto bB
	}
	ar = aa & 255
t:
	m.G0 = I + 16
	goto bz
bv:
	di = int32(*(*int8)(unsafe.Add(a, uint32(aX+q))))
	if di < -64 {
		goto bw
	}
	goto s
bC:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+3)))
	ar = bG<<6 | dl&63 | aY<<18&1835008
	goto t
bA:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(I+4)
	Fn8594(m, 16778016, I+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	bF = dj & 63
	aY = aa & 31
	if !(4294967263 < uint32(aa)) {
		ar = aY<<6 | bF
		goto t
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	bG = bF<<6 | dk&63
	if 4294967280 <= uint32(aa) {
		goto bC
	}
	ar = bG | aY<<12
	goto t
aB:
	if !(2048 <= uint32(a0)) {
		au = 2
		goto B
	}
	if uint32(a0) < 65536 {
		goto bD
	}
	bK = 4
bE:
	au = bK
	goto B
bD:
	bK = 3
	goto bE
C:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4748))<<32 | base.I64_extend_i32_u(d+20)
	Fn8594(m, 17051014, d+24, 19781156)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn8624(m, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn8624(m, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	bQ = bP
	goto aF
aj:
	Fn12151(m, b+8, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	fP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fS
	dU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dU
	fT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fT
	goto a
u:
	bU = ax + dD
	if uint32(bU) < uint32(ax) {
		goto W
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if bV == -1 {
		goto V
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+84))
	dL = m.G0
	L = dL - 16
	m.G0 = L
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(dM)+80))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = s
	if s == 0 {
		goto v
	}
	if uint32(s) < uint32(ad) {
		goto bF
	}
	if s == ad {
		goto v
	}
bG:
	Fn8634(m, a3, ad, s, ad, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	if 2048 <= uint32(K) {
		goto bI
	}
	ax = 2
	goto u
bJ:
	if 128 <= uint32(K) {
		goto bH
	}
	ax = 1
	goto u
j:
	if r == ab {
		goto bK
	}
	aw = a1 + r
	ac = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	if ac <= -1 {
		goto bL
	}
	K = ac & 255
w:
	m.G0 = J + 16
	goto bJ
ak:
	dG = int32(*(*int8)(unsafe.Add(a, uint32(a1+r))))
	if dG < -64 {
		goto al
	}
	goto j
bM:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+3)))
	K = bS<<6 | dJ&63 | a2<<18&1835008
	goto w
bK:
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(J+4)
	Fn8594(m, 16778016, J+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+1)))
	bR = dH & 63
	a2 = ac & 31
	if !(4294967263 < uint32(ac)) {
		K = a2<<6 | bR
		goto w
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+2)))
	bS = bR<<6 | dI&63
	if 4294967280 <= uint32(ac) {
		goto bM
	}
	K = bS | a2<<12
	goto w
bI:
	if uint32(K) < 65536 {
		goto bN
	}
	bT = 4
bO:
	ax = bT
	goto u
bN:
	bT = 3
	goto bO
bP:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		a5 = 1
		goto G
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = Fn12723(m, x)
	a = m.M
	if az == 0 {
		goto U
	}
	if x == 0 {
		a5 = az
		goto G
	}
	base.MemoryCopy(m, az, dR, x)
	a5 = az
G:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dS
	fO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fO
	bY = 1
	dT = base.B2i32(af == 10)
	if af == 10 {
		goto bQ
	}
	bZ = bV + bY
bR:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dK + dT
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = 32
	goto a
v:
	if s == ad {
		goto bS
	}
	ay = a3 + s
	ae = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if ae <= -1 {
		goto bT
	}
	af = ae & 255
x:
	m.G0 = L + 16
	goto bP
bF:
	dN = int32(*(*int8)(unsafe.Add(a, uint32(a3+s))))
	if dN < -64 {
		goto bG
	}
	goto v
bU:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+3)))
	af = bX<<6 | dQ&63 | a4<<18&1835008
	goto x
bS:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(L+4)
	Fn8594(m, 16778016, L+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	bW = dO & 63
	a4 = ae & 31
	if !(4294967263 < uint32(ae)) {
		af = a4<<6 | bW
		goto x
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	bX = bW<<6 | dP&63
	if 4294967280 <= uint32(ae) {
		goto bU
	}
	af = bX | a4<<12
	goto x
bQ:
	bZ = bY
	goto bR
}
func Fn11666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, b, ai, aj, ak, al, am, O, d, P, o, an, Q, ao, p, ap int32
	var aq, ar, as, at, q, au, av, aw, ax, ay, az, R, e, S, r, aA int32
	var T, aB, s, aC, aD, aE, t, aF, aG, aH, aI, aJ, aK, U, f, V int32
	var u, aL, W, aM, v, aN, aO, aP, aQ, aR, w, aS, aT, aU, aV, aW int32
	var aX, X, g, Y, x, aY, Z, aZ, y, a0, a1, z, h, A, a2, a3 int32
	var B, C, i, a4, j, D, a5, a6, a7, a8, a9, ba, bb, bc, bd, aa int32
	var k, ab, E, be, bf, F, bg, bh, bi, G, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, ac, l, ad, H, bs, bt, I, bu, bv, bw, J, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, ae, n, af, K, bG, bH, L, bI, bJ int32
	var bK, N, bL, bM, bN, bO, bP, bQ, bR, bS, bT, c, ag int32
	var bU, bV, bW, bX, bY int64
	ah = m.G0
	b = ah - 48
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ai {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, 20089932, 5)
	a = m.M
	c = am
a:
	m.G0 = b + 48
	return c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	ae = 1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bG = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, n, 20089959, 11)
	a = m.M
	if bG != 0 {
		c = ae
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bH&128 != 0 {
		goto o
	}
	L = 1
	bI = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, n, 19630311, L)
	a = m.M
	if bI != 0 {
		c = L
		goto a
	}
	bJ = Fn12108(m, b+12, l1)
	a = m.M
	if bJ == 0 {
		goto b
	}
	c = L
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	ac = 1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	bs = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l, 20089953, 6)
	a = m.M
	if bs != 0 {
		c = ac
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bt&128 != 0 {
		goto p
	}
	I = 1
	bu = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l, 19630311, I)
	a = m.M
	if bu != 0 {
		c = I
		goto a
	}
	bv = Fn12108(m, b+12, l1)
	a = m.M
	if bv == 0 {
		goto c
	}
	c = I
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	aa = 1
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	be = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, k, 20089183, 7)
	a = m.M
	if be != 0 {
		c = aa
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bf&128 != 0 {
		goto q
	}
	F = 1
	bg = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, k, 19630311, F)
	a = m.M
	if bg != 0 {
		c = F
		goto a
	}
	bh = Fn12107(m, b+12, l1)
	a = m.M
	if bh == 0 {
		goto d
	}
	c = F
	goto a
k:
	X = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aY = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, g, 20087277, 10)
	a = m.M
	if aY != 0 {
		c = X
		goto a
	}
	Z = l0 + 4
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aZ&128 != 0 {
		goto r
	}
	y = 1
	a0 = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630311, y)
	a = m.M
	if a0 != 0 {
		c = y
		goto a
	}
	a1 = m.G0
	z = 16
	h = a1 - z
	m.G0 = h
	ag = 12
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0 + ag
	A = 3
	a2 = Fn9276(m, l1, 20087277, 10, 20087287, A, l0+z, 4637, 20087290, A, Z, 5020, 20087293, 6, l0+20, 4693, 20087299, A, h+ag, 5021)
	a = m.M
	m.G0 = h + z
	if a2 == 0 {
		goto e
	}
	c = y
	goto a
j:
	U = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aL = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, f, 20089949, 4)
	a = m.M
	if aL != 0 {
		c = U
		goto a
	}
	W = l0 + 4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aM&128 != 0 {
		goto s
	}
	v = 1
	aN = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630311, v)
	a = m.M
	if aN != 0 {
		c = v
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = Fn12105(m, W, aO, aP)
	a = m.M
	if aQ == 0 {
		goto f
	}
	c = v
	goto a
i:
	R = 1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aA = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, e, 20089944, 5)
	a = m.M
	if aA != 0 {
		c = R
		goto a
	}
	T = l0 + 4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if aB&128 != 0 {
		goto t
	}
	s = 1
	aC = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630311, s)
	a = m.M
	if aC != 0 {
		c = s
		goto a
	}
	aD = Fn12104(m, T, l1)
	a = m.M
	if aD == 0 {
		goto g
	}
	c = s
	goto a
h:
	O = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+12))
	an = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, d, 20089937, 7)
	a = m.M
	if an != 0 {
		c = O
		goto a
	}
	Q = l0 + 4
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ao&128 != 0 {
		goto u
	}
	p = 1
	ap = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, p)
	a = m.M
	if ap != 0 {
		c = p
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = Fn12103(m, Q, aq, ar)
	a = m.M
	if as != 0 {
		c = p
		goto a
	}
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, aw, 19775928, 1)
	a = m.M
	c = az
	goto a
u:
	at = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if at != 0 {
		c = O
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 16
	au = Fn12103(m, Q, b+32, 19630584)
	a = m.M
	if au != 0 {
		c = q
		goto a
	}
	av = Fn9216(m, b+32, 19630309, 2)
	a = m.M
	if av != 0 {
		c = q
		goto a
	}
	goto v
g:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, aH, 19775928, 1)
	a = m.M
	c = aK
	goto a
t:
	aE = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, e, 19630312, 2)
	a = m.M
	if aE != 0 {
		c = R
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	aF = Fn12104(m, T, b+32)
	a = m.M
	if aF != 0 {
		c = t
		goto a
	}
	aG = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	if aG != 0 {
		c = t
		goto a
	}
	goto g
f:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	aX = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, aU, 19775928, 1)
	a = m.M
	c = aX
	goto a
s:
	aR = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, f, 19630312, 2)
	a = m.M
	if aR != 0 {
		c = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 16
	aS = Fn12105(m, W, b+32, 19630584)
	a = m.M
	if aS != 0 {
		c = w
		goto a
	}
	aT = Fn9216(m, b+32, 19630309, 2)
	a = m.M
	if aT != 0 {
		c = w
		goto a
	}
	goto f
e:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, ba, 19775928, 1)
	a = m.M
	c = bd
	goto a
r:
	a3 = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630312, 2)
	a = m.M
	if a3 != 0 {
		c = X
		goto a
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	C = 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + C
	i = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + i
	a4 = m.G0
	j = a4 - i
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l0 + C
	D = 3
	a5 = Fn9276(m, b+32, 20087277, 10, 20087287, D, l0+i, 4637, 20087290, D, Z, 5020, 20087293, 6, l0+20, 4693, 20087299, D, j+C, 5021)
	a = m.M
	m.G0 = j + i
	if a5 != 0 {
		c = B
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, a6, 19630309, 2)
	a = m.M
	if a9 != 0 {
		c = B
		goto a
	}
	goto e
d:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	br = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, bo, 19775928, 1)
	a = m.M
	c = br
	goto a
q:
	bi = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, k, 19630312, 2)
	a = m.M
	if bi != 0 {
		c = aa
		goto a
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	bj = Fn12107(m, b+12, b+32)
	a = m.M
	if bj != 0 {
		c = G
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, bk, 19630309, 2)
	a = m.M
	if bn != 0 {
		c = G
		goto a
	}
	goto d
c:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, bC, 19775928, 1)
	a = m.M
	c = bF
	goto a
p:
	bw = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, l, 19630312, 2)
	a = m.M
	if bw != 0 {
		c = ac
		goto a
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	bx = Fn12108(m, b+12, b+32)
	a = m.M
	if bx != 0 {
		c = J
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, by, 19630309, 2)
	a = m.M
	if bB != 0 {
		c = J
		goto a
	}
	goto c
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, bQ, 19775928, 1)
	a = m.M
	c = bT
	goto a
o:
	bK = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, n, 19630312, 2)
	a = m.M
	if bK != 0 {
		c = ae
		goto a
	}
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	bY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 16
	bL = Fn12108(m, b+12, b+32)
	a = m.M
	if bL != 0 {
		c = N
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	bP = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, bM, 19630309, 2)
	a = m.M
	if bP != 0 {
		c = N
		goto a
	}
	goto b
	goto b
}
func Fn12066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var eb, b, ec, bx, ed, aD, ee, by, aE, bz, bA, W, ef, eg, bB, aF int32
	var bC, d, aG, bD, X, aH, Y, bE, bF, Z, eh, bG, K, bH, aI, aa int32
	var ei, bI, bJ, aJ, aK, E, aL, bK, bL, g, aM, ej, ek, aN, ab, el int32
	var bM, F, bN, em, s, en, aO, eo, bO, bP, aP, ep, eq, t, aQ, bQ int32
	var er, bR, aR, es, et, eu, ev, ew, ac, bS, L, bT, ex, u, bU, ad int32
	var ey, ae, bV, ez, v, aS, bW, bX, eA, bY, bZ, aT, aU, eB, eC, eD int32
	var eE, b0, b1, eF, b2, eG, b3, N, b4, eH, w, af, b5, eI, x, aV int32
	var b6, b7, eJ, b8, b9, aW, aX, eK, eL, eM, eN, eO, eP, ag, ca, aY int32
	var eQ, aZ, eR, eS, y, a0, cb, eT, cc, a1, eU, eV, eW, eX, eY, cd int32
	var e, a2, ce, G, a3, ah, cf, cg, ai, eZ, a4, ch, ci, cj, aj, e0 int32
	var ak, i, a5, a6, f, al, e1, e2, e3, a7, e4, e5, z, a8, ck, e6 int32
	var cl, a9, e7, e8, e9, fa, fb, H, fc, fd, fe, cm, cn, co, cp, ff int32
	var cq, l, I, ba, cr, fg, O, fh, fi, cs, fj, bb, J, fk, am, ct int32
	var fl, A, bc, cu, cv, fm, cw, cx, bd, be, fn, fo, fp, fq, cy, cz int32
	var fr, cA, fs, cB, cC, P, ft, B, an, cD, fu, C, bf, cE, cF, fv int32
	var cG, cH, bg, bh, fw, fx, fy, fz, fA, fB, cI, ao, bi, fC, fD, bj int32
	var fE, fF, D, bk, cJ, fG, cK, bl, fH, fI, fJ, fK, fL, cL, fM, cM int32
	var cN, bm, ap, cO, cP, aq, cQ, ar, fN, fO, cR, cS, cT, fP, cU, as int32
	var fQ, fR, cV, fS, cW, at, cX, Q, bn, n, cY, fT, cZ, fU, fV, c0 int32
	var fW, c1, fX, c2, c3, fY, c4, o, R, c5, S, fZ, c6, f0, f1, c7 int32
	var f2, c8, f3, c9, f4, au, da, db, dc, dd, av, f5, f6, de, f7, df int32
	var aw, dg, T, bo, p, dh, f8, di, f9, ga, dj, gb, dk, gc, dl, dm int32
	var gd, dn, q, U, do, V, ge, dp, gf, gg, dq, gh, dr, gi, ds, gj int32
	var ax, dt, du, dv, ay, dw, gk, gl, dx, gm, az, h, bp, bq, c, aA int32
	var dy, dz, br, dA, bs, r, bt, dB, bu, dC, bv, dD, bw, dE, dF, dG int32
	var dH, aB, dI, gn, dJ, dK, dL, dM, j, dN, gp, dO, dP, gq, dQ, dR int32
	var gr, dS, dT, gs, dU, dV, dW, dX, dY, aC, dZ, gt, gu, d0, d1, d2 int32
	var k, d3, gv, gw, d4, gx, gy, d5, gz, gA, d6, gB, gC, d7, gD int32
	var d8, gE, d9, gF, gG, gH, ea, gI, gJ, gK, gL, gM, gN, gO int64
	eb = m.G0
	b = eb - 48
	m.G0 = b
	ec = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ec == -1 {
		goto i
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bx == -1 {
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	d8 = base.I64_extend_i32_u(ed) * base.I64_extend_i32_u(aD)
	if base.I32_wrap_i64(int64(uint64(d8)>>32)) != 0 {
		goto L
	}
	by = base.I32_wrap_i64(d8)
M:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(by) <= uint32(aE) {
		aF = aE
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if aD == 0 {
		goto N
	}
	bA = aD
	W = bz
O:
	ef = *(*int32)(unsafe.Add(a, uint32(W)))
	if ef != 0 {
		eg = *(*int32)(unsafe.Add(a, uint32(W+4)))
		Fn12726(m, eg)
		a = m.M
	}
	bB = bA + -1
	if bB != 0 {
		bA = bB
		W = W + 16
		goto O
	}
N:
	if bx != 0 {
		Fn12726(m, bz)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	aF = aE
j:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bC != 1 {
		goto P
	}
	Fn12068(m, b+8, l2, l3)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto b
	}
	aG = 0
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gE = int64(*(*uint32)(unsafe.Add(a, uint32(X)+8)))
	d9 = base.I64_extend_i32_u(bD) * gE
	if base.I32_wrap_i64(int64(uint64(d9)>>32)) == aG {
		goto Q
	}
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	by = -1
	goto M
i:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aF = ee
	goto j
b:
	gm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gm == -1 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(aF) < uint32(az) {
		goto R
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bp = az << 4
	bq = h + bp
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bC == 0 {
		goto S
	}
	if az == 0 {
		goto a
	}
	aA = bp + -16
	if c == 0 {
		goto T
	}
	if aA&16 == 0 {
		goto U
	}
	bs = h
k:
	if aA == 0 {
		goto a
	}
	r = bs
V:
	bt = r + 8
	dB = *(*int32)(unsafe.Add(a, uint32(bt)))
	if uint32(dB) <= uint32(c) {
		goto W
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	*(*uint8)(unsafe.Add(a, uint32(r+12))) = uint8(bu)
	if c == bu {
		goto X
	}
	dC = *(*int32)(unsafe.Add(a, uint32(r+4)))
	base.MemoryCopy(m, dC, dC+(dB-c), c)
X:
	*(*int32)(unsafe.Add(a, uint32(bt))) = c
W:
	bv = r + 24
	dD = *(*int32)(unsafe.Add(a, uint32(bv)))
	if uint32(dD) <= uint32(c) {
		goto Y
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	*(*uint8)(unsafe.Add(a, uint32(r+28))) = uint8(bw)
	if c == bw {
		goto Z
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r+20)))
	base.MemoryCopy(m, dE, dE+(dD-c), c)
Z:
	*(*int32)(unsafe.Add(a, uint32(bv))) = c
Y:
	dF = r + 32
	if dF != bq {
		r = dF
		goto V
	}
a:
	gD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gD
	gO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gO
	m.G0 = b + 48
	return
d:
	f7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f7 == -1 {
		goto e
	}
	df = 2
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(aw) < uint32(df) {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = df
	bo = 0
aa:
	p = dg + bo
	dh = *(*int32)(unsafe.Add(a, uint32(p+24)))
	f8 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dh != f8 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(p+20)))
	f9 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ga = Fn12675(m, di, f9, dh)
	a = m.M
	if ga != 0 {
		goto l
	}
	dj = p + 28
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	dk = p + 12
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if gb == gc {
		goto ab
	}
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(dl)
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(dl)
ab:
	dm = T + -1
	gd = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if gd == 0 {
		goto ac
	}
	Fn12725(m, di)
	a = m.M
ac:
	if uint32(aw) <= uint32(T+0) {
		dv = dm
		goto ad
	}
	dn = aw - T
	q = p + 32
	U = dm
ae:
	do = *(*int32)(unsafe.Add(a, uint32(q+8)))
	V = dg + U<<4
	ge = *(*int32)(unsafe.Add(a, uint32(V+-8)))
	if do != ge {
		goto m
	}
	dp = *(*int32)(unsafe.Add(a, uint32(q+4)))
	gf = *(*int32)(unsafe.Add(a, uint32(V+-12)))
	gg = Fn12675(m, dp, gf, do)
	a = m.M
	if gg != 0 {
		goto m
	}
	dq = q + 12
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	dr = V + -4
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if gh == gi {
		goto af
	}
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(ds)
af:
	gj = *(*int32)(unsafe.Add(a, uint32(q)))
	if gj == 0 {
		ax = U
		goto n
	}
	Fn12725(m, dp)
	a = m.M
	ax = U
n:
	dt = dn + -1
	if dt != 0 {
		dn = dt
		q = q + 16
		U = ax
		goto ae
	}
	dv = ax
ad:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = dv
e:
	if K == 0 {
		goto ag
	}
	ay = aa
	dw = K
ah:
	gk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if gk != 0 {
		gl = *(*int32)(unsafe.Add(a, uint32(ay+4)))
		Fn12726(m, gl)
		a = m.M
	}
	dx = dw + -1
	if dx != 0 {
		ay = ay + 16
		dw = dx
		goto ah
	}
ag:
	if ei == 0 {
		goto b
	}
	Fn12726(m, aa)
	a = m.M
	goto b
ai:
	dd = bJ
	av = aJ
aj:
	f5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if f5 != 0 {
		f6 = *(*int32)(unsafe.Add(a, uint32(av+4)))
		Fn12726(m, f6)
		a = m.M
	}
	de = dd + -16
	if de != 0 {
		dd = de
		av = av + 16
		goto aj
	}
	goto d
P:
	Fn12068(m, b+16, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto b
	}
	a2 = 0
	ce = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(G)+8)))
	ea = base.I64_extend_i32_u(ce) * gH
	if base.I32_wrap_i64(int64(uint64(ea)>>32)) == a2 {
		goto ak
	}
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	aH = base.I32_wrap_i64(d9)
	Y = aH << 4
	if 268435455 < uint32(aH) {
		Z = aG
		goto o
	}
	if 2147483644 < uint32(Y) {
		Z = aG
		goto o
	}
	bE = 0
	if Y == bE {
		bG = 4
		K = bD
		bH = bE
		goto p
	}
	bF = Fn12723(m, Y)
	a = m.M
	if bF != 0 {
		goto al
	}
	Z = 4
o:
	if Z == 0 {
		goto am
	}
	Fn8571(m, Z, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bG
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aI
	if bI == aI {
		goto d
	}
	bJ = bI << 4
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if K == 0 {
		goto ai
	}
	aK = aa + K<<4
	E = aJ
	aL = 0
an:
	bK = 1
	bL = E + 16
	g = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(E)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	aN = aa
ao:
	if aL == 0 {
		goto ap
	}
	ab = aN
aq:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ab+12))))
	if el != 0 {
		L = ab
		goto q
	}
	bM = ab + 16
	if bM != aK {
		ab = bM
		goto aq
	}
r:
	if ej != 0 {
		Fn12726(m, aM)
		a = m.M
	}
	if bL != aJ+bJ {
		E = bL
		aL = aL + bK
		goto an
	}
	goto d
al:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bG = bF
	K = eh
	bH = aH
	goto p
am:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8571(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn8571(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bT = L + 16
	ex = *(*int32)(unsafe.Add(a, uint32(L)+8))
	u = ex + g
	if u <= -1 {
		goto at
	}
	if u != 0 {
		goto au
	}
	ad = 1
av:
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if uint32(u) < uint32(g) {
		goto aw
	}
	if g == 0 {
		goto s
	}
	if g == 0 {
		goto s
	}
	base.MemoryCopy(m, ad, aM, g)
s:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	b3 = u
	N = g
	b4 = ad
ax:
	eH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	w = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(w) <= uint32(b3-N) {
		goto ay
	}
	af = b + 32
	b5 = 1
	eI = m.G0
	x = eI - 16
	m.G0 = x
	aV = w + N
	if uint32(w) <= uint32(aV) {
		goto az
	}
	b6 = 0
	Fn8633(m, b6, b6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	F = aN
aA:
	bN = F + 12
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if em != 0 {
		L = F
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if s != 0 {
		goto aB
	}
	bO = 1
	bP = 0
aC:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	if aP != ep {
		goto t
	}
	eq = m.G0
	t = eq - 16
	m.G0 = t
	aQ = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = bQ << 1
	if uint32(aQ) < uint32(bR) {
		goto aD
	}
	aR = aQ
aE:
	Fn12063(m, t+aQ, bQ, er, aR, 4, 16)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if es != 1 {
		goto aF
	}
	et = *(*int32)(unsafe.Add(a, uint32(t)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, et, eu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	en = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aO = Fn12723(m, s)
	a = m.M
	if aO == 0 {
		goto ar
	}
	if s == 0 {
		goto aG
	}
	base.MemoryCopy(m, aO, en, s)
aG:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	bO = aO
	bP = eo
	goto aC
t:
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = ew + aP<<4
	*(*uint8)(unsafe.Add(a, uint32(ac)+12)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(ac))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP + 1
	bS = F + 16
	if bS != aK {
		F = bS
		goto aA
	}
	goto r
aD:
	aR = bR
	goto aE
aF:
	ev = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ev
	m.G0 = t + 16
	goto t
au:
	bU = Fn12723(m, u)
	a = m.M
	if bU == 0 {
		goto as
	}
	ad = bU
	goto av
u:
	if ek&bK != 0 {
		goto aH
	}
	eQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(eQ)
aH:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ != eR {
		goto v
	}
	eS = m.G0
	y = eS - 16
	m.G0 = y
	a0 = 4
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = cb << 1
	if uint32(a0) < uint32(cc) {
		goto aI
	}
	a1 = a0
aJ:
	Fn12063(m, y+a0, cb, eT, a1, 4, 16)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eU != 1 {
		goto aK
	}
	eV = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8633(m, eV, eW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ae = b + 32
	bV = 1
	ez = m.G0
	v = ez - 16
	m.G0 = v
	aS = g + 0
	if uint32(g) <= uint32(aS) {
		goto aL
	}
	bW = 0
	Fn8633(m, bW, bW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if g == 0 {
		goto aN
	}
	base.MemoryCopy(m, b1+b0, aM, g)
aN:
	b2 = b0 + g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b2
	if eF != 1 {
		goto u
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b3 = eG
	N = b2
	b4 = b1
	goto ax
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	eA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bY = 8
	bZ = bX << 1
	if uint32(aS) < uint32(bZ) {
		goto aO
	}
	aT = aS
aP:
	if uint32(aT) < uint32(bY) {
		goto aQ
	}
	aU = aT
aR:
	Fn12063(m, v+4, bX, eA, aU, bV, bV)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eB != 1 {
		goto aS
	}
	eC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, eC, eD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	aT = bZ
	goto aP
aQ:
	aU = bY
	goto aR
aS:
	eE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aU
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = eE
	m.G0 = v + 16
	goto aM
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY + w
	goto u
w:
	if w == 0 {
		aY = ag
		goto f
	}
	base.MemoryCopy(m, ca+ag, eH, w)
	aY = ag
	goto f
ay:
	if w == 0 {
		aY = N
		goto f
	}
	ag = N
	ca = b4
	goto w
aT:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ag = eP
	ca = eO
	goto w
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	eJ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	b8 = 8
	b9 = b7 << 1
	if uint32(aV) < uint32(b9) {
		goto aU
	}
	aW = aV
aV:
	if uint32(aW) < uint32(b8) {
		goto aW
	}
	aX = aW
aX:
	Fn12063(m, x+4, b7, eJ, aX, b5, b5)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if eK != 1 {
		goto aY
	}
	eL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn8633(m, eL, eM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	aW = b9
	goto aV
aW:
	aX = b8
	goto aX
aY:
	eN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(af))) = aX
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = eN
	m.G0 = x + 16
	goto aT
v:
	eY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = eY + aZ<<4
	gF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(cd))) = gG
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ + 1
	if bT != aK {
		aN = bT
		goto ao
	}
	goto r
aI:
	a1 = cc
	goto aJ
aK:
	eX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = eX
	m.G0 = y + 16
	goto v
ak:
	a3 = base.I32_wrap_i64(ea)
	ah = a3 << 4
	if 268435455 < uint32(a3) {
		ai = a2
		goto x
	}
	if 2147483644 < uint32(ah) {
		ai = a2
		goto x
	}
	cf = 0
	if ah == cf {
		a4 = ce
		ch = 4
		ci = cf
		goto y
	}
	cg = Fn12723(m, ah)
	a = m.M
	if cg != 0 {
		goto aZ
	}
	ai = 4
x:
	if ai == 0 {
		goto a0
	}
	Fn8571(m, ai, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cj
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ch
	e0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	ak = aj + a4<<4
	if a4 == cj {
		aq = aj
		goto z
	}
	i = aj
	a5 = 0
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a6 == -1 {
		goto a1
	}
	f = *(*int32)(unsafe.Add(a, uint32(i+8)))
	al = *(*int32)(unsafe.Add(a, uint32(i+4)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+12))))
	if e1&1 != 0 {
		goto a2
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+15))))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(e2)
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(i+13))))
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(e3)
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a7 != e4 {
		goto B
	}
	e5 = m.G0
	z = e5 - 16
	m.G0 = z
	a8 = 4
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = ck << 1
	if uint32(a8) < uint32(cl) {
		goto a3
	}
	a9 = a8
a4:
	Fn12063(m, z+a8, ck, e6, a9, 4, 16)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if e7 != 1 {
		goto a5
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn8633(m, e8, e9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = eZ
	ch = cg
	ci = a3
	goto y
a0:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if e0 != 0 {
		Fn12726(m, aj)
		a = m.M
	}
	cS = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = cT
	if cS == cT {
		goto a6
	}
	fP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cU = cS
	as = fP
a7:
	fQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if fQ != 0 {
		fR = *(*int32)(unsafe.Add(a, uint32(as+4)))
		Fn12726(m, fR)
		a = m.M
	}
	cV = cU + -1
	if cV != 0 {
		cU = cV
		as = as + 16
		goto a7
	}
a6:
	fS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fS == -1 {
		goto b
	}
	cW = 2
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(at) < uint32(cW) {
		goto C
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Q = cW
	bn = 0
a8:
	n = cX + bn
	cY = *(*int32)(unsafe.Add(a, uint32(n+24)))
	fT = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cY != fT {
		goto D
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n+20)))
	fU = *(*int32)(unsafe.Add(a, uint32(n+4)))
	fV = Fn12675(m, cZ, fU, cY)
	a = m.M
	if fV != 0 {
		goto D
	}
	c0 = n + 28
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	c1 = n + 12
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if fW == fX {
		goto a9
	}
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(c2)
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(c2)
a9:
	c3 = Q + -1
	fY = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if fY == 0 {
		goto ba
	}
	Fn12725(m, cZ)
	a = m.M
ba:
	if uint32(at) <= uint32(Q+0) {
		dc = c3
		goto bb
	}
	c4 = at - Q
	o = n + 32
	R = c3
bc:
	c5 = *(*int32)(unsafe.Add(a, uint32(o+8)))
	S = cX + R<<4
	fZ = *(*int32)(unsafe.Add(a, uint32(S+-8)))
	if c5 != fZ {
		goto E
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	f0 = *(*int32)(unsafe.Add(a, uint32(S+-12)))
	f1 = Fn12675(m, c6, f0, c5)
	a = m.M
	if f1 != 0 {
		goto E
	}
	c7 = o + 12
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	c8 = S + -4
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if f2 == f3 {
		goto bd
	}
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(c9)
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(c9)
bd:
	f4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if f4 == 0 {
		au = R
		goto F
	}
	Fn12725(m, c6)
	a = m.M
	au = R
F:
	da = c4 + -1
	if da != 0 {
		c4 = da
		o = o + 16
		R = au
		goto bc
	}
	dc = au
bb:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = dc
C:
	goto b
z:
	if ak == aq {
		goto c
	}
	cQ = int32(uint32(ak-aq) >> 4)
	ar = aq
be:
	fN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if fN != 0 {
		fO = *(*int32)(unsafe.Add(a, uint32(ar+4)))
		Fn12726(m, fO)
		a = m.M
	}
	cR = cQ + -1
	if cR != 0 {
		cQ = cR
		ar = ar + 16
		goto be
	}
	goto c
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if cn == 0 {
		cO = a5
		goto G
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	cq = ff + f
	if cq < co {
		bm = a5
		ap = co
		goto g
	}
	l = cq
	I = cp + 24
	ba = cn<<4 + -16
bf:
	if l != 0 {
		goto bg
	}
	J = 1
bh:
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(fk)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if uint32(l) < uint32(f) {
		goto bi
	}
	if f == 0 {
		goto H
	}
	if f == 0 {
		goto H
	}
	base.MemoryCopy(m, J, al, f)
H:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	cB = l
	cC = J
	P = f
bj:
	ft = *(*int32)(unsafe.Add(a, uint32(I+-20)))
	B = *(*int32)(unsafe.Add(a, uint32(I+-16)))
	if uint32(B) <= uint32(cB-P) {
		goto bk
	}
	an = b + 32
	cD = 1
	fu = m.G0
	C = fu - 16
	m.G0 = C
	bf = B + P
	if uint32(B) <= uint32(bf) {
		goto bl
	}
	cE = 0
	Fn8633(m, cE, cE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	aq = i + 16
	goto z
B:
	fb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = fb + a7<<4
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+12)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*uint16)(unsafe.Add(a, uint32(H)+13)) = uint16(fd)
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	*(*uint8)(unsafe.Add(a, uint32(H)+15)) = uint8(fe)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a7 + 1
	cm = i + 16
	if cm != ak {
		i = cm
		goto A
	}
	goto c
a3:
	a9 = cl
	goto a4
a5:
	fa = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fa
	m.G0 = z + 16
	goto B
G:
	if a6 != 0 {
		Fn12726(m, al)
		a = m.M
	}
	cP = i + 16
	if cP != ak {
		i = cP
		a5 = cO
		goto A
	}
	goto c
g:
	if ap == 0 {
		goto bm
	}
	Fn8571(m, ap, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	bm = J
	ap = cM
	goto g
bg:
	cr = 1
	fg = m.G0
	O = fg - 16
	m.G0 = O
	if uint32(cr) <= uint32(l) {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0
	fh = Fn12730(m, O+12, 4, l)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if fh != 0 {
		goto bp
	}
	cs = fi
bq:
	bb = cs
br:
	m.G0 = O + 16
	if bb != 0 {
		J = bb
		goto bh
	}
	bm = l
	ap = cr
	goto g
bo:
	fj = Fn12722(m, l)
	a = m.M
	bb = fj
	goto br
bp:
	cs = 0
	goto bq
I:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(I+-12))))
	if fC != 0 {
		goto bs
	}
	fD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(fD)
bs:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	if bj != fE {
		goto J
	}
	fF = m.G0
	D = fF - 16
	m.G0 = D
	bk = 4
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	fG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cK = cJ << 1
	if uint32(bk) < uint32(cK) {
		goto bt
	}
	bl = bk
bu:
	Fn12063(m, D+bk, cJ, fG, bl, 4, 16)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if fH != 1 {
		goto bv
	}
	fI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn8633(m, fI, fJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	am = b + 32
	ct = 1
	fl = m.G0
	A = fl - 16
	m.G0 = A
	bc = f + 0
	if uint32(f) <= uint32(bc) {
		goto bw
	}
	cu = 0
	Fn8633(m, cu, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if f == 0 {
		goto by
	}
	base.MemoryCopy(m, cz+cy, al, f)
by:
	cA = cy + f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cA
	if fr != 1 {
		goto I
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cB = fs
	cC = cz
	P = cA
	goto bj
bw:
	cv = *(*int32)(unsafe.Add(a, uint32(am)))
	fm = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cw = 8
	cx = cv << 1
	if uint32(bc) < uint32(cx) {
		goto bz
	}
	bd = bc
bA:
	if uint32(bd) < uint32(cw) {
		goto bB
	}
	be = bd
bC:
	Fn12063(m, A+4, cv, fm, be, ct, ct)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if fn != 1 {
		goto bD
	}
	fo = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn8633(m, fo, fp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	bd = cx
	goto bA
bB:
	be = cw
	goto bC
bD:
	fq = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(am))) = be
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = fq
	m.G0 = A + 16
	goto bx
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bi + B
	goto I
K:
	if B == 0 {
		bi = ao
		goto h
	}
	base.MemoryCopy(m, cI+ao, ft, B)
	bi = ao
	goto h
bk:
	if B == 0 {
		bi = P
		goto h
	}
	cI = cC
	ao = P
	goto K
bE:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cI = fA
	ao = fB
	goto K
bl:
	cF = *(*int32)(unsafe.Add(a, uint32(an)))
	fv = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cG = 8
	cH = cF << 1
	if uint32(bf) < uint32(cH) {
		goto bF
	}
	bg = bf
bG:
	if uint32(bg) < uint32(cG) {
		goto bH
	}
	bh = bg
bI:
	Fn12063(m, C+4, cF, fv, bh, cD, cD)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if fw != 1 {
		goto bJ
	}
	fx = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn8633(m, fx, fy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	bg = cH
	goto bG
bH:
	bh = cG
	goto bI
bJ:
	fz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(an))) = bh
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fz
	m.G0 = C + 16
	goto bE
J:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cL = fL + bj<<4
	gI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(cL)+8)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(cL))) = gJ
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bj + 1
	if ba == 0 {
		cO = J
		goto G
	}
	fM = *(*int32)(unsafe.Add(a, uint32(I)))
	cM = 0
	cN = fM + f
	if cM <= cN {
		l = cN
		I = I + 16
		ba = ba + -16
		goto bf
	}
	goto bn
bt:
	bl = cK
	goto bu
bv:
	fK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = fK
	m.G0 = D + 16
	goto J
bm:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	db = bn + 16
	if at<<4+-16 != db {
		Q = Q + 1
		bn = db
		goto a8
	}
	goto C
E:
	gK = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(S))) = gL
	au = R + 1
	goto F
l:
	du = bo + 16
	if aw<<4+-16 != du {
		T = T + 1
		bo = du
		goto aa
	}
	goto e
m:
	gM = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(V))) = gN
	ax = U + 1
	goto n
R:
	Fn8594(m, 19778837, 137, 19778908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if az == 0 {
		goto a
	}
	dW = bp + -16
	dX = (int32(uint32(dW)>>4) + 1) & 3
	if dX == 0 {
		d2 = h
		goto bK
	}
	dY = dX << 4
	aC = h
bL:
	dZ = aC + 8
	gt = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if uint32(gt) <= uint32(c) {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = c
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+12))) = uint8(gu)
bM:
	d0 = aC + 16
	d1 = dY + -16
	if d1 != 0 {
		dY = d1
		aC = d0
		goto bL
	}
	d2 = d0
bK:
	if uint32(dW) < 48 {
		goto a
	}
	k = d2
bN:
	d3 = k + 8
	gv = *(*int32)(unsafe.Add(a, uint32(d3)))
	if uint32(gv) <= uint32(c) {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = c
	gw = 0
	*(*uint8)(unsafe.Add(a, uint32(k+12))) = uint8(gw)
bO:
	d4 = k + 24
	gx = *(*int32)(unsafe.Add(a, uint32(d4)))
	if uint32(gx) <= uint32(c) {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = c
	gy = 0
	*(*uint8)(unsafe.Add(a, uint32(k+28))) = uint8(gy)
bP:
	d5 = k + 40
	gz = *(*int32)(unsafe.Add(a, uint32(d5)))
	if uint32(gz) <= uint32(c) {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = c
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(k+44))) = uint8(gA)
bQ:
	d6 = k + 56
	gB = *(*int32)(unsafe.Add(a, uint32(d6)))
	if uint32(gB) <= uint32(c) {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = c
	gC = 0
	*(*uint8)(unsafe.Add(a, uint32(k+60))) = uint8(gC)
bR:
	d7 = k + 64
	if d7 != bq {
		k = d7
		goto bN
	}
	goto a
T:
	dG = (int32(uint32(aA)>>4) + 1) & 3
	if dG == 0 {
		dM = h
		goto bS
	}
	dH = dG << 4
	aB = h
bT:
	dI = aB + 8
	gn = *(*int32)(unsafe.Add(a, uint32(dI)))
	if gn == 0 {
		goto bU
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	*(*uint8)(unsafe.Add(a, uint32(aB+12))) = uint8(dJ)
bU:
	dK = aB + 16
	dL = dH + -16
	if dL != 0 {
		dH = dL
		aB = dK
		goto bT
	}
	dM = dK
bS:
	if uint32(aA) < 48 {
		goto a
	}
	j = dM
bV:
	dN = j + 8
	gp = *(*int32)(unsafe.Add(a, uint32(dN)))
	if gp == 0 {
		goto bW
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO
	*(*uint8)(unsafe.Add(a, uint32(j+12))) = uint8(dO)
bW:
	dP = j + 24
	gq = *(*int32)(unsafe.Add(a, uint32(dP)))
	if gq == 0 {
		goto bX
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	*(*uint8)(unsafe.Add(a, uint32(j+28))) = uint8(dQ)
bX:
	dR = j + 40
	gr = *(*int32)(unsafe.Add(a, uint32(dR)))
	if gr == 0 {
		goto bY
	}
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	*(*uint8)(unsafe.Add(a, uint32(j+44))) = uint8(dS)
bY:
	dT = j + 56
	gs = *(*int32)(unsafe.Add(a, uint32(dT)))
	if gs == 0 {
		goto bZ
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	*(*uint8)(unsafe.Add(a, uint32(j+60))) = uint8(dU)
bZ:
	dV = j + 64
	if dV != bq {
		j = dV
		goto bV
	}
	goto a
U:
	dy = h + 16
	dz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(dz) <= uint32(c) {
		bs = dy
		goto k
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = br
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(br)
	if c == br {
		goto b0
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	base.MemoryCopy(m, dA, dA+(dz-c), c)
b0:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	bs = dy
	goto k
}
func Fn12107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, b, f, s, t, u, v, i, j, w, x, y, k, c, z int32
	var e, A, l, n, o, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, p, P, Q, R, S, g, q, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, d int32
	var ak, al int64
	h = 0
	r = m.G0
	b = r - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 20089183, 7)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	i = 8
	j = 4
	w = Fn8678(m, b+i, 20089190, 5, f+j, 4637)
	a = m.M
	x = Fn8678(m, w, 20110390, j, f+i, 5022)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if y == h {
		goto b
	}
	d = 1
a:
	m.G0 = b + 48
	return d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if z&128 != 0 {
		goto c
	}
	e = 1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	l = k & e
	if l != 0 {
		goto d
	}
	n = 19630303
e:
	if l != 0 {
		goto f
	}
	o = 3
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, n, o)
	a = m.M
	if D != 0 {
		d = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 20087299, 3)
	a = m.M
	if H != 0 {
		d = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 19776222, 2)
	a = m.M
	if L != 0 {
		d = e
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	O = Fn11666(m, N, c)
	a = m.M
	if O != 0 {
		d = e
		goto a
	}
h:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ab&128 != 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19630533, 2)
	a = m.M
	d = af
	goto a
c:
	p = 1
	if k&p != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, P, 19630306, 3)
	a = m.M
	if S != 0 {
		d = p
		goto a
	}
j:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	ak = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	q = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	T = Fn9216(m, q, 20087299, 3)
	a = m.M
	if T != 0 {
		d = g
		goto a
	}
	U = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if U != 0 {
		d = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	W = Fn11666(m, V, b+32)
	a = m.M
	if W != 0 {
		d = g
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 19630309, 2)
	a = m.M
	if aa == 0 {
		goto h
	}
	d = 1
	goto a
d:
	n = 19774836
	goto e
f:
	o = 2
	goto g
i:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, 19774971, 1)
	a = m.M
	d = aj
	goto a
}
func Fn12108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, i, f, g, j, u, v, w, k, x, l, y, z, A, B int32
	var n, C, D, E, F, G, H, c, o, e, p, q, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, d, r, h, V, W, X, Y, s int32
	var Z, aa, ab, ac int64
	t = m.G0
	b = t - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(i+8)))
	g = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 20106744, j)
	a = m.M
	if f != 0 {
		if k != 0 {
			c = j
		} else {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
			if x&128 == 0 {
				H = Fn11666(m, g, l1)
				a = m.M
				c = H
			} else {
				l = 1
				y = *(*int32)(unsafe.Add(a, uint32(l1)))
				z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19775650, l)
				a = m.M
				if B != 0 {
					c = l
				} else {
					Z = *(*int64)(unsafe.Add(a, uint32(l1)))
					n = 1
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(n)
					*(*int64)(unsafe.Add(a, uint32(b))) = Z
					*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
					aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
					*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
					C = Fn11666(m, g, b+16)
					a = m.M
					if C != 0 {
						c = n
					} else {
						D = *(*int32)(unsafe.Add(a, uint32(b)+16))
						E = *(*int32)(unsafe.Add(a, uint32(b)+20))
						F = *(*int32)(unsafe.Add(a, uint32(E)+12))
						G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 19630309, 2)
						a = m.M
						c = G
					}
				}
			}
		}
		if f == 1 {
			h = c
		} else {
			o = 28
			e = g + o
			p = f*o + -28
			q = c
			for {
				if q&1 == 0 {
					I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
					if I&128 == 0 {
						L = *(*int32)(unsafe.Add(a, uint32(l1)))
						N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
						O = *(*int32)(unsafe.Add(a, uint32(N)+12))
						P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 19774836, 2)
						a = m.M
						if P != 0 {
							d = 1
						} else {
							Q = Fn11666(m, e, l1)
							a = m.M
							d = Q
						}
					} else {
						ab = *(*int64)(unsafe.Add(a, uint32(l1)))
						J = 1
						*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(J)
						*(*int64)(unsafe.Add(a, uint32(b))) = ab
						*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
						ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
						*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
						*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
						*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
						K = Fn11666(m, e, b+16)
						a = m.M
						if K == 0 {
							R = *(*int32)(unsafe.Add(a, uint32(b)+16))
							S = *(*int32)(unsafe.Add(a, uint32(b)+20))
							T = *(*int32)(unsafe.Add(a, uint32(S)+12))
							U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19630309, 2)
							a = m.M
							d = U
						} else {
							d = 1
						}
					}
				} else {
					d = 1
				}
				r = p + -28
				if r != 0 {
					e = e + 28
					p = r
					q = d
					continue
				}
				break
				break
			}
			h = d
		}
	} else {
		h = k
	}
	if h != 0 {
		s = 1
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(l1)))
		W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		X = *(*int32)(unsafe.Add(a, uint32(W)+12))
		Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, V, 20106745, 1)
		a = m.M
		s = Y
	}
	m.G0 = b + 32
	return s
}
