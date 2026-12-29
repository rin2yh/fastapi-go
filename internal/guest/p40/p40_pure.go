//go:build !arm64 && !amd64

package p40

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p39"
	"unsafe"
)

func Fn122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bj, fl, s, fm, fn, bk, fo, bl, H, fp, h, ch, ci, cj, ck, au int32
	var cl, av, cm, aw, fq, fr, cn, co, fs, ft, cp, fu, fv, fw, fx, bm int32
	var cq, cr, bn, bo, cs, fy, fz, ct, cu, cv, fA, cw, I, fB, bp, bq int32
	var ax, fC, w, aj, ay, fD, fE, br, fF, bs, J, fG, d, cx, cy, i int32
	var cz, ak, az, fH, aA, fI, fJ, fK, fL, fM, fN, cA, fO, fP, fQ, cB int32
	var fR, fS, bt, cC, aB, cD, bu, fT, fU, fV, cE, al, cF, cG, cH, K int32
	var cI, cJ, fW, cK, cL, fX, fY, fZ, f0, f1, aC, cM, cN, cO, f2, cP int32
	var f3, f4, am, e, f5, f6, bv, f7, bw, L, f8, b, cQ, cR, cS, cT int32
	var cU, cV, aD, cW, aE, cX, aF, f9, ga, cY, cZ, gb, gc, c0, gd, ge int32
	var gf, gg, bx, c1, c2, by, bz, c3, gh, gi, c4, c5, c6, c7, c8, c9 int32
	var aG, da, aH, db, aI, gj, gk, dc, dd, gl, gm, de, gn, gp, gq, gr int32
	var bA, df, aJ, dg, gs, gt, dh, gu, di, N, gv, dj, bB, an, D, aK int32
	var gw, gx, bC, gy, bD, O, gz, f, dk, dl, j, dm, ao, aL, gA, aM int32
	var gB, gC, gD, gE, gF, gG, dn, gH, gI, gJ, do, gK, gL, bE, dp, aN int32
	var dq, bF, gM, gN, gO, dr, ap, ds, dt, du, P, dv, dw, gP, dx, dy int32
	var gQ, gR, gS, gT, gU, aO, dz, dA, dB, gV, dC, gW, gX, c, bG, gY int32
	var t, gZ, g0, bH, g1, bI, Q, g2, k, dD, dE, dF, dG, aP, dH, aQ int32
	var dI, aR, g3, R, g4, dJ, g5, g6, dK, g7, g8, g9, ha, bJ, dL, dM int32
	var bK, bL, dN, hb, bM, hc, dO, dP, x, hd, he, bN, hf, bO, S, hg int32
	var l, dQ, dR, dS, dT, dU, aS, aT, dV, aU, hh, T, hi, dW, hj, hk int32
	var dX, hl, hm, hn, ho, bP, dY, dZ, aV, hp, d0, hq, d1, y, hr, hs int32
	var bQ, ht, bR, U, hu, n, d2, d3, d4, d5, aW, d6, aX, d7, aY, hv int32
	var V, hw, d8, hx, hy, d9, hz, hA, hB, hC, bS, ea, eb, bT, bU, ec int32
	var hD, bV, hE, ed, aq, E, aZ, hF, hG, bW, hH, bX, W, hI, g, ee int32
	var ef, eg, o, ar, a0, hJ, a1, hK, hL, hM, hN, hO, hP, eh, hQ, hR int32
	var hS, ei, hT, hU, bY, ej, a2, ek, bZ, hV, hW, hX, el, as, em, en int32
	var X, eo, ep, eq, hY, er, es, hZ, h0, h1, h2, h3, a3, et, eu, ev int32
	var h4, ew, h5, h6, b0, F, b1, h7, u, h8, h9, b2, ia, b3, Y, ib int32
	var p, ex, ey, ez, eA, eB, a4, a5, eC, a6, ic, Z, id, eD, ie, ig int32
	var eE, ih, ii, ij, ik, b4, eF, eG, a7, il, eH, im, eI, in, eJ, aa int32
	var io, eK, ab, at, z, A, ip, b5, B, iq, ir, b6, is, b7, ac, it int32
	var q, eL, eM, eN, eO, a8, eP, a9, eQ, ba, iu, iv, eR, eS, iw, ix int32
	var eT, iy, iz, iA, iB, b8, eU, eV, bb, iC, iD, eW, eX, iE, eY, ad int32
	var iF, b9, bc, ca, C, iG, iH, cb, iI, cc, ae, iJ, r, eZ, e0, e1 int32
	var e2, e3, bd, be, e4, bf, iK, af, iL, e5, iM, iN, e6, iO, iP, iQ int32
	var iR, cd, e7, e8, bg, iS, e9, iT, fa, fb, fc, iU, fd, ag, iV, ce int32
	var bh, iW, fe, ah, iX, cf, ff, iY, fg, ai, iZ, cg, G, bi, i0, fh int32
	var fi, fj, fk, i1, v int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fn, fo, fp, fB, fE, fF, fG, f6, f7, f8, gv, gx, gy, gz, g0, g1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g2, he, hf, hg, hs, ht, hu, hG, hH, hI, h9, ia, ib, io, ir, is
	_, _, _, _, _, _, _, _ = it, iF, iH, iI, iJ, iV, iX, iZ
	if l1 != 0 {
		am = l1
		goto e
	}
	if l2 == 0 {
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bj != 0 {
		goto K
	}
	s = 0
L:
	fm = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(s) < 1073741825 {
		goto M
	}
	fn = Fn4137(m)
	a = m.M
	h = 0
g:
	if s < 1 {
		goto u
	}
	if h == 0 {
		goto u
	}
	ch = s & 3
	ci = 4
	cj = *(*int32)(unsafe.Add(a, uint32(bj+ci)))
	if uint32(s) < uint32(ci) {
		cq = 0
		goto N
	}
	ck = 0
	au = ck
	cl = ck
O:
	av = h + au
	cm = 8
	aw = cj + au
	fq = *(*int32)(unsafe.Add(a, uint32(aw)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(av+cm))) = fr
	cn = 12
	co = 4
	fs = *(*int32)(unsafe.Add(a, uint32(aw+co)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(av+cn))) = ft
	cp = 16
	fu = *(*int32)(unsafe.Add(a, uint32(aw+cm)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(av+cp))) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(aw+cn)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(av+20))) = fx
	bm = cl + co
	if s&2147483644 != bm {
		au = au + cp
		cl = bm
		goto O
	}
	if ch == 0 {
		goto v
	}
	cq = bm
N:
	cr = cq << 2
	bn = cr + h + 8
	bo = cj + cr
	cs = ch
P:
	fy = *(*int32)(unsafe.Add(a, uint32(bo)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = fz
	ct = 4
	cu = cs + -1
	if cu != 0 {
		bn = bn + ct
		bo = bo + ct
		cs = cu
		goto P
	}
v:
	bq = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ax == bq {
		w = bq
		goto Q
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ax)))
	w = fC
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = aj + w
	fD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(ay) < 1073741825 {
		goto R
	}
	fE = Fn4137(m)
	a = m.M
	d = 0
h:
	if d == 0 {
		G = bq
		goto b
	}
	if 1 <= w {
		goto S
	}
	al = 0
w:
	if aj < 1 {
		am = d
		goto e
	}
	if aj == 1 {
		cM = 0
		cN = al
		goto T
	}
	cF = al << 2
	cG = 0
	cH = cG
	K = 4
U:
	cI = 4
	cJ = d + cI
	fW = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = -4
	cL = h + cI
	fX = *(*int32)(unsafe.Add(a, uint32(cL)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX+K+cK)))
	*(*int32)(unsafe.Add(a, uint32(fW+cF+K+cK))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0+K)))
	*(*int32)(unsafe.Add(a, uint32(fZ+cF+K))) = f1
	aC = cH + -2
	if cG-aj&2147483646 != aC {
		cH = aC
		K = K + 8
		goto U
	}
	if aj&1 == 0 {
		am = d
		goto e
	}
	cM = 0 - aC
	cN = al - aC
T:
	cO = 4
	f2 = *(*int32)(unsafe.Add(a, uint32(d+cO)))
	cP = 2
	f3 = *(*int32)(unsafe.Add(a, uint32(h+cO)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3+cM<<(uint(cP)%32))))
	*(*int32)(unsafe.Add(a, uint32(f2+cN<<(uint(cP)%32)))) = f4
	am = d
e:
	if l4 == 0 {
		goto V
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(e) < 1073741825 {
		goto W
	}
	f6 = Fn4137(m)
	a = m.M
	b = 0
i:
	cQ = 0
	cR = base.B2i32(0 < e) & base.B2i32(b != cQ)
	if l3 == cQ {
		goto X
	}
	if cR == 0 {
		goto Y
	}
	cS = e & 3
	cT = 4
	cU = *(*int32)(unsafe.Add(a, uint32(l4+cT)))
	if uint32(e) < uint32(cT) {
		c1 = 0
		goto Z
	}
	cV = 0
	aD = cV
	cW = cV
aa:
	aE = b + aD
	cX = 8
	aF = cU + aD
	f9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aE+cX))) = ga
	cY = 12
	cZ = 4
	gb = *(*int32)(unsafe.Add(a, uint32(aF+cZ)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(aE+cY))) = gc
	c0 = 16
	gd = *(*int32)(unsafe.Add(a, uint32(aF+cX)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(aE+c0))) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(aF+cY)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(aE+20))) = gg
	bx = cW + cZ
	if e&2147483644 != bx {
		aD = aD + c0
		cW = bx
		goto aa
	}
	if cS == 0 {
		goto x
	}
	c1 = bx
Z:
	c2 = c1 << 2
	by = c2 + b + 8
	bz = cU + c2
	c3 = cS
ab:
	gh = *(*int32)(unsafe.Add(a, uint32(bz)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(by))) = gi
	c4 = 4
	c5 = c3 + -1
	if c5 != 0 {
		by = by + c4
		bz = bz + c4
		c3 = c5
		goto ab
	}
x:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	aK = an + D
	gw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(aK) < 1073741825 {
		goto ac
	}
	gx = Fn4137(m)
	a = m.M
	f = 0
j:
	if f == 0 {
		goto a
	}
	if 1 <= D {
		goto ad
	}
	ap = 0
y:
	if an < 1 {
		c = f
		goto f
	}
	if an == 1 {
		dz = 0
		dA = ap
		goto ae
	}
	ds = ap << 2
	dt = 0
	du = dt
	P = 4
af:
	dv = 4
	dw = f + dv
	gP = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = -4
	dy = b + dv
	gQ = *(*int32)(unsafe.Add(a, uint32(dy)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ+P+dx)))
	*(*int32)(unsafe.Add(a, uint32(gP+ds+P+dx))) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(dw)))
	gT = *(*int32)(unsafe.Add(a, uint32(dy)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT+P)))
	*(*int32)(unsafe.Add(a, uint32(gS+ds+P))) = gU
	aO = du + -2
	if dt-an&2147483646 != aO {
		du = aO
		P = P + 8
		goto af
	}
	if an&1 == 0 {
		c = f
		goto f
	}
	dz = 0 - aO
	dA = ap - aO
ae:
	dB = 4
	gV = *(*int32)(unsafe.Add(a, uint32(f+dB)))
	dC = 2
	gW = *(*int32)(unsafe.Add(a, uint32(b+dB)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW+dz<<(uint(dC)%32))))
	*(*int32)(unsafe.Add(a, uint32(gV+dA<<(uint(dC)%32)))) = gX
	c = f
f:
	if l2 == 0 {
		goto z
	}
	if l4 == 0 {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bG != 0 {
		goto ag
	}
	t = 0
ah:
	gZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(t) < 1073741825 {
		goto ai
	}
	g0 = Fn4137(m)
	a = m.M
	k = 0
k:
	if t < 1 {
		goto A
	}
	if k == 0 {
		goto A
	}
	dD = t & 3
	dE = 4
	dF = *(*int32)(unsafe.Add(a, uint32(bG+dE)))
	if uint32(t) < uint32(dE) {
		dL = 0
		goto aj
	}
	dG = 0
	aP = dG
	dH = dG
ak:
	aQ = k + aP
	dI = 8
	aR = dF + aP
	g3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	R = 4
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+R)))
	*(*int32)(unsafe.Add(a, uint32(aQ+dI))) = g4
	dJ = 12
	g5 = *(*int32)(unsafe.Add(a, uint32(aR+R)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5+R)))
	*(*int32)(unsafe.Add(a, uint32(aQ+dJ))) = g6
	dK = 16
	g7 = *(*int32)(unsafe.Add(a, uint32(aR+dI)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7+R)))
	*(*int32)(unsafe.Add(a, uint32(aQ+dK))) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(aR+dJ)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9+R)))
	*(*int32)(unsafe.Add(a, uint32(aQ+20))) = ha
	bJ = dH + R
	if t&2147483644 != bJ {
		aP = aP + dK
		dH = bJ
		goto ak
	}
	if dD == 0 {
		goto B
	}
	dL = bJ
aj:
	dM = dL << 2
	bK = dM + k + 8
	bL = dF + dM
	dN = dD
al:
	hb = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = 4
	hc = *(*int32)(unsafe.Add(a, uint32(hb+bM)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = hc
	dO = dN + -1
	if dO != 0 {
		bK = bK + bM
		bL = bL + bM
		dN = dO
		goto al
	}
B:
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	hr = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(y) < 1073741825 {
		goto am
	}
	hs = Fn4137(m)
	a = m.M
	n = 0
l:
	if y < 1 {
		goto C
	}
	if n == 0 {
		goto C
	}
	d2 = y & 3
	d3 = 4
	d4 = *(*int32)(unsafe.Add(a, uint32(l4+d3)))
	if uint32(y) < uint32(d3) {
		ea = 0
		goto an
	}
	d5 = 0
	aW = d5
	d6 = d5
ao:
	aX = n + aW
	d7 = 8
	aY = d4 + aW
	hv = *(*int32)(unsafe.Add(a, uint32(aY)))
	V = 4
	hw = *(*int32)(unsafe.Add(a, uint32(hv+V)))
	*(*int32)(unsafe.Add(a, uint32(aX+d7))) = hw
	d8 = 12
	hx = *(*int32)(unsafe.Add(a, uint32(aY+V)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx+V)))
	*(*int32)(unsafe.Add(a, uint32(aX+d8))) = hy
	d9 = 16
	hz = *(*int32)(unsafe.Add(a, uint32(aY+d7)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz+V)))
	*(*int32)(unsafe.Add(a, uint32(aX+d9))) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(aY+d8)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB+V)))
	*(*int32)(unsafe.Add(a, uint32(aX+20))) = hC
	bS = d6 + V
	if y&2147483644 != bS {
		aW = aW + d9
		d6 = bS
		goto ao
	}
	if d2 == 0 {
		goto D
	}
	ea = bS
an:
	eb = ea << 2
	bT = eb + n + 8
	bU = d4 + eb
	ec = d2
ap:
	hD = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = 4
	hE = *(*int32)(unsafe.Add(a, uint32(hD+bV)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = hE
	ed = ec + -1
	if ed != 0 {
		bT = bT + bV
		bU = bU + bV
		ec = ed
		goto ap
	}
D:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = aq + E
	hF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(aZ) < 1073741825 {
		goto aq
	}
	hG = Fn4137(m)
	a = m.M
	g = 0
m:
	if g == 0 {
		goto a
	}
	if 1 <= E {
		goto ar
	}
	as = 0
E:
	if aq < 1 {
		z = g
		A = c
		goto c
	}
	if aq == 1 {
		et = 0
		eu = as
		goto as
	}
	em = as << 2
	en = 0
	X = 4
	eo = en
at:
	ep = 4
	eq = g + ep
	hY = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = -4
	es = n + ep
	hZ = *(*int32)(unsafe.Add(a, uint32(es)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ+X+er)))
	*(*int32)(unsafe.Add(a, uint32(hY+em+X+er))) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(eq)))
	h2 = *(*int32)(unsafe.Add(a, uint32(es)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2+X)))
	*(*int32)(unsafe.Add(a, uint32(h1+em+X))) = h3
	a3 = eo + -2
	if en-aq&2147483646 != a3 {
		X = X + 8
		eo = a3
		goto at
	}
	if aq&1 == 0 {
		z = g
		A = c
		goto c
	}
	et = 0 - a3
	eu = as - a3
as:
	ev = 4
	h4 = *(*int32)(unsafe.Add(a, uint32(g+ev)))
	ew = 2
	h5 = *(*int32)(unsafe.Add(a, uint32(n+ev)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5+et<<(uint(ew)%32))))
	*(*int32)(unsafe.Add(a, uint32(h4+eu<<(uint(ew)%32)))) = h6
	z = g
	A = c
c:
	if l5 == 0 {
		goto au
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l5)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	if b5 == 0 {
		goto av
	}
	B = *(*int32)(unsafe.Add(a, uint32(b5)))
	iq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(B) < 1073741825 {
		goto aw
	}
	ir = Fn4137(m)
	a = m.M
	q = 0
n:
	if B < 1 {
		goto F
	}
	if q == 0 {
		goto F
	}
	eL = B & 3
	eM = 4
	eN = *(*int32)(unsafe.Add(a, uint32(b5+eM)))
	if uint32(B) < uint32(eM) {
		eU = 0
		goto ax
	}
	eO = 0
	a8 = eO
	eP = eO
ay:
	a9 = q + a8
	eQ = 8
	ba = eN + a8
	iu = *(*int32)(unsafe.Add(a, uint32(ba)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(a9+eQ))) = iv
	eR = 12
	eS = 4
	iw = *(*int32)(unsafe.Add(a, uint32(ba+eS)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(a9+eR))) = ix
	eT = 16
	iy = *(*int32)(unsafe.Add(a, uint32(ba+eQ)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(a9+eT))) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(ba+eR)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(a9+20))) = iB
	b8 = eP + eS
	if B&2147483644 != b8 {
		a8 = a8 + eT
		eP = b8
		goto ay
	}
	if eL == 0 {
		bc = q
		goto o
	}
	eU = b8
ax:
	eV = eL
	bb = eU << 2
az:
	iC = *(*int32)(unsafe.Add(a, uint32(eN+bb)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(q+bb+8))) = iD
	eW = eV + -1
	if eW != 0 {
		eV = eW
		bb = bb + 4
		goto az
	}
	bc = q
o:
	ca = *(*int32)(unsafe.Add(a, uint32(l5+4)))
	if ca == 0 {
		goto aA
	}
	C = *(*int32)(unsafe.Add(a, uint32(ca)))
	iG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(C) < 1073741825 {
		goto aB
	}
	iH = Fn4137(m)
	a = m.M
	r = 0
p:
	if C < 1 {
		goto G
	}
	if r == 0 {
		goto G
	}
	eZ = C & 3
	e0 = 4
	e1 = *(*int32)(unsafe.Add(a, uint32(ca+e0)))
	if uint32(C) < uint32(e0) {
		e7 = 0
		goto aC
	}
	e2 = 0
	e3 = e2
	bd = e2
aD:
	be = r + bd
	e4 = 8
	bf = e1 + bd
	iK = *(*int32)(unsafe.Add(a, uint32(bf)))
	af = 4
	iL = *(*int32)(unsafe.Add(a, uint32(iK+af)))
	*(*int32)(unsafe.Add(a, uint32(be+e4))) = iL
	e5 = 12
	iM = *(*int32)(unsafe.Add(a, uint32(bf+af)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM+af)))
	*(*int32)(unsafe.Add(a, uint32(be+e5))) = iN
	e6 = 16
	iO = *(*int32)(unsafe.Add(a, uint32(bf+e4)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO+af)))
	*(*int32)(unsafe.Add(a, uint32(be+e6))) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(bf+e5)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+af)))
	*(*int32)(unsafe.Add(a, uint32(be+20))) = iR
	cd = e3 + af
	if C&2147483644 != cd {
		e3 = cd
		bd = bd + e6
		goto aD
	}
	if eZ == 0 {
		bi = r
		goto q
	}
	e7 = cd
aC:
	e8 = eZ
	bg = e7 << 2
aE:
	iS = *(*int32)(unsafe.Add(a, uint32(e1+bg)))
	e9 = 4
	iT = *(*int32)(unsafe.Add(a, uint32(iS+e9)))
	*(*int32)(unsafe.Add(a, uint32(r+bg+8))) = iT
	fa = e8 + -1
	if fa != 0 {
		e8 = fa
		bg = bg + e9
		goto aE
	}
	bi = r
q:
	i0 = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	fh = bi
	fi = bc
	fj = i0
	fk = ip
aF:
	i1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = Fn4698(m, i1, 28)
	a = m.M
	if v == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	*(*int32)(unsafe.Add(a, uint32(v+24))) = z
	*(*int32)(unsafe.Add(a, uint32(v+20))) = fj
	*(*int32)(unsafe.Add(a, uint32(v+16))) = fh
	*(*int32)(unsafe.Add(a, uint32(v+12))) = fi
	*(*int32)(unsafe.Add(a, uint32(v+8))) = fk
	*(*int32)(unsafe.Add(a, uint32(v+4))) = A
aG:
	return v
b:
	return G
a:
	G = 0
	goto b
J:
	cv = 0
	fA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	cw = 12
	I = Fn4698(m, fA, cw)
	a = m.M
	if I != 0 {
		goto aH
	}
	fB = Fn4137(m)
	a = m.M
	bp = 0
aI:
	if bp != 0 {
		am = bp
		goto e
	}
	G = cv
	goto b
K:
	fl = *(*int32)(unsafe.Add(a, uint32(bj)))
	s = fl
	goto L
M:
	if s != 0 {
		goto aJ
	}
	bk = 0
aK:
	if !(uint32(bk) < 4294967284) {
		fo = Fn4137(m)
		a = m.M
		h = 0
		goto g
	}
	bl = bk + 12
	H = Fn4698(m, fm, bl)
	a = m.M
	if H != 0 {
		goto aL
	}
	fp = Fn4137(m)
	a = m.M
	h = 0
	goto g
aJ:
	bk = s<<2 + -4
	goto aK
aL:
	if bl == 0 {
		goto aM
	}
	base.MemoryFill(m, H, int32(0), bl)
aM:
	*(*int32)(unsafe.Add(a, uint32(H+4))) = H + 8
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	h = H
	goto g
u:
	if h != 0 {
		goto v
	}
	goto a
aH:
	base.MemoryFill(m, I, int32(0), cw)
	*(*int32)(unsafe.Add(a, uint32(I+4))) = I + 8
	*(*int32)(unsafe.Add(a, uint32(I))) = cv
	bp = I
	goto aI
R:
	if ay != 0 {
		goto aN
	}
	br = 0
aO:
	if !(uint32(br) < 4294967284) {
		fF = Fn4137(m)
		a = m.M
		d = 0
		goto h
	}
	bs = br + 12
	J = Fn4698(m, fD, bs)
	a = m.M
	if J != 0 {
		goto aP
	}
	fG = Fn4137(m)
	a = m.M
	d = 0
	goto h
aN:
	br = ay<<2 + -4
	goto aO
aP:
	if bs == 0 {
		goto aQ
	}
	base.MemoryFill(m, J, int32(0), bs)
aQ:
	*(*int32)(unsafe.Add(a, uint32(J+4))) = J + 8
	*(*int32)(unsafe.Add(a, uint32(J))) = ay
	d = J
	goto h
S:
	cx = w & 3
	if uint32(w) < 4 {
		cC = 0
		goto aR
	}
	cy = 0
	i = cy
	cz = cy
aS:
	ak = 4
	az = d + ak
	fH = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = ax + ak
	fI = *(*int32)(unsafe.Add(a, uint32(aA)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI+i)))
	*(*int32)(unsafe.Add(a, uint32(fH+i))) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(az)))
	fL = *(*int32)(unsafe.Add(a, uint32(aA)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL+i+ak)))
	*(*int32)(unsafe.Add(a, uint32(fK+i+ak))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(az)))
	cA = 8
	fO = *(*int32)(unsafe.Add(a, uint32(aA)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO+i+cA)))
	*(*int32)(unsafe.Add(a, uint32(fN+i+cA))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(az)))
	cB = 12
	fR = *(*int32)(unsafe.Add(a, uint32(aA)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR+i+cB)))
	*(*int32)(unsafe.Add(a, uint32(fQ+i+cB))) = fS
	bt = cz + ak
	if w&2147483644 != bt {
		i = i + 16
		cz = bt
		goto aS
	}
	if cx == 0 {
		al = w
		goto w
	}
	cC = bt
aR:
	aB = cC << 2
	cD = cx
aT:
	bu = 4
	fT = *(*int32)(unsafe.Add(a, uint32(d+bu)))
	fU = *(*int32)(unsafe.Add(a, uint32(ax+bu)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU+aB)))
	*(*int32)(unsafe.Add(a, uint32(fT+aB))) = fV
	cE = cD + -1
	if cE != 0 {
		aB = aB + bu
		cD = cE
		goto aT
	}
	al = w
	goto w
d:
	if ab == 0 {
		goto a
	}
	z = ab
	A = at
	goto c
r:
	if l4 != 0 {
		goto H
	}
	if b0 == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if b1 != 0 {
		goto aU
	}
	u = 0
aV:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(u) < 1073741825 {
		goto aW
	}
	h9 = Fn4137(m)
	a = m.M
	p = 0
s:
	if u < 1 {
		ab = p
		at = F
		goto d
	}
	if p == 0 {
		ab = p
		at = F
		goto d
	}
	ex = u & 3
	ey = 4
	ez = *(*int32)(unsafe.Add(a, uint32(b1+ey)))
	if uint32(u) < uint32(ey) {
		eF = 0
		goto aX
	}
	eA = 0
	eB = eA
	a4 = eA
aY:
	a5 = p + a4
	eC = 8
	a6 = ez + a4
	ic = *(*int32)(unsafe.Add(a, uint32(a6)))
	Z = 4
	id = *(*int32)(unsafe.Add(a, uint32(ic+Z)))
	*(*int32)(unsafe.Add(a, uint32(a5+eC))) = id
	eD = 12
	ie = *(*int32)(unsafe.Add(a, uint32(a6+Z)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie+Z)))
	*(*int32)(unsafe.Add(a, uint32(a5+eD))) = ig
	eE = 16
	ih = *(*int32)(unsafe.Add(a, uint32(a6+eC)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih+Z)))
	*(*int32)(unsafe.Add(a, uint32(a5+eE))) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(a6+eD)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij+Z)))
	*(*int32)(unsafe.Add(a, uint32(a5+20))) = ik
	b4 = eB + Z
	if u&2147483644 != b4 {
		eB = b4
		a4 = a4 + eE
		goto aY
	}
	if ex == 0 {
		z = p
		A = F
		goto c
	}
	eF = b4
aX:
	eG = ex
	a7 = eF << 2
aZ:
	il = *(*int32)(unsafe.Add(a, uint32(ez+a7)))
	eH = 4
	im = *(*int32)(unsafe.Add(a, uint32(il+eH)))
	*(*int32)(unsafe.Add(a, uint32(p+a7+8))) = im
	eI = eG + -1
	if eI != 0 {
		eG = eI
		a7 = a7 + eH
		goto aZ
	}
	z = p
	A = F
	goto c
I:
	if bB == 0 {
		goto a
	}
	c = bB
	goto f
V:
	if l3 == 0 {
		goto a0
	}
	b0 = base.B2i32(l2 != 0)
	F = l3
	goto r
W:
	if e != 0 {
		goto a1
	}
	bv = 0
a2:
	if !(uint32(bv) < 4294967284) {
		f7 = Fn4137(m)
		a = m.M
		b = 0
		goto i
	}
	bw = bv + 12
	L = Fn4698(m, f5, bw)
	a = m.M
	if L != 0 {
		goto a3
	}
	f8 = Fn4137(m)
	a = m.M
	b = 0
	goto i
a1:
	bv = e<<2 + -4
	goto a2
a3:
	if bw == 0 {
		goto a4
	}
	base.MemoryFill(m, L, int32(0), bw)
a4:
	*(*int32)(unsafe.Add(a, uint32(L+4))) = L + 8
	*(*int32)(unsafe.Add(a, uint32(L))) = e
	b = L
	goto i
X:
	if cR != 0 {
		goto a5
	}
	bB = b
	goto I
Y:
	if b != 0 {
		goto x
	}
	goto a
a5:
	c6 = e & 3
	c7 = 4
	c8 = *(*int32)(unsafe.Add(a, uint32(l4+c7)))
	if uint32(e) < uint32(c7) {
		df = 0
		goto a6
	}
	c9 = 0
	aG = c9
	da = c9
a7:
	aH = b + aG
	db = 8
	aI = c8 + aG
	gj = *(*int32)(unsafe.Add(a, uint32(aI)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(aH+db))) = gk
	dc = 12
	dd = 4
	gl = *(*int32)(unsafe.Add(a, uint32(aI+dd)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(aH+dc))) = gm
	de = 16
	gn = *(*int32)(unsafe.Add(a, uint32(aI+db)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(aH+de))) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aI+dc)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(aH+20))) = gr
	bA = da + dd
	if e&2147483644 != bA {
		aG = aG + de
		da = bA
		goto a7
	}
	if c6 == 0 {
		goto a8
	}
	df = bA
a6:
	aJ = df << 2
	dg = c6
a9:
	gs = *(*int32)(unsafe.Add(a, uint32(c8+aJ)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(b+aJ+8))) = gt
	dh = dg + -1
	if dh != 0 {
		aJ = aJ + 4
		dg = dh
		goto a9
	}
a8:
	c = b
	goto f
a0:
	gu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	di = 12
	N = Fn4698(m, gu, di)
	a = m.M
	if N != 0 {
		goto ba
	}
	gv = Fn4137(m)
	a = m.M
	dj = 0
bb:
	bB = dj
	goto I
ba:
	base.MemoryFill(m, N, int32(0), di)
	*(*int32)(unsafe.Add(a, uint32(N+4))) = N + 8
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	dj = N
	goto bb
ac:
	if aK != 0 {
		goto bc
	}
	bC = 0
bd:
	if !(uint32(bC) < 4294967284) {
		gy = Fn4137(m)
		a = m.M
		f = 0
		goto j
	}
	bD = bC + 12
	O = Fn4698(m, gw, bD)
	a = m.M
	if O != 0 {
		goto be
	}
	gz = Fn4137(m)
	a = m.M
	f = 0
	goto j
bc:
	bC = aK<<2 + -4
	goto bd
be:
	if bD == 0 {
		goto bf
	}
	base.MemoryFill(m, O, int32(0), bD)
bf:
	*(*int32)(unsafe.Add(a, uint32(O+4))) = O + 8
	*(*int32)(unsafe.Add(a, uint32(O))) = aK
	f = O
	goto j
ad:
	dk = D & 3
	if uint32(D) < 4 {
		dp = 0
		goto bg
	}
	dl = 0
	j = dl
	dm = dl
bh:
	ao = 4
	aL = f + ao
	gA = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = l3 + ao
	gB = *(*int32)(unsafe.Add(a, uint32(aM)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+j)))
	*(*int32)(unsafe.Add(a, uint32(gA+j))) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(aL)))
	gE = *(*int32)(unsafe.Add(a, uint32(aM)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE+j+ao)))
	*(*int32)(unsafe.Add(a, uint32(gD+j+ao))) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(aL)))
	dn = 8
	gH = *(*int32)(unsafe.Add(a, uint32(aM)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH+j+dn)))
	*(*int32)(unsafe.Add(a, uint32(gG+j+dn))) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	do = 12
	gK = *(*int32)(unsafe.Add(a, uint32(aM)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK+j+do)))
	*(*int32)(unsafe.Add(a, uint32(gJ+j+do))) = gL
	bE = dm + ao
	if D&2147483644 != bE {
		j = j + 16
		dm = bE
		goto bh
	}
	if dk == 0 {
		ap = D
		goto y
	}
	dp = bE
bg:
	aN = dp << 2
	dq = dk
bi:
	bF = 4
	gM = *(*int32)(unsafe.Add(a, uint32(f+bF)))
	gN = *(*int32)(unsafe.Add(a, uint32(l3+bF)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN+aN)))
	*(*int32)(unsafe.Add(a, uint32(gM+aN))) = gO
	dr = dq + -1
	if dr != 0 {
		aN = aN + bF
		dq = dr
		goto bi
	}
	ap = D
	goto y
z:
	dP = base.B2i32(l2 != 0)
	if l2 != 0 {
		b0 = dP
		F = c
		goto r
	}
	if l4 == 0 {
		b0 = dP
		F = c
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	hd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(x) < 1073741825 {
		goto bj
	}
	he = Fn4137(m)
	a = m.M
	l = 0
t:
	if x < 1 {
		ab = l
		at = c
		goto d
	}
	if l == 0 {
		ab = l
		at = c
		goto d
	}
	dQ = x & 3
	dR = 4
	dS = *(*int32)(unsafe.Add(a, uint32(l4+dR)))
	if uint32(x) < uint32(dR) {
		dY = 0
		goto bk
	}
	dT = 0
	dU = dT
	aS = dT
bl:
	aT = l + aS
	dV = 8
	aU = dS + aS
	hh = *(*int32)(unsafe.Add(a, uint32(aU)))
	T = 4
	hi = *(*int32)(unsafe.Add(a, uint32(hh+T)))
	*(*int32)(unsafe.Add(a, uint32(aT+dV))) = hi
	dW = 12
	hj = *(*int32)(unsafe.Add(a, uint32(aU+T)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj+T)))
	*(*int32)(unsafe.Add(a, uint32(aT+dW))) = hk
	dX = 16
	hl = *(*int32)(unsafe.Add(a, uint32(aU+dV)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl+T)))
	*(*int32)(unsafe.Add(a, uint32(aT+dX))) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(aU+dW)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn+T)))
	*(*int32)(unsafe.Add(a, uint32(aT+20))) = ho
	bP = dU + T
	if x&2147483644 != bP {
		dU = bP
		aS = aS + dX
		goto bl
	}
	if dQ == 0 {
		z = l
		A = c
		goto c
	}
	dY = bP
bk:
	dZ = dQ
	aV = dY << 2
bm:
	hp = *(*int32)(unsafe.Add(a, uint32(dS+aV)))
	d0 = 4
	hq = *(*int32)(unsafe.Add(a, uint32(hp+d0)))
	*(*int32)(unsafe.Add(a, uint32(l+aV+8))) = hq
	d1 = dZ + -1
	if d1 != 0 {
		dZ = d1
		aV = aV + d0
		goto bm
	}
	z = l
	A = c
	goto c
ag:
	gY = *(*int32)(unsafe.Add(a, uint32(bG)))
	t = gY
	goto ah
ai:
	if t != 0 {
		goto bn
	}
	bH = 0
bo:
	if !(uint32(bH) < 4294967284) {
		g1 = Fn4137(m)
		a = m.M
		k = 0
		goto k
	}
	bI = bH + 12
	Q = Fn4698(m, gZ, bI)
	a = m.M
	if Q != 0 {
		goto bp
	}
	g2 = Fn4137(m)
	a = m.M
	k = 0
	goto k
bn:
	bH = t<<2 + -4
	goto bo
bp:
	if bI == 0 {
		goto bq
	}
	base.MemoryFill(m, Q, int32(0), bI)
bq:
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = Q + 8
	*(*int32)(unsafe.Add(a, uint32(Q))) = t
	k = Q
	goto k
A:
	if k != 0 {
		goto B
	}
	goto a
bj:
	if x != 0 {
		goto br
	}
	bN = 0
bs:
	if !(uint32(bN) < 4294967284) {
		hf = Fn4137(m)
		a = m.M
		l = 0
		goto t
	}
	bO = bN + 12
	S = Fn4698(m, hd, bO)
	a = m.M
	if S != 0 {
		goto bt
	}
	hg = Fn4137(m)
	a = m.M
	l = 0
	goto t
br:
	bN = x<<2 + -4
	goto bs
bt:
	if bO == 0 {
		goto bu
	}
	base.MemoryFill(m, S, int32(0), bO)
bu:
	*(*int32)(unsafe.Add(a, uint32(S+4))) = S + 8
	*(*int32)(unsafe.Add(a, uint32(S))) = x
	l = S
	goto t
am:
	if y != 0 {
		goto bv
	}
	bQ = 0
bw:
	if !(uint32(bQ) < 4294967284) {
		ht = Fn4137(m)
		a = m.M
		n = 0
		goto l
	}
	bR = bQ + 12
	U = Fn4698(m, hr, bR)
	a = m.M
	if U != 0 {
		goto bx
	}
	hu = Fn4137(m)
	a = m.M
	n = 0
	goto l
bv:
	bQ = y<<2 + -4
	goto bw
bx:
	if bR == 0 {
		goto by
	}
	base.MemoryFill(m, U, int32(0), bR)
by:
	*(*int32)(unsafe.Add(a, uint32(U+4))) = U + 8
	*(*int32)(unsafe.Add(a, uint32(U))) = y
	n = U
	goto l
C:
	if n == 0 {
		goto a
	}
	goto D
aq:
	if aZ != 0 {
		goto bz
	}
	bW = 0
bA:
	if !(uint32(bW) < 4294967284) {
		hH = Fn4137(m)
		a = m.M
		g = 0
		goto m
	}
	bX = bW + 12
	W = Fn4698(m, hF, bX)
	a = m.M
	if W != 0 {
		goto bB
	}
	hI = Fn4137(m)
	a = m.M
	g = 0
	goto m
bz:
	bW = aZ<<2 + -4
	goto bA
bB:
	if bX == 0 {
		goto bC
	}
	base.MemoryFill(m, W, int32(0), bX)
bC:
	*(*int32)(unsafe.Add(a, uint32(W+4))) = W + 8
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ
	g = W
	goto m
ar:
	ee = E & 3
	if uint32(E) < 4 {
		ej = 0
		goto bD
	}
	ef = 0
	eg = ef
	o = ef
bE:
	ar = 4
	a0 = g + ar
	hJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = k + ar
	hK = *(*int32)(unsafe.Add(a, uint32(a1)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK+o)))
	*(*int32)(unsafe.Add(a, uint32(hJ+o))) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(a0)))
	hN = *(*int32)(unsafe.Add(a, uint32(a1)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN+o+ar)))
	*(*int32)(unsafe.Add(a, uint32(hM+o+ar))) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(a0)))
	eh = 8
	hQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ+o+eh)))
	*(*int32)(unsafe.Add(a, uint32(hP+o+eh))) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(a0)))
	ei = 12
	hT = *(*int32)(unsafe.Add(a, uint32(a1)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT+o+ei)))
	*(*int32)(unsafe.Add(a, uint32(hS+o+ei))) = hU
	bY = eg + ar
	if E&2147483644 != bY {
		eg = bY
		o = o + 16
		goto bE
	}
	if ee == 0 {
		as = E
		goto E
	}
	ej = bY
bD:
	a2 = ej << 2
	ek = ee
bF:
	bZ = 4
	hV = *(*int32)(unsafe.Add(a, uint32(g+bZ)))
	hW = *(*int32)(unsafe.Add(a, uint32(k+bZ)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW+a2)))
	*(*int32)(unsafe.Add(a, uint32(hV+a2))) = hX
	el = ek + -1
	if el != 0 {
		a2 = a2 + bZ
		ek = el
		goto bF
	}
	as = E
	goto E
H:
	in = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	eJ = 12
	aa = Fn4698(m, in, eJ)
	a = m.M
	if aa != 0 {
		goto bG
	}
	io = Fn4137(m)
	a = m.M
	eK = 0
bH:
	ab = eK
	at = F
	goto d
aU:
	h7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	u = h7
	goto aV
aW:
	if u != 0 {
		goto bI
	}
	b2 = 0
bJ:
	if !(uint32(b2) < 4294967284) {
		ia = Fn4137(m)
		a = m.M
		p = 0
		goto s
	}
	b3 = b2 + 12
	Y = Fn4698(m, h8, b3)
	a = m.M
	if Y != 0 {
		goto bK
	}
	ib = Fn4137(m)
	a = m.M
	p = 0
	goto s
bI:
	b2 = u<<2 + -4
	goto bJ
bK:
	if b3 == 0 {
		goto bL
	}
	base.MemoryFill(m, Y, int32(0), b3)
bL:
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = Y + 8
	*(*int32)(unsafe.Add(a, uint32(Y))) = u
	p = Y
	goto s
bG:
	base.MemoryFill(m, aa, int32(0), eJ)
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = aa + 8
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	eK = aa
	goto bH
G:
	if r != 0 {
		bi = r
		goto q
	}
	goto a
aA:
	ff = 0
	iY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	fg = 12
	ai = Fn4698(m, iY, fg)
	a = m.M
	if ai != 0 {
		goto bM
	}
	iZ = Fn4137(m)
	a = m.M
	cg = 0
bN:
	if cg == 0 {
		G = ff
		goto b
	}
	bi = cg
	goto q
au:
	fb = 0
	fc = l0 + 20
	iU = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = 12
	ag = Fn4698(m, iU, fd)
	a = m.M
	if ag != 0 {
		goto bO
	}
	iV = Fn4137(m)
	a = m.M
	ce = 0
bP:
	if ce == 0 {
		G = fb
		goto b
	}
	bh = 0
	iW = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = 12
	ah = Fn4698(m, iW, fe)
	a = m.M
	if ah != 0 {
		goto bQ
	}
	iX = Fn4137(m)
	a = m.M
	cf = 0
bR:
	if cf != 0 {
		fh = cf
		fi = ce
		fj = bh
		fk = bh
		goto aF
	}
	G = bh
	goto b
av:
	eX = 0
	iE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	eY = 12
	ad = Fn4698(m, iE, eY)
	a = m.M
	if ad != 0 {
		goto bS
	}
	iF = Fn4137(m)
	a = m.M
	b9 = 0
bT:
	if b9 == 0 {
		G = eX
		goto b
	}
	bc = b9
	goto o
aw:
	if B != 0 {
		goto bU
	}
	b6 = 0
bV:
	if !(uint32(b6) < 4294967284) {
		is = Fn4137(m)
		a = m.M
		q = 0
		goto n
	}
	b7 = b6 + 12
	ac = Fn4698(m, iq, b7)
	a = m.M
	if ac != 0 {
		goto bW
	}
	it = Fn4137(m)
	a = m.M
	q = 0
	goto n
bU:
	b6 = B<<2 + -4
	goto bV
bW:
	if b7 == 0 {
		goto bX
	}
	base.MemoryFill(m, ac, int32(0), b7)
bX:
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = ac + 8
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	q = ac
	goto n
F:
	if q != 0 {
		bc = q
		goto o
	}
	goto a
bS:
	base.MemoryFill(m, ad, int32(0), eY)
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = ad + 8
	*(*int32)(unsafe.Add(a, uint32(ad))) = eX
	b9 = ad
	goto bT
aB:
	if C != 0 {
		goto bY
	}
	cb = 0
bZ:
	if !(uint32(cb) < 4294967284) {
		iI = Fn4137(m)
		a = m.M
		r = 0
		goto p
	}
	cc = cb + 12
	ae = Fn4698(m, iG, cc)
	a = m.M
	if ae != 0 {
		goto b0
	}
	iJ = Fn4137(m)
	a = m.M
	r = 0
	goto p
bY:
	cb = C<<2 + -4
	goto bZ
b0:
	if cc == 0 {
		goto b1
	}
	base.MemoryFill(m, ae, int32(0), cc)
b1:
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = ae + 8
	*(*int32)(unsafe.Add(a, uint32(ae))) = C
	r = ae
	goto p
bO:
	base.MemoryFill(m, ag, int32(0), fd)
	*(*int32)(unsafe.Add(a, uint32(ag+4))) = ag + 8
	*(*int32)(unsafe.Add(a, uint32(ag))) = fb
	ce = ag
	goto bP
bQ:
	base.MemoryFill(m, ah, int32(0), fe)
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = ah + 8
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh
	cf = ah
	goto bR
bM:
	base.MemoryFill(m, ai, int32(0), fg)
	*(*int32)(unsafe.Add(a, uint32(ai+4))) = ai + 8
	*(*int32)(unsafe.Add(a, uint32(ai))) = ff
	cg = ai
	goto bN
}
func Fn1682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ex, u, ey, ez, eA, eB, bp, S, eC, eD, eE, D, Z, T, eF, av int32
	var eG, eH, eI, eJ, U, eK, bq, br, k, eL, eM, V, aa, bs, eN, eO int32
	var eP, I, eQ, eR, eS, eT, eU, eV, eW, ab, bt, bu, c, eX, eY, eZ int32
	var ac, e0, e1, e2, e3, J, bv, bw, bx, by, bz, aw, e4, e5, bA, e6 int32
	var e7, e8, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, e9, bL, bM, fa int32
	var fb, bN, bO, bP, fc, bQ, fd, fe, bR, bS, ff, bT, fg, bU, ax, i int32
	var ay, bV, fh, K, fi, az, fj, fk, aA, bW, fl, aB, fm, fn, aC, h int32
	var bX, aD, P, ad, fo, bY, fp, bZ, fq, fr, ae, b0, b1, b2, aE, aF int32
	var b3, fs, b4, b5, b6, af, ag, ah, ft, b7, fu, b8, fv, b9, fw, ai int32
	var ca, cb, cc, cd, aG, aH, fx, ce, cf, cg, ch, aI, Q, aj, fy, ci int32
	var fz, fA, fB, ak, cj, ck, cl, aJ, aK, cm, fC, cn, co, L, cp, cq int32
	var cr, cs, ct, cu, fD, N, fE, fF, fG, fH, al, am, fI, fJ, cv, W int32
	var fK, cw, aL, b, j, cx, aM, E, cy, aN, cz, X, cA, cB, aO, aP int32
	var cC, cD, cE, an, ao, aQ, cF, cG, cH, cI, aR, fL, Y, aS, cJ, fM int32
	var fN, fO, fP, fQ, fR, aT, aU, cK, cL, aV, R, cM, g, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, e, fS, aW, cV, cW, cX, fT, fU, fV, fW, fX int32
	var cY, fY, cZ, aX, c0, fZ, aY, f0, f1, aZ, c1, f2, a0, f3, f4, a1 int32
	var ap, c2, a2, c3, c4, f5, f6, f7, F, f8, c5, c6, f9, ga, O, c7 int32
	var a3, c8, gb, gc, c9, da, l, a4, db, v, n, dc, gd, w, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, a5, gy, gz, gA, dd, gB, de, df, dg, gC, aq, a6, dh, di, gD int32
	var dj, dk, gE, dl, gF, dm, f, a7, dn, do, gG, dp, gH, dq, dr, gI int32
	var a8, ds, o, a9, dt, x, p, du, gJ, y, gK, gL, gM, gN, gO, gP int32
	var gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, ba, g3, g4 int32
	var g5, dv, g6, dw, dx, dy, g7, ar, bb, dz, dA, g8, dB, dC, g9, bc int32
	var dD, dE, ha, dF, hb, dG, dH, hc, bd, dI, dJ, q, be, dK, z, r int32
	var dL, hd, A, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq int32
	var hr, hs, ht, hu, hv, hw, bf, hx, hy, hz, hA, dM, dN, dO, hB, as int32
	var bg, dP, dQ, hC, dR, dS, hD, bh, dT, dU, hE, dV, hF, dW, dX, hG int32
	var bi, dY, s, bj, dZ, B, t, d0, hH, C, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, bk, hU, hV, d1, d2, d3, hW, at, bl, d4 int32
	var d5, d6, d7, G, H, d8, d9, ea, hX, hY, eb, hZ, ec, bm, ed, bn int32
	var h0, ee, ef, h1, h2, h3, eg, h4, h5, h6, au, eh, h7, ei, h8, h9 int32
	var ej, ek, el, bo, em, en, d int32
	var ia, eo, ep, eq, er, es, ib, ic, et, eu, id, ie, ev, ew, ig int64
	_, _, _, _, _, _, _, _ = eA, eE, eJ, eV, fG, fK, fU, hY
	ex = m.G0
	u = ex - 48
	m.G0 = u
	if l0 == 0 {
		goto O
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ey+87))))
	if ez&1 != 0 {
		goto P
	}
O:
	eA = 0
	eB = m.G0
	bp = 16
	S = eB - bp
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S))) = 16960771
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 2114
	eC = *(*int32)(unsafe.Add(a, _consts[0]))
	eD = *(*int32)(unsafe.Add(a, _consts[1]))
	eE = Fn4108(m, eC, eD, 16879944, S)
	a = m.M
	m.G0 = S + bp
	d = -1
a:
	m.G0 = u + 48
	return d
P:
	D = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = int32(uint32(Z) >> 3)
	if uint32(Z) < 584 {
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, _consts[2]))
	av = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[3])))
	if av < 1 {
		goto m
	}
	eG = base.I32_div_u_s(av, int32(90))
	eH = base.I32_div_u_s(T+-11, int32(10))
	if uint32(eH) < uint32(eG) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = av
	eI = *(*int32)(unsafe.Add(a, _consts[4]))
	eJ = Fn4103(m, eI, 16795980, u+32)
	a = m.M
	d = D
	goto a
n:
	Fn2144(m, c)
	a = m.M
	d = en
	goto a
d:
	ej = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ej {
		goto o
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ek
	if ek != 0 {
		goto o
	}
	Fn2144(m, k)
	a = m.M
o:
	if c == 0 {
		d = D
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		d = D
		goto a
	}
	bo = -1
	em = el + bo
	*(*int32)(unsafe.Add(a, uint32(c))) = em
	if em != 0 {
		d = bo
		goto a
	}
	en = bo
	goto n
g:
	d = 0
	goto a
l:
	fD = base.I32_div_u_s(T&65535, int32(99))
	N = T + fD + 1
	if N < 536870909 {
		goto Q
	}
	fE = 0
	fF = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, fF, 16870112)
	a = m.M
	b = fE
p:
	if b == 0 {
		d = D
		goto a
	}
	j = b + 12
	if T != 0 {
		goto R
	}
	aV = 0
S:
	R = Z & 3
	if aV == 0 {
		goto T
	}
	g = aV + -1
U:
	cN = 2
	if R == cN {
		goto V
	}
	cO = 1
W:
	cP = g*9 + cO
	cQ = *(*int32)(unsafe.Add(a, uint32(j+g<<2)))
	if uint32(cQ) < 10 {
		e = cP
		goto X
	}
	cR = 10
	cS = cP
Y:
	cT = cS + 1
	cU = cR * 10
	if uint32(cU) <= uint32(cQ) {
		cR = cU
		cS = cT
		goto Y
	}
	e = cT
X:
	if e < 641 {
		goto i
	}
	fS = *(*int32)(unsafe.Add(a, _consts[2]))
	aW = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[3])))
	if aW < 1 {
		goto i
	}
	if R == 2 {
		goto Z
	}
	cV = 0
aa:
	if e+cV <= aW {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cW {
		goto q
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cX
	if cX != 0 {
		goto q
	}
	Fn2144(m, b)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aW
	fT = *(*int32)(unsafe.Add(a, _consts[4]))
	fU = Fn4103(m, fT, 16795980, u+16)
	a = m.M
	d = D
	goto a
m:
	if uint32(Z) < 8008 {
		goto l
	}
	U = Fn3052(m, 16900213)
	a = m.M
	if U != 0 {
		goto ab
	}
	k = 0
ac:
	if k == 0 {
		d = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = l0
	eL = 0
	eM = m.G0
	V = eM - 16
	m.G0 = V
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	if k == eL {
		goto ad
	}
	I = Fn2166(m, k, 16901509)
	a = m.M
	if I != 0 {
		goto ae
	}
	c = 0
e:
	m.G0 = V + 16
	if c == 0 {
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX+87))))
	if eY&16 != 0 {
		goto af
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, eZ, 16859724)
	a = m.M
	goto d
ab:
	eK = Fn4396(m, U)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bq {
		goto r
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = br
	if br != 0 {
		goto r
	}
	Fn2144(m, U)
	a = m.M
r:
	k = eK
	goto ac
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if bs == 0 {
		goto ag
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	if eN != 0 {
		c = 0
		goto e
	}
ag:
	eO = 0
	eP = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, aa, eP, 16920368)
	a = m.M
	c = eO
	goto e
ae:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = u
	eQ = Fn2184(m, I)
	a = m.M
	if eQ != 0 {
		goto ah
	}
	eR = *(*int32)(unsafe.Add(a, uint32(I+4)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR+12)))
	*(*int32)(unsafe.Add(a, uint32(V))) = eS
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[6]))
	eV = Fn4108(m, aa, eU, 16927714, V)
	a = m.M
	ab = eT
ai:
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		c = ab
		goto e
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bu
	if bu != 0 {
		c = ab
		goto e
	}
	Fn2144(m, I)
	a = m.M
	c = ab
	goto e
ah:
	eW = Fn868(m, aa, I, 16985065, u)
	a = m.M
	ab = eW
	goto ai
af:
	if l2 == 0 {
		goto aj
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e0 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if uint32(e0) < 57 {
		goto ak
	}
	if ac == 0 {
		goto j
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	e2 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if e1-e2 < ac {
		goto s
	}
j:
	J = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if J != 0 {
		goto al
	}
	ax = 0
t:
	if !(0 <= ax) {
		goto d
	}
u:
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cq {
		goto v
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cr
	if cr != 0 {
		goto v
	}
	Fn2144(m, k)
	a = m.M
v:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto g
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	cu = 0
	if ct != 0 {
		d = cu
		goto a
	}
	en = cu
	goto n
aj:
	if l3 == 0 {
		goto am
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ay&32 == 0 {
		goto an
	}
	if ay&64 != 0 {
		goto ao
	}
	bV = 28
ap:
	K = c + bV
aq:
	fi = *(*int32)(unsafe.Add(a, uint32(l4)))
	az = *(*int32)(unsafe.Add(a, uint32(l3+256)))
	if az == 0 {
		aA = l3
		goto w
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l3+264)))
	if fj == 0 {
		goto ar
	}
	fk = *(*int32)(unsafe.Add(a, uint32(az+20)))
	aA = fk
w:
	bW = 0
	fl = Fn746(m, l3, i)
	a = m.M
	if fl < bW {
		h = bW
		goto as
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3+256)))
	if aB == 0 {
		aC = l3
		goto x
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l3+264)))
	if fm == 0 {
		goto at
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	aC = fn
x:
	h = aC + (fi - aA)
as:
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	if h == 0 {
		goto d
	}
	if i < 1 {
		L = h
		goto c
	}
	switch int32(uint32(ay)>>2)&7 + -1 {
	case 0:
		goto au
	case 1:
		goto av
	default:
	}
	ch = i & 3
	if uint32(i) < 4 {
		ck = 0
		cl = h
		goto aw
	}
	aI = 0
	Q = K
ax:
	aj = h + aI
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(fy)
	ci = 4
	fz = *(*int32)(unsafe.Add(a, uint32(Q+ci)))
	*(*uint8)(unsafe.Add(a, uint32(aj+1))) = uint8(fz)
	fA = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	*(*uint8)(unsafe.Add(a, uint32(aj+2))) = uint8(fA)
	fB = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*uint8)(unsafe.Add(a, uint32(aj+3))) = uint8(fB)
	ak = aI + ci
	if i&2147483644 != ak {
		aI = ak
		Q = Q + 16
		goto ax
	}
	cj = h + ak
	if ch == 0 {
		L = cj
		goto c
	}
	ck = ak
	cl = cj
aw:
	aJ = cl
	aK = K + ck<<2
	cm = ch
ay:
	fC = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(fC)
	cn = aJ + 1
	co = cm + -1
	if co != 0 {
		aJ = cn
		aK = aK + 4
		cm = co
		goto ay
	}
	L = cn
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = L
	goto u
s:
	e3 = Fn2996(m, l2, ac, 57)
	a = m.M
	if e3 == -1 {
		goto d
	}
	goto j
ak:
	if ac == 0 {
		goto j
	}
	goto s
al:
	bv = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bv&64 != 0 {
		aw = 127
		goto az
	}
	bw = 2
	bx = int32(uint32(bv)>>(uint(bw)%32)) & 7
	if bx == bw {
		goto aA
	}
	by = 1114111
aB:
	if bx == 1 {
		goto aC
	}
	bz = by
aD:
	aw = bz
az:
	e4 = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if uint32(e4) < uint32(aw) {
		goto aE
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	bA = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if J <= e5-bA {
		bR = bA
		goto y
	}
aE:
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e6 != 0 {
		goto z
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+32))))
	if e7 != 0 {
		goto z
	}
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l2+33))) = uint8(e8)
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	bC = c + 16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bD&64 != 0 {
		bI = 127
		goto aG
	}
	bE = 2
	bF = int32(uint32(bD)>>(uint(bE)%32)) & 7
	if bF == bE {
		goto aH
	}
	bG = 1114111
aI:
	if bF == 1 {
		goto aJ
	}
	bH = bG
aK:
	bI = bH
aG:
	*(*int32)(unsafe.Add(a, uint32(l2+12))) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if bJ&32 == 0 {
		goto aL
	}
	if bJ&64 != 0 {
		goto aM
	}
	bK = 28
aN:
	bL = c + bK
aO:
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = bL
	bM = 0
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l2+33))))
	if fa != 0 {
		bN = bM
		bO = bM
		goto aP
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bN = int32(uint32(fb)>>2) & 7
	bO = J
aP:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = bO
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = bN
	bP = l2 + 20
	fc = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = fc + J
	ax = 0
	goto t
aA:
	by = 65535
	goto aB
aC:
	bz = 255
	goto aD
A:
	ax = bU
	goto t
y:
	bS = 0
	ff = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn3044(m, ff, bR, c, bS, J)
	a = m.M
	bT = l2 + 20
	fg = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = fg + J
	bU = bS
	goto A
z:
	bQ = -1
	fd = Fn2996(m, l2, J, aw)
	a = m.M
	if fd == bQ {
		bU = bQ
		goto A
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bR = fe
	goto y
aH:
	bG = 65535
	goto aI
aJ:
	bH = 255
	goto aK
aL:
	e9 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bL = e9
	goto aO
aM:
	bK = 20
	goto aN
am:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cp + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto u
an:
	fh = *(*int32)(unsafe.Add(a, uint32(c+28)))
	K = fh
	goto aq
ao:
	bV = 20
	goto ap
ar:
	aA = az + 16
	goto w
at:
	aC = aB + 16
	goto x
au:
	b6 = i & 3
	if uint32(i) < 4 {
		cb = h
		cc = 0
		goto aR
	}
	af = 0
aS:
	ag = h + af
	ah = K + af
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ft)
	b7 = 1
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ah+b7))))
	*(*uint8)(unsafe.Add(a, uint32(ag+b7))) = uint8(fu)
	b8 = 2
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ah+b8))))
	*(*uint8)(unsafe.Add(a, uint32(ag+b8))) = uint8(fv)
	b9 = 3
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(ah+b9))))
	*(*uint8)(unsafe.Add(a, uint32(ag+b9))) = uint8(fw)
	ai = af + 4
	if i&2147483644 != ai {
		af = ai
		goto aS
	}
	ca = h + ai
	if b6 == 0 {
		L = ca
		goto c
	}
	cb = ca
	cc = ai
aR:
	cd = b6
	aG = cb
	aH = K + cc
aT:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(fx)
	ce = 1
	cf = aG + ce
	cg = cd + -1
	if cg != 0 {
		cd = cg
		aG = cf
		aH = aH + ce
		goto aT
	}
	L = cf
	goto c
av:
	bX = i & 3
	if uint32(i) < 4 {
		b1 = 0
		b2 = h
		goto aU
	}
	aD = 0
	P = K
aV:
	ad = h + aD
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(fo)
	bY = 2
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(P+bY))))
	*(*uint8)(unsafe.Add(a, uint32(ad+1))) = uint8(fp)
	bZ = 4
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(P+bZ))))
	*(*uint8)(unsafe.Add(a, uint32(ad+bY))) = uint8(fq)
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(P+6))))
	*(*uint8)(unsafe.Add(a, uint32(ad+3))) = uint8(fr)
	ae = aD + bZ
	if i&2147483644 != ae {
		aD = ae
		P = P + 8
		goto aV
	}
	b0 = h + ae
	if bX == 0 {
		L = b0
		goto c
	}
	b1 = ae
	b2 = b0
aU:
	aE = b2
	aF = K + b1<<1
	b3 = bX
aW:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(fs)
	b4 = aE + 1
	b5 = b3 + -1
	if b5 != 0 {
		aE = b4
		aF = aF + 2
		b3 = b5
		goto aW
	}
	L = b4
	goto c
Q:
	fG = base.B2i32(1 < uint32(N))
	if 1 < uint32(N) {
		goto B
	}
	fH = 0
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7])))
	if am == fH {
		goto B
	}
	fI = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7]))) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8]))) = fJ + -1
	Fn2197(m, am)
	a = m.M
	aL = am
aX:
	*(*int32)(unsafe.Add(a, uint32(aL+8))) = N<<3 | base.B2i32(N == 0)
	b = aL
	goto p
B:
	if 1 < uint32(N) {
		goto aY
	}
	cv = 1
aZ:
	W = Fn2372(m, cv<<2+12)
	a = m.M
	if W == 0 {
		fK = Fn4137(m)
		a = m.M
		b = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(W+4))) = 20189268
	cw = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < cw {
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = cw + 1
a0:
	Fn2197(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W+8))) = 1
	aL = W
	goto aX
aY:
	cv = N
	goto aZ
R:
	cx = 12
	aM = T
	E = 0
a1:
	cy = aM + -1
	aN = *(*int32)(unsafe.Add(a, uint32(l0+cx+cy<<2)))
	if E < 1 {
		an = aN
		goto C
	}
	if E == 1 {
		cC = aN
		cD = 0
		goto a2
	}
	cz = aN
	X = b + 16
	cA = 0
a3:
	cB = X + -4
	ia = int64(*(*uint32)(unsafe.Add(a, uint32(cB))))
	eo = 30
	ep = ia<<(uint(eo)%64) | base.I64_extend_i32_u(cz)
	eq = 1000000000
	er = base.I64_div_u_s(ep, eq)
	es = 3294967296
	ib = er*es + ep
	*(*uint32)(unsafe.Add(a, uint32(cB))) = uint32(ib)
	ic = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	et = ic<<(uint(eo)%64) | er&4294967295
	eu = base.I64_div_u_s(et, eq)
	id = eu*es + et
	*(*uint32)(unsafe.Add(a, uint32(X))) = uint32(id)
	aO = base.I32_wrap_i64(eu)
	aP = cA + 2
	if E&2147483646 != aP {
		cz = aO
		X = X + 8
		cA = aP
		goto a3
	}
	if E&1 == 0 {
		an = aO
		goto C
	}
	cC = aO
	cD = aP
a2:
	cE = j + cD<<2
	ie = int64(*(*uint32)(unsafe.Add(a, uint32(cE))))
	ev = ie<<30 | base.I64_extend_i32_u(cC)
	ew = base.I64_div_u_s(ev, int64(1000000000))
	ig = ew*3294967296 + ev
	*(*uint32)(unsafe.Add(a, uint32(cE))) = uint32(ig)
	an = base.I32_wrap_i64(ew)
C:
	if an == 0 {
		aR = E
		goto a4
	}
	ao = an
	aQ = b + cx + E<<2
	cF = E
a5:
	cG = 1000000000
	cH = base.I32_div_u_s(ao, cG)
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ao - cH*cG
	cI = cF + 1
	if 999999999 < uint32(ao) {
		ao = cH
		aQ = aQ + 4
		cF = cI
		goto a5
	}
	aR = cI
a4:
	fL = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = Y + 12
	cJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cJ&16 == fL {
		goto a6
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = fM & -17
	Fn4219(m, Y)
	a = m.M
a6:
	if cJ&8 == 0 {
		goto D
	}
	fN = Fn4282(m, Y)
	a = m.M
	if 0 <= fN {
		goto D
	}
	aT = -1
E:
	if aT != 0 {
		goto a7
	}
	if aM < 2 {
		aV = aR
		goto S
	}
	aM = cy
	E = aR
	goto a1
a7:
	aU = -1
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cK {
		d = aU
		goto a
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	if cL != 0 {
		d = aU
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = aU
	goto a
D:
	fO = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	fP = Fn4829(m)
	a = m.M
	if fP == 0 {
		goto F
	}
	fQ = Fn4809(m)
	a = m.M
	if fO != fQ {
		goto F
	}
	fR = Fn6924(m, Y)
	a = m.M
	if !(0 <= fR) {
		aT = -1
		goto E
	}
F:
	aT = 0
	goto E
T:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	g = cM
	goto U
V:
	cO = cN
	goto W
i:
	if l2 == 0 {
		goto a8
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if uint32(fV) < 57 {
		goto a9
	}
	if e == 0 {
		goto k
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	fX = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if fW-fX < e {
		goto G
	}
k:
	if l3 == 0 {
		goto ba
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l4)))
	c9 = gc
bb:
	da = c9 + e
	if 1 <= g {
		goto bc
	}
	df = da
	dg = 0
bd:
	gC = *(*int32)(unsafe.Add(a, uint32(j+dg<<2)))
	aq = gC
	a6 = df + -1
be:
	dh = 10
	di = base.I32_div_u_s(aq, dh)
	gD = aq - di*dh | 48
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(gD)
	dj = a6 + -1
	if 9 < uint32(aq) {
		aq = di
		a6 = dj
		goto be
	}
	dk = 0
	if R != 2 {
		G = dk
		H = dk
		goto b
	}
	gE = 45
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(gE)
	dl = 0
	G = dl
	H = dl
b:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d8 {
		goto f
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d9
	if d9 != 0 {
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, _consts[10]))
	if ea == 0 {
		goto bf
	}
	hX = *(*int32)(unsafe.Add(a, _consts[11]))
	hY = m.T0[ea].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, hX)
	a = m.M
bf:
	eb = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if eb&4 == 0 {
		goto bg
	}
	hZ = Fn4217(m, b)
	a = m.M
	if hZ == 0 {
		goto H
	}
	ec = b + -8
	bm = *(*int32)(unsafe.Add(a, uint32(ec)))
	if bm == 0 {
		goto H
	}
	ed = -4
	bn = b + ed
	h0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	ee = h0 & ed
	*(*int32)(unsafe.Add(a, uint32(ee))) = bm
	ef = bm + 4
	h1 = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = h1&3 | ee
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(ec))) = h2
	h3 = *(*int32)(unsafe.Add(a, _consts[2]))
	eg = h3 + 3824
	h4 = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = h4 + -1
	h5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = h5 & 1
H:
	h6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h6 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1342177280
f:
	if l2 == 0 {
		goto bh
	}
	ei = l2 + 20
	h8 = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = h8 + e
	goto g
Z:
	cV = -1
	goto aa
I:
	switch dm + -1 {
	case 0:
		goto bi
	case 1:
		goto bj
	default:
	}
	if l2 == 0 {
		goto bk
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	dT = *(*int32)(unsafe.Add(a, uint32(bh+16)))
	if dT&32 == 0 {
		goto bl
	}
	if dT&64 != 0 {
		goto bm
	}
	dU = 28
bn:
	dV = bh + dU
bo:
	hF = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bi = dV + hF<<2
J:
	dY = bi + e<<2
	if 1 <= g {
		goto bp
	}
	d2 = dY
	d3 = 0
bq:
	hW = *(*int32)(unsafe.Add(a, uint32(j+d3<<2)))
	at = hW
	bl = d2 + -4
br:
	d4 = 10
	d5 = base.I32_div_u_s(at, d4)
	*(*int32)(unsafe.Add(a, uint32(bl))) = at - d5*d4 | 48
	d6 = bl + -4
	if 9 < uint32(at) {
		at = d5
		bl = d6
		goto br
	}
	d7 = 1
	if R != 2 {
		G = d7
		H = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = 45
	G = d7
	H = f
	goto b
ba:
	gF = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	dm = gF
	f = 0
	goto I
a8:
	if l3 == 0 {
		goto bs
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	aY = *(*int32)(unsafe.Add(a, uint32(l3+256)))
	if aY == 0 {
		aZ = l3
		goto K
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l3+264)))
	if f0 == 0 {
		goto bt
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aY+20)))
	aZ = f1
K:
	c1 = 0
	f2 = Fn746(m, l3, e)
	a = m.M
	if f2 < c1 {
		ap = c1
		goto bu
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3+256)))
	if a0 == 0 {
		a1 = l3
		goto L
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l3+264)))
	if f3 == 0 {
		goto bv
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a0+20)))
	a1 = f4
L:
	ap = a1 + (fZ - aZ)
bu:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ap
	if ap != 0 {
		c9 = ap
		goto bb
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c2 {
		d = D
		goto a
	}
	a2 = -1
	c3 = c2 + a2
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	if c3 != 0 {
		d = a2
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = a2
	goto a
G:
	cY = -1
	fY = Fn2996(m, l2, e, 57)
	a = m.M
	if fY != cY {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cZ {
		d = cY
		goto a
	}
	aX = -1
	c0 = cZ + aX
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	if c0 != 0 {
		d = aX
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = aX
	goto a
a9:
	if e == 0 {
		goto k
	}
	goto G
bs:
	if e != 0 {
		goto bw
	}
	O = 20275416
h:
	if O != 0 {
		goto bx
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c7 {
		d = D
		goto a
	}
	a3 = -1
	c8 = c7 + a3
	*(*int32)(unsafe.Add(a, uint32(b))) = c8
	if c8 != 0 {
		d = a3
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = a3
	goto a
bt:
	aZ = aY + 16
	goto K
bv:
	a1 = a0 + 16
	goto L
bx:
	gb = *(*int32)(unsafe.Add(a, uint32(O+16)))
	dm = int32(uint32(gb)>>2) & 7
	f = O
	goto I
bw:
	c4 = 1
	if !(-1 < e) {
		f5 = 0
		f6 = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, f6, 16786371)
		a = m.M
		O = f5
		goto h
	}
	if !(uint32(e) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(c4))%32)))) {
		f7 = Fn4137(m)
		a = m.M
		O = f7
		goto h
	}
	F = Fn2372(m, 20+c4*(e+1))
	a = m.M
	if F == 0 {
		f8 = Fn4137(m)
		a = m.M
		O = f8
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 20225472
	c5 = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < c5 {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = c5 + 1
by:
	Fn2197(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(F+8))) = e
	c6 = F + 16
	f9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = f9&-256 | 4 | 64 | 32
	ga = 0
	*(*uint8)(unsafe.Add(a, uint32(F+20+e))) = uint8(ga)
	O = F
	goto h
bc:
	l = da
	a4 = j
	db = g
bz:
	v = *(*int32)(unsafe.Add(a, uint32(a4)))
	n = 10
	dc = base.I32_div_u_s(v, n)
	gd = base.I32_rem_u_s(dc, n)
	w = 48
	ge = gd | w
	*(*uint8)(unsafe.Add(a, uint32(l+-2))) = uint8(ge)
	gf = base.I32_div_u_s(v, int32(100))
	gg = base.I32_rem_u_s(gf, n)
	gh = gg | w
	*(*uint8)(unsafe.Add(a, uint32(l+-3))) = uint8(gh)
	gi = base.I32_div_u_s(v, int32(1000))
	gj = base.I32_rem_u_s(gi, n)
	gk = gj | w
	*(*uint8)(unsafe.Add(a, uint32(l+-4))) = uint8(gk)
	gl = base.I32_div_u_s(v, int32(10000))
	gm = base.I32_rem_u_s(gl, n)
	gn = gm | w
	*(*uint8)(unsafe.Add(a, uint32(l+-5))) = uint8(gn)
	gp = base.I32_div_u_s(v, int32(100000))
	gq = base.I32_rem_u_s(gp, n)
	gr = gq | w
	*(*uint8)(unsafe.Add(a, uint32(l+-6))) = uint8(gr)
	gs = base.I32_div_u_s(v, int32(1000000))
	gt = base.I32_rem_u_s(gs, n)
	gu = gt | w
	*(*uint8)(unsafe.Add(a, uint32(l+-7))) = uint8(gu)
	gv = base.I32_div_u_s(v, int32(10000000))
	gw = base.I32_rem_u_s(gv, n)
	gx = gw | w
	*(*uint8)(unsafe.Add(a, uint32(l+-8))) = uint8(gx)
	a5 = l + -9
	gy = base.I32_div_u_s(v, int32(100000000))
	gz = base.I32_rem_u_s(gy, n)
	gA = gz | w
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(gA)
	dd = -1
	gB = v - dc*n | w
	*(*uint8)(unsafe.Add(a, uint32(l+dd))) = uint8(gB)
	de = db + dd
	if de != 0 {
		l = a5
		a4 = a4 + 4
		db = de
		goto bz
	}
	df = a5
	dg = g
	goto bd
bj:
	if l2 == 0 {
		goto bA
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	dD = *(*int32)(unsafe.Add(a, uint32(bc+16)))
	if dD&32 == 0 {
		goto bB
	}
	if dD&64 != 0 {
		goto bC
	}
	dE = 28
bD:
	dF = bc + dE
bE:
	hb = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	bd = dF + hb<<1
M:
	dI = 1
	dJ = bd + e<<(uint(dI)%32)
	if dI <= g {
		goto bF
	}
	dN = dJ
	dO = 0
bG:
	hB = *(*int32)(unsafe.Add(a, uint32(j+dO<<2)))
	as = hB
	bg = dN + -2
bH:
	dP = 10
	dQ = base.I32_div_u_s(as, dP)
	hC = as - dQ*dP | 48
	*(*uint16)(unsafe.Add(a, uint32(bg))) = uint16(hC)
	dR = bg + -2
	if 9 < uint32(as) {
		as = dQ
		bg = dR
		goto bH
	}
	dS = 1
	if R != 2 {
		G = dS
		H = f
		goto b
	}
	hD = 45
	*(*uint16)(unsafe.Add(a, uint32(dR))) = uint16(hD)
	G = dS
	H = f
	goto b
bi:
	if l2 == 0 {
		goto bI
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	dn = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	if dn&32 == 0 {
		goto bJ
	}
	if dn&64 != 0 {
		goto bK
	}
	do = 28
bL:
	dp = a7 + do
bM:
	gH = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	a8 = dp + gH
N:
	ds = a8 + e
	if 1 <= g {
		goto bN
	}
	dx = ds
	dy = 0
bO:
	g7 = *(*int32)(unsafe.Add(a, uint32(j+dy<<2)))
	ar = g7
	bb = dx + -1
bP:
	dz = 10
	dA = base.I32_div_u_s(ar, dz)
	g8 = ar - dA*dz | 48
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(g8)
	dB = bb + -1
	if 9 < uint32(ar) {
		ar = dA
		bb = dB
		goto bP
	}
	dC = 1
	if R != 2 {
		G = dC
		H = f
		goto b
	}
	g9 = 45
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(g9)
	G = dC
	H = f
	goto b
bI:
	dq = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if dq&32 == 0 {
		goto bQ
	}
	if dq&64 != 0 {
		goto bR
	}
	dr = 28
bS:
	a8 = f + dr
	goto N
bJ:
	gG = *(*int32)(unsafe.Add(a, uint32(a7+28)))
	dp = gG
	goto bM
bK:
	do = 20
	goto bL
bQ:
	gI = *(*int32)(unsafe.Add(a, uint32(f+28)))
	a8 = gI
	goto N
bR:
	dr = 20
	goto bS
bN:
	o = ds
	a9 = j
	dt = g
bT:
	x = *(*int32)(unsafe.Add(a, uint32(a9)))
	p = 10
	du = base.I32_div_u_s(x, p)
	gJ = base.I32_rem_u_s(du, p)
	y = 48
	gK = gJ | y
	*(*uint8)(unsafe.Add(a, uint32(o+-2))) = uint8(gK)
	gL = base.I32_div_u_s(x, int32(100))
	gM = base.I32_rem_u_s(gL, p)
	gN = gM | y
	*(*uint8)(unsafe.Add(a, uint32(o+-3))) = uint8(gN)
	gO = base.I32_div_u_s(x, int32(1000))
	gP = base.I32_rem_u_s(gO, p)
	gQ = gP | y
	*(*uint8)(unsafe.Add(a, uint32(o+-4))) = uint8(gQ)
	gR = base.I32_div_u_s(x, int32(10000))
	gS = base.I32_rem_u_s(gR, p)
	gT = gS | y
	*(*uint8)(unsafe.Add(a, uint32(o+-5))) = uint8(gT)
	gU = base.I32_div_u_s(x, int32(100000))
	gV = base.I32_rem_u_s(gU, p)
	gW = gV | y
	*(*uint8)(unsafe.Add(a, uint32(o+-6))) = uint8(gW)
	gX = base.I32_div_u_s(x, int32(1000000))
	gY = base.I32_rem_u_s(gX, p)
	gZ = gY | y
	*(*uint8)(unsafe.Add(a, uint32(o+-7))) = uint8(gZ)
	g0 = base.I32_div_u_s(x, int32(10000000))
	g1 = base.I32_rem_u_s(g0, p)
	g2 = g1 | y
	*(*uint8)(unsafe.Add(a, uint32(o+-8))) = uint8(g2)
	ba = o + -9
	g3 = base.I32_div_u_s(x, int32(100000000))
	g4 = base.I32_rem_u_s(g3, p)
	g5 = g4 | y
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(g5)
	dv = -1
	g6 = x - du*p | y
	*(*uint8)(unsafe.Add(a, uint32(o+dv))) = uint8(g6)
	dw = dt + dv
	if dw != 0 {
		o = ba
		a9 = a9 + 4
		dt = dw
		goto bT
	}
	dx = ba
	dy = g
	goto bO
bA:
	dG = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if dG&32 == 0 {
		goto bU
	}
	if dG&64 != 0 {
		goto bV
	}
	dH = 28
bW:
	bd = f + dH
	goto M
bB:
	ha = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	dF = ha
	goto bE
bC:
	dE = 20
	goto bD
bU:
	hc = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bd = hc
	goto M
bV:
	dH = 20
	goto bW
bF:
	q = dJ
	be = j
	dK = g
bX:
	z = *(*int32)(unsafe.Add(a, uint32(be)))
	r = 10
	dL = base.I32_div_u_s(z, r)
	hd = base.I32_rem_u_s(dL, r)
	A = 48
	he = hd | A
	*(*uint16)(unsafe.Add(a, uint32(q+-4))) = uint16(he)
	hf = base.I32_div_u_s(z, int32(100))
	hg = base.I32_rem_u_s(hf, r)
	hh = hg | A
	*(*uint16)(unsafe.Add(a, uint32(q+-6))) = uint16(hh)
	hi = base.I32_div_u_s(z, int32(1000))
	hj = base.I32_rem_u_s(hi, r)
	hk = hj | A
	*(*uint16)(unsafe.Add(a, uint32(q+-8))) = uint16(hk)
	hl = base.I32_div_u_s(z, int32(10000))
	hm = base.I32_rem_u_s(hl, r)
	hn = hm | A
	*(*uint16)(unsafe.Add(a, uint32(q+-10))) = uint16(hn)
	ho = base.I32_div_u_s(z, int32(100000))
	hp = base.I32_rem_u_s(ho, r)
	hq = hp | A
	*(*uint16)(unsafe.Add(a, uint32(q+-12))) = uint16(hq)
	hr = base.I32_div_u_s(z, int32(1000000))
	hs = base.I32_rem_u_s(hr, r)
	ht = hs | A
	*(*uint16)(unsafe.Add(a, uint32(q+-14))) = uint16(ht)
	hu = base.I32_div_u_s(z, int32(10000000))
	hv = base.I32_rem_u_s(hu, r)
	hw = hv | A
	*(*uint16)(unsafe.Add(a, uint32(q+-16))) = uint16(hw)
	bf = q + -18
	hx = base.I32_div_u_s(z, int32(100000000))
	hy = base.I32_rem_u_s(hx, r)
	hz = hy | A
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(hz)
	hA = z - dL*r | A
	*(*uint16)(unsafe.Add(a, uint32(q+-2))) = uint16(hA)
	dM = dK + -1
	if dM != 0 {
		q = bf
		be = be + 4
		dK = dM
		goto bX
	}
	dN = bf
	dO = g
	goto bG
bk:
	dW = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if dW&32 == 0 {
		goto bY
	}
	if dW&64 != 0 {
		goto bZ
	}
	dX = 28
b0:
	bi = f + dX
	goto J
bl:
	hE = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	dV = hE
	goto bo
bm:
	dU = 20
	goto bn
bY:
	hG = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bi = hG
	goto J
bZ:
	dX = 20
	goto b0
bp:
	s = dY
	bj = j
	dZ = g
b1:
	B = *(*int32)(unsafe.Add(a, uint32(bj)))
	t = 10
	d0 = base.I32_div_u_s(B, t)
	hH = base.I32_rem_u_s(d0, t)
	C = 48
	*(*int32)(unsafe.Add(a, uint32(s+-8))) = hH | C
	hI = base.I32_div_u_s(B, int32(100))
	hJ = base.I32_rem_u_s(hI, t)
	*(*int32)(unsafe.Add(a, uint32(s+-12))) = hJ | C
	hK = base.I32_div_u_s(B, int32(1000))
	hL = base.I32_rem_u_s(hK, t)
	*(*int32)(unsafe.Add(a, uint32(s+-16))) = hL | C
	hM = base.I32_div_u_s(B, int32(10000))
	hN = base.I32_rem_u_s(hM, t)
	*(*int32)(unsafe.Add(a, uint32(s+-20))) = hN | C
	hO = base.I32_div_u_s(B, int32(100000))
	hP = base.I32_rem_u_s(hO, t)
	*(*int32)(unsafe.Add(a, uint32(s+-24))) = hP | C
	hQ = base.I32_div_u_s(B, int32(1000000))
	hR = base.I32_rem_u_s(hQ, t)
	*(*int32)(unsafe.Add(a, uint32(s+-28))) = hR | C
	hS = base.I32_div_u_s(B, int32(10000000))
	hT = base.I32_rem_u_s(hS, t)
	*(*int32)(unsafe.Add(a, uint32(s+-32))) = hT | C
	bk = s + -36
	hU = base.I32_div_u_s(B, int32(100000000))
	hV = base.I32_rem_u_s(hU, t)
	*(*int32)(unsafe.Add(a, uint32(bk))) = hV | C
	*(*int32)(unsafe.Add(a, uint32(s+-4))) = B - d0*t | C
	d1 = dZ + -1
	if d1 != 0 {
		s = bk
		bj = bj + 4
		dZ = d1
		goto b1
	}
	d2 = bk
	d3 = g
	goto bq
bg:
	if 15 < uint32(eb) {
		goto b2
	}
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	eh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[8])))
	if !(99 < uint32(eh)) {
		h7 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7])))
		*(*int32)(unsafe.Add(a, uint32(b))) = h7
		*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[8]))) = eh + 1
		*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7]))) = b
		goto f
	}
b2:
	Fn2375(m, b)
	a = m.M
	goto f
bh:
	if G == 0 {
		h9 = *(*int32)(unsafe.Add(a, uint32(l4)))
		*(*int32)(unsafe.Add(a, uint32(l4))) = h9 + e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	goto g
}
func Fn1758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, gB, b, b9, gC, gD, ca, S, T, U, q, V, o, gE, cb, cc int32
	var gF, cd, ce, gG, r, s, gH, gI, gJ, gK, W, X, gL, gM, cf, z int32
	var gN, cg, aS, g, aT, gO, ch, aU, ci, cj, gP, A, aV, ck, gQ, gR int32
	var gS, gT, gU, gV, aW, cl, aX, cm, gW, B, aY, cn, gX, gY, gZ, g0 int32
	var g1, g2, aZ, Y, a0, co, a1, cp, g3, cq, cr, cs, Z, ct, g4, C int32
	var a2, cu, g5, g6, g7, g8, g9, ha, a3, cv, cw, aa, cx, cy, cz, D int32
	var a4, cA, cB, cC, a5, cD, cE, cF, cG, cH, hb, cI, a6, hc, k, t int32
	var hd, he, hf, hg, ab, ac, hh, hi, cJ, E, hj, cK, a7, e, cL, hk int32
	var cM, hl, hm, hn, ho, ad, ae, hp, hq, cN, F, hr, cO, a8, d, a9 int32
	var af, ag, ah, G, cP, i, cQ, hs, cR, cS, ba, H, cT, I, cU, ai int32
	var cV, cW, cX, ht, hu, cY, cZ, hv, c0, hw, c1, bb, c2, bc, c3, c4 int32
	var bd, c5, c6, c7, c8, c9, da, hx, hy, db, be, dc, aj, dd, bf, hz int32
	var de, df, dg, dh, di, hA, hB, hC, bg, hD, dj, bh, dk, bi, hE, dl int32
	var dm, hF, hG, hH, dn, hI, hJ, hK, ak, do, hL, dp, dq, dr, ds, hM int32
	var hN, dt, hO, du, bj, dv, bk, hP, dw, dx, hQ, hR, hS, dy, hT, hU int32
	var hV, al, dz, hW, dA, bl, dB, dC, am, bm, hX, dD, dE, l, dF, dG int32
	var hY, bn, an, dH, u, ao, dI, dJ, dK, dL, bo, dM, bp, dN, bq, dO int32
	var dP, ap, br, hZ, dQ, dR, bs, dS, bt, dT, dU, aq, bu, h0, dV, dW int32
	var ar, dX, h1, bv, dY, bw, dZ, d0, h2, bx, as, d1, v, at, d2, d3 int32
	var d4, d5, by, d6, bz, d7, bA, d8, d9, au, bB, h3, ea, eb, bC, ec int32
	var bD, ed, ee, av, bE, h4, ef, eg, aw, eh, w, h5, h6, h7, h8, ax int32
	var ay, h9, ia, ei, J, ib, ej, bF, j, bG, bH, f, ek, az, aA, el int32
	var em, en, ic, eo, id, ep, eq, ie, er, es, et, bI, bJ, h, eu, ev int32
	var ew, ex, ig, ey, ez, aB, eA, eB, eC, p, K, ih, y, eD, eE, eF int32
	var L, aC, eG, eH, eI, eJ, ii, ij, eK, eL, ik, eM, eN, il, eO, eP int32
	var eQ, eR, bK, eS, eT, eU, eV, im, in, eW, eX, eY, aD, bL, io, eZ int32
	var e0, e1, e2, ip, iq, ir, bM, is, e3, bN, e4, bO, it, e5, e6, iu int32
	var iv, iw, e7, ix, iy, iz, aE, e8, iA, e9, bP, N, fa, fb, O, aF int32
	var fc, fd, fe, ff, iB, iC, fg, fh, iD, fi, fj, iE, fk, fl, fm, fn int32
	var bQ, fo, fp, fq, fr, iF, iG, fs, ft, fu, aG, bR, iH, fv, fw, fx int32
	var fy, iI, iJ, iK, bS, iL, fz, bT, fA, bU, iM, fB, fC, iN, iO, iP int32
	var fD, iQ, iR, iS, aH, fE, iT, n, fF, fG, fH, fI, fJ, fK, aI, bV int32
	var aJ, fL, iU, x, fM, fN, fO, fP, aK, P, iV, iW, fQ, fR, fS, fT int32
	var iX, fU, iY, fV, bW, fW, bX, fX, fY, fZ, f0, iZ, i0, f1, bY, f2 int32
	var bZ, aL, i1, f3, f4, b0, f5, b1, f6, f7, b2, aM, i2, f8, f9, ga int32
	var gb, aN, gc, gd, aO, ge, gf, aP, gg, gh, Q, aQ, gi, gj, gk, gl int32
	var b3, gm, b4, gn, gp, aR, b5, i3, gq, gr, c int32
	var i4, gs, i5, i6, gt, b6, b7, i7, gu, gv, gw, i8, i9, gx, gy, b8 int64
	var ja, gz, gA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = gE, gJ, gN, hf, hj, hn, hr, hB, hN, h1, h7, ib, iq, iJ
	R = 0
	gB = m.G0
	b = gB - 16
	m.G0 = b
	b9 = 8
	gC = *(*int32)(unsafe.Add(a, uint32(l0+b9)))
	gD = *(*int32)(unsafe.Add(a, uint32(l1+b9)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	ca = 3
	S = int32(uint32(gC) >> (uint(ca) % 32))
	T = int32(uint32(gD) >> (uint(ca) % 32))
	if uint32(S) <= uint32(T) {
		U = S
		q = l1
		V = T
		o = l0
		goto Y
	}
	U = T
	q = l0
	V = S
	o = l1
Y:
	gE = base.B2i32(l1 == l0)
	if l1 == l0 {
		goto Z
	}
	cb = 70
aa:
	if uint32(cb) < uint32(U) {
		goto ab
	}
	if U != 0 {
		goto ac
	}
	c = 20252432
a:
	m.G0 = b + 16
	return c
c:
	gm = *(*int32)(unsafe.Add(a, uint32(g+8)))
	b4 = int32(uint32(gm) >> 3)
	if b4 == 0 {
		c = g
		goto a
	}
	gn = 3
	gp = b4<<2 + 8
	aR = 0
	b5 = b4<<(uint(gn)%32) | gm&gn
ad:
	i3 = *(*int32)(unsafe.Add(a, uint32(g+gp+aR)))
	if i3 != 0 {
		goto ae
	}
	gq = aR + -4
	if gp+gq != 8 {
		aR = gq
		b5 = b5 + -8
		goto ad
	}
	gr = 1
af:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = gr
	c = g
	goto a
o:
	Fn2144(m, b3)
	a = m.M
	c = 0
	goto a
ab:
	if uint32(V) < uint32(U<<1) {
		goto ag
	}
	cH = 8
	hb = *(*int32)(unsafe.Add(a, uint32(q+cH)))
	cI = 3
	a6 = int32(uint32(hb) >> (uint(cI) % 32))
	hc = *(*int32)(unsafe.Add(a, uint32(o+cH)))
	k = int32(uint32(hc) >> (uint(cI) % 32))
	t = a6 + k
	if t < 536870909 {
		goto ah
	}
	hd = 0
	he = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, he, 16870112)
	a = m.M
	e = hd
t:
	if e != 0 {
		goto ai
	}
	c = 0
	goto a
Z:
	cb = 140
	goto aa
ac:
	cc = 8
	gF = *(*int32)(unsafe.Add(a, uint32(q+cc)))
	cd = 3
	ce = int32(uint32(gF) >> (uint(cd) % 32))
	gG = *(*int32)(unsafe.Add(a, uint32(o+cc)))
	r = int32(uint32(gG) >> (uint(cd) % 32))
	s = ce + r
	if s < 536870909 {
		goto aj
	}
	gH = 0
	gI = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, gI, 16870112)
	a = m.M
	g = gH
u:
	if g == 0 {
		c = 0
		goto a
	}
	aT = g + 12
	gO = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ch = int32(uint32(gO)>>1) & 2147483644
	if ch == 0 {
		goto ak
	}
	base.MemoryFill(m, aT, int32(0), ch)
ak:
	if l1 == l0 {
		goto al
	}
	if r == 0 {
		goto c
	}
	aU = q + 12
	ci = aU + ce<<2
	if uint32(aU) < uint32(ci) {
		goto am
	}
	cj = r
an:
	gP = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	aV = A + 12
	ck = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ck&16 == gP {
		goto ao
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = gQ & -17
	Fn4219(m, A)
	a = m.M
ao:
	if ck&8 == 0 {
		goto v
	}
	gR = Fn4282(m, A)
	a = m.M
	if 0 <= gR {
		goto v
	}
	aW = -1
w:
	if aW != 0 {
		goto x
	}
	cl = cj + -1
	if cl != 0 {
		cj = cl
		goto an
	}
	goto c
aj:
	gJ = base.B2i32(1 < uint32(s))
	if 1 < uint32(s) {
		goto y
	}
	gK = 0
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	if X == gK {
		goto y
	}
	gL = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7]))) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[8]))) = gM + -1
	Fn2197(m, X)
	a = m.M
	aS = X
ap:
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = s<<3 | base.B2i32(s == 0)
	g = aS
	goto u
y:
	if 1 < uint32(s) {
		goto aq
	}
	cf = 1
ar:
	z = Fn2372(m, cf<<2+12)
	a = m.M
	if z == 0 {
		gN = Fn4137(m)
		a = m.M
		g = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 20189268
	cg = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < cg {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = cg + 1
as:
	Fn2197(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 1
	aS = z
	goto ap
aq:
	cf = s
	goto ar
x:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	if cF <= 1073741823 {
		goto at
	}
	c = 0
	goto a
al:
	if r == 0 {
		goto c
	}
	cr = o + 12
	cs = cr + r<<2
	Z = 0
au:
	ct = cr + Z<<2
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(ct))))
	g4 = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	a2 = C + 12
	cu = *(*int32)(unsafe.Add(a, uint32(a2)))
	if cu&16 == g4 {
		goto av
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = g5 & -17
	Fn4219(m, C)
	a = m.M
av:
	if cu&8 == 0 {
		goto z
	}
	g6 = Fn4282(m, C)
	a = m.M
	if 0 <= g6 {
		goto z
	}
	a3 = -1
A:
	if a3 == 0 {
		goto aw
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if cv <= 1073741823 {
		goto ax
	}
	c = 0
	goto a
am:
	aX = 0
ay:
	cm = aX << 2
	i4 = int64(*(*uint32)(unsafe.Add(a, uint32(o+12+cm))))
	gW = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = B + 12
	cn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cn&16 == gW {
		goto az
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = gX & -17
	Fn4219(m, B)
	a = m.M
az:
	if cn&8 == 0 {
		goto B
	}
	gY = Fn4282(m, B)
	a = m.M
	if 0 <= gY {
		goto B
	}
	aZ = -1
C:
	if aZ != 0 {
		goto x
	}
	Y = aT + cm
	a0 = aU
	gs = 0
aA:
	i5 = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	i6 = int64(*(*uint32)(unsafe.Add(a, uint32(a0))))
	gt = gs + i5 + i6*i4
	*(*int32)(unsafe.Add(a, uint32(Y))) = base.I32_wrap_i64(gt) & 1073741823
	b6 = int64(uint64(gt) >> 30)
	co = 4
	a1 = Y + co
	cp = a0 + co
	if uint32(cp) < uint32(ci) {
		Y = a1
		a0 = cp
		gs = b6
		goto aA
	}
	if b6 == 0 {
		goto aB
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = g3 + base.I32_wrap_i64(b6)&1073741823
aB:
	cq = aX + 1
	if cq == r {
		goto c
	}
	aX = cq
	goto ay
v:
	gS = *(*int32)(unsafe.Add(a, uint32(A+8)))
	gT = Fn4829(m)
	a = m.M
	if gT == 0 {
		goto D
	}
	gU = Fn4809(m)
	a = m.M
	if gS != gU {
		goto D
	}
	gV = Fn6924(m, A)
	a = m.M
	if !(0 <= gV) {
		aW = -1
		goto w
	}
D:
	aW = 0
	goto w
B:
	gZ = *(*int32)(unsafe.Add(a, uint32(B+8)))
	g0 = Fn4829(m)
	a = m.M
	if g0 == 0 {
		goto E
	}
	g1 = Fn4809(m)
	a = m.M
	if gZ != g1 {
		goto E
	}
	g2 = Fn6924(m, B)
	a = m.M
	if !(0 <= g2) {
		aZ = -1
		goto C
	}
E:
	aZ = 0
	goto C
aw:
	aa = aT + Z<<3
	i7 = int64(*(*uint32)(unsafe.Add(a, uint32(aa))))
	gu = b7*b7 + i7
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.I32_wrap_i64(gu) & 1073741823
	cx = 4
	cy = aa + cx
	gv = int64(uint64(gu) >> 30)
	cz = ct + cx
	if uint32(cs) <= uint32(cz) {
		a5 = cy
		cD = aa
		b8 = gv
		goto aC
	}
	D = cy
	a4 = cz
	gw = gv
aD:
	i8 = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	i9 = int64(*(*uint32)(unsafe.Add(a, uint32(a4))))
	gx = gw + i8 + b7<<1*i9
	*(*int32)(unsafe.Add(a, uint32(D))) = base.I32_wrap_i64(gx) & 1073741823
	gy = int64(uint64(gx) >> 30)
	cA = 4
	cB = D + cA
	cC = a4 + cA
	if uint32(cC) < uint32(cs) {
		D = cB
		a4 = cC
		gw = gy
		goto aD
	}
	a5 = cB
	cD = D + 0
	b8 = gy
aC:
	if b8 == 0 {
		goto F
	}
	ja = int64(*(*uint32)(unsafe.Add(a, uint32(a5))))
	gz = b8 + ja
	*(*int32)(unsafe.Add(a, uint32(a5))) = base.I32_wrap_i64(gz) & 1073741823
	gA = int64(uint64(gz) >> 30)
	if gA == 0 {
		goto F
	}
	*(*uint32)(unsafe.Add(a, uint32(cD+8))) = uint32(gA)
F:
	cE = Z + 1
	if cE == r {
		goto c
	}
	Z = cE
	goto au
z:
	g7 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	g8 = Fn4829(m)
	a = m.M
	if g8 == 0 {
		goto G
	}
	g9 = Fn4809(m)
	a = m.M
	if g7 != g9 {
		goto G
	}
	ha = Fn6924(m, C)
	a = m.M
	if !(0 <= ha) {
		a3 = -1
		goto A
	}
G:
	a3 = 0
	goto A
ax:
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cw
	if cw == 0 {
		b3 = g
		goto o
	}
	c = 0
	goto a
at:
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cG
	if cG == 0 {
		b3 = g
		goto o
	}
	c = 0
	goto a
aE:
	gk = *(*int32)(unsafe.Add(a, uint32(e)))
	if gk <= 1073741823 {
		goto aF
	}
	c = 0
	goto a
ag:
	l = int32(uint32(V) >> 1)
	dF = 8
	dG = -1
	hY = *(*int32)(unsafe.Add(a, uint32(o+dF)))
	bn = int32(uint32(hY) >> 3)
	if uint32(bn) < uint32(l) {
		goto aG
	}
	an = l
aH:
	dH = bn - an
	u = Fn1646(m, dH)
	a = m.M
	if u == 0 {
		ar = dG
		goto i
	}
	ao = Fn1646(m, an)
	a = m.M
	if ao != 0 {
		goto aI
	}
	dI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dI {
		ar = dG
		goto i
	}
	dJ = -1
	dK = dI + dJ
	*(*int32)(unsafe.Add(a, uint32(u))) = dK
	if dK != 0 {
		ar = dJ
		goto i
	}
	Fn2144(m, u)
	a = m.M
	dX = -1
aJ:
	if dX < 0 {
		goto d
	}
	h1 = base.B2i32(l1 != l0)
	if l1 != l0 {
		goto aK
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dY {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dY + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dZ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dZ + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
aN:
	w = T + S
	if w < 536870909 {
		goto aO
	}
	h5 = 0
	h6 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, h6, 16870112)
	a = m.M
	j = h5
H:
	if j == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = Fn1758(m, bG, bH)
	a = m.M
	if f == 0 {
		goto b
	}
	ek = 12
	az = j + ek
	aA = V & 536870910
	el = az + aA<<2
	em = f + ek
	en = f + 8
	ic = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = int32(uint32(ic)>>1) & 2147483644
	if eo == 0 {
		goto aP
	}
	base.MemoryCopy(m, el, em, eo)
aP:
	id = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ep = 3
	eq = int32(uint32(id) >> (uint(ep) % 32))
	ie = *(*int32)(unsafe.Add(a, uint32(en)))
	er = int32(uint32(ie) >> (uint(ep) % 32))
	es = er + aA
	if eq == es {
		goto I
	}
	et = (eq - es) << 2
	if et == 0 {
		goto I
	}
	base.MemoryFill(m, el+er<<2, int32(0), et)
I:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	h = Fn1758(m, bI, bJ)
	a = m.M
	if h != 0 {
		goto aQ
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eu {
		goto b
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ev
	if ev == 0 {
		fK = f
		goto J
	}
b:
	ga = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ga {
		goto d
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gb
	if gb != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aN == 0 {
		goto p
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gc {
		goto p
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gd
	if gd != 0 {
		goto p
	}
	Fn2144(m, aN)
	a = m.M
p:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aO == 0 {
		goto q
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ge {
		goto q
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gf
	if gf != 0 {
		goto q
	}
	Fn2144(m, aO)
	a = m.M
q:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aP == 0 {
		goto r
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gg {
		goto r
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gh
	if gh != 0 {
		goto r
	}
	Fn2144(m, aP)
	a = m.M
r:
	Q = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aQ == Q {
		c = Q
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gi {
		c = Q
		goto a
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gj
	if gj != 0 {
		c = Q
		goto a
	}
	Fn2144(m, aQ)
	a = m.M
	c = Q
	goto a
ai:
	cL = e + 12
	hk = *(*int32)(unsafe.Add(a, uint32(e+8)))
	cM = int32(uint32(hk)>>1) & 2147483644
	if cM == 0 {
		goto aR
	}
	base.MemoryFill(m, cL, int32(0), cM)
aR:
	if k < 536870909 {
		goto aS
	}
	hl = 0
	hm = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, hm, 16870112)
	a = m.M
	d = hl
K:
	if d == 0 {
		goto aE
	}
	if a6 == 0 {
		goto aT
	}
	a9 = 12
	af = a6
	ag = 0
aU:
	ah = ag << 2
	if af < k {
		goto aV
	}
	G = k
aW:
	cP = G << 2
	if cP == 0 {
		goto aX
	}
	base.MemoryCopy(m, d+a9, q+a9+ah, cP)
aX:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = G << 3
	i = Fn1758(m, o, d)
	a = m.M
	if i == 0 {
		goto aY
	}
	cQ = 8
	hs = *(*int32)(unsafe.Add(a, uint32(e+cQ)))
	cR = 0
	cS = i + cQ
	ba = *(*int32)(unsafe.Add(a, uint32(cS)))
	H = int32(uint32(ba) >> 3)
	switch H {
	case 0:
		goto j
	case 1:
		c7 = cR
		c8 = cR
		goto aZ
	default:
	}
	cT = 0
	I = e + 16 + ah
	cU = cT
	ai = i + 16
	cV = cT
a0:
	cW = -4
	cX = I + cW
	ht = *(*int32)(unsafe.Add(a, uint32(cX)))
	hu = *(*int32)(unsafe.Add(a, uint32(ai+cW)))
	cY = ht + cU + hu
	cZ = 1073741823
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY & cZ
	hv = *(*int32)(unsafe.Add(a, uint32(I)))
	c0 = 30
	hw = *(*int32)(unsafe.Add(a, uint32(ai)))
	c1 = hv + int32(uint32(cY)>>(uint(c0)%32)) + hw
	*(*int32)(unsafe.Add(a, uint32(I))) = c1 & cZ
	bb = int32(uint32(c1) >> (uint(c0) % 32))
	c2 = 8
	bc = cV + 2
	if H&536870910 != bc {
		I = I + c2
		cU = bb
		ai = ai + c2
		cV = bc
		goto a0
	}
	if ba&8 == 0 {
		be = bb
		goto a1
	}
	c7 = bb
	c8 = bc
aZ:
	c9 = c8 << 2
	da = cL + ah + c9
	hx = *(*int32)(unsafe.Add(a, uint32(da)))
	hy = *(*int32)(unsafe.Add(a, uint32(i+12+c9)))
	db = hx + c7 + hy
	*(*int32)(unsafe.Add(a, uint32(da))) = db & 1073741823
	be = int32(uint32(db) >> 30)
a1:
	dc = int32(uint32(hs)>>3) - ag
	if dc <= H {
		goto j
	}
	if be == 0 {
		goto j
	}
	aj = e + a9 + (ah + H<<2)
	dd = be
	bf = H + 1
a2:
	hz = *(*int32)(unsafe.Add(a, uint32(aj)))
	de = hz + dd
	*(*int32)(unsafe.Add(a, uint32(aj))) = de & 1073741823
	df = int32(uint32(de) >> 30)
	if df == 0 {
		goto j
	}
	if bf < dc {
		aj = aj + 4
		dd = df
		bf = bf + 1
		goto a2
	}
j:
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		goto e
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		goto e
	}
	di = *(*int32)(unsafe.Add(a, _consts[10]))
	if di == 0 {
		bg = ba
		goto a3
	}
	hA = *(*int32)(unsafe.Add(a, _consts[11]))
	hB = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, i, 1, hA)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(cS)))
	bg = hC
a3:
	if bg&4 == 0 {
		goto a4
	}
	hD = Fn4217(m, i)
	a = m.M
	if hD == 0 {
		goto L
	}
	dj = i + -8
	bh = *(*int32)(unsafe.Add(a, uint32(dj)))
	if bh == 0 {
		goto L
	}
	dk = -4
	bi = i + dk
	hE = *(*int32)(unsafe.Add(a, uint32(bi)))
	dl = hE & dk
	*(*int32)(unsafe.Add(a, uint32(dl))) = bh
	dm = bh + 4
	hF = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = hF&3 | dl
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(dj))) = hG
	hH = *(*int32)(unsafe.Add(a, _consts[2]))
	dn = hH + 3824
	hI = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = hI + -1
	hJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = hJ & 1
L:
	hK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hK {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1342177280
e:
	dp = af - G
	if dp != 0 {
		af = dp
		ag = G + ag
		goto aU
	}
aT:
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dq {
		goto f
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dr
	if dr != 0 {
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, _consts[10]))
	if ds == 0 {
		goto a5
	}
	hM = *(*int32)(unsafe.Add(a, _consts[11]))
	hN = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, hM)
	a = m.M
a5:
	dt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if dt&4 == 0 {
		goto a6
	}
	hO = Fn4217(m, d)
	a = m.M
	if hO == 0 {
		goto M
	}
	du = d + -8
	bj = *(*int32)(unsafe.Add(a, uint32(du)))
	if bj == 0 {
		goto M
	}
	dv = -4
	bk = d + dv
	hP = *(*int32)(unsafe.Add(a, uint32(bk)))
	dw = hP & dv
	*(*int32)(unsafe.Add(a, uint32(dw))) = bj
	dx = bj + 4
	hQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = hQ&3 | dw
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(du))) = hR
	hS = *(*int32)(unsafe.Add(a, _consts[2]))
	dy = hS + 3824
	hT = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = hT + -1
	hU = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = hU & 1
M:
	hV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hV {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1342177280
f:
	dA = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bl = int32(uint32(dA) >> 3)
	if bl == 0 {
		c = e
		goto a
	}
	dB = 3
	dC = bl<<2 + 8
	am = 0
	bm = bl<<(uint(dB)%32) | dA&dB
a7:
	hX = *(*int32)(unsafe.Add(a, uint32(e+dC+am)))
	if hX != 0 {
		goto a8
	}
	dD = am + -4
	if dC+dD != 8 {
		am = dD
		bm = bm + -8
		goto a7
	}
	dE = 1
a9:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = dE
	c = e
	goto a
ah:
	hf = base.B2i32(1 < uint32(t))
	if 1 < uint32(t) {
		goto N
	}
	hg = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7])))
	if ac == hg {
		goto N
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7]))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[8]))) = hi + -1
	Fn2197(m, ac)
	a = m.M
	a7 = ac
ba:
	*(*int32)(unsafe.Add(a, uint32(a7+8))) = t<<3 | base.B2i32(t == 0)
	e = a7
	goto t
N:
	if 1 < uint32(t) {
		goto bb
	}
	cJ = 1
bc:
	E = Fn2372(m, cJ<<2+12)
	a = m.M
	if E == 0 {
		hj = Fn4137(m)
		a = m.M
		e = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 20189268
	cK = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < cK {
		goto bd
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = cK + 1
bd:
	Fn2197(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E+8))) = 1
	a7 = E
	goto ba
bb:
	cJ = t
	goto bc
aS:
	hn = base.B2i32(1 < uint32(k))
	if 1 < uint32(k) {
		goto O
	}
	ho = 0
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	if ae == ho {
		goto O
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7]))) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[8]))) = hq + -1
	Fn2197(m, ae)
	a = m.M
	a8 = ae
be:
	*(*int32)(unsafe.Add(a, uint32(a8+8))) = k<<3 | base.B2i32(k == 0)
	d = a8
	goto K
O:
	if 1 < uint32(k) {
		goto bf
	}
	cN = 1
bg:
	F = Fn2372(m, cN<<2+12)
	a = m.M
	if F == 0 {
		hr = Fn4137(m)
		a = m.M
		d = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 20189268
	cO = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < cO {
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = cO + 1
bh:
	Fn2197(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F+8))) = 1
	a8 = F
	goto be
bf:
	cN = k
	goto bg
aV:
	G = af
	goto aW
aY:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c3 {
		goto P
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c4
	if c4 != 0 {
		goto P
	}
	Fn2144(m, e)
	a = m.M
P:
	bd = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c5 {
		c = bd
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c6
	if c6 != 0 {
		c = bd
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = bd
	goto a
a4:
	if 15 < uint32(bg) {
		goto bi
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	do = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8])))
	if !(99 < uint32(do)) {
		hL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7])))
		*(*int32)(unsafe.Add(a, uint32(i))) = hL
		*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[8]))) = do + 1
		*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7]))) = i
		goto e
	}
bi:
	Fn2375(m, i)
	a = m.M
	goto e
a6:
	if 15 < uint32(dt) {
		goto bj
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	dz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8])))
	if !(99 < uint32(dz)) {
		hW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7])))
		*(*int32)(unsafe.Add(a, uint32(d))) = hW
		*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[8]))) = dz + 1
		*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7]))) = d
		goto f
	}
bj:
	Fn2375(m, d)
	a = m.M
	goto f
a8:
	if am == 0 {
		c = e
		goto a
	}
	dE = bm
	goto a9
i:
	dX = ar
	goto aJ
aG:
	an = bn
	goto aH
aI:
	dL = o + 12
	bo = an << 2
	if bo == 0 {
		goto bk
	}
	base.MemoryCopy(m, ao+12, dL, bo)
bk:
	dM = dH << 2
	if dM == 0 {
		goto bl
	}
	base.MemoryCopy(m, u+12, dL+bo, dM)
bl:
	bp = u + 8
	dN = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = int32(uint32(dN) >> 3)
	if bq == 0 {
		goto Q
	}
	dO = 3
	dP = bq << 2
	ap = 0
	br = bq<<(uint(dO)%32) | dN&dO
bm:
	hZ = *(*int32)(unsafe.Add(a, uint32(bp+dP+ap)))
	if hZ != 0 {
		goto bn
	}
	dQ = ap + -4
	if dP+dQ != 0 {
		ap = dQ
		br = br + -8
		goto bm
	}
	dR = 1
bo:
	*(*int32)(unsafe.Add(a, uint32(bp))) = dR
Q:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = u
	bs = ao + 8
	dS = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = int32(uint32(dS) >> 3)
	if bt == 0 {
		goto R
	}
	dT = 3
	dU = bt << 2
	aq = 0
	bu = bt<<(uint(dT)%32) | dS&dT
bp:
	h0 = *(*int32)(unsafe.Add(a, uint32(bs+dU+aq)))
	if h0 != 0 {
		goto bq
	}
	dV = aq + -4
	if dU+dV != 0 {
		aq = dV
		bu = bu + -8
		goto bp
	}
	dW = 1
br:
	*(*int32)(unsafe.Add(a, uint32(bs))) = dW
R:
	*(*int32)(unsafe.Add(a, uint32(b+dF))) = ao
	ar = 0
	goto i
bn:
	if ap == 0 {
		goto Q
	}
	dR = br
	goto bo
bq:
	if aq == 0 {
		goto R
	}
	dW = bu
	goto br
aK:
	d0 = -1
	h2 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bx = int32(uint32(h2) >> 3)
	if uint32(bx) < uint32(l) {
		goto bs
	}
	as = l
bt:
	d1 = bx - as
	v = Fn1646(m, d1)
	a = m.M
	if v == 0 {
		aw = d0
		goto k
	}
	at = Fn1646(m, as)
	a = m.M
	if at != 0 {
		goto bu
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d2 {
		aw = d0
		goto k
	}
	d3 = -1
	d4 = d2 + d3
	*(*int32)(unsafe.Add(a, uint32(v))) = d4
	if d4 != 0 {
		aw = d3
		goto k
	}
	Fn2144(m, v)
	a = m.M
	eh = -1
bv:
	if eh < 0 {
		goto d
	}
	goto aN
k:
	eh = aw
	goto bv
bs:
	as = bx
	goto bt
bu:
	d5 = q + 12
	by = as << 2
	if by == 0 {
		goto bw
	}
	base.MemoryCopy(m, at+12, d5, by)
bw:
	d6 = d1 << 2
	if d6 == 0 {
		goto bx
	}
	base.MemoryCopy(m, v+12, d5+by, d6)
bx:
	bz = v + 8
	d7 = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = int32(uint32(d7) >> 3)
	if bA == 0 {
		goto S
	}
	d8 = 3
	d9 = bA << 2
	au = 0
	bB = bA<<(uint(d8)%32) | d7&d8
by:
	h3 = *(*int32)(unsafe.Add(a, uint32(bz+d9+au)))
	if h3 != 0 {
		goto bz
	}
	ea = au + -4
	if d9+ea != 0 {
		au = ea
		bB = bB + -8
		goto by
	}
	eb = 1
bA:
	*(*int32)(unsafe.Add(a, uint32(bz))) = eb
S:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = v
	bC = at + 8
	ec = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = int32(uint32(ec) >> 3)
	if bD == 0 {
		goto T
	}
	ed = 3
	ee = bD << 2
	av = 0
	bE = bD<<(uint(ed)%32) | ec&ed
bB:
	h4 = *(*int32)(unsafe.Add(a, uint32(bC+ee+av)))
	if h4 != 0 {
		goto bC
	}
	ef = av + -4
	if ee+ef != 0 {
		av = ef
		bE = bE + -8
		goto bB
	}
	eg = 1
bD:
	*(*int32)(unsafe.Add(a, uint32(bC))) = eg
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	aw = 0
	goto k
bz:
	if au == 0 {
		goto S
	}
	eb = bB
	goto bA
bC:
	if av == 0 {
		goto T
	}
	eg = bE
	goto bD
aO:
	h7 = base.B2i32(1 < uint32(w))
	if 1 < uint32(w) {
		goto U
	}
	h8 = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7])))
	if ay == h8 {
		goto U
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7]))) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8]))) = ia + -1
	Fn2197(m, ay)
	a = m.M
	bF = ay
bE:
	*(*int32)(unsafe.Add(a, uint32(bF+8))) = w<<3 | base.B2i32(w == 0)
	j = bF
	goto H
U:
	if 1 < uint32(w) {
		goto bF
	}
	ei = 1
bG:
	J = Fn2372(m, ei<<2+12)
	a = m.M
	if J == 0 {
		ib = Fn4137(m)
		a = m.M
		j = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 20189268
	ej = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < ej {
		goto bH
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ej + 1
bH:
	Fn2197(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+8))) = 1
	bF = J
	goto bE
bF:
	ei = w
	goto bG
s:
	Fn1734(m, bH)
	a = m.M
	Fn1734(m, bJ)
	a = m.M
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	aJ = Fn1758(m, n, aI)
	a = m.M
	Fn1734(m, n)
	a = m.M
	Fn1734(m, aI)
	a = m.M
	if aJ == bV {
		goto b
	}
	fL = aJ + 12
	iU = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	x = int32(uint32(iU) >> 3)
	if x == 0 {
		goto l
	}
	fM = 0
	if x == 1 {
		fX = fM
		fY = fM
		goto bI
	}
	fN = 0
	fO = fN
	fP = fN
	aK = fL
	P = K
bJ:
	iV = *(*int32)(unsafe.Add(a, uint32(P)))
	iW = *(*int32)(unsafe.Add(a, uint32(aK)))
	fQ = iV + fO + iW
	fR = 1073741823
	*(*int32)(unsafe.Add(a, uint32(P))) = fQ & fR
	fS = 4
	fT = P + fS
	iX = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = 30
	iY = *(*int32)(unsafe.Add(a, uint32(aK+fS)))
	fV = iX + int32(uint32(fQ)>>(uint(fU)%32)) + iY
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV & fR
	bW = int32(uint32(fV) >> (uint(fU) % 32))
	fW = 8
	bX = fP + 2
	if x&536870910 != bX {
		fO = bW
		fP = bX
		aK = aK + fW
		P = P + fW
		goto bJ
	}
	if x&1 == 0 {
		bY = bW
		goto bK
	}
	fX = bW
	fY = bX
bI:
	fZ = fY << 2
	f0 = K + fZ
	iZ = *(*int32)(unsafe.Add(a, uint32(f0)))
	i0 = *(*int32)(unsafe.Add(a, uint32(fL+fZ)))
	f1 = iZ + fX + i0
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1 & 1073741823
	bY = int32(uint32(f1) >> 30)
bK:
	if bY == 0 {
		goto l
	}
	if y <= x {
		goto l
	}
	f2 = bY
	bZ = x + 1
	aL = K + x<<2
bL:
	i1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	f3 = i1 + f2
	*(*int32)(unsafe.Add(a, uint32(aL))) = f3 & 1073741823
	f4 = int32(uint32(f3) >> 30)
	if f4 == 0 {
		goto l
	}
	if bZ < y {
		f2 = f4
		bZ = bZ + 1
		aL = aL + 4
		goto bL
	}
l:
	Fn1734(m, aJ)
	a = m.M
	b0 = j + 8
	f5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = int32(uint32(f5) >> 3)
	if b1 == 0 {
		goto V
	}
	f6 = 3
	f7 = b1 << 2
	b2 = b1<<(uint(f6)%32) | f5&f6
	aM = 0
bM:
	i2 = *(*int32)(unsafe.Add(a, uint32(b0+f7+aM)))
	if i2 != 0 {
		goto bN
	}
	f8 = aM + -4
	if f7+f8 != 0 {
		b2 = b2 + -8
		aM = f8
		goto bM
	}
	f9 = 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b0))) = f9
V:
	c = j
	goto a
J:
	Fn2144(m, fK)
	a = m.M
	goto b
aQ:
	ew = h + 12
	ex = h + 8
	ig = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = int32(uint32(ig)>>1) & 2147483644
	if ey == 0 {
		goto bP
	}
	base.MemoryCopy(m, az, ew, ey)
bP:
	ez = *(*int32)(unsafe.Add(a, uint32(ex)))
	aB = int32(uint32(ez) >> 3)
	if aA == aB {
		eC = ez
		p = aB
		goto bQ
	}
	eA = (aA - aB) << 2
	if eA == 0 {
		goto bR
	}
	base.MemoryFill(m, az+aB<<2, int32(0), eA)
bR:
	eB = *(*int32)(unsafe.Add(a, uint32(h+8)))
	eC = eB
	p = int32(uint32(eB) >> 3)
bQ:
	K = az + l<<2
	ih = *(*int32)(unsafe.Add(a, uint32(j+8)))
	y = int32(uint32(ih)>>3) - l
	if p == 0 {
		goto m
	}
	eD = 0
	if p == 1 {
		eS = eD
		eT = eD
		goto bS
	}
	eE = 16
	eF = 0
	L = l<<2 + j + eE
	aC = h + eE
	eG = eF
	eH = eF
bT:
	eI = -4
	eJ = L + eI
	ii = *(*int32)(unsafe.Add(a, uint32(eJ)))
	ij = *(*int32)(unsafe.Add(a, uint32(aC+eI)))
	eK = ii - (eH + ij)
	eL = 1073741823
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK & eL
	ik = *(*int32)(unsafe.Add(a, uint32(L)))
	eM = 30
	eN = 1
	il = *(*int32)(unsafe.Add(a, uint32(aC)))
	eO = ik - (int32(uint32(eK)>>(uint(eM)%32))&eN + il)
	*(*int32)(unsafe.Add(a, uint32(L))) = eO & eL
	eP = int32(uint32(eO) >> (uint(eM) % 32))
	eQ = eP & eN
	eR = 8
	bK = eG + 2
	if p&536870910 != bK {
		L = L + eR
		aC = aC + eR
		eG = bK
		eH = eQ
		goto bT
	}
	if p&1 == 0 {
		eX = eP
		goto bU
	}
	eS = bK
	eT = eQ
bS:
	eU = eS << 2
	eV = K + eU
	im = *(*int32)(unsafe.Add(a, uint32(eV)))
	in = *(*int32)(unsafe.Add(a, uint32(ew+eU)))
	eW = im - (eT + in)
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW & 1073741823
	eX = int32(uint32(eW) >> 30)
bU:
	if y <= p {
		goto m
	}
	if eX&1 == 0 {
		goto m
	}
	eY = 2
	aD = p<<(uint(eY)%32) + l<<(uint(eY)%32) + j + 12
	bL = p + 1
bV:
	io = *(*int32)(unsafe.Add(a, uint32(aD)))
	eZ = io + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eZ & 1073741823
	if eZ&1073741824 == 0 {
		goto m
	}
	if bL < y {
		aD = aD + 4
		bL = bL + 1
		goto bV
	}
m:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e0 {
		goto g
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e1
	if e1 != 0 {
		goto g
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[10]))
	if e2 == 0 {
		bM = eC
		goto bW
	}
	ip = *(*int32)(unsafe.Add(a, _consts[11]))
	iq = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, h, 1, ip)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bM = ir
bW:
	if bM&4 == 0 {
		goto bX
	}
	is = Fn4217(m, h)
	a = m.M
	if is == 0 {
		goto W
	}
	e3 = h + -8
	bN = *(*int32)(unsafe.Add(a, uint32(e3)))
	if bN == 0 {
		goto W
	}
	e4 = -4
	bO = h + e4
	it = *(*int32)(unsafe.Add(a, uint32(bO)))
	e5 = it & e4
	*(*int32)(unsafe.Add(a, uint32(e5))) = bN
	e6 = bN + 4
	iu = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = iu&3 | e5
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(e3))) = iv
	iw = *(*int32)(unsafe.Add(a, _consts[2]))
	e7 = iw + 3824
	ix = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = ix + -1
	iy = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = iy & 1
W:
	iz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iz {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1342177280
g:
	e9 = 0
	bP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	N = int32(uint32(bP) >> 3)
	switch N {
	case 0:
		goto n
	case 1:
		fo = e9
		fp = e9
		goto bY
	default:
	}
	fa = 16
	fb = 0
	O = l<<2 + j + fa
	aF = f + fa
	fc = fb
	fd = fb
bZ:
	fe = -4
	ff = O + fe
	iB = *(*int32)(unsafe.Add(a, uint32(ff)))
	iC = *(*int32)(unsafe.Add(a, uint32(aF+fe)))
	fg = iB - (fd + iC)
	fh = 1073741823
	*(*int32)(unsafe.Add(a, uint32(ff))) = fg & fh
	iD = *(*int32)(unsafe.Add(a, uint32(O)))
	fi = 30
	fj = 1
	iE = *(*int32)(unsafe.Add(a, uint32(aF)))
	fk = iD - (int32(uint32(fg)>>(uint(fi)%32))&fj + iE)
	*(*int32)(unsafe.Add(a, uint32(O))) = fk & fh
	fl = int32(uint32(fk) >> (uint(fi) % 32))
	fm = fl & fj
	fn = 8
	bQ = fc + 2
	if N&536870910 != bQ {
		O = O + fn
		aF = aF + fn
		fc = bQ
		fd = fm
		goto bZ
	}
	if bP&8 == 0 {
		ft = fl
		goto b0
	}
	fo = bQ
	fp = fm
bY:
	fq = fo << 2
	fr = K + fq
	iF = *(*int32)(unsafe.Add(a, uint32(fr)))
	iG = *(*int32)(unsafe.Add(a, uint32(em+fq)))
	fs = iF - (fp + iG)
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs & 1073741823
	ft = int32(uint32(fs) >> 30)
b0:
	if y <= N {
		goto n
	}
	if ft&1 == 0 {
		goto n
	}
	fu = 2
	aG = N<<(uint(fu)%32) + l<<(uint(fu)%32) + j + 12
	bR = N + 1
b1:
	iH = *(*int32)(unsafe.Add(a, uint32(aG)))
	fv = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fv & 1073741823
	if fv&1073741824 == 0 {
		goto n
	}
	if bR < y {
		aG = aG + 4
		bR = bR + 1
		goto b1
	}
n:
	fw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fw {
		goto h
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx != 0 {
		goto h
	}
	fy = *(*int32)(unsafe.Add(a, _consts[10]))
	if fy == 0 {
		bS = bP
		goto b2
	}
	iI = *(*int32)(unsafe.Add(a, _consts[11]))
	iJ = m.T0[fy].(func(*base.Module, int32, int32, int32) int32)(m, f, 1, iI)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bS = iK
b2:
	if bS&4 == 0 {
		goto b3
	}
	iL = Fn4217(m, f)
	a = m.M
	if iL == 0 {
		goto X
	}
	fz = f + -8
	bT = *(*int32)(unsafe.Add(a, uint32(fz)))
	if bT == 0 {
		goto X
	}
	fA = -4
	bU = f + fA
	iM = *(*int32)(unsafe.Add(a, uint32(bU)))
	fB = iM & fA
	*(*int32)(unsafe.Add(a, uint32(fB))) = bT
	fC = bT + 4
	iN = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = iN&3 | fB
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(fz))) = iO
	iP = *(*int32)(unsafe.Add(a, _consts[2]))
	fD = iP + 3824
	iQ = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = iQ + -1
	iR = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = iR & 1
X:
	iS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iS {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1342177280
h:
	n = Fn1713(m, bG, bI)
	a = m.M
	if n == 0 {
		goto b
	}
	Fn1734(m, bG)
	a = m.M
	Fn1734(m, bI)
	a = m.M
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	if l1 != l0 {
		goto b4
	}
	fG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fG {
		aI = n
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fG + 1
	aI = n
	goto s
bX:
	if 15 < uint32(bM) {
		goto b5
	}
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[8])))
	if !(99 < uint32(e8)) {
		iA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[7])))
		*(*int32)(unsafe.Add(a, uint32(h))) = iA
		*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[8]))) = e8 + 1
		*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[7]))) = h
		goto g
	}
b5:
	Fn2375(m, h)
	a = m.M
	goto g
b3:
	if 15 < uint32(bS) {
		goto b6
	}
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	fE = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[8])))
	if !(99 < uint32(fE)) {
		iT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[7])))
		*(*int32)(unsafe.Add(a, uint32(f))) = iT
		*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[8]))) = fE + 1
		*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[7]))) = f
		goto h
	}
b6:
	Fn2375(m, f)
	a = m.M
	goto h
b4:
	fH = Fn1713(m, bH, bJ)
	a = m.M
	if fH != 0 {
		aI = fH
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fI {
		goto b
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fJ
	if fJ != 0 {
		goto b
	}
	fK = n
	goto J
bN:
	if aM == 0 {
		goto V
	}
	f9 = b2
	goto bO
aF:
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gl
	if gl == 0 {
		b3 = e
		goto o
	}
	c = 0
	goto a
ae:
	if aR == 0 {
		c = g
		goto a
	}
	gr = b5
	goto af
}
func Fn5581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bF, i, bG, bH, bI, o, ab, bJ, bK, bL, bM, p, bN, ac, ad, v int32
	var bO, f, ae, bP, bQ, q, bR, af, ag, j, ah, ai, aj, z, A, ak int32
	var al, am, B, an, bS, ao, C, D, bT, bU, bV, ap, aq, bW, bX, ar int32
	var bY, as, at, au, bZ, b0, av, b1, aw, ax, ay, b2, b3, az, b4, aA int32
	var b5, b6, e, aB, b7, b8, r, b9, aC, aD, k, aE, aF, w, aG, aH int32
	var E, aI, aJ, ca, F, cb, aK, G, H, aL, aM, aN, I, aO, cc, aP int32
	var J, K, aQ, L, aR, aS, cd, N, ce, cf, O, d, aT, aU, P, cg int32
	var ch, ci, aV, cj, aW, Q, aX, aY, R, ck, cl, cm, aZ, a0, cn, S int32
	var a1, T, a2, c, co, g, a3, U, a4, a5, cp, V, a6, a7, cq, a8 int32
	var a9, ba, bb, bc, cr, W, cs, bd, l, s, ct, be, bf, cu, cv, bg int32
	var x, bh, bi, X, bj, h, cw, Y, bk, y, bl, bm, bn, bo, bp, cx int32
	var t, cy, bq, br, n, cz, bs, bt, cA, bu, cB, bv, bw, cC, bx, Z int32
	var by, bz, cD, u, bA, bB, bC, bD, bE, b int32
	var aa float64
	_, _ = bV, cC
	bF = m.G0
	i = bF - 32
	m.G0 = i
	if l2 != 20198636 {
		goto B
	}
	bG = Fn3006(m, l1, 16892836, 4)
	a = m.M
	b = bG
a:
	m.G0 = i + 32
	return b
B:
	if l2 == 20150616 {
		bH = Fn3006(m, l1, 16909268, 4)
		a = m.M
		b = bH
		goto a
	}
	if l2 == 20150632 {
		bI = Fn3006(m, l1, 16915382, 5)
		a = m.M
		b = bI
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if ab&268435456 != 0 {
		bJ = Fn5586(m, l0, l1, l2)
		a = m.M
		b = bJ
		goto a
	}
	if ab&16777216 == 0 {
		goto C
	}
	if o != 20189268 {
		goto D
	}
	if l2 != 0 {
		goto E
	}
	bK = Fn3006(m, l1, 16998968, 6)
	a = m.M
	v = bK
f:
	b = v
	goto a
C:
	if o == 20182860 {
		goto F
	}
	aj = 20182860
	z = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if z != 0 {
		goto G
	}
	A = o
H:
	if A != aj {
		goto I
	}
	D = 1
m:
	if D == 0 {
		goto J
	}
F:
	aa = *(*float64)(unsafe.Add(a, uint32(l2+8)))
	if uint64(base.I64_reinterpret_f64(aa)<<1) < 18437736874454810624 {
		goto K
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bT != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l2
	bU = *(*int32)(unsafe.Add(a, _consts[4]))
	bV = Fn4103(m, bU, 16983224, i)
	a = m.M
	b = -1
	goto a
D:
	bO = *(*int32)(unsafe.Add(a, _consts[13]))
	f = m.T0[bO].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	if f != 0 {
		goto M
	}
	b = -1
	goto a
E:
	bL = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bL == 20189268 {
		bM = Fn1684(m, l1, l2, 10, 0)
		a = m.M
		v = bM
		goto f
	}
	p = Fn2153(m, l2)
	a = m.M
	if p == 0 {
		v = -1
		goto f
	}
	bN = Fn3003(m, l1, p)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto n
	}
	Fn2144(m, p)
	a = m.M
n:
	v = bN
	goto f
M:
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ae != 20225472 {
		goto N
	}
	bP = Fn3003(m, l1, f)
	a = m.M
	j = bP
g:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		b = j
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		b = j
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = j
	goto a
N:
	if ae == 20189268 {
		bQ = Fn1684(m, l1, f, 10, 0)
		a = m.M
		j = bQ
		goto g
	}
	q = Fn2152(m, f)
	a = m.M
	if q == 0 {
		j = -1
		goto g
	}
	bR = Fn3003(m, l1, q)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto o
	}
	Fn2144(m, q)
	a = m.M
o:
	j = bR
	goto g
J:
	w = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aG = *(*int32)(unsafe.Add(a, uint32(w+84)))
	if aG&100663296 == 0 {
		goto O
	}
	aH = 0
	E = m.G0
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+788)))
	if uint32(aJ) <= uint32(E) {
		F = aH
		goto p
	}
	if uint32(E) < uint32(aJ+-16384) {
		F = aH
		goto p
	}
	ca = Fn3723(m, aI, 16801387)
	a = m.M
	F = base.B2i32(ca != 0)
p:
	m.G0 = E
	if F == 0 {
		goto P
	}
	b = -1
	goto a
h:
	D = C
	goto m
G:
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if am < 1 {
		C = al
		goto h
	}
	B = z + 16
	an = am
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if bS == aj {
		goto R
	}
	ao = an + -1
	if ao == 0 {
		C = al
		goto h
	}
	B = B + 4
	an = ao
	goto Q
S:
	C = 0
	goto h
I:
	ak = *(*int32)(unsafe.Add(a, uint32(A+128)))
	if ak != 0 {
		A = ak
		goto H
	}
	goto S
R:
	D = 1
	goto m
c:
	if e != 0 {
		goto T
	}
	b = -1
	goto a
K:
	b5 = *(*int32)(unsafe.Add(a, _consts[14]))
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	e = b6
	goto c
L:
	if base.F64_gt(aa, float64(0)) == 0 {
		goto U
	}
	ap = 16782055
	aq = Fn12685(m, ap)
	a = m.M
	if -1 < aq {
		goto V
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bX, 16900328)
	a = m.M
	as = bW
W:
	e = as
	goto c
U:
	if base.F64_lt(aa, float64(0)) == 0 {
		goto X
	}
	at = 16782054
	au = Fn12685(m, at)
	a = m.M
	if -1 < au {
		goto Y
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, b0, 16900328)
	a = m.M
	aw = bZ
Z:
	e = aw
	goto c
V:
	ar = 0
	bY = Fn3050(m, ap, aq, 1, ar, ar)
	a = m.M
	as = bY
	goto W
X:
	ax = 16985070
	ay = Fn12685(m, ax)
	a = m.M
	if -1 < ay {
		goto aa
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, b3, 16900328)
	a = m.M
	aA = b2
ab:
	e = aA
	goto c
Y:
	av = 0
	b1 = Fn3050(m, at, au, 1, av, av)
	a = m.M
	aw = b1
	goto Z
aa:
	az = 0
	b4 = Fn3050(m, ax, ay, 1, az, az)
	a = m.M
	aA = b4
	goto ab
T:
	aB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aB != 20225472 {
		goto ac
	}
	b7 = Fn3003(m, l1, e)
	a = m.M
	k = b7
i:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		b = k
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		b = k
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = k
	goto a
ac:
	if aB == 20189268 {
		b8 = Fn1684(m, l1, e, 10, 0)
		a = m.M
		k = b8
		goto i
	}
	r = Fn2152(m, e)
	a = m.M
	if r == 0 {
		k = -1
		goto i
	}
	b9 = Fn3003(m, l1, r)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto q
	}
	Fn2144(m, r)
	a = m.M
q:
	k = b9
	goto i
O:
	if w == 20193232 {
		goto r
	}
	if aG&536870912 != 0 {
		goto r
	}
	aK = 20193232
	G = *(*int32)(unsafe.Add(a, uint32(w+172)))
	if G != 0 {
		goto ad
	}
	H = w
ae:
	if H != aK {
		goto af
	}
	K = 1
s:
	if K == 0 {
		goto ag
	}
r:
	aQ = 0
	L = m.G0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+788)))
	if uint32(aS) <= uint32(L) {
		N = aQ
		goto t
	}
	if uint32(L) < uint32(aS+-16384) {
		N = aQ
		goto t
	}
	cd = Fn3723(m, aR, 16801387)
	a = m.M
	N = base.B2i32(cd != 0)
t:
	m.G0 = L
	if N == 0 {
		goto ah
	}
	b = -1
	goto a
P:
	cb = Fn5587(m, l0, l1, l2, l3, l4)
	a = m.M
	b = cb
	goto a
ag:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cf != 20198636 {
		goto ai
	}
	c = 0
aj:
	co = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = Fn862(m, co, l2)
	a = m.M
	if g == 0 {
		goto d
	}
	a3 = 0
	U = m.G0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+788)))
	if uint32(a5) <= uint32(U) {
		V = a3
		goto u
	}
	if uint32(U) < uint32(a5+-16384) {
		V = a3
		goto u
	}
	cp = Fn3723(m, a4, 16801387)
	a = m.M
	V = base.B2i32(cp != 0)
u:
	m.G0 = U
	if V == 0 {
		goto ak
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	if c == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	b = -1
	goto a
k:
	K = J
	goto s
ad:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if aN < 1 {
		J = aM
		goto k
	}
	I = G + 16
	aO = aN
al:
	cc = *(*int32)(unsafe.Add(a, uint32(I)))
	if cc == aK {
		goto am
	}
	aP = aO + -1
	if aP == 0 {
		J = aM
		goto k
	}
	I = I + 4
	aO = aP
	goto al
an:
	J = 0
	goto k
af:
	aL = *(*int32)(unsafe.Add(a, uint32(H+128)))
	if aL != 0 {
		H = aL
		goto ae
	}
	goto an
am:
	K = 1
	goto s
ah:
	ce = Fn5588(m, l0, l1, l2, l3, l4)
	a = m.M
	b = ce
	goto a
ai:
	O = -1
	d = Fn1649(m, l2)
	a = m.M
	if d == 0 {
		b = O
		goto a
	}
	aT = l0 + 8
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	P = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if P == 20193232 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P+84)))
	if cg&536870912 != 0 {
		goto l
	}
	ch = Fn2627(m, P, 20193232)
	a = m.M
	if ch != 0 {
		goto l
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	aV = -1
ao:
	switch aV + 1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	cj = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, cj, 16949836)
	a = m.M
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		b = O
		goto a
	}
	Q = -1
	aX = aW + Q
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		b = Q
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = Q
	goto a
aq:
	aY = *(*int32)(unsafe.Add(a, uint32(aT)))
	R = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if ck&32 != 0 {
		goto ar
	}
	if R == 20193232 {
		goto as
	}
	cl = Fn2627(m, R, 20193232)
	a = m.M
	if cl == 0 {
		goto at
	}
as:
	cm = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cm, 16792923)
	a = m.M
	S = -1
v:
	if S == 0 {
		c = d
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		b = O
		goto a
	}
	T = -1
	a2 = a1 + T
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		b = T
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = T
	goto a
l:
	ci = Fn1831(m, aU, d)
	a = m.M
	aV = ci
	goto ao
ar:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
au:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < a0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = a0 + 1
av:
	cn = Fn1792(m, aY, d, l2)
	a = m.M
	S = cn
	goto v
at:
	Fn4147(m, 16960634, 2799)
	a = m.M
	S = -1
	goto v
ak:
	cq = Fn5581(m, l0, l1, g, l3, l4)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto w
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto w
	}
	Fn2144(m, g)
	a = m.M
w:
	if cq == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l2
	ba = 16
	bb = i + ba
	bc = 0
	cr = m.G0
	W = cr - ba
	m.G0 = W
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	bd = cs + 88
	l = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc
	if l == bc {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bb
	s = Fn3064(m, 16801337, bb)
	a = m.M
	if s == 0 {
		goto x
	}
	ct = Fn1145(m, l, s)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto y
	}
	Fn2144(m, s)
	a = m.M
y:
	if ct < 0 {
		goto x
	}
	cu = 0
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	bg = cv + 88
	x = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = l
	if x == cu {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto b
	}
	Fn2144(m, x)
	a = m.M
b:
	m.G0 = W + 16
	goto d
aw:
	if c != 0 {
		goto ax
	}
	b = 0
	goto a
x:
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = X + 88
	h = *(*int32)(unsafe.Add(a, uint32(bj)))
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(bj))) = l
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if cw == 0 {
		goto ay
	}
	Y = X + 88
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = bk
	Fn1104(m, h, l)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = h
	if y == bk {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto b
	}
	Fn2144(m, y)
	a = m.M
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(X+88))) = l
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
	goto b
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cx = m.G0
	t = cx - 16
	m.G0 = t
	cy = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cy != 20225472 {
		goto az
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bq != -1 {
		bz = bq
		goto z
	}
az:
	br = Fn2165(m, c)
	a = m.M
	if br != -1 {
		bz = br
		goto z
	}
	n = Fn4125(m)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bs = *(*int32)(unsafe.Add(a, _consts[6]))
	if cz == bs {
		goto aA
	}
	Fn4105(m, n)
	a = m.M
	u = -1
e:
	m.G0 = t + 16
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto A
	}
	Fn2144(m, c)
	a = m.M
A:
	if u != 0 {
		goto aB
	}
	bC = 0
aC:
	b = bC
	goto a
z:
	cD = Fn1813(m, bp, c, bz)
	a = m.M
	u = cD
	goto e
aA:
	bt = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	if bt != 20193232 {
		goto aD
	}
	bv = 17036955
	bw = bs
aE:
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	cC = Fn4103(m, bw, bv, t)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bx {
		u = -1
		goto e
	}
	Z = -1
	by = bx + Z
	*(*int32)(unsafe.Add(a, uint32(n))) = by
	if by != 0 {
		u = Z
		goto e
	}
	Fn2144(m, n)
	a = m.M
	u = Z
	goto e
aD:
	cA = Fn2627(m, bt, 20193232)
	a = m.M
	if cA != 0 {
		goto aF
	}
	bu = 17036996
aG:
	cB = *(*int32)(unsafe.Add(a, _consts[6]))
	bv = bu
	bw = cB
	goto aE
aF:
	bu = 17036955
	goto aG
aB:
	bC = -1
	goto aC
}
func Fn5587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bN, n, ai, aj, ak, al, bO, bP, bQ, am, an, v, ao, ap, bR, bS int32
	var bT, bU, F, g, G, aq, ar, R, as, at, au, av, h, aw, ax, o int32
	var b, bV, ay, az, bW, bX, f, aA, aB, S, bY, bZ, b0, aC, b1, aD int32
	var T, b2, b3, b4, aE, aF, b5, U, c, w, b6, b7, aG, b8, b9, p int32
	var V, ca, cb, W, aH, cc, cd, aI, H, aJ, ce, I, cf, cg, ch, d int32
	var ci, i, aK, aL, cj, ck, aM, aN, aO, aP, aQ, aR, aS, aT, aU, cl int32
	var cm, q, X, cn, J, aV, co, cp, x, cq, aW, aX, K, Y, y, aY int32
	var Z, r, aZ, cr, cs, ct, a0, e, a1, a2, cu, cv, z, cw, a3, a4 int32
	var L, a5, a6, cx, a7, cy, aa, cz, a8, s, A, cA, a9, ba, cB, cC int32
	var bb, N, bc, bd, ab, be, j, cD, ac, bf, O, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, cE, B, cF, bp, bq, t, cG, br, bs, cH, bt, cI int32
	var bu, bv, cJ, bw, ad, bx, by, cK, C, bz, bA, cL, cM, P, bB, cN int32
	var cO, D, cP, bC, bD, Q, E, cQ, cR, bE, cS, cT, u, ae, cU, cV int32
	var af, bF, ag, bG, bH, k, bI, bJ, bK, ah, bL, bM, l int32
	_ = cJ
	bN = m.G0
	n = bN - 16
	m.G0 = n
	ai = -1
	if l2 != 0 {
		goto K
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if al == aj {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if bO != 0 {
		o = aj
		goto d
	}
L:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, ak, bQ, 16920368)
	a = m.M
	b = bP
k:
	if b == 0 {
		l = ai
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if bV != 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	if az != 0 {
		goto q
	}
	Fn2144(m, b)
	a = m.M
q:
	bW = Fn3006(m, l1, 16967462, 2)
	a = m.M
	l = bW
e:
	m.G0 = n + 16
	return l
d:
	b = o
	goto k
K:
	am = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if am == 20187664 {
		goto N
	}
	if am != 20216096 {
		goto O
	}
N:
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < an {
		o = l2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = an + 1
	b = l2
	goto k
O:
	v = Fn571(m, l2)
	a = m.M
	if v != 0 {
		goto P
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	bS = Fn4121(m, ap, bR)
	a = m.M
	if bS == ao {
		o = ao
		goto d
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ap, bU, 16935438)
	a = m.M
	b = bT
	goto k
P:
	F = 0
	g = Fn1558(m, F)
	a = m.M
	if g == F {
		h = F
		goto f
	}
	G = Fn1575(m, g, v)
	a = m.M
	if G != 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		h = F
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	R = 0
	if ar == R {
		au = R
		av = g
		goto r
	}
	h = R
f:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		o = h
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		o = h
		goto d
	}
	Fn2144(m, v)
	a = m.M
	o = h
	goto d
r:
	Fn2144(m, av)
	a = m.M
	h = au
	goto f
Q:
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	if !(as <= 1073741823) {
		h = g
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = at
	if at != 0 {
		h = g
		goto f
	}
	au = g
	av = G
	goto r
M:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bX != 20198636 {
		goto R
	}
	c = 0
S:
	w = 91
	b6 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if uint32(b6) < uint32(w) {
		goto T
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if 0 < b7-aG {
		p = aG
		goto s
	}
T:
	b8 = Fn2996(m, l1, 1, w)
	a = m.M
	if 0 <= b8 {
		goto U
	}
	aH = -1
V:
	if aH != 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if cc != 20198636 {
		goto W
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	Y = l3
	y = cd
X:
	aY = 0
	Z = aY
	r = aY
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	cr = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(cr+87))))
	if cs&2 != 0 {
		goto Z
	}
	if r < aZ {
		a0 = b + 16
		goto t
	}
aa:
	if c == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cE = m.G0
	B = cE - 16
	m.G0 = B
	cF = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cF != 20225472 {
		goto ab
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bp != -1 {
		by = bp
		goto u
	}
ab:
	bq = Fn2165(m, c)
	a = m.M
	if bq != -1 {
		by = bq
		goto u
	}
	t = Fn4125(m)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(t+4)))
	br = *(*int32)(unsafe.Add(a, _consts[6]))
	if cG == br {
		goto ac
	}
	Fn4105(m, t)
	a = m.M
	C = -1
i:
	m.G0 = B + 16
	if C != 0 {
		k = c
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	cL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if cL == 20198636 {
		goto ad
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	P = *(*int32)(unsafe.Add(a, uint32(cM+Y<<3+-8)))
	bB = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if bB != 20225472 {
		goto ae
	}
	cN = Fn3003(m, l1, P)
	a = m.M
	Q = cN
m:
	if Q < 0 {
		goto c
	}
ad:
	E = 93
	cQ = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if uint32(cQ) < uint32(E) {
		goto af
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	bE = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if 0 < cR-bE {
		u = bE
		goto v
	}
af:
	cS = Fn2996(m, l1, 1, E)
	a = m.M
	if 0 <= cS {
		goto ag
	}
	bF = -1
ah:
	if bF != 0 {
		goto c
	}
	ag = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bG {
		l = ag
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	if bH == 0 {
		bM = ag
		goto w
	}
	l = ag
	goto e
w:
	Fn2144(m, b)
	a = m.M
	l = bM
	goto e
c:
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bK {
		l = ai
		goto e
	}
	ah = -1
	bL = bK + ah
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	if bL != 0 {
		l = ah
		goto e
	}
	bM = ah
	goto w
g:
	bI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	if bJ != 0 {
		goto c
	}
	Fn2144(m, k)
	a = m.M
	goto c
R:
	f = Fn1649(m, l2)
	a = m.M
	if f == 0 {
		goto c
	}
	aA = l0 + 8
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	S = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if S == 20193232 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if bY&536870912 != 0 {
		goto n
	}
	bZ = Fn2627(m, S, 20193232)
	a = m.M
	if bZ != 0 {
		goto n
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	aC = -1
ai:
	switch aC + 1 {
	case 0:
		k = f
		goto g
	case 1:
		goto aj
	default:
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, b1, 16949836)
	a = m.M
	k = f
	goto g
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(aA)))
	T = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if b2&32 != 0 {
		goto ak
	}
	if T == 20193232 {
		goto al
	}
	b3 = Fn2627(m, T, 20193232)
	a = m.M
	if b3 == 0 {
		goto am
	}
al:
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, b4, 16792923)
	a = m.M
	U = -1
x:
	if U != 0 {
		k = f
		goto g
	}
	c = f
	goto S
n:
	b0 = Fn1831(m, aB, f)
	a = m.M
	aC = b0
	goto ai
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
an:
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aF {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aF + 1
ao:
	b5 = Fn1792(m, aD, f, l2)
	a = m.M
	U = b5
	goto x
am:
	Fn4147(m, 16960634, 2799)
	a = m.M
	U = -1
	goto x
b:
	if c != 0 {
		k = c
		goto g
	}
	goto c
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch ca + -1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(V+p<<2))) = w
	W = p
y:
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = W + 1
	aH = 0
	goto V
U:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	p = b9
	goto s
aq:
	*(*uint16)(unsafe.Add(a, uint32(V+p<<1))) = uint16(w)
	W = p
	goto y
ap:
	*(*uint8)(unsafe.Add(a, uint32(V+p))) = uint8(w)
	cb = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	W = cb
	goto y
W:
	aI = 1
	H = l3 + aI
	aJ = H << (uint(aI) % 32)
	ce = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if aJ <= ce {
		goto j
	}
	I = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+H<<3+-8)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = Fn3175(m, cg, ch)
	a = m.M
	if d == I {
		q = I
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i = Fn3175(m, ci, d)
	a = m.M
	if i != 0 {
		goto ar
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		q = I
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL == 0 {
		goto z
	}
	q = I
h:
	X = q
as:
	if X == 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	J = *(*int32)(unsafe.Add(a, uint32(cn+H<<3)))
	aV = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if aV != 20225472 {
		goto at
	}
	co = Fn3003(m, l1, J)
	a = m.M
	K = co
o:
	if K < 0 {
		goto b
	}
	Y = H
	y = X
	goto X
j:
	cl = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+aJ<<2+-4)))
	q = cm
	goto h
au:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto A
	}
	Fn2144(m, i)
	a = m.M
A:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
	goto j
z:
	Fn2144(m, d)
	a = m.M
	X = 0
	goto as
ar:
	cj = Fn1567(m, l4, i)
	a = m.M
	if cj < 0 {
		goto av
	}
	ck = Fn1567(m, l4, d)
	a = m.M
	if -1 < ck {
		goto au
	}
av:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto B
	}
	Fn2144(m, i)
	a = m.M
B:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		q = aO
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		q = aO
		goto h
	}
	goto z
at:
	if aV == 20189268 {
		cp = Fn1684(m, l1, J, 10, 0)
		a = m.M
		K = cp
		goto o
	}
	x = Fn2152(m, J)
	a = m.M
	if x == 0 {
		K = -1
		goto o
	}
	cq = Fn3003(m, l1, x)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto C
	}
	Fn2144(m, x)
	a = m.M
C:
	K = cq
	goto o
aw:
	Fn2144(m, e)
	a = m.M
	goto b
t:
	e = *(*int32)(unsafe.Add(a, uint32(a0+Z)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
ax:
	if r == 0 {
		goto D
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if a2 != 20225472 {
		goto ay
	}
	cu = Fn3003(m, l1, y)
	a = m.M
	L = cu
p:
	if -1 < L {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto b
	}
az:
	goto aw
Z:
	if aZ <= r {
		goto aa
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a0 = ct
	goto t
D:
	cx = Fn5581(m, l0, l1, e, Y, l4)
	a = m.M
	if cx == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n))) = l2
	a7 = 0
	cy = m.G0
	aa = cy - 16
	m.G0 = aa
	cz = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = cz + 88
	s = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7
	if s == a7 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = n
	A = Fn3064(m, 16939034, n)
	a = m.M
	if A == 0 {
		goto E
	}
	cA = Fn1145(m, s, A)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto F
	}
	Fn2144(m, A)
	a = m.M
F:
	if cA < 0 {
		goto E
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[0]))
	bb = cC + 88
	N = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = s
	if N == cB {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bd
	if bd != 0 {
		goto a
	}
	Fn2144(m, N)
	a = m.M
a:
	m.G0 = aa + 16
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl == 0 {
		goto az
	}
	goto b
ay:
	if a2 == 20189268 {
		cv = Fn1684(m, l1, y, 10, 0)
		a = m.M
		L = cv
		goto p
	}
	z = Fn2152(m, y)
	a = m.M
	if z == 0 {
		L = -1
		goto p
	}
	cw = Fn3003(m, l1, z)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto G
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto G
	}
	Fn2144(m, z)
	a = m.M
G:
	L = cw
	goto p
aA:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		goto H
	}
	Fn2144(m, e)
	a = m.M
H:
	Z = Z + 4
	r = r + 1
	goto Y
E:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	be = ab + 88
	j = *(*int32)(unsafe.Add(a, uint32(be)))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(be))) = s
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if cD == 0 {
		goto aB
	}
	ac = ab + 88
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = bf
	Fn1104(m, j, s)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = j
	if O == bf {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto a
	}
	Fn2144(m, O)
	a = m.M
	goto a
aB:
	*(*int32)(unsafe.Add(a, uint32(ab+88))) = s
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
u:
	cK = Fn1813(m, bo, c, by)
	a = m.M
	C = cK
	goto i
ac:
	bs = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	if bs != 20193232 {
		goto aC
	}
	bu = 17036955
	bv = br
aD:
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = t
	cJ = Fn4103(m, bv, bu, B)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		C = -1
		goto i
	}
	ad = -1
	bx = bw + ad
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		C = ad
		goto i
	}
	Fn2144(m, t)
	a = m.M
	C = ad
	goto i
aC:
	cH = Fn2627(m, bs, 20193232)
	a = m.M
	if cH != 0 {
		goto aE
	}
	bt = 17036996
aF:
	cI = *(*int32)(unsafe.Add(a, _consts[6]))
	bu = bt
	bv = cI
	goto aD
aE:
	bt = 17036955
	goto aF
ae:
	if bB == 20189268 {
		cO = Fn1684(m, l1, P, 10, 0)
		a = m.M
		Q = cO
		goto m
	}
	D = Fn2152(m, P)
	a = m.M
	if D == 0 {
		Q = -1
		goto m
	}
	cP = Fn3003(m, l1, D)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bC {
		goto I
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		goto I
	}
	Fn2144(m, D)
	a = m.M
I:
	Q = cP
	goto m
v:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cU = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch cU + -1 {
	case 0:
		goto aG
	case 1:
		goto aH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ae+u<<2))) = E
	af = u
J:
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = af + 1
	bF = 0
	goto ah
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	u = cT
	goto v
aH:
	*(*uint16)(unsafe.Add(a, uint32(ae+u<<1))) = uint16(E)
	af = u
	goto J
aG:
	*(*uint8)(unsafe.Add(a, uint32(ae+u))) = uint8(E)
	cV = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	af = cV
	goto J
}
func Fn5588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bk, b, bl, bm, bn, bo, g, V, W, C, bp, bq, br, X, Y, D int32
	var bs, bt, bu, Z, aa, bv, E, d, q, bw, bx, ab, by, bz, k, F int32
	var bA, bB, G, ac, bC, bD, ad, H, ae, bE, w, bF, bG, bH, f, bI int32
	var h, af, ag, bJ, bK, ah, ai, aj, ak, al, am, an, ao, ap, bL, bM int32
	var l, I, x, J, bN, aq, ar, as, at, bO, bP, bQ, au, bR, bS, av int32
	var c, bT, bU, bV, aw, y, ax, ay, K, az, aA, aB, bW, aC, L, aD int32
	var bX, e, aE, aF, bY, bZ, b0, b1, N, aG, aH, b2, b3, aI, aJ, aK int32
	var aL, aM, b4, n, aN, aO, aP, b5, aQ, aR, O, aS, b6, aT, b7, b8 int32
	var r, z, aU, P, aV, aW, aX, Q, aY, aZ, b9, a0, ca, s, cb, a1 int32
	var a2, o, cc, a3, a4, cd, a5, ce, a6, a7, cf, a8, R, a9, ba, cg int32
	var t, bb, bc, ch, ci, cj, A, bd, ck, cl, u, cm, be, bf, B, v int32
	var cn, co, bg, cp, cq, p, S, cr, cs, T, bh, ct, j, U, bi, bj int32
	var i int32
	_ = cf
	bk = m.G0
	b = bk - 16
	m.G0 = b
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if bm != 0 {
		goto I
	}
	bn = Fn3006(m, l1, 16781171, 2)
	a = m.M
	i = bn
b:
	m.G0 = b + 16
	return i
I:
	bo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bo != 20198636 {
		goto J
	}
	d = 0
K:
	q = 123
	bw = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if uint32(bw) < uint32(q) {
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if 0 < bx-ab {
		k = ab
		goto l
	}
L:
	by = Fn2996(m, l1, 1, q)
	a = m.M
	if 0 <= by {
		goto M
	}
	ac = -1
N:
	if ac != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bC != 20198636 {
		goto O
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	x = l3
	J = bD
P:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if bN != 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aq == 20190240 {
		goto m
	}
	if aq == 20193232 {
		goto m
	}
Q:
	if l2 != 0 {
		goto R
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	at = *(*int32)(unsafe.Add(a, uint32(as+88)))
	if at == ar {
		goto S
	}
	bO = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if bO != 0 {
		av = ar
		goto n
	}
S:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, as, bQ, 16920368)
	a = m.M
	c = bP
o:
	if c == 0 {
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if bT == 0 {
		goto p
	}
	if c == 0 {
		goto T
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU+87))))
	if bV&2 != 0 {
		goto U
	}
T:
	Fn4147(m, 16960581, 3235)
	a = m.M
	K = -1
q:
	if -1 < K {
		goto p
	}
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
a:
	if d != 0 {
		j = d
		goto c
	}
	i = -1
	goto b
c:
	U = -1
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		i = U
		goto b
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		i = U
		goto b
	}
	Fn2144(m, j)
	a = m.M
	i = U
	goto b
V:
	ct = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, ct, 16949836)
	a = m.M
	j = g
	goto c
J:
	g = Fn1649(m, l2)
	a = m.M
	if g == 0 {
		i = -1
		goto b
	}
	V = l0 + 8
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	C = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if C == 20193232 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C+84)))
	if bp&536870912 != 0 {
		goto h
	}
	bq = Fn2627(m, C, 20193232)
	a = m.M
	if bq != 0 {
		goto h
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	X = -1
W:
	switch X + 1 {
	case 0:
		j = g
		goto c
	case 1:
	default:
		goto V
	}
	Y = *(*int32)(unsafe.Add(a, uint32(V)))
	D = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if bs&32 != 0 {
		goto X
	}
	if D == 20193232 {
		goto Y
	}
	bt = Fn2627(m, D, 20193232)
	a = m.M
	if bt == 0 {
		goto Z
	}
Y:
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bu, 16792923)
	a = m.M
	E = -1
r:
	if E != 0 {
		j = g
		goto c
	}
	d = g
	goto K
h:
	br = Fn1831(m, W, g)
	a = m.M
	X = br
	goto W
X:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
aa:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aa {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa + 1
ab:
	bv = Fn1792(m, Y, g, l2)
	a = m.M
	E = bv
	goto r
Z:
	Fn4147(m, 16960634, 2799)
	a = m.M
	E = -1
	goto r
l:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch bA + -1 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(F+k<<2))) = q
	G = k
s:
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = G + 1
	ac = 0
	goto N
M:
	bz = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	k = bz
	goto l
ad:
	*(*uint16)(unsafe.Add(a, uint32(F+k<<1))) = uint16(q)
	G = k
	goto s
ac:
	*(*uint8)(unsafe.Add(a, uint32(F+k))) = uint8(q)
	bB = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	G = bB
	goto s
O:
	ad = 1
	H = l3 + ad
	ae = H << (uint(ad) % 32)
	bE = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if ae <= bE {
		goto f
	}
	w = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+H<<3+-8)))
	bH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = Fn3175(m, bG, bH)
	a = m.M
	if f == w {
		l = w
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	h = Fn3175(m, bI, f)
	a = m.M
	if h != 0 {
		goto ae
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		l = w
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag == 0 {
		goto t
	}
	l = w
d:
	I = l
af:
	if I == 0 {
		goto a
	}
	x = H
	J = I
	goto P
f:
	bL = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+ae<<2+-4)))
	l = bM
	goto d
ag:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto u
	}
	Fn2144(m, h)
	a = m.M
u:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
	goto f
t:
	Fn2144(m, f)
	a = m.M
	I = 0
	goto af
ae:
	bJ = Fn1567(m, l4, h)
	a = m.M
	if bJ < 0 {
		goto ah
	}
	bK = Fn1567(m, l4, f)
	a = m.M
	if -1 < bK {
		goto ag
	}
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto v
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto v
	}
	Fn2144(m, h)
	a = m.M
v:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		l = aj
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		l = aj
		goto d
	}
	goto t
i:
	if d == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ca = m.G0
	s = ca - 16
	m.G0 = s
	cb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if cb != 20225472 {
		goto ai
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a1 != -1 {
		ba = a1
		goto w
	}
ai:
	a2 = Fn2165(m, d)
	a = m.M
	if a2 != -1 {
		ba = a2
		goto w
	}
	o = Fn4125(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(o+4)))
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	if cc == a3 {
		goto aj
	}
	Fn4105(m, o)
	a = m.M
	t = -1
g:
	m.G0 = s + 16
	if t != 0 {
		j = d
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto j
	}
	Fn2144(m, d)
	a = m.M
j:
	ch = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ch == 20198636 {
		goto x
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ci&1 != 0 {
		goto x
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	A = *(*int32)(unsafe.Add(a, uint32(cj+x<<3+-8)))
	bd = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if bd != 20225472 {
		goto ak
	}
	ck = Fn3003(m, l1, A)
	a = m.M
	B = ck
k:
	if B < 0 {
		goto y
	}
x:
	v = 125
	cn = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if uint32(cn) < uint32(v) {
		goto al
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if 0 < co-bg {
		p = bg
		goto z
	}
al:
	cp = Fn2996(m, l1, 1, v)
	a = m.M
	if 0 <= cp {
		goto am
	}
	bh = -1
an:
	if bh != 0 {
		goto y
	}
	i = 0
	goto b
m:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	b5 = Fn1785(m, l2, b+4, b+12, b+8, aP)
	a = m.M
	if b5 == 0 {
		goto i
	}
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR + 1
ap:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aS {
		aT = O
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aS + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aT = b6
aq:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b8 = Fn5590(m, l0, l1, b+3, l2, b7, aT, x, l4, J)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < b8 {
		goto ar
	}
	if 1073741823 < z {
		goto A
	}
	aU = z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto A
	}
	Fn2144(m, r)
	a = m.M
A:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aW
	if aW != 0 {
		goto a
	}
	Fn2144(m, P)
	a = m.M
	goto a
n:
	c = av
	goto o
R:
	au = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if au == 20190240 {
		goto as
	}
	if au != 20193232 {
		goto at
	}
as:
	bR = Fn1837(m, l2)
	a = m.M
	c = bR
	goto o
at:
	bS = Fn583(m, l2, 20292616)
	a = m.M
	av = bS
	goto n
p:
	aB = c + 8
	bW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1 <= bW {
		goto au
	}
	n = 0
e:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto B
	}
	Fn2144(m, c)
	a = m.M
B:
	if n != 0 {
		goto a
	}
	goto i
U:
	aw = 0
	y = Fn1586(m, c, aw, aw)
	a = m.M
	if y == 0 {
		K = -1
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto C
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto C
	}
	Fn2144(m, y)
	a = m.M
C:
	K = 0
	goto q
au:
	aC = 0
	L = aC
	aD = aC
av:
	bX = *(*int32)(unsafe.Add(a, uint32(c+12)))
	e = *(*int32)(unsafe.Add(a, uint32(bX+L)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
aw:
	aF = 4
	bY = *(*int32)(unsafe.Add(a, uint32(e+aF)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+87))))
	if bZ&aF == 0 {
		goto ax
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if b0 == 2 {
		goto ay
	}
ax:
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, b1, 16844944)
	a = m.M
	N = 1
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		n = N
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		n = N
		goto e
	}
	Fn2144(m, e)
	a = m.M
	n = N
	goto e
az:
	n = aL
	goto e
ay:
	b2 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	b3 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aI = Fn5590(m, l0, l1, b+3, l2, b2, b3, x, l4, J)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto D
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto D
	}
	Fn2144(m, e)
	a = m.M
D:
	aL = int32(uint32(aI) >> 31)
	if aI <= -1 {
		n = aL
		goto e
	}
	aM = aD + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aM < b4 {
		L = L + 4
		aD = aM
		goto av
	}
	goto az
ar:
	if 1073741823 < z {
		goto E
	}
	aX = z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto E
	}
	Fn2144(m, r)
	a = m.M
E:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ
	if aZ != 0 {
		goto F
	}
	Fn2144(m, Q)
	a = m.M
F:
	b9 = Fn1785(m, l2, b+4, b+12, b+8, 0)
	a = m.M
	if b9 != 0 {
		goto ao
	}
	goto i
w:
	cg = Fn1813(m, a0, d, ba)
	a = m.M
	t = cg
	goto g
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if a4 != 20193232 {
		goto aA
	}
	a6 = 17036955
	a7 = a3
aB:
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	cf = Fn4103(m, a7, a6, s)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		t = -1
		goto g
	}
	R = -1
	a9 = a8 + R
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		t = R
		goto g
	}
	Fn2144(m, o)
	a = m.M
	t = R
	goto g
aA:
	cd = Fn2627(m, a4, 20193232)
	a = m.M
	if cd != 0 {
		goto aC
	}
	a5 = 17036996
aD:
	ce = *(*int32)(unsafe.Add(a, _consts[6]))
	a6 = a5
	a7 = ce
	goto aB
aC:
	a5 = 17036955
	goto aD
y:
	i = -1
	goto b
ak:
	if bd == 20189268 {
		cl = Fn1684(m, l1, A, 10, 0)
		a = m.M
		B = cl
		goto k
	}
	u = Fn2152(m, A)
	a = m.M
	if u == 0 {
		B = -1
		goto k
	}
	cm = Fn3003(m, l1, u)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto G
	}
	Fn2144(m, u)
	a = m.M
G:
	B = cm
	goto k
z:
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cr = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch cr + -1 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(S+p<<2))) = v
	T = p
H:
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = T + 1
	bh = 0
	goto an
am:
	cq = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	p = cq
	goto z
aF:
	*(*uint16)(unsafe.Add(a, uint32(S+p<<1))) = uint16(v)
	T = p
	goto H
aE:
	*(*uint8)(unsafe.Add(a, uint32(S+p))) = uint8(v)
	cs = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	T = cs
	goto H
}
func Fn5590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var aJ, d, l, aK, G, H, u, v, I, J, K, w, L, aL, N, x int32
	var y, aM, aN, aO, O, P, aP, aQ, Q, aR, R, S, T, aS, aT, U int32
	var aU, V, aV, aW, aX, W, X, z, aY, Y, aZ, a0, a1, a2, a3, a4 int32
	var a5, Z, aa, a6, a7, ab, a8, ac, f, b, a9, ba, bb, bc, n, ad int32
	var bd, be, h, bf, ae, af, o, ag, A, ah, ai, bg, bh, i, bi, aj int32
	var ak, p, al, B, am, bj, an, ao, ap, q, aq, bk, bl, j, bm, ar int32
	var as, r, at, bn, au, av, aw, bo, C, bp, ax, g, k, bq, ay, az int32
	var br, bs, aA, s, aB, aC, D, aD, e, bt, E, aE, t, aF, aG, aH int32
	var aI, c int32
	var F float64
	_, _, _ = aO, aX, a5
	aJ = m.G0
	d = aJ - 48
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if aK&16 == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < G {
		b = l4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = G + 1
	b = l4
c:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if a9 != 1 {
		goto s
	}
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if bb == 20198636 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l7+12)))
	n = *(*int32)(unsafe.Add(a, uint32(bc+l6<<3)))
	ad = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ad != 20225472 {
		goto t
	}
	bd = Fn3003(m, l1, n)
	a = m.M
	o = bd
f:
	if -1 < o {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		c = -1
		goto a
	}
	A = -1
	ah = ag + A
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		c = A
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = A
a:
	m.G0 = d + 48
	return c
r:
	if l == 20182860 {
		goto u
	}
	H = 20182860
	u = *(*int32)(unsafe.Add(a, uint32(l+172)))
	if u != 0 {
		goto v
	}
	v = l
w:
	if v != H {
		goto x
	}
	y = 1
j:
	if y == 0 {
		goto y
	}
u:
	F = *(*float64)(unsafe.Add(a, uint32(l4+8)))
	if uint64(base.I64_reinterpret_f64(F)<<1) < 18437736874454810624 {
		goto z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if aM != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l4
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	aO = Fn4103(m, aN, 16983224, d)
	a = m.M
	c = -1
	goto a
d:
	if f != 0 {
		b = f
		goto c
	}
	c = -1
	goto a
B:
	Z = 16985070
	aa = Fn12685(m, Z)
	a = m.M
	if -1 < aa {
		goto C
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a7, 16900328)
	a = m.M
	ac = a6
D:
	f = ac
	goto d
y:
	aX = base.B2i32(l4 == 20198636)
	if l4 == 20198636 {
		goto k
	}
	if l4 == 20150616 {
		goto k
	}
	if l4 != 20150632 {
		goto E
	}
k:
	if l4 == 20150616 {
		goto F
	}
	W = 46504
G:
	if l4 == 20198636 {
		goto H
	}
	X = W
I:
	z = 20243040 + X
	if l4 == 20150632 {
		b = z
		goto c
	}
	if l4 == 20198636 {
		b = z
		goto c
	}
	if l4 == 20150616 {
		b = z
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, aY, 16787941)
	a = m.M
	c = -1
	goto a
g:
	y = x
	goto j
v:
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if K < 1 {
		x = J
		goto g
	}
	w = u + 16
	L = K
J:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if aL == H {
		goto K
	}
	N = L + -1
	if N == 0 {
		x = J
		goto g
	}
	w = w + 4
	L = N
	goto J
L:
	x = 0
	goto g
x:
	I = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if I != 0 {
		v = I
		goto w
	}
	goto L
K:
	y = 1
	goto j
z:
	aV = *(*int32)(unsafe.Add(a, _consts[14]))
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	f = aW
	goto d
A:
	if base.F64_gt(F, float64(0)) == 0 {
		goto M
	}
	O = 16782055
	P = Fn12685(m, O)
	a = m.M
	if -1 < P {
		goto N
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aQ, 16900328)
	a = m.M
	R = aP
O:
	f = R
	goto d
M:
	if base.F64_lt(F, float64(0)) == 0 {
		goto B
	}
	S = 16782054
	T = Fn12685(m, S)
	a = m.M
	if -1 < T {
		goto P
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, aT, 16900328)
	a = m.M
	V = aS
Q:
	f = V
	goto d
N:
	Q = 0
	aR = Fn3050(m, O, P, 1, Q, Q)
	a = m.M
	R = aR
	goto O
P:
	U = 0
	aU = Fn3050(m, S, T, 1, U, U)
	a = m.M
	V = aU
	goto Q
E:
	Y = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if aZ&1 == 0 {
		goto R
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[13]))
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	f = a1
	goto d
F:
	W = 58120
	goto G
H:
	X = 52432
	goto I
R:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if a2 != 0 {
		c = 0
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a3
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	a5 = Fn4103(m, a4, 16855586, d+32)
	a = m.M
	c = -1
	goto a
C:
	ab = 0
	a8 = Fn3050(m, Z, aa, 1, ab, ab)
	a = m.M
	ac = a8
	goto D
e:
	bj = Fn5586(m, l0, l1, b)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	if ao != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	ap = -1
	if bj < 0 {
		c = ap
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aq = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aq != 20225472 {
		goto S
	}
	bk = Fn3003(m, l1, q)
	a = m.M
	r = bk
h:
	if r < 0 {
		c = ap
		goto a
	}
	at = -1
	bn = Fn5581(m, l0, l1, l5, l6, l7)
	a = m.M
	if bn <= at {
		goto T
	}
	c = 0
	goto a
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l8+4)))
	if ai != 20225472 {
		goto U
	}
	bg = Fn3003(m, l1, l8)
	a = m.M
	p = bg
i:
	if -1 < p {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		c = -1
		goto a
	}
	B = -1
	am = al + B
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		c = B
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = B
	goto a
t:
	if ad == 20189268 {
		be = Fn1684(m, l1, n, 10, 0)
		a = m.M
		o = be
		goto f
	}
	h = Fn2152(m, n)
	a = m.M
	if h == 0 {
		o = -1
		goto f
	}
	bf = Fn3003(m, l1, h)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto m
	}
	Fn2144(m, h)
	a = m.M
m:
	o = bf
	goto f
U:
	if ai == 20189268 {
		bh = Fn1684(m, l1, l8, 10, 0)
		a = m.M
		p = bh
		goto i
	}
	i = Fn2152(m, l8)
	a = m.M
	if i == 0 {
		p = -1
		goto i
	}
	bi = Fn3003(m, l1, i)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto n
	}
	Fn2144(m, i)
	a = m.M
n:
	p = bi
	goto i
S:
	if aq == 20189268 {
		bl = Fn1684(m, l1, q, 10, 0)
		a = m.M
		r = bl
		goto h
	}
	j = Fn2152(m, q)
	a = m.M
	if j == 0 {
		r = -1
		goto h
	}
	bm = Fn3003(m, l1, j)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto o
	}
	Fn2144(m, j)
	a = m.M
o:
	r = bm
	goto h
T:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l3
	au = 16
	av = d + au
	aw = 0
	bo = m.G0
	C = bo - au
	m.G0 = C
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = bp + 88
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	if g == aw {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = av
	k = Fn3064(m, 16982217, av)
	a = m.M
	if k == 0 {
		goto p
	}
	bq = Fn1145(m, g, k)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto q
	}
	Fn2144(m, k)
	a = m.M
q:
	if bq < 0 {
		goto p
	}
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = bs + 88
	s = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = g
	if s == br {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
b:
	m.G0 = C + 16
	c = at
	goto a
p:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = D + 88
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(aD))) = g
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bt == 0 {
		goto V
	}
	E = D + 88
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = aE
	Fn1104(m, e, g)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	if t == aE {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto b
	}
	Fn2144(m, t)
	a = m.M
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(D+88))) = g
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
}
func Fn6458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 65535
}
func Fn8084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d6, d7, b, d8, F, d9, aS, ea, eb, ec, ed, aT, ee, aU, aV int32
	var aW, ef, eg, aX, eh, ei, aY, aZ, ej, ek, el, em, a0, al, am, l int32
	var en, eo, ep, eq, er, es, an, a1, a2, et, ao, ap, eu, a3, a4, a5 int32
	var ev, I, N, ew, ex, ey, ez, a6, eA, aq, a7, X, eB, a8, eC, Y int32
	var eD, a9, eE, ba, eF, eG, eH, bb, Z, eI, bc, eJ, bd, eK, eL, be int32
	var eM, bf, eN, bg, eO, ar, eP, y, bh, bi, n, eQ, eR, eS, eT, eU int32
	var eV, bj, eW, eX, eY, as, at, eZ, bk, au, e0, e1, bl, e2, e3, bm int32
	var e4, e5, J, bn, O, e6, P, bo, e7, bp, e8, bq, e9, br, fa, bs int32
	var bt, fb, bu, bv, bw, bx, by, fc, bz, fd, fe, z, bA, bB, o, ff int32
	var fg, fh, fi, fj, fk, bC, fl, fm, bD, bE, fn, fo, bF, fp, bG, fq int32
	var bH, fr, bI, fs, bJ, ft, bK, aa, fu, fv, fw, bL, fx, fy, fz, fA int32
	var bM, fB, fC, fD, bN, fE, fF, fG, bO, bP, fH, bQ, bR, bS, bT, bU int32
	var fI, bV, fJ, fK, fL, av, fM, bW, bX, fN, fO, bY, fP, fQ, fR, fS int32
	var fT, bZ, fU, fV, fW, fX, fY, fZ, b0, b1, b2, G, f0, b3, aw, b4 int32
	var ab, f1, f2, f3, f4, ax, f5, f6, f7, f8, f9, ga, e, b5, b6, b7 int32
	var gb, gc, b8, gd, ge, b9, ca, gf, gg, gh, gi, cb, cc, cd, p, gj int32
	var gk, gl, gm, gn, gp, ce, gq, gr, ay, cf, cg, Q, gs, gt, gu, gv int32
	var az, gw, gx, gy, gz, gA, gB, f, ch, ci, cj, gC, gD, ck, gE, gF int32
	var cl, cm, gG, gH, gI, gJ, cn, co, cp, q, gK, gL, gM, gN, gO, gP int32
	var cq, gQ, gR, aA, cr, cs, gS, gT, gU, R, ac, ct, cu, gV, gW, aB int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, S, cv, ad, g5, g6, g7, g8, g9 int32
	var g, cw, cx, cy, ha, hb, cz, hc, hd, cA, cB, he, hf, hg, hh, cC int32
	var cD, cE, r, hi, hj, hk, hl, hm, hn, cF, ho, hp, hq, cG, aC, cH int32
	var T, cI, cJ, hr, cK, hs, ht, hu, cL, hv, hw, hx, hy, hz, hA, U int32
	var cM, ae, hB, hC, hD, hE, hF, h, cN, cO, cP, hG, hH, cQ, hI, hJ int32
	var cR, cS, hK, hL, hM, hN, cT, cU, cV, s, hO, hP, hQ, hR, hS, hT int32
	var cW, hU, hV, hW, cX, aD, cY, V, cZ, c0, hX, c1, hY, hZ, h0, c2 int32
	var h1, h2, h3, h4, h5, c3, h6, A, c4, c5, t, h7, h8, h9, ia, ib int32
	var ic, c6, id, ie, aE, c7, ig, ih, c8, ii, ij, ik, aF, il, B, c9 int32
	var da, u, im, in, io, ip, iq, ir, db, is, it, iu, af, W, K, iv int32
	var iw, j, v, c, dc, ix, iy, iz, iA, iB, iC, L, iD, iE, aG, aH int32
	var dd, de, iF, df, iG, iH, dg, dh, ag, aI, di, dj, iI, dk, iJ, iK int32
	var dl, iL, ah, aJ, dm, dn, iM, do, iN, iO, dp, dq, iP, iQ, iR, dr int32
	var ai, aj, iS, ds, dt, du, iT, dv, iU, iV, dw, dx, iW, dy, aK, aL int32
	var dz, dA, iX, dB, iY, iZ, dC, i0, aM, dD, ak, i1, dE, i2, dF, i3 int32
	var i4, dG, i5, i6, i7, i8, aN, dH, dI, i9, aO, C, dJ, dK, w, ja int32
	var jb, jc, jd, je, jf, dL, jg, jh, i, aP, d, dM, dN, aQ, dO, H int32
	var ji, dP, jj, jk, dQ, jl, dR, jm, jn, dS, jo, jp, dT, jq, jr, dU int32
	var js, jt, ju, dV, jv, jw, jx, dW, aR, jy, jz, dX, jA, jB, dY, jC int32
	var dZ, jD, d0, d1, jE, D, d2, d3, x, jF, jG, jH, jI, jJ, jK, d4 int32
	var jL, d5, jM, k int32
	E = -2
	if l0 == 0 {
		k = E
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d6 == 0 {
		k = E
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d7 == 0 {
		k = E
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		k = E
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if d8 != l0 {
		k = E
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch F + -57 {
	case 0, 12, 16, 34, 46, 56:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		k = E
		goto a
	default:
	}
	if F == 666 {
		goto j
	}
	if F != 42 {
		k = E
		goto a
	}
j:
	if 5 < uint32(l1) {
		k = E
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d9 == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aS == 0 {
		goto M
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ea == 0 {
		goto k
	}
M:
	if l1 == 4 {
		goto l
	}
	if F != 666 {
		goto l
	}
k:
	eb = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eb
	return -2
a:
	return k
l:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ec == 0 {
		ed = *(*int32)(unsafe.Add(a, _consts[16]))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ed
		return -5
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ee == 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if aU != 16 {
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	ef = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(aV+ef))) = uint8(eg)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX + aW
	eh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(aX+eh))) = uint8(ei)
	aY = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint16(aY)
	a0 = aY
P:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a0
Q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(al) < uint32(am) {
		goto R
	}
	l = am
S:
	if l == 0 {
		ao = am
		ap = al
		goto m
	}
	if l == 0 {
		goto T
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, en, eo, l)
T:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ep + l
	eq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eq + l
	er = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = er + l
	es = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = es - l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a2 = a1 - l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2
	if a1 != l {
		ao = an
		ap = a2
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = et
	ao = an
	ap = 0
m:
	if ao == 0 {
		goto U
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = eu
	N = ap
c:
	if I == 42 {
		goto V
	}
	if I != 666 {
		as = I
		goto n
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ew == 0 {
		af = l0
		W = l1
		K = b
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ex
	return -5
N:
	if aS != 0 {
		I = F
		N = 0
		goto c
	}
	a3 = 0
	if l1 == 4 {
		I = F
		N = a3
		goto c
	}
	if l1 == 5 {
		goto W
	}
	a4 = 0
X:
	if 4 < aT {
		goto Y
	}
	a5 = 0
Z:
	if a5+aT<<1 < a4+l1<<1 {
		I = F
		N = a3
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ev
	return -5
O:
	if aU < 8 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ + 1
	ej = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+ej))) = uint8(ek)
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = uint16(el)
	em = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	a0 = em + -8
	goto P
R:
	l = al
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	return 0
W:
	a4 = -9
	goto X
Y:
	a5 = -9
	goto Z
d:
	if aP == 4 {
		goto aa
	}
	return 0
e:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if dc != 0 {
		goto ab
	}
	ix = Fn8086(m, c, v)
	a = m.M
	L = ix
f:
	if L&-2 != 2 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 666
ac:
	if L&-3 != 0 {
		goto ad
	}
	iD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if iD != 0 {
		k = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	return 0
o:
	iv = *(*int32)(unsafe.Add(a, uint32(K)+116))
	if iv != 0 {
		j = af
		v = W
		c = K
		goto e
	}
	if W != 0 {
		goto ae
	}
	return 0
g:
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if iu != 0 {
		j = l0
		v = l1
		c = b
		goto e
	}
	af = l0
	W = l1
	K = b
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	return 0
af:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	return 0
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	return 0
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	return 0
q:
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+44))
	if h5 == 0 {
		goto ai
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c3+2) <= uint32(h6) {
		aE = c3
		goto aj
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn8103(m, A)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(c4) < uint32(c5) {
		goto ak
	}
	t = c5
al:
	if t == 0 {
		goto r
	}
	if t == 0 {
		goto am
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	base.MemoryCopy(m, h7, h8, t)
am:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h9 + t
	ia = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ia + t
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ib + t
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ic - t
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = c6 - t
	if c6 != t {
		goto r
	}
	id = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = id
r:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ie != 0 {
		goto af
	}
	aE = 0
aj:
	c7 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE + c7
	ig = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*uint8)(unsafe.Add(a, uint32(ig+aE))) = uint8(ih)
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c8 + c7
	ii = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ik = int32(uint32(ij) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c8+ii))) = uint8(ik)
	aF = 0
	il = Fn8075(m, aF, aF, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = il
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn8103(m, B)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(c9) < uint32(da) {
		goto an
	}
	u = da
ao:
	if u == 0 {
		goto s
	}
	if u == 0 {
		goto ap
	}
	im = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	in = *(*int32)(unsafe.Add(a, uint32(B)+16))
	base.MemoryCopy(m, im, in, u)
ap:
	io = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = io + u
	ip = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ip + u
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = iq + u
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ir - u
	db = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = db - u
	if db != u {
		goto s
	}
	is = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = is
s:
	it = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if it == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	return 0
t:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+36))
	if hz == 0 {
		goto h
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = hA
aq:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ae != hB {
		aD = ae
		cY = cM
		V = U
		goto ar
	}
	hC = *(*int32)(unsafe.Add(a, uint32(cM)+44))
	if hC == 0 {
		goto u
	}
	if uint32(ae) <= uint32(U) {
		goto u
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	hE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hF = Fn8075(m, hD, hE+U, ae-U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hF
u:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	if cN != 16 {
		goto as
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cO + cP
	hG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(cO+hG))) = uint8(hH)
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cQ + cP
	hI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(cQ+hI))) = uint8(hJ)
	cR = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))) = uint16(cR)
	cT = cR
at:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = cT
au:
	cU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(cU) < uint32(cV) {
		goto av
	}
	s = cV
aw:
	if s == 0 {
		goto v
	}
	if s == 0 {
		goto ax
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	base.MemoryCopy(m, hO, hP, s)
ax:
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hQ + s
	hR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = hR + s
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hS + s
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = hT - s
	cW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cW - s
	if cW != s {
		goto v
	}
	hU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = hU
v:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if hV != 0 {
		goto ag
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cX = 0
	aD = cX
	cY = hW
	V = cX
ar:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cZ + c0
	hX = *(*int32)(unsafe.Add(a, uint32(cY)+36))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+hX))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD + c0
	hY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(hY+aD))) = uint8(c1)
	if c1 != 0 {
		U = V
		goto aq
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+44))
	if h0 == 0 {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(c2) <= uint32(V) {
		goto h
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h3 = Fn8075(m, h1, h2+V, c2-V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h3
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 103
	goto q
w:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+28))
	if g3 == 0 {
		goto ay
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = g4
az:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ad != g5 {
		aC = ad
		cH = cv
		T = S
		goto aA
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(cv)+44))
	if g6 == 0 {
		goto x
	}
	if uint32(ad) <= uint32(S) {
		goto x
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g9 = Fn8075(m, g7, g8+S, ad-S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g9
x:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	if cw != 16 {
		goto aB
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cx + cy
	ha = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(cx+ha))) = uint8(hb)
	cz = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cz + cy
	hc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(cz+hc))) = uint8(hd)
	cA = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint16(cA)
	cC = cA
aC:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = cC
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(cD) < uint32(cE) {
		goto aE
	}
	r = cE
aF:
	if r == 0 {
		goto y
	}
	if r == 0 {
		goto aG
	}
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	base.MemoryCopy(m, hi, hj, r)
aG:
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hk + r
	hl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = hl + r
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hm + r
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = hn - r
	cF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cF - r
	if cF != r {
		goto y
	}
	ho = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ho
y:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if hp != 0 {
		goto ah
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cG = 0
	aC = cG
	cH = hq
	T = cG
aA:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cI + cJ
	hr = *(*int32)(unsafe.Add(a, uint32(cH)+28))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cI+hr))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC + cJ
	hs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(hs+aC))) = uint8(cK)
	if cK != 0 {
		S = T
		goto az
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+44))
	if hu == 0 {
		goto z
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cL) <= uint32(T) {
		goto z
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hx = Fn8075(m, hv, hw+T, cL-T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hx
z:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 91
	goto t
A:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	if b2 == 0 {
		goto aH
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+20)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aw = f0 - b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(G+aw) <= uint32(b4) {
		R = G
		ac = aw
		ct = b2
		cu = b3
		goto aI
	}
	ab = b4 - G
	if ab == 0 {
		goto aJ
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, f1+G, f3+f4, ab)
aJ:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+44))
	if f6 == 0 {
		goto B
	}
	if uint32(ax) <= uint32(G) {
		goto B
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f9 = Fn8075(m, f7, f8+G, ax-G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f9
B:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ga + ab
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	if b5 != 16 {
		goto aK
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b6 + b7
	gb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(b6+gb))) = uint8(gc)
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b8 + b7
	gd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(b8+gd))) = uint8(ge)
	b9 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = uint16(b9)
	cb = b9
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))) = cb
aM:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(cc) < uint32(cd) {
		goto aN
	}
	p = cd
aO:
	if p == 0 {
		goto C
	}
	if p == 0 {
		goto aP
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, gj, gk, p)
aP:
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gl + p
	gm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = gm + p
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gn + p
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gp - p
	ce = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ce - p
	if ce != p {
		goto C
	}
	gq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = gq
C:
	gr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gr != 0 {
		goto p
	}
	ay = aw - ab
	cf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ay) <= uint32(cf) {
		cs = ay
		goto aQ
	}
	cg = ay
	Q = cf
aR:
	if Q == 0 {
		goto aS
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+16))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, gs, gu+gv, Q)
aS:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	gw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+44))
	if gx == 0 {
		goto D
	}
	if az == 0 {
		goto D
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gA = Fn8075(m, gy, gz, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = gA
D:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gB + Q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	if ch != 16 {
		goto aT
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ci + cj
	gC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(ci+gC))) = uint8(gD)
	ck = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ck + cj
	gE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(ck+gE))) = uint8(gF)
	cl = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = uint16(cl)
	cn = cl
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = cn
aV:
	co = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(co) < uint32(cp) {
		goto aW
	}
	q = cp
aX:
	if q == 0 {
		goto E
	}
	if q == 0 {
		goto aY
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	base.MemoryCopy(m, gK, gL, q)
aY:
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gM + q
	gN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gN + q
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gO + q
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = gP - q
	cq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cq - q
	if cq != q {
		goto E
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gQ
E:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gR != 0 {
		goto p
	}
	aA = cg - Q
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(cr) < uint32(aA) {
		cg = aA
		Q = cr
		goto aR
	}
	cs = aA
aQ:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+16))
	R = 0
	ac = cs
	ct = gU
	cu = gS
aI:
	if ac == 0 {
		goto aZ
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, gV+R, ct+cu, ac)
aZ:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = gW + ac
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	gX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+44))
	if gY == 0 {
		goto F
	}
	if uint32(aB) <= uint32(R) {
		goto F
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g1 = Fn8075(m, gZ, g0+R, aB-R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 73
	goto w
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	return 0
n:
	if as != 57 {
		b0 = as
		goto G
	}
	at = 0
	eZ = Fn8075(m, at, at, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eZ
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk + au
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e1 = 31
	*(*uint8)(unsafe.Add(a, uint32(bk+e0))) = uint8(e1)
	bl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bl + au
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e3 = 139
	*(*uint8)(unsafe.Add(a, uint32(bl+e2))) = uint8(e3)
	bm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm + au
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e5 = 8
	*(*uint8)(unsafe.Add(a, uint32(bm+e4))) = uint8(e5)
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J != 0 {
		goto a1
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn + O
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(bn+e6))) = uint8(P)
	bo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo + O
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(bo+e7))) = uint8(P)
	bp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp + O
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(bp+e8))) = uint8(P)
	bq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq + O
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(bq+e9))) = uint8(P)
	br = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br + O
	fa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(br+fa))) = uint8(P)
	bs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bs == 9 {
		bw = 2
		goto a2
	}
	bt = 4
	fb = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < fb {
		goto a3
	}
	bu = 0
a4:
	if bs < 2 {
		goto a5
	}
	bv = bu
a6:
	bw = bv
a2:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bx + by
	fc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(bx+fc))) = uint8(bw)
	bz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bz + by
	fd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fe = 3
	*(*uint8)(unsafe.Add(a, uint32(bz+fd))) = uint8(fe)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn8103(m, z)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(bA) < uint32(bB) {
		goto a7
	}
	o = bB
a8:
	if o == 0 {
		goto H
	}
	if o == 0 {
		goto a9
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(z)+16))
	base.MemoryCopy(m, ff, fg, o)
a9:
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fh + o
	fi = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = fi + o
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fj + o
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fk - o
	bC = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bC - o
	if bC != o {
		goto H
	}
	fl = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = fl
H:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if fm == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	return 0
V:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ey == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a6 = 0
	eA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < eA {
		X = a6
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aq < 2 {
		X = a6
		goto i
	}
	if uint32(aq) < 6 {
		X = 64
		goto i
	}
	if aq == 6 {
		goto bb
	}
	a7 = 192
bc:
	X = a7
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N + 1
	eB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = X | (ez<<12 + -30720)
	eC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eC != 0 {
		goto bd
	}
	Y = a8
be:
	eD = int32(uint32(Y) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(eB+N))) = uint8(eD)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9 + 1
	eE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ba = 31
	eF = base.I32_rem_u_s(Y, ba)
	eG = eF | Y ^ ba
	*(*uint8)(unsafe.Add(a, uint32(a9+eE))) = uint8(eG)
	eH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eH == 0 {
		goto bf
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + Z
	eI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eJ = int32(uint32(bc) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bb+eI))) = uint8(eJ)
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd + Z
	eK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eL = int32(uint32(bc) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bd+eK))) = uint8(eL)
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be + Z
	eM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eN = int32(uint32(bf) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(be+eM))) = uint8(eN)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bg + Z
	eO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(bg+eO))) = uint8(bf)
bf:
	ar = 0
	eP = Fn8072(m, ar, ar, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eP
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn8103(m, y)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(bh) < uint32(bi) {
		goto bg
	}
	n = bi
bh:
	if n == 0 {
		goto I
	}
	if n == 0 {
		goto bi
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(y)+16))
	base.MemoryCopy(m, eQ, eR, n)
bi:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eS + n
	eT = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = eT + n
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eU + n
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eV - n
	bj = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bj - n
	if bj != n {
		goto I
	}
	eW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = eW
I:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if eX != 0 {
		goto a0
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = eY
	goto n
bb:
	a7 = 128
	goto bc
bd:
	Y = a8 | 32
	goto be
bg:
	n = bh
	goto bh
G:
	switch b0 + -69 {
	case 0:
		goto A
	default:
		goto g
	case 4:
		goto w
	case 22:
		goto t
	case 34:
		goto q
	}
ba:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b0 = fZ
	goto G
a1:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD + 1
	bE = 2
	fn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(J)+44))
	if fo != 0 {
		goto bj
	}
	bF = 0
bk:
	fp = *(*int32)(unsafe.Add(a, uint32(J)))
	bG = 0
	fq = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if fq != 0 {
		goto bl
	}
	bH = bG
bm:
	fr = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if fr != 0 {
		goto bn
	}
	bI = 0
bo:
	fs = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if fs != 0 {
		goto bp
	}
	bJ = 0
bq:
	ft = bF | base.B2i32(fp != bG) | bH | bI | bJ
	*(*uint8)(unsafe.Add(a, uint32(bD+fn))) = uint8(ft)
	bK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bK + aa
	fu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	*(*uint8)(unsafe.Add(a, uint32(bK+fu))) = uint8(fw)
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bL + aa
	fx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	fA = int32(uint32(fz) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bL+fx))) = uint8(fA)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bM + aa
	fB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(fC)+6)))
	*(*uint8)(unsafe.Add(a, uint32(bM+fB))) = uint8(fD)
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bN + aa
	fE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+7)))
	*(*uint8)(unsafe.Add(a, uint32(bN+fE))) = uint8(fG)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bO == 9 {
		bS = bE
		goto br
	}
	bP = 4
	fH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < fH {
		goto bs
	}
	bQ = 0
bt:
	if bO < 2 {
		goto bu
	}
	bR = bQ
bv:
	bS = bR
br:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bT + bU
	fI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(bT+fI))) = uint8(bS)
	bV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bV + bU
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+12))
	*(*uint8)(unsafe.Add(a, uint32(bV+fJ))) = uint8(fL)
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fM = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if fM == 0 {
		bZ = av
		goto bw
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bW + bX
	fN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(av)+20))
	*(*uint8)(unsafe.Add(a, uint32(bW+fN))) = uint8(fO)
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bY + bX
	fP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+20))
	fS = int32(uint32(fR) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bY+fP))) = uint8(fS)
	fT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bZ = fT
bw:
	fU = *(*int32)(unsafe.Add(a, uint32(bZ)+44))
	if fU == 0 {
		goto bx
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fY = Fn8075(m, fV, fW, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fY
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 69
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto A
a3:
	bu = bt
	goto a4
a5:
	bv = bt
	goto a6
a7:
	o = bA
	goto a8
bj:
	bF = bE
	goto bk
bl:
	bH = 4
	goto bm
bn:
	bI = 8
	goto bo
bp:
	bJ = 16
	goto bq
bs:
	bQ = bP
	goto bt
bu:
	bR = bP
	goto bv
aK:
	if b5 < 8 {
		goto aM
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ca + 1
	gf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(ca+gf))) = uint8(gg)
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = uint16(gh)
	gi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	cb = gi + -8
	goto aL
aN:
	p = cc
	goto aO
aT:
	if ch < 8 {
		goto aV
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cm + 1
	gG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(cm+gG))) = uint8(gH)
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = uint16(gI)
	gJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	cn = gJ + -8
	goto aU
aW:
	q = co
	goto aX
aB:
	if cw < 8 {
		goto aD
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cB + 1
	he = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(cB+he))) = uint8(hf)
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = uint16(hg)
	hh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	cC = hh + -8
	goto aC
aE:
	r = cD
	goto aF
as:
	if cN < 8 {
		goto au
	}
	cS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cS + 1
	hK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(cS+hK))) = uint8(hL)
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))) = uint16(hM)
	hN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	cT = hN + -8
	goto at
av:
	s = cU
	goto aw
ak:
	t = c4
	goto al
an:
	u = c9
	goto ao
ae:
	iw = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if iw == 666 {
		i = af
		aP = W
		d = K
		goto d
	}
	j = af
	v = W
	c = K
	goto e
ab:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+136))
	switch iy + -2 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
	iB = *(*int32)(unsafe.Add(a, uint32(dc*12)+uint32(_consts[20])))
	iC = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	L = iC
	goto f
bz:
	iA = Fn8088(m, c, v)
	a = m.M
	L = iA
	goto f
by:
	iz = Fn8087(m, c, v)
	a = m.M
	L = iz
	goto f
ad:
	if L != 1 {
		i = j
		aP = v
		d = c
		goto d
	}
	switch v + -1 {
	case 0:
		goto bA
	default:
	case 4:
		goto b
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if aj < 14 {
		goto bB
	}
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	ds = int32(int64(iS) | int64(ai<<(uint(aj)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint16(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	du = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dt + du
	iT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(dt+iT))) = uint8(ds)
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dv + du
	iU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(dv+iU))) = uint8(iV)
	dw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	dx = int32(base.Ui32(int32(0)) >> (uint(16-dw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint16(dx)
	aK = dw + -13
	aL = dx
bC:
	if aK < 9 {
		goto bD
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dz + dA
	iX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(dz+iX))) = uint8(aL)
	dB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dB + dA
	iY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(dB+iY))) = uint8(iZ)
J:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = aM
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint16(aM)
	dD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dD + ak
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(dD+i1))) = uint8(ai)
	dE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dE + ak
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(dE+i2))) = uint8(aM)
	dF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dF + ak
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i4 = 65535
	*(*uint8)(unsafe.Add(a, uint32(dF+i3))) = uint8(i4)
	dG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dG + ak
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i6 = 255
	*(*uint8)(unsafe.Add(a, uint32(dG+i5))) = uint8(i6)
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i7 + ai
	if v != 3 {
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aN = i8<<1 + -2
	dH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dI = 0
	*(*uint16)(unsafe.Add(a, uint32(aN+dH))) = uint16(dI)
	if aN == dI {
		goto bE
	}
	base.MemoryFill(m, dH, int32(0), aN)
bE:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if i9 != 0 {
		goto b
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aO
b:
	C = *(*int32)(unsafe.Add(a, uint32(j)+28))
	Fn8103(m, C)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(C)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(dJ) < uint32(dK) {
		goto bF
	}
	w = dK
bG:
	if w == 0 {
		goto K
	}
	if w == 0 {
		goto bH
	}
	ja = *(*int32)(unsafe.Add(a, uint32(j)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(C)+16))
	base.MemoryCopy(m, ja, jb, w)
bH:
	jc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = jc + w
	jd = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = jd + w
	je = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = je + w
	jf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = jf - w
	dL = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = dL - w
	if dL != w {
		goto K
	}
	jg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = jg
K:
	jh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if jh != 0 {
		i = j
		aP = v
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -1
	return 0
bA:
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	aH = int32(int64(iE) | int64(int32(2)<<(uint(aG)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint16(aH)
	if aG < 14 {
		goto bI
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	de = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dd + de
	iF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(dd+iF))) = uint8(aH)
	df = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = df + de
	iG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(df+iG))) = uint8(iH)
	dg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	dh = int32(base.Ui32(int32(2)) >> (uint(16-dg) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint16(dh)
	ag = dg + -13
	aI = dh
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = ag
	if ag < 10 {
		goto bK
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = di + dj
	iI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(di+iI))) = uint8(aI)
	dk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dk + dj
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(dk+iJ))) = uint8(iK)
	dl = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint16(dl)
	iL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	ah = iL + -9
	aJ = dl
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = ah
	if ah != 16 {
		goto bM
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dn = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dm + dn
	iM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(dm+iM))) = uint8(aJ)
	do = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = do + dn
	iN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(do+iN))) = uint8(iO)
	dp = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint16(dp)
	dr = dp
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = dr
bO:
	goto b
bI:
	ag = aG + 3
	aI = aH
	goto bJ
bK:
	ah = ag + 7
	aJ = aI
	goto bL
bM:
	if ah < 8 {
		goto bO
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dq + 1
	iP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(dq+iP))) = uint8(aJ)
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint16(iQ)
	iR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	dr = iR + -8
	goto bN
bB:
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	dy = int32(int64(iW) | int64(ai<<(uint(aj)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint16(dy)
	aK = aj + 3
	aL = dy
	goto bC
bD:
	if aK < 1 {
		goto J
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dC + 1
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(dC+i0))) = uint8(aL)
	goto J
bF:
	w = dJ
	goto bG
aa:
	dM = 1
	dN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dN < dM {
		k = dM
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if dN != 2 {
		goto bP
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dO + H
	ji = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(dO+ji))) = uint8(aQ)
	dP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dP + H
	jj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(i)+48))
	dQ = 8
	jl = int32(uint32(jk) >> (uint(dQ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(dP+jj))) = uint8(jl)
	dR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dR + H
	jm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(i)+50)))
	*(*uint8)(unsafe.Add(a, uint32(dR+jm))) = uint8(jn)
	dS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dS + H
	jo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+51)))
	*(*uint8)(unsafe.Add(a, uint32(dS+jo))) = uint8(jp)
	dT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dT + H
	jq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*uint8)(unsafe.Add(a, uint32(dT+jq))) = uint8(jr)
	dU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dU + H
	js = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ju = int32(uint32(jt) >> (uint(dQ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(dU+js))) = uint8(ju)
	dV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dV + H
	jv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	*(*uint8)(unsafe.Add(a, uint32(dV+jv))) = uint8(jw)
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+11)))
	d0 = jx
bQ:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d1 + 1
	jE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*uint8)(unsafe.Add(a, uint32(d1+jE))) = uint8(d0)
	D = *(*int32)(unsafe.Add(a, uint32(i)+28))
	Fn8103(m, D)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(d2) < uint32(d3) {
		goto bR
	}
	x = d3
bS:
	if x == 0 {
		goto L
	}
	if x == 0 {
		goto bT
	}
	jF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	jG = *(*int32)(unsafe.Add(a, uint32(D)+16))
	base.MemoryCopy(m, jF, jG, x)
bT:
	jH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = jH + x
	jI = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = jI + x
	jJ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = jJ + x
	jK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = jK - x
	d4 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = d4 - x
	if d4 != x {
		goto L
	}
	jL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = jL
L:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if d5 < 1 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0 - d5
bU:
	jM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = base.B2i32(jM == 0)
	goto a
bP:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dW + aR
	jy = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jz = int32(uint32(aQ) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(dW+jy))) = uint8(jz)
	dX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dX + aR
	jA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jB = int32(uint32(aQ) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(dX+jA))) = uint8(jB)
	dY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dY + aR
	jC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+48))
	jD = int32(uint32(dZ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dY+jC))) = uint8(jD)
	d0 = dZ
	goto bQ
bR:
	x = d2
	goto bS
}
func Fn9092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var em, b, d, f, bg, R, S, bh, bi, bj, e, en, j, T, U, eo int32
	var c, ep, aP, bk, bl, bm, aQ, bn, aR, V, aS, y, bo, D, z, bp int32
	var bq, aT, aU, aV, aW, aX, E, W, br, bs, X, bt, bu, eq, Y, Z int32
	var bv, bw, bx, by, bz, bA, k, bB, er, bC, bD, es, et, bE, eu, bF int32
	var ev, bG, ew, ex, ey, ez, eA, aa, eB, eC, eD, eE, bH, aY, bI, bJ int32
	var eF, eG, bK, ab, ac, bL, bM, bN, bO, bP, bQ, ad, ae, bR, bS, bT int32
	var bU, bV, bW, A, B, eH, l, bX, bY, eI, eJ, bZ, af, b0, eK, s int32
	var eL, aZ, b1, ag, eM, eN, b2, eO, o, eP, b3, g, b4, eQ, eR, b5 int32
	var b6, a0, b7, ah, eS, eT, b8, b9, ca, eU, cb, F, eV, eW, cc, cd int32
	var eX, eY, G, eZ, e0, ce, cf, e1, p, C, e2, ai, a1, a2, cg, n int32
	var ch, e3, ci, cj, e4, e5, ck, e6, cl, e7, cm, e8, e9, fa, fb, fc int32
	var aj, fd, fe, ff, fg, cn, a3, co, cp, fh, fi, cq, ak, al, cr, cs int32
	var ct, cu, cv, cw, am, an, cx, cy, cz, cA, cB, cC, cD, cE, ao, q int32
	var fj, fk, fl, h, cF, fm, fn, cG, cH, a4, cI, ap, fo, fp, cJ, cK int32
	var cL, fq, cM, H, fr, fs, cN, cO, ft, fu, I, fv, fw, cP, cQ, a5 int32
	var fx, aq, fy, t, a6, cR, fz, cS, a7, fA, fB, fC, fD, fE, J, fF int32
	var r, u, cT, v, fG, fH, a8, fI, ar, fJ, w, a9, cU, fK, cV, ba int32
	var fL, fM, fN, fO, fP, K, fQ, i, cW, fR, fS, cX, cY, bb, cZ, as int32
	var fT, fU, c0, c1, c2, fV, c3, L, fW, fX, c4, c5, fY, fZ, N, f0 int32
	var f1, c6, c7, f2, f3, c8, c9, f4, da, f5, db, dc, f6, f7, f8, f9 int32
	var ga, at, gb, gc, gd, ge, dd, bc, de, df, gf, au, av, dg, dh, di int32
	var dj, dk, bd, be, dl, x, dm, gg, gh, gi, dn, gj, do, dp, gk, gl int32
	var gm, gn, gp, aw, gq, gr, gs, gt, dq, bf, dr, ds, gu, dt, du, ax int32
	var ay, dv, dw, dx, dy, dz, dA, dB, dC, gv, dD, az, aA, dE, dF, dG int32
	var dH, dI, dJ, O, aB, dK, dL, aC, dM, dN, gw, aD, aE, dO, dP, dQ int32
	var dR, aF, dS, dT, dU, dV, dW, P, aG, dX, dY, aH, dZ, d0, gx, aI int32
	var aJ, d1, d2, d3, d4, Q, aK, d5, d6, aL, d7, d8, gy, aM, aN, d9 int32
	var ea, eb, ec, ed, ee int32
	var aO, ef, eg, gz, gA, gB, gC, gD, eh, ei, ej, ek, gE, gF, el, gG int64
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW int64
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int64
	_, _, _, _, _ = eC, fe, fj, gc, gr
	em = m.G0
	b = em - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + 1
au:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	S = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if S == 0 {
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= bh {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bh + 1
U:
	if R == 0 {
		goto V
	}
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	if en != bj {
		goto av
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(j) <= uint32(e) {
		goto aw
	}
	T = 0
	U = 19576268
	eo = m.G0
	c = eo - 32
	m.G0 = c
	if uint32(e) < uint32(T) {
		goto ax
	}
	if uint32(e) < uint32(j) {
		goto ay
	}
	aO = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(T) <= uint32(j) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aO | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 112
	return
a:
	Q = b + 8
	aK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if aK == 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d6
	if d6 != 0 {
		goto r
	}
	Fn2144(m, aK)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if aL == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d7 {
		goto s
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d8
	if d8 != 0 {
		goto s
	}
	Fn2144(m, aL)
	a = m.M
s:
	gy = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if gy == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aN == 0 {
		goto t
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		goto t
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		goto t
	}
	Fn2144(m, aN)
	a = m.M
t:
	if aM == 0 {
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eb {
		goto h
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ec
	if ec != 0 {
		goto h
	}
	Fn2144(m, aM)
	a = m.M
h:
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ed {
		goto b
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ee
	if ee != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
W:
	if C != 0 {
		goto aA
	}
	r = 0
u:
	if uint32(f) <= uint32(r) {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+r<<2+16)))
	cT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cT + 1
aB:
	v = Fn12723(m, 39)
	a = m.M
	if v == 0 {
		goto aC
	}
	fG = 0
	gU = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(v)+31)) = gU
	gV = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = gV
	gW = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = gW
	gX = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gX
	gY = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(v))) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967257
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if fH == fG {
		goto aD
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	fI = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if a8 != fI {
		goto X
	}
	ar = l3 + 144
	fJ = m.G0
	w = fJ - 16
	m.G0 = w
	a9 = 4
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	fK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cV = cU << 1
	if uint32(a9) < uint32(cV) {
		goto aE
	}
	ba = a9
aF:
	Fn8635(m, w+a9, cU, fK, ba, 4, 36)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if fL != 1 {
		goto aG
	}
	fM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8633(m, fM, fN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	e1 = m.G0
	p = e1 - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	el = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = el | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = el | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 19576252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if f == e {
		C = f
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	eh = base.I64_extend_i32_u(int32(4630)) << 32
	bW = 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh | base.I64_extend_i32_u(b+bW)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eh | base.I64_extend_i32_u(b+100)
	Fn8591(m, b+60, 16777635, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	A = l0 + 8
	B = b + 56
	eH = m.G0
	l = eH - 32
	m.G0 = l
	bX = Fn8818(m)
	a = m.M
	Fn8799(m, l+bW, B)
	a = m.M
	if bX == 2 {
		goto aJ
	}
	Fn4821(m, bX)
	a = m.M
aJ:
	bY = -1
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[26]))
	bZ = eJ + bY
	*(*int32)(unsafe.Add(a, _consts[26])) = bZ
	af = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if af == eI {
		goto w
	}
	if 0 < bZ {
		goto aK
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	if uint32(e) <= uint32(j) {
		goto aH
	}
	aP = f + 1
	bk = aP - e
	if uint32(aP) < uint32(bk) {
		goto aL
	}
	bl = bk
aM:
	if uint32(e) < uint32(aP) {
		goto aN
	}
	bm = 0
aO:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = 2
	aR = aQ + j<<(uint(bn)%32)
	V = 0
	aS = d + 16
	y = aR + 4
	bo = 1
	D = bm
	z = aQ
aP:
	if bo == 2 {
		bq = z
		goto Y
	}
	bp = 1
	if z == 0 {
		goto Z
	}
	if z == aR {
		goto Z
	}
	aT = y
	aU = bp
	aV = D
	aW = z + 4
	aX = z
aa:
	if f != V {
		goto aQ
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	E = b + 8
	W = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if W == 0 {
		goto x
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bs
	if bs != 0 {
		goto x
	}
	Fn2144(m, W)
	a = m.M
x:
	X = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if X == 0 {
		goto y
	}
	bt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bt {
		goto y
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bu
	if bu != 0 {
		goto y
	}
	Fn2144(m, X)
	a = m.M
y:
	eq = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if eq == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(E)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if Z == 0 {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bw
	if bw != 0 {
		goto z
	}
	Fn2144(m, Z)
	a = m.M
z:
	if Y == 0 {
		goto i
	}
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
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
av:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if ep == 1 {
		goto aI
	}
	C = e
	goto W
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aO | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	eg = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eg | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eg | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ef = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ef | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ef | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	bl = 0
	goto aM
aN:
	bm = bl
	goto aO
aQ:
	k = *(*int32)(unsafe.Add(a, uint32(aS)))
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB + 1
aS:
	Fn8896(m, b+56, b+8, V)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if er != 1 {
		goto aT
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gC
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
aU:
	aT = y
	aU = bp
	aV = D + -1
	aW = 0
	aX = aR
	goto aa
Y:
	if y == aQ+e<<(uint(bn)%32) {
		goto aR
	}
	aT = y + 4
	aU = 2
	aV = D
	aW = bq
	aX = y
	goto aa
Z:
	if D != 0 {
		goto aU
	}
	bq = 0
	goto Y
aT:
	es = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if es != 1 {
		goto aV
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = eu
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = et
	ev = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	bG = ev + 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if ew != 1 {
		bH = bG
		goto aW
	}
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if ex == 3 {
		goto ab
	}
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch ey {
	default:
	case 2:
		goto aX
	case 3:
		goto ab
	}
	ez = 0
	eA = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(eA)
	aa = Fn12722(m, 112)
	a = m.M
	if aa == ez {
		goto aY
	}
	eB = 32
	*(*uint8)(unsafe.Add(a, uint32(aa)+8)) = uint8(eB)
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4294967297
	eC = 0
	eD = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(eD)
	*(*int32)(unsafe.Add(a, _consts[28])) = aa
ab:
	eE = *(*int32)(unsafe.Add(a, _consts[28]))
	bH = eE + 8
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn9078(m, b+100, l4, b+56)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bI {
		goto ac
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = bJ
	if bJ != 0 {
		goto ac
	}
	Fn2144(m, aY)
	a = m.M
ac:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eF == -1 {
		goto aZ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eG
	gD = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gD
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bK
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bE
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bF
	if ac == bK {
		goto A
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bL {
		goto A
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bM
	if bM != 0 {
		goto A
	}
	Fn2144(m, ac)
	a = m.M
A:
	if ab == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bN {
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bO
	if bO != 0 {
		goto a
	}
	Fn2144(m, ab)
	a = m.M
	goto a
c:
	V = V + 1
	aS = aS + 4
	y = aT
	bo = aU
	D = aV
	z = aW
	goto aP
ad:
	Fn2144(m, bV)
	a = m.M
	goto c
aZ:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bE
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bF
	if ae == 0 {
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bS
	if bS != 0 {
		goto B
	}
	Fn2144(m, ae)
	a = m.M
B:
	if ad == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bT {
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bU
	if bU != 0 {
		goto c
	}
	bV = ad
	goto ad
aV:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ == 0 {
		bV = k
		goto ad
	}
	goto c
aX:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = b + 56
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b4 == 2 {
		goto C
	}
	if b4 != 0 {
		goto a1
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eQ == 0 {
		goto C
	}
	eR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cb = eR
a2:
	Fn12725(m, cb)
	a = m.M
C:
	F = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if F == 0 {
		goto j
	}
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[26]))
	if eV < eW {
		goto a3
	}
	Fn8601(m, F)
	a = m.M
j:
	eX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if eX < 1 {
		goto a4
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Fn12725(m, eY)
	a = m.M
a4:
	G = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if G == 0 {
		goto k
	}
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[26]))
	if eZ < e0 {
		goto a5
	}
	Fn8601(m, G)
	a = m.M
a6:
	goto a
w:
	eK = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if eK != -1 {
		goto a7
	}
	b1 = bY
	ek = ei
a8:
	ag = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if ag == 0 {
		goto D
	}
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[26]))
	if eM < eN {
		goto a9
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	b0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b0 + 1
	goto w
D:
	eO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = eO
	gE = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gE
	o = Fn12722(m, 32)
	a = m.M
	if o == 0 {
		goto ba
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eP
	gF = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = gF
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ek
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b1
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+28)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(b3)
	m.G0 = l + 32
	goto a0
bb:
	Fn8633(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	s = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if s != 0 {
		goto bc
	}
	ej = 1
bd:
	b1 = s
	ek = base.I64_extend_i32_u(s)<<32 | ej
	goto a8
bc:
	eL = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aZ = Fn12722(m, s)
	a = m.M
	if aZ == 0 {
		goto bb
	}
	if s == 0 {
		goto be
	}
	base.MemoryCopy(m, aZ, eL, s)
be:
	ej = base.I64_extend_i32_u(aZ)
	goto bd
a9:
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b2 + 1
	goto D
ba:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b6 == 0 {
		goto bf
	}
	a0 = b5
	b7 = b6
bg:
	ah = *(*int32)(unsafe.Add(a, uint32(a0)))
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[26]))
	if eS < eT {
		goto bh
	}
	Fn8601(m, ah)
	a = m.M
E:
	ca = b7 + -1
	if ca != 0 {
		a0 = a0 + 4
		b7 = ca
		goto bg
	}
bf:
	eU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eU == 0 {
		goto C
	}
	cb = b5
	goto a2
bh:
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b8 {
		goto E
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b9
	if b9 != 0 {
		goto E
	}
	Fn2144(m, ah)
	a = m.M
	goto E
a3:
	cc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cd
	if cd != 0 {
		goto j
	}
	Fn2144(m, F)
	a = m.M
	goto j
k:
	goto a6
a5:
	ce = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cf
	if cf != 0 {
		goto k
	}
	Fn2144(m, G)
	a = m.M
	goto k
d:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto ae
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dW
	if dW != 0 {
		goto ae
	}
	Fn2144(m, d)
	a = m.M
ae:
	P = b + 8
	aG = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if aG == 0 {
		goto F
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dX {
		goto F
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dY
	if dY != 0 {
		goto F
	}
	Fn2144(m, aG)
	a = m.M
F:
	aH = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if aH == 0 {
		goto G
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dZ {
		goto G
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d0
	if d0 != 0 {
		goto G
	}
	Fn2144(m, aH)
	a = m.M
G:
	gx = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if gx == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(P)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if aJ == 0 {
		goto H
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d1 {
		goto H
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d2
	if d2 != 0 {
		goto H
	}
	Fn2144(m, aJ)
	a = m.M
H:
	if aI == 0 {
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d3 {
		goto l
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d4
	if d4 != 0 {
		goto l
	}
	Fn2144(m, aI)
	a = m.M
l:
	goto b
af:
	Fn2144(m, dU)
	a = m.M
	goto d
ag:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g7
	dS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dS {
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dT
	if dT != 0 {
		goto d
	}
	dU = aF
	goto af
v:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dI {
		goto ah
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	if dJ != 0 {
		goto ah
	}
	Fn2144(m, d)
	a = m.M
ah:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	O = b + 8
	aB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if aB == 0 {
		goto I
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dK {
		goto I
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dL
	if dL != 0 {
		goto I
	}
	Fn2144(m, aB)
	a = m.M
I:
	aC = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if aC == 0 {
		goto J
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dM {
		goto J
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dN
	if dN != 0 {
		goto J
	}
	Fn2144(m, aC)
	a = m.M
J:
	gw = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if gw == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(O)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if aE == 0 {
		goto K
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dP
	if dP != 0 {
		goto K
	}
	Fn2144(m, aE)
	a = m.M
K:
	if aD == 0 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dQ {
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dR
	if dR != 0 {
		goto m
	}
	Fn2144(m, aD)
	a = m.M
m:
	goto b
aC:
	Fn8571(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gv
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g3
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dD
	az = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = dB
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = dC
	if aA == dD {
		goto L
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dE {
		goto L
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dF
	if dF != 0 {
		goto L
	}
	Fn2144(m, aA)
	a = m.M
L:
	if az == 0 {
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dG {
		goto d
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dH
	if dH != 0 {
		goto d
	}
	dU = az
	goto af
bi:
	Fn8571(m, 1, 41)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = 0
	a1 = d + 16
	a2 = e2
	cg = C << 2
bj:
	if f != ai {
		goto bk
	}
	ao = f
bl:
	if uint32(C) <= uint32(f) {
		r = ao
		goto u
	}
	q = Fn12723(m, 41)
	a = m.M
	if q == 0 {
		goto bi
	}
	fj = 0
	fk = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(q)+40)) = uint8(fk)
	gL = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = gL
	gM = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gM
	gN = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = gN
	gO = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(q))) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 176093659136
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967255
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if fl != 0 {
		goto bm
	}
	h = b + 56
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if cF == 2 {
		goto M
	}
	if cF != 0 {
		goto bn
	}
	fm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fm == 0 {
		goto M
	}
	fn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cM = fn
bo:
	Fn12725(m, cM)
	a = m.M
M:
	H = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if H == 0 {
		goto n
	}
	fr = 0
	fs = *(*int32)(unsafe.Add(a, _consts[26]))
	if fr < fs {
		goto bp
	}
	Fn8601(m, H)
	a = m.M
n:
	ft = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ft < 1 {
		goto bq
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Fn12725(m, fu)
	a = m.M
bq:
	I = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if I == 0 {
		goto o
	}
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[26]))
	if fv < fw {
		goto br
	}
	Fn8601(m, I)
	a = m.M
bs:
	r = ao
	goto u
bt:
	ao = cD
	goto bl
bk:
	n = *(*int32)(unsafe.Add(a, uint32(a1)))
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ch + 1
bu:
	Fn8896(m, b+56, b+8, ai)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if e3 == 0 {
		goto bv
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gJ
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
bv:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e4 != 1 {
		goto bw
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = e6
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = e5
	e7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	cm = e7 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cm
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if e8 != 1 {
		cn = cm
		goto bx
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if e9 == 3 {
		goto aj
	}
	fa = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch fa {
	default:
	case 2:
		goto by
	case 3:
		goto aj
	}
	fb = 0
	fc = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(fc)
	aj = Fn12722(m, 112)
	a = m.M
	if aj == fb {
		goto bz
	}
	fd = 32
	*(*uint8)(unsafe.Add(a, uint32(aj)+8)) = uint8(fd)
	*(*int64)(unsafe.Add(a, uint32(aj))) = 4294967297
	fe = 0
	ff = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(ff)
	*(*int32)(unsafe.Add(a, _consts[28])) = aj
aj:
	fg = *(*int32)(unsafe.Add(a, _consts[28]))
	cn = fg + 8
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn9078(m, b+100, l4, b+56)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	co = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < co {
		goto ak
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cp
	if cp != 0 {
		goto ak
	}
	Fn2144(m, a3)
	a = m.M
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if fh == -1 {
		goto bA
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fi
	gK = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gK
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = cq
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ck
	al = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = cl
	if al == cq {
		goto N
	}
	cr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cr {
		goto N
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cs
	if cs != 0 {
		goto N
	}
	Fn2144(m, al)
	a = m.M
N:
	if ak == 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ct {
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cu
	if cu != 0 {
		goto a
	}
	Fn2144(m, ak)
	a = m.M
	goto a
e:
	cC = 4
	cD = ai + 1
	cE = cg + -4
	if cE != 0 {
		ai = cD
		a1 = a1 + cC
		a2 = a2 + cC
		cg = cE
		goto bj
	}
	goto bt
al:
	Fn2144(m, cB)
	a = m.M
	goto e
bA:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ck
	an = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = cl
	if an == 0 {
		goto O
	}
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cx {
		goto O
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cy
	if cy != 0 {
		goto O
	}
	Fn2144(m, an)
	a = m.M
O:
	if am == 0 {
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cz {
		goto e
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cA
	if cA != 0 {
		goto e
	}
	cB = am
	goto al
bw:
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		goto e
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw == 0 {
		cB = n
		goto al
	}
	goto e
by:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	fx = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if a5 != fx {
		goto am
	}
	aq = l3 + 144
	fy = m.G0
	t = fy - 16
	m.G0 = t
	a6 = 4
	cR = *(*int32)(unsafe.Add(a, uint32(aq)))
	fz = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cS = cR << 1
	if uint32(a6) < uint32(cS) {
		goto bB
	}
	a7 = a6
bC:
	Fn8635(m, t+a6, cR, fz, a7, 4, 36)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fA != 1 {
		goto bD
	}
	fB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, fB, fC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cH == 0 {
		goto bE
	}
	a4 = cG
	cI = cH
bF:
	ap = *(*int32)(unsafe.Add(a, uint32(a4)))
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[26]))
	if fo < fp {
		goto bG
	}
	Fn8601(m, ap)
	a = m.M
P:
	cL = cI + -1
	if cL != 0 {
		a4 = a4 + 4
		cI = cL
		goto bF
	}
bE:
	fq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fq == 0 {
		goto M
	}
	cM = cG
	goto bo
bG:
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cJ {
		goto P
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cK
	if cK != 0 {
		goto P
	}
	Fn2144(m, ap)
	a = m.M
	goto P
bp:
	cN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cN {
		goto n
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cO
	if cO != 0 {
		goto n
	}
	Fn2144(m, H)
	a = m.M
	goto n
o:
	goto bs
br:
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto o
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto o
	}
	Fn2144(m, I)
	a = m.M
	goto o
am:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = a5 + 1
	fE = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	J = fE + a5*36
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(J))) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = gT
	fF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = fF
	r = ao
	goto u
bB:
	a7 = cS
	goto bC
bD:
	fD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a7
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = fD
	m.G0 = t + 16
	goto am
an:
	Fn8896(m, b+56, b+8, C)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f2 != 0 {
		aF = u
		goto ag
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if f3&1 != 0 {
		goto bH
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c8 {
		goto g
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	if c9 == 0 {
		dk = u
		goto ao
	}
g:
	if f-r == 1 {
		goto v
	}
	bd = r<<2 + d + 20
	be = C + 1
	dl = r ^ -1 + f
bI:
	x = *(*int32)(unsafe.Add(a, uint32(bd)))
	dm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dm {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dm + 1
bJ:
	Fn8896(m, b+56, b+8, be)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gg == 1 {
		aF = x
		goto ag
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gh != 1 {
		goto bK
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dn = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = gj
	do = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	dp = 19576368
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if gk != 1 {
		dq = dp
		goto bL
	}
	gl = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if gl == 3 {
		goto ap
	}
	gm = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch gm {
	default:
	case 2:
		goto bM
	case 3:
		goto ap
	}
	gn = 0
	gp = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(gp)
	aw = Fn12722(m, 112)
	a = m.M
	if aw == gn {
		goto bN
	}
	gq = 32
	*(*uint8)(unsafe.Add(a, uint32(aw)+8)) = uint8(gq)
	*(*int64)(unsafe.Add(a, uint32(aw))) = 4294967297
	gr = 0
	gs = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(gs)
	*(*int32)(unsafe.Add(a, _consts[28])) = aw
ap:
	gt = *(*int32)(unsafe.Add(a, _consts[28]))
	dq = gt + 8
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn9078(m, b+100, l4, b+56)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ds
	if ds != 0 {
		goto aq
	}
	Fn2144(m, bf)
	a = m.M
aq:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if gu == -1 {
		goto bO
	}
	dB = dn
	dC = do
	goto ai
aD:
	i = b + 56
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if cW == 2 {
		goto Q
	}
	if cW != 0 {
		goto bP
	}
	fR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fR == 0 {
		goto Q
	}
	fS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c3 = fS
bQ:
	Fn12725(m, c3)
	a = m.M
Q:
	L = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if L == 0 {
		goto p
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[26]))
	if fW < fX {
		goto bR
	}
	Fn8601(m, L)
	a = m.M
p:
	fY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if fY < 1 {
		goto bS
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Fn12725(m, fZ)
	a = m.M
bS:
	N = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if N == 0 {
		goto q
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[26]))
	if f0 < f1 {
		goto bT
	}
	Fn8601(m, N)
	a = m.M
bU:
	goto an
X:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = a8 + 1
	fP = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	K = fP + a8*36
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(K))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = g2
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = fQ
	goto an
aE:
	ba = cV
	goto aF
aG:
	fO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ba
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fO
	m.G0 = w + 16
	goto X
bP:
	cX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cY == 0 {
		goto bV
	}
	bb = cX
	cZ = cY
bW:
	as = *(*int32)(unsafe.Add(a, uint32(bb)))
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[26]))
	if fT < fU {
		goto bX
	}
	Fn8601(m, as)
	a = m.M
R:
	c2 = cZ + -1
	if c2 != 0 {
		bb = bb + 4
		cZ = c2
		goto bW
	}
bV:
	fV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fV == 0 {
		goto Q
	}
	c3 = cX
	goto bQ
bX:
	c0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c0 {
		goto R
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c1
	if c1 != 0 {
		goto R
	}
	Fn2144(m, as)
	a = m.M
	goto R
bR:
	c4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c4 {
		goto p
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c5
	if c5 != 0 {
		goto p
	}
	Fn2144(m, L)
	a = m.M
	goto p
q:
	goto bU
bT:
	c6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c6 {
		goto q
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c7
	if c7 != 0 {
		goto q
	}
	Fn2144(m, N)
	a = m.M
	goto q
ao:
	Fn2144(m, dk)
	a = m.M
	goto g
bH:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	da = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = f5
	db = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	dc = 19576368
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if f6 != 1 {
		dd = dc
		goto bY
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if f7 == 3 {
		goto ar
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch f8 {
	default:
	case 2:
		goto bZ
	case 3:
		goto ar
	}
	f9 = 0
	ga = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(ga)
	at = Fn12722(m, 112)
	a = m.M
	if at == f9 {
		goto b0
	}
	gb = 32
	*(*uint8)(unsafe.Add(a, uint32(at)+8)) = uint8(gb)
	*(*int64)(unsafe.Add(a, uint32(at))) = 4294967297
	gc = 0
	gd = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(gd)
	*(*int32)(unsafe.Add(a, _consts[28])) = at
ar:
	ge = *(*int32)(unsafe.Add(a, _consts[28]))
	dd = ge + 8
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn9078(m, b+100, l4, b+56)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	de = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < de {
		goto as
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = df
	if df != 0 {
		goto as
	}
	Fn2144(m, bc)
	a = m.M
as:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if gf != -1 {
		dB = da
		dC = db
		goto ai
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = da
	av = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = db
	if av == 0 {
		goto S
	}
	dg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dg {
		goto S
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dh
	if dh != 0 {
		goto S
	}
	Fn2144(m, av)
	a = m.M
S:
	if au == 0 {
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto g
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		goto g
	}
	dk = au
	goto ao
bZ:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dA = dl + -1
	if dA != 0 {
		bd = bd + 4
		be = be + 1
		dl = dA
		goto bI
	}
	goto v
at:
	Fn2144(m, dz)
	a = m.M
	goto f
bO:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = dn
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = do
	if ay == 0 {
		goto T
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dv {
		goto T
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dw
	if dw != 0 {
		goto T
	}
	Fn2144(m, ay)
	a = m.M
T:
	if ax == 0 {
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dx {
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dy
	if dy != 0 {
		goto f
	}
	dz = ax
	goto at
bK:
	dt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dt {
		goto f
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = du
	if du == 0 {
		dz = x
		goto at
	}
	goto f
bM:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var em, b, d, f, bg, R, S, bh, bi, bj, e, en, j, T, U, eo int32
	var c, ep, aP, bk, bl, bm, aQ, bn, aR, V, aS, y, bo, D, z, bp int32
	var bq, aT, aU, aV, aW, aX, E, W, br, bs, X, bt, bu, eq, Y, Z int32
	var bv, bw, bx, by, bz, bA, k, bB, er, bC, bD, es, et, bE, eu, bF int32
	var ev, bG, ew, ex, ey, ez, eA, aa, eB, eC, eD, eE, bH, aY, bI, bJ int32
	var eF, eG, bK, ab, ac, bL, bM, bN, bO, bP, bQ, ad, ae, bR, bS, bT int32
	var bU, bV, bW, A, B, eH, l, bX, bY, eI, eJ, bZ, af, b0, eK, s int32
	var eL, aZ, b1, ag, eM, eN, b2, eO, o, eP, b3, g, b4, eQ, eR, b5 int32
	var b6, a0, b7, ah, eS, eT, b8, b9, ca, eU, cb, F, eV, eW, cc, cd int32
	var eX, eY, G, eZ, e0, ce, cf, e1, p, C, e2, ai, a1, a2, cg, n int32
	var ch, e3, ci, cj, e4, e5, ck, e6, cl, e7, cm, e8, e9, fa, fb, fc int32
	var aj, fd, fe, ff, fg, cn, a3, co, cp, fh, fi, cq, ak, al, cr, cs int32
	var ct, cu, cv, cw, am, an, cx, cy, cz, cA, cB, cC, cD, cE, ao, q int32
	var fj, fk, fl, h, cF, fm, fn, cG, cH, a4, cI, ap, fo, fp, cJ, cK int32
	var cL, fq, cM, H, fr, fs, cN, cO, ft, fu, I, fv, fw, cP, cQ, a5 int32
	var fx, aq, fy, t, a6, cR, fz, cS, a7, fA, fB, fC, fD, fE, J, fF int32
	var r, u, cT, v, fG, fH, a8, fI, ar, fJ, w, a9, cU, fK, cV, ba int32
	var fL, fM, fN, fO, fP, K, fQ, i, cW, fR, fS, cX, cY, bb, cZ, as int32
	var fT, fU, c0, c1, c2, fV, c3, L, fW, fX, c4, c5, fY, fZ, N, f0 int32
	var f1, c6, c7, f2, f3, c8, c9, f4, da, f5, db, dc, f6, f7, f8, f9 int32
	var ga, at, gb, gc, gd, ge, dd, bc, de, df, gf, au, av, dg, dh, di int32
	var dj, dk, bd, be, dl, x, dm, gg, gh, gi, dn, gj, do, dp, gk, gl int32
	var gm, gn, gp, aw, gq, gr, gs, gt, dq, bf, dr, ds, gu, dt, du, ax int32
	var ay, dv, dw, dx, dy, dz, dA, dB, dC, gv, dD, az, aA, dE, dF, dG int32
	var dH, dI, dJ, O, aB, dK, dL, aC, dM, dN, gw, aD, aE, dO, dP, dQ int32
	var dR, aF, dS, dT, dU, dV, dW, P, aG, dX, dY, aH, dZ, d0, gx, aI int32
	var aJ, d1, d2, d3, d4, Q, aK, d5, d6, aL, d7, d8, gy, aM, aN, d9 int32
	var ea, eb, ec, ed, ee int32
	var aO, ef, eg, gz, gA, gB, gC, gD, eh, ei, ej, ek, gE, gF, el, gG int64
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW int64
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int64
	_, _, _, _, _ = eC, fe, fj, gc, gr
	em = m.G0
	b = em - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + 1
au:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	S = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if S == 0 {
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= bh {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bh + 1
U:
	if R == 0 {
		goto V
	}
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 32
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	bj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	if en != bj {
		goto av
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(j) <= uint32(e) {
		goto aw
	}
	T = 0
	U = 19576268
	eo = m.G0
	c = eo - 32
	m.G0 = c
	if uint32(e) < uint32(T) {
		goto ax
	}
	if uint32(e) < uint32(j) {
		goto ay
	}
	aO = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(T) <= uint32(j) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aO | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 112
	return
a:
	Q = b + 8
	aK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if aK == 0 {
		goto r
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d6
	if d6 != 0 {
		goto r
	}
	Fn2144(m, aK)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if aL == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d7 {
		goto s
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d8
	if d8 != 0 {
		goto s
	}
	Fn2144(m, aL)
	a = m.M
s:
	gy = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if gy == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aN == 0 {
		goto t
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		goto t
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		goto t
	}
	Fn2144(m, aN)
	a = m.M
t:
	if aM == 0 {
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eb {
		goto h
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ec
	if ec != 0 {
		goto h
	}
	Fn2144(m, aM)
	a = m.M
h:
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ed {
		goto b
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ee
	if ee != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
W:
	if C != 0 {
		goto aA
	}
	r = 0
u:
	if uint32(f) <= uint32(r) {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+r<<2+16)))
	cT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cT {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cT + 1
aB:
	v = Fn12723(m, 39)
	a = m.M
	if v == 0 {
		goto aC
	}
	fG = 0
	gU = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(v)+31)) = gU
	gV = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = gV
	gW = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = gW
	gX = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gX
	gY = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(v))) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 167503724544
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967257
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if fH == fG {
		goto aD
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	fI = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if a8 != fI {
		goto X
	}
	ar = l3 + 144
	fJ = m.G0
	w = fJ - 16
	m.G0 = w
	a9 = 4
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	fK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cV = cU << 1
	if uint32(a9) < uint32(cV) {
		goto aE
	}
	ba = a9
aF:
	Fn8635(m, w+a9, cU, fK, ba, 4, 36)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if fL != 1 {
		goto aG
	}
	fM = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn8633(m, fM, fN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	e1 = m.G0
	p = e1 - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	el = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = el | base.I64_extend_i32_u(p+8)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = el | base.I64_extend_i32_u(p+12)
	Fn8594(m, 16778292, p+16, 19576252)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if f == e {
		C = f
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	eh = base.I64_extend_i32_u(int32(4630)) << 32
	bW = 4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eh | base.I64_extend_i32_u(b+bW)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eh | base.I64_extend_i32_u(b+100)
	Fn8591(m, b+60, 16777635, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ei = 0
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	A = l0 + 8
	B = b + 56
	eH = m.G0
	l = eH - 32
	m.G0 = l
	bX = Fn8818(m)
	a = m.M
	Fn8799(m, l+bW, B)
	a = m.M
	if bX == 2 {
		goto aJ
	}
	Fn4821(m, bX)
	a = m.M
aJ:
	bY = -1
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[26]))
	bZ = eJ + bY
	*(*int32)(unsafe.Add(a, _consts[26])) = bZ
	af = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if af == eI {
		goto w
	}
	if 0 < bZ {
		goto aK
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	if uint32(e) <= uint32(j) {
		goto aH
	}
	aP = f + 1
	bk = aP - e
	if uint32(aP) < uint32(bk) {
		goto aL
	}
	bl = bk
aM:
	if uint32(e) < uint32(aP) {
		goto aN
	}
	bm = 0
aO:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bn = 2
	aR = aQ + j<<(uint(bn)%32)
	V = 0
	aS = d + 16
	y = aR + 4
	bo = 1
	D = bm
	z = aQ
aP:
	if bo == 2 {
		bq = z
		goto Y
	}
	bp = 1
	if z == 0 {
		goto Z
	}
	if z == aR {
		goto Z
	}
	aT = y
	aU = bp
	aV = D
	aW = z + 4
	aX = z
aa:
	if f != V {
		goto aQ
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	E = b + 8
	W = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if W == 0 {
		goto x
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bs
	if bs != 0 {
		goto x
	}
	Fn2144(m, W)
	a = m.M
x:
	X = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if X == 0 {
		goto y
	}
	bt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bt {
		goto y
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bu
	if bu != 0 {
		goto y
	}
	Fn2144(m, X)
	a = m.M
y:
	eq = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if eq == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(E)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if Z == 0 {
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bv {
		goto z
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bw
	if bw != 0 {
		goto z
	}
	Fn2144(m, Z)
	a = m.M
z:
	if Y == 0 {
		goto i
	}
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
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
av:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+216)))
	if ep == 1 {
		goto aI
	}
	C = e
	goto W
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aO | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	eg = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eg | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eg | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ef = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ef | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ef | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	bl = 0
	goto aM
aN:
	bm = bl
	goto aO
aQ:
	k = *(*int32)(unsafe.Add(a, uint32(aS)))
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB + 1
aS:
	Fn8896(m, b+56, b+8, V)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if er != 1 {
		goto aT
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gC
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
aU:
	aT = y
	aU = bp
	aV = D + -1
	aW = 0
	aX = aR
	goto aa
Y:
	if y == aQ+e<<(uint(bn)%32) {
		goto aR
	}
	aT = y + 4
	aU = 2
	aV = D
	aW = bq
	aX = y
	goto aa
Z:
	if D != 0 {
		goto aU
	}
	bq = 0
	goto Y
aT:
	es = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if es != 1 {
		goto aV
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = eu
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = et
	ev = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	bG = ev + 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if ew != 1 {
		bH = bG
		goto aW
	}
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if ex == 3 {
		goto ab
	}
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch ey {
	default:
	case 2:
		goto aX
	case 3:
		goto ab
	}
	ez = 0
	eA = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(eA)
	aa = Fn12722(m, 112)
	a = m.M
	if aa == ez {
		goto aY
	}
	eB = 32
	*(*uint8)(unsafe.Add(a, uint32(aa)+8)) = uint8(eB)
	*(*int64)(unsafe.Add(a, uint32(aa))) = 4294967297
	eC = 0
	eD = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(eD)
	*(*int32)(unsafe.Add(a, _consts[28])) = aa
ab:
	eE = *(*int32)(unsafe.Add(a, _consts[28]))
	bH = eE + 8
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn9106(m, b+100, l4, b+56)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bI {
		goto ac
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = bJ
	if bJ != 0 {
		goto ac
	}
	Fn2144(m, aY)
	a = m.M
ac:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eF == -1 {
		goto aZ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eG
	gD = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gD
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bK
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bE
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bF
	if ac == bK {
		goto A
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bL {
		goto A
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bM
	if bM != 0 {
		goto A
	}
	Fn2144(m, ac)
	a = m.M
A:
	if ab == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bN {
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bO
	if bO != 0 {
		goto a
	}
	Fn2144(m, ab)
	a = m.M
	goto a
c:
	V = V + 1
	aS = aS + 4
	y = aT
	bo = aU
	D = aV
	z = aW
	goto aP
ad:
	Fn2144(m, bV)
	a = m.M
	goto c
aZ:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = bE
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = bF
	if ae == 0 {
		goto B
	}
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto B
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bS
	if bS != 0 {
		goto B
	}
	Fn2144(m, ae)
	a = m.M
B:
	if ad == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bT {
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bU
	if bU != 0 {
		goto c
	}
	bV = ad
	goto ad
aV:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ == 0 {
		bV = k
		goto ad
	}
	goto c
aX:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = b + 56
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b4 == 2 {
		goto C
	}
	if b4 != 0 {
		goto a1
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eQ == 0 {
		goto C
	}
	eR = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cb = eR
a2:
	Fn12725(m, cb)
	a = m.M
C:
	F = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if F == 0 {
		goto j
	}
	eV = 0
	eW = *(*int32)(unsafe.Add(a, _consts[26]))
	if eV < eW {
		goto a3
	}
	Fn8601(m, F)
	a = m.M
j:
	eX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if eX < 1 {
		goto a4
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Fn12725(m, eY)
	a = m.M
a4:
	G = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if G == 0 {
		goto k
	}
	eZ = 0
	e0 = *(*int32)(unsafe.Add(a, _consts[26]))
	if eZ < e0 {
		goto a5
	}
	Fn8601(m, G)
	a = m.M
a6:
	goto a
w:
	eK = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if eK != -1 {
		goto a7
	}
	b1 = bY
	ek = ei
a8:
	ag = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if ag == 0 {
		goto D
	}
	eM = 0
	eN = *(*int32)(unsafe.Add(a, _consts[26]))
	if eM < eN {
		goto a9
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	b0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b0 + 1
	goto w
D:
	eO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = eO
	gE = *(*int64)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gE
	o = Fn12722(m, 32)
	a = m.M
	if o == 0 {
		goto ba
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eP
	gF = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = gF
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ek
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b1
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+28)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(b3)
	m.G0 = l + 32
	goto a0
bb:
	Fn8633(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	s = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if s != 0 {
		goto bc
	}
	ej = 1
bd:
	b1 = s
	ek = base.I64_extend_i32_u(s)<<32 | ej
	goto a8
bc:
	eL = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aZ = Fn12722(m, s)
	a = m.M
	if aZ == 0 {
		goto bb
	}
	if s == 0 {
		goto be
	}
	base.MemoryCopy(m, aZ, eL, s)
be:
	ej = base.I64_extend_i32_u(aZ)
	goto bd
a9:
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b2 + 1
	goto D
ba:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b6 == 0 {
		goto bf
	}
	a0 = b5
	b7 = b6
bg:
	ah = *(*int32)(unsafe.Add(a, uint32(a0)))
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[26]))
	if eS < eT {
		goto bh
	}
	Fn8601(m, ah)
	a = m.M
E:
	ca = b7 + -1
	if ca != 0 {
		a0 = a0 + 4
		b7 = ca
		goto bg
	}
bf:
	eU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if eU == 0 {
		goto C
	}
	cb = b5
	goto a2
bh:
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b8 {
		goto E
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b9
	if b9 != 0 {
		goto E
	}
	Fn2144(m, ah)
	a = m.M
	goto E
a3:
	cc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cd
	if cd != 0 {
		goto j
	}
	Fn2144(m, F)
	a = m.M
	goto j
k:
	goto a6
a5:
	ce = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cf
	if cf != 0 {
		goto k
	}
	Fn2144(m, G)
	a = m.M
	goto k
d:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto ae
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dW
	if dW != 0 {
		goto ae
	}
	Fn2144(m, d)
	a = m.M
ae:
	P = b + 8
	aG = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if aG == 0 {
		goto F
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dX {
		goto F
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dY
	if dY != 0 {
		goto F
	}
	Fn2144(m, aG)
	a = m.M
F:
	aH = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if aH == 0 {
		goto G
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dZ {
		goto G
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d0
	if d0 != 0 {
		goto G
	}
	Fn2144(m, aH)
	a = m.M
G:
	gx = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if gx == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(P)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if aJ == 0 {
		goto H
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d1 {
		goto H
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d2
	if d2 != 0 {
		goto H
	}
	Fn2144(m, aJ)
	a = m.M
H:
	if aI == 0 {
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d3 {
		goto l
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d4
	if d4 != 0 {
		goto l
	}
	Fn2144(m, aI)
	a = m.M
l:
	goto b
af:
	Fn2144(m, dU)
	a = m.M
	goto d
ag:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g7
	dS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dS {
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dT
	if dT != 0 {
		goto d
	}
	dU = aF
	goto af
v:
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dI {
		goto ah
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	if dJ != 0 {
		goto ah
	}
	Fn2144(m, d)
	a = m.M
ah:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	O = b + 8
	aB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if aB == 0 {
		goto I
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dK {
		goto I
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dL
	if dL != 0 {
		goto I
	}
	Fn2144(m, aB)
	a = m.M
I:
	aC = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if aC == 0 {
		goto J
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dM {
		goto J
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dN
	if dN != 0 {
		goto J
	}
	Fn2144(m, aC)
	a = m.M
J:
	gw = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if gw == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(O)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if aE == 0 {
		goto K
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dP
	if dP != 0 {
		goto K
	}
	Fn2144(m, aE)
	a = m.M
K:
	if aD == 0 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dQ {
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dR
	if dR != 0 {
		goto m
	}
	Fn2144(m, aD)
	a = m.M
m:
	goto b
aC:
	Fn8571(m, 1, 39)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = gv
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g3
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dD
	az = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = dB
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = dC
	if aA == dD {
		goto L
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dE {
		goto L
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dF
	if dF != 0 {
		goto L
	}
	Fn2144(m, aA)
	a = m.M
L:
	if az == 0 {
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dG {
		goto d
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dH
	if dH != 0 {
		goto d
	}
	dU = az
	goto af
bi:
	Fn8571(m, 1, 41)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = 0
	a1 = d + 16
	a2 = e2
	cg = C << 2
bj:
	if f != ai {
		goto bk
	}
	ao = f
bl:
	if uint32(C) <= uint32(f) {
		r = ao
		goto u
	}
	q = Fn12723(m, 41)
	a = m.M
	if q == 0 {
		goto bi
	}
	fj = 0
	fk = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(q)+40)) = uint8(fk)
	gL = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = gL
	gM = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gM
	gN = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = gN
	gO = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = gO
	gP = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(q))) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 176093659136
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967255
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+156)))
	if fl != 0 {
		goto bm
	}
	h = b + 56
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if cF == 2 {
		goto M
	}
	if cF != 0 {
		goto bn
	}
	fm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fm == 0 {
		goto M
	}
	fn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cM = fn
bo:
	Fn12725(m, cM)
	a = m.M
M:
	H = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if H == 0 {
		goto n
	}
	fr = 0
	fs = *(*int32)(unsafe.Add(a, _consts[26]))
	if fr < fs {
		goto bp
	}
	Fn8601(m, H)
	a = m.M
n:
	ft = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ft < 1 {
		goto bq
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Fn12725(m, fu)
	a = m.M
bq:
	I = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if I == 0 {
		goto o
	}
	fv = 0
	fw = *(*int32)(unsafe.Add(a, _consts[26]))
	if fv < fw {
		goto br
	}
	Fn8601(m, I)
	a = m.M
bs:
	r = ao
	goto u
bt:
	ao = cD
	goto bl
bk:
	n = *(*int32)(unsafe.Add(a, uint32(a1)))
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ch {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ch + 1
bu:
	Fn8896(m, b+56, b+8, ai)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if e3 == 0 {
		goto bv
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gJ
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ci {
		goto a
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cj
	if cj != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
bv:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if e4 != 1 {
		goto bw
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = e6
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = e5
	e7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	cm = e7 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cm
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if e8 != 1 {
		cn = cm
		goto bx
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if e9 == 3 {
		goto aj
	}
	fa = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch fa {
	default:
	case 2:
		goto by
	case 3:
		goto aj
	}
	fb = 0
	fc = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(fc)
	aj = Fn12722(m, 112)
	a = m.M
	if aj == fb {
		goto bz
	}
	fd = 32
	*(*uint8)(unsafe.Add(a, uint32(aj)+8)) = uint8(fd)
	*(*int64)(unsafe.Add(a, uint32(aj))) = 4294967297
	fe = 0
	ff = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(ff)
	*(*int32)(unsafe.Add(a, _consts[28])) = aj
aj:
	fg = *(*int32)(unsafe.Add(a, _consts[28]))
	cn = fg + 8
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn9106(m, b+100, l4, b+56)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	co = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < co {
		goto ak
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cp
	if cp != 0 {
		goto ak
	}
	Fn2144(m, a3)
	a = m.M
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if fh == -1 {
		goto bA
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fi
	gK = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gK
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = cq
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ck
	al = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = cl
	if al == cq {
		goto N
	}
	cr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cr {
		goto N
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cs
	if cs != 0 {
		goto N
	}
	Fn2144(m, al)
	a = m.M
N:
	if ak == 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ct {
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cu
	if cu != 0 {
		goto a
	}
	Fn2144(m, ak)
	a = m.M
	goto a
e:
	cC = 4
	cD = ai + 1
	cE = cg + -4
	if cE != 0 {
		ai = cD
		a1 = a1 + cC
		a2 = a2 + cC
		cg = cE
		goto bj
	}
	goto bt
al:
	Fn2144(m, cB)
	a = m.M
	goto e
bA:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = ck
	an = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = cl
	if an == 0 {
		goto O
	}
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cx {
		goto O
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cy
	if cy != 0 {
		goto O
	}
	Fn2144(m, an)
	a = m.M
O:
	if am == 0 {
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cz {
		goto e
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cA
	if cA != 0 {
		goto e
	}
	cB = am
	goto al
bw:
	cv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cv {
		goto e
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cw
	if cw == 0 {
		cB = n
		goto al
	}
	goto e
by:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	fx = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	if a5 != fx {
		goto am
	}
	aq = l3 + 144
	fy = m.G0
	t = fy - 16
	m.G0 = t
	a6 = 4
	cR = *(*int32)(unsafe.Add(a, uint32(aq)))
	fz = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cS = cR << 1
	if uint32(a6) < uint32(cS) {
		goto bB
	}
	a7 = a6
bC:
	Fn8635(m, t+a6, cR, fz, a7, 4, 36)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if fA != 1 {
		goto bD
	}
	fB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn8633(m, fB, fC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	cG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cH == 0 {
		goto bE
	}
	a4 = cG
	cI = cH
bF:
	ap = *(*int32)(unsafe.Add(a, uint32(a4)))
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[26]))
	if fo < fp {
		goto bG
	}
	Fn8601(m, ap)
	a = m.M
P:
	cL = cI + -1
	if cL != 0 {
		a4 = a4 + 4
		cI = cL
		goto bF
	}
bE:
	fq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fq == 0 {
		goto M
	}
	cM = cG
	goto bo
bG:
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cJ {
		goto P
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cK
	if cK != 0 {
		goto P
	}
	Fn2144(m, ap)
	a = m.M
	goto P
bp:
	cN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cN {
		goto n
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cO
	if cO != 0 {
		goto n
	}
	Fn2144(m, H)
	a = m.M
	goto n
o:
	goto bs
br:
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto o
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto o
	}
	Fn2144(m, I)
	a = m.M
	goto o
am:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = a5 + 1
	fE = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	J = fE + a5*36
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(J))) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = gT
	fF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(J)+32)) = fF
	r = ao
	goto u
bB:
	a7 = cS
	goto bC
bD:
	fD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a7
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = fD
	m.G0 = t + 16
	goto am
an:
	Fn8896(m, b+56, b+8, C)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f2 != 0 {
		aF = u
		goto ag
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if f3&1 != 0 {
		goto bH
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c8 {
		goto g
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c9
	if c9 == 0 {
		dk = u
		goto ao
	}
g:
	if f-r == 1 {
		goto v
	}
	bd = r<<2 + d + 20
	be = C + 1
	dl = r ^ -1 + f
bI:
	x = *(*int32)(unsafe.Add(a, uint32(bd)))
	dm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dm {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dm + 1
bJ:
	Fn8896(m, b+56, b+8, be)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gg == 1 {
		aF = x
		goto ag
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gh != 1 {
		goto bK
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dn = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = gj
	do = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	dp = 19576368
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if gk != 1 {
		dq = dp
		goto bL
	}
	gl = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if gl == 3 {
		goto ap
	}
	gm = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch gm {
	default:
	case 2:
		goto bM
	case 3:
		goto ap
	}
	gn = 0
	gp = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(gp)
	aw = Fn12722(m, 112)
	a = m.M
	if aw == gn {
		goto bN
	}
	gq = 32
	*(*uint8)(unsafe.Add(a, uint32(aw)+8)) = uint8(gq)
	*(*int64)(unsafe.Add(a, uint32(aw))) = 4294967297
	gr = 0
	gs = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(gs)
	*(*int32)(unsafe.Add(a, _consts[28])) = aw
ap:
	gt = *(*int32)(unsafe.Add(a, _consts[28]))
	dq = gt + 8
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn9106(m, b+100, l4, b+56)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dr = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ds
	if ds != 0 {
		goto aq
	}
	Fn2144(m, bf)
	a = m.M
aq:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if gu == -1 {
		goto bO
	}
	dB = dn
	dC = do
	goto ai
aD:
	i = b + 56
	cW = *(*int32)(unsafe.Add(a, uint32(i)))
	if cW == 2 {
		goto Q
	}
	if cW != 0 {
		goto bP
	}
	fR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fR == 0 {
		goto Q
	}
	fS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c3 = fS
bQ:
	Fn12725(m, c3)
	a = m.M
Q:
	L = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if L == 0 {
		goto p
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[26]))
	if fW < fX {
		goto bR
	}
	Fn8601(m, L)
	a = m.M
p:
	fY = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if fY < 1 {
		goto bS
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Fn12725(m, fZ)
	a = m.M
bS:
	N = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if N == 0 {
		goto q
	}
	f0 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[26]))
	if f0 < f1 {
		goto bT
	}
	Fn8601(m, N)
	a = m.M
bU:
	goto an
X:
	*(*int32)(unsafe.Add(a, uint32(l3)+152)) = a8 + 1
	fP = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	K = fP + a8*36
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(K))) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = g2
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = fQ
	goto an
aE:
	ba = cV
	goto aF
aG:
	fO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ba
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = fO
	m.G0 = w + 16
	goto X
bP:
	cX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cY == 0 {
		goto bV
	}
	bb = cX
	cZ = cY
bW:
	as = *(*int32)(unsafe.Add(a, uint32(bb)))
	fT = 0
	fU = *(*int32)(unsafe.Add(a, _consts[26]))
	if fT < fU {
		goto bX
	}
	Fn8601(m, as)
	a = m.M
R:
	c2 = cZ + -1
	if c2 != 0 {
		bb = bb + 4
		cZ = c2
		goto bW
	}
bV:
	fV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if fV == 0 {
		goto Q
	}
	c3 = cX
	goto bQ
bX:
	c0 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c0 {
		goto R
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c1
	if c1 != 0 {
		goto R
	}
	Fn2144(m, as)
	a = m.M
	goto R
bR:
	c4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c4 {
		goto p
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c5
	if c5 != 0 {
		goto p
	}
	Fn2144(m, L)
	a = m.M
	goto p
q:
	goto bU
bT:
	c6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c6 {
		goto q
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c7
	if c7 != 0 {
		goto q
	}
	Fn2144(m, N)
	a = m.M
	goto q
ao:
	Fn2144(m, dk)
	a = m.M
	goto g
bH:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	da = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = f5
	db = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	dc = 19576368
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if f6 != 1 {
		dd = dc
		goto bY
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if f7 == 3 {
		goto ar
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	switch f8 {
	default:
	case 2:
		goto bZ
	case 3:
		goto ar
	}
	f9 = 0
	ga = 2
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(ga)
	at = Fn12722(m, 112)
	a = m.M
	if at == f9 {
		goto b0
	}
	gb = 32
	*(*uint8)(unsafe.Add(a, uint32(at)+8)) = uint8(gb)
	*(*int64)(unsafe.Add(a, uint32(at))) = 4294967297
	gc = 0
	gd = 3
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(gd)
	*(*int32)(unsafe.Add(a, _consts[28])) = at
ar:
	ge = *(*int32)(unsafe.Add(a, _consts[28]))
	dd = ge + 8
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 40
	Fn9106(m, b+100, l4, b+56)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	de = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < de {
		goto as
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = df
	if df != 0 {
		goto as
	}
	Fn2144(m, bc)
	a = m.M
as:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if gf != -1 {
		dB = da
		dC = db
		goto ai
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = da
	av = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = db
	if av == 0 {
		goto S
	}
	dg = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dg {
		goto S
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dh
	if dh != 0 {
		goto S
	}
	Fn2144(m, av)
	a = m.M
S:
	if au == 0 {
		goto g
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto g
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		goto g
	}
	dk = au
	goto ao
bZ:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dA = dl + -1
	if dA != 0 {
		bd = bd + 4
		be = be + 1
		dl = dA
		goto bI
	}
	goto v
at:
	Fn2144(m, dz)
	a = m.M
	goto f
bO:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = dn
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = do
	if ay == 0 {
		goto T
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dv {
		goto T
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dw
	if dw != 0 {
		goto T
	}
	Fn2144(m, ay)
	a = m.M
T:
	if ax == 0 {
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dx {
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dy
	if dy != 0 {
		goto f
	}
	dz = ax
	goto at
bK:
	dt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dt {
		goto f
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = du
	if du == 0 {
		dz = x
		goto at
	}
	goto f
bM:
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cK, cL, b, S, cM, cN, cO, cP, z, T, aN, cQ, aO, aP, aQ, aR int32
	var aS, aT, cR, U, V, aU, aV, aW, cS, cT, cU, cV, W, d, aX, h int32
	var cW, cX, aY, aZ, A, X, a0, a1, a2, cY, Y, B, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, c7 int32
	var c8, Z, aa, ab, be, bf, ac, bg, c, bh, ad, c9, da, ae, db, af int32
	var ag, ah, bi, bj, dc, C, dd, bk, bl, bm, bn, de, bo, bp, n, df int32
	var dg, bq, r, br, D, bs, ai, aj, ak, bt, bu, dh, E, di, bv, bw int32
	var bx, by, x, bz, al, dj, dk, am, dl, an, ao, ap, bA, bB, dm, F int32
	var dn, bC, bD, bE, bF, do, bG, aq, ar, as, at, dp, dq, au, dr, av int32
	var aw, ax, bH, bI, ds, G, dt, bJ, bK, bL, bM, du, bN, ay, dv, dw int32
	var az, dx, aA, aB, aC, bO, bP, dy, H, dz, bQ, bR, bS, bT, dA, bU int32
	var dB, o, bV, dC, aD, I, dD, dE, dF, dG, dH, J, bW, dI, p, dJ int32
	var dK, dL, dM, bX, dN, dO, dP, dQ, dR, dS, dT, dU, dV, K, dW, dX int32
	var s, aE, bY, dY, dZ, d0, bZ, b0, b1, b2, b3, L, d1, d2, b4, b5 int32
	var b6, b7, d3, b8, d4, d5, q, b9, d6, aF, d7, d8, aG, ca, d9, ea int32
	var eb, y, N, O, cb, cc, cd, ce, ec, aH, cf, ed, cg, ch, ee, ef int32
	var ci, cj, ck, cl, cm, aI, eg, eh, ei, ej, ek, aJ, el, j, em, en int32
	var k, eo, ep, l, eq, er, i, t, u, v, e, g, f, es, et, cn int32
	var P, co, cp, eu, w, ev, ew, cq, ex, ey int32
	var Q, ez, eA, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int64
	var cE, cF, cG, cH, cI, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int64
	var eM, eN, R, aK, aL, aM, cJ int64
	_, _ = cQ, ex
	cK = 0
	cL = m.G0
	b = cL - 832
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, _consts[26]))
	if S <= -1 {
		goto E
	}
	cM = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = S + 1
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if cN == cM {
		goto F
	}
	cO = 0
	cP = m.G0
	z = cP - 16
	m.G0 = z
	T = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if T == 1 {
		goto G
	}
	aN = T
H:
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(aN)
	if T != 1 {
		goto e
	}
	cQ = 0
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	aP = 1
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(z)+15)) = uint8(aO)
	if aO == aP {
		goto I
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[37]))
	if aR == aQ {
		goto J
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[38]))
	cR = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, _consts[39])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[37])) = aS
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(aS)
	U = aQ
K:
	V = *(*int32)(unsafe.Add(a, uint32(aT+U)))
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aV
	if aV != 0 {
		goto m
	}
	Fn2144(m, V)
	a = m.M
m:
	aW = U + 4
	if aR<<2 != aW {
		U = aW
		goto K
	}
	if cR == 0 {
		goto e
	}
	Fn12725(m, aT)
	a = m.M
e:
	m.G0 = z + 16
F:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn8626(m, b+560, 19596680, l1, l2, l3, b+8, 9)
	a = m.M
	ez = *(*int64)(unsafe.Add(a, uint32(b)+560))
	if ez != 1 {
		goto L
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+592))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+588))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+584))
	e = cT
	g = cV
	f = cU
a:
	if g != 1 {
		goto M
	}
	if f != 0 {
		goto N
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = et + 88
	P = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = e
	if P == es {
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < co {
		goto d
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cp
	if cp != 0 {
		goto d
	}
	Fn2144(m, P)
	a = m.M
d:
	cq = 0
O:
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = ey + -1
	m.G0 = b + 832
	return cq
b:
	Fn2144(m, d)
	a = m.M
	e = t
	g = u
	f = v
	goto a
P:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	er = m.G0
	i = er - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 831
	cJ = 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cJ)%64) | base.I64_extend_i32_u(i+8)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cJ)%64) | base.I64_extend_i32_u(i)
	Fn8594(m, 16780435, i+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ep = m.G0
	l = ep - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 19759420
	eq = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(eq)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn11145(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	en = m.G0
	k = en - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19759420
	eo = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(eo)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	el = m.G0
	j = el - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 19759420
	em = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(em)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 12
	Fn11145(m, j+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ek = m.G0
	aJ = ek - 16
	m.G0 = aJ
	if S != -1 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, aJ+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aN = cO
	goto H
J:
	cS = 0
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(cS)
	goto e
I:
	Fn10203(m, z+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == W {
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aX + 1
W:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto S
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+87)))
	if cX&16 != 0 {
		goto X
	}
	aY = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < aY {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = aY + 1
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ + 1
Z:
	A = Fn12723(m, 8)
	a = m.M
	if A == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	X = 0
	a6 = A
	a7 = 19765972
	a8 = X
	a9 = 1
	cr = 0
	ba = X
	bb = X
	bc = cK
aa:
	*(*uint8)(unsafe.Add(a, uint32(b)+588)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bc
	bd = b + 429
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	*(*uint16)(unsafe.Add(a, uint32(b)+589)) = uint16(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+591)) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bb | a8&255
	Fn8641(m, b+160, 19592556, 10, b+560)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+184))
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		e = ab
		g = Z
		f = aa
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf == 0 {
		t = ab
		u = Z
		v = aa
		goto b
	}
	e = ab
	g = Z
	f = aa
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	ac = *(*int32)(unsafe.Add(a, uint32(b)+560))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ac
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	cs = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cs
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == bg {
		goto R
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
ac:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ad == 0 {
		goto ad
	}
	if ad != 20198636 {
		goto ae
	}
	ae = 2
af:
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(db)
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(ae)
	bo = ae
ag:
	bp = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n == bp {
		x = bp
		goto f
	}
	if n == 20198636 {
		x = 0
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df)+87)))
	if dg&16 != 0 {
		goto ah
	}
	bq = *(*int32)(unsafe.Add(a, _consts[12]))
	if 1073741823 < bq {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = bq + 1
ai:
	r = b + 560
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = br + 1
aj:
	D = Fn12722(m, 8)
	a = m.M
	if D != 0 {
		goto ak
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a0 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 0
	a1 = Fn3114(m, h, b+560)
	a = m.M
	if a1 != 0 {
		goto ab
	}
	a2 = b + 400
	cY = m.G0
	Y = cY - 16
	m.G0 = Y
	B = Fn4125(m)
	a = m.M
	if B == 0 {
		goto am
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c0 = *(*int32)(unsafe.Add(a, _consts[40]))
	if c0 == 2 {
		goto an
	}
	Fn8564(m, Y+15)
	a = m.M
an:
	c1 = *(*int32)(unsafe.Add(a, _consts[41]))
	if cZ == c1 {
		goto ao
	}
	Fn8565(m, a2, B)
	a = m.M
ap:
	m.G0 = Y + 16
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	eA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto n
	}
	Fn2144(m, h)
	a = m.M
n:
	a6 = c4
	a7 = c3
	a8 = a3
	a9 = c5
	cr = eA
	ba = c2
	bb = a3 & -256
	bc = c6
	goto aa
ao:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn8566(m, a2)
	a = m.M
	goto ap
ad:
	de = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(de)
	bo = 2
	goto ag
aq:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+774)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cw
	Fn8641(m, b+200, 19595868, 6, b+560)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto o
	}
	Fn2144(m, c)
	a = m.M
o:
	dc = 0
	C = *(*int32)(unsafe.Add(a, uint32(b+112)))
	dd = *(*int32)(unsafe.Add(a, _consts[26]))
	if dc < dd {
		goto ar
	}
	Fn8601(m, C)
	a = m.M
as:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		e = af
		g = ah
		f = ag
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		e = af
		g = ah
		f = ag
		goto a
	}
	t = af
	u = ah
	v = ag
	goto b
ae:
	Fn8690(m, b+560, ad)
	a = m.M
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if c9 != 0 {
		goto aq
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	ae = da
	goto af
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto p
	}
	Fn2144(m, C)
	a = m.M
p:
	goto as
f:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = x
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if al == bz {
		goto at
	}
	if al != 20198636 {
		goto au
	}
	am = 2
av:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(dl)
	*(*uint8)(unsafe.Add(a, uint32(b)+273)) = uint8(am)
	bG = am
aw:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ar == aq {
		as = aq
		goto q
	}
	if ar == 20198636 {
		as = aq
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = b + 52
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if at == 0 {
		goto ax
	}
	if at != 20198636 {
		goto ay
	}
	au = 2
az:
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(au)
	bN = au
aA:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ay == 0 {
		goto aB
	}
	if ay != 20198636 {
		goto aC
	}
	az = 2
aD:
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(dx)
	*(*uint8)(unsafe.Add(a, uint32(b)+353)) = uint8(az)
	bU = az
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = d
	if x != 0 {
		goto aF
	}
	b8 = 255
aG:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+696)) = uint8(d5)
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= b9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b9 + 1
aH:
	d6 = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+742)) = uint8(d6)
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = aF
	*(*uint16)(unsafe.Add(a, uint32(b)+740)) = uint16(aF)
	*(*int64)(unsafe.Add(a, uint32(b)+732)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+722)) = uint8(bU)
	*(*uint8)(unsafe.Add(a, uint32(b)+721)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(b)+720)) = uint8(d4)
	*(*uint8)(unsafe.Add(a, uint32(b)+719)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(b)+718)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(b)+717)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(b)+716)) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = as
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = b + 560
	Fn10254(m, b+744, d7+8, b+436, b+96, b+440, b+704)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if d8 == -1 {
		goto aI
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ca = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ca {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ca + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = -1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	Fn10243(m, b+64, aG, 0, b+744, b+520, d9, ea)
	a = m.M
	y = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	N = *(*int32)(unsafe.Add(a, uint32(b)+732))
	O = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if O == 0 {
		goto g
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cb {
		goto g
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cc
	if cc != 0 {
		goto g
	}
	Fn2144(m, O)
	a = m.M
g:
	if N == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cd {
		goto h
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ce
	if ce != 0 {
		goto h
	}
	Fn2144(m, N)
	a = m.M
h:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if ec == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if aH == 0 {
		goto r
	}
	cf = aH << 3
	if cf+aH != -17 {
		ed = *(*int32)(unsafe.Add(a, uint32(b)+568))
		Fn12726(m, ed-cf+-8)
		a = m.M
	}
r:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto s
	}
	Fn2144(m, c)
	a = m.M
s:
	ee = 0
	ef = *(*int32)(unsafe.Add(a, _consts[26]))
	if ee < ef {
		goto aL
	}
	Fn8601(m, q)
	a = m.M
i:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		aI = y
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cl
	if cl != 0 {
		aI = y
		goto t
	}
	cm = y
aM:
	Fn2144(m, d)
	a = m.M
	aI = cm
t:
	if aI != 0 {
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cq = eg
	goto O
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	x = b + 48
	goto f
aN:
	Fn8641(m, b+240, 19595874, 5, b+560)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+260))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto u
	}
	Fn2144(m, c)
	a = m.M
u:
	dh = 0
	E = *(*int32)(unsafe.Add(a, uint32(b+112)))
	di = *(*int32)(unsafe.Add(a, _consts[26]))
	if dh < di {
		goto aO
	}
	Fn8601(m, E)
	a = m.M
aP:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		e = ai
		g = ak
		f = aj
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by == 0 {
		t = ai
		u = ak
		v = aj
		goto b
	}
	e = ai
	g = ak
	f = aj
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+28)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bs)
	goto aN
aO:
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		goto v
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto v
	}
	Fn2144(m, E)
	a = m.M
v:
	goto aP
at:
	do = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+272)) = uint16(do)
	bG = 2
	goto aw
aQ:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+774)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cA
	Fn8641(m, b+280, 19596039, 15, b+560)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+304))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto w
	}
	Fn2144(m, c)
	a = m.M
w:
	dm = 0
	F = *(*int32)(unsafe.Add(a, uint32(b+112)))
	dn = *(*int32)(unsafe.Add(a, _consts[26]))
	if dm < dn {
		goto aR
	}
	Fn8601(m, F)
	a = m.M
aS:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		e = an
		g = ap
		f = ao
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF == 0 {
		t = an
		u = ap
		v = ao
		goto b
	}
	e = an
	g = ap
	f = ao
	goto a
au:
	Fn8690(m, b+560, al)
	a = m.M
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if dj != 0 {
		goto aQ
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	am = dk
	goto av
aR:
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto x
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto x
	}
	Fn2144(m, F)
	a = m.M
x:
	goto aS
ax:
	du = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(du)
	bN = 2
	goto aA
aT:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+774)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cE
	Fn8641(m, b+320, 19592976, 8, b+560)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+344))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+340))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+336))
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto y
	}
	Fn2144(m, c)
	a = m.M
y:
	ds = 0
	G = *(*int32)(unsafe.Add(a, uint32(b+112)))
	dt = *(*int32)(unsafe.Add(a, _consts[26]))
	if ds < dt {
		goto aU
	}
	Fn8601(m, G)
	a = m.M
aV:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		e = av
		g = ax
		f = aw
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM == 0 {
		t = av
		u = ax
		v = aw
		goto b
	}
	e = av
	g = ax
	f = aw
	goto a
ay:
	Fn8690(m, b+560, at)
	a = m.M
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if dp != 0 {
		goto aT
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	au = dq
	goto az
aU:
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bJ {
		goto z
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bK
	if bK != 0 {
		goto z
	}
	Fn2144(m, G)
	a = m.M
z:
	goto aV
aB:
	dA = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+352)) = uint16(dA)
	bU = 2
	goto aE
aW:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+774)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cI
	Fn8641(m, b+360, 19595892, 7, b+560)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+384))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+380))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+376))
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto A
	}
	Fn2144(m, c)
	a = m.M
A:
	dy = 0
	H = *(*int32)(unsafe.Add(a, uint32(b+96)))
	dz = *(*int32)(unsafe.Add(a, _consts[26]))
	if dy < dz {
		goto aX
	}
	Fn8601(m, H)
	a = m.M
aY:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		e = aA
		g = aC
		f = aB
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT == 0 {
		t = aA
		u = aC
		v = aB
		goto b
	}
	e = aA
	g = aC
	f = aB
	goto a
aC:
	Fn8690(m, b+560, ay)
	a = m.M
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if dv != 0 {
		goto aW
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	az = dw
	goto aD
aX:
	bQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bQ {
		goto B
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bR
	if bR != 0 {
		goto B
	}
	Fn2144(m, H)
	a = m.M
B:
	goto aY
j:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = eh
	g = ej
	f = ei
	goto a
aF:
	dB = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = 0
	o = Fn3114(m, dB, b+812)
	a = m.M
	if o != 0 {
		goto aZ
	}
	bV = b + 568
	dC = m.G0
	aD = dC - 16
	m.G0 = aD
	I = Fn4125(m)
	a = m.M
	if I == 0 {
		goto a0
	}
	dD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dE = *(*int32)(unsafe.Add(a, _consts[40]))
	if dE == 2 {
		goto a1
	}
	Fn8564(m, aD+15)
	a = m.M
a1:
	dF = *(*int32)(unsafe.Add(a, _consts[41]))
	if dD == dF {
		goto a2
	}
	Fn8565(m, bV, I)
	a = m.M
a3:
	m.G0 = aD + 16
	eB = *(*int64)(unsafe.Add(a, uint32(b)+572))
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+580))
	*(*int64)(unsafe.Add(a, uint32(b)+724)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+588))
	*(*int64)(unsafe.Add(a, uint32(b)+732)) = eD
	dG = *(*int32)(unsafe.Add(a, uint32(b)+596))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(b)+568))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = dH
a4:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+714))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+706))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+722))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+730))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eN
	R = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+550)) = R
	aK = *(*int64)(unsafe.Add(a, uint32(b)+526))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+534))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+542))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+474)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+466)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+458)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+450)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto C
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto C
	}
	Fn2144(m, c)
	a = m.M
C:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[26]))
	if d1 < d2 {
		goto a5
	}
	Fn8601(m, L)
	a = m.M
k:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto j
	}
	cm = 1
	goto aM
a6:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+705)))
	b8 = d3
	goto aG
aZ:
	J = b + 704
	bW = *(*int32)(unsafe.Add(a, uint32(b)+812))
	dI = m.G0
	p = dI - 16
	m.G0 = p
	switch bW + -5 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(p)
	Fn9351(m, b+712, 16963339, p+8)
	a = m.M
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(dR)
l:
	m.G0 = p + 16
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+704)))
	if dT != 1 {
		goto a6
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+820)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = b + 800
	dU = Fn8814(m, b+560, b+812)
	a = m.M
	if dU != 0 {
		goto Q
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+808))
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = dV
	eI = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eI
	K = Fn12723(m, 12)
	a = m.M
	if K == 0 {
		goto P
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+792))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = dW
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(K))) = eJ
	dX = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if dX == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+584))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if aE == 0 {
		goto a9
	}
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if bY == 0 {
		goto ba
	}
	m.T0[bY].(func(*base.Module, int32))(m, aE)
	a = m.M
ba:
	dY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dY != 0 {
		Fn12726(m, aE)
		a = m.M
	}
c:
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+740)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = 19578104
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+712)) = uint8(b1)
	goto a4
a2:
	Fn8570(m, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn8566(m, bV)
	a = m.M
	goto a3
bb:
	dS = 512
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(dS)
	goto l
a8:
	dM = *(*int32)(unsafe.Add(a, uint32(o)))
	bX = o + 4
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	if dM^1651666790|(dN^25705) != 0 {
		goto bc
	}
	dO = 256
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(dO)
	goto l
a7:
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(o+4))))
	if dJ^1869376609|(dK^119) != 0 {
		goto D
	}
	dL = 0
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(dL)
	goto l
bc:
	dP = *(*int32)(unsafe.Add(a, uint32(o)))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	if dP^1869506409|(dQ^25970) == 0 {
		goto bb
	}
	goto D
a9:
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[26]))
	if !(dZ < d0) {
		Fn8601(m, s)
		a = m.M
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto c
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto c
	}
	Fn2144(m, s)
	a = m.M
	goto c
a5:
	b4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b5
	if b5 != 0 {
		goto k
	}
	Fn2144(m, L)
	a = m.M
	goto k
aI:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+748))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eb
	y = 0
	goto aK
aL:
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ci {
		goto i
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cj
	if cj != 0 {
		goto i
	}
	Fn2144(m, q)
	a = m.M
	goto i
V:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ev = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ew = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn8567(m, f, ev, ew)
	a = m.M
	goto d
M:
	eu = m.G0
	w = eu - 16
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
func Fn10407(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e4, b, d, Y, c, E, F, b4, G, b5, b6, ar, as, b7, e5, b8 int32
	var b9, ca, cb, at, Q, e6, e7, cc, e8, cd, e9, fa, fb, fc, fd, fe int32
	var ff, ce, fg, fh, q, fi, fj, r, fk, fl, au, cf, cg, av, fm, fn int32
	var fo, aY, fp, i, ch, ci, cj, aZ, a0, aw, l, fq, fr, ck, ax, fs int32
	var cl, a1, Z, ft, a2, fu, cm, cn, fv, ay, fw, fx, fy, j, co, cp int32
	var cq, fz, fA, fB, fC, fD, fE, fF, cr, aa, fG, az, fH, H, a3, cs int32
	var a4, ct, fI, cu, a5, a6, fJ, fK, fL, fM, fN, a7, cv, fO, a8, a9 int32
	var cw, cx, cy, ba, fP, I, bb, cz, fQ, cA, bc, fR, fS, fT, fU, fV int32
	var cB, aA, cC, aB, cD, cE, cF, cG, fW, fX, bd, be, bf, cH, cI, cJ int32
	var cK, aC, aD, aE, aF, cL, cM, cN, s, fY, fZ, cO, o, f0, cP, f1 int32
	var e, cQ, aG, f2, f3, f4, f5, aH, f6, f7, R, cR, bg, f8, bh, f9 int32
	var t, g, cS, aI, cT, ga, cU, gb, aJ, cV, u, bi, cW, v, gc, cX int32
	var gd, cY, p, ge, cZ, gf, f, c0, aK, gg, gh, gi, gj, aL, gk, c1 int32
	var S, c2, bj, gl, bk, gm, w, h, c3, aM, c4, gn, gp, gq, aN, c5 int32
	var gr, J, bl, c6, bm, c7, gs, c8, bn, bo, gt, gu, gv, gw, gx, bp int32
	var c9, ab, gy, gz, ac, x, K, gA, aO, aP, T, da, aQ, n, db, dc int32
	var L, dd, de, gB, df, gC, gD, gE, dg, gF, gG, gH, ad, ae, U, dh int32
	var di, dj, af, bq, br, bs, dk, bt, dl, dm, dn, do, dp, bu, dq, bv int32
	var dr, ds, dt, gI, ag, ah, V, du, dv, dw, ai, bw, bx, by, dx, bz int32
	var dy, dz, dA, dB, dC, bA, dD, bB, dE, dF, dG, gJ, aR, gK, dH, bC int32
	var aj, gL, bD, gM, dI, dJ, gN, aS, gO, gP, gQ, k, dK, dL, dM, gR int32
	var gS, gT, gU, gV, gW, gX, dN, ak, gY, aT, gZ, N, bE, dO, bF, dP int32
	var g0, dQ, bG, bH, g1, g2, g3, g4, g5, bI, dR, g6, bJ, bK, dS, dT int32
	var dU, bL, g7, O, bM, dV, g8, dW, bN, g9, ha, hb, hc, hd, dX, aU int32
	var dY, aV, dZ, d0, d1, d2, he, hf, hg, hh, hi, d3, d4, al, am, W int32
	var d5, d6, d7, an, bO, bP, bQ, d8, bR, d9, ea, eb, ec, ed, bS, ee int32
	var bT, ef, eg, eh, hj, ei, ej, ek, el, em, en, eo, ep, ao, ap, X int32
	var eq, er, es, aq, bU, bV, bW, et, bX, eu, ev, ew, ex, ey, bY, ez int32
	var bZ, eA, eB, eC, hk, hl, hm, hn, eD, ho, hp, hq, y, z, A, B int32
	var eE, eF, b0, eG, aW, hr, hs, eH, eI, eJ, ht, b1, eK, eL, hu, P int32
	var C, D, b2, eM, eN, hv, b3, eO, aX, hw, hx, eP, eQ, eR int32
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, eS, hK, hL, hM int64
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, eT, eU, eV, eW, eX, hX int64
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id int64
	var ie, eY, eZ, e0, e1, e2, ig, ih, ii, ij, ik, il, im, in, io, ip int64
	var iq, ir, is, it, iu, iv, e3, iw, ix, iy, iz, iA, iB, iC, iD int64
	_ = fm
	e4 = m.G0
	b = e4 - 368
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l2
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 24
	if F != 0 {
		goto V
	}
	b6 = b4
W:
	if b5 != 0 {
		goto X
	}
	ar = b4
Y:
	if 1073741823 < uint32(ar) {
		goto l
	}
	as = ar << 2
	if 2147483645 <= uint32(as) {
		goto l
	}
	if as != 0 {
		goto Z
	}
	b8 = b5
	b9 = 0
	ca = 4
aa:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b9
	if b8 == cb {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(at) < uint32(Q) {
		goto ac
	}
	if at == Q {
		goto ad
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e7 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	Fn10766(m, b+208, e6, e7, E, Y, b+108, d, cc, Q, b+88, F, G, e8)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cd == -1 {
		goto ae
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hA
	eD = cd
af:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+220))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+216))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+212))
	y = hq
	z = hp
	A = eD
	B = ho
a:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if eF == 0 {
		goto ag
	}
	b0 = eE
	eG = eF
ah:
	aW = *(*int32)(unsafe.Add(a, uint32(b0)))
	hr = 0
	hs = *(*int32)(unsafe.Add(a, _consts[26]))
	if hr < hs {
		goto ai
	}
	Fn8601(m, aW)
	a = m.M
f:
	eJ = eG + -1
	if eJ != 0 {
		b0 = b0 + 4
		eG = eJ
		goto ah
	}
ag:
	ht = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ht != 0 {
		Fn12726(m, eE)
		a = m.M
	}
	if A == -1 {
		P = y
		C = z
		D = B
		goto b
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iy
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eK {
		goto m
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = eL
	if eL != 0 {
		goto m
	}
	Fn2144(m, b1)
	a = m.M
m:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hu == -1 {
		goto d
	}
	Fn9637(m, b+24)
	a = m.M
d:
	m.G0 = b + 368
	return
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eM = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eM {
		goto n
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = eN
	if eN != 0 {
		goto n
	}
	Fn2144(m, b2)
	a = m.M
n:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hv == -1 {
		goto aj
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iD
	if D == 0 {
		goto ak
	}
	b3 = C
	eO = D
al:
	aX = *(*int32)(unsafe.Add(a, uint32(b3)))
	hw = 0
	hx = *(*int32)(unsafe.Add(a, _consts[26]))
	if hw < hx {
		goto am
	}
	Fn8601(m, aX)
	a = m.M
g:
	eR = eO + -1
	if eR != 0 {
		b3 = b3 + 4
		eO = eR
		goto al
	}
ak:
	if P == 0 {
		goto d
	}
	Fn12726(m, C)
	a = m.M
	goto d
c:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	P = hn
	C = hm
	D = hl
	goto b
o:
	aZ = cc + Q<<2
	a0 = at + (Q ^ -1)
	if a0 != 0 {
		goto an
	}
	aw = b + 264
h:
	Fn10767(m, b, b+88)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l == 0 {
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l
	fr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Fn10267(m, b+296, fr+8, b+336, Y)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+296))
	switch ck + 1 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	case 3:
		goto aq
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hJ
	fC = *(*int32)(unsafe.Add(a, uint32(b)+308))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+304))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	aC = fE
	aD = fD
	aE = ck
	aF = fC
ar:
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cL {
		y = aC
		z = aD
		A = aE
		B = aF
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cM
	if cM != 0 {
		y = aC
		z = aD
		A = aE
		B = aF
		goto a
	}
	Fn2144(m, l)
	a = m.M
	y = aC
	z = aD
	A = aE
	B = aF
	goto a
p:
	Fn10767(m, b+16, b+88)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if au == 0 {
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cg
	if cg != 0 {
		goto q
	}
	Fn2144(m, au)
	a = m.M
q:
	av = Fn12723(m, 5)
	a = m.M
	if av == 0 {
		goto as
	}
	fm = 0
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(av)+4)) = uint8(fn)
	fo = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(av))) = fo
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i = Fn12723(m, 72)
	a = m.M
	if i == 0 {
		goto at
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ch {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ch + 1
au:
	ci = -1
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = ci
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = fp
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(i))) = ci
	cj = 1
	y = cj
	z = i
	A = 0
	B = cj
	goto a
av:
	fl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fl != 0 {
		goto c
	}
	goto p
ad:
	fj = m.G0
	r = fj - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 183
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 19577884
	fk = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(fk)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 19577976
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn11145(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	fh = m.G0
	q = fh - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19778828
	fi = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(fi)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 19577868
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn11145(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn8571(m, 4, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	b6 = G
	goto W
X:
	ar = b6
	goto Y
Z:
	b7 = Fn12723(m, as)
	a = m.M
	if b7 == 0 {
		goto aw
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = e5
	b9 = ar
	ca = b7
	goto aa
ab:
	fb = *(*int32)(unsafe.Add(a, uint32(c+16)))
	fc = *(*int32)(unsafe.Add(a, uint32(c+20)))
	fd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	Fn10766(m, b+208, fb, fc, E, Y, b+108, d, fd, fe, b+88, F, G, ff)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ce == -1 {
		goto ax
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hD
	eD = ce
	goto af
ae:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if e9 == 0 {
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fa == 0 {
		goto o
	}
	goto c
ax:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if fg != 0 {
		goto av
	}
	goto p
at:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	cN = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if fY != -1 {
		ac = 4
		x = cN
		K = cN
		goto r
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cO = fZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	o = b + 296
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cP = 0
	f1 = m.G0
	e = f1 - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cP
	cQ = Fn597(m, f0, e+8)
	a = m.M
	if cQ < cP {
		goto ay
	}
	if cQ != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
s:
	m.G0 = e + 96
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	switch f7 {
	case 0:
		goto aA
	default:
	case 2:
		goto aB
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hV
	R = b + 208
	Fn10400(m, R|4, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = -2147483620
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cR
	bg = b + 136
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = m.G0
	t = f9 - 48
	m.G0 = t
	g = Fn12722(m, 72)
	a = m.M
	if g == cR {
		goto aC
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cS {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cS + 1
aD:
	aI = Fn12722(m, 48)
	a = m.M
	if aI == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	hW = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hW
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = base.I64_extend_i32_u(cO)
	eT = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = eX
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = eT
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = eU
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = eV
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = eW
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = eX
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = cT
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(bg))) = 4294967296
	m.G0 = t + 48
	ga = *(*int32)(unsafe.Add(a, uint32(s)))
	if ga == -1 {
		goto aF
	}
	Fn9637(m, s)
	a = m.M
aF:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(s))) = h1
aB:
	cU = 0
	ac = 4
	x = cU
	K = cU
r:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	gA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aO = b + 264
	aP = gA
	T = 0
i:
	Fn10767(m, b+8, b+88)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if da == 0 {
		goto aG
	}
	if x == 0 {
		goto aH
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(ac+T<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = n
	db = T + 1
	if uint32(db) < uint32(K) {
		goto aI
	}
	dc = K
aJ:
	L = db - dc
	dd = L + (x + -1)
	if uint32(dd) < uint32(K) {
		goto aK
	}
	de = K
aL:
	*(*int32)(unsafe.Add(a, uint32(ac+(dd-de)<<2))) = da
	gB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Fn10267(m, b+296, gB+8, b+336, Y)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+296))
	switch df + 1 {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
	case 3:
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	it = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iv
	gU = *(*int32)(unsafe.Add(a, uint32(b)+308))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ek = gW
	el = gV
	em = df
	en = gU
aP:
	eo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eo {
		goto t
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ep
	if ep != 0 {
		goto t
	}
	Fn2144(m, n)
	a = m.M
t:
	ao = b + 120
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	X = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if X == 0 {
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if uint32(er) < uint32(ap) {
		goto aQ
	}
	es = ap
aR:
	aq = er - es
	bU = ap - aq
	if uint32(bU) < uint32(X) {
		goto aS
	}
	bV = aq + X
aT:
	if bV == aq {
		goto aU
	}
	bW = eq + aq<<2
	et = bV - aq
aV:
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	eu = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eu {
		goto v
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ev
	if ev != 0 {
		goto v
	}
	Fn2144(m, bX)
	a = m.M
v:
	ew = et + -1
	if ew != 0 {
		bW = bW + 4
		et = ew
		goto aV
	}
aU:
	if uint32(X) <= uint32(bU) {
		goto u
	}
	ex = X - bU
	if uint32(X) < uint32(ex) {
		goto aW
	}
	ey = ex
aX:
	bY = eq
	ez = ey
aY:
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	eA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eA {
		goto w
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eB
	if eB != 0 {
		goto w
	}
	Fn2144(m, bZ)
	a = m.M
w:
	eC = ez + -1
	if eC != 0 {
		bY = bY + 4
		ez = eC
		goto aY
	}
u:
	if ap == 0 {
		goto aZ
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	Fn12725(m, hk)
	a = m.M
aZ:
	y = ek
	z = el
	A = em
	B = en
	goto a
j:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if fW == 0 {
		goto x
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fX == 0 {
		goto x
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cH {
		P = bf
		C = be
		D = bd
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cI
	if cI != 0 {
		P = bf
		C = be
		D = bd
		goto b
	}
	Fn2144(m, l)
	a = m.M
	P = bf
	C = be
	D = bd
	goto b
aq:
	Fn9637(m, b+296)
	a = m.M
	goto j
ap:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+300))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+304))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+308))
	fG = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aa) <= uint32(fG-az) {
		goto a0
	}
	fH = m.G0
	H = fH - 16
	m.G0 = H
	a3 = aa + az
	if uint32(aa) <= uint32(a3) {
		goto a1
	}
	cs = 0
	Fn8633(m, cs, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	ax = b + 208
	fs = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	Z = b + 108
	ft = *(*int32)(unsafe.Add(a, uint32(b)+300))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if a2 != fu {
		goto a2
	}
	Fn8791(m, Z)
	a = m.M
a2:
	cm = 1
	cn = a2 + cm
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = cn
	fv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(fv+a2<<2))) = ft
	if fs != cm {
		goto a3
	}
	if uint32(cl) < uint32(cn) {
		goto a4
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(ax))) = -1
a5:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cq == -1 {
		goto j
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hG
	fz = *(*int32)(unsafe.Add(a, uint32(b)+220))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	fB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aC = fB
	aD = fA
	aE = cq
	aF = fz
	goto ar
a4:
	ay = Fn12722(m, 5)
	a = m.M
	if ay == 0 {
		goto a6
	}
	fw = 0
	fx = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(ay)+4)) = uint8(fx)
	fy = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(ay))) = fy
	j = Fn12722(m, 72)
	a = m.M
	if j == fw {
		goto a7
	}
	co = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < co {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = co + 1
a8:
	cp = -1
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = cp
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = cl
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(ax))) = 4294967296
	goto a5
a7:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if fF != 0 {
		Fn12726(m, cr)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cG
	goto j
z:
	cv = 72
	fO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eS = base.I64_extend_i32_u(fq)
	a8 = cr
	a9 = fO + a7*cv
	cw = a7
	cx = aa * cv
ba:
	base.MemoryCopy(m, b+208, a8, int32(72))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cy == -1 {
		goto bb
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ba != cy {
		goto A
	}
	fP = m.G0
	I = fP - 16
	m.G0 = I
	bb = 4
	cz = *(*int32)(unsafe.Add(a, uint32(aw)))
	fQ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cA = cz << 1
	if uint32(bb) < uint32(cA) {
		goto bc
	}
	bc = bb
bd:
	Fn8635(m, I+bb, cz, fQ, bc, 8, 16)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if fR != 1 {
		goto be
	}
	fS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn8633(m, fS, fT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	if aa == 0 {
		cG = az
		goto y
	}
	a7 = az
	goto z
bf:
	fN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a7 = fN
	goto z
a1:
	a4 = 4
	ct = *(*int32)(unsafe.Add(a, uint32(d)))
	fI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = ct << 1
	if uint32(a3) < uint32(cu) {
		goto bg
	}
	a5 = a3
bh:
	if uint32(a5) < uint32(a4) {
		goto bi
	}
	a6 = a5
bj:
	Fn8635(m, H+a4, ct, fI, a6, 8, 72)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if fJ != 1 {
		goto bk
	}
	fK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn8633(m, fK, fL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	a5 = cu
	goto bh
bi:
	a6 = a4
	goto bj
bk:
	fM = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = fM
	m.G0 = H + 16
	goto bf
bl:
	cG = cE
	goto y
B:
	aB = 72
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cC
	cD = b + 136
	base.MemoryCopy(m, cD, b+208, aB)
	base.MemoryCopy(m, a9, cD, aB)
	cE = cw + 1
	cF = cx + -72
	if cF != 0 {
		a8 = a8 + aB
		a9 = a9 + aB
		cw = cE
		cx = cF
		goto ba
	}
	goto bl
bb:
	aA = Fn12723(m, 48)
	a = m.M
	if aA == 0 {
		goto a9
	}
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(aA))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 3
	cC = 1
	goto B
A:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+268))
	cB = fV + ba<<4
	*(*int64)(unsafe.Add(a, uint32(cB)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(cB))) = 2
	cC = ba + 1
	goto B
bc:
	bc = cA
	goto bd
be:
	fU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bc
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = fU
	m.G0 = I + 16
	goto A
x:
	cJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cJ {
		goto h
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cK
	if cK != 0 {
		goto h
	}
	Fn2144(m, l)
	a = m.M
	goto h
bm:
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	aH = e + 56
	hK = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(e)+28))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = hR
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = f6
	goto s
bn:
	Fn8566(m, e+56)
	a = m.M
	goto C
bo:
	Fn8565(m, e+56, aG)
	a = m.M
	goto C
az:
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f5
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto s
ay:
	aG = Fn4125(m)
	a = m.M
	if aG == 0 {
		goto bn
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	f3 = *(*int32)(unsafe.Add(a, _consts[40]))
	if f3 == 2 {
		goto bp
	}
	Fn8564(m, e+95)
	a = m.M
bp:
	f4 = *(*int32)(unsafe.Add(a, _consts[41]))
	if f2 != f4 {
		goto bo
	}
	Fn8570(m, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+300))
	aJ = Fn12723(m, 16)
	a = m.M
	if aJ == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gb
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 4
	if a0+-1 == 0 {
		ab = cV
		goto e
	}
	u = 2
	bi = 4
	cW = aJ
bq:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gc = *(*int32)(unsafe.Add(a, uint32(v)))
	if gc != -1 {
		goto br
	}
	cX = u + -1
	gd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cY = gd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cY
	p = b + 296
	ge = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cZ = 0
	gf = m.G0
	f = gf - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cZ
	c0 = Fn597(m, ge, f+8)
	a = m.M
	if c0 < cZ {
		goto bs
	}
	if c0 != 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
D:
	m.G0 = f + 96
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if c1 == 0 {
		goto bu
	}
	if c1 == 2 {
		goto bv
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = id
	S = b + 208
	Fn10400(m, S|4, b+336)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = -2147483620
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c2
	bj = b + 136
	gl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bk = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = m.G0
	w = gm - 48
	m.G0 = w
	h = Fn12722(m, 72)
	a = m.M
	if h == c2 {
		goto bw
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < c3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = c3 + 1
bx:
	aM = Fn12722(m, 48)
	a = m.M
	if aM == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	ie = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ie
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = base.I64_extend_i32_u(cY)
	eY = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(S)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = e2
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = eY
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = eZ
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = e0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = e1
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = e2
	c4 = 1
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = c4
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(bj))) = 4294967296
	m.G0 = w + 48
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	if gn == -1 {
		goto bz
	}
	Fn9637(m, v)
	a = m.M
bz:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(v))) = ik
	ab = cX
e:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+288))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ac = gy
	x = ab
	K = gz
	goto r
aE:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	ab = u + -1
	goto e
bA:
	ab = u + 0
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	aL = f + 56
	h2 = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(f)+28))
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(aL)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(f)+36))
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = h9
	gk = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = gk
	goto D
bB:
	Fn8566(m, f+56)
	a = m.M
	goto E
bC:
	Fn8565(m, f+56, aK)
	a = m.M
	goto E
bt:
	gj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = gj
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto D
bs:
	aK = Fn4125(m)
	a = m.M
	if aK == 0 {
		goto bB
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gh = *(*int32)(unsafe.Add(a, _consts[40]))
	if gh == 2 {
		goto bD
	}
	Fn8564(m, f+95)
	a = m.M
bD:
	gi = *(*int32)(unsafe.Add(a, _consts[41]))
	if gg != gi {
		goto bC
	}
	Fn8570(m, aK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+300))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cX != gq {
		bp = cW
		goto F
	}
	aN = b + 284
	c5 = 4
	gr = m.G0
	J = gr - 16
	m.G0 = J
	bl = u + 0
	if 1 <= uint32(bl) {
		goto bE
	}
	c6 = 0
	Fn8633(m, c6, c6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	ab = u + -1
	goto e
by:
	Fn8633(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(bp+bi))) = gp
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = u
	c9 = u + 1
	if at-Q != c9 {
		u = c9
		bi = bi + 4
		cW = bp
		goto bq
	}
	goto bA
bF:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bp = gx
	goto F
bE:
	bm = 4
	c7 = *(*int32)(unsafe.Add(a, uint32(aN)))
	gs = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	c8 = c7 << 1
	if uint32(bl) < uint32(c8) {
		goto bG
	}
	bn = bl
bH:
	if uint32(bn) < uint32(bm) {
		goto bI
	}
	bo = bn
bJ:
	Fn8635(m, J+bm, c7, gs, bo, c5, c5)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if gt != 1 {
		goto bK
	}
	gu = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn8633(m, gu, gv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	bn = c8
	goto bH
bI:
	bo = bm
	goto bJ
bK:
	gw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bo
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = gw
	m.G0 = J + 16
	goto bF
k:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if he == 0 {
		goto G
	}
	hf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hf == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	hg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d3 {
		goto H
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d4
	if d4 != 0 {
		goto H
	}
	Fn2144(m, n)
	a = m.M
H:
	al = b + 120
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	W = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if W == 0 {
		goto I
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(d6) < uint32(am) {
		goto bL
	}
	d7 = am
bM:
	an = d6 - d7
	bO = am - an
	if uint32(bO) < uint32(W) {
		goto bN
	}
	bP = an + W
bO:
	if bP == an {
		goto bP
	}
	bQ = d5 + an<<2
	d8 = bP - an
bQ:
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < d9 {
		goto J
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ea
	if ea != 0 {
		goto J
	}
	Fn2144(m, bR)
	a = m.M
J:
	eb = d8 + -1
	if eb != 0 {
		bQ = bQ + 4
		d8 = eb
		goto bQ
	}
bP:
	if uint32(W) <= uint32(bO) {
		goto I
	}
	ec = W - bO
	if uint32(W) < uint32(ec) {
		goto bR
	}
	ed = ec
bS:
	bS = d5
	ee = ed
bT:
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ef = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ef {
		goto K
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = eg
	if eg != 0 {
		goto K
	}
	Fn2144(m, bT)
	a = m.M
K:
	eh = ee + -1
	if eh != 0 {
		bS = bS + 4
		ee = eh
		goto bT
	}
I:
	if am == 0 {
		goto bU
	}
	hj = *(*int32)(unsafe.Add(a, uint32(al)+4))
	Fn12725(m, hj)
	a = m.M
bU:
	P = hi
	C = hh
	D = hg
	goto b
aO:
	Fn9637(m, b+296)
	a = m.M
	goto k
aN:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+304))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+308))
	gY = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ak) <= uint32(gY-aT) {
		goto bV
	}
	gZ = m.G0
	N = gZ - 16
	m.G0 = N
	bE = ak + aT
	if uint32(ak) <= uint32(bE) {
		goto bW
	}
	dO = 0
	Fn8633(m, dO, dO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	aR = b + 208
	gK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dH = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	aj = b + 108
	gL = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bD = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bD != gM {
		goto bX
	}
	Fn8791(m, aj)
	a = m.M
bX:
	dI = 1
	dJ = bD + dI
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = dJ
	gN = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(gN+bD<<2))) = gL
	if gK != dI {
		goto bY
	}
	if uint32(dH) < uint32(dJ) {
		goto bZ
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(aR))) = -1
b0:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dM == -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	iq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = is
	gR = *(*int32)(unsafe.Add(a, uint32(b)+212))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ek = gR
	el = gS
	em = dM
	en = gT
	goto aP
aH:
	Fn8672(m, 19631636, 43, 19577992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	il = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aP
	gC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	gD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	Fn10410(m, b+208, gC, gD, E, Y, b+108, d, aZ+4, a0, b+136, F, G, gE)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if dg == -1 {
		goto b1
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ip
	gF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	ad = b + 136
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	U = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if U == 0 {
		goto L
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	di = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(di) < uint32(ae) {
		goto b2
	}
	dj = ae
b3:
	af = di - dj
	bq = ae - af
	if uint32(bq) < uint32(U) {
		goto b4
	}
	br = af + U
b5:
	if br == af {
		goto b6
	}
	bs = dh + af<<2
	dk = br - af
b7:
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dl {
		goto M
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dm
	if dm != 0 {
		goto M
	}
	Fn2144(m, bt)
	a = m.M
M:
	dn = dk + -1
	if dn != 0 {
		bs = bs + 4
		dk = dn
		goto b7
	}
b6:
	if uint32(U) <= uint32(bq) {
		goto L
	}
	do = U - bq
	if uint32(U) < uint32(do) {
		goto b8
	}
	dp = do
b9:
	bu = dh
	dq = dp
ca:
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	dr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dr {
		goto N
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ds
	if ds != 0 {
		goto N
	}
	Fn2144(m, bv)
	a = m.M
N:
	dt = dq + -1
	if dt != 0 {
		bu = bu + 4
		dq = dt
		goto ca
	}
L:
	if ae == 0 {
		goto cb
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	Fn12725(m, gI)
	a = m.M
cb:
	y = gH
	z = gG
	A = dg
	B = gF
	goto a
aI:
	dc = 0
	goto aJ
aK:
	de = 0
	goto aL
b1:
	ag = b + 136
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	V = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if V == 0 {
		goto O
	}
	du = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(dv) < uint32(ah) {
		goto cc
	}
	dw = ah
cd:
	ai = dv - dw
	bw = ah - ai
	if uint32(bw) < uint32(V) {
		goto ce
	}
	bx = ai + V
cf:
	if bx == ai {
		goto cg
	}
	by = du + ai<<2
	dx = bx - ai
ch:
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	dy = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dy {
		goto P
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = dz
	if dz != 0 {
		goto P
	}
	Fn2144(m, bz)
	a = m.M
P:
	dA = dx + -1
	if dA != 0 {
		by = by + 4
		dx = dA
		goto ch
	}
cg:
	if uint32(V) <= uint32(bw) {
		goto O
	}
	dB = V - bw
	if uint32(V) < uint32(dB) {
		goto ci
	}
	dC = dB
cj:
	bA = du
	dD = dC
ck:
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	dE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dE {
		goto Q
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dF
	if dF != 0 {
		goto Q
	}
	Fn2144(m, bB)
	a = m.M
Q:
	dG = dD + -1
	if dG != 0 {
		bA = bA + 4
		dD = dG
		goto ck
	}
O:
	if ah == 0 {
		goto cl
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Fn12725(m, gJ)
	a = m.M
cl:
	goto c
b2:
	dj = 0
	goto b3
b4:
	br = ae
	goto b5
b8:
	dp = 0
	goto b9
cc:
	dw = 0
	goto cd
ce:
	bx = ah
	goto cf
ci:
	dC = 0
	goto cj
bZ:
	aS = Fn12722(m, 5)
	a = m.M
	if aS == 0 {
		goto cm
	}
	gO = 0
	gP = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(aS)+4)) = uint8(gP)
	gQ = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(aS))) = gQ
	k = Fn12722(m, 72)
	a = m.M
	if k == gO {
		goto cn
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dK {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dK + 1
co:
	dL = -1
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = dL
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = dH
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(k))) = dL
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(aR))) = 4294967296
	goto b0
cn:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if gX != 0 {
		Fn12726(m, dN)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d2
	goto k
S:
	dR = 72
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e3 = base.I64_extend_i32_u(aQ)
	bJ = dN
	bK = g6 + bI*dR
	dS = bI
	dT = ak * dR
cq:
	base.MemoryCopy(m, b+208, bJ, int32(72))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dU == -1 {
		goto cr
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bL != dU {
		goto T
	}
	g7 = m.G0
	O = g7 - 16
	m.G0 = O
	bM = 4
	dV = *(*int32)(unsafe.Add(a, uint32(aO)))
	g8 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dW = dV << 1
	if uint32(bM) < uint32(dW) {
		goto cs
	}
	bN = bM
ct:
	Fn8635(m, O+bM, dV, g8, bN, 8, 16)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if g9 != 1 {
		goto cu
	}
	ha = *(*int32)(unsafe.Add(a, uint32(O)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn8633(m, ha, hb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	if ak == 0 {
		d2 = aT
		goto R
	}
	bI = aT
	goto S
cv:
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bI = g5
	goto S
bW:
	bF = 4
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dQ = dP << 1
	if uint32(bE) < uint32(dQ) {
		goto cw
	}
	bG = bE
cx:
	if uint32(bG) < uint32(bF) {
		goto cy
	}
	bH = bG
cz:
	Fn8635(m, N+bF, dP, g0, bH, 8, 72)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if g1 != 1 {
		goto cA
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn8633(m, g2, g3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	bG = dQ
	goto cx
cy:
	bH = bF
	goto cz
cA:
	g4 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g4
	m.G0 = N + 16
	goto cv
cB:
	d2 = d0
	goto R
U:
	aV = 72
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dY
	dZ = b + 136
	base.MemoryCopy(m, dZ, b+208, aV)
	base.MemoryCopy(m, bK, dZ, aV)
	d0 = dS + 1
	d1 = dT + -72
	if d1 != 0 {
		bJ = bJ + aV
		bK = bK + aV
		dS = d0
		dT = d1
		goto cq
	}
	goto cB
cr:
	aU = Fn12723(m, 48)
	a = m.M
	if aU == 0 {
		goto cp
	}
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(aU))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 3
	dY = 1
	goto U
T:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+268))
	dX = hd + bL<<4
	*(*int64)(unsafe.Add(a, uint32(dX)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(dX))) = 2
	dY = bL + 1
	goto U
cs:
	bN = dW
	goto ct
cu:
	hc = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bN
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = hc
	m.G0 = O + 16
	goto T
G:
	ei = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ei {
		aP = aQ
		T = L
		goto i
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ej
	if ej != 0 {
		aP = aQ
		T = L
		goto i
	}
	Fn2144(m, n)
	a = m.M
	aP = aQ
	T = L
	goto i
bL:
	d7 = 0
	goto bM
bN:
	bP = am
	goto bO
bR:
	ed = 0
	goto bS
aQ:
	es = 0
	goto aR
aS:
	bV = ap
	goto aT
aW:
	ey = 0
	goto aX
ai:
	eH = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eH {
		goto f
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eI
	if eI != 0 {
		goto f
	}
	Fn2144(m, aW)
	a = m.M
	goto f
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
am:
	eP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eP {
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eQ
	if eQ != 0 {
		goto g
	}
	Fn2144(m, aX)
	a = m.M
	goto g
}
func Fn10541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var fq, b, fr, bG, K, bH, bI, fs, ft, fu, fv, bJ, bK, bL, aP, e int32
	var bM, bN, fw, fx, ab, fy, ac, ad, aQ, bO, x, bP, fz, aR, aS, aT int32
	var aU, bQ, aV, bR, bS, bT, fA, aW, fB, p, fC, fD, aX, bU, bV, bW int32
	var bX, bY, bZ, fE, fF, b0, b1, b2, b3, b4, b5, fG, ae, b6, b7, af int32
	var b8, b9, ca, aY, fH, L, ag, ah, cb, aZ, fI, q, cc, fJ, fK, a0 int32
	var cd, ce, fL, cf, a1, N, fM, o, a2, cg, ch, ci, cj, ck, cl, cm int32
	var cn, fN, fO, a3, fP, fQ, r, co, fR, fS, a4, cp, cq, cr, fT, fU int32
	var cs, ct, fV, fW, fX, fY, cu, cv, cw, cx, cy, cz, cA, fZ, D, c int32
	var y, E, F, z, f0, cB, a5, ai, cC, cD, aj, f1, f2, f3, cE, cF int32
	var d, cG, f4, f5, a6, f6, cH, cI, cJ, cK, cL, cM, f7, cN, cO, f8 int32
	var cP, G, cQ, ak, f9, ga, O, gb, gc, cR, cS, gd, cT, P, ge, s int32
	var g, cU, cV, al, gf, am, a7, an, H, gg, cW, cX, ao, cY, cZ, c0 int32
	var ap, aq, ar, gh, gi, as, at, c1, au, gj, gk, gl, Q, gm, gn, c2 int32
	var c3, gp, c4, R, gq, t, h, c5, c6, a8, gr, c7, c8, c9, da, gs int32
	var gt, db, dc, dd, de, av, gu, gv, aw, gw, ax, gx, gy, gz, gA, gB int32
	var S, gC, gD, df, dg, gE, dh, T, gF, u, i, di, dj, gG, A, j int32
	var dk, gH, a9, ba, bb, bc, dl, dm, dn, bd, be, bf, bg, do, dp, bh int32
	var I, B, k, dq, gI, bi, bj, bk, bl, dr, ds, dt, bm, bn, bo, bp int32
	var du, dv, bq, J, gJ, ay, gK, gL, gM, gN, gO, U, gP, gQ, dw, dx int32
	var gR, dy, V, gS, v, l, dz, dA, gT, az, gU, gV, gW, gX, gY, W int32
	var gZ, g0, dB, dC, g1, dD, X, g2, w, n, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, br, f, dQ, dR, g3, g4, aA, g5, aB, aC int32
	var bs, dS, C, dT, g6, bt, bu, bv, bw, dU, bx, dV, dW, g7, dX, dY int32
	var dZ, g8 int32
	var g9, ha, by, d0, aD, d1, d2, hb, hc, hd, he, d3, hf, hg, hh, hi int64
	var hj, hk, hl, hm, hn, d4, d5, d6, d7, ho, hp, hq, hr, hs, ht, hu int64
	var hv, hw, hx, hy, hz, hA, hB, d8, d9, ea, aE, eb, aF, bz, Y, ec int64
	var bA, ed, ee, ef, eg, eh, ei, ej, ek, aG, el, hC, bB, bC, Z, em int64
	var bD, en, eo, ep, eq, er, es, bE, hD, aH, et, eu, aa, bF, aI, ev int64
	var ew, ex, ey, ez, eA, hE, hF, eB, eC, hG, hH, eD, eE, eF, eG, hI int64
	var hJ, hK, hL, hM, eH, eI, eJ, eK, eL, eM, eN, eO, eP, hN, hO, hP int64
	var hQ, hR, eQ, eR, eS, eT, eU, eV, eW, eX, eY, hS, hT, hU, hV, hW int64
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, hX, hY, hZ, h0, h1, e8, e9 int64
	var fa, fb, fc, fd, fe, ff, fg, h2, h3, h4, h5, h6, fh, fi, fj, fk int64
	var fl, h7, h8, h9, ia, ib, ic, id, ie, ig, ih int64
	var ii, aJ, aK, aL, aM, aN, fm, aO, fn, fo, fp, ij float64
	fq = m.G0
	b = fq - 272
	m.G0 = b
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bG == 2 {
		goto S
	}
	K = bG
T:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bH < 0 {
		goto U
	}
	bI = 3
V:
	switch bI + -2 {
	case 0:
		goto W
	default:
	case 2:
		goto X
	case 3:
		goto Y
	}
x:
	br = Fn12723(m, 72)
	a = m.M
	if br == 0 {
		goto Z
	}
	f = b + 144
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dQ < 0 {
		goto aa
	}
	dR = 3
ab:
	switch dR {
	default:
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto af
	case 5:
		goto ag
	case 6:
		goto ah
	case 7:
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483648
c:
	dW = b + 184
	Fn10560(m, dW, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -1
	g7 = 0
	h8 = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h8
	h9 = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h9
	ia = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ia
	ib = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ib
	ic = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ic
	base.MemoryCopy(m, br, dW, int32(72))
	dX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dX
	dY = g7
	dZ = K
aj:
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+111))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g8
	id = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ih
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(dZ)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dY
a:
	m.G0 = b + 272
	return
S:
	K = fr
	goto T
Z:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	if D != -1 {
		dY = D
		dZ = y
		goto aj
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch f0 {
	default:
	case 1:
		goto ak
	case 2:
		cB = y
		goto y
	}
z:
	a5 = z & 255
	if 1 < uint32(a5) {
		goto al
	}
	ai = 0
am:
	switch ai {
	default:
	case 1:
		goto an
	case 2:
		goto ao
	}
	if 2 <= uint32(a5) {
		d = c
		goto i
	}
	cD = 1
	if z&cD != 0 {
		goto ap
	}
	aj = -1
aq:
	Fn9722(m, b+184, c*aj, aj*F, E*aj)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if f1 != 0 {
		goto ar
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	d = f2
i:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if cG == 255 {
		goto r
	}
	Fn8854(m, b+56, b+128)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f4 == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hs = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hz
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f5
b:
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dG {
		goto A
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dH
	if dH != 0 {
		goto A
	}
	Fn2144(m, d)
	a = m.M
A:
	switch ai {
	case 0:
		goto a
	case 1:
		goto at
	default:
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto a
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ
	if dJ != 0 {
		goto a
	}
au:
	Fn2144(m, c)
	a = m.M
	goto a
B:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	D = cx
	c = cy
	y = 0
	E = cz
	F = cA
	z = fZ
	goto e
C:
	cx = -1
	cy = cu
	cz = cv
	cA = cw
	goto B
D:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+200))
	fW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	D = cs
	c = fY
	y = ct
	E = fW
	F = fX
	z = fV
	goto e
av:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+205))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+213))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hn
	fT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+111)) = fT
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	cs = cr
	ct = fU
	goto D
aw:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cs = -1
	ct = 1
	goto D
ax:
	a3 = b + 184
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	fQ = m.G0
	r = fQ - 96
	m.G0 = r
	co = fP & 255
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[49]))))
	fS = *(*int32)(unsafe.Add(a, uint32(co<<2)+uint32(_consts[50])))
	a4 = Fn12722(m, 72)
	a = m.M
	if a4 != 0 {
		goto ay
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if K&1 != 0 {
		goto x
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	if base.F64_ne(aJ, aJ) != 0 {
		goto az
	}
	aK = base.F64_abs(aJ)
	ae = base.I32_trunc_sat_f64_u(base.F64_div(aK, float64(86400)))
	he = base.I64_rem_u_s(base.I64_trunc_sat_f64_u(aK), int64(86400))
	b6 = base.I32_wrap_i64(he)
	aL = base.F64_mul(base.F64_sub(aK, base.F64_trunc(aK)), float64(1e+06))
	d3 = base.I64_reinterpret_f64(aL)
	b7 = base.I32_wrap_i64(int64(uint64(d3)>>52)) & 2047
	if 1074 < uint32(b7) {
		fo = aL
		goto F
	}
	if 1021 < uint32(b7) {
		goto aA
	}
	fp = base.F64_mul(aL, float64(0))
aB:
	af = base.I32_trunc_sat_f64_u(fp)
	if uint32(af) < 1000000 {
		L = ae
		ag = af
		ah = b6
		goto s
	}
	b8 = 1000000
	b9 = base.I32_div_u_s(af, b8)
	ca = af - b9*b8
	aY = b9 + b6
	if uint32(aY) < 86400 {
		L = ae
		ag = ca
		ah = aY
		goto s
	}
	if ae != -1 {
		goto aC
	}
	cb = 34
aD:
	aZ = b + 144
	fI = m.G0
	q = fI - 96
	m.G0 = q
	cc = cb & 255
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[49]))))
	fK = *(*int32)(unsafe.Add(a, uint32(cc<<2)+uint32(_consts[50])))
	a0 = Fn12722(m, 72)
	a = m.M
	if a0 != 0 {
		goto aE
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	by = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	d0 = by >> 63
	aD = by ^ d0 - d0
	if 371085174374399 < uint64(aD) {
		goto aG
	}
	if 86399999999999 < uint64(aD) {
		goto aH
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(base.B2i32(-1 < by))
	d1 = 86400
	d2 = base.I64_div_u_s(aD, d1)
	bK = base.I32_wrap_i64(d2) & 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	bL = base.I32_wrap_i64(aD - d2*d1)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bL
	cu = bK
	cv = bJ
	cw = bL
	goto C
Y:
	fs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	Fn10149(m, b+144, fs, ft, fu)
	a = m.M
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	if fv == 2 {
		goto ax
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = ha
	goto E
W:
	if K&1 == 0 {
		goto aF
	}
	goto x
U:
	bI = bH ^ -2147483648
	goto V
G:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+111)) = fG
	hc = *(*int64)(unsafe.Add(a, uint32(b)+173))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+165))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hd
	D = b0
	c = b1
	y = b2
	E = b3
	F = b4
	z = b5
	goto e
aH:
	fA = 144
	aW = b + fA
	fB = m.G0
	p = fB - 96
	m.G0 = p
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	fD = *(*int32)(unsafe.Add(a, _consts[52]))
	aX = Fn12722(m, 72)
	a = m.M
	if aX != 0 {
		goto aI
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	aP = Fn12723(m, 72)
	a = m.M
	if aP == 0 {
		goto aw
	}
	e = b + 256
	bM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bM < 0 {
		goto aJ
	}
	bN = 3
aK:
	switch bN {
	default:
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
d:
	bS = b + 184
	Fn10560(m, bS, b+256)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = 41
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 19610329
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = -2147483566
	base.MemoryCopy(m, aP, bS, int32(72))
	bT = 1
	b0 = 0
	b1 = bT
	b2 = K
	b3 = bT
	b4 = aP
	b5 = 0
	goto G
aS:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aU
	goto d
H:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn8633(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	Fn8633(m, 4, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bR + 1
	if bR < 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aV
	goto d
aQ:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = bQ + 1
	if 0 <= bQ {
		goto aS
	}
	goto H
aP:
	bO = -1
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if fz != bO {
		goto aV
	}
	aS = bP
	aT = bO
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto d
aO:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	ii = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ii
	goto d
aN:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab != 0 {
		goto aW
	}
	aQ = 4
J:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	goto d
aM:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hb
	goto d
aL:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(fw)
	goto d
aJ:
	bN = bM ^ -2147483648
	goto aK
aW:
	fy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = ab << 2
	ad = Fn12722(m, ac)
	a = m.M
	if ad == 0 {
		goto aU
	}
	if ac == 0 {
		aQ = ad
		goto J
	}
	base.MemoryCopy(m, ad, fy, ac)
	aQ = ad
	goto J
aV:
	if x == 0 {
		aS = 1
		aT = 0
		goto I
	}
	aR = Fn12722(m, x)
	a = m.M
	if aR == 0 {
		goto aT
	}
	if x == 0 {
		goto aX
	}
	base.MemoryCopy(m, aR, bP, x)
aX:
	aS = aR
	aT = x
	goto I
aY:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bZ == -1 {
		cu = bY
		cv = bW
		cw = bX
		goto C
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	b0 = bZ
	b1 = bY
	b2 = fE
	b3 = bW
	b4 = bX
	b5 = fF
	goto G
aI:
	bU = p + 80
	Fn10559(m, bU, l2)
	a = m.M
	bV = p + 8
	Fn10560(m, bV, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = fC
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = fD
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = -2147483566
	base.MemoryCopy(m, aX, bV, int32(72))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(aW))) = 4294967296
	m.G0 = p + 96
	goto aY
K:
	ci = -1
	cj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cn != ci {
		goto aZ
	}
	D = ci
	c = cm
	y = 0
	E = ck
	F = cl
	z = cj
	goto e
az:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 19579394
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = 24
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = -2147483566
	a1 = b + 144
	N = b + 184
	fM = m.G0
	o = fM - 96
	m.G0 = o
	a2 = Fn12722(m, 72)
	a = m.M
	if a2 != 0 {
		goto a0
	}
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	fL = base.F64_ge(aJ, float64(0))
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(fL)
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = L
	cf = -1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	cx = cf
	cy = L
	cz = ag
	cA = ah
	goto B
s:
	if uint32(L) <= 999999999 {
		goto a1
	}
	cb = 36
	goto aD
F:
	fp = fo
	goto aB
aA:
	aM = base.F64_abs(aL)
	aN = base.F64_sub(base.F64_add(base.F64_add(aM, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), aM)
	if base.F64_gt(aN, float64(0.5)) == 0 {
		goto a2
	}
	aO = base.F64_add(base.F64_add(aM, aN), float64(-1))
L:
	if d3 < 0 {
		goto a3
	}
	fn = aO
a4:
	fo = fn
	goto F
a2:
	fm = base.F64_add(aM, aN)
	if base.F64_le(aN, float64(-0.5)) == 0 {
		aO = fm
		goto L
	}
	aO = base.F64_add(fm, float64(1))
	goto L
a3:
	fn = base.F64_neg(aO)
	goto a4
aC:
	fH = base.I32_rem_u_s(aY, int32(86400))
	L = ae + 1
	ag = ca
	ah = fH
	goto s
aE:
	cd = q + 80
	Fn10559(m, cd, l2)
	a = m.M
	ce = q + 8
	Fn10560(m, ce, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = fJ
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = fK
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = -2147483566
	base.MemoryCopy(m, a0, ce, int32(72))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 4294967296
	m.G0 = q + 96
	goto K
a0:
	cg = o + 80
	Fn10559(m, cg, l2)
	a = m.M
	ch = o + 8
	Fn10560(m, ch, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = -1
	hf = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(N)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(N)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(N)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = hj
	base.MemoryCopy(m, a2, ch, int32(72))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a2
	*(*int64)(unsafe.Add(a, uint32(a1))) = 4294967296
	m.G0 = o + 96
	goto K
aZ:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+165))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+173))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hl
	fN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+111)) = fN
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	D = cn
	c = cm
	y = fO
	E = ck
	F = cl
	z = cj
	goto e
a5:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cr != -1 {
		goto av
	}
	goto E
ay:
	cp = r + 80
	Fn10559(m, cp, l2)
	a = m.M
	cq = r + 8
	Fn10560(m, cq, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = fR
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = fS
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = -2147483566
	base.MemoryCopy(m, a4, cq, int32(72))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(a3))) = 4294967296
	m.G0 = r + 96
	goto a5
y:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cB)
	goto z
ak:
	if y&255 != 0 {
		goto z
	}
	cB = 0
	goto y
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = cF + 1
	d = c
	goto i
an:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= cE {
		d = c
		goto i
	}
	cF = cE
	goto M
ao:
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= cC {
		d = c
		goto i
	}
	cF = cC
	goto M
al:
	ai = a5 + -1
	goto am
ap:
	aj = cD
	goto aq
ar:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = d7
	ho = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = d6
	hp = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = d5
	hq = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = d4
	hr = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hr
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f3
	goto a
N:
	Fn2144(m, c)
	a = m.M
	goto a
a6:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto a
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto a
	}
	goto N
a7:
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		goto a
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dN
	if dN == 0 {
		goto N
	}
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	if gT != 0 {
		goto a9
	}
	az = -1
ba:
	gU = *(*int32)(unsafe.Add(a, uint32(k)))
	gV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn9722(m, b+184, az*gU, az*gV, gW*az)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gX != 1 {
		goto bb
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = fg
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = ff
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = fe
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = fd
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = h5
	gY = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gY
	W = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if W == 0 {
		goto j
	}
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[26]))
	if gZ < g0 {
		goto bc
	}
	Fn8601(m, W)
	a = m.M
bd:
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if gJ != 0 {
		goto bf
	}
	ay = -1
bg:
	gK = *(*int32)(unsafe.Add(a, uint32(j)))
	gL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn9722(m, b+184, ay*gK, ay*gL, gM*ay)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gN != 1 {
		goto bh
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = e7
	hX = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = e6
	hY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = e5
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = e4
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = h0
	gO = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gO
	U = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if U == 0 {
		goto k
	}
	gP = 0
	gQ = *(*int32)(unsafe.Add(a, _consts[26]))
	if gP < gQ {
		goto bi
	}
	Fn8601(m, U)
	a = m.M
bj:
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	switch ai {
	case 0:
		goto a
	case 1:
		goto a7
	default:
		goto a6
	}
as:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hB
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if a6 == 2 {
		goto O
	}
	d8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+260)))
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+256)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	if f6 != 0 {
		goto bk
	}
	ea = d9*-86400 - d8
	aE = ea
	cH = -1
	eb = ea >> 63
bl:
	aF = 0
	cI = b + 32
	bz = 1000000
	Y = 32
	ec = int64(uint64(aE) >> (uint(Y) % 64))
	bA = 4294967295
	ed = aE & bA
	ee = bz * ed
	ef = int64(uint64(ee)>>(uint(Y)%64)) + bz*ec
	eg = ef&bA + aF*ed
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = aF*aE + eb*bz + aF*ec + int64(uint64(ef)>>(uint(Y)%64)) + int64(uint64(eg)>>(uint(Y)%64))
	*(*int64)(unsafe.Add(a, uint32(cI))) = eg<<(uint(Y)%64) | ee&bA
	cJ = 1
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eh = base.I64_extend_i32_u(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	ei = base.I64_extend_i32_u(cL)
	if a6&cJ != 0 {
		goto bm
	}
	ej = ei*-86400 - eh
	ek = ej >> 63
	cM = -1
	aG = ej
bn:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	el = *(*int64)(unsafe.Add(a, uint32(b)+32))
	hC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	cN = b + 16
	bB = 1000000
	bC = 0
	Z = 32
	em = int64(uint64(aG) >> (uint(Z) % 64))
	bD = 4294967295
	en = aG & bD
	eo = bB * en
	ep = int64(uint64(eo)>>(uint(Z)%64)) + bB*em
	eq = ep&bD + bC*en
	*(*int64)(unsafe.Add(a, uint32(cN)+8)) = bC*aG + ek*bB + bC*em + int64(uint64(ep)>>(uint(Z)%64)) + int64(uint64(eq)>>(uint(Z)%64))
	*(*int64)(unsafe.Add(a, uint32(cN))) = eq<<(uint(Z)%64) | eo&bD
	er = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	es = base.I64_extend_i32_s(cO * cM)
	bE = er + es
	hD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aH = hD + es>>63 + base.I64_extend_i32_u(base.B2i32(uint64(bE) < uint64(er)))
	if bE|aH == 0 {
		goto bo
	}
	et = base.I64_extend_i32_s(f7 * cH)
	eu = el + et
	aa = 63
	bF = hC + et>>(uint(aa)%64) + base.I64_extend_i32_u(base.B2i32(uint64(eu) < uint64(el)))
	f8 = m.G0
	cP = 32
	G = f8 - cP
	m.G0 = G
	aI = bF >> (uint(aa) % 64)
	ev = aI ^ eu
	ew = int64(uint64(bF) >> (uint(aa) % 64))
	ex = ev + ew
	ey = aH >> (uint(aa) % 64)
	ez = ey ^ bE
	eA = ez + int64(uint64(aH)>>(uint(aa)%64))
	Fn12738(m, G, ex, aI^bF+base.I64_extend_i32_u(base.B2i32(uint64(ex) < uint64(ev))), eA, ey^aH+base.I64_extend_i32_u(base.B2i32(uint64(eA) < uint64(ez))), G+16)
	a = m.M
	hE = *(*int64)(unsafe.Add(a, uint32(G)+24))
	hF = *(*int64)(unsafe.Add(a, uint32(G)+16))
	eB = hF ^ aI
	eC = eB + ew
	*(*int64)(unsafe.Add(a, uint32(b))) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hE ^ aI + base.I64_extend_i32_u(base.B2i32(uint64(eC) < uint64(eB)))
	m.G0 = G + cP
	hG = *(*int64)(unsafe.Add(a, uint32(b)))
	hH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if hG|hH == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cQ = 1
	if a6&cQ != 0 {
		goto bp
	}
	ak = -1
bq:
	Fn9722(m, b+184, ak*cL, ak*cK, cO*ak)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if f9 != 1 {
		goto br
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = eG
	hI = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = eF
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = eE
	hK = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = eD
	hL = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hL
	ga = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ga
	O = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if O == 0 {
		goto l
	}
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[26]))
	if gb < gc {
		goto bs
	}
	Fn8601(m, O)
	a = m.M
bt:
	goto b
f:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if a8 == 2 {
		goto m
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	if gr != 0 {
		goto bu
	}
	if a8&1 != 0 {
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if c7 == c8 {
		goto bv
	}
	av = base.B2i32(uint32(c7) < uint32(c8))
t:
	if av == 0 {
		goto n
	}
m:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if gG == 2 {
		goto bw
	}
	A = b + 256
	j = l1 + 48
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if gH != 0 {
		goto bx
	}
	if dk&1 != 0 {
		bh = 255
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if a9 == ba {
		goto by
	}
	I = base.B2i32(uint32(ba) < uint32(a9)) - base.B2i32(uint32(a9) < uint32(ba))
g:
	if base.I32_extend8_s(I) < 0 {
		goto be
	}
bw:
	if cG == 2 {
		goto r
	}
	B = b + 256
	k = l1 + 64
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	if gI != 0 {
		goto bz
	}
	if dq&1 != 0 {
		bq = 255
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if bi == bj {
		goto bA
	}
	J = base.B2i32(uint32(bj) < uint32(bi)) - base.B2i32(uint32(bi) < uint32(bj))
h:
	if base.I32_extend8_s(J) < 1 {
		goto a8
	}
	goto r
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	c1 = 1
	if al&c1 != 0 {
		goto bB
	}
	au = -1
bC:
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn9722(m, b+184, au*as, au*gj, at*au)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gk != 1 {
		goto bD
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = eP
	hN = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = eO
	hO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = eN
	hP = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = eM
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hQ
	gl = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gl
	Q = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if Q == 0 {
		goto p
	}
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[26]))
	if gm < gn {
		goto bE
	}
	Fn8601(m, Q)
	a = m.M
bF:
	goto b
bG:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if uint32(gi) <= uint32(ao) {
		goto f
	}
	as = H
	at = ao
	goto o
bo:
	Fn8594(m, 19631972, 115, 19581184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if al == 2 {
		goto f
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+268)))
	if gf != 0 {
		goto bH
	}
	if al&1 != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if a7 == an {
		goto bI
	}
	ap = a7
	aq = am
	ar = base.B2i32(uint32(a7) <= uint32(an))
w:
	if ar == 0 {
		as = ap
		at = aq
		goto o
	}
	goto f
bk:
	aE = d9*86400 + d8
	cH = 1
	eb = 0
	goto bl
bm:
	ek = aF
	cM = cJ
	aG = ei*86400 + eh
	goto bn
bp:
	ak = cQ
	goto bq
br:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn10443(m, b+196, gd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -2147483645
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -2147483625
	P = b + 184
	ge = m.G0
	s = ge - 48
	m.G0 = s
	g = Fn12722(m, 72)
	a = m.M
	if g == cT {
		goto bJ
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cU + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	cV = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cV
	hM = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hM
	eH = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(P)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = eL
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = eL
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = eK
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = eJ
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = eI
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = cV
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = s + 48
	goto b
l:
	goto bt
bs:
	cR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cR {
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cS
	if cS != 0 {
		goto l
	}
	Fn2144(m, O)
	a = m.M
	goto l
bJ:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if uint32(am) <= uint32(gh) {
		goto f
	}
	as = an
	at = am
	goto o
bM:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if cY == H {
		goto bN
	}
	ap = H
	aq = ao
	ar = base.B2i32(uint32(cY) <= uint32(H))
	goto w
bI:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if cW == cX {
		goto bL
	}
	ap = an
	aq = am
	ar = base.B2i32(uint32(cW) <= uint32(cX))
	goto w
bH:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if al&1 != 0 {
		goto bM
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	as = H
	at = gg
	goto o
bN:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if cZ == c0 {
		goto bG
	}
	ap = H
	aq = ao
	ar = base.B2i32(uint32(cZ) <= uint32(c0))
	goto w
bB:
	au = c1
	goto bC
bD:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn10443(m, b+156, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -2147483645
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2147483626
	R = b + 144
	gq = m.G0
	t = gq - 48
	m.G0 = t
	h = Fn12722(m, 72)
	a = m.M
	if h == c4 {
		goto bO
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c5 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c5 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	c6 = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c6
	hR = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hR
	eQ = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(R)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(R)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(R)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = eU
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = eU
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = eT
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = eS
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = eR
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = c6
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = t + 48
	goto b
p:
	goto bF
bE:
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c2 {
		goto p
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c3
	if c3 != 0 {
		goto p
	}
	Fn2144(m, Q)
	a = m.M
	goto p
bO:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aw = l1 + 32
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+12)))
	if gw != 0 {
		goto bQ
	}
	ax = -1
bR:
	gx = *(*int32)(unsafe.Add(a, uint32(aw)))
	gy = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	Fn9722(m, b+184, ax*gx, ax*gy, gz*ax)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gA != 1 {
		goto bS
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = eY
	hS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = eX
	hT = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = eW
	hU = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = eV
	hV = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hV
	gB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gB
	S = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if S == 0 {
		goto q
	}
	gC = 0
	gD = *(*int32)(unsafe.Add(a, _consts[26]))
	if gC < gD {
		goto bT
	}
	Fn8601(m, S)
	a = m.M
bU:
	goto b
bV:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+264))
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(gu) < uint32(gv) {
		goto m
	}
	goto n
bu:
	if a8&1 == 0 {
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if db == dc {
		goto bW
	}
	av = base.B2i32(uint32(db) < uint32(dc))
	goto t
bv:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	da = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if c9 != da {
		av = base.B2i32(uint32(c9) < uint32(da))
		goto t
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if uint32(gs) < uint32(gt) {
		goto m
	}
	goto n
bW:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+260))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if dd == de {
		goto bV
	}
	av = base.B2i32(uint32(dd) < uint32(de))
	goto t
bQ:
	ax = 1
	goto bR
bS:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn10443(m, b+156, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -2147483645
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2147483627
	T = b + 144
	gF = m.G0
	u = gF - 48
	m.G0 = u
	i = Fn12722(m, 72)
	a = m.M
	if i == dh {
		goto bX
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = di + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	dj = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	hW = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = hW
	eZ = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(T)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(T)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(T)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(T)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = e3
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = e3
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = e2
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = e1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = e0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = eZ
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = dj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = u + 48
	goto b
q:
	goto bU
bT:
	df = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < df {
		goto q
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dg
	if dg != 0 {
		goto q
	}
	Fn2144(m, S)
	a = m.M
	goto q
bX:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	I = bh
	goto g
bx:
	dn = 1
	if dk&dn == 0 {
		bh = dn
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if bd == be {
		goto bZ
	}
	I = base.B2i32(uint32(be) < uint32(bd)) - base.B2i32(uint32(bd) < uint32(be))
	goto g
by:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bb != bc {
		I = base.B2i32(uint32(bc) < uint32(bb)) - base.B2i32(uint32(bb) < uint32(bc))
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bh = base.B2i32(uint32(dm) < uint32(dl)) - base.B2i32(uint32(dl) < uint32(dm))
	goto u
bZ:
	bf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bf != bg {
		I = base.B2i32(uint32(bg) < uint32(bf)) - base.B2i32(uint32(bf) < uint32(bg))
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	I = base.B2i32(uint32(dp) < uint32(do)) - base.B2i32(uint32(do) < uint32(dp))
	goto g
v:
	J = bq
	goto h
bz:
	dt = 1
	if dq&dt == 0 {
		bq = dt
		goto v
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if bm == bn {
		goto b0
	}
	J = base.B2i32(uint32(bn) < uint32(bm)) - base.B2i32(uint32(bm) < uint32(bn))
	goto h
bA:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if bk != bl {
		J = base.B2i32(uint32(bl) < uint32(bk)) - base.B2i32(uint32(bk) < uint32(bl))
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bq = base.B2i32(uint32(ds) < uint32(dr)) - base.B2i32(uint32(dr) < uint32(ds))
	goto v
b0:
	bo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bo != bp {
		J = base.B2i32(uint32(bp) < uint32(bo)) - base.B2i32(uint32(bo) < uint32(bp))
		goto h
	}
	du = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	J = base.B2i32(uint32(dv) < uint32(du)) - base.B2i32(uint32(du) < uint32(dv))
	goto h
bf:
	ay = 1
	goto bg
bh:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn10443(m, b+156, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -2147483645
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2147483628
	V = b + 144
	gS = m.G0
	v = gS - 48
	m.G0 = v
	l = Fn12722(m, 72)
	a = m.M
	if l == dy {
		goto b1
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dz + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	dA = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dA
	h1 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = h1
	e8 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(V)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = fc
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = fc
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = fb
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = fa
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = e9
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = e8
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = dA
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = v + 48
	goto b
k:
	goto bj
bi:
	dw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dw {
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dx
	if dx != 0 {
		goto k
	}
	Fn2144(m, U)
	a = m.M
	goto k
b1:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	az = 1
	goto ba
bb:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn10443(m, b+156, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = -2147483645
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2147483629
	X = b + 144
	g2 = m.G0
	w = g2 - 48
	m.G0 = w
	n = Fn12722(m, 72)
	a = m.M
	if n == dD {
		goto b3
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dE + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	dF = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dF
	h6 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = h6
	fh = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(X)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = fl
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = fl
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = fk
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = fj
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fi
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = fh
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = dF
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = w + 48
	goto b
j:
	goto bd
bc:
	dB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dB {
		goto j
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dC
	if dC != 0 {
		goto j
	}
	Fn2144(m, W)
	a = m.M
	goto j
b3:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		goto a
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dL
	if dL != 0 {
		goto a
	}
	goto au
b5:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bw
	goto c
P:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	Fn8633(m, 1, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	Fn8633(m, 4, aB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = dV + 1
	if dV < 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bx
	goto c
ah:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = dU + 1
	if 0 <= dU {
		goto b5
	}
	goto P
ag:
	dS = -1
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g6 != dS {
		goto b8
	}
	bu = dT
	bv = dS
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483644
	ij = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ij
	goto c
ae:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA != 0 {
		goto b9
	}
	bs = 4
R:
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(g4)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483646
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = h7
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483647
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(g3)
	goto c
aa:
	dR = dQ ^ -2147483648
	goto ab
b9:
	g5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aB = aA << 2
	aC = Fn12722(m, aB)
	a = m.M
	if aC == 0 {
		goto b7
	}
	if aB == 0 {
		bs = aC
		goto R
	}
	base.MemoryCopy(m, aC, g5, aB)
	bs = aC
	goto R
b8:
	if C == 0 {
		bu = 1
		bv = 0
		goto Q
	}
	bt = Fn12722(m, C)
	a = m.M
	if bt == 0 {
		goto b6
	}
	if C == 0 {
		goto ca
	}
	base.MemoryCopy(m, bt, dT, C)
ca:
	bu = bt
	bv = C
	goto Q
}
func Fn10855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var el, b, em, I, en, bW, bX, C, bY, bZ, eo, b0, ep, b1, eq, b2 int32
	var er, b3, es, at, au, et, eu, b4, D, b5, b6, b7, b8, b9, bh, ca int32
	var ev, cb, ew, l, bi, cc, aj, cd, bj, ce, bk, E, s, h, i, j int32
	var ex, f, F, bl, Z, c, ey, ez, eA, eB, eC, eD, cf, cg, av, eE int32
	var ch, ci, aw, bm, cj, ax, t, ay, eF, ak, eG, eH, eI, bn, az, eJ int32
	var J, bo, ck, eK, cl, bp, eL, eM, eN, eO, eP, bq, al, cm, cn, co int32
	var br, eQ, K, bs, cp, eR, cq, bt, eS, eT, eU, eV, eW, cr, aA, cs int32
	var eX, aB, eY, L, bu, ct, eZ, cu, bv, e0, e1, e2, e3, e4, aC, cv int32
	var am, cw, e5, e6, e7, e8, e9, fa, bw, bx, by, bz, aD, cx, bA, fb int32
	var N, cy, cz, fc, fd, aE, fe, ff, cA, cB, cC, fg, fh, g, e, bB int32
	var d, cD, k, cE, cF, fi, fj, cG, cH, aF, cI, cJ, aG, cK, cL, cM int32
	var cN, O, G, an, fk, aa, fl, aH, fm, fn, fo, aI, cO, cP, cQ, cR int32
	var fp, fq, fr, fs, ft, cS, fu, fv, bC, aJ, fw, aK, fx, fy, z, bD int32
	var cT, cU, u, aL, cV, cW, aM, cX, cY, P, bE, cZ, fz, ao, fA, aN int32
	var fB, Q, bF, c0, bG, c1, fC, c2, bH, bI, fD, fE, fF, fG, fH, fI int32
	var bJ, bK, c3, bL, bM, c4, c5, c6, c7, bN, fJ, R, bO, c8, fK, c9 int32
	var bP, fL, fM, fN, fO, fP, da, aO, db, aP, dc, dd, de, df, dg, dh int32
	var aQ, di, dj, dk, S, dl, fQ, fR, aR, fS, fT, dm, dn, do, fU, fV int32
	var ap, aq, ar, as, fW, fX, dp, dq, T, U, V, W, fY, fZ, dr, ds int32
	var v, w, x, y, aS, dt, du, aT, dv, dw, n, o, p, q, r, aU int32
	var dx, dy, aV, dz, dA, aW, aX, aY, aZ, ab, H, B, bQ, dB, dC, ac int32
	var dD, a0, a1, f0, dE, dF, a2, a3, f1, dG, dH, dI, dJ, bR, a4, dK int32
	var bS, dL, dM, dN, X, dO, f2, f3, a5, f4, f5, dP, dQ, dR, f6, a6 int32
	var f7, f8, A, bT, dS, dT, dU, ad, ae, af, ag, ah, bU, dV, dW, ai int32
	var dX, a7, a8, f9, dY, dZ, a9, ba, ga, d0, d1, d2, d3, d4, d5, d6 int32
	var bV, d7, d8, d9, Y, ea, gb, gc, bb, gd, ge, eb, ec, ed, gf, ee int32
	var ef, bc, bd, be, bf, bg, gg, eg, eh int32
	var ei, ej, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int64
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, ek, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6 int64
	_, _, _ = eG, fx, f7
	el = m.G0
	b = el - 480
	m.G0 = b
	em = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bW == 2 {
		goto X
	}
	bX = bW
Y:
	Fn10896(m, b+408, em, I, bX&3)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if bY != -1 {
		goto Z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bZ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bZ + 1
aa:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	er = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	es = 0
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[53])))
	if au == es {
		goto ab
	}
	et = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[53]))) = et
	eu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[54]))) = eu + -1
	Fn2197(m, au)
	a = m.M
	D = au
ac:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[2]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+3836)))
	b8 = b7 + 4
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	bh = D + -8
	*(*int32)(unsafe.Add(a, uint32(b9))) = bh
	ca = D + -4
	ev = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9 | ev&3
	*(*int32)(unsafe.Add(a, uint32(D+28))) = b5
	*(*int32)(unsafe.Add(a, uint32(D+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(D+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(D+8))) = b5
	cb = b6 + 3824
	ew = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ew + 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = b7
	*(*int32)(unsafe.Add(a, uint32(b8))) = bh
	l = D
ad:
	if l == 0 {
		goto ae
	}
	bi = 8
	cc = eo + bi
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 34359738368
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = C
	Fn10907(m, b+40, b+408)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	ei = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ej
	gh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ej
	gi = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gm
	bj = b + 264 | 4
	ce = b + 324
	bk = b + 124
	E = b + 464
	s = b0
	h = bi
	i = aj
	j = aj
a:
	Fn10907(m, b+408, b+144)
	a = m.M
	gn = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	gp = *(*int64)(unsafe.Add(a, uint32(bk)))
	gq = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gq
	ex = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	gr = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gr
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ex
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gt = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gt
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gu = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gu
	if bl == -2 {
		ab = s
		H = h
		B = i
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ey
	gv = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gw
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(ez)
	eA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eA + 1
	if bl == -1 {
		goto af
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eB
	gx = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gy
	ad = bl
	ae = f
	af = F
	ag = c
	ah = Z
h:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dV {
		goto y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = dW
	if dW != 0 {
		goto y
	}
	Fn2144(m, bU)
	a = m.M
y:
	ai = b + 104
	dX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dX == -2 {
		goto d
	}
	if dX != -1 {
		goto ag
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if f9 != 0 {
		goto ah
	}
	if 1073741823 < a8 {
		goto i
	}
	dY = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dY
	if dY == 0 {
		goto z
	}
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ga = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if ga != 0 {
		goto ai
	}
	if 1073741823 < ba {
		goto d
	}
	d0 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = d0
	if d0 == 0 {
		goto A
	}
d:
	d2 = ad
	d3 = ae
	d4 = af
	d5 = ag
	d6 = ah
aj:
	bV = b + 28
	d7 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if d8 == 0 {
		goto ak
	}
	d9 = d8
	Y = d7
al:
	Fn9357(m, Y+16)
	a = m.M
	ea = Y + 56
	gb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if gb == -1 {
		goto am
	}
	Fn9358(m, ea)
	a = m.M
am:
	gc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if gc != -1 {
		goto an
	}
	bb = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	gd = 0
	ge = *(*int32)(unsafe.Add(a, _consts[26]))
	if gd < ge {
		goto ao
	}
	Fn8601(m, bb)
	a = m.M
j:
	ed = d9 + -1
	if ed != 0 {
		d9 = ed
		Y = Y + 72
		goto al
	}
ak:
	gf = *(*int32)(unsafe.Add(a, uint32(bV)))
	if gf == 0 {
		goto ap
	}
	Fn12725(m, d7)
	a = m.M
ap:
	ee = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ee {
		goto B
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ef
	if ef != 0 {
		goto B
	}
	Fn2144(m, l)
	a = m.M
B:
	bc = d2
	bd = d3
	be = d4
	bf = d5
	bg = d6
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g6
	gg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = gg
	eg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eg {
		goto v
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eh
	if eh != 0 {
		goto v
	}
	Fn2144(m, C)
	a = m.M
v:
	m.G0 = b + 480
	return
X:
	bX = en
	goto Y
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dB {
		goto C
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dC
	if dC != 0 {
		goto C
	}
	Fn2144(m, bQ)
	a = m.M
C:
	ac = b + 104
	dD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dD == -2 {
		goto e
	}
	if dD != -1 {
		goto aq
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	f0 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if f0 != 0 {
		goto ar
	}
	if 1073741823 < a1 {
		goto k
	}
	dE = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dE
	if dE == 0 {
		goto D
	}
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	f1 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if f1 != 0 {
		goto as
	}
	if 1073741823 < a3 {
		goto e
	}
	dG = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dG
	if dG == 0 {
		goto E
	}
e:
	if B == 0 {
		goto at
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dJ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		dU = bR
		goto F
	}
	a4 = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		dU = a4
		goto F
	}
	Fn2144(m, l)
	a = m.M
	bc = dJ
	bd = a4
	be = dI
	bf = H
	bg = B
	goto u
Z:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = bY
	goto v
ae:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	b4 = Fn4220(m, 20190240)
	a = m.M
	if b4 != 0 {
		D = b4
		goto ac
	}
	Fn1777(m, 20193444)
	a = m.M
	l = 0
	goto ad
af:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	eD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Z
	Fn10252(m, b+208, b0+bi, b+192, l3)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)+208))
	switch cf + 1 {
	case 0:
		goto au
	case 1:
		goto av
	default:
	case 3:
		goto aw
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gM
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+212))
	n = cf
	o = e7
	p = fa
	q = e9
	r = e8
b:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z != 0 {
		goto ax
	}
	if 1073741823 < aU {
		goto l
	}
	dx = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dx
	if dx == 0 {
		goto G
	}
l:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto ay
	}
	if 1073741823 < aV {
		ad = n
		ae = o
		af = p
		ag = q
		ah = r
		goto h
	}
	dz = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz != 0 {
		ad = n
		ae = o
		af = p
		ag = q
		ah = r
		goto h
	}
az:
	Fn2144(m, c)
	a = m.M
	ad = n
	ae = o
	af = p
	ag = q
	ah = r
	goto h
m:
	Fn2144(m, c)
	a = m.M
	s = aW
	h = aX
	i = aY
	j = aZ
	goto a
f:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z != 0 {
		goto aA
	}
	if 1073741823 < aS {
		goto n
	}
	dt = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dt
	if dt == 0 {
		goto H
	}
n:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto aB
	}
	if 1073741823 < aT {
		s = v
		h = w
		i = x
		j = y
		goto a
	}
	dv = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dv
	if dv != 0 {
		s = v
		h = w
		i = x
		j = y
		goto a
	}
	aW = v
	aX = w
	aY = x
	aZ = y
	goto m
I:
	cD = 0
	k = base.B2i32(eC != cD) & base.B2i32(eD == -2)
	if k != 0 {
		goto aC
	}
	cE = cD
aD:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(cE)
	if ep&1 != 0 {
		goto aE
	}
	Fn10252(m, b+264, cc, b+200, l3)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cF == -1 {
		O = bB
		goto J
	}
	P = cF
	bE = bB
aF:
	switch P {
	case 0:
		goto aG
	default:
	case 2:
		goto aH
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gZ
	fV = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fV
	ap = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+272))
	as = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if d == 0 {
		n = P
		o = ap
		p = as
		q = ar
		r = aq
		goto b
	}
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[26]))
	if fW < fX {
		goto aI
	}
	Fn8601(m, d)
	a = m.M
	n = P
	o = ap
	p = as
	q = ar
	r = aq
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bz
	aD = b + 248
	cx = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fb = base.I32_div_u_s(cx-bA, int32(72))
	if cx == bA {
		goto aJ
	}
	N = bA
	cy = fb
aK:
	Fn9357(m, N+16)
	a = m.M
	cz = N + 56
	fc = *(*int32)(unsafe.Add(a, uint32(cz)))
	if fc == -1 {
		goto aL
	}
	Fn9358(m, cz)
	a = m.M
aL:
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if fd != -1 {
		goto aM
	}
	aE = *(*int32)(unsafe.Add(a, uint32(N+4)))
	fe = 0
	ff = *(*int32)(unsafe.Add(a, _consts[26]))
	if fe < ff {
		goto aN
	}
	Fn8601(m, aE)
	a = m.M
o:
	cC = cy + -1
	if cC != 0 {
		N = N + 72
		cy = cC
		goto aK
	}
aJ:
	fg = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if fg == 0 {
		goto aO
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aD)))
	Fn12725(m, fh)
	a = m.M
aO:
	g = bw
	e = bx
	bB = by
	d = 0
	goto I
aP:
	bw = bm
	bx = cj
	by = ax
	bz = t + 72
	goto w
aQ:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn9637(m, b+208)
	a = m.M
	v = s
	w = h
	x = i
	y = j
	goto f
au:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	g = h
	e = i
	bB = j
	d = e5
	goto I
av:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+220))
	av = *(*int32)(unsafe.Add(a, uint32(b)+216))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eE
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = av
	ch = cg * 72
	ci = av + ch
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ci
	if cg == 0 {
		bw = h
		bx = i
		by = j
		bz = av
		goto w
	}
	aw = 0
	bm = h
	cj = i
	ax = j
aT:
	t = av + aw
	ay = *(*int32)(unsafe.Add(a, uint32(t+56)))
	if ay == -2 {
		goto aP
	}
	gz = *(*int64)(unsafe.Add(a, uint32(t+60)))
	*(*int64)(unsafe.Add(a, uint32(ce))) = gz
	eF = *(*int32)(unsafe.Add(a, uint32(t+68)))
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ay
	gA = *(*int64)(unsafe.Add(a, uint32(t)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gG
	ak = Fn12723(m, 5)
	a = m.M
	if ak == 0 {
		goto aS
	}
	eG = 0
	eH = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(ak)+4)) = uint8(eH)
	eI = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(ak))) = eI
	if ay == -1 {
		goto aU
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if bn != ay {
		goto K
	}
	az = b + 320
	eJ = m.G0
	J = eJ - 16
	m.G0 = J
	bo = 4
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	eK = *(*int32)(unsafe.Add(a, uint32(az)+4))
	cl = ck << 1
	if uint32(bo) < uint32(cl) {
		goto aV
	}
	bp = bo
aW:
	Fn8635(m, J+bo, ck, eK, bp, 8, 16)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if eL != 1 {
		goto aX
	}
	eM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn8633(m, eM, eN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	bw = aC
	bx = am
	by = am
	bz = ci
	goto w
L:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cm
	base.MemoryCopy(m, b+408, b+264, int32(72))
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cn + 1
aZ:
	Fn10898(m, b+336, F, c)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if co == -1 {
		goto a0
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if br != co {
		goto M
	}
	eQ = m.G0
	K = eQ - 16
	m.G0 = K
	bs = 4
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	eR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cq = cp << 1
	if uint32(bs) < uint32(cq) {
		goto a1
	}
	bt = bs
a2:
	Fn8635(m, K+bs, cp, eR, bt, 8, 16)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if eS != 1 {
		goto a3
	}
	eT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn8633(m, eT, eU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	al = Fn12723(m, 48)
	a = m.M
	if al == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(al))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 3
	cm = 1
	goto L
K:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+324))
	bq = eP + bn<<4
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(bq))) = 21474836480
	cm = bn + 1
	goto L
aV:
	bp = cl
	goto aW
aX:
	eO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(az))) = bp
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = eO
	m.G0 = J + 16
	goto K
N:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cs
	base.MemoryCopy(m, b+336, b+408, int32(72))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ax != eX {
		aC = bm
		goto O
	}
	aB = b + 28
	eY = m.G0
	L = eY - 16
	m.G0 = L
	bu = 4
	ct = *(*int32)(unsafe.Add(a, uint32(aB)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cu = ct << 1
	if uint32(bu) < uint32(cu) {
		goto a4
	}
	bv = bu
a5:
	Fn8635(m, L+bu, ct, eZ, bv, 8, 72)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if e0 != 1 {
		goto a6
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn8633(m, e1, e2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	aA = Fn12723(m, 48)
	a = m.M
	if aA == 0 {
		goto aQ
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(aA))) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 3
	cs = 1
	goto N
M:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+468))
	cr = eW + br<<4
	gH = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(cr))) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = gI
	cs = br + 1
	goto N
a1:
	bt = cq
	goto a2
a3:
	eV = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = bt
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = eV
	m.G0 = K + 16
	goto M
O:
	cv = 72
	base.MemoryCopy(m, aC+j*72+aw, b+336, cv)
	am = ax + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	cw = aw + cv
	if ch != cw {
		aw = cw
		bm = aC
		cj = am
		ax = am
		goto aT
	}
	goto aY
a7:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = e4
	goto O
a4:
	bv = cu
	goto a5
a6:
	e3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bv
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = e3
	m.G0 = L + 16
	goto a7
aM:
	Fn9645(m, N)
	a = m.M
	goto o
aN:
	cA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cA {
		goto o
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cB
	if cB != 0 {
		goto o
	}
	Fn2144(m, aE)
	a = m.M
	goto o
aC:
	cE = cd
	goto aD
J:
	G = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if d == 0 {
		goto a8
	}
	an = b + 408
	fk = m.G0
	aa = fk - 48
	m.G0 = aa
	fl = Fn1807(m, l, d, G)
	a = m.M
	if -1 < fl {
		ek = 0
		goto a9
	}
	aH = Fn4125(m)
	a = m.M
	if aH == 0 {
		goto ba
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fn = *(*int32)(unsafe.Add(a, _consts[40]))
	if fn == 2 {
		goto bb
	}
	Fn8564(m, aa+47)
	a = m.M
bb:
	fo = *(*int32)(unsafe.Add(a, _consts[41]))
	if fm == fo {
		goto bc
	}
	Fn8565(m, aa+8, aH)
	a = m.M
bd:
	aI = aa + 8
	gN = *(*int64)(unsafe.Add(a, uint32(aI)+24))
	*(*int64)(unsafe.Add(a, uint32(an)+32)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = gQ
	ek = 1
a9:
	*(*int64)(unsafe.Add(a, uint32(an))) = ek
	cO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cO {
		goto P
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cP
	if cP != 0 {
		goto P
	}
	Fn2144(m, G)
	a = m.M
P:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto Q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if cR != 0 {
		goto Q
	}
	Fn2144(m, d)
	a = m.M
Q:
	m.G0 = aa + 48
	fp = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if fp == 0 {
		goto be
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gS
	fq = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(b)+424))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+420))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+416))
	cS = 1
	n = cS
	o = fr
	p = cS
	q = ft
	r = fs
	goto b
aE:
	if e == 0 {
		goto bf
	}
	if d == 0 {
		goto p
	}
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[26]))
	if fi < fj {
		goto bg
	}
	Fn8601(m, d)
	a = m.M
p:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z != 0 {
		goto bh
	}
	if 1073741823 < aF {
		goto q
	}
	cI = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cI
	if cI == 0 {
		goto R
	}
q:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto bi
	}
	if 1073741823 < aG {
		ab = k
		H = g
		B = e
		goto c
	}
	cK = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cK
	if cK != 0 {
		ab = k
		H = g
		B = e
		goto c
	}
bj:
	Fn2144(m, c)
	a = m.M
	ab = k
	H = g
	B = e
	goto c
bf:
	Fn10252(m, b+264, cc, b+200, l3)
	a = m.M
	cM = 0
	cN = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if cN != -1 {
		P = cN
		bE = cM
		goto aF
	}
	O = cM
	goto J
bg:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto p
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto p
	}
	Fn2144(m, d)
	a = m.M
	goto p
R:
	Fn2144(m, f)
	a = m.M
	goto q
bh:
	if 1073741823 < aF {
		goto q
	}
	cJ = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		goto q
	}
	goto R
bi:
	if 1073741823 < aG {
		ab = k
		H = g
		B = e
		goto c
	}
	cL = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cL
	if cL != 0 {
		ab = k
		H = g
		B = e
		goto c
	}
	goto bj
g:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z != 0 {
		goto bk
	}
	if 1073741823 < aL {
		goto r
	}
	cV = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cV
	if cV == 0 {
		goto S
	}
r:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto bl
	}
	if 1073741823 < aM {
		s = u
		h = g
		i = e
		j = O
		goto a
	}
	cX = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		s = u
		h = g
		i = e
		j = O
		goto a
	}
	aW = u
	aX = g
	aY = e
	aZ = O
	goto m
be:
	if eq == 0 {
		u = k
		goto g
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(fw) <= uint32(b1) {
		u = k
		goto g
	}
	aK = Fn12723(m, 10)
	a = m.M
	if aK == 0 {
		goto bm
	}
	fx = 0
	fy = int32(*(*uint16)(unsafe.Add(a, _consts[57])))
	*(*uint16)(unsafe.Add(a, uint32(aK)+8)) = uint16(fy)
	gT = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(aK))) = gT
	z = Fn12723(m, 72)
	a = m.M
	if z == 0 {
		goto bn
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bD {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bD + 1
bo:
	cT = -1
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = cT
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = b1
	*(*int64)(unsafe.Add(a, uint32(z)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = aK
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 10
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(z))) = cT
	cU = 1
	n = 0
	o = bD
	p = cU
	q = z
	r = cU
	goto b
a8:
	fu = 0
	fv = *(*int32)(unsafe.Add(a, _consts[26]))
	if fu < fv {
		goto bp
	}
	Fn8601(m, G)
	a = m.M
	u = k
	goto g
bc:
	Fn8570(m, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	Fn8566(m, aa+8)
	a = m.M
	goto bd
bp:
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		u = bC
		goto g
	}
	aJ = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	if aJ != 0 {
		u = aJ
		goto g
	}
	Fn2144(m, G)
	a = m.M
	u = aJ
	goto g
bn:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2144(m, f)
	a = m.M
	goto r
bk:
	if 1073741823 < aL {
		goto r
	}
	cW = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cW
	if cW != 0 {
		goto r
	}
	goto S
bl:
	if 1073741823 < aM {
		s = u
		h = g
		i = e
		j = O
		goto a
	}
	cY = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		s = u
		h = g
		i = e
		j = O
		goto a
	}
	aW = u
	aX = g
	aY = e
	aZ = O
	goto m
x:
	if d == 0 {
		v = T
		w = U
		x = V
		y = W
		goto f
	}
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[26]))
	if fY < fZ {
		goto bq
	}
	Fn8601(m, d)
	a = m.M
	v = T
	w = U
	x = V
	y = W
	goto f
aH:
	Fn9637(m, b+264)
	a = m.M
	T = k
	U = g
	V = e
	W = bE
	goto x
br:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if k != 0 {
		goto bs
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+276))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ao) <= uint32(fA-e) {
		goto bt
	}
	aN = b + 28
	fB = m.G0
	Q = fB - 16
	m.G0 = Q
	bF = ao + e
	if uint32(ao) <= uint32(bF) {
		goto bu
	}
	c0 = 0
	Fn8633(m, c0, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	di = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if dj == 0 {
		goto bv
	}
	dk = dj
	S = di
bw:
	Fn9357(m, S+16)
	a = m.M
	dl = S + 56
	fQ = *(*int32)(unsafe.Add(a, uint32(dl)))
	if fQ == -1 {
		goto bx
	}
	Fn9358(m, dl)
	a = m.M
bx:
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	if fR != -1 {
		goto by
	}
	aR = *(*int32)(unsafe.Add(a, uint32(S+4)))
	fS = 0
	fT = *(*int32)(unsafe.Add(a, _consts[26]))
	if fS < fT {
		goto bz
	}
	Fn8601(m, aR)
	a = m.M
s:
	do = dk + -1
	if do != 0 {
		dk = do
		S = S + 72
		goto bw
	}
bv:
	fU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fU == 0 {
		goto bA
	}
	Fn12725(m, di)
	a = m.M
bA:
	T = k
	U = g
	V = e
	W = bE
	goto x
T:
	if fz != 0 {
		Fn12726(m, cZ)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	T = dg
	U = dh
	V = aQ
	W = aQ
	goto x
U:
	c3 = 72
	bL = cZ
	bM = bJ + bK*c3
	c4 = ao * c3
	c5 = bK
bB:
	base.MemoryCopy(m, b+408, bL, int32(72))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c6 + 1
bC:
	Fn10898(m, b+336, F, c)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if c7 == -1 {
		goto bD
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bN != c7 {
		goto V
	}
	fJ = m.G0
	R = fJ - 16
	m.G0 = R
	bO = 4
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	fK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c9 = c8 << 1
	if uint32(bO) < uint32(c9) {
		goto bE
	}
	bP = bO
bF:
	Fn8635(m, R+bO, c8, fK, bP, 8, 16)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if fL != 1 {
		goto bG
	}
	fM = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn8633(m, fM, fN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	if ao == 0 {
		dg = k
		dh = g
		aQ = e
		goto T
	}
	bJ = g
	bK = e
	goto U
bH:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bJ = fH
	bK = fI
	goto U
bu:
	bG = 4
	c1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	fC = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	c2 = c1 << 1
	if uint32(bF) < uint32(c2) {
		goto bI
	}
	bH = bF
bJ:
	if uint32(bH) < uint32(bG) {
		goto bK
	}
	bI = bH
bL:
	Fn8635(m, Q+bG, c1, fC, bI, 8, 72)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if fD != 1 {
		goto bM
	}
	fE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn8633(m, fE, fF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	bH = c2
	goto bJ
bK:
	bI = bG
	goto bL
bM:
	fG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bI
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = fG
	m.G0 = Q + 16
	goto bH
bN:
	dg = dd
	dh = bJ
	aQ = de
	goto T
W:
	aP = 72
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = db
	dc = b + 336
	base.MemoryCopy(m, dc, b+408, aP)
	base.MemoryCopy(m, bM, dc, aP)
	dd = bM + aP
	de = c5 + 1
	df = c4 + -72
	if df != 0 {
		bL = bL + aP
		bM = dd
		c4 = df
		c5 = de
		goto bB
	}
	goto bN
bD:
	aO = Fn12723(m, 48)
	a = m.M
	if aO == 0 {
		goto br
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(aO))) = gX
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 3
	db = 1
	goto W
V:
	fP = *(*int32)(unsafe.Add(a, uint32(b)+468))
	da = fP + bN<<4
	gU = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(da))) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(da)+8)) = gV
	db = bN + 1
	goto W
bE:
	bP = c9
	goto bF
bG:
	fO = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = fO
	m.G0 = R + 16
	goto V
by:
	Fn9645(m, S)
	a = m.M
	goto s
bz:
	dm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dm {
		goto s
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dn
	if dn != 0 {
		goto s
	}
	Fn2144(m, aR)
	a = m.M
	goto s
aI:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		n = P
		o = ap
		p = as
		q = ar
		r = aq
		goto b
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		n = P
		o = ap
		p = as
		q = ar
		r = aq
		goto b
	}
	Fn2144(m, d)
	a = m.M
	n = P
	o = ap
	p = as
	q = ar
	r = aq
	goto b
bq:
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		v = T
		w = U
		x = V
		y = W
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds != 0 {
		v = T
		w = U
		x = V
		y = W
		goto f
	}
	Fn2144(m, d)
	a = m.M
	v = T
	w = U
	x = V
	y = W
	goto f
H:
	Fn2144(m, f)
	a = m.M
	goto n
aA:
	if 1073741823 < aS {
		goto n
	}
	du = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = du
	if du != 0 {
		goto n
	}
	goto H
aB:
	if 1073741823 < aT {
		s = v
		h = w
		i = x
		j = y
		goto a
	}
	dw = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		s = v
		h = w
		i = x
		j = y
		goto a
	}
	aW = v
	aX = w
	aY = x
	aZ = y
	goto m
G:
	Fn2144(m, f)
	a = m.M
	goto l
ax:
	if 1073741823 < aU {
		goto l
	}
	dy = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dy
	if dy != 0 {
		goto l
	}
	goto G
ay:
	if 1073741823 < aV {
		ad = n
		ae = o
		af = p
		ag = q
		ah = r
		goto h
	}
	dA = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		ad = n
		ae = o
		af = p
		ag = q
		ah = r
		goto h
	}
	goto az
aq:
	Fn9637(m, ac)
	a = m.M
	goto e
D:
	Fn2144(m, a0)
	a = m.M
	goto k
ar:
	if 1073741823 < a1 {
		goto k
	}
	dF = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = dF
	if dF != 0 {
		goto k
	}
	goto D
E:
	Fn2144(m, a2)
	a = m.M
	goto e
as:
	if 1073741823 < a3 {
		goto e
	}
	dH = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dH
	if dH != 0 {
		goto e
	}
	goto E
F:
	bc = dJ
	bd = dU
	be = dI
	bf = H
	bg = B
	goto u
at:
	if er == 0 {
		goto bO
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(dK) < uint32(b2) {
		goto bP
	}
bO:
	bS = b + 28
	dL = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if dM == 0 {
		goto bQ
	}
	dN = dM
	X = dL
bR:
	Fn9357(m, X+16)
	a = m.M
	dO = X + 56
	f2 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if f2 == -1 {
		goto bS
	}
	Fn9358(m, dO)
	a = m.M
bS:
	f3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if f3 != -1 {
		goto bT
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[26]))
	if f4 < f5 {
		goto bU
	}
	Fn8601(m, a5)
	a = m.M
t:
	dR = dN + -1
	if dR != 0 {
		dN = dR
		X = X + 72
		goto bR
	}
bQ:
	f6 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if f6 == 0 {
		goto bV
	}
	Fn12725(m, dL)
	a = m.M
bV:
	bc = -1
	bd = ab
	be = l
	bf = H
	bg = B
	goto u
bP:
	a6 = Fn12723(m, 10)
	a = m.M
	if a6 == 0 {
		goto bW
	}
	f7 = 0
	f8 = int32(*(*uint16)(unsafe.Add(a, _consts[57])))
	*(*uint16)(unsafe.Add(a, uint32(a6)+8)) = uint16(f8)
	g4 = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(a6))) = g4
	A = Fn12723(m, 72)
	a = m.M
	if A == 0 {
		goto bX
	}
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bT + 1
bY:
	dS = -1
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = dS
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = dK
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = b2
	*(*int64)(unsafe.Add(a, uint32(A)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = a6
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 45097156633
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(A))) = dS
	dT = 1
	d2 = 0
	d3 = bT
	d4 = dT
	d5 = A
	d6 = dT
	goto aj
bT:
	Fn9645(m, X)
	a = m.M
	goto t
bU:
	dP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dP {
		goto t
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dQ
	if dQ != 0 {
		goto t
	}
	Fn2144(m, a5)
	a = m.M
	goto t
bX:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn9637(m, ai)
	a = m.M
	goto d
z:
	Fn2144(m, a7)
	a = m.M
	goto i
ah:
	if 1073741823 < a8 {
		goto i
	}
	dZ = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = dZ
	if dZ != 0 {
		goto i
	}
	goto z
A:
	Fn2144(m, a9)
	a = m.M
	goto d
ai:
	if 1073741823 < ba {
		goto d
	}
	d1 = ba + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = d1
	if d1 != 0 {
		goto d
	}
	goto A
an:
	Fn9645(m, Y)
	a = m.M
	goto j
ao:
	eb = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eb {
		goto j
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ec
	if ec != 0 {
		goto j
	}
	Fn2144(m, bb)
	a = m.M
	goto j
}
func Fn11034(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, ew, b, ex, cc, cd, ce, ey, cf, ez, c, cg, i, O, ch, aB int32
	var bk, ci, cj, ck, cl, cm, cn, co, cp, P, bl, eA, bm, eB, eC, eD int32
	var bn, cq, cr, bo, cs, ct, cu, cv, cw, cx, bp, cy, bq, cz, eE, cA int32
	var cB, aC, aD, eF, eG, eH, eI, cC, cD, cE, cF, cG, cH, cI, br, bs int32
	var ac, ad, r, ae, Q, af, R, bt, cJ, bu, eJ, cK, cL, cM, k, S int32
	var cN, cO, cP, cQ, cR, eK, cS, cT, cU, cV, bv, cW, eL, cX, cY, cZ int32
	var c0, c1, c2, eM, c3, H, aE, c4, c5, eN, eO, bw, bx, eP, c6, ag int32
	var eQ, T, c7, eR, eS, eT, s, aF, eU, eV, y, aG, eW, by, bz, c8 int32
	var c9, U, da, db, dc, bA, dd, de, bB, df, ah, dg, bC, V, ai, bD int32
	var dh, di, aj, eX, dj, dk, dl, dm, I, aH, aI, aJ, dn, bE, do, W int32
	var ak, dp, bF, al, bG, dq, dr, am, eY, ds, dt, du, dv, aK, J, aL int32
	var aM, dw, eZ, o, z, bH, aN, l, dx, aO, e0, e1, bI, bJ, aP, aQ int32
	var aR, dy, e2, e3, dz, dA, dB, dC, aS, dD, dE, e4, dF, aT, aU, e5 int32
	var d, dG, e6, an, dH, dI, e7, dJ, e8, e9, dK, fa, dL, dM, aV, fb int32
	var fc, fd, dN, fe, bK, dO, p, dP, j, ao, aW, ap, bL, aq, q, ar int32
	var aX, aY, t, dQ, X, aZ, ff, fg, fh, dR, dS, fi, Y, K, as, x int32
	var dT, bM, fj, at, L, bN, bO, fk, dU, bP, dV, bQ, a0, au, bR, bS int32
	var dW, fl, fm, fn, u, fo, A, fp, B, fq, C, fr, D, fs, dX, ft int32
	var E, Z, av, a1, e, n, v, a2, dY, fu, a3, aa, aw, bT, ax, fv int32
	var fw, F, bU, dZ, bV, fx, fy, ab, fz, fA, fB, N, d0, fC, ay, g int32
	var w, az, a4, d1, fD, fE, d2, d3, d4, d5, d6, d7, d8, d9, a5, fF int32
	var G, ea, eb, a6, a7, a8, a9, ba, bW, bb, bc, bd, be, bf, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, f, ec, ed int32
	var ee, ef, eg, eh, bg, fG, fH, fI, fJ, b7, ei, ej, fK, ek, b8, bh int64
	var el, em, fL, fM, fN, aA, en, eo, ep, eq, er, es, bi, et, b9, ca int64
	var eu, ev, bj, cb int64
	_, _, _ = eX, eY, eZ
	h = 0
	ee = 0
	ew = m.G0
	b = ew - 80
	m.G0 = b
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+389)))
	if ex != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 80
	return
u:
	cc = 0
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+388)))
	if cd == cc {
		goto v
	}
	ce = 0
	aA = 0
	j = ce
	ao = ce
	aW = h
	ap = h
h:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+380))
	if 3 < uint32(bL) {
		e = cc
		n = aW
		v = ap
		goto b
	}
	aq = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+376))
	ar = aq - q
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+372))
	aY = aq
	t = -256
	dQ = ap
w:
	if t != 0 {
		goto x
	}
	e = aq
	n = ar
	v = dQ
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	dY = 0
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+295)))
	if fu == 1 {
		goto y
	}
	g = dY
	w = v
c:
	az = base.I32_wrap_i64(aA) | 19621248
	a4 = base.I32_wrap_i64(int64(uint64(aA) >> 32))
	if e == 0 {
		goto z
	}
	d1 = ao & base.B2i32(2 < uint32(bL))
	if g == 0 {
		goto A
	}
	if d1&base.B2i32(2 < uint32(a2)) != 0 {
		goto B
	}
	if uint32(bL) < uint32(a2) {
		goto m
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+384)))
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+292)))
	if uint32(fD) <= uint32((fE+50)&65535) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d2 + -1
	if d2 != 1 {
		goto d
	}
	Fn11041(m, e, n)
	a = m.M
d:
	if j == 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d9 + -1
	if d9 != 1 {
		goto a
	}
C:
	Fn11041(m, j, az)
	a = m.M
	goto a
D:
	Fn11121(m, c, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = Fn12723(m, 80)
	a = m.M
	if f != 0 {
		goto E
	}
	Fn11121(m, 80, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = Fn12723(m, bW)
	a = m.M
	if bf == 0 {
		goto D
	}
	if c == 0 {
		bX = a6
		bY = a7
		cb = bj
		bZ = a8
		b0 = a9
		b1 = ba
		b2 = bf
		b3 = bb
		b4 = bc
		b5 = bd
		b6 = be
		goto i
	}
	base.MemoryCopy(m, bf, i, c)
	bX = a6
	bY = a7
	cb = bj
	bZ = a8
	b0 = a9
	b1 = ba
	b2 = bf
	b3 = bb
	b4 = bc
	b5 = bd
	b6 = be
	goto i
n:
	a6 = ea
	a7 = aC
	bj = b8
	a8 = eb
	a9 = aD
	ba = by
	bW = c
	bb = o
	bc = R
	bd = aF
	be = bz
	goto j
e:
	fF = m.G0
	G = fF - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = a5
	ev = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = ev | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = ev | base.I64_extend_i32_u(G+12)
	Fn8594(m, 16778292, G+16, 19623428)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a1 = Fn12723(m, 12)
	a = m.M
	if a1 == 0 {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(a1)+8)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(a1))) = 4294967297
	e = a1
	n = 19623368
	v = as
	goto b
H:
	av = Fn12723(m, 12)
	a = m.M
	if av == 0 {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(av)+9)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(av)+8)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(av))) = 4294967297
	e = av
	n = 19623388
	v = at
	goto b
J:
	Z = Fn12723(m, 12)
	a = m.M
	if Z == 0 {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(Z)+10)) = uint8(bO)
	*(*uint8)(unsafe.Add(a, uint32(Z)+9)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(K)
	*(*int64)(unsafe.Add(a, uint32(Z))) = 4294967297
	e = Z
	n = 19623408
	v = a0
	goto b
L:
	dX = 3
	ft = m.G0
	E = ft - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = dX
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dX
	er = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = er | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = er | base.I64_extend_i32_u(E+12)
	Fn8594(m, 16778292, E+16, 19623444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn11121(m, 56, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	fr = m.G0
	D = fr - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 19778828
	fs = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(fs)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = 19761456
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn11145(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	fq = m.G0
	C = fq - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bG
	eq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = eq | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = eq | base.I64_extend_i32_u(C+12)
	Fn8594(m, 16778292, C+16, 19769284)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fp = m.G0
	B = fp - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bD
	ep = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = ep | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = ep | base.I64_extend_i32_u(B+12)
	Fn8594(m, 16778292, B+16, 19769284)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	fo = m.G0
	A = fo - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aG
	eo = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = eo | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = eo | base.I64_extend_i32_u(A+12)
	Fn8594(m, 16778292, A+16, 19766616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fm = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(fm)
	fn = m.G0
	u = fn - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(u))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 19620592
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 79
	en = 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(en)%64) | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(en)%64) | base.I64_extend_i32_u(u)
	Fn8594(m, 16780435, u+16, 19767256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	if ey == -1 {
		goto S
	}
	cf = 1
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	if ez != cf {
		goto T
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	if c != 0 {
		goto U
	}
	bX = l1
	bY = 0
	cb = ee
	bZ = h
	b0 = cf
	b1 = 4917
	b2 = 1
	b3 = h
	b4 = h
	b5 = h
	b6 = h
	goto i
S:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dI
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	if e7 != -1 {
		goto V
	}
	dJ = 0
	aA = 0
	j = dJ
	ao = dJ
	aW = h
	ap = h
	goto h
T:
	dG = 0
	e6 = m.G0
	an = e6 - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = l1 + 316
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 20089660
	dH = 19630168
	Fn9160(m, dG, an+8, dH, an+12, dH, dG, h, 19623260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cg = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if c == cg {
		a6 = l1
		a7 = O
		bj = ee
		a8 = O
		a9 = 1
		ba = 4918
		bW = cg
		bb = h
		bc = h
		bd = h
		be = h
		goto j
	}
	ch = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bk = O<<(uint(ch)%32) + aB
	ci = 2
	if c == ci {
		aC = bk
		aD = ci
		goto o
	}
	cj = 2
	ck = i + cj
	cl = c + -2
	cm = cl & 3
	if uint32(c) < 6 {
		ct = bk
		cu = cj
		cv = ck
		goto W
	}
	cn = bk
	co = 2
	cp = cl & -4
	P = ck
X:
	bl = 2
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bm = 1
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(P+bm))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(P+bl))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(P+3))))
	bn = (cn<<(uint(bl)%32)+eA<<(uint(bm)%32)+eB)<<(uint(bl)%32) + eC<<(uint(bm)%32) + eD
	cq = 4
	cr = P + cq
	bo = co << (uint(cq) % 32)
	cs = cp + -4
	if cs != 0 {
		cn = bn
		co = bo
		cp = cs
		P = cr
		goto X
	}
	if cm == 0 {
		aC = bn
		aD = bo
		goto o
	}
	ct = bn
	cu = bo
	cv = cr
W:
	cw = ct
	cx = cu
	bp = cv
	cy = cm
Y:
	bq = 1
	cz = cx << (uint(bq) % 32)
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	cA = cw<<(uint(bq)%32) + eE
	cB = cy + -1
	if cB != 0 {
		cw = cA
		cx = cz
		bp = bp + bq
		cy = cB
		goto Y
	}
	aC = cA
	aD = cz
o:
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(eF)
	eG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(eG)
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[59]))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[59]))))
	if uint32(eH) < uint32(eI) {
		goto Z
	}
	cE = O
	cF = aB
	cG = ch
	cH = 0
aa:
	cI = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i + c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	bs = cE
	ad = cF
	ae = cI
	af = cG
	bt = cH
	br = bs
	ac = ad
	r = ae
	Q = af
	R = bt
p:
	if r != 0 {
		goto ab
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cJ == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cJ + -1
	bu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bu == eJ {
		goto k
	}
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bu + cK
	cL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cL + cK
	c3 = bu
	H = cL
ac:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[59]))))
	c5 = br & 255
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[59]))))
	if uint32(c4) < uint32(eN) {
		goto ad
	}
	if aE == c5 {
		bw = ac
		bx = Q
		goto q
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(ac&255)+uint32(_consts[59]))))
	if uint32(eO) <= uint32(c4) {
		bw = ac
		bx = Q
		goto q
	}
	if 255 < uint32(H) {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(H)
	bw = aE
	bx = H
q:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ad = bw
	ae = eP
	af = bx
	ac = ad
	r = ae
	Q = af
	goto p
Z:
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(cC)
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(cD)
	cE = aB
	cF = O
	cG = cC
	cH = cD
	goto aa
ae:
	if uint32(c) <= uint32(ag) {
		goto af
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i+ag))))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[59]))))
	if uint32(eU) <= 250 {
		goto ag
	}
	by = 4919
	bz = h
ah:
	c8 = c & 3
	if uint32(c) < 4 {
		ei = 0
		dc = i
		goto ai
	}
	c9 = c & -4
	eh = 0
	U = i
aj:
	bg = 1
	fG = int64(*(*uint8)(unsafe.Add(a, uint32(U+3))))
	fH = int64(*(*uint8)(unsafe.Add(a, uint32(U+2))))
	fI = int64(*(*uint8)(unsafe.Add(a, uint32(U+1))))
	fJ = int64(*(*uint8)(unsafe.Add(a, uint32(U))))
	b7 = bg<<(uint(fG)%64) | (bg<<(uint(fH)%64) | (bg<<(uint(fI)%64) | (bg<<(uint(fJ)%64) | eh)))
	da = U + 4
	db = c9 + -4
	if db != 0 {
		c9 = db
		eh = b7
		U = da
		goto aj
	}
	if c8 == 0 {
		b8 = b7
		goto ak
	}
	ei = b7
	dc = da
ai:
	ej = ei
	bA = dc
	dd = c8
al:
	fK = int64(*(*uint8)(unsafe.Add(a, uint32(bA))))
	ek = int64(1)<<(uint(fK)%64) | ej
	de = dd + -1
	if de != 0 {
		ej = ek
		bA = bA + 1
		dd = de
		goto al
	}
	b8 = ek
ak:
	bB = 1
	df = 0
	ah = df
	dg = bB
	bC = df
	V = bB
	ai = bB
am:
	bD = bC + ah
	if uint32(c) <= uint32(bD) {
		goto P
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(i+dg))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(i+bD))))
	if uint32(dh) < uint32(di) {
		goto an
	}
	aj = bC + 1
	if uint32(di) < uint32(dh) {
		goto ao
	}
	eX = base.B2i32(aj == V)
	if aj == V {
		goto ap
	}
	dj = aj
aq:
	if aj == V {
		goto ar
	}
	dk = 0
as:
	I = ah
	aH = dj
	aI = V
	aJ = dk + ai
r:
	dn = aJ + aH
	if uint32(dn) < uint32(c) {
		ah = I
		dg = dn
		bC = aH
		V = aI
		ai = aJ
		goto am
	}
	bE = 1
	do = 0
	W = bE
	ak = do
	dp = bE
	bF = do
	al = bE
at:
	bG = bF + ak
	if uint32(c) <= uint32(bG) {
		goto O
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(i+dp))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(i+bG))))
	if uint32(dr) < uint32(dq) {
		goto au
	}
	am = bF + 1
	if uint32(dq) < uint32(dr) {
		goto av
	}
	eY = base.B2i32(am == W)
	if am == W {
		goto aw
	}
	ds = am
ax:
	if am == W {
		goto ay
	}
	dt = 0
az:
	aK = W
	J = ak
	aL = ds
	aM = dt + al
s:
	dw = aM + aL
	if uint32(dw) < uint32(c) {
		W = aK
		ak = J
		dp = dw
		bF = aL
		al = aM
		goto at
	}
	eZ = base.B2i32(uint32(J) < uint32(I))
	if uint32(J) < uint32(I) {
		goto aA
	}
	o = J
aB:
	z = c - o
	if uint32(z) < uint32(o) {
		goto aC
	}
	bH = z
aD:
	aN = 1
	if uint32(c) <= uint32(o<<(uint(aN)%32)) {
		aS = aN
		goto f
	}
	if uint32(c) < uint32(o) {
		goto N
	}
	if uint32(J) < uint32(I) {
		goto aE
	}
	l = aK
aF:
	if uint32(z) < uint32(l) {
		goto aG
	}
	if uint32(l) < uint32(o) {
		aS = aN
		goto f
	}
	if 4 <= uint32(o) {
		goto aH
	}
	aP = o
	aQ = i
	aR = i + l
aI:
	dy = 1
	if uint32(aP) <= uint32(dy) {
		dA = aP
		dB = aQ
		dC = aR
		goto aJ
	}
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if e2 != e3 {
		aS = dy
		goto f
	}
	dz = 2
	dA = aP + -2
	dB = aQ + dz
	dC = aR + dz
aJ:
	if dA != 0 {
		goto aK
	}
	ea = l
	eb = 0
	goto n
aL:
	eS = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(eS)
	eT = m.G0
	s = eT - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(s))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 19620592
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 79
	ef = 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ef)%64) | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ef)%64) | base.I64_extend_i32_u(s)
	Fn8594(m, 16780435, s+16, 19767272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(R)
	if 255 < uint32(H) {
		goto aL
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(H)
	eR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bs = aE
	ad = br
	ae = eR
	af = R
	bt = H
	br = bs
	ac = ad
	r = ae
	Q = af
	R = bt
	goto p
k:
	c6 = 255
	ag = R & c6
	if ag != Q&c6 {
		goto ae
	}
	eQ = m.G0
	T = eQ - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = b + 78
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b + 77
	c7 = 19620340
	Fn9160(m, 1, T+8, c7, T+12, c7, 0, T, 19767224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	cM = b + 16
	k = b + 24
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(r) < uint32(S) {
		goto aM
	}
	if S != 0 {
		goto aN
	}
aO:
	cY = r
	cZ = 0
aP:
	c0 = cY
	c1 = cZ
aQ:
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(cM))) = c0
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c2 == 0 {
		goto k
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c3 = c2
	H = eM
	goto ac
aN:
	cT = *(*int32)(unsafe.Add(a, uint32(k)))
	cU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cV = S + -1
	bv = cU - cT
	if uint32(cV) < uint32(bv) {
		goto aR
	}
	cW = cU
aS:
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if uint32(bv) <= uint32(cV) {
		goto aT
	}
	eL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = eL + S
aT:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cX
	cY = bv
	cZ = cX
	goto aP
aM:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = S + (r ^ -1)
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	cO = cN + r
	cP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cQ = cP - cN
	if uint32(r) < uint32(cQ) {
		goto aU
	}
	cR = cP
aV:
	*(*int32)(unsafe.Add(a, uint32(k))) = cR
	if uint32(cQ) <= uint32(r) {
		goto aO
	}
	eK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cS = eK + r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cS + 1
	c0 = cS
	c1 = cO
	goto aQ
aU:
	cR = cO + 1
	goto aV
aR:
	cW = cT + S
	goto aS
ag:
	aG = Q & 255
	if uint32(c) <= uint32(aG) {
		goto Q
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(i+aG))))
	by = 4920
	bz = aF<<16 | eW<<24 | aG<<8 | ag
	goto ah
af:
	eV = m.G0
	y = eV - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ag
	eg = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = eg | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = eg | base.I64_extend_i32_u(y+12)
	Fn8594(m, 16778292, y+16, 19766600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	dm = 1
	I = ai
	aH = 0
	aI = dm
	aJ = ai + dm
	goto r
ao:
	dl = aj + ai
	I = ah
	aH = 0
	aI = dl - ah
	aJ = dl
	goto r
ap:
	dj = 0
	goto aq
ar:
	dk = V
	goto as
au:
	dv = 1
	aK = dv
	J = al
	aL = 0
	aM = al + dv
	goto s
av:
	du = am + al
	aK = du - ak
	J = ak
	aL = 0
	aM = du
	goto s
aw:
	ds = 0
	goto ax
ay:
	dt = W
	goto az
aA:
	o = I
	goto aB
aC:
	bH = o
	goto aD
aG:
	aT = 0
	aU = 19761472
	e5 = m.G0
	d = e5 - 32
	m.G0 = d
	if uint32(z) < uint32(aT) {
		goto aW
	}
	if uint32(z) < uint32(l) {
		goto aX
	}
	bh = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aT) <= uint32(l) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bh | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bh | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	e4 = base.B2i32(dD != dE)
	if dD != dE {
		goto aZ
	}
	dF = l
a0:
	ea = dF
	eb = e4
	goto n
f:
	a6 = bH
	a7 = aC
	bj = b8
	a8 = aS
	a9 = aD
	ba = by
	bW = c
	bb = o
	bc = R
	bd = aF
	be = bz
	goto j
aE:
	l = aI
	goto aF
aH:
	dx = o
	aO = i
a1:
	e0 = *(*int32)(unsafe.Add(a, uint32(aO+l)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if e0 != e1 {
		aS = aN
		goto f
	}
	bI = aO + 4
	bJ = dx + -4
	if 3 < uint32(bJ) {
		dx = bJ
		aO = bI
		goto a1
	}
	aP = bJ
	aQ = bI
	aR = bI + l
	goto aI
aZ:
	dF = bH
	goto a0
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bh | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bh | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	em = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = em | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = em | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	el = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = el | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = el | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	Fn11040(m, b+24, l1+324)
	a = m.M
	dK = base.B2i32(uint32(e8) < 17) & base.B2i32(1 < uint32(e9))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fa == -1 {
		aA = 0
		j = dI
		ao = dK
		aW = h
		ap = h
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fb = *(*int32)(unsafe.Add(a, uint32(aV)+36))
	fc = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	fd = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	fL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fM = *(*int64)(unsafe.Add(a, uint32(b)+40))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	p = Fn12723(m, 56)
	a = m.M
	if p == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = fL
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = dN
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = fe
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = bK
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = aV
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = fM
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = dL
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dO
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fN
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	if bK != 0 {
		goto a2
	}
	dP = 0
a3:
	aA = base.I64_extend_i32_u(fd<<2+dP+fb+(fc+dO)*12+dM<<3) << 32
	j = p
	ao = dK
	aW = dM
	ap = bK
	goto h
a2:
	dP = dN
	goto a3
g:
	if uint32(K) <= 127 {
		goto a4
	}
	e = aq
	n = ar
	v = X
	goto b
a5:
	Y = t + 258
	K = t + 257
	goto g
a6:
	Y = aY | 1
	K = t + 256
	goto g
a7:
	Y = aY | 3
	K = t + 258
	goto g
a8:
	Y = dS
	K = t + 259
	goto g
x:
	X = ar + t
	if X == -256 {
		goto l
	}
	aZ = aX + t
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+256))))
	if ff != 0 {
		goto a6
	}
	if X == -257 {
		goto l
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+257))))
	if fg != 0 {
		goto a5
	}
	if X == -258 {
		goto l
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+258))))
	if fh != 0 {
		goto a7
	}
	if X != -259 {
		goto a9
	}
l:
	a5 = q
	goto e
a9:
	dR = 4
	dS = aY + dR
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+259))))
	if fi == 0 {
		aY = dS
		t = t + dR
		dQ = X
		goto w
	}
	goto a8
a4:
	if uint32(q) < uint32(Y) {
		goto ba
	}
	as = q
bb:
	x = Y
bc:
	if x == 256 {
		goto G
	}
	if as == x {
		a5 = as
		goto e
	}
	dT = 1
	bM = x + dT
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aX+x))))
	if fj != dT {
		x = bM
		goto bc
	}
	if 127 < uint32(x) {
		e = aq
		n = ar
		v = as
		goto b
	}
	ed = 0
	if uint32(q) < uint32(bM) {
		goto bd
	}
	at = q
be:
	L = x + ed
bf:
	if L == 255 {
		goto H
	}
	if ed-at+L == -1 {
		a5 = at
		goto e
	}
	bN = 1
	bO = L + bN
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aX+L+bN))))
	if fk != bN {
		L = bO
		goto bf
	}
	dU = 0
	if uint32(bO) <= 127 {
		goto bg
	}
	e = dU
	n = ar
	v = at
	goto b
ba:
	as = Y
	goto bb
bd:
	at = bM
	goto be
bg:
	bP = L + 2
	if uint32(bP) < uint32(q) {
		goto bh
	}
	dV = bP
bi:
	bQ = L + 2
	if uint32(q) < uint32(bQ) {
		goto bj
	}
	a0 = q
bk:
	au = bQ
	bR = bP + aX
bl:
	if au == 256 {
		goto J
	}
	if dV == au {
		a5 = a0
		goto e
	}
	bS = 1
	dW = au + bS
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if fl != bS {
		au = dW
		bR = bR + bS
		goto bl
	}
	if uint32(au) <= 127 {
		goto L
	}
	e = dU
	n = dW
	v = a0
	goto b
bh:
	dV = q
	goto bi
bj:
	a0 = bQ
	goto bk
K:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	if 3 < uint32(a2) {
		g = dY
		w = v
		goto c
	}
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(a3)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(a3)
	aa = a3
	aw = a3
bm:
	bT = l1 + 256 + int32(uint32(aw&128)>>3)
	es = *(*int64)(unsafe.Add(a, uint32(bT)))
	bi = *(*int64)(unsafe.Add(a, uint32(bT+8)))
	ax = aw & 127
	if ax&64 == 0 {
		goto bn
	}
	b9 = int64(uint64(bi) >> (uint(base.I64_extend_i32_u(ax+-64)) % 64))
	ca = 0
t:
	*(*int64)(unsafe.Add(a, uint32(b))) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ca
	fv = *(*int32)(unsafe.Add(a, uint32(b)))
	if fv&1 == 0 {
		bU = aa
		goto bo
	}
	if 2 < uint32(aa) {
		goto bp
	}
	*(*uint8)(unsafe.Add(a, uint32(b+24+aa))) = uint8(aw)
	bU = aa + 1
bo:
	dZ = 255
	bV = aw&dZ + 1
	if bV&dZ == bV {
		aa = bU
		aw = bV
		goto bm
	}
	switch bU {
	case 0:
		g = 0
		w = bT
		goto c
	case 1:
		goto bq
	case 2:
		goto br
	case 3:
		goto bs
	default:
	}
	Fn8594(m, 19779544, 81, 19623336)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	if ax == 0 {
		b9 = es
		ca = bi
		goto t
	}
	et = base.I64_extend_i32_u(ax)
	b9 = bi<<(uint(base.I64_extend_i32_u(64-ax))%64) | int64(uint64(es)>>(uint(et)%64))
	ca = int64(uint64(bi) >> (uint(et) % 64))
	goto t
bp:
	fw = m.G0
	F = fw - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aa
	eu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = eu | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = eu | base.I64_extend_i32_u(F+12)
	Fn8594(m, 16778292, F+16, 19623352)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn11121(m, 268, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn11121(m, 268, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d0))))
	ay = Fn12723(m, 12)
	a = m.M
	if ay == 0 {
		goto bt
	}
	*(*uint8)(unsafe.Add(a, uint32(ay)+9)) = uint8(fC)
	*(*uint8)(unsafe.Add(a, uint32(ay)+8)) = uint8(d0)
	*(*int64)(unsafe.Add(a, uint32(ay))) = 4294967297
	g = ay
	w = 19623276
	goto c
bs:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	N = Fn12723(m, 268)
	a = m.M
	if N == 0 {
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(N))) = 4294967297
	base.MemoryCopy(m, N+8, l1, int32(256))
	*(*uint8)(unsafe.Add(a, uint32(N)+266)) = uint8(fz)
	*(*uint8)(unsafe.Add(a, uint32(N)+265)) = uint8(fA)
	*(*uint8)(unsafe.Add(a, uint32(N)+264)) = uint8(fB)
	g = N
	w = 19623316
	goto c
br:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	ab = Fn12723(m, 268)
	a = m.M
	if ab == 0 {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(ab))) = 4294967297
	base.MemoryCopy(m, ab+8, l1, int32(256))
	*(*uint8)(unsafe.Add(a, uint32(ab)+265)) = uint8(fx)
	*(*uint8)(unsafe.Add(a, uint32(ab)+264)) = uint8(fy)
	g = ab
	w = 19623296
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d8 + -1
	if d8 != 1 {
		goto d
	}
	Fn11041(m, g, w)
	a = m.M
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d6 + -1
	if d6 != 1 {
		goto bw
	}
	Fn11041(m, g, w)
	a = m.M
bw:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d7 + -1
	if d7 != 1 {
		goto a
	}
	Fn11041(m, e, n)
	a = m.M
	goto a
A:
	if d1 != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto d
z:
	if g == 0 {
		goto by
	}
	if ao&base.B2i32(2 < uint32(a2)) != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
bA:
	if j == 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d3 + -1
	if d3 != 1 {
		goto a
	}
	goto C
bz:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d4 + -1
	if d4 != 1 {
		goto a
	}
	Fn11041(m, g, w)
	a = m.M
	goto a
by:
	if cd == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
		*(*int32)(unsafe.Add(a, uint32(l0))) = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto bA
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d5 + -1
	if d5 != 1 {
		goto a
	}
	Fn11041(m, e, n)
	a = m.M
	goto a
E:
	ec = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+9)) = uint16(ec)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = b2
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = b1
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = b0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bY
	*(*uint8)(unsafe.Add(a, uint32(f)+41)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(b5)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = b6
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 4921
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b3
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cb
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bX
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bZ)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 19623240
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*uint8)(unsafe.Add(a, uint32(f+11))) = uint8(ec)
	goto a
}
func Fn11086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var iF, b, e9, fa, cD, cE, fb, bc, at, V, bd, fc, be, fd, u, au int32
	var fe, av, ff, cF, fg, fh, cG, fi, fj, aw, fk, fl, fm, w, fn, cH int32
	var fo, fp, bf, fq, fr, fs, bg, bh, iG, bi, bj, cI, bk, ft, iH, fu int32
	var fv, s, n, iI, ax, iJ, iK, fw, iL, cJ, x, cK, fx, fy, iM, ay int32
	var iN, iO, fz, iP, cL, fA, az, cM, cN, fB, iQ, r, fC, cO, bl, iR int32
	var aA, cP, iS, cQ, iT, aB, cR, cS, fD, fE, iU, iV, iW, iX, iY, iZ int32
	var i0, fF, bm, cT, aC, g, bn, y, ah, ai, aD, j, aE, bo, cU, z int32
	var aF, bp, A, W, bq, X, aj, br, ak, aG, aH, aI, o, Y, aJ, k int32
	var Z, i1, fG, cV, fH, fI, cW, i2, i3, aK, i4, fJ, bs, i5, fK, cX int32
	var fL, i6, aL, i7, bt, cY, fM, fN, i8, cZ, i9, ja, fO, aM, jb, bu int32
	var jc, fP, c0, fQ, jd, aN, je, bv, c1, fR, fS, jf, c2, jg, jh, fT int32
	var fU, c3, ji, jj, aO, bw, jk, fV, c4, fW, jl, aP, jm, bx, c5, fX int32
	var fY, jn, c6, jo, jp, fZ, jq, B, jr, C, aQ, t, f0, f1, by, aa int32
	var c7, bz, c8, f2, f3, al, c9, da, db, f4, js, D, dc, dd, f5, de int32
	var df, dg, f6, f7, f8, jt, E, bA, dh, bB, di, aR, ju, F, f9, aS int32
	var bC, dj, jv, G, ga, gb, jw, gc, dk, bD, dl, dm, dn, do, dp, gd int32
	var dq, bE, dr, ds, ge, gf, jx, H, gg, jy, gh, dt, du, ab, bF, dv int32
	var ac, dw, dx, bG, dy, am, aT, dz, bH, aU, bI, an, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, bJ, dN, bK, aV, gi, dO, aW int32
	var gj, gk, aX, dP, dQ, bL, gl, dR, gm, gn, bM, dS, gp, gq, gr, jz int32
	var dT, gs, gt, dU, gu, jA, I, jB, J, jC, K, gv, jD, dV, dW, jE int32
	var dX, dY, dZ, gw, gx, gy, d0, d1, d2, gz, ad, d3, jF, jG, d4, bN int32
	var gA, jH, jI, jJ, d5, gB, jK, jL, bO, ae, d6, d7, jM, gC, d8, gD int32
	var gE, gF, bP, jN, d9, gG, gH, jO, ea, gI, jP, gJ, gK, eb, gL, gM int32
	var jQ, jR, ec, gN, gO, jS, aY, gP, bQ, jT, L, jU, N, gQ, ed, gR int32
	var bR, gS, ee, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, bS int32
	var jV, bT, af, ef, eg, jW, hl, eh, hm, hn, ho, bU, jX, ei, hp, hq int32
	var jY, ej, hr, jZ, hs, ht, ek, hu, hv, j0, j1, el, hw, hx, j2, em int32
	var en, eo, bV, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, bW int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, bX int32
	var eQ, eR, bY, j3, bZ, ag, eS, eT, j4, hy, eU, hz, hA, hB, b0, j5 int32
	var eV, hC, hD, j6, eW, hE, j7, hF, hG, eX, hH, hI, j8, j9, eY, hJ int32
	var hK, ka, eZ, hL, b1, b2, aZ, b3, a0, ao, b4, a1, b5, a2, ap, a3 int32
	var b6, b7, b8, b9, ca, cb, a4, a5, a6, a7, a8, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, hM, kb, hN, a9, v, ba, e0, e1, p, q, cm int32
	var hO, aq, e2, hP, bb, l, h, kc, ar, cn, co, kd, c, ke, O, cp int32
	var kf, d, kg, cq, hQ, e3, kh, hR, as, ki, cr, hS, e4, kj, hT, kk int32
	var P, kl, Q, cs, km, e, ct, cu, kn, f, hU, e5, ko, e6, kp, e7 int32
	var kq, e8, kr, cv, i, ks, cw, hV, hW, hX, hY, kt, cx, hZ, h0, h1 int32
	var h2, ku, cy, h3, h4, h5, h6, h7, kv, R, kw, S, kx, T, ky, U int32
	var h8, h9, ia, kz, ib, kA, ic, id, ie, ig, ih, ii, ij, ik, il, im int64
	var in, io, ip, cz, iq, ir, is, cA, it, iu, iv, iw, cB, ix, iy, cC int64
	var iz, iA, iB, iC, iD, iE int64
	iF = m.G0
	b = iF - 640
	m.G0 = b
	e9 = l2 + 72
	fa = 255
	base.MemoryCopy(m, b+9, e9, fa)
	cD = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+327)))
	if l1&fa != 0 {
		bc = cD
		goto F
	}
	if cD < 0 {
		goto G
	}
	fb = cD << 1
	if uint32(fb) < 4 {
		goto H
	}
	bc = fb + -4
F:
	at = 32 - base.I32_clz(cE)
	V = bc << (uint(at) % 32)
	bd = int32(1) << (uint(at) % 32)
	if uint32(V) < uint32(bd) {
		goto I
	}
	fc = V - bd
	if 2147483646 < uint32(fc) {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+340))
	if l1&255 != 0 {
		goto K
	}
	if be == 0 {
		goto L
	}
	fd = be + -1
	if fd < 0 {
		goto M
	}
	u = fd << 1
N:
	if 1073741823 < uint32(V) {
		goto a
	}
	au = V << 2
	if 2147483645 <= uint32(au) {
		goto a
	}
	if au != 0 {
		goto O
	}
	av = 4
	ff = 0
P:
	if uint32(V) < 2 {
		fg = av
		goto Q
	}
	cF = au + -4
	if cF == 0 {
		goto R
	}
	base.MemoryFill(m, av, int32(0), cF)
R:
	fg = cF + av
Q:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	if 178956971 <= uint32(u) {
		goto a
	}
	cG = u * 12
	if cG != 0 {
		goto S
	}
	fj = fh
	aw = 4
T:
	if uint32(u) < 2 {
		goto U
	}
	fk = u + -1
	fl = 3
	fm = fk & fl
	if uint32(u+-2) < uint32(fl) {
		fp = aw
		goto V
	}
	w = aw
	fn = fk & -4
W:
	h8 = 17179869184
	*(*int64)(unsafe.Add(a, uint32(w))) = h8
	h9 = 4
	*(*int64)(unsafe.Add(a, uint32(w+40))) = h9
	ia = 0
	*(*int64)(unsafe.Add(a, uint32(w+32))) = ia
	*(*int64)(unsafe.Add(a, uint32(w+24))) = h8
	*(*int64)(unsafe.Add(a, uint32(w+16))) = h9
	*(*int64)(unsafe.Add(a, uint32(w+8))) = ia
	cH = w + 48
	fo = fn + -4
	if fo != 0 {
		w = cH
		fn = fo
		goto W
	}
	if fm == 0 {
		bg = cH
		goto j
	}
	fp = cH
V:
	bf = fp
	fq = fm
X:
	*(*int64)(unsafe.Add(a, uint32(bf))) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(bf+8))) = 0
	fr = bf + 12
	fs = fq + -1
	if fs != 0 {
		bf = fr
		fq = fs
		goto X
	}
	bg = fr
j:
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bg))) = 17179869184
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	if bh != 0 {
		goto Z
	}
	cI = 4
k:
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	if bk == 0 {
		ib = 0
		goto aa
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ft + 1
	if ft < 0 {
		goto ab
	}
	kz = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	ib = kz
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bc
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+352)))
	*(*uint8)(unsafe.Add(a, uint32(b)+608)) = uint8(iH)
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cE + 1
	kA = *(*int64)(unsafe.Add(a, uint32(l2)+328))
	fu = b + 328
	fv = 255
	base.MemoryCopy(m, fu, b+9, fv)
	ic = 0
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kA
	*(*uint8)(unsafe.Add(a, uint32(b)+583)) = uint8(cE)
	switch l1 & fv {
	default:
	case 1:
		goto ac
	case 2:
		goto ad
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 1073741823 < uint32(s) {
		goto a
	}
	n = s << 2
	if 2147483645 <= uint32(n) {
		goto a
	}
	if n != 0 {
		goto ae
	}
	x = 4
af:
	if uint32(s) < 2 {
		goto ag
	}
	cK = n + -4
	if cK == 0 {
		goto ah
	}
	base.MemoryFill(m, x, int32(0), cK)
ah:
	fx = cK + x
ai:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(fx))) = fy
	if n != 0 {
		goto aj
	}
	fA = fy
	az = 4
ak:
	if uint32(s) < 2 {
		cN = az
		goto al
	}
	cM = n + -4
	if cM == 0 {
		goto am
	}
	base.MemoryFill(m, az, int32(0), cM)
am:
	cN = cM + az
al:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(cN))) = fB
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+316))
	r = iQ
	fC = cN
	cO = base.B2i32(fA == fB)
	bl = az
an:
	if r <= -1 {
		goto a
	}
	if r != 0 {
		goto ao
	}
	cR = 1
ap:
	if s == 0 {
		hN = l0
		a9 = l2
		v = b
		ba = r
		e0 = r
		e1 = at
		p = bd
		q = s
		cm = x
		hO = cO
		aq = bl
		e2 = cR
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(l2)+344))
	fE = fD << 2
	iU = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	iV = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	iW = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	iX = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	iY = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	i0 = *(*int32)(unsafe.Add(a, uint32(l2)+348))
	fF = 0
	bm = l0
	cT = l1
	aC = l2
	g = b
	bn = e9
	y = r
	ah = iZ
	ai = at
	aD = bd
	j = fF
	aE = s
	bo = iX
	cU = fC
	z = cS
	aF = iY
	bp = iW
	A = fu
	W = x
	bq = cO
	X = bl
	aj = cR
	br = cS + s*20
	ak = fD
	aG = bl + fE
	aH = x + fE
	aI = b + 329
	o = iU
	Y = iV
	aJ = i0
	k = fF
	Z = cS
aq:
	if k == aE {
		goto ar
	}
	if uint32(k) < 2 {
		goto as
	}
	i1 = base.B2i32(k == ak)
	if k == ak {
		goto at
	}
	if k != aJ {
		goto au
	}
at:
	if i1 == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = j
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
aw:
	jj = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if jj == 0 {
		goto ax
	}
	aO = g + 264
	bw = *(*int32)(unsafe.Add(a, uint32(z+k*20)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(aO)+60))
	fV = int32(uint32(j) >> (uint(jk) % 32))
	if uint32(fV) < 2 {
		goto ay
	}
	if bw == 0 {
		goto az
	}
	c4 = fV + -2
	fW = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if uint32(fW) <= uint32(c4) {
		goto aA
	}
	jl = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	aP = jl + c4*12
	jm = *(*int32)(unsafe.Add(a, uint32(aO)+36))
	bx = bw
	c5 = jm + 4
aB:
	if uint32(o) <= uint32(bx) {
		fZ = bx
		goto m
	}
	fX = Y + bx<<3
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(fX)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(aP)))
	if c6 != jo {
		goto aC
	}
	Fn11028(m, aP)
	a = m.M
aC:
	jp = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	*(*int32)(unsafe.Add(a, uint32(jp+c6<<2))) = jn
	*(*int32)(unsafe.Add(a, uint32(aO)+36)) = c5
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = c6 + 1
	if fY != 0 {
		bx = fY
		c5 = c5 + 4
		goto aB
	}
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+268))
	t = *(*int32)(unsafe.Add(a, uint32(g)+272))
	f0 = *(*int32)(unsafe.Add(a, uint32(z+k*20)))
	if f0 == 0 {
		goto aD
	}
	f1 = 0
	by = cT
	aa = f1
	c7 = f1
	bz = f0
aE:
	if uint32(ah) <= uint32(bz) {
		goto aF
	}
	c8 = aF + bz*9
	f2 = *(*int32)(unsafe.Add(a, uint32(c8)+5))
	f3 = *(*int32)(unsafe.Add(a, uint32(c8)+1))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if uint32(aa) < uint32(al) {
		goto aG
	}
	bA = by
	dh = c7
	bB = aa
n:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(A+al))))
	if dh&1 == 0 {
		goto aH
	}
	if bA&255 == di {
		aS = bA
		goto o
	}
aH:
	aR = j + di
	if f3 == 1 {
		goto aI
	}
	if uint32(aR) < uint32(t) {
		f9 = f3
		goto p
	}
	ju = m.G0
	F = ju - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aR
	ii = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = ii | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = ii | base.I64_extend_i32_u(F+12)
	Fn8594(m, 16778292, F+16, 19620876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	ky = m.G0
	U = ky - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = e5
	iE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = iE | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = iE | base.I64_extend_i32_u(U+12)
	Fn8594(m, 16778292, U+16, 19621816)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	kx = m.G0
	T = kx - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = e6
	iD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = iD | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = iD | base.I64_extend_i32_u(T+12)
	Fn8594(m, 16778292, T+16, 19621832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	kw = m.G0
	S = kw - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = e7
	iC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = iC | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = iC | base.I64_extend_i32_u(S+12)
	Fn8594(m, 16778292, S+16, 19621848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	kv = m.G0
	R = kv - 32
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = e8
	iB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = iB | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = iB | base.I64_extend_i32_u(R+12)
	Fn8594(m, 16778292, R+16, 19621864)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = h7 + 640
	return
d:
	ks = *(*int32)(unsafe.Add(a, uint32(i)+264))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if uint32(ks) <= uint32(cw) {
		goto aN
	}
	hV = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if cw != 0 {
		goto aO
	}
	Fn12726(m, hV)
	a = m.M
	hY = 4
aP:
	*(*int32)(unsafe.Add(a, uint32(i)+264)) = cw
	*(*int32)(unsafe.Add(a, uint32(i)+268)) = hY
aN:
	kt = *(*int32)(unsafe.Add(a, uint32(i)+288))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+296))
	if uint32(kt) <= uint32(cx) {
		goto aQ
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(i)+292))
	if cx != 0 {
		goto aR
	}
	Fn12726(m, hZ)
	a = m.M
	h2 = 4
aS:
	*(*int32)(unsafe.Add(a, uint32(i)+288)) = cx
	*(*int32)(unsafe.Add(a, uint32(i)+292)) = h2
aQ:
	ku = *(*int32)(unsafe.Add(a, uint32(i)+276))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+284))
	if uint32(ku) <= uint32(cy) {
		goto aT
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(i)+280))
	if cy != 0 {
		goto aU
	}
	Fn12726(m, h3)
	a = m.M
	h6 = 4
aV:
	*(*int32)(unsafe.Add(a, uint32(i)+276)) = cy
	*(*int32)(unsafe.Add(a, uint32(i)+280)) = h6
aT:
	base.MemoryCopy(m, cv+4, i+264, int32(348))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	h7 = i
	goto q
l:
	if e0 == 0 {
		goto r
	}
	hP = int32(4) << (uint(e1) % 32)
	bb = 0
aW:
	if bb == ba {
		goto aX
	}
	l = bb << (uint(e1) % 32)
	h = *(*int32)(unsafe.Add(a, uint32(v)+272))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(e2+bb))))
	if kc != 0 {
		goto aY
	}
	if uint32(h) < uint32(l) {
		goto aZ
	}
	ar = h - l
	if uint32(p) <= uint32(ar) {
		goto a0
	}
	cn = 0
	co = 19621912
	kd = m.G0
	c = kd - 32
	m.G0 = c
	if uint32(ar) < uint32(cn) {
		goto a1
	}
	if uint32(ar) < uint32(p) {
		goto a2
	}
	cz = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(cn) <= uint32(p) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cz | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cz | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	kb = *(*int32)(unsafe.Add(a, uint32(ao)+316))
	hN = aZ
	a9 = a0
	v = ao
	ba = a1
	e0 = kb
	e1 = a2
	p = ap
	q = a3
	cm = a4
	hO = a5
	aq = a6
	e2 = a7
	goto l
a:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn8571(m, 4, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn8571(m, 4, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn8571(m, 4, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn11087(m, 1, l2, b+264)
	a = m.M
	cv = l0
	i = b
	goto d
ac:
	Fn11087(m, 0, l2, b+264)
	a = m.M
	cv = l0
	i = b
	goto d
ab:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn8672(m, 19631636, 43, 19621752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8672(m, 19631636, 43, 19621768)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8672(m, 19631636, 43, 19621800)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8672(m, 19631636, 43, 19621720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8672(m, 19631636, 43, 19621736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 2147483646
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_extend_i32_u(fc)
	h7 = b
	goto q
K:
	if be != 0 {
		u = be + -1
		goto N
	}
	Fn8672(m, 19631636, 43, 19621784)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if u == 0 {
		goto Y
	}
	bg = aw
	goto j
a8:
	Fn8571(m, 4, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn8571(m, 4, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	fe = Fn12723(m, au)
	a = m.M
	if fe == 0 {
		goto a9
	}
	av = fe
	ff = V
	goto P
S:
	fi = Fn12723(m, cG)
	a = m.M
	if fi == 0 {
		goto a8
	}
	fj = u
	aw = fi
	goto T
Z:
	iG = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	bi = bh << 2
	bj = Fn12723(m, bi)
	a = m.M
	if bj == 0 {
		goto a7
	}
	if bi == 0 {
		cI = bj
		goto k
	}
	base.MemoryCopy(m, bj, iG, bi)
	cI = bj
	goto k
ae:
	iI = m.G0
	ax = iI - 16
	m.G0 = ax
	if 4 <= uint32(n) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = 0
	iJ = Fn12730(m, ax+12, 4, n)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if iJ != 0 {
		goto bb
	}
	fw = iK
bc:
	cJ = fw
bd:
	m.G0 = ax + 16
	if cJ == 0 {
		goto a6
	}
	x = cJ
	goto af
ba:
	iL = Fn12722(m, n)
	a = m.M
	cJ = iL
	goto bd
bb:
	fw = 0
	goto bc
ag:
	if s != 0 {
		fx = x
		goto ai
	}
	r = bc
	fC = x
	cO = 1
	bl = 4
	goto an
aj:
	iM = m.G0
	ay = iM - 16
	m.G0 = ay
	if 4 <= uint32(n) {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = 0
	iN = Fn12730(m, ay+12, 4, n)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if iN != 0 {
		goto bf
	}
	fz = iO
bg:
	cL = fz
bh:
	m.G0 = ay + 16
	if cL == 0 {
		goto a5
	}
	fA = s
	az = cL
	goto ak
be:
	iP = Fn12722(m, n)
	a = m.M
	cL = iP
	goto bh
bf:
	fz = 0
	goto bg
bi:
	Fn8571(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	iR = m.G0
	aA = iR - 16
	m.G0 = aA
	if 1 <= uint32(r) {
		goto bj
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = cP
	iS = Fn12730(m, aA+12, 4, r)
	a = m.M
	if iS != 0 {
		aB = cP
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if cQ == 0 {
		aB = cP
		goto e
	}
	if r == 0 {
		goto bk
	}
	base.MemoryFill(m, cQ, int32(0), r)
bk:
	aB = cQ
e:
	m.G0 = aA + 16
	if aB == 0 {
		goto bi
	}
	cR = aB
	goto ap
bj:
	iT = Fn12727(m, r, 1)
	a = m.M
	aB = iT
	goto e
b:
	hM = ck + 20
	if hM == a8 {
		goto a4
	}
	bm = aZ
	cT = b3
	aC = a0
	g = ao
	bn = b4
	y = a1
	ah = b5
	ai = a2
	aD = ap
	j = cl + ap
	aE = a3
	bo = b6
	cU = b7
	z = b8
	aF = b9
	bp = ca
	A = cb
	W = a4
	bq = a5
	X = a6
	aj = a7
	br = a8
	ak = cc
	aG = cd
	aH = ce
	aI = cf
	o = cg
	Y = ch
	aJ = ci
	k = cj + 1
	Z = hM
	goto aq
c:
	aZ = bm
	b3 = b1
	a0 = aC
	ao = g
	b4 = bn
	a1 = y
	b5 = ah
	a2 = ai
	ap = aD
	a3 = aE
	b6 = bo
	b7 = b2
	b8 = z
	b9 = aF
	ca = bp
	cb = A
	a4 = W
	a5 = bq
	a6 = X
	a7 = aj
	a8 = br
	cc = ak
	cd = aG
	ce = aH
	cf = aI
	cg = o
	ch = Y
	ci = aJ
	cj = k
	ck = Z
	cl = j
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(g)+624)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+620)) = Z
	gg = *(*int32)(unsafe.Add(a, uint32(z+k*20)))
	*(*int32)(unsafe.Add(a, uint32(g)+636)) = g + 616
	*(*int32)(unsafe.Add(a, uint32(g)+632)) = g + 612
	*(*int32)(unsafe.Add(a, uint32(g)+628)) = g + 264
	if gg != 0 {
		goto bl
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+328)))
	gR = bm
	bR = jy
	gS = aC
	ee = g
	gT = bn
	gU = y
	gV = ah
	gW = 1
	gX = ai
	gY = 0
	gZ = aD
	g0 = aE
	g1 = bo
	g2 = z
	g3 = aF
	g4 = bp
	g5 = A
	g6 = W
	g7 = bq
	g8 = X
	g9 = aj
	ha = br
	hb = ak
	hc = aG
	hd = aH
	he = aI
	hf = o
	hg = Y
	hh = aJ
	hi = k
	hj = Z
	hk = cV
bm:
	bS = ee + 620
	jV = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(jV)+12))
	if bT != 0 {
		goto bn
	}
	hv = 0
bo:
	j0 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	el = j1 + bR&255
	hw = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+8))
	if uint32(hx) <= uint32(el) {
		goto bp
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	*(*int32)(unsafe.Add(a, uint32(j2+el<<2))) = hv
	em = gR
	en = bR
	eo = gS
	bV = ee
	ep = gT
	eq = gU
	er = gV
	es = gW
	et = gX
	eu = gZ
	ev = g0
	ew = g1
	ex = bR
	ey = g2
	ez = g3
	eA = g4
	bW = g5
	eB = g6
	eC = g7
	eD = g8
	eE = g9
	eF = ha
	eG = hb
	eH = hc
	eI = hd
	eJ = he
	eK = hf
	eL = hg
	eM = hh
	eN = hi
	eO = hj
	eP = hk
bq:
	if es == 256 {
		aZ = em
		b3 = en
		a0 = eo
		ao = bV
		b4 = ep
		a1 = eq
		b5 = er
		a2 = et
		ap = eu
		a3 = ev
		b6 = ew
		b7 = ex
		b8 = ey
		b9 = ez
		ca = eA
		cb = bW
		a4 = eB
		a5 = eC
		a6 = eD
		a7 = eE
		a8 = eF
		cc = eG
		cd = eH
		ce = eI
		cf = eJ
		cg = eK
		ch = eL
		ci = eM
		cj = eN
		ck = eO
		cl = eP
		goto b
	}
	bX = es
	eQ = ex
br:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bW+bX))))
	if eQ&255 == eR {
		eZ = eQ
		goto bs
	}
	bY = bV + 620
	j3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(j3)+12))
	if bZ != 0 {
		goto bt
	}
	hI = 0
bu:
	j8 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	eY = j9 + eR&255
	hJ = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+8))
	if uint32(hK) <= uint32(eY) {
		goto bv
	}
	ka = *(*int32)(unsafe.Add(a, uint32(hJ)+4))
	*(*int32)(unsafe.Add(a, uint32(ka+eY<<2))) = hI
	eZ = eR
bs:
	hL = bX + 1
	if hL == 256 {
		aZ = em
		b3 = en
		a0 = eo
		ao = bV
		b4 = ep
		a1 = eq
		b5 = er
		a2 = et
		ap = eu
		a3 = ev
		b6 = ew
		b7 = eZ
		b8 = ey
		b9 = ez
		ca = eA
		cb = bW
		a4 = eB
		a5 = eC
		a6 = eD
		a7 = eE
		a8 = eF
		cc = eG
		cd = eH
		ce = eI
		cf = eJ
		cg = eK
		ch = eL
		ci = eM
		cj = eN
		ck = eO
		cl = eP
		goto b
	}
	bX = hL
	eQ = eZ
	goto br
bw:
	jr = m.G0
	C = jr - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = c3
	ie = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = ie | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = ie | base.I64_extend_i32_u(C+12)
	Fn8594(m, 16778292, C+16, 19622008)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	jq = m.G0
	B = jq - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cW
	id = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = id | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = id | base.I64_extend_i32_u(B+12)
	Fn8594(m, 16778292, B+16, 19621992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8672(m, 19631636, 43, 19621268)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	fU = k << 2
	*(*int32)(unsafe.Add(a, uint32(W+fU))) = 0
	*(*int32)(unsafe.Add(a, uint32(X+fU))) = j
	c3 = int32(uint32(j) >> (uint(ai) % 32))
	if uint32(y) <= uint32(c3) {
		goto bw
	}
	ji = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+c3))) = uint8(ji)
	goto aw
au:
	*(*int32)(unsafe.Add(a, uint32(g)+612)) = j
	cV = j + aD
	*(*int32)(unsafe.Add(a, uint32(g)+616)) = cV
	fH = k << 2
	*(*int32)(unsafe.Add(a, uint32(W+fH))) = j
	fI = *(*int32)(unsafe.Add(a, uint32(g)+616))
	*(*int32)(unsafe.Add(a, uint32(X+fH))) = fI
	cW = int32(uint32(fI) >> (uint(ai) % 32))
	if uint32(y) <= uint32(cW) {
		goto bx
	}
	i2 = 1
	*(*uint8)(unsafe.Add(a, uint32(aj+cW))) = uint8(i2)
	i3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if i3 == 0 {
		goto s
	}
	aK = g + 264
	i4 = *(*int32)(unsafe.Add(a, uint32(g)+612))
	fJ = z + k*20
	bs = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(aK)+60))
	fK = int32(uint32(i4) >> (uint(i5) % 32))
	if uint32(fK) < 2 {
		goto by
	}
	if bs == 0 {
		goto bz
	}
	cX = fK + -2
	fL = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if uint32(fL) <= uint32(cX) {
		goto bA
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	aL = i6 + cX*12
	i7 = *(*int32)(unsafe.Add(a, uint32(aK)+36))
	bt = bs
	cY = i7 + 4
bB:
	if uint32(o) <= uint32(bt) {
		fO = bt
		goto t
	}
	fM = Y + bt<<3
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(fM)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if cZ != i9 {
		goto bC
	}
	Fn11028(m, aL)
	a = m.M
bC:
	ja = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(ja+cZ<<2))) = i8
	*(*int32)(unsafe.Add(a, uint32(aK)+36)) = cY
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cZ + 1
	if fN != 0 {
		bt = fN
		cY = cY + 4
		goto bB
	}
	aM = g + 264
	jb = *(*int32)(unsafe.Add(a, uint32(g)+616))
	bu = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(aM)+60))
	fP = int32(uint32(jb) >> (uint(jc) % 32))
	if uint32(fP) < 2 {
		goto bD
	}
	if bu == 0 {
		goto bE
	}
	c0 = fP + -2
	fQ = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	if uint32(fQ) <= uint32(c0) {
		goto bF
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	aN = jd + c0*12
	je = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	bv = bu
	c1 = je + 4
bG:
	if uint32(o) <= uint32(bv) {
		fT = bv
		goto u
	}
	fR = Y + bv<<3
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(fR)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if c2 != jg {
		goto bH
	}
	Fn11028(m, aN)
	a = m.M
bH:
	jh = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(jh+c2<<2))) = jf
	*(*int32)(unsafe.Add(a, uint32(aM)+36)) = c1
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = c2 + 1
	if fS != 0 {
		bv = fS
		c1 = c1 + 4
		goto bG
	}
	goto s
as:
	fG = k << 2
	*(*int32)(unsafe.Add(a, uint32(W+fG))) = j
	*(*int32)(unsafe.Add(a, uint32(X+fG))) = j
	b1 = cT
	b2 = cU
	goto c
t:
	Fn8611(m, fO, o, 19620908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn8594(m, 19620460, 73, 19620496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	if uint32(o) <= uint32(bs) {
		fO = bs
		goto t
	}
	Fn8611(m, cX, fL, 19620512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn8624(m, 19620528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8611(m, fT, o, 19620908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	Fn8594(m, 19620460, 73, 19620496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	if uint32(o) <= uint32(bu) {
		fT = bu
		goto u
	}
	Fn8611(m, c0, fQ, 19620512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn8624(m, 19620528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8611(m, fZ, o, 19620908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn8594(m, 19620460, 73, 19620496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if uint32(o) <= uint32(bw) {
		fZ = bw
		goto m
	}
	Fn8611(m, c4, fW, 19620512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn8624(m, 19620528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jx = m.G0
	H = jx - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = gf
	ik = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = ik | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = ik | base.I64_extend_i32_u(H+12)
	Fn8594(m, 16778292, H+16, 19620892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if dm == 256 {
		b1 = dl
		b2 = dn
		goto c
	}
	do = dl
	dp = dm
	gd = dn
bI:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(A+dp))))
	if do&255 == dq {
		dr = do
		ds = gd
		goto bJ
	}
	bE = j + dq
	if uint32(t) <= uint32(bE) {
		gf = bE
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aQ+bE<<2))) = 0
	dr = dq
	ds = bE
bJ:
	ge = dp + 1
	if ge == 256 {
		b1 = dr
		b2 = ds
		goto c
	}
	do = dr
	dp = ge
	gd = ds
	goto bI
x:
	bD = j + dk&255
	if uint32(t) <= uint32(bD) {
		gf = bD
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aQ+bD<<2))) = 0
	dl = dk
	dm = gc
	dn = bD
	goto w
aD:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+328)))
	gc = 1
	dk = jw
	goto x
bK:
	if 255 < uint32(dj) {
		b1 = aS
		b2 = bC
		goto c
	}
	ga = bB + 2
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(A+dj))))
	if aS&255 == gb {
		dl = aS
		dm = ga
		dn = bC
		goto w
	}
	gc = ga
	dk = gb
	goto x
bL:
	jv = m.G0
	G = jv - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aR
	ij = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = ij | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = ij | base.I64_extend_i32_u(G+12)
	Fn8594(m, 16778292, G+16, 19620892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jt = m.G0
	E = jt - 32
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = f8
	ih = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = ih | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = ih | base.I64_extend_i32_u(E+12)
	Fn8594(m, 16778292, E+16, 19620892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	dc = db
	dd = aI + aa
	f5 = aa ^ -1 + al
bN:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if dc&255 == de {
		dg = dc
		goto bO
	}
	df = j + de
	if uint32(t) <= uint32(df) {
		f8 = df
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aQ+df<<2))) = 0
	dg = de
bO:
	f6 = 1
	f7 = f5 + -1
	if f7 != 0 {
		dc = dg
		dd = dd + f6
		f5 = f7
		goto bN
	}
	bA = dg
	dh = f6
	bB = al
	goto n
aF:
	js = m.G0
	D = js - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bz
	ig = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = ig | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = ig | base.I64_extend_i32_u(D+12)
	Fn8594(m, 16778292, D+16, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(A+aa))))
	if c7&base.B2i32(by&255 == c9) != 0 {
		db = by
		goto bP
	}
	da = j + c9
	if uint32(t) <= uint32(da) {
		f8 = da
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aQ+da<<2))) = 0
	db = c9
bP:
	f4 = 1
	if aa+f4 != al {
		goto bM
	}
	bA = db
	dh = f4
	bB = al
	goto n
o:
	bC = 1
	dj = bB + bC
	if f2 == 0 {
		goto bK
	}
	by = aS
	aa = dj
	c7 = bC
	bz = f2
	goto aE
p:
	*(*int32)(unsafe.Add(a, uint32(aQ+aR<<2))) = f9
	aS = di
	goto o
aI:
	if uint32(t) <= uint32(aR) {
		goto bL
	}
	f9 = 0
	goto p
bl:
	gh = 0
	dt = bm
	du = aC
	ab = g
	bF = bn
	dv = y
	ac = ah
	dw = gh
	dx = ai
	bG = gh
	dy = aD
	am = aE
	aT = bo
	dz = cU
	bH = z
	aU = aF
	bI = bp
	an = A
	dA = W
	dB = bq
	dC = X
	dD = aj
	dE = br
	dF = ak
	dG = aG
	dH = aH
	dI = aI
	dJ = o
	dK = Y
	dL = aJ
	dM = k
	bJ = Z
	dN = cV
	bK = gg
bQ:
	if uint32(ac) <= uint32(bK) {
		goto bR
	}
	aV = aU + bK*9
	gi = *(*int32)(unsafe.Add(a, uint32(aV)+5))
	dO = *(*int32)(unsafe.Add(a, uint32(aV)+1))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if uint32(aW) <= uint32(bG) {
		gx = aV
		gy = dw
		d0 = bG
		d1 = dz
		goto bS
	}
	gj = aV
	gk = dw
	aX = bG
	dP = dz
bT:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(an+aX))))
	if gk&1 == 0 {
		goto bU
	}
	if dP&255 == dQ {
		dX = gj
		dY = dP
		goto bV
	}
bU:
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if bL != 0 {
		goto bW
	}
	gv = 0
bX:
	jD = *(*int32)(unsafe.Add(a, uint32(ab)+612))
	dV = jD + dQ
	dW = *(*int32)(unsafe.Add(a, uint32(ab)+272))
	if uint32(dW) <= uint32(dV) {
		goto bY
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ab)+268))
	*(*int32)(unsafe.Add(a, uint32(jE+dV<<2))) = gv
	dX = dW
	dY = dQ
bV:
	dZ = 1
	gw = aX + dZ
	if gw != aW {
		gj = dX
		gk = dZ
		aX = gw
		dP = dY
		goto bT
	}
	gx = dX
	gy = dZ
	d0 = aW
	d1 = dY
bS:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(an+aW))))
	if gy&1 == 0 {
		goto bZ
	}
	gz = 255
	if d1&gz == d2&gz {
		aY = d1
		goto b0
	}
bZ:
	ad = ab + 620
	d3 = d2 & 255
	if dO == 1 {
		goto b1
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	d4 = jG + d3
	bN = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if uint32(gA) <= uint32(d4) {
		goto b2
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	*(*int32)(unsafe.Add(a, uint32(jH+d4<<2))) = dO
	jI = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	d5 = jJ + d3
	gB = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if uint32(gB) <= uint32(d5) {
		goto b3
	}
	jK = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	*(*int32)(unsafe.Add(a, uint32(jK+d5<<2))) = dO
b4:
	aY = d2
b0:
	gP = 1
	bQ = d0 + gP
	if gi != 0 {
		dw = gP
		bG = bQ
		dz = aY
		bK = gi
		goto bQ
	}
	if 255 < uint32(bQ) {
		aZ = dt
		b3 = gx
		a0 = du
		ao = ab
		b4 = bF
		a1 = dv
		b5 = ac
		a2 = dx
		ap = dy
		a3 = am
		b6 = aT
		b7 = aY
		b8 = bH
		b9 = aU
		ca = bI
		cb = an
		a4 = dA
		a5 = dB
		a6 = dC
		a7 = dD
		a8 = dE
		cc = dF
		cd = dG
		ce = dH
		cf = dI
		cg = dJ
		ch = dK
		ci = dL
		cj = dM
		ck = bJ
		cl = dN
		goto b
	}
	gQ = d0 + 2
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(an+bQ))))
	if aY&255 == ed {
		em = dt
		en = ed
		eo = du
		bV = ab
		ep = bF
		eq = dv
		er = ac
		es = gQ
		et = dx
		eu = dy
		ev = am
		ew = aT
		ex = aY
		ey = bH
		ez = aU
		eA = bI
		bW = an
		eB = dA
		eC = dB
		eD = dC
		eE = dD
		eF = dE
		eG = dF
		eH = dG
		eI = dH
		eJ = dI
		eK = dJ
		eL = dK
		eM = dL
		eN = dM
		eO = bJ
		eP = dN
		goto bq
	}
	gR = dt
	bR = ed
	gS = du
	ee = ab
	gT = bF
	gU = dv
	gV = ac
	gW = gQ
	gX = dx
	gY = bQ
	gZ = dy
	g0 = am
	g1 = aT
	g2 = bH
	g3 = aU
	g4 = bI
	g5 = an
	g6 = dA
	g7 = dB
	g8 = dC
	g9 = dD
	ha = dE
	hb = dF
	hc = dG
	hd = dH
	he = dI
	hf = dJ
	hg = dK
	hh = dL
	hi = dM
	hj = bJ
	hk = dN
	goto bm
bR:
	jU = m.G0
	N = jU - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bK
	ip = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = ip | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = ip | base.I64_extend_i32_u(N+12)
	Fn8594(m, 16778292, N+16, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	jT = m.G0
	L = jT - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = dW
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = dV
	io = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = io | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = io | base.I64_extend_i32_u(L+12)
	Fn8594(m, 16778292, L+16, 19620860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	goto b5
bW:
	if uint32(am) <= uint32(bL) {
		gu = bL
		goto b6
	}
	gl = bL
b7:
	dR = bH + gl*20
	gm = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if gm != 0 {
		goto b8
	}
	gn = *(*int32)(unsafe.Add(a, uint32(dR)))
	if gn == 0 {
		goto f
	}
	bM = gn
b9:
	if uint32(ac) <= uint32(bM) {
		goto ca
	}
	dS = aU + bM*9
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	gq = aX & 255
	if uint32(gq) <= uint32(gp) {
		goto cb
	}
	gr = *(*int32)(unsafe.Add(a, uint32(dS)+5))
	if gr != 0 {
		bM = gr
		goto b9
	}
f:
	dU = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	if uint32(dU) < uint32(am) {
		gl = dU
		goto b7
	}
	gu = dU
b6:
	jA = m.G0
	I = jA - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = gu
	il = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = il | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = il | base.I64_extend_i32_u(I+12)
	Fn8594(m, 16778292, I+16, 19773052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	jC = m.G0
	K = jC - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = dT
	in = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = in | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = in | base.I64_extend_i32_u(K+12)
	Fn8594(m, 16778292, K+16, 19773068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	jB = m.G0
	J = jB - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bM
	im = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = im | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = im | base.I64_extend_i32_u(J+12)
	Fn8594(m, 16778292, J+16, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	if gt != 1 {
		gv = gt
		goto bX
	}
	goto f
b8:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(bF+aX))))
	dT = gm + jz
	if uint32(aT) <= uint32(dT) {
		goto cc
	}
	gs = bI + dT<<2
	goto z
cb:
	if gp != gq {
		goto f
	}
	gs = dS + 1
	goto z
A:
	jQ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	ec = jR + d3
	gN = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	if uint32(gO) <= uint32(ec) {
		goto cd
	}
	jS = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	*(*int32)(unsafe.Add(a, uint32(jS+ec<<2))) = gM
	goto b4
ce:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(d6) <= uint32(bO) {
		gL = bO
		goto cf
	}
	d7 = aW & 255
	jM = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gC = bO
cg:
	d8 = jM + gC*20
	gD = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	if gD != 0 {
		goto ch
	}
	gE = *(*int32)(unsafe.Add(a, uint32(d8)))
	if gE == 0 {
		goto g
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	bP = gE
ci:
	if uint32(gF) <= uint32(bP) {
		goto cj
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	d9 = jN + bP*9
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if uint32(d7) <= uint32(gG) {
		goto ck
	}
	gH = *(*int32)(unsafe.Add(a, uint32(d9)+5))
	if gH != 0 {
		bP = gH
		goto ci
	}
g:
	eb = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	if uint32(eb) < uint32(d6) {
		gC = eb
		goto cg
	}
	gL = eb
cf:
	Fn8611(m, gL, d6, 19773052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn8611(m, d5, gB, 19620844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	Fn8611(m, d4, gA, 19620828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	jL = *(*int32)(unsafe.Add(a, uint32(ad)))
	bO = *(*int32)(unsafe.Add(a, uint32(jL)+12))
	if bO != 0 {
		goto ce
	}
	gM = 0
	goto A
cl:
	Fn8611(m, ea, gI, 19773068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	Fn8611(m, bP, gF, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if gK != 1 {
		gM = gK
		goto A
	}
	goto g
ch:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(ae+d7+72))))
	ea = gD + jO
	gI = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	if uint32(gI) <= uint32(ea) {
		goto cl
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	gJ = jP + ea<<2
	goto B
ck:
	if d7 != gG {
		goto g
	}
	gJ = d9 + 1
	goto B
cd:
	Fn8611(m, ec, gO, 19620860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	af = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(ef) <= uint32(bT) {
		hu = bT
		goto cm
	}
	eg = gY & 255
	jW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	hl = bT
cn:
	eh = jW + hl*20
	hm = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if hm != 0 {
		goto co
	}
	hn = *(*int32)(unsafe.Add(a, uint32(eh)))
	if hn == 0 {
		goto h
	}
	ho = *(*int32)(unsafe.Add(a, uint32(af)+20))
	bU = hn
cp:
	if uint32(ho) <= uint32(bU) {
		goto cq
	}
	jX = *(*int32)(unsafe.Add(a, uint32(af)+16))
	ei = jX + bU*9
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if uint32(eg) <= uint32(hp) {
		goto cr
	}
	hq = *(*int32)(unsafe.Add(a, uint32(ei)+5))
	if hq != 0 {
		bU = hq
		goto cp
	}
h:
	ek = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	if uint32(ek) < uint32(ef) {
		hl = ek
		goto cn
	}
	hu = ek
cm:
	Fn8611(m, hu, ef, 19773052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	Fn8611(m, ej, hr, 19773068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	Fn8611(m, bU, ho, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if ht != 1 {
		hv = ht
		goto bo
	}
	goto h
co:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(af+eg+72))))
	ej = hm + jY
	hr = *(*int32)(unsafe.Add(a, uint32(af)+32))
	if uint32(hr) <= uint32(ej) {
		goto cs
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(af)+28))
	hs = jZ + ej<<2
	goto C
cr:
	if eg != hp {
		goto h
	}
	hs = ei + 1
	goto C
bp:
	Fn8611(m, el, hx, 19620860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	ag = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(eS) <= uint32(bZ) {
		hH = bZ
		goto ct
	}
	eT = bX & 255
	j4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	hy = bZ
cu:
	eU = j4 + hy*20
	hz = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	if hz != 0 {
		goto cv
	}
	hA = *(*int32)(unsafe.Add(a, uint32(eU)))
	if hA == 0 {
		goto i
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	b0 = hA
cw:
	if uint32(hB) <= uint32(b0) {
		goto cx
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	eV = j5 + b0*9
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if uint32(eT) <= uint32(hC) {
		goto cy
	}
	hD = *(*int32)(unsafe.Add(a, uint32(eV)+5))
	if hD != 0 {
		b0 = hD
		goto cw
	}
i:
	eX = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	if uint32(eX) < uint32(eS) {
		hy = eX
		goto cu
	}
	hH = eX
ct:
	Fn8611(m, hH, eS, 19773052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	Fn8611(m, eW, hE, 19773068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	Fn8611(m, b0, hB, 19773084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	if hG != 1 {
		hI = hG
		goto bu
	}
	goto i
cv:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+eT+72))))
	eW = hz + j6
	hE = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if uint32(hE) <= uint32(eW) {
		goto cz
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	hF = j7 + eW<<2
	goto D
cy:
	if eT != hC {
		goto i
	}
	hF = eV + 1
	goto D
bv:
	Fn8611(m, eY, hK, 19620860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	e5 = *(*int32)(unsafe.Add(a, uint32(a9)+336))
	if uint32(q) <= uint32(e5) {
		goto aJ
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aq+e5<<2)))
	*(*int32)(unsafe.Add(a, uint32(v)+592)) = ko
	e6 = *(*int32)(unsafe.Add(a, uint32(a9)+340))
	if uint32(q) <= uint32(e6) {
		goto aK
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aq+e6<<2)))
	*(*int32)(unsafe.Add(a, uint32(v)+596)) = kp
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)+344))
	if uint32(q) <= uint32(e7) {
		goto aL
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cm+e7<<2)))
	*(*int32)(unsafe.Add(a, uint32(v)+600)) = kq
	e8 = *(*int32)(unsafe.Add(a, uint32(a9)+348))
	if uint32(q) <= uint32(e8) {
		goto aM
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aq+e8<<2)))
	*(*int32)(unsafe.Add(a, uint32(v)+604)) = kr
	if ba != 0 {
		Fn12726(m, e2)
		a = m.M
	}
	if hO == 0 {
		Fn12726(m, aq)
		a = m.M
	}
	Fn12726(m, cm)
	a = m.M
	cv = hN
	i = v
	goto d
E:
	hU = bb + 1
	if hU != e0 {
		bb = hU
		goto aW
	}
	goto r
cA:
	ct = 0
	cu = 19621960
	kn = m.G0
	f = kn - 32
	m.G0 = f
	if uint32(as) < uint32(ct) {
		goto cB
	}
	if uint32(as) < uint32(p) {
		goto cC
	}
	cC = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(ct) <= uint32(p) {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cC | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cC | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778123, f+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	cs = 19621976
	km = m.G0
	e = km - 32
	m.G0 = e
	if uint32(h) < uint32(l) {
		goto cF
	}
	if uint32(h) < uint32(h) {
		goto cG
	}
	cB = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l) <= uint32(h) {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cB | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cB | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	kl = m.G0
	Q = kl - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = e3
	iw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = iw | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = iw | base.I64_extend_i32_u(Q+12)
	Fn8594(m, 16778292, Q+16, 19621896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	if uint32(h) < uint32(l) {
		goto cE
	}
	as = h - l
	if uint32(as) < uint32(p) {
		goto cA
	}
	ki = *(*int32)(unsafe.Add(a, uint32(v)+268))
	cr = ki + l<<2
	hS = hP
cJ:
	e4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if uint32(q) <= uint32(e4) {
		goto cK
	}
	kj = *(*int32)(unsafe.Add(a, uint32(aq+e4<<2)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = kj
	hT = hS + -4
	if hT == 0 {
		goto E
	}
	cr = cr + 4
	hS = hT
	goto cJ
a0:
	kg = *(*int32)(unsafe.Add(a, uint32(v)+268))
	cq = kg + l<<2
	hQ = hP
cL:
	e3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if uint32(q) <= uint32(e3) {
		goto cI
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cm+e3<<2)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = kh
	hR = hQ + -4
	if hR != 0 {
		cq = cq + 4
		hQ = hR
		goto cL
	}
	goto E
aZ:
	cp = 19621928
	kf = m.G0
	d = kf - 32
	m.G0 = d
	if uint32(h) < uint32(l) {
		goto cM
	}
	if uint32(h) < uint32(h) {
		goto cN
	}
	cA = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l) <= uint32(h) {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cA | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cA | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	ke = m.G0
	O = ke - 32
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ba
	is = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = is | base.I64_extend_i32_u(O+8)
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = is | base.I64_extend_i32_u(O+12)
	Fn8594(m, 16778292, O+16, 19621880)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cz | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cz | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	ir = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ir | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ir | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ar
	iq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = iq | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = iq | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, co)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cA | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cA | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	iu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = iu | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = iu | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	it = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = it | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = it | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	kk = m.G0
	P = kk - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = e4
	iv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = iv | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = iv | base.I64_extend_i32_u(P+12)
	Fn8594(m, 16778292, P+16, 19621944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cB | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cB | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	iy = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = iy | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = iy | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	ix = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ix | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ix | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cC | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cC | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as
	iA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = iA | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = iA | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = as
	iz = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = iz | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = iz | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778741, f+16, cu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	hW = cw << 2
	hX = Fn12728(m, hV, hW)
	a = m.M
	if hX != 0 {
		hY = hX
		goto aP
	}
	Fn8571(m, 4, hW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	h0 = cx << 2
	h1 = Fn12728(m, hZ, h0)
	a = m.M
	if h1 != 0 {
		h2 = h1
		goto aS
	}
	Fn8571(m, 4, h0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	h4 = cy * 12
	h5 = Fn12728(m, h3, h4)
	a = m.M
	if h5 != 0 {
		h6 = h5
		goto aV
	}
	Fn8571(m, 4, h4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var br, h, o, ak, al, am, an, ao, k, ap, aq, ar, p, b, q, as int32
	var at, au, g, c, r, s, av, bs, aw, ax, D, ay, E, az, aA, aB int32
	var aC, F, aD, G, aE, aF, aG, e, t, aH, H, l, u, I, bt, bu int32
	var aI, aJ, bv, aK, bw, J, K, L, v, aL, aM, bx, aN, by, i, aO int32
	var aP, aQ, N, aR, aS, w, aT, O, P, aU, n, Q, x, bz, R, aV int32
	var d, f, y, j, aW, aX, S, bA, aY, T, U, aZ, z, V, W, X int32
	var a0, a1, a2, Y, Z, bB, a3, aa, A, a4, a5, ab, a6, a7, a8, a9 int32
	var ba, bb, bc, ac, ad, bC, bd, be, ae, af, ag, B, ah, bf, bg, ai int32
	var bh, bi, bj, aj, C, bk, bl int32
	var bm, bn, bo, bp, bq int64
	_ = bA
	br = m.G0
	h = br - 336
	m.G0 = h
	bm = 4611686018427387904
	bn = base.I64_extend_i32_u(l1)
	bo = base.I64_div_u_s(bm, bn)
	if uint32(l1) < 4097 {
		goto j
	}
	o = 1
	ak = base.I32_clz(l1|o) ^ 31
	al = ak - int32(uint32(ak)>>(uint(o)%32))
	k = int32(uint32(int32(int64(o<<(uint(al)%32))+int64(int32(uint32(l1)>>(uint(al)%32))))) >> (uint(o) % 32))
k:
	bp = bo + base.I64_extend_i32_u(base.B2i32(bo*bn != bm))
	ap = l0 + -4
	aq = l0 + 8
	ar = 0
	p = 1
	b = ar
	q = ar
l:
	as = 0
	at = base.B2i32(uint32(b) < uint32(l1))
	if at == as {
		O = as
		P = 1
		goto m
	}
	au = b << 2
	g = l0 + au
	c = l1 - b
	if uint32(c) < uint32(k) {
		goto c
	}
	if 2 <= uint32(c) {
		goto n
	}
	i = c
a:
	aO = 1
	w = i<<(uint(aO)%32) | aO
d:
	aT = 1
	bq = base.I64_extend_i32_u(b)
	O = base.I32_wrap_i64(base.I64_clz((base.I64_extend_i32_u(int32(uint32(w)>>(uint(aT)%32))+b)+bq)*bp ^ (base.I64_extend_i32_u(b-int32(uint32(p)>>(uint(aT)%32)))+bq)*bp))
	P = w
m:
	if uint32(q) < 2 {
		bi = p
		bj = q
		goto e
	}
	aU = b << 2
	n = p
	Q = q
o:
	x = Q + -1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(h+270+x))))
	if uint32(bz) < uint32(O) {
		bi = n
		bj = Q
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(h+4+x<<2)))
	aV = 1
	d = int32(uint32(R) >> (uint(aV) % 32))
	f = int32(uint32(n) >> (uint(aV) % 32))
	y = d + f
	if uint32(l3) < uint32(y) {
		goto p
	}
	if (R|n)&1 == 0 {
		goto q
	}
p:
	j = l0 + (b-y)<<2
	if R&1 == 0 {
		goto r
	}
s:
	if n&1 != 0 {
		goto t
	}
	aX = 1
	Fn11204(m, j+d<<2, f, l2, l3, base.I32_clz(f|aX)<<(uint(aX)%32)^62, 0)
	a = m.M
t:
	if f == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	if uint32(d) < uint32(f) {
		goto u
	}
	S = f
v:
	if uint32(l3) < uint32(S) {
		goto b
	}
	bA = base.B2i32(uint32(f) < uint32(d))
	aY = 2
	T = j + d<<(uint(aY)%32)
	U = S << (uint(aY) % 32)
	if U == 0 {
		goto w
	}
	if uint32(f) < uint32(d) {
		goto x
	}
	aZ = j
y:
	base.MemoryCopy(m, l2, aZ, U)
w:
	z = l2 + U
	if uint32(f) < uint32(d) {
		goto z
	}
	V = T
	W = j
	X = l2
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(V)))
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	a2 = 24
	Y = int32(uint32(a0) >> (uint(a2) % 32))
	Z = int32(uint32(a1) >> (uint(a2) % 32))
	bB = base.B2i32(uint32(Y) < uint32(Z))
	if uint32(Y) < uint32(Z) {
		goto B
	}
	a3 = a1
C:
	*(*int32)(unsafe.Add(a, uint32(W))) = a3
	aa = W + 4
	A = X + base.B2i32(uint32(Z) <= uint32(Y))<<2
	if A == z {
		ag = aa
		B = A
		ah = z
		goto f
	}
	a4 = V + bB<<2
	if a4 != l0+aU {
		V = a4
		W = aa
		X = A
		goto A
	}
	ag = aa
	B = A
	ah = z
f:
	bf = ah - B
	if bf == 0 {
		goto b
	}
	base.MemoryCopy(m, ag, B, bf)
b:
	bg = 1
	ai = y<<(uint(bg)%32) | bg
D:
	bh = 1
	if uint32(bh) < uint32(x) {
		n = ai
		Q = x
		goto o
	}
	aj = ai
	C = bh
E:
	*(*uint8)(unsafe.Add(a, uint32(h+270+C))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(h+4+C<<2))) = aj
	if at == 0 {
		goto g
	}
	bk = 1
	p = P
	b = int32(uint32(P)>>(uint(bk)%32)) + b
	q = C + bk
	goto l
j:
	am = l1 - int32(uint32(l1)>>1)
	an = 64
	if uint32(am) < uint32(an) {
		goto F
	}
	ao = an
G:
	k = ao
	goto k
F:
	ao = am
	goto G
g:
	if aj&1 != 0 {
		goto H
	}
	bl = 1
	Fn11204(m, l0, l1, l2, l3, base.I32_clz(l1|bl)<<(uint(bl)%32)^62, 0)
	a = m.M
H:
	m.G0 = h + 336
	return
c:
	if l4 != 0 {
		goto I
	}
	if uint32(k) < uint32(c) {
		goto J
	}
	aP = c
K:
	w = aP << 1
	goto d
n:
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = 24
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = base.B2i32(uint32(int32(uint32(r)>>(uint(s)%32))) < uint32(int32(uint32(av)>>(uint(s)%32))))
	if uint32(int32(uint32(r)>>(uint(s)%32))) < uint32(int32(uint32(av)>>(uint(s)%32))) {
		goto L
	}
	aw = 2
	if c == aw {
		i = aw
		goto a
	}
	ax = 2
	D = ax
	ay = r
	E = aq + b<<(uint(ax)%32)
M:
	az = 24
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(int32(uint32(aA)>>(uint(az)%32))) < uint32(int32(uint32(ay)>>(uint(az)%32))) {
		e = D
		goto h
	}
	aB = D + 1
	if c != aB {
		D = aB
		ay = aA
		E = E + 4
		goto M
	}
N:
	e = c
h:
	if uint32(e) < uint32(k) {
		goto c
	}
	if bs == 0 {
		i = e
		goto a
	}
	t = int32(uint32(e) >> 1)
	if t == 0 {
		i = e
		goto a
	}
	aH = e << 2
	H = g + aH
	if t == 1 {
		K = H
		L = e
		v = 0
		goto i
	}
	l = g
	u = ap + (aH + au)
	I = 0
O:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bu
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	aI = 2
	aJ = H + (I^1073741822)<<(uint(aI)%32)
	bv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = l + 4
	bw = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bw
	*(*int32)(unsafe.Add(a, uint32(aK))) = bv
	J = I + aI
	if t&2147483646 != J {
		l = l + 8
		u = u + -8
		I = J
		goto O
	}
	if t&1 == 0 {
		i = e
		goto a
	}
	K = H
	L = e
	v = J
i:
	aL = 2
	aM = g + v<<(uint(aL)%32)
	bx = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = K + (v^-1)<<(uint(aL)%32)
	by = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = by
	*(*int32)(unsafe.Add(a, uint32(aN))) = bx
	i = L
	goto a
P:
	K = g + 8
	L = 2
	v = 0
	goto i
L:
	if c == 2 {
		goto P
	}
	aC = 2
	F = aC
	aD = r
	G = aq + b<<(uint(aC)%32)
Q:
	aE = 24
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(int32(uint32(aD)>>(uint(aE)%32))) <= uint32(int32(uint32(aF)>>(uint(aE)%32))) {
		e = F
		goto h
	}
	aG = F + 1
	if c != aG {
		F = aG
		aD = aF
		G = G + 4
		goto Q
	}
	goto N
I:
	aQ = 32
	if uint32(c) < uint32(aQ) {
		goto R
	}
	N = aQ
S:
	aR = 0
	Fn11204(m, g, N, l2, l3, aR, aR)
	a = m.M
	aS = 1
	w = N<<(uint(aS)%32) | aS
	goto d
J:
	aP = k
	goto K
R:
	N = c
	goto S
e:
	aj = bi
	C = bj
	goto E
r:
	aW = 1
	Fn11204(m, j, d, l2, l3, base.I32_clz(d|aW)<<(uint(aW)%32)^62, 0)
	a = m.M
	goto s
q:
	ai = y << 1
	goto D
u:
	S = d
	goto v
x:
	aZ = T
	goto y
z:
	a5 = T
	ab = ap + aU
	a6 = z
T:
	a7 = -4
	a8 = a5 + a7
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = a6 + a7
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = 24
	ac = int32(uint32(bb) >> (uint(bc) % 32))
	ad = int32(uint32(a9) >> (uint(bc) % 32))
	bC = base.B2i32(uint32(ac) < uint32(ad))
	if uint32(ac) < uint32(ad) {
		goto U
	}
	bd = bb
V:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd
	be = 2
	ae = ba + bC<<(uint(be)%32)
	af = a8 + base.B2i32(uint32(ad) <= uint32(ac))<<(uint(be)%32)
	if af == j {
		goto W
	}
	if ae != l2 {
		a5 = af
		ab = ab + -4
		a6 = ae
		goto T
	}
W:
	ag = af
	B = l2
	ah = ae
	goto f
B:
	a3 = a0
	goto C
U:
	bd = a9
	goto V
	goto g
}
func Fn11204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d5, aa, ab, d, b, ac, au, ad, u, v, D, av, aw, d6, d7, d8 int32
	var ax, ay, az, d9, aA, bM, ea, bN, bO, eb, bP, bQ, bR, ec, aB, bS int32
	var ed, bT, bU, ee, bV, bW, bX, E, aC, aD, bY, ef, h, aE, ae, aF int32
	var af, aG, F, bZ, b0, b1, aH, w, G, aI, eg, b2, aJ, eh, b3, b4 int32
	var aK, ei, b5, b6, aL, aM, ej, b7, b8, b9, aN, aO, ag, aP, ca, aQ int32
	var aR, cb, aS, aT, ek, cc, cd, aU, f, aV, ce, cf, el, H, aW, cg int32
	var x, I, aX, em, ch, aY, en, eo, ep, aZ, ci, cj, a0, a1, ck, eq int32
	var cl, a2, ah, ai, a3, a4, J, cm, cn, co, j, y, K, a5, a6, er int32
	var cp, a7, es, cq, cr, a8, et, cs, ct, a9, ba, eu, cu, cv, cw, bb int32
	var aj, bc, bd, cx, cy, be, cz, bf, bg, bh, ev, cA, cB, bi, bj, cC int32
	var g, ew, ak, L, cD, bk, z, N, bl, ex, cE, bm, ey, ez, eA, bn int32
	var cF, cG, bo, bp, cH, eB, cI, al, eC, c, eD, k, eE, e, i, l int32
	var eF, cJ, cK, eG, cL, bq, O, br, bs, eH, cM, cN, P, n, eI, cO int32
	var cP, bt, Q, cQ, R, o, eJ, cR, cS, cT, S, cU, cV, T, A, eK int32
	var cW, cX, cY, cZ, am, p, eL, c0, c1, eM, c2, bu, U, bv, bw, eN int32
	var c3, c4, V, q, eO, c5, c6, bx, W, c7, X, r, eP, c8, c9, da int32
	var Y, db, dc, Z, B, eQ, dd, de, eR, df, eS, dg, dh, di, s, dj int32
	var by, bz, dk, dl, bA, dm, dn, do, an, dp, dq, dr, ds, dt, du, dv int32
	var C, bB, bC, dw, dx, bD, dy, dz, dA, ao, dB, dC, dD, dE, dF, dG int32
	var dH, dI, bE, bF, bG, bH, bI, bJ, dJ, dK, dL, dM, bK, bL, eT, dN int32
	var dO, dP, dQ, ap, aq, eU, dR, dS, dT, dU, dV, dW, t, ar, dX, dY int32
	var as, eV, dZ, eW, d0, d1, d2 int32
	var at, d3, d4 int64
	_, _, _, _, _, _, _, _, _ = eH, eI, eJ, eK, eN, eO, eP, eQ, eU
	d5 = m.G0
	aa = d5 - 16
	m.G0 = aa
	if 33 <= uint32(l1) {
		goto h
	}
	e = l0
	i = l1
b:
	if uint32(i) < 2 {
		goto a
	}
	l = int32(uint32(i) >> 1)
	if 15 < uint32(i) {
		goto i
	}
	if uint32(i) <= 7 {
		goto j
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cJ = 24
	cK = int32(uint32(eF) >> (uint(cJ) % 32))
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	cL = int32(uint32(eG) >> (uint(cJ) % 32))
	bq = e + base.B2i32(uint32(cL) <= uint32(cK))<<2
	O = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	eH = base.B2i32(uint32(br) < uint32(bs))
	if uint32(br) < uint32(bs) {
		goto k
	}
	cM = 12
l:
	cN = e + cM
	P = *(*int32)(unsafe.Add(a, uint32(cN)))
	n = 24
	eI = base.B2i32(uint32(int32(uint32(P)>>(uint(n)%32))) < uint32(int32(uint32(O)>>(uint(n)%32))))
	if uint32(int32(uint32(P)>>(uint(n)%32))) < uint32(int32(uint32(O)>>(uint(n)%32))) {
		goto m
	}
	cO = P
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = cO
	if uint32(br) < uint32(bs) {
		goto o
	}
	cP = 8
p:
	bt = e + cP
	Q = *(*int32)(unsafe.Add(a, uint32(bt)))
	cQ = e + base.B2i32(uint32(cK) < uint32(cL))<<2
	R = *(*int32)(unsafe.Add(a, uint32(cQ)))
	o = 24
	eJ = base.B2i32(uint32(int32(uint32(Q)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))))
	if uint32(int32(uint32(Q)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto q
	}
	cR = R
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = cR
	if uint32(int32(uint32(P)>>(uint(n)%32))) < uint32(int32(uint32(O)>>(uint(n)%32))) {
		goto s
	}
	cS = bq
t:
	if uint32(int32(uint32(Q)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto u
	}
	cT = cS
v:
	S = *(*int32)(unsafe.Add(a, uint32(cT)))
	if uint32(int32(uint32(Q)>>(uint(o)%32))) < uint32(int32(uint32(R)>>(uint(o)%32))) {
		goto w
	}
	cU = bt
x:
	if uint32(int32(uint32(P)>>(uint(n)%32))) < uint32(int32(uint32(O)>>(uint(n)%32))) {
		goto y
	}
	cV = cU
z:
	T = *(*int32)(unsafe.Add(a, uint32(cV)))
	A = 24
	eK = base.B2i32(uint32(int32(uint32(T)>>(uint(A)%32))) < uint32(int32(uint32(S)>>(uint(A)%32))))
	if uint32(int32(uint32(T)>>(uint(A)%32))) < uint32(int32(uint32(S)>>(uint(A)%32))) {
		goto A
	}
	cW = T
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cW
	if uint32(int32(uint32(T)>>(uint(A)%32))) < uint32(int32(uint32(S)>>(uint(A)%32))) {
		goto C
	}
	cX = S
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cX
	cY = 2
	cZ = l << (uint(cY) % 32)
	am = l2 + cZ
	p = e + cZ
	eL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c0 = 24
	c1 = int32(uint32(eL) >> (uint(c0) % 32))
	eM = *(*int32)(unsafe.Add(a, uint32(p)))
	c2 = int32(uint32(eM) >> (uint(c0) % 32))
	bu = p + base.B2i32(uint32(c2) <= uint32(c1))<<(uint(cY)%32)
	U = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+11)))
	eN = base.B2i32(uint32(bv) < uint32(bw))
	if uint32(bv) < uint32(bw) {
		goto E
	}
	c3 = 12
F:
	c4 = p + c3
	V = *(*int32)(unsafe.Add(a, uint32(c4)))
	q = 24
	eO = base.B2i32(uint32(int32(uint32(V)>>(uint(q)%32))) < uint32(int32(uint32(U)>>(uint(q)%32))))
	if uint32(int32(uint32(V)>>(uint(q)%32))) < uint32(int32(uint32(U)>>(uint(q)%32))) {
		goto G
	}
	c5 = V
H:
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = c5
	if uint32(bv) < uint32(bw) {
		goto I
	}
	c6 = 8
J:
	bx = p + c6
	W = *(*int32)(unsafe.Add(a, uint32(bx)))
	c7 = p + base.B2i32(uint32(c1) < uint32(c2))<<2
	X = *(*int32)(unsafe.Add(a, uint32(c7)))
	r = 24
	eP = base.B2i32(uint32(int32(uint32(W)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))))
	if uint32(int32(uint32(W)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto K
	}
	c8 = X
L:
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if uint32(int32(uint32(W)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto M
	}
	c9 = bx
N:
	if uint32(int32(uint32(V)>>(uint(q)%32))) < uint32(int32(uint32(U)>>(uint(q)%32))) {
		goto O
	}
	da = c9
P:
	Y = *(*int32)(unsafe.Add(a, uint32(da)))
	if uint32(int32(uint32(V)>>(uint(q)%32))) < uint32(int32(uint32(U)>>(uint(q)%32))) {
		goto Q
	}
	db = bu
R:
	if uint32(int32(uint32(W)>>(uint(r)%32))) < uint32(int32(uint32(X)>>(uint(r)%32))) {
		goto S
	}
	dc = db
T:
	Z = *(*int32)(unsafe.Add(a, uint32(dc)))
	B = 24
	eQ = base.B2i32(uint32(int32(uint32(Y)>>(uint(B)%32))) < uint32(int32(uint32(Z)>>(uint(B)%32))))
	if uint32(int32(uint32(Y)>>(uint(B)%32))) < uint32(int32(uint32(Z)>>(uint(B)%32))) {
		goto U
	}
	dd = Z
V:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = dd
	if uint32(int32(uint32(Y)>>(uint(B)%32))) < uint32(int32(uint32(Z)>>(uint(B)%32))) {
		goto W
	}
	de = Y
X:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = de
	s = 4
c:
	dj = i - l
	if uint32(l) <= uint32(s) {
		goto Y
	}
	by = s << 2
	bz = s
Z:
	dk = bz << 2
	dl = l2 + dk
	bA = *(*int32)(unsafe.Add(a, uint32(e+dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bA
	dm = 24
	dn = int32(uint32(bA) >> (uint(dm) % 32))
	do = *(*int32)(unsafe.Add(a, uint32(dl+-4)))
	if uint32(int32(uint32(do)>>(uint(dm)%32))) <= uint32(dn) {
		goto aa
	}
	an = by
	dp = do
ab:
	dq = l2 + an
	*(*int32)(unsafe.Add(a, uint32(dq))) = dp
	if an != 4 {
		goto ac
	}
	dt = l2
ad:
	*(*int32)(unsafe.Add(a, uint32(dt))) = bA
aa:
	du = bz + 1
	if du != l {
		by = by + 4
		bz = du
		goto Z
	}
Y:
	dv = l << 2
	C = l2 + dv
	if uint32(dj) <= uint32(s) {
		goto ae
	}
	bB = s << 2
	bC = s
af:
	dw = bC << 2
	dx = C + dw
	bD = *(*int32)(unsafe.Add(a, uint32(e+dv+dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = bD
	dy = 24
	dz = int32(uint32(bD) >> (uint(dy) % 32))
	dA = *(*int32)(unsafe.Add(a, uint32(dx+-4)))
	if uint32(int32(uint32(dA)>>(uint(dy)%32))) <= uint32(dz) {
		goto ag
	}
	ao = bB
	dB = dA
ah:
	dC = C + ao
	*(*int32)(unsafe.Add(a, uint32(dC))) = dB
	if ao != 4 {
		goto ai
	}
	dF = C
aj:
	*(*int32)(unsafe.Add(a, uint32(dF))) = bD
ag:
	dG = bC + 1
	if dG != dj {
		bB = bB + 4
		bC = dG
		goto af
	}
ae:
	dH = -4
	dI = i<<2 + dH
	bE = l2
	bF = e
	bG = C + dH
	bH = l2 + dI
	bI = e + dI
	bJ = C
	dJ = l
ak:
	dK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(bE)))
	dM = 24
	bK = int32(uint32(dK) >> (uint(dM) % 32))
	bL = int32(uint32(dL) >> (uint(dM) % 32))
	eT = base.B2i32(uint32(bK) < uint32(bL))
	if uint32(bK) < uint32(bL) {
		goto al
	}
	dN = dL
am:
	*(*int32)(unsafe.Add(a, uint32(bF))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(bG)))
	dP = *(*int32)(unsafe.Add(a, uint32(bH)))
	dQ = 24
	ap = int32(uint32(dP) >> (uint(dQ) % 32))
	aq = int32(uint32(dO) >> (uint(dQ) % 32))
	eU = base.B2i32(uint32(ap) < uint32(aq))
	if uint32(ap) < uint32(aq) {
		goto an
	}
	dR = dP
ao:
	*(*int32)(unsafe.Add(a, uint32(bI))) = dR
	if uint32(ap) < uint32(aq) {
		goto ap
	}
	dS = 0
aq:
	dT = bG + dS
	if uint32(aq) <= uint32(ap) {
		goto ar
	}
	dU = 0
as:
	dV = bH + dU
	dW = 2
	t = bE + base.B2i32(uint32(bL) <= uint32(bK))<<(uint(dW)%32)
	ar = bJ + eT<<(uint(dW)%32)
	dX = bF + 4
	dY = dJ + -1
	if dY != 0 {
		bE = t
		bF = dX
		bG = dT
		bH = dV
		bI = bI + -4
		bJ = ar
		dJ = dY
		goto ak
	}
	as = dT + 4
	if i&1 == 0 {
		d1 = t
		d2 = ar
		goto at
	}
	eV = base.B2i32(uint32(t) < uint32(as))
	if uint32(t) < uint32(as) {
		goto au
	}
	dZ = ar
av:
	eW = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = eW
	d0 = 2
	d1 = t + eV<<(uint(d0)%32)
	d2 = ar + base.B2i32(uint32(as) <= uint32(t))<<(uint(d0)%32)
at:
	if d1 != as {
		goto aw
	}
	if d2 == dV+4 {
		goto a
	}
aw:
	Fn8594(m, 19639664, 153, 19639740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = aa + 16
	return
h:
	ab = l2 + -4
	d = l0
	b = l1
	ac = l4
	au = l5
d:
	if ac != 0 {
		goto ax
	}
	Fn11203(m, d, b, l2, l3, 1)
	a = m.M
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	eD = m.G0
	k = eD - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 19778828
	eE = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+28)) = uint16(eE)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19778748
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 12
	Fn11145(m, k+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	al = 19778764
	eC = m.G0
	c = eC - 32
	m.G0 = c
	if uint32(b) < uint32(g) {
		goto aA
	}
	if uint32(b) < uint32(b) {
		goto aB
	}
	at = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(g) <= uint32(b) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = at | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778123, c+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ad = int32(uint32(b) >> 3)
	u = d + ad*28
	v = d + ad<<4
	if uint32(b) < 64 {
		goto aD
	}
	if uint32(ad) < 8 {
		ax = d
		ay = v
		az = u
		goto aE
	}
	D = int32(uint32(ad) >> 3)
	av = D << 4
	aw = D * 28
	d6 = Fn11205(m, d, d+av, d+aw, D)
	a = m.M
	d7 = Fn11205(m, v, v+av, v+aw, D)
	a = m.M
	d8 = Fn11205(m, u, u+av, u+aw, D)
	a = m.M
	ax = d6
	ay = d7
	az = d8
aE:
	d9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	aA = 24
	bM = int32(uint32(d9) >> (uint(aA) % 32))
	ea = *(*int32)(unsafe.Add(a, uint32(ay)))
	bN = int32(uint32(ea) >> (uint(aA) % 32))
	bO = base.B2i32(uint32(bM) < uint32(bN))
	eb = *(*int32)(unsafe.Add(a, uint32(az)))
	bP = int32(uint32(eb) >> (uint(aA) % 32))
	if bO^base.B2i32(uint32(bN) < uint32(bP)) != 0 {
		goto aF
	}
	bQ = ay
aG:
	if bO^base.B2i32(uint32(bM) < uint32(bP)) != 0 {
		goto aH
	}
	bR = bQ
aI:
	E = bR
aJ:
	aC = ac + -1
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aD
	bY = int32(uint32(E-d) >> 2)
	if au == 0 {
		goto aK
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(au)+3)))
	if uint32(int32(uint32(aD)>>24)) <= uint32(ef) {
		goto f
	}
aK:
	if uint32(l3) < uint32(b) {
		goto e
	}
	h = int32(uint32(aD) >> 24)
	aE = b << 2
	ae = l2 + aE
	aF = 0
	af = d
	aG = ae
	F = bY
aL:
	bZ = F + -3
	if uint32(F) < uint32(bZ) {
		goto aM
	}
	b0 = bZ
aN:
	b1 = d + b0<<2
	if uint32(b1) <= uint32(af) {
		aO = aF
		ag = af
		aP = aG
		goto aO
	}
	aH = aF
	w = af
	G = aG
aP:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	eg = base.B2i32(uint32(int32(uint32(aI)>>24)) < uint32(h))
	if uint32(int32(uint32(aI)>>24)) < uint32(h) {
		goto aQ
	}
	b2 = G + -4
aR:
	*(*int32)(unsafe.Add(a, uint32(b2+aH<<2))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(w+4)))
	eh = base.B2i32(uint32(int32(uint32(aJ)>>24)) < uint32(h))
	if uint32(int32(uint32(aJ)>>24)) < uint32(h) {
		goto aS
	}
	b3 = G + -8
aT:
	b4 = aH + eg
	*(*int32)(unsafe.Add(a, uint32(b3+b4<<2))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(w+8)))
	ei = base.B2i32(uint32(int32(uint32(aK)>>24)) < uint32(h))
	if uint32(int32(uint32(aK)>>24)) < uint32(h) {
		goto aU
	}
	b5 = G + -12
aV:
	b6 = b4 + eh
	*(*int32)(unsafe.Add(a, uint32(b5+b6<<2))) = aK
	aL = G + -16
	aM = *(*int32)(unsafe.Add(a, uint32(w+12)))
	ej = base.B2i32(uint32(int32(uint32(aM)>>24)) < uint32(h))
	if uint32(int32(uint32(aM)>>24)) < uint32(h) {
		goto aW
	}
	b7 = aL
aX:
	b8 = b6 + ei
	*(*int32)(unsafe.Add(a, uint32(b7+b8<<2))) = aM
	b9 = b8 + ej
	aN = w + 16
	if uint32(aN) < uint32(b1) {
		aH = b9
		w = aN
		G = aL
		goto aP
	}
	aO = b9
	ag = aN
	aP = aL
aO:
	ca = d + F<<2
	if uint32(ca) <= uint32(ag) {
		f = aO
		aV = ag
		ce = aP
		goto aY
	}
	aQ = aO
	aR = ag
	cb = aP
aZ:
	aS = cb + -4
	aT = *(*int32)(unsafe.Add(a, uint32(aR)))
	ek = base.B2i32(uint32(int32(uint32(aT)>>24)) < uint32(h))
	if uint32(int32(uint32(aT)>>24)) < uint32(h) {
		goto a0
	}
	cc = aS
a1:
	*(*int32)(unsafe.Add(a, uint32(cc+aQ<<2))) = aT
	cd = aQ + ek
	aU = aR + 4
	if uint32(aU) < uint32(ca) {
		aQ = cd
		aR = aU
		cb = aS
		goto aZ
	}
	f = cd
	aV = aU
	ce = aS
aY:
	if F == b {
		goto a2
	}
	cf = ce + -4
	el = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(cf+f<<2))) = el
	aF = f
	af = aV + 4
	aG = cf
	F = b
	goto aL
aD:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = 24
	bS = int32(uint32(ec) >> (uint(aB) % 32))
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	bT = int32(uint32(ed) >> (uint(aB) % 32))
	bU = base.B2i32(uint32(bS) < uint32(bT))
	ee = *(*int32)(unsafe.Add(a, uint32(u)))
	bV = int32(uint32(ee) >> (uint(aB) % 32))
	if bU^base.B2i32(uint32(bT) < uint32(bV)) != 0 {
		goto a3
	}
	bW = v
a4:
	if bU^base.B2i32(uint32(bS) < uint32(bV)) != 0 {
		goto a5
	}
	bX = bW
a6:
	E = bX
	goto aJ
aF:
	bQ = az
	goto aG
aH:
	bR = ax
	goto aI
a3:
	bW = u
	goto a4
a5:
	bX = d
	goto a6
f:
	if uint32(l3) < uint32(b) {
		goto e
	}
	a2 = b << 2
	ah = l2 + a2
	ai = d
	a3 = ah
	a4 = 0
	J = bY
a7:
	cm = J + -3
	if uint32(J) < uint32(cm) {
		goto a8
	}
	cn = cm
a9:
	co = d + cn<<2
	if uint32(co) <= uint32(ai) {
		aj = ai
		bc = a3
		bd = a4
		goto ba
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	y = ai
	K = a3
	a5 = a4
bb:
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	er = base.B2i32(uint32(int32(uint32(a6)>>24)) <= uint32(j))
	if uint32(int32(uint32(a6)>>24)) <= uint32(j) {
		goto bc
	}
	cp = K + -4
bd:
	*(*int32)(unsafe.Add(a, uint32(cp+a5<<2))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	es = base.B2i32(uint32(int32(uint32(a7)>>24)) <= uint32(j))
	if uint32(int32(uint32(a7)>>24)) <= uint32(j) {
		goto be
	}
	cq = K + -8
bf:
	cr = a5 + er
	*(*int32)(unsafe.Add(a, uint32(cq+cr<<2))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	et = base.B2i32(uint32(int32(uint32(a8)>>24)) <= uint32(j))
	if uint32(int32(uint32(a8)>>24)) <= uint32(j) {
		goto bg
	}
	cs = K + -12
bh:
	ct = cr + es
	*(*int32)(unsafe.Add(a, uint32(cs+ct<<2))) = a8
	a9 = K + -16
	ba = *(*int32)(unsafe.Add(a, uint32(y+12)))
	eu = base.B2i32(uint32(int32(uint32(ba)>>24)) <= uint32(j))
	if uint32(int32(uint32(ba)>>24)) <= uint32(j) {
		goto bi
	}
	cu = a9
bj:
	cv = ct + et
	*(*int32)(unsafe.Add(a, uint32(cu+cv<<2))) = ba
	cw = cv + eu
	bb = y + 16
	if uint32(bb) < uint32(co) {
		y = bb
		K = a9
		a5 = cw
		goto bb
	}
	aj = bb
	bc = a9
	bd = cw
ba:
	cx = d + J<<2
	if uint32(cx) <= uint32(aj) {
		bj = aj
		cC = bc
		g = bd
		goto bk
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	be = aj
	cz = bc
	bf = bd
bl:
	bg = cz + -4
	bh = *(*int32)(unsafe.Add(a, uint32(be)))
	ev = base.B2i32(uint32(int32(uint32(bh)>>24)) <= uint32(cy))
	if uint32(int32(uint32(bh)>>24)) <= uint32(cy) {
		goto bm
	}
	cA = bg
bn:
	*(*int32)(unsafe.Add(a, uint32(cA+bf<<2))) = bh
	cB = bf + ev
	bi = be + 4
	if uint32(bi) < uint32(cx) {
		be = bi
		cz = bg
		bf = cB
		goto bl
	}
	bj = bi
	cC = bg
	g = cB
bk:
	if J == b {
		goto bo
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(l2+g<<2))) = ew
	ai = bj + 4
	a3 = cC + -4
	a4 = g + 1
	J = b
	goto a7
a2:
	H = f << 2
	if H == 0 {
		goto bp
	}
	base.MemoryCopy(m, d, l2, H)
bp:
	aW = b - f
	if b == f {
		goto g
	}
	cg = aW & 3
	if 4294967292 < uint32(f-b) {
		ci = 0
		goto bq
	}
	x = d + H
	I = 0
	aX = ab + aE
br:
	em = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = em
	ch = 4
	aY = 2
	en = *(*int32)(unsafe.Add(a, uint32(ae+(I^1073741822)<<(uint(aY)%32))))
	*(*int32)(unsafe.Add(a, uint32(x+ch))) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ae+(I^1073741821)<<(uint(aY)%32))))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(ae+(I^1073741820)<<(uint(aY)%32))))
	*(*int32)(unsafe.Add(a, uint32(x+12))) = ep
	aZ = I + ch
	if aW&-4 != aZ {
		x = x + 16
		I = aZ
		aX = aX + -16
		goto br
	}
	if cg == 0 {
		goto g
	}
	ci = aZ
bq:
	cj = ci << 2
	a0 = ab + (aE - cj)
	a1 = d + cj + H
	ck = cg
bs:
	eq = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = eq
	cl = ck + -1
	if cl != 0 {
		a0 = a0 + -4
		a1 = a1 + 4
		ck = cl
		goto bs
	}
g:
	if f == 0 {
		goto f
	}
	if uint32(b) < uint32(f) {
		goto ay
	}
	Fn11204(m, d+H, aW, l2, l3, aC, aa+12)
	a = m.M
	if 33 <= uint32(f) {
		b = f
		ac = aC
		goto d
	}
	e = d
	i = f
	goto b
aM:
	b0 = 0
	goto aN
aQ:
	b2 = l2
	goto aR
aS:
	b3 = l2
	goto aT
aU:
	b5 = l2
	goto aV
aW:
	b7 = l2
	goto aX
a0:
	cc = l2
	goto a1
bo:
	ak = g << 2
	if ak == 0 {
		goto bt
	}
	base.MemoryCopy(m, d, l2, ak)
bt:
	if b == g {
		goto a
	}
	L = b - g
	cD = L & 3
	bk = d + ak
	if 4294967292 < uint32(g-b) {
		cF = 0
		goto bu
	}
	z = bk
	N = 0
	bl = ab + a2
bv:
	ex = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ex
	cE = 4
	bm = 2
	ey = *(*int32)(unsafe.Add(a, uint32(ah+(N^1073741822)<<(uint(bm)%32))))
	*(*int32)(unsafe.Add(a, uint32(z+cE))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(ah+(N^1073741821)<<(uint(bm)%32))))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(ah+(N^1073741820)<<(uint(bm)%32))))
	*(*int32)(unsafe.Add(a, uint32(z+12))) = eA
	bn = N + cE
	if L&-4 != bn {
		z = z + 16
		N = bn
		bl = bl + -16
		goto bv
	}
	if cD == 0 {
		goto bw
	}
	cF = bn
bu:
	cG = cF << 2
	bo = ab - cG + a2
	bp = d + cG + ak
	cH = cD
bx:
	eB = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = eB
	cI = cH + -1
	if cI != 0 {
		bo = bo + -4
		bp = bp + 4
		cH = cI
		goto bx
	}
bw:
	if uint32(b) < uint32(g) {
		goto az
	}
	if uint32(L) < 33 {
		e = bk
		i = L
		goto b
	}
	d = bk
	b = L
	ac = aC
	au = 0
	goto d
a8:
	cn = 0
	goto a9
bc:
	cp = l2
	goto bd
be:
	cq = l2
	goto bf
bg:
	cs = l2
	goto bh
bi:
	cu = l2
	goto bj
bm:
	cA = l2
	goto bn
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = at | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = at | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	d4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d4 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d4 | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	d3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d3 | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d3 | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778741, c+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dg = 2
	dh = l2 + i<<(uint(dg)%32)
	Fn11206(m, e, l2, dh)
	a = m.M
	di = l << (uint(dg) % 32)
	Fn11206(m, e+di, l2+di, dh+32)
	a = m.M
	s = 8
	goto c
j:
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = eR
	df = l << 2
	eS = *(*int32)(unsafe.Add(a, uint32(e+df)))
	*(*int32)(unsafe.Add(a, uint32(l2+df))) = eS
	s = 1
	goto c
k:
	cM = 8
	goto l
m:
	cO = O
	goto n
o:
	cP = 12
	goto p
q:
	cR = Q
	goto r
s:
	cS = bt
	goto t
u:
	cT = cQ
	goto v
w:
	cU = bq
	goto x
y:
	cV = cN
	goto z
A:
	cW = S
	goto B
C:
	cX = T
	goto D
E:
	c3 = 8
	goto F
G:
	c5 = U
	goto H
I:
	c6 = 12
	goto J
K:
	c8 = W
	goto L
M:
	c9 = bu
	goto N
O:
	da = c4
	goto P
Q:
	db = bx
	goto R
S:
	dc = c7
	goto T
U:
	dd = Y
	goto V
W:
	de = Z
	goto X
by:
	dt = l2 + dr
	goto ad
ac:
	dr = an + -4
	ds = *(*int32)(unsafe.Add(a, uint32(dq+-8)))
	if uint32(dn) < uint32(int32(uint32(ds)>>24)) {
		an = dr
		dp = ds
		goto ab
	}
	goto by
bz:
	dF = C + dD
	goto aj
ai:
	dD = ao + -4
	dE = *(*int32)(unsafe.Add(a, uint32(dC+-8)))
	if uint32(dz) < uint32(int32(uint32(dE)>>24)) {
		ao = dD
		dB = dE
		goto ah
	}
	goto bz
al:
	dN = dK
	goto am
an:
	dR = dO
	goto ao
ap:
	dS = -4
	goto aq
ar:
	dU = -4
	goto as
au:
	dZ = t
	goto av
}
func Fn12146(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cw, gj, b, gk, X, aR, cx, gl, v, gm, bA, aS, gn, dE, cy, gp int32
	var dF, gq, bB, gr, Y, aT, cz, gs, w, gt, bC, aU, gu, dG, cA, gv int32
	var dH, gw, bD, d, gx, dI, gy, Z, aV, cB, gz, x, gA, bE, aW, gB int32
	var dJ, cC, gC, dK, gD, bF, dL, aa, dM, ab, dN, cD, gE, dO, dP, dQ int32
	var cE, dR, cF, y, cG, gF, dS, gG, bG, gH, gI, bH, dT, g, z, dU int32
	var gJ, bI, cH, gK, ac, aX, cI, gL, A, gM, bJ, aY, gN, dV, cJ, gO int32
	var dW, gP, ad, l, cK, gQ, ae, aZ, cL, gR, B, gS, bK, a0, gT, dX int32
	var cM, gU, dY, gV, af, dZ, bL, a1, d0, gW, d1, gX, ag, a2, cN, gY int32
	var C, gZ, bM, a3, g0, d2, cO, g1, d3, g2, a4, g3, a5, bN, bO, d4 int32
	var ah, d5, ai, d6, cP, g4, d7, d8, d9, cQ, ea, cR, D, cS, g5, eb int32
	var g6, bP, g7, g8, aj, a6, cT, g9, E, ha, bQ, a7, hb, ec, cU, hc int32
	var ed, hd, bR, he, ak, a8, cV, hf, F, hg, bS, a9, hh, ee, cW, hi int32
	var ef, hj, h, hk, eg, al, hl, bT, eh, hm, Q, cX, ei, ej, hn, ek int32
	var el, cY, cZ, ho, hp, hq, hr, hs, n, c0, em, ht, en, eo, hu, hv int32
	var hw, ep, eq, hx, am, ba, c1, hy, G, hz, bU, bb, hA, er, c2, hB int32
	var es, hC, an, et, eu, ao, ev, ap, ew, c3, hD, ex, ey, ez, c4, eA int32
	var c5, H, c6, hE, eB, hF, bV, hG, hH, aq, bc, c7, hI, I, hJ, bW int32
	var bd, hK, eC, c8, hL, eD, hM, ar, eE, bX, eF, eG, hN, hO, as, be int32
	var c9, hP, J, hQ, bY, bf, hR, eH, da, hS, eI, hT, bg, hU, hV, bZ int32
	var db, hW, eJ, hX, eK, hY, hZ, at, bh, dc, h0, K, h1, b0, bi, h2 int32
	var eL, dd, h3, eM, h4, bj, au, eN, av, eO, de, h5, eP, eQ, eR, df int32
	var eS, dg, L, dh, h6, h7, f, c, h8, eT, h9, b1, di, ia, o, bk int32
	var eU, p, ib, b2, bl, ic, eV, dj, id, eW, ie, aw, eX, eY, dk, q int32
	var ig, ih, eZ, b3, ii, R, b4, ax, b5, ij, e0, e1, e2, b6, b7, ik int32
	var dl, e3, e4, e5, b8, b9, e6, e7, il, e8, im, e9, fa, dm, ay, dn int32
	var ca, in, do, fb, dp, dq, io, ip, fc, i, fd, cb, cc, cd, bm, fe int32
	var ff, fg, ce, fh, fi, cf, az, cg, fj, fk, aA, S, iq, ir, is, it int32
	var iu, N, fl, fm, dr, fn, fo, fp, iv, aB, fq, fr, fs, T, ft, ds int32
	var fu, iw, fv, O, aC, ix, iy, bn, iz, iA, iB, P, ch, fw, aD, U int32
	var bo, ci, iC, fx, fy, cj, ck, iD, fz, fA, fB, fC, cl, fD, fE, fF int32
	var fG, fH, fI, dt, aE, cm, iE, fJ, du, j, iF, iG, bp, iH, iI, fK int32
	var iJ, bq, dv, br, iK, s, iL, bs, iM, iN, fL, iO, cn, fM, aF, V int32
	var bt, co, iP, fN, fO, cp, cq, iQ, fP, fQ, fR, fS, cr, fT, fU, fV int32
	var fW, fX, fY, dw, aG, cs, iR, fZ, dx, k, iS, bu, dy, iT, iU, iV int32
	var bv, iW, bw, W, dz, iX, f0, f1, f2, f3, dA, e, iY, iZ, bx, i0 int32
	var i1, f4, i2, by, f5, aH, dB, i3, dC, ct, t, i4, bz, i5, i6, f6 int32
	var i7, cu, f7, f8, f9, dD, aI, aJ, aK, aL, aM, aN, aO, aP, i8, i9 int32
	var cv int32
	var u, ga, ja, jb, jc, jd, je, gb, jf, jg, jh, gc, ji, gd, ge, jj int64
	var gf, r, gg, jk, gh, gi, aQ, jl int64
	cw = 0
	u = 0
	gj = m.G0
	b = gj - 80
	m.G0 = b
	gk = m.G0
	X = gk - 16
	m.G0 = X
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(gl)+80))
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = v
	if v == cw {
		goto l
	}
	if uint32(v) < uint32(aR) {
		goto aw
	}
	if v == aR {
		goto l
	}
ax:
	Fn8634(m, cx, aR, v, aR, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn11158(m, bk, o, cv, o, 20090320)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	Fn8571(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i9 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = i9 + 1
	m.G0 = b + 80
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aL
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	i8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i8
	jl = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = jl
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(base.B2i32(bF == 80))
	goto e
m:
	hY = *(*int32)(unsafe.Add(a, uint32(l)))
	if hY == g {
		goto az
	}
	hZ = m.G0
	at = hZ - 16
	m.G0 = at
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(h0)+80))
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = K
	if K == 0 {
		goto n
	}
	if uint32(K) < uint32(bh) {
		goto aA
	}
	if K == bh {
		goto n
	}
aB:
	Fn8634(m, dc, bh, K, bh, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+88))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	hx = m.G0
	am = hx - 16
	m.G0 = am
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(hy)+80))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = G
	if G == 0 {
		goto o
	}
	if uint32(G) < uint32(ba) {
		goto aD
	}
	if G == ba {
		goto o
	}
aE:
	Fn8634(m, c1, ba, G, ba, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn8594(m, 19781308, 117, 19781368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	gx = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if gx != 0 {
		goto aG
	}
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = dI
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	gy = m.G0
	Z = gy - 16
	m.G0 = Z
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(gz)+80))
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = x
	if x == dI {
		goto p
	}
	if uint32(x) < uint32(aV) {
		goto aH
	}
	if x == aV {
		goto p
	}
aI:
	Fn8634(m, cB, aV, x, aV, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if bB == 112 {
		goto Y
	}
	gr = m.G0
	Y = gr - 16
	m.G0 = Y
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(gs)+80))
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = w
	if w == 0 {
		goto q
	}
	if uint32(w) < uint32(aT) {
		goto aK
	}
	if w == aT {
		goto q
	}
aL:
	Fn8634(m, cz, aT, w, aT, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if v == aR {
		goto aM
	}
	bA = cx + v
	aS = int32(*(*int8)(unsafe.Add(a, uint32(bA))))
	if aS <= -1 {
		goto aN
	}
	bB = aS & 255
r:
	m.G0 = X + 16
	goto aJ
aw:
	gm = int32(*(*int8)(unsafe.Add(a, uint32(cx+v))))
	if gm < -64 {
		goto ax
	}
	goto l
aO:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+3)))
	bB = dF<<6 | gq&63 | cy<<18&1835008
	goto r
aM:
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(X+4)
	Fn8594(m, 16778016, X+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+1)))
	dE = gn & 63
	cy = aS & 31
	if !(4294967263 < uint32(aS)) {
		bB = cy<<6 | dE
		goto r
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+2)))
	dF = dE<<6 | gp&63
	if 4294967280 <= uint32(aS) {
		goto aO
	}
	bB = dF | cy<<12
	goto r
aP:
	if bD != 80 {
		goto aF
	}
	goto Y
q:
	if w == aT {
		goto aQ
	}
	bC = cz + w
	aU = int32(*(*int8)(unsafe.Add(a, uint32(bC))))
	if aU <= -1 {
		goto aR
	}
	bD = aU & 255
s:
	m.G0 = Y + 16
	goto aP
aK:
	gt = int32(*(*int8)(unsafe.Add(a, uint32(cz+w))))
	if gt < -64 {
		goto aL
	}
	goto q
aS:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+3)))
	bD = dH<<6 | gw&63 | cA<<18&1835008
	goto s
aQ:
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(Y+4)
	Fn8594(m, 16778016, Y+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+1)))
	dG = gu & 63
	cA = aU & 31
	if !(4294967263 < uint32(aU)) {
		bD = cA<<6 | dG
		goto s
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+2)))
	dH = dG<<6 | gv&63
	if 4294967280 <= uint32(aU) {
		goto aS
	}
	bD = dH | cA<<12
	goto s
aT:
	Fn8571(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gK = m.G0
	ac = gK - 16
	m.G0 = ac
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(gL)+80))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = A
	if A == 0 {
		goto t
	}
	if uint32(A) < uint32(aX) {
		goto aV
	}
	if A == aX {
		goto t
	}
aW:
	Fn8634(m, cI, aX, A, aX, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dU = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dU
	ga = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dU
	if z != 0 {
		goto aX
	}
	cH = 1
aa:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jc
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10
	goto e
aY:
	Fn11567(m, l1)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(d)+80))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dT != g {
		goto aU
	}
	z = dT
	goto Z
aG:
	gI = m.G0
	bH = gI - 16
	m.G0 = bH
	*(*int64)(unsafe.Add(a, uint32(bH))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(bH+15)
	Fn8594(m, 16780778, bH, 19781292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	dL = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	dM = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dM == ab {
		bG = dL
		goto f
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	gE = Fn11568(m, l1)
	a = m.M
	if gE != 10 {
		goto a0
	}
	if cD == -1 {
		goto a1
	}
	dO = 1
	dP = dO
	dQ = cD + dO
a2:
	cE = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(cE) {
		goto a3
	}
	cF = 1
ab:
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = dP
	*(*int32)(unsafe.Add(a, uint32(aa)+84)) = dQ
	y = cF + dM
	*(*int32)(unsafe.Add(a, uint32(aa)+80)) = y
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == 0 {
		goto u
	}
	if uint32(y) < uint32(ab) {
		goto a4
	}
	if y == ab {
		goto u
	}
a5:
	Fn8634(m, cG, ab, y, ab, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if x == aV {
		goto a6
	}
	bE = cB + x
	aW = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	if aW <= -1 {
		goto a7
	}
	bF = aW & 255
v:
	m.G0 = Z + 16
	goto aZ
aH:
	gA = int32(*(*int8)(unsafe.Add(a, uint32(cB+x))))
	if gA < -64 {
		goto aI
	}
	goto p
a8:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+3)))
	bF = dK<<6 | gD&63 | cC<<18&1835008
	goto v
a6:
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(Z+4)
	Fn8594(m, 16778016, Z+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	dJ = gB & 63
	cC = aW & 31
	if !(4294967263 < uint32(aW)) {
		bF = cC<<6 | dJ
		goto v
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+2)))
	dK = dJ<<6 | gC&63
	if 4294967280 <= uint32(aW) {
		goto a8
	}
	bF = dK | cC<<12
	goto v
a9:
	if bG != 0 {
		goto aY
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = gH
	goto Z
f:
	goto a9
a1:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	if dN != -1 {
		dP = dN + 1
		dQ = cD
		goto a2
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if !(2048 <= uint32(cE)) {
		cF = 2
		goto ab
	}
	if uint32(cE) < 65536 {
		goto ba
	}
	dR = 4
bb:
	cF = dR
	goto ab
ba:
	dR = 3
	goto bb
u:
	if y == ab {
		bG = dL
		goto f
	}
	dS = 1
	gG = int32(*(*int8)(unsafe.Add(a, uint32(cG+y))))
	if -1 < gG {
		bG = dS
		goto f
	}
	bG = dS
	goto f
a4:
	gF = int32(*(*int8)(unsafe.Add(a, uint32(cG+y))))
	if gF < -64 {
		goto a5
	}
	goto u
aX:
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bI = Fn12723(m, z)
	a = m.M
	if bI == 0 {
		goto aT
	}
	if z == 0 {
		cH = bI
		goto aa
	}
	base.MemoryCopy(m, bI, gJ, z)
	cH = bI
	goto aa
bc:
	l = d + 80
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if ad != 123 {
		goto aC
	}
	gQ = m.G0
	ae = gQ - 16
	m.G0 = ae
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(gR)+80))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = B
	if B == 0 {
		goto w
	}
	if uint32(B) < uint32(aZ) {
		goto bd
	}
	if B == aZ {
		goto w
	}
be:
	Fn8634(m, cL, aZ, B, aZ, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if A == aX {
		goto bf
	}
	bJ = cI + A
	aY = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	if aY <= -1 {
		goto bg
	}
	ad = aY & 255
x:
	m.G0 = ac + 16
	goto bc
aV:
	gM = int32(*(*int8)(unsafe.Add(a, uint32(cI+A))))
	if gM < -64 {
		goto aW
	}
	goto t
bh:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+3)))
	ad = dW<<6 | gP&63 | cJ<<18&1835008
	goto x
bf:
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(ac+4)
	Fn8594(m, 16778016, ac+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+1)))
	dV = gN & 63
	cJ = aY & 31
	if !(4294967263 < uint32(aY)) {
		ad = cJ<<6 | dV
		goto x
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+2)))
	dW = dV<<6 | gO&63
	if 4294967280 <= uint32(aY) {
		goto bh
	}
	ad = dW | cJ<<12
	goto x
y:
	a1 = bL + cK
	if uint32(a1) < uint32(bL) {
		goto bi
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if d0 == -1 {
		goto bj
	}
	gW = *(*int32)(unsafe.Add(a, uint32(d)+84))
	d1 = 1
	gX = m.G0
	ag = gX - 16
	m.G0 = ag
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(gY)+80))
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = C
	if C == 0 {
		goto z
	}
	if uint32(C) < uint32(a2) {
		goto bk
	}
	if C == a2 {
		goto z
	}
bl:
	Fn8634(m, cN, a2, C, a2, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	if 2048 <= uint32(af) {
		goto bn
	}
	bL = 2
	goto y
bo:
	if 128 <= uint32(af) {
		goto bm
	}
	bL = 1
	goto y
w:
	if B == aZ {
		goto bp
	}
	bK = cL + B
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	if a0 <= -1 {
		goto bq
	}
	af = a0 & 255
A:
	m.G0 = ae + 16
	goto bo
bd:
	gS = int32(*(*int8)(unsafe.Add(a, uint32(cL+B))))
	if gS < -64 {
		goto be
	}
	goto w
br:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+3)))
	af = dY<<6 | gV&63 | cM<<18&1835008
	goto A
bp:
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(ae+4)
	Fn8594(m, 16778016, ae+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+1)))
	dX = gT & 63
	cM = a0 & 31
	if !(4294967263 < uint32(a0)) {
		af = cM<<6 | dX
		goto A
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+2)))
	dY = dX<<6 | gU&63
	if 4294967280 <= uint32(a0) {
		goto br
	}
	af = dY | cM<<12
	goto A
bn:
	if uint32(af) < 65536 {
		goto bs
	}
	dZ = 4
bt:
	bL = dZ
	goto y
bs:
	dZ = 3
	goto bt
bi:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	g3 = base.B2i32(a4 == 10)
	if a4 == 10 {
		goto bv
	}
	a5 = d0 + d1
bw:
	bN = gW + g3
	bO = d + 68
bx:
	d4 = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d5 == ai {
		bP = d4
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+84))
	g4 = Fn11568(m, l1)
	a = m.M
	if g4 != 10 {
		goto by
	}
	if cP == -1 {
		goto bz
	}
	d7 = 1
	d8 = d7
	d9 = cP + d7
bA:
	cQ = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(cQ) {
		goto bB
	}
	cR = 1
ac:
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = d8
	*(*int32)(unsafe.Add(a, uint32(ah)+84)) = d9
	D = cR + d5
	*(*int32)(unsafe.Add(a, uint32(ah)+80)) = D
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D == 0 {
		goto B
	}
	if uint32(D) < uint32(ai) {
		goto bC
	}
	if D == ai {
		goto B
	}
bD:
	Fn8634(m, cS, ai, D, ai, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if C == a2 {
		goto bE
	}
	bM = cN + C
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	if a3 <= -1 {
		goto bF
	}
	a4 = a3 & 255
C:
	m.G0 = ag + 16
	goto bu
bk:
	gZ = int32(*(*int8)(unsafe.Add(a, uint32(cN+C))))
	if gZ < -64 {
		goto bl
	}
	goto z
bG:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+3)))
	a4 = d3<<6 | g2&63 | cO<<18&1835008
	goto C
bE:
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(ag+4)
	Fn8594(m, 16778016, ag+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+1)))
	d2 = g0 & 63
	cO = a3 & 31
	if !(4294967263 < uint32(a3)) {
		a4 = cO<<6 | d2
		goto C
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+2)))
	d3 = d2<<6 | g1&63
	if 4294967280 <= uint32(a3) {
		goto bG
	}
	a4 = d3 | cO<<12
	goto C
bv:
	a5 = d1
	goto bw
bH:
	if bP == 0 {
		goto m
	}
	Fn11567(m, l1)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if g7 == g {
		goto m
	}
	g8 = m.G0
	aj = g8 - 16
	m.G0 = aj
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(g9)+80))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = E
	if E == 0 {
		goto D
	}
	if uint32(E) < uint32(a6) {
		goto bI
	}
	if E == a6 {
		goto D
	}
bJ:
	Fn8634(m, cT, a6, E, a6, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto bH
bz:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	if d6 != -1 {
		d8 = d6 + 1
		d9 = cP
		goto bA
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	if !(2048 <= uint32(cQ)) {
		cR = 2
		goto ac
	}
	if uint32(cQ) < 65536 {
		goto bK
	}
	ea = 4
bL:
	cR = ea
	goto ac
bK:
	ea = 3
	goto bL
B:
	if D == ai {
		bP = d4
		goto g
	}
	eb = 1
	g6 = int32(*(*int8)(unsafe.Add(a, uint32(cS+D))))
	if -1 < g6 {
		bP = eb
		goto g
	}
	bP = eb
	goto g
bC:
	g5 = int32(*(*int8)(unsafe.Add(a, uint32(cS+D))))
	if g5 < -64 {
		goto bD
	}
	goto B
bM:
	if bR == 125 {
		goto m
	}
	he = m.G0
	ak = he - 16
	m.G0 = ak
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(hf)+80))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = F
	if F == 0 {
		goto E
	}
	if uint32(F) < uint32(a8) {
		goto bN
	}
	if F == a8 {
		goto E
	}
bO:
	Fn8634(m, cV, a8, F, a8, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	if E == a6 {
		goto bP
	}
	bQ = cT + E
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	if a7 <= -1 {
		goto bQ
	}
	bR = a7 & 255
F:
	m.G0 = aj + 16
	goto bM
bI:
	ha = int32(*(*int8)(unsafe.Add(a, uint32(cT+E))))
	if ha < -64 {
		goto bJ
	}
	goto D
bR:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+3)))
	bR = ed<<6 | hd&63 | cU<<18&1835008
	goto F
bP:
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(aj+4)
	Fn8594(m, 16778016, aj+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	ec = hb & 63
	cU = a7 & 31
	if !(4294967263 < uint32(a7)) {
		bR = cU<<6 | ec
		goto F
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+2)))
	ed = ec<<6 | hc&63
	if 4294967280 <= uint32(a7) {
		goto bR
	}
	bR = ed | cU<<12
	goto F
G:
	hl = *(*int32)(unsafe.Add(a, uint32(d)+68))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if uint32(al) <= uint32(hl-bT) {
		goto ad
	}
	eh = 1
	hm = m.G0
	Q = hm - 16
	m.G0 = Q
	cX = al + bT
	if uint32(al) <= uint32(cX) {
		goto bS
	}
	ei = 0
	Fn8633(m, ei, ei)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	if 2048 <= uint32(h) {
		goto bU
	}
	al = 2
	goto G
bV:
	hk = base.B2i32(uint32(h) < 128)
	if hk == 0 {
		goto bT
	}
	al = 1
	goto G
E:
	if F == a8 {
		goto bW
	}
	bS = cV + F
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(bS))))
	if a9 <= -1 {
		goto bX
	}
	h = a9 & 255
H:
	m.G0 = ak + 16
	goto bV
bN:
	hg = int32(*(*int8)(unsafe.Add(a, uint32(cV+F))))
	if hg < -64 {
		goto bO
	}
	goto E
bY:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+3)))
	h = ef<<6 | hj&63 | cW<<18&1835008
	goto H
bW:
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(ak+4)
	Fn8594(m, 16778016, ak+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+1)))
	ee = hh & 63
	cW = a9 & 31
	if !(4294967263 < uint32(a9)) {
		h = cW<<6 | ee
		goto H
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+2)))
	ef = ee<<6 | hi&63
	if 4294967280 <= uint32(a9) {
		goto bY
	}
	h = ef | cW<<12
	goto H
bU:
	if uint32(h) < 65536 {
		goto bZ
	}
	eg = 4
b0:
	al = eg
	goto G
bZ:
	eg = 3
	goto b0
ad:
	hs = *(*int32)(unsafe.Add(a, uint32(d)+72))
	n = hs + bT
	if uint32(h) < 128 {
		goto b1
	}
	c0 = h&63 | -128
	em = int32(uint32(h) >> 6)
	if 2048 <= uint32(h) {
		goto b2
	}
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(c0)
	ht = em | 192
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ht)
I:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = al + bT
	goto bx
bS:
	ej = *(*int32)(unsafe.Add(a, uint32(bO)))
	hn = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ek = 8
	el = ej << 1
	if uint32(cX) < uint32(el) {
		goto b3
	}
	cY = cX
b4:
	if uint32(cY) < uint32(ek) {
		goto b5
	}
	cZ = cY
b6:
	Fn12063(m, Q+4, ej, hn, cZ, eh, eh)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if ho != 1 {
		goto b7
	}
	hp = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn8633(m, hp, hq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	cY = el
	goto b4
b5:
	cZ = ek
	goto b6
b7:
	hr = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(bO))) = cZ
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = hr
	m.G0 = Q + 16
	goto ad
b1:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(h)
	goto I
b2:
	en = int32(uint32(h) >> 12)
	eo = em&63 | -128
	if !(65535 < uint32(h)) {
		*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(c0)
		*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(eo)
		hu = en | 224
		*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(hu)
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(n)+3)) = uint8(c0)
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(eo)
	hv = en&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(hv)
	hw = int32(uint32(h)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(hw)
	goto I
b8:
	hG = *(*int32)(unsafe.Add(a, uint32(l)))
	hH = m.G0
	aq = hH - 16
	m.G0 = aq
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(hI)+80))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = I
	if I == 0 {
		goto J
	}
	if uint32(I) < uint32(bc) {
		goto b9
	}
	if I == bc {
		goto J
	}
ca:
	Fn8634(m, c7, bc, I, bc, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	if an == 92 {
		goto b8
	}
	et = -2147483648
	eu = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ev = *(*int32)(unsafe.Add(a, uint32(ao)+80))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ev == ap {
		bV = eu
		goto h
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)+84))
	hD = Fn11568(m, l1)
	a = m.M
	if hD != 10 {
		goto cc
	}
	if c3 == -1 {
		goto cd
	}
	ex = 1
	ey = ex
	ez = c3 + ex
ce:
	c4 = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(c4) {
		goto cf
	}
	c5 = 1
ae:
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = ey
	*(*int32)(unsafe.Add(a, uint32(ao)+84)) = ez
	H = c5 + ev
	*(*int32)(unsafe.Add(a, uint32(ao)+80)) = H
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if H == 0 {
		goto K
	}
	if uint32(H) < uint32(ap) {
		goto cg
	}
	if H == ap {
		goto K
	}
ch:
	Fn8634(m, c6, ap, H, ap, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if G == ba {
		goto ci
	}
	bU = c1 + G
	bb = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	if bb <= -1 {
		goto cj
	}
	an = bb & 255
L:
	m.G0 = am + 16
	goto cb
aD:
	hz = int32(*(*int8)(unsafe.Add(a, uint32(c1+G))))
	if hz < -64 {
		goto aE
	}
	goto o
ck:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+3)))
	an = es<<6 | hC&63 | c2<<18&1835008
	goto L
ci:
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(am+4)
	Fn8594(m, 16778016, am+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+1)))
	er = hA & 63
	c2 = bb & 31
	if !(4294967263 < uint32(bb)) {
		an = c2<<6 | er
		goto L
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+2)))
	es = er<<6 | hB&63
	if 4294967280 <= uint32(bb) {
		goto ck
	}
	an = es | c2<<12
	goto L
cl:
	Fn11567(m, l1)
	a = m.M
	aI = l1
	aJ = ad
	aK = cw
	aQ = u
	aL = cK
	aM = ep
	aN = eq
	aO = an
	aP = et
	goto c
cm:
	if bV != 0 {
		goto cl
	}
	aI = l1
	aJ = ad
	aK = cw
	aQ = u
	aL = cK
	aM = ep
	aN = eq
	aO = an
	aP = et
	goto c
h:
	goto cm
cd:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	if ew != -1 {
		ey = ew + 1
		ez = c3
		goto ce
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	if !(2048 <= uint32(c4)) {
		c5 = 2
		goto ae
	}
	if uint32(c4) < 65536 {
		goto cn
	}
	eA = 4
co:
	c5 = eA
	goto ae
cn:
	eA = 3
	goto co
K:
	if H == ap {
		bV = eu
		goto h
	}
	eB = 1
	hF = int32(*(*int8)(unsafe.Add(a, uint32(c6+H))))
	if -1 < hF {
		bV = eB
		goto h
	}
	bV = eB
	goto h
cg:
	hE = int32(*(*int8)(unsafe.Add(a, uint32(c6+H))))
	if hE < -64 {
		goto ch
	}
	goto K
M:
	eF = bX + hG
	if uint32(eF) < uint32(bX) {
		goto cp
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if eG == -1 {
		goto cq
	}
	hN = *(*int32)(unsafe.Add(a, uint32(d)+84))
	hO = m.G0
	as = hO - 16
	m.G0 = as
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(hP)+80))
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = J
	if J == 0 {
		goto N
	}
	if uint32(J) < uint32(be) {
		goto cr
	}
	if J == be {
		goto N
	}
cs:
	Fn8634(m, c9, be, J, be, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	if 2048 <= uint32(ar) {
		goto cu
	}
	bX = 2
	goto M
cv:
	if 128 <= uint32(ar) {
		goto ct
	}
	bX = 1
	goto M
J:
	if I == bc {
		goto cw
	}
	bW = c7 + I
	bd = int32(*(*int8)(unsafe.Add(a, uint32(bW))))
	if bd <= -1 {
		goto cx
	}
	ar = bd & 255
O:
	m.G0 = aq + 16
	goto cv
b9:
	hJ = int32(*(*int8)(unsafe.Add(a, uint32(c7+I))))
	if hJ < -64 {
		goto ca
	}
	goto J
cy:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+3)))
	ar = eD<<6 | hM&63 | c8<<18&1835008
	goto O
cw:
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(aq+4)
	Fn8594(m, 16778016, aq+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+1)))
	eC = hK & 63
	c8 = bd & 31
	if !(4294967263 < uint32(bd)) {
		ar = c8<<6 | eC
		goto O
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+2)))
	eD = eC<<6 | hL&63
	if 4294967280 <= uint32(bd) {
		goto cy
	}
	ar = eD | c8<<12
	goto O
cu:
	if uint32(ar) < 65536 {
		goto cz
	}
	eE = 4
cA:
	bX = eE
	goto M
cz:
	eE = 3
	goto cA
cB:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	hU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hU
	jd = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jd
	if g == 0 {
		db = 1
		goto af
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = Fn12723(m, g)
	a = m.M
	if bZ == 0 {
		goto cB
	}
	if g == 0 {
		db = bZ
		goto af
	}
	base.MemoryCopy(m, bZ, hV, g)
	db = bZ
af:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hW
	je = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = je
	eJ = 1
	hX = base.B2i32(bg == 10)
	if bg == 10 {
		goto cD
	}
	eK = eG + eJ
cE:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eK
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = hN + hX
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eF
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = db
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 31
	goto e
N:
	if J == be {
		goto cF
	}
	bY = c9 + J
	bf = int32(*(*int8)(unsafe.Add(a, uint32(bY))))
	if bf <= -1 {
		goto cG
	}
	bg = bf & 255
P:
	m.G0 = as + 16
	goto cC
cr:
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(c9+J))))
	if hQ < -64 {
		goto cs
	}
	goto N
cH:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+3)))
	bg = eI<<6 | hT&63 | da<<18&1835008
	goto P
cF:
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(as+4)
	Fn8594(m, 16778016, as+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+1)))
	eH = hR & 63
	da = bf & 31
	if !(4294967263 < uint32(bf)) {
		bg = da<<6 | eH
		goto P
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+2)))
	eI = eH<<6 | hS&63
	if 4294967280 <= uint32(bf) {
		goto cH
	}
	bg = eI | da<<12
	goto P
cD:
	eK = eJ
	goto cE
ag:
	aI = f7
	aJ = dD
	aK = f8
	aQ = gi
	aL = a1
	aM = a5
	aN = bN
	aO = f9
	aP = dD
	goto c
a:
	if e != 0 {
		goto cI
	}
	aH = 2
	dB = 1
cJ:
	if uint32(aH) < uint32(c) {
		goto cK
	}
	if aH != c {
		goto ah
	}
	dC = dB
	ct = c
ai:
	t = c - ct
	if t != 0 {
		goto cL
	}
	gh = 1
cM:
	f7 = t
	f8 = 2
	gi = gh | base.I64_extend_i32_u(t)<<32
	f9 = dC
	dD = e
	goto ag
b:
	aD = 0
cN:
	U = f + aD
	bo = c - aD
	if 7 < uint32(bo) {
		goto cO
	}
	if c == aD {
		goto i
	}
	ci = 0
cP:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(U+ci))))
	if iC == 58 {
		du = ci
		goto Q
	}
	fx = ci + 1
	if bo != fx {
		ci = fx
		goto cP
	}
i:
	aF = 0
cQ:
	V = f + aF
	bt = c - aF
	if 7 < uint32(bt) {
		goto cR
	}
	if c == aF {
		goto j
	}
	co = 0
cS:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(V+co))))
	if iP == 61 {
		dx = co
		goto R
	}
	fN = co + 1
	if bt != fN {
		co = fN
		goto cS
	}
j:
	f1 = 0
	f2 = -2147483647
	if c != 0 {
		goto cT
	}
	f3 = 0
	aI = f3
	aJ = 1
	aK = f1
	aQ = r
	aL = a1
	aM = a5
	aN = bN
	aO = f3
	aP = f2
	goto c
cU:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fs = fr + cb
	if uint32(cd) <= uint32(fs) {
		r = u
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(i) < uint32(T) {
		goto cV
	}
	ft = i
cW:
	ds = -1
	fu = T + ds
	iw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ge = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fv = fs
	O = fr
cX:
	jj = int64(*(*uint8)(unsafe.Add(a, uint32(bm+fv))))
	if int64(uint64(ge)>>(uint(jj)%64))&1 == 0 {
		goto cY
	}
	aC = T
cZ:
	if ft == aC {
		goto c0
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(cc+aC))))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bm+O+aC))))
	if ix != iy {
		goto c1
	}
	aC = aC + 1
	goto cZ
c2:
	fo = 16
	fp = 0
	iv = m.G0
	aB = iv - fo
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = 19780916
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = b + fo
	fq = 19778732
	Fn9160(m, fp, aB+8, fq, aB+12, fq, fp, aB, 19781276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	if eU&1 != 0 {
		e = o
		goto a
	}
	r = u
	goto b
c4:
	Fn8571(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fd = -1
	cb = i + fd
	cc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fe == fd {
		goto cU
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fg = ff + cb
	if uint32(cd) <= uint32(fg) {
		r = u
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fi = fg
	cf = fe
	az = ff
c6:
	ji = int64(*(*uint8)(unsafe.Add(a, uint32(bm+fi))))
	if base.I32_wrap_i64(int64(uint64(gc)>>(uint(ji)%64)))&1 != 0 {
		goto c7
	}
	fl = az + i
c8:
	fm = 0
	dr = fl
c9:
	fn = dr + cb
	if uint32(fn) < uint32(cd) {
		fi = fn
		cf = fm
		az = dr
		goto c6
	}
	r = gc
	goto b
da:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(eZ) <= uint32(b3) {
		r = u
		goto b
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+64))
	R = ii + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	ax = eZ - b3
	if 7 < uint32(ax) {
		goto db
	}
	b5 = 0
dc:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(R+b5))))
	if ij == b4&255 {
		fc = b5
		goto aj
	}
	e0 = b5 + 1
	if ax != e0 {
		b5 = e0
		goto dc
	}
	r = u
	goto b
dd:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	if ia != 0 {
		r = u
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p == 0 {
		goto S
	}
	if uint32(p) < uint32(o) {
		goto de
	}
	if p == o {
		goto S
	}
	cv = p
	goto d
az:
	eT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eT
	gb = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eT
	if g != 0 {
		goto df
	}
	di = 1
ak:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jh
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = di
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10
	goto e
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	if bj != 125 {
		goto c2
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	eN = *(*int32)(unsafe.Add(a, uint32(au)+80))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eN == av {
		goto k
	}
	eO = *(*int32)(unsafe.Add(a, uint32(au)+88))
	de = *(*int32)(unsafe.Add(a, uint32(au)+84))
	h5 = Fn11568(m, l1)
	a = m.M
	if h5 != 10 {
		goto dh
	}
	if de == -1 {
		goto di
	}
	eP = 1
	eQ = eP
	eR = de + eP
dj:
	df = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(df) {
		goto dk
	}
	dg = 1
al:
	*(*int32)(unsafe.Add(a, uint32(au)+88)) = eQ
	*(*int32)(unsafe.Add(a, uint32(au)+84)) = eR
	L = dg + eN
	*(*int32)(unsafe.Add(a, uint32(au)+80)) = L
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if L == 0 {
		goto T
	}
	if uint32(L) < uint32(av) {
		goto dl
	}
	if L == av {
		goto T
	}
dm:
	Fn8634(m, dh, av, L, av, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if K == bh {
		goto dn
	}
	b0 = dc + K
	bi = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	if bi <= -1 {
		goto do
	}
	bj = bi & 255
U:
	m.G0 = at + 16
	goto dg
aA:
	h1 = int32(*(*int8)(unsafe.Add(a, uint32(dc+K))))
	if h1 < -64 {
		goto aB
	}
	goto n
dp:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+3)))
	bj = eM<<6 | h4&63 | dd<<18&1835008
	goto U
dn:
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(at+4)
	Fn8594(m, 16778016, at+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+1)))
	eL = h2 & 63
	dd = bi & 31
	if !(4294967263 < uint32(bi)) {
		bj = dd<<6 | eL
		goto U
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+2)))
	eM = eL<<6 | h3&63
	if 4294967280 <= uint32(bi) {
		goto dp
	}
	bj = eM | dd<<12
	goto U
dq:
	f = *(*int32)(unsafe.Add(a, uint32(d)+72))
	c = *(*int32)(unsafe.Add(a, uint32(d)+76))
	Fn8629(m, b+16, f, c, 19781208, 2)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch h8 {
	default:
		goto dd
	case 1:
		goto da
	case 2:
		goto c5
	}
k:
	goto dq
di:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	if eO != -1 {
		eQ = eO + 1
		eR = de
		goto dj
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	if !(2048 <= uint32(df)) {
		dg = 2
		goto al
	}
	if uint32(df) < 65536 {
		goto dr
	}
	eS = 4
ds:
	dg = eS
	goto al
dr:
	eS = 3
	goto ds
T:
	if L == av {
		goto k
	}
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(dh+L))))
	if -1 < h7 {
		goto k
	}
	goto k
dl:
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(dh+L))))
	if h6 < -64 {
		goto dm
	}
	goto T
df:
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = Fn12723(m, g)
	a = m.M
	if b1 == 0 {
		goto c4
	}
	if g == 0 {
		di = b1
		goto ak
	}
	base.MemoryCopy(m, b1, h9, g)
	di = b1
	goto ak
S:
	if p == o {
		goto c3
	}
	b2 = bk + p
	bl = int32(*(*int8)(unsafe.Add(a, uint32(b2))))
	if -1 < bl {
		goto dt
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+1)))
	eV = ic & 63
	dj = bl & 31
	if 4294967264 <= uint32(bl) {
		goto du
	}
	aw = dj<<6 | eV
V:
	eX = 1
	if eU&eX == 0 {
		goto dv
	}
	e = p
	goto a
de:
	ib = int32(*(*int8)(unsafe.Add(a, uint32(bk+p))))
	if ib < -64 {
		cv = p
		goto d
	}
	goto S
dt:
	aw = bl & 255
	goto V
du:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+2)))
	eW = eV<<6 | id&63
	if !(4294967280 <= uint32(bl)) {
		aw = eW | dj<<12
		goto V
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+3)))
	aw = eW<<6 | ie&63 | dj<<18&1835008
	goto V
dv:
	if uint32(aw) < 128 {
		dk = eX
		goto am
	}
	if uint32(aw) < 2048 {
		dk = 2
		goto am
	}
	if uint32(aw) < 65536 {
		goto dw
	}
	eY = 4
dx:
	dk = eY
am:
	q = dk + p
	if q == 0 {
		goto an
	}
	if uint32(q) < uint32(o) {
		goto dy
	}
	if q != o {
		cv = q
		goto d
	}
an:
	if q == o {
		e = o
		goto a
	}
	ih = int32(*(*int8)(unsafe.Add(a, uint32(bk+q))))
	if ih <= -1 {
		goto dz
	}
	e = q
	goto a
dw:
	eY = 3
	goto dx
dy:
	ig = int32(*(*int8)(unsafe.Add(a, uint32(bk+q))))
	if ig < -64 {
		cv = q
		goto d
	}
	goto an
dz:
	e = q
	goto a
aj:
	e = fc + b3
	goto a
db:
	e1 = b + 8
	e2 = (R + 3) & -4
	if e2 == R {
		goto dA
	}
	b6 = e2 - R
	b7 = 0
dB:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(R+b7))))
	if ik == b4&255 {
		dp = b7
		dq = 1
		goto W
	}
	dl = b7 + 1
	if b6 != dl {
		b7 = dl
		goto dB
	}
	e3 = ax + -8
	if uint32(e3) < uint32(b6) {
		ay = b6
		dn = dl
		goto ao
	}
	e4 = b6
	e5 = e3
dC:
	b8 = b4 & 255 * 16843009
	b9 = e4
dD:
	e6 = 16843008
	e7 = R + b9
	il = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = il ^ b8
	im = *(*int32)(unsafe.Add(a, uint32(e7+4)))
	e9 = im ^ b8
	fa = -2139062144
	if (e6-e8|e8)&(e6-e9|e9)&fa != fa {
		ay = b9
		dn = b8
		goto ao
	}
	dm = b9 + 8
	if uint32(dm) <= uint32(e5) {
		b9 = dm
		goto dD
	}
	ay = dm
	dn = b8
ao:
	if ax == ay {
		fb = dn
		goto ap
	}
	ca = 0
dE:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(R+ay+ca))))
	if in == b4&255 {
		goto dF
	}
	do = ca + 1
	if ax-ay == do {
		fb = do
		goto ap
	}
	ca = do
	goto dE
dG:
	io = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if io&1 == 0 {
		r = u
		goto b
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fc = ip
	goto aj
W:
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(e1))) = dq
	goto dG
dA:
	e4 = 0
	e5 = ax + -8
	goto dC
ap:
	dp = fb
	dq = 0
	goto W
dF:
	dp = ca + ay
	dq = 1
	goto W
c7:
	if uint32(cf) < uint32(ce) {
		goto dH
	}
	cg = cf
dI:
	if uint32(i) < uint32(cg) {
		goto dJ
	}
	fj = i
dK:
	fk = bm + az
	aA = cg
dL:
	if fj != aA {
		goto dM
	}
	S = ce + -1
dN:
	if uint32(S+1) <= uint32(cf) {
		e = az
		goto a
	}
	if uint32(i) <= uint32(S) {
		goto dO
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(cc+S))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(fk+S))))
	if iq == ir {
		S = S + -1
		goto dN
	}
	fm = i - fh
	dr = az + fh
	goto c9
dH:
	cg = ce
	goto dI
dJ:
	fj = cg
	goto dK
dO:
	iu = m.G0
	N = iu - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = S
	gd = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = gd | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = gd | base.I64_extend_i32_u(N+12)
	Fn8594(m, 16778292, N+16, 19778628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	fl = az + (1 - ce) + aA
	goto c8
dM:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(cc+aA))))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(fk+aA))))
	if is == it {
		aA = aA + 1
		goto dL
	}
	goto dP
cV:
	ft = T
	goto cW
dQ:
	r = ge
	goto b
X:
	fw = ch + cb
	if uint32(fw) < uint32(cd) {
		fv = fw
		O = ch
		goto cX
	}
	goto dQ
cY:
	ch = O + i
	goto X
dR:
	if T == 0 {
		e = O
		goto a
	}
	iB = m.G0
	P = iB - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = fu
	gf = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = gf | base.I64_extend_i32_u(P+8)
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = gf | base.I64_extend_i32_u(P+12)
	Fn8594(m, 16778292, P+16, 19778628)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	ch = O + (1 - T) + aC
	goto X
c0:
	if uint32(i) <= uint32(fu) {
		goto dR
	}
	bn = T
dS:
	if bn == 0 {
		e = O
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(cc+ds+bn))))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(bm+ds+O+bn))))
	if iz == iA {
		bn = bn + -1
		goto dS
	}
	ch = O + iw
	goto X
Q:
	j = du + aD
	if uint32(c) <= uint32(j) {
		goto aq
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(f+j))))
	if iF != 58 {
		goto aq
	}
	if j == 0 {
		dv = 1
		goto ar
	}
	iG = m.G0
	bp = iG - 16
	m.G0 = bp
	if 1 <= uint32(j) {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = 0
	iH = Fn12730(m, bp+12, 4, j)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	if iH != 0 {
		goto dU
	}
	fK = iI
dV:
	bq = fK
dW:
	m.G0 = bp + 16
	if bq == 0 {
		goto dX
	}
	if j == 0 {
		dv = bq
		goto ar
	}
	base.MemoryCopy(m, bq, f, j)
	dv = bq
ar:
	br = j + 1
	if uint32(c) <= uint32(br) {
		goto dY
	}
	iK = int32(*(*int8)(unsafe.Add(a, uint32(f+br))))
	if iK < -64 {
		goto dZ
	}
dY:
	s = c - br
	if s != 0 {
		goto d0
	}
	gg = 1
d1:
	f7 = s
	f8 = 1
	gi = gg | base.I64_extend_i32_u(s)<<32
	f9 = dv
	dD = j
	goto ag
cO:
	fy = (U + 3) & -4
	if fy == U {
		goto d2
	}
	cj = fy - U
	ck = 0
d3:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(U+ck))))
	if iD == 58 {
		du = ck
		goto Q
	}
	fz = ck + 1
	if cj != fz {
		ck = fz
		goto d3
	}
	fA = bo + -8
	if uint32(fA) < uint32(cj) {
		aE = cj
		goto as
	}
	fB = cj
	fC = fA
d4:
	cl = fB
d5:
	fD = 16843008
	fE = U + cl
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = 976894522
	fH = *(*int32)(unsafe.Add(a, uint32(fE+4)))
	fI = -2139062144
	if (fD-(fF^fG)|fF)&(fD-(fH^fG)|fH)&fI != fI {
		aE = cl
		goto as
	}
	dt = cl + 8
	if uint32(dt) <= uint32(fC) {
		cl = dt
		goto d5
	}
	aE = dt
as:
	if bo == aE {
		goto i
	}
	cm = 0
d6:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(U+aE+cm))))
	if iE == 58 {
		goto d7
	}
	fJ = cm + 1
	if c-aE-aD != fJ {
		cm = fJ
		goto d6
	}
	goto i
d2:
	fB = 0
	fC = bo + -8
	goto d4
d7:
	du = cm + aE
	goto Q
aq:
	fM = j + 1
	if uint32(fM) <= uint32(c) {
		aD = fM
		goto cN
	}
	goto i
d8:
	Fn8571(m, 1, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	Fn8571(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	iJ = Fn12722(m, j)
	a = m.M
	bq = iJ
	goto dW
dU:
	fK = 0
	goto dV
dZ:
	Fn11158(m, f, c, br, c, 19781228)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	iL = m.G0
	bs = iL - 16
	m.G0 = bs
	if 1 <= uint32(s) {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = 0
	iM = Fn12730(m, bs+12, 4, s)
	a = m.M
	iN = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if iM != 0 {
		goto ea
	}
	fL = iN
eb:
	cn = fL
ec:
	m.G0 = bs + 16
	if cn == 0 {
		goto d8
	}
	if s == 0 {
		goto ed
	}
	base.MemoryCopy(m, cn, f+br, s)
ed:
	gg = base.I64_extend_i32_u(cn)
	goto d1
d9:
	iO = Fn12722(m, s)
	a = m.M
	cn = iO
	goto ec
ea:
	fL = 0
	goto eb
R:
	k = dx + aF
	if uint32(c) <= uint32(k) {
		goto at
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(f+k))))
	if iS != 61 {
		goto at
	}
	bu = b + 16
	if k != 0 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bu))) = 4294967296
ef:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bv = k + 1
	if uint32(c) <= uint32(bv) {
		goto eg
	}
	iW = int32(*(*int8)(unsafe.Add(a, uint32(f+bv))))
	if iW < -64 {
		goto eh
	}
eg:
	bw = b + 16
	W = c - bv
	if W != 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bw))) = 4294967296
ej:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aI = iX
	aJ = iT
	aK = 0
	aQ = jk
	aL = a1
	aM = a5
	aN = bN
	aO = iU
	aP = iV
	goto c
cR:
	fO = (V + 3) & -4
	if fO == V {
		goto ek
	}
	cp = fO - V
	cq = 0
el:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(V+cq))))
	if iQ == 61 {
		dx = cq
		goto R
	}
	fP = cq + 1
	if cp != fP {
		cq = fP
		goto el
	}
	fQ = bt + -8
	if uint32(fQ) < uint32(cp) {
		aG = cp
		goto au
	}
	fR = cp
	fS = fQ
em:
	cr = fR
en:
	fT = 16843008
	fU = V + cr
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = 1027423549
	fX = *(*int32)(unsafe.Add(a, uint32(fU+4)))
	fY = -2139062144
	if (fT-(fV^fW)|fV)&(fT-(fX^fW)|fX)&fY != fY {
		aG = cr
		goto au
	}
	dw = cr + 8
	if uint32(dw) <= uint32(fS) {
		cr = dw
		goto en
	}
	aG = dw
au:
	if bt == aG {
		goto j
	}
	cs = 0
eo:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(V+aG+cs))))
	if iR == 61 {
		goto ep
	}
	fZ = cs + 1
	if c-aG-aF != fZ {
		cs = fZ
		goto eo
	}
	goto j
ek:
	fR = 0
	fS = bt + -8
	goto em
ep:
	dx = cs + aG
	goto R
at:
	f0 = k + 1
	if uint32(f0) <= uint32(c) {
		aF = f0
		goto cQ
	}
	goto j
ee:
	dy = Fn12722(m, k)
	a = m.M
	if dy == 0 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = dy
	*(*int32)(unsafe.Add(a, uint32(bu))) = k
	if k == 0 {
		goto er
	}
	base.MemoryCopy(m, dy, f, k)
er:
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = k
	goto ef
eq:
	Fn8633(m, 1, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	Fn11158(m, f, c, bv, c, 19781212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	dz = Fn12722(m, W)
	a = m.M
	if dz == 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(bw))) = W
	if W == 0 {
		goto et
	}
	base.MemoryCopy(m, dz, f+bv, W)
et:
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = W
	goto ej
es:
	Fn8633(m, 1, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	dA = Fn12723(m, c)
	a = m.M
	if dA == 0 {
		goto eu
	}
	if c == 0 {
		goto ev
	}
	base.MemoryCopy(m, dA, f, c)
ev:
	aI = c
	aJ = dA
	aK = f1
	aQ = r
	aL = a1
	aM = a5
	aN = bN
	aO = c
	aP = f2
	goto c
eu:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	if uint32(e) < uint32(c) {
		goto ew
	}
	if e != c {
		goto av
	}
ex:
	iZ = m.G0
	bx = iZ - 16
	m.G0 = bx
	if 1 <= uint32(e) {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = 0
	i0 = Fn12730(m, bx+12, 4, e)
	a = m.M
	i1 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if i0 != 0 {
		goto ez
	}
	f4 = i1
eA:
	by = f4
eB:
	m.G0 = bx + 16
	if by == 0 {
		goto eC
	}
	if e == 0 {
		goto eD
	}
	base.MemoryCopy(m, by, f, e)
eD:
	f5 = e + 2
	if f5 != 0 {
		aH = f5
		dB = by
		goto cJ
	}
	dC = by
	ct = 0
	goto ai
av:
	Fn11158(m, f, c, 0, e, 19781244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	iY = int32(*(*int8)(unsafe.Add(a, uint32(f+e))))
	if -65 < iY {
		goto ex
	}
	goto av
eC:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	i2 = Fn12722(m, e)
	a = m.M
	by = i2
	goto eB
ez:
	f4 = 0
	goto eA
ah:
	Fn11158(m, f, c, aH, c, 19781260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	i3 = int32(*(*int8)(unsafe.Add(a, uint32(f+aH))))
	if i3 <= -65 {
		goto ah
	}
	dC = dB
	ct = aH
	goto ai
cL:
	i4 = m.G0
	bz = i4 - 16
	m.G0 = bz
	if 1 <= uint32(t) {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = 0
	i5 = Fn12730(m, bz+12, 4, t)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	if i5 != 0 {
		goto eF
	}
	f6 = i6
eG:
	cu = f6
eH:
	m.G0 = bz + 16
	if cu == 0 {
		goto ay
	}
	if t == 0 {
		goto eI
	}
	base.MemoryCopy(m, cu, f+ct, t)
eI:
	gh = base.I64_extend_i32_u(cu)
	goto cM
eE:
	i7 = Fn12722(m, t)
	a = m.M
	cu = i7
	goto eH
eF:
	f6 = 0
	goto eG
}
