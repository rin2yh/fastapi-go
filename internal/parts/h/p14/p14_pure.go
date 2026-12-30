//go:build !arm64 && !amd64

package p14

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p13"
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
	fn = Fn4493(m)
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
	fE = Fn4493(m)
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
	f6 = Fn4493(m)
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
	gx = Fn4493(m)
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
	g0 = Fn4493(m)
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
	hs = Fn4493(m)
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
	hG = Fn4493(m)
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
	ir = Fn4493(m)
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
	iH = Fn4493(m)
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
	v = Fn5197(m, i1, 28)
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
	I = Fn5197(m, fA, cw)
	a = m.M
	if I != 0 {
		goto aH
	}
	fB = Fn4493(m)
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
		fo = Fn4493(m)
		a = m.M
		h = 0
		goto g
	}
	bl = bk + 12
	H = Fn5197(m, fm, bl)
	a = m.M
	if H != 0 {
		goto aL
	}
	fp = Fn4493(m)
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
		fF = Fn4493(m)
		a = m.M
		d = 0
		goto h
	}
	bs = br + 12
	J = Fn5197(m, fD, bs)
	a = m.M
	if J != 0 {
		goto aP
	}
	fG = Fn4493(m)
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
	h9 = Fn4493(m)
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
		f7 = Fn4493(m)
		a = m.M
		b = 0
		goto i
	}
	bw = bv + 12
	L = Fn5197(m, f5, bw)
	a = m.M
	if L != 0 {
		goto a3
	}
	f8 = Fn4493(m)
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
	N = Fn5197(m, gu, di)
	a = m.M
	if N != 0 {
		goto ba
	}
	gv = Fn4493(m)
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
		gy = Fn4493(m)
		a = m.M
		f = 0
		goto j
	}
	bD = bC + 12
	O = Fn5197(m, gw, bD)
	a = m.M
	if O != 0 {
		goto be
	}
	gz = Fn4493(m)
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
	he = Fn4493(m)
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
		g1 = Fn4493(m)
		a = m.M
		k = 0
		goto k
	}
	bI = bH + 12
	Q = Fn5197(m, gZ, bI)
	a = m.M
	if Q != 0 {
		goto bp
	}
	g2 = Fn4493(m)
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
		hf = Fn4493(m)
		a = m.M
		l = 0
		goto t
	}
	bO = bN + 12
	S = Fn5197(m, hd, bO)
	a = m.M
	if S != 0 {
		goto bt
	}
	hg = Fn4493(m)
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
		ht = Fn4493(m)
		a = m.M
		n = 0
		goto l
	}
	bR = bQ + 12
	U = Fn5197(m, hr, bR)
	a = m.M
	if U != 0 {
		goto bx
	}
	hu = Fn4493(m)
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
		hH = Fn4493(m)
		a = m.M
		g = 0
		goto m
	}
	bX = bW + 12
	W = Fn5197(m, hF, bX)
	a = m.M
	if W != 0 {
		goto bB
	}
	hI = Fn4493(m)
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
	aa = Fn5197(m, in, eJ)
	a = m.M
	if aa != 0 {
		goto bG
	}
	io = Fn4493(m)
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
		ia = Fn4493(m)
		a = m.M
		p = 0
		goto s
	}
	b3 = b2 + 12
	Y = Fn5197(m, h8, b3)
	a = m.M
	if Y != 0 {
		goto bK
	}
	ib = Fn4493(m)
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
	ai = Fn5197(m, iY, fg)
	a = m.M
	if ai != 0 {
		goto bM
	}
	iZ = Fn4493(m)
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
	ag = Fn5197(m, iU, fd)
	a = m.M
	if ag != 0 {
		goto bO
	}
	iV = Fn4493(m)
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
	ah = Fn5197(m, iW, fe)
	a = m.M
	if ah != 0 {
		goto bQ
	}
	iX = Fn4493(m)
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
	ad = Fn5197(m, iE, eY)
	a = m.M
	if ad != 0 {
		goto bS
	}
	iF = Fn4493(m)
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
		is = Fn4493(m)
		a = m.M
		q = 0
		goto n
	}
	b7 = b6 + 12
	ac = Fn5197(m, iq, b7)
	a = m.M
	if ac != 0 {
		goto bW
	}
	it = Fn4493(m)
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
		iI = Fn4493(m)
		a = m.M
		r = 0
		goto p
	}
	cc = cb + 12
	ae = Fn5197(m, iG, cc)
	a = m.M
	if ae != 0 {
		goto b0
	}
	iJ = Fn4493(m)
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
func Fn245(m *base.Module, l0 int32) int32 {
	a := m.M
	var fu, f, a3, a4, v, J, a5, a6, fv, a7, a8, a9, ba, fw, g, fx int32
	var bb, bc, d, w, K, bd, be, fy, bf, bg, bh, bi, fz, fA, fB, bj int32
	var bk, fC, x, L, bl, bm, fD, bn, bo, bp, bq, fE, fF, br, bs, bt int32
	var fG, fH, fI, ak, fJ, bu, fK, bv, al, bw, bx, fL, fM, fN, by, am int32
	var bz, fO, bA, an, fP, fQ, fR, bB, fS, bC, l, bD, fT, bE, fU, bF int32
	var bG, bH, bI, fV, bJ, bK, fW, fX, fY, bL, ao, bM, fZ, bN, ap, f0 int32
	var f1, f2, bO, f3, bP, y, bQ, f4, bR, bS, aq, bT, bU, f5, f6, f7 int32
	var ar, f8, bV, f9, bW, N, bX, z, O, bY, bZ, ga, b0, b1, b2, b3 int32
	var gb, gc, gd, b4, b5, ge, gf, gg, b6, gh, b7, gi, A, b8, gj, b9 int32
	var as, B, P, ca, cb, gk, cc, cd, ce, cf, gl, gm, cg, Q, gn, gp int32
	var gq, ch, ci, cj, gr, gs, gt, at, gu, ck, gv, cl, cm, cn, co, gw int32
	var gx, gy, cp, gz, cq, gA, R, cr, gB, cs, C, ct, au, D, E, gC int32
	var cu, gD, cv, gE, cw, cx, F, cy, cz, cA, cB, gF, gG, gH, av, gI int32
	var cC, gJ, cD, cE, cF, cG, cH, gK, gL, gM, cI, gN, cJ, gO, S, cK int32
	var gP, c, h, T, gQ, gR, aw, gS, ax, n, gT, e, cL, cM, i, cN int32
	var U, V, gU, W, gV, gW, gX, gY, cO, gZ, g0, cP, g1, ay, cQ, X int32
	var cR, cS, g2, g3, cT, Y, g4, g5, az, g6, g7, g8, o, g9, aA, cU int32
	var p, aB, aC, cV, ha, cW, hb, hc, hd, he, hf, cX, cY, cZ, hg, c0 int32
	var hh, hi, Z, hj, aa, hk, hl, c1, c2, aD, hm, aE, c3, hn, c4, ho int32
	var c5, hp, c6, hq, hr, hs, ht, hu, G, hv, aF, j, c7, c8, hw, hx int32
	var hy, aG, hz, c9, hA, da, db, dc, dd, H, ab, de, df, hB, dg, dh int32
	var di, dj, hC, hD, dk, dl, hE, hF, dm, dn, do, hG, dp, hH, hI, dq int32
	var hJ, hK, dr, hL, ds, hM, dt, aH, du, hN, hO, hP, dv, hQ, hR, dw int32
	var hS, dx, aI, dy, hT, hU, hV, dz, dA, dB, hW, aJ, dC, dD, dE, dF int32
	var hX, dG, hY, dH, hZ, dI, h0, dJ, h1, h2, h3, aK, h4, q, h5, h6 int32
	var dK, dL, h7, h8, dM, h9, ia, ib, ic, dN, r, dO, id, ie, ig, aL int32
	var ih, dP, ii, dQ, ac, ij, ik, ad, il, dR, im, dS, dT, in, dU, io int32
	var aM, dV, dW, dX, dY, ip, dZ, iq, d0, ir, d1, d2, is, it, I, d3 int32
	var d4, iu, iv, iw, d5, ix, d6, d7, iy, d8, iz, iA, d9, iB, iC, iD int32
	var aN, iE, s, iF, iG, ea, eb, iH, iI, ec, iJ, iK, iL, iM, ed, t int32
	var ee, iN, iO, iP, aO, iQ, ef, iR, eg, ae, iS, af, iT, eh, iU, ei int32
	var ej, iV, ek, iW, aP, el, em, en, eo, iX, ep, iY, eq, iZ, er, i0 int32
	var es, ag, aQ, et, i1, eu, ev, ew, ex, i2, i3, i4, i5, i6, ey, aR int32
	var ez, i7, eA, eB, i8, i9, eC, ja, eD, jb, eE, jc, jd, eF, eG, je int32
	var jf, jg, aS, jh, eH, ji, eI, eJ, aT, k, eK, jj, jk, eL, jl, eM int32
	var jm, eN, aU, eO, jn, jo, jp, eP, jq, jr, eQ, js, eR, aV, eS, jt int32
	var ju, jv, eT, eU, eV, jw, aW, eW, eX, eY, eZ, jx, e0, jy, e1, jz int32
	var e2, jA, e3, e4, e5, jB, jC, jD, aX, jE, e6, jF, e7, e8, jG, e9 int32
	var ah, ai, fa, fb, fc, fd, u, fe, jH, jI, ff, jJ, jK, fg, jL, jM int32
	var fh, jN, jO, aj, aY, fi, fj, fk, aZ, fl, jP, jQ, a0, fm, fn, fo int32
	var a1, fp, jR, a2, jS, fq, jT, fr, jU, fs, b, ft, jV int32
	_, _, _, _, _, _, _, _, _, _, _, _ = gp, gR, gS, gT, hn, hr, ht, hX, ip, iy, iX, jx
	fu = m.G0
	f = fu - 32
	m.G0 = f
	a3 = l0 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4 + 1
	if a4 == 4000 {
		goto v
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if v != 0 {
		goto Y
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	g = 0
	fx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fx != 0 {
		b = g
		goto a
	}
	bb = l0 + 88
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bc == 4000 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if w != 0 {
		goto Z
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fw = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, fw, 16891482)
	a = m.M
	goto w
Y:
	J = m.G0
	a5 = *(*int32)(unsafe.Add(a, uint32(v+788)))
	a6 = 8192
	if uint32(a5+a6) < uint32(J) {
		ba = 0
		goto aa
	}
	fv = *(*int32)(unsafe.Add(a, uint32(v+792)))
	if fv != 0 {
		a8 = 1
		a9 = a5
		goto ab
	}
	Fn4007(m, v)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(v+788)))
	a8 = base.B2i32(uint32(J) <= uint32(a7+a6))
	a9 = a7
ab:
	ba = a8 & base.B2i32(uint32(a9+-16384) <= uint32(J))
aa:
	m.G0 = J
	if ba == 0 {
		goto w
	}
	goto v
a:
	ft = l0 + 88
	jV = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = jV + -1
	m.G0 = f + 32
	return b
y:
	fA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fA == 0 {
		goto ac
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	G = fB
d:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = G + -1
z:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	hv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hv != 0 {
		b = g
		goto a
	}
	aF = Fn165(m, l0)
	a = m.M
	if aF == 0 {
		goto m
	}
	j = Fn242(m, l0)
	a = m.M
	if j == 0 {
		goto m
	}
	c7 = 12
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hw = *(*int32)(unsafe.Add(a, uint32(l0+c7)))
	if c8 != hw {
		aG = c8
		goto ad
	}
	hx = Fn64(m, l0)
	a = m.M
	if hx < 0 {
		goto ae
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aG = hy
ad:
	hz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c9 = *(*int32)(unsafe.Add(a, uint32(hz+aG<<2)))
	hA = *(*int32)(unsafe.Add(a, uint32(c9)))
	if hA != c7 {
		da = 0
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aG + 1
	da = c9
af:
	db = da
ag:
	if db == 0 {
		goto m
	}
	dc = l0 + 88
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd + 1
	if dd == 4000 {
		goto A
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if H != 0 {
		goto ah
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fz = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, fz, 16891482)
	a = m.M
	goto y
Z:
	K = m.G0
	bd = *(*int32)(unsafe.Add(a, uint32(w+788)))
	be = 8192
	if uint32(bd+be) < uint32(K) {
		bi = 0
		goto ai
	}
	fy = *(*int32)(unsafe.Add(a, uint32(w+792)))
	if fy != 0 {
		bg = 1
		bh = bd
		goto aj
	}
	Fn4007(m, w)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(w+788)))
	bg = base.B2i32(uint32(K) <= uint32(bf+be))
	bh = bf
aj:
	bi = bg & base.B2i32(uint32(bh+-16384) <= uint32(K))
ai:
	m.G0 = K
	if bi == 0 {
		goto y
	}
	goto x
b:
	b = 0
	goto a
ac:
	bj = l0 + 88
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk + 1
	fC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bk == 4000 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if x != 0 {
		goto ak
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	fF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fF != 0 {
		goto e
	}
	br = Fn271(m, l0)
	a = m.M
	if br == 0 {
		goto e
	}
	bs = 12
	bt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	fG = *(*int32)(unsafe.Add(a, uint32(l0+bs)))
	if bt != fG {
		ak = bt
		goto al
	}
	fH = Fn64(m, l0)
	a = m.M
	if fH < 0 {
		goto am
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ak = fI
al:
	fJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bu = *(*int32)(unsafe.Add(a, uint32(fJ+ak<<2)))
	fK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if fK != bs {
		bv = 0
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ak + 1
	bv = bu
an:
	al = bv
ao:
	if al == 0 {
		goto e
	}
	bw = l0 + 88
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx + 1
	if bx == 4000 {
		goto ap
	}
	fL = Fn5331(m)
	a = m.M
	fM = Fn4006(m, fL, 1)
	a = m.M
	if fM == 0 {
		goto aq
	}
ap:
	Fn95(m, l0)
	a = m.M
aq:
	fN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fN != 0 {
		goto f
	}
	by = l0 + 8
	am = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = Fn277(m, l0)
	a = m.M
	if bz == 0 {
		goto n
	}
	fO = Fn70(m, l0, 12)
	a = m.M
	if fO == 0 {
		goto n
	}
	bA = Fn278(m, l0)
	a = m.M
	if bA == 0 {
		goto n
	}
	an = Fn121(m, l0, bz, bA)
	a = m.M
	if an == 0 {
		goto ar
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fP == 0 {
		l = an
		goto g
	}
ar:
	fQ = Fn4469(m)
	a = m.M
	if fQ == 0 {
		l = an
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
f:
	l = 0
g:
	bD = l0 + 88
	fT = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = fT + -1
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = br
	bE = l0 + 88
	fU = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	bS = bF
as:
	aq = l0 + 88
	*(*int32)(unsafe.Add(a, uint32(aq))) = bS + -1
	bT = 12
	bU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0+bT)))
	if bU != f5 {
		ar = bU
		goto at
	}
	f6 = Fn64(m, l0)
	a = m.M
	if f6 < 0 {
		goto au
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = f7
at:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bV = *(*int32)(unsafe.Add(a, uint32(f8+ar<<2)))
	f9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if f9 != bT {
		bW = 0
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ar + 1
	bW = bV
av:
	N = bW
aw:
	if N == 0 {
		goto z
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bX + 1
	if bX == 4000 {
		goto D
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if z != 0 {
		goto ax
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, fE, 16891482)
	a = m.M
	goto C
ak:
	L = m.G0
	bl = *(*int32)(unsafe.Add(a, uint32(x+788)))
	bm = 8192
	if uint32(bl+bm) < uint32(L) {
		bq = 0
		goto ay
	}
	fD = *(*int32)(unsafe.Add(a, uint32(x+792)))
	if fD != 0 {
		bo = 1
		bp = bl
		goto az
	}
	Fn4007(m, x)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(x+788)))
	bo = base.B2i32(uint32(L) <= uint32(bn+bm))
	bp = bn
az:
	bq = bo & base.B2i32(uint32(bp+-16384) <= uint32(L))
ay:
	m.G0 = L
	if bq == 0 {
		goto C
	}
	goto B
aA:
	bI = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(bI))) = fC
	fV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fV == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = d
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bH + -2
	goto b
e:
	bG = l0 + 88
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH + -1
	goto aA
am:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	al = 0
	goto ao
n:
	*(*int32)(unsafe.Add(a, uint32(by))) = am
	fR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fR != 0 {
		goto f
	}
	bB = Fn277(m, l0)
	a = m.M
	if bB != 0 {
		l = bB
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = am
	fS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fS != 0 {
		goto f
	}
	bC = Fn278(m, l0)
	a = m.M
	if bC != 0 {
		l = bC
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = am
	goto f
aB:
	bJ = l0 + 88
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK + 1
	if bK == 4000 {
		goto aC
	}
	fW = Fn5331(m)
	a = m.M
	fX = Fn4006(m, fW, 1)
	a = m.M
	if fX == 0 {
		goto aD
	}
aC:
	Fn95(m, l0)
	a = m.M
aD:
	fY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fY != 0 {
		goto h
	}
	bL = l0 + 8
	ao = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = Fn277(m, l0)
	a = m.M
	if bM == 0 {
		goto o
	}
	fZ = Fn70(m, l0, 12)
	a = m.M
	if fZ == 0 {
		goto o
	}
	bN = Fn278(m, l0)
	a = m.M
	if bN == 0 {
		goto o
	}
	ap = Fn121(m, l0, bM, bN)
	a = m.M
	if ap == 0 {
		goto aE
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f0 == 0 {
		y = ap
		goto i
	}
aE:
	f1 = Fn4469(m)
	a = m.M
	if f1 == 0 {
		y = ap
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
h:
	y = 0
i:
	bQ = l0 + 88
	f4 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = f4 + -1
	bR = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if y == 0 {
		G = bR
		goto d
	}
	bS = bR
	goto as
o:
	*(*int32)(unsafe.Add(a, uint32(bL))) = ao
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f2 != 0 {
		goto h
	}
	bO = Fn277(m, l0)
	a = m.M
	if bO != 0 {
		y = bO
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ao
	f3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f3 != 0 {
		goto h
	}
	bP = Fn278(m, l0)
	a = m.M
	if bP != 0 {
		y = bP
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ao
	goto h
au:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = 0
	goto aw
E:
	gc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gc == 0 {
		goto aF
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	G = gd
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gb = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, gb, 16891482)
	a = m.M
	goto E
ax:
	O = m.G0
	bY = *(*int32)(unsafe.Add(a, uint32(z+788)))
	bZ = 8192
	if uint32(bY+bZ) < uint32(O) {
		b3 = 0
		goto aG
	}
	ga = *(*int32)(unsafe.Add(a, uint32(z+792)))
	if ga != 0 {
		b1 = 1
		b2 = bY
		goto aH
	}
	Fn4007(m, z)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(z+788)))
	b1 = base.B2i32(uint32(O) <= uint32(b0+bZ))
	b2 = b0
aH:
	b3 = b1 & base.B2i32(uint32(b2+-16384) <= uint32(O))
aG:
	m.G0 = O
	if b3 == 0 {
		goto E
	}
	goto D
aF:
	b4 = l0 + 88
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5 + 1
	if b5 == 4000 {
		goto aI
	}
	ge = Fn5331(m)
	a = m.M
	gf = Fn4006(m, ge, 1)
	a = m.M
	if gf == 0 {
		goto aJ
	}
aI:
	Fn95(m, l0)
	a = m.M
aJ:
	gg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gg != 0 {
		A = 0
		goto F
	}
	b6 = l0 + 8
	gh = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = Fn241(m, l0)
	a = m.M
	if b7 == 0 {
		goto aK
	}
	gi = Fn68(m, 0, 5, l0, 22)
	a = m.M
	if gi != 0 {
		A = b7
		goto F
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b6))) = gh
	A = 0
F:
	b8 = l0 + 88
	gj = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = gj + -1
	b9 = l0 + 88
	as = *(*int32)(unsafe.Add(a, uint32(b9)))
	if A == 0 {
		G = as
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = as + 1
	if as == 4000 {
		goto G
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if B != 0 {
		goto aL
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	gm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gm != 0 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = Fn2579(m, 4)
	a = m.M
	if Q != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	gp = Fn1228(m, gn)
	a = m.M
c:
	hu = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	G = hu + -1
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gl = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, gl, 16891482)
	a = m.M
	goto H
aL:
	P = m.G0
	ca = *(*int32)(unsafe.Add(a, uint32(B+788)))
	cb = 8192
	if uint32(ca+cb) < uint32(P) {
		cf = 0
		goto aN
	}
	gk = *(*int32)(unsafe.Add(a, uint32(B+792)))
	if gk != 0 {
		cd = 1
		ce = ca
		goto aO
	}
	Fn4007(m, B)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(B+788)))
	cd = base.B2i32(uint32(P) <= uint32(cc+cb))
	ce = cc
aO:
	cf = cd & base.B2i32(uint32(ce+-16384) <= uint32(P))
aN:
	m.G0 = P
	if cf == 0 {
		goto H
	}
	goto G
aM:
	gq = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gq != 0 {
		goto c
	}
	ch = 0
	ci = 12
	cj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gr = *(*int32)(unsafe.Add(a, uint32(l0+ci)))
	if cj != gr {
		at = cj
		goto aP
	}
	gs = Fn64(m, l0)
	a = m.M
	if gs < 0 {
		goto aQ
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = gt
aP:
	gu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ck = *(*int32)(unsafe.Add(a, uint32(gu+at<<2)))
	gv = *(*int32)(unsafe.Add(a, uint32(ck)))
	if gv != ci {
		cl = 0
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = at + 1
	cl = ck
aR:
	cm = cl
aS:
	if cm == 0 {
		c = ch
		h = Q
		T = cg
		goto j
	}
	cn = l0 + 88
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co + 1
	if co == 4000 {
		goto aT
	}
	gw = Fn5331(m)
	a = m.M
	gx = Fn4006(m, gw, 1)
	a = m.M
	if gx == 0 {
		goto aU
	}
aT:
	Fn95(m, l0)
	a = m.M
aU:
	gy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gy != 0 {
		R = 0
		goto I
	}
	cp = l0 + 8
	gz = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = Fn241(m, l0)
	a = m.M
	if cq == 0 {
		goto aV
	}
	gA = Fn68(m, 0, 5, l0, 22)
	a = m.M
	if gA != 0 {
		R = cq
		goto I
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(cp))) = gz
	R = 0
I:
	cr = l0 + 88
	gB = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = gB + -1
	if R == 0 {
		c = ch
		h = Q
		T = cg
		goto j
	}
	cs = 1
	C = Q
	ct = R
	au = 0
	D = cs
	E = cs
aW:
	gC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gC == 0 {
		goto J
	}
	cu = 0
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = *(*int32)(unsafe.Add(a, uint32(gD+88)))
	if cv == cu {
		cw = cu
		goto aX
	}
	gE = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	cw = gE
aX:
	if cw == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2582(m, C)
	a = m.M
	goto c
aY:
	Fn2582(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	hs = *(*int32)(unsafe.Add(a, _consts[0]))
	ht = Fn1228(m, hs)
	a = m.M
	goto c
aZ:
	Fn2582(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	hq = *(*int32)(unsafe.Add(a, _consts[0]))
	hr = Fn1228(m, hq)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T
	gQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto a0
	}
	gR = Fn4493(m)
	a = m.M
	e = 0
p:
	if e == 0 {
		goto aY
	}
	if c < 1 {
		goto K
	}
	cL = c & 3
	if uint32(c) < 4 {
		cQ = 0
		goto a1
	}
	cM = 0
	i = cM
	cN = cM
a2:
	U = 4
	V = e + U
	gU = *(*int32)(unsafe.Add(a, uint32(V)))
	W = h + i
	gV = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(gU+i))) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(V)))
	gX = *(*int32)(unsafe.Add(a, uint32(W+U)))
	*(*int32)(unsafe.Add(a, uint32(gW+i+U))) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(V)))
	cO = 8
	gZ = *(*int32)(unsafe.Add(a, uint32(W+cO)))
	*(*int32)(unsafe.Add(a, uint32(gY+i+cO))) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(V)))
	cP = 12
	g1 = *(*int32)(unsafe.Add(a, uint32(W+cP)))
	*(*int32)(unsafe.Add(a, uint32(g0+i+cP))) = g1
	ay = cN + U
	if c&2147483644 != ay {
		i = i + 16
		cN = ay
		goto a2
	}
	if cL == 0 {
		goto K
	}
	cQ = ay
a1:
	X = cQ << 2
	cR = cL
a3:
	cS = 4
	g2 = *(*int32)(unsafe.Add(a, uint32(e+cS)))
	g3 = *(*int32)(unsafe.Add(a, uint32(h+X)))
	*(*int32)(unsafe.Add(a, uint32(g2+X))) = g3
	cT = cR + -1
	if cT != 0 {
		X = X + cS
		cR = cT
		goto a3
	}
K:
	Fn2582(m, h)
	a = m.M
	Y = l0 + 88
	g4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = g4 + -1
	if e != 0 {
		goto a4
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	az = Fn3888(m, 1, g5)
	a = m.M
	if az != 0 {
		goto a5
	}
	Z = 0
q:
	hj = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = hj + -1
	if Z == 0 {
		goto z
	}
	aa = 0
	hk = *(*int32)(unsafe.Add(a, _consts[2]))
	hl = *(*int32)(unsafe.Add(a, uint32(N+12)))
	c1 = 16
	c2 = *(*int32)(unsafe.Add(a, uint32(N+c1)))
	aD = -5
	hm = m.G0
	aE = hm - c1
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = aa
	if c2 == aD {
		goto a6
	}
	c3 = c2 + 1
a7:
	hn = Fn89(m, l0, hk, hl, c3, aD, -5, 16880150, aa)
	a = m.M
	m.G0 = aE + 16
	c4 = 0
	ho = *(*int32)(unsafe.Add(a, _consts[0]))
	c5 = *(*int32)(unsafe.Add(a, uint32(ho+88)))
	if c5 == c4 {
		c6 = c4
		goto a8
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c5+4)))
	c6 = hp
a8:
	if c6 == 0 {
		b = aa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = aa
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cm = 0
	goto aS
a9:
	c = D
	h = F
	T = cz
	goto j
J:
	if D+-1 != E {
		F = C
		cy = E
		goto ba
	}
	cx = Fn2581(m, C, E<<3)
	a = m.M
	if cx == 0 {
		goto aZ
	}
	F = cx
	cy = E << 1
ba:
	*(*int32)(unsafe.Add(a, uint32(F+au))) = ct
	cz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cA = 12
	cB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gF = *(*int32)(unsafe.Add(a, uint32(l0+cA)))
	if cB != gF {
		av = cB
		goto bb
	}
	gG = Fn64(m, l0)
	a = m.M
	if gG < 0 {
		goto bc
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	av = gH
bb:
	gI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cC = *(*int32)(unsafe.Add(a, uint32(gI+av<<2)))
	gJ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if gJ != cA {
		cD = 0
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = av + 1
	cD = cC
bd:
	cE = cD
be:
	if cE == 0 {
		c = D
		h = F
		T = cz
		goto j
	}
	cF = 1
	cG = l0 + 88
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH + cF
	if cH == 4000 {
		goto bf
	}
	gK = Fn5331(m)
	a = m.M
	gL = Fn4006(m, gK, 1)
	a = m.M
	if gL == 0 {
		goto bg
	}
bf:
	Fn95(m, l0)
	a = m.M
bg:
	gM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if gM != 0 {
		S = 0
		goto L
	}
	cI = l0 + 8
	gN = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = Fn241(m, l0)
	a = m.M
	if cJ == 0 {
		goto bh
	}
	gO = Fn68(m, 0, 5, l0, 22)
	a = m.M
	if gO != 0 {
		S = cJ
		goto L
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(cI))) = gN
	S = 0
L:
	cK = l0 + 88
	gP = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = gP + -1
	if S != 0 {
		C = F
		ct = S
		au = au + 4
		D = D + cF
		E = cy
		goto aW
	}
	goto a9
bc:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cE = 0
	goto be
a0:
	if c != 0 {
		goto bi
	}
	aw = 0
bj:
	if !(uint32(aw) < 4294967284) {
		gS = Fn4493(m)
		a = m.M
		e = 0
		goto p
	}
	ax = aw + 12
	n = Fn5197(m, gQ, ax)
	a = m.M
	if n != 0 {
		goto bk
	}
	gT = Fn4493(m)
	a = m.M
	e = 0
	goto p
bi:
	aw = c<<2 + -4
	goto bj
bk:
	if ax == 0 {
		goto bl
	}
	base.MemoryFill(m, n, int32(0), ax)
bl:
	*(*int32)(unsafe.Add(a, uint32(n+4))) = n + 8
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	e = n
	goto p
a4:
	g7 = *(*int32)(unsafe.Add(a, uint32(e)))
	g8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = Fn3888(m, g7+1, g8)
	a = m.M
	if o != 0 {
		goto bm
	}
	Z = 0
	goto q
a5:
	g6 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = A
	Z = az
	goto q
bm:
	g9 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = A
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if aA < 2 {
		goto M
	}
	if aA == 2 {
		cY = 1
		goto bn
	}
	cU = aA + -1
	p = 4
	aB = 0
bo:
	aC = 4
	cV = o + aC
	ha = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = e + aC
	hb = *(*int32)(unsafe.Add(a, uint32(cW)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb+p+-4)))
	*(*int32)(unsafe.Add(a, uint32(ha+p))) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(cV)))
	he = *(*int32)(unsafe.Add(a, uint32(cW)))
	hf = *(*int32)(unsafe.Add(a, uint32(he+p)))
	*(*int32)(unsafe.Add(a, uint32(hd+p+aC))) = hf
	cX = aB + 2
	if cU&-2 != cX {
		p = p + 8
		aB = cX
		goto bo
	}
	if cU&1 == 0 {
		goto M
	}
	cY = aB + 3
bn:
	cZ = 4
	hg = *(*int32)(unsafe.Add(a, uint32(o+cZ)))
	c0 = cY << 2
	hh = *(*int32)(unsafe.Add(a, uint32(e+cZ)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh+c0+-4)))
	*(*int32)(unsafe.Add(a, uint32(hg+c0))) = hi
M:
	Z = o
	goto q
a6:
	c3 = aD
	goto a7
m:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	h0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if h0 != 0 {
		b = g
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dJ != h1 {
		aK = dJ
		goto bp
	}
	h2 = Fn64(m, l0)
	a = m.M
	if h2 < 0 {
		goto bq
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aK = h3
bp:
	h4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(h4+aK<<2)))
	h5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if h5 != 1 {
		dN = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aK + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	dK = Fn793(m, h6)
	a = m.M
	if dK != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = 0
r:
	if r == 0 {
		goto k
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	id = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dO != id {
		aL = dO
		goto bs
	}
	ie = Fn64(m, l0)
	a = m.M
	if ie < 0 {
		goto bt
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aL = ig
bs:
	ih = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dP = *(*int32)(unsafe.Add(a, uint32(ih+aL<<2)))
	ii = *(*int32)(unsafe.Add(a, uint32(dP)))
	if ii != 22 {
		dQ = 0
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aL + 1
	dQ = dP
bu:
	ac = dQ
bv:
	if ac == 0 {
		goto k
	}
	ij = Fn165(m, l0)
	a = m.M
	if ij == 0 {
		goto k
	}
	ik = Fn242(m, l0)
	a = m.M
	if ik == 0 {
		goto k
	}
	ad = 0
	il = *(*int32)(unsafe.Add(a, _consts[2]))
	dR = 20
	im = *(*int32)(unsafe.Add(a, uint32(r+dR)))
	dS = 24
	dT = *(*int32)(unsafe.Add(a, uint32(r+dS)))
	in = *(*int32)(unsafe.Add(a, uint32(ac+dR)))
	dU = *(*int32)(unsafe.Add(a, uint32(ac+dS)))
	io = m.G0
	aM = io - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = ad
	dV = -5
	if dT == dV {
		goto bw
	}
	dW = dT + 1
bx:
	dX = -5
	if dU == dX {
		goto by
	}
	dY = dU + 1
bz:
	ip = Fn89(m, l0, il, im, dW, in, dY, 16977510, ad)
	a = m.M
	m.G0 = aM + 16
	dZ = 0
	iq = *(*int32)(unsafe.Add(a, _consts[0]))
	d0 = *(*int32)(unsafe.Add(a, uint32(iq+88)))
	if d0 == dZ {
		d1 = dZ
		goto bA
	}
	ir = *(*int32)(unsafe.Add(a, uint32(d0+4)))
	d1 = ir
bA:
	if d1 == 0 {
		b = ad
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = ad
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	db = 0
	goto ag
O:
	hD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hD != 0 {
		goto P
	}
	dk = l0 + 8
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	hE = Fn244(m, l0)
	a = m.M
	if hE != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = dl
	hF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hF != 0 {
		goto P
	}
	dm = Fn165(m, l0)
	a = m.M
	if dm == 0 {
		goto R
	}
	dn = Fn242(m, l0)
	a = m.M
	if dn == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(f))) = dm
Q:
	dp = l0 + 88
	hH = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = hH + -1
	hI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if hI == 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	hC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4467(m, hC, 16891482)
	a = m.M
	goto O
ah:
	ab = m.G0
	de = *(*int32)(unsafe.Add(a, uint32(H+788)))
	df = 8192
	if uint32(de+df) < uint32(ab) {
		dj = 0
		goto bD
	}
	hB = *(*int32)(unsafe.Add(a, uint32(H+792)))
	if hB != 0 {
		dh = 1
		di = de
		goto bE
	}
	Fn4007(m, H)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(H+788)))
	dh = base.B2i32(uint32(ab) <= uint32(dg+df))
	di = dg
bE:
	dj = dh & base.B2i32(uint32(di+-16384) <= uint32(ab))
bD:
	m.G0 = ab
	if dj == 0 {
		goto O
	}
	goto A
bB:
	dq = 0
	hJ = *(*int32)(unsafe.Add(a, _consts[2]))
	hK = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	dr = *(*int32)(unsafe.Add(a, uint32(aF+24)))
	if j != 0 {
		goto bF
	}
	ds = -1
bG:
	hM = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dt = *(*int32)(unsafe.Add(a, uint32(hM+ds<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(dt+8)))
	if aH == 0 {
		goto bH
	}
	du = *(*int32)(unsafe.Add(a, uint32(aH)))
	if du != 0 {
		goto bI
	}
bH:
	hN = *(*int32)(unsafe.Add(a, uint32(dt+4)))
	dv = hN
bJ:
	hQ = *(*int32)(unsafe.Add(a, uint32(dv+28)))
	if j != 0 {
		goto bK
	}
	dw = -1
bL:
	hS = *(*int32)(unsafe.Add(a, uint32(j+4)))
	dx = *(*int32)(unsafe.Add(a, uint32(hS+dw<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(dx+8)))
	if aI == 0 {
		goto bM
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dy != 0 {
		goto bN
	}
bM:
	hT = *(*int32)(unsafe.Add(a, uint32(dx+4)))
	dz = hT
bO:
	dA = *(*int32)(unsafe.Add(a, uint32(dz+32)))
	dB = 0
	hW = m.G0
	aJ = hW - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = dB
	dC = -5
	if dr == dC {
		goto bP
	}
	dD = dr + 1
bQ:
	dE = -5
	if dA == dE {
		goto bR
	}
	dF = dA + 1
bS:
	hX = Fn89(m, l0, hJ, hK, dD, hQ, dF, 16923518, dB)
	a = m.M
	m.G0 = aJ + 16
	dG = 0
	hY = *(*int32)(unsafe.Add(a, _consts[0]))
	dH = *(*int32)(unsafe.Add(a, uint32(hY+88)))
	if dH == dG {
		dI = dG
		goto bT
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dH+4)))
	dI = hZ
bT:
	if dI == 0 {
		b = dq
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = dq
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = dl
	goto Q
P:
	do = l0 + 88
	hG = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = hG + -1
	goto bC
bF:
	hL = *(*int32)(unsafe.Add(a, uint32(j)))
	ds = hL + -1
	goto bG
bI:
	hO = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO+du<<2+-4)))
	dv = hP
	goto bJ
bK:
	hR = *(*int32)(unsafe.Add(a, uint32(j)))
	dw = hR + -1
	goto bL
bN:
	hU = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU+dy<<2+-4)))
	dz = hV
	goto bO
bP:
	dD = dC
	goto bQ
bR:
	dF = dE
	goto bS
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	d2 = l0 + 60
	is = *(*int32)(unsafe.Add(a, uint32(d2)))
	if is != 0 {
		b = g
		goto a
	}
	it = m.G0
	I = it - 16
	m.G0 = I
	d3 = l0 + 88
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4 + 1
	if d4 == 4000 {
		goto bU
	}
	iu = Fn5331(m)
	a = m.M
	iv = Fn4006(m, iu, 1)
	a = m.M
	if iv == 0 {
		goto bV
	}
bU:
	Fn95(m, l0)
	a = m.M
bV:
	iw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if iw != 0 {
		goto S
	}
	d5 = l0 + 8
	ix = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = Fn244(m, l0)
	a = m.M
	if d6 == 0 {
		goto T
	}
	d7 = Fn70(m, l0, 12)
	a = m.M
	if d7 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(I))) = d6
	iy = Fn96(m, l0, I)
	a = m.M
S:
	d8 = l0 + 88
	iz = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = iz + -1
	m.G0 = I + 16
	iA = *(*int32)(unsafe.Add(a, uint32(d2)))
	if iA == 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto b
bq:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = 0
	goto r
N:
	r = dN
	goto r
br:
	dL = Fn75(m, l0, dK)
	a = m.M
	if dL == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		r = 0
		goto r
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	h8 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	dM = 20
	h9 = *(*int32)(unsafe.Add(a, uint32(q+dM)))
	ia = *(*int32)(unsafe.Add(a, uint32(q+24)))
	ib = *(*int32)(unsafe.Add(a, uint32(l0+dM)))
	ic = Fn3795(m, dL, 1, h7, h8, h9, ia, ib)
	a = m.M
	dN = ic
	goto N
bt:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = 0
	goto bv
bw:
	dW = dV
	goto bx
by:
	dY = dX
	goto bz
T:
	*(*int32)(unsafe.Add(a, uint32(d5))) = ix
	goto S
bW:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d9 != iB {
		aN = d9
		goto bX
	}
	iC = Fn64(m, l0)
	a = m.M
	if iC < 0 {
		goto bY
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aN = iD
bX:
	iE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(iE+aN<<2)))
	iF = *(*int32)(unsafe.Add(a, uint32(s)))
	if iF != 1 {
		ed = 0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aN + 1
	iG = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ea = Fn793(m, iG)
	a = m.M
	if ea != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
s:
	if t == 0 {
		goto t
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ee != iN {
		aO = ee
		goto b0
	}
	iO = Fn64(m, l0)
	a = m.M
	if iO < 0 {
		goto b1
	}
	iP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aO = iP
b0:
	iQ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ef = *(*int32)(unsafe.Add(a, uint32(iQ+aO<<2)))
	iR = *(*int32)(unsafe.Add(a, uint32(ef)))
	if iR != 22 {
		eg = 0
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aO + 1
	eg = ef
b2:
	ae = eg
b3:
	if ae == 0 {
		goto t
	}
	iS = Fn66(m, 1, 20, l0)
	a = m.M
	if iS == 0 {
		goto t
	}
	af = 0
	iT = *(*int32)(unsafe.Add(a, _consts[2]))
	eh = 20
	iU = *(*int32)(unsafe.Add(a, uint32(t+eh)))
	ei = 24
	ej = *(*int32)(unsafe.Add(a, uint32(t+ei)))
	iV = *(*int32)(unsafe.Add(a, uint32(ae+eh)))
	ek = *(*int32)(unsafe.Add(a, uint32(ae+ei)))
	iW = m.G0
	aP = iW - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = af
	el = -5
	if ej == el {
		goto b4
	}
	em = ej + 1
b5:
	en = -5
	if ek == en {
		goto b6
	}
	eo = ek + 1
b7:
	iX = Fn89(m, l0, iT, iU, em, iV, eo, 16862542, af)
	a = m.M
	m.G0 = aP + 16
	ep = 0
	iY = *(*int32)(unsafe.Add(a, _consts[0]))
	eq = *(*int32)(unsafe.Add(a, uint32(iY+88)))
	if eq == ep {
		er = ep
		goto b8
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(eq+4)))
	er = iZ
b8:
	if er == 0 {
		b = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = af
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	i0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if i0 != 0 {
		b = g
		goto a
	}
	es = Fn244(m, l0)
	a = m.M
	if es == 0 {
		goto V
	}
	ag = Fn242(m, l0)
	a = m.M
	if ag == 0 {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(es+8)))
	if aQ == 0 {
		goto W
	}
	et = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if et < 2 {
		goto W
	}
	if ag != 0 {
		goto b9
	}
	eu = -1
ca:
	ev = 2
	ew = 4
	ex = *(*int32)(unsafe.Add(a, uint32(aQ+et<<(uint(ev)%32)+ew)))
	i2 = *(*int32)(unsafe.Add(a, uint32(ex+24)))
	i3 = *(*int32)(unsafe.Add(a, uint32(ex+20)))
	i4 = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[2]))
	i6 = *(*int32)(unsafe.Add(a, uint32(ag+ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(i6+eu<<(uint(ev)%32))))
	aR = *(*int32)(unsafe.Add(a, uint32(ey+8)))
	if aR == i4 {
		goto cb
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aR)))
	if ez != 0 {
		goto cc
	}
cb:
	eA = ey + 4
cd:
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	i8 = *(*int32)(unsafe.Add(a, uint32(eB+28)))
	i9 = *(*int32)(unsafe.Add(a, uint32(eB+32)))
	Fn131(m, l0, i5, i3, i2, i8, i9, 16923518, 0)
	a = m.M
W:
	eC = 0
	ja = *(*int32)(unsafe.Add(a, _consts[0]))
	eD = *(*int32)(unsafe.Add(a, uint32(ja+88)))
	if eD == eC {
		eE = eC
		goto ce
	}
	jb = *(*int32)(unsafe.Add(a, uint32(eD+4)))
	eE = jb
ce:
	if eE == 0 {
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
bY:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
	goto s
U:
	t = ed
	goto s
bZ:
	eb = Fn75(m, l0, ea)
	a = m.M
	if eb == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		t = 0
		goto s
	}
	iH = *(*int32)(unsafe.Add(a, uint32(s+12)))
	iI = *(*int32)(unsafe.Add(a, uint32(s+16)))
	ec = 20
	iJ = *(*int32)(unsafe.Add(a, uint32(s+ec)))
	iK = *(*int32)(unsafe.Add(a, uint32(s+24)))
	iL = *(*int32)(unsafe.Add(a, uint32(l0+ec)))
	iM = Fn3795(m, eb, 1, iH, iI, iJ, iK, iL)
	a = m.M
	ed = iM
	goto U
b1:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ae = 0
	goto b3
b4:
	em = el
	goto b5
b6:
	eo = en
	goto b7
V:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	jc = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jc != 0 {
		b = g
		goto a
	}
	jd = Fn244(m, l0)
	a = m.M
	if jd == 0 {
		goto l
	}
	eF = 12
	eG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	je = *(*int32)(unsafe.Add(a, uint32(l0+eF)))
	if eG != je {
		aS = eG
		goto cf
	}
	jf = Fn64(m, l0)
	a = m.M
	if jf < 0 {
		goto cg
	}
	jg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = jg
cf:
	jh = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eH = *(*int32)(unsafe.Add(a, uint32(jh+aS<<2)))
	ji = *(*int32)(unsafe.Add(a, uint32(eH)))
	if ji != eF {
		eI = 0
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aS + 1
	eI = eH
ch:
	eJ = eI
ci:
	if eJ == 0 {
		goto l
	}
	aT = Fn165(m, l0)
	a = m.M
	if aT == 0 {
		goto l
	}
	k = Fn242(m, l0)
	a = m.M
	if k == 0 {
		goto l
	}
	eK = 0
	jj = *(*int32)(unsafe.Add(a, _consts[2]))
	jk = *(*int32)(unsafe.Add(a, uint32(aT+20)))
	eL = *(*int32)(unsafe.Add(a, uint32(aT+24)))
	if k != 0 {
		goto cj
	}
	eM = -1
ck:
	jm = *(*int32)(unsafe.Add(a, uint32(k+4)))
	eN = *(*int32)(unsafe.Add(a, uint32(jm+eM<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(eN+8)))
	if aU == 0 {
		goto cl
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eO != 0 {
		goto cm
	}
cl:
	jn = *(*int32)(unsafe.Add(a, uint32(eN+4)))
	eP = jn
cn:
	jq = *(*int32)(unsafe.Add(a, uint32(eP+28)))
	if k != 0 {
		goto co
	}
	eQ = -1
cp:
	js = *(*int32)(unsafe.Add(a, uint32(k+4)))
	eR = *(*int32)(unsafe.Add(a, uint32(js+eQ<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(eR+8)))
	if aV == 0 {
		goto cq
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eS != 0 {
		goto cr
	}
cq:
	jt = *(*int32)(unsafe.Add(a, uint32(eR+4)))
	eT = jt
cs:
	eU = *(*int32)(unsafe.Add(a, uint32(eT+32)))
	eV = 0
	jw = m.G0
	aW = jw - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = eV
	eW = -5
	if eL == eW {
		goto ct
	}
	eX = eL + 1
cu:
	eY = -5
	if eU == eY {
		goto cv
	}
	eZ = eU + 1
cw:
	jx = Fn89(m, l0, jj, jk, eX, jq, eZ, 16923518, eV)
	a = m.M
	m.G0 = aW + 16
	e0 = 0
	jy = *(*int32)(unsafe.Add(a, _consts[0]))
	e1 = *(*int32)(unsafe.Add(a, uint32(jy+88)))
	if e1 == e0 {
		e2 = e0
		goto cx
	}
	jz = *(*int32)(unsafe.Add(a, uint32(e1+4)))
	e2 = jz
cx:
	if e2 == 0 {
		b = eK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = eK
	goto a
b9:
	i1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	eu = i1 + -1
	goto ca
cc:
	i7 = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	eA = i7 + ez<<2 + -4
	goto cd
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	jA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jA != 0 {
		b = g
		goto a
	}
	e3 = Fn244(m, l0)
	a = m.M
	if e3 == 0 {
		goto u
	}
	e4 = 12
	e5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jB = *(*int32)(unsafe.Add(a, uint32(l0+e4)))
	if e5 != jB {
		aX = e5
		goto cy
	}
	jC = Fn64(m, l0)
	a = m.M
	if jC < 0 {
		goto cz
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = jD
cy:
	jE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(jE+aX<<2)))
	jF = *(*int32)(unsafe.Add(a, uint32(e6)))
	if jF != e4 {
		e7 = 0
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aX + 1
	e7 = e6
cA:
	e8 = e7
cB:
	if e8 == 0 {
		goto u
	}
	jG = Fn244(m, l0)
	a = m.M
	if jG == 0 {
		goto u
	}
	e9 = 16789375
	ah = *(*int32)(unsafe.Add(a, uint32(e3+12)))
	if ah == 0 {
		a1 = e9
		goto X
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai < 1 {
		a1 = e9
		goto X
	}
	fa = ai & 3
	fb = 0
	if uint32(ai) < 4 {
		fi = fb
		fj = fb
		goto cC
	}
	fc = 0
	fd = fc
	u = ah + 20
	fe = fc
cD:
	jH = *(*int32)(unsafe.Add(a, uint32(u+-12)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	if jI != 0 {
		goto cE
	}
	ff = 1
cF:
	jJ = *(*int32)(unsafe.Add(a, uint32(u+-8)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if jK != 0 {
		goto cG
	}
	fg = 1
cH:
	jL = *(*int32)(unsafe.Add(a, uint32(u+-4)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	if jM != 0 {
		goto cI
	}
	fh = 1
cJ:
	jN = *(*int32)(unsafe.Add(a, uint32(u)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	if jO != 0 {
		goto cK
	}
	aj = 1
cL:
	aY = fe + 4
	if ai&2147483644 != aY {
		fd = aj
		u = u + 16
		fe = aY
		goto cD
	}
	if fa == 0 {
		fn = aj
		goto cM
	}
	fi = aj
	fj = aY
cC:
	fk = fi
	aZ = fj<<2 + ah + 8
	fl = fa
cN:
	jP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	if jQ != 0 {
		goto cO
	}
	a0 = 1
cP:
	fm = fl + -1
	if fm != 0 {
		fk = a0
		aZ = aZ + 4
		fl = fm
		goto cN
	}
	fn = a0
cM:
	if fn != 0 {
		goto cQ
	}
	fo = 16789375
cR:
	a1 = fo
X:
	fp = 0
	jR = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = Fn88(m, l0, jR, fp, a1, fp)
	a = m.M
	if a2 == 0 {
		goto cS
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jS == 0 {
		b = a2
		goto a
	}
cS:
	fq = 0
	jT = *(*int32)(unsafe.Add(a, _consts[0]))
	fr = *(*int32)(unsafe.Add(a, uint32(jT+88)))
	if fr == fq {
		fs = fq
		goto cT
	}
	jU = *(*int32)(unsafe.Add(a, uint32(fr+4)))
	fs = jU
cT:
	if fs == 0 {
		b = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
cg:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eJ = 0
	goto ci
cj:
	jl = *(*int32)(unsafe.Add(a, uint32(k)))
	eM = jl + -1
	goto ck
cm:
	jo = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo+eO<<2+-4)))
	eP = jp
	goto cn
co:
	jr = *(*int32)(unsafe.Add(a, uint32(k)))
	eQ = jr + -1
	goto cp
cr:
	ju = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju+eS<<2+-4)))
	eT = jv
	goto cs
ct:
	eX = eW
	goto cu
cv:
	eZ = eY
	goto cw
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto b
cz:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e8 = 0
	goto cB
cE:
	ff = fd
	goto cF
cG:
	fg = ff
	goto cH
cI:
	fh = fg
	goto cJ
cK:
	aj = fh
	goto cL
cO:
	a0 = fk
	goto cP
cQ:
	fo = 16880095
	goto cR
}
func Fn1827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(S))) = 16937622
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 2114
	eC = *(*int32)(unsafe.Add(a, _consts[0]))
	eD = *(*int32)(unsafe.Add(a, _consts[3]))
	eE = Fn4459(m, eC, eD, 16855515, S)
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
	eF = *(*int32)(unsafe.Add(a, _consts[4]))
	av = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[5])))
	if av < 1 {
		goto m
	}
	eG = base.I32_div_u_s(av, int32(90))
	eH = base.I32_div_u_s(T+-11, int32(10))
	if uint32(eH) < uint32(eG) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = av
	eI = *(*int32)(unsafe.Add(a, _consts[6]))
	eJ = Fn4454(m, eI, 16792886, u+32)
	a = m.M
	d = D
	goto a
n:
	Fn2323(m, c)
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
	Fn2323(m, k)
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
	fF = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, fF, 16845704)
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
	fS = *(*int32)(unsafe.Add(a, _consts[4]))
	aW = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[5])))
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
	Fn2323(m, b)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aW
	fT = *(*int32)(unsafe.Add(a, _consts[6]))
	fU = Fn4454(m, fT, 16792886, u+16)
	a = m.M
	d = D
	goto a
m:
	if uint32(Z) < 8008 {
		goto l
	}
	U = Fn3310(m, 16876086)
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
	I = Fn2348(m, k, 16877347)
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
	eZ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, eZ, 16835362)
	a = m.M
	goto d
ab:
	eK = Fn4799(m, U)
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
	Fn2323(m, U)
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
	eP = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4466(m, aa, eP, 16896653)
	a = m.M
	c = eO
	goto e
ae:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = u
	eQ = Fn2373(m, I)
	a = m.M
	if eQ != 0 {
		goto ah
	}
	eR = *(*int32)(unsafe.Add(a, uint32(I+4)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR+12)))
	*(*int32)(unsafe.Add(a, uint32(V))) = eS
	eT = 0
	eU = *(*int32)(unsafe.Add(a, _consts[8]))
	eV = Fn4459(m, aa, eU, 16904163, V)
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
	Fn2323(m, I)
	a = m.M
	c = ab
	goto e
ah:
	eW = Fn910(m, aa, I, 16963679, u)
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
	Fn2323(m, k)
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
	fl = Fn778(m, l3, i)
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
	e3 = Fn3247(m, l2, ac, 57)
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
	Fn3299(m, ff, bR, c, bS, J)
	a = m.M
	bT = l2 + 20
	fg = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = fg + J
	bU = bS
	goto A
z:
	bQ = -1
	fd = Fn3247(m, l2, J, aw)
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
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[9])))
	if am == fH {
		goto B
	}
	fI = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[9]))) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[10]))) = fJ + -1
	Fn2386(m, am)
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
	W = Fn2589(m, cv<<2+12)
	a = m.M
	if W == 0 {
		fK = Fn4493(m)
		a = m.M
		b = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(W+4))) = 19610276
	cw = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < cw {
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = cw + 1
a0:
	Fn2386(m, W)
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
	Fn4587(m, Y)
	a = m.M
a6:
	if cJ&8 == 0 {
		goto D
	}
	fN = Fn4669(m, Y)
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
	Fn2323(m, b)
	a = m.M
	d = aU
	goto a
D:
	fO = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	fP = Fn5362(m)
	a = m.M
	if fP == 0 {
		goto F
	}
	fQ = Fn5336(m)
	a = m.M
	if fO != fQ {
		goto F
	}
	fR = Fn7546(m, Y)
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
	ea = *(*int32)(unsafe.Add(a, _consts[12]))
	if ea == 0 {
		goto bf
	}
	hX = *(*int32)(unsafe.Add(a, _consts[13]))
	hY = m.T0[ea].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, hX)
	a = m.M
bf:
	eb = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if eb&4 == 0 {
		goto bg
	}
	hZ = Fn4585(m, b)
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
	h3 = *(*int32)(unsafe.Add(a, _consts[4]))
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
	f2 = Fn778(m, l3, e)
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
	Fn2323(m, b)
	a = m.M
	d = a2
	goto a
G:
	cY = -1
	fY = Fn3247(m, l2, e, 57)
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
	Fn2323(m, b)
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
	O = 19697544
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
	Fn2323(m, b)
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
		f6 = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, f6, 16782917)
		a = m.M
		O = f5
		goto h
	}
	if !(uint32(e) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(c4))%32)))) {
		f7 = Fn4493(m)
		a = m.M
		O = f7
		goto h
	}
	F = Fn2589(m, 20+c4*(e+1))
	a = m.M
	if F == 0 {
		f8 = Fn4493(m)
		a = m.M
		O = f8
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 19646544
	c5 = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < c5 {
		goto by
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = c5 + 1
by:
	Fn2386(m, F)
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
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	eh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[10])))
	if !(99 < uint32(eh)) {
		h7 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[9])))
		*(*int32)(unsafe.Add(a, uint32(b))) = h7
		*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[10]))) = eh + 1
		*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[9]))) = b
		goto f
	}
b2:
	Fn2592(m, b)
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
func Fn1909(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = 19674560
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
	Fn2323(m, b3)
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
	he = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, he, 16845704)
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
	gI = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, gI, 16845704)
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
	Fn4587(m, A)
	a = m.M
ao:
	if ck&8 == 0 {
		goto v
	}
	gR = Fn4669(m, A)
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
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[9])))
	if X == gK {
		goto y
	}
	gL = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[9]))) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[10]))) = gM + -1
	Fn2386(m, X)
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
	z = Fn2589(m, cf<<2+12)
	a = m.M
	if z == 0 {
		gN = Fn4493(m)
		a = m.M
		g = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = 19610276
	cg = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < cg {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = cg + 1
as:
	Fn2386(m, z)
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
	Fn4587(m, C)
	a = m.M
av:
	if cu&8 == 0 {
		goto z
	}
	g6 = Fn4669(m, C)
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
	Fn4587(m, B)
	a = m.M
az:
	if cn&8 == 0 {
		goto B
	}
	gY = Fn4669(m, B)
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
	gT = Fn5362(m)
	a = m.M
	if gT == 0 {
		goto D
	}
	gU = Fn5336(m)
	a = m.M
	if gS != gU {
		goto D
	}
	gV = Fn7546(m, A)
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
	g0 = Fn5362(m)
	a = m.M
	if g0 == 0 {
		goto E
	}
	g1 = Fn5336(m)
	a = m.M
	if gZ != g1 {
		goto E
	}
	g2 = Fn7546(m, B)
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
	g8 = Fn5362(m)
	a = m.M
	if g8 == 0 {
		goto G
	}
	g9 = Fn5336(m)
	a = m.M
	if g7 != g9 {
		goto G
	}
	ha = Fn7546(m, C)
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
	u = Fn1781(m, dH)
	a = m.M
	if u == 0 {
		ar = dG
		goto i
	}
	ao = Fn1781(m, an)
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
	Fn2323(m, u)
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
	h6 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, h6, 16845704)
	a = m.M
	j = h5
H:
	if j == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = Fn1909(m, bG, bH)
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
	h = Fn1909(m, bI, bJ)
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
	Fn2323(m, j)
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
	Fn2323(m, aN)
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
	Fn2323(m, aO)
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
	Fn2323(m, aP)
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
	Fn2323(m, aQ)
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
	hm = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, hm, 16845704)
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
	i = Fn1909(m, o, d)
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
	di = *(*int32)(unsafe.Add(a, _consts[12]))
	if di == 0 {
		bg = ba
		goto a3
	}
	hA = *(*int32)(unsafe.Add(a, _consts[13]))
	hB = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, i, 1, hA)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(cS)))
	bg = hC
a3:
	if bg&4 == 0 {
		goto a4
	}
	hD = Fn4585(m, i)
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
	hH = *(*int32)(unsafe.Add(a, _consts[4]))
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
	ds = *(*int32)(unsafe.Add(a, _consts[12]))
	if ds == 0 {
		goto a5
	}
	hM = *(*int32)(unsafe.Add(a, _consts[13]))
	hN = m.T0[ds].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, hM)
	a = m.M
a5:
	dt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if dt&4 == 0 {
		goto a6
	}
	hO = Fn4585(m, d)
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
	hS = *(*int32)(unsafe.Add(a, _consts[4]))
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
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9])))
	if ac == hg {
		goto N
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[9]))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[10]))) = hi + -1
	Fn2386(m, ac)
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
	E = Fn2589(m, cJ<<2+12)
	a = m.M
	if E == 0 {
		hj = Fn4493(m)
		a = m.M
		e = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(E+4))) = 19610276
	cK = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < cK {
		goto bd
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = cK + 1
bd:
	Fn2386(m, E)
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
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[9])))
	if ae == ho {
		goto O
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[9]))) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[10]))) = hq + -1
	Fn2386(m, ae)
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
	F = Fn2589(m, cN<<2+12)
	a = m.M
	if F == 0 {
		hr = Fn4493(m)
		a = m.M
		d = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 19610276
	cO = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < cO {
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = cO + 1
bh:
	Fn2386(m, F)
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
	Fn2323(m, e)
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
	Fn2323(m, d)
	a = m.M
	c = bd
	goto a
a4:
	if 15 < uint32(bg) {
		goto bi
	}
	ak = *(*int32)(unsafe.Add(a, _consts[4]))
	do = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[10])))
	if !(99 < uint32(do)) {
		hL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
		*(*int32)(unsafe.Add(a, uint32(i))) = hL
		*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[10]))) = do + 1
		*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9]))) = i
		goto e
	}
bi:
	Fn2592(m, i)
	a = m.M
	goto e
a6:
	if 15 < uint32(dt) {
		goto bj
	}
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	dz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[10])))
	if !(99 < uint32(dz)) {
		hW = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[9])))
		*(*int32)(unsafe.Add(a, uint32(d))) = hW
		*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[10]))) = dz + 1
		*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[9]))) = d
		goto f
	}
bj:
	Fn2592(m, d)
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
	v = Fn1781(m, d1)
	a = m.M
	if v == 0 {
		aw = d0
		goto k
	}
	at = Fn1781(m, as)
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
	Fn2323(m, v)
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
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[9])))
	if ay == h8 {
		goto U
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[9]))) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[10]))) = ia + -1
	Fn2386(m, ay)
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
	J = Fn2589(m, ei<<2+12)
	a = m.M
	if J == 0 {
		ib = Fn4493(m)
		a = m.M
		j = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 19610276
	ej = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < ej {
		goto bH
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = ej + 1
bH:
	Fn2386(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+8))) = 1
	bF = J
	goto bE
bF:
	ei = w
	goto bG
s:
	Fn1885(m, bH)
	a = m.M
	Fn1885(m, bJ)
	a = m.M
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	aJ = Fn1909(m, n, aI)
	a = m.M
	Fn1885(m, n)
	a = m.M
	Fn1885(m, aI)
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
	Fn1885(m, aJ)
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
	Fn2323(m, fK)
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
	e2 = *(*int32)(unsafe.Add(a, _consts[12]))
	if e2 == 0 {
		bM = eC
		goto bW
	}
	ip = *(*int32)(unsafe.Add(a, _consts[13]))
	iq = m.T0[e2].(func(*base.Module, int32, int32, int32) int32)(m, h, 1, ip)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bM = ir
bW:
	if bM&4 == 0 {
		goto bX
	}
	is = Fn4585(m, h)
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
	iw = *(*int32)(unsafe.Add(a, _consts[4]))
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
	fy = *(*int32)(unsafe.Add(a, _consts[12]))
	if fy == 0 {
		bS = bP
		goto b2
	}
	iI = *(*int32)(unsafe.Add(a, _consts[13]))
	iJ = m.T0[fy].(func(*base.Module, int32, int32, int32) int32)(m, f, 1, iI)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bS = iK
b2:
	if bS&4 == 0 {
		goto b3
	}
	iL = Fn4585(m, f)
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
	iP = *(*int32)(unsafe.Add(a, _consts[4]))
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
	n = Fn1858(m, bG, bI)
	a = m.M
	if n == 0 {
		goto b
	}
	Fn1885(m, bG)
	a = m.M
	Fn1885(m, bI)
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
	aE = *(*int32)(unsafe.Add(a, _consts[4]))
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[10])))
	if !(99 < uint32(e8)) {
		iA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[9])))
		*(*int32)(unsafe.Add(a, uint32(h))) = iA
		*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[10]))) = e8 + 1
		*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[9]))) = h
		goto g
	}
b5:
	Fn2592(m, h)
	a = m.M
	goto g
b3:
	if 15 < uint32(bS) {
		goto b6
	}
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	fE = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[10])))
	if !(99 < uint32(fE)) {
		iT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[9])))
		*(*int32)(unsafe.Add(a, uint32(f))) = iT
		*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[10]))) = fE + 1
		*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[9]))) = f
		goto h
	}
b6:
	Fn2592(m, f)
	a = m.M
	goto h
b4:
	fH = Fn1858(m, bH, bJ)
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
func Fn2338(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aL, aM, i, dA, aN, aO, dB, j, dC, aP, aQ, aR, U, aS, aT, k int32
	var dD, dE, l, dF, aU, aV, aW, V, n, o, dG, aX, aY, dH, b, dI int32
	var aZ, a0, W, dJ, a1, dK, X, dL, a2, a3, dM, Y, a4, dN, a5, Z int32
	var dO, a6, dP, a7, dQ, a8, dR, aa, a9, dS, ba, dT, dU, ab, bb, c int32
	var h, bc, bd, dV, dW, be, bf, bg, bh, bi, dX, bj, dY, bk, dZ, d0 int32
	var bl, bm, ac, bn, bo, p, d1, d2, q, d3, bp, bq, br, ad, bs, bt int32
	var r, d4, d5, s, d6, bu, bv, bw, ae, bx, by, t, d7, d8, u, d9 int32
	var bz, bA, bB, af, bC, bD, v, ea, eb, w, ec, bE, bF, bG, ag, bH int32
	var bI, ah, ed, ee, bJ, ai, bK, bL, x, ef, eg, y, eh, bM, bN, bO int32
	var aj, bP, bQ, z, ei, ej, A, ek, bR, bS, bT, ak, bU, bV, B, el int32
	var em, C, en, bW, bX, bY, al, bZ, b0, D, eo, ep, E, eq, b1, b2 int32
	var b3, am, b4, b5, F, er, es, G, et, b6, b7, b8, an, b9, ca, H int32
	var eu, ev, I, ew, cb, cc, cd, ao, ce, cf, J, ex, ey, K, ez, cg int32
	var ch, ci, ap, cj, ck, aq, eA, eB, cl, ar, cm, cn, as, eC, eD, co int32
	var at, cp, cq, L, eE, eF, N, eG, cr, cs, ct, au, cu, cv, d, eH int32
	var eI, eJ, cw, cx, av, cy, eK, cz, eL, cA, eM, eN, cB, eO, eP, cC int32
	var cD, cE, aw, cF, cG, e, eQ, eR, eS, cH, cI, ax, cJ, eT, cK, eU int32
	var cL, eV, eW, cM, eX, eY, cN, cO, cP, ay, cQ, cR, O, eZ, e0, P int32
	var e1, cS, cT, cU, az, cV, cW, aA, e2, e3, cX, aB, cY, cZ, aC, e4 int32
	var e5, c0, aD, c1, c2, aE, e6, e7, c3, aF, c4, c5, Q, e8, e9, R int32
	var fa, c6, c7, c8, aG, c9, da, f, fb, fc, fd, db, dc, aH, dd, fe int32
	var de, ff, df, fg, fh, dg, fi, fj, dh, di, dj, aI, dk, dl, g, fk int32
	var fl, fm, dm, dn, aJ, do, fn, dp, fo, dq, fp, fq, dr, fr, fs, ds int32
	var dt, du, aK, dv, dw, S, ft, fu, T, fv, dx, dy, dz int32
	_, _ = dU, d0
	aL = m.G0
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM == 0 {
		goto w
	}
	i = aM
x:
	dA = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dA
	aN = 4
	aO = l0 + aN
	dB = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = dB + -1
	j = *(*int32)(unsafe.Add(a, uint32(i+aN)))
	dC = *(*int32)(unsafe.Add(a, uint32(j+160)))
	m.T0[dC].(func(*base.Module, int32))(m, i)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto b
	}
	Fn2323(m, j)
	a = m.M
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aR != 0 {
		i = aR
		goto x
	}
w:
	if l1 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = -1
y:
	U = l0 + 8
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if aS == 0 {
		goto z
	}
	aT = l0 + 12
	k = aS
A:
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = dE + -1
	l = *(*int32)(unsafe.Add(a, uint32(k+4)))
	dF = *(*int32)(unsafe.Add(a, uint32(l+160)))
	m.T0[dF].(func(*base.Module, int32))(m, k)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto c
	}
	Fn2323(m, l)
	a = m.M
c:
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	if aW != 0 {
		k = aW
		goto A
	}
z:
	if l1 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = -1
B:
	V = 0
C:
	n = l0 + 24 + V<<3
a:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto D
	}
	dG = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	aX = 4
	aY = n + aX
	dH = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = dH + -1
	b = *(*int32)(unsafe.Add(a, uint32(o+aX)))
	dI = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[dI].(func(*base.Module, int32))(m, o)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aZ {
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	if a0 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dJ = *(*int32)(unsafe.Add(a, uint32(W+84)))
	a1 = dJ & 16384
	dK = *(*int32)(unsafe.Add(a, uint32(W+24)))
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	dL = *(*int32)(unsafe.Add(a, uint32(X+788)))
	a2 = (aL - dL) >> 13
	if 1 < a2 {
		goto d
	}
	if a1 == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(W+164)))
	if a3 == 0 {
		goto e
	}
	dM = m.T0[a3].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if dM != 0 {
		goto e
	}
	aa = 0
f:
	a9 = X + 116
	dS = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = b
	*(*int32)(unsafe.Add(a, uint32(b+-8))) = aa | dS
	goto a
E:
	ac = l0 + 184
	bn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bn == 0 {
		goto F
	}
	bo = l0 + 188
	p = bn
G:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = d2 + -1
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	d3 = *(*int32)(unsafe.Add(a, uint32(q+160)))
	m.T0[d3].(func(*base.Module, int32))(m, p)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto g
	}
	Fn2323(m, q)
	a = m.M
g:
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	if br != 0 {
		p = br
		goto G
	}
F:
	if l1 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+188))) = -1
H:
	ad = l0 + 192
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bs == 0 {
		goto I
	}
	bt = l0 + 196
	r = bs
J:
	d4 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = d5 + -1
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(s+160)))
	m.T0[d6].(func(*base.Module, int32))(m, r)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto h
	}
	Fn2323(m, s)
	a = m.M
h:
	bw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bw != 0 {
		r = bw
		goto J
	}
I:
	if l1 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+196))) = -1
K:
	ae = l0 + 200
	bx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bx == 0 {
		goto L
	}
	by = l0 + 204
	t = bx
M:
	d7 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = d8 + -1
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(u+160)))
	m.T0[d9].(func(*base.Module, int32))(m, t)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	if bA != 0 {
		goto i
	}
	Fn2323(m, u)
	a = m.M
i:
	bB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bB != 0 {
		t = bB
		goto M
	}
L:
	if l1 == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+204))) = -1
N:
	af = l0 + 208
	bC = *(*int32)(unsafe.Add(a, uint32(af)))
	if bC == 0 {
		goto O
	}
	bD = l0 + 212
	v = bC
P:
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = eb + -1
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ec = *(*int32)(unsafe.Add(a, uint32(w+160)))
	m.T0[ec].(func(*base.Module, int32))(m, v)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		goto j
	}
	Fn2323(m, w)
	a = m.M
j:
	bG = *(*int32)(unsafe.Add(a, uint32(af)))
	if bG != 0 {
		v = bG
		goto P
	}
O:
	if l1 == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+212))) = -1
Q:
	ag = l0 + 216
	bH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bH == 0 {
		goto R
	}
	bI = l0 + 220
	ah = bH
S:
	ed = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ee + -1
	Fn2582(m, ah)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bJ != 0 {
		ah = bJ
		goto S
	}
R:
	if l1 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+220))) = -1
T:
	ai = l0 + 224
	bK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bK == 0 {
		goto U
	}
	bL = l0 + 228
	x = bK
V:
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = eg + -1
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(y+160)))
	m.T0[eh].(func(*base.Module, int32))(m, x)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto k
	}
	Fn2323(m, y)
	a = m.M
k:
	bO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bO != 0 {
		x = bO
		goto V
	}
U:
	if l1 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+228))) = -1
W:
	aj = l0 + 232
	bP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bP == 0 {
		goto X
	}
	bQ = l0 + 236
	z = bP
Y:
	ei = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ej + -1
	A = *(*int32)(unsafe.Add(a, uint32(z+4)))
	ek = *(*int32)(unsafe.Add(a, uint32(A+160)))
	m.T0[ek].(func(*base.Module, int32))(m, z)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bR {
		goto l
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bS
	if bS != 0 {
		goto l
	}
	Fn2323(m, A)
	a = m.M
l:
	bT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bT != 0 {
		z = bT
		goto Y
	}
X:
	if l1 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+236))) = -1
Z:
	ak = l0 + 240
	bU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bU == 0 {
		goto aa
	}
	bV = l0 + 244
	B = bU
ab:
	el = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = el
	em = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = em + -1
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	en = *(*int32)(unsafe.Add(a, uint32(C+160)))
	m.T0[en].(func(*base.Module, int32))(m, B)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto m
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto m
	}
	Fn2323(m, C)
	a = m.M
m:
	bY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bY != 0 {
		B = bY
		goto ab
	}
aa:
	if l1 == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0+244))) = -1
ac:
	al = l0 + 248
	bZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if bZ == 0 {
		goto ad
	}
	b0 = l0 + 252
	D = bZ
ae:
	eo = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(al))) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ep + -1
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	eq = *(*int32)(unsafe.Add(a, uint32(E+160)))
	m.T0[eq].(func(*base.Module, int32))(m, D)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		goto n
	}
	Fn2323(m, E)
	a = m.M
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if b3 != 0 {
		D = b3
		goto ae
	}
ad:
	if l1 == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0+252))) = -1
af:
	am = l0 + 256
	b4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if b4 == 0 {
		goto ag
	}
	b5 = l0 + 260
	F = b4
ah:
	er = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(am))) = er
	es = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = es + -1
	G = *(*int32)(unsafe.Add(a, uint32(F+4)))
	et = *(*int32)(unsafe.Add(a, uint32(G+160)))
	m.T0[et].(func(*base.Module, int32))(m, F)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	if b7 != 0 {
		goto o
	}
	Fn2323(m, G)
	a = m.M
o:
	b8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if b8 != 0 {
		F = b8
		goto ah
	}
ag:
	if l1 == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = -1
ai:
	an = l0 + 264
	b9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if b9 == 0 {
		goto aj
	}
	ca = l0 + 268
	H = b9
ak:
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(an))) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ev + -1
	I = *(*int32)(unsafe.Add(a, uint32(H+4)))
	ew = *(*int32)(unsafe.Add(a, uint32(I+160)))
	m.T0[ew].(func(*base.Module, int32))(m, H)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cc
	if cc != 0 {
		goto p
	}
	Fn2323(m, I)
	a = m.M
p:
	cd = *(*int32)(unsafe.Add(a, uint32(an)))
	if cd != 0 {
		H = cd
		goto ak
	}
aj:
	if l1 == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0+268))) = -1
al:
	ao = l0 + 272
	ce = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ce == 0 {
		goto am
	}
	cf = l0 + 276
	J = ce
an:
	ex = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ey + -1
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	ez = *(*int32)(unsafe.Add(a, uint32(K+160)))
	m.T0[ez].(func(*base.Module, int32))(m, J)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cg {
		goto q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ch
	if ch != 0 {
		goto q
	}
	Fn2323(m, K)
	a = m.M
q:
	ci = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ci != 0 {
		J = ci
		goto an
	}
am:
	if l1 != 0 {
		goto ao
	}
	ap = l0 + 288
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cj == 0 {
		goto ap
	}
	ck = l0 + 292
	aq = cj
aq:
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = eB + -1
	Fn2582(m, aq)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cl != 0 {
		aq = cl
		goto aq
	}
ap:
	ar = l0 + 296
	cm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cm == 0 {
		goto ar
	}
	cn = l0 + 300
	as = cm
as:
	eC = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = eD + -1
	Fn2582(m, as)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(ar)))
	if co != 0 {
		as = co
		goto as
	}
ar:
	at = l0 + 16
	cp = *(*int32)(unsafe.Add(a, uint32(at)))
	if cp == 0 {
		goto at
	}
	cq = l0 + 20
	L = cp
au:
	eE = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(at))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = eF + -1
	N = *(*int32)(unsafe.Add(a, uint32(L+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(N+160)))
	m.T0[eG].(func(*base.Module, int32))(m, L)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cr {
		goto r
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cs
	if cs != 0 {
		goto r
	}
	Fn2323(m, N)
	a = m.M
r:
	ct = *(*int32)(unsafe.Add(a, uint32(at)))
	if ct != 0 {
		L = ct
		goto au
	}
at:
	au = l0 + 304
	cu = *(*int32)(unsafe.Add(a, uint32(au)))
	if cu == 0 {
		goto av
	}
	cv = l0 + 308
	d = cu
aw:
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(au))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = eI + -1
	eJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cw = *(*int32)(unsafe.Add(a, uint32(eJ+84)))
	cx = d + -8
	av = *(*int32)(unsafe.Add(a, uint32(cx)))
	if av == 0 {
		goto ax
	}
	cy = -4
	eK = *(*int32)(unsafe.Add(a, uint32(d+cy)))
	cz = eK & cy
	*(*int32)(unsafe.Add(a, uint32(cz))) = av
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(cx))) = eL
	cA = av + 4
	eM = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = eM&3 | cz
	eN = *(*int32)(unsafe.Add(a, _consts[4]))
	cB = eN + 3824
	eO = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = eO + -1
ax:
	eP = *(*int32)(unsafe.Add(a, _consts[4]))
	cC = eP + 3752
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cD < 1 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD + -1
ay:
	Fn2592(m, d+(cw<<17>>31-base.B2i32(cw&24 != 0))<<3)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(au)))
	if cE != 0 {
		d = cE
		goto aw
	}
av:
	aw = l0 + 312
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cF == 0 {
		goto az
	}
	cG = l0 + 316
	e = cF
aA:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = eR + -1
	eS = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(eS+84)))
	cI = e + -8
	ax = *(*int32)(unsafe.Add(a, uint32(cI)))
	if ax == 0 {
		goto aB
	}
	cJ = -4
	eT = *(*int32)(unsafe.Add(a, uint32(e+cJ)))
	cK = eT & cJ
	*(*int32)(unsafe.Add(a, uint32(cK))) = ax
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(cI))) = eU
	cL = ax + 4
	eV = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = eV&3 | cK
	eW = *(*int32)(unsafe.Add(a, _consts[4]))
	cM = eW + 3824
	eX = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = eX + -1
aB:
	eY = *(*int32)(unsafe.Add(a, _consts[4]))
	cN = eY + 3752
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO < 1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO + -1
aC:
	Fn2592(m, e+(cH<<17>>31-base.B2i32(cH&24 != 0))<<3)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cP != 0 {
		e = cP
		goto aA
	}
az:
	ay = l0 + 320
	cQ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cQ == 0 {
		goto s
	}
	cR = l0 + 324
	O = cQ
aD:
	eZ = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = e0 + -1
	P = *(*int32)(unsafe.Add(a, uint32(O+4)))
	e1 = *(*int32)(unsafe.Add(a, uint32(P+160)))
	m.T0[e1].(func(*base.Module, int32))(m, O)
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cS {
		goto t
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cT
	if cT != 0 {
		goto t
	}
	Fn2323(m, P)
	a = m.M
t:
	cU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cU != 0 {
		O = cU
		goto aD
	}
s:
	m.G0 = aL
	return
D:
	if l1 == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = -1
aE:
	bm = V + 1
	if bm != 20 {
		V = bm
		goto C
	}
	goto E
d:
	ba = *(*int32)(unsafe.Add(a, _consts[12]))
	if ba == 0 {
		goto aF
	}
	dT = *(*int32)(unsafe.Add(a, _consts[13]))
	dU = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, dT)
	a = m.M
aF:
	m.T0[dK].(func(*base.Module, int32))(m, b)
	a = m.M
	if a2 < 4 {
		goto a
	}
	ab = X + 116
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bb == 0 {
		goto a
	}
	if a1 == 0 {
		goto a
	}
	c = bb
aG:
	h = c + -8
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc & -2
	dV = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+24)))
	if bc&1 == bd {
		goto aH
	}
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+3836)))
	bg = bf + 4
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = h
	bi = c + -4
	dX = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh | dX&3
	bj = be + 3824
	dY = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = dY + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = h
aH:
	bk = *(*int32)(unsafe.Add(a, _consts[12]))
	if bk == 0 {
		goto aI
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[13]))
	d0 = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, dZ)
	a = m.M
aI:
	m.T0[dW].(func(*base.Module, int32))(m, c)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bl == 0 {
		goto a
	}
	c = bl
	goto aG
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b+-8)))
	if Y == 0 {
		aa = 0
		goto f
	}
	a4 = Y + 4
	dN = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = -4
	Z = b + a5
	dO = *(*int32)(unsafe.Add(a, uint32(Z)))
	a6 = dO & a5
	*(*int32)(unsafe.Add(a, uint32(a4))) = dN&3 | a6
	*(*int32)(unsafe.Add(a, uint32(a6))) = Y
	dP = *(*int32)(unsafe.Add(a, _consts[4]))
	a7 = dP + 3824
	dQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dQ + -1
	a8 = 1
	dR = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = dR & a8
	aa = a8
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+276))) = -1
	az = l0 + 280
	cV = *(*int32)(unsafe.Add(a, uint32(az)))
	if cV == 0 {
		goto aJ
	}
	cW = l0 + 284
	aA = cV
aK:
	e2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = e3 + -1
	Fn2578(m, aA)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(az)))
	if cX != 0 {
		aA = cX
		goto aK
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0+284))) = -1
	aB = l0 + 288
	cY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cY == 0 {
		goto aL
	}
	cZ = l0 + 292
	aC = cY
aM:
	e4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = e5 + -1
	Fn2582(m, aC)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if c0 != 0 {
		aC = c0
		goto aM
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(l0+292))) = -1
	aD = l0 + 296
	c1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if c1 == 0 {
		goto aN
	}
	c2 = l0 + 300
	aE = c1
aO:
	e6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = e7 + -1
	Fn2582(m, aE)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if c3 != 0 {
		aE = c3
		goto aO
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = -1
	aF = l0 + 16
	c4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c4 == 0 {
		goto aP
	}
	c5 = l0 + 20
	Q = c4
aQ:
	e8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = e9 + -1
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	fa = *(*int32)(unsafe.Add(a, uint32(R+160)))
	m.T0[fa].(func(*base.Module, int32))(m, Q)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c6 {
		goto u
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c7
	if c7 != 0 {
		goto u
	}
	Fn2323(m, R)
	a = m.M
u:
	c8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c8 != 0 {
		Q = c8
		goto aQ
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = -1
	aG = l0 + 304
	c9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if c9 == 0 {
		goto aR
	}
	da = l0 + 308
	f = c9
aS:
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = fc + -1
	fd = *(*int32)(unsafe.Add(a, uint32(f+4)))
	db = *(*int32)(unsafe.Add(a, uint32(fd+84)))
	dc = f + -8
	aH = *(*int32)(unsafe.Add(a, uint32(dc)))
	if aH == 0 {
		goto aT
	}
	dd = -4
	fe = *(*int32)(unsafe.Add(a, uint32(f+dd)))
	de = fe & dd
	*(*int32)(unsafe.Add(a, uint32(de))) = aH
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(dc))) = ff
	df = aH + 4
	fg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = fg&3 | de
	fh = *(*int32)(unsafe.Add(a, _consts[4]))
	dg = fh + 3824
	fi = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = fi + -1
aT:
	fj = *(*int32)(unsafe.Add(a, _consts[4]))
	dh = fj + 3752
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	if di < 1 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = di + -1
aU:
	Fn2592(m, f+(db<<17>>31-base.B2i32(db&24 != 0))<<3)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dj != 0 {
		f = dj
		goto aS
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(l0+308))) = -1
	aI = l0 + 312
	dk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if dk == 0 {
		goto aV
	}
	dl = l0 + 316
	g = dk
aW:
	fk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = fl + -1
	fm = *(*int32)(unsafe.Add(a, uint32(g+4)))
	dm = *(*int32)(unsafe.Add(a, uint32(fm+84)))
	dn = g + -8
	aJ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if aJ == 0 {
		goto aX
	}
	do = -4
	fn = *(*int32)(unsafe.Add(a, uint32(g+do)))
	dp = fn & do
	*(*int32)(unsafe.Add(a, uint32(dp))) = aJ
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(dn))) = fo
	dq = aJ + 4
	fp = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = fp&3 | dp
	fq = *(*int32)(unsafe.Add(a, _consts[4]))
	dr = fq + 3824
	fr = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = fr + -1
aX:
	fs = *(*int32)(unsafe.Add(a, _consts[4]))
	ds = fs + 3752
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if dt < 1 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt + -1
aY:
	Fn2592(m, g+(dm<<17>>31-base.B2i32(dm&24 != 0))<<3)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(aI)))
	if du != 0 {
		g = du
		goto aW
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(l0+316))) = -1
	aK = l0 + 320
	dv = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dv == 0 {
		goto aZ
	}
	dw = l0 + 324
	S = dv
a0:
	ft = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = fu + -1
	T = *(*int32)(unsafe.Add(a, uint32(S+4)))
	fv = *(*int32)(unsafe.Add(a, uint32(T+160)))
	m.T0[fv].(func(*base.Module, int32))(m, S)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dx {
		goto v
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dy
	if dy != 0 {
		goto v
	}
	Fn2323(m, T)
	a = m.M
v:
	dz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dz != 0 {
		S = dz
		goto a0
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0+324))) = -1
	goto s
}
func Fn2882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var gu, b, gv, gw, a4, gx, aG, cS, cT, gy, gz, gA, cU, cV, aH, cW int32
	var cX, gB, gC, bF, bG, bH, bI, bJ, gD, ae, af, I, J, K, L, N int32
	var O, l, n, o, p, R, q, r, P, f, cY, gE, gF, gG, gH, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, cZ, gV, gW, gX int32
	var gY, c0, gZ, g0, g1, g2, g3, g4, c1, g5, g6, g7, g8, g9, ha, c2 int32
	var hb, hc, hd, he, hf, hg, hh, hi, ai, bK, a5, a6, aI, bL, aJ, as int32
	var hj, bM, c3, c4, c5, bN, a7, bO, bP, bQ, a8, c6, a9, ba, bR, bb int32
	var bS, bT, bU, bc, c7, bd, be, bV, bf, bW, bX, bY, bg, c8, bh, bi int32
	var c9, bZ, b0, b1, hk, hl, da, hm, hn, X, ho, bj, hp, bk, hq, db int32
	var bl, hr, b2, aw, dc, dd, de, df, b3, dg, dh, di, b4, dj, dk, hs int32
	var aK, dl, b5, bm, ht, hu, s, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, hv, b6, aL, bn, dm, b7, aM, ag, aj, ak, al int32
	var dn, do, dp, dq, h, hw, b8, dr, hx, hy, hz, hA, hB, hC, hD, hE int32
	var hF, hG, aN, b9, hH, ds, ca, dt, hI, hJ, du, hK, H, Y, hL, bo int32
	var hM, bp, hN, dv, bq, hO, cb, ax, dw, dx, dy, dz, cc, dA, dB, dC int32
	var cd, dD, dE, hP, aO, dF, ce, U, hQ, hR, dG, hS, am, dH, hT, hU int32
	var dI, hV, hW, dJ, dK, hX, aP, hY, br, bs, hZ, h0, dL, at, dM, cf int32
	var dN, dO, dP, bt, h1, h2, cg, dQ, dR, dS, dT, dU, dV, ch, dW, h3 int32
	var dX, h4, bu, g, h5, dY, h6, aQ, dZ, d0, ci, d1, cj, h7, d2, h8 int32
	var h9, bv, an, ck, d3, ah, cl, ia, au, cm, d4, cn, d5, ib, d6, co int32
	var d7, cp, d8, cq, d9, ic, ea, cr, eb, id, ie, ay, ec, ao, ed, ig int32
	var ih, ii, ij, ee, ik, il, im, in, ef, eg, cs, eh, io, ip, iq, ir int32
	var ap, bw, is, ei, ej, ct, it, az, ek, iu, iv, iw, ix, el, iy, iz int32
	var iA, iB, iC, iD, aR, em, cu, iE, aA, en, iF, iG, iH, iI, eo, iJ int32
	var iK, iL, iM, iN, iO, aS, cv, iP, aB, ep, iQ, iR, iS, iT, eq, iU int32
	var iV, iW, iX, iY, iZ, aT, i0, c, er, es, i1, i2, et, cw, eu, cx int32
	var i3, ev, ew, i4, i5, i6, ex, i7, i8, i9, ey, ja, ez, bx, jb, jc int32
	var jd, je, jf, jg, cy, jh, ji, jj, by, eA, jk, jl, jm, jn, jo, eB int32
	var eC, jp, jq, bz, eD, jr, js, jt, ju, jv, eE, jw, bA, jx, jy, jz int32
	var jA, jB, d, jC, cz, jD, jE, jF, bB, eF, jG, jH, jI, jJ, jK, eG int32
	var eH, jL, jM, bC, eI, jN, jO, jP, jQ, jR, eJ, jS, bD, eK, jT, jU int32
	var jV, jW, jX, aU, eL, eM, eN, jY, eO, eP, av, eQ, eR, eS, eT, jZ int32
	var eU, eV, j0, eW, j1, e, j2, eX, j3, j4, eY, j5, Z, j6, eZ, j7 int32
	var e0, j8, e1, e2, cA, e3, e4, j9, ka, kb, e5, cB, kc, i, e6, kd int32
	var aq, cC, e7, e8, ke, kf, kg, kh, ki, e9, kj, kk, kl, km, fa, kn int32
	var ko, kp, kq, fb, kr, ks, kt, ku, aC, kv, kw, kx, fc, cD, fd, fe int32
	var ky, ff, fg, aa, aV, fh, fi, cE, fj, kz, fk, fl, kA, aW, fm, fn int32
	var kB, fo, kC, fp, kD, cF, fq, kE, kF, fr, kG, ar, kH, cG, kI, kJ int32
	var kK, fs, ft, kL, cH, fu, fv, fw, kM, fx, cI, kN, aX, kO, fy, fz int32
	var aD, kP, fA, fB, kQ, fC, kR, fD, fE, kS, fF, cJ, fG, fH, kT, aY int32
	var kU, cK, kV, aZ, kW, fI, fJ, aE, kX, fK, fL, kY, fM, kZ, fN, fO int32
	var k0, fP, cL, fQ, fR, k1, a0, cM, k2, k3, k4, fS, aF, k5, fT, cN int32
	var k6, k7, fU, k8, k9, la, ab, lb, cO, lc, ld, le, fV, fW, lf, fX int32
	var fY, lg, fZ, f0, lh, cP, a1, li, f1, f2, bE, f3, f4, f5, f6, cQ int32
	var cR, ac, ad, f7, f8, f9, ga, j, k, gb, gc, gd, ge, gf, S, V int32
	var Q, W, T, gg, lj, gh, lk, gi, a2, gj, gk, a3, gl, gm, gn, gp int32
	var gq, gr int32
	var gs, gt int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gH, gL, gQ, gY, g4, ha, hg, hC, hR, hW, h9, ij, ix, iD, iI, iO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iT, iZ, jn, ju, jA, jJ, jQ, jW, ki, km, kq, ku, kS, k0, lf
	gu = m.G0
	b = gu - 272
	m.G0 = b
	if l1 == 0 {
		goto aj
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	gw = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	gx = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aG = 0
	gr = 252
	*(*int32)(unsafe.Add(a, uint32(b+gr))) = aG
	*(*int32)(unsafe.Add(a, uint32(b+244))) = aG
	*(*int32)(unsafe.Add(a, uint32(b+192))) = aG
	cS = b + 188
	*(*int32)(unsafe.Add(a, uint32(cS))) = gx
	*(*int32)(unsafe.Add(a, uint32(b+184))) = cS
	*(*uint8)(unsafe.Add(a, uint32(b+248))) = uint8(aG)
	*(*uint16)(unsafe.Add(a, uint32(b+256))) = uint16(aG)
	gs = 0
	*(*int64)(unsafe.Add(a, uint32(b+228))) = gs
	*(*int64)(unsafe.Add(a, uint32(b+236))) = gs
	cT = b + 249
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	gz = gy&gr | 2
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(gz)
	gA = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gA
	cU = 0
	if cU < a4 {
		goto ak
	}
	cV = cU
al:
	bG = gv
	bH = gw
	bI = cV
	bJ = a4 >> 31 & (0 - a4)
am:
	gD = Fn5516(m, b+184)
	a = m.M
	if gD != 0 {
		goto an
	}
	ae = 0
	b6 = l2
	aL = l3
	bn = bG
	dm = bH
	b7 = bI
	aM = bJ
	ag = ae
	aj = ae
	ak = ae
	al = ae
	dn = ae
	do = ae
	dp = ae
	dq = ae
	h = ae
ao:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hw != 0 {
		goto ap
	}
	b8 = 0
	dr = *(*int32)(unsafe.Add(a, _consts[3]))
	if l1 == b8 {
		goto aq
	}
	Fn4467(m, dr, 16997875)
	a = m.M
	j = b8
	k = h
c:
	gb = 0
	gc = gb
	gd = j
	ge = k
	gf = gb
ar:
	S = 0
	V = gc
	Q = gd
	W = ge
	T = gf
e:
	gg = 0
	lj = *(*int32)(unsafe.Add(a, _consts[0]))
	gh = *(*int32)(unsafe.Add(a, uint32(lj+88)))
	if gh == gg {
		gi = gg
		goto as
	}
	lk = *(*int32)(unsafe.Add(a, uint32(gh+4)))
	gi = lk
as:
	if gi != 0 {
		goto at
	}
	a3 = Q
n:
	if S == 0 {
		goto v
	}
	gl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gl {
		goto v
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gm
	if gm != 0 {
		goto v
	}
	Fn2323(m, S)
	a = m.M
v:
	Fn2582(m, W)
	a = m.M
	if T == 0 {
		goto w
	}
	gn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gn {
		goto w
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gp
	if gp != 0 {
		goto w
	}
	Fn2323(m, T)
	a = m.M
w:
	Fn2582(m, V)
	a = m.M
	m.G0 = b + 272
	return a3
aj:
	aH = 0
	gq = 252
	*(*int32)(unsafe.Add(a, uint32(b+gq))) = aH
	*(*int32)(unsafe.Add(a, uint32(b+244))) = aH
	*(*int32)(unsafe.Add(a, uint32(b+192))) = 3
	cW = b + 188
	*(*int32)(unsafe.Add(a, uint32(cW))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+184))) = cW
	*(*uint8)(unsafe.Add(a, uint32(b+248))) = uint8(aH)
	*(*uint16)(unsafe.Add(a, uint32(b+256))) = uint16(aH)
	gt = 0
	*(*int64)(unsafe.Add(a, uint32(b+228))) = gt
	*(*int64)(unsafe.Add(a, uint32(b+236))) = gt
	cX = b + 249
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	gC = gB&gq | 2
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(gC)
	bF = 0
	bG = bF
	bH = bF
	bI = aH
	bJ = bF
	goto am
ak:
	cV = a4
	goto al
N:
	ga = 0
	S = ga
	V = f7
	Q = f8
	W = ga
	T = f9
	goto e
f:
	f7 = ac
	f8 = ad
	f9 = 0
	goto N
x:
	f7 = 0
	f8 = c
	f9 = cR
	goto N
y:
	ac = 0
	ad = cQ
	goto f
z:
	if bn&256 == 0 {
		goto O
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dY = 0
	h6 = m.G0
	aQ = h6 - 16
	m.G0 = aQ
	dZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if dY < dZ {
		goto au
	}
	bv = 0
A:
	m.G0 = aQ + 16
	if 0 <= bv {
		goto O
	}
	S = g
	V = U
	Q = 0
	W = h
	T = H
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dJ
	dK = 1
	hX = m.G0
	aP = hX - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = b + 48
	hY = 0
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[15])))
	if bs == hY {
		goto av
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[15]))) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[16]))) = h0 + -1
	Fn2386(m, bs)
	a = m.M
	at = bs
aw:
	*(*int32)(unsafe.Add(a, uint32(at+12))) = -1
	dM = dK
	cf = at + 16
	dN = 0
ax:
	dO = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dO + 4
	dP = 1
	bt = *(*int32)(unsafe.Add(a, uint32(dO)))
	if dN&dP != 0 {
		cg = dP
		goto ay
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1+85))))
	cg = int32(uint32(h2&64) >> 6)
ay:
	dQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dQ + 1
az:
	*(*int32)(unsafe.Add(a, uint32(cf))) = bt
	dR = dM + -1
	if dR != 0 {
		dM = dR
		cf = cf + 4
		dN = cg
		goto ax
	}
	if cg == 0 {
		bu = at
		goto Q
	}
	dS = *(*int32)(unsafe.Add(a, _consts[4]))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+3836)))
	dU = dT + 4
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ch = at + -8
	*(*int32)(unsafe.Add(a, uint32(dV))) = ch
	dW = at + -4
	h3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dV | h3&3
	dX = dS + 3824
	h4 = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = h4 + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = dT
	*(*int32)(unsafe.Add(a, uint32(dU))) = ch
	bu = at
Q:
	m.G0 = aP + 16
	if bu == 0 {
		gc = U
		gd = aN
		ge = h
		gf = H
		goto ar
	}
	g = bu
	goto z
aA:
	hV = *(*int32)(unsafe.Add(a, _consts[0]))
	hW = Fn1228(m, hV)
	a = m.M
	cQ = 0
	goto y
an:
	af = 0
	I = l2
	J = l3
	K = bG
	L = bH
	N = bI
	O = bJ
	l = af
	n = af
	o = af
	p = af
	R = af
	q = af
	r = af
	P = af
	f = af
aB:
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+256)))
	switch cY + -48 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 52, 53, 54, 55, 56, 57, 58:
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = l
		z = n
		A = o
		B = p
		C = R
		D = q
		E = r
		F = P
		G = f
		goto d
	case 8:
		goto aE
	case 24:
		goto aF
	case 35:
		goto aG
	case 47:
		goto aH
	case 48:
		goto aI
	case 49:
		goto aJ
	case 50:
		goto aK
	case 51:
		goto aL
	case 59:
		goto aM
	case 60:
		goto aN
	default:
	}
	if cY != 65535 {
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = l
		z = n
		A = o
		B = p
		C = R
		D = q
		E = r
		F = P
		G = f
		goto d
	}
	j = 0
	k = f
	goto c
aO:
	b6 = s
	aL = t
	bn = u
	dm = v
	b7 = w
	aM = x
	ag = y
	aj = z
	ak = A
	al = B
	dn = C
	do = D
	dp = E
	dq = F
	h = G
	goto ao
d:
	hv = Fn5516(m, b+184)
	a = m.M
	if hv != 0 {
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		l = y
		n = z
		o = A
		p = B
		R = C
		q = D
		r = E
		P = F
		f = G
		goto aB
	}
	goto aO
aP:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hu
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = P
	G = f
	goto d
aE:
	X = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if X != 0 {
		goto aQ
	}
	Fn2582(m, f)
	a = m.M
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = P
	G = 0
	goto d
aG:
	da = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if da != 0 {
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = l
		z = n
		A = o
		B = p
		C = da
		D = q
		E = r
		F = P
		G = f
		goto d
	}
	if l1 == 0 {
		goto aR
	}
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = l1
	D = q
	E = r
	F = P
	G = f
	goto d
aF:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ai = hi
	bK = l
	a5 = n
	a6 = o
	aI = p
	bL = q
	aJ = r
aS:
	as = *(*int32)(unsafe.Add(a, uint32(ai)))
	if as == 0 {
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = bK
		z = a5
		A = a6
		B = aI
		C = R
		D = bL
		E = aJ
		F = P
		G = f
		goto d
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+12))))
	if hj&8 == 0 {
		c4 = bL
		c5 = aJ
		goto aT
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if bM < 0 {
		goto aU
	}
	if bM < aJ {
		goto aV
	}
	c3 = bM
aW:
	c4 = 1
	c5 = c3
aT:
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if a7 == 0 {
		a9 = bN
		ba = a7
		goto B
	}
	if a7 != bN&255 {
		a9 = bN
		ba = a7
		goto B
	}
	bO = as + 1
	bP = 16940710
aX:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if a8 == 0 {
		a9 = bQ
		ba = a8
		goto B
	}
	c6 = 1
	if a8 == bQ&255 {
		bO = bO + c6
		bP = bP + c6
		goto aX
	}
	a9 = bQ
	ba = a8
B:
	if ba-a9&255 != 0 {
		goto aY
	}
	bZ = ai
	b0 = a6
	b1 = aI
R:
	ai = ai + 20
	bK = bK + 1
	a5 = bZ
	a6 = b0
	aI = b1
	bL = c4
	aJ = c5
	goto aS
aL:
	if l1 == 0 {
		goto aZ
	}
	hd = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hd
	he = 0
	hf = *(*int32)(unsafe.Add(a, _consts[3]))
	hg = Fn4454(m, hf, 16937103, b+160)
	a = m.M
	j = he
	k = f
	goto c
aK:
	if l1 == 0 {
		goto a0
	}
	g7 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g7
	g8 = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[3]))
	ha = Fn4454(m, g9, 16937103, b+144)
	a = m.M
	j = g8
	k = f
	goto c
aJ:
	if l1 == 0 {
		goto a1
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g1
	g2 = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[3]))
	g4 = Fn4454(m, g3, 16937103, b+128)
	a = m.M
	j = g2
	k = f
	goto c
aI:
	if l1 == 0 {
		goto a2
	}
	gV = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gV
	gW = 0
	gX = *(*int32)(unsafe.Add(a, _consts[3]))
	gY = Fn4454(m, gX, 16937103, b+112)
	a = m.M
	j = gW
	k = f
	goto c
aC:
	gT = *(*int32)(unsafe.Add(a, uint32(b+232)))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if int32(uint32(gT)>>17)&1 != 0 {
		goto a3
	}
	cZ = gU
a4:
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = cZ
	G = f
	goto d
aD:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+264))
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = gS
	G = f
	goto d
aN:
	if l1 == 0 {
		goto a5
	}
	gN = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gN
	gO = 0
	gP = *(*int32)(unsafe.Add(a, _consts[3]))
	gQ = Fn4454(m, gP, 16937103, b+96)
	a = m.M
	j = gO
	k = f
	goto c
aM:
	if l1 == 0 {
		goto a6
	}
	gI = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gI
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[3]))
	gL = Fn4454(m, gK, 16937103, b+80)
	a = m.M
	j = gJ
	k = f
	goto c
aH:
	if l1 == 0 {
		goto aP
	}
	gE = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gE
	gF = 0
	gG = *(*int32)(unsafe.Add(a, _consts[3]))
	gH = Fn4454(m, gG, 16937103, b+64)
	a = m.M
	j = gF
	k = f
	goto c
a6:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+264))
	s = gM
	t = J
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = P
	G = f
	goto d
a5:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+264))
	s = I
	t = gR
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = P
	G = f
	goto d
a3:
	cZ = P
	goto a4
a2:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if 0 < c0 {
		s = I
		t = J
		u = K
		v = L
		w = c0
		x = O
		y = l
		z = n
		A = o
		B = p
		C = R
		D = q
		E = r
		F = P
		G = f
		goto d
	}
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, g0, 16884418)
	a = m.M
	j = gZ
	k = f
	goto c
a1:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if 0 < c1 {
		s = I
		t = J
		u = K
		v = L
		w = N
		x = c1
		y = l
		z = n
		A = o
		B = p
		C = R
		D = q
		E = r
		F = P
		G = f
		goto d
	}
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, g6, 16884451)
	a = m.M
	j = g5
	k = f
	goto c
a0:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if 0 < c2 {
		s = I
		t = J
		u = K
		v = c2
		w = N
		x = O
		y = l
		z = n
		A = o
		B = p
		C = R
		D = q
		E = r
		F = P
		G = f
		goto d
	}
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, hc, 16884386)
	a = m.M
	j = hb
	k = f
	goto c
aZ:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+264))
	s = I
	t = J
	u = hh
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = P
	G = f
	goto d
aU:
	hk = 0
	hl = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, hl, 16885203)
	a = m.M
	j = hk
	k = f
	goto c
aV:
	c3 = aJ
	goto aW
aY:
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bb == 0 {
		bd = bR
		be = bb
		goto C
	}
	if bb != bR&255 {
		bd = bR
		be = bb
		goto C
	}
	bS = as + 1
	bT = 16940729
a7:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if bc == 0 {
		bd = bU
		be = bc
		goto C
	}
	c7 = 1
	if bc == bU&255 {
		bS = bS + c7
		bT = bT + c7
		goto a7
	}
	bd = bU
	be = bc
C:
	if be-bd&255 == 0 {
		bZ = a5
		b0 = ai
		b1 = aI
		goto R
	}
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bf == 0 {
		bh = bV
		bi = bf
		goto D
	}
	if bf != bV&255 {
		bh = bV
		bi = bf
		goto D
	}
	bW = as + 1
	bX = 16940744
a8:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if bg == 0 {
		bh = bY
		bi = bg
		goto D
	}
	c8 = 1
	if bg == bY&255 {
		bW = bW + c8
		bX = bX + c8
		goto a8
	}
	bh = bY
	bi = bg
D:
	if bi-bh&255 != 0 {
		goto a9
	}
	c9 = ai
ba:
	bZ = a5
	b0 = a6
	b1 = c9
	goto R
a9:
	c9 = aI
	goto ba
aR:
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, hn, 16937034)
	a = m.M
	j = hm
	k = f
	goto c
aQ:
	if X&3 == 0 {
		aw = X
		goto g
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if ho != 0 {
		goto bb
	}
	dl = X - X
bc:
	b5 = dl + 1
	bm = Fn2579(m, b5)
	a = m.M
	if bm == 0 {
		goto aA
	}
	if b5 == 0 {
		s = I
		t = J
		u = K
		v = L
		w = N
		x = O
		y = l
		z = n
		A = o
		B = p
		C = R
		D = q
		E = r
		F = P
		G = bm
		goto d
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+264))
	base.MemoryCopy(m, bm, ht, b5)
	s = I
	t = J
	u = K
	v = L
	w = N
	x = O
	y = l
	z = n
	A = o
	B = p
	C = R
	D = q
	E = r
	F = P
	G = bm
	goto d
h:
	dl = aK - X
	goto bc
g:
	dc = aw + -5
	dd = aw + -4
bd:
	de = 4
	df = dc + de
	b3 = dd + de
	dg = *(*int32)(unsafe.Add(a, uint32(b3)))
	dh = -2139062144
	if (16843008-dg|dg)&dh == dh {
		dc = df
		dd = b3
		goto bd
	}
	di = df
	b4 = b3
be:
	dj = 1
	dk = di + dj
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if hs != 0 {
		di = dk
		b4 = b4 + dj
		goto be
	}
	aK = dk
	goto h
bb:
	bj = X + 1
	if bj&3 == 0 {
		aw = bj
		goto g
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if hp == 0 {
		aK = bj
		goto h
	}
	bk = X + 2
	if bk&3 == 0 {
		aw = bk
		goto g
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if hq == 0 {
		aK = bk
		goto h
	}
	db = 3
	bl = X + db
	if bl&db == 0 {
		aw = bl
		goto g
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if hr == 0 {
		aK = bl
		goto h
	}
	b2 = X + 4
	if b2&3 != 0 {
		aK = b2
		goto h
	}
	aw = b2
	goto g
ap:
	hx = *(*int32)(unsafe.Add(a, uint32(b+240)))
	if int32(uint32(hx)>>0)&1 == 0 {
		goto S
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b+240)))
	if int32(uint32(hy)>>1)&1 == 0 {
		goto S
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b))) = hz
	hA = 0
	hB = *(*int32)(unsafe.Add(a, _consts[3]))
	hC = Fn4454(m, hB, 16885303, b)
	a = m.M
	j = hA
	k = h
	goto c
aq:
	Fn4467(m, dr, 16998589)
	a = m.M
	j = b8
	k = h
	goto c
S:
	if do&1 == 0 {
		goto T
	}
	if aM != 0 {
		goto bf
	}
	hD = 0
	hE = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, hE, 16931094)
	a = m.M
	j = hD
	k = h
	goto c
T:
	aN = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	hH = Fn9540(m, b9)
	a = m.M
	ds = Fn9531(m, b9, 46, hH+1)
	a = m.M
	if ds != 0 {
		goto bg
	}
	ca = b9
bh:
	dt = Fn9540(m, ca)
	a = m.M
	if -1 < dt {
		goto bi
	}
	hI = 0
	hJ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, hJ, 16876201)
	a = m.M
	H = hI
bj:
	if H == 0 {
		j = aN
		k = h
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if Y&3 == 0 {
		ax = Y
		goto i
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if hL != 0 {
		goto bk
	}
	dF = Y - Y
bl:
	ce = dF + 1
	U = Fn2579(m, ce)
	a = m.M
	if U != 0 {
		goto bm
	}
	hQ = *(*int32)(unsafe.Add(a, _consts[0]))
	hR = Fn1228(m, hQ)
	a = m.M
	dG = 0
	S = dG
	V = dG
	Q = aN
	W = h
	T = H
	goto e
bf:
	if dp < aM {
		goto T
	}
	hF = 0
	hG = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, hG, 17011196)
	a = m.M
	j = hF
	k = h
	goto c
bg:
	ca = ds + 1
	goto bh
bi:
	du = 0
	hK = Fn3308(m, ca, dt, 1, du, du)
	a = m.M
	H = hK
	goto bj
bm:
	if ce == 0 {
		goto bn
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	base.MemoryCopy(m, U, hS, ce)
bn:
	if l4 != 0 {
		goto bo
	}
	am = dq
bp:
	if am != 0 {
		goto bq
	}
	dJ = 19638760
	goto P
j:
	dF = aO - Y
	goto bl
i:
	dw = ax + -5
	dx = ax + -4
br:
	dy = 4
	dz = dw + dy
	cc = dx + dy
	dA = *(*int32)(unsafe.Add(a, uint32(cc)))
	dB = -2139062144
	if (16843008-dA|dA)&dB == dB {
		dw = dz
		dx = cc
		goto br
	}
	dC = dz
	cd = cc
bs:
	dD = 1
	dE = dC + dD
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if hP != 0 {
		dC = dE
		cd = cd + dD
		goto bs
	}
	aO = dE
	goto j
bk:
	bo = Y + 1
	if bo&3 == 0 {
		ax = bo
		goto i
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if hM == 0 {
		aO = bo
		goto j
	}
	bp = Y + 2
	if bp&3 == 0 {
		ax = bp
		goto i
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if hN == 0 {
		aO = bp
		goto j
	}
	dv = 3
	bq = Y + dv
	if bq&dv == 0 {
		ax = bq
		goto i
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if hO == 0 {
		aO = bq
		goto j
	}
	cb = Y + 4
	if cb&3 != 0 {
		aO = cb
		goto j
	}
	ax = cb
	goto i
bq:
	dH = 4
	hT = *(*int32)(unsafe.Add(a, uint32(am+dH)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT+87))))
	if hU&dH == 0 {
		dJ = am
		goto P
	}
	dI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dI {
		g = am
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dI + 1
	g = am
	goto z
bo:
	am = l4
	goto bp
bt:
	bu = 0
	goto Q
av:
	dL = Fn4590(m, 19637168, dK)
	a = m.M
	if dL != 0 {
		at = dL
		goto aw
	}
	goto bt
O:
	an = Fn2884(m, g)
	a = m.M
	if an == 0 {
		S = g
		V = U
		Q = aN
		W = h
		T = H
		goto e
	}
	if b6 != 0 {
		goto bu
	}
	ck = 19638356
bv:
	d3 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if d3 < 1 {
		ao = ck
		goto E
	}
	ah = ck
	cl = 0
bw:
	ia = *(*int32)(unsafe.Add(a, uint32(g+16+cl<<2)))
	au = *(*int32)(unsafe.Add(a, uint32(ia+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(ah+172)))
	if cm == 0 {
		goto bx
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(cm+8)))
	if d4 < 1 {
		goto F
	}
	cn = cm + 16
	d5 = d4
by:
	ib = *(*int32)(unsafe.Add(a, uint32(cn)))
	if ib == au {
		ay = ah
		goto k
	}
	d6 = d5 + -1
	if d6 == 0 {
		goto F
	}
	cn = cn + 4
	d5 = d6
	goto by
au:
	d0 = -1
	ci = g + 16
	d1 = dZ - dY
bz:
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	if cj == 0 {
		bv = d0
		goto A
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(cj+85))))
	if h7&1 == 0 {
		goto bA
	}
	d2 = d1 + -1
	if d2 != 0 {
		ci = ci + 4
		d1 = d2
		goto bz
	}
	bv = 0
	goto A
bA:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h5
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cj
	h8 = *(*int32)(unsafe.Add(a, _consts[8]))
	h9 = Fn4454(m, h8, 16964634, aQ)
	a = m.M
	bv = d0
	goto A
bu:
	ck = b6
	goto bv
bB:
	if ao == 0 {
		S = g
		V = U
		Q = aN
		W = h
		T = H
		goto e
	}
	ed = 0
	ig = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig+84)))
	if ih < ed {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	ii = *(*int32)(unsafe.Add(a, _consts[8]))
	ij = Fn4454(m, ii, 17002697, b+16)
	a = m.M
	S = g
	V = U
	Q = ed
	W = h
	T = H
	goto e
E:
	goto bB
bD:
	ao = ay
	goto E
k:
	ec = cl + 1
	if ec != d3 {
		ah = ay
		cl = ec
		goto bw
	}
	goto bD
F:
	cp = *(*int32)(unsafe.Add(a, uint32(au+172)))
	if cp == 0 {
		goto bE
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	if d8 < 1 {
		goto G
	}
	cq = cp + 16
	d9 = d8
bF:
	ic = *(*int32)(unsafe.Add(a, uint32(cq)))
	if ic == ah {
		goto U
	}
	ea = d9 + -1
	if ea == 0 {
		goto G
	}
	cq = cq + 4
	d9 = ea
	goto bF
bx:
	co = ah
bG:
	if co == au {
		ay = ah
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(co+128)))
	if d7 != 0 {
		co = d7
		goto bG
	}
	if au == 19638760 {
		ay = ah
		goto k
	}
	goto F
U:
	ay = au
	goto k
G:
	id = 0
	ie = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ie, 16818065)
	a = m.M
	ao = id
	goto E
bE:
	cr = au
bH:
	if cr == ah {
		goto U
	}
	eb = *(*int32)(unsafe.Add(a, uint32(cr+128)))
	if eb != 0 {
		cr = eb
		goto bH
	}
	if ah == 19638760 {
		ay = au
		goto k
	}
	goto G
bC:
	ee = *(*int32)(unsafe.Add(a, uint32(ao+156)))
	if ee == 0 {
		goto bI
	}
	ik = *(*int32)(unsafe.Add(a, _consts[27]))
	if ee != ik {
		il = 0
		im = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4467(m, im, 16998171)
		a = m.M
		S = g
		V = U
		Q = il
		W = h
		T = H
		goto e
	}
bI:
	if aM == 0 {
		ap = b7
		bw = b7
		goto H
	}
	in = *(*int32)(unsafe.Add(a, uint32(an+16)))
	ef = 15
	eg = -16
	cs = (in + ef) & eg
	eh = cs + (aM+ef)&eg
	io = *(*int32)(unsafe.Add(a, uint32(an+20)))
	if io == 0 {
		ap = cs
		bw = eh
		goto H
	}
	ip = *(*int32)(unsafe.Add(a, uint32(an+84)))
	if (ip|bn)&8388608 != 0 {
		ap = cs
		bw = eh
		goto H
	}
	iq = 0
	ir = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ir, 17000281)
	a = m.M
	S = g
	V = U
	Q = iq
	W = h
	T = H
	goto e
H:
	if bw != 0 {
		ei = bw
		goto bJ
	}
	is = *(*int32)(unsafe.Add(a, uint32(an+16)))
	ei = is
bJ:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ej
	ct = b + 180
	it = m.G0
	az = it - 32
	m.G0 = az
	if aj != 0 {
		goto bK
	}
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(ct))) = ek
	aR = ek
o:
	m.G0 = az + 32
	if aR < 0 {
		S = g
		V = U
		Q = ej
		W = h
		T = H
		goto e
	}
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = em
	cu = b + 176
	iE = m.G0
	aA = iE - 32
	m.G0 = aA
	if ak != 0 {
		goto bL
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(cu))) = en
	aS = en
p:
	m.G0 = aA + 32
	if aS < 0 {
		S = g
		V = U
		Q = em
		W = h
		T = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cv = b + 172
	iP = m.G0
	aB = iP - 32
	m.G0 = aB
	if al != 0 {
		goto bM
	}
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(cv))) = ep
	aT = ep
q:
	m.G0 = aB + 32
	if 0 <= aT {
		goto bN
	}
	S = g
	V = U
	Q = 0
	W = h
	T = H
	goto e
bK:
	iu = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if iu != 19 {
		iv = *(*int32)(unsafe.Add(a, uint32(aj)))
		*(*int32)(unsafe.Add(a, uint32(az)+16)) = iv
		iw = *(*int32)(unsafe.Add(a, _consts[3]))
		ix = Fn4454(m, iw, 16949123, az+16)
		a = m.M
		aR = -1
		goto o
	}
	el = -1
	iy = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	switch iy + el {
	case 0:
		goto bO
	default:
	case 8:
		goto bP
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(az))) = iB
	iC = *(*int32)(unsafe.Add(a, _consts[3]))
	iD = Fn4454(m, iC, 17017203, az)
	a = m.M
	aR = el
	goto o
bP:
	iA = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = iA + ap
	aR = 0
	goto o
bO:
	iz = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = iz
	aR = 0
	goto o
bL:
	iF = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if iF != 19 {
		iG = *(*int32)(unsafe.Add(a, uint32(ak)))
		*(*int32)(unsafe.Add(a, uint32(aA)+16)) = iG
		iH = *(*int32)(unsafe.Add(a, _consts[3]))
		iI = Fn4454(m, iH, 16949123, aA+16)
		a = m.M
		aS = -1
		goto p
	}
	eo = -1
	iJ = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	switch iJ + eo {
	case 0:
		goto bQ
	default:
	case 8:
		goto bR
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = iM
	iN = *(*int32)(unsafe.Add(a, _consts[3]))
	iO = Fn4454(m, iN, 17017203, aA)
	a = m.M
	aS = eo
	goto p
bR:
	iL = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = iL + ap
	aS = 0
	goto p
bQ:
	iK = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = iK
	aS = 0
	goto p
bN:
	i0 = *(*int32)(unsafe.Add(a, uint32(ao+152)))
	c = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, ao, ag)
	a = m.M
	if c != 0 {
		goto bS
	}
	S = g
	V = U
	Q = 0
	W = h
	T = H
	goto e
bM:
	iQ = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if iQ != 19 {
		iR = *(*int32)(unsafe.Add(a, uint32(al)))
		*(*int32)(unsafe.Add(a, uint32(aB)+16)) = iR
		iS = *(*int32)(unsafe.Add(a, _consts[3]))
		iT = Fn4454(m, iS, 16949123, aB+16)
		a = m.M
		aT = -1
		goto q
	}
	eq = -1
	iU = *(*int32)(unsafe.Add(a, uint32(al+12)))
	switch iU + eq {
	case 0:
		goto bT
	default:
	case 8:
		goto bU
	}
	iX = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = iX
	iY = *(*int32)(unsafe.Add(a, _consts[3]))
	iZ = Fn4454(m, iY, 17017203, aB)
	a = m.M
	aT = eq
	goto q
bU:
	iW = *(*int32)(unsafe.Add(a, uint32(al+8)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = iW + ap
	aT = 0
	goto q
bT:
	iV = *(*int32)(unsafe.Add(a, uint32(al+8)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = iV
	aT = 0
	goto q
bS:
	*(*int32)(unsafe.Add(a, uint32(c+84))) = bn | 512
	if aL == 0 {
		goto V
	}
	er = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < er {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = er + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c+80))) = c + 424
	*(*int32)(unsafe.Add(a, uint32(c+56))) = c + 372
	*(*int32)(unsafe.Add(a, uint32(c+52))) = c + 384
	*(*int32)(unsafe.Add(a, uint32(c+48))) = c + 228
	*(*int32)(unsafe.Add(a, uint32(c+40))) = c + 212
	*(*int32)(unsafe.Add(a, uint32(c+448))) = aL
	es = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < es {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = es + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(c+128))) = an
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if i1&2 == 0 {
		goto W
	}
	i2 = Fn4585(m, g)
	a = m.M
	if i2 == 0 {
		goto X
	}
	et = g + -8
	cw = *(*int32)(unsafe.Add(a, uint32(et)))
	if cw == 0 {
		goto X
	}
	eu = -4
	cx = g + eu
	i3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	ev = i3 & eu
	*(*int32)(unsafe.Add(a, uint32(ev))) = cw
	ew = cw + 4
	i4 = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = i4&3 | ev
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(et))) = i5
	i6 = *(*int32)(unsafe.Add(a, _consts[4]))
	ex = i6 + 3824
	i7 = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = i7 + -1
	i8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = i8 & 1
X:
	i9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i9 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1342177280
W:
	*(*int32)(unsafe.Add(a, uint32(c+88))) = h
	*(*int32)(unsafe.Add(a, uint32(c+168))) = g
	ey = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ey {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ey + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(c+432))) = H
	*(*int32)(unsafe.Add(a, uint32(c+440))) = H
	*(*int32)(unsafe.Add(a, uint32(c+456))) = dn
	*(*int32)(unsafe.Add(a, uint32(c+452))) = U
	*(*int32)(unsafe.Add(a, uint32(c+12))) = U
	*(*int32)(unsafe.Add(a, uint32(c+20))) = dm
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ei
	if l1 == 0 {
		ez = l0
		goto bX
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ez = ja
bX:
	bx = b + 249
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	jc = jb & 254
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(jc)
	jd = *(*int32)(unsafe.Add(a, uint32(b+184)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = ez
	je = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	jf = je & 253
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(jf)
	jg = Fn5516(m, b+184)
	a = m.M
	if jg == 0 {
		goto Y
	}
	if 0 < ag {
		goto Z
	}
bY:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+256)))
	switch cy + -48 {
	case 0, 1, 8:
		goto I
	case 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		goto bZ
	case 24:
		goto b0
	default:
	}
	if cy == 65535 {
		cQ = c
		goto y
	}
bZ:
	jB = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch cy&65535 + -5 {
	case 0:
		d = 376
		goto a
	case 1:
		goto b1
	case 2:
		goto b2
	case 3:
		goto b3
	case 4:
		goto b4
	case 5:
		goto b5
	case 6:
		goto b6
	case 7:
		goto b7
	case 8:
		goto b8
	case 9:
		goto b9
	case 10:
		goto ca
	case 11:
		goto cb
	case 12:
		goto cc
	case 13:
		goto cd
	case 14:
		goto ce
	case 15:
		goto cf
	case 16:
		goto cg
	case 17:
		goto ch
	case 18:
		goto ci
	case 19:
		goto cj
	case 20:
		goto ck
	case 21:
		goto cl
	case 22:
		goto cm
	case 23:
		goto cn
	case 24:
		goto co
	case 25:
		goto cp
	case 26:
		goto cq
	case 27:
		goto cr
	case 28:
		goto cs
	case 29:
		goto ct
	case 30:
		goto cu
	case 31:
		goto cv
	case 32:
		goto cw
	case 33:
		goto cx
	case 34:
		goto cy
	case 35:
		goto cz
	case 36:
		goto cA
	case 37:
		goto cB
	case 38:
		goto cC
	case 39:
		goto cD
	case 40:
		goto cE
	case 41:
		goto cF
	case 42:
		goto cG
	case 43:
		goto cH
	case 44:
		goto cI
	case 45:
		goto cJ
	case 46:
		goto cK
	case 47:
		goto cL
	case 48:
		goto cM
	case 49:
		goto cN
	case 50:
		goto cO
	case 51:
		goto cP
	case 52:
		goto cQ
	case 53:
		goto cR
	case 54:
		goto cS
	case 55:
		goto cT
	case 56:
		goto cU
	case 57:
		goto cV
	case 58:
		goto cW
	case 59:
		goto cX
	case 60:
		goto cY
	case 61:
		goto cZ
	case 62:
		goto c0
	case 63:
		goto c1
	case 64:
		goto c2
	case 65:
		goto c3
	case 66:
		goto c4
	case 67:
		goto c5
	case 68:
		goto c6
	case 69:
		goto c7
	case 70:
		goto c8
	case 71:
		goto c9
	case 72:
		goto da
	case 73:
		goto db
	case 74:
		goto dc
	case 75:
		goto dd
	case 76:
		goto de
	case 77:
		goto df
	default:
	case 83:
		goto dg
	case 84:
		goto dh
	case 85:
		goto di
	case 86:
		goto dj
	}
I:
	jC = Fn5516(m, b+184)
	a = m.M
	if jC != 0 {
		goto bY
	}
Y:
	eX = c + 24
	j3 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if j3 != 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = 1168
dk:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = j4
	eY = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(c+104))) = eY
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c+144))) = j5
	Z = 0
	j6 = m.G0
	eZ = j6 - 16
	m.G0 = eZ
	j7 = Fn2917(m, c, 1, Z)
	a = m.M
	if j7 == Z {
		goto dl
	}
	cB = -1
aa:
	m.G0 = eZ + 16
	if cB < 0 {
		ac = Z
		ad = c
		goto f
	}
	kc = m.G0
	i = kc - 64
	m.G0 = i
	e6 = 1
	kd = *(*int32)(unsafe.Add(a, uint32(c+152)))
	if kd != 136 {
		aC = e6
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cC = *(*int32)(unsafe.Add(a, uint32(c+128)))
	if cC == 0 {
		goto ab
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cC+16)))
	if e7 <= aq {
		goto ab
	}
	e8 = 12
	ke = *(*int32)(unsafe.Add(a, uint32(cC+e8)))
	kf = *(*int32)(unsafe.Add(a, uint32(c+e8)))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = kf
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = ke
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = e7
	kg = 0
	kh = *(*int32)(unsafe.Add(a, _consts[8]))
	ki = Fn4454(m, kh, 17013749, i+48)
	a = m.M
	aC = kg
l:
	m.G0 = i + 64
	if aC == 0 {
		ac = Z
		ad = c
		goto f
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if kv&2 == 0 {
		goto dm
	}
	kw = *(*int32)(unsafe.Add(a, _consts[4]))
	kx = *(*int32)(unsafe.Add(a, uint32(c+180)))
	fc = kx + -1
	cD = kw + fc*28
	fd = cD + 91548
	if 10 < uint32(fc) {
		goto dn
	}
	fe = cD + 97240
do:
	ky = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[28])))
	if ky == c {
		goto dp
	}
	ff = fe
dq:
	fg = ff + 16
dr:
	aa = *(*int32)(unsafe.Add(a, uint32(fg)))
	aV = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if aV == 0 {
		fx = eY
		goto ds
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aV == 0 {
		goto m
	}
	fi = Fn9547(m, fh, 46)
	a = m.M
	if fi != 0 {
		goto dt
	}
	cE = fh
du:
	fj = Fn9540(m, cE)
	a = m.M
	kz = Fn9542(m, aV, cE, fj)
	a = m.M
	if kz != 0 {
		goto m
	}
	fk = 40
	fl = aV + fj
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	if kA != fk {
		goto m
	}
	aW = fl
	fm = fk
dv:
	fn = fm & 255
	switch fn {
	case 0:
		goto m
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto r
	case 10:
		goto dw
	default:
	}
	if fn != 41 {
		goto r
	}
	kB = Fn9542(m, aW, 17038668, 6)
	a = m.M
	if kB != 0 {
		goto r
	}
	fo = aW + 6
	if fo != 0 {
		cF = fo
		goto dx
	}
m:
	cF = aV
dx:
	fq = Fn9540(m, cF)
	a = m.M
	if -1 < fq {
		goto dy
	}
	kE = 0
	kF = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, kF, 16876201)
	a = m.M
	ar = kE
dz:
	if ar == 0 {
		ac = Z
		ad = c
		goto f
	}
	kH = 19700160
	cG = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(cG+87))))
	if kI&32 != 0 {
		goto dA
	}
	if cG == 19614240 {
		goto dB
	}
	kJ = Fn2866(m, cG, 19614240)
	a = m.M
	if kJ == 0 {
		goto dC
	}
dB:
	kK = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, kK, 16789825)
	a = m.M
	cH = -1
ac:
	fu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fu {
		goto ad
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fv
	if fv != 0 {
		goto ad
	}
	Fn2323(m, ar)
	a = m.M
ad:
	fw = 0
	if cH < fw {
		cR = fw
		goto x
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fx = kM
ds:
	if fx == 0 {
		goto dD
	}
	cI = 19704232
	kN = m.G0
	aX = kN - 16
	m.G0 = aX
	kO = *(*int32)(unsafe.Add(a, _consts[29]))
	if kO != 19646544 {
		goto dE
	}
	fy = *(*int32)(unsafe.Add(a, _consts[30]))
	if fy != -1 {
		fH = fy
		goto ae
	}
dE:
	fz = Fn2347(m, cI)
	a = m.M
	if fz != -1 {
		fH = fz
		goto ae
	}
	aD = Fn4477(m)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	fA = *(*int32)(unsafe.Add(a, _consts[8]))
	if kP == fA {
		goto dF
	}
	Fn4456(m, aD)
	a = m.M
	aY = -1
s:
	m.G0 = aX + 16
	if aY < 0 {
		cR = 0
		goto x
	}
dD:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if kU == 0 {
		goto dG
	}
	cK = 19700064
	kV = m.G0
	aZ = kV - 16
	m.G0 = aZ
	kW = *(*int32)(unsafe.Add(a, _consts[31]))
	if kW != 19646544 {
		goto dH
	}
	fI = *(*int32)(unsafe.Add(a, _consts[32]))
	if fI != -1 {
		fR = fI
		goto af
	}
dH:
	fJ = Fn2347(m, cK)
	a = m.M
	if fJ != -1 {
		fR = fJ
		goto af
	}
	aE = Fn4477(m)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	fK = *(*int32)(unsafe.Add(a, _consts[8]))
	if kX == fK {
		goto dI
	}
	Fn4456(m, aE)
	a = m.M
	a0 = -1
t:
	m.G0 = aZ + 16
	if a0 < 0 {
		cR = 0
		goto x
	}
dG:
	cM = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if cM == 19614240 {
		goto J
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cM+84)))
	if k2&536870912 != 0 {
		goto J
	}
	k3 = Fn2866(m, cM, 19614240)
	a = m.M
	if k3 != 0 {
		goto J
	}
	Fn4503(m, 16937485, 5251)
	a = m.M
	fS = -1
dJ:
	if fS != 0 {
		ac = Z
		ad = c
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+252))
	k5 = Fn9540(m, aF)
	a = m.M
	fT = Fn9531(m, aF, 46, k5+1)
	a = m.M
	if fT == 0 {
		goto dK
	}
	cN = fT - aF
	if -1 < cN {
		goto dL
	}
	k6 = 0
	k7 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, k7, 16884045)
	a = m.M
	ab = k6
K:
	if ab == 0 {
		ac = Z
		ad = c
		goto f
	}
	lb = 19702064
	cO = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(cO+87))))
	if lc&32 != 0 {
		goto dM
	}
	if cO == 19614240 {
		goto dN
	}
	ld = Fn2866(m, cO, 19614240)
	a = m.M
	if ld == 0 {
		goto dO
	}
dN:
	le = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, le, 16789825)
	a = m.M
ag:
	fX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fX {
		ac = Z
		ad = c
		goto f
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fY
	if fY != 0 {
		ac = Z
		ad = c
		goto f
	}
	Fn2323(m, ab)
	a = m.M
	ac = Z
	ad = c
	goto f
Z:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+256)))
	switch cz + -48 {
	case 0, 1, 8:
		goto u
	case 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		goto dP
	case 24:
		goto dQ
	default:
	}
	if cz == 65535 {
		cQ = c
		goto y
	}
dP:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	switch cz&65535 + -5 {
	case 0:
		e = 376
		goto b
	case 1:
		goto dR
	case 2:
		goto dS
	case 3:
		goto dT
	case 4:
		goto dU
	case 5:
		goto dV
	case 6:
		goto dW
	case 7:
		goto dX
	case 8:
		goto dY
	case 9:
		goto dZ
	case 10:
		goto d0
	case 11:
		goto d1
	case 12:
		goto d2
	case 13:
		goto d3
	case 14:
		goto d4
	case 15:
		goto d5
	case 16:
		goto d6
	case 17:
		goto d7
	case 18:
		goto d8
	case 19:
		goto d9
	case 20:
		goto ea
	case 21:
		goto eb
	case 22:
		goto ec
	case 23:
		goto ed
	case 24:
		goto ee
	case 25:
		goto ef
	case 26:
		goto eg
	case 27:
		goto eh
	case 28:
		goto ei
	case 29:
		goto ej
	case 30:
		goto ek
	case 31:
		goto el
	case 32:
		goto em
	case 33:
		goto en
	case 34:
		goto eo
	case 35:
		goto ep
	case 36:
		goto eq
	case 37:
		goto er
	case 38:
		goto es
	case 39:
		goto et
	case 40:
		goto eu
	case 41:
		goto ev
	case 42:
		goto ew
	case 43:
		goto ex
	case 44:
		goto ey
	case 45:
		goto ez
	case 46:
		goto eA
	case 47:
		goto eB
	case 48:
		goto eC
	case 49:
		goto eD
	case 50:
		goto eE
	case 51:
		goto eF
	case 52:
		goto eG
	case 53:
		goto eH
	case 54:
		goto eI
	case 55:
		goto eJ
	case 56:
		goto eK
	case 57:
		goto eL
	case 58:
		goto eM
	case 59:
		goto eN
	case 60:
		goto eO
	case 61:
		goto eP
	case 62:
		goto eQ
	case 63:
		goto eR
	case 64:
		goto eS
	case 65:
		goto eT
	case 66:
		goto eU
	case 67:
		goto eV
	case 68:
		goto eW
	case 69:
		goto eX
	case 70:
		goto eY
	case 71:
		goto eZ
	case 72:
		goto e0
	case 73:
		goto e1
	case 74:
		goto e2
	case 75:
		goto e3
	case 76:
		goto e4
	case 77:
		goto e5
	default:
	case 83:
		goto e6
	case 84:
		goto e7
	case 85:
		goto e8
	case 86:
		goto e9
	}
u:
	j2 = Fn5516(m, b+184)
	a = m.M
	if j2 != 0 {
		goto Z
	}
	goto Y
b0:
	jh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh+20)))
	jj = m.G0
	by = jj - 16
	m.G0 = by
	eA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(eA+86))))
	if jk&128 != 0 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = c
	jl = 0
	jm = *(*int32)(unsafe.Add(a, _consts[8]))
	jn = Fn4454(m, jm, 16972574, by)
	a = m.M
	eB = jl
fb:
	m.G0 = by + 16
	eC = ji * ag
	if eC == 0 {
		goto fc
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b)+264))
	base.MemoryCopy(m, eB, jp, eC)
fc:
	jq = m.G0
	bz = jq - 16
	m.G0 = bz
	eD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(eD+86))))
	if jr&128 != 0 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = c
	js = 0
	jt = *(*int32)(unsafe.Add(a, _consts[8]))
	ju = Fn4454(m, jt, 16972574, bz)
	a = m.M
	eE = js
fe:
	m.G0 = bz + 16
	*(*int32)(unsafe.Add(a, uint32(c+120))) = eE
	jw = m.G0
	bA = jw - 16
	m.G0 = bA
	jx = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(jx+86))))
	if jy&128 != 0 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = c
	jz = *(*int32)(unsafe.Add(a, _consts[8]))
	jA = Fn4454(m, jz, 16972574, bA)
	a = m.M
ff:
	m.G0 = bA + 16
	goto I
fa:
	jo = *(*int32)(unsafe.Add(a, uint32(eA+16)))
	eB = c + jo
	goto fb
fd:
	jv = *(*int32)(unsafe.Add(a, uint32(eD+16)))
	eE = c + jv
	goto fe
a:
	*(*int32)(unsafe.Add(a, uint32(c+d))) = jB
	goto I
dj:
	d = 372
	goto a
di:
	d = 380
	goto a
dh:
	d = 428
	goto a
dg:
	d = 424
	goto a
df:
	d = 200
	goto a
de:
	d = 224
	goto a
dd:
	d = 196
	goto a
dc:
	d = 220
	goto a
db:
	d = 216
	goto a
da:
	d = 212
	goto a
c9:
	d = 368
	goto a
c8:
	d = 364
	goto a
c7:
	d = 160
	goto a
c6:
	d = 124
	goto a
c5:
	d = 120
	goto a
c4:
	d = 92
	goto a
c3:
	d = 68
	goto a
c2:
	d = 76
	goto a
c1:
	d = 36
	goto a
c0:
	d = 100
	goto a
cZ:
	d = 44
	goto a
cY:
	d = 156
	goto a
cX:
	d = 116
	goto a
cW:
	d = 112
	goto a
cV:
	d = 108
	goto a
cU:
	d = 164
	goto a
cT:
	d = 148
	goto a
cS:
	d = 60
	goto a
cR:
	d = 72
	goto a
cQ:
	d = 32
	goto a
cP:
	d = 88
	goto a
cO:
	d = 140
	goto a
cN:
	d = 136
	goto a
cM:
	d = 188
	goto a
cL:
	d = 24
	goto a
cK:
	d = 96
	goto a
cJ:
	d = 64
	goto a
cI:
	d = 168
	goto a
cH:
	d = 128
	goto a
cG:
	d = 152
	goto a
cF:
	d = 392
	goto a
cE:
	d = 384
	goto a
cD:
	d = 396
	goto a
cC:
	d = 420
	goto a
cB:
	d = 416
	goto a
cA:
	d = 412
	goto a
cz:
	d = 388
	goto a
cy:
	d = 404
	goto a
cx:
	d = 284
	goto a
cw:
	d = 348
	goto a
cv:
	d = 232
	goto a
cu:
	d = 276
	goto a
ct:
	d = 240
	goto a
cs:
	d = 248
	goto a
cr:
	d = 256
	goto a
cq:
	d = 288
	goto a
cp:
	d = 252
	goto a
co:
	d = 236
	goto a
cn:
	d = 272
	goto a
cm:
	d = 268
	goto a
cl:
	d = 292
	goto a
ck:
	d = 336
	goto a
cj:
	d = 356
	goto a
ci:
	d = 308
	goto a
ch:
	d = 328
	goto a
cg:
	d = 316
	goto a
cf:
	d = 320
	goto a
ce:
	d = 340
	goto a
cd:
	d = 312
	goto a
cc:
	d = 324
	goto a
cb:
	d = 352
	goto a
ca:
	d = 332
	goto a
b9:
	d = 304
	goto a
b8:
	d = 360
	goto a
b7:
	d = 344
	goto a
b6:
	d = 300
	goto a
b5:
	d = 244
	goto a
b4:
	d = 264
	goto a
b3:
	d = 280
	goto a
b2:
	d = 228
	goto a
b1:
	d = 260
	goto a
dQ:
	jD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD+20)))
	jF = m.G0
	bB = jF - 16
	m.G0 = bB
	eF = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(eF+86))))
	if jG&128 != 0 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = c
	jH = 0
	jI = *(*int32)(unsafe.Add(a, _consts[8]))
	jJ = Fn4454(m, jI, 16972574, bB)
	a = m.M
	eG = jH
fh:
	m.G0 = bB + 16
	eH = jE * ag
	if eH == 0 {
		goto fi
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+264))
	base.MemoryCopy(m, eG, jL, eH)
fi:
	jM = m.G0
	bC = jM - 16
	m.G0 = bC
	eI = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(eI+86))))
	if jN&128 != 0 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = c
	jO = 0
	jP = *(*int32)(unsafe.Add(a, _consts[8]))
	jQ = Fn4454(m, jP, 16972574, bC)
	a = m.M
	eJ = jO
fk:
	m.G0 = bC + 16
	*(*int32)(unsafe.Add(a, uint32(c+120))) = eJ
	jS = m.G0
	bD = jS - 16
	m.G0 = bD
	eK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(eK+86))))
	if jT&128 != 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = c
	jU = 0
	jV = *(*int32)(unsafe.Add(a, _consts[8]))
	jW = Fn4454(m, jV, 16972574, bD)
	a = m.M
	aU = jU
fm:
	m.G0 = bD + 16
	if ag&1 != 0 {
		goto fn
	}
	eO = aU
	eP = ag
fo:
	if ag == 1 {
		goto u
	}
	av = eO + 28
	eQ = eP + 2
fp:
	eR = av + -16
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if eS&8 == 0 {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS & -9
	eT = av + -20
	jZ = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = jZ + ap
fq:
	eU = av + 4
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if eV&8 == 0 {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = eV & -9
	j0 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = j0 + ap
fr:
	eW = eQ + -2
	if 2 < eW {
		av = av + 40
		eQ = eW
		goto fp
	}
	goto u
fg:
	jK = *(*int32)(unsafe.Add(a, uint32(eF+16)))
	eG = c + jK
	goto fh
fj:
	jR = *(*int32)(unsafe.Add(a, uint32(eI+16)))
	eJ = c + jR
	goto fk
fl:
	jX = *(*int32)(unsafe.Add(a, uint32(eK+16)))
	aU = c + jX
	goto fm
fn:
	eL = aU + 12
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if eM&8 == 0 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM & -9
	eN = aU + 8
	jY = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = jY + ap
fs:
	eO = aU + 20
	eP = ag + -1
	goto fo
b:
	*(*int32)(unsafe.Add(a, uint32(c+e))) = j1
	goto u
e9:
	e = 372
	goto b
e8:
	e = 380
	goto b
e7:
	e = 428
	goto b
e6:
	e = 424
	goto b
e5:
	e = 200
	goto b
e4:
	e = 224
	goto b
e3:
	e = 196
	goto b
e2:
	e = 220
	goto b
e1:
	e = 216
	goto b
e0:
	e = 212
	goto b
eZ:
	e = 368
	goto b
eY:
	e = 364
	goto b
eX:
	e = 160
	goto b
eW:
	e = 124
	goto b
eV:
	e = 120
	goto b
eU:
	e = 92
	goto b
eT:
	e = 68
	goto b
eS:
	e = 76
	goto b
eR:
	e = 36
	goto b
eQ:
	e = 100
	goto b
eP:
	e = 44
	goto b
eO:
	e = 156
	goto b
eN:
	e = 116
	goto b
eM:
	e = 112
	goto b
eL:
	e = 108
	goto b
eK:
	e = 164
	goto b
eJ:
	e = 148
	goto b
eI:
	e = 60
	goto b
eH:
	e = 72
	goto b
eG:
	e = 32
	goto b
eF:
	e = 88
	goto b
eE:
	e = 140
	goto b
eD:
	e = 136
	goto b
eC:
	e = 188
	goto b
eB:
	e = 24
	goto b
eA:
	e = 96
	goto b
ez:
	e = 64
	goto b
ey:
	e = 168
	goto b
ex:
	e = 128
	goto b
ew:
	e = 152
	goto b
ev:
	e = 392
	goto b
eu:
	e = 384
	goto b
et:
	e = 396
	goto b
es:
	e = 420
	goto b
er:
	e = 416
	goto b
eq:
	e = 412
	goto b
ep:
	e = 388
	goto b
eo:
	e = 404
	goto b
en:
	e = 284
	goto b
em:
	e = 348
	goto b
el:
	e = 232
	goto b
ek:
	e = 276
	goto b
ej:
	e = 240
	goto b
ei:
	e = 248
	goto b
eh:
	e = 256
	goto b
eg:
	e = 288
	goto b
ef:
	e = 252
	goto b
ee:
	e = 236
	goto b
ed:
	e = 272
	goto b
ec:
	e = 268
	goto b
eb:
	e = 292
	goto b
ea:
	e = 336
	goto b
d9:
	e = 356
	goto b
d8:
	e = 308
	goto b
d7:
	e = 328
	goto b
d6:
	e = 316
	goto b
d5:
	e = 320
	goto b
d4:
	e = 340
	goto b
d3:
	e = 312
	goto b
d2:
	e = 324
	goto b
d1:
	e = 352
	goto b
d0:
	e = 332
	goto b
dZ:
	e = 304
	goto b
dY:
	e = 360
	goto b
dX:
	e = 344
	goto b
dW:
	e = 300
	goto b
dV:
	e = 244
	goto b
dU:
	e = 264
	goto b
dT:
	e = 280
	goto b
dS:
	e = 228
	goto b
dR:
	e = 260
	goto b
dl:
	e0 = c + 84
	j8 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = j8 | 4096
	e1 = *(*int32)(unsafe.Add(a, uint32(c+168)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+8)))
	if e2 < 1 {
		goto ah
	}
	cA = e1 + 16
	e3 = e2
ft:
	e4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	j9 = *(*int32)(unsafe.Add(a, uint32(e4+4)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9+84)))
	if -1 < ka {
		goto ai
	}
	kb = Fn2947(m, e4, c)
	a = m.M
	if 0 <= kb {
		goto ai
	}
	cB = -1
	goto aa
ah:
	cB = 0
	goto aa
ai:
	e5 = e3 + -1
	if e5 != 0 {
		cA = cA + 4
		e3 = e5
		goto ft
	}
	goto ah
ab:
	e9 = *(*int32)(unsafe.Add(a, uint32(c+104)))
	if !(e9+4 <= aq) {
		kj = *(*int32)(unsafe.Add(a, uint32(c+12)))
		*(*int32)(unsafe.Add(a, uint32(i))) = e9
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = kj
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = aq
		kk = 0
		kl = *(*int32)(unsafe.Add(a, _consts[8]))
		km = Fn4454(m, kl, 17014712, i)
		a = m.M
		aC = kk
		goto l
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c+144)))
	if !(fa+4 <= aq) {
		kn = *(*int32)(unsafe.Add(a, uint32(c+12)))
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = fa
		*(*int32)(unsafe.Add(a, uint32(i)+20)) = kn
		*(*int32)(unsafe.Add(a, uint32(i)+24)) = aq
		ko = 0
		kp = *(*int32)(unsafe.Add(a, _consts[8]))
		kq = Fn4454(m, kp, 17014784, i+16)
		a = m.M
		aC = ko
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if fb+4 <= aq {
		aC = e6
		goto l
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = fb
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = kr
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = aq
	ks = 0
	kt = *(*int32)(unsafe.Add(a, _consts[8]))
	ku = Fn4454(m, kt, 17014852, i+32)
	a = m.M
	aC = ks
	goto l
dm:
	fg = c + 132
	goto dr
dn:
	fe = fd
	goto do
dp:
	ff = fd
	goto dq
dt:
	cE = fi + 1
	goto du
r:
	fp = aW + 1
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	aW = fp
	fm = kD
	goto dv
dw:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(aW+1))))
	if kC == 10 {
		goto m
	}
	goto r
dy:
	fr = 0
	kG = Fn3308(m, cF, fq, 1, fr, fr)
	a = m.M
	ar = kG
	goto dz
dA:
	fs = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < fs {
		goto fu
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = fs + 1
fu:
	ft = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ft {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ft + 1
fv:
	kL = Fn1946(m, aa, kH, ar)
	a = m.M
	cH = kL
	goto ac
dC:
	Fn4503(m, 16937485, 2799)
	a = m.M
	cH = -1
	goto ac
ae:
	kT = Fn1970(m, aa, cI, fH)
	a = m.M
	aY = kT
	goto s
dF:
	fB = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if fB != 19614240 {
		goto fw
	}
	fD = 17017318
	fE = fA
fx:
	*(*int32)(unsafe.Add(a, uint32(aX))) = cI
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aD
	kS = Fn4454(m, fE, fD, aX)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fF {
		aY = -1
		goto s
	}
	cJ = -1
	fG = fF + cJ
	*(*int32)(unsafe.Add(a, uint32(aD))) = fG
	if fG != 0 {
		aY = cJ
		goto s
	}
	Fn2323(m, aD)
	a = m.M
	aY = cJ
	goto s
fw:
	kQ = Fn2866(m, fB, 19614240)
	a = m.M
	if kQ != 0 {
		goto fy
	}
	fC = 17017359
fz:
	kR = *(*int32)(unsafe.Add(a, _consts[8]))
	fD = fC
	fE = kR
	goto fx
fy:
	fC = 17017318
	goto fz
af:
	k1 = Fn1970(m, aa, cK, fR)
	a = m.M
	a0 = k1
	goto t
dI:
	fL = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if fL != 19614240 {
		goto fA
	}
	fN = 17017318
	fO = fK
fB:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cK
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aE
	k0 = Fn4454(m, fO, fN, aZ)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fP {
		a0 = -1
		goto t
	}
	cL = -1
	fQ = fP + cL
	*(*int32)(unsafe.Add(a, uint32(aE))) = fQ
	if fQ != 0 {
		a0 = cL
		goto t
	}
	Fn2323(m, aE)
	a = m.M
	a0 = cL
	goto t
fA:
	kY = Fn2866(m, fL, 19614240)
	a = m.M
	if kY != 0 {
		goto fC
	}
	fM = 17017359
fD:
	kZ = *(*int32)(unsafe.Add(a, _consts[8]))
	fN = fM
	fO = kZ
	goto fB
fC:
	fM = 17017318
	goto fD
J:
	k4 = Fn1989(m, aa, 19702064)
	a = m.M
	fS = k4
	goto dJ
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	lg = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[34]))
	f0 = b + 32
	lh = m.G0
	cP = lh - 16
	m.G0 = cP
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = f0
	a1 = Fn3324(m, 16889297, f0)
	a = m.M
	if a1 != 0 {
		goto fE
	}
L:
	m.G0 = cP + 16
	ac = lg
	ad = c
	goto f
dL:
	if aF != 0 {
		fU = 0
		k8 = Fn3308(m, aF, cN, 1, fU, fU)
		a = m.M
		ab = k8
		goto K
	}
	if cN == 0 {
		ab = 19697544
		goto K
	}
	k9 = 0
	la = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, la, 16884097)
	a = m.M
	ab = k9
	goto K
dM:
	fV = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < fV {
		goto fF
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = fV + 1
fF:
	fW = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fW {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = fW + 1
fG:
	lf = Fn1946(m, aa, lb, ab)
	a = m.M
	goto ag
dO:
	Fn4503(m, 16937485, 2799)
	a = m.M
	goto ag
fE:
	li = *(*int32)(unsafe.Add(a, _consts[36]))
	if fZ != 0 {
		goto fH
	}
	f1 = li
fI:
	f2 = 0
	bE = Fn3700(m, a1, f1, 1, f2, f2)
	a = m.M
	if bE != 0 {
		goto fJ
	}
M:
	f5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f5 {
		goto L
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = f6
	if f6 != 0 {
		goto L
	}
	Fn2323(m, a1)
	a = m.M
	goto L
fJ:
	f3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f3 {
		goto M
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f4
	if f4 != 0 {
		goto M
	}
	Fn2323(m, bE)
	a = m.M
	goto M
fH:
	f1 = fZ
	goto fI
at:
	a2 = 0
	if Q == a2 {
		a3 = a2
		goto n
	}
	gj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gj {
		a3 = a2
		goto n
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gk
	if gk != 0 {
		a3 = a2
		goto n
	}
	Fn2323(m, Q)
	a = m.M
	a3 = a2
	goto n
}
func Fn3037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var eG, c, x, eH, eI, eJ, eK, eL, aJ, an, bp, y, z, eM, eN, U int32
	var bq, aK, eO, eP, eQ, eR, eS, J, eT, eU, eV, eW, aL, br, bs, bt int32
	var V, ao, bu, s, bv, bw, eX, aM, bx, by, eY, j, aN, eZ, K, e0 int32
	var e1, bz, aO, e2, W, L, e3, n, ap, e4, aP, bA, e5, e6, e7, bB int32
	var bC, aQ, bD, e8, e9, A, f, bE, bF, bG, bH, fa, fb, aR, fc, fd int32
	var bI, bJ, bK, aS, fe, ff, bL, bM, o, bN, p, bO, bP, bQ, bR, bS int32
	var fg, fh, aT, fi, fj, bT, bU, bV, bW, bX, fk, fl, aU, fm, fn, bY int32
	var bZ, b0, b1, b2, fo, b3, fp, b4, X, aV, aq, b5, B, C, fq, fr int32
	var Y, b6, aW, fs, ft, fu, fv, fw, N, fx, fy, fz, fA, aX, b7, b8 int32
	var b9, Z, ar, ca, t, cb, cc, fB, aY, cd, ce, fC, k, aZ, fD, O int32
	var fE, fF, cf, a0, fG, aa, P, fH, q, as, fI, a1, cg, fJ, fK, fL int32
	var ch, ci, a2, cj, fM, fN, D, E, ck, cl, cm, cn, co, fO, fP, a3 int32
	var fQ, fR, cp, cq, ab, fS, cr, fT, cs, d, e, ct, cu, fU, cv, fV int32
	var cw, cx, cy, cz, ac, cA, cB, i, fW, cC, cD, r, cE, cF, cG, cH int32
	var fX, at, au, fY, fZ, cI, Q, cJ, cK, cL, cM, a4, cN, f0, cO, f1 int32
	var a5, cP, F, f2, f3, av, aw, f4, f5, cQ, cR, a6, ad, cS, cT, cU int32
	var cV, cW, a7, cX, f6, cY, f7, ae, cZ, c0, a8, c1, c2, af, c3, c4 int32
	var c5, c6, a9, c7, c8, f8, c9, f9, ag, ga, ax, ay, gb, gc, da, G int32
	var db, ba, dc, dd, de, az, gd, ge, bb, df, dg, dh, di, dj, dk, bc int32
	var dl, gf, dm, gg, aA, dn, do, dp, dq, bd, dr, ds, dt, du, dv, dw int32
	var gh, gi, dx, ah, gj, gk, gl, dy, aB, gm, dz, gn, dA, dB, R, dC int32
	var gp, gq, ai, aC, dD, gr, gs, gt, H, gu, gv, gw, gx, gy, gz, gA int32
	var aD, dE, dF, u, dG, dH, aj, v, be, dI, dJ, dK, aE, aF, dL, bf int32
	var dM, bg, dN, dO, bh, dP, dQ, bi, dR, gB, dS, bj, dT, dU, S, g int32
	var h, w, dV, dW, bk, dX, dY, gC, gD, dZ, d0, d1, l, gE, gF, d2 int32
	var d3, ak, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, bl, ef, eg int32
	var T, eh, ei, gG, al, gH, aG, aH, gI, gJ, ej, I, ek, bm, el, em int32
	var en, aI, gK, gL, bn, eo, ep, eq, er, es, et, bo, eu, gM, ev, gN int32
	var am, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, b int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = eL, eR, e5, e6, e8, e9, fd, ff, fj, fn, fv, fJ, fK, fM, fN, fR
	_, _, _ = gh, gl, gz
	eG = m.G0
	c = eG - 160
	m.G0 = c
	if l1 < 2 {
		goto ah
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eH = *(*int32)(unsafe.Add(a, uint32(x+156)))
	if eH != 0 {
		goto ai
	}
	eI = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eI
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[8]))
	eL = Fn4454(m, eK, 16798906, c)
	a = m.M
	b = eJ
a:
	m.G0 = c + 160
	return b
b:
	w = Fn2953(m, l0, S)
	a = m.M
	if w != 0 {
		goto aj
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		goto r
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dW
	if dW != 0 {
		goto r
	}
	Fn2323(m, g)
	a = m.M
r:
	bk = 0
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dX {
		b = bk
		goto a
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dY
	if dY != 0 {
		b = bk
		goto a
	}
	Fn2323(m, h)
	a = m.M
	b = bk
	goto a
s:
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dI {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dI + 1
ak:
	dJ = v + 16
	*(*int32)(unsafe.Add(a, uint32(dJ))) = be
	if aj < 1 {
		goto al
	}
	if aj == 1 {
		dP = 0
		goto am
	}
	dK = 20
	aE = d + dK
	aF = v + dK
	dL = 0
an:
	bf = *(*int32)(unsafe.Add(a, uint32(aE+-4)))
	dM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dM + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(aE)))
	dN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dN {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dN + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(aF+4))) = bg
	dO = 8
	bh = dL + 2
	if aj&2147483646 != bh {
		aE = aE + dO
		aF = aF + dO
		dL = bh
		goto an
	}
	if aj&1 == 0 {
		goto t
	}
	dP = bh
am:
	dQ = dP << 2
	bi = *(*int32)(unsafe.Add(a, uint32(d+16+dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dR + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(dJ+dQ+4))) = bi
t:
	bj = 0
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		S = bj
		g = r
		h = v
		goto b
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU != 0 {
		S = bj
		g = r
		h = v
		goto b
	}
	Fn2323(m, d)
	a = m.M
	S = bj
	g = r
	h = v
	goto b
ah:
	dy = Fn4741(m, 19709484)
	a = m.M
	if dy != 0 {
		R = dy
		goto ar
	}
	aB = 0
	gm = *(*int32)(unsafe.Add(a, _consts[0]))
	dz = *(*int32)(unsafe.Add(a, uint32(gm+88)))
	if dz == aB {
		dA = aB
		goto as
	}
	gn = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	dA = gn
as:
	if dA != 0 {
		b = aB
		goto a
	}
	dB = Fn4799(m, 19709484)
	a = m.M
	if dB == 0 {
		b = aB
		goto a
	}
	R = dB
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = l0
	dC = c + 144
	gp = 0
	gq = m.G0
	ai = gq - 16
	m.G0 = ai
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	if R == gp {
		goto at
	}
	H = Fn2348(m, R, 16781895)
	a = m.M
	if H != 0 {
		goto au
	}
	u = 0
f:
	m.G0 = ai + 16
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dG {
		b = u
		goto a
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dH
	if dH != 0 {
		b = u
		goto a
	}
	Fn2323(m, R)
	a = m.M
	b = u
	goto a
ai:
	aJ = 19700744
	an = c + 156
	bp = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(x+192)))
	z = bp + (y^2462593)&4095*12
	eM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[37])))
	if eM != y {
		goto u
	}
	eN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	if eN != aJ {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	if U != 0 {
		goto av
	}
	aK = 1
v:
	*(*int32)(unsafe.Add(a, uint32(an))) = aK
w:
	V = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if V == 1 {
		goto l
	}
	if V&1 == 0 {
		goto aw
	}
	ao = V & -2
	bu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bu {
		s = ao
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bu + 1
	s = ao
x:
	bv = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+136)))
	if bw != 0 {
		goto ax
	}
	j = s
	aN = bv
ay:
	eZ = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+85))))
	if e0&8 == eZ {
		goto az
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	bz = *(*int32)(unsafe.Add(a, uint32(j+e1)))
	if bz != 0 {
		goto aA
	}
az:
	aO = 0
	e2 = Fn889(m, K, j, aO, aO, aO)
	a = m.M
	f = e2
aB:
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto y
	}
	Fn2323(m, j)
	a = m.M
y:
	if f != 0 {
		goto aC
	}
	b = 0
	goto a
u:
	if y != 0 {
		J = y
		goto i
	}
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(x+206))))
	if 999 < uint32(eO) {
		J = y
		goto i
	}
	eP = *(*int32)(unsafe.Add(a, _consts[40]))
	if eP != 19646544 {
		J = y
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[41]))
	if 100 < eQ {
		J = y
		goto i
	}
	eR = Fn2851(m, bp, x)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(x+192)))
	J = eS
i:
	eT = Fn2871(m, x, aJ, an)
	a = m.M
	if -1 < eT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	goto w
av:
	bq = *(*int32)(unsafe.Add(a, uint32(U)))
	if !(bq < 1073741824) {
		aK = U | 1
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bq + 1
	aK = U
	goto v
aD:
	if J == 0 {
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, _consts[40]))
	if eU != 19646544 {
		goto g
	}
	eV = *(*int32)(unsafe.Add(a, _consts[41]))
	if 100 < eV {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39]))) = eW & -2
	aL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	br = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < br {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = br + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[37]))) = J
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38]))) = aJ
	bs = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bt
	if bt != 0 {
		goto g
	}
	Fn2323(m, aL)
	a = m.M
g:
	goto w
m:
	ct = Fn4741(m, 19709484)
	a = m.M
	if ct != 0 {
		i = ct
		goto z
	}
	cu = 0
	fU = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = *(*int32)(unsafe.Add(a, uint32(fU+88)))
	if cv == cu {
		cw = cu
		goto aF
	}
	fV = *(*int32)(unsafe.Add(a, uint32(cv+4)))
	cw = fV
aF:
	if cw != 0 {
		goto aG
	}
	cx = Fn4799(m, 19709484)
	a = m.M
	if cx != 0 {
		i = cx
		goto z
	}
aG:
	if d == 0 {
		goto n
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cy {
		goto n
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	if cz != 0 {
		goto n
	}
	Fn2323(m, d)
	a = m.M
n:
	ac = 0
	if e == ac {
		b = ac
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cA {
		b = ac
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cB
	if cB != 0 {
		b = ac
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = ac
	goto a
l:
	b2 = 0
	fo = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = *(*int32)(unsafe.Add(a, uint32(fo+88)))
	if b3 == b2 {
		b4 = b2
		goto aH
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b3+4)))
	b4 = fp
aH:
	if b4 == 0 {
		goto aI
	}
	b = 0
	goto a
aw:
	if V == 0 {
		goto l
	}
	s = V
	goto x
ax:
	eX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aM = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, s, l0, eX)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bx {
		goto A
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = by
	if by != 0 {
		goto A
	}
	Fn2323(m, s)
	a = m.M
A:
	if aM == 0 {
		goto l
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	j = aM
	aN = eY
	goto ay
aA:
	W = 0
	L = m.T0[bz].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, W, W, W)
	a = m.M
	e3 = m.G0
	n = e3 - 64
	m.G0 = n
	ap = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if L != 0 {
		goto aJ
	}
	if ap == 0 {
		goto aK
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if e4 != 0 {
		A = 0
		goto c
	}
aK:
	aP = 0
	bA = *(*int32)(unsafe.Add(a, _consts[3]))
	if j == aP {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j
	e5 = Fn4459(m, K, bA, 16854222, n+16)
	a = m.M
	A = aP
c:
	m.G0 = n + 64
	f = A
	goto aB
aJ:
	if ap == 0 {
		A = L
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if e7 == 0 {
		A = L
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bB {
		goto B
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bC
	if bC != 0 {
		goto B
	}
	Fn2323(m, L)
	a = m.M
B:
	aQ = 0
	bD = *(*int32)(unsafe.Add(a, _consts[3]))
	if j == aQ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = j
	e8 = Fn4489(m, K, bD, 16794399, n+48)
	a = m.M
	A = aQ
	goto c
aL:
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	e6 = Fn4459(m, K, bA, 16854176, n)
	a = m.M
	A = aP
	goto c
aM:
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = W
	e9 = Fn4489(m, K, bD, 16794356, n+32)
	a = m.M
	A = aQ
	goto c
aC:
	bG = 4
	bH = *(*int32)(unsafe.Add(a, uint32(f+bG)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bH+87))))
	if fa&bG != 0 {
		goto aN
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = fb
	aR = 0
	fc = *(*int32)(unsafe.Add(a, _consts[8]))
	fd = Fn4454(m, fc, 17024387, c+80)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		b = aR
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		b = aR
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = aR
	goto a
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bK == 2 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bK
	aS = 0
	fe = *(*int32)(unsafe.Add(a, _consts[6]))
	ff = Fn4454(m, fe, 16914031, c+128)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		b = aS
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		b = aS
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = aS
	goto a
aO:
	o = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bN + 1
aP:
	p = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bO + 1
aQ:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto C
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto C
	}
	Fn2323(m, f)
	a = m.M
C:
	bR = 4
	bS = *(*int32)(unsafe.Add(a, uint32(o+bR)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bS+87))))
	if fg&bR != 0 {
		goto aR
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bS+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = fh
	aT = 0
	fi = *(*int32)(unsafe.Add(a, _consts[8]))
	fj = Fn4454(m, fi, 17024492, c+96)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bT {
		goto D
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bU
	if bU != 0 {
		goto D
	}
	Fn2323(m, o)
	a = m.M
D:
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		b = aT
		goto a
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	if bW != 0 {
		b = aT
		goto a
	}
	Fn2323(m, p)
	a = m.M
	b = aT
	goto a
aR:
	bX = *(*int32)(unsafe.Add(a, uint32(p+4)))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(bX+87))))
	if fk&32 != 0 {
		d = o
		e = p
		goto m
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = fl
	aU = 0
	fm = *(*int32)(unsafe.Add(a, _consts[8]))
	fn = Fn4454(m, fm, 17023242, c+112)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto E
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto E
	}
	Fn2323(m, o)
	a = m.M
E:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		b = aU
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1
	if b1 != 0 {
		b = aU
		goto a
	}
	Fn2323(m, p)
	a = m.M
	b = aU
	goto a
aI:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = 19700708
	aq = c + 156
	b5 = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, uint32(X+192)))
	C = b5 + (B^2462588)&4095*12
	fq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37])))
	if fq != B {
		goto F
	}
	fr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[38])))
	if fr != aV {
		goto F
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[39])))
	if Y != 0 {
		goto aS
	}
	aW = 1
G:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW
H:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if Z == 1 {
		goto o
	}
	if Z&1 == 0 {
		goto aT
	}
	ar = Z & -2
	ca = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ca {
		t = ar
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ca + 1
	t = ar
I:
	cb = *(*int32)(unsafe.Add(a, uint32(t+4)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+136)))
	if cc != 0 {
		goto aU
	}
	k = t
	aZ = cb
aV:
	fD = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+85))))
	if fE&8 == fD {
		goto aW
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aZ+28)))
	cf = *(*int32)(unsafe.Add(a, uint32(k+fF)))
	if cf != 0 {
		goto aX
	}
aW:
	a0 = 0
	fG = Fn889(m, O, k, a0, a0, a0)
	a = m.M
	E = fG
aY:
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cl
	if cl != 0 {
		goto J
	}
	Fn2323(m, k)
	a = m.M
J:
	if E != 0 {
		goto aZ
	}
	b = 0
	goto a
F:
	if B != 0 {
		N = B
		goto j
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(X+206))))
	if 999 < uint32(fs) {
		N = B
		goto j
	}
	ft = *(*int32)(unsafe.Add(a, _consts[43]))
	if ft != 19646544 {
		N = B
		goto j
	}
	fu = *(*int32)(unsafe.Add(a, _consts[44]))
	if 100 < fu {
		N = B
		goto j
	}
	fv = Fn2851(m, b5, X)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(X+192)))
	N = fw
j:
	fx = Fn2871(m, X, aV, aq)
	a = m.M
	if -1 < fx {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	goto H
aS:
	b6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if !(b6 < 1073741824) {
		aW = Y | 1
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = b6 + 1
	aW = Y
	goto G
a0:
	if N == 0 {
		goto h
	}
	fy = *(*int32)(unsafe.Add(a, _consts[43]))
	if fy != 19646544 {
		goto h
	}
	fz = *(*int32)(unsafe.Add(a, _consts[44]))
	if 100 < fz {
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[39]))) = fA & -2
	aX = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[38])))
	b7 = *(*int32)(unsafe.Add(a, _consts[45]))
	if 1073741823 < b7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = b7 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37]))) = N
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[38]))) = aV
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < b8 {
		goto h
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = b9
	if b9 != 0 {
		goto h
	}
	Fn2323(m, aX)
	a = m.M
h:
	goto H
o:
	ab = 0
	fS = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = *(*int32)(unsafe.Add(a, uint32(fS+88)))
	if cr == ab {
		cs = ab
		goto a2
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	cs = fT
a2:
	if cs != 0 {
		b = ab
		goto a
	}
	d = ab
	e = ab
	goto m
aT:
	if Z == 0 {
		goto o
	}
	t = Z
	goto I
aU:
	fB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aY = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, t, l0, fB)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cd {
		goto K
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ce
	if ce != 0 {
		goto K
	}
	Fn2323(m, t)
	a = m.M
K:
	if aY == 0 {
		goto o
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	k = aY
	aZ = fC
	goto aV
aX:
	aa = 0
	P = m.T0[cf].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, aa, aa, aa)
	a = m.M
	fH = m.G0
	q = fH - 64
	m.G0 = q
	as = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if P != 0 {
		goto a3
	}
	if as == 0 {
		goto a4
	}
	fI = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if fI != 0 {
		D = 0
		goto d
	}
a4:
	a1 = 0
	cg = *(*int32)(unsafe.Add(a, _consts[3]))
	if k == a1 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k
	fJ = Fn4459(m, O, cg, 16854222, q+16)
	a = m.M
	D = a1
d:
	m.G0 = q + 64
	E = D
	goto aY
a3:
	if as == 0 {
		D = P
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(as+4)))
	if fL == 0 {
		D = P
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ci
	if ci != 0 {
		goto L
	}
	Fn2323(m, P)
	a = m.M
L:
	a2 = 0
	cj = *(*int32)(unsafe.Add(a, _consts[3]))
	if k == a2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = k
	fM = Fn4489(m, O, cj, 16794399, q+48)
	a = m.M
	D = a2
	goto d
a5:
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	fK = Fn4459(m, O, cg, 16854176, q)
	a = m.M
	D = a1
	goto d
a6:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = aa
	fN = Fn4489(m, O, cj, 16794356, q+32)
	a = m.M
	D = a2
	goto d
aZ:
	cm = 0
	cn = 4
	co = *(*int32)(unsafe.Add(a, uint32(E+cn)))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(co+87))))
	if fO&cn != cm {
		d = E
		e = cm
		goto m
	}
	fP = *(*int32)(unsafe.Add(a, uint32(co+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fP
	a3 = 0
	fQ = *(*int32)(unsafe.Add(a, _consts[8]))
	fR = Fn4454(m, fQ, 17024441, c+64)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		b = a3
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		b = a3
		goto a
	}
	Fn2323(m, E)
	a = m.M
	b = a3
	goto a
z:
	if e == 0 {
		goto p
	}
	fW = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if fW != 0 {
		goto a7
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto p
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto p
	}
	Fn2323(m, e)
	a = m.M
p:
	r = Fn2349(m, i, 19702276)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		goto M
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		goto M
	}
	Fn2323(m, i)
	a = m.M
M:
	if r != 0 {
		goto a8
	}
	if d != 0 {
		goto a9
	}
	b = 0
	goto a
a7:
	if d == 0 {
		goto ba
	}
	af = Fn2349(m, i, 19702308)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c3 {
		goto N
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c4
	if c4 != 0 {
		goto N
	}
	Fn2323(m, i)
	a = m.M
N:
	if af != 0 {
		goto bb
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c5 {
		goto O
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c6
	if c6 != 0 {
		goto O
	}
	Fn2323(m, d)
	a = m.M
O:
	a9 = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c7 {
		b = a9
		goto a
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c8
	if c8 != 0 {
		b = a9
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = a9
	goto a
a8:
	if d != 0 {
		goto bc
	}
	fX = 0
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[15])))
	if au == fX {
		goto bd
	}
	fY = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[15]))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[16]))) = fZ + -1
	Fn2386(m, au)
	a = m.M
	Q = au
be:
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = -1
	base.MemoryFill(m, Q+16, int32(0), int32(4))
	cJ = *(*int32)(unsafe.Add(a, _consts[4]))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+3836)))
	cL = cK + 4
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	a4 = Q + -8
	*(*int32)(unsafe.Add(a, uint32(cM))) = a4
	cN = Q + -4
	f0 = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM | f0&3
	cO = cJ + 3824
	f1 = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = f1 + 1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cK
	*(*int32)(unsafe.Add(a, uint32(cL))) = a4
	a5 = Q
bf:
	if a5 == 0 {
		goto k
	}
	aj = 0
	v = a5
	goto s
a9:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(cG <= 1073741823) {
		b = 0
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		b = 0
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = 0
	goto a
k:
	a8 = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c1 {
		b = a8
		goto a
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	if c2 != 0 {
		b = a8
		goto a
	}
	Fn2323(m, r)
	a = m.M
	b = a8
	goto a
bc:
	cP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	F = cP + 1
	if F != 0 {
		goto bg
	}
	ae = 19731580
q:
	if ae != 0 {
		aj = cP
		v = ae
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	if c0 != 0 {
		goto k
	}
	Fn2323(m, d)
	a = m.M
	goto k
bh:
	a5 = 0
	goto bf
bd:
	cI = Fn4590(m, 19637168, 1)
	a = m.M
	if cI != 0 {
		Q = cI
		goto be
	}
	goto bh
bg:
	if !(-1 < F) {
		Fn4503(m, 16937735, 40)
		a = m.M
		ae = 0
		goto q
	}
	if 20 < uint32(F) {
		goto bi
	}
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[4]))
	av = f3 + F<<3
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[9])))
	if aw == f2 {
		goto P
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[9]))) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[10]))) = f5 + -1
	Fn2386(m, aw)
	a = m.M
	a6 = aw
bj:
	*(*int32)(unsafe.Add(a, uint32(a6+12))) = -1
	ad = a6
bk:
	cS = F << 2
	if cS == 0 {
		goto bl
	}
	base.MemoryFill(m, ad+16, int32(0), cS)
bl:
	cT = *(*int32)(unsafe.Add(a, _consts[4]))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+3836)))
	cV = cU + 4
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a7 = ad + -8
	*(*int32)(unsafe.Add(a, uint32(cW))) = a7
	cX = ad + -4
	f6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cW | f6&3
	cY = cT + 3824
	f7 = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = f7 + 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cU
	*(*int32)(unsafe.Add(a, uint32(cV))) = a7
	ae = ad
	goto q
Q:
	ae = 0
	goto q
bm:
	cR = Fn4493(m)
	a = m.M
	if cR != 0 {
		ad = cR
		goto bk
	}
	goto Q
P:
	cQ = Fn4590(m, 19637168, F)
	a = m.M
	if cQ != 0 {
		a6 = cQ
		goto bj
	}
	goto Q
bi:
	if 536870907 < uint32(F) {
		goto bm
	}
	goto P
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dt {
		goto R
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = du
	if du != 0 {
		goto R
	}
	Fn2323(m, i)
	a = m.M
R:
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		goto S
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		goto S
	}
	Fn2323(m, e)
	a = m.M
S:
	gh = 0
	gi = m.G0
	dx = 16
	ah = gi - dx
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah))) = 16937679
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 8348
	gj = *(*int32)(unsafe.Add(a, _consts[0]))
	gk = *(*int32)(unsafe.Add(a, _consts[3]))
	gl = Fn4459(m, gj, gk, 16855515, ah)
	a = m.M
	m.G0 = ah + dx
	b = 0
	goto a
bb:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f8
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	c9 = 3
	f9 = m.G0
	ag = f9 - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = c + 48
	ga = 0
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[46])))
	if ay == ga {
		goto bn
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[46]))) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[47]))) = gc + -1
	Fn2386(m, ay)
	a = m.M
	G = ay
bo:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	db = c9
	ba = G + 16
	dc = 0
bp:
	dd = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dd + 4
	de = 1
	az = *(*int32)(unsafe.Add(a, uint32(dd)))
	if dc&de != 0 {
		bb = de
		goto bq
	}
	gd = *(*int32)(unsafe.Add(a, uint32(az+4)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+85))))
	bb = int32(uint32(ge&64) >> 6)
bq:
	df = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < df {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = df + 1
br:
	*(*int32)(unsafe.Add(a, uint32(ba))) = az
	dg = db + -1
	if dg != 0 {
		db = dg
		ba = ba + 4
		dc = bb
		goto bp
	}
	if bb == 0 {
		aA = G
		goto T
	}
	dh = *(*int32)(unsafe.Add(a, _consts[4]))
	di = *(*int32)(unsafe.Add(a, uint32(dh+3836)))
	dj = di + 4
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bc = G + -8
	*(*int32)(unsafe.Add(a, uint32(dk))) = bc
	dl = G + -4
	gf = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dk | gf&3
	dm = dh + 3824
	gg = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = gg + 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = di
	*(*int32)(unsafe.Add(a, uint32(dj))) = bc
	aA = G
T:
	m.G0 = ag + 16
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dn {
		goto U
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = do
	if do != 0 {
		goto U
	}
	Fn2323(m, d)
	a = m.M
U:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dp {
		goto V
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dq
	if dq != 0 {
		goto V
	}
	Fn2323(m, e)
	a = m.M
V:
	if aA == 0 {
		goto bs
	}
	S = 0
	g = af
	h = aA
	goto b
bt:
	aA = 0
	goto T
bn:
	da = Fn4590(m, 19637168, c9)
	a = m.M
	if da != 0 {
		G = da
		goto bo
	}
	goto bt
bs:
	bd = 0
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dr {
		b = bd
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ds
	if ds != 0 {
		b = bd
		goto a
	}
	Fn2323(m, af)
	a = m.M
	b = bd
	goto a
at:
	dD = *(*int32)(unsafe.Add(a, uint32(aC+88)))
	if dD == 0 {
		goto bu
	}
	gr = *(*int32)(unsafe.Add(a, uint32(dD+4)))
	if gr != 0 {
		u = 0
		goto f
	}
bu:
	gs = 0
	gt = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4466(m, aC, gt, 16896653)
	a = m.M
	u = gs
	goto f
au:
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = dC
	gu = Fn2373(m, H)
	a = m.M
	if gu != 0 {
		goto bv
	}
	gv = *(*int32)(unsafe.Add(a, uint32(H+4)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv+12)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = gw
	gx = 0
	gy = *(*int32)(unsafe.Add(a, _consts[8]))
	gz = Fn4459(m, aC, gy, 16904163, ai)
	a = m.M
	aD = gx
bw:
	dE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dE {
		u = aD
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dF
	if dF != 0 {
		u = aD
		goto f
	}
	Fn2323(m, H)
	a = m.M
	u = aD
	goto f
bv:
	gA = Fn910(m, aC, H, 16873797, dC)
	a = m.M
	aD = gA
	goto bw
al:
	if d != 0 {
		goto t
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dS = *(*int32)(unsafe.Add(a, uint32(gB+84)))
	if dS&33554432 != 0 {
		S = 0
		g = r
		h = v
		goto b
	}
	S = int32(uint32(dS^-1)>>29) & 1
	g = r
	h = v
	goto b
aj:
	gC = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC+87))))
	if gD&2 != 0 {
		goto bx
	}
	dZ = 19619644
	d0 = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < d0 {
		l = dZ
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = d0 + 1
	l = dZ
W:
	gE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE+87))))
	if gF&32 != 0 {
		goto by
	}
	d2 = 19619644
	d3 = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < d3 {
		T = d2
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = d3 + 1
	T = d2
X:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	eh = 5
	ei = 16
	gG = m.G0
	al = gG - ei
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = c + ei
	gH = 0
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[49])))
	if aH == gH {
		goto bz
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[49]))) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[50]))) = gJ + -1
	Fn2386(m, aH)
	a = m.M
	I = aH
bA:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = -1
	ek = eh
	bm = I + 16
	el = 0
bB:
	em = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = em + 4
	en = 1
	aI = *(*int32)(unsafe.Add(a, uint32(em)))
	if el&en != 0 {
		bn = en
		goto bC
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK+85))))
	bn = int32(uint32(gL&64) >> 6)
bC:
	eo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eo {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = eo + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(bm))) = aI
	ep = ek + -1
	if ep != 0 {
		ek = ep
		bm = bm + 4
		el = bn
		goto bB
	}
	if bn == 0 {
		am = I
		goto Y
	}
	eq = *(*int32)(unsafe.Add(a, _consts[4]))
	er = *(*int32)(unsafe.Add(a, uint32(eq+3836)))
	es = er + 4
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bo = I + -8
	*(*int32)(unsafe.Add(a, uint32(et))) = bo
	eu = I + -4
	gM = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = et | gM&3
	ev = eq + 3824
	gN = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = gN + 1
	*(*int32)(unsafe.Add(a, uint32(bo))) = er
	*(*int32)(unsafe.Add(a, uint32(es))) = bo
	am = I
Y:
	m.G0 = al + 16
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ew {
		goto Z
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ex
	if ex != 0 {
		goto Z
	}
	Fn2323(m, g)
	a = m.M
Z:
	ey = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ey {
		goto aa
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ez
	if ez != 0 {
		goto aa
	}
	Fn2323(m, h)
	a = m.M
aa:
	eA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eA {
		goto ab
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eB
	if eB != 0 {
		goto ab
	}
	Fn2323(m, w)
	a = m.M
ab:
	eC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eC {
		goto ac
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eD
	if eD != 0 {
		goto ac
	}
	Fn2323(m, l)
	a = m.M
ac:
	eE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eE {
		b = am
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eF
	if eF != 0 {
		b = am
		goto a
	}
	Fn2323(m, T)
	a = m.M
	b = am
	goto a
e:
	eb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eb {
		goto ad
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ec
	if ec != 0 {
		goto ad
	}
	Fn2323(m, g)
	a = m.M
ad:
	ed = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ed {
		goto ae
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ee
	if ee != 0 {
		goto ae
	}
	Fn2323(m, h)
	a = m.M
ae:
	bl = 0
	ef = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ef {
		b = bl
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eg
	if eg != 0 {
		b = bl
		goto a
	}
	Fn2323(m, w)
	a = m.M
	b = bl
	goto a
bx:
	d1 = Fn591(m, l0)
	a = m.M
	if d1 == 0 {
		goto e
	}
	l = d1
	goto W
by:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = l0
	ak = Fn920(m, 19714744, c+156, -2147483647, 0)
	a = m.M
	if ak != 0 {
		goto bE
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d4 {
		goto e
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d5
	if d5 != 0 {
		goto e
	}
bF:
	Fn2323(m, l)
	a = m.M
	goto e
bE:
	d6 = Fn591(m, ak)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		goto af
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	if d8 != 0 {
		goto af
	}
	Fn2323(m, ak)
	a = m.M
af:
	if d6 != 0 {
		T = d6
		goto X
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d9 {
		goto e
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ea
	if ea != 0 {
		goto e
	}
	goto bF
ag:
	am = 0
	goto Y
bz:
	ej = Fn4590(m, 19637168, eh)
	a = m.M
	if ej != 0 {
		I = ej
		goto bA
	}
	goto ag
	goto ag
}
func Fn3361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d1, bF, d, d2, d3, d4, d5, d6, Y, bG, bH, aX, aY, bI, d7, c int32
	var g, bJ, bK, aZ, bL, d8, bM, bN, aq, bO, d9, ea, bP, H, eb, ec int32
	var ed, ee, I, bQ, ef, bR, bS, bT, e, eg, Z, L, ar, N, bU, O int32
	var eh, bV, ei, a0, ej, ek, bW, bX, a1, P, bY, Q, el, aa, em, bZ int32
	var en, eo, a2, ep, eq, er, es, b0, b1, a3, b, a4, et, eu, b2, as int32
	var ev, a5, ew, ex, b3, b4, at, ab, ac, k, ad, l, b5, z, au, av int32
	var ae, af, b6, ey, aw, b7, b8, ez, b9, eA, eB, eC, eD, a6, ca, ax int32
	var ay, az, aA, cb, cc, cd, ce, aB, ag, ah, cf, eE, aC, a7, cg, eF int32
	var ch, eG, A, eH, ci, eI, cj, eJ, ck, eK, a8, cl, aD, aE, aF, aG int32
	var a9, cm, eL, cn, co, cp, cq, cr, aH, J, aI, R, eM, eN, ba, cs int32
	var B, aJ, n, ct, eO, aK, eP, cu, eQ, cv, eR, bb, cw, cx, cy, j int32
	var o, C, ai, h, D, cz, eS, cA, S, cB, eT, E, cC, eU, eV, eW int32
	var eX, eY, eZ, e0, aL, cD, cE, e1, T, cF, e2, F, cG, e3, e4, e5 int32
	var e6, e7, e8, e9, aM, cH, cI, cJ, bc, cK, bd, fa, fb, be, cL, fc int32
	var bf, fd, fe, bg, bh, ff, fg, K, cM, cN, fh, cO, cP, fi, i, aN int32
	var aO, U, cQ, V, fj, cR, fk, bi, fl, fm, cS, cT, bj, W, cU, X int32
	var fn, aj, fo, cV, fp, fq, bk, fr, fs, ft, fu, cW, cX, bl, aP, cY int32
	var ak, bm, cZ, bn, bo, c0, fv, fw, c1, c2, c3, bp, c4, p, q, fx int32
	var r, fy, c5, fz, fA, c6, fB, fC, c7, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, c8, c9, aQ, da, al, bq, db, br, bs, dc, fN, dd, de int32
	var df, bt, dg, s, t, fO, dh, fP, di, fQ, dj, fR, dk, fS, fT, fU int32
	var fV, dl, dm, G, dn, do, am, aR, dp, dq, aS, dr, ds, an, bu, fW int32
	var fX, bv, fY, bw, dt, fZ, f0, du, dv, aT, dw, dx, aU, dy, dz, aV int32
	var dA, dB, aW, f1, f2, bx, by, ao, dC, dD, dE, bz, bA, f3, f4, dF int32
	var dG, dH, dI, dJ, u, v, f5, w, f6, dK, f7, f8, dL, f9, ga, dM int32
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, dN, bB, bC, ap, dO, dP int32
	var dQ, bD, bE, gl, dR, dS, dT, dU, dV, x, y, gm, dW, gn, dX, gp int32
	var dY, gq, dZ, gr, gs, gt, gu, d0, f int32
	d1 = m.G0
	bF = 16
	d = d1 - bF
	m.G0 = d
	d2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2+87))))
	if d3&bF != 0 {
		goto G
	}
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[8]))
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = Fn3310(m, 16861263)
	a = m.M
	if Y == d4 {
		goto h
	}
	Fn4458(m, d6, d5, Y)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bH
	if bH != 0 {
		goto h
	}
	Fn2323(m, Y)
	a = m.M
h:
	f = 0
a:
	m.G0 = d + 16
	return f
G:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aY = int32(uint32(aX)>>2) & 7
	if aX&32 == 0 {
		goto H
	}
	if aX&64 != 0 {
		goto I
	}
	bI = 28
J:
	c = l0 + bI
K:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bJ = 0
	if aY != 4 {
		aq = bJ
		goto o
	}
	bK = c + g<<2
	if uint32(bK) <= uint32(c) {
		aq = bJ
		goto o
	}
	aZ = c
	bL = 0
L:
	d8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bM = bL + base.B2i32(65535 < uint32(d8))
	bN = aZ + 4
	if uint32(bN) < uint32(bK) {
		aZ = bN
		bL = bM
		goto L
	}
	aq = bM
o:
	if l2 != 0 {
		goto M
	}
	bO = 1073741822
N:
	if g <= bO-aq {
		goto O
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ea = Fn1228(m, d9)
	a = m.M
	f = ea
	goto a
H:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c = d7
	goto K
I:
	bI = 20
	goto J
O:
	bP = 1
	H = (g + base.B2i32(l2 == 0) + aq) << (uint(bP) % 32)
	if aY != bP {
		goto P
	}
	if -1 < H {
		goto Q
	}
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ec, 16883995)
	a = m.M
	e = eb
i:
	if e == 0 {
		f = 0
		goto a
	}
	if l2 == 0 {
		goto R
	}
	Z = e + 16
S:
	if 1 <= g {
		goto T
	}
	f = e
	goto a
M:
	bO = 1073741823
	goto N
p:
	if uint32(ap) < uint32(L) {
		goto U
	}
	f = e
	goto a
q:
	if uint32(ao) < uint32(L) {
		goto V
	}
	f = e
	goto a
P:
	b = Fn774(m, H, 0)
	a = m.M
	if b != 0 {
		goto W
	}
	f = 0
	goto a
Q:
	if H == 0 {
		e = 19690960
		goto i
	}
	if !(uint32(H) < 2147483631) {
		ed = 0
		ee = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, ee, 16905618)
		a = m.M
		e = ed
		goto i
	}
	I = Fn2589(m, H+17)
	a = m.M
	if I == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 19575216
	bQ = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < bQ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = bQ + 1
Y:
	Fn2386(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(I+8))) = H
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(I+H+16))) = uint8(ef)
	bS = I
Z:
	bT = bS
aa:
	e = bT
	goto i
X:
	bR = Fn4493(m)
	a = m.M
	if bR != 0 {
		bS = bR
		goto Z
	}
	bT = 0
	goto aa
R:
	eg = 65279
	*(*uint16)(unsafe.Add(a, uint32(e+16))) = uint16(eg)
	Z = e + 18
	goto S
T:
	L = c + g
	ar = c + g&2147483644
	if 0 < l2 {
		goto ab
	}
	if uint32(c) < uint32(ar) {
		goto ac
	}
	bB = Z
	bC = c
	ap = c
	goto p
ab:
	if uint32(c) < uint32(ar) {
		goto ad
	}
	bx = Z
	by = c
	ao = c
	goto q
ac:
	N = Z
	bU = c
	O = c
ae:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(eh)
	bV = 2
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	*(*uint16)(unsafe.Add(a, uint32(N+bV))) = uint16(ei)
	a0 = 4
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(O+bV))))
	*(*uint16)(unsafe.Add(a, uint32(N+a0))) = uint16(ej)
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	*(*uint16)(unsafe.Add(a, uint32(N+6))) = uint16(ek)
	bW = bU + a0
	bX = N + 8
	a1 = O + a0
	if uint32(a1) < uint32(ar) {
		N = bX
		bU = bW
		O = a1
		goto ae
	}
	bB = bX
	bC = bW
	ap = a1
	goto p
ad:
	P = Z
	bY = c
	Q = c
af:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aa = 8
	em = el << (uint(aa) % 32)
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(em)
	bZ = 2
	en = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	eo = en << (uint(aa) % 32)
	*(*uint16)(unsafe.Add(a, uint32(P+bZ))) = uint16(eo)
	a2 = 4
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(Q+bZ))))
	eq = ep << (uint(aa) % 32)
	*(*uint16)(unsafe.Add(a, uint32(P+a2))) = uint16(eq)
	er = int32(*(*uint8)(unsafe.Add(a, uint32(Q+3))))
	es = er << (uint(aa) % 32)
	*(*uint16)(unsafe.Add(a, uint32(P+6))) = uint16(es)
	b0 = bY + a2
	b1 = P + aa
	a3 = Q + a2
	if uint32(a3) < uint32(ar) {
		P = b1
		bY = b0
		Q = a3
		goto af
	}
	bx = b1
	by = b0
	ao = a3
	goto q
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if a4 == 0 {
		b2 = b
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if et == 0 {
		goto ag
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a4+20)))
	as = eu
ah:
	if l2 != 0 {
		a5 = as
		goto ai
	}
	ev = 65279
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(ev)
	a5 = as + 2
ai:
	if g != 0 {
		goto aj
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b+260)))
	ex = Fn776(m, b, ew)
	a = m.M
	f = ex
	goto a
r:
	as = b2
	goto ah
ag:
	b2 = a4 + 16
	goto r
aj:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b3
	if g < 1 {
		an = a5
		goto f
	}
	if l2 != 0 {
		goto ak
	}
	b4 = 16981049
al:
	if l2 < 0 {
		goto am
	}
	at = b4
an:
	ab = c + g<<1
	ac = c + g<<2
	k = a5
	ad = 0
ao:
	l = g - ad
	if aY != 2 {
		goto ap
	}
	b5 = 1
	z = c + ad<<(uint(b5)%32)
	au = z + l&2147483644<<(uint(b5)%32)
	if 0 < l2 {
		goto aq
	}
	if uint32(z) < uint32(au) {
		goto ar
	}
	ax = k
	ay = z
s:
	if uint32(ab) <= uint32(ay) {
		j = ax
		o = l
		goto b
	}
	az = ax
	aA = ay
as:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if cb&63488 == 55296 {
		goto at
	}
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(cb)
	cc = 2
	cd = az + cc
	ce = aA + cc
	if uint32(ce) < uint32(ab) {
		az = cd
		aA = ce
		goto as
	}
	j = cd
	o = l
b:
	C = o + ad
	if C != g {
		goto au
	}
	am = j
av:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aR == 0 {
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dp {
		goto j
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dq
	if dq != 0 {
		goto j
	}
	Fn2323(m, aR)
	a = m.M
j:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS == 0 {
		an = am
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dr {
		an = am
		goto f
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ds
	if ds != 0 {
		an = am
		goto f
	}
	Fn2323(m, aS)
	a = m.M
	an = am
f:
	bu = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if bu == 0 {
		bv = b
		goto t
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if fW == 0 {
		goto aw
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bu+20)))
	bv = fX
t:
	fY = Fn776(m, b, an-bv)
	a = m.M
	f = fY
	goto a
g:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aT == 0 {
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dw {
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dx
	if dx != 0 {
		goto k
	}
	Fn2323(m, aT)
	a = m.M
k:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU == 0 {
		goto l
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dy {
		goto l
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dz
	if dz != 0 {
		goto l
	}
	Fn2323(m, aU)
	a = m.M
l:
	if b == 0 {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if aV == 0 {
		goto m
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dA {
		goto m
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dB
	if dB != 0 {
		goto m
	}
	Fn2323(m, aV)
	a = m.M
m:
	aW = *(*int32)(unsafe.Add(a, _consts[4]))
	f1 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[52])))
	if f1 != 0 {
		goto ax
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f2
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[52]))) = 1
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[53]))) = b
ay:
	f = 0
	goto a
n:
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < du {
		goto g
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dv
	if dv != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
	goto g
v:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bw == 0 {
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(dt+87))))
	if fZ&64 == 0 {
		goto az
	}
	Fn4462(m, dt, bw)
	a = m.M
aA:
	goto n
ak:
	b4 = 16913589
	goto al
am:
	at = 16905265
	goto an
ap:
	aH = c + ad<<2
	if 0 < l2 {
		goto aB
	}
	if uint32(aH) < uint32(ac) {
		goto aC
	}
	j = k
	o = l
	goto b
w:
	j = cr
	o = l + ((ab-cq)>>1 ^ -1)
	goto b
at:
	cq = aA + 2
	cr = az
	goto w
aq:
	if uint32(z) < uint32(au) {
		goto aD
	}
	aD = k
	aE = z
x:
	if uint32(ab) <= uint32(aE) {
		j = aD
		o = l
		goto b
	}
	aF = aD
	aG = aE
aE:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if a9&63488 == 55296 {
		goto aF
	}
	cm = 8
	eL = a9<<(uint(cm)%32) | int32(uint32(a9)>>(uint(cm)%32))
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(eL)
	cn = 2
	co = aF + cn
	cp = aG + cn
	if uint32(cp) < uint32(ab) {
		aF = co
		aG = cp
		goto aE
	}
	j = co
	o = l
	goto b
ar:
	av = 0
aG:
	ae = k + av
	af = z + av
	b6 = af + 2
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	aw = 55296
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	b8 = af + 4
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	b9 = af + 6
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if uint32((ey^aw)&(b7^aw)&(ez^aw)&(eA^aw)&65535) < 2048 {
		ax = ae
		ay = af
		goto s
	}
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(b7)
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	*(*uint16)(unsafe.Add(a, uint32(ae+2))) = uint16(eB)
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	*(*uint16)(unsafe.Add(a, uint32(ae+4))) = uint16(eC)
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	*(*uint16)(unsafe.Add(a, uint32(ae+6))) = uint16(eD)
	a6 = av + 8
	ca = z + a6
	if uint32(ca) < uint32(au) {
		av = a6
		goto aG
	}
	ax = k + a6
	ay = ca
	goto s
aD:
	aB = 0
aH:
	ag = k + aB
	ah = z + aB
	cf = ah + 2
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	aC = 55296
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	cg = ah + 4
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	ch = ah + 6
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	if uint32((eE^aC)&(a7^aC)&(eF^aC)&(eG^aC)&65535) < 2048 {
		aD = ag
		aE = ah
		goto x
	}
	A = 8
	eH = a7<<(uint(A)%32) | int32(uint32(a7&65280)>>(uint(A)%32))
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(eH)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	eI = ci<<(uint(A)%32) | int32(uint32(ci)>>(uint(A)%32))
	*(*uint16)(unsafe.Add(a, uint32(ag+2))) = uint16(eI)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	eJ = cj<<(uint(A)%32) | int32(uint32(cj)>>(uint(A)%32))
	*(*uint16)(unsafe.Add(a, uint32(ag+4))) = uint16(eJ)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	eK = ck<<(uint(A)%32) | int32(uint32(ck)>>(uint(A)%32))
	*(*uint16)(unsafe.Add(a, uint32(ag+6))) = uint16(eK)
	a8 = aB + A
	cl = z + a8
	if uint32(cl) < uint32(au) {
		aB = a8
		goto aH
	}
	aD = k + a8
	aE = cl
	goto x
aF:
	cq = aG + 2
	cr = aF
	goto w
y:
	j = cx
	o = l + ((ac-(cy+4))>>2 ^ -1)
	goto b
aI:
	B = k
	aJ = aH
aJ:
	n = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 55295 < uint32(n) {
		goto aK
	}
	ct = 8
	eO = n<<(uint(ct)%32) | int32(uint32(n)>>(uint(ct)%32))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(eO)
aL:
	bb = B + 2
aM:
	cw = aJ + 4
	if uint32(cw) < uint32(ac) {
		B = bb
		aJ = cw
		goto aJ
	}
	j = bb
	o = l
	goto b
aC:
	J = k
	aI = aH
aN:
	R = *(*int32)(unsafe.Add(a, uint32(aI)))
	if uint32(R) <= 55295 {
		goto z
	}
	if uint32(R) < 57344 {
		cx = J
		cy = aI
		goto y
	}
	if uint32(R) < 65536 {
		goto z
	}
	eM = R&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(J+2))) = uint16(eM)
	eN = int32(uint32(R)>>10) + -10304
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(eN)
	ba = J + 4
aO:
	cs = aI + 4
	if uint32(cs) < uint32(ac) {
		J = ba
		aI = cs
		goto aN
	}
	j = ba
	o = l
	goto b
aB:
	if uint32(aH) < uint32(ac) {
		goto aI
	}
	j = k
	o = l
	goto b
z:
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(R)
	ba = J + 2
	goto aO
aK:
	if uint32(n) < 57344 {
		cx = B
		cy = aJ
		goto y
	}
	if !(uint32(n) < 65536) {
		aK = 8
		eP = int32(uint32(n&768)>>(uint(aK)%32)) | n<<(uint(aK)%32) | 220
		*(*uint16)(unsafe.Add(a, uint32(B+2))) = uint16(eP)
		cu = int32(uint32(n)>>10) + 55232
		eQ = int32(uint32(cu)>>(uint(aK)%32))&255 | cu<<(uint(aK)%32)
		*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(eQ)
		bb = B + 4
		goto aM
	}
	cv = 8
	eR = n<<(uint(cv)%32) | int32(uint32(n)>>(uint(cv)%32))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(eR)
	goto aL
au:
	ai = C + 1
	h = Fn3365(m, l1, d+12, at, 16924332, l0, d+8, C, ai, d+4)
	a = m.M
	if h == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+8)))
	cz = h + 4
	eS = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(eS+84)))
	if cA&134217728 == 0 {
		goto aP
	}
	if D&1 == 0 {
		goto aQ
	}
	S = d + 8
	cB = 16924332
	eT = m.G0
	E = eT - 32
	m.G0 = E
	cC = *(*int32)(unsafe.Add(a, uint32(S)))
	if cC != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(E+16))) = cB
	*(*int32)(unsafe.Add(a, uint32(E))) = at
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ai
	eU = *(*int32)(unsafe.Add(a, _consts[54]))
	eV = Fn909(m, eU, 16811062, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S))) = eV
d:
	m.G0 = E + 32
	goto v
A:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = C - bc + cJ
	if 1 <= cK {
		goto aS
	}
	K = j
	cM = cA
aT:
	cN = h + 16
	if cM&134217728 == 0 {
		goto aU
	}
	if D == 0 {
		goto aV
	}
	base.MemoryCopy(m, K, cN, D)
aV:
	fh = base.I32_div_s(D, int32(2))
	G = K + fh<<1
c:
	dn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dn {
		goto B
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = do
	if do != 0 {
		goto B
	}
	Fn2323(m, h)
	a = m.M
B:
	if bc < g {
		k = G
		ad = bc
		goto ao
	}
	am = G
	goto av
aQ:
	cJ = D >> 1
	goto A
aP:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if e1&64 != 0 {
		cJ = D
		goto A
	}
	T = d + 8
	cF = 16924332
	e2 = m.G0
	F = e2 - 32
	m.G0 = F
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	if cG != 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(F+16))) = cF
	*(*int32)(unsafe.Add(a, uint32(F))) = at
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ai
	e3 = *(*int32)(unsafe.Add(a, _consts[54]))
	e4 = Fn909(m, e3, 16811062, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = e4
e:
	m.G0 = F + 32
	goto v
aR:
	eW = Fn1211(m, cC, C)
	a = m.M
	if eW != 0 {
		goto C
	}
	eX = *(*int32)(unsafe.Add(a, uint32(S)))
	eY = Fn1217(m, eX, ai)
	a = m.M
	if eY != 0 {
		goto C
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(S)))
	e0 = Fn1223(m, eZ, cB)
	a = m.M
	if e0 == 0 {
		goto d
	}
C:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if aL == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cD {
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cE
	if cE != 0 {
		goto d
	}
	Fn2323(m, aL)
	a = m.M
	goto d
aW:
	e5 = Fn1211(m, cG, C)
	a = m.M
	if e5 != 0 {
		goto D
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	e7 = Fn1217(m, e6, ai)
	a = m.M
	if e7 != 0 {
		goto D
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(T)))
	e9 = Fn1223(m, e8, cF)
	a = m.M
	if e9 == 0 {
		goto e
	}
D:
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if aM == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cH {
		goto e
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cI
	if cI != 0 {
		goto e
	}
	Fn2323(m, aM)
	a = m.M
	goto e
aS:
	bd = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if bd == 0 {
		be = b
		goto E
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if fa == 0 {
		goto aX
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bd+20)))
	be = fb
E:
	cL = 0
	fc = Fn778(m, b, cK<<1)
	a = m.M
	if fc < cL {
		bh = cL
		goto aY
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if bf == 0 {
		bg = b
		goto F
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if fd == 0 {
		goto aZ
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bf+20)))
	bg = fe
F:
	bh = bg + (j - be)
aY:
	if bh == 0 {
		goto n
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cz)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff+84)))
	K = bh
	cM = fg
	goto aT
aX:
	be = bd + 16
	goto E
aZ:
	bg = bf + 16
	goto F
aU:
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO&32 == 0 {
		goto a0
	}
	if cO&64 != 0 {
		goto a1
	}
	cP = 28
a2:
	i = h + cP
a3:
	aN = i + D
	aO = i + D&-4
	if 0 < l2 {
		goto a4
	}
	if uint32(i) < uint32(aO) {
		goto a5
	}
	aQ = K
	da = i
	al = i
a6:
	if uint32(aN) <= uint32(al) {
		G = aQ
		goto c
	}
	bq = aN - da
	db = bq & 7
	if db != 0 {
		goto a7
	}
	bt = aQ
	dg = al
a8:
	if uint32(bq+-1) < 7 {
		G = bt
		goto c
	}
	s = bt
	t = dg
a9:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(fO)
	dh = 2
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	*(*uint16)(unsafe.Add(a, uint32(s+dh))) = uint16(fP)
	di = 4
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(t+dh))))
	*(*uint16)(unsafe.Add(a, uint32(s+di))) = uint16(fQ)
	dj = 6
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(t+3))))
	*(*uint16)(unsafe.Add(a, uint32(s+dj))) = uint16(fR)
	dk = 8
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(t+di))))
	*(*uint16)(unsafe.Add(a, uint32(s+dk))) = uint16(fS)
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(t+5))))
	*(*uint16)(unsafe.Add(a, uint32(s+10))) = uint16(fT)
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(t+dj))))
	*(*uint16)(unsafe.Add(a, uint32(s+12))) = uint16(fU)
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(t+7))))
	*(*uint16)(unsafe.Add(a, uint32(s+14))) = uint16(fV)
	dl = s + 16
	dm = t + dk
	if dm != al+bq {
		s = dl
		t = dm
		goto a9
	}
	G = dl
	goto c
a0:
	fi = *(*int32)(unsafe.Add(a, uint32(h+28)))
	i = fi
	goto a3
a1:
	cP = 20
	goto a2
a4:
	if uint32(i) < uint32(aO) {
		goto ba
	}
	aP = K
	cY = i
	ak = i
bb:
	if uint32(aN) <= uint32(ak) {
		G = aP
		goto c
	}
	bm = aN - cY
	cZ = bm & 7
	if cZ != 0 {
		goto bc
	}
	bp = aP
	c4 = ak
bd:
	if uint32(bm+-1) < 7 {
		G = bp
		goto c
	}
	p = bp
	q = c4
be:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = 8
	fy = fx << (uint(r) % 32)
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(fy)
	c5 = 2
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	fA = fz << (uint(r) % 32)
	*(*uint16)(unsafe.Add(a, uint32(p+c5))) = uint16(fA)
	c6 = 4
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(q+c5))))
	fC = fB << (uint(r) % 32)
	*(*uint16)(unsafe.Add(a, uint32(p+c6))) = uint16(fC)
	c7 = 6
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	fE = fD << (uint(r) % 32)
	*(*uint16)(unsafe.Add(a, uint32(p+c7))) = uint16(fE)
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(q+c6))))
	fG = fF << (uint(r) % 32)
	*(*uint16)(unsafe.Add(a, uint32(p+r))) = uint16(fG)
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	fI = fH << (uint(r) % 32)
	*(*uint16)(unsafe.Add(a, uint32(p+10))) = uint16(fI)
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(q+c7))))
	fK = fJ << (uint(r) % 32)
	*(*uint16)(unsafe.Add(a, uint32(p+12))) = uint16(fK)
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	fM = fL << (uint(r) % 32)
	*(*uint16)(unsafe.Add(a, uint32(p+14))) = uint16(fM)
	c8 = p + 16
	c9 = q + r
	if c9 != ak+bm {
		p = c8
		q = c9
		goto be
	}
	G = c8
	goto c
a5:
	U = K
	cQ = i
	V = i
bf:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(fj)
	cR = 2
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(V+1))))
	*(*uint16)(unsafe.Add(a, uint32(U+cR))) = uint16(fk)
	bi = 4
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(V+cR))))
	*(*uint16)(unsafe.Add(a, uint32(U+bi))) = uint16(fl)
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(V+3))))
	*(*uint16)(unsafe.Add(a, uint32(U+6))) = uint16(fm)
	cS = cQ + bi
	cT = U + 8
	bj = V + bi
	if uint32(bj) < uint32(aO) {
		U = cT
		cQ = cS
		V = bj
		goto bf
	}
	aQ = cT
	da = cS
	al = bj
	goto a6
ba:
	W = K
	cU = i
	X = i
bg:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aj = 8
	fo = fn << (uint(aj) % 32)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(fo)
	cV = 2
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	fq = fp << (uint(aj) % 32)
	*(*uint16)(unsafe.Add(a, uint32(W+cV))) = uint16(fq)
	bk = 4
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(X+cV))))
	fs = fr << (uint(aj) % 32)
	*(*uint16)(unsafe.Add(a, uint32(W+bk))) = uint16(fs)
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(X+3))))
	fu = ft << (uint(aj) % 32)
	*(*uint16)(unsafe.Add(a, uint32(W+6))) = uint16(fu)
	cW = cU + bk
	cX = W + aj
	bl = X + bk
	if uint32(bl) < uint32(aO) {
		W = cX
		cU = cW
		X = bl
		goto bg
	}
	aP = cX
	cY = cW
	ak = bl
	goto bb
bc:
	bn = aP
	bo = ak
	c0 = cZ
bh:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	fw = fv << 8
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(fw)
	c1 = bn + 2
	c2 = bo + 1
	c3 = c0 + -1
	if c3 != 0 {
		bn = c1
		bo = c2
		c0 = c3
		goto bh
	}
	bp = c1
	c4 = c2
	goto bd
a7:
	br = aQ
	bs = al
	dc = db
bi:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(fN)
	dd = br + 2
	de = bs + 1
	df = dc + -1
	if df != 0 {
		br = dd
		bs = de
		dc = df
		goto bi
	}
	bt = dd
	dg = de
	goto a8
aw:
	bv = bu + 16
	goto t
az:
	f0 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, f0, 16912834)
	a = m.M
	goto aA
u:
	goto ay
ax:
	Fn2582(m, b)
	a = m.M
	goto u
V:
	dC = L - by
	dD = dC & 7
	if dD != 0 {
		goto bj
	}
	dI = bx
	dJ = ao
bk:
	if uint32(by-L) <= 4294967288 {
		goto bl
	}
	f = e
	goto a
bj:
	dE = dD
	bz = bx
	bA = ao
bm:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	f4 = f3 << 8
	*(*uint16)(unsafe.Add(a, uint32(bz))) = uint16(f4)
	dF = bz + 2
	dG = bA + 1
	dH = dE + -1
	if dH != 0 {
		dE = dH
		bz = dF
		bA = dG
		goto bm
	}
	dI = dF
	dJ = dG
	goto bk
bl:
	u = dI
	v = dJ
bn:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = 8
	f6 = f5 << (uint(w) % 32)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(f6)
	dK = 2
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	f8 = f7 << (uint(w) % 32)
	*(*uint16)(unsafe.Add(a, uint32(u+dK))) = uint16(f8)
	dL = 4
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(v+dK))))
	ga = f9 << (uint(w) % 32)
	*(*uint16)(unsafe.Add(a, uint32(u+dL))) = uint16(ga)
	dM = 6
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	gc = gb << (uint(w) % 32)
	*(*uint16)(unsafe.Add(a, uint32(u+dM))) = uint16(gc)
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(v+dL))))
	ge = gd << (uint(w) % 32)
	*(*uint16)(unsafe.Add(a, uint32(u+w))) = uint16(ge)
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	gg = gf << (uint(w) % 32)
	*(*uint16)(unsafe.Add(a, uint32(u+10))) = uint16(gg)
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(v+dM))))
	gi = gh << (uint(w) % 32)
	*(*uint16)(unsafe.Add(a, uint32(u+12))) = uint16(gi)
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(v+7))))
	gk = gj << (uint(w) % 32)
	*(*uint16)(unsafe.Add(a, uint32(u+14))) = uint16(gk)
	dN = v + w
	if dN != ao+dC {
		u = u + 16
		v = dN
		goto bn
	}
	f = e
	goto a
U:
	dO = L - bC
	dP = dO & 7
	if dP != 0 {
		goto bo
	}
	dU = bB
	dV = ap
bp:
	if uint32(bC-L) <= 4294967288 {
		goto bq
	}
	f = e
	goto a
bo:
	dQ = dP
	bD = bB
	bE = ap
br:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(gl)
	dR = bD + 2
	dS = bE + 1
	dT = dQ + -1
	if dT != 0 {
		dQ = dT
		bD = dR
		bE = dS
		goto br
	}
	dU = dR
	dV = dS
	goto bp
bq:
	x = dU
	y = dV
bs:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(gm)
	dW = 2
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	*(*uint16)(unsafe.Add(a, uint32(x+dW))) = uint16(gn)
	dX = 4
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(y+dW))))
	*(*uint16)(unsafe.Add(a, uint32(x+dX))) = uint16(gp)
	dY = 6
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	*(*uint16)(unsafe.Add(a, uint32(x+dY))) = uint16(gq)
	dZ = 8
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(y+dX))))
	*(*uint16)(unsafe.Add(a, uint32(x+dZ))) = uint16(gr)
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	*(*uint16)(unsafe.Add(a, uint32(x+10))) = uint16(gs)
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(y+dY))))
	*(*uint16)(unsafe.Add(a, uint32(x+12))) = uint16(gt)
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(y+7))))
	*(*uint16)(unsafe.Add(a, uint32(x+14))) = uint16(gu)
	d0 = y + dZ
	if d0 != ap+dO {
		x = x + 16
		y = d0
		goto bs
	}
	f = e
	goto a
}
func Fn3362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ed, bW, d, ee, ef, eg, eh, ei, aa, bX, bY, bf, bZ, ej, c, i int32
	var b0, ek, el, b1, G, b2, em, en, eo, ep, H, b3, eq, b4, b5, b6 int32
	var e, ab, P, as, Q, b7, R, er, bg, es, et, eu, b8, b9, bh, S int32
	var ca, T, ev, at, bi, ew, ex, ey, cb, cc, bj, b, bk, ez, eA, cd int32
	var au, bl, eB, eC, ce, cf, av, ac, ad, k, ae, l, cg, ch, I, aw int32
	var J, K, ci, cj, ck, cl, cm, cn, co, cp, bm, ax, ay, az, aA, cq int32
	var cr, cs, L, N, aB, aC, aD, aE, aF, af, aG, n, ct, bn, aH, aI int32
	var aJ, aK, aL, cu, cv, cw, cx, cy, cz, x, aM, aN, ag, ah, cA, aO int32
	var cB, eD, cC, eE, cD, eF, eG, eH, eI, bo, cE, aP, aQ, aR, aS, cF int32
	var cG, cH, cI, aT, ai, aj, aU, aV, cJ, eJ, cK, eK, cL, eL, ak, aW int32
	var y, bp, bq, br, bs, cM, aX, aY, aZ, a0, a1, cN, cO, cP, cQ, cR int32
	var cS, j, o, B, al, g, C, cT, eM, cU, U, cV, eN, D, cW, eO int32
	var eP, eQ, eR, eS, eT, eU, a2, cX, cY, eV, V, cZ, eW, E, c0, eX int32
	var eY, eZ, e0, e1, e2, e3, a3, c1, c2, c3, bt, c4, bu, e4, e5, bv int32
	var c5, e6, bw, e7, e8, bx, by, e9, fa, O, c6, c7, fb, c8, c9, fc int32
	var h, a4, a5, W, da, X, fd, bz, fe, ff, fg, db, dc, bA, Y, dd int32
	var Z, fh, a6, bB, fi, fj, fk, de, df, bC, a7, dg, am, bD, dh, bE int32
	var bF, di, fl, dj, dk, dl, bG, dm, p, q, fm, z, dn, fn, do, fo int32
	var fp, fq, fr, fs, ft, dp, dq, a8, dr, an, bH, ds, bI, bJ, dt, fu int32
	var du, dv, dw, bK, dx, r, s, fv, dy, fw, dz, fx, fy, fz, fA, fB int32
	var fC, dA, dB, F, dC, dD, ao, a9, dE, dF, ba, dG, dH, ap, bL, fD int32
	var fE, bM, fF, bN, dI, fG, fH, dJ, dK, bb, dL, dM, bc, dN, dO, bd int32
	var dP, dQ, be, fI, fJ, bO, bP, aq, dR, dS, dT, bQ, bR, fK, dU, dV int32
	var dW, dX, dY, t, u, fL, A, dZ, fM, d0, fN, fO, fP, fQ, fR, fS int32
	var d1, bS, bT, ar, d2, d3, d4, bU, bV, fT, d5, d6, d7, d8, d9, v int32
	var w, fU, ea, fV, eb, fW, fX, fY, fZ, f0, f1, ec, f int32
	ed = m.G0
	bW = 16
	d = ed - bW
	m.G0 = d
	ee = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee+87))))
	if ef&bW != 0 {
		goto G
	}
	eg = 0
	eh = *(*int32)(unsafe.Add(a, _consts[8]))
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = Fn3310(m, 16861263)
	a = m.M
	if aa == eg {
		goto g
	}
	Fn4458(m, ei, eh, aa)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bX {
		goto g
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bY
	if bY != 0 {
		goto g
	}
	Fn2323(m, aa)
	a = m.M
g:
	f = 0
a:
	m.G0 = d + 16
	return f
G:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bf&32 == 0 {
		goto H
	}
	if bf&64 != 0 {
		goto I
	}
	bZ = 28
J:
	c = l0 + bZ
K:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l2 != 0 {
		goto L
	}
	b0 = 536870910
M:
	if i <= b0 {
		goto N
	}
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	el = Fn1228(m, ek)
	a = m.M
	f = el
	goto a
H:
	ej = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c = ej
	goto K
I:
	bZ = 20
	goto J
N:
	b1 = 2
	G = (i + base.B2i32(l2 == 0)) << (uint(b1) % 32)
	b2 = int32(uint32(bf)>>(uint(b1)%32)) & 7
	if b2 != 1 {
		goto O
	}
	if -1 < G {
		goto P
	}
	em = 0
	en = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, en, 16883995)
	a = m.M
	e = em
h:
	if e == 0 {
		f = 0
		goto a
	}
	if l2 == 0 {
		goto Q
	}
	ab = e + 16
R:
	if 1 <= i {
		goto S
	}
	f = e
	goto a
L:
	b0 = 536870911
	goto M
o:
	if uint32(ar) < uint32(P) {
		goto T
	}
	f = e
	goto a
p:
	if uint32(aq) < uint32(P) {
		goto U
	}
	f = e
	goto a
O:
	b = Fn774(m, G, 0)
	a = m.M
	if b != 0 {
		goto V
	}
	f = 0
	goto a
P:
	if G == 0 {
		e = 19690960
		goto h
	}
	if !(uint32(G) < 2147483631) {
		eo = 0
		ep = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, ep, 16905618)
		a = m.M
		e = eo
		goto h
	}
	H = Fn2589(m, G+17)
	a = m.M
	if H == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H+4))) = 19575216
	b3 = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < b3 {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = b3 + 1
X:
	Fn2386(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(H+8))) = G
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(H+G+16))) = uint8(eq)
	b5 = H
Y:
	b6 = b5
Z:
	e = b6
	goto h
W:
	b4 = Fn4493(m)
	a = m.M
	if b4 != 0 {
		b5 = b4
		goto Y
	}
	b6 = 0
	goto Z
Q:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 65279
	ab = e + 20
	goto R
S:
	P = c + i
	as = c + i&2147483644
	if 0 < l2 {
		goto aa
	}
	if uint32(c) < uint32(as) {
		goto ab
	}
	bS = ab
	bT = c
	ar = c
	goto o
aa:
	if uint32(c) < uint32(as) {
		goto ac
	}
	bO = ab
	bP = c
	aq = c
	goto p
ab:
	Q = ab
	b7 = c
	R = c
ad:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	*(*int32)(unsafe.Add(a, uint32(Q))) = er
	bg = 4
	es = int32(*(*uint8)(unsafe.Add(a, uint32(R+1))))
	*(*int32)(unsafe.Add(a, uint32(Q+bg))) = es
	et = int32(*(*uint8)(unsafe.Add(a, uint32(R+2))))
	*(*int32)(unsafe.Add(a, uint32(Q+8))) = et
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(R+3))))
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = eu
	b8 = b7 + bg
	b9 = Q + 16
	bh = R + bg
	if uint32(bh) < uint32(as) {
		Q = b9
		b7 = b8
		R = bh
		goto ad
	}
	bS = b9
	bT = b8
	ar = bh
	goto o
ac:
	S = ab
	ca = c
	T = c
ae:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	at = 24
	*(*int32)(unsafe.Add(a, uint32(S))) = ev << (uint(at) % 32)
	bi = 4
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(T+1))))
	*(*int32)(unsafe.Add(a, uint32(S+bi))) = ew << (uint(at) % 32)
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(T+2))))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = ex << (uint(at) % 32)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(T+3))))
	*(*int32)(unsafe.Add(a, uint32(S+12))) = ey << (uint(at) % 32)
	cb = ca + bi
	cc = S + 16
	bj = T + bi
	if uint32(bj) < uint32(as) {
		S = cc
		ca = cb
		T = bj
		goto ae
	}
	bO = cc
	bP = cb
	aq = bj
	goto p
V:
	bk = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if bk == 0 {
		cd = b
		goto q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if ez == 0 {
		goto af
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bk+20)))
	au = eA
ag:
	if l2 != 0 {
		bl = au
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 65279
	bl = au + 4
ah:
	if i != 0 {
		goto ai
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b+260)))
	eC = Fn776(m, b, eB)
	a = m.M
	f = eC
	goto a
q:
	au = cd
	goto ag
af:
	cd = bk + 16
	goto q
ai:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ce
	if i < 1 {
		ap = bl
		goto d
	}
	if l2 == 1 {
		goto aj
	}
	cf = 16982627
ak:
	if l2 == -1 {
		goto al
	}
	av = cf
am:
	ac = c + i<<1
	ad = c + i<<2
	k = bl
	ae = 0
an:
	l = i - ae
	cg = l & -4
	if b2 != 2 {
		goto ao
	}
	ch = 1
	I = c + ae<<(uint(ch)%32)
	aw = I + cg<<(uint(ch)%32)
	if 0 < l2 {
		goto ap
	}
	if uint32(aw) <= uint32(I) {
		ax = k
		ay = I
		goto r
	}
	J = k
	K = I
aq:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(K+6))))
	cj = 55296
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(K+2))))
	cm = -10240
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(K+4))))
	if uint32((ci^cj)&((ck^cj)&(cl^cm)&(cn^cm))) < 2048 {
		ax = J
		ay = K
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ck
	*(*int32)(unsafe.Add(a, uint32(J+12))) = ci
	co = 8
	*(*int32)(unsafe.Add(a, uint32(J+co))) = cn
	*(*int32)(unsafe.Add(a, uint32(J+4))) = cl
	cp = J + 16
	bm = K + co
	if uint32(bm) < uint32(aw) {
		J = cp
		K = bm
		goto aq
	}
	ax = cp
	ay = bm
r:
	if uint32(ac) <= uint32(ay) {
		j = ax
		o = l
		goto b
	}
	az = ax
	aA = ay
ar:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if cq&63488 == 55296 {
		cx = az
		cy = aA
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cq
	cr = az + 4
	cs = aA + 2
	if uint32(cs) < uint32(ac) {
		az = cr
		aA = cs
		goto ar
	}
	j = cr
	o = l
b:
	B = o + ae
	if B == i {
		ao = j
		goto t
	}
	al = B + 1
	g = Fn3365(m, l1, d+12, av, 16924332, l0, d+8, B, al, d+4)
	a = m.M
	if g == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(g+8)))
	cT = g + 4
	eM = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(eM+84)))
	if cU&134217728 == 0 {
		goto as
	}
	if C&3 == 0 {
		goto at
	}
	U = d + 8
	cV = 16924332
	eN = m.G0
	D = eN - 32
	m.G0 = D
	cW = *(*int32)(unsafe.Add(a, uint32(U)))
	if cW != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(D+16))) = cV
	*(*int32)(unsafe.Add(a, uint32(D))) = av
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = al
	eO = *(*int32)(unsafe.Add(a, _consts[54]))
	eP = Fn909(m, eO, 16811062, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U))) = eP
e:
	m.G0 = D + 32
av:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bN == 0 {
		goto j
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(dI+87))))
	if fG&64 == 0 {
		goto aw
	}
	Fn4462(m, dI, bN)
	a = m.M
j:
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dJ {
		goto i
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	if dK != 0 {
		goto i
	}
	Fn2323(m, g)
	a = m.M
i:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bb == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dL {
		goto k
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dM
	if dM != 0 {
		goto k
	}
	Fn2323(m, bb)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bc == 0 {
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dN {
		goto l
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dO
	if dO != 0 {
		goto l
	}
	Fn2323(m, bc)
	a = m.M
l:
	if b == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if bd == 0 {
		goto m
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dP {
		goto m
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dQ
	if dQ != 0 {
		goto m
	}
	Fn2323(m, bd)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	fI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[52])))
	if fI != 0 {
		goto ax
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fJ
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[52]))) = 1
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[53]))) = b
ay:
	f = 0
	goto a
d:
	bL = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if bL == 0 {
		bM = b
		goto v
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if fD == 0 {
		goto az
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bL+20)))
	bM = fE
v:
	fF = Fn776(m, b, ap-bM)
	a = m.M
	f = fF
	goto a
aj:
	cf = 16913599
	goto ak
al:
	av = 16905275
	goto am
aA:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a9 == 0 {
		goto n
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dE {
		goto n
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dF
	if dF != 0 {
		goto n
	}
	Fn2323(m, a9)
	a = m.M
n:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba == 0 {
		ap = ao
		goto d
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dG {
		ap = ao
		goto d
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dH
	if dH != 0 {
		ap = ao
		goto d
	}
	Fn2323(m, ba)
	a = m.M
	ap = ao
	goto d
ao:
	cz = 2
	x = c + ae<<(uint(cz)%32)
	aM = x + cg<<(uint(cz)%32)
	if 0 < l2 {
		goto aB
	}
	if uint32(x) < uint32(aM) {
		goto aC
	}
	aP = x
	aQ = k
w:
	if uint32(aP) < uint32(ad) {
		goto aD
	}
	j = aQ
	o = l
	goto b
s:
	j = cx
	o = l + ((ac-(cy+2))>>1 ^ -1)
	goto b
ap:
	if uint32(aw) <= uint32(I) {
		aH = k
		aI = I
		goto x
	}
	L = k
	N = I
aE:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(N+2))))
	aC = 55296
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(N+4))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(N+6))))
	if uint32((aB^aC)&(aD^aC)&(aE^aC)&(aF^aC)) < 2048 {
		aH = L
		aI = N
		goto x
	}
	af = 16
	aG = -16711936
	n = 8
	*(*int32)(unsafe.Add(a, uint32(L+12))) = int32(uint32((aF|base.I32_rotr(aF, af))&aG)>>(uint(n)%32)) ^ base.I32_rotr(aF, n)
	*(*int32)(unsafe.Add(a, uint32(L+n))) = int32(uint32((aE|base.I32_rotr(aE, af))&aG)>>(uint(n)%32)) ^ base.I32_rotr(aE, n)
	*(*int32)(unsafe.Add(a, uint32(L+4))) = int32(uint32((aB|base.I32_rotr(aB, af))&aG)>>(uint(n)%32)) ^ base.I32_rotr(aB, n)
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(uint32((aD|base.I32_rotr(aD, af))&aG)>>(uint(n)%32)) ^ base.I32_rotr(aD, n)
	ct = L + af
	bn = N + n
	if uint32(bn) < uint32(aw) {
		L = ct
		N = bn
		goto aE
	}
	aH = ct
	aI = bn
x:
	if uint32(ac) <= uint32(aI) {
		j = aH
		o = l
		goto b
	}
	aJ = aH
	aK = aI
aF:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if aL&63488 == 55296 {
		cx = aJ
		cy = aK
		goto s
	}
	cu = 8
	*(*int32)(unsafe.Add(a, uint32(aJ))) = int32(uint32((aL|base.I32_rotr(aL, int32(16)))&-16711936)>>(uint(cu)%32)) ^ base.I32_rotr(aL, cu)
	cv = aJ + 4
	cw = aK + 2
	if uint32(cw) < uint32(ac) {
		aJ = cv
		aK = cw
		goto aF
	}
	j = cv
	o = l
	goto b
y:
	j = cR
	o = l + ((ad-cS)>>2 ^ -1)
	goto b
aG:
	cR = aS
	cS = aR + 4
	goto y
aB:
	if uint32(x) < uint32(aM) {
		goto aH
	}
	aX = x
	aY = k
z:
	if uint32(aX) < uint32(ad) {
		goto aI
	}
	j = aY
	o = l
	goto b
aC:
	aN = 0
aJ:
	ag = k + aN
	ah = x + aN
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	aO = 55296
	cB = ah + 4
	eD = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = ah + 8
	eE = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = ah + 12
	eF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if (cA&63488^aO)&(eD^aO)&(eE^aO)&(eF^aO) == 0 {
		aP = ah
		aQ = ag
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cA
	eG = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(ag+4))) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = eI
	bo = aN + 16
	cE = x + bo
	if uint32(cE) < uint32(aM) {
		aN = bo
		goto aJ
	}
	aP = cE
	aQ = k + bo
	goto w
aD:
	aR = aP
	aS = aQ
aK:
	cF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cF&-2048 == 55296 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cF
	cG = 4
	cH = aS + cG
	cI = aR + cG
	if uint32(cI) < uint32(ad) {
		aR = cI
		aS = cH
		goto aK
	}
	j = cH
	o = l
	goto b
aH:
	aT = 0
aL:
	ai = k + aT
	aj = x + aT
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	aV = 55296
	cJ = aj + 4
	eJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = aj + 8
	eK = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = aj + 12
	eL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if (aU&63488^aV)&(eJ^aV)&(eK^aV)&(eL^aV) == 0 {
		aX = aj
		aY = ai
		goto z
	}
	ak = 16
	aW = -16711936
	y = 8
	*(*int32)(unsafe.Add(a, uint32(ai))) = int32(uint32((aU^base.I32_rotr(aU, ak))&aW)>>(uint(y)%32)) ^ base.I32_rotr(aU, y)
	bp = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ai+4))) = int32(uint32((bp^base.I32_rotr(bp, ak))&aW)>>(uint(y)%32)) ^ base.I32_rotr(bp, y)
	bq = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(ai+y))) = int32(uint32((bq^base.I32_rotr(bq, ak))&aW)>>(uint(y)%32)) ^ base.I32_rotr(bq, y)
	br = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = int32(uint32((br^base.I32_rotr(br, ak))&aW)>>(uint(y)%32)) ^ base.I32_rotr(br, y)
	bs = aT + ak
	cM = x + bs
	if uint32(cM) < uint32(aM) {
		aT = bs
		goto aL
	}
	aX = cM
	aY = k + bs
	goto z
aI:
	aZ = aX
	a0 = aY
aM:
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a1&-2048 == 55296 {
		goto aN
	}
	cN = 8
	*(*int32)(unsafe.Add(a, uint32(a0))) = int32(uint32((a1^base.I32_rotr(a1, int32(16)))&-16711936)>>(uint(cN)%32)) ^ base.I32_rotr(a1, cN)
	cO = 4
	cP = a0 + cO
	cQ = aZ + cO
	if uint32(cQ) < uint32(ad) {
		aZ = cQ
		a0 = cP
		goto aM
	}
	j = cP
	o = l
	goto b
aN:
	cR = a0
	cS = aZ + 4
	goto y
t:
	goto aA
A:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c4 = B - bt + c3
	if c4 < 1 {
		O = j
		c6 = cU
		goto aO
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if bu == 0 {
		bv = b
		goto B
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if e4 == 0 {
		goto aP
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bu+20)))
	bv = e5
B:
	c5 = 0
	e6 = Fn778(m, b, c4<<2)
	a = m.M
	if e6 < c5 {
		by = c5
		goto aQ
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if bw == 0 {
		bx = b
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if e7 == 0 {
		goto aR
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bw+20)))
	bx = e8
C:
	by = bx + (j - bv)
aQ:
	if by == 0 {
		goto j
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(cT)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+84)))
	O = by
	c6 = fa
aO:
	c7 = g + 16
	if c6&134217728 == 0 {
		goto aS
	}
	if C == 0 {
		goto aT
	}
	base.MemoryCopy(m, O, c7, C)
aT:
	fb = base.I32_div_s(C, int32(4))
	F = O + fb<<2
c:
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		goto D
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dD
	if dD != 0 {
		goto D
	}
	Fn2323(m, g)
	a = m.M
D:
	if bt < i {
		k = F
		ae = bt
		goto an
	}
	ao = F
	goto t
at:
	c3 = C >> 2
	goto A
as:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if eV&64 != 0 {
		c3 = C
		goto A
	}
	V = d + 8
	cZ = 16924332
	eW = m.G0
	E = eW - 32
	m.G0 = E
	c0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if c0 != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(E+16))) = cZ
	*(*int32)(unsafe.Add(a, uint32(E))) = av
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = al
	eX = *(*int32)(unsafe.Add(a, _consts[54]))
	eY = Fn909(m, eX, 16811062, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = eY
f:
	m.G0 = E + 32
	goto av
au:
	eQ = Fn1211(m, cW, B)
	a = m.M
	if eQ != 0 {
		goto E
	}
	eR = *(*int32)(unsafe.Add(a, uint32(U)))
	eS = Fn1217(m, eR, al)
	a = m.M
	if eS != 0 {
		goto E
	}
	eT = *(*int32)(unsafe.Add(a, uint32(U)))
	eU = Fn1223(m, eT, cV)
	a = m.M
	if eU == 0 {
		goto e
	}
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cX {
		goto e
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cY
	if cY != 0 {
		goto e
	}
	Fn2323(m, a2)
	a = m.M
	goto e
aU:
	eZ = Fn1211(m, c0, B)
	a = m.M
	if eZ != 0 {
		goto F
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(V)))
	e1 = Fn1217(m, e0, al)
	a = m.M
	if e1 != 0 {
		goto F
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(V)))
	e3 = Fn1223(m, e2, cZ)
	a = m.M
	if e3 == 0 {
		goto f
	}
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a3 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < c1 {
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = c2
	if c2 != 0 {
		goto f
	}
	Fn2323(m, a3)
	a = m.M
	goto f
aP:
	bv = bu + 16
	goto B
aR:
	bx = bw + 16
	goto C
aS:
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8&32 == 0 {
		goto aV
	}
	if c8&64 != 0 {
		goto aW
	}
	c9 = 28
aX:
	h = g + c9
aY:
	a4 = h + C
	a5 = h + C&-4
	if 0 < l2 {
		goto aZ
	}
	if uint32(h) < uint32(a5) {
		goto a0
	}
	a8 = O
	dr = h
	an = h
a1:
	if uint32(a4) <= uint32(an) {
		F = a8
		goto c
	}
	bH = a4 - dr
	ds = bH & 7
	if ds != 0 {
		goto a2
	}
	bK = a8
	dx = an
a3:
	if uint32(bH+-1) < 7 {
		F = bK
		goto c
	}
	r = bK
	s = dx
a4:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*int32)(unsafe.Add(a, uint32(r))) = fv
	dy = 4
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	*(*int32)(unsafe.Add(a, uint32(r+dy))) = fw
	dz = 8
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	*(*int32)(unsafe.Add(a, uint32(r+dz))) = fx
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = fy
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(s+dy))))
	*(*int32)(unsafe.Add(a, uint32(r+16))) = fz
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	*(*int32)(unsafe.Add(a, uint32(r+20))) = fA
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(s+6))))
	*(*int32)(unsafe.Add(a, uint32(r+24))) = fB
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	*(*int32)(unsafe.Add(a, uint32(r+28))) = fC
	dA = r + 32
	dB = s + dz
	if dB != an+bH {
		r = dA
		s = dB
		goto a4
	}
	F = dA
	goto c
aV:
	fc = *(*int32)(unsafe.Add(a, uint32(g+28)))
	h = fc
	goto aY
aW:
	c9 = 20
	goto aX
aZ:
	if uint32(h) < uint32(a5) {
		goto a5
	}
	a7 = O
	dg = h
	am = h
a6:
	if uint32(a4) <= uint32(am) {
		F = a7
		goto c
	}
	bD = a4 - dg
	dh = bD & 7
	if dh != 0 {
		goto a7
	}
	bG = a7
	dm = am
a8:
	if uint32(bD+-1) < 7 {
		F = bG
		goto c
	}
	p = bG
	q = dm
a9:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	z = 24
	*(*int32)(unsafe.Add(a, uint32(p))) = fm << (uint(z) % 32)
	dn = 4
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	*(*int32)(unsafe.Add(a, uint32(p+dn))) = fn << (uint(z) % 32)
	do = 8
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	*(*int32)(unsafe.Add(a, uint32(p+do))) = fo << (uint(z) % 32)
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = fp << (uint(z) % 32)
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(q+dn))))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = fq << (uint(z) % 32)
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	*(*int32)(unsafe.Add(a, uint32(p+20))) = fr << (uint(z) % 32)
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(q+6))))
	*(*int32)(unsafe.Add(a, uint32(p+z))) = fs << (uint(z) % 32)
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	*(*int32)(unsafe.Add(a, uint32(p+28))) = ft << (uint(z) % 32)
	dp = p + 32
	dq = q + do
	if dq != am+bD {
		p = dp
		q = dq
		goto a9
	}
	F = dp
	goto c
a0:
	W = O
	da = h
	X = h
ba:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*int32)(unsafe.Add(a, uint32(W))) = fd
	bz = 4
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	*(*int32)(unsafe.Add(a, uint32(W+bz))) = fe
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(X+2))))
	*(*int32)(unsafe.Add(a, uint32(W+8))) = ff
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(X+3))))
	*(*int32)(unsafe.Add(a, uint32(W+12))) = fg
	db = da + bz
	dc = W + 16
	bA = X + bz
	if uint32(bA) < uint32(a5) {
		W = dc
		da = db
		X = bA
		goto ba
	}
	a8 = dc
	dr = db
	an = bA
	goto a1
a5:
	Y = O
	dd = h
	Z = h
bb:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	a6 = 24
	*(*int32)(unsafe.Add(a, uint32(Y))) = fh << (uint(a6) % 32)
	bB = 4
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
	*(*int32)(unsafe.Add(a, uint32(Y+bB))) = fi << (uint(a6) % 32)
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(Z+2))))
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = fj << (uint(a6) % 32)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(Z+3))))
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = fk << (uint(a6) % 32)
	de = dd + bB
	df = Y + 16
	bC = Z + bB
	if uint32(bC) < uint32(a5) {
		Y = df
		dd = de
		Z = bC
		goto bb
	}
	a7 = df
	dg = de
	am = bC
	goto a6
a7:
	bE = a7
	bF = am
	di = dh
bc:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*int32)(unsafe.Add(a, uint32(bE))) = fl << 24
	dj = bE + 4
	dk = bF + 1
	dl = di + -1
	if dl != 0 {
		bE = dj
		bF = dk
		di = dl
		goto bc
	}
	bG = dj
	dm = dk
	goto a8
a2:
	bI = a8
	bJ = an
	dt = ds
bd:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	*(*int32)(unsafe.Add(a, uint32(bI))) = fu
	du = bI + 4
	dv = bJ + 1
	dw = dt + -1
	if dw != 0 {
		bI = du
		bJ = dv
		dt = dw
		goto bd
	}
	bK = du
	dx = dv
	goto a3
az:
	bM = bL + 16
	goto v
aw:
	fH = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, fH, 16912834)
	a = m.M
	goto j
u:
	goto ay
ax:
	Fn2582(m, b)
	a = m.M
	goto u
U:
	dR = P - bP
	dS = dR & 7
	if dS != 0 {
		goto be
	}
	dX = bO
	dY = aq
bf:
	if uint32(bP-P) <= 4294967288 {
		goto bg
	}
	f = e
	goto a
be:
	dT = dS
	bQ = bO
	bR = aq
bh:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fK << 24
	dU = bQ + 4
	dV = bR + 1
	dW = dT + -1
	if dW != 0 {
		dT = dW
		bQ = dU
		bR = dV
		goto bh
	}
	dX = dU
	dY = dV
	goto bf
bg:
	t = dX
	u = dY
bi:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	A = 24
	*(*int32)(unsafe.Add(a, uint32(t))) = fL << (uint(A) % 32)
	dZ = 4
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	*(*int32)(unsafe.Add(a, uint32(t+dZ))) = fM << (uint(A) % 32)
	d0 = 8
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	*(*int32)(unsafe.Add(a, uint32(t+d0))) = fN << (uint(A) % 32)
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = fO << (uint(A) % 32)
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(u+dZ))))
	*(*int32)(unsafe.Add(a, uint32(t+16))) = fP << (uint(A) % 32)
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(u+5))))
	*(*int32)(unsafe.Add(a, uint32(t+20))) = fQ << (uint(A) % 32)
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(u+6))))
	*(*int32)(unsafe.Add(a, uint32(t+A))) = fR << (uint(A) % 32)
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(u+7))))
	*(*int32)(unsafe.Add(a, uint32(t+28))) = fS << (uint(A) % 32)
	d1 = u + d0
	if d1 != aq+dR {
		t = t + 32
		u = d1
		goto bi
	}
	f = e
	goto a
T:
	d2 = P - bT
	d3 = d2 & 7
	if d3 != 0 {
		goto bj
	}
	d8 = bS
	d9 = ar
bk:
	if uint32(bT-P) <= 4294967288 {
		goto bl
	}
	f = e
	goto a
bj:
	d4 = d3
	bU = bS
	bV = ar
bm:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	*(*int32)(unsafe.Add(a, uint32(bU))) = fT
	d5 = bU + 4
	d6 = bV + 1
	d7 = d4 + -1
	if d7 != 0 {
		d4 = d7
		bU = d5
		bV = d6
		goto bm
	}
	d8 = d5
	d9 = d6
	goto bk
bl:
	v = d8
	w = d9
bn:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*int32)(unsafe.Add(a, uint32(v))) = fU
	ea = 4
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	*(*int32)(unsafe.Add(a, uint32(v+ea))) = fV
	eb = 8
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	*(*int32)(unsafe.Add(a, uint32(v+eb))) = fW
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(w+3))))
	*(*int32)(unsafe.Add(a, uint32(v+12))) = fX
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(w+ea))))
	*(*int32)(unsafe.Add(a, uint32(v+16))) = fY
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	*(*int32)(unsafe.Add(a, uint32(v+20))) = fZ
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(w+6))))
	*(*int32)(unsafe.Add(a, uint32(v+24))) = f0
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(w+7))))
	*(*int32)(unsafe.Add(a, uint32(v+28))) = f1
	ec = w + eb
	if ec != ar+d2 {
		v = v + 32
		w = ec
		goto bn
	}
	f = e
	goto a
}
func Fn3375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bL, dy, b, y, ae, X, aS, aT, aw, g, ax, dz, aU, dA, bM, dB int32
	var dC, af, F, aV, ay, aW, aX, bN, bO, aY, bP, ag, O, aZ, a0, bQ int32
	var bR, bS, bT, a1, ah, G, a2, az, ai, bU, bV, bW, bX, aj, P, a3 int32
	var a4, bY, bZ, j, e, B, a5, b0, b1, b2, b3, b4, a6, b5, a7, aA int32
	var b6, a8, a9, b7, dD, ba, aB, b8, b9, ca, aC, cb, k, l, n, cc int32
	var cd, dE, ce, bb, ak, H, cf, cg, Q, al, am, bc, bd, ch, ci, cj int32
	var ck, an, R, cl, cm, be, cn, co, h, c, z, cp, cq, aD, cr, bf int32
	var aE, cs, bg, ct, cu, dF, cv, bh, aF, cw, cx, cy, ao, Y, r, s int32
	var t, cz, dG, ap, I, cA, cB, S, aq, ar, dH, cC, dI, cD, dJ, bi int32
	var dK, cE, cF, as, T, cG, cH, bj, cI, cJ, i, d, A, cK, dL, cL int32
	var cM, bk, cN, bl, aG, cO, dM, bm, cP, cQ, dN, cR, bn, aH, cS, cT int32
	var aI, at, u, v, w, x, C, f, bo, cU, cV, bp, cW, bq, aJ, cX int32
	var br, bs, cY, dO, bt, aK, cZ, c0, o, p, q, D, au, c1, bu, c2 int32
	var aL, dP, dQ, dR, c3, c4, bv, dS, dT, c5, dU, dV, Z, bw, dW, dX int32
	var bx, dY, c6, c7, by, bz, av, J, bA, K, c8, dZ, d0, d1, d2, d3 int32
	var d4, d5, c9, bB, aa, ab, da, d6, d7, db, d8, d9, ac, bC, ea, eb int32
	var ec, ed, bD, dc, ee, ef, eg, eh, ad, dd, bE, de, df, bF, ei, ej int32
	var bG, dg, dh, di, dj, ek, L, aM, el, em, en, eo, E, N, dk, aN int32
	var dl, bH, ep, U, aO, dm, dn, bI, aP, do, dp, bJ, aQ, dq, dr, ds int32
	var aR, dt, bK, du, dv, dw, dx, V, W int32
	bL = 0
	dy = m.G0
	b = dy - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	if uint32(l3) <= uint32(l2) {
		aN = l2
		goto k
	}
	y = l0 + 20
	ae = l0 + 8
	X = l0 + 4
	aS = l0 + 12
	aT = l0 + 16
	aw = l2
	g = l3
	ax = l4
Q:
	dz = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch dz + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	cc = b + 24
	cd = *(*int32)(unsafe.Add(a, uint32(X)))
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	ce = cd + dE<<2
	bb = *(*int32)(unsafe.Add(a, uint32(cc)))
	if uint32(bb) < uint32(g) {
		goto T
	}
	r = ce
	s = bb
	t = 0
c:
	*(*int32)(unsafe.Add(a, uint32(cc))) = s
	*(*int32)(unsafe.Add(a, uint32(y))) = (r - cd) >> 2
	D = t
l:
	switch D {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3, 4:
		goto g
	default:
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(dS) < uint32(D) {
		goto X
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aT)))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 < dT-c5 {
		Z = c5
		goto Y
	}
X:
	dU = Fn3247(m, l0, 1, D)
	a = m.M
	if dU < 0 {
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = dV
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(X)))
	dW = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch dW + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bw+Z<<2))) = D
	bx = Z
G:
	*(*int32)(unsafe.Add(a, uint32(y))) = bx + 1
	dY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = dY
	N = ax
e:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(E) < uint32(dk) {
		aw = E
		g = dk
		ax = N
		goto Q
	}
	aN = E
k:
	if l6 == 0 {
		U = b
		goto ab
	}
	dl = aN
	bH = b
ac:
	ep = *(*int32)(unsafe.Add(a, uint32(bH)+28))
	*(*int32)(unsafe.Add(a, uint32(l6))) = dl - ep
	U = bH
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aO == 0 {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dm {
		goto m
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dn
	if dn != 0 {
		goto m
	}
	Fn2323(m, aO)
	a = m.M
m:
	bI = 0
	aP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aP == bI {
		V = bI
		W = U
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < do {
		V = bI
		W = U
		goto f
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dp
	bJ = 0
	if dp == bJ {
		dv = aP
		dw = bJ
		dx = U
		goto H
	}
	V = bJ
	W = U
f:
	m.G0 = W + 32
	return V
H:
	Fn2323(m, dv)
	a = m.M
	V = dw
	W = dx
	goto f
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aQ == 0 {
		goto n
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dq {
		goto n
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dr
	if dr != 0 {
		goto n
	}
	Fn2323(m, aQ)
	a = m.M
n:
	ds = -1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aR == 0 {
		V = ds
		W = b
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dt {
		V = ds
		W = b
		goto f
	}
	bK = -1
	du = dt + bK
	*(*int32)(unsafe.Add(a, uint32(aR))) = du
	if du != 0 {
		V = bK
		W = b
		goto f
	}
	dv = aR
	dw = bK
	dx = b
	goto H
a:
	*(*int32)(unsafe.Add(a, uint32(y))) = o - aU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	D = q
	goto l
I:
	bo = C & 255
	if 4294967263 < uint32(C) {
		goto ad
	}
	if 4294967234 <= uint32(C) {
		goto ae
	}
	o = x
	p = f
	q = 1
	goto a
S:
	cz = *(*int32)(unsafe.Add(a, uint32(X)))
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	ap = cz + dG<<1
	I = aw
af:
	cA = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	cB = cA & 255
	if 0 <= cA {
		goto ag
	}
	i = ap
	d = I
	A = cB
ah:
	if 223 < uint32(A) {
		goto ai
	}
	if 194 <= uint32(A) {
		goto aj
	}
	u = i
	v = d
	w = 1
d:
	*(*int32)(unsafe.Add(a, uint32(y))) = (u - cz) >> 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	D = w
	goto l
R:
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	dA = *(*int32)(unsafe.Add(a, uint32(y)))
	bM = aU + dA
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+16))))
	if dC&64 == 0 {
		goto ak
	}
	af = bM
	F = aw
al:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if 0 <= aV {
		goto am
	}
	x = af
	C = aV
	f = F
	goto I
ak:
	ah = bM
	G = aw
an:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if 0 <= a2 {
		goto ao
	}
	j = ah
	e = G
	B = a2
ap:
	a5 = B & 255
	if 4294967263 < uint32(B) {
		goto aq
	}
	if 4294967234 <= uint32(B) {
		goto ar
	}
	k = j
	l = e
	n = 1
b:
	*(*int32)(unsafe.Add(a, uint32(y))) = k - aU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	D = n
	goto l
as:
	o = bT
	p = a1
	q = 0
	goto a
am:
	if F&3 == 0 {
		goto at
	}
	a0 = af
	bQ = aV
	bR = F
au:
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(bQ)
	bS = 1
	bT = a0 + bS
	a1 = bR + bS
	if uint32(a1) < uint32(g) {
		af = bT
		F = a1
		goto al
	}
	goto as
at:
	if uint32(F+4) <= uint32(g) {
		goto av
	}
	ag = af
	O = F
J:
	if O != g {
		goto aw
	}
	o = ag
	p = O
	q = 0
	goto a
av:
	ay = af
	aW = F
	aX = F
ax:
	bN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bN&-2139062144 == 0 {
		goto ay
	}
	ag = ay
	O = aX
	goto J
az:
	ag = bP
	O = aY
	goto J
ay:
	bO = 4
	aY = aW + bO
	*(*int32)(unsafe.Add(a, uint32(ay))) = bN
	bP = ay + bO
	if uint32(aW+8) <= uint32(g) {
		ay = bP
		aW = aY
		aX = aY
		goto ax
	}
	goto az
aw:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if aZ < 0 {
		x = ag
		C = aZ
		f = O
		goto I
	}
	a0 = ag
	bQ = aZ
	bR = O
	goto au
aA:
	k = cb
	l = aC
	n = 0
	goto b
K:
	cb = ca + 1
	if uint32(aC) < uint32(g) {
		ah = cb
		G = aC
		goto an
	}
	goto aA
ao:
	if G&3 == 0 {
		goto aB
	}
	a4 = ah
	bY = G
	bZ = a2
aC:
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(bZ)
	ca = a4
	aC = bY + 1
	goto K
aB:
	if uint32(G+4) <= uint32(g) {
		goto aD
	}
	aj = ah
	P = G
L:
	if P != g {
		goto aE
	}
	k = aj
	l = P
	n = 0
	goto b
aD:
	az = ah
	ai = G
aF:
	bU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bU&-2139062144 == 0 {
		goto aG
	}
	aj = az
	P = ai
	goto L
aH:
	aj = bW
	P = bX
	goto L
aG:
	*(*int32)(unsafe.Add(a, uint32(az))) = bU
	bV = 4
	bW = az + bV
	bX = ai + bV
	if uint32(ai+8) <= uint32(g) {
		az = bW
		ai = bX
		goto aF
	}
	goto aH
aE:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if a3 < 0 {
		j = aj
		e = P
		B = a3
		goto ap
	}
	a4 = aj
	bY = P
	bZ = a3
	goto aC
aq:
	if 4294967279 < uint32(B) {
		goto aI
	}
	b4 = g - e
	if 2 < b4 {
		goto aJ
	}
	if b4 != 2 {
		goto o
	}
	a6 = 2
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	if -65 < b5 {
		k = j
		l = e
		n = a6
		goto b
	}
	if 4294967199 < uint32(b5) {
		goto aK
	}
	if B != -32 {
		goto o
	}
	k = j
	l = e
	n = a6
	goto b
ar:
	if !(2 <= g-e) {
		k = j
		l = e
		n = 0
		goto b
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	if !(b0 <= -65) {
		k = j
		l = e
		n = 2
		goto b
	}
	b1 = e + 2
	b2 = a5<<6 + b0&255
	b3 = b2 + -12416
	if !(uint32(b2) <= 12671) {
		k = j
		l = b1
		n = b3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(b3)
	ca = j
	aC = b1
	goto K
p:
	k = j
	l = e
	n = 3
	goto b
aI:
	if uint32(B) <= 4294967284 {
		goto aL
	}
	k = j
	l = e
	n = 1
	goto b
aJ:
	a7 = 2
	aA = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	if -65 < aA {
		k = j
		l = e
		n = a7
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if B != -32 {
		goto aM
	}
	if 4294967200 <= uint32(aA) {
		goto q
	}
	k = j
	l = e
	n = a7
	goto b
o:
	k = j
	l = e
	n = 0
	goto b
aK:
	if B == -19 {
		k = j
		l = e
		n = a6
		goto b
	}
	goto o
q:
	if -65 < base.I32_extend8_s(b6) {
		goto p
	}
	k = j
	l = e + 3
	n = a5<<12 + aA&255<<6 + b6 + -925824
	goto b
aM:
	if B != -19 {
		goto q
	}
	if 4294967199 < uint32(aA) {
		k = j
		l = e
		n = a7
		goto b
	}
	goto q
aL:
	a8 = g - e
	if 3 < a8 {
		goto aN
	}
	a9 = 0
	if a8 < 2 {
		k = j
		l = e
		n = a9
		goto b
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	if b7 <= -65 {
		goto aO
	}
	k = j
	l = e
	n = 2
	goto b
aN:
	ba = 2
	aB = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	if -65 < aB {
		k = j
		l = e
		n = ba
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if B != -16 {
		goto aP
	}
	if 4294967184 <= uint32(aB) {
		goto r
	}
	k = j
	l = e
	n = ba
	goto b
aO:
	if 4294967183 < uint32(b7) {
		goto aQ
	}
	if B == -16 {
		k = j
		l = e
		n = 2
		goto b
	}
aR:
	if a8 != 3 {
		k = j
		l = e
		n = a9
		goto b
	}
	dD = int32(*(*int8)(unsafe.Add(a, uint32(e+2))))
	if dD < -64 {
		k = j
		l = e
		n = a9
		goto b
	}
	goto p
aQ:
	if B != -12 {
		goto aR
	}
	k = j
	l = e
	n = 2
	goto b
r:
	if -65 < base.I32_extend8_s(b9) {
		goto p
	}
	if base.I32_extend8_s(b8) <= -65 {
		goto aS
	}
	k = j
	l = e
	n = 4
	goto b
aP:
	if B != -12 {
		goto r
	}
	if 4294967183 < uint32(aB) {
		k = j
		l = e
		n = ba
		goto b
	}
	goto r
aS:
	k = j
	l = e + 4
	n = a5<<18 + aB&255<<12 + b9<<6 + b8 + -63447168
	goto b
T:
	ak = ce
	H = bb
aT:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	cg = cf & 255
	if 0 <= cf {
		goto aU
	}
	h = ak
	c = H
	z = cg
aV:
	if 223 < uint32(z) {
		goto aW
	}
	if 194 <= uint32(z) {
		goto aX
	}
	r = h
	s = c
	t = 1
	goto c
aY:
	r = ao
	s = Y
	t = 0
	goto c
j:
	if uint32(Y) < uint32(g) {
		ak = ao
		H = Y
		goto aT
	}
	goto aY
aU:
	if H&3 == 0 {
		goto aZ
	}
	be = ak
	cn = H
	co = cg
a0:
	*(*int32)(unsafe.Add(a, uint32(be))) = co
	ao = be + 4
	Y = cn + 1
	goto j
aZ:
	if uint32(H+4) <= uint32(g) {
		goto a1
	}
	an = ak
	R = H
M:
	if R != g {
		goto a2
	}
	r = an
	s = R
	t = 0
	goto c
a1:
	Q = ak
	al = H
a3:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am&-2139062144 == 0 {
		goto a4
	}
	an = Q
	R = al
	goto M
a5:
	an = cj
	R = ck
	goto M
a4:
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = int32(uint32(am) >> 24)
	bc = 127
	*(*int32)(unsafe.Add(a, uint32(Q))) = am & bc
	bd = 8
	ch = 16
	*(*int32)(unsafe.Add(a, uint32(Q+bd))) = int32(uint32(am)>>(uint(ch)%32)) & bc
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(Q+ci))) = int32(uint32(am)>>(uint(bd)%32)) & bc
	cj = Q + ch
	ck = al + ci
	if uint32(al+bd) <= uint32(g) {
		Q = cj
		al = ck
		goto a3
	}
	goto a5
a2:
	cl = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	cm = cl & 255
	if cl < 0 {
		h = an
		c = R
		z = cm
		goto aV
	}
	be = an
	cn = R
	co = cm
	goto a0
aW:
	if 239 < uint32(z) {
		goto a6
	}
	cq = g - c
	if 2 < cq {
		goto a7
	}
	aD = 2
	if cq != aD {
		goto s
	}
	cr = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if -65 < cr {
		r = h
		s = c
		t = aD
		goto c
	}
	if 4294967199 < uint32(cr) {
		goto a8
	}
	if z != 224 {
		goto s
	}
	r = h
	s = c
	t = aD
	goto c
aX:
	if !(2 <= g-c) {
		r = h
		s = c
		t = 0
		goto c
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if !(cp <= -65) {
		r = h
		s = c
		t = 2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z<<6 + cp&255 + -12416
	ao = h + 4
	Y = c + 2
	goto j
a6:
	if uint32(z) <= 244 {
		goto a9
	}
	r = h
	s = c
	t = 1
	goto c
a7:
	bf = 2
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if -65 < aE {
		r = h
		s = c
		t = bf
		goto c
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if z != 224 {
		goto ba
	}
	if 4294967200 <= uint32(aE) {
		goto t
	}
	r = h
	s = c
	t = bf
	goto c
s:
	r = h
	s = c
	t = 0
	goto c
a8:
	if z == 237 {
		r = h
		s = c
		t = aD
		goto c
	}
	goto s
t:
	if base.I32_extend8_s(cs) < -64 {
		goto bb
	}
	r = h
	s = c
	t = 3
	goto c
ba:
	if z != 237 {
		goto t
	}
	if 4294967199 < uint32(aE) {
		r = h
		s = c
		t = bf
		goto c
	}
	goto t
bb:
	*(*int32)(unsafe.Add(a, uint32(h))) = z<<12 + aE&255<<6 + cs + -925824
	ao = h + 4
	Y = c + 3
	goto j
a9:
	bg = g - c
	if 3 < bg {
		goto bc
	}
	ct = 0
	if bg < 2 {
		r = h
		s = c
		t = ct
		goto c
	}
	cu = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if cu <= -65 {
		goto bd
	}
	r = h
	s = c
	t = 2
	goto c
bc:
	bh = 2
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if -65 < aF {
		r = h
		s = c
		t = bh
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if z != 240 {
		goto be
	}
	if 4294967184 <= uint32(aF) {
		goto u
	}
	r = h
	s = c
	t = bh
	goto c
bd:
	if 4294967183 < uint32(cu) {
		goto bf
	}
	if z == 240 {
		r = h
		s = c
		t = 2
		goto c
	}
bg:
	if bg != 3 {
		r = h
		s = c
		t = ct
		goto c
	}
	dF = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	if dF < -64 {
		goto bh
	}
	cv = 3
bi:
	r = h
	s = c
	t = cv
	goto c
bf:
	if z != 244 {
		goto bg
	}
	r = h
	s = c
	t = 2
	goto c
bh:
	cv = 0
	goto bi
u:
	if base.I32_extend8_s(cx) <= -65 {
		goto bj
	}
	r = h
	s = c
	t = 3
	goto c
be:
	if z != 244 {
		goto u
	}
	if 4294967183 < uint32(aF) {
		r = h
		s = c
		t = bh
		goto c
	}
	goto u
bj:
	if !(base.I32_extend8_s(cw) <= -65) {
		r = h
		s = c
		t = 4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z<<18 + aF&255<<12 + cx<<6 + cw + -63447168
	cy = 4
	ao = h + cy
	Y = c + cy
	goto j
bk:
	u = aI
	v = at
	w = 0
	goto d
v:
	if uint32(at) < uint32(g) {
		ap = aI
		I = at
		goto af
	}
	goto bk
ag:
	if I&3 == 0 {
		goto bl
	}
	bj = ap
	cI = I
	cJ = cB
bm:
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(cJ)
	aI = bj + 2
	at = cI + 1
	goto v
bl:
	if uint32(I+4) <= uint32(g) {
		goto bn
	}
	as = ap
	T = I
N:
	if T != g {
		goto bo
	}
	u = as
	v = T
	w = 0
	goto d
bn:
	S = ap
	aq = I
bp:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar&-2139062144 == 0 {
		goto bq
	}
	as = S
	T = aq
	goto N
br:
	as = cE
	T = cF
	goto N
bq:
	dH = int32(uint32(ar) >> 24)
	*(*uint16)(unsafe.Add(a, uint32(S+6))) = uint16(dH)
	cC = 127
	dI = ar & cC
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(dI)
	cD = 4
	dJ = int32(uint32(ar)>>16) & cC
	*(*uint16)(unsafe.Add(a, uint32(S+cD))) = uint16(dJ)
	bi = 8
	dK = int32(uint32(ar&65280) >> (uint(bi) % 32))
	*(*uint16)(unsafe.Add(a, uint32(S+2))) = uint16(dK)
	cE = S + bi
	cF = aq + cD
	if uint32(aq+bi) <= uint32(g) {
		S = cE
		aq = cF
		goto bp
	}
	goto br
bo:
	cG = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	cH = cG & 255
	if cG < 0 {
		i = as
		d = T
		A = cH
		goto ah
	}
	bj = as
	cI = T
	cJ = cH
	goto bm
ai:
	if 239 < uint32(A) {
		goto bs
	}
	cM = g - d
	if 2 < cM {
		goto bt
	}
	if cM != 2 {
		goto w
	}
	bk = 2
	cN = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -65 < cN {
		u = i
		v = d
		w = bk
		goto d
	}
	if 4294967199 < uint32(cN) {
		goto bu
	}
	if A != 224 {
		goto w
	}
	u = i
	v = d
	w = bk
	goto d
aj:
	if !(2 <= g-d) {
		u = i
		v = d
		w = 0
		goto d
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if !(cK <= -65) {
		u = i
		v = d
		w = 2
		goto d
	}
	dL = A<<6 + cK&255 + -12416
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(dL)
	cL = 2
	aI = i + cL
	at = d + cL
	goto v
bs:
	if uint32(A) <= 244 {
		goto bv
	}
	u = i
	v = d
	w = 1
	goto d
bt:
	bl = 2
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -65 < aG {
		u = i
		v = d
		w = bl
		goto d
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if A != 224 {
		goto bw
	}
	if 4294967200 <= uint32(aG) {
		goto x
	}
	u = i
	v = d
	w = bl
	goto d
w:
	u = i
	v = d
	w = 0
	goto d
bu:
	if A == 237 {
		u = i
		v = d
		w = bk
		goto d
	}
	goto w
x:
	if base.I32_extend8_s(cO) < -64 {
		goto bx
	}
	u = i
	v = d
	w = 3
	goto d
bw:
	if A != 237 {
		goto x
	}
	if 4294967199 < uint32(aG) {
		u = i
		v = d
		w = bl
		goto d
	}
	goto x
bx:
	dM = aG&255<<6 + A<<12 + cO + -8320
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(dM)
	aI = i + 2
	at = d + 3
	goto v
bv:
	bm = g - d
	if 3 < bm {
		goto by
	}
	cP = 0
	if bm < 2 {
		u = i
		v = d
		w = cP
		goto d
	}
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if cQ <= -65 {
		goto bz
	}
	u = i
	v = d
	w = 2
	goto d
by:
	bn = 2
	aH = int32(*(*int8)(unsafe.Add(a, uint32(d+1))))
	if -65 < aH {
		u = i
		v = d
		w = bn
		goto d
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if A != 240 {
		goto bA
	}
	if 4294967184 <= uint32(aH) {
		goto y
	}
	u = i
	v = d
	w = bn
	goto d
bz:
	if 4294967183 < uint32(cQ) {
		goto bB
	}
	if A == 240 {
		u = i
		v = d
		w = 2
		goto d
	}
bC:
	if bm != 3 {
		u = i
		v = d
		w = cP
		goto d
	}
	dN = int32(*(*int8)(unsafe.Add(a, uint32(d+2))))
	if dN < -64 {
		goto bD
	}
	cR = 3
bE:
	u = i
	v = d
	w = cR
	goto d
bB:
	if A != 244 {
		goto bC
	}
	u = i
	v = d
	w = 2
	goto d
bD:
	cR = 0
	goto bE
y:
	if base.I32_extend8_s(cT) <= -65 {
		goto bF
	}
	u = i
	v = d
	w = 3
	goto d
bA:
	if A != 244 {
		goto y
	}
	if 4294967183 < uint32(aH) {
		u = i
		v = d
		w = bn
		goto d
	}
	goto y
bF:
	if !(base.I32_extend8_s(cS) <= -65) {
		u = i
		v = d
		w = 4
		goto d
	}
	u = i
	v = d + 4
	w = A<<18 + aH&255<<12 + cT<<6 + cS + -63447168
	goto d
ad:
	if 4294967279 < uint32(C) {
		goto bG
	}
	cV = g - f
	if 2 < cV {
		goto bH
	}
	if cV != 2 {
		goto z
	}
	bp = 2
	cW = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < cW {
		o = x
		p = f
		q = bp
		goto a
	}
	if 4294967199 < uint32(cW) {
		goto bI
	}
	if C != -32 {
		goto z
	}
	o = x
	p = f
	q = bp
	goto a
ae:
	if !(2 <= g-f) {
		o = x
		p = f
		q = 0
		goto a
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if !(cU <= -65) {
		o = x
		p = f
		q = 2
		goto a
	}
	o = x
	p = f + 2
	q = bo<<6 + cU&255 + -12416
	goto a
A:
	o = x
	p = f
	q = 3
	goto a
bG:
	if uint32(C) <= 4294967284 {
		goto bJ
	}
	o = x
	p = f
	q = 1
	goto a
bH:
	bq = 2
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < aJ {
		o = x
		p = f
		q = bq
		goto a
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if C != -32 {
		goto bK
	}
	if 4294967200 <= uint32(aJ) {
		goto B
	}
	o = x
	p = f
	q = bq
	goto a
z:
	o = x
	p = f
	q = 0
	goto a
bI:
	if C == -19 {
		o = x
		p = f
		q = bp
		goto a
	}
	goto z
B:
	if -65 < base.I32_extend8_s(cX) {
		goto A
	}
	o = x
	p = f + 3
	q = bo<<12 + aJ&255<<6 + cX + -925824
	goto a
bK:
	if C != -19 {
		goto B
	}
	if 4294967199 < uint32(aJ) {
		o = x
		p = f
		q = bq
		goto a
	}
	goto B
bJ:
	br = g - f
	if 3 < br {
		goto bL
	}
	bs = 0
	if br < 2 {
		o = x
		p = f
		q = bs
		goto a
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if cY <= -65 {
		goto bM
	}
	o = x
	p = f
	q = 2
	goto a
bL:
	bt = 2
	aK = int32(*(*int8)(unsafe.Add(a, uint32(f+1))))
	if -65 < aK {
		o = x
		p = f
		q = bt
		goto a
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if C != -16 {
		goto bN
	}
	if 4294967184 <= uint32(aK) {
		goto C
	}
	o = x
	p = f
	q = bt
	goto a
bM:
	if 4294967183 < uint32(cY) {
		goto bO
	}
	if C == -16 {
		o = x
		p = f
		q = 2
		goto a
	}
bP:
	if br != 3 {
		o = x
		p = f
		q = bs
		goto a
	}
	dO = int32(*(*int8)(unsafe.Add(a, uint32(f+2))))
	if dO < -64 {
		o = x
		p = f
		q = bs
		goto a
	}
	goto A
bO:
	if C != -12 {
		goto bP
	}
	o = x
	p = f
	q = 2
	goto a
C:
	if -65 < base.I32_extend8_s(c0) {
		goto A
	}
	if base.I32_extend8_s(cZ) <= -65 {
		goto bQ
	}
	o = x
	p = f
	q = 4
	goto a
bN:
	if C != -12 {
		goto C
	}
	if 4294967183 < uint32(aK) {
		o = x
		p = f
		q = bt
		goto a
	}
	goto C
bQ:
	o = x
	p = f + 4
	q = bo<<18 + aK&255<<12 + c0<<6 + cZ + -63447168
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	if ax != 0 {
		ab = ax
		goto bR
	}
	c8 = 1
	if l5 == 0 {
		bB = c8
		goto E
	}
	dZ = Fn9534(m, l5, 16795051)
	a = m.M
	if dZ == 0 {
		bB = c8
		goto E
	}
	d0 = Fn9534(m, l5, 16895008)
	a = m.M
	if d0 != 0 {
		goto bS
	}
	aa = 2
i:
	ab = aa
bR:
	switch ab + -2 {
	case 0:
		goto bT
	case 1:
		goto bU
	case 2:
		goto bV
	default:
	}
	ek = Fn3347(m, l5, b+8, 16980459, bA, b+28, b+20, b+16, b+12, b+4, b+24, l0)
	a = m.M
	if ek != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	el = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(el) < 127 {
		goto bW
	}
	em = *(*int32)(unsafe.Add(a, uint32(aT)))
	en = *(*int32)(unsafe.Add(a, uint32(y)))
	if aM-L <= em-en {
		E = L
		N = ab
		goto e
	}
	if aM != L {
		goto F
	}
	E = L
	N = ab
	goto e
V:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	by = c6 - c7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	bz = c7
	av = c6
	J = by + 1
	bA = 16888734
	K = by
	goto D
g:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bv = c3 - c4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv
	bz = c4
	av = c3
	J = D + bv + -1
	bA = 16888753
	K = bv
	goto D
W:
	if l6 == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if dP != 237 {
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dQ-aL != 2 {
		goto g
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aL+1))))
	if dR&224 == 160 {
		dl = aL
		bH = b
		goto ac
	}
	goto g
U:
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l6 != 0 {
		aN = au
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if au == c1 {
		aN = au
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c2 = au - bu
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c2
	bz = bu
	av = au
	J = c1 - bu
	bA = 16939387
	K = c2
	goto D
aa:
	*(*uint16)(unsafe.Add(a, uint32(bw+Z<<1))) = uint16(D)
	bx = Z
	goto G
Z:
	*(*uint8)(unsafe.Add(a, uint32(bw+Z))) = uint8(D)
	dX = *(*int32)(unsafe.Add(a, uint32(y)))
	bx = dX
	goto G
E:
	aa = bB
	goto i
bS:
	d1 = Fn9534(m, l5, 16913575)
	a = m.M
	if d1 == 0 {
		aa = 3
		goto i
	}
	d2 = Fn9534(m, l5, 16892375)
	a = m.M
	if d2 == 0 {
		aa = 4
		goto i
	}
	d3 = Fn9534(m, l5, 16913536)
	a = m.M
	if d3 == 0 {
		aa = 5
		goto i
	}
	d4 = Fn9534(m, l5, 16806747)
	a = m.M
	if d4 == 0 {
		aa = 6
		goto i
	}
	d5 = Fn9534(m, l5, 16913553)
	a = m.M
	if d5 != 0 {
		goto bX
	}
	c9 = 7
bY:
	bB = c9
	goto E
bX:
	c9 = 8
	goto bY
bT:
	ee = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1 < ee {
		goto bZ
	}
	ef = *(*int32)(unsafe.Add(a, _consts[55]))
	eg = Fn3247(m, l0, 0, ef)
	a = m.M
	if eg < 0 {
		goto h
	}
bZ:
	if J <= K {
		goto b0
	}
	eh = *(*int32)(unsafe.Add(a, uint32(y)))
	ad = eh
	dd = J - K
	bE = bz + K
b1:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	df = de | 56320
	bF = *(*int32)(unsafe.Add(a, uint32(X)))
	ei = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch ei + -1 {
	case 0:
		goto b2
	case 1:
		goto b3
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bF+ad<<2))) = df
	bG = ad
O:
	dg = 1
	dh = bG + dg
	*(*int32)(unsafe.Add(a, uint32(y))) = dh
	di = dd + -1
	if di != 0 {
		ad = dh
		dd = di
		bE = bE + dg
		goto b1
	}
b0:
	dj = av + (J - K)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dj
	E = dj
	N = 2
	goto e
bU:
	d6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(d6) < 65533 {
		goto b4
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	db = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 < d7-db {
		ac = db
		goto b5
	}
b4:
	d8 = Fn3247(m, l0, 1, 65533)
	a = m.M
	if d8 < 0 {
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(y)))
	ac = d9
b5:
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	ea = *(*int32)(unsafe.Add(a, uint32(ae)))
	switch ea + -1 {
	case 0:
		goto b6
	case 1:
		goto b7
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bC+ac<<2))) = 65533
	bD = ac
P:
	*(*int32)(unsafe.Add(a, uint32(y))) = bD + 1
	dc = av + (J - K)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dc
	E = dc
	N = 3
	goto e
bV:
	da = av + (J - K)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = da
	E = da
	N = 4
	goto e
b7:
	ed = 65533
	*(*uint16)(unsafe.Add(a, uint32(bC+ac<<1))) = uint16(ed)
	bD = ac
	goto P
b6:
	eb = 253
	*(*uint8)(unsafe.Add(a, uint32(bC+ac))) = uint8(eb)
	ec = *(*int32)(unsafe.Add(a, uint32(y)))
	bD = ec
	goto P
b3:
	*(*uint16)(unsafe.Add(a, uint32(bF+ad<<1))) = uint16(df)
	bG = ad
	goto O
b2:
	*(*uint8)(unsafe.Add(a, uint32(bF+ad))) = uint8(de)
	ej = *(*int32)(unsafe.Add(a, uint32(y)))
	bG = ej
	goto O
F:
	eo = Fn3247(m, l0, aM-L, 127)
	a = m.M
	if eo < 0 {
		goto h
	}
	E = L
	N = ab
	goto e
bW:
	if aM == L {
		E = L
		N = ab
		goto e
	}
	goto F
	goto F
}
func Fn3402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aV, cm, b, bA, L, cn, co, cp, cq, aW, d, c, N, p, cr, Z int32
	var aX, cs, ct, aY, O, cu, cv, aZ, a0, bB, u, bC, g, aa, a1, cw int32
	var cx, cy, ab, a2, cz, cA, cB, ac, a3, cC, cD, cE, ad, a4, cF, cG int32
	var cH, ae, a5, cI, cJ, cK, af, a6, cL, cM, cN, ag, a7, cO, cP, cQ int32
	var ah, a8, cR, cS, cT, ai, a9, cU, cV, cW, aj, ba, cX, cY, cZ, ak int32
	var bD, bE, bb, al, bF, v, c0, e, c1, am, bc, c2, c3, bd, P, c4 int32
	var c5, be, bG, h, bf, bg, Q, bH, an, ao, A, ap, R, S, B, aq int32
	var ar, as, C, at, T, U, D, au, av, aw, E, ax, ay, az, F, aA int32
	var aB, aC, G, aD, aE, i, aF, c6, aG, bh, c7, c8, bi, V, c9, da int32
	var bj, bI, bJ, W, db, s, dc, bk, aH, dd, f, H, bl, de, bK, bL int32
	var df, dg, dh, di, bM, bN, bm, dj, bO, bP, dk, dl, dm, dn, aI, bQ int32
	var bR, do, dp, dq, I, aJ, dr, bS, w, j, ds, bT, aK, J, bU, bV int32
	var dt, bW, bX, bn, bY, bZ, du, dv, q, dw, aL, bo, dx, dy, aM, bp int32
	var dz, dA, dB, dC, aN, bq, dD, dE, br, X, dF, dG, bs, r, dH, dI int32
	var b0, dJ, dK, K, bt, dL, dM, bu, b1, n, k, o, bv, bw, bx, x int32
	var t, y, dN, dO, dP, b2, b3, aO, b4, b5, aP, b6, b7, by, l, bz int32
	var b8, b9, dQ, ca, dR, dS, cb, cc, cd, ce, dT, aQ, cf, aR, cg, ch int32
	var aS, ci, cj, Y, aT, ck, cl, z int32
	var aU int64
	_, _, _ = dh, dn, dq
	aV = 0
	cm = m.G0
	b = cm - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	if l1 != 0 {
		goto M
	}
	bA = 19697544
	if l3 == 0 {
		z = bA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	z = bA
g:
	m.G0 = b + 80
	return z
M:
	L = b + 36
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(L))) = aU
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 127
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	cn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(cn) < 127 {
		goto N
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l1 <= co-cp {
		goto O
	}
N:
	cq = Fn3247(m, b+36, l1, 127)
	a = m.M
	if cq < 0 {
		goto c
	}
O:
	aW = l0 + l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	if uint32(aW) <= uint32(l0) {
		goto i
	}
	d = l0
	c = aW
P:
	N = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p == 92 {
		goto Q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(cr) < uint32(p) {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z + 1
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cs + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aX+Z<<2))) = p
a:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(b2) < uint32(b3) {
		d = b2
		c = b3
		goto P
	}
U:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aO == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = b5
	if b5 != 0 {
		goto i
	}
	Fn2323(m, aO)
	a = m.M
i:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aP == 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b6 {
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7
	if b7 != 0 {
		goto j
	}
	Fn2323(m, aP)
	a = m.M
j:
	by = b + 36
	l = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if bz != 0 {
		goto V
	}
	if l == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto k
	}
	Fn2323(m, l)
	a = m.M
k:
	dQ = Fn3290(m)
	a = m.M
	aQ = dQ
l:
	z = aQ
	goto g
c:
	cf = b + 36
	aR = *(*int32)(unsafe.Add(a, uint32(cf)))
	if aR == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cg {
		goto m
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ch
	if ch != 0 {
		goto m
	}
	Fn2323(m, aR)
	a = m.M
m:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aS == 0 {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ci {
		goto n
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = cj
	if cj != 0 {
		goto n
	}
	Fn2323(m, aS)
	a = m.M
n:
	Y = 0
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aT == Y {
		z = Y
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ck {
		z = Y
		goto g
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cl
	if cl != 0 {
		z = Y
		goto g
	}
	Fn2323(m, aT)
	a = m.M
	z = Y
	goto g
e:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t - dN
	dO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x - t + dO
	dP = Fn3347(m, l2, b+28, 16895027, y, b+72, b+32, b+16, b+12, b+24, b+76, b+36)
	a = m.M
	if dP != 0 {
		goto c
	}
	goto a
o:
	if l3 == 0 {
		x = bv
		t = bw
		y = bx
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bB
	goto U
b:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	bv = n
	bw = k
	bx = o
	goto o
S:
	*(*uint8)(unsafe.Add(a, uint32(aX+Z))) = uint8(p)
	goto a
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bB = a0 ^ -1 + N
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	if uint32(N) < uint32(c) {
		goto W
	}
	bv = c
	bw = N
	bx = 16878098
	goto o
R:
	ct = Fn3247(m, b+36, 1, p)
	a = m.M
	if ct < 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cu + -1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aY+O<<2))) = p
	aZ = O
r:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ + 1
	goto a
T:
	*(*uint16)(unsafe.Add(a, uint32(aX+Z<<1))) = uint16(p)
	goto a
Y:
	*(*uint16)(unsafe.Add(a, uint32(aY+O<<1))) = uint16(p)
	aZ = O
	goto r
X:
	*(*uint8)(unsafe.Add(a, uint32(aY+O))) = uint8(p)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = cv
	goto r
W:
	u = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	bC = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d+bC))))
	switch g + -10 {
	case 0:
		goto a
	default:
	case 24:
		goto Z
	case 29:
		goto aa
	case 38, 39, 40, 41, 42, 43, 44, 45:
		goto ab
	case 68:
		goto ac
	case 75:
		goto ad
	case 82:
		goto ae
	case 87:
		goto af
	case 88:
		goto ag
	case 92:
		goto ah
	case 100:
		goto ai
	case 104:
		goto aj
	case 106:
		goto ak
	case 107:
		goto al
	case 108:
		goto am
	case 110:
		h = 16895116
		bf = bC
		bg = 0
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l4)))
	if dy != -1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	if a0 != l0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = N
s:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM + 1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch dz + -1 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bp+aM<<2))) = 92
t:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(dC) < uint32(g) {
		goto ap
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN + 1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch dD + -1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bq+aN<<2))) = g
	goto a
as:
	dH = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if uint32(dH) < uint32(q) {
		goto at
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b+52)))
	b0 = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if 0 < dI-b0 {
		K = b0
		goto u
	}
at:
	dJ = Fn3247(m, b+36, 1, q)
	a = m.M
	if 0 <= dJ {
		goto au
	}
	b1 = -1
av:
	if b1 < 0 {
		goto c
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	x = c
	t = r
	y = h
	goto e
ac:
	bI = *(*int32)(unsafe.Add(a, _consts[4]))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[56])))
	if bJ != 0 {
		bS = bJ
		goto v
	}
	W = 16967123
	db = m.G0
	s = db - 48
	m.G0 = s
	dc = Fn9540(m, W)
	a = m.M
	bk = dc + 1
	aH = Fn2579(m, bk)
	a = m.M
	if aH != 0 {
		goto aw
	}
	dd = Fn4493(m)
	a = m.M
	aJ = dd
ax:
	m.G0 = s + 48
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[56]))) = aJ
	if aJ != 0 {
		bS = aJ
		goto v
	}
	dr = *(*int32)(unsafe.Add(a, _consts[57]))
	Fn4467(m, dr, 17012832)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if uint32(c) <= uint32(u) {
		n = c
		k = u
		o = h
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bH = Q + -48
	if uint32(bH&255) <= 9 {
		an = bH
		goto w
	}
	if 5 < uint32((Q+-97)&255) {
		goto ay
	}
	an = Q + -87
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = an
	ao = d + 3
	if uint32(c) <= uint32(ao) {
		n = c
		k = ao
		o = h
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = an << 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	if uint32((A+-48)&255) < 10 {
		goto az
	}
	if uint32((A+-97)&255) < 6 {
		goto aA
	}
	if 5 < uint32((A+-65)&255) {
		r = ao
		goto d
	}
	R = ap + A + -55
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = d + 4
	if bf != 0 {
		i = R
		aF = S
		goto y
	}
	if uint32(c) <= uint32(S) {
		n = c
		k = S
		o = h
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aq = R << 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	if uint32((B+-48)&255) < 10 {
		goto aB
	}
	if uint32((B+-97)&255) < 6 {
		goto aC
	}
	if 5 < uint32((B+-65)&255) {
		r = S
		goto d
	}
	ar = aq + B + -55
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	as = d + 5
	if uint32(c) <= uint32(as) {
		n = c
		k = as
		o = h
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	at = ar << 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	if uint32((C+-48)&255) < 10 {
		goto aD
	}
	if uint32((C+-97)&255) < 6 {
		goto aE
	}
	if 5 < uint32((C+-65)&255) {
		r = as
		goto d
	}
	T = at + C + -55
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	U = d + 6
	if bg != 0 {
		i = T
		aF = U
		goto y
	}
	if uint32(c) <= uint32(U) {
		n = c
		k = U
		o = h
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	au = T << 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	if uint32((D+-48)&255) < 10 {
		goto aF
	}
	if uint32((D+-97)&255) < 6 {
		goto aG
	}
	if 5 < uint32((D+-65)&255) {
		r = U
		goto d
	}
	av = au + D + -55
B:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	aw = d + 7
	if uint32(c) <= uint32(aw) {
		n = c
		k = aw
		o = h
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ax = av << 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	if uint32((E+-48)&255) < 10 {
		goto aH
	}
	if uint32((E+-97)&255) < 6 {
		goto aI
	}
	if 5 < uint32((E+-65)&255) {
		r = aw
		goto d
	}
	ay = ax + E + -55
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = d + 8
	if uint32(c) <= uint32(az) {
		n = c
		k = az
		o = h
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aA = ay << 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	if uint32((F+-48)&255) < 10 {
		goto aJ
	}
	if uint32((F+-97)&255) < 6 {
		goto aK
	}
	if 5 < uint32((F+-65)&255) {
		r = az
		goto d
	}
	aB = aA + F + -55
D:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	aC = d + 9
	if uint32(c) <= uint32(aC) {
		n = c
		k = aC
		o = h
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = aB << 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	if uint32((G+-48)&255) < 10 {
		goto aL
	}
	if uint32((G+-97)&255) < 6 {
		goto aM
	}
	if 5 < uint32((G+-65)&255) {
		r = aC
		goto d
	}
	aE = aD + G + -55
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	i = aE
	aF = d + 10
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	if uint32(i) <= 1114111 {
		goto aN
	}
	x = c
	t = aF
	y = 16842781
	goto e
ad:
	bG = 0
	h = 16895184
	bf = bG
	bg = bG
	goto p
al:
	h = 16895160
	bf = 0
	bg = 1
	goto p
ab:
	ak = g + -48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	if uint32(c) <= uint32(u) {
		e = ak
		goto f
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bD&248 != 48 {
		e = ak
		goto f
	}
	bE = 3
	bb = d + bE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	al = ak<<(uint(bE)%32) + bD + -48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	if uint32(c) <= uint32(bb) {
		e = al
		goto f
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if bF&248 != 48 {
		e = al
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d + 4
	v = al<<3 + bF + -48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	if uint32(v) < 256 {
		e = v
		goto f
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if c0 != -1 {
		e = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = v
	if a0 != l0 {
		e = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = d + 1
	e = v
f:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(c1) < uint32(e) {
		goto aO
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am + 1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch c2 + -1 {
	case 0:
		goto aP
	case 1:
		goto aQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bc+am<<2))) = e
	goto a
af:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj + 1
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cX + -1 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ba+aj<<2))) = 7
	goto a
am:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cU + -1 {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a9+ai<<2))) = 11
	goto a
aj:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cR + -1 {
	case 0:
		goto aV
	case 1:
		goto aW
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a8+ah<<2))) = 13
	goto a
ai:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cO + -1 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a7+ag<<2))) = 10
	goto a
ak:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cL + -1 {
	case 0:
		goto aZ
	case 1:
		goto a0
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a6+af<<2))) = 9
	goto a
ah:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cI + -1 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a5+ae<<2))) = 12
	goto a
ag:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cF + -1 {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a4+ad<<2))) = 8
	goto a
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cC + -1 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a3+ac<<2))) = 34
	goto a
aa:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cz + -1 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a2+ab<<2))) = 39
	goto a
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch cw + -1 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(a1+aa<<2))) = 92
	goto a
ba:
	cy = 92
	*(*uint16)(unsafe.Add(a, uint32(a1+aa<<1))) = uint16(cy)
	goto a
a9:
	cx = 92
	*(*uint8)(unsafe.Add(a, uint32(a1+aa))) = uint8(cx)
	goto a
a8:
	cB = 39
	*(*uint16)(unsafe.Add(a, uint32(a2+ab<<1))) = uint16(cB)
	goto a
a7:
	cA = 39
	*(*uint8)(unsafe.Add(a, uint32(a2+ab))) = uint8(cA)
	goto a
a6:
	cE = 34
	*(*uint16)(unsafe.Add(a, uint32(a3+ac<<1))) = uint16(cE)
	goto a
a5:
	cD = 34
	*(*uint8)(unsafe.Add(a, uint32(a3+ac))) = uint8(cD)
	goto a
a4:
	cH = 8
	*(*uint16)(unsafe.Add(a, uint32(a4+ad<<1))) = uint16(cH)
	goto a
a3:
	cG = 8
	*(*uint8)(unsafe.Add(a, uint32(a4+ad))) = uint8(cG)
	goto a
a2:
	cK = 12
	*(*uint16)(unsafe.Add(a, uint32(a5+ae<<1))) = uint16(cK)
	goto a
a1:
	cJ = 12
	*(*uint8)(unsafe.Add(a, uint32(a5+ae))) = uint8(cJ)
	goto a
a0:
	cN = 9
	*(*uint16)(unsafe.Add(a, uint32(a6+af<<1))) = uint16(cN)
	goto a
aZ:
	cM = 9
	*(*uint8)(unsafe.Add(a, uint32(a6+af))) = uint8(cM)
	goto a
aY:
	cQ = 10
	*(*uint16)(unsafe.Add(a, uint32(a7+ag<<1))) = uint16(cQ)
	goto a
aX:
	cP = 10
	*(*uint8)(unsafe.Add(a, uint32(a7+ag))) = uint8(cP)
	goto a
aW:
	cT = 13
	*(*uint16)(unsafe.Add(a, uint32(a8+ah<<1))) = uint16(cT)
	goto a
aV:
	cS = 13
	*(*uint8)(unsafe.Add(a, uint32(a8+ah))) = uint8(cS)
	goto a
aU:
	cW = 11
	*(*uint16)(unsafe.Add(a, uint32(a9+ai<<1))) = uint16(cW)
	goto a
aT:
	cV = 11
	*(*uint8)(unsafe.Add(a, uint32(a9+ai))) = uint8(cV)
	goto a
aS:
	cZ = 7
	*(*uint16)(unsafe.Add(a, uint32(ba+aj<<1))) = uint16(cZ)
	goto a
aR:
	cY = 7
	*(*uint8)(unsafe.Add(a, uint32(ba+aj))) = uint8(cY)
	goto a
aO:
	c3 = Fn3247(m, b+36, 1, e)
	a = m.M
	if c3 < 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch c4 + -1 {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bd+P<<2))) = e
	be = P
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = be + 1
	goto a
aQ:
	*(*uint16)(unsafe.Add(a, uint32(bc+am<<1))) = uint16(e)
	goto a
aP:
	*(*uint8)(unsafe.Add(a, uint32(bc+am))) = uint8(e)
	goto a
bc:
	*(*uint16)(unsafe.Add(a, uint32(bd+P<<1))) = uint16(e)
	be = P
	goto F
bb:
	*(*uint8)(unsafe.Add(a, uint32(bd+P))) = uint8(e)
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	be = c5
	goto F
ay:
	if 5 < uint32((Q+-65)&255) {
		r = u
		goto d
	}
	an = Q + -55
	goto w
az:
	R = A + ap + -48
	goto x
aA:
	R = ap + A + -87
	goto x
aB:
	ar = B + aq + -48
	goto z
aC:
	ar = aq + B + -87
	goto z
aD:
	T = C + at + -48
	goto A
aE:
	T = at + C + -87
	goto A
aF:
	av = D + au + -48
	goto B
aG:
	av = au + D + -87
	goto B
aH:
	ay = E + ax + -48
	goto C
aI:
	ay = ax + E + -87
	goto C
aJ:
	aB = F + aA + -48
	goto D
aK:
	aB = aA + F + -87
	goto D
aL:
	aE = G + aD + -48
	goto E
aM:
	aE = aD + G + -87
	goto E
aN:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(c6) < uint32(i) {
		goto bd
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG + 1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch c7 + -1 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bh+aG<<2))) = i
	goto a
bd:
	c8 = Fn3247(m, b+36, 1, i)
	a = m.M
	if c8 < 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch c9 + -1 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bi+V<<2))) = i
	bj = V
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj + 1
	goto a
bf:
	*(*uint16)(unsafe.Add(a, uint32(bh+aG<<1))) = uint16(i)
	goto a
be:
	*(*uint8)(unsafe.Add(a, uint32(bh+aG))) = uint8(i)
	goto a
bh:
	*(*uint16)(unsafe.Add(a, uint32(bi+V<<1))) = uint16(i)
	bj = V
	goto G
bg:
	*(*uint8)(unsafe.Add(a, uint32(bi+V))) = uint8(i)
	da = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj = da
	goto G
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(w) < uint32(j) {
		goto bi
	}
	bv = j
	bw = w
	bx = 16895057
	goto o
aw:
	if bk == 0 {
		goto bj
	}
	base.MemoryCopy(m, aH, W, bk)
bj:
	f = 0
	H = aH
bk:
	if H == 0 {
		goto bl
	}
	bl = Fn9532(m, H, 46)
	a = m.M
	if bl != 0 {
		goto bm
	}
	bK = 0
bn:
	if f != 0 {
		goto bo
	}
	bL = Fn4798(m, H)
	a = m.M
	if bL != 0 {
		bm = bL
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = H
	df = 0
	dg = *(*int32)(unsafe.Add(a, _consts[58]))
	dh = Fn4454(m, dg, 17031252, s+32)
	a = m.M
	I = df
h:
	Fn2582(m, aH)
	a = m.M
	aJ = I
	goto ax
bl:
	if f == 0 {
		goto bp
	}
	dj = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if dj != 19576388 {
		goto q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bO == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bP == 0 {
		goto q
	}
	dk = Fn9534(m, bP, W)
	a = m.M
	if dk == 0 {
		aI = bO
		goto bq
	}
q:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = W
	dl = 0
	dm = *(*int32)(unsafe.Add(a, _consts[59]))
	dn = Fn4454(m, dm, 16923141, s+16)
	a = m.M
	aI = dl
bq:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		I = aI
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		I = aI
		goto h
	}
	Fn2323(m, f)
	a = m.M
	I = aI
	goto h
br:
	I = 0
	goto h
bm:
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(de)
	bK = bl + 1
	goto bn
H:
	if bm != 0 {
		f = bm
		H = bK
		goto bk
	}
	goto br
bo:
	di = Fn2348(m, f, H)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bM {
		goto I
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	if bN != 0 {
		goto I
	}
	Fn2323(m, f)
	a = m.M
I:
	bm = di
	goto H
bp:
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	do = 0
	dp = *(*int32)(unsafe.Add(a, _consts[59]))
	dq = Fn4454(m, dp, 16923141, s)
	a = m.M
	I = do
	goto h
bi:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ds != 123 {
		x = j
		t = w
		y = 16895057
		goto e
	}
	bT = 16895057
	aK = w + 1
	if !(uint32(aK) < uint32(j)) {
		n = j
		k = aK
		o = bT
		goto b
	}
	J = 0
bs:
	bU = w + J
	bV = bU + 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if dt == 125 {
		goto bt
	}
	bW = 1
	bX = J + bW
	if w+bX+bW != j {
		J = bX
		goto bs
	}
	n = j
	k = j
	o = bT
	goto b
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	if J == 0 {
		x = j
		t = aK
		y = 16895057
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	bn = bU + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	bY = 16898285
	if J < 0 {
		x = j
		t = bn
		y = bY
		goto e
	}
	bZ = 0
	du = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	dv = m.T0[du].(func(*base.Module, int32, int32, int32, int32) int32)(m, aK, J, b+20, bZ)
	a = m.M
	if dv == bZ {
		x = j
		t = bn
		y = bY
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(dw) < uint32(q) {
		goto as
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL + 1
	bo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch dx + -1 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bo+aL<<2))) = q
	goto a
bv:
	*(*uint16)(unsafe.Add(a, uint32(bo+aL<<1))) = uint16(q)
	goto a
bu:
	*(*uint8)(unsafe.Add(a, uint32(bo+aL))) = uint8(q)
	goto a
ao:
	dB = 92
	*(*uint16)(unsafe.Add(a, uint32(bp+aM<<1))) = uint16(dB)
	goto t
an:
	dA = 92
	*(*uint8)(unsafe.Add(a, uint32(bp+aM))) = uint8(dA)
	goto t
ap:
	dE = Fn3247(m, b+36, 1, g)
	a = m.M
	if dE < 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	switch dF + -1 {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(br+X<<2))) = g
	bs = X
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs + 1
	goto a
ar:
	*(*uint16)(unsafe.Add(a, uint32(bq+aN<<1))) = uint16(g)
	goto a
aq:
	*(*uint8)(unsafe.Add(a, uint32(bq+aN))) = uint8(g)
	goto a
bx:
	*(*uint16)(unsafe.Add(a, uint32(br+X<<1))) = uint16(g)
	bs = X
	goto J
bw:
	*(*uint8)(unsafe.Add(a, uint32(br+X))) = uint8(g)
	dG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bs = dG
	goto J
u:
	bt = *(*int32)(unsafe.Add(a, uint32(b+40)))
	dL = *(*int32)(unsafe.Add(a, uint32(b+44)))
	switch dL + -1 {
	case 0:
		goto by
	case 1:
		goto bz
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bt+K<<2))) = q
	bu = K
K:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = bu + 1
	b1 = 0
	goto av
au:
	dK = *(*int32)(unsafe.Add(a, uint32(b+56)))
	K = dK
	goto u
bz:
	*(*uint16)(unsafe.Add(a, uint32(bt+K<<1))) = uint16(q)
	bu = K
	goto K
by:
	*(*uint8)(unsafe.Add(a, uint32(bt+K))) = uint8(q)
	dM = *(*int32)(unsafe.Add(a, uint32(b+56)))
	bu = dM
	goto K
V:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(by))) = ca
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b+69))))
	if dR != ca {
		aQ = l
		goto l
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if dS != bz {
		goto bA
	}
	ce = l
bB:
	dT = Fn3295(m, ce)
	a = m.M
	aQ = dT
	goto l
bA:
	cb = Fn3296(m, l, bz)
	a = m.M
	if cb != 0 {
		ce = cb
		goto bB
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cc {
		goto L
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cd
	if cd != 0 {
		goto L
	}
	Fn2323(m, l)
	a = m.M
L:
	aQ = 0
	goto l
}
func Fn4546(m *base.Module, l0 int32) int32 {
	a := m.M
	var aj, ak, bD, al, bE, bF, am, bG, bH, fl, fm, bI, bJ, an, bK, bL int32
	var o, v, fn, fo, ao, bM, fp, fq, ap, bN, aq, ar, z, Q, bO, bP int32
	var fr, as, R, at, S, au, av, bQ, aw, bR, T, ax, ay, fs, az, aA int32
	var aB, ft, bS, d, c, n, e, fu, A, b, w, aC, bT, bU, fv, fw int32
	var bV, bW, bX, aD, bY, aE, bZ, aF, b0, b1, fx, fy, b2, b3, b4, aG int32
	var b5, aH, b6, b7, b8, aI, b9, I, aJ, aK, ca, cb, aL, cc, aM, cd int32
	var C, ce, cf, U, cg, fz, fA, ch, fB, fC, aN, ci, cj, fD, fE, ck int32
	var fF, fG, J, cl, cm, aO, V, cn, co, fH, fI, cp, fJ, fK, aP, cq int32
	var cr, fL, fM, cs, fN, fO, ct, cu, aQ, cv, aR, cw, W, cx, aS, X int32
	var cy, cz, fP, fQ, cA, fR, fS, aT, cB, cC, fT, fU, cD, fV, fW, K int32
	var cE, aU, Y, cF, cG, fX, fY, cH, fZ, f0, aV, cI, cJ, f1, f2, cK int32
	var f3, f4, cL, cM, aW, cN, aX, cO, cP, cQ, cR, cS, h, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, r, c6, aY, aZ, Z, aa int32
	var a0, c7, c8, a1, c9, a2, ab, da, db, dc, f, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, p, dq, dr, ds, a3, dt, a4, du int32
	var dv, dw, dx, dy, a5, dz, a6, dA, dB, dC, dD, a7, dE, a8, dF, dG int32
	var dH, dI, f5, dJ, dK, dL, a9, dM, ba, dN, dO, L, dP, dQ, bb, dR int32
	var D, N, dS, bc, dT, dU, bd, dV, be, dW, dX, dY, dZ, d0, bf, d1 int32
	var O, bg, d2, d3, bh, d4, bi, d5, d6, d7, d8, f6, d9, ea, eb, ec int32
	var bj, ed, bk, ee, ef, g, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, q, et, eu, f7, ev, ew, ex, f8, f9, bl, ey, bm, ez int32
	var ac, eA, eB, eC, bn, ad, ae, bo, bp, eD, eE, bq, eF, br, af, eG int32
	var eH, i, j, k, l, bs, ga, eI, bt, eJ, t, gb, gc, u, gd, ge int32
	var E, F, B, G, eK, eL, eM, gf, x, y, H, P, ag, eN, eO, eP int32
	var gg, gh, eQ, eR, gi, gj, bu, eS, eT, eU, gk, gl, ah, bv, ai, eV int32
	var gm, gn, eW, gp, eX, gq, gr, eY, gs, eZ, bw, bx, gt, gu, e0, gv int32
	var e1, by, bz, e2, e3, e4, e5, bA, bB, bC, gw, gx int32
	var s, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, gy int64
	var gz, gA, gB, gC, gD, gE, fk int64
	_, _, _, _ = fo, gc, ge, gx
	if l0 == 0 {
		goto z
	}
	aj = 0
	ak = l0
A:
	bD = *(*int32)(unsafe.Add(a, uint32(ak+20)))
	if bD < aj {
		goto B
	}
	al = bD
C:
	bE = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	if bE != 0 {
		aj = al
		ak = bE
		goto A
	}
	bF = Fn2579(m, al)
	a = m.M
	if bF == 0 {
		goto r
	}
	am = l0
	bG = 0
D:
	bH = am + 48
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	fm = fl & 253
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(fm)
	bI = bG + 4
	bJ = *(*int32)(unsafe.Add(a, uint32(am+16)))
	if bJ != 0 {
		am = bJ
		bG = bI
		goto D
	}
	bL = bI
	o = bF
E:
	v = Fn2579(m, bL)
	a = m.M
	if v != 0 {
		goto F
	}
	fn = *(*int32)(unsafe.Add(a, _consts[0]))
	fo = Fn1228(m, fn)
	a = m.M
	bA = -1
	bB = o
	bC = v
s:
	Fn2582(m, bB)
	a = m.M
	Fn2582(m, bC)
	a = m.M
	return bA
r:
	gw = *(*int32)(unsafe.Add(a, _consts[0]))
	gx = Fn1228(m, gw)
	a = m.M
	return -1
z:
	an = 0
	bK = Fn2579(m, an)
	a = m.M
	if bK == an {
		goto r
	}
	bL = an
	o = bK
	goto E
B:
	al = aj
	goto C
F:
	*(*int32)(unsafe.Add(a, uint32(v))) = l0
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = ao
	bM = l0 + 48
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	fq = fp | 2
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(fq)
	ap = ao
	bN = v + 4
	aq = ao
G:
	ar = bN + -4
	z = *(*int32)(unsafe.Add(a, uint32(ar)))
	Q = z + 20
	bO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bO == 0 {
		goto H
	}
	base.MemoryFill(m, o, int32(0), bO)
H:
	bP = z + 44
	fr = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1 <= fr {
		goto I
	}
	az = 0
	aA = ap
	aB = aq
J:
	ft = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1 <= ft {
		goto K
	}
	E = az
	F = aA
	B = ar
	G = aB
j:
	eK = *(*int32)(unsafe.Add(a, uint32(z+16)))
	eL = eK + 48
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if eM&2 != 0 {
		x = E
		y = F
		H = B
		P = G
		goto k
	}
	gf = eM | 2
	*(*uint8)(unsafe.Add(a, uint32(eL))) = uint8(gf)
	*(*int32)(unsafe.Add(a, uint32(B))) = eK
	x = E
	y = F
	H = B + 4
	P = G
k:
	if x < 1 {
		goto m
	}
	if x == 1 {
		eS = 0
		goto L
	}
	ag = y
	eN = 0
M:
	eO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if eO == -1 {
		goto N
	}
	eP = o + eO
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	gh = gg | 4
	*(*uint8)(unsafe.Add(a, uint32(eP))) = uint8(gh)
N:
	eQ = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if eQ == -1 {
		goto O
	}
	eR = o + eQ
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	gj = gi | 4
	*(*uint8)(unsafe.Add(a, uint32(eR))) = uint8(gj)
O:
	bu = eN + 2
	if x&2147483646 != bu {
		ag = ag + 16
		eN = bu
		goto M
	}
	if x&1 == 0 {
		goto m
	}
	eS = bu
L:
	eT = *(*int32)(unsafe.Add(a, uint32(y+eS<<3)))
	if eT == -1 {
		goto m
	}
	eU = o + eT
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	gl = gk | 4
	*(*uint8)(unsafe.Add(a, uint32(eU))) = uint8(gl)
m:
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ah < 1 {
		goto l
	}
	if ah == 1 {
		bx = 0
		goto P
	}
	bv = 0
	ai = 32
Q:
	eV = o + bv
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if gm != 0 {
		goto t
	}
	gn = *(*int32)(unsafe.Add(a, uint32(z+12)))
	eW = gn + ai + -32
	gp = *(*int32)(unsafe.Add(a, uint32(eW)))
	switch gp + -83 {
	case 0:
		eX = 85
		goto u
	default:
	case 5:
		goto R
	}
t:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(eV+1))))
	if gq != 0 {
		goto v
	}
	gr = *(*int32)(unsafe.Add(a, uint32(z+12)))
	eY = gr + ai
	gs = *(*int32)(unsafe.Add(a, uint32(eY)))
	switch gs + -83 {
	case 0:
		eZ = 85
		goto w
	default:
	case 5:
		goto S
	}
v:
	bw = bv + 2
	if ah&2147483646 != bw {
		bv = bw
		ai = ai + 64
		goto Q
	}
	if ah&1 == 0 {
		goto l
	}
	bx = bw
P:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(o+bx))))
	if gt != 0 {
		goto l
	}
	gu = *(*int32)(unsafe.Add(a, uint32(z+12)))
	e0 = gu + bx<<5
	gv = *(*int32)(unsafe.Add(a, uint32(e0)))
	switch gv + -83 {
	case 0:
		e1 = 85
		goto x
	default:
	case 5:
		goto T
	}
l:
	if H != v {
		ap = y
		bN = H
		aq = P
		goto G
	}
	by = 0
	bz = y
U:
	if bz == 0 {
		bA = by
		bB = o
		bC = v
		goto s
	}
	e2 = bz
	e3 = by
	e4 = o
	e5 = v
V:
	Fn2582(m, e2)
	a = m.M
	bA = e3
	bB = e4
	bC = e5
	goto s
y:
	switch bt + -257 {
	case 0, 3:
		x = i
		y = j
		H = k
		P = l
		goto k
	case 1, 2:
		E = i
		F = j
		B = k
		G = l
		goto j
	default:
	}
	if bt == 33 {
		x = i
		y = j
		H = k
		P = l
		goto k
	}
	E = i
	F = j
	B = k
	G = l
	goto j
h:
	gd = *(*int32)(unsafe.Add(a, _consts[0]))
	ge = Fn1228(m, gd)
	a = m.M
	e2 = u
	e3 = -1
	e4 = o
	e5 = v
	goto V
i:
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	gc = Fn1228(m, gb)
	a = m.M
	by = -1
	bz = t
	goto U
I:
	as = 0
	R = as
	at = as
	S = ap
	au = aq
	av = as
W:
	if at == au {
		goto X
	}
	T = S
	ax = au
Y:
	*(*int64)(unsafe.Add(a, uint32(T+av))) = -1
	ay = at + 1
	fs = *(*int32)(unsafe.Add(a, uint32(bP)))
	if ay < fs {
		R = R + 2
		at = ay
		S = T
		au = ax
		av = av + 8
		goto W
	}
	az = ay
	aA = T
	aB = ax
	goto J
X:
	bQ = 32
	if bQ < R {
		goto Z
	}
	aw = bQ
aa:
	bR = Fn2581(m, S, aw<<3)
	a = m.M
	if bR == 0 {
		t = S
		goto i
	}
	T = bR
	ax = aw
	goto Y
Z:
	aw = R
	goto aa
K:
	bS = z + 12
	d = az
	c = aA
	n = ar
	e = aB
	s = 0
ab:
	fu = *(*int32)(unsafe.Add(a, uint32(bS)))
	A = fu + base.I32_wrap_i64(s)<<5
	b = *(*int32)(unsafe.Add(a, uint32(A+4)))
	w = *(*int32)(unsafe.Add(a, uint32(A)))
	switch w + -6 {
	case 0:
		goto ac
	default:
	case 4:
		goto ad
	case 6, 9, 10, 16, 17, 18, 35, 64, 65:
		goto ae
	case 24, 88:
		goto af
	case 51:
		goto ag
	case 55:
		goto ah
	case 58, 59, 71, 72, 91, 98, 100, 102:
		goto ai
	case 62:
		goto aj
	case 73, 89:
		goto ak
	case 77:
		goto al
	case 78:
		goto am
	case 82:
		goto an
	case 99:
		goto ao
	case 101:
		goto ap
	case 105:
		goto aq
	case 106:
		goto ar
	case 107:
		goto as
	case 110:
		goto at
	}
	switch w {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		ef = 0
		goto au
	case 1, 10, 36, 95, 98, 105, 157, 158, 166, 167, 168, 198, 199, 202, 203, 204, 208, 209, 233, 235, 248:
		goto av
	case 2, 3, 5, 6, 8, 13, 22, 28, 42, 52, 54, 55, 66, 68, 72, 73, 107, 109, 113, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 205, 206, 207, 234, 236, 247:
		goto aw
	case 4, 7, 35, 151, 152, 153, 251:
		goto ax
	case 9, 11, 12, 14, 15, 16, 18, 21, 23, 24, 27, 29, 30, 33, 37, 38, 39, 40, 51, 56, 59, 69, 70, 71, 79, 89, 90, 94, 99, 100, 101, 102, 110, 111, 112, 114, 115, 117, 118, 119, 179, 180, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 210, 211, 212, 213, 214, 215, 216, 217, 218, 240, 241, 242, 243, 245, 246, 258, 259, 266:
		goto ay
	case 41:
		goto az
	case 43:
		goto aA
	case 44, 46, 47, 48, 49, 57, 103, 116:
		goto aB
	case 45:
		goto aC
	case 50:
		goto aD
	case 53:
		goto aE
	case 64:
		goto aF
	case 65:
		goto aG
	case 77:
		goto aH
	case 78:
		goto aI
	case 97:
		goto aJ
	case 104:
		goto aK
	case 106:
		goto aL
	case 108:
		goto aM
	default:
	case 144:
		goto aN
	case 145:
		goto aO
	case 146:
		goto aP
	case 147:
		goto aQ
	case 148:
		goto aR
	case 149:
		goto aS
	case 150:
		goto aT
	case 154:
		goto aU
	case 155:
		goto aV
	case 156:
		goto aW
	case 159:
		goto aX
	case 160:
		goto aY
	case 161:
		goto aZ
	case 162:
		goto a0
	case 163:
		goto a1
	case 164:
		goto a2
	case 165:
		goto a3
	case 249:
		goto a4
	case 250:
		goto a5
	}
	ef = -1
au:
	g = ef
a:
	switch w {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		es = 0
		goto a6
	case 1, 2, 3, 4, 10, 12, 13, 14, 19, 20, 21, 31, 32, 33, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 69, 72, 73, 80, 81, 82, 83, 84, 85, 87, 89, 90, 92, 93, 98, 107, 112, 119, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 147, 148, 149, 150, 151, 153, 155, 157, 158, 159, 160, 161, 162, 163, 166, 167, 168, 169, 170, 171, 172, 173, 191, 192, 198, 210, 211, 212, 213, 214, 215, 235, 245, 246, 249, 250, 251, 258, 259, 261, 264, 265:
		goto a7
	case 5, 6, 15, 16, 23, 24, 30, 70, 71, 86, 88, 94, 174, 179, 180, 187, 188, 189, 199, 203, 218, 233, 263:
		goto a8
	case 7, 22, 68, 105, 175, 176, 177, 178, 202, 204, 236:
		goto a9
	case 41:
		goto ba
	case 57:
		goto bb
	case 64:
		goto bc
	case 65, 77, 78, 97, 104, 106, 108, 116, 118, 216, 217:
		goto bd
	case 79:
		goto be
	case 91:
		goto bf
	case 95:
		goto bg
	case 117:
		goto bh
	default:
	case 183:
		goto bi
	case 184:
		goto bj
	case 186:
		goto bk
	case 190:
		goto bl
	case 194:
		goto bm
	case 195:
		goto bn
	case 196:
		goto bo
	case 197:
		goto bp
	case 248:
		goto bq
	}
	es = -1
a6:
	q = es
e:
	et = *(*int32)(unsafe.Add(a, uint32(A)))
	eu = et + -263
	if uint32(eu) < 3 {
		goto br
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(et<<3)+uint32(_consts[60])))
	if f7&8 == 0 {
		bm = n
		goto bs
	}
br:
	ev = *(*int32)(unsafe.Add(a, uint32(A+24)))
	ew = ev + 48
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if ex&2 != 0 {
		bl = n
		ey = eu
		goto bt
	}
	f8 = ex | 2
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(f8)
	*(*int32)(unsafe.Add(a, uint32(n))) = ev
	f9 = *(*int32)(unsafe.Add(a, uint32(A)))
	bl = n + 4
	ey = f9 + -263
bt:
	if uint32(ey) < 3 {
		i = d
		j = c
		k = bl
		l = e
		goto d
	}
	bm = bl
bs:
	ez = 0
	if ez < g {
		goto bu
	}
	ac = ez
bv:
	eA = d - ac
	if 1 <= q {
		goto bw
	}
	i = eA
	j = c
	k = bm
	l = e
d:
	fk = s + 1
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fk < base.I64_extend_i32_s(bs) {
		d = i
		c = j
		n = k
		e = l
		s = fk
		goto ab
	}
	if bs < 1 {
		E = i
		F = j
		B = k
		G = l
		goto j
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bS)))
	eI = ga + bs<<5 + -32
	if eI == 0 {
		E = i
		F = j
		B = k
		G = l
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = bt + -74
	if 30 < uint32(eJ) {
		goto y
	}
	if int32(1)<<(uint(eJ)%32)&1610612743 == 0 {
		goto y
	}
	x = i
	y = j
	H = k
	P = l
	goto k
ao:
	d6 = *(*int32)(unsafe.Add(a, uint32(A+24)))
	d7 = d6 + 48
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if d8&2 != 0 {
		d9 = n
		goto bx
	}
	f6 = d8 | 2
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(f6)
	*(*int32)(unsafe.Add(a, uint32(n))) = d6
	d9 = n + 4
bx:
	ea = d + -1
	if ea == e {
		goto by
	}
	bk = c
	ee = e
bz:
	*(*int64)(unsafe.Add(a, uint32(bk+ea<<3))) = s | -4294967296
	i = d
	j = bk
	k = d9
	l = ee
	goto d
af:
	dX = d + -1
	dY = dX << 3
	gE = *(*int64)(unsafe.Add(a, uint32(c+dY)))
	if dX == e {
		goto bA
	}
	O = c
	bg = e
bB:
	*(*int64)(unsafe.Add(a, uint32(O+dY))) = s | -4294967296
	if d == bg {
		goto bC
	}
	bi = O
	d5 = bg
bD:
	*(*int64)(unsafe.Add(a, uint32(bi+d<<3))) = gE
	i = d + 1
	j = bi
	k = n
	l = d5
	goto d
ak:
	dO = d + -1
	gD = *(*int64)(unsafe.Add(a, uint32(c+dO<<3)))
	if w == 95 {
		goto bE
	}
	L = dO
bF:
	if L == e {
		goto bG
	}
	D = c
	N = e
bH:
	*(*int64)(unsafe.Add(a, uint32(D+L<<3))) = s | -4294967296
	dS = 1
	bc = L + dS
	if b&dS != 0 {
		goto bI
	}
	i = bc
	j = D
	k = n
	l = N
	goto d
aj:
	dG = *(*int32)(unsafe.Add(a, uint32(A+24)))
	dH = dG + 48
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if dI&2 != 0 {
		dJ = n
		goto bJ
	}
	f5 = dI | 2
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(f5)
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	dJ = n + 4
bJ:
	if d == e {
		goto bK
	}
	ba = c
	dN = e
bL:
	*(*int64)(unsafe.Add(a, uint32(ba+d<<3))) = s | -4294967296
	i = d + 1
	j = ba
	k = dJ
	l = dN
	goto d
ac:
	dB = d + -1
	if dB == e {
		goto bM
	}
	a8 = c
	dF = e
bN:
	*(*int64)(unsafe.Add(a, uint32(a8+dB<<3))) = s | -4294967296
	i = d
	j = a8
	k = n
	l = dF
	goto d
ap:
	dv = d + -2
	dw = d + -1
	gC = *(*int64)(unsafe.Add(a, uint32(c+dw<<3)))
	if dv == e {
		goto bO
	}
	a6 = c
	dA = e
bP:
	*(*int64)(unsafe.Add(a, uint32(a6+dv<<3))) = gC
	i = dw
	j = a6
	k = n
	l = dA
	goto d
ad:
	gB = *(*int64)(unsafe.Add(a, uint32(c+d<<3+-8)))
	dq = d + -3
	if dq == e {
		goto bQ
	}
	a4 = c
	du = e
bR:
	*(*int64)(unsafe.Add(a, uint32(a4+dq<<3))) = gB
	i = d + -2
	j = a4
	k = n
	l = du
	goto d
ai:
	switch w {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		dc = 0
		goto bS
	case 1, 10, 36, 95, 98, 105, 157, 158, 166, 167, 168, 198, 199, 202, 203, 204, 208, 209, 233, 235, 248:
		goto bT
	case 2, 3, 5, 6, 8, 13, 22, 28, 42, 52, 54, 55, 66, 68, 72, 73, 107, 109, 113, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 205, 206, 207, 234, 236, 247:
		goto bU
	case 4, 7, 35, 151, 152, 153, 251:
		goto bV
	case 9, 11, 12, 14, 15, 16, 18, 21, 23, 24, 27, 29, 30, 33, 37, 38, 39, 40, 51, 56, 59, 69, 70, 71, 79, 89, 90, 94, 99, 100, 101, 102, 110, 111, 112, 114, 115, 117, 118, 119, 179, 180, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 210, 211, 212, 213, 214, 215, 216, 217, 218, 240, 241, 242, 243, 245, 246, 258, 259, 266:
		goto bW
	case 41:
		goto bX
	case 43:
		goto bY
	case 44, 46, 47, 48, 49, 57, 103, 116:
		goto bZ
	case 45:
		goto b0
	case 50:
		goto b1
	case 53:
		goto b2
	case 64:
		goto b3
	case 65:
		goto b4
	case 77:
		goto b5
	case 78:
		goto b6
	case 97:
		goto b7
	case 104:
		goto b8
	case 106:
		goto b9
	case 108:
		goto ca
	default:
	case 144:
		goto cb
	case 145:
		goto cc
	case 146:
		goto cd
	case 147:
		goto ce
	case 148:
		goto cf
	case 149:
		goto cg
	case 150:
		goto ch
	case 154:
		goto ci
	case 155:
		goto cj
	case 156:
		goto ck
	case 159:
		goto cl
	case 160:
		goto cm
	case 161:
		goto cn
	case 162:
		goto co
	case 163:
		goto cp
	case 164:
		goto cq
	case 165:
		goto cr
	case 249:
		goto cs
	case 250:
		goto ct
	}
	dc = -1
bS:
	f = dc
b:
	switch w {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		dp = 0
		goto cu
	case 1, 2, 3, 4, 10, 12, 13, 14, 19, 20, 21, 31, 32, 33, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 69, 72, 73, 80, 81, 82, 83, 84, 85, 87, 89, 90, 92, 93, 98, 107, 112, 119, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 147, 148, 149, 150, 151, 153, 155, 157, 158, 159, 160, 161, 162, 163, 166, 167, 168, 169, 170, 171, 172, 173, 191, 192, 198, 210, 211, 212, 213, 214, 215, 235, 245, 246, 249, 250, 251, 258, 259, 261, 264, 265:
		goto cv
	case 5, 6, 15, 16, 23, 24, 30, 70, 71, 86, 88, 94, 174, 179, 180, 187, 188, 189, 199, 203, 218, 233, 263:
		goto cw
	case 7, 22, 68, 105, 175, 176, 177, 178, 202, 204, 236:
		goto cx
	case 41:
		goto cy
	case 57:
		goto cz
	case 64:
		goto cA
	case 65, 77, 78, 97, 104, 106, 108, 116, 118, 216, 217:
		goto cB
	case 79:
		goto cC
	case 91:
		goto cD
	case 95:
		goto cE
	case 117:
		goto cF
	default:
	case 183:
		goto cG
	case 184:
		goto cH
	case 186:
		goto cI
	case 190:
		goto cJ
	case 194:
		goto cK
	case 195:
		goto cL
	case 196:
		goto cM
	case 197:
		goto cN
	case 248:
		goto cO
	}
	dp = -1
cu:
	p = dp
f:
	if f-p < 1 {
		i = d
		j = c
		k = n
		l = e
		goto d
	}
	i = p + d - f
	j = c
	k = n
	l = e
	goto d
ae:
	switch w {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		cS = 0
		goto cP
	case 1, 10, 36, 95, 98, 105, 157, 158, 166, 167, 168, 198, 199, 202, 203, 204, 208, 209, 233, 235, 248:
		goto cQ
	case 2, 3, 5, 6, 8, 13, 22, 28, 42, 52, 54, 55, 66, 68, 72, 73, 107, 109, 113, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 205, 206, 207, 234, 236, 247:
		goto cR
	case 4, 7, 35, 151, 152, 153, 251:
		goto cS
	case 9, 11, 12, 14, 15, 16, 18, 21, 23, 24, 27, 29, 30, 33, 37, 38, 39, 40, 51, 56, 59, 69, 70, 71, 79, 89, 90, 94, 99, 100, 101, 102, 110, 111, 112, 114, 115, 117, 118, 119, 179, 180, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 210, 211, 212, 213, 214, 215, 216, 217, 218, 240, 241, 242, 243, 245, 246, 258, 259, 266:
		goto cT
	case 41:
		goto cU
	case 43:
		goto cV
	case 44, 46, 47, 48, 49, 57, 103, 116:
		goto cW
	case 45:
		goto cX
	case 50:
		goto cY
	case 53:
		goto cZ
	case 64:
		goto c0
	case 65:
		goto c1
	case 77:
		goto c2
	case 78:
		goto c3
	case 97:
		goto c4
	case 104:
		goto c5
	case 106:
		goto c6
	case 108:
		goto c7
	default:
	case 144:
		goto c8
	case 145:
		goto c9
	case 146:
		goto da
	case 147:
		goto db
	case 148:
		goto dc
	case 149:
		goto dd
	case 150:
		goto de
	case 154:
		goto df
	case 155:
		goto dg
	case 156:
		goto dh
	case 159:
		goto di
	case 160:
		goto dj
	case 161:
		goto dk
	case 162:
		goto dl
	case 163:
		goto dm
	case 164:
		goto dn
	case 165:
		goto do
	case 249:
		goto dp
	case 250:
		goto dq
	}
	cS = -1
cP:
	h = cS
c:
	switch w {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		c5 = 0
		goto dr
	case 1, 2, 3, 4, 10, 12, 13, 14, 19, 20, 21, 31, 32, 33, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 69, 72, 73, 80, 81, 82, 83, 84, 85, 87, 89, 90, 92, 93, 98, 107, 112, 119, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 147, 148, 149, 150, 151, 153, 155, 157, 158, 159, 160, 161, 162, 163, 166, 167, 168, 169, 170, 171, 172, 173, 191, 192, 198, 210, 211, 212, 213, 214, 215, 235, 245, 246, 249, 250, 251, 258, 259, 261, 264, 265:
		goto ds
	case 5, 6, 15, 16, 23, 24, 30, 70, 71, 86, 88, 94, 174, 179, 180, 187, 188, 189, 199, 203, 218, 233, 263:
		goto dt
	case 7, 22, 68, 105, 175, 176, 177, 178, 202, 204, 236:
		goto du
	case 41:
		goto dv
	case 57:
		goto dw
	case 64:
		goto dx
	case 65, 77, 78, 97, 104, 106, 108, 116, 118, 216, 217:
		goto dy
	case 79:
		goto dz
	case 91:
		goto dA
	case 95:
		goto dB
	case 117:
		goto dC
	default:
	case 183:
		goto dD
	case 184:
		goto dE
	case 186:
		goto dF
	case 190:
		goto dG
	case 194:
		goto dH
	case 195:
		goto dI
	case 196:
		goto dJ
	case 197:
		goto dK
	case 248:
		goto dL
	}
	c5 = -1
dr:
	r = c5
g:
	c6 = r - h
	if c6 < 1 {
		i = d
		j = c
		k = n
		l = e
		goto d
	}
	aY = d << 3
	aZ = d
	Z = c
	aa = d << 1
	a0 = e
	c7 = c6
dM:
	if aZ == a0 {
		goto dN
	}
	a2 = a0
	ab = Z
dO:
	*(*int64)(unsafe.Add(a, uint32(ab+aY))) = s | -4294967296
	da = aZ + 1
	db = c7 + -1
	if db != 0 {
		aY = aY + 8
		aZ = da
		Z = ab
		aa = aa + 2
		a0 = a2
		c7 = db
		goto dM
	}
	i = da
	j = ab
	k = n
	l = a2
	goto d
at:
	cP = 3
	cQ = c + (d-b)<<(uint(cP)%32)
	gz = *(*int64)(unsafe.Add(a, uint32(cQ)))
	cR = c + d<<(uint(cP)%32) + -8
	gA = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(cQ))) = gA
	*(*int64)(unsafe.Add(a, uint32(cR))) = gz
	i = d
	j = c
	k = n
	l = e
	goto d
ag:
	gy = *(*int64)(unsafe.Add(a, uint32(c+(d-b)<<3)))
	if d == e {
		goto dP
	}
	aX = c
	cO = e
dQ:
	*(*int64)(unsafe.Add(a, uint32(aX+d<<3))) = gy
	i = d + 1
	j = aX
	k = n
	l = cO
	goto d
as:
	W = d + -1
	cx = *(*int32)(unsafe.Add(a, uint32(c+W<<3)))
	if W < 1 {
		goto n
	}
	aS = b >> 4
	if d == 2 {
		cB = 0
		goto dR
	}
	X = c
	cy = 0
dS:
	fe = *(*int64)(unsafe.Add(a, uint32(X)))
	if aS != base.I32_wrap_i64(int64(uint64(fe)>>32)) {
		goto dT
	}
	cz = o + base.I32_wrap_i64(fe)
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	fQ = fP | 1
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(fQ)
dT:
	ff = *(*int64)(unsafe.Add(a, uint32(X+8)))
	if aS != base.I32_wrap_i64(int64(uint64(ff)>>32)) {
		goto dU
	}
	cA = o + base.I32_wrap_i64(ff)
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	fS = fR | 1
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(fS)
dU:
	aT = cy + 2
	if W&2147483646 != aT {
		X = X + 16
		cy = aT
		goto dS
	}
	if W&1 == 0 {
		goto n
	}
	cB = aT
dR:
	fg = *(*int64)(unsafe.Add(a, uint32(c+cB<<3)))
	if aS != base.I32_wrap_i64(int64(uint64(fg)>>32)) {
		goto n
	}
	cC = o + base.I32_wrap_i64(fg)
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	fU = fT | 1
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(fU)
n:
	if cx == -1 {
		goto dV
	}
	cD = o + cx
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	fW = fV | 2
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(fW)
dV:
	K = d + -2
	cE = *(*int32)(unsafe.Add(a, uint32(c+K<<3)))
	if K < 1 {
		goto o
	}
	aU = b & 15
	if d == 3 {
		cI = 0
		goto dW
	}
	Y = c
	cF = 0
dX:
	fh = *(*int64)(unsafe.Add(a, uint32(Y)))
	if aU != base.I32_wrap_i64(int64(uint64(fh)>>32)) {
		goto dY
	}
	cG = o + base.I32_wrap_i64(fh)
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	fY = fX | 1
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(fY)
dY:
	fi = *(*int64)(unsafe.Add(a, uint32(Y+8)))
	if aU != base.I32_wrap_i64(int64(uint64(fi)>>32)) {
		goto dZ
	}
	cH = o + base.I32_wrap_i64(fi)
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	f0 = fZ | 1
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(f0)
dZ:
	aV = cF + 2
	if K&2147483646 != aV {
		Y = Y + 16
		cF = aV
		goto dX
	}
	if d&1 == 0 {
		goto o
	}
	cI = aV
dW:
	fj = *(*int64)(unsafe.Add(a, uint32(c+cI<<3)))
	if aU != base.I32_wrap_i64(int64(uint64(fj)>>32)) {
		goto o
	}
	cJ = o + base.I32_wrap_i64(fj)
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	f2 = f1 | 1
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(f2)
o:
	if cE != -1 {
		goto d0
	}
	i = K
	j = c
	k = n
	l = e
	goto d
ar:
	J = d + -1
	cl = J << 3
	cm = *(*int32)(unsafe.Add(a, uint32(c+cl)))
	if J < 1 {
		goto p
	}
	aO = b >> 4
	if d == 2 {
		cq = 0
		goto d1
	}
	V = c
	cn = 0
d2:
	fb = *(*int64)(unsafe.Add(a, uint32(V)))
	if aO != base.I32_wrap_i64(int64(uint64(fb)>>32)) {
		goto d3
	}
	co = o + base.I32_wrap_i64(fb)
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	fI = fH | 1
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(fI)
d3:
	fc = *(*int64)(unsafe.Add(a, uint32(V+8)))
	if aO != base.I32_wrap_i64(int64(uint64(fc)>>32)) {
		goto d4
	}
	cp = o + base.I32_wrap_i64(fc)
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	fK = fJ | 1
	*(*uint8)(unsafe.Add(a, uint32(cp))) = uint8(fK)
d4:
	aP = cn + 2
	if J&2147483646 != aP {
		V = V + 16
		cn = aP
		goto d2
	}
	if J&1 == 0 {
		goto p
	}
	cq = aP
d1:
	fd = *(*int64)(unsafe.Add(a, uint32(c+cq<<3)))
	if aO != base.I32_wrap_i64(int64(uint64(fd)>>32)) {
		goto p
	}
	cr = o + base.I32_wrap_i64(fd)
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	fM = fL | 1
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(fM)
p:
	if cm == -1 {
		goto d5
	}
	cs = o + cm
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	fO = fN | 2
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(fO)
d5:
	if J == e {
		goto d6
	}
	aR = c
	cw = e
d7:
	*(*int64)(unsafe.Add(a, uint32(aR+cl))) = base.I64_extend_i32_u(b&15)<<32 | s
	i = d
	j = aR
	k = n
	l = cw
	goto d
aq:
	C = d + -1
	ce = *(*int32)(unsafe.Add(a, uint32(c+C<<3)))
	if C < 1 {
		goto q
	}
	if d == 2 {
		ci = 0
		goto d8
	}
	cf = 0
	U = c
d9:
	e8 = *(*int64)(unsafe.Add(a, uint32(U)))
	if b != base.I32_wrap_i64(int64(uint64(e8)>>32)) {
		goto ea
	}
	cg = o + base.I32_wrap_i64(e8)
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	fA = fz | 1
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(fA)
ea:
	e9 = *(*int64)(unsafe.Add(a, uint32(U+8)))
	if b != base.I32_wrap_i64(int64(uint64(e9)>>32)) {
		goto eb
	}
	ch = o + base.I32_wrap_i64(e9)
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	fC = fB | 1
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(fC)
eb:
	aN = cf + 2
	if C&2147483646 != aN {
		cf = aN
		U = U + 16
		goto d9
	}
	if C&1 == 0 {
		goto q
	}
	ci = aN
d8:
	fa = *(*int64)(unsafe.Add(a, uint32(c+ci<<3)))
	if b != base.I32_wrap_i64(int64(uint64(fa)>>32)) {
		goto q
	}
	cj = o + base.I32_wrap_i64(fa)
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	fE = fD | 1
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(fE)
q:
	if ce != -1 {
		goto ec
	}
	i = C
	j = c
	k = n
	l = e
	goto d
an:
	if d == e {
		goto ed
	}
	I = c
	aJ = e
ee:
	*(*int64)(unsafe.Add(a, uint32(I+d<<3))) = base.I64_extend_i32_u(b>>4)<<32 | s
	aK = d + 1
	if aK == aJ {
		goto ef
	}
	aM = I
	cd = aJ
eg:
	*(*int64)(unsafe.Add(a, uint32(aM+aK<<3))) = base.I64_extend_i32_u(b&15)<<32 | s
	i = d + 2
	j = aM
	k = n
	l = cd
	goto d
am:
	if d < 1 {
		goto eh
	}
	aF = c
	b0 = 0
ei:
	e7 = *(*int64)(unsafe.Add(a, uint32(aF)))
	if b != base.I32_wrap_i64(int64(uint64(e7)>>32)) {
		goto ej
	}
	b1 = o + base.I32_wrap_i64(e7)
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	fy = fx | 1
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(fy)
ej:
	b2 = b0 + 1
	if b2 < d {
		aF = aF + 8
		b0 = b2
		goto ei
	}
eh:
	if d == e {
		goto ek
	}
	aH = c
	b6 = e
el:
	*(*int64)(unsafe.Add(a, uint32(aH+d<<3))) = base.I64_extend_i32_u(b)<<32 | s
	i = d + 1
	j = aH
	k = n
	l = b6
	goto d
al:
	if d == e {
		goto em
	}
	aE = c
	bZ = e
en:
	*(*int64)(unsafe.Add(a, uint32(aE+d<<3))) = base.I64_extend_i32_u(b)<<32 | s
	i = d + 1
	j = aE
	k = n
	l = bZ
	goto d
ah:
	if d < 1 {
		i = d
		j = c
		k = n
		l = e
		goto d
	}
	aC = c
	bT = 0
eo:
	e6 = *(*int64)(unsafe.Add(a, uint32(aC)))
	if b != base.I32_wrap_i64(int64(uint64(e6)>>32)) {
		goto ep
	}
	bU = o + base.I32_wrap_i64(e6)
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	fw = fv | 1
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(fw)
ep:
	bV = bT + 1
	if bV < d {
		aC = aC + 8
		bT = bV
		goto eo
	}
	i = d
	j = c
	k = n
	l = e
	goto d
em:
	bW = d << 1
	bX = 32
	if bX < bW {
		goto eq
	}
	aD = bX
er:
	bY = Fn2581(m, c, aD<<3)
	a = m.M
	if bY == 0 {
		t = c
		goto i
	}
	aE = bY
	bZ = aD
	goto en
eq:
	aD = bW
	goto er
ek:
	b3 = d << 1
	b4 = 32
	if b4 < b3 {
		goto es
	}
	aG = b4
et:
	b5 = Fn2581(m, c, aG<<3)
	a = m.M
	if b5 == 0 {
		t = c
		goto i
	}
	aH = b5
	b6 = aG
	goto el
es:
	aG = b3
	goto et
ed:
	b7 = d << 1
	b8 = 32
	if b8 < b7 {
		goto eu
	}
	aI = b8
ev:
	b9 = Fn2581(m, c, aI<<3)
	a = m.M
	if b9 == 0 {
		t = c
		goto i
	}
	I = b9
	aJ = aI
	goto ee
eu:
	aI = b7
	goto ev
ef:
	ca = aK << 1
	cb = 32
	if cb < ca {
		goto ew
	}
	aL = cb
ex:
	cc = Fn2581(m, I, aL<<3)
	a = m.M
	if cc == 0 {
		u = I
		goto h
	}
	aM = cc
	cd = aL
	goto eg
ew:
	aL = ca
	goto ex
ec:
	ck = o + ce
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	fG = fF | 2
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(fG)
	i = C
	j = c
	k = n
	l = e
	goto d
d6:
	ct = e << 1
	cu = 32
	if cu < ct {
		goto ey
	}
	aQ = cu
ez:
	cv = Fn2581(m, c, aQ<<3)
	a = m.M
	if cv == 0 {
		u = c
		goto h
	}
	aR = cv
	cw = aQ
	goto d7
ey:
	aQ = ct
	goto ez
d0:
	cK = o + cE
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	f4 = f3 | 2
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(f4)
	i = K
	j = c
	k = n
	l = e
	goto d
dP:
	cL = d << 1
	cM = 32
	if cM < cL {
		goto eA
	}
	aW = cM
eB:
	cN = Fn2581(m, c, aW<<3)
	a = m.M
	if cN == 0 {
		u = c
		goto h
	}
	aX = cN
	cO = aW
	goto dQ
eA:
	aW = cL
	goto eB
cU:
	h = 5
	goto c
c7:
	h = b + 1
	goto c
c6:
	h = b + 1
	goto c
c5:
	h = b + 1
	goto c
c4:
	h = b + 2
	goto c
c3:
	h = b + 1
	goto c
c2:
	h = b + 1
	goto c
dq:
	h = b + 3
	goto c
dp:
	h = b + 2
	goto c
c1:
	h = b + 1
	goto c
c0:
	h = b + 4
	goto c
do:
	h = b + 2
	goto c
dn:
	h = b + 2
	goto c
dm:
	h = b + 2
	goto c
dl:
	h = b + 2
	goto c
dk:
	h = b + 2
	goto c
dj:
	h = b + 2
	goto c
di:
	h = b + 2
	goto c
dh:
	h = b + 3
	goto c
dg:
	h = b + 3
	goto c
df:
	h = b + 3
	goto c
cZ:
	h = b + 3
	goto c
cT:
	h = 1
	goto c
cS:
	h = 4
	goto c
de:
	h = b + 2
	goto c
dd:
	h = b + 2
	goto c
dc:
	h = b + 2
	goto c
db:
	h = b + 2
	goto c
da:
	h = b + 2
	goto c
c9:
	h = b + 2
	goto c
c8:
	h = b + 2
	goto c
cY:
	h = b + 2
	goto c
cX:
	h = b << 1
	goto c
cW:
	h = b
	goto c
cV:
	h = b&1 | 2
	goto c
cQ:
	h = 3
	goto c
cR:
	h = 2
	goto c
dv:
	r = 6
	goto g
dC:
	r = b&255 + b>>8 + 1
	goto g
dB:
	c4 = 1
	r = b&c4 + c4
	goto g
dK:
	c3 = 1
	r = b&c3 + c3
	goto g
dJ:
	c2 = 1
	r = b&c2 + c2
	goto g
dA:
	c1 = 1
	r = b&c1 + c1
	goto g
dI:
	c0 = 1
	r = b&c0 + c0
	goto g
dH:
	cZ = 1
	r = b&cZ + cZ
	goto g
dG:
	cY = 1
	r = b&cY + cY
	goto g
dF:
	cX = 1
	r = b&cX + cX
	goto g
dE:
	cW = 1
	r = b&cW + cW
	goto g
dD:
	cV = 1
	r = b&cV + cV
	goto g
dz:
	cU = 1
	r = b&cU + cU
	goto g
dL:
	cT = 1
	r = b&cT + cT
	goto g
dy:
	r = b
	goto g
dx:
	r = b + 3
	goto g
dw:
	r = b + 1
	goto g
du:
	r = 3
	goto g
dt:
	r = 2
	goto g
ds:
	r = 1
	goto g
dN:
	c8 = 32
	if c8 < aa {
		goto eC
	}
	a1 = c8
eD:
	c9 = Fn2581(m, Z, a1<<3)
	a = m.M
	if c9 == 0 {
		t = Z
		goto i
	}
	a2 = a1
	ab = c9
	goto dO
eC:
	a1 = aa
	goto eD
bX:
	f = 5
	goto b
ca:
	f = b + 1
	goto b
b9:
	f = b + 1
	goto b
b8:
	f = b + 1
	goto b
b7:
	f = b + 2
	goto b
b6:
	f = b + 1
	goto b
b5:
	f = b + 1
	goto b
ct:
	f = b + 3
	goto b
cs:
	f = b + 2
	goto b
b4:
	f = b + 1
	goto b
b3:
	f = b + 4
	goto b
cr:
	f = b + 2
	goto b
cq:
	f = b + 2
	goto b
cp:
	f = b + 2
	goto b
co:
	f = b + 2
	goto b
cn:
	f = b + 2
	goto b
cm:
	f = b + 2
	goto b
cl:
	f = b + 2
	goto b
ck:
	f = b + 3
	goto b
cj:
	f = b + 3
	goto b
ci:
	f = b + 3
	goto b
b2:
	f = b + 3
	goto b
bW:
	f = 1
	goto b
bV:
	f = 4
	goto b
ch:
	f = b + 2
	goto b
cg:
	f = b + 2
	goto b
cf:
	f = b + 2
	goto b
ce:
	f = b + 2
	goto b
cd:
	f = b + 2
	goto b
cc:
	f = b + 2
	goto b
cb:
	f = b + 2
	goto b
b1:
	f = b + 2
	goto b
b0:
	f = b << 1
	goto b
bZ:
	f = b
	goto b
bY:
	f = b&1 | 2
	goto b
bT:
	f = 3
	goto b
bU:
	f = 2
	goto b
cy:
	p = 6
	goto f
cF:
	p = b&255 + b>>8 + 1
	goto f
cE:
	do = 1
	p = b&do + do
	goto f
cN:
	dn = 1
	p = b&dn + dn
	goto f
cM:
	dm = 1
	p = b&dm + dm
	goto f
cD:
	dl = 1
	p = b&dl + dl
	goto f
cL:
	dk = 1
	p = b&dk + dk
	goto f
cK:
	dj = 1
	p = b&dj + dj
	goto f
cJ:
	di = 1
	p = b&di + di
	goto f
cI:
	dh = 1
	p = b&dh + dh
	goto f
cH:
	dg = 1
	p = b&dg + dg
	goto f
cG:
	df = 1
	p = b&df + df
	goto f
cC:
	de = 1
	p = b&de + de
	goto f
cO:
	dd = 1
	p = b&dd + dd
	goto f
cB:
	p = b
	goto f
cA:
	p = b + 3
	goto f
cz:
	p = b + 1
	goto f
cx:
	p = 3
	goto f
cw:
	p = 2
	goto f
cv:
	p = 1
	goto f
bQ:
	dr = e << 1
	ds = 32
	if ds < dr {
		goto eE
	}
	a3 = ds
eF:
	dt = Fn2581(m, c, a3<<3)
	a = m.M
	if dt == 0 {
		u = c
		goto h
	}
	a4 = dt
	du = a3
	goto bR
eE:
	a3 = dr
	goto eF
bO:
	dx = e << 1
	dy = 32
	if dy < dx {
		goto eG
	}
	a5 = dy
eH:
	dz = Fn2581(m, c, a5<<3)
	a = m.M
	if dz == 0 {
		u = c
		goto h
	}
	a6 = dz
	dA = a5
	goto bP
eG:
	a5 = dx
	goto eH
bM:
	dC = e << 1
	dD = 32
	if dD < dC {
		goto eI
	}
	a7 = dD
eJ:
	dE = Fn2581(m, c, a7<<3)
	a = m.M
	if dE == 0 {
		t = c
		goto i
	}
	a8 = dE
	dF = a7
	goto bN
eI:
	a7 = dC
	goto eJ
bK:
	dK = d << 1
	dL = 32
	if dL < dK {
		goto eK
	}
	a9 = dL
eL:
	dM = Fn2581(m, c, a9<<3)
	a = m.M
	if dM == 0 {
		t = c
		goto i
	}
	ba = dM
	dN = a9
	goto bL
eK:
	a9 = dK
	goto eL
bG:
	dP = e << 1
	dQ = 32
	if dQ < dP {
		goto eM
	}
	bb = dQ
eN:
	dR = Fn2581(m, c, bb<<3)
	a = m.M
	if dR == 0 {
		u = c
		goto h
	}
	D = dR
	N = bb
	goto bH
bE:
	L = d + -3
	goto bF
eM:
	bb = dP
	goto eN
bI:
	if bc == N {
		goto eO
	}
	be = D
	dW = N
eP:
	*(*int64)(unsafe.Add(a, uint32(be+bc<<3))) = gD
	i = L + 2
	j = be
	k = n
	l = dW
	goto d
eO:
	dT = N << 1
	dU = 32
	if dU < dT {
		goto eQ
	}
	bd = dU
eR:
	dV = Fn2581(m, D, bd<<3)
	a = m.M
	if dV == 0 {
		u = D
		goto h
	}
	be = dV
	dW = bd
	goto eP
eQ:
	bd = dT
	goto eR
bA:
	dZ = e << 1
	d0 = 32
	if d0 < dZ {
		goto eS
	}
	bf = d0
eT:
	d1 = Fn2581(m, c, bf<<3)
	a = m.M
	if d1 == 0 {
		u = c
		goto h
	}
	O = d1
	bg = bf
	goto bB
eS:
	bf = dZ
	goto eT
bC:
	d2 = d << 1
	d3 = 32
	if d3 < d2 {
		goto eU
	}
	bh = d3
eV:
	d4 = Fn2581(m, O, bh<<3)
	a = m.M
	if d4 == 0 {
		u = O
		goto h
	}
	bi = d4
	d5 = bh
	goto bD
eU:
	bh = d2
	goto eV
by:
	eb = e << 1
	ec = 32
	if ec < eb {
		goto eW
	}
	bj = ec
eX:
	ed = Fn2581(m, c, bj<<3)
	a = m.M
	if ed == 0 {
		t = c
		goto i
	}
	bk = ed
	ee = bj
	goto bz
eW:
	bj = eb
	goto eX
az:
	g = 5
	goto a
aM:
	g = b + 1
	goto a
aL:
	g = b + 1
	goto a
aK:
	g = b + 1
	goto a
aJ:
	g = b + 2
	goto a
aI:
	g = b + 1
	goto a
aH:
	g = b + 1
	goto a
a5:
	g = b + 3
	goto a
a4:
	g = b + 2
	goto a
aG:
	g = b + 1
	goto a
aF:
	g = b + 4
	goto a
a3:
	g = b + 2
	goto a
a2:
	g = b + 2
	goto a
a1:
	g = b + 2
	goto a
a0:
	g = b + 2
	goto a
aZ:
	g = b + 2
	goto a
aY:
	g = b + 2
	goto a
aX:
	g = b + 2
	goto a
aW:
	g = b + 3
	goto a
aV:
	g = b + 3
	goto a
aU:
	g = b + 3
	goto a
aE:
	g = b + 3
	goto a
ay:
	g = 1
	goto a
ax:
	g = 4
	goto a
aT:
	g = b + 2
	goto a
aS:
	g = b + 2
	goto a
aR:
	g = b + 2
	goto a
aQ:
	g = b + 2
	goto a
aP:
	g = b + 2
	goto a
aO:
	g = b + 2
	goto a
aN:
	g = b + 2
	goto a
aD:
	g = b + 2
	goto a
aC:
	g = b << 1
	goto a
aB:
	g = b
	goto a
aA:
	g = b&1 | 2
	goto a
av:
	g = 3
	goto a
aw:
	g = 2
	goto a
ba:
	q = 6
	goto e
bh:
	q = b&255 + b>>8 + 1
	goto e
bg:
	er = 1
	q = b&er + er
	goto e
bp:
	eq = 1
	q = b&eq + eq
	goto e
bo:
	ep = 1
	q = b&ep + ep
	goto e
bf:
	eo = 1
	q = b&eo + eo
	goto e
bn:
	en = 1
	q = b&en + en
	goto e
bm:
	em = 1
	q = b&em + em
	goto e
bl:
	el = 1
	q = b&el + el
	goto e
bk:
	ek = 1
	q = b&ek + ek
	goto e
bj:
	ej = 1
	q = b&ej + ej
	goto e
bi:
	ei = 1
	q = b&ei + ei
	goto e
be:
	eh = 1
	q = b&eh + eh
	goto e
bq:
	eg = 1
	q = b&eg + eg
	goto e
bd:
	q = b
	goto e
bc:
	q = b + 3
	goto e
bb:
	q = b + 1
	goto e
a9:
	q = 3
	goto e
a8:
	q = 2
	goto e
a7:
	q = 1
	goto e
bu:
	ac = g
	goto bv
bw:
	eB = 3
	eC = 1
	bn = d<<(uint(eB)%32) - ac<<(uint(eB)%32)
	ad = d<<(uint(eC)%32) - ac<<(uint(eC)%32)
	ae = c
	bo = eA
	bp = e
	eD = q
eY:
	if bo == bp {
		goto eZ
	}
	br = bp
	af = ae
e0:
	*(*int64)(unsafe.Add(a, uint32(af+bn))) = s | -4294967296
	eG = bo + 1
	eH = eD + -1
	if eH != 0 {
		bn = bn + 8
		ad = ad + 2
		ae = af
		bo = eG
		bp = br
		eD = eH
		goto eY
	}
	i = eG
	j = af
	k = bm
	l = br
	goto d
eZ:
	eE = 32
	if eE < ad {
		goto e1
	}
	bq = eE
e2:
	eF = Fn2581(m, ae, bq<<3)
	a = m.M
	if eF == 0 {
		t = ae
		goto i
	}
	br = bq
	af = eF
	goto e0
e1:
	bq = ad
	goto e2
u:
	*(*int32)(unsafe.Add(a, uint32(eW))) = eX
	goto t
R:
	eX = 86
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ
	goto v
S:
	eZ = 86
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	goto l
T:
	e1 = 86
	goto x
}
func Fn5153(m *base.Module, l0 int32) {
	a := m.M
	var f, o, p, d, b, g, e, c, h, i, j, k, l, n int32
	f = l0 + 24
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(f)+12))
		if p == 0 {
		} else {
			d = l0 + 36
			for {
				b = *(*int32)(unsafe.Add(a, uint32(d)))
				if b == b {
					g = b | -2147483648
				} else {
					g = b
				}
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				if b != b {
					continue
				}
				break
				break
			}
			e = l0 + 32
			for {
				c = *(*int32)(unsafe.Add(a, uint32(e)))
				if c == c {
					h = c + 1
				} else {
					h = c
				}
				*(*int32)(unsafe.Add(a, uint32(e))) = h
				if c != c {
					continue
				}
				break
				break
			}
			i = 0
			Fn9345(m, e, -1, i)
			a = m.M
			j = *(*int32)(unsafe.Add(a, uint32(d)))
			if j&2147483647 == i {
			} else {
				k = j
				for {
					l = 0
					Fn9344(m, d, l, k, l)
					a = m.M
					n = *(*int32)(unsafe.Add(a, uint32(d)))
					if n&2147483647 != 0 {
						k = n
						continue
					}
					break
					break
				}
			}
		}
	}
	return
}
func Fn6199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if l2 != 19619644 {
		goto B
	}
	bG = Fn3257(m, l1, 16868423, 4)
	a = m.M
	b = bG
a:
	m.G0 = i + 32
	return b
B:
	if l2 == 19571608 {
		bH = Fn3257(m, l1, 16885560, 4)
		a = m.M
		b = bH
		goto a
	}
	if l2 == 19571624 {
		bI = Fn3257(m, l1, 16891595, 5)
		a = m.M
		b = bI
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if ab&268435456 != 0 {
		bJ = Fn6204(m, l0, l1, l2)
		a = m.M
		b = bJ
		goto a
	}
	if ab&16777216 == 0 {
		goto C
	}
	if o != 19610276 {
		goto D
	}
	if l2 != 0 {
		goto E
	}
	bK = Fn3257(m, l1, 16979853, 6)
	a = m.M
	v = bK
f:
	b = v
	goto a
C:
	if o == 19603868 {
		goto F
	}
	aj = 19603868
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
	bU = *(*int32)(unsafe.Add(a, _consts[6]))
	bV = Fn4454(m, bU, 16961682, i)
	a = m.M
	b = -1
	goto a
D:
	bO = *(*int32)(unsafe.Add(a, _consts[61]))
	f = m.T0[bO].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	if f != 0 {
		goto M
	}
	b = -1
	goto a
E:
	bL = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if bL == 19610276 {
		bM = Fn1829(m, l1, l2, 10, 0)
		a = m.M
		v = bM
		goto f
	}
	p = Fn2334(m, l2)
	a = m.M
	if p == 0 {
		v = -1
		goto f
	}
	bN = Fn3254(m, l1, p)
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
	Fn2323(m, p)
	a = m.M
n:
	v = bN
	goto f
M:
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ae != 19646544 {
		goto N
	}
	bP = Fn3254(m, l1, f)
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
	Fn2323(m, f)
	a = m.M
	b = j
	goto a
N:
	if ae == 19610276 {
		bQ = Fn1829(m, l1, f, 10, 0)
		a = m.M
		j = bQ
		goto g
	}
	q = Fn2333(m, f)
	a = m.M
	if q == 0 {
		j = -1
		goto g
	}
	bR = Fn3254(m, l1, q)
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
	Fn2323(m, q)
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
	ca = Fn4010(m, aI, 16798820)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[62]))
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	e = b6
	goto c
L:
	if base.F64_gt(aa, float64(0)) == 0 {
		goto U
	}
	ap = 16778485
	aq = Fn9540(m, ap)
	a = m.M
	if -1 < aq {
		goto V
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bX, 16876201)
	a = m.M
	as = bW
W:
	e = as
	goto c
U:
	if base.F64_lt(aa, float64(0)) == 0 {
		goto X
	}
	at = 16778484
	au = Fn9540(m, at)
	a = m.M
	if -1 < au {
		goto Y
	}
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, b0, 16876201)
	a = m.M
	aw = bZ
Z:
	e = aw
	goto c
V:
	ar = 0
	bY = Fn3308(m, ap, aq, 1, ar, ar)
	a = m.M
	as = bY
	goto W
X:
	ax = 16963684
	ay = Fn9540(m, ax)
	a = m.M
	if -1 < ay {
		goto aa
	}
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, b3, 16876201)
	a = m.M
	aA = b2
ab:
	e = aA
	goto c
Y:
	av = 0
	b1 = Fn3308(m, at, au, 1, av, av)
	a = m.M
	aw = b1
	goto Z
aa:
	az = 0
	b4 = Fn3308(m, ax, ay, 1, az, az)
	a = m.M
	aA = b4
	goto ab
T:
	aB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aB != 19646544 {
		goto ac
	}
	b7 = Fn3254(m, l1, e)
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
	Fn2323(m, e)
	a = m.M
	b = k
	goto a
ac:
	if aB == 19610276 {
		b8 = Fn1829(m, l1, e, 10, 0)
		a = m.M
		k = b8
		goto i
	}
	r = Fn2333(m, e)
	a = m.M
	if r == 0 {
		k = -1
		goto i
	}
	b9 = Fn3254(m, l1, r)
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
	Fn2323(m, r)
	a = m.M
q:
	k = b9
	goto i
O:
	if w == 19614240 {
		goto r
	}
	if aG&536870912 != 0 {
		goto r
	}
	aK = 19614240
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
	cd = Fn4010(m, aR, 16798820)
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
	cb = Fn6205(m, l0, l1, l2, l3, l4)
	a = m.M
	b = cb
	goto a
ag:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if cf != 19619644 {
		goto ai
	}
	c = 0
aj:
	co = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = Fn903(m, co, l2)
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
	cp = Fn4010(m, a4, 16798820)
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
	Fn2323(m, g)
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
	Fn2323(m, c)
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
	ce = Fn6206(m, l0, l1, l2, l3, l4)
	a = m.M
	b = ce
	goto a
ai:
	O = -1
	d = Fn1785(m, l2)
	a = m.M
	if d == 0 {
		b = O
		goto a
	}
	aT = l0 + 8
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	P = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if P == 19614240 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P+84)))
	if cg&536870912 != 0 {
		goto l
	}
	ch = Fn2866(m, P, 19614240)
	a = m.M
	if ch != 0 {
		goto l
	}
	Fn4503(m, 16937485, 5251)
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
	cj = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cj, 16926638)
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
	Fn2323(m, d)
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
	if R == 19614240 {
		goto as
	}
	cl = Fn2866(m, R, 19614240)
	a = m.M
	if cl == 0 {
		goto at
	}
as:
	cm = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, cm, 16789825)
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
	Fn2323(m, d)
	a = m.M
	b = T
	goto a
l:
	ci = Fn1989(m, aU, d)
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
	cn = Fn1946(m, aY, d, l2)
	a = m.M
	S = cn
	goto v
at:
	Fn4503(m, 16937485, 2799)
	a = m.M
	S = -1
	goto v
ak:
	cq = Fn6199(m, l0, l1, g, l3, l4)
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
	Fn2323(m, g)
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
	s = Fn3324(m, 16798770, bb)
	a = m.M
	if s == 0 {
		goto x
	}
	ct = Fn1241(m, l, s)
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
	Fn2323(m, s)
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
	Fn2323(m, x)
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
	Fn1187(m, h, l)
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
	Fn2323(m, y)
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
	Fn2323(m, h)
	a = m.M
	goto b
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cx = m.G0
	t = cx - 16
	m.G0 = t
	cy = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if cy != 19646544 {
		goto az
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bq != -1 {
		bz = bq
		goto z
	}
az:
	br = Fn2347(m, c)
	a = m.M
	if br != -1 {
		bz = br
		goto z
	}
	n = Fn4477(m)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bs = *(*int32)(unsafe.Add(a, _consts[8]))
	if cz == bs {
		goto aA
	}
	Fn4456(m, n)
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
	Fn2323(m, c)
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
	cD = Fn1970(m, bp, c, bz)
	a = m.M
	u = cD
	goto e
aA:
	bt = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	if bt != 19614240 {
		goto aD
	}
	bv = 17017318
	bw = bs
aE:
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	cC = Fn4454(m, bw, bv, t)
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
	Fn2323(m, n)
	a = m.M
	u = Z
	goto e
aD:
	cA = Fn2866(m, bt, 19614240)
	a = m.M
	if cA != 0 {
		goto aF
	}
	bu = 17017359
aG:
	cB = *(*int32)(unsafe.Add(a, _consts[8]))
	bv = bu
	bw = cB
	goto aE
aF:
	bu = 17017318
	goto aG
aB:
	bC = -1
	goto aC
}
func Fn6205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bQ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4466(m, ak, bQ, 16896653)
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
	Fn2323(m, b)
	a = m.M
q:
	bW = Fn3257(m, l1, 16943884, 2)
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
	if am == 19608672 {
		goto N
	}
	if am != 19637168 {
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
	v = Fn591(m, l2)
	a = m.M
	if v != 0 {
		goto P
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*int32)(unsafe.Add(a, _consts[8]))
	bS = Fn4473(m, ap, bR)
	a = m.M
	if bS == ao {
		o = ao
		goto d
	}
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, ap, bU, 16912374)
	a = m.M
	b = bT
	goto k
P:
	F = 0
	g = Fn1692(m, F)
	a = m.M
	if g == F {
		h = F
		goto f
	}
	G = Fn1709(m, g, v)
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
	Fn2323(m, v)
	a = m.M
	o = h
	goto d
r:
	Fn2323(m, av)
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
	if bX != 19619644 {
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
	b8 = Fn3247(m, l1, 1, w)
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
	if cc != 19619644 {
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
	if cF != 19646544 {
		goto ab
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bp != -1 {
		by = bp
		goto u
	}
ab:
	bq = Fn2347(m, c)
	a = m.M
	if bq != -1 {
		by = bq
		goto u
	}
	t = Fn4477(m)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(t+4)))
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	if cG == br {
		goto ac
	}
	Fn4456(m, t)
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
	Fn2323(m, c)
	a = m.M
l:
	cL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if cL == 19619644 {
		goto ad
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	P = *(*int32)(unsafe.Add(a, uint32(cM+Y<<3+-8)))
	bB = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if bB != 19646544 {
		goto ae
	}
	cN = Fn3254(m, l1, P)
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
	cS = Fn3247(m, l1, 1, E)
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
	Fn2323(m, b)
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
	Fn2323(m, k)
	a = m.M
	goto c
R:
	f = Fn1785(m, l2)
	a = m.M
	if f == 0 {
		goto c
	}
	aA = l0 + 8
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	S = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	if S == 19614240 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if bY&536870912 != 0 {
		goto n
	}
	bZ = Fn2866(m, S, 19614240)
	a = m.M
	if bZ != 0 {
		goto n
	}
	Fn4503(m, 16937485, 5251)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, b1, 16926638)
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
	if T == 19614240 {
		goto al
	}
	b3 = Fn2866(m, T, 19614240)
	a = m.M
	if b3 == 0 {
		goto am
	}
al:
	b4 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, b4, 16789825)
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
	b0 = Fn1989(m, aB, f)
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
	b5 = Fn1946(m, aD, f, l2)
	a = m.M
	U = b5
	goto x
am:
	Fn4503(m, 16937485, 2799)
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
	d = Fn3450(m, cg, ch)
	a = m.M
	if d == I {
		q = I
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i = Fn3450(m, ci, d)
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
	if aV != 19646544 {
		goto at
	}
	co = Fn3254(m, l1, J)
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
	Fn2323(m, i)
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
	Fn2323(m, d)
	a = m.M
	goto j
z:
	Fn2323(m, d)
	a = m.M
	X = 0
	goto as
ar:
	cj = Fn1701(m, l4, i)
	a = m.M
	if cj < 0 {
		goto av
	}
	ck = Fn1701(m, l4, d)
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
	Fn2323(m, i)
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
	if aV == 19610276 {
		cp = Fn1829(m, l1, J, 10, 0)
		a = m.M
		K = cp
		goto o
	}
	x = Fn2333(m, J)
	a = m.M
	if x == 0 {
		K = -1
		goto o
	}
	cq = Fn3254(m, l1, x)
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
	Fn2323(m, x)
	a = m.M
C:
	K = cq
	goto o
aw:
	Fn2323(m, e)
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
	if a2 != 19646544 {
		goto ay
	}
	cu = Fn3254(m, l1, y)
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
	cx = Fn6199(m, l0, l1, e, Y, l4)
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
	A = Fn3324(m, 16915751, n)
	a = m.M
	if A == 0 {
		goto E
	}
	cA = Fn1241(m, s, A)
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
	Fn2323(m, A)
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
	Fn2323(m, N)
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
	if a2 == 19610276 {
		cv = Fn1829(m, l1, y, 10, 0)
		a = m.M
		L = cv
		goto p
	}
	z = Fn2333(m, y)
	a = m.M
	if z == 0 {
		L = -1
		goto p
	}
	cw = Fn3254(m, l1, z)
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
	Fn2323(m, z)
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
	Fn2323(m, e)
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
	Fn1187(m, j, s)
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
	Fn2323(m, O)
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
	Fn2323(m, j)
	a = m.M
	goto a
u:
	cK = Fn1970(m, bo, c, by)
	a = m.M
	C = cK
	goto i
ac:
	bs = *(*int32)(unsafe.Add(a, uint32(bo+4)))
	if bs != 19614240 {
		goto aC
	}
	bu = 17017318
	bv = br
aD:
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = t
	cJ = Fn4454(m, bv, bu, B)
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
	Fn2323(m, t)
	a = m.M
	C = ad
	goto i
aC:
	cH = Fn2866(m, bs, 19614240)
	a = m.M
	if cH != 0 {
		goto aE
	}
	bt = 17017359
aF:
	cI = *(*int32)(unsafe.Add(a, _consts[8]))
	bu = bt
	bv = cI
	goto aD
aE:
	bt = 17017318
	goto aF
ae:
	if bB == 19610276 {
		cO = Fn1829(m, l1, P, 10, 0)
		a = m.M
		Q = cO
		goto m
	}
	D = Fn2333(m, P)
	a = m.M
	if D == 0 {
		Q = -1
		goto m
	}
	cP = Fn3254(m, l1, D)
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
	Fn2323(m, D)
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
func Fn6206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bn = Fn3257(m, l1, 16777607, 2)
	a = m.M
	i = bn
b:
	m.G0 = b + 16
	return i
I:
	bo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bo != 19619644 {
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
	by = Fn3247(m, l1, 1, q)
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
	if bC != 19619644 {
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
	if aq == 19611248 {
		goto m
	}
	if aq == 19614240 {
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
	bQ = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4466(m, as, bQ, 16896653)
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
	Fn4503(m, 16937432, 3235)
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
	Fn2323(m, c)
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
	Fn2323(m, j)
	a = m.M
	i = U
	goto b
V:
	ct = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ct, 16926638)
	a = m.M
	j = g
	goto c
J:
	g = Fn1785(m, l2)
	a = m.M
	if g == 0 {
		i = -1
		goto b
	}
	V = l0 + 8
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	C = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if C == 19614240 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(C+84)))
	if bp&536870912 != 0 {
		goto h
	}
	bq = Fn2866(m, C, 19614240)
	a = m.M
	if bq != 0 {
		goto h
	}
	Fn4503(m, 16937485, 5251)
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
	if D == 19614240 {
		goto Y
	}
	bt = Fn2866(m, D, 19614240)
	a = m.M
	if bt == 0 {
		goto Z
	}
Y:
	bu = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bu, 16789825)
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
	br = Fn1989(m, W, g)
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
	bv = Fn1946(m, Y, g, l2)
	a = m.M
	E = bv
	goto r
Z:
	Fn4503(m, 16937485, 2799)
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
	f = Fn3450(m, bG, bH)
	a = m.M
	if f == w {
		l = w
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	h = Fn3450(m, bI, f)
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
	Fn2323(m, h)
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
	Fn2323(m, f)
	a = m.M
	goto f
t:
	Fn2323(m, f)
	a = m.M
	I = 0
	goto af
ae:
	bJ = Fn1701(m, l4, h)
	a = m.M
	if bJ < 0 {
		goto ah
	}
	bK = Fn1701(m, l4, f)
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
	Fn2323(m, h)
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
	if cb != 19646544 {
		goto ai
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if a1 != -1 {
		ba = a1
		goto w
	}
ai:
	a2 = Fn2347(m, d)
	a = m.M
	if a2 != -1 {
		ba = a2
		goto w
	}
	o = Fn4477(m)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(o+4)))
	a3 = *(*int32)(unsafe.Add(a, _consts[8]))
	if cc == a3 {
		goto aj
	}
	Fn4456(m, o)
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
	Fn2323(m, d)
	a = m.M
j:
	ch = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ch == 19619644 {
		goto x
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ci&1 != 0 {
		goto x
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	A = *(*int32)(unsafe.Add(a, uint32(cj+x<<3+-8)))
	bd = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if bd != 19646544 {
		goto ak
	}
	ck = Fn3254(m, l1, A)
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
	cp = Fn3247(m, l1, 1, v)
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
	b5 = Fn1938(m, l2, b+4, b+12, b+8, aP)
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
	b8 = Fn6208(m, l0, l1, b+3, l2, b7, aT, x, l4, J)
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
	Fn2323(m, r)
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
	Fn2323(m, P)
	a = m.M
	goto a
n:
	c = av
	goto o
R:
	au = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if au == 19611248 {
		goto as
	}
	if au != 19614240 {
		goto at
	}
as:
	bR = Fn1995(m, l2)
	a = m.M
	c = bR
	goto o
at:
	bS = Fn610(m, l2, 19714744)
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
	Fn2323(m, c)
	a = m.M
B:
	if n != 0 {
		goto a
	}
	goto i
U:
	aw = 0
	y = Fn1720(m, c, aw, aw)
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
	Fn2323(m, y)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, b1, 16820548)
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
	Fn2323(m, e)
	a = m.M
	n = N
	goto e
az:
	n = aL
	goto e
ay:
	b2 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	b3 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aI = Fn6208(m, l0, l1, b+3, l2, b2, b3, x, l4, J)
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
	Fn2323(m, e)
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
	Fn2323(m, r)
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
	Fn2323(m, Q)
	a = m.M
F:
	b9 = Fn1938(m, l2, b+4, b+12, b+8, 0)
	a = m.M
	if b9 != 0 {
		goto ao
	}
	goto i
w:
	cg = Fn1970(m, a0, d, ba)
	a = m.M
	t = cg
	goto g
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if a4 != 19614240 {
		goto aA
	}
	a6 = 17017318
	a7 = a3
aB:
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	cf = Fn4454(m, a7, a6, s)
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
	Fn2323(m, o)
	a = m.M
	t = R
	goto g
aA:
	cd = Fn2866(m, a4, 19614240)
	a = m.M
	if cd != 0 {
		goto aC
	}
	a5 = 17017359
aD:
	ce = *(*int32)(unsafe.Add(a, _consts[8]))
	a6 = a5
	a7 = ce
	goto aB
aC:
	a5 = 17017318
	goto aD
y:
	i = -1
	goto b
ak:
	if bd == 19610276 {
		cl = Fn1829(m, l1, A, 10, 0)
		a = m.M
		B = cl
		goto k
	}
	u = Fn2333(m, A)
	a = m.M
	if u == 0 {
		B = -1
		goto k
	}
	cm = Fn3254(m, l1, u)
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
	Fn2323(m, u)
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
func Fn6208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	if bb == 19619644 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l7+12)))
	n = *(*int32)(unsafe.Add(a, uint32(bc+l6<<3)))
	ad = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ad != 19646544 {
		goto t
	}
	bd = Fn3254(m, l1, n)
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
	Fn2323(m, b)
	a = m.M
	c = A
a:
	m.G0 = d + 48
	return c
r:
	if l == 19603868 {
		goto u
	}
	H = 19603868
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
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	aO = Fn4454(m, aN, 16961682, d)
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
	Z = 16963684
	aa = Fn9540(m, Z)
	a = m.M
	if -1 < aa {
		goto C
	}
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a7, 16876201)
	a = m.M
	ac = a6
D:
	f = ac
	goto d
y:
	aX = base.B2i32(l4 == 19619644)
	if l4 == 19619644 {
		goto k
	}
	if l4 == 19571608 {
		goto k
	}
	if l4 != 19571624 {
		goto E
	}
k:
	if l4 == 19571608 {
		goto F
	}
	W = 46504
G:
	if l4 == 19619644 {
		goto H
	}
	X = W
I:
	z = 19665168 + X
	if l4 == 19571624 {
		b = z
		goto c
	}
	if l4 == 19619644 {
		b = z
		goto c
	}
	if l4 == 19571608 {
		b = z
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aY, 16784547)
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
	aV = *(*int32)(unsafe.Add(a, _consts[62]))
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	f = aW
	goto d
A:
	if base.F64_gt(F, float64(0)) == 0 {
		goto M
	}
	O = 16778485
	P = Fn9540(m, O)
	a = m.M
	if -1 < P {
		goto N
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aQ, 16876201)
	a = m.M
	R = aP
O:
	f = R
	goto d
M:
	if base.F64_lt(F, float64(0)) == 0 {
		goto B
	}
	S = 16778484
	T = Fn9540(m, S)
	a = m.M
	if -1 < T {
		goto P
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aT, 16876201)
	a = m.M
	V = aS
Q:
	f = V
	goto d
N:
	Q = 0
	aR = Fn3308(m, O, P, 1, Q, Q)
	a = m.M
	R = aR
	goto O
P:
	U = 0
	aU = Fn3308(m, S, T, 1, U, U)
	a = m.M
	V = aU
	goto Q
E:
	Y = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y+87))))
	if aZ&1 == 0 {
		goto R
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[61]))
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
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	a5 = Fn4454(m, a4, 16831076, d+32)
	a = m.M
	c = -1
	goto a
C:
	ab = 0
	a8 = Fn3308(m, Z, aa, 1, ab, ab)
	a = m.M
	ac = a8
	goto D
e:
	bj = Fn6204(m, l0, l1, b)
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
	Fn2323(m, b)
	a = m.M
l:
	ap = -1
	if bj < 0 {
		c = ap
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aq = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aq != 19646544 {
		goto S
	}
	bk = Fn3254(m, l1, q)
	a = m.M
	r = bk
h:
	if r < 0 {
		c = ap
		goto a
	}
	at = -1
	bn = Fn6199(m, l0, l1, l5, l6, l7)
	a = m.M
	if bn <= at {
		goto T
	}
	c = 0
	goto a
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l8+4)))
	if ai != 19646544 {
		goto U
	}
	bg = Fn3254(m, l1, l8)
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
	Fn2323(m, b)
	a = m.M
	c = B
	goto a
t:
	if ad == 19610276 {
		be = Fn1829(m, l1, n, 10, 0)
		a = m.M
		o = be
		goto f
	}
	h = Fn2333(m, n)
	a = m.M
	if h == 0 {
		o = -1
		goto f
	}
	bf = Fn3254(m, l1, h)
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
	Fn2323(m, h)
	a = m.M
m:
	o = bf
	goto f
U:
	if ai == 19610276 {
		bh = Fn1829(m, l1, l8, 10, 0)
		a = m.M
		p = bh
		goto i
	}
	i = Fn2333(m, l8)
	a = m.M
	if i == 0 {
		p = -1
		goto i
	}
	bi = Fn3254(m, l1, i)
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
	Fn2323(m, i)
	a = m.M
n:
	p = bi
	goto i
S:
	if aq == 19610276 {
		bl = Fn1829(m, l1, q, 10, 0)
		a = m.M
		r = bl
		goto h
	}
	j = Fn2333(m, q)
	a = m.M
	if j == 0 {
		r = -1
		goto h
	}
	bm = Fn3254(m, l1, j)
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
	Fn2323(m, j)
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
	k = Fn3324(m, 16960675, av)
	a = m.M
	if k == 0 {
		goto p
	}
	bq = Fn1241(m, g, k)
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
	Fn2323(m, k)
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
	Fn2323(m, s)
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
	Fn1187(m, e, g)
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
	Fn2323(m, t)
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
	Fn2323(m, e)
	a = m.M
	goto b
}
func Fn8296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, da, I, db, a6, aw, a7, a8, a9, ax, ba, dc, bb, ay, x int32
	var bc, P, k, az, aA, Q, dd, bd, y, de, be, bf, bg, bh, aB, bi int32
	var df, bj, bk, bl, bm, bn, dg, aC, ae, dh, aD, J, aE, di, bo, dj int32
	var bp, bq, dk, af, aF, br, dl, bs, bt, bu, z, h, bv, bw, e, l int32
	var r, dm, dn, do, dp, dq, dr, ds, dt, du, bx, dv, dw, dx, by, dy int32
	var dz, bz, s, bA, bB, bC, K, dA, aG, ag, bD, bE, bF, bG, bH, dB int32
	var bI, aH, A, bJ, R, n, aI, aJ, S, dC, bK, B, dD, bL, bM, bN int32
	var bO, bP, aK, bQ, dE, bR, bS, bT, bU, bV, dF, aL, ah, dG, aM, L int32
	var aN, dH, bW, dI, bX, bY, aO, dJ, ai, aP, bZ, dK, b0, b1, b2, C int32
	var i, b3, b4, f, o, t, dL, dM, dN, dO, dP, dQ, dR, dS, dT, b5 int32
	var dU, dV, dW, b6, dX, dY, b7, u, b8, b9, ca, aj, dZ, aQ, ak, cb int32
	var cc, cd, ce, d0, cf, aR, N, cg, T, q, ch, aS, U, d1, ci, D int32
	var d2, cj, ck, cl, cm, cn, co, cp, cq, d3, aT, al, d4, aU, O, aV int32
	var d5, cr, d6, cs, ct, cu, d7, am, aW, cv, d8, cw, cx, cy, E, j int32
	var cz, cA, g, p, v, d9, ea, eb, ec, ed, ee, ef, eg, eh, cB, ei int32
	var ej, ek, cC, el, em, cD, w, cE, cF, cG, cH, en, aX, an, eo, F int32
	var ao, ep, eq, cI, cJ, cK, cL, cM, cN, cO, er, ap, aY, cP, V, W int32
	var cQ, es, et, X, aZ, cR, eu, a0, aq, ev, G, ar, ew, ex, cS, cT int32
	var cU, cV, cW, cX, cY, ey, as, a1, cZ, Y, Z, c0, ez, eA, aa, a2 int32
	var c1, eB, a3, at, eC, H, au, eD, eE, c2, c3, c4, c5, c6, c7, eF int32
	var av, a4, c8, ab, ac, c9, eG, eH, ad, a5, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	da = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	switch da + -1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
	aj = 0
	if uint32(c) < uint32(d) {
		b = aj
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dZ != 14 {
		V = l1
		W = c
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ak == 0 {
		goto T
	}
	if uint32((c-d)>>2) < uint32(ak) {
		b = aj
		goto a
	}
T:
	cb = c + (1-ak)<<2
	if uint32(d) < uint32(cb) {
		goto U
	}
	cc = d
V:
	if 1 < uint32(ak) {
		goto W
	}
	cd = c
X:
	if aQ&1 == 0 {
		goto Y
	}
	ce = l1 + 4
	d0 = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = 2
	aR = ce + d0<<(uint(cf)%32)
	N = l1 + 28
	cg = aQ & cf
	T = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if q != 1 {
		goto Z
	}
	ch = *(*int32)(unsafe.Add(a, uint32(N)))
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = aS
	if uint32(c) <= uint32(d) {
		b = aS
		goto a
	}
	if cg == 0 {
		goto aa
	}
	U = d
ab:
	d1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if d1 == ch {
		goto ac
	}
	ci = U + 4
	if uint32(ci) < uint32(c) {
		U = ci
		goto ab
	}
	b = aS
a:
	return b
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	c9 = Fn8289(m, l0, ab, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	if c9 != 0 {
		b = c9
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eG != 6 {
		goto ad
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	switch eH {
	case 0, 2:
		goto ae
	default:
	}
ad:
	if uint32(d) < uint32(ac) {
		goto af
	}
	return 0
j:
	ab = c8
	ac = a9
	goto i
ag:
	c1 = d
ah:
	eB = *(*int32)(unsafe.Add(a, uint32(x)))
	a3 = c1
ai:
	at = a3 + 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if eC == eB&255 {
		goto aj
	}
	if uint32(at) < uint32(c) {
		a3 = at
		goto ai
	}
	b = 0
	goto a
k:
	c8 = bs
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	c0 = Fn8290(m, l0, Y, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	if c0 != 0 {
		b = c0
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ez != 6 {
		goto ak
	}
	eA = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	switch eA {
	case 0, 2:
		goto al
	default:
	}
ak:
	if uint32(d) < uint32(Z) {
		goto am
	}
	return 0
m:
	Y = cZ
	Z = bG
	goto l
an:
	cR = d
ao:
	eu = *(*int32)(unsafe.Add(a, uint32(A)))
	a0 = cR
ap:
	aq = a0 + 2
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	if ev == eu&65535 {
		goto aq
	}
	if uint32(aq) < uint32(c) {
		a0 = aq
		goto ap
	}
	b = 0
	goto a
n:
	cZ = b0
	goto m
S:
	K = 0
	if uint32(c) < uint32(d) {
		b = K
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dA != 14 {
		Y = l1
		Z = c
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if ag == 0 {
		goto ar
	}
	if uint32((c-d)>>1) < uint32(ag) {
		b = K
		goto a
	}
ar:
	bD = 1
	bE = c + (bD-ag)<<(uint(bD)%32)
	if uint32(d) < uint32(bE) {
		goto as
	}
	bF = d
at:
	if 1 < uint32(ag) {
		goto au
	}
	bG = c
av:
	if aG&1 == 0 {
		goto aw
	}
	bH = l1 + 4
	dB = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = 2
	aH = bH + dB<<(uint(bI)%32)
	A = l1 + 28
	bJ = aG & bI
	R = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if n != 1 {
		goto ax
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 65535 < uint32(aI) {
		b = K
		goto a
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = aJ
	if uint32(c) <= uint32(d) {
		b = aJ
		goto a
	}
	if bJ == 0 {
		goto ay
	}
	S = d
az:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if dC == aI&65535 {
		goto aA
	}
	bK = S + 2
	if uint32(bK) < uint32(c) {
		S = bK
		goto az
	}
	b = aJ
	goto a
R:
	I = 0
	if uint32(c) < uint32(d) {
		b = I
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	if db != 14 {
		ab = l1
		ac = c
		goto i
	}
	a6 = c - d
	aw = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if uint32(a6) < uint32(aw) {
		b = I
		goto a
	}
	a7 = c - aw + 1
	if uint32(d) < uint32(a7) {
		goto aB
	}
	a8 = d
aC:
	if 1 < uint32(aw) {
		goto aD
	}
	a9 = c
aE:
	ax = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ax&1 == 0 {
		goto aF
	}
	ba = l1 + 4
	dc = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = 2
	ay = ba + dc<<(uint(bb)%32)
	x = l1 + 28
	bc = ax & bb
	P = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	k = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if k != 1 {
		goto aG
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 255 < uint32(az) {
		b = I
		goto a
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = aA
	if uint32(c) <= uint32(d) {
		b = aA
		goto a
	}
	if bc == 0 {
		goto aH
	}
	Q = d
aI:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dd == az&255 {
		goto aJ
	}
	bd = Q + 1
	if bd != c {
		Q = bd
		goto aI
	}
	b = aA
	goto a
aB:
	a8 = a7
	goto aC
aD:
	a9 = a8
	goto aE
aF:
	br = l1 + 4
	dl = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = br + dl<<2
	bt = l1 + 20
	if bt == 0 {
		goto k
	}
	if ax&4 == 0 {
		goto k
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = bu
	if uint32(c) <= uint32(d) {
		b = bu
		goto a
	}
	z = d
o:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bv = 1
	bw = bv << (uint(h) % 32)
	e = bt
	l = bv
b:
	r = e + 4
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	switch dm {
	case 0:
		goto aK
	default:
		bz = 0
	case 8:
		goto aL
	case 9:
		goto aM
	case 10:
		goto aN
	case 16:
		goto aO
	case 21:
		goto aP
	case 22:
		goto aQ
	case 42:
		goto aR
	}
aS:
	s = bz
c:
	if s != 0 {
		goto aT
	}
	bA = z + 1
	if uint32(bA) < uint32(c) {
		z = bA
		goto o
	}
	b = 0
	goto a
aG:
	if 2 <= k {
		goto aU
	}
	c8 = ay
	goto j
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q + P
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Q
	return 1
aH:
	y = d
p:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if de == az&255 {
		goto aV
	}
	be = y + 1
	if uint32(be) < uint32(c) {
		y = be
		goto p
	}
	b = 0
	goto a
aV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + P
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	bf = Fn8289(m, l0, ay+P<<3, 0)
	a = m.M
	if bf != 0 {
		b = bf
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	bg = y + 1
	if uint32(bg) < uint32(c) {
		y = bg
		goto p
	}
	b = 0
	goto a
aU:
	if a6 < k {
		b = I
		goto a
	}
	bh = x + k<<2 + -4
	aB = x
	bi = k
aW:
	df = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 256 <= uint32(df) {
		b = I
		goto a
	}
	bj = bi + -1
	if bj != 0 {
		aB = aB + 4
		bi = bj
		goto aW
	}
	if uint32(c) <= uint32(d) {
		b = I
		goto a
	}
	bk = 1
	bl = bk - k
	bm = P - k + bk
	if bc == 0 {
		goto ag
	}
	bn = d
aX:
	dg = *(*int32)(unsafe.Add(a, uint32(x)))
	aC = bn
aY:
	ae = aC + 1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if dh == dg&255 {
		goto aZ
	}
	if uint32(ae) < uint32(c) {
		aC = ae
		goto aY
	}
	b = 0
	goto a
aZ:
	aD = 0
	if uint32(c) <= uint32(ae) {
		b = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	J = ae
	aE = 1
a0:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bo = aE << 2
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(x+bo))))
	if di != dj {
		goto a1
	}
	bp = aE + 1
	if bp == k {
		goto a2
	}
	bq = J + 1
	if uint32(bq) < uint32(c) {
		af = bq
		aF = bp
		goto q
	}
	b = aD
	goto a
a3:
	if uint32(af) < uint32(c) {
		bn = af
		goto aX
	}
	b = aD
	goto a
q:
	if aF != 0 {
		J = af
		aE = aF
		goto a0
	}
	goto a3
a1:
	dk = *(*int32)(unsafe.Add(a, uint32(bh+bo)))
	af = J
	aF = dk
	goto q
a2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + bm
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = J + bl
	return 1
aT:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z
	bB = Fn8289(m, l0, bs, 0)
	a = m.M
	if bB != 0 {
		b = bB
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	bC = z + 1
	if uint32(bC) < uint32(c) {
		z = bC
		goto o
	}
	b = 0
	goto a
aK:
	bz = base.B2i32(l == 0)
	goto aS
aN:
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 65535 < uint32(h) {
		goto r
	}
	by = 8
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(e+int32(uint32(h)>>8)+by))))
	dz = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(dy<<(uint(by)%32)|h&224)>>3)+264)))
	if dz&bw == 0 {
		goto r
	}
	s = l
	goto c
aP:
	e = r
	l = l ^ 1
	goto b
aR:
	dt = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(h) < uint32(dt) {
		goto s
	}
	du = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(du) < uint32(h) {
		goto s
	}
	s = l
	goto c
aQ:
	dr = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(h) < uint32(dr) {
		goto t
	}
	ds = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if uint32(ds) < uint32(h) {
		goto t
	}
	s = l
	goto c
aM:
	if 255 < uint32(h) {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(r+int32(uint32(h)>>5)<<2)))
	if dq&bw == 0 {
		goto u
	}
	s = l
	goto c
aL:
	do = *(*int32)(unsafe.Add(a, uint32(r)))
	dp = Fn8308(m, do, h)
	a = m.M
	if dp == 0 {
		goto a4
	}
	s = l
	goto c
aO:
	dn = *(*int32)(unsafe.Add(a, uint32(r)))
	if h == dn {
		s = l
		goto c
	}
	e = e + 8
	goto b
a4:
	e = e + 8
	goto b
u:
	e = e + 36
	goto b
t:
	e = e + 12
	goto b
s:
	bx = Fn3281(m, h)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(bx) < uint32(dv) {
		goto a5
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(uint32(dw) < uint32(bx)) {
		s = l
		goto c
	}
a5:
	e = e + 12
	goto b
r:
	e = e + dx<<5 + 264
	goto b
as:
	bF = bE
	goto at
au:
	bG = bF
	goto av
aw:
	bZ = l1 + 4
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = bZ + dK<<2
	b1 = l1 + 20
	if b1 == 0 {
		goto n
	}
	if aG&4 == 0 {
		goto n
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = b2
	if uint32(c) <= uint32(d) {
		b = b2
		goto a
	}
	C = d
v:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	b3 = 1
	b4 = b3 << (uint(i) % 32)
	f = b1
	o = b3
d:
	t = f + 4
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	switch dL {
	case 0:
		goto a6
	default:
		b7 = 0
	case 8:
		goto a7
	case 9:
		goto a8
	case 10:
		goto a9
	case 16:
		goto ba
	case 21:
		goto bb
	case 22:
		goto bc
	case 42:
		goto bd
	}
be:
	u = b7
e:
	if u != 0 {
		goto bf
	}
	b8 = C + 2
	if uint32(b8) < uint32(c) {
		C = b8
		goto v
	}
	b = 0
	goto a
ax:
	if 2 <= n {
		goto bg
	}
	cZ = aH
	goto m
aA:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = S
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = S + R<<(uint(bO)%32)
	return bO
ay:
	B = d
w:
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if dD == aI&65535 {
		goto bh
	}
	bL = B + 2
	if uint32(bL) < uint32(c) {
		B = bL
		goto w
	}
	b = 0
	goto a
bh:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = B + R<<1
	bM = Fn8290(m, l0, aH+R<<3, 0)
	a = m.M
	if bM != 0 {
		b = bM
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	bN = B + 2
	if uint32(bN) < uint32(c) {
		B = bN
		goto w
	}
	b = 0
	goto a
bg:
	if (c-d)>>1 < n {
		b = K
		goto a
	}
	bP = A + n<<2 + -4
	aK = A
	bQ = n
bi:
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 65536 <= uint32(dE) {
		b = K
		goto a
	}
	bR = bQ + -1
	if bR != 0 {
		aK = aK + 4
		bQ = bR
		goto bi
	}
	if uint32(c) <= uint32(d) {
		b = K
		goto a
	}
	bS = 1
	bT = bS - n
	bU = R - n + bS
	if bJ == 0 {
		goto an
	}
	bV = d
bj:
	dF = *(*int32)(unsafe.Add(a, uint32(A)))
	aL = bV
bk:
	ah = aL + 2
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if dG == dF&65535 {
		goto bl
	}
	if uint32(ah) < uint32(c) {
		aL = ah
		goto bk
	}
	b = 0
	goto a
bl:
	aM = 0
	if uint32(c) <= uint32(ah) {
		b = aM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	L = ah
	aN = 1
bm:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	bW = aN << 2
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(A+bW))))
	if dH != dI {
		goto bn
	}
	bX = aN + 1
	if bX == n {
		goto bo
	}
	bY = L + 2
	if uint32(bY) < uint32(c) {
		ai = bY
		aP = bX
		goto x
	}
	b = aM
	goto a
bp:
	if uint32(ai) < uint32(c) {
		bV = ai
		goto bj
	}
	b = aM
	goto a
x:
	if aP != 0 {
		L = ai
		aN = aP
		goto bm
	}
	goto bp
bn:
	dJ = *(*int32)(unsafe.Add(a, uint32(bP+bW)))
	ai = L
	aP = dJ
	goto x
bo:
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + bU<<(uint(aO)%32)
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + bT<<(uint(aO)%32)
	return aO
bf:
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C
	b9 = Fn8290(m, l0, b0, 0)
	a = m.M
	if b9 != 0 {
		b = b9
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	ca = C + 2
	if uint32(ca) < uint32(c) {
		C = ca
		goto v
	}
	b = 0
	goto a
a6:
	b7 = base.B2i32(o == 0)
	goto be
a9:
	dW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 65535 < uint32(i) {
		goto y
	}
	b6 = 8
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(i)>>8)+b6))))
	dY = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(dX<<(uint(b6)%32)|i&224)>>3)+264)))
	if dY&b4 == 0 {
		goto y
	}
	u = o
	goto e
bb:
	f = t
	o = o ^ 1
	goto d
bd:
	dS = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(i) < uint32(dS) {
		goto z
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if uint32(dT) < uint32(i) {
		goto z
	}
	u = o
	goto e
bc:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(i) < uint32(dQ) {
		goto A
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if uint32(dR) < uint32(i) {
		goto A
	}
	u = o
	goto e
a8:
	if 255 < uint32(i) {
		goto B
	}
	dP = *(*int32)(unsafe.Add(a, uint32(t+int32(uint32(i)>>5)<<2)))
	if dP&b4 == 0 {
		goto B
	}
	u = o
	goto e
a7:
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	dO = Fn8308(m, dN, i)
	a = m.M
	if dO == 0 {
		goto bq
	}
	u = o
	goto e
ba:
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if i == dM {
		u = o
		goto e
	}
	f = f + 8
	goto d
bq:
	f = f + 8
	goto d
B:
	f = f + 36
	goto d
A:
	f = f + 12
	goto d
z:
	b5 = Fn3281(m, i)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(b5) < uint32(dU) {
		goto br
	}
	dV = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(uint32(dV) < uint32(b5)) {
		u = o
		goto e
	}
br:
	f = f + 12
	goto d
y:
	f = f + dW<<5 + 264
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	cQ = Fn8291(m, l0, V, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	if cQ != 0 {
		b = cQ
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(V)))
	if es != 6 {
		goto bs
	}
	et = *(*int32)(unsafe.Add(a, uint32(V+4)))
	switch et {
	case 0, 2:
		goto bt
	default:
	}
bs:
	if uint32(d) < uint32(W) {
		goto bu
	}
	return 0
U:
	cc = cb
	goto V
W:
	cd = cc
	goto X
C:
	V = cP
	W = cd
	goto h
bv:
	cH = d
bw:
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	aX = cH
bx:
	an = aX + 4
	eo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if eo == en {
		goto by
	}
	if uint32(an) < uint32(c) {
		aX = an
		goto bx
	}
	b = 0
	goto a
Y:
	cv = l1 + 4
	d8 = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = cv + d8<<2
	cx = l1 + 20
	if cx == 0 {
		goto D
	}
	if aQ&4 == 0 {
		goto D
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = cy
	if uint32(c) <= uint32(d) {
		b = cy
		goto a
	}
	E = d
E:
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	cz = 1
	cA = cz << (uint(j) % 32)
	g = cx
	p = cz
f:
	v = g + 4
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	switch d9 {
	case 0:
		goto bz
	default:
		cD = 0
	case 8:
		goto bA
	case 9:
		goto bB
	case 10:
		goto bC
	case 16:
		goto bD
	case 21:
		goto bE
	case 22:
		goto bF
	case 42:
		goto bG
	}
bH:
	w = cD
g:
	if w != 0 {
		goto bI
	}
	cE = E + 4
	if uint32(cE) < uint32(c) {
		E = cE
		goto E
	}
	b = 0
	goto a
Z:
	if 2 <= q {
		goto bJ
	}
	cP = aR
	goto C
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + T<<2
	return 1
aa:
	D = d
F:
	d2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if d2 == ch {
		goto bK
	}
	cj = D + 4
	if uint32(cj) < uint32(c) {
		D = cj
		goto F
	}
	b = 0
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = D + T<<2
	ck = Fn8291(m, l0, aR+T<<3, 0)
	a = m.M
	if ck != 0 {
		b = ck
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	cl = D + 4
	if uint32(cl) < uint32(c) {
		D = cl
		goto F
	}
	b = 0
	goto a
bJ:
	if uint32(c) <= uint32(d) {
		b = aj
		goto a
	}
	if (c-d)>>2 < q {
		b = aj
		goto a
	}
	cm = N + q<<2 + -4
	cn = 1
	co = cn - q
	cp = T - q + cn
	if cg == 0 {
		goto bv
	}
	cq = d
bL:
	d3 = *(*int32)(unsafe.Add(a, uint32(N)))
	aT = cq
bM:
	al = aT + 4
	d4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if d4 == d3 {
		goto bN
	}
	if uint32(al) < uint32(c) {
		aT = al
		goto bM
	}
	b = 0
	goto a
bN:
	aU = 0
	if uint32(c) <= uint32(al) {
		b = aU
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	O = al
	aV = 1
bO:
	d5 = *(*int32)(unsafe.Add(a, uint32(O)))
	cr = aV << 2
	d6 = *(*int32)(unsafe.Add(a, uint32(N+cr)))
	if d5 != d6 {
		goto bP
	}
	cs = aV + 1
	if cs == q {
		goto bQ
	}
	ct = O + 4
	if uint32(ct) < uint32(c) {
		am = ct
		aW = cs
		goto G
	}
	b = aU
	goto a
bR:
	if uint32(am) < uint32(c) {
		cq = am
		goto bL
	}
	b = aU
	goto a
G:
	if aW != 0 {
		O = am
		aV = aW
		goto bO
	}
	goto bR
bP:
	d7 = *(*int32)(unsafe.Add(a, uint32(cm+cr)))
	am = O
	aW = d7
	goto G
bQ:
	cu = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = O + cp<<(uint(cu)%32)
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = O + co<<(uint(cu)%32)
	return 1
D:
	cP = cw
	goto C
bI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	cF = Fn8291(m, l0, cw, 0)
	a = m.M
	if cF != 0 {
		b = cF
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	cG = E + 4
	if uint32(cG) < uint32(c) {
		E = cG
		goto E
	}
	b = 0
	goto a
bz:
	cD = base.B2i32(p == 0)
	goto bH
bC:
	ek = *(*int32)(unsafe.Add(a, uint32(v)))
	if 65535 < uint32(j) {
		goto H
	}
	cC = 8
	el = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(j)>>8)+cC))))
	em = *(*int32)(unsafe.Add(a, uint32(g+int32(uint32(el<<(uint(cC)%32)|j&224)>>3)+264)))
	if em&cA == 0 {
		goto H
	}
	w = p
	goto g
bE:
	g = v
	p = p ^ 1
	goto f
bG:
	eg = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(j) < uint32(eg) {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if uint32(eh) < uint32(j) {
		goto I
	}
	w = p
	goto g
bF:
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(j) < uint32(ee) {
		goto J
	}
	ef = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if uint32(ef) < uint32(j) {
		goto J
	}
	w = p
	goto g
bB:
	if 255 < uint32(j) {
		goto K
	}
	ed = *(*int32)(unsafe.Add(a, uint32(v+int32(uint32(j)>>5)<<2)))
	if ed&cA == 0 {
		goto K
	}
	w = p
	goto g
bA:
	eb = *(*int32)(unsafe.Add(a, uint32(v)))
	ec = Fn8308(m, eb, j)
	a = m.M
	if ec == 0 {
		goto bS
	}
	w = p
	goto g
bD:
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	if j == ea {
		w = p
		goto g
	}
	g = g + 8
	goto f
bS:
	g = g + 8
	goto f
K:
	g = g + 36
	goto f
J:
	g = g + 12
	goto f
I:
	cB = Fn3281(m, j)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(cB) < uint32(ei) {
		goto bT
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if !(uint32(ej) < uint32(cB)) {
		w = p
		goto g
	}
bT:
	g = g + 12
	goto f
H:
	g = g + ek<<5 + 264
	goto f
by:
	if !(uint32(an) < uint32(c)) {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	F = an
	ao = 1
bU:
	ep = *(*int32)(unsafe.Add(a, uint32(F)))
	eq = *(*int32)(unsafe.Add(a, uint32(N+ao<<2)))
	if ep != eq {
		cN = F
		cO = ao
		goto L
	}
	cI = ao + 1
	if cI == q {
		goto bV
	}
	cJ = F + 4
	if uint32(cJ) < uint32(c) {
		ap = cJ
		aY = cI
		goto M
	}
	return 0
bW:
	if uint32(ap) < uint32(c) {
		cH = ap
		goto bw
	}
	b = 0
	goto a
M:
	if aY != 0 {
		F = ap
		ao = aY
		goto bU
	}
	goto bW
L:
	er = *(*int32)(unsafe.Add(a, uint32(cm+cO<<2)))
	ap = cN
	aY = er
	goto M
bV:
	cK = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + cp<<(uint(cK)%32)
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + co<<(uint(cK)%32)
	cL = Fn8291(m, l0, aR+T<<3, 0)
	a = m.M
	if cL != 0 {
		b = cL
		goto a
	}
	cM = F + 4
	if !(uint32(cM) < uint32(c)) {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	cN = cM
	cO = q
	goto L
bt:
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = W
	return 0
bu:
	X = d + 4
bX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X
	aZ = Fn8291(m, l0, V, 0)
	a = m.M
	if aZ != 0 {
		b = aZ
		goto a
	}
	if uint32(X) < uint32(W) {
		X = X + 4
		goto bX
	}
	b = aZ
	goto a
aq:
	if !(uint32(aq) < uint32(c)) {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	G = aq
	ar = 1
bY:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(A+ar<<2))))
	if ew != ex {
		cX = G
		cY = ar
		goto N
	}
	cS = ar + 1
	if cS == n {
		goto bZ
	}
	cT = G + 2
	if uint32(cT) < uint32(c) {
		as = cT
		a1 = cS
		goto O
	}
	return 0
b0:
	if uint32(as) < uint32(c) {
		cR = as
		goto ao
	}
	b = 0
	goto a
O:
	if a1 != 0 {
		G = as
		ar = a1
		goto bY
	}
	goto b0
N:
	ey = *(*int32)(unsafe.Add(a, uint32(bP+cY<<2)))
	as = cX
	a1 = ey
	goto O
bZ:
	cU = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + bU<<(uint(cU)%32)
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + bT<<(uint(cU)%32)
	cV = Fn8290(m, l0, aH+R<<3, 0)
	a = m.M
	if cV != 0 {
		b = cV
		goto a
	}
	cW = G + 2
	if !(uint32(cW) < uint32(c)) {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	cX = cW
	cY = n
	goto N
al:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Z
	return 0
am:
	aa = d + 2
b1:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aa
	a2 = Fn8290(m, l0, Y, 0)
	a = m.M
	if a2 != 0 {
		b = a2
		goto a
	}
	if uint32(aa) < uint32(Z) {
		aa = aa + 2
		goto b1
	}
	b = a2
	goto a
aj:
	if !(uint32(at) < uint32(c)) {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = 0
	H = at
	au = 1
b2:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(x+au<<2))))
	if eD != eE {
		c6 = H
		c7 = au
		goto P
	}
	c2 = au + 1
	if c2 == k {
		goto b3
	}
	c3 = H + 1
	if uint32(c3) < uint32(c) {
		av = c3
		a4 = c2
		goto Q
	}
	return 0
b4:
	if uint32(av) < uint32(c) {
		c1 = av
		goto ah
	}
	b = 0
	goto a
Q:
	if a4 != 0 {
		H = av
		au = a4
		goto b2
	}
	goto b4
P:
	eF = *(*int32)(unsafe.Add(a, uint32(bh+c7<<2)))
	av = c6
	a4 = eF
	goto Q
b3:
	*(*int32)(unsafe.Add(a, uint32(l0))) = H + bm
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + bl
	c4 = Fn8289(m, l0, ay+P<<3, 0)
	a = m.M
	if c4 != 0 {
		b = c4
		goto a
	}
	c5 = H + 1
	if !(uint32(c5) < uint32(c)) {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	c6 = c5
	c7 = k
	goto P
ae:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ac
	return 0
af:
	ad = d + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	*(*int64)(unsafe.Add(a, uint32(l0+92))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
	a5 = Fn8289(m, l0, ab, 0)
	a = m.M
	if a5 != 0 {
		b = a5
		goto a
	}
	if uint32(ad) < uint32(ac) {
		ad = ad + 1
		goto b5
	}
	b = a5
	goto a
}
func Fn8711(m *base.Module, l0 int32, l1 int32) int32 {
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
	eb = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eb
	return -2
a:
	return k
l:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ec == 0 {
		ed = *(*int32)(unsafe.Add(a, _consts[64]))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ed
		return -5
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ee == 0 {
		goto N
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if aU != 16 {
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	ef = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(aV+ef))) = uint8(eg)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX + aW
	eh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(aX+eh))) = uint8(ei)
	aY = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint16(aY)
	a0 = aY
P:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a0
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
	ex = *(*int32)(unsafe.Add(a, _consts[64]))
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
	ev = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ev
	return -5
O:
	if aU < 8 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ + 1
	ej = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(aZ+ej))) = uint8(ek)
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = uint16(el)
	em = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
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
	ix = Fn8713(m, c, v)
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
	Fn8730(m, A)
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
	il = Fn8702(m, aF, aF, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = il
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn8730(m, B)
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
	hF = Fn8702(m, hD, hE+U, ae-U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hF
u:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if cN != 16 {
		goto as
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cO + cP
	hG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(cO+hG))) = uint8(hH)
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cQ + cP
	hI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(cQ+hI))) = uint8(hJ)
	cR = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))) = uint16(cR)
	cT = cR
at:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = cT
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
	h3 = Fn8702(m, h1, h2+V, c2-V)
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
	g9 = Fn8702(m, g7, g8+S, ad-S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g9
x:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	if cw != 16 {
		goto aB
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cy = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cx + cy
	ha = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(cx+ha))) = uint8(hb)
	cz = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cz + cy
	hc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(cz+hc))) = uint8(hd)
	cA = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = uint16(cA)
	cC = cA
aC:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = cC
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
	hx = Fn8702(m, hv, hw+T, cL-T)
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
	f9 = Fn8702(m, f7, f8+G, ax-G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f9
B:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ga + ab
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	if b5 != 16 {
		goto aK
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b6 + b7
	gb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(b6+gb))) = uint8(gc)
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b8 + b7
	gd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(b8+gd))) = uint8(ge)
	b9 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = uint16(b9)
	cb = b9
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = cb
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
	gA = Fn8702(m, gy, gz, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = gA
D:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gB + Q
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if ch != 16 {
		goto aT
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ci + cj
	gC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(ci+gC))) = uint8(gD)
	ck = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ck + cj
	gE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(ck+gE))) = uint8(gF)
	cl = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = uint16(cl)
	cn = cl
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))) = cn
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
	g1 = Fn8702(m, gZ, g0+R, aB-R)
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
	eZ = Fn8702(m, at, at, at)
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
	Fn8730(m, z)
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
	eP = Fn8699(m, ar, ar, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eP
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn8730(m, y)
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
	fY = Fn8702(m, fV, fW, fX)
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
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(ca+gf))) = uint8(gg)
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = uint16(gh)
	gi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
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
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(cm+gG))) = uint8(gH)
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[65]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = uint16(gI)
	gJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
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
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(cB+he))) = uint8(hf)
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[65]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = uint16(hg)
	hh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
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
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))))
	*(*uint8)(unsafe.Add(a, uint32(cS+hK))) = uint8(hL)
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[65]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))) = uint16(hM)
	hN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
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
	iB = *(*int32)(unsafe.Add(a, uint32(dc*12)+uint32(_consts[66])))
	iC = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, c, v)
	a = m.M
	L = iC
	goto f
bz:
	iA = Fn8715(m, c, v)
	a = m.M
	L = iA
	goto f
by:
	iz = Fn8714(m, c, v)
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
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	if aj < 14 {
		goto bB
	}
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	ds = int32(int64(iS) | int64(ai<<(uint(aj)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint16(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	du = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dt + du
	iT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(dt+iT))) = uint8(ds)
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dv + du
	iU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(dv+iU))) = uint8(iV)
	dw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	dx = int32(base.Ui32(int32(0)) >> (uint(16-dw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint16(dx)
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
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(dB+iY))) = uint8(iZ)
J:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = aM
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint16(aM)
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
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aO
b:
	C = *(*int32)(unsafe.Add(a, uint32(j)+28))
	Fn8730(m, C)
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
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	aH = int32(int64(iE) | int64(int32(2)<<(uint(aG)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint16(aH)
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
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(df+iG))) = uint8(iH)
	dg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	dh = int32(base.Ui32(int32(2)) >> (uint(16-dg) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint16(dh)
	ag = dg + -13
	aI = dh
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = ag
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
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(dk+iJ))) = uint8(iK)
	dl = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint16(dl)
	iL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	ah = iL + -9
	aJ = dl
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = ah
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
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	*(*uint8)(unsafe.Add(a, uint32(do+iN))) = uint8(iO)
	dp = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint16(dp)
	dr = dp
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = dr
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
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint16(iQ)
	iR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	dr = iR + -8
	goto bN
bB:
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	dy = int32(int64(iW) | int64(ai<<(uint(aj)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint16(dy)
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
	Fn8730(m, D)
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
func Fn9416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ak, el, b, bf, s, i, g, t, bg, al, bh, bi, L, am, N, bj int32
	var em, en, bk, O, bl, an, eo, e, ao, bm, u, ap, aq, P, Q, bn int32
	var bo, ar, as, bp, bq, br, bs, d, bt, R, S, bu, bv, T, bw, bx int32
	var by, bz, bA, bB, v, w, ep, bC, bD, bE, bF, eq, at, U, bG, au int32
	var bH, bI, bJ, x, bK, bL, bM, bN, bO, bP, bQ, bR, bS, av, aw, bT int32
	var bU, bV, bW, bX, V, bY, bZ, er, ax, b0, b1, b2, b3, b4, y, z int32
	var j, b5, b6, n, b7, b8, b9, es, et, eu, ev, ay, ca, cb, cc, cd int32
	var ce, az, cf, cg, ew, ch, ci, cj, aA, ck, cl, cm, cn, ex, aB, co int32
	var aC, ey, aD, aE, cp, cq, W, ez, aF, X, Y, cr, cs, aG, aH, ct int32
	var h, cu, cv, cw, cx, A, cy, cz, aI, cA, c, f, cB, cC, cD, cE int32
	var B, eA, Z, aa, ab, cF, eB, eC, cG, ac, ad, aJ, ae, cH, cI, cJ int32
	var aK, l, cK, af, aL, cL, ag, cM, cN, aM, cO, aN, o, cP, cQ, cR int32
	var cS, C, cT, cU, cV, aO, cW, cX, cY, aP, cZ, c0, c1, c2, c3, aQ int32
	var p, c4, c5, c6, aR, c7, c8, c9, da, db, aS, q, dc, dd, de, df int32
	var dg, r, aT, dh, di, aU, dj, dk int32
	var dl, dm, dn, do, dp, dq, eD, eE, eF, eG, aV, dr, eH, eI, aW, aX float64
	var aY, ds, dt, du, eJ, dv, dw, eK, aZ, a0, dx, eL, D, dy, dz, E float64
	var dA, dB, F, dC, a1, dD, dE, G, k, dF, dG, eM, eN, eO, eP, a2 float64
	var dH, eQ, eR, a3, dI, dJ, H, ah, a4, dK, dL, I, a5, dM, a6, dN float64
	var dO, dP, eS, eT, eU, eV, eW, eX, eY, eZ, a7, dQ, dR, e0, e1, dS float64
	var a8, a9, dT, dU, dV, dW, dX, dY, ba, dZ, d0, d1, d2, d3, e2, d4 float64
	var J, d5, e3, d6, e4, d7, bb, d8, e5, e6, e7, e8, d9, ai, ea, eb float64
	var e9, ec, bc, ed, fa, fb, fc, fd, ee, K, ef, fe, bd, eg, ff, fg float64
	var fh, fi, be, eh, ei, fj, ej, aj, ek, fk float64
	_ = ep
	ak = 0
	el = m.G0
	b = el - 560
	m.G0 = b
	bf = base.I32_div_s(l2+-3, int32(24))
	if ak < bf {
		goto t
	}
	s = ak
u:
	i = s*-24 + l2
	g = *(*int32)(unsafe.Add(a, uint32(l4<<2)+uint32(_consts[67])))
	t = l3 + -1
	bg = g + t
	if bg < 0 {
		goto i
	}
	al = s - t
	if bg == 0 {
		bl = ak
		an = al
		goto v
	}
	bh = g + l3
	bi = 2
	L = b + 320
	am = 0
	N = s<<(uint(bi)%32) - l3<<(uint(bi)%32) + 19554392
w:
	dl = float64(0)
	bj = al + am
	if bj < 0 {
		dm = dl
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(N+-4)))
	dm = base.F64_convert_i32_s(em)
x:
	*(*float64)(unsafe.Add(a, uint32(L))) = dm
	if bj < -1 {
		dn = dl
		goto y
	}
	en = *(*int32)(unsafe.Add(a, uint32(N)))
	dn = base.F64_convert_i32_s(en)
y:
	bk = 8
	*(*float64)(unsafe.Add(a, uint32(L+bk))) = dn
	O = am + 2
	if bh&-2 != O {
		L = L + 16
		am = O
		N = N + bk
		goto w
	}
	if bh&1 == 0 {
		goto i
	}
	bl = O
	an = al + O
v:
	if 0 <= an {
		goto z
	}
	do = float64(0)
A:
	*(*float64)(unsafe.Add(a, uint32(b+320+bl<<3))) = do
i:
	e = i + -24
	ao = 0
	if ao < g {
		goto B
	}
	bm = ao
C:
	u = ao
	ap = l3<<3 + (b + 320) + -16
D:
	if 1 <= l3 {
		goto E
	}
	aW = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(b+u<<3))) = aW
	if u != bm {
		u = u + 1
		ap = ap + 8
		goto D
	}
	bq = 48 - i
	br = b + 476
	bs = 2
	d = g
F:
	bt = d << 3
	aX = *(*float64)(unsafe.Add(a, uint32(b+bt)))
	if d < 1 {
		D = aX
		goto k
	}
	if d != 1 {
		goto G
	}
	bw = d
	bx = 0
	a0 = aX
H:
	dx = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a0, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(b+480+bx<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dx, float64(-1.6777216e+07)), a0))
	eL = *(*float64)(unsafe.Add(a, uint32(b+bw<<3+-8)))
	D = base.F64_add(eL, dx)
k:
	if e < 1024 {
		goto I
	}
	dy = base.F64_mul(D, float64(8.98846567431158e+307))
	if 2047 <= uint32(e) {
		goto J
	}
	E = dy
	v = i + -1047
a:
	dA = base.F64_mul(E, base.F64_reinterpret_i64(base.I64_extend_i32_u(v+1023)<<52))
	dB = base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(dA, float64(0.125))), float64(-8)), dA)
	w = base.I32_trunc_sat_f64_s(dB)
	F = base.F64_sub(dB, base.F64_convert_i32_s(w))
	ep = base.B2i32(e < 1)
	if e < 1 {
		goto K
	}
	bC = b + 480 + d<<2 + -4
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = bD >> (uint(bq) % 32)
	bF = bD - bE<<(uint(bq)%32)
	*(*int32)(unsafe.Add(a, uint32(bC))) = bF
	at = bE + w
	U = bF >> (uint(47-i) % 32)
L:
	if U < 1 {
		k = F
		z = at
		j = U
		goto b
	}
	bG = at
	au = U
M:
	bH = 1
	if d < bH {
		V = bH
		goto g
	}
	bI = 0
	if d == 1 {
		bT = bI
		bU = bI
		goto N
	}
	bJ = 0
	x = b + 480
	bK = bJ
	bL = bJ
O:
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if bL == 0 {
		goto P
	}
	bN = 16777215
Q:
	*(*int32)(unsafe.Add(a, uint32(x))) = bN - bM
	bO = 0
R:
	bP = x + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bO != 0 {
		goto S
	}
	bR = 16777215
T:
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - bQ
	bS = 0
	av = 1
U:
	aw = bK + 2
	if d&2147483646 != aw {
		x = x + 8
		bK = aw
		bL = av
		goto O
	}
	if d&1 == 0 {
		V = bS
		goto g
	}
	bT = aw
	bU = av
N:
	bV = b + 480 + bT<<2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if bU == 0 {
		goto V
	}
	bX = 16777215
W:
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - bW
	V = 0
g:
	if e < 1 {
		goto l
	}
	switch i + -25 {
	case 0:
		bY = 8388607
		goto m
	case 1:
		goto X
	default:
	}
l:
	ax = bG + 1
	if au != 2 {
		k = F
		z = ax
		j = au
		goto b
	}
	dC = base.F64_sub(float64(1), F)
	b0 = 2
	if V != 0 {
		k = dC
		z = ax
		j = b0
		goto b
	}
	a1 = float64(1)
	if e < 1024 {
		goto Y
	}
	dD = base.F64_mul(a1, float64(8.98846567431158e+307))
	if 2047 <= uint32(e) {
		goto Z
	}
	G = dD
	y = i + -1047
c:
	k = base.F64_sub(dC, base.F64_mul(G, base.F64_reinterpret_i64(base.I64_extend_i32_u(y+1023)<<52)))
	z = ax
	j = b0
b:
	if base.F64_ne(k, float64(0)) != 0 {
		goto aa
	}
	if d <= g {
		goto n
	}
	b5 = d - g
	b6 = b5 & 3
	if 4294967292 < uint32(g-d) {
		cd = 0
		ce = d
		goto ab
	}
	n = b + 464 + d<<2
	b7 = 0
	b8 = b5 & -4
	b9 = d
ac:
	es = *(*int32)(unsafe.Add(a, uint32(n)))
	et = *(*int32)(unsafe.Add(a, uint32(n+4)))
	eu = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ev = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ay = es | (et | (eu | (ev | b7)))
	ca = -4
	cb = b9 + ca
	cc = b8 + ca
	if cc != 0 {
		n = n + -16
		b7 = ay
		b8 = cc
		b9 = cb
		goto ac
	}
	if b6 == 0 {
		cj = ay
		goto ad
	}
	cd = ay
	ce = cb
ab:
	az = br + ce<<2
	cf = cd
	cg = b6
ae:
	ew = *(*int32)(unsafe.Add(a, uint32(az)))
	ch = ew | cf
	ci = cg + -1
	if ci != 0 {
		az = az + -4
		cf = ch
		cg = ci
		goto ae
	}
	cj = ch
ad:
	if cj == 0 {
		goto n
	}
	aA = b + 480 + d<<2 + -4
	ck = d
	cl = e
af:
	cm = ck + -1
	cn = cl + -24
	ex = *(*int32)(unsafe.Add(a, uint32(aA)))
	if ex == 0 {
		aA = aA + -4
		ck = cm
		cl = cn
		goto af
	}
	c = cm
	f = cn
ag:
	if c < 0 {
		goto ah
	}
	a4 = float64(1)
	if f < 1024 {
		goto ai
	}
	dK = base.F64_mul(a4, float64(8.98846567431158e+307))
	if 2047 <= uint32(f) {
		goto aj
	}
	I = dK
	B = f + -1023
d:
	a5 = base.F64_mul(I, base.F64_reinterpret_i64(base.I64_extend_i32_u(B+1023)<<52))
	if c&1 == 0 {
		goto ak
	}
	Z = c
	dM = a5
al:
	if c == 0 {
		goto am
	}
	aa = Z<<2 + (b + 480) + -4
	ab = Z<<3 + b + -8
	cF = Z + 1
	a6 = dM
an:
	dN = float64(5.960464477539063e-08)
	dO = base.F64_mul(a6, dN)
	eB = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_mul(dO, base.F64_convert_i32_s(eB))
	eC = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	*(*float64)(unsafe.Add(a, uint32(ab+8))) = base.F64_mul(a6, base.F64_convert_i32_s(eC))
	cG = cF + -2
	if cG != 0 {
		aa = aa + -8
		ab = ab + -16
		cF = cG
		a6 = base.F64_mul(dO, dN)
		goto an
	}
am:
	ac = c
	ad = b + c<<3
ao:
	aJ = c - ac
	if g < aJ {
		goto ap
	}
	ae = aJ
aq:
	if 0 <= ae {
		goto ar
	}
	a8 = float64(0)
o:
	*(*float64)(unsafe.Add(a, uint32(b+160+aJ<<3))) = a8
	if 0 < ac {
		ac = ac + -1
		ad = ad + -8
		goto ao
	}
ah:
	switch l4 {
	case 0:
		goto as
	case 1, 2:
		goto at
	case 3:
		goto au
	default:
	}
e:
	m.G0 = b + 560
	return z & 7
t:
	s = bf
	goto u
z:
	eo = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[68])))
	do = base.F64_convert_i32_s(eo)
	goto A
B:
	bm = g
	goto C
E:
	aq = 0
	dp = float64(0)
	if t == aq {
		as = aq
		dr = dp
		goto av
	}
	P = ap
	Q = l0
	bn = aq
	dq = dp
aw:
	bo = 8
	eD = *(*float64)(unsafe.Add(a, uint32(Q+bo)))
	eE = *(*float64)(unsafe.Add(a, uint32(P)))
	eF = *(*float64)(unsafe.Add(a, uint32(Q)))
	eG = *(*float64)(unsafe.Add(a, uint32(P+bo)))
	aV = base.F64_add(base.F64_mul(eD, eE), base.F64_add(base.F64_mul(eF, eG), dq))
	ar = bn + 2
	if l3&2147483646 != ar {
		P = P + -16
		Q = Q + 16
		bn = ar
		dq = aV
		goto aw
	}
	if l3&1 == 0 {
		aW = aV
		goto j
	}
	as = ar
	dr = aV
av:
	bp = 3
	eH = *(*float64)(unsafe.Add(a, uint32(l0+as<<(uint(bp)%32))))
	eI = *(*float64)(unsafe.Add(a, uint32(b+320+(u+t-as)<<(uint(bp)%32))))
	aW = base.F64_add(base.F64_mul(eH, eI), dr)
	goto j
aa:
	h = 24 - i
	if h < 1024 {
		goto ax
	}
	dI = base.F64_mul(k, float64(8.98846567431158e+307))
	if 2047 <= uint32(h) {
		goto ay
	}
	H = dI
	A = h + -1023
f:
	ah = base.F64_mul(H, base.F64_reinterpret_i64(base.I64_extend_i32_u(A+1023)<<52))
	if base.F64_ge(ah, float64(1.6777216e+07)) == 0 {
		goto az
	}
	cy = base.I32_trunc_sat_f64_s(base.F64_mul(ah, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(b+480+d<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cy), float64(-1.6777216e+07)), ah))
	cz = cy
	aI = d + 1
	cA = i
aA:
	*(*int32)(unsafe.Add(a, uint32(b+480+aI<<2))) = cz
	c = aI
	f = cA
	goto ag
G:
	R = b + -16 + bt
	S = b + 480
	bu = 0
	aY = aX
aB:
	ds = float64(5.960464477539063e-08)
	dt = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(aY, ds)))
	du = float64(-1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(S))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dt, du), aY))
	bv = 8
	eJ = *(*float64)(unsafe.Add(a, uint32(R+bv)))
	dv = base.F64_add(eJ, dt)
	dw = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dv, ds)))
	*(*int32)(unsafe.Add(a, uint32(S+4))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dw, du), dv))
	eK = *(*float64)(unsafe.Add(a, uint32(R)))
	aZ = base.F64_add(eK, dw)
	T = bu + 2
	if d&2147483646 != T {
		R = R + -16
		S = S + bv
		bu = T
		aY = aZ
		goto aB
	}
	if d&1 == 0 {
		D = aZ
		goto k
	}
	bw = d - T
	bx = T
	a0 = aZ
	goto H
I:
	if -1023 < e {
		E = D
		v = e
		goto a
	}
	dz = base.F64_mul(D, float64(2.004168360008973e-292))
	if uint32(e) <= 4294965304 {
		goto aC
	}
	E = dz
	v = i + 945
	goto a
J:
	by = 3069
	if uint32(e) < uint32(by) {
		goto aD
	}
	bz = by
aE:
	E = base.F64_mul(dy, float64(8.98846567431158e+307))
	v = bz + -2046
	goto a
aD:
	bz = e
	goto aE
aC:
	bA = -2960
	if uint32(bA) < uint32(e) {
		goto aF
	}
	bB = bA
aG:
	E = base.F64_mul(dz, float64(2.004168360008973e-292))
	v = bB + 1938
	goto a
aF:
	bB = e
	goto aG
aH:
	if base.F64_ge(F, float64(0.5)) != 0 {
		bG = w
		au = 2
		goto M
	}
	k = F
	z = w
	j = 0
	goto b
K:
	if e != 0 {
		goto aH
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b+480+d<<2+-4)))
	at = w
	U = eq >> 23
	goto L
aI:
	bO = 1
	goto R
P:
	if bM == 0 {
		goto aI
	}
	bN = 16777216
	goto Q
aJ:
	bS = 1
	av = 0
	goto U
S:
	if bQ == 0 {
		goto aJ
	}
	bR = 16777216
	goto T
V:
	if bW == 0 {
		V = 1
		goto g
	}
	bX = 16777216
	goto W
m:
	bZ = b + 480 + d<<2 + -4
	er = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = er & bY
	goto l
X:
	bY = 4194303
	goto m
Y:
	if -1023 < e {
		G = a1
		y = e
		goto c
	}
	dE = base.F64_mul(a1, float64(2.004168360008973e-292))
	if uint32(e) <= 4294965304 {
		goto aK
	}
	G = dE
	y = i + 945
	goto c
Z:
	b1 = 3069
	if uint32(e) < uint32(b1) {
		goto aL
	}
	b2 = b1
aM:
	G = base.F64_mul(dD, float64(8.98846567431158e+307))
	y = b2 + -2046
	goto c
aL:
	b2 = e
	goto aM
aK:
	b3 = -2960
	if uint32(b3) < uint32(e) {
		goto aN
	}
	b4 = b3
aO:
	G = base.F64_mul(dE, float64(2.004168360008973e-292))
	y = b4 + 1938
	goto c
aN:
	b4 = e
	goto aO
n:
	aB = br + g<<(uint(bs)%32)
	co = d
aP:
	aC = co + 1
	ey = *(*int32)(unsafe.Add(a, uint32(aB)))
	if ey == 0 {
		aB = aB + -4
		co = aC
		goto aP
	}
	aD = d
	aE = b + 312 + (l3+d)<<3
aQ:
	cp = aD + l3
	cq = 1
	W = aD + cq
	ez = *(*int32)(unsafe.Add(a, uint32(s<<(uint(bs)%32)+19554384+W<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+320+cp<<3))) = base.F64_convert_i32_s(ez)
	if cq <= l3 {
		goto aR
	}
	a3 = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(b+W<<3))) = a3
	if W < aC {
		aD = W
		aE = aE + 8
		goto aQ
	}
	d = aC
	goto F
aR:
	aF = 0
	dF = float64(0)
	if t == aF {
		aH = aF
		dH = dF
		goto aS
	}
	X = aE
	Y = l0
	cr = aF
	dG = dF
aT:
	cs = 8
	eM = *(*float64)(unsafe.Add(a, uint32(Y+cs)))
	eN = *(*float64)(unsafe.Add(a, uint32(X)))
	eO = *(*float64)(unsafe.Add(a, uint32(Y)))
	eP = *(*float64)(unsafe.Add(a, uint32(X+cs)))
	a2 = base.F64_add(base.F64_mul(eM, eN), base.F64_add(base.F64_mul(eO, eP), dG))
	aG = cr + 2
	if l3&2147483646 != aG {
		X = X + -16
		Y = Y + 16
		cr = aG
		dG = a2
		goto aT
	}
	if l3&1 == 0 {
		a3 = a2
		goto p
	}
	aH = aG
	dH = a2
aS:
	ct = 3
	eQ = *(*float64)(unsafe.Add(a, uint32(l0+aH<<(uint(ct)%32))))
	eR = *(*float64)(unsafe.Add(a, uint32(b+320+(cp-aH)<<(uint(ct)%32))))
	a3 = base.F64_add(base.F64_mul(eQ, eR), dH)
	goto p
az:
	cz = base.I32_trunc_sat_f64_s(ah)
	aI = d
	cA = e
	goto aA
ax:
	if -1023 < h {
		H = k
		A = h
		goto f
	}
	dJ = base.F64_mul(k, float64(2.004168360008973e-292))
	if uint32(h) <= 4294965304 {
		goto aU
	}
	H = dJ
	A = h + 969
	goto f
ay:
	cu = 3069
	if uint32(h) < uint32(cu) {
		goto aV
	}
	cv = cu
aW:
	H = base.F64_mul(dI, float64(8.98846567431158e+307))
	A = cv + -2046
	goto f
aV:
	cv = h
	goto aW
aU:
	cw = -2960
	if uint32(cw) < uint32(h) {
		goto aX
	}
	cx = cw
aY:
	H = base.F64_mul(dJ, float64(2.004168360008973e-292))
	A = cx + 1938
	goto f
aX:
	cx = h
	goto aY
ai:
	if -1023 < f {
		I = a4
		B = f
		goto d
	}
	dL = base.F64_mul(a4, float64(2.004168360008973e-292))
	if uint32(f) <= 4294965304 {
		goto aZ
	}
	I = dL
	B = f + 969
	goto d
aj:
	cB = 3069
	if uint32(f) < uint32(cB) {
		goto a0
	}
	cC = cB
a1:
	I = base.F64_mul(dK, float64(8.98846567431158e+307))
	B = cC + -2046
	goto d
a0:
	cC = f
	goto a1
aZ:
	cD = -2960
	if uint32(cD) < uint32(f) {
		goto a2
	}
	cE = cD
a3:
	I = base.F64_mul(dL, float64(2.004168360008973e-292))
	B = cE + 1938
	goto d
a2:
	cE = f
	goto a3
ak:
	eA = *(*int32)(unsafe.Add(a, uint32(b+480+c<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+c<<3))) = base.F64_mul(a5, base.F64_convert_i32_s(eA))
	Z = c + -1
	dM = base.F64_mul(a5, float64(5.960464477539063e-08))
	goto al
ar:
	cH = ae + 1
	cI = 3
	cJ = cH & cI
	if uint32(cI) <= uint32(ae) {
		goto a4
	}
	cL = 0
	dQ = float64(0)
a5:
	ag = cL << 3
	cM = cJ
	dR = dQ
a6:
	e0 = *(*float64)(unsafe.Add(a, uint32(ag)+uint32(_consts[69])))
	e1 = *(*float64)(unsafe.Add(a, uint32(ad+ag)))
	dS = base.F64_add(base.F64_mul(e0, e1), dR)
	cN = cM + -1
	if cN != 0 {
		ag = ag + 8
		cM = cN
		dR = dS
		goto a6
	}
	a8 = dS
	goto o
ap:
	ae = g
	goto aq
a4:
	aK = 0
	l = aK
	cK = aK
	dP = float64(0)
a7:
	eS = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	af = ad + l
	eT = *(*float64)(unsafe.Add(a, uint32(af+24)))
	eU = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	eV = *(*float64)(unsafe.Add(a, uint32(af+16)))
	eW = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	eX = *(*float64)(unsafe.Add(a, uint32(af+8)))
	eY = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	eZ = *(*float64)(unsafe.Add(a, uint32(af)))
	a7 = base.F64_add(base.F64_mul(eS, eT), base.F64_add(base.F64_mul(eU, eV), base.F64_add(base.F64_mul(eW, eX), base.F64_add(base.F64_mul(eY, eZ), dP))))
	aL = cK + -4
	if aK-cH&-4 != aL {
		l = l + 32
		cK = aL
		dP = a7
		goto a7
	}
	if cJ == 0 {
		a8 = a7
		goto o
	}
	cL = 0 - aL
	dQ = a7
	goto a5
a8:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(d5)
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_neg(J)
	fk = *(*float64)(unsafe.Add(a, uint32(b)+168))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fk)
	goto e
at:
	if 0 <= c {
		goto a9
	}
	K = float64(0)
q:
	if j != 0 {
		goto ba
	}
	ef = K
bb:
	*(*float64)(unsafe.Add(a, uint32(l1))) = ef
	fe = *(*float64)(unsafe.Add(a, uint32(b)+160))
	bd = base.F64_sub(fe, K)
	de = 1
	if c < de {
		aj = bd
		goto r
	}
	df = 3
	dg = c & df
	if uint32(c+-1) < uint32(df) {
		di = de
		eh = bd
		goto bc
	}
	r = b + 192
	aT = 0
	eg = bd
bd:
	ff = *(*float64)(unsafe.Add(a, uint32(r+-24)))
	fg = *(*float64)(unsafe.Add(a, uint32(r+-16)))
	fh = *(*float64)(unsafe.Add(a, uint32(r+-8)))
	fi = *(*float64)(unsafe.Add(a, uint32(r)))
	be = base.F64_add(base.F64_add(base.F64_add(base.F64_add(eg, ff), fg), fh), fi)
	dh = aT + 4
	if c&2147483644 != dh {
		r = r + 32
		aT = dh
		eg = be
		goto bd
	}
	if dg == 0 {
		aj = be
		goto r
	}
	di = aT + 5
	eh = be
bc:
	aU = b + 160 + di<<3
	dj = dg
	ei = eh
be:
	fj = *(*float64)(unsafe.Add(a, uint32(aU)))
	ej = base.F64_add(ei, fj)
	dk = dj + -1
	if dk != 0 {
		aU = aU + 8
		dj = dk
		ei = ej
		goto be
	}
	aj = ej
r:
	if j != 0 {
		goto bf
	}
	ek = aj
bg:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = ek
	goto e
as:
	if 0 <= c {
		goto bh
	}
	ai = float64(0)
s:
	if j != 0 {
		goto bi
	}
	ea = ai
bj:
	*(*float64)(unsafe.Add(a, uint32(l1))) = ea
	goto e
au:
	a9 = float64(0)
	if c < 1 {
		J = a9
		goto h
	}
	if c&1 == 0 {
		aN = c
		goto bk
	}
	aM = b + 160 + c<<3
	cO = aM + -8
	dT = *(*float64)(unsafe.Add(a, uint32(cO)))
	dU = *(*float64)(unsafe.Add(a, uint32(aM)))
	dV = base.F64_add(dT, dU)
	*(*float64)(unsafe.Add(a, uint32(cO))) = dV
	*(*float64)(unsafe.Add(a, uint32(aM))) = base.F64_add(dU, base.F64_sub(dT, dV))
	aN = c + -1
bk:
	if c == 1 {
		J = a9
		goto h
	}
	o = aN<<3 + (b + 160) + -16
	cP = aN + 2
bl:
	dW = *(*float64)(unsafe.Add(a, uint32(o)))
	cQ = o + 8
	dX = *(*float64)(unsafe.Add(a, uint32(cQ)))
	cR = o + 16
	dY = *(*float64)(unsafe.Add(a, uint32(cR)))
	ba = base.F64_add(dX, dY)
	dZ = base.F64_add(dW, ba)
	*(*float64)(unsafe.Add(a, uint32(o))) = dZ
	*(*float64)(unsafe.Add(a, uint32(cR))) = base.F64_add(dY, base.F64_sub(dX, ba))
	*(*float64)(unsafe.Add(a, uint32(cQ))) = base.F64_add(ba, base.F64_sub(dW, dZ))
	cS = cP + -2
	if 2 < cS {
		o = o + -16
		cP = cS
		goto bl
	}
	if c == 1 {
		J = a9
		goto h
	}
	C = c<<3 + (b + 160) + -8
	cT = c + 1
bm:
	d0 = *(*float64)(unsafe.Add(a, uint32(C)))
	cU = C + 8
	d1 = *(*float64)(unsafe.Add(a, uint32(cU)))
	d2 = base.F64_add(d0, d1)
	*(*float64)(unsafe.Add(a, uint32(C))) = d2
	*(*float64)(unsafe.Add(a, uint32(cU))) = base.F64_add(d1, base.F64_sub(d0, d2))
	cV = cT + -1
	if 2 < uint32(cV) {
		C = C + -8
		cT = cV
		goto bm
	}
	aO = b + 160 + c<<3
	cW = c + 1
	d3 = float64(0)
bn:
	e2 = *(*float64)(unsafe.Add(a, uint32(aO)))
	d4 = base.F64_add(d3, e2)
	cX = cW + -1
	if 2 < uint32(cX) {
		aO = aO + -8
		cW = cX
		d3 = d4
		goto bn
	}
	J = d4
h:
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if j != 0 {
		goto a8
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = d5
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = J
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+168))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = e3
	goto e
bh:
	cY = (c + 1) & 3
	if cY != 0 {
		goto bo
	}
	aQ = c
	bb = float64(0)
bp:
	if uint32(c) < 3 {
		ai = bb
		goto s
	}
	p = aQ<<3 + (b + 160) + -24
	c4 = aQ + 1
	d8 = bb
bq:
	e5 = *(*float64)(unsafe.Add(a, uint32(p+24)))
	e6 = *(*float64)(unsafe.Add(a, uint32(p+16)))
	e7 = *(*float64)(unsafe.Add(a, uint32(p+8)))
	e8 = *(*float64)(unsafe.Add(a, uint32(p)))
	d9 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(d8, e5), e6), e7), e8)
	c5 = c4 + -4
	if c5 != 0 {
		p = p + -32
		c4 = c5
		d8 = d9
		goto bq
	}
	ai = d9
	goto s
bo:
	aP = b + 160 + c<<3
	cZ = c
	c0 = cY
	d6 = float64(0)
br:
	c1 = -1
	c2 = cZ + c1
	e4 = *(*float64)(unsafe.Add(a, uint32(aP)))
	d7 = base.F64_add(d6, e4)
	c3 = c0 + c1
	if c3 != 0 {
		aP = aP + -8
		cZ = c2
		c0 = c3
		d6 = d7
		goto br
	}
	aQ = c2
	bb = d7
	goto bp
bi:
	ea = base.F64_neg(ai)
	goto bj
a9:
	c6 = (c + 1) & 3
	if c6 != 0 {
		goto bs
	}
	aS = c
	bc = float64(0)
bt:
	if uint32(c) < 3 {
		K = bc
		goto q
	}
	q = aS<<3 + (b + 160) + -24
	dc = aS + 1
	ed = bc
bu:
	fa = *(*float64)(unsafe.Add(a, uint32(q+24)))
	fb = *(*float64)(unsafe.Add(a, uint32(q+16)))
	fc = *(*float64)(unsafe.Add(a, uint32(q+8)))
	fd = *(*float64)(unsafe.Add(a, uint32(q)))
	ee = base.F64_add(base.F64_add(base.F64_add(base.F64_add(ed, fa), fb), fc), fd)
	dd = dc + -4
	if dd != 0 {
		q = q + -32
		dc = dd
		ed = ee
		goto bu
	}
	K = ee
	goto q
bs:
	aR = b + 160 + c<<3
	c7 = c
	c8 = c6
	eb = float64(0)
bv:
	c9 = -1
	da = c7 + c9
	e9 = *(*float64)(unsafe.Add(a, uint32(aR)))
	ec = base.F64_add(eb, e9)
	db = c8 + c9
	if db != 0 {
		aR = aR + -8
		c7 = da
		c8 = db
		eb = ec
		goto bv
	}
	aS = da
	bc = ec
	goto bt
ba:
	ef = base.F64_neg(K)
	goto bb
bf:
	ek = base.F64_neg(aj)
	goto bg
}
