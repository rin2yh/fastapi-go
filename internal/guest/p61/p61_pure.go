//go:build !arm64 && !amd64

package p61

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p60"
	"unsafe"
)

func Fn391(m *base.Module, l0 int32) int32 {
	a := m.M
	var ds, u, an, ao, n, v, ap, aq, dt, ar, as, at, au, du, dv, c int32
	var dw, av, aw, o, w, ax, ay, dx, az, aA, aB, aC, dy, dz, aD, p int32
	var dA, dB, dC, C, dD, aE, dE, aF, j, aG, aH, q, x, aI, aJ, dF int32
	var aK, aL, aM, aN, dG, dH, aO, aP, D, dI, dJ, dK, E, dL, aQ, dM int32
	var aR, aS, aT, dN, dO, aU, aV, dP, dQ, dR, F, dS, aW, dT, aX, G int32
	var aY, aZ, r, y, a0, a1, dU, a2, a3, a4, a5, dV, dW, a6, a7, H int32
	var dX, dY, dZ, I, d0, a8, d1, a9, J, d2, ba, d3, d4, d5, K, d6 int32
	var bb, d7, bc, L, bd, d8, be, d9, bf, z, ea, eb, bg, ec, ed, bh int32
	var bi, ee, bj, ef, N, bk, bl, bm, bn, eg, bo, eh, bp, ei, bq, ej int32
	var br, ek, el, em, O, en, bs, eo, bt, bu, bv, bw, ep, eq, er, P int32
	var es, bx, et, by, bz, bA, eu, ev, ew, Q, ex, bB, ey, bC, bD, s int32
	var bE, bF, ez, A, eA, eB, bG, R, eC, bH, eD, eE, t, bI, S, T int32
	var bJ, eF, B, eG, eH, eI, bK, bL, eJ, eK, bM, eL, eM, eN, U, eO int32
	var bN, eP, bO, bP, eQ, bQ, eR, eS, eT, V, eU, bR, eV, bS, k, bT int32
	var eW, eX, bU, bV, eY, bW, eZ, W, bX, bY, bZ, b0, e0, b1, e1, b2 int32
	var e2, b3, e3, b4, e4, e5, e6, X, e7, b5, e8, b6, b7, b8, b9, e9 int32
	var fa, fb, ca, cb, cc, fc, cd, Y, ce, fd, fe, cf, ff, fg, fh, Z int32
	var fi, cg, fj, ch, l, ci, cj, fk, fl, fm, ck, cl, cm, fn, cn, aa int32
	var co, fo, cp, fp, fq, cq, cr, fr, cs, fs, ab, ct, cu, cv, cw, ft int32
	var cx, fu, cy, fv, cz, cA, fw, cB, fx, cC, cD, fy, cE, fz, fA, cF int32
	var fB, fC, fD, ac, fE, cG, fF, cH, cI, cJ, cK, fG, fH, cL, fI, cM int32
	var ad, cN, fJ, fK, fL, ae, fM, fN, fO, cO, fP, fQ, fR, af, fS, fT int32
	var d, cP, fU, cQ, fV, fW, fX, f, fY, cR, fZ, cS, f0, cT, f1, cU int32
	var f2, f3, f4, ag, f5, cV, f6, cW, cX, cY, cZ, f7, f8, c0, f9, c1 int32
	var ah, c2, ga, gb, gc, ai, gd, ge, gf, c3, gg, gh, gi, aj, gj, gk int32
	var e, c4, gl, c5, gm, gn, gp, g, gq, c6, gr, c7, gs, c8, gt, c9 int32
	var gu, gv, gw, ak, gx, da, gy, db, dc, dd, de, gz, gA, gB, al, gC int32
	var df, gD, dg, dh, di, gE, gF, dj, gG, h, gH, dk, gI, dl, gJ, dm int32
	var gK, dn, am, gL, i, gM, do, gN, dp, gO, dq, b, dr, gP int32
	_, _, _, _, _ = eg, eC, eJ, e0, ft
	ds = m.G0
	u = ds - 16
	m.G0 = u
	an = l0 + 88
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao + 1
	if ao == 4000 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if n != 0 {
		goto L
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dv != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dw = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if dw == 0 {
		goto t
	}
	av = l0 + 88
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + 1
	if aw == 4000 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	if o != 0 {
		goto M
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	du = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, du, 16915269)
	a = m.M
	goto s
L:
	v = m.G0
	ap = *(*int32)(unsafe.Add(a, uint32(n+788)))
	aq = 8192
	if uint32(ap+aq) < uint32(v) {
		au = 0
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if dt != 0 {
		as = 1
		at = ap
		goto O
	}
	Fn3722(m, n)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(n+788)))
	as = base.B2i32(uint32(v) <= uint32(ar+aq))
	at = ar
O:
	au = as & base.B2i32(uint32(at+-16384) <= uint32(v))
N:
	m.G0 = v
	if au == 0 {
		goto s
	}
	goto r
c:
	dr = l0 + 88
	gP = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = gP + -1
	m.G0 = u + 16
	return b
a:
	b = 0
	goto c
t:
	cF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cF != fB {
		ac = cF
		goto P
	}
	fC = Fn64(m, l0)
	a = m.M
	if fC < 0 {
		goto Q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = fD
P:
	fE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cG = *(*int32)(unsafe.Add(a, uint32(fE+ac<<2)))
	fF = *(*int32)(unsafe.Add(a, uint32(cG)))
	if fF != 16 {
		cH = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac + 1
	cH = cG
R:
	cI = cH
S:
	if cI == 0 {
		goto h
	}
	cJ = l0 + 88
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK + 1
	if cK == 4000 {
		goto T
	}
	fG = Fn4805(m)
	a = m.M
	fH = Fn3721(m, fG, 1)
	a = m.M
	if fH == 0 {
		goto U
	}
T:
	Fn95(m, l0)
	a = m.M
U:
	cL = 0
	fI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fI != 0 {
		d = cL
		goto d
	}
	cM = l0 + 8
	ad = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = Fn395(m, l0)
	a = m.M
	if cN == 0 {
		goto v
	}
	fJ = Fn70(m, l0, 12)
	a = m.M
	if fJ == 0 {
		goto v
	}
	fK = Fn70(m, l0, 57)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fL == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
i:
	d = 0
d:
	cP = l0 + 88
	fU = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = fU + -1
	if d == 0 {
		goto h
	}
	cQ = Fn380(m, l0)
	a = m.M
	if cQ == 0 {
		goto h
	}
	fV = Fn398(m, l0)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fW == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
w:
	dz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dz != 0 {
		goto b
	}
	aD = l0 + 8
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	dA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != dA {
		C = p
		goto X
	}
	dB = Fn64(m, l0)
	a = m.M
	if dB < 0 {
		goto Y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = dC
X:
	dD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(dD+C<<2)))
	dE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dE != 16 {
		aF = 0
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C + 1
	aF = aE
Z:
	j = aF
aa:
	if j == 0 {
		goto x
	}
	aG = l0 + 88
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH + 1
	if aH == 4000 {
		goto y
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	if q != 0 {
		goto ab
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dy, 16915269)
	a = m.M
	goto w
M:
	w = m.G0
	ax = *(*int32)(unsafe.Add(a, uint32(o+788)))
	ay = 8192
	if uint32(ax+ay) < uint32(w) {
		aC = 0
		goto ac
	}
	dx = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if dx != 0 {
		aA = 1
		aB = ax
		goto ad
	}
	Fn3722(m, o)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(o+788)))
	aA = base.B2i32(uint32(w) <= uint32(az+ay))
	aB = az
ad:
	aC = aA & base.B2i32(uint32(aB+-16384) <= uint32(w))
ac:
	m.G0 = w
	if aC == 0 {
		goto w
	}
	goto u
z:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	fA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fA != 0 {
		goto a
	}
	goto t
b:
	cE = l0 + 88
	fz = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = fz + -1
	goto z
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(aD))) = p
	ej = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ej != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ek = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if br != ek {
		O = br
		goto ae
	}
	el = Fn64(m, l0)
	a = m.M
	if el < 0 {
		goto af
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = em
ae:
	en = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(en+O<<2)))
	eo = *(*int32)(unsafe.Add(a, uint32(bs)))
	if eo != 16 {
		bt = 0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O + 1
	bt = bs
ag:
	bu = bt
ah:
	if bu == 0 {
		goto j
	}
	bv = 12
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ep = *(*int32)(unsafe.Add(a, uint32(l0+bv)))
	if bw != ep {
		P = bw
		goto ai
	}
	eq = Fn64(m, l0)
	a = m.M
	if eq < 0 {
		goto aj
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = er
ai:
	es = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(es+P<<2)))
	et = *(*int32)(unsafe.Add(a, uint32(bx)))
	if et != bv {
		by = 0
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P + 1
	by = bx
ak:
	bz = by
al:
	if bz == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bA != eu {
		Q = bA
		goto am
	}
	ev = Fn64(m, l0)
	a = m.M
	if ev < 0 {
		goto an
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = ew
am:
	ex = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(ex+Q<<2)))
	ey = *(*int32)(unsafe.Add(a, uint32(bB)))
	if ey != 57 {
		bC = 0
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q + 1
	bC = bB
ao:
	bD = bC
ap:
	if bD == 0 {
		goto j
	}
	s = 0
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	bF = 16793237
	ez = m.G0
	A = ez - 16
	m.G0 = A
	eA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eA == s {
		goto aq
	}
	eB = Fn4117(m)
	a = m.M
	if eB != 0 {
		goto A
	}
aq:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bG != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = s
	R = 0
	eC = Fn89(m, l0, bE, R, R, R, -1, bF, s)
	a = m.M
A:
	m.G0 = A + 16
	cA = 0
	fw = *(*int32)(unsafe.Add(a, _consts[1]))
	cB = *(*int32)(unsafe.Add(a, uint32(fw+88)))
	if cB == cA {
		cC = cA
		goto as
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cB+4)))
	cC = fx
as:
	if cC != 0 {
		goto f
	}
	cD = l0 + 88
	fy = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = fy + -1
	goto z
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto aa
B:
	dH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dH != 0 {
		goto g
	}
	aO = 8
	aP = l0 + aO
	D = *(*int32)(unsafe.Add(a, uint32(aP)))
	dI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D != dI {
		E = D
		goto at
	}
	dJ = Fn64(m, l0)
	a = m.M
	if dJ < 0 {
		goto au
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = dK
at:
	dL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(dL+E<<2)))
	dM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if dM != aO {
		aR = 0
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	aR = aQ
av:
	aS = aR
aw:
	if aS == 0 {
		goto ax
	}
	aT = l0 + 88
	dN = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = dN + -1
ay:
	bg = 0
	ec = *(*int32)(unsafe.Add(a, _consts[2]))
	ed = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bh = 16
	bi = *(*int32)(unsafe.Add(a, uint32(j+bh)))
	ee = *(*int32)(unsafe.Add(a, uint32(j+20)))
	bj = *(*int32)(unsafe.Add(a, uint32(j+24)))
	ef = m.G0
	N = ef - bh
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bg
	bk = -5
	if bi == bk {
		goto az
	}
	bl = bi + 1
aA:
	bm = -5
	if bj == bm {
		goto aB
	}
	bn = bj + 1
aC:
	eg = Fn89(m, l0, ec, ed, bl, ee, bn, 17022625, bg)
	a = m.M
	m.G0 = N + 16
	bo = 0
	eh = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = *(*int32)(unsafe.Add(a, uint32(eh+88)))
	if bp == bo {
		bq = bo
		goto aD
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	bq = ei
aD:
	if bq != 0 {
		goto f
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dG = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dG, 16915269)
	a = m.M
	goto B
ab:
	x = m.G0
	aI = *(*int32)(unsafe.Add(a, uint32(q+788)))
	aJ = 8192
	if uint32(aI+aJ) < uint32(x) {
		aN = 0
		goto aE
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q+792)))
	if dF != 0 {
		aL = 1
		aM = aI
		goto aF
	}
	Fn3722(m, q)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(q+788)))
	aL = base.B2i32(uint32(x) <= uint32(aK+aJ))
	aM = aK
aF:
	aN = aL & base.B2i32(uint32(aM+-16384) <= uint32(x))
aE:
	m.G0 = x
	if aN == 0 {
		goto B
	}
	goto y
C:
	z = l0 + 88
	ea = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ea + -1
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(u))) = G
	eb = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = eb + -1
	goto ay
g:
	be = l0 + 88
	d9 = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = d9 + -1
	goto x
ax:
	*(*int32)(unsafe.Add(a, uint32(aP))) = D
	dO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dO != 0 {
		goto g
	}
	aU = 12
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dP = *(*int32)(unsafe.Add(a, uint32(l0+aU)))
	if aV != dP {
		F = aV
		goto aG
	}
	dQ = Fn64(m, l0)
	a = m.M
	if dQ < 0 {
		goto aH
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = dR
aG:
	dS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(dS+F<<2)))
	dT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if dT != aU {
		aX = 0
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + 1
	aX = aW
aI:
	G = aX
aJ:
	if G == 0 {
		goto g
	}
	aY = l0 + 88
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ + 1
	if aZ == 4000 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if r != 0 {
		goto aK
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aS = 0
	goto aw
aH:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	G = 0
	goto aJ
E:
	dW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dW != 0 {
		goto F
	}
	a6 = 8
	a7 = l0 + a6
	H = *(*int32)(unsafe.Add(a, uint32(a7)))
	dX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H != dX {
		I = H
		goto aL
	}
	dY = Fn64(m, l0)
	a = m.M
	if dY < 0 {
		goto aM
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = dZ
aL:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d0+I<<2)))
	d1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if d1 != a6 {
		a9 = 0
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I + 1
	a9 = a8
aN:
	J = a9
aO:
	if J != 0 {
		bf = J
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = H
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if d2 != 0 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ba != d3 {
		K = ba
		goto aP
	}
	d4 = Fn64(m, l0)
	a = m.M
	if d4 < 0 {
		goto aQ
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = d5
aP:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(d6+K<<2)))
	d7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if d7 != 35 {
		bc = 0
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = K + 1
	bc = bb
aR:
	L = bc
aS:
	if L != 0 {
		bf = L
		goto C
	}
F:
	bd = l0 + 88
	d8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = d8 + -1
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dV = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, dV, 16915269)
	a = m.M
	goto E
aK:
	y = m.G0
	a0 = *(*int32)(unsafe.Add(a, uint32(r+788)))
	a1 = 8192
	if uint32(a0+a1) < uint32(y) {
		a5 = 0
		goto aT
	}
	dU = *(*int32)(unsafe.Add(a, uint32(r+792)))
	if dU != 0 {
		a3 = 1
		a4 = a0
		goto aU
	}
	Fn3722(m, r)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(r+788)))
	a3 = base.B2i32(uint32(y) <= uint32(a2+a1))
	a4 = a2
aU:
	a5 = a3 & base.B2i32(uint32(a4+-16384) <= uint32(y))
aT:
	m.G0 = y
	if a5 == 0 {
		goto E
	}
	goto D
aM:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	J = 0
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	L = 0
	goto aS
az:
	bl = bk
	goto aA
aB:
	bn = bm
	goto aC
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	eK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if eK != 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bM != eL {
		U = bM
		goto aV
	}
	eM = Fn64(m, l0)
	a = m.M
	if eM < 0 {
		goto aW
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = eN
aV:
	eO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(eO+U<<2)))
	eP = *(*int32)(unsafe.Add(a, uint32(bN)))
	if eP != 16 {
		bO = 0
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U + 1
	bO = bN
aX:
	bP = bO
aY:
	if bP == 0 {
		goto k
	}
	eQ = Fn395(m, l0)
	a = m.M
	if eQ == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	eR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bQ != eR {
		V = bQ
		goto aZ
	}
	eS = Fn64(m, l0)
	a = m.M
	if eS < 0 {
		goto a0
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = eT
aZ:
	eU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bR = *(*int32)(unsafe.Add(a, uint32(eU+V<<2)))
	eV = *(*int32)(unsafe.Add(a, uint32(bR)))
	if eV != 22 {
		bS = 0
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = V + 1
	bS = bR
a1:
	k = bS
a2:
	if k == 0 {
		goto k
	}
	bT = 0
	eW = *(*int32)(unsafe.Add(a, _consts[2]))
	eX = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bU = 16
	bV = *(*int32)(unsafe.Add(a, uint32(k+bU)))
	eY = *(*int32)(unsafe.Add(a, uint32(k+20)))
	bW = *(*int32)(unsafe.Add(a, uint32(k+24)))
	eZ = m.G0
	W = eZ - bU
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bT
	bX = -5
	if bV == bX {
		goto a3
	}
	bY = bV + 1
a4:
	bZ = -5
	if bW == bZ {
		goto a5
	}
	b0 = bW + 1
a6:
	e0 = Fn89(m, l0, eW, eX, bY, eY, b0, 16911376, bT)
	a = m.M
	m.G0 = W + 16
	b1 = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = *(*int32)(unsafe.Add(a, uint32(e1+88)))
	if b2 == b1 {
		b3 = b1
		goto a7
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	b3 = e2
a7:
	if b3 != 0 {
		goto f
	}
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bu = 0
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bz = 0
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bD = 0
	goto ap
ar:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if bH != 0 {
		t = bH
		goto a8
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+(bG+-1)<<2)))
	t = eE
a8:
	bI = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if bI != -1 {
		goto a9
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != bJ {
		goto ba
	}
	B = 0
l:
	eG = *(*int32)(unsafe.Add(a, uint32(t+24)))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = s
	eH = *(*int32)(unsafe.Add(a, uint32(t+12)))
	eI = *(*int32)(unsafe.Add(a, uint32(t+20)))
	bK = eG + 1
	if bK != 0 {
		goto bb
	}
	bL = -1
bc:
	eJ = Fn89(m, l0, bE, eH, B, eI, bL, bF, s)
	a = m.M
	goto A
a9:
	B = bI + 1
	goto l
ba:
	if bJ == 0 {
		B = T - 0
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(S+2708)))
	B = T - eF
	goto l
bb:
	bL = bK
	goto bc
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	e3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if e3 != 0 {
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e4 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b4 != e4 {
		X = b4
		goto bd
	}
	e5 = Fn64(m, l0)
	a = m.M
	if e5 < 0 {
		goto be
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = e6
bd:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e7+X<<2)))
	e8 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if e8 != 16 {
		b6 = 0
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X + 1
	b6 = b5
bf:
	b7 = b6
bg:
	if b7 == 0 {
		goto b
	}
	b8 = l0 + 88
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9 + 1
	if b9 == 4000 {
		goto bh
	}
	e9 = Fn4805(m)
	a = m.M
	fa = Fn3721(m, e9, 1)
	a = m.M
	if fa == 0 {
		goto bi
	}
bh:
	Fn95(m, l0)
	a = m.M
bi:
	fb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fb != 0 {
		goto G
	}
	ca = l0 + 8
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = Fn384(m, l0)
	a = m.M
	if cc != 0 {
		Y = cc
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb
	fc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fc != 0 {
		goto G
	}
	cd = Fn70(m, l0, 12)
	a = m.M
	if cd != 0 {
		Y = cd
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = cb
G:
	Y = 0
H:
	ce = l0 + 88
	fd = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = fd + -1
	if Y == 0 {
		goto b
	}
	fe = Fn380(m, l0)
	a = m.M
	if fe == 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ff = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cf != ff {
		Z = cf
		goto bj
	}
	fg = Fn64(m, l0)
	a = m.M
	if fg < 0 {
		goto bk
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = fh
bj:
	fi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(fi+Z<<2)))
	fj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if fj != 16 {
		ch = 0
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Z + 1
	ch = cg
bl:
	l = ch
bm:
	if l == 0 {
		goto b
	}
	ci = l0 + 88
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj + 1
	if cj == 4000 {
		goto bn
	}
	fk = Fn4805(m)
	a = m.M
	fl = Fn3721(m, fk, 1)
	a = m.M
	if fl == 0 {
		goto bo
	}
bn:
	Fn95(m, l0)
	a = m.M
bo:
	fm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fm != 0 {
		goto I
	}
	ck = l0 + 8
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = Fn384(m, l0)
	a = m.M
	if cm != 0 {
		aa = cm
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	fn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fn != 0 {
		goto I
	}
	cn = Fn70(m, l0, 12)
	a = m.M
	if cn != 0 {
		aa = cn
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = cl
I:
	aa = 0
J:
	co = l0 + 88
	fo = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(co))) = fo + -1
	if aa == 0 {
		goto b
	}
	cp = 0
	fp = *(*int32)(unsafe.Add(a, _consts[2]))
	fq = *(*int32)(unsafe.Add(a, uint32(l+12)))
	cq = 16
	cr = *(*int32)(unsafe.Add(a, uint32(l+cq)))
	fr = *(*int32)(unsafe.Add(a, uint32(l+20)))
	cs = *(*int32)(unsafe.Add(a, uint32(l+24)))
	fs = m.G0
	ab = fs - cq
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = cp
	ct = -5
	if cr == ct {
		goto bp
	}
	cu = cr + 1
bq:
	cv = -5
	if cs == cv {
		goto br
	}
	cw = cs + 1
bs:
	ft = Fn89(m, l0, fp, fq, cu, fr, cw, 16934901, cp)
	a = m.M
	m.G0 = ab + 16
	cx = 0
	fu = *(*int32)(unsafe.Add(a, _consts[1]))
	cy = *(*int32)(unsafe.Add(a, uint32(fu+88)))
	if cy == cx {
		cz = cx
		goto bt
	}
	fv = *(*int32)(unsafe.Add(a, uint32(cy+4)))
	cz = fv
bt:
	if cz == 0 {
		goto b
	}
	goto f
aW:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bP = 0
	goto aY
a0:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = 0
	goto a2
a3:
	bY = bX
	goto a4
a5:
	b0 = bZ
	goto a6
be:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b7 = 0
	goto bg
bk:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	l = 0
	goto bm
bp:
	cu = ct
	goto bq
br:
	cw = cv
	goto bs
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	f1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f1 != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cU != f2 {
		ag = cU
		goto bu
	}
	f3 = Fn64(m, l0)
	a = m.M
	if f3 < 0 {
		goto bv
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = f4
bu:
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(f5+ag<<2)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if f6 != 16 {
		cW = 0
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ag + 1
	cW = cV
bw:
	cX = cW
bx:
	if cX == 0 {
		goto m
	}
	cY = l0 + 88
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ + 1
	if cZ == 4000 {
		goto by
	}
	f7 = Fn4805(m)
	a = m.M
	f8 = Fn3721(m, f7, 1)
	a = m.M
	if f8 == 0 {
		goto bz
	}
by:
	Fn95(m, l0)
	a = m.M
bz:
	c0 = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f9 != 0 {
		e = c0
		goto e
	}
	c1 = l0 + 8
	ah = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = Fn400(m, l0)
	a = m.M
	if c2 == 0 {
		goto K
	}
	ga = Fn70(m, l0, 12)
	a = m.M
	if ga == 0 {
		goto K
	}
	gb = Fn70(m, l0, 57)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gc == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ah
n:
	e = 0
e:
	c4 = l0 + 88
	gl = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = gl + -1
	if e == 0 {
		goto m
	}
	c5 = Fn380(m, l0)
	a = m.M
	if c5 == 0 {
		goto m
	}
	gm = Fn398(m, l0)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gn == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cI = 0
	goto S
v:
	*(*int32)(unsafe.Add(a, uint32(cM))) = ad
	fO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fO != 0 {
		d = cL
		goto d
	}
	cO = Fn395(m, l0)
	a = m.M
	if cO == 0 {
		goto o
	}
	fP = Fn70(m, l0, 57)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fQ != 0 {
		goto o
	}
	fR = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if fR == 0 {
		goto o
	}
	af = Fn118(m, l0, cO, fP)
	a = m.M
	if af == 0 {
		goto bC
	}
	fS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fS == 0 {
		d = af
		goto d
	}
bC:
	fT = Fn4117(m)
	a = m.M
	if fT == 0 {
		d = af
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
V:
	ae = Fn118(m, l0, cN, fK)
	a = m.M
	if ae == 0 {
		goto bD
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fM == 0 {
		d = ae
		goto d
	}
bD:
	fN = Fn4117(m)
	a = m.M
	if fN == 0 {
		d = ae
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
	goto i
W:
	fX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn4698(m, fX, 12)
	a = m.M
	if f == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f+8))) = fV
	*(*int32)(unsafe.Add(a, uint32(f+4))) = cQ
bE:
	if f == 0 {
		goto bF
	}
	fY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fY == 0 {
		b = f
		goto c
	}
bF:
	cR = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[1]))
	cS = *(*int32)(unsafe.Add(a, uint32(fZ+88)))
	if cS == cR {
		cT = cR
		goto bG
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(cS+4)))
	cT = f0
bG:
	if cT == 0 {
		b = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	gt = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gt != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gu = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c9 != gu {
		ak = c9
		goto bH
	}
	gv = Fn64(m, l0)
	a = m.M
	if gv < 0 {
		goto bI
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ak = gw
bH:
	gx = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	da = *(*int32)(unsafe.Add(a, uint32(gx+ak<<2)))
	gy = *(*int32)(unsafe.Add(a, uint32(da)))
	if gy != 16 {
		db = 0
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ak + 1
	db = da
bJ:
	dc = db
bK:
	if dc == 0 {
		goto p
	}
	dd = 12
	de = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gz = *(*int32)(unsafe.Add(a, uint32(l0+dd)))
	if de != gz {
		al = de
		goto bL
	}
	gA = Fn64(m, l0)
	a = m.M
	if gA < 0 {
		goto bM
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	al = gB
bL:
	gC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	df = *(*int32)(unsafe.Add(a, uint32(gC+al<<2)))
	gD = *(*int32)(unsafe.Add(a, uint32(df)))
	if gD != dd {
		dg = 0
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = al + 1
	dg = df
bN:
	dh = dg
bO:
	if dh == 0 {
		goto p
	}
	di = Fn387(m, l0)
	a = m.M
	if di == 0 {
		goto p
	}
	gE = Fn398(m, l0)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gF == 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
bv:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cX = 0
	goto bx
K:
	*(*int32)(unsafe.Add(a, uint32(c1))) = ah
	gf = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gf != 0 {
		e = c0
		goto e
	}
	c3 = Fn400(m, l0)
	a = m.M
	if c3 == 0 {
		goto q
	}
	gg = Fn70(m, l0, 57)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gh != 0 {
		goto q
	}
	gi = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if gi == 0 {
		goto q
	}
	aj = Fn118(m, l0, c3, gg)
	a = m.M
	if aj == 0 {
		goto bQ
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gj == 0 {
		e = aj
		goto e
	}
bQ:
	gk = Fn4117(m)
	a = m.M
	if gk == 0 {
		e = aj
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto n
bA:
	ai = Fn118(m, l0, c2, gb)
	a = m.M
	if ai == 0 {
		goto bR
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gd == 0 {
		e = ai
		goto e
	}
bR:
	ge = Fn4117(m)
	a = m.M
	if ge == 0 {
		e = ai
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto n
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ah
	goto n
bB:
	gp = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn4698(m, gp, 12)
	a = m.M
	if g == 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g+8))) = gm
	*(*int32)(unsafe.Add(a, uint32(g+4))) = c5
bS:
	if g == 0 {
		goto bT
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gq == 0 {
		b = g
		goto c
	}
bT:
	c6 = 0
	gr = *(*int32)(unsafe.Add(a, _consts[1]))
	c7 = *(*int32)(unsafe.Add(a, uint32(gr+88)))
	if c7 == c6 {
		c8 = c6
		goto bU
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c7+4)))
	c8 = gs
bU:
	if c8 == 0 {
		b = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	gK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gK != 0 {
		goto a
	}
	dn = Fn398(m, l0)
	a = m.M
	if dn == 0 {
		goto bV
	}
	am = 0
	gL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = Fn4698(m, gL, 12)
	a = m.M
	if i == am {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	*(*int32)(unsafe.Add(a, uint32(i+8))) = dn
	*(*int32)(unsafe.Add(a, uint32(i+4))) = am
bW:
	if i == 0 {
		goto bX
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gM == 0 {
		b = i
		goto c
	}
bX:
	do = 0
	gN = *(*int32)(unsafe.Add(a, _consts[1]))
	dp = *(*int32)(unsafe.Add(a, uint32(gN+88)))
	if dp == do {
		dq = do
		goto bY
	}
	gO = *(*int32)(unsafe.Add(a, uint32(dp+4)))
	dq = gO
bY:
	if dq == 0 {
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
bI:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dc = 0
	goto bK
bM:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dh = 0
	goto bO
bP:
	dj = 0
	gG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn4698(m, gG, 12)
	a = m.M
	if h == dj {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dj
	*(*int32)(unsafe.Add(a, uint32(h+8))) = gE
	*(*int32)(unsafe.Add(a, uint32(h+4))) = di
bZ:
	if h == 0 {
		goto b0
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gH == 0 {
		b = h
		goto c
	}
b0:
	dk = 0
	gI = *(*int32)(unsafe.Add(a, _consts[1]))
	dl = *(*int32)(unsafe.Add(a, uint32(gI+88)))
	if dl == dk {
		dm = dk
		goto b1
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(dl+4)))
	dm = gJ
b1:
	if dm == 0 {
		b = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
bV:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto a
}
func Fn765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var by, j, ak, al, am, bz, bA, bB, an, ao, v, ap, aq, bC, bD, bE int32
	var bF, D, k, E, ar, as, K, at, au, av, aw, l, ax, ay, s, b int32
	var az, c, h, bG, bH, bI, aA, w, bJ, aB, aC, bK, bL, aD, L, g int32
	var aE, bM, bN, bO, aF, d, F, bP, aG, bQ, N, aH, aI, aJ, bR, x int32
	var bS, aK, p, O, aL, P, G, bT, bU, bV, aM, e, H, bW, bX, aN int32
	var bY, Q, aO, aP, y, aQ, aR, aS, aT, bZ, R, S, aU, aV, aW, aX int32
	var aY, f, i, n, b0, b1, b2, b3, q, aZ, b4, a0, a1, a2, r, a3 int32
	var a4, T, I, U, b5, a5, V, a6, a7, W, t, X, b6, a8, Y, b7 int32
	var a9, ba, Z, b8, bb, bc, aa, bd, be, bf, b9, u, ab, bg, ac, ca int32
	var bh, ad, cb, bi, ae, bj, bk, bl, bm, cc, bn, bo, bp, cd, z, af int32
	var bq, br, ce, cf, cg, ch, ci, A, B, C, bs, bt, ag, ah, bu, bv int32
	var ai, aj, o, bw, bx, J int32
	_, _, _ = bL, b6, ci
	by = m.G0
	j = by - 464
	m.G0 = j
	if l1 != 0 {
		goto u
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if am == ak {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if bz != 0 {
		s = ak
		goto b
	}
v:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, al, bB, 16920368)
	a = m.M
	b = bA
g:
	if b != 0 {
		goto w
	}
	J = 0
h:
	m.G0 = j + 464
	return J
w:
	az = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	h = *(*int32)(unsafe.Add(a, uint32(b+az)))
	switch h {
	case 0:
		o = 20268832
		goto c
	case 1:
		goto x
	default:
	}
	if h < 11 {
		goto y
	}
	if 48806446 < uint32(h) {
		goto z
	}
	aC = Fn2362(m, h*44)
	a = m.M
	if aC != 0 {
		g = aC
		goto i
	}
z:
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	bL = Fn1132(m, bK)
	a = m.M
	o = 0
c:
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bw {
		J = o
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	if bx != 0 {
		J = o
		goto h
	}
	Fn2144(m, b)
	a = m.M
	J = o
	goto h
b:
	b = s
	goto g
u:
	an = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if an == 20187664 {
		goto A
	}
	if an != 20216096 {
		goto B
	}
A:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ao {
		s = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ao + 1
	b = l1
	goto g
B:
	v = Fn571(m, l1)
	a = m.M
	if v != 0 {
		goto C
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
	bD = Fn4121(m, aq, bC)
	a = m.M
	if bD == ap {
		s = ap
		goto b
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, aq, bF, 16927446)
	a = m.M
	b = bE
	goto g
C:
	D = 0
	k = Fn1558(m, D)
	a = m.M
	if k == D {
		l = D
		goto d
	}
	E = Fn1575(m, k, v)
	a = m.M
	if E != 0 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		l = D
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	K = 0
	if as == K {
		av = K
		aw = k
		goto l
	}
	l = K
d:
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		s = l
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		s = l
		goto b
	}
	Fn2144(m, v)
	a = m.M
	s = l
	goto b
l:
	Fn2144(m, aw)
	a = m.M
	l = av
	goto d
D:
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if !(at <= 1073741823) {
		l = k
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = au
	if au != 0 {
		l = k
		goto d
	}
	av = k
	aw = E
	goto l
m:
	if aj == j+16 {
		o = ai
		goto c
	}
	Fn2365(m, aj)
	a = m.M
	o = ai
	goto c
n:
	ah = ag
	bu = bt
E:
	Fn515(m, ah)
	a = m.M
	bv = bu + -1
	if bv != 0 {
		ah = ah + 44
		bu = bv
		goto E
	}
	ai = bs
	aj = ag
	goto m
e:
	if B <= 0 {
		ai = A
		aj = C
		goto m
	}
	bs = A
	bt = B
	ag = C
	goto n
o:
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto p
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto p
	}
	Fn2144(m, z)
	a = m.M
p:
	ce = *(*int32)(unsafe.Add(a, uint32(z+4)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cf
	cg = 0
	ch = *(*int32)(unsafe.Add(a, _consts[4]))
	ci = Fn4103(m, ch, 16944017, j)
	a = m.M
	A = cg
	B = af
	C = g
	goto e
q:
	cd = *(*int32)(unsafe.Add(a, uint32(bp)))
	Fn4116(m, cd, bo)
	a = m.M
	bs = 0
	bt = bn
	ag = g
	goto n
r:
	if -1 < n {
		goto F
	}
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, b1, 16907759)
	a = m.M
	r = b0
j:
	if r != 0 {
		goto G
	}
	A = 0
	B = f
	C = i
	goto e
i:
	aE = b + 16
	bM = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM+87))))
	if bN&2 == 0 {
		aF = aE
		goto H
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aF = bO
H:
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bP == 20154224 {
		goto I
	}
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
J:
	aG = 0
	bQ = Fn516(m, d, g, aG)
	a = m.M
	if bQ == aG {
		goto K
	}
	z = d
	af = 0
	goto o
x:
	bG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG+87))))
	if bH&2 == 0 {
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aA = bI
M:
	w = *(*int32)(unsafe.Add(a, uint32(aA)))
	bJ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bJ != 20154224 {
		g = j + 16
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		o = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aB + 1
	o = w
	goto c
L:
	aA = b + 16
	goto M
y:
	aD = j + 16
	if 1 <= h {
		g = aD
		goto i
	}
	L = 0
	aY = L
	f = L
	i = aD
	n = L
	goto r
f:
	bS = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h == bS {
		goto N
	}
	bn = 1
	bo = 16881662
	bp = 20162324
	goto q
I:
	if 1073741823 < F {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
O:
	*(*int32)(unsafe.Add(a, uint32(g))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(g+4))) = d
	aJ = 8
	bR = *(*int32)(unsafe.Add(a, uint32(d+aJ)))
	*(*int32)(unsafe.Add(a, uint32(g+aJ))) = bR
	x = 1
	goto f
K:
	N = 0
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		x = N
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		x = N
		goto f
	}
	Fn2144(m, d)
	a = m.M
	x = N
	goto f
N:
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if h == 1 {
		aW = aK
		aX = x
		goto s
	}
	p = g
	O = aK
	aL = x
	P = 4
	G = 1
P:
	bT = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT+87))))
	if bU&2 == 0 {
		aM = aE
		goto Q
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aM = bV
Q:
	e = *(*int32)(unsafe.Add(a, uint32(aM+P)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bW != 20154224 {
		goto R
	}
	if 1073741823 < H {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
S:
	*(*int32)(unsafe.Add(a, uint32(p+44))) = e + 16
	*(*int32)(unsafe.Add(a, uint32(p+48))) = e
	bX = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(p+52))) = bX
	y = aL
k:
	aQ = 16900359
	aR = 20162608
	aS = *(*int32)(unsafe.Add(a, uint32(p+52)))
	if O^2147483647 < aS {
		R = aQ
		S = aR
		goto t
	}
	aT = aS + O
	if aT^2147483647 < c {
		R = aQ
		S = aR
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h == bZ {
		goto T
	}
	R = 16881662
	S = 20162324
t:
	bn = G + 1
	bo = R
	bp = S
	goto q
s:
	aY = base.B2i32(aX == 0)
	f = h
	i = g
	n = aW
	goto r
U:
	aW = aU
	aX = y
	goto s
R:
	if 1073741823 < H {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
V:
	aN = 0
	bY = Fn516(m, e, p+44, aN)
	a = m.M
	if bY != aN {
		z = e
		af = G
		goto o
	}
	Q = 0
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		y = Q
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		y = Q
		goto k
	}
	Fn2144(m, e)
	a = m.M
	y = Q
	goto k
T:
	aU = aT + c
	aV = G + 1
	if h != aV {
		p = p + 44
		O = aU
		aL = y
		P = P + 4
		G = aV
		goto P
	}
	goto U
G:
	a3 = base.B2i32(n < 1048576) | aY
	if a3&1 != 0 {
		T = 0
		goto W
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, a4)
	a = m.M
	T = a4
W:
	I = r + 16
	if c == 0 {
		goto X
	}
	if f < 1 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if U == 0 {
		goto Y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, I, b5, U)
Y:
	a5 = 1
	if f == a5 {
		goto a
	}
	V = l0 + 16
	a6 = I + U
	if f == 2 {
		aa = a6
		bd = a5
		goto Z
	}
	a7 = f + -1
	W = a6
	t = i + 96
	X = 0
aa:
	b6 = base.B2i32(c == 0)
	if c == 0 {
		goto ab
	}
	base.MemoryCopy(m, W, V, c)
ab:
	a8 = W + c
	Y = *(*int32)(unsafe.Add(a, uint32(t+-44)))
	if Y == 0 {
		goto ac
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t+-52)))
	base.MemoryCopy(m, a8, b7, Y)
ac:
	a9 = a8 + Y
	if c == 0 {
		goto ad
	}
	base.MemoryCopy(m, a9, V, c)
ad:
	ba = a9 + c
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if Z == 0 {
		goto ae
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(t+-8)))
	base.MemoryCopy(m, ba, b8, Z)
ae:
	bb = ba + Z
	bc = X + 2
	if a7&-2 != bc {
		W = bb
		t = t + 88
		X = bc
		goto aa
	}
	if a7&1 == 0 {
		goto a
	}
	aa = bb
	bd = X + 3
Z:
	if c == 0 {
		goto af
	}
	base.MemoryCopy(m, aa, V, c)
af:
	be = i + bd*44
	bf = *(*int32)(unsafe.Add(a, uint32(be+8)))
	if bf == 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(be)))
	base.MemoryCopy(m, aa+c, b9, bf)
a:
	if a3&1 != 0 {
		A = r
		B = f
		C = i
		goto e
	}
	if T != 0 {
		goto ag
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if n == 0 {
		r = 20268832
		goto j
	}
	if !(uint32(n) < 2147483631) {
		b2 = 0
		b3 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, b3, 16928966)
		a = m.M
		r = b2
		goto j
	}
	q = Fn2372(m, n+17)
	a = m.M
	if q == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(q+4))) = 20154224
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < aZ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = aZ + 1
ai:
	Fn2197(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(q+8))) = n
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(q+n+16))) = uint8(b4)
	a1 = q
aj:
	a2 = a1
ak:
	r = a2
	goto j
ah:
	a0 = Fn4137(m)
	a = m.M
	if a0 != 0 {
		a1 = a0
		goto aj
	}
	a2 = 0
	goto ak
X:
	if f < 1 {
		goto a
	}
	if f == 1 {
		bj = I
		bk = 0
		goto al
	}
	u = i
	ab = I
	bg = 0
am:
	ac = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ac == 0 {
		goto an
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	base.MemoryCopy(m, ab, ca, ac)
an:
	bh = ab + ac
	ad = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if ad == 0 {
		goto ao
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u+44)))
	base.MemoryCopy(m, bh, cb, ad)
ao:
	bi = bh + ad
	ae = bg + 2
	if f&2147483646 != ae {
		u = u + 88
		ab = bi
		bg = ae
		goto am
	}
	if f&1 == 0 {
		goto a
	}
	bj = bi
	bk = ae
al:
	bl = i + bk*44
	bm = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	if bm == 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(bl)))
	base.MemoryCopy(m, bj, cc, bm)
	goto a
ap:
	A = r
	B = f
	C = i
	goto e
ag:
	Fn4781(m, T)
	a = m.M
	goto ap
}
func Fn1285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bm, d, Y, B, bn, bo, Z, aa, ab, bp, bq, br, bs, bt, bu, bv int32
	var b, ac, g, C, j, bw, ad, D, E, bx, x, by, ae, bz, l, af int32
	var ag, n, y, ah, ai, aj, F, ak, bA, bB, al, am, bC, o, bD, bE int32
	var bF, bG, bH, h, z, bI, an, ao, bJ, p, ap, aq, G, bK, ar, as int32
	var bL, bM, bN, H, bO, at, au, q, bP, av, aw, bQ, ax, bR, bS, e int32
	var bT, I, bU, bV, bW, ay, bX, bY, J, az, aA, k, aB, aC, K, L int32
	var bZ, aD, b0, aE, b1, b2, aF, aG, b3, aH, aI, aJ, b4, aK, N, O int32
	var aL, b5, aM, P, b6, Q, aN, b7, aO, b8, R, aP, aQ, r, aR, aS int32
	var b9, s, aT, aU, S, ca, aV, aW, cb, cc, cd, T, ce, aX, aY, t int32
	var cf, aZ, a0, cg, a1, ch, ci, f, cj, U, ck, cl, cm, a2, cn, co int32
	var V, a3, a4, cp, cq, u, a5, a6, a7, W, cr, a8, a9, cs, ct, cu int32
	var X, cv, ba, bb, v, cw, bc, bd, cx, be, cy, cz, i, cA, w, cB int32
	var cC, cD, cE, bf, cF, cG, bg, cH, cI, bh, A, bi, bj, bk, bl, c int32
	_, _, _, _ = bs, bJ, b9, cq
	bm = m.G0
	d = bm - 32
	m.G0 = d
	Y = l0 + 35
	B = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	switch B + -4 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	bt = 4
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bt)
	if B != 2 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+-8)))
	b = bv & -2
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 1
w:
	g = l0 + 36
	C = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if l2 == C {
		h = C
		goto b
	}
	if j == 0 {
		h = C
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(bw+84)))
	if ad&67108864 == 0 {
		goto x
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = Fn3721(m, E, 2)
	a = m.M
	if bx == D {
		goto y
	}
	x = E + 88
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = ae
	bz = *(*int32)(unsafe.Add(a, _consts[8]))
	l = Fn3052(m, 16924155)
	a = m.M
	if l == ae {
		goto j
	}
	Fn4107(m, E, bz, l)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto j
	}
	Fn2144(m, l)
	a = m.M
j:
	n = 0
	Fn4119(m, 16924106, n)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if y == n {
		h = n
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ah {
		h = n
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ai
	if ai != 0 {
		h = n
		goto b
	}
	Fn2144(m, y)
	a = m.M
	z = 0
k:
	if l1 == 0 {
		goto o
	}
	if z == 0 {
		goto o
	}
	bI = Fn1286(m, b)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto p
	}
	Fn2144(m, b)
	a = m.M
p:
	if -1 < bI {
		goto c
	}
	bJ = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	if ap < 1073741824 {
		goto z
	}
	aq = 20198637
A:
	G = l0 + 68
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aq
	ar = 92
	as = p + ar
	bL = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bM + 4
	bN = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	bO = *(*int32)(unsafe.Add(a, uint32(H+ar)))
	at = *(*int32)(unsafe.Add(a, uint32(bO)))
	if at == bN {
		goto d
	}
	if at == 20198636 {
		goto d
	}
	au = H + 88
	q = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(q+4)))
	Fn4107(m, H, bP, q)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto d
	}
	Fn2144(m, q)
	a = m.M
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[10])))
	if ax != 0 {
		goto B
	}
	bR = Fn3728(m, p, g, 1)
	a = m.M
	e = bR
C:
	bT = *(*int32)(unsafe.Add(a, uint32(p+812)))
	if bT != 1 {
		goto D
	}
	c = e
a:
	m.G0 = d + 32
	return c
v:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bp != 20180164 {
		goto E
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, br, 16920329)
	a = m.M
	c = bq
	goto a
u:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Z == 20180992 {
		goto F
	}
	aa = 16901008
G:
	if Z == 20180164 {
		goto H
	}
	ab = aa
I:
	Fn4116(m, bo, ab)
	a = m.M
	c = bn
	goto a
F:
	aa = 16901002
	goto G
H:
	ab = 16901081
	goto I
E:
	bs = Fn1288(m, l2, l3, l4)
	a = m.M
	c = 0
	goto a
J:
	cq = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a5 < 1073741824 {
		goto K
	}
	a6 = 20198637
L:
	a7 = l0 + 36
	W = l0 + 68
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = a6
	a8 = 92
	a9 = u + a8
	cs = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ct + 4
	cu = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = *(*int32)(unsafe.Add(a, uint32(X+a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(cv)))
	if ba == cu {
		goto e
	}
	if ba == 20198636 {
		goto e
	}
	bb = X + 88
	v = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(v+4)))
	Fn4107(m, X, cw, v)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bd
	if bd != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
e:
	cx = *(*int32)(unsafe.Add(a, uint32(u+8)))
	be = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[10])))
	if be != 0 {
		goto M
	}
	cy = Fn3728(m, u, a7, 1)
	a = m.M
	i = cy
N:
	cA = *(*int32)(unsafe.Add(a, uint32(u+812)))
	if cA != 1 {
		goto O
	}
	c = i
	goto a
f:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	if aS != 0 {
		goto q
	}
	Fn2144(m, b)
	a = m.M
q:
	if r != 0 {
		goto P
	}
	b9 = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = *(*int32)(unsafe.Add(a, _consts[9]))
	if aT < 1073741824 {
		goto Q
	}
	aU = 20198637
R:
	S = l0 + 68
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aU
	aV = 92
	aW = s + aV
	cb = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cc + 4
	cd = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	ce = *(*int32)(unsafe.Add(a, uint32(T+aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if aX == cd {
		goto g
	}
	if aX == 20198636 {
		goto g
	}
	aY = T + 88
	t = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Fn4107(m, T, cf, t)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto g
	}
	Fn2144(m, t)
	a = m.M
g:
	cg = *(*int32)(unsafe.Add(a, uint32(s+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[10])))
	if a1 != 0 {
		goto S
	}
	ch = Fn3728(m, s, g, 1)
	a = m.M
	f = ch
T:
	cj = *(*int32)(unsafe.Add(a, uint32(s+812)))
	if cj != 1 {
		goto U
	}
	c = f
	goto a
V:
	aK = l0 + 40
	N = k + 56
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = O
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	b5 = m.G0
	aM = 16
	P = b5 - aM
	m.G0 = P
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = d
	Q = Fn875(m, b6, aL, aH, d)
	a = m.M
	m.G0 = P + aM
	aN = k + 64
	b7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if b7 != g {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = O
	aO = k + 68
	b8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = b8 + 1
W:
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	R = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aP {
		r = Q
		goto f
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aQ
	if aQ != 0 {
		r = Q
		goto f
	}
	Fn2144(m, R)
	a = m.M
	r = Q
	goto f
c:
	b4 = Fn1288(m, l2, l3, l4)
	a = m.M
	if -1 < b4 {
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+35))) = uint8(B)
	c = 0
	goto a
b:
	z = h
	goto k
x:
	am = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if bC&64 != 0 {
		goto X
	}
	o = l2
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+84)))
	if -1 < bE {
		goto h
	}
	if -1 < ad {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if bF&1073741824 == 0 {
		goto h
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if bG&64 == 0 {
		goto h
	}
	bH = Fn2627(m, o, j)
	a = m.M
	z = bH
	goto k
y:
	aj = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aj < 1 {
		h = D
		goto b
	}
	F = j + 16
	ak = aj
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	bB = Fn4118(m, l2, bA)
	a = m.M
	if bB != 0 {
		goto aa
	}
	al = ak + -1
	if al == 0 {
		h = D
		goto b
	}
	F = F + 4
	ak = al
	goto Z
aa:
	z = 1
	goto k
h:
	h = base.B2i32(o == j)
	goto b
X:
	o = am
	goto Y
o:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aB == 20179604 {
		goto ab
	}
	if aB != 20180164 {
		goto ac
	}
ab:
	aC = l0 + 40
	K = k + 56
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = L
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	bZ = Fn1285(m, b, l1, l2, l3, l4)
	a = m.M
	aD = k + 64
	b0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if b0 != g {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = L
	aE = k + 68
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = b1 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	r = bZ
	goto f
z:
	*(*int32)(unsafe.Add(a, _consts[9])) = ap + 1
	aq = 20198636
	goto A
B:
	bS = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, p, g, 1)
	a = m.M
	e = bS
	goto C
D:
	I = 0
	if e == I {
		c = I
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bU != 20180992 {
		goto ae
	}
	bV = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4114(m, bV)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto r
	}
	Fn2144(m, e)
	a = m.M
r:
	c = I
	goto a
ae:
	if e == 20198636 {
		bW = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4114(m, bW)
		a = m.M
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, _consts[14]))
	if e != 0 {
		goto af
	}
	bX = Fn849(m, ay)
	a = m.M
	J = bX
ag:
	if J == 0 {
		goto l
	}
	Fn4105(m, J)
	a = m.M
	goto l
af:
	bY = Fn862(m, ay, e)
	a = m.M
	J = bY
	goto ag
ac:
	b2 = Fn2158(m, b, 20300708, d+28)
	a = m.M
	if -1 < b2 {
		goto ah
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if aG != 0 {
		goto s
	}
	Fn2144(m, b)
	a = m.M
s:
	b3 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0+35))) = uint8(b3)
	c = 0
	goto a
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aH != 0 {
		goto V
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	if aJ != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
	goto c
P:
	cp = 2
	*(*uint8)(unsafe.Add(a, uint32(l0+35))) = uint8(cp)
	c = r
	goto a
Q:
	*(*int32)(unsafe.Add(a, _consts[9])) = aT + 1
	aU = 20198636
	goto R
S:
	ci = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, s, g, 1)
	a = m.M
	f = ci
	goto T
U:
	U = 0
	if f == U {
		c = U
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ck != 20180992 {
		goto ai
	}
	cl = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4114(m, cl)
	a = m.M
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto t
	}
	Fn2144(m, f)
	a = m.M
t:
	c = U
	goto a
ai:
	if f == 20198636 {
		cm = *(*int32)(unsafe.Add(a, _consts[14]))
		Fn4114(m, cm)
		a = m.M
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[14]))
	if f != 0 {
		goto aj
	}
	cn = Fn849(m, a2)
	a = m.M
	V = cn
ak:
	if V == 0 {
		goto m
	}
	Fn4105(m, V)
	a = m.M
	goto m
aj:
	co = Fn862(m, a2, f)
	a = m.M
	V = co
	goto ak
K:
	*(*int32)(unsafe.Add(a, _consts[9])) = a5 + 1
	a6 = 20198636
	goto L
M:
	cz = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, u, a7, 1)
	a = m.M
	i = cz
	goto N
O:
	w = 0
	if i == w {
		c = w
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if cB != 20180992 {
		goto al
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[13]))
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4107(m, cE, cD, cC)
	a = m.M
i:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		c = w
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		c = w
		goto a
	}
	Fn2144(m, i)
	a = m.M
	c = w
	goto a
al:
	bf = *(*int32)(unsafe.Add(a, _consts[14]))
	if i == 20198636 {
		cF = 0
		cG = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4107(m, cG, bf, cF)
		a = m.M
		goto i
	}
	bg = Fn862(m, bf, i)
	a = m.M
	if bg == 0 {
		goto i
	}
	cH = 0
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = cI + 88
	A = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg
	if A == cH {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto n
	}
	Fn2144(m, A)
	a = m.M
n:
	goto i
	goto i
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dz, b, ae, af, dA, a5, dB, a6, ag, dC, dD, a7, dE, a8, dF, a9 int32
	var dG, ba, N, bb, bc, ah, bd, dH, be, dI, bf, dJ, dK, bg, dL, O int32
	var dM, P, Q, bh, g, dN, dO, bi, bj, bk, dP, bl, ai, aj, dQ, h int32
	var ak, dR, dS, dT, bm, bn, p, dU, bo, bp, dV, bq, dW, br, bs, dX int32
	var bt, bu, bv, dY, B, bw, bx, by, R, S, al, bz, am, dZ, an, d0 int32
	var bA, d1, bB, ao, ap, bC, bD, d2, d3, aq, ar, bE, bF, bG, bH, bI int32
	var i, as, d4, d5, bJ, d6, d7, C, T, bK, bL, bM, at, bN, bO, bP int32
	var q, bQ, bR, U, bS, d8, d9, bT, ea, bU, eb, bV, ec, bW, V, bX int32
	var bY, au, bZ, b0, d, av, aw, ax, ed, j, ay, ee, ef, eg, b1, b2 int32
	var r, eh, b3, b4, ei, b5, ej, b6, b7, ek, b8, b9, ca, el, D, cb int32
	var cc, cd, W, X, az, s, em, en, ce, cf, eo, ep, eq, aA, aB, aC int32
	var er, k, aD, es, et, eu, cg, ch, t, ev, ci, cj, ew, ck, ex, cl int32
	var cm, ey, cn, co, cp, ez, E, cq, cr, cs, Y, Z, aE, aF, ct, cu int32
	var aG, eA, eB, eC, aH, cv, cw, cx, eD, f, cy, eE, cz, aI, cA, cB int32
	var cC, F, eF, eG, aJ, cD, cE, l, e, aK, cF, eH, cG, G, aa, eI int32
	var cH, cI, cJ, cK, aL, eJ, H, eK, eL, cL, cM, eM, u, v, aM, ab int32
	var eN, cN, eO, eP, cO, cP, eQ, cQ, ac, ad, cR, aN, aO, cS, cT, cU int32
	var aP, cV, eR, cW, aQ, aR, cX, cY, cZ, aS, aT, c0, c1, c2, aU, c3 int32
	var eS, c4, aV, aW, c5, w, I, eT, x, aX, eU, eV, eW, eX, c6, c7 int32
	var y, eY, c8, eZ, c9, aY, da, db, e0, n, o, dc, dd, de, df, dg int32
	var e1, e2, J, dh, di, dj, e3, K, dk, e4, aZ, a0, dl, dm, z, e5 int32
	var e6, e7, e8, dn, do, e9, fa, dp, fb, L, dq, fc, a1, a2, dr, ds int32
	var A, fd, fe, ff, fg, fh, fi, dt, du, a3, dv, dw, a4, dx, dy, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = dM, dX, ek, eq, ey, eC, eK, eZ, e2, e7, e9, fa, ff, fi
	dz = m.G0
	b = dz - 160
	m.G0 = b
	ae = Fn2161(m, l0, l1, 0, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	if ae != 0 {
		am = ae
		goto F
	}
	if l2 != 1 {
		goto Y
	}
	af = 0
	dA = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*int32)(unsafe.Add(a, uint32(dA+88)))
	if a5 == af {
		a6 = af
		goto Z
	}
	dB = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	a6 = dB
Z:
	if a6 == 0 {
		goto G
	}
	c = af
a:
	m.G0 = b + 160
	return c
aa:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bI = 20278440
	i = b + 148
	as = Fn1799(m, bH, bI, i)
	a = m.M
	if as < 1 {
		q = as
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(i)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+4)))
	if d5 != 20187136 {
		q = as
		goto c
	}
	bJ = Fn4805(m)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	d7 = Fn1543(m, bJ, d6)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if d7 == 0 {
		goto ab
	}
	T = 0
	if C == T {
		q = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		q = T
		goto c
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		q = T
		goto c
	}
	Fn2144(m, C)
	a = m.M
	bQ = 0
ac:
	if bQ < 0 {
		c = bG
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bR == 0 {
		goto ad
	}
	U = Fn862(m, bR, l1)
	a = m.M
	if l2 != 1 {
		goto d
	}
	if U != 0 {
		goto d
	}
	bS = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[15]))
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = *(*int32)(unsafe.Add(a, uint32(d9+88)))
	if bT == bS {
		bU = bS
		goto ae
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	bU = ea
ae:
	eb = Fn4118(m, bU, d8)
	a = m.M
	if eb == 0 {
		goto d
	}
	bV = 0
	ec = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = ec + 88
	V = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV
	if V == bV {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bX {
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bY
	if bY != 0 {
		goto d
	}
	Fn2144(m, V)
	a = m.M
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bZ {
		c = U
		goto a
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b0
	if b0 != 0 {
		c = U
		goto a
	}
	Fn2144(m, au)
	a = m.M
	c = U
	goto a
F:
	dZ = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if dZ != 20187136 {
		c = am
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if an != 0 {
		goto af
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ah = Fn4401(m, l0, l1, l2, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ah
	if ah != 0 {
		c = ah
		goto a
	}
	bd = 0
	dH = *(*int32)(unsafe.Add(a, _consts[1]))
	be = *(*int32)(unsafe.Add(a, uint32(dH+88)))
	if be == bd {
		bf = bd
		goto ag
	}
	dI = *(*int32)(unsafe.Add(a, uint32(be+4)))
	bf = dI
ag:
	if bf == 0 {
		goto ah
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c = dJ
	goto a
Y:
	ag = 0
	dC = *(*int32)(unsafe.Add(a, _consts[15]))
	dD = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*int32)(unsafe.Add(a, uint32(dD+88)))
	if a7 == ag {
		a8 = ag
		goto ai
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	a8 = dE
ai:
	dF = Fn4118(m, a8, dC)
	a = m.M
	if dF == 0 {
		c = ag
		goto a
	}
	a9 = 0
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = dG + 88
	N = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9
	if N == a9 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	if bc != 0 {
		goto k
	}
	Fn2144(m, N)
	a = m.M
k:
	goto G
ah:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dK == 0 {
		goto H
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bg == 20198044 {
		goto l
	}
	dL = m.G0
	O = dL - 16
	m.G0 = O
	dM = Fn2629(m, bg, l1, O+12)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if P == 1 {
		g = 0
		goto m
	}
	if P&1 != 0 {
		goto aj
	}
	g = P
m:
	m.G0 = O + 16
	if g == 0 {
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+136)))
	bi = base.B2i32(dO == 0)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		bl = bi
		goto ak
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bl = dP
ak:
	if bl == 0 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aj = b + 156
	dQ = m.G0
	h = dQ - 16
	m.G0 = h
	ak = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if ak == 20193232 {
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if dR&536870912 != 0 {
		goto n
	}
	dS = Fn2627(m, ak, 20193232)
	a = m.M
	if dS != 0 {
		goto n
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	al = -1
I:
	m.G0 = h + 16
	if !(-1 < al) {
		c = 0
		goto a
	}
H:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bz == 0 {
		goto aa
	}
	am = bz
	goto F
aj:
	Q = P & -2
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		g = Q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh + 1
	g = Q
	goto m
n:
	dT = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if dT != 20225472 {
		goto al
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if bm != -1 {
		bv = bm
		goto J
	}
al:
	bn = Fn2165(m, l1)
	a = m.M
	if bn != -1 {
		bv = bn
		goto J
	}
	p = Fn4125(m)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bo = *(*int32)(unsafe.Add(a, _consts[4]))
	if dU == bo {
		goto am
	}
	Fn4105(m, p)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	al = -1
	goto I
J:
	dY = Fn1781(m, ai, l1, bv, h+12)
	a = m.M
	if dY != -3 {
		goto an
	}
	R = 0
	S = -1
p:
	*(*int32)(unsafe.Add(a, uint32(aj))) = R
	al = S
	goto I
am:
	bp = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if bp != 20193232 {
		goto ao
	}
	br = 17036955
	bs = bo
ap:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	dX = Fn4103(m, bs, br, h)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto o
	}
	Fn2144(m, p)
	a = m.M
	goto o
ao:
	dV = Fn2627(m, bp, 20193232)
	a = m.M
	if dV != 0 {
		goto aq
	}
	bq = 17036996
ar:
	dW = *(*int32)(unsafe.Add(a, _consts[4]))
	br = bq
	bs = dW
	goto ap
aq:
	bq = 17036955
	goto ar
an:
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B == 0 {
		bw = 0
		R = bw
		S = bw
		goto p
	}
	bx = 1
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < by {
		R = B
		S = bx
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = by + 1
	R = B
	S = bx
	goto p
af:
	if l2 == 0 {
		goto K
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bA = *(*int32)(unsafe.Add(a, uint32(an+836)))
	if bA != 0 {
		goto as
	}
	bB = 0
at:
	if bB == 0 {
		goto K
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bC {
		c = ao
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bD
	if bD != 0 {
		c = ao
		goto a
	}
	Fn2144(m, ap)
	a = m.M
	c = ao
	goto a
K:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aq = Fn1550(m, an, d2, l1, d3)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bE {
		c = aq
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bF
	if bF != 0 {
		c = aq
		goto a
	}
	Fn2144(m, ar)
	a = m.M
	c = aq
	goto a
as:
	d1 = Fn2466(m, bA, d0)
	a = m.M
	bB = d1
	goto at
c:
	bQ = q
	goto ac
ab:
	bM = Fn1550(m, bJ, C, bI, bH)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bN {
		goto L
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bO
	if bO != 0 {
		goto L
	}
	Fn2144(m, at)
	a = m.M
L:
	if bM != 0 {
		goto au
	}
	bP = -1
av:
	q = bP
	goto c
au:
	bP = 1
	goto av
ad:
	if l2 == 1 {
		c = bG
		goto a
	}
	d = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aw = 20280032
	ax = b + 152
	ed = m.G0
	j = ed - 16
	m.G0 = j
	ay = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if ay == 20193232 {
		goto q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	if ee&536870912 != 0 {
		goto q
	}
	ef = Fn2627(m, ay, 20193232)
	a = m.M
	if ef != 0 {
		goto q
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	az = -1
M:
	m.G0 = j + 16
	if az < 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if s == 0 {
		goto aw
	}
	em = *(*int32)(unsafe.Add(a, uint32(s+4)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em+87))))
	if en&16 != 0 {
		goto ax
	}
aw:
	if s == 0 {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto r
	}
	Fn2144(m, s)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[15]))
	eq = Fn4103(m, ep, 17049702, b)
	a = m.M
	c = eo
	goto a
q:
	eg = *(*int32)(unsafe.Add(a, _consts[16]))
	if eg != 20225472 {
		goto ay
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[17]))
	if b1 != -1 {
		ca = b1
		goto N
	}
ay:
	b2 = Fn2165(m, aw)
	a = m.M
	if b2 != -1 {
		ca = b2
		goto N
	}
	r = Fn4125(m)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(r+4)))
	b3 = *(*int32)(unsafe.Add(a, _consts[4]))
	if eh == b3 {
		goto az
	}
	Fn4105(m, r)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	az = -1
	goto M
N:
	el = Fn1781(m, av, aw, ca, j+12)
	a = m.M
	if el != -3 {
		goto aA
	}
	W = 0
	X = -1
t:
	*(*int32)(unsafe.Add(a, uint32(ax))) = W
	az = X
	goto M
az:
	b4 = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if b4 != 20193232 {
		goto aB
	}
	b6 = 17036955
	b7 = b3
aC:
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	ek = Fn4103(m, b7, b6, j)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b8 {
		goto s
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	if b9 != 0 {
		goto s
	}
	Fn2144(m, r)
	a = m.M
	goto s
aB:
	ei = Fn2627(m, b4, 20193232)
	a = m.M
	if ei != 0 {
		goto aD
	}
	b5 = 17036996
aE:
	ej = *(*int32)(unsafe.Add(a, _consts[4]))
	b6 = b5
	b7 = ej
	goto aC
aD:
	b5 = 17036955
	goto aE
aA:
	D = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if D == 0 {
		cb = 0
		W = cb
		X = cb
		goto t
	}
	cc = 1
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cd {
		W = D
		X = cc
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cd + 1
	W = D
	X = cc
	goto t
ax:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aB = 20281556
	aC = b + 144
	er = m.G0
	k = er - 16
	m.G0 = k
	aD = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if aD == 20193232 {
		goto u
	}
	es = *(*int32)(unsafe.Add(a, uint32(aD+84)))
	if es&536870912 != 0 {
		goto u
	}
	et = Fn2627(m, aD, 20193232)
	a = m.M
	if et != 0 {
		goto u
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aE = -1
O:
	m.G0 = k + 16
	if -1 < aE {
		goto aF
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ct = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ct {
		c = d
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cu
	if cu != 0 {
		c = d
		goto a
	}
	Fn2144(m, aF)
	a = m.M
	c = d
	goto a
aF:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aG != 0 {
		goto aG
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	eB = *(*int32)(unsafe.Add(a, _consts[15]))
	eC = Fn4103(m, eB, 17049816, b+16)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cv {
		c = d
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cw
	if cw != 0 {
		c = d
		goto a
	}
	Fn2144(m, aH)
	a = m.M
	c = d
	goto a
u:
	eu = *(*int32)(unsafe.Add(a, _consts[18]))
	if eu != 20225472 {
		goto aH
	}
	cg = *(*int32)(unsafe.Add(a, _consts[19]))
	if cg != -1 {
		cp = cg
		goto P
	}
aH:
	ch = Fn2165(m, aB)
	a = m.M
	if ch != -1 {
		cp = ch
		goto P
	}
	t = Fn4125(m)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ci = *(*int32)(unsafe.Add(a, _consts[4]))
	if ev == ci {
		goto aI
	}
	Fn4105(m, t)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	aE = -1
	goto O
P:
	ez = Fn1781(m, aA, aB, cp, k+12)
	a = m.M
	if ez != -3 {
		goto aJ
	}
	Y = 0
	Z = -1
w:
	*(*int32)(unsafe.Add(a, uint32(aC))) = Y
	aE = Z
	goto O
aI:
	cj = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if cj != 20193232 {
		goto aK
	}
	cl = 17036955
	cm = ci
aL:
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	ey = Fn4103(m, cm, cl, k)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cn {
		goto v
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = co
	if co != 0 {
		goto v
	}
	Fn2144(m, t)
	a = m.M
	goto v
aK:
	ew = Fn2627(m, cj, 20193232)
	a = m.M
	if ew != 0 {
		goto aM
	}
	ck = 17036996
aN:
	ex = *(*int32)(unsafe.Add(a, _consts[4]))
	cl = ck
	cm = ex
	goto aL
aM:
	ck = 17036955
	goto aN
aJ:
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if E == 0 {
		cq = 0
		Y = cq
		Z = cq
		goto w
	}
	cr = 1
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cs {
		Y = E
		Z = cr
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cs + 1
	Y = E
	Z = cr
	goto w
aG:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cx
	eD = m.G0
	f = eD - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cx
	cy = Fn2158(m, aG, 20291068, f+12)
	a = m.M
	if cy < 1 {
		l = cy
		goto e
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cz = Fn2163(m, eE)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cA {
		goto Q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cB
	if cB != 0 {
		goto Q
	}
	Fn2144(m, aI)
	a = m.M
Q:
	if cz < 1 {
		l = cz
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	cC = Fn2158(m, aG, 20296076, f+8)
	a = m.M
	if cC < 1 {
		l = cC
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(F+4)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+87))))
	if eG&16 != 0 {
		goto aO
	}
	aJ = 0
	cD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cD {
		l = aJ
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cE
	if cE != 0 {
		l = aJ
		goto e
	}
	Fn2144(m, F)
	a = m.M
	l = aJ
e:
	m.G0 = f + 16
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if l < 0 {
		goto b
	}
	aK = 0
	if e == aK {
		aM = aK
		goto x
	}
	cF = Fn4823(m)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(cF+188)))
	if eH != 0 {
		aM = aK
		goto x
	}
	cG = 0
	G = Fn3074(m, e, cG)
	a = m.M
	if G != 0 {
		goto aP
	}
	ab = -1
aQ:
	if ab < 0 {
		goto b
	}
	if ab == 0 {
		goto y
	}
	eN = 0
	cN = b + 136
	eO = *(*int32)(unsafe.Add(a, _consts[1]))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(eP+3840)))
	if cO != 0 {
		goto aR
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP
	cQ = cP
aS:
	if cQ < 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ac == 0 {
		J = eN
		goto R
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if ad == 20213584 {
		w = ac
		goto z
	}
	if ad == 20214160 {
		w = ac
		goto z
	}
	cR = 20213584
	aN = *(*int32)(unsafe.Add(a, uint32(ad+172)))
	if aN != 0 {
		goto aT
	}
	aO = ad
aU:
	if aO != cR {
		goto aV
	}
	aR = 1
S:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aR != 0 {
		w = cX
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(cX+4)))
	cZ = 20214160
	aS = *(*int32)(unsafe.Add(a, uint32(cY+172)))
	if aS != 0 {
		goto aW
	}
	aT = cY
aX:
	if aT != cZ {
		goto aY
	}
	aW = 1
T:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aW == 0 {
		J = c5
		goto R
	}
	w = c5
z:
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eT = m.G0
	x = eT - 16
	m.G0 = x
	aX = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if aX == 20213584 {
		goto h
	}
	if aX == 20214160 {
		goto h
	}
	eU = Fn2627(m, aX, 20213584)
	a = m.M
	if eU != 0 {
		goto h
	}
	eV = *(*int32)(unsafe.Add(a, uint32(w+4)))
	eW = Fn2627(m, eV, 20214160)
	a = m.M
	if eW != 0 {
		goto h
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	n = -1
f:
	m.G0 = x + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if -1 < n {
		goto aZ
	}
	dc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dc {
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dd
	if dd != 0 {
		goto b
	}
	Fn2144(m, o)
	a = m.M
b:
	if e == 0 {
		goto A
	}
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dt {
		goto A
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = du
	if du != 0 {
		goto A
	}
	Fn2144(m, e)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dv {
		goto U
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dw
	if dw != 0 {
		goto U
	}
	Fn2144(m, a3)
	a = m.M
U:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dx {
		c = d
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dy
	if dy != 0 {
		c = d
		goto a
	}
	Fn2144(m, a4)
	a = m.M
	c = d
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b+140))) = F
	l = 1
	goto e
x:
	ab = aM
	goto aQ
aP:
	aa = Fn12703(m, G, 47)
	a = m.M
	if aa != 0 {
		goto a0
	}
	u = cG
	v = 0
g:
	Fn2365(m, G)
	a = m.M
	Fn2365(m, v)
	a = m.M
	aM = u
	goto x
a0:
	eI = Fn12698(m, aa+4, 17112892)
	a = m.M
	if eI != 0 {
		cJ = aa
		goto V
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(aa))) = cH
	cI = Fn12703(m, G, 47)
	a = m.M
	if cI != 0 {
		cJ = cI
		goto V
	}
	u = cH
	v = 0
	goto g
V:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	aL = *(*int32)(unsafe.Add(a, uint32(cF+288)))
	if aL == 0 {
		u = cK
		v = 0
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eJ != 0 {
		cL = 0
		cM = aL
		goto W
	}
	H = Fn2362(m, 16384)
	a = m.M
	if H != 0 {
		goto a1
	}
	eK = Fn4137(m)
	a = m.M
	u = -1
	v = 0
	goto g
a2:
	u = 0
	v = H
	goto g
W:
	eM = Fn12698(m, cM, G)
	a = m.M
	u = base.B2i32(eM == 0)
	v = cL
	goto g
a1:
	eL = Fn5246(m, H, 4096)
	a = m.M
	if eL == 0 {
		goto a2
	}
	cL = H
	cM = H
	goto W
y:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	e3 = m.G0
	K = e3 - 16
	m.G0 = K
	if dj != 0 {
		goto a3
	}
	z = 0
i:
	m.G0 = K + 16
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto a4
	}
	if ab == 0 {
		goto a5
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	e6 = *(*int32)(unsafe.Add(a, _consts[15]))
	e7 = Fn4103(m, e6, 17024276, b+96)
	a = m.M
	goto b
aR:
	eQ = Fn1869(m, cO, 16844485, cN)
	a = m.M
	cQ = eQ
	goto aS
R:
	if J == 0 {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dh {
		goto B
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = di
	if di != 0 {
		goto B
	}
	Fn2144(m, J)
	a = m.M
B:
	goto y
C:
	aR = aQ
	goto S
aT:
	cT = 0
	cU = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	if cU < 1 {
		aQ = cT
		goto C
	}
	aP = aN + 16
	cV = cU
a6:
	eR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if eR == cR {
		goto a7
	}
	cW = cV + -1
	if cW == 0 {
		aQ = cT
		goto C
	}
	aP = aP + 4
	cV = cW
	goto a6
a8:
	aQ = 0
	goto C
aV:
	cS = *(*int32)(unsafe.Add(a, uint32(aO+128)))
	if cS != 0 {
		aO = cS
		goto aU
	}
	goto a8
a7:
	aR = 1
	goto S
D:
	aW = aV
	goto T
aW:
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	if c2 < 1 {
		aV = c1
		goto D
	}
	aU = aS + 16
	c3 = c2
a9:
	eS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eS == cZ {
		goto ba
	}
	c4 = c3 + -1
	if c4 == 0 {
		aV = c1
		goto D
	}
	aU = aU + 4
	c3 = c4
	goto a9
bb:
	aV = 0
	goto D
aY:
	c0 = *(*int32)(unsafe.Add(a, uint32(aT+128)))
	if c0 != 0 {
		aT = c0
		goto aX
	}
	goto bb
ba:
	aW = 1
	goto T
h:
	eX = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if eX != 20225472 {
		goto bc
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if c6 != -1 {
		db = c6
		goto X
	}
bc:
	c7 = Fn2165(m, I)
	a = m.M
	if c7 != -1 {
		db = c7
		goto X
	}
	y = Fn4125(m)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(y+4)))
	c8 = *(*int32)(unsafe.Add(a, _consts[4]))
	if eY == c8 {
		goto bd
	}
	Fn4105(m, y)
	a = m.M
	n = -1
	goto f
X:
	e0 = Fn2442(m, w, I, db, x+12)
	a = m.M
	n = e0
	goto f
bd:
	*(*int32)(unsafe.Add(a, uint32(x))) = I
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	eZ = Fn4103(m, c8, 17037031, x)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c9 {
		n = -1
		goto f
	}
	aY = -1
	da = c9 + aY
	*(*int32)(unsafe.Add(a, uint32(y))) = da
	if da != 0 {
		n = aY
		goto f
	}
	Fn2144(m, y)
	a = m.M
	n = aY
	goto f
aZ:
	if o == 0 {
		goto E
	}
	de = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < de {
		goto E
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = df
	if df != 0 {
		goto E
	}
	Fn2144(m, o)
	a = m.M
E:
	if n == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dg
	e1 = *(*int32)(unsafe.Add(a, _consts[15]))
	e2 = Fn4103(m, e1, 17032289, b+112)
	a = m.M
	goto b
a3:
	dk = Fn2158(m, dj, 20282980, K+12)
	a = m.M
	if dk < 1 {
		z = dk
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aZ = Fn2163(m, e4)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dl {
		z = aZ
		goto i
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dm
	if dm != 0 {
		z = aZ
		goto i
	}
	Fn2144(m, a0)
	a = m.M
	z = aZ
	goto i
a4:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fb = m.G0
	L = fb - 16
	m.G0 = L
	if dp != 0 {
		goto be
	}
	A = 0
j:
	m.G0 = L + 16
	if A < 1 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	fd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fd
	fe = *(*int32)(unsafe.Add(a, _consts[15]))
	ff = Fn4103(m, fe, 17024080, b+32)
	a = m.M
	goto b
a5:
	e8 = 0
	dn = *(*int32)(unsafe.Add(a, _consts[15]))
	do = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if e != e8 {
		*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = do
		e9 = Fn4103(m, dn, 17023880, b+80)
		a = m.M
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	fa = Fn4103(m, dn, 17023985, b+64)
	a = m.M
	goto b
bf:
	if A != 0 {
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	fh = *(*int32)(unsafe.Add(a, _consts[15]))
	fi = Fn4103(m, fh, 17049816, b+48)
	a = m.M
	goto b
be:
	dq = Fn2158(m, dp, 20283688, L+12)
	a = m.M
	if dq < 1 {
		A = dq
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(L)+12))
	a1 = Fn577(m, fc, l1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dr {
		A = a1
		goto j
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ds
	if ds != 0 {
		A = a1
		goto j
	}
	Fn2144(m, a2)
	a = m.M
	A = a1
	goto j
}
func Fn2179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, g, be, d, c, bf, bg, bh, ab, H, ac, ad, bi, ae, bj, bk int32
	var af, ag, l, ah, bl, ai, aj, bm, I, n, ak, J, bn, al, bo, bp int32
	var K, o, am, bq, an, br, ao, h, i, bs, bt, k, ap, L, bu, bv int32
	var bw, bx, by, j, bz, bA, bB, bC, N, aq, ar, as, bD, e, at, au int32
	var bE, O, bF, bG, bH, P, p, av, bI, aw, q, ax, bJ, ay, bK, az int32
	var Q, R, aA, bL, bM, aB, S, r, bN, bO, aC, s, aD, T, bP, aE int32
	var U, t, bQ, bR, aF, aG, aH, aI, aJ, aK, aL, aM, u, aN, V, bS int32
	var aO, v, aP, W, bT, aQ, aR, w, x, aS, aT, bU, aU, y, aV, aW int32
	var z, bV, aX, A, B, aY, aZ, bW, a0, C, a1, X, bX, a2, Y, D int32
	var a3, bY, a4, E, a5, bZ, a6, b0, F, a7, Z, b1, a8, b2, b3, b4 int32
	var b5, b6, b7, b8, f, b9, ca, cb, cc, cd, ce, a9, ba, G, bb, aa int32
	var cf, bc, b int32
	_, _ = bx, b5
	bd = m.G0
	g = bd - 16
	m.G0 = g
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = be & -2
	c = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if bf&2 == 0 {
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, _consts[20]))
	bh = *(*int32)(unsafe.Add(a, uint32(c+180)))
	ab = bh + -1
	H = bg + ab*28
	ac = H + 91548
	if 10 < uint32(ab) {
		goto y
	}
	ad = H + 97240
z:
	bi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[21])))
	if bi == c {
		goto A
	}
	ae = ad
B:
	bj = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	af = bj
C:
	if af != 0 {
		goto g
	}
	ag = 0
	l = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if l&4096 != 0 {
		I = ag
		goto h
	}
	if l&512 != 0 {
		ai = l
		goto D
	}
	ah = c + 84
	*(*int32)(unsafe.Add(a, uint32(ah))) = l | 256
	Fn2199(m, c)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bl
D:
	if ai&4096 != 0 {
		I = ag
		goto h
	}
	aj = 1
	bm = Fn2667(m, c, aj, aj)
	a = m.M
	I = bm
h:
	if -1 < I {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	if n&ak != 0 {
		b = -1
		goto a
	}
	J = -1
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	al = bn + J
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		b = J
		goto a
	}
	Fn2144(m, n)
	a = m.M
	b = J
a:
	m.G0 = g + 16
	return b
g:
	bo = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if bo != 131 {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bp == 20225472 {
		goto F
	}
E:
	K = Fn2167(m, d, l2)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	if o&am != 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	an = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto i
	}
	Fn2144(m, o)
	a = m.M
i:
	if K != 0 {
		goto G
	}
	b = -1
	goto a
x:
	bk = *(*int32)(unsafe.Add(a, uint32(c+132)))
	af = bk
	goto C
y:
	ad = ac
	goto z
A:
	ae = ac
	goto B
F:
	ao = *(*int32)(unsafe.Add(a, _consts[20]))
	h = *(*int32)(unsafe.Add(a, uint32(c+192)))
	i = ao + (h^int32(uint32(l2)>>3))&4095*12
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if bs != h {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	if bt != l2 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	if k != 0 {
		goto H
	}
	L = 1
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = L
l:
	bD = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = bD & -2
	if e == 0 {
		goto m
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(au+86))))
	if bE&2 != 0 {
		Q = at
		R = at
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(au+136)))
	if O == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+140)))
	if base.B2i32(bG != 0) == 0 {
		az = O
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d+4)))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, e, d, bH)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = av
	if p&av != 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto p
	}
	Fn2144(m, p)
	a = m.M
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	if q&ax != 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto q
	}
	Fn2144(m, q)
	a = m.M
q:
	if P != 0 {
		goto I
	}
	b = -1
	goto a
G:
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.B2i32(1073741823 < br) | K
	b = 0
	goto a
j:
	if h != 0 {
		j = h
		goto c
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+206))))
	if 999 < uint32(bu) {
		j = h
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bv != 20225472 {
		j = h
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if 100 < bw {
		j = h
		goto c
	}
	bx = Fn2617(m, ao, c)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c+192)))
	j = by
c:
	bz = Fn2632(m, c, l2, l3)
	a = m.M
	if -1 < bz {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto l
H:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(ap < 1073741824) {
		L = k | 1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ap + 1
	L = k
	goto k
J:
	if j == 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bA != 20225472 {
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if 100 < bB {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23]))) = bC & -2
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + 1
K:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))) = j
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24]))) = l2
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = as
	if as != 0 {
		goto b
	}
	Fn2144(m, N)
	a = m.M
b:
	goto l
n:
	aA = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if aA&4 == 0 {
		aB = aA
		goto L
	}
	bL = Fn1902(m, d, l2, g+12)
	a = m.M
	if bL != 0 {
		goto M
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+84)))
	aB = bM
L:
	if aB&16 == 0 {
		goto N
	}
	aJ = d + -12
O:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == 0 {
		goto d
	}
	aL = -1
	aM = Fn1783(m, aK, l2, l3)
	a = m.M
	if aL < aM {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aN
	if u&aN != 0 {
		b = aL
		goto a
	}
	V = -1
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	aO = bS + V
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		b = V
		goto a
	}
	Fn2144(m, u)
	a = m.M
	b = V
	goto a
o:
	Q = az
	R = 1
	goto n
m:
	az = 0
	goto o
I:
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.B2i32(1073741823 < bK) | P
	b = 0
	goto a
r:
	if Q == 0 {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aR != 20185076 {
		goto R
	}
	w = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if aS < 1073741824 {
		goto S
	}
	aT = w | 1
T:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aT
	if x&1 != 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	aU = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto s
	}
	Fn2144(m, x)
	a = m.M
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV < 1073741824 {
		goto U
	}
	aW = c | 1
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aW
	z = 1
	if y&z != 0 {
		b = z
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	aX = bV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		b = z
		goto a
	}
	Fn2144(m, y)
	a = m.M
	b = z
	goto a
d:
	if R != 0 {
		goto r
	}
	b = 1
	goto a
N:
	U = *(*int32)(unsafe.Add(a, uint32(d+4)))
	t = *(*int32)(unsafe.Add(a, uint32(U+144)))
	if t == 0 {
		goto d
	}
	if -1 < t {
		aH = t
		goto W
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(U+16)))
	bR = *(*int32)(unsafe.Add(a, uint32(U+20)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aG = aF >> 31
	aH = (bQ+bR*(aF^aG-aG)+3)&-4 + t
W:
	aI = d + aH
	if aI == 0 {
		goto d
	}
	aJ = aI
	goto O
M:
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if S == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	bN = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.B2i32(1073741823 < bN) | S
	if r&1 != 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = bO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto t
	}
	Fn2144(m, r)
	a = m.M
t:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	T = 0
	if s&aD != 0 {
		b = T
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		b = T
		goto a
	}
	Fn2144(m, s)
	a = m.M
	b = T
	goto a
P:
	if aM == 0 {
		goto X
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	W = 0
	if v&aP != 0 {
		b = W
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	aQ = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		b = W
		goto a
	}
	Fn2144(m, v)
	a = m.M
	b = W
	goto a
X:
	if R != 0 {
		goto r
	}
	b = 1
	goto a
Q:
	if e == 0 {
		goto Y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	Z = 0
	if F&a7 != 0 {
		b = Z
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	a8 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		b = Z
		goto a
	}
	Fn2144(m, F)
	a = m.M
	b = Z
	goto a
R:
	if aR != 20185492 {
		goto Z
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if aY < 1073741824 {
		goto aa
	}
	aZ = A | 1
ab:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aZ
	if B&1 != 0 {
		goto u
	}
	bW = *(*int32)(unsafe.Add(a, uint32(B)))
	a0 = bW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto u
	}
	Fn2144(m, B)
	a = m.M
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1
	X = 0
	if C&a1 != 0 {
		b = X
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	a2 = bX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		b = X
		goto a
	}
	Fn2144(m, C)
	a = m.M
	b = X
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(w))) = aS + 1
	aT = w
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
	aW = c
	goto V
Z:
	Y = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, e, d, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = a3
	if D&a3 != 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(D)))
	a4 = bY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto v
	}
	Fn2144(m, D)
	a = m.M
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5
	if E&a5 != 0 {
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(E)))
	a6 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto w
	}
	Fn2144(m, E)
	a = m.M
w:
	if Y != 0 {
		goto ac
	}
	b = -1
	goto a
aa:
	*(*int32)(unsafe.Add(a, uint32(A))) = aY + 1
	aZ = A
	goto ab
ac:
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.B2i32(1073741823 < b0) | Y
	b = 0
	goto a
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[15]))
	b5 = Fn4103(m, b4, 17049664, g)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, _consts[15]))
	b7 = Fn4122(m, b6)
	a = m.M
	if b7 == b3 {
		goto e
	}
	b8 = 0
	f = Fn4125(m)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, _consts[15]))
	ca = Fn4118(m, f, b9)
	a = m.M
	if ca == b8 {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if cb != 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if cc != 0 {
		goto f
	}
	cd = Fn2171(m, f, 20294932, l2)
	a = m.M
	if cd != 0 {
		goto ad
	}
	ce = Fn2171(m, f, 20295528, d)
	a = m.M
	if ce == 0 {
		goto f
	}
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
ae:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	if G&bb == 0 {
		goto af
	}
	b = -1
	goto a
e:
	goto ae
f:
	Fn4105(m, f)
	a = m.M
	goto e
af:
	aa = -1
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	bc = cf + aa
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		b = aa
		goto a
	}
	Fn2144(m, G)
	a = m.M
	b = aa
	goto a
}
func Fn2282(m *base.Module) int32 {
	a := m.M
	var a4, a5, c, O, P, a6, Q, a7, a8, a9, x, R, S, T, U, V int32
	var ba, y, z, W, X, Y, Z, aa, bb, A, B, ab, ac, ad, ae, af int32
	var bc, ag, bd, be, bf, bg, ah, bh, bi, bj, ai, bk, bl, bm, aj, bn int32
	var bo, bp, ak, bq, br, bs, al, bt, bu, bv, am, bw, bx, by, an, bz int32
	var bA, bB, ao, bC, bD, bE, ap, bF, bG, bH, aq, bI, bJ, bK, ar, bL int32
	var bM, bN, as, bO, bP, bQ, at, bR, bS, bT, au, bU, bV, bW, av, bX int32
	var bY, bZ, aw, b0, b1, b2, ax, b3, b4, b5, ay, b6, b7, b8, az, b9 int32
	var ca, cb, aA, cc, cd, ce, aB, cf, cg, ch, aC, ci, cj, ck, aD, cl int32
	var cm, cn, aE, co, cp, cq, aF, cr, cs, ct, aG, cu, cv, cw, aH, cx int32
	var cy, cz, aI, cA, cB, cC, aJ, cD, cE, cF, aK, cG, cH, cI, aL, cJ int32
	var cK, cL, aM, aN, cM, f, aO, cN, d, cO, aP, C, aQ, cP, D, cQ int32
	var cR, cS, cT, cU, cV, j, aR, cW, aS, cX, g, aT, cY, e, cZ, aU int32
	var E, aV, c0, F, c1, c2, c3, c4, c5, c6, k, aW, c7, G, aX, aY int32
	var i, H, I, b, h, aZ, l int32
	var c8, c9, n, J, da, o, p, a0, db, dc, K, dd, q, r, a1, de int64
	var df, dg, s, L, dh, t, u, a2, di, dj, N, dk, v, w, a3, dl int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = a8, bd, cQ, cR, cS, cT, cU, cV, c1, c2, c3, c4, c5, c6
	a4 = 0
	a5 = m.G0
	c = a5 - 16
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[25]))
	P = base.B2i32(O != a4) & base.B2i32(O != 17113984)
	if P != 0 {
		goto b
	}
	a6 = 0
	Q = *(*int32)(unsafe.Add(a, _consts[26]))
	if Q == a6 {
		goto g
	}
	if Q != 20203648 {
		goto h
	}
g:
	a7 = *(*int32)(unsafe.Add(a, _consts[27]))
	if a7 != 0 {
		goto i
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = 1
	*(*int32)(unsafe.Add(a, _consts[26])) = 20203648
	Fn2284(m, 20203740)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, _consts[28]))
	x = a9
j:
	if 0 < x {
		S = x
		goto k
	}
	Fn2236(m, 20203740)
	a = m.M
	R = 16
	*(*int32)(unsafe.Add(a, _consts[28])) = R
	S = R
k:
	T = (16 - S) << 2
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[29])))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[29]))) = V
	ba = *(*int32)(unsafe.Add(a, _consts[28]))
	y = ba + -1
	*(*int32)(unsafe.Add(a, _consts[28])) = y
	if U == V {
		x = y
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = U
	z = y
l:
	if 0 < z {
		X = z
		goto m
	}
	Fn2236(m, 20203740)
	a = m.M
	W = 16
	*(*int32)(unsafe.Add(a, _consts[28])) = W
	X = W
m:
	Y = (16 - X) << 2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[29])))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[29]))) = aa
	bb = *(*int32)(unsafe.Add(a, _consts[28]))
	A = bb + -1
	*(*int32)(unsafe.Add(a, _consts[28])) = A
	if Z == aa {
		z = A
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = Z
	B = A
n:
	if 0 < B {
		ac = B
		goto o
	}
	Fn2236(m, 20203740)
	a = m.M
	ab = 16
	*(*int32)(unsafe.Add(a, _consts[28])) = ab
	ac = ab
o:
	ad = (16 - ac) << 2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[29])))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[29]))) = af
	bc = *(*int32)(unsafe.Add(a, _consts[28]))
	ag = bc + -1
	*(*int32)(unsafe.Add(a, _consts[28])) = ag
	if ae == af {
		B = ag
		goto n
	}
	bd = 0
	*(*int64)(unsafe.Add(a, _consts[31])) = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = ae
i:
	*(*int32)(unsafe.Add(a, _consts[25])) = 20203712
b:
	m.G0 = c + 16
	return P
h:
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[33]))
	if bf == be {
		goto p
	}
	bg = 0
	ah = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = bg
	if ah != 0 {
		b = ah
		goto a
	}
p:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[34]))
	if bi == bh {
		goto q
	}
	bj = 0
	ai = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = bj
	if ai != 0 {
		b = ai
		goto a
	}
q:
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[35]))
	if bl == bk {
		goto r
	}
	bm = 0
	aj = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = bm
	if aj != 0 {
		b = aj
		goto a
	}
r:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[36]))
	if bo == bn {
		goto s
	}
	bp = 0
	ak = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = bp
	if ak != 0 {
		b = ak
		goto a
	}
s:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[37]))
	if br == bq {
		goto t
	}
	bs = 0
	al = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = bs
	if al != 0 {
		b = al
		goto a
	}
t:
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[38]))
	if bu == bt {
		goto u
	}
	bv = 0
	am = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = bv
	if am != 0 {
		b = am
		goto a
	}
u:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[39]))
	if bx == bw {
		goto v
	}
	by = 0
	an = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = by
	if an != 0 {
		b = an
		goto a
	}
v:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[40]))
	if bA == bz {
		goto w
	}
	bB = 0
	ao = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, _consts[40])) = bB
	if ao != 0 {
		b = ao
		goto a
	}
w:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[41]))
	if bD == bC {
		goto x
	}
	bE = 0
	ap = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = bE
	if ap != 0 {
		b = ap
		goto a
	}
x:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[42]))
	if bG == bF {
		goto y
	}
	bH = 0
	aq = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = bH
	if aq != 0 {
		b = aq
		goto a
	}
y:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[43]))
	if bJ == bI {
		goto z
	}
	bK = 0
	ar = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = bK
	if ar != 0 {
		b = ar
		goto a
	}
z:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[44]))
	if bM == bL {
		goto A
	}
	bN = 0
	as = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = bN
	if as != 0 {
		b = as
		goto a
	}
A:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[45]))
	if bP == bO {
		goto B
	}
	bQ = 0
	at = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bQ
	if at != 0 {
		b = at
		goto a
	}
B:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[46]))
	if bS == bR {
		goto C
	}
	bT = 0
	au = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[46])) = bT
	if au != 0 {
		b = au
		goto a
	}
C:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[47]))
	if bV == bU {
		goto D
	}
	bW = 0
	av = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, _consts[47])) = bW
	if av != 0 {
		b = av
		goto a
	}
D:
	bX = 0
	bY = *(*int32)(unsafe.Add(a, _consts[48]))
	if bY == bX {
		goto E
	}
	bZ = 0
	aw = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bZ
	if aw != 0 {
		b = aw
		goto a
	}
E:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[49]))
	if b1 == b0 {
		goto F
	}
	b2 = 0
	ax = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = b2
	if ax != 0 {
		b = ax
		goto a
	}
F:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[50]))
	if b4 == b3 {
		goto G
	}
	b5 = 0
	ay = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = b5
	if ay != 0 {
		b = ay
		goto a
	}
G:
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[51]))
	if b7 == b6 {
		goto H
	}
	b8 = 0
	az = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = b8
	if az != 0 {
		b = az
		goto a
	}
H:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[52]))
	if ca == b9 {
		goto I
	}
	cb = 0
	aA = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = cb
	if aA != 0 {
		b = aA
		goto a
	}
I:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[53]))
	if cd == cc {
		goto J
	}
	ce = 0
	aB = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = ce
	if aB != 0 {
		b = aB
		goto a
	}
J:
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[54]))
	if cg == cf {
		goto K
	}
	ch = 0
	aC = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = ch
	if aC != 0 {
		b = aC
		goto a
	}
K:
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[55]))
	if cj == ci {
		goto L
	}
	ck = 0
	aD = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, _consts[55])) = ck
	if aD != 0 {
		b = aD
		goto a
	}
L:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[56]))
	if cm == cl {
		goto M
	}
	cn = 0
	aE = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = cn
	if aE != 0 {
		b = aE
		goto a
	}
M:
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[57]))
	if cp == co {
		goto N
	}
	cq = 0
	aF = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = cq
	if aF != 0 {
		b = aF
		goto a
	}
N:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[58]))
	if cs == cr {
		goto O
	}
	ct = 0
	aG = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = ct
	if aG != 0 {
		b = aG
		goto a
	}
O:
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[59]))
	if cv == cu {
		goto P
	}
	cw = 0
	aH = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[59])) = cw
	if aH != 0 {
		b = aH
		goto a
	}
P:
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[60]))
	if cy == cx {
		goto Q
	}
	cz = 0
	aI = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = cz
	if aI != 0 {
		b = aI
		goto a
	}
Q:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, _consts[61]))
	if cB == cA {
		goto R
	}
	cC = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = cC
	if aJ != 0 {
		b = aJ
		goto a
	}
R:
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[62]))
	if cE == cD {
		goto S
	}
	cF = 0
	aK = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = cF
	if aK != 0 {
		b = aK
		goto a
	}
S:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, _consts[63]))
	if cH == cG {
		goto T
	}
	cI = 0
	aL = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = cI
	if aL != 0 {
		b = aL
		goto a
	}
T:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[64]))
	if cK == cJ {
		goto U
	}
	cL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = cL
	if aM != 0 {
		b = aM
		goto a
	}
U:
	aN = 0
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aN)
	if cM != 0 {
		goto V
	}
	f = 8192
W:
	aO = c + 12
	cN = m.G0
	d = cN - 32
	m.G0 = d
	if f != 0 {
		goto X
	}
	j = 0
c:
	m.G0 = d + 32
	if j == 0 {
		goto Y
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if cW == 0 {
		G = j
		aX = f
		aY = aR
		goto d
	}
	i = j
	H = f
	I = aR
e:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66]))) = 3
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67]))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68]))) = i
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[69]))) = base.I64_extend_i32_u(I)&255<<32 | 282574488338432
	h = i
Z:
	aZ = h + 1616
	base.MemoryCopy(m, aZ, int32(17115648), int32(4640))
	*(*int32)(unsafe.Add(a, uint32(h+2092))) = h + 2096
	*(*int32)(unsafe.Add(a, uint32(h+2088))) = 20516928
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h+1632))) = l
	*(*int32)(unsafe.Add(a, uint32(h+1628))) = h
	Fn2283(m, h, aZ, l, l, l)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[25])) = h
	goto b
a:
	base.MemoryFill(m, b, int32(0), int32(6256))
	h = b
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = 6280
	Fn2215(m, 48, 17058280, c)
	a = m.M
	goto b
d:
	base.MemoryFill(m, G, int32(0), int32(6280))
	i = G
	H = aX
	I = aY
	goto e
Y:
	aS = 0
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(aS)
	if cX != 0 {
		goto ab
	}
	g = 8192
ac:
	aT = c + 14
	cY = m.G0
	e = cY - 32
	m.G0 = e
	if g != 0 {
		goto ad
	}
	k = 0
f:
	m.G0 = e + 32
	if k == 0 {
		goto aa
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	if c7 != 0 {
		i = k
		H = g
		I = aW
		goto e
	}
	G = k
	aX = g
	aY = aW
	goto d
V:
	f = 65536
	goto W
X:
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(cO)
	aP = 1
	C = Fn2253(m, f, f, aP, f, f, c+13, aO, d+28)
	a = m.M
	if C == 0 {
		goto ae
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(d+24))) = aQ
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 1
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	Fn2254(m, 17059022, d)
	a = m.M
ae:
	cP = 0
	c8 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, _consts[70])) = c8 + 1
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if D == cP {
		j = D
		goto c
	}
	cQ = 0
	c9 = *(*int64)(unsafe.Add(a, _consts[71]))
	n = base.I64_extend_i32_u(f)
	J = c9 + n
	*(*int64)(unsafe.Add(a, _consts[71])) = J
	da = *(*int64)(unsafe.Add(a, _consts[72]))
	o = da
af:
	if J <= o {
		goto ag
	}
	cR = 0
	p = *(*int64)(unsafe.Add(a, _consts[72]))
	if p == o {
		goto ah
	}
	a0 = p
ai:
	*(*int64)(unsafe.Add(a, _consts[72])) = a0
	if p != o {
		o = p
		goto af
	}
ag:
	cS = 0
	db = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, _consts[73])) = db + n
	cT = 0
	dc = *(*int64)(unsafe.Add(a, _consts[74]))
	K = dc + n
	*(*int64)(unsafe.Add(a, _consts[74])) = K
	dd = *(*int64)(unsafe.Add(a, _consts[75]))
	q = dd
aj:
	if K <= q {
		goto ak
	}
	cU = 0
	r = *(*int64)(unsafe.Add(a, _consts[75]))
	if r == q {
		goto al
	}
	a1 = r
am:
	*(*int64)(unsafe.Add(a, _consts[75])) = a1
	if r != q {
		q = r
		goto aj
	}
ak:
	cV = 0
	de = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, _consts[76])) = de + n
	j = D
	goto c
ah:
	a0 = J
	goto ai
al:
	a1 = K
	goto am
ab:
	g = 65536
	goto ac
ad:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cZ)
	aU = 1
	E = Fn2253(m, g, g, aU, g, g, c+15, aT, e+28)
	a = m.M
	if E == 0 {
		goto an
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = aV
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 1
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	Fn2254(m, 17059022, e)
	a = m.M
an:
	c0 = 0
	df = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, _consts[70])) = df + 1
	F = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if F == c0 {
		k = F
		goto f
	}
	c1 = 0
	dg = *(*int64)(unsafe.Add(a, _consts[71]))
	s = base.I64_extend_i32_u(g)
	L = dg + s
	*(*int64)(unsafe.Add(a, _consts[71])) = L
	dh = *(*int64)(unsafe.Add(a, _consts[72]))
	t = dh
ao:
	if L <= t {
		goto ap
	}
	c2 = 0
	u = *(*int64)(unsafe.Add(a, _consts[72]))
	if u == t {
		goto aq
	}
	a2 = u
ar:
	*(*int64)(unsafe.Add(a, _consts[72])) = a2
	if u != t {
		t = u
		goto ao
	}
ap:
	c3 = 0
	di = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, _consts[73])) = di + s
	c4 = 0
	dj = *(*int64)(unsafe.Add(a, _consts[74]))
	N = dj + s
	*(*int64)(unsafe.Add(a, _consts[74])) = N
	dk = *(*int64)(unsafe.Add(a, _consts[75]))
	v = dk
as:
	if N <= v {
		goto at
	}
	c5 = 0
	w = *(*int64)(unsafe.Add(a, _consts[75]))
	if w == v {
		goto au
	}
	a3 = w
av:
	*(*int64)(unsafe.Add(a, _consts[75])) = a3
	if w != v {
		v = w
		goto as
	}
at:
	c6 = 0
	dl = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, _consts[76])) = dl + s
	k = F
	goto f
aq:
	a2 = L
	goto ar
au:
	a3 = N
	goto av
}
func Fn2303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, j, ad, ae, bk, bl, bm, bn, bo, bp, bq, b, br, bs, c, k int32
	var bt, af, bu, bv, bw, bx, ag, ah, by, ai, aj, bz, ak, al, bA, E int32
	var am, an, r, ao, F, ap, aq, G, ar, bB, bC, as, bD, bE, at, au int32
	var av, aw, ax, H, s, I, J, t, K, u, ay, az, bF, aA, bG, bH int32
	var aB, g, aC, L, aD, aE, h, i, aF, N, bI, aG, aH, aI, aJ, bJ int32
	var bK, l, O, aK, aL, aM, aN, aO, v, d, aP, P, aQ, aR, aS, aT int32
	var Q, aU, bL, aV, bM, bN, aW, aX, bO, bP, aY, bQ, aZ, R, n, a0 int32
	var bR, f, a1, a2, a3, a4, w, bS, o, p, a5, a6, a7, a8, a9, S int32
	var T, q, ba, U, V, bb, bc, W, e, bd, be, bf, bT int32
	var x, bU, X, bV, y, z, bg, bW, bX, Y, bY, bZ, b0, Z, b1, A int64
	var B, bh, b2, b3, aa, b4, b5, b6, ab, b7, C, D, bi, b8, b9, ac int64
	var ca, cb int64
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = bj + 20
	if uint32(l3) < 2097153 {
		goto k
	}
	ad = 4194304
	if uint32(ad) < uint32(l3) {
		goto l
	}
	ae = ad
m:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bl = Fn2312(m, l2, ae, bk, j)
	a = m.M
	b = bl
a:
	if b == 0 {
		goto e
	}
	if l1 == 0 {
		goto n
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if br&4 == 0 {
		c = l2
		goto o
	}
n:
	bs = *(*int32)(unsafe.Add(a, uint32(b+32)))
	c = bs
o:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0+193))))
	af = b + 28
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+195))))
	bw = bu&254 | bv
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(b+32))) = c
	*(*uint8)(unsafe.Add(a, uint32(b+27))) = uint8(bt)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+194))))
	*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(bx)
	ag = -1
	ah = (b + ag) & -4194304
	by = base.I32_div_s(b-ah+-124, int32(60))
	ai = 15
	aj = ah + by<<(uint(ai)%32)
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = bz << (uint(ai) % 32)
	if 32767 < uint32(c+ag) {
		r = 0
		goto p
	}
	al = 0
	bA = base.I32_rem_u_s(aj, c)
	E = c - bA
	if uint32(ak) < uint32(E+c) {
		goto q
	}
	am = E
r:
	if uint32(c) <= uint32(E) {
		goto s
	}
	an = am
t:
	r = an
p:
	if uint32(c) < 4 {
		F = r
		goto f
	}
	if 64 < uint32(c) {
		goto u
	}
	F = r + c*3
f:
	ap = (F + 15) & -16
	*(*int32)(unsafe.Add(a, uint32(b+36))) = aj + ap
	if c&(c+-1) != 0 {
		goto v
	}
	aq = base.I32_ctz(c)
w:
	*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(aq)
	G = base.I32_div_u_s(ak-ap, c)
	*(*uint16)(unsafe.Add(a, uint32(b+12))) = uint16(G)
	ar = b + 15
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	as = 1
	bD = bB&254 | int32(uint32(bC)>>(uint(as)%32))&as
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bE != 0 {
		goto b
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	if uint32(G&65535) <= uint32(at) {
		goto b
	}
	au = (G - at) & 65535
	if 4095 < uint32(c) {
		H = 4
		goto x
	}
	av = base.I32_div_u_s(int32(4096), c&65535)
	aw = 4
	if uint32(aw) < uint32(av) {
		goto y
	}
	ax = aw
z:
	H = ax
x:
	if uint32(H) < uint32(au) {
		goto A
	}
	s = au
B:
	I = *(*int32)(unsafe.Add(a, uint32(b+36)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	t = I + c*J
	K = I + (s+J+-1)*c
	if uint32(K) < uint32(t) {
		goto C
	}
	u = 0
D:
	*(*int32)(unsafe.Add(a, uint32(t+u))) = I + c*(J+1) + u
	ay = u + c
	if uint32(t+ay) <= uint32(K) {
		u = ay
		goto D
	}
C:
	az = b + 16
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	*(*int32)(unsafe.Add(a, uint32(az))) = t
	aA = b + 10
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	bH = bG + s
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(bH)
	aB = s * c
	if aB == 0 {
		goto b
	}
	x = base.I64_extend_i32_u(aB)
	g = k + 576
	if uint32(g) < 20199488 {
		goto g
	}
	if 20203648 <= uint32(g) {
		goto g
	}
	aC = k + 592
	bU = *(*int64)(unsafe.Add(a, uint32(aC)))
	X = bU + x
	*(*int64)(unsafe.Add(a, uint32(aC))) = X
	L = k + 584
	bV = *(*int64)(unsafe.Add(a, uint32(L)))
	y = bV
E:
	if X <= y {
		goto F
	}
	z = *(*int64)(unsafe.Add(a, uint32(L)))
	if z == y {
		goto G
	}
	bg = z
H:
	*(*int64)(unsafe.Add(a, uint32(L))) = bg
	if z != y {
		y = z
		goto E
	}
F:
	bW = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bW + x
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = h + 488
	if uint32(i) < 20199488 {
		goto h
	}
	if 20203648 <= uint32(i) {
		goto h
	}
	aF = h + 504
	b0 = *(*int64)(unsafe.Add(a, uint32(aF)))
	Z = b0 + 1
	*(*int64)(unsafe.Add(a, uint32(aF))) = Z
	N = h + 496
	b1 = *(*int64)(unsafe.Add(a, uint32(N)))
	A = b1
I:
	if Z <= A {
		goto J
	}
	B = *(*int64)(unsafe.Add(a, uint32(N)))
	if B == A {
		goto K
	}
	bh = B
L:
	*(*int64)(unsafe.Add(a, uint32(N))) = bh
	if B != A {
		A = B
		goto I
	}
J:
	b2 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = b2 + 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = bI
M:
	aJ = 73
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if bJ&4 != 0 {
		v = aJ
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+32)))
	l = bK + 3
	O = int32(uint32(l) >> 2)
	if 19 < uint32(l) {
		goto N
	}
	aK = 1
	if 7 < uint32(l) {
		goto O
	}
	aL = aK
P:
	v = aL
d:
	d = aI + 2864 + v*24
	if uint32(d) < 20199488 {
		goto i
	}
	if 20203648 <= uint32(d) {
		goto i
	}
	aP = d + 16
	b6 = *(*int64)(unsafe.Add(a, uint32(aP)))
	ab = b6 + 1
	*(*int64)(unsafe.Add(a, uint32(aP))) = ab
	P = d + 8
	b7 = *(*int64)(unsafe.Add(a, uint32(P)))
	C = b7
Q:
	if ab <= C {
		goto R
	}
	D = *(*int64)(unsafe.Add(a, uint32(P)))
	if D == C {
		goto S
	}
	bi = D
T:
	*(*int64)(unsafe.Add(a, uint32(P))) = bi
	if D != C {
		C = D
		goto Q
	}
R:
	b8 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = b8 + 1
U:
	if l1 == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aT = base.B2i32(aS == 32776)
	Q = b + 14
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aT == aU&1 {
		aY = aU
		goto V
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+44)))
	aV = bL + 176
	bM = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	aW = bM * bN
	if aS == 32776 {
		goto W
	}
	aX = 0 - aW
X:
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aY = bP
V:
	bQ = aY&254 | aT
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bQ)
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b+52))) = aZ
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	if R == aZ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R+52))) = b
Z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 512 < uint32(n) {
		goto c
	}
	a0 = n + 3
	bR = *(*int32)(unsafe.Add(a, uint32(l0+a0&-4+196)))
	if bR == b {
		goto c
	}
	f = int32(uint32(a0) >> 2)
	if uint32(n) < 5 {
		q = 0
		goto aa
	}
	if 16 < uint32(n) {
		goto ab
	}
	a4 = (f + 1) & 14
ac:
	w = l1 + -12
ad:
	bS = *(*int32)(unsafe.Add(a, uint32(w+8)))
	o = bS + 3
	p = int32(uint32(o) >> 2)
	if 19 < uint32(o) {
		goto ae
	}
	a5 = 1
	if 7 < uint32(o) {
		goto af
	}
	a6 = a5
ag:
	S = a6
j:
	if uint32(w) <= uint32(l0+712) {
		goto ah
	}
	if a4 == S {
		w = w + -12
		goto ad
	}
ah:
	if uint32(p) < uint32(f) {
		goto ai
	}
	T = f
aj:
	if uint32(f) < uint32(T) {
		goto c
	}
	q = T
aa:
	ba = f - q
	U = (ba + 1) & 7
	if U == 0 {
		W = q
		goto ak
	}
	V = q<<2 + l0 + 196
	bb = U
al:
	*(*int32)(unsafe.Add(a, uint32(V))) = b
	bc = bb + -1
	if bc != 0 {
		V = V + 4
		bb = bc
		goto al
	}
	W = q + U
ak:
	if uint32(ba) < 7 {
		goto c
	}
	e = l0 + W<<2
	bd = f - W + 1
am:
	*(*int32)(unsafe.Add(a, uint32(e+224))) = b
	*(*int32)(unsafe.Add(a, uint32(e+220))) = b
	*(*int32)(unsafe.Add(a, uint32(e+216))) = b
	*(*int32)(unsafe.Add(a, uint32(e+212))) = b
	*(*int32)(unsafe.Add(a, uint32(e+208))) = b
	*(*int32)(unsafe.Add(a, uint32(e+204))) = b
	*(*int32)(unsafe.Add(a, uint32(e+200))) = b
	*(*int32)(unsafe.Add(a, uint32(e+196))) = b
	be = bd + -8
	if be != 0 {
		e = e + 32
		bd = be
		goto am
	}
c:
	bf = l0 + 164
	bT = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bT + 1
e:
	return b
k:
	if 4096 < uint32(l2) {
		goto an
	}
	bm = Fn2313(m, l0, l2, l2, j)
	a = m.M
	b = bm
	goto a
l:
	ae = l3
	goto m
an:
	if !(32768 < uint32(l2)) {
		bn = Fn2313(m, l0, 262144, l2, j)
		a = m.M
		b = bn
		goto a
	}
	if !(2097152 < uint32(l2)) {
		bo = Fn2313(m, l0, l2, l2, j)
		a = m.M
		b = bo
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bq = Fn2312(m, l2, l3, bp, j)
	a = m.M
	b = bq
	goto a
q:
	am = al
	goto r
s:
	an = al
	goto t
u:
	if uint32(c) < 513 {
		goto ao
	}
	ao = 0
ap:
	F = r + ao
	goto f
ao:
	ao = c
	goto ap
v:
	aq = 0
	goto w
y:
	ax = av
	goto z
A:
	s = H
	goto B
g:
	aD = k + 592
	bX = *(*int64)(unsafe.Add(a, uint32(aD)))
	Y = bX + x
	*(*int64)(unsafe.Add(a, uint32(aD))) = Y
	aE = k + 584
	bY = *(*int64)(unsafe.Add(a, uint32(aE)))
	if Y <= bY {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(aE))) = Y
aq:
	bZ = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bZ + x
	goto b
G:
	bg = X
	goto H
h:
	aG = h + 504
	b3 = *(*int64)(unsafe.Add(a, uint32(aG)))
	aa = b3 + 1
	*(*int64)(unsafe.Add(a, uint32(aG))) = aa
	aH = h + 496
	b4 = *(*int64)(unsafe.Add(a, uint32(aH)))
	if aa <= b4 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(aH))) = aa
ar:
	b5 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = b5 + 1
	aI = h
	goto M
K:
	bh = Z
	goto L
N:
	if 32771 < uint32(l) {
		v = aJ
		goto d
	}
	if uint32(l) < 68 {
		goto as
	}
	aM = O
at:
	aN = aM + -1
	aO = base.I32_clz(aN)
	v = int32(uint32(aN)>>(uint(29-aO)%32))&3 - aO<<2 + 121
	goto d
O:
	aL = (O + aK) & 14
	goto P
as:
	aM = (O + 3) & 60
	goto at
i:
	aQ = d + 16
	b9 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	ac = b9 + 1
	*(*int64)(unsafe.Add(a, uint32(aQ))) = ac
	aR = d + 8
	ca = *(*int64)(unsafe.Add(a, uint32(aR)))
	if ac <= ca {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(aR))) = ac
au:
	cb = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cb + 1
	goto U
S:
	bi = ab
	goto T
W:
	aX = aW
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = b
	goto Z
ab:
	if uint32(n) < 65 {
		goto av
	}
	a1 = f
aw:
	a2 = a1 + -1
	a3 = base.I32_clz(a2)
	a4 = int32(uint32(a2)>>(uint(29-a3)%32))&3 - a3<<2 + 121
	goto ac
av:
	a1 = (f + 3) & 60
	goto aw
ae:
	if uint32(o) <= 32771 {
		goto ax
	}
	S = 73
	goto j
af:
	a6 = (p + a5) & 14
	goto ag
ax:
	if uint32(o) < 68 {
		goto ay
	}
	a7 = p
az:
	a8 = a7 + -1
	a9 = base.I32_clz(a8)
	S = int32(uint32(a8)>>(uint(29-a9)%32))&3 - a9<<2 + 121
	goto j
ay:
	a7 = (p + 3) & 60
	goto az
ai:
	T = p + 1
	goto aj
}
func Fn2680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, bu, bv, R, bw, bx, by, S, l, T, U, bz, bA, bB, V, A int32
	var W, X, bC, Y, Z, n, aa, ab, ac, o, ad, ae, af, ag, bD, ah int32
	var p, ai, aj, bE, ak, q, al, am, an, r, ao, ap, bF, bG, bH, aq int32
	var B, ar, as, bI, at, au, s, av, aw, ax, t, ay, az, aA, b, bJ int32
	var bK, aB, aC, aD, aE, aF, c, bL, bM, aG, aH, aI, aJ, aK, bN, aL int32
	var u, aM, aN, bO, bP, aO, C, aP, aQ, bQ, aR, aS, v, aT, aU, aV int32
	var bR, aW, aX, d, aY, h, aZ, bS, bT, bU, bV, bW, D, w, bX, a0 int32
	var E, bY, F, a1, a2, a3, a4, a5, bZ, G, H, a6, b0, b1, a7, x int32
	var b2, a8, a9, i, e, b3, ba, bb, b4, bc, bd, b5, b6, be, b7, bf int32
	var bg, f, bh, j, bi, b8, b9, ca, cb, cc, I, y, cd, bj, J, ce int32
	var K, bk, bl, bm, bn, bo, L, N, cf, O, P, bp, cg, ch, bq, z int32
	var ci, br, bs, k, g, cj, bt int32
	var ck, cl int64
	_, _, _, _, _, _ = b0, b2, b3, cg, ci, cj
	Q = *(*int32)(unsafe.Add(a, uint32(l1+168)))
	if Q == 0 {
		goto f
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	R = bv + 88
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bu
	Fn2681(m, l1, Q)
	a = m.M
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	S = by + 88
	l = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bw
	if l == bx {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto f
	}
	Fn2144(m, l)
	a = m.M
f:
	if l3 != 0 {
		goto s
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if bz&2 == 0 {
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, _consts[20]))
	bB = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	V = bB + -1
	A = bA + V*28
	W = A + 91548
	if 10 < uint32(V) {
		goto u
	}
	X = A + 97240
v:
	bC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	if bC == l1 {
		goto w
	}
	Y = X
x:
	Z = Y + 16
	n = *(*int32)(unsafe.Add(a, uint32(Z)))
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab == 0 {
		af = n
		goto j
	}
c:
	ag = l1 + 84
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bD&2 != 0 {
		goto g
	}
	ah = l1 + 168
	p = *(*int32)(unsafe.Add(a, uint32(ah)))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto g
	}
	Fn2144(m, p)
	a = m.M
g:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bE&2 != 0 {
		goto a
	}
	ak = l1 + 172
	q = *(*int32)(unsafe.Add(a, uint32(ak)))
	if q == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto a
	}
	Fn2144(m, q)
	a = m.M
a:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if bN&2 != 0 {
		goto y
	}
	aL = l1 + 180
	u = *(*int32)(unsafe.Add(a, uint32(aL)))
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN == 0 {
		aV = u
		goto k
	}
d:
	if l3 != 0 {
		goto z
	}
	bR = Fn2607(m, l0, l1)
	a = m.M
	aW = bR + 24
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX == 0 {
		goto A
	}
	d = aX
B:
	aY = d + 8
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	if h == 20198636 {
		F = d
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(aZ+84)))
	if -1 < bS {
		goto l
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(h+84))))
	if bT&2 == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, _consts[20]))
	bV = Fn2607(m, bU, h)
	a = m.M
	D = bV + 24
D:
	w = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bX = *(*int32)(unsafe.Add(a, uint32(D)))
	if bX != d {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = w
E:
	*(*int32)(unsafe.Add(a, uint32(aY))) = 20198636
	a0 = d + 20
	E = *(*int32)(unsafe.Add(a, uint32(a0)))
	if E == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E+24))) = w
F:
	if w == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w+20))) = E
G:
	*(*int64)(unsafe.Add(a, uint32(a0))) = 0
	bY = *(*int32)(unsafe.Add(a, uint32(aW)))
	F = bY
C:
	if F != 0 {
		d = F
		goto B
	}
A:
	if l2 != 0 {
		goto H
	}
	a1 = 97240
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l0+a1+a3*28))) = 0
	if l2 != 0 {
		goto J
	}
	a4 = a2 + 202
K:
	a5 = a4 << 4
	ck = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[77]))) = ck + -1
	if l2 == 0 {
		goto L
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78]))) = bZ + -1
	return
s:
	an = l1 + 176
	r = *(*int32)(unsafe.Add(a, uint32(an)))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
h:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if bF&2 == 0 {
		goto M
	}
	bG = *(*int32)(unsafe.Add(a, _consts[20]))
	bH = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	aq = bH + -1
	B = bG + aq*28
	ar = B + 91548
	if 10 < uint32(aq) {
		goto N
	}
	as = B + 97240
O:
	bI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[21])))
	if bI == l1 {
		goto P
	}
	at = as
Q:
	au = at + 16
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	if s == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw == 0 {
		aA = s
		goto m
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l1+168)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if bJ&2 == 0 {
		goto R
	}
	if b == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bK != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1+168))) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC == 0 {
		goto n
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1+172)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if bL&2 == 0 {
		goto T
	}
	if c == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bM != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1+172))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH == 0 {
		goto o
	}
	goto a
j:
	Fn2144(m, af)
	a = m.M
	goto c
t:
	ac = l1 + 132
	o = *(*int32)(unsafe.Add(a, uint32(ac)))
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto c
	}
	af = o
	goto j
u:
	X = W
	goto v
w:
	Y = W
	goto x
m:
	Fn2144(m, aA)
	a = m.M
	goto e
M:
	ax = l1 + 132
	t = *(*int32)(unsafe.Add(a, uint32(ax)))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto e
	}
	aA = t
	goto m
N:
	as = ar
	goto O
P:
	at = ar
	goto Q
n:
	Fn2144(m, b)
	a = m.M
	goto b
R:
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1+168))) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	if aF != 0 {
		goto b
	}
	goto n
S:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	Fn2144(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+168))) = aD
	goto b
o:
	Fn2144(m, c)
	a = m.M
	goto a
T:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1+172))) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto a
	}
	goto o
U:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	Fn2144(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+172))) = aI
	goto a
k:
	Fn2144(m, aV)
	a = m.M
	goto d
y:
	bO = *(*int32)(unsafe.Add(a, _consts[20]))
	bP = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	aO = bP + -1
	C = bO + aO*28
	aP = C + 91548
	if 10 < uint32(aO) {
		goto V
	}
	aQ = C + 97240
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	if bQ == l1 {
		goto X
	}
	aR = aQ
Y:
	aS = aR + 20
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto d
	}
	aV = v
	goto k
V:
	aQ = aP
	goto W
X:
	aR = aP
	goto Y
i:
	return
z:
	bb = l1 + 84
	b4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = b4 & -4097
	bc = l1 + 192
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd == 0 {
		goto Z
	}
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b6+bd&4095<<2)+uint32(_consts[79]))) = b5
Z:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(bc))) = be
	b7 = Fn2607(m, l0, l1)
	a = m.M
	bf = b7 + 24
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg == be {
		goto aa
	}
	f = bg
ab:
	bh = f + 8
	j = *(*int32)(unsafe.Add(a, uint32(bh)))
	if j == 20198636 {
		K = f
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bi+84)))
	if -1 < b8 {
		goto p
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(j+84))))
	if b9&2 == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, _consts[20]))
	cb = Fn2607(m, ca, j)
	a = m.M
	I = cb + 24
ad:
	y = *(*int32)(unsafe.Add(a, uint32(f+24)))
	cd = *(*int32)(unsafe.Add(a, uint32(I)))
	if cd != f {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = y
ae:
	*(*int32)(unsafe.Add(a, uint32(bh))) = 20198636
	bj = f + 20
	J = *(*int32)(unsafe.Add(a, uint32(bj)))
	if J == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J+24))) = y
af:
	if y == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(y+20))) = J
ag:
	*(*int64)(unsafe.Add(a, uint32(bj))) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(bf)))
	K = ce
ac:
	if K != 0 {
		f = K
		goto ab
	}
aa:
	if l2 != 0 {
		goto ah
	}
	bk = 97240
ai:
	bl = l1 + 180
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l0+bk+bn*28))) = 0
	if l2 != 0 {
		goto aj
	}
	bo = bm + 202
ak:
	L = bo << 4
	cl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[77]))) = cl + -1
	N = 0
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[80]))) = N
	*(*int32)(unsafe.Add(a, uint32(bl))) = N
	if l2 == N {
		goto al
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78]))) = cf + -1
	return
l:
	bW = *(*int32)(unsafe.Add(a, uint32(aZ+104)))
	D = h + bW
	goto D
H:
	a1 = 91548
	goto I
J:
	a4 = a3
	goto K
L:
	G = l0 + 97520
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
	if H != 0 {
		goto am
	}
	a6 = 1
an:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))) = uint8(a6)
	if H != 0 {
		b0 = Fn4595(m, G, -1, 1)
		a = m.M
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82])))
	a7 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82]))) = a7
	if a7 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))) = 0
ao:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
	b2 = base.B2i32(x == 1)
	if x == 1 {
		goto ap
	}
	a8 = x
aq:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))) = uint8(a8)
	if x == 1 {
		goto i
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
	if a9&1 == 0 {
		goto q
	}
	i = a9
ar:
	if i&2 == 0 {
		goto as
	}
	Fn4674(m, G, 1904, G)
	a = m.M
at:
	return
am:
	a6 = H
	goto an
ap:
	a8 = 0
	goto aq
q:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	goto q
as:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
	b3 = base.B2i32(e == i&255)
	if e == i&255 {
		goto av
	}
	ba = e
aw:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))) = uint8(ba)
	if e == i&255 {
		goto at
	}
	if e&1 != 0 {
		i = e
		goto ar
	}
	goto au
av:
	ba = 0
	goto aw
p:
	cc = *(*int32)(unsafe.Add(a, uint32(bi+104)))
	I = j + cc
	goto ad
ah:
	bk = 91548
	goto ai
aj:
	bo = bn
	goto ak
al:
	O = l0 + 97520
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
	if P != 0 {
		goto ax
	}
	bp = 1
ay:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))) = uint8(bp)
	if P != 0 {
		cg = Fn4595(m, O, -1, 1)
		a = m.M
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82])))
	bq = ch + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82]))) = bq
	if bq != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))) = 0
az:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
	ci = base.B2i32(z == 1)
	if z == 1 {
		goto aA
	}
	br = z
aB:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))) = uint8(br)
	if z == 1 {
		goto i
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
	if bs&1 == 0 {
		goto r
	}
	k = bs
aC:
	if k&2 == 0 {
		goto aD
	}
	Fn4674(m, O, 1904, O)
	a = m.M
aE:
	goto i
ax:
	bp = P
	goto ay
aA:
	br = 0
	goto aB
r:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	goto r
aD:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))))
	cj = base.B2i32(g == k&255)
	if g == k&255 {
		goto aG
	}
	bt = g
aH:
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))) = uint8(bt)
	if g == k&255 {
		goto aE
	}
	if g&1 != 0 {
		k = g
		goto aC
	}
	goto aF
aG:
	bt = 0
	goto aH
}
func Fn3099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, bC, aQ, c, e, Y, aR, bD, h, bE, b, Z, bF, bG, aS, aa int32
	var bH, s, B, aT, aU, ab, ac, t, ad, g, ae, aV, af, i, ag, ah int32
	var ai, C, aj, D, bI, bJ, bK, E, j, p, u, ak, aW, aX, aY, z int32
	var bL, aZ, al, F, bM, a0, am, G, bN, an, a1, ao, a2, a3, ap, v int32
	var aq, d, H, a4, bO, bP, bQ, bR, bS, bT, bU, a5, ar, w, as, x int32
	var a6, bV, n, a7, bW, bX, bY, bZ, b0, b1, b2, I, a8, a9, at, ba int32
	var b3, b4, au, b5, b6, b7, b8, bb, av, aw, J, K, b9, ca, cb, L int32
	var bc, bd, be, q, ax, f, ay, az, cc, cd, aA, bf, ce, aB, cf, cg int32
	var aC, aD, ch, ci, bg, bh, cj, ck, N, y, cl, o, bi, cm, cn, co int32
	var cp, cq, cr, cs, O, bj, bk, aE, bl, ct, cu, bm, cv, aF, P, aG int32
	var cw, cx, aH, bn, cy, aI, cz, cA, aJ, Q, aK, aL, bo, bp, bq, br int32
	var aM, R, bs, bt, S, cB, cC, T, bu, bv, A, U, bw, bx, k, l int32
	var aN, V, by, bz, W, bA, bB, aO, cD, cE, aP, cF, r int32
	_ = bH
	X = 0
	bC = m.G0
	aQ = 16
	c = bC - aQ
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+aQ)))
	if Y&32 == X {
		goto F
	}
	if Y&64 != 0 {
		goto G
	}
	aR = 28
H:
	h = l0 + aR
I:
	if e != 0 {
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, _consts[84]))
	r = bE
b:
	m.G0 = c + 16
	return r
F:
	bD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	h = bD
	goto I
G:
	aR = 20
	goto H
J:
	b = Fn743(m, e, 0)
	a = m.M
	if b == 0 {
		r = 0
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if Z == 0 {
		aS = b
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if bF == 0 {
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z+20)))
	aa = bG
L:
	if e < 1 {
		aN = aa
		goto h
	}
	bH = base.B2i32(l2 == 256)
	if l2 == 256 {
		goto M
	}
	s = 17038089
N:
	if l2 == 256 {
		goto O
	}
	B = 16897990
P:
	aT = 2
	aU = 0
	ab = int32(uint32(Y)>>(uint(aT)%32))&7 + -1
	ac = b + 268
	t = b + 260
	ad = aa
	g = aU
	ae = aU
Q:
	aV = g << 2
	af = g << 1
	i = 0
	ag = h + 4 + aV
	ah = af
	ai = h + aT + af
	C = h + aV
	aj = h + af
	D = g
R:
	switch ab {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	E = bK
q:
	j = ad + i
	if uint32(E) < uint32(l2) {
		goto U
	}
	p = g + i
	u = p + 1
	if u < e {
		goto V
	}
	ak = u
W:
	switch ab {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	aY = 0
	if e <= u {
		v = aY
		goto c
	}
	am = ag
	G = D
Z:
	bN = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(bN) < uint32(l2) {
		an = G
		goto r
	}
	if e <= G+2 {
		v = aY
		goto c
	}
	am = am + 4
	G = G + 1
	goto Z
p:
	aa = aS
	goto L
K:
	aS = Z + 16
	goto p
h:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bz
	if bz != 0 {
		goto i
	}
	Fn2144(m, V)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bA {
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bB
	if bB != 0 {
		goto j
	}
	Fn2144(m, W)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if aO == 0 {
		aP = b
		goto s
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cD == 0 {
		goto aa
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aO+20)))
	aP = cE
s:
	cF = Fn744(m, b, aN-aP)
	a = m.M
	r = cF
	goto b
M:
	s = 17038115
	goto N
O:
	B = 17002235
	goto P
ab:
	aN = k
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(ac))) = aq
	if ae != 0 {
		as = ae
		goto ac
	}
	a4 = 1
	if l1 == 0 {
		ar = a4
		goto l
	}
	bO = Fn12679(m, l1, 16798100)
	a = m.M
	if bO == 0 {
		ar = a4
		goto l
	}
	bP = Fn12679(m, l1, 16918738)
	a = m.M
	if bP != 0 {
		goto ad
	}
	w = 2
e:
	as = w
ac:
	switch as + -1 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	default:
		q = p
		ax = j
	case 6:
		goto aj
	}
ak:
	f = Fn3101(m, l1, c+12, B, s, l0, c+8, q, d, c+4)
	a = m.M
	if f == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q <= ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	az = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if az == 0 {
		aA = b
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cc == 0 {
		goto am
	}
	cd = *(*int32)(unsafe.Add(a, uint32(az+20)))
	aA = cd
t:
	bf = 0
	ce = Fn746(m, b, q-ay)
	a = m.M
	if ce < bf {
		aD = bf
		goto an
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if aB == 0 {
		aC = b
		goto u
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cf == 0 {
		goto ao
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	aC = cg
u:
	aD = aC + (ax - aA)
an:
	if aD != 0 {
		bg = aD
		goto v
	}
m:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	if b == 0 {
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if R == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bt
	if bt != 0 {
		goto n
	}
	Fn2144(m, R)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, _consts[20]))
	cB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[85])))
	if cB != 0 {
		goto ap
	}
	cC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[85]))) = 1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[86]))) = b
aq:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bv
	if bv != 0 {
		goto o
	}
	Fn2144(m, T)
	a = m.M
o:
	A = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U == A {
		r = A
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bw {
		r = A
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bx
	if bx != 0 {
		r = A
		goto b
	}
	Fn2144(m, U)
	a = m.M
	r = A
	goto b
c:
	aq = v
	d = ak
	H = ak + -1
	goto k
ar:
	aN = ad + ap
	goto h
T:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	E = bJ
	goto q
S:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h+g+i))))
	E = bI
	goto q
U:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(E)
	ao = 2
	a2 = 4
	a3 = 1
	ap = i + a3
	if g+ap < e {
		i = ap
		ag = ag + a2
		ah = ah + ao
		ai = ai + ao
		C = C + a2
		aj = aj + ao
		D = D + a3
		goto R
	}
	goto ar
V:
	ak = e
	goto W
r:
	a1 = 1
	aq = a1
	d = an + a1
	H = an
	goto k
as:
	al = ai
	F = D
at:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if uint32(bM) < uint32(l2&65535) {
		an = F
		goto r
	}
	a0 = 2
	if e <= F+a0 {
		v = aW
		goto c
	}
	al = al + a0
	F = F + 1
	goto at
au:
	z = u
av:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(h+z))))
	if uint32(bL) < uint32(l2) {
		goto aw
	}
	aZ = z + 1
	if e <= aZ {
		v = aX
		goto c
	}
	z = aZ
	goto av
X:
	aX = 0
	if e <= u {
		v = aX
		goto c
	}
	goto au
Y:
	aW = 0
	if u < e {
		goto as
	}
	v = aW
	goto c
aw:
	aq = 1
	d = z
	H = z + -1
	goto k
l:
	w = ar
	goto e
ad:
	bQ = Fn12679(m, l1, 16936858)
	a = m.M
	if bQ == 0 {
		w = 3
		goto e
	}
	bR = Fn12679(m, l1, 16916140)
	a = m.M
	if bR == 0 {
		w = 4
		goto e
	}
	bS = Fn12679(m, l1, 16936819)
	a = m.M
	if bS == 0 {
		w = 5
		goto e
	}
	bT = Fn12679(m, l1, 16809078)
	a = m.M
	if bT == 0 {
		w = 6
		goto e
	}
	bU = Fn12679(m, l1, 16936836)
	a = m.M
	if bU != 0 {
		goto ax
	}
	a5 = 7
ay:
	ar = a5
	goto l
ax:
	a5 = 8
	goto ay
a:
	if l < e {
		ad = k
		g = l
		ae = as
		goto Q
	}
	goto ab
x:
	if aM != 0 {
		k = aM
		l = d
		goto a
	}
	goto d
az:
	bb = H + 1
	av = ah
	aw = C
	J = p
	K = j
aA:
	switch ab {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aw)))
	L = cb
y:
	if uint32(L+-56576) < 4294967168 {
		q = J
		ax = K
		goto ak
	}
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(L)
	bc = 1
	bd = K + bc
	be = J + bc
	if bb != be {
		av = av + 2
		aw = aw + 4
		J = be
		K = bd
		goto aA
	}
	k = bd
	l = bb
	goto a
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g + (b7 - d) + i
	b8 = Fn3139(m, b, j, l0, p, d)
	a = m.M
	aM = b8
	goto x
ai:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g + (b5 - d) + i
	b6 = Fn3138(m, b, j, l0, p, d)
	a = m.M
	aM = b6
	goto x
ag:
	au = d - g - i
	if au == 0 {
		goto aD
	}
	base.MemoryFill(m, j, int32(63), au)
aD:
	k = j + au
	l = d
	goto a
ae:
	x = c + 8
	a6 = g + i
	bV = m.G0
	n = bV - 32
	m.G0 = n
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a7 != 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n+16))) = s
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d
	bW = *(*int32)(unsafe.Add(a, _consts[87]))
	bX = Fn867(m, bW, 16835663, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = bX
f:
	m.G0 = n + 32
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at == 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(at+4)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ba+87))))
	if b3&64 == 0 {
		goto aF
	}
	Fn4111(m, ba, at)
	a = m.M
aG:
	goto d
af:
	if p <= H {
		goto az
	}
	k = j
	l = p
	goto a
ah:
	k = j
	l = d
	goto a
aE:
	bY = Fn1120(m, a7, a6)
	a = m.M
	if bY != 0 {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	b0 = Fn1124(m, bZ, d)
	a = m.M
	if b0 != 0 {
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	b2 = Fn1127(m, b1, s)
	a = m.M
	if b2 == 0 {
		goto f
	}
z:
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if I == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		goto f
	}
	Fn2144(m, I)
	a = m.M
	goto f
aF:
	b4 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, b4, 16935915)
	a = m.M
	goto aG
aC:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(h+av))))
	L = ca
	goto y
aB:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+J))))
	L = b9
	goto y
v:
	bh = f + 16
	cj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj+87))))
	if ck&8 != 0 {
		aF = bh
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(bh)))
	if l2 != 256 {
		goto aH
	}
	if N&28 != 4 {
		goto B
	}
aI:
	if N&32 == 0 {
		goto aJ
	}
	if N&64 != 0 {
		goto aK
	}
	bm = 28
aL:
	aF = f + bm
A:
	P = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if aG == 0 {
		aH = b
		goto C
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cw == 0 {
		goto aM
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	aH = cx
C:
	bn = 0
	cy = Fn746(m, b, P)
	a = m.M
	if cy < bn {
		Q = bn
		goto aN
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if aI == 0 {
		aJ = b
		goto D
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if cz == 0 {
		goto aO
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aI+20)))
	aJ = cA
D:
	Q = aJ + (bg - aH)
aN:
	if Q == 0 {
		goto m
	}
	if P == 0 {
		goto aP
	}
	base.MemoryCopy(m, Q, aF, P)
aP:
	aK = Q + P
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		k = aK
		l = aL
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		k = aK
		l = aL
		goto a
	}
	Fn2144(m, f)
	a = m.M
	k = aK
	l = aL
	goto a
al:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = q - ay + ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ac))) = base.B2i32(ci < e)
	bg = ax
	goto v
am:
	aA = az + 16
	goto t
ao:
	aC = aB + 16
	goto u
B:
	y = c + 8
	cl = m.G0
	o = cl - 32
	m.G0 = o
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if bi != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(o+16))) = s
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	cm = *(*int32)(unsafe.Add(a, _consts[87]))
	cn = Fn867(m, cm, 16835663, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = cn
g:
	m.G0 = o + 32
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aE == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bl+87))))
	if ct&64 == 0 {
		goto aR
	}
	Fn4111(m, bl, aE)
	a = m.M
aS:
	goto m
aH:
	if N&64 != 0 {
		goto aI
	}
	goto B
aQ:
	co = Fn1120(m, bi, q)
	a = m.M
	if co != 0 {
		goto E
	}
	cp = *(*int32)(unsafe.Add(a, uint32(y)))
	cq = Fn1124(m, cp, d)
	a = m.M
	if cq != 0 {
		goto E
	}
	cr = *(*int32)(unsafe.Add(a, uint32(y)))
	cs = Fn1127(m, cr, s)
	a = m.M
	if cs == 0 {
		goto g
	}
E:
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if O == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto g
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bk
	if bk != 0 {
		goto g
	}
	Fn2144(m, O)
	a = m.M
	goto g
aR:
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, cu, 16935915)
	a = m.M
	goto aS
aJ:
	cv = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aF = cv
	goto A
aK:
	bm = 20
	goto aL
aM:
	aH = aG + 16
	goto C
aO:
	aJ = aI + 16
	goto D
w:
	goto aq
ap:
	Fn2365(m, b)
	a = m.M
	goto w
aa:
	aP = aO + 16
	goto s
}
func Fn3758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bm, h, bn, E, bo, ac, u, ad, bp, v, ae, af, ag, ah, F, ai int32
	var aj, o, L, bq, br, p, bs, ak, N, bt, w, q, bu, e, G, bv int32
	var O, al, bw, bx, by, am, an, P, ao, bz, bA, l, x, ap, bB, aq int32
	var bC, ar, as, bD, Q, at, H, au, av, y, aw, ax, ay, az, aA, aB int32
	var bE, bF, bG, aC, bH, bI, bJ, z, aD, aE, c, b, R, aF, S, bK int32
	var bL, r, bM, aG, T, bN, A, s, bO, f, I, bP, U, aH, bQ, bR int32
	var bS, aI, aJ, V, aK, bT, bU, n, d, aL, bV, aM, bW, bX, W, aN int32
	var J, aO, aP, B, aQ, aR, aS, aT, aU, bY, bZ, b0, b1, aV, aW, aX int32
	var b2, b3, b4, aY, b5, aZ, a0, a1, b6, b7, X, Y, Z, aa, b8, b9 int32
	var t, ca, a2, K, a3, a4, a5, a6, a7, cb, cc, cd, ce, ab, a8, a9 int32
	var ba, cf, cg, ch, ci, cj, ck, C, bb, bc, j, g, bd, be, bf, cl int32
	var cm, cn, co, k, bg, bh, bi, cp, cq, cr, cs, D, bj, bk, bl, ct int32
	var cu, cv, cw, i int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bw, bx, bz, bA, bF, bQ, bR, bT, bU, bZ, b3, b7, cc, cg, cm, cq
	_ = cu
	bm = m.G0
	h = bm - 32
	m.G0 = h
	if l1 != 0 {
		goto z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	E = bn
A:
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if bo != 0 {
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if ac != 0 {
		E = ac
		goto A
	}
B:
	u = *(*int32)(unsafe.Add(a, uint32(E)))
	if u == 20198636 {
		goto C
	}
	if u != 0 {
		goto D
	}
C:
	ad = 0
	bp = *(*int32)(unsafe.Add(a, _consts[11]))
	v = Fn3052(m, 16915524)
	a = m.M
	if v == ad {
		goto f
	}
	Fn4107(m, l0, bp, v)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	if af != 0 {
		goto f
	}
	Fn2144(m, v)
	a = m.M
f:
	i = ad
a:
	m.G0 = h + 32
	return i
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if -1 < L {
		goto r
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1+87))))
	if bq&64 == 0 {
		goto r
	}
	br = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if L&2048 == br {
		goto E
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1+bs)))
	if ak != 0 {
		goto F
	}
E:
	N = 0
	bt = Fn850(m, p, l1, N, N, N)
	a = m.M
	x = bt
G:
	if x == 0 {
		k = l1
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if bB&64 != 0 {
		c = l1
		b = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ap
	aq = 0
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = 16
	as = h + ar
	bD = m.G0
	Q = bD - ar
	m.G0 = Q
	at = l0 + 88
	H = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = as
	if H == aq {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	if av != 0 {
		goto h
	}
	Fn2144(m, H)
	a = m.M
h:
	y = Fn3064(m, 16980146, as)
	a = m.M
	if y == 0 {
		goto i
	}
	Fn4107(m, l0, bC, y)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto i
	}
	Fn2144(m, y)
	a = m.M
i:
	m.G0 = Q + 16
	j = l1
	g = x
e:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		k = j
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		k = j
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, _consts[88]))
	if bf == 0 {
		goto H
	}
	cl = *(*int32)(unsafe.Add(a, _consts[89]))
	cm = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, g, 1, cl)
	a = m.M
H:
	cn = *(*int32)(unsafe.Add(a, uint32(g+4)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+24)))
	m.T0[co].(func(*base.Module, int32))(m, g)
	a = m.M
	k = j
g:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, _consts[88]))
	if bi == 0 {
		goto I
	}
	cp = *(*int32)(unsafe.Add(a, _consts[89]))
	cq = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, k, 1, cp)
	a = m.M
I:
	cr = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+24)))
	m.T0[cs].(func(*base.Module, int32))(m, k)
	a = m.M
j:
	D = 0
	if l2 == D {
		i = D
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bj {
		i = D
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bk
	if bk != 0 {
		i = D
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, _consts[88]))
	if bl == 0 {
		goto J
	}
	ct = *(*int32)(unsafe.Add(a, _consts[89]))
	cu = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, l2, 1, ct)
	a = m.M
J:
	cv = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+24)))
	m.T0[cw].(func(*base.Module, int32))(m, l2)
	a = m.M
	i = D
	goto a
D:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
K:
	ah = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = u
	if F == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aj
	if aj != 0 {
		goto k
	}
	Fn2144(m, F)
	a = m.M
k:
	i = 1
	goto a
s:
	if l2 == 0 {
		goto t
	}
	R = l2 + 4
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(aF+84)))
	if -1 < S {
		goto u
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l2+87))))
	if bK&64 == 0 {
		goto u
	}
	bL = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if S&2048 == bL {
		goto L
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	aG = *(*int32)(unsafe.Add(a, uint32(l2+bM)))
	if aG != 0 {
		goto M
	}
L:
	T = 0
	bN = Fn850(m, r, l2, T, T, T)
	a = m.M
	d = bN
N:
	if d == 0 {
		j = c
		g = b
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aL+87))))
	if bV&64 != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aL
	aM = 0
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	bX = m.G0
	W = bX - 16
	m.G0 = W
	aN = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = h
	if J == aM {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aP
	if aP != 0 {
		goto l
	}
	Fn2144(m, J)
	a = m.M
l:
	B = Fn3064(m, 16980146, h)
	a = m.M
	if B == 0 {
		goto m
	}
	Fn4107(m, l0, bW, B)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto m
	}
	Fn2144(m, B)
	a = m.M
m:
	m.G0 = W + 16
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		j = c
		g = b
		goto e
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		j = c
		g = b
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, _consts[88]))
	if aU == 0 {
		goto P
	}
	bY = *(*int32)(unsafe.Add(a, _consts[89]))
	bZ = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, bY)
	a = m.M
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+24)))
	m.T0[b1].(func(*base.Module, int32))(m, d)
	a = m.M
	j = c
	g = b
	goto e
r:
	if L&1073741824 == 0 {
		goto Q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
R:
	c = o
	b = l1
	goto s
F:
	w = 0
	q = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, w, w, w)
	a = m.M
	bu = m.G0
	e = bu - 64
	m.G0 = e
	G = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if q != 0 {
		goto S
	}
	if G == 0 {
		goto T
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if bv != 0 {
		l = 0
		goto b
	}
T:
	O = 0
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 == O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	bw = Fn4108(m, p, al, 16878702, e+16)
	a = m.M
	l = O
b:
	m.G0 = e + 64
	x = l
	goto G
S:
	if G == 0 {
		l = q
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if by == 0 {
		l = q
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto v
	}
	Fn2144(m, q)
	a = m.M
v:
	P = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 == P {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l1
	bz = Fn4133(m, p, ao, 16797469, e+48)
	a = m.M
	l = P
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	bx = Fn4108(m, p, al, 16878656, e)
	a = m.M
	l = O
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	bA = Fn4133(m, p, ao, 16797426, e+32)
	a = m.M
	l = P
	goto b
Q:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	if aA != 0 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, _consts[88]))
	if aB == 0 {
		aC = o
		goto W
	}
	bE = *(*int32)(unsafe.Add(a, _consts[89]))
	bF = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, l1, 1, bE)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aC = bG
W:
	bH = *(*int32)(unsafe.Add(a, uint32(aC+24)))
	m.T0[bH].(func(*base.Module, int32))(m, l1)
	a = m.M
w:
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	z = Fn3052(m, 16879123)
	a = m.M
	if z == bI {
		goto n
	}
	Fn4107(m, l0, bJ, z)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto n
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto n
	}
	Fn2144(m, z)
	a = m.M
n:
	goto j
X:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[4]))
	C = Fn3052(m, 16879165)
	a = m.M
	if C == cj {
		goto o
	}
	Fn4107(m, l0, ck, C)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto o
	}
	Fn2144(m, C)
	a = m.M
o:
	j = c
	g = b
	goto e
t:
	Fn4107(m, l0, c, b)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	if a6 != 0 {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[88]))
	if a7 == 0 {
		goto Y
	}
	cb = *(*int32)(unsafe.Add(a, _consts[89]))
	cc = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, cb)
	a = m.M
Y:
	cd = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+24)))
	m.T0[ce].(func(*base.Module, int32))(m, b)
	a = m.M
x:
	ab = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		i = ab
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		i = ab
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, _consts[88]))
	if ba == 0 {
		goto Z
	}
	cf = *(*int32)(unsafe.Add(a, _consts[89]))
	cg = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, cf)
	a = m.M
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+24)))
	m.T0[ci].(func(*base.Module, int32))(m, c)
	a = m.M
	i = ab
	goto a
c:
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(ca)
	a2 = b + 28
	K = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = t
	if K == 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		goto p
	}
	Fn2144(m, K)
	a = m.M
p:
	goto t
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+24)))
	m.T0[b9].(func(*base.Module, int32))(m, Y)
	a = m.M
	t = Z
	goto c
u:
	if S&1073741824 == 0 {
		goto aa
	}
	t = l2
	goto c
M:
	A = 0
	s = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, A, A, A)
	a = m.M
	bO = m.G0
	f = bO - 64
	m.G0 = f
	I = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if s != 0 {
		goto ab
	}
	if I == 0 {
		goto ac
	}
	bP = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if bP != 0 {
		n = 0
		goto d
	}
ac:
	U = 0
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	if l2 == U {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l2
	bQ = Fn4108(m, r, aH, 16878702, f+16)
	a = m.M
	n = U
d:
	m.G0 = f + 64
	d = n
	goto N
ab:
	if I == 0 {
		n = s
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if bS == 0 {
		n = s
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto y
	}
	Fn2144(m, s)
	a = m.M
y:
	V = 0
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	if l2 == V {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l2
	bT = Fn4133(m, r, aK, 16797469, f+48)
	a = m.M
	n = V
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	bR = Fn4108(m, r, aH, 16878656, f)
	a = m.M
	n = U
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	bU = Fn4133(m, r, aK, 16797426, f+32)
	a = m.M
	n = V
	goto d
O:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aV {
		t = d
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aW
	if aW != 0 {
		t = d
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, _consts[88]))
	if aX == 0 {
		Y = l2
		Z = d
		aa = R
		goto q
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[89]))
	b3 = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, l2, 1, b2)
	a = m.M
	Y = l2
	Z = d
	aa = R
	goto q
aa:
	if l2 != 20198636 {
		goto X
	}
	b4 = 0
	aY = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < aY {
		t = b4
		goto c
	}
	b5 = 0
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, _consts[9])) = aZ
	if aZ != 0 {
		t = b5
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[88]))
	if a0 != 0 {
		goto af
	}
	X = 20198636
ag:
	Y = X
	Z = 0
	aa = X + 4
	goto q
af:
	a1 = 20198636
	b6 = *(*int32)(unsafe.Add(a, _consts[89]))
	b7 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, a1, 1, b6)
	a = m.M
	X = a1
	goto ag
}
func Fn4490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cc, cd, b, af, J, K, ce, cf, ag, k, ah, ai, aj, ak, al, P int32
	var am, cg, an, ch, c, Q, ci, cj, ck, cl, R, ao, w, cm, ap, aq int32
	var ar, e, as, at, au, cn, co, av, cp, aw, cq, S, ax, x, cr, ay int32
	var az, aA, cs, aB, ct, aC, cu, aD, cv, cw, aE, aF, y, cx, aG, aH int32
	var aI, z, cy, aJ, aK, aL, f, aM, aN, aO, cz, cA, aP, cB, aQ, cC int32
	var T, aR, A, cD, aS, aT, aU, cE, aV, cF, aW, cG, aX, cH, cI, aY int32
	var aZ, B, cJ, a0, a1, a2, C, cK, a3, a4, a5, g, a6, a7, a8, cL int32
	var cM, a9, cN, ba, cO, U, bb, cP, n, cQ, cR, cS, cT, cU, bc, bd int32
	var D, cV, be, bf, bg, E, cW, bh, bi, bj, h, bk, bl, bm, cX, cY int32
	var bn, cZ, bo, c0, V, bp, c1, o, c2, c3, c4, c5, c6, bq, br, F int32
	var c7, bs, bt, bu, c8, p, c9, i, bv, bw, bx, da, db, by, bz, W int32
	var bA, dc, bB, dd, X, bC, de, q, df, dg, dh, di, dj, dk, G, dl int32
	var bD, bE, bF, dm, r, dn, j, bG, bH, bI, do, dp, bJ, bK, Y, bL int32
	var dq, bM, dr, Z, bN, ds, s, dt, du, dv, dw, dx, dy, H, dz, bO int32
	var bP, dA, t, dB, d, dC, dD, bQ, bR, dE, dF, bS, bT, aa, bU, L int32
	var bV, dG, bW, bX, bY, l, bZ, dH, b0, dI, b1, b2, dJ, u, dK, dL int32
	var dM, dN, dO, N, ab, dP, O, dQ, dR, dS, ac, dT, dU, b3, dV, I int32
	var dW, b4, b5, ad, dX, dY, dZ, d0, b6, b7, b8, b9, ae, ca, cb, v int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = co, cw, cx, cA, cI, cJ, cM, cU, cV, cY, c6, c7, db, dj, dl, dp
	_, _, _, _, _, _, _, _ = dx, dz, dF, dO, dU, dW, dY, d0
	cc = 0
	cd = m.G0
	b = cd - 160
	m.G0 = b
	af = -1
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[90])))
	if K == cc {
		goto af
	}
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[90]))) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[91]))) = cf + -1
	Fn2197(m, K)
	a = m.M
	k = K
ag:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[20]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3836)))
	ak = aj + 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	P = k + -8
	*(*int32)(unsafe.Add(a, uint32(al))) = P
	am = k + -4
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al | cg&3
	*(*int32)(unsafe.Add(a, uint32(k+28))) = ah
	*(*int32)(unsafe.Add(a, uint32(k+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(k+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(k+8))) = ah
	an = ai + 3824
	ch = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ch + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = P
	c = k
ah:
	if c == 0 {
		v = af
		goto c
	}
	if c == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if l0 == 0 {
		goto ai
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q+84)))
	if ci&536870912 != 0 {
		goto aj
	}
ai:
	if Q == 20193232 {
		goto ak
	}
	cj = Fn2627(m, Q, 20193232)
	a = m.M
	if cj == 0 {
		goto k
	}
ak:
	ck = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ck, 16792923)
	a = m.M
	R = -1
l:
	if R < 0 {
		goto a
	}
	ao = b + 156
	w = Fn3052(m, 16958800)
	a = m.M
	if w != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ar = -1
am:
	if ar < 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if e == 0 {
		goto m
	}
	as = base.B2i32(e == 20150616)
	if as == base.B2i32(e != 20150632) {
		goto an
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 16958800
	cn = *(*int32)(unsafe.Add(a, _consts[4]))
	co = Fn4103(m, cn, 16859356, b+112)
	a = m.M
m:
	av = 0
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = *(*int32)(unsafe.Add(a, uint32(cp+88)))
	if aw == av {
		S = av
		goto ao
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	S = cq
ao:
	if l2 != 0 {
		goto o
	}
	if S != 0 {
		goto o
	}
	ax = b + 156
	x = Fn3052(m, 16958800)
	a = m.M
	if x != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	aA = -1
aq:
	if aA < 0 {
		goto ar
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cs != 0 {
		goto a
	}
ar:
	aB = 0
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*int32)(unsafe.Add(a, uint32(ct+88)))
	if aC == aB {
		aD = aB
		goto as
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = cu
as:
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16958800
	cv = *(*int32)(unsafe.Add(a, _consts[12]))
	cw = Fn4103(m, cv, 16859141, b+96)
	a = m.M
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		v = af
		goto c
	}
	ae = -1
	ca = b9 + ae
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		v = ae
		goto c
	}
	cb = ae
at:
	Fn2144(m, c)
	a = m.M
	v = cb
c:
	m.G0 = b + 160
	return v
af:
	ag = Fn4220(m, 20190240)
	a = m.M
	if ag != 0 {
		k = ag
		goto ag
	}
	Fn1777(m, 20193444)
	a = m.M
	c = 0
	goto ah
aj:
	cl = Fn1825(m, c, l0, 1, 0)
	a = m.M
	R = cl
	goto l
k:
	Fn4147(m, 16960634, 4369)
	a = m.M
	R = -1
	goto l
p:
	aI = b + 156
	z = Fn3052(m, 16895482)
	a = m.M
	if z != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aL = -1
av:
	if aL < 0 {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if f == 0 {
		goto q
	}
	aM = base.B2i32(f == 20150616)
	if aM == base.B2i32(f != 20150632) {
		goto aw
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto r
	}
	Fn2144(m, f)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16895482
	cz = *(*int32)(unsafe.Add(a, _consts[4]))
	cA = Fn4103(m, cz, 16859356, b+80)
	a = m.M
q:
	aP = 0
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*int32)(unsafe.Add(a, uint32(cB+88)))
	if aQ == aP {
		T = aP
		goto ax
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	T = cC
ax:
	if l2 != 0 {
		goto s
	}
	if T != 0 {
		goto s
	}
	aR = b + 156
	A = Fn3052(m, 16895482)
	a = m.M
	if A != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aU = -1
az:
	if aU < 0 {
		goto aA
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cE != 0 {
		goto a
	}
aA:
	aV = 0
	cF = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*int32)(unsafe.Add(a, uint32(cF+88)))
	if aW == aV {
		aX = aV
		goto aB
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	aX = cG
aB:
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16895482
	cH = *(*int32)(unsafe.Add(a, _consts[12]))
	cI = Fn4103(m, cH, 16859141, b+64)
	a = m.M
	goto a
o:
	if S != 0 {
		goto a
	}
	goto p
an:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto t
	}
	Fn2144(m, e)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	y = Fn3052(m, 16958800)
	a = m.M
	if y != 0 {
		goto aC
	}
d:
	goto p
al:
	cm = Fn1799(m, c, w, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto u
	}
	Fn2144(m, w)
	a = m.M
u:
	ar = cm
	goto am
ap:
	cr = Fn1799(m, c, x, ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto v
	}
	Fn2144(m, x)
	a = m.M
v:
	aA = cr
	goto aq
aC:
	cx = Fn1822(m, c, y, 0)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto d
	}
	Fn2144(m, y)
	a = m.M
	goto d
w:
	a2 = b + 156
	C = Fn3052(m, 16959845)
	a = m.M
	if C != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a5 = -1
aE:
	if a5 < 0 {
		goto x
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if g == 0 {
		goto x
	}
	a6 = base.B2i32(g == 20150616)
	if a6 == base.B2i32(g != 20150632) {
		goto aF
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto y
	}
	Fn2144(m, g)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16959845
	cL = *(*int32)(unsafe.Add(a, _consts[4]))
	cM = Fn4103(m, cL, 16859356, b+48)
	a = m.M
x:
	a9 = 0
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = *(*int32)(unsafe.Add(a, uint32(cN+88)))
	if ba == a9 {
		U = a9
		goto aG
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	U = cO
aG:
	if l2 != 0 {
		goto z
	}
	if U != 0 {
		goto z
	}
	bb = 16959845
	cP = m.G0
	n = cP - 16
	m.G0 = n
	cQ = Fn1869(m, c, bb, n+12)
	a = m.M
	if cQ < 0 {
		goto aH
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cR != 0 {
		goto A
	}
aH:
	cS = Fn4117(m)
	a = m.M
	if cS != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	cT = *(*int32)(unsafe.Add(a, _consts[12]))
	cU = Fn4103(m, cT, 16859141, n)
	a = m.M
A:
	m.G0 = n + 16
	goto a
s:
	if T != 0 {
		goto a
	}
	goto w
aw:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto B
	}
	Fn2144(m, f)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = aM
	B = Fn3052(m, 16895482)
	a = m.M
	if B != 0 {
		goto aI
	}
e:
	goto w
au:
	cy = Fn1799(m, c, z, aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto C
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto C
	}
	Fn2144(m, z)
	a = m.M
C:
	aL = cy
	goto av
ay:
	cD = Fn1799(m, c, A, aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aT
	if aT != 0 {
		goto D
	}
	Fn2144(m, A)
	a = m.M
D:
	aU = cD
	goto az
aI:
	cJ = Fn1822(m, c, B, 0)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
	goto e
E:
	bg = b + 156
	E = Fn3052(m, 16846638)
	a = m.M
	if E != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bj = -1
aK:
	if bj < 0 {
		goto F
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if h == 0 {
		goto F
	}
	bk = base.B2i32(h == 20150616)
	if bk == base.B2i32(h != 20150632) {
		goto aL
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto G
	}
	Fn2144(m, h)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16846638
	cX = *(*int32)(unsafe.Add(a, _consts[4]))
	cY = Fn4103(m, cX, 16859356, b+32)
	a = m.M
F:
	bn = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	bo = *(*int32)(unsafe.Add(a, uint32(cZ+88)))
	if bo == bn {
		V = bn
		goto aM
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	V = c0
aM:
	if l2 != 0 {
		goto H
	}
	if V != 0 {
		goto H
	}
	bp = 16846638
	c1 = m.G0
	o = c1 - 16
	m.G0 = o
	c2 = Fn1869(m, c, bp, o+12)
	a = m.M
	if c2 < 0 {
		goto aN
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c3 != 0 {
		goto I
	}
aN:
	c4 = Fn4117(m)
	a = m.M
	if c4 != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	c5 = *(*int32)(unsafe.Add(a, _consts[12]))
	c6 = Fn4103(m, c5, 16859141, o)
	a = m.M
I:
	m.G0 = o + 16
	goto a
z:
	if U != 0 {
		goto a
	}
	goto E
aF:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto J
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto J
	}
	Fn2144(m, g)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = a6
	D = Fn3052(m, 16959845)
	a = m.M
	if D != 0 {
		goto aO
	}
f:
	goto E
aD:
	cK = Fn1799(m, c, C, a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto K
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto K
	}
	Fn2144(m, C)
	a = m.M
K:
	a5 = cK
	goto aE
aO:
	cV = Fn1822(m, c, D, 0)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto f
	}
	Fn2144(m, D)
	a = m.M
	goto f
L:
	bu = 16846652
	c8 = m.G0
	p = c8 - 16
	m.G0 = p
	c9 = Fn1869(m, c, bu, p+12)
	a = m.M
	if c9 < 0 {
		goto aP
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if i != 0 {
		goto aQ
	}
aP:
	W = -1
M:
	m.G0 = p + 16
	if -1 < W {
		goto aR
	}
	bA = 0
	dc = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = *(*int32)(unsafe.Add(a, uint32(dc+88)))
	if bB == bA {
		X = bA
		goto aS
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	X = dd
aS:
	if l2 != 0 {
		goto N
	}
	if X != 0 {
		goto N
	}
	bC = 16846652
	de = m.G0
	q = de - 16
	m.G0 = q
	df = Fn1869(m, c, bC, q+12)
	a = m.M
	if df < 0 {
		goto aT
	}
	dg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if dg != 0 {
		goto O
	}
aT:
	dh = Fn4117(m)
	a = m.M
	if dh != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	di = *(*int32)(unsafe.Add(a, _consts[12]))
	dj = Fn4103(m, di, 16859141, q)
	a = m.M
O:
	m.G0 = q + 16
	goto a
H:
	if V != 0 {
		goto a
	}
	goto L
aL:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto P
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto P
	}
	Fn2144(m, h)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = bk
	F = Fn3052(m, 16846638)
	a = m.M
	if F != 0 {
		goto aU
	}
g:
	goto L
aJ:
	cW = Fn1799(m, c, E, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto Q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto Q
	}
	Fn2144(m, E)
	a = m.M
Q:
	bj = cW
	goto aK
aU:
	c7 = Fn1822(m, c, F, 0)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bt
	if bt != 0 {
		goto g
	}
	Fn2144(m, F)
	a = m.M
	goto g
R:
	bF = 16835486
	dm = m.G0
	r = dm - 16
	m.G0 = r
	dn = Fn1869(m, c, bF, r+12)
	a = m.M
	if dn < 0 {
		goto aV
	}
	j = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if j != 0 {
		goto aW
	}
aV:
	Y = -1
S:
	m.G0 = r + 16
	if -1 < Y {
		goto aX
	}
	bL = 0
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = *(*int32)(unsafe.Add(a, uint32(dq+88)))
	if bM == bL {
		Z = bL
		goto aY
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	Z = dr
aY:
	if l2 != 0 {
		goto T
	}
	if Z != 0 {
		goto T
	}
	bN = 16835486
	ds = m.G0
	s = ds - 16
	m.G0 = s
	dt = Fn1869(m, c, bN, s+12)
	a = m.M
	if dt < 0 {
		goto aZ
	}
	du = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if du != 0 {
		goto U
	}
aZ:
	dv = Fn4117(m)
	a = m.M
	if dv != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	dw = *(*int32)(unsafe.Add(a, _consts[12]))
	dx = Fn4103(m, dw, 16859141, s)
	a = m.M
U:
	m.G0 = s + 16
	goto a
N:
	if X != 0 {
		goto a
	}
	goto R
aR:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = dk
	G = Fn3052(m, 16846652)
	a = m.M
	if G != 0 {
		goto a0
	}
h:
	goto R
aQ:
	bv = base.B2i32(i == 20150616)
	if bv == base.B2i32(i != 20150632) {
		goto a1
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto V
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto V
	}
	Fn2144(m, i)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	da = *(*int32)(unsafe.Add(a, _consts[4]))
	db = Fn4103(m, da, 16859356, p)
	a = m.M
	W = -1
	goto M
a1:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto W
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto W
	}
	Fn2144(m, i)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b+156))) = bv
	W = 0
	goto M
a0:
	dl = Fn1822(m, c, G, 0)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bE != 0 {
		goto h
	}
	Fn2144(m, G)
	a = m.M
	goto h
X:
	dA = m.G0
	t = dA - 16
	m.G0 = t
	dB = Fn1869(m, c, 16893534, t+12)
	a = m.M
	if dB < 0 {
		goto a2
	}
	d = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if d != 0 {
		goto a3
	}
a2:
	l = -1
b:
	m.G0 = t + 16
	if -1 < l {
		goto a4
	}
	bZ = 0
	dH = *(*int32)(unsafe.Add(a, _consts[1]))
	b0 = *(*int32)(unsafe.Add(a, uint32(dH+88)))
	if b0 == bZ {
		b1 = bZ
		goto a5
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	b1 = dI
a5:
	if b1 != 0 {
		goto a
	}
	if l2 != 0 {
		goto Y
	}
	b2 = 16893534
	dJ = m.G0
	u = dJ - 16
	m.G0 = u
	dK = Fn1869(m, c, b2, u+12)
	a = m.M
	if dK < 0 {
		goto a6
	}
	dL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if dL != 0 {
		goto Z
	}
a6:
	dM = Fn4117(m)
	a = m.M
	if dM != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	dN = *(*int32)(unsafe.Add(a, _consts[12]))
	dO = Fn4103(m, dN, 16859141, u)
	a = m.M
Z:
	m.G0 = u + 16
	goto a
T:
	if Z != 0 {
		goto a
	}
	goto X
aX:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = dy
	H = Fn3052(m, 16835486)
	a = m.M
	if H != 0 {
		goto a7
	}
i:
	goto X
aW:
	bG = base.B2i32(j == 20150616)
	if bG == base.B2i32(j != 20150632) {
		goto a8
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		goto aa
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		goto aa
	}
	Fn2144(m, j)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	do = *(*int32)(unsafe.Add(a, _consts[4]))
	dp = Fn4103(m, do, 16859356, r)
	a = m.M
	Y = -1
	goto S
a8:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		goto ab
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		goto ab
	}
	Fn2144(m, j)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b+156))) = bG
	Y = 0
	goto S
a7:
	dz = Fn1822(m, c, H, 0)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bP
	if bP != 0 {
		goto i
	}
	Fn2144(m, H)
	a = m.M
	goto i
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ad != 1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	dX = *(*int32)(unsafe.Add(a, _consts[12]))
	dY = Fn4103(m, dX, 17037450, b)
	a = m.M
	goto a
a4:
	N = b + 128
	ab = 0
	dP = m.G0
	O = dP - 16
	m.G0 = O
	dQ = Fn12679(m, N, 16795237)
	a = m.M
	if dQ == ab {
		ac = ab
		goto ac
	}
	dR = Fn12679(m, N, 16951735)
	a = m.M
	if dR != 0 {
		goto ba
	}
	ac = 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b+156))) = ac
	b3 = ab
bb:
	m.G0 = O + 16
	if b3 < 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = dV
	I = Fn3052(m, 16893534)
	a = m.M
	if I != 0 {
		goto bc
	}
j:
	goto Y
a3:
	dC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+87))))
	if dD&16 != 0 {
		goto bd
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto ad
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto ad
	}
	Fn2144(m, d)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(t))) = 16893534
	dE = *(*int32)(unsafe.Add(a, _consts[4]))
	dF = Fn4103(m, dE, 16859356, t)
	a = m.M
	l = -1
	goto b
bd:
	bS = Fn3115(m, d)
	a = m.M
	if bS != 0 {
		goto be
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		l = -1
		goto b
	}
	aa = -1
	bU = bT + aa
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU == 0 {
		bY = aa
		goto ae
	}
	l = aa
	goto b
ae:
	Fn2144(m, d)
	a = m.M
	l = bY
	goto b
be:
	L = 0
	bV = 19
	dG = Fn12689(m, b+128, bS, bV)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(dG+bV))) = uint8(L)
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		l = L
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		l = L
		goto b
	}
	bY = L
	goto ae
bf:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	dT = *(*int32)(unsafe.Add(a, _consts[12]))
	dU = Fn4103(m, dT, 17046800, O)
	a = m.M
	b3 = -1
	goto bb
ba:
	dS = Fn12679(m, N, 16876809)
	a = m.M
	if dS != 0 {
		goto bf
	}
	ac = 2
	goto ac
bc:
	dW = Fn1822(m, c, I, 0)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b5
	if b5 != 0 {
		goto j
	}
	Fn2144(m, I)
	a = m.M
	goto j
a9:
	if !(ad < 1) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
		dZ = *(*int32)(unsafe.Add(a, _consts[12]))
		d0 = Fn4103(m, dZ, 17037413, b+16)
		a = m.M
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		v = 0
		goto c
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	b8 = 0
	if b7 != 0 {
		v = b8
		goto c
	}
	cb = b8
	goto at
}
func Fn5523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cC, C, aP, e, D, cD, cE, aQ, cF, aR, cG, cH, cI, cJ, cK, aS int32
	var b, aT, R, S, E, F, cL, cM, cN, cO, j, cP, cQ, k, cR, cS int32
	var cT, o, T, U, aU, cU, V, aV, aW, aX, aY, cV, cW, aZ, a0, cX int32
	var cY, W, X, Y, G, Z, cZ, a1, a2, c0, a3, a4, aa, c1, a5, c2 int32
	var c3, p, a6, a7, c4, q, ab, a8, a9, c5, c6, ba, bb, c7, c8, bc int32
	var H, ac, c9, bd, be, da, bf, bg, ad, db, bh, dc, dd, r, bi, bj int32
	var g, bk, bl, ae, bm, bn, de, s, af, ag, bo, df, ah, bp, bq, br int32
	var bs, dg, dh, bt, bu, di, dj, ai, aj, ak, I, al, dk, bv, bw, dl int32
	var bx, by, am, dm, bz, dn, do, t, bA, bB, an, ao, l, bC, ap, bD int32
	var bE, bF, bG, bH, bI, dp, bJ, dq, bK, bL, dr, bM, bN, ds, dt, du int32
	var u, aq, bO, bP, dv, dw, bQ, bR, dx, dy, bS, J, ar, dz, bT, bU int32
	var dA, bV, bW, as, dB, bX, dC, dD, K, dE, bY, d, dF, bZ, dG, b0 int32
	var dH, at, b1, dI, b2, dJ, dK, L, au, b3, dL, n, h, b4, z, b5 int32
	var av, b6, v, b7, w, dM, aw, dN, b8, dO, dP, ax, ay, b9, az, aA int32
	var ca, dQ, cb, cc, x, aB, N, dR, cd, dS, dT, dU, aC, aD, ce, aE int32
	var aF, cf, dV, cg, ch, ci, O, cj, P, Q, dW, aG, dX, ck, dY, cl int32
	var dZ, aH, cm, cn, co, aI, aJ, cp, d0, cq, cr, i, d1, d2, cs, ct int32
	var cu, aK, A, cv, B, cw, d3, aL, d4, aM, y, cx, cy, d5, cz, d6 int32
	var d7, d8, d9, aN, f, ea, aO, cA, cB, eb, ec, c int32
	_, _, _, _, _, _, _, _, _, _, _ = cK, cY, c3, c8, dd, dj, do, dt, dy, dD, ec
	cC = m.G0
	C = cC - 16
	m.G0 = C
	aP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn571(m, l1)
	a = m.M
	if e != 0 {
		goto D
	}
	D = 0
	cD = *(*int32)(unsafe.Add(a, _consts[4]))
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = *(*int32)(unsafe.Add(a, uint32(cE+88)))
	if aQ == D {
		aR = D
		goto E
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	aR = cF
E:
	cG = Fn4118(m, aR, cD)
	a = m.M
	if cG == 0 {
		c = D
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	cI = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ
	cK = Fn4103(m, cH, 16851029, C)
	a = m.M
	c = D
a:
	m.G0 = C + 16
	return c
D:
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 0
	aS = Fn572(m, e)
	a = m.M
	if aS != 0 {
		goto F
	}
	bF = 0
G:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto q
	}
	Fn2144(m, e)
	a = m.M
q:
	bI = 0
	dp = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = *(*int32)(unsafe.Add(a, uint32(dp+88)))
	if bJ == bI {
		bK = bI
		goto H
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	bK = dq
H:
	if bK == 0 {
		goto I
	}
	c = 0
	goto a
F:
	b = aS
J:
	aT = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	switch aT + -1 {
	case 0:
		k = aT
		goto f
	case 1:
		goto K
	default:
	case 3:
		goto L
	case 4:
		goto M
	}
	k = 0
f:
	cR = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+87))))
	if cS&16 == 0 {
		goto N
	}
	cT = m.G0
	o = cT - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != 0 {
		goto O
	}
	aX = -1
	aY = 0
P:
	cV = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if cV != 32 {
		goto g
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(T+9))))
	if cW == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if aZ == 3 {
		goto Q
	}
	if b != 0 {
		goto r
	}
	if aZ&-2 != 4 {
		goto r
	}
Q:
	a0 = 0
	cX = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	cY = Fn4103(m, cX, 16909193, a0)
	a = m.M
	p = a0
h:
	m.G0 = o + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a6 {
		l = p
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	if a7 == 0 {
		an = p
		ao = b
		goto i
	}
	l = p
b:
	if l == 0 {
		goto R
	}
	bC = Fn572(m, e)
	a = m.M
	if bC != 0 {
		b = bC
		goto J
	}
	bF = base.B2i32(b == 20198636)
	goto G
R:
	ap = 0
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		c = ap
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bE
	if bE != 0 {
		c = ap
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = ap
	goto a
M:
	k = base.B2i32(b != 20198636)
	goto f
L:
	cP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+84)))
	k = int32(uint32(cQ)>>28) & 1
	goto f
K:
	R = 0
	if b == R {
		j = R
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	E = *(*int32)(unsafe.Add(a, uint32(S+48)))
	if E == 0 {
		j = R
		goto c
	}
	F = 1
	cL = *(*int32)(unsafe.Add(a, uint32(E+132)))
	if cL != 0 {
		j = F
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(E+64)))
	if cM != 0 {
		j = F
		goto c
	}
	if S == 20158236 {
		j = F
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(E+72)))
	if cN != 0 {
		j = F
		goto c
	}
	cO = Fn2627(m, S, 20158236)
	a = m.M
	j = base.B2i32(cO != 0)
c:
	k = base.B2i32(j == 0)
	goto f
i:
	Fn2144(m, ao)
	a = m.M
	l = an
	goto b
N:
	if b != 20198636 {
		goto S
	}
	c4 = m.G0
	q = c4 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a8 = -1
	a9 = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	if c5 != 32 {
		goto j
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+9))))
	if c6 == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if ba == 3 {
		goto T
	}
	if ba&-2 != 4 {
		goto U
	}
T:
	bb = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	c8 = Fn4103(m, c7, 16909193, bb)
	a = m.M
	r = bb
k:
	m.G0 = q + 16
	bi = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < bi {
		l = r
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, _consts[9])) = bj
	if bj != 0 {
		l = r
		goto b
	}
	an = r
	ao = 20198636
	goto i
s:
	G = 0
	Z = Fn5526(m, l0, X, Y, W, o+12, G)
	a = m.M
	if Z < G {
		p = G
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if Z <= cZ {
		goto V
	}
	a1 = Z & 2147450880
	if 536838143 < uint32(a1) {
		goto t
	}
	a2 = l0 + 16
	c0 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = a1 + 32768
	a4 = Fn2364(m, c0, a3<<2)
	a = m.M
	if a4 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = a3
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4
V:
	aa = 1
	c1 = Fn5526(m, l0, X, Y, W, o+12, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = c1
	a5 = l0 + 28
	c2 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = c2 + aa
	p = aa
	goto h
O:
	U = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if U&32 == 0 {
		goto W
	}
	if U&64 != 0 {
		goto X
	}
	aU = 28
Y:
	V = b + aU
Z:
	aV = int32(uint32(U)>>2) & 7
	aW = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aW != 0 {
		W = aW
		X = aV
		Y = V
		goto s
	}
	aX = aV
	aY = V
	goto P
W:
	cU = *(*int32)(unsafe.Add(a, uint32(b+28)))
	V = cU
	goto Z
X:
	aU = 20
	goto Y
g:
	W = 0
	X = aX
	Y = aY
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 1
	goto g
t:
	c3 = Fn4137(m)
	a = m.M
	p = G
	goto h
S:
	g = Fn2152(m, b)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bk {
		goto u
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	if bl != 0 {
		goto u
	}
	Fn2144(m, b)
	a = m.M
u:
	if g != 0 {
		goto aa
	}
	ae = 0
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		c = ae
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		c = ae
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = ae
	goto a
ab:
	H = 0
	ac = Fn5526(m, l0, a8, a9, bc, q+12, H)
	a = m.M
	if ac < H {
		r = H
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ac <= c9 {
		goto ac
	}
	bd = ac & 2147450880
	if 536838143 < uint32(bd) {
		goto v
	}
	be = l0 + 16
	da = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = bd + 32768
	bg = Fn2364(m, da, bf<<2)
	a = m.M
	if bg == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bf
	*(*int32)(unsafe.Add(a, uint32(be))) = bg
ac:
	ad = 1
	db = Fn5526(m, l0, a8, a9, bc, q+12, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = db
	bh = l0 + 28
	dc = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = dc + ad
	r = ad
	goto k
j:
	bc = 0
	goto ab
U:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 1
	goto j
v:
	dd = Fn4137(m)
	a = m.M
	r = H
	goto k
aa:
	de = m.G0
	s = de - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != 0 {
		goto ad
	}
	br = -1
	bs = 0
ae:
	dg = *(*int32)(unsafe.Add(a, uint32(af+16)))
	if dg != 32 {
		goto l
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(af+9))))
	if dh == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(af+12)))
	if bt == 3 {
		goto af
	}
	if g != 0 {
		goto w
	}
	if bt&-2 != 4 {
		goto w
	}
af:
	bu = 0
	di = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	dj = Fn4103(m, di, 16909193, bu)
	a = m.M
	t = bu
m:
	m.G0 = s + 16
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		l = t
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		l = t
		goto b
	}
	an = t
	ao = g
	goto i
x:
	I = 0
	al = Fn5526(m, l0, aj, ak, ai, s+12, I)
	a = m.M
	if al < I {
		t = I
		goto m
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if al <= dk {
		goto ag
	}
	bv = al & 2147450880
	if 536838143 < uint32(bv) {
		goto y
	}
	bw = l0 + 16
	dl = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = bv + 32768
	by = Fn2364(m, dl, bx<<2)
	a = m.M
	if by == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bx
	*(*int32)(unsafe.Add(a, uint32(bw))) = by
ag:
	am = 1
	dm = Fn5526(m, l0, aj, ak, ai, s+12, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = dm
	bz = l0 + 28
	dn = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = dn + am
	t = am
	goto m
ad:
	ag = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if ag&32 == 0 {
		goto ah
	}
	if ag&64 != 0 {
		goto ai
	}
	bo = 28
aj:
	ah = g + bo
ak:
	bp = int32(uint32(ag)>>2) & 7
	bq = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bq != 0 {
		ai = bq
		aj = bp
		ak = ah
		goto x
	}
	br = bp
	bs = ah
	goto ae
ah:
	df = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ah = df
	goto ak
ai:
	bo = 20
	goto aj
l:
	ai = 0
	aj = br
	ak = bs
	goto x
w:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 1
	goto l
y:
	do = Fn4137(m)
	a = m.M
	t = I
	goto m
I:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if bL < 1 {
		goto n
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if dr != 0 {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	if bM == 3 {
		goto al
	}
	if bF^1|base.B2i32(bM&-2 != 4) != 0 {
		goto am
	}
al:
	bN = 0
	ds = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	dt = Fn4103(m, ds, 16948657, bN)
	a = m.M
	c = bN
	goto a
n:
	dE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bY = *(*int32)(unsafe.Add(a, uint32(dE+28)))
	d = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	if d != -1 {
		goto an
	}
	c = 0
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = bL + -1
	du = m.G0
	u = du - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bO = -1
	bP = 0
	dv = *(*int32)(unsafe.Add(a, uint32(aq+16)))
	if dv != 32 {
		goto o
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aq+9))))
	if dw == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if bQ == 3 {
		goto ao
	}
	if bQ&-2 != 4 {
		goto ap
	}
ao:
	bR = 0
	dx = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	dy = Fn4103(m, dx, 16909193, bR)
	a = m.M
	K = bR
p:
	m.G0 = u + 16
	if K == 0 {
		c = 0
		goto a
	}
	goto n
aq:
	J = 0
	ar = Fn5526(m, l0, bO, bP, bS, u+12, J)
	a = m.M
	if ar < J {
		K = J
		goto p
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ar <= dz {
		goto ar
	}
	bT = ar & 2147450880
	if 536838143 < uint32(bT) {
		goto z
	}
	bU = l0 + 16
	dA = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = bT + 32768
	bW = Fn2364(m, dA, bV<<2)
	a = m.M
	if bW == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bV
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW
ar:
	as = 1
	dB = Fn5526(m, l0, bO, bP, bS, u+12, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = dB
	bX = l0 + 28
	dC = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dC + as
	K = as
	goto p
o:
	bS = 0
	goto aq
ap:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1
	goto o
z:
	dD = Fn4137(m)
	a = m.M
	K = J
	goto p
an:
	dF = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	bZ = dF + d
	dG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bZ <= dG {
		L = bY
		goto as
	}
	b0 = 32768
	dH = base.I32_div_s(bZ, b0)
	at = dH<<15 + b0
	if 536870911 < uint32(at) {
		goto A
	}
	b1 = l0 + 16
	dI = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = Fn2364(m, dI, at<<2)
	a = m.M
	if b2 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = at
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+28)))
	L = dK
as:
	au = *(*int32)(unsafe.Add(a, uint32(L+16)))
	if au&32 == 0 {
		goto at
	}
	if au&64 != 0 {
		goto au
	}
	b3 = 28
av:
	n = L + b3
aw:
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b4 = l0 + 24
	z = *(*int32)(unsafe.Add(a, uint32(b4)))
	if d < 1 {
		goto d
	}
	b5 = 2
	av = h + z<<(uint(b5)%32)
	switch int32(uint32(au)>>(uint(b5)%32))&7 + -1 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
	ch = d & 3
	if uint32(d) < 4 {
		cm = 0
		goto az
	}
	ci = 0
	O = ci
	cj = ci
aA:
	P = av + O
	Q = n + O
	dW = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dW
	aG = 4
	dX = *(*int32)(unsafe.Add(a, uint32(Q+aG)))
	*(*int32)(unsafe.Add(a, uint32(P+aG))) = dX
	ck = 8
	dY = *(*int32)(unsafe.Add(a, uint32(Q+ck)))
	*(*int32)(unsafe.Add(a, uint32(P+ck))) = dY
	cl = 12
	dZ = *(*int32)(unsafe.Add(a, uint32(Q+cl)))
	*(*int32)(unsafe.Add(a, uint32(P+cl))) = dZ
	aH = cj + aG
	if d&2147483644 != aH {
		O = O + 16
		cj = aH
		goto aA
	}
	if ch == 0 {
		goto d
	}
	cm = aH
az:
	cn = 2
	co = cm << (uint(cn) % 32)
	aI = h + (co + z<<(uint(cn)%32))
	aJ = n + co
	cp = ch
aB:
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = d0
	cq = 4
	cr = cp + -1
	if cr != 0 {
		aI = aI + cq
		aJ = aJ + cq
		cp = cr
		goto aB
	}
d:
	i = z + d
	*(*int32)(unsafe.Add(a, uint32(b4))) = i
	if -1 < i {
		goto aC
	}
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, d2, 16908232)
	a = m.M
	f = d1
e:
	if f == 0 {
		c = 0
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aO = Fn862(m, ea, f)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		c = aO
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		c = aO
		goto a
	}
	Fn2144(m, f)
	a = m.M
	c = aO
	goto a
A:
	eb = *(*int32)(unsafe.Add(a, _consts[1]))
	ec = Fn1132(m, eb)
	a = m.M
	c = 0
	goto a
at:
	dL = *(*int32)(unsafe.Add(a, uint32(L+28)))
	n = dL
	goto aw
au:
	b3 = 20
	goto av
ax:
	cc = d & 3
	if uint32(d) < 4 {
		aD = 0
		goto aD
	}
	x = av
	aB = 0
aE:
	N = n + aB
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*int32)(unsafe.Add(a, uint32(x))) = dR
	cd = 4
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	*(*int32)(unsafe.Add(a, uint32(x+cd))) = dS
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = dT
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(N+3))))
	*(*int32)(unsafe.Add(a, uint32(x+12))) = dU
	aC = aB + cd
	if d&2147483644 != aC {
		x = x + 16
		aB = aC
		goto aE
	}
	if cc == 0 {
		goto d
	}
	aD = aC
aD:
	ce = 2
	aE = h + (aD<<(uint(ce)%32) + z<<(uint(ce)%32))
	aF = n + aD
	cf = cc
aF:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*int32)(unsafe.Add(a, uint32(aE))) = dV
	cg = cf + -1
	if cg != 0 {
		aE = aE + 4
		aF = aF + 1
		cf = cg
		goto aF
	}
	goto d
ay:
	b6 = d & 3
	if uint32(d) < 4 {
		ay = 0
		goto aG
	}
	v = av
	b7 = 0
	w = n
aH:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*int32)(unsafe.Add(a, uint32(v))) = dM
	aw = 4
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(w+2))))
	*(*int32)(unsafe.Add(a, uint32(v+aw))) = dN
	b8 = 8
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(w+aw))))
	*(*int32)(unsafe.Add(a, uint32(v+b8))) = dO
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(w+6))))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = dP
	ax = b7 + aw
	if d&2147483644 != ax {
		v = v + 16
		b7 = ax
		w = w + b8
		goto aH
	}
	if b6 == 0 {
		goto d
	}
	ay = ax
aG:
	b9 = 2
	az = h + (ay<<(uint(b9)%32) + z<<(uint(b9)%32))
	aA = n + ay<<1
	ca = b6
aI:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	*(*int32)(unsafe.Add(a, uint32(az))) = dQ
	cb = ca + -1
	if cb != 0 {
		az = az + 4
		aA = aA + 2
		ca = cb
		goto aI
	}
	goto d
aC:
	switch int32(3) {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	case 3:
		goto aL
	}
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, d9, 16944782)
	a = m.M
	aN = d8
B:
	f = aN
	goto e
aL:
	d7 = Fn3058(m, h, i)
	a = m.M
	f = d7
	goto e
aK:
	d6 = Fn3057(m, h, i)
	a = m.M
	f = d6
	goto e
aJ:
	switch i {
	case 0:
		aN = 20275416
		goto B
	case 1:
		goto aM
	default:
	}
	aK = h + i
	A = h
aN:
	cv = 127
	if uint32(aK) <= uint32(A) {
		aM = cv
		goto C
	}
	if A&3 == 0 {
		goto aO
	}
	aL = A
aP:
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	if -1 < d4 {
		A = aL + 1
		goto aN
	}
aQ:
	aM = 255
C:
	y = Fn3042(m, i, aM)
	a = m.M
	if y != 0 {
		goto aR
	}
	f = 0
	goto e
aM:
	cs = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	ct = cs & 255
	if cs < 0 {
		goto aS
	}
	cu = ct*24 + 20302276
aT:
	f = cu
	goto e
aS:
	cu = ct<<5 + 20301252
	goto aT
aO:
	B = A
aU:
	cw = B + 4
	if uint32(aK) < uint32(cw) {
		goto aV
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if d3&-2139062144 == 0 {
		B = cw
		goto aU
	}
	goto aQ
aV:
	if B == aK {
		aM = cv
		goto C
	}
	aL = B
	goto aP
aR:
	cx = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if cx&32 == 0 {
		goto aW
	}
	if cx&64 != 0 {
		goto aX
	}
	cy = 28
aY:
	cz = y + cy
aZ:
	if i == 0 {
		aN = y
		goto B
	}
	base.MemoryCopy(m, cz, h, i)
	f = y
	goto e
aW:
	d5 = *(*int32)(unsafe.Add(a, uint32(y+28)))
	cz = d5
	goto aZ
aX:
	cy = 20
	goto aY
}
func Fn6048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bk, b, bl, ah, z, p, ai, aj, q, ak, bm, bn, al, am, an int32
	var ao, G, ap, aq, H, ar, I, as, bo, bp, J, at, bq, br, r, A int32
	var K, s, au, bs, bt, bu, c, t, bv, av, aw, B, ax, ay, az, aA int32
	var u, aB, aC, aD, bw, g, v, aE, aF, bx, by, bz, L, bA, f, N int32
	var bB, bC, aG, O, e, h, k, aH, aI, aJ, aK, P, Q, aL, bD, l int32
	var bE, bF, bG, bH, R, bI, bJ, bK, aM, w, d, aN, bL, aO, bM, S int32
	var T, aP, aQ, bN, aR, bO, bP, aS, bQ, aT, aU, C, aV, aW, aX, bR int32
	var aY, U, bS, bT, aZ, bU, bV, D, V, W, bW, X, a0, a1, bX, a2 int32
	var a3, x, bY, bZ, a4, b0, a5, b1, b2, b3, n, E, Y, b4, b5, a6 int32
	var o, y, a7, a8, F, Z, aa, a9, b6, ab, ba, ac, bb, bc, b7, bd int32
	var be, ad, ae, b8, b9, af, ca, i, cb, cc int32
	var j, cd, bf, bg, bh, bi, bj int64
	_ = by
	ag = 0
	bk = m.G0
	b = bk - 112
	m.G0 = b
	if l3 == ag {
		ah = ag
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	ah = bl
m:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	if l1 == z {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		q = l1
		goto n
	}
d:
	p = 0
	ai = 1
	aj = Fn4244(m, l1, l2, p, l3, 20448380, ai, ai, p, p, b+96)
	a = m.M
	if aj == p {
		i = p
		goto a
	}
	q = aj
n:
	ak = 0
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	bn = Fn516(m, bm, b+48, ak)
	a = m.M
	if bn != 0 {
		i = ak
		goto a
	}
	al = ah + l2
	am = al + -1
	if am != 0 {
		goto o
	}
	r = 1
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(b)+48))
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 0 {
		goto p
	}
	c = 17590208
q:
	t = 5
	bv = base.I32_div_u_s(A+4, t)
	av = 0
	aw = base.I32_div_s(A, t)
	B = A - aw*t
	ax = t - B
	if uint32(ax) < uint32(t) {
		goto r
	}
	ay = av - B
s:
	az = base.I32_div_u_s(ay<<3&248, int32(5))
	if r != 0 {
		goto t
	}
	aA = az
u:
	u = bv<<3 - aA
	if s == 0 {
		g = s
		v = u
		goto e
	}
	if u == 0 {
		g = s
		v = u
		goto e
	}
	aB = 8
	if uint32(aB) < uint32(s) {
		goto v
	}
	aC = aB
w:
	aD = aC & -8
	bw = base.I32_div_u_s(u+-1, aD)
	g = aD
	v = bw + u
e:
	if -1 < v {
		goto x
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aF == 20198044 {
		goto f
	}
	bx = Fn2627(m, aF, 20198044)
	a = m.M
	if bx != 0 {
		goto f
	}
	by = Fn4136(m)
	a = m.M
	L = 0
y:
	if L == 0 {
		i = aE
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn4116(m, bA, 17001583)
	a = m.M
	i = aE
a:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cb == 0 {
		goto z
	}
	Fn515(m, b+48)
	a = m.M
z:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cc == 0 {
		goto A
	}
	Fn515(m, b)
	a = m.M
A:
	m.G0 = b + 112
	return i
o:
	an = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if an != 0 {
		goto B
	}
	aq = am
	H = 1
C:
	ar = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if ar == 0 {
		goto D
	}
	I = 0
	as = Fn1665(m, ar, b+44, 4, 31)
	a = m.M
	if as < I {
		J = I
		goto g
	}
	if uint32(as) < 5 {
		J = 1
		goto g
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bp, 16803396)
	a = m.M
	J = bo
g:
	if J == 0 {
		i = I
		goto a
	}
	if uint32(aq) < 2 {
		r = H
		goto c
	}
D:
	at = 0
	bq = *(*int32)(unsafe.Add(a, uint32(q+12)))
	br = Fn516(m, bq, b, at)
	a = m.M
	if br != 0 {
		i = at
		goto a
	}
	r = H
	goto c
B:
	ao = 0
	G = Fn2163(m, an)
	a = m.M
	if G < ao {
		i = ao
		goto a
	}
	ap = al + -2
	if ap == 0 {
		r = G
		goto c
	}
	aq = ap
	H = G
	goto C
p:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bs == 32 {
		c = au
		goto q
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bu, 17001685)
	a = m.M
	i = bt
	goto a
r:
	ay = ax
	goto s
t:
	aA = av
	goto u
v:
	aC = s
	goto w
x:
	f = Fn743(m, v, 0)
	a = m.M
	if f != 0 {
		goto E
	}
	i = 0
	goto a
f:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	L = bz
	goto y
E:
	N = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if N == 0 {
		aG = f
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if bB == 0 {
		goto F
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N+20)))
	O = bC
G:
	e = K + (A - B)
	if uint32(e) <= uint32(K) {
		goto H
	}
	h = O
	k = K
I:
	aH = 4
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k+aH))))
	aJ = 3
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k+aJ))))
	P = 2
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(k+P))))
	Q = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(k+Q))))
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(bf)>>3))))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bD)
	bg = 255
	bh = base.I64_extend_i32_u(aL) & bg << 24
	l = 31
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(int64(uint64(bh|bf<<32)>>30))&l))))
	*(*uint8)(unsafe.Add(a, uint32(h+Q))) = uint8(bE)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aL)>>(uint(Q)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(h+P))) = uint8(bF)
	bi = cd << 16
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(base.I32_wrap_i64(bi|bh))>>20)&l))))
	*(*uint8)(unsafe.Add(a, uint32(h+aJ))) = uint8(bG)
	bj = base.I64_extend_i32_u(aK) & bg << 8
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(base.I32_wrap_i64(bj|bi))>>15)&l))))
	*(*uint8)(unsafe.Add(a, uint32(h+aH))) = uint8(bH)
	R = 5
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aK)>>(uint(P)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(h+R))) = uint8(bI)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(base.I32_wrap_i64(bj|base.I64_extend_i32_u(aI)))>>(uint(R)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(h+6))) = uint8(bJ)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+aI&l))))
	*(*uint8)(unsafe.Add(a, uint32(h+7))) = uint8(bK)
	aM = k + R
	if uint32(aM) < uint32(e) {
		h = h + 8
		k = aM
		goto I
	}
H:
	if r != 0 {
		goto J
	}
	w = 0
K:
	d = O + aw<<3
	switch B + -1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
		n = d
	}
b:
	if w == 0 {
		E = n
		goto P
	}
	if w == 0 {
		goto Q
	}
	base.MemoryFill(m, n, int32(61), w)
Q:
	E = n + w
P:
	if v == 0 {
		ad = E
		goto i
	}
	if g == 0 {
		ad = E
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if Y == 0 {
		a6 = f
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if b4 == 0 {
		goto R
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	o = b5
S:
	y = E - o
	if uint32(y) <= uint32(g) {
		be = y
		goto T
	}
	a7 = base.I32_div_u_s(y+-1, g)
	a8 = a7 + y
	F = a7 * g
	if F == 0 {
		goto k
	}
	Z = y - F
	aa = o + a8 - Z
	a9 = o + F
	if Z == 0 {
		goto U
	}
	base.MemoryCopy(m, aa, a9, Z)
U:
	b6 = 10
	*(*uint8)(unsafe.Add(a, uint32(aa+-1))) = uint8(b6)
	if F == g {
		goto k
	}
	ab = 0 - g
	ba = aa
	ac = a9 + ab
V:
	bb = ba + ab
	bc = bb + -1
	if g == 0 {
		goto W
	}
	base.MemoryCopy(m, bc, ac, g)
W:
	b7 = 10
	*(*uint8)(unsafe.Add(a, uint32(bb+-2))) = uint8(b7)
	bd = ac + ab
	if bd != o {
		ba = bc
		ac = bd
		goto V
	}
k:
	be = a8
T:
	ad = o + be
i:
	ae = *(*int32)(unsafe.Add(a, uint32(f+256)))
	if ae == 0 {
		af = f
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f+264)))
	if b8 == 0 {
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ae+20)))
	af = b9
l:
	ca = Fn744(m, f, ad-af)
	a = m.M
	i = ca
	goto a
h:
	O = aG
	goto G
F:
	aG = N + 16
	goto h
J:
	w = az
	goto K
O:
	D = 3
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e+D))))
	W = 2
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(e+W))))
	X = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+X))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(a1)>>(uint(D)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bX)
	a2 = a0 << 16
	a3 = 24
	x = 31
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(a2|a1<<(uint(a3)%32))>>22)&x))))
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(bY)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(a0)>>(uint(X)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(d+W))) = uint8(bZ)
	a4 = bW << 8
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(a4|a2)>>12)&x))))
	*(*uint8)(unsafe.Add(a, uint32(d+D))) = uint8(b0)
	a5 = 7
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(a4|V)>>(uint(a5)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(b1)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(V)>>(uint(W)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(b2)
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+V<<(uint(D)%32)&a3))))
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(b3)
	n = d + a5
	goto b
N:
	aT = 2
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e+aT))))
	C = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e+C))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aX = 3
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aW)>>(uint(aX)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bR)
	aY = aV << 8
	U = 31
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aY|aW<<16)>>14)&U))))
	*(*uint8)(unsafe.Add(a, uint32(d+C))) = uint8(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aV)>>(uint(C)%32))&U))))
	*(*uint8)(unsafe.Add(a, uint32(d+aT))) = uint8(bT)
	aZ = 4
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aY|aU)>>(uint(aZ)%32))&U))))
	*(*uint8)(unsafe.Add(a, uint32(d+aX))) = uint8(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+aU<<(uint(C)%32)&30))))
	*(*uint8)(unsafe.Add(a, uint32(d+aZ))) = uint8(bV)
	n = d + 5
	goto b
M:
	S = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+S))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aQ = 3
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aP)>>(uint(aQ)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bN)
	aR = 31
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(T|aP<<8)>>6)&aR))))
	*(*uint8)(unsafe.Add(a, uint32(d+S))) = uint8(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(T)>>(uint(S)%32))&aR))))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(bP)
	aS = 4
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+T<<(uint(aS)%32)&16))))
	*(*uint8)(unsafe.Add(a, uint32(d+aQ))) = uint8(bQ)
	n = d + aS
	goto b
L:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(aN)>>3)))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bL)
	aO = 2
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c+aN<<(uint(aO)%32)&28))))
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(bM)
	n = d + aO
	goto b
j:
	o = a6
	goto S
R:
	a6 = Y + 16
	goto j
X:
	af = ae + 16
	goto l
}
func Fn6384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bU, n, o, bV, P, Q, r, s, g, R, S, ah, T, p, bW, bX int32
	var d, bY, t, bZ, u, b0, ai, v, b1, U, k, aj, ak, al, am, V int32
	var an, ao, ap, W, aq, ar, b2, q, as, b3, b4, b5, j, b6, b7, b8 int32
	var at, b9, f, w, ca, x, y, cb, cc, au, h, av, aw, ax, ay, az int32
	var X, aA, cd, aB, ce, Y, c, cf, z, A, cg, ch, aC, i, aD, aE int32
	var aF, aG, aH, Z, aI, ci, aJ, cj, aa, aK, B, aL, ab, aM, l, aN int32
	var ck, cl, C, aO, D, aP, aQ, aR, E, aS, aT, cm, cn, aU, aV, co int32
	var aW, cp, cq, aX, cr, aY, aZ, F, a0, a1, a2, G, a3, ac, a4, e int32
	var a5, a6, cs, ct, a7, cu, a8, cv, a9, cw, ba, H, bb, bc, bd, be int32
	var cx, cy, bf, cz, bg, cA, bh, cB, bi, I, bj, bk, bl, bm, cC, cD int32
	var bn, cE, bo, cF, bp, cG, bq, J, br, bs, bt, bu, cH, cI, bv, cJ int32
	var bw, cK, bx, cL, by, K, bz, bA, bB, bC, cM, cN, bD, cO, bE, cP int32
	var bF, cQ, bG, L, bH, bI, bJ, cR, cS, ad, bK, cT, cU, ae, bL, cV int32
	var cW, af, bM, cX, cY, ag, bN, cZ, bO, c0, c1, c2, c3, c4, c5, c6 int32
	var N, c7, O, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, bP, do, bQ, bR, dp, dq, bS, dr, bT, ds, dt, b int32
	_, _, _, _ = b9, cn, co, cq
	bU = m.G0
	n = bU - 16
	m.G0 = n
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto v
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	Q = l1 + 16
	r = bV + o
m:
	s = -1
	g = 0
	R = Fn4244(m, Q, o, l2, g, 20459176, g, g, g, g, n+8)
	a = m.M
	if R == g {
		b = s
		goto a
	}
	if r == 0 {
		ah = g
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		T = 20198636
		goto o
	}
	if r != 1 {
		T = S
		goto o
	}
	f = S
	w = g
i:
	ca = 0
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[90])))
	if y == ca {
		goto w
	}
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[90]))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[91]))) = cc + -1
	Fn2197(m, y)
	a = m.M
	h = y
x:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[20]))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+3836)))
	ay = ax + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	X = h + -8
	*(*int32)(unsafe.Add(a, uint32(az))) = X
	aA = h + -4
	cd = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az | cd&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = av
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = av
	aB = aw + 3824
	ce = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ce + 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay))) = X
	Y = h
y:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = Y
	c = -1
	if Y == 0 {
		b = c
		goto a
	}
	cf = 0
	z = *(*int32)(unsafe.Add(a, _consts[20]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[90])))
	if A == cf {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[90]))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[91]))) = ch + -1
	Fn2197(m, A)
	a = m.M
	i = A
A:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[20]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+3836)))
	aG = aF + 4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	Z = i + -8
	*(*int32)(unsafe.Add(a, uint32(aH))) = Z
	aI = i + -4
	ci = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH | ci&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = aD
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aD
	aJ = aE + 3824
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cj + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG))) = Z
	aa = i
B:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aa
	if aa != 0 {
		goto C
	}
	aK = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(aK)))
	if B == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		b = c
		goto a
	}
	ab = -1
	aM = aL + ab
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		b = ab
		goto a
	}
	Fn2144(m, B)
	a = m.M
	b = ab
a:
	m.G0 = n + 16
	return b
o:
	p = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if p == 20198636 {
		f = T
		w = g
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(p+4)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW+87))))
	if bX&16 == 0 {
		goto D
	}
	d = Fn3114(m, p, n+4)
	a = m.M
	if d == 0 {
		b = s
		goto a
	}
	if d&3 == 0 {
		k = d
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bY != 0 {
		goto E
	}
	as = d - d
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if as == b3 {
		f = T
		w = d
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, b4, 16867040)
	a = m.M
	b = s
	goto a
n:
	f = 20198636
	w = ah
	goto i
v:
	P = l1 + 16
	if P == 0 {
		Q = P
		r = o
		goto m
	}
	if o != 0 {
		Q = P
		r = o
		goto m
	}
	ah = 0
	goto n
D:
	b5 = m.G0
	j = b5 - 16
	m.G0 = j
	b6 = *(*int32)(unsafe.Add(a, _consts[4]))
	if p != 20198636 {
		goto G
	}
	at = 16920033
H:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16919277
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 17048049
	*(*int32)(unsafe.Add(a, uint32(j))) = 16867589
	b9 = Fn4103(m, b6, 16847981, j)
	a = m.M
	m.G0 = j + 16
	b = s
	goto a
c:
	as = q - d
	goto F
b:
	aj = k + -5
	ak = k + -4
I:
	al = 4
	am = aj + al
	V = ak + al
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	ao = -2139062144
	if (16843008-an|an)&ao == ao {
		aj = am
		ak = V
		goto I
	}
	ap = am
	W = V
J:
	aq = 1
	ar = ap + aq
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if b2 != 0 {
		ap = ar
		W = W + aq
		goto J
	}
	q = ar
	goto c
E:
	t = d + 1
	if t&3 == 0 {
		k = t
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bZ == 0 {
		q = t
		goto c
	}
	u = d + 2
	if u&3 == 0 {
		k = u
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if b0 == 0 {
		q = u
		goto c
	}
	ai = 3
	v = d + ai
	if v&ai == 0 {
		k = v
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if b1 == 0 {
		q = v
		goto c
	}
	U = d + 4
	if U&3 != 0 {
		q = U
		goto c
	}
	k = U
	goto b
G:
	b7 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+12)))
	at = b8
	goto H
w:
	au = Fn4220(m, 20190240)
	a = m.M
	if au != 0 {
		h = au
		goto x
	}
	Fn1777(m, 20193444)
	a = m.M
	Y = 0
	goto y
z:
	aC = Fn4220(m, 20190240)
	a = m.M
	if aC != 0 {
		i = aC
		goto A
	}
	Fn1777(m, 20193444)
	a = m.M
	aa = 0
	goto B
C:
	l = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	aN = l + 72
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+40)))
	C = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, w, 20459220, 16781248)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C
	if C != 0 {
		goto K
	}
	aO = l0 + 16
	D = *(*int32)(unsafe.Add(a, uint32(aO)))
	if D == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		goto j
	}
	Fn2144(m, D)
	a = m.M
j:
	aR = l0 + 20
	E = *(*int32)(unsafe.Add(a, uint32(aR)))
	if E == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		goto k
	}
	Fn2144(m, E)
	a = m.M
k:
	cm = *(*int32)(unsafe.Add(a, _consts[1]))
	cn = Fn1132(m, cm)
	a = m.M
	b = c
	goto a
K:
	aU = *(*int32)(unsafe.Add(a, uint32(aN)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+116)))
	if aV == 0 {
		goto L
	}
	co = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, C, 20537544)
	a = m.M
p:
	if f == 20198636 {
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		e = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aX + 1
	e = f
q:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = e
	a5 = Fn2166(m, e, 16835856)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = a5
	if a5 != 0 {
		goto d
	}
	a6 = 0
	cs = *(*int32)(unsafe.Add(a, _consts[15]))
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*int32)(unsafe.Add(a, uint32(ct+88)))
	if a7 == a6 {
		a8 = a6
		goto N
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	a8 = cu
N:
	cv = Fn4118(m, a8, cs)
	a = m.M
	if cv == 0 {
		b = c
		goto a
	}
	a9 = 0
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = cw + 88
	H = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9
	if H == a9 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto d
	}
	Fn2144(m, H)
	a = m.M
d:
	bd = Fn2166(m, e, 16835950)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = bd
	if bd != 0 {
		goto e
	}
	be = 0
	cx = *(*int32)(unsafe.Add(a, _consts[15]))
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = *(*int32)(unsafe.Add(a, uint32(cy+88)))
	if bf == be {
		bg = be
		goto O
	}
	cz = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	bg = cz
O:
	cA = Fn4118(m, bg, cx)
	a = m.M
	if cA == 0 {
		b = c
		goto a
	}
	bh = 0
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = cB + 88
	I = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh
	if I == bh {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto e
	}
	Fn2144(m, I)
	a = m.M
e:
	bl = Fn2166(m, e, 16789872)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = bl
	if bl != 0 {
		goto f
	}
	bm = 0
	cC = *(*int32)(unsafe.Add(a, _consts[15]))
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*int32)(unsafe.Add(a, uint32(cD+88)))
	if bn == bm {
		bo = bm
		goto P
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	bo = cE
P:
	cF = Fn4118(m, bo, cC)
	a = m.M
	if cF == 0 {
		b = c
		goto a
	}
	bp = 0
	cG = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = cG + 88
	J = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp
	if J == bp {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto f
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto f
	}
	Fn2144(m, J)
	a = m.M
f:
	bt = Fn2166(m, e, 16962562)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = bt
	if bt != 0 {
		goto g
	}
	bu = 0
	cH = *(*int32)(unsafe.Add(a, _consts[15]))
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*int32)(unsafe.Add(a, uint32(cI+88)))
	if bv == bu {
		bw = bu
		goto Q
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	bw = cJ
Q:
	cK = Fn4118(m, bw, cH)
	a = m.M
	if cK == 0 {
		b = c
		goto a
	}
	bx = 0
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	by = cL + 88
	K = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bx
	if K == bx {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto g
	}
	Fn2144(m, K)
	a = m.M
g:
	bB = Fn2166(m, e, 16944929)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = bB
	if bB != 0 {
		goto h
	}
	bC = 0
	cM = *(*int32)(unsafe.Add(a, _consts[15]))
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = *(*int32)(unsafe.Add(a, uint32(cN+88)))
	if bD == bC {
		bE = bC
		goto R
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	bE = cO
R:
	cP = Fn4118(m, bE, cM)
	a = m.M
	if cP == 0 {
		b = c
		goto a
	}
	bF = 0
	cQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bG = cQ + 88
	L = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF
	if L == bF {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		goto h
	}
	Fn2144(m, L)
	a = m.M
h:
	bJ = Fn2166(m, e, 16793264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = bJ
	if bJ == 0 {
		goto S
	}
	ad = 0
r:
	if ad != 0 {
		b = c
		goto a
	}
	bK = Fn2166(m, e, 16897848)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = bK
	if bK == 0 {
		goto T
	}
	ae = 0
s:
	if ae != 0 {
		b = c
		goto a
	}
	bL = Fn2166(m, e, 16915345)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = bL
	if bL == 0 {
		goto U
	}
	af = 0
t:
	if af != 0 {
		b = c
		goto a
	}
	bM = Fn2166(m, e, 16917053)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = bM
	if bM == 0 {
		goto V
	}
	ag = 0
u:
	if ag != 0 {
		b = c
		goto a
	}
	bN = l0 + 8
	cZ = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = l + 72
	c0 = *(*int32)(unsafe.Add(a, uint32(bO)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+76)))
	m.T0[c1].(func(*base.Module, int32, int32))(m, cZ, l0)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c2 != 0 {
		goto W
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if c3 == 0 {
		goto X
	}
W:
	c4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+64)))
	m.T0[c6].(func(*base.Module, int32, int32, int32))(m, c4, 2979, 2980)
	a = m.M
X:
	N = l0 + 8
	c7 = *(*int32)(unsafe.Add(a, uint32(N)))
	O = l + 72
	c8 = *(*int32)(unsafe.Add(a, uint32(O)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+60)))
	m.T0[c9].(func(*base.Module, int32, int32, int32))(m, c7, 2981, 2982)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(N)))
	db = *(*int32)(unsafe.Add(a, uint32(O)))
	dc = *(*int32)(unsafe.Add(a, uint32(db+56)))
	m.T0[dc].(func(*base.Module, int32, int32))(m, da, 2983)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(N)))
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	df = *(*int32)(unsafe.Add(a, uint32(de+48)))
	m.T0[df].(func(*base.Module, int32, int32))(m, dd, 2984)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if dg == 0 {
		goto Y
	}
	dh = *(*int32)(unsafe.Add(a, uint32(N)))
	di = *(*int32)(unsafe.Add(a, uint32(O)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+52)))
	m.T0[dj].(func(*base.Module, int32, int32))(m, dh, 2985)
	a = m.M
Y:
	dk = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if dk == 0 {
		goto Z
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dm = *(*int32)(unsafe.Add(a, uint32(l+72)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+68)))
	m.T0[dn].(func(*base.Module, int32, int32))(m, dl, 2986)
	a = m.M
Z:
	bP = l0 + 8
	do = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = 72
	bR = l + bQ
	dp = *(*int32)(unsafe.Add(a, uint32(bR)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+80)))
	m.T0[dq].(func(*base.Module, int32, int32))(m, do, 2987)
	a = m.M
	bS = 0
	dr = *(*int32)(unsafe.Add(a, uint32(bP)))
	bT = *(*int32)(unsafe.Add(a, uint32(bR)))
	ds = *(*int32)(unsafe.Add(a, uint32(bT+88)))
	dt = *(*int32)(unsafe.Add(a, uint32(bT+bQ)))
	m.T0[dt].(func(*base.Module, int32, int32, int32))(m, dr, ds, bS)
	a = m.M
	b = bS
	goto a
L:
	aW = *(*int32)(unsafe.Add(a, uint32(aU+92)))
	if aW == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, _consts[92]))
	cq = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, C, cp)
	a = m.M
	goto p
M:
	cr = *(*int32)(unsafe.Add(a, uint32(l+60)))
	aY = Fn6321(m, cr, f, f)
	a = m.M
	if aY != 0 {
		e = aY
		goto q
	}
	aZ = l0 + 16
	F = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		goto l
	}
	Fn2144(m, F)
	a = m.M
l:
	a2 = l0 + 20
	G = *(*int32)(unsafe.Add(a, uint32(a2)))
	if G == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		b = c
		goto a
	}
	ac = -1
	a4 = a3 + ac
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		b = ac
		goto a
	}
	Fn2144(m, G)
	a = m.M
	b = ac
	goto a
S:
	cR = *(*int32)(unsafe.Add(a, _consts[15]))
	cS = Fn4122(m, cR)
	a = m.M
	if cS == 0 {
		ad = -1
		goto r
	}
	Fn4127(m)
	a = m.M
	ad = 0
	goto r
T:
	cT = *(*int32)(unsafe.Add(a, _consts[15]))
	cU = Fn4122(m, cT)
	a = m.M
	if cU == 0 {
		ae = -1
		goto s
	}
	Fn4127(m)
	a = m.M
	ae = 0
	goto s
U:
	cV = *(*int32)(unsafe.Add(a, _consts[15]))
	cW = Fn4122(m, cV)
	a = m.M
	if cW == 0 {
		af = -1
		goto t
	}
	Fn4127(m)
	a = m.M
	af = 0
	goto t
V:
	cX = *(*int32)(unsafe.Add(a, _consts[15]))
	cY = Fn4122(m, cX)
	a = m.M
	if cY == 0 {
		ag = -1
		goto u
	}
	Fn4127(m)
	a = m.M
	ag = 0
	goto u
}
func Fn6440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aj, b, C, q, f, e, l, ak, al, am, i, an, ao, ap, aq, ar int32
	var as, D, at, n, au, av, aw, ax, ay, az, r, aA, aB, E, F, aC int32
	var o, G, aD, s, aE, j, H, aF, I, J, t, aG, aH, aI, u, aJ int32
	var K, L, aK, k, N, aL, O, P, v, aM, aN, aO, w, Q, aP, R int32
	var S, aQ, x, T, y, U, aR, z, d, V, W, A, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, X, g, a0, Y, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, Z, bv, bw, bx, by, bz, bA, bB, bC, aa int32
	var ab, ac, ad, bD, bE, bF, bG, bH, bI, bJ, p, bK, bL, bM, bN, ae int32
	var bO, bP, h, bQ, bR, bS, bT, af, ag, bU, bV, ah, ai, B, c int32
	aj = m.G0
	b = aj - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= C {
		goto c
	}
	q = l2 + -1
	f = l0 + 4
	e = l7
	l = C
q:
	switch q {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3+l<<2)))
	i = am
d:
	if 127 < uint32(i) {
		goto t
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if an == 66 {
		n = e
		goto e
	}
	if 3 <= e {
		goto u
	}
	c = -1
a:
	m.G0 = b + 16
	return c
c:
	c = 0
	goto a
s:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l3+l<<1))))
	i = al
	goto d
r:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3+l))))
	i = ak
	goto d
f:
	if B < l5 {
		e = ai
		l = B
		goto q
	}
	goto c
t:
	o = 1
	G = 4
	aD = *(*int32)(unsafe.Add(a, uint32(l1+G)))
	s = *(*int32)(unsafe.Add(a, uint32(aD+G)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aE == 0 {
		c = o
		goto a
	}
	if l8&1 != 0 {
		goto v
	}
	j = s
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	H = j + 12
	aF = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	I = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+8, b+4)
	a = m.M
	switch I + -65534 {
	case 0:
		goto x
	case 1:
		goto g
	default:
		x = I
		T = j
	}
y:
	z = x
	d = T
	V = 1
	W = int32(uint32(x) >> 8)
z:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if A == 0 {
		c = o
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch aS {
	case 0:
		goto A
	case 1:
		goto B
	default:
		c = -3
		goto a
	}
e:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if au&1 == 0 {
		r = n
		goto h
	}
	if 1 <= n {
		goto C
	}
	c = -1
	goto a
u:
	ao = *(*int32)(unsafe.Add(a, uint32(l6)))
	ap = 27
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l6)))
	ar = 40
	*(*uint8)(unsafe.Add(a, uint32(aq+1))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l6)))
	D = 66
	*(*uint8)(unsafe.Add(a, uint32(as+2))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
	at = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = at + 3
	n = e + -3
	goto e
h:
	if 1 <= r {
		goto D
	}
	c = -1
	goto a
C:
	av = *(*int32)(unsafe.Add(a, uint32(l6)))
	aw = 15
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ay = ax & 254
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = az + 1
	r = n + -1
	goto h
D:
	aA = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(i)
	aB = *(*int32)(unsafe.Add(a, uint32(l4)))
	E = 1
	F = aB + E
	*(*int32)(unsafe.Add(a, uint32(l4))) = F
	aC = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aC + E
	ai = r + -1
	B = F
	goto f
i:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = y
	d = U
	V = aR
	W = int32(uint32(y) >> 8)
	goto z
v:
	k = s
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	N = k + 12
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	O = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+8, b+4)
	a = m.M
	switch O + -65534 {
	case 0:
		goto F
	case 1:
		goto j
	default:
		x = O
		T = k
		goto y
	}
G:
	c = -2
	goto a
g:
	L = j + 16
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aK != 0 {
		j = L
		goto w
	}
	c = o
	goto a
x:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5-J < 2 {
		goto G
	}
	t = J + 1
	switch q {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3+t<<2)))
	u = aI
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	aJ = *(*int32)(unsafe.Add(a, uint32(H)))
	K = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+8, b+4)
	a = m.M
	if K != 65535 {
		y = K
		U = j
		goto i
	}
	goto g
H:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l3+t))))
	u = aH
	goto k
I:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l3+t<<1))))
	u = aG
	goto k
j:
	S = k + 16
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aQ == 0 {
		c = o
		goto a
	}
	k = S
	goto E
F:
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5-P < 2 {
		Q = -1
		goto J
	}
	v = P + 1
	switch q {
	case 0:
		goto K
	case 1:
		goto L
	default:
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3+v<<2)))
	w = aO
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	Q = 2
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	R = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+8, b+4)
	a = m.M
	if R != 65535 {
		y = R
		U = k
		goto i
	}
	goto j
L:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(l3+v<<1))))
	w = aN
	goto l
K:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3+v))))
	w = aM
	goto l
b:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if bQ != 1 {
		goto M
	}
	if 1 <= h {
		goto N
	}
	c = -1
	goto a
B:
	Z = l0 + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bv == A {
		p = e
		goto m
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if bw != 1 {
		goto O
	}
	if 3 <= e {
		goto P
	}
	c = -1
	goto a
A:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aT&1 == 0 {
		X = A
		g = e
		goto n
	}
	if 1 <= e {
		goto Q
	}
	c = -1
	goto a
n:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	Y = X & 255
	if a0 == Y {
		h = g
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if a1 != 1 {
		goto R
	}
	if 3 <= g {
		goto S
	}
	c = -1
	goto a
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(l6)))
	aV = 15
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(aV)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aX = aW & 254
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aY + 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	X = aZ
	g = e + -1
	goto n
R:
	if Y != 194 {
		goto T
	}
	if 3 <= g {
		goto U
	}
	c = -1
	goto a
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a3 = 27
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a5 = 40
	*(*uint8)(unsafe.Add(a, uint32(a4+1))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	a8 = a7 & 127
	*(*uint8)(unsafe.Add(a, uint32(a6+2))) = uint8(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = ba + 3
	h = g + -3
	goto b
T:
	if 4 <= g {
		goto V
	}
	c = -1
	goto a
U:
	bb = *(*int32)(unsafe.Add(a, uint32(l6)))
	bc = 27
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(l6)))
	be = 36
	*(*uint8)(unsafe.Add(a, uint32(bd+1))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(l6)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bh = bg & 127
	*(*uint8)(unsafe.Add(a, uint32(bf+2))) = uint8(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bj + 3
	h = g + -3
	goto b
V:
	bk = *(*int32)(unsafe.Add(a, uint32(l6)))
	bl = 27
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l6)))
	bn = 36
	*(*uint8)(unsafe.Add(a, uint32(bm+1))) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(l6)))
	bp = 40
	*(*uint8)(unsafe.Add(a, uint32(bo+2))) = uint8(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(l6)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bs = br & 127
	*(*uint8)(unsafe.Add(a, uint32(bq+3))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bu + 4
	h = g + -4
	goto b
m:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bK&1 != 0 {
		h = p
		goto b
	}
	if 1 <= p {
		goto W
	}
	c = -1
	goto a
o:
	bD = *(*int32)(unsafe.Add(a, uint32(l6)))
	bE = 41
	*(*uint8)(unsafe.Add(a, uint32(bD+ad))) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(l6)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bH = bG & 127
	*(*uint8)(unsafe.Add(a, uint32(bF+ac))) = uint8(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bJ + ab
	p = e + aa
	goto m
O:
	if 4 <= e {
		goto X
	}
	c = -1
	goto a
P:
	bx = *(*int32)(unsafe.Add(a, uint32(l6)))
	by = 27
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(by)
	aa = -3
	ab = 3
	ac = 2
	ad = 1
	goto o
X:
	bz = *(*int32)(unsafe.Add(a, uint32(l6)))
	bA = 27
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l6)))
	bC = 36
	*(*uint8)(unsafe.Add(a, uint32(bB+1))) = uint8(bC)
	aa = -4
	ab = 4
	ac = 3
	ad = 2
	goto o
W:
	bL = *(*int32)(unsafe.Add(a, uint32(l6)))
	bM = 14
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ae = 1
	bO = bN | ae
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bP + ae
	h = p + -1
	goto b
p:
	bU = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bU + ag
	bV = *(*int32)(unsafe.Add(a, uint32(l4)))
	ah = bV + V
	*(*int32)(unsafe.Add(a, uint32(l4))) = ah
	ai = h + af
	B = ah
	goto f
M:
	if 2 <= h {
		goto Y
	}
	c = -1
	goto a
N:
	bR = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(z)
	af = -1
	ag = 1
	goto p
Y:
	bS = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(W)
	bT = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(bT+1))) = uint8(z)
	af = -2
	ag = 2
	goto p
}
func Fn6834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, bA, b, bB, am, bC, bD, w, an, o, V, bE, bF, ao, ap, I int32
	var W, aq, X, x, f, ar, as, p, bG, at, bH, au, bI, bJ, bK, av int32
	var aw, ax, bL, bM, J, bN, bO, bP, bQ, y, bR, ay, az, aA, bS, bT int32
	var bU, bV, z, aB, bW, aC, A, Y, bX, bY, bZ, b0, aD, b1, b2, b3 int32
	var aE, b4, b5, Z, aF, b6, b7, aG, aH, b8, B, h, aI, aJ, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, aK, cm, q, aL, aM int32
	var K, cn, co, aN, cp, C, i, aO, aP, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, aQ, cD, r, aR, aS, L, aT, aU, aa, ab int32
	var aV, aW, j, aX, aY, aZ, cE, a0, cF, cG, cH, a1, cI, a2, cJ, cK int32
	var cL, cM, cN, cO, a3, s, ac, g, ad, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, a4, c4, a5, c5, a6, ae, c6, c7 int32
	var af, c8, c9, k, da, db, dc, a7, dd, de, df, l, dg, dh, di, a8 int32
	var dj, dk, dl, dm, dn, do, t, dp, d, ag, u, a9, dq, D, ah, v int32
	var ba, dr, N, bb, e, bc, ds, dt, n, du, dv, dw, bd, dx, O, be int32
	var dy, dz, dA, c, dB, P, bf, bg, Q, bh, bi int32
	var dC, dD, dE, dF, dG, dH, dI, E, F, bj, bk, G, dJ, dK, dL, dM int64
	var dN, dO, dP, dQ, bl, ai, bm, R, bn, aj, bo, bp, bq, br, bs, H int64
	var bt, S, bu, ak, bv, bw, bx, by, bz, T, U, dR, dS int64
	_, _, _, _, _, _, _, _, _, _ = bC, bL, bX, ci, cz, cP, cU, cY, c2, dA
	al = 0
	bA = m.G0
	b = bA - 256
	m.G0 = b
	if l3 == al {
		am = al
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	am = bB
x:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bD
	dC = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dC
	dD = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dD
	dE = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dE
	dF = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	dG = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dG
	dH = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dH
	dI = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = -2
	if l3 != 0 {
		goto n
	}
	if l1 == 0 {
		goto n
	}
	if uint32(l2+-1) < 2 {
		o = l1
		goto y
	}
n:
	w = 0
	an = Fn4244(m, l1, l2, w, l3, 20470528, 1, 2, w, w, b+144)
	a = m.M
	if an == w {
		c = w
		goto a
	}
	o = an
y:
	V = 0
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	bF = Fn6812(m, bE, b+80)
	a = m.M
	if bF == V {
		c = V
		goto a
	}
	ao = am + l2
	ap = ao + -1
	if ap != 0 {
		goto z
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	aa = 1
	ab = -2
o:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	aV = 20198636
	s = aa
	ac = aV
	g = ab
	ad = aV
p:
	cP = base.B2i32(g == -2)
	if g == -2 {
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cQ != 0 {
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cR != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16920721
	cS = 0
	cT = *(*int32)(unsafe.Add(a, _consts[12]))
	cU = Fn4103(m, cT, 16899296, b)
	a = m.M
	c = cS
a:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn2365(m, dB)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bg
	if bg != 0 {
		goto e
	}
	Fn2144(m, P)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Q == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi
	if bi != 0 {
		goto f
	}
	Fn2144(m, Q)
	a = m.M
f:
	m.G0 = b + 256
	return c
g:
	c = 0
	goto a
q:
	cE = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if cE != 20216096 {
		goto A
	}
	a0 = 4
	cF = *(*int32)(unsafe.Add(a, uint32(j+a0)))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+87))))
	if cG&a0 != 0 {
		goto B
	}
	Fn4147(m, 16960884, 96)
	a = m.M
	a1 = -1
C:
	if a1 == 2 {
		goto D
	}
A:
	cI = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, cI, 16919180)
	a = m.M
	goto g
z:
	I = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if I != 0 {
		goto E
	}
	X = ap
	x = 20198636
F:
	f = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if f == 0 {
		as = X
		goto r
	}
	ar = X + -1
	if ar != 0 {
		as = ar
		goto r
	}
	A = 1
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	bX = base.B2i32(x == 20198636)
	if x == 20198636 {
		goto t
	}
	if f == 0 {
		goto t
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, bZ, 16898650)
	a = m.M
	c = bY
	goto a
G:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	aT = 0
	aU = 1
	if I != 20198636 {
		aW = aU
		j = I
		aX = W
		aY = aT
		aZ = aT
		goto q
	}
	aa = aU
	ab = W
	goto o
E:
	W = -2
	aq = ao + W
	if aq == 0 {
		goto G
	}
	X = aq
	x = I
	goto F
r:
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if p == 0 {
		goto H
	}
	if p != 20198636 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = -2
J:
	if !(2 <= uint32(as)) {
		A = 1
		goto s
	}
H:
	aB = 0
	bW = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aC = Fn2163(m, bW)
	a = m.M
	if aC < aB {
		c = aB
		goto a
	}
	A = aC
	goto s
I:
	bG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	at = *(*int32)(unsafe.Add(a, uint32(bG+48)))
	if at != 0 {
		goto K
	}
	au = 0
L:
	if au != 0 {
		goto M
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[4]))
	bK = *(*int32)(unsafe.Add(a, uint32(p+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	aw = Fn12692(m, av, 46)
	a = m.M
	if aw != 0 {
		goto N
	}
	ax = av
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	bL = Fn4103(m, bJ, 16850624, b+64)
	a = m.M
	c = bI
	goto a
M:
	bM = m.G0
	J = bM - 16
	m.G0 = J
	bN = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bN != 20150792 {
		goto P
	}
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[101]))
	bQ = Fn3418(m, bP, 16860708, 1)
	a = m.M
	if bQ != 0 {
		z = bO
		goto c
	}
P:
	y = Fn507(m, p)
	a = m.M
	if y != 0 {
		goto Q
	}
	z = 0
c:
	m.G0 = J + 16
	if z == 0 {
		c = V
		goto a
	}
	goto J
K:
	bH = *(*int32)(unsafe.Add(a, uint32(at+132)))
	au = base.B2i32(bH != 0)
	goto L
N:
	ax = aw + 1
	goto O
Q:
	bR = Fn1653(m, y, J+12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	if az != 0 {
		goto u
	}
	Fn2144(m, y)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if !(aA < 1) {
		bS = 0
		bT = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, bT, 16890969)
		a = m.M
		z = bS
		goto c
	}
	if !(-1 < aA) {
		bU = 0
		bV = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, bV, 16891150)
		a = m.M
		z = bU
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+76))) = bR
	z = 1
	goto c
t:
	if x != 20198636 {
		aW = A
		j = x
		aX = Y
		aY = base.B2i32(f != 0)
		aZ = f
		goto q
	}
	if f == 0 {
		aa = A
		ab = Y
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if b0 != 20216096 {
		goto R
	}
	aD = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(f+aD)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+87))))
	if b2&aD != 0 {
		goto S
	}
	Fn4147(m, 16960884, 96)
	a = m.M
	aE = -1
T:
	if aE == 2 {
		goto U
	}
R:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, b5, 16804879)
	a = m.M
	c = b4
	goto a
U:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Z
	aF = l0 + 12
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aG = 16
	aH = *(*int32)(unsafe.Add(a, uint32(f+aG)))
	b8 = m.G0
	B = b8 - aG
	m.G0 = B
	h = Fn530(m, aH, b7)
	a = m.M
	if h != 0 {
		goto V
	}
	K = 0
h:
	m.G0 = B + 16
	if K == 0 {
		c = Z
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aF)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aN = *(*int32)(unsafe.Add(a, uint32(f+20)))
	cp = m.G0
	C = cp - 16
	m.G0 = C
	i = Fn530(m, aN, co)
	a = m.M
	if i != 0 {
		goto W
	}
	L = 0
i:
	m.G0 = C + 16
	if L != 0 {
		s = A
		ac = 20198636
		g = Y
		ad = f
		goto p
	}
	c = Z
	goto a
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aE = b3
	goto T
V:
	aI = 4
	aJ = h + aI
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+87))))
	if ca&aI == 0 {
		goto X
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if cb == 2 {
		goto Y
	}
X:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[4]))
	ce = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	cf = Fn2619(m, ce)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ch = Fn2619(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(B))) = cf
	ci = Fn4103(m, cd, 16850735, B)
	a = m.M
	q = cc
j:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		K = q
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		K = q
		goto h
	}
	Fn2144(m, h)
	a = m.M
	K = q
	goto h
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bj = Fn4863(m, cj)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b+192))) = bj
	if bj != -1 {
		goto Z
	}
	ck = Fn4117(m)
	a = m.M
	if ck != 0 {
		q = 0
		goto j
	}
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aK = Fn1654(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+200))) = aK
	if aK != -1 {
		goto aa
	}
	cm = Fn4117(m)
	a = m.M
	if cm != 0 {
		q = 0
		goto j
	}
aa:
	q = 1
	goto j
W:
	aO = 4
	aP = i + aO
	cq = *(*int32)(unsafe.Add(a, uint32(aP)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq+87))))
	if cr&aO == 0 {
		goto ab
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if cs == 2 {
		goto ac
	}
ab:
	ct = 0
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	cv = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	cw = Fn2619(m, cv)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(aP)))
	cy = Fn2619(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(C))) = cw
	cz = Fn4103(m, cu, 16850735, C)
	a = m.M
	r = ct
k:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		L = r
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		L = r
		goto i
	}
	Fn2144(m, i)
	a = m.M
	L = r
	goto i
ac:
	cA = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bk = Fn4863(m, cA)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b+208))) = bk
	if bk != -1 {
		goto ad
	}
	cB = Fn4117(m)
	a = m.M
	if cB != 0 {
		r = 0
		goto k
	}
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aQ = Fn1654(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+216))) = aQ
	if aQ != -1 {
		goto ae
	}
	cD = Fn4117(m)
	a = m.M
	if cD != 0 {
		r = 0
		goto k
	}
ae:
	r = 1
	goto k
D:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a2
	cJ = *(*int32)(unsafe.Add(a, uint32(j+16)))
	cK = Fn4867(m, cJ, b+224, b+172, 1000000000, a2)
	a = m.M
	if cK == -1 {
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j+20)))
	cM = Fn4867(m, cL, b+176, b+168, 1000000000, 0)
	a = m.M
	if cM == -1 {
		goto g
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dJ
	cN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cN
	dK = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dK
	cO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cO
	if aY != 0 {
		goto af
	}
	a3 = 20198636
ag:
	s = aW
	ac = j
	g = aX
	ad = a3
	goto p
B:
	cH = *(*int32)(unsafe.Add(a, uint32(j+8)))
	a1 = cH
	goto C
af:
	a3 = aZ
	goto ag
d:
	if g == -2 {
		goto ah
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cV != -1 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16920721
		cW = 0
		cX = *(*int32)(unsafe.Add(a, _consts[12]))
		cY = Fn4103(m, cX, 16946683, b+16)
		a = m.M
		c = cW
		goto a
	}
ah:
	if s != 0 {
		goto ai
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if cZ&255 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16920721
		c0 = 0
		c1 = *(*int32)(unsafe.Add(a, _consts[12]))
		c2 = Fn4103(m, c1, 16869800, b+48)
		a = m.M
		c = c0
		goto a
	}
ai:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	if g == -2 {
		goto aj
	}
	a4 = g
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a4
	c4 = 0
	a5 = b + 32
	c5 = m.G0
	a6 = 16
	ae = c5 - a6
	m.G0 = ae
	c6 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = a5
	c7 = Fn5018(m, c6, 16920718, 16898116, a5)
	a = m.M
	m.G0 = ae + a6
	if c7 < 0 {
		c = c4
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, af)
	a = m.M
	if s != 0 {
		goto v
	}
	if g != -2 {
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c9 = m.G0
	k = c9 - 32
	m.G0 = k
	da = *(*int32)(unsafe.Add(a, uint32(b+184)))
	if da != 0 {
		a7 = 0
		goto al
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b+192)))
	*(*int64)(unsafe.Add(a, uint32(k))) = dL
	db = *(*int32)(unsafe.Add(a, uint32(b+200)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = db
	dM = *(*int64)(unsafe.Add(a, uint32(b+208)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = dM
	dc = *(*int32)(unsafe.Add(a, uint32(b+216)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = dc
	a7 = k
al:
	dd = Fn12400(m, -2, c8, a7, 1)
	a = m.M
	m.G0 = k + 32
	O = dd
l:
	if af != 0 {
		goto am
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	a4 = -1
	goto ak
v:
	if s == 0 {
		goto an
	}
	if g == -2 {
		goto ao
	}
an:
	de = *(*int32)(unsafe.Add(a, uint32(b)+112))
	df = m.G0
	l = df - 32
	m.G0 = l
	dg = *(*int32)(unsafe.Add(a, uint32(b+184)))
	if dg != 0 {
		a8 = 0
		goto ap
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b+192)))
	*(*int64)(unsafe.Add(a, uint32(l))) = dN
	dh = *(*int32)(unsafe.Add(a, uint32(b+200)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dh
	dO = *(*int64)(unsafe.Add(a, uint32(b+208)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = dO
	di = *(*int32)(unsafe.Add(a, uint32(b+216)))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = di
	a8 = l
ap:
	dj = Fn12400(m, g, de, a8, base.B2i32(s == 0))
	a = m.M
	m.G0 = l + 32
	O = dj
	goto l
ao:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if dk&1 == 0 {
		goto aq
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dm != 0 {
		t = 0
		goto ar
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dP
	dn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dn
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dQ
	do = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = do
	t = b + 224
ar:
	dp = m.G0
	d = dp - 64
	m.G0 = d
	if t != 0 {
		goto as
	}
	bl = 0
	N = 10
	T = bl
	U = bl
m:
	bb = Fn12350(m, dl, T, U, N)
	a = m.M
	if bb != 0 {
		e = bb
		goto b
	}
	bc = 0
at:
	m.G0 = d + 64
	O = bc
	goto l
aq:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dt = m.G0
	n = dt - 32
	m.G0 = n
	du = *(*int32)(unsafe.Add(a, uint32(b+184)))
	if du != 0 {
		bd = 0
		goto au
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b+192)))
	*(*int64)(unsafe.Add(a, uint32(n))) = dR
	dv = *(*int32)(unsafe.Add(a, uint32(b+200)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dv
	dS = *(*int64)(unsafe.Add(a, uint32(b+208)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = dS
	dw = *(*int32)(unsafe.Add(a, uint32(b+216)))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = dw
	bd = n
au:
	dx = Fn12400(m, -2, ds, bd, 0)
	a = m.M
	m.G0 = n + 32
	O = dx
	goto l
b:
	*(*int32)(unsafe.Add(a, _consts[102])) = e
	bc = -1
	goto at
as:
	ai = 0
	ag = *(*int32)(unsafe.Add(a, uint32(t)+8))
	switch ag + 2 {
	case 0:
		D = 0
		H = ai
		goto w
	case 1:
		goto av
	default:
	}
	u = 28
	if 999999999 < uint32(ag) {
		e = u
		goto b
	}
	bm = *(*int64)(unsafe.Add(a, uint32(t)))
	if bm < 0 {
		e = u
		goto b
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = a9
	R = 0
	Fn12735(m, d+32, bm, R, 1000000000, R, d+60)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(d)+40))
	aj = R - bn&1
	dq = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if base.B2i32(aj^bn != R)|base.B2i32(dq != a9) != 0 {
		e = u
		goto b
	}
	if aj < 0 {
		e = u
		goto b
	}
	bo = 0
	bp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	bq = bp + base.I64_extend_i32_u(ag)
	br = base.I64_extend_i32_u(base.B2i32(uint64(bq) < uint64(bp))) + aj
	bs = bo - br&1
	if bs^br != bo {
		e = u
		goto b
	}
	if bs < 0 {
		e = u
		goto b
	}
	D = 1
	H = bq
w:
	ah = *(*int32)(unsafe.Add(a, uint32(t)+24))
	switch ah + 2 {
	case 0:
		N = D
		T = H
		U = ai
		goto m
	case 1:
		goto aw
	default:
	}
	v = 28
	if 999999999 < uint32(ah) {
		e = v
		goto b
	}
	bt = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if bt < 0 {
		e = v
		goto b
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ba
	S = 0
	Fn12735(m, d, bt, S, 1000000000, S, d+28)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ak = S - bu&1
	dr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if base.B2i32(ak^bu != S)|base.B2i32(dr != ba) != 0 {
		e = v
		goto b
	}
	if ak < 0 {
		e = v
		goto b
	}
	bv = 0
	bw = *(*int64)(unsafe.Add(a, uint32(d)))
	bx = bw + base.I64_extend_i32_u(ah)
	by = base.I64_extend_i32_u(base.B2i32(uint64(bx) < uint64(bw))) + ak
	bz = bv - by&1
	if bz^by != bv {
		e = v
		goto b
	}
	if bz < 0 {
		e = v
		goto b
	}
	N = D | 4
	T = H
	U = bx
	goto m
av:
	D = 2
	H = 0
	goto w
aw:
	N = D | 8
	T = H
	U = ai
	goto m
ax:
	if -1 < O {
		c = 20198636
		goto a
	}
	be = 0
	dy = *(*int32)(unsafe.Add(a, _consts[103]))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dA = Fn4139(m, dy, dz, be)
	a = m.M
	c = be
	goto a
am:
	Fn4781(m, af)
	a = m.M
	goto ax
}
func Fn7070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bK, n, B, ag, C, D, ah, ai, aj, E, ak, bL, al, F, G, H int32
	var am, I, J, an, ao, ap, K, aq, bM, ar, L, N, as, at, bN, au int32
	var bO, bP, av, bQ, u, bR, bS, aw, ax, bT, O, v, ay, bU, g, az int32
	var d, aA, bV, aB, bW, bX, aC, bY, bZ, aD, aE, b0, b1, aF, b2, b3 int32
	var aG, aH, b, b4, b5, P, aI, b6, h, aJ, e, aK, b7, aL, b8, b9 int32
	var aM, ca, cb, aN, aO, cc, cd, aP, ce, cf, aQ, aR, c, aS, aT, aU int32
	var Q, cg, aV, aW, aX, aY, aZ, a0, ch, ci, a1, cj, ck, a2, cl, cm int32
	var a3, a4, a5, R, a6, a7, S, cn, T, U, w, x, a8, a9, ba, i int32
	var co, bb, y, cp, bc, o, cq, cr, p, cs, bd, z, V, ct, cu, cv int32
	var cw, be, q, cx, cy, r, bf, cz, cA, bg, cB, cC, bh, cD, cE, bi int32
	var W, cF, cG, cH, bj, cI, bk, bl, cJ, bm, bn, cK, cL, cM, cN, A int32
	var bo, bp, bq, br, X, s, bs, bt, bu, bv, bw, t, Y, cO, cP, cQ int32
	var cR, bx, cS, j, k, Z, by, bz, bA, bB, aa, bC, ab, ac, bD, bE int32
	var bF, ad, bG, cT, bH, ae, af, cU, l, bI, bJ, f int32
	_, _, _, _, _ = bZ, b3, cb, cf, cQ
	bK = m.G0
	n = bK - 16
	m.G0 = n
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if B == 20477916 {
		goto y
	}
	ag = 20477916
	C = *(*int32)(unsafe.Add(a, uint32(B+172)))
	if C != 0 {
		goto z
	}
	D = B
A:
	if D != ag {
		goto B
	}
	G = 1
m:
	if G == 0 {
		goto h
	}
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if H == 20477916 {
		goto C
	}
	am = 20477916
	I = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if I != 0 {
		goto D
	}
	J = H
E:
	if J != am {
		goto F
	}
	N = 1
n:
	if N == 0 {
		goto G
	}
C:
	as = 20198636
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if at == 0 {
		au = as
		goto H
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	au = bN
H:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if bO == 0 {
		av = as
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	av = bP
I:
	if au != av {
		goto J
	}
	bQ = 0
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < u {
		i = bQ
		goto e
	}
	bR = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = u + 1
	if u == 1073741823 {
		i = bR
		goto e
	}
	bS = 0
	aw = u + 2
	*(*int32)(unsafe.Add(a, _consts[9])) = aw
	ax = 20198636
	T = aw
	U = ax
	w = ax
	x = bS
K:
	if 1073741823 < T {
		goto o
	}
	a8 = T + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a8
	if a8 != 0 {
		goto o
	}
	Fn2144(m, U)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		i = x
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		i = x
		goto e
	}
	Fn2144(m, w)
	a = m.M
	i = x
e:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	y = co<<8 | bb
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	o = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[104])))
	if uint32(bc) < 3 {
		p = o
		goto f
	}
	if bb&3 != 0 {
		p = o
		goto f
	}
	cq = base.I32_rem_u_s(y, int32(100))
	if cq == 0 {
		goto L
	}
	p = o + 1
f:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	z = cs<<8 | bd
	V = y + -1
	ct = base.I32_div_s(V, int32(400))
	cu = base.I32_div_s(V, int32(-100))
	cv = base.I32_div_s(V, int32(4))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	q = *(*int32)(unsafe.Add(a, uint32(be<<2)+uint32(_consts[104])))
	if uint32(be) < 3 {
		r = q
		goto g
	}
	if bd&3 != 0 {
		r = q
		goto g
	}
	cx = base.I32_rem_u_s(z, int32(100))
	if cx == 0 {
		goto M
	}
	r = q + 1
g:
	bf = 18
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bf))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bf))))
	bg = 17
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bg))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bg))))
	bh = 19
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bh))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bh))))
	bi = (cz-cA)*60 + (cB-cC)*3600 + (cD - cE)
	W = z + -1
	cF = base.I32_div_s(W, int32(-4))
	cG = base.I32_div_s(W, int32(100))
	cH = base.I32_div_s(W, int32(-400))
	bj = 21
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bj))))
	bk = 8
	bl = 20
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bl))))
	bm = 16
	bn = 22
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bn))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bj))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bl))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bn))))
	A = cI<<(uint(bk)%32) | cJ<<(uint(bm)%32) | cK - (cL<<(uint(bk)%32) | cM<<(uint(bm)%32) | cN)
	if uint32(A) < 1000000 {
		X = A
		s = bi
		goto N
	}
	bo = 1000000
	bp = base.I32_div_s(A, bo)
	bq = bp*-1000000 + A
	br = bq >> 31
	X = br&bo + bq
	s = bp + bi + br
N:
	bs = cv + cp + cu + ct + p - cw + cF + cG + cH + (y-z)*365 - r
	if uint32(s) < 86400 {
		t = bs
		Y = s
		goto O
	}
	bt = 86400
	bu = base.I32_div_s(s, bt)
	bv = bu*-86400 + s
	bw = bv >> 31
	t = bu + bs + bw
	Y = bw&bt + bv
O:
	if uint32(t+999999999) < 1999999999 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 999999999
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[5]))
	cQ = Fn4103(m, cP, 16958502, n)
	a = m.M
	f = cO
a:
	m.G0 = n + 16
	return f
h:
	bI = 20199428
	bJ = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < bJ {
		f = bI
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = bJ + 1
	f = bI
	goto a
i:
	G = F
	goto m
z:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aj < 1 {
		F = ai
		goto i
	}
	E = C + 16
	ak = aj
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if bL == ag {
		goto R
	}
	al = ak + -1
	if al == 0 {
		F = ai
		goto i
	}
	E = E + 4
	ak = al
	goto Q
S:
	F = 0
	goto i
B:
	ah = *(*int32)(unsafe.Add(a, uint32(D+128)))
	if ah != 0 {
		D = ah
		goto A
	}
	goto S
R:
	G = 1
	goto m
d:
	if l != 20199428 {
		f = l
		goto a
	}
	goto h
G:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aa == 20474960 {
		goto T
	}
	bC = 20474960
	ab = *(*int32)(unsafe.Add(a, uint32(aa+172)))
	if ab != 0 {
		goto U
	}
	ac = aa
V:
	if ac != bC {
		goto W
	}
	af = 1
p:
	if af == 0 {
		goto h
	}
T:
	cU = Fn6965(m, l0, l1, -1)
	a = m.M
	l = cU
	goto d
j:
	N = L
	goto n
D:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if ap < 1 {
		L = ao
		goto j
	}
	K = I + 16
	aq = ap
X:
	bM = *(*int32)(unsafe.Add(a, uint32(K)))
	if bM == am {
		goto Y
	}
	ar = aq + -1
	if ar == 0 {
		L = ao
		goto j
	}
	K = K + 4
	aq = ar
	goto X
Z:
	L = 0
	goto j
F:
	an = *(*int32)(unsafe.Add(a, uint32(J+128)))
	if an != 0 {
		J = an
		goto E
	}
	goto Z
Y:
	N = 1
	goto n
J:
	if at != 0 {
		goto aa
	}
	O = 20198636
ab:
	v = 0
	ay = 16796775
	bU = m.G0
	g = bU - 48
	m.G0 = g
	az = 20198636
	if O == az {
		b = az
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = l0
	d = Fn869(m, O, ay, 16985065, g+32)
	a = m.M
	if d != 20198636 {
		goto ac
	}
	b = d
b:
	m.G0 = g + 48
	if b == 0 {
		f = v
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if b4 != 0 {
		goto ad
	}
	P = 20198636
ae:
	aI = 16796775
	b6 = m.G0
	h = b6 - 48
	m.G0 = h
	aJ = 20198636
	if P == aJ {
		c = aJ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l1
	e = Fn869(m, P, aI, 16985065, h+32)
	a = m.M
	if e != 20198636 {
		goto af
	}
	c = e
c:
	m.G0 = h + 48
	if c != 0 {
		goto ag
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		f = v
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		f = v
		goto a
	}
	Fn2144(m, b)
	a = m.M
	f = v
	goto a
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	O = bT
	goto ab
ac:
	if d == 0 {
		b = d
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aA == 20474960 {
		goto ah
	}
	bV = Fn2627(m, aA, 20474960)
	a = m.M
	if bV == 0 {
		goto ai
	}
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aB != -1 {
		goto aj
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bW == 0 {
		goto ak
	}
	b = d
	goto b
q:
	Fn2144(m, d)
	a = m.M
	b = 0
	goto b
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b1
	aF = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[4]))
	b3 = Fn4103(m, b2, 17044639, g+16)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		b = aF
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		b = aF
		goto b
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	aC = 0
	bY = *(*int32)(unsafe.Add(a, _consts[12]))
	bZ = Fn4103(m, bY, 16980265, g)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		b = aC
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE == 0 {
		goto q
	}
	b = aC
	goto b
aj:
	if uint32(aB+-1) <= 4294967293 {
		goto r
	}
	b = d
	goto b
ak:
	bX = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if bX < 1 {
		goto r
	}
	b = d
	goto b
ad:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	P = b5
	goto ae
ag:
	aU = 20198636
	if base.B2i32(b != aU)^base.B2i32(c == aU) != 0 {
		goto al
	}
	Q = 0
	cg = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, cg, 16844067)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	if aW != 0 {
		goto s
	}
	Fn2144(m, b)
	a = m.M
s:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		f = Q
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		f = Q
		goto a
	}
	Fn2144(m, c)
	a = m.M
	f = Q
	goto a
af:
	if e == 0 {
		c = e
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aK == 20474960 {
		goto am
	}
	b7 = Fn2627(m, aK, 20474960)
	a = m.M
	if b7 == 0 {
		goto an
	}
am:
	aL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aL != -1 {
		goto ao
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if b8 == 0 {
		goto ap
	}
	c = e
	goto c
t:
	Fn2144(m, e)
	a = m.M
	c = 0
	goto c
an:
	cc = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cd
	aP = 0
	ce = *(*int32)(unsafe.Add(a, _consts[4]))
	cf = Fn4103(m, ce, 17044639, h+16)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		c = aP
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		c = aP
		goto c
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	aM = 0
	ca = *(*int32)(unsafe.Add(a, _consts[12]))
	cb = Fn4103(m, ca, 16980265, h)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		c = aM
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO == 0 {
		goto t
	}
	c = aM
	goto c
ao:
	if uint32(aL+-1) <= 4294967293 {
		goto u
	}
	c = e
	goto c
ap:
	b9 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if b9 < 1 {
		goto u
	}
	c = e
	goto c
al:
	aZ = 0
	if b == c {
		S = aZ
		goto k
	}
	a0 = 12
	ch = *(*int32)(unsafe.Add(a, uint32(b+a0)))
	ci = *(*int32)(unsafe.Add(a, uint32(c+a0)))
	if ch != ci {
		goto v
	}
	a1 = 16
	cj = *(*int32)(unsafe.Add(a, uint32(b+a1)))
	ck = *(*int32)(unsafe.Add(a, uint32(c+a1)))
	if cj != ck {
		goto v
	}
	a2 = 20
	cl = *(*int32)(unsafe.Add(a, uint32(b+a2)))
	cm = *(*int32)(unsafe.Add(a, uint32(c+a2)))
	if cl == cm {
		S = aZ
		goto k
	}
v:
	a3 = Fn6964(m, b, c)
	a = m.M
	if a3 != 0 {
		S = a3
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a4 {
		goto w
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	if a5 != 0 {
		goto w
	}
	Fn2144(m, b)
	a = m.M
w:
	R = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		f = R
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		f = R
		goto a
	}
	Fn2144(m, c)
	a = m.M
	f = R
	goto a
k:
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	T = cn
	U = b
	w = c
	x = S
	goto K
L:
	cr = base.I32_rem_u_s(y, int32(400))
	if cr != 0 {
		p = o
		goto f
	}
	p = o + 1
	goto f
M:
	cy = base.I32_rem_u_s(z, int32(400))
	if cy != 0 {
		r = q
		goto g
	}
	r = q + 1
	goto g
P:
	if t|X|Y != 0 {
		goto aq
	}
	cR = *(*int32)(unsafe.Add(a, _consts[106]))
	if cR == 20474960 {
		k = 20475268
		goto ar
	}
aq:
	bx = 0
	cS = *(*int32)(unsafe.Add(a, _consts[107]))
	j = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, 20474960, bx)
	a = m.M
	if j == bx {
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j+20))) = X
	*(*int32)(unsafe.Add(a, uint32(j+16))) = Y
	*(*int32)(unsafe.Add(a, uint32(j+12))) = t
	*(*int32)(unsafe.Add(a, uint32(j+8))) = -1
	k = j
ar:
	if i == 0 {
		l = k
		goto d
	}
	Z = Fn6964(m, k, i)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < by {
		goto x
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bz
	if bz != 0 {
		goto x
	}
	Fn2144(m, k)
	a = m.M
x:
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		l = Z
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		l = Z
		goto d
	}
	Fn2144(m, i)
	a = m.M
	l = Z
	goto d
l:
	af = ae
	goto p
U:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bF < 1 {
		ae = bE
		goto l
	}
	ad = ab + 16
	bG = bF
as:
	cT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cT == bC {
		goto at
	}
	bH = bG + -1
	if bH == 0 {
		ae = bE
		goto l
	}
	ad = ad + 4
	bG = bH
	goto as
au:
	ae = 0
	goto l
W:
	bD = *(*int32)(unsafe.Add(a, uint32(ac+128)))
	if bD != 0 {
		ac = bD
		goto V
	}
	goto au
at:
	af = 1
	goto p
}
func Fn7467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, bj, b, Z, bk, bl, bm, s, aa, c, ab, bn, bo, bp, ac, J int32
	var ad, bq, t, ae, br, bs, bt, bu, bv, bw, af, ag, K, ah, L, ai int32
	var bx, by, bz, bA, aj, N, ak, al, am, an, ao, ap, u, O, aq, h int32
	var bB, v, w, bC, bD, p, bE, ar, x, as, at, n, bF, au, av, P int32
	var Q, aw, i, l, R, ax, bG, bH, ay, az, S, aA, aB, e, aC, aD int32
	var aE, bI, bJ, bK, bL, aF, bM, bN, T, aG, y, bO, bP, bQ, bR, aH int32
	var aI, bS, bT, f, z, aJ, bU, bV, bW, aK, bX, q, bY, aL, U, A int32
	var bZ, aM, b0, aN, V, B, b1, aO, C, b2, aP, j, k, aQ, b3, b4 int32
	var b5, b6, aR, aS, aT, D, aU, aV, aW, aX, E, b7, b8, aY, aZ, b9 int32
	var a0, a1, a2, W, ca, g, F, cb, cc, cd, r, a3, G, a4, a5, a6 int32
	var a7, o, H, a8, a9, I, ba, bb, bc, bd, X, be, d int32
	var bf, bg, bh, bi float64
	_, _, _, _, _ = bA, bE, bF, bN, b6
	Y = 0
	bj = m.G0
	b = bj - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if Z != 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+4)))
	Fn4116(m, bl, 16928511)
	a = m.M
	d = -1
a:
	m.G0 = b + 144
	return d
r:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+55))))
	if bm == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	s = -1
	aa = 0
	c = Fn873(m, 20290864, b+92, -2147483647, aa)
	a = m.M
	if c == aa {
		d = s
		goto a
	}
	ab = 4
	bn = *(*int32)(unsafe.Add(a, uint32(c+ab)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn+87))))
	if bo&ab != 0 {
		goto s
	}
	bp = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, bp, 16914277)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = s
		goto a
	}
	J = -1
	ad = ac + J
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		d = J
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = J
	goto a
c:
	u = 0
	if l1 == u {
		O = u
		goto t
	}
	bf = *(*float64)(unsafe.Add(a, uint32(l0+88)))
	bg = float64(1)
	if base.F64_gt(bf, bg) != 0 {
		goto u
	}
	bh = bg
v:
	O = base.I32_trunc_sat_f64_s(base.F64_mul(bh, base.F64_convert_i32_u(l1)))
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if O < aq {
		goto w
	}
	h = O
x:
	if 1029 < uint32(h+5) {
		goto y
	}
	i = h<<4 + 20252432
d:
	if i == 0 {
		o = u
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l != 0 {
		goto z
	}
	R = 0
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R < bG {
		goto A
	}
	Fn4116(m, ax, 16801249)
	a = m.M
	e = R
e:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto n
	}
	Fn2144(m, i)
	a = m.M
n:
	if e == 0 {
		o = u
		goto m
	}
	aE = 0
	bI = Fn516(m, e, b+92, aE)
	a = m.M
	if bI == aE {
		goto B
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+54))))
	if bL != 0 {
		goto C
	}
	aF = 16956163
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK
	bM = *(*int32)(unsafe.Add(a, _consts[4]))
	bN = Fn4103(m, bM, 17043766, b+48)
	a = m.M
f:
	o = e
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if H == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto g
	}
	Fn2144(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if I == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		goto h
	}
	Fn2144(m, I)
	a = m.M
h:
	bc = -1
	if o == 0 {
		d = bc
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		d = bc
		goto a
	}
	X = -1
	be = bd + X
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		d = X
		goto a
	}
	Fn2144(m, o)
	a = m.M
	d = X
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 140
	bq = m.G0
	t = bq - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b + 80
	ae = 4
	br = *(*int32)(unsafe.Add(a, uint32(c+ae)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+87))))
	if bs&ae != 0 {
		goto E
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bu, 16924329)
	a = m.M
	af = bt
F:
	m.G0 = t + 16
	if af != 0 {
		goto G
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		d = s
		goto a
	}
	K = -1
	ah = ag + K
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		d = K
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = K
	goto a
G:
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ai = *(*int32)(unsafe.Add(a, uint32(L+4)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if bx&8 != 0 {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int32)(unsafe.Add(a, _consts[4]))
	bA = Fn4103(m, bz, 17043382, b+64)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = s
		goto a
	}
	N = -1
	ak = aj + N
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		d = N
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = N
	goto a
E:
	bv = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bw = Fn4230(m, c, c+16, bv, 16914249, t+12, 0)
	a = m.M
	af = bw
	goto F
H:
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
I:
	am = *(*int32)(unsafe.Add(a, uint32(b)+136))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = an + 1
J:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
u:
	bh = bf
	goto v
w:
	h = aq
	goto x
y:
	if 2147483646 < uint32(h+1073741823) {
		goto K
	}
	bB = 0
	v = *(*int32)(unsafe.Add(a, _consts[20]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109])))
	if w == bB {
		goto L
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109]))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[110]))) = bD + -1
	Fn2197(m, w)
	a = m.M
	x = w
M:
	as = h >> 31
	*(*int32)(unsafe.Add(a, uint32(x+12))) = h ^ as - as
	at = 8
	*(*int32)(unsafe.Add(a, uint32(x+at))) = int32(uint32(h)>>30)&2 | at
	i = x
	goto d
K:
	n = Fn2372(m, 20)
	a = m.M
	if n != 0 {
		goto N
	}
	bF = Fn4137(m)
	a = m.M
	i = 0
	goto d
L:
	p = Fn2372(m, 16)
	a = m.M
	if p == 0 {
		bE = Fn4137(m)
		a = m.M
		i = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20189268
	ar = *(*int32)(unsafe.Add(a, _consts[108]))
	if 1073741823 < ar {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = ar + 1
O:
	Fn2197(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 1
	x = p
	goto M
N:
	au = h >> 31
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20189268
	av = *(*int32)(unsafe.Add(a, _consts[108]))
	if 1073741823 < av {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = av + 1
P:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = int32(uint32(h)>>30)&2 | 16
	P = n + 12
	Q = h ^ au - au
Q:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q & 1073741823
	aw = int32(uint32(Q) >> 30)
	if aw != 0 {
		P = P + 4
		Q = aw
		goto Q
	}
	i = n
	goto d
z:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+54))))
	if bH != 0 {
		goto R
	}
	ay = 54352
S:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	S = Fn873(m, 20243040+ay, b+92, -2147483646, 0)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		e = S
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		e = S
		goto e
	}
	Fn2144(m, l)
	a = m.M
	e = S
	goto e
A:
	Fn4116(m, ax, 16954031)
	a = m.M
	e = R
	goto e
R:
	ay = 54380
	goto S
B:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aG = base.B2i32(T == 0)
	y = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bO = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	if bO != bQ {
		goto U
	}
	bR = Fn7435(m, y, e, aG)
	a = m.M
	k = bR
V:
	if k == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+87))))
	if b3&16 != 0 {
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	b5 = *(*int32)(unsafe.Add(a, _consts[4]))
	b6 = Fn4103(m, b5, 17043143, b)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto i
	}
	Fn2144(m, k)
	a = m.M
i:
	Fn515(m, b+92)
	a = m.M
	goto f
C:
	aF = 17002051
	goto D
U:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if T != 0 {
		goto X
	}
	aH = 20150616
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	aI = b + 32
	bS = 0
	bT = m.G0
	f = bT - 16
	m.G0 = f
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if y == bS {
		goto Z
	}
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y | aK
	bX = Fn2179(m, z, f+12, 20287728, f+8)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if -1 < bX {
		goto aa
	}
	if q&1 != 0 {
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto o
	}
	Fn2144(m, q)
	a = m.M
o:
	U = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A&1 != 0 {
		j = U
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	aM = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		j = U
		goto b
	}
	Fn2144(m, A)
	a = m.M
	j = U
b:
	m.G0 = f + 16
	k = j
	goto V
X:
	aH = 20150632
	goto Y
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if aJ == 0 {
		goto ab
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if bU != 0 {
		j = 0
		goto b
	}
ab:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, z, bW, 16920368)
	a = m.M
	j = bV
	goto b
aa:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aI
	aN = -2
	V = Fn875(m, z, b0&aN, q&aN, aI)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if B&1 != 0 {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	aO = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto p
	}
	Fn2144(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C&1 != 0 {
		j = V
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	aP = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		j = V
		goto b
	}
	Fn2144(m, C)
	a = m.M
	j = V
	goto b
W:
	Fn515(m, b+92)
	a = m.M
	aT = l0 + 68
	D = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = k
	if D == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto j
	}
	Fn2144(m, D)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = 0
	aW = 1
	aX = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aX < aW {
		goto ac
	}
	E = aW
	bi = base.F64_div(base.F64_convert_i32_s(T), base.F64_convert_i32_u(aX))
ad:
	*(*float64)(unsafe.Add(a, uint32(l0+88))) = bi
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+55))))
	if b7 == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	Fn778(m, b+88, e)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ == aY {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	a0 = 16985590
	a1 = 16
	a2 = b + a1
	W = 0
	ca = m.G0
	g = ca - a1
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a0
	F = Fn4648(m, a0, W)
	a = m.M
	if F < W {
		r = W
		goto k
	}
	if F != 0 {
		goto ae
	}
	r = 20198636
k:
	m.G0 = g + 16
	if r != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto f
ac:
	E = aG ^ 1
	bi = float64(0)
	goto ad
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		d = E
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		d = E
		goto a
	}
	Fn2144(m, e)
	a = m.M
	d = E
	goto a
af:
	a3 = l0 + 84
	G = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = r
	if G == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto l
	}
	Fn2144(m, G)
	a = m.M
l:
	goto q
ae:
	cb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cb
	if F == 1 {
		cc = Fn4649(m, g+8, g+4)
		a = m.M
		r = cc
		goto k
	}
	cd = Fn4650(m, g+8, g+4, 0, F)
	a = m.M
	r = cd
	goto k
}
func Fn8170(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, c, d, e, f, h, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, g, bF, a2, a3, bG, a4, a5, a6 int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, a7, b7, b8, b9, ca, cb int64
	var a8, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, a9, ba, bb, bc, i, j, bd int64
	var be, bf, k, bg, bh, bi, l, n, o, bj, cv, cw, cx, cy, af, ag int64
	var ah, b, ai, aj, ak, al, am, bk, an, bl, ao, bm, bn, bo, ap, aq int64
	var ar, as, at, bp, bq, br, bs, bt, au, av, aw, ax, ay, bu, bv, bw int64
	var bx, by, az, aA, aB, aC, aD, bz, bA, bB, bC, bD, cz, bE int64
	aE = 48
	bH = *(*int64)(unsafe.Add(a, uint32(l0+aE)))
	aF = 56
	bI = *(*int64)(unsafe.Add(a, uint32(l0+aF)))
	aG = 64
	bJ = *(*int64)(unsafe.Add(a, uint32(l0+aG)))
	aH = 72
	bK = *(*int64)(unsafe.Add(a, uint32(l0+aH)))
	aI = 80
	bL = *(*int64)(unsafe.Add(a, uint32(l0+aI)))
	aJ = 88
	bM = *(*int64)(unsafe.Add(a, uint32(l0+aJ)))
	aK = 96
	bN = *(*int64)(unsafe.Add(a, uint32(l0+aK)))
	aL = 104
	bO = *(*int64)(unsafe.Add(a, uint32(l0+aL)))
	aM = 112
	bP = *(*int64)(unsafe.Add(a, uint32(l0+aM)))
	aN = 120
	bQ = *(*int64)(unsafe.Add(a, uint32(l0+aN)))
	aO = 128
	bR = *(*int64)(unsafe.Add(a, uint32(l0+aO)))
	aP = 136
	bS = *(*int64)(unsafe.Add(a, uint32(l0+aP)))
	aQ = 144
	bT = *(*int64)(unsafe.Add(a, uint32(l0+aQ)))
	aR = 152
	bU = *(*int64)(unsafe.Add(a, uint32(l0+aR)))
	aS = 160
	bV = *(*int64)(unsafe.Add(a, uint32(l0+aS)))
	aT = 168
	bW = *(*int64)(unsafe.Add(a, uint32(l0+aT)))
	aU = 176
	bX = *(*int64)(unsafe.Add(a, uint32(l0+aU)))
	aV = 184
	bY = *(*int64)(unsafe.Add(a, uint32(l0+aV)))
	aW = 192
	bZ = *(*int64)(unsafe.Add(a, uint32(l0+aW)))
	aX = 40
	b0 = *(*int64)(unsafe.Add(a, uint32(l0+aX)))
	aY = 32
	b1 = *(*int64)(unsafe.Add(a, uint32(l0+aY)))
	aZ = 24
	b2 = *(*int64)(unsafe.Add(a, uint32(l0+aZ)))
	a0 = 16
	b3 = *(*int64)(unsafe.Add(a, uint32(l0+a0)))
	a1 = 8
	b4 = *(*int64)(unsafe.Add(a, uint32(l0+a1)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	a7 = b5 ^ b6
	*(*int64)(unsafe.Add(a, uint32(l1))) = a7
	c = l1 + a1
	b7 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = b4 ^ b7
	d = l1 + a0
	b8 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = b3 ^ b8
	e = l1 + aZ
	b9 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = b2 ^ b9
	f = l1 + aY
	ca = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b1 ^ ca
	h = l1 + aX
	cb = *(*int64)(unsafe.Add(a, uint32(h)))
	a8 = b0 ^ cb
	*(*int64)(unsafe.Add(a, uint32(h))) = a8
	p = l1 + aW
	cc = *(*int64)(unsafe.Add(a, uint32(p)))
	q = l1 + aV
	cd = *(*int64)(unsafe.Add(a, uint32(q)))
	r = l1 + aU
	ce = *(*int64)(unsafe.Add(a, uint32(r)))
	s = l1 + aT
	cf = *(*int64)(unsafe.Add(a, uint32(s)))
	t = l1 + aS
	cg = *(*int64)(unsafe.Add(a, uint32(t)))
	u = l1 + aR
	ch = *(*int64)(unsafe.Add(a, uint32(u)))
	v = l1 + aQ
	ci = *(*int64)(unsafe.Add(a, uint32(v)))
	w = l1 + aP
	cj = *(*int64)(unsafe.Add(a, uint32(w)))
	x = l1 + aO
	ck = *(*int64)(unsafe.Add(a, uint32(x)))
	y = l1 + aN
	cl = *(*int64)(unsafe.Add(a, uint32(y)))
	z = l1 + aM
	cm = *(*int64)(unsafe.Add(a, uint32(z)))
	A = l1 + aL
	cn = *(*int64)(unsafe.Add(a, uint32(A)))
	B = l1 + aK
	co = *(*int64)(unsafe.Add(a, uint32(B)))
	C = l1 + aJ
	cp = *(*int64)(unsafe.Add(a, uint32(C)))
	D = l1 + aI
	cq = *(*int64)(unsafe.Add(a, uint32(D)))
	E = l1 + aH
	cr = *(*int64)(unsafe.Add(a, uint32(E)))
	F = l1 + aG
	cs = *(*int64)(unsafe.Add(a, uint32(F)))
	G = l1 + aF
	ct = *(*int64)(unsafe.Add(a, uint32(G)))
	H = l1 + aE
	cu = *(*int64)(unsafe.Add(a, uint32(H)))
	J = bI ^ ct
	K = bJ ^ cs
	L = bK ^ cr
	N = bL ^ cq
	O = bM ^ cp
	P = bN ^ co
	Q = bO ^ cn
	R = bP ^ cm
	S = bQ ^ cl
	T = bR ^ ck
	U = bS ^ cj
	V = bT ^ ci
	W = bU ^ ch
	X = bV ^ cg
	Y = bW ^ cf
	Z = bX ^ ce
	aa = bY ^ cd
	ab = bZ ^ cc
	ac = a8
	ad = bH ^ cu
	ae = a7
	I = 0
	for {
		a9 = *(*int64)(unsafe.Add(a, uint32(f)))
		ba = L ^ a9 ^ R ^ W ^ ab
		bb = *(*int64)(unsafe.Add(a, uint32(c)))
		bc = ad ^ bb ^ O ^ T ^ Y
		i = 1
		j = ba ^ base.I64_rotl(bc, i)
		*(*int64)(unsafe.Add(a, uint32(t))) = j ^ X
		*(*int64)(unsafe.Add(a, uint32(y))) = j ^ S
		*(*int64)(unsafe.Add(a, uint32(D))) = j ^ N
		*(*int64)(unsafe.Add(a, uint32(h))) = j ^ ac
		*(*int64)(unsafe.Add(a, uint32(l1))) = j ^ ae
		bd = *(*int64)(unsafe.Add(a, uint32(d)))
		be = J ^ bd ^ P ^ U ^ Z
		bf = ac ^ ae ^ N ^ S ^ X
		k = base.I64_rotl(be, i) ^ bf
		*(*int64)(unsafe.Add(a, uint32(s))) = k ^ Y
		*(*int64)(unsafe.Add(a, uint32(x))) = k ^ T
		*(*int64)(unsafe.Add(a, uint32(C))) = k ^ O
		*(*int64)(unsafe.Add(a, uint32(H))) = k ^ ad
		bg = k ^ bb
		*(*int64)(unsafe.Add(a, uint32(c))) = bg
		bh = *(*int64)(unsafe.Add(a, uint32(e)))
		bi = K ^ bh ^ Q ^ V ^ aa
		l = base.I64_rotl(bi, i) ^ bc
		*(*int64)(unsafe.Add(a, uint32(r))) = l ^ Z
		*(*int64)(unsafe.Add(a, uint32(w))) = l ^ U
		*(*int64)(unsafe.Add(a, uint32(B))) = l ^ P
		*(*int64)(unsafe.Add(a, uint32(G))) = l ^ J
		*(*int64)(unsafe.Add(a, uint32(d))) = l ^ bd
		n = base.I64_rotl(ba, i) ^ be
		*(*int64)(unsafe.Add(a, uint32(q))) = n ^ aa
		*(*int64)(unsafe.Add(a, uint32(v))) = n ^ V
		*(*int64)(unsafe.Add(a, uint32(A))) = n ^ Q
		*(*int64)(unsafe.Add(a, uint32(F))) = n ^ K
		*(*int64)(unsafe.Add(a, uint32(e))) = n ^ bh
		o = bi ^ base.I64_rotl(bf, i)
		*(*int64)(unsafe.Add(a, uint32(f))) = a9 ^ o
		*(*int64)(unsafe.Add(a, uint32(E))) = o ^ L
		*(*int64)(unsafe.Add(a, uint32(z))) = o ^ R
		*(*int64)(unsafe.Add(a, uint32(u))) = o ^ W
		*(*int64)(unsafe.Add(a, uint32(p))) = ab ^ o
		g = -96
		bj = bg
		for {
			bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
			a2 = 3
			a3 = l1 + bF<<(uint(a2)%32)
			cv = *(*int64)(unsafe.Add(a, uint32(a3)))
			cw = int64(*(*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[112]))))
			*(*int64)(unsafe.Add(a, uint32(a3))) = base.I64_rotl(bj, cw)
			bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
			a4 = l1 + bG<<(uint(a2)%32)
			cx = *(*int64)(unsafe.Add(a, uint32(a4)))
			cy = int64(*(*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[114]))))
			*(*int64)(unsafe.Add(a, uint32(a4))) = base.I64_rotl(cv, cy)
			a5 = g + 8
			if a5 != 0 {
				g = a5
				bj = cx
				continue
			}
			break
			break
		}
		af = *(*int64)(unsafe.Add(a, uint32(f)))
		ag = *(*int64)(unsafe.Add(a, uint32(c)))
		ah = *(*int64)(unsafe.Add(a, uint32(l1)))
		b = -1
		*(*int64)(unsafe.Add(a, uint32(f))) = af ^ ag&(ah^b)
		ai = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(e))) = ah&(af^b) ^ ai
		aj = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(d))) = af&(ai^b) ^ aj
		*(*int64)(unsafe.Add(a, uint32(c))) = ag ^ ai&(aj^b)
		ak = *(*int64)(unsafe.Add(a, uint32(G)))
		al = *(*int64)(unsafe.Add(a, uint32(H)))
		am = *(*int64)(unsafe.Add(a, uint32(h)))
		bk = ak&(al^b) ^ am
		*(*int64)(unsafe.Add(a, uint32(h))) = bk
		an = *(*int64)(unsafe.Add(a, uint32(F)))
		bl = al ^ an&(ak^b)
		*(*int64)(unsafe.Add(a, uint32(H))) = bl
		ao = *(*int64)(unsafe.Add(a, uint32(E)))
		bm = ak ^ ao&(an^b)
		*(*int64)(unsafe.Add(a, uint32(G))) = bm
		bn = an ^ am&(ao^b)
		*(*int64)(unsafe.Add(a, uint32(F))) = bn
		bo = ao ^ al&(am^b)
		*(*int64)(unsafe.Add(a, uint32(E))) = bo
		ap = *(*int64)(unsafe.Add(a, uint32(B)))
		aq = *(*int64)(unsafe.Add(a, uint32(A)))
		ar = *(*int64)(unsafe.Add(a, uint32(z)))
		as = *(*int64)(unsafe.Add(a, uint32(C)))
		at = *(*int64)(unsafe.Add(a, uint32(D)))
		bp = ar ^ as&(at^b)
		*(*int64)(unsafe.Add(a, uint32(z))) = bp
		bq = aq ^ at&(ar^b)
		*(*int64)(unsafe.Add(a, uint32(A))) = bq
		br = ap ^ ar&(aq^b)
		*(*int64)(unsafe.Add(a, uint32(B))) = br
		bs = as ^ aq&(ap^b)
		*(*int64)(unsafe.Add(a, uint32(C))) = bs
		bt = at ^ ap&(as^b)
		*(*int64)(unsafe.Add(a, uint32(D))) = bt
		au = *(*int64)(unsafe.Add(a, uint32(w)))
		av = *(*int64)(unsafe.Add(a, uint32(v)))
		aw = *(*int64)(unsafe.Add(a, uint32(u)))
		ax = *(*int64)(unsafe.Add(a, uint32(x)))
		ay = *(*int64)(unsafe.Add(a, uint32(y)))
		bu = aw ^ ax&(ay^b)
		*(*int64)(unsafe.Add(a, uint32(u))) = bu
		bv = av ^ ay&(aw^b)
		*(*int64)(unsafe.Add(a, uint32(v))) = bv
		bw = au ^ aw&(av^b)
		*(*int64)(unsafe.Add(a, uint32(w))) = bw
		bx = ax ^ av&(au^b)
		*(*int64)(unsafe.Add(a, uint32(x))) = bx
		by = ay ^ au&(ax^b)
		*(*int64)(unsafe.Add(a, uint32(y))) = by
		az = *(*int64)(unsafe.Add(a, uint32(r)))
		aA = *(*int64)(unsafe.Add(a, uint32(q)))
		aB = *(*int64)(unsafe.Add(a, uint32(p)))
		aC = *(*int64)(unsafe.Add(a, uint32(s)))
		aD = *(*int64)(unsafe.Add(a, uint32(t)))
		bz = aB ^ aC&(aD^b)
		*(*int64)(unsafe.Add(a, uint32(p))) = bz
		bA = aA ^ aD&(aB^b)
		*(*int64)(unsafe.Add(a, uint32(q))) = bA
		bB = az ^ aB&(aA^b)
		*(*int64)(unsafe.Add(a, uint32(r))) = bB
		bC = aC ^ aA&(az^b)
		*(*int64)(unsafe.Add(a, uint32(s))) = bC
		bD = aD ^ az&(aC^b)
		*(*int64)(unsafe.Add(a, uint32(t))) = bD
		cz = *(*int64)(unsafe.Add(a, uint32(I<<3)+uint32(_consts[111])))
		bE = ah ^ (aj&(ag^b) ^ cz)
		*(*int64)(unsafe.Add(a, uint32(l1))) = bE
		a6 = I + 1
		if a6 != 24 {
			J = bm
			K = bn
			L = bo
			N = bt
			O = bs
			P = br
			Q = bq
			R = bp
			S = by
			T = bx
			U = bw
			V = bv
			W = bu
			X = bD
			Y = bC
			Z = bB
			aa = bA
			ab = bz
			ac = bk
			ad = bl
			ae = bE
			I = a6
			continue
		}
		break
		break
	}
	return
}
func Fn8178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bs, c, aK, aL, aM, d, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, aN int32
	var aO, O, g, bt, aP, aQ, bu, aR, aS, aT, aU, P int32
	var e, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, aV, aW, aX, aY, h int64
	var i, aZ, a0, a1, j, a2, a3, a4, k, l, n, a5, bQ, bR, bS, bT int64
	var al, am, an, b, ao, ap, a6, aq, ar, as, a7, at, a8, au, a9, ba int64
	var bb, av, aw, ax, ay, az, bc, bd, be, bf, bg, aA, aB, aC, aD, aE int64
	var bh, bi, bj, bk, bl, aF, aG, aH, aI, aJ, bm, bn, bo, bp, bq, bU int64
	var br, f int64
	bs = m.G0
	c = bs - 768
	m.G0 = c
	if uint32(l2) < uint32(l1) {
	} else {
		aK = base.I32_div_u_s(l2, l1)
		aL = 1
		if uint32(aL) < uint32(aK) {
			aM = aK
		} else {
			aM = aL
		}
		d = c + 456
		o = l0 + 192
		p = l0 + 152
		q = l0 + 112
		r = l0 + 72
		s = l0 + 184
		t = l0 + 144
		u = l0 + 104
		v = l0 + 64
		w = l0 + 176
		x = l0 + 136
		y = l0 + 96
		z = l0 + 56
		A = l0 + 168
		B = l0 + 128
		C = l0 + 88
		D = l0 + 48
		E = l0 + 160
		F = l0 + 120
		G = l0 + 80
		H = l0 + 40
		I = l0 + 32
		J = l0 + 8
		K = l0 + 16
		L = l0 + 24
		N = 0
		for {
			e = 0
			*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
			*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
			*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
			*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
			*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
			*(*int64)(unsafe.Add(a, uint32(d))) = e
			aN = 256
			aO = c + aN
			base.MemoryCopy(m, aO, l0, int32(200))
			base.MemoryCopy(m, c+512, aO, aN)
			if l1 == 0 {
			} else {
				base.MemoryCopy(m, l3+N*l1, c+512, l1)
			}
			bv = *(*int64)(unsafe.Add(a, uint32(o)))
			bw = *(*int64)(unsafe.Add(a, uint32(p)))
			bx = *(*int64)(unsafe.Add(a, uint32(q)))
			by = *(*int64)(unsafe.Add(a, uint32(r)))
			bz = *(*int64)(unsafe.Add(a, uint32(s)))
			bA = *(*int64)(unsafe.Add(a, uint32(t)))
			bB = *(*int64)(unsafe.Add(a, uint32(u)))
			bC = *(*int64)(unsafe.Add(a, uint32(v)))
			bD = *(*int64)(unsafe.Add(a, uint32(w)))
			bE = *(*int64)(unsafe.Add(a, uint32(x)))
			bF = *(*int64)(unsafe.Add(a, uint32(y)))
			bG = *(*int64)(unsafe.Add(a, uint32(z)))
			bH = *(*int64)(unsafe.Add(a, uint32(A)))
			bI = *(*int64)(unsafe.Add(a, uint32(B)))
			bJ = *(*int64)(unsafe.Add(a, uint32(C)))
			bK = *(*int64)(unsafe.Add(a, uint32(D)))
			bL = *(*int64)(unsafe.Add(a, uint32(E)))
			bM = *(*int64)(unsafe.Add(a, uint32(F)))
			bN = *(*int64)(unsafe.Add(a, uint32(G)))
			bO = *(*int64)(unsafe.Add(a, uint32(H)))
			bP = *(*int64)(unsafe.Add(a, uint32(l0)))
			Q = bv
			R = bw
			S = bx
			T = by
			U = bz
			V = bA
			W = bB
			X = bC
			Y = bD
			Z = bE
			aa = bF
			ab = bG
			ac = bH
			ad = bI
			ae = bJ
			af = bK
			ag = bL
			ah = bM
			ai = bN
			aj = bO
			ak = bP
			O = 0
			for {
				aV = *(*int64)(unsafe.Add(a, uint32(I)))
				aW = T ^ aV ^ S ^ R ^ Q
				aX = *(*int64)(unsafe.Add(a, uint32(J)))
				aY = af ^ aX ^ ae ^ ad ^ ac
				h = 1
				i = aW ^ base.I64_rotl(aY, h)
				*(*int64)(unsafe.Add(a, uint32(E))) = i ^ ag
				*(*int64)(unsafe.Add(a, uint32(F))) = i ^ ah
				*(*int64)(unsafe.Add(a, uint32(G))) = i ^ ai
				*(*int64)(unsafe.Add(a, uint32(H))) = i ^ aj
				*(*int64)(unsafe.Add(a, uint32(l0))) = i ^ ak
				aZ = *(*int64)(unsafe.Add(a, uint32(K)))
				a0 = ab ^ aZ ^ aa ^ Z ^ Y
				a1 = aj ^ ak ^ ai ^ ah ^ ag
				j = base.I64_rotl(a0, h) ^ a1
				*(*int64)(unsafe.Add(a, uint32(A))) = j ^ ac
				*(*int64)(unsafe.Add(a, uint32(B))) = j ^ ad
				*(*int64)(unsafe.Add(a, uint32(C))) = j ^ ae
				*(*int64)(unsafe.Add(a, uint32(D))) = j ^ af
				a2 = j ^ aX
				*(*int64)(unsafe.Add(a, uint32(J))) = a2
				a3 = *(*int64)(unsafe.Add(a, uint32(L)))
				a4 = X ^ a3 ^ W ^ V ^ U
				k = base.I64_rotl(a4, h) ^ aY
				*(*int64)(unsafe.Add(a, uint32(w))) = k ^ Y
				*(*int64)(unsafe.Add(a, uint32(x))) = k ^ Z
				*(*int64)(unsafe.Add(a, uint32(y))) = k ^ aa
				*(*int64)(unsafe.Add(a, uint32(z))) = k ^ ab
				*(*int64)(unsafe.Add(a, uint32(K))) = k ^ aZ
				l = base.I64_rotl(aW, h) ^ a0
				*(*int64)(unsafe.Add(a, uint32(s))) = l ^ U
				*(*int64)(unsafe.Add(a, uint32(t))) = l ^ V
				*(*int64)(unsafe.Add(a, uint32(u))) = l ^ W
				*(*int64)(unsafe.Add(a, uint32(v))) = l ^ X
				*(*int64)(unsafe.Add(a, uint32(L))) = l ^ a3
				n = a4 ^ base.I64_rotl(a1, h)
				*(*int64)(unsafe.Add(a, uint32(I))) = aV ^ n
				*(*int64)(unsafe.Add(a, uint32(r))) = n ^ T
				*(*int64)(unsafe.Add(a, uint32(q))) = n ^ S
				*(*int64)(unsafe.Add(a, uint32(p))) = n ^ R
				*(*int64)(unsafe.Add(a, uint32(o))) = Q ^ n
				g = -96
				a5 = a2
				for {
					bt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
					aP = 3
					aQ = l0 + bt<<(uint(aP)%32)
					bQ = *(*int64)(unsafe.Add(a, uint32(aQ)))
					bR = int64(*(*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[112]))))
					*(*int64)(unsafe.Add(a, uint32(aQ))) = base.I64_rotl(a5, bR)
					bu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
					aR = l0 + bu<<(uint(aP)%32)
					bS = *(*int64)(unsafe.Add(a, uint32(aR)))
					bT = int64(*(*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[114]))))
					*(*int64)(unsafe.Add(a, uint32(aR))) = base.I64_rotl(bQ, bT)
					aS = g + 8
					if aS != 0 {
						g = aS
						a5 = bS
						continue
					}
					break
					break
				}
				al = *(*int64)(unsafe.Add(a, uint32(I)))
				am = *(*int64)(unsafe.Add(a, uint32(J)))
				an = *(*int64)(unsafe.Add(a, uint32(l0)))
				b = -1
				*(*int64)(unsafe.Add(a, uint32(I))) = al ^ am&(an^b)
				ao = *(*int64)(unsafe.Add(a, uint32(L)))
				*(*int64)(unsafe.Add(a, uint32(L))) = an&(al^b) ^ ao
				ap = *(*int64)(unsafe.Add(a, uint32(K)))
				*(*int64)(unsafe.Add(a, uint32(K))) = al&(ao^b) ^ ap
				*(*int64)(unsafe.Add(a, uint32(J))) = am ^ ao&(ap^b)
				a6 = an ^ ap&(am^b)
				*(*int64)(unsafe.Add(a, uint32(l0))) = a6
				aq = *(*int64)(unsafe.Add(a, uint32(z)))
				ar = *(*int64)(unsafe.Add(a, uint32(D)))
				as = *(*int64)(unsafe.Add(a, uint32(H)))
				a7 = aq&(ar^b) ^ as
				*(*int64)(unsafe.Add(a, uint32(H))) = a7
				at = *(*int64)(unsafe.Add(a, uint32(v)))
				a8 = ar ^ at&(aq^b)
				*(*int64)(unsafe.Add(a, uint32(D))) = a8
				au = *(*int64)(unsafe.Add(a, uint32(r)))
				a9 = aq ^ au&(at^b)
				*(*int64)(unsafe.Add(a, uint32(z))) = a9
				ba = at ^ as&(au^b)
				*(*int64)(unsafe.Add(a, uint32(v))) = ba
				bb = au ^ ar&(as^b)
				*(*int64)(unsafe.Add(a, uint32(r))) = bb
				av = *(*int64)(unsafe.Add(a, uint32(y)))
				aw = *(*int64)(unsafe.Add(a, uint32(u)))
				ax = *(*int64)(unsafe.Add(a, uint32(q)))
				ay = *(*int64)(unsafe.Add(a, uint32(C)))
				az = *(*int64)(unsafe.Add(a, uint32(G)))
				bc = ax ^ ay&(az^b)
				*(*int64)(unsafe.Add(a, uint32(q))) = bc
				bd = aw ^ az&(ax^b)
				*(*int64)(unsafe.Add(a, uint32(u))) = bd
				be = av ^ ax&(aw^b)
				*(*int64)(unsafe.Add(a, uint32(y))) = be
				bf = ay ^ aw&(av^b)
				*(*int64)(unsafe.Add(a, uint32(C))) = bf
				bg = az ^ av&(ay^b)
				*(*int64)(unsafe.Add(a, uint32(G))) = bg
				aA = *(*int64)(unsafe.Add(a, uint32(x)))
				aB = *(*int64)(unsafe.Add(a, uint32(t)))
				aC = *(*int64)(unsafe.Add(a, uint32(p)))
				aD = *(*int64)(unsafe.Add(a, uint32(B)))
				aE = *(*int64)(unsafe.Add(a, uint32(F)))
				bh = aC ^ aD&(aE^b)
				*(*int64)(unsafe.Add(a, uint32(p))) = bh
				bi = aB ^ aE&(aC^b)
				*(*int64)(unsafe.Add(a, uint32(t))) = bi
				bj = aA ^ aC&(aB^b)
				*(*int64)(unsafe.Add(a, uint32(x))) = bj
				bk = aD ^ aB&(aA^b)
				*(*int64)(unsafe.Add(a, uint32(B))) = bk
				bl = aE ^ aA&(aD^b)
				*(*int64)(unsafe.Add(a, uint32(F))) = bl
				aF = *(*int64)(unsafe.Add(a, uint32(w)))
				aG = *(*int64)(unsafe.Add(a, uint32(s)))
				aH = *(*int64)(unsafe.Add(a, uint32(o)))
				aI = *(*int64)(unsafe.Add(a, uint32(A)))
				aJ = *(*int64)(unsafe.Add(a, uint32(E)))
				bm = aH ^ aI&(aJ^b)
				*(*int64)(unsafe.Add(a, uint32(o))) = bm
				bn = aG ^ aJ&(aH^b)
				*(*int64)(unsafe.Add(a, uint32(s))) = bn
				bo = aF ^ aH&(aG^b)
				*(*int64)(unsafe.Add(a, uint32(w))) = bo
				bp = aI ^ aG&(aF^b)
				*(*int64)(unsafe.Add(a, uint32(A))) = bp
				bq = aJ ^ aF&(aI^b)
				*(*int64)(unsafe.Add(a, uint32(E))) = bq
				bU = *(*int64)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[111])))
				br = bU ^ a6
				*(*int64)(unsafe.Add(a, uint32(l0))) = br
				aT = O + 1
				if aT != 24 {
					Q = bm
					R = bh
					S = bc
					T = bb
					U = bn
					V = bi
					W = bd
					X = ba
					Y = bo
					Z = bj
					aa = be
					ab = a9
					ac = bp
					ad = bk
					ae = bf
					af = a8
					ag = bq
					ah = bl
					ai = bg
					aj = a7
					ak = br
					O = aT
					continue
				}
				break
				break
			}
			aU = N + 1
			if aU != aM {
				N = aU
				continue
			}
			break
			break
		}
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = f
	base.MemoryCopy(m, c, l0, int32(200))
	P = base.I32_rem_u_s(l2, l1)
	if P == 0 {
	} else {
		base.MemoryCopy(m, l3+l2-P, c, P)
	}
	m.G0 = c + 768
	return
}
func Fn8183(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, c, d, e, f, h, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, g, bF, a2, a3, bG, a4, a5, a6 int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int64
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, a7, b7, b8, b9, ca, cb int64
	var a8, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, a9, ba, bb, bc, i, j, bd int64
	var be, bf, k, bg, bh, bi, l, n, o, bj, cv, cw, cx, cy, af, ag int64
	var ah, b, ai, aj, ak, al, am, bk, an, bl, ao, bm, bn, bo, ap, aq int64
	var ar, as, at, bp, bq, br, bs, bt, au, av, aw, ax, ay, bu, bv, bw int64
	var bx, by, az, aA, aB, aC, aD, bz, bA, bB, bC, bD, cz, bE int64
	aE = 48
	bH = *(*int64)(unsafe.Add(a, uint32(l1+aE)))
	aF = 56
	bI = *(*int64)(unsafe.Add(a, uint32(l1+aF)))
	aG = 64
	bJ = *(*int64)(unsafe.Add(a, uint32(l1+aG)))
	aH = 72
	bK = *(*int64)(unsafe.Add(a, uint32(l1+aH)))
	aI = 80
	bL = *(*int64)(unsafe.Add(a, uint32(l1+aI)))
	aJ = 88
	bM = *(*int64)(unsafe.Add(a, uint32(l1+aJ)))
	aK = 96
	bN = *(*int64)(unsafe.Add(a, uint32(l1+aK)))
	aL = 104
	bO = *(*int64)(unsafe.Add(a, uint32(l1+aL)))
	aM = 112
	bP = *(*int64)(unsafe.Add(a, uint32(l1+aM)))
	aN = 120
	bQ = *(*int64)(unsafe.Add(a, uint32(l1+aN)))
	aO = 128
	bR = *(*int64)(unsafe.Add(a, uint32(l1+aO)))
	aP = 136
	bS = *(*int64)(unsafe.Add(a, uint32(l1+aP)))
	aQ = 144
	bT = *(*int64)(unsafe.Add(a, uint32(l1+aQ)))
	aR = 152
	bU = *(*int64)(unsafe.Add(a, uint32(l1+aR)))
	aS = 160
	bV = *(*int64)(unsafe.Add(a, uint32(l1+aS)))
	aT = 168
	bW = *(*int64)(unsafe.Add(a, uint32(l1+aT)))
	aU = 176
	bX = *(*int64)(unsafe.Add(a, uint32(l1+aU)))
	aV = 184
	bY = *(*int64)(unsafe.Add(a, uint32(l1+aV)))
	aW = 192
	bZ = *(*int64)(unsafe.Add(a, uint32(l1+aW)))
	aX = 40
	b0 = *(*int64)(unsafe.Add(a, uint32(l1+aX)))
	aY = 32
	b1 = *(*int64)(unsafe.Add(a, uint32(l1+aY)))
	aZ = 24
	b2 = *(*int64)(unsafe.Add(a, uint32(l1+aZ)))
	a0 = 16
	b3 = *(*int64)(unsafe.Add(a, uint32(l1+a0)))
	a1 = 8
	b4 = *(*int64)(unsafe.Add(a, uint32(l1+a1)))
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	a7 = b5 ^ b6
	*(*int64)(unsafe.Add(a, uint32(l2))) = a7
	c = l2 + a1
	b7 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = b4 ^ b7
	d = l2 + a0
	b8 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = b3 ^ b8
	e = l2 + aZ
	b9 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = b2 ^ b9
	f = l2 + aY
	ca = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(f))) = b1 ^ ca
	h = l2 + aX
	cb = *(*int64)(unsafe.Add(a, uint32(h)))
	a8 = b0 ^ cb
	*(*int64)(unsafe.Add(a, uint32(h))) = a8
	p = l2 + aW
	cc = *(*int64)(unsafe.Add(a, uint32(p)))
	q = l2 + aV
	cd = *(*int64)(unsafe.Add(a, uint32(q)))
	r = l2 + aU
	ce = *(*int64)(unsafe.Add(a, uint32(r)))
	s = l2 + aT
	cf = *(*int64)(unsafe.Add(a, uint32(s)))
	t = l2 + aS
	cg = *(*int64)(unsafe.Add(a, uint32(t)))
	u = l2 + aR
	ch = *(*int64)(unsafe.Add(a, uint32(u)))
	v = l2 + aQ
	ci = *(*int64)(unsafe.Add(a, uint32(v)))
	w = l2 + aP
	cj = *(*int64)(unsafe.Add(a, uint32(w)))
	x = l2 + aO
	ck = *(*int64)(unsafe.Add(a, uint32(x)))
	y = l2 + aN
	cl = *(*int64)(unsafe.Add(a, uint32(y)))
	z = l2 + aM
	cm = *(*int64)(unsafe.Add(a, uint32(z)))
	A = l2 + aL
	cn = *(*int64)(unsafe.Add(a, uint32(A)))
	B = l2 + aK
	co = *(*int64)(unsafe.Add(a, uint32(B)))
	C = l2 + aJ
	cp = *(*int64)(unsafe.Add(a, uint32(C)))
	D = l2 + aI
	cq = *(*int64)(unsafe.Add(a, uint32(D)))
	E = l2 + aH
	cr = *(*int64)(unsafe.Add(a, uint32(E)))
	F = l2 + aG
	cs = *(*int64)(unsafe.Add(a, uint32(F)))
	G = l2 + aF
	ct = *(*int64)(unsafe.Add(a, uint32(G)))
	H = l2 + aE
	cu = *(*int64)(unsafe.Add(a, uint32(H)))
	J = bI ^ ct
	K = bJ ^ cs
	L = bK ^ cr
	N = bL ^ cq
	O = bM ^ cp
	P = bN ^ co
	Q = bO ^ cn
	R = bP ^ cm
	S = bQ ^ cl
	T = bR ^ ck
	U = bS ^ cj
	V = bT ^ ci
	W = bU ^ ch
	X = bV ^ cg
	Y = bW ^ cf
	Z = bX ^ ce
	aa = bY ^ cd
	ab = bZ ^ cc
	ac = a8
	ad = bH ^ cu
	ae = a7
	I = 0
	for {
		a9 = *(*int64)(unsafe.Add(a, uint32(f)))
		ba = L ^ a9 ^ R ^ W ^ ab
		bb = *(*int64)(unsafe.Add(a, uint32(c)))
		bc = ad ^ bb ^ O ^ T ^ Y
		i = 1
		j = ba ^ base.I64_rotl(bc, i)
		*(*int64)(unsafe.Add(a, uint32(t))) = j ^ X
		*(*int64)(unsafe.Add(a, uint32(y))) = j ^ S
		*(*int64)(unsafe.Add(a, uint32(D))) = j ^ N
		*(*int64)(unsafe.Add(a, uint32(h))) = j ^ ac
		*(*int64)(unsafe.Add(a, uint32(l2))) = j ^ ae
		bd = *(*int64)(unsafe.Add(a, uint32(d)))
		be = J ^ bd ^ P ^ U ^ Z
		bf = ac ^ ae ^ N ^ S ^ X
		k = base.I64_rotl(be, i) ^ bf
		*(*int64)(unsafe.Add(a, uint32(s))) = k ^ Y
		*(*int64)(unsafe.Add(a, uint32(x))) = k ^ T
		*(*int64)(unsafe.Add(a, uint32(C))) = k ^ O
		*(*int64)(unsafe.Add(a, uint32(H))) = k ^ ad
		bg = k ^ bb
		*(*int64)(unsafe.Add(a, uint32(c))) = bg
		bh = *(*int64)(unsafe.Add(a, uint32(e)))
		bi = K ^ bh ^ Q ^ V ^ aa
		l = base.I64_rotl(bi, i) ^ bc
		*(*int64)(unsafe.Add(a, uint32(r))) = l ^ Z
		*(*int64)(unsafe.Add(a, uint32(w))) = l ^ U
		*(*int64)(unsafe.Add(a, uint32(B))) = l ^ P
		*(*int64)(unsafe.Add(a, uint32(G))) = l ^ J
		*(*int64)(unsafe.Add(a, uint32(d))) = l ^ bd
		n = base.I64_rotl(ba, i) ^ be
		*(*int64)(unsafe.Add(a, uint32(q))) = n ^ aa
		*(*int64)(unsafe.Add(a, uint32(v))) = n ^ V
		*(*int64)(unsafe.Add(a, uint32(A))) = n ^ Q
		*(*int64)(unsafe.Add(a, uint32(F))) = n ^ K
		*(*int64)(unsafe.Add(a, uint32(e))) = n ^ bh
		o = bi ^ base.I64_rotl(bf, i)
		*(*int64)(unsafe.Add(a, uint32(f))) = a9 ^ o
		*(*int64)(unsafe.Add(a, uint32(E))) = o ^ L
		*(*int64)(unsafe.Add(a, uint32(z))) = o ^ R
		*(*int64)(unsafe.Add(a, uint32(u))) = o ^ W
		*(*int64)(unsafe.Add(a, uint32(p))) = ab ^ o
		g = -96
		bj = bg
		for {
			bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
			a2 = 3
			a3 = l2 + bF<<(uint(a2)%32)
			cv = *(*int64)(unsafe.Add(a, uint32(a3)))
			cw = int64(*(*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[112]))))
			*(*int64)(unsafe.Add(a, uint32(a3))) = base.I64_rotl(bj, cw)
			bG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
			a4 = l2 + bG<<(uint(a2)%32)
			cx = *(*int64)(unsafe.Add(a, uint32(a4)))
			cy = int64(*(*uint32)(unsafe.Add(a, uint32(g)+uint32(_consts[114]))))
			*(*int64)(unsafe.Add(a, uint32(a4))) = base.I64_rotl(cv, cy)
			a5 = g + 8
			if a5 != 0 {
				g = a5
				bj = cx
				continue
			}
			break
			break
		}
		af = *(*int64)(unsafe.Add(a, uint32(f)))
		ag = *(*int64)(unsafe.Add(a, uint32(c)))
		ah = *(*int64)(unsafe.Add(a, uint32(l2)))
		b = -1
		*(*int64)(unsafe.Add(a, uint32(f))) = af ^ ag&(ah^b)
		ai = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(e))) = ah&(af^b) ^ ai
		aj = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(d))) = af&(ai^b) ^ aj
		*(*int64)(unsafe.Add(a, uint32(c))) = ag ^ ai&(aj^b)
		ak = *(*int64)(unsafe.Add(a, uint32(G)))
		al = *(*int64)(unsafe.Add(a, uint32(H)))
		am = *(*int64)(unsafe.Add(a, uint32(h)))
		bk = ak&(al^b) ^ am
		*(*int64)(unsafe.Add(a, uint32(h))) = bk
		an = *(*int64)(unsafe.Add(a, uint32(F)))
		bl = al ^ an&(ak^b)
		*(*int64)(unsafe.Add(a, uint32(H))) = bl
		ao = *(*int64)(unsafe.Add(a, uint32(E)))
		bm = ak ^ ao&(an^b)
		*(*int64)(unsafe.Add(a, uint32(G))) = bm
		bn = an ^ am&(ao^b)
		*(*int64)(unsafe.Add(a, uint32(F))) = bn
		bo = ao ^ al&(am^b)
		*(*int64)(unsafe.Add(a, uint32(E))) = bo
		ap = *(*int64)(unsafe.Add(a, uint32(B)))
		aq = *(*int64)(unsafe.Add(a, uint32(A)))
		ar = *(*int64)(unsafe.Add(a, uint32(z)))
		as = *(*int64)(unsafe.Add(a, uint32(C)))
		at = *(*int64)(unsafe.Add(a, uint32(D)))
		bp = ar ^ as&(at^b)
		*(*int64)(unsafe.Add(a, uint32(z))) = bp
		bq = aq ^ at&(ar^b)
		*(*int64)(unsafe.Add(a, uint32(A))) = bq
		br = ap ^ ar&(aq^b)
		*(*int64)(unsafe.Add(a, uint32(B))) = br
		bs = as ^ aq&(ap^b)
		*(*int64)(unsafe.Add(a, uint32(C))) = bs
		bt = at ^ ap&(as^b)
		*(*int64)(unsafe.Add(a, uint32(D))) = bt
		au = *(*int64)(unsafe.Add(a, uint32(w)))
		av = *(*int64)(unsafe.Add(a, uint32(v)))
		aw = *(*int64)(unsafe.Add(a, uint32(u)))
		ax = *(*int64)(unsafe.Add(a, uint32(x)))
		ay = *(*int64)(unsafe.Add(a, uint32(y)))
		bu = aw ^ ax&(ay^b)
		*(*int64)(unsafe.Add(a, uint32(u))) = bu
		bv = av ^ ay&(aw^b)
		*(*int64)(unsafe.Add(a, uint32(v))) = bv
		bw = au ^ aw&(av^b)
		*(*int64)(unsafe.Add(a, uint32(w))) = bw
		bx = ax ^ av&(au^b)
		*(*int64)(unsafe.Add(a, uint32(x))) = bx
		by = ay ^ au&(ax^b)
		*(*int64)(unsafe.Add(a, uint32(y))) = by
		az = *(*int64)(unsafe.Add(a, uint32(r)))
		aA = *(*int64)(unsafe.Add(a, uint32(q)))
		aB = *(*int64)(unsafe.Add(a, uint32(p)))
		aC = *(*int64)(unsafe.Add(a, uint32(s)))
		aD = *(*int64)(unsafe.Add(a, uint32(t)))
		bz = aB ^ aC&(aD^b)
		*(*int64)(unsafe.Add(a, uint32(p))) = bz
		bA = aA ^ aD&(aB^b)
		*(*int64)(unsafe.Add(a, uint32(q))) = bA
		bB = az ^ aB&(aA^b)
		*(*int64)(unsafe.Add(a, uint32(r))) = bB
		bC = aC ^ aA&(az^b)
		*(*int64)(unsafe.Add(a, uint32(s))) = bC
		bD = aD ^ az&(aC^b)
		*(*int64)(unsafe.Add(a, uint32(t))) = bD
		cz = *(*int64)(unsafe.Add(a, uint32(I<<3)+uint32(_consts[111])))
		bE = ah ^ (aj&(ag^b) ^ cz)
		*(*int64)(unsafe.Add(a, uint32(l2))) = bE
		a6 = I + 1
		if a6 != 24 {
			J = bm
			K = bn
			L = bo
			N = bt
			O = bs
			P = br
			Q = bq
			R = bp
			S = by
			T = bx
			U = bw
			V = bv
			W = bu
			X = bD
			Y = bC
			Z = bB
			aa = bA
			ab = bz
			ac = bk
			ad = bl
			ae = bE
			I = a6
			continue
		}
		break
		break
	}
	return
}
func Fn8352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aS, P, b, k, y, f, z, q, Q, R, A, r, S, T, d, aT int32
	var U, V, W, X, Y, g, Z, aa, ab, ac, ad, ae, af, ag, ah, B int32
	var aU, p, l, ai, aj, aV, C, aW, aX, D, aY, ak, aZ, a0, al, a1 int32
	var a2, e, am, a3, an, a4, a5, s, E, a6, a7, ao, ap, a8, a9, ba int32
	var F, bb, bc, bd, be, G, i, bf, aq, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, br, t, bs, bt, bu, bv, bw, H, bx, ar, by, bz int32
	var u, as, n, at, au, av, bA, bB, h, o, aw, bC, bD, bE, ax, bF int32
	var I, ay, bG, bH, bI, J, bJ, bK, az, bL, bM, bN, bO, bP, bQ, aA int32
	var bR, aB, bS, bT, bU, K, aC, aD, aE, j, bV, bW, bX, bY, bZ, b0 int32
	var b1, aF, b2, b3, b4, b5, aG, b6, b7, aH, b8, b9, aI, ca, aJ, cb int32
	var cc, c, cd, v int32
	var aK, aL, aM, L, aN, ce, N, w, aO, O, x int64
	var aP, cf, aQ, aR float32
	_, _ = aY, bE
	aS = m.G0
	P = 64
	b = aS - P
	m.G0 = b
	k = l0 + 492
	y = l0 + 480
	f = l5 + 12
	z = l1 + P
	q = l5 + 8
	Q = l1 + 56
	R = l0 + 488
	A = l0 + 496
	r = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	S = r + 130
	T = r + 129
	d = l3
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aT = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	U = m.T0[aT].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, l4, b+56)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	W = 1
	X = U + 4
	if base.B2i32(uint32(X) < 5)&int32(base.Ui32(int32(29))>>(uint(X&255)%32)) != 0 {
		p = W
		goto c
	}
	if l6 == 2 {
		p = W
		goto c
	}
	Y = -1
	g = l0
r:
	Z = Y + 1
	aa = *(*int32)(unsafe.Add(a, uint32(g+516)))
	if aa != 0 {
		Y = Z
		g = aa
		goto r
	}
	ab = 0
	ac = base.B2i32(l6 == ab) & base.B2i32(l0 == g)
	if ac != 0 {
		goto s
	}
	ad = 568
t:
	aK = *(*int64)(unsafe.Add(a, uint32(g+ad)))
	ae = V - d
	aL = base.I64_extend_i32_s(ae)
	if uint64(aL^-1) < uint64(aK) {
		p = ab
		goto c
	}
	af = g + 560
	ag = g + 568
	if ac != 0 {
		goto u
	}
	ah = ag
v:
	*(*int64)(unsafe.Add(a, uint32(ah))) = aK + aL
	aM = *(*int64)(unsafe.Add(a, uint32(ag)))
	L = *(*int64)(unsafe.Add(a, uint32(af)))
	aN = aM + L
	if L == 0 {
		goto w
	}
	aP = base.F32_div(base.F32_convert_i64_u(aN), base.F32_convert_i64_u(L))
x:
	ce = *(*int64)(unsafe.Add(a, uint32(g+584)))
	if uint64(aN) < uint64(ce) {
		B = 1
		goto y
	}
	cf = *(*float32)(unsafe.Add(a, uint32(g+580)))
	B = base.F32_le(aP, cf)
y:
	aU = *(*int32)(unsafe.Add(a, uint32(g+576)))
	if uint32(aU) < 2 {
		p = B
		goto c
	}
	Fn8345(m, g, 17063712)
	a = m.M
	Fn8346(m, g, Z, d, V, ae, 6929, l6)
	a = m.M
	p = B
c:
	if p != 0 {
		goto z
	}
	l = l0
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l+516)))
	if ai != 0 {
		l = ai
		goto A
	}
	aj = 43
	aV = *(*int32)(unsafe.Add(a, uint32(l+576)))
	if aV == 0 {
		c = aj
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l+568)))
	w = *(*int64)(unsafe.Add(a, uint32(l+560)))
	if w == 0 {
		goto B
	}
	aQ = base.F32_div(base.F32_convert_i64_u(N+w), base.F32_convert_i64_u(w))
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 17056240
	*(*float64)(unsafe.Add(a, uint32(b+24))) = base.F64_promote_f32(aQ)
	C = 16
	*(*int64)(unsafe.Add(a, uint32(b+C))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	aW = *(*int32)(unsafe.Add(a, _consts[115]))
	aX = m.G0
	D = aX - C
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = b
	aY = Fn12717(m, aW, 16856936, b)
	a = m.M
	m.G0 = D + C
	c = aj
a:
	m.G0 = b + 64
	return c
b:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = cd
	goto f
z:
	switch U + 4 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	case 3:
		goto F
	case 4:
		goto G
	case 10:
		goto H
	case 11, 43:
		goto i
	case 13:
		goto I
	case 14:
		goto J
	}
	aF = 23
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != b2 {
		c = aF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = aF
	goto a
s:
	ad = 560
	goto t
u:
	ah = af
	goto v
w:
	aP = base.F32_div(base.F32_convert_i64_u(aM+22), float32(22))
	goto x
B:
	aQ = base.F32_div(base.F32_convert_i64_u(N+22), float32(22))
	goto C
j:
	c = 0
	goto a
k:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j+32))))
	if b5 != 1 {
		goto K
	}
	aG = 12
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != b6 {
		c = aG
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = aG
	goto a
d:
	if j != 0 {
		goto L
	}
	c = 11
	goto a
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l7))) = b3
	goto j
I:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	by = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(l1+44)))
	u = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, l1, d+ar, by-ar)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(u)
	if u&255 == 0 {
		goto M
	}
	as = -1
	n = l0
N:
	at = as + 1
	au = *(*int32)(unsafe.Add(a, uint32(n+516)))
	if au != 0 {
		as = at
		n = au
		goto N
	}
	av = n + 568
	aO = *(*int64)(unsafe.Add(a, uint32(av)))
	if aO == -1 {
		I = u
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(av))) = aO + 1
	bA = *(*int32)(unsafe.Add(a, uint32(n+576)))
	if uint32(bA) < 2 {
		I = u
		goto l
	}
	bB = m.G0
	h = bB - 48
	m.G0 = h
	o = n
O:
	aw = *(*int32)(unsafe.Add(a, uint32(o+516)))
	if aw != 0 {
		o = aw
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o+576)))
	if bC == 0 {
		goto P
	}
	O = *(*int64)(unsafe.Add(a, uint32(o+568)))
	x = *(*int64)(unsafe.Add(a, uint32(o+560)))
	if x == 0 {
		goto Q
	}
	aR = base.F32_div(base.F32_convert_i64_u(O+x), base.F32_convert_i64_u(x))
R:
	*(*int32)(unsafe.Add(a, uint32(h+32))) = 17063712
	*(*float64)(unsafe.Add(a, uint32(h+24))) = base.F64_promote_f32(aR)
	*(*int64)(unsafe.Add(a, uint32(h+16))) = O
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	bD = *(*int32)(unsafe.Add(a, _consts[115]))
	bE = Fn12634(m, bD, 16856936, h)
	a = m.M
P:
	m.G0 = h + 48
	ax = 1
	Fn8346(m, n, at, b+55, b+56, ax, 6999, ax)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	I = bF
l:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if ay != bG {
		J = ay
		goto m
	}
	bH = Fn8251(m, l5)
	a = m.M
	if bH != 0 {
		goto S
	}
	c = 1
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if l2 != 0 {
		goto T
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l5+16)))
	if t == bs {
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(t+-1))))
	if bt == 32 {
		goto b
	}
T:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if t != bu {
		H = t
		goto n
	}
	bv = Fn8251(m, l5)
	a = m.M
	if bv != 0 {
		goto U
	}
	c = 1
	goto a
E:
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d + br
	goto i
H:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if bk != 0 {
		goto o
	}
	bl = Fn8251(m, l5)
	a = m.M
	if bl == 0 {
		goto V
	}
o:
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	bn = *(*int32)(unsafe.Add(a, uint32(Q)))
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+60, bj, f, bm)
	a = m.M
	if uint32(bo) < 2 {
		goto W
	}
	bp = Fn8251(m, l5)
	a = m.M
	if bp != 0 {
		goto o
	}
V:
	c = 1
	goto a
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	e = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	if -1 < e {
		goto X
	}
	am = 14
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != a3 {
		c = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = am
	goto a
F:
	al = 4
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != a1 {
		c = al
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = al
	goto a
G:
	ak = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != aZ {
		c = ak
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = a0
	c = ak
	goto a
X:
	if l2 != 0 {
		goto p
	}
	if e != 32 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l5+16)))
	if an == a4 {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(an+-1))))
	if a5 == 32 {
		goto b
	}
p:
	s = b + 60
	E = 0
	if e < E {
		G = E
		goto g
	}
	if 127 < uint32(e) {
		goto Y
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(e)
	i = 1
e:
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(i) <= uint32(bf-aq) {
		goto Z
	}
	bg = Fn8251(m, l5)
	a = m.M
	if bg != 0 {
		goto e
	}
	c = 1
	goto a
g:
	i = G
	goto e
Y:
	if !(2047 < uint32(e)) {
		a6 = e&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(b+61))) = uint8(a6)
		a7 = int32(uint32(e)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a7)
		i = 2
		goto e
	}
	if !(65535 < uint32(e)) {
		ao = 63
		ap = 128
		a8 = e&ao | ap
		*(*uint8)(unsafe.Add(a, uint32(b+62))) = uint8(a8)
		a9 = int32(uint32(e)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a9)
		ba = int32(uint32(e)>>6)&ao | ap
		*(*uint8)(unsafe.Add(a, uint32(b+61))) = uint8(ba)
		i = 3
		goto e
	}
	if 1114111 < uint32(e) {
		G = E
		goto g
	}
	v = 63
	F = 128
	bb = e&v | F
	*(*uint8)(unsafe.Add(a, uint32(b+v))) = uint8(bb)
	bc = int32(uint32(e)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(bc)
	bd = int32(uint32(e)>>6)&v | F
	*(*uint8)(unsafe.Add(a, uint32(b+62))) = uint8(bd)
	be = int32(uint32(e)>>12)&v | F
	*(*uint8)(unsafe.Add(a, uint32(b+61))) = uint8(be)
	G = 4
	goto g
Z:
	if i == 0 {
		goto aa
	}
	base.MemoryCopy(m, aq, b+60, i)
aa:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bh + i
	bi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = bi
	goto f
W:
	bq = *(*int32)(unsafe.Add(a, uint32(l5+16)))
	if bq != 0 {
		goto b
	}
	c = 1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	bx = 32
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(bx)
	goto b
U:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	H = bw
	goto n
M:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d + az
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if bL != 0 {
		goto q
	}
	bM = Fn8251(m, y)
	a = m.M
	if bM == 0 {
		goto ab
	}
q:
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)))
	bP = m.T0[bO].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+60, bK-az, k, bN)
	a = m.M
	if uint32(bP) < 2 {
		goto ac
	}
	bQ = Fn8251(m, y)
	a = m.M
	if bQ != 0 {
		goto q
	}
ab:
	c = 1
	goto a
Q:
	aR = base.F32_div(base.F32_convert_i64_u(O+22), float32(22))
	goto R
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(I)
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = bJ
	goto f
S:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	J = bI
	goto m
ac:
	aA = 1
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if bR == 0 {
		c = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	bS = *(*int32)(unsafe.Add(a, uint32(R)))
	if aB != bS {
		K = aB
		goto ad
	}
	bT = Fn8251(m, y)
	a = m.M
	if bT == 0 {
		c = aA
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	K = bU
ad:
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = K + aC
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if aE == aD {
		c = aC
		goto a
	}
	j = Fn8252(m, l0, r, aE, 0)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if l5 != r+80 {
		goto ae
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0+292)))
	if bW == 0 {
		goto h
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bX == 0 {
		goto af
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	if bY == 0 {
		goto d
	}
h:
	if j == 0 {
		goto b
	}
	goto k
af:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if b1 == 0 {
		goto d
	}
	goto h
ae:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bZ == 0 {
		goto d
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if b0 == 0 {
		goto h
	}
	goto d
L:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+35))))
	if b4 != 0 {
		goto k
	}
	c = 24
	goto a
K:
	b7 = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if b7 == 0 {
		goto ag
	}
	aH = 15
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != b8 {
		c = aH
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = aH
	goto a
ag:
	b9 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if b9 != 0 {
		goto ah
	}
	aI = 16
	ca = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	if l1 != ca {
		c = aI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = d
	c = aI
	goto a
ah:
	aJ = 1
	cb = Fn8342(m, l0, j, 0, aJ)
	a = m.M
	if cb != 0 {
		c = aJ
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l7))) = cc
	goto j
}
func Fn9199(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var cL, b, cM, c, z, at, au, av, V, aw, ax, ay, W, cN, cO, cP int32
	var E, f, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, X, aJ, aK, l int32
	var Y, aL, aM, cQ, A, F, aN, e, aO, d, cR, cS, Z, aP, aQ, G int32
	var aR, aS, cT, aT, cU, aU, aa, aV, cV, aW, aX, cW, ab, cX, B int32
	var ac, H, aY, I, aZ, n, o, a0, a1, J, a2, a3, a4, a5, a6, ad int64
	var a7, p, a8, a9, K, ba, bb, bc, bd, be, bf, cY, L, cZ, ae, bg int64
	var af, ag, ah, N, bh, bi, bj, bk, O, ai, bl, aj, bm, q, bn, g int64
	var r, bo, bp, P, bq, br, bs, bt, bu, bv, c0, h, s, bw, bx, Q int64
	var by, bz, bA, bB, bC, t, bD, u, bE, bF, R, bG, bH, bI, bJ, bK int64
	var bL, v, bM, bN, S, bO, bP, bQ, bR, bS, bT, c1, bU, c2, ak, bV int64
	var bW, bX, bY, bZ, c3, b0, c4, b1, w, b2, x, b3, b4, T, b5, b6 int64
	var b7, b8, b9, ca, y, cb, cc, U, cd, ce, cf, cg, ch, ci, c5, cj int64
	var c6, C, al, ck, am, cl, an, cm, ao, cn, D, co, ap, i, cp, cq int64
	var aq, cr, cs, j, ct, cu, cv, cw, cx, cy, cz, ar, as, cA, cB, k int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	_ = cN
	cL = m.G0
	b = cL - 128
	m.G0 = b
	cM = 45
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cM)
	ac = base.I64_reinterpret_f64(l0)
	H = ac & 4503599627370495
	c = l1 + base.I32_wrap_i64(int64(uint64(ac)>>63))
	z = base.I32_wrap_i64(int64(uint64(ac)>>52)) & 2047
	if z != 0 {
		goto e
	}
	if H == 0 {
		goto f
	}
	f = -324
	ai = H
	az = -1073
	bl = -2
g:
	aA = b + 48
	aj = ai << 2
	aB = int32(uint32(f*3976597)>>16) + az
	bm = base.I64_extend_i32_u(aB)
	q = (aj + bl) << (uint(bm) % 64)
	bn = 0
	aC = (292 - f) << 4
	g = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[116])))
	r = 32
	bo = int64(uint64(g) >> (uint(r) % 64))
	bp = int64(uint64(q) >> (uint(r) % 64))
	P = 4294967295
	bq = g & P
	br = q & P
	bs = bq * br
	bt = int64(uint64(bs)>>(uint(r)%64)) + bq*bp
	bu = bt&P + bo*br
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = bn*q + bn*g + bo*bp + int64(uint64(bt)>>(uint(r)%64)) + int64(uint64(bu)>>(uint(r)%64))
	*(*int64)(unsafe.Add(a, uint32(aA))) = bu<<(uint(r)%64) | bs&P
	aD = b + 32
	bv = 0
	c0 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[117])))
	h = c0 + 1
	s = 32
	bw = int64(uint64(h) >> (uint(s) % 64))
	bx = int64(uint64(q) >> (uint(s) % 64))
	Q = 4294967295
	by = h & Q
	bz = q & Q
	bA = by * bz
	bB = int64(uint64(bA)>>(uint(s)%64)) + by*bx
	bC = bB&Q + bw*bz
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = bv*q + bv*h + bw*bx + int64(uint64(bB)>>(uint(s)%64)) + int64(uint64(bC)>>(uint(s)%64))
	*(*int64)(unsafe.Add(a, uint32(aD))) = bC<<(uint(s)%64) | bA&Q
	aE = b + 80
	t = (aj | 2) << (uint(bm) % 64)
	bD = 0
	u = 32
	bE = int64(uint64(g) >> (uint(u) % 64))
	bF = int64(uint64(t) >> (uint(u) % 64))
	R = 4294967295
	bG = g & R
	bH = t & R
	bI = bG * bH
	bJ = int64(uint64(bI)>>(uint(u)%64)) + bG*bF
	bK = bJ&R + bE*bH
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = bD*t + bD*g + bE*bF + int64(uint64(bJ)>>(uint(u)%64)) + int64(uint64(bK)>>(uint(u)%64))
	*(*int64)(unsafe.Add(a, uint32(aE))) = bK<<(uint(u)%64) | bI&R
	aF = b + 64
	bL = 0
	v = 32
	bM = int64(uint64(h) >> (uint(v) % 64))
	bN = int64(uint64(t) >> (uint(v) % 64))
	S = 4294967295
	bO = h & S
	bP = t & S
	bQ = bO * bP
	bR = int64(uint64(bQ)>>(uint(v)%64)) + bO*bN
	bS = bR&S + bM*bP
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = bL*t + bL*h + bM*bN + int64(uint64(bR)>>(uint(v)%64)) + int64(uint64(bS)>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(aF))) = bS<<(uint(v)%64) | bQ&S
	bT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bU = bT + c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ak = 1
	bV = ai & ak
	bW = base.I64_extend_i32_u(base.B2i32(uint64(bU) < uint64(bT))) + c2 | base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(bU))) - bV
	bX = 40
	bY = base.I64_div_u_s(bW, bX)
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	b0 = bZ + c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	b1 = base.I64_extend_i32_u(base.B2i32(uint64(b0) < uint64(bZ))) + c4 | base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(b0))) + bV
	if uint64(b1) <= uint64(bY*bX) {
		goto h
	}
	aG = b + 16
	w = aj << (uint(base.I64_extend_i32_u(aB&63)) % 64)
	b2 = 0
	x = 32
	b3 = int64(uint64(g) >> (uint(x) % 64))
	b4 = int64(uint64(w) >> (uint(x) % 64))
	T = 4294967295
	b5 = g & T
	b6 = w & T
	b7 = b5 * b6
	b8 = int64(uint64(b7)>>(uint(x)%64)) + b5*b4
	b9 = b8&T + b3*b6
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = b2*w + b2*g + b3*b4 + int64(uint64(b8)>>(uint(x)%64)) + int64(uint64(b9)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(aG))) = b9<<(uint(x)%64) | b7&T
	ca = 0
	y = 32
	cb = int64(uint64(h) >> (uint(y) % 64))
	cc = int64(uint64(w) >> (uint(y) % 64))
	U = 4294967295
	cd = h & U
	ce = w & U
	cf = cd * ce
	cg = int64(uint64(cf)>>(uint(y)%64)) + cd*cc
	ch = cg&U + cb*ce
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ca*w + ca*h + cb*cc + int64(uint64(cg)>>(uint(y)%64)) + int64(uint64(ch)>>(uint(y)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = ch<<(uint(y)%64) | cf&U
	ci = *(*int64)(unsafe.Add(a, uint32(b)+8))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cj = ci + c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	C = base.I64_extend_i32_u(base.B2i32(uint64(cj) < uint64(ci))) + c6
	al = int64(uint64(C) >> 2)
	ck = 1
	am = al + ck
	cl = (am + al) << (uint(ck) % 64)
	if 0 <= C-cl {
		goto i
	}
	X = 1
d:
	if X != 0 {
		goto j
	}
	cn = am
k:
	if uint64(b1) <= uint64(C&-4) {
		goto l
	}
	D = am
m:
	if z != 0 {
		l = f
		i = D
		goto a
	}
	if 9999999999999999 < uint64(D) {
		l = f
		i = D
		goto a
	}
	aJ = f
	co = D
n:
	aK = aJ + -1
	ap = co * 10
	if ap < 10000000000000000 {
		aJ = aK
		co = ap
		goto n
	}
	l = aK
	i = ap
a:
	cp = base.I64_div_u_s(i, int64(100000000))
	Y = base.I32_wrap_i64(cp)
	aL = 100000000
	aM = base.I32_div_u_s(Y, aL)
	cQ = aM + 48
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(cQ)
	A = c + 1
	F = A + base.B2i32(99999999 < uint32(Y))
	cq = base.I64_extend_i32_u(Y - aM*aL)
	aq = 40
	cr = int64(uint64(cq*109951163)>>(uint(aq)%64))*4294957296 + cq
	cs = int64(uint64(cr*5243)>>19)&545460846719*65436 + cr
	j = int64(uint64(cs*103)>>10)&4222189076152335*246 + cs
	ct = 56
	cu = 65280
	cv = 16711680
	cw = 24
	cx = 4278190080
	cy = 8
	cz = j<<(uint(ct)%64) | j&cu<<(uint(aq)%64) | (j&cv<<(uint(cw)%64) | j&cx<<(uint(cy)%64)) | (int64(uint64(j)>>(uint(cy)%64))&cx | int64(uint64(j)>>(uint(cw)%64))&cv | (int64(uint64(j)>>(uint(aq)%64))&cu | int64(uint64(j)>>(uint(ct)%64))))
	*(*int64)(unsafe.Add(a, uint32(F))) = cz | 3472328296227680304
	if 9999999999999999 < i {
		goto o
	}
	aN = 15
p:
	e = aN + l
	ar = i - cp*100000000
	if ar == 0 {
		cJ = cz
		aO = F
		goto q
	}
	as = 40
	cA = int64(uint64(ar*109951163)>>(uint(as)%64))*4294957296 + ar
	cB = int64(uint64(cA*5243)>>19)&545460846719*65436 + cA
	k = int64(uint64(cB*103)>>10)&4222189076152335*246 + cB
	cC = 56
	cD = 65280
	cE = 16711680
	cF = 24
	cG = 4278190080
	cH = 8
	cI = k<<(uint(cC)%64) | k&cD<<(uint(as)%64) | (k&cE<<(uint(cF)%64) | k&cG<<(uint(cH)%64)) | (int64(uint64(k)>>(uint(cH)%64))&cG | int64(uint64(k)>>(uint(cF)%64))&cE | (int64(uint64(k)>>(uint(as)%64))&cD | int64(uint64(k)>>(uint(cC)%64))))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cI | 3472328296227680304
	cJ = cI
	aO = F + 8
q:
	cK = 1
	d = aO + int32(uint32(70-base.I32_wrap_i64(base.I64_clz(cJ<<(uint(cK)%64)|cK)))>>3) - A
	if uint32(e+5) < 21 {
		goto r
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cS = 46
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(cS)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cR)
	Z = 1
	aP = c + d + base.B2i32(uint32(Z) < uint32(d))
	aQ = e >> 31
	G = e ^ aQ - aQ
	aR = aP + base.B2i32(9 < G)
	aS = int32(uint32(G*5243) >> 19)
	cT = aS + 48
	*(*uint8)(unsafe.Add(a, uint32(aR)+1)) = uint8(cT)
	aT = aR + Z + base.B2i32(99 < G)
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(aS*-200+G<<(uint(Z)%32))+uint32(_consts[118]))))
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(cU)
	if e < 0 {
		goto s
	}
	aU = 11109
t:
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(aU)
	B = aT + 2
b:
	m.G0 = b + 128
	return B
c:
	f = (E + au) >> 20
	ai = aY
	az = z + -1074
	bl = O
	goto g
f:
	cO = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(cO)
	cP = 11824
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cP)
	B = c + 3
	goto b
e:
	at = z + -1075
	au = at * 315653
	aY = H | 4503599627370496
	if H == 0 {
		O = -1
		E = -131072
		goto c
	}
	av = b + 112
	V = au >> 20
	aw = (292 - V) << 4
	I = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[116])))
	aZ = 0
	ax = V*-217707>>16 + at
	n = aY << (uint(base.I64_extend_i32_u(ax+1)) % 64)
	o = 32
	a0 = int64(uint64(n) >> (uint(o) % 64))
	a1 = int64(uint64(I) >> (uint(o) % 64))
	J = 4294967295
	a2 = n & J
	a3 = I & J
	a4 = a2 * a3
	a5 = int64(uint64(a4)>>(uint(o)%64)) + a2*a1
	a6 = a5&J + a0*a3
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = aZ*I + aZ*n + a0*a1 + int64(uint64(a5)>>(uint(o)%64)) + int64(uint64(a6)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(av))) = a6<<(uint(o)%64) | a4&J
	ay = b + 96
	ad = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[117])))
	a7 = 0
	p = 32
	a8 = int64(uint64(n) >> (uint(p) % 64))
	a9 = int64(uint64(ad) >> (uint(p) % 64))
	K = 4294967295
	ba = n & K
	bb = ad & K
	bc = ba * bb
	bd = int64(uint64(bc)>>(uint(p)%64)) + ba*a9
	be = bd&K + a8*bb
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = a7*ad + a7*n + a8*a9 + int64(uint64(bd)>>(uint(p)%64)) + int64(uint64(be)>>(uint(p)%64))
	*(*int64)(unsafe.Add(a, uint32(ay))) = be<<(uint(p)%64) | bc&K
	bf = *(*int64)(unsafe.Add(a, uint32(b)+104))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	L = bf + cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ae = base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(bf))) + cZ
	bg = base.I64_rem_u_s(ae, int64(10))
	W = 0
	af = -2
	if L == int64(-9223372036854775807-1) {
		O = af
		E = W
		goto c
	}
	ag = bg<<60 | int64(uint64(L)>>4)
	ah = int64(uint64(I) >> (uint(base.I64_extend_i32_u(4-ax)) % 64))
	if ag == ah {
		O = af
		E = W
		goto c
	}
	N = ag + ah
	if 18446744073709551613 < uint64(N+6917529027641081855) {
		O = af
		E = W
		goto c
	}
	cN = base.B2i32(11529215046068469759 < uint64(N))
	if 11529215046068469759 < uint64(N) {
		goto u
	}
	bh = 0
v:
	bi = ae - bg + bh
	if 11529215046068469759 < uint64(N) {
		goto w
	}
	bj = ae + int64(uint64(L)>>63)
x:
	if uint64(ag) <= uint64(ah) {
		goto y
	}
	bk = bj
z:
	l = V
	i = bk
	goto a
u:
	bh = 10
	goto v
w:
	bj = bi
	goto x
y:
	bk = bi
	goto z
i:
	if C|base.I64_extend_i32_u(base.B2i32(1 < uint64(cj))) == cl {
		goto A
	}
	X = 0
	goto d
h:
	an = bY * 10
	if z != 0 {
		l = f
		i = an
		goto a
	}
	if 39999999999999999 < uint64(bW) {
		l = f
		i = an
		goto a
	}
	aH = f
	cm = an
B:
	aI = aH + -1
	ao = cm * 10
	if ao < 10000000000000000 {
		aH = aI
		cm = ao
		goto B
	}
	l = aI
	i = ao
	goto a
A:
	X = base.B2i32(C&4 == 0)
	goto d
j:
	cn = al
	goto k
l:
	D = cn
	goto m
o:
	aN = 16
	goto p
r:
	if d+-1 <= e {
		goto C
	}
	if -1 < e {
		goto D
	}
	aa = 1 - e
	aV = c + aa
	if d == 0 {
		goto E
	}
	base.MemoryCopy(m, aV, A, d)
E:
	if aa == 0 {
		goto F
	}
	base.MemoryFill(m, c, int32(48), aa)
F:
	cV = 46
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(cV)
	B = aV + d
	goto b
s:
	aU = 11621
	goto t
D:
	ab = e + 1
	if ab == 0 {
		goto G
	}
	base.MemoryCopy(m, c, A, ab)
G:
	cX = 46
	*(*uint8)(unsafe.Add(a, uint32(c+ab))) = uint8(cX)
	B = c + d + 1
	goto b
C:
	if d == 0 {
		goto H
	}
	base.MemoryCopy(m, c, A, d)
H:
	aW = e + 3
	aX = aW - d
	if aX == 0 {
		goto I
	}
	base.MemoryFill(m, c+d, int32(48), aX)
I:
	cW = 46
	*(*uint8)(unsafe.Add(a, uint32(c+e+1))) = uint8(cW)
	B = c + aW
	goto b
}
func Fn10012(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a3, a4, b, a5, a6, O, a7, a8, h, P, Q, a9, ba, bb, bc, R int32
	var o, bd, c, p, S, be, q, t, r, B, bf, bg, bh, T, U, bi int32
	var C, V, W, bj, bk, D, X, bl, bm, bn, Y, bo, bp, i, Z, aa int32
	var bq, br, bs, bt, ab, f, ac, ad, bu, d, ae, E, bv, F, bw, bx int32
	var by, bz, G, bA, bB, af, ag, ah, bC, N, g, bD, ai, bE, e, aj int32
	var H, bF, I, bG, bH, bI, bJ, J, bK, bL, ak, al, am, bM, bN, K int32
	var bO, bP, bQ, an, bR, bS, j, ao, ap, bT, bU, bV, bW, aq, bX, bY int32
	var bZ, ar, as, k, b0, b1, b2, at, b3, b4, l, au, av, b5, b6, b7 int32
	var b8, aw, b9, ca, cb, ax, ay, cc, cd, az, aA, aB, ce, cf, cg, aC int32
	var ch, ci, n, aD, aE, cj, ck, cl, cm, aF, cn, u, co, cp, aG, aH int32
	var v, cq, cr, aI, aJ, w, cs, ct, aK, aL, aM, cu, cv, s, cw, cx int32
	var aN, cy, x, cz, cA, aO, aP, y, cB, cC, aQ, aR, z, cD, cE, aS int32
	var aT, A, cF, cG, aU, aV, aW, cH, L, cI, cJ, aX, aY int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, aZ, a0, a1, a2 int64
	_, _, _, _, _, _ = a3, bl, bO, b0, ce, cu
	a3 = 0
	a4 = m.G0
	b = a4 - 336
	m.G0 = b
	cK = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = cK
	a5 = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if a5 == 2 {
		R = 20510132
		goto v
	}
	a6 = 20510128
	O = b + 288
	a7 = 0
	a8 = m.G0
	h = a8 - 32
	m.G0 = h
	P = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = a7
	Q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a9
	cL = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cL
	ba = *(*int32)(unsafe.Add(a, _consts[120]))
	if ba != 2 {
		goto w
	}
	Fn4273(m, Q)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = P
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bc == bb {
		goto m
	}
	Fn8563(m)
	a = m.M
m:
	m.G0 = h + 32
	R = 20510132
v:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn10104(m, b+8, o, R)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bd != 1 {
		goto x
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 336
	return
w:
	Fn8670(m, a6, h+8)
	a = m.M
	goto m
x:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto n
	}
	p = b + 208
	S = 0
	be = m.G0
	q = be - 48
	m.G0 = q
	t = Fn1648(m, S)
	a = m.M
	if t == S {
		goto y
	}
	r = Fn2159(m, c, t, 4)
	a = m.M
	if r != 0 {
		goto o
	}
	B = Fn4125(m)
	a = m.M
	if B == 0 {
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bg = *(*int32)(unsafe.Add(a, _consts[133]))
	if bg == 2 {
		goto A
	}
	Fn8564(m, q+47)
	a = m.M
A:
	bh = *(*int32)(unsafe.Add(a, _consts[134]))
	if bf == bh {
		goto B
	}
	Fn8565(m, q+8, B)
	a = m.M
o:
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto p
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = U
	if U != 0 {
		goto p
	}
	Fn2144(m, t)
	a = m.M
p:
	if r != 0 {
		goto C
	}
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(bi)
	C = q + 8
	cQ = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cT
l:
	m.G0 = q + 48
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if bj == 0 {
		goto D
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cX
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
F:
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[121]))
	if cI < cJ {
		goto G
	}
	Fn8601(m, c)
	a = m.M
	goto a
n:
	bl = 0
	cY = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = cY
	bm = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if bm == 2 {
		ab = 20506260
		goto H
	}
	bn = 20506256
	Y = b + 288
	bo = 0
	bp = m.G0
	i = bp - 32
	m.G0 = i
	Z = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = bo
	aa = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = Z
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bq
	cZ = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cZ
	br = *(*int32)(unsafe.Add(a, _consts[124]))
	if br != 2 {
		goto I
	}
	Fn4273(m, aa)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = Z
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bt == bs {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = i + 32
	ab = 20506260
H:
	f = b + 288
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = 0
	bu = m.G0
	d = bu - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ad
	ae = Fn1799(m, o, ac, d+44)
	a = m.M
	if ae < ad {
		goto J
	}
	if ae == 0 {
		goto K
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Fn8690(m, d, E)
	a = m.M
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bv == 0 {
		goto L
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c3
	af = 1
M:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	if ah != 0 {
		goto b
	}
	Fn2144(m, E)
	a = m.M
b:
	m.G0 = d + 96
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if bC != 1 {
		goto N
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = db
O:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto a
	}
	goto F
B:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8566(m, q+8)
	a = m.M
	goto o
y:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8981(m, p, r)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto l
	}
	Fn2144(m, r)
	a = m.M
	goto l
P:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	if bk != 0 {
		goto n
	}
	D = Fn12723(m, 8)
	a = m.M
	if D == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 36
	*(*int32)(unsafe.Add(a, uint32(D))) = 19608155
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(X)
	goto E
I:
	Fn8670(m, bn, i+8)
	a = m.M
	goto q
Q:
	Fn8570(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bB)
	af = 0
	goto M
K:
	bA = 512
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bA)
	goto b
J:
	F = Fn4125(m)
	a = m.M
	if F == 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bx = *(*int32)(unsafe.Add(a, _consts[133]))
	if bx == 2 {
		goto S
	}
	Fn8564(m, d+95)
	a = m.M
S:
	by = *(*int32)(unsafe.Add(a, _consts[134]))
	if bw == by {
		goto Q
	}
	Fn8565(m, d+56, F)
	a = m.M
T:
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bz)
	G = d + 56
	c4 = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c7
	goto b
R:
	Fn8566(m, d+56)
	a = m.M
	goto T
N:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	if l2 == 0 {
		K = N
		goto r
	}
	if N&255 != 2 {
		K = N
		goto r
	}
	g = b + 248
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	ai = 0
	bE = m.G0
	e = bE - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ai
	aj = Fn1799(m, bD, ac, e+44)
	a = m.M
	if aj < ai {
		goto U
	}
	if aj == 0 {
		goto V
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, H)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bF == 0 {
		goto W
	}
	dc = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = df
	ak = 1
X:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	if am != 0 {
		goto c
	}
	Fn2144(m, H)
	a = m.M
c:
	m.G0 = e + 96
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if bM != 0 {
		goto O
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	K = bN
r:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	bO = 0
	dk = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dk
	bP = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 335
	if bP == 2 {
		aq = 20510196
		goto Y
	}
	bQ = 20510192
	an = b + 248
	bR = 0
	bS = m.G0
	j = bS - 32
	m.G0 = j
	ao = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = bR
	ap = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ao
	bT = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bT
	dl = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dl
	bU = *(*int32)(unsafe.Add(a, _consts[126]))
	if bU != 2 {
		goto Z
	}
	Fn4273(m, ap)
	a = m.M
	bV = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = ao
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bW == bV {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = j + 32
	aq = 20510196
Y:
	Fn10104(m, b+288, o, aq)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bX != 1 {
		goto aa
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto a
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[121]))
	if bY < bZ {
		goto ab
	}
	Fn8601(m, c)
	a = m.M
	goto a
ac:
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(bL)
	ak = 0
	goto X
V:
	bK = 512
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bK)
	goto c
U:
	I = Fn4125(m)
	a = m.M
	if I == 0 {
		goto ad
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bH = *(*int32)(unsafe.Add(a, _consts[133]))
	if bH == 2 {
		goto ae
	}
	Fn8564(m, e+95)
	a = m.M
ae:
	bI = *(*int32)(unsafe.Add(a, _consts[134]))
	if bG == bI {
		goto ac
	}
	Fn8565(m, e+56, I)
	a = m.M
af:
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bJ)
	J = e + 56
	dg = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dj
	goto c
ad:
	Fn8566(m, e+56)
	a = m.M
	goto af
Z:
	Fn8670(m, bQ, j+8)
	a = m.M
	goto s
aa:
	k = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	b0 = 0
	dq = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dq
	b1 = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 335
	if b1 == 2 {
		aw = 20510148
		goto ag
	}
	b2 = 20510144
	at = b + 248
	b3 = 0
	b4 = m.G0
	l = b4 - 32
	m.G0 = l
	au = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = b3
	av = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = au
	b5 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b5
	dr = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = dr
	b6 = *(*int32)(unsafe.Add(a, _consts[128]))
	if b6 != 2 {
		goto ah
	}
	Fn4273(m, av)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = au
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if b8 == b7 {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = l + 32
	aw = 20510148
ag:
	Fn10104(m, b+288, o, aw)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if b9 != 1 {
		goto ai
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if k == 0 {
		goto d
	}
	ca = 0
	cb = *(*int32)(unsafe.Add(a, _consts[121]))
	if ca < cb {
		goto aj
	}
	Fn8601(m, k)
	a = m.M
d:
	if c == 0 {
		goto a
	}
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[121]))
	if cc < cd {
		goto ak
	}
	Fn8601(m, c)
	a = m.M
	goto a
ab:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
ah:
	Fn8670(m, b2, l+8)
	a = m.M
	goto t
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aB
	ce = 0
	dw = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dw
	cf = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 335
	if cf == 2 {
		aF = 20510164
		goto al
	}
	cg = 20510160
	aC = b + 248
	ch = 0
	ci = m.G0
	n = ci - 32
	m.G0 = n
	aD = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = ch
	aE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aD
	cj = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = cj
	dx = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = dx
	ck = *(*int32)(unsafe.Add(a, _consts[130]))
	if ck != 2 {
		goto am
	}
	Fn4273(m, aE)
	a = m.M
	cl = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = aD
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if cm == cl {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	m.G0 = n + 32
	aF = 20510164
al:
	Fn10104(m, b+288, o, aF)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cn != 1 {
		goto an
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	u = *(*int32)(unsafe.Add(a, uint32(b+204)))
	if u == 0 {
		goto e
	}
	co = 0
	cp = *(*int32)(unsafe.Add(a, _consts[121]))
	if co < cp {
		goto ao
	}
	Fn8601(m, u)
	a = m.M
ap:
	v = *(*int32)(unsafe.Add(a, uint32(b+200)))
	if v == 0 {
		goto f
	}
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[121]))
	if cq < cr {
		goto aq
	}
	Fn8601(m, v)
	a = m.M
ar:
	w = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if w == 0 {
		goto g
	}
	cs = 0
	ct = *(*int32)(unsafe.Add(a, _consts[121]))
	if cs < ct {
		goto as
	}
	Fn8601(m, w)
	a = m.M
at:
	goto a
aj:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
	goto d
ak:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
am:
	Fn8670(m, cg, n+8)
	a = m.M
	goto u
an:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aM
	cu = 20510168
	cv = m.G0
	s = cv - 16
	m.G0 = s
	dC = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = dC
	cw = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, uint32(s))) = s + 15
	if cw != 2 {
		goto au
	}
	aN = 20510180
av:
	m.G0 = s + 16
	Fn10104(m, b+288, o, aN)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cy != 1 {
		goto aw
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	x = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if x == 0 {
		goto h
	}
	cz = 0
	cA = *(*int32)(unsafe.Add(a, _consts[121]))
	if cz < cA {
		goto ax
	}
	Fn8601(m, x)
	a = m.M
ay:
	y = *(*int32)(unsafe.Add(a, uint32(b+204)))
	if y == 0 {
		goto i
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[121]))
	if cB < cC {
		goto az
	}
	Fn8601(m, y)
	a = m.M
aA:
	z = *(*int32)(unsafe.Add(a, uint32(b+200)))
	if z == 0 {
		goto j
	}
	cD = 0
	cE = *(*int32)(unsafe.Add(a, _consts[121]))
	if cD < cE {
		goto aB
	}
	Fn8601(m, z)
	a = m.M
aC:
	A = *(*int32)(unsafe.Add(a, uint32(b+196)))
	if A == 0 {
		goto k
	}
	cF = 0
	cG = *(*int32)(unsafe.Add(a, _consts[121]))
	if cF < cG {
		goto aD
	}
	Fn8601(m, A)
	a = m.M
aE:
	goto a
e:
	goto ap
ao:
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto e
	}
	Fn2144(m, u)
	a = m.M
	goto e
f:
	goto ar
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto f
	}
	Fn2144(m, v)
	a = m.M
	goto f
g:
	goto at
as:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	Fn2144(m, w)
	a = m.M
	goto g
au:
	cx = Fn8648(m, 20510176, s)
	a = m.M
	aN = cx
	goto av
aw:
	if K&255 == 2 {
		goto aF
	}
	aW = K
aG:
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(aW)
	cH = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 20
	L = Fn12722(m, 112)
	a = m.M
	if L != 0 {
		goto aH
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto ay
ax:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto h
	}
	Fn2144(m, x)
	a = m.M
	goto h
i:
	goto aA
az:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto i
	}
	Fn2144(m, y)
	a = m.M
	goto i
j:
	goto aC
aB:
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto j
	}
	Fn2144(m, z)
	a = m.M
	goto j
k:
	goto aE
aD:
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto k
	}
	Fn2144(m, A)
	a = m.M
	goto k
aF:
	aW = 0
	goto aG
aI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	goto a
aH:
	*(*int64)(unsafe.Add(a, uint32(L))) = 4294967297
	base.MemoryCopy(m, L+8, b+8, int32(104))
	goto aI
G:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn10163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ah, bs, b, bt, ai, n, bu, t, aj, bv, ak, bw, al, am, bx, an int32
	var K, by, bz, bA, L, ac, bB, bC, bD, ao, o, ap, bE, u, aq, bF int32
	var ar, bG, as, at, bH, au, N, bI, bJ, bK, O, ad, bL, bM, P, C int32
	var bN, av, p, aw, bO, v, ax, bP, ay, bQ, az, aA, bR, aB, Q, bS int32
	var bT, bU, R, ae, bV, bW, S, D, T, U, E, aC, bX, w, V, F int32
	var bY, W, aD, x, bZ, X, Y, b0, b1, b2, G, b3, b4, y, af, aE int32
	var b5, aF, b6, aG, b7, aH, aI, aJ, b8, z, b9, q, ca, aK, cb, cc int32
	var i, aL, aM, A, aN, cd, ce, r, cf, aO, cg, ch, j, aP, aQ, d int32
	var aR, aS, ci, cj, ck, aT, aU, aV, s, cl, Z, cm, H, aa, cn, co int32
	var cp, I, cq, aW, cr, B, aX, cs, f, aY, ct, g, aZ, cu, h, c int32
	var ab, a0, cv, a1, a2, cw, k, a3, a4, l, a5, a6, cx, cy, e, a7 int32
	var a8, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, a9, cM, cN, cO int64
	var cP, ba, cQ, cR, cS, cT, cU, cV, cW, cX, bb, bc, bd, be, bf, cY int64
	var cZ, c0, c1, bg, c2, c3, c4, c5, bh, c6, c7, c8, c9, bi, da, db int64
	var dc, dd, bj, ag, bk, bl, de, df, dg, dh, di, dj, dk, dl, bm, bn int64
	var bo, bp, bq int64
	var br, dm, J, dn float64
	_, _, _, _, _ = bw, bG, bQ, ci, cz
	ah = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = 48
	n = b + ai
	bu = m.G0
	t = bu - ai
	m.G0 = t
	aj = *(*int32)(unsafe.Add(a, _consts[135]))
	if aj == ah {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aj
	ac = ah
i:
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	m.G0 = t + 48
	bB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bB == 1 {
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if bt == bD {
		goto v
	}
	ao = 48
	o = b + ao
	ap = 0
	bE = m.G0
	u = bE - ao
	m.G0 = u
	aq = *(*int32)(unsafe.Add(a, _consts[135]))
	if aq == ap {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aq
	ad = ap
j:
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	m.G0 = u + 48
	bL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bL == 1 {
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	P = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	C = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < C {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = C + 1
	if C == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = C
	if C != 0 {
		goto d
	}
	Fn2144(m, P)
	a = m.M
d:
	bN = Fn8716(m, l1)
	a = m.M
	if bN != 0 {
		goto y
	}
	av = 48
	p = b + av
	aw = 0
	bO = m.G0
	v = bO - av
	m.G0 = v
	ax = *(*int32)(unsafe.Add(a, _consts[135]))
	if ax == aw {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ax
	ae = aw
k:
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	m.G0 = v + 48
	bV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bV == 1 {
		goto A
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	D = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= D {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = D + 1
	if D == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = D
	if D != 0 {
		goto e
	}
	Fn2144(m, S)
	a = m.M
e:
	if l2 != 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if U&268435456 != 0 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, _consts[136]))
	if 1073741824 <= E {
		w = T
		V = U
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = E + 1
	if E == 1073741823 {
		w = T
		V = U
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = E
	if E != 0 {
		w = T
		V = U
		goto f
	}
	Fn2144(m, 20225472)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aC)+84))
	w = aC
	V = bX
f:
	if V&134217728 != 0 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741824 <= F {
		W = w
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = F + 1
	if F == 1073741823 {
		W = w
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = F
	if F != 0 {
		W = w
		goto g
	}
	Fn2144(m, 20154224)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = bY
g:
	if W == 20150792 {
		goto D
	}
	aD = 48
	x = b + aD
	bZ = m.G0
	X = bZ - aD
	m.G0 = X
	a9 = Fn1671(m, l1)
	a = m.M
	if a9 != -1 {
		goto m
	}
	Y = Fn4125(m)
	a = m.M
	if Y == 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b1 = *(*int32)(unsafe.Add(a, _consts[133]))
	if b1 == 2 {
		goto E
	}
	Fn8564(m, X+47)
	a = m.M
E:
	b2 = *(*int32)(unsafe.Add(a, _consts[134]))
	if b0 != b2 {
		goto F
	}
	Fn8570(m, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bv = *(*int32)(unsafe.Add(a, _consts[135]))
	if bv != 0 {
		goto n
	}
	ak = Fn882(m, 16987679, 1)
	a = m.M
	if ak == 0 {
		goto n
	}
	bw = 0
	al = *(*int32)(unsafe.Add(a, _consts[135]))
	if al != 0 {
		goto G
	}
	am = ak
H:
	*(*int32)(unsafe.Add(a, _consts[135])) = am
n:
	bx = 0
	an = *(*int32)(unsafe.Add(a, _consts[135]))
	if an == bx {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = an
	ac = 0
	goto i
G:
	am = al
	goto H
I:
	K = Fn4125(m)
	a = m.M
	if K == 0 {
		goto J
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bz = *(*int32)(unsafe.Add(a, _consts[133]))
	if bz == 2 {
		goto K
	}
	Fn8564(m, t+47)
	a = m.M
K:
	bA = *(*int32)(unsafe.Add(a, _consts[134]))
	if by == bA {
		goto L
	}
	Fn8565(m, t+8, K)
	a = m.M
M:
	L = t + 8
	cA = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cD
	ac = 1
	goto i
L:
	Fn8570(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8566(m, t+8)
	a = m.M
	goto M
b:
	m.G0 = b + 96
	return
l:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto N
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a7 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7 + 1
O:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	a8 = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	dl = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dl
	cz = 0
	bm = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
P:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dk
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(cy)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
o:
	de = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = di
	goto b
c:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cx == -1 {
		goto P
	}
	goto o
Q:
	c = b + 8
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if ag < 0 {
		goto R
	}
	bk = 4294967295
	if uint64(ag) < uint64(bk) {
		goto S
	}
	bl = bk
T:
	ab = base.I32_wrap_i64(bl)
	if 86399 < uint32(ab) {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 8589934591
	a0 = 60
	cv = base.I32_rem_u_s(ab, a0)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(cv)
	a1 = 3600
	a2 = base.I32_div_u_s(ab, a1)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a2)
	cw = base.I32_div_u_s((ab-a2*a1)&65535, a0)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(cw)
p:
	goto c
V:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	da = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dd
	aZ = 8
	cu = m.G0
	h = cu - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + aZ
	bj = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bj)%64) | base.I64_extend_i32_u(h+aZ)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bj)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c9
	aY = 8
	ct = m.G0
	g = ct - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(g))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + aY
	bi = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bi)%64) | base.I64_extend_i32_u(g+aY)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bi)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c5
	aX = 8
	cs = m.G0
	f = cs - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(f))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + aX
	bh = 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(bh)%64) | base.I64_extend_i32_u(f+aX)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(bh)%64) | base.I64_extend_i32_u(f)
	Fn8594(m, 16780435, f+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aV = 48
	s = b + aV
	cl = m.G0
	Z = cl - aV
	m.G0 = Z
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cm == 20182860 {
		goto W
	}
	H = *(*int32)(unsafe.Add(a, _consts[142]))
	if 1073741823 < H {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = H + 1
	if H == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = H
	if H != 0 {
		goto h
	}
	Fn2144(m, 20182860)
	a = m.M
h:
	br = Fn1341(m, l1)
	a = m.M
	if base.F64_eq(br, float64(-1)) != 0 {
		goto X
	}
Y:
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = br
Z:
	bg = 0
aa:
	*(*int64)(unsafe.Add(a, uint32(s))) = bg
	m.G0 = Z + 48
	cq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cq == 0 {
		goto ab
	}
	Fn9009(m, b+48)
	a = m.M
	goto l
ac:
	cj = 0
	ck = *(*int32)(unsafe.Add(a, _consts[121]))
	if cj < ck {
		goto ad
	}
	Fn8601(m, y)
	a = m.M
	goto a
D:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto V
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aR + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	aS = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	cX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cX
	ci = 0
	bb = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bb
	bc = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	goto o
C:
	A = b + 8
	aN = 16
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ce = m.G0
	r = ce - aN
	m.G0 = r
	Fn10167(m, r, l1+aN, cd, 0, l3)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	if cf != 2 {
		goto af
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[143])))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[144]))))
	j = Fn12722(m, 72)
	a = m.M
	if j == 0 {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aP {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP + 1
ah:
	aQ = -1
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ch
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = cg
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(A))) = 4294967296
ai:
	m.G0 = r + 16
	goto c
B:
	Fn9641(m, b+48, l1)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aJ == -1 {
		goto aj
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b8
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cS
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = aJ
	goto b
y:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG + 1
ak:
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	goto b
v:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aF + 1
al:
	b6 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	goto b
w:
	bF = *(*int32)(unsafe.Add(a, _consts[135]))
	if bF != 0 {
		goto q
	}
	ar = Fn882(m, 16987679, 1)
	a = m.M
	if ar == 0 {
		goto q
	}
	bG = 0
	as = *(*int32)(unsafe.Add(a, _consts[135]))
	if as != 0 {
		goto am
	}
	at = ar
an:
	*(*int32)(unsafe.Add(a, _consts[135])) = at
q:
	bH = 0
	au = *(*int32)(unsafe.Add(a, _consts[135]))
	if au == bH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = au
	ad = 0
	goto j
am:
	at = as
	goto an
ao:
	N = Fn4125(m)
	a = m.M
	if N == 0 {
		goto ap
	}
	bI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bJ = *(*int32)(unsafe.Add(a, _consts[133]))
	if bJ == 2 {
		goto aq
	}
	Fn8564(m, u+47)
	a = m.M
aq:
	bK = *(*int32)(unsafe.Add(a, _consts[134]))
	if bI == bK {
		goto ar
	}
	Fn8565(m, u+8, N)
	a = m.M
as:
	O = u + 8
	cE = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cH
	ad = 1
	goto j
ar:
	Fn8570(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn8566(m, u+8)
	a = m.M
	goto as
z:
	bP = *(*int32)(unsafe.Add(a, _consts[135]))
	if bP != 0 {
		goto r
	}
	ay = Fn882(m, 16987679, 1)
	a = m.M
	if ay == 0 {
		goto r
	}
	bQ = 0
	az = *(*int32)(unsafe.Add(a, _consts[135]))
	if az != 0 {
		goto at
	}
	aA = ay
au:
	*(*int32)(unsafe.Add(a, _consts[135])) = aA
r:
	bR = 0
	aB = *(*int32)(unsafe.Add(a, _consts[135]))
	if aB == bR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aB
	ae = 0
	goto k
at:
	aA = az
	goto au
av:
	Q = Fn4125(m)
	a = m.M
	if Q == 0 {
		goto aw
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bT = *(*int32)(unsafe.Add(a, _consts[133]))
	if bT == 2 {
		goto ax
	}
	Fn8564(m, v+47)
	a = m.M
ax:
	bU = *(*int32)(unsafe.Add(a, _consts[134]))
	if bS == bU {
		goto ay
	}
	Fn8565(m, v+8, Q)
	a = m.M
az:
	R = v + 8
	cI = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cL
	ae = 1
	goto k
ay:
	Fn8570(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn8566(m, v+8)
	a = m.M
	goto az
aA:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b3 == 0 {
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b4 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if aE == 0 {
		goto aB
	}
	m.T0[aE].(func(*base.Module, int32))(m, af)
	a = m.M
aB:
	b5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if b5 == 0 {
		goto a
	}
	Fn12726(m, af)
	a = m.M
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(x))) = ba
	m.G0 = X + 48
	goto aA
F:
	G = X + 8
	Fn8565(m, G, Y)
	a = m.M
	cM = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = cP
	ba = 1
	goto s
m:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = a9
	ba = 0
	goto s
aj:
	z = b + 8
	b9 = m.G0
	q = b9 - 16
	m.G0 = q
	Fn10167(m, q, aI, aH, 0, l3)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(q)))
	if ca != 2 {
		goto aC
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(aK<<2)+uint32(_consts[143])))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[144]))))
	i = Fn12722(m, 72)
	a = m.M
	if i == 0 {
		goto aD
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aL {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aL + 1
aE:
	aM = -1
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aM
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = cc
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = cb
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(z))) = 4294967296
aF:
	m.G0 = q + 16
	goto c
aD:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	cT = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(z))) = -1
	goto aF
ag:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cV = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	goto ai
ad:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto a
	}
	Fn2144(m, y)
	a = m.M
	goto a
X:
	aa = Fn4125(m)
	a = m.M
	if aa == 0 {
		goto Y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	co = *(*int32)(unsafe.Add(a, _consts[133]))
	if co == 2 {
		goto aG
	}
	Fn8564(m, Z+47)
	a = m.M
aG:
	cp = *(*int32)(unsafe.Add(a, _consts[134]))
	if cn != cp {
		goto aH
	}
	Fn8570(m, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dm = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(s)+8)) = dm
	goto Z
aH:
	I = Z + 8
	Fn8565(m, I, aa)
	a = m.M
	cY = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = c1
	bg = 1
	goto aa
ab:
	aW = b + 8
	J = *(*float64)(unsafe.Add(a, uint32(b)+56))
	cr = m.G0
	B = cr - 48
	m.G0 = B
	if base.F64_ne(J, J) != 0 {
		goto aI
	}
	dn = Fn12595(m, base.F64_mul(base.F64_abs(base.F64_sub(J, base.F64_trunc(J))), float64(1e+06)))
	a = m.M
	Fn10166(m, aW, l1, base.I64_trunc_sat_f64_s(base.F64_floor(J)), base.I32_trunc_sat_f64_u(dn))
	a = m.M
aJ:
	m.G0 = B + 48
	Fn9009(m, b+48)
	a = m.M
	goto c
aI:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 19579394
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = 24
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = -2147483577
	Fn9643(m, aW, B+8, l1)
	a = m.M
	goto aJ
aK:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	l = Fn12722(m, 72)
	a = m.M
	if l == 0 {
		goto aK
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a5 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a5 + 1
aM:
	a6 = -1
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = a6
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = 43
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19610477
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967296
	goto p
R:
	k = Fn12722(m, 72)
	a = m.M
	if k == 0 {
		goto aL
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < a3 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = a3 + 1
aN:
	a4 = -1
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = a4
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = 34
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19579360
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967296
	goto p
S:
	bl = ag
	goto T
N:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c4, t, c5, aM, b, aN, aO, c6, aP, c7, u, aQ, ab, aR, aS, aT int32
	var aU, ac, S, c8, v, c9, y, h, aV, aW, da, aX, ad, aY, N, db int32
	var dc, dd, de, df, dg, dh, c, di, aZ, T, dj, a0, ae, a1, a2, a3 int32
	var dk, dl, U, dm, dn, do, dp, dq, dr, ds, i, dt, a4, du, dv, V int32
	var a5, dw, dx, dy, dz, dA, dB, dC, dD, af, dE, z, j, a6, a7, ag int32
	var a8, ah, dF, A, k, a9, ba, dG, ai, dH, B, l, bb, bc, aj, bd int32
	var ak, be, dI, C, n, bf, bg, al, bh, am, dJ, D, o, bi, bj, dK int32
	var dL, bk, dM, dN, an, dO, w, dP, ao, bl, bm, dQ, dR, dS, L, dT int32
	var W, ap, aq, x, bn, bo, ar, bp, dU, bq, dV, d, dW, dX, dY, br int32
	var as, O, bs, bt, at, P, bu, bv, dZ, d0, d1, d2, d3, d4, au, d5 int32
	var d6, d7, d8, d9, g, ea, bw, bx, eb, by, av, ec, aw, ax, ed, ee int32
	var ef, eg, eh, ei, ej, ek, ay, el, E, p, bz, bA, az, bB, em, en int32
	var aA, X, eo, ep, F, bC, bD, aB, Y, eq, er, G, bE, bF, aC, es int32
	var H, et, eu, q, bG, bH, ev, aD, bI, ew, I, r, bJ, bK, ex, Z int32
	var ey, e, ez, eA, aE, bL, eB, aF, bM, bN, eC, f, aG, bO, eD, aH int32
	var bP, Q, aI, bQ, eE, eF, eG, bR, bS, aJ, bT, bU, bV, aa, eH, R int32
	var eI, bW, bX, eJ, bY, eK, eL, eM, eN, eO, eP, eQ, aK, bZ, eR, J int32
	var s, b0, b1, eS, b2, b3, eT, K, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, b4, e5, e6, e7, e8, e9, fa, b5, b6, fb int32
	var fc, fd, fe, ff, b7, b8, b9, ca, cb, fg, fh, fi, fj, fk, aL, cc int64
	var cd, ce, cf, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, cg, ch, ci int64
	var cj, ck, fv, cl, cm, cn, co, cp, fw, cq, cr, cs, ct, cu, fx, cv int64
	var cw, cx, cy, cz, fy, cA, cB, cC, cD, cE, fz, fA, fB, cF, cG, cH int64
	var cI, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, cJ, cK, cL, cM, cN int64
	var fM, fN, fO, cO, cP, cQ, cR, cS, fP, cT, cU, cV, cW, cX, fQ, fR int64
	var fS, fT, cY, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int64
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, cZ, c0, c1, c2, c3, gg, gh int64
	var gi, gj, gk int64
	_, _, _, _, _, _ = da, dG, dK, ev, ex, eS
	c4 = m.G0
	t = c4 - 32
	m.G0 = t
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	if c5 != 0 {
		goto z
	}
	aM = 20
A:
	b = l1
g:
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 2 < aN {
		goto B
	}
	aO = 44
C:
	switch aO {
	default:
	case 1:
		goto D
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
		goto J
	case 8:
		goto K
	case 9:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	case 12:
		goto O
	case 13:
		goto P
	case 14:
		goto Q
	case 15:
		goto R
	case 16:
		goto S
	case 17:
		goto T
	case 18:
		goto U
	case 19:
		goto V
	case 20:
		goto W
	case 21:
		goto X
	case 22:
		goto Y
	case 23:
		goto Z
	case 24:
		goto aa
	case 25:
		goto ab
	case 26:
		goto ac
	case 27:
		goto ad
	case 28:
		goto ae
	case 29:
		goto af
	case 30:
		goto ag
	case 31:
		goto ah
	case 32:
		goto ai
	case 33:
		goto aj
	case 34:
		goto ak
	case 35:
		goto al
	case 36:
		goto am
	case 37:
		goto an
	case 38:
		goto ao
	case 39:
		goto ap
	case 40:
		goto aq
	case 41:
		goto ar
	case 42:
		goto as
	case 43:
		goto at
	case 44:
		goto au
	case 45:
		goto av
	case 46:
		goto aw
	case 47:
		goto ax
	case 48:
		goto ay
	case 49:
		goto az
	case 50:
		goto aA
	case 51:
		goto aB
	case 52:
		goto aC
	case 53:
		goto aD
	case 54:
		goto aE
	case 55:
		goto aF
	case 56:
		goto aG
	case 57:
		goto aH
	case 58:
		goto aI
	case 59:
		goto aJ
	case 60:
		goto aK
	case 61:
		goto aL
	case 62:
		goto aM
	case 63:
		goto aN
	case 64:
		goto aO
	}
	Fn10895(m, l0, b+4, l2, l3)
	a = m.M
a:
	m.G0 = t + 32
	return
z:
	aM = 16
	goto A
h:
	fb = *(*int32)(unsafe.Add(a, uint32(b6)))
	b = fb + 8
	goto g
i:
	b5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b5 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b5 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	goto a
aQ:
	fa = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(fa)
	goto i
aO:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b6 = e9 + 60
	goto h
aN:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	e7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10894(m, l0, e6, e7, e8, l3)
	a = m.M
	goto a
aM:
	e5 = *(*int32)(unsafe.Add(a, uint32(b+aM)))
	b = e5 + 8
	goto g
aL:
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(e4)
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l2
	b4 = b + 4
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = t + 31
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = t + 8
	Fn10893(m, l0, b4, t+12)
	a = m.M
	goto a
aK:
	Fn10892(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aJ:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10891(m, l0, e3, l2, l3)
	a = m.M
	goto a
aI:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10890(m, l0, e0, e1, e2, l3)
	a = m.M
	goto a
aH:
	eX = *(*int32)(unsafe.Add(a, uint32(b+16)))
	eY = *(*int32)(unsafe.Add(a, uint32(l2)))
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10889(m, l0, eX, eY, eZ, l3)
	a = m.M
	goto a
aG:
	b2 = 8
	b3 = b + b2
	eT = m.G0
	K = eT - 48
	m.G0 = K
	eU = *(*int32)(unsafe.Add(a, uint32(b3)+40))
	Fn10252(m, l0, eU+b2, l2, l3)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eV == -1 {
		goto aR
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10460(m, K+8, b3, eW)
	a = m.M
	Fn9637(m, l0)
	a = m.M
	gg = *(*int64)(unsafe.Add(a, uint32(K)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(K)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gk
aR:
	m.G0 = K + 48
	goto a
aF:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bZ = 0
	eR = m.G0
	J = eR - 48
	m.G0 = J
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(bZ)
	s = Fn12722(m, 72)
	a = m.M
	if s == bZ {
		goto aS
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b0 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aK
	b1 = -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	gf = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = gf
	eS = 0
	cZ = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = cZ
	c0 = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = c1
	c2 = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = c2
	c3 = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = c3
	*(*int64)(unsafe.Add(a, uint32(J)+40)) = c3
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = c2
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = c1
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = c0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = b1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = J + 48
	goto a
aE:
	aa = b + 4
	eH = m.G0
	R = eH - 48
	m.G0 = R
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+20)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bW == 2 {
		goto aU
	}
	bX = bW
aV:
	if bX&1 != 0 {
		goto aW
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if eJ == 255 {
		goto e
	}
	bY = 8
	eK = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	Fn10252(m, R+bY, eK+bY, l2, l3)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if eL != -1 {
		goto aX
	}
	eM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
j:
	m.G0 = R + 48
	goto a
aD:
	bN = b + 4
	eC = m.G0
	f = eC - 48
	m.G0 = f
	aG = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if aG == 0 {
		goto aY
	}
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(bO)))
	Fn10252(m, f, eD+8, l2, l3)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if bP == -1 {
		goto aZ
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ga
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0))) = bP
k:
	m.G0 = f + 48
	goto a
aC:
	Z = b + 4
	ey = m.G0
	e = ey - 128
	m.G0 = e
	ez = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	Fn10252(m, l0, ez+8, l2, l3)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eA == -1 {
		goto b
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = fT
	cY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cY
	if base.I32_wrap_i64(cY) != 3 {
		goto a0
	}
	Fn10456(m, e+88, Z, 0, l0, l3)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(e)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if bL == -1 {
		goto a1
	}
	fU = *(*int64)(unsafe.Add(a, uint32(e)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(e)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fX
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0))) = bL
	Fn9637(m, e+8)
	a = m.M
b:
	m.G0 = e + 128
	goto a
aB:
	Fn10883(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aA:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bI = 0
	ew = m.G0
	I = ew - 48
	m.G0 = I
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(bI)
	r = Fn12722(m, 72)
	a = m.M
	if r == bI {
		goto a2
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bJ {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bJ + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aD
	bK = -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	fP = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = fP
	ex = 0
	cT = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = cW
	cX = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = cX
	*(*int64)(unsafe.Add(a, uint32(I)+40)) = cX
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = cW
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = cV
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = I + 48
	goto a
az:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	es = m.G0
	H = es - 48
	m.G0 = H
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((et+-1)&255) {
		goto a4
	}
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(eu)
a4:
	q = Fn12722(m, 72)
	a = m.M
	if q == 0 {
		goto a5
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bG {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bG + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aC
	bH = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	fO = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fO
	ev = 0
	cO = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cO
	cP = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = cS
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = cS
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = cR
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cQ
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cP
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = H + 48
	goto a
ay:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Y = Fn12722(m, 10)
	a = m.M
	if Y == 0 {
		goto a7
	}
	eq = 0
	er = int32(*(*uint16)(unsafe.Add(a, _consts[160])))
	*(*uint16)(unsafe.Add(a, uint32(Y)+8)) = uint16(er)
	fN = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(Y))) = fN
	G = Fn12722(m, 72)
	a = m.M
	if G == eq {
		goto a8
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bE + 1
a9:
	bF = -1
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = bF
	*(*int64)(unsafe.Add(a, uint32(G)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 45097156611
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
ax:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	X = Fn12722(m, 10)
	a = m.M
	if X == 0 {
		goto ba
	}
	eo = 0
	ep = int32(*(*uint16)(unsafe.Add(a, _consts[162])))
	*(*uint16)(unsafe.Add(a, uint32(X)+8)) = uint16(ep)
	fM = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(X))) = fM
	F = Fn12722(m, 72)
	a = m.M
	if F == eo {
		goto bb
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bC {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bC + 1
bc:
	bD = -1
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = bD
	*(*int64)(unsafe.Add(a, uint32(F)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = 45097156611
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
aw:
	em = *(*int32)(unsafe.Add(a, uint32(l2)))
	en = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10878(m, l0, b+4, em, en, l3)
	a = m.M
	goto a
av:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	el = m.G0
	E = el - 48
	m.G0 = E
	p = Fn12722(m, 72)
	a = m.M
	if p == 0 {
		goto bd
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bz {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bz + 1
be:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ay
	bA = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	fL = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fL
	az = 0
	cJ = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = cM
	cN = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = cN
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = cN
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = cM
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = cL
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cK
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = bA
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(az)
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(az)
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	m.G0 = E + 48
	goto a
au:
	ej = *(*int32)(unsafe.Add(a, uint32(l2)))
	ek = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10876(m, l0, b, ej, ek, l3)
	a = m.M
	goto a
at:
	eh = *(*int32)(unsafe.Add(a, uint32(l2)))
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10875(m, l0, b+4, eh, ei, l3)
	a = m.M
	goto a
as:
	ef = *(*int32)(unsafe.Add(a, uint32(l2)))
	eg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10874(m, l0, b+4, ef, eg, l3)
	a = m.M
	goto a
ar:
	ed = *(*int32)(unsafe.Add(a, uint32(l2)))
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10873(m, l0, b+4, ed, ee, l3)
	a = m.M
	goto a
aq:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d9 = m.G0
	g = d9 - 48
	m.G0 = g
	Fn10910(m, g+8, d7, d8, d6)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ea == -1 {
		goto bf
	}
	fG = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fK
bg:
	m.G0 = g + 48
	goto a
ap:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if d5 == 2 {
		goto aQ
	}
	goto i
ao:
	Fn10871(m, l0, b+4, l2, l3)
	a = m.M
	goto a
an:
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10870(m, l0, b+4, d3, d4, l3)
	a = m.M
	goto a
am:
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10869(m, l0, b+4, d1, d2, l3)
	a = m.M
	goto a
al:
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10868(m, l0, b+4, dZ, d0, l3)
	a = m.M
	goto a
ak:
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	P = Fn12722(m, 72)
	a = m.M
	if P == 0 {
		goto bh
	}
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bu {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bu + 1
bi:
	bv = -1
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = bv
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 2147483711
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(P))) = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
aj:
	dV = m.G0
	d = dV - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 19599473
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 19599460
	dW = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 95
	if dW == 2 {
		goto l
	}
	Fn8829(m, d+48, 20539396, d)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if dX != 1 {
		goto l
	}
	cF = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(d))) = cI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = cI
	fC = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fC
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = cH
	fD = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fD
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = cG
	fE = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fE
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = cF
	fF = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fF
	dY = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dY
m:
	m.G0 = d + 96
	goto a
ai:
	an = b + 4
	dO = m.G0
	w = dO - 48
	m.G0 = w
	dP = *(*int32)(unsafe.Add(a, uint32(an)+24))
	Fn10909(m, w+8, dP, l2)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bm == -1 {
		goto bj
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dQ
	fz = *(*int64)(unsafe.Add(a, uint32(w)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(w)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(w)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fB
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(l0))) = bm
n:
	m.G0 = w + 48
	goto a
ah:
	Fn10864(m, l0, b+4, l2, l3)
	a = m.M
	goto a
ag:
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10863(m, l0, b+4, dN, l3)
	a = m.M
	goto a
af:
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10862(m, l0, b+4, dM, l3)
	a = m.M
	goto a
ae:
	bk = b + 4
	Fn10861(m, l0, bk, bk, l2, l3)
	a = m.M
	goto a
ad:
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10860(m, l0, b+4, dL, l3)
	a = m.M
	goto a
ac:
	am = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dJ = m.G0
	D = dJ - 48
	m.G0 = D
	o = Fn12722(m, 72)
	a = m.M
	if o == 0 {
		goto bk
	}
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bi {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bi + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = am
	bj = -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	fy = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = fy
	dK = 0
	cA = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = cA
	cB = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = cC
	cD = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = cD
	cE = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = cE
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = cE
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = cD
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cC
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cB
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = D + 48
	goto a
ab:
	Fn10858(m, l0, b+4, l2, l3)
	a = m.M
	goto a
aa:
	Fn10857(m, l0, b+4, l2, l3)
	a = m.M
	goto a
Z:
	Fn10856(m, l0, b+4, l2, l3)
	a = m.M
	goto a
Y:
	Fn10855(m, l0, b+4, l2, l3)
	a = m.M
	goto a
X:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	be = 0
	dI = m.G0
	C = dI - 48
	m.G0 = C
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(be)
	n = Fn12722(m, 72)
	a = m.M
	if n == be {
		goto bm
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bf {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bf + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ak
	bg = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	fx = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fx
	al = 0
	cv = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = cy
	cz = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = cz
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = cz
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = cy
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cx
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cw
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = bg
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(al)
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(al)
	bh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	m.G0 = C + 48
	goto a
W:
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dH = m.G0
	B = dH - 48
	m.G0 = B
	l = Fn12722(m, 72)
	a = m.M
	if l == 0 {
		goto bo
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bb {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bb + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ai
	bc = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	fw = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = fw
	aj = 0
	cq = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = cr
	cs = *(*int64)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = cs
	ct = *(*int64)(unsafe.Add(a, _consts[183]))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = ct
	cu = *(*int64)(unsafe.Add(a, _consts[184]))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = cu
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = cu
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = ct
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = cs
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = cr
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = bc
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(aj)
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(aj)
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	m.G0 = B + 48
	goto a
V:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dF = m.G0
	A = dF - 48
	m.G0 = A
	k = Fn12722(m, 72)
	a = m.M
	if k == 0 {
		goto bq
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a9 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a9 + 1
br:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ah
	ba = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	fv = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fv
	dG = 0
	cl = *(*int64)(unsafe.Add(a, _consts[185]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cl
	cm = *(*int64)(unsafe.Add(a, _consts[186]))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[187]))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = cn
	co = *(*int64)(unsafe.Add(a, _consts[188]))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = co
	cp = *(*int64)(unsafe.Add(a, _consts[189]))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = cp
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = cp
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = co
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = cn
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cm
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = A + 48
	goto a
U:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dE = m.G0
	z = dE - 48
	m.G0 = z
	j = Fn12722(m, 72)
	a = m.M
	if j == 0 {
		goto bs
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = af
	a7 = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	fu = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fu
	ag = 0
	cg = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ch
	ci = *(*int64)(unsafe.Add(a, _consts[192]))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ci
	cj = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = cj
	ck = *(*int64)(unsafe.Add(a, _consts[194]))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = ck
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = ck
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = cj
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = ci
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ch
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = a7
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(ag)
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(ag)
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = z + 48
	goto a
T:
	Fn10850(m, l0, b+4, l2, l3)
	a = m.M
	goto a
S:
	dC = *(*int32)(unsafe.Add(a, uint32(l2)))
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10849(m, l0, b+8, dC, dD, l3)
	a = m.M
	goto a
R:
	dA = *(*int32)(unsafe.Add(a, uint32(l2)))
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10848(m, l0, b+8, dA, dB, l3)
	a = m.M
	goto a
Q:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	dy = *(*int32)(unsafe.Add(a, uint32(l2)))
	dz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10847(m, l0, dw, dx, dy, dz, l3)
	a = m.M
	goto a
P:
	dq = *(*int32)(unsafe.Add(a, uint32(l2)))
	dr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ds = m.G0
	i = ds - 48
	m.G0 = i
	Fn10905(m, i+8, dq, dr)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dt == -1 {
		goto bu
	}
	fp = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ft
bv:
	m.G0 = i + 48
	goto a
O:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10845(m, l0, dn, do, dp, l3)
	a = m.M
	goto a
N:
	df = *(*int32)(unsafe.Add(a, uint32(l2)))
	dg = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dh = m.G0
	c = dh - 112
	m.G0 = c
	Fn10904(m, c, df, dg)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if di == -1 {
		goto bw
	}
	fg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fk
o:
	m.G0 = c + 112
	goto a
M:
	dd = *(*int32)(unsafe.Add(a, uint32(l2)))
	de = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10843(m, l0, b+4, dd, de, l3)
	a = m.M
	goto a
L:
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c9 = m.G0
	y = c9 - 48
	m.G0 = y
	if c8 != 1 {
		goto bx
	}
	h = Fn12722(m, 72)
	a = m.M
	if h == 0 {
		goto by
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aV + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	aW = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	ff = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ff
	da = 0
	b7 = *(*int64)(unsafe.Add(a, _consts[195]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, _consts[196]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, _consts[197]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, _consts[198]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ca
	cb = *(*int64)(unsafe.Add(a, _consts[199]))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = cb
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = cb
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = ca
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = b9
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = b8
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aW
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
c:
	m.G0 = y + 48
	goto a
K:
	Fn10841(m, l0, b+4, l2, l3)
	a = m.M
	goto a
J:
	Fn10840(m, l0, b+4, l2, l3)
	a = m.M
	goto a
I:
	Fn10839(m, l0, b+4, l2, l3)
	a = m.M
	goto a
H:
	aP = 8
	c7 = m.G0
	u = c7 - 48
	m.G0 = u
	Fn10902(m, u+aP, b+aP, l2, l3)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aS == -1 {
		goto bA
	}
	fc = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fe
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS
bB:
	m.G0 = u + 48
	goto a
G:
	Fn10837(m, l0, b+4, l2, l3)
	a = m.M
	goto a
F:
	b6 = b + 16
	goto h
E:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn10836(m, l0, c6, l2, l3)
	a = m.M
	goto a
D:
	Fn10835(m, l0, b+8, l2, l3)
	a = m.M
	goto a
B:
	aO = aN + -3
	goto C
bC:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	if ab != 0 {
		ac = ab
		goto p
	}
	aT = 20198636
	aU = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < aU {
		ac = aT
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = aU + 1
	ac = aT
p:
	S = Fn2567(m, 3)
	a = m.M
	if S == 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto bB
by:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ad {
		N = ad
		goto bD
	}
	aY = ad + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	N = aY
bD:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if db != 2 {
		goto bE
	}
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(dc)
bE:
	if !(N < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
	if N == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	if N != 0 {
		goto c
	}
	Fn2144(m, v)
	a = m.M
	goto c
bw:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch dj {
	default:
	case 1:
		goto bF
	case 2:
		a0 = aZ
		goto q
	}
r:
	aL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T < 0 {
		goto bG
	}
	a1 = 2
bH:
	switch a1 {
	default:
	case 1:
		goto bI
	case 2:
		goto bJ
	case 3:
		U = ae
		goto d
	}
	a2 = Fn1669(m, aL)
	a = m.M
	if a2 != 0 {
		U = a2
		goto d
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(a0)
	goto r
bF:
	if aZ&255 != 0 {
		goto r
	}
	a0 = 0
	goto q
bK:
	cc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = cf
	fl = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fl
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = ce
	fm = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fm
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = cd
	fn = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fn
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = cc
	fo = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fo
	dm = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dm
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	goto o
bJ:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = T
	Fn8835(m, c+72, c+40)
	a = m.M
	if T == 0 {
		goto bL
	}
	Fn12725(m, ae)
	a = m.M
bL:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if dk != 0 {
		goto bK
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+76))
	U = dl
	goto d
bI:
	a3 = Fn1650(m, aL)
	a = m.M
	if a3 != 0 {
		U = a3
		goto d
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	a1 = T ^ -2147483648
	goto bH
bu:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch dv {
	default:
	case 1:
		goto bM
	case 2:
		goto s
	}
t:
	if du&1 != 0 {
		goto bN
	}
	V = 20150632
bO:
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < a5 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = a5 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	goto bv
s:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(a4)
	goto t
bM:
	if a4&255 != 0 {
		goto t
	}
	goto s
bN:
	V = 20150616
	goto bO
bs:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	Fn8633(m, 1, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	if bl == 0 {
		goto bS
	}
	dR = 0
	dS = *(*int32)(unsafe.Add(a, _consts[121]))
	if dR < dS {
		goto bT
	}
	Fn8971(m, 19580544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	ar = *(*int32)(unsafe.Add(a, uint32(ao)))
	bp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bp {
		bq = ar
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bp + 1
	dU = *(*int32)(unsafe.Add(a, uint32(ao)))
	bq = dU
bU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bq
	goto n
bS:
	L = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if L != 0 {
		goto bV
	}
	ap = 1
u:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = Fn12722(m, 72)
	a = m.M
	if x == 0 {
		goto bQ
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bn {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn + 1
bW:
	bo = -1
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = bo
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = -2147483587
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(x))) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto n
bV:
	dT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	W = Fn12722(m, L)
	a = m.M
	if W == 0 {
		goto bR
	}
	if L == 0 {
		ap = W
		goto u
	}
	base.MemoryCopy(m, W, dT, L)
	ap = W
	goto u
l:
	br = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	if br != 0 {
		Fn10252(m, l0, br+8, l2, l3)
		a = m.M
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = Fn12722(m, 72)
	a = m.M
	if O == 0 {
		goto bX
	}
	bs = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bs {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bs + 1
bY:
	bt = -1
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = bt
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = 2147483710
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto m
bX:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch eb {
	default:
	case 1:
		goto bZ
	case 2:
		by = bw
		goto v
	}
w:
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bx != -2 {
		goto b0
	}
	ax = av
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	goto bg
v:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(by)
	goto w
bZ:
	if bw&255 != 0 {
		goto w
	}
	by = 0
	goto v
b1:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	ec = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aw = Fn740(m, av, ec)
	a = m.M
	if aw == 0 {
		goto b1
	}
	if bx < 1 {
		ax = aw
		goto x
	}
	Fn12725(m, av)
	a = m.M
	ax = aw
	goto x
bd:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn8633(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn8633(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	fY = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = f2
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+30)))
	switch eB {
	default:
		goto b
	case 1:
		goto b2
	case 2:
		goto b3
	}
a1:
	if aE == 0 {
		goto b
	}
	Fn9637(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	goto b
b2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	Fn9637(m, e+48)
	a = m.M
	goto b
b3:
	Fn10456(m, e+88, Z, 0, l0, l3)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(e)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if bM != -1 {
		f3 = *(*int64)(unsafe.Add(a, uint32(e)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f3
		f4 = *(*int64)(unsafe.Add(a, uint32(e)+112))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f4
		f5 = *(*int64)(unsafe.Add(a, uint32(e)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f5
		f6 = *(*int64)(unsafe.Add(a, uint32(e)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f6
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
		*(*int32)(unsafe.Add(a, uint32(l0))) = bM
		Fn9637(m, e+48)
		a = m.M
		goto b
	}
	if aF == 0 {
		goto b
	}
	Fn9637(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aF
	goto b
aY:
	Fn8624(m, 19580992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	if aG == 1 {
		bV = aH
		goto y
	}
	Q = aH
	aI = bO + 4
	bQ = aG<<2 + -4
b4:
	eE = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Q
	Fn10267(m, f, eE+8, f+44, l3)
	a = m.M
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[121]))
	if eF < eG {
		goto b5
	}
	Fn8601(m, Q)
	a = m.M
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if bT == -1 {
		goto b6
	}
	gb = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = bT
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bV
	goto k
b7:
	bV = aJ
	goto y
b5:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bR {
		goto f
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS
	if bS != 0 {
		goto f
	}
	Fn2144(m, Q)
	a = m.M
	goto f
b6:
	bU = bQ + -4
	if bU != 0 {
		Q = aJ
		aI = aI + 4
		bQ = bU
		goto b4
	}
	goto b7
e:
	eQ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	Fn10252(m, l0, eQ+8, l2, l3)
	a = m.M
	goto j
aW:
	eP = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	Fn10252(m, l0, eP+8, l2, l3)
	a = m.M
	goto j
aU:
	bX = eI
	goto aV
aX:
	Fn9637(m, R+8)
	a = m.M
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((eN+-1)&255) {
		goto e
	}
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(eO)
	goto e
aS:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10258(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) {
	a := m.M
	var au, b, av, aw, ax, ay, z, az, aA, aB, aC, aD, k, A, B, aE int32
	var aF, aG, w, C, aH, l, c, p, aI, aJ, D, q, E, f, F, aK int32
	var g, aL, G, aM, aN, e, H, I, aO, J, aP, K, aQ, L, aR, N int32
	var aS, aT, O, aU, P, aV, aW, Q, r, aX, aY, aZ, a0, n, R, S int32
	var a1, a2, a3, a4, s, T, a5, U, d, a6, o, t, V, u, a7, j int32
	var a8, a9, ba, bb, W, X, Y, bc, Z, bd, h, be, aa, bf, x, i int32
	var ab, ac, ad, y, ae, bg, af, v, ag, ah, bh, bi, bj, ai, aj, bk int32
	var bl, ak, al int32
	var am, an, ao, ap, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int64
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, aq, ar, as, at, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb int64
	_, _ = aI, aJ
	au = m.G0
	b = au - 192
	m.G0 = b
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if av != 2 {
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if aw != 1 {
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+36)))
	if ax&1 != 0 {
		goto k
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if ay != 0 {
		goto l
	}
	z = 0
m:
	Fn9153(m, b+80, l1+12, z)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az == 0 {
		goto n
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ap
	bm = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ao
	bn = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = an
	bo = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = am
	bp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bp
	aA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aA
a:
	m.G0 = b + 192
	return
b:
	if F == 0 {
		goto a
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[121]))
	if bk < bl {
		goto o
	}
	Fn8601(m, f)
	a = m.M
	goto a
p:
	Y = 8
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn10267(m, b+Y, bc+Y, b+4, l4)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch Z + 1 {
	case 0:
		goto q
	default:
	case 4:
		ah = Z
		goto g
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if bd == 1 {
		ah = 2
		goto g
	}
	if l2 != 1 {
		goto r
	}
	h = b + 8
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if be != 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x == 0 {
		goto t
	}
	i = aa + 56
	ab = x * 72
u:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if ac == -1 {
		goto v
	}
	ad = i + 8
	y = *(*int32)(unsafe.Add(a, uint32(ad)))
	if y != ac {
		goto w
	}
	Fn10260(m, i)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(ad))) = y + 1
	ae = 4
	bg = *(*int32)(unsafe.Add(a, uint32(i+ae)))
	af = bg + y<<(uint(ae)%32)
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(af))) = 2
x:
	ag = ab + -72
	if ag != 0 {
		i = i + 72
		ab = ag
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
c:
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[121]))
	if bi < bj {
		goto y
	}
	Fn8601(m, j)
	a = m.M
	goto b
z:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
B:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if f == 0 {
		goto A
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if F == 0 {
		j = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 19580516
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 19580512
	aK = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 191
	if aK != 2 {
		goto D
	}
	O = 20539188
E:
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	P = Fn862(m, aU, f)
	a = m.M
	if P != 0 {
		j = P
		goto h
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = aW + 88
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aV
	if r == 0 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aY = *(*int32)(unsafe.Add(a, _consts[133]))
	if aY == 2 {
		goto G
	}
	aZ = 0
	a0 = m.G0
	n = a0 - 16
	m.G0 = n
	R = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = aZ
	S = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 191
	a1 = *(*int32)(unsafe.Add(a, _consts[133]))
	if a1 != 2 {
		goto H
	}
	Fn4273(m, S)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = R
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if a3 == a2 {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = n + 16
G:
	a4 = *(*int32)(unsafe.Add(a, _consts[134]))
	if aX == a4 {
		goto z
	}
	s = b + 152
	T = 0
	a5 = m.G0
	U = 48
	d = a5 - U
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(T)
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a6)
	Fn11411(m, d+36, d+47)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bP
	m.G0 = d + U
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	u = b + 152
	bQ = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bX
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a7
J:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[121]))
	if ba < bb {
		goto K
	}
	Fn8601(m, f)
	a = m.M
	goto a
k:
	aB = *(*int32)(unsafe.Add(a, _consts[201]))
	if aB == 2 {
		goto L
	}
	aC = 0
	aD = m.G0
	k = aD - 16
	m.G0 = k
	A = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = aC
	B = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 191
	aE = *(*int32)(unsafe.Add(a, _consts[201]))
	if aE != 2 {
		goto M
	}
	Fn4273(m, B)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = A
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aG == aF {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = k + 16
L:
	w = *(*int32)(unsafe.Add(a, _consts[202]))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		l = w
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
	aH = *(*int32)(unsafe.Add(a, _consts[202]))
	l = aH
N:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto C
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if p < 1073741824 {
		goto O
	}
	aI = 0
	bq = *(*int64)(unsafe.Add(a, _consts[203]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bq
	br = *(*int64)(unsafe.Add(a, _consts[204]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[207]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bu
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	D = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	bA = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	if l2 != 1 {
		goto P
	}
	q = Fn12723(m, 48)
	a = m.M
	if q == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	E = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
l:
	z = l4 + 28
	goto m
M:
	Fn8595(m, k+4)
	a = m.M
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
	aJ = 0
	bv = *(*int64)(unsafe.Add(a, _consts[207]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[204]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[203]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bz
	if p == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	if p != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
Q:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = at
	bY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = as
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ar
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aq
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a9
	goto J
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if a8 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	goto b
D:
	g = b + 80
	aL = 20539184
	G = b + 48
	aM = 0
	aN = m.G0
	e = aN - 64
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = aM
	I = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	bG = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bG
	aO = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aO
	J = 20539188
	aP = *(*int32)(unsafe.Add(a, _consts[200]))
	if aP != 2 {
		goto R
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	Fn4273(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[121])) = H
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aQ == K {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = e + 64
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS != 0 {
		goto Q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = aT
	goto E
R:
	Fn8982(m, e+24, aL, e)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if bH == 1 {
		bI = *(*int64)(unsafe.Add(a, uint32(e)+56))
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = bI
		bJ = *(*int64)(unsafe.Add(a, uint32(e)+48))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = bJ
		bK = *(*int64)(unsafe.Add(a, uint32(e)+40))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = bK
		bL = *(*int64)(unsafe.Add(a, uint32(e)+32))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = bL
		*(*int32)(unsafe.Add(a, uint32(g))) = 1
		goto e
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	aR = *(*int32)(unsafe.Add(a, _consts[208]))
	if aR != 0 {
		goto S
	}
	N = L
T:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	goto e
S:
	N = J
	goto T
F:
	o = b + 152
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto U
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn11406(m, n+4)
	a = m.M
	goto i
U:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(V)
	goto I
K:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
q:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	Fn9637(m, b+8)
	a = m.M
	goto c
r:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cb
	goto c
V:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b2 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	goto c
v:
	v = Fn12722(m, 48)
	a = m.M
	if v == 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(i+4))) = v
	goto x
y:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
	goto b
o:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
}
func Fn10278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cO, b, cP, aM, aN, cQ, cR, ad, aO, cS, cT, aP, o, D, aQ, aR int32
	var aS, cU, cV, P, w, aT, aU, aV, ae, i, p, E, cW, aW, af, cX int32
	var aX, cY, e, f, r, aY, cZ, c0, aZ, j, k, l, x, a0, a1, ag int32
	var a2, a3, a4, a5, a6, a7, a8, c1, a9, ba, bb, bc, ah, q, bd, c2 int32
	var c3, Q, F, c4, c5, d, c, c6, c7, be, ai, aj, ak, c8, bf, c9 int32
	var bg, da, bh, db, bi, dc, al, y, bj, bk, bl, bm, bn, bo, R, am int32
	var an, ao, bp, bq, br, ap, S, dd, T, de, df, dg, bs, aq, bt, bu int32
	var bv, bw, ar, dh, bx, by, bz, bA, as, di, bB, dj, bC, dk, U, G int32
	var at, H, bD, I, au, bE, bF, z, bG, bH, V, W, X, Y, bI, bJ int32
	var bK, bL, bM, av, bN, bO, aw, bP, bQ, bR, bS, bT, Z, bU, bV, bW int32
	var bX, bY, ax, aa, dl, ab, dm, dn, do, ay, az, bZ, b0, b1, aA, b2 int32
	var dp, b3, b4, J, b5, b6, b7, K, aB, dq, s, g, b8, b9, aC, u int32
	var ca, cb, dr, ds, dt, du, dv, dw, aD, dx, v, ac, aE, cc, cd, L int32
	var aF, dy, t, h, ce, cf, dz, dA, cg, aG, A, dB, ch, ci, cj, dC int32
	var aH, ck, B, N, dD, dE, dF, cl, dG, dH, dI, O, cm, dJ, cn, dK int32
	var co, dL, cp, dM, cq, dN, cr, dO, cs, dP, ct, dQ, cu, aI, n, dR int32
	var cv, aJ, dS, dT, aK, cw, cx, dU, aL, dV, cy, dW, cz, C, cA, cB int32
	var cC, cD int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, cE, cF, cG, cH, cI, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, ee, cJ, cK, cL, cM, cN int64
	cO = m.G0
	b = cO - 112
	m.G0 = b
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if aM == 2 {
		goto C
	}
	aN = aM
D:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	Fn10343(m, b+72, l2, aN&3, cQ)
	a = m.M
	dX = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dX
	cR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO == -1 {
		goto E
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+97))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+89))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = d0
	cS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cS
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
a:
	m.G0 = b + 112
	return
C:
	aN = cP
	goto D
E:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch cT {
	default:
	case 1:
		goto F
	case 2:
		aP = ad
		goto r
	}
s:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D != -2 {
		goto G
	}
	Fn9641(m, b+72, o)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aS == -1 {
		P = aQ
		w = aR
		goto t
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d4
	cU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS
H:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto a
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto a
	}
u:
	Fn2144(m, o)
	a = m.M
	goto a
r:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(aP)
	goto s
F:
	if ad&255 != 0 {
		goto s
	}
	aP = 0
	goto r
t:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	if aT == 0 {
		d = P
		c = w
		goto I
	}
	aU = b + 8
	aV = 0
	ae = w + P
	if P != 0 {
		goto J
	}
	j = w
	k = aV
	l = 0
c:
	if j == ae {
		Q = k
		F = l
		goto k
	}
	x = ae
K:
	a0 = -1
	a1 = x + a0
	ag = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	if a0 < ag {
		ah = a1
		q = ag
		goto L
	}
	a2 = x + -2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a4 = base.I32_extend8_s(a3)
	if a4 < -64 {
		goto M
	}
	bb = a2
	bc = a3 & 31
N:
	ah = bb
	q = bc<<6 | ag&63
L:
	if uint32(q+-9) < 5 {
		goto g
	}
	if q == 32 {
		goto g
	}
	if uint32(q) < 133 {
		goto d
	}
	bd = int32(uint32(q) >> 8)
	switch bd + -22 {
	case 0:
		goto O
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto d
	case 10:
		goto P
	case 26:
		goto Q
	default:
	}
	if bd != 0 {
		goto d
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(q&255)+uint32(_consts[209]))))
	if c3&1 == 0 {
		goto d
	}
g:
	if j != ah {
		x = ah
		goto K
	}
	Q = k
	F = l
k:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = Q - F
	*(*int32)(unsafe.Add(a, uint32(aU))) = w + F
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = c4
	c = c5
I:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	if c6 == 0 {
		goto e
	}
	if uint32(d) < 4 {
		goto R
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c7&-2139062144 != 0 {
		goto f
	}
	be = (c + 3) & -4
	if be == c {
		goto S
	}
	ai = be - c
T:
	aj = d + -4
	if uint32(aj) <= uint32(ai) {
		goto U
	}
	ak = ai
V:
	c8 = *(*int32)(unsafe.Add(a, uint32(c+ak)))
	if c8&-2139062144 != 0 {
		goto f
	}
	bf = ak + 4
	if uint32(bf) < uint32(aj) {
		ak = bf
		goto V
	}
U:
	c9 = *(*int32)(unsafe.Add(a, uint32(c+aj)))
	if c9&-2139062144 == 0 {
		goto e
	}
f:
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = Fn12723(m, 72)
	a = m.M
	if y == 0 {
		goto W
	}
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bj + 1
X:
	bk = -1
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = bk
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 2147483682
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
j:
	if D == -2 {
		goto H
	}
	if D < 1 {
		goto a
	}
	Fn12726(m, o)
	a = m.M
	goto a
G:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = cV
	w = o
	goto t
J:
	i = w
	p = aV
Y:
	E = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if E <= -1 {
		goto Z
	}
	e = i + 1
	f = E & 255
l:
	r = e - i + p
	if uint32(f+-9) < 5 {
		goto h
	}
	if f == 32 {
		goto h
	}
	if uint32(f) < 133 {
		j = e
		k = r
		l = p
		goto c
	}
	aY = int32(uint32(f) >> 8)
	switch aY + -22 {
	case 0:
		goto aa
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		j = e
		k = r
		l = p
		goto c
	case 10:
		goto ab
	case 26:
		goto ac
	default:
	}
	if aY != 0 {
		j = e
		k = r
		l = p
		goto c
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f&255)+uint32(_consts[209]))))
	if cZ&1 == 0 {
		j = e
		k = r
		l = p
		goto c
	}
h:
	if e != ae {
		i = e
		p = r
		goto Y
	}
	aZ = 0
	Q = aZ
	F = aZ
	goto k
Z:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	aW = cW & 63
	af = E & 31
	if !(4294967263 < uint32(E)) {
		e = i + 2
		f = af<<6 | aW
		goto l
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	aX = aW<<6 | cX&63
	if !(4294967280 <= uint32(E)) {
		e = i + 3
		f = aX | af<<12
		goto l
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	e = i + 4
	f = aX<<6 | cY&63 | af<<18&1835008
	goto l
ab:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f&255)+uint32(_consts[209]))))
	if c0&2 == 0 {
		j = e
		k = r
		l = p
		goto c
	}
	goto h
ac:
	if f != 12288 {
		j = e
		k = r
		l = p
		goto c
	}
	goto h
aa:
	if f != 5760 {
		j = e
		k = r
		l = p
		goto c
	}
	goto h
ad:
	Q = k - j + x
	F = l
	goto k
M:
	a5 = x + -3
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a7 = base.I32_extend8_s(a6)
	if a7 < -64 {
		goto ae
	}
	a9 = a5
	ba = a6 & 15
af:
	bb = a9
	bc = ba<<6 | a4&63
	goto N
ae:
	a8 = x + -4
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = a8
	ba = c1&7<<6 | a7&63
	goto af
d:
	goto ad
P:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(q&255)+uint32(_consts[209]))))
	if c2&2 != 0 {
		goto g
	}
	goto d
Q:
	if q == 12288 {
		goto g
	}
	goto d
O:
	if q == 5760 {
		goto g
	}
	goto d
e:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bl|bm == 0 {
		goto m
	}
	if uint32(d) < 16 {
		goto ag
	}
	bn = 0
	bo = 3
	R = (c + bo) & -4
	am = c - R
	an = d + am
	ao = an & bo
	if c == R {
		bA = bn
		goto ah
	}
	bp = 0
	if 4294967292 < uint32(am) {
		bt = bp
		bu = bp
		goto ai
	}
	bq = 0
	br = bq
	ap = bq
aj:
	S = c + ap
	dd = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	T = -65
	de = int32(*(*int8)(unsafe.Add(a, uint32(S+1))))
	df = int32(*(*int8)(unsafe.Add(a, uint32(S+2))))
	dg = int32(*(*int8)(unsafe.Add(a, uint32(S+3))))
	bs = br + base.B2i32(T < dd) + base.B2i32(T < de) + base.B2i32(T < df) + base.B2i32(T < dg)
	aq = ap + 4
	if aq != 0 {
		br = bs
		ap = aq
		goto aj
	}
	bt = bs
	bu = aq
ai:
	bv = bt
	bw = am
	ar = c + bu
ak:
	dh = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	bx = bv + base.B2i32(-65 < dh)
	by = 1
	bz = bw + by
	if bz != 0 {
		bv = bx
		bw = bz
		ar = ar + by
		goto ak
	}
	bA = bx
ah:
	if ao == 0 {
		U = bn
		goto n
	}
	as = R + an&2147483644
	di = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bB = base.B2i32(-65 < di)
	if ao == 1 {
		U = bB
		goto n
	}
	dj = int32(*(*int8)(unsafe.Add(a, uint32(as)+1)))
	bC = bB + base.B2i32(-65 < dj)
	if ao == 2 {
		U = bC
		goto n
	}
	dk = int32(*(*int8)(unsafe.Add(a, uint32(as)+2)))
	U = bC + base.B2i32(-65 < dk)
n:
	G = R
	at = U + bA
	H = int32(uint32(an) >> 2)
al:
	if H == 0 {
		bU = at
		goto am
	}
	bD = 192
	if uint32(H) < uint32(bD) {
		goto an
	}
	I = bD
ao:
	au = I & 3
	bE = I << 2
	bF = bE & 1008
	if bF != 0 {
		goto ap
	}
	av = 0
aq:
	bN = 16711935
	bO = int32(uint32((int32(uint32(av)>>8)&bN+av&bN)*65537)>>16) + at
	if au == 0 {
		G = G + bE
		at = bO
		H = H - I
		goto al
	}
	aw = G + I&252<<2
	bP = *(*int32)(unsafe.Add(a, uint32(aw)))
	bQ = (int32(uint32(bP^-1)>>7) | int32(uint32(bP)>>6)) & 16843009
	if au == 1 {
		Z = bQ
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bS = (int32(uint32(bR^-1)>>7)|int32(uint32(bR)>>6))&16843009 + bQ
	if au == 2 {
		Z = bS
		goto v
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	Z = (int32(uint32(bT^-1)>>7)|int32(uint32(bT)>>6))&16843009 + bS
v:
	bU = int32(uint32((int32(uint32(Z)>>8)&459007+Z&16711935)*65537)>>16) + bO
am:
	J = bU
o:
	if bm == 0 {
		goto ar
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(J) < uint32(b5) {
		goto as
	}
ar:
	if bl == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(J) <= uint32(b6) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 2147483680
	b7 = 72
	K = b + b7
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	dq = m.G0
	s = dq - 48
	m.G0 = s
	g = Fn12722(m, b7)
	a = m.M
	if g == 0 {
		goto at
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b8 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b8 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aB
	b9 = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	d5 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = d5
	cE = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(K)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = cI
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = cI
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = cH
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = cG
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = cF
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = s + 48
	goto j
R:
	if d == 0 {
		goto e
	}
	bg = d + -1
	da = int32(*(*int8)(unsafe.Add(a, uint32(c+bg))))
	if da < 0 {
		goto f
	}
	if bg == 0 {
		goto e
	}
	bh = d + -2
	db = int32(*(*int8)(unsafe.Add(a, uint32(c+bh))))
	if db < 0 {
		goto f
	}
	if bh == 0 {
		goto e
	}
	bi = d + -3
	dc = int32(*(*int8)(unsafe.Add(a, uint32(c+bi))))
	if dc < 0 {
		goto f
	}
	if bi == 0 {
		goto e
	}
	goto f
S:
	ai = 4
	goto T
W:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dr == -1 {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10379(m, b+16, ds, dt, c, d)
	a = m.M
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if du == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ed
	dv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dv
	goto j
ag:
	if d != 0 {
		goto aw
	}
	J = 0
	goto o
an:
	I = H
	goto ao
ap:
	z = G
	bG = 0
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(z+12)))
	V = -1
	W = 7
	X = 6
	Y = 16843009
	bI = *(*int32)(unsafe.Add(a, uint32(z+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(z)))
	bL = (int32(uint32(bH^V)>>(uint(W)%32))|int32(uint32(bH)>>(uint(X)%32)))&Y + ((int32(uint32(bI^V)>>(uint(W)%32))|int32(uint32(bI)>>(uint(X)%32)))&Y + ((int32(uint32(bJ^V)>>(uint(W)%32))|int32(uint32(bJ)>>(uint(X)%32)))&Y + ((int32(uint32(bK^V)>>(uint(W)%32))|int32(uint32(bK)>>(uint(X)%32)))&Y + bG)))
	bM = z + 16
	if bM != G+bF {
		z = bM
		bG = bL
		goto ax
	}
	av = bL
	goto aq
aw:
	bV = d & 3
	bW = 0
	if uint32(d) < 4 {
		bZ = bW
		b0 = bW
		goto ay
	}
	bX = 0
	bY = bX
	ax = bX
az:
	aa = c + ax
	dl = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	ab = -65
	dm = int32(*(*int8)(unsafe.Add(a, uint32(aa+1))))
	dn = int32(*(*int8)(unsafe.Add(a, uint32(aa+2))))
	do = int32(*(*int8)(unsafe.Add(a, uint32(aa+3))))
	ay = bY + base.B2i32(ab < dl) + base.B2i32(ab < dm) + base.B2i32(ab < dn) + base.B2i32(ab < do)
	az = ax + 4
	if d&12 != az {
		bY = ay
		ax = az
		goto az
	}
	if bV == 0 {
		J = ay
		goto o
	}
	bZ = ay
	b0 = az
ay:
	b1 = bZ
	aA = c + b0
	b2 = bV
aA:
	dp = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	b3 = b1 + base.B2i32(-65 < dp)
	b4 = b2 + -1
	if b4 != 0 {
		b1 = b3
		aA = aA + 1
		b2 = b4
		goto aA
	}
	J = b3
	goto o
as:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = Fn12723(m, 72)
	a = m.M
	if u == 0 {
		goto aB
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ca {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ca + 1
aC:
	cb = -1
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = cb
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = b5
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 2147483679
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto j
at:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	if dz != 0 {
		goto aD
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	if dA != 0 {
		goto aE
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aT != 0 {
		goto aF
	}
	aG = b + 56
	A = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dB != -2 {
		goto aG
	}
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= ch {
		aH = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ch + 1
	ck = A
aH:
	C = ck
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	if D == -2 {
		goto aI
	}
	if 4294967293 < uint32(D+-1) {
		goto a
	}
	Fn12726(m, o)
	a = m.M
	goto a
av:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if dw != 0 {
		goto w
	}
	aD = b + 72 | 4
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if v != 0 {
		goto aJ
	}
	aE = 1
x:
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aD))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -2147483615
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cc
	cd = 72
	L = b + cd
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	dy = m.G0
	t = dy - 48
	m.G0 = t
	h = Fn12722(m, cd)
	a = m.M
	if h == cc {
		goto aK
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ce {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ce + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aF
	cf = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	ee = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ee
	cJ = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(L)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = cN
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = cN
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = cM
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cL
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cK
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = cf
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = t + 48
	goto j
aM:
	Fn8633(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	ac = Fn12722(m, v)
	a = m.M
	if ac == 0 {
		goto aM
	}
	if v == 0 {
		aE = ac
		goto x
	}
	base.MemoryCopy(m, ac, dx, v)
	aE = ac
	goto x
aK:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if cg&255 == 0 {
		goto aN
	}
	cy = Fn3049(m, c, d)
	a = m.M
	if cy != 0 {
		cz = cy
		goto y
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn10380(m, b+72, c, d)
	a = m.M
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dT&255 == 0 {
		goto aO
	}
	cx = Fn3049(m, aK, cw)
	a = m.M
	if cx != 0 {
		aL = cx
		goto z
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn9402(m, b+72, c, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if dD == 0 {
		goto aP
	}
	if -1 < B {
		goto aQ
	}
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, dF, 16907809)
	a = m.M
	O = dE
q:
	if O != 0 {
		aJ = O
		goto A
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ck = aH
	goto aH
aG:
	ci = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if cg&255 == 0 {
		goto aR
	}
	cj = Fn3049(m, A, ci)
	a = m.M
	if cj != 0 {
		aH = cj
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	dC = Fn10346(m, A, ci)
	a = m.M
	aH = dC
	goto p
A:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dS == 0 {
		C = aJ
		goto i
	}
	Fn12726(m, N)
	a = m.M
	C = aJ
	goto i
aP:
	if uint32(B+-2) < 62 {
		goto aS
	}
	cm = Fn3049(m, N, B)
	a = m.M
	if cm != 0 {
		cv = cm
		goto B
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	if N != 0 {
		cl = 0
		dG = Fn3050(m, N, B, 1, cl, cl)
		a = m.M
		O = dG
		goto q
	}
	if B == 0 {
		O = 20275416
		goto q
	}
	dH = 0
	dI = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, dI, 16907861)
	a = m.M
	O = dH
	goto q
aT:
	aJ = cv
	goto A
aU:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	goto aT
aS:
	dJ = 0
	cn = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, _consts[210])) = dJ
	if cn != 0 {
		n = cn
		goto b
	}
	dK = 0
	co = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, _consts[211])) = dK
	if co != 0 {
		n = co
		goto b
	}
	dL = 0
	cp = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, _consts[212])) = dL
	if cp != 0 {
		n = cp
		goto b
	}
	dM = 0
	cq = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, _consts[213])) = dM
	if cq != 0 {
		n = cq
		goto b
	}
	dN = 0
	cr = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, _consts[214])) = dN
	if cr != 0 {
		n = cr
		goto b
	}
	dO = 0
	cs = *(*int32)(unsafe.Add(a, _consts[215]))
	*(*int32)(unsafe.Add(a, _consts[215])) = dO
	if cs != 0 {
		n = cs
		goto b
	}
	dP = 0
	ct = *(*int32)(unsafe.Add(a, _consts[216]))
	*(*int32)(unsafe.Add(a, _consts[216])) = dP
	if ct != 0 {
		n = ct
		goto b
	}
	dQ = 0
	cu = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = dQ
	if cu != 0 {
		n = cu
		goto b
	}
	aI = Fn12722(m, 40)
	a = m.M
	if aI == 0 {
		goto aU
	}
	Fn11346(m, aI)
	a = m.M
	n = aI
b:
	dR = Fn11347(m, n, N, B, 0)
	a = m.M
	Fn11297(m, n)
	a = m.M
	cv = dR
	goto B
aV:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dV == 0 {
		C = aL
		goto i
	}
	Fn12726(m, aK)
	a = m.M
	C = aL
	goto i
z:
	goto aV
aO:
	dU = Fn10346(m, aK, cw)
	a = m.M
	aL = dU
	goto z
aW:
	C = cz
	goto i
y:
	goto aW
aN:
	dW = Fn10346(m, c, d)
	a = m.M
	cz = dW
	goto y
aI:
	cA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cA {
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cB
	if cB != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn10354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ao, b, c, ap, aq, o, ar, as, k, at, au, av, d, v, w, aw int32
	var x, ax, y, ay, z, az, A, aA, aB, B, q, p, aC, h, C, aD int32
	var aE, D, aF, aG, E, F, r, G, i, H, j, aH, aI, I, J, s int32
	var aJ, K, L, N, aK, aL, f, O, P, aM, Q, R, S, T, U, l int32
	var aN, e, V, t, aO, W, aP, n, u, X, aQ, aR, aS, Y, Z, g int32
	var aa, ab, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, ac, a4, ad, ae, af, ag int64
	var ah, ai, a5, a6, aj, ak, al, am, an int64
	_, _ = aM, aT
	ao = m.G0
	b = ao - 112
	m.G0 = b
	if l3 != 0 {
		goto i
	}
	if l2 != 0 {
		goto j
	}
	Fn10331(m, l0, l1)
	a = m.M
a:
	m.G0 = b + 112
	return
b:
	C = c + 4
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	aE = Fn10779(m, aD)
	a = m.M
	if aE == 0 {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= D {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	goto a
m:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	aC = m.G0
	h = aC - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	ac = 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ac)%64) | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ac)%64) | base.I64_extend_i32_u(h)
	Fn8594(m, 16780435, h+16, 19608896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(B)))
	p = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	if p == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if p != 0 {
		goto b
	}
	Fn2144(m, q)
	a = m.M
	goto b
o:
	k = b + 56
	at = 20539700
	au = 0
	av = m.G0
	d = av - 64
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = au
	w = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	aU = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aU
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw
	x = 20539704
	ax = *(*int32)(unsafe.Add(a, _consts[224]))
	if ax != 2 {
		goto p
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	Fn4273(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[121])) = v
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if ay == y {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = d + 64
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA != 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = aB
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
j:
	Fn10332(m, l0, l1)
	a = m.M
	goto a
i:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if aq&32 != 0 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, _consts[218]))
	if 1073741824 <= o {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[218])) = o + 1
	if o == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[218])) = o
	if o != 0 {
		goto f
	}
	Fn2144(m, 20190240)
	a = m.M
f:
	if l2 != 0 {
		goto b
	}
	ar = Fn8824(m, c)
	a = m.M
	if ar != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 19608888
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19759534
	as = *(*int32)(unsafe.Add(a, _consts[224]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 111
	if as != 2 {
		goto o
	}
	B = 20539704
	goto g
p:
	Fn9145(m, d+24, at, d)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if aV == 1 {
		aW = *(*int64)(unsafe.Add(a, uint32(d)+56))
		*(*int64)(unsafe.Add(a, uint32(k)+32)) = aW
		aX = *(*int64)(unsafe.Add(a, uint32(d)+48))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = aX
		aY = *(*int64)(unsafe.Add(a, uint32(d)+40))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = aY
		aZ = *(*int64)(unsafe.Add(a, uint32(d)+32))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = aZ
		*(*int32)(unsafe.Add(a, uint32(k))) = 1
		goto e
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	az = *(*int32)(unsafe.Add(a, _consts[225]))
	if az != 0 {
		goto r
	}
	A = z
s:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	goto e
r:
	A = x
	goto s
k:
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if aG&4 != 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, _consts[226]))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[226])) = E + 1
u:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
v:
	r = Fn12723(m, 8)
	a = m.M
	if r == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if X == 0 {
		goto y
	}
	m.T0[X].(func(*base.Module, int32))(m, u)
	a = m.M
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aQ != 0 {
		Fn12726(m, u)
		a = m.M
	}
c:
	g = Fn12723(m, 72)
	a = m.M
	if g == 0 {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
A:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	ab = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = a6
	aT = 0
	aj = *(*int64)(unsafe.Add(a, _consts[219]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[220]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[221]))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = al
	am = *(*int64)(unsafe.Add(a, _consts[222]))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = am
	an = *(*int64)(unsafe.Add(a, _consts[223]))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
z:
	Fn11121(m, 72, 8)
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
C:
	Fn11121(m, 8, 4)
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
t:
	G = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if G != 2 {
		goto D
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
E:
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+87)))
	if aI&32 != 0 {
		goto F
	}
	I = *(*int32)(unsafe.Add(a, _consts[218]))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[218])) = I + 1
G:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
H:
	s = Fn12723(m, 8)
	a = m.M
	if s == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aJ)
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
	goto d
D:
	U = 8
	l = b + U
	aN = m.G0
	e = aN - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	ai = base.I64_extend_i32_u(int32(4630)) << 32
	V = 12
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ai | base.I64_extend_i32_u(e+V)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ai | base.I64_extend_i32_u(e+U)
	Fn8591(m, e+36, 16778685, e+16)
	a = m.M
	t = Fn12722(m, V)
	a = m.M
	if t != 0 {
		goto I
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
J:
	aK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aL = Fn10779(m, aK)
	a = m.M
	if aL != 0 {
		goto K
	}
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	P = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a4
	aM = 0
	ad = *(*int64)(unsafe.Add(a, _consts[219]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[220]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[221]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[222]))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[223]))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 12884901887
	goto a
M:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aP == 0 {
		goto c
	}
	goto d
I:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aO
	a5 = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(t))) = a5
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765564
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(W)
	m.G0 = e + 48
	goto M
x:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[121]))
	if !(aR < aS) {
		Fn8601(m, n)
		a = m.M
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	Fn2144(m, n)
	a = m.M
	goto c
}
func Fn10379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aS, b, aT, aU, aV, U, aW, aX, n, V, W, aY, aZ, a0, a1, X int32
	var a2, a3, a4, Y, a5, a6, a7, i, o, a8, a9, Z, v, ba, bb, bc int32
	var bd, q, aa, ab, be, bf, bg, bh, w, ac, bi, ad, g, bj, bk, ae int32
	var af, bl, r, bm, bn, bo, bp, bq, br, bs, bt, bu, x, bv, bw, t int32
	var ag, ah, bx, by, ai, bz, bA, E, bB, aj, bC, bD, bE, ak, F, al int32
	var y, bF, bG, u, am, d, c, bH, bI, bJ, bK, bL, z, bM, bN, an int32
	var ao, bO, e, G, bP, ap, aq, bQ, H, bR, ar, as, bS, I, bT, at int32
	var au, bU, J, bV, av, aw, bW, K, bX, ax, ay, bY, L, bZ, az, aA int32
	var b0, N, b1, aB, aC, b2, O, b3, aD, aE, b4, P, b5, aF, aG, b6 int32
	var Q, b7, b8, R, aH, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, h, cx, j int32
	var f, S, cy, A, B, cz, p, aI, cA, aJ, T, aK, cB, cC, cD, cE int32
	var cF, cG, cH, cI, s, C, aL, cJ, k, cK, cL, l, cM, aM, aN, cN int32
	var D, aO, cO, aP, aQ int32
	var cP, cQ, cR, cS, cT, cU, aR, cV, cW, cX, cY int64
	_, _, _ = aT, bv, bM
	aS = m.G0
	b = aS - 112
	m.G0 = b
	if l1 != 0 {
		goto o
	}
	aT = 0
	cP = *(*int64)(unsafe.Add(a, _consts[230]))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = cP
	aU = *(*int32)(unsafe.Add(a, _consts[231]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 111
	if aU == 2 {
		X = 20505852
		goto p
	}
	aV = 20505848
	U = b + 8
	aW = 0
	aX = m.G0
	n = aX - 32
	m.G0 = n
	V = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = aW
	W = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = V
	aY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aY
	cQ = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cQ
	aZ = *(*int32)(unsafe.Add(a, _consts[231]))
	if aZ != 2 {
		goto q
	}
	Fn4273(m, W)
	a = m.M
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = V
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if a1 == a0 {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = n + 32
	X = 20505852
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if -1 < l4 {
		goto r
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a4, 16907809)
	a = m.M
	i = a3
e:
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	o = Fn873(m, a2, b+8, -2147483646, 0)
	a = m.M
	if o != 0 {
		goto h
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = a9 + 88
	v = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8
	if v == 0 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bb = *(*int32)(unsafe.Add(a, _consts[133]))
	if bb == 2 {
		goto u
	}
	bc = 0
	bd = m.G0
	q = bd - 16
	m.G0 = q
	aa = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = bc
	ab = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = b + 111
	be = *(*int32)(unsafe.Add(a, _consts[133]))
	if be != 2 {
		goto v
	}
	Fn4273(m, ab)
	a = m.M
	bf = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = aa
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bg == bf {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = q + 16
u:
	bh = *(*int32)(unsafe.Add(a, _consts[134]))
	if ba == bh {
		goto w
	}
	w = b + 56
	ac = 0
	bi = m.G0
	ad = 48
	g = bi - ad
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(ac)
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(bj)
	Fn11411(m, g+36, g+47)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = cU
	m.G0 = g + ad
h:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto j
	}
	Fn2144(m, i)
	a = m.M
j:
	if o != 0 {
		goto x
	}
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cN)
	D = b + 56
	cV = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cY
c:
	m.G0 = b + 112
	return
y:
	Fn8594(m, 19631972, 115, 19591100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	cL = m.G0
	l = cL - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19600958
	cM = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(cM)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19601004
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn11145(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cJ = m.G0
	k = cJ - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 87
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19600958
	cK = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cK)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19601004
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	s = b + 56
	C = Fn12722(m, 8)
	a = m.M
	if C != 0 {
		goto B
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(af)+82)))
	if bl == 2 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(af)+96))
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if bm != 1 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(l4) < uint32(bn) {
		goto k
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(r)+28)))
	if bo&1 == 0 {
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	if bp&2 == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bq != 1 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(l4) <= uint32(br) {
		goto d
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
f:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(cH)
	goto c
q:
	Fn8670(m, aV, n+8)
	a = m.M
	goto g
r:
	if l3 != 0 {
		Y = 0
		a5 = Fn3050(m, l3, l4, 1, Y, Y)
		a = m.M
		i = a5
		goto e
	}
	if l4 == 0 {
		i = 20275416
		goto e
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a7, 16907861)
	a = m.M
	i = a6
	goto e
v:
	Fn11406(m, q+4)
	a = m.M
	goto i
d:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[227])))
	if bs != 1 {
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, _consts[229]))
	t = bt
D:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+760))
	if t != ag {
		goto E
	}
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+760)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l2
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = ai
	F = l2
	al = by + (bz+-1)&-8 + 8
	y = t
F:
	bF = *(*int32)(unsafe.Add(a, uint32(ak)+44))
	m.T0[bF].(func(*base.Module, int32, int32, int32, int32))(m, b+36, al, F, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	if y != 2 {
		goto G
	}
	bG = m.G0
	u = bG - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 19774832
	am = 19630168
	Fn9160(m, 1, u+8, am, u+12, am, 0, b, 19591248)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bu = 0
	x = *(*int32)(unsafe.Add(a, _consts[228]))
	*(*int32)(unsafe.Add(a, _consts[228])) = x + 1
	if x == bu {
		goto A
	}
	bv = 0
	bw = 1
	*(*uint8)(unsafe.Add(a, _consts[227])) = uint8(bw)
	*(*int32)(unsafe.Add(a, _consts[229])) = x
	t = x
	goto D
G:
	*(*int32)(unsafe.Add(a, uint32(F)+760)) = y
	goto f
H:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bH = *(*int32)(unsafe.Add(a, uint32(E)+44))
	m.T0[bH].(func(*base.Module, int32, int32, int32, int32))(m, b+36, aj, c, b+8)
	a = m.M
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if bI&1 != 0 {
		goto I
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[227])))
	if bJ != 1 {
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, _consts[229]))
	an = bK
K:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+772))
	if ao == 0 {
		goto y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+768))
	e = base.I32_rem_u_s(an, ao)
	G = bO + e<<6
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ap)
	if bP != ap {
		f = G
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+772))
	if uint32(aq) <= uint32(e) {
		h = aq
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+768))
	H = bQ + e<<6
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ar)
	if bR != ar {
		f = H
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+772))
	if uint32(as) <= uint32(e) {
		h = as
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+768))
	I = bS + e<<6
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(at)
	if bT != at {
		f = I
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+772))
	if uint32(au) <= uint32(e) {
		h = au
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+768))
	J = bU + e<<6
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(av)
	if bV != av {
		f = J
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+772))
	if uint32(aw) <= uint32(e) {
		h = aw
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+768))
	K = bW + e<<6
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ax)
	if bX != ax {
		f = K
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+772))
	if uint32(ay) <= uint32(e) {
		h = ay
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+768))
	L = bY + e<<6
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(az)
	if bZ != az {
		f = L
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+772))
	if uint32(aA) <= uint32(e) {
		h = aA
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+768))
	N = b0 + e<<6
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aB)
	if b1 != aB {
		f = N
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+772))
	if uint32(aC) <= uint32(e) {
		h = aC
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+768))
	O = b2 + e<<6
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aD)
	if b3 != aD {
		f = O
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+772))
	if uint32(aE) <= uint32(e) {
		h = aE
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+768))
	P = b4 + e<<6
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aF)
	if b5 != aF {
		f = P
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+772))
	if uint32(aG) <= uint32(e) {
		h = aG
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+768))
	Q = b6 + e<<6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(b8)
	if b7 == 0 {
		f = Q
		goto a
	}
I:
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aH + -1
	if aH != 1 {
		goto L
	}
	Fn9795(m, R)
	a = m.M
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b9 == 0 {
		goto M
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn12725(m, ca)
	a = m.M
M:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+616))
	switch cb + 1 {
	case 0:
		goto l
	case 1:
		goto N
	default:
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+620))
	Fn12725(m, cc)
	a = m.M
N:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+628))
	if cd == 0 {
		goto O
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+632))
	Fn12725(m, ce)
	a = m.M
O:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+640))
	if cf == 0 {
		goto P
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+644))
	Fn12725(m, cg)
	a = m.M
P:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+656))
	if ch == 0 {
		goto Q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+660))
	Fn12725(m, ci)
	a = m.M
Q:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+676))
	if cj == 0 {
		goto R
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+680))
	Fn12725(m, ck)
	a = m.M
R:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+688))
	if cl == 0 {
		goto S
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+692))
	Fn12725(m, cm)
	a = m.M
S:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+704))
	if cn == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+708))
	Fn12725(m, co)
	a = m.M
l:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+724))
	switch cp + 1 {
	case 0:
		goto m
	case 1:
		goto T
	default:
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+728))
	Fn12725(m, cq)
	a = m.M
T:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+736))
	if cr == 0 {
		goto m
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+740))
	Fn12725(m, cs)
	a = m.M
m:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if ct < 1 {
		goto U
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+604))
	Fn12725(m, cu)
	a = m.M
U:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+584))
	if cv == 2 {
		goto V
	}
	Fn9796(m, c+216)
	a = m.M
	Fn9796(m, c+408)
	a = m.M
V:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if cw == 2 {
		goto W
	}
	Fn9796(m, c+24)
	a = m.M
W:
	Fn12726(m, c)
	a = m.M
	goto f
E:
	Fn10742(m, b+88, l2, t, ag)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aj = bA + (bB+-1)&-8 + 8
	bC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bC != 1 {
		goto H
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = E
	F = bE
	al = aj
	y = bD
	goto F
a:
	S = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S != cy {
		goto n
	}
	A = 4
	B = f + A
	cz = m.G0
	p = cz - 16
	m.G0 = p
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	cA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aJ = aI << 1
	if uint32(A) < uint32(aJ) {
		goto X
	}
	T = A
Y:
	aK = 4
	Fn8635(m, p+A, aI, cA, T, aK, aK)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cB != 1 {
		goto Z
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn8633(m, cC, cD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cx = m.G0
	j = cx - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	aR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aR | base.I64_extend_i32_u(j+8)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aR | base.I64_extend_i32_u(j+12)
	Fn8594(m, 16778292, j+16, 19591116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bL = 0
	z = *(*int32)(unsafe.Add(a, _consts[228]))
	*(*int32)(unsafe.Add(a, _consts[228])) = z + 1
	if z == bL {
		goto z
	}
	bM = 0
	bN = 1
	*(*uint8)(unsafe.Add(a, _consts[227])) = uint8(bN)
	*(*int32)(unsafe.Add(a, _consts[229])) = z
	an = z
	goto K
n:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(cF+S<<2))) = c
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S + 1
	goto f
X:
	T = aJ
	goto Y
Z:
	cE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = T
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cE
	m.G0 = p + 16
	goto n
B:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(C))) = 19765396
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+28)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aL)
	goto h
x:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(o != 20198636))
	cO = *(*int32)(unsafe.Add(a, _consts[121]))
	if !(aO < cO) {
		Fn8601(m, o)
		a = m.M
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto c
	}
	Fn2144(m, o)
	a = m.M
	goto c
}
func Fn10456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var av, b, aw, ax, ay, az, z, aA, aB, aC, aD, aE, k, A, B, aF int32
	var aG, aH, w, C, aI, l, c, p, aJ, aK, D, q, E, f, F, aL int32
	var g, aM, G, aN, aO, e, H, I, aP, J, aQ, K, aR, L, aS, N int32
	var aT, aU, O, aV, P, aW, aX, Q, r, aY, aZ, a0, a1, n, R, S int32
	var a2, a3, a4, a5, s, T, a6, U, d, a7, o, t, V, u, a8, j int32
	var a9, ba, bb, bc, W, X, Y, bd, Z, be, h, bf, aa, bg, x, i int32
	var ab, ac, ad, y, ae, bh, af, v, ag, ah, bi, bj, bk, ai, aj, bl int32
	var bm, ak, al int32
	var am, an, ao, ap, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, aq, ar, as, at, bZ, b0 int64
	var b1, b2, au, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int64
	_, _ = aJ, aK
	av = m.G0
	b = av - 192
	m.G0 = b
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if aw != 2 {
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	if ax != 1 {
		goto f
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+36)))
	if ay&1 != 0 {
		goto k
	}
f:
	az = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if az != 0 {
		goto l
	}
	z = 0
m:
	Fn9153(m, b+80, l1+12, z)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aA == 0 {
		goto n
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ap
	bn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = ao
	bo = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = an
	bp = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = am
	bq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bq
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aB
a:
	m.G0 = b + 192
	return
b:
	if F == 0 {
		goto a
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[121]))
	if bl < bm {
		goto o
	}
	Fn8601(m, f)
	a = m.M
	goto a
p:
	Y = 8
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn10267(m, b+Y, bd+Y, b+4, l4)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch Z + 1 {
	case 0:
		goto q
	default:
	case 4:
		ah = Z
		goto g
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if be == 1 {
		ah = 2
		goto g
	}
	if l2 != 1 {
		goto r
	}
	h = b + 8
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if bf != 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if x == 0 {
		goto t
	}
	au = base.I64_extend_i32_u(l3)
	i = aa + 56
	ab = x * 72
u:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if ac == -1 {
		goto v
	}
	ad = i + 8
	y = *(*int32)(unsafe.Add(a, uint32(ad)))
	if y != ac {
		goto w
	}
	Fn10260(m, i)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(ad))) = y + 1
	ae = 4
	bh = *(*int32)(unsafe.Add(a, uint32(i+ae)))
	af = bh + y<<(uint(ae)%32)
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(af))) = 2
x:
	ag = ab + -72
	if ag != 0 {
		i = i + 72
		ab = ag
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
c:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[121]))
	if bj < bk {
		goto y
	}
	Fn8601(m, j)
	a = m.M
	goto b
z:
	Fn8570(m, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
B:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if f == 0 {
		goto A
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if F == 0 {
		j = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 19580516
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 19580512
	aL = *(*int32)(unsafe.Add(a, _consts[200]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 191
	if aL != 2 {
		goto D
	}
	O = 20539188
E:
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	P = Fn862(m, aV, f)
	a = m.M
	if P != 0 {
		j = P
		goto h
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = aX + 88
	r = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aW
	if r == 0 {
		goto F
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aZ = *(*int32)(unsafe.Add(a, _consts[133]))
	if aZ == 2 {
		goto G
	}
	a0 = 0
	a1 = m.G0
	n = a1 - 16
	m.G0 = n
	R = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = a0
	S = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = b + 191
	a2 = *(*int32)(unsafe.Add(a, _consts[133]))
	if a2 != 2 {
		goto H
	}
	Fn4273(m, S)
	a = m.M
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = R
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if a4 == a3 {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = n + 16
G:
	a5 = *(*int32)(unsafe.Add(a, _consts[134]))
	if aY == a5 {
		goto z
	}
	s = b + 152
	T = 0
	a6 = m.G0
	U = 48
	d = a6 - U
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(T)
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a7)
	Fn11411(m, d+36, d+47)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = bQ
	m.G0 = d + U
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	u = b + 152
	bR = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bY
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a8
J:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[121]))
	if bb < bc {
		goto K
	}
	Fn8601(m, f)
	a = m.M
	goto a
k:
	aC = *(*int32)(unsafe.Add(a, _consts[201]))
	if aC == 2 {
		goto L
	}
	aD = 0
	aE = m.G0
	k = aE - 16
	m.G0 = k
	A = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = aD
	B = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 191
	aF = *(*int32)(unsafe.Add(a, _consts[201]))
	if aF != 2 {
		goto M
	}
	Fn4273(m, B)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = A
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aH == aG {
		goto j
	}
	Fn8563(m)
	a = m.M
j:
	m.G0 = k + 16
L:
	w = *(*int32)(unsafe.Add(a, _consts[202]))
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < C {
		l = w
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
	aI = *(*int32)(unsafe.Add(a, _consts[202]))
	l = aI
N:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto C
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if p < 1073741824 {
		goto O
	}
	aJ = 0
	br = *(*int64)(unsafe.Add(a, _consts[203]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[204]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[207]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	D = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	bB = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	if l2 != 1 {
		goto P
	}
	q = Fn12723(m, 48)
	a = m.M
	if q == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	E = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(l3)
	goto a
l:
	z = l4 + 28
	goto m
M:
	Fn8595(m, k+4)
	a = m.M
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
	aK = 0
	bw = *(*int64)(unsafe.Add(a, _consts[207]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[206]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[204]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[203]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bA
	if p == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	if p != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
Q:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = at
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = as
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ar
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = aq
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b2
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ba
	goto J
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if a9 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	goto b
D:
	g = b + 80
	aM = 20539184
	G = b + 48
	aN = 0
	aO = m.G0
	e = aO - 64
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = aN
	I = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	bH = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bH
	aP = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aP
	J = 20539188
	aQ = *(*int32)(unsafe.Add(a, _consts[200]))
	if aQ != 2 {
		goto R
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	Fn4273(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[121])) = H
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aR == K {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = e + 64
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT != 0 {
		goto Q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	O = aU
	goto E
R:
	Fn8982(m, e+24, aM, e)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if bI == 1 {
		bJ = *(*int64)(unsafe.Add(a, uint32(e)+56))
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = bJ
		bK = *(*int64)(unsafe.Add(a, uint32(e)+48))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = bK
		bL = *(*int64)(unsafe.Add(a, uint32(e)+40))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = bL
		bM = *(*int64)(unsafe.Add(a, uint32(e)+32))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = bM
		*(*int32)(unsafe.Add(a, uint32(g))) = 1
		goto e
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	aS = *(*int32)(unsafe.Add(a, _consts[208]))
	if aS != 0 {
		goto S
	}
	N = L
T:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	goto e
S:
	N = J
	goto T
F:
	o = b + 152
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto U
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn11406(m, n+4)
	a = m.M
	goto i
U:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(V)
	goto I
K:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	Fn9637(m, b+8)
	a = m.M
	goto c
r:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
	goto c
V:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b3 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	goto c
v:
	v = Fn12722(m, 48)
	a = m.M
	if v == 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(i+4))) = v
	goto x
y:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
	goto b
o:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
}
func Fn10587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cf, b, aL, aM, cg, H, I, ch, ag, ci, ah, aN, aO, ai, J, aj int32
	var cj, aP, aQ, A, aR, ak, K, L, l, n, al, j, am, aS, an, B int32
	var o, g, p, N, ao, k, q, aT, aU, aV, O, P, C, aW, ap, ck int32
	var cl, c, f, aX, Q, aY, cm, F, R, h, cn, D, co, cp, aZ, a0 int32
	var r, cq, S, aq, cr, cs, a1, ct, d, cu, cv, cw, a2, a3, cx, T int32
	var cy, s, ar, a4, cz, a5, as, a6, cA, cB, cC, cD, cE, at, a7, a8 int32
	var G, a9, cF, U, i, cG, E, cH, cI, ba, bb, t, cJ, V, au, cK int32
	var cL, bc, cM, e, cN, bd, be, bf, u, bg, cO, cP, W, cQ, cR, bh int32
	var bi, bj, cS, cT, X, cU, v, av, bk, aw, bl, cV, bm, ax, ay, cW int32
	var cX, cY, cZ, c0, c1, az, aA, bn, aB, aC, bo, bp, bq, aD, c2, w int32
	var aE, br, c3, bs, aF, c4, c5, c6, c7, c8, bt, Y, bu, Z, bv, bw int32
	var bx, aG, by, c9, bz, bA, bB, x, bC, da, db, aa, dc, dd, bD, bE int32
	var bF, de, bG, bH, aH, bI, bJ, bK, y, bL, df, dg, ab, dh, di, bM int32
	var bN, bO, dj, bP, aI, bQ, ac, dk, dl, bR, bS, bT, dm, ad, dn, bU int32
	var bV, aJ, bW, ae, do, dp, bX, bY, bZ, dq, dr, aK, b0, b1, b2, z int32
	var b3, ds, dt, af, du, dv, b4, b5, b6, dw int32
	var dx, dy, b7, b8, b9, ca, cb, cc, cd, dz, dA, dB, dC, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, ce, dS, dT, dU int64
	var dV, dW, dX, dY, dZ int64
	_ = cj
	cf = m.G0
	b = cf - 288
	m.G0 = b
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cg
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dy
	if aL != 0 {
		goto u
	}
	H = 10
v:
	if 1073741823 < uint32(H) {
		goto j
	}
	I = H << 2
	if 2147483645 <= uint32(I) {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	ah = 0
	if I == ah {
		aO = ah
		ai = 4
		goto w
	}
	aN = Fn12723(m, I)
	a = m.M
	if aN == 0 {
		goto x
	}
	aO = H
	ai = aN
w:
	J = b + 112
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 34359738368
	cj = base.B2i32(l2 == l3)
	if l2 == l3 {
		goto y
	}
	aP = aj
z:
	if l2 == l3 {
		goto A
	}
	aQ = 16
B:
	A = b + 64 | 4
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+37)))
	ak = 0
	K = b + 272
	l = l2
	al = ak
	am = ah
	an = ai
	o = aP
	p = l2 + aQ
	ao = 8
	q = ak
	L = l
	n = al
	j = am
	aS = an
	B = o
	g = p
	N = ao
	k = q
f:
	if g != l3 {
		goto C
	}
	aT = 2
	if B != aT {
		aV = aR
		O = aT
		P = g
		goto k
	}
D:
	ad = l0 + 4
	if n == 0 {
		goto E
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dn
	dY = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(ad))) = dY
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j == bU {
		goto F
	}
	aJ = bV
	bW = j
G:
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)))
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[121]))
	if do < dp {
		goto H
	}
	Fn8601(m, ae)
	a = m.M
g:
	bZ = bW + -1
	if bZ != 0 {
		aJ = aJ + 4
		bW = bZ
		goto G
	}
F:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dq != 0 {
		Fn12726(m, bV)
		a = m.M
	}
h:
	m.G0 = b + 288
	return
l:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j == 0 {
		goto I
	}
	aI = bP
	bQ = j
J:
	ac = *(*int32)(unsafe.Add(a, uint32(aI)))
	dk = 0
	dl = *(*int32)(unsafe.Add(a, _consts[121]))
	if dk < dl {
		goto K
	}
	Fn8601(m, ac)
	a = m.M
i:
	bT = bQ + -1
	if bT != 0 {
		aI = aI + 4
		bQ = bT
		goto J
	}
I:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dm == 0 {
		goto h
	}
	Fn12726(m, bP)
	a = m.M
	goto h
L:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8571(m, 4, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	H = aM
	goto v
y:
	aP = 2
	goto z
A:
	aQ = 0
	goto B
a:
	aH = b + 52
	bI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if bJ == 0 {
		goto M
	}
	bK = bJ
	y = bI
N:
	Fn9357(m, y+16)
	a = m.M
	bL = y + 56
	df = *(*int32)(unsafe.Add(a, uint32(bL)))
	if df == -1 {
		goto O
	}
	Fn9358(m, bL)
	a = m.M
O:
	dg = *(*int32)(unsafe.Add(a, uint32(y)))
	if dg != -1 {
		goto P
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y+4)))
	dh = 0
	di = *(*int32)(unsafe.Add(a, _consts[121]))
	if dh < di {
		goto Q
	}
	Fn8601(m, ab)
	a = m.M
b:
	bO = bK + -1
	if bO != 0 {
		bK = bO
		y = y + 72
		goto N
	}
M:
	dj = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dj == 0 {
		goto R
	}
	Fn12725(m, bI)
	a = m.M
R:
	goto l
S:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dX
	goto a
k:
	*(*uint8)(unsafe.Add(a, uint32(ag)+37)) = uint8(aV)
	if B&1 == 0 {
		goto T
	}
	C = b + 216
	Fn10400(m, C|4, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = -2147483620
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aW
	ap = b + 104
	ck = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cl = m.G0
	c = cl - 80
	m.G0 = c
	f = Fn12722(m, 72)
	a = m.M
	if f == aW {
		goto U
	}
	aX = c + 8
	Fn10559(m, aX, ck)
	a = m.M
	Fn10560(m, c+64, aX)
	a = m.M
	Q = Fn12722(m, 48)
	a = m.M
	if Q == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 2
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = base.I64_extend_i32_u(k)
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cd
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cd
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cc
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cb
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ca
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b9
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b8
	*(*int64)(unsafe.Add(a, uint32(f))) = b7
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aY
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(ap))) = 4294967296
	m.G0 = c + 80
	dz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dD
	goto a
C:
	if B == 2 {
		goto D
	}
	aU = 0
	aV = aU
	O = aU
	P = g + 16
	goto k
T:
	Fn10249(m, b+64, ch, L, ag)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	switch cm + 1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	case 3:
		goto Y
	}
	goto S
V:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn9637(m, b+64)
	a = m.M
	l = g
	o = O
	p = P
	q = k + 1
	L = l
	B = o
	g = p
	k = q
	goto f
X:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	U = b + 216
	i = b + 8
	cG = m.G0
	E = cG - 32
	m.G0 = E
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if cH != 1 {
		goto Z
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ba = cI + 1
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(bb) < uint32(ba) {
		goto aa
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(U))) = -1
ab:
	m.G0 = E + 32
	cN = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cN == -1 {
		goto ac
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dR
	bd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	be = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if be == 0 {
		goto ad
	}
	bf = be
	u = bd
ae:
	Fn9357(m, u+16)
	a = m.M
	bg = u + 56
	cO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cO == -1 {
		goto af
	}
	Fn9358(m, bg)
	a = m.M
af:
	cP = *(*int32)(unsafe.Add(a, uint32(u)))
	if cP != -1 {
		goto ag
	}
	W = *(*int32)(unsafe.Add(a, uint32(u+4)))
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, _consts[121]))
	if cQ < cR {
		goto ah
	}
	Fn8601(m, W)
	a = m.M
c:
	bj = bf + -1
	if bj != 0 {
		bf = bj
		u = u + 72
		goto ae
	}
ad:
	cS = *(*int32)(unsafe.Add(a, uint32(A)))
	if cS == 0 {
		goto ai
	}
	Fn12725(m, bd)
	a = m.M
ai:
	goto a
W:
	F = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = b + 216
	h = b + 8
	cn = m.G0
	D = cn - 32
	m.G0 = D
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if co != 1 {
		goto aj
	}
	cp = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aZ = cp + 1
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(a0) < uint32(aZ) {
		goto ak
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(R))) = -1
al:
	m.G0 = D + 32
	cu = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cu == -1 {
		goto am
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dK
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[121]))
	if cv < cw {
		goto an
	}
	Fn8601(m, F)
	a = m.M
	goto a
ao:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn8633(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if r != 0 {
		goto aq
	}
	aq = 1
m:
	cr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a1 = D + 16
	ct = *(*int32)(unsafe.Add(a, uint32(h)+24))
	Fn10559(m, a1, ct)
	a = m.M
	Fn10560(m, D, a1)
	a = m.M
	d = Fn12722(m, 72)
	a = m.M
	if d == 0 {
		goto ao
	}
	dE = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(d))) = dF
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cr
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(R))) = 4294967296
	goto al
aq:
	cq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	S = Fn12722(m, r)
	a = m.M
	if S == 0 {
		goto ap
	}
	if r == 0 {
		aq = S
		goto m
	}
	base.MemoryCopy(m, S, cq, r)
	aq = S
	goto m
am:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j != cx {
		at = aS
		goto n
	}
	T = b + 40
	cy = m.G0
	s = cy - 16
	m.G0 = s
	ar = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	cz = *(*int32)(unsafe.Add(a, uint32(T)+4))
	a5 = a4 << 1
	if uint32(ar) < uint32(a5) {
		goto ar
	}
	as = ar
as:
	a6 = 4
	Fn11412(m, s+ar, a4, cz, as, a6, a6)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cA != 1 {
		goto at
	}
	cB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn8633(m, cB, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto a
	}
	Fn2144(m, F)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(at+j<<2))) = F
	a7 = 1
	a8 = j + a7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8
	l = g
	am = a8
	an = at
	o = O
	p = P
	q = k + a7
	L = l
	j = am
	aS = an
	B = o
	g = p
	k = q
	goto f
au:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	at = cE
	goto n
ar:
	as = a5
	goto as
at:
	cD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = as
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cD
	m.G0 = s + 16
	goto au
av:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn8633(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t != 0 {
		goto ax
	}
	au = 1
o:
	cK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bc = E + 16
	cM = *(*int32)(unsafe.Add(a, uint32(i)+24))
	Fn10559(m, bc, cM)
	a = m.M
	Fn10560(m, E, bc)
	a = m.M
	e = Fn12722(m, 72)
	a = m.M
	if e == 0 {
		goto av
	}
	dL = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(e))) = dM
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bb
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cK
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cL
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(U))) = 4294967296
	goto ab
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	V = Fn12722(m, t)
	a = m.M
	if V == 0 {
		goto aw
	}
	if t == 0 {
		au = V
		goto o
	}
	base.MemoryCopy(m, V, cJ, t)
	au = V
	goto o
ac:
	if base.B2i32(aR&255 != ak)&base.B2i32(g == l3) != 0 {
		goto ay
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(G) <= uint32(cT-n) {
		goto az
	}
	X = b + 52
	cU = m.G0
	v = cU - 16
	m.G0 = v
	av = G + n
	if uint32(G) <= uint32(av) {
		goto aA
	}
	bk = 0
	Fn8633(m, bk, bk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn9645(m, u)
	a = m.M
	goto c
ah:
	bh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bh {
		goto c
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bi
	if bi != 0 {
		goto c
	}
	Fn2144(m, W)
	a = m.M
	goto c
p:
	l = g
	al = bG
	o = O
	p = P
	ao = bH
	q = k + 1
	L = l
	n = al
	B = o
	g = p
	N = ao
	k = q
	goto f
ay:
	bz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bA == 0 {
		goto aB
	}
	bB = bA
	x = bz
aC:
	Fn9357(m, x+16)
	a = m.M
	bC = x + 56
	da = *(*int32)(unsafe.Add(a, uint32(bC)))
	if da == -1 {
		goto aD
	}
	Fn9358(m, bC)
	a = m.M
aD:
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	if db != -1 {
		goto aE
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x+4)))
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[121]))
	if dc < dd {
		goto aF
	}
	Fn8601(m, aa)
	a = m.M
d:
	bF = bB + -1
	if bF != 0 {
		bB = bF
		x = x + 72
		goto aC
	}
aB:
	de = *(*int32)(unsafe.Add(a, uint32(A)))
	if de == 0 {
		goto aG
	}
	Fn12725(m, bz)
	a = m.M
aG:
	bG = n
	bH = N
	goto p
q:
	if cF != 0 {
		Fn12726(m, a9)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	if ci&1 == 0 {
		bG = aG
		bH = by
		goto p
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c9
	dS = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto l
r:
	bn = 72
	ce = base.I64_extend_i32_u(k)
	aB = a9
	aC = aA + az*bn
	bo = az
	bp = G * bn
aH:
	base.MemoryCopy(m, b+216, aB, int32(72))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bq == -1 {
		goto aI
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if aD != bq {
		goto s
	}
	c2 = m.G0
	w = c2 - 16
	m.G0 = w
	aE = 4
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	c3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bs = br << 1
	if uint32(aE) < uint32(bs) {
		goto aJ
	}
	aF = aE
aK:
	Fn8635(m, w+aE, br, c3, aF, 8, 16)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if c4 != 1 {
		goto aL
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8633(m, c5, c6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if G == 0 {
		aG = n
		by = N
		goto q
	}
	az = n
	aA = N
	goto r
aM:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	az = c1
	aA = c0
	goto r
aA:
	aw = 4
	bl = *(*int32)(unsafe.Add(a, uint32(X)))
	cV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bm = bl << 1
	if uint32(av) < uint32(bm) {
		goto aN
	}
	ax = av
aO:
	if uint32(ax) < uint32(aw) {
		goto aP
	}
	ay = ax
aQ:
	Fn8635(m, v+aw, bl, cV, ay, 8, 72)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cW != 1 {
		goto aR
	}
	cX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn8633(m, cX, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	ax = bm
	goto aO
aP:
	ay = aw
	goto aQ
aR:
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = ay
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cZ
	m.G0 = v + 16
	goto aM
aS:
	aG = bw
	by = aA
	goto q
t:
	Z = 72
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bu
	bv = b + 144
	base.MemoryCopy(m, bv, b+216, Z)
	base.MemoryCopy(m, aC, bv, Z)
	bw = bo + 1
	bx = bp + -72
	if bx != 0 {
		aB = aB + Z
		aC = aC + Z
		bo = bw
		bp = bx
		goto aH
	}
	goto aS
aI:
	Y = Fn12723(m, 48)
	a = m.M
	if Y == 0 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(Y))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 3
	bu = 1
	goto t
s:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	bt = c8 + aD<<4
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(bt))) = 2
	bu = aD + 1
	goto t
aJ:
	aF = bs
	goto aK
aL:
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = aF
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c7
	m.G0 = w + 16
	goto s
aE:
	Fn9645(m, x)
	a = m.M
	goto d
aF:
	bD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bD {
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bE
	if bE != 0 {
		goto d
	}
	Fn2144(m, aa)
	a = m.M
	goto d
P:
	Fn9645(m, y)
	a = m.M
	goto b
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bM {
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN
	if bN != 0 {
		goto b
	}
	Fn2144(m, ab)
	a = m.M
	goto b
K:
	bR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bS
	if bS != 0 {
		goto i
	}
	Fn2144(m, ac)
	a = m.M
	goto i
E:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dr
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(ad))) = dZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	aK = b + 52
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if b1 == 0 {
		goto aT
	}
	b2 = b1
	z = b0
aU:
	Fn9357(m, z+16)
	a = m.M
	b3 = z + 56
	ds = *(*int32)(unsafe.Add(a, uint32(b3)))
	if ds == -1 {
		goto aV
	}
	Fn9358(m, b3)
	a = m.M
aV:
	dt = *(*int32)(unsafe.Add(a, uint32(z)))
	if dt != -1 {
		goto aW
	}
	af = *(*int32)(unsafe.Add(a, uint32(z+4)))
	du = 0
	dv = *(*int32)(unsafe.Add(a, _consts[121]))
	if du < dv {
		goto aX
	}
	Fn8601(m, af)
	a = m.M
e:
	b6 = b2 + -1
	if b6 != 0 {
		b2 = b6
		z = z + 72
		goto aU
	}
aT:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dw == 0 {
		goto aY
	}
	Fn12725(m, b0)
	a = m.M
aY:
	goto h
H:
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bX {
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bY
	if bY != 0 {
		goto g
	}
	Fn2144(m, ae)
	a = m.M
	goto g
aW:
	Fn9645(m, z)
	a = m.M
	goto e
aX:
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b4 {
		goto e
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b5
	if b5 != 0 {
		goto e
	}
	Fn2144(m, af)
	a = m.M
	goto e
}
func Fn10721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, bv, b, bw, ac, O, ad, bx, by, ae, P, af, u, ag, ah, ai int32
	var aj, bz, v, w, bA, bB, ak, h, al, am, an, ao, ap, Q, aq, bC int32
	var ar, bD, e, as, bE, x, y, bF, bG, at, i, au, av, aw, ax, ay int32
	var R, az, bH, aA, bI, S, aB, aC, aD, aE, aF, aG, T, z, g, U int32
	var V, aH, aI, aJ, A, f, aK, aL, aM, aN, W, aO, bJ, aP, bK, r int32
	var bL, bM, aQ, B, bN, bO, bP, bQ, s, aR, aS, bR, bS, bT, bU, C int32
	var aT, bV, aU, d, bW, t, D, aV, E, bX, aW, aX, aY, aZ, a0, bY int32
	var c, a1, F, X, bZ, a2, b0, k, b1, G, Y, l, b2, n, b3, H int32
	var a3, Z, b4, a4, o, a5, b5, b6, I, b7, b8, a6, a7, a8, J, a9 int32
	var aa, b9, p, ba, bb, ca, cb, K, cc, cd, bc, bd, be, ce, cf, bf int32
	var bg, bh, bi, ab, bj, bk, bl, bm, bn, q, bo, cg, ch, L, ci, cj int32
	var bp, bq, br, ck, bs, N, bt, bu int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int64
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ int64
	j = 0
	bv = m.G0
	b = bv - 272
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l4)+37)) = uint8(j)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+93)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+18)))
	if ac == 2 {
		goto q
	}
	O = ac
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+12)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+91)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+17)))
	if ae == 2 {
		goto s
	}
	P = ae
t:
	if P&3 == 2 {
		goto h
	}
	af = 1
	if P&af != 0 {
		goto h
	}
	if O&1 != 0 {
		aj = af
		goto i
	}
	u = Fn12723(m, 8)
	a = m.M
	if u == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 73
	*(*int32)(unsafe.Add(a, uint32(u))) = 19593827
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
a:
	m.G0 = b + 272
	return
q:
	O = bw
	goto r
j:
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bt {
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	if bu != 0 {
		goto a
	}
	Fn2144(m, N)
	a = m.M
	goto a
e:
	bl = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if bm == 0 {
		goto v
	}
	bn = bm
	q = bl
w:
	Fn9357(m, q+16)
	a = m.M
	bo = q + 56
	cg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if cg == -1 {
		goto x
	}
	Fn9358(m, bo)
	a = m.M
x:
	ch = *(*int32)(unsafe.Add(a, uint32(q)))
	if ch != -1 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(q+4)))
	ci = 0
	cj = *(*int32)(unsafe.Add(a, _consts[121]))
	if ci < cj {
		goto z
	}
	Fn8601(m, L)
	a = m.M
b:
	br = bn + -1
	if br != 0 {
		bn = br
		q = q + 72
		goto w
	}
v:
	ck = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ck == 0 {
		goto A
	}
	Fn12725(m, bl)
	a = m.M
A:
	bs = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = aI
	*(*uint8)(unsafe.Add(a, uint32(l4)+36)) = uint8(aJ)
	if bs == 0 {
		goto a
	}
	N = bs
	goto j
B:
	Fn8571(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8544(m, 19763332)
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
i:
	bz = 0
	v = *(*int32)(unsafe.Add(a, _consts[20]))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90])))
	if w == bz {
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[90]))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91]))) = bB + -1
	Fn2197(m, w)
	a = m.M
	h = w
I:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[20]))
	an = *(*int32)(unsafe.Add(a, uint32(am+3836)))
	ao = an + 4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	Q = h + -8
	*(*int32)(unsafe.Add(a, uint32(ap))) = Q
	aq = h + -4
	bC = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap | bC&3
	*(*int32)(unsafe.Add(a, uint32(h+28))) = al
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = al
	ar = am + 3824
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bD + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = an
	*(*int32)(unsafe.Add(a, uint32(ao))) = Q
	e = h
J:
	if e == 0 {
		goto G
	}
	if ad == 255 {
		goto K
	}
	as = ad
L:
	switch as & 255 {
	default:
	case 1:
		T = 0
		z = 1
		g = j
		U = j
		V = j
		goto k
	case 2:
		goto M
	}
	bE = 0
	x = *(*int32)(unsafe.Add(a, _consts[20]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[90])))
	if y == bE {
		goto N
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[90]))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[91]))) = bG + -1
	Fn2197(m, y)
	a = m.M
	i = y
O:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[20]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+3836)))
	ax = aw + 4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	R = i + -8
	*(*int32)(unsafe.Add(a, uint32(ay))) = R
	az = i + -4
	bH = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay | bH&3
	*(*int32)(unsafe.Add(a, uint32(i+28))) = au
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(i+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+8))) = au
	aA = av + 3824
	bI = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bI + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = R
	S = i
P:
	if S == 0 {
		goto F
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if aC != 0 {
		goto Q
	}
	aD = aB
R:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if aE != 0 {
		goto S
	}
	aF = 0
T:
	T = 2
	z = aB
	g = S
	U = aD
	V = aF
k:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
U:
	aI = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = e
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+36)))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+36)) = uint8(A)
	f = Fn2624(m, 20213584, A)
	a = m.M
	if f == A {
		r = A
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(f+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(f+20))) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 0
	aK = *(*int32)(unsafe.Add(a, _consts[20]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+3836)))
	aM = aL + 4
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	W = f + -8
	*(*int32)(unsafe.Add(a, uint32(aN))) = W
	aO = f + -4
	bJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN | bJ&3
	aP = aK + 3824
	bK = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bK + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM))) = W
	r = f
V:
	if r != 0 {
		goto W
	}
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = bM + 88
	B = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bL
	if B == 0 {
		goto X
	}
	bN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bO = *(*int32)(unsafe.Add(a, _consts[133]))
	if bO == 2 {
		goto Y
	}
	bP = 0
	bQ = m.G0
	s = bQ - 16
	m.G0 = s
	aR = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = bP
	aS = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b + 271
	bR = *(*int32)(unsafe.Add(a, _consts[133]))
	if bR != 2 {
		goto Z
	}
	Fn4273(m, aS)
	a = m.M
	bS = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = aR
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if bT == bS {
		goto l
	}
	Fn8563(m)
	a = m.M
l:
	m.G0 = s + 16
Y:
	bU = *(*int32)(unsafe.Add(a, _consts[134]))
	if bN == bU {
		goto E
	}
	C = b + 232
	aT = 0
	bV = m.G0
	aU = 48
	d = bV - aU
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aT)
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bW)
	Fn11411(m, d+36, d+47)
	a = m.M
	cl = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(C))) = co
	m.G0 = d + aU
aa:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	E = b + 232
	cp = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cw
	bX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bX
	if z != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
f:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto m
	}
	Fn2144(m, e)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = aI
	*(*uint8)(unsafe.Add(a, uint32(l4)+36)) = uint8(aJ)
	N = e
	goto j
h:
	if O&1 != 0 {
		goto ab
	}
	ai = 2
ac:
	aj = ai
	goto i
s:
	P = by
	goto t
ab:
	ai = 3
	goto ac
H:
	ak = Fn4220(m, 20190240)
	a = m.M
	if ak != 0 {
		h = ak
		goto I
	}
	Fn1777(m, 20193444)
	a = m.M
	e = 0
	goto J
M:
	aG = 1
	T = aG
	z = aG
	g = j
	U = j
	V = j
	goto k
K:
	as = bx
	goto L
N:
	at = Fn4220(m, 20190240)
	a = m.M
	if at != 0 {
		i = at
		goto O
	}
	Fn1777(m, 20193444)
	a = m.M
	S = 0
	goto P
Q:
	aD = aC + 8
	goto R
S:
	aF = aE + 8
	goto T
W:
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 34359738368
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+90)))
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(bY)
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto D
	}
	a1 = 1
	if l3 == 0 {
		X = a1
		goto n
	}
	F = Fn12723(m, l3)
	a = m.M
	if F == 0 {
		goto C
	}
	if l3 == 0 {
		X = F
		goto n
	}
	base.MemoryCopy(m, F, l2, l3)
	X = F
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	bZ = 0
	cx = *(*int64)(unsafe.Add(a, _consts[232]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, _consts[233]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cy
	cz = *(*int64)(unsafe.Add(a, _consts[234]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cz
	cA = *(*int64)(unsafe.Add(a, _consts[235]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cA
	cB = *(*int64)(unsafe.Add(a, _consts[236]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cB
	a2 = c + 72
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l1
	cC = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -2147483612
	cE = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = cL
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if k == bZ {
		Y = a1
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	G = Fn12723(m, k)
	a = m.M
	if G == 0 {
		goto B
	}
	if k == 0 {
		Y = G
		goto o
	}
	base.MemoryCopy(m, G, b1, k)
	Y = G
o:
	Fn9357(m, b+168)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k
	l = b + 172
	cM = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cR
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483636
	cS = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c))) = cT
	n = c + 20
	cU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(n))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = cZ
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	H = b + 60
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 34359738368
	Z = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int64)(unsafe.Add(a, uint32(H))) = 34359738376
	b4 = base.I32_div_u_s(a3-Z, int32(72))
	if a3 == Z {
		goto ad
	}
	a4 = b4
	o = Z
ae:
	Fn9357(m, o+16)
	a = m.M
	a5 = o + 56
	b5 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if b5 == -1 {
		goto af
	}
	Fn9358(m, a5)
	a = m.M
af:
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b6 != -1 {
		goto ag
	}
	I = *(*int32)(unsafe.Add(a, uint32(o+4)))
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[121]))
	if b7 < b8 {
		goto ah
	}
	Fn8601(m, I)
	a = m.M
c:
	a8 = a4 + -1
	if a8 != 0 {
		a4 = a8
		o = o + 72
		goto ae
	}
ad:
	J = b + 60
	a9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b9 = base.I32_div_u_s(a9-aa, int32(72))
	if a9 == aa {
		goto ai
	}
	p = aa
	ba = b9
aj:
	Fn9357(m, p+16)
	a = m.M
	bb = p + 56
	ca = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ca == -1 {
		goto ak
	}
	Fn9358(m, bb)
	a = m.M
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if cb != -1 {
		goto al
	}
	K = *(*int32)(unsafe.Add(a, uint32(p+4)))
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[121]))
	if cc < cd {
		goto am
	}
	Fn8601(m, K)
	a = m.M
d:
	be = ba + -1
	if be != 0 {
		p = p + 72
		ba = be
		goto aj
	}
ai:
	ce = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if ce == 0 {
		goto an
	}
	cf = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn12725(m, cf)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto p
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto p
	}
	Fn2144(m, e)
	a = m.M
p:
	if z != 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	ab = b + 28
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto e
	}
	Fn2144(m, r)
	a = m.M
	goto e
X:
	t = b + 232
	D = Fn12722(m, 8)
	a = m.M
	if D != 0 {
		goto ao
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn11406(m, s+4)
	a = m.M
	goto l
ao:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(D))) = 19765396
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aV)
	goto aa
ag:
	Fn9645(m, o)
	a = m.M
	goto c
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto c
	}
	Fn2144(m, I)
	a = m.M
	goto c
al:
	Fn9645(m, p)
	a = m.M
	goto d
am:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		goto d
	}
	Fn2144(m, K)
	a = m.M
	goto d
y:
	Fn9645(m, q)
	a = m.M
	goto b
z:
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto b
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto b
	}
	Fn2144(m, L)
	a = m.M
	goto b
}
func Fn10843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cI, b, f, aG, aH, cJ, aI, aJ, cK, cL, O, w, aK, cM, aL, aM int32
	var ac, j, p, D, cN, aN, ad, cO, aO, cP, e, g, r, aP, cQ, cR int32
	var aQ, k, l, n, x, aR, aS, ae, aT, aU, aV, aW, aX, aY, aZ, cS int32
	var a0, a1, a2, a3, af, q, a4, cT, cU, P, E, cV, cW, d, c, cX int32
	var cY, a5, ag, ah, ai, cZ, a6, c0, a7, c1, a8, c2, a9, c3, y, ba int32
	var bb, bc, bd, be, bf, Q, aj, ak, al, bg, bh, bi, am, R, c4, S int32
	var c5, c6, c7, bj, an, bk, bl, bm, bn, ao, c8, bo, bp, bq, br, ap int32
	var c9, bs, da, bt, db, T, F, aq, G, bu, H, ar, bv, bw, z, bx int32
	var by, U, V, W, X, bz, bA, bB, bC, bD, as, bE, bF, at, bG, bH int32
	var bI, bJ, bK, Y, bL, bM, bN, bO, bP, au, Z, dc, aa, dd, de, df int32
	var av, aw, bQ, bR, bS, ax, bT, dg, bU, bV, I, bW, bX, J, dh, s int32
	var h, bY, bZ, u, b0, b1, di, dj, dk, dl, dm, dn, ay, do, v, ab int32
	var az, b2, K, dp, t, i, b3, b4, dq, dr, b5, aA, A, ds, b6, b7 int32
	var b8, dt, aB, b9, B, L, du, dv, dw, ca, dx, dy, dz, N, cb, dA int32
	var cc, dB, cd, dC, ce, dD, cf, dE, cg, dF, ch, dG, ci, dH, cj, aC int32
	var o, dI, ck, aD, dJ, dK, aE, cl, cm, dL, aF, dM, cn, dN, co, C int32
	var cp, cq, cr, cs int32
	var dO, ct, cu, cv, cw, cx, dP, dQ, dR, dS, cy, cz, cA, cB, cC, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, d1, cD, cE, cF, cG, cH int64
	_ = cJ
	cI = m.G0
	b = cI - 112
	m.G0 = b
	if l2 != 1 {
		goto z
	}
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto A
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aG {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aG + 1
B:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	aH = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	dO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dO
	cJ = 0
	ct = *(*int64)(unsafe.Add(a, _consts[195]))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, _consts[196]))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, _consts[197]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, _consts[198]))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cw
	cx = *(*int64)(unsafe.Add(a, _consts[199]))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ct
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aH
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
f:
	m.G0 = b + 112
	return
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -2
	Fn9641(m, b+64, l3)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aK == -1 {
		goto C
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dR
	cM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = aK
g:
	cr = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < cr {
		goto f
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = cs
	if cs != 0 {
		goto f
	}
D:
	Fn2144(m, l3)
	a = m.M
	goto f
E:
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(cL)
	goto r
A:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aJ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aJ + 1
F:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if cK == 2 {
		goto E
	}
	goto r
C:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	if aL == 0 {
		d = O
		c = w
		goto G
	}
	aM = 0
	ac = w + O
	if O != 0 {
		goto H
	}
	k = w
	l = aM
	n = 0
b:
	if k == ac {
		P = l
		E = n
		goto k
	}
	x = ac
I:
	aR = -1
	aS = x + aR
	ae = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	if aR < ae {
		af = aS
		q = ae
		goto J
	}
	aT = x + -2
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aV = base.I32_extend8_s(aU)
	if aV < -64 {
		goto K
	}
	a2 = aT
	a3 = aU & 31
L:
	af = a2
	q = a3<<6 | ae&63
J:
	if uint32(q+-9) < 5 {
		goto h
	}
	if q == 32 {
		goto h
	}
	if uint32(q) < 133 {
		goto c
	}
	a4 = int32(uint32(q) >> 8)
	switch a4 + -22 {
	case 0:
		goto M
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto c
	case 10:
		goto N
	case 26:
		goto O
	default:
	}
	if a4 != 0 {
		goto c
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(q&255)+uint32(_consts[209]))))
	if cU&1 == 0 {
		goto c
	}
h:
	if k != af {
		x = af
		goto I
	}
	P = l
	E = n
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P - E
	*(*int32)(unsafe.Add(a, uint32(b))) = w + E
	cV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	d = cV
	c = cW
G:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	if cX == 0 {
		goto d
	}
	if uint32(d) < 4 {
		goto P
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if cY&-2139062144 != 0 {
		goto e
	}
	a5 = (c + 3) & -4
	if a5 == c {
		goto Q
	}
	ag = a5 - c
R:
	ah = d + -4
	if uint32(ah) <= uint32(ag) {
		goto S
	}
	ai = ag
T:
	cZ = *(*int32)(unsafe.Add(a, uint32(c+ai)))
	if cZ&-2139062144 != 0 {
		goto e
	}
	a6 = ai + 4
	if uint32(a6) < uint32(ah) {
		ai = a6
		goto T
	}
S:
	c0 = *(*int32)(unsafe.Add(a, uint32(c+ah)))
	if c0&-2139062144 == 0 {
		goto d
	}
e:
	y = Fn12723(m, 72)
	a = m.M
	if y == 0 {
		goto U
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ba {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ba + 1
V:
	bb = -1
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = bb
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = 2147483682
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto g
H:
	j = w
	p = aM
W:
	D = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if D <= -1 {
		goto X
	}
	e = j + 1
	g = D & 255
l:
	r = e - j + p
	if uint32(g+-9) < 5 {
		goto i
	}
	if g == 32 {
		goto i
	}
	if uint32(g) < 133 {
		k = e
		l = r
		n = p
		goto b
	}
	aP = int32(uint32(g) >> 8)
	switch aP + -22 {
	case 0:
		goto Y
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		k = e
		l = r
		n = p
		goto b
	case 10:
		goto Z
	case 26:
		goto aa
	default:
	}
	if aP != 0 {
		k = e
		l = r
		n = p
		goto b
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(g&255)+uint32(_consts[209]))))
	if cQ&1 == 0 {
		k = e
		l = r
		n = p
		goto b
	}
i:
	if e != ac {
		j = e
		p = r
		goto W
	}
	aQ = 0
	P = aQ
	E = aQ
	goto k
X:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	aN = cN & 63
	ad = D & 31
	if !(4294967263 < uint32(D)) {
		e = j + 2
		g = ad<<6 | aN
		goto l
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	aO = aN<<6 | cO&63
	if !(4294967280 <= uint32(D)) {
		e = j + 3
		g = aO | ad<<12
		goto l
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	e = j + 4
	g = aO<<6 | cP&63 | ad<<18&1835008
	goto l
Z:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(g&255)+uint32(_consts[209]))))
	if cR&2 == 0 {
		k = e
		l = r
		n = p
		goto b
	}
	goto i
aa:
	if g != 12288 {
		k = e
		l = r
		n = p
		goto b
	}
	goto i
Y:
	if g != 5760 {
		k = e
		l = r
		n = p
		goto b
	}
	goto i
ab:
	P = l - k + x
	E = n
	goto k
K:
	aW = x + -3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aY = base.I32_extend8_s(aX)
	if aY < -64 {
		goto ac
	}
	a0 = aW
	a1 = aX & 15
ad:
	a2 = a0
	a3 = a1<<6 | aV&63
	goto L
ac:
	aZ = x + -4
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a0 = aZ
	a1 = cS&7<<6 | aY&63
	goto ad
c:
	goto ab
N:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(q&255)+uint32(_consts[209]))))
	if cT&2 != 0 {
		goto h
	}
	goto c
O:
	if q == 12288 {
		goto h
	}
	goto c
M:
	if q == 5760 {
		goto h
	}
	goto c
d:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bc|bd == 0 {
		goto m
	}
	if uint32(d) < 16 {
		goto ae
	}
	be = 0
	bf = 3
	Q = (c + bf) & -4
	aj = c - Q
	ak = d + aj
	al = ak & bf
	if c == Q {
		br = be
		goto af
	}
	bg = 0
	if 4294967292 < uint32(aj) {
		bk = bg
		bl = bg
		goto ag
	}
	bh = 0
	bi = bh
	am = bh
ah:
	R = c + am
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	S = -65
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(R+1))))
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(R+2))))
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(R+3))))
	bj = bi + base.B2i32(S < c4) + base.B2i32(S < c5) + base.B2i32(S < c6) + base.B2i32(S < c7)
	an = am + 4
	if an != 0 {
		bi = bj
		am = an
		goto ah
	}
	bk = bj
	bl = an
ag:
	bm = bk
	bn = aj
	ao = c + bl
ai:
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	bo = bm + base.B2i32(-65 < c8)
	bp = 1
	bq = bn + bp
	if bq != 0 {
		bm = bo
		bn = bq
		ao = ao + bp
		goto ai
	}
	br = bo
af:
	if al == 0 {
		T = be
		goto n
	}
	ap = Q + ak&2147483644
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	bs = base.B2i32(-65 < c9)
	if al == 1 {
		T = bs
		goto n
	}
	da = int32(*(*int8)(unsafe.Add(a, uint32(ap)+1)))
	bt = bs + base.B2i32(-65 < da)
	if al == 2 {
		T = bt
		goto n
	}
	db = int32(*(*int8)(unsafe.Add(a, uint32(ap)+2)))
	T = bt + base.B2i32(-65 < db)
n:
	F = Q
	aq = T + br
	G = int32(uint32(ak) >> 2)
aj:
	if G == 0 {
		bL = aq
		goto ak
	}
	bu = 192
	if uint32(G) < uint32(bu) {
		goto al
	}
	H = bu
am:
	ar = H & 3
	bv = H << 2
	bw = bv & 1008
	if bw != 0 {
		goto an
	}
	as = 0
ao:
	bE = 16711935
	bF = int32(uint32((int32(uint32(as)>>8)&bE+as&bE)*65537)>>16) + aq
	if ar == 0 {
		F = F + bv
		aq = bF
		G = G - H
		goto aj
	}
	at = F + H&252<<2
	bG = *(*int32)(unsafe.Add(a, uint32(at)))
	bH = (int32(uint32(bG^-1)>>7) | int32(uint32(bG)>>6)) & 16843009
	if ar == 1 {
		Y = bH
		goto s
	}
	bI = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bJ = (int32(uint32(bI^-1)>>7)|int32(uint32(bI)>>6))&16843009 + bH
	if ar == 2 {
		Y = bJ
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(at)+8))
	Y = (int32(uint32(bK^-1)>>7)|int32(uint32(bK)>>6))&16843009 + bJ
s:
	bL = int32(uint32((int32(uint32(Y)>>8)&459007+Y&16711935)*65537)>>16) + bF
ak:
	I = bL
o:
	if bd == 0 {
		goto ap
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(I) < uint32(bW) {
		goto aq
	}
ap:
	if bc == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(I) <= uint32(bX) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 2147483680
	J = b + 64
	dh = m.G0
	s = dh - 48
	m.G0 = s
	h = Fn12722(m, 72)
	a = m.M
	if h == 0 {
		goto ar
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < bY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bY + 1
as:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	bZ = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	dS = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dS
	cy = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(J)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = cC
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = cC
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = cB
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = cA
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = cz
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = s + 48
	goto g
P:
	if d == 0 {
		goto d
	}
	a7 = d + -1
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(c+a7))))
	if c1 < 0 {
		goto e
	}
	if a7 == 0 {
		goto d
	}
	a8 = d + -2
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(c+a8))))
	if c2 < 0 {
		goto e
	}
	if a8 == 0 {
		goto d
	}
	a9 = d + -3
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(c+a9))))
	if c3 < 0 {
		goto e
	}
	if a9 == 0 {
		goto d
	}
	goto e
Q:
	ag = 4
	goto R
U:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if di == -1 {
		goto t
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10379(m, b+24, dj, dk, c, d)
	a = m.M
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if dl == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dT = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = d0
	dm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dm
	goto g
ae:
	if d != 0 {
		goto au
	}
	I = 0
	goto o
al:
	H = G
	goto am
an:
	z = F
	bx = 0
av:
	by = *(*int32)(unsafe.Add(a, uint32(z+12)))
	U = -1
	V = 7
	W = 6
	X = 16843009
	bz = *(*int32)(unsafe.Add(a, uint32(z+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	bC = (int32(uint32(by^U)>>(uint(V)%32))|int32(uint32(by)>>(uint(W)%32)))&X + ((int32(uint32(bz^U)>>(uint(V)%32))|int32(uint32(bz)>>(uint(W)%32)))&X + ((int32(uint32(bA^U)>>(uint(V)%32))|int32(uint32(bA)>>(uint(W)%32)))&X + ((int32(uint32(bB^U)>>(uint(V)%32))|int32(uint32(bB)>>(uint(W)%32)))&X + bx)))
	bD = z + 16
	if bD != F+bw {
		z = bD
		bx = bC
		goto av
	}
	as = bC
	goto ao
au:
	bM = d & 3
	bN = 0
	if uint32(d) < 4 {
		bQ = bN
		bR = bN
		goto aw
	}
	bO = 0
	bP = bO
	au = bO
ax:
	Z = c + au
	dc = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	aa = -65
	dd = int32(*(*int8)(unsafe.Add(a, uint32(Z+1))))
	de = int32(*(*int8)(unsafe.Add(a, uint32(Z+2))))
	df = int32(*(*int8)(unsafe.Add(a, uint32(Z+3))))
	av = bP + base.B2i32(aa < dc) + base.B2i32(aa < dd) + base.B2i32(aa < de) + base.B2i32(aa < df)
	aw = au + 4
	if d&12 != aw {
		bP = av
		au = aw
		goto ax
	}
	if bM == 0 {
		I = av
		goto o
	}
	bQ = av
	bR = aw
aw:
	bS = bQ
	ax = c + bR
	bT = bM
ay:
	dg = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	bU = bS + base.B2i32(-65 < dg)
	bV = bT + -1
	if bV != 0 {
		bS = bU
		ax = ax + 1
		bT = bV
		goto ay
	}
	I = bU
	goto o
aq:
	u = Fn12723(m, 72)
	a = m.M
	if u == 0 {
		goto az
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < b0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b0 + 1
aA:
	b1 = -1
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = b1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = bW
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 2147483679
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto g
ar:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	if dq != 0 {
		goto aB
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	if dr != 0 {
		goto aC
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if aL != 0 {
		goto aD
	}
	aA = b + 12
	A = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aA)))
	if ds != -2 {
		goto aE
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= b6 {
		aB = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b6 + 1
	b9 = A
aF:
	C = b9
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	cp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < cp {
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = cq
	if cq != 0 {
		goto f
	}
	goto D
at:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if dn != 0 {
		goto t
	}
	ay = b + 64 | 4
	do = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if v != 0 {
		goto aG
	}
	az = 1
u:
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ay))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -2147483615
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	K = b + 64
	dp = m.G0
	t = dp - 48
	m.G0 = t
	i = Fn12722(m, 72)
	a = m.M
	if i == b2 {
		goto aH
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < b3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	b4 = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	d1 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = d1
	cD = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(K)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = cH
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = cH
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = cG
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = cF
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = cE
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = b4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = t + 48
	goto g
aJ:
	Fn8633(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ab = Fn12722(m, v)
	a = m.M
	if ab == 0 {
		goto aJ
	}
	if v == 0 {
		az = ab
		goto u
	}
	base.MemoryCopy(m, ab, do, v)
	az = ab
	goto u
aH:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if b5&255 == 0 {
		goto aK
	}
	cn = Fn3049(m, c, d)
	a = m.M
	if cn != 0 {
		co = cn
		goto v
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn10380(m, b+64, c, d)
	a = m.M
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dK&255 == 0 {
		goto aL
	}
	cm = Fn3049(m, aE, cl)
	a = m.M
	if cm != 0 {
		aF = cm
		goto w
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn9402(m, b+64, c, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if du == 0 {
		goto aM
	}
	if -1 < B {
		goto aN
	}
	dv = 0
	dw = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, dw, 16907809)
	a = m.M
	N = dv
q:
	if N != 0 {
		aD = N
		goto x
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b9 = aB
	goto aF
aE:
	b7 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if b5&255 == 0 {
		goto aO
	}
	b8 = Fn3049(m, A, b7)
	a = m.M
	if b8 != 0 {
		aB = b8
		goto p
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	dt = Fn10346(m, A, b7)
	a = m.M
	aB = dt
	goto p
x:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dJ == 0 {
		C = aD
		goto j
	}
	Fn12726(m, L)
	a = m.M
	C = aD
	goto j
aM:
	if uint32(B+-2) < 62 {
		goto aP
	}
	cb = Fn3049(m, L, B)
	a = m.M
	if cb != 0 {
		ck = cb
		goto y
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	if L != 0 {
		ca = 0
		dx = Fn3050(m, L, B, 1, ca, ca)
		a = m.M
		N = dx
		goto q
	}
	if B == 0 {
		N = 20275416
		goto q
	}
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, dz, 16907861)
	a = m.M
	N = dy
	goto q
aQ:
	aD = ck
	goto x
aR:
	Fn8571(m, 8, 40)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	goto aQ
aP:
	dA = 0
	cc = *(*int32)(unsafe.Add(a, _consts[210]))
	*(*int32)(unsafe.Add(a, _consts[210])) = dA
	if cc != 0 {
		o = cc
		goto a
	}
	dB = 0
	cd = *(*int32)(unsafe.Add(a, _consts[211]))
	*(*int32)(unsafe.Add(a, _consts[211])) = dB
	if cd != 0 {
		o = cd
		goto a
	}
	dC = 0
	ce = *(*int32)(unsafe.Add(a, _consts[212]))
	*(*int32)(unsafe.Add(a, _consts[212])) = dC
	if ce != 0 {
		o = ce
		goto a
	}
	dD = 0
	cf = *(*int32)(unsafe.Add(a, _consts[213]))
	*(*int32)(unsafe.Add(a, _consts[213])) = dD
	if cf != 0 {
		o = cf
		goto a
	}
	dE = 0
	cg = *(*int32)(unsafe.Add(a, _consts[214]))
	*(*int32)(unsafe.Add(a, _consts[214])) = dE
	if cg != 0 {
		o = cg
		goto a
	}
	dF = 0
	ch = *(*int32)(unsafe.Add(a, _consts[215]))
	*(*int32)(unsafe.Add(a, _consts[215])) = dF
	if ch != 0 {
		o = ch
		goto a
	}
	dG = 0
	ci = *(*int32)(unsafe.Add(a, _consts[216]))
	*(*int32)(unsafe.Add(a, _consts[216])) = dG
	if ci != 0 {
		o = ci
		goto a
	}
	dH = 0
	cj = *(*int32)(unsafe.Add(a, _consts[217]))
	*(*int32)(unsafe.Add(a, _consts[217])) = dH
	if cj != 0 {
		o = cj
		goto a
	}
	aC = Fn12722(m, 40)
	a = m.M
	if aC == 0 {
		goto aR
	}
	Fn11346(m, aC)
	a = m.M
	o = aC
a:
	dI = Fn11347(m, o, L, B, 0)
	a = m.M
	Fn11297(m, o)
	a = m.M
	ck = dI
	goto y
aS:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dM == 0 {
		C = aF
		goto j
	}
	Fn12726(m, aE)
	a = m.M
	C = aF
	goto j
w:
	goto aS
aL:
	dL = Fn10346(m, aE, cl)
	a = m.M
	aF = dL
	goto w
aT:
	C = co
	goto j
v:
	goto aT
aK:
	dN = Fn10346(m, c, d)
	a = m.M
	co = dN
	goto v
}
func Fn10869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aD, b, aE, G, H, aF, aG, aH, q, aI, i, aJ, s, z, e, I int32
	var J, d, K, L, aK, N, O, P, A, aL, Q, B, C, aM, g, R int32
	var S, aN, T, r, U, V, W, D, X, Y, Z, aa, aO, t, aP, aQ int32
	var ab, u, aR, aS, aT, aU, k, ac, ad, aV, aW, aX, aY, v, ae, aZ int32
	var af, c, a0, l, w, ag, x, ah, ai, aj, h, n, ak, a1, a2, a3 int32
	var a4, al, a5, o, am, a6, an, ao, ap, aq, a7, p, E, a8, j, a9 int32
	var y, F, f, ar, as, at, au, ba, bb, bc, av, aw int32
	var bd, ax, ay, az, aA, aB, be, bf, bg, aC, bh, bi, bj, bk, bl, bm int64
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz int64
	_ = aK
	aD = m.G0
	b = aD - 160
	m.G0 = b
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if G == 2 {
		goto k
	}
	H = G
l:
	if H&1 == 0 {
		goto m
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	if aF&255 == 0 {
		goto n
	}
m:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 254 <= uint32((aG+-1)&255) {
		goto o
	}
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(aH)
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if aI != 0 {
		goto p
	}
b:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aa {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aa + 1
q:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	t = Fn862(m, aO, l3)
	a = m.M
	if t == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	ah = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
	if aj != 0 {
		goto c
	}
	Fn2144(m, l3)
	a = m.M
c:
	if t != 0 {
		goto t
	}
	h = b + 72
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
u:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if a1 == 3 {
		goto v
	}
	a2 = Fn8991(m, h)
	a = m.M
	al = a2
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	o = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
x:
	a6 = Fn4118(m, o, n)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto d
	}
	Fn2144(m, o)
	a = m.M
d:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto e
	}
	Fn2144(m, n)
	a = m.M
e:
	if a6 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bs = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bz
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a7
a:
	m.G0 = b + 160
	return
z:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8571(m, 1, j)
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
C:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8571(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if l2 != 1 {
		goto E
	}
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto B
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	L = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bd
	aK = 0
	ax = *(*int64)(unsafe.Add(a, _consts[195]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[196]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[197]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[198]))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, _consts[199]))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn9637(m, b+24)
	a = m.M
	goto b
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i != 0 {
		goto G
	}
	z = 1
f:
	e = Fn12723(m, 72)
	a = m.M
	if e == 0 {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = I + 1
H:
	J = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
k:
	H = aE
	goto l
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = Fn12723(m, i)
	a = m.M
	if s == 0 {
		goto D
	}
	if i == 0 {
		z = s
		goto f
	}
	base.MemoryCopy(m, s, aJ, i)
	z = s
	goto f
E:
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = N + 1
I:
	Fn9641(m, b+64, l3)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == -1 {
		goto J
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bg
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	T = aL
	r = P
	U = O
K:
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = W
	if W != 0 {
		goto g
	}
	Fn2144(m, l3)
	a = m.M
g:
	if A != -1 {
		goto L
	}
	if r == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= X {
		Z = D
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if Y == 0 {
		goto b
	}
	Z = Y
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	goto a
J:
	Q = Fn10597(m, q+64, P, O)
	a = m.M
	if Q == 0 {
		goto N
	}
	B = *(*int32)(unsafe.Add(a, uint32(Q)))
	C = *(*int32)(unsafe.Add(a, uint32(q)+120))
	if uint32(B) < uint32(C) {
		goto O
	}
	aM = m.G0
	g = aM - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	aC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aC | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aC | base.I64_extend_i32_u(g+12)
	Fn8594(m, 16778292, g+16, 19575956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aN = *(*int32)(unsafe.Add(a, uint32(q)+116))
	T = q
	r = aN + B<<2
	U = C
	goto K
N:
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	if S != 0 {
		goto b
	}
	Fn2144(m, l3)
	a = m.M
	goto b
L:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	goto a
r:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = aQ + 88
	u = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP
	if u == 0 {
		goto P
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aS = *(*int32)(unsafe.Add(a, _consts[133]))
	if aS == 2 {
		goto Q
	}
	aT = 0
	aU = m.G0
	k = aU - 16
	m.G0 = k
	ac = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, _consts[121])) = aT
	ad = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 159
	aV = *(*int32)(unsafe.Add(a, _consts[133]))
	if aV != 2 {
		goto R
	}
	Fn4273(m, ad)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = ac
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if aX == aW {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = k + 16
Q:
	aY = *(*int32)(unsafe.Add(a, _consts[134]))
	if aR == aY {
		goto S
	}
	v = b + 120
	ae = 0
	aZ = m.G0
	af = 48
	c = aZ - af
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(ae)
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a0)
	Fn11411(m, c+36, c+47)
	a = m.M
	bk = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bn
	m.G0 = c + af
T:
	x = b + 120
	bo = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = br
	ah = 1
	goto s
S:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	l = b + 120
	w = Fn12722(m, 8)
	a = m.M
	if w != 0 {
		goto U
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn11406(m, k+4)
	a = m.M
	goto h
U:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(w))) = 19765396
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ag)
	goto T
y:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	E = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto V
	}
	F = 1
i:
	f = Fn12723(m, 72)
	a = m.M
	if f == 0 {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ar + 1
W:
	as = -1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = as
	at = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483613
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	if a8 == at {
		goto a
	}
	if E == 0 {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if au == 0 {
		goto Y
	}
	m.T0[au].(func(*base.Module, int32))(m, E)
	a = m.M
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ba == 0 {
		goto a
	}
	Fn12726(m, E)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto a
j:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a3 != 1 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if a4 != 0 {
		goto j
	}
	al = b + 96
	goto w
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = Fn12723(m, j)
	a = m.M
	if y == 0 {
		goto A
	}
	if j == 0 {
		F = y
		goto i
	}
	base.MemoryCopy(m, y, a9, j)
	F = y
	goto i
X:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[121]))
	if !(bb < bc) {
		Fn8601(m, p)
		a = m.M
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto a
	}
	Fn2144(m, p)
	a = m.M
	goto a
}
func Fn11425(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	var u, y, f, h, ag, z, ah, q, cn, ai, aj, ak, r, al, P, Q int32
	var A, am, co, i, cp, g, s, an, v, R, S, ao, ap, aq, ar, as int32
	var T, U, at, au, av, cq, aw, cr, ax, b, ay, az, V, aA, W, X int32
	var aB, aC, cs, B, aD, C, D, E, ct, aE, aF, d, aG, Y, Z, aH int32
	var aa, aI, aJ, aK, aL, aM, j, aN, ab, cu, aO, e, aP, cv, aQ, cw int32
	var aR, c, aS, ac, w, aT, ad, ae, aU, aV, cx, x, aW, cy, aX, aY int32
	var n, t, cz, cA, cB, aZ, cC, cD, a0, cE, cF, a1, cG, cH, a2, cI int32
	var cJ, a3, cK, a4, cL, cM, a5, a6, cN, cO, k, cP, cQ, l, cR int32
	var a7, cS, af, cT, a8, a9, F, ba, cU, bb, cV, cW, cX, cY, bc, bd int64
	var G, be, bf, H, bg, o, bh, bi, I, bj, bk, bl, bm, J, bn, bo int64
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int64
	var cZ, bF, c0, bG, bH, c1, c2, c3, c4, bI, bJ, bK, bL, bM, bN, bO int64
	var c5, bP, c6, bQ, c7, c8, c9, da, bR, bS, K, bT, bU, L, bV, p int64
	var bW, bX, N, bY, bZ, b0, b1, O, b2, b3, b4, b5, b6, b7, b8, b9 int64
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, db, ck, dc, cl, cm, dd int64
	var de, df, dg int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = u + 1
	if y == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = f + 1
	ag = int32(uint32(h) >> 3)
	if uint32(f) < 8 {
		goto h
	}
	z = ag * 7
i:
	if uint32(y) <= uint32(int32(uint32(z)>>1)) {
		goto j
	}
	ah = z + 1
	if uint32(ah) < uint32(y) {
		goto k
	}
	q = ah
l:
	if uint32(q) < 15 {
		goto m
	}
	if 536870911 < uint32(q) {
		goto n
	}
	cn = base.I32_div_u_s(q<<3, int32(7))
	r = int32(1) << (uint(32-base.I32_clz(cn+-1)) % 32)
o:
	a7 = base.I64_extend_i32_u(r) * 28
	if base.I32_wrap_i64(int64(uint64(a7)>>32)) != 0 {
		goto a
	}
	al = base.I32_wrap_i64(a7)
	if 4294967288 < uint32(al) {
		goto a
	}
	P = (al + 4) & -8
	Q = r + 8
	A = P + Q
	if uint32(A) < uint32(P) {
		goto a
	}
	if 2147483640 < uint32(A) {
		goto a
	}
	am = Fn12723(m, A)
	a = m.M
	if am != 0 {
		goto p
	}
	Fn11121(m, A, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	cQ = m.G0
	l = cQ - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19643026
	cR = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(cR)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn11145(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cO = m.G0
	k = cO - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19643026
	cP = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(cP)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return -1
j:
	if h == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = 0
	Y = ag + base.B2i32(h&7 != aG)
	if Y == 1 {
		aL = aG
		goto q
	}
	Z = 0
	aH = Y & 1073741822
r:
	aa = d + Z
	bI = *(*int64)(unsafe.Add(a, uint32(aa)))
	bJ = -1
	bK = 7
	bL = 72340172838076673
	bM = 9187201950435737471
	*(*int64)(unsafe.Add(a, uint32(aa))) = int64(uint64(bI^bJ)>>(uint(bK)%64))&bL + (bI | bM)
	aI = aa + 8
	bN = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = int64(uint64(bN^bJ)>>(uint(bK)%64))&bL + (bN | bM)
	aJ = Z + 16
	aK = aH + -2
	if aK != 0 {
		Z = aJ
		aH = aK
		goto r
	}
	if Y&1 == 0 {
		goto s
	}
	aL = aJ
q:
	aM = d + aL
	bO = *(*int64)(unsafe.Add(a, uint32(aM)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = int64(uint64(bO^-1)>>7)&72340172838076673 + (bO | 9187201950435737471)
s:
	if uint32(h) < 8 {
		goto t
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d+h))) = c5
e:
	j = 0
u:
	aN = j + 1
	ab = d + j
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if cu != 128 {
		goto c
	}
	aO = -28
	e = d + aN*aO
	aP = d + (0-j)*28
v:
	cv = *(*int32)(unsafe.Add(a, uint32(aP+aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+-24)))
	bP = 0
	cw = m.G0
	aR = 80
	c = cw - aR
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bP
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bP
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l2 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l2 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l1 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l1 ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aQ
	aS = c + 8
	Fn11427(m, aS, c+76, 4)
	a = m.M
	Fn11427(m, aS, cv, aQ)
	a = m.M
	c6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	c7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+64)))
	c8 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	da = *(*int64)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + aR
	bR = c8 | c7<<56
	bS = c9 ^ bR
	K = 16
	bT = bS + da
	bU = base.I64_rotl(bS, K) ^ bT
	L = 21
	bV = bQ + c6
	p = 32
	bW = bU + base.I64_rotl(bV, p)
	bX = base.I64_rotl(bU, L) ^ bW
	N = 13
	bY = base.I64_rotl(bQ, N) ^ bV
	bZ = bT + bY
	b0 = bX + (base.I64_rotl(bZ, p) ^ 255)
	b1 = base.I64_rotl(bX, K) ^ b0
	O = 17
	b2 = bZ ^ base.I64_rotl(bY, O)
	b3 = bW ^ bR + b2
	b4 = b1 + base.I64_rotl(b3, p)
	b5 = base.I64_rotl(b1, L) ^ b4
	b6 = b3 ^ base.I64_rotl(b2, N)
	b7 = b6 + b0
	b8 = b5 + base.I64_rotl(b7, p)
	b9 = base.I64_rotl(b5, K) ^ b8
	ca = b7 ^ base.I64_rotl(b6, O)
	cb = ca + b4
	cc = b9 + base.I64_rotl(cb, p)
	cd = base.I64_rotl(b9, L) ^ cc
	ce = base.I64_rotl(ca, N) ^ cb
	cf = ce + b8
	cg = cd + base.I64_rotl(cf, p)
	ch = base.I64_rotl(ce, O) ^ cf
	ci = base.I64_rotl(ch, N) ^ (ch + cc)
	cj = ci + cg
	ac = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(cd, K)^cg, L) ^ base.I64_rotl(ci, O) ^ base.I64_rotl(cj, p) ^ cj)
	w = f & ac
	db = *(*int64)(unsafe.Add(a, uint32(d+w)))
	ck = db & -9187201950435737472
	if ck != 0 {
		cm = ck
		aU = w
		goto w
	}
	aT = w
	ad = 8
x:
	ae = (aT + ad) & f
	dc = *(*int64)(unsafe.Add(a, uint32(d+ae)))
	cl = dc & -9187201950435737472
	if cl == 0 {
		aT = ae
		ad = ad + 8
		goto x
	}
	cm = cl
	aU = ae
w:
	aV = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(cm)))>>3) + aU) & f
	cx = int32(*(*int8)(unsafe.Add(a, uint32(d+aV))))
	if cx < 0 {
		x = aV
		goto y
	}
	dd = *(*int64)(unsafe.Add(a, uint32(d)))
	x = int32(uint32(base.I32_wrap_i64(base.I64_ctz(dd&-9187201950435737472))) >> 3)
y:
	if uint32((x-w^(j-w))&f) < 8 {
		goto f
	}
	aW = d + x
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = int32(uint32(ac) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(d+(x+-8)&f+8))) = uint8(aX)
	aY = -28
	n = d + x*aY
	t = n + aY
	if cy == 255 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	*(*int32)(unsafe.Add(a, uint32(t))) = cz
	cB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aZ = n + -24
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cB
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a0 = n + -20
	cE = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(a0))) = cD
	cF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a1 = n + -16
	cG = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(a1))) = cF
	cH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = n + -12
	cI = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cI
	*(*int32)(unsafe.Add(a, uint32(a2))) = cH
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a3 = n + -8
	cK = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = cK
	*(*int32)(unsafe.Add(a, uint32(a3))) = cJ
	a4 = n + -4
	cL = *(*int32)(unsafe.Add(a, uint32(a4)))
	cM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cM
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cL
	goto v
h:
	z = f
	goto i
p:
	g = am + P
	if Q == 0 {
		goto A
	}
	base.MemoryFill(m, g, int32(255), Q)
A:
	s = r + -1
	if uint32(r) < 9 {
		goto B
	}
	an = int32(uint32(r)>>3) * 7
C:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		goto D
	}
	cS = *(*int64)(unsafe.Add(a, uint32(v)))
	R = 0
	S = v
	af = (cS ^ -1) & -9187201950435737472
	ao = u
E:
	if af != 0 {
		U = R
		at = S
		F = af
		goto F
	}
	ap = R
	aq = S
G:
	ar = 8
	as = ap + ar
	T = aq + ar
	cT = *(*int64)(unsafe.Add(a, uint32(T)))
	a8 = -9187201950435737472
	a9 = cT & a8
	if a9 == a8 {
		ap = as
		aq = T
		goto G
	}
	U = as
	at = T
	F = a9 ^ -9187201950435737472
F:
	au = int32(uint32(base.I32_wrap_i64(base.I64_ctz(F)))>>3) + U
	av = v + (0-au)*28
	cq = *(*int32)(unsafe.Add(a, uint32(av+-28)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+-24)))
	ba = 0
	cr = m.G0
	ax = 80
	b = cr - ax
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l2 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l2 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l1 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l1 ^ 8317987319222330741
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	ay = b + 8
	Fn11427(m, ay, b+76, 4)
	a = m.M
	Fn11427(m, ay, cq, aw)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m.G0 = b + ax
	bc = cW | cV<<56
	bd = cX ^ bc
	G = 16
	be = bd + cY
	bf = base.I64_rotl(bd, G) ^ be
	H = 21
	bg = bb + cU
	o = 32
	bh = bf + base.I64_rotl(bg, o)
	bi = base.I64_rotl(bf, H) ^ bh
	I = 13
	bj = base.I64_rotl(bb, I) ^ bg
	bk = be + bj
	bl = bi + (base.I64_rotl(bk, o) ^ 255)
	bm = base.I64_rotl(bi, G) ^ bl
	J = 17
	bn = bk ^ base.I64_rotl(bj, J)
	bo = bh ^ bc + bn
	bp = bm + base.I64_rotl(bo, o)
	bq = base.I64_rotl(bm, H) ^ bp
	br = bo ^ base.I64_rotl(bn, I)
	bs = br + bl
	bt = bq + base.I64_rotl(bs, o)
	bu = base.I64_rotl(bq, G) ^ bt
	bv = bs ^ base.I64_rotl(br, J)
	bw = bv + bp
	bx = bu + base.I64_rotl(bw, o)
	by = base.I64_rotl(bu, H) ^ bx
	bz = base.I64_rotl(bv, I) ^ bw
	bA = bz + bt
	bB = by + base.I64_rotl(bA, o)
	bC = base.I64_rotl(bz, J) ^ bA
	bD = base.I64_rotl(bC, I) ^ (bC + bx)
	bE = bD + bB
	az = base.I32_wrap_i64(base.I64_rotl(base.I64_rotl(by, G)^bB, H) ^ base.I64_rotl(bD, J) ^ base.I64_rotl(bE, o) ^ bE)
	V = s & az
	cZ = *(*int64)(unsafe.Add(a, uint32(g+V)))
	bF = cZ & -9187201950435737472
	if bF != 0 {
		aB = V
		bH = bF
		goto H
	}
	aA = V
	W = 8
I:
	X = (aA + W) & s
	c0 = *(*int64)(unsafe.Add(a, uint32(g+X)))
	bG = c0 & -9187201950435737472
	if bG == 0 {
		aA = X
		W = W + 8
		goto I
	}
	aB = X
	bH = bG
H:
	aC = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(bH)))>>3) + aB) & s
	cs = int32(*(*int8)(unsafe.Add(a, uint32(g+aC))))
	if cs < 0 {
		B = aC
		goto J
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(g)))
	B = int32(uint32(base.I32_wrap_i64(base.I64_ctz(c1&-9187201950435737472))) >> 3)
J:
	aD = int32(uint32(az) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(g+B))) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(g+(B+-8)&s+8))) = uint8(aD)
	C = -28
	D = g + B*C + C
	E = v + au*C + C
	ct = *(*int32)(unsafe.Add(a, uint32(E)+24))
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = ct
	c2 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(D))) = c4
	aE = ao + -1
	if aE != 0 {
		R = U
		S = at
		af = (F + -1) & F
		ao = aE
		goto E
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an - u
	if f == 0 {
		goto b
	}
	aF = (h*28 + 4) & -8
	if f+aF == -9 {
		goto b
	}
	Fn12726(m, v-aF)
	a = m.M
	return -1
n:
	co = m.G0
	i = co - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19643026
	cp = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(cp)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19643056
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn11145(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ai = 4
	aj = 8
	if uint32(q) < uint32(ai) {
		goto K
	}
	ak = q&aj + aj
L:
	r = ak
	goto o
k:
	q = y
	goto l
K:
	ak = ai
	goto L
B:
	an = s
	goto C
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z - u
	goto b
t:
	if h == 0 {
		goto e
	}
	base.MemoryCopy(m, d+8, d, h)
	goto e
c:
	if j != f {
		j = aN
		goto u
	}
	goto d
z:
	a6 = 255
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(d+(j+-8)&f+8))) = uint8(a6)
	cN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = cN
	de = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(t))) = dg
	goto c
f:
	a5 = int32(uint32(ac) >> 25)
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(d+(j+-8)&f+8))) = uint8(a5)
	goto c
	goto f
}
func Fn11578(m *base.Module, l0 int32) {
	a := m.M
	var c, N, f, q, r, h, s, t, O, P, i, Q, R, S, T, U int32
	var d, j, u, V, W, X, Y, b, k, v, w, x, l, y, z, Z int32
	var n, A, aa, ab, ac, B, ad, C, D, e, o, E, ae, F, af, G int32
	var g, H, I, p, J, K, ag, L, ah int32
	Fn11653(m, l0)
	a = m.M
	c = l0 + 4
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch N {
	case 0:
		goto g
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
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if r == 0 {
		goto r
	}
	h = q
	s = r
s:
	Fn11578(m, h)
	a = m.M
	t = s + -1
	if t != 0 {
		h = h + 8
		s = t
		goto s
	}
r:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if O != 0 {
		Fn12726(m, q)
		a = m.M
	}
	Fn12726(m, f)
	a = m.M
	return
b:
	Fn12726(m, d)
	a = m.M
	return
e:
	ah = *(*int32)(unsafe.Add(a, uint32(d+L)))
	Fn12726(m, ah)
	a = m.M
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I == 0 {
		goto t
	}
	p = H
	J = I
u:
	Fn11578(m, p)
	a = m.M
	K = J + -1
	if K != 0 {
		p = p + 8
		J = K
		goto u
	}
t:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if ag != 0 {
		Fn12726(m, H)
		a = m.M
	}
	Fn12726(m, g)
	a = m.M
	return
p:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o < 0 {
		goto v
	}
	E = 1
w:
	switch E {
	case 0:
		goto c
	case 1:
		goto x
	default:
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ae == 0 {
		goto c
	}
	F = 8
y:
	af = *(*int32)(unsafe.Add(a, uint32(e+F)))
	Fn12726(m, af)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn11578(m, G)
	a = m.M
	Fn12726(m, G)
	a = m.M
	Fn12726(m, e)
	a = m.M
	return
o:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+36))
	Fn11578(m, D)
	a = m.M
	Fn12726(m, D)
	a = m.M
	Fn12726(m, C)
	a = m.M
	return
n:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11657(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == -1 {
		goto z
	}
	if 1114111 < uint32(k) {
		goto A
	}
	v = 2
B:
	switch v {
	case 0, 1, 2, 3, 5:
		goto a
	case 4:
		goto C
	case 6:
		goto D
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == 0 {
		goto E
	}
	l = w
	y = x
F:
	Fn12139(m, l)
	a = m.M
	z = y + -1
	if z != 0 {
		l = l + 88
		y = z
		goto F
	}
E:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z == 0 {
		goto a
	}
	Fn12725(m, w)
	a = m.M
	Fn12725(m, b)
	a = m.M
d:
	return
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12726(m, Y)
	a = m.M
	return
l:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j < 0 {
		goto G
	}
	u = 2
H:
	switch u {
	case 0:
		goto b
	case 1:
		goto I
	default:
	}
	if j != 0 {
		V = *(*int32)(unsafe.Add(a, uint32(d)+4))
		Fn12726(m, V)
		a = m.M
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W == 0 {
		goto b
	}
	L = 16
	goto e
k:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12726(m, U)
	a = m.M
	return
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12726(m, T)
	a = m.M
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12726(m, S)
	a = m.M
	return
h:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q != 0 {
		R = *(*int32)(unsafe.Add(a, uint32(i+4)))
		Fn12726(m, R)
		a = m.M
	}
	Fn12726(m, i)
	a = m.M
	return
g:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12726(m, P)
	a = m.M
	return
I:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X == 0 {
		goto b
	}
	L = 8
	goto e
G:
	u = j ^ -2147483648
	goto H
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b+4+B)))
	Fn12725(m, ad)
	a = m.M
	Fn12725(m, b)
	a = m.M
	goto d
a:
	Fn12725(m, b)
	a = m.M
	goto d
z:
	Fn12142(m, b+4)
	a = m.M
	Fn12142(m, b+8)
	a = m.M
	goto a
D:
	Fn12141(m, b+4)
	a = m.M
	Fn12725(m, b)
	a = m.M
	goto d
C:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n < 0 {
		goto J
	}
	A = 2
K:
	switch A {
	case 0:
		goto a
	case 1:
		goto L
	default:
	}
	if n == 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, aa)
	a = m.M
M:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ab == 0 {
		goto a
	}
	B = 16
	goto f
A:
	v = k + -1114112
	goto B
L:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac == 0 {
		goto a
	}
	B = 8
	goto f
J:
	A = n ^ -2147483648
	goto K
x:
	if o == 0 {
		goto c
	}
	F = 4
	goto y
v:
	E = o ^ -2147483648
	goto w
}
func Fn11653(m *base.Module, l0 int32) {
	a := m.M
	var a1, b, D, ae, a2, a3, af, a4, a5, ag, a6, ah, a7, t, k, l int32
	var ai, E, n, c, aj, ak, F, al, d, a8, am, a9, an, o, G, u int32
	var ba, f, H, ao, I, ap, bb, aq, J, K, bc, bd, be, bf, bg, bh int32
	var ar, p, v, L, as, at, N, au, O, av, P, aw, ax, ay, az, w int32
	var i, aA, Q, x, aB, aC, aD, aE, aF, aG, q, R, y, bi, g, S int32
	var aH, T, aI, bj, aJ, U, V, bk, bl, bm, bn, bo, bp, r, z, W int32
	var aK, aL, X, aM, Y, aN, Z, aO, aP, aQ, aR, A, j, aS, aa, B int32
	var aT, aU, aV, aW, aX, aY, s, C, aZ, e, h, ab, a0, bq, br int32
	var ac, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, ad, bC int64
	a1 = m.G0
	b = a1 - 32
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(D) < 8 {
		goto a
	}
	switch D + -8 {
	default:
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(a3) < 7 {
		goto a
	}
	t = ae
c:
	k = Fn12723(m, 8)
	a = m.M
	if k == 0 {
		goto j
	}
	l = Fn12723(m, 24)
	a = m.M
	if l == 0 {
		goto k
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(l))) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	E = ai
	n = k
l:
	c = E + -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	aj = c << 3
	ak = n + aj
	F = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if 8 <= uint32(F) {
		goto m
	}
	ab = c
	a0 = n
n:
	Fn11578(m, b+24)
	a = m.M
	if ab == 0 {
		goto o
	}
	E = ab
	n = a0
	goto l
a:
	m.G0 = b + 32
	return
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if a7 == 0 {
		goto a
	}
	t = ah
	goto c
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if a6 != 0 {
		t = ag
		goto c
	}
	goto a
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+44))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(a5) < 7 {
		goto a
	}
	t = af
	goto c
o:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bq == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn12726(m, br)
	a = m.M
	goto a
j:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11121(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	switch F + -8 {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	am = Fn12723(m, 24)
	a = m.M
	if am != 0 {
		s = am
		C = a8
		goto d
	}
	Fn11121(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	ab = e
	a0 = h
	goto n
d:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(s))) = ad
	bC = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(aZ+aj))) = bC
	e = E
	h = aZ
	goto b
r:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(q) <= uint32(al-c) {
		goto s
	}
	y = b + 12
	bi = m.G0
	g = bi - 16
	m.G0 = g
	S = q + c
	if uint32(q) <= uint32(S) {
		goto t
	}
	aH = 0
	Fn8633(m, aH, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(o) <= uint32(al-c) {
		goto u
	}
	u = b + 12
	ba = m.G0
	f = ba - 16
	m.G0 = f
	H = o + c
	if uint32(o) <= uint32(H) {
		goto v
	}
	ao = 0
	Fn8633(m, ao, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	an = Fn12723(m, 24)
	a = m.M
	if an != 0 {
		s = an
		C = a9
		goto d
	}
	Fn11121(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = 3
	as = o << (uint(L) % 32)
	at = as + -8
	N = (int32(uint32(at)>>(uint(L)%32)) + 1) & L
	if N != 0 {
		goto w
	}
	az = G
	w = v
x:
	if uint32(at) < 24 {
		e = w
		h = p
		goto b
	}
	i = az
	aA = w
	Q = w << 3
y:
	x = p + Q
	bt = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(x))) = bt
	aB = 8
	bu = *(*int64)(unsafe.Add(a, uint32(i+aB)))
	*(*int64)(unsafe.Add(a, uint32(x+aB))) = bu
	aC = 16
	bv = *(*int64)(unsafe.Add(a, uint32(i+aC)))
	*(*int64)(unsafe.Add(a, uint32(x+aC))) = bv
	aD = 24
	bw = *(*int64)(unsafe.Add(a, uint32(i+aD)))
	*(*int64)(unsafe.Add(a, uint32(x+aD))) = bw
	aE = 32
	aF = aA + 4
	aG = i + aE
	if aG != G+as {
		i = aG
		aA = aF
		Q = Q + aE
		goto y
	}
	e = aF
	h = p
	goto b
u:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o == 0 {
		e = c
		h = ar
		goto b
	}
	p = ar
	v = c
	goto e
z:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = bg
	v = bh
	goto e
v:
	I = 4
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aq = ap << 1
	if uint32(H) < uint32(aq) {
		goto A
	}
	J = H
B:
	if uint32(J) < uint32(I) {
		goto C
	}
	K = J
D:
	Fn12063(m, f+I, ap, bb, K, 4, 8)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bc != 1 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8633(m, bd, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	J = aq
	goto B
C:
	K = I
	goto D
E:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bf
	m.G0 = f + 16
	goto z
w:
	au = 3
	O = G
	av = N << (uint(au) % 32)
	P = p + v<<(uint(au)%32)
F:
	bs = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(P))) = bs
	aw = 8
	ax = O + aw
	ay = av + -8
	if ay != 0 {
		O = ax
		av = ay
		P = P + aw
		goto F
	}
	az = ax
	w = v + N
	goto x
f:
	W = 3
	aK = q << (uint(W) % 32)
	aL = aK + -8
	X = (int32(uint32(aL)>>(uint(W)%32)) + 1) & W
	if X != 0 {
		goto G
	}
	aR = R
	A = z
H:
	if uint32(aL) < 24 {
		e = A
		h = r
		goto b
	}
	j = aR
	aS = A
	aa = A << 3
I:
	B = r + aa
	by = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(B))) = by
	aT = 8
	bz = *(*int64)(unsafe.Add(a, uint32(j+aT)))
	*(*int64)(unsafe.Add(a, uint32(B+aT))) = bz
	aU = 16
	bA = *(*int64)(unsafe.Add(a, uint32(j+aU)))
	*(*int64)(unsafe.Add(a, uint32(B+aU))) = bA
	aV = 24
	bB = *(*int64)(unsafe.Add(a, uint32(j+aV)))
	*(*int64)(unsafe.Add(a, uint32(B+aV))) = bB
	aW = 32
	aX = aS + 4
	aY = j + aW
	if aY != R+aK {
		j = aY
		aS = aX
		aa = aa + aW
		goto I
	}
	e = aX
	h = r
	goto b
s:
	if q == 0 {
		e = c
		h = n
		goto b
	}
	r = n
	z = c
	goto f
J:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = bp
	z = bo
	goto f
t:
	T = 4
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	bj = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJ = aI << 1
	if uint32(S) < uint32(aJ) {
		goto K
	}
	U = S
L:
	if uint32(U) < uint32(T) {
		goto M
	}
	V = U
N:
	Fn12063(m, g+T, aI, bj, V, 4, 8)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bk != 1 {
		goto O
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, bl, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	U = aJ
	goto L
M:
	V = T
	goto N
O:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bn
	m.G0 = g + 16
	goto J
G:
	aM = 3
	Y = R
	aN = X << (uint(aM) % 32)
	Z = r + z<<(uint(aM)%32)
P:
	bx = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bx
	aO = 8
	aP = Y + aO
	aQ = aN + -8
	if aQ != 0 {
		Y = aP
		aN = aQ
		Z = Z + aO
		goto P
	}
	aR = aP
	A = z + X
	goto H
}
