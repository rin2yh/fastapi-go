//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p44"
	"unsafe"
)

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
	Fn4734(m, 16797950, 17037819)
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
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fw = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fw, 16915269)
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
	Fn3722(m, v)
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
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fz = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fz, 16915269)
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
	Fn3722(m, w)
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
	Fn4734(m, 16797950, 17037819)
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
	fL = Fn4805(m)
	a = m.M
	fM = Fn3721(m, fL, 1)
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
	fQ = Fn4117(m)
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
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fE = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fE, 16915269)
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
	Fn3722(m, x)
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
	fW = Fn4805(m)
	a = m.M
	fX = Fn3721(m, fW, 1)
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
	f1 = Fn4117(m)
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
	Fn4116(m, gb, 16915269)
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
	Fn3722(m, z)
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
	ge = Fn4805(m)
	a = m.M
	gf = Fn3721(m, ge, 1)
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
	gi = Fn68(m, 0, 6, l0, 22)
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
	Fn4734(m, 16797950, 17037819)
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
	Q = Fn2362(m, 4)
	a = m.M
	if Q != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	gp = Fn1132(m, gn)
	a = m.M
c:
	hu = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	G = hu + -1
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gl = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, gl, 16915269)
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
	Fn3722(m, B)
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
	gw = Fn4805(m)
	a = m.M
	gx = Fn3721(m, gw, 1)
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
	gA = Fn68(m, 0, 6, l0, 22)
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
	Fn2365(m, C)
	a = m.M
	goto c
aY:
	Fn2365(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	hs = *(*int32)(unsafe.Add(a, _consts[0]))
	ht = Fn1132(m, hs)
	a = m.M
	goto c
aZ:
	Fn2365(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	hq = *(*int32)(unsafe.Add(a, _consts[0]))
	hr = Fn1132(m, hq)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = T
	gQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto a0
	}
	gR = Fn4137(m)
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
	Fn2365(m, h)
	a = m.M
	Y = l0 + 88
	g4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = g4 + -1
	if e != 0 {
		goto a4
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	az = Fn3603(m, 1, g5)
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
	hn = Fn89(m, l0, hk, hl, c3, aD, -5, 16904301, aa)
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
	cx = Fn2364(m, C, E<<3)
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
	gK = Fn4805(m)
	a = m.M
	gL = Fn3721(m, gK, 1)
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
	gO = Fn68(m, 0, 6, l0, 22)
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
		gS = Fn4137(m)
		a = m.M
		e = 0
		goto p
	}
	ax = aw + 12
	n = Fn4698(m, gQ, ax)
	a = m.M
	if n != 0 {
		goto bk
	}
	gT = Fn4137(m)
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
	o = Fn3603(m, g7+1, g8)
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
	dK = Fn759(m, h6)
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
	ip = Fn89(m, l0, il, im, dW, in, dY, 16996639, ad)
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
	Fn4116(m, hC, 16915269)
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
	Fn3722(m, H)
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
	hX = Fn89(m, l0, hJ, hK, dD, hQ, dF, 16946766, dB)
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
	iu = Fn4805(m)
	a = m.M
	iv = Fn3721(m, iu, 1)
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
	ic = Fn3510(m, dL, 1, h7, h8, h9, ia, ib)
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
	ea = Fn759(m, iG)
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
	iS = Fn66(m, 1, 21, l0)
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
	iX = Fn89(m, l0, iT, iU, em, iV, eo, 16886997, af)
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
	Fn131(m, l0, i5, i3, i2, i8, i9, 16946766, 0)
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
	iM = Fn3510(m, eb, 1, iH, iI, iJ, iK, iL)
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
	jx = Fn89(m, l0, jj, jk, eX, jq, eZ, 16946766, eV)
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
	e9 = 16792453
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
	fo = 16792453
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
	fo = 16904246
	goto cR
}
func Fn260(m *base.Module, l0 int32) int32 {
	a := m.M
	var bp, bq, G, ac, br, bs, fX, bt, bu, bv, bw, fY, aN, fZ, ad, f0 int32
	var f1, f2, f3, bx, f4, f5, aO, by, bz, H, ae, bA, bB, f6, bC, bD int32
	var bE, bF, f7, f8, f9, bG, ga, gb, c, gc, b, e, aP, bH, n, aQ int32
	var aR, I, f, bI, J, af, bJ, bK, gd, bL, bM, bN, bO, ge, gf, gg int32
	var bP, j, K, ag, bQ, bR, gh, bS, bT, bU, bV, gi, gj, bW, gk, gl int32
	var gm, aS, gn, bX, gp, bY, bZ, b0, gq, p, gr, b1, gs, b2, gt, b3 int32
	var gu, gv, b4, gw, b5, ah, gx, L, ai, b6, b7, gy, b8, b9, ca, cb int32
	var gz, aT, gA, N, aj, cc, cd, gB, ce, cf, cg, ch, gC, gD, ci, gE int32
	var gF, gG, aU, gH, cj, gI, ck, aV, aW, cl, gJ, gK, gL, gM, cm, gN int32
	var gO, gP, ak, gQ, gR, cn, gS, co, gT, cp, gU, gV, cq, cr, gW, al int32
	var cs, gX, q, gY, ct, gZ, cu, g0, cv, g1, g2, cw, am, g3, O, an int32
	var cx, cy, g4, cz, cA, cB, cC, g5, g6, cD, g7, g8, g9, aX, ha, cE int32
	var hb, cF, cG, cH, hc, r, hd, cI, he, cJ, hf, cK, hg, cL, hh, cM int32
	var P, cN, hi, Q, ao, cO, cP, hj, cQ, cR, cS, cT, hk, hl, cU, hm int32
	var hn, ho, aY, hp, cV, hq, cW, A, cX, hr, hs, ht, aZ, hu, cY, hv int32
	var cZ, B, hw, hx, hy, hz, c0, hA, hB, c1, c2, hC, c3, hD, a0, c4 int32
	var c5, c6, c7, hE, c8, hF, c9, hG, da, hH, db, hI, ap, dc, R, aq int32
	var dd, de, hJ, df, dg, dh, di, hK, hL, dj, hM, hN, hO, a1, hP, dk int32
	var hQ, dl, dm, dn, hR, s, hS, do, hT, dp, hU, dq, hV, dr, hW, ds int32
	var ar, hX, S, as, dt, du, hY, dv, dw, dx, dy, hZ, h0, dz, h1, h2 int32
	var h3, a2, h4, dA, h5, dB, dC, dD, h6, t, h7, dE, h8, dF, h9, dG int32
	var ia, dH, ib, dI, at, ic, T, au, dJ, dK, id, dL, dM, dN, dO, ie int32
	var ig, dP, ih, ii, ij, a3, ik, dQ, il, dR, dS, dT, im, u, in, dU int32
	var io, dV, ip, dW, iq, dX, ir, dY, av, is, U, aw, dZ, d0, it, d1 int32
	var d2, d3, d4, iu, iv, d5, iw, ix, iy, a4, iz, d6, iA, d7, d8, d9 int32
	var iB, iC, iD, a5, iE, ea, iF, eb, ec, ed, iG, v, iH, ee, iI, ef int32
	var iJ, eg, iK, eh, iL, ei, ax, iM, V, ay, ej, ek, iN, el, em, en int32
	var eo, iO, iP, ep, iQ, iR, iS, a6, iT, eq, iU, er, es, et, iV, w int32
	var iW, eu, iX, ev, iY, ew, iZ, ex, i0, ey, az, i1, W, aA, ez, eA int32
	var i2, eB, eC, eD, eE, i3, i4, eF, i5, i6, i7, a7, i8, eG, i9, eH int32
	var eI, eJ, ja, jb, jc, a8, jd, eK, je, eL, eM, eN, eO, jf, x, jg int32
	var eP, jh, eQ, ji, eR, jj, eS, jk, eT, aB, jl, X, aC, eU, eV, jm int32
	var eW, eX, eY, eZ, jn, jo, jp, e0, jq, jr, js, a9, jt, e1, ju, e2 int32
	var e3, e4, jv, y, jw, e5, jx, e6, jy, e7, e8, jz, e9, k, jA, jB int32
	var fa, d, jC, jD, jE, ba, jF, bb, C, jG, g, fb, z, fc, aD, aE int32
	var jH, aF, jI, jJ, jK, jL, fd, jM, jN, fe, jO, bc, ff, aG, fg, fh int32
	var jP, jQ, fi, fj, jR, fk, bd, be, jS, bf, fl, bg, fm, fn, Y, jT int32
	var jU, jV, D, jW, Z, fo, fp, fq, fr, aH, fs, aI, ft, aJ, jX, jY int32
	var fu, fv, jZ, j0, fw, j1, j2, j3, j4, bh, fx, fy, bi, bj, fz, j5 int32
	var j6, fA, fB, j7, E, j8, aa, fC, fD, fE, fF, aK, fG, aL, fH, aM int32
	var j9, F, ka, fI, kb, kc, fJ, kd, ke, kf, kg, bk, fK, fL, bl, bm int32
	var fM, kh, bn, ki, fN, kj, kk, kl, l, ab, km, fO, kn, fP, ko, fQ int32
	var kp, kq, h, i, fR, bo, fS, fT, kr, ks, kt, fU, ku, kv, fV, o int32
	var fW, kw int32
	_, _, _, _, _, _, _, _ = gb, gO, hE, jE, jF, jG, kq, kt
	bp = l0 + 88
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq + 1
	if bq == 4000 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if G != 0 {
		goto an
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aN = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if fZ != 0 {
		o = aN
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ad != f0 {
		goto w
	}
	f1 = Fn64(m, l0)
	a = m.M
	if -1 < f1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
x:
	o = 0
d:
	fW = l0 + 88
	kw = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = kw + -1
	return o
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	fY = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fY, 16915269)
	a = m.M
	goto v
an:
	ac = m.G0
	br = *(*int32)(unsafe.Add(a, uint32(G+788)))
	bs = 8192
	if uint32(br+bs) < uint32(ac) {
		bw = 0
		goto ap
	}
	fX = *(*int32)(unsafe.Add(a, uint32(G+792)))
	if fX != 0 {
		bu = 1
		bv = br
		goto aq
	}
	Fn3722(m, G)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(G+788)))
	bu = base.B2i32(uint32(ac) <= uint32(bt+bs))
	bv = bt
aq:
	bw = bu & base.B2i32(uint32(bv+-16384) <= uint32(ac))
ap:
	m.G0 = ac
	if bw == 0 {
		goto v
	}
	goto u
w:
	f3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(f3+ad<<2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(bx+16)))
	f5 = *(*int32)(unsafe.Add(a, uint32(bx+12)))
	aO = Fn210(m, l0)
	a = m.M
	if aO == 0 {
		goto y
	}
	by = l0 + 88
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz + 1
	if bz == 4000 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if H != 0 {
		goto ar
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f2 != 0 {
		o = aN
		goto d
	}
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
	kv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if kv != 0 {
		o = aN
		goto d
	}
	fV = Fn210(m, l0)
	a = m.M
	if fV != 0 {
		o = fV
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
	goto x
A:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if f8 != 0 {
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bG = Fn2362(m, 4)
	a = m.M
	if bG != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ga = *(*int32)(unsafe.Add(a, _consts[0]))
	gb = Fn1132(m, ga)
	a = m.M
e:
	fU = l0 + 88
	ku = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = ku + -1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f7 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, f7, 16915269)
	a = m.M
	goto A
ar:
	ae = m.G0
	bA = *(*int32)(unsafe.Add(a, uint32(H+788)))
	bB = 8192
	if uint32(bA+bB) < uint32(ae) {
		bF = 0
		goto at
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(H+792)))
	if f6 != 0 {
		bD = 1
		bE = bA
		goto au
	}
	Fn3722(m, H)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(H+788)))
	bD = base.B2i32(uint32(ae) <= uint32(bC+bB))
	bE = bC
au:
	bF = bD & base.B2i32(uint32(bE+-16384) <= uint32(ae))
at:
	m.G0 = ae
	if bF == 0 {
		goto A
	}
	goto z
as:
	c = l0 + 60
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if gc != 0 {
		goto e
	}
	b = l0 + 88
	e = l0 + 8
	aP = 0
	bH = f9
	n = bG
	aQ = aP
	aR = aP
	I = 1
	f = aP
av:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bI + 1
	if bI == 4000 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if J != 0 {
		goto aw
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2365(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ks = *(*int32)(unsafe.Add(a, _consts[0]))
	kt = Fn1132(m, ks)
	a = m.M
	goto e
D:
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	if gf == 0 {
		goto ax
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = gg
a:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bH
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = d + -1
	if f == 0 {
		goto ay
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if jC == 0 {
		goto az
	}
ay:
	Fn2365(m, n)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ge = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ge, 16915269)
	a = m.M
	goto D
aw:
	af = m.G0
	bJ = *(*int32)(unsafe.Add(a, uint32(J+788)))
	bK = 8192
	if uint32(bJ+bK) < uint32(af) {
		bO = 0
		goto aA
	}
	gd = *(*int32)(unsafe.Add(a, uint32(J+792)))
	if gd != 0 {
		bM = 1
		bN = bJ
		goto aB
	}
	Fn3722(m, J)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(J+788)))
	bM = base.B2i32(uint32(af) <= uint32(bL+bK))
	bN = bL
aB:
	bO = bM & base.B2i32(uint32(bN+-16384) <= uint32(af))
aA:
	m.G0 = af
	if bO == 0 {
		goto D
	}
	goto B
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = h + -1
	if f != I {
		bo = n
		fS = I
		goto aC
	}
	fR = Fn2364(m, n, I<<3)
	a = m.M
	if fR == 0 {
		goto C
	}
	bo = fR
	fS = I << 1
aC:
	*(*int32)(unsafe.Add(a, uint32(bo+aQ))) = i
	fT = 1
	kr = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = kr
	n = bo
	aQ = aQ + 4
	aR = aR + fT
	I = fS
	f = f + fT
	goto av
ax:
	bP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bP + 1
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if bP == 4000 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if K != 0 {
		goto aD
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if gj != 0 {
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gk = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bW != gk {
		aS = bW
		goto aE
	}
	gl = Fn64(m, l0)
	a = m.M
	if gl < 0 {
		goto aF
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aS = gm
aE:
	gn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bX = *(*int32)(unsafe.Add(a, uint32(gn+aS<<2)))
	gp = *(*int32)(unsafe.Add(a, uint32(bX)))
	if gp != 27 {
		bY = 0
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aS + 1
	bY = bX
aG:
	bZ = bY
aH:
	if bZ == 0 {
		goto j
	}
	b0 = Fn210(m, l0)
	a = m.M
	if b0 == 0 {
		goto j
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	p = Fn4698(m, gq, 8)
	a = m.M
	if p == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*int32)(unsafe.Add(a, uint32(p+4))) = b0
aI:
	if p == 0 {
		goto aJ
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)))
	if gr == 0 {
		k = p
		goto c
	}
aJ:
	b1 = 0
	gs = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = *(*int32)(unsafe.Add(a, uint32(gs+88)))
	if b2 == b1 {
		b3 = b1
		goto aK
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	b3 = gt
aK:
	if b3 == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gu = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = gu + -1
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gi = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, gi, 16915269)
	a = m.M
	goto F
aD:
	ag = m.G0
	bQ = *(*int32)(unsafe.Add(a, uint32(K+788)))
	bR = 8192
	if uint32(bQ+bR) < uint32(ag) {
		bV = 0
		goto aM
	}
	gh = *(*int32)(unsafe.Add(a, uint32(K+792)))
	if gh != 0 {
		bT = 1
		bU = bQ
		goto aN
	}
	Fn3722(m, K)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(K+788)))
	bT = base.B2i32(uint32(ag) <= uint32(bS+bR))
	bU = bS
aN:
	bV = bT & base.B2i32(uint32(bU+-16384) <= uint32(ag))
aM:
	m.G0 = ag
	if bV == 0 {
		goto F
	}
	goto E
aO:
	jB = *(*int32)(unsafe.Add(a, uint32(b)))
	fa = jB + -1
	if y != 0 {
		h = fa
		i = y
		goto b
	}
	d = fa
	goto a
c:
	jA = *(*int32)(unsafe.Add(a, uint32(b)))
	h = jA + -1
	i = k
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	gx = *(*int32)(unsafe.Add(a, uint32(c)))
	if gx != 0 {
		d = ah
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 1
	if ah == 4000 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if L != 0 {
		goto aP
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gw = *(*int32)(unsafe.Add(a, uint32(b)))
	b5 = gw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	ah = b5
	goto G
aF:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bZ = 0
	goto aH
aL:
	gv = *(*int32)(unsafe.Add(a, uint32(b)))
	b4 = gv + -1
	if p == 0 {
		ah = b4
		goto G
	}
	h = b4
	i = p
	goto b
I:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	if gA != 0 {
		al = aT
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aT + 1
	if aT == 4000 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if N != 0 {
		goto aQ
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gz = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, gz, 16915269)
	a = m.M
	goto I
aP:
	ai = m.G0
	b6 = *(*int32)(unsafe.Add(a, uint32(L+788)))
	b7 = 8192
	if uint32(b6+b7) < uint32(ai) {
		cb = 0
		goto aR
	}
	gy = *(*int32)(unsafe.Add(a, uint32(L+792)))
	if gy != 0 {
		b9 = 1
		ca = b6
		goto aS
	}
	Fn3722(m, L)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(L+788)))
	b9 = base.B2i32(uint32(ai) <= uint32(b8+b7))
	ca = b8
aS:
	cb = b9 & base.B2i32(uint32(ca+-16384) <= uint32(ai))
aR:
	m.G0 = ai
	if cb == 0 {
		goto I
	}
	goto H
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if g3 != 0 {
		d = am
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 1
	if am == 4000 {
		goto L
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if O != 0 {
		goto aT
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	gX = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = Fn4698(m, gX, 8)
	a = m.M
	if q == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	*(*int32)(unsafe.Add(a, uint32(q+4))) = cr
aV:
	if q == 0 {
		goto aW
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)))
	if gY == 0 {
		k = q
		goto c
	}
aW:
	ct = 0
	gZ = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = *(*int32)(unsafe.Add(a, uint32(gZ+88)))
	if cu == ct {
		cv = ct
		goto aX
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cu+4)))
	cv = g0
aX:
	if cv == 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g1 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	d = g1 + -1
	goto a
f:
	cs = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cs
	am = cs
	goto K
M:
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	if gD != 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ci != gE {
		aU = ci
		goto aZ
	}
	gF = Fn64(m, l0)
	a = m.M
	if gF < 0 {
		goto a0
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aU = gG
aZ:
	gH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(gH+aU<<2)))
	gI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if gI != 28 {
		ck = 0
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aU + 1
	ck = cj
a1:
	aV = ck
a2:
	if aV == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	cl = aW + 16
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+64))))
	if gJ&32 == 0 {
		goto a3
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if gK != 60 {
		goto l
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(aW+17))))
	if gL != 62 {
		goto l
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aW+18))))
	if gM != 0 {
		goto l
	}
	ak = 0
N:
	if ak != 0 {
		goto O
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if gQ != 0 {
		goto O
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = gR + -1
a4:
	cr = Fn210(m, l0)
	a = m.M
	if cr != 0 {
		goto aU
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)))
	al = gW
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	gC = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, gC, 16915269)
	a = m.M
	goto M
aQ:
	aj = m.G0
	cc = *(*int32)(unsafe.Add(a, uint32(N+788)))
	cd = 8192
	if uint32(cc+cd) < uint32(aj) {
		ch = 0
		goto a5
	}
	gB = *(*int32)(unsafe.Add(a, uint32(N+792)))
	if gB != 0 {
		cf = 1
		cg = cc
		goto a6
	}
	Fn3722(m, N)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(N+788)))
	cf = base.B2i32(uint32(aj) <= uint32(ce+cd))
	cg = ce
a6:
	ch = cf & base.B2i32(uint32(cg+-16384) <= uint32(aj))
a5:
	m.G0 = aj
	if ch == 0 {
		goto M
	}
	goto J
a7:
	gV = *(*int32)(unsafe.Add(a, uint32(b)))
	cq = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cq
	if ak != 0 {
		al = cq
		goto f
	}
	goto a4
k:
	gU = *(*int32)(unsafe.Add(a, uint32(b)))
	al = gU + -1
	goto f
a0:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aV = 0
	goto a2
O:
	cn = 0
	gS = *(*int32)(unsafe.Add(a, _consts[0]))
	co = *(*int32)(unsafe.Add(a, uint32(gS+88)))
	if co == cn {
		cp = cn
		goto a8
	}
	gT = *(*int32)(unsafe.Add(a, uint32(co+4)))
	cp = gT
a8:
	if cp == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto k
a3:
	gP = Fn12679(m, cl, 16999287)
	a = m.M
	ak = gP
	goto N
l:
	cm = 0
	gN = *(*int32)(unsafe.Add(a, _consts[2]))
	gO = Fn88(m, l0, gN, cm, 17050643, cm)
	a = m.M
	ak = -1
	goto N
aY:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)))
	cw = g2 + -1
	if q != 0 {
		h = cw
		i = q
		goto b
	}
	am = cw
	goto K
P:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if g6 != 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cD != g7 {
		aX = cD
		goto a9
	}
	g8 = Fn64(m, l0)
	a = m.M
	if g8 < 0 {
		goto ba
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = g9
a9:
	ha = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cE = *(*int32)(unsafe.Add(a, uint32(ha+aX<<2)))
	hb = *(*int32)(unsafe.Add(a, uint32(cE)))
	if hb != 29 {
		cF = 0
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aX + 1
	cF = cE
bb:
	cG = cF
bc:
	if cG == 0 {
		goto m
	}
	cH = Fn210(m, l0)
	a = m.M
	if cH == 0 {
		goto m
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = Fn4698(m, hc, 8)
	a = m.M
	if r == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 4
	*(*int32)(unsafe.Add(a, uint32(r+4))) = cH
bd:
	if r == 0 {
		goto be
	}
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	if hd == 0 {
		k = r
		goto c
	}
be:
	cI = 0
	he = *(*int32)(unsafe.Add(a, _consts[0]))
	cJ = *(*int32)(unsafe.Add(a, uint32(he+88)))
	if cJ == cI {
		cK = cI
		goto bf
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cJ+4)))
	cK = hf
bf:
	if cK == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
m:
	hg = *(*int32)(unsafe.Add(a, uint32(b)))
	cL = hg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	P = cL
bh:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	hi = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if hi == 0 {
		ap = P
		dc = cN
		goto Q
	}
	if cN != 0 {
		d = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 1
	if P == 4000 {
		goto R
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if Q != 0 {
		goto bi
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, g5, 16915269)
	a = m.M
	goto P
aT:
	an = m.G0
	cx = *(*int32)(unsafe.Add(a, uint32(O+788)))
	cy = 8192
	if uint32(cx+cy) < uint32(an) {
		cC = 0
		goto bj
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(O+792)))
	if g4 != 0 {
		cA = 1
		cB = cx
		goto bk
	}
	Fn3722(m, O)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(O+788)))
	cA = base.B2i32(uint32(an) <= uint32(cz+cy))
	cB = cz
bk:
	cC = cA & base.B2i32(uint32(cB+-16384) <= uint32(an))
bj:
	m.G0 = an
	if cC == 0 {
		goto P
	}
	goto L
bg:
	hh = *(*int32)(unsafe.Add(a, uint32(b)))
	cM = hh + -1
	if r != 0 {
		h = cM
		i = r
		goto b
	}
	P = cM
	goto bh
ba:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cG = 0
	goto bc
Q:
	if dc != 0 {
		d = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 1
	if ap == 4000 {
		goto S
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if R != 0 {
		goto bl
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	hl = *(*int32)(unsafe.Add(a, uint32(c)))
	if hl != 0 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hm = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cU != hm {
		aY = cU
		goto bm
	}
	hn = Fn64(m, l0)
	a = m.M
	if hn < 0 {
		goto bn
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aY = ho
bm:
	hp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(hp+aY<<2)))
	hq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if hq != 20 {
		cW = 0
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aY + 1
	cW = cV
bo:
	A = cW
bp:
	if A == 0 {
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hr = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if cX != hr {
		aZ = cX
		goto bq
	}
	hs = Fn64(m, l0)
	a = m.M
	if hs < 0 {
		goto br
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aZ = ht
bq:
	hu = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	cY = *(*int32)(unsafe.Add(a, uint32(hu+aZ<<2)))
	hv = *(*int32)(unsafe.Add(a, uint32(cY)))
	if hv != 21 {
		cZ = 0
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aZ + 1
	cZ = cY
bs:
	B = cZ
bt:
	if B == 0 {
		goto g
	}
	hw = *(*int32)(unsafe.Add(a, uint32(A+20)))
	hx = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if hw != hx {
		goto U
	}
	hy = *(*int32)(unsafe.Add(a, uint32(A+24)))
	hz = *(*int32)(unsafe.Add(a, uint32(B+16)))
	if hy != hz {
		goto U
	}
	c0 = 0
	hA = *(*int32)(unsafe.Add(a, _consts[2]))
	hB = *(*int32)(unsafe.Add(a, uint32(A+12)))
	c1 = 16
	c2 = *(*int32)(unsafe.Add(a, uint32(A+c1)))
	hC = *(*int32)(unsafe.Add(a, uint32(B+20)))
	c3 = *(*int32)(unsafe.Add(a, uint32(B+24)))
	hD = m.G0
	a0 = hD - c1
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = c0
	c4 = -5
	if c2 == c4 {
		goto bu
	}
	c5 = c2 + 1
bv:
	c6 = -5
	if c3 == c6 {
		goto bw
	}
	c7 = c3 + 1
bx:
	hE = Fn89(m, l0, hA, hB, c5, hC, c7, 16996521, c0)
	a = m.M
	m.G0 = a0 + 16
U:
	c8 = 0
	hF = *(*int32)(unsafe.Add(a, _consts[0]))
	c9 = *(*int32)(unsafe.Add(a, uint32(hF+88)))
	if c9 == c8 {
		da = c8
		goto by
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	da = hG
by:
	if da == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	hH = *(*int32)(unsafe.Add(a, uint32(b)))
	db = hH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = db
	hI = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = db
	dc = hI
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	hk = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, hk, 16915269)
	a = m.M
	goto T
bi:
	ao = m.G0
	cO = *(*int32)(unsafe.Add(a, uint32(Q+788)))
	cP = 8192
	if uint32(cO+cP) < uint32(ao) {
		cT = 0
		goto bz
	}
	hj = *(*int32)(unsafe.Add(a, uint32(Q+792)))
	if hj != 0 {
		cR = 1
		cS = cO
		goto bA
	}
	Fn3722(m, Q)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(Q+788)))
	cR = base.B2i32(uint32(ao) <= uint32(cQ+cP))
	cS = cQ
bA:
	cT = cR & base.B2i32(uint32(cS+-16384) <= uint32(ao))
bz:
	m.G0 = ao
	if cT == 0 {
		goto T
	}
	goto R
bn:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto bp
br:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	B = 0
	goto bt
bu:
	c5 = c4
	goto bv
bw:
	c7 = c6
	goto bx
V:
	hL = *(*int32)(unsafe.Add(a, uint32(c)))
	if hL != 0 {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	hM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dj != hM {
		a1 = dj
		goto bB
	}
	hN = Fn64(m, l0)
	a = m.M
	if hN < 0 {
		goto bC
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a1 = hO
bB:
	hP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dk = *(*int32)(unsafe.Add(a, uint32(hP+a1<<2)))
	hQ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if hQ != 20 {
		dl = 0
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a1 + 1
	dl = dk
bD:
	dm = dl
bE:
	if dm == 0 {
		goto n
	}
	dn = Fn210(m, l0)
	a = m.M
	if dn == 0 {
		goto n
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	s = Fn4698(m, hR, 8)
	a = m.M
	if s == 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 3
	*(*int32)(unsafe.Add(a, uint32(s+4))) = dn
bF:
	if s == 0 {
		goto bG
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)))
	if hS == 0 {
		k = s
		goto c
	}
bG:
	do = 0
	hT = *(*int32)(unsafe.Add(a, _consts[0]))
	dp = *(*int32)(unsafe.Add(a, uint32(hT+88)))
	if dp == do {
		dq = do
		goto bH
	}
	hU = *(*int32)(unsafe.Add(a, uint32(dp+4)))
	dq = hU
bH:
	if dq == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
n:
	hV = *(*int32)(unsafe.Add(a, uint32(b)))
	dr = hV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	ar = dr
bJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	hX = *(*int32)(unsafe.Add(a, uint32(c)))
	if hX != 0 {
		d = ar
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 1
	if ar == 4000 {
		goto W
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if S != 0 {
		goto bK
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	hK = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, hK, 16915269)
	a = m.M
	goto V
bl:
	aq = m.G0
	dd = *(*int32)(unsafe.Add(a, uint32(R+788)))
	de = 8192
	if uint32(dd+de) < uint32(aq) {
		di = 0
		goto bL
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(R+792)))
	if hJ != 0 {
		dg = 1
		dh = dd
		goto bM
	}
	Fn3722(m, R)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(R+788)))
	dg = base.B2i32(uint32(aq) <= uint32(df+de))
	dh = df
bM:
	di = dg & base.B2i32(uint32(dh+-16384) <= uint32(aq))
bL:
	m.G0 = aq
	if di == 0 {
		goto V
	}
	goto S
bI:
	hW = *(*int32)(unsafe.Add(a, uint32(b)))
	ds = hW + -1
	if s != 0 {
		h = ds
		i = s
		goto b
	}
	ar = ds
	goto bJ
bC:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dm = 0
	goto bE
X:
	h0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if h0 != 0 {
		goto o
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h1 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dz != h1 {
		a2 = dz
		goto bN
	}
	h2 = Fn64(m, l0)
	a = m.M
	if h2 < 0 {
		goto bO
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a2 = h3
bN:
	h4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dA = *(*int32)(unsafe.Add(a, uint32(h4+a2<<2)))
	h5 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if h5 != 30 {
		dB = 0
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a2 + 1
	dB = dA
bP:
	dC = dB
bQ:
	if dC == 0 {
		goto o
	}
	dD = Fn210(m, l0)
	a = m.M
	if dD == 0 {
		goto o
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = Fn4698(m, h6, 8)
	a = m.M
	if t == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 6
	*(*int32)(unsafe.Add(a, uint32(t+4))) = dD
bR:
	if t == 0 {
		goto bS
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if h7 == 0 {
		k = t
		goto c
	}
bS:
	dE = 0
	h8 = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = *(*int32)(unsafe.Add(a, uint32(h8+88)))
	if dF == dE {
		dG = dE
		goto bT
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(dF+4)))
	dG = h9
bT:
	if dG == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
o:
	ia = *(*int32)(unsafe.Add(a, uint32(b)))
	dH = ia + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dH
	at = dH
bV:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	if ic != 0 {
		d = at
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 1
	if at == 4000 {
		goto Y
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if T != 0 {
		goto bW
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	hZ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, hZ, 16915269)
	a = m.M
	goto X
bK:
	as = m.G0
	dt = *(*int32)(unsafe.Add(a, uint32(S+788)))
	du = 8192
	if uint32(dt+du) < uint32(as) {
		dy = 0
		goto bX
	}
	hY = *(*int32)(unsafe.Add(a, uint32(S+792)))
	if hY != 0 {
		dw = 1
		dx = dt
		goto bY
	}
	Fn3722(m, S)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(S+788)))
	dw = base.B2i32(uint32(as) <= uint32(dv+du))
	dx = dv
bY:
	dy = dw & base.B2i32(uint32(dx+-16384) <= uint32(as))
bX:
	m.G0 = as
	if dy == 0 {
		goto X
	}
	goto W
bU:
	ib = *(*int32)(unsafe.Add(a, uint32(b)))
	dI = ib + -1
	if t != 0 {
		h = dI
		i = t
		goto b
	}
	at = dI
	goto bV
bO:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dC = 0
	goto bQ
Z:
	ig = *(*int32)(unsafe.Add(a, uint32(c)))
	if ig != 0 {
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ih = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dP != ih {
		a3 = dP
		goto bZ
	}
	ii = Fn64(m, l0)
	a = m.M
	if ii < 0 {
		goto b0
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a3 = ij
bZ:
	ik = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ik+a3<<2)))
	il = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if il != 21 {
		dR = 0
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a3 + 1
	dR = dQ
b1:
	dS = dR
b2:
	if dS == 0 {
		goto p
	}
	dT = Fn210(m, l0)
	a = m.M
	if dT == 0 {
		goto p
	}
	im = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	u = Fn4698(m, im, 8)
	a = m.M
	if u == 0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 5
	*(*int32)(unsafe.Add(a, uint32(u+4))) = dT
b3:
	if u == 0 {
		goto b4
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	if in == 0 {
		k = u
		goto c
	}
b4:
	dU = 0
	io = *(*int32)(unsafe.Add(a, _consts[0]))
	dV = *(*int32)(unsafe.Add(a, uint32(io+88)))
	if dV == dU {
		dW = dU
		goto b5
	}
	ip = *(*int32)(unsafe.Add(a, uint32(dV+4)))
	dW = ip
b5:
	if dW == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
p:
	iq = *(*int32)(unsafe.Add(a, uint32(b)))
	dX = iq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	av = dX
b7:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	is = *(*int32)(unsafe.Add(a, uint32(c)))
	if is != 0 {
		d = av
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 1
	if av == 4000 {
		goto aa
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if U != 0 {
		goto b8
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ie = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ie, 16915269)
	a = m.M
	goto Z
bW:
	au = m.G0
	dJ = *(*int32)(unsafe.Add(a, uint32(T+788)))
	dK = 8192
	if uint32(dJ+dK) < uint32(au) {
		dO = 0
		goto b9
	}
	id = *(*int32)(unsafe.Add(a, uint32(T+792)))
	if id != 0 {
		dM = 1
		dN = dJ
		goto ca
	}
	Fn3722(m, T)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(T+788)))
	dM = base.B2i32(uint32(au) <= uint32(dL+dK))
	dN = dL
ca:
	dO = dM & base.B2i32(uint32(dN+-16384) <= uint32(au))
b9:
	m.G0 = au
	if dO == 0 {
		goto Z
	}
	goto Y
b6:
	ir = *(*int32)(unsafe.Add(a, uint32(b)))
	dY = ir + -1
	if u != 0 {
		h = dY
		i = u
		goto b
	}
	av = dY
	goto b7
b0:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dS = 0
	goto b2
ab:
	iv = *(*int32)(unsafe.Add(a, uint32(c)))
	if iv != 0 {
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d5 != iw {
		a4 = d5
		goto cb
	}
	ix = Fn64(m, l0)
	a = m.M
	if ix < 0 {
		goto cc
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a4 = iy
cb:
	iz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(iz+a4<<2)))
	iA = *(*int32)(unsafe.Add(a, uint32(d6)))
	if iA != 721 {
		d7 = 0
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a4 + 1
	d7 = d6
cd:
	d8 = d7
ce:
	if d8 == 0 {
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d9 != iB {
		a5 = d9
		goto cf
	}
	iC = Fn64(m, l0)
	a = m.M
	if iC < 0 {
		goto cg
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a5 = iD
cf:
	iE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ea = *(*int32)(unsafe.Add(a, uint32(iE+a5<<2)))
	iF = *(*int32)(unsafe.Add(a, uint32(ea)))
	if iF != 713 {
		eb = 0
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a5 + 1
	eb = ea
ch:
	ec = eb
ci:
	if ec == 0 {
		goto h
	}
	ed = Fn210(m, l0)
	a = m.M
	if ed == 0 {
		goto h
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = Fn4698(m, iG, 8)
	a = m.M
	if v == 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 10
	*(*int32)(unsafe.Add(a, uint32(v+4))) = ed
cj:
	if v == 0 {
		goto ck
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)))
	if iH == 0 {
		k = v
		goto c
	}
ck:
	ee = 0
	iI = *(*int32)(unsafe.Add(a, _consts[0]))
	ef = *(*int32)(unsafe.Add(a, uint32(iI+88)))
	if ef == ee {
		eg = ee
		goto cl
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ef+4)))
	eg = iJ
cl:
	if eg == 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
h:
	iK = *(*int32)(unsafe.Add(a, uint32(b)))
	eh = iK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eh
	ax = eh
cn:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	iM = *(*int32)(unsafe.Add(a, uint32(c)))
	if iM != 0 {
		d = ax
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 1
	if ax == 4000 {
		goto ac
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	if V != 0 {
		goto co
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	iu = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, iu, 16915269)
	a = m.M
	goto ab
b8:
	aw = m.G0
	dZ = *(*int32)(unsafe.Add(a, uint32(U+788)))
	d0 = 8192
	if uint32(dZ+d0) < uint32(aw) {
		d4 = 0
		goto cp
	}
	it = *(*int32)(unsafe.Add(a, uint32(U+792)))
	if it != 0 {
		d2 = 1
		d3 = dZ
		goto cq
	}
	Fn3722(m, U)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(U+788)))
	d2 = base.B2i32(uint32(aw) <= uint32(d1+d0))
	d3 = d1
cq:
	d4 = d2 & base.B2i32(uint32(d3+-16384) <= uint32(aw))
cp:
	m.G0 = aw
	if d4 == 0 {
		goto ab
	}
	goto aa
cm:
	iL = *(*int32)(unsafe.Add(a, uint32(b)))
	ei = iL + -1
	if v != 0 {
		h = ei
		i = v
		goto b
	}
	ax = ei
	goto cn
cc:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d8 = 0
	goto ce
cg:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ec = 0
	goto ci
ad:
	iP = *(*int32)(unsafe.Add(a, uint32(c)))
	if iP != 0 {
		goto q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	iQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ep != iQ {
		a6 = ep
		goto cr
	}
	iR = Fn64(m, l0)
	a = m.M
	if iR < 0 {
		goto cs
	}
	iS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a6 = iS
cr:
	iT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eq = *(*int32)(unsafe.Add(a, uint32(iT+a6<<2)))
	iU = *(*int32)(unsafe.Add(a, uint32(eq)))
	if iU != 713 {
		er = 0
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a6 + 1
	er = eq
ct:
	es = er
cu:
	if es == 0 {
		goto q
	}
	et = Fn210(m, l0)
	a = m.M
	if et == 0 {
		goto q
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = Fn4698(m, iV, 8)
	a = m.M
	if w == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 9
	*(*int32)(unsafe.Add(a, uint32(w+4))) = et
cv:
	if w == 0 {
		goto cw
	}
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if iW == 0 {
		k = w
		goto c
	}
cw:
	eu = 0
	iX = *(*int32)(unsafe.Add(a, _consts[0]))
	ev = *(*int32)(unsafe.Add(a, uint32(iX+88)))
	if ev == eu {
		ew = eu
		goto cx
	}
	iY = *(*int32)(unsafe.Add(a, uint32(ev+4)))
	ew = iY
cx:
	if ew == 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
q:
	iZ = *(*int32)(unsafe.Add(a, uint32(b)))
	ex = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ex
	az = ex
cz:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	i1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if i1 != 0 {
		d = az
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 1
	if az == 4000 {
		goto ae
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if W != 0 {
		goto cA
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	iO = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, iO, 16915269)
	a = m.M
	goto ad
co:
	ay = m.G0
	ej = *(*int32)(unsafe.Add(a, uint32(V+788)))
	ek = 8192
	if uint32(ej+ek) < uint32(ay) {
		eo = 0
		goto cB
	}
	iN = *(*int32)(unsafe.Add(a, uint32(V+792)))
	if iN != 0 {
		em = 1
		en = ej
		goto cC
	}
	Fn3722(m, V)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(V+788)))
	em = base.B2i32(uint32(ay) <= uint32(el+ek))
	en = el
cC:
	eo = em & base.B2i32(uint32(en+-16384) <= uint32(ay))
cB:
	m.G0 = ay
	if eo == 0 {
		goto ad
	}
	goto ac
cy:
	i0 = *(*int32)(unsafe.Add(a, uint32(b)))
	ey = i0 + -1
	if w != 0 {
		h = ey
		i = w
		goto b
	}
	az = ey
	goto cz
cs:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	es = 0
	goto cu
af:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if i4 != 0 {
		goto i
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eF != i5 {
		a7 = eF
		goto cD
	}
	i6 = Fn64(m, l0)
	a = m.M
	if i6 < 0 {
		goto cE
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = i7
cD:
	i8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(i8+a7<<2)))
	i9 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if i9 != 597 {
		eH = 0
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a7 + 1
	eH = eG
cF:
	eI = eH
cG:
	if eI == 0 {
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ja = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if eJ != ja {
		a8 = eJ
		goto cH
	}
	jb = Fn64(m, l0)
	a = m.M
	if jb < 0 {
		goto cI
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a8 = jc
cH:
	jd = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	eK = *(*int32)(unsafe.Add(a, uint32(jd+a8<<2)))
	je = *(*int32)(unsafe.Add(a, uint32(eK)))
	if je != 721 {
		eL = 0
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a8 + 1
	eL = eK
cJ:
	eM = eL
cK:
	if eM == 0 {
		goto i
	}
	eN = Fn210(m, l0)
	a = m.M
	if eN == 0 {
		goto i
	}
	eO = 8
	jf = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = Fn4698(m, jf, eO)
	a = m.M
	if x == 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eO
	*(*int32)(unsafe.Add(a, uint32(x+4))) = eN
cL:
	if x == 0 {
		goto cM
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)))
	if jg == 0 {
		k = x
		goto c
	}
cM:
	eP = 0
	jh = *(*int32)(unsafe.Add(a, _consts[0]))
	eQ = *(*int32)(unsafe.Add(a, uint32(jh+88)))
	if eQ == eP {
		eR = eP
		goto cN
	}
	ji = *(*int32)(unsafe.Add(a, uint32(eQ+4)))
	eR = ji
cN:
	if eR == 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
i:
	jj = *(*int32)(unsafe.Add(a, uint32(b)))
	eS = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eS
	aB = eS
cP:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	jl = *(*int32)(unsafe.Add(a, uint32(c)))
	if jl != 0 {
		d = aB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 1
	if aB == 4000 {
		goto ag
	}
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if X != 0 {
		goto cQ
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i3 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, i3, 16915269)
	a = m.M
	goto af
cA:
	aA = m.G0
	ez = *(*int32)(unsafe.Add(a, uint32(W+788)))
	eA = 8192
	if uint32(ez+eA) < uint32(aA) {
		eE = 0
		goto cR
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(W+792)))
	if i2 != 0 {
		eC = 1
		eD = ez
		goto cS
	}
	Fn3722(m, W)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(W+788)))
	eC = base.B2i32(uint32(aA) <= uint32(eB+eA))
	eD = eB
cS:
	eE = eC & base.B2i32(uint32(eD+-16384) <= uint32(aA))
cR:
	m.G0 = aA
	if eE == 0 {
		goto af
	}
	goto ae
cO:
	jk = *(*int32)(unsafe.Add(a, uint32(b)))
	eT = jk + -1
	if x != 0 {
		h = eT
		i = x
		goto b
	}
	aB = eT
	goto cP
cE:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eI = 0
	goto cG
cI:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	eM = 0
	goto cK
ah:
	jo = *(*int32)(unsafe.Add(a, uint32(c)))
	if jo != 0 {
		goto ai
	}
	jp = *(*int32)(unsafe.Add(a, uint32(e)))
	e0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e0 != jq {
		a9 = e0
		goto cT
	}
	jr = Fn64(m, l0)
	a = m.M
	if jr < 0 {
		goto cU
	}
	js = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a9 = js
cT:
	jt = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e1 = *(*int32)(unsafe.Add(a, uint32(jt+a9<<2)))
	ju = *(*int32)(unsafe.Add(a, uint32(e1)))
	if ju != 597 {
		e2 = 0
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a9 + 1
	e2 = e1
cV:
	e3 = e2
cW:
	if e3 == 0 {
		goto aj
	}
	e4 = Fn210(m, l0)
	a = m.M
	if e4 == 0 {
		goto aj
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = Fn4698(m, jv, 8)
	a = m.M
	if y == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 7
	*(*int32)(unsafe.Add(a, uint32(y+4))) = e4
cX:
	if y == 0 {
		goto cY
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)))
	if jw == 0 {
		k = y
		goto c
	}
cY:
	e5 = 0
	jx = *(*int32)(unsafe.Add(a, _consts[0]))
	e6 = *(*int32)(unsafe.Add(a, uint32(jx+88)))
	if e6 == e5 {
		e7 = e5
		goto cZ
	}
	jy = *(*int32)(unsafe.Add(a, uint32(e6+4)))
	e7 = jy
cZ:
	if e7 == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
ai:
	e8 = l0 + 88
	jz = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = jz + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = e9
	d = e9
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	jn = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, jn, 16915269)
	a = m.M
	goto ah
cQ:
	aC = m.G0
	eU = *(*int32)(unsafe.Add(a, uint32(X+788)))
	eV = 8192
	if uint32(eU+eV) < uint32(aC) {
		eZ = 0
		goto c0
	}
	jm = *(*int32)(unsafe.Add(a, uint32(X+792)))
	if jm != 0 {
		eX = 1
		eY = eU
		goto c1
	}
	Fn3722(m, X)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(X+788)))
	eX = base.B2i32(uint32(aC) <= uint32(eW+eV))
	eY = eW
c1:
	eZ = eX & base.B2i32(uint32(eY+-16384) <= uint32(aC))
c0:
	m.G0 = aC
	if eZ == 0 {
		goto ah
	}
	goto ag
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = jp
	goto ai
cU:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e3 = 0
	goto cW
az:
	jD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(f) < 1073741825 {
		goto c2
	}
	jE = Fn4137(m)
	a = m.M
	g = 0
r:
	if g == 0 {
		goto c3
	}
	if f < 1 {
		goto ak
	}
	if uint32(f) < 4 {
		ff = 0
		goto c4
	}
	fb = 0
	z = fb
	fc = fb
c5:
	aD = 4
	aE = g + aD
	jH = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = n + z
	jI = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(jH+z))) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	jK = *(*int32)(unsafe.Add(a, uint32(aF+aD)))
	*(*int32)(unsafe.Add(a, uint32(jJ+z+aD))) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(aE)))
	fd = 8
	jM = *(*int32)(unsafe.Add(a, uint32(aF+fd)))
	*(*int32)(unsafe.Add(a, uint32(jL+z+fd))) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(aE)))
	fe = 12
	jO = *(*int32)(unsafe.Add(a, uint32(aF+fe)))
	*(*int32)(unsafe.Add(a, uint32(jN+z+fe))) = jO
	bc = fc + aD
	if f&2147483644 != bc {
		z = z + 16
		fc = bc
		goto c5
	}
	if f&3 == 0 {
		goto ak
	}
	ff = bc
c4:
	aG = ff << 2
	fg = aR & 3
c6:
	fh = 4
	jP = *(*int32)(unsafe.Add(a, uint32(g+fh)))
	jQ = *(*int32)(unsafe.Add(a, uint32(n+aG)))
	*(*int32)(unsafe.Add(a, uint32(jP+aG))) = jQ
	fi = fg + -1
	if fi != 0 {
		aG = aG + fh
		fg = fi
		goto c6
	}
ak:
	Fn2365(m, n)
	a = m.M
	fj = l0 + 88
	jR = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = jR + fk
	bd = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if be+fk < bd {
		Y = bd
		goto al
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = be<<2 + jS + -4
	fl = be
c7:
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	fm = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(fm+-4) < 3 {
		goto c8
	}
	if fm != 0 {
		Y = bg
		goto al
	}
c8:
	fn = fl + -1
	if 0 < fn {
		bf = bf + -4
		fl = fn
		goto c7
	}
	Y = bg
al:
	if Y == 0 {
		o = bd
		goto d
	}
	jT = *(*int32)(unsafe.Add(a, uint32(Y+24)))
	jU = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	if g != 0 {
		goto c9
	}
	D = 0
da:
	jW = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Z = Fn3605(m, D, jW)
	a = m.M
	if Z == 0 {
		goto s
	}
	if D < 1 {
		goto s
	}
	fo = D & 3
	fp = 4
	fq = *(*int32)(unsafe.Add(a, uint32(g+fp)))
	if uint32(D) < uint32(fp) {
		fx = 0
		goto db
	}
	fr = 0
	aH = fr
	fs = fr
dc:
	aI = Z + aH
	ft = 8
	aJ = fq + aH
	jX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(aI+ft))) = jY
	fu = 12
	fv = 4
	jZ = *(*int32)(unsafe.Add(a, uint32(aJ+fv)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(aI+fu))) = j0
	fw = 16
	j1 = *(*int32)(unsafe.Add(a, uint32(aJ+ft)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(aI+fw))) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(aJ+fu)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(aI+20))) = j4
	bh = fs + fv
	if D&2147483644 != bh {
		aH = aH + fw
		fs = bh
		goto dc
	}
	if fo == 0 {
		goto s
	}
	fx = bh
db:
	fy = fx << 2
	bi = fy + Z + 8
	bj = fq + fy
	fz = fo
dd:
	j5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = j6
	fA = 4
	fB = fz + -1
	if fB != 0 {
		bi = bi + fA
		bj = bj + fA
		fz = fB
		goto dd
	}
s:
	if Z != 0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
de:
	if g != 0 {
		goto df
	}
	E = 0
dg:
	j8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aa = Fn3442(m, E, j8)
	a = m.M
	if aa == 0 {
		goto t
	}
	if E < 1 {
		goto t
	}
	fC = E & 3
	fD = 4
	fE = *(*int32)(unsafe.Add(a, uint32(g+fD)))
	if uint32(E) < uint32(fD) {
		fK = 0
		goto dh
	}
	fF = 0
	aK = fF
	fG = fF
di:
	aL = aa + aK
	fH = 8
	aM = fE + aK
	j9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	F = 4
	ka = *(*int32)(unsafe.Add(a, uint32(j9+F)))
	*(*int32)(unsafe.Add(a, uint32(aL+fH))) = ka
	fI = 12
	kb = *(*int32)(unsafe.Add(a, uint32(aM+F)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb+F)))
	*(*int32)(unsafe.Add(a, uint32(aL+fI))) = kc
	fJ = 16
	kd = *(*int32)(unsafe.Add(a, uint32(aM+fH)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd+F)))
	*(*int32)(unsafe.Add(a, uint32(aL+fJ))) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(aM+fI)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf+F)))
	*(*int32)(unsafe.Add(a, uint32(aL+20))) = kg
	bk = fG + F
	if E&2147483644 != bk {
		aK = aK + fJ
		fG = bk
		goto di
	}
	if fC == 0 {
		goto t
	}
	fK = bk
dh:
	fL = fK << 2
	bl = fL + aa + 8
	bm = fE + fL
	fM = fC
dj:
	kh = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = 4
	ki = *(*int32)(unsafe.Add(a, uint32(kh+bn)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ki
	fN = fM + -1
	if fN != 0 {
		bl = bl + bn
		bm = bm + bn
		fM = fN
		goto dj
	}
t:
	if aa != 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
dk:
	kj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aO != 0 {
		goto dl
	}
	kk = 0
	kl = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, kl, 16916661)
	a = m.M
	ab = kk
am:
	if ab == 0 {
		goto dm
	}
	km = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if km == 0 {
		o = ab
		goto d
	}
dm:
	fO = 0
	kn = *(*int32)(unsafe.Add(a, _consts[0]))
	fP = *(*int32)(unsafe.Add(a, uint32(kn+88)))
	if fP == fO {
		fQ = fO
		goto dn
	}
	ko = *(*int32)(unsafe.Add(a, uint32(fP+4)))
	fQ = ko
dn:
	if fQ == 0 {
		o = ab
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto x
c3:
	Fn2365(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	kp = *(*int32)(unsafe.Add(a, _consts[0]))
	kq = Fn1132(m, kp)
	a = m.M
	goto e
c2:
	if f != 0 {
		goto do
	}
	ba = 0
dp:
	if !(uint32(ba) < 4294967284) {
		jF = Fn4137(m)
		a = m.M
		g = 0
		goto r
	}
	bb = ba + 12
	C = Fn4698(m, jD, bb)
	a = m.M
	if C != 0 {
		goto dq
	}
	jG = Fn4137(m)
	a = m.M
	g = 0
	goto r
do:
	ba = f<<2 + -4
	goto dp
dq:
	if bb == 0 {
		goto dr
	}
	base.MemoryFill(m, C, int32(0), bb)
dr:
	*(*int32)(unsafe.Add(a, uint32(C+4))) = C + 8
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	g = C
	goto r
c9:
	jV = *(*int32)(unsafe.Add(a, uint32(g)))
	D = jV
	goto da
df:
	j7 = *(*int32)(unsafe.Add(a, uint32(g)))
	E = j7
	goto dg
dl:
	l = Fn4698(m, kj, 36)
	a = m.M
	if l == 0 {
		ab = 0
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 16
	*(*int32)(unsafe.Add(a, uint32(l+32))) = jT
	*(*int32)(unsafe.Add(a, uint32(l+28))) = jU
	*(*int32)(unsafe.Add(a, uint32(l+24))) = f4
	*(*int32)(unsafe.Add(a, uint32(l+20))) = f5
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aa
	*(*int32)(unsafe.Add(a, uint32(l+8))) = Z
	*(*int32)(unsafe.Add(a, uint32(l+4))) = aO
	ab = l
	goto am
	goto C
}
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ek, ir, e, is, el, em, bg, en, cn, eo, it, iu, c9, iv, iw, ix int32
	var I, iy, iz, iA, co, iB, ep, eq, er, es, iC, da, db, et, iD, cp int32
	var eu, ev, iE, ew, cq, ex, ey, ez, iF, eA, iG, eB, bh, b, f, iH int32
	var eC, cr, iI, iJ, iK, iL, iM, ae, eD, iN, eE, bi, dc, aB, d, j int32
	var J, iO, eF, cs, iP, iQ, iR, iS, iT, af, eG, iU, eH, bj, dd, aC int32
	var i, iV, eI, ct, iW, iX, iY, iZ, i0, ag, eJ, i1, eK, bk, de, aD int32
	var K, i2, i3, i4, aE, i5, i6, i7, i8, ah, eL, i9, eM, eN, eO, ai int32
	var eP, cu, aF, ja, df, cv, eQ, eR, cw, cx, eS, jb, eT, dg, jc, dh int32
	var eU, eV, di, dj, jd, eW, je, dk, cy, eX, eY, cz, cA, aG, eZ, jf int32
	var bl, e0, jg, dl, jh, ji, dm, jj, jk, dn, jl, jm, do, e1, e2, e3 int32
	var e4, e5, dp, dq, jn, e6, e7, jo, e8, e9, fa, aH, aI, aJ, fb, E int32
	var g, fc, jp, bm, fd, fe, bn, jq, bo, ff, fg, bp, jr, bq, fh, fi int32
	var br, js, fj, R, o, p, jt, cB, dr, ju, fk, fl, fm, ds, dt, cC int32
	var aK, aL, cD, fn, jv, fo, du, dv, aM, dw, bs, S, fp, jw, bt, fq int32
	var fr, bu, jx, bv, fs, ft, bw, jy, bx, fu, fv, by, jz, fw, T, q int32
	var r, jA, cE, dx, jB, fx, fy, fz, dy, dz, cF, aN, aO, cG, fA, jC int32
	var fB, dA, fC, jD, fD, jE, jF, jG, jH, jI, aj, fE, jJ, fF, bz, dB int32
	var aP, ak, cH, cI, jK, jL, fG, L, jM, jN, jO, jP, jQ, al, fH, jR int32
	var fI, bA, dC, aQ, fJ, dD, aR, jS, jT, jU, jV, am, fK, jW, fL, fM int32
	var fN, an, fO, fP, aS, cJ, fQ, fR, bB, fS, dE, fT, dF, fU, fV, fW int32
	var F, l, fX, jX, bC, fY, fZ, bD, jY, bE, f0, f1, bF, jZ, bG, f2 int32
	var f3, bH, j0, f4, U, s, t, j1, cK, dG, j2, f5, f6, f7, dH, dI int32
	var cL, aT, aU, cM, f8, j3, f9, dJ, j4, ga, j5, j6, j7, j8, j9, ao int32
	var gb, ka, gc, bI, dK, aV, kb, kc, kd, ke, ap, gd, kf, ge, gf, gg int32
	var V, dL, gh, aW, gi, bJ, W, gj, kg, bK, gk, gl, bL, kh, bM, gm int32
	var gn, bN, ki, bO, gp, gq, bP, kj, gr, X, u, v, kk, cN, dM, kl int32
	var gs, gt, gu, dN, dO, cO, aX, aY, cP, gv, km, gw, cQ, gx, aZ, gy int32
	var gz, kn, gA, N, ko, kp, kq, kr, ks, aq, gB, kt, gC, bQ, dP, a0 int32
	var ku, kv, kw, kx, ar, gD, ky, gE, gF, gG, Y, dQ, gH, kz, gI, gJ int32
	var dR, gK, gL, gM, gN, G, h, gO, kA, bR, gP, gQ, bS, kB, bT, gR int32
	var gS, bU, kC, bV, gT, gU, bW, kD, gV, Z, w, x, kE, cR, dS, kF int32
	var gW, gX, gY, dT, dU, cS, a1, a2, cT, gZ, kG, g0, dV, dW, dX, a3 int32
	var bX, aa, g1, kH, bY, g2, g3, bZ, kI, b0, g4, g5, b1, kJ, b2, g6 int32
	var g7, b3, kK, g8, ab, y, z, kL, cU, dY, kM, g9, ha, hb, dZ, d0 int32
	var cV, a4, a5, cW, hc, kN, hd, d1, he, b4, hf, kO, kP, kQ, a6, kR int32
	var kS, kT, kU, as, hg, kV, hh, hi, hj, at, k, hk, b5, O, hl, kW int32
	var b6, hm, hn, b7, kX, b8, ho, hp, b9, kY, ca, hq, hr, hs, cb, kZ int32
	var ht, ac, A, B, k0, cX, d2, k1, hu, hv, hw, d3, d4, cY, a7, a8 int32
	var cZ, hx, k2, hy, cc, d5, d6, hz, hA, hB, d7, hC, d8, hD, hE, au int32
	var c0, c1, k3, k4, hF, P, k5, k6, k7, k8, k9, av, hG, la, hH, cd int32
	var d9, a9, hI, c2, lb, lc, ld, ba, le, lf, lg, lh, aw, hJ, li, hK int32
	var hL, hM, bb, hN, hO, ce, ax, hP, hQ, cf, ea, hR, hS, eb, hT, ec int32
	var hU, hV, lj, hW, lk, ll, lm, ln, lo, ay, hX, lp, hY, cg, ed, bc int32
	var c3, bd, lq, lr, ls, lt, az, hZ, lu, h0, h1, h2, aA, n, c4, h3 int32
	var Q, h4, lv, ch, h5, h6, ci, lw, cj, h7, h8, ck, lx, cl, h9, ia int32
	var ib, cm, ly, ic, ad, C, D, lz, c5, ee, lA, id, ie, ig, ef, eg int32
	var c6, be, bf, c7, ih, lB, ii, c8, eh, ij, ei, ik, il, im, ej, in int32
	var c, lC, lD, io, ip, iq int32
	var H int64
	_, _, _, _ = ja, jK, kz, k3
	ek = 0
	ir = m.G0
	e = ir - 112
	m.G0 = e
	if l3 == ek {
		el = ek
		goto ax
	}
	is = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	el = is
ax:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = em
	H = 0
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = em
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = H
	if l3 != 0 {
		goto aa
	}
	if l1 == 0 {
		goto aa
	}
	if l2&-2 == 2 {
		cn = l1
		goto ay
	}
aa:
	bg = 0
	en = Fn4244(m, l1, l2, bg, l3, 20154976, 2, 3, bg, bg, e+100)
	a = m.M
	if en == bg {
		c = bg
		goto a
	}
	cn = en
ay:
	eo = 0
	it = *(*int32)(unsafe.Add(a, uint32(cn)))
	iu = Fn516(m, it, e+56, eo)
	a = m.M
	if iu != 0 {
		c = eo
		goto a
	}
	c9 = 0
	iv = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	iw = Fn516(m, iv, e+8, c9)
	a = m.M
	if iw != 0 {
		c = c9
		goto a
	}
	if el+l2 == 2 {
		bh = -1
		goto ab
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cn+8)))
	I = Fn507(m, ix)
	a = m.M
	if I == 0 {
		goto az
	}
	if I != 0 {
		goto aA
	}
	Fn4147(m, 16960771, 714)
	a = m.M
ac:
	ew = -1
aB:
	cq = ew
ad:
	ex = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ex {
		goto ae
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ey
	if ey != 0 {
		goto ae
	}
	Fn2144(m, I)
	a = m.M
ae:
	if cq != -1 {
		bh = cq
		goto ab
	}
az:
	ez = 0
	iF = *(*int32)(unsafe.Add(a, _consts[0]))
	eA = *(*int32)(unsafe.Add(a, uint32(iF+88)))
	if eA == ez {
		eB = ez
		goto aC
	}
	iG = *(*int32)(unsafe.Add(a, uint32(eA+4)))
	eB = iG
aC:
	if eB != 0 {
		c = c9
		goto a
	}
	bh = -1
ab:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if f <= b {
		goto aD
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if iH != 20154224 {
		goto aE
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eC <= 1073741823 {
		goto aF
	}
	c = l0
a:
	lC = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if lC == 0 {
		goto aG
	}
	Fn515(m, e+56)
	a = m.M
aG:
	lD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if lD == 0 {
		goto aH
	}
	Fn515(m, e+8)
	a = m.M
aH:
	m.G0 = e + 112
	return c
aA:
	iy = *(*int32)(unsafe.Add(a, uint32(I+4)))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy+87))))
	if iz&1 == 0 {
		iA = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, iA, 16951298)
		a = m.M
		goto ac
	}
	co = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if !(15 < uint32(co)) {
		iB = *(*int32)(unsafe.Add(a, uint32(I+12)))
		cq = iB * (1 - co&3)
		goto ad
	}
	ep = 3
	eq = int32(uint32(co) >> (uint(ep) % 32))
	er = co & ep
	es = eq<<2 + I
	iC = *(*int32)(unsafe.Add(a, uint32(es+8)))
	da = iC
	db = es + 4
	et = eq + -1
aI:
	if 3 < uint32(da) {
		goto B
	}
	iD = *(*int32)(unsafe.Add(a, uint32(db)))
	cp = iD | da<<30
	eu = et + -1
	if 0 < eu {
		da = cp
		db = db + -4
		et = eu
		goto aI
	}
	if cp < 0 {
		goto aJ
	}
	cq = cp * (1 - er)
	goto ad
B:
	iE = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, iE, 16803312)
	a = m.M
	goto ac
aJ:
	if uint32(er) < 2 {
		goto B
	}
	ev = -2147483648
	if cp == ev {
		ew = ev
		goto aB
	}
	goto B
aD:
	d = *(*int32)(unsafe.Add(a, uint32(e)+16))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if 0 <= bh {
		goto aK
	}
	i = 2147483647
aL:
	if f != 0 {
		goto aM
	}
	if d != 0 {
		goto aN
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if iV != 20154224 {
		goto aO
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eI <= 1073741823 {
		goto aP
	}
	c = l0
	goto a
aE:
	cr = l0 + 16
	if -1 < b {
		goto aQ
	}
	iI = 0
	iJ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, iJ, 16907759)
	a = m.M
	aB = iI
j:
	c = aB
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eC + 1
	c = l0
	goto a
aQ:
	if cr == 0 {
		goto aR
	}
	if b == 1 {
		iK = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
		aB = iK*24 + 20268852
		goto j
	}
aR:
	if b == 0 {
		aB = 20268832
		goto j
	}
	if !(uint32(b) < 2147483631) {
		iL = 0
		iM = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, iM, 16928966)
		a = m.M
		aB = iL
		goto j
	}
	ae = Fn2372(m, b+17)
	a = m.M
	if ae == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = 20154224
	eD = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < eD {
		goto aT
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = eD + 1
aT:
	Fn2197(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = b
	iN = 0
	*(*uint8)(unsafe.Add(a, uint32(ae+b+16))) = uint8(iN)
	bi = ae
aU:
	if cr == 0 {
		dc = bi
		goto C
	}
	if b == 0 {
		dc = bi
		goto C
	}
	base.MemoryCopy(m, bi+16, cr, b)
	aB = bi
	goto j
C:
	aB = dc
	goto j
aS:
	eE = Fn4137(m)
	a = m.M
	if eE != 0 {
		bi = eE
		goto aU
	}
	dc = 0
	goto C
aK:
	if bh != 0 {
		i = bh
		goto aL
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if iO != 20154224 {
		goto aV
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eF <= 1073741823 {
		goto aW
	}
	c = l0
	goto a
aV:
	cs = l0 + 16
	if -1 < b {
		goto aX
	}
	iP = 0
	iQ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, iQ, 16907759)
	a = m.M
	aC = iP
k:
	c = aC
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eF + 1
	c = l0
	goto a
aX:
	if cs == 0 {
		goto aY
	}
	if b == 1 {
		iR = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
		aC = iR*24 + 20268852
		goto k
	}
aY:
	if b == 0 {
		aC = 20268832
		goto k
	}
	if !(uint32(b) < 2147483631) {
		iS = 0
		iT = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, iT, 16928966)
		a = m.M
		aC = iS
		goto k
	}
	af = Fn2372(m, b+17)
	a = m.M
	if af == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(af+4))) = 20154224
	eG = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < eG {
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = eG + 1
a0:
	Fn2197(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(af+8))) = b
	iU = 0
	*(*uint8)(unsafe.Add(a, uint32(af+b+16))) = uint8(iU)
	bj = af
a1:
	if cs == 0 {
		dd = bj
		goto D
	}
	if b == 0 {
		dd = bj
		goto D
	}
	base.MemoryCopy(m, bj+16, cs, b)
	aC = bj
	goto k
D:
	aC = dd
	goto k
aZ:
	eH = Fn4137(m)
	a = m.M
	if eH != 0 {
		bj = eH
		goto a1
	}
	dd = 0
	goto D
aM:
	if d != 0 {
		goto a2
	}
	if f != 1 {
		goto a3
	}
	E = l0 + 16
	g = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	fc = 0
	if E&3 == fc {
		goto af
	}
	if b == 0 {
		goto af
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if jp != g&255 {
		goto a4
	}
	aK = E
	aL = b
l:
	cD = aK
	fn = aL
a5:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if jv != g&255 {
		goto a6
	}
	du = cD
a7:
	if du == 0 {
		goto a8
	}
	dv = E + b
	if i == 1 {
		c3 = i
		goto ag
	}
	aM = du
	dw = 1
a9:
	bs = aM + 1
	S = dv - bs
	fp = 0
	if bs&3 == fp {
		goto ah
	}
	if S == 0 {
		goto ah
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if jw != g&255 {
		goto ba
	}
	aN = bs
	aO = S
m:
	cG = aN
	fA = aO
bb:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if jC != g&255 {
		goto bc
	}
	dA = cG
bd:
	if dA != 0 {
		goto be
	}
	c3 = dw
ag:
	bd = b - c3
	if -1 < bd {
		goto bf
	}
	lq = 0
	lr = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, lr, 16907759)
	a = m.M
	aA = lq
E:
	if aA == 0 {
		c = 0
		goto a
	}
	n = E
	c4 = aA + 16
	h3 = c3 + 1
bg:
	Q = dv - n
	h4 = 0
	if n&3 == h4 {
		goto ai
	}
	if Q == 0 {
		goto ai
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if lv != g&255 {
		goto bh
	}
	be = n
	bf = Q
n:
	c7 = be
	ih = bf
bi:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if lB != g&255 {
		goto bj
	}
	c8 = c7
bk:
	if c8 == 0 {
		im = n
		ej = Q
		in = c4
		goto bl
	}
	eh = c8 - n
	if eh == 0 {
		goto bm
	}
	base.MemoryCopy(m, c4, n, eh)
bm:
	ij = 1
	ei = c8 + ij
	ik = c4 + eh
	il = h3 + -1
	if ij < il {
		n = ei
		c4 = ik
		h3 = il
		goto bg
	}
	im = ei
	ej = dv - ei
	in = ik
bl:
	if ej != 0 {
		goto bn
	}
	c = aA
	goto a
aN:
	if b < i {
		goto bo
	}
	K = i
bp:
	i2 = base.I32_div_s(b^2147483647, K)
	if d <= i2 {
		goto bq
	}
	i3 = 0
	i4 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, i4, 16900385)
	a = m.M
	c = i3
	goto a
aO:
	ct = l0 + 16
	if -1 < b {
		goto br
	}
	iW = 0
	iX = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, iX, 16907759)
	a = m.M
	aD = iW
o:
	c = aD
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = eI + 1
	c = l0
	goto a
br:
	if ct == 0 {
		goto bs
	}
	if b == 1 {
		iY = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
		aD = iY*24 + 20268852
		goto o
	}
bs:
	if b == 0 {
		aD = 20268832
		goto o
	}
	if !(uint32(b) < 2147483631) {
		iZ = 0
		i0 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, i0, 16928966)
		a = m.M
		aD = iZ
		goto o
	}
	ag = Fn2372(m, b+17)
	a = m.M
	if ag == 0 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(ag+4))) = 20154224
	eJ = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < eJ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = eJ + 1
bu:
	Fn2197(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ag+8))) = b
	i1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+b+16))) = uint8(i1)
	bk = ag
bv:
	if ct == 0 {
		de = bk
		goto F
	}
	if b == 0 {
		de = bk
		goto F
	}
	base.MemoryCopy(m, bk+16, ct, b)
	aD = bk
	goto o
F:
	aD = de
	goto o
bt:
	eK = Fn4137(m)
	a = m.M
	if eK != 0 {
		bk = eK
		goto bv
	}
	de = 0
	goto F
bq:
	aE = K*d + b
	if -1 < aE {
		goto bw
	}
	i5 = 0
	i6 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, i6, 16907759)
	a = m.M
	ai = i5
G:
	if ai == 0 {
		c = 0
		goto a
	}
	eP = 16
	cu = ai + eP
	aF = l0 + eP
	if d < 2 {
		goto bx
	}
	ja = base.B2i32(d == 0)
	if d == 0 {
		goto by
	}
	base.MemoryCopy(m, cu, j, d)
by:
	df = cu + d
	if 2 <= K {
		goto bz
	}
	aH = df
	aI = aF
	aJ = 0
p:
	fb = b - aJ
	if fb != 0 {
		goto bA
	}
	c = ai
	goto a
bo:
	K = b + 1
	goto bp
bw:
	if aE == 0 {
		ai = 20268832
		goto G
	}
	if !(uint32(aE) < 2147483631) {
		i7 = 0
		i8 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, i8, 16928966)
		a = m.M
		ai = i7
		goto G
	}
	ah = Fn2372(m, aE+17)
	a = m.M
	if ah == 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = 20154224
	eL = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < eL {
		goto bC
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = eL + 1
bC:
	Fn2197(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ah+8))) = aE
	i9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+aE+16))) = uint8(i9)
	eN = ah
bD:
	eO = eN
bE:
	ai = eO
	goto G
bB:
	eM = Fn4137(m)
	a = m.M
	if eM != 0 {
		eN = eM
		goto bD
	}
	eO = 0
	goto bE
bx:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(je)
	dk = cu + d
	if 2 <= K {
		goto bF
	}
	aH = dk
	aI = aF
	aJ = 0
	goto p
bz:
	cv = K + -1
	if K == 2 {
		di = df
		dj = aF
		goto bG
	}
	eQ = 1
	eR = d + eQ
	cw = df
	cx = aF
	eS = cv & -2
bH:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(jb)
	eT = cw + 1
	if d == 0 {
		goto bI
	}
	base.MemoryCopy(m, eT, j, d)
bI:
	dg = cw + eR
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(cx+1))))
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(jc)
	if d == 0 {
		goto bJ
	}
	base.MemoryCopy(m, dg+1, j, d)
bJ:
	dh = cx + 2
	eU = eS + -2
	if eU != 0 {
		cw = dg + eR
		cx = dh
		eS = eU
		goto bH
	}
	eV = eT + d + d + 1
	if cv&eQ == 0 {
		aH = eV
		aI = dh
		aJ = cv
		goto p
	}
	di = eV
	dj = dh
bG:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(jd)
	eW = di + 1
	if d == 0 {
		goto bK
	}
	base.MemoryCopy(m, eW, j, d)
bK:
	aH = eW + d
	aI = dj + 1
	aJ = cv
	goto p
bF:
	cy = K + -1
	eX = 3
	eY = cy & eX
	if uint32(K+-2) < uint32(eX) {
		e3 = dk
		e4 = aF
		goto bL
	}
	cz = d + 1
	cA = dk
	aG = aF
	eZ = cy & -4
bM:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(jf)
	bl = 1
	e0 = cA + bl
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(e0))) = uint8(jg)
	dl = cA + cz
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(aG+bl))))
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(jh)
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(dl+bl))) = uint8(ji)
	dm = dl + cz
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(aG+2))))
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(jj)
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(dm+bl))) = uint8(jk)
	dn = dm + cz
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aG+3))))
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(jl)
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(dn+bl))) = uint8(jm)
	do = aG + 4
	e1 = eZ + -4
	if e1 != 0 {
		cA = dn + cz
		aG = do
		eZ = e1
		goto bM
	}
	e2 = e0 + d + d + d + d + 3
	if eY == 0 {
		aH = e2
		aI = do
		aJ = cy
		goto p
	}
	e3 = e2
	e4 = do
bL:
	e5 = eY
	dp = e3
	dq = e4
bN:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	*(*uint8)(unsafe.Add(a, uint32(dp))) = uint8(jn)
	e6 = 1
	e7 = dp + e6
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(e7))) = uint8(jo)
	e8 = dq + e6
	e9 = e7 + d
	fa = e5 + -1
	if fa != 0 {
		e5 = fa
		dp = e9
		dq = e8
		goto bN
	}
	aH = e9
	aI = e8
	aJ = cy
	goto p
bA:
	base.MemoryCopy(m, aH, aI, fb)
	c = ai
	goto a
a2:
	if d != f {
		goto bO
	}
	if f != 1 {
		goto bP
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	F = l0 + 16
	l = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	fX = 0
	if F&3 == fX {
		goto aj
	}
	if b == 0 {
		goto aj
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if jX != l&255 {
		goto bQ
	}
	aT = F
	aU = b
q:
	cM = aT
	f8 = aU
bR:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if j3 != l&255 {
		goto bS
	}
	dJ = cM
bT:
	if dJ != 0 {
		goto bU
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j4 != 20154224 {
		goto bV
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ga <= 1073741823 {
		goto bW
	}
	c = l0
	goto a
a3:
	ak = l0 + 16
	if b < 0 {
		goto bX
	}
	cH = 0
	cI = Fn761(m, ak, b, J, f, i, cH)
	a = m.M
	jK = base.B2i32(cH < cI)
	if cH < cI {
		goto bY
	}
bX:
	jL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if jL != 20154224 {
		goto bZ
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fG <= 1073741823 {
		goto b0
	}
	c = l0
	goto a
a8:
	jD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if jD != 20154224 {
		goto b1
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fD <= 1073741823 {
		goto b2
	}
	c = l0
	goto a
H:
	du = 0
	goto a7
b:
	if R == 0 {
		goto H
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if jt == g&255 {
		dt = o
		cC = p
		goto ak
	}
	if uint32(p) < 4 {
		dt = o
		cC = p
		goto ak
	}
	cB = o
	dr = p
b3:
	ju = *(*int32)(unsafe.Add(a, uint32(cB)))
	fk = ju ^ g&255*16843009
	fl = -2139062144
	if (16843008-fk|fk)&fl != fl {
		aK = cB
		aL = dr
		goto l
	}
	fm = cB + 4
	ds = dr + -4
	if 3 < uint32(ds) {
		cB = fm
		dr = ds
		goto b3
	}
	dt = fm
	cC = ds
ak:
	if cC == 0 {
		goto H
	}
	aK = dt
	aL = cC
	goto l
af:
	R = base.B2i32(b != fc)
	o = E
	p = b
	goto b
a4:
	bm = b + -1
	fd = 0
	fe = base.B2i32(bm != fd)
	bn = l0 + 17
	if bn&3 == fd {
		R = fe
		o = bn
		p = bm
		goto b
	}
	if bm == 0 {
		R = fe
		o = bn
		p = bm
		goto b
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if jq == g&255 {
		aK = bn
		aL = bm
		goto l
	}
	bo = b + -2
	ff = 0
	fg = base.B2i32(bo != ff)
	bp = l0 + 18
	if bp&3 == ff {
		R = fg
		o = bp
		p = bo
		goto b
	}
	if bo == 0 {
		R = fg
		o = bp
		p = bo
		goto b
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if jr == g&255 {
		aK = bp
		aL = bo
		goto l
	}
	bq = b + -3
	fh = 0
	fi = base.B2i32(bq != fh)
	br = l0 + 19
	if br&3 == fh {
		R = fi
		o = br
		p = bq
		goto b
	}
	if bq == 0 {
		R = fi
		o = br
		p = bq
		goto b
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if js == g&255 {
		aK = br
		aL = bq
		goto l
	}
	fj = b + -4
	R = base.B2i32(fj != 0)
	o = l0 + 20
	p = fj
	goto b
a6:
	fo = fn + -1
	if fo != 0 {
		cD = cD + 1
		fn = fo
		goto a5
	}
	goto H
be:
	fC = dw + 1
	if i != fC {
		aM = dA
		dw = fC
		goto a9
	}
	c3 = i
	goto ag
I:
	dA = 0
	goto bd
c:
	if T == 0 {
		goto I
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if jA == g&255 {
		dz = q
		cF = r
		goto al
	}
	if uint32(r) < 4 {
		dz = q
		cF = r
		goto al
	}
	cE = q
	dx = r
b4:
	jB = *(*int32)(unsafe.Add(a, uint32(cE)))
	fx = jB ^ g&255*16843009
	fy = -2139062144
	if (16843008-fx|fx)&fy != fy {
		aN = cE
		aO = dx
		goto m
	}
	fz = cE + 4
	dy = dx + -4
	if 3 < uint32(dy) {
		cE = fz
		dx = dy
		goto b4
	}
	dz = fz
	cF = dy
al:
	if cF == 0 {
		goto I
	}
	aN = dz
	aO = cF
	goto m
ah:
	T = base.B2i32(S != fp)
	q = bs
	r = S
	goto c
ba:
	bt = S + -1
	fq = 0
	fr = base.B2i32(bt != fq)
	bu = aM + 2
	if bu&3 == fq {
		T = fr
		q = bu
		r = bt
		goto c
	}
	if bt == 0 {
		T = fr
		q = bu
		r = bt
		goto c
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if jx == g&255 {
		aN = bu
		aO = bt
		goto m
	}
	bv = S + -2
	fs = 0
	ft = base.B2i32(bv != fs)
	io = 3
	bw = aM + io
	if bw&io == fs {
		T = ft
		q = bw
		r = bv
		goto c
	}
	if bv == 0 {
		T = ft
		q = bw
		r = bv
		goto c
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if jy == g&255 {
		aN = bw
		aO = bv
		goto m
	}
	bx = S + -3
	fu = 0
	fv = base.B2i32(bx != fu)
	by = aM + 4
	if by&3 == fu {
		T = fv
		q = by
		r = bx
		goto c
	}
	if bx == 0 {
		T = fv
		q = by
		r = bx
		goto c
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if jz == g&255 {
		aN = by
		aO = bx
		goto m
	}
	fw = S + -4
	T = base.B2i32(fw != 0)
	q = aM + 5
	r = fw
	goto c
bc:
	fB = fA + -1
	if fB != 0 {
		cG = cG + 1
		fA = fB
		goto bb
	}
	goto I
b1:
	if -1 < b {
		goto b5
	}
	jE = 0
	jF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, jF, 16907759)
	a = m.M
	aP = jE
r:
	c = aP
	goto a
b2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = fD + 1
	c = l0
	goto a
b5:
	if E == 0 {
		goto b6
	}
	if b == 1 {
		jG = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
		aP = jG*24 + 20268852
		goto r
	}
b6:
	if b == 0 {
		aP = 20268832
		goto r
	}
	if !(uint32(b) < 2147483631) {
		jH = 0
		jI = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, jI, 16928966)
		a = m.M
		aP = jH
		goto r
	}
	aj = Fn2372(m, b+17)
	a = m.M
	if aj == 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = 20154224
	fE = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < fE {
		goto b8
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = fE + 1
b8:
	Fn2197(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = b
	jJ = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+b+16))) = uint8(jJ)
	bz = aj
b9:
	if E == 0 {
		dB = bz
		goto J
	}
	if b == 0 {
		dB = bz
		goto J
	}
	base.MemoryCopy(m, bz+16, E, b)
	aP = bz
	goto r
J:
	aP = dB
	goto r
b7:
	fF = Fn4137(m)
	a = m.M
	if fF != 0 {
		bz = fF
		goto b9
	}
	dB = 0
	goto J
bY:
	fJ = 0
	if cH < cI {
		goto ca
	}
	dD = fJ
cb:
	aR = b - dD*f
	if -1 < aR {
		goto cc
	}
	jS = 0
	jT = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, jT, 16907759)
	a = m.M
	an = jS
K:
	if an == 0 {
		c = fJ
		goto a
	}
	fO = ak + b
	fP = dD + 1
	aS = ak
	cJ = an + 16
cd:
	fQ = fO - aS
	fR = -1
	bB = Fn761(m, aS, fQ, J, f, fR, 1)
	a = m.M
	if bB == fR {
		dF = fQ
		fU = aS
		fV = cJ
		goto ce
	}
	if bB == 0 {
		goto cf
	}
	base.MemoryCopy(m, cJ, aS, bB)
cf:
	fS = cJ + bB
	dE = aS + bB + f
	fT = fP + -1
	if 1 < fT {
		fP = fT
		aS = dE
		cJ = fS
		goto cd
	}
	dF = fO - dE
	fU = dE
	fV = fS
ce:
	if dF != 0 {
		goto cg
	}
	c = an
	goto a
bZ:
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < L {
		goto ch
	}
	jM = 0
	jN = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, jN, 16907759)
	a = m.M
	aQ = jM
s:
	c = aQ
	goto a
b0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = fG + 1
	c = l0
	goto a
ch:
	if ak == 0 {
		goto ci
	}
	if L == 1 {
		jO = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
		aQ = jO*24 + 20268852
		goto s
	}
ci:
	if L == 0 {
		aQ = 20268832
		goto s
	}
	if !(uint32(L) < 2147483631) {
		jP = 0
		jQ = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, jQ, 16928966)
		a = m.M
		aQ = jP
		goto s
	}
	al = Fn2372(m, L+17)
	a = m.M
	if al == 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(al+4))) = 20154224
	fH = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < fH {
		goto ck
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = fH + 1
ck:
	Fn2197(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(al+8))) = L
	jR = 0
	*(*uint8)(unsafe.Add(a, uint32(al+L+16))) = uint8(jR)
	bA = al
cl:
	if ak == 0 {
		dC = bA
		goto L
	}
	if L == 0 {
		dC = bA
		goto L
	}
	base.MemoryCopy(m, bA+16, ak, L)
	aQ = bA
	goto s
L:
	aQ = dC
	goto s
cj:
	fI = Fn4137(m)
	a = m.M
	if fI != 0 {
		bA = fI
		goto cl
	}
	dC = 0
	goto L
ca:
	dD = cI
	goto cb
cc:
	if aR == 0 {
		an = 20268832
		goto K
	}
	if !(uint32(aR) < 2147483631) {
		jU = 0
		jV = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, jV, 16928966)
		a = m.M
		an = jU
		goto K
	}
	am = Fn2372(m, aR+17)
	a = m.M
	if am == 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(am+4))) = 20154224
	fK = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < fK {
		goto cn
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = fK + 1
cn:
	Fn2197(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(am+8))) = aR
	jW = 0
	*(*uint8)(unsafe.Add(a, uint32(am+aR+16))) = uint8(jW)
	fM = am
co:
	fN = fM
cp:
	an = fN
	goto K
cm:
	fL = Fn4137(m)
	a = m.M
	if fL != 0 {
		fM = fL
		goto co
	}
	fN = 0
	goto cp
cg:
	base.MemoryCopy(m, fV, fU, dF)
	c = an
	goto a
bO:
	if f != 1 {
		goto cq
	}
	G = l0 + 16
	h = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	gO = 0
	if G&3 == gO {
		goto am
	}
	if b == 0 {
		goto am
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if kA != h&255 {
		goto cr
	}
	a1 = G
	a2 = b
t:
	cT = a1
	gZ = a2
cs:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if kG != h&255 {
		goto ct
	}
	dV = cT
cu:
	if dV == 0 {
		goto cv
	}
	dW = G + b
	if i == 1 {
		b4 = i
		goto an
	}
	dX = 1
	a3 = dV
cw:
	bX = a3 + 1
	aa = dW - bX
	g1 = 0
	if bX&3 == g1 {
		goto ao
	}
	if aa == 0 {
		goto ao
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if kH != h&255 {
		goto cx
	}
	a4 = bX
	a5 = aa
u:
	cW = a4
	hc = a5
cy:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if kN != h&255 {
		goto cz
	}
	d1 = cW
cA:
	if d1 != 0 {
		goto cB
	}
	b4 = dX
an:
	hf = d + -1
	kO = base.I32_div_s(b^2147483647, b4)
	if hf <= kO {
		goto cC
	}
	kP = 0
	kQ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, kQ, 16900385)
	a = m.M
	c = kP
	goto a
bP:
	aZ = l0 + 16
	gy = -1
	gz = Fn761(m, aZ, b, J, f, gy, 1)
	a = m.M
	if gz != gy {
		goto cD
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if kn != 20154224 {
		goto cE
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if gA <= 1073741823 {
		goto cF
	}
	c = l0
	goto a
bU:
	if -1 < b {
		goto cG
	}
	kb = 0
	kc = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, kc, 16907759)
	a = m.M
	V = kb
M:
	if V == 0 {
		c = 0
		goto a
	}
	dL = V + 16
	if b == 0 {
		goto cH
	}
	base.MemoryCopy(m, dL, F, b)
cH:
	gh = dL + (dJ - F)
	*(*uint8)(unsafe.Add(a, uint32(gh))) = uint8(fW)
	if 2 <= uint32(i) {
		goto cI
	}
	c = V
	goto a
N:
	dJ = 0
	goto bT
d:
	if U == 0 {
		goto N
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if j1 == l&255 {
		dI = s
		cL = t
		goto ap
	}
	if uint32(t) < 4 {
		dI = s
		cL = t
		goto ap
	}
	cK = s
	dG = t
cJ:
	j2 = *(*int32)(unsafe.Add(a, uint32(cK)))
	f5 = j2 ^ l&255*16843009
	f6 = -2139062144
	if (16843008-f5|f5)&f6 != f6 {
		aT = cK
		aU = dG
		goto q
	}
	f7 = cK + 4
	dH = dG + -4
	if 3 < uint32(dH) {
		cK = f7
		dG = dH
		goto cJ
	}
	dI = f7
	cL = dH
ap:
	if cL == 0 {
		goto N
	}
	aT = dI
	aU = cL
	goto q
aj:
	U = base.B2i32(b != fX)
	s = F
	t = b
	goto d
bQ:
	bC = b + -1
	fY = 0
	fZ = base.B2i32(bC != fY)
	bD = l0 + 17
	if bD&3 == fY {
		U = fZ
		s = bD
		t = bC
		goto d
	}
	if bC == 0 {
		U = fZ
		s = bD
		t = bC
		goto d
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if jY == l&255 {
		aT = bD
		aU = bC
		goto q
	}
	bE = b + -2
	f0 = 0
	f1 = base.B2i32(bE != f0)
	bF = l0 + 18
	if bF&3 == f0 {
		U = f1
		s = bF
		t = bE
		goto d
	}
	if bE == 0 {
		U = f1
		s = bF
		t = bE
		goto d
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if jZ == l&255 {
		aT = bF
		aU = bE
		goto q
	}
	bG = b + -3
	f2 = 0
	f3 = base.B2i32(bG != f2)
	bH = l0 + 19
	if bH&3 == f2 {
		U = f3
		s = bH
		t = bG
		goto d
	}
	if bG == 0 {
		U = f3
		s = bH
		t = bG
		goto d
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if j0 == l&255 {
		aT = bH
		aU = bG
		goto q
	}
	f4 = b + -4
	U = base.B2i32(f4 != 0)
	s = l0 + 20
	t = f4
	goto d
bS:
	f9 = f8 + -1
	if f9 != 0 {
		cM = cM + 1
		f8 = f9
		goto bR
	}
	goto N
bV:
	if -1 < b {
		goto cK
	}
	j5 = 0
	j6 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, j6, 16907759)
	a = m.M
	aV = j5
v:
	c = aV
	goto a
bW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ga + 1
	c = l0
	goto a
cK:
	if F == 0 {
		goto cL
	}
	if b == 1 {
		j7 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
		aV = j7*24 + 20268852
		goto v
	}
cL:
	if b == 0 {
		aV = 20268832
		goto v
	}
	if !(uint32(b) < 2147483631) {
		j8 = 0
		j9 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, j9, 16928966)
		a = m.M
		aV = j8
		goto v
	}
	ao = Fn2372(m, b+17)
	a = m.M
	if ao == 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ao+4))) = 20154224
	gb = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < gb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = gb + 1
cN:
	Fn2197(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = b
	ka = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+b+16))) = uint8(ka)
	bI = ao
cO:
	if F == 0 {
		dK = bI
		goto O
	}
	if b == 0 {
		dK = bI
		goto O
	}
	base.MemoryCopy(m, bI+16, F, b)
	aV = bI
	goto v
O:
	aV = dK
	goto v
cM:
	gc = Fn4137(m)
	a = m.M
	if gc != 0 {
		bI = gc
		goto cO
	}
	dK = 0
	goto O
cG:
	if b == 0 {
		V = 20268832
		goto M
	}
	if !(uint32(b) < 2147483631) {
		kd = 0
		ke = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, ke, 16928966)
		a = m.M
		V = kd
		goto M
	}
	ap = Fn2372(m, b+17)
	a = m.M
	if ap == 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ap+4))) = 20154224
	gd = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < gd {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = gd + 1
cQ:
	Fn2197(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ap+8))) = b
	kf = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+b+16))) = uint8(kf)
	gf = ap
cR:
	gg = gf
cS:
	V = gg
	goto M
cP:
	ge = Fn4137(m)
	a = m.M
	if ge != 0 {
		gf = ge
		goto cR
	}
	gg = 0
	goto cS
cI:
	aW = gh
	gi = i + 1
cT:
	bJ = aW + 1
	W = dL + b - bJ
	gj = 0
	if bJ&3 == gj {
		goto aq
	}
	if W == 0 {
		goto aq
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if kg != l&255 {
		goto cU
	}
	aX = bJ
	aY = W
w:
	cP = aX
	gv = aY
cV:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if km != l&255 {
		goto cW
	}
	cQ = cP
cX:
	if cQ != 0 {
		goto cY
	}
	c = V
	goto a
cZ:
	c = V
	goto a
cY:
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(fW)
	gx = gi + -1
	if 2 < gx {
		aW = cQ
		gi = gx
		goto cT
	}
	goto cZ
P:
	cQ = 0
	goto cX
e:
	if X == 0 {
		goto P
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if kk == l&255 {
		dO = u
		cO = v
		goto ar
	}
	if uint32(v) < 4 {
		dO = u
		cO = v
		goto ar
	}
	cN = u
	dM = v
c0:
	kl = *(*int32)(unsafe.Add(a, uint32(cN)))
	gs = kl ^ l&255*16843009
	gt = -2139062144
	if (16843008-gs|gs)&gt != gt {
		aX = cN
		aY = dM
		goto w
	}
	gu = cN + 4
	dN = dM + -4
	if 3 < uint32(dN) {
		cN = gu
		dM = dN
		goto c0
	}
	dO = gu
	cO = dN
ar:
	if cO == 0 {
		goto P
	}
	aX = dO
	aY = cO
	goto w
aq:
	X = base.B2i32(W != gj)
	u = bJ
	v = W
	goto e
cU:
	bK = W + -1
	gk = 0
	gl = base.B2i32(bK != gk)
	bL = aW + 2
	if bL&3 == gk {
		X = gl
		u = bL
		v = bK
		goto e
	}
	if bK == 0 {
		X = gl
		u = bL
		v = bK
		goto e
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if kh == l&255 {
		aX = bL
		aY = bK
		goto w
	}
	bM = W + -2
	gm = 0
	gn = base.B2i32(bM != gm)
	ip = 3
	bN = aW + ip
	if bN&ip == gm {
		X = gn
		u = bN
		v = bM
		goto e
	}
	if bM == 0 {
		X = gn
		u = bN
		v = bM
		goto e
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if ki == l&255 {
		aX = bN
		aY = bM
		goto w
	}
	bO = W + -3
	gp = 0
	gq = base.B2i32(bO != gp)
	bP = aW + 4
	if bP&3 == gp {
		X = gq
		u = bP
		v = bO
		goto e
	}
	if bO == 0 {
		X = gq
		u = bP
		v = bO
		goto e
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if kj == l&255 {
		aX = bP
		aY = bO
		goto w
	}
	gr = W + -4
	X = base.B2i32(gr != 0)
	u = aW + 5
	v = gr
	goto e
cW:
	gw = gv + -1
	if gw != 0 {
		cP = cP + 1
		gv = gw
		goto cV
	}
	goto P
cD:
	if -1 < b {
		goto c1
	}
	ku = 0
	kv = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, kv, 16907759)
	a = m.M
	Y = ku
Q:
	if Y == 0 {
		c = 0
		goto a
	}
	dQ = Y + 16
	if b == 0 {
		goto c2
	}
	base.MemoryCopy(m, dQ, aZ, b)
c2:
	gH = dQ + gz
	kz = base.B2i32(f == 0)
	if f == 0 {
		goto c3
	}
	base.MemoryCopy(m, gH, j, f)
c3:
	if 2 <= uint32(i) {
		goto c4
	}
	c = Y
	goto a
cE:
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < N {
		goto c5
	}
	ko = 0
	kp = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, kp, 16907759)
	a = m.M
	a0 = ko
x:
	c = a0
	goto a
cF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = gA + 1
	c = l0
	goto a
c5:
	if aZ == 0 {
		goto c6
	}
	if N == 1 {
		kq = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
		a0 = kq*24 + 20268852
		goto x
	}
c6:
	if N == 0 {
		a0 = 20268832
		goto x
	}
	if !(uint32(N) < 2147483631) {
		kr = 0
		ks = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, ks, 16928966)
		a = m.M
		a0 = kr
		goto x
	}
	aq = Fn2372(m, N+17)
	a = m.M
	if aq == 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(aq+4))) = 20154224
	gB = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < gB {
		goto c8
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = gB + 1
c8:
	Fn2197(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = N
	kt = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+N+16))) = uint8(kt)
	bQ = aq
c9:
	if aZ == 0 {
		dP = bQ
		goto R
	}
	if N == 0 {
		dP = bQ
		goto R
	}
	base.MemoryCopy(m, bQ+16, aZ, N)
	a0 = bQ
	goto x
R:
	a0 = dP
	goto x
c7:
	gC = Fn4137(m)
	a = m.M
	if gC != 0 {
		bQ = gC
		goto c9
	}
	dP = 0
	goto R
c1:
	if b == 0 {
		Y = 20268832
		goto Q
	}
	if !(uint32(b) < 2147483631) {
		kw = 0
		kx = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, kx, 16928966)
		a = m.M
		Y = kw
		goto Q
	}
	ar = Fn2372(m, b+17)
	a = m.M
	if ar == 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ar+4))) = 20154224
	gD = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < gD {
		goto db
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = gD + 1
db:
	Fn2197(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ar+8))) = b
	ky = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+b+16))) = uint8(ky)
	gF = ar
dc:
	gG = gF
dd:
	Y = gG
	goto Q
da:
	gE = Fn4137(m)
	a = m.M
	if gE != 0 {
		gF = gE
		goto dc
	}
	gG = 0
	goto dd
c4:
	gI = i + 1
	gJ = gH
de:
	dR = gJ + f
	gK = -1
	gL = Fn761(m, dR, dQ+b-dR, J, f, gK, 1)
	a = m.M
	if gL != gK {
		goto df
	}
	c = Y
	goto a
dg:
	c = Y
	goto a
df:
	gM = dR + gL
	if f == 0 {
		goto dh
	}
	base.MemoryCopy(m, gM, j, f)
dh:
	gN = gI + -1
	if 2 < gN {
		gI = gN
		gJ = gM
		goto de
	}
	goto dg
cv:
	lj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if lj != 20154224 {
		goto di
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hW <= 1073741823 {
		goto dj
	}
	c = l0
	goto a
cq:
	au = l0 + 16
	if b < 0 {
		goto dk
	}
	c0 = 0
	c1 = Fn761(m, au, b, J, f, i, c0)
	a = m.M
	k3 = base.B2i32(c0 < c1)
	if c0 < c1 {
		goto dl
	}
dk:
	k4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k4 != 20154224 {
		goto dm
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hF <= 1073741823 {
		goto dn
	}
	c = l0
	goto a
S:
	dV = 0
	goto cu
f:
	if Z == 0 {
		goto S
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if kE == h&255 {
		dU = w
		cS = x
		goto as
	}
	if uint32(x) < 4 {
		dU = w
		cS = x
		goto as
	}
	cR = w
	dS = x
do:
	kF = *(*int32)(unsafe.Add(a, uint32(cR)))
	gW = kF ^ h&255*16843009
	gX = -2139062144
	if (16843008-gW|gW)&gX != gX {
		a1 = cR
		a2 = dS
		goto t
	}
	gY = cR + 4
	dT = dS + -4
	if 3 < uint32(dT) {
		cR = gY
		dS = dT
		goto do
	}
	dU = gY
	cS = dT
as:
	if cS == 0 {
		goto S
	}
	a1 = dU
	a2 = cS
	goto t
am:
	Z = base.B2i32(b != gO)
	w = G
	x = b
	goto f
cr:
	bR = b + -1
	gP = 0
	gQ = base.B2i32(bR != gP)
	bS = l0 + 17
	if bS&3 == gP {
		Z = gQ
		w = bS
		x = bR
		goto f
	}
	if bR == 0 {
		Z = gQ
		w = bS
		x = bR
		goto f
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if kB == h&255 {
		a1 = bS
		a2 = bR
		goto t
	}
	bT = b + -2
	gR = 0
	gS = base.B2i32(bT != gR)
	bU = l0 + 18
	if bU&3 == gR {
		Z = gS
		w = bU
		x = bT
		goto f
	}
	if bT == 0 {
		Z = gS
		w = bU
		x = bT
		goto f
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if kC == h&255 {
		a1 = bU
		a2 = bT
		goto t
	}
	bV = b + -3
	gT = 0
	gU = base.B2i32(bV != gT)
	bW = l0 + 19
	if bW&3 == gT {
		Z = gU
		w = bW
		x = bV
		goto f
	}
	if bV == 0 {
		Z = gU
		w = bW
		x = bV
		goto f
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if kD == h&255 {
		a1 = bW
		a2 = bV
		goto t
	}
	gV = b + -4
	Z = base.B2i32(gV != 0)
	w = l0 + 20
	x = gV
	goto f
ct:
	g0 = gZ + -1
	if g0 != 0 {
		cT = cT + 1
		gZ = g0
		goto cs
	}
	goto S
dp:
	b4 = i
	goto an
cB:
	he = dX + 1
	if i != he {
		dX = he
		a3 = d1
		goto cw
	}
	goto dp
T:
	d1 = 0
	goto cA
g:
	if ab == 0 {
		goto T
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if kL == h&255 {
		d0 = y
		cV = z
		goto at
	}
	if uint32(z) < 4 {
		d0 = y
		cV = z
		goto at
	}
	cU = y
	dY = z
dq:
	kM = *(*int32)(unsafe.Add(a, uint32(cU)))
	g9 = kM ^ h&255*16843009
	ha = -2139062144
	if (16843008-g9|g9)&ha != ha {
		a4 = cU
		a5 = dY
		goto u
	}
	hb = cU + 4
	dZ = dY + -4
	if 3 < uint32(dZ) {
		cU = hb
		dY = dZ
		goto dq
	}
	d0 = hb
	cV = dZ
at:
	if cV == 0 {
		goto T
	}
	a4 = d0
	a5 = cV
	goto u
ao:
	ab = base.B2i32(aa != g1)
	y = bX
	z = aa
	goto g
cx:
	bY = aa + -1
	g2 = 0
	g3 = base.B2i32(bY != g2)
	bZ = a3 + 2
	if bZ&3 == g2 {
		ab = g3
		y = bZ
		z = bY
		goto g
	}
	if bY == 0 {
		ab = g3
		y = bZ
		z = bY
		goto g
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if kI == h&255 {
		a4 = bZ
		a5 = bY
		goto u
	}
	b0 = aa + -2
	g4 = 0
	g5 = base.B2i32(b0 != g4)
	iq = 3
	b1 = a3 + iq
	if b1&iq == g4 {
		ab = g5
		y = b1
		z = b0
		goto g
	}
	if b0 == 0 {
		ab = g5
		y = b1
		z = b0
		goto g
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if kJ == h&255 {
		a4 = b1
		a5 = b0
		goto u
	}
	b2 = aa + -3
	g6 = 0
	g7 = base.B2i32(b2 != g6)
	b3 = a3 + 4
	if b3&3 == g6 {
		ab = g7
		y = b3
		z = b2
		goto g
	}
	if b2 == 0 {
		ab = g7
		y = b3
		z = b2
		goto g
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if kK == h&255 {
		a4 = b3
		a5 = b2
		goto u
	}
	g8 = aa + -4
	ab = base.B2i32(g8 != 0)
	y = a3 + 5
	z = g8
	goto g
cz:
	hd = hc + -1
	if hd != 0 {
		cW = cW + 1
		hc = hd
		goto cy
	}
	goto T
cC:
	a6 = b4*hf + b
	if -1 < a6 {
		goto dr
	}
	kR = 0
	kS = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, kS, 16907759)
	a = m.M
	at = kR
U:
	if at == 0 {
		c = 0
		goto a
	}
	k = G
	hk = b4 + 1
	b5 = at + 16
ds:
	O = dW - k
	hl = 0
	if k&3 == hl {
		goto au
	}
	if O == 0 {
		goto au
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if kW != h&255 {
		goto dt
	}
	a7 = k
	a8 = O
y:
	cZ = a7
	hx = a8
du:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if k2 != h&255 {
		goto dv
	}
	cc = cZ
dw:
	if cc == 0 {
		d8 = O
		hD = k
		hE = b5
		goto dx
	}
	if cc != k {
		goto dy
	}
	d6 = b5
	hz = k
dz:
	if d == 0 {
		goto dA
	}
	base.MemoryCopy(m, d6, j, d)
dA:
	hA = d6 + d
	hB = 1
	d7 = hz + hB
	hC = hk + -1
	if hB < hC {
		k = d7
		hk = hC
		b5 = hA
		goto ds
	}
	d8 = dW - d7
	hD = d7
	hE = hA
dx:
	if d8 != 0 {
		goto dB
	}
	c = at
	goto a
dr:
	if a6 == 0 {
		at = 20268832
		goto U
	}
	if !(uint32(a6) < 2147483631) {
		kT = 0
		kU = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, kU, 16928966)
		a = m.M
		at = kT
		goto U
	}
	as = Fn2372(m, a6+17)
	a = m.M
	if as == 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(as+4))) = 20154224
	hg = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < hg {
		goto dD
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = hg + 1
dD:
	Fn2197(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(as+8))) = a6
	kV = 0
	*(*uint8)(unsafe.Add(a, uint32(as+a6+16))) = uint8(kV)
	hi = as
dE:
	hj = hi
dF:
	at = hj
	goto U
dC:
	hh = Fn4137(m)
	a = m.M
	if hh != 0 {
		hi = hh
		goto dE
	}
	hj = 0
	goto dF
V:
	cc = 0
	goto dw
h:
	if ac == 0 {
		goto V
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if k0 == h&255 {
		d4 = A
		cY = B
		goto av
	}
	if uint32(B) < 4 {
		d4 = A
		cY = B
		goto av
	}
	cX = A
	d2 = B
dG:
	k1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	hu = k1 ^ h&255*16843009
	hv = -2139062144
	if (16843008-hu|hu)&hv != hv {
		a7 = cX
		a8 = d2
		goto y
	}
	hw = cX + 4
	d3 = d2 + -4
	if 3 < uint32(d3) {
		cX = hw
		d2 = d3
		goto dG
	}
	d4 = hw
	cY = d3
av:
	if cY == 0 {
		goto V
	}
	a7 = d4
	a8 = cY
	goto y
au:
	ac = base.B2i32(O != hl)
	A = k
	B = O
	goto h
dt:
	b6 = O + -1
	hm = 0
	hn = base.B2i32(b6 != hm)
	b7 = k + 1
	if b7&3 == hm {
		ac = hn
		A = b7
		B = b6
		goto h
	}
	if b6 == 0 {
		ac = hn
		A = b7
		B = b6
		goto h
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if kX == h&255 {
		a7 = b7
		a8 = b6
		goto y
	}
	b8 = O + -2
	ho = 0
	hp = base.B2i32(b8 != ho)
	b9 = k + 2
	if b9&3 == ho {
		ac = hp
		A = b9
		B = b8
		goto h
	}
	if b8 == 0 {
		ac = hp
		A = b9
		B = b8
		goto h
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if kY == h&255 {
		a7 = b9
		a8 = b8
		goto y
	}
	ca = O + -3
	hq = 0
	hr = base.B2i32(ca != hq)
	hs = 3
	cb = k + hs
	if cb&hs == hq {
		ac = hr
		A = cb
		B = ca
		goto h
	}
	if ca == 0 {
		ac = hr
		A = cb
		B = ca
		goto h
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if kZ == h&255 {
		a7 = cb
		a8 = ca
		goto y
	}
	ht = O + -4
	ac = base.B2i32(ht != 0)
	A = k + 4
	B = ht
	goto h
dv:
	hy = hx + -1
	if hy != 0 {
		cZ = cZ + 1
		hx = hy
		goto du
	}
	goto V
dy:
	d5 = cc - k
	if d5 == 0 {
		goto dH
	}
	base.MemoryCopy(m, b5, k, d5)
dH:
	d6 = b5 + d5
	hz = cc
	goto dz
dB:
	base.MemoryCopy(m, hE, hD, d8)
	c = at
	goto a
dl:
	hI = d - f
	if c0 < c1 {
		goto dI
	}
	c2 = 0
dJ:
	lb = base.I32_div_u_s(b^2147483647, c2)
	if hI <= lb {
		goto dK
	}
	lc = 0
	ld = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ld, 16900385)
	a = m.M
	c = lc
	goto a
dm:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < P {
		goto dL
	}
	k5 = 0
	k6 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, k6, 16907759)
	a = m.M
	a9 = k5
z:
	c = a9
	goto a
dn:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hF + 1
	c = l0
	goto a
dL:
	if au == 0 {
		goto dM
	}
	if P == 1 {
		k7 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
		a9 = k7*24 + 20268852
		goto z
	}
dM:
	if P == 0 {
		a9 = 20268832
		goto z
	}
	if !(uint32(P) < 2147483631) {
		k8 = 0
		k9 = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, k9, 16928966)
		a = m.M
		a9 = k8
		goto z
	}
	av = Fn2372(m, P+17)
	a = m.M
	if av == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(av+4))) = 20154224
	hG = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < hG {
		goto dO
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = hG + 1
dO:
	Fn2197(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(av+8))) = P
	la = 0
	*(*uint8)(unsafe.Add(a, uint32(av+P+16))) = uint8(la)
	cd = av
dP:
	if au == 0 {
		d9 = cd
		goto W
	}
	if P == 0 {
		d9 = cd
		goto W
	}
	base.MemoryCopy(m, cd+16, au, P)
	a9 = cd
	goto z
W:
	a9 = d9
	goto z
dN:
	hH = Fn4137(m)
	a = m.M
	if hH != 0 {
		cd = hH
		goto dP
	}
	d9 = 0
	goto W
dK:
	ba = c2*hI + b
	if -1 < ba {
		goto dQ
	}
	le = 0
	lf = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, lf, 16907759)
	a = m.M
	bb = le
X:
	if bb == 0 {
		c = 0
		goto a
	}
	hN = au + b
	hO = c2 + 1
	ce = bb + 16
	ax = au
dR:
	hP = hN - ax
	hQ = 1
	cf = Fn761(m, ax, hP, J, f, -1, hQ)
	a = m.M
	switch cf + hQ {
	case 0:
		ec = hP
		hU = ce
		hV = ax
		goto dS
	case 1:
		ea = ce
		hR = ax
		goto dT
	default:
	}
	if cf == 0 {
		goto dU
	}
	base.MemoryCopy(m, ce, ax, cf)
dU:
	ea = ce + cf
	hR = ax + cf
dT:
	if d == 0 {
		goto dV
	}
	base.MemoryCopy(m, ea, j, d)
dV:
	hS = ea + d
	eb = hR + f
	hT = hO + -1
	if 1 < uint32(hT) {
		hO = hT
		ce = hS
		ax = eb
		goto dR
	}
	ec = hN - eb
	hU = hS
	hV = eb
dS:
	if ec == 0 {
		goto dW
	}
	base.MemoryCopy(m, hU, hV, ec)
dW:
	c = bb
	goto a
dI:
	c2 = c1
	goto dJ
dQ:
	if ba == 0 {
		bb = 20268832
		goto X
	}
	if !(uint32(ba) < 2147483631) {
		lg = 0
		lh = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, lh, 16928966)
		a = m.M
		bb = lg
		goto X
	}
	aw = Fn2372(m, ba+17)
	a = m.M
	if aw == 0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(aw+4))) = 20154224
	hJ = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < hJ {
		goto dY
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = hJ + 1
dY:
	Fn2197(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(aw+8))) = ba
	li = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+ba+16))) = uint8(li)
	hL = aw
dZ:
	hM = hL
d0:
	bb = hM
	goto X
dX:
	hK = Fn4137(m)
	a = m.M
	if hK != 0 {
		hL = hK
		goto dZ
	}
	hM = 0
	goto d0
di:
	if -1 < b {
		goto d1
	}
	lk = 0
	ll = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ll, 16907759)
	a = m.M
	bc = lk
A:
	c = bc
	goto a
dj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hW + 1
	c = l0
	goto a
d1:
	if G == 0 {
		goto d2
	}
	if b == 1 {
		lm = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
		bc = lm*24 + 20268852
		goto A
	}
d2:
	if b == 0 {
		bc = 20268832
		goto A
	}
	if !(uint32(b) < 2147483631) {
		ln = 0
		lo = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, lo, 16928966)
		a = m.M
		bc = ln
		goto A
	}
	ay = Fn2372(m, b+17)
	a = m.M
	if ay == 0 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ay+4))) = 20154224
	hX = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < hX {
		goto d4
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = hX + 1
d4:
	Fn2197(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(ay+8))) = b
	lp = 0
	*(*uint8)(unsafe.Add(a, uint32(ay+b+16))) = uint8(lp)
	cg = ay
d5:
	if G == 0 {
		ed = cg
		goto Y
	}
	if b == 0 {
		ed = cg
		goto Y
	}
	base.MemoryCopy(m, cg+16, G, b)
	bc = cg
	goto A
Y:
	bc = ed
	goto A
d3:
	hY = Fn4137(m)
	a = m.M
	if hY != 0 {
		cg = hY
		goto d5
	}
	ed = 0
	goto Y
bf:
	if bd == 0 {
		aA = 20268832
		goto E
	}
	if !(uint32(bd) < 2147483631) {
		ls = 0
		lt = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, lt, 16928966)
		a = m.M
		aA = ls
		goto E
	}
	az = Fn2372(m, bd+17)
	a = m.M
	if az == 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(az+4))) = 20154224
	hZ = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < hZ {
		goto d7
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = hZ + 1
d7:
	Fn2197(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(az+8))) = bd
	lu = 0
	*(*uint8)(unsafe.Add(a, uint32(az+bd+16))) = uint8(lu)
	h1 = az
d8:
	h2 = h1
d9:
	aA = h2
	goto E
d6:
	h0 = Fn4137(m)
	a = m.M
	if h0 != 0 {
		h1 = h0
		goto d8
	}
	h2 = 0
	goto d9
Z:
	c8 = 0
	goto bk
i:
	if ad == 0 {
		goto Z
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if lz == g&255 {
		eg = C
		c6 = D
		goto aw
	}
	if uint32(D) < 4 {
		eg = C
		c6 = D
		goto aw
	}
	c5 = C
	ee = D
ea:
	lA = *(*int32)(unsafe.Add(a, uint32(c5)))
	id = lA ^ g&255*16843009
	ie = -2139062144
	if (16843008-id|id)&ie != ie {
		be = c5
		bf = ee
		goto n
	}
	ig = c5 + 4
	ef = ee + -4
	if 3 < uint32(ef) {
		c5 = ig
		ee = ef
		goto ea
	}
	eg = ig
	c6 = ef
aw:
	if c6 == 0 {
		goto Z
	}
	be = eg
	bf = c6
	goto n
ai:
	ad = base.B2i32(Q != h4)
	C = n
	D = Q
	goto i
bh:
	ch = Q + -1
	h5 = 0
	h6 = base.B2i32(ch != h5)
	ci = n + 1
	if ci&3 == h5 {
		ad = h6
		C = ci
		D = ch
		goto i
	}
	if ch == 0 {
		ad = h6
		C = ci
		D = ch
		goto i
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if lw == g&255 {
		be = ci
		bf = ch
		goto n
	}
	cj = Q + -2
	h7 = 0
	h8 = base.B2i32(cj != h7)
	ck = n + 2
	if ck&3 == h7 {
		ad = h8
		C = ck
		D = cj
		goto i
	}
	if cj == 0 {
		ad = h8
		C = ck
		D = cj
		goto i
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if lx == g&255 {
		be = ck
		bf = cj
		goto n
	}
	cl = Q + -3
	h9 = 0
	ia = base.B2i32(cl != h9)
	ib = 3
	cm = n + ib
	if cm&ib == h9 {
		ad = ia
		C = cm
		D = cl
		goto i
	}
	if cl == 0 {
		ad = ia
		C = cm
		D = cl
		goto i
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if ly == g&255 {
		be = cm
		bf = cl
		goto n
	}
	ic = Q + -4
	ad = base.B2i32(ic != 0)
	C = n + 4
	D = ic
	goto i
bj:
	ii = ih + -1
	if ii != 0 {
		c7 = c7 + 1
		ih = ii
		goto bi
	}
	goto Z
bn:
	base.MemoryCopy(m, in, im, ej)
	c = aA
	goto a
}
func Fn1544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cw, he, c, q, bt, ay, bu, cx, hf, aY, hg, X, bv, hh, hi, hj int32
	var hk, cy, cz, Y, hl, cA, hm, cB, bw, cC, cD, hn, Z, aa, ho, hp int32
	var Q, z, hq, cE, cF, hr, hs, bx, cG, az, ht, by, cH, cI, bz, cJ int32
	var hu, hv, hw, cK, cL, hx, bA, aA, cM, hy, r, bB, cN, hz, hA, hB int32
	var cO, hC, ab, cP, hD, hE, cQ, bC, cR, ac, cS, hF, ad, cT, hG, hH int32
	var ae, cU, cV, af, hI, hJ, cW, ag, hK, cX, cY, cZ, c0, c1, c2, hL int32
	var l, hM, aZ, hN, hO, hP, hQ, hR, c3, hS, c4, hT, hU, c5, hV, c6 int32
	var c7, a0, w, c8, c9, da, db, bD, dc, hW, dd, hX, a1, de, n, df int32
	var hY, hZ, dg, h0, h1, h2, h3, h4, dh, di, dj, dk, bE, dl, h5, dm int32
	var h6, h7, bF, ah, dn, h8, h9, ia, aB, aC, do, dp, ib, dq, ic, aD int32
	var id, a2, a3, ie, ig, dr, R, ds, bG, dt, du, dv, a4, ih, ii, bH int32
	var dw, dx, dy, dz, dA, dB, bI, dC, ij, dD, ik, a5, d, bJ, il, dE int32
	var ai, dF, im, in, dG, io, dH, ip, a6, bK, dI, dJ, dK, iq, dL, ir int32
	var is, a7, it, iu, b, dM, dN, iv, iw, ix, dO, iy, iz, iA, iB, iC int32
	var iD, bL, dP, S, dQ, dR, dS, bM, dT, bN, dU, dV, iE, dW, dX, dY int32
	var dZ, F, a8, aj, aE, a9, iF, bO, iG, iH, d0, aF, ba, iI, d1, d2 int32
	var d3, d4, d5, ak, d6, d7, iJ, d8, d9, ea, iK, eb, iL, bb, f, G int32
	var bc, ec, iM, iN, iO, ed, aG, ee, ef, eg, iP, iQ, iR, eh, iS, iT int32
	var iU, iV, bP, bd, ei, ej, aH, ek, el, em, en, eo, bQ, be, ep, eq int32
	var er, bR, es, et, eu, bf, ev, bS, ew, ex, iW, ey, ez, eA, eB, bT int32
	var eC, eD, eE, eF, iX, aI, eG, iY, eH, iZ, eI, aJ, bg, i0, bU, i1 int32
	var i2, eJ, aK, bh, i3, eK, eL, eM, eN, eO, al, eP, eQ, i4, eR, eS int32
	var eT, i5, eU, i6, bi, H, eV, eW, x, I, eX, eY, eZ, i7, e0, i8 int32
	var e1, e2, e3, e4, e5, i, bj, e6, A, e7, i9, J, bV, ja, jb, e8 int32
	var e9, jc, jd, je, k, fa, jf, fb, jg, jh, fc, bW, ji, jj, jk, bX int32
	var fd, fe, ff, fg, fh, fi, fj, jl, K, bY, jm, jn, fk, fl, jo, jp int32
	var jq, bk, L, jr, js, jt, ju, bZ, jv, fm, fn, fo, h, fp, fq, jw int32
	var b0, fr, fs, e, b1, ft, b2, b3, fu, fv, fw, b4, fx, jx, fy, b5 int32
	var b6, jy, jz, jA, fz, am, b7, jB, fA, fB, jC, jD, b8, b9, aL, jE int32
	var T, fC, fD, jF, ca, fE, fF, an, ao, fG, fH, s, j, cb, cc, fI int32
	var jG, fJ, jH, fK, jI, jJ, fL, B, ap, jK, jL, U, C, jM, fM, fN int32
	var jN, jO, cd, fO, aM, jP, ce, fP, fQ, cf, fR, jQ, jR, jS, fS, fT int32
	var jT, cg, aN, fU, jU, o, ch, fV, jV, jW, jX, fW, jY, aq, fX, jZ int32
	var j0, ci, fY, N, cj, aO, j1, ck, j2, O, j3, fZ, f0, j4, j5, f1 int32
	var f2, f3, j6, j7, aP, j8, j9, cl, ka, kb, cm, kc, kd, ke, f4, kf int32
	var ar, f5, kg, kh, V, ki, f6, kj, kk, bl, f7, kl, km, kn, ko, bm int32
	var f8, f9, bn, ga, gb, gc, gd, kp, as, ge, kq, kr, at, ks, gf, gg int32
	var gh, gi, bo, gj, gk, kt, cn, gl, P, aQ, gm, gn, au, gp, gq, gr int32
	var gs, ku, gt, gu, gv, kv, kw, gw, bp, gx, gy, gz, gA, gB, bq, gC int32
	var gD, gE, kx, W, D, ky, gF, gG, kz, kA, co, gH, aR, kB, cp, gI int32
	var gJ, cq, gK, kC, kD, kE, gL, gM, kF, cr, aS, gN, kG, g, kH, gO int32
	var kI, gP, gQ, gR, gS, gT, cs, gU, gV, gW, gX, av, gY, aw, t, gZ int32
	var kJ, kK, g0, aT, g1, g2, aU, kL, kM, u, g3, kN, g4, g5, g6, p int32
	var v, kO, g7, ct, cu, br, aV, cv, g8, g9, ax, aW, aX, ha, hb, bs int32
	var hc, hd, y int32
	var kP, kQ, kR, kS, kT, kU, kV, kW, E int64
	_, _, _, _, _, _ = hm, hR, hV, iV, ko, ku
	cw = 0
	he = m.G0
	c = he - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cw
	bt = l1
	bu = cw
	q = bt
	ay = bu
aP:
	cx = *(*int32)(unsafe.Add(a, uint32(q+12)))
	hf = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	if hf == 20187136 {
		bt = cx
		bu = q
		q = bt
		ay = bu
		goto aP
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+836)))
	if aY == 0 {
		goto S
	}
	hg = m.G0
	X = hg - 16
	m.G0 = X
	bv = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	if bv == 20213584 {
		goto o
	}
	if bv == 20214160 {
		goto o
	}
	hh = Fn2627(m, bv, 20213584)
	a = m.M
	if hh != 0 {
		goto o
	}
	hi = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	hj = Fn2627(m, hi, 20214160)
	a = m.M
	if hj != 0 {
		goto o
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	Z = -1
k:
	m.G0 = X + 16
	if Z == 0 {
		goto S
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ho = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if ho != 20187136 {
		goto aQ
	}
	hp = m.G0
	Q = hp - 16
	m.G0 = Q
	z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	hq = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if hq != 20187136 {
		goto aR
	}
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+788)))
	if uint32(cF) <= uint32(Q) {
		bx = z
		goto T
	}
	if uint32(Q) < uint32(cF+-16384) {
		bx = z
		goto T
	}
	hr = Fn3723(m, cE, 16789235)
	a = m.M
	if hr != 0 {
		r = 0
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	bx = hs
T:
	cG = 0
	az = Fn1545(m, bx)
	a = m.M
	if az == cG {
		r = cG
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ht
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	by = Fn3070(m, 16970236, Q)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cH {
		r = by
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cI
	if cI != 0 {
		r = by
		goto b
	}
	Fn2144(m, az)
	a = m.M
	r = by
b:
	m.G0 = Q + 16
	bC = r
aS:
	if bC != 0 {
		ac = bC
		goto B
	}
	y = 0
e:
	m.G0 = c + 96
	return y
S:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(c1) <= uint32(c) {
		goto C
	}
	if uint32(c) < uint32(c1+-16384) {
		goto C
	}
	c2 = 16789204
	hL = m.G0
	l = hL - 112
	m.G0 = l
	hM = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(l) < uint32(hM) {
		goto aT
	}
	aZ = l0 + 44
	hN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if hN != 0 {
		c4 = 0
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 1
	hO = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = c2
	hP = base.I32_div_s(hO-l, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = hP
	hQ = *(*int32)(unsafe.Add(a, _consts[8]))
	hR = Fn4108(m, l0, hQ, 16857192, l+16)
	a = m.M
	c3 = -1
	hS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hS + c3
	c4 = c3
aU:
	m.G0 = l + 112
	if c4 == 0 {
		goto C
	}
	y = 0
	goto e
o:
	hk = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if hk != 20225472 {
		goto aV
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if cy != -1 {
		cD = cy
		goto U
	}
aV:
	cz = Fn2165(m, l1)
	a = m.M
	if cz != -1 {
		cD = cz
		goto U
	}
	Y = Fn4125(m)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	cA = *(*int32)(unsafe.Add(a, _consts[4]))
	if hl == cA {
		goto aW
	}
	Fn4105(m, Y)
	a = m.M
	Z = -1
	goto k
U:
	hn = Fn2442(m, aY, l1, cD, X+12)
	a = m.M
	Z = hn
	goto k
aW:
	*(*int32)(unsafe.Add(a, uint32(X))) = l1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = Y
	hm = Fn4103(m, cA, 17037031, X)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cB {
		Z = -1
		goto k
	}
	bw = -1
	cC = cB + bw
	*(*int32)(unsafe.Add(a, uint32(Y))) = cC
	if cC != 0 {
		Z = bw
		goto k
	}
	Fn2144(m, Y)
	a = m.M
	Z = bw
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ac
	cS = c + 64
	hF = m.G0
	ad = hF - 48
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = cS
	cT = ad + 12
	Fn2994(m, cT)
	a = m.M
	hG = Fn3065(m, cT, 17023721, cS)
	a = m.M
	if -1 < hG {
		goto aX
	}
	Fn2998(m, ad+12)
	a = m.M
	ae = 0
aY:
	m.G0 = ad + 48
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cU {
		goto V
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV
	if cV != 0 {
		goto V
	}
	Fn2144(m, ac)
	a = m.M
V:
	if ae != 0 {
		goto aZ
	}
	y = 0
	goto e
W:
	cR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cR {
		ac = aa
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR + 1
	ac = aa
	goto B
aQ:
	bB = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bB == 0 {
		goto W
	}
	cN = 4
	hz = *(*int32)(unsafe.Add(a, uint32(bB+cN)))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(hz+87))))
	if hA&cN == 0 {
		goto a0
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	if hB < 1 {
		goto W
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aa
	cO = c + 80
	hC = m.G0
	ab = hC - 48
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cO
	cP = ab + 12
	Fn2994(m, cP)
	a = m.M
	hD = Fn3065(m, cP, 17019303, cO)
	a = m.M
	if -1 < hD {
		goto a1
	}
	Fn2998(m, ab+12)
	a = m.M
	cQ = 0
a2:
	m.G0 = ab + 48
	bC = cQ
	goto aS
aR:
	bz = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if bz == 0 {
		goto X
	}
	cJ = 4
	hu = *(*int32)(unsafe.Add(a, uint32(bz+cJ)))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(hu+87))))
	if hv&cJ == 0 {
		goto a3
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	if hw < 1 {
		goto X
	}
a3:
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	if cK <= 1073741823 {
		goto a4
	}
	r = z
	goto b
X:
	cL = 0
	hx = *(*int32)(unsafe.Add(a, uint32(z+8)))
	bA = Fn3159(m, z, 46, cL, hx, 1)
	a = m.M
	if bA == -2 {
		r = cL
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if -1 < bA {
		goto a5
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cM {
		r = aA
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cM + 1
	r = aA
	goto b
a4:
	*(*int32)(unsafe.Add(a, uint32(z))) = cK + 1
	r = z
	goto b
a5:
	hy = Fn3181(m, aA, 0, bA)
	a = m.M
	r = hy
	goto b
a1:
	hE = Fn3011(m, ab+12)
	a = m.M
	cQ = hE
	goto a2
aX:
	hH = Fn3011(m, ad+12)
	a = m.M
	ae = hH
	goto aY
aZ:
	af = 0
	hI = *(*int32)(unsafe.Add(a, _consts[9]))
	hJ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = Fn4143(m, cW, hI, ae, hJ, af, af)
	a = m.M
	if ag == af {
		goto D
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	Fn4107(m, cW, hK, ag)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto D
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cY
	if cY != 0 {
		goto D
	}
	Fn2144(m, ag)
	a = m.M
D:
	cZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cZ {
		y = af
		goto e
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c0
	if c0 != 0 {
		y = af
		goto e
	}
	Fn2144(m, ae)
	a = m.M
	y = af
	goto e
C:
	c6 = l0 + 836
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if c7 != 0 {
		n = c7
		goto a6
	}
	a0 = 0
	w = Fn2624(m, 20213584, a0)
	a = m.M
	if w == a0 {
		a1 = a0
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(w+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(w+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(w+20))) = w + 32
	*(*int32)(unsafe.Add(a, uint32(w+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(w+8))) = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[10]))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+3836)))
	da = c9 + 4
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bD = w + -8
	*(*int32)(unsafe.Add(a, uint32(db))) = bD
	dc = w + -4
	hW = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = db | hW&3
	dd = c8 + 3824
	hX = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = hX + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = c9
	*(*int32)(unsafe.Add(a, uint32(da))) = bD
	a1 = w
a7:
	*(*int32)(unsafe.Add(a, uint32(c6))) = a1
	de = 0
	if a1 == de {
		cb = a0
		cc = de
		goto a8
	}
	n = a1
a6:
	df = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if df == 20213584 {
		goto a9
	}
	hY = Fn2627(m, df, 20213584)
	a = m.M
	if hY == 0 {
		goto ba
	}
a9:
	hZ = Fn2470(m, n, l1)
	a = m.M
	bF = hZ
Y:
	if bF < 0 {
		j = 0
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if ay == 0 {
		aB = ah
		goto E
	}
	if ah != 0 {
		goto bb
	}
	aB = 0
E:
	if aB != 0 {
		goto bc
	}
	aC = 20198636
bd:
	do = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < do {
		d = aC
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = do + 1
	d = aC
Z:
	bJ = 0
	il = *(*int32)(unsafe.Add(a, _consts[0]))
	dE = *(*int32)(unsafe.Add(a, uint32(il+56)))
	if dE == bJ {
		a6 = bJ
		goto aa
	}
	ai = dE
be:
	dF = int32(*(*int8)(unsafe.Add(a, uint32(ai+38))))
	if 2 < dF {
		goto bf
	}
	if dF == 1 {
		goto ab
	}
	im = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	in = *(*int32)(unsafe.Add(a, uint32(ai)))
	dG = in & -2
	io = *(*int32)(unsafe.Add(a, uint32(dG+120)))
	if uint32(dG+io<<1+128) <= uint32(im) {
		goto ab
	}
bf:
	dH = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if dH != 0 {
		ai = dH
		goto be
	}
	a6 = bJ
aa:
	bK = *(*int32)(unsafe.Add(a, uint32(q+8)))
	dI = 20278948
	dJ = c + 88
	dK = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	if dK == 20190240 {
		goto bg
	}
	if dK != 20193232 {
		goto bh
	}
bg:
	iq = Fn1799(m, bK, dI, dJ)
	a = m.M
	a7 = iq
F:
	if a7 < 0 {
		j = d
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if it != 0 {
		goto bi
	}
	iu = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, iu, 16943870)
	a = m.M
	j = d
a:
	cb = j
	cc = n
a8:
	fI = 0
	jG = *(*int32)(unsafe.Add(a, _consts[0]))
	fJ = *(*int32)(unsafe.Add(a, uint32(jG+88)))
	if fJ == fI {
		fK = fI
		goto bj
	}
	jH = *(*int32)(unsafe.Add(a, uint32(fJ+4)))
	fK = jH
bj:
	if fK == 0 {
		goto h
	}
	jI = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if jI == 0 {
		goto h
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if jJ < 0 {
		goto h
	}
	fL = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	jK = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if jK != 20187136 {
		goto bk
	}
	jL = m.G0
	U = jL - 16
	m.G0 = U
	C = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	jM = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if jM != 20187136 {
		goto bl
	}
	fM = *(*int32)(unsafe.Add(a, _consts[0]))
	fN = *(*int32)(unsafe.Add(a, uint32(fM+788)))
	if uint32(fN) <= uint32(U) {
		cd = C
		goto ac
	}
	if uint32(U) < uint32(fN+-16384) {
		cd = C
		goto ac
	}
	jN = Fn3723(m, fM, 16789235)
	a = m.M
	if jN != 0 {
		o = 0
		goto c
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	cd = jO
ac:
	fO = 0
	aM = Fn1545(m, cd)
	a = m.M
	if aM == fO {
		o = fO
		goto c
	}
	jP = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = jP
	*(*int32)(unsafe.Add(a, uint32(U))) = aM
	ce = Fn3070(m, 16970236, U)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fP {
		o = ce
		goto c
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fQ
	if fQ != 0 {
		o = ce
		goto c
	}
	Fn2144(m, aM)
	a = m.M
	o = ce
c:
	m.G0 = U + 16
	if o != 0 {
		N = o
		goto p
	}
q:
	gB = l0 + 88
	bq = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = B
	if bq == 0 {
		goto h
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gC {
		goto h
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gD
	if gD != 0 {
		goto h
	}
	Fn2144(m, bq)
	a = m.M
h:
	gE = 0
	if cc != 0 {
		gY = cb
		aw = gE
		t = cc
		goto ad
	}
	aW = cb
	aX = gE
bm:
	if aW == 0 {
		goto G
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ha {
		goto G
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hb
	if hb != 0 {
		goto G
	}
	Fn2144(m, aW)
	a = m.M
G:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bs == 0 {
		y = aX
		goto e
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hc {
		y = aX
		goto e
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hd
	if hd != 0 {
		y = aX
		goto e
	}
	Fn2144(m, bs)
	a = m.M
	y = aX
	goto e
aT:
	hT = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c2
	hU = base.I32_div_s(hT-l, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(l))) = hU
	c5 = l + 32
	hV = Fn12657(m, c5, 80, 16857148, l)
	a = m.M
	Fn4734(m, 16893317, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	gZ = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if gZ == 20213584 {
		goto ae
	}
	kJ = Fn2627(m, gZ, 20213584)
	a = m.M
	if kJ != 0 {
		goto ae
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	g0 = -1
bn:
	if g0 <= -1 {
		goto bo
	}
	aU = aw
r:
	kL = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if kL != 0 {
		goto bp
	}
	kM = m.G0
	u = kM - 64
	m.G0 = u
	g3 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if g3 == 20213584 {
		goto af
	}
	kN = Fn2627(m, g3, 20213584)
	a = m.M
	if kN != 0 {
		goto af
	}
	Fn4147(m, 16960608, 3052)
	a = m.M
bq:
	m.G0 = u + 64
bp:
	aW = gY
	aX = aU
	goto bm
br:
	kx = m.G0
	W = kx - 16
	m.G0 = W
	D = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	ky = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ky != 20187136 {
		goto bs
	}
	gF = *(*int32)(unsafe.Add(a, _consts[0]))
	gG = *(*int32)(unsafe.Add(a, uint32(gF+788)))
	if uint32(gG) <= uint32(W) {
		co = D
		goto ag
	}
	if uint32(W) < uint32(gG+-16384) {
		co = D
		goto ag
	}
	kz = Fn3723(m, gF, 16789235)
	a = m.M
	if kz != 0 {
		g = 0
		goto d
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	co = kA
ag:
	gH = 0
	aR = Fn1545(m, co)
	a = m.M
	if aR == gH {
		g = gH
		goto d
	}
	kB = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = kB
	*(*int32)(unsafe.Add(a, uint32(W))) = aR
	cp = Fn3070(m, 16970236, W)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gI {
		g = cp
		goto d
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gJ
	if gJ != 0 {
		g = cp
		goto d
	}
	Fn2144(m, aR)
	a = m.M
	g = cp
d:
	m.G0 = W + 16
	if g == 0 {
		goto ah
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	gO = *(*int32)(unsafe.Add(a, uint32(kH+3888)))
	if gO != 0 {
		goto bt
	}
	gP = 0
bu:
	if gP < 0 {
		goto ah
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gQ {
		av = s
		goto l
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gR
	if gR == 0 {
		gX = s
		goto ai
	}
	av = s
l:
	gY = d
	aw = av
	t = n
	goto ad
ba:
	dg = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if dg == 20214160 {
		goto bv
	}
	h0 = Fn2627(m, dg, 20214160)
	a = m.M
	if h0 == 0 {
		goto aj
	}
bv:
	h1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if h1 != 1 {
		goto aj
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if h2 != 20214160 {
		goto H
	}
	h3 = Fn4225(m, n)
	a = m.M
	if h3 != 0 {
		goto H
	}
	h4 = Fn4225(m, l1)
	a = m.M
	if h4 == 0 {
		goto H
	}
	dh = *(*int32)(unsafe.Add(a, _consts[10]))
	di = *(*int32)(unsafe.Add(a, uint32(dh+3836)))
	dj = di + 4
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bE = n + -8
	*(*int32)(unsafe.Add(a, uint32(dk))) = bE
	dl = n + -4
	h5 = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dk | h5&3
	dm = dh + 3824
	h6 = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = h6 + 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = di
	*(*int32)(unsafe.Add(a, uint32(dj))) = bE
H:
	h7 = Fn2470(m, n, l1)
	a = m.M
	bF = h7
	goto Y
aj:
	Fn4147(m, 16960608, 3121)
	a = m.M
	bF = -1
	goto Y
bw:
	dp = 16
	ib = *(*int32)(unsafe.Add(a, uint32(ay+dp)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ib
	dq = 1
	ic = m.G0
	aD = ic - dp
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = c + 48
	id = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[10]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[12])))
	if a3 == id {
		goto bx
	}
	ie = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[12]))) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[13]))) = ig + -1
	Fn2197(m, a3)
	a = m.M
	R = a3
by:
	*(*int32)(unsafe.Add(a, uint32(R+12))) = -1
	ds = dq
	bG = R + 16
	dt = 0
bz:
	du = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = du + 4
	dv = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(du)))
	if dt&dv != 0 {
		bH = dv
		goto bA
	}
	ih = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih+85))))
	bH = int32(uint32(ii&64) >> 6)
bA:
	dw = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dw {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dw + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(bG))) = a4
	dx = ds + -1
	if dx != 0 {
		ds = dx
		bG = bG + 4
		dt = bH
		goto bz
	}
	if bH == 0 {
		a5 = R
		goto ak
	}
	dy = *(*int32)(unsafe.Add(a, _consts[10]))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+3836)))
	dA = dz + 4
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bI = R + -8
	*(*int32)(unsafe.Add(a, uint32(dB))) = bI
	dC = R + -4
	ij = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dB | ij&3
	dD = dy + 3824
	ik = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ik + 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = dz
	*(*int32)(unsafe.Add(a, uint32(dA))) = bI
	a5 = R
ak:
	m.G0 = aD + 16
	if a5 != 0 {
		d = a5
		goto Z
	}
	j = 0
	goto a
bb:
	dn = 4
	h8 = *(*int32)(unsafe.Add(a, uint32(ah+dn)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h8+87))))
	if h9&dn == 0 {
		aB = ah
		goto E
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if 0 < ia {
		goto bw
	}
	aB = ah
	goto E
bc:
	aC = aB
	goto bd
bC:
	a5 = 0
	goto ak
bx:
	dr = Fn4222(m, 20216096, dq)
	a = m.M
	if dr != 0 {
		R = dr
		goto by
	}
	goto bC
ab:
	ip = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	a6 = ip
	goto aa
bh:
	dL = Fn504(m, bK, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL
	if dL != 0 {
		a7 = 1
		goto F
	}
	ir = *(*int32)(unsafe.Add(a, _consts[14]))
	is = Fn4122(m, ir)
	a = m.M
	if is == 0 {
		a7 = -1
		goto F
	}
	Fn4127(m)
	a = m.M
	a7 = 0
	goto F
bi:
	b = *(*int32)(unsafe.Add(a, uint32(q+12)))
	dM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dM {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dM + 1
bD:
	if ay == 0 {
		goto bE
	}
	i = b
i:
	bj = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if a6 != 0 {
		goto bF
	}
	A = 20198636
bG:
	e7 = 20252432
	i9 = m.G0
	J = i9 - 32
	m.G0 = J
	if A != 0 {
		goto bH
	}
	bV = 20198636
bI:
	ja = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jb = Fn4393(m, ja, e6)
	a = m.M
	if jb == 0 {
		goto bJ
	}
	e8 = Fn1655(m, e7)
	a = m.M
	if e8 != -1 {
		goto al
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if e9 == 0 {
		goto al
	}
	jc = *(*int32)(unsafe.Add(a, uint32(e9+4)))
	if jc != 0 {
		k = 0
		goto am
	}
al:
	jd = Fn4398(m, i, A, bV, d, e8)
	a = m.M
	k = jd
am:
	m.G0 = J + 32
	if k == 0 {
		h = bj
		goto f
	}
	fa = q + 12
	jf = *(*int32)(unsafe.Add(a, uint32(fa)))
	if i == jf {
		L = k
		goto I
	}
	fb = 1
	*(*int32)(unsafe.Add(a, uint32(q+28))) = fb
	jg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(jg+3896))) = fb
	jh = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if jh != 20198044 {
		goto an
	}
	fc = *(*int32)(unsafe.Add(a, uint32(k+8)))
	bW = *(*int32)(unsafe.Add(a, uint32(fc+4)))
	if bW == 20193232 {
		goto J
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bW+84)))
	if ji&536870912 != 0 {
		goto J
	}
	jj = Fn2627(m, bW, 20193232)
	a = m.M
	if jj != 0 {
		goto J
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	bX = -1
bK:
	if -1 < bX {
		goto bL
	}
	fd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fd {
		h = bj
		goto f
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fe
	if fe == 0 {
		fo = k
		goto ao
	}
	h = bj
f:
	fp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fp {
		goto ap
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fq
	if fq != 0 {
		goto ap
	}
	Fn2144(m, i)
	a = m.M
ap:
	if h == 0 {
		j = d
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if jw == 20187136 {
		goto bM
	}
	e = h
K:
	if l2 == 0 {
		goto s
	}
	if e == 0 {
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if b1 == 20198044 {
		goto bN
	}
	ft = 20198044
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+172)))
	if b2 != 0 {
		goto bO
	}
	b3 = b1
bP:
	if b3 != ft {
		goto bQ
	}
	b6 = 1
aq:
	if b6 == 0 {
		goto s
	}
bN:
	jy = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jz = *(*int32)(unsafe.Add(a, uint32(c)+88))
	jA = *(*int32)(unsafe.Add(a, uint32(jy+3872)))
	if base.B2i32(jz == jA) == 0 {
		goto s
	}
	fz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fz {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fz + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
s:
	if ay != 0 {
		goto bS
	}
	s = e
t:
	if s != 0 {
		goto br
	}
	j = d
	goto a
bE:
	if d == 20198636 {
		goto ar
	}
	dN = 4
	iv = *(*int32)(unsafe.Add(a, uint32(d+dN)))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(iv+87))))
	if iw&dN != 0 {
		goto bT
	}
	i = b
	goto i
ar:
	dO = l0 + 8
	iy = *(*int32)(unsafe.Add(a, uint32(dO)))
	iz = *(*int32)(unsafe.Add(a, uint32(c)+88))
	iA = *(*int32)(unsafe.Add(a, uint32(iy+3872)))
	if iz == iA {
		goto bU
	}
	i = b
	goto i
bT:
	ix = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ix == 0 {
		goto ar
	}
	i = b
	goto i
bU:
	iB = *(*int32)(unsafe.Add(a, uint32(q+8)))
	iC = *(*int32)(unsafe.Add(a, uint32(dO)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC+3844)))
	if iB != iD {
		i = b
		goto i
	}
	bL = 0
	dP = b + 8
	S = *(*int32)(unsafe.Add(a, uint32(dP)))
	if S < S {
		bM = S
		goto as
	}
	if S <= -1 {
		goto bV
	}
	bM = S
as:
	dT = bM - bL
	if 1 <= dT {
		goto bW
	}
	F = -1
bX:
	if F < 0 {
		goto bY
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(dP)))
	aj = F
bZ:
	aE = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aj < a9 {
		goto b0
	}
	iF = Fn3182(m, b)
	a = m.M
	f = iF
m:
	if f == 0 {
		goto at
	}
	G = Fn1542(m, l0, f, 20280032)
	a = m.M
	if G == 0 {
		goto at
	}
	bc = Fn1542(m, l0, f, 20280444)
	a = m.M
	if bc != 0 {
		goto b1
	}
	aH = 0
L:
	ek = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ek {
		goto au
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = el
	if el != 0 {
		goto au
	}
	Fn2144(m, G)
	a = m.M
au:
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < em {
		goto av
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = en
	if en != 0 {
		goto av
	}
	Fn2144(m, f)
	a = m.M
av:
	eo = 1
	bQ = aj + eo
	be = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if be < a8 {
		bR = be
		goto aw
	}
	if a8 <= -1 {
		goto b2
	}
	bR = a8
aw:
	es = be + bQ
	et = 0
	if et < es {
		goto b3
	}
	eu = et
b4:
	if bQ < 0 {
		goto b5
	}
	bf = bQ
b6:
	ev = bR - bf
	if 1 <= ev {
		goto b7
	}
	bT = -1
b8:
	if base.B2i32(-1 < bT)&aH != 0 {
		aj = bT
		goto bZ
	}
	eC = 0
	eD = Fn1542(m, l0, b, 20280032)
	a = m.M
	if aH&base.B2i32(eD == eC) == 1 {
		aI = eC
		goto ax
	}
	x = b
	I = eD
u:
	if I == 0 {
		goto M
	}
	eX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eX {
		goto M
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eY
	if eY != 0 {
		goto M
	}
	Fn2144(m, I)
	a = m.M
M:
	eZ = 0
	i7 = *(*int32)(unsafe.Add(a, _consts[0]))
	e0 = *(*int32)(unsafe.Add(a, uint32(i7+88)))
	if e0 == eZ {
		e1 = eZ
		goto b9
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(e0+4)))
	e1 = i8
b9:
	if e1 == 0 {
		goto ca
	}
	if x == 0 {
		j = d
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e2 {
		j = d
		goto a
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e3
	if e3 != 0 {
		j = d
		goto a
	}
	Fn2144(m, x)
	a = m.M
	j = d
	goto a
ca:
	if x == 0 {
		j = d
		goto a
	}
	i = x
	goto i
bY:
	if F == -2 {
		goto cb
	}
	i = b
	goto i
bV:
	dQ = S + S
	dR = 0
	if dR < dQ {
		goto cc
	}
	dS = dR
cd:
	bM = dS
	goto as
cc:
	dS = dQ
	goto cd
bW:
	bN = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dU = int32(uint32(bN)>>2) & 7
	if bN&32 == 0 {
		goto ce
	}
	if bN&64 != 0 {
		goto cf
	}
	dV = 28
cg:
	dW = b + dV
ch:
	dX = -1
	dY = Fn3112(m, dW+dU*bL, dU, dT, 46, 1)
	a = m.M
	if dY == dX {
		goto ci
	}
	dZ = dY + bL
cj:
	F = dZ
	goto bX
ce:
	iE = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dW = iE
	goto ch
cf:
	dV = 20
	goto cg
ci:
	dZ = dX
	goto cj
ax:
	eG = 0
	iY = *(*int32)(unsafe.Add(a, _consts[0]))
	eH = *(*int32)(unsafe.Add(a, uint32(iY+88)))
	if eH == eG {
		eI = eG
		goto ck
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(eH+4)))
	eI = iZ
ck:
	if eI == 0 {
		goto cl
	}
	x = b
	I = aI
	goto u
at:
	if f == 0 {
		goto N
	}
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eE {
		goto N
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eF
	if eF != 0 {
		goto N
	}
	Fn2144(m, f)
	a = m.M
N:
	iX = Fn1542(m, l0, b, 20280032)
	a = m.M
	aI = iX
	goto ax
b0:
	if aj < a9 {
		goto cm
	}
	bO = a9
cn:
	if !(-1 < bO) {
		iG = 0
		iH = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, iH, 16929449)
		a = m.M
		f = iG
		goto m
	}
	d0 = 20275416
	if aj < aE {
		bb = d0
		goto v
	}
	if a9 <= aE {
		bb = d0
		goto v
	}
	aF = bO - aE
	ba = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ba&64 == 0 {
		goto co
	}
	if ba&32 == 0 {
		goto cp
	}
	d1 = b + 20
cq:
	d2 = d1 + aE
	if aF != 1 {
		goto cr
	}
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(d2))))
	d4 = d3 & 255
	if d3 < 0 {
		goto cs
	}
	d5 = d4*24 + 20302276
ct:
	f = d5
	goto m
cm:
	bO = aj
	goto cn
v:
	f = bb
	goto m
co:
	d9 = b + 28
	ea = int32(uint32(ba)>>2) & 7
	if ba&32 != 0 {
		eb = d9
		goto cu
	}
	iK = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = iK
cu:
	iL = Fn3056(m, ea, eb+ea*aE, aF)
	a = m.M
	bb = iL
	goto v
cp:
	iI = *(*int32)(unsafe.Add(a, uint32(b+28)))
	d1 = iI
	goto cq
cr:
	ak = Fn3042(m, aF, 127)
	a = m.M
	if ak != 0 {
		goto cv
	}
	f = 0
	goto m
cs:
	d5 = d4<<5 + 20301252
	goto ct
cv:
	d6 = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	if d6&32 == 0 {
		goto cw
	}
	if d6&64 != 0 {
		goto cx
	}
	d7 = 28
cy:
	d8 = ak + d7
cz:
	if aF == 0 {
		bb = ak
		goto v
	}
	base.MemoryCopy(m, d8, d2, aF)
	f = ak
	goto m
cw:
	iJ = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	d8 = iJ
	goto cz
cx:
	d7 = 20
	goto cy
b1:
	ec = 0
	iM = *(*int32)(unsafe.Add(a, uint32(G+4)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM+87))))
	if iN&16 == ec {
		bd = ec
		goto cA
	}
	iO = m.G0
	ed = 16
	aG = iO - ed
	m.G0 = aG
	ee = 4
	ef = *(*int32)(unsafe.Add(a, uint32(f+ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(G+ee)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(eg+87))))
	if iP&ed == 0 {
		goto ay
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(ef+87))))
	if iQ&16 == 0 {
		goto ay
	}
	if G != f {
		goto cB
	}
	bP = 0
az:
	m.G0 = aG + 16
	bd = base.B2i32(bP == 0)
cA:
	ei = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ei {
		aH = bd
		goto L
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ej
	if ej != 0 {
		aH = bd
		goto L
	}
	Fn2144(m, bc)
	a = m.M
	aH = bd
	goto L
ay:
	eh = 12
	iS = *(*int32)(unsafe.Add(a, uint32(ef+eh)))
	iT = *(*int32)(unsafe.Add(a, uint32(eg+eh)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = iT
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = iS
	iU = *(*int32)(unsafe.Add(a, _consts[4]))
	iV = Fn4103(m, iU, 16856136, aG)
	a = m.M
	bP = -1
	goto az
cB:
	iR = Fn3168(m, G, f)
	a = m.M
	bP = iR
	goto az
b2:
	ep = be + a8
	eq = 0
	if eq < ep {
		goto cC
	}
	er = eq
cD:
	bR = er
	goto aw
cC:
	er = ep
	goto cD
b7:
	bS = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ew = int32(uint32(bS)>>2) & 7
	if bS&32 == 0 {
		goto cE
	}
	if bS&64 != 0 {
		goto cF
	}
	ex = 28
cG:
	ey = b + ex
cH:
	ez = -1
	eA = Fn3112(m, ey+ew*bf, ew, ev, 46, eo)
	a = m.M
	if eA == ez {
		goto cI
	}
	eB = eA + bf
cJ:
	bT = eB
	goto b8
b3:
	eu = es
	goto b4
b5:
	bf = eu
	goto b6
cE:
	iW = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ey = iW
	goto cH
cF:
	ex = 20
	goto cG
cI:
	eB = ez
	goto cJ
cl:
	aJ = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if F < bg {
		goto cK
	}
	i0 = Fn3182(m, b)
	a = m.M
	H = i0
n:
	eV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eV {
		x = H
		I = aI
		goto u
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eW
	if eW != 0 {
		x = H
		I = aI
		goto u
	}
	Fn2144(m, b)
	a = m.M
	x = H
	I = aI
	goto u
cK:
	if F < bg {
		goto cL
	}
	bU = bg
cM:
	if !(-1 < bU) {
		i1 = 0
		i2 = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, i2, 16929449)
		a = m.M
		H = i1
		goto n
	}
	eJ = 20275416
	if F < aJ {
		bi = eJ
		goto w
	}
	if bg <= aJ {
		bi = eJ
		goto w
	}
	aK = bU - aJ
	bh = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if bh&64 == 0 {
		goto cN
	}
	if bh&32 == 0 {
		goto cO
	}
	eK = b + 20
cP:
	eL = eK + aJ
	if aK != 1 {
		goto cQ
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(eL))))
	eN = eM & 255
	if eM < 0 {
		goto cR
	}
	eO = eN*24 + 20302276
cS:
	H = eO
	goto n
cL:
	bU = F
	goto cM
w:
	H = bi
	goto n
cN:
	eS = b + 28
	eT = int32(uint32(bh)>>2) & 7
	if bh&32 != 0 {
		eU = eS
		goto cT
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = i5
cT:
	i6 = Fn3056(m, eT, eU+eT*aJ, aK)
	a = m.M
	bi = i6
	goto w
cO:
	i3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	eK = i3
	goto cP
cQ:
	al = Fn3042(m, aK, 127)
	a = m.M
	if al != 0 {
		goto cU
	}
	H = 0
	goto n
cR:
	eO = eN<<5 + 20301252
	goto cS
cU:
	eP = *(*int32)(unsafe.Add(a, uint32(al+16)))
	if eP&32 == 0 {
		goto cV
	}
	if eP&64 != 0 {
		goto cW
	}
	eQ = 28
cX:
	eR = al + eQ
cY:
	if aK == 0 {
		bi = al
		goto w
	}
	base.MemoryCopy(m, eR, eL, aK)
	H = al
	goto n
cV:
	i4 = *(*int32)(unsafe.Add(a, uint32(al+28)))
	eR = i4
	goto cY
cW:
	eQ = 20
	goto cX
cb:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e4 {
		j = d
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e5
	if e5 != 0 {
		j = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	j = d
	goto a
bF:
	A = a6
	goto bG
bH:
	bV = A
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = e7
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	je = Fn859(m, e6, J, 5, 0)
	a = m.M
	k = je
	goto am
ao:
	Fn2144(m, fo)
	a = m.M
	h = 0
	goto f
I:
	jr = *(*int32)(unsafe.Add(a, uint32(fa)))
	if i == jr {
		goto cZ
	}
	h = L
	goto f
an:
	ff = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ff {
		goto aA
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fg
	if fg != 0 {
		goto aA
	}
	Fn2144(m, k)
	a = m.M
aA:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fi = *(*int32)(unsafe.Add(a, uint32(q+12)))
	fj = 20252432
	jl = m.G0
	K = jl - 32
	m.G0 = K
	if A != 0 {
		goto c0
	}
	bY = 20198636
c1:
	jm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jn = Fn4393(m, jm, fh)
	a = m.M
	if jn == 0 {
		goto c2
	}
	fk = Fn1655(m, fj)
	a = m.M
	if fk != -1 {
		goto aB
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if fl == 0 {
		goto aB
	}
	jo = *(*int32)(unsafe.Add(a, uint32(fl+4)))
	if jo != 0 {
		bk = 0
		goto aC
	}
aB:
	jp = Fn4398(m, fi, A, bY, d, fk)
	a = m.M
	bk = jp
aC:
	m.G0 = K + 32
	if bk == 0 {
		h = bj
		goto f
	}
	L = bk
	goto I
bL:
	if bX != 0 {
		L = k
		goto I
	}
	goto an
J:
	jk = Fn1831(m, fc, 20280444)
	a = m.M
	bX = jk
	goto bK
c0:
	bY = A
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = fj
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(K))) = fi
	jq = Fn859(m, fh, K, 5, 0)
	a = m.M
	bk = jq
	goto aC
cZ:
	js = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ju = *(*int32)(unsafe.Add(a, uint32(js+3872)))
	if jt != ju {
		h = L
		goto f
	}
	bZ = 0
	jv = Fn4400(m, l0, i, bZ)
	a = m.M
	if !(jv <= -1) {
		h = L
		goto f
	}
	fm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fm {
		h = bZ
		goto f
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fn
	if fn != 0 {
		h = bZ
		goto f
	}
	fo = L
	goto ao
bM:
	b0 = Fn1544(m, l0, h, 0)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fr {
		e = b0
		goto K
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fs
	if fs != 0 {
		e = b0
		goto K
	}
	Fn2144(m, h)
	a = m.M
	e = b0
	goto K
O:
	b6 = b5
	goto aq
bO:
	fv = 0
	fw = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	if fw < 1 {
		b5 = fv
		goto O
	}
	b4 = b2 + 16
	fx = fw
c3:
	jx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if jx == ft {
		goto c4
	}
	fy = fx + -1
	if fy == 0 {
		b5 = fv
		goto O
	}
	b4 = b4 + 4
	fx = fy
	goto c3
c5:
	b5 = 0
	goto O
bQ:
	fu = *(*int32)(unsafe.Add(a, uint32(b3+128)))
	if fu != 0 {
		b3 = fu
		goto bP
	}
	goto c5
c4:
	b6 = 1
	goto aq
bS:
	if e == 0 {
		s = e
		goto t
	}
	am = m.G0
	b7 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	jB = *(*int32)(unsafe.Add(a, uint32(b7+4)))
	if jB == 20187136 {
		goto c6
	}
	fA = *(*int32)(unsafe.Add(a, uint32(e)))
	if fA <= 1073741823 {
		goto c7
	}
	m.G0 = am
	ao = e
P:
	fG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fG {
		s = ao
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fH
	if fH != 0 {
		s = ao
		goto t
	}
	Fn2144(m, e)
	a = m.M
	s = ao
	goto t
c6:
	fB = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(fB) <= uint32(am) {
		b8 = b7
		goto aD
	}
	if uint32(am) < uint32(fB+-16384) {
		b8 = b7
		goto aD
	}
	jC = Fn3723(m, l0, 16789204)
	a = m.M
	if jC != 0 {
		an = 0
		goto j
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	b8 = jD
aD:
	b9 = 0
	aL = Fn1547(m, l0, e, b8)
	a = m.M
	if aL == b9 {
		an = b9
		goto j
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	T = Fn3750(m, l0, aL, jE)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fC {
		goto aE
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fD
	if fD != 0 {
		goto aE
	}
	Fn2144(m, aL)
	a = m.M
aE:
	if T == 0 {
		an = b9
		goto j
	}
	jF = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if jF == 20187136 {
		goto c8
	}
	m.G0 = am
	ao = T
	goto P
c7:
	*(*int32)(unsafe.Add(a, uint32(e))) = fA + 1
	m.G0 = am
	ao = e
	goto P
j:
	m.G0 = am
	ao = an
	goto P
c8:
	ca = Fn1544(m, l0, T, 0)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fE {
		an = ca
		goto j
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fF
	if fF != 0 {
		an = ca
		goto j
	}
	Fn2144(m, T)
	a = m.M
	an = ca
	goto j
p:
	cj = l1 + 20
	aO = *(*int32)(unsafe.Add(a, uint32(cj)))
	j1 = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	ck = j1 << 1
	j2 = m.G0
	O = j2 - 32
	m.G0 = O
	if -1 < ck {
		goto c9
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	aP = j3
aF:
	m.G0 = O + 32
	j8 = *(*int32)(unsafe.Add(a, uint32(cj)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8+80)))
	cl = Fn3114(m, j9, 0)
	a = m.M
	if cl == 0 {
		goto g
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cj)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka+84)))
	cm = Fn3114(m, kb, 0)
	a = m.M
	if cm == 0 {
		goto g
	}
	kc = *(*int32)(unsafe.Add(a, uint32(B+28)))
	if kc != 0 {
		goto aG
	}
	kd = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if kd != 0 {
		goto aG
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(B+32))))
	if ke == 0 {
		goto da
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	f4 = c + 16
	kf = m.G0
	ar = kf - 48
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = f4
	f5 = ar + 12
	Fn2994(m, f5)
	a = m.M
	kg = Fn3065(m, f5, 16956655, f4)
	a = m.M
	if -1 < kg {
		goto db
	}
	Fn2998(m, ar+12)
	a = m.M
	V = 0
dc:
	m.G0 = ar + 48
	if V == 0 {
		goto g
	}
	ki = Fn2158(m, B, 20280248, c+92)
	a = m.M
	if ki < 0 {
		goto x
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if f6 == 0 {
		goto dd
	}
	kj = Fn577(m, f6, V)
	a = m.M
	if kj != 0 {
		goto de
	}
dd:
	kk = m.G0
	bl = kk - 16
	m.G0 = bl
	f7 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(f7+87))))
	if kl&64 != 0 {
		goto df
	}
	km = *(*int32)(unsafe.Add(a, uint32(f7+12)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = km
	kn = *(*int32)(unsafe.Add(a, _consts[4]))
	ko = Fn4103(m, kn, 17046154, bl)
	a = m.M
y:
	m.G0 = bl + 16
de:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if bn == 0 {
		goto x
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ga {
		goto x
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gb
	if gb != 0 {
		goto x
	}
	Fn2144(m, bn)
	a = m.M
x:
	gc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gc {
		goto g
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gd
	if gd != 0 {
		goto g
	}
	Fn2144(m, V)
	a = m.M
g:
	gz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gz {
		goto q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gA
	if gA != 0 {
		goto q
	}
	Fn2144(m, N)
	a = m.M
	goto q
bk:
	ch = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ch == 0 {
		goto aH
	}
	fV = 4
	jV = *(*int32)(unsafe.Add(a, uint32(ch+fV)))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(jV+87))))
	if jW&fV == 0 {
		goto dg
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	if jX < 1 {
		goto aH
	}
dg:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
	fW = c + 32
	jY = m.G0
	aq = jY - 48
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = fW
	fX = aq + 12
	Fn2994(m, fX)
	a = m.M
	jZ = Fn3065(m, fX, 17019303, fW)
	a = m.M
	if -1 < jZ {
		goto dh
	}
	Fn2998(m, aq+12)
	a = m.M
	ci = 0
di:
	m.G0 = aq + 48
	if ci != 0 {
		N = ci
		goto p
	}
	goto q
bl:
	cf = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if cf == 0 {
		goto aI
	}
	fR = 4
	jQ = *(*int32)(unsafe.Add(a, uint32(cf+fR)))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(jQ+87))))
	if jR&fR == 0 {
		goto dj
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	if jS < 1 {
		goto aI
	}
dj:
	fS = *(*int32)(unsafe.Add(a, uint32(C)))
	if fS <= 1073741823 {
		goto dk
	}
	o = C
	goto c
aI:
	fT = 0
	jT = *(*int32)(unsafe.Add(a, uint32(C+8)))
	cg = Fn3159(m, C, 46, fT, jT, 1)
	a = m.M
	if cg == -2 {
		o = fT
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if -1 < cg {
		goto dl
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fU {
		o = aN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fU + 1
	o = aN
	goto c
dk:
	*(*int32)(unsafe.Add(a, uint32(C))) = fS + 1
	o = C
	goto c
dl:
	jU = Fn3181(m, aN, 0, cg)
	a = m.M
	o = jU
	goto c
aH:
	fY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fY {
		N = ap
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = fY + 1
	N = ap
	goto p
dh:
	j0 = Fn3011(m, aq+12)
	a = m.M
	ci = j0
	goto di
c9:
	fZ = *(*int32)(unsafe.Add(a, uint32(aO+112)))
	if fZ == 0 {
		goto dm
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ+68)))
	if f0 != 0 {
		j4 = Fn4506(m, aO, f0, int32(uint32(ck)>>1))
		a = m.M
		aP = j4
		goto aF
	}
dm:
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = -1
	j5 = *(*int32)(unsafe.Add(a, uint32(aO+44)))
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = j5
	f1 = *(*int32)(unsafe.Add(a, uint32(aO+92)))
	f2 = f1 + 16
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = f2
	f3 = 8
	j6 = *(*int32)(unsafe.Add(a, uint32(f1+f3)))
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = f2 + j6
	j7 = Fn927(m, ck, O+f3)
	a = m.M
	aP = j7
	goto aF
da:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	kp = m.G0
	as = kp - 48
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = c
	ge = as + 12
	Fn2994(m, ge)
	a = m.M
	kq = Fn3065(m, ge, 16878011, c)
	a = m.M
	if -1 < kq {
		goto dn
	}
	Fn2998(m, as+12)
	a = m.M
	at = 0
do:
	m.G0 = as + 48
	if at == 0 {
		goto g
	}
	ks = *(*int32)(unsafe.Add(a, _consts[11]))
	gf = Fn862(m, ks, at)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gg {
		goto aJ
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gh
	if gh != 0 {
		goto aJ
	}
	Fn2144(m, at)
	a = m.M
aJ:
	if gf == 0 {
		goto g
	}
	gi = l0 + 88
	bo = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gf
	if bo == 0 {
		goto Q
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gj {
		goto Q
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gk
	if gk != 0 {
		goto Q
	}
	Fn2144(m, bo)
	a = m.M
Q:
	kt = 0
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	gl = Fn4110(m, cn)
	a = m.M
	P = Fn1776(m)
	a = m.M
	if P == kt {
		goto z
	}
	aQ = Fn925(m, cl, cm, aP)
	a = m.M
	if aQ != 0 {
		goto dp
	}
	gm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gm {
		goto z
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gn
	if gn != 0 {
		goto z
	}
	Fn2144(m, P)
	a = m.M
z:
	Fn4131(m, gl)
	a = m.M
dq:
	gv = l0 + 88
	kv = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	kw = 1
	*(*uint8)(unsafe.Add(a, uint32(B+32))) = uint8(kw)
	gw = B + 28
	bp = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = kv
	if bp == 0 {
		goto R
	}
	gx = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gx {
		goto R
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gy
	if gy != 0 {
		goto R
	}
	Fn2144(m, bp)
	a = m.M
R:
	goto g
db:
	kh = Fn3011(m, ar+12)
	a = m.M
	V = kh
	goto dc
df:
	bm = Fn1146(m, B, V)
	a = m.M
	if bm == 0 {
		goto y
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < f8 {
		goto y
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = f9
	if f9 != 0 {
		goto y
	}
	Fn2144(m, bm)
	a = m.M
	goto y
dn:
	kr = Fn3011(m, as+12)
	a = m.M
	at = kr
	goto do
dp:
	au = Fn1402(m, cn, aQ, P, 0)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gp {
		goto aK
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gq
	if gq != 0 {
		goto aK
	}
	Fn2144(m, P)
	a = m.M
aK:
	gr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gr {
		goto aL
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gs
	if gs != 0 {
		goto aL
	}
	Fn2144(m, aQ)
	a = m.M
aL:
	if au == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(au+20))) = aP
	Fn4100(m, cn, gl)
	a = m.M
	ku = Fn5136(m, au)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gt {
		goto aM
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gu
	if gu != 0 {
		goto aM
	}
	Fn2144(m, au)
	a = m.M
aM:
	goto dq
ai:
	Fn2144(m, g)
	a = m.M
	av = gX
	goto l
ah:
	gS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gS {
		goto aN
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gT
	if gT != 0 {
		goto aN
	}
	Fn2144(m, s)
	a = m.M
aN:
	cs = 0
	if g == cs {
		av = cs
		goto l
	}
	gU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gU {
		av = cs
		goto l
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gV
	gW = 0
	if gV != 0 {
		av = gW
		goto l
	}
	gX = gW
	goto ai
bs:
	cq = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if cq == 0 {
		goto aO
	}
	gK = 4
	kC = *(*int32)(unsafe.Add(a, uint32(cq+gK)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC+87))))
	if kD&gK == 0 {
		goto dr
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cq+8)))
	if kE < 1 {
		goto aO
	}
dr:
	gL = *(*int32)(unsafe.Add(a, uint32(D)))
	if gL <= 1073741823 {
		goto ds
	}
	g = D
	goto d
aO:
	gM = 0
	kF = *(*int32)(unsafe.Add(a, uint32(D+8)))
	cr = Fn3159(m, D, 46, gM, kF, 1)
	a = m.M
	if cr == -2 {
		g = gM
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if -1 < cr {
		goto dt
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gN {
		g = aS
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = gN + 1
	g = aS
	goto d
ds:
	*(*int32)(unsafe.Add(a, uint32(D))) = gL + 1
	g = D
	goto d
dt:
	kG = Fn3181(m, aS, 0, cr)
	a = m.M
	g = kG
	goto d
bt:
	kI = Fn2467(m, gO, g)
	a = m.M
	gP = kI
	goto bu
bo:
	aT = 0
	if aw == aT {
		aU = aT
		goto r
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g1 {
		aU = aT
		goto r
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g2
	if g2 != 0 {
		aU = aT
		goto r
	}
	Fn2144(m, aw)
	a = m.M
	aU = aT
	goto r
ae:
	kK = Fn2468(m, t, l1)
	a = m.M
	g0 = kK
	goto bn
af:
	g4 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	g5 = t + 8
	g6 = t + 20
	p = *(*int32)(unsafe.Add(a, uint32(g6)))
	v = t + 32
	if p != v {
		g7 = p
		goto du
	}
	kO = *(*int32)(unsafe.Add(a, uint32(g5)))
	if kO < 1 {
		ct = p
		goto dv
	}
	kP = *(*int64)(unsafe.Add(a, uint32(p)+56))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(p)+48))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(u))) = kW
	g7 = u
du:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = E
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(v))) = E
	*(*int32)(unsafe.Add(a, uint32(t+24))) = -1
	*(*int32)(unsafe.Add(a, uint32(t+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(g5))) = E
	*(*int32)(unsafe.Add(a, uint32(g6))) = v
	ct = g7
dv:
	if g4 < 1 {
		goto dw
	}
	cu = ct
	br = g4
dx:
	aV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if aV == 0 {
		ax = br
		goto A
	}
	if aV == 20214372 {
		ax = br
		goto A
	}
	cv = br + -1
	g8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < g8 {
		ax = cv
		goto A
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g9
	if g9 != 0 {
		ax = cv
		goto A
	}
	Fn2144(m, aV)
	a = m.M
	ax = cv
A:
	if 0 < ax {
		cu = cu + 8
		br = ax
		goto dx
	}
dw:
	if p == v {
		goto dy
	}
	Fn2365(m, ct)
	a = m.M
dy:
	goto bq
}
func Fn4287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var en, k, ba, bb, bc, al, bd, be, bf, bg, bh, bi, am, eo, bj, c int32
	var ep, eq, er, u, l, bk, bl, bm, bn, bo, bp, an, bq, es, br, et int32
	var bs, bt, B, bu, ao, C, bv, eu, D, bw, E, bx, ev, F, ap, by int32
	var bz, bA, bB, bC, G, aq, ar, bD, bE, bF, bG, as, bH, bI, bJ, bK int32
	var bL, n, ew, at, ex, ey, bM, bN, v, bO, bP, i, bQ, bR, bS, bT int32
	var bU, bV, au, bW, ez, bX, eA, bY, bZ, H, b0, av, I, b1, eB, J int32
	var b2, aw, b3, b4, b5, b6, b7, b8, eC, q, ax, eD, eE, b9, ca, w int32
	var cb, cc, d, cd, ce, cf, cg, ch, ci, ay, cj, eF, ck, cl, eG, cm int32
	var eH, cn, co, cp, cq, K, L, cr, N, cs, O, ct, cu, cv, cw, cx int32
	var cy, cz, az, aA, aB, cA, P, cB, eI, Q, cC, cD, cE, eJ, cF, cG int32
	var R, cH, cI, eK, cJ, cK, aC, cL, cM, eL, eM, cN, cO, e, cP, eN int32
	var cQ, cR, cS, cT, cU, cV, aD, cW, eO, cX, eP, S, cY, T, cZ, c0 int32
	var U, c1, c2, c3, aE, eQ, c4, c5, aF, aG, c6, c7, eR, V, eS, j int32
	var c8, c9, da, db, dc, aH, dd, eT, de, eU, W, df, X, dg, dh, Y int32
	var di, dj, dk, Z, dl, dm, x, o, dn, eV, do, dp, dq, dr, aI, ds int32
	var eW, dt, eX, r, aJ, aK, aa, aL, p, ab, f, eY, eZ, ac, aM, du int32
	var aN, dv, aO, dw, aP, dx, aQ, ad, aR, ae, af, aS, ag, dy, e0, dz int32
	var dA, e1, dB, aT, ah, s, e2, dC, dD, e3, dE, dF, e4, e5, dG, aU int32
	var e6, e7, dH, dI, y, dJ, g, dK, dL, dM, dN, aV, dO, e8, dP, e9 int32
	var aW, dQ, aX, dR, aY, dS, aZ, dT, a0, dU, a1, fa, fb, t, a2, fc int32
	var fd, dV, dW, z, dX, dY, h, dZ, d0, d1, d2, d3, a3, d4, fe, d5 int32
	var ff, d6, d7, d8, ai, aj, a4, d9, a5, ea, eb, ec, ed, ee, ef, ak int32
	var eg, a6, eh, fg, a7, ei, a8, A, ej, fh, ek, a9, el, em, b int32
	en = m.G0
	k = en - 16
	m.G0 = k
	ba = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ba != 20235928 {
		goto I
	}
	bb = 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	al = bb << (uint(int32(uint32(l2)>>(uint(l1)%32))) % 32)
	if bc&al == 0 {
		b = bb
		goto a
	}
	bd = l0 + 16
	be = int32(int64(al) + int64(int32(-1)))
	bf = base.I32_popcnt(bc & be)
	bg = *(*int32)(unsafe.Add(a, uint32(bd+bf<<3)))
	if bg != 0 {
		goto J
	}
	bh = 1
	bi = bf << (uint(bh) % 32)
	am = bi | bh
	eo = *(*int32)(unsafe.Add(a, uint32(bd+am<<2)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	bj = Fn4287(m, eo, l1+5, l2, l3, k+8)
	a = m.M
	if bj != 3 {
		b = bj
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ep != 20235928 {
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if eq&-2 != 2 {
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if er == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if u != 0 {
		goto K
	}
	E = 20309480
i:
	bx = 12
	ev = *(*int32)(unsafe.Add(a, uint32(l0+bx)))
	*(*int32)(unsafe.Add(a, uint32(E+bx))) = ev
	F = E
L:
	if F != 0 {
		goto M
	}
	ap = 0
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		b = ap
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		b = ap
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = ap
a:
	m.G0 = k + 16
	return b
b:
	b = 3
	goto a
d:
	ej = 12
	fh = *(*int32)(unsafe.Add(a, uint32(l0+ej)))
	*(*int32)(unsafe.Add(a, uint32(A+ej))) = fh
	ek = A + am<<2 + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = c
	el = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < el {
		goto j
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = em
	if em != 0 {
		goto j
	}
	Fn2144(m, a9)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = A
	goto b
I:
	if ba != 20235716 {
		goto N
	}
	cG = l0 + 8
	R = int32(uint32(l2)>>(uint(l1)%32)) & 31
	cH = *(*int32)(unsafe.Add(a, uint32(cG+R<<2)))
	if cH != 0 {
		goto O
	}
	b = 1
	goto a
J:
	b5 = 0
	b6 = Fn2162(m, bg, l3, 2)
	a = m.M
	if b6 < b5 {
		b = b5
		goto a
	}
	if b6 != 0 {
		goto P
	}
	b = 1
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n != 0 {
		goto Q
	}
	A = 20309480
	goto d
M:
	bA = 16
	bB = F + bA
	bC = bB + bi<<2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	aq = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+bA)))
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bD + 1
R:
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar
	if G == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto e
	}
	Fn2144(m, G)
	a = m.M
e:
	bG = bB + am<<2
	as = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
S:
	*(*int32)(unsafe.Add(a, uint32(bG))) = aq
	bI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bJ
	if bJ != 0 {
		goto k
	}
	Fn2144(m, as)
	a = m.M
k:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = F
	goto b
K:
	l = Fn4222(m, 20235928, u)
	a = m.M
	if l == 0 {
		F = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l+8))) = u
	if u < 1 {
		goto m
	}
	bk = u << 2
	if bk == 0 {
		goto m
	}
	base.MemoryFill(m, l+16, int32(0), bk)
m:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[10]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+3836)))
	bo = bn + 4
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	an = l + -8
	*(*int32)(unsafe.Add(a, uint32(bp))) = an
	bq = l + -4
	es = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp | es&3
	*(*int32)(unsafe.Add(a, uint32(l+12))) = bl
	br = bm + 3824
	et = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(br))) = et + bs
	*(*int32)(unsafe.Add(a, uint32(an))) = bn
	*(*int32)(unsafe.Add(a, uint32(bo))) = an
	bt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bt < bs {
		E = l
		goto i
	}
	B = 16
	bu = bl
	ao = bt
T:
	C = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	if C == 0 {
		D = ao
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		D = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bv + 1
	eu = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	D = eu
n:
	*(*int32)(unsafe.Add(a, uint32(l+B))) = C
	bw = bu + 1
	if bw < D {
		B = B + 4
		bu = bw
		ao = D
		goto T
	}
	E = l
	goto i
Q:
	ew = 20235928
	if -1 < n {
		goto U
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	i = 0
V:
	if i == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(i+8))) = n
	if n < 1 {
		goto o
	}
	bQ = n << 2
	if bQ == 0 {
		goto o
	}
	base.MemoryFill(m, i+16, int32(0), bQ)
o:
	bR = 0
	bS = *(*int32)(unsafe.Add(a, _consts[10]))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+3836)))
	bU = bT + 4
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	au = i + -8
	*(*int32)(unsafe.Add(a, uint32(bV))) = au
	bW = i + -4
	ez = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV | ez&3
	*(*int32)(unsafe.Add(a, uint32(i+12))) = bR
	bX = bS + 3824
	eA = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eA + bY
	*(*int32)(unsafe.Add(a, uint32(au))) = bT
	*(*int32)(unsafe.Add(a, uint32(bU))) = au
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bZ < bY {
		A = i
		goto d
	}
	H = 16
	b0 = bR
	av = bZ
X:
	I = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	if I == 0 {
		J = av
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		J = av
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b1 + 1
	eB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	J = eB
p:
	*(*int32)(unsafe.Add(a, uint32(i+H))) = I
	b2 = b0 + 1
	if J <= b2 {
		A = i
		goto d
	}
	H = H + 4
	b0 = b2
	av = J
	goto X
W:
	aw = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		b = aw
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		b = aw
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = aw
	goto a
U:
	at = 0
	ex = *(*int32)(unsafe.Add(a, _consts[16]))
	ey = *(*int32)(unsafe.Add(a, _consts[17]))
	bM = 3
	bN = *(*int32)(unsafe.Add(a, _consts[18]))
	v = Fn4221(m, (ex+ey*n+bM)&-4, (int32(uint32(bN)>>14)&1+base.B2i32(bN&24 != at))<<(uint(bM)%32))
	a = m.M
	if v == at {
		bP = at
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = ew
	bO = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < bO {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = bO + 1
Z:
	Fn2197(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+8))) = n
	bP = v
Y:
	i = bP
	goto V
P:
	b7 = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b8&-2 == b7 {
		b = b7
		goto a
	}
	eC = 20235928
	q = b8 + -2
	if -1 < q {
		goto aa
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	d = 0
ab:
	if d == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = q
	if q < 1 {
		goto q
	}
	cd = q << 2
	if cd == 0 {
		goto q
	}
	base.MemoryFill(m, d+16, int32(0), cd)
q:
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[10]))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+3836)))
	ch = cg + 4
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ay = d + -8
	*(*int32)(unsafe.Add(a, uint32(ci))) = ay
	cj = d + -4
	eF = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci | eF&3
	ck = 12
	*(*int32)(unsafe.Add(a, uint32(d+ck))) = ce
	cl = cf + 3824
	eG = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = eG + cm
	*(*int32)(unsafe.Add(a, uint32(ay))) = cg
	*(*int32)(unsafe.Add(a, uint32(ch))) = ay
	eH = *(*int32)(unsafe.Add(a, uint32(l0+ck)))
	cn = eH & be
	co = base.I32_popcnt(cn)
	cp = co << (uint(cm) % 32)
	if cn == ce {
		goto ad
	}
	cq = 20
	K = l0 + cq
	L = d + cq
	cr = cp
ae:
	N = *(*int32)(unsafe.Add(a, uint32(K+-4)))
	if N == 0 {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cs {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cs + 1
r:
	*(*int32)(unsafe.Add(a, uint32(L+-4))) = N
	O = *(*int32)(unsafe.Add(a, uint32(K)))
	if O == 0 {
		goto s
	}
	ct = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ct {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ct + 1
s:
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	cu = 8
	cv = cr + -2
	if cv != 0 {
		K = K + cu
		L = L + cu
		cr = cv
		goto ae
	}
ad:
	cw = cp + 2
	cx = l0 + 8
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if uint32(cy) <= uint32(cw) {
		goto af
	}
	cz = co << 3
	az = cy
	aA = cz + d + 16
	aB = cz + l0 + 24
	cA = cw
ag:
	P = *(*int32)(unsafe.Add(a, uint32(aB)))
	if P == 0 {
		Q = az
		goto t
	}
	cB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cB {
		Q = az
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cB + 1
	eI = *(*int32)(unsafe.Add(a, uint32(cx)))
	Q = eI
t:
	*(*int32)(unsafe.Add(a, uint32(aA))) = P
	cC = 4
	cD = cA + 1
	if uint32(cD) < uint32(Q) {
		az = Q
		aA = aA + cC
		aB = aB + cC
		cA = cD
		goto ag
	}
af:
	cE = 12
	eJ = *(*int32)(unsafe.Add(a, uint32(l0+cE)))
	*(*int32)(unsafe.Add(a, uint32(d+cE))) = eJ & int32(int64(al)^int64(int32(-1)))
ac:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	if d != 0 {
		goto ah
	}
	cF = 0
ai:
	b = cF
	goto a
aa:
	ax = 0
	eD = *(*int32)(unsafe.Add(a, _consts[16]))
	eE = *(*int32)(unsafe.Add(a, _consts[17]))
	b9 = 3
	ca = *(*int32)(unsafe.Add(a, _consts[18]))
	w = Fn4221(m, (eD+eE*q+b9)&-4, (int32(uint32(ca)>>14)&1+base.B2i32(ca&24 != ax))<<(uint(b9)%32))
	a = m.M
	if w == ax {
		cc = ax
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(w+4))) = eC
	cb = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < cb {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = cb + 1
ak:
	Fn2197(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w+8))) = q
	cc = w
aj:
	d = cc
	goto ab
ah:
	cF = 3
	goto ai
N:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l2 == e0 {
		goto al
	}
	b = 1
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	cI = Fn4287(m, cH, l1+5, l2, l3, k+12)
	a = m.M
	switch cI {
	default:
		b = cI
		goto a
	case 2:
	case 3:
		goto am
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	V = eR + -1
	if V != 0 {
		goto an
	}
	b = 2
	goto a
am:
	eK = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	cJ = 20235716
	cK = 0
	aC = *(*int32)(unsafe.Add(a, _consts[20]))
	cL = *(*int32)(unsafe.Add(a, _consts[21]))
	if aC&4 == cK {
		cO = cL
		goto ao
	}
	cM = *(*int32)(unsafe.Add(a, _consts[22]))
	eL = *(*int32)(unsafe.Add(a, uint32(cM+16)))
	eM = *(*int32)(unsafe.Add(a, uint32(cM+12)))
	cN = eL + eM
	cO = cL + cN<<2 + (cN+3)&-4 + 4
ao:
	e = Fn4221(m, cO, (int32(uint32(aC)>>14)&1+base.B2i32(aC&24 != cK))<<3)
	a = m.M
	if e == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = cJ
	cP = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < cP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = cP + 1
ap:
	Fn2197(m, e)
	a = m.M
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if eN&4 == 0 {
		goto u
	}
	Fn1893(m, e, cJ)
	a = m.M
u:
	if e == 0 {
		goto aq
	}
	cQ = 0
	cR = e + 8
	base.MemoryFill(m, cR, cQ, int32(128))
	cS = *(*int32)(unsafe.Add(a, _consts[10]))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+3836)))
	cU = cT + 4
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aD = e + -8
	*(*int32)(unsafe.Add(a, uint32(cV))) = aD
	cW = e + -4
	eO = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cV | eO&3
	*(*int32)(unsafe.Add(a, uint32(e+136))) = eK
	cX = cS + 3824
	eP = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = eP + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cT
	*(*int32)(unsafe.Add(a, uint32(cU))) = aD
	S = cQ
ar:
	cY = l0 + S
	T = *(*int32)(unsafe.Add(a, uint32(cY+8)))
	if T == 0 {
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cZ {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cZ + 1
v:
	c0 = e + S
	*(*int32)(unsafe.Add(a, uint32(c0+8))) = T
	U = *(*int32)(unsafe.Add(a, uint32(cY+12)))
	if U == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = c1 + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c0+12))) = U
	c2 = S + 8
	if c2 != 128 {
		S = c2
		goto ar
	}
	c3 = cR + R<<2
	aE = *(*int32)(unsafe.Add(a, uint32(c3)))
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(c3))) = eQ
	c4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c5
	if c5 != 0 {
		goto x
	}
	Fn2144(m, aE)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	goto b
aq:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c6 {
		b = aF
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c7
	if c7 != 0 {
		b = aF
		goto a
	}
	Fn2144(m, aG)
	a = m.M
	b = aF
	goto a
an:
	if V < 16 {
		goto as
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	j = Fn4220(m, 20235716)
	a = m.M
	if j == 0 {
		goto at
	}
	c8 = 0
	base.MemoryFill(m, j+8, c8, int32(128))
	c9 = *(*int32)(unsafe.Add(a, _consts[10]))
	da = *(*int32)(unsafe.Add(a, uint32(c9+3836)))
	db = da + 4
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aH = j + -8
	*(*int32)(unsafe.Add(a, uint32(dc))) = aH
	dd = j + -4
	eT = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc | eT&3
	*(*int32)(unsafe.Add(a, uint32(j+136))) = eS
	de = c9 + 3824
	eU = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(de))) = eU + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = da
	*(*int32)(unsafe.Add(a, uint32(db))) = aH
	W = c8
au:
	df = l0 + W
	X = *(*int32)(unsafe.Add(a, uint32(df+8)))
	if X == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dg {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dg + 1
y:
	dh = j + W
	*(*int32)(unsafe.Add(a, uint32(dh+8))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(df+12)))
	if Y == 0 {
		goto z
	}
	di = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < di {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = di + 1
z:
	*(*int32)(unsafe.Add(a, uint32(dh+12))) = Y
	dj = W + 8
	if dj != 128 {
		W = dj
		goto au
	}
at:
	if j != 0 {
		goto av
	}
	b = 0
	goto a
as:
	x = V << 1
	if x != 0 {
		goto aw
	}
	r = 20309480
A:
	if r != 0 {
		goto ax
	}
	b = 0
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(j+136))) = V
	dk = j + R<<2 + 8
	Z = *(*int32)(unsafe.Add(a, uint32(dk)))
	if Z == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dl {
		goto f
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dm
	if dm != 0 {
		goto f
	}
	Fn2144(m, Z)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	goto b
ax:
	aJ = r + 16
	aK = 0
	aa = aK
	aL = cG
	p = aK
	ab = aK
ay:
	if R == aa {
		aS = p
		ag = ab
		goto B
	}
	f = *(*int32)(unsafe.Add(a, uint32(aL)))
	if f == 0 {
		aS = p
		ag = ab
		goto B
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if eY != 20235928 {
		goto az
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if eZ&-2 != 2 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if ac == 0 {
		goto C
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+20)))
	du = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < du {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = du + 1
aA:
	aN = aJ + p<<2
	*(*int32)(unsafe.Add(a, uint32(aN))) = ac
	dv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if dv < 1073741824 {
		aQ = dv
		ad = aM
		aR = aN
		goto g
	}
	ae = aM
	af = aN
h:
	*(*int32)(unsafe.Add(a, uint32(af+4))) = ae
	aS = p + 2
	ag = int32(int64(ab) | int64(int32(1)<<(uint(aa)%32)))
B:
	dy = aa + 1
	if dy != 32 {
		aa = dy
		aL = aL + 4
		p = aS
		ab = ag
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	*(*int32)(unsafe.Add(a, uint32(r+12))) = ag
	goto b
aw:
	o = Fn4222(m, 20235928, x)
	a = m.M
	if o == 0 {
		r = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o+8))) = x
	if x < 1 {
		goto D
	}
	dn = x << 2
	if dn == 0 {
		goto D
	}
	base.MemoryFill(m, o+16, int32(0), dn)
D:
	eV = 0
	do = *(*int32)(unsafe.Add(a, _consts[10]))
	dp = *(*int32)(unsafe.Add(a, uint32(do+3836)))
	dq = dp + 4
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aI = o + -8
	*(*int32)(unsafe.Add(a, uint32(dr))) = aI
	ds = o + -4
	eW = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr | eW&3
	*(*int32)(unsafe.Add(a, uint32(o+12))) = eV
	dt = do + 3824
	eX = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = eX + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dp
	*(*int32)(unsafe.Add(a, uint32(dq))) = aI
	r = o
	goto A
g:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
	ae = ad
	af = aR
	goto h
az:
	aP = aJ + p<<2
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		ae = f
		af = aP
		goto h
	}
	aQ = dx
	ad = f
	aR = aP
	goto g
C:
	aO = aJ + p<<2
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(f)))
	if dw < 1073741824 {
		aQ = dw
		ad = f
		aR = aO
		goto g
	}
	ae = f
	af = aO
	goto h
al:
	dz = 1
	dA = l0 + 8
	e1 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if e1 < dz {
		b = dz
		goto a
	}
	dB = l0 + 16
	aT = 0
	ah = aT
	s = aT
aB:
	e2 = *(*int32)(unsafe.Add(a, uint32(dB+ah)))
	dC = Fn2162(m, l3, e2, 2)
	a = m.M
	if dC < 0 {
		b = aT
		goto a
	}
	if dC == 1 {
		goto aC
	}
	dD = s + 2
	e3 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if dD < e3 {
		ah = ah + 8
		s = dD
		goto aB
	}
	b = 1
	goto a
aC:
	dE = 2
	dF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e4 = base.I32_div_s(dF, dE)
	switch e4 + -1 {
	case 0:
		b = dE
		goto a
	case 1:
		goto aD
	default:
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	fb = 20236140
	t = dF + -2
	if -1 < t {
		goto aE
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	h = 0
aF:
	if h == 0 {
		b = 0
		goto a
	}
	if t < 1 {
		goto E
	}
	dZ = t << 2
	if dZ == 0 {
		goto E
	}
	base.MemoryFill(m, h+16, int32(0), dZ)
E:
	d0 = *(*int32)(unsafe.Add(a, _consts[10]))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+3836)))
	d2 = d1 + 4
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	a3 = h + -8
	*(*int32)(unsafe.Add(a, uint32(d3))) = a3
	d4 = h + -4
	fe = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d3 | fe&3
	*(*int32)(unsafe.Add(a, uint32(h+12))) = fa
	*(*int32)(unsafe.Add(a, uint32(h+8))) = t
	d5 = d0 + 3824
	ff = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = 1
	*(*int32)(unsafe.Add(a, uint32(d5))) = ff + d6
	*(*int32)(unsafe.Add(a, uint32(a3))) = d1
	*(*int32)(unsafe.Add(a, uint32(d2))) = a3
	if s < d6 {
		goto aG
	}
	d7 = 20
	d8 = s
	ai = h + d7
	aj = l0 + d7
aH:
	a4 = *(*int32)(unsafe.Add(a, uint32(aj+-4)))
	d9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d9 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = d9 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(ai+-4))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ea = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ea {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ea + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5
	eb = 8
	ec = d8 + -2
	if ec != 0 {
		d8 = ec
		ai = ai + eb
		aj = aj + eb
		goto aH
	}
aG:
	ed = s + 2
	ee = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ee <= ed {
		a8 = h
		goto F
	}
	ef = ed
	ak = ah
	eg = ee
aK:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+24+ak)))
	eh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eh {
		a7 = eg
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eh + 1
	fg = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = fg
aL:
	*(*int32)(unsafe.Add(a, uint32(h+ak+16))) = a6
	ei = ef + 1
	if ei < a7 {
		ef = ei
		ak = ak + 4
		eg = a7
		goto aK
	}
	a8 = h
F:
	*(*int32)(unsafe.Add(a, uint32(l4))) = a8
	goto b
aD:
	e5 = 20235928
	dG = 2
	aU = 0
	e6 = *(*int32)(unsafe.Add(a, _consts[16]))
	e7 = *(*int32)(unsafe.Add(a, _consts[17]))
	dH = 3
	dI = *(*int32)(unsafe.Add(a, _consts[18]))
	y = Fn4221(m, (e6+e7*dG+dH)&-4, (int32(uint32(dI)>>14)&1+base.B2i32(dI&24 != aU))<<(uint(dH)%32))
	a = m.M
	if y == aU {
		g = aU
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = e5
	dJ = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < dJ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = dJ + 1
aN:
	Fn2197(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+8))) = dG
	g = y
aM:
	if g == 0 {
		b = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+8))) = 2
	dK = *(*int32)(unsafe.Add(a, _consts[10]))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+3836)))
	dM = dL + 4
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aV = g + -8
	*(*int32)(unsafe.Add(a, uint32(dN))) = aV
	dO = g + -4
	e8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dN | e8&3
	dP = dK + 3824
	e9 = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dL
	*(*int32)(unsafe.Add(a, uint32(dM))) = aV
	if s != 0 {
		goto aO
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	dQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dQ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dQ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	dR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if dR < 1073741824 {
		a0 = aX
		dU = dR
		goto G
	}
	a1 = aX
H:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = a1
	*(*int32)(unsafe.Add(a, uint32(g+12))) = int32(1) << (uint(int32(uint32(l2)>>(uint(l1)%32))) % 32)
	a8 = g
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(a0))) = dU + 1
	a1 = a0
	goto H
aO:
	aY = *(*int32)(unsafe.Add(a, uint32(dB)))
	dS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dS + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	dT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dT {
		a1 = aZ
		goto H
	}
	a0 = aZ
	dU = dT
	goto G
aE:
	a2 = 0
	fc = *(*int32)(unsafe.Add(a, _consts[24]))
	fd = *(*int32)(unsafe.Add(a, _consts[22]))
	dV = 3
	dW = *(*int32)(unsafe.Add(a, _consts[25]))
	z = Fn4221(m, (fc+fd*t+dV)&-4, (int32(uint32(dW)>>14)&1+base.B2i32(dW&24 != a2))<<(uint(dV)%32))
	a = m.M
	if z == a2 {
		dY = a2
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(z+4))) = fb
	dX = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < dX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = dX + 1
aS:
	Fn2197(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z+8))) = t
	dY = z
aR:
	h = dY
	goto aF
}
func Fn6046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, gV, b, gW, dF, dG, gX, aE, dH, dI, al, E, cy, gY, bq, gZ int32
	var g0, dJ, g1, g2, g3, dK, g4, dL, g5, g6, g7, g8, g9, aF, dM, dN int32
	var dO, dP, cz, dQ, cA, cB, am, ha, hb, hc, V, hd, he, hf, dR, hg int32
	var dS, hh, hi, dT, dU, dV, hj, dW, hk, dX, cC, dY, dZ, d0, d1, d2 int32
	var d3, hl, hm, hn, d4, cD, d5, d6, ho, hp, j, cE, W, cF, br, o int32
	var bs, h, aG, d7, d8, cG, hq, hr, d9, ea, aH, X, aI, eb, ec, bt int32
	var Y, cH, F, hs, cI, ht, ed, hu, ee, hv, cJ, hw, cK, hx, ef, hy int32
	var cL, hz, eg, cM, eh, hA, cN, cO, hB, bu, hC, hD, hE, ei, bv, ej int32
	var cP, bw, bx, cQ, cR, ek, el, em, cS, en, cT, eo, ep, g, l, z int32
	var cU, d, c, Z, p, A, aJ, aa, eq, ab, G, B, cV, an, er, es int32
	var et, eu, ev, ao, by, bz, bA, hF, cW, ew, ex, ey, cX, bB, ez, eA int32
	var ac, cY, ap, e, eB, eC, eD, eE, eF, eG, bC, ad, bD, bE, hG, bF int32
	var eH, aK, bG, eI, ae, eJ, af, H, C, bH, aq, eK, I, J, eL, hH int32
	var aL, eM, eN, aM, hI, aN, eO, eP, aO, hJ, aP, eQ, eR, eS, aQ, hK int32
	var eT, K, q, r, hL, bI, cZ, hM, eU, eV, eW, c0, c1, bJ, ar, as int32
	var bK, eX, hN, eY, eZ, hO, e0, e1, e2, e3, e4, at, bL, bM, bN, hP int32
	var c2, e5, e6, e7, c3, bO, e8, e9, L, N, fa, hQ, aR, fb, fc, aS int32
	var hR, aT, fd, fe, aU, hS, aV, ff, fg, fh, aW, hT, fi, O, s, t int32
	var hU, bP, c4, hV, fj, fk, fl, c5, c6, bQ, au, av, bR, fm, hW, fn int32
	var fo, hX, fp, hY, hZ, h0, c7, c8, h1, h2, fq, fr, h3, fs, ft, fu int32
	var fv, ag, bS, aw, f, fw, P, Q, fx, h4, aX, fy, fz, aY, h5, aZ int32
	var fA, fB, a0, h6, a1, fC, fD, fE, a2, h7, fF, R, u, v, h8, bT int32
	var c9, h9, fG, fH, fI, da, db, bU, ax, ay, bV, fJ, ia, fK, fL, ib int32
	var fM, fN, fO, fP, fQ, fR, bW, ah, bX, bY, ic, bZ, fS, a3, b0, fT int32
	var fU, fV, fW, fX, fY, fZ, a4, a5, n, a6, a7, az, a8, f0, f1, f2 int32
	var S, T, f3, id, a9, f4, f5, ba, ie, bb, f6, f7, bc, ig, bd, f8 int32
	var f9, ga, be, ih, gb, U, w, x, ii, b1, dc, ij, gc, gd, ge, dd int32
	var de, b2, aA, aB, b3, gf, ik, gg, gh, il, gi, im, in, io, df, ip int32
	var gj, gk, gl, gm, gn, gp, gq, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, bf, bg, bh, bi, bj, bk, bl, gr, ai, gs, gt, gu, ce, gv, gw int32
	var cf, dg, gx, dh, di, gy, aC, bm, bn, aD, cg, dj, dk, dl, dm, dn int32
	var do, gz, gA, gB, gC, gD, dp, dq, dr, ds, ch, iq, gE, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, dt, cs, du, ct, cu, gF, y, D, aj int32
	var ak, gG, ir, is, it, dv, dw, iu, iv, gH, gI, iw, ix, iy, gJ, iz int32
	var iA, iB, dx, iC, gK, iD, iE, iF, dy, iG, dz, gL, gM, dA, iH, iI int32
	var dB, iJ, dC, gN, iK, iL, iM, dD, iN, gO, cv, gP, gQ, cw, iO, iP int32
	var bo, gR, gS, gT, gU, i, k, iQ, iR int32
	var bp, iS, iT, iU, iV, iW, cx int64
	_, _, _, _, _, _, _, _, _, _ = g9, hg, hm, hZ, in, is, iy, iA, iE, iL
	dE = 0
	gV = m.G0
	b = gV - 176
	m.G0 = b
	if l3 == dE {
		dF = dE
		goto ar
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	dF = gW
ar:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dG
	gX = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gX
	iS = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iS
	iT = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iT
	iU = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iU
	iV = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iV
	iW = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iW
	if l1 == dG {
		goto I
	}
	if l2 != 1 {
		goto I
	}
	if l3 == 0 {
		al = l1
		goto as
	}
I:
	aE = 0
	dH = 1
	dI = Fn4244(m, l1, l2, aE, l3, 20448300, dH, dH, aE, aE, b+112)
	a = m.M
	if dI == aE {
		i = b
		k = aE
		goto a
	}
	al = dI
as:
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	cy = b + 64
	gY = m.G0
	bq = gY - 16
	m.G0 = bq
	if E != 0 {
		goto at
	}
	Fn515(m, cy)
	a = m.M
	aF = 1
l:
	m.G0 = bq + 16
	if aF == 0 {
		i = b
		k = 0
		goto a
	}
	dM = dF + l2
	dN = dM + -1
	if dN != 0 {
		goto au
	}
	d5 = 1
av:
	d6 = 0
	ho = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j = 17589888
	cE = hp
	W = d5
	cF = d6
	br = ho
	o = d6
J:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bs == 0 {
		goto aw
	}
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cx
aw:
	h = Fn743(m, int32(uint32(br+7)>>3)*5, 0)
	a = m.M
	if h != 0 {
		goto ax
	}
	aG = 0
	if o == aG {
		i = b
		k = aG
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		i = b
		k = aG
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	if d8 == 0 {
		gT = b
		gU = aG
		goto K
	}
	i = b
	k = aG
a:
	iQ = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if iQ == 0 {
		goto ay
	}
	Fn515(m, i+64)
	a = m.M
ay:
	iR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if iR == 0 {
		goto az
	}
	Fn515(m, i+16)
	a = m.M
az:
	m.G0 = i + 176
	return k
at:
	gZ = *(*int32)(unsafe.Add(a, uint32(E+4)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ+87))))
	if g0&16 == 0 {
		goto aA
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(E+16)))
	if dJ&64 != 0 {
		goto aB
	}
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, g2, 16810890)
	a = m.M
	aF = g1
	goto l
aA:
	dL = 0
	g5 = Fn516(m, E, cy, dL)
	a = m.M
	if g5 != 0 {
		goto aC
	}
	aF = 131072
	goto l
aB:
	if dJ&32 == 0 {
		goto aD
	}
	dK = E + 20
aE:
	*(*int32)(unsafe.Add(a, uint32(cy))) = dK
	*(*int32)(unsafe.Add(a, uint32(b+68))) = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	*(*int32)(unsafe.Add(a, uint32(b+72))) = g4
	aF = 1
	goto l
aD:
	g3 = *(*int32)(unsafe.Add(a, uint32(E+28)))
	dK = g3
	goto aE
aC:
	g6 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+12)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = g7
	g8 = *(*int32)(unsafe.Add(a, _consts[4]))
	g9 = Fn4103(m, g8, 17045398, bq)
	a = m.M
	aF = dL
	goto l
au:
	dO = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if dO != 0 {
		goto aF
	}
	cA = dN
	cB = 1
aG:
	am = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if am == 0 {
		dT = cA
		goto L
	}
	ha = *(*int32)(unsafe.Add(a, uint32(am+4)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha+87))))
	if hb&8 != 0 {
		goto aH
	}
	hc = m.G0
	V = hc - 16
	m.G0 = V
	hd = *(*int32)(unsafe.Add(a, _consts[4]))
	if am != 20198636 {
		goto aI
	}
	dR = 16920033
aJ:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 16841824
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 17042609
	*(*int32)(unsafe.Add(a, uint32(V))) = 17001561
	hg = Fn4103(m, hd, 16847981, V)
	a = m.M
	m.G0 = V + 16
	i = b
	k = 0
	goto a
aF:
	dP = 0
	cz = Fn2163(m, dO)
	a = m.M
	if cz < dP {
		i = b
		k = dP
		goto a
	}
	dQ = dM + -2
	if dQ == 0 {
		d5 = cz
		goto av
	}
	cA = dQ
	cB = cz
	goto aG
M:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d3 == 20198044 {
		goto N
	}
	hl = Fn2627(m, d3, 20198044)
	a = m.M
	if hl != 0 {
		goto N
	}
	hm = Fn4136(m)
	a = m.M
	d4 = 0
aK:
	cD = Fn6040(m, d4, am, 32, 61)
	a = m.M
	if cD == 0 {
		i = b
		k = 0
		goto a
	}
	j = cD + 16
	cE = d0
	W = cB
	cF = d1
	br = d2
	o = cD
	goto J
L:
	dU = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if dU == 0 {
		goto aL
	}
	dV = 0
	hj = Fn516(m, dU, b+16, dV)
	a = m.M
	if hj != 0 {
		i = b
		k = dV
		goto a
	}
	if uint32(dT) < 2 {
		cC = 0
		goto aM
	}
aL:
	dW = 0
	hk = *(*int32)(unsafe.Add(a, uint32(al+16)))
	dX = Fn2163(m, hk)
	a = m.M
	if dX < dW {
		i = b
		k = dW
		goto a
	}
	cC = dX
aM:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am != 0 {
		d0 = dZ
		d1 = cC
		d2 = dY
		goto M
	}
	j = 17589888
	cE = dZ
	W = cB
	cF = cC
	br = dY
	o = 0
	goto J
aH:
	dS = cA + -1
	if dS != 0 {
		dT = dS
		goto L
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d0 = hi
	d1 = 0
	d2 = hh
	goto M
aI:
	he = *(*int32)(unsafe.Add(a, uint32(am+4)))
	hf = *(*int32)(unsafe.Add(a, uint32(he+12)))
	dR = hf
	goto aJ
N:
	hn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d4 = hn
	goto aK
K:
	Fn2144(m, o)
	a = m.M
	i = gT
	k = gU
	goto a
ax:
	cG = *(*int32)(unsafe.Add(a, uint32(h+256)))
	if cG == 0 {
		d9 = h
		goto O
	}
	hq = *(*int32)(unsafe.Add(a, uint32(h+264)))
	if hq == 0 {
		goto aN
	}
	hr = *(*int32)(unsafe.Add(a, uint32(cG+20)))
	ea = hr
aO:
	aH = cE
	X = br
	aI = ea
aP:
	if X < 8 {
		cP = aH
		bw = X
		bx = aI
		goto P
	}
	eb = int32(uint32(X) >> 3)
	ec = 0
	bt = ec
	Y = aI
	cH = ec
aQ:
	F = aH + bt
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(j+hs))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(j+ht))))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(F+2))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(j+hu))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(F+3))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(j+hv))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(F+4))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(j+hw))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(F+5))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(j+hx))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(F+6))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(j+hy))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(F+7))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(j+hz))))
	if uint32((cI|ed|ee|cJ|cK|ef|cL|eg)&255) <= 31 {
		goto aR
	}
	bv = bt
	ej = cH
aS:
	if bv < 1 {
		cP = aH
		bw = X
		bx = aI
		goto P
	}
	cP = aH + bv
	bw = X - bv
	bx = aI + ej*5
P:
	if bw == 0 {
		dz = bx
		goto w
	}
	cQ = 0
	cR = cP
	ek = cQ
	el = bw
	em = bx
	cS = cQ
	en = cQ
aT:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if W == 0 {
		goto Q
	}
	if cT != 61 {
		goto Q
	}
	eo = 1
	ep = cS + 1
aU:
	g = cR
	l = ek
	z = cT
	cU = eo
	d = el
	c = em
	Z = base.B2i32(cT == 61)
	p = ep
	A = en
R:
	switch cU {
	case 0:
		goto aV
	default:
	}
	if bs == 0 {
		goto S
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	if e9&32 != 0 {
		bf = g
		bg = l
		bh = z
		bi = d
		bj = c
		bk = Z
		bl = A
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fa = 0
	if L&3 == fa {
		goto T
	}
	if N == 0 {
		goto T
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if hQ != 61 {
		goto aW
	}
	au = L
	av = N
h:
	bR = au
	fm = av
aX:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if hW != 61 {
		goto aY
	}
	fo = bR
aZ:
	if fo == 0 {
		goto S
	}
	hX = e9 | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(hX)
	bf = g
	bg = l
	bh = z
	bi = d
	bj = c
	bk = Z
	bl = A
m:
	gr = bf
	ai = bg
	gs = bh
	gt = 1
	gu = bi
	ce = bj
	gv = bk
	gw = p
	cf = bl
a0:
	dg = gr
	gx = gs
	dh = gt
	di = gu
	gy = gv
	aC = gw
U:
	switch dh {
	case 0:
		goto a1
	default:
	}
	bm = di + -1
	if bm == 0 {
		y = ai
		D = ce
		aj = aC
		ak = cf
		goto g
	}
	bn = dg + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	cg = base.B2i32(aD == 61)
	if W == 0 {
		goto a2
	}
	if aD == 61 {
		goto a3
	}
a2:
	g = bn
	l = ai
	z = aD
	cU = 0
	d = bm
	c = ce
	Z = cg
	p = aC
	A = cf
	goto R
O:
	ea = d9
	goto aO
aN:
	d9 = cG + 16
	goto O
b:
	if h == 0 {
		goto V
	}
	cv = *(*int32)(unsafe.Add(a, uint32(h+256)))
	if cv == 0 {
		goto x
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < gP {
		goto x
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = gQ
	if gQ != 0 {
		goto x
	}
	Fn2144(m, cv)
	a = m.M
x:
	cw = *(*int32)(unsafe.Add(a, _consts[10]))
	iO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[33])))
	if iO != 0 {
		goto a4
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(h))) = iP
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[33]))) = 1
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[34]))) = h
a5:
	bo = 0
	if o == bo {
		i = b
		k = bo
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gR {
		i = b
		k = bo
		goto a
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gS
	if gS != 0 {
		i = b
		k = bo
		goto a
	}
	gT = b
	gU = bo
	goto K
y:
	gN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if gN == 20198044 {
		goto W
	}
	iK = Fn2627(m, gN, 20198044)
	a = m.M
	if iK != 0 {
		goto W
	}
	iL = Fn4136(m)
	a = m.M
	dD = 0
a6:
	if dD == 0 {
		goto b
	}
	iN = *(*int32)(unsafe.Add(a, uint32(dD)))
	if dC+p == 8 {
		goto a7
	}
	gO = 16947632
a8:
	Fn4116(m, iN, gO)
	a = m.M
	goto b
w:
	if o == 0 {
		goto z
	}
	gL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gL {
		goto z
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gM
	if gM != 0 {
		goto z
	}
	Fn2144(m, o)
	a = m.M
z:
	dA = *(*int32)(unsafe.Add(a, uint32(h+256)))
	if dA == 0 {
		dB = h
		goto X
	}
	iH = *(*int32)(unsafe.Add(a, uint32(h+264)))
	if iH == 0 {
		goto a9
	}
	iI = *(*int32)(unsafe.Add(a, uint32(dA+20)))
	dB = iI
X:
	iJ = Fn744(m, h, dz-dB)
	a = m.M
	i = b
	k = iJ
	goto a
ba:
	if 6 < uint32(y) {
		goto Y
	}
	if int32(1)<<(uint(y)%32)&74 == 0 {
		goto Y
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if gG == 20198044 {
		goto Z
	}
	ir = Fn2627(m, gG, 20198044)
	a = m.M
	if ir != 0 {
		goto Z
	}
	is = Fn4136(m)
	a = m.M
	dv = 0
bb:
	if dv == 0 {
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(h+256)))
	if dw == 0 {
		gH = h
		goto aa
	}
	iu = *(*int32)(unsafe.Add(a, uint32(h+264)))
	if iu == 0 {
		goto bc
	}
	iv = *(*int32)(unsafe.Add(a, uint32(dw+20)))
	gI = iv
bd:
	iw = *(*int32)(unsafe.Add(a, uint32(dv)))
	ix = base.I32_div_s(D-gI, int32(5))
	*(*int32)(unsafe.Add(a, uint32(b))) = ix<<3 + y
	iy = Fn4103(m, iw, 16999591, b)
	a = m.M
	goto b
be:
	bv = X & 2147483640
	ej = eb
	goto aS
aR:
	cM = 4
	eh = 5
	hA = eg | cL<<(uint(eh)%32)
	*(*uint8)(unsafe.Add(a, uint32(Y+cM))) = uint8(hA)
	cN = 3
	cO = 2
	hB = ef<<(uint(cO)%32) | cK<<7 | int32(uint32(cL&248)>>(uint(cN)%32))
	*(*uint8)(unsafe.Add(a, uint32(Y+cN))) = uint8(hB)
	bu = 1
	hC = int32(uint32(cK&254)>>(uint(bu)%32)) | cJ<<(uint(cM)%32)
	*(*uint8)(unsafe.Add(a, uint32(Y+cO))) = uint8(hC)
	hD = ee<<(uint(bu)%32) | cI<<6 | int32(uint32(cJ&240)>>(uint(cM)%32))
	*(*uint8)(unsafe.Add(a, uint32(Y+bu))) = uint8(hD)
	hE = int32(uint32(cI&252)>>(uint(cO)%32)) | ed<<(uint(cN)%32)
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(hE)
	ei = cH + bu
	if eb != ei {
		bt = bt + 8
		Y = Y + eh
		cH = ei
		goto aQ
	}
	goto be
Q:
	eo = 0
	ep = cS
	goto aU
g:
	goto ba
A:
	gF = du + -1
	if gF != 0 {
		cR = dt + 1
		ek = cs
		el = gF
		em = ct
		cS = p
		en = cu
		goto aT
	}
	y = cs
	D = ct
	aj = p
	ak = cu
	goto g
n:
	dt = cn
	cs = 3
	du = cp
	ct = cq
	cu = co + cr<<5
	goto A
bf:
	cn = g + e
	co = ac
	cp = d - e
	cq = c + e
	cr = ap
	goto n
o:
	dt = ci
	cs = 6
	du = ck
	ct = cl
	cu = cj + cm<<5
	goto A
bg:
	ci = g + e
	cj = ac
	ck = d - e
	cl = c + e
	cm = ap
	goto o
B:
	iq = dq + ds<<5
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(iq)
	gE = 1
	aH = dp + gE
	X = dr + -1
	aI = ch + gE
	goto aP
bh:
	dp = g + e
	dq = ac
	dr = d - e
	ds = ap
	ch = eB
	goto B
ab:
	dp = gz
	dq = gA
	dr = gB
	ds = gD
	ch = gC
	goto B
p:
	bf = b8
	bg = cc
	bh = b9
	bi = ca
	bj = cb
	bk = Z
	bl = cd
	goto m
bi:
	b8 = g + e
	b9 = eA
	ca = d - e
	cb = c + e
	cc = cY
	cd = ap
	goto p
bj:
	y = at
	D = C + 1
	aj = p
	ak = c2
	goto g
bk:
	y = ah
	D = c + f + 1
	aj = p
	ak = bZ
	goto g
bl:
	y = ao
	D = B + 1
	aj = 0
	ak = cW
	goto g
bm:
	y = ad
	D = c + e + 1
	aj = 0
	ak = bF
	goto g
q:
	dt = b4
	cs = 1
	du = b6
	ct = b7
	cu = b5
	goto A
bn:
	b4 = g + f
	b5 = ag
	b6 = d - f
	b7 = c + f
	goto q
bo:
	b4 = g + e
	b5 = ac
	b6 = d - e
	b7 = c + e
	goto q
ac:
	gr = gk
	ai = gl
	gs = gm
	gt = 0
	gu = gn
	ce = gp
	gv = Z
	gw = p + 1
	cf = gq
	goto a0
bp:
	gk = fS
	gl = ah
	gm = a3
	gn = f ^ -1 + d
	gp = c + f + 1
	gq = bZ
	goto ac
r:
	if bs == 0 {
		goto ad
	}
	f0 = int32(1) << (uint(n&7) % 32)
	f1 = b + 144 + int32(uint32(n)>>3)
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	if f0&f2 != 0 {
		bf = a4
		bg = a5
		bh = n
		bi = a6
		bj = a7
		bk = az
		bl = a8
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f3 = 0
	if S&3 == f3 {
		goto ae
	}
	if T == 0 {
		goto ae
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if id != n&255 {
		goto bq
	}
	aA = S
	aB = T
i:
	b3 = aA
	gf = aB
br:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if ik != n&255 {
		goto bs
	}
	gh = b3
bt:
	if gh == 0 {
		goto ad
	}
	il = int32(int64(f2) | int64(f0))
	*(*uint8)(unsafe.Add(a, uint32(f1))) = uint8(il)
	bf = a4
	bg = a5
	bh = n
	bi = a6
	bj = a7
	bk = az
	bl = a8
	goto m
af:
	a4 = fU
	a5 = fV
	n = fW
	a6 = fX
	a7 = fY
	az = 0
	a8 = fZ
	goto r
bu:
	fv = z
	ag = aJ
	bS = l
	aw = A
	f = 0
bv:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	if fw&32 != 0 {
		goto bw
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fx = 0
	if P&3 == fx {
		goto ag
	}
	if Q == 0 {
		goto ag
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if h4 != 61 {
		goto bx
	}
	ax = P
	ay = Q
j:
	bV = ax
	fJ = ay
by:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if ia != 61 {
		goto bz
	}
	fL = bV
bA:
	if fL == 0 {
		dC = bS
		goto y
	}
	ib = fw | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(ib)
bw:
	fM = c + f
	fN = 2
	fO = 3
	switch bS {
	case 0:
		goto bn
	case 1:
		bW = fN
		ah = fN
		bX = fO
		bY = fO
		goto s
	case 2:
		goto bB
	case 3:
		goto bC
	case 4:
		goto bD
	case 5:
		goto bE
	case 6:
		goto bF
	case 7:
		goto bG
	default:
	}
	b8 = g + f
	b9 = fv
	ca = d - f
	cb = c + f
	cc = bS
	cd = aw
	goto p
aV:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(j+z))))
	if !(uint32(aJ) <= 31) {
		a4 = g
		a5 = l
		n = z
		a6 = d
		a7 = c
		az = Z
		a8 = A
		goto r
	}
	if p != 0 {
		goto bH
	}
	if W != 0 {
		goto bI
	}
	aa = g
	eq = z
	ab = aJ
	G = d
	B = c
	cV = l
	an = A
bJ:
	er = 2
	es = 3
	switch cV {
	case 0:
		b4 = aa
		b5 = ab
		b6 = G
		b7 = B
		goto q
	case 1:
		ao = er
		by = es
		bz = er
		bA = es
		goto t
	case 2:
		cn = aa
		co = ab
		cp = G
		cq = B
		cr = an
		goto n
	case 3:
		goto bK
	case 4:
		goto bL
	case 5:
		ci = aa
		cj = ab
		ck = G
		cl = B
		cm = an
		goto o
	case 6:
		goto bM
	case 7:
		gz = aa
		gA = ab
		gB = G
		gC = B
		gD = an
		goto ab
	default:
		b8 = aa
		b9 = eq
		ca = G
		cb = B
		cc = cV
		cd = an
		goto p
	}
bN:
	gk = eH
	gl = ad
	gm = aK
	gn = e ^ -1 + d
	gp = c + e + 1
	gq = bF
	goto ac
bH:
	if bs == 0 {
		dC = l
		goto y
	}
	if W != 0 {
		goto bu
	}
	ae = g
	eJ = z
	af = aJ
	H = d
	C = c
	bH = l
	aq = A
bO:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	if eK&32 != 0 {
		goto bP
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eL = 0
	if I&3 == eL {
		goto ah
	}
	if J == 0 {
		goto ah
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if hH != 61 {
		goto bQ
	}
	ar = I
	as = J
k:
	bK = ar
	eX = as
bR:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if hN != 61 {
		goto bS
	}
	eZ = bK
bT:
	if eZ == 0 {
		dC = bH
		goto y
	}
	hO = eK | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(hO)
bP:
	e0 = 2
	e1 = 3
	switch bH {
	case 0:
		b4 = ae
		b5 = af
		b6 = H
		b7 = C
		goto q
	case 1:
		at = e0
		bL = e1
		bM = e0
		bN = e1
		goto u
	case 2:
		cn = ae
		co = af
		cp = H
		cq = C
		cr = aq
		goto n
	case 3:
		goto bU
	case 4:
		goto bV
	case 5:
		ci = ae
		cj = af
		ck = H
		cl = C
		cm = aq
		goto o
	case 6:
		goto bW
	case 7:
		gz = ae
		gA = af
		gB = H
		gC = C
		gD = aq
		goto ab
	default:
		b8 = ae
		b9 = eJ
		ca = H
		cb = C
		cc = bH
		cd = aq
		goto p
	}
bI:
	eA = z
	ac = aJ
	cY = l
	ap = A
	e = 0
bX:
	eB = c + e
	eC = 2
	eD = 3
	switch cY {
	case 0:
		goto bo
	case 1:
		bC = eC
		ad = eC
		bD = eD
		bE = eD
		goto v
	case 2:
		goto bf
	case 3:
		goto bY
	case 4:
		goto bZ
	case 5:
		goto bg
	case 6:
		goto b0
	case 7:
		goto bh
	default:
		goto bi
	}
b1:
	a4 = cX
	a5 = ao
	n = bB
	a6 = ey
	a7 = ex
	az = base.B2i32(bB == 61)
	a8 = cW
	goto r
t:
	hF = int32(int64(int32(uint32(ab&255)>>(uint(bz)%32))) + int64(an<<(uint(bA)%32)))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(hF)
	cW = by & ab
	if G == 1 {
		goto bl
	}
	ew = 1
	ex = B + ew
	ey = G + -1
	cX = aa + ew
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(j+bB))))
	if uint32(ez) < 32 {
		aa = cX
		eq = bB
		ab = ez
		G = ey
		B = ex
		cV = ao
		an = cW
		goto bJ
	}
	goto b1
bK:
	ev = 4
	ao = ev
	by = 15
	bz = ev
	bA = 1
	goto t
bL:
	eu = 1
	ao = 5
	by = eu
	bz = eu
	bA = 4
	goto t
bM:
	et = 7
	ao = et
	by = et
	bz = 3
	bA = 2
	goto t
b2:
	fU = g + bG
	fV = ad
	fW = aK
	fX = d - bG
	fY = c + bG
	fZ = bF
	goto af
v:
	hG = int32(int64(int32(uint32(ac&255)>>(uint(bC)%32))) + int64(ap<<(uint(bD)%32)))
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(hG)
	bF = bE & ac
	if d+-1 == e {
		goto bm
	}
	eH = g + e + 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if aK == 61 {
		goto bN
	}
	bG = e + 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(j+aK))))
	if uint32(eI) <= 31 {
		eA = aK
		ac = eI
		cY = ad
		ap = bF
		e = bG
		goto bX
	}
	goto b2
bY:
	eG = 4
	bC = eG
	ad = eG
	bD = 1
	bE = 15
	goto v
bZ:
	eF = 1
	bC = eF
	ad = 5
	bD = 4
	bE = eF
	goto v
b0:
	eE = 7
	bC = 3
	ad = eE
	bD = 2
	bE = eE
	goto v
b3:
	a4 = c3
	a5 = at
	n = bO
	a6 = e7
	a7 = e6
	az = base.B2i32(bO == 61)
	a8 = c2
	goto r
C:
	eZ = 0
	goto bT
c:
	if K == 0 {
		goto C
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if hL == 61 {
		c1 = q
		bJ = r
		goto ai
	}
	if uint32(r) < 4 {
		c1 = q
		bJ = r
		goto ai
	}
	bI = q
	cZ = r
b4:
	hM = *(*int32)(unsafe.Add(a, uint32(bI)))
	eU = hM ^ 1027423549
	eV = -2139062144
	if (16843008-eU|eU)&eV != eV {
		ar = bI
		as = cZ
		goto k
	}
	eW = bI + 4
	c0 = cZ + -4
	if 3 < uint32(c0) {
		bI = eW
		cZ = c0
		goto b4
	}
	c1 = eW
	bJ = c0
ai:
	if bJ == 0 {
		goto C
	}
	ar = c1
	as = bJ
	goto k
ah:
	K = base.B2i32(J != eL)
	q = I
	r = J
	goto c
bQ:
	aL = J + -1
	eM = 0
	eN = base.B2i32(aL != eM)
	aM = I + 1
	if aM&3 == eM {
		K = eN
		q = aM
		r = aL
		goto c
	}
	if aL == 0 {
		K = eN
		q = aM
		r = aL
		goto c
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if hI == 61 {
		ar = aM
		as = aL
		goto k
	}
	aN = J + -2
	eO = 0
	eP = base.B2i32(aN != eO)
	aO = I + 2
	if aO&3 == eO {
		K = eP
		q = aO
		r = aN
		goto c
	}
	if aN == 0 {
		K = eP
		q = aO
		r = aN
		goto c
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if hJ == 61 {
		ar = aO
		as = aN
		goto k
	}
	aP = J + -3
	eQ = 0
	eR = base.B2i32(aP != eQ)
	eS = 3
	aQ = I + eS
	if aQ&eS == eQ {
		K = eR
		q = aQ
		r = aP
		goto c
	}
	if aP == 0 {
		K = eR
		q = aQ
		r = aP
		goto c
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if hK == 61 {
		ar = aQ
		as = aP
		goto k
	}
	eT = J + -4
	K = base.B2i32(eT != 0)
	q = I + 4
	r = eT
	goto c
bS:
	eY = eX + -1
	if eY != 0 {
		bK = bK + 1
		eX = eY
		goto bR
	}
	goto C
u:
	hP = int32(int64(int32(uint32(af&255)>>(uint(bM)%32))) + int64(aq<<(uint(bN)%32)))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(hP)
	c2 = bL & af
	if H == 1 {
		goto bj
	}
	e5 = 1
	e6 = C + e5
	e7 = H + -1
	c3 = ae + e5
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(j+bO))))
	if uint32(e8) < 32 {
		ae = c3
		eJ = bO
		af = e8
		H = e7
		C = e6
		bH = at
		aq = c2
		goto bO
	}
	goto b3
bU:
	e4 = 4
	at = e4
	bL = 15
	bM = e4
	bN = 1
	goto u
bV:
	e3 = 1
	at = 5
	bL = e3
	bM = e3
	bN = 4
	goto u
bW:
	e2 = 7
	at = e2
	bL = e2
	bM = 3
	bN = 2
	goto u
S:
	if 6 < uint32(l) {
		goto b5
	}
	if int32(1)<<(uint(l)%32)&74 != 0 {
		y = l
		D = c
		aj = p
		ak = A
		goto g
	}
b5:
	fp = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if fp == 20198044 {
		goto aj
	}
	hY = Fn2627(m, fp, 20198044)
	a = m.M
	if hY != 0 {
		goto aj
	}
	hZ = Fn4136(m)
	a = m.M
	c7 = 0
b6:
	if c7 == 0 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h+256)))
	if c8 == 0 {
		fq = h
		goto ak
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(h+264)))
	if h1 == 0 {
		goto b7
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c8+20)))
	fr = h2
b8:
	h3 = *(*int32)(unsafe.Add(a, uint32(c7)))
	fs = 16947666
	if c == fr {
		goto b9
	}
	ft = fs
ca:
	if l != 0 {
		goto cb
	}
	fu = ft
cc:
	Fn4116(m, h3, fu)
	a = m.M
	goto b
D:
	fo = 0
	goto aZ
d:
	if O == 0 {
		goto D
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if hU == 61 {
		c6 = s
		bQ = t
		goto al
	}
	if uint32(t) < 4 {
		c6 = s
		bQ = t
		goto al
	}
	bP = s
	c4 = t
cd:
	hV = *(*int32)(unsafe.Add(a, uint32(bP)))
	fj = hV ^ 1027423549
	fk = -2139062144
	if (16843008-fj|fj)&fk != fk {
		au = bP
		av = c4
		goto h
	}
	fl = bP + 4
	c5 = c4 + -4
	if 3 < uint32(c5) {
		bP = fl
		c4 = c5
		goto cd
	}
	c6 = fl
	bQ = c5
al:
	if bQ == 0 {
		goto D
	}
	au = c6
	av = bQ
	goto h
T:
	O = base.B2i32(N != fa)
	s = L
	t = N
	goto d
aW:
	aR = N + -1
	fb = 0
	fc = base.B2i32(aR != fb)
	aS = L + 1
	if aS&3 == fb {
		O = fc
		s = aS
		t = aR
		goto d
	}
	if aR == 0 {
		O = fc
		s = aS
		t = aR
		goto d
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if hR == 61 {
		au = aS
		av = aR
		goto h
	}
	aT = N + -2
	fd = 0
	fe = base.B2i32(aT != fd)
	aU = L + 2
	if aU&3 == fd {
		O = fe
		s = aU
		t = aT
		goto d
	}
	if aT == 0 {
		O = fe
		s = aU
		t = aT
		goto d
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if hS == 61 {
		au = aU
		av = aT
		goto h
	}
	aV = N + -3
	ff = 0
	fg = base.B2i32(aV != ff)
	fh = 3
	aW = L + fh
	if aW&fh == ff {
		O = fg
		s = aW
		t = aV
		goto d
	}
	if aV == 0 {
		O = fg
		s = aW
		t = aV
		goto d
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if hT == 61 {
		au = aW
		av = aV
		goto h
	}
	fi = N + -4
	O = base.B2i32(fi != 0)
	s = L + 4
	t = fi
	goto d
aY:
	fn = fm + -1
	if fn != 0 {
		bR = bR + 1
		fm = fn
		goto aX
	}
	goto D
aj:
	h0 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c7 = h0
	goto b6
ak:
	fr = fq
	goto b8
b7:
	fq = c8 + 16
	goto ak
b9:
	ft = 16947693
	goto ca
cb:
	fu = fs
	goto cc
ce:
	fU = g + b0
	fV = ah
	fW = a3
	fX = d - b0
	fY = c + b0
	fZ = bZ
	goto af
E:
	fL = 0
	goto bA
e:
	if R == 0 {
		goto E
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if h8 == 61 {
		db = u
		bU = v
		goto am
	}
	if uint32(v) < 4 {
		db = u
		bU = v
		goto am
	}
	bT = u
	c9 = v
cf:
	h9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	fG = h9 ^ 1027423549
	fH = -2139062144
	if (16843008-fG|fG)&fH != fH {
		ax = bT
		ay = c9
		goto j
	}
	fI = bT + 4
	da = c9 + -4
	if 3 < uint32(da) {
		bT = fI
		c9 = da
		goto cf
	}
	db = fI
	bU = da
am:
	if bU == 0 {
		goto E
	}
	ax = db
	ay = bU
	goto j
ag:
	R = base.B2i32(Q != fx)
	u = P
	v = Q
	goto e
bx:
	aX = Q + -1
	fy = 0
	fz = base.B2i32(aX != fy)
	aY = P + 1
	if aY&3 == fy {
		R = fz
		u = aY
		v = aX
		goto e
	}
	if aX == 0 {
		R = fz
		u = aY
		v = aX
		goto e
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if h5 == 61 {
		ax = aY
		ay = aX
		goto j
	}
	aZ = Q + -2
	fA = 0
	fB = base.B2i32(aZ != fA)
	a0 = P + 2
	if a0&3 == fA {
		R = fB
		u = a0
		v = aZ
		goto e
	}
	if aZ == 0 {
		R = fB
		u = a0
		v = aZ
		goto e
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if h6 == 61 {
		ax = a0
		ay = aZ
		goto j
	}
	a1 = Q + -3
	fC = 0
	fD = base.B2i32(a1 != fC)
	fE = 3
	a2 = P + fE
	if a2&fE == fC {
		R = fD
		u = a2
		v = a1
		goto e
	}
	if a1 == 0 {
		R = fD
		u = a2
		v = a1
		goto e
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if h7 == 61 {
		ax = a2
		ay = a1
		goto j
	}
	fF = Q + -4
	R = base.B2i32(fF != 0)
	u = P + 4
	v = fF
	goto e
bz:
	fK = fJ + -1
	if fK != 0 {
		bV = bV + 1
		fJ = fK
		goto by
	}
	goto E
s:
	ic = int32(int64(int32(uint32(ag&255)>>(uint(bW)%32))) + int64(aw<<(uint(bX)%32)))
	*(*uint8)(unsafe.Add(a, uint32(fM))) = uint8(ic)
	bZ = bY & ag
	if d+-1 == f {
		goto bk
	}
	fS = g + f + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	if a3 == 61 {
		goto bp
	}
	b0 = f + 1
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(j+a3))))
	if uint32(fT) <= 31 {
		fv = a3
		ag = fT
		bS = ah
		aw = bZ
		f = b0
		goto bv
	}
	goto ce
bC:
	fR = 4
	bW = fR
	ah = fR
	bX = 1
	bY = 15
	goto s
bG:
	dp = g + f
	dq = ag
	dr = d - f
	ds = aw
	ch = fM
	goto B
bF:
	fQ = 7
	bW = 3
	ah = fQ
	bX = 2
	bY = fQ
	goto s
bE:
	ci = g + f
	cj = ag
	ck = d - f
	cl = c + f
	cm = aw
	goto o
bD:
	fP = 1
	bW = fP
	ah = 5
	bX = 4
	bY = fP
	goto s
bB:
	cn = g + f
	co = ag
	cp = d - f
	cq = c + f
	cr = aw
	goto n
ad:
	gi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if gi == 20198044 {
		goto an
	}
	im = Fn2627(m, gi, 20198044)
	a = m.M
	if im != 0 {
		goto an
	}
	in = Fn4136(m)
	a = m.M
	df = 0
cg:
	if df == 0 {
		goto b
	}
	ip = *(*int32)(unsafe.Add(a, uint32(df)))
	if az != 0 {
		goto ch
	}
	gj = 16947807
ci:
	Fn4116(m, ip, gj)
	a = m.M
	goto b
F:
	gh = 0
	goto bt
f:
	if U == 0 {
		goto F
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ii == n&255 {
		de = w
		b2 = x
		goto ao
	}
	if uint32(x) < 4 {
		de = w
		b2 = x
		goto ao
	}
	b1 = w
	dc = x
cj:
	ij = *(*int32)(unsafe.Add(a, uint32(b1)))
	gc = ij ^ n&255*16843009
	gd = -2139062144
	if (16843008-gc|gc)&gd != gd {
		aA = b1
		aB = dc
		goto i
	}
	ge = b1 + 4
	dd = dc + -4
	if 3 < uint32(dd) {
		b1 = ge
		dc = dd
		goto cj
	}
	de = ge
	b2 = dd
ao:
	if b2 == 0 {
		goto F
	}
	aA = de
	aB = b2
	goto i
ae:
	U = base.B2i32(T != f3)
	w = S
	x = T
	goto f
bq:
	a9 = T + -1
	f4 = 0
	f5 = base.B2i32(a9 != f4)
	ba = S + 1
	if ba&3 == f4 {
		U = f5
		w = ba
		x = a9
		goto f
	}
	if a9 == 0 {
		U = f5
		w = ba
		x = a9
		goto f
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if ie == n&255 {
		aA = ba
		aB = a9
		goto i
	}
	bb = T + -2
	f6 = 0
	f7 = base.B2i32(bb != f6)
	bc = S + 2
	if bc&3 == f6 {
		U = f7
		w = bc
		x = bb
		goto f
	}
	if bb == 0 {
		U = f7
		w = bc
		x = bb
		goto f
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if ig == n&255 {
		aA = bc
		aB = bb
		goto i
	}
	bd = T + -3
	f8 = 0
	f9 = base.B2i32(bd != f8)
	ga = 3
	be = S + ga
	if be&ga == f8 {
		U = f9
		w = be
		x = bd
		goto f
	}
	if bd == 0 {
		U = f9
		w = be
		x = bd
		goto f
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if ih == n&255 {
		aA = be
		aB = bd
		goto i
	}
	gb = T + -4
	U = base.B2i32(gb != 0)
	w = S + 4
	x = gb
	goto f
bs:
	gg = gf + -1
	if gg != 0 {
		b3 = b3 + 1
		gf = gg
		goto br
	}
	goto F
an:
	io = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	df = io
	goto cg
ch:
	gj = 16947721
	goto ci
ck:
	dh = 1
	goto U
cl:
	dg = bn
	gx = aD
	dh = 0
	di = bm
	gy = cg
	aC = dj
	goto U
G:
	g = dk
	l = ai
	z = dl
	cU = 1
	d = dm
	c = ce
	Z = dn
	p = do
	A = cf
	goto R
a1:
	if ai+aC < 9 {
		goto ck
	}
	dk = dg
	dl = gx
	dm = di
	dn = gy
	do = aC
	goto G
a3:
	dj = aC + 1
	if 7 < uint32(ai) {
		dk = bn
		dl = aD
		dm = bm
		dn = cg
		do = dj
		goto G
	}
	if int32(1)<<(uint(ai)%32)&180 != 0 {
		goto cl
	}
	dk = bn
	dl = aD
	dm = bm
	dn = cg
	do = dj
	goto G
Y:
	if W == 0 {
		goto H
	}
	if y == 0 {
		goto H
	}
	if 7 < aj+y {
		goto H
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if gJ == 20198044 {
		goto ap
	}
	iz = Fn2627(m, gJ, 20198044)
	a = m.M
	if iz != 0 {
		goto ap
	}
	iA = Fn4136(m)
	a = m.M
	dx = 0
cm:
	if dx == 0 {
		goto b
	}
	iC = *(*int32)(unsafe.Add(a, uint32(dx)))
	Fn4116(m, iC, 16905048)
	a = m.M
	goto b
Z:
	it = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dv = it
	goto bb
aa:
	gI = gH
	goto bd
bc:
	gH = dw + 16
	goto aa
H:
	if cF == 0 {
		dz = D
		goto w
	}
	if ak&255 == 0 {
		dz = D
		goto w
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if gK == 20198044 {
		goto aq
	}
	iD = Fn2627(m, gK, 20198044)
	a = m.M
	if iD != 0 {
		goto aq
	}
	iE = Fn4136(m)
	a = m.M
	dy = 0
cn:
	if dy == 0 {
		goto b
	}
	iG = *(*int32)(unsafe.Add(a, uint32(dy)))
	Fn4116(m, iG, 16808290)
	a = m.M
	goto b
ap:
	iB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dx = iB
	goto cm
aq:
	iF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dy = iF
	goto cn
a9:
	dB = dA + 16
	goto X
W:
	iM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dD = iM
	goto a6
a7:
	gO = 16905066
	goto a8
V:
	goto a5
a4:
	Fn2365(m, h)
	a = m.M
	goto V
}
func Fn6586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dq, n, v, bx, L, at, dr, ds, au, by, dt, ad, bz, bA, bB, bC int32
	var bD, N, bE, du, dv, dw, av, bF, bG, O, A, k, B, w, C, bH int32
	var bI, r, bJ, bK, P, o, s, aw, bL, bM, bN, bO, bP, bQ, bR, dx int32
	var ax, bS, bT, bU, ay, bV, az, aA, bW, bX, bY, aB, bZ, dy, b0, aC int32
	var aD, dz, b1, b2, aE, b3, aF, aG, b4, b5, b6, aH, b7, dA, b8, aI int32
	var aJ, dB, dC, dD, dE, dF, dG, dH, ae, aK, aL, Q, af, b9, aM, aN int32
	var ca, dI, cb, aO, aP, cc, D, E, cd, ce, cf, dJ, cg, aQ, dK, dL int32
	var dM, ch, ci, R, S, T, ag, aR, t, e, dN, dO, cj, ck, cl, aS int32
	var U, cm, V, cn, dP, aT, dQ, aU, F, co, cp, dR, cq, dS, dT, dU int32
	var dV, aV, f, aW, cr, dW, b, cs, p, aX, c, x, u, dX, dY, ct int32
	var ah, dZ, d0, cu, W, cv, G, H, cw, ai, aY, aZ, a0, d1, d2, cx int32
	var aj, d3, d4, cy, a1, a2, cz, d, cA, h, a3, a4, q, a5, d5, d6 int32
	var a6, X, d7, d8, cB, ak, cC, d9, Y, al, am, ea, eb, a7, Z, ec int32
	var ed, an, cD, ee, cE, aa, cF, cG, cH, ef, eg, a8, cI, cJ, g, y int32
	var eh, cK, a9, ba, bb, ei, ej, cL, ao, ek, el, cM, em, cN, cO, en int32
	var cP, cQ, cR, bc, bd, ab, eo, cS, ep, cT, cU, eq, cV, cW, er, cX int32
	var cY, cZ, be, bf, bg, es, et, bh, ac, eu, ev, c0, c1, ew, bi, c2 int32
	var c3, c4, c5, c6, c7, ap, c8, aq, ar, ex, bj, ey, c9, ez, da, eA int32
	var bk, db, dc, bl, bm, dd, eB, de, df, dg, I, bn, as, eC, dh, eD int32
	var eE, eF, bo, bp, bq, br, di, eG, dj, dk, J, K, dl, eH, bs, eI int32
	var dm, eJ, eK, bt, bu, bv, bw, dn, eL, do, i, l, j, dp, z int32
	_, _, _, _ = ds, dF, eg, eh
	dq = m.G0
	n = dq - 1104
	m.G0 = n
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if v < 2147483638 {
		goto A
	}
	bx = v
B:
	if 10 < v {
		goto C
	}
	L = v << 1
D:
	if 536870911 < uint32(L) {
		goto E
	}
	at = Fn2362(m, L<<2)
	a = m.M
	if at != 0 {
		goto F
	}
E:
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	ds = Fn1132(m, dr)
	a = m.M
	z = 0
b:
	m.G0 = n + 1104
	return z
F:
	au = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if au&32 == 0 {
		goto G
	}
	if au&64 != 0 {
		goto H
	}
	by = 28
I:
	ad = l1 + by
J:
	if 1 <= v {
		goto K
	}
	t = at
	e = 0
L:
	if -1 < e {
		goto M
	}
	dN = 0
	dO = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, dO, 16908232)
	a = m.M
	f = dN
c:
	Fn2365(m, t)
	a = m.M
	if f == 0 {
		z = 0
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if aW&32 == 0 {
		goto N
	}
	if aW&64 != 0 {
		goto O
	}
	cr = 28
P:
	b = f + cr
Q:
	if 1 <= e {
		goto R
	}
	dp = 0
S:
	Fn2365(m, dp)
	a = m.M
	z = f
	goto b
A:
	bx = v + 10
	goto B
C:
	L = bx
	goto D
G:
	dt = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ad = dt
	goto J
H:
	by = 20
	goto I
K:
	bz = n + -4
	bA = 0
	bB = L
	bC = at
	bD = bA
	N = bA
	bE = L
T:
	switch int32(uint32(au)>>2)&7 + -1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ad+N<<2)))
	av = dw
m:
	bF = 1
	bG = N + bF
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	O = bB
	A = bC
	k = bD
	B = bE
	w = bF
h:
	C = w + -1
	bH = 2
	bI = n + C<<(uint(bH)%32)
	r = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bH < B {
		P = O
		o = A
		s = B
		goto W
	}
	bJ = O + 10
	bK = Fn2364(m, A, bJ<<2)
	a = m.M
	if bK == 0 {
		goto X
	}
	P = bJ
	o = bK
	s = B + 10
W:
	aw = r + -44032
	if 11171 < uint32(aw) {
		goto Y
	}
	bL = 2
	bM = o + k<<(uint(bL)%32)
	bN = 65535
	bO = aw & bN
	bP = 588
	bQ = base.I32_div_u_s(bO, bP)
	*(*int32)(unsafe.Add(a, uint32(bM))) = bQ | 4352
	bR = 28
	dx = base.I32_div_u_s((aw-bQ*bP)&bN, bR)
	*(*int32)(unsafe.Add(a, uint32(bM+4))) = dx + 4449
	ax = k + bL
	bS = base.I32_rem_u_s(bO, bR)
	if bS != 0 {
		goto Z
	}
	bT = s + -2
	if C == 0 {
		ag = ax
		aR = bT
		goto i
	}
	O = P
	A = o
	k = ax
	B = bT
	w = C
	goto h
aa:
	t = o
	e = ag
	goto L
V:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(ad+N<<1))))
	av = dv
	goto m
U:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ad+N))))
	av = du
	goto m
i:
	if bG != v {
		bB = P
		bC = o
		bD = ag
		N = bG
		bE = aR
		goto T
	}
	goto aa
ab:
	ag = R
	aR = S
	goto i
d:
	if T != 0 {
		O = P
		A = o
		k = R
		B = S
		w = T
		goto h
	}
	goto ab
e:
	aK = ae << 2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[35])))
	Q = int32(uint32(aL) >> 8)
	if Q == 0 {
		goto n
	}
	if l2 != 0 {
		goto ac
	}
	if aL&255 != 0 {
		goto n
	}
ac:
	af = Q & 3
	if af == 0 {
		aO = C
		aP = Q
		goto ad
	}
	b9 = 2
	aM = aK + Q<<(uint(b9)%32) + 18359696
	aN = bz + w<<(uint(b9)%32)
	ca = af
ae:
	dI = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = dI
	cb = ca + -1
	if cb != 0 {
		aM = aM + -4
		aN = aN + 4
		ca = cb
		goto ae
	}
	aO = w + af + -1
	aP = Q & 16777212
ad:
	if uint32(aL) < 1024 {
		R = k
		S = s
		T = aO
		goto d
	}
	cc = 2
	D = aK + aP<<(uint(cc)%32) + 18359684
	E = bz + (w+af)<<(uint(cc)%32)
	cd = aO
	ce = aP
af:
	cf = 12
	dJ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(E+cf))) = dJ
	cg = 8
	aQ = 4
	dK = *(*int32)(unsafe.Add(a, uint32(D+aQ)))
	*(*int32)(unsafe.Add(a, uint32(E+cg))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(D+cg)))
	*(*int32)(unsafe.Add(a, uint32(E+aQ))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(D+cf)))
	*(*int32)(unsafe.Add(a, uint32(E))) = dM
	ch = cd + aQ
	ci = ce + -4
	if ci != 0 {
		D = D + -16
		E = E + 16
		cd = ch
		ce = ci
		goto af
	}
	R = k
	S = s
	T = ch
	goto d
f:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(r)>>7))+uint32(_consts[36]))))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(dG<<8|r&127<<1)+uint32(_consts[37]))))
	ae = dH
	goto e
ag:
	if 1114111 < uint32(r) {
		ae = 0
		goto e
	}
	goto f
X:
	Fn2365(m, A)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, _consts[0]))
	dF = Fn1132(m, dE)
	a = m.M
	z = 0
	goto b
Y:
	if l0 == 0 {
		goto ag
	}
	bU = l0 + 4
	ay = *(*int32)(unsafe.Add(a, uint32(bU)))
	if ay == 20198044 {
		goto j
	}
	bV = 20198044
	az = *(*int32)(unsafe.Add(a, uint32(ay+172)))
	if az != 0 {
		goto ah
	}
	aA = ay
ai:
	if aA != bV {
		goto aj
	}
	aD = 1
o:
	if aD != 0 {
		goto j
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b1 = m.T0[dz].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if b1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = b1
	if w == 0 {
		ag = k
		aR = s
		goto i
	}
	O = P
	A = o
	B = s
	goto h
Z:
	*(*int32)(unsafe.Add(a, uint32(o+ax<<2))) = bS + 4519
	R = k + 3
	S = s + -3
	T = C
	goto d
j:
	b2 = 0
	if 1114111 < uint32(r) {
		ae = b2
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if aE == 20198044 {
		goto f
	}
	b3 = 20198044
	aF = *(*int32)(unsafe.Add(a, uint32(aE+172)))
	if aF != 0 {
		goto ak
	}
	aG = aE
al:
	if aG != b3 {
		goto am
	}
	aJ = 1
p:
	if aJ != 0 {
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	dC = m.T0[dB].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+1))))
	if dD == 0 {
		ae = b2
		goto e
	}
	goto f
k:
	aD = aC
	goto o
ah:
	bX = 0
	bY = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if bY < 1 {
		aC = bX
		goto k
	}
	aB = az + 16
	bZ = bY
an:
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if dy == bV {
		goto ao
	}
	b0 = bZ + -1
	if b0 == 0 {
		aC = bX
		goto k
	}
	aB = aB + 4
	bZ = b0
	goto an
ap:
	aC = 0
	goto k
aj:
	bW = *(*int32)(unsafe.Add(a, uint32(aA+128)))
	if bW != 0 {
		aA = bW
		goto ai
	}
	goto ap
ao:
	aD = 1
	goto o
l:
	aJ = aI
	goto p
ak:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	if b6 < 1 {
		aI = b5
		goto l
	}
	aH = aF + 16
	b7 = b6
aq:
	dA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if dA == b3 {
		goto ar
	}
	b8 = b7 + -1
	if b8 == 0 {
		aI = b5
		goto l
	}
	aH = aH + 4
	b7 = b8
	goto aq
as:
	aI = 0
	goto l
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(aG+128)))
	if b4 != 0 {
		aG = b4
		goto al
	}
	goto as
ar:
	aJ = 1
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(o+k<<2))) = r
	R = k + 1
	S = s + -1
	T = C
	goto d
M:
	switch int32(3) {
	case 0:
		goto at
	case 1:
		goto au
	default:
	case 3:
		goto av
	}
	dU = 0
	dV = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, dV, 16944782)
	a = m.M
	aV = dU
q:
	f = aV
	goto c
av:
	dT = Fn3058(m, t, e)
	a = m.M
	f = dT
	goto c
au:
	dS = Fn3057(m, t, e)
	a = m.M
	f = dS
	goto c
at:
	switch e {
	case 0:
		aV = 20275416
		goto q
	case 1:
		goto aw
	default:
	}
	aS = t + e
	U = t
ax:
	cm = 127
	if uint32(aS) <= uint32(U) {
		aU = cm
		goto r
	}
	if U&3 == 0 {
		goto ay
	}
	aT = U
az:
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	if -1 < dQ {
		U = aT + 1
		goto ax
	}
aA:
	aU = 255
r:
	F = Fn3042(m, e, aU)
	a = m.M
	if F != 0 {
		goto aB
	}
	f = 0
	goto c
aw:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	ck = cj & 255
	if cj < 0 {
		goto aC
	}
	cl = ck*24 + 20302276
aD:
	f = cl
	goto c
aC:
	cl = ck<<5 + 20301252
	goto aD
ay:
	V = U
aE:
	cn = V + 4
	if uint32(aS) < uint32(cn) {
		goto aF
	}
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if dP&-2139062144 == 0 {
		V = cn
		goto aE
	}
	goto aA
aF:
	if V == aS {
		aU = cm
		goto r
	}
	aT = V
	goto az
aB:
	co = *(*int32)(unsafe.Add(a, uint32(F+16)))
	if co&32 == 0 {
		goto aG
	}
	if co&64 != 0 {
		goto aH
	}
	cp = 28
aI:
	cq = F + cp
aJ:
	if e == 0 {
		aV = F
		goto q
	}
	base.MemoryCopy(m, cq, t, e)
	f = F
	goto c
aG:
	dR = *(*int32)(unsafe.Add(a, uint32(F+28)))
	cq = dR
	goto aJ
aH:
	cp = 20
	goto aI
N:
	dW = *(*int32)(unsafe.Add(a, uint32(f+28)))
	b = dW
	goto Q
O:
	cr = 20
	goto P
R:
	cs = 2
	p = int32(uint32(aW)>>(uint(cs)%32))&7 + -1
	aX = 0
	c = aX
	x = aX
	u = aX
aK:
	switch p {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+c<<2)))
	if 1114111 < uint32(ct) {
		cu = 0
		goto aN
	}
	ah = ct
s:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ah)>>6)&67108862)+uint32(_consts[38]))))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(dZ<<8|ah&127<<1)+uint32(_consts[39]))))
	cu = d0
aN:
	W = c + 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu*9)+uint32(_consts[40]))))
	if cv == 0 {
		goto t
	}
	if e <= W {
		goto t
	}
	G = c << 2
	H = c << 1
	cw = cv
	ai = W
	aY = 0
	aZ = b + cs + H
	a0 = G + 4
aO:
	switch p {
	case 0:
		goto aP
	case 1:
		goto aQ
	default:
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b+a0)))
	if 1114111 < uint32(cx) {
		cy = 0
		goto aR
	}
	aj = cx
u:
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(aj)>>6)&67108862)+uint32(_consts[38]))))
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(d3<<8|aj&127<<1)+uint32(_consts[39]))))
	cy = d4
aR:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(cy*9)+uint32(_consts[40]))))
	if a1 == 0 {
		d = ai
		cA = aY
		goto aS
	}
	if uint32(a1) < uint32(cw&255) {
		goto aT
	}
	a2 = aY
aU:
	cz = ai + 1
	if e != cz {
		cw = a1
		ai = cz
		aY = a2
		aZ = aZ + 2
		a0 = a0 + 4
		goto aO
	}
	d = e
	cA = a2
aS:
	if cA == 0 {
		i = d
		l = x
		j = u
		goto a
	}
	h = d - c
	if 19 < h {
		goto aV
	}
	if d <= W {
		i = d
		l = x
		j = u
		goto a
	}
	a3 = b + H
	a4 = b
	q = W
	a5 = b + G
aW:
	switch p {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+q<<2)))
	if 1114111 < uint32(a6) {
		cB = 0
		ak = a6
		goto aZ
	}
	X = a6
v:
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(X)>>6)&67108862)+uint32(_consts[38]))))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(d7<<8|X&127<<1)+uint32(_consts[39]))))
	cB = d8
	ak = X
aZ:
	if q <= c {
		goto g
	}
	cC = a4 + c
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(cB*9)+uint32(_consts[40]))))
	Y = 0
	al = a3
	am = a5
a0:
	switch p {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1114111 < uint32(a7) {
		an = a7
		cD = 0
		goto a3
	}
	Z = a7
w:
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(Z)>>6)&67108862)+uint32(_consts[38]))))
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(ec<<8|Z&127<<1)+uint32(_consts[39]))))
	an = Z
	cD = ed
a3:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(cD*9)+uint32(_consts[40]))))
	if uint32(ee) <= uint32(d9&255) {
		goto a4
	}
	switch p {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(am+4))) = an
x:
	cE = Y + -1
	if c < q+cE {
		Y = cE
		al = al + -2
		am = am + -4
		goto a0
	}
	aa = c
a7:
	if aa == q {
		goto g
	}
	switch p {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b+aa<<2))) = ak
g:
	cF = 1
	cG = q + cF
	if cG == d {
		i = d
		l = x
		j = u
		goto a
	}
	a3 = a3 + 2
	a4 = a4 + cF
	q = cG
	a5 = a5 + 4
	goto aW
ba:
	dp = j
	goto S
aM:
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(b+c<<1))))
	ah = dY
	goto s
aL:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	ah = dX
	goto s
a:
	if i < e {
		c = i
		x = l
		u = j
		goto aK
	}
	goto ba
t:
	i = W
	l = x
	j = u
	goto a
aQ:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	aj = d2
	goto u
aP:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b+ai))))
	aj = d1
	goto u
aT:
	a2 = 1
	goto aU
aV:
	if x < h {
		goto bb
	}
	g = u
	y = x
bc:
	base.MemoryFill(m, n+80, int32(0), int32(1024))
	eh = base.B2i32(d <= c)
	if d <= c {
		goto bd
	}
	cK = h
	a9 = b + H
	ba = b + c
	bb = b + G
be:
	switch p {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1114111 < uint32(cL) {
		cM = 0
		goto bh
	}
	ao = cL
y:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ao)>>6)&67108862)+uint32(_consts[38]))))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(ek<<8|ao&127<<1)+uint32(_consts[39]))))
	cM = el
bh:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(cM*9)+uint32(_consts[40]))))
	cN = 2
	cO = n + 80 + em<<(uint(cN)%32)
	en = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(cO))) = en + cP
	cQ = cK + -1
	if cQ != 0 {
		cK = cQ
		a9 = a9 + cN
		ba = ba + cP
		bb = bb + 4
		goto be
	}
bd:
	cR = 0
	bc = cR
	bd = cR
bi:
	ab = n + 80 + bc
	eo = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bd
	cS = ab + 4
	ep = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = eo + bd
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	cU = ab + 8
	eq = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = ep + cT
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	cW = ab + 12
	er = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = eq + cV
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	cY = bc + 16
	if cY != 1024 {
		bc = cY
		bd = er + cX
		goto bi
	}
	if d <= c {
		goto bj
	}
	cZ = h
	be = b + H
	bf = b + c
	bg = b + G
bk:
	switch p {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1114111 < uint32(bh) {
		c0 = bh
		c1 = 0
		goto bn
	}
	ac = bh
z:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ac)>>6)&67108862)+uint32(_consts[38]))))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(eu<<8|ac&127<<1)+uint32(_consts[39]))))
	c0 = ac
	c1 = ev
bn:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c1*9)+uint32(_consts[40]))))
	bi = 2
	c2 = n + 80 + ew<<(uint(bi)%32)
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3 + c4
	*(*int32)(unsafe.Add(a, uint32(g+c3<<(uint(bi)%32)))) = c0
	c5 = cZ + -1
	if c5 != 0 {
		cZ = c5
		be = be + bi
		bf = bf + c4
		bg = bg + 4
		goto bk
	}
bj:
	switch p {
	case 0:
		goto bo
	case 1:
		goto bp
	default:
	}
	c6 = h & 3
	if 4294967292 < uint32(c-d) {
		db = 0
		goto bq
	}
	c7 = 0
	ap = c7
	c8 = c7
br:
	aq = b + G + ap
	ar = g + ap
	ex = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ex
	bj = 4
	ey = *(*int32)(unsafe.Add(a, uint32(ar+bj)))
	*(*int32)(unsafe.Add(a, uint32(aq+bj))) = ey
	c9 = 8
	ez = *(*int32)(unsafe.Add(a, uint32(ar+c9)))
	*(*int32)(unsafe.Add(a, uint32(aq+c9))) = ez
	da = 12
	eA = *(*int32)(unsafe.Add(a, uint32(ar+da)))
	*(*int32)(unsafe.Add(a, uint32(aq+da))) = eA
	bk = c8 + bj
	if h&2147483644 != bk {
		ap = ap + 16
		c8 = bk
		goto br
	}
	if c6 == 0 {
		i = d
		l = y
		j = g
		goto a
	}
	db = bk
bq:
	dc = db << 2
	bl = g + dc
	bm = b + (G + dc)
	dd = c6
bs:
	eB = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = eB
	de = 4
	df = dd + -1
	if df != 0 {
		bl = bl + de
		bm = bm + de
		dd = df
		goto bs
	}
	i = d
	l = y
	j = g
	goto a
aY:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(b+q<<1))))
	X = d6
	goto v
aX:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+q))))
	X = d5
	goto v
a4:
	aa = q + Y
	goto a7
a2:
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	Z = eb
	goto w
a1:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(cC+Y))))
	Z = ea
	goto w
a6:
	*(*uint16)(unsafe.Add(a, uint32(al+2))) = uint16(an)
	goto x
a5:
	*(*uint8)(unsafe.Add(a, uint32(cC+Y+1))) = uint8(an)
	goto x
a9:
	*(*uint16)(unsafe.Add(a, uint32(b+aa<<1))) = uint16(ak)
	goto g
a8:
	*(*uint8)(unsafe.Add(a, uint32(b+aa))) = uint8(ak)
	goto g
bb:
	if 536870911 < uint32(h) {
		goto bt
	}
	cH = Fn2364(m, u, h<<2)
	a = m.M
	if cH != 0 {
		g = cH
		y = h
		goto bc
	}
bt:
	ef = *(*int32)(unsafe.Add(a, _consts[0]))
	eg = Fn1132(m, ef)
	a = m.M
	Fn2365(m, u)
	a = m.M
	a8 = 0
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cI {
		z = a8
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cJ
	if cJ != 0 {
		z = a8
		goto b
	}
	Fn2144(m, f)
	a = m.M
	z = a8
	goto b
bg:
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	ao = ej
	goto y
bf:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	ao = ei
	goto y
bm:
	et = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	ac = et
	goto z
bl:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	ac = es
	goto z
bp:
	dk = h & 3
	if 4294967292 < uint32(c-d) {
		bu = 0
		goto bu
	}
	J = b + H
	K = g
	dl = 0
bv:
	eH = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(eH)
	bs = 4
	eI = *(*int32)(unsafe.Add(a, uint32(K+bs)))
	*(*uint16)(unsafe.Add(a, uint32(J+2))) = uint16(eI)
	dm = 8
	eJ = *(*int32)(unsafe.Add(a, uint32(K+dm)))
	*(*uint16)(unsafe.Add(a, uint32(J+bs))) = uint16(eJ)
	eK = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*uint16)(unsafe.Add(a, uint32(J+6))) = uint16(eK)
	bt = dl + bs
	if h&2147483644 != bt {
		J = J + dm
		K = K + 16
		dl = bt
		goto bv
	}
	if dk == 0 {
		i = d
		l = y
		j = g
		goto a
	}
	bu = bt
bu:
	bv = g + bu<<2
	bw = b + (H + bu<<1)
	dn = dk
bw:
	eL = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*uint16)(unsafe.Add(a, uint32(bw))) = uint16(eL)
	do = dn + -1
	if do != 0 {
		bv = bv + 4
		bw = bw + 2
		dn = do
		goto bw
	}
	i = d
	l = y
	j = g
	goto a
bo:
	dg = h & 3
	if 4294967292 < uint32(c-d) {
		bp = 0
		goto bx
	}
	I = g
	bn = 0
by:
	as = b + c + bn
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(eC)
	dh = 4
	eD = *(*int32)(unsafe.Add(a, uint32(I+dh)))
	*(*uint8)(unsafe.Add(a, uint32(as+1))) = uint8(eD)
	eE = *(*int32)(unsafe.Add(a, uint32(I+8)))
	*(*uint8)(unsafe.Add(a, uint32(as+2))) = uint8(eE)
	eF = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*uint8)(unsafe.Add(a, uint32(as+3))) = uint8(eF)
	bo = bn + dh
	if h&2147483644 != bo {
		I = I + 16
		bn = bo
		goto by
	}
	if dg == 0 {
		i = d
		l = y
		j = g
		goto a
	}
	bp = bo
bx:
	bq = g + bp<<2
	br = b + (c + bp)
	di = dg
bz:
	eG = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(eG)
	dj = di + -1
	if dj != 0 {
		bq = bq + 4
		br = br + 1
		di = dj
		goto bz
	}
	i = d
	l = y
	j = g
	goto a
}
func Fn6694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, fe, c, ff, fg, bE, fh, fi, s, aM, fj, bF, aN, aO, fk, al int32
	var fl, bG, fm, C, bH, bI, D, am, bJ, bK, bL, aP, bM, fn, fo, bN int32
	var bO, fp, E, fq, fr, fs, ft, fu, l, an, bP, bQ, bR, bS, aQ, fv int32
	var fw, aR, aS, aT, bT, fx, fy, j, aU, bU, ao, bV, bW, aV, ap, fz int32
	var bX, bY, fA, bZ, b0, fB, fC, aq, F, b1, b2, b3, fD, b4, b5, G int32
	var b6, b7, H, b8, b9, I, b, ca, cb, cc, fE, cd, fF, t, ce, cf int32
	var cg, ar, ch, ci, fG, cj, fH, fI, fJ, fK, fL, ck, fM, cl, n, aW int32
	var cm, cn, aX, co, cp, fN, cq, fO, cr, fP, cs, fQ, fR, fS, ct, e int32
	var cu, fT, fU, cv, fV, cw, as, cx, cy, cz, fW, cA, at, cB, cC, cD int32
	var cE, au, u, fX, cF, aY, aZ, fY, av, fZ, cG, f0, J, cH, cI, K int32
	var aw, cJ, cK, cL, a0, cM, f1, f2, cN, cO, f3, L, f4, f5, f6, f7 int32
	var f8, o, ax, a1, v, f9, cP, a2, a3, ga, ay, gb, cQ, gc, N, cR int32
	var cS, O, az, cT, cU, cV, a4, cW, gd, ge, cX, cY, gf, P, gg, gh int32
	var gi, gj, gk, p, aA, gl, gm, cZ, aB, c0, c1, a5, c2, c3, c4, gn int32
	var gp, c5, gq, gr, gs, c6, c7, gt, gu, a6, c8, g, gv, c9, da, db int32
	var a7, gw, gx, dc, dd, de, a8, df, dg, gy, x, aC, dh, gz, gA, a9 int32
	var Q, gB, aD, di, dj, dk, dl, gC, y, dm, dn, R, do, dp, dq, dr int32
	var ds, dt, du, gD, gE, dv, gF, h, dw, gG, gH, gI, gJ, k, dx, dy int32
	var dz, dA, gK, gL, gM, S, ba, dB, dC, z, dD, dE, aE, dF, gN, w int32
	var dG, bb, dH, dI, gO, T, dJ, gP, gQ, aF, dK, dL, gR, dM, bc, bd int32
	var dN, dO, gS, f, aG, gT, dP, be, gU, dQ, gV, bf, U, V, dR, dS int32
	var gW, dT, dU, dV, W, dW, dX, dY, aH, gX, aI, bg, bh, dZ, d0, d1 int32
	var bi, d2, gY, d3, bj, bk, bl, aJ, bm, bn, d4, d5, d6, bo, d7, gZ int32
	var d8, bp, bq, d9, ea, g0, g1, br, eb, i, g2, ec, ed, ee, bs, g3 int32
	var g4, ef, eg, eh, bt, ei, ej, g5, A, aK, g6, bu, q, X, ek, el int32
	var g7, g8, aL, em, en, eo, ep, eq, er, g9, B, es, et, Y, eu, ev int32
	var ew, ex, ey, ez, eA, ha, hb, eB, eC, hc, eD, hd, eE, eF, bv, he int32
	var bw, Z, aa, eG, eH, hf, eI, eJ, eK, ab, eL, eM, eN, bx, hg, by int32
	var ac, ad, eO, eP, hh, eQ, eR, eS, ae, eT, eU, bz, hi, hj, bA, af int32
	var ag, eV, eW, hk, eX, eY, eZ, ah, e0, e1, bB, hl, e2, e3, hm, bC int32
	var ai, aj, e4, e5, hn, e6, e7, e8, ak, e9, fa, ho, bD, fb, fc, fd int32
	var d int32
	_ = fh
	r = 0
	fe = m.G0
	c = fe - 112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = r
	ff = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if ff == r {
		goto au
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if l2 != 0 {
		goto av
	}
	bE = 20198636
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l1
	fh = Fn4103(m, fg, 16983170, c+80)
	a = m.M
	d = r
a:
	m.G0 = c + 112
	return d
au:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l1+58))))
	if fi&4 == 0 {
		j = l2
		aU = 1
		goto ax
	}
	if l2 == 0 {
		goto ay
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	aM = 0
	if l2 == aM {
		l = aM
		goto c
	}
	if s == 0 {
		l = aM
		goto c
	}
	fj = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(fj+84)))
	if bF&67108864 == 0 {
		goto az
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	fk = Fn3721(m, aO, 2)
	a = m.M
	if fk == aN {
		goto aA
	}
	al = aO + 88
	fl = *(*int32)(unsafe.Add(a, uint32(al)))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = bG
	fm = *(*int32)(unsafe.Add(a, _consts[8]))
	C = Fn3052(m, 16924155)
	a = m.M
	if C == bG {
		goto t
	}
	Fn4107(m, aO, fm, C)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bH {
		goto t
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bI
	if bI != 0 {
		goto t
	}
	Fn2144(m, C)
	a = m.M
t:
	D = 0
	Fn4119(m, 16924106, D)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = fl
	if am == D {
		l = D
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bJ {
		l = D
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bK
	if bK != 0 {
		l = D
		goto c
	}
	Fn2144(m, am)
	a = m.M
	an = 0
u:
	if an != 0 {
		aS = l2
		aT = 1
		goto J
	}
ay:
	bP = l1 + 44
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if bQ == 0 {
		goto aB
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR
	aS = bQ
	aT = bR
J:
	bT = l1 + 58
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	fy = fx & 251
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(fy)
	j = aS
	aU = aT
ax:
	bU = l1 + 64
	ao = *(*int32)(unsafe.Add(a, uint32(bU)))
	if ao == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bV {
		goto v
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bW
	if bW != 0 {
		goto v
	}
	Fn2144(m, ao)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, uint32(l1+68)))
	if aV != 0 {
		goto aC
	}
	ap = 0
	fz = *(*int32)(unsafe.Add(a, _consts[41]))
	Fn4116(m, fz, 16799945)
	a = m.M
	if aU != 0 {
		d = ap
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		d = ap
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		d = ap
		goto a
	}
	Fn2144(m, j)
	a = m.M
	d = ap
	goto a
av:
	bE = l2
	goto aw
c:
	an = l
	goto u
az:
	bO = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bO+87))))
	if fp&64 != 0 {
		goto aD
	}
	E = l2
aE:
	fq = *(*int32)(unsafe.Add(a, uint32(E+4)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+84)))
	if -1 < fr {
		goto j
	}
	if -1 < bF {
		goto j
	}
	fs = *(*int32)(unsafe.Add(a, uint32(E+84)))
	if fs&1073741824 == 0 {
		goto j
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if ft&64 == 0 {
		goto j
	}
	fu = Fn2627(m, E, s)
	a = m.M
	an = fu
	goto u
aA:
	bL = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bL < 1 {
		l = aN
		goto c
	}
	aP = s + 16
	bM = bL
aF:
	fn = *(*int32)(unsafe.Add(a, uint32(aP)))
	fo = Fn4118(m, l2, fn)
	a = m.M
	if fo != 0 {
		goto aG
	}
	bN = bM + -1
	if bN == 0 {
		l = aN
		goto c
	}
	aP = aP + 4
	bM = bN
	goto aF
aG:
	an = 1
	goto u
j:
	l = base.B2i32(E == s)
	goto c
aD:
	E = bO
	goto aE
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	if aQ == 0 {
		goto aH
	}
	if aQ != 20198636 {
		goto aI
	}
aH:
	fv = Fn849(m, bS)
	a = m.M
	aR = fv
aJ:
	if aR != 0 {
		aS = aR
		aT = 0
		goto J
	}
	d = 0
	goto a
aI:
	fw = Fn862(m, bS, aQ)
	a = m.M
	aR = fw
	goto aJ
aC:
	if j != 0 {
		goto aK
	}
	fA = Fn598(m, aV, 20198636, c+88)
	a = m.M
	I = fA
k:
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ca = 1
	if uint32(ca) < uint32(I+ca) {
		goto aL
	}
	if b == 0 {
		goto aM
	}
	cb = l1 + 58
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if cc&4 == 0 {
		goto aN
	}
	fE = cc & 250
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(fE)
	cd = l1 + 52
	fF = *(*int32)(unsafe.Add(a, uint32(cd)))
	if fF != 0 {
		n = 20150632
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 1
	if t != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = t
m:
	fG = Fn6695(m, l0, l1)
	a = m.M
	if fG == -1 {
		goto aP
	}
	cj = 20150616
aQ:
	n = cj
l:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cm {
		goto K
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cn
	if cn != 0 {
		goto K
	}
	Fn2144(m, aW)
	a = m.M
K:
	if n == 0 {
		d = r
		goto a
	}
	aX = 20198636
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		d = aX
		goto a
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		d = aX
		goto a
	}
	Fn2144(m, n)
	a = m.M
	d = aX
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aV
	bZ = Fn873(m, 20300708, c+104, -2147483646, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bZ
	if bZ != 0 {
		H = 1
		goto aR
	}
	b0 = 0
	fB = *(*int32)(unsafe.Add(a, _consts[42]))
	fC = Fn4122(m, fB)
	a = m.M
	if fC == b0 {
		goto aS
	}
	aq = Fn4125(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(aq+36)))
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b1 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b1 + 1
aT:
	b2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b2 {
		G = F
		goto n
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b3
	if b3 != 0 {
		G = F
		goto n
	}
	Fn2144(m, aq)
	a = m.M
	G = F
n:
	*(*int32)(unsafe.Add(a, uint32(c+88))) = G
	b6 = 0
aU:
	if b6 != 0 {
		goto aV
	}
	b7 = b0
aW:
	H = b7
aR:
	if aU != 0 {
		I = H
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b8 {
		I = H
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b9
	if b9 != 0 {
		I = H
		goto k
	}
	Fn2144(m, j)
	a = m.M
	I = H
	goto k
aS:
	fD = Fn4117(m)
	a = m.M
	if fD != 0 {
		b6 = -1
		goto aU
	}
	b4 = 20198636
	b5 = *(*int32)(unsafe.Add(a, _consts[43]))
	if 1073741823 < b5 {
		G = b4
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = b5 + 1
	G = b4
	goto n
aV:
	b7 = -1
	goto aW
aL:
	if b == l1 {
		goto aX
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c4 == gn {
		goto aY
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c4 != gp {
		goto aZ
	}
aY:
	c5 = 8
	gq = *(*int32)(unsafe.Add(a, uint32(b+c5)))
	gr = *(*int32)(unsafe.Add(a, uint32(l1+c5)))
	if gq != gr {
		goto o
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(b+58))))
	if gs&2 == 0 {
		goto L
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if c6 != 0 {
		goto a0
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c7 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c7 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l1
a2:
	x = 0
g:
	aC = x
w:
	if aC != 0 {
		goto h
	}
	dh = b + 58
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	gA = gz & 253
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(gA)
	a9 = 0
	Q = Fn2068(m, 20465192, l1, a9, a9)
	a = m.M
	if Q == a9 {
		goto h
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	aD = Fn6697(m, l0, b, Q, gB)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < di {
		goto M
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dj
	if dj != 0 {
		goto M
	}
	Fn2144(m, Q)
	a = m.M
M:
	if aD == 0 {
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dk {
		goto N
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dl
	if dl != 0 {
		goto N
	}
	Fn2144(m, aD)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l1+64))) = b
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+58))))
	if gC&4 != 0 {
		goto a3
	}
	d = 20198636
	goto a
aM:
	fN = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	cq = 0
	fO = *(*int32)(unsafe.Add(a, _consts[0]))
	cr = *(*int32)(unsafe.Add(a, uint32(fO+88)))
	if cr == cq {
		cs = cq
		goto a4
	}
	fP = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	cs = fP
a4:
	fQ = Fn4118(m, cs, fN)
	a = m.M
	fR = 0
	fS = *(*int32)(unsafe.Add(a, _consts[0]))
	ct = fS + 88
	e = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = fR
	if fQ == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l1+44))) = e
	cu = l1 + 58
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	fU = fT & 254
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(fU)
	cv = l1 + 52
	fV = *(*int32)(unsafe.Add(a, uint32(cv)))
	if fV != 0 {
		d = 20150632
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = 1
	cw = l1 + 40
	as = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(cw))) = cx
	if as == cx {
		goto x
	}
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cy {
		goto x
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cz
	if cz != 0 {
		goto x
	}
	Fn2144(m, as)
	a = m.M
x:
	fW = Fn6695(m, l0, l1)
	a = m.M
	if fW == -1 {
		goto a6
	}
	cA = 20150616
a7:
	d = cA
	goto a
aN:
	fH = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if fH != 0 {
		goto a8
	}
	fI = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[41]))
	Fn4116(m, fJ, 17016601)
	a = m.M
	n = fI
	goto l
aO:
	ce = *(*int32)(unsafe.Add(a, uint32(t)))
	if ce < 1073741824 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = t
	ar = t
ba:
	ch = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ch {
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ci
	if ci != 0 {
		goto m
	}
	Fn2144(m, ar)
	a = m.M
	goto m
a9:
	*(*int32)(unsafe.Add(a, uint32(t))) = ce + 1
	cf = l1 + 40
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = t
	if cg == 0 {
		goto m
	}
	ar = cg
	goto ba
aP:
	cj = 0
	goto aQ
a8:
	fK = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if fK != 0 {
		fL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		Fn4116(m, fL, 16914407)
		a = m.M
		n = 0
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ck {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ck + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(l1+52))) = 2
	*(*int32)(unsafe.Add(a, uint32(l1+32))) = b
	fM = Fn6695(m, l0, l1)
	a = m.M
	if fM == -1 {
		goto bc
	}
	cl = 20198636
bd:
	n = cl
	goto l
bc:
	cl = 0
	goto bd
a5:
	at = Fn6696(m, l0, l1, e)
	a = m.M
	if at != 0 {
		goto be
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		d = r
		goto a
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		d = r
		goto a
	}
	Fn2144(m, e)
	a = m.M
	d = r
	goto a
a6:
	cA = 0
	goto a7
be:
	cD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cD {
		goto O
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cE
	if cE != 0 {
		goto O
	}
	Fn2144(m, at)
	a = m.M
O:
	au = 0
	u = *(*int32)(unsafe.Add(a, _consts[44]))
	if e == au {
		o = au
		goto d
	}
	if u == 0 {
		o = au
		goto d
	}
	fX = *(*int32)(unsafe.Add(a, uint32(u+4)))
	cF = *(*int32)(unsafe.Add(a, uint32(fX+84)))
	if cF&67108864 == 0 {
		goto bf
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	fY = Fn3721(m, aZ, 2)
	a = m.M
	if fY == aY {
		goto bg
	}
	av = aZ + 88
	fZ = *(*int32)(unsafe.Add(a, uint32(av)))
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = cG
	f0 = *(*int32)(unsafe.Add(a, _consts[8]))
	J = Fn3052(m, 16924155)
	a = m.M
	if J == cG {
		goto y
	}
	Fn4107(m, aZ, f0, J)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		goto y
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	if cI != 0 {
		goto y
	}
	Fn2144(m, J)
	a = m.M
y:
	K = 0
	Fn4119(m, 16924106, K)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = fZ
	if aw == K {
		o = K
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cJ {
		o = K
		goto d
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cK
	if cK != 0 {
		o = K
		goto d
	}
	Fn2144(m, aw)
	a = m.M
	ax = 0
z:
	if ax != 0 {
		goto bh
	}
	a1 = 0
	v = *(*int32)(unsafe.Add(a, _consts[45]))
	if e == a1 {
		p = a1
		goto e
	}
	if v == 0 {
		p = a1
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	cP = *(*int32)(unsafe.Add(a, uint32(f9+84)))
	if cP&67108864 == 0 {
		goto bi
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ga = Fn3721(m, a3, 2)
	a = m.M
	if ga == a2 {
		goto bj
	}
	ay = a3 + 88
	gb = *(*int32)(unsafe.Add(a, uint32(ay)))
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = cQ
	gc = *(*int32)(unsafe.Add(a, _consts[8]))
	N = Fn3052(m, 16924155)
	a = m.M
	if N == cQ {
		goto A
	}
	Fn4107(m, a3, gc, N)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cR {
		goto A
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cS
	if cS != 0 {
		goto A
	}
	Fn2144(m, N)
	a = m.M
A:
	O = 0
	Fn4119(m, 16924106, O)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = gb
	if az == O {
		p = O
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cT {
		p = O
		goto e
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cU
	if cU != 0 {
		p = O
		goto e
	}
	Fn2144(m, az)
	a = m.M
	aA = 0
B:
	if aA == 0 {
		goto bk
	}
bh:
	gl = 0
	gm = *(*int32)(unsafe.Add(a, _consts[0]))
	cZ = gm + 88
	aB = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = e
	if aB == gl {
		goto C
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c0 {
		goto C
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c1
	if c1 != 0 {
		goto C
	}
	Fn2144(m, aB)
	a = m.M
C:
	d = au
	goto a
bk:
	a5 = 20198636
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		d = a5
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		d = a5
		goto a
	}
	Fn2144(m, e)
	a = m.M
	d = a5
	goto a
d:
	ax = o
	goto z
bf:
	cO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(cO+87))))
	if f3&64 != 0 {
		goto bl
	}
	L = e
bm:
	f4 = *(*int32)(unsafe.Add(a, uint32(L+4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+84)))
	if -1 < f5 {
		goto p
	}
	if -1 < cF {
		goto p
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if f6&1073741824 == 0 {
		goto p
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if f7&64 == 0 {
		goto p
	}
	f8 = Fn2627(m, L, u)
	a = m.M
	ax = f8
	goto z
bg:
	cL = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if cL < 1 {
		o = aY
		goto d
	}
	a0 = u + 16
	cM = cL
bn:
	f1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	f2 = Fn4118(m, e, f1)
	a = m.M
	if f2 != 0 {
		goto bo
	}
	cN = cM + -1
	if cN == 0 {
		o = aY
		goto d
	}
	a0 = a0 + 4
	cM = cN
	goto bn
bo:
	ax = 1
	goto z
p:
	o = base.B2i32(L == u)
	goto d
bl:
	L = cO
	goto bm
e:
	aA = p
	goto B
bi:
	cY = *(*int32)(unsafe.Add(a, uint32(e+4)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(cY+87))))
	if gf&64 != 0 {
		goto bp
	}
	P = e
bq:
	gg = *(*int32)(unsafe.Add(a, uint32(P+4)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+84)))
	if -1 < gh {
		goto q
	}
	if -1 < cP {
		goto q
	}
	gi = *(*int32)(unsafe.Add(a, uint32(P+84)))
	if gi&1073741824 == 0 {
		goto q
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if gj&64 == 0 {
		goto q
	}
	gk = Fn2627(m, P, v)
	a = m.M
	aA = gk
	goto B
bj:
	cV = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cV < 1 {
		p = a2
		goto e
	}
	a4 = v + 16
	cW = cV
br:
	gd = *(*int32)(unsafe.Add(a, uint32(a4)))
	ge = Fn4118(m, e, gd)
	a = m.M
	if ge != 0 {
		goto bs
	}
	cX = cW + -1
	if cX == 0 {
		p = a2
		goto e
	}
	a4 = a4 + 4
	cW = cX
	goto br
bs:
	aA = 1
	goto B
q:
	p = base.B2i32(P == v)
	goto e
bp:
	P = cY
	goto bq
P:
	Fn2144(m, b)
	a = m.M
	d = fd
	goto a
h:
	bD = 0
	fb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fb {
		d = bD
		goto a
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fc
	if fc != 0 {
		d = bD
		goto a
	}
	fd = bD
	goto P
b:
	if b == 0 {
		d = dF
		goto a
	}
	goto h
r:
	Fn2144(m, b)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(c)+100))
	d = ho
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	bB = 0
	hl = *(*int32)(unsafe.Add(a, _consts[41]))
	e2 = 16
	e3 = c + e2
	hm = m.G0
	bC = hm - e2
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = e3
	ai = Fn3064(m, 16982552, e3)
	a = m.M
	if ai == bB {
		ak = bB
		goto Q
	}
	aj = Fn862(m, hl, ai)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e4 {
		goto R
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e5
	if e5 != 0 {
		goto R
	}
	Fn2144(m, ai)
	a = m.M
R:
	if aj == 0 {
		ak = bB
		goto Q
	}
	hn = Fn6698(m, l0, l1, aj)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto S
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto S
	}
	Fn2144(m, aj)
	a = m.M
S:
	if hn == -1 {
		goto bt
	}
	e8 = 20198636
bu:
	ak = e8
Q:
	m.G0 = bC + 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ak
	e9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e9 {
		d = ak
		goto a
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fa
	if fa != 0 {
		d = ak
		goto a
	}
	goto r
aX:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	bz = 0
	hi = *(*int32)(unsafe.Add(a, _consts[41]))
	hj = m.G0
	bA = hj - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = c
	af = Fn3064(m, 16983610, c)
	a = m.M
	if af == bz {
		ah = bz
		goto T
	}
	ag = Fn862(m, hi, af)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eV {
		goto U
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eW
	if eW != 0 {
		goto U
	}
	Fn2144(m, af)
	a = m.M
U:
	if ag == 0 {
		ah = bz
		goto T
	}
	hk = Fn6698(m, l0, l1, ag)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eX {
		goto V
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eY
	if eY != 0 {
		goto V
	}
	Fn2144(m, ag)
	a = m.M
V:
	if hk == -1 {
		goto bv
	}
	eZ = 20198636
bw:
	ah = eZ
T:
	m.G0 = bA + 16
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e0 {
		d = ah
		goto a
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	if e1 == 0 {
		fd = ah
		goto P
	}
	d = ah
	goto a
W:
	if w == 0 {
		goto D
	}
	eB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eB {
		goto D
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eC
	if eC != 0 {
		goto D
	}
	Fn2144(m, w)
	a = m.M
D:
	hc = *(*int32)(unsafe.Add(a, _consts[0]))
	eD = Fn586(m, hc, b, 20179604)
	a = m.M
	if eD < 0 {
		goto b
	}
	hd = 0
	eE = *(*int32)(unsafe.Add(a, _consts[41]))
	if eD == hd {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = b
	eF = c + 64
	bv = 0
	he = m.G0
	bw = he - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = eF
	Z = Fn3064(m, 16982482, eF)
	a = m.M
	if Z == bv {
		ab = bv
		goto X
	}
	aa = Fn862(m, eE, Z)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eG {
		goto Y
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eH
	if eH != 0 {
		goto Y
	}
	Fn2144(m, Z)
	a = m.M
Y:
	if aa == 0 {
		ab = bv
		goto X
	}
	hf = Fn6698(m, l0, l1, aa)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eI {
		goto Z
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eJ
	if eJ != 0 {
		goto Z
	}
	Fn2144(m, aa)
	a = m.M
Z:
	if hf == -1 {
		goto by
	}
	eK = 20198636
bz:
	ab = eK
X:
	m.G0 = bw + 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ab
	eL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eL {
		d = ab
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eM
	if eM != 0 {
		d = ab
		goto a
	}
	goto r
bA:
	if 1073741823 < aG {
		goto aa
	}
	dY = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dY
	if dY != 0 {
		goto aa
	}
	Fn2144(m, f)
	a = m.M
aa:
	if dG == 0 {
		goto L
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aH == gX {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aH == aI {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aH+172)))
	if bg != 0 {
		goto bB
	}
	bh = aH
bC:
	if bh != aI {
		goto bD
	}
	bk = 1
ab:
	if bk != 0 {
		goto s
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bl == aJ {
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl+172)))
	if bm != 0 {
		goto bE
	}
	bn = bl
bF:
	if bn != aJ {
		goto bG
	}
	bq = 1
ac:
	if bq == 0 {
		goto bH
	}
s:
	d9 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if d9 != 0 {
		goto bI
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ea {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ea + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l1
bK:
	A = 0
i:
	aK = A
E:
	if aK != 0 {
		goto b
	}
bH:
	g6 = Fn2171(m, b, 20282396, 20150632)
	a = m.M
	if g6 == -1 {
		goto b
	}
	bu = 0
	q = Fn2068(m, 20465192, l1, bu, bu)
	a = m.M
	if q == bu {
		goto b
	}
	X = Fn2167(m, b, 20283924)
	a = m.M
	if X != 0 {
		goto bL
	}
	ek = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ek {
		goto b
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = el
	if el != 0 {
		goto b
	}
	Fn2144(m, q)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b
	be = 0
	gU = *(*int32)(unsafe.Add(a, _consts[41]))
	dQ = c + 32
	gV = m.G0
	bf = gV - 16
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = dQ
	U = Fn3064(m, 16873934, dQ)
	a = m.M
	if U == be {
		W = be
		goto ad
	}
	V = Fn862(m, gU, U)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dR {
		goto ae
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dS
	if dS != 0 {
		goto ae
	}
	Fn2144(m, U)
	a = m.M
ae:
	if V == 0 {
		W = be
		goto ad
	}
	gW = Fn6698(m, l0, l1, V)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dU
	if dU != 0 {
		goto af
	}
	Fn2144(m, V)
	a = m.M
af:
	if gW == -1 {
		goto bM
	}
	dV = 20198636
bN:
	W = dV
ad:
	m.G0 = bf + 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = W
	dW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dW {
		d = W
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	if dX == 0 {
		goto r
	}
	d = W
	goto a
aZ:
	dv = 20198636
	if b != dv {
		goto bO
	}
	gF = m.G0
	h = gF - 16
	m.G0 = h
	dw = 4
	gG = *(*int32)(unsafe.Add(a, uint32(l1+dw)))
	gH = Fn2663(m, gG, 20463968)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(gH+12)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI+dw)))
	k = Fn4220(m, gJ)
	a = m.M
	if k != 0 {
		goto bP
	}
	aE = -1
F:
	m.G0 = h + 16
	if aE != 0 {
		goto h
	}
	d = dv
	goto a
a0:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(b+57))))
	if gt != 0 {
		gu = Fn2469(m, c6, l1)
		a = m.M
		aC = gu
		goto w
	}
	a6 = -1
	c8 = 0
	g = Fn2460(m, c8)
	a = m.M
	if g == c8 {
		x = a6
		goto g
	}
	gv = Fn2469(m, g, l1)
	a = m.M
	if gv == 0 {
		goto bQ
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c9 {
		x = a6
		goto g
	}
	da = -1
	db = c9 + da
	*(*int32)(unsafe.Add(a, uint32(g))) = db
	if db != 0 {
		x = da
		goto g
	}
	Fn2144(m, g)
	a = m.M
	aC = -1
	goto w
bQ:
	a7 = b + 48
	gw = *(*int32)(unsafe.Add(a, uint32(a7)))
	gx = Fn2469(m, g, gw)
	a = m.M
	if gx == 0 {
		goto bR
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dc {
		x = a6
		goto g
	}
	dd = -1
	de = dc + dd
	*(*int32)(unsafe.Add(a, uint32(g))) = de
	if de != 0 {
		x = dd
		goto g
	}
	Fn2144(m, g)
	a = m.M
	aC = -1
	goto w
bR:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = g
	df = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < df {
		goto ag
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dg
	if dg != 0 {
		goto ag
	}
	Fn2144(m, a8)
	a = m.M
ag:
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(b+57))) = uint8(gy)
	goto a2
a3:
	y = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dm {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dm + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = y
	dn = 0
	R = Fn873(m, 20285832, c+104, -2147483646, dn)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < do {
		goto ah
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dp
	if dp != 0 {
		goto ah
	}
	Fn2144(m, y)
	a = m.M
ah:
	if R == 0 {
		d = dn
		goto a
	}
	dq = Fn2163(m, R)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dr {
		goto ai
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ds
	if ds != 0 {
		goto ai
	}
	Fn2144(m, R)
	a = m.M
ai:
	dt = 0
	if dq < dt {
		d = dt
		goto a
	}
	if dq == 0 {
		d = 20198636
		goto a
	}
	du = l1 + 58
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	gE = gD & 251
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(gE)
	d = 20198636
	goto a
bO:
	dF = 0
	gN = Fn2158(m, b, 20282396, c+100)
	a = m.M
	if gN < dF {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if w == 0 {
		goto W
	}
	if w == 20198636 {
		goto W
	}
	dG = Fn2163(m, w)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(c)+100))
	dH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dH {
		goto aj
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dI
	if dI != 0 {
		goto aj
	}
	Fn2144(m, bb)
	a = m.M
aj:
	if dG < 0 {
		goto b
	}
	gO = m.G0
	T = gO - 16
	m.G0 = T
	dJ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if dJ == gP {
		goto bT
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if dJ != gQ {
		goto bU
	}
bT:
	aF = *(*int32)(unsafe.Add(a, uint32(b+8)))
	dK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dK {
		f = aF
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dK + 1
	f = aF
f:
	m.G0 = T + 16
	if f == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	gT = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == gT {
		goto bA
	}
	if 1073741823 < aG {
		goto o
	}
	dP = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dP
	if dP != 0 {
		goto o
	}
	Fn2144(m, f)
	a = m.M
	goto o
bP:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dx {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dx + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 0
	Fn4215(m, k)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	dz = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	if dz != 0 {
		goto bW
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	gK = Fn873(m, 20285736, h, -2147483645, dA)
	a = m.M
	S = gK
bX:
	if S != 0 {
		goto bY
	}
	z = -1
G:
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		aE = z
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dE
	if dE != 0 {
		aE = z
		goto F
	}
	Fn2144(m, k)
	a = m.M
	aE = z
	goto F
bW:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h))) = dy
	gL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	gM = Fn873(m, 20285736, h, -2147483646, gL)
	a = m.M
	S = gM
	goto bX
bY:
	ba = 0
	dB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dB {
		z = ba
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dC
	if dC != 0 {
		z = ba
		goto G
	}
	Fn2144(m, S)
	a = m.M
	z = ba
	goto G
bU:
	dL = 0
	gR = Fn2158(m, b, 20290772, T+12)
	a = m.M
	if gR < dL {
		f = dL
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if dM == 0 {
		goto bZ
	}
	bc = Fn849(m, dM)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dN {
		f = bc
		goto f
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dO
	if dO != 0 {
		f = bc
		goto f
	}
	Fn2144(m, bd)
	a = m.M
	f = bc
	goto f
bZ:
	gS = Fn2167(m, b, 20283256)
	a = m.M
	f = gS
	goto f
bM:
	dV = 0
	goto bN
H:
	bk = bj
	goto ab
bB:
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	if d1 < 1 {
		bj = d0
		goto H
	}
	bi = bg + 16
	d2 = d1
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if gY == aI {
		goto b1
	}
	d3 = d2 + -1
	if d3 == 0 {
		bj = d0
		goto H
	}
	bi = bi + 4
	d2 = d3
	goto b0
b2:
	bj = base.B2i32(aI == 20217688)
	goto H
bD:
	dZ = *(*int32)(unsafe.Add(a, uint32(bh+128)))
	if dZ != 0 {
		bh = dZ
		goto bC
	}
	goto b2
b1:
	bk = 1
	goto ab
I:
	bq = bp
	goto ac
bE:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	if d6 < 1 {
		bp = d5
		goto I
	}
	bo = bm + 16
	d7 = d6
b3:
	gZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if gZ == aJ {
		goto b4
	}
	d8 = d7 + -1
	if d8 == 0 {
		bp = d5
		goto I
	}
	bo = bo + 4
	d7 = d8
	goto b3
b5:
	bp = base.B2i32(aJ == 20217688)
	goto I
bG:
	d4 = *(*int32)(unsafe.Add(a, uint32(bn+128)))
	if d4 != 0 {
		bn = d4
		goto bF
	}
	goto b5
b4:
	bq = 1
	goto ac
bI:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+57))))
	if g0 != 0 {
		g1 = Fn2469(m, d9, l1)
		a = m.M
		aK = g1
		goto E
	}
	br = -1
	eb = 0
	i = Fn2460(m, eb)
	a = m.M
	if i == eb {
		A = br
		goto i
	}
	g2 = Fn2469(m, i, l1)
	a = m.M
	if g2 == 0 {
		goto b6
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		A = br
		goto i
	}
	ed = -1
	ee = ec + ed
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		A = ed
		goto i
	}
	Fn2144(m, i)
	a = m.M
	aK = -1
	goto E
b6:
	bs = b + 48
	g3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	g4 = Fn2469(m, i, g3)
	a = m.M
	if g4 == 0 {
		goto b7
	}
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ef {
		A = br
		goto i
	}
	eg = -1
	eh = ef + eg
	*(*int32)(unsafe.Add(a, uint32(i))) = eh
	if eh != 0 {
		A = eg
		goto i
	}
	Fn2144(m, i)
	a = m.M
	aK = -1
	goto E
b7:
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = i
	ei = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ei {
		goto ak
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ej
	if ej != 0 {
		goto ak
	}
	Fn2144(m, bt)
	a = m.M
ak:
	g5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b+57))) = uint8(g5)
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = q
	g7 = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aL = Fn859(m, X, c+92, 1, g8)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < em {
		goto al
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = en
	if en != 0 {
		goto al
	}
	Fn2144(m, X)
	a = m.M
al:
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eo {
		goto am
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ep
	if ep != 0 {
		goto am
	}
	Fn2144(m, q)
	a = m.M
am:
	if aL == 0 {
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eq {
		goto an
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = er
	if er != 0 {
		goto an
	}
	Fn2144(m, aL)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(l1+64))) = b
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+58))))
	if g9&4 == 0 {
		goto ao
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	es = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < es {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = es + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = B
	et = 0
	Y = Fn873(m, 20285832, c+104, -2147483646, et)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eu {
		goto ap
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ev
	if ev != 0 {
		goto ap
	}
	Fn2144(m, B)
	a = m.M
ap:
	if Y == 0 {
		d = et
		goto a
	}
	ew = Fn2163(m, Y)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ex {
		goto aq
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ey
	if ey != 0 {
		goto aq
	}
	Fn2144(m, Y)
	a = m.M
aq:
	ez = 0
	if ew < ez {
		d = ez
		goto a
	}
	if ew == 0 {
		goto ao
	}
	eA = l1 + 58
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	hb = ha & 251
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(hb)
ao:
	d = 20198636
	goto a
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	eN = c + 48
	bx = 0
	hg = m.G0
	by = hg - 16
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = eN
	ac = Fn3064(m, 16983740, eN)
	a = m.M
	if ac == bx {
		ae = bx
		goto ar
	}
	ad = Fn862(m, eE, ac)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eO {
		goto as
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eP
	if eP != 0 {
		goto as
	}
	Fn2144(m, ac)
	a = m.M
as:
	if ad == 0 {
		ae = bx
		goto ar
	}
	hh = Fn6698(m, l0, l1, ad)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eQ {
		goto at
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eR
	if eR != 0 {
		goto at
	}
	Fn2144(m, ad)
	a = m.M
at:
	if hh == -1 {
		goto b9
	}
	eS = 20198636
ca:
	ae = eS
ar:
	m.G0 = by + 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = ae
	eT = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eT {
		d = ae
		goto a
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eU
	if eU == 0 {
		goto r
	}
	d = ae
	goto a
by:
	eK = 0
	goto bz
b9:
	eS = 0
	goto ca
bv:
	eZ = 0
	goto bw
bt:
	e8 = 0
	goto bu
}
func Fn7924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, dv, c, aP, bi, am, an, dw, dx, bj, J, bk, bl, bm, dy, bn int32
	var bo, bp, bq, br, aQ, bs, dz, bt, dA, b, bu, bv, aR, dB, h, ao int32
	var dC, dD, dE, K, bw, bx, by, dF, bz, bA, aS, dG, i, ap, dH, dI int32
	var dJ, L, bB, bC, dK, bD, bE, aT, dL, j, aq, dM, dN, dO, N, bF int32
	var bG, bH, dP, bI, bJ, aU, dQ, k, ar, dR, dS, dT, O, bK, bL, dU int32
	var bM, bN, aV, dV, l, as, dW, dX, dY, P, bO, bP, bQ, dZ, bR, bS int32
	var bT, aW, d0, n, at, d1, d2, d3, Q, bU, bV, d4, bW, bX, aX, d5 int32
	var o, au, d6, d7, d8, R, bY, bZ, b0, d9, b1, b2, aY, ea, p, av int32
	var eb, ec, ed, S, b3, b4, ee, b5, b6, aZ, ef, q, aw, eg, eh, ei int32
	var T, b7, b8, b9, ej, ca, cb, a0, ek, r, ax, el, em, en, U, cc int32
	var cd, eo, ce, cf, a1, ep, s, ay, eq, er, es, V, cg, ch, ci, et int32
	var cj, ck, a2, eu, t, az, ev, ew, ex, W, cl, cm, ey, cn, co, a3 int32
	var ez, u, aA, eA, eB, eC, X, cp, cq, cr, eD, cs, ct, a4, eE, v int32
	var aB, eF, eG, eH, Y, cu, cv, eI, cw, cx, a5, eJ, w, aC, eK, eL int32
	var eM, Z, cy, cz, cA, eN, cB, cC, a6, eO, x, aD, eP, eQ, eR, aa int32
	var cD, cE, eS, cF, cG, a7, eT, y, aE, eU, eV, eW, ab, cH, cI, cJ int32
	var eX, cK, cL, a8, eY, z, aF, eZ, e0, e1, ac, cM, cN, e2, cO, cP int32
	var a9, e3, A, aG, e4, e5, e6, ad, cQ, cR, cS, e7, cT, cU, ba, e8 int32
	var B, aH, e9, fa, fb, ae, cV, cW, fc, cX, cY, bb, fd, C, aI, fe int32
	var ff, fg, af, cZ, c0, c1, fh, c2, c3, bc, fi, D, aJ, fj, fk, fl int32
	var ag, c4, c5, fm, c6, c7, bd, fn, E, aK, fo, fp, fq, ah, c8, c9 int32
	var da, fr, db, dc, be, fs, F, aL, ft, fu, fv, ai, dd, de, fw, df int32
	var dg, bf, fx, G, aM, fy, fz, fA, aj, dh, di, dj, fB, dk, dl, bg int32
	var fC, H, aN, fD, fE, fF, ak, dm, dn, fG, do, dp, dq, bh, fH, I int32
	var aO, fI, fJ, fK, al, dr, ds, f, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int32
	var f9, ga, g, dt, du, gb, gc, gd, d int32
	_ = gd
	e = 0
	dv = m.G0
	c = dv - 448
	m.G0 = c
	aP = 27
	bi = 0
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[46])))
	if an == bi {
		goto F
	}
	dw = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[46]))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[47]))) = dx + -1
	Fn2197(m, an)
	a = m.M
	J = an
G:
	bk = Fn2363(m, aP, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J+12))) = bk
	if bk != 0 {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto D
	}
	Fn2144(m, J)
	a = m.M
D:
	dy = Fn4137(m)
	a = m.M
	bn = dy
I:
	b = bn
J:
	if b == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 17022578
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 16992756
	bu = 16809665
	bv = c + 432
	aR = 0
	dB = m.G0
	h = dB - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bu
	ao = Fn4648(m, bu, aR)
	a = m.M
	if ao < aR {
		K = aR
		goto c
	}
	if ao != 0 {
		goto K
	}
	K = 20198636
c:
	m.G0 = h + 16
	if K != 0 {
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bw {
		d = e
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	if bx != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
a:
	m.G0 = c + 448
	return d
H:
	bo = *(*int32)(unsafe.Add(a, _consts[10]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+3836)))
	bq = bp + 4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	aQ = J + -8
	*(*int32)(unsafe.Add(a, uint32(br))) = aQ
	bs = J + -4
	dz = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = br | dz&3
	*(*int32)(unsafe.Add(a, uint32(J+16))) = aP
	*(*int32)(unsafe.Add(a, uint32(J+8))) = aP
	bt = bo + 3824
	dA = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = dA + 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp
	*(*int32)(unsafe.Add(a, uint32(bq))) = aQ
	b = J
	goto J
F:
	bj = Fn4220(m, 20187664)
	a = m.M
	if bj == 0 {
		bn = bi
		goto I
	}
	J = bj
	goto G
L:
	by = b + 12
	dF = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = K
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = 17051450
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 16991927
	bz = 16809665
	bA = c + 416
	aS = 0
	dG = m.G0
	i = dG - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bz
	ap = Fn4648(m, bz, aS)
	a = m.M
	if ap < aS {
		L = aS
		goto d
	}
	if ap != 0 {
		goto M
	}
	L = 20198636
d:
	m.G0 = i + 16
	if L != 0 {
		goto N
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bB {
		d = e
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	if bC != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
K:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dC
	if ao == 1 {
		dD = Fn4649(m, h+8, h+4)
		a = m.M
		K = dD
		goto c
	}
	dE = Fn4650(m, h+8, h+4, 0, ao)
	a = m.M
	K = dE
	goto c
N:
	dK = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(dK+4))) = L
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = 17003599
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 16991477
	bD = 16809665
	bE = c + 400
	aT = 0
	dL = m.G0
	j = dL - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bD
	aq = Fn4648(m, bD, aT)
	a = m.M
	if aq < aT {
		N = aT
		goto e
	}
	if aq != 0 {
		goto O
	}
	N = 20198636
e:
	m.G0 = j + 16
	if N != 0 {
		goto P
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bF {
		d = e
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	if bG != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
M:
	dH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dH
	if ap == 1 {
		dI = Fn4649(m, i+8, i+4)
		a = m.M
		L = dI
		goto d
	}
	dJ = Fn4650(m, i+8, i+4, 0, ap)
	a = m.M
	L = dJ
	goto d
P:
	bH = b + 12
	dP = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(dP+8))) = N
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 16999290
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 16972087
	bI = 16809665
	bJ = c + 384
	aU = 0
	dQ = m.G0
	k = dQ - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k))) = bJ
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bI
	ar = Fn4648(m, bI, aU)
	a = m.M
	if ar < aU {
		O = aU
		goto f
	}
	if ar != 0 {
		goto Q
	}
	O = 20198636
f:
	m.G0 = k + 16
	if O != 0 {
		goto R
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bK {
		d = e
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	if bL != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
O:
	dM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = dM
	if aq == 1 {
		dN = Fn4649(m, j+8, j+4)
		a = m.M
		N = dN
		goto e
	}
	dO = Fn4650(m, j+8, j+4, 0, aq)
	a = m.M
	N = dO
	goto e
R:
	dU = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(dU+12))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = 16994487
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = 16968704
	bM = 16809665
	bN = c + 368
	aV = 0
	dV = m.G0
	l = dV - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bM
	as = Fn4648(m, bM, aV)
	a = m.M
	if as < aV {
		P = aV
		goto g
	}
	if as != 0 {
		goto S
	}
	P = 20198636
g:
	m.G0 = l + 16
	if P != 0 {
		goto T
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bO {
		d = e
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	if bP != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = dR
	if ar == 1 {
		dS = Fn4649(m, k+8, k+4)
		a = m.M
		O = dS
		goto f
	}
	dT = Fn4650(m, k+8, k+4, 0, ar)
	a = m.M
	O = dT
	goto f
T:
	bQ = b + 12
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = 16
	*(*int32)(unsafe.Add(a, uint32(dZ+bR))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 17022690
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 16968743
	bS = 16809665
	bT = c + 352
	aW = 0
	d0 = m.G0
	n = d0 - bR
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bS
	at = Fn4648(m, bS, aW)
	a = m.M
	if at < aW {
		Q = aW
		goto h
	}
	if at != 0 {
		goto U
	}
	Q = 20198636
h:
	m.G0 = n + 16
	if Q != 0 {
		goto V
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bU {
		d = e
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	if bV != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
S:
	dW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = dW
	if as == 1 {
		dX = Fn4649(m, l+8, l+4)
		a = m.M
		P = dX
		goto g
	}
	dY = Fn4650(m, l+8, l+4, 0, as)
	a = m.M
	P = dY
	goto g
V:
	d4 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(d4+20))) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 17051453
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 16979511
	bW = 16809665
	bX = c + 336
	aX = 0
	d5 = m.G0
	o = d5 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bW
	au = Fn4648(m, bW, aX)
	a = m.M
	if au < aX {
		R = aX
		goto i
	}
	if au != 0 {
		goto W
	}
	R = 20198636
i:
	m.G0 = o + 16
	if R != 0 {
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bY {
		d = e
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	if bZ != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
U:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d1
	if at == 1 {
		d2 = Fn4649(m, n+8, n+4)
		a = m.M
		Q = d2
		goto h
	}
	d3 = Fn4650(m, n+8, n+4, 0, at)
	a = m.M
	Q = d3
	goto h
X:
	b0 = b + 12
	d9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(d9+24))) = R
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 16781250
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 16979147
	b1 = 16809665
	b2 = c + 320
	aY = 0
	ea = m.G0
	p = ea - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p))) = b2
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b1
	av = Fn4648(m, b1, aY)
	a = m.M
	if av < aY {
		S = aY
		goto j
	}
	if av != 0 {
		goto Y
	}
	S = 20198636
j:
	m.G0 = p + 16
	if S != 0 {
		goto Z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b3 {
		d = e
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	if b4 != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
W:
	d6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d6
	if au == 1 {
		d7 = Fn4649(m, o+8, o+4)
		a = m.M
		R = d7
		goto i
	}
	d8 = Fn4650(m, o+8, o+4, 0, au)
	a = m.M
	R = d8
	goto i
Z:
	ee = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(ee+28))) = S
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 17022580
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 16979378
	b5 = 16809665
	b6 = c + 304
	aZ = 0
	ef = m.G0
	q = ef - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b5
	aw = Fn4648(m, b5, aZ)
	a = m.M
	if aw < aZ {
		T = aZ
		goto k
	}
	if aw != 0 {
		goto aa
	}
	T = 20198636
k:
	m.G0 = q + 16
	if T != 0 {
		goto ab
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b7 {
		d = e
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	if b8 != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
Y:
	eb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = eb
	if av == 1 {
		ec = Fn4649(m, p+8, p+4)
		a = m.M
		S = ec
		goto j
	}
	ed = Fn4650(m, p+8, p+4, 0, av)
	a = m.M
	S = ed
	goto j
ab:
	b9 = b + 12
	ej = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ej+32))) = T
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = 16999051
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 16972059
	ca = 16809665
	cb = c + 288
	a0 = 0
	ek = m.G0
	r = ek - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r))) = cb
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ca
	ax = Fn4648(m, ca, a0)
	a = m.M
	if ax < a0 {
		U = a0
		goto l
	}
	if ax != 0 {
		goto ac
	}
	U = 20198636
l:
	m.G0 = r + 16
	if U != 0 {
		goto ad
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cc {
		d = e
		goto a
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cd
	if cd != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
aa:
	eg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = eg
	if aw == 1 {
		eh = Fn4649(m, q+8, q+4)
		a = m.M
		T = eh
		goto k
	}
	ei = Fn4650(m, q+8, q+4, 0, aw)
	a = m.M
	T = ei
	goto k
ad:
	eo = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(eo+36))) = U
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = 17022560
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 16972582
	ce = 16809665
	cf = c + 272
	a1 = 0
	ep = m.G0
	s = ep - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ce
	ay = Fn4648(m, ce, a1)
	a = m.M
	if ay < a1 {
		V = a1
		goto m
	}
	if ay != 0 {
		goto ae
	}
	V = 20198636
m:
	m.G0 = s + 16
	if V != 0 {
		goto af
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cg {
		d = e
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ch
	if ch != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
ac:
	el = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = el
	if ax == 1 {
		em = Fn4649(m, r+8, r+4)
		a = m.M
		U = em
		goto l
	}
	en = Fn4650(m, r+8, r+4, 0, ax)
	a = m.M
	U = en
	goto l
af:
	ci = b + 12
	et = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(et+40))) = V
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 17003707
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 16991516
	cj = 16809665
	ck = c + 256
	a2 = 0
	eu = m.G0
	t = eu - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t))) = ck
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cj
	az = Fn4648(m, cj, a2)
	a = m.M
	if az < a2 {
		W = a2
		goto n
	}
	if az != 0 {
		goto ag
	}
	W = 20198636
n:
	m.G0 = t + 16
	if W != 0 {
		goto ah
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cl {
		d = e
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	if cm != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
ae:
	eq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = eq
	if ay == 1 {
		er = Fn4649(m, s+8, s+4)
		a = m.M
		V = er
		goto m
	}
	es = Fn4650(m, s+8, s+4, 0, ay)
	a = m.M
	V = es
	goto m
ah:
	ey = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ey+44))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 16967171
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 16979168
	cn = 16809665
	co = c + 240
	a3 = 0
	ez = m.G0
	u = ez - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cn
	aA = Fn4648(m, cn, a3)
	a = m.M
	if aA < a3 {
		X = a3
		goto o
	}
	if aA != 0 {
		goto ai
	}
	X = 20198636
o:
	m.G0 = u + 16
	if X != 0 {
		goto aj
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cp {
		d = e
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cq
	if cq != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
ag:
	ev = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ev
	if az == 1 {
		ew = Fn4649(m, t+8, t+4)
		a = m.M
		W = ew
		goto n
	}
	ex = Fn4650(m, t+8, t+4, 0, az)
	a = m.M
	W = ex
	goto n
aj:
	cr = b + 12
	eD = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(eD+48))) = X
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 16999274
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 16992741
	cs = 16809665
	ct = c + 224
	a4 = 0
	eE = m.G0
	v = eE - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v))) = ct
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cs
	aB = Fn4648(m, cs, a4)
	a = m.M
	if aB < a4 {
		Y = a4
		goto p
	}
	if aB != 0 {
		goto ak
	}
	Y = 20198636
p:
	m.G0 = v + 16
	if Y != 0 {
		goto al
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cu {
		d = e
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	if cv != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
ai:
	eA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = eA
	if aA == 1 {
		eB = Fn4649(m, u+8, u+4)
		a = m.M
		X = eB
		goto o
	}
	eC = Fn4650(m, u+8, u+4, 0, aA)
	a = m.M
	X = eC
	goto o
al:
	eI = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(eI+52))) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 16999281
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 16991912
	cw = 16809665
	cx = c + 208
	a5 = 0
	eJ = m.G0
	w = eJ - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w))) = cx
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cw
	aC = Fn4648(m, cw, a5)
	a = m.M
	if aC < a5 {
		Z = a5
		goto q
	}
	if aC != 0 {
		goto am
	}
	Z = 20198636
q:
	m.G0 = w + 16
	if Z != 0 {
		goto an
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cy {
		d = e
		goto a
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cz
	if cz != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
ak:
	eF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = eF
	if aB == 1 {
		eG = Fn4649(m, v+8, v+4)
		a = m.M
		Y = eG
		goto p
	}
	eH = Fn4650(m, v+8, v+4, 0, aB)
	a = m.M
	Y = eH
	goto p
an:
	cA = b + 12
	eN = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(eN+56))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 16999267
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 16991453
	cB = 16809665
	cC = c + 192
	a6 = 0
	eO = m.G0
	x = eO - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cC
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cB
	aD = Fn4648(m, cB, a6)
	a = m.M
	if aD < a6 {
		aa = a6
		goto r
	}
	if aD != 0 {
		goto ao
	}
	aa = 20198636
r:
	m.G0 = x + 16
	if aa != 0 {
		goto ap
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cD {
		d = e
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cE
	if cE != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
am:
	eK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = eK
	if aC == 1 {
		eL = Fn4649(m, w+8, w+4)
		a = m.M
		Z = eL
		goto q
	}
	eM = Fn4650(m, w+8, w+4, 0, aC)
	a = m.M
	Z = eM
	goto q
ap:
	eS = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(eS+60))) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 16999263
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 16972069
	cF = 16809665
	cG = c + 176
	a7 = 0
	eT = m.G0
	y = eT - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = cG
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cF
	aE = Fn4648(m, cF, a7)
	a = m.M
	if aE < a7 {
		ab = a7
		goto s
	}
	if aE != 0 {
		goto aq
	}
	ab = 20198636
s:
	m.G0 = y + 16
	if ab != 0 {
		goto ar
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cH {
		d = e
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	if cI != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
ao:
	eP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = eP
	if aD == 1 {
		eQ = Fn4649(m, x+8, x+4)
		a = m.M
		aa = eQ
		goto r
	}
	eR = Fn4650(m, x+8, x+4, 0, aD)
	a = m.M
	aa = eR
	goto r
ar:
	cJ = b + 12
	eX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(eX+64))) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 16999253
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 16968677
	cK = 16809665
	cL = c + 160
	a8 = 0
	eY = m.G0
	z = eY - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z))) = cL
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cK
	aF = Fn4648(m, cK, a8)
	a = m.M
	if aF < a8 {
		ac = a8
		goto t
	}
	if aF != 0 {
		goto as
	}
	ac = 20198636
t:
	m.G0 = z + 16
	if ac != 0 {
		goto at
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cM {
		d = e
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	if cN != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
aq:
	eU = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = eU
	if aE == 1 {
		eV = Fn4649(m, y+8, y+4)
		a = m.M
		ab = eV
		goto s
	}
	eW = Fn4650(m, y+8, y+4, 0, aE)
	a = m.M
	ab = eW
	goto s
at:
	e2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(e2+68))) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 16999278
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 16968723
	cO = 16809665
	cP = c + 144
	a9 = 0
	e3 = m.G0
	A = e3 - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A))) = cP
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cO
	aG = Fn4648(m, cO, a9)
	a = m.M
	if aG < a9 {
		ad = a9
		goto u
	}
	if aG != 0 {
		goto au
	}
	ad = 20198636
u:
	m.G0 = A + 16
	if ad != 0 {
		goto av
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cQ {
		d = e
		goto a
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cR
	if cR != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
as:
	eZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = eZ
	if aF == 1 {
		e0 = Fn4649(m, z+8, z+4)
		a = m.M
		ac = e0
		goto t
	}
	e1 = Fn4650(m, z+8, z+4, 0, aF)
	a = m.M
	ac = e1
	goto t
av:
	cS = b + 12
	e7 = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(e7+72))) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 16999284
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 16979490
	cT = 16809665
	cU = c + 128
	ba = 0
	e8 = m.G0
	B = e8 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B))) = cU
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cU
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cT
	aH = Fn4648(m, cT, ba)
	a = m.M
	if aH < ba {
		ae = ba
		goto v
	}
	if aH != 0 {
		goto aw
	}
	ae = 20198636
v:
	m.G0 = B + 16
	if ae != 0 {
		goto ax
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cV {
		d = e
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cW
	if cW != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
au:
	e4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = e4
	if aG == 1 {
		e5 = Fn4649(m, A+8, A+4)
		a = m.M
		ad = e5
		goto u
	}
	e6 = Fn4650(m, A+8, A+4, 0, aG)
	a = m.M
	ad = e6
	goto u
ax:
	fc = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(fc+76))) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 16999213
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 16979133
	cX = 16809665
	cY = c + 112
	bb = 0
	fd = m.G0
	C = fd - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C))) = cY
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cX
	aI = Fn4648(m, cX, bb)
	a = m.M
	if aI < bb {
		af = bb
		goto w
	}
	if aI != 0 {
		goto ay
	}
	af = 20198636
w:
	m.G0 = C + 16
	if af != 0 {
		goto az
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cZ {
		d = e
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	if c0 != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
aw:
	e9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = e9
	if aH == 1 {
		fa = Fn4649(m, B+8, B+4)
		a = m.M
		ae = fa
		goto v
	}
	fb = Fn4650(m, B+8, B+4, 0, aH)
	a = m.M
	ae = fb
	goto v
az:
	c1 = b + 12
	fh = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(fh+80))) = af
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 16999277
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 16979361
	c2 = 16809665
	c3 = c + 96
	bc = 0
	fi = m.G0
	D = fi - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D))) = c3
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = c2
	aJ = Fn4648(m, c2, bc)
	a = m.M
	if aJ < bc {
		ag = bc
		goto x
	}
	if aJ != 0 {
		goto aA
	}
	ag = 20198636
x:
	m.G0 = D + 16
	if ag != 0 {
		goto aB
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c4 {
		d = e
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	if c5 != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
ay:
	fe = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = fe
	if aI == 1 {
		ff = Fn4649(m, C+8, C+4)
		a = m.M
		af = ff
		goto w
	}
	fg = Fn4650(m, C+8, C+4, 0, aI)
	a = m.M
	af = fg
	goto w
aB:
	fm = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(fm+84))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 16999256
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 16972041
	c6 = 16809665
	c7 = c + 80
	bd = 0
	fn = m.G0
	E = fn - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E))) = c7
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c6
	aK = Fn4648(m, c6, bd)
	a = m.M
	if aK < bd {
		ah = bd
		goto y
	}
	if aK != 0 {
		goto aC
	}
	ah = 20198636
y:
	m.G0 = E + 16
	if ah != 0 {
		goto aD
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c8 {
		d = e
		goto a
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c9
	if c9 != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
aA:
	fj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = fj
	if aJ == 1 {
		fk = Fn4649(m, D+8, D+4)
		a = m.M
		ag = fk
		goto x
	}
	fl = Fn4650(m, D+8, D+4, 0, aJ)
	a = m.M
	ag = fl
	goto x
aD:
	da = b + 12
	fr = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(fr+88))) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 16999271
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16972562
	db = 16809665
	dc = c + 64
	be = 0
	fs = m.G0
	F = fs - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = db
	aL = Fn4648(m, db, be)
	a = m.M
	if aL < be {
		ai = be
		goto z
	}
	if aL != 0 {
		goto aE
	}
	ai = 20198636
z:
	m.G0 = F + 16
	if ai != 0 {
		goto aF
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dd {
		d = e
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = de
	if de != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
aC:
	fo = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = fo
	if aK == 1 {
		fp = Fn4649(m, E+8, E+4)
		a = m.M
		ah = fp
		goto y
	}
	fq = Fn4650(m, E+8, E+4, 0, aK)
	a = m.M
	ah = fq
	goto y
aF:
	fw = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(fw+92))) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 16999268
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16991493
	df = 16809665
	dg = c + 48
	bf = 0
	fx = m.G0
	G = fx - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G))) = dg
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = df
	aM = Fn4648(m, df, bf)
	a = m.M
	if aM < bf {
		aj = bf
		goto A
	}
	if aM != 0 {
		goto aG
	}
	aj = 20198636
A:
	m.G0 = G + 16
	if aj != 0 {
		goto aH
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dh {
		d = e
		goto a
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	if di != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
aE:
	ft = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ft
	if aL == 1 {
		fu = Fn4649(m, F+8, F+4)
		a = m.M
		ai = fu
		goto z
	}
	fv = Fn4650(m, F+8, F+4, 0, aL)
	a = m.M
	ai = fv
	goto z
aH:
	dj = b + 12
	fB = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(fB+96))) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16999250
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16979153
	dk = 16809665
	dl = c + 32
	bg = 0
	fC = m.G0
	H = fC - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H))) = dl
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = dk
	aN = Fn4648(m, dk, bg)
	a = m.M
	if aN < bg {
		ak = bg
		goto B
	}
	if aN != 0 {
		goto aI
	}
	ak = 20198636
B:
	m.G0 = H + 16
	if ak != 0 {
		goto aJ
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dm {
		d = e
		goto a
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	if dn != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
aG:
	fy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = fy
	if aM == 1 {
		fz = Fn4649(m, G+8, G+4)
		a = m.M
		aj = fz
		goto A
	}
	fA = Fn4650(m, G+8, G+4, 0, aM)
	a = m.M
	aj = fA
	goto A
aJ:
	fG = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(fG+100))) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16967462
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16979594
	do = 16809665
	dp = 16
	dq = c + dp
	bh = 0
	fH = m.G0
	I = fH - dp
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = do
	aO = Fn4648(m, do, bh)
	a = m.M
	if aO < bh {
		al = bh
		goto C
	}
	if aO != 0 {
		goto aK
	}
	al = 20198636
C:
	m.G0 = I + 16
	if al != 0 {
		goto aL
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dr {
		d = e
		goto a
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	if ds != 0 {
		d = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = e
	goto a
aI:
	fD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = fD
	if aN == 1 {
		fE = Fn4649(m, H+8, H+4)
		a = m.M
		ak = fE
		goto B
	}
	fF = Fn4650(m, H+8, H+4, 0, aN)
	a = m.M
	ak = fF
	goto B
aL:
	f = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(f+104))) = al
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	if fL != 0 {
		goto aM
	}
	g = 0
b:
	dt = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dt {
		goto E
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = du
	if du != 0 {
		goto E
	}
	Fn2144(m, b)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[3]))
	gd = Fn4103(m, gc, 16958409, c)
	a = m.M
	d = gb
	goto a
aK:
	fI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = fI
	if aO == 1 {
		fJ = Fn4649(m, I+8, I+4)
		a = m.M
		al = fJ
		goto C
	}
	fK = Fn4650(m, I+8, I+4, 0, aO)
	a = m.M
	al = fK
	goto C
aM:
	fM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if fM == 0 {
		g = 1
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if fN == 0 {
		g = 2
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if fO == 0 {
		g = 3
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if fP == 0 {
		g = 4
		goto b
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if fQ == 0 {
		g = 5
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if fR == 0 {
		g = 6
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if fS == 0 {
		g = 7
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if fT == 0 {
		g = 8
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if fU == 0 {
		g = 9
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if fV == 0 {
		g = 10
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if fW == 0 {
		g = 11
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if fX == 0 {
		g = 12
		goto b
	}
	fY = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if fY == 0 {
		g = 13
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if fZ == 0 {
		g = 14
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(f+60)))
	if f0 == 0 {
		g = 15
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f+64)))
	if f1 == 0 {
		g = 16
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(f+68)))
	if f2 == 0 {
		g = 17
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f+72)))
	if f3 == 0 {
		g = 18
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f+76)))
	if f4 == 0 {
		g = 19
		goto b
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f+80)))
	if f5 == 0 {
		g = 20
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if f6 == 0 {
		g = 21
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if f7 == 0 {
		g = 22
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(f+92)))
	if f8 == 0 {
		g = 23
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if f9 == 0 {
		g = 24
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(f+100)))
	if ga != 0 {
		d = b
		goto a
	}
	g = 25
	goto b
}
func Fn8689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, as, de, df, dg, dh, Q, at, aO, di, aP, aQ, aR, aS, aT int32
	var aU, dj, au, av, aV, aW, aX, dk, dl, dm, dn, aY, aw, R, D, aZ int32
	var c, E, a0, d, a1, do, a2, dp, S, T, U, a3, a4, a5, a6, dq int32
	var a7, a8, dr, a9, ds, dt, du, dv, ba, bb, bc, dw, bd, dx, dy, dz int32
	var dA, be, bf, v, k, dB, bg, F, dC, dD, bh, bi, V, bj, bk, ax int32
	var bl, dE, bm, dF, bn, bo, dG, dH, dI, bp, bq, br, bs, w, l, dJ int32
	var bt, G, dK, dL, bu, bv, W, bw, bx, ay, by, dM, bz, dN, bA, bB int32
	var dO, dP, dQ, bC, bD, bE, bF, x, n, dR, bG, H, dS, dT, bH, bI int32
	var X, bJ, bK, az, bL, dU, bM, dV, bN, bO, dW, dX, dY, bP, bQ, bR int32
	var bS, y, o, dZ, bT, I, d0, d1, bU, bV, Y, bW, bX, aA, bY, d2 int32
	var bZ, d3, b0, d4, d5, d6, d7, b1, aB, b2, b3, d8, d9, ea, eb, ec int32
	var aC, aD, J, b4, i, b5, ed, ee, ef, eg, eh, aE, aF, ei, ej, aG int32
	var aH, K, b6, t, ek, Z, aa, ab, b7, b8, b9, ca, cb, cc, cd, ce int32
	var el, em, en, eo, z, cf, cg, ep, eq, er, A, B, ch, es, ci, et int32
	var cj, ck, cl, eu, ev, ew, ex, L, ac, ad, ae, ey, ez, cm, cn, N int32
	var O, P, e, co, cp, cq, aI, cr, eA, eB, aJ, cs, eC, af, ct, cu int32
	var ag, cv, cw, ah, ai, cx, cy, cz, cA, eD, eE, aj, cB, cC, ak, cD int32
	var cE, eF, eG, eH, cF, cG, cH, cI, cJ, p, q, r, cK, cL, cM, cN int32
	var j, h, g, eI, eJ, cO, al, cP, cQ, eK, eL, eM, C, f, cR, cS int32
	var cT, aK, cU, eN, eO, aL, cV, eP, am, cW, cX, an, cY, cZ, ao, ap int32
	var c0, c1, c2, c3, eQ, eR, aq, c4, c5, ar, c6, c7, aM, eS, eT, eU int32
	var aN, eV, s, eW int32
	var u, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int64
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs, ft, fu, fv, fw, fx, c8, fy, c9, da, db, dc int64
	_, _ = di, eS
	dd = m.G0
	b = dd - 784
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, _consts[48]))
	if as <= -1 {
		goto K
	}
	de = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = as + 1
	df = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if df == de {
		goto L
	}
	dg = 0
	dh = m.G0
	Q = dh - 16
	m.G0 = Q
	at = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if at == 1 {
		goto M
	}
	aO = at
N:
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(aO)
	if at != 1 {
		goto d
	}
	di = 0
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	aQ = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(aQ)
	*(*uint8)(unsafe.Add(a, uint32(Q)+15)) = uint8(aP)
	if aP == aQ {
		goto O
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[52]))
	if aS == aR {
		goto P
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[53]))
	dj = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, _consts[54])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[52])) = aT
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(aT)
	au = aR
Q:
	av = *(*int32)(unsafe.Add(a, uint32(aU+au)))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = aW
	if aW != 0 {
		goto A
	}
	Fn2144(m, av)
	a = m.M
A:
	aX = au + 4
	if aS<<2 != aX {
		au = aX
		goto Q
	}
	if dj == 0 {
		goto d
	}
	Fn12725(m, aU)
	a = m.M
d:
	m.G0 = Q + 16
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn8626(m, b+472, 19597972, l1, l2, l3, b+8, 15)
	a = m.M
	eX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if eX != 1 {
		goto R
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+504))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+500))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+496))
	j = dn
	h = dm
	g = dl
a:
	if j != 1 {
		goto S
	}
	if h != 0 {
		goto T
	}
	eI = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	cO = eJ + 88
	al = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = g
	if al == eI {
		goto e
	}
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto e
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto e
	}
	Fn2144(m, al)
	a = m.M
e:
	aM = 0
B:
	eS = 0
	eT = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = eT + -1
	m.G0 = b + 784
	return aM
U:
	eV = m.G0
	s = eV - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 19759420
	eW = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(eW)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 12
	Fn11145(m, s+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	eU = m.G0
	aN = eU - 16
	m.G0 = aN
	if as != -1 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, aN+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aO = dg
	goto N
P:
	dk = 0
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(dk)
	goto d
O:
	Fn10203(m, Q+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	f = b + 472
	cR = *(*int32)(unsafe.Add(a, uint32(f)+148))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+152))
	if cS == 0 {
		goto X
	}
	cT = cS
	aK = cR
Y:
	Fn8798(m, aK)
	a = m.M
	cU = cT + -1
	if cU != 0 {
		cT = cU
		aK = aK + 36
		goto Y
	}
X:
	eN = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if eN == 0 {
		goto Z
	}
	Fn12725(m, cR)
	a = m.M
Z:
	eO = *(*int32)(unsafe.Add(a, uint32(f)))
	if eO == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aL == 0 {
		goto f
	}
	cV = aL << 3
	if cV+aL == -17 {
		goto f
	}
	eP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn12725(m, eP-cV+-8)
	a = m.M
f:
	am = *(*int32)(unsafe.Add(a, uint32(f)+208))
	if am == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cW {
		goto g
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cX
	if cX != 0 {
		goto g
	}
	Fn2144(m, am)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, uint32(f)+212))
	if an == 0 {
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cY {
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cZ
	if cZ != 0 {
		goto h
	}
	Fn2144(m, an)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+164))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+160))
	if ap == 0 {
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c0 {
		goto i
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c1
	if c1 != 0 {
		goto i
	}
	Fn2144(m, ap)
	a = m.M
i:
	if ao == 0 {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c2 {
		goto j
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3
	if c3 != 0 {
		goto j
	}
	Fn2144(m, ao)
	a = m.M
j:
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if eQ < 1 {
		goto aa
	}
	eR = *(*int32)(unsafe.Add(a, uint32(f)+172))
	Fn12725(m, eR)
	a = m.M
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if aq == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c4 {
		goto k
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c5
	if c5 != 0 {
		goto k
	}
	Fn2144(m, aq)
	a = m.M
k:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if ar == 0 {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c6 {
		goto l
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c7
	if c7 != 0 {
		goto l
	}
	Fn2144(m, ar)
	a = m.M
l:
	aM = L
	goto B
R:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == aY {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	R = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D == R {
		c = R
		goto C
	}
	if D == 20198636 {
		c = 0
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ + 1
ab:
	c = D
C:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E == 0 {
		d = R
		goto D
	}
	if E == 20198636 {
		d = R
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a0 + 1
ac:
	d = E
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a1 == 0 {
		goto ad
	}
	Fn8690(m, b+472, a1)
	a = m.M
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	if do != 0 {
		goto ae
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+473)))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(a2)
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(dp)
	a7 = a2
af:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a8 == 0 {
		goto ag
	}
	Fn8690(m, b+472, a8)
	a = m.M
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	if dr != 0 {
		goto ah
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+473)))
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(a9)
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(ds)
	bb = a9
ai:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bc == 0 {
		goto aj
	}
	Fn8690(m, b+472, bc)
	a = m.M
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	if dw != 0 {
		goto ak
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+473)))
	*(*uint8)(unsafe.Add(a, uint32(b)+153)) = uint8(bd)
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(dx)
	bf = bd
al:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if v == 0 {
		goto am
	}
	k = b + 472
	dB = m.G0
	bg = 16
	F = dB - bg
	m.G0 = F
	dC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+87)))
	if dD&bg != 0 {
		goto an
	}
	bh = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < bh {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = bh + 1
ao:
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bi + 1
ap:
	V = Fn12722(m, 8)
	a = m.M
	if V == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(V))) = v
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = V
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bk
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
ar:
	m.G0 = F + 16
	dF = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if dF != 0 {
		goto as
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	br = bn
	bs = bo
at:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w == 0 {
		goto au
	}
	l = b + 472
	dJ = m.G0
	bt = 16
	G = dJ - bt
	m.G0 = G
	dK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+87)))
	if dL&bt != 0 {
		goto av
	}
	bu = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < bu {
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = bu + 1
aw:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
ax:
	W = Fn12722(m, 8)
	a = m.M
	if W == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(W))) = w
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = W
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bx
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
az:
	m.G0 = G + 16
	dN = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if dN != 0 {
		goto aA
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	bE = bA
	bF = bB
aB:
	x = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if x == 0 {
		goto aC
	}
	n = b + 472
	dR = m.G0
	bG = 16
	H = dR - bG
	m.G0 = H
	dS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+87)))
	if dT&bG != 0 {
		goto aD
	}
	bH = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = bH + 1
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bI + 1
aF:
	X = Fn12722(m, 8)
	a = m.M
	if X == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(X))) = x
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = X
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
aH:
	m.G0 = H + 16
	dV = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if dV != 0 {
		goto aI
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	bR = bN
	bS = bO
aJ:
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if y == 0 {
		goto aK
	}
	o = b + 472
	dZ = m.G0
	bT = 16
	I = dZ - bT
	m.G0 = I
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+87)))
	if d1&bT != 0 {
		goto aL
	}
	bU = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < bU {
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = bU + 1
aM:
	bV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bV {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bV + 1
aN:
	Y = Fn12722(m, 8)
	a = m.M
	if Y == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(Y))) = y
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = Y
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = bX
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
aP:
	m.G0 = I + 16
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if d3 != 0 {
		goto aQ
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b0
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	aB = d4
	b2 = b0
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aB
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if b3 == 0 {
		goto aS
	}
	Fn8690(m, b+472, b3)
	a = m.M
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	if d8 != 0 {
		goto aT
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+473)))
	aC = d9
aU:
	*(*uint8)(unsafe.Add(a, uint32(b)+353)) = uint8(aC)
	aD = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == aD {
		i = aD
		goto E
	}
	if J == 20198636 {
		i = aD
		goto E
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b4 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = b4 + 1
aV:
	i = J
E:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b5 == 0 {
		goto aW
	}
	Fn8690(m, b+472, b5)
	a = m.M
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	if ed != 0 {
		goto aX
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b)+473)))
	aE = ee
aY:
	*(*uint8)(unsafe.Add(a, uint32(b)+393)) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF == 0 {
		goto F
	}
	if aF == 20198636 {
		goto F
	}
	Fn8690(m, b+472, aF)
	a = m.M
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	if ei != 0 {
		goto aZ
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(b)+473)))
	aG = ej
a0:
	*(*uint8)(unsafe.Add(a, uint32(b)+433)) = uint8(aG)
	aH = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == aH {
		t = aH
		goto G
	}
	if K == 20198636 {
		t = aH
		goto G
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b6 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = b6 + 1
a1:
	t = K
G:
	Fn8692(m, b+736, bs, br, bF, bE, bS, bR, aB, b2)
	a = m.M
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+736)))
	if ek != 1 {
		goto a2
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+768))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+764))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if t == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b7 {
		goto m
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b8
	if b8 != 0 {
		goto m
	}
	Fn2144(m, t)
	a = m.M
m:
	if i == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b9 {
		goto n
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ca
	if ca != 0 {
		goto n
	}
	Fn2144(m, i)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	if cc != 0 {
		goto o
	}
	Fn2144(m, d)
	a = m.M
o:
	if c == 0 {
		j = ab
		h = aa
		g = Z
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		j = ab
		h = aa
		g = Z
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		j = ab
		h = aa
		g = Z
		goto a
	}
	Fn2144(m, c)
	a = m.M
	j = ab
	h = aa
	g = Z
	goto a
ad:
	dq = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(dq)
	a7 = 1
	goto af
ae:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e1
	Fn8641(m, b+80, 19592976, 8, b+736)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if d == 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto p
	}
	Fn2144(m, d)
	a = m.M
p:
	if c == 0 {
		j = U
		h = T
		g = S
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		j = U
		h = T
		g = S
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		j = U
		h = T
		g = S
		goto a
	}
	Fn2144(m, c)
	a = m.M
	j = U
	h = T
	g = S
	goto a
b:
	if d == 0 {
		goto q
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto q
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto q
	}
	Fn2144(m, d)
	a = m.M
q:
	if c == 0 {
		goto r
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		goto r
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	if cN != 0 {
		goto r
	}
	Fn2144(m, c)
	a = m.M
r:
	j = p
	h = q
	g = r
	goto a
ag:
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(ba)
	bb = ba
	goto ai
ah:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e5
	Fn8641(m, b+120, 19593013, 12, b+736)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(b)+136))
	du = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	p = dt
	q = du
	r = dv
	goto b
aj:
	be = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(be)
	bf = be
	goto al
ak:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e9
	Fn8641(m, b+160, 19593048, 10, b+736)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b)+176))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+184))
	p = dy
	q = dz
	r = dA
	goto b
am:
	bp = 7
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bp
	bq = 19581988
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	br = bp
	bs = bq
	goto at
aq:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ax
	bl = Fn3114(m, v, F+12)
	a = m.M
	if bl == ax {
		goto a3
	}
	dE = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bl
	bm = ax
a4:
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	goto ar
a3:
	Fn8616(m, b+480)
	a = m.M
	bm = 1
	goto a4
as:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fd
	Fn8641(m, b+200, 19597483, 14, b+736)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(b)+216))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+220))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+224))
	p = dG
	q = dH
	r = dI
	goto b
au:
	bC = 7
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bC
	bD = 19581988
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	bE = bC
	bF = bD
	goto aB
ay:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ay
	by = Fn3114(m, w, G+12)
	a = m.M
	if by == ay {
		goto a5
	}
	dM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = by
	bz = ay
a6:
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	goto az
a5:
	Fn8616(m, b+480)
	a = m.M
	bz = 1
	goto a6
aA:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fh
	Fn8641(m, b+240, 19597497, 13, b+736)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	p = dO
	q = dP
	r = dQ
	goto b
aC:
	bP = 4
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bP
	bQ = 19775446
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	bR = bP
	bS = bQ
	goto aJ
aG:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = az
	bL = Fn3114(m, x, H+12)
	a = m.M
	if bL == az {
		goto a7
	}
	dU = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bL
	bM = az
a8:
	*(*int32)(unsafe.Add(a, uint32(n))) = bM
	goto aH
a7:
	Fn8616(m, b+480)
	a = m.M
	bM = 1
	goto a8
aI:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fl
	Fn8641(m, b+280, 19597510, 10, b+736)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+304))
	p = dW
	q = dX
	r = dY
	goto b
aK:
	b1 = 9
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = b1
	aB = 19581995
	b2 = b1
	goto aR
aO:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aA
	bY = Fn3114(m, y, I+12)
	a = m.M
	if bY == aA {
		goto a9
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bY
	bZ = aA
ba:
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	goto aP
a9:
	Fn8616(m, b+480)
	a = m.M
	bZ = 1
	goto ba
aQ:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fp
	Fn8641(m, b+320, 19597520, 12, b+736)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	p = d5
	q = d6
	r = d7
	goto b
aS:
	aC = 0
	goto aU
aT:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ft
	Fn8641(m, b+360, 19597532, 17, b+736)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(b)+376))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+380))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+384))
	p = ea
	q = eb
	r = ec
	goto b
H:
	if i == 0 {
		goto s
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cI {
		goto s
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cJ
	if cJ != 0 {
		goto s
	}
	Fn2144(m, i)
	a = m.M
s:
	p = cF
	q = cG
	r = cH
	goto b
aW:
	aE = 0
	goto aY
aX:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fx
	Fn8641(m, b+400, 19593074, 16, b+736)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(b)+416))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+420))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+424))
	cF = ef
	cG = eg
	cH = eh
	goto H
aZ:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+742)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dc
	Fn8641(m, b+440, 19593090, 25, b+472)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(b)+456))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+460))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+464))
	cF = eF
	cG = eG
	cH = eH
	goto H
F:
	aG = 2
	goto a0
a2:
	el = *(*int32)(unsafe.Add(a, uint32(b)+737))
	em = *(*int32)(unsafe.Add(a, _consts[50]))
	if em == 2 {
		goto bb
	}
	en = 0
	eo = m.G0
	z = eo - 16
	m.G0 = z
	cf = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = en
	cg = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b + 783
	ep = *(*int32)(unsafe.Add(a, _consts[50]))
	if ep != 2 {
		goto bc
	}
	Fn4273(m, cg)
	a = m.M
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = cf
	er = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if er == eq {
		goto I
	}
	Fn8563(m)
	a = m.M
I:
	m.G0 = z + 16
bb:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+688)) = uint8(A)
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = el
	*(*uint8)(unsafe.Add(a, uint32(b)+672)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(b)+671)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(b)+670)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(b)+669)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(b)+668)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(b)+667)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+666)) = uint8(bb)
	*(*uint16)(unsafe.Add(a, uint32(b)+664)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = 20539240
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+628)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(b)+608)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = c8
	B = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ch {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ch + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = B
	es = Fn8694(m, 20539240, b+68, b+776)
	a = m.M
	ci = es & 255
	if ci != 39 {
		cj = ci
		goto be
	}
	et = Fn8695(m, 20539240, b+68)
	a = m.M
	cj = et & 255
be:
	ck = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ck {
		goto J
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cl
	if cl != 0 {
		goto J
	}
	Fn2144(m, B)
	a = m.M
J:
	Fn8696(m, b+696, cj, b+68, b+472)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if eu != 1 {
		goto bf
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+728))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+724))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+720))
	N = ex
	O = ew
	P = ev
c:
	e = b + 472
	co = *(*int32)(unsafe.Add(a, uint32(e)+148))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+152))
	if cp == 0 {
		goto bg
	}
	cq = cp
	aI = co
bh:
	Fn8798(m, aI)
	a = m.M
	cr = cq + -1
	if cr != 0 {
		cq = cr
		aI = aI + 36
		goto bh
	}
bg:
	eA = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if eA == 0 {
		goto bi
	}
	Fn12725(m, co)
	a = m.M
bi:
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	if eB == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aJ == 0 {
		goto t
	}
	cs = aJ << 3
	if cs+aJ == -17 {
		goto t
	}
	eC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn12725(m, eC-cs+-8)
	a = m.M
t:
	af = *(*int32)(unsafe.Add(a, uint32(e)+208))
	if af == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto u
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cu
	if cu != 0 {
		goto u
	}
	Fn2144(m, af)
	a = m.M
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+212))
	if ag == 0 {
		goto v
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cv {
		goto v
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cw
	if cw != 0 {
		goto v
	}
	Fn2144(m, ag)
	a = m.M
v:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+164))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if ai == 0 {
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto w
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto w
	}
	Fn2144(m, ai)
	a = m.M
w:
	if ah == 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cA
	if cA != 0 {
		goto x
	}
	Fn2144(m, ah)
	a = m.M
x:
	eD = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if eD < 1 {
		goto bj
	}
	eE = *(*int32)(unsafe.Add(a, uint32(e)+172))
	Fn12725(m, eE)
	a = m.M
bj:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if aj == 0 {
		goto y
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cB {
		goto y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cC
	if cC != 0 {
		goto y
	}
	Fn2144(m, aj)
	a = m.M
y:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if ak == 0 {
		goto z
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cD {
		goto z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cE
	if cE != 0 {
		goto z
	}
	Fn2144(m, ak)
	a = m.M
z:
	j = N
	h = O
	g = P
	goto a
bc:
	Fn8704(m, z+4)
	a = m.M
	goto I
bf:
	L = *(*int32)(unsafe.Add(a, uint32(b)+700))
	Fn8697(m, b+696, b+616)
	a = m.M
	fy = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if fy != 1 {
		goto W
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+728))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+724))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+720))
	ey = 0
	ez = *(*int32)(unsafe.Add(a, _consts[48]))
	if !(ey < ez) {
		Fn8601(m, L)
		a = m.M
		N = ae
		O = ad
		P = ac
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cm {
		N = ae
		O = ad
		P = ac
		goto c
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cn
	if cn != 0 {
		N = ae
		O = ad
		P = ac
		goto c
	}
	Fn2144(m, L)
	a = m.M
	N = ae
	O = ad
	P = ac
	goto c
S:
	eM = m.G0
	C = eM - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(C))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(C)
	Fn8594(m, 16780778, C+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	eK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	eL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn8567(m, h, eK, eL)
	a = m.M
	aM = 0
	goto B
V:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cT, cU, b, cV, cW, aH, cX, cY, o, aI, aJ, cZ, c0, c1, c2, aK int32
	var c3, c4, e, c5, c6, c7, c8, c9, da, aL, db, dc, p, aM, aN, dd int32
	var de, df, dg, aO, dh, j, di, dj, aP, dk, f, aQ, L, dl, N, dm int32
	var dn, do, dp, O, dq, dr, aR, aS, aT, ds, dt, ai, aj, aU, aV, ak int32
	var al, aW, am, an, du, c, ao, aX, aY, dv, dw, aZ, dx, ap, P, a0 int32
	var a1, dy, dz, dA, a2, dB, dC, q, a3, a4, dD, dE, dF, dG, a5, dH int32
	var Q, R, g, dI, dJ, dK, a6, dL, dM, r, a7, a8, dN, dO, dP, dQ int32
	var a9, k, dR, ba, dS, h, bb, S, dT, T, dU, dV, dW, dX, U, dY int32
	var dZ, bc, bd, be, d0, d1, d2, d3, d4, bf, d5, d6, s, bg, bh, d7 int32
	var d8, d9, ea, bi, l, eb, bj, ec, i, bk, V, ed, W, ee, ef, eg int32
	var eh, X, ei, ej, bl, bm, bn, ek, el, em, bo, bp, en, eo, ep, eq int32
	var bq, er, es, t, br, bs, et, eu, ev, ew, bt, ex, u, ey, Y, ez int32
	var eA, eB, bu, eC, eD, v, bv, bw, eE, eF, eG, eH, bx, eI, eJ, eK int32
	var eL, eM, by, eN, eO, w, bz, bA, eP, eQ, eR, eS, bB, C, aq, eT int32
	var x, ar, eU, eV, eW, bC, bD, z, eX, bE, bF, eY, bG, eZ, bH, bI int32
	var e0, bJ, bK, bL, e1, D, bM, bN, bO, Z, aa, ab, n, E, e2, as int32
	var ac, e3, e4, e5, A, ad, bP, F, e6, e7, bQ, bR, bS, G, bT, bU int32
	var bV, H, bW, e8, e9, bX, bY, bZ, fa, b0, b1, b2, b3, b4, fb, fc int32
	var b5, b6, b7, b8, b9, ca, fd, at, cb, fe, au, I, cc, cd, ce, cf int32
	var cg, B, ff, fg, fh, fi, av, aw, ch, ci, cj, ax, ck, fj, cl, cm int32
	var ay, fk, d, cn, fl, co, cp, cq, fm, cr, cs, ct, cu, fn, y, cv int32
	var ae, fo, fp, cw, cx, J, fq, fr, cy, cz, az, cA, K, fs, ft, cB int32
	var cC, cD, fu, fv, af, aA, cE, aB, cF, aC, aD, cG, aE, cH, cI, aF int32
	var cJ, ag, fw, fx, cK, cL, cM, cN, fy, cO, cP int32
	var fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int64
	var f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int64
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, cQ, gO, gP, gQ int64
	var gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6 int64
	var g7, g8, g9, ha, hb, hc, hd, aG, he, cR, cS, ah int64
	_, _, _, _, _, _, _, _, _ = cT, c8, dy, dI, d2, eo, ez, eK, e0
	cT = 0
	cU = m.G0
	b = cU - 464
	m.G0 = b
	fz = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fz
	cV = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b + 463
	if cV == 2 {
		aK = 20511724
		goto K
	}
	cW = 20511720
	aH = b + 372
	cX = 0
	cY = m.G0
	o = cY - 32
	m.G0 = o
	aI = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cX
	aJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aI
	cZ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = cZ
	fA = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = fA
	c0 = *(*int32)(unsafe.Add(a, _consts[57]))
	if c0 != 2 {
		goto L
	}
	Fn4273(m, aJ)
	a = m.M
	c1 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aI
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if c2 == c1 {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = o + 32
	aK = 20511724
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9468(m, b+416, c3, aK)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if c4 != 1 {
		goto M
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 464
	return
L:
	Fn8670(m, cW, o+8)
	a = m.M
	goto r
M:
	e = *(*int32)(unsafe.Add(a, uint32(b)+420))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn9503(m, b+64, c5)
	a = m.M
	Fn9486(m, b+128, l1, l2, 2)
	a = m.M
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if c6 != 1 {
		goto N
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	ct = b + 112
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if cu == 0 {
		goto O
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	y = fn + 12
	cv = cu
P:
	ae = *(*int32)(unsafe.Add(a, uint32(y+8)))
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[48]))
	if fo < fp {
		goto Q
	}
	Fn8601(m, ae)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(y+-12)))
	if J == 0 {
		goto g
	}
	fq = 0
	fr = *(*int32)(unsafe.Add(a, _consts[48]))
	if fq < fr {
		goto R
	}
	Fn8601(m, J)
	a = m.M
g:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if az == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = cA + -1
	if cA != 1 {
		goto s
	}
	Fn8865(m, y)
	a = m.M
s:
	K = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if K == 0 {
		goto h
	}
	fs = 0
	ft = *(*int32)(unsafe.Add(a, _consts[48]))
	if fs < ft {
		goto S
	}
	Fn8601(m, K)
	a = m.M
h:
	cD = cv + -1
	if cD != 0 {
		y = y + 36
		cv = cD
		goto P
	}
O:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fu != 0 {
		fv = *(*int32)(unsafe.Add(a, uint32(b)+116))
		Fn12726(m, fv)
		a = m.M
	}
	af = b + 64
	aA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aA == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if cE == 0 {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	hd = *(*int64)(unsafe.Add(a, uint32(aB)))
	cF = cE
	aC = aB
	aD = aB + 8
	aG = (hd ^ -1) & -9187201950435737472
U:
	if aG != 0 {
		aF = aC
		cJ = aD
		ah = aG
		goto V
	}
	cG = aC
	aE = aD
W:
	cH = aE + 8
	cI = cG + -128
	he = *(*int64)(unsafe.Add(a, uint32(aE)))
	cR = -9187201950435737472
	cS = he & cR
	if cS == cR {
		cG = cI
		aE = cH
		goto W
	}
	aF = cI
	cJ = cH
	ah = cS ^ -9187201950435737472
V:
	ag = *(*int32)(unsafe.Add(a, uint32(aF-base.I32_wrap_i64(base.I64_ctz(ah))<<1&240+-16)))
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[48]))
	if fw < fx {
		goto X
	}
	Fn8601(m, ag)
	a = m.M
n:
	cM = cF + -1
	if cM != 0 {
		cF = cM
		aC = aF
		aD = cJ
		aG = (ah + -1) & ah
		goto U
	}
T:
	cN = aA << 4
	if cN+aA == -25 {
		goto t
	}
	fy = *(*int32)(unsafe.Add(a, uint32(af)))
	Fn12725(m, fy-cN+-16)
	a = m.M
t:
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		goto c
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		goto c
	}
Y:
	Fn2144(m, e)
	a = m.M
	goto c
Z:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	c8 = 0
	fJ = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = fJ
	c9 = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 463
	if c9 == 2 {
		aO = 20511836
		goto aa
	}
	da = 20511832
	aL = b + 416
	db = 0
	dc = m.G0
	p = dc - 32
	m.G0 = p
	aM = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = db
	aN = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aM
	dd = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dd
	fK = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = fK
	de = *(*int32)(unsafe.Add(a, _consts[59]))
	if de != 2 {
		goto ab
	}
	Fn4273(m, aN)
	a = m.M
	df = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = aM
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if dg == df {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	m.G0 = p + 32
	aO = 20511836
aa:
	if l2 != 0 {
		goto ac
	}
	dh = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+168)) = uint16(dh)
	ai = 2
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		aV = aj
		goto ae
	}
	aU = aj + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	aV = aU
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ak == 0 {
		at = aV
		goto v
	}
	al = b + 288 | 4
	aW = 0
	am = aW
	an = aW
af:
	du = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = *(*int32)(unsafe.Add(a, uint32(du+am)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		aY = ao
		goto ag
	}
	aX = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	aY = aX
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+87)))
	if dw&32 != 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < aZ {
		ap = aY
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = aZ + 1
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = dx
ai:
	if 1073741823 < ap {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
aj:
	P = Fn12723(m, 8)
	a = m.M
	if P == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(P))) = c
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = P
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1
e:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	if b8 != 0 {
		goto w
	}
	Fn2144(m, c)
	a = m.M
w:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	if ca != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
	goto d
ab:
	Fn8670(m, da, p+8)
	a = m.M
	goto u
v:
	if 1073741823 < at {
		goto x
	}
	cb = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto x
	}
	Fn2144(m, e)
	a = m.M
x:
	Fn9504(m, b+328, l1, l2, l3)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if fe == 0 {
		goto al
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
am:
	fd = *(*int32)(unsafe.Add(a, uint32(e)))
	at = fd
	goto v
b:
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[48]))
	if fb < fc {
		goto an
	}
	Fn8601(m, g)
	a = m.M
	goto e
ak:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
ac:
	j = b + 168
	di = *(*int32)(unsafe.Add(a, uint32(l2)))
	dj = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = 0
	dk = m.G0
	f = dk - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aP
	aQ = Fn1799(m, di, dj, f+44)
	a = m.M
	if aQ < aP {
		goto ap
	}
	if aQ == 0 {
		goto aq
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Fn8690(m, f, L)
	a = m.M
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dl == 0 {
		goto ar
	}
	fL = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fO
	aR = 1
as:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aT
	if aT != 0 {
		goto i
	}
	Fn2144(m, L)
	a = m.M
i:
	m.G0 = f + 96
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	if ds != 0 {
		goto ao
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+169)))
	ai = dt
	goto ad
at:
	Fn8570(m, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(dr)
	aR = 0
	goto as
aq:
	dq = 512
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(dq)
	goto i
ap:
	N = Fn4125(m)
	a = m.M
	if N == 0 {
		goto au
	}
	dm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dn = *(*int32)(unsafe.Add(a, _consts[61]))
	if dn == 2 {
		goto av
	}
	Fn8564(m, f+95)
	a = m.M
av:
	do = *(*int32)(unsafe.Add(a, _consts[62]))
	if dm == do {
		goto at
	}
	Fn8565(m, f+56, N)
	a = m.M
aw:
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(dp)
	O = f + 56
	fP = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = fS
	goto i
au:
	Fn8566(m, f+56)
	a = m.M
	goto aw
ah:
	dy = 0
	fT = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fT
	dz = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b + 463
	if dz == 2 {
		a5 = 20511740
		goto ax
	}
	dA = 20511736
	a2 = b + 372
	dB = 0
	dC = m.G0
	q = dC - 32
	m.G0 = q
	a3 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dB
	a4 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = a3
	dD = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = dD
	fU = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fU
	dE = *(*int32)(unsafe.Add(a, _consts[64]))
	if dE != 2 {
		goto ay
	}
	Fn4273(m, a4)
	a = m.M
	dF = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = a3
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if dG == dF {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = q + 32
	a5 = 20511740
ax:
	Fn9498(m, b+416, c, a5)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if dH != 1 {
		goto az
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fY
	goto e
ay:
	Fn8670(m, dA, q+8)
	a = m.M
	goto y
az:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+428))
	R = *(*int32)(unsafe.Add(a, uint32(b)+424))
	g = *(*int32)(unsafe.Add(a, uint32(b)+420))
	dI = 0
	fZ = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = fZ
	dJ = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 463
	if dJ == 2 {
		a9 = 20511756
		goto aA
	}
	dK = 20511752
	a6 = b + 416
	dL = 0
	dM = m.G0
	r = dM - 32
	m.G0 = r
	a7 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dL
	a8 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = a7
	dN = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = dN
	f0 = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = f0
	dO = *(*int32)(unsafe.Add(a, _consts[66]))
	if dO != 2 {
		goto aB
	}
	Fn4273(m, a8)
	a = m.M
	dP = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = a7
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if dQ == dP {
		goto z
	}
	Fn8563(m)
	a = m.M
z:
	m.G0 = r + 32
	a9 = 20511756
aA:
	k = b + 208
	dR = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = 0
	dS = m.G0
	h = dS - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ba
	bb = Fn1799(m, c, dR, h+44)
	a = m.M
	if bb < ba {
		goto aC
	}
	if bb == 0 {
		goto aD
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Fn8690(m, h, S)
	a = m.M
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dT == 0 {
		goto aE
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = f4
	bc = 1
aF:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = be
	if be != 0 {
		goto j
	}
	Fn2144(m, S)
	a = m.M
j:
	m.G0 = h + 96
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if d0 != 1 {
		goto aG
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
aB:
	Fn8670(m, dK, r+8)
	a = m.M
	goto z
aH:
	Fn8570(m, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(dZ)
	bc = 0
	goto aF
aD:
	dY = 512
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(dY)
	goto j
aC:
	T = Fn4125(m)
	a = m.M
	if T == 0 {
		goto aI
	}
	dU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dV = *(*int32)(unsafe.Add(a, _consts[61]))
	if dV == 2 {
		goto aJ
	}
	Fn8564(m, h+95)
	a = m.M
aJ:
	dW = *(*int32)(unsafe.Add(a, _consts[62]))
	if dU == dW {
		goto aH
	}
	Fn8565(m, h+56, T)
	a = m.M
aK:
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(dX)
	U = h + 56
	f5 = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = f8
	goto j
aI:
	Fn8566(m, h+56)
	a = m.M
	goto aK
aG:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	if d1&1 != 0 {
		goto aL
	}
	d2 = 0
	gd = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = gd
	d3 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 463
	if d3 == 2 {
		bi = 20511772
		goto aM
	}
	d4 = 20511768
	bf = b + 416
	d5 = 0
	d6 = m.G0
	s = d6 - 32
	m.G0 = s
	bg = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = d5
	bh = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bg
	d7 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = d7
	ge = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ge
	d8 = *(*int32)(unsafe.Add(a, _consts[68]))
	if d8 != 2 {
		goto aN
	}
	Fn4273(m, bh)
	a = m.M
	d9 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bg
	ea = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ea == d9 {
		goto A
	}
	Fn8563(m)
	a = m.M
A:
	m.G0 = s + 32
	bi = 20511772
aM:
	l = b + 248
	eb = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = 0
	ec = m.G0
	i = ec - 96
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = bj
	bk = Fn1799(m, c, eb, i+44)
	a = m.M
	if bk < bj {
		goto aO
	}
	if bk == 0 {
		goto aP
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Fn8690(m, i, V)
	a = m.M
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ed == 0 {
		goto aQ
	}
	gf = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = gi
	bl = 1
aR:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bn
	if bn != 0 {
		goto k
	}
	Fn2144(m, V)
	a = m.M
k:
	m.G0 = i + 96
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if ek == 0 {
		goto aS
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto B
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if b1 != 0 {
		goto B
	}
	Fn2144(m, c)
	a = m.M
B:
	b2 = an + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(ak) < uint32(b3) {
		goto aT
	}
	b4 = b3
aU:
	if uint32(b4) <= uint32(b2) {
		goto am
	}
	am = am + 4
	an = b2
	goto af
aS:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	if en&1 != 0 {
		goto aV
	}
	eo = 0
	gs = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gs
	ep = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b + 463
	if ep == 2 {
		bt = 20511788
		goto aW
	}
	eq = 20511784
	bq = b + 372
	er = 0
	es = m.G0
	t = es - 32
	m.G0 = t
	br = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = er
	bs = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = bs
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = br
	et = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = et
	gt = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gt
	eu = *(*int32)(unsafe.Add(a, _consts[70]))
	if eu != 2 {
		goto aX
	}
	Fn4273(m, bs)
	a = m.M
	ev = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = br
	ew = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ew == ev {
		goto C
	}
	Fn8563(m)
	a = m.M
C:
	m.G0 = t + 32
	bt = 20511788
aW:
	Fn9425(m, b+416, c, bt)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if ex == 0 {
		goto aY
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
aL:
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[48]))
	if el < em {
		goto aZ
	}
	Fn8601(m, g)
	a = m.M
	goto a
aN:
	Fn8670(m, d4, s+8)
	a = m.M
	goto A
a0:
	Fn8570(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(ej)
	bl = 0
	goto aR
aP:
	ei = 512
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ei)
	goto k
aO:
	W = Fn4125(m)
	a = m.M
	if W == 0 {
		goto a1
	}
	ee = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ef = *(*int32)(unsafe.Add(a, _consts[61]))
	if ef == 2 {
		goto a2
	}
	Fn8564(m, i+95)
	a = m.M
a2:
	eg = *(*int32)(unsafe.Add(a, _consts[62]))
	if ee == eg {
		goto a0
	}
	Fn8565(m, i+56, W)
	a = m.M
a3:
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(eh)
	X = i + 56
	gj = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = gm
	goto k
a1:
	Fn8566(m, i+56)
	a = m.M
	goto a3
aZ:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
aV:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bZ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bZ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = g
	fa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+449)) = uint8(fa)
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+448)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = 0
	Fn9507(m, b+64, b+372, b+416)
	a = m.M
	goto a
aX:
	Fn8670(m, eq, t+8)
	a = m.M
	goto C
aY:
	u = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn9226(m, b+24, b+16, l2, l3)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ey != 1 {
		goto a5
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gB
	Fn9510(m, b+32, b+12, b+416)
	a = m.M
	gC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
D:
	bU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bU {
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bV
	if bV != 0 {
		goto b
	}
	Fn2144(m, u)
	a = m.M
	goto b
f:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bW {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bW + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = g
	e8 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+449)) = uint8(e8)
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = Y
	*(*uint8)(unsafe.Add(a, uint32(b)+448)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = H
	e9 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = e9
	gX = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gX
	Fn9507(m, b+64, b+372, b+416)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto a
	}
	Fn2144(m, u)
	a = m.M
	goto a
a7:
	H = 0
	goto f
a5:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	ez = 0
	gG = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = gG
	eA = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 463
	if eA == 2 {
		bx = 20511804
		goto a8
	}
	eB = 20511800
	bu = b + 416
	eC = 0
	eD = m.G0
	v = eD - 32
	m.G0 = v
	bv = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = eC
	bw = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = bw
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bv
	eE = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = eE
	gH = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gH
	eF = *(*int32)(unsafe.Add(a, _consts[72]))
	if eF != 2 {
		goto a9
	}
	Fn4273(m, bw)
	a = m.M
	eG = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bv
	eH = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if eH == eG {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	m.G0 = v + 32
	bx = 20511804
a8:
	eI = *(*int32)(unsafe.Add(a, uint32(bx)))
	Fn9505(m, b+288, c, eI)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if eJ != 1 {
		goto ba
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
bb:
	bS = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bS + -1
	if bS != 1 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Fn8868(m, G+8)
	a = m.M
	if G == -1 {
		goto F
	}
	bT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bT + -1
	if bT != 1 {
		goto F
	}
	Fn12725(m, G)
	a = m.M
F:
	goto D
a9:
	Fn8670(m, eB, v+8)
	a = m.M
	goto E
ba:
	eK = 0
	gM = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = gM
	eL = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 463
	if eL == 2 {
		bB = 20511820
		goto bc
	}
	eM = 20511816
	by = b + 416
	eN = 0
	eO = m.G0
	w = eO - 32
	m.G0 = w
	bz = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = eN
	bA = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bz
	eP = *(*int32)(unsafe.Add(a, uint32(by)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = eP
	gN = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = gN
	eQ = *(*int32)(unsafe.Add(a, _consts[74]))
	if eQ != 2 {
		goto bd
	}
	Fn4273(m, bA)
	a = m.M
	eR = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bz
	eS = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if eS == eR {
		goto G
	}
	Fn8563(m)
	a = m.M
G:
	m.G0 = w + 32
	bB = 20511820
bc:
	C = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 0
	aq = b + 372
	eT = m.G0
	x = eT - 16
	m.G0 = x
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ar == 20193232 {
		goto o
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ar+84)))
	if eU&536870912 != 0 {
		goto o
	}
	eV = Fn2627(m, ar, 20193232)
	a = m.M
	if eV != 0 {
		goto o
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ab = -1
H:
	m.G0 = x + 16
	if ab < 0 {
		goto be
	}
	if ab == 0 {
		goto a7
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+372))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= E {
		H = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 1
	if E == 1073741823 {
		H = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E != 0 {
		H = n
		goto f
	}
	Fn2144(m, n)
	a = m.M
	H = n
	goto f
bd:
	Fn8670(m, eM, w+8)
	a = m.M
	goto G
be:
	e2 = m.G0
	as = e2 - 16
	m.G0 = as
	ac = Fn4125(m)
	a = m.M
	if ac == 0 {
		cQ = 0
		goto bf
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	e4 = *(*int32)(unsafe.Add(a, _consts[61]))
	if e4 == 2 {
		goto bg
	}
	Fn8564(m, as+15)
	a = m.M
bg:
	e5 = *(*int32)(unsafe.Add(a, _consts[62]))
	if e3 == e5 {
		goto bh
	}
	Fn8565(m, b+424, ac)
	a = m.M
	cQ = 1
bf:
	*(*int64)(unsafe.Add(a, uint32(b+416))) = cQ
	m.G0 = as + 16
	gO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if gO != 1 {
		goto bi
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gS
bj:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	F = *(*int32)(unsafe.Add(a, uint32(al)))
	if F == 0 {
		goto l
	}
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[48]))
	if e6 < e7 {
		goto bk
	}
	Fn8601(m, F)
	a = m.M
bl:
	goto bb
o:
	eW = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if eW != 20225472 {
		goto bm
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if bC != -1 {
		bL = bC
		goto I
	}
bm:
	bD = Fn2165(m, C)
	a = m.M
	if bD != -1 {
		bL = bD
		goto I
	}
	z = Fn4125(m)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(z+4)))
	bE = *(*int32)(unsafe.Add(a, _consts[4]))
	if eX == bE {
		goto bn
	}
	Fn4105(m, z)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	ab = -1
	goto H
I:
	e1 = Fn1781(m, c, C, bL, x+12)
	a = m.M
	if e1 != -3 {
		goto bo
	}
	Z = 0
	aa = -1
q:
	*(*int32)(unsafe.Add(a, uint32(aq))) = Z
	ab = aa
	goto H
bn:
	bF = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if bF != 20193232 {
		goto bp
	}
	bH = 17036955
	bI = bE
bq:
	*(*int32)(unsafe.Add(a, uint32(x))) = C
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = z
	e0 = Fn4103(m, bI, bH, x)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bK
	if bK != 0 {
		goto p
	}
	Fn2144(m, z)
	a = m.M
	goto p
bp:
	eY = Fn2627(m, bF, 20193232)
	a = m.M
	if eY != 0 {
		goto br
	}
	bG = 17036996
bs:
	eZ = *(*int32)(unsafe.Add(a, _consts[4]))
	bH = bG
	bI = eZ
	goto bq
br:
	bG = 17036955
	goto bs
bo:
	D = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if D == 0 {
		bM = 0
		Z = bM
		aa = bM
		goto q
	}
	bN = 1
	bO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bO {
		Z = D
		aa = bN
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bO + 1
	Z = D
	aa = bN
	goto q
bh:
	Fn8570(m, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	A = b + 384
	ad = Fn12722(m, 8)
	a = m.M
	if ad != 0 {
		goto bt
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	goto bj
bt:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ad))) = 19765396
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+28)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bP)
	goto bu
l:
	goto bl
bk:
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bR
	if bR != 0 {
		goto l
	}
	Fn2144(m, F)
	a = m.M
	goto l
aT:
	b4 = ak
	goto aU
an:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b5 {
		goto e
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b6
	if b6 != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
	goto e
al:
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I != 0 {
		goto bv
	}
	ay = 0
J:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	d = Fn12723(m, 112)
	a = m.M
	if d == 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	cn = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(cn)
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = hb
	fl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = fl
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ay
	co = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = co
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = fk
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = au
	if c7 != 0 {
		goto bw
	}
	cp = cn
bx:
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(cp)
	cq = b + 328 | 4
	fm = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = fm
	hc = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = hc
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cr {
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	if cs != 0 {
		goto c
	}
	goto Y
bv:
	cc = I & 3
	cd = 0
	if uint32(I) < 4 {
		ch = cd
		ci = cd
		goto by
	}
	ce = 0
	cf = ce
	cg = ce
	B = au + 141
bz:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(B+-108))))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(B+-72))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(B+-36))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	av = cf + ff + fg + fh + fi
	aw = cg + 4
	if I&-4 != aw {
		cf = av
		cg = aw
		B = B + 144
		goto bz
	}
	if cc == 0 {
		ay = av
		goto J
	}
	ch = av
	ci = aw
by:
	cj = ch
	ax = ci*36 + au + 33
	ck = cc
bA:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cl = cj + fj
	cm = ck + -1
	if cm != 0 {
		cj = cl
		ax = ax + 36
		ck = cm
		goto bA
	}
	ay = cl
	goto J
bw:
	cp = co
	goto bx
Q:
	cw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cw {
		goto m
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cx
	if cx != 0 {
		goto m
	}
	Fn2144(m, ae)
	a = m.M
	goto m
R:
	cy = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cy {
		goto g
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cz
	if cz != 0 {
		goto g
	}
	Fn2144(m, J)
	a = m.M
	goto g
S:
	cB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cB {
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cC
	if cC != 0 {
		goto h
	}
	Fn2144(m, K)
	a = m.M
	goto h
X:
	cK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cK {
		goto n
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	if cL != 0 {
		goto n
	}
	Fn2144(m, ag)
	a = m.M
	goto n
}
func Fn10006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, dE, b, dF, dG, bm, dH, dI, w, bn, bo, dJ, dK, dL, dM, bp int32
	var aW, dN, I, dO, dP, dQ, bq, dR, dS, x, br, bs, dT, dU, dV, dW int32
	var bt, k, dX, bu, dY, c, bv, ae, dZ, af, d0, d1, d2, ag, d3, bw int32
	var bx, by, d4, bz, d5, d6, d7, d8, d9, bA, ea, eb, y, bB, bC, ec int32
	var ed, ee, ef, bD, eg, n, eh, ei, bE, ah, ej, ek, el, em, J, bF int32
	var bG, en, eo, ep, eq, ai, bH, er, bI, i, es, K, aj, bJ, ak, j int32
	var et, u, eu, ev, bK, bL, al, bM, bN, bO, aX, z, am, aY, aZ, ew int32
	var bP, bQ, a0, a1, a2, bR, bS, A, an, L, ex, ey, ez, bT, eA, eB int32
	var B, bU, bV, eC, eD, eE, eF, bW, eG, s, ao, a3, bX, eH, bY, bZ int32
	var ap, b0, b1, b2, a4, b3, b4, b5, b6, b7, b8, eI, h, b9, eJ, eK int32
	var ca, N, cb, aq, cc, eL, eM, eN, cd, eO, eP, C, ce, cf, eQ, eR int32
	var eS, eT, cg, eU, eV, eW, eX, eY, ch, eZ, e0, D, ci, cj, e1, e2 int32
	var e3, e4, a5, t, ck, e5, l, e6, cl, ar, e7, e8, e9, as, O, Y int32
	var fa, E, fb, P, cm, a6, fc, Z, at, au, fd, cn, co, cp, Q, fe int32
	var ff, fg, fh, fi, cq, fj, fk, F, cr, cs, fl, fm, fn, fo, ct, v int32
	var fp, cu, fq, o, cv, av, cw, a7, aw, ax, cx, cy, ay, fr, fs, ft int32
	var az, fu, R, cz, a8, fv, aa, aA, aB, fw, cA, cB, cC, fx, fy, cD int32
	var a9, ba, bb, aC, aD, bc, ab, bd, be, fz, fA, cE, cF, ac, cG, cH int32
	var cI, cJ, cK, cL, cM, bf, bg, aE, aF, aG, aH, aI, bh, fB, bi, fC int32
	var aJ, fD, G, bj, cN, fE, cO, bk, fF, fG, fH, fI, fJ, d, fK, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, ad, cX, cY, cZ, aK, fL, fM, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, fN, fO, fP, da, fQ, fR, H, db int32
	var dc, fS, fT, fU, fV, dd, p, bl, fW, de, fX, e, df, aL, fY, aM int32
	var fZ, f0, f1, f2, aN, f3, f4, dg, dh, di, f5, dj, q, f6, f7, S int32
	var f8, f9, dk, ga, dl, gb, f, dm, aO, gc, aP, gd, ge, gf, gg, aQ int32
	var gh, gi, dn, do, dp, gj, gk, gl, T, gm, gn, gp, gq, U, gr, gs int32
	var dq, gt, r, gu, gv, V, gw, gx, dr, gy, ds, gz, g, dt, aR, gA int32
	var aS, gB, gC, gD, gE, aT, gF, gG, du, dv, dw, gH, dx, gI, dy, dz int32
	var dA, gJ, aU, W, gK, aV, gL, dB, dC int32
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int64
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int64
	var hO, hP, dD, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int64
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij int64
	var ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz int64
	var iA, iB, iC, iD, iE, iF, iG, iH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = dO, d7, ex, eL, eW, fg, fN, f6, gk, gn, gp, gs, gu
	X = 0
	dE = m.G0
	b = dE - 400
	m.G0 = b
	gM = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = gM
	dF = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 399
	if dF == 2 {
		bp = 20508580
		goto K
	}
	dG = 20508576
	bm = b + 24
	dH = 0
	dI = m.G0
	w = dI - 32
	m.G0 = w
	bn = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dH
	bo = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = bo
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bn
	dJ = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = dJ
	gN = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = gN
	dK = *(*int32)(unsafe.Add(a, _consts[76]))
	if dK != 2 {
		goto L
	}
	Fn4273(m, bo)
	a = m.M
	dL = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bn
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if dM == dL {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	m.G0 = w + 32
	bp = 20508580
K:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9345(m, b+72, aW, bp)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dN != 1 {
		goto M
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 400
	return
L:
	Fn8670(m, dG, w+8)
	a = m.M
	goto n
M:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dO = 0
	gS = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = gS
	dP = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 399
	if dP == 2 {
		bt = 20508724
		goto N
	}
	dQ = 20508720
	bq = b + 24
	dR = 0
	dS = m.G0
	x = dS - 32
	m.G0 = x
	br = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dR
	bs = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = bs
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = br
	dT = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = dT
	gT = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = gT
	dU = *(*int32)(unsafe.Add(a, _consts[78]))
	if dU != 2 {
		goto O
	}
	Fn4273(m, bs)
	a = m.M
	dV = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = br
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if dW == dV {
		goto o
	}
	Fn8563(m)
	a = m.M
o:
	m.G0 = x + 32
	bt = 20508724
N:
	k = b + 72
	dX = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = 0
	dY = m.G0
	c = dY - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bu
	bv = Fn1799(m, aW, dX, c+44)
	a = m.M
	if bv < bu {
		goto P
	}
	if bv == 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8810(m, c, ae)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if dZ == 0 {
		goto R
	}
	gU = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = gX
	bw = 1
S:
	*(*int32)(unsafe.Add(a, uint32(k))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = by
	if by != 0 {
		goto e
	}
	Fn2144(m, ae)
	a = m.M
e:
	m.G0 = c + 96
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d4 != 1 {
		goto T
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g6
a:
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto b
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto b
	}
	Fn2144(m, I)
	a = m.M
	goto b
O:
	Fn8670(m, dQ, x+8)
	a = m.M
	goto o
U:
	Fn8570(m, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d3
	g2 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = g2
	bw = 0
	goto S
Q:
	*(*int64)(unsafe.Add(a, uint32(k))) = -4294967296
	goto e
P:
	af = Fn4125(m)
	a = m.M
	if af == 0 {
		goto V
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	d1 = *(*int32)(unsafe.Add(a, _consts[61]))
	if d1 == 2 {
		goto W
	}
	Fn8564(m, c+95)
	a = m.M
W:
	d2 = *(*int32)(unsafe.Add(a, _consts[62]))
	if d0 == d2 {
		goto U
	}
	Fn8565(m, c+56, af)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	ag = c + 56
	gY = *(*int64)(unsafe.Add(a, uint32(ag)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = g1
	goto e
V:
	Fn8566(m, c+56)
	a = m.M
	goto X
p:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto q
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	if c9 != 0 {
		goto q
	}
	Fn2144(m, s)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	fN = 0
	h8 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h8
	fO = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 399
	if fO == 2 {
		dd = 20508676
		goto Y
	}
	fP = 20508672
	da = b + 24
	fQ = 0
	fR = m.G0
	H = fR - 32
	m.G0 = H
	db = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = fQ
	dc = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = dc
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = db
	fS = *(*int32)(unsafe.Add(a, uint32(da)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = fS
	h9 = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = h9
	fT = *(*int32)(unsafe.Add(a, _consts[80]))
	if fT != 2 {
		goto Z
	}
	Fn4273(m, dc)
	a = m.M
	fU = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = db
	fV = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if fV == fU {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	m.G0 = H + 32
	dd = 20508676
Y:
	if l2 == 0 {
		goto aa
	}
	p = b + 232
	bl = *(*int32)(unsafe.Add(a, uint32(l2)))
	fW = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = 0
	fX = m.G0
	e = fX - 96
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = de
	df = Fn1799(m, bl, fW, e+44)
	a = m.M
	if df < de {
		goto ab
	}
	if df == 0 {
		goto ac
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Fn8690(m, e, aL)
	a = m.M
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if fY == 0 {
		goto ad
	}
	ia = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = id
	dg = 1
ae:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(dg)
	dh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dh {
		goto f
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = di
	if di != 0 {
		goto f
	}
	Fn2144(m, aL)
	a = m.M
f:
	m.G0 = e + 96
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	if f5 == 0 {
		goto af
	}
	W = b + 240
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	iE = *(*int64)(unsafe.Add(a, uint32(W)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(W)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iH
	Fn9797(m, b+180)
	a = m.M
	gK = 0
	aV = *(*int32)(unsafe.Add(a, uint32(b+56)))
	gL = *(*int32)(unsafe.Add(a, _consts[48]))
	if gK < gL {
		goto ag
	}
	Fn8601(m, aV)
	a = m.M
ah:
	if A == 0 {
		goto b
	}
	Fn12726(m, L)
	a = m.M
	goto b
T:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bz == -1 {
		goto ai
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	A = bz
	an = d5
	L = d6
k:
	ex = 0
	hp = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = hp
	ey = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 399
	if ey == 2 {
		bW = 20508612
		goto aj
	}
	ez = 20508608
	bT = b + 24
	eA = 0
	eB = m.G0
	B = eB - 32
	m.G0 = B
	bU = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = eA
	bV = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = bV
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bU
	eC = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = eC
	hq = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = hq
	eD = *(*int32)(unsafe.Add(a, _consts[82]))
	if eD != 2 {
		goto ak
	}
	Fn4273(m, bV)
	a = m.M
	eE = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bU
	eF = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if eF == eE {
		goto t
	}
	Fn8563(m)
	a = m.M
t:
	m.G0 = B + 32
	bW = 20508612
aj:
	Fn9468(m, b+72, aW, bW)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if eG != 1 {
		goto al
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hu
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if A == 0 {
		goto a
	}
am:
	Fn12726(m, L)
	a = m.M
	goto a
c:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c2 {
		goto u
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != 0 {
		goto u
	}
	Fn2144(m, h)
	a = m.M
u:
	c4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c4 {
		goto v
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c5
	if c5 != 0 {
		goto v
	}
	Fn2144(m, s)
	a = m.M
v:
	Fn9797(m, b+180)
	a = m.M
	if A == 0 {
		goto a
	}
	goto am
g:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	fL = 0
	fM = *(*int32)(unsafe.Add(a, _consts[48]))
	if fL < fM {
		goto an
	}
	Fn8601(m, aK)
	a = m.M
	goto c
l:
	cY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cY {
		goto g
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cZ
	if cZ != 0 {
		goto g
	}
	Fn2144(m, E)
	a = m.M
	goto g
m:
	cW = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW + -1
	if cW != 1 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Fn9752(m, ad+8)
	a = m.M
	if ad == -1 {
		goto w
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cX + -1
	if cX != 1 {
		goto w
	}
	Fn12725(m, ad)
	a = m.M
w:
	goto l
ao:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn8571(m, 4, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8570(m, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	d7 = 0
	g7 = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = g7
	d8 = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 399
	if d8 == 2 {
		bD = 20508596
		goto as
	}
	d9 = 20508592
	bA = b + 24
	ea = 0
	eb = m.G0
	y = eb - 32
	m.G0 = y
	bB = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = ea
	bC = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bB
	ec = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ec
	g8 = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = g8
	ed = *(*int32)(unsafe.Add(a, _consts[84]))
	if ed != 2 {
		goto at
	}
	Fn4273(m, bC)
	a = m.M
	ee = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bB
	ef = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ef == ee {
		goto x
	}
	Fn8563(m)
	a = m.M
x:
	m.G0 = y + 32
	bD = 20508596
as:
	eg = *(*int32)(unsafe.Add(a, uint32(bD)))
	n = Fn2167(m, I, eg)
	a = m.M
	if n != 0 {
		goto au
	}
	eh = 0
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	bE = ei + 88
	ah = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = eh
	if ah == 0 {
		goto av
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ek = *(*int32)(unsafe.Add(a, _consts[61]))
	if ek == 2 {
		goto aw
	}
	el = 0
	em = m.G0
	J = em - 16
	m.G0 = J
	bF = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = el
	bG = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b + 399
	en = *(*int32)(unsafe.Add(a, _consts[61]))
	if en != 2 {
		goto ax
	}
	Fn4273(m, bG)
	a = m.M
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bF
	ep = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ep == eo {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	m.G0 = J + 16
aw:
	eq = *(*int32)(unsafe.Add(a, _consts[62]))
	if ej == eq {
		goto ar
	}
	ai = b + 360
	bH = 0
	er = m.G0
	bI = 48
	i = er - bI
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bH)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(bH)
	es = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(es)
	Fn11411(m, i+36, i+47)
	a = m.M
	g9 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(ai))) = hc
	m.G0 = i + bI
ay:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ak = b + 360
	hd = *(*int64)(unsafe.Add(a, uint32(ak)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hg
	goto a
at:
	Fn8670(m, d9, y+8)
	a = m.M
	goto x
au:
	j = b + 72
	et = m.G0
	u = et - 48
	m.G0 = u
	eu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+87)))
	if ev&16 != 0 {
		goto az
	}
	bK = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < bK {
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = bK + 1
aA:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bL {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bL + 1
aB:
	al = Fn12722(m, 8)
	a = m.M
	if al == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(al))) = n
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = al
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bN
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bM)
	aZ = bN
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	m.G0 = u + 48
	ew = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ew != 1 {
		goto aD
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ho
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto a
	}
	Fn2144(m, n)
	a = m.M
	goto a
av:
	K = b + 360
	aj = Fn12722(m, 8)
	a = m.M
	if aj != 0 {
		goto aE
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn11406(m, J+4)
	a = m.M
	goto y
aE:
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aj))) = 19765396
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+28)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bJ)
	goto ay
aF:
	Fn8633(m, 1, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = 0
	bO = Fn3114(m, n, u+44)
	a = m.M
	if bO == 0 {
		Fn8616(m, u+8)
		a = m.M
		hh = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = hh
		aX = u + 16
		hi = *(*int64)(unsafe.Add(a, uint32(aX)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = hi
		hj = *(*int64)(unsafe.Add(a, uint32(aX)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = hj
		hk = *(*int64)(unsafe.Add(a, uint32(aX)+16))
		*(*int64)(unsafe.Add(a, uint32(j)+32)) = hk
		aZ = 1
		goto z
	}
	z = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if z != 0 {
		goto aG
	}
	aY = 1
A:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = z
	aZ = 0
	goto z
aG:
	am = Fn12722(m, z)
	a = m.M
	if am == 0 {
		goto aF
	}
	if z == 0 {
		aY = am
		goto A
	}
	base.MemoryCopy(m, am, bO, z)
	aY = am
	goto A
aD:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		A = a2
		an = a0
		L = a1
		goto k
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		A = a2
		an = a0
		L = a1
		goto k
	}
	Fn2144(m, n)
	a = m.M
	A = a2
	an = a0
	L = a1
	goto k
ak:
	Fn8670(m, ez, B+8)
	a = m.M
	goto t
al:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 29826162 <= uint32(ao) {
		goto aq
	}
	a3 = ao * 72
	if a3 != 0 {
		goto aH
	}
	bY = 4
	bZ = 0
	ap = ao
aI:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bZ
	if ap == b0 {
		goto p
	}
	b1 = b + 192 | 4
	b2 = 0
	a4 = b2
	b3 = b2
	b4 = X
	b5 = X
	b6 = X
	b7 = X
	b8 = X
aJ:
	eI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = *(*int32)(unsafe.Add(a, uint32(eI+a4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b9 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b9 + 1
aK:
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+87)))
	if eK&32 != 0 {
		goto aL
	}
	ca = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < ca {
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = ca + 1
aM:
	N = l0 + 8
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cb {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cb + 1
aN:
	aq = Fn12722(m, 8)
	a = m.M
	if aq != 0 {
		goto aO
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bX = Fn12723(m, a3)
	a = m.M
	if bX == 0 {
		goto ap
	}
	eH = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bY = bX
	bZ = ao
	ap = eH
	goto aI
aL:
	eL = 0
	hv = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = hv
	eM = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 399
	if eM == 2 {
		cg = 20508628
		goto aP
	}
	eN = 20508624
	cd = b + 72
	eO = 0
	eP = m.G0
	C = eP - 32
	m.G0 = C
	ce = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = eO
	cf = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = cf
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ce
	eQ = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = eQ
	hw = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hw
	eR = *(*int32)(unsafe.Add(a, _consts[86]))
	if eR != 2 {
		goto aQ
	}
	Fn4273(m, cf)
	a = m.M
	eS = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = ce
	eT = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if eT == eS {
		goto B
	}
	Fn8563(m)
	a = m.M
B:
	m.G0 = C + 32
	cg = 20508628
aP:
	Fn9498(m, b+192, h, cg)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if eU != 1 {
		goto aR
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
aS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
aO:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(aq))) = h
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+28)) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cc)
	goto aS
aQ:
	Fn8670(m, eN, C+8)
	a = m.M
	goto B
aR:
	eV = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eV
	hB = *(*int64)(unsafe.Add(a, uint32(b1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hB
	eW = 0
	hC = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = hC
	eX = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 399
	if eX == 2 {
		a5 = 20508644
		goto aT
	}
	eY = 20508640
	ch = b + 24
	eZ = 0
	e0 = m.G0
	D = e0 - 32
	m.G0 = D
	ci = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = eZ
	cj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = cj
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = ci
	e1 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = e1
	hD = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = hD
	e2 = *(*int32)(unsafe.Add(a, _consts[88]))
	if e2 != 2 {
		goto aU
	}
	Fn4273(m, cj)
	a = m.M
	e3 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = ci
	e4 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if e4 == e3 {
		goto C
	}
	Fn8563(m)
	a = m.M
C:
	m.G0 = D + 32
	a5 = 20508644
aT:
	t = b + 72
	ck = 0
	e5 = m.G0
	l = e5 - 64
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a5
	e6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ck
	cl = Fn1799(m, h, e6, l+8)
	a = m.M
	if cl < ck {
		goto aV
	}
	if cl != 0 {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(l+4)
	Fn9433(m, b+80, 16780778, l+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
d:
	m.G0 = l + 64
	fa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fa != 1 {
		goto aX
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto g
aU:
	Fn8670(m, eY, D+8)
	a = m.M
	goto C
aY:
	Fn8570(m, ar)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(O)))
	if Y < 1073741824 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = O
	goto d
aV:
	ar = Fn4125(m)
	a = m.M
	if ar == 0 {
		goto a0
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	e8 = *(*int32)(unsafe.Add(a, _consts[61]))
	if e8 == 2 {
		goto a1
	}
	Fn8564(m, l+63)
	a = m.M
a1:
	e9 = *(*int32)(unsafe.Add(a, _consts[62]))
	if e7 == e9 {
		goto aY
	}
	Fn8565(m, l+24, ar)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	as = l + 24
	hE = *(*int64)(unsafe.Add(a, uint32(as)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(as)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(as)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = hH
	goto d
a0:
	Fn8566(m, l+24)
	a = m.M
	goto a2
aZ:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = Y + 1
	if Y == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Y
	if Y != 0 {
		goto d
	}
	Fn2144(m, O)
	a = m.M
	goto d
aX:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	Fn9804(m, b+72, b+16, l2, l3)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fb != 1 {
		goto a3
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hP
	dD = 32
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4658))<<(uint(dD)%64) | base.I64_extend_i32_u(b+24)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4631))<<(uint(dD)%64) | base.I64_extend_i32_u(b)
	P = l0 + 8
	cm = 16780715
	a6 = b + 56
	fc = m.G0
	Z = fc - 16
	m.G0 = Z
	if a6&1 == 0 {
		goto a4
	}
	at = Fn12722(m, 8)
	a = m.M
	if at == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cm
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = int32(uint32(a6) >> 1)
	cn = 19578008
	co = at
a6:
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+28)) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = cn
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = co
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(cp)
	m.G0 = Z + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn9035(m, b+24)
	a = m.M
	goto l
a3:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	fe = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if fe != 55 {
		goto a7
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(Q+42))))
	if ff == 1 {
		goto a8
	}
a7:
	fg = 0
	hR = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = hR
	fh = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 399
	if fh == 2 {
		ct = 20508660
		goto a9
	}
	fi = 20508656
	cq = b + 24
	fj = 0
	fk = m.G0
	F = fk - 32
	m.G0 = F
	cr = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = fj
	cs = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = cs
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = cr
	fl = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = fl
	hS = *(*int64)(unsafe.Add(a, uint32(cq)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = hS
	fm = *(*int32)(unsafe.Add(a, _consts[90]))
	if fm != 2 {
		goto ba
	}
	Fn4273(m, cs)
	a = m.M
	fn = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = cr
	fo = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if fo == fn {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = F + 32
	ct = 20508660
a9:
	v = b + 72
	fp = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = 0
	fq = m.G0
	o = fq - 96
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = cu
	cv = Fn1799(m, h, fp, o+44)
	a = m.M
	if cv < cu {
		goto bb
	}
	if cv == 0 {
		goto bc
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)+44))
	Fn9491(m, o, av)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto bd
	}
	a7 = 4
be:
	aw = v + a7
	ax = o + a7
	hT = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(ax)+24))
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = hW
	cx = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= cx {
		goto h
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cy
	if cy != 0 {
		goto h
	}
	Fn2144(m, av)
	a = m.M
h:
	m.G0 = o + 96
	fu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fu == 0 {
		goto bf
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h4
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h3
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h2
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto m
bg:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn8591(m, Z+4, cm, a6)
	a = m.M
	au = Fn12722(m, 12)
	a = m.M
	if au == 0 {
		goto bg
	}
	fd = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = fd
	hQ = *(*int64)(unsafe.Add(a, uint32(Z)+4))
	*(*int64)(unsafe.Add(a, uint32(au))) = hQ
	cn = 19578024
	co = au
	goto a6
bf:
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[48]))
	if fy <= fx {
		goto ao
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < be {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = be + 1
bh:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab != -1 {
		goto bi
	}
	cG = be
	cH = 0
	cI = b4
	cJ = b5
	cK = b6
	cL = b7
	cM = b8
bj:
	bf = cG
	bg = cH
	aE = cI
	aF = cJ
	aG = cK
	aH = cL
	aI = cM
	bh = 0
E:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fB
	h6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h6
	bi = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bi != fC {
		goto F
	}
	aJ = b + 180
	fD = m.G0
	G = fD - 16
	m.G0 = G
	bj = 4
	cN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fE = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cO = cN << 1
	if uint32(bj) < uint32(cO) {
		goto bk
	}
	bk = bj
bl:
	Fn8635(m, G+bj, cN, fE, bk, 4, 72)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if fF != 1 {
		goto bm
	}
	fG = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn8633(m, fG, fH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b)
	R = l0 + 8
	cz = 16846375
	a8 = b + 72
	fv = m.G0
	aa = fv - 16
	m.G0 = aa
	if a8&1 == 0 {
		goto bn
	}
	aA = Fn12722(m, 8)
	a = m.M
	if aA == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cz
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = int32(uint32(a8) >> 1)
	cA = 19578008
	cB = aA
bp:
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+28)) = uint8(cC)
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = cA
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cB
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(cC)
	m.G0 = aa + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto m
ba:
	Fn8670(m, fi, F+8)
	a = m.M
	goto D
bq:
	Fn8570(m, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	*(*int64)(unsafe.Add(a, uint32(v))) = -4294967296
	goto h
bb:
	ay = Fn4125(m)
	a = m.M
	if ay == 0 {
		goto br
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fs = *(*int32)(unsafe.Add(a, _consts[61]))
	if fs == 2 {
		goto bs
	}
	Fn8564(m, o+95)
	a = m.M
bs:
	ft = *(*int32)(unsafe.Add(a, _consts[62]))
	if fr == ft {
		goto bq
	}
	Fn8565(m, o+56, ay)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	az = o + 56
	hX = *(*int64)(unsafe.Add(a, uint32(az)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = h0
	goto h
bd:
	a7 = 8
	goto be
br:
	Fn8566(m, o+56)
	a = m.M
	goto bt
bu:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn8591(m, aa+4, cz, a8)
	a = m.M
	aB = Fn12722(m, 12)
	a = m.M
	if aB == 0 {
		goto bu
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = fw
	h5 = *(*int64)(unsafe.Add(a, uint32(aa)+4))
	*(*int64)(unsafe.Add(a, uint32(aB))) = h5
	cA = 19578024
	cB = aB
	goto bp
bi:
	cE = 1
	cF = 2
	if uint32(ab) < uint32(cF) {
		goto bv
	}
	ac = ab + -2
bw:
	switch ac {
	default:
		bf = ac
		bg = cE
		aE = 4
		aF = aC
		aG = aD
		aH = bc
		aI = ac
		bh = ac
		goto E
	case 1:
		goto bx
	case 2:
		goto by
	}
bv:
	ac = cF
	goto bw
bx:
	cG = aC
	cH = cE
	cI = aD
	cJ = a9
	cK = ba
	cL = bb
	cM = bc
	goto bj
by:
	if ab != 2 {
		bf = aC
		bg = cD
		aE = aD
		aF = a9
		aG = ba
		aH = bb
		aI = bc
		bh = ab
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cD
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto m
F:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	d = fJ + bi*72
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fz
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fA
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = h7
	fK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = fK
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bi + 1
	cP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cP {
		goto G
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cQ
	if cQ != 0 {
		goto G
	}
	Fn2144(m, E)
	a = m.M
G:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto H
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto H
	}
	Fn2144(m, h)
	a = m.M
H:
	cT = b3 + 1
	cU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(ap) < uint32(cU) {
		goto bz
	}
	cV = cU
bA:
	if uint32(cT) < uint32(cV) {
		a4 = a4 + 4
		b3 = cT
		b4 = aE
		b5 = aF
		b6 = aG
		b7 = aH
		b8 = aI
		goto aJ
	}
	goto p
bk:
	bk = cO
	goto bl
bm:
	fI = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bk
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = fI
	m.G0 = G + 16
	goto F
bz:
	cV = ap
	goto bA
an:
	c0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c0 {
		goto c
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = c1
	if c1 != 0 {
		goto c
	}
	Fn2144(m, aK)
	a = m.M
	goto c
Z:
	Fn8670(m, fP, H+8)
	a = m.M
	goto r
I:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gJ
	iD = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = iD
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(dA)
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(dy)
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(dz)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 11
	aU = Fn12722(m, 112)
	a = m.M
	if aU != 0 {
		goto bB
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	r = b + 312
	gu = 20508696
	gv = m.G0
	V = gv - 16
	m.G0 = V
	iu = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = iu
	gw = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(V))) = V + 15
	if gw != 2 {
		goto bD
	}
	dr = 20508708
bE:
	m.G0 = V + 16
	gy = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = 0
	gz = m.G0
	g = gz - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ds
	dt = Fn1799(m, bl, gy, g+44)
	a = m.M
	if dt < ds {
		goto bF
	}
	if dt == 0 {
		goto bG
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, aR)
	a = m.M
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if gA == 0 {
		goto bH
	}
	iv = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = iy
	du = 1
bI:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(du)
	dv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dv {
		goto i
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dw
	if dw != 0 {
		goto i
	}
	Fn2144(m, aR)
	a = m.M
i:
	m.G0 = g + 96
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if gH == 0 {
		goto bJ
	}
	W = b + 320
	goto s
aa:
	gk = 20508680
	gl = m.G0
	T = gl - 16
	m.G0 = T
	is = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = is
	gm = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(T))) = T + 15
	if gm != 2 {
		goto bK
	}
bL:
	m.G0 = T + 16
	gp = 20508696
	gq = m.G0
	U = gq - 16
	m.G0 = U
	it = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = it
	gr = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(U))) = U + 15
	if gr != 2 {
		goto bM
	}
bN:
	m.G0 = U + 16
	dq = 2
	dy = dq
	dz = 1
	dA = dq
	goto I
bO:
	Fn8570(m, aM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(f4)
	dg = 0
	goto ae
ac:
	f3 = 512
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(f3)
	goto f
ab:
	aM = Fn4125(m)
	a = m.M
	if aM == 0 {
		goto bP
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	f0 = *(*int32)(unsafe.Add(a, _consts[61]))
	if f0 == 2 {
		goto bQ
	}
	Fn8564(m, e+95)
	a = m.M
bQ:
	f1 = *(*int32)(unsafe.Add(a, _consts[62]))
	if fZ == f1 {
		goto bO
	}
	Fn8565(m, e+56, aM)
	a = m.M
bR:
	f2 = 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(f2)
	aN = e + 56
	ie = *(*int64)(unsafe.Add(a, uint32(aN)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ii
	goto f
bP:
	Fn8566(m, e+56)
	a = m.M
	goto bR
af:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+233)))
	q = b + 272
	f6 = 20508680
	f7 = m.G0
	S = f7 - 16
	m.G0 = S
	ij = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = ij
	f8 = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(S))) = S + 15
	if f8 != 2 {
		goto bS
	}
	dk = 20508692
bT:
	m.G0 = S + 16
	ga = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = 0
	gb = m.G0
	f = gb - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = dl
	dm = Fn1799(m, bl, ga, f+44)
	a = m.M
	if dm < dl {
		goto bU
	}
	if dm == 0 {
		goto bV
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Fn8690(m, f, aO)
	a = m.M
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if gc == 0 {
		goto bW
	}
	ik = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = il
	im = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = im
	in = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = in
	dn = 1
bX:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < do {
		goto j
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dp
	if dp != 0 {
		goto j
	}
	Fn2144(m, aO)
	a = m.M
j:
	m.G0 = f + 96
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if gj == 0 {
		goto bC
	}
	W = b + 280
	goto s
bS:
	f9 = Fn8648(m, 20508688, S)
	a = m.M
	dk = f9
	goto bT
bY:
	Fn8570(m, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(gi)
	dn = 0
	goto bX
bV:
	gh = 512
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(gh)
	goto j
bU:
	aP = Fn4125(m)
	a = m.M
	if aP == 0 {
		goto bZ
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ge = *(*int32)(unsafe.Add(a, _consts[61]))
	if ge == 2 {
		goto b0
	}
	Fn8564(m, f+95)
	a = m.M
b0:
	gf = *(*int32)(unsafe.Add(a, _consts[62]))
	if gd == gf {
		goto bY
	}
	Fn8565(m, f+56, aP)
	a = m.M
b1:
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(gg)
	aQ = f + 56
	io = *(*int64)(unsafe.Add(a, uint32(aQ)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ir
	goto j
bZ:
	Fn8566(m, f+56)
	a = m.M
	goto b1
bK:
	gn = Fn8648(m, 20508688, T)
	a = m.M
	goto bL
bM:
	gs = Fn8648(m, 20508704, U)
	a = m.M
	goto bN
bD:
	gx = Fn8648(m, 20508704, V)
	a = m.M
	dr = gx
	goto bE
b2:
	Fn8570(m, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(gG)
	du = 0
	goto bI
bG:
	gF = 512
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(gF)
	goto i
bF:
	aS = Fn4125(m)
	a = m.M
	if aS == 0 {
		goto b3
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	gC = *(*int32)(unsafe.Add(a, _consts[61]))
	if gC == 2 {
		goto b4
	}
	Fn8564(m, g+95)
	a = m.M
b4:
	gD = *(*int32)(unsafe.Add(a, _consts[62]))
	if gB == gD {
		goto b2
	}
	Fn8565(m, g+56, aS)
	a = m.M
b5:
	gE = 1
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(gE)
	aT = g + 56
	iz = *(*int64)(unsafe.Add(a, uint32(aT)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(aT)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(aT)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = iC
	goto i
b3:
	Fn8566(m, g+56)
	a = m.M
	goto b5
bJ:
	if dj == 2 {
		goto b6
	}
	dx = dj
b7:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+313)))
	dy = gt
	dz = dx
	dA = gI
	goto I
b6:
	dx = 1
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aU
	goto b
bB:
	*(*int64)(unsafe.Add(a, uint32(aU))) = 4294967297
	base.MemoryCopy(m, aU+8, b+72, int32(104))
	goto b8
ag:
	dB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dB {
		goto J
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dC
	if dC != 0 {
		goto J
	}
	Fn2144(m, aV)
	a = m.M
J:
	goto ah
}
func Fn10008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var dB, dC, b, dD, dE, a4, dF, dG, p, a5, a6, dH, dI, dJ, dK, a7 int32
	var R, d, aO, dL, q, aP, dM, dN, dO, a8, a9, D, dP, ba, bb, dQ int32
	var bc, dR, bd, be, dS, bf, bg, bh, dT, S, bi, bj, bk, ab, ac, ad int32
	var dU, dV, dW, bl, dX, dY, r, bm, bn, dZ, d0, d1, d2, bo, T, aQ int32
	var d3, s, aR, d4, d5, d6, bp, bq, E, d7, br, bs, d8, bt, d9, bu int32
	var bv, ea, bw, bx, by, eb, U, bz, bA, bB, ae, af, ag, ec, ed, ee int32
	var bC, ef, eg, t, bD, bE, eh, ei, ej, ek, bF, V, aS, el, u, aT int32
	var em, en, eo, bG, bH, F, ep, bI, bJ, eq, bK, er, bL, bM, es, bN int32
	var bO, bP, et, W, bQ, bR, bS, ah, ai, aj, v, eu, ev, G, ew, ex int32
	var bT, ey, bU, ez, n, bV, bW, ak, eA, eB, eC, eD, al, aU, eE, eF int32
	var eG, bX, am, eH, eI, eJ, eK, H, bY, bZ, eL, eM, eN, eO, aV, an int32
	var b0, eP, h, eQ, I, ao, b1, ap, eR, eS, b2, aq, eT, eU, eV, eW int32
	var J, b3, b4, eX, eY, eZ, e0, ar, b5, e1, b6, i, e2, aW, b7, b8 int32
	var K, as, b9, at, e3, e4, ca, au, e5, e6, e7, e8, L, cb, cc, e9 int32
	var fa, fb, fc, av, cd, fd, ce, j, fe, aX, cf, cg, N, aw, ch, ax int32
	var aY, ci, cj, ay, w, ff, fg, O, fh, fi, ck, fj, cl, fk, o, cm int32
	var cn, az, fl, fm, fn, fo, aA, aZ, fp, co, cp, X, cq, cr, fq, fr int32
	var c, fs, ft, cs, fu, ct, fv, cu, fw, fx, fy, aB, cv, cw, cx, fz int32
	var fA, fB, fC, cy, cz, fD, fE, fF, fG, cA, cB, fH, fI, aC, fJ, fK int32
	var fL, cC, fM, fN, x, cD, cE, fO, fP, fQ, fR, cF, P, cG, fS, fT int32
	var fU, fV, cH, fW, fX, y, cI, cJ, fY, fZ, f0, f1, cK, k, cL, cM int32
	var f2, f, cN, aD, f3, aE, f4, f5, f6, f7, aF, f8, f9, cO, cP, cQ int32
	var ga, a0, l, gb, cR, gc, g, cS, aG, gd, aH, ge, gf, gg, gh, aI int32
	var gi, gj, cT, cU, cV, gk, gl, aJ, Y, cW, gm, gn, gp, cX, gq, gr int32
	var z, cY, cZ, gs, gt, gu, gv, c0, Z, aa, aK, c1, c2, gw, gx, gy int32
	var c3, gz, gA, A, c4, c5, gB, gC, gD, gE, c6, aL, aM, c7, gF, gG int32
	var gH, c8, gI, gJ, B, c9, da, gK, gL, gM, gN, db, a1, a2, dc, gO int32
	var gP, gQ, dd, gR, gS, C, de, df, gT, gU, gV, gW, dg, Q, dh, di int32
	var gX, dj, e, dk, aN, gY, dl, gZ int32
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL int64
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1 int64
	var dm, dn, do, dp, dq, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int64
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, dr int64
	var it, iu, iv, iw, ix, ds, iy, iz, iA, iB, iC, dt, iD, iE, iF, iG int64
	var iH, iI, du, dv, dw, dx, iJ, iK, iL, iM, a3, dy, dz, dA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dB, dS, dU, ea, ec, es, eu, ff, fq, fJ, fT, gm, gw, gF, gO
	dB = 0
	dC = m.G0
	b = dC - 448
	m.G0 = b
	g0 = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = g0
	dD = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 447
	if dD == 2 {
		a7 = 20509076
		goto R
	}
	dE = 20509072
	a4 = b + 176
	dF = 0
	dG = m.G0
	p = dG - 32
	m.G0 = p
	a5 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dF
	a6 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = a5
	dH = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dH
	g1 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = g1
	dI = *(*int32)(unsafe.Add(a, _consts[96]))
	if dI != 2 {
		goto S
	}
	Fn4273(m, a6)
	a = m.M
	dJ = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = a5
	dK = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if dK == dJ {
		goto q
	}
	Fn8563(m)
	a = m.M
q:
	m.G0 = p + 32
	a7 = 20509076
R:
	R = *(*int32)(unsafe.Add(a, uint32(a7)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	aO = b + 176
	dL = m.G0
	q = dL - 16
	m.G0 = q
	aP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aP == 20193232 {
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aP+84)))
	if dM&536870912 != 0 {
		goto g
	}
	dN = Fn2627(m, aP, 20193232)
	a = m.M
	if dN != 0 {
		goto g
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	ad = -1
r:
	m.G0 = q + 16
	if ad < 0 {
		goto T
	}
	if ad != 0 {
		goto U
	}
	dU = 0
	g2 = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = g2
	dV = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 447
	if dV == 2 {
		bo = 20509140
		goto V
	}
	dW = 20509136
	bl = b + 176
	dX = 0
	dY = m.G0
	r = dY - 32
	m.G0 = r
	bm = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dX
	bn = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = bn
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bm
	dZ = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = dZ
	g3 = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = g3
	d0 = *(*int32)(unsafe.Add(a, _consts[98]))
	if d0 != 2 {
		goto W
	}
	Fn4273(m, bn)
	a = m.M
	d1 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bm
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if d2 == d1 {
		goto s
	}
	Fn8563(m)
	a = m.M
s:
	m.G0 = r + 32
	bo = 20509140
V:
	T = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	aQ = b + 176
	d3 = m.G0
	s = d3 - 16
	m.G0 = s
	aR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aR == 20193232 {
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aR+84)))
	if d4&536870912 != 0 {
		goto h
	}
	d5 = Fn2627(m, aR, 20193232)
	a = m.M
	if d5 != 0 {
		goto h
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	ag = -1
t:
	m.G0 = s + 16
	if ag < 0 {
		goto X
	}
	if ag != 0 {
		goto Y
	}
	ec = 0
	g4 = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = g4
	ed = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 447
	if ed == 2 {
		bF = 20509092
		goto Z
	}
	ee = 20509088
	bC = b + 176
	ef = 0
	eg = m.G0
	t = eg - 32
	m.G0 = t
	bD = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = ef
	bE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = bE
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bD
	eh = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = eh
	g5 = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = g5
	ei = *(*int32)(unsafe.Add(a, _consts[100]))
	if ei != 2 {
		goto aa
	}
	Fn4273(m, bE)
	a = m.M
	ej = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bD
	ek = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ek == ej {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	m.G0 = t + 32
	bF = 20509092
Z:
	V = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	aS = b + 176
	el = m.G0
	u = el - 16
	m.G0 = u
	aT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aT == 20193232 {
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(aT+84)))
	if em&536870912 != 0 {
		goto i
	}
	en = Fn2627(m, aT, 20193232)
	a = m.M
	if en != 0 {
		goto i
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aj = -1
v:
	m.G0 = u + 16
	if aj < 0 {
		goto ab
	}
	if aj != 0 {
		goto ac
	}
	v = b + 176
	eu = 20509096
	ev = m.G0
	G = ev - 16
	m.G0 = G
	g6 = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = g6
	ew = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(G))) = G + 15
	if ew != 2 {
		goto ad
	}
	bT = 20509108
ae:
	m.G0 = G + 16
	ey = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = 0
	ez = m.G0
	n = ez - 64
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bU
	bV = Fn1799(m, d, ey, n+12)
	a = m.M
	if bV < bU {
		goto af
	}
	if bV != 0 {
		goto ag
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bW
	aU = bW
w:
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	m.G0 = n + 64
	eE = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if eE == 0 {
		goto ah
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = he
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 448
	return
S:
	Fn8670(m, dE, p+8)
	a = m.M
	goto q
b:
	fJ = 0
	hZ = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = hZ
	fK = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 447
	if fK == 2 {
		cF = 20505012
		goto ai
	}
	fL = 20505008
	cC = b + 360
	fM = 0
	fN = m.G0
	x = fN - 32
	m.G0 = x
	cD = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = fM
	cE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = cE
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = cD
	fO = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = fO
	h0 = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = h0
	fP = *(*int32)(unsafe.Add(a, _consts[104]))
	if fP != 2 {
		goto aj
	}
	Fn4273(m, cE)
	a = m.M
	fQ = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = cD
	fR = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if fR == fQ {
		goto x
	}
	Fn8563(m)
	a = m.M
x:
	m.G0 = x + 32
	cF = 20505012
ai:
	Fn10097(m, b+176, d, cF)
	a = m.M
	P = b + 184
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if h1 != 1 {
		goto ak
	}
	dm = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dp
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dm
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dn
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = do
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
c:
	Fn2144(m, aC)
	a = m.M
	goto b
y:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn8570(m, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn8570(m, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn8570(m, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ay != 0 {
		goto ao
	}
	w = b + 176
	ff = 20509112
	fg = m.G0
	O = fg - 16
	m.G0 = O
	hD = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = hD
	fh = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint32(O))) = O + 15
	if fh != 2 {
		goto ap
	}
	ck = 20509124
aq:
	m.G0 = O + 16
	fj = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = 0
	fk = m.G0
	o = fk - 64
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cl
	cm = Fn1799(m, d, fj, o+12)
	a = m.M
	if cm < cl {
		goto ar
	}
	if cm != 0 {
		goto as
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cn
	aZ = cn
z:
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	m.G0 = o + 64
	fp = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if fp == 0 {
		goto at
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ci = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ci {
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cj
	if cj == 0 {
		aC = aY
		goto c
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ax = b + 128
	hz = *(*int64)(unsafe.Add(a, uint32(ax)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hC
	goto a
au:
	N = b + 128
	aw = Fn12722(m, 8)
	a = m.M
	if aw != 0 {
		goto av
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	cf = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cf {
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cg
	if cg == 0 {
		aC = aX
		goto c
	}
	goto b
ab:
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = e4 + 88
	au = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = e3
	if au == 0 {
		goto au
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	e6 = *(*int32)(unsafe.Add(a, _consts[61]))
	if e6 == 2 {
		goto aw
	}
	e7 = 0
	e8 = m.G0
	L = e8 - 16
	m.G0 = L
	cb = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = e7
	cc = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = b + 447
	e9 = *(*int32)(unsafe.Add(a, _consts[61]))
	if e9 != 2 {
		goto ax
	}
	Fn4273(m, cc)
	a = m.M
	fa = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = cb
	fb = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if fb == fa {
		goto B
	}
	Fn8563(m)
	a = m.M
B:
	m.G0 = L + 16
aw:
	fc = *(*int32)(unsafe.Add(a, _consts[62]))
	if e5 == fc {
		goto al
	}
	av = b + 128
	cd = 0
	fd = m.G0
	ce = 48
	j = fd - ce
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(cd)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(cd)
	fe = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(fe)
	Fn11411(m, j+36, j+47)
	a = m.M
	hv = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(av))) = hy
	m.G0 = j + ce
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	at = b + 88
	hr = *(*int64)(unsafe.Add(a, uint32(at)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hu
	goto a
ay:
	K = b + 88
	as = Fn12722(m, 8)
	a = m.M
	if as != 0 {
		goto az
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+176))
	b7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b7 {
		goto b
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = b8
	if b8 != 0 {
		goto b
	}
	aC = aW
	goto c
X:
	eR = 0
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = eS + 88
	aq = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = eR
	if aq == 0 {
		goto ay
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eU = *(*int32)(unsafe.Add(a, _consts[61]))
	if eU == 2 {
		goto aA
	}
	eV = 0
	eW = m.G0
	J = eW - 16
	m.G0 = J
	b3 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = eV
	b4 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = b + 447
	eX = *(*int32)(unsafe.Add(a, _consts[61]))
	if eX != 2 {
		goto aB
	}
	Fn4273(m, b4)
	a = m.M
	eY = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = b3
	eZ = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if eZ == eY {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = J + 16
aA:
	e0 = *(*int32)(unsafe.Add(a, _consts[62]))
	if eT == e0 {
		goto am
	}
	ar = b + 88
	b5 = 0
	e1 = m.G0
	b6 = 48
	i = e1 - b6
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(b5)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(b5)
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(e2)
	Fn11411(m, i+36, i+47)
	a = m.M
	hn = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(ar))) = hq
	m.G0 = i + b6
	goto C
T:
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = eG + 88
	am = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = eF
	if am == 0 {
		goto aC
	}
	eH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eI = *(*int32)(unsafe.Add(a, _consts[61]))
	if eI == 2 {
		goto aD
	}
	eJ = 0
	eK = m.G0
	H = eK - 16
	m.G0 = H
	bY = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = eJ
	bZ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = b + 447
	eL = *(*int32)(unsafe.Add(a, _consts[61]))
	if eL != 2 {
		goto aE
	}
	Fn4273(m, bZ)
	a = m.M
	eM = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bY
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if eN == eM {
		goto E
	}
	Fn8563(m)
	a = m.M
E:
	m.G0 = H + 16
aD:
	eO = *(*int32)(unsafe.Add(a, _consts[62]))
	if eH == eO {
		goto an
	}
	aV = 48
	an = b + aV
	b0 = 0
	eP = m.G0
	h = eP - aV
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(b0)
	eQ = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(eQ)
	Fn11411(m, h+36, h+47)
	a = m.M
	hf = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(an))) = hi
	m.G0 = h + aV
aF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ap = b + 48
	hj = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hm
	goto a
g:
	dO = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if dO != 20225472 {
		goto aG
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if a8 != -1 {
		bh = a8
		goto F
	}
aG:
	a9 = Fn2165(m, R)
	a = m.M
	if a9 != -1 {
		bh = a9
		goto F
	}
	D = Fn4125(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(D+4)))
	ba = *(*int32)(unsafe.Add(a, _consts[4]))
	if dP == ba {
		goto aH
	}
	Fn4105(m, D)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	ad = -1
	goto r
F:
	dT = Fn1781(m, d, R, bh, q+12)
	a = m.M
	if dT != -3 {
		goto aI
	}
	ab = 0
	ac = -1
k:
	*(*int32)(unsafe.Add(a, uint32(aO))) = ab
	ad = ac
	goto r
aH:
	bb = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bb != 20193232 {
		goto aJ
	}
	bd = 17036955
	be = ba
aK:
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = D
	dS = Fn4103(m, be, bd, q)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bg
	if bg != 0 {
		goto j
	}
	Fn2144(m, D)
	a = m.M
	goto j
aJ:
	dQ = Fn2627(m, bb, 20193232)
	a = m.M
	if dQ != 0 {
		goto aL
	}
	bc = 17036996
aM:
	dR = *(*int32)(unsafe.Add(a, _consts[4]))
	bd = bc
	be = dR
	goto aK
aL:
	bc = 17036955
	goto aM
aI:
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if S == 0 {
		bi = 0
		ab = bi
		ac = bi
		goto k
	}
	bj = 1
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bk {
		ab = S
		ac = bj
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bk + 1
	ab = S
	ac = bj
	goto k
W:
	Fn8670(m, dW, r+8)
	a = m.M
	goto s
h:
	d6 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if d6 != 20225472 {
		goto aN
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if bp != -1 {
		by = bp
		goto G
	}
aN:
	bq = Fn2165(m, T)
	a = m.M
	if bq != -1 {
		by = bq
		goto G
	}
	E = Fn4125(m)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	if d7 == br {
		goto aO
	}
	Fn4105(m, E)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	ag = -1
	goto t
G:
	eb = Fn1781(m, d, T, by, s+12)
	a = m.M
	if eb != -3 {
		goto aP
	}
	ae = 0
	af = -1
m:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ae
	ag = af
	goto t
aO:
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bs != 20193232 {
		goto aQ
	}
	bu = 17036955
	bv = br
aR:
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = E
	ea = Fn4103(m, bv, bu, s)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto l
	}
	Fn2144(m, E)
	a = m.M
	goto l
aQ:
	d8 = Fn2627(m, bs, 20193232)
	a = m.M
	if d8 != 0 {
		goto aS
	}
	bt = 17036996
aT:
	d9 = *(*int32)(unsafe.Add(a, _consts[4]))
	bu = bt
	bv = d9
	goto aR
aS:
	bt = 17036955
	goto aT
aP:
	U = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if U == 0 {
		bz = 0
		ae = bz
		af = bz
		goto m
	}
	bA = 1
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bB {
		ae = U
		af = bA
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bB + 1
	ae = U
	af = bA
	goto m
aa:
	Fn8670(m, ee, t+8)
	a = m.M
	goto u
i:
	eo = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if eo != 20225472 {
		goto aU
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if bG != -1 {
		bP = bG
		goto H
	}
aU:
	bH = Fn2165(m, V)
	a = m.M
	if bH != -1 {
		bP = bH
		goto H
	}
	F = Fn4125(m)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bI = *(*int32)(unsafe.Add(a, _consts[4]))
	if ep == bI {
		goto aV
	}
	Fn4105(m, F)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
	aj = -1
	goto v
H:
	et = Fn1781(m, d, V, bP, u+12)
	a = m.M
	if et != -3 {
		goto aW
	}
	ah = 0
	ai = -1
o:
	*(*int32)(unsafe.Add(a, uint32(aS))) = ah
	aj = ai
	goto v
aV:
	bJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bJ != 20193232 {
		goto aX
	}
	bL = 17036955
	bM = bI
aY:
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = F
	es = Fn4103(m, bM, bL, u)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto n
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto n
	}
	Fn2144(m, F)
	a = m.M
	goto n
aX:
	eq = Fn2627(m, bJ, 20193232)
	a = m.M
	if eq != 0 {
		goto aZ
	}
	bK = 17036996
a0:
	er = *(*int32)(unsafe.Add(a, _consts[4]))
	bL = bK
	bM = er
	goto aY
aZ:
	bK = 17036955
	goto a0
aW:
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if W == 0 {
		bQ = 0
		ah = bQ
		ai = bQ
		goto o
	}
	bR = 1
	bS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bS {
		ah = W
		ai = bR
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bS + 1
	ah = W
	ai = bR
	goto o
ad:
	ex = Fn8648(m, 20509104, G)
	a = m.M
	bT = ex
	goto ae
I:
	al = n + 24
	g7 = *(*int64)(unsafe.Add(a, uint32(al)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ha
	aU = 1
	goto w
a1:
	Fn8566(m, n+24)
	a = m.M
	goto I
a2:
	Fn8565(m, n+24, ak)
	a = m.M
	goto I
ag:
	eD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = eD
	aU = 0
	goto w
af:
	ak = Fn4125(m)
	a = m.M
	if ak == 0 {
		goto a1
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eB = *(*int32)(unsafe.Add(a, _consts[61]))
	if eB == 2 {
		goto a3
	}
	Fn8564(m, n+63)
	a = m.M
a3:
	eC = *(*int32)(unsafe.Add(a, _consts[62]))
	if eA != eC {
		goto a2
	}
	Fn8570(m, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	I = b + 48
	ao = Fn12722(m, 8)
	a = m.M
	if ao != 0 {
		goto a4
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn11406(m, H+4)
	a = m.M
	goto E
a4:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ao))) = 19765396
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+28)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(b1)
	goto aF
aB:
	Fn11406(m, J+4)
	a = m.M
	goto D
az:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(as))) = 19765396
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+28)) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(b9)
	goto C
ax:
	Fn11406(m, L+4)
	a = m.M
	goto B
av:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aw))) = 19765396
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+28)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ch)
	goto A
at:
	X = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if X == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cq {
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cr
	if cr != 0 {
		goto p
	}
	Fn2144(m, X)
	a = m.M
p:
	if X != 0 {
		goto b
	}
	fq = 0
	fr = m.G0
	c = fr - 96
	m.G0 = c
	hM = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = hM
	fs = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if fs == 2 {
		cs = 20506260
		goto a5
	}
	ft = Fn8648(m, 20506256, c+48)
	a = m.M
	cs = ft
a5:
	fu = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	Fn9349(m, c+48, fu, ct)
	a = m.M
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if fv != 1 {
		goto a6
	}
	hN = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hQ
a7:
	hR = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hU
	cx = 1
a8:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cx)
	m.G0 = c + 96
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if fz == 0 {
		goto a9
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ao:
	co = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < co {
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cp
	if cp == 0 {
		aC = ay
		goto c
	}
	goto b
ap:
	fi = Fn8648(m, 20509120, O)
	a = m.M
	ck = fi
	goto aq
J:
	aA = o + 24
	hE = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = hH
	aZ = 1
	goto z
ba:
	Fn8566(m, o+24)
	a = m.M
	goto J
bb:
	Fn8565(m, o+24, az)
	a = m.M
	goto J
as:
	fo = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = fo
	aZ = 0
	goto z
ar:
	az = Fn4125(m)
	a = m.M
	if az == 0 {
		goto ba
	}
	fl = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fm = *(*int32)(unsafe.Add(a, _consts[61]))
	if fm == 2 {
		goto bc
	}
	Fn8564(m, o+63)
	a = m.M
bc:
	fn = *(*int32)(unsafe.Add(a, _consts[62]))
	if fl != fn {
		goto bb
	}
	Fn8570(m, az)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if cu != 2 {
		aB = cu
		goto K
	}
	if l2 == 0 {
		aB = 2
		goto K
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9349(m, c+8, fw, ct)
	a = m.M
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if fx != 0 {
		goto a7
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	aB = fy
K:
	cv = 0
	if aB&255 == 2 {
		goto bd
	}
	cw = aB
be:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cw)
	cx = cv
	goto a8
bd:
	cw = cv
	goto be
a9:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if fA != 0 {
		goto bf
	}
	fB = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if fB == 3 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 20504184
	Fn9434(m, 20504188, b+176)
	a = m.M
bg:
	fC = 0
	cy = *(*int32)(unsafe.Add(a, _consts[110]))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz + 1
	if cz < fC {
		goto y
	}
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = fD
	fE = *(*int32)(unsafe.Add(a, _consts[110]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fE
	goto a
bf:
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if fF == 3 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 20504192
	Fn9434(m, 20504196, b+176)
	a = m.M
bh:
	fG = 0
	cA = *(*int32)(unsafe.Add(a, _consts[112]))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB + 1
	if cB < fG {
		goto y
	}
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = fH
	fI = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fI
	goto a
aj:
	Fn8670(m, fL, x+8)
	a = m.M
	goto x
ak:
	dq = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dq
	h2 = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h2
	cG = base.I32_wrap_i64(dq)
	if cG == -2 {
		goto bi
	}
	fS = Fn10098(m, b+160, 19589584)
	a = m.M
	if base.I32_extend8_s(fS) < 1 {
		goto bj
	}
bi:
	fT = 0
	h3 = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = h3
	fU = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b + 447
	if fU == 2 {
		cK = 20506260
		goto bk
	}
	fV = 20506256
	cH = b + 400
	fW = 0
	fX = m.G0
	y = fX - 32
	m.G0 = y
	cI = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = fW
	cJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = cJ
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = cI
	fY = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = fY
	h4 = *(*int64)(unsafe.Add(a, uint32(cH)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = h4
	fZ = *(*int32)(unsafe.Add(a, _consts[108]))
	if fZ != 2 {
		goto bl
	}
	Fn4273(m, cJ)
	a = m.M
	f0 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = cI
	f1 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if f1 == f0 {
		goto L
	}
	Fn8563(m)
	a = m.M
L:
	m.G0 = y + 32
	cK = 20506260
bk:
	k = b + 400
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = 0
	f2 = m.G0
	f = f2 - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = cM
	cN = Fn1799(m, d, cL, f+44)
	a = m.M
	if cN < cM {
		goto bm
	}
	if cN == 0 {
		goto bn
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Fn8690(m, f, aD)
	a = m.M
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if f3 == 0 {
		goto bo
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = h8
	cO = 1
bp:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cP {
		goto d
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = cQ
	if cQ != 0 {
		goto d
	}
	Fn2144(m, aD)
	a = m.M
d:
	m.G0 = f + 96
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	if ga != 1 {
		goto bq
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ih
br:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = a3
	dy = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+290)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+298)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+306)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+314)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dA
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dz
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dl = gY
bs:
	if dl < 1 {
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn12726(m, gZ)
	a = m.M
	goto a
bt:
	iJ = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iK
	di = 88
	gX = m.G0
	dj = gX - 16
	m.G0 = dj
	e = Fn12722(m, di)
	a = m.M
	if e != 0 {
		goto bu
	}
	Fn8571(m, 8, di)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn12726(m, cW)
	a = m.M
	goto a
bw:
	gw = 0
	iw = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = iw
	gx = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 447
	if gx == 2 {
		c6 = 20505028
		goto bx
	}
	gy = 20505024
	c3 = b + 360
	gz = 0
	gA = m.G0
	A = gA - 32
	m.G0 = A
	c4 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = gz
	c5 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = c5
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = c4
	gB = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = gB
	ix = *(*int64)(unsafe.Add(a, uint32(c3)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ix
	gC = *(*int32)(unsafe.Add(a, _consts[114]))
	if gC != 2 {
		goto by
	}
	Fn4273(m, c5)
	a = m.M
	gD = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = c4
	gE = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if gE == gD {
		goto M
	}
	Fn8563(m)
	a = m.M
M:
	m.G0 = A + 32
	c6 = 20505028
bx:
	Fn10097(m, b+400, d, c6)
	a = m.M
	ds = *(*int64)(unsafe.Add(a, uint32(b)+416))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+408))
	iy = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if iy != 1 {
		goto bz
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iA
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ds
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
	c7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c7
	if !(aa < c7) {
		Fn12726(m, Z)
		a = m.M
	}
	if 0 < Y {
		goto e
	}
	goto a
bj:
	aK = Fn12723(m, 8)
	a = m.M
	if aK == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 52
	*(*int32)(unsafe.Add(a, uint32(aK))) = 19589600
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578088
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aK
	c2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c2
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(l0))) = c2
	dl = cG
	goto bs
bl:
	Fn8670(m, fV, y+8)
	a = m.M
	goto L
bA:
	Fn8570(m, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(f9)
	cO = 0
	goto bp
bn:
	f8 = 512
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(f8)
	goto d
bm:
	aE = Fn4125(m)
	a = m.M
	if aE == 0 {
		goto bB
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	f5 = *(*int32)(unsafe.Add(a, _consts[61]))
	if f5 == 2 {
		goto bC
	}
	Fn8564(m, f+95)
	a = m.M
bC:
	f6 = *(*int32)(unsafe.Add(a, _consts[62]))
	if f4 == f6 {
		goto bA
	}
	Fn8565(m, f+56, aE)
	a = m.M
bD:
	f7 = 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(f7)
	aF = f + 56
	h9 = *(*int64)(unsafe.Add(a, uint32(aF)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(aF)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ic
	goto d
bB:
	Fn8566(m, f+56)
	a = m.M
	goto bD
bq:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+401)))
	if l2 == 0 {
		aJ = a0
		goto N
	}
	if a0&255 != 2 {
		aJ = a0
		goto N
	}
	l = b + 360
	gb = *(*int32)(unsafe.Add(a, uint32(l2)))
	cR = 0
	gc = m.G0
	g = gc - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = cR
	cS = Fn1799(m, gb, cL, g+44)
	a = m.M
	if cS < cR {
		goto bE
	}
	if cS == 0 {
		goto bF
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, aG)
	a = m.M
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if gd == 0 {
		goto bG
	}
	ii = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = il
	cT = 1
bH:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(cT)
	cU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cU {
		goto f
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cV
	if cV != 0 {
		goto f
	}
	Fn2144(m, aG)
	a = m.M
f:
	m.G0 = g + 96
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if gk != 0 {
		goto br
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+361)))
	aJ = gl
N:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	gm = 0
	ir = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = ir
	gn = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 447
	if gn == 2 {
		c0 = 20505076
		goto bI
	}
	gp = 20505072
	cX = b + 360
	gq = 0
	gr = m.G0
	z = gr - 32
	m.G0 = z
	cY = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = gq
	cZ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = cZ
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = cY
	gs = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = gs
	is = *(*int64)(unsafe.Add(a, uint32(cX)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = is
	gt = *(*int32)(unsafe.Add(a, _consts[116]))
	if gt != 2 {
		goto bJ
	}
	Fn4273(m, cZ)
	a = m.M
	gu = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = cY
	gv = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if gv == gu {
		goto O
	}
	Fn8563(m)
	a = m.M
O:
	m.G0 = z + 32
	c0 = 20505076
bI:
	Fn10097(m, b+400, d, c0)
	a = m.M
	dr = *(*int64)(unsafe.Add(a, uint32(b)+416))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+412))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+408))
	it = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if it != 1 {
		goto bw
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iv
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dr
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if 0 < Y {
		goto e
	}
	goto a
bK:
	Fn8570(m, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(gj)
	cT = 0
	goto bH
bF:
	gi = 512
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(gi)
	goto f
bE:
	aH = Fn4125(m)
	a = m.M
	if aH == 0 {
		goto bL
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gf = *(*int32)(unsafe.Add(a, _consts[61]))
	if gf == 2 {
		goto bM
	}
	Fn8564(m, g+95)
	a = m.M
bM:
	gg = *(*int32)(unsafe.Add(a, _consts[62]))
	if ge == gg {
		goto bK
	}
	Fn8565(m, g+56, aH)
	a = m.M
bN:
	gh = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(gh)
	aI = g + 56
	im = *(*int64)(unsafe.Add(a, uint32(aI)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = im
	in = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = in
	io = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ip
	goto f
bL:
	Fn8566(m, g+56)
	a = m.M
	goto bN
bJ:
	Fn8670(m, gp, z+8)
	a = m.M
	goto O
by:
	Fn8670(m, gy, A+8)
	a = m.M
	goto M
bz:
	gF = 0
	iB = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = iB
	gG = *(*int32)(unsafe.Add(a, _consts[118]))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 447
	if gG == 2 {
		db = 20505044
		goto bO
	}
	gH = 20505040
	c8 = b + 360
	gI = 0
	gJ = m.G0
	B = gJ - 32
	m.G0 = B
	c9 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = gI
	da = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = da
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = c9
	gK = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = gK
	iC = *(*int64)(unsafe.Add(a, uint32(c8)))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = iC
	gL = *(*int32)(unsafe.Add(a, _consts[118]))
	if gL != 2 {
		goto bP
	}
	Fn4273(m, da)
	a = m.M
	gM = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = c9
	gN = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if gN == gM {
		goto P
	}
	Fn8563(m)
	a = m.M
P:
	m.G0 = B + 32
	db = 20505044
bO:
	Fn10097(m, b+400, d, db)
	a = m.M
	dt = *(*int64)(unsafe.Add(a, uint32(b)+416))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+412))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	iD = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if iD != 1 {
		goto bQ
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iF
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a2
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = dc
	if !(aM < dc) {
		Fn12726(m, aL)
		a = m.M
	}
	if !(aa < 1) {
		Fn12726(m, Z)
		a = m.M
	}
	if 0 < Y {
		goto e
	}
	goto a
bP:
	Fn8670(m, gH, B+8)
	a = m.M
	goto P
bQ:
	gO = 0
	iG = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = iG
	gP = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 447
	if gP == 2 {
		dg = 20505060
		goto bR
	}
	gQ = 20505056
	dd = b + 360
	gR = 0
	gS = m.G0
	C = gS - 32
	m.G0 = C
	de = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = gR
	df = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = df
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = de
	gT = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = gT
	iH = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = iH
	gU = *(*int32)(unsafe.Add(a, _consts[120]))
	if gU != 2 {
		goto bS
	}
	Fn4273(m, df)
	a = m.M
	gV = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = de
	gW = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if gW == gV {
		goto Q
	}
	Fn8563(m)
	a = m.M
Q:
	m.G0 = C + 32
	dg = 20505060
bR:
	Fn10097(m, b+400, d, dg)
	a = m.M
	Q = b + 408
	iI = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if iI != 1 {
		goto bt
	}
	du = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dx
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = du
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dv
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dw
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = dh
	if !(a2 < dh) {
		Fn12726(m, a1)
		a = m.M
	}
	if !(aM < 1) {
		Fn12726(m, aL)
		a = m.M
	}
	if !(aa < 1) {
		Fn12726(m, Z)
		a = m.M
	}
	if Y <= 0 {
		goto a
	}
	goto e
bS:
	Fn8670(m, gQ, C+8)
	a = m.M
	goto Q
bT:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = dt
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = a1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a2
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ds
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dr
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = iq
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if aJ&255 == 2 {
		goto bU
	}
	dk = aJ
bV:
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(dk)
	iL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = iM
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 15
	aN = Fn12722(m, 112)
	a = m.M
	if aN != 0 {
		goto bW
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	m.G0 = dj + 16
	goto bT
bU:
	dk = 0
	goto bV
bX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	goto a
bW:
	*(*int64)(unsafe.Add(a, uint32(aN))) = 4294967297
	base.MemoryCopy(m, aN+8, b+176, int32(104))
	goto bX
}
func Fn10195(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bO, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, al, am, bP, cz, cA, cB, an, bQ, cC, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, I, cD, cE, cF, cG int64
	var cH, n, J, j, aE, aF, cI, aG, bR, bS, cJ, cK, cL, cM, cN, cO int64
	var bT, bU, k, f, bV, aH, bW, bX, bY, bZ int64
	var cP, b, b0, K, b1, cQ, c, B, C, b2, v, D, E, h, aI, cR int32
	var aJ, aK, cS, aL, aM, cT, aN, aO, cU, aP, aQ, cV, aR, aS, cW, aT int32
	var aU, cX, aV, aW, cY, aX, aY, cZ, aZ, a0, c0, a1, a2, c1, a3, a4 int32
	var c2, a5, a6, c3, a7, a8, c4, a9, ba, c5, bb, bc, c6, bd, be, c7 int32
	var bf, bg, c8, c9, b3, da, L, bh, b4, bi, N, db, y, bj, b5, dc int32
	var b6, bk, dd, de, df, dg, dh, di, bl, b7, dj, dk, bm, s, d, bn int32
	var l, bo, dl, b8, o, bp, dm, bq, dn, br, do, bs, dp, bt, dq, bu int32
	var dr, bv, ds, bw, dt, bx, du, by, dv, bz, dw, bA, dx, bB, dy, bC int32
	var dz, bD, dA, bE, dB, bF, dC, b9, O, bG, ca, cb, r, cc, t, dD int32
	var P, cd, bH, dE, w, ce, cf, cg, F, G, H, dF, ch, dG, dH, ci int32
	var p, q, cj, Q, R, ck, cl, A, bI, dI, z, dJ, cm, dK, dL, dM int32
	var cn, dN, x, dO, co, bJ, dP, dQ, dR, dS, dT, bK, S, bL, bM, cp int32
	var e, g, i, bN, T, u, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	_, _, _ = c9, dH, dR
	bO = 0
	cP = m.G0
	b = cP - 48
	m.G0 = b
	if l2 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 55834574849
f:
	m.G0 = b + 48
	return
r:
	b0 = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K == 78 {
		u = b0
		goto e
	}
	if K != 45 {
		c = b0
		B = K
		C = 1
		goto j
	}
	b1 = 1
	if l2 != b1 {
		goto s
	}
	ct = 6
	cu = b1
	cv = K
	bY = bO
t:
	cw = ct
	cx = cu
	cy = cv
	bZ = bY
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cx
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cy
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
k:
	ct = 13
	cu = cs
	cv = B
	bY = bX
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = 55834574849
	goto f
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bW
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 55834574849
	goto f
j:
	b2 = B & 255
	if b2 == 48 {
		goto w
	}
	if b2 == 73 {
		u = c
		goto e
	}
	if uint32((B+-49)&255) < 9 {
		goto x
	}
	cs = c
	bX = bO
	goto k
s:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = 1
	B = cQ
	C = 0
	goto j
h:
	if T != l2 {
		goto v
	}
	cq = bN
	cr = -1
	bW = aH
	goto l
x:
	E = c + 1
	if uint32(E) < uint32(l2) {
		goto y
	}
	h = E
z:
	V = base.I64_extend_i32_u(B) & 15
	if uint32(E) < uint32(l2) {
		goto A
	}
	i = h
	f = V
a:
	if C != 0 {
		goto B
	}
	bV = 0 - f
C:
	bN = l1
	T = i
	aH = bV
	goto h
w:
	U = 0
	v = c + 1
	if uint32(l2) <= uint32(v) {
		bN = l1
		T = v
		aH = U
		goto h
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1+v))))
	if D == 46 {
		u = v
		goto e
	}
	if D == 69 {
		u = v
		goto e
	}
	if D == 101 {
		u = v
		goto e
	}
	if uint32((D+-48)&255) < 10 {
		cs = v
		bX = U
		goto k
	}
	bN = D
	T = v
	aH = U
	goto h
y:
	h = l2
	goto z
A:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+E))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[121]))))
	if cR != 0 {
		goto D
	}
	e = E
	g = aI
	k = V
b:
	if g == 46 {
		u = e
		goto e
	}
	if g == 69 {
		u = e
		goto e
	}
	if g == 101 {
		u = e
		goto e
	}
	i = e
	f = k
	goto a
D:
	W = V*10 + base.I64_extend_i32_u(aI)&15
	aJ = c | 2
	if !(uint32(aJ) < uint32(l2)) {
		i = h
		f = W
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aJ))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[121]))))
	if cS != 1 {
		e = aJ
		g = aK
		k = W
		goto b
	}
	X = W*10 + base.I64_extend_i32_u(aK)&15
	aL = c + 3
	if !(uint32(aL) < uint32(l2)) {
		i = h
		f = X
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aL))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[121]))))
	if cT != 1 {
		e = aL
		g = aM
		k = X
		goto b
	}
	Y = X*10 + base.I64_extend_i32_u(aM)&15
	aN = c | 4
	if !(uint32(aN) < uint32(l2)) {
		i = h
		f = Y
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aN))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[121]))))
	if cU != 1 {
		e = aN
		g = aO
		k = Y
		goto b
	}
	Z = Y*10 + base.I64_extend_i32_u(aO)&15
	aP = c + 5
	if !(uint32(aP) < uint32(l2)) {
		i = h
		f = Z
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aP))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[121]))))
	if cV != 1 {
		e = aP
		g = aQ
		k = Z
		goto b
	}
	aa = Z*10 + base.I64_extend_i32_u(aQ)&15
	aR = c | 6
	if !(uint32(aR) < uint32(l2)) {
		i = h
		f = aa
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aR))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[121]))))
	if cW != 1 {
		e = aR
		g = aS
		k = aa
		goto b
	}
	ab = aa*10 + base.I64_extend_i32_u(aS)&15
	aT = c + 7
	if !(uint32(aT) < uint32(l2)) {
		i = h
		f = ab
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aT))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[121]))))
	if cX != 1 {
		e = aT
		g = aU
		k = ab
		goto b
	}
	ac = ab*10 + base.I64_extend_i32_u(aU)&15
	aV = c | 8
	if !(uint32(aV) < uint32(l2)) {
		i = h
		f = ac
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aV))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[121]))))
	if cY != 1 {
		e = aV
		g = aW
		k = ac
		goto b
	}
	ad = ac*10 + base.I64_extend_i32_u(aW)&15
	aX = c + 9
	if !(uint32(aX) < uint32(l2)) {
		i = h
		f = ad
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aX))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[121]))))
	if cZ != 1 {
		e = aX
		g = aY
		k = ad
		goto b
	}
	ae = ad*10 + base.I64_extend_i32_u(aY)&15
	aZ = c | 10
	if !(uint32(aZ) < uint32(l2)) {
		i = h
		f = ae
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aZ))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[121]))))
	if c0 != 1 {
		e = aZ
		g = a0
		k = ae
		goto b
	}
	af = ae*10 + base.I64_extend_i32_u(a0)&15
	a1 = c + 11
	if !(uint32(a1) < uint32(l2)) {
		i = h
		f = af
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a1))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[121]))))
	if c1 != 1 {
		e = a1
		g = a2
		k = af
		goto b
	}
	ag = af*10 + base.I64_extend_i32_u(a2)&15
	a3 = c | 12
	if !(uint32(a3) < uint32(l2)) {
		i = h
		f = ag
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a3))))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+uint32(_consts[121]))))
	if c2 != 1 {
		e = a3
		g = a4
		k = ag
		goto b
	}
	ah = ag*10 + base.I64_extend_i32_u(a4)&15
	a5 = c + 13
	if !(uint32(a5) < uint32(l2)) {
		i = h
		f = ah
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a5))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[121]))))
	if c3 != 1 {
		e = a5
		g = a6
		k = ah
		goto b
	}
	ai = ah*10 + base.I64_extend_i32_u(a6)&15
	a7 = c | 14
	if !(uint32(a7) < uint32(l2)) {
		i = h
		f = ai
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a7))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[121]))))
	if c4 != 1 {
		e = a7
		g = a8
		k = ai
		goto b
	}
	aj = ai*10 + base.I64_extend_i32_u(a8)&15
	a9 = c + 15
	if !(uint32(a9) < uint32(l2)) {
		i = h
		f = aj
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a9))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[121]))))
	if c5 != 1 {
		e = a9
		g = ba
		k = aj
		goto b
	}
	ak = aj*10 + base.I64_extend_i32_u(ba)&15
	bb = c | 16
	if !(uint32(bb) < uint32(l2)) {
		i = h
		f = ak
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bb))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[121]))))
	if c6 != 1 {
		e = bb
		g = bc
		k = ak
		goto b
	}
	al = ak*10 + base.I64_extend_i32_u(bc)&15
	bd = c + 17
	if !(uint32(bd) < uint32(l2)) {
		i = h
		f = al
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bd))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[121]))))
	if c7 != 1 {
		e = bd
		g = be
		k = al
		goto b
	}
	am = al*10 + base.I64_extend_i32_u(be)&15
	bf = c | 18
	if !(uint32(bf) < uint32(l2)) {
		i = h
		f = am
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bf))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[121]))))
	if c8 != 1 {
		e = bf
		g = bg
		k = am
		goto b
	}
	bP = am*10 + base.I64_extend_i32_u(bg)&15
	if bP != 0 {
		goto E
	}
	c9 = 0
	cz = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b))) = cA
F:
	bm = C ^ 1
	s = c
	d = c + 19
G:
	bn = s + 19
	if uint32(bn) < uint32(l2) {
		goto H
	}
	j = 0
c:
	if uint32(l2) < uint32(bn) {
		goto I
	}
	ck = l2
J:
	cl = s + 19
	A = ck
	aE = j
K:
	if 4301 <= uint32(A-bm) {
		aG = aE
		goto i
	}
	bI = A - cl
	if 18 <= uint32(bI) {
		goto L
	}
	aF = *(*int64)(unsafe.Add(a, uint32(bI<<3)+uint32(_consts[124])))
	dI = m.G0
	z = dI - 32
	m.G0 = z
	if uint64(aF) < 4294967296 {
		goto M
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = aF
	Fn11267(m, z+12, cm, dJ, z+24, 2)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(b)))
	if dK == 0 {
		goto N
	}
	Fn12725(m, cm)
	a = m.M
N:
	dL = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dL
	cI = *(*int64)(unsafe.Add(a, uint32(z)+12))
	*(*int64)(unsafe.Add(a, uint32(b))) = cI
O:
	m.G0 = z + 32
	dM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dM == 0 {
		goto P
	}
Q:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cK
	dR = 0
	cL = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b))) = cL
	cM = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	Fn11269(m, b+32, b+16, aE)
	a = m.M
	cN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = cO
	if C != 0 {
		goto R
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	dT = 2 - dS
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(dT)
R:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S != -2 {
		goto S
	}
	bL = bK
	bM = S
	cp = A
	bU = bT
T:
	if bL != 0 {
		cw = bL
		cx = bM
		cy = cp
		bZ = bU
		goto u
	}
	u = bM
	goto e
E:
	b3 = 0
	da = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = da
	cB = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	L = 1
	bh = b3
	an = bP
	b4 = 4
	bi = b3
U:
	if L+-1 != bi {
		bl = b4
		b7 = bi
		goto m
	}
	N = b + 32
	db = m.G0
	y = db - 16
	m.G0 = y
	bj = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	dc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b6 = b5 << 1
	if uint32(bj) < uint32(b6) {
		goto V
	}
	bk = bj
W:
	Fn11364(m, y+bj, b5, dc, bk)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if dd != 1 {
		goto X
	}
	de = *(*int32)(unsafe.Add(a, uint32(y)+8))
	df = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn8633(m, de, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dj
	cC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = cC
	dk = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(dk)
	goto F
m:
	*(*int32)(unsafe.Add(a, uint32(bl+bh))) = base.I32_wrap_i64(an)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	bQ = int64(uint64(an) >> 32)
	if base.B2i32(bQ == 0) == 0 {
		L = L + 1
		bh = bh + 4
		an = bQ
		b4 = bl
		bi = b7
		goto U
	}
	goto Y
Z:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	di = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bl = dh
	b7 = di
	goto m
V:
	bk = b6
	goto W
X:
	dg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = bk
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = dg
	m.G0 = y + 16
	goto Z
S:
	if A == l2 {
		cq = bK
		cr = S
		bW = bT
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = 55834574849
	if S < 1 {
		goto f
	}
	Fn12726(m, bK)
	a = m.M
	goto f
n:
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	if dP != 0 {
		dQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn12726(m, dQ)
		a = m.M
	}
	bL = co
	bM = bJ
	cp = bJ
	bU = bS
	goto T
P:
	dO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(dO)
	goto Q
L:
	dN = m.G0
	x = dN - 32
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 18
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bI
	bR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bR | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bR | base.I64_extend_i32_u(x+12)
	Fn8594(m, 16778292, x+16, 19759904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if C != 0 {
		goto aa
	}
	cn = 4302
ab:
	co = 14
	bJ = cn
	bS = aG
	goto n
o:
	if R == 46 {
		goto p
	}
	if R == 69 {
		goto p
	}
	if R != 101 {
		cl = cj
		A = Q
		aE = J
		goto K
	}
p:
	if 4300 < uint32(Q-bm) {
		aG = J
		goto i
	}
	co = 0
	bJ = Q
	bS = J
	goto n
d:
	cj = s + 19
	Q = p
	R = q
	J = n
	goto o
ac:
	cj = s + 19
	Q = s + 36
	R = bF
	J = I
	goto o
H:
	l = l1 + s
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l+19))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[121]))))
	if dl == 0 {
		p = d
		q = bo
		n = 0
		goto d
	}
	ao = base.I64_extend_i32_u(bo) & 15
	if uint32(d) < uint32(l2) {
		goto ad
	}
	b8 = d
ae:
	o = s - b8
	if o+20 == 0 {
		j = ao
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l+20))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[121]))))
	if dm == 1 {
		goto af
	}
	p = d + 1
	q = bp
	n = ao
	goto d
ad:
	b8 = l2
	goto ae
af:
	ap = ao*10 + base.I64_extend_i32_u(bp)&15
	if o+21 == 0 {
		j = ap
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l+21))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[121]))))
	if dn != 1 {
		p = d + 2
		q = bq
		n = ap
		goto d
	}
	aq = ap*10 + base.I64_extend_i32_u(bq)&15
	if o+22 == 0 {
		j = aq
		goto c
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l+22))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[121]))))
	if do != 1 {
		p = d + 3
		q = br
		n = aq
		goto d
	}
	ar = aq*10 + base.I64_extend_i32_u(br)&15
	if o+23 == 0 {
		j = ar
		goto c
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l+23))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[121]))))
	if dp != 1 {
		p = d + 4
		q = bs
		n = ar
		goto d
	}
	as = ar*10 + base.I64_extend_i32_u(bs)&15
	if o+24 == 0 {
		j = as
		goto c
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l+24))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[121]))))
	if dq != 1 {
		p = d + 5
		q = bt
		n = as
		goto d
	}
	at = as*10 + base.I64_extend_i32_u(bt)&15
	if o+25 == 0 {
		j = at
		goto c
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l+25))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[121]))))
	if dr != 1 {
		p = d + 6
		q = bu
		n = at
		goto d
	}
	au = at*10 + base.I64_extend_i32_u(bu)&15
	if o+26 == 0 {
		j = au
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l+26))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[121]))))
	if ds != 1 {
		p = d + 7
		q = bv
		n = au
		goto d
	}
	av = au*10 + base.I64_extend_i32_u(bv)&15
	if o+27 == 0 {
		j = av
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l+27))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[121]))))
	if dt != 1 {
		p = d + 8
		q = bw
		n = av
		goto d
	}
	aw = av*10 + base.I64_extend_i32_u(bw)&15
	if o+28 == 0 {
		j = aw
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l+28))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[121]))))
	if du != 1 {
		p = d + 9
		q = bx
		n = aw
		goto d
	}
	ax = aw*10 + base.I64_extend_i32_u(bx)&15
	if o+29 == 0 {
		j = ax
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l+29))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[121]))))
	if dv != 1 {
		p = d + 10
		q = by
		n = ax
		goto d
	}
	ay = ax*10 + base.I64_extend_i32_u(by)&15
	if o+30 == 0 {
		j = ay
		goto c
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l+30))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[121]))))
	if dw != 1 {
		p = d + 11
		q = bz
		n = ay
		goto d
	}
	az = ay*10 + base.I64_extend_i32_u(bz)&15
	if o+31 == 0 {
		j = az
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l+31))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[121]))))
	if dx != 1 {
		p = d + 12
		q = bA
		n = az
		goto d
	}
	aA = az*10 + base.I64_extend_i32_u(bA)&15
	if o+32 == 0 {
		j = aA
		goto c
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l+32))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[121]))))
	if dy != 1 {
		p = d + 13
		q = bB
		n = aA
		goto d
	}
	aB = aA*10 + base.I64_extend_i32_u(bB)&15
	if o+33 == 0 {
		j = aB
		goto c
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l+33))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[121]))))
	if dz != 1 {
		p = d + 14
		q = bC
		n = aB
		goto d
	}
	aC = aB*10 + base.I64_extend_i32_u(bC)&15
	if o+34 == 0 {
		j = aC
		goto c
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l+34))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[121]))))
	if dA != 1 {
		p = d + 15
		q = bD
		n = aC
		goto d
	}
	aD = aC*10 + base.I64_extend_i32_u(bD)&15
	if o+35 == 0 {
		j = aD
		goto c
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l+35))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[121]))))
	if dB != 1 {
		p = d + 16
		q = bE
		n = aD
		goto d
	}
	I = aD*10 + base.I64_extend_i32_u(bE)&15
	if o+36 == 0 {
		j = I
		goto c
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l+36))))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[121]))))
	if dC != 1 {
		goto ac
	}
	if uint32(bm|4300) < uint32(s+37) {
		aG = I
		goto i
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1000000000000000000
	bG = b + 32
	ca = 2
	cb = ca + O
	if 536870911 <= uint32(cb) {
		goto ag
	}
	r = O + 3
	cc = r << 2
	t = Fn12727(m, cc, 1)
	a = m.M
	if t == 0 {
		goto ah
	}
	Fn11367(m, t, r, b9, O, b+16, ca)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(t+r<<2+-4)))
	if dD == 0 {
		goto ai
	}
	F = r
	G = r
	H = t
g:
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(bG))) = G
	dF = *(*int32)(unsafe.Add(a, uint32(b)))
	if dF != 0 {
		Fn12726(m, b9)
		a = m.M
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	cD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = cD
	if ch != 0 {
		goto aj
	}
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(dG)
aj:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	dH = 0
	cG = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b))) = cG
	cH = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cH
	Fn11269(m, b, b+32, I*10+base.I64_extend_i32_u(bF)&15)
	a = m.M
	ci = 18
	s = s + ci
	d = d + ci
	goto G
ak:
	Fn8633(m, 4, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn8594(m, 19771872, 73, 19771908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if uint32(int32(uint32(r)>>2)) <= uint32(w) {
		F = w
		G = r
		H = t
		goto g
	}
	if uint32(r) < uint32(w) {
		goto al
	}
	if w != 0 {
		goto am
	}
	Fn12725(m, t)
	a = m.M
	ce = 0
	F = ce
	G = ce
	H = 4
	goto g
ah:
	Fn8633(m, 4, cc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	P = cb << 2
	cd = O + 4
an:
	if P != -4 {
		goto ao
	}
	w = 0
	goto q
ap:
	if uint32(bH) <= uint32(r) {
		w = bH
		goto q
	}
	F = r
	G = r
	H = t
	goto g
ao:
	bH = cd + -1
	dE = *(*int32)(unsafe.Add(a, uint32(t+P)))
	if dE == 0 {
		P = P + -4
		cd = bH
		goto an
	}
	goto ap
am:
	cf = w << 2
	cg = Fn12728(m, t, cf)
	a = m.M
	if cg == 0 {
		goto ak
	}
	F = w
	G = w
	H = cg
	goto g
I:
	ck = bn
	goto J
M:
	Fn11268(m, b, base.I32_wrap_i64(aF))
	a = m.M
	goto O
aa:
	cn = 4301
	goto ab
B:
	bV = f
	goto C
}
func Fn10417(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var eh, b, d, bF, ei, ej, h, ek, bG, el, em, en, bH, bI, eo, ep int32
	var aO, eq, aP, bJ, X, bK, bL, er, es, et, eu, ev, ew, ex, ey, ez int32
	var bM, eA, o, bN, aQ, eB, bO, aR, aS, eC, as, eD, bP, eE, Y, bQ int32
	var bR, Z, at, bS, bT, bU, aT, bV, eF, eG, bW, bX, eH, aa, eI, eJ int32
	var eK, eL, eM, r, au, bY, bZ, b0, b1, e, b2, eN, eO, i, eP, b3 int32
	var eQ, eR, eS, b4, b5, eT, eU, aU, eV, aV, b6, ab, b7, b8, eW, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, b9, e5, p, ca, aW, e6, cb, aX, aY int32
	var e7, av, e8, cc, e9, ac, cd, ce, ad, aw, cf, cg, ch, aZ, ci, fa int32
	var fb, cj, ck, fc, ae, fd, fe, ff, fg, fh, s, ax, cl, cm, cn, co int32
	var fi, B, fj, fk, fl, cp, C, cq, fm, fn, fo, fp, cr, fq, D, cs int32
	var fr, ct, cu, cv, cw, fs, E, ft, fu, fv, cx, F, cy, fw, fx, fy int32
	var fz, cz, fA, G, cA, fB, cB, cC, cD, cE, fC, fD, j, fE, cF, fF int32
	var fG, fH, cG, cH, fI, fJ, a0, fK, a1, cI, af, cJ, cK, fL, fM, fN int32
	var fO, fP, fQ, fR, fS, fT, H, fU, fV, fW, cL, I, fX, fY, cM, a2 int32
	var ay, a3, a4, cN, cO, cP, a5, cQ, fZ, cR, a6, a7, f0, f1, cS, J int32
	var f2, f3, cT, az, ag, f4, f5, f6, cU, K, f7, f8, cV, a8, aA, a9 int32
	var ba, cW, cX, cY, bb, cZ, f9, c0, bc, bd, ga, gb, c1, L, gc, gd int32
	var c2, aB, ah, ge, gf, k, gg, c3, gh, gi, gj, c4, c5, gk, gl, be int32
	var gm, bf, c6, ai, c7, c8, gn, gp, gq, gr, gs, gt, gu, gv, gw, l int32
	var gx, c9, gy, gz, gA, da, db, gB, gC, bg, gD, bh, dc, aj, dd, de int32
	var gE, gF, gG, gH, gI, gJ, gK, gL, gM, df, gN, t, dg, gO, bi, aC int32
	var gP, gQ, gR, aD, gS, dh, gT, bj, aE, gU, gV, gW, di, dj, gX, u int32
	var dk, dl, dm, dn, do, ak, v, gY, aF, bk, w, gZ, aG, bl, aH, g0 int32
	var g1, dp, c, dq, dr, g2, g3, bm, g4, g5, g6, ds, N, g7, g8, dt int32
	var bn, aI, bo, bp, du, dv, dw, bq, dx, g9, dy, br, bs, ha, hb, dz int32
	var O, hc, hd, dA, aJ, al, he, hf, x, dB, dC, hg, dD, hh, g, dE int32
	var dF, aK, P, hi, aL, dG, hj, am, hk, hl, dH, hm, an, dI, ao, y int32
	var dJ, bt, hn, ho, bu, dK, hp, aM, hq, q, ap, bv, hr, dL, bw, dM int32
	var dN, hs, aq, f, n, dO, ht, hu, dP, dQ, dR, dS, dT, aN, hv, dU int32
	var dV, bx, z, by, hw, ar, dW, hx, dX, hy, dY, dZ, hz, A, d0, d1 int32
	var d2, d3, hA, Q, hB, R, hC, S, hD, T, hE, U, hF, V, hG, W int32
	var bz, d4, hH, hI, hJ, d5, d6 int32
	var bA, d7, bB, d8, hK, hL, hM, hN, bC, d9, bD, ea, bE, eb, hO, hP int64
	var hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int64
	var h6, h7, h8, ec, ed, ee, ef, eg, h9, ia, ib, ic, id, ie, ig, ih int64
	var ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix int64
	var iy, iz, iA int64
	eh = m.G0
	b = eh - 208
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bF + 1
ag:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if ei == 3 {
		goto ah
	}
	ej = m.G0
	h = ej - 16
	m.G0 = h
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bG)
	if ek != bG {
		goto r
	}
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = el
	en = Fn4272(m)
	a = m.M
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bI)
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(bH)
	if bH == bI {
		goto ai
	}
	Fn4273(m, en)
	a = m.M
	eo = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = em
	ep = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ep == eo {
		goto r
	}
	Fn8563(m)
	a = m.M
r:
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bA == 0 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = bA
	aO = *(*int32)(unsafe.Add(a, _consts[127]))
	if 2 < uint32(aO) {
		goto ak
	}
	eq = Fn11390(m, aO)
	a = m.M
	X = eq
al:
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bK + -1
	d7 = *(*int64)(unsafe.Add(a, uint32(X)+8))
	if bK != 1 {
		goto am
	}
	Fn11391(m, X)
	a = m.M
am:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = d7
	if bA == d7 {
		goto an
	}
aj:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bL)
	er = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = bL
	es = Fn4272(m)
	a = m.M
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if et == 3 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1
	Fn11404(m, l1+28, h+8)
	a = m.M
ao:
	Fn4273(m, es)
	a = m.M
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = er
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ev == eu {
		goto ap
	}
	Fn8563(m)
	a = m.M
ap:
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ew != 1 {
		goto s
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ex != 0 {
		goto s
	}
	m.G0 = h + 16
	bM = l1 + 24
aq:
	eA = *(*int32)(unsafe.Add(a, uint32(bM)))
	o = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bN {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bN + 1
ar:
	aQ = 0
	if o == aQ {
		r = aQ
		goto c
	}
	if d == 0 {
		r = aQ
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(eB+84)))
	if bO&67108864 == 0 {
		goto as
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	eC = Fn3721(m, aS, 2)
	a = m.M
	if eC == aR {
		goto at
	}
	as = aS + 88
	eD = *(*int32)(unsafe.Add(a, uint32(as)))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = bP
	eE = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = Fn3052(m, 16924155)
	a = m.M
	if Y == bP {
		goto g
	}
	Fn4107(m, aS, eE, Y)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bR
	if bR != 0 {
		goto g
	}
	Fn2144(m, Y)
	a = m.M
g:
	Z = 0
	Fn4119(m, 16924106, Z)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = eD
	if at == Z {
		r = Z
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bS {
		r = Z
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = bT
	if bT != 0 {
		r = Z
		goto c
	}
	Fn2144(m, at)
	a = m.M
	au = 0
h:
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bZ
	if bZ != 0 {
		goto t
	}
	Fn2144(m, o)
	a = m.M
t:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto u
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b1
	if b1 != 0 {
		goto u
	}
	Fn2144(m, d)
	a = m.M
u:
	if au != 0 {
		goto au
	}
	e = *(*int32)(unsafe.Add(a, _consts[128]))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b2 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b2 + 1
av:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if eN == 3 {
		goto aw
	}
	eO = m.G0
	i = eO - 16
	m.G0 = i
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(b3)
	if eP != b3 {
		goto v
	}
	eQ = 0
	eR = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = eQ
	eS = Fn4272(m)
	a = m.M
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(b5)
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(b4)
	if b4 == b5 {
		goto ax
	}
	Fn4273(m, eS)
	a = m.M
	eT = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = eR
	eU = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if eU == eT {
		goto v
	}
	Fn8563(m)
	a = m.M
v:
	bB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bB == 0 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = bB
	aU = *(*int32)(unsafe.Add(a, _consts[127]))
	if 2 < uint32(aU) {
		goto az
	}
	eV = Fn11390(m, aU)
	a = m.M
	ab = eV
aA:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = b7 + -1
	d8 = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if b7 != 1 {
		goto aB
	}
	Fn11391(m, ab)
	a = m.M
aB:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = d8
	if bB == d8 {
		goto aC
	}
ay:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(b8)
	eW = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = b8
	eX = Fn4272(m)
	a = m.M
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if eY == 3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1
	Fn11404(m, l1+28, i+8)
	a = m.M
aD:
	Fn4273(m, eX)
	a = m.M
	eZ = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = eW
	e0 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if e0 == eZ {
		goto aE
	}
	Fn8563(m)
	a = m.M
aE:
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e1 != 1 {
		goto w
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e2 != 0 {
		goto w
	}
	m.G0 = i + 16
	b9 = l1 + 24
aF:
	e5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	p = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ca {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ca + 1
aG:
	aW = 0
	if p == aW {
		s = aW
		goto d
	}
	if e == 0 {
		s = aW
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cb = *(*int32)(unsafe.Add(a, uint32(e6+84)))
	if cb&67108864 == 0 {
		goto aH
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	e7 = Fn3721(m, aY, 2)
	a = m.M
	if e7 == aX {
		goto aI
	}
	av = aY + 88
	e8 = *(*int32)(unsafe.Add(a, uint32(av)))
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = cc
	e9 = *(*int32)(unsafe.Add(a, _consts[8]))
	ac = Fn3052(m, 16924155)
	a = m.M
	if ac == cc {
		goto i
	}
	Fn4107(m, aY, e9, ac)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cd {
		goto i
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ce
	if ce != 0 {
		goto i
	}
	Fn2144(m, ac)
	a = m.M
i:
	ad = 0
	Fn4119(m, 16924106, ad)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = e8
	if aw == ad {
		s = ad
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cf {
		s = ad
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cg
	if cg != 0 {
		s = ad
		goto d
	}
	Fn2144(m, aw)
	a = m.M
	ax = 0
j:
	cl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cl {
		goto x
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cm
	if cm != 0 {
		goto x
	}
	Fn2144(m, p)
	a = m.M
x:
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	if co != 0 {
		goto y
	}
	Fn2144(m, e)
	a = m.M
y:
	if ax != 0 {
		goto aJ
	}
	fi = m.G0
	B = fi - 48
	m.G0 = B
	fj = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if fj == 3 {
		cp = 20513072
		goto aK
	}
	Fn8579(m, B+8)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if fk != 0 {
		goto aL
	}
	fl = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cp = fl
aK:
	C = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cq + 1
aM:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if fm == 3 {
		goto aN
	}
	fn = Fn8991(m, l1)
	a = m.M
	cr = fn
aO:
	fq = *(*int32)(unsafe.Add(a, uint32(cr)))
	D = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cs {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cs + 1
aP:
	fr = Fn4118(m, D, C)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ct {
		goto z
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cu
	if cu != 0 {
		goto z
	}
	Fn2144(m, D)
	a = m.M
z:
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cv {
		goto A
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cw
	if cw != 0 {
		goto A
	}
	Fn2144(m, C)
	a = m.M
A:
	m.G0 = B + 48
	if fr != 0 {
		goto aQ
	}
	fs = m.G0
	E = fs - 48
	m.G0 = E
	ft = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if ft == 3 {
		cx = 20514416
		goto aR
	}
	Fn8583(m, E+8)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if fu != 0 {
		goto aS
	}
	fv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cx = fv
aR:
	F = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cy {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cy + 1
aT:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if fw == 3 {
		goto aU
	}
	fx = Fn8991(m, l1)
	a = m.M
	cz = fx
aV:
	fA = *(*int32)(unsafe.Add(a, uint32(cz)))
	G = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cA + 1
aW:
	fB = Fn4118(m, G, F)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cB {
		goto B
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cC
	if cC != 0 {
		goto B
	}
	Fn2144(m, G)
	a = m.M
B:
	cD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cD {
		goto C
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cE
	if cE != 0 {
		goto C
	}
	Fn2144(m, F)
	a = m.M
C:
	m.G0 = E + 48
	if fB != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hK = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hN
a:
	m.G0 = b + 208
	return
b:
	hG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hG == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bz == 0 {
		goto aY
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if d4 == 0 {
		goto aZ
	}
	m.T0[d4].(func(*base.Module, int32))(m, bz)
	a = m.M
aZ:
	hH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if hH == 0 {
		goto a
	}
	Fn12726(m, bz)
	a = m.M
	goto a
a0:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn8594(m, 19765812, 145, 19619256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn8571(m, 8, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	hF = m.G0
	V = hF - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(V))) = 19580067
	Fn11408(m, b+120)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(V)
	Fn8594(m, 16963262, V+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	hE = m.G0
	U = hE - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(U))) = 19580067
	Fn11408(m, b+120)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(U)
	Fn8594(m, 16963262, U+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn8571(m, 1, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn8571(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	hD = m.G0
	T = hD - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(T))) = 19580001
	Fn11408(m, b+120)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(T)
	Fn8594(m, 16963262, T+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	hC = m.G0
	S = hC - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(S))) = 19580001
	Fn11408(m, b+120)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(S)
	Fn8594(m, 16963262, S+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	hB = m.G0
	R = hB - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(R))) = 19580037
	Fn11408(m, b+120)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(R)
	Fn8594(m, 16963262, R+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	hA = m.G0
	Q = hA - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(Q))) = 19580037
	Fn11408(m, b+120)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(Q)
	Fn8594(m, 16963262, Q+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ey != 1 {
		goto H
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ez != 0 {
		goto H
	}
	bM = l1 + 24
	goto aq
s:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn11405(m, h, h+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn10203(m, h+8, 17063712, 20103702, 20103736)
	a = m.M
	goto I
ak:
	aP = aO + -8
	bJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bJ + 1
	if bJ <= -1 {
		goto I
	}
	X = aP
	goto al
c:
	au = r
	goto h
as:
	bX = *(*int32)(unsafe.Add(a, uint32(o+4)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bX+87))))
	if eH&64 != 0 {
		goto bf
	}
	aa = o
bg:
	eI = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+84)))
	if -1 < eJ {
		goto e
	}
	if -1 < bO {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aa+84)))
	if eK&1073741824 == 0 {
		goto e
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if eL&64 == 0 {
		goto e
	}
	eM = Fn2627(m, aa, d)
	a = m.M
	au = eM
	goto h
at:
	bU = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bU < 1 {
		r = aR
		goto c
	}
	aT = d + 16
	bV = bU
bh:
	eF = *(*int32)(unsafe.Add(a, uint32(aT)))
	eG = Fn4118(m, o, eF)
	a = m.M
	if eG != 0 {
		goto bi
	}
	bW = bV + -1
	if bW == 0 {
		r = aR
		goto c
	}
	aT = aT + 4
	bV = bW
	goto bh
bi:
	au = 1
	goto h
e:
	r = base.B2i32(aa == d)
	goto c
bf:
	aa = bX
	goto bg
bj:
	bx = b + 112
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = 0
	hw = m.G0
	ar = hw - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = by
	dW = Fn3114(m, z, ar+12)
	a = m.M
	if dW == by {
		goto bk
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = hx
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = dW
	dX = by
bl:
	*(*int32)(unsafe.Add(a, uint32(bx))) = dX
	m.G0 = ar + 16
	hy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hy != 1 {
		goto bm
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dY {
		goto b
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dZ
	if dZ != 0 {
		goto b
	}
	Fn2144(m, z)
	a = m.M
	goto b
J:
	aK = *(*int32)(unsafe.Add(a, uint32(bm)))
	P = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	if P != 0 {
		goto bn
	}
	bt = 8
K:
	hn = 0
	ho = *(*int32)(unsafe.Add(a, _consts[48]))
	if ho <= hn {
		goto a1
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aK)+48))
	dK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dK {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dK + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+52)))
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(hp)
	aM = b + 112
	hq = m.G0
	q = hq - 48
	m.G0 = q
	ap = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if 29826162 <= uint32(ap) {
		goto bp
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ap != 0 {
		goto bq
	}
	dR = 0
	dS = 8
br:
	if hr == 0 {
		goto bs
	}
	Fn12725(m, bv)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dR
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dT
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	hv = *(*int32)(unsafe.Add(a, _consts[48]))
	if dT < hv {
		goto bt
	}
	Fn8601(m, aN)
	a = m.M
k:
	m.G0 = q + 48
	goto b
L:
	dD = 72
	hh = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn9666(m, b+dD, hh+40)
	a = m.M
	g = Fn12723(m, dD)
	a = m.M
	if g == 0 {
		goto a3
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	dF = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = h8
	ec = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ec
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = dF
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
M:
	g4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	g5 = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if g5 == 3 {
		dt = 20513488
		goto bv
	}
	g6 = m.G0
	ds = 16
	N = g6 - ds
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 19604624
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	Fn8573(m, b+112, 20513448, 4625, 19580067, 15, N+4)
	a = m.M
	m.G0 = N + ds
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if g7 != 0 {
		goto a5
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dt = g8
bv:
	bn = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dt)))
	if bn == aI {
		goto J
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn+172)))
	if bo != 0 {
		goto bw
	}
	bp = bn
bx:
	if bp != aI {
		goto by
	}
	bs = 1
N:
	if bs != 0 {
		goto J
	}
	ha = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if ha == 3 {
		dA = 20513488
		goto bz
	}
	hb = m.G0
	dz = 16
	O = hb - dz
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 19604624
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0
	Fn8573(m, b+112, 20513448, 4625, 19580067, 15, O+4)
	a = m.M
	m.G0 = O + dz
	hc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hc != 0 {
		goto a4
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dA = hd
bz:
	aJ = *(*int32)(unsafe.Add(a, uint32(dA)))
	al = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= al {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = al + 1
	if al == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = al
	if al != 0 {
		goto l
	}
	Fn2144(m, aJ)
	a = m.M
l:
	he = *(*int32)(unsafe.Add(a, uint32(H)))
	hf = m.G0
	x = hf - 48
	m.G0 = x
	dB = Fn2152(m, he)
	a = m.M
	if dB != 0 {
		goto bA
	}
	Fn8616(m, x+16)
	a = m.M
	h0 = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h3
	dC = 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b))) = dC
	m.G0 = x + 48
	hg = *(*int32)(unsafe.Add(a, uint32(b)))
	if hg == 0 {
		goto bj
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
bC:
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g2 != 1 {
		goto D
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g3 != 0 {
		goto D
	}
	bm = l1 + 24
	goto M
O:
	do = 1
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	v = *(*int32)(unsafe.Add(a, uint32(ak+44)))
	if v == 0 {
		bk = do
		goto P
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ak+40)))
	aF = Fn12723(m, v)
	a = m.M
	if aF == 0 {
		goto a9
	}
	if v == 0 {
		bk = aF
		goto P
	}
	base.MemoryCopy(m, aF, gY, v)
	bk = aF
P:
	w = *(*int32)(unsafe.Add(a, uint32(ak+56)))
	if w == 0 {
		bl = do
		goto Q
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	aG = Fn12723(m, w)
	a = m.M
	if aG == 0 {
		goto a8
	}
	if w == 0 {
		bl = aG
		goto Q
	}
	base.MemoryCopy(m, aG, gZ, w)
	bl = aG
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(ak)+60))
	if aH == 0 {
		goto R
	}
	g0 = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[48]))
	if g1 <= g0 {
		goto a7
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dp {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dp + 1
R:
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto a6
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dq {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dq + 1
bD:
	dr = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dr
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483588
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
bE:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	gS = Fn3114(m, t, b)
	a = m.M
	if gS != 0 {
		goto bF
	}
	dh = b + 120
	gT = m.G0
	bj = gT - 16
	m.G0 = bj
	aE = Fn4125(m)
	a = m.M
	if aE == 0 {
		goto bG
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gV = *(*int32)(unsafe.Add(a, _consts[61]))
	if gV == 2 {
		goto bH
	}
	Fn8564(m, bj+15)
	a = m.M
bH:
	gW = *(*int32)(unsafe.Add(a, _consts[62]))
	if gU == gW {
		goto bI
	}
	Fn8565(m, dh, aE)
	a = m.M
bJ:
	m.G0 = bj + 16
	hS = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < di {
		goto b
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dj
	if dj != 0 {
		goto b
	}
	Fn2144(m, t)
	a = m.M
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
aJ:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if gv == 3 {
		goto bK
	}
	gw = m.G0
	l = gw - 16
	m.G0 = l
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c9)
	if gx != c9 {
		goto S
	}
	gy = 0
	gz = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = gy
	gA = Fn4272(m)
	a = m.M
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	db = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(db)
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(da)
	if da == db {
		goto bL
	}
	Fn4273(m, gA)
	a = m.M
	gB = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = gz
	gC = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if gC == gB {
		goto S
	}
	Fn8563(m)
	a = m.M
S:
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bE == 0 {
		goto bM
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = bE
	bg = *(*int32)(unsafe.Add(a, _consts[127]))
	if 2 < uint32(bg) {
		goto bN
	}
	gD = Fn11390(m, bg)
	a = m.M
	aj = gD
bO:
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = dd + -1
	eb = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if dd != 1 {
		goto bP
	}
	Fn11391(m, aj)
	a = m.M
bP:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = eb
	if bE == eb {
		goto bQ
	}
bM:
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(de)
	gE = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = de
	gF = Fn4272(m)
	a = m.M
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if gG == 3 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l1
	Fn11404(m, l1+28, l+8)
	a = m.M
bR:
	Fn4273(m, gF)
	a = m.M
	gH = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = gE
	gI = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if gI == gH {
		goto bS
	}
	Fn8563(m)
	a = m.M
bS:
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gJ != 1 {
		goto T
	}
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gK != 0 {
		goto T
	}
	m.G0 = l + 16
	df = l1 + 24
bT:
	gN = *(*int32)(unsafe.Add(a, uint32(df)))
	t = Fn2152(m, gN)
	a = m.M
	if t != 0 {
		goto bE
	}
	dg = b + 176
	gO = m.G0
	bi = gO - 16
	m.G0 = bi
	aC = Fn4125(m)
	a = m.M
	if aC == 0 {
		goto bU
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gQ = *(*int32)(unsafe.Add(a, _consts[61]))
	if gQ == 2 {
		goto bV
	}
	Fn8564(m, bi+15)
	a = m.M
bV:
	gR = *(*int32)(unsafe.Add(a, _consts[62]))
	if gP == gR {
		goto bW
	}
	Fn8565(m, dg, aC)
	a = m.M
bX:
	m.G0 = bi + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aD = b + 176
	hO = *(*int64)(unsafe.Add(a, uint32(aD)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hR
	goto b
au:
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if fC == 3 {
		goto bY
	}
	fD = m.G0
	j = fD - 16
	m.G0 = j
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cF = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cF)
	if fE != cF {
		goto U
	}
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = fF
	fH = Fn4272(m)
	a = m.M
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cH = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(cG)
	if cG == cH {
		goto bZ
	}
	Fn4273(m, fH)
	a = m.M
	fI = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = fG
	fJ = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if fJ == fI {
		goto U
	}
	Fn8563(m)
	a = m.M
U:
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bC == 0 {
		goto b0
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = bC
	a0 = *(*int32)(unsafe.Add(a, _consts[127]))
	if 2 < uint32(a0) {
		goto b1
	}
	fK = Fn11390(m, a0)
	a = m.M
	af = fK
b2:
	cJ = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = cJ + -1
	d9 = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if cJ != 1 {
		goto b3
	}
	Fn11391(m, af)
	a = m.M
b3:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = d9
	if bC == d9 {
		goto b4
	}
b0:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cK)
	fL = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cK
	fM = Fn4272(m)
	a = m.M
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if fN == 3 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l1
	Fn11404(m, l1+28, j+8)
	a = m.M
b5:
	Fn4273(m, fM)
	a = m.M
	fO = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = fL
	fP = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if fP == fO {
		goto b6
	}
	Fn8563(m)
	a = m.M
b6:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fQ != 1 {
		goto V
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fR != 0 {
		goto V
	}
	m.G0 = j + 16
	H = l1 + 24
b7:
	fU = *(*int32)(unsafe.Add(a, uint32(H)))
	fV = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if fV == 3 {
		cM = 20514864
		goto b8
	}
	fW = m.G0
	cL = 16
	I = fW - cL
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 19606780
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	Fn8573(m, b+112, 20514824, 4603, 19580037, 19, I+4)
	a = m.M
	m.G0 = I + cL
	fX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fX != 0 {
		goto be
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cM = fY
b8:
	a2 = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cM)))
	if a2 == ay {
		goto O
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+172)))
	if a3 != 0 {
		goto b9
	}
	a4 = a2
ca:
	if a4 != ay {
		goto cb
	}
	a7 = 1
W:
	if a7 != 0 {
		goto O
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if f0 == 3 {
		cT = 20514864
		goto cc
	}
	f1 = m.G0
	cS = 16
	J = f1 - cS
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 19606780
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	Fn8573(m, b+112, 20514824, 4603, 19580037, 19, J+4)
	a = m.M
	m.G0 = J + cS
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f2 != 0 {
		goto bd
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cT = f3
cc:
	az = *(*int32)(unsafe.Add(a, uint32(cT)))
	ag = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741824 <= ag {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ag + 1
	if ag == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ag
	if ag != 0 {
		goto m
	}
	Fn2144(m, az)
	a = m.M
m:
	f4 = *(*int32)(unsafe.Add(a, uint32(H)))
	f5 = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if f5 == 3 {
		cV = 20513536
		goto cd
	}
	f6 = m.G0
	cU = 16
	K = f6 - cU
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 19602100
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	Fn8573(m, b+112, 20513496, 4604, 19580001, 18, K+4)
	a = m.M
	m.G0 = K + cU
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if f7 != 0 {
		goto bb
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cV = f8
cd:
	a8 = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cV)))
	if a8 == aA {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+172)))
	if a9 != 0 {
		goto ce
	}
	ba = a8
cf:
	if ba != aA {
		goto cg
	}
	bd = 1
X:
	if bd != 0 {
		goto L
	}
	ga = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if ga == 3 {
		c2 = 20513536
		goto ch
	}
	gb = m.G0
	c1 = 16
	L = gb - c1
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 19602100
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
	Fn8573(m, b+112, 20513496, 4604, 19580001, 18, L+4)
	a = m.M
	m.G0 = L + c1
	gc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gc != 0 {
		goto ba
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c2 = gd
ch:
	aB = *(*int32)(unsafe.Add(a, uint32(c2)))
	ah = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741824 <= ah {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ah + 1
	if ah == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ah
	if ah != 0 {
		goto n
	}
	Fn2144(m, aB)
	a = m.M
n:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if ge == 3 {
		goto bC
	}
	gf = m.G0
	k = gf - 16
	m.G0 = k
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c3)
	if gg != c3 {
		goto Y
	}
	gh = 0
	gi = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = gh
	gj = Fn4272(m)
	a = m.M
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(c4)
	if c4 == c5 {
		goto ci
	}
	Fn4273(m, gj)
	a = m.M
	gk = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = gi
	gl = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if gl == gk {
		goto Y
	}
	Fn8563(m)
	a = m.M
Y:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bD == 0 {
		goto cj
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = bD
	be = *(*int32)(unsafe.Add(a, _consts[127]))
	if 2 < uint32(be) {
		goto ck
	}
	gm = Fn11390(m, be)
	a = m.M
	ai = gm
cl:
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = c7 + -1
	ea = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if c7 != 1 {
		goto cm
	}
	Fn11391(m, ai)
	a = m.M
cm:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ea
	if bD == ea {
		goto cn
	}
cj:
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c8)
	gn = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = c8
	gp = Fn4272(m)
	a = m.M
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if gq == 3 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l1
	Fn11404(m, l1+28, k+8)
	a = m.M
co:
	Fn4273(m, gp)
	a = m.M
	gr = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = gn
	gs = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if gs == gr {
		goto cp
	}
	Fn8563(m)
	a = m.M
cp:
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gt != 1 {
		goto Z
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gu != 0 {
		goto Z
	}
	m.G0 = k + 16
	bm = l1 + 24
	goto M
aw:
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e3 != 1 {
		goto G
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e4 != 0 {
		goto G
	}
	b9 = l1 + 24
	goto aF
w:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn11405(m, i, i+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn10203(m, i+8, 17063712, 20103702, 20103736)
	a = m.M
	goto aa
az:
	aV = aU + -8
	b6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = b6 + 1
	if b6 <= -1 {
		goto aa
	}
	ab = aV
	goto aA
d:
	ax = s
	goto j
aH:
	ck = *(*int32)(unsafe.Add(a, uint32(p+4)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(ck+87))))
	if fc&64 != 0 {
		goto cq
	}
	ae = p
cr:
	fd = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd+84)))
	if -1 < fe {
		goto f
	}
	if -1 < cb {
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ae+84)))
	if ff&1073741824 == 0 {
		goto f
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if fg&64 == 0 {
		goto f
	}
	fh = Fn2627(m, ae, e)
	a = m.M
	ax = fh
	goto j
aI:
	ch = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ch < 1 {
		s = aX
		goto d
	}
	aZ = e + 16
	ci = ch
cs:
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fb = Fn4118(m, p, fa)
	a = m.M
	if fb != 0 {
		goto ct
	}
	cj = ci + -1
	if cj == 0 {
		s = aX
		goto d
	}
	aZ = aZ + 4
	ci = cj
	goto cs
ct:
	ax = 1
	goto j
f:
	s = base.B2i32(ae == e)
	goto d
cq:
	ae = ck
	goto cr
ab:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn8602(m, B+16, 19579989, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fo != 1 {
		goto ab
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fp != 0 {
		goto ab
	}
	cr = l1 + 24
	goto aO
ac:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	Fn8602(m, E+16, 19580019, 18)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fy != 1 {
		goto ac
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fz != 0 {
		goto ac
	}
	cz = l1 + 24
	goto aV
bY:
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fS != 1 {
		goto F
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fT != 0 {
		goto F
	}
	H = l1 + 24
	goto b7
V:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	Fn11405(m, j, j+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	Fn10203(m, j+8, 17063712, 20103702, 20103736)
	a = m.M
	goto ad
b1:
	a1 = a0 + -8
	cI = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cI + 1
	if cI <= -1 {
		goto ad
	}
	af = a1
	goto b2
o:
	a7 = a6
	goto W
b9:
	cO = 0
	cP = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	if cP < 1 {
		a6 = cO
		goto o
	}
	a5 = a3 + 16
	cQ = cP
cu:
	fZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if fZ == ay {
		goto cv
	}
	cR = cQ + -1
	if cR == 0 {
		a6 = cO
		goto o
	}
	a5 = a5 + 4
	cQ = cR
	goto cu
cw:
	a6 = base.B2i32(ay == 20217688)
	goto o
cb:
	cN = *(*int32)(unsafe.Add(a, uint32(a4+128)))
	if cN != 0 {
		a4 = cN
		goto ca
	}
	goto cw
cv:
	a7 = 1
	goto W
p:
	bd = bc
	goto X
ce:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	if cY < 1 {
		bc = cX
		goto p
	}
	bb = a9 + 16
	cZ = cY
cx:
	f9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if f9 == aA {
		goto cy
	}
	c0 = cZ + -1
	if c0 == 0 {
		bc = cX
		goto p
	}
	bb = bb + 4
	cZ = c0
	goto cx
cz:
	bc = base.B2i32(aA == 20217688)
	goto p
cg:
	cW = *(*int32)(unsafe.Add(a, uint32(ba+128)))
	if cW != 0 {
		ba = cW
		goto cf
	}
	goto cz
cy:
	bd = 1
	goto X
Z:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	Fn11405(m, k, k+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	Fn10203(m, k+8, 17063712, 20103702, 20103736)
	a = m.M
	goto ae
ck:
	bf = be + -8
	c6 = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = c6 + 1
	if c6 <= -1 {
		goto ae
	}
	ai = bf
	goto cl
bK:
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gL != 1 {
		goto E
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gM != 0 {
		goto E
	}
	df = l1 + 24
	goto bT
T:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	Fn11405(m, l, l+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn10203(m, l+8, 17063712, 20103702, 20103736)
	a = m.M
	goto af
bN:
	bh = bg + -8
	dc = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = dc + 1
	if dc <= -1 {
		goto af
	}
	aj = bh
	goto bO
bW:
	Fn8570(m, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	Fn8566(m, dg)
	a = m.M
	goto bX
bF:
	hW = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hZ
	gX = Fn10264(m, b)
	a = m.M
	u = Fn12723(m, 72)
	a = m.M
	if u == 0 {
		goto bc
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dk {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dk + 1
cA:
	dl = -1
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = dl
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = gX
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 2147483707
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	dm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dm {
		goto a
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dn
	if dn != 0 {
		goto a
	}
	Fn2144(m, t)
	a = m.M
	goto a
bI:
	Fn8570(m, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	Fn8566(m, dh)
	a = m.M
	goto bJ
q:
	bs = br
	goto N
bw:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	if dw < 1 {
		br = dv
		goto q
	}
	bq = bo + 16
	dx = dw
cB:
	g9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if g9 == aI {
		goto cC
	}
	dy = dx + -1
	if dy == 0 {
		br = dv
		goto q
	}
	bq = bq + 4
	dx = dy
	goto cB
cD:
	br = base.B2i32(aI == 20217688)
	goto q
by:
	du = *(*int32)(unsafe.Add(a, uint32(bp+128)))
	if du != 0 {
		bp = du
		goto bx
	}
	goto cD
cC:
	bs = 1
	goto N
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dB
	dC = 0
	goto bB
bn:
	hi = *(*int32)(unsafe.Add(a, uint32(aK)+40))
	aL = P * 56
	dG = 8
	hj = m.G0
	am = hj - 16
	m.G0 = am
	if uint32(dG) <= uint32(aL) {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 0
	hk = Fn12730(m, am+12, dG, aL)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if hk != 0 {
		goto cF
	}
	dH = hl
cG:
	an = dH
cH:
	m.G0 = am + 16
	if an == 0 {
		goto a2
	}
	dI = P
	ao = 0
cI:
	if P*56 == ao {
		bt = an
		goto K
	}
	Fn9659(m, b+112, hi+ao)
	a = m.M
	y = an + ao
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(y)+48)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(y))) = ig
	dJ = dI + -1
	if dJ != 0 {
		dI = dJ
		ao = ao + 56
		goto cI
	}
	bt = an
	goto K
cE:
	hm = Fn12722(m, aL)
	a = m.M
	an = hm
	goto cH
cF:
	dH = 0
	goto cG
cJ:
	Fn8633(m, 8, dL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	dL = ap * 72
	bw = Fn12722(m, dL)
	a = m.M
	if bw == 0 {
		goto cJ
	}
	dM = 56
	dN = ap * dM
	hs = base.I32_div_u_s(dN+-56, dM)
	aq = q + 8
	f = bw
	n = bv
cK:
	ih = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(aq)+32)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = il
	dO = 40
	ht = *(*int32)(unsafe.Add(a, uint32(n+dO)))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = ht
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	im = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(f+8))) = im
	in = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(f+48))) = in
	io = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(f+dO))) = io
	ip = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(f+32))) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(f+24))) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = ir
	hu = *(*int32)(unsafe.Add(a, uint32(n+52)))
	*(*int32)(unsafe.Add(a, uint32(f+64))) = hu
	dP = 56
	is = *(*int64)(unsafe.Add(a, uint32(n+44)))
	*(*int64)(unsafe.Add(a, uint32(f+dP))) = is
	dQ = n + dP
	if dQ != bv+dN {
		f = f + 72
		n = dQ
		goto cK
	}
	dR = hs + 1
	dS = bw
	goto br
bt:
	dU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dU {
		goto k
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dV
	if dV != 0 {
		goto k
	}
	Fn2144(m, aN)
	a = m.M
	goto k
bk:
	Fn8616(m, b+120)
	a = m.M
	dX = 1
	goto bl
bm:
	ix = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iA
	hz = Fn10264(m, b+40)
	a = m.M
	A = Fn12723(m, 72)
	a = m.M
	if A == 0 {
		goto a0
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < d0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d0 + 1
cL:
	d1 = -1
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = d1
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = hz
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 2147483706
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(A))) = d1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	d2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d2 {
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d3
	if d3 != 0 {
		goto a
	}
	Fn2144(m, z)
	a = m.M
	goto a
aY:
	hI = 0
	hJ = *(*int32)(unsafe.Add(a, _consts[48]))
	if !(hI < hJ) {
		Fn8601(m, W)
		a = m.M
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d5 {
		goto a
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d6
	if d6 != 0 {
		goto a
	}
	Fn2144(m, W)
	a = m.M
	goto a
}
func Fn10570(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var eY, b, f, ce, eZ, e0, i, e1, cf, e2, e3, e4, cg, ch, e5, e6 int32
	var a1, e7, a2, ci, aa, cj, ck, e8, e9, fa, fb, fc, fd, fe, ff, fg int32
	var cl, fh, p, cm, a3, fi, cn, a4, a5, fj, av, fk, co, fl, ab, cp int32
	var cq, ac, aw, cr, cs, ct, a6, cu, fm, fn, cv, cw, fo, ad, fp, fq int32
	var fr, fs, ft, s, ax, cx, cy, cz, cA, g, cB, fu, fv, j, fw, cC int32
	var fx, fy, fz, cD, cE, fA, fB, a7, fC, a8, cF, ae, cG, cH, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, cI, fM, q, cJ, a9, fN, cK, ba, bb int32
	var fO, ay, fP, cL, fQ, af, cM, cN, ag, az, cO, cP, cQ, bc, cR, fR int32
	var fS, cS, cT, fT, ah, fU, fV, fW, fX, fY, t, aA, cU, cV, cW, cX int32
	var fZ, D, f0, f1, f2, cY, E, cZ, f3, f4, f5, f6, c0, f7, F, c1 int32
	var f8, c2, c3, c4, c5, f9, G, ga, gb, gc, c6, H, c7, gd, ge, gf int32
	var gg, c8, gh, I, c9, gi, da, db, dc, dd, gj, gk, k, gl, de, gm int32
	var gn, gp, df, dg, gq, gr, bd, gs, be, dh, ai, di, dj, gt, gu, gv int32
	var gw, gx, gy, gz, gA, gB, J, gC, gD, gE, dk, K, gF, gG, dl, bf int32
	var aB, bg, bh, dm, dn, do, bi, dp, gH, dq, bj, bk, gI, gJ, dr, L int32
	var gK, gL, ds, aC, aj, gM, gN, gO, dt, N, gP, gQ, du, bl, aD, bm int32
	var bn, dv, dw, dx, bo, dy, gR, dz, bp, bq, gS, gT, dA, O, gU, gV int32
	var dB, aE, ak, gW, gX, l, gY, dC, gZ, g0, g1, dD, dE, g2, g3, br int32
	var g4, bs, dF, al, dG, dH, g5, g6, g7, g8, g9, ha, hb, hc, hd, n int32
	var he, dI, hf, hg, hh, dJ, dK, hi, hj, bt, hk, bu, dL, am, dM, dN int32
	var hl, hm, hn, ho, hp, hq, hr, hs, ht, dO, hu, u, dP, hv, bv, aF int32
	var hw, hx, hy, aG, hz, dQ, hA, bw, aH, hB, hC, hD, dR, dS, hE, bx int32
	var c, dT, dU, hF, hG, aI, hH, aJ, aK, by, dV, v, dW, hI, bz, bA int32
	var bB, bC, dX, bD, dY, dZ, d0, d1, d2, an, w, hJ, aL, bE, x, hK int32
	var aM, bF, aN, hL, hM, d3, bG, d, d4, d5, hN, hO, aO, hP, aP, aQ int32
	var bH, d6, y, d7, hQ, bI, bJ, bK, bL, d8, bM, d9, ea, hR, hS, bN int32
	var hT, hU, hV, eb, P, hW, hX, ec, bO, aR, bP, bQ, ed, ee, ef, bR int32
	var eg, hY, eh, bS, bT, hZ, h0, ei, Q, h1, h2, ej, aS, ao, R, h3 int32
	var h4, z, ek, el, h5, h6, bU, e, em, en, h7, h8, aT, h9, aU, aV int32
	var bV, eo, A, ep, ia, bW, bX, bY, bZ, eq, b0, er, es, aW, S, ib int32
	var aX, et, ic, ap, id, ie, eu, ig, aq, ar, ev, B, ew, b1, ih, ii int32
	var b2, ex, ij, aY, ik, r, as, b3, il, ey, b4, ez, eA, im, at, h int32
	var o, eB, in, io, eC, eD, eE, eF, eG, aZ, ip, eH, eI, b5, C, b6 int32
	var iq, au, eJ, ir, eK, is, eL, eM, it, b7, iu, eN, a0, eO, eP, iv int32
	var T, iw, U, ix, V, iy, W, iz, X, iA, Y, iB, Z, b8, eQ, iC int32
	var iD, iE, eR, eS int32
	var b9, eT, ca, eU, iF, iG, iH, iI, cb, eV, cc, eW, cd, eX, iJ, iK int64
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int64
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg int64
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int64
	var jx, jy, jz, jA, jB int64
	var jC, jD, jE float64
	eY = m.G0
	b = eY - 240
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ce + 1
as:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if eZ == 3 {
		goto at
	}
	e0 = m.G0
	i = e0 - 16
	m.G0 = i
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cf = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cf)
	if e1 != cf {
		goto u
	}
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = e2
	e4 = Fn4272(m)
	a = m.M
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(cg)
	if cg == ch {
		goto au
	}
	Fn4273(m, e4)
	a = m.M
	e5 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = e3
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if e6 == e5 {
		goto u
	}
	Fn8563(m)
	a = m.M
u:
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if b9 == 0 {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = b9
	a1 = *(*int32)(unsafe.Add(a, _consts[127]))
	if 2 < uint32(a1) {
		goto aw
	}
	e7 = Fn11390(m, a1)
	a = m.M
	aa = e7
ax:
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = cj + -1
	eT = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if cj != 1 {
		goto ay
	}
	Fn11391(m, aa)
	a = m.M
ay:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eT
	if b9 == eT {
		goto az
	}
av:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ck)
	e8 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = ck
	e9 = Fn4272(m)
	a = m.M
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if fa == 3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1
	Fn11404(m, l1+28, i+8)
	a = m.M
aA:
	Fn4273(m, e9)
	a = m.M
	fb = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = e8
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if fc == fb {
		goto aB
	}
	Fn8563(m)
	a = m.M
aB:
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fd != 1 {
		goto v
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fe != 0 {
		goto v
	}
	m.G0 = i + 16
	cl = l1 + 24
aC:
	fh = *(*int32)(unsafe.Add(a, uint32(cl)))
	p = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cm {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cm + 1
aD:
	a3 = 0
	if p == a3 {
		s = a3
		goto c
	}
	if f == 0 {
		s = a3
		goto c
	}
	fi = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cn = *(*int32)(unsafe.Add(a, uint32(fi+84)))
	if cn&67108864 == 0 {
		goto aE
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	fj = Fn3721(m, a5, 2)
	a = m.M
	if fj == a4 {
		goto aF
	}
	av = a5 + 88
	fk = *(*int32)(unsafe.Add(a, uint32(av)))
	co = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = co
	fl = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = Fn3052(m, 16924155)
	a = m.M
	if ab == co {
		goto j
	}
	Fn4107(m, a5, fl, ab)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		goto j
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq
	if cq != 0 {
		goto j
	}
	Fn2144(m, ab)
	a = m.M
j:
	ac = 0
	Fn4119(m, 16924106, ac)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = fk
	if aw == ac {
		s = ac
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cr {
		s = ac
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cs
	if cs != 0 {
		s = ac
		goto c
	}
	Fn2144(m, aw)
	a = m.M
	ax = 0
k:
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cx {
		goto w
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cy
	if cy != 0 {
		goto w
	}
	Fn2144(m, p)
	a = m.M
w:
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto x
	}
	Fn2144(m, f)
	a = m.M
x:
	if ax != 0 {
		goto aG
	}
	g = *(*int32)(unsafe.Add(a, _consts[128]))
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cB + 1
aH:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if fu == 3 {
		goto aI
	}
	fv = m.G0
	j = fv - 16
	m.G0 = j
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cC)
	if fw != cC {
		goto y
	}
	fx = 0
	fy = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = fx
	fz = Fn4272(m)
	a = m.M
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(cD)
	if cD == cE {
		goto aJ
	}
	Fn4273(m, fz)
	a = m.M
	fA = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = fy
	fB = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if fB == fA {
		goto y
	}
	Fn8563(m)
	a = m.M
y:
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ca == 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = ca
	a7 = *(*int32)(unsafe.Add(a, _consts[127]))
	if 2 < uint32(a7) {
		goto aL
	}
	fC = Fn11390(m, a7)
	a = m.M
	ae = fC
aM:
	cG = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = cG + -1
	eU = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if cG != 1 {
		goto aN
	}
	Fn11391(m, ae)
	a = m.M
aN:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = eU
	if ca == eU {
		goto aO
	}
aK:
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cH)
	fD = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cH
	fE = Fn4272(m)
	a = m.M
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if fF == 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l1
	Fn11404(m, l1+28, j+8)
	a = m.M
aP:
	Fn4273(m, fE)
	a = m.M
	fG = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = fD
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if fH == fG {
		goto aQ
	}
	Fn8563(m)
	a = m.M
aQ:
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fI != 1 {
		goto z
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fJ != 0 {
		goto z
	}
	m.G0 = j + 16
	cI = l1 + 24
aR:
	fM = *(*int32)(unsafe.Add(a, uint32(cI)))
	q = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cJ + 1
aS:
	a9 = 0
	if q == a9 {
		t = a9
		goto d
	}
	if g == 0 {
		t = a9
		goto d
	}
	fN = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cK = *(*int32)(unsafe.Add(a, uint32(fN+84)))
	if cK&67108864 == 0 {
		goto aT
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	fO = Fn3721(m, bb, 2)
	a = m.M
	if fO == ba {
		goto aU
	}
	ay = bb + 88
	fP = *(*int32)(unsafe.Add(a, uint32(ay)))
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = cL
	fQ = *(*int32)(unsafe.Add(a, _consts[8]))
	af = Fn3052(m, 16924155)
	a = m.M
	if af == cL {
		goto l
	}
	Fn4107(m, bb, fQ, af)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cM {
		goto l
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cN
	if cN != 0 {
		goto l
	}
	Fn2144(m, af)
	a = m.M
l:
	ag = 0
	Fn4119(m, 16924106, ag)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = fP
	if az == ag {
		t = ag
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cO {
		t = ag
		goto d
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cP
	if cP != 0 {
		t = ag
		goto d
	}
	Fn2144(m, az)
	a = m.M
	aA = 0
m:
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cU {
		goto A
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cV
	if cV != 0 {
		goto A
	}
	Fn2144(m, q)
	a = m.M
A:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto B
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto B
	}
	Fn2144(m, g)
	a = m.M
B:
	if aA != 0 {
		goto aV
	}
	fZ = m.G0
	D = fZ - 48
	m.G0 = D
	f0 = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if f0 == 3 {
		cY = 20513072
		goto aW
	}
	Fn8579(m, D+8)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if f1 != 0 {
		goto aX
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cY = f2
aW:
	E = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cZ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cZ + 1
aY:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if f3 == 3 {
		goto aZ
	}
	f4 = Fn8991(m, l1)
	a = m.M
	c0 = f4
a0:
	f7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	F = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c1 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c1 + 1
a1:
	f8 = Fn4118(m, F, E)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c3
	if c3 != 0 {
		goto C
	}
	Fn2144(m, F)
	a = m.M
C:
	c4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c4 {
		goto D
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c5
	if c5 != 0 {
		goto D
	}
	Fn2144(m, E)
	a = m.M
D:
	m.G0 = D + 48
	if f8 != 0 {
		goto a2
	}
	f9 = m.G0
	G = f9 - 48
	m.G0 = G
	ga = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	if ga == 3 {
		c6 = 20514416
		goto a3
	}
	Fn8583(m, G+8)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if gb != 0 {
		goto a4
	}
	gc = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c6 = gc
a3:
	H = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c7 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = c7 + 1
a5:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if gd == 3 {
		goto a6
	}
	ge = Fn8991(m, l1)
	a = m.M
	c8 = ge
a7:
	gh = *(*int32)(unsafe.Add(a, uint32(c8)))
	I = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c9 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c9 + 1
a8:
	gi = Fn4118(m, I, H)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < da {
		goto E
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = db
	if db != 0 {
		goto E
	}
	Fn2144(m, I)
	a = m.M
E:
	dc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dd
	if dd != 0 {
		goto F
	}
	Fn2144(m, H)
	a = m.M
F:
	m.G0 = G + 48
	if gi != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	iF = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iI
a:
	m.G0 = b + 240
	return
b:
	iB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if iB == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if b8 == 0 {
		goto ba
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if eQ == 0 {
		goto bb
	}
	m.T0[eQ].(func(*base.Module, int32))(m, b8)
	a = m.M
bb:
	iC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if iC == 0 {
		goto a
	}
	Fn12726(m, b8)
	a = m.M
	goto a
bc:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn8594(m, 19765812, 145, 19619256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	Fn8571(m, 8, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	iA = m.G0
	Y = iA - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(Y))) = 19580067
	Fn11408(m, b+136)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(Y)
	Fn8594(m, 16963262, Y+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	iz = m.G0
	X = iz - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(X))) = 19580067
	Fn11408(m, b+136)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(X)
	Fn8594(m, 16963262, X+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	Fn8571(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn8571(m, 1, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	iy = m.G0
	W = iy - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(W))) = 19580001
	Fn11408(m, b+136)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(W)
	Fn8594(m, 16963262, W+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	ix = m.G0
	V = ix - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 18
	*(*int32)(unsafe.Add(a, uint32(V))) = 19580001
	Fn11408(m, b+136)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(V)
	Fn8594(m, 16963262, V+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	iw = m.G0
	U = iw - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(U))) = 19580037
	Fn11408(m, b+136)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(U)
	Fn8594(m, 16963262, U+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	iv = m.G0
	T = iv - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 19
	*(*int32)(unsafe.Add(a, uint32(T))) = 19580037
	Fn11408(m, b+136)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(T)
	Fn8594(m, 16963262, T+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ff != 1 {
		goto K
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fg != 0 {
		goto K
	}
	cl = l1 + 24
	goto aC
v:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn11405(m, i, i+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn10203(m, i+8, 17063712, 20103702, 20103736)
	a = m.M
	goto L
aw:
	a2 = a1 + -8
	ci = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ci + 1
	if ci <= -1 {
		goto L
	}
	aa = a2
	goto ax
c:
	ax = s
	goto k
aE:
	cw = *(*int32)(unsafe.Add(a, uint32(p+4)))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(cw+87))))
	if fo&64 != 0 {
		goto br
	}
	ad = p
bs:
	fp = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+84)))
	if -1 < fq {
		goto h
	}
	if -1 < cn {
		goto h
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ad+84)))
	if fr&1073741824 == 0 {
		goto h
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if fs&64 == 0 {
		goto h
	}
	ft = Fn2627(m, ad, f)
	a = m.M
	ax = ft
	goto k
aF:
	ct = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ct < 1 {
		s = a4
		goto c
	}
	a6 = f + 16
	cu = ct
bt:
	fm = *(*int32)(unsafe.Add(a, uint32(a6)))
	fn = Fn4118(m, p, fm)
	a = m.M
	if fn != 0 {
		goto bu
	}
	cv = cu + -1
	if cv == 0 {
		s = a4
		goto c
	}
	a6 = a6 + 4
	cu = cv
	goto bt
bu:
	ax = 1
	goto k
h:
	s = base.B2i32(ad == f)
	goto c
br:
	ad = cw
	goto bs
bv:
	b5 = b + 48
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = 0
	iq = m.G0
	au = iq - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = b6
	eJ = Fn3114(m, C, au+12)
	a = m.M
	if eJ == b6 {
		goto bw
	}
	ir = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = ir
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = eJ
	eK = b6
bx:
	*(*int32)(unsafe.Add(a, uint32(b5))) = eK
	m.G0 = au + 16
	is = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if is != 1 {
		goto by
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	eL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eL {
		goto b
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eM
	if eM != 0 {
		goto b
	}
	Fn2144(m, C)
	a = m.M
	goto b
M:
	aW = *(*int32)(unsafe.Add(a, uint32(bN)))
	S = *(*int32)(unsafe.Add(a, uint32(aW)+44))
	if S != 0 {
		goto bz
	}
	b1 = 8
N:
	ih = 0
	ii = *(*int32)(unsafe.Add(a, _consts[48]))
	if ii <= ih {
		goto bd
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aW)+48))
	ex = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ex {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ex + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(aW)+52)))
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(ij)
	aY = b + 128
	ik = m.G0
	r = ik - 48
	m.G0 = r
	as = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if 29826162 <= uint32(as) {
		goto bB
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	il = *(*int32)(unsafe.Add(a, uint32(aY)))
	if as != 0 {
		goto bC
	}
	eE = 0
	eF = 8
bD:
	if il == 0 {
		goto bE
	}
	Fn12725(m, b3)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = as
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = eG
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ip = *(*int32)(unsafe.Add(a, _consts[48]))
	if eG < ip {
		goto bF
	}
	Fn8601(m, aZ)
	a = m.M
n:
	m.G0 = r + 48
	goto b
O:
	h6 = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn9666(m, b+88, h6+40)
	a = m.M
	bU = Fn12723(m, 72)
	a = m.M
	if bU == 0 {
		goto bf
	}
	e = b + 48
	em = *(*int32)(unsafe.Add(a, uint32(l2)))
	if em < 0 {
		goto bG
	}
	en = 3
bH:
	switch en {
	default:
	case 1:
		goto bI
	case 2:
		goto bJ
	case 3:
		goto bK
	case 4:
		goto bL
	case 5:
		goto bM
	case 6:
		goto bN
	case 7:
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483648
e:
	es = b + 128
	Fn10560(m, es, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -1
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ja
	base.MemoryCopy(m, bU, es, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
P:
	hT = *(*int32)(unsafe.Add(a, uint32(bN)))
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if hU == 3 {
		ec = 20513488
		goto bP
	}
	hV = m.G0
	eb = 16
	P = hV - eb
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 19604624
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 0
	Fn8573(m, b+128, 20513448, 4625, 19580067, 15, P+4)
	a = m.M
	m.G0 = P + eb
	hW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if hW != 0 {
		goto bh
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ec = hX
bP:
	bO = *(*int32)(unsafe.Add(a, uint32(hT)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ec)))
	if bO == aR {
		goto M
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bO+172)))
	if bP != 0 {
		goto bQ
	}
	bQ = bO
bR:
	if bQ != aR {
		goto bS
	}
	bT = 1
Q:
	if bT != 0 {
		goto M
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if hZ == 3 {
		ej = 20513488
		goto bT
	}
	h0 = m.G0
	ei = 16
	Q = h0 - ei
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 19604624
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = 0
	Fn8573(m, b+128, 20513448, 4625, 19580067, 15, Q+4)
	a = m.M
	m.G0 = Q + ei
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if h1 != 0 {
		goto bg
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ej = h2
bT:
	aS = *(*int32)(unsafe.Add(a, uint32(ej)))
	ao = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741824 <= ao {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ao + 1
	if ao == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ao
	if ao != 0 {
		goto o
	}
	Fn2144(m, aS)
	a = m.M
o:
	R = b + 8
	h3 = *(*int32)(unsafe.Add(a, uint32(J)))
	h4 = m.G0
	z = h4 - 48
	m.G0 = z
	ek = Fn2152(m, h3)
	a = m.M
	if ek != 0 {
		goto bU
	}
	Fn8616(m, z+16)
	a = m.M
	iX = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = i0
	el = 1
bV:
	*(*int32)(unsafe.Add(a, uint32(R))) = el
	m.G0 = z + 48
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h5 == 0 {
		goto bv
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
bW:
	hR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hR != 1 {
		goto G
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if hS != 0 {
		goto G
	}
	bN = l1 + 24
	goto P
R:
	d2 = 1
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	w = *(*int32)(unsafe.Add(a, uint32(an+44)))
	if w == 0 {
		bE = d2
		goto S
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(an+40)))
	aL = Fn12723(m, w)
	a = m.M
	if aL == 0 {
		goto bl
	}
	if w == 0 {
		bE = aL
		goto S
	}
	base.MemoryCopy(m, aL, hJ, w)
	bE = aL
S:
	x = *(*int32)(unsafe.Add(a, uint32(an+56)))
	if x == 0 {
		bF = d2
		goto T
	}
	hK = *(*int32)(unsafe.Add(a, uint32(an+52)))
	aM = Fn12723(m, x)
	a = m.M
	if aM == 0 {
		goto bk
	}
	if x == 0 {
		bF = aM
		goto T
	}
	base.MemoryCopy(m, aM, hK, x)
	bF = aM
T:
	aN = *(*int32)(unsafe.Add(a, uint32(an)+60))
	if aN == 0 {
		goto U
	}
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[48]))
	if hM <= hL {
		goto bj
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d3 + 1
U:
	bG = Fn12723(m, 72)
	a = m.M
	if bG == 0 {
		goto bi
	}
	d = b + 48
	d4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d4 < 0 {
		goto bX
	}
	d5 = 3
bY:
	switch d5 {
	default:
	case 1:
		goto bZ
	case 2:
		goto b0
	case 3:
		goto b1
	case 4:
		goto b2
	case 5:
		goto b3
	case 6:
		goto b4
	case 7:
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
f:
	ea = b + 128
	Fn10560(m, ea, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2147483588
	base.MemoryCopy(m, bG, ea, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	hz = Fn3114(m, u, b+128)
	a = m.M
	if hz != 0 {
		goto b7
	}
	dQ = b + 56
	hA = m.G0
	bw = hA - 16
	m.G0 = bw
	aH = Fn4125(m)
	a = m.M
	if aH == 0 {
		goto b8
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	hC = *(*int32)(unsafe.Add(a, _consts[61]))
	if hC == 2 {
		goto b9
	}
	Fn8564(m, bw+15)
	a = m.M
b9:
	hD = *(*int32)(unsafe.Add(a, _consts[62]))
	if hB == hD {
		goto ca
	}
	Fn8565(m, dQ, aH)
	a = m.M
cb:
	m.G0 = bw + 16
	iN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto b
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dS
	if dS != 0 {
		goto b
	}
	Fn2144(m, u)
	a = m.M
	goto b
a9:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto b
a2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
aV:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if hc == 3 {
		goto cc
	}
	hd = m.G0
	n = hd - 16
	m.G0 = n
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dI)
	if he != dI {
		goto V
	}
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = hf
	hh = Fn4272(m)
	a = m.M
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dK)
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(dJ)
	if dJ == dK {
		goto cd
	}
	Fn4273(m, hh)
	a = m.M
	hi = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = hg
	hj = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if hj == hi {
		goto V
	}
	Fn8563(m)
	a = m.M
V:
	cd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cd == 0 {
		goto ce
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = cd
	bt = *(*int32)(unsafe.Add(a, _consts[127]))
	if 2 < uint32(bt) {
		goto cf
	}
	hk = Fn11390(m, bt)
	a = m.M
	am = hk
cg:
	dM = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = dM + -1
	eX = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if dM != 1 {
		goto ch
	}
	Fn11391(m, am)
	a = m.M
ch:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = eX
	if cd == eX {
		goto ci
	}
ce:
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dN)
	hl = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dN
	hm = Fn4272(m)
	a = m.M
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if hn == 3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l1
	Fn11404(m, l1+28, n+8)
	a = m.M
cj:
	Fn4273(m, hm)
	a = m.M
	ho = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = hl
	hp = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if hp == ho {
		goto ck
	}
	Fn8563(m)
	a = m.M
ck:
	hq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hq != 1 {
		goto W
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if hr != 0 {
		goto W
	}
	m.G0 = n + 16
	dO = l1 + 24
cl:
	hu = *(*int32)(unsafe.Add(a, uint32(dO)))
	u = Fn2152(m, hu)
	a = m.M
	if u != 0 {
		goto b6
	}
	dP = b + 208
	hv = m.G0
	bv = hv - 16
	m.G0 = bv
	aF = Fn4125(m)
	a = m.M
	if aF == 0 {
		goto cm
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	hx = *(*int32)(unsafe.Add(a, _consts[61]))
	if hx == 2 {
		goto cn
	}
	Fn8564(m, bv+15)
	a = m.M
cn:
	hy = *(*int32)(unsafe.Add(a, _consts[62]))
	if hw == hy {
		goto co
	}
	Fn8565(m, dP, aF)
	a = m.M
cp:
	m.G0 = bv + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aG = b + 208
	iJ = *(*int64)(unsafe.Add(a, uint32(aG)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iM
	goto b
aG:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if gj == 3 {
		goto cq
	}
	gk = m.G0
	k = gk - 16
	m.G0 = k
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	de = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(de)
	if gl != de {
		goto X
	}
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = gm
	gp = Fn4272(m)
	a = m.M
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dg)
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(df)
	if df == dg {
		goto cr
	}
	Fn4273(m, gp)
	a = m.M
	gq = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = gn
	gr = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if gr == gq {
		goto X
	}
	Fn8563(m)
	a = m.M
X:
	cb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cb == 0 {
		goto cs
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = cb
	bd = *(*int32)(unsafe.Add(a, _consts[127]))
	if 2 < uint32(bd) {
		goto ct
	}
	gs = Fn11390(m, bd)
	a = m.M
	ai = gs
cu:
	di = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = di + -1
	eV = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if di != 1 {
		goto cv
	}
	Fn11391(m, ai)
	a = m.M
cv:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = eV
	if cb == eV {
		goto cw
	}
cs:
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dj)
	gt = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dj
	gu = Fn4272(m)
	a = m.M
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if gv == 3 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l1
	Fn11404(m, l1+28, k+8)
	a = m.M
cx:
	Fn4273(m, gu)
	a = m.M
	gw = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = gt
	gx = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if gx == gw {
		goto cy
	}
	Fn8563(m)
	a = m.M
cy:
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gy != 1 {
		goto Y
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gz != 0 {
		goto Y
	}
	m.G0 = k + 16
	J = l1 + 24
cz:
	gC = *(*int32)(unsafe.Add(a, uint32(J)))
	gD = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if gD == 3 {
		dl = 20514864
		goto cA
	}
	gE = m.G0
	dk = 16
	K = gE - dk
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 19606780
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	Fn8573(m, b+128, 20514824, 4603, 19580037, 19, K+4)
	a = m.M
	m.G0 = K + dk
	gF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gF != 0 {
		goto bq
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dl = gG
cA:
	bf = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(dl)))
	if bf == aB {
		goto R
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf+172)))
	if bg != 0 {
		goto cB
	}
	bh = bf
cC:
	if bh != aB {
		goto cD
	}
	bk = 1
Z:
	if bk != 0 {
		goto R
	}
	gI = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if gI == 3 {
		ds = 20514864
		goto cE
	}
	gJ = m.G0
	dr = 16
	L = gJ - dr
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 19606780
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
	Fn8573(m, b+128, 20514824, 4603, 19580037, 19, L+4)
	a = m.M
	m.G0 = L + dr
	gK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gK != 0 {
		goto bp
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ds = gL
cE:
	aC = *(*int32)(unsafe.Add(a, uint32(ds)))
	aj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741824 <= aj {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aj + 1
	if aj == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aj
	if aj != 0 {
		goto p
	}
	Fn2144(m, aC)
	a = m.M
p:
	gM = *(*int32)(unsafe.Add(a, uint32(J)))
	gN = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if gN == 3 {
		du = 20513536
		goto cF
	}
	gO = m.G0
	dt = 16
	N = gO - dt
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 19602100
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	Fn8573(m, b+128, 20513496, 4604, 19580001, 18, N+4)
	a = m.M
	m.G0 = N + dt
	gP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gP != 0 {
		goto bn
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	du = gQ
cF:
	bl = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(du)))
	if bl == aD {
		goto O
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl+172)))
	if bm != 0 {
		goto cG
	}
	bn = bl
cH:
	if bn != aD {
		goto cI
	}
	bq = 1
aa:
	if bq != 0 {
		goto O
	}
	gS = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if gS == 3 {
		dB = 20513536
		goto cJ
	}
	gT = m.G0
	dA = 16
	O = gT - dA
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 19602100
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0
	Fn8573(m, b+128, 20513496, 4604, 19580001, 18, O+4)
	a = m.M
	m.G0 = O + dA
	gU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if gU != 0 {
		goto bm
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dB = gV
cJ:
	aE = *(*int32)(unsafe.Add(a, uint32(dB)))
	ak = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741824 <= ak {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ak + 1
	if ak == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ak
	if ak != 0 {
		goto q
	}
	Fn2144(m, aE)
	a = m.M
q:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if gW == 3 {
		goto bW
	}
	gX = m.G0
	l = gX - 16
	m.G0 = l
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dC)
	if gY != dC {
		goto ab
	}
	gZ = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = gZ
	g1 = Fn4272(m)
	a = m.M
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dE)
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(dD)
	if dD == dE {
		goto cK
	}
	Fn4273(m, g1)
	a = m.M
	g2 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = g0
	g3 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if g3 == g2 {
		goto ab
	}
	Fn8563(m)
	a = m.M
ab:
	cc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if cc == 0 {
		goto cL
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = cc
	br = *(*int32)(unsafe.Add(a, _consts[127]))
	if 2 < uint32(br) {
		goto cM
	}
	g4 = Fn11390(m, br)
	a = m.M
	al = g4
cN:
	dG = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = dG + -1
	eW = *(*int64)(unsafe.Add(a, uint32(al)+8))
	if dG != 1 {
		goto cO
	}
	Fn11391(m, al)
	a = m.M
cO:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = eW
	if cc == eW {
		goto cP
	}
cL:
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(dH)
	g5 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dH
	g6 = Fn4272(m)
	a = m.M
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if g7 == 3 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l1
	Fn11404(m, l1+28, l+8)
	a = m.M
cQ:
	Fn4273(m, g6)
	a = m.M
	g8 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = g5
	g9 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if g9 == g8 {
		goto cR
	}
	Fn8563(m)
	a = m.M
cR:
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ha != 1 {
		goto ac
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if hb != 0 {
		goto ac
	}
	m.G0 = l + 16
	bN = l1 + 24
	goto P
aI:
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fK != 1 {
		goto J
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if fL != 0 {
		goto J
	}
	cI = l1 + 24
	goto aR
z:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn11405(m, j, j+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn10203(m, j+8, 17063712, 20103702, 20103736)
	a = m.M
	goto ad
aL:
	a8 = a7 + -8
	cF = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cF + 1
	if cF <= -1 {
		goto ad
	}
	ae = a8
	goto aM
d:
	aA = t
	goto m
aT:
	cT = *(*int32)(unsafe.Add(a, uint32(q+4)))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(cT+87))))
	if fT&64 != 0 {
		goto cS
	}
	ah = q
cT:
	fU = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU+84)))
	if -1 < fV {
		goto i
	}
	if -1 < cK {
		goto i
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ah+84)))
	if fW&1073741824 == 0 {
		goto i
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if fX&64 == 0 {
		goto i
	}
	fY = Fn2627(m, ah, g)
	a = m.M
	aA = fY
	goto m
aU:
	cQ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if cQ < 1 {
		t = ba
		goto d
	}
	bc = g + 16
	cR = cQ
cU:
	fR = *(*int32)(unsafe.Add(a, uint32(bc)))
	fS = Fn4118(m, q, fR)
	a = m.M
	if fS != 0 {
		goto cV
	}
	cS = cR + -1
	if cS == 0 {
		t = ba
		goto d
	}
	bc = bc + 4
	cR = cS
	goto cU
cV:
	aA = 1
	goto m
i:
	t = base.B2i32(ah == g)
	goto d
cS:
	ah = cT
	goto cT
ae:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn8602(m, D+16, 19579989, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f5 != 1 {
		goto ae
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f6 != 0 {
		goto ae
	}
	c0 = l1 + 24
	goto a0
af:
	Fn8672(m, 19779544, 40, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn8602(m, G+16, 19580019, 18)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gf != 1 {
		goto af
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gg != 0 {
		goto af
	}
	c8 = l1 + 24
	goto a7
cq:
	gA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gA != 1 {
		goto I
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gB != 0 {
		goto I
	}
	J = l1 + 24
	goto cz
Y:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	Fn11405(m, k, k+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	Fn10203(m, k+8, 17063712, 20103702, 20103736)
	a = m.M
	goto ag
ct:
	be = bd + -8
	dh = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = dh + 1
	if dh <= -1 {
		goto ag
	}
	ai = be
	goto cu
r:
	bk = bj
	goto Z
cB:
	dn = 0
	do = *(*int32)(unsafe.Add(a, uint32(bg+8)))
	if do < 1 {
		bj = dn
		goto r
	}
	bi = bg + 16
	dp = do
cW:
	gH = *(*int32)(unsafe.Add(a, uint32(bi)))
	if gH == aB {
		goto cX
	}
	dq = dp + -1
	if dq == 0 {
		bj = dn
		goto r
	}
	bi = bi + 4
	dp = dq
	goto cW
cY:
	bj = base.B2i32(aB == 20217688)
	goto r
cD:
	dm = *(*int32)(unsafe.Add(a, uint32(bh+128)))
	if dm != 0 {
		bh = dm
		goto cC
	}
	goto cY
cX:
	bk = 1
	goto Z
s:
	bq = bp
	goto aa
cG:
	dw = 0
	dx = *(*int32)(unsafe.Add(a, uint32(bm+8)))
	if dx < 1 {
		bp = dw
		goto s
	}
	bo = bm + 16
	dy = dx
cZ:
	gR = *(*int32)(unsafe.Add(a, uint32(bo)))
	if gR == aD {
		goto c0
	}
	dz = dy + -1
	if dz == 0 {
		bp = dw
		goto s
	}
	bo = bo + 4
	dy = dz
	goto cZ
c1:
	bp = base.B2i32(aD == 20217688)
	goto s
cI:
	dv = *(*int32)(unsafe.Add(a, uint32(bn+128)))
	if dv != 0 {
		bn = dv
		goto cH
	}
	goto c1
c0:
	bq = 1
	goto aa
ac:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	Fn11405(m, l, l+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	Fn10203(m, l+8, 17063712, 20103702, 20103736)
	a = m.M
	goto ah
cM:
	bs = br + -8
	dF = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dF + 1
	if dF <= -1 {
		goto ah
	}
	al = bs
	goto cN
cc:
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if hs != 1 {
		goto H
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ht != 0 {
		goto H
	}
	dO = l1 + 24
	goto cl
W:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	Fn11405(m, n, n+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	Fn10203(m, n+8, 17063712, 20103702, 20103736)
	a = m.M
	goto ai
cf:
	bu = bt + -8
	dL = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = dL + 1
	if dL <= -1 {
		goto ai
	}
	am = bu
	goto cg
co:
	Fn8570(m, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	Fn8566(m, dP)
	a = m.M
	goto cp
b7:
	iR = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iU
	hE = Fn10264(m, b+128)
	a = m.M
	bx = Fn12723(m, 72)
	a = m.M
	if bx == 0 {
		goto bo
	}
	c = b + 8
	dT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dT < 0 {
		goto c2
	}
	dU = 3
c3:
	switch dU {
	default:
	case 1:
		goto c4
	case 2:
		goto c5
	case 3:
		goto c6
	case 4:
		goto c7
	case 5:
		goto c8
	case 6:
		goto c9
	case 7:
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
g:
	dZ = b + 128
	Fn10560(m, dZ, b+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 2147483707
	base.MemoryCopy(m, bx, dZ, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	d0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d0 {
		goto a
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d1
	if d1 != 0 {
		goto a
	}
	Fn2144(m, u)
	a = m.M
	goto a
ca:
	Fn8570(m, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	Fn8566(m, dQ)
	a = m.M
	goto cb
db:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bC
	goto g
aj:
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	Fn8633(m, 1, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	Fn8633(m, 4, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = dY + 1
	if dY < 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bD
	goto g
c9:
	bC = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = dX + 1
	if 0 <= dX {
		goto db
	}
	goto aj
c8:
	dV = -1
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if hI != dV {
		goto de
	}
	bA = dW
	bB = dV
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto g
c7:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	jC = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = jC
	goto g
c6:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aI != 0 {
		goto df
	}
	by = 4
al:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(hG)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	goto g
c5:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	iV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = iV
	goto g
c4:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(hF)
	goto g
c2:
	dU = dT ^ -2147483648
	goto c3
df:
	hH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aJ = aI << 2
	aK = Fn12722(m, aJ)
	a = m.M
	if aK == 0 {
		goto dd
	}
	if aJ == 0 {
		by = aK
		goto al
	}
	base.MemoryCopy(m, aK, hH, aJ)
	by = aK
	goto al
de:
	if v == 0 {
		bA = 1
		bB = 0
		goto ak
	}
	bz = Fn12722(m, v)
	a = m.M
	if bz == 0 {
		goto dc
	}
	if v == 0 {
		goto dg
	}
	base.MemoryCopy(m, bz, dW, v)
dg:
	bA = bz
	bB = v
	goto ak
dh:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bL
	goto f
am:
	base.Wasm_trap_unreachable()
	for {
	}
di:
	Fn8633(m, 1, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	Fn8633(m, 4, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = d9 + 1
	if d9 < 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bM
	goto f
b4:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = d8 + 1
	if 0 <= d8 {
		goto dh
	}
	goto am
b3:
	d6 = -1
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if hQ != d6 {
		goto dk
	}
	bJ = d7
	bK = d6
an:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	goto f
b2:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483644
	jD = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = jD
	goto f
b1:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aO != 0 {
		goto dl
	}
	bH = 4
ao:
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(hO)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	goto f
b0:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483646
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = iW
	goto f
bZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483647
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(hN)
	goto f
bX:
	d5 = d4 ^ -2147483648
	goto bY
dl:
	hP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = aO << 2
	aQ = Fn12722(m, aP)
	a = m.M
	if aQ == 0 {
		goto dj
	}
	if aP == 0 {
		bH = aQ
		goto ao
	}
	base.MemoryCopy(m, aQ, hP, aP)
	bH = aQ
	goto ao
dk:
	if y == 0 {
		bJ = 1
		bK = 0
		goto an
	}
	bI = Fn12722(m, y)
	a = m.M
	if bI == 0 {
		goto di
	}
	if y == 0 {
		goto dm
	}
	base.MemoryCopy(m, bI, d7, y)
dm:
	bJ = bI
	bK = y
	goto an
t:
	bT = bS
	goto Q
bQ:
	ee = 0
	ef = *(*int32)(unsafe.Add(a, uint32(bP+8)))
	if ef < 1 {
		bS = ee
		goto t
	}
	bR = bP + 16
	eg = ef
dn:
	hY = *(*int32)(unsafe.Add(a, uint32(bR)))
	if hY == aR {
		goto do
	}
	eh = eg + -1
	if eh == 0 {
		bS = ee
		goto t
	}
	bR = bR + 4
	eg = eh
	goto dn
dp:
	bS = base.B2i32(aR == 20217688)
	goto t
bS:
	ed = *(*int32)(unsafe.Add(a, uint32(bQ+128)))
	if ed != 0 {
		bQ = ed
		goto bR
	}
	goto dp
do:
	bT = 1
	goto Q
bU:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ek
	el = 0
	goto bV
dq:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bZ
	goto e
ap:
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	Fn8633(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	Fn8633(m, 4, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	er = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = er + 1
	if er < 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b0
	goto e
bN:
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eq + 1
	if 0 <= eq {
		goto dq
	}
	goto ap
bM:
	eo = -1
	A = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ia != eo {
		goto dt
	}
	bX = ep
	bY = eo
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483643
	goto e
bL:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483644
	jE = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = jE
	goto e
bK:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aT != 0 {
		goto du
	}
	bV = 4
ar:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(h8)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	goto e
bJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483646
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i5
	goto e
bI:
	*(*int32)(unsafe.Add(a, uint32(e))) = -2147483647
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(h7)
	goto e
bG:
	en = em ^ -2147483648
	goto bH
du:
	h9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aU = aT << 2
	aV = Fn12722(m, aU)
	a = m.M
	if aV == 0 {
		goto ds
	}
	if aU == 0 {
		bV = aV
		goto ar
	}
	base.MemoryCopy(m, aV, h9, aU)
	bV = aV
	goto ar
dt:
	if A == 0 {
		bX = 1
		bY = 0
		goto aq
	}
	bW = Fn12722(m, A)
	a = m.M
	if bW == 0 {
		goto dr
	}
	if A == 0 {
		goto dv
	}
	base.MemoryCopy(m, bW, ep, A)
dv:
	bX = bW
	bY = A
	goto aq
bz:
	ib = *(*int32)(unsafe.Add(a, uint32(aW)+40))
	aX = S * 56
	et = 8
	ic = m.G0
	ap = ic - 16
	m.G0 = ap
	if uint32(et) <= uint32(aX) {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 0
	id = Fn12730(m, ap+12, et, aX)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if id != 0 {
		goto dx
	}
	eu = ie
dy:
	aq = eu
dz:
	m.G0 = ap + 16
	if aq == 0 {
		goto be
	}
	ar = 0
	ev = S
dA:
	if S*56 == ar {
		b1 = aq
		goto N
	}
	Fn9659(m, b+128, ib+ar)
	a = m.M
	B = aq + ar
	jb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(B))) = jh
	ew = ev + -1
	if ew != 0 {
		ar = ar + 56
		ev = ew
		goto dA
	}
	b1 = aq
	goto N
dw:
	ig = Fn12722(m, aX)
	a = m.M
	aq = ig
	goto dz
dx:
	eu = 0
	goto dy
dB:
	Fn8633(m, 8, ey)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	ey = as * 72
	b4 = Fn12722(m, ey)
	a = m.M
	if b4 == 0 {
		goto dB
	}
	ez = 56
	eA = as * ez
	im = base.I32_div_u_s(eA+-56, ez)
	at = r + 8
	h = b4
	o = b3
dC:
	ji = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(at)+32)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(at))) = jm
	eB = 40
	in = *(*int32)(unsafe.Add(a, uint32(o+eB)))
	*(*int32)(unsafe.Add(a, uint32(h+4))) = in
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	jn = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(h+8))) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(h+48))) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(h+eB))) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(h+32))) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(h+24))) = jr
	js = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = js
	io = *(*int32)(unsafe.Add(a, uint32(o+52)))
	*(*int32)(unsafe.Add(a, uint32(h+64))) = io
	eC = 56
	jt = *(*int64)(unsafe.Add(a, uint32(o+44)))
	*(*int64)(unsafe.Add(a, uint32(h+eC))) = jt
	eD = o + eC
	if eD != b3+eA {
		h = h + 72
		o = eD
		goto dC
	}
	eE = im + 1
	eF = b4
	goto bD
bF:
	eH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eH {
		goto n
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eI
	if eI != 0 {
		goto n
	}
	Fn2144(m, aZ)
	a = m.M
	goto n
bw:
	Fn8616(m, b+56)
	a = m.M
	eK = 1
	goto bx
by:
	jy = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jB
	it = Fn10264(m, b+128)
	a = m.M
	b7 = Fn12723(m, 72)
	a = m.M
	if b7 == 0 {
		goto bc
	}
	iu = m.G0
	eN = 16
	a0 = iu - eN
	m.G0 = a0
	Fn10559(m, a0, l2)
	a = m.M
	Fn10560(m, b+128, a0)
	a = m.M
	m.G0 = a0 + eN
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 2147483706
	base.MemoryCopy(m, b7, b+128, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	eO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eO {
		goto a
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eP
	if eP != 0 {
		goto a
	}
	Fn2144(m, C)
	a = m.M
	goto a
ba:
	iD = 0
	iE = *(*int32)(unsafe.Add(a, _consts[48]))
	if !(iD < iE) {
		Fn8601(m, Z)
		a = m.M
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eR {
		goto a
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eS
	if eS != 0 {
		goto a
	}
	Fn2144(m, Z)
	a = m.M
	goto a
}
func Fn10728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cI, b, a4, cJ, cK, cL, aK, a5, cM, A, aL, a6, a7, cN, cO, B int32
	var aM, cP, Y, ah, cQ, a8, a9, ba, i, ai, aN, cR, bb, cS, cT, aO int32
	var aj, bc, bd, aP, be, cU, bf, cV, C, cW, bg, aQ, bh, cX, cY, D int32
	var ak, cZ, c0, c1, bi, c2, c3, c4, Z, c5, c6, bj, c7, c8, c9, e int32
	var aR, da, K, aS, db, dc, dd, bk, bl, N, de, bm, bn, df, bo, dg int32
	var bp, bq, dh, br, bs, bt, di, aa, bu, bv, bw, al, am, an, j, ao int32
	var dj, c, dk, dl, ap, dm, bx, by, aT, dn, aU, bz, do, bA, bB, dp int32
	var dq, bC, aq, dr, ds, dt, du, O, bD, bE, dv, dw, dx, dy, P, ar int32
	var bF, as, bG, dz, bH, f, dA, dB, ab, bI, dC, at, E, au, bJ, dD int32
	var ac, dE, dF, bK, av, dG, dH, dI, dJ, Q, bL, bM, dK, dL, dM, dN int32
	var bN, dO, bO, g, dP, R, aw, bP, S, dQ, T, bQ, ax, dR, dS, dT int32
	var ay, bR, bS, bT, bU, dU, dV, aV, bV, dW, dX, F, dY, U, aW, bW int32
	var dZ, d0, d1, bX, bY, bZ, d2, G, d3, n, b0, d4, d5, b1, d6, d7 int32
	var d8, ad, az, b2, aA, l, aX, d9, L, aY, ea, eb, ec, b3, b4, V int32
	var ed, b5, b6, ee, b7, ef, b8, b9, eg, ca, cb, cc, eh, ae, cd, ce int32
	var cf, aB, aC, aD, k, aE, ei, d, ej, ek, aF, el, cg, ch, aZ, em int32
	var a0, ci, en, cj, ck, eo, ep, cl, aG, eq, er, es, et, W, cm, cn int32
	var eu, ev, ew, ex, X, aH, co, ey, H, aI, cp, ez, cq, h, eA, aJ int32
	var eB, o, af, cr, cs, x, ct, cu int32
	var cv, cw, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, cx, eM, eN, eO int64
	var eP, eQ, cy, y, p, q, r, s, t, u, v, I, w, z, J, cz int64
	var a1, cA, ag, eR, cB, cC, a2, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg int64
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, cD, cE, fq, fr, fs, ft, cF int64
	var a3, fu, fv, fw, fx, fy, fz, cG, fA, fB, fC, fD, fE, fF, fG, fH int64
	var fI, fJ, fK, fL, cH int64
	_, _, _ = cR, dh, eg
	cI = m.G0
	b = cI - 208
	m.G0 = b
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a4 == 2 {
		goto e
	}
	Fn10725(m, b+120, l2, l3)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cJ != -1 {
		goto K
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if cK != 0 {
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cL == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aK) < uint32(a5) {
		a7 = aK
		goto r
	}
	cM = m.G0
	A = cM - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aK
	cv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = cv | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cv | base.I64_extend_i32_u(A+12)
	Fn8594(m, 16778292, A+16, 19575780)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 208
	return
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aM == 0 {
		goto f
	}
	Fn10724(m, b+120, l2, l3)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cP != -1 {
		goto M
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if cQ == 2 {
		goto N
	}
	if ah < 0 {
		goto O
	}
	a8 = 2
P:
	switch a8 {
	case 0, 1:
		goto d
	case 2:
		goto Q
	default:
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ba
	if ba != 0 {
		goto d
	}
	Fn2144(m, Y)
	a = m.M
d:
	i = Fn12723(m, 72)
	a = m.M
	if i == 0 {
		goto R
	}
	if l3 == 0 {
		aN = 1
		goto s
	}
	ai = Fn12723(m, l3)
	a = m.M
	if ai == 0 {
		goto S
	}
	if l3 == 0 {
		aN = ai
		goto s
	}
	base.MemoryCopy(m, ai, l2, l3)
	aN = ai
s:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(i))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = -1
	cR = 0
	eC = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = eC
	eD = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = eD
	eE = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = eE
	eF = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = eF
	eG = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	Fn9637(m, b)
	a = m.M
f:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cW == 0 {
		goto t
	}
	bg = Fn10597(m, l1+64, l2, l3)
	a = m.M
	if bg == 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(bh) <= uint32(aQ) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cX + aQ<<2
	goto a
U:
	cO = m.G0
	B = cO - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aL
	cw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = cw | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = cw | base.I64_extend_i32_u(B+12)
	Fn8594(m, 16778292, B+16, 19575796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn9637(m, b+120)
	a = m.M
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cN + a7<<2
	goto a
L:
	if a4&1 == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(a6) <= uint32(aL) {
		goto U
	}
	a7 = aL
	goto r
u:
	Fn10596(m, b+120, b+8)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bb == -1 {
		goto V
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eO
	cS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb
	goto a
S:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eL
	cx = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b))) = cx
	if base.I32_wrap_i64(cx) == -1 {
		goto u
	}
	Fn9637(m, b)
	a = m.M
	goto f
N:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto u
Q:
	if ah == 0 {
		goto d
	}
	Fn12726(m, Y)
	a = m.M
	goto d
O:
	a8 = ah ^ -2147483648
	goto P
V:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if cT == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eQ = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	cy = *(*int64)(unsafe.Add(a, uint32(b)+128))
	y = eQ ^ cy
	p = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	u = 4278190080
	v = 8
	I = (y<<(uint(p)%64) | y&q<<(uint(r)%64) | (y&s<<(uint(t)%64) | y&u<<(uint(v)%64)) | (int64(uint64(y)>>(uint(v)%64))&u | int64(uint64(y)>>(uint(t)%64))&s | (int64(uint64(y)>>(uint(r)%64))&q | int64(uint64(y)>>(uint(p)%64))))) * -6364136223846793006
	w = I<<(uint(p)%64) | I&q<<(uint(r)%64) | (I&s<<(uint(t)%64) | I&u<<(uint(v)%64)) | (int64(uint64(I)>>(uint(v)%64))&u | int64(uint64(I)>>(uint(t)%64))&s | (int64(uint64(I)>>(uint(r)%64))&q | int64(uint64(I)>>(uint(p)%64)))) ^ y*3278503208170049880
	z = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	J = (w<<(uint(p)%64) | w&q<<(uint(r)%64) | (w&s<<(uint(t)%64) | w&u<<(uint(v)%64)) | (int64(uint64(w)>>(uint(v)%64))&u | int64(uint64(w)>>(uint(t)%64))&s | (int64(uint64(w)>>(uint(r)%64))&q | int64(uint64(w)>>(uint(p)%64))))) * (z ^ -1)
	cz = base.I64_rotl(J<<(uint(p)%64)|J&q<<(uint(r)%64)|(J&s<<(uint(t)%64)|J&u<<(uint(v)%64))|(int64(uint64(J)>>(uint(v)%64))&u|int64(uint64(J)>>(uint(t)%64))&s|(int64(uint64(J)>>(uint(r)%64))&q|int64(uint64(J)>>(uint(p)%64))))^w*(z<<(uint(p)%64)|z&q<<(uint(r)%64)|(z&s<<(uint(t)%64)|z&u<<(uint(v)%64))|(int64(uint64(z)>>(uint(v)%64))&u|int64(uint64(z)>>(uint(t)%64))&s|(int64(uint64(z)>>(uint(r)%64))&q|int64(uint64(z)>>(uint(p)%64))))), w)
	aj = aO & base.I32_wrap_i64(cz)
	bc = 0
W:
	a1 = *(*int64)(unsafe.Add(a, uint32(aM+aj)))
	cA = a1 ^ int64(uint64(cz)>>25)&127*72340172838076673
	ag = (cA ^ -1) & (cA + -72340172838076673) & -9187201950435737472
X:
	if ag == 0 {
		goto Y
	}
	bd = aM - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ag)))>>3)+aj)&aO<<4
	eR = *(*int64)(unsafe.Add(a, uint32(bd+-16)))
	if cy != eR {
		ag = (ag + -1) & ag
		goto X
	}
	aP = *(*int32)(unsafe.Add(a, uint32(bd+-8)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(be) <= uint32(aP) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cU + aP<<2
	goto a
aa:
	cV = m.G0
	C = cV - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aP
	cB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cB | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cB | base.I64_extend_i32_u(C+12)
	Fn8594(m, 16778292, C+16, 19575812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	goto aa
Y:
	if a1&(a1<<1)&-9187201950435737472 != 0 {
		goto f
	}
	bf = bc + 8
	aj = (aj + bf) & aO
	bc = bf
	goto W
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if ak != 0 {
		goto ab
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if cZ == -1 {
		goto ac
	}
	if -1 < l3 {
		goto ad
	}
	c0 = 0
	c1 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, c1, 16907809)
	a = m.M
	Z = c0
g:
	if Z != 0 {
		ab = Z
		goto v
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cY = m.G0
	D = cY - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aQ
	cC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cC | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cC | base.I64_extend_i32_u(D+12)
	Fn8594(m, 16778292, D+16, 19575828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ct = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ct {
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cu
	if cu != 0 {
		goto a
	}
	Fn2144(m, x)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	cr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cr {
		goto a
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cs
	if cs != 0 {
		goto a
	}
	Fn2144(m, af)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aX = b + 120
	d9 = m.G0
	L = d9 - 16
	m.G0 = L
	aY = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if aY == 20193232 {
		goto i
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aY+84)))
	if ea&536870912 != 0 {
		goto i
	}
	eb = Fn2627(m, aY, 20193232)
	a = m.M
	if eb != 0 {
		goto i
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aD = -1
x:
	m.G0 = L + 16
	if aD < 0 {
		goto ae
	}
	if aD == 0 {
		af = l
		goto h
	}
	k = b + 120
	aE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ei = m.G0
	d = ei - 80
	m.G0 = d
	Fn9706(m, d+8, aE)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	fu = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if fu != 1 {
		goto af
	}
	fv = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = fx
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a3
	aZ = 1
y:
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	m.G0 = d + 80
	em = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if em == 1 {
		goto ag
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(ci) <= uint32(a0) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	en = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = en + a0<<2
	cj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cj {
		x = l
		goto b
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ck
	if ck != 0 {
		x = l
		goto b
	}
	Fn2144(m, aE)
	a = m.M
	x = l
	goto b
j:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if b2 == 0 {
		af = az
		goto h
	}
	aA = b2
	l = az
	goto w
ac:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if b0 == 0 {
		goto ai
	}
	if -1 < l3 {
		goto aj
	}
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, d5, 16907809)
	a = m.M
	ad = d4
k:
	if ad != 0 {
		aA = b0
		l = ad
		goto w
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ft
	d3 = m.G0
	n = d3 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(n))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 88
	cF = 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cF)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cF)%64) | base.I64_extend_i32_u(n)
	Fn8594(m, 16780435, n+16, 19575876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	d2 = m.G0
	G = d2 - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aU
	cE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = cE | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = cE | base.I64_extend_i32_u(G+12)
	Fn8594(m, 16778292, G+16, 19575844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if bI == 0 {
		az = ab
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	at = b + 48
	E = b + 128
	au = dC
	bJ = bI << 3
an:
	dD = *(*int32)(unsafe.Add(a, uint32(au)))
	ac = Fn2159(m, dD, ab, 2)
	a = m.M
	if ac != 0 {
		goto ao
	}
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	bK = dF + 88
	av = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = dE
	if av == 0 {
		goto ap
	}
	dG = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dH = *(*int32)(unsafe.Add(a, _consts[61]))
	if dH == 2 {
		goto aq
	}
	dI = 0
	dJ = m.G0
	Q = dJ - 16
	m.G0 = Q
	bL = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dI
	bM = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b + 207
	dK = *(*int32)(unsafe.Add(a, _consts[61]))
	if dK != 2 {
		goto ar
	}
	Fn4273(m, bM)
	a = m.M
	dL = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bL
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if dM == dL {
		goto z
	}
	Fn8563(m)
	a = m.M
z:
	m.G0 = Q + 16
aq:
	dN = *(*int32)(unsafe.Add(a, _consts[62]))
	if dG == dN {
		goto as
	}
	bN = 0
	dO = m.G0
	bO = 48
	g = dO - bO
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = av
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bN)
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(dP)
	Fn11411(m, g+36, g+47)
	a = m.M
	fa = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(E))) = fd
	m.G0 = g + bO
	fe = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fh
at:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(at))) = fl
au:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dY == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aW == 0 {
		goto av
	}
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	if bW == 0 {
		goto aw
	}
	m.T0[bW].(func(*base.Module, int32))(m, aW)
	a = m.M
aw:
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if dZ != 0 {
		Fn12726(m, aW)
		a = m.M
	}
c:
	bZ = bJ + -8
	if bZ == 0 {
		az = ab
		goto j
	}
	au = au + 8
	bJ = bZ
	goto an
ab:
	if -1 < l3 {
		goto ax
	}
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, c6, 16907809)
	a = m.M
	e = c5
l:
	if e == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	aR = b + 84
	da = m.G0
	K = da - 16
	m.G0 = K
	aS = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if aS == 20193232 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(aS+84)))
	if db&536870912 != 0 {
		goto m
	}
	dc = Fn2627(m, aS, 20193232)
	a = m.M
	if dc != 0 {
		goto m
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	an = -1
A:
	m.G0 = K + 16
	if an < 0 {
		goto ay
	}
	if an == 0 {
		goto B
	}
	j = b + 120
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dj = m.G0
	c = dj - 80
	m.G0 = c
	Fn9706(m, c+8, ao)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	eS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if eS != 1 {
		goto az
	}
	eT = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = eV
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a2
	aT = 1
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	m.G0 = c + 80
	dn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if dn == 1 {
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(bz) <= uint32(aU) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	do = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = do + aU<<2
	bA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bA {
		x = e
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bB
	if bB != 0 {
		x = e
		goto b
	}
	Fn2144(m, ao)
	a = m.M
	x = e
	goto b
ad:
	if l2 != 0 {
		bi = 0
		c2 = Fn3050(m, l2, l3, 1, bi, bi)
		a = m.M
		Z = c2
		goto g
	}
	if l3 == 0 {
		Z = 20275416
		goto g
	}
	c3 = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, c4, 16907861)
	a = m.M
	Z = c3
	goto g
ax:
	if l2 != 0 {
		bj = 0
		c7 = Fn3050(m, l2, l3, 1, bj, bj)
		a = m.M
		e = c7
		goto l
	}
	if l3 == 0 {
		e = 20275416
		goto l
	}
	c8 = 0
	c9 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, c9, 16907861)
	a = m.M
	e = c8
	goto l
B:
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if dB == -1 {
		az = e
		goto j
	}
	ab = e
	goto v
ay:
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[0]))
	bC = dq + 88
	aq = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = dp
	if aq == 0 {
		goto aA
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ds = *(*int32)(unsafe.Add(a, _consts[61]))
	if ds == 2 {
		goto aB
	}
	dt = 0
	du = m.G0
	O = du - 16
	m.G0 = O
	bD = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = dt
	bE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b + 207
	dv = *(*int32)(unsafe.Add(a, _consts[61]))
	if dv != 2 {
		goto aC
	}
	Fn4273(m, bE)
	a = m.M
	dw = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bD
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if dx == dw {
		goto D
	}
	Fn8563(m)
	a = m.M
D:
	m.G0 = O + 16
aB:
	dy = *(*int32)(unsafe.Add(a, _consts[62]))
	if dr != dy {
		goto aD
	}
	Fn8570(m, aq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dd = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if dd != 20225472 {
		goto aE
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bk != -1 {
		bt = bk
		goto E
	}
aE:
	bl = Fn2165(m, e)
	a = m.M
	if bl != -1 {
		bt = bl
		goto E
	}
	N = Fn4125(m)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(N+4)))
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	if de == bm {
		goto aF
	}
	Fn4105(m, N)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	an = -1
	goto A
E:
	di = Fn1781(m, ak, e, bt, K+12)
	a = m.M
	if di != -3 {
		goto aG
	}
	al = 0
	am = -1
o:
	*(*int32)(unsafe.Add(a, uint32(aR))) = al
	an = am
	goto A
aF:
	bn = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if bn != 20193232 {
		goto aH
	}
	bp = 17036955
	bq = bm
aI:
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = N
	dh = Fn4103(m, bq, bp, K)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		goto n
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto n
	}
	Fn2144(m, N)
	a = m.M
	goto n
aH:
	df = Fn2627(m, bn, 20193232)
	a = m.M
	if df != 0 {
		goto aJ
	}
	bo = 17036996
aK:
	dg = *(*int32)(unsafe.Add(a, _consts[4]))
	bp = bo
	bq = dg
	goto aI
aJ:
	bo = 17036955
	goto aK
aG:
	aa = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aa == 0 {
		bu = 0
		al = bu
		am = bu
		goto o
	}
	bv = 1
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bw {
		al = aa
		am = bv
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bw + 1
	al = aa
	am = bv
	goto o
aL:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn8600(m, 20089860, 55, c+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if !(4294967295 < uint64(a2)) {
		*(*uint32)(unsafe.Add(a, uint32(j)+4)) = uint32(a2)
		aT = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	dk = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if dk != 0 {
		goto aM
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dl
	eW = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = eW
	ap = Fn12722(m, 12)
	a = m.M
	if ap == 0 {
		goto aL
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = dm
	eX = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(ap))) = eX
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ap
	by = 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = by
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(bx)
	aT = by
	goto C
F:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Fn8988(m, b+40)
	a = m.M
	goto B
aD:
	as = b + 128
	bG = 0
	dz = m.G0
	bH = 48
	f = dz - bH
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aq
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(bG)
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(dA)
	Fn11411(m, f+36, f+47)
	a = m.M
	eY = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(as))) = e1
	m.G0 = f + bH
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e5
	goto F
aA:
	P = b + 88
	ar = Fn12722(m, 8)
	a = m.M
	if ar != 0 {
		goto aN
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn11406(m, O+4)
	a = m.M
	goto D
aN:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(ar))) = 19765396
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+28)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bF)
	goto F
as:
	Fn8570(m, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	S = b + 40
	dQ = m.G0
	T = dQ - 48
	m.G0 = T
	bQ = Fn2163(m, ac)
	a = m.M
	if -1 < bQ {
		goto aO
	}
	ax = Fn4125(m)
	a = m.M
	if ax == 0 {
		goto aP
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dS = *(*int32)(unsafe.Add(a, _consts[61]))
	if dS == 2 {
		goto aQ
	}
	Fn8564(m, T+47)
	a = m.M
aQ:
	dT = *(*int32)(unsafe.Add(a, _consts[62]))
	if dR == dT {
		goto aR
	}
	Fn8565(m, T+8, ax)
	a = m.M
aS:
	ay = T + 8
	fm = *(*int64)(unsafe.Add(a, uint32(ay)+24))
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = fp
	bS = 1
aT:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bS)
	m.G0 = T + 48
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		goto G
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		goto G
	}
	Fn2144(m, ac)
	a = m.M
G:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if dU != 0 {
		goto au
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if dV == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(bV) <= uint32(aV) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dW + aV<<2
	x = ab
	goto b
ap:
	R = b + 88
	aw = Fn12722(m, 8)
	a = m.M
	if aw != 0 {
		goto aV
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn11406(m, Q+4)
	a = m.M
	goto z
aV:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aw))) = 19765396
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(R)+28)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bP)
	goto at
aR:
	Fn8570(m, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+1)) = uint8(base.B2i32(bQ != bR))
	bS = bR
	goto aT
aP:
	Fn8566(m, T+8)
	a = m.M
	goto aS
aU:
	dX = m.G0
	F = dX - 32
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bV
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aV
	cD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cD | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cD | base.I64_extend_i32_u(F+12)
	Fn8594(m, 16778292, F+16, 19575892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[48]))
	if !(d0 < d1) {
		Fn8601(m, U)
		a = m.M
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bX {
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bY
	if bY != 0 {
		goto c
	}
	Fn2144(m, U)
	a = m.M
	goto c
ai:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
aj:
	if l2 != 0 {
		b1 = 0
		d6 = Fn3050(m, l2, l3, 1, b1, b1)
		a = m.M
		ad = d6
		goto k
	}
	if l3 == 0 {
		ad = 20275416
		goto k
	}
	d7 = 0
	d8 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, d8, 16907861)
	a = m.M
	ad = d7
	goto k
ag:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fL
	eB = m.G0
	o = eB - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(o))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 19575860
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 88
	cH = 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cH)%64) | base.I64_extend_i32_u(o+8)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cH)%64) | base.I64_extend_i32_u(o)
	Fn8594(m, 16780435, o+16, 19575924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aJ = b + 168
	fE = *(*int64)(unsafe.Add(a, uint32(aJ)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(aJ)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fH
	Fn8988(m, b+40)
	a = m.M
	af = l
	goto h
aW:
	aI = b + 168
	cp = 0
	ez = m.G0
	cq = 48
	h = ez - cq
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(cp)
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(eA)
	Fn11411(m, h+36, h+47)
	a = m.M
	fA = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(aI)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(aI))) = fD
	m.G0 = h + cq
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 1
	goto H
ah:
	ey = m.G0
	H = ey - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a0
	cG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cG | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cG | base.I64_extend_i32_u(H+12)
	Fn8594(m, 16778292, H+16, 19575908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[0]))
	cl = ep + 88
	aG = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = eo
	if aG == 0 {
		goto aX
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	er = *(*int32)(unsafe.Add(a, _consts[61]))
	if er == 2 {
		goto aY
	}
	es = 0
	et = m.G0
	W = et - 16
	m.G0 = W
	cm = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = es
	cn = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = b + 207
	eu = *(*int32)(unsafe.Add(a, _consts[61]))
	if eu != 2 {
		goto aZ
	}
	Fn4273(m, cn)
	a = m.M
	ev = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = cm
	ew = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ew == ev {
		goto I
	}
	Fn8563(m)
	a = m.M
I:
	m.G0 = W + 16
aY:
	ex = *(*int32)(unsafe.Add(a, _consts[62]))
	if eq != ex {
		goto aW
	}
	Fn8570(m, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ec = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ec != 20225472 {
		goto a0
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if b3 != -1 {
		cc = b3
		goto J
	}
a0:
	b4 = Fn2165(m, l)
	a = m.M
	if b4 != -1 {
		cc = b4
		goto J
	}
	V = Fn4125(m)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(V+4)))
	b5 = *(*int32)(unsafe.Add(a, _consts[4]))
	if ed == b5 {
		goto a1
	}
	Fn4105(m, V)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aD = -1
	goto x
J:
	eh = Fn1781(m, aA, l, cc, L+12)
	a = m.M
	if eh != -3 {
		goto a2
	}
	aB = 0
	aC = -1
q:
	*(*int32)(unsafe.Add(a, uint32(aX))) = aB
	aD = aC
	goto x
a1:
	b6 = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if b6 != 20193232 {
		goto a3
	}
	b8 = 17036955
	b9 = b5
a4:
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = V
	eg = Fn4103(m, b9, b8, L)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cb
	if cb != 0 {
		goto p
	}
	Fn2144(m, V)
	a = m.M
	goto p
a3:
	ee = Fn2627(m, b6, 20193232)
	a = m.M
	if ee != 0 {
		goto a5
	}
	b7 = 17036996
a6:
	ef = *(*int32)(unsafe.Add(a, _consts[4]))
	b8 = b7
	b9 = ef
	goto a4
a5:
	b7 = 17036955
	goto a6
a2:
	ae = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if ae == 0 {
		cd = 0
		aB = cd
		aC = cd
		goto q
	}
	ce = 1
	cf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cf {
		aB = ae
		aC = ce
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cf + 1
	aB = ae
	aC = ce
	goto q
a7:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn8600(m, 20089860, 55, d+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if !(4294967295 < uint64(a3)) {
		*(*uint32)(unsafe.Add(a, uint32(k)+4)) = uint32(a3)
		aZ = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 64
	ej = Fn8815(m, d+8, 19642000, 38)
	a = m.M
	if ej != 0 {
		goto a8
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ek
	fy = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = fy
	aF = Fn12722(m, 12)
	a = m.M
	if aF == 0 {
		goto a7
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = el
	fz = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(aF))) = fz
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aF
	ch = 1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ch
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(cg)
	aZ = ch
	goto y
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	X = b + 168
	aH = Fn12722(m, 8)
	a = m.M
	if aH != 0 {
		goto a9
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn11406(m, W+4)
	a = m.M
	goto I
a9:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aH))) = 19765396
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+28)) = uint8(co)
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(co)
	goto H
}
func Fn10892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cx, b, a0, cy, w, cz, a1, cA, cB, j, a2, a3, cC, a4, cD, a5 int32
	var cE, a6, cF, a7, cG, cH, I, a8, cI, a9, ba, cJ, cK, N, cL, c int32
	var cM, l, bb, aD, cN, bc, cO, n, bd, be, cP, cQ, cR, cS, cT, cU int32
	var aE, cV, ai, bf, bg, bh, bi, cW, bj, q, cX, cY, bk, aj, cZ, c0 int32
	var c1, c2, O, bl, bm, c3, c4, c5, c6, ak, bn, c7, bo, g, c8, bp int32
	var bq, br, bs, c9, bt, bu, bv, da, db, dc, dd, x, aF, bw, bx, by int32
	var de, aG, bz, aH, aI, aJ, aK, aL, aM, bA, bB, o, Y, df, dg, f int32
	var e, Z, bC, aN, h, al, am, an, bD, dh, di, aO, dj, aP, bE, bF int32
	var dk, ao, aQ, bG, dl, aR, dm, aS, dn, aT, aa, ap, do, bH, ab, dp int32
	var dq, dr, ds, dt, du, dv, dw, dx, dy, P, aq, bI, ar, i, dz, D int32
	var dA, dB, bJ, bK, as, bL, bM, bN, aU, J, at, aV, aW, bO, bP, dC int32
	var Q, aX, dD, E, y, bQ, dE, dF, dG, bR, bS, dH, dI, dJ, F, G int32
	var H, aY, r, bT, bU, dK, s, bV, dL, dM, bW, dN, dO, dP, dQ, R int32
	var S, T, U, V, W, bX, bY, bZ, dR, dS, dT, k, b0, b1, dU, b2 int32
	var b3, b4, b5, b6, dV, t, u, v, z, A, B, C, K, b7, b8, L int32
	var b9, ca, au, av, cb, cc, cd, ce, cf, aw, ax, ay, az, aA, aB, aC int32
	var aZ, cg, X, ac, ad, ae, af, ag, ah, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, ch, ci, cj, ck, cl, d5, cm, cn, co int64
	var cp, cq, d6, d7, cr, cs, ct, cu, d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, eh, ei, ej, ek, el, p, d, em, en, eo, ep, eq, er, es, et int64
	var cv, eu, ev, cw, ew, ex int64
	cx = m.G0
	b = cx - 272
	m.G0 = b
	a0 = 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19580540
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(b))) = 19581915
	cy = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 271
	if cy != 2 {
		goto z
	}
	I = 20539196
A:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if a9 == 2 {
		goto B
	}
	ba = a9
C:
	if ba&1 == 0 {
		goto D
	}
	if a8&255 == 0 {
		goto E
	}
D:
	if a8&255 != 0 {
		goto l
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((cJ+-1)&255) {
		goto l
	}
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cK)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cM != 1 {
		goto F
	}
	l = Fn12723(m, 72)
	a = m.M
	if l == 0 {
		goto G
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
H:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	aD = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = d4
	cN = 0
	ch = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, _consts[142]))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, _consts[144]))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ch
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	Fn9637(m, b+40)
	a = m.M
	Fn10910(m, b+88, bc, c, cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cO == aD {
		goto I
	}
	n = Fn12723(m, 72)
	a = m.M
	if n == 0 {
		goto J
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
K:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	be = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = d5
	cP = 0
	cm = *(*int64)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = cm
	cn = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = cn
	co = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = co
	cp = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cm
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = be
	Fn9637(m, b+88)
	a = m.M
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d7
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cQ
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+105)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b+107))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	cb = cP
	cc = n
	cd = cR | cS<<16
	ce = cT
	cf = 1
L:
	X = cb
	ac = cc
	ad = 1
	ae = cd
	af = 0
	ag = ce
	ah = cf
e:
	dW = int32(uint32(X) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0+15))) = uint8(dW)
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ae<<8 | ag&255
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	ew = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ex
	dX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dX
d:
	m.G0 = b + 272
	return
m:
	if 1073741823 < aZ {
		X = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		ah = aC
		goto e
	}
	cg = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	if cg != 0 {
		X = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		ah = aC
		goto e
	}
	Fn2144(m, c)
	a = m.M
	X = aw
	ac = ax
	ad = ay
	ae = az
	af = aA
	ag = aB
	ah = aC
	goto e
f:
	cb = au
	cc = av
	cd = I
	ce = N
	cf = 1
	goto L
b:
	if cL&1 != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(v)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn10476(m, l0, I, b)
	a = m.M
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+135)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	*(*uint8)(unsafe.Add(a, uint32(b)+168)) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	dS = Fn10475(m, b+160, b+40)
	a = m.M
	if dS != 0 {
		goto O
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dT
	eu = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eu
	k = Fn12723(m, 72)
	a = m.M
	if k == 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b0 + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -2147483546
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	b1 = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b1
	ev = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = ev
	dU = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = dU
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = b1
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = b2
	if Y == -2 {
		goto R
	}
	if 4294967293 < uint32(Y+-1) {
		au = b2
		av = k
		goto f
	}
	Fn12726(m, o)
	a = m.M
	au = 0
	av = k
	goto f
n:
	if Y == -2 {
		goto S
	}
	if 4294967293 < uint32(Y+-1) {
		u = R
		v = S
		z = T
		A = U
		B = V
		C = W
		goto b
	}
	Fn12726(m, o)
	a = m.M
	u = R
	v = S
	z = T
	A = U
	B = V
	C = W
	goto b
o:
	if f != 16 {
		goto N
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+7))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(dL)
	dM = *(*int32)(unsafe.Add(a, uint32(e)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+135)) = dM
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bW
	dN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+81))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+138)))
	R = dO
	S = dQ
	T = dN
	U = bV
	V = dP
	W = bW
	goto n
T:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn8571(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dK = m.G0
	s = dK - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(s))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 271
	cv = 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cv)%64) | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cv)%64) | base.I64_extend_i32_u(s)
	Fn8594(m, 16780435, s+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn8570(m, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = Fn12723(m, 72)
	a = m.M
	if r == 0 {
		goto T
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bT {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bT + 1
Y:
	bU = -1
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = bU
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
Z:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	F = dI
	G = dH
	H = dJ
	goto c
p:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+184))
	E = 4
	y = Fn12723(m, E)
	a = m.M
	if y == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 1145656661
	if dD != 0 {
		goto aa
	}
	F = y
	G = 4
	H = E
	goto c
ab:
	i = b + 160
	dz = m.G0
	D = dz - 48
	m.G0 = D
	dA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+87)))
	if dB&16 != 0 {
		goto ac
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[55]))
	if 1073741823 < bJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = bJ + 1
ad:
	bK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bK + 1
ae:
	as = Fn12722(m, 8)
	a = m.M
	if as == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(as))) = q
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = as
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bM
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bL)
	aW = bM
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	m.G0 = D + 48
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto r
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto r
	}
	Fn2144(m, q)
	a = m.M
r:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dC != 1 {
		goto Z
	}
	goto p
s:
	ar = b + 232
	em = *(*int64)(unsafe.Add(a, uint32(ar)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = em
	en = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ep
	goto p
ag:
	P = b + 232
	aq = Fn12722(m, 8)
	a = m.M
	if aq != 0 {
		goto ah
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Y == -2 {
		goto ai
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = df
	e = o
aj:
	Z = b + 40
	if f == 0 {
		goto t
	}
	bC = f + -7
	if uint32(f) < uint32(bC) {
		goto ak
	}
	aN = bC
al:
	h = 0
am:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e+h))))
	am = base.I32_extend8_s(al)
	if am < 0 {
		goto an
	}
	if ((e+3)&-4-e-h)&3 != 0 {
		goto ao
	}
	if uint32(aN) <= uint32(h) {
		aa = h
		goto u
	}
	an = h
ap:
	bD = e + an
	dh = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	di = *(*int32)(unsafe.Add(a, uint32(bD)))
	if (dh|di)&-2139062144 != 0 {
		aa = an
		goto u
	}
	aO = an + 8
	if uint32(aO) < uint32(aN) {
		an = aO
		goto ap
	}
	aa = aO
u:
	if uint32(f) <= uint32(aa) {
		ab = aa
		goto g
	}
	ap = aa
aq:
	do = int32(*(*int8)(unsafe.Add(a, uint32(e+ap))))
	if do < 0 {
		ab = ap
		goto g
	}
	bH = ap + 1
	if f != bH {
		ap = bH
		goto aq
	}
t:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dp == 1 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10474(m, b+160, dq, dr)
	a = m.M
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if ds == 1 {
		goto o
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+173))
	du = *(*int32)(unsafe.Add(a, uint32(b)+169))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+167)))
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+165)))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+161))
	R = du
	S = dw
	T = dt
	U = dv
	V = dx
	W = dy
	goto n
F:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
as:
	Fn9641(m, b+160, c)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	br = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bs == -1 {
		goto at
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eh
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9
	bt = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bu = 8
	bv = *(*int32)(unsafe.Add(a, uint32(b)+176))
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = int32(uint32(bt) >> (uint(bu) % 32))
	ax = bq
	ay = br
	az = int32(uint32(bv) >> (uint(bu) % 32))
	aA = bs
	aB = bv
	aC = bt
	aZ = da
	goto m
E:
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aE+85))))
	if cV&2 == 0 {
		goto au
	}
	ai = *(*int32)(unsafe.Add(a, uint32(aE+440)))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bf {
		bj = ai
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf + 1
	q = ai
av:
	if q != 0 {
		goto ab
	}
	cX = 0
	cY = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = cY + 88
	aj = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = cX
	if aj == 0 {
		goto ag
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	c0 = *(*int32)(unsafe.Add(a, _consts[61]))
	if c0 == 2 {
		goto aw
	}
	c1 = 0
	c2 = m.G0
	O = c2 - 16
	m.G0 = O
	bl = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = c1
	bm = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = b + 271
	c3 = *(*int32)(unsafe.Add(a, _consts[61]))
	if c3 != 2 {
		goto ax
	}
	Fn4273(m, bm)
	a = m.M
	c4 = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = bl
	c5 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if c5 == c4 {
		goto w
	}
	Fn8563(m)
	a = m.M
w:
	m.G0 = O + 16
aw:
	c6 = *(*int32)(unsafe.Add(a, _consts[62]))
	if cZ == c6 {
		goto X
	}
	ak = b + 232
	bn = 0
	c7 = m.G0
	bo = 48
	g = c7 - bo
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aj
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bn)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bn)
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(c8)
	Fn11411(m, g+36, g+47)
	a = m.M
	ec = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(ak))) = ef
	m.G0 = g + bo
	goto s
ay:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = cu
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = ct
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = cs
	ea = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = cr
	eb = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eb
	cU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cU
	goto d
z:
	w = b + 160
	cz = 20539192
	a1 = b + 88
	cA = 0
	cB = m.G0
	j = cB - 64
	m.G0 = j
	a2 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = cA
	a3 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a2
	dY = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(j))) = dY
	cC = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cC
	a4 = 20539196
	cD = *(*int32)(unsafe.Add(a, _consts[139]))
	if cD != 2 {
		goto az
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = a4
	Fn4273(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[48])) = a2
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if cE == a5 {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = j + 64
	cG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cG != 0 {
		goto ay
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	I = cH
	goto A
az:
	Fn9145(m, j+24, cz, j)
	a = m.M
	dZ = *(*int64)(unsafe.Add(a, uint32(j)+24))
	if dZ == 1 {
		d0 = *(*int64)(unsafe.Add(a, uint32(j)+56))
		*(*int64)(unsafe.Add(a, uint32(w)+32)) = d0
		d1 = *(*int64)(unsafe.Add(a, uint32(j)+48))
		*(*int64)(unsafe.Add(a, uint32(w)+24)) = d1
		d2 = *(*int64)(unsafe.Add(a, uint32(j)+40))
		*(*int64)(unsafe.Add(a, uint32(w)+16)) = d2
		d3 = *(*int64)(unsafe.Add(a, uint32(j)+32))
		*(*int64)(unsafe.Add(a, uint32(w)+8)) = d3
		*(*int32)(unsafe.Add(a, uint32(w))) = 1
		goto i
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	cF = *(*int32)(unsafe.Add(a, _consts[150]))
	if cF != 0 {
		goto aA
	}
	a7 = a6
aB:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = a7
	goto i
aA:
	a7 = a4
	goto aB
B:
	ba = cI
	goto C
v:
	q = bj
	goto av
au:
	bg = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	bh = Fn12692(m, bg, 46)
	a = m.M
	if bh != 0 {
		goto aC
	}
	bi = bg
aD:
	cW = Fn3052(m, bi)
	a = m.M
	bj = cW
	goto v
aC:
	bi = bh + 1
	goto aD
ax:
	Fn11406(m, O+4)
	a = m.M
	goto w
at:
	Fn10474(m, b+160, br, bq)
	a = m.M
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if db != 1 {
		goto aE
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	dc = Fn10475(m, b+40, b+132)
	a = m.M
	if dc != 0 {
		goto W
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dd
	ek = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ek
	x = Fn12723(m, 72)
	a = m.M
	if x == 0 {
		goto V
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		bx = aF
		goto aF
	}
	bw = aF + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	bx = bw
aF:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = -2147483546
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = c
	by = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	el = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(x)+20)) = el
	de = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = de
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = by
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = aG
	bz = 1
	aw = aG
	ax = x
	ay = bz
	az = I
	aA = aG
	aB = N
	aC = bz
	aZ = bx
	goto m
aE:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+173))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+169))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+167)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+165)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+161))
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		u = aI
		v = aK
		z = aH
		A = aJ
		B = aL
		C = aM
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		u = aI
		v = aK
		z = aH
		A = aJ
		B = aL
		C = aM
		goto b
	}
	Fn2144(m, c)
	a = m.M
	u = aI
	v = aK
	z = aH
	A = aJ
	B = aL
	C = aM
	goto b
ai:
	dg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = dg
	e = o + 16
	goto aj
ak:
	aN = 0
	goto al
g:
	if uint32(ab) < uint32(f) {
		h = ab
		goto am
	}
	goto t
ao:
	ab = h + 1
	goto g
an:
	p = 1103806595072
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[151]))))
	switch dj + -2 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	default:
		d = p
	}
a:
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = d | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	goto ar
j:
	ab = aT + 1
	goto g
h:
	aS = h + 2
	if uint32(f) <= uint32(aS) {
		d = 0
		goto a
	}
	dn = int32(*(*int8)(unsafe.Add(a, uint32(e+aS))))
	if dn <= -65 {
		aT = aS
		goto j
	}
	d = 2203318222848
	goto a
aJ:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(e+bF))))
	switch al + -240 {
	case 0:
		goto aK
	default:
	case 4:
		goto aL
	}
	if 2 < uint32((am+15)&255) {
		d = p
		goto a
	}
	if aQ < -64 {
		goto k
	}
	d = p
	goto a
aM:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(e+bE))))
	switch al + -224 {
	case 0:
		goto aN
	default:
	case 13:
		goto aO
	}
	if uint32((am+31)&255) < 12 {
		goto aP
	}
	if am&-2 != -18 {
		d = p
		goto a
	}
	if ao < -64 {
		goto h
	}
	d = p
	goto a
aQ:
	dk = int32(*(*int8)(unsafe.Add(a, uint32(e+aP))))
	if -65 < dk {
		d = p
		goto a
	}
	aT = aP
	goto j
aI:
	bF = h + 1
	if uint32(bF) < uint32(f) {
		goto aJ
	}
	d = 0
	goto a
aH:
	bE = h + 1
	if uint32(bE) < uint32(f) {
		goto aM
	}
	d = 0
	goto a
aG:
	aP = h + 1
	if uint32(aP) < uint32(f) {
		goto aQ
	}
	d = 0
	goto a
aO:
	if -97 < ao {
		d = p
		goto a
	}
	goto h
aN:
	if ao&-32 == -96 {
		goto h
	}
	d = p
	goto a
aP:
	if ao < -64 {
		goto h
	}
	d = p
	goto a
k:
	bG = h + 2
	if uint32(bG) < uint32(f) {
		goto aR
	}
	d = 0
	goto a
aL:
	if -113 < aQ {
		d = p
		goto a
	}
	goto k
aK:
	if uint32((aQ+112)&255) < 48 {
		goto k
	}
	d = p
	goto a
aR:
	dl = int32(*(*int8)(unsafe.Add(a, uint32(e+bG))))
	if !(dl <= -65) {
		d = 2203318222848
		goto a
	}
	aR = h + 3
	if uint32(f) <= uint32(aR) {
		d = 0
		goto a
	}
	dm = int32(*(*int8)(unsafe.Add(a, uint32(e+aR))))
	if dm < -64 {
		aT = aR
		goto j
	}
	d = 3302829850624
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aq))) = 19765396
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+28)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bI)
	goto s
aS:
	Fn8633(m, 1, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = 0
	bN = Fn3114(m, q, D+44)
	a = m.M
	if bN == 0 {
		Fn8616(m, D+8)
		a = m.M
		eq = *(*int64)(unsafe.Add(a, uint32(D)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = eq
		aU = D + 16
		er = *(*int64)(unsafe.Add(a, uint32(aU)))
		*(*int64)(unsafe.Add(a, uint32(i)+16)) = er
		es = *(*int64)(unsafe.Add(a, uint32(aU)+8))
		*(*int64)(unsafe.Add(a, uint32(i)+24)) = es
		et = *(*int64)(unsafe.Add(a, uint32(aU)+16))
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = et
		aW = 1
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(D)+44))
	if J != 0 {
		goto aT
	}
	aV = 1
x:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
	aW = 0
	goto q
aT:
	at = Fn12722(m, J)
	a = m.M
	if at == 0 {
		goto aS
	}
	if J == 0 {
		aV = at
		goto x
	}
	base.MemoryCopy(m, at, bN, J)
	aV = at
	goto x
aa:
	if aX == 0 {
		goto aU
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bQ == 0 {
		goto aV
	}
	m.T0[bQ].(func(*base.Module, int32))(m, aX)
	a = m.M
aV:
	dE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if dE != 0 {
		goto aW
	}
	F = y
	G = 4
	H = E
	goto c
aU:
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[48]))
	if dF < dG {
		goto aX
	}
	Fn8601(m, Q)
	a = m.M
	F = y
	G = 4
	H = E
	goto c
aW:
	Fn12726(m, aX)
	a = m.M
	F = y
	G = 4
	H = E
	goto c
aX:
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if !(bR <= 1073741823) {
		F = y
		G = 4
		H = E
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bS
	if bS != 0 {
		F = y
		G = 4
		H = E
		goto c
	}
	Fn2144(m, Q)
	a = m.M
	F = y
	G = 4
	H = E
	goto c
S:
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		u = R
		v = S
		z = T
		A = U
		B = V
		C = W
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bY
	if bY != 0 {
		u = R
		v = S
		z = T
		A = U
		B = V
		C = W
		goto b
	}
	Fn2144(m, o)
	a = m.M
	u = R
	v = S
	z = T
	A = U
	B = V
	C = W
	goto b
y:
	au = 0
	av = k
	goto f
P:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	dV = m.G0
	t = dV - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(t))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b + 271
	cw = 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(cw)%64) | base.I64_extend_i32_u(t+8)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(cw)%64) | base.I64_extend_i32_u(t)
	Fn8594(m, 16780435, t+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto y
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto y
	}
	Fn2144(m, o)
	a = m.M
	b5 = 0
	b6 = 1
	X = b5
	ac = k
	ad = b6
	ae = I
	af = b5
	ag = N
	ah = b6
	goto e
M:
	if N == int32(uint32(v&240)>>4) {
		goto aY
	}
	K = Fn12723(m, 72)
	a = m.M
	if K == 0 {
		goto aZ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b7 + 1
a0:
	b8 = -1
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = b8
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = 2147483751
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(K))) = b8
	au = 0
	av = K
	goto f
a1:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(v)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if u&192 == 128 {
		Fn10476(m, l0, I, b)
		a = m.M
		goto d
	}
	L = Fn12723(m, 72)
	a = m.M
	if L == 0 {
		goto a1
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
a2:
	ca = -1
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = ca
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = 2147483751
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(L))) = ca
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
}
func Fn12291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var di, Z, d, dj, dk, ak, D, aI, g, q, e, r, h, aa, dl, bv int32
	var aJ, dm, bw, dn, T, t, bx, by, do, dp, dq, aK, dr, ds, bz, dt int32
	var aL, du, aM, al, dv, E, aN, bA, bB, dw, bC, bD, aO, aP, dx, dy int32
	var dz, dA, w, ab, dB, am, dC, bE, bF, dD, dE, ac, aQ, dF, bG, dG int32
	var dH, bH, dI, dJ, an, ao, dK, F, aR, bI, bJ, dL, bK, bL, aS, aT int32
	var dM, dN, dO, dP, bM, dQ, dR, x, y, z, bN, bO, bP, bQ, dS, bR int32
	var G, aU, U, bS, dT, aV, b, bT, k, f, ap, c, dU, dV, aq, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, bU, d9, ea, eb int32
	var bV, aW, aX, V, ec, ad, ae, ed, bW, ee, H, aY, bX, bY, ef, bZ int32
	var b0, aZ, a0, eg, eh, ei, ej, ek, b1, b2, el, b3, I, em, ar, en int32
	var J, a1, b4, b5, eo, b6, b7, a2, a3, ep, eq, er, es, as, b8, et int32
	var eu, a4, ev, K, a5, b9, ca, ew, cb, cc, a6, a7, ex, ey, ez, eA int32
	var eB, cd, ce, eC, a8, cf, cg, eD, eE, ch, eF, A, eG, eH, at, eI int32
	var L, a9, ci, cj, eJ, ck, cl, ba, bb, eK, eL, eM, eN, eO, cm, cn int32
	var eP, eQ, l, au, co, eR, bc, n, cp, bd, cq, cr, av, cs, be, bf int32
	var ct, cu, eS, cv, N, cw, cx, cy, eT, cz, eU, cA, cB, af, cC, eV int32
	var cD, cE, cF, eW, W, ag, eX, bg, cG, cH, cI, cJ, cK, bh, eY, cL int32
	var cM, cN, cO, eZ, cP, aw, cQ, ax, cR, o, e0, cS, e1, e2, e3, ah int32
	var s, O, e4, cT, cU, cV, e5, ay, e6, u, e7, cW, e8, e9, fa, P int32
	var fb, fc, fd, az, fe, Q, bi, cX, cY, ff, cZ, c0, bj, bk, fg, fh int32
	var fi, fj, c1, fk, fl, i, j, p, aA, c2, aB, c3, fm, ai, c4, bl int32
	var X, v, fn, aC, fo, R, bm, c5, c6, fp, c7, c8, bn, bo, fq, fr int32
	var fs, ft, fu, bp, fv, aD, B, aj, fw, c9, bq, fx, da, fy, aE, aF int32
	var aG, Y, fz, db, fA, S, br, dc, dd, fB, de, df, bs, bt, fC, fD int32
	var fE, fF, fG, fH, aH, dg, bu, fI, C int32
	var dh int64
	di = m.G0
	Z = di - 16
	m.G0 = Z
	d = l4 + 1
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	ak = l2 & 255
	D = l5
	aI = dj
	g = dk
Q:
	if D != l6 {
		goto R
	}
	bN = D
	bO = D
	bP = 0
	bQ = aI
S:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	Fn12292(m, l1, bN, bP, 0, dS, l2)
	a = m.M
	bR = bO
	G = bQ
T:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(U) < uint32(G) {
		goto U
	}
	bS = 0
	if G == bS {
		goto i
	}
	if G == U {
		goto i
	}
	dT = int32(*(*int8)(unsafe.Add(a, uint32(aU+G))))
	if -65 < dT {
		goto i
	}
U:
	Fn11158(m, aU, U, G, U, 20105668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if l2&255 != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l4 != 0 {
		goto W
	}
	if p != 0 {
		goto X
	}
	aB = 1
Y:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c3
	if p == c3 {
		X = aB
		v = p
		goto u
	}
	base.MemoryCopy(m, aB, aA, p)
	X = aB
	v = p
u:
	fn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fn != l4 {
		bp = aA
		goto v
	}
	aC = 1
	fo = m.G0
	R = fo - 16
	m.G0 = R
	bm = aC + l4
	if uint32(aC) <= uint32(bm) {
		goto Z
	}
	c5 = 0
	Fn8633(m, c5, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	c = f + k
	switch k ^ -1 + bT {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	default:
		i = b
		j = g
	case 5:
		goto ae
	}
a:
	if ap != 0 {
		D = aV
		aI = i
		g = j
		goto Q
	}
af:
	goto V
i:
	aV = bR
	b = U
	bT = U
	k = G
	f = aU
	ap = bS
	goto w
ag:
	Fn11158(m, aQ, ac, d, ac, 20105764)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	q = D
	e = D
	r = l6 - D
	h = aI
ah:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if aa <= -1 {
		goto ai
	}
	T = aa & 255
	t = e + 1
k:
	switch T + -9 {
	case 0, 1, 4:
		goto aj
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53:
		goto d
	case 26:
		goto ak
	case 38:
		goto al
	case 54:
		goto am
	default:
	}
	if T != 92 {
		goto d
	}
	if ak == 2 {
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bx&255 == 2 {
		goto d
	}
	Fn12292(m, l1, q, r, l6-e, bx, l2)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if by == 0 {
		goto an
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+20))
	m.T0[dp].(func(*base.Module, int32, int32))(m, by, 0)
	a = m.M
an:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dq != aK {
		w = aK
		goto l
	}
	aM = aK
ao:
	al = 1
	dv = m.G0
	E = dv - 16
	m.G0 = E
	aN = al + aM
	if uint32(al) <= uint32(aN) {
		goto ap
	}
	bA = 0
	Fn8633(m, bA, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bN = x
	bO = t
	bP = y
	bQ = z
	goto S
ai:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bv = dl & 63
	aJ = aa & 31
	if !(4294967263 < uint32(aa)) {
		T = aJ<<6 | bv
		t = e + 2
		goto k
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bw = bv<<6 | dm&63
	if !(4294967280 <= uint32(aa)) {
		T = bw | aJ<<12
		t = e + 3
		goto k
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	T = bw<<6 | dn&63 | aJ<<18&1835008
	t = e + 4
	goto k
e:
	if t != l6 {
		q = x
		e = t
		r = y
		h = z
		goto ah
	}
	goto aq
d:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bF == 0 {
		goto ar
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+20)))
	Fn12284(m, bF, dE, T, t, l6)
	a = m.M
ar:
	if ak != 0 {
		x = q
		y = r
		z = h
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ac) <= uint32(l4) {
		x = q
		y = r
		z = h
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ac) <= uint32(d) {
		goto as
	}
	dF = int32(*(*int8)(unsafe.Add(a, uint32(aQ+d))))
	if dF < -64 {
		goto ag
	}
as:
	if ac-d != 2 {
		x = q
		y = r
		z = h
		goto e
	}
	bG = aQ + d
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if 25 < uint32((dG&223+-65)&255) {
		x = q
		y = r
		z = h
		goto e
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	if dH != 58 {
		x = q
		y = r
		z = h
		goto e
	}
	bH = l6 - e
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	Fn12292(m, l1, q, r, bH, dI, 0)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dJ != an {
		goto x
	}
	ao = 1
	dK = m.G0
	F = dK - 16
	m.G0 = F
	aR = ao + an
	if uint32(ao) <= uint32(aR) {
		goto at
	}
	bI = 0
	Fn8633(m, bI, bI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dB = 47
	*(*uint8)(unsafe.Add(a, uint32(ab+w))) = uint8(dB)
	am = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	if uint32(w) < uint32(h) {
		goto au
	}
	if h != 0 {
		goto av
	}
	bE = 0
aw:
	aV = t
	b = am
	bT = w
	k = bE
	f = ab
	ap = 1
	goto w
y:
	Fn12292(m, l1, q, r, l6-e, 0, l2)
	a = m.M
	bR = e
	G = h
	goto T
am:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if du != 0 {
		goto d
	}
	goto y
al:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bz == 2 {
		goto d
	}
	Fn12292(m, l1, q, r, l6-e, bz, l2)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dt == aL {
		aM = aL
		goto ao
	}
	w = aL
	goto l
aj:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	Fn12292(m, l1, q, r, l6-e, ds, l2)
	a = m.M
	x = t
	y = l6 - t
	z = h
	goto e
ak:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if dr != 0 {
		goto d
	}
	goto y
ax:
	w = aM
	goto l
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = 8
	bD = bB << 1
	if uint32(aN) < uint32(bD) {
		goto ay
	}
	aO = aN
az:
	if uint32(aO) < uint32(bC) {
		goto aA
	}
	aP = aO
aB:
	Fn12274(m, E+4, bB, dw, aP, al, al)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if dx != 1 {
		goto aC
	}
	dy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn8633(m, dy, dz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	aO = bD
	goto az
aA:
	aP = bC
	goto aB
aC:
	dA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dA
	m.G0 = E + 16
	goto ax
aD:
	Fn11158(m, ab, am, h, w, 20105684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn11158(m, ab, am, h, w, 20105684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dC = int32(*(*int8)(unsafe.Add(a, uint32(ab+h))))
	if dC <= -65 {
		goto aD
	}
	bE = h
	goto aw
x:
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an + bM
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = 47
	*(*uint8)(unsafe.Add(a, uint32(dQ+an))) = uint8(dR)
	x = e
	y = bH
	z = h + bM
	goto e
at:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = 8
	bL = bJ << 1
	if uint32(aR) < uint32(bL) {
		goto aE
	}
	aS = aR
aF:
	if uint32(aS) < uint32(bK) {
		goto aG
	}
	aT = aS
aH:
	Fn12274(m, F+4, bJ, dL, aT, ao, ao)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if dM != 1 {
		goto aI
	}
	dN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn8633(m, dN, dO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	aS = bL
	goto aF
aG:
	aT = bK
	goto aH
aI:
	dP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dP
	m.G0 = F + 16
	goto x
b:
	if uint32(k) <= uint32(b) {
		goto aJ
	}
	l = b
aK:
	if l != 0 {
		goto aL
	}
	o = 0
c:
	if o == l4 {
		goto z
	}
	if ak != 0 {
		goto f
	}
	if l4 == 0 {
		goto aM
	}
	if uint32(o) <= uint32(l4) {
		goto A
	}
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(f+l4))))
	if e0 < -64 {
		goto A
	}
aM:
	if o-l4 != 2 {
		goto f
	}
	cS = f + l4
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if 25 < uint32((e1&223+-65)&255) {
		goto f
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+1)))
	if e2 != 58 {
		goto f
	}
z:
	if ap == 0 {
		goto af
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto B
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb+P+-1))))
	if fc != 47 {
		goto B
	}
	i = P
	j = g
	goto a
m:
	if uint32(k) <= uint32(b) {
		goto aN
	}
	A = b
aO:
	if A == 0 {
		goto C
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(f+A+-1))))
	if eG != 47 {
		goto C
	}
	i = A
	j = g
	goto a
aP:
	if ak != 0 {
		i = b
		j = g
		goto a
	}
	if k != d {
		i = b
		j = g
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 25 < uint32((bV&223+-65)&255) {
		i = b
		j = g
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aW == 124 {
		goto aQ
	}
	if aW != 58 {
		i = b
		j = g
		goto a
	}
aQ:
	aX = base.I32_extend8_s(bV)
	if -1 < aX {
		V = aX
		goto aR
	}
	V = aX&31<<6 | aW&63
aR:
	if uint32(b) < uint32(d) {
		ad = b
		goto D
	}
	if d == 0 {
		goto n
	}
	if uint32(b) <= uint32(d) {
		goto n
	}
	ec = int32(*(*int8)(unsafe.Add(a, uint32(f+d))))
	if -65 < ec {
		goto n
	}
	Fn8594(m, 20105404, 97, 20105700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bU = c + 2
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if (d8^12837|(d9^101))&65535 == 0 {
		goto m
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if (ea^12837|(eb^69))&65535 == 0 {
		goto m
	}
	i = b
	j = g
	goto a
aa:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d7 != 46 {
		i = b
		j = g
		goto a
	}
	goto m
ad:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d3 == 778383909 {
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d4 == 776286757 {
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d5 == 1697785134 {
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d6 == 1160914222 {
		goto b
	}
	i = b
	j = g
	goto a
ae:
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = c + 4
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if dV^627388965|(dW^25906) == 0 {
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if dX^627388965|(dY^17714) == 0 {
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if dZ^625291813|(d0^25906) == 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if d1^625291813|(d2^17714) == 0 {
		goto b
	}
	i = b
	j = g
	goto a
ab:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if dU != 11822 {
		goto aP
	}
	goto b
D:
	if uint32(V) < 128 {
		goto aS
	}
	ae = 2
aT:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ae) <= uint32(ed-ad) {
		b1 = f
		goto E
	}
	bW = 1
	ee = m.G0
	H = ee - 16
	m.G0 = H
	aY = ae + ad
	if uint32(ae) <= uint32(aY) {
		goto aU
	}
	bX = 0
	Fn8633(m, bX, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	ad = d
	goto D
E:
	b2 = b1 + ad
	if uint32(V) <= 127 {
		b3 = V
		goto aV
	}
	el = V&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b2)+1)) = uint8(el)
	b3 = int32(uint32(V)>>6) | -64
aV:
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(b3)
	I = ae + ad
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	em = *(*int32)(unsafe.Add(a, uint32(l1)))
	if em != I {
		goto F
	}
	ar = 1
	en = m.G0
	J = en - 16
	m.G0 = J
	a1 = ar + I
	if uint32(ar) <= uint32(a1) {
		goto aW
	}
	b4 = 0
	Fn8633(m, b4, b4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ae = 1
	goto aT
aX:
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = ek
	goto E
aU:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = 8
	b0 = bY << 1
	if uint32(aY) < uint32(b0) {
		goto aY
	}
	aZ = aY
aZ:
	if uint32(aZ) < uint32(bZ) {
		goto a0
	}
	a0 = aZ
a1:
	Fn12274(m, H+4, bY, ef, a0, bW, bW)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if eg != 1 {
		goto a2
	}
	eh = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn8633(m, eh, ei)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	aZ = b0
	goto aZ
a0:
	a0 = bZ
	goto a1
a2:
	ej = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ej
	m.G0 = H + 16
	goto aX
F:
	as = I + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = as
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = 58
	*(*uint8)(unsafe.Add(a, uint32(b8+I))) = uint8(et)
	if ap != 0 {
		goto a3
	}
	a8 = as
a4:
	cf = 0
	if g&1 == cf {
		i = a8
		j = cf
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if cg == 0 {
		goto a5
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+20))
	m.T0[eE].(func(*base.Module, int32, int32))(m, cg, 5)
	a = m.M
a5:
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ch)
	i = a8
	j = ch
	goto a
aW:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b6 = 8
	b7 = b5 << 1
	if uint32(a1) < uint32(b7) {
		goto a6
	}
	a2 = a1
a7:
	if uint32(a2) < uint32(b6) {
		goto a8
	}
	a3 = a2
a9:
	Fn12274(m, J+4, b5, eo, a3, ar, ar)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ep != 1 {
		goto ba
	}
	eq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	er = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn8633(m, eq, er)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	a2 = b7
	goto a7
a8:
	a3 = b6
	goto a9
ba:
	es = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a3
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = es
	m.G0 = J + 16
	goto F
a3:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eu != as {
		cd = b8
		goto G
	}
	a4 = 1
	ev = m.G0
	K = ev - 16
	m.G0 = K
	a5 = I + 2
	if uint32(a4) <= uint32(a5) {
		goto bb
	}
	b9 = 0
	Fn8633(m, b9, b9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ce = I + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ce
	eC = 47
	*(*uint8)(unsafe.Add(a, uint32(cd+as))) = uint8(eC)
	a8 = ce
	goto a4
bc:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cd = eB
	goto G
bb:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = 8
	cc = ca << 1
	if uint32(a5) < uint32(cc) {
		goto bd
	}
	a6 = a5
be:
	if uint32(a6) < uint32(cb) {
		goto bf
	}
	a7 = a6
bg:
	Fn12274(m, K+4, ca, ew, a7, a4, a4)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ex != 1 {
		goto bh
	}
	ey = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn8633(m, ey, ez)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	a6 = cc
	goto be
bf:
	a7 = cb
	goto bg
bh:
	eA = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eA
	m.G0 = K + 16
	goto bc
aN:
	if k == 0 {
		goto o
	}
	if uint32(b) <= uint32(k) {
		goto o
	}
	eF = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if -65 < eF {
		goto o
	}
	Fn8594(m, 20105404, 97, 20105716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	A = k
	goto aO
C:
	eH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eH != A {
		cm = f
		goto H
	}
	at = 1
	eI = m.G0
	L = eI - 16
	m.G0 = L
	a9 = at + A
	if uint32(at) <= uint32(a9) {
		goto bi
	}
	ci = 0
	Fn8633(m, ci, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cn = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cn
	eP = 47
	*(*uint8)(unsafe.Add(a, uint32(cm+A))) = uint8(eP)
	i = cn
	j = g
	goto a
bj:
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = eO
	goto H
bi:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = 8
	cl = cj << 1
	if uint32(a9) < uint32(cl) {
		goto bk
	}
	ba = a9
bl:
	if uint32(ba) < uint32(ck) {
		goto bm
	}
	bb = ba
bn:
	Fn12274(m, L+4, cj, eJ, bb, at, at)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if eK != 1 {
		goto bo
	}
	eL = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn8633(m, eL, eM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	ba = cl
	goto bl
bm:
	bb = ck
	goto bn
bo:
	eN = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eN
	m.G0 = L + 16
	goto bj
aJ:
	if k == 0 {
		goto p
	}
	if uint32(b) <= uint32(k) {
		goto p
	}
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if -65 < eQ {
		goto p
	}
	Fn8594(m, 20105404, 97, 20105732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	l = k
	goto aK
aL:
	au = f + l
	co = au + -1
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if eR != 47 {
		o = l
		goto c
	}
	bc = l + -1
	n = bc
bp:
	cp = Z + 8
	bd = (f+3)&-4 - f
	if uint32(n) < uint32(bd) {
		av = n
		cs = n
		goto bq
	}
	cq = (n - bd) & 7
	cr = n - cq
	if uint32(n) < uint32(cq) {
		goto br
	}
	av = cr
	cs = bd
bq:
	be = n - av
	bf = n + f + -1
bs:
	if be == 0 {
		goto bt
	}
	ct = -1
	cu = be + ct
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if eS != 47 {
		be = cu
		bf = bf + ct
		goto bs
	}
	cD = cu + av
bu:
	cE = cD
	cF = 1
bv:
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = cE
	*(*int32)(unsafe.Add(a, uint32(cp))) = cF
	eW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if eW&1 == 0 {
		o = l
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if uint32(bc) <= uint32(W) {
		goto I
	}
	ag = f + W
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if eX != 47 {
		goto I
	}
	if uint32(W) < uint32(l4) {
		o = l
		goto c
	}
	bg = l - W
	cG = int32(*(*int8)(unsafe.Add(a, uint32(ag)+1)))
	if cG < -64 {
		goto bw
	}
	cH = bg + -1
	if uint32(cH) < 2 {
		goto q
	}
	if 25 < uint32((cG&223+-65)&255) {
		goto q
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	if cI == 124 {
		goto bx
	}
	if cI != 58 {
		goto q
	}
bx:
	if cH == 2 {
		o = l
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	cK = cJ + -35
	if uint32(cK) <= 28 {
		goto by
	}
bz:
	if cJ == 92 {
		o = l
		goto c
	}
q:
	bh = -1
	eY = int32(*(*int8)(unsafe.Add(a, uint32(co))))
	if bh < eY {
		ax = bh
		goto r
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(au+-2))))
	cM = base.I32_extend8_s(cL)
	if cM <= -65 {
		goto bA
	}
	aw = cL & 31
bB:
	if uint32(aw) < 2 {
		ax = bh
		goto r
	}
	if uint32(aw) < 32 {
		ax = -2
		goto r
	}
	if uint32(aw) < 1024 {
		goto bC
	}
	cQ = -4
bD:
	ax = cQ
r:
	cR = ax + l
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cR
	o = cR
	goto c
bw:
	Fn11158(m, ag, bg, 1, bg, 20106632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	if int32(1)<<(uint(cK)%32)&268439553 == 0 {
		goto bz
	}
	o = l
	goto c
bE:
	Fn8618(m, 0, N, n, 19631940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn8618(m, cr, n, n, 19631956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	cv = 791621423
	N = av
bF:
	if uint32(N) <= uint32(cs) {
		goto bG
	}
	cw = -8
	cx = 16843008
	cy = f + N
	eT = *(*int32)(unsafe.Add(a, uint32(cy+cw)))
	cz = eT ^ cv
	eU = *(*int32)(unsafe.Add(a, uint32(cy+-4)))
	cA = eU ^ cv
	cB = -2139062144
	if (cx-cz|cz)&(cx-cA|cA)&cB == cB {
		N = N + cw
		goto bF
	}
bG:
	if uint32(n) < uint32(N) {
		goto bE
	}
	af = N
bH:
	if af == 0 {
		cE = af
		cF = 0
		goto bv
	}
	cC = af + -1
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(f+-1+af))))
	if eV == 47 {
		cD = cC
		goto bu
	}
	af = cC
	goto bH
I:
	if uint32(W) <= uint32(bc) {
		n = W
		goto bp
	}
	o = l
	goto c
bA:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(au+-3))))
	cO = base.I32_extend8_s(cN)
	if cO < -64 {
		goto bI
	}
	cP = cN & 15
bJ:
	aw = cP<<6 | cM&63
	goto bB
bI:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(au+-4))))
	cP = eZ&7<<6 | cO&63
	goto bJ
bC:
	cQ = -3
	goto bD
f:
	e3 = m.G0
	ah = e3 - 16
	m.G0 = ah
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(s) <= uint32(l4) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l4 == 0 {
		goto bK
	}
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(O+l4))))
	if e4 <= -65 {
		goto bL
	}
bK:
	cT = O + l4
	cU = s - l4
	cV = cU
bM:
	Fn11171(m, ah+8, 47, cT, cV)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if e5 != 1 {
		goto J
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(cT+ay))))
	if e6 == 47 {
		goto bN
	}
	if uint32(cU) < uint32(ay) {
		goto J
	}
	cV = ay
	goto bM
A:
	Fn11158(m, f, o, l4, o, 20105812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	goto z
g:
	m.G0 = ah + 16
	goto bO
h:
	if uint32(s) < uint32(u) {
		goto g
	}
	if uint32(s) <= uint32(u) {
		goto K
	}
	fa = int32(*(*int8)(unsafe.Add(a, uint32(O+u))))
	if -65 < fa {
		goto K
	}
	Fn8672(m, 20105404, 48, 20106312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn8634(m, O, s, u, s, 20106296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn8624(m, 20106280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn8634(m, O, s, l4, s, 20106264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	u = l4 + ay + 1
	if l2&255 != 0 {
		goto h
	}
	if uint32(u) < uint32(s) {
		goto bP
	}
	if s != u {
		goto L
	}
bQ:
	if s-u != 2 {
		goto h
	}
	cW = O + u
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if 25 < uint32((e8&223+-65)&255) {
		goto h
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+1)))
	if e9 != 58 {
		goto h
	}
	goto g
bP:
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(O+u))))
	if e7 < -64 {
		goto L
	}
	goto bQ
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto g
B:
	fd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fd != P {
		goto M
	}
	az = 1
	fe = m.G0
	Q = fe - 16
	m.G0 = Q
	bi = az + P
	if uint32(az) <= uint32(bi) {
		goto bR
	}
	cX = 0
	Fn8633(m, cX, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	c1 = P + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c1
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fl = 47
	*(*uint8)(unsafe.Add(a, uint32(fk+P))) = uint8(fl)
	i = c1
	j = g
	goto a
bR:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = 8
	c0 = cY << 1
	if uint32(bi) < uint32(c0) {
		goto bS
	}
	bj = bi
bT:
	if uint32(bj) < uint32(cZ) {
		goto bU
	}
	bk = bj
bV:
	Fn12274(m, Q+4, cY, ff, bk, az, az)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if fg != 1 {
		goto bW
	}
	fh = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn8633(m, fh, fi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	bj = c0
	goto bT
bU:
	bk = cZ
	goto bV
bW:
	fj = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bk
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fj
	m.G0 = Q + 16
	goto M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
	m.G0 = Z + 16
	return
N:
	Fn8594(m, 20105452, 87, 20105748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn8571(m, 1, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	fI = m.G0
	C = fI - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l4
	dh = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = dh | base.I64_extend_i32_u(C+12)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = dh | base.I64_extend_i32_u(C+8)
	Fn8594(m, 17041635, C+16, 20105748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	Fn8571(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if uint32(l4) < uint32(p) {
		goto b0
	}
	if p == l4 {
		goto O
	}
	goto N
X:
	c2 = Fn12723(m, p)
	a = m.M
	if c2 == 0 {
		goto bZ
	}
	aB = c2
	goto Y
O:
	if uint32(p) < uint32(l4) {
		goto bY
	}
	ai = p - l4
	if p == l4 {
		bl = 1
		goto b1
	}
	c4 = Fn12723(m, ai)
	a = m.M
	if c4 == 0 {
		goto bX
	}
	bl = c4
b1:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l4
	if ai == 0 {
		goto b2
	}
	base.MemoryCopy(m, bl, aA+l4, ai)
b2:
	X = bl
	v = ai
	goto u
b0:
	fm = int32(*(*int8)(unsafe.Add(a, uint32(aA+l4))))
	if fm < -64 {
		goto N
	}
	goto O
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	fv = 47
	*(*uint8)(unsafe.Add(a, uint32(bp+l4))) = uint8(fv)
	aD = 0
b3:
	if aD != v {
		goto b4
	}
	aG = v
b5:
	Y = v - aG
	fz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(Y) <= uint32(fz-d) {
		goto b6
	}
	db = 1
	fA = m.G0
	S = fA - 16
	m.G0 = S
	br = Y + d
	if uint32(Y) <= uint32(br) {
		goto b7
	}
	dc = 0
	Fn8633(m, dc, dc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = fu
	goto v
Z:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c7 = 8
	c8 = c6 << 1
	if uint32(bm) < uint32(c8) {
		goto b9
	}
	bn = bm
ca:
	if uint32(bn) < uint32(c7) {
		goto cb
	}
	bo = bn
cc:
	Fn12274(m, R+4, c6, fp, bo, aC, aC)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if fq != 1 {
		goto cd
	}
	fr = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn8633(m, fr, fs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	bn = c8
	goto ca
cb:
	bo = c7
	goto cc
cd:
	ft = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bo
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ft
	m.G0 = R + 16
	goto b8
ce:
	aG = aD
	goto b5
b4:
	B = X + aD
	aj = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if aj <= -1 {
		goto cf
	}
	aE = B + 1
	aF = aj & 255
s:
	if aF == 47 {
		aD = v - (X + v) + aE
		goto b3
	}
	goto ce
cf:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	c9 = fw & 63
	bq = aj & 31
	if !(4294967263 < uint32(aj)) {
		aE = B + 2
		aF = bq<<6 | c9
		goto s
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	da = c9<<6 | fx&63
	if !(4294967280 <= uint32(aj)) {
		aE = B + 3
		aF = da | bq<<12
		goto s
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	aE = B + 4
	aF = da<<6 | fy&63 | bq<<18&1835008
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bu + Y
	if v == 0 {
		goto j
	}
	Fn12726(m, X)
	a = m.M
	goto j
P:
	if Y == 0 {
		bu = aH
		goto t
	}
	base.MemoryCopy(m, dg+aH, X+aG, Y)
	bu = aH
	goto t
b6:
	if v == aG {
		bu = d
		goto t
	}
	aH = d
	dg = bp
	goto P
cg:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = fH
	dg = fG
	goto P
b7:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)))
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	de = 8
	df = dd << 1
	if uint32(br) < uint32(df) {
		goto ch
	}
	bs = br
ci:
	if uint32(bs) < uint32(de) {
		goto cj
	}
	bt = bs
ck:
	Fn12274(m, S+4, dd, fB, bt, db, db)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if fC != 1 {
		goto cl
	}
	fD = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn8633(m, fD, fE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	bs = df
	goto ci
cj:
	bt = de
	goto ck
cl:
	fF = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bt
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fF
	m.G0 = S + 16
	goto cg
}
func Fn12416(m *base.Module, l0 float64) float64 {
	return base.F64_abs(l0)
}
